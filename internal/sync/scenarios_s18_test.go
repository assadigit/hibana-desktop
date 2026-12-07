package sync

// scenarios_s18_test.go — THE §14.3 SCENARIO-2 BATTERY (S18, the R2 gate's
// own build): the restart mid-way. The S13/S14 harness (the shared
// localnode gate, the same fault proxy) grows the arm the §14.3 list was
// still missing:
//
//      scenario 2  offline (server unreachable): create, edit, reorder,
//                  complete and delete on the Kanban; RESTART THE APP MID-WAY
//                  (a REAL store close while the drain sits mid-send on the
//                  queue's head — the row 'inflight', exactly the state a
//                  killed process leaves behind); REOPEN through store.Open
//                  (the boot's own RequeueInflight sweep is the mechanism);
//                  NOTHING LOST — the queue holds every op; reconnect → the
//                  whole queue drains in FIFO order; the SERVER state read back
//                  through the real API equals the ops' final truth; the queue,
//                  the sheet and the badges reach zero.
//
// THE OFFLINE WRITES RIDE THE REAL LANE B (the S16 battery's own shape):
// every mutation goes through the localapi Registry's OWN handlers over the
// mirror (the write core + the mirror apply + the EnqueueCoalesced in ONE
// transaction — the production offline-write path), not a hand-rolled
// enqueue. The restart is therefore exercised exactly as production lives
// it: the mirror + the outbox are one SQLite file, the app dies mid-send,
// the reopened store sweeps the inflight row and the queue replays.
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
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/store"
)

