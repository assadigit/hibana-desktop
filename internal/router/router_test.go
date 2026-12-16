package router

// The S07 lane-order tests, headless on Linux against the loopback replica
// of the Wails v2.17.0 asset-server dispatch (LoopbackHandler). Every test
// asserts BOTH halves of the §6.2 contract:
//
//   - the island lanes (0–A) answer WITHOUT the upstream ever being hit
//     (§9.1: the Kanban island keeps working, untouched by the router);
//   - the new traffic (B/C/D) reaches the upstream with the Go-held cookie
//     and the trusted Origin.
//
// The upstream fake implements the same endpoint shapes the Windows CDP
// smoke drives against the real localnode server: login (Set-Cookie), me,
// a write (notes), the pages, and a redirect.

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/ui"
)

// fakeUpstream serves the shapes the G1 scenarios need and counts hits.
type fakeUpstream struct {
	hits atomic.Int64
	// lastWrite records what the last write request carried upstream.
	lastWriteMethod atomic.Value // string
	lastWriteOrigin atomic.Value // string
	lastWriteBody   atomic.Value // []byte

	// the G1 loopback scenarios (the same shapes the Windows CDP smoke
	// drives): multipart observation + the streamed download's timestamps.
	importCT       atomic.Value // string — the multipart Content-Type
	importFiles    atomic.Int64 // files parsed by the upstream form reader
	icsFirstFlush  atomic.Int64 // unix-ns of chunk 1's flush
	icsSecondWrite atomic.Int64 // unix-ns of chunk 2's write
	// icsContinue, when non-nil, GATES chunk 2 on the test closing it — the
	// deterministic streaming proof (the client holds chunk 1 first).
	icsContinue chan struct{}
}

