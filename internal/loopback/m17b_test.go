package loopback

// m17b_test.go — THE M17b CANVAS + WHITEBOARD PAGE PROBE HARNESS (decision
// 138's ladder rung 3's second half): the two boards' offline stories
// through the REAL chain, driven by scripts/probe-canvas.mjs +
// scripts/probe-whiteboard.mjs — the m16_test.go pattern (the localnode at
// SYNC_REF, the production mirror/engine/bridge/registry/router stack, the
// loopback replica with the /wails blobs + the event relay, the control
// route's /kill + /revive arms) plus this round's own two additions: the
// BOARD-SCOPED SEED (one sticky element per board, landed through the real
// sync POST the pages themselves ride) and the /server-board control arm
// (the harness's own logged-in client reads the SERVER's
// GET /api/canvas/full?board=<b> so the probe can assert the reconnect
// CONVERGENCE — the server's truth — without ever reading a store's
// internals).
//
// The probes read the page's own visible surfaces only (watch-out (a)):
// the badge's states ([data-syncbadge] — queue.js paints it inside the
// mounted rail), the fabric boards' public window APIs (hibanaCanvas /
// hibanaNotebook — the pages' own exports), and the bridge bindings
// (OutboxStatus / SyncNow) — never the IndexedDB queue's or the mirror's
// internals.

import (
        "context"
        "encoding/json"
        "io"
        "net"
        "net/http"
        "net/http/httptest"
        "os"
        "os/exec"
        "path/filepath"
        "strconv"
        "strings"
        "testing"
        "time"

        "github.com/google/uuid"

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/auth"
        "hibana/desktop/internal/localapi"
        "hibana/desktop/internal/router"
        "hibana/desktop/internal/store"
        hibanasync "hibana/desktop/internal/sync"
        "hibana/desktop/internal/ui"
)

// m17bSeedElement is one sticky element landed through the REAL sync POST
// (the pages' own write path): the canvas board's type is 'note' (canvas.js
// :1997 — the note tool's shape, the only type the promote arm accepts),
// the notebook board's type is 'sticky' (whiteboard.js:1542). angle rides
// as a NUMBER (the harness's own recorded find — RECON §49.3: a nil angle
// silently skips under AP-34; the pages' own serializer sends
// Math.round(obj.angle || 0)).
func m17bSeedElement(board, content string) map[string]any {
        now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
        return map[string]any{
                "id":         uuid.NewString(),
                "type":       map[string]string{"canvas": "note", "notebook": "sticky"}[board],
                "x":          40, "y": 40,
                "width":      220, "height": 160,
                "color":      "#fef08a",
                "content":    content,
                "board":      board,
                "z_index":    1,
                "deleted":    0,
                "locked":     0,
                "angle":      0,
                "created_at": now,
                "updated_at": now,
        }
}

// m17bProbeWorld is the running harness: the app server (Lane A over the
// island + the bridge), the control server (kill/revive/mirror-state + the
// server-board read), the upstream handle + its state file, and the seeded
// element's id + content.
type m17bProbeWorld struct {
        appSrv    *httptest.Server
        ctlSrv    *httptest.Server
        up        *s10Upstream
        stateFile string
        state     s10LocalnodeState
        seedID    string
        seedTx    string
}

