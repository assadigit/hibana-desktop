package store

// The tombstone phase of the delta apply (SYNC.md §4 + spec §8.4's
// delete-vs-edit rule), plus the conflict-support surface the Sync sheet's
// actions ride (GetConflict / DeleteMirroredEntity / DropOutboxFamily).
//
// The sequencing rule, verbatim from SYNC.md §4:
//
//      apply a tombstone only when it is NEWER than what you hold. Keep a
//      mirrored row if a LATER upsert re-served it (restores stamp a fresh
//      updated_at), and keep a SOFT-deleted row (it carries its own deleted_at —
//      it belongs in the trash view, not the void); a tombstone removes a row
//      only when no upsert of that row survived past the tombstone's moment.
//
// The delete-vs-edit rule (spec §8.4 / S6): when the row has an unsynced
// EDIT queued (a patch op), the deletion becomes a CONFLICT instead —
// AddConflict with the local copy (Restore-as-new re-creates from it),
// the row is KEPT locally, and the queued patch ops for the item are
// dropped (their target is gone server-side; they would 404 at drain).
// A queued DELETE op matches the tombstone's own intent: the row goes and
// the op is dropped with it (the outcome is already achieved). A whole
// page's work is one transaction — the conflict row, the row removal and
// the watermark commit together or not at all.
//
// Unmirrored entities (users, machinery) are ignored —
// tombstones are not scope-filtered, so kanban-scope pulls see note
// tombstones too (SYNC.md §4). [M16: backlog_doc left this set — the
// reports family's tables are mirrored since v10.]

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// tombstoneTable maps the delta-family entity names to their mirror
// tables (the vocabulary from hibana-source's TombstoneEntity union).
var tombstoneTable = map[string]string{
	"dev_task": "dev_tasks", "sprint": "sprints", "strategy": "strategies",
	"project": "projects", "sadhana_task": "sadhana_tasks",
	"quick_note": "quick_notes", "note_folder": "note_folders",
	"vault_note": "vault_notes", "spark_folder": "spark_folders",
	// M13 (the clients round's desktop half): the M12 server kinds flip from
	// delta_tombstones' ignored default arm to the APPLY arms — the two
	// hard-DELETE seams' tombstones (module.ts, same-tx + pre-read-gated) now
	// remove the mirrored rows. The flip rides its own test; the tombstones are
	// NOT scope-filtered (SYNC.md §4), so even a five-scope-era pull already
	// RECEIVED them — pre-M13 the default arm silently ignored them.
	"task": "tasks", "payment": "payments",
	// M16 (the reports round's desktop half): the reports family's two kinds
	// flip from the ignored default arm to the APPLY arms — the hurdle DELETE
	// seam's tombstone (core/hurdles.ts, same-tx + pre-read-gated, the M16
	// source round) + the backlog_doc DELETE's S04-era tombstone now remove
	// the mirrored rows. The same live-proof shape as the M13 flip: the
	// tombstones are NOT scope-filtered (SYNC.md §4), so even a six-scope-era
	// pull already RECEIVES them — pre-M16 the default arm silently ignored
	// them (the recorded "Unmirrored entities (backlog_doc, …) are ignored"
	// line closes here).
	"hurdle": "hurdles", "backlog_doc": "backlog_docs",
	// M17: the canvas family's tombstone — the 7-day sweep's seam (the
	// source's M17 round: pre-read-gated, same-tx, deletedAt = the row's
	// own updated_at). The apply walks the default arms: the local row's
	// updated_at is its moment (a newer local edit survives — the
	// resurrect semantic the web's own long-offline flush has); the
	// sweep's tombstone deletes a stale live row and converges the
	// missed-window desktop.
	"canvas_element": "canvas_elements",
	// M22 (the mirror-v12 round's desktop half): the detail family's ONE new
	// kind — links' explicit hard-DELETE seam (the source's M21 round:
	// pre-read-gated, same-tx, the hurdles pattern). The flip from the ignored
	// default arm to the APPLY arms rides this round's battery; the tombstone
	// is NOT scope-filtered (SYNC.md Â§4), so even an eight-scope-era pull
	// already RECEIVES it — pre-M22 the default arm silently ignored it.
	// (screenshots' own 'screenshot' kind stays in the belt-and-braces
	// whole-set arm below — its deletes' S25-era tombstones already landed
	// there; history has NO kind of its own: append-only, the cascade rides
	// the project tombstone.)
	"link": "links",
	// THE TWIN PORT (WEB-8..WEB-12): the Link Dump family's kind — the
	// WEB-3 route's hard-DELETE seam (linkdump.ts, same-tx with the row
	// removal + the clear arm's per-row writes; the Undo re-POST restores
	// the SAME id, so the mirror converges on either side of the
	// delete-restore window). The flip from the ignored default arm to the
	// APPLY arms rides this port's battery; the tombstone is NOT
	// scope-filtered (SYNC.md §4), so every scope-era pull already RECEIVED
	// it — pre-port the default arm silently ignored it.
	"link_dump": "link_dumps",
}

