package store

import (
	"context"
	"fmt"
)

// migration is one local schema step: a version number plus the SQL script it
// runs. Scripts are multi-statement and take no bind parameters.
type migration struct {
	version int
	sql     string
}

// migrations is the ordered, append-only local schema history. Applied versions
// are tracked in desktop_meta_migrations and skipped, so re-opening an existing
// mirror is idempotent. The bookkeeping table is named desktop_meta_migrations —
// NEVER "_migrations": that's server/Node bookkeeping and is explicitly NOT
// mirrored (DATA-MODEL.md §6, "What does NOT get mirrored";
// GO-DESKTOP-IMPLEMENTATION-GUIDE.md §5.2: "schema versioning via embedded SQL
// migrations in the module (never D1's _migrations table)").
//
//	v1 — the DATA-MODEL.md §6 cloud-subset mirror, verbatim.
//	v2 — local-only machinery: outbox + meta + local_grace_tasks + local indexes.
//	v3 — S248 (Phase 9): the 0065 mirror — sprints' explicit lifecycle columns
//	     (status/emoji/due_at/due_origin_at/updated_at + the one-active partial
//	     unique index), dev_tasks' deadline pair + the payload's computed
//	     effective-deadline triple, the dev_task_deps edge table, and
//	     project_archives.sprint_name_snapshot (schema.go's mirrorSchemaV3).
//	v4 — S250: the 0066 mirror — the strategies registry (the tier above sprints:
//	     name/description/priority/lifecycle/emoji/sort_order) + the nullable
//	     sprints.strategy_id FK, ON DELETE SET NULL (schema.go's mirrorSchemaV4).
//	v5 — S12: the mirror schema v5 (HIBANA-DESKTOP-SPEC.md §8.1) — the nine
//	     mirrored tables of the four offline areas (sadhana_tasks, sadhana_tags,
//	     sadhana_updates, sadhana_recur_history, sadhana_quadrant_names,
//	     quick_notes, note_folders, vault_notes, spark_folders — VERBATIM from
//	     hibana-source's current migrations, later column-adds folded in), the
//	     quadrant-order mirror home (sync_state_markers, the delta pseudo-row),
//	     outbox v2 (the in-place rebuild: seq, entity, op, entity_id, client_id,
//	     payload, base_updated_at, attempts, last_error, created_at, state —
//	     every queued v1 row carried over), and the local-only conflicts /
//	     media_cache / sync_state tables (schema.go's mirrorSchemaV5).
//	v6 — S14: the project_tags mirror home (SYNC.md §2's kanban whole-table
//	     family, decision 26 — the delta pull's apply target; schema.go's
//	     mirrorSchemaV6). Additive only.
//	v7 — S25: the offline upload queue's own table (media_queue — the media
//	     lane's LOCAL-ONLY store: kind/target/body/file_path/attempts/state,
//	     the outbox's vocabulary on a table of its own because the upload's
//	     bytes are files, not JSON payload columns; schema_v7.go's
//	     mediaQueueSchemaV7). Additive only.
//	v8 — M5 (offline-1to1 Phase 2, G3/D-03): the projects search index,
//	     MIRROLED — the server's own FTS5 table (0004_media_fts.sql's
//	     projects_fts DDL + its ai/ad/au triggers, verbatim) + the
//	     'rebuild' backfill so an existing warm mirror is indexed in the
//	     same transaction (schema_v8.go's projectsFtsSchemaV8). Additive
//	     only: GET /api/projects?q=…'s local fallback answers with the
//	     web's own search semantics over the mirrored rows.
//	v9 — M13 (the Tier-3 clients round, part 2): the client-work family's
//	     mirror tables — tasks + payments, the `clients` scope's two delta
//	     collections (decision 149c's deferred consumption landing per the
//	     S12+S14 law; the server half went live in M12/0007). The served
//	     allow-lists are the contract — columns, types, defaults and CHECKs
//	     from 0006 + 0007 verbatim, FK dropped per the mirrorSchemaV5
//	     doctrine (schema_v9.go's clientsMirrorSchemaV9). Additive only:
//	     two fresh tables + two local idx_mirror_* project indexes; a warm
//	     v8 mirror upgrades in place and keeps every row.
//	v10 — M16 (the reports/hurdles round, the desktop half): the reports
//	     family's mirror tables — hurdles + backlog_docs, the `reports`
//	     scope's two delta collections (the server half went live in the
//	     source's v0.4.1.73: migration 0077 + the S05 seams + the seventh
//	     scope appended LAST). The served allow-lists are the contract —
//	     columns, types, defaults and CHECKs from 0003 + 0077 / 0033
//	     verbatim, FK dropped per the mirrorSchemaV5/V9 doctrine
//	     (schema_v10.go's reportsMirrorSchemaV10). Additive only: two
//	     fresh tables + two local idx_mirror_* project indexes; a warm
//	     v9 mirror upgrades in place and keeps every row.
//	v11 — M17 (the canvas/whiteboard round, the desktop half): the canvas
//	     family's mirror table — canvas_elements, the `canvas` scope's
//	     ONE delta collection (the server half went live in the source's
//	     v0.4.1.74: the eighth scope + the 7-day sweep's S04-class
//	     tombstone seam — CODE-ONLY, no migration; the family was BORN
//	     STAMPED, 0005's own updated_at is the LWW key). The served
//	     allow-list is the contract — 19 columns, the 8-type CHECK and
//	     defaults from 0005 + the squig ALTERs verbatim, user_id KEPT
//	     (the direct-scoping quick_notes precedent), FK dropped
//	     (schema_v11.go's canvasMirrorSchemaV11). Additive only: one
//	     fresh table + one local idx_mirror_* board index; a warm v10
//	     mirror upgrades in place and keeps every row.
//	v12 — M22 (the mirror-v12 round's desktop half): the project-detail
//	     family's fold joins the mirror — links + project_history_log as
//	     NEW tables and the kanban whole-set screenshots table's
//	     updated_at column ADD (the `detail` scope's three delta
//	     collections; the server half went live in the source's v0.4.1.75:
//	     migration 0078 under the owner's written approval D-158 + the
//	     S05 seams + the one links-delete 'link' tombstone seam + the
//	     dual-serve finding's whole-set stamp key). The served allow-
//	     lists are the contract — columns/types/defaults from 0003 +
//	     0002 + 0071 + 0078 verbatim, FK dropped per the mirrorSchemaV5/
//	     V9/V10/V11 doctrine (schema_v12.go's detailMirrorSchemaV12).
//	     Additive only: two fresh tables + one ALTER on the existing
//	     screenshots table + two local idx_mirror_* project indexes; a
//	     warm v11 mirror upgrades in place and keeps every row.
//	     v13 — M22b: the media queue's LOGO kind (the CHECK-wider rebuild —
//	     v7's columns verbatim, 'logo' appended to the kind list; the
//	     project logo's offline PUT rides the queue, the banner class).
//	     v14 — M25b: the media queue's AVATAR kind (the same CHECK-wider
//	     rebuild, v13's columns verbatim, 'avatar' appended; the profile
//	     picture's offline PUT rides the queue, the logo/banner class).
//	v15 — M26/M27 (the dashboard/projects search round): the FIVE remaining
//	     search virtual tables, MIRRORED — the server's own FTS5 tables
//	     (0040_search_depth.sql's quick_notes_fts / backlog_docs_fts /
//	     sadhana_tasks_fts / canvas_elements_fts + 0051/0062's
//	     dev_tasks_fts, DDL + ai/ad/au trigger trios verbatim) + the
//	     migration-final 'rebuild' so a warm v14 mirror backfills in the
//	     same transaction (schema_v15.go's searchFtsSchemaV15). Additive
//	     only: GET /api/search's local arm (M26) answers the palette's
//	     seven groups with the web's own search semantics over the
//	     mirrored rows — the M5/v8 projects_fts recipe, the family's
//	     completion.
//	v17 — S08 Session A' (the owner's five orders, the desktop half): the
//	     projects status CHECK gains the ARCHIVED stage — the web's migration
//	     0080 (e6ca8eed, v0.4.1.95) rebuilt recipe executed on the mirror's
//	     own table (schema_v17.go's archivedStageSchemaV17: new table + copy
//	     back with ZERO row mapping + drop + rename + the folder index + the
//	     three projects_fts triggers + the FTS 'rebuild'). The stage is born
//	     EMPTY (0 archived rows exist anywhere); stage moves are normal sets.
//	     users.dash_show_checkin has NO mirror twin (the users table is never
//	     served — the F5 gate reads the overview cache + the prefs seat).
//	v18 — THE TWIN PORT (WEB-8..WEB-12): the Quick Notebook Expansion
//	     family's two mirror tables land column-for-column with the web's
//	     migrations at the pin (00729f56 / v0.4.1.101) — scratch_papers
//	     (the 0081 birth + the 0083 pattern + the 0085 five-name CHECK,
//	     folded to the final shape) + link_dumps (the 0082 birth + the
//	     0084 note column, its three indexes verbatim). Additive CREATEs
//	     only — no rebuild, no cascade guards, zero backfill (the `scratch`
//	     whole-set applier + the `linkdump` delta + the local routes fill
//	     them). The users-side prefs (0082–0088's eleven columns) have NO
//	     mirror twin (the users table is never served — the settings
//	     carriage reads the overview cache + the prefs seat).
//	v16 — P&T D1 (the Projects & Tasks pack's desktop half): the projects
//	     table gains the server's 0079 column, VERBATIM (the check-in
//	     stamp's local home — schema_v16.go's checkinSchemaV16; additive
//	     only, one ALTER, a warm v15 mirror upgrades in place).
var migrations = []migration{
	{version: 1, sql: mirrorSchemaV1},
	{version: 2, sql: localSchemaV2},
	{version: 3, sql: mirrorSchemaV3},
	{version: 4, sql: mirrorSchemaV4},
	{version: 5, sql: mirrorSchemaV5},
	{version: 6, sql: mirrorSchemaV6},
	{version: 7, sql: mediaQueueSchemaV7},
	{version: 8, sql: projectsFtsSchemaV8},
	{version: 9, sql: clientsMirrorSchemaV9},
	{version: 10, sql: reportsMirrorSchemaV10},
	{version: 11, sql: canvasMirrorSchemaV11},
	{version: 12, sql: detailMirrorSchemaV12},
	{version: 13, sql: mediaQueueSchemaV13},
	{version: 14, sql: mediaQueueSchemaV14},
	{version: 15, sql: searchFtsSchemaV15},
	{version: 16, sql: checkinSchemaV16},
	{version: 17, sql: archivedStageSchemaV17},
	{version: 18, sql: notebookMirrorSchemaV18},
}

