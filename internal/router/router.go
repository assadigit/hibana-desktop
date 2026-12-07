// Package router is THE one http.Handler that decides where a request goes
// (spec §6.2). Lane order, verbatim:
//
//  1. Wails runtime paths → untouched (the asset server answers them above
//     the router; a stray one reaching here is an anomaly and 404s).
//  2. Lane A — the bundled island (offline areas) → answered upstream by
//     the Wails asset chain + the LaneA document middleware (kanban alias,
//     sprint lane, the media proxy) — the island's DOCUMENTS never reach
//     the router; since the S17b island migration its /api/* traffic DOES
//     (hibanaFetch's real same-origin fetch — §6.2's retirement of the
//     in-process seam), answered by Lane B/C below like every other API call.
//  3. Lane B — the local API: an endpoint that belongs to an offline area
//     is answered by Go from the mirror (S15+; the registry owns the Kanban
//     reads/writes + the REST families since S15–S17).
//  4. Lane C — online API passthrough: every other /api/* request rides
//     the shared gateway.Proxy with the Go-held cookie + the trusted Origin.
//  5. Lane D — gateway: every other path is fetched from the server
//     (§6.4's full gateway core rides the F1 loopback — this file owns the
//     lane wiring; internal/gateway owns the wire mechanics).
//  6. A lane C/D request that cannot reach the internet answers the
//     bundled offline page — never a browser error page (the REAL S08
//     page, replacing the S07 stand-in).
//
// In production the router is mounted TWICE on the SAME instance:
//
//   - the Wails asset-server chain (assetserver.Options.Handler) — the
//     window's own origin (http://wails.localhost). A Lane D request here
//     is the F1 HANDOFF: a 302 to the loopback server (decision 32/D32,
//     decision 30's F1) carrying the per-launch path token — the WebView
//     follows and every gateway page + subresource + fetch rides the REAL
//     HTTP server from that hop (the streamed download the pinned wails
//     Windows writer could never deliver, RECON §9.2).
//   - the loopback server (internal/loopback, 127.0.0.1:<random port>,
//     token-gated) — where Lane D actually serves: the sign-in gate
//     (401/login-redirect → the card), the blocklist, the offline page
//     and the proxy with the S08 response rules (Location rewrite, the
//     304/cache translation, serve-time stamping).
//
// The BLOCKLIST (§6.4's D6 exclusions) answers before both lanes:
// /admin.html, /clip.html and /api/admin/* (encoded variants included).
package router

import (
        "context"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "net/url"
        "path"
        "strings"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/gateway"
)

// LocalAPI is the Lane B seam (§6.2 lane 3): the per-area local handlers
// (internal/localapi, live since S15) register themselves here. Lookup
// receives the WHOLE request — ownership is request-shaped, not just
// method+path: the list's htmx/search arms ride Lane C, and the mirror's
// warm state (the cold-start passthrough) decides the kanban reads. It
// returns the handler that owns the request, or false when the endpoint is
// not a local one (the request then falls through to Lane C).
type LocalAPI interface {
        Lookup(r *http.Request) (http.Handler, bool)
}

// PrefsFn supplies the live serve-time stamping inputs (§6.4's lang/dir/
// theme stamping for gateway HTML) — the bridge's ThemePref()/LanguagePref().
type PrefsFn = gateway.Prefs

// OpenURLFunc opens one external URL in the SYSTEM browser (§6.4: any host
// other than the base URL — never inside the app). main.go wires the wails
// runtime.BrowserOpenURL call; tests wire a recorder.
type OpenURLFunc func(ctx context.Context, rawURL string) error

