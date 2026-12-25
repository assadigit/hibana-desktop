package store

// checkin_v16_test.go — the P&T D1 check-in battery (the v10 reports-mirror
// precedent's shape): the column, the warm-v15 upgrade, the write core's own
// law (ONLY the stamp moves — updated_at stays untouched, the outbox op
// queues, the foreign id 404s), and the project_checkins whole set's
// monotonic applier (the NEWEST stamp wins; a staler served row never resets
// the reminder; a NULL never clears a local truth).

import (
	"context"
	"path/filepath"
	"testing"
)

func v16CheckinStamp(s string) *string { return &s }

func TestV16CheckinColumnFromEmptyDB(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	// The column exists, nullable, no default (the server's 0079 verbatim).
	var dflt, notnull interface{}
	if err := s.db.QueryRowContext(ctx,
		`SELECT dflt_value, "notnull" FROM pragma_table_info('projects') WHERE name = 'last_checked_at'`).
		Scan(&dflt, &notnull); err != nil {
		t.Fatalf("projects.last_checked_at must exist after the v16 migration: %v", err)
	}
	if dflt != nil {
		t.Fatalf("projects.last_checked_at must carry no default (got %v)", dflt)
	}
}

func TestV16WarmV15MirrorUpgradesInPlace(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")
	// Build at v15 ONLY: apply the ladder version by version, stopping
	// before v16 — the production Open() then upgrades the rest of the way.
	s15, err := Open(path)
	if err != nil {
		t.Fatalf("open v15: %v", err)
	}
	if _, err := s15.db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      progress_percent, archived_state, client_name, due_date, reminders_enabled, folder_id, logo_path,
	      created_at, updated_at, deleted_at, pinned_at, cover_shot_id)
	      VALUES ('p-legacy','u-1','Legacy','d','personal','operational',0,'',NULL,NULL,NULL,NULL,0,NULL,NULL,
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z',NULL,NULL,NULL)`); err != nil {
		t.Fatalf("seed v15 row: %v", err)
	}
	s15.Close()

	s, err := Open(path) // the production reopen runs the v16 ALTER
	if err != nil {
		t.Fatalf("reopen/upgrade: %v", err)
	}
	defer s.Close()
	var stamp *string
	if err := s.db.QueryRowContext(ctx,
		`SELECT last_checked_at FROM projects WHERE id = 'p-legacy'`).Scan(&stamp); err != nil {
		t.Fatalf("the warm v15 row must survive the v16 upgrade: %v", err)
	}
	if stamp != nil {
		t.Fatalf("the legacy row's stamp must read NULL (never opened), got %q", *stamp)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE id = 'p-legacy'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the v15 row must still exist (n=%d err=%v)", n, err)
	}
}