func (f *fakeUpstream) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		switch {
		case r.URL.Path == "/api/auth/login" && r.Method == http.MethodPost:
			var creds struct {
				Login    string `json:"login"`
				Password string `json:"password"`
			}
			_ = json.NewDecoder(r.Body).Decode(&creds)
			if creds.Login == "" || creds.Password == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"bad_credentials"}`))
				return
			}
			w.Header().Add("Set-Cookie", api.SessionCookie+"=tok-g1; Path=/; Secure; HttpOnly")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))

		case r.URL.Path == "/api/auth/me":
			if !strings.Contains(r.Header.Get("Cookie"), "tok-g1") {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"user":{"id":"u1","email":"bench@local.test","role":"member"}}`))

		case r.URL.Path == "/api/notes" && r.Method == http.MethodPost:
			b, _ := io.ReadAll(r.Body)
			f.lastWriteMethod.Store(r.Method)
			f.lastWriteOrigin.Store(r.Header.Get("Origin"))
			f.lastWriteBody.Store(b)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ok":true,"id":"note-g1"}`))

		case r.URL.Path == "/api/nav":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"items":[]}`))

		case r.URL.Path == "/api/import/obsidian" && r.Method == http.MethodPost:
			f.importCT.Store(r.Header.Get("Content-Type"))
			mr := multipart.NewReader(r.Body, strings.TrimPrefix(
				r.Header.Get("Content-Type"), "multipart/form-data; boundary="))
			form, err := mr.ReadForm(1 << 20)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"bad_multipart"}`))
				return
			}
			f.importFiles.Store(int64(len(form.File["files"])))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"imported":1}`))

		case r.URL.Path == "/api/export/calendar.ics":
			w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="hibana.ics"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(bytes.Repeat([]byte("X"), 64<<10)) // chunk 1
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			f.icsFirstFlush.Store(time.Now().UnixNano())
			if f.icsContinue != nil {
				<-f.icsContinue // hold chunk 2 until the client has read chunk 1
			} else {
				time.Sleep(50 * time.Millisecond)
			}
			f.icsSecondWrite.Store(time.Now().UnixNano())
			_, _ = w.Write(bytes.Repeat([]byte("Y"), 64<<10)) // chunk 2

		case strings.HasPrefix(r.URL.Path, "/api/media/") &&
			(r.Method == http.MethodGet || r.Method == http.MethodHead):
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "private, max-age=3600")
			_, _ = w.Write([]byte("\x89PNG-tile"))

		// M25d (decision 133's page — the owner's four-part order part D):
		// /notifications.html is an ISLAND LANE now (the M25d embed) — this
		// upstream arm stays only as the fixture's historical shape; no
		// desktop test reaches it (the M16 /timeline style).
		// M25d (decision 133's page — the owner's four-part order part D):
		// /notifications.html is an ISLAND LANE now (the M25d embed) — this
		// upstream arm stays only as the fixture's historical shape; no
		// desktop test reaches it (the M16 /timeline style).
		case r.URL.Path == "/dashboard.html" || r.URL.Path == "/project.html" ||
			r.URL.Path == "/settings.html" || r.URL.Path == "/reports.html" ||
			r.URL.Path == "/notifications.html" || r.URL.Path == "/signup.html" ||
			r.URL.Path == "/gallery.html" || r.URL.Path == "/reset.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><title>" + r.URL.Path + "</title><p>page body</p>"))

		case r.URL.Path == "/timeline":
			// M16: /timeline is an island lane now (the reports doc's
			// legacy alias) — this arm stays only as the fixture's
			// historical shape; no desktop test reaches it.
			w.Header().Set("Location", "/reports.html")
			w.WriteHeader(http.StatusMovedPermanently)

		case r.URL.Path == "/register":
			// M25d (decision 133's page — the owner's four-part order
			// part D): the upstream redirect subject moves from
			// extensionless /notifications (now an ISLAND LANE — the
			// loopback answers the island handoff before any upstream
			// hop) to /register — the web's OWN still-live 301 pair
			// (app.ts redirects /register → /signup, kept for old links);
			// the TARGET is /signup.html (a still-Lane D pre-auth page),
			// one recorded reason (the fixture + both assert sites moved
			// together — the M16/M18/M25c precedent).
			w.Header().Set("Location", "/signup.html")
			w.WriteHeader(http.StatusMovedPermanently)
		case r.URL.Path == "/notifications":
			// M25d: /notifications is an ISLAND LANE now (the M25d
			// embed) — this upstream arm stays only as the fixture's
			// historical shape; no desktop test reaches it (the M16
			// /timeline style).
			w.Header().Set("Location", "/reset.html")
			w.WriteHeader(http.StatusMovedPermanently)

		case r.URL.Path == "/sw.js":
			// The REAL service worker — if the router ever proxied this,
			// the web app's cache layer would install over the router.
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("self.addEventListener('fetch', e => e.respondWith(caches.match(e.request)))"))

		case r.URL.Path == "/api/media/screenshots" && r.Method == http.MethodDelete:
			f.lastWriteOrigin.Store(r.Header.Get("Origin"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))

		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
		}
	})
}

// newLoopback builds the whole production chain headless: a REAL api.Client
// against the fake upstream, the ui bridge, the router, the island FS, and
// the asset-server dispatch replica.
func newLoopback(t *testing.T) (*httptest.Server, *fakeUpstream) {
	t.Helper()
	fake := &fakeUpstream{}
	up := httptest.NewServer(fake.handler())
	t.Cleanup(up.Close)

	client, err := api.New(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	bridge := ui.New(client, "test", "testref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)

	rt, err := New(Options{Client: client})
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
	h := LoopbackHandler(os.DirFS(root), bridge, rt)
	lb := httptest.NewServer(h)
	t.Cleanup(lb.Close)
	return lb, fake
}

func httpDo(t *testing.T, srvURL, method, path string, hdr map[string]string, body []byte) (*http.Response, string) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, srvURL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.ContentLength = int64(len(body))
	}
	// The WebView's own headers — the router must sanitize them.
	req.Header.Set("Origin", "http://wails.localhost")
	if body == nil {
		req.Header.Del("Origin")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// 1. THE LANE ORDER — the island lanes answer with ZERO upstream traffic:
// the router is invisible to the existing app (§9.1).
func TestLaneOrderIslandNeverTouchesUpstream(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()

	for _, tc := range []struct{ path, need string }{
		{"/kanban", "board-page.js"},
		{"/", "login-gate"},
		{"/js/devboard.js", "window.hibanaFetch("},
		{"/sprint.html", "sp-timeline"},
		{"/icon.svg", "Hibana"},
	} {
		resp, body := httpDo(t, lb.URL, http.MethodGet, tc.path, nil, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status %d body %.200s", tc.path, resp.StatusCode, body)
		}
		if !strings.Contains(body, tc.need) {
			t.Fatalf("%s missing %q", tc.path, tc.need)
		}
	}
	if got := fake.hits.Load() - before; got != 0 {
		t.Fatalf("island requests leaked %d upstream hits — the router saw island traffic", got)
	}
}

// 2. The media lane keeps answering through MediaMiddleware (GET/HEAD only)
// — the router never sees it.
func TestMediaLaneStillProxiedByMiddleware(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()

	resp, body := httpDo(t, lb.URL, http.MethodGet, "/api/media/shots/abc.png", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(body, "\x89PNG") {
		t.Fatalf("media tile: %d %q", resp.StatusCode, body[:8])
	}
	if got := fake.hits.Load() - before; got != 1 {
		t.Fatalf("media lane hits=%d (want 1 — through the media middleware, not the router)", got)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("media Content-Type %q", ct)
	}
}

// 3. LANE C — the API passthrough: reads, writes (bodies + the trusted
// Origin), and the login round-trip's Set-Cookie capture — the G1 chain
// through the loopback replica of the asset server.
func TestLaneCPassthroughBodiesOriginAndSetCookie(t *testing.T) {
	lb, fake := newLoopback(t)

	// A read through Lane C.
	resp, body := httpDo(t, lb.URL, http.MethodGet, "/api/nav", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"items"`) {
		t.Fatalf("GET /api/nav: %d %s", resp.StatusCode, body)
	}

	// THE LOGIN ROUND-TRIP through the HTTP path: Set-Cookie must be
	// captured Go-side and NEVER delivered to the client.
	loginBody := []byte(`{"login":"bench@local.test","password":"localnode-fixture-password"}`)
	resp, body = httpDo(t, lb.URL, http.MethodPost, "/api/auth/login",
		map[string]string{"Content-Type": "application/json"}, loginBody)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, body)
	}
	if sc := resp.Header.Get("Set-Cookie"); sc != "" {
		t.Fatalf("Set-Cookie reached the client: %q — the session never leaves Go", sc)
	}
	// The authed read proves the jar carries it (the shared session).
	resp, body = httpDo(t, lb.URL, http.MethodGet, "/api/auth/me", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "bench@local.test") {
		t.Fatalf("authed me: %d %s — the jar did not capture the session", resp.StatusCode, body)
	}

	// A WRITE through Lane C: the body arrives byte-exact, the trusted
	// Origin replaces the WebView's.
	noteBody := []byte(`{"id":"g1-note","kind":"note","content":"written through the router"}`)
	resp, body = httpDo(t, lb.URL, http.MethodPost, "/api/notes",
		map[string]string{"Content-Type": "application/json"}, noteBody)
	if resp.StatusCode != http.StatusCreated || !strings.Contains(body, `"note-g1"`) {
		t.Fatalf("write: %d %s", resp.StatusCode, body)
	}
	if got, _ := fake.lastWriteBody.Load().([]byte); !bytes.Equal(got, noteBody) {
		t.Fatalf("write body not byte-exact: %q", got)
	}
	if got, _ := fake.lastWriteOrigin.Load().(string); got == "" || got == "http://wails.localhost" {
		t.Fatalf("write Origin %q — the trusted upstream stamp is missing (the WebView origin leaked)", got)
	}
}

