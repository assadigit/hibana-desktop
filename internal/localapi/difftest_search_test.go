package localapi

// difftest_search_test.go — THE M26 DIFFERENTIAL SEARCH BATTERY (the
// dashboard/projects search round, part (a)'s buildable core): GET
// /api/search — the command palette's 7-group data arm — live vs local
// against the real localnode at SYNC_REF. The arm answers the route's own
// SQL over the mirror's v15 FTS family (schema_v15.go), so the battery
// proves the parity the palette actually consumes.
//
// Arms:
//   (1) THE EMPTY WORLD — a nonsense phrase answers the empty envelope on
//       BOTH sides, BYTE-EQUAL (the byte compare itself pins the envelope's
//       exact key order {projects, notes, backlog, sadhana, canvas, tasks,
//       vault} — a key-order divergence is a spec failure, not formatting
//       noise) + the ETag law (a well-formed weak validator).
//   (2) THE PHRASE HIT — the seeded world's phrase answers all seven
//       groups on both sides, deep-compared; the fuzzy-variant negatives
//       (the same tokens, never the phrase) never surface.
//   (3) THE PER-GROUP HIT + MISS — a phrase only one family carries
//       answers exactly that group.
//   (4) THE SNIPPET WINDOWS — the notes' ~12-token content window and the
//       vault's ~64-unit snippetOf window answer non-empty and identical
//       (the deep compare carries the bytes; the shape asserts pin the
//       non-emptiness + the vault's folder join).
//   (5) THE SUBSTRATE ARM — the vault's LIKE substring semantics find a
//       partial token the FTS phrase grammar cannot (the groups' semantic
//       split, pinned).
//   (6) THE ESCAPED WILDCARDS — a query carrying % finds the LITERAL row
//       (never everything); a query carrying _ answers the honest empty.
//   (7) THE ORDERING — within the projects group, updated_at DESC (the
//       later-seeded row first, both sides).
//   (8) THE RULE-1 ISOLATION — foreign rows (another user's) inserted
//       straight into the mirror — project, note, vault note, to-do,
//       canvas note, backlog doc, dev task — never leak through any group
//       or join; the local answer stays byte-identical to before.
//   (9) THE 400 ARMS — the empty q, the absent q, and the 201-unit q all
//       answer the same 400 invalid_input body on both sides.
//  (10) THE HTMX DECLINE — an HX-Request-headed request through the ROUTER
//       falls to the live server's legacy fragment (the S15 law: no
//       bundled page drives it), never the JSON bytes; the registry-level
//       decline asserted directly.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	hibanasync "hibana/desktop/internal/sync"
)

