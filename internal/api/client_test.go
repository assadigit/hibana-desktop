package api

import (
        "context"
        "encoding/json"
        "fmt"
        "net/http"
        "net/http/httptest"
        "sync"
        "sync/atomic"
        "testing"
        "time"
)

// fakeWorker is a minimal stand-in for the Hono app implementing the EXACT
// contract bits the client depends on (API-AND-SYNC-CONTRACT.md):
//
//   - T6 CSRF/origin gate: writes without Origin are 403'd (app.ts:172-194)
//   - cookie session: login mints __Host-hibana_session; /api/auth/me
//     401s without it
//   - weak ETag on the hot GET (http.ts:103-127): If-None-Match exact match →
//     304 carrying the same validator
//   - the uniform error body {error:'<code>'}
type fakeWorker struct {
        mu sync.Mutex

        session   string // the minted cookie value ("" = no logins yet)
        sessions  map[string]bool
        logins    int
        failNext  int32 // GETs to fail once (transport-ish 503) for the retry test
        boardHits *int32
        etag      string
        body      string
}

func newFakeWorker() *fakeWorker {
        hits := new(int32)
        return &fakeWorker{sessions: map[string]bool{}, boardHits: hits, etag: `W/"abc123"`, body: `{"ok":true}`}
}

func (f *fakeWorker) handler() http.Handler {
        mux := http.NewServeMux()
        mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
                f.mu.Lock()
                f.logins++
                f.mu.Unlock()
                var body struct {
                        Login    string `json:"login"`
                        Password string `json:"password"`
                }
                _ = json.NewDecoder(r.Body).Decode(&body)
                if body.Login == "" || body.Password == "" {
                        w.WriteHeader(http.StatusBadRequest)
                        _, _ = w.Write([]byte(`{"error":"invalid_input"}`))
                        return
                }
                f.mu.Lock()
                f.session = fmt.Sprintf("tok-%d", f.logins)
                f.sessions[f.session] = true
                s := f.session
                f.mu.Unlock()
                w.Header().Set("Set-Cookie", SessionCookie+"="+s+"; Path=/; Secure; HttpOnly; SameSite=Lax")
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"ok":true,"user":{"id":"u1"}}`))
        })
        mux.HandleFunc("/api/auth/me", func(w http.ResponseWriter, r *http.Request) {
                ck, err := r.Cookie(SessionCookie)
                if err != nil || ck.Value == "" {
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
                        return
                }
                f.mu.Lock()
                ok := f.sessions[ck.Value]
                f.mu.Unlock()
                if !ok {
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
                        return
                }
                _, _ = w.Write([]byte(`{"user":{"id":"u1","username":"t"}}`))
        })
        mux.HandleFunc("/api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
                // The web app's own contract (routes/auth.ts:165): a live cookie dies
                // server-side, the response clears it. No/invalid cookie → 401.
                ck, err := r.Cookie(SessionCookie)
                f.mu.Lock()
                valid := err == nil && f.sessions[ck.Value]
                if valid {
                        delete(f.sessions, ck.Value)
                }
                f.mu.Unlock()
                if !valid {
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
                        return
                }
                w.Header().Set("Set-Cookie", SessionCookie+"=; Path=/; Max-Age=0")
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"ok":true}`))
        })
        mux.HandleFunc("/api/projects/p1/devboard", func(w http.ResponseWriter, r *http.Request) {
                atomic.AddInt32(f.boardHits, 1)
                if atomic.LoadInt32(&f.failNext) > 0 {
                        atomic.AddInt32(&f.failNext, -1)
                        // A transport-ish failure the retry leg must survive: hang the
                        // request past the client's 3s deadline.
                        time.Sleep(2 * getDeadline)
                        w.WriteHeader(http.StatusGatewayTimeout)
                        return
                }
                ck, err := r.Cookie(SessionCookie)
                if err != nil || ck.Value == "" {
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
                        return
                }
                f.mu.Lock()
                etag, body := f.etag, f.body
                f.mu.Unlock()
                if inm := r.Header.Get("If-None-Match"); inm != "" && inm == etag {
                        w.Header().Set("ETag", etag)
                        w.WriteHeader(http.StatusNotModified)
                        return
                }
                w.Header().Set("ETag", etag)
                w.Header().Set("Cache-Control", "private, no-cache")
                _, _ = w.Write([]byte(body))
        })
        mux.HandleFunc("/api/devtasks/t1", func(w http.ResponseWriter, r *http.Request) {
                // The T6 gate: any write without an Origin/Referer is 403'd.
                if r.Header.Get("Origin") == "" && r.Header.Get("Referer") == "" {
                        w.WriteHeader(http.StatusForbidden)
                        _, _ = w.Write([]byte(`{"error":"forbidden"}`))
                        return
                }
                if _, err := r.Cookie(SessionCookie); err != nil {
                        w.WriteHeader(http.StatusUnauthorized)
                        _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
                        return
                }
                _, _ = w.Write([]byte(`{"ok":true,"tags":[]}`))
        })
        mux.HandleFunc("/boom", func(w http.ResponseWriter, r *http.Request) { // always 500 on GET
                w.WriteHeader(http.StatusInternalServerError)
                _, _ = w.Write([]byte(`{"error":"internal_error"}`))
        })
        return mux
}

