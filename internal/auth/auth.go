// Package auth — the desktop's own session against the cookie-session API
// (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §5.5).
//
// The web app is cookie-session, host-only (API-AND-SYNC-CONTRACT.md §2): a
// desktop client cannot share the browser's jar, logs in itself, and holds its
// own __Host-hibana_session. 401 mid-session → the session-expiry dialog →
// re-POST → the failing op retries once (the outbox's 401 rule, §10).
//
// At rest, the session token is DPAPI-protected on Windows
// (WINDOWS-PACKAGING-PLAN.md §8: %LOCALAPPDATA%\hibana\session.bin installed /
// .\data\ portable — shipped at S29 through internal/dpapi: the wrapped
// container + the legacy-plaintext re-wrap migration; the Linux dev/test
// builds keep the 0600 plaintext file — the honest stub, never a claim).
// No secrets ever ship in the binary (Agents.md rule 5 / guide hard rule 1):
// only the user's credentials at runtime, and at rest only the session cookie.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/dpapi"
)

// Login performs the login + identity read in one call. The password exists
// in memory only for this call — never logged, never stored.
func Login(ctx context.Context, c *api.Client, login, password string) (*api.Me, error) {
	if err := c.Login(ctx, login, password); err != nil {
		return nil, fmt.Errorf("auth: login: %w", err)
	}
	me, err := c.Me(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: post-login identity read: %w", err)
	}
	return me, nil
}

// Store persists the session token across restarts.
//
// SECURITY (guide §5.5 + WINDOWS-PACKAGING-PLAN §8, shipped at S29): on
// Windows the file is DPAPI-wrapped at rest (internal/dpapi's container);
// everywhere the file is 0600-owner-only and every consumer must treat it as
// sensitive local state (never synced, never committed — the data dir is
// gitignored by the repo). A corrupt/unopenable wrapped file clears the
// store (the dead-session law — the login path runs) rather than wedging
// the boot.
type Store interface {
	SaveSession(token string) error
	LoadSession() (string, error) // ("", nil) when no stored session
	Clear() error
}

// MemStore is the no-persistence store (tests, --portable one-shot runs).
type MemStore struct{ token string }

func (m *MemStore) SaveSession(t string) error { m.token = t; return nil }
func (m *MemStore) LoadSession() (string, error) {
	return m.token, nil
}
func (m *MemStore) Clear() error { m.token = ""; return nil }

// FileStore persists the session token to <dir>/session.bin (0600;
// DPAPI-wrapped on Windows through internal/dpapi — S29, spec §13).
type FileStore struct{ Path string }

func (f *FileStore) SaveSession(token string) error {
	if token == "" {
		return f.Clear()
	}
	return dpapi.WriteSecret(f.Path, []byte(token))
}

func (f *FileStore) LoadSession() (string, error) {
	b, rewrapped, err := dpapi.ReadSecret(f.Path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		// A wrapped file that will not open (corrupt, or a foreign user's
		// blob) is the dead-session law: clear it so the login path runs —
		// never a boot wedge. The legacy-plaintext re-wrap failure also lands
		// here (the token still reads but the swap did not; the next successful
		// save re-wraps).
		_ = f.Clear()
		if errors.Is(err, dpapi.ErrUnavailable) {
			return "", nil
		}
		return "", nil
	}
	_ = rewrapped // the migration happened in place; the boot log line is main.go's
	return string(b), nil
}

func (f *FileStore) Clear() error {
	if err := os.Remove(f.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Restore loads a stored token into the client and validates it against the
// API. Three outcomes:
//
//   - (me, true, nil) — the session is LIVE: the identity read succeeded
//     and seeds the bridge's boot snapshot (AuthState) so the login card's
//     visibility resolves at first paint and the island's language hook has
//     the user's language_pref.
//   - (nil, false, nil) — no stored session, or a DEAD one (401 — the store
//     is cleared, the login card opens).
//   - (nil, true, nil) — PRESUMED-LIVE (D-01, offline-1to1 Phase 0): a
//     stored token whose Me() probe failed at the TRANSPORT level (the
//     network is gone — the server never answered). The session is treated
//     as live until a round can prove otherwise: the boot opens straight
//     into the mirror, the island pages stamp authed, and a dead token is
//     caught by the existing 401 path (the relogin resume, S18) the moment
//     a round reaches the server. The caller seeds the identity from the
//     mirror's chrome.me cache (MeFromChromeBody) — best-effort, nil on a
//     cold cache.
//
// A non-401 StatusError (the server ANSWERED but not with the identity —
// 5xx, 429) stays (nil, false, err): the server is reachable and merely
// failing, the check is unproven and the login card is the honest boot —
// presumed-live is the offline arm, not a skip-the-check-forever arm. An
// error is returned only for real I/O trouble on the store itself.
func Restore(ctx context.Context, c *api.Client, s Store) (*api.Me, bool, error) {
	tok, err := s.LoadSession()
	if err != nil {
		return nil, false, err
	}
	if tok == "" {
		return nil, false, nil
	}
	c.SetSessionToken(tok)
	me, err := c.Me(ctx)
	if err != nil {
		if se, ok := err.(*api.StatusError); ok {
			if se.Status == http.StatusUnauthorized {
				_ = s.Clear() // dead session — drop it so the login path runs
				return nil, false, nil
			}
			return nil, false, err // the server answered, not 401 — unproven
		}
		// TRANSPORT failure (no server answer): the stored session is
		// presumed-live (D-01) — never cleared, never locked out of
		// the warm mirror.
		return nil, true, nil
	}
	return me, true, nil
}

// MeFromChromeBody parses the mirror's cached /api/auth/me body (the chrome
// cache's verbatim capture) back into the Me identity — the presumed-live
// boot's identity seed (D-01): the language stamp, the bridge's AuthState
// user and the i18n hook all resolve from the last known identity when the
// live read could not run. A nil return means "no parsable capture" (a cold
// cache or a drifted body) — the boot then carries a nil identity: the auth
// stamp is what opens the app, the i18n hook falls back to the island's own
// resolution, and the first successful round refreshes the cache.
func MeFromChromeBody(body []byte) *api.Me {
	if len(body) == 0 {
		return nil
	}
	var me api.Me
	if err := json.Unmarshal(body, &me); err != nil {
		return nil
	}
	if me.User.ID == "" && me.User.Email == "" {
		// Not a me-shaped body (a drifted cache row) — never a fake
		// identity.
		return nil
	}
	return &me
}
