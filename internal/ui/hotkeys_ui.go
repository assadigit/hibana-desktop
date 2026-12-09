package ui

import (
        "errors"
        "log"

        "hibana/desktop/internal/capture"
        "hibana/desktop/internal/hotkeys"
)

// hotkeys_ui.go — THE HOTKEYS BINDINGS (S28 — spec §10.1's settings
// paragraph: "the Desktop settings sheet gets a Hotkeys section: both
// combos editable (press the keys), a Test button, reset to defaults, and a
// plain message if Windows or another app already owns a combo (registration
// failure is never silent). Changing a hotkey applies immediately").
//
// THE SEAM (the bridge-home law): the sheet is the ISLAND's own surface, so
// every round it drives crosses the bridge as a bound method — exactly the
// SetLanguage / SetGithubToken / TestGithubConnection grammar. Four methods:
//
//      HotkeysState()                → the live combos + the never-silent
//                                       report lines (the sheet paints the
//                                       rows + the conflict messages)
//      SetHotkey("quick_capture",
//                 "Ctrl+Shift+H")     → ParseCombo (the canonical string form
//                                       is the ONE vocabulary — hotkeys.go's
//                                       own contract) → Manager.Set (instant
//                                       apply) → persist the canonical form
//      ResetHotkey("quick_capture")  → Manager.Reset (the S13 default) →
//                                       clear the persisted row
//      TestHotkey("quick_capture")   → the capture window OPENS exactly as
//                                       the hotkey would (the same dispatch
//                                       main.go's onFire rides — the
//                                       user-visible test of the whole chain)
//
// THE NEVER-SILENT LAW (§10.1 + the Manager's own contract): a failed
// rebind leaves the OLD combo registered — Manager.Set's own guarantee —
// and the resolve carries the plain message (RegistrationError.Plain, the
// CONFLICT class split: "already used by Windows or another app"). The
// sheet paints its localized line per code; the Go Message is the EN
// record form (the log/record shape Plain() documents).
//
// THE DEGRADED-MODE HONESTY (decision 111's law): without the loopback
// there are no hotkeys at all (the capture page has no origin to load
// from), and the bindings are NOT WIRED — HotkeysState answers
// {registered:false} and every round resolves the honest not-wired
// verdict. Never a silent dead row.
//
// PERSISTENCE: the combos survive restarts through the mirror's meta table
// (hotkeys.quick_capture / hotkeys.sticky_note — the tray preference's own
// home) with the CANONICAL STRING as the stored shape; main.go seeds the
// boot set from them through hotkeys.BootSet (the ParseCombo round-trip).
// A persist failure is LOGGED, never a failed flip — the live registration
// already moved; the next boot re-reads the last persisted row (the
// SetThemePersist discipline).

// HotkeysControl is the hotkeys.Manager surface the bridge needs (the
// sheet's state/edit/reset rounds). main.go wires the REAL manager; the
// ui tests wire the real Manager over their own in-memory backend (the
// hotkeys package's own fake lives in its test files — this interface
// keeps the ui tests honest without exporting it).
type HotkeysControl interface {
        Registrations() []hotkeys.Registration
        RegistrationReport() []*hotkeys.RegistrationError
        Set(action hotkeys.Action, combo hotkeys.Combo) error
        Reset(action hotkeys.Action) error
}

// SetHotkeys wires the Hotkeys section (main.go, only when the loopback
// gate passed): the live manager, the capture open seam (the Test button),
// and the persist hook ("" combo = clear the row back to the default).
// Optional by the SetGithubTokenStore law: without it every round resolves
// the honest not-wired verdict.
func (a *API) SetHotkeys(ctl HotkeysControl, open func(capture.Target, capture.Kind), persist func(action, combo string) error) {
        a.hotMu.Lock()
        a.hotCtl = ctl
        a.hotOpen = open
        a.hotPersist = persist
        a.hotMu.Unlock()
}

// hotkeysSnapshot reads the wired seams under the lock.
func (a *API) hotkeysSnapshot() (HotkeysControl, func(capture.Target, capture.Kind), func(action, combo string) error) {
        a.hotMu.Lock()
        defer a.hotMu.Unlock()
        return a.hotCtl, a.hotOpen, a.hotPersist
}

