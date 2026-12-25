package loopback

// m11_test.go — THE M11 EMBEDS PROBE HARNESS (offline-1to1's M9b round — the
// post-certification ladder's first rung): the DASHBOARD + PROJECTS pages
// through the REAL chain, with the server killed — both pages boot from the
// island (Lane A — the M11 embeds: the S24 kept-htmx shape; the projects
// page additionally keeps ALPINE, the ONE x-data surface in the family),
// the dashboard fragment + the #notebook widget + the projects list render
// the REAL mirrored data (Lane B — the M9b-1/M9b-2 halves that landed
// before this round), the #notebook composer + the projects soft-delete
// write offline through the owned families + the real outbox, and the
// FA/RTL + dark passes ride the real bindings.
//
// THE STACK (the m7 harness's own pieces, verbatim): the real localnode
// (SYNC_REF — decision 76), the real mirror + engine (the harness pre-seeds
// the M11 fixtures through the real API, then PullAll + RefreshChrome land
// the mirror the production way), the real bridge + registry + router
// (Lane A docs + Lane B/C/D), the /wails blobs (the s18 generic dispatcher
// + the live-handshake event relay), and the control route's /kill + /revive
// arms.
//
// THE BROWSER SIDE: scripts/probe-dashboard.mjs + scripts/probe-projects.mjs
// (Playwright Chromium) — the real login card round-trip on /dashboard.html
// + /projects.html, the fragment/list renders through the pages' OWN htmx,
// THE DESKTOP TOUR VARIANT (decision 140 — the first-run walk fires on the
// fresh fixture account: the 15 steps [the web's 13 + the desktop's own
// tray + capture-hotkeys pair], walked + skipped + the TOUR_KEY set),
// THE OFFLINE RELOADS (server dead: both pages serve from the island + the
// mirror), the offline writes (the #notebook composer + the projects
// soft-delete + the Undo class), the reconnect rounds, the FA passes (the
// M5 local-first deferral riding the new pages), and the dark passes.
//
// OPT-IN: boots Node + hibana-source + Chromium and takes minutes —
// skipped unless HIBANA_M11_PROBE=1 (the desktop.yml probe lane sets it).
// HIBANA_M11_SRC names the hibana-source checkout; the lane clones it at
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

