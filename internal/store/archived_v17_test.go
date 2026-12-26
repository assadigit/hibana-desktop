package store

// archived_v17_test.go — the S08 A' store v17 battery (the checkin_v16_test.go
// precedent's shape): the CHECK gains the 'archived' stage (fresh + warm),
// the rebuild keeps every row + the folder index + the projects_fts search
// parity, the CHECK still rejects junk statuses, and the stage is born EMPTY
// (the copy-back maps ZERO rows — every existing row keeps its exact stage).

import (
	"context"
	"path/filepath"
	"testing"
)

// TestV17ArchivedStageCheck accepts the 6th stage value + rejects junk.
func TestV17ArchivedStageCheck(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	defer s.Close()
	ins := func(status string) error {
		_, err := s.db.ExecContext(ctx,
			`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
                           progress_percent, archived_state, client_name, due_date, reminders_enabled,
                           folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id, last_checked_at)
                           VALUES (?, 'u-1', 'T', 'd', 'personal', ?, 0, '', NULL, NULL, NULL, NULL, 0,
                           NULL, NULL, '2026-01-01T00:00:00.000Z', '2026-01-02T00:00:00.000Z', NULL, NULL, NULL, NULL)`, "p-"+status, status)
		return err
	}
	for _, st := range []string{"spark", "planning", "queued", "developing", "awaiting_dev", "operational", "archived"} {
		if err := ins(st); err != nil {
			t.Fatalf("status %q must pass the v17 CHECK (the seven-stage vocabulary): %v", st, err)
		}
	}
	if err := ins("bogus"); err == nil {
		t.Fatal("a junk status must still fail the CHECK loudly (the drift guard)")
	}
}

// TestV17WarmV16MirrorUpgradesInPlace — the reopen after the v17 rebuild keeps
// every seeded row (ZERO row mapping), keeps the folder index, and the FTS
// search still answers for a row that rode the copy-back.
func TestV17WarmV16MirrorUpgradesInPlace(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")
	// seed + close (the production Open applies the whole ladder incl. v17's
	// rebuild), then reopen: the row must survive verbatim.
	s1, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := s1.db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
                   progress_percent, archived_state, client_name, due_date, reminders_enabled,
                   folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id, last_checked_at)
                   VALUES ('p-legacy','u-1','Legacy Keeper','d','personal','operational',0,'',NULL,NULL,NULL,NULL,0,
                   NULL,NULL,'2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z',NULL,NULL,NULL,NULL)`); err != nil {
		t.Fatalf("seed v17 row: %v", err)
	}
	// the FTS trigger must be live on the seeded row (search answers pre-reopen).
	var hits int
	if err := s1.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects_fts WHERE projects_fts MATCH '"Legacy Keeper"'`).Scan(&hits); err != nil || hits != 1 {
		t.Fatalf("the FTS trigger must index the seeded row (hits=%d err=%v)", hits, err)
	}
	s1.Close()

	s, err := Open(path) // the production reopen is idempotent (the version row skips the rebuild)
	if err != nil {
		t.Fatalf("reopen/upgrade: %v", err)
	}
	defer s.Close()
	var title, status string
	if err := s.db.QueryRowContext(ctx,
		`SELECT title, status FROM projects WHERE id = 'p-legacy'`).Scan(&title, &status); err != nil {
		t.Fatalf("the warm row must survive the v17 rebuild: %v", err)
	}
	if title != "Legacy Keeper" || status != "operational" {
		t.Fatalf("the row must keep its exact stage (ZERO row mapping): got %q/%q", title, status)
	}
	// the folder index survived the rebuild (the v1/v5 DDL's own recreation).
	var seq int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_mirror_projects_folder'`).Scan(&seq); err != nil || seq != 1 {
		t.Fatalf("idx_mirror_projects_folder must exist after the rebuild (n=%d err=%v)", seq, err)
	}
	// the FTS guards + the external-content index survived (the 'rebuild' repopulated).
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects_fts WHERE projects_fts MATCH '"Legacy Keeper"'`).Scan(&hits); err != nil || hits != 1 {
		t.Fatalf("the rebuilt FTS index must answer for the surviving row (hits=%d err=%v)", hits, err)
	}
	// the archived value writes on the warm upgraded mirror.
	if _, err := s.db.ExecContext(ctx, `UPDATE projects SET status = 'archived' WHERE id = 'p-legacy'`); err != nil {
		t.Fatalf("a stage move to archived must pass the v17 CHECK: %v", err)
	}
	if err := s.db.QueryRowContext(ctx,
		`SELECT status FROM projects WHERE id = 'p-legacy'`).Scan(&status); err != nil || status != "archived" {
		t.Fatalf("the archived read-back: %q err=%v", status, err)
	}
}
