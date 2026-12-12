package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// schema_v9_test.go — the M13 clients-mirror battery (the S12 shape's store
// half): the mirror tables land EXACTLY as the served contract shapes them,
// and a warm v8 mirror upgrades in place without losing a byte:
//
//   - the v9 tables exist at a fresh open with EXACTLY the served allow-list
//     columns (the drift gate — delta-collections.ts is the contract; a
//     future server migration that adds a served column without a mirror
//     change fails here before the pull lands, and a mirror column with no
//     served counterpart is drift);
//   - THE WARM-V8 UPGRADE ARM: a mirror built at v8 only (the migrations
//     ladder applied version by version, with rows that predate the v9
//     tables) upgraded by the production Open() keeps every v8-era row —
//     projects, dev_tasks, the FTS index — and gains the two tables live;
//   - the 0006 CHECK constraints fire loudly on the mirror (payments.status);
//   - the flip's own fixture helpers: a served client-task row and a served
//     payment row, shaped exactly as json.Unmarshal decodes them off the
//     wire (float64 numbers, nil NULLs).

// v9Tables is every table migration v9 introduces.
var v9Tables = []string{"tasks", "payments"}

func TestV9ClientsMirrorFromEmptyDB(t *testing.T) {
	s := openTestStore(t)
	for _, tbl := range v9Tables {
		var one int
		if err := s.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM `+tbl).Scan(&one); err != nil || one != 0 {
			t.Fatalf("table %s must exist and be empty (count=%d err=%v)", tbl, one, err)
		}
	}
}

// TestV9MirrorCoversDeltaAllowLists is the drift gate (the v5 precedent,
// TestV5MirrorCoversDeltaAllowLists): the two mirror tables carry EXACTLY the
// served column sets — the explicit per-table allow-lists in
// hibana-source/src/services/sync/delta-collections.ts (`clients` scope).
// Never SELECT *'s superset; never a mirror column the wire does not serve.
func TestV9MirrorCoversDeltaAllowLists(t *testing.T) {
	s := openTestStore(t)
	exactColumns(t, s, "tasks", []string{"id", "project_id", "title", "done", "due_date",
		"created_at", "completed_at", "updated_at"})
	exactColumns(t, s, "payments", []string{"id", "project_id", "label", "amount", "currency",
		"status", "paid_at", "created_at", "updated_at"})
}

// TestV9MigrationUpgradesAWarmV8Mirror is the v8→v9 arm (the brief's own
// watch-out (d): the mirror v9 must not break a v8 mirror): a TRUE v8-era
// mirror — the ladder applied version by version up to 8 only, with rows that
// predate v9 by construction — upgraded by the production Open() in place.
func TestV9MigrationUpgradesAWarmV8Mirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v8-mirror.db")
	db := openRawLadderStore(t, path, 8)

	// The warm v8 mirror's own rows (one per family the v8 era carries).
	if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                VALUES ('p1', 'u1', 'Warm V8 Client Co', 'pre-v9 project row', '', '2026-12-12T00:00:00.000Z', '2026-12-12T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v8-era project: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, sort_order, created_at, search_tags)
                VALUES ('dt1', 'p1', 'pre-v9 dev task', 'idea', 'medium', 0, '2026-12-12T00:00:00.000Z', '')`); err != nil {
		t.Fatalf("seed the v8-era dev task: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the v8 file: %v", err)
	}

	// The production Open() migrates v8 → v9 in place.
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open+migrate the v8 snapshot (the v9 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// (a) every v8-era row survives the upgrade untouched.
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM projects WHERE id = 'p1'`).Scan(&title); err != nil || title != "Warm V8 Client Co" {
		t.Fatalf("the v8-era project must survive the upgrade: %q (err %v)", title, err)
	}
	if n, _ := s.CountRows(ctx, "dev_tasks"); n != 1 {
		t.Fatalf("dev_tasks after the upgrade = %d, want 1", n)
	}
	// (b) the v8 FTS keeps answering over the surviving rows.
	if n := ftsMatchCount(t, s, `"Warm V8"`); n != 1 {
		t.Fatalf("the upgraded mirror's FTS must keep answering: match answered %d, want 1", n)
	}
	// (c) the two v9 tables are live and usable through the real apply path.
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("p1", "2026-12-12T12:00:00.000Z")},
		"tasks":    {clientTaskRow("ct1", "p1", "post-upgrade client task", "2026-12-12T12:00:00.000Z")},
		"payments": {clientPaymentRow("cp1", "p1", "post-upgrade invoice", "2026-12-12T12:00:00.000Z")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "clients", "2026-12-12T12:00:00.000Z", seed, true); err != nil {
		t.Fatalf("the upgraded mirror must apply a clients page: %v", err)
	}
	if n, _ := s.CountRows(ctx, "tasks"); n != 1 {
		t.Fatalf("tasks after the apply = %d, want 1", n)
	}
	if n, _ := s.CountRows(ctx, "payments"); n != 1 {
		t.Fatalf("payments after the apply = %d, want 1", n)
	}
	// (d) the migration bookkeeping is idempotent across a second reopen.
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if n, _ := s2.CountRows(ctx, "tasks"); n != 1 {
		t.Fatalf("the twice-opened mirror still holds the client row: %d", n)
	}
}

// TestV9CheckConstraintsFireLoudly pins the 0006 CHECK reproduced verbatim:
// a bad payments.status must fail loudly (a drifted payload never lands
// silently). The status CHECK is the family's only one (amount is REAL
// NOT NULL DEFAULT 0 with no CHECK server-side), so it is the one the
// battery pins — plus the tasks.done 0/1 SQLite-boolean round-trip.
func TestV9CheckConstraintsFireLoudly(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO payments (id, project_id, label, amount, currency, status, created_at, updated_at)
                 VALUES ('pay-bad', 'p1', 'invalid status row', 10, 'USD', 'partially_paid', '2026-12-12T00:00:00.000Z', '2026-12-12T00:00:00.000Z')`); err == nil {
		t.Fatal("the 0006 CHECK must reject a bad payments.status loudly")
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO payments (id, project_id, label, amount, currency, status, created_at, updated_at)
                 VALUES ('pay-ok', 'p1', 'valid row', 10, 'USD', 'paid', '2026-12-12T00:00:00.000Z', '2026-12-12T00:00:00.000Z')`); err != nil {
		t.Fatalf("a valid payment must land: %v", err)
	}
	// tasks.done keeps its 0/1 SQLite-boolean shape (0006 verbatim).
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO tasks (id, project_id, title, done, created_at, updated_at)
                 VALUES ('task-ok', 'p1', 'valid task', 1, '2026-12-12T00:00:00.000Z', '2026-12-12T00:00:00.000Z')`); err != nil {
		t.Fatalf("a valid task must land: %v", err)
	}
	var done int
	if err := s.db.QueryRowContext(ctx, `SELECT done FROM tasks WHERE id = 'task-ok'`).Scan(&done); err != nil || done != 1 {
		t.Fatalf("tasks.done round-trips as 0/1: %d (err %v)", done, err)
	}
}

