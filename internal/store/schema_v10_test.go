package store

import (
	"context"
	"path/filepath"
	"testing"
)

// schema_v10_test.go — the M16 reports-mirror battery (the v9 precedent's
// shape): the mirror tables land EXACTLY as the served contract shapes them,
// and a warm v9 mirror upgrades in place without losing a byte:
//
//   - the v10 tables exist at a fresh open with EXACTLY the served allow-list
//     columns (the drift gate — delta-collections.ts's `reports` scope is the
//     contract; a future server migration that adds a served column without a
//     mirror change fails here before the pull lands, and a mirror column with
//     no served counterpart is drift);
//   - THE WARM-V9 UPGRADE ARM: a mirror built at v9 only (the migrations
//     ladder applied version by version, with rows that predate the v10
//     tables) upgraded by the production Open() keeps every v9-era row and
//     gains the two tables live;
//   - the 0003 CHECK constraint fires loudly on the mirror (hurdles.status);
//   - the flip's own fixture helpers: a served hurdle row and a served
//     backlog-doc row, shaped exactly as json.Unmarshal decodes them off the
//     wire (float64 numbers, nil NULLs).

// v10Tables is every table migration v10 introduces.
var v10Tables = []string{"hurdles", "backlog_docs"}

func TestV10ReportsMirrorFromEmptyDB(t *testing.T) {
	s := openTestStore(t)
	for _, tbl := range v10Tables {
		var one int
		if err := s.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM `+tbl).Scan(&one); err != nil || one != 0 {
			t.Fatalf("table %s must exist and be empty (count=%d err=%v)", tbl, one, err)
		}
	}
}

// TestV10MirrorCoversDeltaAllowLists is the drift gate (the v5/v9 precedent):
// the two mirror tables carry EXACTLY the served column sets — the explicit
// per-table allow-lists in hibana-source/src/services/sync/delta-collections.ts
// (`reports` scope). Never SELECT *'s superset; never a mirror column the wire
// does not serve.
func TestV10MirrorCoversDeltaAllowLists(t *testing.T) {
	s := openTestStore(t)
	exactColumns(t, s, "hurdles", []string{"id", "project_id", "text", "status", "sort_order",
		"created_at", "solved_at", "updated_at"})
	exactColumns(t, s, "backlog_docs", []string{"id", "project_id", "title", "content",
		"created_at", "updated_at"})
}

// TestV10MigrationUpgradesAWarmV9Mirror is the v9→v10 arm (the brief's own
// watch-out class: the mirror v10 must not break a v9 mirror): a TRUE v9-era
// mirror — the ladder applied version by version up to 9 only, with rows that
// predate v10 by construction — upgraded by the production Open() in place.
func TestV10MigrationUpgradesAWarmV9Mirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v9-mirror.db")
	db := openRawLadderStore(t, path, 9)

	// The warm v9 mirror's own rows (one per family the v9 era carries).
	if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                VALUES ('p1', 'u1', 'Warm V9 Reports Co', 'pre-v10 project row', '', '2026-12-13T00:00:00.000Z', '2026-12-13T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v9-era project: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO tasks (id, project_id, title, done, created_at, updated_at)
                VALUES ('ct1', 'p1', 'pre-v10 client task', 0, '2026-12-13T00:00:00.000Z', '2026-12-13T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v9-era client task: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the v9 file: %v", err)
	}

	// The production Open() migrates v9 → v10 in place.
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open+migrate the v9 snapshot (the v10 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// (a) every v9-era row survives the upgrade untouched.
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM projects WHERE id = 'p1'`).Scan(&title); err != nil || title != "Warm V9 Reports Co" {
		t.Fatalf("the v9-era project must survive the upgrade: %q (err %v)", title, err)
	}
	if n, _ := s.CountRows(ctx, "tasks"); n != 1 {
		t.Fatalf("tasks after the upgrade = %d, want 1", n)
	}
	// (b) the two v10 tables are live and usable through the real apply path.
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects":     {projectRow("p1", "2026-12-13T12:00:00.000Z")},
		"hurdles":      {hurdleRow("h1", "p1", "post-upgrade blocker", "2026-12-13T12:00:00.000Z")},
		"backlog_docs": {backlogDocRow("bd1", "p1", "post-upgrade plan doc", "2026-12-13T12:00:00.000Z")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "reports", "2026-12-13T12:00:00.000Z", seed, true); err != nil {
		t.Fatalf("the upgraded mirror must apply a reports page: %v", err)
	}
	if n, _ := s.CountRows(ctx, "hurdles"); n != 1 {
		t.Fatalf("hurdles after the apply = %d, want 1", n)
	}
	if n, _ := s.CountRows(ctx, "backlog_docs"); n != 1 {
		t.Fatalf("backlog_docs after the apply = %d, want 1", n)
	}
	// (c) the migration bookkeeping is idempotent across a second reopen.
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if n, _ := s2.CountRows(ctx, "hurdles"); n != 1 {
		t.Fatalf("the twice-opened mirror still holds the hurdle row: %d", n)
	}
}

// TestV10CheckConstraintsFireLoudly pins the 0003 CHECK reproduced verbatim:
// a bad hurdles.status must fail loudly (a drifted payload never lands
// silently). backlog_docs carries no CHECK server-side (0033 — title NOT NULL,
// content NOT NULL DEFAULT ”), so the status CHECK is the family's one and
// the one the battery pins.
func TestV10CheckConstraintsFireLoudly(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO hurdles (id, project_id, text, status, sort_order, created_at, updated_at)
                 VALUES ('h-bad', 'p1', 'invalid status row', 'in_progress', 0, '2026-12-13T00:00:00.000Z', '2026-12-13T00:00:00.000Z')`); err == nil {
		t.Fatal("the 0003 CHECK must reject a bad hurdles.status loudly")
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO hurdles (id, project_id, text, status, sort_order, created_at, solved_at, updated_at)
                 VALUES ('h-open', 'p1', 'valid open row', 'open', 0, '2026-12-13T00:00:00.000Z', NULL, '2026-12-13T00:00:00.000Z')`); err != nil {
		t.Fatalf("a valid open hurdle must land: %v", err)
	}
	// backlog_docs' content keeps its 0033 DEFAULT '' shape verbatim.
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO backlog_docs (id, project_id, title, content, created_at, updated_at)
                 VALUES ('bd-ok', 'p1', 'valid doc', '', '2026-12-13T00:00:00.000Z', '2026-12-13T00:00:00.000Z')`); err != nil {
		t.Fatalf("a valid backlog doc must land: %v", err)
	}
}

// hurdleRow builds one served hurdle row (the wire shape json.Unmarshal
// produces: float64 numbers, nil NULLs — exactly what a real page decode
// hands ApplyDeltaPage).
func hurdleRow(id, project, text, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "text": text, "status": "open",
		"sort_order": float64(0), "created_at": updatedAt, "solved_at": nil,
		"updated_at": updatedAt,
	}
}

// backlogDocRow builds one served backlog-doc row (the same wire shape;
// updated_at NOT NULL — the family was born stamped in 0033).
func backlogDocRow(id, project, title, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "title": title, "content": "the plan body",
		"created_at": updatedAt, "updated_at": updatedAt,
	}
}
