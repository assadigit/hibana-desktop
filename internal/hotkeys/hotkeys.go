// Package hotkeys — the S27 global hotkey wrapper (spec §10.1 + §15A row
// S27): two system-wide combos, registered with the Windows RegisterHotKey
// API ONLY (the spec's own security line: "no hotkey ever captures
// keystrokes outside its own combo — no keyboard hooks"), active while the
// app runs including tray-only, with a fake for tests (the winshell/tray
// discipline: every mapping decision lives HERE as pure functions with
// tests; backend_windows.go only translates).
//
// THE DEFAULTS (spec decision S13): quick capture Ctrl+Alt+H, new sticky
// note Ctrl+Alt+N — chosen to avoid the launcher combos of the world
// (Ctrl+Shift+Space et al). Both changeable in Desktop settings (S28's
// package); the wrapper's Parse/format round-trips the editable string
// form so the settings sheet and this package share ONE vocabulary.
//
// THE NEVER-SILENT LAW (§10.1): "a plain message if Windows or another app
// already owns a combo (registration failure is never silent)". Start
// reports every failure through OnError AND the returned error — main.go
// logs it; S28's settings surface reads RegistrationReport() for the plain
// conflict message. A combo another app owns fails RegisterHotKey with
// ERROR_HOTKEY_ALREADY_REGISTERED; the wrapper reports it as a CONFLICT
// (the "already owned by another app" plain message) rather than a generic
// failure, because S28's UI needs exactly that split.
package hotkeys

import (
	"fmt"
	"strings"
	"sync"
)

// Action is which app behavior a registered combo triggers.
type Action int

const (
	// ActionQuickCapture opens the capture window on the Idea target (the
	// Ctrl+Alt+H default; the one-key toggle inside the window switches to
	// Sticky note — internal/capture's own state).
	ActionQuickCapture Action = iota
	// ActionStickyNote opens the capture window already on the Sticky note
	// target (the Ctrl+Alt+N default).
	ActionStickyNote
)

// String returns the action's stable name (logs, the settings labels).
func (a Action) String() string {
	switch a {
	case ActionQuickCapture:
		return "quick_capture"
	case ActionStickyNote:
		return "sticky_note"
	default:
		return fmt.Sprintf("action(%d)", int(a))
	}
}

// Modifiers is the modifier-key set of a combo (the bits mirror the Windows
// MOD_* values exactly — see the constants below; the fake backend and the
// real backend therefore share ONE mapping, pinned by tests).
type Modifiers uint32

// The Windows MOD_* constants (winuser.h) — the package's own pinned copy
// so the pure layer never imports the windows-only files. MOD_NOREPEAT
// rides the real registration only (the fake ignores it — it changes
// auto-repeat behavior, never the mapping).
const (
	ModAlt     Modifiers = 0x0001
	ModControl Modifiers = 0x0002
	ModShift   Modifiers = 0x0004
	ModWin     Modifiers = 0x0008

	ModNoRepeat Modifiers = 0x4000

	// WinModifiers is the plain-key mask (MOD_NOREPEAT stripped — the bits
	// that describe the physical keys).
	WinModifiers = ModAlt | ModControl | ModShift | ModWin
)

// Combo is one keyboard shortcut: a modifier set plus one non-modifier key.
type Combo struct {
	Mod Modifiers
	Key string // the canonical key name: "A"…"Z", "0"…"9", "F1"…"F12"
}

// The S13 defaults.
var (
	DefaultQuickCapture = Combo{Mod: ModControl | ModAlt, Key: "H"}
	DefaultStickyNote   = Combo{Mod: ModControl | ModAlt, Key: "N"}
)

// The S28 settings persistence: the mirror meta rows the editable combos
// persist under (the tray preference's own home — ui.theme, ui.hide_on_
// close, capture_size). The stored shape is the CANONICAL STRING form
// (Combo.String / ParseCombo round-trip), so the boot half is BootSet and
// the settings half is Set → persist Combo.String().
const (
	// MetaQuickCapture is the quick-capture combo's meta row.
	MetaQuickCapture = "hotkeys.quick_capture"
	// MetaStickyNote is the sticky-note combo's meta row.
	MetaStickyNote = "hotkeys.sticky_note"
)

// Equal reports combo equality (MOD_NOREPEAT never counts — it is a
// registration behavior flag, not part of the shortcut).
func (c Combo) Equal(other Combo) bool {
	return c.Mod&WinModifiers == other.Mod&WinModifiers && c.Key == other.Key
}