func TestProjectCheckInWriteCore(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if err := s.SetMirrorUserID(ctx, "u-1"); err != nil {
		t.Fatalf("identity: %v", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      progress_percent, archived_state, client_name, due_date, reminders_enabled, folder_id, logo_path,
	      created_at, updated_at, deleted_at, pinned_at, cover_shot_id)
	      VALUES ('p1','u-1','Board One','d','personal','developing',0,'',NULL,NULL,NULL,NULL,0,NULL,NULL,
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z',NULL,NULL,NULL)`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// (1) the foreign/missing id answers not_found — never a silent stamp.
	code, _, err := s.ProjectCheckIn(ctx, "u-1", "p-missing", "2026-12-25T00:00:00.000Z")
	if err != nil || code != WriteNotFound {
		t.Fatalf("missing project: code=%v err=%v (want not_found)", code, err)
	}

	// (2) the owned id: ONLY last_checked_at moves — updated_at must stay
	// byte-identical (a check-in is not a content change: the recents/
	// activity ordering + the sync content delta never move).
	now := "2026-12-25T10:00:00.000Z"
	code, stamp, err := s.ProjectCheckIn(ctx, "u-1", "p1", now)
	if err != nil || code != WriteOK {
		t.Fatalf("check-in: code=%v err=%v", code, err)
	}
	if stamp != now {
		t.Fatalf("the stamp answers for the response shape (got %q want %q)", stamp, now)
	}
	var gotStamp, gotUpdated string
	if err := s.db.QueryRowContext(ctx,
		`SELECT last_checked_at, updated_at FROM projects WHERE id = 'p1'`).Scan(&gotStamp, &gotUpdated); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if gotStamp != now {
		t.Fatalf("last_checked_at = %q want %q", gotStamp, now)
	}
	if gotUpdated != "2026-01-02T00:00:00.000Z" {
		t.Fatalf("updated_at must stay untouched (got %q)", gotUpdated)
	}

	// (3) the outbox op queues: entity project.checkin, entity_id the project,
	// the POST the drain ships to the server's own route.
	rows, err := s.db.QueryContext(ctx,
		`SELECT op, entity, entity_id FROM outbox WHERE entity = 'project.checkin'`)
	if err != nil {
		t.Fatalf("read outbox: %v", err)
	}
	defer rows.Close()
	var ops int
	for rows.Next() {
		var op, entity, entityID string
		if err := rows.Scan(&op, &entity, &entityID); err != nil {
			t.Fatalf("scan outbox: %v", err)
		}
		ops++
		if op != "POST" || entity != "project.checkin" || entityID != "p1" {
			t.Fatalf("op = %q %q %q (want POST project.checkin p1)", op, entity, entityID)
		}
	}
	if ops != 1 {
		t.Fatalf("exactly one queued op (got %d)", ops)
	}
}

func TestProjectCheckinsWholeSetApplier(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if err := s.SetMirrorUserID(ctx, "u-1"); err != nil {
		t.Fatalf("identity: %v", err)
	}
	// A fresh project row through the DELTA path (the served shape carries
	// the stamp — the v16 field list).
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-01T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"projects": {projectRow("p1", "2026-01-02T00:00:00.000Z")},
		},
	}, true); err != nil {
		t.Fatalf("seed projects page: %v", err)
	}

	read := func() string {
		var stamp *string
		if err := s.db.QueryRowContext(ctx,
			`SELECT last_checked_at FROM projects WHERE id = 'p1'`).Scan(&stamp); err != nil {
			t.Fatalf("read stamp: %v", err)
		}
		if stamp == nil {
			return ""
		}
		return *stamp
	}
	if got := read(); got != "" {
		t.Fatalf("the seeded row must carry no stamp (got %q)", got)
	}

	// (1) a served stamp lands (the convergence channel for web-side opens).
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-02T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"project_checkins": {
				{"id": "p1", "last_checked_at": "2026-12-20T00:00:00.000Z"},
			},
		},
	}, true); err != nil {
		t.Fatalf("apply checkins page: %v", err)
	}
	if got := read(); got != "2026-12-20T00:00:00.000Z" {
		t.Fatalf("the served stamp must land (got %q)", got)
	}

	// (2) a STALER served stamp never resets the reminder (the monotonic law).
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-03T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"project_checkins": {
				{"id": "p1", "last_checked_at": "2026-12-01T00:00:00.000Z"},
			},
		},
	}, true); err != nil {
		t.Fatalf("apply staler page: %v", err)
	}
	if got := read(); got != "2026-12-20T00:00:00.000Z" {
		t.Fatalf("a staler served stamp must not clobber (got %q)", got)
	}

	// (3) a served NULL never clears a local truth (the server never
	// un-checks a project).
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-04T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"project_checkins": {
				{"id": "p1", "last_checked_at": nil},
			},
		},
	}, true); err != nil {
		t.Fatalf("apply null page: %v", err)
	}
	if got := read(); got != "2026-12-20T00:00:00.000Z" {
		t.Fatalf("a served NULL must not clear the local stamp (got %q)", got)
	}

	// (4) a NEWER served stamp lands over the local one (the drain's own
	// convergence: the server's re-stamp is the newest fact).
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-05T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"project_checkins": {
				{"id": "p1", "last_checked_at": "2026-12-26T00:00:00.000Z"},
			},
		},
	}, true); err != nil {
		t.Fatalf("apply newer page: %v", err)
	}
	if got := read(); got != "2026-12-26T00:00:00.000Z" {
		t.Fatalf("the newer served stamp must land (got %q)", got)
	}

	// (5) the §8.4 guard holds through the DELTA row too: a queued local
	// check-in (the write core) keeps the whole projects row LOCAL — the
	// served delta row for the same id is skipped until the op drains.
	if _, err := s.db.ExecContext(ctx, `DELETE FROM outbox`); err != nil {
		t.Fatalf("clear outbox: %v", err)
	}
	local := "2026-12-27T00:00:00.000Z"
	if code, _, err := s.ProjectCheckIn(ctx, "u1", "p1", local); err != nil || code != WriteOK {
		t.Fatalf("local check-in: code=%v err=%v", code, err)
	}
	if _, err := s.ApplyDeltaPage(ctx, "projects", "2026-01-06T00:00:00.000Z", DeltaPage{
		Upserts: map[string][]map[string]any{
			"projects": {projectRow("p1", "2026-01-07T00:00:00.000Z")},
		},
	}, true); err != nil {
		t.Fatalf("apply dirty-row page: %v", err)
	}
	if got := read(); got != local {
		t.Fatalf("the queued op's local stamp must stand until the drain (got %q want %q)", got, local)
	}
}

