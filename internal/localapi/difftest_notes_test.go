package localapi

// difftest_notes_test.go — THE S22 DIFFERENTIAL NOTES BATTERY (spec §14.3 +
// §15A row S22's exit check): the quick/sticky-notes reads + writes flow
// through the REAL Lane B (the router → the handlers → the write cores + the
// mirror apply + EnqueueCoalesced in ONE transaction), the outbox drains
// against the REAL server at SYNC_REF, and THE SERVER STATE READ BACK
// THROUGH THE REAL API IS THE ASSERTION (the §14.3 rule).
//
// The battery's arms:
//
//      the reads              the list JSON (the fixtures, post-pull), the
//                             archive fragment byte-exact EN + the FA arm
//                             (the settings flip + the chrome re-capture —
//                             decision 82's freshness model), the attach +
//                             attach-picker fragments byte-exact, the
//                             archive's query arms (the anchored window, the
//                             jump-to-date + its fallback, the 400 grammar);
//      the lifecycle          create (note + list, the replay arms), patch
//                             (every field + the nulls-clear arms + the
//                             done-on-free-note rule), the checklist items
//                             (add/toggle/remove — the content convergence
//                             after the drain), reorder (the reversed order +
//                             the stray ids), soft-delete/restore, the move
//                             (the server's destination row + the tombstone);
//      the id-window arm      create → patch → delete before the drain: the
//                             family cancels and the server never sees it;
//      the 400 arms           every zod grammar's failure, live vs local;
//      the htmx law           the HX-Request write variants ride Lane C;
//      the cold mirror        a cold store falls through to the live server.
//
// Gate: the shared S13 harness gate (HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
)

