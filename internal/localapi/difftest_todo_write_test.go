package localapi

// difftest_todo_write_test.go — THE S20 DIFFERENTIAL WRITE BATTERY (spec
// §14.3 + §15A row S20's exit check): the To-do writes flow through the REAL
// Lane B (the router → the handlers → the write cores + the mirror apply +
// EnqueueCoalesced in ONE transaction), the outbox drains against the REAL
// server at SYNC_REF, and THE SERVER STATE READ BACK THROUGH THE REAL API IS
// THE ASSERTION (the §14.3 rule — the local writes must land exactly like
// the online ones would).
//
// The battery's own arms, each ending with drainAll + the outbox-empty check:
//
//      the task lifecycle      create (the overlay proof: the follow-up patch
//                              rides the queued create — ONE op), patch, the
//                              pinned/progress residual, complete/uncomplete,
//                              move, reorder, soft-delete/restore, hard-delete;
//      the journal             the /notes create (the text+ts echo), the edit,
//                              the delete, the /updates twins, the legacy clear;
//      the quadrants           rename/style (the upsert + preserve semantics),
//                              the restore-default, the quadrant reorder;
//      the clears              the archive purge (the count + the server truth),
//                              the recurrence-history clear;
//      the id-window arm       create → patch → delete before the drain: the
//                              family cancels and the server NEVER sees the task;
//      the fragment arms       GET /tasks/:id/edit + GET /tasks/:id/updates,
//                              byte-exact live vs local (the S19 rule 6), EN and
//                              the FA arm (the settings flip + the chrome
//                              re-capture — decision 82's freshness model);
//      the response parity     every arm's local response status + key set is
//                              the samples' pin (todo.json's write arms);
//      the htmx arms           the HX-Request write variants ride Lane C (the
//                              S15/S19 law — the page never sends them);
//      the cold mirror         a cold store falls through to the live server.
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
	"strconv"
	"strings"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
)

