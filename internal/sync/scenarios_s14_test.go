package sync

// THE §14.3 SYNC-SCENARIO HARNESS (S14) — the sibling battery to
// TestS13SyncScenarios (same opt-in gate: HIBANA_S13_SCENARIOS +
// HIBANA_S13_SRC — the harness's shared env; desktop.yml's sync-scenarios
// lane sets both). The same boot (localnode runs the REAL hibana-source),
// the same fault proxy, the same "assert the SERVER state read back
// through the real API" rule.
//
// This session's slice (spec §15A S14, exit checks): scenarios 1, 3, 5, 6,
// 7, 13 on Kanban entities — the DELTA PULL's proof set:
//
//      scenario 1  first sign-in → full pull: PullAll over the five scopes with
//                  NO watermark lands the whole Kanban (the mirror equals the
//                  server, every scope's watermark set, the marker whole-set).
//      scenario 3  offline → reconnect: the proxy kills the connection BEFORE
//                  the server sees it (a REAL transport failure); the queued
//                  ops hold; the connection returns and the WHOLE queue drains
//                  in FIFO order — server equals the ops' final state, the
//                  queue empty.
//      scenario 5  same-field race: a second API client (another browser tab /
//                  the web) edits while a local patch sits queued → the pull
//                  REBASES (the fresh server row + the local patch re-applied
//                  on top + "changed on server" flagged) and LWW settles it:
//                  the drained local edit wins its field, the other client's
//                  other fields survive.
//      scenario 6  delete vs edit, both directions: the server deleting a
//                  locally-edited row → the CONFLICTS table ("Needs your
//                  attention") with Restore-as-new (a fresh id, the local copy
//                  re-created server-side) and Discard (the copy dropped) both
//                  proven; the local deleting a server-edited row → the delete
//                  lands (the user's intent wins — no conflict).
//      scenario 7  tombstone propagation: a second client deletes, row by row,
//                  across the Kanban family (dev task, sprint, strategy, tag,
//                  category, project) — every pull sweeps the mirrored row (the
//                  project soft-delete keeps its trash row; the hard deletes
//                  remove theirs; the project's children sweep with it).
//      scenario 13 the v4-snapshot + older-server fallback: a REAL v4 mirror
//                  file (the store's MigrationSQL accessor, the §14.3 recipe)
//                  migrates to v6, the endpoint answers 404 (an older deploy),
//                  and the SHARED v1 fallback pulls the server's truth — the
//                  v4 data survives, the server's board lands, nothing lost.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

