package sync

// scenarios_s20_test.go — THE §14.3 SCENARIO-2 + SCENARIO-3 BATTERY FOR THE
// TO-DO (spec §15A row S20's exit check), the S18 harness's extension:
//
//	scenario 2  offline (server unreachable): create, edit, reorder,
//	            complete and delete on the To-do through the REAL Lane B; a
//	            REAL store close while the drain sits mid-send on the queue's
//	            head (the row 'inflight'); the boot's RequeueInflight sweep;
//	            the reconnect FIFO drain; NOTHING LOST — the server state read
//	            back through the real API equals the ops' final truth.
//	scenario 3  reconnect → the outbox drains in order; the counts and the
//	            badges reach zero (SheetStatus + OutboxCards); the server
//	            equals the local truth (the boards compared semantically).
//
// The recurrence boundary (RECON §22.6): resetDueRecurring is S21's port —
// the writes here never trigger a server-side reset (the recurring fixture
// completes WITHIN its window), and the local write path performs no reset of
// its own.
//
// Opt-in (boots a Node server + migrations; ~1 min):
// HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC=<hibana-source checkout> — the
// desktop.yml sync-scenarios lane sets both (the shared harness gate).

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/store"
)

func TestS20TodoScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S20 To-do scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- boot the real server + the fault proxy (the S18 harness's own) ---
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

	// The fixture To-do rows, read live (the titles are fixtures.mjs's own).
	c0, err := api.New(st.Base)
	if err != nil {
		t.Fatal(err)
	}
	if err := c0.Login(ctx, st.User, st.Password); err != nil {
		t.Fatal(err)
	}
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
			quad, _ := strconv.ParseFloat(q, 64)
			for _, row := range arr {
				id, _ := row["id"].(string)
				row["quadrant"] = quad // the array key IS the quadrant (a read-back normalization)
				out[id] = row
			}
		}
		return out
	}
	sdByTitle := func(c *api.Client, title string) map[string]any {
		t.Helper()
		for _, row := range sdBoard(c) {
			if row["title"] == title {
				return row
			}
		}
		t.Fatalf("no server to-do titled %q", title)
		return nil
	}
	fixA := sdByTitle(c0, "LN to-do quadrant 1")
	idA, _ := fixA["id"].(string)
	fixRecur := sdByTitle(c0, "LN recurring to-do")
	idRecur, _ := fixRecur["id"].(string)
	if idA == "" || idRecur == "" {
		t.Fatalf("fixture ids missing: A=%q recur=%q", idA, idRecur)
	}

	// The engine + mirror the FIRST boot owns (the fixed mirror path — the
	// restart must reopen THE SAME FILE).
	mirrorPath := filepath.Join(t.TempDir(), "mirror.db")
	newEngine := func() (*Engine, *store.Store, *api.Client) {
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		mirror, err := store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		e := New(c, mirror)
		e.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		return e, mirror, c
	}
	e, mirror, _ := newEngine()
	t.Cleanup(func() { mirror.Close() })

	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := e.RefreshChrome(ctx); err != nil {
		t.Fatalf("chrome refresh: %v", err)
	}

	// reopened is the store handle the restart leaves open (scenario 2
	// assigns it; scenario 3 continues the same app on it). Its cleanup rides
	// the PARENT test — a subtest-scoped cleanup would close the store before
	// the next scenario runs.
	parentT := t
	var reopened *store.Store

	// The REAL write path (the S18 shape): one Lane B registry over the
	// mirror, driven through the registry's OWN Lookup.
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
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the To-do writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}

	// =========================================================================
	// SCENARIO 2 — the restart mid-way, on the To-do.
	// =========================================================================
	t.Run("scenario2_offline_restart_midway_nothing_lost", func(t *testing.T) {
		fault.release()

		// 1. CREATE (a client id minted by the handler).
		rec := localWrite(http.MethodPost, "/api/sadhana/tasks",
			mustJSON(t, map[string]any{"title": "S20 scenario 2 offline to-do", "quadrant": 2, "tags": []string{"w"}}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline create must answer 201 from Lane B: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("create decode: %v", err)
		}
		idT := created.ID

		// 2. EDIT the server-known fixture A (a real patch op).
		rec = localWrite(http.MethodPatch, "/api/sadhana/tasks/"+idA,
			mustJSON(t, map[string]any{"title": "LN to-do quadrant 1 (edited offline)"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline edit: %d %s", rec.Code, rec.Body.String())
		}

		// 3. REORDER the quadrant (the whole-list restatement, the new task
		//    first).
		rec = localWrite(http.MethodPost, "/api/sadhana/tasks/reorder",
			mustJSON(t, map[string]any{"quadrant": 2, "ids": []string{idT}}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline reorder: %d %s", rec.Code, rec.Body.String())
		}

		// 4. COMPLETE the recurring fixture (the loop arm: a history row +
		//    the clock restamp — no archive move).
		rec = localWrite(http.MethodPost, "/api/sadhana/tasks/"+idRecur+"/complete", `{}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline complete: %d %s", rec.Code, rec.Body.String())
		}

		// 5. DELETE the server-known fixture A (soft — the 7-day trash).
		rec = localWrite(http.MethodDelete, "/api/sadhana/tasks/"+idA, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline delete: %d %s", rec.Code, rec.Body.String())
		}

		// The queue holds the five ops, all pending, nothing lost.
		rows, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list outbox: %v", err)
		}
		if len(rows) != 5 {
			t.Fatalf("the queue must hold the 5 offline ops, has %d: %+v", len(rows), rows)
		}

		// --- THE RESTART MID-WAY: the fault hangs the CREATE (the head) —
		// the drain parks mid-send; the app DIES (a real store.Close).
		fault.scriptHang("POST", "/api/sadhana/tasks")
		drained := make(chan struct{})
		go func() {
			_, _ = e.Drain(ctx)
			close(drained)
		}()
		deadline := time.Now().Add(10 * time.Second)
		for {
			inflight, _ := mirror.ListOutbox(ctx, store.OutboxStateInflight)
			if len(inflight) == 1 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("the drain never parked the head op mid-send (inflight rows: %d)", len(inflight))
			}
			time.Sleep(25 * time.Millisecond)
		}
		if err := mirror.Close(); err != nil {
			t.Fatalf("the app's store close: %v", err)
		}

		// --- THE REOPEN: the boot's own sweep.
		reopened, err = store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("the app's reopen: %v", err)
		}
		parentT.Cleanup(func() { reopened.Close() })
		rows, err = reopened.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list the reopened outbox: %v", err)
		}
		if len(rows) != 5 {
			t.Fatalf("NOTHING LOST across the restart: the reopened queue must hold all 5 ops, has %d", len(rows))
		}
		for _, row := range rows {
			if row.State != store.OutboxStatePending {
				t.Fatalf("the reopened queue's rows must be pending (the boot swept the inflight head): %+v", row)
			}
		}
		if rows[0].Entity != "sadhana_task.create" || rows[0].EntityID != idT {
			t.Fatalf("the swept head must be the create: %+v", rows[0])
		}

		fault.release()
		select {
		case <-drained:
		case <-time.After(15 * time.Second):
			t.Fatal("the killed drain goroutine never unwound after the hang release")
		}

		// --- RECONNECT: the RESTARTED APP drains the whole queue.
		c2, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("restart api.New: %v", err)
		}
		if err := c2.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("restart login: %v", err)
		}
		e2 := New(c2, reopened)
		e2.SetRelogin(func(ctx context.Context) error {
			return c2.Login(ctx, st.User, st.Password)
		})
		res, err := e2.Drain(ctx)
		if err != nil {
			t.Fatalf("the reconnect drain: %v", err)
		}
		if res.Done != 5 || res.Held != 0 || res.Dropped != 0 || res.Dead != 0 {
			t.Fatalf("the whole queue must drain in FIFO order after the restart, got %+v", res)
		}
		if n, _ := reopened.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty, has %d", n)
		}

		// --- THE SERVER STATE READ BACK = THE FINAL TRUTH -----------------
		board := sdBoard(c2)
		// The created task exists exactly once, tagged, in quadrant 2.
		if row, ok := board[idT]; !ok {
			t.Fatalf("the created to-do must exist server-side")
		} else {
			if row["title"] != "S20 scenario 2 offline to-do" || row["quadrant"] != float64(2) {
				t.Fatalf("the created row: %+v", row)
			}
			if tags, _ := row["tags"].([]any); len(tags) != 1 {
				t.Fatalf("the created row's tags must land: %+v", tags)
			}
		}
		n := 0
		for _, row := range board {
			if row["title"] == "S20 scenario 2 offline to-do" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicate-safety across the restart: %d rows titled the offline to-do (want 1)", n)
		}
		// The edited-then-deleted fixture A: soft-deleted → OFF the board.
		if _, ok := board[idA]; ok {
			t.Fatal("the deleted to-do A must be off the live board (the soft delete landed)")
		}
		// The recurring fixture: done + the history row (the loop arm).
		if row, ok := board[idRecur]; !ok || row["done"] != true {
			t.Fatalf("the completed recurring to-do must be done server-side: %+v", row)
		}
		// The badge model reaches zero.
		status, err := e2.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if len(status.PendingOps) != 0 || len(status.DeadOps) != 0 || len(status.Conflicts) != 0 {
			t.Fatalf("the sheet's queue must be clean: %+v", status)
		}
		snap, err := e2.OutboxCards(ctx)
		if err != nil {
			t.Fatalf("OutboxCards: %v", err)
		}
		if snap.Waiting != 0 || snap.Failed != 0 || len(snap.Cards) != 0 {
			t.Fatalf("the per-card badges must reach zero: %+v", snap)
		}
	})

	// =========================================================================
	// SCENARIO 3 — the reconnect drains in order; the server equals the
	// local truth; the counts and badges reach zero.
	// =========================================================================
	t.Run("scenario3_reconnect_drain_server_equals_local", func(t *testing.T) {
		fault.release()

		// The same app's next offline stretch (the reopened store — one
		// handle, the engine's own serializer riding it): a create + a
		// journal note + a move.
		reg2 := localapi.New(reopened)
		lw := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h, ok := reg2.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(rec, req)
			return rec
		}
		rec := lw(http.MethodPost, "/api/sadhana/tasks",
			mustJSON(t, map[string]any{"title": "S20 scenario 3 offline to-do", "quadrant": 1}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the scenario-3 create: %d %s", rec.Code, rec.Body.String())
		}
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		rec = lw(http.MethodPost, "/api/sadhana/tasks/"+created.ID+"/notes", mustJSON(t, map[string]any{"text": "queued while offline"}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the scenario-3 note: %d %s", rec.Code, rec.Body.String())
		}
		rec = lw(http.MethodPost, "/api/sadhana/tasks/"+created.ID+"/move", `{"quadrant":4}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the scenario-3 move: %d %s", rec.Code, rec.Body.String())
		}

		// The parent-before-child contract: the create precedes its note.
		rows, err := reopened.ListOutbox(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 3 {
			t.Fatalf("the scenario-3 queue: %+v", rows)
		}
		if rows[0].Entity != "sadhana_task.create" || rows[1].Entity != "sadhana_update.create" {
			t.Fatalf("FIFO must place the task before its journal note: %+v", rows)
		}

		// RECONNECT: the drain in order.
		c3, err := api.New(proxy.URL)
		if err != nil {
			t.Fatal(err)
		}
		if err := c3.Login(ctx, st.User, st.Password); err != nil {
			t.Fatal(err)
		}
		e3 := New(c3, reopened)
		e3.SetRelogin(func(ctx context.Context) error {
			return c3.Login(ctx, st.User, st.Password)
		})
		res, err := e3.Drain(ctx)
		if err != nil {
			t.Fatalf("the reconnect drain: %v", err)
		}
		if res.Done != 3 || res.Held != 0 || res.Dropped != 0 || res.Dead != 0 {
			t.Fatalf("the scenario-3 drain: %+v", res)
		}

		// THE SERVER EQUALS THE LOCAL TRUTH: the created to-do carries the
		// journal note + the moved quadrant, read back live.
		board := sdBoard(c3)
		row, ok := board[created.ID]
		if !ok {
			t.Fatal("the scenario-3 to-do must exist server-side")
		}
		if row["quadrant"] != float64(4) {
			t.Fatalf("the move must land: %+v", row["quadrant"])
		}
		updates, _ := row["updates"].([]any)
		if len(updates) != 1 {
			t.Fatalf("the journal note must land (the parent-before-child FIFO): %+v", row["updates"])
		}
		if u, _ := updates[0].(map[string]any); u["text"] != "queued while offline" {
			t.Fatalf("the note's text: %+v", updates[0])
		}

		// The counts and badges reach zero.
		if n, _ := reopened.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty: %d", n)
		}
		status, err := e3.SheetStatus(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(status.PendingOps) != 0 || len(status.DeadOps) != 0 {
			t.Fatalf("the sheet must be clean: %+v", status)
		}
		snap, err := e3.OutboxCards(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if snap.Waiting != 0 || snap.Failed != 0 || len(snap.Cards) != 0 {
			t.Fatalf("the badges must reach zero: %+v", snap)
		}

		// The server equals the local truth: pull the server's copy back and
		// compare the semantic row (title/quadrant).
		if _, errs := e3.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the post-drain pull: %v", errs)
		}
		var localTitle string
		var localQuad int64
		if err := reopened.DB().QueryRowContext(ctx,
			`SELECT title, quadrant FROM sadhana_tasks WHERE id = ?`, created.ID).Scan(&localTitle, &localQuad); err != nil {
			t.Fatalf("the local row read: %v", err)
		}
		if localTitle != "S20 scenario 3 offline to-do" || localQuad != 4 {
			t.Fatalf("the local truth: %q/%d", localTitle, localQuad)
		}
		if row["title"] != localTitle || row["quadrant"] != float64(localQuad) {
			t.Fatalf("the server truth must equal the local truth: %+v vs %q/%d", row, localTitle, localQuad)
		}
	})
}