// String renders the canonical editable form: modifiers in a fixed order
// (Ctrl+Alt+Shift+Win) then the key — "Ctrl+Alt+H". This is the exact
// string S28's settings sheet edits, and the only form Parse accepts.
func (c Combo) String() string {
	var b strings.Builder
	if c.Mod&ModControl != 0 {
		b.WriteString("Ctrl+")
	}
	if c.Mod&ModAlt != 0 {
		b.WriteString("Alt+")
	}
	if c.Mod&ModShift != 0 {
		b.WriteString("Shift+")
	}
	if c.Mod&ModWin != 0 {
		b.WriteString("Win+")
	}
	b.WriteString(c.Key)
	return b.String()
}

// vkCodes maps the canonical key names to the Windows virtual-key codes
// (winuser.h): letters and digits are VK_* = the uppercase ASCII value;
// the function keys carry their own block. The table is deliberately the
// edit surface's whole key set (S28); Parse rejects anything else so a
// combo the OS cannot register can never be saved.
var vkCodes = map[string]uint32{
	"A": 0x41, "B": 0x42, "C": 0x43, "D": 0x44, "E": 0x45, "F": 0x46,
	"G": 0x47, "H": 0x48, "I": 0x49, "J": 0x4A, "K": 0x4B, "L": 0x4C,
	"M": 0x4D, "N": 0x4E, "O": 0x4F, "P": 0x50, "Q": 0x51, "R": 0x52,
	"S": 0x53, "T": 0x54, "U": 0x55, "V": 0x56, "W": 0x57, "X": 0x58,
	"Y": 0x59, "Z": 0x5A,
	"0": 0x30, "1": 0x31, "2": 0x32, "3": 0x33, "4": 0x34,
	"5": 0x35, "6": 0x36, "7": 0x37, "8": 0x38, "9": 0x39,
	"F1": 0x70, "F2": 0x71, "F3": 0x72, "F4": 0x73, "F5": 0x74, "F6": 0x75,
	"F7": 0x76, "F8": 0x77, "F9": 0x78, "F10": 0x79, "F11": 0x7A, "F12": 0x7B,
}

// VKCode returns the virtual-key code of a canonical key name.
func VKCode(key string) (uint32, bool) {
	v, ok := vkCodes[strings.ToUpper(key)]
	return v, ok
}

// ParseCombo parses the canonical editable form ("ctrl+alt+h" in any case,
// with the S28 editor's lenient spaces) into a Combo. It rejects an empty
// string, a missing key, an unknown key, a bare modifier ("Ctrl+Alt") and
// a doubled modifier — the settings surface's validation core.
func ParseCombo(s string) (Combo, error) {
	var out Combo
	s = strings.Join(strings.Fields(s), "")
	if s == "" {
		return out, fmt.Errorf("hotkeys: empty combo")
	}
	parts := strings.Split(s, "+")
	seen := map[string]bool{}
	for i, p := range parts {
		if p == "" {
			return out, fmt.Errorf("hotkeys: empty segment in %q", s)
		}
		switch strings.ToLower(p) {
		case "ctrl", "control":
			if seen["ctrl"] {
				return out, fmt.Errorf("hotkeys: %q repeats Ctrl", s)
			}
			seen["ctrl"] = true
			out.Mod |= ModControl
			continue
		case "alt":
			if seen["alt"] {
				return out, fmt.Errorf("hotkeys: %q repeats Alt", s)
			}
			seen["alt"] = true
			out.Mod |= ModAlt
			continue
		case "shift":
			if seen["shift"] {
				return out, fmt.Errorf("hotkeys: %q repeats Shift", s)
			}
			seen["shift"] = true
			out.Mod |= ModShift
			continue
		case "win", "meta", "super":
			if seen["win"] {
				return out, fmt.Errorf("hotkeys: %q repeats Win", s)
			}
			seen["win"] = true
			out.Mod |= ModWin
			continue
		}
		if i != len(parts)-1 {
			return out, fmt.Errorf("hotkeys: unknown modifier %q in %q", p, s)
		}
		key := strings.ToUpper(p)
		if _, ok := vkCodes[key]; !ok {
			return out, fmt.Errorf("hotkeys: unsupported key %q", p)
		}
		out.Key = key
	}
	if out.Key == "" {
		return out, fmt.Errorf("hotkeys: %q has no key", s)
	}
	return out, nil
}

// Registration is one live combo→action binding.
type Registration struct {
	Action Action
	Combo  Combo
}