func TestS22DifferentialNotesQuick(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	up, _, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}

	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}
	drainAll := func(t *testing.T) {
		t.Helper()
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Done == 0 && (res.Held != 0 || res.Dead != 0 || res.Dropped != 0 || res.RateHit) {
			t.Fatalf("drain verdict: %+v", res)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			rows, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the outbox must be empty after the drain, has %d: %+v", n, rows)
		}
	}
	liveJSON := func(t *testing.T, method, path string, body []byte) (int, map[string]any) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				var m map[string]any
				_ = json.Unmarshal([]byte(se.Body), &m)
				return se.Status, m
			}
			t.Fatalf("live %s %s: %v", method, path, err)
		}
		var m map[string]any
		_ = json.Unmarshal(resp.Body, &m)
		return resp.Status, m
	}
	mustLocal := func(t *testing.T, method, target, body string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		rec := localWrite(method, target, body)
		if rec.Code != wantStatus {
			t.Fatalf("local %s %s: %d %s (want %d)", method, target, rec.Code, rec.Body.String(), wantStatus)
		}
		return rec
	}
	dec := func(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode %s: %v", rec.Body.String(), err)
		}
		return m
	}
	// liveNotes reads the LIVE list's rows by id (the server truth).
	liveNotes := func(t *testing.T) (map[string]map[string]any, int) {
		t.Helper()
		code, body := liveJSON(t, http.MethodGet, "/api/notes", nil)
		if code != 200 {
			t.Fatalf("live list: %d", code)
		}
		out := map[string]map[string]any{}
		for _, it := range body["notes"].([]any) {
			row, _ := it.(map[string]any)
			id, _ := row["id"].(string)
			out[id] = row
		}
		total, _ := body["total"].(float64)
		return out, int(total)
	}
	// mirrorNotes reads the MIRROR's live rows by id (the local truth).
	mirrorNotes := func(t *testing.T) map[string]map[string]any {
		t.Helper()
		rows, err := mirror.DB().QueryContext(ctx,
			`SELECT id, kind, title, content, project_id, sort_order, color, note_date, sticky, done, deleted_at FROM quick_notes WHERE deleted_at IS NULL`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]map[string]any{}
		for rows.Next() {
			var id, kind, title, content, color string
			var projectID, noteDate, deletedAt *string
			var sortOrder, sticky, done int
			if err := rows.Scan(&id, &kind, &title, &content, &projectID, &sortOrder, &color, &noteDate, &sticky, &done, &deletedAt); err != nil {
				t.Fatal(err)
			}
			row := map[string]any{"id": id, "kind": kind, "title": title, "content": content,
				"sort_order": sortOrder, "color": color, "sticky": sticky, "done": done}
			if projectID != nil {
				row["project_id"] = *projectID
			}
			if noteDate != nil {
				row["note_date"] = *noteDate
			}
			out[id] = row
		}
		return out
	}
	// liveFrag reads the LIVE fragment body (the byte-parity source).
	liveFrag := func(t *testing.T, path string) (int, string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, http.MethodGet, path, nil)
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				return se.Status, se.Body
			}
			t.Fatalf("live GET %s: %v", path, err)
		}
		return resp.Status, string(resp.Body)
	}
	assertFragment := func(name, path string) {
		t.Helper()
		srvStatus, srvBody := liveFrag(t, path)
		loc := localWrite(http.MethodGet, path, "")
		if loc.Code != srvStatus {
			t.Errorf("[%s] status: local %d vs live %d (local body: %.300s)", name, loc.Code, srvStatus, loc.Body.String())
			return
		}
		if srvStatus != 200 {
			// the error arms carry the JSON shape — compare the bodies.
			if loc.Body.String() != srvBody {
				t.Errorf("[%s] the error body: local %s vs live %s", name, loc.Body.String(), srvBody)
			}
			return
		}
		if lct := loc.Header().Get("Content-Type"); lct != "text/html; charset=UTF-8" {
			t.Fatalf("[%s] content-type: %q", name, lct)
		}
		if loc.Body.String() != srvBody {
			if out := os.Getenv("HIBANA_S19_DUMP"); out != "" {
				base := out + "/" + strings.ReplaceAll(name, " ", "_") + "_"
				_ = os.WriteFile(base+"srv.html", []byte(srvBody), 0o644)
				_ = os.WriteFile(base+"loc.html", []byte(loc.Body.String()), 0o644)
			}
			t.Errorf("[%s] the fragment must be byte-exact: %d live bytes vs %d local (first divergence at %d)\n  live: %.400s\n  loc : %.400s",
				name, len(srvBody), loc.Body.Len(), firstByteDiff([]byte(srvBody), []byte(loc.Body.String())),
				clip([]byte(srvBody)), clip(loc.Body.Bytes()))
		}
	}

	// The fixture rows (the localnode's seeded notes).
	fixLive, fixTotal := liveNotes(t)
	fixSticky := ""
	fixChecklist := ""
	for id, row := range fixLive {
		if row["title"] == "LN sticky note" {
			fixSticky = id
		}
		if row["title"] == "LN checklist" {
			fixChecklist = id
		}
	}
	if fixSticky == "" || fixChecklist == "" || fixTotal < 2 {
		t.Fatalf("the localnode's quick-note fixtures are missing (sticky=%q checklist=%q total=%d)", fixSticky, fixChecklist, fixTotal)
	}

	// =====================================================================
	// THE READS
	// =====================================================================
	t.Run("reads_list_and_fragments", func(t *testing.T) {
		// The list JSON: live vs local, deep-equal (the rows are ordered —
		// sort_order DESC, updated_at DESC on both sides).
		var srvBody string
		{
			resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/notes", nil)
			if err != nil || resp.Status != 200 {
				t.Fatalf("live list: %v %d", err, resp.Status)
			}
			srvBody = string(resp.Body)
		}
		loc := localWrite(http.MethodGet, "/api/notes", "")
		if loc.Code != 200 {
			t.Fatalf("local list: %d %s", loc.Code, loc.Body.String())
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Fatalf("local list content-type: %q", lct)
		}
		if normalizeETag(loc.Header().Get("ETag")) != "weak" {
			t.Fatalf("the list must carry the weak validator (the etag()-wrapped route)")
		}
		var sv, lv any
		_ = json.Unmarshal([]byte(srvBody), &sv)
		_ = json.Unmarshal(loc.Body.Bytes(), &lv)
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("the list JSON divergence at %s\n  server: %.500s\n  local : %.500s", d, srvBody, loc.Body.String())
		}

		// The fragments (byte-exact).
		assertFragment("the archive (EN)", "/api/notes/archive")
		assertFragment("the archive page 1", "/api/notes/archive?offset=0&limit=1")
		assertFragment("the archive anchored", "/api/notes/archive?anchor="+fixSticky)
		assertFragment("the archive before now", "/api/notes/archive?before="+time.Now().UTC().Format("2006-01-02T15:04:05Z"))
		assertFragment("the archive before the dawn", "/api/notes/archive?before=2001-01-01T00:00:00Z")
		assertFragment("the attach button (a free note)", "/api/notes/attach?note_id="+fixChecklist)
		assertFragment("the attach picker", "/api/notes/attach-picker?note_id="+fixChecklist)
		assertFragment("the attach 404 (an unknown note)", "/api/notes/attach?note_id=11111111-1111-4111-8111-111111111111")
		assertFragment("the picker 404 (an unknown note)", "/api/notes/attach-picker?note_id=11111111-1111-4111-8111-111111111111")
		// M35 (the 0040 close, the M34 consumption): the FLAGGED fragments —
		// the compact face's own picker GET + the cancel's attach GET arrive
		// with ?dashboard=1 (+ the optional mode echo, exactly the web's own
		// query reads) and render face-aware URLs (the echo on the option
		// buttons' hx-patch + the cancel's hx-get + the widget's own
		// detach/paperclip links); the byte-compare pins the twin's echo
		// arms. The unflagged renders above keep the historical bytes.
		assertFragment("the flagged attach picker (the compact face's echo)", "/api/notes/attach-picker?note_id="+fixChecklist+"&dashboard=1")
		assertFragment("the flagged attach picker (the mode echo)", "/api/notes/attach-picker?note_id="+fixChecklist+"&dashboard=1&mode=list")
		assertFragment("the flagged attach button (a free note's echo)", "/api/notes/attach?note_id="+fixChecklist+"&dashboard=1")

		// The FA arm: flip the language, re-capture the chrome (decision 82),
		// compare the FA fragments, restore.
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (FA): %v", err)
		}
		assertFragment("the archive (FA)", "/api/notes/archive")
		assertFragment("the attach picker (FA)", "/api/notes/attach-picker?note_id="+fixChecklist)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore): %v", err)
		}

		// The htmx LIST arm is a Lane C surface: the HX-Request headed GET
		// must fall through to the live server (the widget HTML).
		req := httptest.NewRequest(http.MethodGet, "/api/notes?mode=note", nil)
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `id="notebook"`) {
			t.Fatalf("the htmx list arm must ride Lane C (the widget HTML), got %d %.200s", rec.Code, rec.Body.String())
		}

		// The archive's 400 grammar (live vs local).
		for _, q := range []string{
			"/api/notes/archive?offset=-1", "/api/notes/archive?offset=abc",
			"/api/notes/archive?limit=0", "/api/notes/archive?limit=101", "/api/notes/archive?limit=x",
			"/api/notes/archive?anchor=nope",
			"/api/notes/archive?before=not-a-date", "/api/notes/archive?before=1999-01-01T00:00:00Z",
		} {
			assertFragment("the 400 arm "+q, q)
		}
	})

	// =====================================================================
	// THE LIFECYCLE
	// =====================================================================
	t.Run("create_replay_and_guards", func(t *testing.T) {
		// CREATE a note with the full field set.
		rec := mustLocal(t, http.MethodPost, "/api/notes",
			`{"kind":"note","title":"S22 battery note","content":"**Bold** quick note with a [link](https://x.example) and a task:\n- [ ] first\n- [x] done","color":"green","sticky":true,"note_date":"2026-12-08"}`, http.StatusCreated)
		body := dec(t, rec)
		id, _ := body["id"].(string)
		if id == "" || body["ok"] != true {
			t.Fatalf("the create's response shape {ok,id}: %s", rec.Body.String())
		}
		// The mirror row: the trimmed content + the palette + the pin.
		mrow := mirrorNotes(t)[id]
		if mrow == nil {
			t.Fatalf("the create must land in the mirror")
		}
		if mrow["content"] != "**Bold** quick note with a [link](https://x.example) and a task:\n- [ ] first\n- [x] done" ||
			mrow["color"] != "green" || fmt.Sprint(mrow["sticky"]) != "1" || mrow["note_date"] != "2026-12-08" {
			t.Fatalf("the mirror row after the create: %+v", mrow)
		}
		// One queued op.
		ops, _ := mirror.ListOutbox(ctx)
		if len(ops) != 1 || ops[0].Entity != "quick_note.create" {
			t.Fatalf("the create's op: %+v", ops)
		}
		// Drain → the live row must match the mirror's.
		drainAll(t)
		live, _ := liveNotes(t)
		lrow := live[id]
		if lrow == nil {
			t.Fatalf("the drained create must be on the server")
		}
		for _, k := range []string{"kind", "title", "content", "color", "sticky", "note_date", "sort_order"} {
			if fmt.Sprint(lrow[k]) != fmt.Sprint(mrow[k]) {
				t.Errorf("the drained row's %s: server %v vs mirror %v", k, lrow[k], mrow[k])
			}
		}

		// THE REPLAY (the same body + id): 200 with the SAME {ok,id} body,
		// no new op, no duplicate row.
		rec = mustLocal(t, http.MethodPost, "/api/notes",
			`{"kind":"note","id":"`+id+`","content":"S22 battery note replay"}`, http.StatusOK)
		rbody := dec(t, rec)
		if rbody["id"] != id || rbody["ok"] != true {
			t.Fatalf("the replay's response: %s", rec.Body.String())
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the replay must enqueue nothing, has %d", n)
		}
		if rows, _ := liveNotes(t); len(rows) != fixTotal+1 {
			t.Fatalf("the replay must not duplicate: %d rows", len(rows))
		}

		// THE FOREIGN ID (a mirror-level row under another user): 409.
		if _, err := mirror.DB().ExecContext(ctx,
			`INSERT INTO quick_notes (id, user_id, kind, title, content, created_at, updated_at)
			 VALUES ('22222222-2222-4222-8222-222222222222', '33333333-3333-4333-8333-333333333333', 'note', 'foreign', 'x', ?, ?)`,
			"2026-01-01T00:00:00.000Z", "2026-01-01T00:00:00.000Z"); err != nil {
			t.Fatal(err)
		}
		rec = localWrite(http.MethodPost, "/api/notes", `{"kind":"note","id":"22222222-2222-4222-8222-222222222222","content":"foreign claim"}`)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "id_conflict") {
			t.Fatalf("the foreign-id verdict: %d %s", rec.Code, rec.Body.String())
		}

		// A LIST create: the lines split server-side into items.
		rec = mustLocal(t, http.MethodPost, "/api/notes",
			`{"kind":"list","title":"S22 battery list","content":"first item\nsecond item\n\nthird item"}`, http.StatusCreated)
		lbody := dec(t, rec)
		listID, _ := lbody["id"].(string)
		mrow = mirrorNotes(t)[listID]
		var items []any
		if err := json.Unmarshal([]byte(mrow["content"].(string)), &items); err != nil || len(items) != 3 {
			t.Fatalf("the list create's split items: %v (%s)", err, mrow["content"])
		}
		drainAll(t)
		// The create's server twin re-splits the raw body and mints its OWN
		// item uuids (the route's own semantics) — the PULL then converges
		// the mirror onto the server's row (the same user-visible items).
		pullAll()
		live2, _ := liveNotes(t)
		lrow2 := live2[listID]
		mrow = mirrorNotes(t)[listID]
		if lrow2["content"] != mrow["content"] {
			t.Fatalf("the list's content must converge after the pull: server %s vs mirror %s", lrow2["content"], mrow["content"])
		}
		var liveItems []map[string]any
		_ = json.Unmarshal([]byte(lrow2["content"].(string)), &liveItems)
		if len(liveItems) != 3 || liveItems[0]["t"] != "first item" || liveItems[2]["t"] != "third item" {
			t.Fatalf("the server's split items: %s", lrow2["content"])
		}
		// The list's color: the LIST INSERT carries no color column — the
		// table default answers ('yellow').
		if mrow["color"] != "yellow" || lrow2["color"] != "yellow" {
			t.Fatalf("the list's color: mirror %v server %v", mrow["color"], lrow2["color"])
		}
	})

	t.Run("patch_fields_and_nulls", func(t *testing.T) {
		// A fresh note to patch (created + drained, so the patch is its own op).
		rec := mustLocal(t, http.MethodPost, "/api/notes", `{"kind":"note","content":"S22 patch target"}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		drainAll(t)

		// The full patch: title/content/color/sticky/note_date.
		mustLocal(t, http.MethodPatch, "/api/notes/"+id,
			`{"title":"S22 patched","content":"patched body","color":"pink","sticky":true,"note_date":"2026-12-09"}`, http.StatusOK)
		// THE NULLS-CLEAR ARMS (the S21 lesson): project_id:null detaches,
		// note_date:null clears.
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"note_date":null,"project_id":null}`, http.StatusOK)
		// done on a FREE note is IGNORED (not an error, not applied).
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"done":true}`, http.StatusOK)
		drainAll(t)
		live, _ := liveNotes(t)
		lrow := live[id]
		if lrow == nil {
			t.Fatalf("the patched note must be live")
		}
		if lrow["title"] != "S22 patched" || lrow["content"] != "patched body" || lrow["color"] != "pink" || fmt.Sprint(lrow["sticky"]) != "1" {
			t.Fatalf("the patched row: %+v", lrow)
		}
		if lrow["note_date"] != nil {
			t.Fatalf("note_date:null must clear: %v", lrow["note_date"])
		}
		if fmt.Sprint(lrow["done"]) != "0" {
			t.Fatalf("done on a free note must be ignored: %v", lrow["done"])
		}

		// THE PROJECT-LINKED done: the server's core reads the row BEFORE
		// the SET build (cores.ts:96-99), so a done riding the SAME body as
		// the FIRST attach is ignored (n.project_id is still null at the
		// check) — a follow-up done applies once the attach has landed.
		projID := ""
		{
			code, body := liveJSON(t, http.MethodGet, "/api/projects", nil)
			if code != 200 {
				t.Fatalf("projects list: %d", code)
			}
			for _, it := range body["projects"].([]any) {
				row, _ := it.(map[string]any)
				if row["title"] == "Localnode Kanban Project" {
					projID, _ = row["id"].(string)
				}
			}
		}
		if projID == "" {
			t.Fatal("the localnode's Kanban project fixture is missing")
		}
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"project_id":"`+projID+`","done":true}`, http.StatusOK)
		drainAll(t)
		attachedRow, _ := liveNotes(t)
		if row := attachedRow[id]; row["project_id"] != projID || fmt.Sprint(row["done"]) != "0" {
			t.Fatalf("the same-body attach+done: done must ride the PRE-read law (ignored), got %+v", row)
		}
		// The follow-up done applies (the attach has landed on both sides).
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"done":true}`, http.StatusOK)
		drainAll(t)
		doneRow, _ := liveNotes(t)
		if row := doneRow[id]; fmt.Sprint(row["done"]) != "1" {
			t.Fatalf("the follow-up done must apply: %+v", row)
		}

		// THE DETACH (null) + done stops applying.
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"project_id":null,"done":false}`, http.StatusOK)
		drainAll(t)
		detachedRow, _ := liveNotes(t)
		if row := detachedRow[id]; row["project_id"] != nil {
			t.Fatalf("the detach must clear the attach: %+v", row)
		}

		// M35 (the web's M34 find, mirrored): the htmx form bridge ships the
		// detach as the LITERAL STRING "null" (and an empty form value
		// arrives the same way) — patchNoteSchema's z.preprocess bridges both
		// to real null at the schema level; the desktop's parseQnPatch
		// bridges them identically (the qnReadBody form arm marshals the
		// same strings). The arm: re-attach, then detach through the STRING
		// — the parse must accept it (never the pre-fix 400) and the drained
		// truth must land.
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"project_id":"`+projID+`"}`, http.StatusOK)
		drainAll(t)
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"project_id":"null"}`, http.StatusOK)
		drainAll(t)
		bridgeRow, _ := liveNotes(t)
		if row := bridgeRow[id]; row["project_id"] != nil {
			t.Fatalf("the null-string bridge: the literal string 'null' must detach (the htmx form-bridge class the web recorded): %+v", row)
		}

		// THE UNOWNED PROJECT: 400 project_not_found (STATUS_BY_CODE).
		rec = localWrite(http.MethodPatch, "/api/notes/"+id, `{"project_id":"44444444-4444-4444-8444-444444444444"}`)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "project_not_found") {
			t.Fatalf("the unowned attach: %d %s", rec.Code, rec.Body.String())
		}

		// THE NOT-FOUND PATCH.
		rec = localWrite(http.MethodPatch, "/api/notes/55555555-5555-4555-8555-555555555555", `{"title":"x"}`)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "not_found") {
			t.Fatalf("the unknown note patch: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("items_toggle_remove_and_convergence", func(t *testing.T) {
		// The fixture checklist (pulled).
		row := mirrorNotes(t)[fixChecklist]
		var items []map[string]any
		_ = json.Unmarshal([]byte(row["content"].(string)), &items)
		if len(items) == 0 {
			t.Fatalf("the fixture checklist's items: %s", row["content"])
		}
		firstItem, _ := items[0]["id"].(string)

		// ADD (multi-line, blank lines swallowed).
		mustLocal(t, http.MethodPost, "/api/notes/list/"+fixChecklist, `{"text":"battery item one\n\nbattery item two"}`, http.StatusOK)
		mrow := mirrorNotes(t)[fixChecklist]
		var after []map[string]any
		_ = json.Unmarshal([]byte(mrow["content"].(string)), &after)
		if len(after) != len(items)+2 {
			t.Fatalf("the add must append 2 items: %d → %d", len(items), len(after))
		}

		// TOGGLE the first item (done:1) + the new one (done:"1" — the
		// string arm of the toggle grammar).
		mustLocal(t, http.MethodPatch, "/api/notes/list/"+firstItem, `{"done":1}`, http.StatusOK)
		newID, _ := after[len(after)-1]["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/notes/list/"+newID, `{"done":"1"}`, http.StatusOK)

		// REMOVE the other new item.
		midID, _ := after[len(after)-2]["id"].(string)
		mustLocal(t, http.MethodDelete, "/api/notes/list/"+midID, "", http.StatusOK)

		// THE CONVERGENCE: drain → the server's content IS the local content
		// (the item-content-patch law: the full restatement, local item ids).
		mrow = mirrorNotes(t)[fixChecklist]
		drainAll(t)
		live, _ := liveNotes(t)
		lrow := live[fixChecklist]
		if lrow["content"] != mrow["content"] {
			t.Fatalf("the items' content must converge:\n  server: %s\n  mirror: %s", lrow["content"], mrow["content"])
		}
		// The pull re-serves the same row (idempotent).
		pullAll()
		if row2 := mirrorNotes(t)[fixChecklist]; row2["content"] != mrow["content"] {
			t.Fatalf("the pull must keep the converged content: %s", row2["content"])
		}

		// THE 404s: an unknown item + an unknown note.
		rec := localWrite(http.MethodPatch, "/api/notes/list/66666666-6666-4666-8666-666666666666", `{"done":1}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the unknown item toggle: %d %s", rec.Code, rec.Body.String())
		}
		rec = localWrite(http.MethodPost, "/api/notes/list/77777777-7777-4777-8777-777777777777", `{"text":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the unknown note add: %d %s", rec.Code, rec.Body.String())
		}
		// ADD to a NOTE (kind mismatch): 404.
		rec = localWrite(http.MethodPost, "/api/notes/list/"+fixSticky, `{"text":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the add to a plain note: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("m36_item_add_lane_b", func(t *testing.T) {
		// M36/S2 (the append's Lane B flip — the web's notesComposeUrl()
		// carry at v0.4.1.82): the composer's + in list mode POSTs
		// /api/notes/list/:id?dashboard=1&mode=list + HX-Request
		// (form-encoded, the composer's own wire). The FLAGGED arm owns
		// here (Lane B): the S16 core write + the COMPACT re-render with
		// the mode echo; the UNFLAGGED shape stays the JSON arm (the
		// whiteboard pane's Lane C surface).
		req := httptest.NewRequest(http.MethodPost, "/api/notes/list/"+fixChecklist+"?dashboard=1&mode=list", strings.NewReader("text=M36+item+one%0AM36+item+two"))
		req.Header.Set("HX-Request", "true")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("the flagged item-add: %d %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "notebook-dash-wrap") {
			t.Fatalf("the flagged item-add must answer the COMPACT widget (the dashboard wrapper)")
		}
		if strings.Contains(body, "note-view-radio") {
			t.Fatalf("the flagged item-add must never render the full notebook's radios")
		}
		if !strings.Contains(body, `name="kind" value="list"`) {
			t.Fatalf("the flagged item-add must echo the composer's LIST mode (the mode echo)")
		}
		if !strings.Contains(body, "M36 item one") {
			t.Fatalf("the appended item must ride the compact re-render")
		}
		// the mirror row carries the two items (the S16 core write)
		mrow := mirrorNotes(t)[fixChecklist]
		if !strings.Contains(fmt.Sprint(mrow["content"]), "M36 item one") || !strings.Contains(fmt.Sprint(mrow["content"]), "M36 item two") {
			t.Fatalf("the mirror content after the flagged item-add: %v", mrow["content"])
		}
		// the outbox carries the content restatement (the
		// item-content-patch law — a patch op, not a create overlay:
		// the fixture row is server-born)
		ops, _ := mirror.ListOutbox(ctx)
		found := false
		for _, op := range ops {
			if op.Entity == "quick_note.patch" && strings.Contains(op.Payload, "M36 item one") {
				found = true
			}
		}
		if !found {
			t.Fatalf("the flagged item-add must queue the content restatement: %+v", ops)
		}
		drainAll(t)
		live, _ := liveNotes(t)
		if lrow := live[fixChecklist]; !strings.Contains(fmt.Sprint(lrow["content"]), "M36 item one") {
			t.Fatalf("the server truth after the drain: %v", lrow["content"])
		}
		// the UNFLAGGED twin stays the JSON arm (the pane's Lane C shape):
		// the same POST without the flag answers {ok:true} JSON.
		rec2 := localWrite(http.MethodPost, "/api/notes/list/"+fixChecklist, `{"text":"m36 unflagged tail"}`)
		if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), `"ok":true`) {
			t.Fatalf("the unflagged item-add: %d %s", rec2.Code, rec2.Body.String())
		}
		// drain the tail (the battery's own convergence law)
		drainAll(t)
	})

	t.Run("reorder_and_delete_restore", func(t *testing.T) {
		// Three fresh notes (A, B, C) — created + drained.
		var ids []string
		for _, n := range []string{"S22 rA", "S22 rB", "S22 rC"} {
			rec := mustLocal(t, http.MethodPost, "/api/notes", `{"kind":"note","content":"`+n+`"}`, http.StatusCreated)
			id, _ := dec(t, rec)["id"].(string)
			ids = append(ids, id)
		}
		drainAll(t)

		// REORDER: the client ships the visual order (A, C, B) + a STRAY id —
		// the visual top gets the highest sort_order.
		stray := "88888888-8888-4888-8888-888888888888"
		mustLocal(t, http.MethodPost, "/api/notes/reorder",
			`{"ids":["`+ids[0]+`","`+ids[2]+`","`+ids[1]+`","`+stray+`"]}`, http.StatusOK)
		drainAll(t)
		// The live list's order: ids[0] (top) first, then ids[2], then ids[1]
		// — the DESC render puts the visual top first.
		code, body := liveJSON(t, http.MethodGet, "/api/notes", nil)
		if code != 200 {
			t.Fatalf("live list: %d", code)
		}
		var order []string
		for _, it := range body["notes"].([]any) {
			row, _ := it.(map[string]any)
			id, _ := row["id"].(string)
			for _, want := range ids {
				if id == want {
					order = append(order, id)
				}
			}
		}
		// The battery's own three land above the fixtures (their sort_order
		// is the highest); their relative order is the assertion.
		if len(order) != 3 || order[0] != ids[0] || order[1] != ids[2] || order[2] != ids[1] {
			t.Fatalf("the reordered live order: %v (want %s,%s,%s)", order, ids[0], ids[2], ids[1])
		}

		// DELETE: {ok,id,soft:true} — the row leaves the live list.
		rec := mustLocal(t, http.MethodDelete, "/api/notes/"+ids[0], "", http.StatusOK)
		dbody := dec(t, rec)
		if dbody["soft"] != true || dbody["id"] != ids[0] {
			t.Fatalf("the delete's response: %s", rec.Body.String())
		}
		// The DELETE is owned EVEN with the htmx header (the route has no
		// isHtmx branch — the samples' own pin).
		req := httptest.NewRequest(http.MethodDelete, "/api/notes/"+ids[2], nil)
		req.Header.Set("HX-Request", "true")
		htmxRec := httptest.NewRecorder()
		rt.ServeHTTP(htmxRec, req)
		if htmxRec.Code != http.StatusOK || !strings.Contains(htmxRec.Body.String(), `"soft":true`) {
			t.Fatalf("the htmx-headed delete must stay owned (no isHtmx branch on the route): %d %s", htmxRec.Code, htmxRec.Body.String())
		}
		// A second delete of the same note: 404 (already trashed).
		rec = localWrite(http.MethodDelete, "/api/notes/"+ids[0], "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the re-delete: %d %s", rec.Code, rec.Body.String())
		}
		drainAll(t)
		live, _ := liveNotes(t)
		if _, has := live[ids[0]]; has {
			t.Fatalf("the deleted note must be gone from the live list")
		}
		if _, has := live[ids[2]]; has {
			t.Fatalf("the htmx-headed delete must have deleted too")
		}

		// RESTORE: the note returns; a restore of a LIVE note: 404.
		mustLocal(t, http.MethodPost, "/api/notes/"+ids[0]+"/restore", "", http.StatusOK)
		drainAll(t)
		if live, _ = liveNotes(t); live[ids[0]] == nil {
			t.Fatalf("the restored note must be back")
		}
		rec = localWrite(http.MethodPost, "/api/notes/"+ids[0]+"/restore", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the restore of a live note: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("move_idea_and_todo", func(t *testing.T) {
		// A fresh note to move.
		rec := mustLocal(t, http.MethodPost, "/api/notes",
			`{"kind":"note","content":"S22 move me to ideas\n\nbody line"}`, http.StatusCreated)
		ideaID, _ := dec(t, rec)["id"].(string)
		rec = mustLocal(t, http.MethodPost, "/api/notes", `{"kind":"note","content":"S22 move me to todos"}`, http.StatusCreated)
		todoID, _ := dec(t, rec)["id"].(string)

		// MOVE to idea: {ok,id,target}.
		rec = mustLocal(t, http.MethodPost, "/api/notes/"+ideaID+"/move", `{"target":"idea"}`, http.StatusOK)
		mbody := dec(t, rec)
		if mbody["target"] != "idea" || mbody["id"] != ideaID {
			t.Fatalf("the move's response: %s", rec.Body.String())
		}
		// MOVE to todo.
		mustLocal(t, http.MethodPost, "/api/notes/"+todoID+"/move", `{"target":"todo"}`, http.StatusOK)
		// The local rows soft-delete (the note leaves the notebook); NO
		// local destination row (the server creates it — the one-op design).
		for _, id := range []string{ideaID, todoID} {
			var deletedAt *string
			if err := mirror.DB().QueryRowContext(ctx, `SELECT deleted_at FROM quick_notes WHERE id = ?`, id).Scan(&deletedAt); err != nil || deletedAt == nil {
				t.Fatalf("the moved note %s must be soft-deleted locally: %v %v", id, err, deletedAt)
			}
		}
		drainAll(t)

		// THE SERVER TRUTH: the destination rows exist with the move's own
		// shapes (a spark project titled by the first line; a quadrant-1
		// task), and the notes are trashed server-side.
		foundIdea := false
		{
			// The DEFAULT projects list excludes sparks (index.ts:132 —
			// they live on the Ideas shelf); the spark view names them.
			code, body := liveJSON(t, http.MethodGet, "/api/projects?status=spark", nil)
			if code != 200 {
				t.Fatalf("projects list: %d", code)
			}
			for _, it := range body["projects"].([]any) {
				row, _ := it.(map[string]any)
				if row["title"] == "S22 move me to ideas" {
					if row["status"] != "spark" {
						t.Fatalf("the moved idea's status: %v", row["status"])
					}
					foundIdea = true
				}
			}
		}
		if !foundIdea {
			t.Fatal("the move-to-idea must create the spark project")
		}
		foundTodo := false
		{
			code, body := liveJSON(t, http.MethodGet, "/api/sadhana", nil)
			if code != 200 {
				t.Fatalf("board read: %d", code)
			}
			tasks, _ := body["tasks"].(map[string]any)
			for _, arr := range tasks {
				for _, it := range arr.([]any) {
					row, _ := it.(map[string]any)
					if row["title"] == "S22 move me to todos" {
						foundTodo = true
					}
				}
			}
		}
		if !foundTodo {
			t.Fatal("the move-to-todo must create the quadrant-1 task")
		}
		live, _ := liveNotes(t)
		if _, has := live[ideaID]; has {
			t.Fatal("the moved note must be gone from the live list")
		}

		// THE 404: a move of an unknown note.
		rec = localWrite(http.MethodPost, "/api/notes/99999999-9999-4999-8999-999999999999/move", `{"target":"idea"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("the unknown-note move: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("the_id_window_cancel_out", func(t *testing.T) {
		// create → patch → delete BEFORE the drain: the family cancels, the
		// server never sees the note (the never-synced rule).
		rec := mustLocal(t, http.MethodPost, "/api/notes", `{"kind":"note","content":"S22 never ships"}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/notes/"+id, `{"title":"S22 never ships (edited)"}`, http.StatusOK)
		mustLocal(t, http.MethodDelete, "/api/notes/"+id, "", http.StatusOK)
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			rows, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the cancel-out must empty the queue, has %d: %+v", n, rows)
		}
		var deletedAt *string
		if err := mirror.DB().QueryRowContext(ctx, `SELECT deleted_at FROM quick_notes WHERE id = ?`, id).Scan(&deletedAt); err != nil || deletedAt == nil {
			t.Fatalf("the canceled note rides the local trash (soft-deleted, the 7-day age-out owns it): %v %v", err, deletedAt)
		}
		drainAll(t)
		if live, _ := liveNotes(t); live[id] != nil {
			t.Fatal("the canceled note must never reach the server")
		}

		// THE OVERLAY (a create + a field patch, then the drain): the create
		// ships the user's final intent — ONE op.
		rec = mustLocal(t, http.MethodPost, "/api/notes", `{"kind":"note","content":"S22 overlay body"}`, http.StatusCreated)
		id2, _ := dec(t, rec)["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/notes/"+id2, `{"title":"S22 overlay title","color":"blue"}`, http.StatusOK)
		ops, _ := mirror.ListOutbox(ctx)
		if len(ops) != 1 || ops[0].Entity != "quick_note.create" {
			t.Fatalf("the overlay: the create absorbs the patch (ONE op), has %d: %+v", len(ops), ops)
		}
		var payload map[string]any
		_ = json.Unmarshal([]byte(ops[0].Payload), &payload)
		if payload["title"] != "S22 overlay title" || payload["color"] != "blue" || payload["content"] != "S22 overlay body" {
			t.Fatalf("the overlaid create's payload: %s", ops[0].Payload)
		}
		drainAll(t)
		live, _ := liveNotes(t)
		lrow := live[id2]
		if lrow == nil || lrow["title"] != "S22 overlay title" || lrow["color"] != "blue" {
			t.Fatalf("the overlaid create's server row: %+v", lrow)
		}
	})

	t.Run("the_400_arms", func(t *testing.T) {
		cases := []struct {
			name, method, path, body string
		}{
			{"empty content", http.MethodPost, "/api/notes", `{"kind":"note","content":"   "}`},
			{"bad kind", http.MethodPost, "/api/notes", `{"kind":"sticky","content":"x"}`},
			{"long title", http.MethodPost, "/api/notes", `{"kind":"note","title":"` + strings.Repeat("t", 121) + `","content":"x"}`},
			{"non-uuid project", http.MethodPost, "/api/notes", `{"kind":"note","content":"x","project_id":"nope"}`},
			{"bad color", http.MethodPost, "/api/notes", `{"kind":"note","content":"x","color":"mauve"}`},
			{"bad note_date", http.MethodPost, "/api/notes", `{"kind":"note","content":"x","note_date":"Dec 8"}`},
			{"sticky not a bool", http.MethodPost, "/api/notes", `{"kind":"note","content":"x","sticky":"yes"}`},
			{"patch title null (not nullable)", http.MethodPatch, "/api/notes/" + fixSticky, `{"title":null}`},
			{"patch bad color", http.MethodPatch, "/api/notes/" + fixSticky, `{"color":"mauve"}`},
			{"patch bad note_date", http.MethodPatch, "/api/notes/" + fixSticky, `{"note_date":"Dec 8"}`},
			{"patch done as string", http.MethodPatch, "/api/notes/" + fixSticky, `{"done":"true"}`},
			{"toggle done bool", http.MethodPatch, "/api/notes/list/00000000-0000-4000-8000-000000000000", `{"done":true}`},
			{"toggle done 2", http.MethodPatch, "/api/notes/list/00000000-0000-4000-8000-000000000000", `{"done":2}`},
			{"toggle done bad string", http.MethodPatch, "/api/notes/list/00000000-0000-4000-8000-000000000000", `{"done":"yes"}`},
			{"toggle done missing", http.MethodPatch, "/api/notes/list/00000000-0000-4000-8000-000000000000", `{}`},
			{"add text empty", http.MethodPost, "/api/notes/list/" + fixChecklist, `{"text":""}`},
			{"add text missing", http.MethodPost, "/api/notes/list/" + fixChecklist, `{}`},
			{"reorder ids missing", http.MethodPost, "/api/notes/reorder", `{}`},
			{"reorder non-uuid", http.MethodPost, "/api/notes/reorder", `{"ids":["nope"]}`},
			{"move bad target", http.MethodPost, "/api/notes/" + fixSticky + "/move", `{"target":"project"}`},
			{"move missing target", http.MethodPost, "/api/notes/" + fixSticky + "/move", `{}`},
		}
		for _, tc := range cases {
			loc := localWrite(tc.method, tc.path, tc.body)
			srvStatus, srvBody := 0, ""
			var srvPayload []byte
			if tc.body != "" {
				srvPayload = []byte(tc.body)
			}
			resp, err := client.RequestFresh(ctx, tc.method, tc.path, srvPayload)
			if err != nil {
				if se, ok := err.(*api.StatusError); ok {
					srvStatus, srvBody = se.Status, se.Body
				} else {
					t.Fatalf("[%s] live: %v", tc.name, err)
				}
			} else {
				srvStatus, srvBody = resp.Status, string(resp.Body)
			}
			if loc.Code != srvStatus {
				t.Errorf("[%s] status: local %d (%s) vs live %d (%s)", tc.name, loc.Code, loc.Body.String(), srvStatus, srvBody)
				continue
			}
			if srvStatus == 400 && loc.Body.String() != srvBody {
				t.Errorf("[%s] the 400 body: local %s vs live %s", tc.name, loc.Body.String(), srvBody)
			}
		}
	})

	t.Run("the_htmx_write_arms_ride_lane_c", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/notes?mode=note", strings.NewReader(`kind=note&title=&content=htmx+arm`))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		// The fresh htmx create answers 201 with the widget HTML
		// (quicknotes.ts:205 — only the replay arm answers 200).
		if rec.Code != 201 || !strings.Contains(rec.Body.String(), `id="notebook"`) {
			t.Fatalf("the htmx create must ride Lane C (the widget HTML at 201), got %d %.200s", rec.Code, rec.Body.String())
		}
		// Clean the server-side row up.
		live, _ := liveNotes(t)
		for _, row := range live {
			if row["content"] == "htmx arm" {
				if _, err := client.RequestFresh(ctx, http.MethodDelete, "/api/notes/"+row["id"].(string), nil); err != nil {
					t.Fatalf("htmx cleanup: %v", err)
				}
			}
		}
	})

	t.Run("the_cold_mirror_falls_through", func(t *testing.T) {
		cold, err := store.Open(t.TempDir() + "/cold.db")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		coldRt, err := router.New(router.Options{Client: client, Local: coldReg})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/notes", strings.NewReader(`{"kind":"note","content":"cold passthrough"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		coldRt.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the cold passthrough must reach the live server (201), got %d %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["ok"] != true {
			t.Fatalf("the cold passthrough must answer the server's create: %s", rec.Body.String())
		}
		if id, _ := body["id"].(string); id != "" {
			if _, err := client.RequestFresh(ctx, http.MethodDelete, "/api/notes/"+id, nil); err != nil {
				t.Fatalf("cold cleanup: %v", err)
			}
		}
	})
}
