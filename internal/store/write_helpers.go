package store

// write_helpers.go — the S16 Lane B write cores' shared mirror-side helpers,
// tx-shaped ports of hibana-source src/routes/devboard-helpers.ts (the parity
// source, at the SYNC_REF pin):
//
//      touchProject (helpers.ts:39)          UPDATE projects SET updated_at
//      refreshTagUsage (helpers.ts:492)      tags.usage_count recompute (2 counts)
//      syncTaskSearchTags (helpers.ts:511)   dev_tasks.search_tags (names, ' '-joined)
//      findOrCreateTag (helpers.ts:594)       NOCASE find-or-create (race-safe upsert)
//      setTaskTags (helpers.ts:630)          the replace-set link sync + stamps
//      TAG_PALETTE / leastUsedPaletteColor   the B4 palette (helpers.ts:441/469)
//      tagColorCounts (helpers.ts:455)        the palette counting read
//      normalizeTagNames (helpers.ts:~672)    trim 48, dedupe NOCASE
//
// Every helper takes the CALLER's transaction: the S16 write contract is ONE
// SQLite transaction per mutation (mirror apply + outbox enqueue, spec §8.3),
// so a helper that opened its own tx would break exactly that. The server's
// cfg.db.execute calls map to tx.ExecContext one-for-one.
//
// NOT mirrored locally (server side-effects over tables the mirror does not
// carry, or web-page surfaces): logHistory (project_history_log — the detail
// endpoint's Lane C surface) and journalWebAction (the user journal). The
// tombstone writes are server-side sync machinery — the local write IS the
// outbox op; the pull's tombstone phase is the mirror-side reconciliation.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// TagPalette is TAG_PALETTE verbatim (helpers.ts:441).
var TagPalette = []string{"#8AB8F0", "#E8B27D", "#E59AA5", "#8FD3A9", "#B3A5D6", "#7CC7C1", "#F2D58A", "#C9CDD2"}

// tagColorCountsTx is tagColorCounts (helpers.ts:455): the per-color counts
// over the user's tags (lowercased keys — the pick compares lowercased).
func tagColorCountsTx(ctx context.Context, tx *sql.Tx, userID string) (map[string]int, bool) {
	rows, err := tx.QueryContext(ctx,
		`SELECT color, COUNT(*) AS n FROM tags WHERE user_id = ? GROUP BY color`, userID)
	if err != nil {
		return nil, false // defensive, the server's shape: null → the legacy fallback
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			return nil, false
		}
		out[strings.ToLower(c)] = n
	}
	return out, rows.Err() == nil
}

// leastUsedPaletteColor is the pure pick (helpers.ts:469): least-used wins,
// ties break toward the palette's fixed order, an untouched color wins
// immediately.
func leastUsedPaletteColor(used map[string]int) string {
	best := TagPalette[0]
	bestN := -1
	for _, c := range TagPalette {
		n := used[strings.ToLower(c)]
		if bestN < 0 || n < bestN {
			best = c
			bestN = n
			if n == 0 {
				break // untouched color — take it, stop scanning
			}
		}
	}
	return best
}

// tagColorForTx is tagColorFor (helpers.ts:483): the least-used palette color
// for the user (the legacy hash fallback is dead code server-side — every
// tags table carries colors — and the mirror's always does).
func tagColorForTx(ctx context.Context, tx *sql.Tx, userID string) string {
	if used, ok := tagColorCountsTx(ctx, tx, userID); ok {
		return leastUsedPaletteColor(used)
	}
	return "#f6d365"
}

// normalizeTagNames is normalizeTagNames (helpers.ts): trim, cap at 48, drop
// empties, dedupe NOCASE (first casing wins).
func normalizeTagNames(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, raw := range names {
		n := strings.TrimSpace(raw)
		if len(n) > 48 {
			n = n[:48]
		}
		if n == "" {
			continue
		}
		k := strings.ToLower(n)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, n)
	}
	return out
}