// HotkeysStateResult is what the sheet paints on open: the two live combos
// in the canonical editable form, whether the hotkeys are registered at
// all, and every recorded registration failure as its plain message.
type HotkeysStateResult struct {
        Registered   bool     `json:"registered"`
        QuickCapture string   `json:"quickCapture"`
        StickyNote   string   `json:"stickyNote"`
        Messages     []string `json:"messages,omitempty"`
}

// HotkeysState is the section's display state. A combo whose registration
// FAILED (another app owns it) is not in the live set — the row then shows
// the attempted (default) combo AND the conflict line, which is exactly
// the pair the §10.1 wording asks for: the row never blanks, the failure
// is never silent.
func (a *API) HotkeysState() (HotkeysStateResult, error) {
        ctl, _, _ := a.hotkeysSnapshot()
        // The never-blank law: even unwired, the rows answer the DEFAULT combos
        // (what will register once the loopback gate passes) — the sheet paints
        // them beside the honest not-active line.
        res := HotkeysStateResult{
                QuickCapture: hotkeys.DefaultQuickCapture.String(),
                StickyNote:   hotkeys.DefaultStickyNote.String(),
        }
        if ctl == nil {
                return res, nil // registered:false — the sheet paints the not-registered line
        }
        res.Registered = true
        for _, reg := range ctl.Registrations() {
                switch reg.Action {
                case hotkeys.ActionQuickCapture:
                        res.QuickCapture = reg.Combo.String()
                case hotkeys.ActionStickyNote:
                        res.StickyNote = reg.Combo.String()
                }
        }
        for _, e := range ctl.RegistrationReport() {
                res.Messages = append(res.Messages, e.Plain())
        }
        return res, nil
}

// SetHotkeyResult is the edit round's verdict. On failure Combo carries the
// LIVE combo (the old one — still registered by the Manager's contract),
// Code picks the sheet's localized line, and Message is the plain record
// form (EN; the sheet owns the FA twin).
type SetHotkeyResult struct {
        OK      bool   `json:"ok"`
        Action  string `json:"action,omitempty"`
        Combo   string `json:"combo,omitempty"`
        Code    string `json:"code,omitempty"` // invalid | conflict | failed | not_wired
        Message string `json:"message,omitempty"`
}

// parseHotkeyAction maps the wire names (hotkeys.Action.String's own
// vocabulary — the same names the sheet's rows carry) to actions.
func parseHotkeyAction(s string) (hotkeys.Action, bool) {
        switch s {
        case hotkeys.ActionQuickCapture.String():
                return hotkeys.ActionQuickCapture, true
        case hotkeys.ActionStickyNote.String():
                return hotkeys.ActionStickyNote, true
        }
        return 0, false
}

// liveCombo reports the currently-registered combo for an action (the
// default when the action's registration failed — the row never blanks).
func liveCombo(ctl HotkeysControl, action hotkeys.Action) string {
        def := hotkeys.DefaultQuickCapture
        if action == hotkeys.ActionStickyNote {
                def = hotkeys.DefaultStickyNote
        }
        for _, reg := range ctl.Registrations() {
                if reg.Action == action {
                        return reg.Combo.String()
                }
        }
        return def.String()
}

// SetHotkey is the edit binding: enum-gate the action (the hostile-input
// law), ParseCombo the value, apply through the Manager (instant apply —
// the spec's own wording), persist on success. The failed paths:
//   - a bad combo string      → {code:"invalid"} (the sheet's own line; the
//     Go Message carries the parse verdict's plain form)
//   - a registration failure  → {code:"conflict"|"failed"} + Plain()'s
//     message; the OLD combo is still registered (Manager.Set's contract)
//     and Combo reports it — the sheet repaints the truth
//   - not wired               → {code:"not_wired"} (the loopback gate)
func (a *API) SetHotkey(action, combo string) (SetHotkeyResult, error) {
        act, ok := parseHotkeyAction(action)
        if !ok {
                // A garbage action from the JS boundary — errBadLanguage's shape
                // (a rejected promise the sheet's .catch already swallows).
                return SetHotkeyResult{}, errBadHotkeyAction
        }
        parsed, err := hotkeys.ParseCombo(combo)
        if err != nil {
                return SetHotkeyResult{Action: action, Code: "invalid", Message: err.Error()}, nil
        }
        ctl, _, persist := a.hotkeysSnapshot()
        if ctl == nil {
                return SetHotkeyResult{Action: action, Code: "not_wired", Message: "The desktop bridge is not wired — restart the app."}, nil
        }
        if err := ctl.Set(act, parsed); err != nil {
                var re *hotkeys.RegistrationError
                code := "failed"
                if errors.As(err, &re) {
                        if re.Conflict {
                                code = "conflict"
                        }
                        return SetHotkeyResult{Action: action, Combo: liveCombo(ctl, act), Code: code, Message: re.Plain()}, nil
                }
                return SetHotkeyResult{Action: action, Combo: liveCombo(ctl, act), Code: code, Message: err.Error()}, nil
        }
        if persist != nil {
                // The SetThemePersist discipline: the live registration already
                // moved; a persist failure is logged, never a failed flip.
                if perr := persist(action, parsed.String()); perr != nil {
                        log.Printf("bridge: hotkey %s persisted change failed: %v", action, perr)
                }
        }
        return SetHotkeyResult{OK: true, Action: action, Combo: parsed.String()}, nil
}

