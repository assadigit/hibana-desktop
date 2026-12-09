//go:build !windows

package main

// smoke_hooks_other.go — the S28 smoke hooks' non-Windows stubs (the
// winshell discipline): the real-window arm is Windows-only; the Linux
// ladder still vets + tests the ROUTING grammar (smoke_hooks_test.go), so
// the two facts answer honestly instead of claiming.
import "hibana/desktop/internal/hotkeys"

// fireCombo never fires off Windows — the honest false (the smoke route
// answers 501 with the reason, never a pass claim).
func fireCombo(mod hotkeys.Modifiers, key string) bool { return false }

// mainWindowVisible answers false off Windows (no wails window exists
// here — the app itself is the Windows product).
func mainWindowVisible() bool { return false }