// tombstoneFamily maps the entity names to the outbox family that
// addresses the same rows (decision 54: only the Kanban's dev_task is
// spelled "devtask"; every other family keeps the entity spelling).
var tombstoneFamily = map[string]string{
	"dev_task": "devtask", "sprint": "sprint", "strategy": "strategy",
	"project": "project", "sadhana_task": "sadhana_task",
	"quick_note": "quick_note", "note_folder": "note_folder",
	"vault_note": "vault_note", "spark_folder": "spark_folder",
	// M13: the clients family's names — rung 3's write families must adopt
	// these spellings (decision 54's law: the entity spelling); no op family
	// exists yet, so the delete-vs-edit seam reads these rows clean today.
	"task": "task", "payment": "payment",
	// M16: the reports family's names, reserved the same way (no outbox
	// family writes them this round — the reports round is READ-tier; the
	// write families are a future rung, and the delete-vs-edit seam will
	// read these rows clean until then).
	"hurdle": "hurdle", "backlog_doc": "backlog_doc",
	// M17: the canvas family's outbox spelling — the Lane B sync arm's
	// per-element ops (canvas_element.sync, the document-table conflict
	// model's keep-local-until-drain seam).
	"canvas_element": "canvas_element",
	// M22: the detail family's write spelling — links' offline writes
	// (create/patch/delete, this round's Lane B arms) spell themselves "link"
	// (the tombstone kind's own name, decision 54's law).
	"link": "link",
	// THE TWIN PORT (WEB-8..WEB-12): the Link Dump family's write spelling
	// — the offline captures/deletes/clears spell themselves "link_dump"
	// (the tombstone kind's own name, the family's registered spelling on
	// both maps; deltaTableFamily's link_dumps twin).
	"link_dump": "link_dump",
}

// softDeleteTables carry a deleted_at column (the trash-visible families).
var softDeleteTables = map[string]bool{
	"projects": true, "sadhana_tasks": true, "quick_notes": true, "vault_notes": true,
}

// trashRetention mirrors the server's own 7-day trash purge (runPurge) —
// the local trash ages out on the same clock so the sheet never lists rows
// the server already purged (SYNC.md §4's "age out" option, chosen over
// accepting the residue).
const trashRetention = 7 * 24 * time.Hour

