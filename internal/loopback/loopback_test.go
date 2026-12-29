package loopback

// loopback_test.go — the S08 F1 exit-check battery (spec §15A S08, the
// security list: "host allow-list, header stripping, Set-Cookie,
// blocklist incl. encoded variants" — the first two live here + the
// router's battery; the last two in internal/router). Everything runs
// against the REAL loopback server (a real net.Listener on 127.0.0.1) with
// the same router instance production mounts, a fake upstream, and the
// real island bytes on disk:
//
//   1. THE TOKEN: no token → the plain 404; a wrong token → the plain 404;
//      the path-prefix arm serves; the cookie arm serves (the arm that
//      covers root-relative subresources); two launches never share a
//      token (32 crypto/rand bytes — the un-guessability pin).
//   2. THE BIND: 127.0.0.1 only — never 0.0.0.0 (a port-scan from another
//      local process cannot even connect from a non-loopback interface).
//   3. THE ISLAND HANDOFF: island documents + island assets redirect back
//      to http://wails.localhost — the island never renders here (S249).
//   4. FIVE REPRESENTATIVE PAGES load through the real HTTP server with
//      the token (the §15A S08 exit check), plus the redirect hop.
//   5. THE F1 STREAMING PROOF (the Linux half): the streamed download
//      delivers chunk 1 BEFORE chunk 2 exists — through the REAL HTTP
//      server, deterministically (the channel gate the router tests use).
//   6. THE 404 SHAPE: nothing about the app leaks on a rejected probe.

import (
        "bytes"
        "context"
        "io"
        "net"
        "net/http"
        "net/http/cookiejar"
        "net/http/httptest"
        "net/url"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "testing"
        "time"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/auth"
        "hibana/desktop/internal/router"
        "hibana/desktop/internal/ui"
)

// newF1 builds the whole F1 stack headless: the fake upstream, the real
// api.Client + bridge, the router WITH the loopback handoff wired, and the
// REAL loopback server (Listen + Mount) serving the production chain.
func newF1(t *testing.T, upstream http.HandlerFunc, login router.LoginFunc) (*Server, *httptest.Server, *router.Router) {
        t.Helper()
        up := httptest.NewServer(upstream)
        t.Cleanup(up.Close)

        client, err := api.New(up.URL)
        if err != nil {
                t.Fatal(err)
        }
        bridge := ui.New(client, "test", "testref")
        bridge.SetSessionStore(&auth.MemStore{})
        bridge.SetAuthed(nil, false)

        lb, err := Listen()
        if err != nil {
                t.Fatal(err)
        }
        t.Cleanup(func() { _ = lb.Close() })

        lbURL := lb.BaseURL()
        rt, err := router.New(router.Options{
                Client:   client,
                Loopback: mustURL(t, lbURL),
                Prefs:    func() (string, string) { return "claude-dark", "en" },
                Login:    login,
        })
        if err != nil {
                t.Fatal(err)
        }

        root, err := filepath.Abs(filepath.Join("..", "..", "frontend", "dist"))
        if err != nil {
                t.Fatal(err)
        }
        if _, err := os.Stat(filepath.Join(root, "index.html")); err != nil {
                t.Fatalf("island not found at %s: %v", root, err)
        }
        lb.Mount(os.DirFS(root), rt)
        if err := lb.Start(); err != nil {
                t.Fatal(err)
        }
        return lb, up, rt
}

func mustURL(t *testing.T, s string) *url.URL {
        t.Helper()
        u, err := url.Parse(s)
        if err != nil {
                t.Fatal(err)
        }
        return u
}

// f1Client is an HTTP client that follows no redirects (the tests assert
// the hops) with a jar for the cookie-arm tests.
func f1Client(t *testing.T) *http.Client {
        t.Helper()
        jar, err := cookiejar.New(nil)
        if err != nil {
                t.Fatal(err)
        }
        return &http.Client{
                Jar: jar,
                CheckRedirect: func(req *http.Request, via []*http.Request) error {
                        return http.ErrUseLastResponse
                },
        }
}

func plainPages(up http.HandlerFunc) http.HandlerFunc {
        return func(w http.ResponseWriter, r *http.Request) {
                switch r.URL.Path {
                // M25d (decision 133's page — the owner's four-part order part D):
                // /notifications.html is an ISLAND LANE now (the M25d embed) — this
                // upstream arm stays only as the fixture's historical shape; no
                // desktop test reaches it (the M16 /timeline style). /signup.html
                // joins the served set: the navigation-normalization hosts moved
                // to it (the decision-143 amendment class — the still-gateway
                // pre-auth pages are the gateway class's own remainder).
                case "/dashboard.html", "/project.html", "/settings.html", "/reports.html", "/notes.html", "/notifications.html", "/gallery.html", "/reset.html", "/signup.html":
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head><title>" + r.URL.Path + "</title></head><body>" + r.URL.Path + "</body></html>"))
                case "/timeline":
                        // M16: /timeline is an island lane now (the reports doc's
                        // legacy alias) — this upstream arm stays only as the
                        // fixture's historical shape; no desktop test reaches it.
                        w.Header().Set("Location", "/reports.html")
                        w.WriteHeader(http.StatusMovedPermanently)
                case "/register":
                        // M25d (decision 133's page — the owner's four-part
                        // order part D): the upstream redirect-passthrough
                        // subject moves from extensionless /notifications (now
                        // an ISLAND LANE — the loopback answers the island
                        // handoff before any upstream hop) to /register — the
                        // web's OWN still-live 301 pair (app.ts redirects
                        // /register → /signup, kept for old links), so the
                        // fixture's hop re-enters through the loopback with the
                        // real web's own shape; the TARGET moves to
                        // /signup.html (a still-Lane D pre-auth page), one
                        // recorded reason (the fixture + both assert sites
                        // moved together — the M16/M18/M25c precedent).
                        w.Header().Set("Location", "/signup.html")
                        w.WriteHeader(http.StatusMovedPermanently)
                case "/notifications":
                        // M25d: /notifications is an ISLAND LANE now (the M25d
                        // embed) — this upstream arm stays only as the fixture's
                        // historical shape; no desktop test reaches it (the M16
                        // /timeline style).
                        w.Header().Set("Location", "/reset.html")
                        w.WriteHeader(http.StatusFound)
                default:
                        w.WriteHeader(http.StatusNotFound)
                        _, _ = w.Write([]byte(`{"error":"not_found"}`))
                }
        }
}

