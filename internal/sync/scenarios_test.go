package sync

import (
        "bytes"
        "context"
        "database/sql"
        "encoding/json"
        "fmt"
        "io"
        "net"
        "net/http"
        "net/http/httptest"
        "os"
        "os/exec"
        "path/filepath"
        "strconv"
        "strings"
        "sync"
        "testing"
        "time"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/store"
)

// THE §14.3 SYNC-SCENARIO HARNESS (S13) — headless Go against the LOCAL REAL
// SERVER: scripts/localnode boots hibana-source (plain Node, temp SQLite,
// seeded fixture user + the four-area fixtures) and this battery drives the
// REAL engine against it, asserting the SERVER STATE read back through the
// real API. Opt-in (boots a Node server + migrations; ~1 min):
// HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC=<hibana-source checkout> — the
// desktop.yml sync-scenarios lane sets both (everything else stays fast).
//
// This session's slice (spec §15A S13, exit checks): scenarios 4, 10, 11 on
// Kanban entities. The remaining scenarios land with their owning sessions
// (S14: 1/3/5/6/7/13; S18: 2; S25: 9; S29: 12).
//
//      scenario 4  duplicate-safety: the proxy KILLS the connection after the
//                  server committed the create but before the reply (a real
//                  hijack — the client sees EOF, the outcome is unknown); the
//                  replay (same client id) lands 200 SAME BODY and the server
//                  holds EXACTLY ONE row — the S05 idempotent-create contract.
//      scenario 10 401 mid-drain: the session rows are deleted server-side
//                  (direct SQLite, the probe-online ritual); the drain's 401 →
//                  relogin → retry-once path re-logs-in and the WHOLE queue
//                  lands in order — nothing dropped.
//      scenario 11 429/5xx + dead-letter after 5: a real-shaped 429 holds the
//                  round for the next window; five 5xx failures dead-letter the
//                  op (a standing 'dead' row — the sheet's Retry); RetryOutbox
//                  revives it and it lands.
//
//      The 429 and the 5xx are INJECTED by the harness's fault proxy in the
//      server's exact body shapes: the server has NO mutations rate bucket by
//      proposal (the drain's politeness pacing is the client's side of that
//      bargain) and a healthy localnode cannot be made to 500 on demand. The
//      proxy is also what scenario 4 needs (the kill-after-commit). The
//      server's OWN limiter/error semantics are pinned by hibana-source's
//      battery; this harness proves the CLIENT's rules through the real HTTP
//      stack.

// ---------------------------------------------------------------- the upstream

// s13State mirrors scripts/localnode's --state-file JSON.
type s13State struct {
        Base     string `json:"base"`
        Port     int    `json:"port"`
        DbPath   string `json:"dbPath"`
        User     string `json:"user"`
        Password string `json:"password"`
        Ids      struct {
                KanbanProjectID string `json:"kanbanProjectId"`
        } `json:"ids"`
}

// s13Upstream owns the localnode `up` child (the s10 pattern: boot, poll the
// state file, teardown kills the CLI which kills the tsx server child).
type s13Upstream struct {
        t         *testing.T
        src       string
        repoRoot  string
        dir       string
        stateFile string
        port      int

        mu      sync.Mutex
        cmd     *exec.Cmd
        running bool
}

func (u *s13Upstream) boot() error {
        u.mu.Lock()
        defer u.mu.Unlock()
        if u.running {
                return fmt.Errorf("localnode already running")
        }
        cmd := exec.Command(s13Node(), "scripts/localnode/localnode.mjs", "up",
                "--src", u.src,
                "--port", strconv.Itoa(u.port),
                "--dir", u.dir,
                "--keep",
                "--state-file", u.stateFile,
        )
        cmd.Dir = u.repoRoot
        cmd.Stdout = io.Discard
        cmd.Stderr = io.Discard
        if err := cmd.Start(); err != nil {
                return err
        }
        u.cmd = cmd
        u.running = true
        go func() {
                _ = cmd.Wait()
                u.mu.Lock()
                u.running = false
                u.mu.Unlock()
        }()
        return nil
}

