package store

// dao_localapi.go — the S15 Lane B read-side accessors: the mirror's IDENTITY
// rows (which account this mirror holds, whether a pull ever landed) and the
// CHROME CACHE (the verbatim last-known bodies of /api/nav, /api/auth/me and
// /api/notifications). All of it rides the existing meta table — NO new
// migration (the S15 package's rule: reads land additive; the v(n−1) recipe
// stays untouched).
//
// The keys are ACCOUNT-SCOPED by construction: ResetAccount's meta prune
// wipes them on sign-out (they are never named in keepMeta), so a switched
// account starts cold — the first pull re-warms everything.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// MirrorUserIDKey is the meta row carrying the signed-in account's user id —
// the scoping key every Lane B query filters on (rule 1: never a query
// without the user_id filter, mirrored side included).
const MirrorUserIDKey = "mirror.user_id"

// MirrorPulledKey is the meta row marking "at least one pull has landed"
// (the v1 list pull or the delta's projects scope — either cadence). Lane B's
// kanban reads are owned only once it exists: before that the mirror is cold
// and local-first would serve an empty lie while the real data is still on
// the server (the cold-start passthrough — the request falls through to the
// live server exactly as it did before S15).
const MirrorPulledKey = "mirror.pulled"

// ChromePrefix namespaces the chrome cache rows: chrome.nav, chrome.me,
// chrome.notifications. The value is the JSON-encoded ChromeEntry.
const ChromePrefix = "chrome."

// ChromeEntry is one cached chrome response — the server's body VERBATIM
// plus the headers the local handler re-serves (the spec §6.3 contract:
// served from cached copies, never failing offline; the shape is the
// server's EXACT JSON because it IS the server's bytes).
type ChromeEntry struct {
	Status      string `json:"status"`      // "200" (only 2xx bodies are cached)
	ContentType string `json:"contentType"` // the response's content-type, verbatim
	ETag        string `json:"etag"`        // the response's validator, when the server sent one
	Body        string `json:"body"`        // the response body, verbatim (text — all three endpoints are textual)
	CachedAt    string `json:"cachedAt"`    // ISO-8601, when the round captured it
}

// DB exposes the mirror's *sql.DB for the Lane B read handlers. READ-ONLY by
// convention: the local API's queries live beside their handlers in
// internal/localapi (ports of the server's own route SQL, kept side by side
// for parity review); every WRITE goes through the store's own DAO methods.
func (s *Store) DB() *sql.DB { return s.db }

// MirrorUserID returns the account the mirror holds ("", false when unset —
// a fresh install before the first login, or after a sign-out wipe).
func (s *Store) MirrorUserID(ctx context.Context) (string, bool, error) {
	v, ok, err := s.GetMeta(ctx, MirrorUserIDKey)
	return v, ok, err
}

// SetMirrorUserID records the account the mirror holds (written at login and
// by the sync round's chrome refresh — both know the signed-in identity).
func (s *Store) SetMirrorUserID(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("store: SetMirrorUserID: empty id")
	}
	return s.SetMeta(ctx, MirrorUserIDKey, id)
}

// MarkPulled stamps "a pull has landed" (idempotent — the stamp, not the
// time, is what the warm gate reads).
func (s *Store) MarkPulled(ctx context.Context) error {
	return s.SetMeta(ctx, MirrorPulledKey, time.Now().UTC().Format(time.RFC3339))
}

// MirrorWarm is the Lane B kanban warm gate: the account is known AND a pull
// has landed. Cold → the callers pass the request through to the live server.
func (s *Store) MirrorWarm(ctx context.Context) bool {
	if _, ok, err := s.MirrorUserID(ctx); err != nil || !ok {
		return false
	}
	_, ok, err := s.GetMeta(ctx, MirrorPulledKey)
	return err == nil && ok
}

// PutChrome caches one chrome response body (a failed capture keeps the old
// copy — the caller's job).
func (s *Store) PutChrome(ctx context.Context, name, contentType, etag, body string) error {
	if name == "" {
		return fmt.Errorf("store: PutChrome: empty name")
	}
	e := ChromeEntry{
		Status:      "200",
		ContentType: contentType,
		ETag:        etag,
		Body:        body,
		CachedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	b, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("store: PutChrome %s: %w", name, err)
	}
	return s.SetMeta(ctx, ChromePrefix+name, string(b))
}

// GetChrome reads one cached chrome response (ok=false when never captured —
// the endpoint is then not owned yet and the request rides Lane C).
func (s *Store) GetChrome(ctx context.Context, name string) (e ChromeEntry, ok bool, err error) {
	v, found, err := s.GetMeta(ctx, ChromePrefix+name)
	if err != nil || !found {
		return ChromeEntry{}, false, err
	}
	if err := json.Unmarshal([]byte(v), &e); err != nil {
		return ChromeEntry{}, false, fmt.Errorf("store: GetChrome %s: %w", name, err)
	}
	return e, true, nil
}