// 1a. THE TOKEN: no token → the plain 404, with NOTHING about the app.
func TestTokenRequiredPlain404(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()

        resp, err := http.Get(base + "/dashboard.html")
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        if resp.StatusCode != http.StatusNotFound {
                t.Fatalf("no-token status = %d, want 404", resp.StatusCode)
        }
        if !strings.Contains(string(body), "404 page not found") {
                t.Fatalf("the rejection must be the plain standard 404, got %.80s", body)
        }
        for _, leak := range []string{"hibana", "token", "loopback"} {
                if strings.Contains(strings.ToLower(string(body)), leak) {
                        t.Fatalf("the 404 leaked %q — no hints on a rejected probe", leak)
                }
        }
}

// 1b. A WRONG token is indistinguishable from no token.
func TestWrongTokenAlso404(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()

        for _, wrong := range []string{
                "/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
                "/" + lb.Token()[:len(lb.Token())-1], // one char short
                "/" + lb.Token() + "x",               // one char long
                "/%2F" + lb.Token(),                  // encoded slash prefix
        } {
                resp, err := http.Get(base + wrong + "/dashboard.html")
                if err != nil {
                        t.Fatal(err)
                }
                resp.Body.Close()
                if resp.StatusCode != http.StatusNotFound {
                        t.Fatalf("wrong token %q → %d, want 404", wrong, resp.StatusCode)
                }
        }
}

// 1c. The path-prefix arm serves.
func TestPathTokenServes(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        // M11 (the M9b embeds round): /dashboard.html left the Lane D class
        // for the island lanes (islandDocPaths + laneA.go's dispatch) — the
        // token'd URL now answers the island handoff (302 → wails.localhost,
        // where Lane A serves the M11-embedded doc). The TOKEN ARM's
        // representative page moves to /reports.html (a still-Lane D page);
        // a second arm pins the dashboard's NEW ownership — the island
        // redirect — so the M11 lane is asserted, not merely avoided.
        // M16 (the reports/hurdles families): /reports.html left the Lane D
        // class TOO (the reports doc's island lane) — /gallery.html (the
        // Tier-4-gate-pending surface) carried the token arm then.
        // M18 (the gallery round — decision 156): /gallery.html left the
        // Lane D class TOO (the island lane serves the embedded doc) —
        // /notifications.html (the thin still-gateway page) carried the
        // token arm then, one recorded reason: the notifications surface
        // stayed an honest ONLINE page (row 21), the thinnest Lane D host.
        // M25d (decision 133's page — the owner's four-part order part D):
        // /notifications.html left the Lane D class TOO (the M25d embed's
        // own Lane A lane; its loopback answer is the island-handoff 302) —
        // /reset.html (a still-Lane D pre-auth page) carries the token arm
        // now, one recorded reason (the decision-143 amendment class).
        resp, err := http.Get("http://" + lb.Addr() + "/" + lb.Token() + "/reset.html")
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("token'd page status = %d, want 200", resp.StatusCode)
        }
        if !strings.Contains(string(body), "reset.html") {
                t.Fatalf("the page body did not arrive: %.80s", body)
        }
        // The M11 island-lane ownership arm (the dashboard): the no-follow
        // client must see the 302 whose Location is the island handoff.
        cl := f1Client(t)
        req, _ := http.NewRequest(http.MethodGet, "http://"+lb.Addr()+"/"+lb.Token()+"/dashboard.html", nil)
        dresp, err := cl.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        dresp.Body.Close()
        if dresp.StatusCode != http.StatusFound || dresp.Header.Get("Location") != "http://wails.localhost/dashboard.html" {
                t.Fatalf("token'd /dashboard.html → %d %q, want the M11 island handoff 302 → wails.localhost (the page left Lane D)", dresp.StatusCode, dresp.Header.Get("Location"))
        }
}

