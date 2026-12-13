package loopback

// m16_test.go — THE M16 REPORTS PAGE PROBE HARNESS (the reports/hurdles
// families' rung 4 — decision 138's final Tier-3 read rung): the reports
// home's offline story through the REAL chain, driven by
// scripts/probe-reports.mjs — the m14_test.go pattern (the localnode at
// SYNC_REF, the production mirror/engine/bridge/registry/router stack, the
// loopback replica with the /wails blobs + the event relay, the control
// route's /kill + /revive arms).
//
// The seed (the real API, the fixture's own user): one developing project +
// its two-line hurdle pair (one SOLVED — today's heatmap cell + the
// summary's totalHurdles) + one backlog plan doc — the family's own mirror
// tables' rows the probe reads back through the page's surfaces (the online
// render + the OFFLINE mirror render + the FA pass).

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

func TestM16ReportsProbe(t *testing.T) {
	if os.Getenv("HIBANA_M16_PROBE") != "1" {
		t.Skip("the M16 reports probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M16_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the m11/m14 harnesses boot; the island BYTES ride the committed dist.
	src := os.Getenv("HIBANA_M16_SRC")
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
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_M16_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "scripts", "probe-reports.mjs")); err != nil {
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
	outDir := os.Getenv("HIBANA_M16_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-reports")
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

	// --- THE PRODUCTION STACK (main.go's wiring, the m11/m14 shape) --------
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

	// --- THE M16 SEED (the real API, the fixture's own user): the reports
	// family's own rows — a developing project + its two-line hurdle pair
	// (one SOLVED) + one backlog plan doc (the probe's surfaces read them
	// back online AND offline: the snapshot's status badge, the heatmap's
	// lit today-cell, the feed's row).
	if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
		t.Fatalf("seed login: %v", err)
	}
	{
		seed := func(method, path, body string, want int, what string) string {
			resp, serr := client.RequestFresh(ctx0, method, path, []byte(body))
			if serr != nil || resp.Status != want {
				t.Fatalf("%s: %d %v %s", what, resp.Status, serr, resp.Body)
			}
			return string(resp.Body)
		}
		body := seed(http.MethodPost, "/api/projects", `{"title":"LN M16 probe reports","description":"the reports probe's seeded project","type":"personal","status":"developing"}`, 201, "reports project create")
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(body), &cr); err != nil || cr.ID == "" {
			t.Fatalf("reports project parse: %v %s", err, body)
		}
		hurdlesBody := seed(http.MethodPost, "/api/projects/"+cr.ID+"/hurdles", `{"text":"LN M16 probe blocker A\nLN M16 probe blocker B"}`, 201, "hurdle composer create")
		var hs struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal([]byte(hurdlesBody), &hs); err != nil || len(hs.IDs) != 2 {
			t.Fatalf("hurdle composer parse: %v %s", err, hurdlesBody)
		}
		// The SOLVE — today's heatmap cell + the activity arm's own row (the
		// 0077 stamp's whole point: the visible mutation moves updated_at).
		seed(http.MethodPatch, "/api/hurdles/"+hs.IDs[0], `{"status":"solved"}`, 200, "hurdle solve")
		seed(http.MethodPost, "/api/projects/"+cr.ID+"/backlog/docs", `{"title":"LN M16 probe plan","content":"the seeded plan body"}`, 201, "backlog doc create")
	}
	// The mirror, populated the production way (the pull + the chrome capture
	// land the warm gate + the me cache the Lane B ownership reads).
	if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
		t.Fatalf("seed PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(syncCtx); err != nil {
		t.Fatalf("seed RefreshChrome: %v", err)
	}

	bridge := ui.New(client, "m16-probe", "m16-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("m16 round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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

	// --- the binding bridge (the s18 dispatcher, the m11/m14 subset) --------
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

	// --- the control route (test-only: kill + revive + mirror-state) --------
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

	// --- the probe invocation (the one page, the one stack) ------------------
	probeBase := srv.URL
	runProbe := func(script string) {
		probeScript := filepath.Join(repoRoot, "scripts", script)
		cmd := exec.Command(s10Node(), probeScript)
		cmd.Dir = repoRoot
		cmd.Env = append(os.Environ(),
			"HIBANA_PROBE_BASE="+probeBase,
			"HIBANA_PROBE_SRC="+src,
			"HIBANA_PROBE_STATE_FILE="+stateFile,
			"HIBANA_PROBE_CONTROL="+ctl.URL,
			"HIBANA_PROBE_OUT="+outDir,
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		t.Logf("m16 probe: node %s (base %s, upstream %s, src %s)", probeScript, probeBase, lnState.Base, src)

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
				t.Fatalf("the M16 probe (%s) FAILED — see the probe's check list above (exit: %v); results: %s", script, err, filepath.Join(outDir, "results.json"))
			}
		case <-deadline.C:
			_ = cmd.Process.Kill()
			t.Fatalf("the M16 probe (%s) timed out after 10 minutes", script)
		}
		if !up.isRunning() {
			t.Fatalf("the probe (%s) ended with the upstream down (a revive step never ran)", script)
		}
		if err := up.waitHealthy(60 * time.Second); err != nil {
			t.Fatalf("the upstream is not healthy after the probe (%s): %v", script, err)
		}
	}
	bridge.SetAuthed(nil, false)
	if _, err := bridge.SetLanguage("en"); err != nil {
		t.Logf("probe-boundary language reset: %v", err)
	}
	runProbe("probe-reports.mjs")
	t.Logf("m16 probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
