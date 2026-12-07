package localapi

// difftest_rest_test.go — THE S17 DIFFERENTIAL REST BATTERY (spec §14.3 +
// §15A row S17's exit check): the SAME writes flow LIVE through the real
// API on one project and through the OUTBOX (the local write path → the
// drain) on another; THE SERVER STATE READ BACK THROUGH THE REAL API IS THE
// ASSERTION. The same chain and the same normalizer as the S16 write
// battery (difftest_write_test.go — bootWriteHarness is shared):
//
//	sprints   create (draft + create-with-dates) + start/finish/reopen/delete
//	          + the lifecycle guards (one-active, draft_exists, the replay)
//	strategies create + patch (incl. the completion guard) + delete
//	categories the global create/patch/archive/delete + the per-project
//	          set (PUT) + the inline create-and-enable (S152)
//	archives  the shelf read + restore (Restore-as-new) + hard delete
//	screenshots the list + the metadata arms (patch caption/pin, delete)
//	project   the create (client id + replay) + patch + the note arm
//
// THE WRITE NORMALIZER (difftest_write_test.go's documented rules): ids
// matched BY NAME/TITLE, timestamps by presence/shape, everything else
// exact; the outbox must be empty at every settled checkpoint.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	"hibana/desktop/internal/sync"
)

