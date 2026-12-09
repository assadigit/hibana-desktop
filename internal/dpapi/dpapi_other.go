//go:build !windows

// dpapi_other.go — the honest non-Windows stub: no DPAPI exists on this
// platform, so the seam installs NOTHING (Available() answers false, Wrap is
// the plaintext passthrough, and a wrapped file is refused with
// ErrUnavailable instead of being misread as a secret). The Linux dev/test
// builds keep the 0600 file (never a silent claim of protection).
package dpapi

// protectFn/unprotectFn stay nil — see dpapi.go.
