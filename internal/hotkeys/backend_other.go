//go:build !windows

package hotkeys

// backend_other.go — the non-Windows stub (the winshell discipline): the
// shipped product is Windows-only, but the Go test/vet/cross-build ladder
// runs on Linux. The FAKE backend (hotkeys_test.go) carries the Linux
// tests of the whole Manager lifecycle; this stub only makes an
// OS-flavored construction available for parity where the app needs one,
// reporting the boundary honestly.
import "fmt"

// NewBackend returns the honest non-Windows answer: there is no
// RegisterHotKey off Windows. Use the fake for tests.
func NewBackend() *StubBackend { return &StubBackend{} }

// StubBackend fails every registration with the platform verdict.
type StubBackend struct{}

// Register always fails: Windows-only.
func (s *StubBackend) Register(id int, mods uint32, vk uint32) error {
	return fmt.Errorf("hotkeys: RegisterHotKey is Windows-only (id=%d mods=0x%x vk=0x%x)", id, mods, vk)
}

// Unregister is a no-op (nothing was ever registered).
func (s *StubBackend) Unregister(id int) {}

// SetDispatch is a no-op (nothing will ever dispatch).
func (s *StubBackend) SetDispatch(fn func(id int)) {}

// Stop is a no-op (no loop was ever started).
func (s *StubBackend) Stop() {}

// Run is the honest no-loop: it blocks never (nothing registers off
// Windows), and answers the loop's own exit shape.
func (s *StubBackend) Run() error { return fmt.Errorf("hotkeys: no RegisterHotKey loop off Windows") }