// Options wires the router to the app's single session-bearing pieces.
type Options struct {
        // Client is the app's api.Client — the BASE url, the trusted Origin
        // stamp and, above all, the shared cookie jar (one session, two
        // transports: the bridge and the HTTP path must agree).
        Client *api.Client

        // Local is the Lane B registry (nil until S15).
        Local LocalAPI

        // Loopback is the F1 server's token-prefixed base URL
        // (http://127.0.0.1:<port>/<token>). Set → Lane D requests arriving on
        // the asset-server chain hand the WebView off to the loopback (the F1
        // primary data path, D32). nil → Lane D proxies through the asset
        // chain exactly as S07 built it (the degraded fallback — the loopback
        // failed to start).
        Loopback *url.URL

        // Prefs supplies the live stamping inputs for gateway HTML (nil →
        // HTML streams unstamped, the S07 behavior).
        Prefs PrefsFn

        // Login backs /__signin — the gateway sign-in card's POST (the
        // bridge's full ritual). nil → the card answers 503.
        Login LoginFunc

        // Save backs the S09 Save-as flow (gateway/download.go): a
        // download-triggered attachment response streams into the file chosen
        // via the wails SaveFileDialog instead of reaching the WebView. nil →
        // attachment responses pass through to the WebView as before.
        Save gateway.SaveFunc

        // OpenURL backs /__extopen — the external-links route (§6.4: cross-host
        // links open in the SYSTEM browser). nil → the route answers 503.
        OpenURL OpenURLFunc
}

// Router is the lane dispatcher. It owns NO upstream state — the proxy it
// dispatches to does (one gateway.Proxy sharing the api.Client's jar).
type Router struct {
        local    LocalAPI
        proxy    *gateway.Proxy
        loopback *url.URL
        login    LoginFunc
        openURL  OpenURLFunc
}

// New builds the router around the shared proxy.
func New(o Options) (*Router, error) {
        if o.Client == nil {
                return nil, fmt.Errorf("router: an api.Client is required (the shared session)")
        }
        // The base copy must land in an addressable variable before the pointer
        // method String is callable on it.
        base := o.Client.Base()
        p, err := gateway.NewProxy(base.String(), o.Client.CookieJar(), o.Client.Origin())
        if err != nil {
                return nil, err
        }
        if o.Prefs != nil {
                p.SetPrefs(o.Prefs)
        }
        if o.Save != nil {
                p.SetSave(o.Save)
        }
        // The offline contract (§6.2 point 6) is the ROUTER's decision, made
        // per lane here and injected into the shared proxy.
        p.Offline = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                if strings.HasPrefix(r.URL.Path, "/api/") {
                        w.Header().Set("Content-Type", "application/json")
                        w.Header().Set("Cache-Control", "no-store")
                        w.WriteHeader(http.StatusServiceUnavailable)
                        _, _ = w.Write([]byte(`{"error":"desktop_offline","message":"The Hibana server is unreachable."}`))
                        return
                }
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                w.Header().Set("Cache-Control", "no-store")
                w.WriteHeader(http.StatusServiceUnavailable)
                _, _ = w.Write([]byte(offlinePage))
        })
        return &Router{local: o.Local, proxy: p, loopback: o.Loopback, login: o.Login, openURL: o.OpenURL}, nil
}

// Proxy exposes the shared proxy (the loopback mount wires its offline
// state the same way; tests may also drive it directly).
func (rt *Router) Proxy() *gateway.Proxy { return rt.proxy }

// LoopbackBase returns the F1 handoff target (nil when unset).
func (rt *Router) LoopbackBase() *url.URL { return rt.loopback }

// ---------------------------------------------------------- the loopback mark

// loopbackMarkKey marks requests that arrived through internal/loopback:
// Lane D serves them (the proxy) instead of handing off again — the
// redirect-loop guard.
type loopbackMarkKey struct{}

// MarkLoopback stamps the loopback provenance onto a request. internal/
// loopback calls it just before dispatching to the router.
func MarkLoopback(r *http.Request) *http.Request {
        return r.WithContext(context.WithValue(r.Context(), loopbackMarkKey{}, true))
}