func (u *s13Upstream) waitReady(timeout time.Duration) (*s13State, error) {
        deadline := time.Now().Add(timeout)
        for time.Now().Before(deadline) {
                if b, err := os.ReadFile(u.stateFile); err == nil {
                        var st s13State
                        if err := json.Unmarshal(b, &st); err == nil && st.Base != "" {
                                return &st, nil
                        }
                }
                if !u.isRunning() {
                        return nil, fmt.Errorf("localnode exited during boot")
                }
                time.Sleep(250 * time.Millisecond)
        }
        return nil, fmt.Errorf("localnode state file never became ready within %s", timeout)
}

func (u *s13Upstream) isRunning() bool {
        u.mu.Lock()
        defer u.mu.Unlock()
        return u.running
}

func (u *s13Upstream) kill() {
        u.mu.Lock()
        cmd := u.cmd
        u.running = false
        u.mu.Unlock()
        if cmd == nil {
                return
        }
        _ = cmd.Process.Signal(os.Interrupt)
        deadline := time.Now().Add(15 * time.Second)
        for time.Now().Before(deadline) {
                c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(u.port)), 200*time.Millisecond)
                if err != nil {
                        return
                }
                _ = c.Close()
                time.Sleep(200 * time.Millisecond)
        }
        _ = cmd.Process.Kill()
}

func s13Node() string {
        if n := os.Getenv("HIBANA_S13_NODE"); n != "" {
                return n
        }
        return "node"
}

// s13RepoRoot walks up from the test's working dir to the repo root (go.mod).
func s13RepoRoot(t *testing.T) string {
        t.Helper()
        dir, err := os.Getwd()
        if err != nil {
                t.Fatalf("getwd: %v", err)
        }
        for {
                if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
                        return dir
                }
                parent := filepath.Dir(dir)
                if parent == dir {
                        t.Fatalf("no go.mod found above %s", dir)
                }
                dir = parent
        }
}

// ---------------------------------------------------------------- the fault proxy

// s13Fault is the harness's fault injector in front of the real server. It
// forwards EVERYTHING faithfully (headers, Set-Cookie, bodies) and scripts
// per "METHOD PATH" faults, each with a remaining count:
//
//      killAfterCommit: forward, read the server's FULL response (the write
//                       committed), then hijack + close the client connection —
//                       the client sees a transport error with an unknown
//                       outcome. THE scenario-4 shape.
//      injectStatus:    answer the status with the server's error body shape
//                       (429 {"error":"rate_limited"} / 5xx {"error":"code<N>"})
//                       without forwarding.
type s13Fault struct {
        upstream string

        mu              sync.Mutex
        killAfterCommit map[string]int
        injectStatus    map[string]int
        forwarded       map[string]int
}

func newS13Fault(upstream string) *s13Fault {
        return &s13Fault{
                upstream:        upstream,
                killAfterCommit: map[string]int{},
                injectStatus:    map[string]int{},
                forwarded:       map[string]int{},
        }
}

func (f *s13Fault) scriptKillAfterCommit(method, path string, n int) {
        f.mu.Lock()
        defer f.mu.Unlock()
        f.killAfterCommit[method+" "+path] = n
}

func (f *s13Fault) scriptInject(method, path string, status, n int) {
        f.mu.Lock()
        defer f.mu.Unlock()
        f.injectStatus[method+" "+path] = status<<8 | n // pack status + count
}

// release clears every script (the pass-through mode).
func (f *s13Fault) release() {
        f.mu.Lock()
        defer f.mu.Unlock()
        f.killAfterCommit = map[string]int{}
        f.injectStatus = map[string]int{}
}

func (f *s13Fault) forwardedCount(method, path string) int {
        f.mu.Lock()
        defer f.mu.Unlock()
        return f.forwarded[method+" "+path]
}

