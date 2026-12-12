package localapi

// difftest_calendar_tasks_test.go — THE M14 CALENDAR-TASKS BATTERY
// (decision 136's close — the second consumer): the CLIENT tasks arm in
// BOTH the month-grid read and the ICS feed, live vs local against the real
// localnode at SYNC_REF:
//
//   (1) the seeded range read — a client project's due date + two dated
//       tasks (one DONE) + a dated sadhana task + a day note, ALL on the
//       same day so the four-family item order within a day is pinned
//       (projects, tasks, sadhana, notes — calendar.ts:87-107's array);
//   (2) the ICS feed — the task events (the ▢/✓ glyphs, the "Task in:"
//       description + categories, the PROJECT-page URL — ics-export.ts's
//       own deep-link), byte-exact modulo the per-request DTSTAMP (the M7
//       normalizer law: erase the VALUE, never the PRESENCE). The appURL
//       pair: the localnode leaves APP_URL unset, so the live canonical
//       origin is hibana.ir — SetBaseURL matches it (the M7 law).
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
	"regexp"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// m14NormIcs erases the per-request DTSTAMP value (both sides stamp their
// own moment — the VALUE goes, the PRESENCE stays).
var m14NormIcs = regexp.MustCompile(`DTSTAMP:\d{8}T\d{6}Z`)

func TestM14DifferentialCalendarTasks(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M14 calendar-tasks battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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
	reg.SetBaseURL("https://hibana.ir") // the ICS's appURL: the localnode's unset APP_URL → the canonical origin
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	// the seeds: one shared day for the whole four-family set — the item
	// order within the day is the assertion's own fixture.
	day := time.Now().UTC().AddDate(0, 0, 9).Format("2006-01-02")
	var pid string
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"M14 Cal Client","type":"client","status":"planning","client_name":"LN Cal Client","due_date":"`+day+`"}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("cal client project: %v %d %s", err, resp.Status, resp.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal(resp.Body, &cr)
		pid = cr.ID
	}
	for i, body := range []string{
		`{"title":"M14 Cal open task","due_date":"` + day + `"}`,
		`{"title":"M14 Cal done task","due_date":"` + day + `"}`,
	} {
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects/"+pid+"/tasks", []byte(body))
		if err != nil || resp.Status != 201 {
			t.Fatalf("cal task %d: %v %d", i, err, resp.Status)
		}
		var cr struct {
			ID string `json:"id"`
		}
		json.Unmarshal(resp.Body, &cr)
		if i == 1 {
			presp, perr := client.RequestFresh(ctx, http.MethodPatch, "/api/tasks/"+cr.ID, []byte(`{"done":1}`))
			if perr != nil || presp.Status != 200 {
				t.Fatalf("cal task done: %v %d", perr, presp.Status)
			}
		}
	}
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":1,"title":"M14 Cal todo","due_date":"`+day+`"}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("cal todo: %v %d", err, resp.Status)
		}
	}
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M14 Cal day note","note_date":"`+day+`","sticky":false}`))
		if err != nil || resp.Status != 201 {
			t.Fatalf("cal note: %v %d", err, resp.Status)
		}
	}

	// re-pull the live truth (the seeds' stamps are fresh — the delta
	// serves them all).
	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll after seed: %v", errs)
	}

	// (1) the range read — the deep compare (the item ORDER within a day
	// rides the array compare; the byDay map keys compare unordered).
	{
		q := "?start=" + day + "&end=" + day
		live, lerr := client.RequestFresh(ctx, http.MethodGet, "/api/calendar"+q, nil)
		if lerr != nil {
			t.Fatalf("live calendar: %v", lerr)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/calendar"+q, nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != live.Status {
			t.Errorf("calendar status: live %d local %d", live.Status, rec.Code)
		}
		var lv, lc any
		if err := json.Unmarshal(live.Body, &lv); err != nil {
			t.Fatalf("live parse: %v", err)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &lc); err != nil {
			t.Fatalf("local parse: %v", err)
		}
		m14DeepEqual(t, "calendar", lv, lc)
		if !strings.Contains(rec.Body.String(), `"kind":"task"`) || !strings.Contains(rec.Body.String(), `/clients.html#task-`) {
			t.Errorf("the local calendar must carry the client-task items with the #task- deep links")
		}
		// the four-family order within the day (projects, tasks[2], sadhana,
		// notes — the tasks' internal order is created_at ASC, open first).
		var dayBody struct {
			ByDay map[string][]struct {
				Kind string `json:"kind"`
			} `json:"byDay"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &dayBody); err != nil {
			t.Fatalf("day parse: %v", err)
		}
		items := dayBody.ByDay[day]
		got := make([]string, 0, len(items))
		for _, it := range items {
			got = append(got, it.Kind)
		}
		want := "project,task,task,sadhana,note"
		if strings.Join(got, ",") != want {
			t.Errorf("the item order within the seeded day: got %v want %v", got, want)
		}
	}

	// (2) the ICS feed — byte-exact modulo the DTSTAMP.
	{
		hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
		resp, err := hc.Get(st.Base + "/api/export/calendar.ics")
		if err != nil {
			t.Fatalf("live ics: %v", err)
		}
		liveBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		req := httptest.NewRequest(http.MethodGet, "/api/export/calendar.ics", nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("local ics: %d", rec.Code)
		}
		liveN := m14NormIcs.ReplaceAllString(string(liveBytes), "DTSTAMP:X")
		localN := m14NormIcs.ReplaceAllString(rec.Body.String(), "DTSTAMP:X")
		if liveN != localN {
			off := 0
			for off < len(liveN) && off < len(localN) && liveN[off] == localN[off] {
				off++
			}
			lo := off - 150
			if lo < 0 {
				lo = 0
			}
			t.Errorf("the ICS feed must match byte-exact modulo DTSTAMP (live %d bytes / local %d bytes), first mismatch at %d:\n--- LIVE  …%s\n--- LOCAL …%s",
				len(liveN), len(localN), off,
				m14Clip(strings.ReplaceAll(liveN[lo:min(off+200, len(liveN))], "\r\n", "\\r\\n")),
				m14Clip(strings.ReplaceAll(localN[lo:min(off+200, len(localN))], "\r\n", "\\r\\n")))
		}
		for _, marker := range []string{"hibana-task-", "▢ M14 Cal open task", "✓ M14 Cal done task", "Task in: M14 Cal Client"} {
			if !strings.Contains(rec.Body.String(), marker) {
				t.Errorf("the local ICS must carry %q", marker)
			}
		}
	}
}
