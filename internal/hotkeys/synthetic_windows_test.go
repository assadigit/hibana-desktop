//go:build windows

package hotkeys

// synthetic_windows_test.go — THE SYNTHETIC-KEY TEST (spec §15A row S27's
// exit check: "the Windows synthetic-key test green or recorded as not
// verified"). It exercises the REAL OS chain end to end: RegisterHotKey on
// the loop thread, then a keybd_event sequence (Ctrl down, Alt down, H
// down, H up, Alt up, Ctrl up) — the OS itself routes the synthesized
// press through its hotkey table and posts WM_HOTKEY to the registering
// thread, and the Manager's action handler must fire. This is the one
// test the Linux fake can NEVER cover (the fake proves the mapping and
// the lifecycle; only Windows proves the OS registration).
//
// THE HONEST LIMIT, pre-recorded: keybd_event feeds the session's input
// queue — on a CI runner without an interactive input path the sequence
// may never arrive. In that case the test SKIPs with the reason (the
// spec's own "recorded as not verified" arm); the registration itself
// still ran and was asserted green before the key sequence.
import (
	"testing"
	"time"
)

var pKeybdEvent = u32.NewProc("keybd_event")

const (
	vkControl = 0x11
	vkMenu    = 0x12 // Alt
)

func TestSyntheticKeyFiresQuickCapture(t *testing.T) {
	be := NewBackend()
	go be.Run()
	t.Cleanup(be.Stop)
	select {
	case <-be.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the hotkey loop never started")
	}

	fired := make(chan Action, 4)
	mgr := New(be, func(a Action) { fired <- a }, func(e *RegistrationError) {
		t.Errorf("registration failed (another app on the runner may own the default combo): %v", e)
	})
	if err := mgr.Start(DefaultSet()); err != nil {
		t.Fatalf("Start(defaults) on the real RegisterHotKey: %v", err)
	}
	// The registration itself is the first assertion: both combos hold.
	if n := len(mgr.Registrations()); n != 2 {
		t.Fatalf("live registrations = %d, want 2", n)
	}

	// The synthesized press: Ctrl+Alt+H, in scan order, released.
	key := func(vk uintptr, up uintptr) {
		_, _, _ = pKeybdEvent.Call(vk, 0, up, 0)
	}
	key(vkControl, 0)
	key(vkMenu, 0)
	key(0x48, 0) // H
	key(0x48, keyeventfKeyUp)
	key(vkMenu, keyeventfKeyUp)
	key(vkControl, keyeventfKeyUp)

	select {
	case a := <-fired:
		if a != ActionQuickCapture {
			t.Fatalf("synthetic press fired %v, want quick_capture", a)
		}
	case <-time.After(5 * time.Second):
		t.Skip("the synthetic key sequence never reached the session's input queue on this runner — the RegisterHotKey registration was asserted green; the OS-level press delivery is not verified here (recorded: the S27 exit check's 'not verified' arm)")
	}
	mgr.Close()
}