// 1d. The cookie arm serves (the root-relative subresource path — the arm
// the router's handoff Set-Cookie enables).
func TestCookieTokenArmServes(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()

        // M11: /settings.html — the cookie arm's Lane D representative
        // (the dashboard/projects pages left Lane D for the island lanes;
        // the cookie arm is a Lane D subject, so a Lane D page carries it).
        // M25c (the D-06 settings family's page half): the representative
        // moves AGAIN — /settings.html left Lane D for the island lanes TOO
        // (the embedded settings doc's own Lane A lane); /reset.html (a
        // still-Lane D page) carries the cookie-arm subject now, one
        // recorded reason: the cookie arm is a pure Lane D subject.
        cl := f1Client(t)
        req, _ := http.NewRequest(http.MethodGet, base+"/reset.html", nil)
        req.AddCookie(&http.Cookie{Name: CookieName, Value: lb.Token()})
        resp, err := cl.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("cookie-arm status = %d, want 200", resp.StatusCode)
        }
}

// 1e. Two launches never share a token (the un-guessability pin: 32
// crypto/rand bytes, base64url — 43 chars, distinct per launch).
func TestTokenUniquePerLaunch(t *testing.T) {
        seen := map[string]bool{}
        for i := 0; i < 8; i++ {
                lb, err := Listen()
                if err != nil {
                        t.Fatal(err)
                }
                t.Cleanup(func() { _ = lb.Close() })
                if len(lb.Token()) != 43 {
                        t.Fatalf("token len = %d, want 43 (32 bytes base64url)", len(lb.Token()))
                }
                for _, c := range lb.Token() {
                        if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
                                t.Fatalf("token contains non-URL-safe char %q", c)
                        }
                }
                if seen[lb.Token()] {
                        t.Fatal("two launches shared a token — the token must be per-launch random")
                }
                seen[lb.Token()] = true
        }
}

// 2. THE BIND: loopback only, never wildcard.
func TestBindIsLoopbackOnly(t *testing.T) {
        lb, err := Listen()
        if err != nil {
                t.Fatal(err)
        }
        t.Cleanup(func() { _ = lb.Close() })
        host, _, err := net.SplitHostPort(lb.Addr())
        if err != nil {
                t.Fatal(err)
        }
        if host != "127.0.0.1" {
                t.Fatalf("bound host = %q, want 127.0.0.1 (loopback ONLY — never 0.0.0.0)", host)
        }
        ip := net.ParseIP(host)
        if ip == nil || !ip.IsLoopback() {
                t.Fatalf("bound host %q is not loopback", host)
        }
}

// 3. THE ISLAND HANDOFF: island documents + island assets redirect back
// to the asset server — the island never renders at the loopback origin.
func TestIslandPathsRedirectBack(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()
        cl := f1Client(t) // no-follow: we assert OUR 302, not the wails.localhost target

        for _, p := range []string{"/", "/kanban", "/kanban.html", "/board.html", "/sprint.html", "/index.html"} {
                req, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+p, nil)
                resp, err := cl.Do(req)
                if err != nil {
                        t.Fatal(err)
                }
                resp.Body.Close()
                if resp.StatusCode != http.StatusFound {
                        t.Fatalf("island doc %s → %d, want 302", p, resp.StatusCode)
                }
                if loc := resp.Header.Get("Location"); loc != "http://wails.localhost"+p {
                        t.Fatalf("island doc %s → Location %q, want the wails.localhost handoff", p, loc)
                }
        }

        // G2 (offline-1to1 Phase 0): the S19/S22/S24 island lanes — /to-do-list
        // (+ its .html twin + /sadhana.html), /notes (+ .html), /sparks (+ .html)
        // and /spark (+ .html) — must hand back to the island origin exactly like
        // the board lanes: a rail link to those areas from a loopback-origin
        // gateway page offline must land on the bundled island area, never on the
        // loopback router's Lane D (the offline page). The table mirrors
        // router/laneA.go's dispatch; this walk pins every route of it.
        for _, p := range []string{
                "/to-do-list", "/to-do-list.html", "/sadhana.html",
                "/notes", "/notes.html",
                "/sparks", "/sparks.html",
                "/spark", "/spark.html",
                // M6 (offline-1to1 Phase 3 Tier 1): the All-tasks + archive
                // shelf lanes join the island walk.
                "/tasks", "/tasks.html",
                "/archive", "/archive.html",
                // M7 (offline-1to1 Phase 3 Tier 2): the calendar lane joins the
                // island walk.
                "/calendar", "/calendar.html",
                // M17b (the canvas page embed): the BOARD joins the island
                // walk — the web's own .html route + the desktop's
                // extensionless twin. WEB-11 (#11) retired the whiteboard
                // embed (the owner: "obsolete this page completely, since we
                // have canvas") — its route left the island walk with the
                // page; the desktop's router answers the dead path with the
                // 404 page like any missing asset.
                "/canvas", "/canvas.html",
                // M18 (the gallery embed — decision 138's LAST rung): the
                // media library joins the island walk.
                "/gallery", "/gallery.html",
                // M22b (the mirror-v12 round's page half): the PROJECT
                // DETAIL page joins the island walk — the web's own .html
                // route (the rail rows' + the boards' own href spelling) +
                // the desktop's extensionless twin (the M6 pattern).
                "/project", "/project.html",
                // M25d (decision 133's page — the owner's four-part order
                // part D): the NOTIFICATIONS page joins the island walk — the
                // register's LAST section-A gateway page (the M25d embed).
                "/notifications", "/notifications.html",
        } {
                req, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+p, nil)
                resp, err := cl.Do(req)
                if err != nil {
                        t.Fatal(err)
                }
                resp.Body.Close()
                if resp.StatusCode != http.StatusFound {
                        t.Fatalf("island doc %s → %d, want 302 (the island lane must hand back to the island origin)", p, resp.StatusCode)
                }
                if loc := resp.Header.Get("Location"); loc != "http://wails.localhost"+p {
                        t.Fatalf("island doc %s → Location %q, want the wails.localhost handoff", p, loc)
                }
        }
        // An island-FS ASSET path requested at the loopback now PROXIES FROM THE
