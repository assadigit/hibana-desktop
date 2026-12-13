package localapi

// difftest_clients_test.go — THE M14 DIFFERENTIAL BATTERY (the Tier-3 clients
// round part 3 — decision 138's rung 3): GET /api/clients's TWO ARMS over
// the mirror v9, live vs local, against the real localnode at SYNC_REF:
//
//   (1) the EMPTY state — the fixture seeds no client projects, so the
//       fragment's empty state renders byte-exact on both sides BEFORE any
//       seed lands (the honest-0 class);
//   (2) the JSON arm — the {rows} deep compare with the elapsed tolerance
//       (the two fetches are seconds apart; the fraction moves ~5.5e-10 per
//       ms — the ONLY field compared within an epsilon, everything else
//       exact — the M7 deep-compare precedent);
//   (3) the htmx FRAGMENT arm — byte-exact (module.ts:64-105 rendered over
//       the mirror: the cards, the toggles, the composer forms, the
//       reminders arm, the badges, the progress bars, the empty li's);
//   (4) the seeds ride the REAL API, one through the ROUTER (the write arms
//       stay Lane C — the fall-through proof: the create lands on the real
//       server, no local write family exists yet);
//   (5) the fall-through gates: a COLD mirror declines both arms (G8), and
//       the route's write arms answer Lane C.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// m14DeepEqual walks two parsed JSON values; the paths ending in "elapsed"
// (the route's live-clock float) compare within a small epsilon, every
// other value compares exactly.
func m14DeepEqual(t *testing.T, path string, live, local any) {
	t.Helper()
	switch lv := live.(type) {
	case map[string]any:
		lm, ok := local.(map[string]any)
		if !ok {
			t.Errorf("%s: live is an object, local is %T", path, local)
			return
		}
		if len(lv) != len(lm) {
			t.Errorf("%s: key count live %d local %d (live keys %v / local keys %v)", path, len(lv), len(lm), m14Keys(lv), m14Keys(lm))
			return
		}
		for k, v := range lv {
			lo, ok := lm[k]
			if !ok {
				t.Errorf("%s.%s: missing on the local side", path, k)
				continue
			}
			if k == "elapsed" {
				// the live-clock float: the fetches are seconds apart.
				lf, lok := toFloat(v)
				lof, look := toFloat(lo)
				if !lok && !look {
					continue // both null — the undated project's arm, equal
				}
				if !lok || !look {
					t.Errorf("%s.elapsed: not numbers: %v vs %v", path, v, lo)
					continue
				}
				if math.IsNaN(lf) || math.IsNaN(lof) {
					if math.IsNaN(lf) != math.IsNaN(lof) {
						t.Errorf("%s.elapsed: NaN mismatch: %v vs %v", path, v, lo)
					}
					continue
				}
				if math.Abs(lf-lof) > 1e-6 {
					t.Errorf("%s.elapsed: beyond tolerance: %v vs %v", path, v, lo)
				}
				continue
			}
			m14DeepEqual(t, path+"."+k, v, lo)
		}
	case []any:
		la, ok := local.([]any)
		if !ok {
			t.Errorf("%s: live is an array, local is %T", path, local)
			return
		}
		if len(lv) != len(la) {
			t.Errorf("%s: array length live %d local %d", path, len(lv), len(la))
			return
		}
		for i := range lv {
			m14DeepEqual(t, fmt.Sprintf("%s[%d]", path, i), lv[i], la[i])
		}
	default:
		if fmt.Sprintf("%v", live) != fmt.Sprintf("%v", local) {
			t.Errorf("%s: %v != %v", path, live, local)
		}
	}
}

