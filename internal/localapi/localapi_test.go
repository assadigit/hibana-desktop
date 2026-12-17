package localapi

// localapi_test.go — the S15 unit battery: the registry's ownership rules,
// the two kanban read handlers over a seeded mirror, the chrome cache
// contract, and the effective-deadline derivation table (the server's S241
// rules, decision 57's read-side half). The DIFFERENTIAL battery against a
// real localnode lives in difftest_kanban_test.go (same package, gated).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/store"
)

// seedMirror builds a warm mirror with one small but shape-complete Kanban
// world: a project (foreign + trashed twins for the scoping arms), a task
// set covering every effective-deadline arm, a sprint pair (one completed),
// tags + links, a category, a dep edge, a strategy — the exact rows the
// handler assertions read back.
func seedMirror(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.TempDir() + "/mirror.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB().ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("seed %q: %v", q[:min(60, len(q))], err)
		}
	}

	// The warm gate's two keys.
	if err := s.SetMirrorUserID(ctx, "u-1"); err != nil {
		t.Fatalf("identity: %v", err)
	}
	if err := s.MarkPulled(ctx); err != nil {
		t.Fatalf("pulled: %v", err)
	}

	exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      progress_percent, archived_state, client_name, due_date, reminders_enabled, folder_id, logo_path,
	      created_at, updated_at, deleted_at, pinned_at, cover_shot_id)
	      VALUES ('p1','u-1','Board One','d','personal','developing',0,'',NULL,NULL,NULL,NULL,0,NULL,NULL,
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z',NULL,NULL,NULL)`)
	// S24: a LIVE SPARK row — the LEAN page's detail arm (the isLiveSpark
	// gate owns ONLY these; p1's project detail keeps decision 66's class).
	exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      progress_percent, archived_state, client_name, due_date, reminders_enabled, folder_id, logo_path,
	      created_at, updated_at, deleted_at, pinned_at, cover_shot_id)
	      VALUES ('sp1','u-1','Spark One','sd','personal','spark',0,'',NULL,NULL,NULL,NULL,0,NULL,NULL,
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z',NULL,NULL,NULL)`)
	// A trashed project: the board read must 404 it (getOwnedProject's
	// deleted_at IS NULL); the list must exclude it.
	exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      created_at, updated_at, deleted_at)
	      VALUES ('p-trash','u-1','Trashed','','personal','developing',0,'',
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z','2026-01-03T00:00:00.000Z')`)
	// A FOREIGN project: the user_id filter's negative (rule 1).
	exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      created_at, updated_at)
	      VALUES ('p-foreign','u-2','Foreign','','personal','developing',0,'',
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z')`)

	// Tasks: every effective-deadline arm.
	exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order,
	      created_at, done_at, start_at, end_at, search_tags, updated_at, due_at, due_origin_at)
	      VALUES ('t1','p1','personal deadline','planned','high',NULL,'s-live',1,
	      '2026-01-01T00:00:00.000Z',NULL,NULL,NULL,'','2026-01-01T00:00:00.000Z',
	      '2026-02-01T00:00:00.000Z','2026-01-15T00:00:00.000Z')`) // personal wins
	exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order,
	      created_at, done_at, start_at, end_at, search_tags, updated_at, due_at, due_origin_at)
	      VALUES ('t2','p1','inherits live sprint','planned','medium',NULL,'s-live',2,
	      '2026-01-01T00:00:00.000Z',NULL,NULL,NULL,'','2026-01-01T00:00:00.000Z',NULL,NULL)`) // sprint arm
	exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order,
	      created_at, done_at, start_at, end_at, search_tags, updated_at, due_at, due_origin_at)
	      VALUES ('t3','p1','completed sprint neutral','planned','low',NULL,'s-done',3,
	      '2026-01-01T00:00:00.000Z',NULL,NULL,NULL,'','2026-01-01T00:00:00.000Z',NULL,NULL)`) // completed → null
	exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order,
	      created_at, done_at, start_at, end_at, search_tags, updated_at, due_at, due_origin_at)
	      VALUES ('t4','p1','dangling sprint','planned','urgent','c1',NULL,0,
	      '2026-01-01T00:00:00.000Z',NULL,NULL,NULL,'','2026-01-01T00:00:00.000Z',NULL,NULL)`) // priority tier 0
	exec(`UPDATE dev_tasks SET sprint_id = 's-gone' WHERE id = 't4'`) // the dangling id (S14 risk note)

	exec(`INSERT INTO strategies (id, project_id, name, description, priority, status, emoji, sort_order,
	      created_at, updated_at)
	      VALUES ('st1','p1','Strategy A','','urgent','active',NULL,0,
	      '2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)

	// Sprints: a live one with a due (origin set), a completed one.
	exec(`INSERT INTO sprints (id, project_id, name, started_at, ended_at, created_at, is_draft, version,
	      description, status, emoji, due_at, due_origin_at, updated_at, strategy_id)
	      VALUES ('s-live','p1','Live','2026-01-01T00:00:00.000Z',NULL,'2026-01-01T00:00:00.000Z',0,'v1',
	      '- [x] one
- [ ] two
- [x] three','active',NULL,
	      '2026-03-01T00:00:00.000Z','2026-01-10T00:00:00.000Z','2026-01-01T00:00:00.000Z','st1')`)
	exec(`INSERT INTO sprints (id, project_id, name, started_at, ended_at, created_at, is_draft, version,
	      description, status, emoji, due_at, due_origin_at, updated_at, strategy_id)
	      VALUES ('s-done','p1','Done','2025-12-01T00:00:00.000Z','2025-12-20T00:00:00.000Z','2025-12-01T00:00:00.000Z',0,'v1',
	      NULL,'completed',NULL,'2026-01-05T00:00:00.000Z',NULL,'2025-12-20T00:00:00.000Z',NULL)`)
	// A legacy NULL-status sprint (the ?? derivation arm).
	exec(`INSERT INTO sprints (id, project_id, name, started_at, ended_at, created_at, is_draft, version,
	      description, status, emoji, due_at, due_origin_at, updated_at, strategy_id)
	      VALUES ('s-legacy','p1','Legacy draft','2026-01-02T00:00:00.000Z',NULL,'2026-01-02T00:00:00.000Z',1,'v1',
	      NULL,NULL,NULL,NULL,NULL,NULL,NULL)`)

	exec(`INSERT INTO tags (id, user_id, name, color, usage_count, created_at)
	      VALUES ('g1','u-1','alpha','#111111',1,'2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO tags (id, user_id, name, color, usage_count, created_at)
	      VALUES ('g2','u-1','beta','#222222',0,'2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO dev_task_tags (task_id, tag_id) VALUES ('t1','g1'), ('t1','g2'), ('t2','g1')`)
	exec(`INSERT INTO project_tags (project_id, tag_id) VALUES ('p1','g1')`)

	exec(`INSERT INTO categories (id, user_id, name, color_fill, color_text, is_archived, created_at)
	      VALUES ('c1','u-1','Cat','#F0CCCC','#682727',0,'2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO project_categories (project_id, category_id) VALUES ('p1','c1')`)

	exec(`INSERT INTO dev_task_deps (blocker_task_id, blocked_task_id, created_at)
	      VALUES ('t1','t2','2026-01-01T00:00:00.000Z')`)

	exec(`INSERT INTO screenshots (id, project_id, github_path, mime_type, caption, created_at, resolved, task_id, bytes, filename)
	      VALUES ('sc1','p1','shots/sc1','image/png','','2026-01-01T00:00:00.000Z',0,'t1',10,'a.png')`)

	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// serveLocal runs one request through the registry (the router's own Lane B
// consult, minus the router — the integration through the real router is
// the differential harness's job).
func serveLocal(t *testing.T, reg *Registry, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	h, ok := reg.Lookup(req)
	if !ok {
		return nil
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func mustLookup(t *testing.T, reg *Registry, method, target string) http.Handler {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	h, ok := reg.Lookup(req)
	if !ok {
		t.Fatalf("Lookup(%s %s) not owned", method, target)
	}
	return h
}

// ---------------------------------------------------------------- the registry

func TestRegistryOwnershipRules(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)

	// Owned: the kanban reads + the chrome paths (once cached) + the S16
	// write surface (GET /api/tags's JSON arm among them — PARITY row 326)
	// + the S17 REST families (the switcher's create, the shelf read —
	// kanban_rest.go's lookupRest).
	for _, target := range []string{
		"/api/projects", "/api/projects?sort=recent", "/api/projects/p1/devboard",
		"/api/projects/p1/devboard?lean=1", "/api/tags",
	} {
		if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, target, nil)); !ok {
			t.Errorf("GET %s: want owned, got not-owned", target)
		}
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodPost, "/api/projects", nil)); !ok {
		t.Error("POST /api/projects: the S17 create is owned (the island's desktop-newproject)")
	}
	// M22 (the mirror-v12 round's data half): the detail payload's JSON read
	// is OWNED on a warm mirror — the loadDetail fold is mirror-carried end to
	// end (links + screenshots + history joined the mirror at v12; the page's
	// htmx fragment arm stays Lane C until the page-embed round).
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects/p1", nil)); !ok {
		t.Error("M22: GET /api/projects/p1 (the detail JSON arm) is owned on a warm mirror (decision 66's fold closed at mirror v12)")
	}
	hxdetail := httptest.NewRequest(http.MethodGet, "/api/projects/p1", nil)
	hxdetail.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxdetail); ok {
		t.Error("M22: the detail's htmx fragment arm rides Lane C until the page-embed round (the S10 law)")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects/p1/archives", nil)); !ok {
		t.Error("GET /api/projects/p1/archives: the S17 shelf read is owned")
	}
	// M5 (G3/D-03): the VALID-q search arm is OWNED on the warm mirror — the
	// offline search answers over the mirrored projects_fts/spark LIKE arms.
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects?q=needle", nil)); !ok {
		t.Error("M5: the search arm is owned on a warm mirror (the offline q fallback)")
	}
	// M26 (the dashboard/projects search round): the palette's 7-group arm is
	// OWNED on the warm mirror — the five v15 FTS vtables answer the route's
	// own SQL over the mirrored rows (PARITY row 505's flip).
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/search?q=needle", nil)); !ok {
		t.Error("M26: GET /api/search is owned on a warm mirror (the v15 FTS family)")
	}
	hxSearch := httptest.NewRequest(http.MethodGet, "/api/search?q=needle", nil)
	hxSearch.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxSearch); ok {
		t.Error("M26: the search route's htmx shape must ride Lane C/D (the S15 law — no bundled page drives the legacy fragment)")
	}
	// Not owned: wrong methods (the server's 405/404 is correct by
	// construction through Lane C), unknown paths, the htmx arm.
	notOwned := []struct{ method, target string }{
		{http.MethodDelete, "/api/projects/p1/devboard"},
		{http.MethodGet, "/api/projects//devboard"},
		{http.MethodGet, "/api/projects/p1/other/devboard"},
	}
	for _, c := range notOwned {
		req := httptest.NewRequest(c.method, c.target, nil)
		if _, ok := reg.Lookup(req); ok {
			t.Errorf("%s %s: want not-owned, got owned", c.method, c.target)
		}
	}
	hx := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	hx.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hx); ok {
		t.Error("the htmx arm must ride Lane C (fragments are web surfaces)")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects?q=needle", nil)); !ok {
		t.Error("the search arm is owned on a warm mirror since M5 (the q fallback; the ownership arm above)")
	}
	// A q that fails the schema (>200 chars) degrades to the DEFAULT arm
	// server-side — which IS owned here.
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects?q="+strings.Repeat("x", 201), nil)); !ok {
		t.Error("an invalid q degrades to the default arm server-side — must stay owned")
	}

	// M6 (Phase 3 Tier 1): the All-tasks view + the archive shelf join the
	// owned surface — the JSON arms, the fragment arms (the bundled pages'
	// OWN surfaces), the 400 arm, and the shelf's Restore write arm. The
	// me cache gates the fragment renders — seeded below (seedMirror has
	// none; the chrome-gated arms need it).
	meJSON := `{"user":{"id":"u-1","language_pref":"en","timezone":"UTC"}}`
	if err := s.PutChrome(context.Background(), "me", "application/json", `W/"m6"`, meJSON); err != nil {
		t.Fatalf("me chrome: %v", err)
	}
	for _, target := range []string{
		"/api/ov-tasks", "/api/ov-tasks?status=idea", "/api/ov-tasks?status=planned",
		"/api/ov-tasks?status=in_progress", "/api/ov-tasks?status=bug",
		"/api/ov-tasks?status=bogus", // the 400 arm is owned (the allowlist is static)
	} {
		if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, target, nil)); !ok {
			t.Errorf("M6: GET %s must be owned (the ov-tasks read)", target)
		}
	}
	hxOv := httptest.NewRequest(http.MethodGet, "/api/ov-tasks?status=planned", nil)
	hxOv.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxOv); !ok {
		t.Error("M6: the ov-tasks FRAGMENT is the bundled tasks page's own surface — owned")
	}
	hxShelf := httptest.NewRequest(http.MethodGet, "/api/projects?archived=1", nil)
	hxShelf.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxShelf); !ok {
		t.Error("M6: the archive shelf fragment (htmx + archived=1) is owned")
	}
	hxRestore := httptest.NewRequest(http.MethodPost, "/api/projects/p1/unarchive?shelf=1", nil)
	hxRestore.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxRestore); !ok {
		t.Error("M6: the shelf's Restore arm (htmx + shelf=1) is owned")
	}
	// M9b (the recorded gate change — the M9 amendment's own shape, never a
	// weakened test): the projects PAGE is now a bundled island document,
	// so the S15 law flips for its own fragment arms — the list's NON-SPARK,
	// NON-ARCHIVED htmx shapes (status/other-view/archived=0) are the bundled
	// page's own surface and OWN at Lane B (lookupProjectsFragment). The
	// toast unarchive arm + the non-GET ov-tasks methods below stay Lane C.
	hxOther := httptest.NewRequest(http.MethodGet, "/api/projects?status=planning", nil)
	hxOther.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxOther); !ok {
		t.Error("M9b: the projects page's own htmx fragment arm (status=planning) is owned — the bundled page drives it")
	}
	hxArch0 := httptest.NewRequest(http.MethodGet, "/api/projects?archived=0", nil)
	hxArch0.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxArch0); !ok {
		t.Error("M9b: archived=0 is the ordinary (non-shelf) list — the bundled page's own arm owns it")
	}
	hxToast := httptest.NewRequest(http.MethodPost, "/api/projects/p1/unarchive", nil)
	hxToast.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxToast); ok {
		t.Error("the toast unarchive arm (no shelf=1) must stay Lane C")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodPost, "/api/ov-tasks", nil)); ok {
		t.Error("POST /api/ov-tasks is not an owned surface (the server's own 404)")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodDelete, "/api/projects/p1/unarchive?shelf=1", nil)); ok {
		t.Error("DELETE unarchive is not the shelf arm")
	}
}