func newTestClient(t *testing.T, fw *fakeWorker) *Client {
        t.Helper()
        srv := httptest.NewServer(fw.handler())
        t.Cleanup(srv.Close)
        c, err := New(srv.URL)
        if err != nil {
                t.Fatalf("New: %v", err)
        }
        // The httptest server is plain HTTP; the jar cookie is Secure — Go still
        // stores/sends it since we inject it via SetCookies on the same URL.
        return c
}

func TestLoginRoundTrip(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "user@example.com", "pw"); err != nil {
                t.Fatalf("login: %v", err)
        }
        if c.SessionToken() == "" {
                t.Fatal("no session cookie in jar after login")
        }
        me, err := c.Me(ctx)
        if err != nil || me.User.ID != "u1" {
                t.Fatalf("me after login: %v %+v", err, me)
        }
}

func TestLoginInvalidInput(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        err := c.Login(context.Background(), "", "")
        se, ok := err.(*StatusError)
        if !ok || se.Status != 400 || se.Code != "invalid_input" {
                t.Fatalf("want 400 invalid_input StatusError, got %v", err)
        }
}

func TestT6OriginGate(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        // The client stamps Origin on every write → the gate passes.
        if err := c.PatchTask(ctx, "t1", PatchTaskReq{}); err != nil {
                t.Fatalf("patch with Origin should pass the T6 gate: %v", err)
        }
}

func TestUnauthorizedSurfacesStatus(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw) // never logged in
        _, err := c.Board(context.Background(), "p1")
        se, ok := err.(*StatusError)
        if !ok || se.Status != 401 || se.Code != "unauthorized" {
                t.Fatalf("want 401 unauthorized StatusError, got %v", err)
        }
}

func TestETagCheapPoll(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        bp, err := c.Board(ctx, "p1")
        if err != nil || bp == nil {
                t.Fatalf("first board pull: %v", err)
        }
        if c.ETag(BoardPath("p1")) != `W/"abc123"` {
                t.Fatalf("etag not stored after 200: %q", c.ETag(BoardPath("p1")))
        }
        hitsBefore := atomic.LoadInt32(fw.boardHits)
        _, err = c.Board(ctx, "p1")
        if err != ErrNotModified {
                t.Fatalf("second pull should be ErrNotModified, got %v", err)
        }
        if got := atomic.LoadInt32(fw.boardHits); got != hitsBefore+1 {
                t.Fatalf("cheap poll should still hit the wire once (validator check), hits %d→%d", hitsBefore, got)
        }
}

func TestGetRetryOnce(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        atomic.StoreInt32(&fw.failNext, 1)
        // The first attempt hangs past the 3s deadline; the ONE retry (10s leg)
        // lands after the fake's sleep released. To keep the test fast we shrink
        // the deadlines instead of waiting real seconds.
        c.getDeadline = 40 * time.Millisecond
        c.getRetryDeadline = 300 * time.Millisecond
        done := make(chan error, 1)
        go func() {
                _, err := c.Board(ctx, "p1")
                done <- err
        }()
        select {
        case err := <-done:
                if err != nil {
                        t.Fatalf("board pull with one hung attempt should succeed on retry: %v", err)
                }
        case <-time.After(5 * time.Second):
                t.Fatal("retry leg never completed")
        }
}

func TestStatusErrorCarriesCode(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        _, err := c.get(context.Background(), http.MethodGet, "/boom")
        se, ok := err.(*StatusError)
        if !ok || se.Status != 500 || se.Code != "internal_error" {
                t.Fatalf("want 500 internal_error StatusError, got %v", err)
        }
}