func (f *s13Fault) handler() http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                key := r.Method + " " + r.URL.Path
                f.mu.Lock()
                inj, injOK := f.injectStatus[key]
                if injOK {
                        if inj&0xff <= 1 {
                                delete(f.injectStatus, key)
                        } else {
                                f.injectStatus[key] = inj - 1
                        }
                }
                kill, killOK := f.killAfterCommit[key]
                if killOK {
                        if kill <= 1 {
                                delete(f.killAfterCommit, key)
                        } else {
                                f.killAfterCommit[key] = kill - 1
                        }
                }
                f.mu.Unlock()

                if injOK {
                        status := inj >> 8
                        body := fmt.Sprintf(`{"error":"code%d"}`, status)
                        if status == http.StatusTooManyRequests {
                                body = `{"error":"rate_limited"}`
                        }
                        w.WriteHeader(status)
                        _, _ = w.Write([]byte(body))
                        return
                }

                // Faithful forward. The one rewrite: the trusted Origin. The
                // engine client presents ITS base (this proxy) as the T6
                // origin, exactly as the production client presents
                // https://hibana.ir (the server's own self); the proxy
                // normalizes the header to the upstream's origin so the gate
                // sees the same trusted shape production sends. The body is
                // BUFFERED (Go then sets Content-Length itself) and the
                // hop-by-hop + length headers are dropped from the clone —
                // a stale Content-Length over a re-encoded body is exactly
                // the 400 the first run taught.
                reqBody, err := io.ReadAll(r.Body)
                if err != nil {
                        http.Error(w, "proxy: read body: "+err.Error(), http.StatusBadGateway)
                        return
                }
                var rdr io.Reader
                if len(reqBody) > 0 {
                        rdr = bytes.NewReader(reqBody)
                }
                req, err := http.NewRequest(r.Method, f.upstream+r.URL.RequestURI(), rdr)
                if err != nil {
                        http.Error(w, "proxy: "+err.Error(), http.StatusBadGateway)
                        return
                }
                req.Header = r.Header.Clone()
                for _, h := range []string{"Content-Length", "Host", "Connection", "Transfer-Encoding", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Upgrade"} {
                        req.Header.Del(h)
                }
                if o := req.Header.Get("Origin"); o != "" {
                        req.Header.Set("Origin", f.upstream)
                }
                if rf := req.Header.Get("Referer"); rf != "" {
                        req.Header.Set("Referer", f.upstream+"/")
                }
                resp, err := http.DefaultTransport.RoundTrip(req)
                if err != nil {
                        http.Error(w, "proxy: "+err.Error(), http.StatusBadGateway)
                        return
                }
                defer resp.Body.Close()
                body, err := io.ReadAll(resp.Body)
                if err != nil {
                        http.Error(w, "proxy: read: "+err.Error(), http.StatusBadGateway)
                        return
                }
                f.mu.Lock()
                f.forwarded[key]++
                shouldKill := killOK
                f.mu.Unlock()

                if shouldKill {
                        // The server committed (its response is fully read). Kill the
                        // CLIENT connection without answering: the caller's write has an
                        // UNKNOWN outcome from its side — exactly the moment scenario 4
                        // must survive.
                        if hj, ok := w.(http.Hijacker); ok {
                                conn, _, herr := hj.Hijack()
                                if herr == nil {
                                        _ = conn.Close()
                                        return
                                }
                        }
                        // No hijack (unusual): fall back to a hard close via panic-free
                        // abort — closing without writing headers.
                        return
                }

                for k, vv := range resp.Header {
                        for _, v := range vv {
                                w.Header().Add(k, v)
                        }
                }
                w.WriteHeader(resp.StatusCode)
                _, _ = w.Write(body)
        })
}

// ---------------------------------------------------------------- the battery