// 4. LANE D — the gateway pages + the redirect passthrough.
func TestLaneDGatewayPagesAndRedirect(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()

	// M11 (the M9b embeds round): /dashboard.html left the Lane D class for
	// the island lanes (loopback.go's islandDocPaths + laneA.go's dispatch) —
	// it would answer the island handoff here, not the upstream proxy, and
	// the hits count would drop. /reports.html (a still-Lane D page) carried
	// the walk (the decision-143 amendment class: assert the page class the
	// subject owns; the M11 ownership is pinned in the loopback package's own
	// island-lane arms).
	// M16 (the reports/hurdles families): /reports.html left the Lane D class
	// for the island lanes TOO — /gallery.html (the Tier-4-gate-pending
	// surface) carried the walk then (the amendment moves with the lane,
	// never a weakened test).
	// M18 (the gallery round — decision 156): /gallery.html left the Lane D
	// class TOO (the island lane serves the embedded doc) —
	// /notifications.html (the thin still-gateway page) carries the walk
	// now, one recorded reason: the notifications surface is still an
	// honest ONLINE page (row 21), the thinnest Lane D host left.
	// M22b (the mirror-v12 round's page half): /project.html left the Lane D
	// class TOO (the island lane serves the embedded project detail doc) —
	// /signup.html (the card's own Create-account link target, a still-gateway
	// page the router never special-cases) joins the walk, one recorded
	// reason: the signup surface is a pure gateway subject (the web's own
	// unauthenticated document — NOT /login.html, which the router's sign-in
	// gate serves as the card itself; the amendment moves with the lane,
	// never a weakened test).
	// M25c (the D-06 settings family's page half): /settings.html left the
	// Lane D class TOO (the island lane serves the embedded settings doc) —
	// /reset.html (the card's own Forgot-password link target, a
	// still-gateway page the router never special-cases) joins the walk,
	// one recorded reason: the reset surface is a pure gateway subject.
	// M25d (decision 133's page — the owner's four-part order part D):
	// the notifications row LEAVES the walk — /notifications.html is an
	// island lane now (the M25d embed; its loopback answer is the
	// island-handoff 302, never the proxied page — the M22b project-row
	// precedent), so the walk is the pre-auth pair and 2 upstream hits.
	for _, p := range []string{"/signup.html", "/reset.html"} {
		resp, body := httpDo(t, lb.URL, http.MethodGet, p, nil, nil)
		if resp.StatusCode != http.StatusOK || !strings.Contains(body, "<title>"+p+"</title>") {
			t.Fatalf("%s: %d %.100s", p, resp.StatusCode, body)
		}
	}
	if got := fake.hits.Load() - before; got != 2 {
		t.Fatalf("pages produced %d upstream hits (want 2)", got)
	}

	// The redirect: delivered as-is; the follow-up hop re-enters the chain.
	// M16 (the reports/hurdles families): the subject moved from /timeline
	// (now an island lane — the reports doc's legacy alias; the loopback
	// answers the island handoff before any upstream hop) to
	// /notifications — a then-still-Lane D page whose fixture redirect
	// landed on /gallery.html. The amendment moves with the lane, never a
	// weakened test.
	// M25d (decision 133's page — the owner's four-part order part D): the
	// subject moves AGAIN — extensionless /notifications is an island lane
	// now (the M25d embed), so the host path is /register (the web's own
	// still-live 301 pair) and the fixture redirect lands on /signup.html
	// (a still-Lane D pre-auth page), one recorded reason.
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(lb.URL + "/register")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("redirect status %d", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/signup.html" {
		t.Fatalf("Location %q", loc)
	}
	resp2, body := httpDo(t, lb.URL, http.MethodGet, "/signup.html", nil, nil)
	if resp2.StatusCode != http.StatusOK || !strings.Contains(body, "signup.html") {
		t.Fatalf("follow-up: %d %s", resp2.StatusCode, body)
	}
}