func TestM11EmbedsProbe(t *testing.T) {
	if os.Getenv("HIBANA_M11_PROBE") != "1" {
		t.Skip("the M11 embeds probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M11_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the m6/m7/m9 harnesses boot; the island BYTES ride the committed dist.
	src := os.Getenv("HIBANA_M11_SRC")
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
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_M11_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, probe := range []string{"probe-dashboard.mjs", "probe-projects.mjs"} {
		if _, err := os.Stat(filepath.Join(repoRoot, "scripts", probe)); err != nil {
			t.Fatalf("probe script missing (%s): %v", probe, err)
		}
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	upPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	workDir := t.TempDir()
	stateFile := filepath.Join(workDir, "localnode-state.json")
	outDir := os.Getenv("HIBANA_M11_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-m11")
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

	// --- THE M11 SEED (the real API, the fixture's own user) ------------------
	// The pages' own feeds: the DASHBOARD reads the projects' recent/stage
	// boxes + the todo section (a sadhana task) + the #notebook widget (a
	// quick note); the PROJECTS page reads the five views' family (three
	// seeded projects across three stages) + the filters' tags chips (one
	// seeded tag — the alpine x-init's /api/tags read).
	if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
		t.Fatalf("seed login: %v", err)
	}
	{
		seed := func(path, body string, want int, what string) *api.Response {
			resp, serr := client.RequestFresh(ctx0, http.MethodPost, path, []byte(body))
			if serr != nil || resp.Status != want {
				t.Fatalf("%s: %d %v %s", what, resp.Status, serr, resp.Body)
			}
			return resp
		}
		alpha := seed("/api/projects", `{"title":"LN M11 probe alpha","description":"the dashboard + the projects page's seeded alpha","status":"developing"}`, 201, "alpha create")
		var alphaRow struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(alpha.Body, &alphaRow); err != nil || alphaRow.ID == "" {
			t.Fatalf("alpha id decode: %v (%s)", err, alpha.Body)
		}
		seed("/api/projects", `{"title":"LN M11 probe beta","description":"the projects page's seeded beta","status":"planning"}`, 201, "beta create")
		seed("/api/projects", `{"title":"LN M11 probe gamma","description":"the projects page's seeded gamma (the offline soft-delete's subject)","status":"operational"}`, 201, "gamma create")
		seed("/api/sadhana/tasks", `{"quadrant":2,"title":"LN M11 probe todo"}`, 201, "todo create")
		seed("/api/notes", `{"kind":"note","content":"LN M11 probe note","color":"pink"}`, 201, "quick note create")
		seed("/api/tags", `{"name":"m11probe","color":"#7aa2c9"}`, 201, "tag create")
		// P&T D1: one dev task on the alpha board — the Tasks grid's preview
		// row (the pack's deep-link arm reads its ?task= href back through
		// the fragment; the category = Ideas).
		seed("/api/projects/"+alphaRow.ID+"/devtasks", `{"title":"LN M11 probe task","status":"idea","priority":"medium"}`, 201, "devtask create")
	}
	// The mirror, populated the production way (the pull + the chrome capture
	// land the warm gate + the me cache the Lane B ownership reads).
	if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
		t.Fatalf("seed PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(syncCtx); err != nil {
		t.Fatalf("seed RefreshChrome: %v", err)
	}

	bridge := ui.New(client, "m11-probe", "m11-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("m11 round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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

	// --- the binding bridge (the s18 dispatcher, the m7 subset) -------------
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
		// the m7 gate shape: /mirror-state answers GET (the probes' offline-phase
		// diagnosis fetches it read-only); every other route is POST-only.
		if r.Method != http.MethodPost && r.URL.Path != "/mirror-state" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/kill":
			up.kill()
			w.Write([]byte("killed"))
		case "/mirror-state":
			// test-only: the probes' offline-phase diagnosis — the warm gate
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

	// --- the probe invocations (the two pages, the one stack) ----------------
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
		t.Logf("m11 probe: node %s (base %s, upstream %s, src %s)", probeScript, probeBase, lnState.Base, src)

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
				t.Fatalf("the M11 probe (%s) FAILED — see the probe's check list above (exit: %v); results: %s", script, err, filepath.Join(outDir, "results.json"))
			}
		case <-deadline.C:
			_ = cmd.Process.Kill()
			t.Fatalf("the M11 probe (%s) timed out after 10 minutes", script)
		}

		// The upstream must be back up after every probe (each kills it for
		// the offline phases; leaving it dead would poison the sibling probe).
		if !up.isRunning() {
			t.Fatalf("the probe (%s) ended with the upstream down (a revive step never ran)", script)
		}
		if err := up.waitHealthy(60 * time.Second); err != nil {
			t.Fatalf("the upstream is not healthy after the probe (%s): %v", script, err)
		}
	}
	// Each probe boots its OWN unauthed story: the bridge's auth state is
	// reset before every run (the dashboard probe's login persists
	// server-side otherwise — the projects page would serve authed=true
	// and its login-gate arm would never see the card), and the LANGUAGE
	// returns to EN (the dashboard probe's FA pass persists otherwise — the
	// projects probe's own FA arm would assert an already-flipped page).
	bridge.SetAuthed(nil, false)
	if _, err := bridge.SetLanguage("en"); err != nil {
		t.Logf("probe-boundary language reset: %v", err)
	}
	runProbe("probe-dashboard.mjs")
	bridge.SetAuthed(nil, false)
	if _, err := bridge.SetLanguage("en"); err != nil {
		t.Logf("probe-boundary language reset: %v", err)
	}
	runProbe("probe-projects.mjs")
	t.Logf("m11 probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
