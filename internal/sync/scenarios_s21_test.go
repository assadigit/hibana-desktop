package sync

// scenarios_s21_test.go — THE §14.3 SCENARIO 4-8 BATTERY FOR THE TO-DO (spec
// §15A row S21's exit check: "scenarios 2-8 for To-do green"), the S14/S20
// harness's extension:
//
//      scenario 4  duplicate-safety: the connection dies AFTER the server
//                  committed a To-do create but before the reply — the replay
//                  lands exactly one row (the S05 idempotent-create contract).
//      scenario 5  same-field conflict: the other client and this one edit the
//                  same field — the pull REBASES the local patch onto the fresh
//                  server row ("changed on server"), the drain settles it LWW
//                  (the local edit wins its field, the server's other fields
//                  survive).
//      scenario 6  delete vs edit, both directions + Restore-as-new / Discard:
//                  the server hard-deletes a locally-edited row → the conflict +
//                  the kept local copy; Restore re-creates it with a fresh id;
//                  Discard drops it. The local delete vs the server edit → the
//                  delete wins, no conflict.
//      scenario 7  tombstone propagation: another client's hard delete removes
//                  the mirrored task (and its journal note rides the whole-set
//                  replace).
//      scenario 8  THE RECURRENCE IDEMPOTENCE ROUND (§9.4's own scenario — "a
//                  reset that Go performs offline must not duplicate when the
//                  server later performs it"): the completed daily task goes due;
//                  the post-pull reset opens it LOCALLY with NO outbox op; a
//                  second simulated day re-opens it through the board load; the
//                  server's own board load (the other client) performs the same
//                  reset; the pull CONVERGES the two — one row, the same values,
//                  zero ops, zero conflicts.
//
// Opt-in (boots a Node server + migrations; ~1 min):
// HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC=<hibana-source checkout> — the
// desktop.yml sync-scenarios lane sets both (the shared harness gate).

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/store"
)