// m17bBootWorld builds the full production stack against the real localnode
// (the m16 shape verbatim) + the board-scoped seed + the control arms.
func m17bBootWorld(t *testing.T, board string) *m17bProbeWorld {
        t.Helper()
        // THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
        // the m11/m14/m16 harnesses boot; the island BYTES ride the committed dist.
        src := m17bSrc(t)
        repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
        if err != nil {
                t.Fatal(err)
        }

        ln, err := net.Listen("tcp", "127.0.0.1:0")
        if err != nil {
                t.Fatal(err)
        }
        upPort := ln.Addr().(*net.TCPAddr).Port
        _ = ln.Close()

        workDir := t.TempDir()
        stateFile := filepath.Join(workDir, "localnode-state.json")

        // --- the real upstream (the s10 upstream: the seeded fixture user) ------
        up := &s10Upstream{t: t, src: src, repoRoot: repoRoot, dir: filepath.Join(workDir, "localnode"), stateFile: stateFile, port: upPort}
        if err := up.boot(true); err != nil {
                t.Fatalf("localnode boot: %v", err)
        }
        t.Cleanup(up.kill)
        if err := up.waitForStateFile(180 * time.Second); err != nil {
                t.Fatalf("localnode first boot: %v", err)
        }
        stateRaw, err := os.ReadFile(stateFile)
        if err != nil {
                t.Fatal(err)
        }
        var lnState s10LocalnodeState
        if err := json.Unmarshal(stateRaw, &lnState); err != nil {
                t.Fatal(err)
        }

        // --- THE PRODUCTION STACK (main.go's wiring, the m11/m14/m16 shape) -----
        ctx0 := context.Background()
        client, err := api.New(lnState.Base)
        if err != nil {
                t.Fatal(err)
        }
        mirror, err := store.Open(filepath.Join(workDir, "mirror.db"))
        if err != nil {
                t.Fatal(err)
        }
        t.Cleanup(func() { mirror.Close() })

        engine := hibanasync.New(client, mirror)
        syncCtx, syncCancel := context.WithCancel(ctx0)
        t.Cleanup(syncCancel)

        // --- THE BOARD-SCOPED SEED (the real API, the fixture's own user): one
        // sticky element landed through the SAME sync POST the pages' own queue
        // flush rides — the probe's boards read it back ONLINE and OFFLINE
        // (the mirror render) and the canvas probe's promote arm needs it.
        if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
                t.Fatalf("seed login: %v", err)
        }
        seedTx := "LN M17b probe " + board + " sticky"
        seed := m17bSeedElement(board, seedTx)
        seedBody, _ := json.Marshal(map[string]any{"elements": []any{seed}})
        resp, serr := client.RequestFresh(ctx0, http.MethodPost, "/api/canvas/sync", seedBody)
        if serr != nil || resp.Status != http.StatusOK {
                t.Fatalf("%s seed sync: %d %v %s", board, resp.Status, serr, resp.Body)
        }
        var applied struct {
                Applied []string `json:"applied"`
                Skipped int      `json:"skipped"`
        }
        if err := json.Unmarshal(resp.Body, &applied); err != nil || len(applied.Applied) != 1 || applied.Skipped != 0 {
                t.Fatalf("%s seed parse: %v applied=%d skipped=%d (a silent skip is a lost world — RECON §49.3's law)", board, err, len(applied.Applied), applied.Skipped)
        }

        // The mirror, populated the production way (the pull + the chrome capture
        // land the warm gate + the me cache the Lane B ownership reads).
        if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
                t.Fatalf("seed PullAll: %v", errs)
        }
        if err := engine.RefreshChrome(syncCtx); err != nil {
                t.Fatalf("seed RefreshChrome: %v", err)
        }

        bridge := ui.New(client, "m17b-probe", "m17b-test-ref")
        bridge.SetSessionStore(&auth.MemStore{})
        bridge.SetAuthed(nil, false)
        hub := &s18Hub{}

        reg := localapi.New(mirror)
        reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
        bridge.SetSyncEngine(engine)
        bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
                out, err := engine.SyncRound(ctx, emit)
                t.Logf("m17b round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
                return out, err
        })
        bridge.SetSyncEmit(func(step, state, detail string) {
                hub.emit("hibana:sync-progress", map[string]string{"step": step, "state": state, "detail": detail})
        })
        bridge.SetLanguageEmit(func(name string, payload map[string]any) { hub.emit(name, payload) })
        bridge.SetOnLogin(func(u *api.MeUser) {
                if u != nil && u.ID != "" {
                        if err := mirror.SetMirrorUserID(ctx0, u.ID); err != nil {
                                t.Logf("mirror identity stamp: %v", err)
                        }
                }
                go func() {
                        if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
                                t.Logf("post-login pull: %v", errs)
                        }
                        if err := engine.RefreshChrome(syncCtx); err != nil {
                                t.Logf("post-login chrome refresh: %v", err)
                        }
                }()
        })
        bridge.SetOnAuthLost(func(reason string) { hub.emit("hibana:auth-required", reason) })
        bridge.SetLangPersist(
                func(lang string) error { return mirror.SetMeta(context.Background(), ui.LangPendingMetaKey, lang) },
                func() error { return mirror.DeleteMeta(context.Background(), ui.LangPendingMetaKey) },
        )
        engine.SetRelogin(func(ctx context.Context) error {
                bridge.NotifyAuthLost("outbox-401")
                return bridge.AwaitRelogin(ctx)
        })

        rt, err := router.New(router.Options{
                Client: client,
                Local:  reg,
                Prefs:  func() (string, string) { return bridge.ThemePref(), bridge.LanguagePref() },
        })
        if err != nil {
                t.Fatal(err)
        }

        islandRoot := filepath.Join(repoRoot, "frontend", "dist")
        islandFS := os.DirFS(islandRoot)
        files := http.FileServer(http.FS(islandFS))
        asset := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                p := strings.TrimPrefix(r.URL.Path, "/")
                if p == "" {
                        files.ServeHTTP(w, r)
                        return
                }
                if _, err := islandFS.Open(p); err == nil {
                        files.ServeHTTP(w, r)
                        return
                }
                rt.ServeHTTP(w, r)
        })
        laneA := router.LaneA(bridge, asset)

        // --- the binding bridge (the s18 dispatcher, the m11/m14/m16 subset) -----
        callBridge := func(w http.ResponseWriter, method string, body []byte) {
                var args []json.RawMessage
                if len(body) > 0 {
                        if err := json.Unmarshal(body, &args); err != nil {
                                http.Error(w, "bad args json: "+err.Error(), http.StatusBadRequest)
                                return
                        }
                }
                argStr := func(i int) string {
                        var s string
                        if i < len(args) {
                                _ = json.Unmarshal(args[i], &s)
                        }
                        return s
                }
                w.Header().Set("Content-Type", "application/json")
                enc := json.NewEncoder(w)
                fail := func(err error) { _ = enc.Encode(map[string]string{"__error": err.Error()}) }
                switch method {
                case "Login":
                        res, lerr := bridge.Login(argStr(0), argStr(1))
                        if lerr != nil {
                                fail(lerr)
                                return
                        }
                        _ = enc.Encode(res)
                case "AuthState":
                        _ = enc.Encode(bridge.AuthState())
                case "AppInfo":
                        _ = enc.Encode(bridge.AppInfo())
                case "SetTheme":
                        res, terr := bridge.SetTheme(argStr(0))
                        if terr != nil {
                                fail(terr)
                                return
                        }
                        _ = enc.Encode(res)
                case "SetLanguage":
                        res, lerr := bridge.SetLanguage(argStr(0))
                        if lerr != nil {
                                fail(lerr)
                                return
                        }
                        _ = enc.Encode(res)
                case "SyncNow":
                        out, serr := bridge.SyncNow()
                        if serr != nil {
                                fail(serr)
                                return
                        }
                        _ = enc.Encode(out)
                case "SyncStatus":
                        st, serr := bridge.SyncStatus()
                        if serr != nil {
                                fail(serr)
                                return
                        }
                        _ = enc.Encode(st)
                case "OutboxStatus":
                        ob, oerr := bridge.OutboxStatus()
                        if oerr != nil {
                                fail(oerr)
                                return
                        }
                        _ = enc.Encode(ob)
                default:
                        http.Error(w, "unknown bridge method "+method, http.StatusNotFound)
                }
        }

        // --- the app server (the asset-server shape: blobs above LaneA) ---------
        srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                switch {
                case r.URL.Path == "/wails/ipc.js":
                        w.Header().Set("Content-Type", "application/javascript")
                        w.Header().Set("Cache-Control", "no-store")
                        _, _ = w.Write([]byte(s18BlobIPC))
                        return
                case r.URL.Path == "/wails/runtime.js":
                        w.Header().Set("Content-Type", "application/javascript")
                        w.Header().Set("Cache-Control", "no-store")
                        _, _ = w.Write([]byte(s18BlobRuntime))
                        return
                case strings.HasPrefix(r.URL.Path, "/__probe/go/") && r.Method == http.MethodPost:
                        body, rerr := io.ReadAll(r.Body)
                        if rerr != nil {
                                http.Error(w, "read: "+rerr.Error(), http.StatusBadRequest)
                                return
                        }
                        callBridge(w, strings.TrimPrefix(r.URL.Path, "/__probe/go/"), body)
                        return
                case r.URL.Path == "/__probe/events":
                        since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
                        if since < 0 {
                                w.Header().Set("Content-Type", "application/json")
                                _ = json.NewEncoder(w).Encode(map[string]any{"next": hub.cursor(), "events": []s18Event{}})
                                return
                        }
                        next, events := hub.since(since)
                        w.Header().Set("Content-Type", "application/json")
                        _ = json.NewEncoder(w).Encode(map[string]any{"next": next, "events": events})
                        return
                }
                laneA.ServeHTTP(w, r)
        }))
        t.Cleanup(srv.Close)

        // --- the control route (test-only: kill + revive + mirror-state + THE
        // SERVER-BOARD READ — the convergence arm's own source of truth, the
        // harness's logged-in client reading the REAL server's full board). -----
        ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
                if r.Method != http.MethodPost && r.URL.Path != "/mirror-state" && r.URL.Path != "/server-board" {
                        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
                        return
                }
                switch r.URL.Path {
                case "/kill":
                        up.kill()
                        w.Write([]byte("killed"))
                case "/mirror-state":
                        user, uok, _ := mirror.MirrorUserID(context.Background())
                        warm := mirror.MirrorWarm(context.Background())
                        _, meOK, _ := mirror.GetChrome(context.Background(), "me")
                        w.Header().Set("Content-Type", "application/json")
                        _ = json.NewEncoder(w).Encode(map[string]any{"user": user, "userSet": uok, "warm": warm, "meCache": meOK})
                case "/server-board":
                        b := r.URL.Query().Get("board")
                        if b != "canvas" && b != "notebook" {
                                http.Error(w, "board must be canvas|notebook", http.StatusBadRequest)
                                return
                        }
                        resp2, cerr := client.RequestFresh(context.Background(), http.MethodGet, "/api/canvas/full?board="+b, nil)
                        if cerr != nil {
                                http.Error(w, cerr.Error(), http.StatusBadGateway)
                                return
                        }
                        w.Header().Set("Content-Type", "application/json")
                        w.WriteHeader(resp2.Status)
                        _, _ = w.Write(resp2.Body)
                case "/revive":
                        if up.isRunning() {
                                http.Error(w, "already running", http.StatusConflict)
                                return
                        }
                        if err := up.boot(false); err != nil {
                                http.Error(w, err.Error(), http.StatusInternalServerError)
                                return
                        }
                        go func() { _ = up.waitHealthy(120 * time.Second) }()
                        w.Write([]byte("reviving"))
                default:
                        http.NotFound(w, r)
                }
        }))
        t.Cleanup(ctl.Close)

        return &m17bProbeWorld{appSrv: srv, ctlSrv: ctl, up: up, stateFile: stateFile, state: lnState, seedID: seed["id"].(string), seedTx: seedTx}
}