func TestPacerCeiling(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        c.now = func() time.Time { return fakeNow } // frozen clock
        ctx := context.Background()
        for i := 0; i < rateCeiling; i++ {
                if err := c.Pace(ctx, authBucket); err != nil {
                        t.Fatalf("pace %d: %v", i, err)
                }
        }
        // The ceiling is hit — with a frozen clock the next Pace must block until
        // context dies (never a silent 31st hit in one window).
        cctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
        defer cancel()
        if err := c.Pace(cctx, authBucket); err == nil {
                t.Fatal("pace beyond the ceiling must block (or fail on ctx), never pass")
        }
}

var fakeNow = time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC)

func TestSetSessionTokenRestores(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        // Mint a session via login, then move it to a "fresh" client (restart).
        if err := c.Login(context.Background(), "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        tok := c.SessionToken()
        c2 := newTestClient(t, fw)
        c2.SetSessionToken(tok)
        me, err := c2.Me(context.Background())
        if err != nil || me.User.ID != "u1" {
                t.Fatalf("restored session should validate: %v", err)
        }
}

// TestLogoutRoundTripAndClearSession — the v0.1.9 logout contract at the
// client level: POST /api/auth/logout kills the SERVER session, and
// ClearSession (the bridge's belt, so an OFFLINE sign-out behaves the same)
// drops the cookie AND the ETag cache TOGETHER — the account-scoped pair.
func TestLogoutRoundTripAndClearSession(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        if err := c.Login(context.Background(), "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        // A board pull's residue: a live validator in the ETag cache.
        c.SetETag("/api/projects/p1/devboard", `W/"abc123"`)
        if c.ETag("/api/projects/p1/devboard") == "" {
                t.Fatal("precondition: the ETag cache must hold the validator")
        }
        if err := c.Logout(context.Background()); err != nil {
                t.Fatalf("logout: %v", err)
        }
        // The server session is dead: the identity read 401s now.
        if _, err := c.Me(context.Background()); err == nil {
                t.Fatal("the server session must be dead after logout")
        }
        // The belt: BOTH account-scoped client states drop together.
        c.ClearSession()
        if tok := c.SessionToken(); tok != "" {
                t.Fatalf("ClearSession must drop the session cookie, got %q", tok)
        }
        if et := c.ETag("/api/projects/p1/devboard"); et != "" {
                t.Fatalf("ClearSession must drop the ETag cache, got %q", et)
        }
        // And a re-login still works on the same client (the jar is reusable).
        if err := c.Login(context.Background(), "u", "p"); err != nil {
                t.Fatalf("re-login after logout: %v", err)
        }
        if c.SessionToken() == "" {
                t.Fatal("re-login must mint a fresh session cookie")
        }
}

// TestLogoutOfflineSurfacesError — the bridge treats the server round-trip
// as best-effort, but the CLIENT must still surface transport trouble so the
// bridge can log it (never fail the sign-out on it).
func TestLogoutOfflineSurfacesError(t *testing.T) {
        c, err := New("http://127.0.0.1:1") // nothing listens
        if err != nil {
                t.Fatalf("New: %v", err)
        }
        if err := c.Logout(context.Background()); err == nil {
                t.Fatal("an unreachable host must surface the error to the caller")
        }
}

// TestLogoutAlreadyDeadIsA401 — a server-side-already-dead session answers
// 401 (not an error the caller cares about, but the CLIENT reports the status
// so the bridge's 401 branch can recognize the wanted end state).
func TestLogoutAlreadyDeadIsA401(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw) // never logged in — no cookie in the jar
        err := c.Logout(context.Background())
        se, ok := err.(*StatusError)
        if !ok {
                t.Fatalf("expected a *StatusError, got %v", err)
        }
        if se.Status != http.StatusUnauthorized {
                t.Fatalf("expected 401, got %d", se.Status)
        }
}

// TestRequestFreshNeverConditional — the S215 dogfood root cause, as a
// client-level contract: after the ENGINE's pulls seed the shared ETag store
// (exactly what the sync loop leaves behind), the ENGINE's next poll stays
// the §8 cheap-poll (304 → ErrNotModified) while the INTERACTIVE fetch on
// the very same path carries NO validator and takes the full 200 home.
func TestRequestFreshNeverConditional(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        // 1) The engine's first pull: 200, validator stored.
        if _, err := c.Board(ctx, "p1"); err != nil {
                t.Fatalf("first board pull: %v", err)
        }
        if c.ETag(BoardPath("p1")) == "" {
                t.Fatal("validator not stored after the engine pull")
        }
        // 2) The engine's re-pull: still the cheap poll (regression guard — the
        //    Request path keeps its conditional contract).
        if _, err := c.Board(ctx, "p1"); err != ErrNotModified {
                t.Fatalf("engine re-pull must stay ErrNotModified, got %v", err)
        }
        // 3) The island's interactive GET of the SAME path (the project switcher):
        //    no If-None-Match rides along, so the fake (304 only on an exact
        //    validator match, like http.ts:103-127) must serve the full 200.
        resp, err := c.RequestFresh(ctx, http.MethodGet, BoardPath("p1"), nil)
        if err != nil {
                t.Fatalf("fresh GET after the engine's poll: %v", err)
        }
        if resp == nil || resp.Status != http.StatusOK || string(resp.Body) != fw.body {
                t.Fatalf("fresh GET must be the full 200 body, got %+v", resp)
        }
        // 4) The fresh 200 refreshed the validator — the engine's NEXT poll is
        //    still cheap (304), never a double-pull.
        if _, err := c.Board(ctx, "p1"); err != ErrNotModified {
                t.Fatalf("engine poll after a fresh GET must stay ErrNotModified, got %v", err)
        }
}

// TestRequestFreshRejectsUnexpected304 — a 304 answering a request that sent
// NO validator is malformed (RFC 9110 §15.4.5: 304 is a conditional answer);
// the interactive path errors loudly instead of returning a body-less "ok".
func TestRequestFreshRejectsUnexpected304(t *testing.T) {
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("ETag", `W/"x"`)
                w.WriteHeader(http.StatusNotModified)
        }))
        t.Cleanup(srv.Close)
        c, err := New(srv.URL)
        if err != nil {
                t.Fatalf("New: %v", err)
        }
        _, err = c.RequestFresh(context.Background(), http.MethodGet, "/api/x", nil)
        if err == nil || err == ErrNotModified {
                t.Fatalf("unexpected 304 must be a loud error, got %v", err)
        }
}