// UPSTREAM (the S10 real-page fix): the real web pages reference their
// shared unhashed assets (/js/app.js, /css/…, /vendor/…) with
// root-relative URLs that resolve at this origin when a gateway page
// loads them — hijacking them to wails.localhost got the loads CSP-blocked
// by the upstream's own 'self' policy (live-proven by the S10 probes; the
// fake-upstream pages here never carried real asset references, so the
// S08 shape passed its tests while the real pages broke). The upstream's
// own 404 shape here is the positive marker that the request was proxied.
        areq, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+"/css/board-bundle.css", nil)
        resp, err := cl.Do(areq)
        if err != nil {
                t.Fatal(err)
        }
        abody, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusNotFound || resp.Header.Get("Location") != "" || !strings.Contains(string(abody), "not_found") {
                t.Fatalf("island-FS asset → %d Location=%q body=%q, want the upstream's proxied 404 (no wails.localhost hijack)", resp.StatusCode, resp.Header.Get("Location"), abody)
        }
}

// 4. FIVE REPRESENTATIVE PAGES through the real HTTP server (the §15A S08
// exit check) + the redirect hop re-entering through the loopback.
func TestFivePagesThroughTheRealServer(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()
        cl := f1Client(t) // no-follow: /timeline's hop rides the cookie in the real WebView

        // M25c (the D-06 settings family's page half): /settings.html left
        // the walk for the island lanes (the embedded settings doc's own
        // Lane A lane) — /reset.html (a still-Lane D page) joins the walk,
        // one recorded reason: the no-cache stamp + the lang/dir pair
        // assert a pure Lane D subject (the decision-143 amendment class).
        // M25d (decision 133's page): the redirect-passthrough host moves
        // /notifications → /register (the web's own still-live 301 pair —
        // the fixture arm + the plainPages case moved together).
        for _, p := range []string{"/dashboard.html", "/project.html?id=f1", "/reset.html", "/register"} {
                req, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+p, nil)
                resp, err := cl.Do(req)
                if err != nil {
                        t.Fatal(err)
                }
                body, _ := io.ReadAll(resp.Body)
                resp.Body.Close()
                if p == "/register" {
                        // M16 (the reports/hurdles families): /timeline left the
                        // Lane D class for the island lanes — the loopback answers
                        // the island handoff (302 → wails.localhost/timeline, where
                        // Lane A serves the M16-embedded REPORTS doc — the legacy
                        // alias grammar); the redirect-passthrough subject rode
                        // /notifications then (the fixture's own hop — still Lane
                        // D, still the 302 + relative Location).
                        // M18 (the gallery round): the hop's TARGET was
                        // /settings.html — /gallery.html left Lane D for the
                        // island lanes (the fixture + the assert moved together).
                        // M25c (the D-06 settings family's page half): the
                        // TARGET was /reset.html then (moved together again —
                        // /settings.html left Lane D for the island lanes TOO).
                        // M25d (decision 133's page): the HOST moves to
                        // /register — extensionless /notifications is an island
                        // lane now (the M25d embed; the loopback answers the
                        // island handoff before any upstream hop), and /register
                        // is the web's OWN still-live 301 pair (app.ts:
                        // /register → /signup, kept for old links); the TARGET is
                        // /signup.html now — the fixture + this assert moved
                        // together, one recorded reason (the amendment moves
                        // with the lane, never a weakened test).
                        if resp.StatusCode != http.StatusMovedPermanently || resp.Header.Get("Location") != "/signup.html" {
                                t.Fatalf("register → %d %q, want the 301 + relative Location", resp.StatusCode, resp.Header.Get("Location"))
                        }
                        continue
                }
                if p == "/dashboard.html" {
                        // M11 (the M9b embeds round): the dashboard left Lane D
                        // for the ISLAND LANES — the token'd URL answers the island
                        // handoff (302 → wails.localhost, where Lane A serves the
                        // M11-embedded document). The ownership change is asserted,
                        // not merely avoided (the decision-143 amendment class).
                        if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "http://wails.localhost/dashboard.html" {
                                t.Fatalf("dashboard → %d %q, want the M11 island handoff 302 → wails.localhost", resp.StatusCode, resp.Header.Get("Location"))
                        }
                        continue
                }
                if p == "/project.html?id=f1" {
                        // M22b (the mirror-v12 round's page half): the project
                        // detail page left Lane D for the ISLAND LANES — the
                        // token'd URL answers the island handoff (302 →
                        // wails.localhost, where Lane A serves the M22b-embedded
                        // document; the ?id= query rides the handoff untouched —
                        // the page's own boot substitutes it into the fragment
                        // URL). The ownership change is asserted, not merely
                        // avoided (the decision-143 amendment class).
                        if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "http://wails.localhost/project.html?id=f1" {
                                t.Fatalf("project → %d %q, want the M22b island handoff 302 → wails.localhost", resp.StatusCode, resp.Header.Get("Location"))
                        }
                        continue
                }
                if resp.StatusCode != http.StatusOK {
                        t.Fatalf("page %s → %d, want 200", p, resp.StatusCode)
                }
                if resp.Header.Get("Cache-Control") != "no-cache" {
                        t.Fatalf("page %s Cache-Control = %q, want no-cache (decision 31 stamp)", p, resp.Header.Get("Cache-Control"))
                }
                // The stamped document carries the lang/dir pair + the banner.
                if !strings.Contains(string(body), "<html lang=\"en\" dir=\"ltr\">") && !strings.Contains(string(body), "hibana-offline-banner") {
                        t.Fatalf("page %s was not stamped", p)
                }
        }

        // G2 (offline-1to1 Phase 0): /notes.html is an ISLAND lane now — the
        // loopback answers with the island handoff (302 → wails.localhost),
        // never the Lane D web proxy it rode before the table was extended
        // (the S22 lane was never recorded in islandDocPaths; a rail link
        // from a gateway page offline fell to the offline page). The other
        // four pages above stay gateway pages through the real router.
        nreq, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+"/notes.html", nil)
        nresp, err := cl.Do(nreq)
        if err != nil {
                t.Fatal(err)
        }
        nresp.Body.Close()
        if nresp.StatusCode != http.StatusFound || nresp.Header.Get("Location") != "http://wails.localhost/notes.html" {
                t.Fatalf("page /notes.html → %d %q, want the island handoff 302 → wails.localhost (G2)", nresp.StatusCode, nresp.Header.Get("Location"))
        }
}