func TestS18SyncScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S18 sync scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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

	// The engine + mirror the FIRST boot owns. The mirror path is FIXED — the
	// restart must reopen THE SAME FILE (the app's data dir survives the
	// process; only the process dies).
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
	e, mirror, client := newEngine()
	t.Cleanup(func() { mirror.Close() })

	// The warm mirror (the Lane B writes' own gate): a landed pull + the
	// chrome refresh stamp the account identity.
	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := e.RefreshChrome(ctx); err != nil {
		t.Fatalf("chrome refresh: %v", err)
	}

	// The REAL write path: one Lane B registry over the mirror, driven
	// exactly the way the S16 differential battery drives it (the router's
	// Lookup → the handler → the write core + the enqueue in one tx).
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
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the Kanban writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}

	// The fixture board's server-known rows (read back through the real API —
	// the §14.3 assertion rule: never the local mirror).
	boardRows := func() (tasks []map[string]any) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, "GET", api.BoardPath(st.Ids.KanbanProjectID), nil)
		if err != nil {
			t.Fatalf("board read: %v", err)
		}
		var board struct {
			Tasks []map[string]any `json:"tasks"`
		}
		if err := json.Unmarshal(resp.Body, &board); err != nil {
			t.Fatalf("board decode: %v", err)
		}
		return board.Tasks
	}
	fixtureByTitle := func(title string) map[string]any {
		t.Helper()
		for _, row := range boardRows() {
			if row["title"] == title {
				return row
			}
		}
		t.Fatalf("fixture task %q not found server-side", title)
		return nil
	}

	// =========================================================================
	// SCENARIO 2 — the restart mid-way: offline writes on the Kanban (the
	// REAL Lane B), a REAL store close while the drain sits mid-send on the
	// queue head (the row 'inflight'), the reopened store's RequeueInflight
	// sweep, the reconnect drain, the server state read back = the local
	// truth — nothing lost.
	// =========================================================================
	t.Run("scenario2_offline_restart_midway_nothing_lost", func(t *testing.T) {
		fault.release()

		// The board's server-known rows the story touches.
		taskA := fixtureByTitle("LN task A (planned lane)")
		idA, _ := taskA["id"].(string)
		taskB := fixtureByTitle("LN task B (in progress)")
		idB, _ := taskB["id"].(string)
		if idA == "" || idB == "" {
			t.Fatalf("fixture ids missing: A=%q B=%q", idA, idB)
		}

		// --- THE OFFLINE WRITES (the §14.3 vocabulary: create, edit,
		// reorder, complete, delete) through the REAL Lane B --------------
		// 1. CREATE (a client id minted by the handler — the idempotent
		//    replay belt).
		rec := localWrite("POST", "/api/projects/"+st.Ids.KanbanProjectID+"/devtasks",
			mustJSON(t, map[string]any{"title": "S18 scenario 2 offline task", "status": "planned", "priority": "medium"}))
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
		if idT == "" {
			t.Fatal("the create must return the minted client id")
		}

		// 2. EDIT the server-known fixture A (a REAL patch op — its target
		//    already lives server-side, so the patch never coalesces away).
		rec = localWrite("PATCH", "/api/devtasks/"+idA,
			mustJSON(t, map[string]any{"title": "LN task A (edited offline)"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline edit must answer 200 from Lane B: %d %s", rec.Code, rec.Body.String())
		}

		// 3. REORDER the whole live list (B → T → A — a real whole-list
		//    restatement op).
		rec = localWrite("POST", "/api/projects/"+st.Ids.KanbanProjectID+"/devtasks/reorder",
			mustJSON(t, map[string]any{"ids": []string{idB, idT, idA}}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline reorder must answer 200 from Lane B: %d %s", rec.Code, rec.Body.String())
		}

		// 4. COMPLETE the server-known fixture B (the done_at enter rule).
		rec = localWrite("PATCH", "/api/devtasks/"+idB,
			mustJSON(t, map[string]any{"status": "done"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline complete must answer 200 from Lane B: %d %s", rec.Code, rec.Body.String())
		}

		// 5. DELETE the server-known fixture A (a real delete op — A is
		//    server-known, so the family never cancels out).
		rec = localWrite("DELETE", "/api/devtasks/"+idA, "")
		if rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
			t.Fatalf("the offline delete must answer from Lane B: %d %s", rec.Code, rec.Body.String())
		}

		// The queue holds the five ops, all pending, nothing lost.
		rows, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list outbox: %v", err)
		}
		if len(rows) != 5 {
			t.Fatalf("the queue must hold the 5 offline ops (create, edit, reorder, complete, delete), has %d: %+v", len(rows), rows)
		}

		// --- THE RESTART MID-WAY: the drain parks MID-SEND on the head ----
		// The fault hangs the CREATE (the queue's head) — the drain's request
		// sits mid-flight, the row 'inflight'; the app DIES right there (a
		// real store.Close on the live file), and the REOPENED store's boot
		// sweep (RequeueInflight, store.Open's own step) must replay it.
		createPath := "/api/projects/" + st.Ids.KanbanProjectID + "/devtasks"
		fault.scriptHang("POST", createPath)

		drained := make(chan struct{})
		go func() {
			_, _ = e.Drain(ctx)
			close(drained)
		}()

		// Watch the queue until the head row is visibly MID-SEND.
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

		// THE APP DIES (the real close on the live file — the process's
		// death; the drain goroutine's later store writes all fail on the
		// closed handle, exactly a killed writer).
		if err := mirror.Close(); err != nil {
			t.Fatalf("the app's store close: %v", err)
		}

		// --- THE REOPEN: store.Open IS the boot's own sweep --------------
		reopened, err := store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("the app's reopen: %v", err)
		}
		t.Cleanup(func() { reopened.Close() })

		// The queue survived the restart WHOLE: the five ops, all pending
		// (the inflight head swept back), nothing lost.
		rows, err = reopened.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list the reopened outbox: %v", err)
		}
		if len(rows) != 5 {
			t.Fatalf("NOTHING LOST across the restart: the reopened queue must hold all 5 ops, has %d: %+v", len(rows), rows)
		}
		for _, row := range rows {
			if row.State != store.OutboxStatePending {
				t.Fatalf("the reopened queue's row must be pending (the boot swept the inflight head): %+v", row)
			}
		}
		if rows[0].EntityID != idT {
			t.Fatalf("the swept head must be the create (the queue's FIFO head), got %+v", rows[0])
		}

		// Release the hang: the parked request dies (never forwarded), the
		// old drain goroutine unwinds against the closed store.
		fault.release()
		select {
		case <-drained:
		case <-time.After(15 * time.Second):
			t.Fatal("the killed drain goroutine never unwound after the hang release")
		}

		// --- RECONNECT: the RESTARTED APP drains the whole queue ---------
		// A fresh client (the restarted app logs in again) + a fresh engine
		// over the REOPENED store — the production boot shape.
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
		if n := fault.forwardedCount("POST", createPath); n != 1 {
			t.Fatalf("the create must reach the server exactly ONCE (the parked send never forwarded), forwarded=%d", n)
		}

		// --- THE SERVER STATE READ BACK = THE LOCAL TRUTH -----------------
		tasks := boardRows()
		byID := map[string]map[string]any{}
		for _, row := range tasks {
			byID[row["id"].(string)] = row
		}
		// The created task exists exactly once, in the planned lane.
		if _, ok := byID[idT]; !ok {
			t.Fatalf("the created task must exist server-side: %v", tasks)
		}
		n := 0
		for _, row := range tasks {
			if row["title"] == "S18 scenario 2 offline task" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicate-safety across the restart: %d rows titled the offline task (want exactly 1)", n)
		}
		// The deleted task A is gone.
		if _, ok := byID[idA]; ok {
			t.Fatalf("the deleted task A must be gone server-side: %v", tasks)
		}
		// The completed task B carries done_at.
		if row, ok := byID[idB]; !ok || row["done_at"] == nil || row["done_at"] == "" {
			t.Fatalf("the completed task B must carry done_at server-side: %+v", row)
		}
		// The reorder's whole-list order: B → T (A deleted) by sort.
		if len(tasks) < 2 || tasks[0]["id"] != idB || tasks[1]["id"] != idT {
			t.Fatalf("the board's order must reflect the offline reorder (B then the created task), got %s", tasksOrder(tasks))
		}

		// --- THE COUNTS AND BADGES REACH ZERO ------------------------------
		status, err := e2.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if len(status.PendingOps) != 0 || len(status.DeadOps) != 0 || len(status.Conflicts) != 0 {
			t.Fatalf("the sheet's queue must be clean (the badges reach zero): %+v", status)
		}
		snap, err := e2.OutboxCards(ctx)
		if err != nil {
			t.Fatalf("OutboxCards: %v", err)
		}
		if snap.Waiting != 0 || snap.Failed != 0 || len(snap.Cards) != 0 {
			t.Fatalf("the per-card badges must reach zero: %+v", snap)
		}
	})
}

// tasksOrder renders the board rows' ids in order (a failure message's own
// fact — never an assertion input).
func tasksOrder(tasks []map[string]any) string {
	ids := make([]string, 0, len(tasks))
	for _, row := range tasks {
		if id, ok := row["id"].(string); ok {
			ids = append(ids, id)
		}
	}
	return strings.Join(ids, " → ")
}
