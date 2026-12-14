package loopback

// m18_test.go — THE M18 GALLERY PAGE PROBE HARNESS (decision 138's ladder's
// LAST rung — the owner's call, decision 156): the media library's offline
// story through the REAL chain, driven by scripts/probe-gallery.mjs — the
// m17b_test.go pattern (the localnode at SYNC_REF, the production
// mirror/engine/bridge/registry/router stack, the loopback replica with the
// /wails blobs + the event relay, the control route's /kill + /revive arms)
// plus this round's own two additions: the GALLERY SEED (a project + twenty
// REAL-PNG screenshots landed through the REAL upload POST — the pages' own
// write path; a REAL decodable 1×1 PNG per the §28.5 sniff-vs-decode law, so
// Chromium's naturalWidth answers 1 and the probe's DECODE arms hold) and
// the /server-media control arm (the harness's own logged-in client reads
// the SERVER's GET /api/media so the probe can assert the DELETE
// CONVERGENCE — the server's truth — without ever reading a store's
// internals).
//
// The probe reads the page's own visible surfaces only (the surface law):
// the grid's tiles + the space meter + the project chips (the listing's own
// renders), the <img> naturalWidths (the DECODE contract — the v0.1.80
// lesson: aria-busy=false fires while bytes are still in flight), the
// response headers the wire serves (the placeholder's own marker), the
// confirm dialogs' buttons, and the bridge bindings (OutboxStatus/SyncNow) —
// never the mirror's or the cache's internals.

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

// m18SeedPNG is a REAL decodable 1×1 transparent PNG (IHDR + IDAT + IEND —
// the sniff passes AND Chromium decodes it: naturalWidth === 1; the §28.5
// law: the battery's sniff-twin payload must never ride a probe).
const m18SeedPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

// m18SeedCount is the harness-seeded shot count (the upload rate bucket is
// 30/60s and the fixtures already spend two — twenty fits with margin).
const m18SeedCount = 20

// m18SeedProject is the seed project's title (the probe's JOINED-chip arm
// reads it off the rendered tile).
const m18SeedProject = "M18 probe gallery"

// m18ProbeWorld is the running harness: the app server (Lane A over the
// island + the bridge), the control server (kill/revive/mirror-state + the
// server-media read), the upstream handle + its state file, and the seed
// facts (the project id + the seeded shot ids).
type m18ProbeWorld struct {
	appSrv      *httptest.Server
	ctlSrv      *httptest.Server
	up          *s10Upstream
	stateFile   string
	state       s10LocalnodeState
	projectID   string
	seedShotIDs []string
}

