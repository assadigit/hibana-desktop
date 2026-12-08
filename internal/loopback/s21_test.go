package loopback

// s21_test.go — THE S21 TO-DO AIRPLANE-MODE E2E (spec §15A row S21's "offline
// end-to-end" — the S18 airplane E2E's To-do extension): the FULL production
// stack on ONE origin (the real localnode at SYNC_REF behind the fault
// proxy, the real mirror/engine/bridge/registry/router + main.go's own sync
// loop at the 20s E2E cadence), driving the bundled To-do page through the
// arms only the fault-proxied harness can prove:
//
//	1. THE OFFLINE WRITES: create + complete through the real page with the
//	   server dead (Lane B; the outbox counts through the real bindings).
//	2. SCENARIO 10 (the 401 mid-drain, on a To-do op): the sessions die
//	   server-side; the loop's own round hits the 401 → the login card
//	   reopens (the auth-required event) → the re-login through the card
//	   resumes the drain — nothing dropped.
//	3. SCENARIO 11 (the 5xx dead-letter + the Retry, on a To-do op): five
//	   scripted 500s dead-letter the queued create; the sheet's dead list
//	   (the real SyncStatus binding) names it; the RetryOutboxOp binding
//	   revives it and it lands.
//	4. THE LOOP'S POST-PULL RECURRENCE RESET (§9.4's "after every pull"
//	   half): the harness stamps the SERVER's recurring fixture due
//	   (done=1 + recur_last=yesterday); the loop's next round pulls the
//	   row and the post-pull reset re-opens it in the mirror — the page
//	   reload shows the task OPEN with its recur badge, and the whole
//	   convergence costs ZERO outbox ops.
//
// The Kanban airplane round (probe-airplane.mjs) owns the offline banner +
// the per-card badge surfaces; the recurrence idempotence round's full
// convergence story is TestS21TodoScenarios' scenario 8 — this E2E proves
// the same wiring through the REAL loop and the REAL page.
//
// OPT-IN: HIBANA_S21_PROBE=1 (the desktop.yml probe lane sets it);
// HIBANA_S21_SRC/HIBANA_S10_SRC/HIBANA_S18_SRC name the hibana-source
// checkout (the lane clones it at SYNC_REF).

import (
	"context"
	"database/sql"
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

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
	"hibana/desktop/internal/ui"
)