// m17bRunProbe launches one probe script against the world with the m16
// timeout + revive laws (the probe must end with the upstream up + the
// harness belt re-asserts it).
func m17bRunProbe(t *testing.T, w *m17bProbeWorld, script, outDir, src string) {
        t.Helper()
        if err := os.MkdirAll(outDir, 0o755); err != nil {
                t.Fatal(err)
        }
        repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
        if err != nil {
                t.Fatal(err)
        }
        probeScript := filepath.Join(repoRoot, "scripts", script)
        if _, err := os.Stat(probeScript); err != nil {
                t.Fatalf("probe script missing: %v", err)
        }
        cmd := exec.Command(s10Node(), probeScript)
        cmd.Dir = repoRoot
        cmd.Env = append(os.Environ(),
                "HIBANA_PROBE_BASE="+w.appSrv.URL,
                "HIBANA_PROBE_SRC="+src,
                "HIBANA_PROBE_STATE_FILE="+w.stateFile,
                "HIBANA_PROBE_CONTROL="+w.ctlSrv.URL,
                "HIBANA_PROBE_OUT="+outDir,
                "HIBANA_M17B_SEED_ID="+w.seedID,
                "HIBANA_M17B_SEED_TEXT="+w.seedTx,
        )
        cmd.Stdout = os.Stdout
        cmd.Stderr = os.Stderr
        t.Logf("m17b probe: node %s (base %s, upstream %s, seed %s)", script, w.appSrv.URL, w.state.Base, w.seedID)

        done := make(chan error, 1)
        if err := cmd.Start(); err != nil {
                t.Fatalf("probe start: %v", err)
        }
        go func() { done <- cmd.Wait() }()

        deadline := time.NewTimer(10 * time.Minute)
        defer deadline.Stop()
        select {
        case err := <-done:
                if err != nil {
                        t.Fatalf("the M17b probe (%s) FAILED — see the probe's check list above (exit: %v); results: %s", script, err, filepath.Join(outDir, "results.json"))
                }
        case <-deadline.C:
                _ = cmd.Process.Kill()
                t.Fatalf("the M17b probe (%s) timed out after 10 minutes", script)
        }
        // The revive law (§37.5 — never leave the localnode dead): the probe's
        // own last arm revives; the harness belt re-asserts it before passing.
        if !w.up.isRunning() {
                t.Fatalf("the probe (%s) ended with the upstream down (a revive step never ran)", script)
        }
        if err := w.up.waitHealthy(60 * time.Second); err != nil {
                t.Fatalf("the upstream is not healthy after the probe (%s): %v", script, err)
        }
}

