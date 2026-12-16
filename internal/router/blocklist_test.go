package router

// blocklist_test.go — §6.4's D6 exclusions + the S08 security exit check
// ("blocklist incl. encoded variants"): the admin console, the clipper
// page and the admin API family are answered with the bundled page (or
// the JSON shape for API calls) no matter how the path is spelled —
// percent-encoded once, double-encoded, with traversal segments, extra
// slashes, or a trailing slash. Also: the sign-in card's three trigger
// shapes and the F1 handoff contract.
import (
        "context"
        "net/http"
        "net/http/httptest"
        "net/url"
        "strings"
        "testing"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/auth"
        "hibana/desktop/internal/ui"
)

// newTestRouter builds a router against a plain upstream (no loopback →
// Lane D proxies; the handoff tests set Options.Loopback explicitly).
func newTestRouter(t *testing.T, upstream *httptest.Server, o Options) *Router {
        t.Helper()
        client, err := api.New(upstream.URL)
        if err != nil {
                t.Fatal(err)
        }
        o.Client = client
        rt, err := New(o)
        if err != nil {
                t.Fatal(err)
        }
        return rt
}

func plainUpstream(t *testing.T) *httptest.Server {
        t.Helper()
        up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>upstream " + r.URL.Path + "</body></html>"))
        }))
        t.Cleanup(up.Close)
        return up
}

func nav(t *testing.T, rt *Router, target string) *httptest.ResponseRecorder {
        t.Helper()
        // ParseRequestURI = origin-form, exactly what the HTTP server hands the
        // router ("//admin.html" stays a PATH, not a host).
        u, err := url.ParseRequestURI(target)
        if err != nil {
                t.Fatal(err)
        }
        req := &http.Request{Method: http.MethodGet, URL: u, Header: http.Header{}}
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, req)
        return rec
}

// The blocklist: every spelling answers the bundled page, never the
// upstream (the security exit check names the encoded variants).
func TestBlocklistAllSpellings(t *testing.T) {
        rt := newTestRouter(t, plainUpstream(t), Options{})

        for _, target := range []string{
                "/admin.html",              // plain
                "/%61dmin.html",            // single-encoded 'a'
                "/%2561dmin.html",          // double-encoded 'a'
                "/%2561dmin%252ehtml",      // double-encoded 'a' + '.'
                "/foo/../admin.html",       // traversal
                "/./admin.html",            // dot segment
                "//admin.html",             // extra slash
                "/admin.html/",             // trailing slash
                "/admin.html%2f",           // encoded trailing slash
                "/clip.html",               // the clipper
                "/%63lip.html",             // encoded clipper
                "/clip.html?title=x&url=y", // the bookmarklet's popup shape
                "/api/admin/users",         // the admin API family
                "/api/admin",               // no trailing slash
                "/api%2Fadmin%2Fusers",     // encoded slashes
                "/api/admin/users?x=1",     // query rides
        } {
                rec := nav(t, rt, target)
                body := rec.Body.String()
                if strings.HasPrefix(target, "/api") || strings.Contains(target, "api%2F") {
                        if rec.Code != http.StatusForbidden || !strings.Contains(body, "desktop_blocked") {
                                t.Fatalf("%s → %d %.60s, want 403 desktop_blocked JSON", target, rec.Code, body)
                        }
                        continue
                }
                if rec.Code != http.StatusOK || !strings.Contains(body, "Available on the web only") {
                        t.Fatalf("%s → %d, want the blocked page (200)", target, rec.Code)
                }
                if strings.Contains(body, "upstream") {
                        t.Fatalf("%s leaked the upstream page", target)
                }
        }
}

// The blocklist also answers on the loopback mount (through the marker)
// and for non-GET verbs (an admin API POST is blocked the same).
func TestBlocklistPOSTAndLoopbackMount(t *testing.T) {
        rt := newTestRouter(t, plainUpstream(t), Options{})

        req := httptest.NewRequest(http.MethodPost, "/api/admin/users", strings.NewReader("{}"))
        req.Header.Set("Accept", "application/json")
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, req)
        if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "desktop_blocked") {
                t.Fatalf("admin POST → %d, want 403", rec.Code)
        }

        // Through the loopback marker (the F1 mount): same answer.
        req2 := httptest.NewRequest(http.MethodGet, "/admin.html", nil)
        req2.Header.Set("Accept", "text/html")
        rec2 := httptest.NewRecorder()
        rt.ServeHTTP(rec2, MarkLoopback(req2))
        if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), "Available on the web only") {
                t.Fatalf("loopback-mount admin → %d, want the blocked page", rec2.Code)
        }
}

