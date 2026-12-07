package gateway

// The Gate G1 mechanics, proven headless against a fake upstream — the same
// four things the Windows CDP smoke must prove through the real pinned
// Wails v2.17.0 asset server (spec §6.5):
//   1. request BODIES for POST/PATCH/PUT/DELETE (JSON and multipart with the
//      boundary preserved),
//   2. STREAMED responses (a chunk that reaches the client BEFORE the
//      upstream finishes the body — no whole-buffering in between),
//   3. REDIRECTS delivered (status + Location reach the client as-is; the
//      follow-up hop re-enters through here),
//   4. Set-Cookie captured into the Go jar AND removed from the response
//      (the web view never holds the session),
// plus the header contract: the trusted Origin on writes (the T6 gate),
// and the WebView's Cookie/Authorization/Referer never crossing.

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testProxy builds a Proxy against a fresh httptest upstream + jar, with
// the upstream's request-side observations recorded.
type upstreamSnoop struct {
	hits    atomic.Int64
	lastReq atomic.Value // *capturedRequest
}

type capturedRequest struct {
	method string
	path   string
	query  string
	header http.Header
	body   []byte
}

func newSnoopedUpstream(t *testing.T, fn http.HandlerFunc) (*httptest.Server, *upstreamSnoop) {
	t.Helper()
	snoop := &upstreamSnoop{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		snoop.hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body)) // fn re-reads the body
		snoop.lastReq.Store(&capturedRequest{
			method: r.Method, path: r.URL.Path, query: r.URL.RawQuery,
			header: r.Header.Clone(), body: body,
		})
		fn(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, snoop
}

func newTestProxy(t *testing.T, upstream *httptest.Server) (*Proxy, *cookiejar.Jar) {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProxy(upstream.URL, jar, upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	return p, jar
}

func do(t *testing.T, h http.Handler, method, path string, hdr http.Header, body io.Reader, clen int64) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header = hdr
	if body != nil {
		req.ContentLength = clen
	} else {
		req.ContentLength = 0
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// 1a. JSON write bodies: byte-exact forwarding + the trusted Origin stamp.
func TestWriteBodyAndTrustedOrigin(t *testing.T) {
	payload := `{"login":"bench@local.test","password":"localnode-fixture-password"}`
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"user":{"email":"bench@local.test"}}`))
	})
	p, _ := newTestProxy(t, srv)

	hdr := http.Header{}
	hdr.Set("Content-Type", "application/json")
	hdr.Set("Origin", "http://wails.localhost") // what the WebView actually sends
	hdr.Set("Referer", "http://wails.localhost/")
	hdr.Set("Cookie", "spoof=1") // a hostile/stale webview cookie must die here
	rec := do(t, p, http.MethodPost, "/api/auth/login", hdr, strings.NewReader(payload), int64(len(payload)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	cap := snoop.lastReq.Load().(*capturedRequest)
	if string(cap.body) != payload {
		t.Fatalf("body not byte-exact: %q", string(cap.body))
	}
	if got := cap.header.Get("Origin"); got != srv.URL {
		t.Fatalf("write carried Origin %q, want the trusted %q", got, srv.URL)
	}
	if got := cap.header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type %q", got)
	}
	if got := cap.header.Get("Cookie"); got != "" {
		t.Fatalf("the WebView's Cookie crossed: %q", got)
	}
	if got := cap.header.Get("Referer"); got != "" {
		t.Fatalf("the WebView's Referer crossed: %q", got)
	}
	// PATCH + DELETE ride the same stamp.
	for _, m := range []string{http.MethodPatch, http.MethodDelete, http.MethodPut} {
		rec := do(t, p, m, "/api/notes/111", http.Header{}, nil, 0)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status %d", m, rec.Code)
		}
		cap := snoop.lastReq.Load().(*capturedRequest)
		if got := cap.header.Get("Origin"); got != srv.URL {
			t.Fatalf("%s carried Origin %q", m, got)
		}
	}
	// GETs carry no Origin (and are never stamped).
	do(t, p, http.MethodGet, "/api/nav", http.Header{}, nil, 0)
	cap = snoop.lastReq.Load().(*capturedRequest)
	if got := cap.header.Get("Origin"); got != "" {
		t.Fatalf("GET carried an Origin %q — the stamp is writes-only", got)
	}
}

// 1b. MULTIPART bodies: the Content-Type boundary is forwarded verbatim and
// the upstream form-data parses — G1's upload half.
func TestMultipartBodyForwarded(t *testing.T) {
	var gotForm atomic.Value
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data;") {
			http.Error(w, "not multipart", http.StatusBadRequest)
			return
		}
		ctHeader := r.Header.Get("Content-Type")
		boundary := strings.TrimSuffix(strings.TrimPrefix(ctHeader, "multipart/form-data; boundary="), "")
		mr := multipart.NewReader(r.Body, boundary)
		form, err := mr.ReadForm(1 << 20)
		if err != nil {
			http.Error(w, "form parse: "+err.Error(), http.StatusBadRequest)
			return
		}
		fh := form.File["files"]
		gotForm.Store(len(fh))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"imported":1}`))
	})
	p, _ := newTestProxy(t, srv)

	// The exact multipart bytes a browser's FormData would emit.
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

	hdr := http.Header{}
	hdr.Set("Content-Type", mw.FormDataContentType())
	hdr.Set("Origin", "http://wails.localhost")
	rec := do(t, p, http.MethodPost, "/api/import/obsidian", hdr, bytes.NewReader(buf.Bytes()), int64(buf.Len()))

	if rec.Code != http.StatusOK {
		t.Fatalf("multipart POST status %d body %q", rec.Code, rec.Body.String())
	}
	if n, _ := gotForm.Load().(int); n != 1 {
		t.Fatalf("upstream parsed %d files, want 1", n)
	}
	cap := snoop.lastReq.Load().(*capturedRequest)
	if !bytes.Equal(cap.body, buf.Bytes()) {
		t.Fatalf("multipart body not byte-exact (%d vs %d bytes)", len(cap.body), buf.Len())
	}
	if !strings.Contains(rec.Body.String(), `"imported":1`) {
		t.Fatalf("response body lost: %q", rec.Body.String())
	}
}

