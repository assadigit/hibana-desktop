package ui

import (
        "errors"
        "fmt"
        "sync"
        "testing"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/capture"
        "hibana/desktop/internal/hotkeys"
)

// The S28 Hotkeys bindings (spec §10.1's settings paragraph): the state
// read (the live canonical combos + the never-silent report), the edit
// round (ParseCombo → Manager.Set → persist, with the CONFLICT class split
// and the old-combo-stays law), the reset round (the default + the row
// cleared), the Test round (the capture open seam — the same dispatch the
// hotkey rides), the not-wired honesty (the loopback gate), and the
// hostile-input laws (the unknown action's rejected promise, the bad
// combo's {code:"invalid"} resolve).

// fakeHotBackend is hotkeys.Backend in memory: an id→combo table plus a
// "foreign" set of physical combos another app already owns (the CONFLICT
// class — the fake's own twin of ERROR_HOTKEY_ALREADY_REGISTERED).
type fakeHotBackend struct {
        mu      sync.Mutex
        nextID  int
        reg     map[int]hotkeysComboKey
        foreign map[hotkeysComboKey]bool
}

// hotkeysComboKey is the PHYSICAL combo identity (the plain modifier mask
// — MOD_NOREPEAT never counts, the RECON §30.4 twin of the OS verdict).
type hotkeysComboKey struct {
        mods uint32
        vk   uint32
}

func newFakeHotBackend(foreign ...hotkeysComboKey) *fakeHotBackend {
        f := map[hotkeysComboKey]bool{}
        for _, k := range foreign {
                f[k] = true
        }
        return &fakeHotBackend{reg: map[int]hotkeysComboKey{}, foreign: f}
}

func (b *fakeHotBackend) Register(id int, mods uint32, vk uint32) error {
        b.mu.Lock()
        defer b.mu.Unlock()
        key := hotkeysComboKey{mods: mods & uint32(hotkeys.WinModifiers), vk: vk}
        if b.foreign[key] {
                return &hotkeys.ConflictError{Underlying: fmt.Errorf("another app owns it")}
        }
        for _, have := range b.reg {
                if have == key {
                        return &hotkeys.ConflictError{Underlying: fmt.Errorf("already registered")}
                }
        }
        b.reg[id] = key
        return nil
}

func (b *fakeHotBackend) Unregister(id int) {
        b.mu.Lock()
        defer b.mu.Unlock()
        delete(b.reg, id)
}

// hotFixture wires the real Manager over the fake backend into a fresh API
// (the bridge's own wiring law: SetHotkeys with the persist hook captured).
type hotFixture struct {
        a       *API
        mgr     *hotkeys.Manager
        be      *fakeHotBackend
        opens   []capture.Target
        kinds   []capture.Kind
        persist []hotPersistCall
}

// apiNewForHotkeys builds the bare client the hotkeys rounds need (no
// server round-trip ever rides these bindings — the nothing-listens URL).
func apiNewForHotkeys() (*api.Client, error) {
        return api.New("http://127.0.0.1:1")
}

type hotPersistCall struct {
        action string
        combo  string // "" = the reset's clear
}

func newHotFixture(t *testing.T, foreign ...hotkeysComboKey) *hotFixture {
        t.Helper()
        be := newFakeHotBackend(foreign...)
        f := &hotFixture{be: be}
        f.mgr = hotkeys.New(be, func(hotkeys.Action) {}, func(*hotkeys.RegistrationError) {})
        // Start's first error is NOT fatal (the never-blocks law): a foreign
        // default registers its sibling fine and reports through onErr —
        // exactly the boot the conflict tests exercise.
        _ = f.mgr.Start(hotkeys.DefaultSet())
        c, err := apiNewForHotkeys()
        if err != nil {
                t.Fatal(err)
        }
        f.a = New(c, "0.1.28-test", "hot-test-ref")
        f.a.SetHotkeys(f.mgr, func(tg capture.Target, k capture.Kind) {
                f.opens = append(f.opens, tg)
                f.kinds = append(f.kinds, k)
        }, func(action, combo string) error {
                f.persist = append(f.persist, hotPersistCall{action: action, combo: combo})
                return nil
        })
        return f
}