// findOrCreateTagTx is findOrCreateTag (helpers.ts:594): NOCASE find (oldest
// wins) then the race-safe INSERT … ON CONFLICT(user_id, name) DO UPDATE
// usage_count = usage_count RETURNING id. The minted id is the CALLER'S — the
// write core passes one in (a client uuid for tag creations the outbox will
// own; a random one for link-driven finds, where the S13 find-or-create op
// drains by NAME and the pull's whole-set replace reconciles the id).
func findOrCreateTagTx(ctx context.Context, tx *sql.Tx, userID, mintedID, name string, color string, now string) (string, error) {
	var found string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM tags WHERE user_id = ? AND name = ? COLLATE NOCASE ORDER BY created_at LIMIT 1`,
		userID, name).Scan(&found)
	if err == nil {
		return found, nil
	}
	if err != sql.ErrNoRows {
		return "", fmt.Errorf("store: find tag %q: %w", name, err)
	}
	var id string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO tags (id, user_id, name, color, usage_count, created_at)
                 VALUES (?, ?, ?, ?, 0, ?)
                 ON CONFLICT(user_id, name) DO UPDATE SET usage_count = tags.usage_count
                 RETURNING id`,
		mintedID, userID, name, color, now).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("store: create tag %q: %w", name, err)
	}
	return id, nil
}