func TestRegistryColdMirrorPassthrough(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/mirror.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	reg := New(s)

	// A cold mirror (no identity, no pull marker) owns nothing — the
	// cold-start passthrough keeps first-run behavior live. The M5 search
	// arm rides the SAME gate (G8): a cold mirror never fabricates an
	// answer — the honest empty list is the WARM-mirror miss's own verdict.
	for _, target := range []string{"/api/projects", "/api/projects?q=needle", "/api/projects/p1/devboard",
		"/api/ov-tasks", "/api/ov-tasks?status=bug", "/api/search?q=needle"} {
		if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, target, nil)); ok {
			t.Errorf("cold mirror: GET %s must fall through to the live server", target)
		}
	}
	// M6: the fragment arms are chrome-gated on top of warm — a cold mirror
	// owns neither shelf.
	hxCold := httptest.NewRequest(http.MethodGet, "/api/projects?archived=1", nil)
	hxCold.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxCold); ok {
		t.Error("cold mirror: the archive shelf fragment must fall through")
	}
	hxOvCold := httptest.NewRequest(http.MethodGet, "/api/ov-tasks?status=planned", nil)
	hxOvCold.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxOvCold); ok {
		t.Error("cold mirror: the ov-tasks fragment must fall through")
	}

	// Identity alone (login landed, pull still in flight) is not enough.
	if err := s.SetMirrorUserID(context.Background(), "u-1"); err != nil {
		t.Fatalf("identity: %v", err)
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects", nil)); ok {
		t.Error("identity without a landed pull must still fall through")
	}

	// The pull marker opens the gate.
	if err := s.MarkPulled(context.Background()); err != nil {
		t.Fatalf("pulled: %v", err)
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/projects", nil)); !ok {
		t.Error("a warm mirror must own the kanban reads")
	}
	// M26: the pull marker opens the search gate too (the warm arm owns).
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/search?q=needle", nil)); !ok {
		t.Error("a warm mirror must own the search arm (M26)")
	}
}