// TestRequestFreshWritesStillStampOrigin — the interactive write path is
// byte-identical to Request: the T6 Origin gate passes on the bridge's writes.
func TestRequestFreshWritesStillStampOrigin(t *testing.T) {
        fw := newFakeWorker()
        c := newTestClient(t, fw)
        ctx := context.Background()
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        if _, err := c.RequestFresh(ctx, http.MethodPatch, "/api/devtasks/t1", []byte(`{"title":"x"}`)); err != nil {
                t.Fatalf("fresh write without Origin would be 403'd at the gate: %v", err)
        }
}

// TestXHibanaClientHeader — MCP v2 Phase 6 (§12.2): every round-trip the
// builder dispatches carries the explicit desktop attribution. Before this
// shipped, the journal's "You (desktop)" rows rode the Go-http-client UA
// fallback on the server (userActorFromSignals, services/mcp/journal.ts:161);
// the explicit header is the primary signal now, the UA the belt for the
// already-deployed builds. The header must ride EVERY method the builder
// serves — the login POST, the engine's conditional GET, the island's fresh
// GET, and the bridge's journaling-shaped POST alike (one builder, do(), is
// the only path out).
func TestXHibanaClientHeader(t *testing.T) {
        mu := sync.Mutex{}
        seen := map[string]string{} // method → the X-Hibana-Client value observed
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                mu.Lock()
                seen[r.Method] = r.Header.Get("X-Hibana-Client")
                mu.Unlock()
                w.Header().Set("Content-Type", "application/json")
                if r.Method == http.MethodPost && r.URL.Path == "/api/auth/login" {
                        w.Header().Set("Set-Cookie", SessionCookie+"=tok-x; Path=/; Secure; HttpOnly; SameSite=Lax")
                }
                _, _ = w.Write([]byte(`{"ok":true}`))
        }))
        t.Cleanup(srv.Close)
        c, err := New(srv.URL)
        if err != nil {
                t.Fatalf("New: %v", err)
        }
        ctx := context.Background()
        // The login write (POST → do()).
        if err := c.Login(ctx, "u", "p"); err != nil {
                t.Fatalf("login: %v", err)
        }
        // The engine's conditional GET.
        if _, err := c.Request(ctx, http.MethodGet, "/api/x", nil); err != nil {
                t.Fatalf("engine GET: %v", err)
        }
        // The island's interactive fresh GET.
        if _, err := c.RequestFresh(ctx, http.MethodGet, "/api/x", nil); err != nil {
                t.Fatalf("fresh GET: %v", err)
        }
        // The bridge's journaling-shaped write (PATCH → do()).
        if _, err := c.RequestFresh(ctx, http.MethodPatch, "/api/x", []byte(`{}`)); err != nil {
                t.Fatalf("fresh write: %v", err)
        }
        for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodPatch} {
                if seen[method] != "desktop" {
                        t.Fatalf("%s must carry X-Hibana-Client: desktop, got %q", method, seen[method])
                }
        }
}