// refreshTagUsageTx is refreshTagUsage (helpers.ts:492): recompute the real
// usage (dev-task links + project links) for the given tag ids. The mirror's
// chunked D1 recipe collapses to one statement (local SQLite has no param
// cap at these sizes, but the chunk belt keeps the shape identical).
func refreshTagUsageTx(ctx context.Context, tx *sql.Tx, tagIDs []string) error {
	seen := map[string]bool{}
	var ids []string
	for _, id := range tagIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	for i := 0; i < len(ids); i += 97 {
		part := ids[i:]
		if len(part) > 97 {
			part = part[:97]
		}
		marks := make([]string, len(part))
		args := make([]any, 0, len(part))
		for j, id := range part {
			marks[j] = "?"
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE tags SET usage_count =
                           (SELECT COUNT(*) FROM dev_task_tags WHERE tag_id = tags.id) +
                           (SELECT COUNT(*) FROM project_tags WHERE tag_id = tags.id)
                         WHERE tags.id IN (`+strings.Join(marks, ",")+`)`, args...); err != nil {
			return fmt.Errorf("store: refresh tag usage: %w", err)
		}
	}
	return nil
}

// syncTaskSearchTagsTx is syncTaskSearchTags (helpers.ts:511): the
// denormalized space-joined tag-NAMES column (never ids — the searchable
// text is the name the user typed).
func syncTaskSearchTagsTx(ctx context.Context, tx *sql.Tx, taskID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE dev_tasks SET search_tags = COALESCE(
                   (SELECT group_concat(tg.name, ' ') FROM dev_task_tags tt JOIN tags tg ON tg.id = tt.tag_id
                    WHERE tt.task_id = ?), '') WHERE id = ?`,
		taskID, taskID); err != nil {
		return fmt.Errorf("store: sync search tags %s: %w", taskID, err)
	}
	return nil
}

// TaskTagJoin is the flat join row the create/patch responses carry
// (TaskTagJoin, helpers.ts:543 — {task_id, id, name, color}, tg.name order).
type TaskTagJoin struct {
	TaskID string `json:"task_id"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
}

// setTaskTagsTx is setTaskTags (helpers.ts:630): find-or-create each name
// (NOCASE, oldest wins), then make the task's link set EXACTLY these tags —
// add missing, drop unkept; a changed set stamps the task's updated_at (the
// 0061 doctrine extends to the replace-set surface, S05 gap 2) and the
// search_tags + usage counts follow. Returns the FINAL join rows (tg.name
// order) — the create/patch response shape.
func setTaskTagsTx(ctx context.Context, tx *sql.Tx, userID, taskID string, names []string, mintTag func() string, now string) ([]TaskTagJoin, error) {
	wanted := normalizeTagNames(names)
	key := func(n string) string { return strings.ToLower(n) }

	// 1. find every wanted name against the library, case-insensitively.
	idByName := map[string]string{}
	if len(wanted) > 0 {
		marks := make([]string, len(wanted))
		args := make([]any, 0, len(wanted)+1)
		args = append(args, userID)
		for i, n := range wanted {
			marks[i] = "?"
			args = append(args, n)
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT id, name FROM tags WHERE user_id = ? AND name COLLATE NOCASE IN (`+
				strings.Join(marks, ",")+`) ORDER BY created_at`, args...)
		if err != nil {
			return nil, fmt.Errorf("store: setTaskTags find: %w", err)
		}
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err != nil {
				rows.Close()
				return nil, fmt.Errorf("store: setTaskTags scan: %w", err)
			}
			if _, ok := idByName[key(name)]; !ok {
				idByName[key(name)] = id // oldest wins (created_at order)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: setTaskTags walk: %w", err)
		}
		rows.Close()
	}

	// 2. missing names → create (the shared find-or-create, one by one —
	// the palette pick sees each creation, exactly like N back-to-back
	// tagColorFor calls).
	used, _ := tagColorCountsTx(ctx, tx, userID)
	var touched []string
	for _, name := range wanted {
		if _, ok := idByName[key(name)]; ok {
			continue
		}
		color := leastUsedPaletteColor(used)
		used[strings.ToLower(color)]++
		id, err := findOrCreateTagTx(ctx, tx, userID, mintTag(), name, color, now)
		if err != nil {
			return nil, err
		}
		idByName[key(name)] = id
	}

	// 3. the link sync: add missing, drop unkept (one tx, chunked).
	var keepIDs []string
	for _, n := range wanted {
		if id := idByName[key(n)]; id != "" {
			keepIDs = append(keepIDs, id)
		}
	}
	keep := map[string]bool{}
	for _, id := range keepIDs {
		keep[id] = true
	}
	rows, err := tx.QueryContext(ctx, `SELECT tag_id FROM dev_task_tags WHERE task_id = ?`, taskID)
	if err != nil {
		return nil, fmt.Errorf("store: setTaskTags links read: %w", err)
	}
	var existing []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: setTaskTags links scan: %w", err)
		}
		existing = append(existing, id)
	}
	rows.Close()
	var dropped, added []string
	for _, id := range existing {
		if !keep[id] {
			dropped = append(dropped, id)
		}
	}
	for _, id := range keepIDs {
		known := false
		for _, e := range existing {
			if e == id {
				known = true
				break
			}
		}
		if !known {
			added = append(added, id)
		}
	}
	touched = append(touched, dropped...)
	touched = append(touched, added...)
	if len(dropped) > 0 || len(added) > 0 {
		if len(dropped) > 0 {
			marks := make([]string, len(dropped))
			args := make([]any, 0, len(dropped)+1)
			for i, id := range dropped {
				marks[i] = "?"
				args = append(args, id)
			}
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM dev_task_tags WHERE task_id = ? AND tag_id IN (`+
					strings.Join(marks, ",")+`)`, append([]any{taskID}, args...)...); err != nil {
				return nil, fmt.Errorf("store: setTaskTags drop: %w", err)
			}
		}
		if len(added) > 0 {
			args := make([]any, 0, len(added)*2)
			for _, id := range added {
				args = append(args, taskID, id)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT OR IGNORE INTO dev_task_tags (task_id, tag_id) VALUES `+
					strings.TrimSuffix(strings.Repeat("(?, ?),", len(added)), ","),
				args...); err != nil {
				return nil, fmt.Errorf("store: setTaskTags add: %w", err)
			}
		}
		// S05 gap 2: a CHANGED set is visible state — the stamp rides the tx.
		if _, err := tx.ExecContext(ctx,
			`UPDATE dev_tasks SET updated_at = ? WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
			now, taskID, userID); err != nil {
			return nil, fmt.Errorf("store: setTaskTags stamp: %w", err)
		}
	}

	// 4. the usage counts + the search_tags column follow; the final join
	// set is the response shape.
	if len(touched) > 0 {
		if err := refreshTagUsageTx(ctx, tx, touched); err != nil {
			return nil, err
		}
	}
	if err := syncTaskSearchTagsTx(ctx, tx, taskID); err != nil {
		return nil, err
	}
	return taskTagJoinsTx(ctx, tx, taskID)
}

// taskTagJoinsTx reads the task's final join rows (tg.name order — the
// TaskTagJoin contract).
func taskTagJoinsTx(ctx context.Context, tx *sql.Tx, taskID string) ([]TaskTagJoin, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT ? AS task_id, tg.id, tg.name, tg.color FROM dev_task_tags tt
                 JOIN tags tg ON tg.id = tt.tag_id WHERE tt.task_id = ? ORDER BY tg.name`,
		taskID, taskID)
	if err != nil {
		return nil, fmt.Errorf("store: task tag joins: %w", err)
	}
	defer rows.Close()
	out := []TaskTagJoin{}
	for rows.Next() {
		var j TaskTagJoin
		if err := rows.Scan(&j.TaskID, &j.ID, &j.Name, &j.Color); err != nil {
			return nil, fmt.Errorf("store: task tag joins scan: %w", err)
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// touchProjectTx is touchProject (helpers.ts:39): the project stamp every
// task-family write rides (the list's "recent = last-updated" sort reads it).
func touchProjectTx(ctx context.Context, tx *sql.Tx, projectID, ts string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET updated_at = ? WHERE id = ?`, ts, projectID); err != nil {
		return fmt.Errorf("store: touch project %s: %w", projectID, err)
	}
	return nil
}

// ownedProjectTx is getOwnedProject (lib/html.ts:185): user-scoped + live.
// Returns ok=false for unknown, foreign and soft-deleted alike.
func ownedProjectTx(ctx context.Context, tx *sql.Tx, userID, projectID string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: owned project %s: %w", projectID, err)
	}
	return true, nil
}

// ownedSprintTx is ownedSprint (helpers.ts:118): the sprint through its
// owning project (a foreign project id is simply not found).
type ownedSprintRow struct {
	ID        string
	ProjectID string
	IsDraft   int64
	EndedAt   *string
	Status    *string
}

func ownedSprintTx(ctx context.Context, tx *sql.Tx, userID, sprintID string) (*ownedSprintRow, bool, error) {
	var s ownedSprintRow
	err := tx.QueryRowContext(ctx,
		`SELECT s.id, s.project_id, s.is_draft, s.ended_at, s.status
                 FROM sprints s JOIN projects p ON p.id = s.project_id
                 WHERE s.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		sprintID, userID).Scan(&s.ID, &s.ProjectID, &s.IsDraft, &s.EndedAt, &s.Status)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: owned sprint %s: %w", sprintID, err)
	}
	return &s, true, nil
}

