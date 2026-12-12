package loopback

// s09_test.go — the S09 gateway-completeness battery through the REAL
// loopback server (spec §15A S09's exit checks, the Linux half): the
// Save-as flow end-to-end (the file lands; page fetches still stream), the
// /__extopen route (token-gated, the wired OpenURL), the rail navigation
// between lanes (the island handoff + the tokenless normalization), and
// the sign-in card's signup/reset links.

import (
        "context"
        "io"
        "net/http"
        "net/http/httptest"
        "net/url"
        "os"
        "path/filepath"
        "strings"
        "sync"
        "testing"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/auth"
        "hibana/desktop/internal/gateway"
        "hibana/desktop/internal/router"
        "hibana/desktop/internal/ui"
)

// newF1S09 mirrors newF1 with the S09 seams wired (Save + OpenURL) — the
// same production chain (real api.Client + bridge + router + loopback,
// real island bytes on disk).
func newF1S09(t *testing.T, upstream http.HandlerFunc, save gateway.SaveFunc, open router.OpenURLFunc) (*Server, *httptest.Server) {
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

        opts := router.Options{
                Client:   client,
                Loopback: mustURL(t, lb.BaseURL()),
                Prefs:    func() (string, string) { return "claude-dark", "en" },
                Login:    nil,
                Save:     save,
                OpenURL:  open,
        }
        rt, err := router.New(opts)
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
        return lb, up
}

// 1. THE SAVE-AS FLOW END-TO-END: a download-triggered document request
// through the REAL server 204s and the wired Save writes the exact bytes;
// the SAME endpoint fetched page-style (Sec-Fetch-Dest: empty) still
// STREAMS AT THE PAGE (the composition rule holds through the loopback —
// the S08 exit proof's shape).
func TestS09SaveAsThroughTheLoopback(t *testing.T) {
        var mu sync.Mutex
        saved := ""
        savedBytes := 0
        saveFn := func(_ context.Context, filename, contentType string, body io.Reader) bool {
                n, _ := io.Copy(io.Discard, body)
                mu.Lock()
                saved, savedBytes = filename, int(n)
                mu.Unlock()
                return true
        }
        up := func(w http.ResponseWriter, r *http.Request) {
                switch r.URL.Path {
                case "/api/export/calendar.ics":
                        w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                        w.Header().Set("Content-Disposition", `attachment; filename="hibana-calendar.ics"`)
                        _, _ = w.Write([]byte("ICS-BODY-12345"))
                case "/dashboard.html":
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>d</body></html>"))
                default:
                        w.WriteHeader(http.StatusNotFound)
                }
        }
        lb, _ := newF1S09(t, up, saveFn, nil)
        base := "http://" + lb.Addr() + "/" + lb.Token()

        // The link-clicked download (the OBSERVED anchor shape: Dest empty +
        // Mode navigate + an empty Accept): intercepted.
        docReq, _ := http.NewRequest(http.MethodGet, base+"/api/export/calendar.ics", nil)
        docReq.Header.Set("Sec-Fetch-Dest", "empty")
        docReq.Header.Set("Sec-Fetch-Mode", "navigate")
        resp, err := f1Client(t).Do(docReq)
        if err != nil {
                t.Fatal(err)
        }
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusNoContent || len(body) != 0 {
                t.Fatalf("document download → %d %q, want 204 empty (the Save-as took it)", resp.StatusCode, body)
        }
        mu.Lock()
        fn, nb := saved, savedBytes
        mu.Unlock()
        if fn != "hibana-calendar.ics" || nb != len("ICS-BODY-12345") {
                t.Fatalf("Save saw filename=%q bytes=%d, want hibana-calendar.ics / %d", fn, nb, len("ICS-BODY-12345"))
        }

        // The page's fetch on the SAME endpoint: streams (the S08 proof shape).
        fetchReq, _ := http.NewRequest(http.MethodGet, base+"/api/export/calendar.ics", nil)
        fetchReq.Header.Set("Sec-Fetch-Dest", "empty")
        fetchReq.Header.Set("Sec-Fetch-Mode", "cors")
        fetchReq.Header.Set("Accept", "*/*")
        resp2, err := f1Client(t).Do(fetchReq)
        if err != nil {
                t.Fatal(err)
        }
        b2, _ := io.ReadAll(resp2.Body)
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusOK || string(b2) != "ICS-BODY-12345" {
                t.Fatalf("page fetch → %d %q, want 200 with the streamed body", resp2.StatusCode, b2)
        }
}