func TestS13SyncScenarios(t *testing.T) {
        if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
                t.Skip("the S13 sync scenarios: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
        }
        src := os.Getenv("HIBANA_S13_SRC")
        if src == "" {
                t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
        }
        ctx := context.Background()

        // --- boot the real server ---------------------------------------------
        up := &s13Upstream{
                t:         t,
                src:       src,
                repoRoot:  s13RepoRoot(t),
                dir:       filepath.Join(t.TempDir(), "localnode"),
                stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
                port:      0, // localnode picks a free port when 0
        }
        // A free port of our own for the proxy-fronted base the engine uses.
        ln, err := net.Listen("tcp", "127.0.0.1:0")
        if err != nil {
                t.Fatalf("proxy port: %v", err)
        }
        proxyPort := ln.Addr().(*net.TCPAddr).Port
        _ = ln.Close()

        if err := up.boot(); err != nil {
                t.Fatalf("boot localnode: %v", err)
        }
        t.Cleanup(up.kill)
        st, err := up.waitReady(4 * time.Minute)
        if err != nil {
                t.Fatalf("localnode ready: %v", err)
        }
        t.Logf("localnode up: %s (db %s, fixture project %s)", st.Base, st.DbPath, st.Ids.KanbanProjectID)

        // --- the fault proxy in front of the real server ----------------------
        fault := newS13Fault(st.Base)
        proxy := httptest.NewUnstartedServer(fault.handler())
        proxy.Listener = mustListen(t, proxyPort)
        proxy.Start()
        t.Cleanup(proxy.Close)

        newEngine := func() (*Engine, *store.Store) {
                c, err := api.New(proxy.URL)
                if err != nil {
                        t.Fatalf("api.New: %v", err)
                }
                if err := c.Login(ctx, st.User, st.Password); err != nil {
                        t.Fatalf("fixture login: %v", err)
                }
                mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
                if err != nil {
                        t.Fatalf("store.Open: %v", err)
                }
                t.Cleanup(func() { mirror.Close() })
                e := New(c, mirror)
                e.SetRelogin(func(ctx context.Context) error {
                        return c.Login(ctx, st.User, st.Password)
                })
                return e, mirror
        }

        // boardTasks reads the server state through the real API (the §14.3
        // assertion rule: server state read back, never the local mirror).
        // RequestFresh: a verification read never rides the ETag store — an
        // unchanged board would 304 and hide the rows being counted.
        boardTasks := func(e *Engine) map[string]string {
                t.Helper()
                resp, err := e.client.RequestFresh(ctx, "GET", api.BoardPath(st.Ids.KanbanProjectID), nil)
                if err != nil {
                        t.Fatalf("board read: %v", err)
                }
                var board struct {
                        Tasks []struct {
                                ID    string `json:"id"`
                                Title string `json:"title"`
                        } `json:"tasks"`
                }
                if err := json.Unmarshal(resp.Body, &board); err != nil {
                        t.Fatalf("board decode: %v", err)
                }
                byID := map[string]string{}
                for _, task := range board.Tasks {
                        byID[task.ID] = task.Title
                }
                return byID
        }
        countTitle := func(tasks map[string]string, title string) int {
                n := 0
                for _, tl := range tasks {
                        if tl == title {
                                n++
                        }
                }
                return n
        }

        // =========================================================================
        // SCENARIO 4 — duplicate-safety: kill after commit, replay → one row.
        // =========================================================================
        t.Run("scenario4_duplicate_safety", func(t *testing.T) {
                fault.release()
                e, mirror := newEngine()
                const clientID = "11111111-4111-4111-a111-111111111114"
                const title = "S13 scenario 4 duplicate-safety task"
                createPath := "/api/projects/" + st.Ids.KanbanProjectID + "/devtasks"
                fault.scriptKillAfterCommit("POST", createPath, 1)

                if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
                        Op: "POST", Entity: "devtask.create", EntityID: clientID, ClientID: clientID,
                        Payload: mustJSON(t, map[string]any{"id": clientID, "project_id": st.Ids.KanbanProjectID, "title": title}),
                }); err != nil {
                        t.Fatalf("enqueue: %v", err)
                }

                // Round 1: the proxy kills the connection AFTER the server committed.
                res, err := e.Drain(ctx)
                if err != nil {
                        t.Fatalf("drain: %v", err)
                }
                if res.Held != 1 || !res.Stopped || res.Done != 0 {
                        t.Fatalf("the killed create must hold (unknown outcome), got %+v", res)
                }
                rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending)
                if len(rows) != 1 || rows[0].Attempts != 1 {
                        t.Fatalf("the held row keeps its scars: %+v", rows)
                }
                // The server DID commit (the proxy forwarded before killing).
                if n := fault.forwardedCount("POST", createPath); n != 1 {
                        t.Fatalf("the create must have REACHED the server exactly once before the kill, forwarded=%d", n)
                }

                // Round 2 (replay — safe NOW, idempotent creates): the same client
                // id replays; the server answers 200 SAME BODY for the existing row.
                res, err = e.Drain(ctx)
                if err != nil {
                        t.Fatalf("replay drain: %v", err)
                }
                if res.Done != 1 {
                        t.Fatalf("the replay must land, got %+v", res)
                }
                if n := fault.forwardedCount("POST", createPath); n != 2 {
                        t.Fatalf("the replay must be a REAL second request, forwarded=%d", n)
                }

                // The §14.3 assertion: exactly one row, read back through the API.
                tasks := boardTasks(e)
                if _, ok := tasks[clientID]; !ok {
                        t.Fatalf("the created task must exist server-side: %v", tasks)
                }
                if n := countTitle(tasks, title); n != 1 {
                        t.Fatalf("duplicate-safety violated: %d rows titled %q (want exactly 1)", n, title)
                }
                if n, _ := mirror.OutboxLen(ctx); n != 0 {
                        t.Fatalf("the queue must be empty after the replay, has %d", n)
                }
        })

        // =========================================================================
        // SCENARIO 10 — 401 mid-drain → re-login → resume, nothing dropped.
        // =========================================================================
        t.Run("scenario10_401_mid_drain_relogin_resume", func(t *testing.T) {
                fault.release()
                e, mirror := newEngine()
                idA := "22222222-4111-4111-a111-111111111110"
                idB := "22222222-4111-4111-a111-111111111111"
                titleA := "S13 scenario 10 task A"
                titleB := "S13 scenario 10 task B"
                for _, op := range []store.OutboxOp{
                        {Op: "POST", Entity: "devtask.create", EntityID: idA, ClientID: idA,
                                Payload: mustJSON(t, map[string]any{"id": idA, "project_id": st.Ids.KanbanProjectID, "title": titleA})},
                        {Op: "POST", Entity: "devtask.create", EntityID: idB, ClientID: idB,
                                Payload: mustJSON(t, map[string]any{"id": idB, "project_id": st.Ids.KanbanProjectID, "title": titleB})},
                } {
                        if err := mirror.EnqueueCoalesced(ctx, op); err != nil {
                                t.Fatalf("enqueue: %v", err)
                        }
                }

                // Kill EVERY server session (the probe-online ritual: direct SQLite
                // on the localnode DB, then a beat for in-flight keep-alives).
                db, err := sql.Open("sqlite", st.DbPath+"?_pragma=busy_timeout(5000)")
                if err != nil {
                        t.Fatalf("open localnode db: %v", err)
                }
                if _, err := db.Exec("DELETE FROM sessions"); err != nil {
                        t.Fatalf("delete sessions: %v", err)
                }
                _ = db.Close()
                time.Sleep(300 * time.Millisecond)

                // The drain hits the 401 on op A, re-logs-in (the harness's relogin
                // hook — the shell wires the same seam), retries ONCE, and the WHOLE
                // queue lands in FIFO order.
                res, err := e.Drain(ctx)
                if err != nil {
                        t.Fatalf("drain: %v", err)
                }
                if res.Done != 2 || res.Held != 0 || res.Dropped != 0 {
                        t.Fatalf("relogin must resume the drain with nothing dropped, got %+v", res)
                }
                if n, _ := mirror.OutboxLen(ctx); n != 0 {
                        t.Fatalf("the queue must be empty, has %d", n)
                }

                tasks := boardTasks(e)
                if _, ok := tasks[idA]; !ok {
                        t.Fatalf("task A must exist server-side after the resume")
                }
                if _, ok := tasks[idB]; !ok {
                        t.Fatalf("task B must exist server-side after the resume")
                }
                if n := countTitle(tasks, titleA); n != 1 || countTitle(tasks, titleB) != 1 {
                        t.Fatalf("exactly one of each: A=%d B=%d", countTitle(tasks, titleA), countTitle(tasks, titleB))
                }
        })

        // =========================================================================
        // SCENARIO 11 — 429 handling + 5xx dead-letter after 5 + Retry.
        // =========================================================================
        t.Run("scenario11_429_5xx_deadletter", func(t *testing.T) {
                // --- the 429 arm: hold for the next window, then land -------------
                fault.release()
                e, mirror := newEngine()
                idR := "33333333-4111-4111-a111-111111111111"
                titleR := "S13 scenario 11 rate-limited task"
                createPath := "/api/projects/" + st.Ids.KanbanProjectID + "/devtasks"
                fault.scriptInject("POST", createPath, http.StatusTooManyRequests, 1)

                if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
                        Op: "POST", Entity: "devtask.create", EntityID: idR, ClientID: idR,
                        Payload: mustJSON(t, map[string]any{"id": idR, "project_id": st.Ids.KanbanProjectID, "title": titleR}),
                }); err != nil {
                        t.Fatalf("enqueue: %v", err)
                }
                res, err := e.Drain(ctx)
                if err != nil {
                        t.Fatalf("drain: %v", err)
                }
                if !res.RateHit || res.Held != 1 || res.Done != 0 {
                        t.Fatalf("the 429 must hold the round for the next window, got %+v", res)
                }
                rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending)
                if len(rows) != 1 || rows[0].LastError == nil || !strings.Contains(*rows[0].LastError, "rate-limited") {
                        t.Fatalf("the held row carries the rate-limit scar: %+v", rows)
                }
                // The loop's pacing verdict: the next window, not the ladder.
                if d := e.NextDrainDelay(ctx, res); d < 60*time.Second || d > 61*time.Second {
                        t.Fatalf("a 429 waits out the window: %v", d)
                }
                // The next round (the window having passed, the fault released).
                fault.release()
                res, err = e.Drain(ctx)
                if err != nil {
                        t.Fatalf("post-window drain: %v", err)
                }
                if res.Done != 1 {
                        t.Fatalf("the rate-held op must land on the next round, got %+v", res)
                }
                tasks := boardTasks(e)
                if _, ok := tasks[idR]; !ok || countTitle(tasks, titleR) != 1 {
                        t.Fatalf("exactly one rate-limited task server-side: %v", tasks)
                }

                // --- the 5xx arm: five failures dead-letter; Retry revives --------
                idD := "44444444-4111-4111-a111-111111111111"
                titleD := "S13 scenario 11 dead-letter task"
                fault.scriptInject("POST", createPath, http.StatusInternalServerError, store.OutboxMaxAttempts)
                if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
                        Op: "POST", Entity: "devtask.create", EntityID: idD, ClientID: idD,
                        Payload: mustJSON(t, map[string]any{"id": idD, "project_id": st.Ids.KanbanProjectID, "title": titleD}),
                }); err != nil {
                        t.Fatalf("enqueue: %v", err)
                }
                for i := 1; i <= store.OutboxMaxAttempts; i++ {
                        res, err = e.Drain(ctx)
                        if err != nil {
                                t.Fatalf("drain %d: %v", i, err)
                        }
                        if i < store.OutboxMaxAttempts && (res.Held != 1 || res.Dead != 0) {
                                t.Fatalf("round %d should hold (attempts %d), got %+v", i, i, res)
                        }
                        if i == store.OutboxMaxAttempts && res.Dead != 1 {
                                t.Fatalf("round %d must dead-letter, got %+v", i, res)
                        }
                }
                dead, _ := mirror.ListOutbox(ctx, store.OutboxStateDead)
                if len(dead) != 1 || dead[0].EntityID != idD {
                        t.Fatalf("the dead row stands for the sheet's Retry: %+v", dead)
                }
                if tasks := boardTasks(e); countTitle(tasks, titleD) != 0 {
                        t.Fatalf("the dead-lettered create must NOT have landed server-side")
                }
                // A dead-only queue never wedges: the round is a clean no-op.
                if res, err = e.Drain(ctx); err != nil || res.Done != 0 {
                        t.Fatalf("dead-only queue must no-op: %v %+v", err, res)
                }
                // The sheet's Retry: revive, the server healthy, the op lands.
                if err := mirror.RetryOutbox(ctx, dead[0].Seq); err != nil {
                        t.Fatalf("RetryOutbox: %v", err)
                }
                fault.release()
                res, err = e.Drain(ctx)
                if err != nil {
                        t.Fatalf("post-retry drain: %v", err)
                }
                if res.Done != 1 {
                        t.Fatalf("the revived op must land, got %+v", res)
                }
                tasks = boardTasks(e)
                if _, ok := tasks[idD]; !ok || countTitle(tasks, titleD) != 1 {
                        t.Fatalf("exactly one revived task server-side: %v", tasks)
                }
        })
}

func mustListen(t *testing.T, port int) net.Listener {
        t.Helper()
        for attempt := 0; attempt < 20; attempt++ {
                ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
                if err == nil {
                        return ln
                }
                time.Sleep(100 * time.Millisecond)
        }
        t.Fatalf("listen 127.0.0.1:%d: no luck", port)
        return nil
}

func mustJSON(t *testing.T, v any) string {
        t.Helper()
        b, err := json.Marshal(v)
        if err != nil {
                t.Fatalf("marshal: %v", err)
        }
        return string(b)
}