// m18BootWorld builds the full production stack against the real localnode
// (the m17b shape verbatim) + the gallery seed + the control arms.
func m18BootWorld(t *testing.T) *m18ProbeWorld {
	t.Helper()
	// THE SERVER PIN: SYNC_REF (decision 76) — the same contract generation
	// the m11/m14/m16/m17b harnesses boot; the island BYTES ride the committed
	// dist (the M18 gallery doc + its controller).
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

	// --- THE PRODUCTION STACK (main.go's wiring, the m17b shape) -------------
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

	// --- THE GALLERY SEED (the real API, the fixture's own user): one project
	// + twenty REAL-PNG screenshots landed through the SAME upload POST the
	// pages' own uploader rides — the probe's listing reads them back ONLINE
	// (the Lane B mirror JOIN) and OFFLINE (the reload), the top tiles' bytes
	// FILL the cache on the online pass, and the bottom tiles stay uncached
	// so the offline scroll meets the PLACEHOLDER (decision 156b's own ask).
	if err := client.Login(ctx0, lnState.User, lnState.Password); err != nil {
		t.Fatalf("seed login: %v", err)
	}
	pbody, _ := json.Marshal(map[string]any{"title": m18SeedProject, "status": "planning"})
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
	seedIDs := make([]string, 0, m18SeedCount)
	for i := 0; i < m18SeedCount; i++ {
		body, _ := json.Marshal(map[string]any{
			"fileName":   "m18-seed-" + strconv.Itoa(i) + ".png",
			"mimeType":   "image/png",
			"dataBase64": m18SeedPNG,
			"caption":    "",
		})
		resp, serr := client.RequestFresh(ctx0, http.MethodPost, "/api/projects/"+pr.ID+"/screenshots", body)
		if serr != nil || resp.Status != http.StatusCreated {
			t.Fatalf("the seed shot %d: %d %v %s", i, resp.Status, serr, resp.Body)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &created); err != nil || created.ID == "" {
			t.Fatalf("the seed shot %d parse: %v %s", i, err, resp.Body)
		}
		seedIDs = append(seedIDs, created.ID)
	}

	// The mirror, populated the production way (the pull + the chrome capture
	// land the warm gate + the me cache the Lane B ownership reads).
	if _, errs := engine.PullAll(syncCtx); len(errs) != 0 {
		t.Fatalf("seed PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(syncCtx); err != nil {
		t.Fatalf("seed RefreshChrome: %v", err)
	}

	bridge := ui.New(client, "m18-probe", "m18-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}

	reg := localapi.New(mirror)
	// THE M18 WIRE SEAM (decision 156c): the cache's on-demand FILL + the
	// offline placeholder ride the SAME authed GET the production registry
	// gets (main.go's own wiring).
	reg.SetMediaFetcher(client.Media)
	// THE s25 HARNESS LAW (s25_test.go:153): without SetLocalAPI the bridge's
	// MediaMiddleware consult never runs — the file GETs ride the proxy only
	// and 502 offline. The gallery's tiles ARE the media lane's own story:
	// the consult must own them (the fill online, the placeholder offline).
	bridge.SetLocalAPI(reg)
	reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })
	bridge.SetSyncEngine(engine)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("m18 round] manual round: code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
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

	// --- the binding bridge (the s18 dispatcher, the m17b subset) ------------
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
	// SERVER-MEDIA READ — the convergence arm's own source of truth, the
	// harness's logged-in client reading the REAL server's gallery listing). --
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.URL.Path != "/mirror-state" && r.URL.Path != "/server-media" {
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
		case "/server-media":
			resp2, cerr := client.RequestFresh(context.Background(), http.MethodGet, "/api/media", nil)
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

	return &m18ProbeWorld{appSrv: srv, ctlSrv: ctl, up: up, stateFile: stateFile, state: lnState, projectID: pr.ID, seedShotIDs: seedIDs}
}

// m18RunProbe launches the gallery probe script against the world with the
// m17b timeout + revive laws (the probe must end with the upstream up + the
// harness belt re-asserts it).
func m18RunProbe(t *testing.T, w *m18ProbeWorld, script, outDir, src string) {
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
		"HIBANA_M18_SEED_PROJECT="+m18SeedProject,
		"HIBANA_M18_SEED_COUNT="+strconv.Itoa(m18SeedCount),
		"HIBANA_M18_EXPECTED_TILES="+strconv.Itoa(m18SeedCount+2),
		// The LAST seed is the listing's NEWEST tile (created_at DESC) — the
		// probe route-blocks ITS file URL during the online pass (a real-world
		// fetch failure), so it stays UNCACHED and the offline reload answers
		// it with the placeholder (decision 156b's deterministic arm).
		"HIBANA_M18_UNCACHED_ID="+w.seedShotIDs[len(w.seedShotIDs)-1],
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("m18 probe: node %s (base %s, upstream %s, %d seeded shots)", script, w.appSrv.URL, w.state.Base, len(w.seedShotIDs))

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
			t.Fatalf("the M18 probe (%s) FAILED — see the probe's check list above (exit: %v); results: %s", script, err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatalf("the M18 probe (%s) timed out after 10 minutes", script)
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

// TestM18GalleryProbe drives the GALLERY page's offline story through
// scripts/probe-gallery.mjs: the doc shape, the login round-trip, the ONLINE
// listing over the mirror's three-table JOIN (the tiles + the space meter +
// the joined project chip) + the image bytes' DECODE (the v0.1.80 law), the
// OFFLINE reload from the MIRROR (the listing renders with the server dead)
// + the CACHED tiles' render + the uncached tiles' PLACEHOLDER (the
// connect-to-sync card — decision 156b) + the offline per-shot DELETE + the
// Delete All (the S17-owned write arms through the page's own buttons), the
// reconnect convergence (the drain ships; the SERVER's listing answers the
// truth), the FA/RTL pass, zero page errors.
func TestM18GalleryProbe(t *testing.T) {
	if os.Getenv("HIBANA_M18_GALLERY_PROBE") != "1" {
		t.Skip("the M18 gallery probe: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_M18_GALLERY_PROBE=1)")
	}
	w := m18BootWorld(t)
	outDir := os.Getenv("HIBANA_M18_GALLERY_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-gallery")
	}
	m18RunProbe(t, w, "probe-gallery.mjs", outDir, m17bSrc(t))
	t.Logf("m18 gallery probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}