// applyTombstonesTx walks one page's tombstones. rowFreshness carries this
// page's upserts' updated_at per table (the newer-upsert-wins input).
// Returns (processed, deletedRows, conflictLabels).
func applyTombstonesTx(ctx context.Context, tx *sql.Tx, tombstones []DeltaTombstone,
	rowFreshness map[string]map[string]string, dirty map[string]map[string]dirtyEntry,
) (processed, deleted int, conflicts []string, err error) {
	for _, t := range tombstones {
		table, mirrored := tombstoneTable[t.Entity]
		if !mirrored {
			switch t.Entity {
			case "dev_task_tag":
				// The composite link row: "taskId:tagId" (the tombstone
				// precedent's shape — UUIDs contain no colons).
				if task, tag, ok := splitTombstoneID(t.EntityID); ok {
					if _, derr := tx.ExecContext(ctx,
						`DELETE FROM dev_task_tags WHERE task_id = ? AND tag_id = ?`, task, tag); derr != nil {
						return 0, 0, nil, fmt.Errorf("store: tombstone dev_task_tag: %w", derr)
					}
					processed++
				}
			case "tag", "category", "screenshot", "project_archive",
				"sadhana_update", "sadhana_recur_history", "sadhana_quadrant_name":
				// Belt-and-braces: the whole set already swept the row —
				// the delete is idempotent insurance for the families'
				// tombstones riding a page whose set the seam preserved.
				var tbl, idCol string
				switch t.Entity {
				case "tag":
					tbl, idCol = "tags", "id"
				case "category":
					tbl, idCol = "categories", "id"
				case "screenshot":
					tbl, idCol = "screenshots", "id"
				case "project_archive":
					tbl, idCol = "project_archives", "id"
				case "sadhana_update":
					tbl, idCol = "sadhana_updates", "id"
				case "sadhana_recur_history":
					tbl, idCol = "sadhana_recur_history", "id"
				case "sadhana_quadrant_name":
					// entity_id is the quadrant number; the mirror is
					// single-account, so the quadrant alone keys the row.
					tbl, idCol = "sadhana_quadrant_names", "quadrant"
				}
				if tbl != "" {
					if _, derr := tx.ExecContext(ctx, `DELETE FROM `+tbl+` WHERE `+idCol+` = ?`, t.EntityID); derr != nil {
						return 0, 0, nil, fmt.Errorf("store: tombstone %s: %w", t.Entity, derr)
					}
					processed++
				}
			default:
				// backlog_doc and every unmirrored entity — ignored.
			}
			continue
		}

		processed++
		id := t.EntityID

		// Newer-upsert-wins: an upsert of this row rode this page at or
		// past the tombstone's moment (a restore, or the soft delete's own
		// echo — the row's updated_at and the tombstone's deleted_at are
		// the SAME write) — the row stays.
		if fresh, ok := rowFreshness[table][id]; ok && fresh >= t.DeletedAt {
			continue
		}
		// The local row's own moments, APART (the M38 stamp-race seam): the
		// TRASH moment (a SERVER stamp — the tombstone's own clock) and the
		// UPDATE moment (a SERVER stamp for served rows; a LOCAL clock
		// moment once a queued edit has bumped it — never comparable
		// against the server's tombstone).
		trashStamp, updateStamp, exists, serr := localRowPartsTx(ctx, tx, table, id)
		if serr != nil {
			return 0, 0, nil, serr
		}
		if !exists {
			continue // gone already
		}
		// The trash view keeps a locally soft-deleted row whose own trash
		// moment is at/after the tombstone's (the soft delete's own echo is
		// the SAME write) — the queued-patch verdict below never reaches it
		// (the echo law, unchanged).
		if trashStamp != "" && trashStamp >= t.DeletedAt {
			continue
		}

		// A STANDING unresolved conflict already owns this item: the
		// delete-vs-edit verdict was rendered (an earlier scope's apply of
		// this same page, or an earlier pull — tombstones are not
		// scope-filtered, SYNC.md §4) and the row is kept for its
		// Restore-as-new / Discard. A re-processed tombstone must not
		// hard-delete what the conflict kept.
		if standing, serr := hasUnresolvedConflictTx(ctx, tx, t.Entity, id); serr == nil && standing {
			continue
		}

		// Delete-vs-edit (§8.4): an unsynced queued op for the item
		// changes the verdict.
		family := tombstoneFamily[t.Entity]
		entry, entryOK := dirty[family][id]
		patchDirty := entryOK && entry.verb == "patch"
		// A fresher SERVED state survives the tombstone — every NON-patch
		// row (its stamp is a server moment, the same clock as the
		// tombstone; the pre-M38 skip's update half, the trash half now
		// guarded above). A patch-dirty row's stamp is its LOCAL edit
		// moment — that cross-clock comparison is exactly the
		// suppressed-verdict class (the same-millisecond CI flake + the
		// user-clock-skew product seam, RECON §71); its verdict is the
		// base comparison below instead.
		if !patchDirty && updateStamp >= t.DeletedAt {
			continue
		}
		if patchDirty {
			// THE M38 SAME-CLOCK VERDICT (D-186/D-187): the tombstone vs
			// THE EDIT'S BASE — both SERVER moments (the same pair the
			// rebase arm compares), never the local row's edit stamp. A
			// tombstone at/after the base postdates the state the edit was
			// built on: the delete applies — the conflict arm renders it
			// (never lose the edit silently). A tombstone strictly older
			// than the base is stale (a restore already re-served the row
			// past that delete): the row and its queued patch stand, and
			// the patch drains onto the restored row.
			if entry.base == nil || *entry.base <= t.DeletedAt {
				// The local edit is unsynced and the server deleted the row —
				// never lose the edit silently: record the conflict (deduped),
				// keep the row for Restore-as-new, drop the moot patch ops.
				{
					payload, perr := localRowJSONTx(ctx, tx, table, deltaColumns[table], id)
					if perr != nil {
						return 0, 0, nil, perr
					}
					// The local copy must carry the LOCAL EDIT (the row plus the
					// queued patch's fields — the same overlay the rebase
					// applies): Restore-as-new re-creates the edited truth, never
					// the stale pre-edit row (spec §8.4: never lose the edit).
					payload = overlayOntoJSON(payload, entry.payload)
					if _, ierr := tx.ExecContext(ctx,
						`INSERT INTO conflicts (entity, entity_id, reason, local_payload, base_updated_at, detected_at)
                                                 VALUES (?, ?, ?, ?, ?, ?)`,
						t.Entity, id, "deleted_on_server", payload, entry.base, nowISO()); ierr != nil {
						return 0, 0, nil, fmt.Errorf("store: tombstone conflict %s %s: %w", t.Entity, id, ierr)
					}
					conflicts = append(conflicts, t.Entity+" "+id)
				}
				if _, derr := tx.ExecContext(ctx,
					`DELETE FROM outbox WHERE entity LIKE ? AND entity_id = ?`, family+".%", id); derr != nil {
					return 0, 0, nil, fmt.Errorf("store: tombstone drop moot ops %s %s: %w", family, id, derr)
				}
				continue
			}
			continue // the STALE tombstone (older than the edit's base): the
			// row + its queued patch stand — the patch drains onto the
			// restored row.
		}
		if entryOK && entry.verb == "delete" {
			// The queued delete never landed, but the server deleted the
			// row anyway (another client): the outcome is achieved — the
			// row goes and the op goes with it.
			if _, derr := tx.ExecContext(ctx,
				`DELETE FROM outbox WHERE entity LIKE ? AND entity_id = ?`, family+".%", id); derr != nil {
				return 0, 0, nil, fmt.Errorf("store: tombstone drop delete op %s %s: %w", family, id, derr)
			}
		}

		if derr := deleteMirroredEntityTx(ctx, tx, t.Entity, id); derr != nil {
			return 0, 0, nil, derr
		}
		deleted++
	}
	return processed, deleted, conflicts, nil
}

