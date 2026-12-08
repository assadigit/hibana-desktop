package loopback

// s25_test.go — THE S25 MEDIA PAGE PROBE HARNESS (spec §15A row S25's
// exit check "offline probe green"): the media lane through the REAL chain,
// with the server killed — the offline banner PUT through the page's own
// transport rides the MEDIA QUEUE (Lane B's queue arm), the instant
// thumbnail renders offline (the banner/file GET serves the QUEUED bytes),
// the offline screenshot attach mints the queue's second row, the queued
// shot's own file GET serves its bytes, and the reconnect round ships BOTH
// queues (the JSON outbox + the media round) with the server truth read
// back (the shot row + the banner's live bytes).
//
// THE STACK (the s24 harness's own pieces): the real localnode (SYNC_REF —
// decision 76), the real mirror + engine + the MEDIA DIR wired
// (mirror.SetMediaDir — without it the queue refuses loudly), the real
// bridge + registry + router, the /wails blobs (the s18 generic dispatcher
// + the live-handshake event relay), and the control route's /kill +
// /revive arms.
//
// THE BROWSER SIDE: scripts/probe-media.mjs (Playwright Chromium) — the
// real login card round-trip on /sparks, the offline banner PUT + the
// instant thumbnail render + the offline attach + the queued shot's file
// GET (all with the server DEAD), the reconnect round, the FA pass, and
// the dark pass.
//
// OPT-IN: boots Node + hibana-source + Chromium and takes minutes —
// skipped unless HIBANA_S25_PROBE=1 (the desktop.yml probe lane sets it).
// HIBANA_S10_SRC/HIBANA_S25_SRC name the hibana-source checkout; the lane
// clones it at SYNC_REF.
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

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
	"hibana/desktop/internal/ui"
)

func TestS25MediaProbe(t *testing.T) {
	if os.Getenv("HIBANA_S25_PROBE") != "1" {
		t.Skip("the S24 Ideas page probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_S25_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the s18 E2E boots; the island BYTES ride the committed frontend/dist.
	src := os.Getenv("HIBANA_S25_SRC")
	if src == "" {
		if s := os.Getenv("HIBANA_S10_SRC"); s != "" {
			src = s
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
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_S25_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-media.mjs")
	if _, err := os.Stat(probeScript); err != nil {
		t.Fatalf("probe script missing: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	upPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	workDir := t.TempDir()
	stateFile := filepath.Join(workDir, "localnode-state.json")
	outDir := os.Getenv("HIBANA_S25_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-media")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// --- the real upstream (no fault proxy: the story's only arms are
	// the server's physical death + return — the s10Upstream's own kills).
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

	// --- THE PRODUCTION STACK (main.go's wiring, the s18 shape) --------------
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
	// THE S25 MEDIA DIR: the queue + the cache need a home or the upload
	// arms refuse loudly (the harness's own temp dir — the production wiring
	// passes the data folder's media dir).
	if err := mirror.SetMediaDir(filepath.Join(workDir, "media")); err != nil {
		t.Fatalf("SetMediaDir: %v", err)
	}

	engine := hibanasync.New(client, mirror)
	syncCtx, syncCancel := context.WithCancel(ctx0)
	t.Cleanup(syncCancel)

	bridge := ui.New(client, "s22-probe", "s22-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	// THE S25 MEDIA LANE: the bridge's MediaMiddleware consults the SAME
	// registry the router does (the cached/queued bytes answer before the
	// live proxy) — without this wiring the /api/media/* arms ride the
	// proxy only and 502 offline (the s18 harness's own SetLocalAPI law).
	bridge.SetLocalAPI(reg)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("[s22round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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
			// The post-login pull lands the todo scope's whole families;
			// the chrome capture (main.go's own S19 wiring) lands the me
			// cache — the Lane B ctx's lang/tz source.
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

	// --- the binding bridge (the s18 dispatcher, the S19 subset) -------------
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

	// --- the app server (the asset-server shape: blobs above LaneA) --------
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

	// --- the control route (test-only: kill + revive) ------------------------
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.URL.Path != "/mirror-state" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/kill":
			up.kill()
			w.Write([]byte("killed"))
		case "/mirror-state":
			// test-only: the probe's offline-phase diagnosis — the warm gate
			// + the me cache the Lane B ownership reads.
			user, uok, _ := mirror.MirrorUserID(context.Background())
			warm := mirror.MirrorWarm(context.Background())
			_, meOK, _ := mirror.GetChrome(context.Background(), "me")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"user": user, "userSet": uok, "warm": warm, "meCache": meOK})
		case "/stamp-recur":
			// test-only (S21): the recurrence reset's page-load proof —
			// the harness stamps the mirror's recurring fixture to DUE
			// (done=1 + recur_last=yesterday; the user's zone is UTC),
			// exactly the day-pass the parity battery simulates. The next
			// OFFLINE board load must re-open the task through the real
			// Lane B read.
			yd := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
			res, serr := mirror.DB().ExecContext(context.Background(),
				`UPDATE sadhana_tasks SET done = 1, recur_last = ? WHERE title = ? AND deleted_at IS NULL`, yd, "LN recurring to-do")
			w.Header().Set("Content-Type", "application/json")
			if serr != nil {
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": serr.Error()})
				return
			}
			n, _ := res.RowsAffected()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "stamped": n, "recurLast": yd})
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

	// --- the probe invocation ------------------------------------------------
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
	t.Logf("s25 media probe: node %s (base %s, upstream %s, src %s)", probeScript, srv.URL, lnState.Base, src)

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
			t.Fatalf("the S25 media page probe FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the S25 media page probe timed out after 10 minutes")
	}

	// The upstream must be back up at the end (the lane's hygiene law).
	if !up.isRunning() {
		t.Fatal("the probe ended with the upstream down")
	}
	if err := up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy at the end of the run: %v", err)
	}
	t.Logf("s25 media probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