// 5. THE F1 STREAMING PROOF (Linux half): chunk 1 is delivered before
// chunk 2 exists — the deterministic channel gate, through the REAL HTTP
// server. (The Windows half is the CI smoke: the same proof at the page
// through the real WebView2.)
func TestStreamedDownloadThroughRealServer(t *testing.T) {
        firstWrite := make(chan struct{})
        var mu sync.Mutex
        secondExists := false
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path != "/api/export/calendar.ics" {
                        w.WriteHeader(http.StatusNotFound)
                        return
                }
                w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                w.WriteHeader(http.StatusOK)
                _, _ = w.Write(bytes.Repeat([]byte("X"), 64<<10))
                if f, ok := w.(http.Flusher); ok {
                        f.Flush()
                }
                close(firstWrite)
                <-time.After(300 * time.Millisecond) // hold chunk 2 until the client holds chunk 1
                mu.Lock()
                secondExists = true
                mu.Unlock()
                _, _ = w.Write(bytes.Repeat([]byte("Y"), 64<<10))
        }
        lb, _, _ := newF1(t, up, nil)

        resp, err := http.Get("http://" + lb.Addr() + "/" + lb.Token() + "/api/export/calendar.ics")
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()

        buf := make([]byte, 64<<10)
        n, err := io.ReadFull(resp.Body, buf)
        if err != nil && err != io.ErrUnexpectedEOF {
                t.Fatalf("first read: %v", err)
        }
        if n != 64<<10 {
                t.Fatalf("first read = %d bytes, want 64KiB", n)
        }
        // The moment chunk 1 is HELD, chunk 2 must not exist yet. The wait is
        // BLOCKING on purpose: the client's read can complete on socket-buffered
        // bytes BEFORE the upstream goroutine runs close(firstWrite) — the
        // S13-build flake was exactly that scheduling race (a read is not a
        // flush-observation). What the test needs is the upstream's own flush
        // signal, which the channel carries; the impossible-guard was a latent
        // race in the test, not in the server.
        select {
        case <-firstWrite:
        case <-time.After(10 * time.Second):
                t.Fatal("the upstream never flushed chunk 1")
        }
        mu.Lock()
        se := secondExists
        mu.Unlock()
        if se {
                t.Fatal("STREAMING FAILED: chunk 1 was delivered only after chunk 2 existed (whole-body buffering) — the F1 contract")
        }
        rest, _ := io.ReadAll(resp.Body)
        if len(rest) != 64<<10 {
                t.Fatalf("tail = %d bytes, want 64KiB", len(rest))
        }
}

