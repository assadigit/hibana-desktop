package store

// The delta-page apply (S14 — SYNC.md §3–§4 + spec §8.4): ONE page of
// GET /api/sync/changes lands in ONE SQLite transaction, in this order:
//
//	upserts  the delta collections in parent-first order (projects before
//	         strategies before sprints before dev_tasks — the v4-era tables
//	         still carry their FKs, so children must not arrive before
//	         parents; defer_foreign_keys=ON is the belt for same-page
//	         ordering the order cannot express);
//	sets     the whole-table families, replaced set-by-set — a local row
//	         with an UNSYNCED OUTBOX ENTRY is PRESERVED (spec §8.4: never
//	         overwrite a row that has an unsynced outbox entry), and the
//	         served rows insert with ON CONFLICT DO NOTHING so a preserved
//	         row is never clobbered (the next pull after the op drains
//	         reconciles);
//	tombs    the tombstone phase per SYNC.md §4 (newer-upsert-wins,
//	         soft-deleted rows stay, unmirrored entities ignored, the
//	         delete-vs-edit conflict rule);
//	aging    local trash rows older than the server's own 7-day retention
//	         are swept (SYNC.md §4's design note, the "age out" option);
//	state    on the FINAL page (next_cursor null) the scope's watermark
//	         (cursor = the pull's server_time) lands IN THIS transaction —
//	         SYNC.md §3's "store server_time as the new watermark only
//	         after the whole page set is applied".
//
// The outbox seam (the §8.4 rule) is checked at apply time, in the same
// transaction: the dirty map is read from the outbox INSIDE the tx, so the
// "row has an unsynced outbox entry" verdict is consistent with the writes
// it governs. A standing outbox row in ANY state (pending / inflight /
// dead) counts as unsynced work — a dead row is exactly as un-landed as a
// pending one, and Retry can revive it at any time.
//
// Rows arrive as map[string]any (the wire JSON decoded); unknown keys are
// ignored ("clients ignore unknown keys", SYNC.md §6) and every applied
// column comes from a compile-time allow-list — the same lists the drift
// gate pins to the server's delta-collections.ts.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// jsonUnmarshalString is json.Unmarshal over a string payload (the local
// one-line form the overlay/payload readers share).
func jsonUnmarshalString(payload string, v any) error {
	return json.Unmarshal([]byte(payload), v)
}

// DeltaTombstone is one wire tombstone: "row <entity_id> left table
// <entity> at <deleted_at>" (SYNC.md §1).
type DeltaTombstone struct {
	Entity    string `json:"entity"`
	EntityID  string `json:"entity_id"`
	DeletedAt string `json:"deleted_at"`
}

// DeltaPage is one decoded page of upserts + tombstones (server_time and
// the cursor are the engine's bookkeeping, not the store's).
type DeltaPage struct {
	Upserts    map[string][]map[string]any `json:"upserts"`
	Tombstones []DeltaTombstone            `json:"tombstones"`
}

// DeltaApplyResult reports what one page's apply did (the Sync sheet's and
// the round's counts ride these).
type DeltaApplyResult struct {
	Upserted        int      // delta rows upserted (incl. rebased ones)
	SetsReplaced    int      // whole-table sets replaced
	SetRows         int      // rows carried by those sets
	Deleted         int      // rows removed by tombstones (hard deletes)
	Tombstones      int      // tombstones applied (incl. no-op belt rows)
	SkippedDirty    int      // rows kept local (an unsynced outbox entry owns them)
	Conflicts       []string // "entity id" — delete-vs-edit rows now in conflicts
	ChangedOnServer []string // "entity id" — locally-dirty items the server moved past their base
	TrashAgedOut    int      // local trash rows swept by the 7-day retention
}

// ---------------------------------------------------------------------------
// The served column allow-lists (delta-collections.ts — the drift gate's
// contract; TestDeltaColumnListsPinsServedContract walks these against the
// source tree).
// ---------------------------------------------------------------------------

