package loopback

// m9_test.go — THE M9 CHROME RESTORATION PROBE HARNESS (offline-1to1
// Phase 4, spec §3.4 + D-07/G18): the CHROME-RESTORED sparks page through
// the REAL chain, with the server killed — the kept chrome chain (app.js +
// queue.js + nav.js + command-palette.js + zen-mode + micro-interactions +
// go-to + touch-drag + the FAB stack + the rail mount) rides the island
// document; the rail mounts through the chrome cache + this round's own
// Lane B read model (/api/rail — the eight mirrored lists); the palette's
// search arm answers ONLINE (Lane D) + the honest failure offline; the
// FAB's three writes land offline through the owned families + the real
// outbox; and the FA/RTL + dark passes ride the real bindings.
//
// THE STACK (the s24 harness's own pieces): the real localnode (SYNC_REF —
// decision 76: engine-driving harnesses boot the contract generation), the
// real mirror + engine (the harness pre-seeds the M7 fixtures — the dated
// project + the dated to-do + the day-bound sticky + the day note —
// through the real API, then PullAll + RefreshChrome land the mirror the
// production way), the real bridge + registry + router (Lane A docs +
// Lane B/C/D — the registry's SetBaseURL wires the ICS arm's canonical
// origin), the /wails blobs (the s18 generic dispatcher + the live-
// handshake event relay), and the control route's /kill + /revive arms
// (the server's death + return).
//
// THE BROWSER SIDE: scripts/probe-chrome.mjs (Playwright Chromium) — the
// login card round-trip on /sparks.html, the chrome doc-shape (the kept
// chain + the FAB + the rail mount), the rail mount + the panel over the
// mirror (online + the offline reload with the server dead), the palette
// ONLINE + its honest OFFLINE failure, zen mode, the g-keys, the To-do
// micro-interactions pop, THE FAB'S THREE OFFLINE WRITES (the quick note +
// the idea + the project — the outbox counts all three through the real
// binding), the reconnect round (the drained truth re-renders on the
// shelf), the FA pass (the M5 override law), and the dark pass.
//
// OPT-IN: boots Node + hibana-source + Chromium and takes minutes —
// skipped unless HIBANA_M9_PROBE=1 (the desktop.yml probe lane sets it).
// HIBANA_M9_SRC names the hibana-source checkout; the lane clones it at
// SYNC_REF.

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

func TestM9ChromeProbe(t *testing.T) {
	if os.Getenv("HIBANA_M9_PROBE") != "1" {
		t.Skip("the M9 chrome restoration probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M9_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the s18/s24 harnesses boot; the island BYTES ride the committed dist.
	src := os.Getenv("HIBANA_M9_SRC")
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
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_M7_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-chrome.mjs")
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
	outDir := os.Getenv("HIBANA_M9_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-chrome")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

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

	// --- THE PRODUCTION STACK (main.go's wiring, the s24 shape) --------------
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

	// --- THE M9 SEED (the real API, the fixture's own user) ------------------
	// The chrome probe's two readable markers: a distinctly-titled live
	// project (the palette's search arm + the rail panel's families) + a
	// spark folder (the rail panel's sparks section). NO client tasks — the
	// Coming-up list's honest degraded [] (decision 135's other half).
	const seedTitle = "LN M9 chrome probe project"
	const seedFolder = "LN M9 chrome probe folder"
	if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
		t.Fatalf("seed login: %v", err)
	}
	{
		resp, serr := client.RequestFresh(ctx0, http.MethodPost, "/api/projects", []byte(`{"title":"`+seedTitle+`","description":"the chrome probe's titled project","status":"developing"}`))
		if serr != nil || resp.Status != 201 {
			t.Fatalf("titled project create: %d %v %s", resp.Status, serr, resp.Body)
		}
		folderID := ""
		if resp, serr = client.RequestFresh(ctx0, http.MethodPost, "/api/projects/sparks/folders", []byte(`{"name":"`+seedFolder+`"}`)); serr != nil || resp.Status != 201 {
			t.Fatalf("spark folder create: %d %v %s", resp.Status, serr, resp.Body)
		}
		var fr struct {
			Folder struct {
				ID string `json:"id"`
			} `json:"folder"`
		}
		if err := json.Unmarshal(resp.Body, &fr); err != nil || fr.Folder.ID == "" {
			t.Fatalf("spark folder parse: %v %s", err, resp.Body)
		}
		folderID = fr.Folder.ID
		// A spark INSIDE the folder — nav.js drops empty groups by default,
		// so the folder renders only when it carries an idea.
		if resp, serr = client.RequestFresh(ctx0, http.MethodPost, "/api/projects", []byte(`{"title":"LN M9 chrome probe spark","description":"the folder's spark","status":"spark","folder_id":"`+folderID+`"}`)); serr != nil || resp.Status != 201 {
			t.Fatalf("foldered spark create: %d %v %s", resp.Status, serr, resp.Body)
		}
	}
	// The mirror, populated the production way (the pull + the chrome capture
	// land the warm gate + the me cache the Lane B ownership reads).
	if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
		t.Fatalf("seed PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(syncCtx); err != nil {
		t.Fatalf("seed RefreshChrome: %v", err)
	}

	bridge := ui.New(client, "m6-probe", "m6-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	// M7: the ICS arm's canonical origin — the same appUrlOf(cfg) answer the
	// localnode's server gives (APP_URL unset → the https://hibana.ir
	// default), so the feed's UIDs + deep links are the server's own.
	reg.SetBaseURL("https://hibana.ir")
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("[m6round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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
	// M5's language seats (the offline FA pass rides them): the pending row's
	// persist + clear — main.go's own wiring over the mirror's meta rows.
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

	// --- the binding bridge (the s18 dispatcher, the s24 subset) -------------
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
			body, rerr := io.ReadAll(r.Body)
			if rerr != nil {
				http.Error(w, "read: "+rerr.Error(), http.StatusBadRequest)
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
	probeBase := srv.URL
	cmd := exec.Command(s10Node(), probeScript)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"HIBANA_PROBE_BASE="+probeBase,
		"HIBANA_PROBE_SRC="+src,
		"HIBANA_PROBE_STATE_FILE="+stateFile,
		"HIBANA_PROBE_CONTROL="+ctl.URL,
		"HIBANA_PROBE_OUT="+outDir,
		"HIBANA_PROBE_SEED_TITLE="+seedTitle,
		"HIBANA_PROBE_SEED_FOLDER="+seedFolder,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("m9 probe: node %s (base %s, upstream %s, src %s)", probeScript, probeBase, lnState.Base, src)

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
			t.Fatalf("the M9 chrome restoration probe FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the M7 calendar tier probe timed out after 10 minutes")
	}

	// The upstream must be back up (the probe kills it twice: the offline
	// phases + the FA pass; leaving it dead would poison later suites).
	if !up.isRunning() {
		t.Fatal("the probe ended with the upstream down (a revive step never ran)")
	}
	if err := up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy at the end of the run: %v", err)
	}
	t.Logf("m9 probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
