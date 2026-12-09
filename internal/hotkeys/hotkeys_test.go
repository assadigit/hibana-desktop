package hotkeys

// hotkeys_test.go — the FAKE-backend tests (spec §15A row S27's exit check
// "unit tests green": the hotkey wrapper). The fake carries the whole
// Manager lifecycle on Linux; the real RegisterHotKey surface is exercised
// only on Windows (the CI windows lane's own go test run + the
// synthetic-key test — recorded honestly in the S27 row).
import (
	"errors"
	"sync"
	"testing"
)

// fakeBackend is the in-memory Backend: registers by (mods,vk) with
// duplicate-combo conflict detection (the RegisterHotKey law), fires
// through the Manager-wired dispatch, and can be made to fail a combo to
// prove the never-silent law's generic arm.
type fakeBackend struct {
	mu       sync.Mutex
	live     map[int]uint64 // id → (mods<<32)|vk
	combos   map[uint64]int
	nextFail map[uint64]error // comboKey → one-shot failure
	fired    []int
	dispatch func(id int)
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{live: map[int]uint64{}, combos: map[uint64]int{}, nextFail: map[uint64]error{}}
}

func (f *fakeBackend) Register(id int, mods uint32, vk uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := comboKeyTest(mods, vk)
	if err, ok := f.nextFail[key]; ok {
		delete(f.nextFail, key)
		return err
	}
	if other, dup := f.combos[key]; dup {
		return &ConflictError{Underlying: errors.New("fake: combo held by id " + itoa(other))}
	}
	f.live[id] = key
	f.combos[key] = id
	return nil
}

func (f *fakeBackend) Unregister(id int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if key, ok := f.live[id]; ok {
		delete(f.live, id)
		if f.combos[key] == id {
			delete(f.combos, key)
		}
	}
}

func (f *fakeBackend) SetDispatch(fn func(id int)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dispatch = fn
}

// Fire simulates the OS posting WM_HOTKEY for a live id.
func (f *fakeBackend) Fire(id int) {
	f.mu.Lock()
	_, live := f.live[id]
	fn := f.dispatch
	f.mu.Unlock()
	if live && fn != nil {
		fn(id)
	}
}

// liveCount reports the backend's live registration count.
func (f *fakeBackend) liveCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.live)
}