// noStampTables carry NO updated_at column (the WHOLE-TABLE families —
// spark_folders, 0037+0056+0063: the reason they are whole-table is that no
// trustworthy stamp exists). The S24 find: the tombstone reader crashed
// ("no such column: updated_at") on the first server-side spark-folder
// delete. Their rows have no own moment — the sequencer reads "" (an
// absent row reads exists=false), so a server tombstone ALWAYS wins over
// whatever local row a queued op still owns; decision 86's verb-aware
// whole-set seam owns the pre-drain protection instead.
var noStampTables = map[string]bool{
	"spark_folders": true,
}

// localRowPartsTx reads the row's own moments APART (the M38 stamp-race
// seam): the TRASH moment (COALESCE(deleted_at, ”) — "" when the row is
// not locally soft-deleted or the family has no trash) and the UPDATE
// moment (COALESCE(updated_at, ”) — nullable on the kanban tables). A set
// deleted_at is a SERVER trash moment (the tombstone's own clock — the
// echo/view law); a queued local edit's updated_at is a LOCAL clock moment
// (never comparable against the server's tombstone — the delete-vs-edit
// verdict decides by the edit's BASE instead, the M38 same-clock law).
func localRowPartsTx(ctx context.Context, tx *sql.Tx, table, id string) (trashStamp, updateStamp string, exists bool, err error) {
	var q string
	switch {
	case noStampTables[table]:
		q = `SELECT '' FROM ` + table + ` WHERE id = ?`
	case softDeleteTables[table]:
		q = `SELECT COALESCE(deleted_at, ''), COALESCE(updated_at, '') FROM ` + table + ` WHERE id = ?`
	default:
		q = `SELECT '', COALESCE(updated_at, '') FROM ` + table + ` WHERE id = ?`
	}
	var deletedAt, updatedAt string
	var rerr error
	if noStampTables[table] {
		rerr = tx.QueryRowContext(ctx, q, id).Scan(&deletedAt) // "" — no own moment
	} else {
		rerr = tx.QueryRowContext(ctx, q, id).Scan(&deletedAt, &updatedAt)
	}
	if rerr == sql.ErrNoRows {
		return "", "", false, nil
	}
	if rerr != nil {
		return "", "", false, fmt.Errorf("store: tombstone read %s %s: %w", table, id, rerr)
	}
	return deletedAt, updatedAt, true, nil
}

