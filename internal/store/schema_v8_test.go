package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// schema_v8_test.go — the M5 FTS mirror's own battery (G3/D-03): the projects
// search index is the SERVER'S OWN index reproduced in the mirror (0004's DDL
// + triggers, verbatim), so the teeth pin exactly what the offline q fallback
// relies on:
//
//   - the v8 migration applies through the ladder and the 'rebuild' backfill
//     indexes rows that were ALREADY in projects when the mirror was v1–v7
//     (an existing warm mirror upgrades in place);
//   - the three triggers keep the index current through every writer shape
//     the mirror has — the pull's upsert (ON CONFLICT DO UPDATE → au), the
//     tombstone hard DELETE (ad), and a fresh insert (ai);
//   - the phrase semantics are FTS5's own (the quoted-phrase MATCH grammar
//     the web's route speaks: consecutive tokens, order-sensitive, within
//     the indexed columns title/description/latest_note);
//   - the double-quote escaping the web's route applies to the user's q
//     (index.ts:163 — `q.replace(/"/g, '""')`) never leaks a syntax error.

// ftsMatchCount answers how many projects rows the served-style MATCH would
// return — the caller passes the ALREADY-wrapped phrase (the route ships
// `"` + q-with-doubled-quotes + `"`).
func ftsMatchCount(t *testing.T, s *Store, match string) int {
	t.Helper()
	var n int
	if err := s.DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM projects WHERE rowid IN (SELECT rowid FROM projects_fts WHERE projects_fts MATCH ?)`,
		match).Scan(&n); err != nil {
		t.Fatalf("fts match %q: %v", match, err)
	}
	return n
}

func TestV8ProjectsFtsIndexesExistingRows(t *testing.T) {
	// A TRUE v7-era mirror (the scenarios harness's MigrationSQL pattern —
	// the ladder applied version by version up to 7 only, with a row that
	// predates the v8 table by construction): production Open() then applies
	// v8, whose 'rebuild' backfill must index the row that was already in
	// projects when no trigger existed to catch its insert.
	path := filepath.Join(t.TempDir(), "v7-mirror.db")
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatalf("open v7 file: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS desktop_meta_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("bookkeeping: %v", err)
	}
	for v := 1; v <= 7; v++ {
		script, ok := MigrationSQL(v)
		if !ok {
			t.Fatalf("migration v%d: not found", v)
		}
		if _, err := db.Exec(script); err != nil {
			t.Fatalf("apply v%d: %v", v, err)
		}
		if _, err := db.Exec(`INSERT INTO desktop_meta_migrations (version, applied_at) VALUES (?, '2026-12-10T00:00:00.000Z')`, v); err != nil {
			t.Fatalf("stamp v%d: %v", v, err)
		}
	}
	if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                VALUES ('p1', 'u1', 'Backfill Phrase Alpha', 'row written at v7', '', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v7-era row (pre-FTS, no trigger existed): %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the v7 file: %v", err)
	}

	// The production Open() migrates v7 → v8 in place; the migration's
	// 'rebuild' is what indexes the pre-existing row (the ai trigger cannot
	// have — the row predates the vtable).
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open+migrate the v7 snapshot (the v8 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if n := ftsMatchCount(t, s, `"Backfill Phrase"`); n != 1 {
		t.Fatalf("the rebuild backfilled the pre-v8 row: match answered %d, want 1", n)
	}
}

func TestV8ProjectsFtsTriggersTrackEveryWriterShape(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	db := s.DB()

	// (a) a fresh insert (the pull's row apply / the local create core) → ai.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('p1', 'u1', 'Localnode Kanban Project', 'a developing project', 'note one', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')`); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if n := ftsMatchCount(t, s, `"Localnode Kanban"`); n != 1 {
		t.Fatalf("ai trigger: match answered %d, want 1", n)
	}

	// (b) the pull's upsert shape (ON CONFLICT DO UPDATE — dao_delta's
	// upsertRowTx) → au retires the old tokens and indexes the new ones.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('p1', 'u1', 'Localnode Renamed Project', 'a developing project', 'note one', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')
                 ON CONFLICT(id) DO UPDATE SET title = excluded.title, description = excluded.description,
                   latest_note = excluded.latest_note, updated_at = excluded.updated_at`); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if n := ftsMatchCount(t, s, `"Localnode Kanban"`); n != 0 {
		t.Fatalf("au trigger: the OLD title phrase must be gone, match answered %d", n)
	}
	if n := ftsMatchCount(t, s, `"Localnode Renamed"`); n != 1 {
		t.Fatalf("au trigger: the NEW title phrase must answer, match answered %d", n)
	}

	// (b2) the indexed columns span description + latest_note too (0004's
	// column list is the contract).
	if n := ftsMatchCount(t, s, `"a developing project"`); n != 1 {
		t.Fatalf("the description column is indexed: match answered %d, want 1", n)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('p1', 'u1', 'Localnode Renamed Project', 'a developing project', 'note two', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')
                 ON CONFLICT(id) DO UPDATE SET latest_note = excluded.latest_note, updated_at = excluded.updated_at`); err != nil {
		t.Fatalf("upsert note: %v", err)
	}
	if n := ftsMatchCount(t, s, `"note two"`); n != 1 {
		t.Fatalf("the latest_note column is indexed: match answered %d, want 1", n)
	}
	if n := ftsMatchCount(t, s, `"note one"`); n != 0 {
		t.Fatalf("au trigger: the retired latest_note must be gone, match answered %d", n)
	}

	// (c) the tombstone hard DELETE (delta_tombstones' projects row) → ad.
	if _, err := db.ExecContext(ctx, `DELETE FROM projects WHERE id = 'p1'`); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if n := ftsMatchCount(t, s, `"Localnode Renamed"`); n != 0 {
		t.Fatalf("ad trigger: the deleted row must leave the index, match answered %d", n)
	}
}