// ---------------------------------------------------------------- the board

func TestDevboardPayloadAndDeadlineDerivation(t *testing.T) {
	reg := New(seedMirror(t))
	rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/devboard")
	if rec == nil {
		t.Fatal("not owned")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var b boardResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("decode: %v", err)
	}

	// The trimmed project header.
	if b.Project.ID != "p1" || b.Project.Title != "Board One" || b.Project.Status != "developing" {
		t.Errorf("project header: %+v", b.Project)
	}

	// Priority-first order (urgent t4 → high t1 → medium t2 → low t3).
	wantOrder := []string{"t4", "t1", "t2", "t3"}
	if len(b.Tasks) != 4 {
		t.Fatalf("tasks: %d", len(b.Tasks))
	}
	for i, want := range wantOrder {
		if b.Tasks[i].ID != want {
			t.Errorf("task order[%d]: got %s want %s", i, b.Tasks[i].ID, want)
		}
	}

	byID := map[string]*taskWire{}
	for i := range b.Tasks {
		byID[b.Tasks[i].ID] = &b.Tasks[i]
	}

	// THE EFFECTIVE-DEADLINE TABLE (S241, decision 57's read half):
	// personal > sprint-inherited-while-not-completed > none.
	if got := byID["t1"]; got.EffectiveDueAt == nil || *got.EffectiveDueAt != "2026-02-01T00:00:00.000Z" ||
		*got.EffectiveDueSource != "task" || *got.EffectiveDueOrigin != "2026-01-15T00:00:00.000Z" {
		t.Errorf("t1 personal arm: %+v", got)
	}
	if got := byID["t2"]; got.EffectiveDueAt == nil || *got.EffectiveDueAt != "2026-03-01T00:00:00.000Z" ||
		*got.EffectiveDueSource != "sprint" || *got.EffectiveDueOrigin != "2026-01-10T00:00:00.000Z" {
		t.Errorf("t2 sprint-inherited arm: %+v", got)
	}
	if got := byID["t3"]; got.EffectiveDueAt != nil || got.EffectiveDueSource != nil || got.EffectiveDueOrigin != nil {
		t.Errorf("t3 completed-sprint neutrality: %+v", got)
	}
	// The DANGLING sprint_id (the S14 risk note): a sprint the mirror no
	// longer holds inherits nothing — the task reads unassigned.
	if got := byID["t4"]; got.SprintID == nil || *got.SprintID != "s-gone" {
		t.Fatalf("t4 must carry the dangling id: %+v", got)
	}
	if got := byID["t4"]; got.EffectiveDueAt != nil || got.EffectiveDueSource != nil {
		t.Errorf("t4 dangling sprint must read unassigned: %+v", got)
	}

	// The tags split + shot_count.
	if got := byID["t1"]; len(got.Tags) != 2 || got.Tags[0] != "g1" || got.Tags[1] != "g2" || got.ShotCount != 1 {
		t.Errorf("t1 tags/shot: %+v", got)
	}
	if got := byID["t2"]; len(got.Tags) != 1 || got.Tags[0] != "g1" || got.ShotCount != 0 {
		t.Errorf("t2 tags/shot: %+v", got)
	}

	// Sprints ordered by started_at (s-done Dec 1 first, then s-live, s-legacy).
	if len(b.Sprints) != 3 || b.Sprints[0].ID != "s-done" || b.Sprints[1].ID != "s-live" || b.Sprints[2].ID != "s-legacy" {
		t.Errorf("sprint order: %+v", b.Sprints)
	}

	// The full tag library, name-ordered.
	if len(b.Tags) != 2 || b.Tags[0].Name != "alpha" || b.Tags[1].Name != "beta" {
		t.Errorf("tags: %+v", b.Tags)
	}

	// The flat joins — name-ordered (alpha before beta).
	if len(b.TaskTags) != 3 || b.TaskTags[0].TaskID != "t1" || b.TaskTags[0].Name != "alpha" ||
		b.TaskTags[1].TaskID != "t2" || b.TaskTags[2].TaskID != "t1" || b.TaskTags[2].Name != "beta" {
		t.Errorf("task_tags: %+v", b.TaskTags)
	}
	if len(b.TaskDeps) != 1 || b.TaskDeps[0].BlockerTaskID != "t1" || b.TaskDeps[0].BlockedTaskID != "t2" {
		t.Errorf("task_deps: %+v", b.TaskDeps)
	}

	// The categories pool with the derived enabled.
	if len(b.Categories) != 1 || b.Categories[0].ID != "c1" || b.Categories[0].Enabled != 1 {
		t.Errorf("categories: %+v", b.Categories)
	}

	// Strategies, priority-first.
	if len(b.Strategies) != 1 || b.Strategies[0].ID != "st1" {
		t.Errorf("strategies: %+v", b.Strategies)
	}

	// The validator + cache headers.
	if et := rec.Header().Get("ETag"); !strings.HasPrefix(et, `W/"`) {
		t.Errorf("ETag grammar: %q", et)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("Cache-Control: %q", cc)
	}
}