// 6. The end-to-end handoff: a Lane D request at the ASSET-CHAIN mount
// (no loopback mark) 302s to the token'd URL and sets the token cookie;
// following it lands on the page through the real server.
func TestLaneDHandoffFromAssetChain(t *testing.T) {
        lb, _, rt := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()

        // The asset-chain shape: a plain request (no mark) straight to the router.
        // M11 (the M9b embeds round): the handoff walk's representative page
        // moves to /settings.html — /dashboard.html left the Lane D class for
        // the island lanes (a token'd dashboard URL now answers the island
        // handoff, not the upstream proxy), so a still-Lane D page carries
        // the handoff subject (the decision-143 amendment class: assert the
        // page class the subject owns).
        // M25c (the D-06 settings family's page half): the representative
        // moves AGAIN — /settings.html left Lane D for the island lanes TOO
        // (the embedded settings doc's own Lane A lane); /reset.html (a
        // still-Lane D page) carries the handoff subject now, one recorded
        // reason: the F1 handoff is a pure Lane D subject.
        req := httptest.NewRequest(http.MethodGet, "/reset.html", nil)
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, req)

        if rec.Code != http.StatusFound {
                t.Fatalf("asset-chain Lane D status = %d, want 302 (the F1 handoff)", rec.Code)
        }
        loc := rec.Header().Get("Location")
        if !strings.HasPrefix(loc, base+"/") || !strings.HasSuffix(loc, "/reset.html") {
                t.Fatalf("handoff Location = %q, want %s/<token>/reset.html", loc, base)
        }
        var cookie string
        for _, c := range rec.Result().Cookies() {
                if c.Name == CookieName {
                        cookie = c.Value
                }
        }
        if cookie == "" || cookie != lb.Token() {
                t.Fatalf("the handoff must set %s=<token>, got %q", CookieName, cookie)
        }
        if c := rec.Result().Cookies()[0]; !c.HttpOnly {
                t.Fatal("the token cookie must be HttpOnly")
        }

        // Follow the handoff with a client carrying the cookie (the WebView's
        // shape): it lands on the page through the real server.
        cl := f1Client(t)
        freq, _ := http.NewRequest(http.MethodGet, loc, nil)
        freq.AddCookie(&http.Cookie{Name: CookieName, Value: cookie})
        resp, err := cl.Do(freq)
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("handoff follow status = %d, want 200", resp.StatusCode)
        }
}

// 6b. The loopback-marked request NEVER hands off again (the loop guard).
func TestLoopbackMarkPreventsHandoffLoop(t *testing.T) {
        _, _, rt := newF1(t, plainPages(nil), nil)
        req := httptest.NewRequest(http.MethodGet, "/dashboard.html", nil)
        req.Header.Set("Accept", "text/html")
        rec := httptest.NewRecorder()
        rt.ServeHTTP(rec, router.MarkLoopback(req))
        if rec.Code == http.StatusFound && strings.Contains(rec.Header().Get("Location"), "127.0.0.1") {
                t.Fatal("a loopback-sourced request handed off again — the redirect loop guard failed")
        }
        if rec.Code != http.StatusOK {
                t.Fatalf("loopback-sourced Lane D status = %d, want 200 (served, not handed off)", rec.Code)
        }
}

