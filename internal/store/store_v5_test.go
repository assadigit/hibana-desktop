package store

// The mirror schema v5 tests (spec §15A row S12, §8.1): the schema from an
// empty DB, THE v4→v5 UPGRADE FROM A REAL v4 SNAPSHOT (real users hold v4
// mirror.db files — never break an existing Kanban mirror), the v5 DAOs'
// round-trips, the CHECK constraints firing loudly, and the delta column
// allow-lists (the mirror must be able to receive every column
// /api/sync/changes serves — hibana-source src/services/sync/delta-collections.ts
// is the contract).

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sort"
	"testing"
)

// v5Tables is every table migration v5 introduces (plus the v5-touched
// outbox), for the existence/column checks.
var v5Tables = []string{
	"sadhana_tasks", "sadhana_tags", "sadhana_updates", "sadhana_recur_history",
	"sadhana_quadrant_names", "sync_state_markers", "quick_notes", "note_folders",
	"vault_notes", "spark_folders", "conflicts", "media_cache", "sync_state",
	"outbox",
}

// tableColumns returns the table's column names in DDL order.
func tableColumns(t *testing.T, s *Store, table string) []string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), `PRAGMA table_info(`+table+`)`)
	if err != nil {
		t.Fatalf("table_info(%s): %v", table, err)
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info(%s): %v", table, err)
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table_info(%s) rows: %v", table, err)
	}
	if len(cols) == 0 {
		t.Fatalf("table %s does not exist", table)
	}
	return cols
}

// hasColumns asserts the table carries at least the wanted columns.
func hasColumns(t *testing.T, s *Store, table string, want []string) {
	t.Helper()
	got := tableColumns(t, s, table)
	set := make(map[string]bool, len(got))
	for _, c := range got {
		set[c] = true
	}
	for _, w := range want {
		if !set[w] {
			t.Fatalf("table %s missing column %q (has %v)", table, w, got)
		}
	}
}

// exactColumns asserts the table's column set is EXACTLY want (order-insensitive).
func exactColumns(t *testing.T, s *Store, table string, want []string) {
	t.Helper()
	got := tableColumns(t, s, table)
	gs := append([]string(nil), got...)
	sort.Strings(gs)
	ws := append([]string(nil), want...)
	sort.Strings(ws)
	if fmt.Sprint(gs) != fmt.Sprint(ws) {
		t.Fatalf("table %s columns = %v\nwant exactly %v\n(diff = the delta allow-list in hibana-source/src/services/sync/delta-collections.ts — a server migration changed a mirrored table and the mirror must follow before the pull lands)", table, got, want)
	}
}