// overlayOntoJSON merges a queued patch payload's fields onto a captured
// local-row JSON (the conflict copy's edit overlay). Non-object payloads
// overlay nothing (never a data loss).
func overlayOntoJSON(rowJSON, patchJSON string) string {
	if rowJSON == "" || patchJSON == "" {
		return rowJSON
	}
	var row, patch map[string]any
	if err := json.Unmarshal([]byte(rowJSON), &row); err != nil {
		return rowJSON
	}
	if err := json.Unmarshal([]byte(patchJSON), &patch); err != nil {
		return rowJSON
	}
	for k, v := range patch {
		row[k] = v
	}
	b, err := json.Marshal(row)
	if err != nil {
		return rowJSON
	}
	return string(b)
}

// splitTombstoneID splits a composite entity_id on the first ':' (the
// sync package's splitID shape, store-local).
func splitTombstoneID(id string) (a, b string, ok bool) {
	if i := strings.IndexByte(id, ':'); i > 0 && i < len(id)-1 {
		return id[:i], id[i+1:], true
	}
	return "", "", false
}

// localRowJSONTx serializes one row over the served column set (the local
// copy a conflict's Restore-as-new re-creates from).
func localRowJSONTx(ctx context.Context, tx *sql.Tx, table string, cols []string, id string) (string, error) {
	q := `SELECT ` + strings.Join(cols, ", ") + ` FROM ` + table + ` WHERE id = ?`
	vals := make([]any, len(cols))
	dest := make([]any, len(cols))
	for i := range dest {
		dest[i] = &vals[i] // scan into the interface slot (database/sql's pattern)
	}
	if err := tx.QueryRowContext(ctx, q, id).Scan(dest...); err != nil {
		return "", fmt.Errorf("store: local row %s %s: %w", table, id, err)
	}
	row := map[string]any{}
	for i, c := range cols {
		switch t := vals[i].(type) {
		case nil:
			// NULL stays absent (a restore payload omits cleared fields).
		case string:
			if t == "" && nullableColumn(c) {
				continue
			}
			row[c] = t
		case []byte:
			row[c] = string(t)
		case int64:
			row[c] = t
		case float64:
			row[c] = t
		default:
			row[c] = fmt.Sprintf("%v", vals[i])
		}
	}
	b, err := json.Marshal(row)
	if err != nil {
		return "", fmt.Errorf("store: local row marshal %s %s: %w", table, id, err)
	}
	return string(b), nil
}

// nullableColumn reports whether an empty string value means NULL-ish for
// the restore payload (columns that clear to empty rather than NULL are
// kept; the delta's nullable columns ride NULL).
func nullableColumn(c string) bool {
	switch c {
	case "title", "name", "description", "status", "priority", "type", "progress",
		"note", "content", "tags", "emoji", "search_tags", "latest_note", "color",
		"color_fill", "color_text", "kind", "recur_config", "quadrant_order":
		return false
	default:
		return true
	}
}