// 2. STREAMED responses: the first chunk reaches the CLIENT before the
// upstream finishes the body — proof there is no whole-body buffering in
// the proxy. (The pinned asset server's streaming behavior is what the
// Windows smoke proves; this pins the Go half.)
func TestResponseStreamingNoBuffering(t *testing.T) {
	firstSent := make(chan struct{})
	continueUpstream := make(chan struct{})
	srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/calendar")
		w.Header().Set("Content-Disposition", `attachment; filename="hibana.ics"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(bytes.Repeat([]byte("X"), 64<<10)) // part 1
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		close(firstSent)
		<-continueUpstream // hold part 2 until the client has read part 1
		_, _ = w.Write(bytes.Repeat([]byte("Y"), 64<<10))
	})
	p, _ := newTestProxy(t, srv)

	// A REAL http client over the wire (a recorder can't show timing).
	proxied := httptest.NewServer(p)
	t.Cleanup(proxied.Close)
	tr := &http.Transport{DisableCompression: true}
	client := &http.Client{Transport: tr, Timeout: 20 * time.Second}

	resp, err := client.Get(proxied.URL + "/api/export/calendar.ics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/calendar" {
		t.Fatalf("Content-Type %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Fatalf("Content-Disposition lost: %q", cd)
	}

	// Read part 1 while the upstream still owes part 2.
	buf := make([]byte, 64<<10)
	n, err := io.ReadFull(resp.Body, buf)
	if err != nil {
		t.Fatalf("reading part 1: %v", err)
	}
	if n != 64<<10 || buf[0] != 'X' {
		t.Fatalf("part 1 wrong: n=%d first=%q", n, string(buf[0]))
	}
	select {
	case <-firstSent:
	default:
		t.Fatal("client has part 1 while the upstream has NOT yet produced it — impossible; the snoop is inverted")
	}
	// The gate: part 1 must be in the CLIENT's hands before part 2 exists.
	sent := false
	select {
	case <-firstSent:
		sent = true
	default:
	}
	if !sent {
		t.Fatal("upstream did not send part 1")
	}
	close(continueUpstream)
	rest, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 64<<10 || rest[0] != 'Y' {
		t.Fatalf("part 2 wrong: n=%d first=%q", len(rest), string(rest[0]))
	}
}

// 3. REDIRECTS: the 3xx + Location are delivered to the client as-is; the
// proxy does not follow Go-side. The client's follow-up hop re-enters.
func TestRedirectDeliveredNotFollowed(t *testing.T) {
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/timeline" {
			w.Header().Set("Location", "/reports.html")
			w.WriteHeader(http.StatusMovedPermanently)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>Reports</title>"))
	})
	p, _ := newTestProxy(t, srv)

	rec := do(t, p, http.MethodGet, "/timeline", http.Header{}, nil, 0)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("status %d — the proxy followed or ate the redirect", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/reports.html" {
		t.Fatalf("Location %q", loc)
	}
	if snoop.hits.Load() != 1 {
		t.Fatalf("hits %d — only the /timeline hop may touch the upstream", snoop.hits.Load())
	}
	// The WebView's follow-up hop re-enters through the same proxy.
	rec = do(t, p, http.MethodGet, "/reports.html", http.Header{}, nil, 0)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Reports") {
		t.Fatalf("follow-up hop: %d %q", rec.Code, rec.Body.String())
	}
	if snoop.hits.Load() != 2 {
		t.Fatalf("hits %d after the follow-up", snoop.hits.Load())
	}
}

// 4. Set-Cookie: captured into the SHARED jar and REMOVED from the response
// — the login round-trip through the HTTP path. A 3xx's cookie is captured
// too (the client stores it before the CheckRedirect decision).
func TestSetCookieCapturedAndRemoved(t *testing.T) {
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/login" {
			w.Header().Add("Set-Cookie", "__Host-hibana_session=s3ssion; Path=/; Secure; HttpOnly")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		if got := r.Header.Get("Cookie"); got == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"authed":true}`))
	})
	p, jar := newTestProxy(t, srv)

	// The login POST through the proxy.
	body := `{"login":"bench@local.test","password":"localnode-fixture-password"}`
	hdr := http.Header{}
	hdr.Set("Content-Type", "application/json")
	rec := do(t, p, http.MethodPost, "/api/auth/login", hdr, strings.NewReader(body), int64(len(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("login status %d", rec.Code)
	}
	if sc := rec.Header().Get("Set-Cookie"); sc != "" {
		t.Fatalf("Set-Cookie reached the web view: %q — the session must never leave Go", sc)
	}
	// The jar holds it: the authed read rides the cookie.
	rec = do(t, p, http.MethodGet, "/api/auth/me", http.Header{}, nil, 0)
	if rec.Code != http.StatusOK {
		t.Fatalf("authed read status %d — the jar did not capture the cookie", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"authed":true`) {
		t.Fatalf("authed read body %q", rec.Body.String())
	}
	cap := snoop.lastReq.Load().(*capturedRequest)
	if !strings.Contains(cap.header.Get("Cookie"), "s3ssion") {
		t.Fatalf("upstream saw cookie %q", cap.header.Get("Cookie"))
	}
	// The jar is the caller's OWN jar (shared with the api.Client in prod).
	if jar == nil || len(jar.Cookies(mustURL(t, srv.URL))) == 0 {
		t.Fatal("the caller's jar is empty — sharing is broken")
	}
}

// 5. Query strings, status passthrough, hop-by-hop response hygiene, and
// the offline default.
func TestMiscPassthroughAndOffline(t *testing.T) {
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/ov-tasks" {
			if r.URL.RawQuery != "q=due&limit=20" {
				http.Error(w, "query lost", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[]`))
			return
		}
		if r.URL.Path == "/admin.html" {
			w.Header().Set("Connection", "close")
			w.WriteHeader(http.StatusTeapot)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	p, _ := newTestProxy(t, srv)

	rec := do(t, p, http.MethodGet, "/api/ov-tasks?q=due&limit=20", http.Header{}, nil, 0)
	if rec.Code != http.StatusOK {
		t.Fatalf("query passthrough: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(t, p, http.MethodGet, "/admin.html", http.Header{}, nil, 0)
	if rec.Code != http.StatusTeapot {
		t.Fatalf("status passthrough: %d", rec.Code)
	}
	if rec.Header().Get("Connection") != "" {
		t.Fatal("hop-by-hop Connection header crossed to the client")
	}

	// Offline default: upstream gone.
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	dp, err := NewProxy(deadURL, mustJar(t), deadURL)
	if err != nil {
		t.Fatal(err)
	}
	rec = do(t, dp, http.MethodGet, "/dashboard.html", http.Header{}, nil, 0)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("offline status %d body %q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "desktop_offline") {
		t.Fatalf("offline body %q", rec.Body.String())
	}
	if snoop.hits.Load() < 1 {
		t.Fatal("snoop lost hits")
	}
}

// 6. The request-size cap: a body streamed past maxForwardedBody is
// refused (413) without a request reaching the upstream.
func TestOversizedBodyRefused(t *testing.T) {
	srv, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	p, _ := newTestProxy(t, srv)

	// An endless body (a hostile page streaming forever) under the
	// chunked path — MaxBytesReader must trip mid-stream; the upstream may
	// see the connection + a truncated prefix, never the whole stream.
	endless := endlessReader{}
	req := httptest.NewRequest(http.MethodPost, "/api/upload", endless)
	req.Header = http.Header{}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.ContentLength = -1 // chunked upstream
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status %d", rec.Code)
	}
	if snoop.hits.Load() > 1 {
		t.Fatalf("too many upstream requests (%d hits)", snoop.hits.Load())
	}

	// A DECLARED oversized length is refused before ANY connection opens.
	req2 := httptest.NewRequest(http.MethodPost, "/api/upload", endless)
	req2.Header = http.Header{}
	req2.ContentLength = maxForwardedBody + 1
	rec2 := httptest.NewRecorder()
	p.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("declared-oversize status %d", rec2.Code)
	}
	if snoop.hits.Load() > 1 {
		t.Fatalf("declared oversize still opened a connection (%d hits)", snoop.hits.Load())
	}
}

type endlessReader struct{}

func (endlessReader) Read(p []byte) (int, error) { return len(p), nil }

// 7. HEAD requests: headers without a body.
func TestHeadNoBody(t *testing.T) {
	srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Length", "1234")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(bytes.Repeat([]byte("a"), 1234))
	})
	p, _ := newTestProxy(t, srv)
	rec := do(t, p, http.MethodHead, "/index.html", http.Header{}, nil, 0)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD: code %d body %d bytes", rec.Code, rec.Body.Len())
	}
	if rec.Header().Get("Content-Length") != "1234" {
		t.Fatalf("HEAD Content-Length %q", rec.Header().Get("Content-Length"))
	}
}

