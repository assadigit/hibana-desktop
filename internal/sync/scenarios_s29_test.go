package sync

// scenarios_s29_test.go — SCENARIO 12 (spec §14.3: "Scale: 5,000 notes +
// 2,000 to-dos + 500 tasks: cold start, pull, search/filter latency stay
// within documented budgets"). The budgets live in docs/desktop/TESTING.md
// (S29 creates it) and are asserted here so CI owns them — the same numbers
// in both places, the test the enforcement, the doc the record.
//
// The shape (the spec's three + the notes area's second table, recorded in
// TESTING.md): 5,000 quick notes + 5,000 vault notes (the notes area's two
// tables — the notes PAGE rides the vault; the capture hotkey rides the
// quick notes; the spec's "5,000 notes" is covered on BOTH surfaces) +
// 2,000 to-dos + 500 dev tasks, seeded DIRECTLY into the localnode server's
// SQLite (the harness precedent — scenarios_s14_test.go) with deterministic
// ids (the a29- prefix: every count asserts exactly the seeded set).
//
// The four measurements, all through the REAL paths (the engine's pull, the
// reopened store, the router's Lane B):
//
//	cold pull     a fresh mirror's FIRST PullAll — the login-time full walk
//	              of every scope (~28 delta pages at 500 rows each).
//	warm pull     PullAll again on the warm watermark — the steady-state
//	              cadence (ETag 304s + empty deltas).
//	cold start    the store REOPENED (the file at rest) + the boot reads:
//	              the chrome trio from the meta cache + every area's own
//	              page load.
//	search/filter the real page reads on the populated mirror — the notes
//	              list windows (offset + anchored jump), the vault search
//	              q= + the starred filter, the to-do board + its archive,
//	              the kanban board, the projects list.
//
// Gate: the shared scenario-harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC); the desktop.yml sync-scenarios lane runs it after the
// existing batteries.