// 5. The service-worker stub — the real sw.js must never be proxied.
func TestSWStubNeverProxies(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()
	resp, body := httpDo(t, lb.URL, http.MethodGet, "/sw.js", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sw.js %d", resp.StatusCode)
	}
	if !strings.Contains(body, "does nothing") && !strings.Contains(body, "stub") {
		t.Fatalf("sw stub body %q", body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/javascript" {
		t.Fatalf("sw Content-Type %q", ct)
	}
	if got := fake.hits.Load() - before; got != 0 {
		t.Fatalf("the REAL sw.js was proxied (%d hits)", got)
	}
	if strings.Contains(body, "caches.match") {
		t.Fatal("the upstream's real service worker leaked through")
	}
}

// 6. The offline placeholder — §6.2 point 6, both lane shapes.
func TestOfflinePlaceholder(t *testing.T) {
	fake := &fakeUpstream{}
	up := httptest.NewServer(fake.handler())
	upURL := up.URL
	up.Close() // unreachable now

	client, err := api.New(upURL)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := New(Options{Client: client})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(rt)
	t.Cleanup(ts.Close)

	// Lane D shape: the HTML page.
	resp, body := httpDo(t, ts.URL, http.MethodGet, "/dashboard.html", nil, nil)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("page offline status %d", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("offline Content-Type %q", resp.Header.Get("Content-Type"))
	}
	for _, need := range []string{"This page needs the internet", "این صفحه به اینترنت نیاز دارد", "/kanban"} {
		if !strings.Contains(body, need) {
			t.Fatalf("offline page missing %q", need)
		}
	}
	// Lane C shape: the JSON error.
	resp, body = httpDo(t, ts.URL, http.MethodGet, "/api/nav", nil, nil)
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body, "desktop_offline") {
		t.Fatalf("api offline: %d %s", resp.StatusCode, body)
	}
}

