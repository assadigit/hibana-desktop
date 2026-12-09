//go:build windows

package main

// smoke_hooks_windows.go — the S28 smoke hooks' Win32 half: the synthesized
// keybd_event press (the synthetic-key test's own recipe — the OS itself
// routes the press through RegisterHotKey → WM_HOTKEY → the Manager) and
// the main window's visibility truth (FindWindow by the app's own title +
// IsWindowVisible — the tray-hidden + never-restore assertions' surface).
import (
	"syscall"
	"unsafe"

	"hibana/desktop/internal/hotkeys"
)

var (
	smokeU32 = syscall.NewLazyDLL("user32.dll")

	pKeybdEvent      = smokeU32.NewProc("keybd_event")
	pFindWindowW     = smokeU32.NewProc("FindWindowW")
	pIsWindowVisible = smokeU32.NewProc("IsWindowVisible")
)

const (
	smokeVkShift = 0x10
	smokeVkCtrl  = 0x11
	smokeVkMenu  = 0x12 // Alt
	smokeVkLWin  = 0x5B

	smokeKeyeventfKeyup = 0x0002
)

// fireCombo synthesizes the combo's real key press: every modifier down,
// the key down, then everything up in reverse (the synthetic-key test's
// scan order). keybd_event feeds the session's input queue — thread-safe
// from the smoke route's goroutine.
func fireCombo(mod hotkeys.Modifiers, key string) bool {
	vk, ok := hotkeys.VKCode(key)
	if !ok {
		return false
	}
	var downs []uintptr
	if mod&hotkeys.ModControl != 0 {
		downs = append(downs, smokeVkCtrl)
	}
	if mod&hotkeys.ModAlt != 0 {
		downs = append(downs, smokeVkMenu)
	}
	if mod&hotkeys.ModShift != 0 {
		downs = append(downs, smokeVkShift)
	}
	if mod&hotkeys.ModWin != 0 {
		downs = append(downs, smokeVkLWin)
	}
	for _, v := range downs {
		_, _, _ = pKeybdEvent.Call(v, 0, 0, 0)
	}
	_, _, _ = pKeybdEvent.Call(uintptr(vk), 0, 0, 0)
	_, _, _ = pKeybdEvent.Call(uintptr(vk), 0, smokeKeyeventfKeyup, 0)
	for i := len(downs) - 1; i >= 0; i-- {
		_, _, _ = pKeybdEvent.Call(downs[i], 0, smokeKeyeventfKeyup, 0)
	}
	return true
}

// mainWindowVisible answers the main window's visibility truth. The wails
// v2.17 runtime exposes no WindowIsVisible (module-verified), so the smoke
// reads the OS's own state: FindWindow by the title main.go sets on the
// options ("Hibana Kanban") + IsWindowVisible — the exact fact the
// tray-hidden round asserts (WindowHide is a plain ShowWindow(SW_HIDE)).
func mainWindowVisible() bool {
	title, err := syscall.UTF16PtrFromString("Hibana Kanban")
	if err != nil {
		return false
	}
	hwnd, _, _ := pFindWindowW.Call(0, uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		return false
	}
	v, _, _ := pIsWindowVisible.Call(hwnd)
	return v != 0
}