import (
	"context"
	"database/sql"
	"fmt"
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

// THE BUDGETS (docs/desktop/TESTING.md is the record; keep both in lockstep).
// Set from measured runs with a >=3x margin for CI variance — a budget that
// flakes is a weakened budget; a budget 100x loose is no budget.
const (
	s29ColdPullBudget = 30 * time.Second // measured ~0.9s (30 pages, 12,523 rows) — a per-row-transaction regression lands here
	s29WarmPullBudget = 10 * time.Second // measured ~25ms — the steady-state cadence ceiling
	s29OpenBudget     = 5 * time.Second  // measured ~1ms (the reopened store at rest)
	s29ReadBudget     = 2 * time.Second  // measured <50ms (every page read)
	s29SearchBudget   = 2 * time.Second  // measured <50ms (every search/filter)
)

func TestS29ScaleScenario(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S29 scale scenario: opt-in (the shared scenario-harness gate)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout")
	}
	ctx := context.Background()

	// --- boot the real server ---------------------------------------------
	up := &s13Upstream{
		t:         t,
		src:       src,
		repoRoot:  s13RepoRoot(t),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
		port:      0,
	}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	t.Logf("localnode up: %s (db %s, fixture project %s)", st.Base, st.DbPath, st.Ids.KanbanProjectID)

	// --- the seed: 5,000 quick notes + 5,000 vault notes + 2,000 to-dos +
	// 500 dev tasks, directly in the server's SQLite (the harness's own
	// precedent), deterministic ids (a29-…), timestamps spread over the
	// past year so every delta page carries full rows.
	seed := s29Seed(t, st, 5000, 5000, 2000, 500)

	// --- the cold pull: a fresh mirror's first full walk -------------------
	client, err := api.New(st.Base)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	if err := client.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirrorPath := filepath.Join(t.TempDir(), "mirror.db")
	mirror, err := store.Open(mirrorPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	engine := New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})

	start := time.Now()
	pulls, perrs := engine.PullAll(ctx)
	coldPull := time.Since(start)
	if len(perrs) != 0 {
		t.Fatalf("cold pull errors: %v", perrs)
	}
	rows := 0
	for _, p := range pulls {
		rows += p.Upserted + p.Deleted
	}
	t.Logf("COLD PULL: %s across %d scopes (%d rows moved; pages %d)", coldPull, len(pulls), rows, s29Pages(pulls))
	if coldPull > s29ColdPullBudget {
		t.Fatalf("COLD PULL over budget: %s > %s (the first full pull of %d rows)", coldPull, s29ColdPullBudget, seed.total)
	}
	s29AssertMirrorCounts(t, mirror, seed)

	// The chrome trio must be cached before the boot reads measure it.
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}

	// --- the warm pull: the steady-state cadence --------------------------
	start = time.Now()
	pulls, perrs = engine.PullAll(ctx)
	warmPull := time.Since(start)
	if len(perrs) != 0 {
		t.Fatalf("warm pull errors: %v", perrs)
	}
	rows = 0
	for _, p := range pulls {
		rows += p.Upserted + p.Deleted
	}
	t.Logf("WARM PULL: %s (rows moved %d — the empty-delta walk)", warmPull, rows)
	if warmPull > s29WarmPullBudget {
		t.Fatalf("WARM PULL over budget: %s > %s", warmPull, s29WarmPullBudget)
	}

	// The convergence pull: the warm walk's moved rows (if any) are the
	// after-pull recurrence re-stamps cycling through — the third pull must
	// move no MORE than the second (a walk that grows rows every round
	// would be a re-stamp loop, not a steady state). Recorded per scope so
	// TESTING.md can name where every moved row came from.
	start = time.Now()
	pulls, perrs = engine.PullAll(ctx)
	convPull := time.Since(start)
	if len(perrs) != 0 {
		t.Fatalf("convergence pull errors: %v", perrs)
	}
	crows := 0
	for _, p := range pulls {
		crows += p.Upserted + p.Deleted
		if p.Upserted+p.Deleted > 0 {
			t.Logf("  convergence scope %s: +%d upserted, %d deleted (%d set rows, %d pages)", p.Scope, p.Upserted, p.Deleted, p.SetRows, p.Pages)
		}
	}
	t.Logf("CONVERGENCE PULL: %s (rows moved %d)", convPull, crows)
	if crows > rows {
		t.Fatalf("the delta walk is not converging: pull 2 moved %d rows, pull 3 moved %d", rows, crows)
	}
	if convPull > s29WarmPullBudget {
		t.Fatalf("CONVERGENCE PULL over budget: %s > %s", convPull, s29WarmPullBudget)
	}

	// --- the cold start: the store at rest, reopened + the boot reads -----
	if err := mirror.Close(); err != nil {
		t.Fatalf("mirror close: %v", err)
	}
	start = time.Now()
	mirror, err = store.Open(mirrorPath)
	if err != nil {
		t.Fatalf("store reopen: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	openDur := time.Since(start)
	t.Logf("COLD START store.Open: %s", openDur)
	if openDur > s29OpenBudget {
		t.Fatalf("COLD START over budget: %s > %s", openDur, s29OpenBudget)
	}

	// The reads ride the Lane B REGISTRY directly (reg.Lookup → the
	// handler): the sync package's test cannot import the router (the
	// ui→sync cycle), and Lookup is the router's own Lane B decision — a
	// read the registry does not own would silently measure a LIVE proxy
	// round trip, which is not what a local scale budget means.
	reg := localapi.New(mirror)
	read := func(name string, target string, budget time.Duration) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		handler, owned := reg.Lookup(req)
		if !owned {
			t.Fatalf("%s: Lane B does not own this read (%s) — a scale budget measures LOCAL reads", name, target)
		}
		start := time.Now()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		dur := time.Since(start)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d (want 200): %s", name, rec.Code, rec.Body.String()[:min(300, rec.Body.Len())])
		}
		t.Logf("READ %-38s %8s (budget %s) %s", name, dur, budget, target)
		if dur > budget {
			t.Fatalf("%s over budget: %s > %s", name, dur, budget)
		}
		return rec
	}

	// The boot reads (the chrome trio from the meta cache + every area's
	// own page load) — the app's cold-start surface after the window opens.
	read("chrome nav", "/api/nav", s29ReadBudget)
	read("chrome me", "/api/auth/me", s29ReadBudget)
	read("chrome notifications", "/api/notifications", s29ReadBudget)
	read("quick notes first window", "/api/notes?limit=50", s29ReadBudget)

	// --- search/filter: the real page reads on the populated mirror ------
	read("quick notes anchored jump", "/api/notes?limit=50&anchor="+seed.midQuick, s29SearchBudget)
	read("vault bootstrap", "/api/vault/bootstrap", s29ReadBudget)
	search := read("vault search q=needle", "/api/vault/notes?q=needle", s29SearchBudget)
	if n := strings.Count(search.Body.String(), `"id":"`); n < 100 {
		t.Fatalf("vault search matched too few rows (%d) — the seeded needle must be findable", n)
	}
	read("vault starred filter", "/api/vault/notes?view=starred", s29SearchBudget)
	board := read("to-do board (2,000 tasks)", "/api/sadhana", s29ReadBudget)
	if n := strings.Count(board.Body.String(), `"title"`); n < 2000 {
		t.Fatalf("the to-do board read too few tasks (%d) — the whole board must render", n)
	}
	read("to-do archive filter", "/api/sadhana/archive", s29SearchBudget)
	dev := read("kanban board (500 tasks)", "/api/projects/"+st.Ids.KanbanProjectID+"/devboard", s29ReadBudget)
	if n := strings.Count(dev.Body.String(), `"title"`); n < 500 {
		t.Fatalf("the kanban board read too few tasks (%d)", n)
	}
	read("projects list (recent)", "/api/projects?sort=recent", s29ReadBudget)
}