// 7. The Lane B seam — the registry short-circuits before any passthrough.
type fakeLocal struct {
	hits atomic.Int64
}

func (f *fakeLocal) Lookup(r *http.Request) (http.Handler, bool) {
	if r.Method == http.MethodPost && r.URL.Path == "/api/notes" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			f.hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"served":"local"}`))
		}), true
	}
	return nil, false
}

func TestLaneBRegistrySeam(t *testing.T) {
	fake := &fakeUpstream{}
	up := httptest.NewServer(fake.handler())
	t.Cleanup(up.Close)
	client, _ := api.New(up.URL)
	rt, err := New(Options{Client: client, Local: &fakeLocal{}})
	if err != nil {
		t.Fatal(err)
	}
	local := rt.local.(*fakeLocal)
	ts := httptest.NewServer(rt)
	t.Cleanup(ts.Close)
	before := fake.hits.Load()

	resp, body := httpDo(t, ts.URL, http.MethodPost, "/api/notes",
		map[string]string{"Content-Type": "application/json"},
		[]byte(`{"kind":"note","content":"local write"}`))
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"served":"local"`) {
		t.Fatalf("local write: %d %s", resp.StatusCode, body)
	}
	if local.hits.Load() != 1 {
		t.Fatalf("the local handler did not serve")
	}
	if got := fake.hits.Load() - before; got != 0 {
		t.Fatalf("a registered local endpoint leaked upstream (%d hits)", got)
	}
	// Unregistered endpoints still pass through.
	resp, body = httpDo(t, ts.URL, http.MethodPost, "/api/projects",
		map[string]string{"Content-Type": "application/json"}, []byte(`{}`))
	if resp.StatusCode != http.StatusNotFound || strings.Contains(body, "local") {
		t.Fatalf("unregistered path: %d %s", resp.StatusCode, body)
	}
	if fake.hits.Load() == before {
		t.Fatal("the unregistered write never reached the upstream")
	}
}

// 8. The media DELETE (non-GET /api/media/*) falls through the media
// middleware into the ROUTER (Lane C) — the media lane is GET/HEAD only.
func TestMediaDeleteRidesLaneC(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()
	fake.lastWriteOrigin.Store("")

	resp, body := httpDo(t, lb.URL, http.MethodDelete, "/api/media/screenshots?id=1", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("media delete: %d %s", resp.StatusCode, body)
	}
	if got := fake.hits.Load() - before; got != 1 {
		t.Fatalf("media delete hits=%d", got)
	}
	if got, _ := fake.lastWriteOrigin.Load().(string); got == "" || got == "http://wails.localhost" {
		t.Fatalf("the DELETE's Origin %q — the trusted stamp missing", got)
	}
}

// 9. The Wails runtime belt: runtime paths never proxy.
func TestWailsRuntimePathsNeverProxy(t *testing.T) {
	lb, fake := newLoopback(t)
	before := fake.hits.Load()
	resp, _ := httpDo(t, lb.URL, http.MethodGet, "/wails/ipc.js", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("runtime blob status %d — the loopback serves the marker", resp.StatusCode)
	}
	// The router's own belt (a runtime path reaching it directly):
	rt, err := New(Options{Client: mustClient(t, fake)})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/wails/runtime.js", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("router runtime-path belt: %d", rec.Code)
	}
	if got := fake.hits.Load() - before; got != 0 {
		t.Fatalf("runtime paths leaked upstream (%d)", got)
	}
}