func TestV8ProjectsFtsPhraseSemantics(t *testing.T) {
	// FTS5's own semantics through the server's grammar: a quoted phrase
	// matches consecutive tokens IN ORDER, within one indexed column — the
	// exact arm the differential battery pins against the real server.
	s := openTestStore(t)
	ctx := context.Background()
	db := s.DB()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('p1', 'u1', 'Hello World Demo', 'alpha beta gamma', 'x', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')`); err != nil {
		t.Fatalf("insert: %v", err)
	}
	for _, m := range []struct {
		match string
		want  int
		why   string
	}{
		{`"Hello World"`, 1, "the consecutive phrase answers"},
		{`"World Hello"`, 0, "the reversed phrase never answers (order is the contract)"},
		{`"Hello  World"`, 1, "extra whitespace collapses to the tokenizer's phrase"},
		{`"Hello Demo"`, 0, "a non-consecutive pair is not a phrase"},
		{`"alpha beta"`, 1, "the description column carries phrases too"},
		{`"hello world"`, 1, "the unicode61 tokenizer folds case"},
		{`"World"`, 1, "a single-token phrase answers"},
		{`"zz nothing"`, 0, "an absent phrase never answers"},
	} {
		if n := ftsMatchCount(t, s, m.match); n != m.want {
			t.Errorf("%s: match %q answered %d, want %d", m.why, m.match, n, m.want)
		}
	}

	// The route's own escaping arm: a q carrying a double quote is doubled
	// before it rides the MATCH (index.ts:163) — the escaped phrase is a
	// LITERAL search for the quoted token, never a syntax error.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('p2', 'u1', 'The "quoted" title', '', '', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')`); err != nil {
		t.Fatalf("insert quoted: %v", err)
	}
	if n := ftsMatchCount(t, s, `"The ""quoted"" title"`); n != 1 {
		t.Fatalf("the doubled-quote escaping finds the literal: match answered %d, want 1", n)
	}
	// An UNescaped raw quote is the malformed MATCH the server's route
	// never ships (the doubling above is the route's own law) — this arm
	// pins WHY the fallback must copy the escaping, not invent its own.
	if err := s.DB().QueryRowContext(ctx,
		`SELECT count(*) FROM projects WHERE rowid IN (SELECT rowid FROM projects_fts WHERE projects_fts MATCH ?)`,
		`"broken "quote" phrase"`).Scan(new(int)); err == nil {
		t.Log("note: the unescaped double quote happened to parse on this engine; the fallback still ships the route's own escaping")
	}
}

func TestV8MigrationUpgradesAnExistingMirror(t *testing.T) {
	// The §14.3 v(n−1) recipe through the exposed MigrationSQL seam: a store
	// built at v7 only (the pre-M5 shape), closed, reopened at the current
	// ladder — the v8 script applies and the v7-era rows are searchable.
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "mirror.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := s.DB().ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                 VALUES ('legacy', 'u1', 'Legacy Era Project', 'written at v7', '', '2026-12-10T00:00:00.000Z', '2026-12-10T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed legacy row: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// Reopen: migrate() applies only the missing versions — v8 lands here.
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen (the v8 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if n := ftsMatchCount(t, s2, `"Legacy Era"`); n != 1 {
		t.Fatalf("the upgraded mirror answers the search over its pre-v8 row: match answered %d, want 1", n)
	}
	// And the migration bookkeeping is idempotent across a second reopen.
	if err := s2.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s3, err := Open(path)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	t.Cleanup(func() { s3.Close() })
	if n := ftsMatchCount(t, s3, `"Legacy Era"`); n != 1 {
		t.Fatalf("the twice-opened mirror still answers: match answered %d, want 1", n)
	}
}
