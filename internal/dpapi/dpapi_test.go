package dpapi

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeWrap is a reversible stand-in for the platform seam (a byte flip: the
// point is exercising the container + migration logic, not cryptography —
// the real DPAPI round-trip is dpapi_windows_test.go, run by the windows
// CI lane).
func fakeWrap(b []byte) ([]byte, error) {
	out := make([]byte, len(b))
	for i, c := range b {
		out[i] = c ^ 0x5a
	}
	return out, nil
}

func TestContainerGrammar(t *testing.T) {
	restore := SwapForTest(fakeWrap, fakeWrap)
	defer restore()

	if !Available() {
		t.Fatal("Available() must be true with the seam installed")
	}
	if IsWrapped([]byte("plain-legacy-token")) {
		t.Fatal("a legacy plaintext form must not read as wrapped")
	}
	w, err := Wrap([]byte("secret-session-token"))
	if err != nil {
		t.Fatal(err)
	}
	if !IsWrapped(w) {
		t.Fatalf("Wrap must produce the wrapped container: %q", w)
	}
	if bytes.Contains(w, []byte("secret-session-token")) {
		t.Fatal("the wrapped form must not contain the plaintext (with a real seam this is the whole point)")
	}
	p, err := Unwrap(w)
	if err != nil || string(p) != "secret-session-token" {
		t.Fatalf("Unwrap round-trip: %q %v", p, err)
	}
	// The legacy form passes through Unwrap unchanged.
	p, err = Unwrap([]byte("legacy"))
	if err != nil || string(p) != "legacy" {
		t.Fatalf("legacy passthrough: %q %v", p, err)
	}
}

func TestWriteReadRoundTrip(t *testing.T) {
	restore := SwapForTest(fakeWrap, fakeWrap)
	defer restore()

	path := filepath.Join(t.TempDir(), "nested", "secret.bin")
	if err := WriteSecret(path, []byte("tok-1")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !IsWrapped(raw) {
		t.Fatalf("the stored file must be wrapped, got %q", raw)
	}
	if runtime.GOOS != "windows" && raw != nil {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("stored file perms = %v (%v), want 0600", info.Mode().Perm(), err)
		}
	}
	got, rewrapped, err := ReadSecret(path)
	if err != nil || rewrapped || string(got) != "tok-1" {
		t.Fatalf("ReadSecret: %q rewrapped=%v err=%v", got, rewrapped, err)
	}

	// A missing file passes os.ErrNotExist through (the caller's no-secret
	// grammar — never invented here).
	if _, _, err := ReadSecret(filepath.Join(t.TempDir(), "absent.bin")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file must surface os.ErrNotExist, got %v", err)
	}
}

// TestRewrapMigration is the §13 law: a LEGACY plaintext file on an
// available platform is re-wrapped IN PLACE at read time, the secret still
// reads, and the second read sees the wrapped form (idempotent — no
// double-wrap, no rewrap storm).
func TestRewrapMigration(t *testing.T) {
	restore := SwapForTest(fakeWrap, fakeWrap)
	defer restore()

	path := filepath.Join(t.TempDir(), "secret.bin")
	if err := os.WriteFile(path, []byte("legacy-plaintext-token"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, rewrapped, err := ReadSecret(path)
	if err != nil || string(got) != "legacy-plaintext-token" || !rewrapped {
		t.Fatalf("migration read: %q rewrapped=%v err=%v", got, rewrapped, err)
	}
	raw, _ := os.ReadFile(path)
	if !IsWrapped(raw) {
		t.Fatal("the file must be re-wrapped in place")
	}
	if bytes.Contains(raw, []byte("legacy-plaintext-token")) {
		t.Fatal("the re-wrapped file must not contain the plaintext")
	}
	// The second read: no rewrap report, same secret.
	got2, rewrapped2, err := ReadSecret(path)
	if err != nil || string(got2) != "legacy-plaintext-token" || rewrapped2 {
		t.Fatalf("second read: %q rewrapped=%v err=%v", got2, rewrapped2, err)
	}
}

// TestUnavailablePlatform is the honest-stub law on the OTHER side: a
// wrapped file read without a seam is refused with ErrUnavailable (the
// bytes are ciphertext — serving them as a secret would be the lie).
func TestUnavailablePlatform(t *testing.T) {
	restore := SwapForTest(fakeWrap, fakeWrap)
	defer restore()
	wrapped, err := Wrap([]byte("tok-x"))
	if err != nil {
		t.Fatal(err)
	}
	restore()

	if Available() {
		t.Skip("this arm needs the seam absent (the real non-windows build)")
	}
	if _, err := Unwrap(wrapped); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("wrapped file without a seam must refuse with ErrUnavailable, got %v", err)
	}
	// The passthrough law: Wrap on a platform without DPAPI is plaintext.
	p, err := Wrap([]byte("plain-keep"))
	if err != nil || string(p) != "plain-keep" {
		t.Fatalf("passthrough: %q %v", p, err)
	}
	// A legacy plaintext file still reads (rewrap is skipped — nothing to
	// rewrap onto), and reports no rewrap.
	path := filepath.Join(t.TempDir(), "s.bin")
	if err := os.WriteFile(path, []byte("legacy"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, rewrapped, err := ReadSecret(path)
	if err != nil || string(got) != "legacy" || rewrapped {
		t.Fatalf("legacy read without seam: %q rewrapped=%v err=%v", got, rewrapped, err)
	}
}

// TestRewrapFailureKeepsSecretReadable — a failed re-wrap (the disk refuses
// the swap) must still return the secret with the error named: the at-rest
// hardening defers to the next write, the session never dies for it.
func TestRewrapFailureKeepsSecretReadable(t *testing.T) {
	badDir := t.TempDir()
	path := filepath.Join(badDir, "secret.bin")
	if err := os.WriteFile(path, []byte("legacy-tok"), 0o600); err != nil {
		t.Fatal(err)
	}
	restore := SwapForTest(func(b []byte) ([]byte, error) {
		return nil, errors.New("boom")
	}, fakeWrap)
	defer restore()
	got, _, err := ReadSecret(path)
	if err == nil {
		t.Fatal("the failed rewrap must surface its error")
	}
	if string(got) != "legacy-tok" {
		t.Fatalf("the secret must still read on rewrap failure: %q", got)
	}
}