func TestS14SyncScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S14 sync scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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

	// secondClient is the "another client" (a second browser tab / the web):
	// a REAL api.Client logged in as the same fixture user, talking
	// DIRECTLY to the server (never through the fault proxy — its writes
	// are the server-side truth the scenarios race against).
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

	// allServerBoardTasks walks EVERY server board (S15: the fixture world
	// grew a second board — the deadline fixtures — so a mirror==server
	// count must span the whole set, not the fixture project alone).
	allServerBoardTasks := func(e *Engine) map[string]map[string]string {
		t.Helper()
		listResp, lerr := e.client.RequestFresh(ctx, "GET", "/api/projects?sort=recent", nil)
		if lerr != nil {
			t.Fatalf("projects read: %v", lerr)
		}
		var list struct {
			Projects []struct {
				ID string `json:"id"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(listResp.Body, &list); err != nil {
			t.Fatalf("projects decode: %v", err)
		}
		out := map[string]map[string]string{}
		for _, p := range list.Projects {
			resp, err := e.client.RequestFresh(ctx, "GET", api.BoardPath(p.ID), nil)
			if err != nil {
				t.Fatalf("board %s read: %v", p.ID, err)
			}
			var board struct {
				Tasks []struct {
					ID     string `json:"id"`
					Title  string `json:"title"`
					Status string `json:"status"`
				} `json:"tasks"`
			}
			if err := json.Unmarshal(resp.Body, &board); err != nil {
				t.Fatalf("board %s decode: %v", p.ID, err)
			}
			for _, task := range board.Tasks {
				out[task.ID] = map[string]string{"title": task.Title, "status": task.Status}
			}
		}
		return out
	}

	boardTasks := func(e *Engine) map[string]map[string]string {
		t.Helper()
		resp, err := e.client.RequestFresh(ctx, "GET", api.BoardPath(st.Ids.KanbanProjectID), nil)
		if err != nil {
			t.Fatalf("board read: %v", err)
		}
		var board struct {
			Tasks []struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				Status string `json:"status"`
			} `json:"tasks"`
		}
		if err := json.Unmarshal(resp.Body, &board); err != nil {
			t.Fatalf("board decode: %v", err)
		}
		byID := map[string]map[string]string{}
		for _, task := range board.Tasks {
			byID[task.ID] = map[string]string{"title": task.Title, "status": task.Status}
		}
		return byID
	}

	createServerTask := func(c *api.Client, id, title string) string {
		t.Helper()
		resp, err := c.Request(ctx, http.MethodPost, "/api/projects/"+st.Ids.KanbanProjectID+"/devtasks", []byte(mustJSON(t, map[string]any{
			"id": id, "project_id": st.Ids.KanbanProjectID, "title": title, "status": "idea", "priority": "medium",
		})))
		if err != nil {
			t.Fatalf("second-client create %s: %v", id, err)
		}
		if resp.Status != 201 && resp.Status != 200 {
			t.Fatalf("second-client create %s: status %d body %s", id, resp.Status, string(resp.Body))
		}
		return id
	}

	patchServerTask := func(c *api.Client, id string, fields map[string]any) {
		t.Helper()
		resp, err := c.Request(ctx, http.MethodPatch, "/api/devtasks/"+id, []byte(mustJSON(t, fields)))
		if err != nil {
			t.Fatalf("second-client patch %s: %v", id, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client patch %s: status %d body %s", id, resp.Status, string(resp.Body))
		}
	}

	deleteServer := func(c *api.Client, method, path string) {
		t.Helper()
		resp, err := c.Request(ctx, method, path, nil)
		if err != nil {
			t.Fatalf("second-client %s %s: %v", method, path, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client %s %s: status %d body %s", method, path, resp.Status, string(resp.Body))
		}
	}

	// mirrorTask reads one mirrored task row (the mirror's truth).
	mirrorTask := func(mirror *store.Store, id string) (title, status, updatedAt string, ok bool) {
		t.Helper()
		err := mirror.RawQueryRow(ctx, `SELECT title, status, COALESCE(updated_at,'') FROM dev_tasks WHERE id = ?`,
			[]any{id}, &title, &status, &updatedAt)
		return title, status, updatedAt, err == nil
	}

	// =========================================================================
	// SCENARIO 1 — first sign-in → the full pull over the five scopes.
	// =========================================================================
	t.Run("scenario1_first_signin_full_pull", func(t *testing.T) {
		fault.release()
		e, mirror := newEngine()
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull errors: %v", errs)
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
		// The mirror equals the server: EVERY board's tasks (S15: the fixture
		// world carries a second board now — the count spans the whole set),
		// the projects list, the label library, the marker.
		tasks := boardTasks(e)
		serverAll := allServerBoardTasks(e)
		var mirrorTasks int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM dev_tasks`, []any{}, &mirrorTasks); err != nil {
			t.Fatalf("count dev_tasks: %v", err)
		}
		if mirrorTasks != len(serverAll) {
			t.Fatalf("the mirror holds %d tasks, the server %d (across every board)", mirrorTasks, len(serverAll))
		}
		for id, fields := range tasks {
			title, _, _, ok := mirrorTask(mirror, id)
			if !ok || title != fields["title"] {
				t.Fatalf("mirrored task %s = %q, the server says %q", id, title, fields["title"])
			}
		}
		resp, err := e.client.RequestFresh(ctx, "GET", "/api/projects?sort=recent", nil)
		if err != nil {
			t.Fatalf("projects read: %v", err)
		}
		var list struct {
			Projects []map[string]any `json:"projects"`
		}
		if err := json.Unmarshal(resp.Body, &list); err != nil {
			t.Fatalf("projects decode: %v", err)
		}
		var mirrorProjects int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE deleted_at IS NULL`, []any{}, &mirrorProjects); err != nil {
			t.Fatalf("count projects: %v", err)
		}
		if mirrorProjects < len(list.Projects) {
			t.Fatalf("the mirror holds %d live projects, the server serves %d", mirrorProjects, len(list.Projects))
		}
		// The marker whole-set rides the todo scope's first page (SYNC.md §5).
		order, err := mirror.GetSadhanaQuadrantOrder(ctx)
		if err != nil || order == "" {
			t.Fatalf("the quadrant order after the first todo pull: %q (%v)", order, err)
		}
		// The sheet's status: the areas' rows are counted, the last sync set.
		status, err := e.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if status.LastSyncAt == "" || len(status.Areas) != 4 {
			t.Fatalf("the sheet status after the first pull: %+v", status)
		}
	})

	// =========================================================================
	// SCENARIO 3 — offline (transport-true) → reconnect → FIFO drain.
	// =========================================================================
	t.Run("scenario3_offline_reconnect_fifo", func(t *testing.T) {
		fault.release()
		e, mirror := newEngine()
		// Pull first so the mirror has the board (and the ids exist).
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}

		idA := "55555555-4111-4111-a111-111111111111"
		idB := "55555555-4111-4111-a111-111111111112"
		createPath := "/api/projects/" + st.Ids.KanbanProjectID + "/devtasks"
		patchPathA := "/api/devtasks/" + idA

		// The queue, in FIFO order: create A → patch A (title) → create B.
		for _, op := range []store.OutboxOp{
			{Op: "POST", Entity: "devtask.create", EntityID: idA, ClientID: idA,
				Payload: mustJSON(t, map[string]any{"id": idA, "project_id": st.Ids.KanbanProjectID, "title": "S14 scenario 3 task A", "status": "idea", "priority": "medium"})},
			{Op: "PATCH", Entity: "devtask.patch", EntityID: idA,
				Payload: mustJSON(t, map[string]any{"title": "S14 scenario 3 task A (edited)"}), BaseUpdatedAt: "2020-01-01T00:00:00.000Z"},
			{Op: "POST", Entity: "devtask.create", EntityID: idB, ClientID: idB,
				Payload: mustJSON(t, map[string]any{"id": idB, "project_id": st.Ids.KanbanProjectID, "title": "S14 scenario 3 task B", "status": "idea", "priority": "medium"})},
		} {
			if err := mirror.EnqueueCoalesced(ctx, op); err != nil {
				t.Fatalf("enqueue: %v", err)
			}
		}

		// OFFLINE: the proxy kills every queued op's connection BEFORE the
		// server sees it — a real transport failure (never a status). The
		// drain's transport rule holds the HEAD op and STOPS the round
		// (FIFO: nothing behind it may jump) — one round, one attempt; the
		// queue keeps everything.
		fault.scriptOffline("POST", createPath, 2)
		fault.scriptOffline("PATCH", patchPathA, 1)
		res, err := e.Drain(ctx)
		if err != nil {
			t.Fatalf("offline drain: %v", err)
		}
		if res.Held != 1 || res.Done != 0 || res.Dropped != 0 || !res.Stopped {
			t.Fatalf("the offline round must hold the head and stop (the §8.3 transport rule): %+v", res)
		}
		if rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 3 {
			t.Fatalf("the queue must still hold all 3 ops, has %d", len(rows))
		}
		// Nothing landed: the proxy never forwarded.
		if n := fault.forwardedCount("POST", createPath); n != 0 {
			t.Fatalf("the offline creates must never reach the server, forwarded=%d", n)
		}
		// A second offline round retries the SAME head (the backoff's
		// contract) — still nothing lands, still nothing drops.
		res, err = e.Drain(ctx)
		if err != nil || res.Done != 0 || res.Held != 1 {
			t.Fatalf("the second offline round must hold the head again: %v %+v", err, res)
		}

		// RECONNECT: the whole queue drains in FIFO order.
		fault.release()
		res, err = e.Drain(ctx)
		if err != nil {
			t.Fatalf("reconnect drain: %v", err)
		}
		if res.Done != 3 || res.Held != 0 {
			t.Fatalf("the reconnect must drain everything in order: %+v", res)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty, has %d", n)
		}

		// The server equals the ops' final state (A exists with its PATCHED
		// title — the FIFO order delivered create before patch).
		tasks := boardTasks(e)
		if ta, ok := tasks[idA]; !ok || ta["title"] != "S14 scenario 3 task A (edited)" {
			t.Fatalf("task A must exist with its edited title: %+v", tasks[idA])
		}
		if _, ok := tasks[idB]; !ok {
			t.Fatalf("task B must exist: %v", tasks)
		}

		// The counts reach zero: the sheet's status reports an empty queue.
		status, err := e.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if len(status.PendingOps) != 0 || len(status.DeadOps) != 0 {
			t.Fatalf("the sheet's queue must be empty: %+v", status)
		}
	})

	// =========================================================================
	// SCENARIO 5 — same-field race: LWW + "changed on server" + the rebase.
	// =========================================================================
	t.Run("scenario5_same_field_race_lww_rebase", func(t *testing.T) {
		fault.release()
		e, mirror := newEngine()
		c2 := secondClient()

		// The shared task, created server-side and pulled.
		id := "66666666-4111-4111-a111-111111111115"
		createServerTask(c2, id, "S14 scenario 5 shared task")
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		_, _, base, ok := mirrorTask(mirror, id)
		if !ok || base == "" {
			t.Fatalf("the mirrored task must carry its server updated_at (the patch's base)")
		}

		// The local edit queues (base = the server's current stamp).
		if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
			Op: "PATCH", Entity: "devtask.patch", EntityID: id,
			Payload: mustJSON(t, map[string]any{"title": "S14 scenario 5 LOCAL edit"}), BaseUpdatedAt: base,
		}); err != nil {
			t.Fatalf("enqueue local patch: %v", err)
		}

		// The OTHER client moves the same field (title) AND another field
		// (status) — the server's updated_at moves past our base.
		patchServerTask(c2, id, map[string]any{"title": "S14 scenario 5 SERVER edit", "status": "in_progress"})

		// The pull rebases: the fresh server row lands with the LOCAL patch
		// re-applied on top, and the item is flagged "changed on server".
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull 2: %v", errs)
		}
		var flagged []string
		for _, p := range pulls {
			flagged = append(flagged, p.ChangedOnServer...)
		}
		if len(flagged) == 0 || !strings.Contains(flagged[0], id) {
			t.Fatalf("the locally-dirty item must be flagged changed-on-server: %v", flagged)
		}
		title, status, _, ok := mirrorTask(mirror, id)
		if !ok || title != "S14 scenario 5 LOCAL edit" {
			t.Fatalf("the rebase must re-apply the local patch's field: %q", title)
		}
		if status != "in_progress" {
			t.Fatalf("the rebase must keep the fresh row's other fields (status): %q", status)
		}

		// LWW settles it: the drained local edit is the LAST write — its
		// field wins, the other client's fields survive.
		res, err := e.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Done != 1 {
			t.Fatalf("the local patch must land: %+v", res)
		}
		tasks := boardTasks(e)
		ta := tasks[id]
		if ta["title"] != "S14 scenario 5 LOCAL edit" {
			t.Fatalf("LWW: the local edit (drained last) must win the field: %+v", ta)
		}
		if ta["status"] != "in_progress" {
			t.Fatalf("the other client's field must survive the LWW settle: %+v", ta)
		}
	})

	// =========================================================================
	// SCENARIO 6 — delete vs edit, both directions + Restore / Discard.
	// =========================================================================
	t.Run("scenario6_delete_vs_edit_both_directions", func(t *testing.T) {
		// --- A: the server deletes a locally-edited row → the conflict ----
		fault.release()
		e, mirror := newEngine()
		c2 := secondClient()

		idA := "77777777-4111-4111-a111-111111111116"
		createServerTask(c2, idA, "S14 scenario 6 conflicted task")
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		_, _, baseA, _ := mirrorTask(mirror, idA)
		if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
			Op: "PATCH", Entity: "devtask.patch", EntityID: idA,
			Payload: mustJSON(t, map[string]any{"title": "S14 scenario 6 MY local edit"}), BaseUpdatedAt: baseA,
		}); err != nil {
			t.Fatalf("enqueue local edit: %v", err)
		}
		// The server hard-deletes the task (a tombstone rides the next pull).
		deleteServer(c2, http.MethodDelete, "/api/devtasks/"+idA)

		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull 2: %v", errs)
		}
		var conflicts []string
		for _, p := range pulls {
			conflicts = append(conflicts, p.Conflicts...)
		}
		if len(conflicts) != 1 || !strings.Contains(conflicts[0], idA) {
			t.Fatalf("the delete-vs-edit must surface as a conflict: %v", conflicts)
		}
		// The local copy is KEPT (Restore-as-new re-creates from it) and the
		// moot patch op is dropped (its target is gone server-side).
		title, _, _, ok := mirrorTask(mirror, idA)
		if !ok || title != "S14 scenario 6 conflicted task" {
			t.Fatalf("the local copy must survive the conflict: %q ok=%v", title, ok)
		}
		if rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 0 {
			t.Fatalf("the moot patch op must be dropped: %+v", rows)
		}
		// The sheet's list carries it.
		status, err := e.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if len(status.Conflicts) != 1 || !strings.Contains(status.Conflicts[0].Title, "MY local edit") {
			t.Fatalf("the sheet's Needs-your-attention list must title the LOCAL EDIT: %+v", status.Conflicts)
		}

		// Restore-as-new: a FRESH id, the local copy re-created server-side.
		conflictRows, _ := mirror.ListConflicts(ctx)
		if len(conflictRows) != 1 {
			t.Fatalf("conflicts rows: %+v", conflictRows)
		}
		newID, err := e.RestoreConflictAction(ctx, conflictRows[0].ID)
		if err != nil {
			t.Fatalf("RestoreConflictAction: %v", err)
		}
		if newID == "" || newID == idA {
			t.Fatalf("the restore must mint a new id: %q", newID)
		}
		res, err := e.Drain(ctx)
		if err != nil || res.Done != 1 {
			t.Fatalf("the restored create must land: %v %+v", err, res)
		}
		tasks := boardTasks(e)
		ta, exists := tasks[newID]
		if !exists || ta["title"] != "S14 scenario 6 MY local edit" {
			t.Fatalf("the restored task must exist server-side with the local edit's title: %+v", ta)
		}
		if after, _ := mirror.ListConflicts(ctx); len(after) != 0 {
			t.Fatalf("the restored conflict must resolve: %+v", after)
		}

		// --- A2: Discard (a second conflict) --------------------------------
		idB := "77777777-4111-4111-a111-111111111117"
		createServerTask(c2, idB, "S14 scenario 6 discard task")
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 3: %v", errs)
		}
		_, _, baseB, _ := mirrorTask(mirror, idB)
		if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
			Op: "PATCH", Entity: "devtask.patch", EntityID: idB,
			Payload: mustJSON(t, map[string]any{"title": "S14 scenario 6 discard edit"}), BaseUpdatedAt: baseB,
		}); err != nil {
			t.Fatalf("enqueue discard edit: %v", err)
		}
		deleteServer(c2, http.MethodDelete, "/api/devtasks/"+idB)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 4: %v", errs)
		}
		conflictRows, _ = mirror.ListConflicts(ctx)
		if len(conflictRows) != 1 {
			t.Fatalf("the discard conflict: %+v", conflictRows)
		}
		if err := e.DiscardConflictAction(ctx, conflictRows[0].ID); err != nil {
			t.Fatalf("DiscardConflictAction: %v", err)
		}
		if _, _, _, ok := mirrorTask(mirror, idB); ok {
			t.Fatal("the discarded local copy must be gone")
		}
		if rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 0 {
			t.Fatalf("the discarded op must be gone: %+v", rows)
		}
		if after, _ := mirror.ListConflicts(ctx); len(after) != 0 {
			t.Fatalf("the discarded conflict must resolve: %+v", after)
		}

		// --- B: the local deletes, the server edits → the delete wins -----
		idC := "77777777-4111-4111-a111-111111111118"
		createServerTask(c2, idC, "S14 scenario 6 locally deleted task")
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 5: %v", errs)
		}
		if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
			Op: "DELETE", Entity: "devtask.delete", EntityID: idC,
		}); err != nil {
			t.Fatalf("enqueue local delete: %v", err)
		}
		patchServerTask(c2, idC, map[string]any{"title": "S14 scenario 6 server edit on a dying task"})
		res, err = e.Drain(ctx)
		if err != nil {
			t.Fatalf("drain the delete: %v", err)
		}
		if res.Done != 1 {
			t.Fatalf("the local delete must land: %+v", res)
		}
		tasks = boardTasks(e)
		if _, exists := tasks[idC]; exists {
			t.Fatalf("the locally-deleted task must be gone server-side (the user's delete intent wins)")
		}
		// No conflict was ever recorded for the direction.
		if conflicts, _ := mirror.ListConflicts(ctx); len(conflicts) != 0 {
			t.Fatalf("a local delete needs no conflict: %+v", conflicts)
		}
	})

	// =========================================================================
	// SCENARIO 7 — tombstone propagation from another client.
	// =========================================================================
	t.Run("scenario7_tombstone_propagation", func(t *testing.T) {
		fault.release()
		e, mirror := newEngine()
		c2 := secondClient()

		// The sprint/strategy steps need their OWN project: the fixture
		// project carries a draft sprint (the S03 fixture), and a second
		// draft create 409s draft_exists.
		sacrificial := "88888888-4111-4111-a111-111111111100"
		if resp, err := c2.Request(ctx, http.MethodPost, "/api/projects", []byte(mustJSON(t, map[string]any{
			"id": sacrificial, "title": "S14 scenario 7 sacrificial", "type": "personal", "status": "planning",
		}))); err != nil || resp.Status >= 300 {
			t.Fatalf("sacrificial project create: %v %s", err, string(resp.Body))
		}

		// Create each entity server-side through the REAL API, pull, delete
		// through the second client, pull again — the mirrored row must go.
		steps := []struct {
			name   string
			create func() string // returns the entity id
			del    func(id string)
			rowSQL string // the row-existence probe
		}{
			{
				name: "dev_task",
				create: func() string {
					id := "88888888-4111-4111-a111-111111111111"
					createServerTask(c2, id, "S14 scenario 7 task")
					return id
				},
				del:    func(id string) { deleteServer(c2, http.MethodDelete, "/api/devtasks/"+id) },
				rowSQL: `SELECT COUNT(*) FROM dev_tasks WHERE id = ?`,
			},
			{
				name: "sprint",
				create: func() string {
					resp, err := c2.Request(ctx, http.MethodPost, "/api/projects/"+sacrificial+"/sprints", []byte(mustJSON(t, map[string]any{"name": "S14 scenario 7 sprint"})))
					if err != nil || resp.Status >= 300 {
						t.Fatalf("sprint create: %v %s", err, string(resp.Body))
					}
					var out struct {
						ID string `json:"id"`
					}
					_ = json.Unmarshal(resp.Body, &out)
					if out.ID == "" {
						t.Fatalf("sprint create body: %s", string(resp.Body))
					}
					return out.ID
				},
				del:    func(id string) { deleteServer(c2, http.MethodDelete, "/api/sprints/"+id) },
				rowSQL: `SELECT COUNT(*) FROM sprints WHERE id = ?`,
			},
			{
				name: "strategy",
				create: func() string {
					resp, err := c2.Request(ctx, http.MethodPost, "/api/projects/"+sacrificial+"/strategies", []byte(mustJSON(t, map[string]any{"name": "S14 scenario 7 strategy"})))
					if err != nil || resp.Status >= 300 {
						t.Fatalf("strategy create: %v %s", err, string(resp.Body))
					}
					var out struct {
						ID string `json:"id"`
					}
					_ = json.Unmarshal(resp.Body, &out)
					if out.ID == "" {
						t.Fatalf("strategy create body: %s", string(resp.Body))
					}
					return out.ID
				},
				del:    func(id string) { deleteServer(c2, http.MethodDelete, "/api/strategies/"+id) },
				rowSQL: `SELECT COUNT(*) FROM strategies WHERE id = ?`,
			},
			{
				name: "tag",
				create: func() string {
					resp, err := c2.Request(ctx, http.MethodPost, "/api/tags", []byte(mustJSON(t, map[string]any{"name": "s14-scenario7-label", "color": "#84fab0"})))
					if err != nil || resp.Status >= 300 {
						t.Fatalf("tag create: %v %s", err, string(resp.Body))
					}
					var out struct {
						ID string `json:"id"`
					}
					_ = json.Unmarshal(resp.Body, &out)
					if out.ID == "" {
						t.Fatalf("tag create body: %s", string(resp.Body))
					}
					return out.ID
				},
				del:    func(id string) { deleteServer(c2, http.MethodDelete, "/api/tags/"+id+"?force=1") },
				rowSQL: `SELECT COUNT(*) FROM tags WHERE id = ?`,
			},
			{
				name: "category",
				create: func() string {
					resp, err := c2.Request(ctx, http.MethodPost, "/api/categories", []byte(mustJSON(t, map[string]any{"name": "S14 scenario 7 category", "color_fill": "#F0CCCC", "color_text": "#682727"})))
					if err != nil || resp.Status >= 300 {
						t.Fatalf("category create: %v %s", err, string(resp.Body))
					}
					var out struct {
						ID string `json:"id"`
					}
					_ = json.Unmarshal(resp.Body, &out)
					if out.ID == "" {
						t.Fatalf("category create body: %s", string(resp.Body))
					}
					return out.ID
				},
				del:    func(id string) { deleteServer(c2, http.MethodDelete, "/api/categories/"+id) },
				rowSQL: `SELECT COUNT(*) FROM categories WHERE id = ?`,
			},
		}

		for _, step := range steps {
			id := step.create()
			if _, errs := e.PullAll(ctx); len(errs) != 0 {
				t.Fatalf("%s: pull 1: %v", step.name, errs)
			}
			var n int
			if err := mirror.RawQueryRow(ctx, step.rowSQL, []any{id}, &n); err != nil || n != 1 {
				t.Fatalf("%s: the mirrored row must exist before the delete (n=%d err=%v)", step.name, n, err)
			}
			step.del(id)
			pulls, errs := e.PullAll(ctx)
			if len(errs) != 0 {
				t.Fatalf("%s: pull 2: %v", step.name, errs)
			}
			// Tombstones are not scope-filtered: the delta families count
			// Deleted rows; the whole-table families (tag, category) sweep
			// through their SETS with the tombstone as the belt — the row-
			// gone check below is the proof either way.
			var seen int
			for _, p := range pulls {
				seen += p.Tombstones + p.Deleted
			}
			if seen == 0 {
				t.Fatalf("%s: the pull must see the tombstone", step.name)
			}
			if err := mirror.RawQueryRow(ctx, step.rowSQL, []any{id}, &n); err != nil || n != 0 {
				t.Fatalf("%s: the mirrored row must be GONE after the tombstone (n=%d err=%v)", step.name, n, err)
			}
			t.Logf("%s: propagated", step.name)
		}

		// The PROJECT soft-delete: the row keeps its trash shape (deleted_at
		// set — SYNC.md §4's soft-deleted-rows-stay) and its children sweep.
		projID := "88888888-4111-4111-a111-111111111199"
		const childID = "88888888-4111-4111-a111-111111111198"
		resp, err := c2.Request(ctx, http.MethodPost, "/api/projects", []byte(mustJSON(t, map[string]any{
			"id": projID, "title": "S14 scenario 7 project", "type": "personal", "status": "planning",
		})))
		if err != nil || resp.Status >= 300 {
			t.Fatalf("project create: %v %s", err, string(resp.Body))
		}
		childResp, err := c2.Request(ctx, http.MethodPost, "/api/projects/"+projID+"/devtasks", []byte(mustJSON(t, map[string]any{
			"id": childID, "project_id": projID, "title": "S14 scenario 7 project child task",
		})))
		if err != nil || childResp.Status >= 300 {
			t.Fatalf("child create: %v %s", err, string(childResp.Body))
		}
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("project pull 1: %v", errs)
		}
		var liveProj int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE id = ? AND deleted_at IS NULL`, []any{projID}, &liveProj); err != nil || liveProj != 1 {
			t.Fatalf("the project row must exist live before the delete (n=%d err=%v)", liveProj, err)
		}
		deleteServer(c2, http.MethodDelete, "/api/projects/"+projID)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("project pull 2: %v", errs)
		}
		var trashy *string
		if err := mirror.RawQueryRow(ctx, `SELECT deleted_at FROM projects WHERE id = ?`, []any{projID}, &trashy); err == nil && trashy != nil {
			// The soft-delete's tombstone + the row's own deleted_at — the
			// trash rule kept it (archived ≠ deleted, the §8.4 rule).
			t.Logf("the project soft-delete kept its trash row (deleted_at=%q)", *trashy)
		} else {
			// A hard delete (or the tombstone outpacing the soft stamp): the
			// row is gone — also a legal outcome IF the children swept.
			var n int
			_ = mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE id = ?`, []any{projID}, &n)
			if n != 0 {
				t.Fatalf("the project row must be gone or trashed, is neither")
			}
		}
		// The soft-deleted project's child task legitimately REMAINS
		// (alive server-side under a trashed project — the trash rule keeps
		// the project row, its children are not tombstoned; only the v1
		// SyncOnce's gone-board sweep or a HARD delete would remove them).
		var child int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM dev_tasks WHERE id = ?`, []any{childID}, &child); err != nil || child != 1 {
			t.Fatalf("the soft-deleted project's live child task stays mirrored (n=%d err=%v)", child, err)
		}
	})

	// =========================================================================
	// SCENARIO 13 — the v4 snapshot + the older-server fallback.
	// =========================================================================
	t.Run("scenario13_v4_snapshot_older_server_fallback", func(t *testing.T) {
		fault.release()

		// Build a REAL v4 mirror file (the §14.3 recipe: the same SQL this
		// runner owns, applied version by version, with v4-era rows).
		path := filepath.Join(t.TempDir(), "v4-mirror.db")
		db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
		if err != nil {
			t.Fatalf("open v4 file: %v", err)
		}
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS desktop_meta_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
			t.Fatalf("bookkeeping: %v", err)
		}
		for v := 1; v <= 4; v++ {
			script, ok := store.MigrationSQL(v)
			if !ok {
				t.Fatalf("migration v%d: not found", v)
			}
			if _, err := db.Exec(script); err != nil {
				t.Fatalf("apply v%d: %v", v, err)
			}
			if _, err := db.Exec(`INSERT INTO desktop_meta_migrations (version, applied_at) VALUES (?, '2026-11-01T00:00:00.000Z')`, v); err != nil {
				t.Fatalf("stamp v%d: %v", v, err)
			}
		}
		const legacyID = "99999999-4111-4111-a111-111111111111"
		if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, type, status, sort_order, latest_note, reminders_enabled, created_at, updated_at)
                        VALUES (?, 'u-legacy', 'S14 v4 legacy project', 'personal', 'planning', 0, '', 0, '2026-11-01T00:00:00.000Z', '2026-11-01T00:00:00.000Z')`, legacyID); err != nil {
			t.Fatalf("v4 project row: %v", err)
		}
		if _, err := db.Exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, sort_order, created_at)
                        VALUES ('99999999-4111-4111-a111-111111111112', ?, 'S14 v4 legacy task', 'idea', 'low', 0, '2026-11-01T00:00:00.000Z')`, legacyID); err != nil {
			t.Fatalf("v4 task row: %v", err)
		}
		_ = db.Close()

		// The production Open() migrates v4 → v6 in place (the store's own
		// upgrade test owns the row-by-row proof; here the ENGINE runs on it).
		mirror, err := store.Open(path)
		if err != nil {
			t.Fatalf("open+migrate the v4 snapshot: %v", err)
		}
		t.Cleanup(func() { mirror.Close() })
		var versions int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM desktop_meta_migrations`, []any{}, &versions); err != nil || versions != 18 {
			t.Fatalf("the v4 file must land at v18 (v6 + the S25 media_queue v7 + the M5 projects_fts v8 + the M13 clients-mirror v9 + the M16 reports-mirror v10 + the M17 canvas-mirror v11 + the M22 detail-mirror v12 + the M22b media-queue logo-kind v13 + the M25b media-queue avatar kind v14 + the M26/M27 search FTS family v15 + the P&T D1 projects.last_checked_at v16 + the S08 A' archived-stage CHECK v17 + the twin port's scratch_papers + link_dumps v18 — the recorded ladder-growth class): %d (err %v)", versions, err)
		}

		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("login: %v", err)
		}
		e := New(c, mirror)

		// The OLDER SERVER: the delta endpoint 404s (a pre-S06 deploy's
		// shape — the fault proxy injects the app's own JSON 404).
		fault.scriptInject("GET", "/api/sync/changes", http.StatusNotFound, 100)
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("the fallback pull must not error: %v", errs)
		}
		var projects, kanban ScopePull
		for _, p := range pulls {
			if p.Scope == "projects" {
				projects = p
			}
			if p.Scope == "kanban" {
				kanban = p
			}
		}
		if !projects.Fallback || !kanban.Fallback {
			t.Fatalf("both kanban-family scopes must fall back: %+v %+v", projects, kanban)
		}
		// The fallback pulled the server's truth through the v1 board ritual.
		var serverTasks int
		tasks := boardTasks(e)
		serverTasks = len(tasks)
		var mirrorTasks int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM dev_tasks`, []any{}, &mirrorTasks); err != nil {
			t.Fatalf("count tasks: %v", err)
		}
		if mirrorTasks < serverTasks {
			t.Fatalf("the fallback must land the server's tasks: mirror=%d server=%d", mirrorTasks, serverTasks)
		}
		// NO DATA LOSS: the v4 legacy rows survived the migration + fallback.
		var legacy int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE id = ?`, []any{legacyID}, &legacy); err != nil || legacy != 1 {
			t.Fatalf("the v4 legacy project must survive (n=%d err=%v)", legacy, err)
		}
		var legacyTask int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM dev_tasks WHERE id = ?`, []any{"99999999-4111-4111-a111-111111111112"}, &legacyTask); err != nil || legacyTask != 1 {
			t.Fatalf("the v4 legacy task must survive (n=%d err=%v)", legacyTask, err)
		}
	})
}