// ResetHotkeyResult is the reset round's verdict (the same grammar as the
// edit round — a reset is an edit onto the S13 default).
type ResetHotkeyResult struct {
        OK      bool   `json:"ok"`
        Action  string `json:"action,omitempty"`
        Combo   string `json:"combo,omitempty"`
        Code    string `json:"code,omitempty"`
        Message string `json:"message,omitempty"`
}

// ResetHotkey restores the S13 default for one action and clears the
// persisted row (the boot round then reads the default). A failed default
// (another app owns it) resolves the conflict shape — never silent.
func (a *API) ResetHotkey(action string) (ResetHotkeyResult, error) {
        act, ok := parseHotkeyAction(action)
        if !ok {
                return ResetHotkeyResult{}, errBadHotkeyAction
        }
        ctl, _, persist := a.hotkeysSnapshot()
        if ctl == nil {
                return ResetHotkeyResult{Action: action, Code: "not_wired", Message: "The desktop bridge is not wired — restart the app."}, nil
        }
        def := hotkeys.DefaultQuickCapture
        if act == hotkeys.ActionStickyNote {
                def = hotkeys.DefaultStickyNote
        }
        if err := ctl.Reset(act); err != nil {
                var re *hotkeys.RegistrationError
                code := "failed"
                if errors.As(err, &re) {
                        if re.Conflict {
                                code = "conflict"
                        }
                        return ResetHotkeyResult{Action: action, Combo: liveCombo(ctl, act), Code: code, Message: re.Plain()}, nil
                }
                return ResetHotkeyResult{Action: action, Combo: liveCombo(ctl, act), Code: code, Message: err.Error()}, nil
        }
        if persist != nil {
                if perr := persist(action, ""); perr != nil {
                        log.Printf("bridge: hotkey %s persisted reset failed: %v", action, perr)
                }
        }
        return ResetHotkeyResult{OK: true, Action: action, Combo: def.String()}, nil
}

// TestHotkeyResult is the test round's verdict.
type TestHotkeyResult struct {
        OK      bool   `json:"ok"`
        Message string `json:"message,omitempty"`
}

// TestHotkey opens the capture window EXACTLY as the hotkey would — the
// same dispatch main.go's onFire rides (quick_capture → the Idea target,
// sticky_note → the Sticky-note target). The visible proof the whole chain
// (the Manager's registration → the shell's Open) works; the sheet's Test
// button is the one-press version of pressing the combo itself.
func (a *API) TestHotkey(action string) (TestHotkeyResult, error) {
        act, ok := parseHotkeyAction(action)
        if !ok {
                return TestHotkeyResult{}, errBadHotkeyAction
        }
        ctl, open, _ := a.hotkeysSnapshot()
        if ctl == nil || open == nil {
                return TestHotkeyResult{Message: "The desktop bridge is not wired — restart the app."}, nil
        }
        switch act {
        case hotkeys.ActionQuickCapture:
                open(capture.TargetIdea, capture.KindNote)
        case hotkeys.ActionStickyNote:
                open(capture.TargetSticky, capture.KindNote)
        }
        return TestHotkeyResult{OK: true}, nil
}

// errBadHotkeyAction keeps the invalid-action path out of fmt (and the JS
// console gets Wails' rejected-promise shape — the errBadLanguage
// precedent).
var errBadHotkeyAction = &hotkeyActionError{}

type hotkeyActionError struct{}

func (*hotkeyActionError) Error() string { return "bridge: hotkeys: unknown action" }