func fromLoopback(r *http.Request) bool {
        _, ok := r.Context().Value(loopbackMarkKey{}).(bool)
        return ok
}

// ---------------------------------------------------------- the blocklist

// blockedExact and blockedPrefix are §6.4's D6 exclusions: the admin
// console, the clipper page and the admin API family. The settings-page
// sections themselves are hidden at serve time (internal/gateway's
// injected stylesheet, RECON §4's selectors).
var blockedExact = map[string]bool{
        "/admin.html": true,
        "/clip.html":  true,
}

var blockedPrefixes = []string{"/api/admin"}

// isBlocked canonicalizes (decode + clean, twice-decode aware) and matches.
func isBlocked(r *http.Request) bool {
        candidates := canonicalPaths(r.URL)
        for _, p := range candidates {
                if blockedExact[p] {
                        return true
                }
                for _, pre := range blockedPrefixes {
                        if p == pre || strings.HasPrefix(p, pre+"/") {
                                return true
                        }
                }
        }
        return false
}

// canonicalPaths returns every path form the request could mean: the
// cleaned decoded path, its once-more-decoded form (double-encoded
// probes), the cleaned RawPath, and the decoded-once RawPath — the
// encoded-variant belt (the S08 security exit check names it).
func canonicalPaths(u *url.URL) []string {
        var out []string
        seen := map[string]bool{}
        add := func(p string) {
                p = path.Clean(p)
                if p == "." {
                        p = "/"
                }
                if !seen[p] {
                        seen[p] = true
                        out = append(out, p)
                }
        }
        add(u.Path)
        // u.Path is decoded once by the server; a double-encoded probe leaves
        // another layer to peel ("/%2561dmin.html" → "/%61dmin.html" → …).
        if dec, err := url.PathUnescape(u.Path); err == nil {
                add(dec)
        }
        if u.RawPath != "" {
                add(u.RawPath)
                if dec, err := url.PathUnescape(u.RawPath); err == nil {
                        add(dec)
                }
        }
        return out
}

// serveBlocked answers the D6 exclusions: pages get the bundled page,
// admin API calls get the JSON shape (a page fetching /api/admin/* must
// receive parseable JSON, not HTML).
func (rt *Router) serveBlocked(w http.ResponseWriter, r *http.Request) {
        if strings.HasPrefix(r.URL.Path, "/api/") {
                w.Header().Set("Content-Type", "application/json")
                w.Header().Set("Cache-Control", "no-store")
                w.WriteHeader(http.StatusForbidden)
                _, _ = w.Write([]byte(blockedAPIBody))
                return
        }
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        w.Header().Set("Cache-Control", "no-store")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(blockedPage))
}

// ---------------------------------------------------------- the sign-in gate

// serveSignIn answers /__signin on both mounts: GET (a page navigation)
// serves the card; POST runs the app's login ritual.
func (rt *Router) serveSignIn(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet, http.MethodHead:
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                w.Header().Set("Cache-Control", "no-store")
                w.WriteHeader(http.StatusOK)
                if r.Method == http.MethodGet {
                        _, _ = w.Write([]byte(signInCard))
                }
        case http.MethodPost:
                if rt.login == nil {
                        http.Error(w, "sign-in unavailable", http.StatusServiceUnavailable)
                        return
                }
                rt.serveSignInPost(w, r)
        default:
                http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        }
}

// gateWriter swallows an upstream page response that must become the
// sign-in card instead (§6.4: a 401 or a login-redirect on a page
// navigation). Nothing reaches the real writer until the decision is
// made, so the card can take over cleanly.
type gateWriter struct {
        http.ResponseWriter
        card    bool
        decided bool
}

func (g *gateWriter) WriteHeader(code int) {
        if !g.decided {
                g.decided = true
                if code == http.StatusUnauthorized {
                        g.card = true
                        return
                }
                if code >= 300 && code < 400 && isLoginLocation(g.Header().Get("Location")) {
                        g.card = true
                        return
                }
        }
        g.ResponseWriter.WriteHeader(code)
}