// deltaUpsertOrder is the parent-first apply order for the delta
// collections (SYNC.md §2's tables; parents before children because the
// v4-era kanban tables kept their FKs — strategies reference projects,
// sprints reference strategies).
var deltaUpsertOrder = []string{"projects", "strategies", "sprints", "dev_tasks",
	"sadhana_tasks", "quick_notes", "note_folders", "vault_notes"}

// deltaColumns pins each delta collection's served column set.
var deltaColumns = map[string][]string{
	"projects": {"id", "user_id", "title", "description", "type", "status", "sort_order",
		"latest_note", "progress_percent", "archived_state", "client_name", "due_date",
		"reminders_enabled", "folder_id", "logo_path", "cover_shot_id", "pinned_at",
		"created_at", "updated_at", "deleted_at"},
	"dev_tasks": {"id", "project_id", "title", "status", "priority", "category_id",
		"sprint_id", "sort_order", "created_at", "done_at", "start_at", "end_at",
		"search_tags", "updated_at", "due_at", "due_origin_at"},
	"sprints": {"id", "project_id", "name", "started_at", "ended_at", "created_at",
		"is_draft", "version", "description", "status", "emoji", "due_at",
		"due_origin_at", "updated_at", "strategy_id"},
	"strategies": {"id", "project_id", "name", "description", "priority", "status",
		"emoji", "sort_order", "created_at", "updated_at"},
	"sadhana_tasks": {"id", "user_id", "quadrant", "title", "emoji", "fuzzy",
		"due_date", "due_time", "done", "deleted_at", "pinned", "cleared_at",
		"position", "progress", "note", "recurring", "recur_type", "recur_config",
		"recur_last", "created_at", "updated_at"},
	"quick_notes": {"id", "user_id", "kind", "title", "content", "deleted_at",
		"created_at", "updated_at", "project_id", "sort_order", "color", "note_date",
		"sticky", "done"},
	"note_folders": {"id", "user_id", "parent_id", "name", "sort_order",
		"created_at", "updated_at", "icon"},
	"vault_notes": {"id", "user_id", "folder_id", "title", "content", "tags",
		"starred", "deleted_at", "created_at", "updated_at", "icon", "sort_order"},
}

// deltaTableFamily maps the served collection name to the outbox entity
// family that addresses the same rows (decision 54's vocabulary: dev_tasks
// rows are addressed by "devtask.*" ops, projects by "project.*", …).
var deltaTableFamily = map[string]string{
	"projects": "project", "dev_tasks": "devtask", "sprints": "sprint",
	"strategies": "strategy", "sadhana_tasks": "sadhana_task",
	"quick_notes": "quick_note", "note_folders": "note_folder",
	"vault_notes": "vault_note",
}

// deltaPK is each upsert table's conflict key (single-column ids everywhere).
var deltaPK = map[string]string{
	"projects": "id", "dev_tasks": "id", "sprints": "id", "strategies": "id",
	"sadhana_tasks": "id", "quick_notes": "id", "note_folders": "id",
	"vault_notes": "id",
}

// wholeSets is the whole-table family registry (SYNC.md §2) with each
// family's preserve rule expressed over the dirty map:
//
//	singleton tables (tags, categories, screenshots, project_archives,
//	  spark_folders): preserve the local row whose id a queued op of the
//	  family addresses (entity_id == id, or the composite's tail for the
//	  archive family's "projectId:archiveId" convention);
//	project_categories: preserve EVERY row of a project that has a queued
//	  "project.categor*" op (the set/add verbs restating that project's
//	  set — entity_id == the project for .set, payload.project_id for the
//	  per-project add);
//	dev_task_tags / dev_task_deps: preserve the link rows whose composite
//	  key a queued "devtask.tag"/"devtask.dep" op addresses (decision 54's
//	  "taskId:tagId" / "blockedId:blockerId" composites);
//	the todo/notes whole families (sadhana_*, quadrant names, the marker):
//	  plain replace — their offline write verbs are S19+ families; the
//	  generic seam switches on the moment those families exist.
type wholeSet struct {
	table string   // the mirror table
	cols  []string // the served column set (pinned)
	pk    []string // the conflict key columns
	scope string   // the scope whose first page carries the set
}