// 7. /__signin: POST runs the login ritual; GET (a navigation) serves the
// card — through the loopback, token-gated.
func TestSignInThroughLoopback(t *testing.T) {
        var gotLogin, gotPassword string
        login := func(ctx context.Context, login, password string) (bool, string) {
                gotLogin, gotPassword = login, password
                if password == "right" {
                        return true, ""
                }
                return false, "invalid_credentials"
        }
        lb, _, _ := newF1(t, plainPages(nil), login)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        resp, err := http.Post(base+"/__signin", "application/json",
                strings.NewReader(`{"login":"bench@local.test","password":"right"}`))
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"ok":true`) {
                t.Fatalf("signin POST → %d %s, want 200 {ok:true}", resp.StatusCode, body)
        }
        if gotLogin != "bench@local.test" || gotPassword != "right" {
                t.Fatalf("the login ritual saw %q/%q", gotLogin, gotPassword)
        }

        resp2, err := http.Post(base+"/__signin", "application/json",
                strings.NewReader(`{"login":"bench@local.test","password":"wrong"}`))
        if err != nil {
                t.Fatal(err)
        }
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusUnauthorized {
                t.Fatalf("bad signin → %d, want 401", resp2.StatusCode)
        }

        resp3, err := http.Get(base + "/__signin")
        if err != nil {
                t.Fatal(err)
        }
        defer resp3.Body.Close()
        card, _ := io.ReadAll(resp3.Body)
        if resp3.StatusCode != http.StatusOK || !strings.Contains(string(card), "Sign in to Hibana") {
                t.Fatalf("GET /__signin → %d, want the card page", resp3.StatusCode)
        }
        // No token → 404, the same as every other path.
        resp4, err := http.Post("http://"+lb.Addr()+"/__signin", "application/json",
                strings.NewReader(`{"login":"x","password":"y"}`))
        if err != nil {
                t.Fatal(err)
        }
        resp4.Body.Close()
        if resp4.StatusCode != http.StatusNotFound {
                t.Fatal("/__signin without the token must 404 like everything else")
        }
}

// 8. The 401 gate: an upstream 401 on a page navigation (Accept:
// text/html) serves the sign-in card instead — through the real server.
func TestUpstream401ServesCardThroughLoopback(t *testing.T) {
        // M11 (the M9b embeds round): the gate's representative page moves to
        // /reports.html — /dashboard.html left Lane D for the island lanes (the
        // loopback never proxies it upstream anymore, so an upstream 401 keyed
        // on the dashboard is unreachable by construction); a still-Lane D
        // page carries the gate subject (the decision-143 amendment class).
        // M16 (the reports/hurdles families): the subject moves AGAIN —
        // /reports.html left Lane D for the island lanes too; /gallery.html
        // (the Tier-4-gate-pending surface) carried the gate subject then.
        // M18 (the gallery round — decision 156): /gallery.html left Lane D
        // TOO (the island lane) — /settings.html (a still-Lane D page)
        // carries the gate subject now, one recorded reason: the settings
        // page is the heaviest still-gateway surface (row 24), the honest
        // place a mid-session 401 lands.
        // M25c (the D-06 settings family's page half): the subject moves
        // AGAIN — /settings.html left Lane D for the island lanes TOO (the
        // embedded settings doc's own Lane A lane; the loopback answers the
        // island handoff, so an upstream 401 keyed on the settings page is
        // unreachable by construction); /reset.html (a still-Lane D page)
        // carries the gate subject now, one recorded reason: the mid-session
        // 401 gate is a pure Lane D subject.
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/reset.html" {
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte("<!doctype html><html><body>denied</body></html>"))
                        return
                }
                plainPages(nil)(w, r)
        }
        lb, _, _ := newF1(t, up, func(ctx context.Context, l, p string) (bool, string) { return true, "" })
        base := "http://" + lb.Addr() + "/" + lb.Token()

        req, _ := http.NewRequest(http.MethodGet, base+"/reset.html", nil)
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("401-gated page → %d, want 200 (the card)", resp.StatusCode)
        }
        if !strings.Contains(string(body), "Sign in to Hibana") {
                t.Fatalf("the 401 did not serve the card: %.80s", body)
        }
        if strings.Contains(string(body), "denied") {
                t.Fatal("the upstream 401 body leaked through the gate")
        }
}

// 9. The login-redirect gate: an upstream 3xx to /login.html on a page
// navigation serves the card (the second shape of §6.4's trigger).
func TestLoginRedirectServesCardThroughLoopback(t *testing.T) {
        // M11 (the M9b embeds round): the representative page moves to
        // /reports.html — /dashboard.html left Lane D for the island lanes
        // (the loopback never proxies it upstream anymore); a still-Lane D
        // page carries the redirect-gate subject (the 143-class amendment).
        // M16 (the reports/hurdles families): the subject moves AGAIN —
        // /reports.html left Lane D for the island lanes this round (the
        // loopback now hands it to the asset server); /gallery.html was a
        // Tier-4-gate-pending page that still proxied upstream, so IT
        // carried the redirect-gate subject then.
        // M18 (the gallery round — decision 156): /gallery.html left Lane D
        // TOO (the island lane) — /settings.html (a still-Lane D page)
        // carries the redirect-gate subject now, one recorded reason: the
        // login-redirect shape is a pure gateway subject (the upstream 302
        // the gateWriter rewrites), which an island page never shows.
        // M25c (the D-06 settings family's page half): the subject moves
        // AGAIN — /settings.html left Lane D for the island lanes TOO (the
        // embedded settings doc's own Lane A lane); /reset.html (a
        // still-Lane D page) carries the redirect-gate subject now, one
        // recorded reason: the reset surface is a pure gateway subject.
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/reset.html" {
                        w.Header().Set("Location", "/login.html?next=/reset.html")
                        w.WriteHeader(http.StatusFound)
                        return
                }
                plainPages(nil)(w, r)
        }
        lb, _, _ := newF1(t, up, nil)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        req, _ := http.NewRequest(http.MethodGet, base+"/reset.html", nil)
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        resp, err := f1Client(t).Do(req) // no-follow: we assert OUR card, not the upstream redirect
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        body, _ := io.ReadAll(resp.Body)
        if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Sign in to Hibana") {
                t.Fatalf("login-redirect → %d, want the card (200)", resp.StatusCode)
        }
}

// 10. The upstream 401 on a NON-navigation (an API fetch — Accept:
// application/json) passes through: the page's own JS handles auth
// errors; the gate only owns navigations.
func TestAPI401PassesThrough(t *testing.T) {
        up := func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "application/json")
                w.WriteHeader(http.StatusUnauthorized)
                _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
        }
        lb, _, _ := newF1(t, up, nil)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        req, _ := http.NewRequest(http.MethodGet, base+"/api/auth/me", nil)
        req.Header.Set("Accept", "application/json")
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        if resp.StatusCode != http.StatusUnauthorized {
                t.Fatalf("API 401 → %d, want 401 passed through", resp.StatusCode)
        }
}

// 11. The conditional/cache translation is observable end-to-end through
// the real server (the decision-31 observable the Windows smoke also
// asserts at the page).
func TestETagAndLastModifiedNeverReachTheClient(t *testing.T) {
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.Header.Get("If-None-Match") != "" {
                        t.Errorf("the upstream saw a conditional: %q", r.Header.Get("If-None-Match"))
                }
                w.Header().Set("ETag", `"s08"`)
                w.Header().Set("Last-Modified", "Wed, 21 Oct 2015 07:28:00 GMT")
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"ok":true}`))
        }
        lb, _, _ := newF1(t, up, nil)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        req, _ := http.NewRequest(http.MethodGet, base+"/api/data", nil)
        req.Header.Set("If-None-Match", `"s08"`)
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        defer resp.Body.Close()
        if resp.Header.Get("ETag") != "" || resp.Header.Get("Last-Modified") != "" {
                t.Fatal("the validators reached the WebView through the real server")
        }
        if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
                t.Fatalf("Cache-Control = %q, want no-store", cc)
        }
}

