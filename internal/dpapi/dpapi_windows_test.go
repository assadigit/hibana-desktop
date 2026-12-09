//go:build windows

package dpapi

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestRealDPAPIRoundTrip proves the seam against the OS itself (the windows
// CI lane's own verdict — the Linux lanes only ever see the fake seam).
func TestRealDPAPIRoundTrip(t *testing.T) {
	if !Available() {
		t.Fatal("the windows build must install the real seam")
	}
	secret := []byte("__Host-hibana_session=deadbeef-cafe")
	atRest, err := Wrap(secret)
	if err != nil {
		t.Fatal(err)
	}
	if !IsWrapped(atRest) {
		t.Fatal("the wrapped container must be present")
	}
	if bytes.Contains(atRest, secret) || bytes.Contains(atRest, []byte("deadbeef")) {
		t.Fatal("the DPAPI blob must not contain the plaintext")
	}
	back, err := Unwrap(atRest)
	if err != nil || !bytes.Equal(back, secret) {
		t.Fatalf("real DPAPI round-trip: %q %v", back, err)
	}
}

// TestRealDPAPISessionFile is the §13 at-rest law end to end on the real
// OS: the secret FILE on disk is wrapped, and the legacy plaintext file
// re-wraps in place.
func TestRealDPAPISessionFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.bin")
	if err := WriteSecret(path, []byte("session-token-real")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !IsWrapped(raw) {
		t.Fatalf("the stored secret must be DPAPI-wrapped at rest, got %q", raw)
	}
	if bytes.Contains(raw, []byte("session-token-real")) {
		t.Fatal("the at-rest file must not carry the plaintext")
	}
	got, rewrapped, err := ReadSecret(path)
	if err != nil || rewrapped || string(got) != "session-token-real" {
		t.Fatalf("read back: %q rewrapped=%v err=%v", got, rewrapped, err)
	}

	// The legacy re-wrap: a plaintext file (what every pre-S29 build wrote)
	// migrates on the next read.
	legacy := filepath.Join(t.TempDir(), "github-token")
	if err := os.WriteFile(legacy, []byte("ghp_legacyplaintext0000"), 0o600); err != nil {
		t.Fatal(err)
	}
	got2, rewrapped2, err := ReadSecret(legacy)
	if err != nil || string(got2) != "ghp_legacyplaintext0000" || !rewrapped2 {
		t.Fatalf("legacy migration: %q rewrapped=%v err=%v", got2, rewrapped2, err)
	}
	raw2, _ := os.ReadFile(legacy)
	if !IsWrapped(raw2) || bytes.Contains(raw2, []byte("ghp_legacy")) {
		t.Fatalf("the legacy file must be re-wrapped in place: %q", raw2)
	}
}