var wholeSets = []wholeSet{
	{table: "tags", cols: []string{"id", "user_id", "name", "color", "usage_count", "created_at"}, pk: []string{"id"}, scope: "kanban"},
	{table: "categories", cols: []string{"id", "user_id", "name", "color_fill", "color_text", "is_archived", "created_at"}, pk: []string{"id"}, scope: "kanban"},
	{table: "project_categories", cols: []string{"project_id", "category_id"}, pk: []string{"project_id", "category_id"}, scope: "kanban"},
	{table: "project_tags", cols: []string{"project_id", "tag_id"}, pk: []string{"project_id", "tag_id"}, scope: "kanban"},
	{table: "dev_task_tags", cols: []string{"task_id", "tag_id"}, pk: []string{"task_id", "tag_id"}, scope: "kanban"},
	{table: "dev_task_deps", cols: []string{"blocker_task_id", "blocked_task_id", "created_at"}, pk: []string{"blocker_task_id", "blocked_task_id"}, scope: "kanban"},
	{table: "project_archives", cols: []string{"id", "project_id", "title", "status", "priority", "category_id", "sprint_id", "done_at", "original_created_at", "archived_at", "tags", "sprint_name_snapshot"}, pk: []string{"id"}, scope: "kanban"},
	{table: "screenshots", cols: []string{"id", "project_id", "github_path", "mime_type", "caption", "created_at", "resolved", "task_id", "bytes", "filename"}, pk: []string{"id"}, scope: "kanban"},
	{table: "sadhana_tags", cols: []string{"task_id", "tag"}, pk: []string{"task_id", "tag"}, scope: "todo"},
	{table: "sadhana_updates", cols: []string{"id", "task_id", "text", "created_at"}, pk: []string{"id"}, scope: "todo"},
	{table: "sadhana_recur_history", cols: []string{"id", "task_id", "completed_on", "created_at"}, pk: []string{"id"}, scope: "todo"},
	{table: "sadhana_quadrant_names", cols: []string{"user_id", "quadrant", "name", "subtitle", "icon_id", "accent_color"}, pk: []string{"user_id", "quadrant"}, scope: "todo"},
	{table: "sync_state_markers", cols: []string{"marker", "updated_at", "quadrant_order"}, pk: []string{"marker"}, scope: "todo"},
	{table: "spark_folders", cols: []string{"id", "user_id", "name", "sort_order", "created_at", "icon", "color_fill", "color_text", "banner_path"}, pk: []string{"id"}, scope: "ideas"},
}

// wholeSingletonFamily names the singleton whole tables whose rows an outbox
// family addresses by id (the preserve seam).
var wholeSingletonFamily = map[string]string{
	"tags": "tag", "categories": "category", "screenshots": "screenshot",
	"project_archives": "archive", "spark_folders": "spark_folder",
}

// ---------------------------------------------------------------------------
// The dirty map — the outbox read inside the apply transaction.
// ---------------------------------------------------------------------------

// dirtyEntry is one queued op that owns a mirrored row's local truth.
type dirtyEntry struct {
	family  string  // the entity family ("devtask", "devtask.tag", …)
	verb    string  // the op's verb ("create", "patch", "delete", …)
	id      string  // entity_id verbatim
	payload string  // the request body (patches overlay this)
	base    *string // base_updated_at (nil = unknown)
}