// TestHotkeysStateRound — the display state: the live canonical combos, the
// not-wired honesty, and the never-silent report lines (a failed default
// keeps the attempted combo in the row AND the Plain() message).
func TestHotkeysStateRound(t *testing.T) {
        // Not wired (the loopback gate never passed): registered:false with the
        // DEFAULT combos answering (the never-blank row), no messages.
        bare, err := apiNewForHotkeys()
        if err != nil {
                t.Fatal(err)
        }
        bareAPI := New(bare, "0.1.28-test", "hot-test-ref")
        st, err := bareAPI.HotkeysState()
        if err != nil {
                t.Fatalf("unwired state: %v", err)
        }
        if st.Registered || st.QuickCapture != "Ctrl+Alt+H" || st.StickyNote != "Ctrl+Alt+N" || len(st.Messages) != 0 {
                t.Fatalf("unwired state = %+v, want the defaults, not registered, no messages", st)
        }

        // Wired + started on the defaults: the two canonical combos, no failures.
        f := newHotFixture(t)
        st, err = f.a.HotkeysState()
        if err != nil {
                t.Fatalf("state: %v", err)
        }
        if !st.Registered || st.QuickCapture != "Ctrl+Alt+H" || st.StickyNote != "Ctrl+Alt+N" || len(st.Messages) != 0 {
                t.Fatalf("state = %+v, want the defaults with no messages", st)
        }

        // Rebound: the state reads the NEW canonical form (the live set).
        if err := f.a.hotCtl.Set(hotkeys.ActionQuickCapture, mustCombo(t, "Ctrl+Shift+H")); err != nil {
                t.Fatal(err)
        }
        st, _ = f.a.HotkeysState()
        if st.QuickCapture != "Ctrl+Shift+H" {
                t.Fatalf("rebound state = %q, want Ctrl+Shift+H", st.QuickCapture)
        }
}

// TestHotkeysStateConflictReport — a default another app owns: the
// registration fails, the row still names the attempted combo, and the
// report carries the plain CONFLICT message (never silent).
func TestHotkeysStateConflictReport(t *testing.T) {
        h := mustCombo(t, "Ctrl+Alt+H")
        vk, _ := hotkeys.VKCode(h.Key)
        f := newHotFixture(t, hotkeysComboKey{mods: uint32(h.Mod), vk: vk})
        st, err := f.a.HotkeysState()
        if err != nil {
                t.Fatal(err)
        }
        if !st.Registered {
                t.Fatal("registered must be true (the sticky row registered)")
        }
        if st.QuickCapture != "Ctrl+Alt+H" {
                t.Fatalf("the attempted combo must stay in the row: %q", st.QuickCapture)
        }
        if st.StickyNote != "Ctrl+Alt+N" {
                t.Fatalf("the sibling row survives: %q", st.StickyNote)
        }
        if len(st.Messages) != 1 {
                t.Fatalf("messages = %v, want the one never-silent line", st.Messages)
        }
        want := "The shortcut Ctrl+Alt+H is already used by Windows or another app — pick a different one."
        if st.Messages[0] != want {
                t.Fatalf("message = %q, want %q", st.Messages[0], want)
        }
}

// TestSetHotkeyRound — the edit grammar: the successful rebind (instant
// apply + the canonical persist), the invalid combo, the not-wired verdict,
// and the hostile action's rejected promise.
func TestSetHotkeyRound(t *testing.T) {
        f := newHotFixture(t)

        // The round-trip: SetHotkey parses, applies, and persists the CANONICAL
        // form (the shared vocabulary — the sheet and the boot read it).
        res, err := f.a.SetHotkey("quick_capture", " ctrl + alt + j ")
        if err != nil {
                t.Fatalf("set: %v", err)
        }
        if !res.OK || res.Combo != "Ctrl+Alt+J" || res.Code != "" || res.Message != "" {
                t.Fatalf("set result = %+v", res)
        }
        if got := liveComboString(f.mgr, hotkeys.ActionQuickCapture); got != "Ctrl+Alt+J" {
                t.Fatalf("manager combo = %q", got)
        }
        if len(f.persist) != 1 || f.persist[0].action != "quick_capture" || f.persist[0].combo != "Ctrl+Alt+J" {
                t.Fatalf("persist = %+v", f.persist)
        }

        // An invalid combo string: the honest invalid verdict, nothing moved.
        res, err = f.a.SetHotkey("quick_capture", "Ctrl+Alt")
        if err != nil {
                t.Fatalf("invalid set: %v", err)
        }
        if res.OK || res.Code != "invalid" || res.Message == "" {
                t.Fatalf("invalid result = %+v", res)
        }
        if got := liveComboString(f.mgr, hotkeys.ActionQuickCapture); got != "Ctrl+Alt+J" {
                t.Fatalf("an invalid parse must not move the combo: %q", got)
        }
        if len(f.persist) != 1 {
                t.Fatalf("an invalid parse must not persist: %+v", f.persist)
        }

        // The unknown action: a REJECTED promise (the errBadLanguage shape).
        if _, err := f.a.SetHotkey("format_disk", "Ctrl+Alt+J"); err == nil {
                t.Fatal("the unknown action must reject the promise")
        }

        // Not wired: the honest verdict.
        bare, _ := apiNewForHotkeys()
        bareAPI := New(bare, "0.1.28-test", "hot-test-ref")
        res, err = bareAPI.SetHotkey("quick_capture", "Ctrl+Alt+K")
        if err != nil {
                t.Fatalf("unwired set: %v", err)
        }
        if res.OK || res.Code != "not_wired" {
                t.Fatalf("unwired result = %+v", res)
        }
}