func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func mustJar(t *testing.T) *cookiejar.Jar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return jar
}


// TestStaleKeepAliveRetry (S18 — the stageDeadSession root cause): a server
// outage+recovery leaves the proxy pool's keep-alive connections pointing at
// the DEAD process. The next idempotent GET lands on one, the write goes
// into the kernel buffer, the read answers EOF/RST — and Go's transport will
// not replay a request whose bytes were already sent. The gateway's belt —
// purge the idle pool, then retry once — must answer the REVIVED server,
// never the offline page, EVEN when the outage stranded several connections
// (the offline stage's seventeen page loads pool many: a plain retry-once
// burns only the one it lands on). The regression shape: two warm-up GETs
// strand two keep-alives, the upstream dies, a NEW upstream binds the SAME
// port, the next GET answers the revived server.
func TestStaleKeepAliveRetry(t *testing.T) {
	// A fixed port the two upstream generations share.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	serve := func(body string) *httptest.Server {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			t.Fatalf("bind: %v", err)
		}
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(body))
		}))
		srv.Listener = l
		srv.Start()
		return srv
	}

	up1 := serve("<html>first</html>")
	base := up1.URL

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProxy(base, jar, base)
	if err != nil {
		t.Fatal(err)
	}

	// Strand TWO keep-alives in THE proxy under test's own pool.
	for i := 0; i < 2; i++ {
		reqW := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/warm-%d", i), nil)
		recW := httptest.NewRecorder()
		p.ServeHTTP(recW, reqW)
		if recW.Code != http.StatusOK {
			t.Fatalf("warm-up %d: %d %s", i, recW.Code, recW.Body.String())
		}
	}
	time.Sleep(250 * time.Millisecond) // let both settle into the pool

	up1.Close() // the listener + its conns die; the proxy's pool keeps the stale pair
	time.Sleep(150 * time.Millisecond)

	up2 := serve("<html>revived</html>")
	t.Cleanup(up2.Close)

	// The next GET: the first Do lands on a stale connection (a transport
	// error), the belt purges the pool's remaining stale connections, the
	// retry rides a fresh one to the REVIVED server.
	req := httptest.NewRequest(http.MethodGet, "/app", nil)
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("the stale keep-alive must not answer the offline page — want 200 from the revived upstream, got %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "revived") {
		t.Fatalf("the body must come from the revived upstream: %s", rec.Body.String())
	}

	// A genuinely dead upstream still answers the offline verdict (the belt
	// adds one purged attempt, never a fake success).
	up2.Close()
	time.Sleep(150 * time.Millisecond)
	req2 := httptest.NewRequest(http.MethodGet, "/app", nil)
	rec2 := httptest.NewRecorder()
	p.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("a dead upstream must still answer the offline contract, got %d", rec2.Code)
	}
}
