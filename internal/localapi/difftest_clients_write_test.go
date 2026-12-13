package localapi

// difftest_clients_write_test.go — THE M15 DIFFERENTIAL WRITE BATTERY (the
// Tier-3 clients round part 4, decision 151a): the five write routes +
// the reminders toggle, live vs local against the real localnode at
// SYNC_REF, then the outbox+drain convergence with the server state read
// back through the real API (§14.3's assertion rule):
//
//   (A) THE RESPONSE-PARITY MATRIX — the same request shape driven at the
//       live server and at the local family (the router → Lane B): status,
//       body and the HX-Redirect header compared. Both encodings (JSON and
//       the htmx form arm) and both response arms. The page's numeric-
//       literal toggles (done 0|1, enabled 0|1 in FORM encoding) honestly
//       400 on BOTH sides — the web's own zod-vs-form shape, captured live
//       before any code was written (the M15 find, recorded in RECON §47).
//   (B) THE OUTBOX INSPECTION — the PINNED 'task'/'payment' spellings
//       (decision 150c), the coalescing verbs (consecutive patches merge
//       later-field-wins; create→edit→delete of a never-synced item cancels
//       out), the payments' create op carrying NO created_at (the 0006
//       SQL-default clock — the server stamps it).
//   (C) THE DRAIN + THE CONVERGENCE — Drain ships the queued ops to the
//       real server; the server state is read back through the real API
//       (the local rows land with the SERVER's stamps: completed_at,
//       paid_at, the projects' side-stamps); PullAll then lands the
//       server's own moments over the mirror — the payments' created_at
//       proof (the local interim stamp differs, the served one wins).
//   (D) THE DELETE-VS-EDIT SEAM — a queued patch on a row the server
//       deleted: the pull's tombstone APPLY renders the conflict (the row
//       kept for Restore-as-new, the moot ops swept); the drain's 404 arm
//       drops the op for the already-gone row (never a wedge).
//   (E) THE COLD-MIRROR DECLINE — the writes fall through to the live
//       server exactly as the reads do (the S16 law).
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// m15Side is one response triple (the parity matrix's compare unit).
type m15Side struct {
	status   int
	redirect string
	ctype    string
	body     string
}

