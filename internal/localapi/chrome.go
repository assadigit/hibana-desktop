package localapi

// chrome.go — the chrome trio served from the mirror's cached copies
// (spec §6.2 lane 3 + §9.2): /api/nav, /api/auth/me, /api/notifications.
//
// The contract (§6.3): "chrome endpoints the pages call at load, served
// from cached copies, never failing offline". The cache is written by the
// sync round's refresh (internal/sync/chrome.go — the same round that
// already proves the session) and at login; the handler serves the stored
// body VERBATIM with the stored content-type — the response shape is the
// server's EXACT bytes because they ARE the server's bytes. A cache that
// has never been captured (first run offline) is simply not owned: the
// request rides Lane C and the page shows its own error state — the honest
// answer, never a fabricated one.

import (
	"net/http"
)

// chromeNames maps each chrome path to its cache row (store.ChromePrefix
// + name). The names double as the cache keys sync's refresh writes.
// M25b (the D-06 settings family): the QUARTET — the settings overview
// joins the trio (the 4th cached read, both pinned contracts — this table
// + sync/chrome.go's chromeRefreshPaths — extended additively together).
var chromeNames = map[string]string{
	"/api/nav":               "nav",
	"/api/auth/me":           "me",
	"/api/notifications":     "notifications",
	"/api/settings/overview": "settings_overview",
}

// serveChrome answers with the cached copy. The stored status is always
// "200" (only 2xx bodies are cached); nav carries no-store (the server's
// own header), me/notifications carry the /api/* default the cached
// response arrived with — both re-served from the entry, so what the page
// sees is what the server sent.
func (reg *Registry) serveChrome(w http.ResponseWriter, r *http.Request, name string) {
	e, ok, err := reg.store.GetChrome(r.Context(), name)
	if err != nil || !ok {
		// The entry vanished between Lookup and serve (a sign-out wipe
		// racing the read) — the honest answer is the offline shape.
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"desktop_offline","message":"The Hibana server is unreachable."}`))
		return
	}
	if e.ContentType != "" {
		w.Header().Set("Content-Type", e.ContentType)
	}
	// The server's own cache contract for these endpoints: nav is no-store
	// (nav-chrome.ts:35), the JSON pair is the /api/* private,no-cache
	// default. Store and re-serve exactly that.
	if name == "nav" {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "private, no-cache")
		if e.ETag != "" {
			w.Header().Set("ETag", e.ETag)
		}
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(e.Body))
}
