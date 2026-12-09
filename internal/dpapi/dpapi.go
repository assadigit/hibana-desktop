// Package dpapi — the at-rest wrap for the desktop's two stored secrets
// (HIBANA-DESKTOP-SPEC.md §13, session S29; RECON §2 recorded the gap: both
// were 0600 plaintext, the auth package's own M1-stand-in comments said so).
//
// On Windows both secrets are wrapped with DPAPI (crypt32
// CryptProtectData/CryptUnprotectData, the current-user scope — the same
// protection every Windows credential dialog uses; no key material ever
// touches our code, the OS holds it per-user per-machine). The wrapped form
// is a self-describing container:
//
//	"dpapi1:" <the DPAPI blob>
//
// so a stored file can always be told apart from the LEGACY plaintext form
// the pre-S29 builds wrote. Loading a legacy plaintext file on an available
// platform RE-WRAPS it in place (the spec §13 "a migration that re-wraps
// the existing file" — done at read time, one file, no schema) and reports
// the rewrap so the caller can log its own line.
//
// On non-Windows (the Linux dev/test builds) there is no DPAPI: Wrap is the
// honest passthrough (the file stays plaintext 0600 — never a silent claim
// that something is protected when it is not), and a file that IS wrapped is
// refused with ErrUnavailable rather than misread as a secret.
package dpapi

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// containerPrefix marks the wrapped form (versioned: a future container
// change bumps the digit and migrates the same way legacy files migrate).
const containerPrefix = "dpapi1:"

// ErrUnavailable is returned when a WRAPPED file is read on a platform
// without DPAPI (a Windows data dir mounted under a Linux dev build): the
// bytes are real ciphertext and must never be served as a secret.
var ErrUnavailable = errors.New("dpapi: wrapped secret on a platform without DPAPI support")

// impl is the platform seam: dpapi_windows.go installs the real pair,
// dpapi_other.go leaves them nil. Tests may swap them through SwapForTest.
var (
	protectFn   func([]byte) ([]byte, error)
	unprotectFn func([]byte) ([]byte, error)
)

// Available reports whether the platform can wrap at rest (windows today).
func Available() bool { return protectFn != nil }

// IsWrapped reports whether data carries the wrapped container.
func IsWrapped(data []byte) bool {
	return bytes.HasPrefix(data, []byte(containerPrefix))
}

// Wrap returns the at-rest form of plain: the container around the DPAPI
// blob on an available platform, or plain unchanged on a platform without
// DPAPI (the honest dev/test passthrough — 0600 stays the only protection).
func Wrap(plain []byte) ([]byte, error) {
	if protectFn == nil {
		return append([]byte(nil), plain...), nil
	}
	blob, err := protectFn(plain)
	if err != nil {
		return nil, fmt.Errorf("dpapi: protect: %w", err)
	}
	out := make([]byte, 0, len(containerPrefix)+len(blob))
	out = append(out, containerPrefix...)
	return append(out, blob...), nil
}

// Unwrap returns the secret from its at-rest form. A wrapped container is
// DPAPI-unwrapped; anything else is returned unchanged (the legacy
// plaintext form — the caller owns the re-wrap decision through ReadSecret).
func Unwrap(data []byte) ([]byte, error) {
	if !IsWrapped(data) {
		return append([]byte(nil), data...), nil
	}
	if unprotectFn == nil {
		return nil, ErrUnavailable
	}
	blob := data[len(containerPrefix):]
	plain, err := unprotectFn(blob)
	if err != nil {
		return nil, fmt.Errorf("dpapi: unprotect: %w", err)
	}
	return plain, nil
}

// WriteSecret persists secret at path (0600, dirs created 0755), wrapped
// with DPAPI when the platform has it. The write is write-temp-then-rename
// so a torn write can never leave a half-secret the next read serves.
func WriteSecret(path string, secret []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("dpapi: %w", err)
	}
	atRest, err := Wrap(secret)
	if err != nil {
		return err
	}
	tmp := path + ".part"
	if err := os.WriteFile(tmp, atRest, 0o600); err != nil {
		return fmt.Errorf("dpapi: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("dpapi: %w", err)
	}
	return nil
}

// ReadSecret loads the secret at path. os.ErrNotExist passes through for the
// caller to map (auth: no stored session; update: the anonymous fallback).
// A LEGACY plaintext file (or a fresh non-Windows write — the same bytes) is
// returned as-is; when the platform CAN wrap, it is re-wrapped in place
// (the §13 re-wrap migration) and rewrapped=true so the caller can log its
// own line. An empty file reads as empty — the caller's no-secret grammar
// applies, nothing is invented.
func ReadSecret(path string) (secret []byte, rewrapped bool, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if IsWrapped(data) {
		plain, err := Unwrap(data)
		if err != nil {
			return nil, false, err
		}
		return plain, false, nil
	}
	if protectFn == nil || len(data) == 0 {
		return data, false, nil
	}
	// The legacy plaintext form on a wrappable platform: the one-time
	// in-place re-wrap. A failure here is returned with the secret still
	// readable (only the at-rest hardening is deferred to the next
	// successful write).
	atRest, werr := Wrap(data)
	if werr != nil {
		return data, false, fmt.Errorf("dpapi: rewrap: %w", werr)
	}
	tmp := path + ".part"
	if werr := os.WriteFile(tmp, atRest, 0o600); werr != nil {
		return data, false, fmt.Errorf("dpapi: rewrap: %w", werr)
	}
	if werr := os.Rename(tmp, path); werr != nil {
		_ = os.Remove(tmp)
		return data, false, fmt.Errorf("dpapi: rewrap: %w", werr)
	}
	return data, true, nil
}

// SwapForTest replaces the platform seam for a test and returns the restore
// func. It exists ONLY for tests (the CI Linux lanes exercise the wrap and
// the re-wrap migration through it); production code must never call it.
func SwapForTest(protect, unprotect func([]byte) ([]byte, error)) (restore func()) {
	oldP, oldU := protectFn, unprotectFn
	protectFn, unprotectFn = protect, unprotect
	return func() { protectFn, unprotectFn = oldP, oldU }
}
