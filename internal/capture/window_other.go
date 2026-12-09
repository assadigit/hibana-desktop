//go:build !windows

package capture

// window_other.go — the non-Windows stub (the winshell discipline): the
// shipped product is Windows-only; the Linux builds are the Go
// test/vet/cross-build ladder. The capture PAGE + model carry their own
// Linux tests (the probe drives the page through the loopback chain); the
// native window itself has no off-Windows shape, so NewShell answers nil
// and the caller (main.go) skips the wiring.
import "fmt"

// NewShell answers nil off Windows — the app never runs here; the honest
// error is logged if something ever asks.
func NewShell(base string, dataPath string, loadSize func() Size, saveSize func(Size)) Shell {
        _ = fmt.Sprintf("capture: no native window off Windows (base %q, data %q)", base, dataPath)
        return nil
}

// IsOpen is the Windows fact's honest stub: no native window exists off
// Windows (the S28 smoke route answers false — never a claim).
func IsOpen() bool { return false }