// 2. THE EXTERNAL-LINKS ROUTE through the real server: the token'd POST
// reaches the wired OpenURL; the tokenless POST dies at the gate.
func TestS09ExtOpenThroughTheLoopback(t *testing.T) {
        var got string
        openFn := func(_ context.Context, rawURL string) error {
                got = rawURL
                return nil
        }
        up := func(w http.ResponseWriter, r *http.Request) {
                w.WriteHeader(http.StatusNotFound)
        }
        lb, _ := newF1S09(t, up, nil, openFn)
        base := "http://" + lb.Addr()

        resp, err := http.Post(base+"/"+lb.Token()+"/__extopen?url="+url.QueryEscape("https://github.com/assadigit"), "", nil)
        if err != nil {
                t.Fatal(err)
        }
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("token'd extopen → %d %s", resp.StatusCode, body)
        }
        if got != "https://github.com/assadigit" {
                t.Fatalf("OpenURL saw %q", got)
        }

        resp2, err := http.Post(base+"/__extopen?url=https://evil.example", "", nil)
        if err != nil {
                t.Fatal(err)
        }
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusNotFound {
                t.Fatalf("tokenless extopen → %d, want the plain 404 (the token gate)", resp2.StatusCode)
        }
}

// 3. THE RAIL NAVIGATION BETWEEN LANES: the web rail's /kanban link (an
// island path) arriving through the loopback — carrying the gateway
// page's Referer (the rail's shape at the loopback origin) — hands off
// back to wails.localhost; a tokenless web-page navigation normalizes to
// its token'd twin (decision 33 — the rail's root-relative links).
func TestS09RailNavigationBetweenLanes(t *testing.T) {
        up := plainPages(nil)
        lb, _ := newF1S09(t, up, nil, nil)
        base := "http://" + lb.Addr()

        // Rail link: /kanban from a token'd gateway page (Referer arm). The
        // load-bearing lane order (RECON §10.3) makes this a two-hop chain:
        // the tokenless navigation first normalizes to its token'd twin
        // (decision 33), and the token'd island path then hands off back to
        // wails.localhost (the island handoff) — the WebView follows both.
        req, _ := http.NewRequest(http.MethodGet, base+"/kanban", nil)
        req.Header.Set("Referer", base+"/"+lb.Token()+"/dashboard.html")
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        resp, err := f1Client(t).Do(req)
        if err != nil {
                t.Fatal(err)
        }
        resp.Body.Close()
        if resp.StatusCode != http.StatusFound {
                t.Fatalf("rail /kanban → %d, want the normalization hop (302)", resp.StatusCode)
        }
        twin := resp.Header.Get("Location")
        if !strings.HasPrefix(twin, "/"+lb.Token()+"/kanban") {
                t.Fatalf("normalization Location = %q, want the token'd twin", twin)
        }
        req2, _ := http.NewRequest(http.MethodGet, base+twin, nil)
        req2.Header.Set("Accept", "text/html,application/xhtml+xml")
        resp2, err := f1Client(t).Do(req2)
        if err != nil {
                t.Fatal(err)
        }
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusFound || resp2.Header.Get("Location") != "http://wails.localhost/kanban" {
                t.Fatalf("the token'd twin → %d %q, want the island handoff 302 to wails.localhost/kanban", resp2.StatusCode, resp2.Header.Get("Location"))
        }

        // The other lane direction: a rail link to another web page
        // (root-relative, tokenless navigation) normalizes to the token'd twin.
        reqWeb, _ := http.NewRequest(http.MethodGet, base+"/projects.html", nil)
        reqWeb.Header.Set("Referer", base+"/"+lb.Token()+"/dashboard.html")
        reqWeb.Header.Set("Accept", "text/html,application/xhtml+xml")
        respWeb, err := f1Client(t).Do(reqWeb)
        if err != nil {
                t.Fatal(err)
        }
        respWeb.Body.Close()
        if respWeb.StatusCode != http.StatusFound {
                t.Fatalf("tokenless rail navigation → %d, want the normalization 302", respWeb.StatusCode)
        }
        loc := respWeb.Header.Get("Location")
        if !strings.HasPrefix(loc, "/"+lb.Token()+"/projects.html") {
                t.Fatalf("normalization Location = %q, want the token'd twin", loc)
        }
}

