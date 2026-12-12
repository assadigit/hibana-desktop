package localapi

// difftest_notif_test.go — THE M14 NOTIFICATIONS-FRAGMENT BATTERY (decision
// 133's deferred half — the third consumer the clients mirror unblocks):
// GET /api/notifications's htmx arm live vs local, byte-exact, against the
// real localnode at SYNC_REF:
//
//   (1) the fixture's own state first (byte-exact, whatever it renders —
//       the fixture seeds no overdue families);
//   (2) the seeded state — an overdue CLIENT task (the rung-3 arm: the
//       tasks JOIN projects), an overdue sadhana task, an upcoming client
//       deadline, plus the two BACKDATED rows the API cannot create
//       (a spark created 8 days ago, a developing project untouched 40
//       days) written directly into the localnode's SQLite (the S14
//       harness's own direct-writer pattern) — every severity group
//       renders, byte-exact;
//   (3) the chrome-cache gates: the JSON arm still serves the CACHED body
//       verbatim (the badge's surface, unchanged); the fragment arm now
//       owns BEFORE the chrome lane (an htmx-headed request never gets the
//       JSON bytes again) + the route's etag() wrapper rides the fragment.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// m14Clip trims a body for the failure report.
func m14Clip(s string) string {
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}

func TestM14DifferentialNotificationsFragment(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M14 notifications-fragment battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx := context.Background()
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       os.Getenv("HIBANA_S13_SRC"),
		dir:       t.TempDir() + "/localnode",
		stateFile: t.TempDir() + "/localnode-state.json",
	}
	if up.src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout")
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
	if err := client.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirror, err := store.Open(t.TempDir() + "/mirror.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	liveFrag := func() (int, string, string) {
		t.Helper()
		st1, body := m11LiveFragment(t, client, st.Base, "/api/notifications")
		hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
		req, _ := http.NewRequest(http.MethodGet, st.Base+"/api/notifications", nil)
		req.Header.Set("HX-Request", "true")
		req.Header.Set("Accept", "text/html")
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatalf("live fragment head: %v", err)
		}
		etag := resp.Header.Get("ETag")
		resp.Body.Close()
		return st1, body, etag
	}
	localFrag := func() (int, string, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/notifications", nil)
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String(), rec.Header().Get("ETag")
	}

	// (1) the fixture's own state — byte-exact + the etag pair.
	{
		st1, live1, le := liveFrag()
		st2, local1, ge := localFrag()
		if st1 != st2 {
			t.Errorf("fixture fragment status: live %d local %d", st1, st2)
		}
		m14Diff(t, "GET /api/notifications (fixture)", live1, local1)
		if le != ge {
			t.Errorf("fixture fragment etag: live %q local %q", le, ge)
		}
	}

	// (2) the seeds: the overdue CLIENT task (due yesterday), an overdue
	// sadhana task, an upcoming client deadline (+5d) — the API's own rows;
	// then the two BACKDATED rows the API cannot mint (a spark 8 days old,
	// a developing project untouched 40 days) straight into the localnode's
	// SQLite (the direct-writer pattern, busy_timeout belted).
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	soon := time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02")
	var pidA string
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"M14 Notif Client","type":"client","status":"planning","client_name":"LN Notif Client","due_date":"`+soon+`"}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("notif client project: %v %d %s", err, resp.Status, resp.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal(resp.Body, &cr)
		pidA = cr.ID
	}
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects/"+pidA+"/tasks", []byte(`{"title":"M14 overdue client task","due_date":"`+yesterday+`"}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("overdue client task: %v %d", err, resp.Status)
		}
	}
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":2,"title":"M14 overdue todo","due_date":"`+yesterday+`"}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("overdue todo: %v %d", err, resp.Status)
		}
	}
	{
		// the backdated pair: the API stamps now, so the two age-sensitive
		// rows ride the direct writer (the unreviewed spark >7d; the stale
		// developing project >30d) — the server's own file, WAL belted.
		sdb, derr := sql.Open("sqlite", st.DbPath+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
		if derr != nil {
			t.Fatalf("server db open: %v", derr)
		}
		defer sdb.Close()
		old := time.Now().UTC().AddDate(0, 0, -8).Format("2006-01-02T15:04:05.000Z")
		stale := time.Now().UTC().AddDate(0, 0, -40).Format("2006-01-02T15:04:05.000Z")
		var sparkID string
		if derr = sdb.QueryRowContext(ctx,
			`SELECT id FROM projects WHERE user_id = (SELECT user_id FROM projects WHERE id = ?) AND status = 'spark' AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`,
			st.Ids.KanbanProjectID).Scan(&sparkID); derr != nil {
			t.Fatalf("find the fixture spark: %v", derr)
		}
		if _, derr = sdb.ExecContext(ctx,
			`UPDATE projects SET created_at = ?, updated_at = ? WHERE id = ?`,
			old, old, sparkID); derr != nil {
			t.Fatalf("backdate spark: %v", derr)
		}
		if _, derr = sdb.ExecContext(ctx,
			`UPDATE projects SET created_at = ?, updated_at = ? WHERE id = ?`,
			stale, stale, st.Ids.KanbanProjectID); derr != nil {
			t.Fatalf("backdate kanban: %v", derr)
		}
	}

	// The seeded truth rides a SECOND, COLD-pulled mirror: the backdates
	// are OLD stamps — a delta re-pull (watermark-gated) can never serve
	// them (the wire's own law: updated_at > since). A fresh store's first
	// pull is cold — it serves every row, the backdated ones included.
	mirror2, m2err := store.Open(t.TempDir() + "/mirror2.db")
	if m2err != nil {
		t.Fatalf("store.Open 2: %v", m2err)
	}
	t.Cleanup(func() { mirror2.Close() })
	engine2 := hibanasync.New(client, mirror2)
	engine2.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	if _, errs := engine2.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll 2 (the cold pull): %v", errs)
	}
	if err := engine2.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome 2: %v", err)
	}
	reg2 := New(mirror2)
	rt2, r2err := router.New(router.Options{Client: client, Local: reg2})
	if r2err != nil {
		t.Fatalf("router.New 2: %v", r2err)
	}
	localFrag2 := func() (int, string, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/notifications", nil)
		req.Header.Set("HX-Request", "true")
		rec := httptest.NewRecorder()
		rt2.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String(), rec.Header().Get("ETag")
	}
	{
		st1, live1, le := liveFrag()
		st2, local1, ge := localFrag2()
		if st1 != st2 {
			t.Errorf("seeded fragment status: live %d local %d", st1, st2)
		}
		m14Diff(t, "GET /api/notifications (seeded)", live1, local1)
		if le != ge {
			t.Errorf("seeded fragment etag: live %q local %q", le, ge)
		}
		for _, marker := range []string{"M14 overdue client task", "M14 overdue todo", "notif-group-head-urgent", "M14 Notif Client", "notif-group-head-info"} {
			if !strings.Contains(local1, marker) {
				t.Errorf("the local fragment must carry %q", marker)
			}
		}
	}

	// (3) the chrome-cache gates: the JSON arm still serves the CACHED body
	// verbatim; the fragment arm owns BEFORE the chrome lane (an
	// htmx-headed request gets the fragment, never the JSON bytes).
	{
		e, ok, gerr := mirror2.GetChrome(ctx, "notifications")
		if gerr != nil || !ok {
			t.Fatalf("the notifications cache must exist after RefreshChrome")
		}
		req := httptest.NewRequest(http.MethodGet, "/api/notifications", nil)
		rec := httptest.NewRecorder()
		rt2.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("the bare GET: %d", rec.Code)
		}
		if rec.Body.String() != e.Body {
			t.Errorf("the JSON arm must serve the cached body verbatim (the badge's surface, unchanged)\n--- CACHED %d bytes: %s\n--- SERVED %d bytes: %s",
				len(e.Body), m14Clip(e.Body), len(rec.Body.String()), m14Clip(rec.Body.String()))
		}
		var probe struct {
			Count int `json:"count"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &probe); err != nil {
			t.Errorf("the bare GET answers the cached JSON: %v", err)
		}
		// the htmx-headed request NEVER gets the JSON bytes: the fragment
		// arm owns (the pre-M14 degraded state is closed).
		st1, local1, _ := localFrag2()
		if st1 != http.StatusOK || strings.HasPrefix(strings.TrimSpace(local1), "{") {
			t.Errorf("the htmx arm must render the fragment, not the cached JSON: %d %q", st1, local1[:min(80, len(local1))])
		}
	}
}
