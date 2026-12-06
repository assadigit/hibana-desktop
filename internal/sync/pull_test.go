package sync

// The S14 pull-engine battery: the page walk (cursor protocol + the
// watermark), the ETag/304 cadence cheap-poll, the 404 → v1 fallback, the
// 5-second client overlap, and the two conflict actions (Restore-as-new /
// Discard). The delta fake is a dedicated handler (syncFake's map is
// path-keyed — the page walk needs SEQUENTIAL responses on one path).

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// deltaFake serves /api/sync/changes from per-scope scripted page lists (a
// queue per scope — the real server serves every scope's walk
// independently) + a set of scripted statuses, and records every request's
// full query.
type deltaFake struct {
	mu       sync.Mutex
	pages    map[string][]string // scope → sequential bodies
	statuses map[string]int
	queries  []string // the full query strings the delta path saw
	bodies   map[string]string
	etag     string // the validator the delta route serves ("" = none)
	queries2 map[string]int
}

func newDeltaFake() *deltaFake {
	return &deltaFake{pages: map[string][]string{}, statuses: map[string]int{}, bodies: map[string]string{}, queries2: map[string]int{}}
}

// script queues pages for one scope (consumed in order; an empty queue 404s
// — an older deploy's shape).
func (f *deltaFake) script(scope string, pages ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pages[scope] = append(f.pages[scope], pages...)
}

