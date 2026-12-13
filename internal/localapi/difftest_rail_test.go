package localapi

// difftest_rail_test.go — THE M9 DIFFERENTIAL BATTERY (offline-1to1 Phase 4,
// the chrome restoration): the rail's read model, live vs local — nav.js's
// rail panel (the restored chrome's own consumer) reads GET /api/rail; the
// desktop's local arm answers from the mirror so the panels work offline.
//
// Arms:
//   (1) THE RAIL JSON — the deep compare over a fixture that seeds every
//       family the route reads: a live project + a spark + a spark folder +
//       a note folder + a vault note + a sadhana task + a dev task (the
//       projectTasks arm). NO client tasks — both sides answer [] (the
//       honest fixture, the solvedThisWeek precedent);
//   (2) THE TASKS DEGRADATION, PINNED EXPLICITLY — a LIVE client task (the
//       `tasks` family: a client project + its dated task) shows the
//       server's Coming-up row while the local arm stays honestly empty
//       (the §39.2/decision-135 record: the client-tasks table is NOT
//       mirrored — the degradation is the recorded truth, never a silent
//       drop; the parity arm (1) ran BEFORE the client seed so the deep
//       compare stays clean);
//   (3) THE HEADER LAW — the route's own no-store set, no validator (the
//       rail.ts:167 shape);
//   (4) THE FALL-THROUGH GATES — the htmx-shaped request still owns (the
//       route has no isHtmx branch), the cold-mirror decline rides the
//       registry gates test (TestM7RegistryGates's M9 amendment).
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