func (g *gateWriter) Write(p []byte) (int, error) {
        if g.card {
                return len(p), nil // swallow the upstream body
        }
        return g.ResponseWriter.Write(p)
}

func (g *gateWriter) Flush() {
        if !g.card {
                if f, ok := g.ResponseWriter.(http.Flusher); ok {
                        f.Flush()
                }
        }
}

// isLoginLocation: the web's session-expiry redirect target.
func isLoginLocation(loc string) bool {
        if loc == "" {
                return false
        }
        u, err := url.Parse(loc)
        if err != nil {
                return false
        }
        return u.Path == "/login.html" || strings.Contains(u.Path, "/login.html")
}

// wantsHTML: a page navigation's Accept carries text/html (subresources
// and API fetches do not) — the gate only rewrites navigations.
func wantsHTML(r *http.Request) bool {
        return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// ---------------------------------------------------------- the lane dispatch

// ServeHTTP is the §6.2 lane order for every request that reaches it.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        // The sign-in surface (both mounts).
        if r.URL.Path == SignInPath {
                rt.serveSignIn(w, r)
                return
        }

        // THE S09 EXTERNAL-LINKS ROUTE (both mounts): the injected
        // script's cross-host click/window.open interception posts here;
        // the wired OpenURL opens the system browser. Token-gated at the
        // loopback like every other route.
        if r.URL.Path == ExtOpenPath {
                rt.serveExtOpen(w, r)
                return
        }

        // Lane 0 — Wails runtime paths: the asset server answers /wails/* above
        // the router; seeing one here means the runtime did not (dev/loopback
        // marker blobs, or an anomaly). Never proxy runtime internals.
        if strings.HasPrefix(r.URL.Path, "/wails/") {
                http.Error(w, "wails runtime path", http.StatusNotFound)
                return
        }

        // The service-worker stub (§6.4): the real sw.js must NEVER install in
        // the web view — the router owns the data path. S08's full stub
        // surface (this no-op + the no-store contract) keeps the gateway pages
        // from registering the web app's cache layer over the router.
        if r.URL.Path == "/sw.js" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
                w.Header().Set("Content-Type", "application/javascript")
                w.Header().Set("Cache-Control", "no-store")
                w.WriteHeader(http.StatusOK)
                _, _ = w.Write([]byte(swStub))
                return
        }

        // The blocklist (§6.4's D6 exclusions) — before every lane, both
        // mounts, encoded variants included.
        if isBlocked(r) {
                rt.serveBlocked(w, r)
                return
        }

        // Lane B — the local API registry (S15+): consults before anything
        // else so a registered offline-area endpoint never leaves the machine.
        if rt.local != nil {
                if h, ok := rt.local.Lookup(r); ok {
                        h.ServeHTTP(w, r)
                        return
                }
        }

        // Lane C — online API passthrough: one proxy, headers + trusted Origin
        // + the S08 response rules (decision 31's translation applies here
        // too: the WebView's conditionals never cross, the validators never
        // return, every response carries an explicit cache contract).
        if strings.HasPrefix(r.URL.Path, "/api/") {
                rt.proxy.ServeHTTP(w, r)
                return
        }

        // Lane D — the gateway. THE F1 HANDOFF (D32): a page request arriving
        // on the asset-server chain (not through the loopback) is handed to
        // the loopback server — the 302 target carries the per-launch path
        // token and sets the token cookie (the arm that covers the gateway
        // pages' root-relative subresources and fetches).
        if rt.loopback != nil && !fromLoopback(r) &&
                (r.Method == http.MethodGet || r.Method == http.MethodHead) {
                target := *rt.loopback
                target.Path = strings.TrimSuffix(target.Path, "/") + r.URL.Path
                target.RawQuery = r.URL.RawQuery
                token := strings.TrimPrefix(rt.loopback.Path, "/")
                http.SetCookie(w, &http.Cookie{
                        Name:     "hibana_lb",
                        Value:    token,
                        Path:     "/",
                        HttpOnly: true,
                        SameSite: http.SameSiteLaxMode,
                })
                http.Redirect(w, r, target.String(), http.StatusFound)
                return
        }

        // Lane D at the loopback (or the degraded asset-chain fallback):
        // the sign-in gate wraps the proxy — a 401, a login-redirect, or a
        // direct navigation to the web's login page (all three shapes of
        // §6.4's sign-in trigger) serves the card instead; the card's POST
        // runs the app's login ritual and the page reloads on success.
        if wantsHTML(r) && r.URL.Path == "/login.html" {
                rt.serveCard(w, r)
                return
        }
        if wantsHTML(r) {
                gw := &gateWriter{ResponseWriter: w}
                rt.proxy.ServeHTTP(gw, r)
                if gw.card {
                        rt.serveCard(w, r)
                }
                return
        }
        rt.proxy.ServeHTTP(w, r)
}