// m15Live sends one request to the real localnode (the fixture's cookie).
func m15Live(t *testing.T, client *api.Client, base, method, path, body, contentType string, htmx bool) m15Side {
	t.Helper()
	hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, base+path, rdr)
	if err != nil {
		t.Fatalf("live %s %s: %v", method, path, err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if htmx {
		req.Header.Set("HX-Request", "true")
		req.Header.Set("Accept", "text/html")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		// the T6 gate: headerless writers are 403'd (app.ts:189-192) — the
		// trusted origin rides every write, the api client's own law.
		req.Header.Set("Origin", base)
	}
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("live %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return m15Side{resp.StatusCode, resp.Header.Get("HX-Redirect"), resp.Header.Get("Content-Type"), string(b)}
}

// m15Local sends one request through the router (Lane B first, the page's
// own dispatch).
func m15Local(t *testing.T, rt http.Handler, method, path, body, contentType string, htmx bool) m15Side {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if htmx {
		req.Header.Set("HX-Request", "true")
		req.Header.Set("Accept", "text/html")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	return m15Side{rec.Code, rec.Header().Get("HX-Redirect"), rec.Header().Get("Content-Type"), rec.Body.String()}
}

// m15NormID replaces a create response's id with <id> when it is a uuid.
func m15NormID(body string) string {
	var cr struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(body), &cr) == nil && cr.ID != "" && uuidOK(cr.ID) {
		return strings.Replace(body, cr.ID, "<id>", 1)
	}
	return body
}

// m15Parity compares the two sides of one request shape.
func m15Parity(t *testing.T, name string, live, local m15Side) {
	t.Helper()
	if live.status != local.status {
		t.Errorf("%s: status live %d local %d (live %q / local %q)", name, live.status, local.status, live.body, local.body)
	}
	if live.redirect != local.redirect {
		t.Errorf("%s: HX-Redirect live %q local %q", name, live.redirect, local.redirect)
	}
	if live.ctype != local.ctype {
		t.Errorf("%s: Content-Type live %q local %q", name, live.ctype, local.ctype)
	}
	lb, locb := m15NormID(live.body), m15NormID(local.body)
	if lb != locb {
		t.Errorf("%s: body live %q local %q", name, lb, locb)
	}
}

// m15Rows reads the live /api/clients rows (the server state read back).
func m15Rows(t *testing.T, client *api.Client, ctx context.Context) map[string]json.RawMessage {
	t.Helper()
	resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/clients", nil)
	if err != nil {
		t.Fatalf("live rows: %v", err)
	}
	if resp.Status != 200 {
		t.Fatalf("live rows: %d %s", resp.Status, resp.Body)
	}
	var top struct {
		Rows []json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(resp.Body, &top); err != nil {
		t.Fatalf("live rows parse: %v", err)
	}
	out := map[string]json.RawMessage{}
	for _, r := range top.Rows {
		var row struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		}
		if err := json.Unmarshal(r, &row); err != nil {
			t.Fatalf("live row parse: %v", err)
		}
		out[row.Project.ID] = r
	}
	return out
}

func TestM15DifferentialClientWrites(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M15 differential write battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, up, st, mirror, rt := m11Boot(t)
	_ = up
	base := st.Base

	seed := func(method, path string, body []byte) (int, string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			t.Fatalf("seed %s %s: %v", method, path, err)
		}
		return resp.Status, string(resp.Body)
	}
	mkProject := func(name string) string {
		t.Helper()
		s, b := seed(http.MethodPost, "/api/projects", []byte(`{"title":"M15 `+name+`","type":"client","status":"planning","client_name":"`+name+`"}`))
		if s != 201 {
			t.Fatalf("project %s: %d %s", name, s, b)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(b), &cr)
		return cr.ID
	}

	// The two worlds' parents: the LIVE side's rows and the LOCAL side's
	// rows never mix (the same request mutates different stores). Both
	// parents are created LIVE (the fixture's own API) and PULLED — the
	// local world's writes ride a mirrored parent (the warm-gate law).
	pidLive := mkProject("Live World")
	pidLocal := mkProject("Local World")
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("parent pull: %v", errs)
		}
	}

	// ---------------------------------------------------------------- (A)
	// THE RESPONSE-PARITY MATRIX — same shape, both sides.
	{
		J := "application/json"
		F := "application/x-www-form-urlencoded"

		// -- POST tasks: JSON valid / htmx form valid / invalid title / foreign parent.
		m15Parity(t, "create task JSON",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", `{"title":"M15 parity task"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"M15 parity task"}`, J, false))
		m15Parity(t, "create task form",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", "title=M15%20parity%20form%20task", F, true),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", "title=M15%20parity%20form%20task", F, true))
		m15Parity(t, "create task bad title",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", `{"title":""}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":""}`, J, false))
		m15Parity(t, "create task foreign parent",
			m15Live(t, client, base, http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/tasks", `{"title":"X"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/tasks", `{"title":"X"}`, J, false))
		m15Parity(t, "create task due_date",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", `{"title":"M15 dated","due_date":"2027-02-01"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"M15 dated","due_date":"2027-02-01"}`, J, false))

		// -- the duplicate-id 500 (the server's create has NO replay arm —
		// the wire's plain INSERT fails; same request, same answer). The
		// two worlds use DIFFERENT fixed ids: the parity is over the
		// RESPONSE shape (the replay's 500), and a shared id would collide
		// at the drain (the live world's row already owns it server-side).
		{
			dupLive := "22222222-2222-4222-8222-222222222222"
			dupLocal := "33333333-3333-4333-8333-333333333333"
			m15Parity(t, "create task dup id (first)",
				m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", `{"title":"dup","id":"`+dupLive+`"}`, J, false),
				m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"dup","id":"`+dupLocal+`"}`, J, false))
			m15Parity(t, "create task dup id (replay → 500)",
				m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/tasks", `{"title":"dup again","id":"`+dupLive+`"}`, J, false),
				m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"dup again","id":"`+dupLocal+`"}`, J, false))
		}

		// -- PATCH tasks: the JSON done arm / the FORM done arm (the page's
		// toggle — the web's own honest 400) / the title arms / the empty
		// body / the foreign id.
		var liveTask, localTask string
		{
			s, b := seed(http.MethodPost, "/api/projects/"+pidLive+"/tasks", []byte(`{"title":"M15 patch target"}`))
			if s != 201 {
				t.Fatalf("live patch target: %d %s", s, b)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(b), &cr)
			liveTask = cr.ID
		}
		{
			rec := m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"M15 patch target"}`, J, false)
			if rec.status != 201 {
				t.Fatalf("local patch target: %d %s", rec.status, rec.body)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(rec.body), &cr)
			localTask = cr.ID
		}
		m15Parity(t, "patch task done JSON",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, `{"done":1}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, `{"done":1}`, J, false))
		m15Parity(t, "patch task done FORM (the page's toggle — the web's own 400)",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, "done=0", F, true),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, "done=0", F, true))
		m15Parity(t, "patch task title FORM (htmx)",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, "title=renamed%20form", F, true),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, "title=renamed%20form", F, true))
		m15Parity(t, "patch task title JSON",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, `{"title":"renamed json"}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, `{"title":"renamed json"}`, J, false))
		m15Parity(t, "patch task empty body",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, `{}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, `{}`, J, false))
		m15Parity(t, "patch task foreign",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/00000000-0000-4000-8000-000000000000", `{"done":1}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/00000000-0000-4000-8000-000000000000", `{"done":1}`, J, false))
		m15Parity(t, "patch task bad done (string in JSON)",
			m15Live(t, client, base, http.MethodPatch, "/api/tasks/"+liveTask, `{"done":"1"}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/tasks/"+localTask, `{"done":"1"}`, J, false))

		// -- DELETE tasks: the {ok:true} contract on every arm.
		m15Parity(t, "delete task real",
			m15Live(t, client, base, http.MethodDelete, "/api/tasks/"+liveTask, "", "", false),
			m15Local(t, rt, http.MethodDelete, "/api/tasks/"+localTask, "", "", false))
		m15Parity(t, "delete task again (missing → ok)",
			m15Live(t, client, base, http.MethodDelete, "/api/tasks/"+liveTask, "", "", false),
			m15Local(t, rt, http.MethodDelete, "/api/tasks/"+localTask, "", "", false))
		m15Parity(t, "delete task foreign",
			m15Live(t, client, base, http.MethodDelete, "/api/tasks/00000000-0000-4000-8000-000000000000", "", "", false),
			m15Local(t, rt, http.MethodDelete, "/api/tasks/00000000-0000-4000-8000-000000000000", "", "", false))

		// -- POST payments: the JSON arm (status paid → paid_at stays NULL at
		// create), the form arm, the bad amount, the coerced string amount.
		m15Parity(t, "create pay JSON paid",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/payments", `{"label":"M15 deposit","amount":1500,"currency":"EUR","status":"paid"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", `{"label":"M15 deposit","amount":1500,"currency":"EUR","status":"paid"}`, J, false))
		m15Parity(t, "create pay form",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/payments", "label=M15%20form%20pay&amount=120.50", F, true),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", "label=M15%20form%20pay&amount=120.50", F, true))
		m15Parity(t, "create pay bad amount",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/payments", `{"label":"X","amount":-5}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", `{"label":"X","amount":-5}`, J, false))
		m15Parity(t, "create pay coerced string amount",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/payments", `{"label":"M15 coerced","amount":"300"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", `{"label":"M15 coerced","amount":"300"}`, J, false))
		m15Parity(t, "create pay long currency",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/payments", `{"label":"X","amount":5,"currency":"TOOLONGCUR"}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", `{"label":"X","amount":5,"currency":"TOOLONGCUR"}`, J, false))

		// -- PATCH payments: the working toggle (string enum parses from the
		// form — the parity of BOTH arms) + the empty body + the foreign id.
		var livePay, localPay string
		{
			s, b := seed(http.MethodPost, "/api/projects/"+pidLive+"/payments", []byte(`{"label":"M15 toggle pay","amount":99.5}`))
			if s != 201 {
				t.Fatalf("live toggle pay: %d %s", s, b)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(b), &cr)
			livePay = cr.ID
		}
		{
			rec := m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/payments", `{"label":"M15 toggle pay","amount":99.5}`, J, false)
			if rec.status != 201 {
				t.Fatalf("local toggle pay: %d %s", rec.status, rec.body)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(rec.body), &cr)
			localPay = cr.ID
		}
		m15Parity(t, "patch pay paid JSON",
			m15Live(t, client, base, http.MethodPatch, "/api/payments/"+livePay, `{"status":"paid"}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/payments/"+localPay, `{"status":"paid"}`, J, false))
		m15Parity(t, "patch pay pending FORM (the page's toggle — works, the string enum)",
			m15Live(t, client, base, http.MethodPatch, "/api/payments/"+livePay, "status=pending", F, true),
			m15Local(t, rt, http.MethodPatch, "/api/payments/"+localPay, "status=pending", F, true))
		m15Parity(t, "patch pay empty",
			m15Live(t, client, base, http.MethodPatch, "/api/payments/"+livePay, `{}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/payments/"+localPay, `{}`, J, false))
		m15Parity(t, "patch pay foreign",
			m15Live(t, client, base, http.MethodPatch, "/api/payments/00000000-0000-4000-8000-000000000000", `{"status":"paid"}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/payments/00000000-0000-4000-8000-000000000000", `{"status":"paid"}`, J, false))
		m15Parity(t, "delete pay (the {ok:true} contract)",
			m15Live(t, client, base, http.MethodDelete, "/api/payments/"+livePay, "", "", false),
			m15Local(t, rt, http.MethodDelete, "/api/payments/"+localPay, "", "", false))

		// -- POST reminders: the JSON arm works; the page's FORM arm (the
		// web's own honest 400); the out-of-range value; the foreign parent.
		m15Parity(t, "reminders JSON en=0",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/reminders", `{"enabled":0}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/reminders", `{"enabled":0}`, J, false))
		m15Parity(t, "reminders FORM en=1 (the page's toggle — the web's own 400)",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/reminders", "enabled=1", F, true),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/reminders", "enabled=1", F, true))
		m15Parity(t, "reminders out of range",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/reminders", `{"enabled":2}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/reminders", `{"enabled":2}`, J, false))
		m15Parity(t, "reminders missing key",
			m15Live(t, client, base, http.MethodPost, "/api/projects/"+pidLive+"/reminders", `{}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/reminders", `{}`, J, false))
		m15Parity(t, "reminders foreign",
			m15Live(t, client, base, http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/reminders", `{"enabled":1}`, J, false),
			m15Local(t, rt, http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/reminders", `{"enabled":1}`, J, false))
		// the DRAIN's target route: PATCH /api/projects/:id accepts the key —
		// both sides (the reminders op rides this family).
		m15Parity(t, "project.patch reminders_enabled (the drain's route)",
			m15Live(t, client, base, http.MethodPatch, "/api/projects/"+pidLive, `{"reminders_enabled":1}`, J, false),
			m15Local(t, rt, http.MethodPatch, "/api/projects/"+pidLocal, `{"reminders_enabled":1}`, J, false))
	}

	// ---------------------------------------------------------------- (B)
	// THE OUTBOX INSPECTION — the spellings, the coalescing, the clock.
	{
		// The local world's rows created in (A) live in the mirror with their
		// ops queued. Re-pull nothing yet — the outbox rows are the subject.
		ops, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list outbox: %v", err)
		}
		byEntity := map[string][]store.OutboxEntry{}
		for _, o := range ops {
			byEntity[o.Entity] = append(byEntity[o.Entity], o)
		}
		// (a) the SPELLINGS — every queued op of the family is task.*/payment.*
		// exactly (decision 150c: any other spelling wedges the dirty seam).
		for _, o := range ops {
			if o.Entity == "task.create" || o.Entity == "task.patch" || o.Entity == "task.delete" ||
				o.Entity == "payment.create" || o.Entity == "payment.patch" || o.Entity == "payment.delete" {
				continue // the pinned vocabulary
			}
			if o.Entity == "project.patch" {
				continue // the reminders op rides the existing family (watch-out (e))
			}
			t.Errorf("unexpected outbox entity %q (the M15 families own this round's writes)", o.Entity)
		}
		if len(byEntity["task.create"]) == 0 || len(byEntity["payment.create"]) == 0 {
			t.Fatalf("the creates must be queued: %+v", byEntity)
		}
		// (b) the create ops carry the client id in the payload (the
		// idempotent grammar) and NO created_at for payments (the 0006
		// clock — the server stamps it; never fabricated locally).
		for _, o := range byEntity["payment.create"] {
			var payload map[string]any
			if err := json.Unmarshal([]byte(o.Payload), &payload); err != nil {
				t.Fatalf("payment.create payload: %v", err)
			}
			if payload["id"] != o.EntityID {
				t.Errorf("payment.create %s: payload id %v ≠ entity id", o.EntityID, payload["id"])
			}
			if payload["project_id"] == "" {
				t.Errorf("payment.create %s: no project_id for pathFor", o.EntityID)
			}
			if v, ok := payload["created_at"]; ok {
				t.Errorf("payment.create %s: the payload must NOT carry created_at (the 0006 SQL-default clock — the server stamps it): %v", o.EntityID, v)
			}
			if v, ok := payload["paid_at"]; ok {
				t.Errorf("payment.create %s: the payload must NOT carry paid_at (the server's create leaves it NULL): %v", o.EntityID, v)
			}
		}
		for _, o := range byEntity["task.create"] {
			var payload map[string]any
			if err := json.Unmarshal([]byte(o.Payload), &payload); err != nil {
				t.Fatalf("task.create payload: %v", err)
			}
			if payload["id"] != o.EntityID || payload["project_id"] == "" {
				t.Errorf("task.create %s: payload %+v", o.EntityID, payload)
			}
		}

		// (c) THE COALESCING — the merge proof. Three consecutive patches on
		// ONE locally-created task: the queue holds ONE task.patch whose
		// payload carries the LAST of every field (later-field-wins).
		{
			rec := m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"M15 coalesce target"}`, "application/json", false)
			if rec.status != 201 {
				t.Fatalf("coalesce target: %d %s", rec.status, rec.body)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(rec.body), &cr)
			id := cr.ID
			for _, body := range []string{`{"title":"M15 coalesce first"}`, `{"title":"M15 coalesce final"}`, `{"done":1}`} {
				if r := m15Local(t, rt, http.MethodPatch, "/api/tasks/"+id, body, "application/json", false); r.status != 200 {
					t.Fatalf("coalesce patch %s: %d %s", body, r.status, r.body)
				}
			}
			ops, err := mirror.ListOutbox(ctx)
			if err != nil {
				t.Fatalf("list outbox after coalesce: %v", err)
			}
			var merged *store.OutboxEntry
			n := 0
			for i := range ops {
				if ops[i].Entity == "task.patch" && ops[i].EntityID == id {
					merged = &ops[i]
					n++
				}
			}
			if n != 1 || merged == nil {
				t.Fatalf("consecutive patches must merge to ONE op: found %d for %s", n, id)
			}
			var payload map[string]any
			if err := json.Unmarshal([]byte(merged.Payload), &payload); err != nil {
				t.Fatalf("merged payload: %v", err)
			}
			if payload["title"] != "M15 coalesce final" || payload["done"] != float64(1) {
				t.Errorf("the merged patch must carry the LAST of every field (later-field-wins): %s", merged.Payload)
			}
			// the mirror row: done=1 + the LAST title + completed_at stamped.
			var row struct {
				Title       string
				Done        int64
				CompletedAt *string
				UpdatedAt   string
			}
			if err := mirror.RawQueryRow(ctx, "SELECT title, done, completed_at, updated_at FROM tasks WHERE id = ?", []any{id}, &row.Title, &row.Done, &row.CompletedAt, &row.UpdatedAt); err != nil {
				t.Fatalf("mirror row: %v", err)
			}
			if row.Title != "M15 coalesce final" || row.Done != 1 || row.CompletedAt == nil {
				t.Errorf("the local truth after the merged patches: %+v", row)
			}
			// cleanup: the target leaves before the drain round (its create
			// is never-synced → the cancel-out proof below reuses it).
		}

		// (d) THE CANCEL-OUT — create → edit → delete of a never-synced item
		// ships NOTHING (the whole family is moot; the server never saw it).
		{
			rec := m15Local(t, rt, http.MethodPost, "/api/projects/"+pidLocal+"/tasks", `{"title":"M15 moot target"}`, "application/json", false)
			if rec.status != 201 {
				t.Fatalf("moot target: %d %s", rec.status, rec.body)
			}
			var cr struct {
				ID string `json:"id"`
			}
			json.Unmarshal([]byte(rec.body), &cr)
			id := cr.ID
			if r := m15Local(t, rt, http.MethodPatch, "/api/tasks/"+id, `{"done":1}`, "application/json", false); r.status != 200 {
				t.Fatalf("moot patch: %d %s", r.status, r.body)
			}
			if r := m15Local(t, rt, http.MethodDelete, "/api/tasks/"+id, "", "", false); r.status != 200 {
				t.Fatalf("moot delete: %d %s", r.status, r.body)
			}
			ops, err := mirror.ListOutbox(ctx)
			if err != nil {
				t.Fatalf("list outbox after moot: %v", err)
			}
			for _, o := range ops {
				if o.EntityID == id {
					t.Errorf("the never-synced item's family must be canceled entirely; found %s for %s", o.Entity, id)
				}
			}
			// the mirror row is gone (the local delete removed it).
			if err := mirror.RawQueryRow(ctx, "SELECT 1 FROM tasks WHERE id = ?", []any{id}, new(int)); err == nil {
				t.Errorf("the moot row must be gone from the mirror")
			} else if !strings.Contains(err.Error(), "no rows") {
				t.Fatalf("moot row scan: %v", err)
			}
		}
	}

	// ---------------------------------------------------------------- (C)
	// THE DRAIN + THE CONVERGENCE — the ops ship; the server state is read
	// back through the real API; the pull lands the server's own moments.
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Held > 0 || res.Dead > 0 || res.Stopped {
			t.Fatalf("the drain must complete clean: %+v (last %v)", res, res.LastErr)
		}
		if res.Done == 0 {
			t.Fatalf("the drain shipped nothing")
		}
		// the queue is empty.
		if ops, err := mirror.ListOutbox(ctx); err != nil || len(ops) != 0 {
			t.Fatalf("the outbox must be empty after the drain: %d left (%v)", len(ops), err)
		}

		// the server state read back: the local world's rows are there with
		// the SERVER's stamps.
		rows := m15Rows(t, client, ctx)
		var localRow json.RawMessage
		if r, ok := rows[pidLocal]; !ok {
			t.Fatalf("the local world's project must be served live after the drain")
		} else {
			localRow = r
		}
		var served struct {
			Project struct {
				RemindersEnabled int64  `json:"reminders_enabled"`
				UpdatedAt        string `json:"updated_at"`
			} `json:"project"`
			Tasks []struct {
				Title       string  `json:"title"`
				Done        int64   `json:"done"`
				CompletedAt *string `json:"completed_at"`
				CreatedAt   string  `json:"created_at"`
				UpdatedAt   string  `json:"updated_at"`
			} `json:"tasks"`
			Payments []struct {
				Label     string  `json:"label"`
				Status    string  `json:"status"`
				PaidAt    *string `json:"paid_at"`
				CreatedAt string  `json:"created_at"`
				Amount    float64 `json:"amount"`
			} `json:"payments"`
		}
		if err := json.Unmarshal(localRow, &served); err != nil {
			t.Fatalf("served row parse: %v", err)
		}
		// (a) the project side-stamps + the reminders toggle landed.
		if served.Project.RemindersEnabled != 1 {
			t.Errorf("the reminders toggle must have landed server-side (got %d)", served.Project.RemindersEnabled)
		}
		// (b) the done task: done=1 + completed_at + the side-stamp moved the project.
		var doneTask *struct {
			Title       string  `json:"title"`
			Done        int64   `json:"done"`
			CompletedAt *string `json:"completed_at"`
			CreatedAt   string  `json:"created_at"`
			UpdatedAt   string  `json:"updated_at"`
		}
		for i := range served.Tasks {
			if served.Tasks[i].Title == "M15 coalesce final" {
				doneTask = &served.Tasks[i]
			}
		}
		if doneTask == nil {
			t.Fatalf("the coalesce target must be served after the drain")
		}
		if doneTask.Done != 1 || doneTask.CompletedAt == nil {
			t.Errorf("the merged patch must have landed: done=%d completed_at=%v", doneTask.Done, doneTask.CompletedAt)
		}
		if doneTask.Title != "M15 coalesce final" {
			t.Errorf("the merged patch's LAST title must have landed: %q", doneTask.Title)
		}
		// (c) the payments: the toggle (paid → pending via the form arm in (A))
		// — wait: (A)'s last payment write on the local world was the DELETE;
		// the parity matrix's pay rows that SURVIVE: the form-pay + the coerced.
		var formPay, coercedPay *struct {
			Label     string  `json:"label"`
			Status    string  `json:"status"`
			PaidAt    *string `json:"paid_at"`
			CreatedAt string  `json:"created_at"`
			Amount    float64 `json:"amount"`
		}
		for i := range served.Payments {
			switch served.Payments[i].Label {
			case "M15 form pay":
				formPay = &served.Payments[i]
			case "M15 coerced":
				coercedPay = &served.Payments[i]
			}
		}
		if formPay == nil || coercedPay == nil {
			t.Fatalf("the local world's surviving payments must be served after the drain: %+v", served.Payments)
		}
		if formPay.Amount != 120.5 {
			t.Errorf("the form arm's coerced amount must have landed: %v", formPay.Amount)
		}
		if coercedPay.Amount != 300 {
			t.Errorf("the string-amount coercion must have landed: %v", coercedPay.Amount)
		}
		// the paid-at-create stays NULL (the server's create never stamps it).
		for _, p := range served.Payments {
			if p.Label == "M15 deposit" && p.PaidAt != nil {
				t.Errorf("a payment created with status=paid keeps paid_at NULL at create (the server's own shape): %v", p.PaidAt)
			}
		}

		// (d) THE 0006 CLOCK — PullAll lands the server's own created_at over
		// the mirror's interim stamp. The local interim stamp is NOT the
		// served one (the two DBs stamped different moments); the pull's
		// served page wins (store-what-is-served).
		var interimCreatedAt string
		if err := mirror.RawQueryRow(ctx, "SELECT created_at FROM payments WHERE label = 'M15 form pay'", nil, &interimCreatedAt); err != nil {
			t.Fatalf("interim created_at: %v", err)
		}
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll after drain: %v", errs)
		}
		var servedCreatedAt string
		if err := mirror.RawQueryRow(ctx, "SELECT created_at FROM payments WHERE label = 'M15 form pay'", nil, &servedCreatedAt); err != nil {
			t.Fatalf("served created_at: %v", err)
		}
		if servedCreatedAt != formPay.CreatedAt {
			t.Errorf("the pull must land the SERVER's created_at (the 0006 SQL-default clock): local-mirror now %q, served %q", servedCreatedAt, formPay.CreatedAt)
		}
		if interimCreatedAt == formPay.CreatedAt {
			t.Errorf("the interim local stamp and the server's stamp coinciding is not the proof — the clock's landing must come from the pull, not the enqueue")
		}
		// the mirror's tasks equal the served ones (completed_at/updated_at).
		var mDone int64
		var mCompleted, mUpdated *string
		if err := mirror.RawQueryRow(ctx, "SELECT done, completed_at, updated_at FROM tasks WHERE title = 'M15 coalesce final'", nil, &mDone, &mCompleted, &mUpdated); err != nil {
			t.Fatalf("mirror coalesce row: %v", err)
		}
		if mDone != 1 || mCompleted == nil || *mCompleted != *doneTask.CompletedAt {
			t.Errorf("the pull must land the server's completed_at: mirror %v vs served %v", mCompleted, doneTask.CompletedAt)
		}
	}

	// ---------------------------------------------------------------- (D)
	// THE DELETE-VS-EDIT SEAM — the queued patch on a server-deleted row.
	{
		// a server-known task (created LIVE, pulled), edited locally, then
		// deleted by ANOTHER client (the live API) before the drain.
		s, b := seed(http.MethodPost, "/api/projects/"+pidLocal+"/tasks", []byte(`{"title":"M15 seam target"}`))
		if s != 201 {
			t.Fatalf("seam target: %d %s", s, b)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(b), &cr)
		id := cr.ID
		// pull it into the mirror (server-known).
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seam pull: %v", errs)
		}
		// the local edit (queued; base = the server's stamp).
		if r := m15Local(t, rt, http.MethodPatch, "/api/tasks/"+id, `{"title":"M15 seam edit"}`, "application/json", false); r.status != 200 {
			t.Fatalf("seam edit: %d %s", r.status, r.body)
		}
		// another client deletes it server-side (the live API — the tombstone).
		if r := m15Live(t, client, base, http.MethodDelete, "/api/tasks/"+id, "", "", false); r.status != 200 {
			t.Fatalf("seam live delete: %d %s", r.status, r.body)
		}
		// the pull applies the task tombstone with the queued patch present:
		// the conflict is rendered, the moot ops swept, the row KEPT.
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seam pull 2: %v", errs)
		}
		var conflictCount int
		if err := mirror.RawQueryRow(ctx, "SELECT COUNT(*) FROM conflicts WHERE entity = 'task' AND entity_id = ?", []any{id}, &conflictCount); err != nil {
			t.Fatalf("conflict count: %v", err)
		}
		if conflictCount != 1 {
			t.Fatalf("the delete-vs-edit seam must render ONE conflict for %s (got %d)", id, conflictCount)
		}
		ops, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list outbox after seam: %v", err)
		}
		for _, o := range ops {
			if o.EntityID == id {
				t.Errorf("the moot patch ops must be swept; found %s for %s", o.Entity, id)
			}
		}
		// the row is KEPT for Restore-as-new, carrying the LOCAL EDIT.
		var title string
		if err := mirror.RawQueryRow(ctx, "SELECT title FROM tasks WHERE id = ?", []any{id}, &title); err != nil {
			t.Fatalf("the seam row must be kept: %v", err)
		}
		if title != "M15 seam edit" {
			t.Errorf("the kept row must carry the LOCAL edit (never lose the edit): %q", title)
		}
		// the drain then ships nothing for it (no ops) — no wedge.
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("seam drain: %v", err)
		}
		for _, s := range res.Surfaced {
			if strings.Contains(s, id) {
				t.Errorf("the seam must not surface %s: %s", id, s)
			}
		}
	}

	// ---------------------------------------------------------------- (E)
	// THE COLD-MIRROR DECLINE — the writes fall through (the S16 law).
	{
		cold, err := store.Open(t.TempDir() + "/cold.db")
		if err != nil {
			t.Fatalf("cold store: %v", err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		for _, shape := range []struct{ method, path string }{
			{http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/tasks"},
			{http.MethodPatch, "/api/tasks/00000000-0000-4000-8000-000000000000"},
			{http.MethodDelete, "/api/tasks/00000000-0000-4000-8000-000000000000"},
			{http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/payments"},
			{http.MethodPatch, "/api/payments/00000000-0000-4000-8000-000000000000"},
			{http.MethodDelete, "/api/payments/00000000-0000-4000-8000-000000000000"},
			{http.MethodPost, "/api/projects/00000000-0000-4000-8000-000000000000/reminders"},
		} {
			req := httptest.NewRequest(shape.method, shape.path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			if h, ok := coldReg.Lookup(req); ok {
				_ = h
				t.Errorf("a cold mirror must decline %s %s", shape.method, shape.path)
			}
			req2 := httptest.NewRequest(shape.method, shape.path, strings.NewReader("x=1"))
			req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req2.Header.Set("HX-Request", "true")
			if h, ok := coldReg.Lookup(req2); ok {
				_ = h
				t.Errorf("a cold mirror must decline the htmx %s %s", shape.method, shape.path)
			}
		}
	}
}
