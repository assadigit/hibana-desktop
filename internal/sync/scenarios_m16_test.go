package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// scenarios_m16_test.go — THE M16 SCENARIO BATTERY (the reports/hurdles round,
// the desktop half — the M13 shape). The same opt-in gate as the S13/S14/M13
// batteries (HIBANA_S13_SCENARIOS + HIBANA_S13_SRC — the desktop.yml
// sync-scenarios lane sets both), the same boot: the REAL hibana-source at
// SYNC_REF through the localnode, the same §14.3 assertion rule — server state
// read back through the real API, never the local mirror alone.
//
// The slice (the round's exit checks, proven live):
//
//	seven-scope pull   PullAll over the SEVEN scopes (reports appended LAST)
//	                   lands the whole reports family from a first-pull cold
//	                   mirror; every scope watermarked; the mirror's rows EQUAL
//	                   the served pages column for column (the localnode
//	                   differential); the absent-scope answer names all seven
//	                   families' collections (the LIVE drift gate — hurdles +
//	                   backlog_docs ride the whole-world answer).
//	stamps             PATCH (solve) moves a hurdle's updated_at past the
//	                   watermark; the next pull serves the moved row and the
//	                   mirror's stamp equals the served one (the delta's key
//	                   — 0077's whole point); solved_at lands.
//	tombstones         the hurdle DELETE's tombstone rides a SIX-SCOPE page
//	                   verbatim (NOT scope-filtered — SYNC.md §4's law; even
//	                   a pre-M16 desktop's pull already received it) and the
//	                   seven-scope PullAll APPLIES it; the backlog_doc twin.
//	trash              a soft-deleted (trashed) project's reports family
//	                   STAYS mirrored (the recorded design: the rows ride
//	                   until the project's own tombstone removes them).
//	omission           the reports scope is delta-only: a second pull with
//	                   nothing moved applies/304s ZERO reports rows and NEVER
//	                   wipes the mirrored set (an absent collection = no
//	                   change, never "empty set").
func TestM16ReportsMirrorScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M16 sync scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- boot the real server + the fault proxy (the S13 harness's own) ---
	up := &s13Upstream{
		t:         t,
		src:       src,
		repoRoot:  s13RepoRoot(t),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
		port:      0,
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("proxy port: %v", err)
	}
	proxyPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	t.Logf("localnode up: %s (db %s, fixture project %s)", st.Base, st.DbPath, st.Ids.KanbanProjectID)

	fault := newS13Fault(st.Base)
	proxy := httptest.NewUnstartedServer(fault.handler())
	proxy.Listener = mustListen(t, proxyPort)
	proxy.Start()
	t.Cleanup(proxy.Close)

	newEngine := func() (*Engine, *store.Store) {
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		t.Cleanup(func() { mirror.Close() })
		e := New(c, mirror)
		e.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		return e, mirror
	}

	// secondClient: the "another client" — a REAL api.Client logged in as the
	// same fixture user, talking DIRECTLY to the server (its writes are the
	// server-side truth the scenarios race against; the S14 shape).
	secondClient := func() *api.Client {
		c, err := api.New(st.Base)
		if err != nil {
			t.Fatalf("second api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("second login: %v", err)
		}
		return c
	}

	// mustCall asserts a real-API call answered 2xx (the §14.3 rule: every
	// write goes through the real API).
	mustCall := func(c *api.Client, method, path string, body []byte) *api.Response {
		t.Helper()
		resp, err := c.Request(ctx, method, path, body)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("%s %s: status %d body %s", method, path, resp.Status, string(resp.Body))
		}
		return resp
	}

	// createReportsWorld seeds a fresh reports family server-side through the
	// real API and returns the ids: a project (client-supplied id), TWO
	// hurdles (the composer's two-line batch — the batched INSERT tx the M16
	// source round stamps), and one backlog doc.
	createReportsWorld := func(c *api.Client, n int) (project, hurdleA, hurdleB, doc string) {
		t.Helper()
		tag := fmt.Sprintf("w%d", n)
		project = fmt.Sprintf("dddddddd-dddd-4ddd-8ddd-dddddddd%04d", n*1000+101)
		mustCall(c, http.MethodPost, "/api/projects", []byte(mustJSON(t, map[string]any{
			"id": project, "title": "M16 " + tag + " reports project", "type": "personal", "status": "developing",
		})))
		resp := mustCall(c, http.MethodPost, "/api/projects/"+project+"/hurdles", []byte(mustJSON(t, map[string]any{
			"text": "M16 " + tag + " blocker one\nM16 " + tag + " blocker two",
		})))
		var created struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal(resp.Body, &created); err != nil || len(created.IDs) != 2 {
			t.Fatalf("the hurdles composer must return two ids: %s (%v)", string(resp.Body), err)
		}
		hurdleA, hurdleB = created.IDs[0], created.IDs[1]
		resp = mustCall(c, http.MethodPost, "/api/projects/"+project+"/backlog/docs", []byte(mustJSON(t, map[string]any{
			"title": "M16 " + tag + " plan doc", "content": "the plan body",
		})))
		var docCreated struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &docCreated); err != nil || docCreated.ID == "" {
			t.Fatalf("the backlog doc create must return its id: %s (%v)", string(resp.Body), err)
		}
		doc = docCreated.ID
		return project, hurdleA, hurdleB, doc
	}

	// mirrorHurdle reads one mirrored hurdle's SERVED columns (the allow-list's
	// exact set — the differential's mirror side).
	mirrorHurdle := func(mirror *store.Store, id string) (map[string]string, bool) {
		t.Helper()
		var row struct {
			ID        string
			ProjectID string
			Text      string
			Status    string
			SortOrder int64
			CreatedAt string
			SolvedAt  *string
			UpdatedAt *string
		}
		err := mirror.RawQueryRow(ctx,
			`SELECT id, project_id, text, status, sort_order, created_at, solved_at, updated_at FROM hurdles WHERE id = ?`,
			[]any{id}, &row.ID, &row.ProjectID, &row.Text, &row.Status, &row.SortOrder, &row.CreatedAt, &row.SolvedAt, &row.UpdatedAt)
		if err != nil {
			return nil, false
		}
		out := map[string]string{"id": row.ID, "project_id": row.ProjectID, "text": row.Text,
			"status": row.Status, "sort_order": fmt.Sprint(row.SortOrder), "created_at": row.CreatedAt}
		if row.SolvedAt != nil {
			out["solved_at"] = *row.SolvedAt
		}
		if row.UpdatedAt != nil {
			out["updated_at"] = *row.UpdatedAt
		}
		return out, true
	}
	mirrorBacklogDoc := func(mirror *store.Store, id string) (map[string]string, bool) {
		t.Helper()
		var row struct {
			ID        string
			ProjectID string
			Title     string
			Content   string
			CreatedAt string
			UpdatedAt string
		}
		err := mirror.RawQueryRow(ctx,
			`SELECT id, project_id, title, content, created_at, updated_at FROM backlog_docs WHERE id = ?`,
			[]any{id}, &row.ID, &row.ProjectID, &row.Title, &row.Content, &row.CreatedAt, &row.UpdatedAt)
		if err != nil {
			return nil, false
		}
		return map[string]string{"id": row.ID, "project_id": row.ProjectID, "title": row.Title,
			"content": row.Content, "created_at": row.CreatedAt, "updated_at": row.UpdatedAt}, true
	}

	// servedReportsRows fetches the RAW reports-scope pages from the real
	// server (RequestFresh — a verification read never rides the ETag store)
	// and returns the served rows per collection (the differential's server
	// side).
	servedReportsRows := func(e *Engine, since string) (hurdles, docs []map[string]any) {
		t.Helper()
		path := "/api/sync/changes?scope=reports"
		if since != "" {
			path += "&since=" + since
		}
		for {
			resp, err := e.client.RequestFresh(ctx, http.MethodGet, path, nil)
			if err != nil {
				t.Fatalf("raw reports page: %v", err)
			}
			var page struct {
				Upserts    map[string][]map[string]any `json:"upserts"`
				NextCursor *string                     `json:"next_cursor"`
			}
			if err := json.Unmarshal(resp.Body, &page); err != nil {
				t.Fatalf("raw reports page decode: %v", err)
			}
			hurdles = append(hurdles, page.Upserts["hurdles"]...)
			docs = append(docs, page.Upserts["backlog_docs"]...)
			if page.NextCursor == nil || *page.NextCursor == "" {
				return hurdles, docs
			}
			path = "/api/sync/changes?scope=reports&cursor=" + *page.NextCursor
		}
	}

	// =========================================================================
	// SCENARIO M16-1 — the seven-scope full pull + the localnode differential +
	// the live seven-family drift gate.
	// =========================================================================
	t.Run("scenario_m16_1_seven_scope_pull_and_differential", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, hurdleA, _, doc := createReportsWorld(w, 1)

		// THE LIVE DRIFT GATE: the absent-scope pull answers with the WHOLE
		// seven-scope vocabulary's collection set — the reports families ride
		// the whole-world answer (the M16 web half's own live-verify shape:
		// hurdles + backlog_docs serve alongside the whole-table families).
		// A server that did not ship the seventh scope fails HERE — and the
		// explicit PullAll below would 400 louder. (The clients-scope families
		// ride their OWN battery's gate — the M13 arm with its seeded client
		// world; the omission law means an empty delta family is an absent
		// key, so this fixture's empty client set cannot gate on `tasks`.)
		resp, err := w.Request(ctx, http.MethodGet, "/api/sync/changes", nil)
		if err != nil {
			t.Fatalf("absent-scope probe: %v", err)
		}
		var head struct {
			Upserts map[string][]map[string]any `json:"upserts"`
		}
		if err := json.Unmarshal(resp.Body, &head); err != nil {
			t.Fatalf("absent-scope decode: %v", err)
		}
		for _, family := range []string{"projects", "dev_tasks", "hurdles", "backlog_docs"} {
			if _, ok := head.Upserts[family]; !ok {
				t.Fatalf("the absent-scope answer is missing the %s family (the vocabulary drifted): %v", family, head.Upserts)
			}
		}

		// THE SEVEN-SCOPE PULL: a cold mirror, PullAll, every scope applies;
		// reports walks LAST (the server's canonical order — the M16 rung of
		// decision 149b's ladder).
		e, mirror := newEngine()
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull errors: %v", errs)
		}
		if len(pulls) != 11 {
			t.Fatalf("PullAll walked %d scopes, want 11 (canvas then detail then scratch + linkdump appended LAST — the M17/M22/twin-port rungs)", len(pulls))
		}
		for _, p := range pulls {
			if !p.Applied {
				t.Fatalf("scope %s did not apply: %+v", p.Scope, p)
			}
			row, ok, _ := mirror.GetSyncState(ctx, p.Scope)
			if !ok || row.Cursor == nil || *row.Cursor == "" {
				t.Fatalf("scope %s has no watermark after the first pull: %+v", p.Scope, row)
			}
		}
		// M17 amendment (the recorded ladder-growth class, amended again by the
		// twin port): the ladder's tail — linkdump LAST, then scratch, then
		// detail, then canvas, the pre-M17 order verbatim beneath it.
		if pulls[len(pulls)-1].Scope != "linkdump" {
			t.Fatalf("linkdump must walk LAST (the twin port's rung of decision 149b's ladder), got %+v", pulls)
		}
		if pulls[len(pulls)-2].Scope != "scratch" {
			t.Fatalf("scratch must walk second-from-last (the twin port's rung), got %+v", pulls)
		}
		if pulls[len(pulls)-3].Scope != "detail" {
			t.Fatalf("detail must walk third-from-last (the M22 rung of decision 149b's ladder), got %+v", pulls)
		}
		if pulls[len(pulls)-4].Scope != "canvas" {
			t.Fatalf("canvas must walk fourth-from-last (the server's canonical order — decision 149b's M17 rung), got %+v", pulls)
		}

		// The mirror holds the family, with the served columns verbatim.
		got, ok := mirrorHurdle(mirror, hurdleA)
		if !ok || got["text"] != "M16 w1 blocker one" || got["status"] != "open" {
			t.Fatalf("the mirrored hurdle A = %+v (ok %v)", got, ok)
		}
		if got["updated_at"] == "" || got["updated_at"] != got["created_at"] {
			t.Fatalf("the composer's birth stamp must equal created_at (the M16 seam): %+v", got)
		}
		gotDoc, ok := mirrorBacklogDoc(mirror, doc)
		if !ok || gotDoc["title"] != "M16 w1 plan doc" || gotDoc["updated_at"] == "" {
			t.Fatalf("the mirrored backlog doc = %+v (ok %v)", gotDoc, ok)
		}

		// THE LOCALNODE DIFFERENTIAL: the served pages' rows == the mirror's
		// rows, column for column (the exit check's own shape).
		servedHurdles, servedDocs := servedReportsRows(e, "")
		if len(servedHurdles) < 2 || len(servedDocs) < 1 {
			t.Fatalf("the served pages must carry the world: %d hurdles, %d docs", len(servedHurdles), len(servedDocs))
		}
		for _, served := range servedHurdles {
			id, _ := served["id"].(string)
			if id == "" {
				continue
			}
			m, ok := mirrorHurdle(mirror, id)
			if !ok {
				t.Fatalf("a served hurdle is missing from the mirror: %s", id)
			}
			for _, col := range []string{"id", "project_id", "text", "status", "created_at"} {
				want := fmt.Sprint(served[col])
				if m[col] != want {
					t.Fatalf("hurdle %s column %s: mirror %q != served %q", id, col, m[col], want)
				}
			}
			if s, ok := served["sort_order"].(float64); ok && m["sort_order"] != fmt.Sprint(int64(s)) {
				t.Fatalf("hurdle %s sort_order: mirror %s != served %v", id, m["sort_order"], s)
			}
		}
		for _, served := range servedDocs {
			id, _ := served["id"].(string)
			if id == "" {
				continue
			}
			m, ok := mirrorBacklogDoc(mirror, id)
			if !ok {
				t.Fatalf("a served doc is missing from the mirror: %s", id)
			}
			for _, col := range []string{"id", "project_id", "title", "created_at", "updated_at"} {
				want := fmt.Sprint(served[col])
				if m[col] != want {
					t.Fatalf("doc %s column %s: mirror %q != served %q", id, col, m[col], want)
				}
			}
		}

		// ZERO ORPHANS: no mirrored hurdle/doc rides outside the user's own
		// projects (the JOIN scoping is the server's; the mirror just holds
		// what it was served — the belt proves it).
		var orphans int
		if err := mirror.RawQueryRow(ctx,
			`SELECT COUNT(*) FROM hurdles WHERE project_id NOT IN (SELECT id FROM projects)`, nil, &orphans); err != nil || orphans != 0 {
			t.Fatalf("orphan hurdles outside the user's projects: %d (err %v)", orphans, err)
		}
		_ = project
	})

	// =========================================================================
	// SCENARIO M16-2 — the stamps: PATCH (solve) moves updated_at past the
	// watermark; the next pull serves exactly the moved row.
	// =========================================================================
	t.Run("scenario_m16_2_stamps_move_and_land", func(t *testing.T) {
		fault.release()
		w := secondClient()
		_, hurdleA, _, _ := createReportsWorld(w, 2)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		// Clear the client-side 5-second overlap window BEFORE the mutation so
		// the since-cut verdict is deterministic (the M13 scenario-2 lesson).
		time.Sleep(5500 * time.Millisecond)

		before, _ := mirrorHurdle(mirror, hurdleA)
		// The SOLVE — the M16 source round's PATCH seam stamps the row (the
		// 0061 'task edits only bumped the project' era ends).
		mustCall(w, http.MethodPatch, "/api/hurdles/"+hurdleA, []byte(mustJSON(t, map[string]any{"status": "solved"})))

		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		_ = pulls
		after, ok := mirrorHurdle(mirror, hurdleA)
		if !ok {
			t.Fatal("the solved hurdle must stay mirrored")
		}
		if after["status"] != "solved" || after["solved_at"] == "" {
			t.Fatalf("the solve must land: %+v", after)
		}
		if before != nil && after["updated_at"] <= before["updated_at"] {
			t.Fatalf("the stamp must move past the pre-patch moment: before %s after %s", before["updated_at"], after["updated_at"])
		}
		// The mirror's stamp EQUALS the served one (the differential's stamp
		// arm — the delta's own key).
		servedHurdles, _ := servedReportsRows(e, "")
		var servedStamp string
		for _, h := range servedHurdles {
			if id, _ := h["id"].(string); id == hurdleA {
				servedStamp, _ = h["updated_at"].(string)
			}
		}
		if servedStamp == "" || servedStamp != after["updated_at"] {
			t.Fatalf("the mirror's stamp must equal the served one: mirror %q served %q", after["updated_at"], servedStamp)
		}
	})

	// =========================================================================
	// SCENARIO M16-3 — the tombstone wire-proof: the hurdle DELETE's tombstone
	// rides a SIX-SCOPE page verbatim (NOT scope-filtered) and the seven-scope
	// PullAll APPLIES it; the backlog_doc twin.
	// =========================================================================
	t.Run("scenario_m16_3_tombstones_not_scope_filtered_and_applied", func(t *testing.T) {
		fault.release()
		w := secondClient()
		_, hurdleA, _, doc := createReportsWorld(w, 3)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		// The raw SIX-scope pull (the PRE-M16 vocabulary verbatim — the
		// decision-149b contract's own wire) must serve the reports family's
		// tombstones anyway: tombstones are not scope-filtered.
		mustCall(w, http.MethodDelete, "/api/hurdles/"+hurdleA, nil)
		mustCall(w, http.MethodDelete, "/api/backlog/docs/"+doc, nil)
		sixPath := "/api/sync/changes?scope=projects,kanban,todo,notes,ideas,clients"
		resp, err := e.client.RequestFresh(ctx, http.MethodGet, sixPath, nil)
		if err != nil {
			t.Fatalf("six-scope probe: %v", err)
		}
		var page struct {
			Tombstones []struct {
				Entity    string `json:"entity"`
				EntityID  string `json:"entity_id"`
				DeletedAt string `json:"deleted_at"`
			} `json:"tombstones"`
			NextCursor *string `json:"next_cursor"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			t.Fatalf("six-scope decode: %v", err)
		}
		sawHurdle, sawDoc := false, false
		for _, tb := range page.Tombstones {
			if tb.Entity == "hurdle" && tb.EntityID == hurdleA {
				sawHurdle = true
			}
			if tb.Entity == "backlog_doc" && tb.EntityID == doc {
				sawDoc = true
			}
		}
		if !sawHurdle {
			t.Fatalf("the hurdle tombstone must ride the SIX-scope page (not scope-filtered): %+v", page.Tombstones)
		}
		if !sawDoc {
			t.Fatalf("the backlog_doc tombstone must ride the SIX-scope page (not scope-filtered): %+v", page.Tombstones)
		}

		// The seven-scope PullAll APPLIES both (the M16 flip's live proof).
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		if _, ok := mirrorHurdle(mirror, hurdleA); ok {
			t.Fatal("the tombstoned hurdle must leave the mirror")
		}
		if _, ok := mirrorBacklogDoc(mirror, doc); ok {
			t.Fatal("the tombstoned doc must leave the mirror")
		}
	})

	// =========================================================================
	// SCENARIO M16-4 — the trashed-project law: a soft-deleted project's
	// reports family STAYS mirrored (the recorded design: the rows ride until
	// the project's own tombstone removes them).
	// =========================================================================
	t.Run("scenario_m16_4_trashed_projects_family_stays_mirrored", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, hurdleA, _, doc := createReportsWorld(w, 4)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}

		// The project goes to TRASH (the soft delete — a non-spark project's
		// own DELETE route).
		mustCall(w, http.MethodDelete, "/api/projects/"+project, nil)

		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		var deletedAt *string
		if err := mirror.RawQueryRow(ctx, `SELECT deleted_at FROM projects WHERE id = ?`, []any{project}, &deletedAt); err != nil || deletedAt == nil {
			t.Fatalf("the trashed project must stay mirrored with deleted_at set: %v (deleted_at %v)", err, deletedAt)
		}
		// The family STAYS mirrored (the recorded design — delta-collections
		// serves project-owned rows with NO projects.deleted_at filter).
		if _, ok := mirrorHurdle(mirror, hurdleA); !ok {
			t.Fatal("a trashed project's hurdle must STAY mirrored (the family rides until the project's own tombstone)")
		}
		if _, ok := mirrorBacklogDoc(mirror, doc); !ok {
			t.Fatal("a trashed project's backlog doc must STAY mirrored")
		}
	})

	// =========================================================================
	// SCENARIO M16-5 — the omission law: the reports scope is delta-only; a
	// nothing-moved pull applies ZERO reports rows and never wipes the set.
	// =========================================================================
	t.Run("scenario_m16_5_omission_law_never_wipes", func(t *testing.T) {
		fault.release()
		w := secondClient()
		_, hurdleA, _, doc := createReportsWorld(w, 5)

		// Clear the client-side 5-second overlap window before the first pull
		// (the scenario-2 arm's own note): the world — and every earlier
		// scenario's moves — must sit OUTSIDE the window so the second pull's
		// nothing-moved verdict is deterministic.
		time.Sleep(5500 * time.Millisecond)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		if _, ok := mirrorHurdle(mirror, hurdleA); !ok {
			t.Fatal("the first pull must land the world")
		}

		// Nothing moves server-side. The second round: every scope answers
		// 304 (or an empty delta) and the mirror keeps its rows.
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		for _, p := range pulls {
			if p.Scope == "reports" && p.Upserted != 0 {
				t.Fatalf("the nothing-moved reports pull must apply zero rows: %+v", p)
			}
		}
		if _, ok := mirrorHurdle(mirror, hurdleA); !ok {
			t.Fatal("an absent collection must NEVER wipe the mirrored set (the omission law)")
		}
		if _, ok := mirrorBacklogDoc(mirror, doc); !ok {
			t.Fatal("an absent collection must NEVER wipe the mirrored docs (the omission law)")
		}
	})
}