// hasUnresolvedConflictTx is the conflict dedupe (a re-served tombstone
// within the 5s overlap window must not stack a second row).
func hasUnresolvedConflictTx(ctx context.Context, tx *sql.Tx, entity, entityID string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM conflicts WHERE entity = ? AND entity_id = ? AND resolved_at IS NULL LIMIT 1`,
		entity, entityID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: conflict dedupe %s %s: %w", entity, entityID, err)
	}
	return true, nil
}

// ageTrashTx sweeps local trash rows past the server's 7-day retention
// (runPurge hard-deletes them server-side WITHOUT a new tombstone — S04's
// no-double-write; the local trash must not outlive the server's).
func ageTrashTx(ctx context.Context, tx *sql.Tx) (int, error) {
	cutoff := time.Now().UTC().Add(-trashRetention).Format(isoLayout)
	total := 0
	for _, table := range []string{"sadhana_tasks", "quick_notes", "vault_notes"} {
		res, err := tx.ExecContext(ctx,
			`DELETE FROM `+table+` WHERE deleted_at IS NOT NULL AND deleted_at < ?`, cutoff)
		if err != nil {
			return 0, fmt.Errorf("store: age trash %s: %w", table, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			total += int(n)
		}
	}
	return total, nil
}

// tombstoneStmt is one child-sweep statement (args bind its placeholders).
type tombstoneStmt struct {
	q    string
	args []any
}

// deleteMirroredEntityTx removes one entity's row AND its mirror children
// (the v4-era kanban tables carry no project-FKs on dev_tasks/sprints, so
// a project's children are swept explicitly; dev_task_deps and strategies
// cascade through their real FKs).
func deleteMirroredEntityTx(ctx context.Context, tx *sql.Tx, entity, id string) error {
	var stmts []tombstoneStmt
	switch entity {
	case "dev_task":
		stmts = []tombstoneStmt{
			{`DELETE FROM dev_task_tags WHERE task_id = ?`, []any{id}},
			{`DELETE FROM local_grace_tasks WHERE id = ?`, []any{id}},
			// dev_task_deps cascade through the FK.
			{`DELETE FROM dev_tasks WHERE id = ?`, []any{id}},
		}
	case "project":
		stmts = []tombstoneStmt{
			{`DELETE FROM dev_task_tags WHERE task_id IN (SELECT id FROM dev_tasks WHERE project_id = ?)`, []any{id}},
			{`DELETE FROM local_grace_tasks WHERE project_id = ?`, []any{id}},
			{`DELETE FROM dev_tasks WHERE project_id = ?`, []any{id}}, // deps cascade
			{`DELETE FROM sprints WHERE project_id = ?`, []any{id}},
			{`DELETE FROM project_archives WHERE project_id = ?`, []any{id}},
			{`DELETE FROM screenshots WHERE project_id = ?`, []any{id}},
			{`DELETE FROM project_categories WHERE project_id = ?`, []any{id}},
			{`DELETE FROM project_tags WHERE project_id = ?`, []any{id}},
			{`DELETE FROM tasks WHERE project_id = ?`, []any{id}}, // M13: the clients family
			{`DELETE FROM payments WHERE project_id = ?`, []any{id}},
			{`DELETE FROM hurdles WHERE project_id = ?`, []any{id}}, // M16: the reports family (the S04 cascade law — the family leaves with its project)
			{`DELETE FROM backlog_docs WHERE project_id = ?`, []any{id}},
			{`DELETE FROM links WHERE project_id = ?`, []any{id}},               // M22: the detail family (the S04 cascade law — the project tombstone covers the children)
			{`DELETE FROM project_history_log WHERE project_id = ?`, []any{id}}, // M22: history never deletes on its own — the cascade alone removes it
			{`DELETE FROM projects WHERE id = ?`, []any{id}},                    // strategies cascade
		}
	case "sprint":
		stmts = []tombstoneStmt{{`DELETE FROM sprints WHERE id = ?`, []any{id}}}
	case "strategy":
		// sprints.strategy_id NULLs through the FK (ON DELETE SET NULL).
		stmts = []tombstoneStmt{{`DELETE FROM strategies WHERE id = ?`, []any{id}}}
	case "tag":
		stmts = []tombstoneStmt{
			{`DELETE FROM dev_task_tags WHERE tag_id = ?`, []any{id}},
			{`DELETE FROM project_tags WHERE tag_id = ?`, []any{id}},
			{`DELETE FROM tags WHERE id = ?`, []any{id}},
		}
	case "category":
		stmts = []tombstoneStmt{
			{`DELETE FROM project_categories WHERE category_id = ?`, []any{id}},
			{`DELETE FROM categories WHERE id = ?`, []any{id}},
		}
	case "sadhana_task":
		stmts = []tombstoneStmt{
			{`DELETE FROM sadhana_tags WHERE task_id = ?`, []any{id}},
			{`DELETE FROM sadhana_updates WHERE task_id = ?`, []any{id}},
			{`DELETE FROM sadhana_recur_history WHERE task_id = ?`, []any{id}},
			{`DELETE FROM sadhana_tasks WHERE id = ?`, []any{id}},
		}
	case "quick_note":
		stmts = []tombstoneStmt{{`DELETE FROM quick_notes WHERE id = ?`, []any{id}}}
	case "vault_note":
		stmts = []tombstoneStmt{{`DELETE FROM vault_notes WHERE id = ?`, []any{id}}}
	case "note_folder":
		stmts = []tombstoneStmt{{`DELETE FROM note_folders WHERE id = ?`, []any{id}}}
	case "spark_folder":
		stmts = []tombstoneStmt{{`DELETE FROM spark_folders WHERE id = ?`, []any{id}}}
	case "task":
		// M13: the M12 server kind's APPLY arm — the mirrored client task goes
		// (hard-DELETE family; no children, no trash view).
		stmts = []tombstoneStmt{{`DELETE FROM tasks WHERE id = ?`, []any{id}}}
	case "payment":
		// M13: the tasks twin.
		stmts = []tombstoneStmt{{`DELETE FROM payments WHERE id = ?`, []any{id}}}
	case "hurdle":
		// M16: the M16 server kind's APPLY arm — the mirrored blocker row goes
		// (hard-DELETE family; no children, no trash view; backlog_doc_revisions
		// is not mirrored, so the doc's twin carries no child sweep either).
		stmts = []tombstoneStmt{{`DELETE FROM hurdles WHERE id = ?`, []any{id}}}
	case "backlog_doc":
		// M16: the S04-era kind's APPLY arm — the family's table existed only
		// since this round's v10, so the pre-M16 ignored line closes here.
		stmts = []tombstoneStmt{{`DELETE FROM backlog_docs WHERE id = ?`, []any{id}}}
	case "canvas_element":
		// M17: the 7-day sweep's tombstone APPLY arm — the swept element's
		// row goes (no children, no trash view; the soft delete itself is
		// visible deleted=1 row state the delta serves, and the tombstone
		// only ever rides the sweep's hard DELETE).
		stmts = []tombstoneStmt{{`DELETE FROM canvas_elements WHERE id = ?`, []any{id}}}
	case "link":
		// M22: the M21 server kind's APPLY arm — the deleted project link's
		// row goes (hard-DELETE family; no children, no trash view).
		stmts = []tombstoneStmt{{`DELETE FROM links WHERE id = ?`, []any{id}}}
	default:
		return nil
	}
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, st.q, st.args...); err != nil {
			return fmt.Errorf("store: delete %s %s: %w", entity, id, err)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// The conflict surface the Sync sheet's actions ride.
// ---------------------------------------------------------------------------

// GetConflict reads one conflict row by id (Restore-as-new / Discard load
// the local copy from it).
func (s *Store) GetConflict(ctx context.Context, id int64) (Conflict, bool, error) {
	var c Conflict
	err := s.db.QueryRowContext(ctx,
		`SELECT id, entity, entity_id, reason, local_payload, base_updated_at, detected_at, resolved_at, resolution
                 FROM conflicts WHERE id = ?`, id).
		Scan(&c.ID, &c.Entity, &c.EntityID, &c.Reason, &c.LocalPayload, &c.BaseUpdatedAt, &c.DetectedAt, &c.ResolvedAt, &c.Resolution)
	if err == sql.ErrNoRows {
		return c, false, nil
	}
	if err != nil {
		return c, false, fmt.Errorf("store: get conflict %d: %w", id, err)
	}
	return c, true, nil
}

// DeleteMirroredEntity removes one entity's local row (+ children) — the
// Discard action's local half.
func (s *Store) DeleteMirroredEntity(ctx context.Context, entity, id string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after a successful Commit
	if err := deleteMirroredEntityTx(ctx, tx, entity, id); err != nil {
		return err
	}
	return tx.Commit()
}

// DropOutboxFamily drops every queued op of a family for one entity_id
// (the coalescing-cancel shape) — the conflict paths' moot-op sweep, and
// the Discard action's belt.
func (s *Store) DropOutboxFamily(ctx context.Context, family, entityID string) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity LIKE ? AND entity_id = ?`, family+".%", entityID)
	if err != nil {
		return 0, fmt.Errorf("store: drop outbox family %s %s: %w", family, entityID, err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}
