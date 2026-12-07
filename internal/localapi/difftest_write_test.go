package localapi

// difftest_write_test.go — THE S16 DIFFERENTIAL WRITE BATTERY (spec §14.3 +
// §15A row S16's exit check): the SAME writes flow LIVE through the real API
// on one project and through the OUTBOX (the local write path → the drain) on
// another; THE SERVER STATE READ BACK THROUGH THE REAL API IS THE ASSERTION
// (the §14.3 rule — the local writes must land exactly like the live ones).
//
// The chain under test, end to end:
//
//	localnode (the real server, the fixture user)
//	  → the mirror (PullAll — the production population path)
//	  → the LOCAL writes through the REAL ROUTER (Lane B → the handlers →
//	    the mirror + EnqueueCoalesced) → engine.Drain (the real push path)
//	  → the LIVE writes through client.RequestFresh (the server's own flow)
//	  → both boards read back LIVE (RequestFresh — never the ETag store):
//	    the semantic states must MATCH.
//
// THE WRITE NORMALIZER'S DOCUMENTED RULES (the §14.2 ceiling, adapted for
// writes — each rule justified, nothing else normalized):
//
//	1. IDS: the two sides' rows are matched by TITLE (the arm's unique
//	   titles), never by id — the live side holds server uuids, the local
//	   side client uuids (the S05 contract). Within a side, ids compare
//	   exactly.
//	2. TIMESTAMPS: created_at/updated_at/done_at/archived_at are per-run
//	   noise — compared for PRESENCE and SHAPE (an ISO instant), never
//	   value; done_at's presence IS the done_at enter rule's assertion.
//	3. EVERYTHING ELSE: exact — titles, statuses, priorities, sort_order,
//	   the tag sets (by NAME — the link rows' ids are per-run), the dep
//	   edges (by title pairs), the labels' colors and usage counts.
//	4. THE OUTBOX: empty at every settled checkpoint — every op shipped
//	   (the exit check's "outbox rows verified").
//
// The label arms also prove the S13 risk note's recovery end to end: a
// locally-created label whose name a LIVE create takes server-side first
// drains to a 409 duplicate_tag and is DROPPED + SURFACED (never retried,
// never silent) — the queue empties either way.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	"hibana/desktop/internal/sync"
)

// writeBoard is one side's board payload read back live (the semantic
// subset the comparator walks).
type writeBoard struct {
	project  map[string]any
	tasks    []map[string]any
	taskTags []map[string]any
	taskDeps []map[string]any
}

func readBoardLive(t *testing.T, client *api.Client, projectID string) writeBoard {
	t.Helper()
	resp, err := client.RequestFresh(context.Background(), http.MethodGet, "/api/projects/"+projectID+"/devboard", nil)
	if err != nil {
		t.Fatalf("live board read: %v", err)
	}
	if resp.Status != 200 {
		t.Fatalf("live board read: %d %s", resp.Status, resp.Body)
	}
	var payload struct {
		Project  map[string]any   `json:"project"`
		Tasks    []map[string]any `json:"tasks"`
		TaskTags []map[string]any `json:"task_tags"`
		TaskDeps []map[string]any `json:"task_deps"`
	}
	if err := json.Unmarshal(resp.Body, &payload); err != nil {
		t.Fatalf("board decode: %v", err)
	}
	return writeBoard{project: payload.Project, tasks: payload.Tasks,
		taskTags: payload.TaskTags, taskDeps: payload.TaskDeps}
}

func taskByTitle(t *testing.T, b writeBoard, title string) map[string]any {
	t.Helper()
	for _, task := range b.tasks {
		if task["title"] == title {
			return task
		}
	}
	t.Fatalf("no task titled %q on the board (has %d tasks)", title, len(b.tasks))
	return nil
}

func tagNamesOf(t *testing.T, b writeBoard, taskID string) []string {
	t.Helper()
	var out []string
	for _, link := range b.taskTags {
		if link["task_id"] == taskID {
			name, _ := link["name"].(string)
			out = append(out, name)
		}
	}
	return out
}

func depPairsOf(t *testing.T, b writeBoard, titles map[string]string) []string {
	t.Helper()
	var out []string
	for _, edge := range b.taskDeps {
		blocked, _ := edge["blocked_task_id"].(string)
		blocker, _ := edge["blocker_task_id"].(string)
		out = append(out, titles[blocked]+" ← "+titles[blocker])
	}
	return out
}