func TestDevboardLeanAndErrors(t *testing.T) {
	reg := New(seedMirror(t))

	// lean: description omitted, doc_checked added (the ☑ grammar: two
	// checked lines in s-live's description).
	rec := serveLocal(t, reg, http.MethodGet, "/api/projects/p1/devboard?lean=1")
	if rec == nil {
		t.Fatal("not owned")
	}
	var b boardResponseLean
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(b.Sprints) != 3 {
		t.Fatalf("lean sprints: %d", len(b.Sprints))
	}
	for _, s := range b.Sprints {
		raw, _ := json.Marshal(s)
		if strings.Contains(string(raw), "description") {
			t.Errorf("lean sprint still carries description: %s", raw)
		}
	}
	var live *sprintLeanWire
	for i := range b.Sprints {
		if b.Sprints[i].ID == "s-live" {
			live = &b.Sprints[i]
		}
	}
	if live == nil || live.DocChecked != 2 {
		t.Errorf("doc_checked: %+v", live)
	}

	// 404s: unknown, foreign and trashed projects are all not_found.
	for _, id := range []string{"p-nope", "p-foreign", "p-trash"} {
		rec := serveLocal(t, reg, http.MethodGet, "/api/projects/"+id+"/devboard")
		if rec == nil {
			t.Fatalf("%s: not owned", id)
		}
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"not_found"`) {
			t.Errorf("%s: got %d %s", id, rec.Code, rec.Body.String())
		}
	}
}

// ---------------------------------------------------------------- the list

func TestProjectsListArms(t *testing.T) {
	reg := New(seedMirror(t))

	get := func(target string) projectsListResponse {
		t.Helper()
		rec := serveLocal(t, reg, http.MethodGet, target)
		if rec == nil {
			t.Fatalf("GET %s not owned", target)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", target, rec.Code, rec.Body.String())
		}
		var out projectsListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode %s: %v", target, err)
		}
		return out
	}

	// The default arm: live, non-spark rows, stage order; every row carries
	// the tags array (never null).
	got := get("/api/projects")
	if len(got.Projects) != 1 || got.Projects[0].ID != "p1" {
		t.Fatalf("default arm: %+v", got.Projects)
	}
	if got.Projects[0].Tags == nil || len(got.Projects[0].Tags) != 1 || got.Projects[0].Tags[0].ID != "g1" {
		t.Errorf("tags array: %+v", got.Projects[0].Tags)
	}

	// The switcher's arm: sort=recent — same rows here (one live project).
	if got := get("/api/projects?sort=recent"); len(got.Projects) != 1 || got.Projects[0].ID != "p1" {
		t.Errorf("recent arm: %+v", got.Projects)
	}

	// The spark shelf: exactly the one live spark (sp1 — the S24 fixture);
	// the foreign/trashed rows must never leak.
	if got := get("/api/projects?status=spark"); len(got.Projects) != 1 || got.Projects[0].ID != "sp1" {
		t.Errorf("spark arm: %+v", got.Projects)
	}

	// The archive shelf.
	if got := get("/api/projects?archived=1"); len(got.Projects) != 0 {
		t.Errorf("archive arm: %+v", got.Projects)
	}

	// The tag filter.
	if got := get("/api/projects?tag=11111111-4111-4111-8111-111111111111"); len(got.Projects) != 0 {
		t.Errorf("tag miss arm: %+v", got.Projects)
	}

	// Degrade arms: bad sort/status values fail the whole parse server-side
	// → the DEFAULT arm answers (not an error).
	if got := get("/api/projects?sort=banana"); len(got.Projects) != 1 {
		t.Errorf("bad sort degrades to default: %+v", got.Projects)
	}
	if got := get("/api/projects?status=banana&view=grid"); len(got.Projects) != 1 {
		t.Errorf("bad status degrades to default: %+v", got.Projects)
	}
	// The legacy vocab maps forward (pending → planning).
	if got := get("/api/projects?status=pending"); len(got.Projects) != 0 {
		t.Errorf("legacy status maps to planning: %+v", got.Projects)
	}

	// M5 (G3/D-03): the search arms — the web's own semantics over the
	// mirrored rows (the FTS phrase match rides the v8-mirrored projects_fts;
	// the spark arm is the S161 LIKE family with the S24 links degradation).
	// The FTS title phrase finds the live project; the trashed row never
	// matches (deleted_at is a cond, not an index fact).
	if got := get("/api/projects?q=Board%20One"); len(got.Projects) != 1 || got.Projects[0].ID != "p1" {
		t.Errorf("the FTS title phrase finds p1: %+v", got.Projects)
	}
	// The phrase is ORDER-sensitive — the reversed tokens never match (FTS5's
	// own grammar, pinned in the store's v8 battery too).
	if got := get("/api/projects?q=One%20Board"); len(got.Projects) != 0 {
		t.Errorf("the reversed phrase never matches: %+v", got.Projects)
	}
	// A search without a status keeps the DEFAULT arm's spark exclusion
	// (index.ts:130-135): sp1's description token would match, but sparks live
	// on their own shelf — a non-spark search never returns them.
	if got := get("/api/projects?q=sd"); len(got.Projects) != 0 {
		t.Errorf("the non-spark search excludes the spark row (the shelf law): %+v", got.Projects)
	}
	// The honest EMPTY list on a miss — never an error, never a fabrication.
	if got := get("/api/projects?q=zz%20no%20such%20phrase"); len(got.Projects) != 0 {
		t.Errorf("the miss answers the honest empty list: %+v", got.Projects)
	}
	// The spark LIKE arm: the spark search finds sp1 by its title fragment,
	// with the spark status scoping intact (p1 is never returned here).
	if got := get("/api/projects?status=spark&q=Spark%20One"); len(got.Projects) != 1 || got.Projects[0].ID != "sp1" {
		t.Errorf("the spark LIKE arm finds sp1: %+v", got.Projects)
	}
	if got := get("/api/projects?status=spark&q=Board"); len(got.Projects) != 0 {
		t.Errorf("the spark arm is scoped to sparks (the developing row never matches): %+v", got.Projects)
	}
}

// ---------------------------------------------------------------- the chrome

func TestChromeCacheServe(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)
	ctx := context.Background()

	// Not owned before the first capture.
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/nav", nil)); ok {
		t.Fatal("chrome must be unowned before the first capture")
	}

	// A capture (the sync round's refresh writes these rows).
	if err := s.PutChrome(ctx, "nav", "text/html; charset=utf-8", "", "<nav>the rail</nav>"); err != nil {
		t.Fatalf("put nav: %v", err)
	}
	if err := s.PutChrome(ctx, "me", "application/json", `W/"abc"`, `{"user":{"id":"u-1"}}`); err != nil {
		t.Fatalf("put me: %v", err)
	}

	rec := serveLocal(t, reg, http.MethodGet, "/api/nav")
	if rec == nil {
		t.Fatal("nav not owned after capture")
	}
	if rec.Code != http.StatusOK || rec.Body.String() != "<nav>the rail</nav>" {
		t.Errorf("nav body: %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("nav content-type: %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("nav cache-control: %q", cc)
	}

	rec = serveLocal(t, reg, http.MethodGet, "/api/auth/me")
	if rec == nil {
		t.Fatal("me not owned after capture")
	}
	if rec.Body.String() != `{"user":{"id":"u-1"}}` {
		t.Errorf("me body: %q", rec.Body.String())
	}
	if et := rec.Header().Get("ETag"); et != `W/"abc"` {
		t.Errorf("me etag: %q", et)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("me cache-control: %q", cc)
	}

	// notifications stays unowned (never captured) — Lane C answers.
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/notifications", nil)); ok {
		t.Error("notifications must be unowned until captured")
	}
}

// ------------------------------------------------- the validators' grammar

func TestUUIDValidatorVariantNibble(t *testing.T) {
	// RECON §15.3: zod's uuid enforces the RFC 4122 VARIANT nibble —
	// …-4111-4111-… is shape-valid but variant-invalid.
	for _, ok := range []string{
		"11111111-4111-4111-8111-111111111111",
		"11111111-4111-4111-9111-111111111111",
		"11111111-4111-4111-a111-111111111111",
		"11111111-4111-4111-b111-111111111111",
	} {
		if !uuidOK(ok) {
			t.Errorf("uuidOK(%s): want true", ok)
		}
	}
	for _, bad := range []string{
		"11111111-4111-4111-4111-111111111111", // variant nibble 4
		"11111111411141118111111111111111",     // no dashes
		"11111111-4111-4111-8111-11111111111",  // short tail
		"1111111g-4111-4111-8111-111111111111", // non-hex
	} {
		if uuidOK(bad) {
			t.Errorf("uuidOK(%s): want false", bad)
		}
	}
}

func TestSprintDocCheckedGrammar(t *testing.T) {
	d := "- [x] done\nplain\n- [x] also\n- [ ] not\n  - [x] indented (not a line start)"
	if got := sprintDocCheckedCount(&d); got != 2 {
		t.Errorf("doc_checked: got %d want 2", got)
	}
	if got := sprintDocCheckedCount(nil); got != 0 {
		t.Errorf("nil description: got %d", got)
	}
}

func TestSprintStatusOfLegacyPair(t *testing.T) {
	// The ?? coalescing: only a NULL status falls to the legacy pair.
	if got := sprintStatusOf(nil, 1, nil); got != "planned" {
		t.Errorf("legacy draft: %s", got)
	}
	if got := sprintStatusOf(nil, 0, strPtr("2026-01-01T00:00:00.000Z")); got != "completed" {
		t.Errorf("legacy ended: %s", got)
	}
	if got := sprintStatusOf(nil, 0, nil); got != "active" {
		t.Errorf("legacy active: %s", got)
	}
	if got := sprintStatusOf(strPtr("paused"), 0, nil); got != "paused" {
		t.Errorf("status column wins: %s", got)
	}
	// An empty-string status is a VALUE (?? is nullish-coalescing): it
	// returns "" — which is != 'completed' and so still inherits.
	if got := sprintStatusOf(strPtr(""), 1, nil); got != "" {
		t.Errorf("empty status: %q", got)
	}
}

func TestWeakETagGrammar(t *testing.T) {
	// The FNV-1a-over-UTF-16 recipe must match the server's etag() for the
	// same body — pinned here on a Persian-carrying body (the astral/surrogate
	// path) and a plain ASCII one.
	for _, body := range []string{"hello", "سلام دنیا", "🚀 launch"} {
		if et := weakETag(body); !strings.HasPrefix(et, `W/"`) || !strings.HasSuffix(et, `"`) {
			t.Errorf("grammar on %q: %s", body, et)
		}
	}
	// Known vectors, cross-computed against the server's own fnv1a
	// (src/lib/http.ts's etag recipe, run on Node): the same bytes in,
	// the same validator out — the ALGORITHM is the contract.
	if et := weakETag("hello"); et != `W/"m3bicr"` {
		t.Errorf("fnv1a(hello): %s", et)
	}
	if et := weakETag("سلام دنیا"); et != `W/"zw7bvq"` {
		t.Errorf("fnv1a(persian): %s", et)
	}
	if et := weakETag("🚀 launch"); et != `W/"1ja0d4b"` {
		t.Errorf("fnv1a(astral): %s", et)
	}
}

// TestM7RegistryGates pins the M7 ownership gates at the unit level (no
// localnode): a COLD mirror declines every M7 arm (the G8 passthrough),
// and the dashboard's htmx fragment arm declines even warm (the S15
// web-page-surface law — the fragment stays Lane C, decision 134).
func TestM7RegistryGates(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/m7-gates.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	reg := New(s)

	// COLD: every M7 arm declines (the G8 passthrough — a cold mirror never
	// fabricates an answer), the htmx fragment arm included.
	declines := []struct {
		name   string
		method string
		path   string
		htmx   bool
	}{
		{"cold /api/dashboard", http.MethodGet, "/api/dashboard", false},
		{"cold /api/dashboard/resume-seed", http.MethodGet, "/api/dashboard/resume-seed", false},
		{"cold /api/calendar", http.MethodGet, "/api/calendar", false},
		{"cold /api/export/calendar.ics", http.MethodGet, "/api/export/calendar.ics", false},
		{"cold /api/dashboard htmx", http.MethodGet, "/api/dashboard", true},
		{"cold /api/rail", http.MethodGet, "/api/rail", false}, // M9: the rail read model
	}
	for _, d := range declines {
		req := httptest.NewRequest(d.method, d.path, nil)
		if d.htmx {
			req.Header.Set("HX-Request", "true")
		}
		if h, ok := reg.Lookup(req); ok {
			t.Errorf("[%s] a cold mirror must decline (G8) — got %T", d.name, h)
		}
	}

	// WARM (the pull marker opens the gate): the JSON arms own, the fragment
	// arm still declines, /api/rail stays Lane C (decision 135), and the ICS
	// arm owns only once the canonical origin is wired (SetBaseURL).
	ctx := context.Background()
	if err := s.SetMirrorUserID(ctx, "u-1"); err != nil {
		t.Fatalf("identity: %v", err)
	}
	if err := s.MarkPulled(ctx); err != nil {
		t.Fatalf("pulled: %v", err)
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)); !ok {
		t.Error("warm: GET /api/dashboard must be owned (the JSON arm)")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/dashboard/resume-seed", nil)); !ok {
		t.Error("warm: GET /api/dashboard/resume-seed must be owned")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/calendar", nil)); !ok {
		t.Error("warm: GET /api/calendar must be owned")
	}
	hxWarm := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	hxWarm.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxWarm); ok {
		t.Error("warm: the dashboard htmx fragment arm must stay Lane C (the S15 law, decision 134)")
	}
	// M9 (the chrome restoration): /api/rail is OWNED warm — nav.js's rail panel
	// (the restored chrome's consumer) reads the nine lists through this arm;
	// M14 (decision 135's close): the Coming-up client-tasks list rides the
	// mirror v9 + the me-cache's tz window (the gate's own me condition —
	// the fragment arms' pattern; the login round captures the trio in the
	// real app, and the warm fixture below seeds the same state).
	s.PutChrome(ctx, "me", "application/json", "", `{"user":{"id":"u-1","language_pref":"en","timezone":"UTC"}}`)
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/rail", nil)); !ok {
		t.Error("warm: GET /api/rail must be owned (M9 + M14 — the rail read model; the chrome restoration)")
	}
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/export/calendar.ics", nil)); ok {
		t.Error("warm: the ICS arm without a wired base URL must decline (the honest pass-through)")
	}
	reg.SetBaseURL("http://127.0.0.1:9")
	if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/export/calendar.ics", nil)); !ok {
		t.Error("warm + SetBaseURL: the ICS export must be owned")
	}
}