func TestS21TodoScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S21 To-do scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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
	t.Logf("localnode up: %s (db %s)", st.Base, st.DbPath)

	fault := newS13Fault(st.Base)
	proxy := httptest.NewUnstartedServer(fault.handler())
	proxy.Listener = mustListen(t, proxyPort)
	proxy.Start()
	t.Cleanup(proxy.Close)

	// The server's SQLite file (the recurrence scenario's day-pass stamps).
	sdb, err := sql.Open("sqlite", st.DbPath+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("server db open: %v", err)
	}
	defer sdb.Close()

	newEngine := func() (*Engine, *store.Store, *api.Client) {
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
		return e, mirror, c
	}
	// secondClient is "another client" (the web): a REAL api.Client talking
	// DIRECTLY to the server — its writes are the server-side truth.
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

	// The To-do helpers (the S20 battery's shapes).
	sdBoard := func(c *api.Client) map[string]map[string]any {
		t.Helper()
		resp, err := c.RequestFresh(ctx, http.MethodGet, "/api/sadhana", nil)
		if err != nil {
			t.Fatalf("board read: %v", err)
		}
		var board struct {
			Tasks map[string][]map[string]any `json:"tasks"`
		}
		if err := json.Unmarshal(resp.Body, &board); err != nil {
			t.Fatalf("board decode: %v", err)
		}
		out := map[string]map[string]any{}
		for q, arr := range board.Tasks {
			for _, row := range arr {
				id, _ := row["id"].(string)
				out[id] = row
				_ = q
			}
		}
		return out
	}
	sdCreate := func(c *api.Client, id, title string, recurring bool) string {
		t.Helper()
		body := map[string]any{"id": id, "title": title, "quadrant": 2}
		if recurring {
			body["recurring"] = true
			body["recur_type"] = "daily"
		}
		raw, _ := json.Marshal(body)
		resp, err := c.Request(ctx, http.MethodPost, "/api/sadhana/tasks", raw)
		if err != nil {
			t.Fatalf("second-client create %s: %v", id, err)
		}
		if resp.Status != http.StatusCreated && resp.Status != http.StatusOK {
			t.Fatalf("second-client create %s: %d %s", id, resp.Status, string(resp.Body))
		}
		return id
	}
	sdPatch := func(c *api.Client, id string, fields map[string]any) {
		t.Helper()
		raw, _ := json.Marshal(fields)
		resp, err := c.Request(ctx, http.MethodPatch, "/api/sadhana/tasks/"+id, raw)
		if err != nil {
			t.Fatalf("second-client patch %s: %v", id, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client patch %s: %d %s", id, resp.Status, string(resp.Body))
		}
	}
	sdHardDelete := func(c *api.Client, id string) {
		t.Helper()
		resp, err := c.Request(ctx, http.MethodDelete, "/api/sadhana/tasks/"+id+"/hard", nil)
		if err != nil {
			t.Fatalf("second-client hard delete %s: %v", id, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client hard delete %s: %d %s", id, resp.Status, string(resp.Body))
		}
	}
	mirrorTodo := func(mirror *store.Store, id string) (done int, recurLast sql.NullString, updatedAt string, ok bool) {
		t.Helper()
		err := mirror.RawQueryRow(ctx, `SELECT done, recur_last, COALESCE(updated_at,'') FROM sadhana_tasks WHERE id = ?`,
			[]any{id}, &done, &recurLast, &updatedAt)
		return done, recurLast, updatedAt, err == nil
	}

	// =========================================================================
	// SCENARIO 4 — duplicate-safety: kill AFTER the server committed a create.
	// =========================================================================
	t.Run("scenario4_duplicate_safety_kill_after_commit", func(t *testing.T) {
		fault.release()
		e, mirror, _ := newEngine()
		// The honest precondition: the app synced + captured the chrome
		// before the offline stretch (the S20 scenario-2 harness's own order).
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		if err := e.RefreshChrome(ctx); err != nil {
			t.Fatalf("chrome: %v", err)
		}
		reg := localapi.New(mirror)
		localWrite := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h, ok := reg.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(rec, req)
			return rec
		}

		// The offline create through the REAL Lane B.
		rec := localWrite(http.MethodPost, "/api/sadhana/tasks",
			mustJSON(t, map[string]any{"title": "S21 scenario 4 offline to-do", "quadrant": 1}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)

		// The server COMMITTED the create, then the connection dies before the
		// reply — the drain's outcome is unknown from this side: the op HOLDS
		// (never drops, never dead-letters an unknown).
		fault.scriptKillAfterCommit(http.MethodPost, "/api/sadhana/tasks", 1)
		res, err := e.Drain(ctx)
		if err != nil {
			t.Fatalf("the killed drain: %v", err)
		}
		if res.Held != 1 || !res.Stopped || res.Done != 0 {
			t.Fatalf("the killed create must hold (unknown outcome), got %+v", res)
		}
		if n := fault.forwardedCount(http.MethodPost, "/api/sadhana/tasks"); n != 1 {
			t.Fatalf("the create must have REACHED the server exactly once before the kill, forwarded=%d", n)
		}

		// The replay round — safe NOW (the S05 idempotent-create contract):
		// the same client id replays, the server answers 200 SAME BODY.
		res, err = e.Drain(ctx)
		if err != nil {
			t.Fatalf("the replay drain: %v", err)
		}
		if res.Done != 1 {
			t.Fatalf("the replay must land the create (the idempotent-create contract): %+v", res)
		}
		if n := fault.forwardedCount(http.MethodPost, "/api/sadhana/tasks"); n != 2 {
			t.Fatalf("the replay must be a REAL second request, forwarded=%d", n)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty after the replay: %d", n)
		}

		// EXACTLY ONE row server-side (the §14.3 rule: the server state read
		// back through the real API is the assertion).
		board := sdBoard(e.client)
		n := 0
		for _, row := range board {
			if row["title"] == "S21 scenario 4 offline to-do" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicate-safety: %d rows titled the offline to-do (want 1)", n)
		}
		if _, ok := board[created.ID]; !ok {
			t.Fatalf("the created to-do %s must exist server-side under its client id", created.ID)
		}
	})

	// =========================================================================
	// SCENARIO 5 — same-field conflict: LWW + rebase.
	// =========================================================================
	t.Run("scenario5_same_field_lww_rebase", func(t *testing.T) {
		fault.release()
		e, mirror, _ := newEngine()
		c2 := secondClient()
		reg := localapi.New(mirror)
		localWrite := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h, ok := reg.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(rec, req)
			return rec
		}

		id := "62100005-4111-4111-a111-111111111115"
		sdCreate(c2, id, "S21 scenario 5 shared to-do", false)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		if err := e.RefreshChrome(ctx); err != nil {
			t.Fatalf("chrome: %v", err)
		}

		// The local edit queues through the REAL Lane B (base = the server's
		// current stamp, read from the mirrored row).
		rec := localWrite(http.MethodPatch, "/api/sadhana/tasks/"+id,
			mustJSON(t, map[string]any{"title": "S21 scenario 5 LOCAL edit"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the local edit: %d %s", rec.Code, rec.Body.String())
		}

		// The OTHER client moves the SAME field (title) AND another (emoji) —
		// the server's updated_at moves past the local base.
		sdPatch(c2, id, map[string]any{"title": "S21 scenario 5 SERVER edit", "emoji": "🎯"})

		// The pull rebases: the fresh server row lands, the local patch is
		// re-applied on top, the item is flagged "changed on server".
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull 2: %v", errs)
		}
		var flagged []string
		for _, p := range pulls {
			flagged = append(flagged, p.ChangedOnServer...)
		}
		if len(flagged) == 0 || !strings.Contains(flagged[0], id) {
			t.Fatalf("the locally-dirty to-do must be flagged changed-on-server: %v", flagged)
		}
		var title, emoji string
		if err := mirror.RawQueryRow(ctx, `SELECT title, emoji FROM sadhana_tasks WHERE id = ?`, []any{id}, &title, &emoji); err != nil {
			t.Fatalf("mirror read: %v", err)
		}
		if title != "S21 scenario 5 LOCAL edit" {
			t.Fatalf("the rebase must re-apply the local patch's field: %q", title)
		}
		if emoji != "🎯" {
			t.Fatalf("the rebase must keep the fresh row's other fields (emoji): %q", emoji)
		}

		// LWW settles it: the drained local edit is the LAST write.
		res, err := e.Drain(ctx)
		if err != nil || res.Done != 1 {
			t.Fatalf("the local patch must land: %v %+v", err, res)
		}
		board := sdBoard(e.client)
		row, ok := board[id]
		if !ok {
			t.Fatal("the shared to-do must exist server-side")
		}
		if row["title"] != "S21 scenario 5 LOCAL edit" {
			t.Fatalf("LWW: the local edit (drained last) must win the field: %+v", row)
		}
		if row["emoji"] != "🎯" {
			t.Fatalf("the other client's field must survive the LWW settle: %+v", row)
		}
	})

	// =========================================================================
	// SCENARIO 6 — delete vs edit, both directions + Restore / Discard.
	// =========================================================================
	t.Run("scenario6_delete_vs_edit_both_directions", func(t *testing.T) {
		// --- A: the server hard-deletes a locally-edited row → the conflict.
		fault.release()
		e, mirror, _ := newEngine()
		c2 := secondClient()
		reg := localapi.New(mirror)
		localWrite := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h, ok := reg.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(rec, req)
			return rec
		}

		idA := "62100006-4111-4111-a111-111111111116"
		sdCreate(c2, idA, "S21 scenario 6 conflicted to-do", false)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		if err := e.RefreshChrome(ctx); err != nil {
			t.Fatalf("chrome: %v", err)
		}
		rec := localWrite(http.MethodPatch, "/api/sadhana/tasks/"+idA,
			mustJSON(t, map[string]any{"title": "S21 scenario 6 MY local edit"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the local edit: %d %s", rec.Code, rec.Body.String())
		}
		// The server hard-deletes (the tombstone rides the next pull).
		sdHardDelete(c2, idA)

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
		// moot patch op is dropped.
		var title string
		if err := mirror.RawQueryRow(ctx, `SELECT title FROM sadhana_tasks WHERE id = ?`, []any{idA}, &title); err != nil || title != "S21 scenario 6 MY local edit" {
			t.Fatalf("the local copy must survive the conflict with the local edit: %q err=%v", title, err)
		}
		if rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 0 {
			t.Fatalf("the moot patch op must be dropped: %+v", rows)
		}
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
		board := sdBoard(e.client)
		row, exists := board[newID]
		if !exists || row["title"] != "S21 scenario 6 MY local edit" {
			t.Fatalf("the restored to-do must exist server-side with the local edit's title: %+v", row)
		}
		if after, _ := mirror.ListConflicts(ctx); len(after) != 0 {
			t.Fatalf("the restored conflict must resolve: %+v", after)
		}

		// --- A2: Discard (a second conflict) --------------------------------
		idB := "62100006-4111-4111-a111-111111111117"
		sdCreate(c2, idB, "S21 scenario 6 discard to-do", false)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 3: %v", errs)
		}
		rec = localWrite(http.MethodPatch, "/api/sadhana/tasks/"+idB,
			mustJSON(t, map[string]any{"title": "S21 scenario 6 discard edit"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the discard edit: %d %s", rec.Code, rec.Body.String())
		}
		sdHardDelete(c2, idB)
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
		if _, _, _, ok := mirrorTodo(mirror, idB); ok {
			t.Fatal("the discarded local copy must be gone")
		}
		if rows, _ := mirror.ListOutbox(ctx, store.OutboxStatePending); len(rows) != 0 {
			t.Fatalf("the discarded op must be gone: %+v", rows)
		}
		if after, _ := mirror.ListConflicts(ctx); len(after) != 0 {
			t.Fatalf("the discarded conflict must resolve: %+v", after)
		}

		// --- B: the local deletes, the server edits → the delete wins ------
		idC := "62100006-4111-4111-a111-111111111118"
		sdCreate(c2, idC, "S21 scenario 6 locally deleted to-do", false)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 5: %v", errs)
		}
		rec = localWrite(http.MethodDelete, "/api/sadhana/tasks/"+idC, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("the local delete: %d %s", rec.Code, rec.Body.String())
		}
		sdPatch(c2, idC, map[string]any{"title": "S21 scenario 6 server edit on a dying to-do"})
		res, err = e.Drain(ctx)
		if err != nil {
			t.Fatalf("drain the delete: %v", err)
		}
		if res.Done != 1 {
			t.Fatalf("the local delete must land: %+v", res)
		}
		board = sdBoard(e.client)
		if _, exists := board[idC]; exists {
			t.Fatal("the locally-deleted to-do must be off the live board (the user's delete intent wins)")
		}
		if rows, _ := mirror.ListConflicts(ctx); len(rows) != 0 {
			t.Fatalf("a local delete needs no conflict: %+v", rows)
		}
	})

	// =========================================================================
	// SCENARIO 7 — tombstone propagation from another client.
	// =========================================================================
	t.Run("scenario7_tombstone_propagation", func(t *testing.T) {
		fault.release()
		e, mirror, _ := newEngine()
		c2 := secondClient()

		id := "62100007-4111-4111-a111-111111111119"
		sdCreate(c2, id, "S21 scenario 7 doomed to-do", false)
		noteResp, err := c2.Request(ctx, http.MethodPost, "/api/sadhana/tasks/"+id+"/notes",
			[]byte(mustJSON(t, map[string]any{"text": "a journal note that dies with its task"})))
		if err != nil || noteResp.Status >= 300 {
			t.Fatalf("the journal note: %v %s", err, string(noteResp.Body))
		}
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		// Both rows are mirrored.
		var n int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM sadhana_tasks WHERE id = ?`, []any{id}, &n); err != nil || n != 1 {
			t.Fatalf("the mirrored task must exist pre-tombstone: %d err=%v", n, err)
		}
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM sadhana_updates WHERE task_id = ?`, []any{id}, &n); err != nil || n != 1 {
			t.Fatalf("the mirrored journal note must exist pre-tombstone: %d err=%v", n, err)
		}

		// The other client hard-deletes the task (the tombstone + the
		// whole-set note reconciliation ride the next pull).
		sdHardDelete(c2, id)
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 2: %v", errs)
		}
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM sadhana_tasks WHERE id = ?`, []any{id}, &n); err != nil || n != 0 {
			t.Fatalf("the tombstone must remove the mirrored task: %d err=%v", n, err)
		}
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM sadhana_updates WHERE task_id = ?`, []any{id}, &n); err != nil || n != 0 {
			t.Fatalf("the journal note must ride the whole-set replace out of the mirror: %d err=%v", n, err)
		}
	})

	// =========================================================================
	// SCENARIO 8 — the recurrence idempotence round (§9.4's own scenario).
	// =========================================================================
	t.Run("scenario8_recurrence_idempotence", func(t *testing.T) {
		fault.release()
		e, mirror, _ := newEngine()
		c2 := secondClient()
		reg := localapi.New(mirror)

		// The recurring task, completed server-side; the harness then stamps
		// its recur_last to YESTERDAY (the simulated day pass — the same
		// direct-stamp setup the parity battery uses; recur_last is not
		// writable through the API).
		id := "62100008-4111-4111-a111-111111111120"
		sdCreate(c2, id, "S21 scenario 8 recurring to-do", true)
		if resp, err := c2.Request(ctx, http.MethodPost, "/api/sadhana/tasks/"+id+"/complete", nil); err != nil || resp.Status >= 300 {
			t.Fatalf("the server-side complete: %v %s", err, string(resp.Body))
		}
		yesterday := func() string { return time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02") }
		stampServerYesterday := func() {
			t.Helper()
			yd := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
			if _, err := sdb.ExecContext(ctx, `UPDATE sadhana_tasks SET recur_last = ? WHERE id = ?`, yd, id); err != nil {
				t.Fatalf("the server day-pass stamp: %v", err)
			}
		}
		stampServerYesterday()
		_ = yesterday

		// Pull: the mirrored row lands done=1/recur_last=yesterday — and the
		// POST-PULL RESET (§9.4's own wiring) immediately re-opens it locally.
		// The chrome capture comes FIRST (the SyncRound order — connect's
		// RefreshChrome precedes the pull; the login flow's first pull
		// precedes its capture, and that one miss is covered by the
		// board-load pass + every cadence round's pull — RECON §24).
		if err := e.RefreshChrome(ctx); err != nil {
			t.Fatalf("chrome: %v", err)
		}
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 1: %v", errs)
		}
		done, rl, _, ok := mirrorTodo(mirror, id)
		if !ok || done != 0 || !rl.Valid {
			t.Fatalf("the post-pull reset must re-open the due recurring task locally: done=%d recur_last=%v ok=%v", done, rl, ok)
		}
		// THE IDEMPOTENCE LAW: the local reset enqueues NOTHING.
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			rows, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the recurrence reset must never enqueue outbox ops: %d %+v", n, rows)
		}

		// THE OFFLINE BOARD LOAD (Lane B — no network involved): the open row
		// stays open, still no ops, and the SERVER's row is untouched (done=1,
		// recur_last=yesterday — the server has not loaded its board since).
		req := httptest.NewRequest(http.MethodGet, "/api/sadhana", nil)
		rec := httptest.NewRecorder()
		h, owned := reg.Lookup(req)
		if !owned {
			t.Fatal("the local board read must be owned (warm mirror + me cache)")
		}
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline board read: %d %s", rec.Code, rec.Body.String())
		}
		var boardJSON struct {
			Tasks map[string][]struct {
				ID   string `json:"id"`
				Done bool   `json:"done"`
			} `json:"tasks"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &boardJSON); err != nil {
			t.Fatalf("board decode: %v", err)
		}
		openOnBoard := false
		for _, arr := range boardJSON.Tasks {
			for _, row := range arr {
				if row.ID == id && !row.Done {
					openOnBoard = true
				}
			}
		}
		if !openOnBoard {
			t.Fatal("the offline board must serve the reset row as OPEN (the local reset through the real Lane B read)")
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatal("the board-load reset must never enqueue outbox ops either")
		}
		var srvDone int
		var srvRL sql.NullString
		if err := sdb.QueryRowContext(ctx, `SELECT done, recur_last FROM sadhana_tasks WHERE id = ?`, id).Scan(&srvDone, &srvRL); err != nil {
			t.Fatalf("the server row read: %v", err)
		}
		if srvDone != 1 || !srvRL.Valid {
			t.Fatalf("the server's row must still be the pre-reset truth until ITS own board load: done=%d recur_last=%v", srvDone, srvRL)
		}

		// THE SECOND SIMULATED DAY: the harness stamps the mirror's row back
		// (done=1, recur_last=yesterday) — the next board load re-opens it.
		today := store.TodayIn("UTC")
		yd := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
		if _, err := mirror.DB().ExecContext(ctx, `UPDATE sadhana_tasks SET done = 1, recur_last = ? WHERE id = ?`, yd, id); err != nil {
			t.Fatalf("the mirror day-pass stamp: %v", err)
		}
		req2 := httptest.NewRequest(http.MethodGet, "/api/sadhana", nil)
		rec2 := httptest.NewRecorder()
		h2, _ := reg.Lookup(req2)
		h2.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK {
			t.Fatalf("the second board read: %d", rec2.Code)
		}
		done, rl, _, ok = mirrorTodo(mirror, id)
		if !ok || done != 0 || rl.String != today {
			t.Fatalf("the second day's board load must re-open the task with today: done=%d recur_last=%v (want %q)", done, rl, today)
		}

		// RECONNECT: the drain has nothing; the pull serves nothing (the
		// server row never moved — its updated_at predates the watermark).
		res, err := e.Drain(ctx)
		if err != nil {
			t.Fatalf("the reconnect drain: %v", err)
		}
		if res.Done != 0 {
			t.Fatalf("the recurrence round must never have anything to drain: %+v", res)
		}
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 2: %v", errs)
		}
		done, rl, _, _ = mirrorTodo(mirror, id)
		if done != 0 {
			t.Fatalf("the local reset must stand after the quiet pull: done=%d", done)
		}

		// THE OTHER CLIENT loads the board — the SERVER performs its own reset.
		_ = sdBoard(c2)
		var srvDone2 int
		var srvRL2 sql.NullString
		if err := sdb.QueryRowContext(ctx, `SELECT done, recur_last FROM sadhana_tasks WHERE id = ?`, id).Scan(&srvDone2, &srvRL2); err != nil {
			t.Fatalf("the server row read 2: %v", err)
		}
		if srvDone2 != 0 || !srvRL2.Valid {
			t.Fatalf("the server's own board load must reset its row: done=%d recur_last=%v", srvDone2, srvRL2)
		}

		// THE PULL CONVERGES THE TWO RESETS: the served row replaces the local
		// one, the values agree (done=0, recur_last=<the shared today>), and
		// the whole round cost ZERO ops and ZERO conflicts.
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("pull 3: %v", errs)
		}
		done, rl, _, _ = mirrorTodo(mirror, id)
		srvDone3, srvRL3 := srvDone2, srvRL2
		if done != srvDone3 || rl.String != srvRL3.String {
			t.Fatalf("the two resets must converge on the same values: local (done=%d recur_last=%v) vs server (done=%d recur_last=%v)",
				done, rl, srvDone3, srvRL3)
		}
		if done != 0 {
			t.Fatalf("the converged row must be open: done=%d", done)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the whole recurrence round must never enqueue ops: %d", n)
		}
		if rows, _ := mirror.ListConflicts(ctx); len(rows) != 0 {
			t.Fatalf("the recurrence convergence is conflict-free: %+v", rows)
		}
	})
}