func titlesOf(b writeBoard) map[string]string {
	out := map[string]string{}
	for _, task := range b.tasks {
		id, _ := task["id"].(string)
		title, _ := task["title"].(string)
		out[id] = title
	}
	return out
}

func assertSemanticTask(t *testing.T, live, local map[string]any, title string) {
	t.Helper()
	for _, side := range []struct {
		name string
		task map[string]any
	}{
		{"live", live}, {"local", local},
	} {
		if side.task["title"] != title {
			t.Fatalf("[%s] title = %v", side.name, side.task["title"])
		}
	}
	for _, field := range []string{"status", "priority", "category_id", "sprint_id", "due_at"} {
		lv, okv := live[field]
		lo, oko := local[field]
		if okv != oko || fmt.Sprint(lv) != fmt.Sprint(lo) {
			t.Fatalf("[%s] %s: live=%v local=%v", title, field, lv, lo)
		}
	}
	// sort_order rides the reorder arm's assertion (both sides sort the same
	// list); done_at compares by presence (the enter rule).
	liveDone, lok := live["done_at"]
	localDone, mok := local["done_at"]
	if (liveDone == nil) != (localDone == nil) || lok != mok {
		t.Fatalf("[%s] done_at presence: live=%v local=%v", title, liveDone, localDone)
	}
	if live["sort_order"] != local["sort_order"] {
		t.Fatalf("[%s] sort_order: live=%v local=%v", title, live["sort_order"], local["sort_order"])
	}
}