// comboKeyTest identifies a registration by its PHYSICAL combo — MOD_NOREPEAT
// stripped (the same law as backend_windows.go's comboKey: the repeat flag is
// never part of the keys; the fake's conflict verdict must match the OS's).
func comboKeyTest(mods, vk uint32) uint64 {
	return uint64(mods&uint32(WinModifiers))<<32 | uint64(vk)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// ---------------------------------------------------------------- the model

func TestDefaults(t *testing.T) {
	if got := DefaultQuickCapture.String(); got != "Ctrl+Alt+H" {
		t.Fatalf("DefaultQuickCapture = %q, want Ctrl+Alt+H", got)
	}
	if got := DefaultStickyNote.String(); got != "Ctrl+Alt+N" {
		t.Fatalf("DefaultStickyNote = %q, want Ctrl+Alt+N", got)
	}
	set := DefaultSet()
	if len(set) != 2 || set[0].Action != ActionQuickCapture || set[1].Action != ActionStickyNote {
		t.Fatalf("DefaultSet = %+v", set)
	}
}

func TestModifierBitsMatchWindows(t *testing.T) {
	// The pinned MOD_* values (winuser.h): the fake and the real backend
	// share ONE mapping, so this is the parity pin for the whole seam.
	cases := []struct {
		m   Modifiers
		win uint32
	}{
		{ModAlt, 0x0001}, {ModControl, 0x0002}, {ModShift, 0x0004},
		{ModWin, 0x0008}, {ModNoRepeat, 0x4000},
	}
	for _, c := range cases {
		if uint32(c.m) != c.win {
			t.Fatalf("modifier %d = 0x%x, want 0x%x", c.m, c.m, c.win)
		}
	}
}

func TestVKCodes(t *testing.T) {
	if vk, ok := VKCode("H"); !ok || vk != 0x48 {
		t.Fatalf("VKCode(H) = 0x%x, %v; want 0x48", vk, ok)
	}
	if vk, ok := VKCode("N"); !ok || vk != 0x4E {
		t.Fatalf("VKCode(N) = 0x%x, %v; want 0x4E", vk, ok)
	}
	if vk, ok := VKCode("F5"); !ok || vk != 0x74 {
		t.Fatalf("VKCode(F5) = 0x%x, %v; want 0x74", vk, ok)
	}
	if _, ok := VKCode("€"); ok {
		t.Fatal("VKCode(€) accepted an unsupported key")
	}
}

func TestParseComboRoundTrip(t *testing.T) {
	good := map[string]Combo{
		"Ctrl+Alt+H":     {Mod: ModControl | ModAlt, Key: "H"},
		"ctrl+alt+n":     {Mod: ModControl | ModAlt, Key: "N"},
		"CTRL+SHIFT+7":   {Mod: ModControl | ModShift, Key: "7"},
		"Ctrl + Alt + H": {Mod: ModControl | ModAlt, Key: "H"},
		"Win+F9":         {Mod: ModWin, Key: "F9"},
		"shift+alt+q":    {Mod: ModShift | ModAlt, Key: "Q"},
	}
	for in, want := range good {
		got, err := ParseCombo(in)
		if err != nil {
			t.Fatalf("ParseCombo(%q): %v", in, err)
		}
		if !got.Equal(want) {
			t.Fatalf("ParseCombo(%q) = %+v, want %+v", in, got, want)
		}
		if got.String() != want.String() {
			t.Fatalf("round-trip %q → %+v → %q, want %q", in, got, got.String(), want.String())
		}
	}
	bad := []string{"", "Ctrl+Alt", "Ctrl+Alt+", "Ctrl+Ctrl+H", "Ctrl+Alt+!", "Ctrl+Alt+H+X", "Win", "Ctrl+Nope+H"}
	for _, in := range bad {
		if _, err := ParseCombo(in); err == nil {
			t.Fatalf("ParseCombo(%q) accepted an invalid combo", in)
		}
	}
}

// ------------------------------------------------------- the manager + fake

func TestStartDefaultsAndFire(t *testing.T) {
	be := newFakeBackend()
	var mu sync.Mutex
	fired := []Action{}
	mgr := New(be, func(a Action) {
		mu.Lock()
		fired = append(fired, a)
		mu.Unlock()
	}, func(e *RegistrationError) {
		t.Errorf("never-silent law tripped on the default set: %v", e)
	})
	if err := mgr.Start(DefaultSet()); err != nil {
		t.Fatalf("Start(defaults): %v", err)
	}
	if n := be.liveCount(); n != 2 {
		t.Fatalf("backend live = %d, want 2", n)
	}
	// The manager's ids are known: 1 = quick_capture, 2 = sticky_note.
	be.Fire(1)
	be.Fire(2)
	mu.Lock()
	defer mu.Unlock()
	if len(fired) != 2 || fired[0] != ActionQuickCapture || fired[1] != ActionStickyNote {
		t.Fatalf("fired = %v, want [quick_capture sticky_note]", fired)
	}
	mgr.Close()
	if n := be.liveCount(); n != 0 {
		t.Fatalf("after Close backend live = %d, want 0", n)
	}
}

func TestStartConflictNeverSilent(t *testing.T) {
	be := newFakeBackend()
	// Pre-own Ctrl+Alt+H as "another app" (id 99).
	if err := be.Register(99, uint32(ModControl|ModAlt), 0x48); err != nil {
		t.Fatalf("pre-owning the combo: %v", err)
	}
	var errs []*RegistrationError
	mgr := New(be, func(Action) {}, func(e *RegistrationError) { errs = append(errs, e) })
	if err := mgr.Start(DefaultSet()); err == nil {
		t.Fatal("Start must fail when the quick-capture combo is taken")
	}
	if len(errs) != 1 {
		t.Fatalf("OnError fired %d times, want 1 (%v)", len(errs), errs)
	}
	e := errs[0]
	if !e.Conflict || e.Action != ActionQuickCapture || e.Combo.Key != "H" {
		t.Fatalf("conflict verdict wrong: %+v", e)
	}
	if msg := e.Plain(); msg == "" || !contains(msg, "already used") {
		t.Fatalf("plain message = %q", msg)
	}
	// The OTHER combo still registered (a failed combo never blocks the rest).
	if n := be.liveCount(); n != 2 { // the pre-owned 99 + sticky_note
		t.Fatalf("backend live = %d, want 2", n)
	}
}

func TestStartGenericFailureReported(t *testing.T) {
	be := newFakeBackend()
	// Make the sticky-note registration fail generically (not a conflict).
	be.nextFail[comboKeyTest(uint32(ModControl|ModAlt), 0x4E)] = errors.New("boom")
	var errs []*RegistrationError
	mgr := New(be, func(Action) {}, func(e *RegistrationError) { errs = append(errs, e) })
	if err := mgr.Start(DefaultSet()); err == nil {
		t.Fatal("Start must fail when a registration fails")
	}
	if len(errs) != 1 || errs[0].Conflict {
		t.Fatalf("generic failure misreported: %+v", errs)
	}
	if n := be.liveCount(); n != 1 { // only quick_capture landed
		t.Fatalf("backend live = %d, want 1", n)
	}
	if len(mgr.RegistrationReport()) != 1 {
		t.Fatalf("RegistrationReport = %d, want 1", len(mgr.RegistrationReport()))
	}
}

func TestSetRebindAndReset(t *testing.T) {
	be := newFakeBackend()
	var errs []*RegistrationError
	mgr := New(be, func(Action) {}, func(e *RegistrationError) { errs = append(errs, e) })
	if err := mgr.Start(DefaultSet()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// Rebind quick capture to Ctrl+Alt+J.
	if err := mgr.Set(ActionQuickCapture, Combo{Mod: ModControl | ModAlt, Key: "J"}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	// The old combo is gone, the new one fires.
	if _, ok := be.combos[comboKeyTest(uint32(ModControl|ModAlt), 0x48)]; ok {
		t.Fatal("Ctrl+Alt+H still registered after the rebind")
	}
	var fired []Action
	var mu sync.Mutex
	mgr.onFire = func(a Action) { mu.Lock(); fired = append(fired, a); mu.Unlock() }
	// Find the id of the new combo through the backend's combos map.
	if id, ok := be.combos[comboKeyTest(uint32(ModControl|ModAlt), 0x4A)]; !ok {
		t.Fatal("Ctrl+Alt+J not registered")
	} else {
		be.Fire(id)
	}
	mu.Lock()
	if len(fired) != 1 || fired[0] != ActionQuickCapture {
		t.Fatalf("fired = %v, want [quick_capture]", fired)
	}
	mu.Unlock()

	// Rebinding onto the OTHER action's combo is a conflict, and the old
	// binding survives untouched.
	if err := mgr.Set(ActionQuickCapture, DefaultStickyNote); err == nil {
		t.Fatal("rebind onto the other action's combo must conflict")
	}
	regs := mgr.Registrations()
	if len(regs) != 2 {
		t.Fatalf("registrations = %d, want 2", len(regs))
	}

	// An unchanged combo is a no-op.
	if err := mgr.Set(ActionQuickCapture, Combo{Mod: ModControl | ModAlt, Key: "J"}); err != nil {
		t.Fatalf("no-op Set: %v", err)
	}
	// Reset restores the default.
	if err := mgr.Reset(ActionQuickCapture); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if _, ok := be.combos[comboKeyTest(uint32(ModControl|ModAlt), 0x48)]; !ok {
		t.Fatal("Ctrl+Alt+H not re-registered by Reset")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	be := newFakeBackend()
	mgr := New(be, func(Action) {}, func(*RegistrationError) {})
	if err := mgr.Start(DefaultSet()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	mgr.Close()
	mgr.Close() // second Close must not panic (unregister of already-gone ids)
	if n := be.liveCount(); n != 0 {
		t.Fatalf("backend live = %d after double Close, want 0", n)
	}
}

// TestBootSet — the S28 settings persistence round-trip's boot half: the
// persisted canonical strings (what the settings sheet writes through
// Combo.String) rebuild the Start set; missing rows are the defaults, and
// a corrupt row falls to the default without ever failing the boot (the
// caller logs the fall).
func TestBootSet(t *testing.T) {
	set := BootSet("", "")
	if len(set) != 2 || !set[0].Combo.Equal(DefaultQuickCapture) || !set[1].Combo.Equal(DefaultStickyNote) {
		t.Fatalf("empty rows must be the defaults: %+v", set)
	}

	set = BootSet("Ctrl+Shift+H", "Ctrl+Alt+9")
	if !set[0].Combo.Equal(Combo{Mod: ModControl | ModShift, Key: "H"}) {
		t.Fatalf("quick = %+v", set[0].Combo)
	}
	if !set[1].Combo.Equal(Combo{Mod: ModControl | ModAlt, Key: "9"}) {
		t.Fatalf("sticky = %+v", set[1].Combo)
	}

	// A corrupt row falls to the default; the sibling still rides.
	set = BootSet("Ctrl+Alt+Ctrl+X", "Ctrl+Shift+M")
	if !set[0].Combo.Equal(DefaultQuickCapture) {
		t.Fatalf("corrupt quick = %+v, want the default", set[0].Combo)
	}
	if !set[1].Combo.Equal(Combo{Mod: ModControl | ModShift, Key: "M"}) {
		t.Fatalf("sticky = %+v", set[1].Combo)
	}

	// The whole round-trip: what a successful rebind persists is what
	// BootSet reads back.
	rebound := "Ctrl+Alt+J"
	if c, err := ParseCombo(rebound); err != nil {
		t.Fatalf("parse: %v", err)
	} else if got := BootSet(c.String(), DefaultStickyNote.String())[0].Combo.String(); got != rebound {
		t.Fatalf("round-trip = %q, want %q", got, rebound)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