// serveCard writes the sign-in card. The gate may have already copied the
// swallowed upstream response's headers into the map (Content-Length,
// Location) — they describe a body that never ships, so they are cleared
// before the card writes (a stale declared length makes Go drop the whole
// write: "wrote more than the declared Content-Length").
func (rt *Router) serveCard(w http.ResponseWriter, r *http.Request) {
        h := w.Header()
        h.Del("Content-Length")
        h.Del("Location")
        h.Del("Transfer-Encoding")
        h.Set("Content-Type", "text/html; charset=utf-8")
        h.Set("Cache-Control", "no-store")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(signInCard))
}

// serveSignInPost parses the card's JSON body and runs the app's login.
func (rt *Router) serveSignInPost(w http.ResponseWriter, r *http.Request) {
        r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
        body, err := io.ReadAll(r.Body)
        if err != nil {
                w.Header().Set("Content-Type", "application/json")
                w.WriteHeader(http.StatusBadRequest)
                _, _ = w.Write([]byte(`{"ok":false,"message":"bad_request"}`))
                return
        }
        var cred struct {
                Login    string `json:"login"`
                Password string `json:"password"`
        }
        if err := json.Unmarshal(body, &cred); err != nil || cred.Login == "" || cred.Password == "" {
                w.Header().Set("Content-Type", "application/json")
                w.WriteHeader(http.StatusBadRequest)
                _, _ = w.Write([]byte(`{"ok":false,"message":"bad_request"}`))
                return
        }
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Cache-Control", "no-store")
        ok, message := rt.login(r.Context(), cred.Login, cred.Password)
        if !ok {
                w.WriteHeader(http.StatusUnauthorized)
                msg, _ := json.Marshal(message)
                _, _ = w.Write([]byte(`{"ok":false,"message":` + string(msg) + `}`))
                return
        }
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"ok":true}`))
}

// swStub is the harmless service worker (§6.4): no fetch handler, no cache —
// registering it is a no-op that keeps the web app's own sw.js out.
// S10 (the live-probe fix): the stub also UNREGISTERS itself. The S08 shape
// (install -> skipWaiting) let the stub take control of later navigations,
// and a SW-passthrough navigation carries Accept: */* — NOT the text/html a
// browser navigation carries — so the loopback's navigation normalization
// (and the sign-in gate's wantsHTML) missed it and stranded the page at a
// TOKENLESS URL whose subresources then 404'd at the token gate
// (live-proven by the online-page probes' rail-navigation step — flaky,
// because the race is the SW's background activation). An unregistered SW
// controls nothing; the real web's cache layer stays out either way.
const swStub = `// Hibana desktop service-worker stub (spec §6.4): the router owns the
// data path; this registration target intentionally does nothing — and
// unregisters itself so no service worker ever controls app navigations.
self.registration.unregister().catch(function () {});
`