// dirtyMap reads every standing outbox row (pending / inflight / dead — all
// of it is un-landed work) keyed family → entity_id → entry. Reading inside
// the apply transaction is the §8.4 seam: the "row has an unsynced outbox
// entry" verdict cannot race the enqueue path (writeMu serializes both).
func dirtyMap(ctx context.Context, tx *sql.Tx) (map[string]map[string]dirtyEntry, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT entity, entity_id, payload, base_updated_at FROM outbox`)
	if err != nil {
		return nil, fmt.Errorf("store: delta apply: read outbox: %w", err)
	}
	defer rows.Close()
	out := map[string]map[string]dirtyEntry{}
	for rows.Next() {
		var entity, entityID, payload string
		var base sql.NullString
		if err := rows.Scan(&entity, &entityID, &payload, &base); err != nil {
			return nil, fmt.Errorf("store: delta apply: scan outbox: %w", err)
		}
		family, verb, _ := splitEntity(entity)
		if family == "" || entityID == "" {
			continue
		}
		if out[family] == nil {
			out[family] = map[string]dirtyEntry{}
		}
		var basePtr *string
		if base.Valid {
			basePtr = &base.String
		}
		// Last op for an address wins the map slot — FIFO order means the
		// newest op is the one whose local truth the row holds.
		out[family][entityID] = dirtyEntry{family: family, verb: verb, id: entityID, payload: payload, base: basePtr}
	}
	return out, rows.Err()
}

// bindVal normalizes a JSON-decoded value for binding: bools → 0/1 (SQLite
// has no boolean), integral floats → int64 (encoding/json decodes every
// JSON number as float64), everything else passes through.
func bindVal(v any) any {
	switch t := v.(type) {
	case bool:
		if t {
			return int64(1)
		}
		return int64(0)
	case float64:
		if t == float64(int64(t)) {
			return int64(t)
		}
		return t
	default:
		return v
	}
}

// upsertRowTx writes one row into table over cols with an ON CONFLICT(pk)
// DO UPDATE over the same cols (idempotent, spec §8.2.4). Missing keys bind
// NULL. col lists are compile-time slices — never caller strings.
func upsertRowTx(ctx context.Context, tx *sql.Tx, table string, cols []string, pk string, row map[string]any) error {
	placeholders := make([]string, len(cols))
	sets := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, c := range cols {
		placeholders[i] = "?"
		sets[i] = c + " = excluded." + c
		args[i] = bindVal(row[c])
	}
	q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT(%s) DO UPDATE SET %s`,
		table, strings.Join(cols, ", "), strings.Join(placeholders, ", "), pk, strings.Join(sets, ", "))
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("store: delta apply: upsert %s: %w", table, err)
	}
	return nil
}