// sprintStatusOfRow is sprintStatusOf (helpers.ts:135): the status column is
// the truth post-0065; a NULL re-derives from the legacy pair.
func sprintStatusOfRow(status *string, isDraft int64, endedAt *string) string {
	if status != nil {
		return *status
	}
	if endedAt != nil {
		return "completed"
	}
	if isDraft != 0 {
		return "planned"
	}
	return "active"
}

// categoryEnabledOnProjectTx is categoryEnabledOnProject (helpers.ts:110):
// the category must be LIVE (not archived) AND enabled on this project.
func categoryEnabledOnProjectTx(ctx context.Context, tx *sql.Tx, projectID, categoryID string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM categories c JOIN project_categories pc ON pc.category_id = c.id
                 WHERE c.id = ? AND pc.project_id = ? AND c.is_archived = 0`,
		categoryID, projectID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: category enabled %s: %w", categoryID, err)
	}
	return true, nil
}

// ownedDevTaskTx is ownedTask (helpers.ts:99): the task through its owning
// project. The returned row is the FULL local column set the patch core and
// the outbox base need.
type ownedDevTaskRow struct {
	ID         string
	ProjectID  string
	Title      string
	Status     string
	Priority   string
	CategoryID *string
	SprintID   *string
	SortOrder  int64
	CreatedAt  string
	DoneAt     *string
	StartAt    *string
	EndAt      *string
	UpdatedAt  *string
	DueAt      *string
	DueOrigin  *string
}

func ownedDevTaskTx(ctx context.Context, tx *sql.Tx, userID, taskID string) (*ownedDevTaskRow, bool, error) {
	var t ownedDevTaskRow
	err := tx.QueryRowContext(ctx,
		`SELECT t.id, t.project_id, t.title, t.status, t.priority, t.category_id, t.sprint_id,
                        t.sort_order, t.created_at, t.done_at, t.start_at, t.end_at, t.updated_at,
                        t.due_at, t.due_origin_at
                 FROM dev_tasks t JOIN projects p ON p.id = t.project_id
                 WHERE t.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		taskID, userID).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.Priority, &t.CategoryID,
		&t.SprintID, &t.SortOrder, &t.CreatedAt, &t.DoneAt, &t.StartAt, &t.EndAt, &t.UpdatedAt,
		&t.DueAt, &t.DueOrigin)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: owned task %s: %w", taskID, err)
	}
	return &t, true, nil
}