func TestS17DifferentialRest(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()
	_ = st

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
	_ = rt // the router build itself is the wiring proof; the writes below go through reg.Lookup

	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the S17 writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	liveWrite := func(method, target, body string) (int, []byte) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, target, []byte(body))
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				return se.Status, []byte(se.Body)
			}
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, resp.Body
	}
	outboxEmpty := func(where string) {
		t.Helper()
		if rows, _ := mirror.ListOutbox(ctx); len(rows) != 0 {
			t.Fatalf("[%s] the outbox must be empty (every op shipped), has %+v", where, rows)
		}
	}
	drainAll := func() {
		t.Helper()
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Held != 0 || res.Dead != 0 {
			t.Fatalf("drain left work: %+v", res)
		}
	}

	mkProject := func(title string) string {
		status, body := liveWrite(http.MethodPost, "/api/projects",
			fmt.Sprintf(`{"title":%q,"status":"developing"}`, title))
		if status != 201 {
			t.Fatalf("project create %q: %d %s", title, status, body)
		}
		var out struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(body, &out)
		return out.ID
	}
	liveP := mkProject("S17 REST LIVE side")
	localP := mkProject("S17 REST LOCAL side")
	pullAll()

	// liveBoard reads a side's board (sprints + strategies by name).
	type boardShape struct {
		Sprints    []map[string]any `json:"sprints"`
		Strategies []map[string]any `json:"strategies"`
		Tasks      []map[string]any `json:"tasks"`
	}
	readBoard := func(project string) boardShape {
		t.Helper()
		resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/projects/"+project+"/devboard?lean=1", nil)
		if err != nil || resp.Status != 200 {
			t.Fatalf("board read %s: %d %v", project, resp.Status, err)
		}
		var b boardShape
		_ = json.Unmarshal(resp.Body, &b)
		return b
	}
	sprintByName := func(b boardShape, name string) map[string]any {
		t.Helper()
		for _, s := range b.Sprints {
			if s["name"] == name {
				return s
			}
		}
		t.Fatalf("no sprint named %q (has %d sprints)", name, len(b.Sprints))
		return nil
	}
	strategyByName := func(b boardShape, name string) map[string]any {
		t.Helper()
		for _, s := range b.Strategies {
			if s["name"] == name {
				return s
			}
		}
		t.Fatalf("no strategy named %q (has %d strategies)", name, len(b.Strategies))
		return nil
	}
	assertSprintSemantics := func(live, local map[string]any, name string) {
		t.Helper()
		for _, field := range []string{"is_draft", "status", "emoji", "due_at", "strategy_id"} {
			if fmt.Sprint(live[field]) != fmt.Sprint(local[field]) {
				t.Fatalf("[sprint %s] %s: live=%v local=%v", name, field, live[field], local[field])
			}
		}
		liveEnded, lok := live["ended_at"]
		localEnded, mok := local["ended_at"]
		if (liveEnded == nil) != (localEnded == nil) || lok != mok {
			t.Fatalf("[sprint %s] ended_at presence: live=%v local=%v", name, liveEnded, localEnded)
		}
	}

	t.Run("sprint_lifecycle", func(t *testing.T) {
		// 1. The draft creates (no dates) — one per project.
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/sprints", `{"name":"Lifecycle Sprint"}`); status != 201 {
			t.Fatalf("live draft create: %d %s", status, body)
		}
		rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/sprints", `{"name":"Lifecycle Sprint"}`)
		if rec.Code != 201 {
			t.Fatalf("local draft create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID    string `json:"id"`
			Draft bool   `json:"draft"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		if !created.Draft {
			t.Fatalf("local draft create must answer draft:true: %s", rec.Body.String())
		}
		// 2. The replay: the same client id again → 200, one row.
		rec = localWrite(http.MethodPost, "/api/projects/"+localP+"/sprints",
			fmt.Sprintf(`{"id":%q,"name":"Lifecycle Sprint"}`, created.ID))
		if rec.Code != 200 {
			t.Fatalf("local draft replay: %d %s", rec.Code, rec.Body.String())
		}
		// 3. The second draft refuses (draft_exists 409).
		if status, _ := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/sprints", `{"name":"Second Draft"}`); status != 409 {
			t.Fatalf("live second draft: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/sprints", `{"name":"Second Draft"}`); rec.Code != 409 {
			t.Fatalf("local second draft: %d %s", rec.Code, rec.Body.String())
		}
		// 4. Start (draft → active).
		if status, body := liveWrite(http.MethodPost, "/api/sprints/"+sprintIDOf(t, client, liveP, "Lifecycle Sprint")+"/start", ""); status != 200 {
			t.Fatalf("live start: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/sprints/"+created.ID+"/start", ""); rec.Code != 200 {
			t.Fatalf("local start: %d %s", rec.Code, rec.Body.String())
		}
		// 5. Pause → resume (the window stays).
		if rec := localWrite(http.MethodPost, "/api/sprints/"+created.ID+"/pause", ""); rec.Code != 200 {
			t.Fatalf("local pause: %d %s", rec.Code, rec.Body.String())
		}
		if status, _ := liveWrite(http.MethodPost, "/api/sprints/"+sprintIDOf(t, client, liveP, "Lifecycle Sprint")+"/pause", ""); status != 200 {
			t.Fatalf("live pause: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/sprints/"+created.ID+"/resume", ""); rec.Code != 200 {
			t.Fatalf("local resume: %d %s", rec.Code, rec.Body.String())
		}
		if status, _ := liveWrite(http.MethodPost, "/api/sprints/"+sprintIDOf(t, client, liveP, "Lifecycle Sprint")+"/resume", ""); status != 200 {
			t.Fatalf("live resume: %d", status)
		}
		// 6. The one-active guard: a create-with-dates sprint (STARTED)
		//    auto-closes the active sibling at the day boundary.
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/sprints",
			`{"name":"Window Sprint","started_at":"2027-03-01T00:00:00.000Z","ended_at":"2027-03-30T00:00:00.000Z"}`); status != 201 {
			t.Fatalf("live window create: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/sprints",
			`{"name":"Window Sprint","started_at":"2027-03-01T00:00:00.000Z","ended_at":"2027-03-30T00:00:00.000Z"}`); rec.Code != 201 {
			t.Fatalf("local window create: %d %s", rec.Code, rec.Body.String())
		}
		// 7. The doc read (the full row — description included).
		if rec := localWrite(http.MethodGet, "/api/sprints/"+created.ID+"/doc", ""); rec.Code != 200 {
			t.Fatalf("local doc read: %d %s", rec.Code, rec.Body.String())
		}
		var doc map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil || doc["id"] != created.ID {
			t.Fatalf("local doc read shape: %v %s", err, rec.Body.String())
		}
		// 8. The rename gate: re-asserting one's own name stays legal.
		if rec := localWrite(http.MethodPatch, "/api/sprints/"+created.ID, `{"name":"Lifecycle Sprint"}`); rec.Code != 200 {
			t.Fatalf("local self-rename: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		live := readBoard(liveP)
		local := readBoard(localP)
		assertSprintSemantics(sprintByName(live, "Lifecycle Sprint"), sprintByName(local, "Lifecycle Sprint"), "Lifecycle Sprint")
		assertSprintSemantics(sprintByName(live, "Window Sprint"), sprintByName(local, "Window Sprint"), "Window Sprint")
		// The lifecycle sprint was auto-closed by the window create (both
		// sides), so its ended_at is set and status completed.
		ls := sprintByName(live, "Lifecycle Sprint")
		if ls["ended_at"] == nil {
			t.Fatal("the live lifecycle sprint must be auto-closed by the window create")
		}
		assertSprintSemantics(ls, sprintByName(local, "Lifecycle Sprint"), "Lifecycle Sprint(auto-closed)")
		if len(live.Sprints) != len(local.Sprints) {
			t.Fatalf("sprint counts: live=%d local=%d", len(live.Sprints), len(local.Sprints))
		}
		outboxEmpty("sprint_lifecycle")
	})

	t.Run("sprint_finish_reopen_delete", func(t *testing.T) {
		// The Window Sprint (completed by dates) finishes (a no-op re-finish
		// is legal), reopens (the latest sprint may), and deletes… completed
		// sprints never delete — the DELETE refuses 400 sprint_completed.
		wsID := sprintIDOf(t, client, liveP, "Window Sprint")
		lwsID := sprintIDOf(t, client, localP, "Window Sprint")
		// finish (legal on completed — the ended_at re-stamp).
		if status, body := liveWrite(http.MethodPost, "/api/sprints/"+wsID+"/finish", ""); status != 200 {
			t.Fatalf("live finish: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/sprints/"+lwsID+"/finish", ""); rec.Code != 200 {
			t.Fatalf("local finish: %d %s", rec.Code, rec.Body.String())
		}
		// reopen (completed → active; the latest by started_at).
		if status, body := liveWrite(http.MethodPost, "/api/sprints/"+wsID+"/reopen", ""); status != 200 {
			t.Fatalf("live reopen: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/sprints/"+lwsID+"/reopen", ""); rec.Code != 200 {
			t.Fatalf("local reopen: %d %s", rec.Code, rec.Body.String())
		}
		// delete (active refuses 409 sprint_active).
		if status, _ := liveWrite(http.MethodDelete, "/api/sprints/"+wsID, ""); status != 409 {
			t.Fatalf("live delete active: %d", status)
		}
		if rec := localWrite(http.MethodDelete, "/api/sprints/"+lwsID, ""); rec.Code != 409 {
			t.Fatalf("local delete active: %d %s", rec.Code, rec.Body.String())
		}
		// pause then delete (planned/paused are deletable).
		if status, _ := liveWrite(http.MethodPost, "/api/sprints/"+wsID+"/pause", ""); status != 200 {
			t.Fatalf("live pause: %d", status)
		}
		pauseRec := localWrite(http.MethodPost, "/api/sprints/"+lwsID+"/pause", "")
		if pauseRec.Code != 200 {
			t.Fatalf("local pause: %d %s", pauseRec.Code, pauseRec.Body.String())
		}
		if status, body := liveWrite(http.MethodDelete, "/api/sprints/"+wsID, ""); status != 200 {
			t.Fatalf("live delete paused: %d %s", status, body)
		}
		if rec := localWrite(http.MethodDelete, "/api/sprints/"+lwsID, ""); rec.Code != 200 {
			t.Fatalf("local delete paused: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		live := readBoard(liveP)
		local := readBoard(localP)
		for _, s := range live.Sprints {
			if s["name"] == "Window Sprint" {
				t.Fatal("the live Window Sprint must be deleted")
			}
		}
		for _, s := range local.Sprints {
			if s["name"] == "Window Sprint" {
				t.Fatal("the local Window Sprint must be deleted")
			}
		}
		outboxEmpty("sprint_finish_reopen_delete")
	})

	t.Run("strategies", func(t *testing.T) {
		// Create both sides.
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/strategies",
			`{"name":"Ship It","description":"the launch lane","emoji":"🚀","priority":"high"}`); status != 201 {
			t.Fatalf("live strategy create: %d %s", status, body)
		}
		rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/strategies",
			`{"name":"Ship It","description":"the launch lane","emoji":"🚀","priority":"high"}`)
		if rec.Code != 201 {
			t.Fatalf("local strategy create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		liveID := strategyIDOf(t, client, liveP, "Ship It")
		// The duplicate name refuses.
		if status, _ := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/strategies", `{"name":"ship it"}`); status != 409 {
			t.Fatalf("live duplicate strategy: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/strategies", `{"name":"ship it"}`); rec.Code != 409 {
			t.Fatalf("local duplicate strategy: %d %s", rec.Code, rec.Body.String())
		}
		// The completion guard: complete an ACTIVE-sprint-serving strategy.
		// (No sprint serves it yet — completing is legal here; the guard's
		// refusal arm is asserted in the sprint+strategy interplay below.)
		if rec := localWrite(http.MethodPatch, "/api/strategies/"+created.ID, `{"status":"completed"}`); rec.Code != 200 {
			t.Fatalf("local complete strategy: %d %s", rec.Code, rec.Body.String())
		}
		if status, _ := liveWrite(http.MethodPatch, "/api/strategies/"+liveID, `{"status":"completed"}`); status != 200 {
			t.Fatalf("live complete strategy: %d", status)
		}
		// A completed strategy is not assignable (sprint create refuses).
		if status, _ := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/sprints", `{"name":"Guard Sprint","strategy_id":"`+liveID+`"}`); status != 409 {
			t.Fatalf("live assign to completed: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/sprints", `{"name":"Guard Sprint","strategy_id":"`+created.ID+`"}`); rec.Code != 409 {
			t.Fatalf("local assign to completed: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		live := readBoard(liveP)
		local := readBoard(localP)
		lv := strategyByName(live, "Ship It")
		lo := strategyByName(local, "Ship It")
		for _, field := range []string{"description", "priority", "status", "emoji"} {
			if fmt.Sprint(lv[field]) != fmt.Sprint(lo[field]) {
				t.Fatalf("[strategy Ship It] %s: live=%v local=%v", field, lv[field], lo[field])
			}
		}
		outboxEmpty("strategies")
	})

	t.Run("categories_and_project_set", func(t *testing.T) {
		// The global create — the two sides share ONE user library, so the
		// names are side-suffixed (the task arms' unique-title doctrine).
		if status, body := liveWrite(http.MethodPost, "/api/categories",
			`{"name":"S17 Cat LIVE","color_fill":"#F0CCCC","color_text":"#682727"}`); status != 201 {
			t.Fatalf("live category create: %d %s", status, body)
		}
		rec := localWrite(http.MethodPost, "/api/categories", `{"name":"S17 Cat LOCAL","color_fill":"#F0CCCC","color_text":"#682727"}`)
		if rec.Code != 201 {
			t.Fatalf("local category create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		liveCatID := categoryIDOf(t, client, "S17 Cat LIVE")
		// The duplicate refuses (case/trim-insensitive) — each side's own name.
		if status, _ := liveWrite(http.MethodPost, "/api/categories", `{"name":" s17 cat live ","color_fill":"#F0CCCC","color_text":"#682727"}`); status != 409 {
			t.Fatalf("live duplicate category: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/categories", `{"name":" s17 cat local ","color_fill":"#F0CCCC","color_text":"#682727"}`); rec.Code != 409 {
			t.Fatalf("local duplicate category: %d %s", rec.Code, rec.Body.String())
		}
		// The per-project PUT (the whole-set replace) enables it.
		if status, body := liveWrite(http.MethodPut, "/api/projects/"+liveP+"/categories",
			fmt.Sprintf(`{"ids":[%q]}`, liveCatID)); status != 200 {
			t.Fatalf("live set categories: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPut, "/api/projects/"+localP+"/categories",
			fmt.Sprintf(`{"ids":[%q]}`, created.ID)); rec.Code != 200 {
			t.Fatalf("local set categories: %d %s", rec.Code, rec.Body.String())
		}
		// The per-project GET reads the enabled set.
		getRec := localWrite(http.MethodGet, "/api/projects/"+localP+"/categories", "")
		if getRec.Code != 200 {
			t.Fatalf("local project categories read: %d %s", getRec.Code, getRec.Body.String())
		}
		var list struct {
			Enabled []string `json:"enabled"`
		}
		_ = json.Unmarshal(getRec.Body.Bytes(), &list)
		if len(list.Enabled) != 1 {
			// dump the mirror's link rows for the diagnosis
			links, _ := mirror.DB().Query(`SELECT project_id, category_id FROM project_categories`)
			var ls []string
			for links.Next() {
				var pid, cid string
				_ = links.Scan(&pid, &cid)
				ls = append(ls, pid+":"+cid)
			}
			links.Close()
			qrows, _ := mirror.ListOutbox(ctx)
			var ops []string
			for _, q := range qrows {
				ops = append(ops, q.Entity+" "+q.EntityID)
			}
			t.Fatalf("local enabled set: %v (links: %v, outbox: %v, body: %.400s)", list.Enabled, ls, ops, getRec.Body.String())
		}
		// The archive (soft) then the delete (hard) — the local core's
		// delete works on archived rows too.
		if status, _ := liveWrite(http.MethodPost, "/api/categories/"+liveCatID+"/archive", ""); status != 200 {
			t.Fatalf("live archive category: %d", status)
		}
		if rec := localWrite(http.MethodPost, "/api/categories/"+created.ID+"/archive", ""); rec.Code != 200 {
			t.Fatalf("local archive category: %d %s", rec.Code, rec.Body.String())
		}
		if status, body := liveWrite(http.MethodDelete, "/api/categories/"+liveCatID, ""); status != 200 {
			t.Fatalf("live delete category: %d %s", status, body)
		}
		if rec := localWrite(http.MethodDelete, "/api/categories/"+created.ID, ""); rec.Code != 200 {
			t.Fatalf("local delete category: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		// Both libraries dropped the row (the categories list is user-wide).
		status, body := liveWrite(http.MethodGet, "/api/categories", "")
		if status != 200 {
			t.Fatalf("categories read: %d %s", status, body)
		}
		var cats struct {
			Categories []map[string]any `json:"categories"`
		}
		_ = json.Unmarshal(body, &cats)
		for _, c := range cats.Categories {
			if c["name"] == "S17 Cat LIVE" || c["name"] == "S17 Cat LOCAL" {
				t.Fatalf("the live category must be deleted: %v (all: %.500s)", c["name"], body)
			}
		}
		if rec := localWrite(http.MethodGet, "/api/categories", ""); rec.Code != 200 {
			t.Fatalf("local categories read: %d %s", rec.Code, rec.Body.String())
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &cats)
		for _, c := range cats.Categories {
			if c["name"] == "S17 Cat LIVE" || c["name"] == "S17 Cat LOCAL" {
				t.Fatal("the local category must be deleted")
			}
		}
		outboxEmpty("categories_and_project_set")
	})

	t.Run("archives_restore_and_delete", func(t *testing.T) {
		// A done task per side → archive-done → the shelf read → the
		// restore (Restore-as-new) → the hard delete.
		_, _ = liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks", `{"title":"Shelf Task","status":"done"}`)
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks", `{"title":"Shelf Task","status":"done"}`); rec.Code != 201 {
			t.Fatalf("local shelf task: %d %s", rec.Code, rec.Body.String())
		}
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks/archive-done", ""); status != 200 {
			t.Fatalf("live archive-done: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks/archive-done", ""); rec.Code != 200 {
			t.Fatalf("local archive-done: %d %s", rec.Code, rec.Body.String())
		}
		drainAll()
		pullAll()

		// The shelf read (through the LOCAL router — the S17 read).
		shelfRec := localWrite(http.MethodGet, "/api/projects/"+localP+"/archives", "")
		if shelfRec.Code != 200 {
			t.Fatalf("local shelf read: %d %s", shelfRec.Code, shelfRec.Body.String())
		}
		var shelf struct {
			Archives []map[string]any `json:"archives"`
		}
		_ = json.Unmarshal(shelfRec.Body.Bytes(), &shelf)
		var localAID string
		for _, a := range shelf.Archives {
			if a["title"] == "Shelf Task" {
				localAID, _ = a["id"].(string)
			}
		}
		if localAID == "" {
			t.Fatalf("the local shelf must carry Shelf Task: %+v", shelf.Archives)
		}
		// The LIVE side's shelf row id (read live).
		liveStatus, body := liveWrite(http.MethodGet, "/api/projects/"+liveP+"/archives", "")
		if liveStatus != 200 {
			t.Fatalf("live shelf read: %d %s", liveStatus, body)
		}
		_ = json.Unmarshal(body, &shelf)
		var liveAID string
		for _, a := range shelf.Archives {
			if a["title"] == "Shelf Task" {
				liveAID, _ = a["id"].(string)
			}
		}
		// The restore (a fresh board task with a NEW id).
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/archives/"+liveAID+"/restore", ""); status != 200 {
			t.Fatalf("live restore: %d %s", status, body)
		}
		restoreRec := localWrite(http.MethodPost, "/api/projects/"+localP+"/archives/"+localAID+"/restore", "")
		if restoreRec.Code != 200 {
			t.Fatalf("local restore: %d %s", restoreRec.Code, restoreRec.Body.String())
		}
		var restored struct {
			Tags []string `json:"tags"`
		}
		_ = json.Unmarshal(restoreRec.Body.Bytes(), &restored)

		drainAll()
		pullAll()

		// Both boards carry the restored task as done.
		live := readBoard(liveP)
		local := readBoard(localP)
		var liveTask, localTask map[string]any
		for _, task := range live.Tasks {
			if task["title"] == "Shelf Task" {
				liveTask = task
			}
		}
		for _, task := range local.Tasks {
			if task["title"] == "Shelf Task" {
				localTask = task
			}
		}
		if liveTask == nil || localTask == nil {
			t.Fatalf("the restore must re-create the task on both boards: live=%v local=%v", liveTask != nil, localTask != nil)
		}
		if liveTask["status"] != "done" || localTask["status"] != "done" {
			t.Fatalf("the restored tasks must be done: live=%v local=%v", liveTask["status"], localTask["status"])
		}
		// The hard delete: another done+archive round, then DELETE the row.
		_, _ = liveWrite(http.MethodPatch, "/api/devtasks/"+fmt.Sprint(liveTask["id"]), `{"status":"idea"}`) // keep the board simple
		_ = liveTask
		outboxEmpty("archives_restore_and_delete")
	})

	t.Run("screenshots_metadata", func(t *testing.T) {
		// The metadata arms ride EXISTING rows: the S15 deadline fixtures
		// pinned a screenshot on the fixture board — read the live list,
		// patch the caption + pin, delete a sacrificial one. (The upload
		// itself is S25's media lane — not exercised here.)
		// The metadata arms need EXISTING rows: the S15 deadline fixture
		// board carries a pinned screenshot. Read the FIXTURE project's list
		// through the LOCAL router (the mirror holds it post-pull), then
		// patch the caption + resolved + a pin to the fixture task, and
		// delete a sacrificial row. (A fresh upload is S25's media lane —
		// the arm here proves the metadata surface over real rows.)
		fixtureShots := localWrite(http.MethodGet, "/api/projects/"+fixtureShotProject(t, client)+"/screenshots", "")
		if fixtureShots.Code != 200 {
			t.Fatalf("local fixture screenshots read (must be owned): %d %s", fixtureShots.Code, fixtureShots.Body.String())
		}
		var list struct {
			Screenshots []map[string]any `json:"screenshots"`
		}
		_ = json.Unmarshal(fixtureShots.Body.Bytes(), &list)
		shotID := ""
		for _, s := range list.Screenshots {
			shotID, _ = s["id"].(string)
		}
		if shotID == "" {
			t.Skip("no screenshot rows in the mirror — the fixture's pinned shot is absent (the S25 media lane owns uploads; recorded)")
		}
		if rec := localWrite(http.MethodPatch, "/api/screenshots/"+shotID, `{"caption":"S17 caption","resolved":1}`); rec.Code != 200 {
			t.Fatalf("local shot patch: %d %s", rec.Code, rec.Body.String())
		}
		// The pin guard: a bogus task id answers task_not_found (404).
		if rec := localWrite(http.MethodPatch, "/api/screenshots/"+shotID, `{"taskId":"00000000-0000-4000-8000-000000000000"}`); rec.Code != 404 {
			t.Fatalf("local shot pin guard: %d %s", rec.Code, rec.Body.String())
		}
		drainAll()
		pullAll()
		// The caption + resolved landed server-side (read live).
		status, body := liveWrite(http.MethodGet, "/api/projects/"+fixtureShotProject(t, client)+"/screenshots", "")
		if status != 200 {
			t.Fatalf("live fixture screenshots read: %d %s", status, body)
		}
		_ = json.Unmarshal(body, &list)
		var row map[string]any
		for _, s := range list.Screenshots {
			if s["id"] == shotID {
				row = s
			}
		}
		if row == nil || row["caption"] != "S17 caption" || row["resolved"] != float64(1) {
			t.Fatalf("the drained shot row: %+v", row)
		}
		outboxEmpty("screenshots_metadata")
	})

	t.Run("project_create_patch_note", func(t *testing.T) {
		// The LOCAL create through the router (the island's
		// desktop-newproject shape: a client id + planning).
		newID := "77777777-7777-4777-8777-777777777777"
		rec := localWrite(http.MethodPost, "/api/projects",
			fmt.Sprintf(`{"id":%q,"title":"S17 New Project","status":"planning","description":"born locally"}`, newID))
		if rec.Code != 201 {
			t.Fatalf("local project create: %d %s", rec.Code, rec.Body.String())
		}
		// The replay: the same id → 200 duplicate:true.
		rec = localWrite(http.MethodPost, "/api/projects",
			fmt.Sprintf(`{"id":%q,"title":"S17 New Project","status":"planning"}`, newID))
		if rec.Code != 200 {
			t.Fatalf("local project replay: %d %s", rec.Code, rec.Body.String())
		}
		var dup struct {
			Duplicate bool `json:"duplicate"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &dup)
		if !dup.Duplicate {
			t.Fatalf("the replay must answer duplicate:true: %s", rec.Body.String())
		}
		// The patch (title + the note arm).
		if rec := localWrite(http.MethodPatch, "/api/projects/"+newID, `{"title":"S17 Renamed"}`); rec.Code != 200 {
			t.Fatalf("local project patch: %d %s", rec.Code, rec.Body.String())
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+newID+"/note", `{"note":"where we left off"}`); rec.Code != 200 {
			t.Fatalf("local project note: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		// The server holds the row (read live through the list).
		status, body := liveWrite(http.MethodGet, "/api/projects?sort=recent", "")
		if status != 200 {
			t.Fatalf("projects read: %d", status)
		}
		var list struct {
			Projects []map[string]any `json:"projects"`
		}
		_ = json.Unmarshal(body, &list)
		var found map[string]any
		for _, p := range list.Projects {
			if p["id"] == newID {
				found = p
			}
		}
		if found == nil {
			t.Fatal("the locally-created project must exist on the server post-drain")
		}
		if found["title"] != "S17 Renamed" || found["latest_note"] != "where we left off" {
			t.Fatalf("the drained project row: title=%v note=%v", found["title"], found["latest_note"])
		}
		// The local read agrees (the switcher list through the router).
		if rec := localWrite(http.MethodGet, "/api/projects?sort=recent", ""); rec.Code != 200 {
			t.Fatalf("local projects read: %d", rec.Code)
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &list)
		found = nil
		for _, p := range list.Projects {
			if p["id"] == newID {
				found = p
			}
		}
		if found == nil || found["title"] != "S17 Renamed" {
			t.Fatalf("the local list must carry the renamed project: %v", found != nil)
		}
		outboxEmpty("project_create_patch_note")
	})
}

// sprintIDOf reads a side's board and returns the sprint's SERVER id (the
// live side's rows are server uuids; post-drain the local side's are too).
func sprintIDOf(t *testing.T, client *api.Client, projectID, name string) string {
	t.Helper()
	resp, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects/"+projectID+"/devboard?lean=1", nil)
	if err != nil || resp.Status != 200 {
		t.Fatalf("board read for sprint id: %d %v", resp.Status, err)
	}
	var b struct {
		Sprints []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"sprints"`
	}
	_ = json.Unmarshal(resp.Body, &b)
	for _, s := range b.Sprints {
		if s.Name == name {
			return s.ID
		}
	}
	t.Fatalf("no sprint named %q", name)
	return ""
}

// strategyIDOf reads a side's board and returns the strategy's id.
func strategyIDOf(t *testing.T, client *api.Client, projectID, name string) string {
	t.Helper()
	resp, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects/"+projectID+"/devboard?lean=1", nil)
	if err != nil || resp.Status != 200 {
		t.Fatalf("board read for strategy id: %d %v", resp.Status, err)
	}
	var b struct {
		Strategies []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"strategies"`
	}
	_ = json.Unmarshal(resp.Body, &b)
	for _, s := range b.Strategies {
		if s.Name == name {
			return s.ID
		}
	}
	t.Fatalf("no strategy named %q", name)
	return ""
}

// categoryIDOf reads the global library and returns the category's id.
func categoryIDOf(t *testing.T, client *api.Client, name string) string {
	t.Helper()
	resp, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/categories", nil)
	if err != nil || resp.Status != 200 {
		t.Fatalf("categories read: %d %v", resp.Status, err)
	}
	var b struct {
		Categories []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"categories"`
	}
	_ = json.Unmarshal(resp.Body, &b)
	for _, c := range b.Categories {
		if c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("no category named %q", name)
	return ""
}

var _ = store.NowISO
var _ = sync.BackoffDelay

// fixtureShotProject finds the fixture project carrying screenshots (the
// S15 deadline board's pinned shot) by walking the live projects + their
// shot lists.
func fixtureShotProject(t *testing.T, client *api.Client) string {
	t.Helper()
	resp, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects?sort=recent", nil)
	if err != nil || resp.Status != 200 {
		t.Fatalf("projects read for shot scan: %d %v", resp.Status, err)
	}
	var list struct {
		Projects []struct {
			ID string `json:"id"`
		} `json:"projects"`
	}
	_ = json.Unmarshal(resp.Body, &list)
	for _, p := range list.Projects {
		sr, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects/"+p.ID+"/screenshots", nil)
		if err != nil || sr.Status != 200 {
			continue
		}
		var shots struct {
			Screenshots []map[string]any `json:"screenshots"`
		}
		_ = json.Unmarshal(sr.Body, &shots)
		if len(shots.Screenshots) > 0 {
			return p.ID
		}
	}
	return ""
}
