package sync

// chrome.go — the chrome-cache refresh (spec §9.2: /api/nav, /api/auth/me,
// /api/notifications served from cached copies; the cache is written by the
// same rounds that already prove the session).
//
// WHAT IT DOES: three small GETs per round — the bodies land VERBATIM in
// the mirror's meta rows (store.PutChrome; the local API re-serves those
// exact bytes, so response parity is by construction) and the me read also
// stamps the mirror's account identity (store.SetMirrorUserID — the
// scoping key every Lane B query filters on; login writes it too, this is
// the refresh that keeps a restarted session honest).
//
// FAILURE DOCTRINE: best-effort, always. A failed endpoint keeps the old
// cache (offline serving is the whole point); a failed round-level refresh
// never fails the round. Only 2xx bodies are cached — an error page must
// never become "the last known nav".

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"hibana/desktop/internal/api"
)

// chromeRefreshPaths: the path → cache name table (the names mirror
// internal/localapi's chromeNames — the cache row is the shared contract).
// M25b (the D-06 settings family): the QUARTET — the settings overview
// joins the trio as the 4th cached read (S75's one-boot-read: the page's
// eight-load-GETs composition, cached + re-served verbatim offline; the
// prefs/avatar seats compose ON TOP of the cached body at serve time,
// never inside the cache row — the verbatim law).
var chromeRefreshPaths = [4]struct{ path, name string }{
	{"/api/nav", "nav"},
	{"/api/auth/me", "me"},
	{"/api/notifications", "notifications"},
	{"/api/settings/overview", "settings_overview"},
}

// RefreshChrome re-captures the chrome QUARTET into the mirror's cache and
// re-stamps the account identity. Best-effort: every endpoint is
// independent, failures keep the old copy, and the method returns nil
// unless the store itself is unwritable (the one error a caller might care
// about — and even that is only logged by the round).
func (e *Engine) RefreshChrome(ctx context.Context) error {
	var firstErr error
	for _, cp := range chromeRefreshPaths {
		resp, err := e.client.RequestFresh(ctx, http.MethodGet, cp.path, nil)
		if err != nil {
			continue // transport/status failure — the old cache stands
		}
		if resp.Status != http.StatusOK {
			continue // only 2xx bodies are ever cached
		}
		ct := "application/json"
		if cp.name == "nav" {
			ct = "text/html; charset=utf-8"
		}
		if err := e.store.PutChrome(ctx, cp.name, ct, resp.ETag, string(resp.Body)); err != nil && firstErr == nil {
			firstErr = err
		}
		if cp.name == "me" {
			// The identity stamp rides the same read: the user id is the
			// Lane B scoping key (rule 1 — never a query without the
			// user_id filter, mirrored side included).
			var me struct {
				User struct {
					ID string `json:"id"`
				} `json:"user"`
			}
			if json.Unmarshal(resp.Body, &me) == nil && me.User.ID != "" {
				if err := e.store.SetMirrorUserID(ctx, me.User.ID); err != nil && firstErr == nil {
					firstErr = fmt.Errorf("sync: mirror identity: %w", err)
				}
			}
		}
	}
	return firstErr
}

// markPulled stamps the Lane B warm gate (store.MirrorPulledKey): "a pull
// has landed". Called by both cadences — the v1 list pull
// (RefreshProjects, including its 304 arm: a 304 means the mirror already
// matches the list, which can only be true after a landed pull) and the
// delta's projects scope. Never fails its caller.
func (e *Engine) markPulled(ctx context.Context) {
	_ = e.store.MarkPulled(ctx)
}

// api.Response is pinned by the refresh's verbatim-body contract.
var _ = api.Response{}