// m17bSrc resolves the hibana-source checkout (the SYNC_REF clone the CI
// lane makes; the sandbox default is the sibling checkout).
func m17bSrc(t *testing.T) string {
        t.Helper()
        src := os.Getenv("HIBANA_M17B_SRC")
        if src == "" {
                for _, k := range []string{"HIBANA_M16_SRC", "HIBANA_S10_SRC"} {
                        if s := os.Getenv(k); s != "" {
                                src = s
                                break
                        }
                }
        }
        if src == "" {
                root, err := filepath.Abs(filepath.Join("..", ".."))
                if err != nil {
                        t.Fatal(err)
                }
                src = filepath.Join(filepath.Dir(root), "hibana-source")
        }
        if _, err := os.Stat(filepath.Join(src, "src", "server.ts")); err != nil {
                t.Fatalf("no hibana-source checkout at %s (set HIBANA_M17B_SRC): %v", src, err)
        }
        return src
}

// TestM17bCanvasProbe drives the CANVAS board's offline story through
// scripts/probe-canvas.mjs: the doc shape, the login round-trip, the seeded
// sticky's render, the page's own queue write + the reload persistence, the
// promote ONLINE-ONLY through the gateway (decision 154c), the OFFLINE
// reload from the MIRROR v11 + the offline write (the flush 200s at Lane B
// — the badge shows Saved — the edits land in the outbox), the reconnect
// convergence (the drain ships, the server's board equals the local
// truth), the FA/RTL pass, zero page errors.
func TestM17bCanvasProbe(t *testing.T) {
        if os.Getenv("HIBANA_M17B_CANVAS_PROBE") != "1" {
                t.Skip("the M17b canvas probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M17B_CANVAS_PROBE=1)")
        }
        w := m17bBootWorld(t, "canvas")
        outDir := os.Getenv("HIBANA_M17B_CANVAS_OUT")
        if outDir == "" {
                outDir = filepath.Join(os.TempDir(), "probe-canvas")
        }
        m17bRunProbe(t, w, "probe-canvas.mjs", outDir, m17bSrc(t))
        t.Logf("m17b canvas probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}

// TestM17bWhiteboardProbe drives the NOTEBOOK board's story through
// scripts/probe-whiteboard.mjs (the canvas twin minus the promote — the
// notebook has no promote arm by the web's own design).
func TestM17bWhiteboardProbe(t *testing.T) {
        if os.Getenv("HIBANA_M17B_WHITEBOARD_PROBE") != "1" {
                t.Skip("the M17b whiteboard probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M17B_WHITEBOARD_PROBE=1)")
        }
        w := m17bBootWorld(t, "notebook")
        outDir := os.Getenv("HIBANA_M17B_WHITEBOARD_OUT")
        if outDir == "" {
                outDir = filepath.Join(os.TempDir(), "probe-whiteboard")
        }
        m17bRunProbe(t, w, "probe-whiteboard.mjs", outDir, m17bSrc(t))
        t.Logf("m17b whiteboard probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
