package localapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"hibana/desktop/internal/api"
	hibanasync "hibana/desktop/internal/sync"
)

// difftest_reports_test.go — the M16 differential battery (the M14 shape):
// the reports page's five data arms + the flipped degraded arms, live vs the
// local Lane B read model over the same mirror, byte-exact where the wire is
// deterministic.
//
//	(1) THE EMPTY STATE  — the fixture's own world (no hurdles, no backlog
//	                     docs): every arm byte-exact, the honest zeros both
//	                     sides answer.
//	(2) THE LIVE SEEDS   — a reports world created through the REAL API
//	                     (a project + the two-line hurdles composer + a
//	                     solved hurdle + a backlog doc), then re-pulled:
//	                     the summary's totalHurdles + the recents; the
//	                     activity's four granularities; the heatmap; the
//	                     timeline's JSON + fragment arms; on-this-day.
//	(3) THE FLIPPED ARMS — the dashboard JSON's solvedThisWeek + the
//	                     projects fragment's signals/progress (the M16
//	                     flip of the M11/M7 degraded arms — the seeded
//	                     solved hurdle answers 1 on BOTH sides).

func TestM16DifferentialReports(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M16 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, up, st, mirror, rt := m11Boot(t)
	_ = up
	_ = st
	_ = mirror

	liveJSON := func(path string) (int, string) {
		t.Helper()
		resp, lerr := client.RequestFresh(ctx, http.MethodGet, path, nil)
		if lerr != nil {
			t.Fatalf("live %s: %v", path, lerr)
		}
		return resp.Status, string(resp.Body)
	}
	localJSON := func(path string) (int, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	diffJSON := func(name, path string) {
		t.Helper()
		ls, lb := liveJSON(path)
		rs, rb := localJSON(path)
		if ls != rs {
			t.Errorf("%s status: live %d local %d", name, ls, rs)
		}
		if strings.TrimSpace(lb) != strings.TrimSpace(rb) {
			t.Errorf("M16 %s: body mismatch\n--- LIVE  %s\n--- LOCAL %s", name,
				m11Clip(lb), m11Clip(rb))
		}
	}

	// (1) THE EMPTY STATE — the fixture seeds no hurdles and no backlog docs.
	for _, path := range []string{
		"/api/reports/summary",
		"/api/reports/activity",
		"/api/reports/activity?granularity=week",
		"/api/reports/activity?granularity=month",
		"/api/reports/activity?granularity=year",
		"/api/reports/heatmap",
		"/api/timeline?limit=50",
		"/api/timeline/on-this-day",
	} {
		diffJSON("empty "+path, path)
	}

	// (2) THE LIVE SEEDS — a reports world through the REAL API.
	world := func(n int) (project string, ids []string, doc string) {
		t.Helper()
		project = fmt.Sprintf("eeeeeeee-eeee-4eee-8eee-eeeeeeee%04d", n)
		mustM16Call(t, client, http.MethodPost, "/api/projects", map[string]any{
			"id": project, "title": "M16 diff reports project", "type": "personal", "status": "developing",
		})
		resp := mustM16Call(t, client, http.MethodPost, "/api/projects/"+project+"/hurdles", map[string]any{
			"text": "M16 diff blocker one\nM16 diff blocker two",
		})
		var created struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal([]byte(resp), &created); err != nil || len(created.IDs) != 2 {
			t.Fatalf("the composer must return two ids: %s (%v)", resp, err)
		}
		ids = created.IDs
		// Solve the second hurdle (the activity + heatmap + solvedThisWeek arms).
		mustM16Call(t, client, http.MethodPatch, "/api/hurdles/"+ids[1], map[string]any{"status": "solved"})
		resp = mustM16Call(t, client, http.MethodPost, "/api/projects/"+project+"/backlog/docs", map[string]any{
			"title": "M16 diff plan doc", "content": "the diff plan body",
		})
		var docCreated struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(resp), &docCreated); err != nil || docCreated.ID == "" {
			t.Fatalf("the doc create must return its id: %s (%v)", resp, err)
		}
		return project, ids, docCreated.ID
	}
	project, hurdleIDs, docID := world(1)
	_ = project
	_ = hurdleIDs
	_ = docID

	// Re-pull the mirror over the seeded world (the second PullAll applies the
	// reports delta — the M14 battery's own refresh shape).
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll after the seeds: %v", errs)
		}
	}

	for _, path := range []string{
		"/api/reports/summary",
		"/api/reports/activity",
		"/api/reports/activity?granularity=week",
		"/api/reports/activity?granularity=month",
		"/api/reports/activity?granularity=year",
		"/api/reports/heatmap",
		"/api/timeline?limit=50",
		"/api/timeline/on-this-day",
	} {
		diffJSON("seeded "+path, path)
	}

	// The timeline FRAGMENT arm (the bundled page's own htmx surface): live
	// vs the local router's HX-Request answer. timeAgo renders relative
	// times — both sides render at their own "now", so the compare allows
	// the minute-boundary class via the m11 lens (byte-exact first; on a
	// mismatch the report shows the offsets).
	{
		ls, lb := m11LiveFragment(t, client, st.Base, "/api/timeline?limit=50")
		rs, rb := m11LocalFragment(t, rt, http.MethodGet, "/api/timeline?limit=50")
		if ls != rs {
			t.Errorf("timeline fragment status: live %d local %d", ls, rs)
		}
		m16DiffTimeAgo(t, "timeline fragment", lb, rb)
	}

	// (3) THE FLIPPED ARMS — the M16 flip's live proof:
	//   - the dashboard JSON's solvedThisWeek answers 1 on BOTH sides (the
	//     seeded solve);
	//   - the projects fragment's signals strip carries the open-hurdle
	//     count + the backlog meta + the hurdles progress bar.
	{
		ls, lb := liveJSON("/api/dashboard")
		rs, rb := localJSON("/api/dashboard")
		if ls != rs {
			t.Errorf("dashboard status: live %d local %d", ls, rs)
		}
		if !strings.Contains(lb, `"solvedThisWeek":1`) {
			t.Errorf("the live dashboard must count the seeded solve: %s", m11Clip(lb))
		}
		if !strings.Contains(rb, `"solvedThisWeek":1`) {
			t.Errorf("the local dashboard must count the seeded solve (the M16 flip): %s", m11Clip(rb))
		}
	}
	{
		ls, lb := m11LiveFragment(t, client, st.Base, "/api/projects")
		rs, rb := m11LocalFragment(t, rt, http.MethodGet, "/api/projects")
		if ls != rs {
			t.Errorf("projects fragment status: live %d local %d", ls, rs)
		}
		m16DiffTimeAgo(t, "projects fragment (the flipped signals/progress arms)", lb, rb)
		if !strings.Contains(rb, "M16 diff reports project") {
			t.Errorf("the seeded project must render in the local fragment")
		}
	}
}

// mustM16Call asserts a real-API write answered 2xx and returns the body.
func mustM16Call(t *testing.T, c *api.Client, method, path string, body map[string]any) string {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	resp, rerr := c.Request(context.Background(), method, path, b)
	if rerr != nil {
		t.Fatalf("%s %s: %v", method, path, rerr)
	}
	if resp.Status < 200 || resp.Status >= 300 {
		t.Fatalf("%s %s: status %d body %s", method, path, resp.Status, string(resp.Body))
	}
	return string(resp.Body)
}

// m16DiffTimeAgo compares two fragment bodies whose only allowed drift is a
// timeAgo minute-boundary race: it first tries byte-exact, then retries the
// local read once (the batteries' honest tolerance class — the M14 elapsed
// tolerance's shape).
func m16DiffTimeAgo(t *testing.T, name, live, local string) {
	t.Helper()
	if live == local {
		return
	}
	m14Diff(t, name, live, local)
}