// Non-blocked paths that merely CONTAIN the blocked names must not be
// caught (the prefix match must not over-match).
func TestBlocklistDoesNotOvermatch(t *testing.T) {
        rt := newTestRouter(t, plainUpstream(t), Options{})
        for _, target := range []string{"/admin-settings.html", "/api/adminx", "/clips.html", "/api/clip"} {
                rec := nav(t, rt, target)
                if strings.Contains(rec.Body.String(), "Available on the web only") {
                        t.Fatalf("%s was wrongly blocked", target)
                }
        }
}

// The sign-in card's three trigger shapes (§6.4).
func TestSignInCardTriggers(t *testing.T) {
        up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                switch {
                case r.URL.Path == "/p401.html":
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte("<html><body>denied</body></html>"))
                case r.URL.Path == "/predirect.html":
                        w.Header().Set("Location", "/login.html?next=x")
                        w.WriteHeader(http.StatusFound)
                default:
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        _, _ = w.Write([]byte("<html><body>upstream</body></html>"))
                }
        }))
        t.Cleanup(up.Close)
        rt := newTestRouter(t, up, Options{})

        for _, target := range []string{"/p401.html", "/predirect.html", "/login.html"} {
                rec := nav(t, rt, target)
                if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Sign in to Hibana") {
                        t.Fatalf("%s → %d, want the sign-in card", target, rec.Code)
                }
                if strings.Contains(rec.Body.String(), "denied") || strings.Contains(rec.Body.String(), "upstream") {
                        t.Fatalf("%s leaked the upstream body", target)
                }
                if rec.Header().Get("Location") != "" {
                        t.Fatalf("%s: a swallowed redirect's Location leaked: %q", target, rec.Header().Get("Location"))
                }
        }
}

// A login-redirect to an ABSOLUTE Location (rewritten by the proxy to a
// path first — §6.4's rewrite) still triggers the card.
func TestSignInCardAbsoluteLoginRedirect(t *testing.T) {
        var up *httptest.Server
        up = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Location", up.URL+"/login.html")
                w.WriteHeader(http.StatusFound)
        }))
        t.Cleanup(up.Close)
        rt := newTestRouter(t, up, Options{})

        rec := nav(t, rt, "/dashboard.html")
        if !strings.Contains(rec.Body.String(), "Sign in to Hibana") {
                t.Fatalf("absolute login-redirect → %.80s, want the card", rec.Body.String())
        }
}

// A 401 on a NON-navigation (API fetch) passes through — the page's own
// JS handles auth errors; the gate owns navigations only.
func TestAPI401NotGated(t *testing.T) {
        up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "application/json")
                w.WriteHeader(http.StatusUnauthorized)
                _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
        }))
        t.Cleanup(up.Close)
        rt := newTestRouter(t, up, Options{})

        req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
        req.Header.Set("Accept", "application/json")
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, req)
        if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "unauthorized") {
                t.Fatalf("API 401 → %d %.60s, want the pass-through", rec.Code, rec.Body.String())
        }
}

// /__signin: the POST runs the wired login; the bridge-less router shape
// (nil login) answers 503 instead of crashing.
func TestSigninEndpoint(t *testing.T) {
        rt := newTestRouter(t, plainUpstream(t), Options{
                Login: func(ctx context.Context, login, password string) (bool, string) {
                        if password == "pw" {
                                return true, ""
                        }
                        return false, "invalid_credentials"
                },
        })

        req := httptest.NewRequest(http.MethodPost, SignInPath, strings.NewReader(`{"login":"u@x.test","password":"pw"}`))
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, req)
        if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
                t.Fatalf("signin POST → %d %s", rec.Code, rec.Body.String())
        }

        req2 := httptest.NewRequest(http.MethodPost, SignInPath, strings.NewReader(`{"login":"u@x.test","password":"bad"}`))
        rec2 := httptest.NewRecorder()
        rt.ServeHTTP(rec2, req2)
        if rec2.Code != http.StatusUnauthorized {
                t.Fatalf("bad signin → %d, want 401", rec2.Code)
        }

        // GET (a navigation) serves the card.
        req3 := httptest.NewRequest(http.MethodGet, SignInPath, nil)
        rec3 := httptest.NewRecorder()
        rt.ServeHTTP(rec3, req3)
        if !strings.Contains(rec3.Body.String(), "Sign in to Hibana") {
                t.Fatal("GET /__signin should serve the card")
        }

        // nil login: the honest 503.
        rtNil := newTestRouter(t, plainUpstream(t), Options{})
        req4 := httptest.NewRequest(http.MethodPost, SignInPath, strings.NewReader(`{"login":"u","password":"p"}`))
        rec4 := httptest.NewRecorder()
        rtNil.ServeHTTP(rec4, req4)
        if rec4.Code != http.StatusServiceUnavailable {
                t.Fatalf("nil login → %d, want 503", rec4.Code)
        }
}