func (f *deltaFake) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", api.SessionCookie+"=tok; Path=/; Secure; HttpOnly")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"user":{"id":"u1"}}`))
	})
	mux.HandleFunc("/api/sync/changes", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.queries = append(f.queries, r.URL.RawQuery)
		f.queries2[r.URL.RawQuery]++
		scope := r.URL.Query().Get("scope")
		var body string
		if q := f.pages[scope]; len(q) > 0 {
			body, f.pages[scope] = q[0], q[1:]
		}
		etag := f.etag
		f.mu.Unlock()
		if etag != "" && r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			w.Header().Set("ETag", etag)
			return
		}
		if body == "" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"code404"}`))
			return
		}
		if etag != "" {
			w.Header().Set("ETag", etag)
		}
		_, _ = w.Write([]byte(body))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.hits(r.URL.Path)
		code, scripted := f.statuses[r.URL.Path]
		body, hasBody := f.bodies[r.URL.Path]
		f.mu.Unlock()
		if scripted {
			w.WriteHeader(code)
			_, _ = w.Write([]byte(fmt.Sprintf(`{"error":"code%d"}`, code)))
			return
		}
		if hasBody {
			_, _ = w.Write([]byte(body))
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"code404"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	return mux
}

func (f *deltaFake) hits(path string) { f.queries2[path]++ }

func (f *deltaFake) seenQueries() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.queries...)
}

func (f *deltaFake) sawQuery(q string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.queries2[q]
}

func newDeltaEngine(t *testing.T, f *deltaFake) (*Engine, *store.Store, func()) {
	t.Helper()
	srv := httptest.NewServer(f.handler())
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	if err := c.Login(context.Background(), "u", "p"); err != nil {
		t.Fatalf("login: %v", err)
	}
	return New(c, s), s, func() {
		s.Close()
		srv.Close()
	}
}

func deltaBody(serverTime string, upserts map[string][]map[string]any, tombstones []store.DeltaTombstone, nextCursor string) string {
	type wire struct {
		ServerTime string                            `json:"server_time"`
		Upserts    map[string][]map[string]any       `json:"upserts"`
		Tombstones []store.DeltaTombstone            `json:"tombstones"`
		NextCursor *string                           `json:"next_cursor"`
	}
	w := wire{ServerTime: serverTime, Upserts: upserts, Tombstones: tombstones}
	if nextCursor != "" {
		w.NextCursor = &nextCursor
	}
	b, _ := json.Marshal(w)
	return string(b)
}

// cursorFor builds an opaque cursor the same way the server does (base64url
// JSON {v:1, st, since, scopes, i, id, t}) — enough for the client's
// protocol test: the client must repeat it VERBATIM on the next page.
func cursorFor(st, since string, scopes []string) string {
	payload, _ := json.Marshal(map[string]any{
		"v": 1, "st": st, "since": since, "scopes": scopes, "i": 8, "id": nil, "t": nil,
	})
	return base64.URLEncoding.EncodeToString(payload)
}

func TestPullDeltaWalksPagesAndStoresWatermarkAfterLast(t *testing.T) {
	// Two pages: page 1 (whole sets + a delta row + a cursor), page 2
	// (final — next_cursor null).
	cur := cursorFor("2026-01-04T00:00:00.000Z", "", []string{"kanban"})
	f := newDeltaFake()
	f.script("kanban",
		deltaBody("2026-01-04T00:00:00.000Z",
			map[string][]map[string]any{
				"tags": {{"id": "g1", "user_id": "u1", "name": "green", "color": "#0f0", "usage_count": float64(1), "created_at": "2026-01-01T00:00:00.000Z"}},
			}, nil, cur),
		deltaBody("2026-01-04T00:00:00.000Z",
			map[string][]map[string]any{
				"dev_tasks": {taskRowWire("t1", "p1", "hello")},
			}, nil, ""))
	for _, other := range []string{"projects", "todo", "notes", "ideas"} {
		f.script(other, deltaBody("2026-01-04T00:00:00.000Z", nil, nil, ""))
	}
	eng, s, done := newDeltaEngine(t, f)
	defer done()
	ctx := context.Background()

	pulls, errs := eng.PullAll(ctx)
	if len(errs) != 0 {
		t.Fatalf("pull errors: %v", errs)
	}
	var kanban ScopePull
	for _, p := range pulls {
		if p.Scope == "kanban" {
			kanban = p
		}
	}
	if !kanban.Applied || kanban.Pages != 2 || kanban.Upserted != 1 || kanban.SetRows != 1 {
		t.Fatalf("kanban pull = %+v", kanban)
	}
	// The watermark is the FIRST page's server_time (the cursor carries it —
	// every page of one pull reports the same value; SYNC.md §3).
	st, ok, _ := s.GetSyncState(ctx, "kanban")
	if !ok || st.Cursor == nil || *st.Cursor != "2026-01-04T00:00:00.000Z" {
		t.Fatalf("watermark = %+v, want the page-1 server_time", st)
	}
	if n, _ := s.CountRows(ctx, "tags"); n != 1 {
		t.Fatalf("tags = %d", n)
	}

	// The next pull sends since = watermark − 5s (the CLIENT-side overlap).
	f.script("kanban", deltaBody("2026-01-09T00:00:00.000Z", nil, nil, ""))
	for _, other := range []string{"projects", "todo", "notes", "ideas"} {
		f.script(other, deltaBody("2026-01-09T00:00:00.000Z", nil, nil, ""))
	}
	if _, errs := eng.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("second pull errors: %v", errs)
	}
	wantSince := "since=2026-01-03T23:59:55.000Z"
	found := false
	for _, q := range f.seenQueries() {
		if strings.HasPrefix(q, "scope=kanban&"+wantSince) {
			found = true
		}
	}
	if !found {
		t.Fatalf("the second pull must send since = watermark − 5s; queries = %v", f.seenQueries())
	}
}

func TestPullDeltaCursorProtocolRepeatsScopeAndSince(t *testing.T) {
	cur := cursorFor("2026-01-04T00:00:00.000Z", "2026-01-01T00:00:00.000Z", []string{"kanban"})
	f := newDeltaFake()
	f.script("kanban",
		deltaBody("2026-01-04T00:00:00.000Z", nil, nil, cur),
		deltaBody("2026-01-04T00:00:00.000Z", nil, nil, ""))
	for _, other := range []string{"projects", "todo", "notes", "ideas"} {
		f.script(other, deltaBody("2026-01-04T00:00:00.000Z", nil, nil, ""))
	}
	eng, s, done := newDeltaEngine(t, f)
	defer done()
	ctx := context.Background()

	// A pre-existing watermark drives the first page's since.
	if err := s.UpsertSyncState(ctx, store.SyncStateRow{Scope: "kanban", Cursor: strPtr("2026-01-01T00:00:05.000Z")}); err != nil {
		t.Fatalf("seed watermark: %v", err)
	}
	if _, errs := eng.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("pull errors: %v", errs)
	}
	queries := f.seenQueries()
	if len(queries) < 2 {
		t.Fatalf("the walk must fetch ≥2 delta pages: %v", queries)
	}
	// Page 1: scope + since. Page 2: the SAME scope + since + the cursor
	// verbatim (SYNC.md §1: "a cursor that disagrees is a 400").
	// (The scope order of PullAll's per-scope requests interleaves; the
	// assertions target the kanban pages only.)
	var kanbanPages []string
	for _, q := range queries {
		if strings.HasPrefix(q, "scope=kanban") {
			kanbanPages = append(kanbanPages, q)
		}
	}
	if len(kanbanPages) != 2 {
		t.Fatalf("kanban pages = %v", kanbanPages)
	}
	if !strings.Contains(kanbanPages[0], "since=2026-01-01T00:00:00.000Z") {
		t.Fatalf("page 1 must carry the overlap since: %q", kanbanPages[0])
	}
	if !strings.HasPrefix(kanbanPages[1], "scope=kanban&since=2026-01-01T00:00:00.000Z&cursor=") {
		t.Fatalf("page 2 must repeat scope+since + the cursor: %q", kanbanPages[1])
	}
	if !strings.HasSuffix(kanbanPages[1], cur) {
		t.Fatalf("page 2's cursor must be the previous page's next_cursor verbatim: %q", kanbanPages[1])
	}
}

func TestPullDelta304CheapPollKeepsWatermark(t *testing.T) {
	f := newDeltaFake()
	for _, scope := range []string{"projects", "kanban", "todo", "notes", "ideas"} {
		f.script(scope, deltaBody("2026-01-04T00:00:00.000Z", nil, nil, ""))
	}
	f.etag = `W/"v1"`
	eng, s, done := newDeltaEngine(t, f)
	defer done()
	ctx := context.Background()

	if _, errs := eng.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("first pull errors: %v", errs)
	}
	st, _, _ := s.GetSyncState(ctx, "kanban")
	if st.LastETag == nil || *st.LastETag != `W/"v1"` {
		t.Fatalf("the completed pull must persist page 1's ETag: %+v", st)
	}

	// The second pull: the same query + If-None-Match → 304 → nothing
	// applied, watermark unchanged.
	before := *st.Cursor
	pulls, errs := eng.PullAll(ctx)
	if len(errs) != 0 {
		t.Fatalf("second pull errors: %v", errs)
	}
	for _, p := range pulls {
		if p.Scope == "kanban" {
			if !p.NotModified || p.Upserted != 0 {
				t.Fatalf("the cadence poll must 304: %+v", p)
			}
		}
	}
	st2, _, _ := s.GetSyncState(ctx, "kanban")
	if *st2.Cursor != before {
		t.Fatalf("a 304 must keep the watermark: %q → %q", before, *st2.Cursor)
	}
}

func TestPullDelta404FallsBackToV1(t *testing.T) {
	// No delta pages scripted → the route 404s; the fallback runs the v1
	// SyncOnce ritual (the projects list + the board pulls).
	f := newDeltaFake()
	f.bodies["/api/projects"] = `{"projects":[{"id":"p1","title":"T","type":"personal","status":"operational","updated_at":"2026-01-01T00:00:00.000Z"}]}`
	f.bodies["/api/projects/p1/devboard"] = testBoard
	eng, s, done := newDeltaEngine(t, f)
	defer done()
	ctx := context.Background()

	pulls, errs := eng.PullAll(ctx)
	if len(errs) != 0 {
		t.Fatalf("pull errors: %v", errs)
	}
	var projects, kanban, todo ScopePull
	for _, p := range pulls {
		switch p.Scope {
		case "projects":
			projects = p
		case "kanban":
			kanban = p
		case "todo":
			todo = p
		}
	}
	if !projects.Fallback || projects.FallbackBoards != 1 {
		t.Fatalf("projects scope must fall back and count its boards: %+v", projects)
	}
	if !kanban.Fallback || kanban.FallbackBoards != 0 {
		// The SHARED fallback: kanban rides the same pass — no second pull,
		// no double-counted board.
		t.Fatalf("kanban scope must ride the shared fallback: %+v", kanban)
	}
	if !todo.NoFallback {
		t.Fatalf("todo has no v1 shape — NoFallback: %+v", todo)
	}
	// The v1 fallback really pulled the board into the mirror.
	if n, _ := s.CountRows(ctx, "dev_tasks"); n != 1 {
		t.Fatalf("dev_tasks = %d, want 1 (the v1 fallback pulled)", n)
	}
	if f.sawQuery("/api/projects/p1/devboard") != 1 {
		t.Fatalf("the board was pulled exactly once (the shared fallback), hits=%d", f.sawQuery("/api/projects/p1/devboard"))
	}
}

func TestConflictActionsRestoreAndDiscard(t *testing.T) {
	// A conflict row standing (as the delta apply records them), driven
	// through both sheet actions.
	f := newDeltaFake()
	eng, s, done := newDeltaEngine(t, f)
	defer done()
	ctx := context.Background()

	// Seed the mirror + a conflict (the apply's own path).
	page := store.DeltaPage{Upserts: map[string][]map[string]any{
		"projects":  {projectRowWire("p1")},
		"dev_tasks": {taskRowWire("t1", "p1", "the local edit")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-02T00:00:00.000Z", page, true); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := s.AddConflict(ctx, "dev_task", "t1", "deleted_on_server",
		`{"id":"t1","project_id":"p1","title":"the local edit","status":"idea","priority":"medium"}`,
		strPtr("2026-01-02T00:00:00.000Z")); err != nil {
		t.Fatalf("conflict: %v", err)
	}
	conflicts, _ := s.ListConflicts(ctx)
	if len(conflicts) != 1 {
		t.Fatalf("conflicts = %d", len(conflicts))
	}
	cid := conflicts[0].ID

	// Restore-as-new: a fresh id + a queued create op carrying it.
	newID, err := eng.RestoreConflictAction(ctx, cid)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if newID == "" || newID == "t1" {
		t.Fatalf("the restore must mint a NEW id: %q", newID)
	}
	rows, _ := s.ListOutbox(ctx, store.OutboxStatePending)
	if len(rows) != 1 || rows[0].Entity != "devtask.create" || rows[0].EntityID != newID {
		t.Fatalf("the restore must enqueue the create: %+v", rows)
	}
	if rows[0].ClientID == nil || *rows[0].ClientID != newID {
		t.Fatalf("the create must carry the client id: %+v", rows[0])
	}
	var payloadID string
	var payloadProject string
	var payloadTitle string
	if err := json.Unmarshal([]byte(rows[0].Payload), &struct {
		ID        *string `json:"id"`
		ProjectID *string `json:"project_id"`
		Title     *string `json:"title"`
	}{&payloadID, &payloadProject, &payloadTitle}); err != nil {
		t.Fatalf("payload decode: %v", err)
	}
	if payloadID != newID || payloadProject != "p1" || payloadTitle != "the local edit" {
		t.Fatalf("the restore payload = %q %q %q", payloadID, payloadProject, payloadTitle)
	}
	after, _ := s.ListConflicts(ctx)
	if len(after) != 0 {
		t.Fatalf("the conflict must resolve (restored): %+v", after)
	}

	// The drain lands the restore (the fake accepts the POST).
	if res, derr := eng.Drain(ctx); derr != nil || res.Done != 1 {
		t.Fatalf("the restored create must drain: %v %+v", derr, res)
	}

	// Discard: seed a second conflict, discard it — the row and any queued
	// op go, the conflict resolves.
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-01-03T00:00:00.000Z", store.DeltaPage{
		Upserts: map[string][]map[string]any{"dev_tasks": {taskRowWire("t2", "p1", "second")}},
	}, true); err != nil {
		t.Fatalf("seed t2: %v", err)
	}
	if err := s.EnqueueOutbox(ctx, store.OutboxOp{
		Op: "PATCH", Entity: "devtask.patch", EntityID: "t2", Payload: `{"title":"x"}`,
	}); err != nil {
		t.Fatalf("enqueue t2: %v", err)
	}
	if _, err := s.AddConflict(ctx, "dev_task", "t2", "deleted_on_server",
		`{"id":"t2","project_id":"p1","title":"second"}`, nil); err != nil {
		t.Fatalf("conflict t2: %v", err)
	}
	conflicts, _ = s.ListConflicts(ctx)
	if len(conflicts) != 1 {
		t.Fatalf("conflicts before discard = %d", len(conflicts))
	}
	if err := eng.DiscardConflictAction(ctx, conflicts[0].ID); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if n, _ := s.CountRows(ctx, "dev_tasks"); n != 1 {
		t.Fatalf("dev_tasks = %d, want 1 (t2 discarded, t1's create landed in the fake only)", n)
	}
	if rows, _ := s.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 0 {
		t.Fatalf("the discarded item's ops must go: %+v", rows)
	}
	if conflicts, _ = s.ListConflicts(ctx); len(conflicts) != 0 {
		t.Fatalf("the discard resolves the conflict: %+v", conflicts)
	}
}

// --- wire row helpers (the JSON shapes the fake serves) ------------------

func taskRowWire(id, project, title string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "title": title, "status": "idea",
		"priority": "medium", "category_id": nil, "sprint_id": nil, "sort_order": float64(0),
		"created_at": "2026-01-01T00:00:00.000Z", "done_at": nil, "start_at": nil,
		"end_at": nil, "search_tags": "", "updated_at": "2026-01-02T00:00:00.000Z", "due_at": nil, "due_origin_at": nil,
	}
}

func projectRowWire(id string) map[string]any {
	return map[string]any{
		"id": id, "user_id": "u1", "title": "P " + id, "description": "", "type": "personal",
		"status": "operational", "sort_order": float64(0), "latest_note": "",
		"progress_percent": nil, "archived_state": nil, "client_name": nil, "due_date": nil,
		"reminders_enabled": float64(0), "folder_id": nil, "logo_path": nil, "cover_shot_id": nil,
		"pinned_at": nil, "created_at": "2026-01-01T00:00:00.000Z", "updated_at": "2026-01-01T00:00:00.000Z", "deleted_at": nil,
	}
}

func strPtr(s string) *string { return &s }