func TestM9DifferentialRail(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M9 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx := context.Background()

	// --- the real server + the production-populated mirror (the S15 boot) --
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       os.Getenv("HIBANA_S13_SRC"),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
	}
	if up.src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	up.port = st.Port
	client, err := api.New(st.Base)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	if err := client.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome (the me-cache capture): %v", err)
	}
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	live := func(method, path string, body []byte) *api.Response {
		t.Helper()
		resp, lerr := client.RequestFresh(ctx, method, path, body)
		if lerr != nil {
			t.Fatalf("live %s %s: %v", method, path, lerr)
		}
		return resp
	}
	local := func(method, target string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// ---- the fixture: every family the route reads (NO client tasks — the
	// ---- honest fixture for the parity arm; the degradation gets its own
	// ---- explicit arm below).
	{
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"M9 Diff Rail Project","description":"the rail battery's live project","status":"developing"}`)); resp.Status != 201 {
			t.Fatalf("live project create: %d %s", resp.Status, resp.Body)
		}
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"M9 Diff Rail Spark","description":"the rail battery's spark","status":"spark"}`)); resp.Status != 201 {
			t.Fatalf("spark create: %d %s", resp.Status, resp.Body)
		}
		if resp := live(http.MethodPost, "/api/projects/sparks/folders", []byte(`{"name":"M9 Diff Spark Folder"}`)); resp.Status != 201 {
			t.Fatalf("spark folder create: %d %s", resp.Status, resp.Body)
		}
		if resp := live(http.MethodPost, "/api/vault/folders", []byte(`{"name":"M9 Diff Note Folder"}`)); resp.Status != 201 {
			t.Fatalf("note folder create: %d %s", resp.Status, resp.Body)
		}
		if resp := live(http.MethodPost, "/api/vault/notes", []byte(`{"title":"M9 Diff Rail Note"}`)); resp.Status != 201 {
			t.Fatalf("vault note create: %d %s", resp.Status, resp.Body)
		}
		if resp := live(http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":2,"title":"M9 Diff Rail Todo"}`)); resp.Status != 201 {
			t.Fatalf("sadhana task create: %d %s", resp.Status, resp.Body)
		}
		// The dev task rides the live project (the projectTasks arm): the
		// dev-tasks write family's create.
		var list struct {
			Projects []struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				Status string `json:"status"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(live(http.MethodGet, "/api/projects?sort=recent", nil).Body, &list); err != nil {
			t.Fatalf("projects list decode: %v", err)
		}
		projectID := ""
		for _, p := range list.Projects {
			if p.Title == "M9 Diff Rail Project" {
				projectID = p.ID
			}
		}
		if projectID == "" {
			t.Fatal("the seeded live project never answered from the list")
		}
		if resp := live(http.MethodPost, "/api/projects/"+projectID+"/devtasks", []byte(`{"title":"M9 Diff Rail Dev Task","status":"planned"}`)); resp.Status != 201 {
			t.Fatalf("dev task create: %d %s", resp.Status, resp.Body)
		}
	}
	pullAll()

	// ---- ARM 1: THE RAIL JSON (the deep compare) ----------------------------
	t.Run("the_rail_json", func(t *testing.T) {
		srv := live(http.MethodGet, "/api/rail", nil)
		loc := local(http.MethodGet, "/api/rail")
		if loc.Code != srv.Status || loc.Code != 200 {
			t.Fatalf("status: server %d vs local %d (local body: %.400s)", srv.Status, loc.Code, loc.Body.String())
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Errorf("content-type: local %q", lct)
		}
		var sv, lv any
		if err := json.Unmarshal(srv.Body, &sv); err != nil {
			t.Fatalf("server JSON decode: %v (%.200s)", err, srv.Body)
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("local JSON decode: %v (%.200s)", err, loc.Body.String())
		}
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("body divergence at %s\n  server: %.600s\n  local : %.600s", d, clip(srv.Body), loc.Body.String())
		}
		// The eight mirrored families all answer non-empty (the route's read
		// over the seeded fixture).
		var shape struct {
			Projects     []any `json:"projects"`
			Sparks       []any `json:"sparks"`
			SparkFolders []any `json:"sparkFolders"`
			Folders      []any `json:"folders"`
			Notes        []any `json:"notes"`
			Todos        []any `json:"todos"`
			TodoNames    []any `json:"todoNames"`
			Tasks        []any `json:"tasks"`
			ProjectTasks []any `json:"projectTasks"`
			TodoOrder    []int `json:"todoOrder"`
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &shape); err != nil {
			t.Fatalf("local shape decode: %v", err)
		}
		for name, n := range map[string]int{
			"projects": len(shape.Projects), "sparks": len(shape.Sparks),
			"sparkFolders": len(shape.SparkFolders), "folders": len(shape.Folders),
			"notes": len(shape.Notes), "todos": len(shape.Todos),
			"todoNames": len(shape.TodoNames), "projectTasks": len(shape.ProjectTasks),
		} {
			if n == 0 {
				t.Errorf("the %s family answered empty — the fixture's seed never landed", name)
			}
		}
		if len(shape.Tasks) != 0 {
			t.Errorf("the tasks family must be the honest empty (no client tasks seeded)")
		}
		if len(shape.TodoOrder) != 4 {
			t.Errorf("todoOrder: the parsed quadrant order must carry 4 entries, got %v", shape.TodoOrder)
		}
	})

	// ---- ARM 2: THE TASKS DEGRADATION, PINNED EXPLICITLY ---------------------
	t.Run("the_tasks_degradation", func(t *testing.T) {
		day := time.Now().UTC().AddDate(0, 0, 3).Format("2006-01-02")
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"M9 Diff Client Project","description":"the Coming-up fixture","status":"developing","type":"client"}`)); resp.Status != 201 {
			t.Fatalf("client project create: %d %s", resp.Status, resp.Body)
		}
		var list struct {
			Projects []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(live(http.MethodGet, "/api/projects?sort=recent", nil).Body, &list); err != nil {
			t.Fatalf("projects decode: %v", err)
		}
		clientID := ""
		for _, p := range list.Projects {
			if p.Title == "M9 Diff Client Project" {
				clientID = p.ID
			}
		}
		if clientID == "" {
			t.Fatal("the seeded client project never answered from the list")
		}
		if resp := live(http.MethodPost, "/api/projects/"+clientID+"/tasks", []byte(`{"title":"M9 Diff Client Task","due_date":"`+day+`"}`)); resp.Status != 201 {
			t.Fatalf("client task create: %d %s", resp.Status, resp.Body)
		}

		// M14 (decision 135's close — the degradation arm FLIPPED, the
		// decision-143 twin-fix class): the seeded client task rides the
		// mirror now (the re-pull brings the family's rows); the Coming-up
		// row answers on BOTH sides.
		pullAll()
		var srvShape, locShape struct {
			Tasks []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Due   string `json:"due_date"`
				Pid   string `json:"project_id"`
			} `json:"tasks"`
		}
		if err := json.Unmarshal(live(http.MethodGet, "/api/rail", nil).Body, &srvShape); err != nil {
			t.Fatalf("server rail decode: %v", err)
		}
		if err := json.Unmarshal(local(http.MethodGet, "/api/rail").Body.Bytes(), &locShape); err != nil {
			t.Fatalf("local rail decode: %v", err)
		}
		foundLive, foundLocal := false, false
		for _, task := range srvShape.Tasks {
			if task.Title == "M9 Diff Client Task" {
				foundLive = true
			}
		}
		for _, task := range locShape.Tasks {
			if task.Title == "M9 Diff Client Task" {
				foundLocal = true
			}
		}
		if !foundLive || !foundLocal {
			t.Fatalf("the Coming-up row must answer on BOTH sides (live %v local %v — decision 135's close)", foundLive, foundLocal)
		}
	})

	// ---- ARM 3: THE HEADER LAW (the route's own no-store, no validator) -----
	t.Run("the_header_law", func(t *testing.T) {
		loc := local(http.MethodGet, "/api/rail")
		if cc := loc.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("cache-control: the route's own no-store set, got %q", cc)
		}
		if et := loc.Header().Get("ETag"); et != "" {
			t.Errorf("etag: the bare c.json route carries no validator, got %q", et)
		}
	})

	// ---- ARM 4: THE FALL-THROUGH SHAPE ----------------------------------------
	t.Run("the_htmx_shape_still_owns", func(t *testing.T) {
		// The route has no isHtmx branch (rail.ts serves the JSON regardless
		// of the HX header) — the local arm owns the htmx-shaped request
		// too (the registry's shape-blind gate class).
		req := httptest.NewRequest(http.MethodGet, "/api/rail", nil)
		req.Header.Set("HX-Request", "true")
		if h, ok := reg.Lookup(req); !ok {
			t.Error("the htmx-shaped /api/rail request must own (the route has no isHtmx branch)")
		} else if h == nil {
			t.Error("the htmx-shaped /api/rail handler is nil")
		}
	})
}