// RegistrationError is a failed registration: the action, the combo, and
// the OS error. Conflict marks the "another app already owns this combo"
// class (ERROR_HOTKEY_ALREADY_REGISTERED) so S28's plain message can say
// exactly that; every other failure is generic.
type RegistrationError struct {
	Action   Action
	Combo    Combo
	Conflict bool
	Err      error
}

// Plain renders the user-facing message (§10.1: plain language, EN — the
// settings sheet localizes per the i18n law; this is the log/record form).
func (e *RegistrationError) Plain() string {
	if e.Conflict {
		return fmt.Sprintf("The shortcut %s is already used by Windows or another app — pick a different one.", e.Combo)
	}
	return fmt.Sprintf("The shortcut %s could not be registered: %v", e.Combo, e.Err)
}

func (e *RegistrationError) Error() string {
	return fmt.Sprintf("hotkeys: %s (%s): %v", e.Action, e.Combo, e.Err)
}

// Manager owns the registration set and the action dispatch. It is the
// single seam the app wires: main.go builds one, the Windows backend rides
// RegisterHotKey, tests ride the fake. Rebinding (S28's editor) goes
// through Set — one lock, unregister the old, register the new, report the
// verdict; an unchanged combo is a no-op.
type Manager struct {
	mu     sync.Mutex
	be     Backend
	onFire func(Action)
	onErr  func(*RegistrationError)

	regs   map[Action]Registration
	nextID int
	live   map[int]Action // backend ids → actions
	report []*RegistrationError
}

// Backend is the OS seam: register/unregister one combo by its Windows
// constants (the fake implements it in-memory; backend_windows.go rides
// RegisterHotKey). IDs are the Manager's own; a backend must reject a
// duplicate combo so the conflict class can be reported.
type Backend interface {
	// Register registers (mods, vk) under id. It returns an error whose
	// IsConflict() reports the already-registered class (the real backend
	// maps ERROR_HOTKEY_ALREADY_REGISTERED; the fake maps its own
	// duplicate-combo verdict).
	Register(id int, mods uint32, vk uint32) error
	// Unregister removes id. Idempotent: an unknown id is not an error.
	Unregister(id int)
}

// ConflictError is the backend's already-registered verdict carrier.
type ConflictError struct{ Underlying error }

func (c *ConflictError) Error() string {
	if c.Underlying != nil {
		return c.Underlying.Error()
	}
	return "combo already registered"
}
func (c *ConflictError) IsConflict() bool { return true }