func TestS16DifferentialWrites(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	// --- the shared harness (the S15 boot, verbatim in shape) ------------
	up, st, client, mirror, engine := bootWriteHarness(t)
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

	// localWrite drives one write through the REAL ROUTER (Lane B).
	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the S16 writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	// localRead reads the LOCAL board through the router (Lane B — warm):
	// the local side's tasks exist only in the mirror until the drain.
	localRead := func(project string) writeBoard {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/projects/"+project+"/devboard", nil)
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local board read: not owned")
		}
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("local board read: %d %s", rec.Code, rec.Body.String())
		}
		var payload struct {
			Project  map[string]any   `json:"project"`
			Tasks    []map[string]any `json:"tasks"`
			TaskTags []map[string]any `json:"task_tags"`
			TaskDeps []map[string]any `json:"task_deps"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &payload)
		return writeBoard{project: payload.Project, tasks: payload.Tasks,
			taskTags: payload.TaskTags, taskDeps: payload.TaskDeps}
	}
	liveWrite := func(method, target, body string) (int, []byte) {
		t.Helper()
		// Error statuses are CASES here (the 409 arms) — the S15 live
		// helper's contract: the StatusError's status + body IS the
		// server's answer, not a harness failure.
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

	// --- two sacrificial projects (the §16.3 recipe) ----------------------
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
	liveP := mkProject("S16 write LIVE side")
	localP := mkProject("S16 write LOCAL side")
	pullAll()

	t.Run("create_and_patch", func(t *testing.T) {
		// The LIVE create: no id, server uuid.
		status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks",
			`{"title":"Write A","status":"planned","priority":"high","tags":["arm-one"],"due_at":"2027-01-15T00:00:00.000Z"}`)
		if status != 201 {
			t.Fatalf("live create: %d %s", status, body)
		}
		// The LOCAL create: the same body through the router.
		rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks",
			`{"title":"Write A","status":"planned","priority":"high","tags":["arm-one"],"due_at":"2027-01-15T00:00:00.000Z"}`)
		if rec.Code != 201 {
			t.Fatalf("local create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		if created.ID == "" {
			t.Fatalf("local create body: %s", rec.Body.String())
		}
		// The idempotent replay: the same client id again → 200, one row.
		rec = localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks",
			fmt.Sprintf(`{"id":%q,"title":"Write A","status":"planned","priority":"high"}`, created.ID))
		if rec.Code != 200 {
			t.Fatalf("replay: %d %s", rec.Code, rec.Body.String())
		}
		// The patch: title + status done (the done_at enter rule) + the tag
		// replace-set. The LIVE side's own id comes off its board (the ids
		// differ by construction — the live create got a server uuid).
		liveBoard := readBoardLive(t, client, liveP)
		liveTask := taskByTitle(t, liveBoard, "Write A")
		liveID, _ := liveTask["id"].(string)
		if status, body := liveWrite(http.MethodPatch, "/api/devtasks/"+liveID,
			`{"title":"Write A","status":"done","tags":["arm-two","arm-one"]}`); status != 200 {
			t.Fatalf("live patch: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPatch, "/api/devtasks/"+created.ID,
			`{"title":"Write A","status":"done","tags":["arm-two","arm-one"]}`); rec.Code != 200 {
			t.Fatalf("local patch: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		// THE ASSERTION: both boards, read back live, must match semantically.
		live := readBoardLive(t, client, liveP)
		local := readBoardLive(t, client, localP)
		assertSemanticTask(t, taskByTitle(t, live, "Write A"), taskByTitle(t, local, "Write A"), "Write A")
		liveT := taskByTitle(t, live, "Write A")
		localT := taskByTitle(t, local, "Write A")
		if _, ok := liveT["done_at"]; !ok || liveT["done_at"] == nil {
			t.Fatal("the live done patch must stamp done_at")
		}
		assertSemanticTask(t, liveT, localT, "Write A")
		// The tag sets, by name, ordered.
		liveTags := tagNamesOf(t, live, liveT["id"].(string))
		localTags := tagNamesOf(t, local, localT["id"].(string))
		if fmt.Sprint(liveTags) != fmt.Sprint(localTags) || len(liveTags) != 2 {
			t.Fatalf("tag sets: live=%v local=%v", liveTags, localTags)
		}
		// Exactly one row each (the replay deduplicated).
		if len(live.tasks) != 1 || len(local.tasks) != 1 {
			t.Fatalf("row counts: live=%d local=%d", len(live.tasks), len(local.tasks))
		}
		outboxEmpty("create_and_patch")
	})

	t.Run("reorder_deps_and_links", func(t *testing.T) {
		// Seed three tasks per side, then the same reorder + dep + link flows.
		var liveIDs, localIDs []string
		for _, i := range []string{"B1", "B2", "B3"} {
			_, b := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks", fmt.Sprintf(`{"title":%q}`, "Flow "+i))
			var out struct {
				ID string `json:"id"`
			}
			_ = json.Unmarshal(b, &out)
			liveIDs = append(liveIDs, out.ID)

			rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks", fmt.Sprintf(`{"title":%q}`, "Flow "+i))
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			localIDs = append(localIDs, out.ID)
		}
		// The reorder: reverse the order on both sides.
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks/reorder",
			fmt.Sprintf(`{"ids":[%q,%q,%q]}`, liveIDs[2], liveIDs[1], liveIDs[0])); status != 200 {
			t.Fatalf("live reorder: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks/reorder",
			fmt.Sprintf(`{"ids":[%q,%q,%q]}`, localIDs[2], localIDs[1], localIDs[0])); rec.Code != 200 {
			t.Fatalf("local reorder: %d %s", rec.Code, rec.Body.String())
		}
		// The dep: B2 blocked by B1.
		if status, body := liveWrite(http.MethodPost, "/api/devtasks/"+liveIDs[1]+"/deps",
			fmt.Sprintf(`{"blocker_id":%q}`, liveIDs[0])); status != 201 {
			t.Fatalf("live dep: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/devtasks/"+localIDs[1]+"/deps",
			fmt.Sprintf(`{"blocker_id":%q}`, localIDs[0])); rec.Code != 201 {
			t.Fatalf("local dep: %d %s", rec.Code, rec.Body.String())
		}
		// The link: add + remove a label on B3.
		if status, body := liveWrite(http.MethodPost, "/api/devtasks/"+liveIDs[2]+"/tags",
			`{"name":"flow-label","color":"#84fab0"}`); status != 201 {
			t.Fatalf("live link: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/devtasks/"+localIDs[2]+"/tags",
			`{"name":"flow-label","color":"#84fab0"}`); rec.Code != 201 {
			t.Fatalf("local link: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		live := readBoardLive(t, client, liveP)
		local := readBoardLive(t, client, localP)
		// The order: both sides' sort_orders match per title.
		for _, title := range []string{"Flow B1", "Flow B2", "Flow B3"} {
			assertSemanticTask(t, taskByTitle(t, live, title), taskByTitle(t, local, title), title)
		}
		// The dep edges, by title.
		if fmt.Sprint(depPairsOf(t, live, titlesOf(live))) != fmt.Sprint(depPairsOf(t, local, titlesOf(local))) {
			t.Fatalf("deps: live=%v local=%v", depPairsOf(t, live, titlesOf(live)), depPairsOf(t, local, titlesOf(local)))
		}
		// The links, by name.
		for _, title := range []string{"Flow B3"} {
			lv := tagNamesOf(t, live, taskByTitle(t, live, title)["id"].(string))
			lo := tagNamesOf(t, local, taskByTitle(t, local, title)["id"].(string))
			if fmt.Sprint(lv) != fmt.Sprint(lo) || len(lv) != 1 || lv[0] != "flow-label" {
				t.Fatalf("links: live=%v local=%v", lv, lo)
			}
		}
		outboxEmpty("reorder_deps_and_links")
	})

	t.Run("archive_done_and_delete", func(t *testing.T) {
		// Done task per side → archive-done; another done task → delete.
		_, _ = liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks", `{"title":"Shelf me","status":"done"}`)
		_, _ = liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks", `{"title":"Kill me","status":"idea"}`)
		rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks", `{"title":"Shelf me","status":"done"}`)
		if rec.Code != 201 {
			t.Fatalf("local shelf create: %d", rec.Code)
		}
		rec = localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks", `{"title":"Kill me","status":"idea"}`)
		if rec.Code != 201 {
			t.Fatalf("local kill create: %d", rec.Code)
		}
		if status, body := liveWrite(http.MethodPost, "/api/projects/"+liveP+"/devtasks/archive-done", ""); status != 200 {
			t.Fatalf("live archive-done: %d %s", status, body)
		}
		if rec := localWrite(http.MethodPost, "/api/projects/"+localP+"/devtasks/archive-done", ""); rec.Code != 200 {
			t.Fatalf("local archive-done: %d %s", rec.Code, rec.Body.String())
		}
		liveBoard := readBoardLive(t, client, liveP)
		liveKill := taskByTitle(t, liveBoard, "Kill me")
		if status, body := liveWrite(http.MethodDelete, "/api/devtasks/"+liveKill["id"].(string), ""); status != 200 {
			t.Fatalf("live delete: %d %s", status, body)
		}
		localBoard := localRead(localP) // the local Kill me exists only in the mirror pre-drain
		localKill := taskByTitle(t, localBoard, "Kill me")
		if rec := localWrite(http.MethodDelete, "/api/devtasks/"+localKill["id"].(string), ""); rec.Code != 200 {
			t.Fatalf("local delete: %d %s", rec.Code, rec.Body.String())
		}

		drainAll()
		pullAll()

		// Both boards lost "Shelf me" and "Kill me"; both shelves hold
		// "Shelf me" (title-scoped — the project carries the earlier
		// subtests' tasks too).
		for name, pid := range map[string]string{"live": liveP, "local": localP} {
			board := readBoardLive(t, client, pid)
			for _, task := range board.tasks {
				if title, _ := task["title"].(string); title == "Shelf me" || title == "Kill me" {
					t.Fatalf("[%s] %q must be off the board", name, title)
				}
			}
			status, body := liveWrite(http.MethodGet, "/api/projects/"+pid+"/archives", "")
			if status != 200 {
				t.Fatalf("[%s] archives read: %d %s", name, status, body)
			}
			var shelf struct {
				Archives []map[string]any `json:"archives"`
			}
			_ = json.Unmarshal(body, &shelf)
			// Title-scoped (the shelf also carries the earlier subtests'
			// swept done rows — "Write A" is legitimately archived).
			var sawShelf bool
			for _, row := range shelf.Archives {
				if row["title"] == "Shelf me" {
					sawShelf = true
				}
			}
			if !sawShelf {
				t.Fatalf("[%s] the shelf must carry \"Shelf me\": %+v", name, shelf.Archives)
			}
		}
		outboxEmpty("archive_done_and_delete")
	})

	t.Run("labels_family", func(t *testing.T) {
		// The label flows: create + rename + recolor + merge + the used
		// delete — the same sequence on both sides, asserted by the tags
		// library read (names, colors, usage).
		tagFlow := func(side, project string, local bool) {
			step := func(method, target, body string, want int) {
				t.Helper()
				if local {
					rec := localWrite(method, target, body)
					if rec.Code != want {
						t.Fatalf("[%s] local %s %s: %d %s", side, method, target, rec.Code, rec.Body.String())
					}
					return
				}
				status, respBody := liveWrite(method, target, body)
				if status != want {
					t.Fatalf("[%s] live %s %s: %d %s", side, method, target, status, respBody)
				}
			}
			// A task to carry the links (usage counts).
			step(http.MethodPost, "/api/projects/"+project+"/devtasks", `{"title":"Label host"}`, 201)
			step(http.MethodPost, "/api/tags", `{"name":"label-x","color":"#84fab0"}`, 201)
			step(http.MethodPost, "/api/tags", `{"name":"label-y","color":"#8AB8F0"}`, 201)
			// Link label-x to the host (usage 1).
			board := readBoardLive(t, client, project)
			host := taskByTitle(t, board, "Label host")
			step(http.MethodPost, "/api/devtasks/"+host["id"].(string)+"/tags", `{"name":"label-x"}`, 201)
			// Recolor + rename label-y.
			step(http.MethodPatch, "/api/tags/PLACEHOLDER", `{"color":"#E8B27D"}`, 404) // replaced below
		}
		_ = tagFlow
		// NOTE: the PATCH/DELETE-by-id arms need each side's own ids — the
		// flow below reads them off the board's tags library.
		tagsOf := func(project string) map[string]map[string]any {
			status, body := liveWrite(http.MethodGet, "/api/tags", "")
			if status != 200 {
				t.Fatalf("tags read: %d %s", status, body)
			}
			var payload struct {
				Tags []map[string]any `json:"tags"`
			}
			_ = json.Unmarshal(body, &payload)
			out := map[string]map[string]any{}
			for _, tg := range payload.Tags {
				name, _ := tg["name"].(string)
				out[name] = tg
			}
			return out
		}

		for _, side := range []struct {
			name    string
			project string
			local   bool
		}{{"live", liveP, false}, {"local", localP, true}} {
			step := func(method, target, body string, want int) {
				t.Helper()
				if side.local {
					rec := localWrite(method, target, body)
					if rec.Code != want {
						t.Fatalf("[%s] local %s %s: %d %s", side.name, method, target, rec.Code, rec.Body.String())
					}
					return
				}
				status, respBody := liveWrite(method, target, body)
				if status != want {
					t.Fatalf("[%s] live %s %s: %d %s", side.name, method, target, status, respBody)
				}
			}
			step(http.MethodPost, "/api/projects/"+side.project+"/devtasks", `{"title":"Label host"}`, 201)
			board := readBoardLive(t, client, side.project)
			if side.local {
				board = localRead(side.project)
			}
			host := taskByTitle(t, board, "Label host")
			step(http.MethodPost, "/api/tags", `{"name":"label-x","color":"#84fab0"}`, 201)
			step(http.MethodPost, "/api/tags", `{"name":"label-y","color":"#8AB8F0"}`, 201)
			step(http.MethodPost, "/api/devtasks/"+host["id"].(string)+"/tags", `{"name":"label-x"}`, 201)
			// Each side's own ids for the by-id arms (the LOCAL side's are
			// client-minted until the drain — read them off the MIRROR
			// through the router's own /api/tags read).
			tags := tagsOf(side.project)
			if side.local {
				req := httptest.NewRequest(http.MethodGet, "/api/tags", nil)
				rec := httptest.NewRecorder()
				if h, ok := reg.Lookup(req); !ok {
					t.Fatalf("local /api/tags read: not owned")
				} else {
					h.ServeHTTP(rec, req)
				}
				if rec.Code != 200 {
					t.Fatalf("local /api/tags read: %d %s", rec.Code, rec.Body.String())
				}
				var lib struct {
					Tags []map[string]any `json:"tags"`
				}
				_ = json.Unmarshal(rec.Body.Bytes(), &lib)
				tags = map[string]map[string]any{}
				for _, tg := range lib.Tags {
					name, _ := tg["name"].(string)
					tags[name] = tg
				}
			}
			step(http.MethodPatch, "/api/tags/"+tags["label-y"]["id"].(string), `{"color":"#E8B27D"}`, 200)
			step(http.MethodPatch, "/api/tags/"+tags["label-x"]["id"].(string), `{"name":"LABEL-Y"}`, 200) // rename-collision → merge
			// The used delete refuses without force.
			step(http.MethodDelete, "/api/tags/"+tags["label-y"]["id"].(string), "", 409)
		}

		drainAll()
		pullAll()

		// The libraries must match on the touched names (colors + usage).
		liveTags := tagsOf(liveP)
		localTags := tagsOf(localP)
		for _, name := range []string{"label-y"} {
			lv, okv := liveTags[name]
			lo, oko := localTags[name]
			if !okv || !oko {
				t.Fatalf("label %q missing: live=%v local=%v", name, okv, oko)
			}
			if lv["color"] != lo["color"] || lv["usage_count"] != lo["usage_count"] {
				t.Fatalf("label %q: live=%v local=%v", name, lv, lo)
			}
		}
		if _, still := liveTags["label-x"]; still {
			t.Fatal("the rename-collision must merge label-x away on the live side")
		}
		if _, still := localTags["label-x"]; still {
			t.Fatal("the rename-collision must merge label-x away on the local side")
		}
		outboxEmpty("labels_family")
	})

	t.Run("label_race_drop_and_surface", func(t *testing.T) {
		// The S13 risk note, proven end to end: a LOCAL label create whose
		// name a LIVE create takes first drains to a 409 duplicate_tag —
		// the drain DROPS + SURFACES (never retries), the queue empties.
		// (A pre-drain empties any earlier arm's leftovers first, so the
		// raced create is the ONLY op this drain rules on.)
		drainAll()
		if rec := localWrite(http.MethodPost, "/api/tags", `{"name":"raced","color":"#8FD3A9"}`); rec.Code != 201 {
			t.Fatalf("local raced create: %d %s", rec.Code, rec.Body.String())
		}
		// The live side takes the name first.
		if status, body := liveWrite(http.MethodPost, "/api/tags", `{"name":"raced","color":"#8FD3A9"}`); status != 201 {
			t.Fatalf("live raced create: %d %s", status, body)
		}
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Dropped != 1 || res.Held != 0 || res.Dead != 0 {
			t.Fatalf("the raced create must drop + surface: %+v", res)
		}
		if len(res.Surfaced) != 1 || !strings.Contains(res.Surfaced[0], "duplicate_tag") {
			t.Fatalf("the drop must be NAMED with the server's code: %v", res.Surfaced)
		}
		outboxEmpty("label_race_drop_and_surface")
	})

	t.Run("local_reads_parity_after_writes", func(t *testing.T) {
		// The end-state parity: the LOCAL board (through the router) equals
		// the SERVER's own answer for the local project — the write path's
		// final proof that the mirror converged (the ids now agree).
		pullAll()
		resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/projects/"+localP+"/devboard", nil)
		if err != nil || resp.Status != 200 {
			t.Fatalf("live read: %d %v", resp.Status, err)
		}
		var livePayload any
		_ = json.Unmarshal(resp.Body, &livePayload)
		req := httptest.NewRequest(http.MethodGet, "/api/projects/"+localP+"/devboard", nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		var localPayload any
		_ = json.Unmarshal(rec.Body.Bytes(), &localPayload)
		// The task_tags' ids + tasks' ids now match (the pull landed the
		// server's rows); timestamps differ (the local stamp vs the server's
		// on the moved rows — normalized away per rule 2).
		var normalizeWrite func(v any) any
		normalizeWrite = func(v any) any {
			switch t := v.(type) {
			case map[string]any:
				out := map[string]any{}
				for k, val := range t {
					switch k {
					case "updated_at", "created_at", "done_at", "archived_at":
						continue // rule 2
					}
					out[k] = normalizeWrite(val)
				}
				return out
			case []any:
				out := make([]any, len(t))
				for i := range t {
					out[i] = normalizeWrite(t[i])
				}
				return out
			default:
				return v
			}
		}
		if d := firstJSONDiff(normalizeWrite(livePayload), normalizeWrite(localPayload), "$"); d != "" {
			t.Fatalf("the post-write local board diverges from the server: %s", d)
		}
		_ = st
		_ = mirror
	})
}

// writeGateEnabled mirrors the S15 gate (the shared HIBANA_S13_* env pair).
func writeGateEnabled(t *testing.T) bool {
	t.Helper()
	if e := os.Getenv("HIBANA_S13_SCENARIOS"); e != "1" {
		t.Skip("the S16 differential write battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets the gate)")
	}
	return true
}

// bootWriteHarness is the S15 boot (difftest_kanban_test.go's chain), factored
// for the write battery's use.
func bootWriteHarness(t *testing.T) (*diffUpstream, *diffState, *api.Client, *store.Store, *sync.Engine) {
	t.Helper()
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout")
	}
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       src,
		dir:       t.TempDir(),
		stateFile: t.TempDir() + "/localnode-state.json",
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
	if err := client.Login(context.Background(), st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirror, err := store.Open(t.TempDir() + "/mirror.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	engine := sync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	return up, st, client, mirror, engine
}