// openRawLadderStore builds a TRUE v(n)-era mirror file: the migrations
// ladder applied version by version up to `through` only, each stamped in
// the bookkeeping table exactly the production runner stamps it (the
// schema_v8_test precedent, generalized). The file is returned OPEN so the
// caller seeds its era's rows before the production Open() performs the
// upgrade.
func openRawLadderStore(t *testing.T, path string, through int) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatalf("open raw ladder file: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS desktop_meta_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("bookkeeping: %v", err)
	}
	for v := 1; v <= through; v++ {
		script, ok := MigrationSQL(v)
		if !ok {
			t.Fatalf("migration v%d: not found", v)
		}
		if _, err := db.Exec(script); err != nil {
			t.Fatalf("apply v%d: %v", v, err)
		}
		if _, err := db.Exec(`INSERT INTO desktop_meta_migrations (version, applied_at) VALUES (?, '2026-12-12T00:00:00.000Z')`, v); err != nil {
			t.Fatalf("stamp v%d: %v", v, err)
		}
	}
	return db
}

// clientTaskRow builds one served client-task row (the wire shape
// json.Unmarshal produces: float64 numbers, nil NULLs — exactly what a real
// page decode hands ApplyDeltaPage).
func clientTaskRow(id, project, title, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "title": title, "done": float64(0),
		"due_date": nil, "created_at": updatedAt, "completed_at": nil, "updated_at": updatedAt,
	}
}

// clientPaymentRow builds one served payment row (the same wire shape).
func clientPaymentRow(id, project, label, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "label": label, "amount": float64(250),
		"currency": "USD", "status": "pending", "paid_at": nil,
		"created_at": updatedAt, "updated_at": updatedAt,
	}
}
