package auth

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/dpapi"
)

func TestFileStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	fs := &FileStore{Path: filepath.Join(dir, "session.bin")}
	if tok, err := fs.LoadSession(); err != nil || tok != "" {
		t.Fatalf("empty store should read ('',nil): %q %v", tok, err)
	}
	if err := fs.SaveSession("tok-123"); err != nil {
		t.Fatal(err)
	}
	// The file must exist with 0600 perms on POSIX (sensitive local state).
	// Windows ignores POSIX write bits (the real protection there is the
	// per-user ACL on %LOCALAPPDATA% — hardened for real by the M5 DPAPI
	// wiring per WINDOWS-PACKAGING-PLAN §8), so only existence is asserted.
	info, err := os.Stat(fs.Path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("session file perms = %v, want 0600", info.Mode().Perm())
	}
	if tok, err := fs.LoadSession(); err != nil || tok != "tok-123" {
		t.Fatalf("round-trip: %q %v", tok, err)
	}
	if err := fs.Clear(); err != nil {
		t.Fatal(err)
	}
	if tok, err := fs.LoadSession(); err != nil || tok != "" {
		t.Fatalf("clear: %q %v", tok, err)
	}
}

func TestRestoreValidatesAndClearsDeadSessions(t *testing.T) {
	// A server that 401s every /me: the stored token is dead → Restore clears
	// it and reports false (the login path runs).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	fs := &FileStore{Path: filepath.Join(t.TempDir(), "session.bin")}
	if err := fs.SaveSession("dead-token"); err != nil {
		t.Fatal(err)
	}
	me, live, err := Restore(context.Background(), c, fs)
	if err != nil || live {
		t.Fatalf("dead session: live=%v err=%v", live, err)
	}
	if me != nil {
		t.Fatal("dead session must return a nil identity")
	}
	if tok, _ := fs.LoadSession(); tok != "" {
		t.Fatal("Restore must Clear a dead session")
	}
}