// 4. THE SIGN-IN CARD'S LINKS (§6.4's sign-in card refinements): the card
// served through the loopback carries the signup + reset links.
func TestS09SignInCardLinks(t *testing.T) {
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/dashboard.html" {
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>d</body></html>"))
                        return
                }
                w.WriteHeader(http.StatusNotFound)
        }
        lb, _ := newF1S09(t, up, nil, nil)

        // The direct card GET.
        resp, err := http.Get("http://" + lb.Addr() + "/" + lb.Token() + "/__signin")
        if err != nil {
                t.Fatal(err)
        }
        card, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("GET /__signin → %d", resp.StatusCode)
        }
        if !strings.Contains(string(card), `href="/signup.html"`) || !strings.Contains(string(card), `href="/reset.html"`) {
                t.Fatalf("the sign-in card is missing the signup/reset links (§6.4 rows 2-3: reachable from the card)")
        }

        // The gated 401 card carries them too (the real trigger shape).
        up401 := func(w http.ResponseWriter, r *http.Request) {
                w.WriteHeader(http.StatusUnauthorized)
                _, _ = w.Write([]byte("unauthorized"))
        }
        lb2, _ := newF1S09(t, up401, nil, nil)
        // M11 (the M9b embeds round): the gated-card walk's representative
        // page moves to /settings.html — /dashboard.html left Lane D for the
        // island lanes (the loopback answers it with the island handoff, so
        // the upstream 401 the gate answers never fires); a still-Lane D page
        // carries the gated-card subject (the 143-class amendment).
        req, _ := http.NewRequest(http.MethodGet, "http://"+lb2.Addr()+"/"+lb2.Token()+"/settings.html", nil)
        req.Header.Set("Accept", "text/html,application/xhtml+xml")
        resp2, err := f1Client(t).Do(req)
        if err != nil {
                t.Fatal(err)
        }
        card2, _ := io.ReadAll(resp2.Body)
        resp2.Body.Close()
        if resp2.StatusCode != http.StatusOK {
                t.Fatalf("401 gate → %d, want the card's 200", resp2.StatusCode)
        }
        if !strings.Contains(string(card2), `href="/signup.html"`) {
                t.Fatal("the gated card must carry the signup link too")
        }
}

// 5. THE SETTINGS CARD + the S09 script through the real server: the
// gateway /settings.html carries the Desktop card + the drop guard.
func TestS09SettingsCardThroughTheLoopback(t *testing.T) {
        up := func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/settings.html" {
                        w.Header().Set("Content-Type", "text/html; charset=utf-8")
                        _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>settings</body></html>"))
                        return
                }
                w.WriteHeader(http.StatusNotFound)
        }
        lb, _ := newF1S09(t, up, nil, nil)

        resp, err := http.Get("http://" + lb.Addr() + "/" + lb.Token() + "/settings.html")
        if err != nil {
                t.Fatal(err)
        }
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("settings.html → %d", resp.StatusCode)
        }
        if !strings.Contains(string(body), `id="hibana-desktop-card"`) {
                t.Fatal("the Desktop settings card is missing through the loopback")
        }
        if !strings.Contains(string(body), "__hibanaDropGuard") {
                t.Fatal("the drop guard is missing through the loopback")
        }
}

// (end of the S09 battery)