// 1. The v5 schema from an empty DB: every table exists with the spec §8.1
// columns, the outbox is the v2 shape, and a reopen applies nothing.
func TestMirrorV5SchemaFromEmptyDB(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open fresh: %v", err)
	}
	defer s.Close() //nolint:errcheck // test teardown

	for _, tbl := range v5Tables {
		_ = tableColumns(t, s, tbl) // existence — exactColumns below carry the shapes
	}

	// The spec §8.1 outbox v2 column set, exactly.
	exactColumns(t, s, "outbox", []string{
		"seq", "entity", "op", "entity_id", "client_id", "payload",
		"base_updated_at", "attempts", "last_error", "created_at", "state",
	})
	// The local-only tables' shapes.
	exactColumns(t, s, "conflicts", []string{
		"id", "entity", "entity_id", "reason", "local_payload", "base_updated_at",
		"detected_at", "resolved_at", "resolution",
	})
	exactColumns(t, s, "media_cache", []string{"key", "path", "bytes", "mime_type", "last_used_at"})
	exactColumns(t, s, "sync_state", []string{"scope", "cursor", "last_server_time", "last_etag", "last_success_at"})
	exactColumns(t, s, "sync_state_markers", []string{"marker", "updated_at", "quadrant_order"})
	// v6: the project_tags home (SYNC.md §2's kanban whole-table family).
	exactColumns(t, s, "project_tags", []string{"project_id", "tag_id"})

	// v4's tables are untouched by v5 (keep every existing mirror table).
	for _, tbl := range []string{
		"projects", "dev_tasks", "sprints", "strategies", "categories", "tags",
		"dev_task_tags", "dev_task_deps", "project_categories", "project_archives",
		"screenshots", "outbox", "meta", "local_grace_tasks",
	} {
		_ = tableColumns(t, s, tbl)
	}

	// The bookkeeping says exactly the applied versions.
	var versions []int
	rows, err := s.db.QueryContext(ctx, `SELECT version FROM desktop_meta_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("read bookkeeping: %v", err)
	}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			t.Fatalf("scan version: %v", err)
		}
		versions = append(versions, v)
	}
	rows.Close()
	if fmt.Sprint(versions) != fmt.Sprint([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}) {
		t.Fatalf("applied versions = %v, want [1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18] (v7 = the S25 media_queue table; v8 = the M5 projects_fts mirror; v9 = the M13 clients-mirror tables; v10 = the M16 reports-mirror tables; v11 = the M17 canvas-mirror table; v12 = the M22 detail-mirror tables; v13 = the M22b media-queue logo kind; v14 = the M25b media-queue avatar kind; v15 = the M26/M27 search FTS family; v16 = the P&T D1 projects.last_checked_at; v17 = the S08 A' archived-stage CHECK; v18 = the twin port's scratch_papers + link_dumps tables — the recorded ladder-growth class)", versions)
	}
}

// 2. THE v4→v5 UPGRADE FROM A REAL v4 SNAPSHOT — the exit check: a real v4
// mirror.db (the exact DDL every shipped Kanban mirror carries, applied by
// the same runner, filled through the v4-era write paths) upgrades in place
// and keeps ALL Kanban data, carrying every queued v1 outbox row into the v2
// shape.
func TestUpgradeV4SnapshotKeepsAllKanbanData(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")

	// ---- Build the REAL v4 snapshot --------------------------------------
	s4 := openV4Snapshot(t, path)

	const pid = "p-v4"
	p, tasks, sprints, cats, tags, taskTags, projCats, deps := boardFixture(pid)
	// Widen the fixture: a folder-bearing, pinned project with a cover shot.
	p.FolderID = ptr("sf-legacy")
	p.PinnedAt = ptr("2026-11-01T00:00:00.000Z")
	p.CoverShotID = ptr("shot-cover")
	p.Description = "v4 era description"
	if err := s4.ReplaceBoard(ctx, pid, p, tasks, sprints, cats, tags, taskTags, projCats, deps, []Strategy{{
		ID: "g1", ProjectID: pid, Name: "Ship it", Description: "v4 strategy",
		Priority: "high", Status: "active", Emoji: ptr("⚑"), SortOrder: 0,
		CreatedAt: "2026-10-20T00:00:00.000Z", UpdatedAt: ptr("2026-10-21T00:00:00.000Z"),
	}}); err != nil {
		t.Fatalf("v4 ReplaceBoard: %v", err)
	}
	if err := s4.UpsertArchives(ctx, pid, []Archive{{
		ID: "arc-1", ProjectID: pid, Title: "Done thing", Status: "done", Priority: "low",
		OriginalCreatedAt: "2026-10-01T00:00:00.000Z", ArchivedAt: "2026-10-02T00:00:00.000Z",
		Tags: "[]", SprintName: ptr("Sprint one"),
	}}); err != nil {
		t.Fatalf("v4 UpsertArchives: %v", err)
	}
	if err := s4.UpsertScreenshot(ctx, ctx_shot()); err != nil {
		t.Fatalf("v4 UpsertScreenshot: %v", err)
	}
	if err := s4.SetMeta(ctx, "etag:projects", "W/\"v4tag\""); err != nil {
		t.Fatalf("v4 SetMeta: %v", err)
	}
	if err := s4.SetMeta(ctx, "theme", "dark"); err != nil {
		t.Fatalf("v4 SetMeta theme: %v", err)
	}
	// A deletion-shadow row (the v4 grace machinery).
	if _, err := s4.db.ExecContext(ctx,
		`INSERT INTO local_grace_tasks (id, project_id, title, seen_missing_at) VALUES ('t-gone', ?, 'vanished', '2026-11-20T00:00:00.000Z')`, pid); err != nil {
		t.Fatalf("v4 grace row: %v", err)
	}
	// Three queued v1 outbox rows — the v1 column set, written exactly the way
	// the v4-era Enqueue wrote them (op, entity, id, payload, idempotency_key,
	// created_at, attempts, last_error). RECON §1.4 says real mirrors never
	// filled the outbox; this test proves the migration is safe even if one did.
	v1Outbox := []struct {
		op, entity, id, payload, key, created, lastErr string
		attempts                                       int
	}{
		{"POST", "devtask.create", "t-new", `{"title":"x"}`, "cid-1", "2026-11-01T10:00:00.000Z", "", 0},
		{"PATCH", "devtask.patch", "t-a", `{"title":"y"}`, "", "2026-11-01T11:00:00.000Z", "503 upstream", 2},
		{"DELETE", "project.delete", "p-old", "", "", "2026-11-01T12:00:00.000Z", "", 1},
	}
	for _, r := range v1Outbox {
		var keyPtr, errPtr any
		if r.key != "" {
			keyPtr = r.key
		}
		if r.lastErr != "" {
			errPtr = r.lastErr
		}
		if _, err := s4.db.ExecContext(ctx,
			`INSERT INTO outbox (op, entity, id, payload, idempotency_key, created_at, attempts, last_error)
                         VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.op, r.entity, r.id, r.payload, keyPtr, r.created, r.attempts, errPtr); err != nil {
			t.Fatalf("v4 outbox row %+v: %v", r, err)
		}
	}
	if err := s4.Close(); err != nil {
		t.Fatalf("close v4 store: %v", err)
	}

	// ---- Upgrade: the production Open path migrates the file to v5 --------
	s5, err := Open(path)
	if err != nil {
		t.Fatalf("reopen v4 snapshot → v5: %v", err)
	}
	defer s5.Close() //nolint:errcheck // test teardown

	// (a) The bookkeeping: exactly [1 2 3 4 5 6].
	var n int
	if err := s5.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM desktop_meta_migrations`).Scan(&n); err != nil || n != 18 {
		t.Fatalf("versions after upgrade = %d (err %v), want 18 (v6 + the S25 media_queue v7 + the M5 projects_fts v8 + the M13 clients-mirror v9 + the M16 reports-mirror v10 + the M17 canvas-mirror v11 + the M22 detail-mirror v12 + the M22b media-queue logo kind v13 + the M25b media-queue avatar kind v14 + the M26/M27 search FTS family v15 + the P&T D1 projects.last_checked_at v16 + the S08 A' archived-stage CHECK v17 + the twin port's scratch_papers + link_dumps v18)", n, err)
	}

	// (b) ALL Kanban data survived, row by row.
	var title, desc, folderID, pinned, cover string
	var pcount int
	if err := s5.db.QueryRowContext(ctx,
		`SELECT title, description, folder_id, pinned_at, cover_shot_id FROM projects WHERE id = ?`, pid).
		Scan(&title, &desc, &folderID, &pinned, &cover); err != nil {
		t.Fatalf("project row after upgrade: %v", err)
	}
	if title != "Hibana" || desc != "v4 era description" || folderID != "sf-legacy" ||
		pinned != "2026-11-01T00:00:00.000Z" || cover != "shot-cover" {
		t.Fatalf("project fields drifted: %q %q %q %q %q", title, desc, folderID, pinned, cover)
	}
	if err := s5.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&pcount); err != nil || pcount != 1 {
		t.Fatalf("projects count = %d (err %v), want 1", pcount, err)
	}
	for _, c := range []struct {
		q, want string
		args    []any
	}{
		{`SELECT COUNT(*) FROM dev_tasks`, "3", nil},
		{`SELECT COUNT(*) FROM sprints`, "1", nil},
		{`SELECT COUNT(*) FROM strategies`, "1", nil},
		{`SELECT COUNT(*) FROM tags`, "1", nil},
		{`SELECT COUNT(*) FROM dev_task_tags`, "1", nil},
		{`SELECT COUNT(*) FROM dev_task_deps`, "1", nil},
		{`SELECT COUNT(*) FROM categories`, "1", nil},
		{`SELECT COUNT(*) FROM project_categories`, "1", nil},
		{`SELECT COUNT(*) FROM project_archives`, "1", nil},
		{`SELECT COUNT(*) FROM screenshots`, "1", nil},
		{`SELECT COUNT(*) FROM local_grace_tasks`, "1", nil},
	} {
		var got int
		if err := s5.db.QueryRowContext(ctx, c.q, c.args...).Scan(&got); err != nil {
			t.Fatalf("%s: %v", c.q, err)
		}
		if fmt.Sprint(got) != c.want {
			t.Fatalf("%s = %d, want %s", c.q, got, c.want)
		}
	}
	// The task shapes round-trip through the (unchanged) v4-era read path.
	cards, err := s5.BoardTasksWithTags(ctx, pid)
	if err != nil {
		t.Fatalf("board read after upgrade: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("board cards = %d, want 3", len(cards))
	}
	// Meta survived.
	if v, ok, err := s5.GetMeta(ctx, "etag:projects"); err != nil || !ok || v != "W/\"v4tag\"" {
		t.Fatalf("meta etag:projects = (%q, %v, %v)", v, ok, err)
	}
	if v, ok, err := s5.GetMeta(ctx, "theme"); err != nil || !ok || v != "dark" {
		t.Fatalf("meta theme = (%q, %v, %v)", v, ok, err)
	}

	// (c) The outbox carried into the v2 shape, FIFO intact.
	e1, ok, err := s5.NextOutbox(ctx)
	if err != nil || !ok {
		t.Fatalf("outbox after upgrade = (%v, %v, %v)", e1, ok, err)
	}
	if e1.Seq != 1 || e1.Op != "POST" || e1.Entity != "devtask.create" || e1.EntityID != "t-new" {
		t.Fatalf("carried entry #1 = %+v", e1)
	}
	if e1.ClientID == nil || *e1.ClientID != "cid-1" {
		t.Fatalf("carried client_id = %v, want cid-1 (the v1 idempotency key)", e1.ClientID)
	}
	if e1.BaseUpdatedAt != nil {
		t.Fatalf("carried base_updated_at = %v, want nil (v1 rows never recorded one)", e1.BaseUpdatedAt)
	}
	if e1.State != "pending" || e1.Attempts != 0 || e1.LastError != nil {
		t.Fatalf("carried fresh entry state/attempts/last_error = %q/%d/%v", e1.State, e1.Attempts, e1.LastError)
	}
	if err := s5.DropOutbox(ctx, e1.Seq); err != nil {
		t.Fatalf("drop carried #1: %v", err)
	}
	e2, _, _ := s5.NextOutbox(ctx) // seq 2 — the failed one keeps its scars
	if e2.Seq != 2 || e2.Attempts != 2 || e2.LastError == nil || *e2.LastError != "503 upstream" || e2.ClientID != nil {
		t.Fatalf("carried failed entry = %+v, want seq 2, attempts 2, last_error kept, client_id nil", e2)
	}
	if n, _ := s5.OutboxLen(ctx); n != 2 {
		t.Fatalf("outbox len after first drop = %d, want 2", n)
	}
	// A fresh enqueue mints seq AFTER the carried ones (AUTOINCREMENT survived).
	if err := s5.EnqueueOutbox(ctx, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t-new", Payload: `{}`}); err != nil {
		t.Fatalf("enqueue after upgrade: %v", err)
	}
	for {
		e, ok, err := s5.NextOutbox(ctx)
		if err != nil {
			t.Fatalf("drain-read after upgrade: %v", err)
		}
		if !ok {
			t.Fatalf("fresh enqueue vanished: queue drained at len %d", mustLen(t, s5))
		}
		if e.Seq >= 4 {
			break
		}
		if err := s5.DropOutbox(ctx, e.Seq); err != nil {
			t.Fatalf("drop carried %d: %v", e.Seq, err)
		}
	}

	// (d) The v5 tables exist and are empty on the upgraded file — the new
	// areas start from their first pull, nothing invented.
	for _, tbl := range v5Tables {
		if tbl == "outbox" {
			continue
		}
		var c int
		if err := s5.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tbl).Scan(&c); err != nil {
			t.Fatalf("count %s after upgrade: %v", tbl, err)
		}
		if c != 0 {
			t.Fatalf("table %s = %d rows after upgrade, want 0 (fresh areas)", tbl, c)
		}
	}

	// (e) The v4-era write paths still work on the upgraded file (the Kanban
	// island keeps pulling while the new areas ride the delta).
	if err := s5.ReplaceBoard(ctx, pid, p, tasks, sprints, cats, tags, taskTags, projCats, deps, nil); err != nil {
		t.Fatalf("post-upgrade ReplaceBoard: %v", err)
	}
}

func ctx_shot() Shot {
	return Shot{
		ID: "shot-cover", ProjectID: "p-v4", GitHubPath: "shots/x.png",
		MimeType: "image/png", Caption: "cover", CreatedAt: "2026-10-21T00:00:00.000Z",
		Resolved: 0, TaskID: ptr("t-a"), Bytes: 1024, Filename: nil,
	}
}

func mustLen(t *testing.T, s *Store) int {
	t.Helper()
	n, err := s.OutboxLen(context.Background())
	if err != nil {
		t.Fatalf("outbox len: %v", err)
	}
	return n
}

// openV4Snapshot opens (creating if needed) the mirror at path with ONLY the
// first four migrations applied — the exact schema every shipped v4 mirror.db
// file carries — through the same runner the app used (the bookkeeping table,
// then applyMigration per version, each in its own transaction). This is the
// REAL v4 snapshot: same DDL, same application path, same WAL pragmas.
func openV4Snapshot(t *testing.T, path string) *Store {
	return openSnapshotAtVersion(t, path, 4)
}

// openSnapshotAtVersion is the §14.3 v(n−1) recipe's builder generalized:
// the exact schema a mirror that stopped at maxVersion carries, applied by
// the same runner the app used. The v(n) upgrade tests open one, write
// v(n−1)-era rows, then run the production Open() and verify everything
// survives.
func openSnapshotAtVersion(t *testing.T, path string, maxVersion int) *Store {
	t.Helper()
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open v%d snapshot: %v", maxVersion, err)
	}
	s := &Store{db: db}
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, migrationsTableDDL); err != nil {
		db.Close()
		t.Fatalf("v%d bookkeeping: %v", maxVersion, err)
	}
	for _, m := range migrations {
		if m.version > maxVersion {
			break
		}
		if err := s.applyMigration(ctx, m); err != nil {
			db.Close()
			t.Fatalf("v%d apply v%d: %v", maxVersion, m.version, err)
		}
	}
	t.Cleanup(func() { _ = db.Close() }) // safety net if the test forgets
	return s
}

// 2b. THE v5→v6 UPGRADE (the §14.3 recipe extended): a real v5 mirror (the
// S12 shape every fresh S14 boot could hold — the nine tables + outbox v2 +
// the local-only tables, with data) migrates to v6 by exactly one additive
// CREATE: every v5 row survives, and project_tags is born EMPTY (a fresh
// home for the delta's whole-set family — nothing is invented).
func TestUpgradeV5SnapshotKeepsAllData(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")

	s5 := openSnapshotAtVersion(t, path, 5)
	defer s5.Close() //nolint:errcheck // test teardown

	// v5-era writes: one project, one tag + link, one To-do card, the
	// quadrant marker, one queued outbox v2 row, one conflict row.
	const pid = "p-v5"
	if err := s5.UpsertProject(ctx, Project{
		ID: pid, UserID: "u1", Title: "S14 era", Type: "personal", Status: "operational",
		SortOrder: 2, LatestNote: "note", RemindersEnabled: 1,
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-02T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("v5 UpsertProject: %v", err)
	}
	if err := s5.UpsertSadhanaTask(ctx, SadhanaTask{
		ID: "k1", UserID: "u1", Quadrant: 2, Title: "v5 task", Emoji: "📌",
		Done: 0, Pinned: 1, Position: 3, Progress: "untouched",
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-01T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("v5 UpsertSadhanaTask: %v", err)
	}
	if err := s5.UpsertSyncState(ctx, SyncStateRow{
		Scope: "kanban", Cursor: ptr("2026-12-01T00:00:00.000Z"),
		LastServerTime: ptr("2026-12-01T00:00:00.000Z"), LastETag: ptr(`W/"v5"`),
	}); err != nil {
		t.Fatalf("v5 UpsertSyncState: %v", err)
	}
	if err := s5.EnqueueOutbox(ctx, OutboxOp{
		Op: "PATCH", Entity: "devtask.patch", EntityID: "t1",
		Payload: `{"title":"queued"}`, BaseUpdatedAt: "2026-12-02T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("v5 EnqueueOutbox: %v", err)
	}
	if _, err := s5.AddConflict(ctx, "dev_task", "t1", "deleted_on_server", `{"title":"local"}`, ptr("2026-12-02T00:00:00.000Z")); err != nil {
		t.Fatalf("v5 AddConflict: %v", err)
	}

	// The production Open() migrates v5 → v6 in place.
	s6, err := Open(path)
	if err != nil {
		t.Fatalf("reopen v5 snapshot → v6: %v", err)
	}
	defer s6.Close() //nolint:errcheck // test teardown

	// (a) The bookkeeping: exactly [1 2 3 4 5 6].
	var n int
	if err := s6.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM desktop_meta_migrations`).Scan(&n); err != nil || n != 18 {
		t.Fatalf("versions after upgrade = %d (err %v), want 18 (the S25 media_queue v7 + the M5 projects_fts v8 + the M13 clients-mirror v9 + the M16 reports-mirror v10 + the M17 canvas-mirror v11 + the M22 detail-mirror v12 + the M22b media-queue logo kind v13 + the M25b media-queue avatar kind v14 + the M26/M27 search FTS family v15 + the P&T D1 projects.last_checked_at v16 + the S08 A' archived-stage CHECK v17 + the twin port's scratch_papers + link_dumps v18 ride the reopen)", n, err)
	}

	// (b) Every v5 row survived.
	var title, cursor, etag string
	if err := s6.db.QueryRowContext(ctx, `SELECT title FROM projects WHERE id = ?`, pid).Scan(&title); err != nil || title != "S14 era" {
		t.Fatalf("project row after upgrade: %q (err %v)", title, err)
	}
	var kTitle string
	if err := s6.db.QueryRowContext(ctx, `SELECT title FROM sadhana_tasks WHERE id = 'k1'`).Scan(&kTitle); err != nil || kTitle != "v5 task" {
		t.Fatalf("sadhana row after upgrade: %q (err %v)", kTitle, err)
	}
	if err := s6.db.QueryRowContext(ctx,
		`SELECT cursor, last_etag FROM sync_state WHERE scope = 'kanban'`).Scan(&cursor, &etag); err != nil || cursor != "2026-12-01T00:00:00.000Z" || etag != `W/"v5"` {
		t.Fatalf("sync_state after upgrade: %q %q (err %v)", cursor, etag, err)
	}
	rows, _ := s6.ListOutbox(ctx, OutboxStatePending)
	if len(rows) != 1 || rows[0].EntityID != "t1" || rows[0].BaseUpdatedAt == nil || *rows[0].BaseUpdatedAt != "2026-12-02T00:00:00.000Z" {
		t.Fatalf("outbox row after upgrade: %+v", rows)
	}
	conflicts, _ := s6.ListConflicts(ctx)
	if len(conflicts) != 1 || conflicts[0].EntityID != "t1" {
		t.Fatalf("conflict row after upgrade: %+v", conflicts)
	}

	// (c) project_tags is born EMPTY — a fresh home, nothing invented.
	var pt int
	if err := s6.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_tags`).Scan(&pt); err != nil || pt != 0 {
		t.Fatalf("project_tags after upgrade = %d rows (err %v), want 0", pt, err)
	}
	exactColumns(t, s6, "project_tags", []string{"project_id", "tag_id"})
}

// 3. The delta column allow-lists (the drift gate): every column
// /api/sync/changes serves for the v5 families exists in the mirror table —
// EXACTLY the served set, no more (a future server migration that adds a
// mirrored column without a mirror change fails here before the pull lands;
// a mirror column without a server counterpart would be drift).
func TestV5MirrorCoversDeltaAllowLists(t *testing.T) {
	s := openTestStore(t)
	for tbl, cols := range map[string][]string{
		"sadhana_tasks":          {"id", "user_id", "quadrant", "title", "emoji", "fuzzy", "due_date", "due_time", "done", "deleted_at", "pinned", "cleared_at", "position", "progress", "note", "recurring", "recur_type", "recur_config", "recur_last", "created_at", "updated_at"},
		"quick_notes":            {"id", "user_id", "kind", "title", "content", "deleted_at", "created_at", "updated_at", "project_id", "sort_order", "color", "note_date", "sticky", "done"},
		"note_folders":           {"id", "user_id", "parent_id", "name", "sort_order", "created_at", "updated_at", "icon"},
		"vault_notes":            {"id", "user_id", "folder_id", "title", "content", "tags", "starred", "deleted_at", "created_at", "updated_at", "icon", "sort_order"},
		"sadhana_tags":           {"task_id", "tag"},
		"sadhana_updates":        {"id", "task_id", "text", "created_at"},
		"sadhana_recur_history":  {"id", "task_id", "completed_on", "created_at"},
		"sadhana_quadrant_names": {"user_id", "quadrant", "name", "subtitle", "icon_id", "accent_color"},
		"spark_folders":          {"id", "user_id", "name", "sort_order", "created_at", "icon", "color_fill", "color_text", "banner_path"},
	} {
		exactColumns(t, s, tbl, cols)
	}
	// sync_state_markers mirrors the SERVED pseudo-row shape (SYNC.md §5).
	exactColumns(t, s, "sync_state_markers", []string{"marker", "updated_at", "quadrant_order"})
}

// 4. The v5 DAOs round-trip: delta upserts are idempotent by id; whole-set
// replaces swap the set (an empty set clears it); the quadrant order home
// reads its 0026 default before the first pull.
func TestV5DAOsRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	// --- delta upserts: two deliveries of the same row = one row, updated ---
	st := SadhanaTask{
		ID: "k1", UserID: "u1", Quadrant: 2, Title: "Launch", Emoji: "📌",
		Progress: "untouched", RecurConfig: "", CreatedAt: "2026-12-01T00:00:00.000Z",
		UpdatedAt: "2026-12-01T00:00:00.000Z",
	}
	if err := s.UpsertSadhanaTask(ctx, st); err != nil {
		t.Fatalf("upsert sadhana task: %v", err)
	}
	st.Title = "Launch v2"
	st.Done = 1
	st.UpdatedAt = "2026-12-02T00:00:00.000Z"
	if err := s.UpsertSadhanaTask(ctx, st); err != nil {
		t.Fatalf("re-upsert sadhana task: %v", err)
	}
	var title string
	var done int
	if err := s.db.QueryRowContext(ctx, `SELECT title, done FROM sadhana_tasks WHERE id = 'k1'`).Scan(&title, &done); err != nil {
		t.Fatalf("read sadhana task: %v", err)
	}
	if title != "Launch v2" || done != 1 {
		t.Fatalf("sadhana task after re-upsert = (%q, %d), want (Launch v2, 1)", title, done)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM sadhana_tasks`); n != 1 {
		t.Fatalf("sadhana_tasks rows = %d, want 1 (upsert is idempotent by id)", n)
	}

	// --- whole-set replaces: the set is the truth, an empty set clears ---
	if err := s.ReplaceSadhanaTags(ctx, []SadhanaTag{{TaskID: "k1", Tag: "w"}, {TaskID: "k1", Tag: "p"}}); err != nil {
		t.Fatalf("replace sadhana tags: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM sadhana_tags`); n != 2 {
		t.Fatalf("sadhana_tags rows = %d, want 2", n)
	}
	if err := s.ReplaceSadhanaTags(ctx, []SadhanaTag{{TaskID: "k1", Tag: "sg"}}); err != nil {
		t.Fatalf("re-replace sadhana tags: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM sadhana_tags`); n != 1 {
		t.Fatalf("sadhana_tags rows after replace = %d, want 1 (the fresh set)", n)
	}
	if err := s.ReplaceSadhanaUpdates(ctx, []SadhanaUpdate{{ID: "u1", TaskID: "k1", Text: "note", CreatedAt: "2026-12-01T00:00:00.000Z"}}); err != nil {
		t.Fatalf("replace sadhana updates: %v", err)
	}
	if err := s.ReplaceSadhanaRecurHistory(ctx, []SadhanaRecurHistory{{ID: "r1", TaskID: "k1", CompletedOn: "2026-12-01", CreatedAt: "2026-12-01T00:00:00.000Z"}}); err != nil {
		t.Fatalf("replace recur history: %v", err)
	}
	if err := s.ReplaceSadhanaUpdates(ctx, nil); err != nil {
		t.Fatalf("clear sadhana updates: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM sadhana_updates`); n != 0 {
		t.Fatalf("sadhana_updates after empty set = %d, want 0", n)
	}

	// --- quadrant names: replace + the foreign-user guard ---
	names := []SadhanaQuadrantName{
		{UserID: "u1", Quadrant: 1, Name: "Today", Subtitle: ptr("do it now"), IconID: ptr("bolt"), AccentColor: ptr("#ff0")},
		{UserID: "u1", Quadrant: 3, Name: "Urgent"},
	}
	if err := s.ReplaceSadhanaQuadrantNames(ctx, "u1", names); err != nil {
		t.Fatalf("replace quadrant names: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM sadhana_quadrant_names`); n != 2 {
		t.Fatalf("quadrant names = %d, want 2", n)
	}
	err := s.ReplaceSadhanaQuadrantNames(ctx, "u1", append(names, SadhanaQuadrantName{UserID: "u2", Quadrant: 1, Name: "Foreign"}))
	if err == nil {
		t.Fatalf("a foreign user's quadrant row must fail loudly, got nil")
	}

	// --- the quadrant order home: default before first pull, then the pull ---
	if order, err := s.GetSadhanaQuadrantOrder(ctx); err != nil || order != "1,3,2,4" {
		t.Fatalf("quadrant order before pull = (%q, %v), want (1,3,2,4 — migration 0026's default)", order, err)
	}
	if err := s.ReplaceSyncStateMarkers(ctx, []SyncStateMarker{{Marker: "sadhana_quadrants", UpdatedAt: ptr("2026-12-02T00:00:00.000Z"), QuadrantOrder: "2,4,1,3"}}); err != nil {
		t.Fatalf("replace sync state markers: %v", err)
	}
	if order, err := s.GetSadhanaQuadrantOrder(ctx); err != nil || order != "2,4,1,3" {
		t.Fatalf("quadrant order after pull = (%q, %v), want 2,4,1,3", order, err)
	}
	// The served empty set restores the default home shape (marker row gone).
	if err := s.ReplaceSyncStateMarkers(ctx, nil); err != nil {
		t.Fatalf("clear sync state markers: %v", err)
	}
	if order, err := s.GetSadhanaQuadrantOrder(ctx); err != nil || order != "1,3,2,4" {
		t.Fatalf("quadrant order after clear = (%q, %v), want the 0026 default again", order, err)
	}

	// --- spark folders: replace + foreign guard ---
	folders := []SparkFolder{{ID: "sf1", UserID: "u1", Name: "Shelf", SortOrder: 0, CreatedAt: "2026-12-01T00:00:00.000Z", Icon: ptr("💡"), ColorFill: ptr("#eee"), ColorText: ptr("#111"), BannerPath: ptr("banners/sf1")}}
	if err := s.ReplaceSparkFolders(ctx, "u1", folders); err != nil {
		t.Fatalf("replace spark folders: %v", err)
	}
	if err := s.ReplaceSparkFolders(ctx, "u1", append(folders, SparkFolder{ID: "sf2", UserID: "u9", Name: "Foreign"})); err == nil {
		t.Fatalf("a foreign user's spark folder must fail loudly, got nil")
	}

	// --- quick notes / note folders / vault notes: delta upserts by id ---
	if err := s.UpsertQuickNote(ctx, QuickNote{
		ID: "q1", UserID: "u1", Kind: "list", Title: "Today", Content: `[{"id":"1","t":"a","d":0}]`,
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-01T00:00:00.000Z",
		ProjectID: ptr("p-v4"), SortOrder: 3, Color: "pink", NoteDate: ptr("2026-12-07"), Sticky: 1, Done: 1,
	}); err != nil {
		t.Fatalf("upsert quick note: %v", err)
	}
	if err := s.UpsertQuickNote(ctx, QuickNote{
		ID: "q1", UserID: "u1", Kind: "list", Title: "Today v2", Content: `[{"id":"1","t":"a","d":1}]`,
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-02T00:00:00.000Z",
		SortOrder: 4,
	}); err != nil {
		t.Fatalf("re-upsert quick note: %v", err)
	}
	var qt string
	var qs int64
	if err := s.db.QueryRowContext(ctx, `SELECT title, sort_order FROM quick_notes WHERE id = 'q1'`).Scan(&qt, &qs); err != nil {
		t.Fatalf("read quick note: %v", err)
	}
	if qt != "Today v2" || qs != 4 {
		t.Fatalf("quick note after re-upsert = (%q, %d)", qt, qs)
	}

	if err := s.UpsertNoteFolder(ctx, NoteFolder{
		ID: "f1", UserID: "u1", ParentID: nil, Name: "Root", SortOrder: 0,
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-01T00:00:00.000Z", Icon: ptr("📁"),
	}); err != nil {
		t.Fatalf("upsert note folder: %v", err)
	}
	if err := s.UpsertNoteFolder(ctx, NoteFolder{
		ID: "f2", UserID: "u1", ParentID: ptr("f1"), Name: "Child", SortOrder: 1,
		CreatedAt: "2026-12-01T00:00:00.000Z", UpdatedAt: "2026-12-01T00:00:00.000Z",
	}); err != nil {
		t.Fatalf("upsert child note folder: %v", err)
	}
	if err := s.UpsertVaultNote(ctx, VaultNote{
		ID: "v1", UserID: "u1", FolderID: ptr("f2"), Title: "Watch list", Content: "- film",
		Tags: "film,2026", Starred: 1, CreatedAt: "2026-12-01T00:00:00.000Z",
		UpdatedAt: "2026-12-01T00:00:00.000Z", Icon: ptr("🎬"), SortOrder: 2,
	}); err != nil {
		t.Fatalf("upsert vault note: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM vault_notes`); n != 1 {
		t.Fatalf("vault notes = %d, want 1", n)
	}
}

// 5. The v5 CHECK constraints fire loudly (the fail-loudly doctrine: local
// writes must not drift from the server's grammar).
func TestV5CheckConstraintsFireLoudly(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	base := SadhanaTask{ID: "k1", UserID: "u1", Quadrant: 1, Title: "t", Progress: "untouched", CreatedAt: "c", UpdatedAt: "u"}
	if err := s.UpsertSadhanaTask(ctx, base); err != nil {
		t.Fatalf("valid sadhana task: %v", err)
	}
	bad := base
	bad.ID = "k2"
	bad.Quadrant = 5
	if err := s.UpsertSadhanaTask(ctx, bad); err == nil {
		t.Fatalf("quadrant 5 must fail the CHECK")
	}
	bad2 := base
	bad2.ID = "k3"
	bad2.Progress = "finished"
	if err := s.UpsertSadhanaTask(ctx, bad2); err == nil {
		t.Fatalf("progress 'finished' must fail the CHECK")
	}
	bad3 := base
	bad3.ID = "k4"
	bad3.Fuzzy = ptr("soon")
	if err := s.UpsertSadhanaTask(ctx, bad3); err == nil {
		t.Fatalf("fuzzy 'soon' must fail the CHECK")
	}
	bad4 := base
	bad4.ID = "k5"
	bad4.RecurType = ptr("yearly")
	if err := s.UpsertSadhanaTask(ctx, bad4); err == nil {
		t.Fatalf("recur_type 'yearly' must fail the CHECK")
	}

	if err := s.UpsertQuickNote(ctx, QuickNote{ID: "q1", UserID: "u1", Kind: "sketch", CreatedAt: "c", UpdatedAt: "u"}); err == nil {
		t.Fatalf("quick note kind 'sketch' must fail the CHECK")
	}
	if err := s.ReplaceSadhanaTags(ctx, []SadhanaTag{{TaskID: "k1", Tag: "z"}}); err == nil {
		t.Fatalf("sadhana tag 'z' must fail the CHECK")
	}
	if err := s.ReplaceSadhanaQuadrantNames(ctx, "u1", []SadhanaQuadrantName{{UserID: "u1", Quadrant: 9, Name: "x"}}); err == nil {
		t.Fatalf("quadrant 9 must fail the CHECK")
	}
	if err := s.UpsertQuickNote(ctx, QuickNote{ID: "q2", UserID: "u1", Kind: "note", CreatedAt: "c", UpdatedAt: "u"}); err != nil {
		t.Fatalf("valid quick note: %v", err)
	}
}

// 6. The local-only tables: conflicts, media cache, sync state.
func TestV5LocalTablesRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	// --- conflicts: add → list (unresolved only) → resolve → empty list ---
	id1, err := s.AddConflict(ctx, "dev_task", "t1", "deleted_on_server", `{"title":"my edit"}`, ptr("2026-12-01T00:00:00.000Z"))
	if err != nil {
		t.Fatalf("add conflict: %v", err)
	}
	if _, err := s.AddConflict(ctx, "quick_note", "q1", "deleted_on_server", `{}`, nil); err != nil {
		t.Fatalf("add conflict 2: %v", err)
	}
	list, err := s.ListConflicts(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("conflicts list = (%d rows, %v), want 2", len(list), err)
	}
	if list[0].Entity != "dev_task" || list[0].LocalPayload != `{"title":"my edit"}` || list[0].Resolution != nil || list[0].ResolvedAt != nil {
		t.Fatalf("conflict row shape = %+v", list[0])
	}
	if err := s.ResolveConflict(ctx, id1, "restored"); err != nil {
		t.Fatalf("resolve conflict: %v", err)
	}
	list, err = s.ListConflicts(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("conflicts after resolve = (%d rows, %v), want 1 (the unresolved one)", len(list), err)
	}
	if err := s.ResolveConflict(ctx, list[0].ID, "discarded"); err != nil {
		t.Fatalf("discard conflict: %v", err)
	}
	if list, err = s.ListConflicts(ctx); err != nil || len(list) != 0 {
		t.Fatalf("conflicts after all resolved = (%d rows, %v), want 0", len(list), err)
	}

	// --- media cache: put → get (touch) → totals → delete ---
	if err := s.PutMedia(ctx, "shot:s1:thumb", "cache/s1_thumb.png", "image/png", 4096); err != nil {
		t.Fatalf("put media: %v", err)
	}
	e, ok, err := s.GetMedia(ctx, "shot:s1:thumb")
	if err != nil || !ok {
		t.Fatalf("get media = (%v, %v, %v)", e, ok, err)
	}
	if e.Path != "cache/s1_thumb.png" || e.Bytes != 4096 || e.MimeType != "image/png" || e.LastUsedAt == "" {
		t.Fatalf("media entry = %+v", e)
	}
	if _, ok, _ := s.GetMedia(ctx, "shot:nope:thumb"); ok {
		t.Fatalf("absent media key must miss")
	}
	if err := s.PutMedia(ctx, "shot:s2:full", "cache/s2.bin", "application/pdf", 8192); err != nil {
		t.Fatalf("put media 2: %v", err)
	}
	if n, err := s.MediaTotalBytes(ctx); err != nil || n != 12288 {
		t.Fatalf("media total = (%d, %v), want 12288", n, err)
	}
	if err := s.DeleteMedia(ctx, "shot:s1:thumb"); err != nil {
		t.Fatalf("delete media: %v", err)
	}
	if n, _ := s.MediaTotalBytes(ctx); n != 8192 {
		t.Fatalf("media total after delete = %d, want 8192", n)
	}
	if _, ok, _ := s.GetMedia(ctx, "shot:s1:thumb"); ok {
		t.Fatalf("deleted media key must miss")
	}

	// --- sync state: absent scope, then upsert + re-upsert ---
	if _, ok, err := s.GetSyncState(ctx, "kanban"); err != nil || ok {
		t.Fatalf("fresh scope = ok %v (err %v), want absent", ok, err)
	}
	cur := "2026-12-07T12:00:00.000Z"
	if err := s.UpsertSyncState(ctx, SyncStateRow{Scope: "kanban", Cursor: &cur, LastServerTime: &cur, LastETag: ptr(`W/"a1"`), LastSuccessAt: &cur}); err != nil {
		t.Fatalf("upsert sync state: %v", err)
	}
	row, ok, err := s.GetSyncState(ctx, "kanban")
	if err != nil || !ok {
		t.Fatalf("get sync state = (%+v, %v, %v)", row, ok, err)
	}
	if row.Cursor == nil || *row.Cursor != cur || row.LastETag == nil || *row.LastETag != `W/"a1"` {
		t.Fatalf("sync state row = %+v", row)
	}
	cur2 := "2026-12-07T13:00:00.000Z"
	if err := s.UpsertSyncState(ctx, SyncStateRow{Scope: "kanban", Cursor: &cur2, LastServerTime: &cur2, LastETag: ptr(`W/"b2"`), LastSuccessAt: &cur2}); err != nil {
		t.Fatalf("re-upsert sync state: %v", err)
	}
	row, _, _ = s.GetSyncState(ctx, "kanban")
	if *row.Cursor != cur2 {
		t.Fatalf("sync state cursor after re-upsert = %q, want %q", *row.Cursor, cur2)
	}
	// A never-pulled scope reads absent even beside its sibling (per-scope rows).
	if _, ok, _ := s.GetSyncState(ctx, "todo"); ok {
		t.Fatalf("todo scope must be absent until its first pull")
	}
}

// 7. ResetAccount wipes the v5 additions too (the sign-out hand-off).
func TestResetAccountWipesV5Tables(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	// Seed one row in every v5 table.
	if err := s.UpsertSadhanaTask(ctx, SadhanaTask{ID: "k1", UserID: "u1", Quadrant: 1, Title: "t", Progress: "untouched", CreatedAt: "c", UpdatedAt: "u"}); err != nil {
		t.Fatalf("seed task: %v", err)
	}
	if err := s.UpsertQuickNote(ctx, QuickNote{ID: "q1", UserID: "u1", Kind: "note", CreatedAt: "c", UpdatedAt: "u"}); err != nil {
		t.Fatalf("seed note: %v", err)
	}
	if err := s.UpsertNoteFolder(ctx, NoteFolder{ID: "f1", UserID: "u1", Name: "n", CreatedAt: "c", UpdatedAt: "u"}); err != nil {
		t.Fatalf("seed folder: %v", err)
	}
	if err := s.UpsertVaultNote(ctx, VaultNote{ID: "v1", UserID: "u1", Title: "t", CreatedAt: "c", UpdatedAt: "u"}); err != nil {
		t.Fatalf("seed vault: %v", err)
	}
	if err := s.ReplaceSparkFolders(ctx, "u1", []SparkFolder{{ID: "sf1", UserID: "u1", Name: "s", CreatedAt: "c"}}); err != nil {
		t.Fatalf("seed spark folder: %v", err)
	}
	if err := s.ReplaceSyncStateMarkers(ctx, []SyncStateMarker{{Marker: "sadhana_quadrants", QuadrantOrder: "2,4,1,3"}}); err != nil {
		t.Fatalf("seed marker: %v", err)
	}
	if _, err := s.AddConflict(ctx, "dev_task", "t1", "deleted_on_server", `{}`, nil); err != nil {
		t.Fatalf("seed conflict: %v", err)
	}
	if err := s.PutMedia(ctx, "k", "p", "image/png", 1); err != nil {
		t.Fatalf("seed media: %v", err)
	}
	if err := s.UpsertSyncState(ctx, SyncStateRow{Scope: "todo"}); err != nil {
		t.Fatalf("seed sync state: %v", err)
	}
	if err := s.EnqueueOutbox(ctx, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{}`}); err != nil {
		t.Fatalf("seed outbox: %v", err)
	}
	if err := s.SetMeta(ctx, "etag:projects", `W/"x"`); err != nil {
		t.Fatalf("seed meta: %v", err)
	}

	if err := s.ResetAccount(ctx); err != nil {
		t.Fatalf("ResetAccount: %v", err)
	}
	for _, tbl := range v5Tables {
		if n := count(t, s, `SELECT COUNT(*) FROM `+tbl); n != 0 {
			t.Fatalf("table %s = %d rows after ResetAccount, want 0", tbl, n)
		}
	}
	if _, ok, _ := s.GetMeta(ctx, "etag:projects"); ok {
		t.Fatalf("account-scoped meta cursor must die with the account")
	}
}

// 4. THE v14→v15 UPGRADE — the M26/M27 search FTS family's own backfill arm:
// a real v14 snapshot (rows in all five base tables, written through the
// pre-v15 write paths) upgrades in place, and the migration-final 'rebuild'
// backfills every warm row's index inside the same transaction — then the
// trigger trios keep the indexes current for every later write (the M5/v8
// recipe's own law: the writer paths keep the index current for free).
func TestUpgradeV14SnapshotBackfillsSearchFts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")

	// ---- Build the REAL v14 snapshot ---------------------------------------
	s14 := openSnapshotAtVersion(t, path, 14)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s14.db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("v14 seed %q: %v", q[:min(60, len(q))], err)
		}
	}
	// One row in each of the five base tables — the v14-era write shapes.
	exec(`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note,
	      created_at, updated_at) VALUES ('p-s','u-1','Searchable Project','the v14 era body','personal','developing',0,'',
	      '2026-01-01T00:00:00.000Z','2026-01-02T00:00:00.000Z')`)
	exec(`INSERT INTO dev_tasks (id, project_id, title, status, priority, sort_order, created_at, search_tags, updated_at)
	      VALUES ('t-s','p-s','Searchable Task','planned','medium',0,'2026-01-01T00:00:00.000Z','seektag','2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO quick_notes (id, user_id, kind, title, content, created_at, updated_at)
	      VALUES ('n-s','u-1','note','Searchable Note','the needle rests here','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO backlog_docs (id, project_id, title, content, created_at, updated_at)
	      VALUES ('d-s','p-s','Searchable Backlog','the backlog needle','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, note, done, position, progress, created_at, updated_at)
	      VALUES ('k-s','u-1',1,'Searchable Todo','the todo needle',0,0,'untouched','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)
	exec(`INSERT INTO canvas_elements (id, user_id, type, x, y, color, content, z_index, board, created_at, updated_at)
	      VALUES ('c-s','u-1','note',0,0,'#fff','the canvas needle',0,'canvas','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`)
	if err := s14.Close(); err != nil {
		t.Fatalf("close v14 store: %v", err)
	}

	// ---- Upgrade: the production Open path migrates the file to v15 -------
	s15, err := Open(path)
	if err != nil {
		t.Fatalf("reopen v14 snapshot → v15: %v", err)
	}
	defer s15.Close() //nolint:errcheck // test teardown

	// (a) The bookkeeping: 16.
	var n int
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM desktop_meta_migrations`).Scan(&n); err != nil || n != 18 {
		t.Fatalf("versions after upgrade = %d (err %v), want 18 (the M26/M27 search FTS family v15 + the P&T D1 projects.last_checked_at v16 + the S08 A' archived-stage CHECK v17 + the twin port's scratch_papers + link_dumps v18 ride the reopen)", n, err)
	}

	// (b) THE BACKFILL — the migration-final 'rebuild' indexed every warm row:
	// a phrase MATCH over each vtable answers the v14-era row.
	for _, q := range []struct{ sql, want string }{
		{`SELECT COUNT(*) FROM quick_notes_fts WHERE quick_notes_fts MATCH '"Searchable Note"'`, "1"},
		{`SELECT COUNT(*) FROM backlog_docs_fts WHERE backlog_docs_fts MATCH '"Searchable Backlog"'`, "1"},
		{`SELECT COUNT(*) FROM sadhana_tasks_fts WHERE sadhana_tasks_fts MATCH '"Searchable Todo"'`, "1"},
		{`SELECT COUNT(*) FROM canvas_elements_fts WHERE canvas_elements_fts MATCH '"canvas needle"'`, "1"},
		{`SELECT COUNT(*) FROM dev_tasks_fts WHERE dev_tasks_fts MATCH '"Searchable Task"'`, "1"},
		{`SELECT COUNT(*) FROM dev_tasks_fts WHERE dev_tasks_fts MATCH '"seektag"'`, "1"},
	} {
		var got int
		if err := s15.db.QueryRowContext(ctx, q.sql).Scan(&got); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
		if fmt.Sprint(got) != q.want {
			t.Fatalf("%s = %d, want %s (the 'rebuild' backfill missed a warm row)", q.sql, got, q.want)
		}
	}

	// (c) THE TRIGGER TRIOS stay current for post-upgrade writes: one create,
	// one update, one delete (the ai/au/ad law).
	exec15 := func(q string, args ...any) {
		t.Helper()
		if _, err := s15.db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("v15 write %q: %v", q[:min(60, len(q))], err)
		}
	}
	// ai: a fresh row lands in the index the moment it is written.
	exec15(`INSERT INTO quick_notes (id, user_id, kind, title, content, created_at, updated_at)
	      VALUES ('n-new','u-1','note','Fresh Note','a fresh needle','2026-01-03T00:00:00.000Z','2026-01-03T00:00:00.000Z')`)
	var got int
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_notes_fts WHERE quick_notes_fts MATCH '"Fresh Note"'`).Scan(&got); err != nil || got != 1 {
		t.Fatalf("the ai trigger missed the fresh row (got %d, err %v)", got, err)
	}
	// au: an update moves the index entry (the old phrase stops matching).
	exec15(`UPDATE quick_notes SET title = 'Renamed Note' WHERE id = 'n-new'`)
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_notes_fts WHERE quick_notes_fts MATCH '"Fresh Note"'`).Scan(&got); err != nil || got != 0 {
		t.Fatalf("the au trigger left a stale index row (got %d, err %v)", got, err)
	}
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_notes_fts WHERE quick_notes_fts MATCH '"Renamed Note"'`).Scan(&got); err != nil || got != 1 {
		t.Fatalf("the au trigger never indexed the update (got %d, err %v)", got, err)
	}
	// ad: a delete clears the index entry.
	exec15(`DELETE FROM quick_notes WHERE id = 'n-new'`)
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_notes_fts WHERE quick_notes_fts MATCH '"Renamed Note"'`).Scan(&got); err != nil || got != 0 {
		t.Fatalf("the ad trigger left a dead index row (got %d, err %v)", got, err)
	}
	// Every pre-existing row survived the whole dance.
	if err := s15.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quick_notes`).Scan(&got); err != nil || got != 1 {
		t.Fatalf("quick_notes rows = %d (err %v), want 1 (the v14-era row)", got, err)
	}
}