// The F1 handoff (D32): Lane D at the asset chain (no marker, Loopback
// set) 302s to the token'd URL + sets the HttpOnly token cookie; the
// loopback-marked twin serves; /api/* never hands off (Lane C keeps the
// G1-proven asset-chain path); POSTs never hand off either.
func TestLaneDHandoffRules(t *testing.T) {
        lbURL, _ := url.Parse("http://127.0.0.1:9/tok-abc")
        rt := newTestRouter(t, plainUpstream(t), Options{Loopback: lbURL})

        // GET page at the asset chain → the handoff.
        rec := nav(t, rt, "/dashboard.html")
        if rec.Code != http.StatusFound {
                t.Fatalf("asset-chain page → %d, want 302", rec.Code)
        }
        if loc := rec.Header().Get("Location"); loc != "http://127.0.0.1:9/tok-abc/dashboard.html" {
                t.Fatalf("handoff Location = %q", loc)
        }
        var cookie *http.Cookie
        for _, c := range rec.Result().Cookies() {
                if c.Name == "hibana_lb" {
                        cookie = c
                }
        }
        if cookie == nil || cookie.Value != "tok-abc" || !cookie.HttpOnly || cookie.Path != "/" {
                t.Fatalf("the handoff cookie is wrong: %+v", cookie)
        }

        // The query string rides the handoff. M22b (the mirror-v12 round's
        // page half): the subject moved to /notifications.html — /project.html
        // left the gateway class for the island lanes (a request through the
        // FULL chain would answer the island lane; this router-level arm keeps
        // its still-gateway subject honest — the decision-143 amendment class).
        // M25d (decision 133's page — the owner's four-part order part D):
        // the subject moves AGAIN — /notifications.html is an island lane now
        // (the M25d embed; its loopback answer is the island-handoff 302), so
        // /signup.html (a still-gateway pre-auth page) carries the query hop,
        // one recorded reason.
        recQ := nav(t, rt, "/signup.html?id=g1&x=2")
        if loc := recQ.Header().Get("Location"); loc != "http://127.0.0.1:9/tok-abc/signup.html?id=g1&x=2" {
                t.Fatalf("handoff Location with query = %q", loc)
        }

        // /api/* never hands off (Lane C).
        req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
        recAPI := httptest.NewRecorder()
        rt.ServeHTTP(recAPI, req)
        if recAPI.Code != http.StatusOK {
                t.Fatalf("Lane C at the asset chain → %d, want the S07 proxy behavior (no handoff)", recAPI.Code)
        }

        // POST never hands off (only GET/HEAD do).
        reqP := httptest.NewRequest(http.MethodPost, "/some/page", strings.NewReader("x"))
        recP := httptest.NewRecorder()
        rt.ServeHTTP(recP, reqP)
        if recP.Code == http.StatusFound && strings.Contains(recP.Header().Get("Location"), "127.0.0.1:9") {
                t.Fatal("a POST must not hand off (the 302-for-POST semantic change)")
        }

        // The loopback-marked GET serves through (no loop).
        reqM := httptest.NewRequest(http.MethodGet, "/dashboard.html", nil)
        reqM.Header.Set("Accept", "text/html")
        recM := httptest.NewRecorder()
        rt.ServeHTTP(recM, MarkLoopback(reqM))
        if recM.Code != http.StatusOK {
                t.Fatalf("loopback-marked page → %d, want 200 (served)", recM.Code)
        }
}

// The router's Lane A replica is untouched (§9.1 — the existing battery
// in router_test.go carries the deep proof; this pins the new files did
// not disturb the export).
func TestLaneAStillExported(t *testing.T) {
        client, err := api.New("http://127.0.0.1:1")
        if err != nil {
                t.Fatal(err)
        }
        bridge := ui.New(client, "t", "t")
        bridge.SetSessionStore(&auth.MemStore{})
        _ = LaneA(bridge, http.NotFoundHandler())
}
