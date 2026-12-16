package loopback

// m22b_test.go — THE M22b PROJECT-DETAIL PAGE PROBE HARNESS (decision 160's
// split — the round's page half): the project detail page's offline story
// through the REAL chain, driven by scripts/probe-projectdetail.mjs — the
// m18_test.go pattern verbatim (the localnode at SYNC_REF, the production
// mirror/engine/bridge/registry/router stack, the loopback replica with the
// /wails blobs + the event relay, the control route's /kill + /revive arms)
// with the round's own seed: a project + a link + a dev task through the
// real API (the probe's fragment reads them back ONLINE over Lane B and
// OFFLINE from the mirror) + the /server-links control arm (the harness's
// own logged-in client reads the SERVER's links so the probe can assert the
// reconnect convergence — the server's truth, never a store's internals).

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

const m22bSeedTitle = "M22b probe detail"
const m22bSeedLink = "Seed repo"

// m22bProbeWorld is the running harness (the m18 shape).
type m22bProbeWorld struct {
	appSrv    *httptest.Server
	ctlSrv    *httptest.Server
	up        *s10Upstream
	stateFile string
	state     s10LocalnodeState
	projectID string
}

// m22bBootWorld builds the full production stack against the real localnode
// (the m18 shape verbatim) + the detail seed + the /server-links arm.
func m22bBootWorld(t *testing.T) *m22bProbeWorld {
	t.Helper()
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

	ctx0 := context.Background()
	client, err := api.New(lnState.Base)
	if err != nil {
		t.Fatal(err)
	}
	mirror, err := store.Open(filepath.Join(workDir, "mirror.db"))
	if err != nil {
		t.Fatal(err)
	}
	// M25c (the D-06 settings family's page half): the media file layer
	// wires HERE now — the settings probe's avatar trio rides the media
	// queue (the S25 lane's own law: without SetMediaDir the queue refuses
	// loudly, the avatar PUT's honest 503); the m22b probe's own story
	// never touches media, so the wiring is inert for it.
	if err := mirror.SetMediaDir(filepath.Join(workDir, "media")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mirror.Close() })

	engine := hibanasync.New(client, mirror)
	syncCtx, syncCancel := context.WithCancel(ctx0)
	t.Cleanup(syncCancel)

	// --- THE DETAIL SEED (the real API, the fixture's own user): a project
	// + a link + a dev task — the probe's fragment reads them back ONLINE
	// (the Lane B render) and OFFLINE (the mirror), and the links tab's own
	// form writes the offline row the convergence arm reads server-side.
	if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
		t.Fatalf("seed login: %v", err)
	}
	pbody, _ := json.Marshal(map[string]any{"title": m22bSeedTitle, "status": "planning"})
	presp, perr := client.RequestFresh(ctx0, http.MethodPost, "/api/projects", pbody)
	if perr != nil || presp.Status != http.StatusCreated {
		t.Fatalf("the seed project: %d %v %s", presp.Status, perr, presp.Body)
	}
	var pr struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(presp.Body, &pr); err != nil || pr.ID == "" {
		t.Fatalf("the seed project parse: %v %s", err, presp.Body)
	}
	lbody, _ := json.Marshal(map[string]any{"label": m22bSeedLink, "url": "https://example.com/seed-repo"})
	lresp, lerr := client.RequestFresh(ctx0, http.MethodPost, "/api/projects/"+pr.ID+"/links", lbody)
	if lerr != nil || lresp.Status != http.StatusCreated {
		t.Fatalf("the seed link: %d %v %s", lresp.Status, lerr, lresp.Body)
	}
	tbody, _ := json.Marshal(map[string]any{"title": "the probe task", "status": "in_progress"})
	tresp, terr := client.RequestFresh(ctx0, http.MethodPost, "/api/projects/"+pr.ID+"/devtasks", tbody)
	if terr != nil || tresp.Status != http.StatusCreated {
		t.Fatalf("the seed task: %d %v %s", tresp.Status, terr, tresp.Body)
	}

	// The mirror, populated the production way.
	if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
		t.Fatalf("seed PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(syncCtx); err != nil {
		t.Fatalf("seed RefreshChrome: %v", err)
	}

	bridge := ui.New(client, "m22b-probe", "m22b-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	bridge.SetLocalAPI(reg)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		return engine.SyncRound(ctx, emit)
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

	callBridge := func(w http.ResponseWriter, method string, body []byte) {
		var args []json.RawMessage
		if len(body) > 0 {
			_ = json.Unmarshal(body, &args)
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
	// SERVER-LINKS READ — the convergence arm's own source of truth).
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.URL.Path != "/mirror-state" && r.URL.Path != "/server-links" {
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
		case "/server-links":
			resp2, cerr := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects/"+pr.ID+"/links", nil)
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

	return &m22bProbeWorld{appSrv: srv, ctlSrv: ctl, up: up, stateFile: stateFile, state: lnState, projectID: pr.ID}
}

// m22bRunProbe launches the project-detail probe script (the m18 laws).
func m22bRunProbe(t *testing.T, w *m22bProbeWorld, script, outDir, src string) {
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
		"HIBANA_M22B_PROJECT_ID="+w.projectID,
		"HIBANA_M22B_SEED_TITLE="+m22bSeedTitle,
		"HIBANA_M22B_SEED_LINK="+m22bSeedLink,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("m22b probe: node %s (base %s, upstream %s, project %s)", script, w.appSrv.URL, w.state.Base, w.projectID)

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
			t.Fatalf("the M22b probe (%s) FAILED — see the probe's check list above (exit: %v); results: %s", script, err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatalf("the M22b probe (%s) timed out after 10 minutes", script)
	}
	if !w.up.isRunning() {
		t.Fatalf("the probe (%s) ended with the upstream down (a revive step never ran)", script)
	}
	if err := w.up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy after the probe (%s): %v", script, err)
	}
}

// TestM22bProjectDetailProbe drives the PROJECT DETAIL page's offline story
// through scripts/probe-projectdetail.mjs: the doc shape (the deepest
// gateway surface's island embed), the login round-trip, the ONLINE fragment
// over Lane B (the owned detailHtml arm), the OFFLINE reload from the
// mirror, the OFFLINE link write through the page's own form + the outbox,
// the reconnect convergence (the drain + the server's own links), the FA
// pass, zero page errors.
func TestM22bProjectDetailProbe(t *testing.T) {
	if os.Getenv("HIBANA_M22B_PROBE") != "1" {
		t.Skip("the M22b project-detail probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M22B_PROBE=1)")
	}
	w := m22bBootWorld(t)
	outDir := os.Getenv("HIBANA_M22B_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-projectdetail")
	}
	m22bRunProbe(t, w, "probe-projectdetail.mjs", outDir, m17bSrc(t))
	t.Logf("m22b project-detail probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