func TestUpsertProjectCheckinMonotonic(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seed := func() {
		if err := s.UpsertProject(ctx, Project{
			ID: "p1", UserID: "u-1", Title: "Board One", Type: "personal", Status: "developing",
			CreatedAt: "2026-01-01T00:00:00.000Z", UpdatedAt: "2026-01-02T00:00:00.000Z",
			LastCheckedAt: v16CheckinStamp("2026-12-20T00:00:00.000Z"),
		}); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seed()
	// A staler full-row upsert (the v1 list path) never clobbers the newer
	// local stamp — the whole-set applier's law, held by UpsertProject's own
	// guarded second statement.
	if err := s.UpsertProject(ctx, Project{
		ID: "p1", UserID: "u-1", Title: "Board One edited", Type: "personal", Status: "operational",
		CreatedAt: "2026-01-01T00:00:00.000Z", UpdatedAt: "2026-01-03T00:00:00.000Z",
		LastCheckedAt: v16CheckinStamp("2026-12-01T00:00:00.000Z"),
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	var stamp string
	if err := s.db.QueryRowContext(ctx,
		`SELECT last_checked_at FROM projects WHERE id = 'p1'`).Scan(&stamp); err != nil {
		t.Fatalf("read: %v", err)
	}
	if stamp != "2026-12-20T00:00:00.000Z" {
		t.Fatalf("the newer local stamp must stand (got %q)", stamp)
	}
	var title string
	if err := s.db.QueryRowContext(ctx,
		`SELECT title FROM projects WHERE id = 'p1'`).Scan(&title); err != nil || title != "Board One edited" {
		t.Fatalf("the row's OTHER fields must still update (title=%q err=%v)", title, err)
	}
	// A nil-stamp row never writes a stamp at all (the board header era).
	if err := s.UpsertProject(ctx, Project{
		ID: "p2", UserID: "u-1", Title: "Board Two", Type: "personal", Status: "planning",
		CreatedAt: "2026-01-01T00:00:00.000Z", UpdatedAt: "2026-01-02T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("upsert p2: %v", err)
	}
	var p2 *string
	if err := s.db.QueryRowContext(ctx,
		`SELECT last_checked_at FROM projects WHERE id = 'p2'`).Scan(&p2); err != nil || p2 != nil {
		t.Fatalf("p2 must carry no stamp (got %v err %v)", p2, err)
	}
}
