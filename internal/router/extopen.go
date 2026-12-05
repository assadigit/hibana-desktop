package router

// extopen.go — THE S09 EXTERNAL-LINKS ROUTE (spec §6.4: "External links
// (any host other than the base URL) open in the system browser, never
// inside the app"). The mechanism (decision 36, RECON §11): wails v2.17.0
// registers NO NewWindowRequested handler and exposes no navigation-start
// cancel, so the interception happens page-side (the injected
// gateway.s09Script catches cross-host link clicks and window.open calls
// BEFORE the WebView navigates) and lands HERE — a same-origin POST the
// loopback authorizes through the Referer arm exactly like every other
// gateway fetch. The wired OpenURL (main.go: wails runtime.BrowserOpenURL)
// opens the system browser.
//
// SECURITY (the route's own rules, pinned by tests):
//   - only absolute http/https URLs — anything else (javascript:, file:,
//     data: …) is refused with 400, never handed to the system browser;
//   - same-host URLs are refused too (they ride the app itself — the
//     gateway or the island — never the system browser);
//   - the method is POST (a link-shaped GET probe is not a browser open);
//   - the body stays a single small query parameter — no JSON, no
//     multi-URL fan-out;
//   - at the loopback the whole route is token-gated like every other.

import (
        "net/http"
        "net/url"
        "strings"
)

// ExtOpenPath is the external-links route, answered on both mounts (the
// loopback: token-gated; the asset chain: wails.localhost resolvable only
// inside the WebView — same shape as SignInPath).
const ExtOpenPath = "/__extopen"

// maxExtOpenURL bounds the posted URL (the router's other JSON bodies cap
// at 4 KiB; a browser URL never legitimately exceeds this).
const maxExtOpenURL = 4 << 10

// serveExtOpen answers /__extopen: validate + hand to the wired OpenURL.
func (rt *Router) serveExtOpen(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
                return
        }
        if rt.openURL == nil {
                http.Error(w, "external links unavailable", http.StatusServiceUnavailable)
                return
        }
        raw := strings.TrimSpace(r.URL.Query().Get("url"))
        if raw == "" || len(raw) > maxExtOpenURL {
                http.Error(w, "bad request", http.StatusBadRequest)
                return
        }
        u, err := url.Parse(raw)
        if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
                http.Error(w, "bad request", http.StatusBadRequest)
                return
        }
        // A same-host URL must ride the app, never the system browser: the
        // upstream base host (the proxy's own base) is the one host the app
        // serves; wails.localhost is the app's other origin. Both refused here.
        if sameHostAsBase(rt, u) || isWailsHost(u) {
                http.Error(w, "bad request", http.StatusBadRequest)
                return
        }
        if err := rt.openURL(r.Context(), u.String()); err != nil {
                http.Error(w, "open failed", http.StatusInternalServerError)
                return
        }
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Cache-Control", "no-store")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"ok":true}`))
}

// sameHostAsBase reports whether u's host equals the proxy's upstream base
// host (scheme-insensitive http/https — the same equivalence the Location
// rewrite uses).
func sameHostAsBase(rt *Router, u *url.URL) bool {
        base := rt.Proxy().Base()
        return u.Host == base.Host &&
                ((u.Scheme == "http" || u.Scheme == "https") && (base.Scheme == "http" || base.Scheme == "https"))
}

// isWailsHost: the wails asset-server origin — the app's own island origin.
func isWailsHost(u *url.URL) bool {
        return u.Scheme == "http" && strings.EqualFold(u.Host, "wails.localhost")
}