// migrationsTableDDL is the local bookkeeping table (see migrations above).
// CREATE IF NOT EXISTS: the bootstrap create is itself idempotent, independent of
// the version list.
const migrationsTableDDL = `
CREATE TABLE IF NOT EXISTS desktop_meta_migrations (
  version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL
)
`

// migrate brings the schema up to date: it creates the bookkeeping table, reads
// the applied versions, then applies each missing migration in order, each inside
// its own transaction (script + version stamp commit together, or not at all).
func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, migrationsTableDDL); err != nil {
		return fmt.Errorf("store: create migrations bookkeeping: %w", err)
	}

	applied := make(map[int]struct{})
	rows, err := s.db.QueryContext(ctx, `SELECT version FROM desktop_meta_migrations`)
	if err != nil {
		return fmt.Errorf("store: read applied migrations: %w", err)
	}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return fmt.Errorf("store: scan applied migration: %w", err)
		}
		applied[v] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("store: iterate applied migrations: %w", err)
	}
	rows.Close()

	for _, m := range migrations {
		if _, done := applied[m.version]; done {
			continue // idempotent: skip applied versions
		}
		if err := s.applyMigration(ctx, m); err != nil {
			return fmt.Errorf("store: migration v%d: %w", m.version, err)
		}
	}
	return nil
}

// applyMigration runs one migration's script and stamps its version row in a
// single transaction. Statements prepared from a tx are closed by Commit, so no
// manual statement cleanup is needed here.
func (s *Store) applyMigration(ctx context.Context, m migration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after a successful Commit

	// Multi-statement script with no bind parameters (modernc.org/sqlite steps
	// through every statement in one Exec when no args are bound).
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO desktop_meta_migrations (version, applied_at) VALUES (?, ?)`,
		m.version, nowISO(),
	); err != nil {
		return err
	}
	return tx.Commit()
}

// MigrationSQL returns one version's script — the §14.3 v(n−1) builders
// outside this package (the sync-scenario harness's v4-snapshot arm)
// reconstruct a historical schema with it, applied by the same statements
// this runner owns. ok is false for unknown versions.
func MigrationSQL(version int) (string, bool) {
	for _, m := range migrations {
		if m.version == version {
			return m.sql, true
		}
	}
	return "", false
}