// insertSetRowTx inserts one whole-set row with ON CONFLICT DO NOTHING (a
// preserved local row is never clobbered by the served set).
func insertSetRowTx(ctx context.Context, tx *sql.Tx, table string, cols, pk []string, row map[string]any) error {
	placeholders := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, c := range cols {
		placeholders[i] = "?"
		args[i] = bindVal(row[c])
	}
	q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT(%s) DO NOTHING`,
		table, strings.Join(cols, ", "), strings.Join(placeholders, ", "), strings.Join(pk, ", "))
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("store: delta apply: set row %s: %w", table, err)
	}
	return nil
}

// overlayPatchTx re-applies a queued patch payload onto the fresh row just
// upserted (the §8.4 rebase: "re-apply the local patch on top of the fresh
// row"). Only keys naming real columns of the table apply — the payload is
// the API body, which shares the mirror's column vocabulary; unknown keys
// were already stripped by the API's own validators.
func overlayPatchTx(ctx context.Context, tx *sql.Tx, table, pk string, cols []string, id, payload string) error {
	if payload == "" {
		return nil
	}
	var body map[string]any
	if err := jsonUnmarshalString(payload, &body); err != nil {
		return nil // a non-object payload overlays nothing (never data loss)
	}
	known := map[string]bool{}
	for _, c := range cols {
		known[c] = true
	}
	var sets []string
	var args []any
	for k, v := range body {
		if !known[k] || k == pk {
			continue
		}
		sets = append(sets, k+" = ?")
		args = append(args, bindVal(v))
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	q := fmt.Sprintf(`UPDATE %s SET %s WHERE %s = ?`, table, strings.Join(sets, ", "), pk)
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("store: delta apply: rebase %s %s: %w", table, id, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// ApplyDeltaPage — one page, one transaction.
// ---------------------------------------------------------------------------

// ApplyDeltaPage lands one page of a pull (SYNC.md §3 step 2). final marks
// the last page (next_cursor null): only then does the scope's watermark
// advance — in the SAME transaction, so an applied page set and its cursor
// commit together or not at all. Any error aborts the whole page (pages are
// idempotent; the next pull re-fetches from the unchanged watermark).
func (s *Store) ApplyDeltaPage(ctx context.Context, scope, serverTime string, page DeltaPage, final bool) (*DeltaApplyResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // no-op after a successful Commit

	// Same-page FK ordering belt: sprints reference strategies that can ride
	// the same page later in the walk. Deferred checks move every violation
	// to COMMIT, by which time the parent row exists. REAL violations (rows
	// whose parent is genuinely absent) still fail loudly.
	if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON`); err != nil {
		return nil, fmt.Errorf("store: delta apply: defer fk: %w", err)
	}

	dirty, err := dirtyMap(ctx, tx)
	if err != nil {
		return nil, err
	}

	res := &DeltaApplyResult{}

	// --- the delta upserts, parent-first ---------------------------------
	rowFreshness := map[string]map[string]string{}
	for _, table := range deltaUpsertOrder {
		rows := page.Upserts[table]
		if len(rows) == 0 {
			continue
		}
		if rowFreshness[table] == nil {
			rowFreshness[table] = map[string]string{}
		}
		cols := deltaColumns[table]
		pk := deltaPK[table]
		family := deltaTableFamily[table]
		for _, row := range rows {
			id, _ := row["id"].(string)
			if id == "" {
				continue
			}
			updated, _ := row["updated_at"].(string)
			rowFreshness[table][id] = updated
			if entry, ok := dirty[family][id]; ok {
				// §8.4: never overwrite a row with an unsynced outbox entry
				// without the conflict rules. A patch whose base is known and
				// whose server updated_at moved PAST the base rebases (apply
				// fresh + overlay the patch + flag "changed on server");
				// everything else (no base, an older server row, a create, a
				// verb op) keeps the LOCAL row — the drain lands the op and
				// the next pull reconciles.
				rebase := false
				if entry.verb == "patch" && entry.base != nil && updated != "" && updated > *entry.base {
					rebase = true
				}
				if !rebase {
					res.SkippedDirty++
					continue
				}
				if err := upsertRowTx(ctx, tx, table, cols, pk, row); err != nil {
					return nil, err
				}
				if err := overlayPatchTx(ctx, tx, table, pk, cols, id, entry.payload); err != nil {
					return nil, err
				}
				res.Upserted++
				res.ChangedOnServer = append(res.ChangedOnServer, entityLabel(table, id))
				continue
			}
			if err := upsertRowTx(ctx, tx, table, cols, pk, row); err != nil {
				return nil, err
			}
			res.Upserted++
			if table == "dev_tasks" {
				// The mirror-only effective-deadline triple is derived data
				// the delta never serves; a task row that just moved has
				// inputs that moved, so the stale computed values clear to
				// NULL (the honest "not known locally" — a board pull
				// re-populates them; the Lane B read side (S15) re-derives).
				if _, err := tx.ExecContext(ctx,
					`UPDATE dev_tasks SET effective_due_at = NULL, effective_due_source = NULL, effective_due_origin_at = NULL
					 WHERE id = ?`, id); err != nil {
					return nil, fmt.Errorf("store: delta apply: clear effective deadlines: %w", err)
				}
			}
		}
	}

	// --- the whole-set replaces -------------------------------------------
	for _, set := range wholeSets {
		if set.scope != scope {
			continue
		}
		rows, ok := page.Upserts[set.table]
		if !ok {
			continue // absent = the scope's page never carries it (a served [] still replaces)
		}
		if err := replaceWholeSetTx(ctx, tx, set, rows, dirty); err != nil {
			return nil, err
		}
		res.SetsReplaced++
		res.SetRows += len(rows)
	}

	// --- the tombstones ----------------------------------------------------
	tombstones, deleted, conflicts, err := applyTombstonesTx(ctx, tx, page.Tombstones, rowFreshness, dirty)
	if err != nil {
		return nil, err
	}
	res.Tombstones = tombstones
	res.Deleted = deleted
	res.Conflicts = conflicts

	// --- local trash aging (the 7-day retention, SYNC.md §4's "age out") --
	aged, err := ageTrashTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	res.TrashAgedOut = aged

	// --- the watermark: ONLY on the final page, in THIS transaction --------
	if final {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO sync_state (scope, cursor, last_server_time, last_success_at)
			 VALUES (?, ?, ?, ?)
			 ON CONFLICT(scope) DO UPDATE SET cursor = excluded.cursor,
			   last_server_time = excluded.last_server_time,
			   last_success_at = excluded.last_success_at`,
			scope, serverTime, serverTime, nowISO()); err != nil {
			return nil, fmt.Errorf("store: delta apply: watermark %s: %w", scope, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("store: delta apply: commit: %w", err)
	}
	return res, nil
}

// entityLabel renders "entity id" for the result lists (the sheet quotes them).
func entityLabel(table, id string) string {
	return table + " " + id
}

// SetSyncStateETag records the page-1 validator for a scope (the engine,
// after a completed pull, so the NEXT cadence poll revalidates cheaply —
// SYNC.md §3's ETag note). A targeted UPDATE: the cursor is the apply's to
// write, never this one's.
func (s *Store) SetSyncStateETag(ctx context.Context, scope, etag string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE sync_state SET last_etag = ? WHERE scope = ?`, etag, scope); err != nil {
		return fmt.Errorf("store: set sync state etag %s: %w", scope, err)
	}
	return nil
}