// IsConflictError inspects a backend error for the conflict class.
func IsConflictError(err error) bool {
	type conflict interface{ IsConflict() bool }
	for err != nil {
		if c, ok := err.(conflict); ok && c.IsConflict() {
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// BackendDispatcher is the optional backend seam that receives hotkey
// presses by registration id (the Windows loop's WM_HOTKEY dispatch; the
// fake implements it too). The Manager wires it in New so the app never
// touches the backend's dispatch plumbing.
type BackendDispatcher interface {
	SetDispatch(fn func(id int))
}

// New builds a Manager over a backend. onFire receives the hotkey press
// (the OS thread's dispatch — handlers must be quick or hand off); onErr
// receives every registration failure (the never-silent law).
func New(be Backend, onFire func(Action), onErr func(*RegistrationError)) *Manager {
	if onFire == nil {
		onFire = func(Action) {}
	}
	if onErr == nil {
		onErr = func(*RegistrationError) {}
	}
	m := &Manager{be: be, onFire: onFire, onErr: onErr, regs: map[Action]Registration{}, live: map[int]Action{}}
	if d, ok := be.(BackendDispatcher); ok {
		d.SetDispatch(m.dispatchID)
	}
	return m
}

// DefaultSet is the S13 boot set.
func DefaultSet() []Registration {
	return []Registration{
		{Action: ActionQuickCapture, Combo: DefaultQuickCapture},
		{Action: ActionStickyNote, Combo: DefaultStickyNote},
	}
}

// BootSet builds the Start set from the persisted canonical strings (S28's
// settings persistence round-trip): a missing or empty row is the default,
// and a present-but-unparsable row ALSO falls to the default (a corrupt
// meta row must never lock the boot out of hotkeys entirely — the caller
// logs the fall). The settings sheet persists exactly Combo.String's form,
// so the round-trip is ParseCombo alone.
func BootSet(quick, sticky string) []Registration {
	set := DefaultSet()
	if c, err := ParseCombo(quick); err == nil {
		set[0].Combo = c
	}
	if c, err := ParseCombo(sticky); err == nil {
		set[1].Combo = c
	}
	return set
}

// Start registers the given set (usually DefaultSet). It returns the first
// error and reports EVERY error through OnError — a failed combo never
// blocks the others (§10.1: the app keeps running; the failure surfaces).
func (m *Manager) Start(set []Registration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var first *RegistrationError
	for _, reg := range set {
		if err := m.registerLocked(reg); err != nil {
			if first == nil {
				first = err
			}
		}
	}
	if first != nil {
		return first
	}
	return nil
}

// registerLocked registers one binding and records the verdict. Caller
// holds m.mu.
func (m *Manager) registerLocked(reg Registration) *RegistrationError {
	for a, prev := range m.regs {
		if a != reg.Action && prev.Combo.Equal(reg.Combo) {
			e := &RegistrationError{Action: reg.Action, Combo: reg.Combo, Conflict: true,
				Err: fmt.Errorf("already bound to %s", a)}
			m.recordErr(e)
			return e
		}
	}
	m.nextID++
	id := m.nextID
	vk, ok := VKCode(reg.Combo.Key)
	if !ok { // unreachable through Parse; the guard is for hand-built sets
		e := &RegistrationError{Action: reg.Action, Combo: reg.Combo,
			Err: fmt.Errorf("unsupported key %q", reg.Combo.Key)}
		m.recordErr(e)
		return e
	}
	if err := m.be.Register(id, uint32(reg.Combo.Mod&WinModifiers|ModNoRepeat), vk); err != nil {
		e := &RegistrationError{Action: reg.Action, Combo: reg.Combo, Conflict: IsConflictError(err), Err: err}
		m.recordErr(e)
		return e
	}
	if old, ok := m.regs[reg.Action]; ok {
		m.unregisterLockedAction(old) // a rebind replaces the previous combo
	}
	m.regs[reg.Action] = reg
	m.live[id] = reg.Action
	return nil
}

// unregisterLockedAction removes the live registration backing a binding.
// Caller holds m.mu.
func (m *Manager) unregisterLockedAction(reg Registration) {
	for id, a := range m.live {
		if a == reg.Action && m.regs[a].Combo.Equal(reg.Combo) {
			m.be.Unregister(id)
			delete(m.live, id)
		}
	}
}

func (m *Manager) recordErr(e *RegistrationError) {
	m.report = append(m.report, e)
	m.onErr(e)
}

// Set rebinds one action to a new combo (S28's editor + the instant-apply
// law). An unchanged combo is a no-op success. A failure leaves the OLD
// combo registered and returns the error (never a half-bound state);
// registerLocked handles the old combo's unregistration on success.
func (m *Manager) Set(action Action, combo Combo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if prev, ok := m.regs[action]; ok && prev.Combo.Equal(combo) {
		return nil
	}
	// The typed-nil guard: registerLocked's nil *RegistrationError must
	// never cross into the error interface as a non-nil typed nil.
	if err := m.registerLocked(Registration{Action: action, Combo: combo}); err != nil {
		return err
	}
	return nil
}

// Reset restores the S13 defaults for one action.
func (m *Manager) Reset(action Action) error {
	def := DefaultQuickCapture
	if action == ActionStickyNote {
		def = DefaultStickyNote
	}
	return m.Set(action, def)
}

// Registrations returns a copy of the live bindings (S28's settings read).
func (m *Manager) Registrations() []Registration {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Registration, 0, len(m.regs))
	for _, reg := range m.regs {
		out = append(out, reg)
	}
	return out
}

// RegistrationReport returns every recorded registration failure (the
// never-silent law's read side — S28's plain conflict message).
func (m *Manager) RegistrationReport() []*RegistrationError {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*RegistrationError, len(m.report))
	copy(out, m.report)
	return out
}

// dispatchID maps a backend registration id to its action and fires it —
// the Windows loop's WM_HOTKEY sink (wired through BackendDispatcher in
// New; the fake's Fire uses the same seam).
func (m *Manager) dispatchID(id int) {
	m.mu.Lock()
	action, ok := m.live[id]
	m.mu.Unlock()
	if ok {
		m.fire(action)
	}
}

// fire delivers a hotkey press to the action handler. The backend calls
// it from its message loop; it is exported only for the package's seam
// tests and the backend files.
func (m *Manager) fire(action Action) {
	m.mu.Lock()
	handler := m.onFire
	_, live := m.regs[action]
	m.mu.Unlock()
	if live {
		handler(action)
	}
}

// Close unregisters everything (the shutdown path).
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.live {
		m.be.Unregister(id)
	}
	m.live = map[int]Action{}
	m.regs = map[Action]Registration{}
}