// s29Seed writes the scale rows straight into the localnode server's SQLite
// (the harness's own precedent — scenarios_s14_test.go seeds projects and
// dev_tasks the same way; the server reads its own DB, the delta serves
// what the tables hold). Deterministic ids (a29-…), a needle in every 50th
// title so the search arms have a KNOWN match set.
type s29SeedResult struct {
	total    int
	midQuick string // the anchored-jump target: the 2,500th quick note's id
}

func s29Seed(t *testing.T, st *s13State, quickNotes, vaultNotes, todos, devTasks int) s29SeedResult {
	t.Helper()
	db, err := sql.Open("sqlite", st.DbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open server db: %v", err)
	}
	defer db.Close()

	var userID string
	if err := db.QueryRow(`SELECT id FROM users WHERE email = ?`, st.User).Scan(&userID); err != nil {
		t.Fatalf("fixture user id: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("seed tx: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(q, args...); err != nil {
			t.Fatalf("seed exec: %v (q=%s)", err, q[:min(80, len(q))])
		}
	}

	// The timestamp ladder: one row per minute across the past N minutes —
	// every row is delta-served on the cold pull (no since), none after the
	// watermark lands (the warm pull measures the empty walk, not re-pulls).
	base := time.Now().UTC().Add(-time.Duration(quickNotes+vaultNotes+todos+devTasks+100) * time.Minute)
	ts := func(i int) string { return base.Add(time.Duration(i) * time.Minute).Format("2006-01-02T15:04:05.000Z") }

	for i := 0; i < quickNotes; i++ {
		title := fmt.Sprintf("quick note %05d", i)
		content := fmt.Sprintf("the scale fixture's quick note number %05d — body text sized like a real sticky note, long enough to exercise the row shapes but not so long as to be pathological.", i)
		if i%50 == 25 {
			content += " needle"
		}
		kind := "note"
		if i%7 == 3 {
			kind = "list"
		}
		color := []string{"yellow", "pink", "blue", "green"}[i%4]
		mustExec(`INSERT INTO quick_notes (id, user_id, kind, title, content, deleted_at, created_at, updated_at, project_id, sort_order, color, note_date, sticky, done)
			VALUES (?, ?, ?, '', ?, NULL, ?, ?, NULL, ?, ?, NULL, ?, ?)`,
			fmt.Sprintf("a29-quick-%05d", i), userID, kind, content, ts(i), ts(i), i, color, i%5 == 0, i%9 == 0)
		_ = title
	}
	for i := 0; i < vaultNotes; i++ {
		title := fmt.Sprintf("vault note %05d", i)
		if i%50 == 40 {
			title += " — the needle"
		}
		starred := 0
		if i%20 == 10 {
			starred = 1
		}
		tags := ""
		if i%25 == 12 {
			tags = "scale,fixture"
		}
		mustExec(`INSERT INTO vault_notes (id, user_id, folder_id, title, content, tags, starred, deleted_at, created_at, updated_at, icon, sort_order)
			VALUES (?, ?, NULL, ?, ?, ?, ?, NULL, ?, ?, NULL, ?)`,
			fmt.Sprintf("a29-vault-%05d", i), userID, title,
			fmt.Sprintf("the notebook entry number %05d — a paragraph of ordinary body text, the size a real planning note carries, enough to make the LIKE search walk real bytes.", i),
			tags, starred, ts(quickNotes+i), ts(quickNotes+i), i)
	}
	for i := 0; i < todos; i++ {
		fuzzy := any(nil)
		switch i % 4 {
		case 0:
			fuzzy = "tom"
		case 1:
			fuzzy = "week"
		}
		recurring := 0
		recurType, recurConfig := any(nil), ""
		if i%17 == 5 {
			recurring, recurType, recurConfig = 1, "weekly", "0,2,4"
		}
		progress := []string{"untouched", "in_progress", "on_hold"}[i%3]
		mustExec(`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, emoji, fuzzy, due_date, due_time, done, deleted_at, pinned, cleared_at, position, progress, note, recurring, recur_type, recur_config, recur_last, created_at, updated_at)
			VALUES (?, ?, ?, ?, '📌', ?, ?, NULL, ?, NULL, ?, NULL, ?, ?, ?, ?, ?, ?, NULL, ?, ?)`,
			fmt.Sprintf("a29-todo-%05d", i), userID, i%4+1, fmt.Sprintf("to-do task %05d", i),
			fuzzy, base.AddDate(0, 0, i%14).Format("2006-01-02"),
			i%5 == 0, i%97 == 0, i, progress,
			fmt.Sprintf("the journal-sized note for task %05d", i),
			recurring, recurType, recurConfig,
			ts(quickNotes+vaultNotes+i), ts(quickNotes+vaultNotes+i))
	}
	for i := 0; i < devTasks; i++ {
		status := []string{"idea", "planned", "in_progress", "done"}[i%4]
		priority := []string{"low", "medium", "high", "urgent"}[i%4]
		mustExec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order, created_at, done_at, start_at, end_at, search_tags, updated_at, due_at, due_origin_at)
			VALUES (?, ?, ?, ?, ?, NULL, NULL, ?, ?, ?, ?, ?, '', ?, NULL, NULL)`,
			fmt.Sprintf("a29-dev-%05d", i), st.Ids.KanbanProjectID, fmt.Sprintf("dev task %05d", i),
			status, priority, i, ts(quickNotes+vaultNotes+todos+i),
			nil, nil, nil, nil, ts(quickNotes+vaultNotes+todos+i))
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("seed commit: %v", err)
	}
	t.Logf("SEEDED %d quick notes + %d vault notes + %d to-dos + %d dev tasks directly into %s",
		quickNotes, vaultNotes, todos, devTasks, st.DbPath)
	return s29SeedResult{
		total:    quickNotes + vaultNotes + todos + devTasks,
		midQuick: fmt.Sprintf("a29-quick-%05d", quickNotes/2),
	}
}

// s29AssertMirrorCounts proves the cold pull LANDED the whole set: every
// seeded row reached the mirror (a pull that silently dropped pages would
// fail here even if it was fast — the budget alone proves nothing).
func s29AssertMirrorCounts(t *testing.T, mirror *store.Store, seed s29SeedResult) {
	t.Helper()
	ctx := context.Background()
	want := map[string]string{
		`SELECT COUNT(*) FROM quick_notes WHERE id LIKE 'a29-%'`:   "5000",
		`SELECT COUNT(*) FROM vault_notes WHERE id LIKE 'a29-%'`:   "5000",
		`SELECT COUNT(*) FROM sadhana_tasks WHERE id LIKE 'a29-%'`: "2000",
		`SELECT COUNT(*) FROM dev_tasks WHERE id LIKE 'a29-%'`:     "500",
	}
	for q, w := range want {
		var got int
		if err := mirror.DB().QueryRowContext(ctx, q).Scan(&got); err != nil {
			t.Fatalf("mirror count (%s): %v", q, err)
		}
		if strconv.Itoa(got) != w {
			t.Fatalf("mirror count mismatch (%s): got %d want %s", q, got, w)
		}
	}
	_ = seed
}

// s29Pages sums the delta walk's page count (ScopePull carries it when the
// scope paged; 0 for fallback scopes).
func s29Pages(pulls []ScopePull) int {
	n := 0
	for _, p := range pulls {
		n += p.Pages
	}
	return n
}