// CountRows is the Sync sheet's per-area counter (SELECT COUNT(*), always
// cheap in SQLite).
func (s *Store) CountRows(ctx context.Context, table string) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count %s: %w", table, err)
	}
	return n, nil
}

// ---------------------------------------------------------------------------
// The whole-set replace with the preserve rules (the §8.4 seam for sets).
// ---------------------------------------------------------------------------

// replaceWholeSetTx: DELETE the local set EXCEPT the rows an unsynced op
// owns, then INSERT the served rows with ON CONFLICT DO NOTHING (preserved
// rows stand; the op drains and the next pull reconciles).
func replaceWholeSetTx(ctx context.Context, tx *sql.Tx, set wholeSet, rows []map[string]any, dirty map[string]map[string]dirtyEntry) error {
	table := set.table
	var preserved []string // singleton ids to keep
	var preservedProjects []string
	var preservedPairs []string // "a:b" composite keys to keep
	var preservedDeps []string  // "blocked:blocker" keys to keep
	if family, ok := wholeSingletonFamily[table]; ok {
		for id := range dirty[family] {
			preserved = append(preserved, id)
			if i := strings.IndexByte(id, ':'); i > 0 {
				preserved = append(preserved, id[i+1:]) // the archive family's "projectId:archiveId" tail
			}
		}
	}
	switch table {
	case "project_categories":
		// A queued set/add for project P owns P's whole local set.
		for family, byID := range dirty {
			if family != "project.categories" && family != "project.category" {
				continue
			}
			for _, e := range byID {
				preservedProjects = append(preservedProjects, e.id)
				if pid, ok := payloadKey(e.payload, "project_id"); ok {
					preservedProjects = append(preservedProjects, pid)
				}
			}
		}
	case "project_tags":
		for _, e := range dirty["project.tag"] {
			preservedPairs = append(preservedPairs, e.id)
		}
	case "dev_task_tags":
		for _, e := range dirty["devtask.tag"] {
			if strings.Contains(e.id, ":") {
				preservedPairs = append(preservedPairs, e.id) // "taskId:tagId"
			}
		}
	case "dev_task_deps":
		for _, e := range dirty["devtask.dep"] {
			if strings.Contains(e.id, ":") {
				preservedDeps = append(preservedDeps, e.id) // "blockedId:blockerId"
			}
		}
	}

	switch {
	case len(preserved) > 0:
		holders := make([]string, len(preserved))
		for i := range preserved {
			holders[i] = "?"
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+table+` WHERE id NOT IN (`+strings.Join(holders, ", ")+`)`,
			anyArgs(preserved)...); err != nil {
			return fmt.Errorf("store: delta apply: replace %s: delete: %w", table, err)
		}
	case len(preservedProjects) > 0:
		holders := make([]string, len(preservedProjects))
		for i := range preservedProjects {
			holders[i] = "?"
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+table+` WHERE project_id NOT IN (`+strings.Join(holders, ", ")+`)`,
			anyArgs(preservedProjects)...); err != nil {
			return fmt.Errorf("store: delta apply: replace %s: delete: %w", table, err)
		}
	case table == "dev_task_tags" && len(preservedPairs) > 0:
		if err := deleteComposite(ctx, tx, table, `task_id || ':' || tag_id`, preservedPairs); err != nil {
			return err
		}
	case table == "project_tags" && len(preservedPairs) > 0:
		if err := deleteComposite(ctx, tx, table, `project_id || ':' || tag_id`, preservedPairs); err != nil {
			return err
		}
	case table == "dev_task_deps" && len(preservedDeps) > 0:
		if err := deleteComposite(ctx, tx, table, `blocked_task_id || ':' || blocker_task_id`, preservedDeps); err != nil {
			return err
		}
	default:
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
			return fmt.Errorf("store: delta apply: replace %s: delete: %w", table, err)
		}
	}

	for _, row := range rows {
		if err := insertSetRowTx(ctx, tx, table, set.cols, set.pk, row); err != nil {
			return err
		}
	}
	return nil
}

