package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// scenarios_m13_test.go — THE M13 SCENARIO BATTERY (the Tier-3 clients round,
// part 2 — the desktop half of the contract; the S12 shape). The same opt-in
// gate as the S13/S14 batteries (HIBANA_S13_SCENARIOS + HIBANA_S13_SRC — the
// desktop.yml sync-scenarios lane sets both), the same boot: the REAL
// hibana-source at SYNC_REF through the localnode, the same §14.3 assertion
// rule — server state read back through the real API, never the local mirror
// alone.
//
// The slice (the brief's exit checks, proven live):
//
//	six-scope pull    PullAll over the SIX scopes (clients appended LAST) lands
//	                  the whole client family from a first-pull cold mirror;
//	                  every scope watermarked; the mirror's rows EQUAL the
//	                  served pages column for column (the localnode
//	                  differential); the absent-scope answer names all six
//	                  scopes in the server's canonical order (the LIVE drift
//	                  gate pinning the desktop's SyncScopes to the server's
//	                  SYNC_SCOPES).
//	stamps            PATCH done / PATCH status move updated_at past the
//	                  watermark; the next pull serves the moved rows and the
//	                  mirror's stamps equal the served ones (the delta's key —
//	                  0007's whole point).
//	tombstones        the two hard-DELETEs' task/payment tombstones ride a
//	                  FIVE-SCOPE page verbatim (NOT scope-filtered — SYNC.md
//	                  §4's law; even a pre-M13 desktop's pull already received
//	                  them) and, post-flip, the six-scope PullAll APPLIES them.
//	trash             a soft-deleted (trashed) client project's family STAYS
//	                  mirrored (the recorded design: the rows ride until the
//	                  project's own tombstone removes them — the project row
//	                  carries the trash state).
//	omission          the clients scope is delta-only: a second pull with
//	                  nothing moved applies/304s ZERO client rows and NEVER
//	                  wipes the mirrored set (an absent collection = no
//	                  change, never "empty set").
func TestM13ClientsMirrorScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M13 sync scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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

	// secondClient: the "another client" — a REAL api.Client logged in as the
	// same fixture user, talking DIRECTLY to the server (its writes are the
	// server-side truth the scenarios race against; the S14 shape).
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

	// mustCall asserts a real-API call answered 2xx (the §14.3 rule: every
	// write goes through the real API).
	mustCall := func(c *api.Client, method, path string, body []byte) *api.Response {
		t.Helper()
		resp, err := c.Request(ctx, method, path, body)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("%s %s: status %d body %s", method, path, resp.Status, string(resp.Body))
		}
		return resp
	}

	// createClientWorld seeds a fresh client family server-side through the
	// real API (client-supplied ids — the idempotent-create contract) and
	// returns the ids.
	createClientWorld := func(c *api.Client, n int) (project, taskA, taskB, payment string) {
		t.Helper()
		tag := fmt.Sprintf("w%d", n)
		project = fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-cccccccc%04d", n*1000+101)
		taskA = fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-cccccccc%04d", n*1000+102)
		taskB = fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-cccccccc%04d", n*1000+103)
		payment = fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-cccccccc%04d", n*1000+104)
		mustCall(c, http.MethodPost, "/api/projects", []byte(mustJSON(t, map[string]any{
			"id": project, "title": "M13 " + tag + " client project", "type": "client", "status": "developing",
		})))
		mustCall(c, http.MethodPost, "/api/projects/"+project+"/tasks", []byte(mustJSON(t, map[string]any{
			"id": taskA, "title": "M13 " + tag + " client task A", "due_date": nil,
		})))
		mustCall(c, http.MethodPost, "/api/projects/"+project+"/tasks", []byte(mustJSON(t, map[string]any{
			"id": taskB, "title": "M13 " + tag + " client task B",
		})))
		mustCall(c, http.MethodPost, "/api/projects/"+project+"/payments", []byte(mustJSON(t, map[string]any{
			"id": payment, "label": "M13 " + tag + " deposit", "amount": 250, "currency": "USD", "status": "pending",
		})))
		return project, taskA, taskB, payment
	}

	// mirrorClientRow reads one mirrored client row's SERVED columns (the
	// allow-list's exact set — the differential's mirror side).
	mirrorClientTask := func(mirror *store.Store, id string) (map[string]string, bool) {
		t.Helper()
		var row struct {
			ID          string
			ProjectID   string
			Title       string
			Done        int
			DueDate     *string
			CreatedAt   string
			CompletedAt *string
			UpdatedAt   *string
		}
		err := mirror.RawQueryRow(ctx,
			`SELECT id, project_id, title, done, due_date, created_at, completed_at, updated_at FROM tasks WHERE id = ?`,
			[]any{id}, &row.ID, &row.ProjectID, &row.Title, &row.Done, &row.DueDate, &row.CreatedAt, &row.CompletedAt, &row.UpdatedAt)
		if err != nil {
			return nil, false
		}
		out := map[string]string{"id": row.ID, "project_id": row.ProjectID, "title": row.Title,
			"done": fmt.Sprint(row.Done), "created_at": row.CreatedAt}
		if row.DueDate != nil {
			out["due_date"] = *row.DueDate
		}
		if row.CompletedAt != nil {
			out["completed_at"] = *row.CompletedAt
		}
		if row.UpdatedAt != nil {
			out["updated_at"] = *row.UpdatedAt
		}
		return out, true
	}
	mirrorClientPayment := func(mirror *store.Store, id string) (map[string]string, bool) {
		t.Helper()
		var row struct {
			ID        string
			ProjectID string
			Label     string
			Amount    float64
			Currency  string
			Status    string
			PaidAt    *string
			CreatedAt string
			UpdatedAt *string
		}
		err := mirror.RawQueryRow(ctx,
			`SELECT id, project_id, label, amount, currency, status, paid_at, created_at, updated_at FROM payments WHERE id = ?`,
			[]any{id}, &row.ID, &row.ProjectID, &row.Label, &row.Amount, &row.Currency, &row.Status, &row.PaidAt, &row.CreatedAt, &row.UpdatedAt)
		if err != nil {
			return nil, false
		}
		out := map[string]string{"id": row.ID, "project_id": row.ProjectID, "label": row.Label,
			"amount": fmt.Sprint(row.Amount), "currency": row.Currency, "status": row.Status, "created_at": row.CreatedAt}
		if row.PaidAt != nil {
			out["paid_at"] = *row.PaidAt
		}
		if row.UpdatedAt != nil {
			out["updated_at"] = *row.UpdatedAt
		}
		return out, true
	}

	// servedClientRows fetches the RAW clients-scope pages from the real
	// server (RequestFresh — a verification read never rides the ETag store)
	// and returns the served rows per collection (the differential's server
	// side).
	servedClientRows := func(e *Engine, since string) (tasks, payments []map[string]any) {
		t.Helper()
		path := "/api/sync/changes?scope=clients"
		if since != "" {
			path += "&since=" + since
		}
		for {
			resp, err := e.client.RequestFresh(ctx, http.MethodGet, path, nil)
			if err != nil {
				t.Fatalf("raw clients page: %v", err)
			}
			var page struct {
				Upserts    map[string][]map[string]any `json:"upserts"`
				NextCursor *string                     `json:"next_cursor"`
			}
			if err := json.Unmarshal(resp.Body, &page); err != nil {
				t.Fatalf("raw clients page decode: %v", err)
			}
			tasks = append(tasks, page.Upserts["tasks"]...)
			payments = append(payments, page.Upserts["payments"]...)
			if page.NextCursor == nil || *page.NextCursor == "" {
				return tasks, payments
			}
			path = "/api/sync/changes?scope=clients&cursor=" + *page.NextCursor
		}
	}

	// =========================================================================
	// SCENARIO M13-1 — the six-scope full pull + the localnode differential +
	// the live scope-vocabulary drift gate.
	// =========================================================================
	t.Run("scenario_m13_1_six_scope_pull_and_differential", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, taskA, taskB, payment := createClientWorld(w, 1)

		// THE LIVE DRIFT GATE: the absent-scope pull answers with the WHOLE
		// six-scope vocabulary's collection set (the six-family answer — the
		// M12 live verify's own shape; the scope NAMES ride the cursor, never
		// the body). A server that did not ship the sixth scope fails HERE —
		// and the explicit six-scope PullAll below would 400 louder.
		resp, err := w.Request(ctx, http.MethodGet, "/api/sync/changes", nil)
		if err != nil {
			t.Fatalf("absent-scope probe: %v", err)
		}
		var head struct {
			Upserts map[string][]map[string]any `json:"upserts"`
		}
		if err := json.Unmarshal(resp.Body, &head); err != nil {
			t.Fatalf("absent-scope decode: %v", err)
		}
		for _, family := range []string{"projects", "dev_tasks", "tasks", "payments"} {
			if _, ok := head.Upserts[family]; !ok {
				t.Fatalf("the absent-scope answer is missing the %s family (the vocabulary drifted): %v", family, head.Upserts)
			}
		}

		// THE SEVEN-SCOPE PULL (the M16 amendment, the decision-148 class:
		// the M13-era assert walked six scopes with clients LAST — the M16
		// mirror round appended `reports`, and the assert flips WITH its
		// reason line, never weakened): a cold mirror, PullAll, every scope
		// applies.
		e, mirror := newEngine()
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull errors: %v", errs)
		}
		if len(pulls) != 11 {
			t.Fatalf("PullAll walked %d scopes, want 11 (clients then reports then canvas then detail then scratch + linkdump appended LAST — the M13/M16/M17/M22/twin-port ladder)", len(pulls))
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
		// M17 amendment (the recorded ladder-growth class, amended again by the
		// twin port): the appended-scope ladder's tail — linkdump LAST, then
		// scratch, then detail, then canvas, then reports, then clients — the
		// append order is the law.
		if pulls[len(pulls)-1].Scope != "linkdump" {
			t.Fatalf("linkdump must walk LAST (the twin port's rung of decision 149b's ladder), got %+v", pulls)
		}
		if pulls[len(pulls)-2].Scope != "scratch" {
			t.Fatalf("scratch must walk second-from-last (the twin port's rung), got %+v", pulls)
		}
		if pulls[len(pulls)-3].Scope != "detail" {
			t.Fatalf("detail must walk third-from-last (the M22 rung of decision 149b's ladder), got %+v", pulls)
		}
		if pulls[len(pulls)-4].Scope != "canvas" {
			t.Fatalf("canvas must walk fourth-from-last (the server's canonical order — decision 149b's M17 rung), got %+v", pulls)
		}
		if pulls[len(pulls)-5].Scope != "reports" {
			t.Fatalf("reports must walk fifth-from-last (the server's canonical order — decision 149b's M16 rung), got %+v", pulls)
		}
		if pulls[len(pulls)-6].Scope != "clients" {
			t.Fatalf("clients must walk sixth-from-last (the server's canonical order), got %+v", pulls)
		}

		// The mirror holds the family, with the served columns verbatim.
		got, ok := mirrorClientTask(mirror, taskA)
		if !ok || got["title"] != "M13 w1 client task A" {
			t.Fatalf("the mirrored client task A = %+v (ok %v)", got, ok)
		}
		if _, ok := mirrorClientTask(mirror, taskB); !ok {
			t.Fatal("the mirrored client task B is missing")
		}
		gotPay, ok := mirrorClientPayment(mirror, payment)
		if !ok || gotPay["label"] != "M13 w1 deposit" || gotPay["status"] != "pending" {
			t.Fatalf("the mirrored payment = %+v (ok %v)", gotPay, ok)
		}

		// THE LOCALNODE DIFFERENTIAL: the served pages' rows == the mirror's
		// rows, column for column (the exit check's own shape).
		servedTasks, servedPayments := servedClientRows(e, "")
		if len(servedTasks) != 2 || len(servedPayments) != 1 {
			t.Fatalf("the served clients world = %d tasks, %d payments (want 2 and 1 — this scenario's own rows)", len(servedTasks), len(servedPayments))
		}
		for _, served := range append(servedTasks, servedPayments...) {
			id, _ := served["id"].(string)
			if id == "" {
				t.Fatalf("a served client row carries no id: %v", served)
			}
			var mirrorRow map[string]string
			var okRow bool
			if served["label"] != nil {
				mirrorRow, okRow = mirrorClientPayment(mirror, id)
			} else {
				mirrorRow, okRow = mirrorClientTask(mirror, id)
			}
			if !okRow {
				t.Fatalf("the served client row %s never landed in the mirror", id)
			}
			// Column-for-column: every served value equals the mirrored one
			// (numbers via their int64 spelling; NULL = the column stays absent).
			for col, want := range served {
				switch w := want.(type) {
				case string:
					if mirrorRow[col] != w {
						t.Fatalf("row %s column %s: mirror %q != served %q", id, col, mirrorRow[col], w)
					}
				case float64:
					if fmt.Sprint(int64(w)) != mirrorRow[col] && fmt.Sprint(w) != mirrorRow[col] {
						t.Fatalf("row %s column %s: mirror %q != served %v", id, col, mirrorRow[col], w)
					}
				case nil:
					if _, okv := mirrorRow[col]; okv {
						t.Fatalf("row %s column %s: mirror %q, served NULL", id, col, mirrorRow[col])
					}
				}
			}
			if served["project_id"] != project {
				t.Fatalf("row %s rides the wrong project %v", id, served["project_id"])
			}
		}

		// The scoping law (watch-out (f)): every mirrored client row's
		// project_id is one of THIS user's mirrored projects.
		var orphanTasks, orphanPayments int
		if err := mirror.RawQueryRow(ctx,
			`SELECT COUNT(*) FROM tasks WHERE project_id NOT IN (SELECT id FROM projects)`, []any{}, &orphanTasks); err != nil {
			t.Fatalf("orphan tasks count: %v", err)
		}
		if err := mirror.RawQueryRow(ctx,
			`SELECT COUNT(*) FROM payments WHERE project_id NOT IN (SELECT id FROM projects)`, []any{}, &orphanPayments); err != nil {
			t.Fatalf("orphan payments count: %v", err)
		}
		if orphanTasks != 0 || orphanPayments != 0 {
			t.Fatalf("the served set crossed the user boundary: %d orphan tasks, %d orphan payments", orphanTasks, orphanPayments)
		}
	})

	// =========================================================================
	// SCENARIO M13-2 — the stamps: PATCH moves updated_at past the watermark;
	// the next pull serves the moved rows; the mirror equals the served stamps.
	// =========================================================================
	t.Run("scenario_m13_2_stamps_move_past_the_watermark", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, taskA, _, payment := createClientWorld(w, 2)

		// Clear the client-side 5-second overlap window (§8.2.4) BEFORE the
		// first pull, so the world's rows sit OUTSIDE it: the second pull then
		// serves exactly the two moved rows (the deterministic verdict this
		// scenario pins — the overlap's idempotent re-fetch is real, but not
		// the thing being measured here).
		time.Sleep(5500 * time.Millisecond)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		pre, ok := mirrorClientTask(mirror, taskA)
		if !ok {
			t.Fatal("task A never mirrored")
		}
		prePay, _ := mirrorClientPayment(mirror, payment)
		clientsState, _, _ := mirror.GetSyncState(ctx, "clients")
		if clientsState.Cursor == nil {
			t.Fatal("the clients watermark is missing after the first pull")
		}

		// THE STAMPS MOVE server-side (the S05 seams — the visible mutations):
		// PATCH done on the task, PATCH status on the payment.
		mustCall(w, http.MethodPatch, "/api/tasks/"+taskA, []byte(mustJSON(t, map[string]any{"done": 1})))
		mustCall(w, http.MethodPatch, "/api/payments/"+payment, []byte(mustJSON(t, map[string]any{"status": "paid"})))

		// The next pull serves the moved rows; the mirror's stamps equal the
		// served ones and sit past the pre-patch stamp.
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		var clientsPull *ScopePull
		for i := range pulls {
			if pulls[i].Scope == "clients" {
				clientsPull = &pulls[i]
			}
		}
		if clientsPull == nil || !clientsPull.Applied {
			t.Fatalf("the clients pull did not apply: %+v", clientsPull)
		}
		if clientsPull.Upserted != 2 {
			t.Fatalf("the clients pull must serve exactly the 2 moved rows, got %d upserts: %+v", clientsPull.Upserted, clientsPull)
		}
		got, _ := mirrorClientTask(mirror, taskA)
		if got["done"] != "1" || got["completed_at"] == "" {
			t.Fatalf("the done PATCH must land done=1 + completed_at: %+v", got)
		}
		if got["updated_at"] <= pre["updated_at"] {
			t.Fatalf("the task's stamp must move past the pre-patch watermark: %q <= %q", got["updated_at"], pre["updated_at"])
		}
		gotPay, _ := mirrorClientPayment(mirror, payment)
		if gotPay["status"] != "paid" || gotPay["paid_at"] == "" {
			t.Fatalf("the payment PATCH must land status=paid + paid_at: %+v", gotPay)
		}
		if gotPay["updated_at"] <= prePay["updated_at"] {
			t.Fatalf("the payment's stamp must move past the pre-patch watermark: %q <= %q", gotPay["updated_at"], prePay["updated_at"])
		}

		// The differential half: the served rows' stamps equal the mirror's.
		servedTasks, servedPayments := servedClientRows(e, "")
		for _, served := range servedTasks {
			if id, _ := served["id"].(string); id == taskA {
				if served["updated_at"] != got["updated_at"] {
					t.Fatalf("the served task stamp %v != the mirrored %q", served["updated_at"], got["updated_at"])
				}
			}
		}
		for _, served := range servedPayments {
			if id, _ := served["id"].(string); id == payment {
				if served["updated_at"] != gotPay["updated_at"] {
					t.Fatalf("the served payment stamp %v != the mirrored %q", served["updated_at"], gotPay["updated_at"])
				}
			}
		}
		_ = project
	})

	// =========================================================================
	// SCENARIO M13-3 — the tombstones: the two hard-DELETEs ride a FIVE-SCOPE
	// page (not scope-filtered) and the flip APPLIES them.
	// =========================================================================
	t.Run("scenario_m13_3_tombstones_apply_through_a_five_scope_page", func(t *testing.T) {
		fault.release()
		w := secondClient()
		_, taskA, _, payment := createClientWorld(w, 3)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		clientsState, _, _ := mirror.GetSyncState(ctx, "clients")
		if clientsState.Cursor == nil {
			t.Fatal("the clients watermark is missing")
		}

		// The two hard-DELETEs, through the real API.
		mustCall(w, http.MethodDelete, "/api/tasks/"+taskA, nil)
		mustCall(w, http.MethodDelete, "/api/payments/"+payment, nil)

		// THE RAW WIRE PROOF (the pre-M13 desktop's own pull): the five-scope
		// csv — projects,kanban,todo,notes,ideas, NO clients — receives the
		// task + payment tombstones anyway (SYNC.md §4's law).
		since, err := minusOverlap(*clientsState.Cursor)
		if err != nil {
			t.Fatalf("minusOverlap: %v", err)
		}
		resp, err := e.client.RequestFresh(ctx, http.MethodGet,
			"/api/sync/changes?scope=projects,kanban,todo,notes,ideas&since="+since, nil)
		if err != nil {
			t.Fatalf("the five-scope page: %v", err)
		}
		var page struct {
			Tombstones []store.DeltaTombstone `json:"tombstones"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			t.Fatalf("the five-scope page decode: %v", err)
		}
		var sawTask, sawPayment bool
		for _, tomb := range page.Tombstones {
			if tomb.Entity == "task" && tomb.EntityID == taskA {
				sawTask = true
			}
			if tomb.Entity == "payment" && tomb.EntityID == payment {
				sawPayment = true
			}
		}
		if !sawTask || !sawPayment {
			t.Fatalf("the five-scope pull must carry BOTH client tombstones (not scope-filtered): %+v", page.Tombstones)
		}

		// THE FLIP: the six-scope PullAll APPLIES them — the mirrored rows go.
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		for _, p := range pulls {
			if p.Scope == "clients" && p.Tombstones < 2 {
				t.Fatalf("the clients pull must process the two tombstones: %+v", p)
			}
		}
		if _, ok := mirrorClientTask(mirror, taskA); ok {
			t.Fatal("the task tombstone must APPLY — the mirrored row is still there")
		}
		if _, ok := mirrorClientPayment(mirror, payment); ok {
			t.Fatal("the payment tombstone must APPLY — the mirrored row is still there")
		}

		// And the server agrees: the served world no longer carries the rows.
		servedTasks, servedPayments := servedClientRows(e, "")
		for _, served := range servedTasks {
			if id, _ := served["id"].(string); id == taskA {
				t.Fatal("the deleted task is still served")
			}
		}
		for _, served := range servedPayments {
			if id, _ := served["id"].(string); id == payment {
				t.Fatal("the deleted payment is still served")
			}
		}
	})

	// =========================================================================
	// SCENARIO M13-4 — a trashed client project's family STAYS mirrored (the
	// recorded design: the project row carries the trash state; the family
	// rides until the project's own tombstone removes it — the S04 cascade).
	// =========================================================================
	t.Run("scenario_m13_4_trashed_projects_family_stays_mirrored", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, taskA, _, payment := createClientWorld(w, 4)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}

		// The project goes to TRASH (the soft delete — a non-spark project's
		// own DELETE route).
		mustCall(w, http.MethodDelete, "/api/projects/"+project, nil)

		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		_ = pulls
		// The project row stays, carrying its trash state (the mirror's trash
		// view owns it — a soft-deleted row survives its own tombstone).
		var deletedAt *string
		if err := mirror.RawQueryRow(ctx, `SELECT deleted_at FROM projects WHERE id = ?`, []any{project}, &deletedAt); err != nil || deletedAt == nil {
			t.Fatalf("the trashed project must stay mirrored with deleted_at set: %v (deleted_at %v)", err, deletedAt)
		}
		// The family STAYS mirrored (the recorded design — delta-collections
		// serves project-owned rows with NO projects.deleted_at filter).
		if _, ok := mirrorClientTask(mirror, taskA); !ok {
			t.Fatal("a trashed project's client task must STAY mirrored (the family rides until the project's own tombstone)")
		}
		if _, ok := mirrorClientPayment(mirror, payment); !ok {
			t.Fatal("a trashed project's payment must STAY mirrored")
		}
	})

	// =========================================================================
	// SCENARIO M13-5 — the omission law: the clients scope is delta-only; a
	// nothing-moved pull applies ZERO client rows and never wipes the set.
	// =========================================================================
	t.Run("scenario_m13_5_omission_law_never_wipes", func(t *testing.T) {
		fault.release()
		w := secondClient()
		project, taskA, _, payment := createClientWorld(w, 5)

		// Clear the client-side 5-second overlap window before the first pull
		// (the scenario 2 arm's own note): the world — and every earlier
		// scenario's moves — must sit OUTSIDE the window so the second pull's
		// nothing-moved verdict is deterministic.
		time.Sleep(5500 * time.Millisecond)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}

		// Nothing moves server-side. The second round: every scope answers
		// 304 (the ETag cheap poll) or applies an empty delta — and the
		// mirrored set SURVIVES either way (an absent collection = no change,
		// never "empty set").
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		for _, p := range pulls {
			if p.Scope != "clients" {
				continue
			}
			if p.Upserted != 0 || p.Deleted != 0 || p.Tombstones != 0 {
				t.Fatalf("a nothing-moved clients pull must move nothing: %+v", p)
			}
			if !p.Applied && !p.NotModified {
				t.Fatalf("the clients pull must either apply or 304: %+v", p)
			}
		}
		if _, ok := mirrorClientTask(mirror, taskA); !ok {
			t.Fatal("the omission law was violated: the client task vanished on a nothing-moved pull")
		}
		if _, ok := mirrorClientPayment(mirror, payment); !ok {
			t.Fatal("the omission law was violated: the payment vanished on a nothing-moved pull")
		}
		_ = project
	})
}