// 12. The blocklist answers through the loopback too (the pages get the
// bundled page, /api/admin/* gets the JSON shape) — encoded variants in
// internal/router's battery.
func TestBlocklistThroughLoopback(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        resp, err := http.Get(base + "/admin.html")
        if err != nil {
                t.Fatal(err)
        }
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Available on the web only") {
                t.Fatalf("/admin.html → %d, want the blocked page", resp.StatusCode)
        }

        resp2, err := http.Get(base + "/api/admin/users")
        if err != nil {
                t.Fatal(err)
        }
        b2, _ := io.ReadAll(resp2.Body)
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusForbidden || !strings.Contains(string(b2), "desktop_blocked") {
                t.Fatalf("/api/admin/users → %d %s, want 403 desktop_blocked", resp2.StatusCode, b2)
        }

        // Encoded variant through the real HTTP server.
        resp3, err := http.Get(base + "/%61dmin.html")
        if err != nil {
                t.Fatal(err)
        }
        resp3.Body.Close()
        if resp3.StatusCode != http.StatusOK {
                t.Fatalf("encoded /%%61dmin.html → %d, want the blocked page (200)", resp3.StatusCode)
        }
}

// 13. NAVIGATION NORMALIZATION (the S08 CI lesson): a root-relative
// DOCUMENT request (Accept: text/html) authorized via the referer/cookie
// arm is redirected to its token'd twin — so every document the WebView
// shows lives under the token and its subresources authorize through the
// Referer arm even though the handoff's Set-Cookie never lands (the
// WebResourceRequested cookie plumbing, live-proven twice on CI). A
// SUBRESOURCE-shaped request (no text/html Accept) serves in place.
func TestNavigationNormalizationToTokenPath(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        base := "http://" + lb.Addr()
        cl := f1Client(t)

        // The navigation shape: no token in the path, the token in the Referer
        // (the shape the CI failure produced: the prior document was token'd).
        // M22b (the mirror-v12 round's page half): the subject moved to
        // /notifications.html — /project.html left the gateway class for the
        // island lanes (an island doc's root-relative request hands off to
        // wails.localhost, never the token'd normalization); the notifications
        // page was the thinnest still-gateway host (the decision-143 amendment
        // class — the amendment moves with the lane, never a weakened test).
        // M25d (decision 133's page): the host moves AGAIN — /notifications.html
        // left the gateway class for the island lanes TOO (the M25d embed);
        // /signup.html (a still-gateway pre-auth page) carries the
        // normalization subject now, one recorded reason.
        req, _ := http.NewRequest(http.MethodGet, base+"/signup.html?id=g1", nil)
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        req.Header.Set("Referer", base+"/"+lb.Token()+"/dashboard.html")
        resp, err := cl.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        resp.Body.Close()
        if resp.StatusCode != http.StatusFound {
                t.Fatalf("root-relative navigation → %d, want 302 to the token'd twin", resp.StatusCode)
        }
        if loc := resp.Header.Get("Location"); loc != "/"+lb.Token()+"/signup.html?id=g1" {
                t.Fatalf("normalization Location = %q, want the token'd twin with the query", loc)
        }

        // Following it: the page serves, token'd.
        req2, _ := http.NewRequest(http.MethodGet, base+"/"+lb.Token()+"/signup.html?id=g1", nil)
        req2.Header.Set("Accept", "text/html")
        resp2, err := cl.Do(req2)
        if err != nil {
                t.Fatal(err)
        }
        defer resp2.Body.Close()
        if resp2.StatusCode != http.StatusOK {
                t.Fatalf("token'd follow → %d", resp2.StatusCode)
        }
        body2, _ := io.ReadAll(resp2.Body)
        if !strings.Contains(string(body2), "signup.html") {
                t.Fatalf("the token'd follow did not serve the page: %.80s", body2)
        }

        // The subresource shape (no text/html Accept) serves IN PLACE — no
        // redirect loop for scripts/styles/fetches.
        req3, _ := http.NewRequest(http.MethodGet, base+"/_smoke-ish.js", nil)
        req3.Header.Set("Referer", base+"/"+lb.Token()+"/signup.html")
        resp3, err := cl.Do(req3)
        if err != nil {
                t.Fatal(err)
        }
        resp3.Body.Close()
        if resp3.StatusCode == http.StatusFound {
                t.Fatal("a subresource-shaped request must not be redirected (only navigations normalize)")
        }
}

// 14. The normalization never fires without authorization (the plain 404
// stays the answer for tokenless foreign navigations).
func TestNormalizationRequiresAuthorization(t *testing.T) {
        lb, _, _ := newF1(t, plainPages(nil), nil)
        // M22b: the subject followed the normalization test's own move —
        // /notifications.html, a then-still-gateway page (the /project.html
        // move's decision-143 class).
        // M25d (decision 133's page): the subject follows the move AGAIN —
        // /signup.html (the notifications page left the gateway class for
        // the island lanes; the pre-auth pages are the class's remainder).
        req, _ := http.NewRequest(http.MethodGet, "http://"+lb.Addr()+"/signup.html", nil)
        req.Header.Set("Accept", "text/html")
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
                t.Fatal(err)
        }
        resp.Body.Close()
        if resp.StatusCode != http.StatusNotFound {
                t.Fatalf("tokenless navigation → %d, want the plain 404", resp.StatusCode)
        }
}