// TestSetHotkeyConflictKeepsOld — the never-silent law's core: a failed
// rebind leaves the OLD combo registered, resolves the CONFLICT code with
// Plain()'s message, and Combo answers the old (still-live) combo.
func TestSetHotkeyConflictKeepsOld(t *testing.T) {
        f := newHotFixture(t)
        if _, err := f.a.SetHotkey("quick_capture", "Ctrl+Alt+J"); err != nil {
                t.Fatal(err)
        }

        // The target combo is owned by another app.
        h := mustCombo(t, "Ctrl+Shift+K")
        vk, _ := hotkeys.VKCode(h.Key)
        f.be.foreign[hotkeysComboKey{mods: uint32(h.Mod), vk: vk}] = true

        res, err := f.a.SetHotkey("quick_capture", "Ctrl+Shift+K")
        if err != nil {
                t.Fatalf("conflict set: %v", err)
        }
        if res.OK || res.Code != "conflict" {
                t.Fatalf("conflict result = %+v", res)
        }
        if res.Combo != "Ctrl+Alt+J" {
                t.Fatalf("the OLD combo must answer: %q", res.Combo)
        }
        if res.Message != "The shortcut Ctrl+Shift+K is already used by Windows or another app — pick a different one." {
                t.Fatalf("conflict message = %q", res.Message)
        }
        if got := liveComboString(f.mgr, hotkeys.ActionQuickCapture); got != "Ctrl+Alt+J" {
                t.Fatalf("the old combo must still be registered: %q", got)
        }
        if len(f.persist) != 1 {
                t.Fatalf("a failed rebind must not persist: %+v", f.persist)
        }

        // The duplicate INSIDE the app (the other action's combo) is the same
        // conflict class (registerLocked's own verdict).
        res, err = f.a.SetHotkey("sticky_note", "Ctrl+Alt+J")
        if err != nil {
                t.Fatal(err)
        }
        if res.OK || res.Code != "conflict" || res.Combo != "Ctrl+Alt+N" {
                t.Fatalf("in-app conflict result = %+v", res)
        }
}

// TestResetHotkeyRound — the reset restores the S13 default, persists the
// clear (""), and a failed reset (the default owned) resolves the conflict
// shape with the old combo still live.
func TestResetHotkeyRound(t *testing.T) {
        f := newHotFixture(t)
        if _, err := f.a.SetHotkey("sticky_note", "Ctrl+Shift+N"); err != nil {
                t.Fatal(err)
        }

        res, err := f.a.ResetHotkey("sticky_note")
        if err != nil {
                t.Fatalf("reset: %v", err)
        }
        if !res.OK || res.Combo != "Ctrl+Alt+N" {
                t.Fatalf("reset result = %+v", res)
        }
        if got := liveComboString(f.mgr, hotkeys.ActionStickyNote); got != "Ctrl+Alt+N" {
                t.Fatalf("reset combo = %q", got)
        }
        if len(f.persist) != 2 || f.persist[1].action != "sticky_note" || f.persist[1].combo != "" {
                t.Fatalf("the reset must persist the clear: %+v", f.persist)
        }

        // A hostile action rejects; not wired answers the honest verdict.
        if _, err := f.a.ResetHotkey("nuke"); err == nil {
                t.Fatal("the unknown action must reject")
        }
        bare, _ := apiNewForHotkeys()
        bareAPI := New(bare, "0.1.28-test", "hot-test-ref")
        if res, _ := bareAPI.ResetHotkey("quick_capture"); res.OK || res.Code != "not_wired" {
                t.Fatalf("unwired reset = %+v", res)
        }

        // The default is owned by another app → the conflict shape, the custom
        // combo STAYS registered (never a silent dead hotkey).
        if _, err := f.a.SetHotkey("quick_capture", "Ctrl+Alt+J"); err != nil {
                t.Fatal(err)
        }
        d := hotkeys.DefaultQuickCapture
        vk, _ := hotkeys.VKCode(d.Key)
        f.be.foreign[hotkeysComboKey{mods: uint32(d.Mod), vk: vk}] = true
        res, err = f.a.ResetHotkey("quick_capture")
        if err != nil {
                t.Fatal(err)
        }
        if res.OK || res.Code != "conflict" || res.Combo != "Ctrl+Alt+J" {
                t.Fatalf("conflict reset = %+v", res)
        }
        if got := liveComboString(f.mgr, hotkeys.ActionQuickCapture); got != "Ctrl+Alt+J" {
                t.Fatalf("the custom combo must stay: %q", got)
        }
}