// deleteComposite removes every link row whose concatenated key is NOT in
// the keep list (the composite preserve).
func deleteComposite(ctx context.Context, tx *sql.Tx, table, concat string, keep []string) error {
	holders := make([]string, len(keep))
	for i := range keep {
		holders[i] = "?"
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM `+table+` WHERE (`+concat+`) NOT IN (`+strings.Join(holders, ", ")+`)`,
		anyArgs(keep)...); err != nil {
		return fmt.Errorf("store: delta apply: replace %s: delete composite: %w", table, err)
	}
	return nil
}

// payloadKey reads one string key off a JSON payload.
func payloadKey(payload, key string) (string, bool) {
	if payload == "" {
		return "", false
	}
	var body map[string]any
	if err := jsonUnmarshalString(payload, &body); err != nil {
		return "", false
	}
	if v, ok := body[key].(string); ok && v != "" {
		return v, true
	}
	return "", false
}

func anyArgs(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// CountSparks counts the ideas (projects carrying status='spark' — the
// Ideas area's row count for the Sync sheet).
func (s *Store) CountSparks(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects WHERE status = 'spark'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count sparks: %w", err)
	}
	return n, nil
}

// CountLiveProjects counts the non-deleted mirror projects (the switcher's
// count for the Sync sheet).
func (s *Store) CountLiveProjects(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects WHERE deleted_at IS NULL`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count live projects: %w", err)
	}
	return n, nil
}

// RawQueryRow is the scenario harness's read-only one-row accessor: it scans
// one SELECT's first row into dest (sql.ErrNoRows flows back to the caller).
// The harness asserts mirror truth with ad-hoc probes; production reads go
// through the typed DAOs (never this).
func (s *Store) RawQueryRow(ctx context.Context, query string, args []any, dest ...any) error {
	return s.db.QueryRowContext(ctx, query, args...).Scan(dest...)
}