func m14Keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func toFloat(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

// m14Diff prints the first mismatch window between two fragments (the
// M11 lens — the byte-exact law's failure report).
func m14Diff(t *testing.T, name, live, local string) {
	t.Helper()
	if live == local {
		return
	}
	n := len(live)
	if len(local) < n {
		n = len(local)
	}
	off := 0
	for off < n && live[off] == local[off] {
		off++
	}
	lo := off - 200
	if lo < 0 {
		lo = 0
	}
	hi := off + 220
	lw, ln := live[lo:], local[lo:]
	if hi < len(lw) {
		lw = lw[:hi-lo]
	}
	if hi < len(ln) {
		ln = ln[:hi-lo]
	}
	t.Errorf("M14 fragment %s: byte mismatch at offset %d (live %d bytes / local %d bytes)\n--- LIVE  …%s\n--- LOCAL …%s",
		name, off, len(live), len(local), m11Clip(strings.ReplaceAll(lw, "\n", "\\n")), m11Clip(strings.ReplaceAll(ln, "\n", "\\n")))
}

func TestM14DifferentialClients(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M14 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, up, st, mirror, rt := m11Boot(t)
	_ = up
	base := st.Base
	_ = mirror

	liveJSON := func() (int, string) {
		t.Helper()
		resp, lerr := client.RequestFresh(ctx, http.MethodGet, "/api/clients", nil)
		if lerr != nil {
			t.Fatalf("live /api/clients: %v", lerr)
		}
		return resp.Status, string(resp.Body)
	}
	localJSON := func() (int, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	// (1) THE EMPTY STATE — the fixture seeds no client projects: both
	// sides render the empty state's exact bytes.
	{
		st1, live1 := m11LiveFragment(t, client, base, "/api/clients")
		st2, local1 := m11LocalFragment(t, rt, http.MethodGet, "/api/clients")
		if st1 != st2 {
			t.Errorf("empty fragment status: live %d local %d", st1, st2)
		}
		m14Diff(t, "GET /api/clients (empty)", live1, local1)
		if !strings.Contains(local1, "empty-state empty") {
			t.Errorf("the empty state must render: %q", local1[:min(200, len(local1))])
		}
		// the JSON arm's honest empty: {rows:[]}
		js1, jlive := liveJSON()
		js2, jlocal := localJSON()
		if js1 != js2 {
			t.Errorf("empty JSON status: live %d local %d", js1, js2)
		}
		if strings.TrimSpace(jlive) != `{"rows":[]}` || strings.TrimSpace(jlocal) != `{"rows":[]}` {
			t.Errorf("empty JSON arm: live %q local %q", jlive, jlocal)
		}
	}

	// (2) THE LIVE SEEDS (the real API): three client projects — one dated
	// with the full task/payment family, one undated (the NULL ordering +
	// the '—' arms + the elapsed null), one dated near-term (the ORDER BY
	// exercise: SQLite puts NULL due_date first). One task goes DONE and one
	// payment PAID through the real PATCH routes (the completed_at/paid_at +
	// the projects' updated_at side-stamps — the S05 seam's whole surface).
	dayA := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
	dayC := time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
	taskDue := time.Now().UTC().AddDate(0, 0, 4).Format("2006-01-02")
	seed := func(method, path string, body []byte) (int, string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			t.Fatalf("seed %s %s: %v", method, path, err)
		}
		return resp.Status, string(resp.Body)
	}
	var pidA string
	{
		st1, body := seed(http.MethodPost, "/api/projects", []byte(`{"title":"M14 Diff Client Alpha","description":"the battery's dated client project","type":"client","status":"planning","client_name":"LN Client Alpha","due_date":"`+dayA+`"}`))
		if st1 != 201 {
			t.Fatalf("client project A: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(body), &cr); err != nil || cr.ID == "" {
			t.Fatalf("client project A parse: %v %s", err, body)
		}
		pidA = cr.ID
	}
	var pidB string
	{
		st1, body := seed(http.MethodPost, "/api/projects", []byte(`{"title":"M14 Diff Client Beta","type":"client","status":"developing","client_name":"LN Client Beta"}`))
		if st1 != 201 {
			t.Fatalf("client project B: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(body), &cr); err != nil || cr.ID == "" {
			t.Fatalf("client project B parse: %v %s", err, body)
		}
		pidB = cr.ID
	}
	var pidC string
	{
		st1, body := seed(http.MethodPost, "/api/projects", []byte(`{"title":"M14 Diff Client Gamma","type":"client","status":"operational","client_name":"LN Client Gamma","due_date":"`+dayC+`"}`))
		if st1 != 201 {
			t.Fatalf("client project C: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(body), &cr); err != nil || cr.ID == "" {
			t.Fatalf("client project C parse: %v %s", err, body)
		}
		pidC = cr.ID
	}
	// THE M15-FLIP PRECONDITION: the local family owns writes only over a
	// MIRRORED parent — pull the just-created projects in before the
	// router-driven arms below (the M14-era Lane C ride needed no mirror;
	// the flip changed that, this pull is the bridge).
	{
		engine0 := hibanasync.New(client, mirror)
		engine0.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine0.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("M15-flip parent pull: %v", errs)
		}
	}
	var taskOpen, taskDone, taskDated string
	{
		st1, body := seed(http.MethodPost, "/api/projects/"+pidA+"/tasks", []byte(`{"title":"M14 Diff open task"}`))
		if st1 != 201 {
			t.Fatalf("task open: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(body), &cr)
		taskOpen = cr.ID
	}
	{
		// one create THROUGH THE ROUTER — the M15 FLIP (decision 148's
		// amendment class: an ownership CHANGE is a recorded decision;
		// the stale assert is amended with its reason line, never
		// weakened): the write families LANDED in M15, so the warm
		// mirror now OWNS the create — the M14-era Lane C ride was the
		// honest gap this round closed. The local family answers 201
		// from the mirror + the outbox (task.create, the pinned
		// spelling), the real server gets the row at the DRAIN.
		req := httptest.NewRequest(http.MethodPost, "/api/projects/"+pidA+"/tasks", strings.NewReader(`{"title":"M14 Diff done task"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal(rec.Body.Bytes(), &cr)
		taskDone = cr.ID
		if rec.Code != 201 || taskDone == "" {
			t.Fatalf("the create through the router must answer from the local family (the M15 flip): %d %s", rec.Code, rec.Body.String())
		}
		// the row is LOCAL-ONLY until the drain: the mirror holds it,
		// the outbox carries its create op, the server does not.
		var localDone int
		if err := mirror.RawQueryRow(ctx, "SELECT COUNT(*) FROM tasks WHERE id = ?", []any{taskDone}, &localDone); err != nil || localDone != 1 {
			t.Fatalf("the router-created task must live in the mirror: %d (%v)", localDone, err)
		}
	}
	{
		st1, body := seed(http.MethodPost, "/api/projects/"+pidA+"/tasks", []byte(`{"title":"M14 Diff dated task","due_date":"`+taskDue+`"}`))
		if st1 != 201 {
			t.Fatalf("task dated: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(body), &cr)
		taskDated = cr.ID
	}
	{
		// The done PATCH rides the ROUTER too (the M15 flip's twin —
		// the row is local-only until the drain, so the LIVE route
		// would 404; the local family owns it: the mirror row flips
		// done=1 + completed_at + the projects side-stamp, and the op
		// queues for the drain below).
		req := httptest.NewRequest(http.MethodPatch, "/api/tasks/"+taskDone, strings.NewReader(`{"done":1}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("the done PATCH through the router must answer from the local family (the M15 flip): %d %s", rec.Code, rec.Body.String())
		}
	}
	var payPending, payPaid string
	{
		st1, body := seed(http.MethodPost, "/api/projects/"+pidA+"/payments", []byte(`{"label":"M14 Deposit","amount":1500,"currency":"USD"}`))
		if st1 != 201 {
			t.Fatalf("payment deposit: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(body), &cr)
		payPending = cr.ID
	}
	{
		st1, body := seed(http.MethodPost, "/api/projects/"+pidA+"/payments", []byte(`{"label":"M14 Final","amount":99.5,"currency":"EUR","status":"paid"}`))
		if st1 != 201 {
			t.Fatalf("payment final: %d %s", st1, body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(body), &cr)
		payPaid = cr.ID
	}
	{
		st1, body := seed(http.MethodPatch, "/api/payments/"+payPending, []byte(`{"status":"paid"}`))
		if st1 != 200 {
			t.Fatalf("payment PATCH: %d %s", st1, body)
		}
	}
	{
		// a payment that STAYS pending — the badge-pending arm — and the
		// reminders toggle ON for A — the 🔔 arm (both the real routes).
		st1, body := seed(http.MethodPost, "/api/projects/"+pidA+"/payments", []byte(`{"label":"M14 Hold","amount":250.75,"currency":"USD"}`))
		if st1 != 201 {
			t.Fatalf("payment hold: %d %s", st1, body)
		}
		st2, body2 := seed(http.MethodPost, "/api/projects/"+pidA+"/reminders", []byte(`{"enabled":1}`))
		if st2 != 200 {
			t.Fatalf("reminders ON: %d %s", st2, body2)
		}
	}
	{
		// B carries one dated task too — the task-level due_date arm on an
		// UNDATED project (elapsed null + the task's own due date).
		st1, body := seed(http.MethodPost, "/api/projects/"+pidB+"/tasks", []byte(`{"title":"M14 Diff beta task","due_date":"`+taskDue+`"}`))
		if st1 != 201 {
			t.Fatalf("beta task: %d %s", st1, body)
		}
	}
	_ = taskOpen
	_ = taskDated
	_ = payPaid

	// THE M15-FLIP RECONCILIATION: the router-created rows are local-only
	// until the drain — ship them (the local family's whole point), then
	// the re-pull lands the server's own stamps so the compares below see
	// one world. Without this the live/local compares would mismatch by
	// exactly the local-only rows.
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	if dres, derr := engine.Drain(ctx); derr != nil || dres.Stopped || dres.Held > 0 {
		t.Fatalf("the M15-flip drain (the router-created rows): %v %+v", derr, dres)
	}
	// re-pull the live truth (the seeds must be IN the mirror).
	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll after seed: %v", errs)
	}

	// (3) THE JSON ARM — the deep compare with the elapsed tolerance.
	{
		st1, jlive := liveJSON()
		st2, jlocal := localJSON()
		if st1 != st2 {
			t.Errorf("JSON status: live %d local %d", st1, st2)
		}
		var lv, lc any
		if err := json.Unmarshal([]byte(jlive), &lv); err != nil {
			t.Fatalf("live JSON parse: %v", err)
		}
		if err := json.Unmarshal([]byte(jlocal), &lc); err != nil {
			t.Fatalf("local JSON parse: %v", err)
		}
		m14DeepEqual(t, "rows", lv, lc)
		// the ORDER BY pin: NULL due first, then the near-term, then the
		// far-term (SQLite's ASC puts NULL first — both sides share it).
		var order struct {
			Rows []struct {
				Project struct {
					ID string `json:"id"`
				} `json:"project"`
			} `json:"rows"`
		}
		if err := json.Unmarshal([]byte(jlocal), &order); err != nil {
			t.Fatalf("local order parse: %v", err)
		}
		if len(order.Rows) != 3 {
			t.Fatalf("expected the three seeded client projects, got %d", len(order.Rows))
		}
		if order.Rows[0].Project.ID != pidB || order.Rows[1].Project.ID != pidC || order.Rows[2].Project.ID != pidA {
			t.Errorf("ORDER BY due_date, updated_at DESC: got %s %s %s, want B(null) C(%s) A(%s)",
				order.Rows[0].Project.ID, order.Rows[1].Project.ID, order.Rows[2].Project.ID, dayC, dayA)
		}
	}

	// (4) THE FRAGMENT ARM — byte-exact.
	{
		st1, live1 := m11LiveFragment(t, client, base, "/api/clients")
		st2, local1 := m11LocalFragment(t, rt, http.MethodGet, "/api/clients")
		if st1 != st2 {
			t.Errorf("fragment status: live %d local %d", st1, st2)
		}
		m14Diff(t, "GET /api/clients", live1, local1)
		for _, marker := range []string{`id="project-` + pidA, `id="task-` + taskDone, "hurdle done", "M14 Deposit", "badge-working", "🔔 ", "badge-pending"} {
			if !strings.Contains(local1, marker) {
				t.Errorf("the local fragment must carry %q", marker)
			}
		}
	}

	// (5) THE FALL-THROUGH GATES.
	{
		// a COLD mirror declines both arms (G8 — first-run stays the live
		// server's own).
		cold, err := store.Open(t.TempDir() + "/cold.db")
		if err != nil {
			t.Fatalf("cold store: %v", err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		if h, ok := coldReg.Lookup(httptest.NewRequest(http.MethodGet, "/api/clients", nil)); ok {
			_ = h
			t.Error("a cold mirror must decline the JSON arm")
		}
		req := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
		req.Header.Set("HX-Request", "true")
		if h, ok := coldReg.Lookup(req); ok {
			_ = h
			t.Error("a cold mirror must decline the fragment arm")
		}
	}
}