// TestTestHotkeyRound — the Test button's dispatch: quick_capture opens the
// capture window on the Idea target, sticky_note on the Sticky-note target
// (exactly main.go's onFire switch), the unknown action rejects, and not
// wired answers honestly.
func TestTestHotkeyRound(t *testing.T) {
        f := newHotFixture(t)
        if _, err := f.a.TestHotkey("quick_capture"); err != nil {
                t.Fatal(err)
        }
        if _, err := f.a.TestHotkey("sticky_note"); err != nil {
                t.Fatal(err)
        }
        if len(f.opens) != 2 || f.opens[0] != capture.TargetIdea || f.kinds[0] != capture.KindNote ||
                f.opens[1] != capture.TargetSticky || f.kinds[1] != capture.KindNote {
                t.Fatalf("opens = %v kinds = %v", f.opens, f.kinds)
        }

        if _, err := f.a.TestHotkey("destroy"); err == nil {
                t.Fatal("the unknown action must reject")
        }

        bare, _ := apiNewForHotkeys()
        bareAPI := New(bare, "0.1.28-test", "hot-test-ref")
        res, err := bareAPI.TestHotkey("quick_capture")
        if err != nil {
                t.Fatal(err)
        }
        if res.OK || res.Message == "" {
                t.Fatalf("unwired test = %+v", res)
        }
}

// TestHotkeysPersistFailureLogs — a persist error NEVER fails the flip (the
// SetThemePersist discipline): the rebind is live, the resolve OK.
func TestHotkeysPersistFailureLogs(t *testing.T) {
        be := newFakeHotBackend()
        mgr := hotkeys.New(be, func(hotkeys.Action) {}, func(*hotkeys.RegistrationError) {})
        if err := mgr.Start(hotkeys.DefaultSet()); err != nil {
                t.Fatal(err)
        }
        c, _ := apiNewForHotkeys()
        a := New(c, "0.1.28-test", "hot-test-ref")
        a.SetHotkeys(mgr, nil, func(action, combo string) error {
                return errors.New("the meta row refused")
        })
        res, err := a.SetHotkey("quick_capture", "Ctrl+Alt+J")
        if err != nil || !res.OK {
                t.Fatalf("persist-failure set = %+v err=%v — the flip stands", res, err)
        }
        if got := liveComboString(mgr, hotkeys.ActionQuickCapture); got != "Ctrl+Alt+J" {
                t.Fatalf("the combo must be live: %q", got)
        }
}

// TestHotkeysBootSet — the persistence round-trip's boot half: BootSet
// reads the persisted canonical strings (missing → the default, corrupt →
// the default, valid → the combo).
func TestHotkeysBootSet(t *testing.T) {
        set := hotkeys.BootSet("", "")
        if !set[0].Combo.Equal(hotkeys.DefaultQuickCapture) || !set[1].Combo.Equal(hotkeys.DefaultStickyNote) {
                t.Fatalf("empty rows must be the defaults: %+v", set)
        }
        set = hotkeys.BootSet("not a combo", "Ctrl+Shift+M")
        if !set[0].Combo.Equal(hotkeys.DefaultQuickCapture) {
                t.Fatalf("a corrupt row must fall to the default: %+v", set[0].Combo)
        }
        if !set[1].Combo.Equal(mustCombo(t, "Ctrl+Shift+M")) {
                t.Fatalf("a valid row must ride: %+v", set[1].Combo)
        }
        // The full round-trip: what SetHotkey persists is what BootSet reads.
        if got := hotkeys.BootSet("Ctrl+Alt+J", "Ctrl+Alt+N")[0].Combo.String(); got != "Ctrl+Alt+J" {
                t.Fatalf("round-trip = %q", got)
        }
}

// mustCombo parses or fails the test (the canonical vocabulary).
func mustCombo(t *testing.T, s string) hotkeys.Combo {
        t.Helper()
        c, err := hotkeys.ParseCombo(s)
        if err != nil {
                t.Fatalf("parse %q: %v", s, err)
        }
        return c
}

// liveComboString reads the live canonical form (test-local mirror of the
// binding's liveCombo).
func liveComboString(m *hotkeys.Manager, action hotkeys.Action) string {
        def := hotkeys.DefaultQuickCapture
        if action == hotkeys.ActionStickyNote {
                def = hotkeys.DefaultStickyNote
        }
        for _, reg := range m.Registrations() {
                if reg.Action == action {
                        return reg.Combo.String()
                }
        }
        return def.String()
}