func TestM26DifferentialSearch(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M26 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, _, st, mirror, rt := m11Boot(t)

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
	searchPath := func(q string) string {
		return "/api/search?q=" + url.QueryEscape(q)
	}
	// liveStatus: the REAL server's answer with the non-2xx riding its
	// StatusError (the M22 shape — the 400 arms' own helper, never a fatal).
	liveStatus := func(method, path string) (int, string) {
		resp, lerr := client.Request(ctx, method, path, nil)
		if lerr != nil {
			var se *api.StatusError
			if errors.As(lerr, &se) {
				return se.Status, se.Body
			}
			t.Fatalf("live %s %s: %v", method, path, lerr)
		}
		return resp.Status, string(resp.Body)
	}
	// assertSearch runs one query on both sides and deep-compares: the
	// status, the content-type, and every JSON byte of the seven groups.
	assertSearch := func(name, q string) map[string]any {
		t.Helper()
		srv := live(http.MethodGet, searchPath(q), nil)
		loc := local(http.MethodGet, searchPath(q))
		if loc.Code != srv.Status || loc.Code != 200 {
			t.Fatalf("%s: status server %d vs local %d (local body %.400s)", name, srv.Status, loc.Code, loc.Body.String())
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Errorf("%s: content-type %q", name, lct)
		}
		var sv, lv map[string]any
		if err := json.Unmarshal(srv.Body, &sv); err != nil {
			t.Fatalf("%s: server JSON decode: %v (%.200s)", name, err, srv.Body)
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("%s: local JSON decode: %v (%.200s)", name, err, loc.Body.String())
		}
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("%s: body divergence at %s\n  server: %.600s\n  local : %.600s", name, d, clip(srv.Body), loc.Body.String())
		}
		return lv
	}
	groupTitles := func(m map[string]any, group string) []string {
		out := []string{}
		if arr, ok := m[group].([]any); ok {
			for _, row := range arr {
				if o, ok := row.(map[string]any); ok {
					if s, ok := o["title"].(string); ok {
						out = append(out, s)
					}
				}
			}
		}
		return out
	}

	// ---------------------------------------------------------------- (1)
	// THE EMPTY WORLD — byte-equal envelopes + the ETag law.
	{
		srv := live(http.MethodGet, searchPath("quixotic nocturne"), nil)
		loc := local(http.MethodGet, searchPath("quixotic nocturne"))
		if loc.Code != srv.Status || loc.Code != 200 {
			t.Fatalf("empty world: status server %d vs local %d (local body %.400s)", srv.Status, loc.Code, loc.Body.String())
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Errorf("empty world: content-type %q", lct)
		}
		if et := loc.Header().Get("ETag"); !strings.HasPrefix(et, `W/"`) || !strings.HasSuffix(et, `"`) || len(et) < 5 {
			t.Errorf("empty world: the ETag law — a well-formed weak validator, got %q", et)
		}
		if cc := loc.Header().Get("Cache-Control"); cc != "private, no-cache" {
			t.Errorf("empty world: cache-control %q (the etag-wrapped JSON default)", cc)
		}
		if loc.Body.String() != string(srv.Body) {
			t.Fatalf("empty world: the envelope bytes diverged (the key order is the contract)\n  server: %s\n  local : %s", srv.Body, loc.Body.String())
		}
		if want := `{"projects":[],"notes":[],"backlog":[],"sadhana":[],"canvas":[],"tasks":[],"vault":[]}`; loc.Body.String() != want {
			t.Fatalf("empty world: the envelope shape\n  got : %s\n  want: %s", loc.Body.String(), want)
		}
	}

	// ------------------------------------------------------------- the seed
	// THE SEEDED WORLD (live, through the real API): the phrase target in
	// every family + the fuzzy negatives + the ordering pair + the wildcard
	// literal + the vault folder join. The 20ms sleeps keep updated_at /
	// created_at strictly ordered (the ordering arm's determinism).
	const phrase = "Zephyr Lantern"
	findProject := func(title string) string {
		t.Helper()
		var list struct {
			Projects []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(live(http.MethodGet, "/api/projects?sort=recent", nil).Body, &list); err != nil {
			t.Fatalf("projects list decode: %v", err)
		}
		for _, p := range list.Projects {
			if p.Title == title {
				return p.ID
			}
		}
		t.Fatalf("the seeded project %q never answered from the list", title)
		return ""
	}
	sleep := func() { time.Sleep(20 * time.Millisecond) }
	var pFirst, pSecond string
	{
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"Zephyr Lantern Relay","description":"the phrase target","status":"planning"}`)); resp.Status != 201 {
			t.Fatalf("seed project: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"Zephyr Lantern Second","description":"the ordering pair","status":"planning"}`)); resp.Status != 201 {
			t.Fatalf("seed project 2: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"Zephyr Alone","description":"the fuzzy negative","status":"planning"}`)); resp.Status != 201 {
			t.Fatalf("seed fuzzy a: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/projects", []byte(`{"title":"Lantern Alone","description":"the fuzzy negative","status":"planning"}`)); resp.Status != 201 {
			t.Fatalf("seed fuzzy b: %d %s", resp.Status, resp.Body)
		}
		sleep()
		pFirst = findProject("Zephyr Lantern Relay")
		pSecond = findProject("Zephyr Lantern Second")
		_ = pFirst
		_ = pSecond

		if resp := live(http.MethodPost, "/api/notes", []byte(`{"kind":"note","title":"m26 note title","content":"lead tokens lead tokens Zephyr Lantern trails here with plenty of surrounding text tokens so the snippet window has real edges to cut against"}`)); resp.Status != 201 {
			t.Fatalf("seed note: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/projects/"+pFirst+"/backlog/docs", []byte(`{"title":"Zephyr Lantern backlog doc","content":"the backlog phrase body"}`)); resp.Status != 201 {
			t.Fatalf("seed backlog doc: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":2,"title":"Zephyr Lantern todo"}`)); resp.Status != 201 {
			t.Fatalf("seed sadhana: %d %s", resp.Status, resp.Body)
		}
		sleep()
		// The canvas note rides the LWW sync batch (the page's own write).
		// The stamps are MINTED CLIENT stamps, now-ordered (the m17 harness
		// law: a backdated updated_at sits behind the delta cursor and never
		// re-serves into the mirror).
		stamp := time.Now().UTC().Add(10 * time.Millisecond).UTC().Format("2006-01-02T15:04:05.000Z")
		elem := `{"id":"26a6a6a6-a6a6-4a6a-8a6a-a6a6a6a6a601","type":"note","x":10,"y":20,"width":180,"height":180,` +
			`"color":"#a5f3fc","content":"Zephyr Lantern canvas text","font_size":null,"text_align":null,` +
			`"promoted_project_id":null,"z_index":0,"deleted":0,"locked":0,"angle":0,` +
			`"board":"canvas","created_at":"` + stamp + `","updated_at":"` + stamp + `"}`
		if resp := live(http.MethodPost, "/api/canvas/sync", []byte(`{"elements":[`+elem+`]}`)); resp.Status != 200 {
			t.Fatalf("seed canvas: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/projects/"+pFirst+"/devtasks", []byte(`{"title":"Zephyr Lantern dev task","status":"planned"}`)); resp.Status != 201 {
			t.Fatalf("seed dev task: %d %s", resp.Status, resp.Body)
		}
		sleep()
		// The vault family: a folder (the join arm) + the phrase note + the
		// literal-% note (the escaped-wildcard arm).
		folderID := ""
		{
			resp := live(http.MethodPost, "/api/vault/folders", []byte(`{"name":"M26 Diff Folder"}`))
			if resp.Status != 201 {
				t.Fatalf("seed vault folder: %d %s", resp.Status, resp.Body)
			}
			var fr struct {
				Folder struct {
					ID string `json:"id"`
				} `json:"folder"`
			}
			if err := json.Unmarshal(resp.Body, &fr); err != nil || fr.Folder.ID == "" {
				t.Fatalf("folder decode: %v %s", err, resp.Body)
			}
			folderID = fr.Folder.ID
		}
		sleep()
		noteBody := `{"title":"m26 vault note","content":"the vault window opens with these prefix tokens so the snippet has a left edge to cut and then Zephyr Lantern appears in the middle of the content and trailing tokens follow the phrase so the right edge cuts too","folderId":"` + folderID + `"}`
		if resp := live(http.MethodPost, "/api/vault/notes", []byte(noteBody)); resp.Status != 201 {
			t.Fatalf("seed vault note: %d %s", resp.Status, resp.Body)
		}
		sleep()
		if resp := live(http.MethodPost, "/api/vault/notes", []byte(`{"title":"m26 percent literal","content":"the literal 100% marker row"}`)); resp.Status != 201 {
			t.Fatalf("seed vault %% note: %d %s", resp.Status, resp.Body)
		}
		sleep()
		// A second dev task on the SECOND project: the per-group hit + the
		// tasks-ordering (created_at DESC) pair.
		if resp := live(http.MethodPost, "/api/projects/"+pSecond+"/devtasks", []byte(`{"title":"Rigel Sextant dev task","status":"planned"}`)); resp.Status != 201 {
			t.Fatalf("seed dev task 2: %d %s", resp.Status, resp.Body)
		}
	}
	// Pull the seeded world into the mirror (the production path).
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed PullAll: %v", errs)
		}
	}

	// ---------------------------------------------------------------- (2)
	// THE PHRASE HIT — all seven groups answer on both sides; the fuzzy
	// negatives never surface. (The canvas rows carry no title — their hit
	// check counts rows.)
	{
		lv := assertSearch("the phrase hit", phrase)
		groupLen := func(group string) int {
			if arr, ok := lv[group].([]any); ok {
				return len(arr)
			}
			return -1
		}
		for _, group := range []string{"projects", "notes", "backlog", "sadhana", "canvas", "tasks", "vault"} {
			if groupLen(group) == 0 {
				t.Errorf("the phrase hit: the %s group answered empty — the seed never landed", group)
			}
		}
		got := strings.Join(groupTitles(lv, "projects"), "|")
		if !strings.Contains(got, "Zephyr Lantern Relay") || !strings.Contains(got, "Zephyr Lantern Second") {
			t.Errorf("the phrase hit: both phrase projects must answer, got %q", got)
		}
		if strings.Contains(got, "Zephyr Alone") || strings.Contains(got, "Lantern Alone") {
			t.Errorf("the phrase hit: the FUZZY NEGATIVES surfaced (the phrase grammar broken), got %q", got)
		}
	}

	// ---------------------------------------------------------------- (3)
	// THE PER-GROUP HIT + MISS — "Rigel Sextant" lives only in the second
	// dev task: exactly the tasks group answers.
	{
		lv := assertSearch("the per-group hit", "Rigel Sextant")
		for _, group := range []string{"projects", "notes", "backlog", "sadhana", "canvas", "vault"} {
			if arr, ok := lv[group].([]any); ok && len(arr) != 0 {
				t.Errorf("the per-group hit: the %s group must stay empty, got %v", group, arr)
			}
		}
		if arr, ok := lv["tasks"].([]any); !ok || len(arr) != 1 {
			t.Fatalf("the per-group hit: the tasks group must answer exactly one row, got %v", lv["tasks"])
		}
	}

	// ---------------------------------------------------------------- (4)
	// THE SNIPPET WINDOWS — the deep compare carries the bytes; these shape
	// asserts pin the non-emptiness (the window arm's own law) + the vault
	// folder join (S67).
	{
		lv := assertSearch("the snippet windows", phrase)
		if arr, ok := lv["notes"].([]any); ok {
			for _, row := range arr {
				if o, ok := row.(map[string]any); ok {
					s, _ := o["snippet"].(string)
					if strings.TrimSpace(s) == "" {
						t.Errorf("the notes snippet window answered empty: %v", o)
					}
				}
			}
		}
		if arr, ok := lv["vault"].([]any); ok {
			for _, row := range arr {
				if o, ok := row.(map[string]any); ok {
					s, _ := o["snippet"].(string)
					if strings.TrimSpace(s) == "" {
						t.Errorf("the vault snippet window answered empty: %v", o)
					}
					if t2, _ := o["title"].(string); t2 == "m26 vault note" {
						if f, _ := o["folder"].(string); f != "M26 Diff Folder" {
							t.Errorf("the vault folder join: got %q, want M26 Diff Folder", f)
						}
						if fid, _ := o["folder_id"].(string); fid == "" {
							t.Error("the vault folder_id must ride the row")
						}
					}
				}
			}
		}
	}

	// ---------------------------------------------------------------- (5)
	// THE SUBSTRATE ARM — "antern" is a substring of Lantern: the vault's
	// LIKE finds the vault note; the FTS phrase grammar cannot (the groups'
	// semantic split).
	{
		lv := assertSearch("the substrate arm", "antern")
		if arr, ok := lv["vault"].([]any); !ok || len(arr) == 0 {
			t.Errorf("the substrate arm: the vault group must answer the substring, got %v", lv["vault"])
		}
		for _, group := range []string{"projects", "notes", "backlog", "sadhana", "canvas", "tasks"} {
			if arr, ok := lv[group].([]any); ok && len(arr) != 0 {
				t.Errorf("the substrate arm: the FTS groups must stay empty (the phrase grammar), the %s group answered %v", group, arr)
			}
		}
	}

	// ---------------------------------------------------------------- (6)
	// THE ESCAPED WILDCARDS — q "100%" finds the LITERAL row (never
	// everything); q "z_phyr" answers the honest empty (the _ escaped, no
	// literal row carries it).
	{
		lv := assertSearch("the % wildcard arm", "100%")
		arr, ok := lv["vault"].([]any)
		if !ok || len(arr) != 1 {
			t.Errorf("the %% wildcard arm: the vault group must answer exactly the literal row, got %v", arr)
		} else if o, ok := arr[0].(map[string]any); ok {
			if t2, _ := o["title"].(string); t2 != "m26 percent literal" {
				t.Errorf("the %% wildcard arm: the wrong row answered: %v", o)
			}
		}
		lv2 := assertSearch("the _ wildcard arm", "z_phyr")
		for _, group := range []string{"projects", "notes", "backlog", "sadhana", "canvas", "tasks", "vault"} {
			if arr, ok := lv2[group].([]any); ok && len(arr) != 0 {
				t.Errorf("the _ wildcard arm: the %s group must stay empty (the escaped wildcard never matches everything), got %v", group, arr)
			}
		}
	}

	// ---------------------------------------------------------------- (7)
	// THE ORDERING — the projects group answers updated_at DESC: the
	// later-seeded phrase project first (both sides carry the same order —
	// the deep compare above already proved the server's order identical).
	{
		loc := local(http.MethodGet, searchPath(phrase))
		var lv map[string]any
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("ordering decode: %v", err)
		}
		arr, _ := lv["projects"].([]any)
		if len(arr) < 2 {
			t.Fatalf("ordering: the projects group must answer the pair, got %v", arr)
		}
		first, _ := arr[0].(map[string]any)
		second, _ := arr[1].(map[string]any)
		fTitle, _ := first["title"].(string)
		sTitle, _ := second["title"].(string)
		if fTitle != "Zephyr Lantern Second" || sTitle != "Zephyr Lantern Relay" {
			t.Errorf("ordering: updated_at DESC — the later row must lead, got %q then %q", fTitle, sTitle)
		}
	}

	// ---------------------------------------------------------------- (8)
	// THE RULE-1 ISOLATION — foreign rows straight into the mirror (the
	// notes battery's direct-writer pattern): another user's project, note,
	// vault note, to-do, canvas note, backlog doc, and dev task (the last
	// two joined to the FOREIGN project). The ai triggers index them (the
	// v15 law), so this arm proves the query-time filters + the joins' rule
	// 1, never an unindexed gap.
	{
		before := local(http.MethodGet, searchPath(phrase)).Body.String()
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := mirror.DB().ExecContext(ctx, q, args...); err != nil {
				n := len(q)
				if n > 60 {
					n = 60
				}
				t.Fatalf("foreign seed %q: %v", q[:n], err)
			}
		}
		const fu = "u-m26-foreign"
		exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
                      created_at, updated_at) VALUES ('fp-1',?, 'Zephyr Lantern Foreign','x','personal','planning',0,'',
                      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z')`, fu)
		exec(`INSERT INTO quick_notes (id, user_id, kind, title, content, created_at, updated_at)
                      VALUES ('fn-1',?,'note','foreign note','Zephyr Lantern foreign content','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`, fu)
		exec(`INSERT INTO backlog_docs (id, project_id, title, content, created_at, updated_at)
                      VALUES ('fd-1','fp-1','Zephyr Lantern foreign doc','x','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)
		exec(`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, note, done, position, progress, created_at, updated_at)
                      VALUES ('fk-1',?,1,'Zephyr Lantern foreign todo','',0,0,'untouched','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`, fu)
		exec(`INSERT INTO canvas_elements (id, user_id, type, x, y, color, content, z_index, board, created_at, updated_at)
                      VALUES ('fc-1',?,'note',0,0,'#fff','Zephyr Lantern foreign canvas',0,'canvas','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`, fu)
		exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, sort_order, created_at, search_tags, updated_at)
                      VALUES ('ft-1','fp-1','Zephyr Lantern foreign task','planned','medium',0,'2026-01-01T00:00:00.000Z','','2026-01-01T00:00:00.000Z')`)
		exec(`INSERT INTO vault_notes (id, user_id, folder_id, title, content, tags, starred, deleted_at, created_at, updated_at, icon, sort_order)
                      VALUES ('fv-1',?,NULL,'foreign vault','Zephyr Lantern foreign vault content','',0,NULL,'2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z',NULL,0)`, fu)
		after := local(http.MethodGet, searchPath(phrase)).Body.String()
		if before != after {
			t.Fatalf("the rule-1 isolation FAILED — a foreign row leaked\n  before: %.500s\n  after : %.500s", before, after)
		}
	}

	// ---------------------------------------------------------------- (9)
	// THE 400 ARMS — the empty q, the absent q, and the 201-unit q.
	{
		for _, c := range []struct{ name, target string }{
			{"the empty q", "/api/search?q="},
			{"the absent q", "/api/search"},
			{"the 201-unit q", "/api/search?q=" + strings.Repeat("x", 201)},
		} {
			sc, sb := liveStatus(http.MethodGet, c.target)
			loc := local(http.MethodGet, c.target)
			if loc.Code != sc || loc.Code != 400 {
				t.Fatalf("%s: status server %d vs local %d", c.name, sc, loc.Code)
			}
			if lb := loc.Body.String(); lb != `{"error":"invalid_input"}` {
				t.Errorf("%s: local body %q", c.name, lb)
			}
			if sb != `{"error":"invalid_input"}` {
				t.Errorf("%s: server body %q (the fixture is wrong)", c.name, sb)
			}
		}
	}

	// --------------------------------------------------------------- (10)
	// THE HTMX DECLINE — through the ROUTER the htmx-shaped request falls
	// to the live server's legacy fragment (never the JSON bytes); the
	// registry-level decline asserted directly.
	{
		req := httptest.NewRequest(http.MethodGet, searchPath(phrase), nil)
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("the htmx decline: the router's fall-through must reach the live fragment, got %d %.200s", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Errorf("the htmx decline: the fragment is HTML, got content-type %q (body %.120s)", ct, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), `"projects":[`) {
			t.Error("the htmx decline: the JSON bytes leaked through the htmx shape — the S15-law decline broken")
		}
		reg := New(mirror)
		if _, ok := reg.Lookup(req); ok {
			t.Error("the htmx decline: the registry must decline the htmx shape")
		}
	}
}