// 10. THE G1 LOOPBACK MULTIPART — the upload scenario headless: a browser's
// exact multipart bytes POSTed through the LOOPBACK replica of the asset
// server (the non-GET dispatch straight into the router) arrive upstream
// with the boundary intact and the form parsing — the same proof the
// Windows CDP smoke drives against the real WebView2.
func TestLoopbackMultipartUpload(t *testing.T) {
	lb, fake := newLoopback(t)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("mode", "import"); err != nil {
		t.Fatal(err)
	}
	part, err := mw.CreateFormFile("files", "note.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("# Imported note\n\nbody text")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodPost, lb.URL+"/api/import/obsidian", bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", "http://wails.localhost") // what the WebView sends
	req.ContentLength = int64(buf.Len())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"imported":1`) {
		t.Fatalf("multipart POST: %d %s", resp.StatusCode, body)
	}
	if fake.importFiles.Load() != 1 {
		t.Fatalf("upstream parsed %d files, want 1 — the multipart body was mangled", fake.importFiles.Load())
	}
	ct, _ := fake.importCT.Load().(string)
	if !strings.HasPrefix(ct, "multipart/form-data; boundary=") {
		t.Fatalf("upstream Content-Type %q — the boundary was lost", ct)
	}
	boundary := strings.TrimPrefix(ct, "multipart/form-data; boundary=")
	if !bytes.Contains(buf.Bytes(), []byte("--"+boundary)) {
		t.Fatalf("the boundary %q does not match the sent bytes", boundary)
	}
}

// 11. THE G1 LOOPBACK STREAMED DOWNLOAD — the ics export scenario headless:
// through the FULL loopback chain (asset-handler replica included) the
// client holds chunk 1 BEFORE the upstream produces chunk 2 — the no-buffering
// proof, deterministic through the icsContinue gate.
func TestLoopbackStreamedDownload(t *testing.T) {
	lb, fake := newLoopback(t)
	fake.icsContinue = make(chan struct{})

	tr := &http.Transport{DisableCompression: true}
	client := &http.Client{Transport: tr, Timeout: 20 * time.Second}
	resp, err := client.Get(lb.URL + "/api/export/calendar.ics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/calendar") {
		t.Fatalf("Content-Type %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Fatalf("Content-Disposition %q", cd)
	}

	// Read chunk 1 while the upstream still owes chunk 2 (gated on
	// fake.icsContinue — nothing else can unblock it).
	buf1 := make([]byte, 64<<10)
	if _, err := io.ReadFull(resp.Body, buf1); err != nil {
		t.Fatalf("reading chunk 1: %v", err)
	}
	if buf1[0] != 'X' {
		t.Fatalf("chunk 1 starts %q", buf1[0])
	}
	// THE deterministic gate: chunk 1 is in the CLIENT's hands while
	// chunk 2 does NOT exist yet — the channel is still closed, and the
	// only key that can produce chunk 2 is in THIS goroutine's pocket.
	// (No clock comparison: the Windows runner's time.Now() collapses
	// sub-millisecond events into identical nanoseconds — the d25571b
	// CI failure.)
	if second := fake.icsSecondWrite.Load(); second != 0 {
		t.Fatalf("chunk 2 already existed at %d — the response was buffered whole", second)
	}
	if fake.icsFirstFlush.Load() == 0 {
		t.Fatal("the upstream never flushed chunk 1")
	}
	close(fake.icsContinue) // let chunk 2 exist now

	rest, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading chunk 2: %v", err)
	}
	if len(rest) != 64<<10 || rest[0] != 'Y' {
		t.Fatalf("chunk 2 wrong: n=%d first=%q", len(rest), rest[0])
	}
	if fake.icsSecondWrite.Load() == 0 {
		t.Fatal("the upstream never wrote chunk 2")
	}
}

func mustClient(t *testing.T, fake *fakeUpstream) *api.Client {
	t.Helper()
	up := httptest.NewServer(fake.handler())
	t.Cleanup(up.Close)
	c, err := api.New(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