func TestS21TodoAirplaneE2E(t *testing.T) {
	if os.Getenv("HIBANA_S21_PROBE") != "1" {
		t.Skip("the S21 To-do airplane E2E: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_S21_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the s18 E2E boots (the engine-driving harnesses' shared law).
	src := os.Getenv("HIBANA_S21_SRC")
	if src == "" {
		for _, k := range []string{"HIBANA_S18_SRC", "HIBANA_S10_SRC"} {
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
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_S21_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-todoair.mjs")
	if _, err := os.Stat(probeScript); err != nil {
		t.Fatalf("probe script missing: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("upstream port: %v", err)
	}
	upPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	workDir := t.TempDir()
	stateFile := filepath.Join(workDir, "localnode-state.json")
	outDir := os.Getenv("HIBANA_S21_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-todoair")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// --- the real upstream ---------------------------------------------------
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

	// --- the fault proxy in front of the real server ---------------------------
	fault := newS18Fault(lnState.Base)
	fProxy := httptest.NewServer(fault.handler())
	t.Cleanup(fProxy.Close)

	// --- THE PRODUCTION STACK (the s18 harness's own pieces) -------------------
	ctx0 := context.Background()
	client, err := api.New(fProxy.URL)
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

	bridge := ui.New(client, "s21-e2e", "s21-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetLocalAPI(reg)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("[s21round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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
			if _, errs := engine.PullAll(syncCtx); len(errs) > 0 {
				t.Logf("post-login pull: %v", errs)
			}
			if err := engine.RefreshChrome(syncCtx); err != nil {
				t.Logf("post-login chrome refresh: %v", err)
			}
		}()
	})
	bridge.SetOnAuthLost(func(reason string) { hub.emit("hibana:auth-required", reason) })
	engine.SetRelogin(func(ctx context.Context) error {
		bridge.NotifyAuthLost("outbox-401")
		return bridge.AwaitRelogin(ctx)
	})

	go s18SyncLoop(syncCtx, engine, hub, func(f string, args ...any) { t.Logf("[s21loop] "+f, args...) })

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
		argInt := func(i int) int64 {
			var n int64
			if i < len(args) {
				_ = json.Unmarshal(args[i], &n)
			}
			return n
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
		case "Logout":
			res, lerr := bridge.Logout()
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
			snap, serr := bridge.OutboxStatus()
			if serr != nil {
				fail(serr)
				return
			}
			_ = enc.Encode(snap)
		case "RetryOutboxOp":
			if err := bridge.RetryOutboxOp(argInt(0)); err != nil {
				fail(err)
				return
			}
			_ = enc.Encode(nil)
		default:
			http.Error(w, "unknown bridge method "+method, http.StatusNotFound)
		}
	}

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
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read: "+err.Error(), http.StatusBadRequest)
				return
			}
			callBridge(w, strings.TrimPrefix(r.URL.Path, "/__probe/go/"), body)
			return
		case r.URL.Path == "/__probe/events":
			sinceQ := r.URL.Query().Get("since")
			since, _ := strconv.ParseInt(sinceQ, 10, 64)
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

	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		readBody := func() map[string]any {
			var m map[string]any
			_ = json.NewDecoder(r.Body).Decode(&m)
			return m
		}
		switch r.URL.Path {
		case "/kill":
			up.kill()
			w.Write([]byte("killed"))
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
		case "/release":
			fault.release()
			w.Write([]byte("released"))
		case "/offline":
			m := readBody()
			n := 1
			if v, ok := m["n"].(float64); ok {
				n = int(v)
			}
			fault.scriptOffline(str(m["method"]), str(m["path"]), n)
			w.Write([]byte("offline armed"))
		case "/inject":
			m := readBody()
			n := 1
			if v, ok := m["n"].(float64); ok {
				n = int(v)
			}
			st := 500
			if v, ok := m["status"].(float64); ok {
				st = int(v)
			}
			fault.scriptInject(str(m["method"]), str(m["path"]), st, n)
			w.Write([]byte("inject armed"))
		case "/kill-sessions":
			db, err := sql.Open("sqlite", lnState.DbPath+"?_pragma=busy_timeout(5000)")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if _, err := db.Exec("DELETE FROM sessions"); err != nil {
				_ = db.Close()
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			_ = db.Close()
			time.Sleep(300 * time.Millisecond)
			w.Write([]byte("sessions killed"))
		case "/stamp-server-recur":
			// test-only (S21): the loop's post-pull reset arm — the harness
			// stamps the SERVER's recurring fixture to DUE (done=1 +
			// recur_last=yesterday; the fixture user's zone is UTC), so the
			// loop's next pull lands the done row and the POST-PULL RESET
			// must re-open it in the mirror.
			yd := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
			db, err := sql.Open("sqlite", lnState.DbPath+"?_pragma=busy_timeout(5000)")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			// A REAL day-pass write moves updated_at too (the complete verb's
			// own restamp does) — without the fresh stamp the delta's
			// updated_at > since filter never serves the row and the pull
			// cannot see the due state (the arm's first run caught exactly
			// that: the pull served the row once, and the bare recur_last
			// stamp stayed invisible forever).
			now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
			res, serr := db.Exec(`UPDATE sadhana_tasks SET done = 1, recur_last = ?, updated_at = ? WHERE title = 'LN recurring to-do' AND deleted_at IS NULL`, yd, now)
			if serr != nil {
				_ = db.Close()
				http.Error(w, serr.Error(), http.StatusInternalServerError)
				return
			}
			n, _ := res.RowsAffected()
			_ = db.Close()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "stamped": n, "recurLast": yd})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ctl.Close)

	cmd := exec.Command(s10Node(), probeScript)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"HIBANA_PROBE_BASE="+srv.URL,
		"HIBANA_PROBE_SRC="+src,
		"HIBANA_PROBE_STATE_FILE="+stateFile,
		"HIBANA_PROBE_CONTROL="+ctl.URL,
		"HIBANA_PROBE_OUT="+outDir,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("s21 todo airplane probe: node %s (base %s, upstream %s, src %s)", probeScript, srv.URL, lnState.Base, src)

	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("probe start: %v", err)
	}
	go func() { done <- cmd.Wait() }()

	deadline := time.NewTimer(12 * time.Minute)
	defer deadline.Stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the S21 To-do airplane E2E FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the S21 To-do airplane E2E timed out after 12 minutes")
	}

	if !up.isRunning() {
		t.Fatal("the probe ended with the upstream down")
	}
	if err := up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy at the end of the run: %v", err)
	}
	t.Logf("s21 todo airplane probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