func TestS20DifferentialTodoWrites(t *testing.T) {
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
	// boardTasks reads the LIVE board's task rows flat (id → row). The
	// tasks-by-quadrant rows carry NO quadrant field (the array key IS the
	// quadrant — quadrants.ts:33-57), so the helper injects it for the
	// move/reorder assertions (a read-back normalization, not a contract).
	boardTasks := func(t *testing.T) map[string]map[string]any {
		t.Helper()
		code, board := liveJSON(t, http.MethodGet, "/api/sadhana", nil)
		if code != 200 {
			t.Fatalf("board read: %d", code)
		}
		out := map[string]map[string]any{}
		tasks, _ := board["tasks"].(map[string]any)
		for q, arr := range tasks {
			quad, _ := strconv.ParseFloat(q, 64)
			for _, it := range arr.([]any) {
				row, _ := it.(map[string]any)
				id, _ := row["id"].(string)
				row["quadrant"] = quad
				out[id] = row
			}
		}
		return out
	}
	// findByTitle returns nil when absent (the "must be gone" arms);
	// byTitle fatals when the row MUST exist.
	findByTitle := func(t *testing.T, title string) map[string]any {
		t.Helper()
		for _, row := range boardTasks(t) {
			if row["title"] == title {
				return row
			}
		}
		return nil
	}
	byTitle := func(t *testing.T, title string) map[string]any {
		t.Helper()
		if row := findByTitle(t, title); row != nil {
			return row
		}
		t.Fatalf("no server task titled %q", title)
		return nil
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

	// =====================================================================
	// THE TASK LIFECYCLE
	// =====================================================================
	t.Run("create_patch_overlay_and_lifecycle", func(t *testing.T) {
		// CREATE through the real Lane B (the handler mints the client id).
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 write battery task","quadrant":2,"emoji":"🧪","note":"first","tags":["w","p"]}`, http.StatusCreated)
		body := dec(t, rec)
		id, _ := body["id"].(string)
		if id == "" || body["ok"] != true {
			t.Fatalf("the create's response shape {ok,id}: %s", rec.Body.String())
		}

		// PATCH while the create is queued: the overlay absorbs the
		// create-schema fields — ONE op in the queue, the residual pinned
		// patch rides its own.
		mustLocal(t, http.MethodPatch, "/api/sadhana/tasks/"+id,
			`{"title":"S20 write battery task (edited)","fuzzy":"week","pinned":true,"progress":"in_progress"}`, http.StatusOK)
		rows, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 2 {
			t.Fatalf("the overlay: the create + the pinned residual, has %d: %+v", len(rows), rows)
		}
		if rows[0].Entity != "sadhana_task.create" || rows[1].Entity != "sadhana_task.patch" {
			t.Fatalf("the overlay's ops: %+v", rows)
		}

		// THE PAGE MODAL'S NULLS-CLEAR BODY (the S21 probe's find, pinned):
		// the edit dialog always sends fuzzy: null + the deadline nulls when
		// a task carries none — zod's .nullable() accepts them (the clear
		// arm); the S20 parser rejected the explicit null (every page-driven
		// edit 400'd at Lane B while the live server accepted the same body).
		mustLocal(t, http.MethodPatch, "/api/sadhana/tasks/"+id,
			`{"title":"S20 write battery task (edited)","recurring":false,"recur_type":null,"recur_config":"","fuzzy":null,"due_date":null,"due_time":null}`, http.StatusOK)
		if rows, _ = mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 2 {
			t.Fatalf("the nulls-clear patch must merge into the queued create's overlay (still 2 ops): %+v", rows)
		}

		// MOVE + REORDER the quadrant (the reorder carries the client id —
		// the server's ownedIds filter accepts it after the create lands).
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/move", `{"quadrant":3}`, http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/reorder",
			fmt.Sprintf(`{"quadrant":3,"ids":[%q]}`, id), http.StatusOK)

		// COMPLETE + UNCOMPLETE (the immediate archive + the revive).
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/complete", `{}`, http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/uncomplete", `{}`, http.StatusOK)

		// DRAIN: everything lands; the server truth read back.
		drainAll(t)
		row := byTitle(t, "S20 write battery task (edited)")
		if row["quadrant"] != float64(3) || row["pinned"] != true || row["progress"] != "in_progress" {
			t.Fatalf("the server truth: %+v", row)
		}
		// fuzzy: the nulls-clear arm cleared the earlier patch's "week" —
		// the clear landing server-side is that arm's own truth.
		if row["fuzzy"] != "" || row["done"] != false {
			t.Fatalf("the server truth (fuzzy cleared by the nulls arm/done): %+v", row)
		}
		tags, _ := row["tags"].([]any)
		if len(tags) != 2 {
			t.Fatalf("the create's tags must land: %+v", tags)
		}
	})

	// THE MAINTENANCE BUG REPORT ("you can't set Emojies for tasks"): the
	// web's z.string().max(N) counts UTF-16 UNITS (JS String.length — an
	// astral emoji counts 2, a Persian letter 1); the ported validators
	// counted BYTES, so every multi-codepoint emoji the picker offers
	// (VS16 pairs like ❤️, flags, keycaps, skin tones) and every Farsi
	// limit cut in half byte-wise 400'd at Lane B while the real server
	// accepted the same bodies. The fix rides store.JSUtf16Len; this arm
	// pins the parity against the LIVE server on exactly those shapes.
	t.Run("utf16_emoji_and_farsi_title_parity", func(t *testing.T) {
		faTitle := strings.Repeat("ی", 250) // 250 UTF-16 units, 500 bytes
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"`+faTitle+`","quadrant":4,"emoji":"❤️"}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		// The page's own emoji flow: pickE PATCHes {emoji} alone (2 units,
		// 8 bytes — the old byte check's rejection shape).
		mustLocal(t, http.MethodPatch, "/api/sadhana/tasks/"+id, `{"emoji":"🇮🇷"}`, http.StatusOK)
		drainAll(t)
		row := byTitle(t, faTitle)
		if row["emoji"] != "🇮🇷" {
			t.Fatalf("the patched emoji must survive the drain onto the live board: %+v", row["emoji"])
		}
	})

	t.Run("soft_delete_and_restore", func(t *testing.T) {
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 trash round-trip","quadrant":1}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		drainAll(t)

		// The soft delete: {ok,id,soft:true} — the samples' pin.
		rec = mustLocal(t, http.MethodDelete, "/api/sadhana/tasks/"+id, "", http.StatusOK)
		body := dec(t, rec)
		if body["ok"] != true || body["id"] != id || body["soft"] != true {
			t.Fatalf("the soft-delete shape: %s", rec.Body.String())
		}
		drainAll(t)
		if row := findByTitle(t, "S20 trash round-trip"); row != nil {
			t.Fatalf("the soft-deleted task must leave the live board: %+v", row)
		}
		// The restore: back on the board (the fresh updated_at makes it
		// delta-visible server-side).
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/restore", `{}`, http.StatusOK)
		drainAll(t)
		if row := byTitle(t, "S20 trash round-trip"); row == nil {
			t.Fatal("the restored task must be back on the live board")
		}
	})

	t.Run("hard_delete_and_the_404_arms", func(t *testing.T) {
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 hard delete target","quadrant":4}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/notes", `{"text":"goes with it"}`, http.StatusCreated)
		drainAll(t)

		rec = mustLocal(t, http.MethodDelete, "/api/sadhana/tasks/"+id+"/hard", "", http.StatusOK)
		body := dec(t, rec)
		if body["ok"] != true || body["id"] != id {
			t.Fatalf("the hard-delete shape: %s", rec.Body.String())
		}
		drainAll(t)
		for _, row := range boardTasks(t) {
			if row["title"] == "S20 hard delete target" {
				t.Fatal("the hard-deleted task must be gone server-side")
			}
		}

		// The 404 arms: an unknown id answers the server's shape on both
		// paths (the local arm is the errJson twin).
		for _, target := range []string{
			"/api/sadhana/tasks/00000000-0000-4000-8000-000000000000",
			"/api/sadhana/tasks/00000000-0000-4000-8000-000000000000/hard",
		} {
			liveCode, liveBody := liveJSON(t, http.MethodDelete, target, nil)
			rec := localWrite(http.MethodDelete, target, "")
			if rec.Code != liveCode || rec.Code != 404 {
				t.Fatalf("[%s] the 404 arm: local %d vs live %d", target, rec.Code, liveCode)
			}
			var localBody map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &localBody)
			if localBody["error"] != liveBody["error"] {
				t.Fatalf("[%s] the 404 body: local %v live %v", target, localBody, liveBody)
			}
		}
	})

	// =====================================================================
	// THE JOURNAL
	// =====================================================================
	t.Run("the_journal_family", func(t *testing.T) {
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 journal host","quadrant":1,"note":"the legacy note"}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)

		// The /notes create echoes text + ts (the page paints from it).
		rec = mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/notes", `{"text":"  first note  "}`, http.StatusCreated)
		note := dec(t, rec)
		noteID, _ := note["id"].(string)
		if note["text"] != "first note" || note["ts"] == nil || note["ts"] == "" {
			t.Fatalf("the notes-create echo: %s", rec.Body.String())
		}

		// The edit (PATCH /updates/:id).
		mustLocal(t, http.MethodPatch, "/api/sadhana/updates/"+noteID, `{"text":"edited"}`, http.StatusOK)
		// The /updates-route create ({ok:true} — the legacy journal's arm).
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/updates", `{"text":"entry two"}`, http.StatusOK)
		// The GET notes list (the JSON arm — the ranked window).
		rec = mustLocal(t, http.MethodGet, "/api/sadhana/tasks/"+id+"/notes", "", http.StatusOK)
		notes := dec(t, rec)["notes"].([]any)
		if len(notes) != 3 { // the two notes + the legacy merge
			t.Fatalf("the notes list: %s", rec.Body.String())
		}
		// The legacy clear empties task.note.
		mustLocal(t, http.MethodDelete, "/api/sadhana/tasks/"+id+"/notes/legacy", "", http.StatusOK)
		// The /notes/:id delete.
		mustLocal(t, http.MethodDelete, "/api/sadhana/notes/"+noteID, "", http.StatusOK)

		drainAll(t)
		// The server truth: one update left ("entry two"), the legacy note
		// cleared, the task's journal visible in the board JSON.
		row := byTitle(t, "S20 journal host")
		updates, _ := row["updates"].([]any)
		if len(updates) != 1 {
			t.Fatalf("the server's journal after the drain: %+v", updates)
		}
		if u, _ := updates[0].(map[string]any); u["text"] != "entry two" {
			t.Fatalf("the surviving entry: %+v", updates[0])
		}
		if row["note"] != "" {
			t.Fatalf("the legacy clear must empty the note: %+v", row["note"])
		}
		if row["updates_total"] != float64(1) {
			t.Fatalf("the honest total: %+v", row["updates_total"])
		}
	})

	// =====================================================================
	// THE QUADRANTS
	// =====================================================================
	t.Run("the_quadrant_family", func(t *testing.T) {
		// Rename + style (the upsert arm).
		mustLocal(t, http.MethodPatch, "/api/sadhana/quadrants/2",
			`{"name":"S20 renamed","subtitle":"S20 sub","icon_id":"flag","accent_color":"accent-teal"}`, http.StatusOK)
		// The quadrant reorder (a complete permutation).
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/quadrants/reorder", `{"ids":[2,1,3,4]}`, http.StatusOK)
		if order := dec(t, rec)["order"].([]any); len(order) != 4 || order[0] != float64(2) {
			t.Fatalf("the reorder response: %s", rec.Body.String())
		}
		drainAll(t)
		_, board := liveJSON(t, http.MethodGet, "/api/sadhana", nil)
		if board["order"].([]any)[0] != float64(2) {
			t.Fatalf("the server's quadrant order: %+v", board["order"])
		}
		names, _ := board["names"].(map[string]any)
		if names["2"] != "S20 renamed" {
			t.Fatalf("the server's custom name: %+v", names)
		}
		quads, _ := board["quads"].([]any)
		q2, _ := quads[0].(map[string]any) // the order moved q2 first
		if q2["icon_id"] != "flag" || q2["accent"] != "accent-teal" {
			t.Fatalf("the style must land: %+v", q2)
		}

		// The restore-default arm: the custom row deletes server-side (the
		// FIXTURE's q1 custom name is another row — it stays).
		mustLocal(t, http.MethodPatch, "/api/sadhana/quadrants/2", `{"name":null}`, http.StatusOK)
		drainAll(t)
		_, board = liveJSON(t, http.MethodGet, "/api/sadhana", nil)
		if names, _ = board["names"].(map[string]any); names["2"] != nil {
			t.Fatalf("the restore-default must clear the custom name: %+v", names)
		}
		// Put the order back (the later arms' rendering stability).
		mustLocal(t, http.MethodPost, "/api/sadhana/quadrants/reorder", `{"ids":[1,2,3,4]}`, http.StatusOK)
		drainAll(t)
	})

	// =====================================================================
	// THE CLEARS
	// =====================================================================
	t.Run("the_archive_purge_and_recur_clear", func(t *testing.T) {
		// A sacrificial task: complete it locally (the immediate archive).
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 purge target","quadrant":4}`, http.StatusCreated)
		purgeID, _ := dec(t, rec)["id"].(string)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+purgeID+"/complete", `{}`, http.StatusOK)

		// The recurring fixture: complete it locally (a history row) then
		// clear the log — the recurring task itself stays.
		recur := byTitle(t, "LN recurring to-do")["id"].(string)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+recur+"/complete", `{}`, http.StatusOK)
		rec = mustLocal(t, http.MethodDelete, "/api/sadhana/recur-history/"+recur, "", http.StatusOK)
		if body := dec(t, rec); body["removed"] != float64(1) {
			t.Fatalf("the recur clear's removed count: %s", rec.Body.String())
		}

		// The purge: exactly the one cleared task (the fixture's completed
		// task is ALSO cleared server-side — both purge).
		rec = mustLocal(t, http.MethodDelete, "/api/sadhana/archive", "", http.StatusOK)
		purged := dec(t, rec)["purged"].(float64)
		if purged < 1 {
			t.Fatalf("the purge count: %s", rec.Body.String())
		}
		drainAll(t)
		_, archive := liveJSON(t, http.MethodGet, "/api/sadhana/archive", nil)
		if total, _ := archive["total"].(float64); total != 0 {
			t.Fatalf("the server archive must be empty after the purge: %+v", archive["tasks"])
		}
		// The recurring log is cleared but the task survives (done, on the
		// server — the reset is S21's port, deliberately unported here).
		if row := byTitle(t, "LN recurring to-do"); row == nil {
			t.Fatal("the recurring task must survive its log clear")
		}
	})

	// =====================================================================
	// THE ID-WINDOW ARM (the never-shipped family)
	// =====================================================================
	t.Run("create_patch_delete_cancels_out", func(t *testing.T) {
		rec := mustLocal(t, http.MethodPost, "/api/sadhana/tasks",
			`{"title":"S20 never ships","quadrant":1}`, http.StatusCreated)
		id, _ := dec(t, rec)["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/sadhana/tasks/"+id, `{"title":"S20 never ships (edited)"}`, http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/sadhana/tasks/"+id+"/notes", `{"text":"dies with it"}`, http.StatusCreated)
		mustLocal(t, http.MethodDelete, "/api/sadhana/tasks/"+id, "", http.StatusOK)
		// The whole family canceled: nothing queued, nothing to drain.
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			rows, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the cancel-out must empty the queue: %+v", rows)
		}
		drainAll(t)
		for _, row := range boardTasks(t) {
			if row["title"] == "S20 never ships (edited)" || row["title"] == "S20 never ships" {
				t.Fatal("the never-shipped task must not exist server-side")
			}
		}
	})

	// =====================================================================
	// THE FRAGMENT ARMS (byte-exact, EN + FA) + THE HTMX LAW
	// =====================================================================
	t.Run("the_edit_and_updates_fragments", func(t *testing.T) {
		// The recurring fixture renders the recur panels; a deadline-bearing
		// task renders the picker label — the byte-parity grammar's cases.
		host := byTitle(t, "LN to-do quadrant 1")["id"].(string)
		recur := byTitle(t, "LN recurring to-do")["id"].(string)

		assertFragment := func(name, path string) {
			t.Helper()
			srv, err := client.RequestFresh(ctx, http.MethodGet, path, nil)
			if err != nil {
				t.Fatalf("live %s: %v", path, err)
			}
			loc := localWrite(http.MethodGet, path, "")
			if loc.Code != srv.Status {
				t.Fatalf("[%s] status: local %d vs live %d (%s)", name, loc.Code, srv.Status, loc.Body.String())
			}
			if lct := loc.Header().Get("Content-Type"); lct != "text/html; charset=UTF-8" {
				t.Fatalf("[%s] content-type: %q", name, lct)
			}
			if loc.Body.String() != string(srv.Body) {
				if out := os.Getenv("HIBANA_S19_DUMP"); out != "" {
					base := out + "/" + strings.ReplaceAll(name, " ", "_") + "_"
					_ = os.WriteFile(base+"srv.html", srv.Body, 0o644)
					_ = os.WriteFile(base+"loc.html", []byte(loc.Body.String()), 0o644)
				}
				t.Errorf("[%s] the fragment must be byte-exact: %d live bytes vs %d local (first divergence at %d)\n  live: %.400s\n  loc : %.400s",
					name, len(srv.Body), loc.Body.Len(), firstByteDiff(srv.Body, []byte(loc.Body.String())),
					clip(srv.Body), clip(loc.Body.Bytes()))
			}
		}
		assertFragment("the edit form (plain)", "/api/sadhana/tasks/"+host+"/edit")
		assertFragment("the edit form (recurring)", "/api/sadhana/tasks/"+recur+"/edit")
		assertFragment("the updates journal", "/api/sadhana/tasks/"+host+"/updates")

		// The FA arm: flip the language, re-capture the chrome (decision 82),
		// compare the FA fragments, restore.
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (FA): %v", err)
		}
		assertFragment("the edit form (FA)", "/api/sadhana/tasks/"+recur+"/edit")
		assertFragment("the updates journal (FA)", "/api/sadhana/tasks/"+host+"/updates")
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore): %v", err)
		}
	})

	t.Run("the_400_arms", func(t *testing.T) {
		host := byTitle(t, "LN to-do quadrant 1")["id"].(string)
		cases := []struct {
			name, method, path, body string
		}{
			{"invalid quadrant on create", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":9}`},
			{"blank title", http.MethodPost, "/api/sadhana/tasks", `{"title":"   ","quadrant":1}`},
			{"fuzzy and exact both", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":1,"fuzzy":"week","due_date":"2026-02-02"}`},
			{"time without date", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":1,"due_time":"09:00"}`},
			{"recurring without type", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":1,"recurring":true}`},
			{"bad due_date shape", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":1,"due_date":"Feb 2"}`},
			{"persian digits normalize (valid)", http.MethodPost, "/api/sadhana/tasks", `{"title":"x","quadrant":1,"recurring":true,"recur_type":"ndays","recur_config":"۳۰"}`},
			{"empty patch", http.MethodPatch, "/api/sadhana/tasks/" + host, `{}`},
			{"patch fuzzy+date", http.MethodPatch, "/api/sadhana/tasks/" + host, `{"fuzzy":"week","due_date":"2026-02-02"}`},
			{"bad move quadrant", http.MethodPost, "/api/sadhana/tasks/" + host + "/move", `{"quadrant":0}`},
			{"reorder bad quadrant", http.MethodPost, "/api/sadhana/tasks/reorder", `{"quadrant":9,"ids":[]}`},
			{"reorder non-uuid id", http.MethodPost, "/api/sadhana/tasks/reorder", `{"quadrant":1,"ids":["nope"]}`},
			{"quadrant order not a permutation", http.MethodPost, "/api/sadhana/quadrants/reorder", `{"ids":[1,1,2,3]}`},
			{"quadrant order wrong length", http.MethodPost, "/api/sadhana/quadrants/reorder", `{"ids":[1,2,3]}`},
			{"rename without the name key", http.MethodPatch, "/api/sadhana/quadrants/1", `{"subtitle":"x"}`},
			{"rename blank heading", http.MethodPatch, "/api/sadhana/quadrants/1", `{"name":"   "}`},
			{"rename bad accent", http.MethodPatch, "/api/sadhana/quadrants/1", `{"name":"x","accent_color":"accent-nope"}`},
			{"quick-add bad quadrant", http.MethodPost, "/api/sadhana/quadrants/9", `{"title":"x"}`},
			{"journal text too long", http.MethodPost, "/api/sadhana/tasks/" + host + "/notes", `{"text":"` + strings.Repeat("x", 501) + `"}`},
			{"journal blank text", http.MethodPost, "/api/sadhana/tasks/" + host + "/notes", `{"text":"   "}`},
			{"bad id shape on notes get", http.MethodGet, "/api/sadhana/tasks/not-a-uuid/notes", ""},
			{"invalid quadrant on focus (owned 400)", http.MethodGet, "/api/sadhana/focus/abc", ""},
		}
		for _, tc := range cases {
			liveCode, liveBody := liveJSON(t, tc.method, tc.path, []byte(tc.body))
			rec := localWrite(tc.method, tc.path, tc.body)
			if rec.Code != liveCode {
				t.Errorf("[%s] status: local %d (%s) vs live %d", tc.name, rec.Code, rec.Body.String(), liveCode)
				continue
			}
			var localBody map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &localBody)
			if localBody["error"] != liveBody["error"] {
				t.Errorf("[%s] body: local %v vs live %v", tc.name, localBody, liveBody)
			}
		}
		// The Persian-digit arm is a POSITIVE case: recur_config ۳۰ → 30 (the
		// stored value must be ASCII digits, the AP-23 law).
		rec := localWrite(http.MethodPost, "/api/sadhana/tasks", `{"title":"S20 persian digits","quadrant":1,"recurring":true,"recur_type":"ndays","recur_config":"۳۰"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the persian-digit create must pass: %d %s", rec.Code, rec.Body.String())
		}
		id, _ := dec(t, rec)["id"].(string)
		drainAll(t)
		if row := byTitle(t, "S20 persian digits"); row["recur_config"] != "30" {
			t.Fatalf("the stored recur_config must be ASCII digits: %+v", row["recur_config"])
		}
		mustLocal(t, http.MethodDelete, "/api/sadhana/tasks/"+id+"/hard", "", http.StatusOK)
		drainAll(t)
	})

	t.Run("the_htmx_write_arms_stay_live", func(t *testing.T) {
		// The HX-Request variants of the writes answer the board zone
		// fragment — the dashboard's surfaces, NOT owned (the S15/S19 law).
		// Every arm is NET-ZERO on the server (a no-op move/reorder, a
		// complete+uncomplete pair, a sacrificial create + live hard-delete,
		// a sacrificial rename + live restore-default).
		host := byTitle(t, "LN to-do quadrant 1")["id"].(string)
		hostQuad := int(byTitle(t, "LN to-do quadrant 1")["quadrant"].(float64))
		hx := func(method, path, body string) *httptest.ResponseRecorder {
			t.Helper()
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			return rec
		}
		checkFragment := func(name string, rec *httptest.ResponseRecorder) {
			t.Helper()
			if rec.Code == 0 {
				t.Fatalf("[%s] no response", name)
			}
			if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
				t.Errorf("[%s] the htmx write arm must ride Lane C (text/html), got %q %s",
					name, rec.Header().Get("Content-Type"), rec.Body.String()[:min(160, rec.Body.Len())])
			}
		}
		checkFragment("create", hx(http.MethodPost, "/api/sadhana/tasks", `{"title":"S20 htmx probe","quadrant":1}`))
		checkFragment("complete", hx(http.MethodPost, "/api/sadhana/tasks/"+host+"/complete", `{}`))
		checkFragment("uncomplete", hx(http.MethodPost, "/api/sadhana/tasks/"+host+"/uncomplete", `{}`))
		checkFragment("move (no-op)", hx(http.MethodPost, "/api/sadhana/tasks/"+host+"/move", fmt.Sprintf(`{"quadrant":%d}`, hostQuad)))
		checkFragment("task reorder (no-op)", hx(http.MethodPost, "/api/sadhana/tasks/reorder", fmt.Sprintf(`{"quadrant":%d,"ids":[%q]}`, hostQuad, host)))
		checkFragment("quadrant rename", hx(http.MethodPatch, "/api/sadhana/quadrants/4", `{"name":"S20 hx"}`))
		checkFragment("quadrant reorder", hx(http.MethodPost, "/api/sadhana/quadrants/reorder", `{"ids":[1,2,3,4]}`))

		// The cleanups (live — the same shapes the arms would drive online).
		if code, body := liveJSON(t, http.MethodGet, "/api/sadhana", nil); code == 200 {
			tasks, _ := body["tasks"].(map[string]any)
			for _, arr := range tasks {
				for _, it := range arr.([]any) {
					row, _ := it.(map[string]any)
					if row["title"] == "S20 htmx probe" {
						if id, _ := row["id"].(string); id != "" {
							if _, err := client.RequestFresh(ctx, http.MethodDelete, "/api/sadhana/tasks/"+id+"/hard", nil); err != nil {
								t.Fatalf("htmx probe cleanup: %v", err)
							}
						}
					}
				}
			}
		}
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/sadhana/quadrants/4", []byte(`{"name":null}`)); err != nil {
			t.Fatalf("quadrant rename cleanup: %v", err)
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
		req := httptest.NewRequest(http.MethodPost, "/api/sadhana/tasks", strings.NewReader(`{"title":"cold","quadrant":1}`))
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
		// The cold create landed server-side — clean it up.
		if id, _ := body["id"].(string); id != "" {
			if _, err := client.RequestFresh(ctx, http.MethodDelete, "/api/sadhana/tasks/"+id+"/hard", nil); err != nil {
				t.Fatalf("cold cleanup: %v", err)
			}
		}
	})

}