func TestRestoreReturnsTheIdentityOnALiveSession(t *testing.T) {
	// A live stored token validates against /me and comes back WITH the
	// identity — the bridge's boot snapshot (AuthState) needs the
	// email/language_pref so the login card's visibility and the island's
	// language hook resolve before any island code runs.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie(api.SessionCookie)
		if err != nil || ck.Value == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		_, _ = w.Write([]byte(`{"user":{"id":"u1","username":"user","email":"user@example.com","role":"member","language_pref":"fa","calendar_pref":"gregorian"}}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	fs := &FileStore{Path: filepath.Join(t.TempDir(), "session.bin")}
	if err := fs.SaveSession("live-token"); err != nil {
		t.Fatal(err)
	}
	me, live, err := Restore(context.Background(), c, fs)
	if err != nil || !live {
		t.Fatalf("live session: live=%v err=%v", live, err)
	}
	if me == nil || me.User.Email != "user@example.com" || me.User.LanguagePref != "fa" {
		t.Fatalf("identity lost: %+v", me)
	}
	// The token rode into the jar (the client is session-live immediately).
	if c.SessionToken() != "live-token" {
		t.Fatalf("jar token: %q", c.SessionToken())
	}
}

func TestRestoreWithoutStoredSessionIsQuiet(t *testing.T) {
	c, _ := api.New("https://hibana.example")
	fs := &FileStore{Path: filepath.Join(t.TempDir(), "session.bin")}
	me, live, err := Restore(context.Background(), c, fs)
	if err != nil || live || me != nil {
		t.Fatalf("empty store: me=%v live=%v err=%v", me, live, err)
	}
}

// TestRestorePresumesLiveWhenTheTransportFails — THE D-01 OFFLINE ARM
// (offline-1to1 Phase 0, G1): a stored token whose Me() probe dies at the
// TRANSPORT level (the server is unreachable — no answer at all) comes back
// PRESUMED-LIVE (nil identity, live=true, no error), and the stored token is
// NOT cleared: the boot opens straight into the warm mirror and the 401
// relogin path owns the token the moment a round can reach the server.
func TestRestorePresumesLiveWhenTheTransportFails(t *testing.T) {
	// A server that accepts the connection then kills it (hijack+close)
	// for every request: the client sees a bare transport failure, never
	// a status — the offline shape the S18 fault proxy produces with the
	// upstream dead.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, herr := hj.Hijack(); herr == nil {
				_ = conn.Close()
				return
			}
		}
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	fs := &FileStore{Path: filepath.Join(t.TempDir(), "session.bin")}
	if err := fs.SaveSession("warm-token"); err != nil {
		t.Fatal(err)
	}
	me, live, err := Restore(context.Background(), c, fs)
	if err != nil {
		t.Fatalf("the transport arm must not surface an error (presumed-live is the outcome, not a failure): %v", err)
	}
	if !live {
		t.Fatal("a stored session offline must be PRESUMED-LIVE (live=true) — the login card must never block a warm mirror offline (G1)")
	}
	if me != nil {
		t.Fatal("the presumed-live arm carries no live identity (nil) — the caller seeds from the chrome cache")
	}
	// The token survives the offline boot — presumed-live never clears it.
	if tok, _ := fs.LoadSession(); tok != "warm-token" {
		t.Fatalf("presumed-live must NOT clear the stored session: %q", tok)
	}
	// The token rode into the jar (the client is session-live for the
	// offline boot — Lane B and the queued writes ride it).
	if c.SessionToken() != "warm-token" {
		t.Fatalf("jar token: %q", c.SessionToken())
	}
}

// TestRestoreKeepsTheLoginCardWhenTheServerAnswersNon401 — the other side of
// the honest semantics: a server that ANSWERS (5xx/429) is reachable and
// merely failing; the session is unproven, the login card is the boot, and
// the error surfaces. Presumed-live is the OFFLINE arm, never a
// skip-the-check-forever arm.
func TestRestoreKeepsTheLoginCardWhenTheServerAnswersNon401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal"}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	fs := &FileStore{Path: filepath.Join(t.TempDir(), "session.bin")}
	if err := fs.SaveSession("some-token"); err != nil {
		t.Fatal(err)
	}
	me, live, err := Restore(context.Background(), c, fs)
	if err == nil {
		t.Fatal("a server-answered non-401 must surface its error")
	}
	if live || me != nil {
		t.Fatalf("server answered non-401: me=%v live=%v — the login card is the honest boot", me, live)
	}
	// Not a 401 — the store is NOT cleared (the session may still be live).
	if tok, _ := fs.LoadSession(); tok != "some-token" {
		t.Fatalf("a non-401 answer must not clear the session: %q", tok)
	}
}

// TestMeFromChromeBody — the presumed-live boot's identity seed: the
// mirror's verbatim /api/auth/me capture parses back into the Me identity
// (the language stamp + the bridge's AuthState user); a drifted or empty
// body degrades to nil — never a fabricated identity.
func TestMeFromChromeBody(t *testing.T) {
	good := []byte(`{"user":{"id":"u1","username":"ali","email":"ali@example.com","role":"member","language_pref":"fa","calendar_pref":"gregorian"}}`)
	me := MeFromChromeBody(good)
	if me == nil {
		t.Fatal("a real capture must parse into the identity")
	}
	if me.User.ID != "u1" || me.User.LanguagePref != "fa" || me.User.Email != "ali@example.com" {
		t.Fatalf("identity fields: %+v", me.User)
	}
	for name, body := range map[string][]byte{
		"empty":        {},
		"not json":     []byte(`<!doctype html><html>`),
		"not a me":     []byte(`{"error":"desktop_offline"}`),
		"empty record": []byte(`{"user":{}}`),
	} {
		if got := MeFromChromeBody(body); got != nil {
			t.Fatalf("%s: must degrade to nil, got %+v", name, got)
		}
	}
}

// TestFileStoreWrapAtRest — the S29 §13 law: on a wrappable platform the
// session file at rest is WRAPPED (the plaintext never lands on disk), a
// LEGACY plaintext file (every pre-S29 build) still reads AND re-wraps in
// place, and a corrupt wrapped file degrades to no-session (the login path
// runs) instead of wedging the boot. Runs everywhere through the dpapi test
// seam; the REAL DPAPI round-trip is internal/dpapi's windows test (the
// windows CI lane).
func TestFileStoreWrapAtRest(t *testing.T) {
	// The fake carries a marker byte so a blob NOT minted by the fake (the
	// corrupt-file arm below) genuinely fails to open — a bare XOR would
	// "decrypt" anything and hide the degradation law.
	fakeProtect := func(b []byte) ([]byte, error) {
		out := make([]byte, 0, len(b)+1)
		out = append(out, 0x01)
		for _, c := range b {
			out = append(out, c^0x5a)
		}
		return out, nil
	}
	fakeUnprotect := func(b []byte) ([]byte, error) {
		if len(b) < 1 || b[0] != 0x01 {
			return nil, errors.New("fake dpapi: not a fake-protected blob")
		}
		out := make([]byte, 0, len(b)-1)
		for _, c := range b[1:] {
			out = append(out, c^0x5a)
		}
		return out, nil
	}
	restore := dpapi.SwapForTest(fakeProtect, fakeUnprotect)
	defer restore()

	dir := t.TempDir()
	fs := &FileStore{Path: filepath.Join(dir, "session.bin")}

	// Save → the file at rest never carries the token bytes.
	if err := fs.SaveSession("tok-wrap-1"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(fs.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !dpapi.IsWrapped(raw) {
		t.Fatalf("the session file must be wrapped at rest: %q", raw)
	}
	if bytes.Contains(raw, []byte("tok-wrap-1")) {
		t.Fatal("the at-rest session file must not contain the plaintext token")
	}
	if tok, err := fs.LoadSession(); err != nil || tok != "tok-wrap-1" {
		t.Fatalf("round-trip: %q %v", tok, err)
	}

	// The LEGACY plaintext file (pre-S29 form) reads + re-wraps in place.
	legacy := filepath.Join(dir, "legacy", "session.bin")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("legacy-session-tok"), 0o600); err != nil {
		t.Fatal(err)
	}
	fs2 := &FileStore{Path: legacy}
	if tok, err := fs2.LoadSession(); err != nil || tok != "legacy-session-tok" {
		t.Fatalf("legacy read: %q %v", tok, err)
	}
	raw2, _ := os.ReadFile(legacy)
	if !dpapi.IsWrapped(raw2) || bytes.Contains(raw2, []byte("legacy-session-tok")) {
		t.Fatalf("the legacy file must be re-wrapped in place: %q", raw2)
	}

	// A corrupt wrapped file degrades to no-session — never a boot wedge.
	corrupt := filepath.Join(dir, "corrupt", "session.bin")
	if err := os.MkdirAll(filepath.Dir(corrupt), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(corrupt, append([]byte("dpapi1:"), []byte("garbage-not-a-blob")...), 0o600); err != nil {
		t.Fatal(err)
	}
	fs3 := &FileStore{Path: corrupt}
	if tok, err := fs3.LoadSession(); err != nil || tok != "" {
		t.Fatalf("corrupt wrapped file must degrade to no-session: %q %v", tok, err)
	}
	if _, err := os.Stat(corrupt); !os.IsNotExist(err) {
		t.Fatal("the corrupt file must be cleared (the dead-session law)")
	}
}
