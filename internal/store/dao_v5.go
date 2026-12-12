package store

// The mirror schema v5 DAOs (HIBANA-DESKTOP-SPEC.md §8.1, session S12) — the
// pull-side writes for the four offline areas' mirrored tables plus the
// local-only machinery tables. The write shapes follow SYNC.md's contract:
//
//   - DELTA tables (sadhana_tasks, quick_notes, note_folders, vault_notes)
//     upsert by id — rows land idempotently (ON CONFLICT DO UPDATE over all
//     columns), keyed on the delta's updated_at walk (S14 applies pages in
//     order; "never overwrite a row that has an unsynced outbox entry" is the
//     S14 merge rule, not the DAO's).
//   - WHOLE tables (sadhana_tags, sadhana_updates, sadhana_recur_history,
//     sadhana_quadrant_names, spark_folders) replace the set: DELETE + INSERT
//     in one transaction (the whole set rides the first page of every pull in
//     the scope and IS the complete user-scoped truth — SYNC.md §3's
//     "replace your whole local set"). The mirror is single-account
//     (ResetAccount wipes on sign-out), so DELETE-all is exactly "replace
//     this user's set" — and it also sweeps any rows orphaned by an earlier
//     tombstone (no FKs, by the v5 doctrine).
//   - sync_state_markers (the quadrant order's home) mirrors the delta's
//     pseudo-collection (SYNC.md §5): the served set is one row
//     {marker, updated_at, quadrant_order}; ReplaceSyncStateMarkers replaces
//     it whole.
//
// Read DAOs for the mirrored families land with their consumers (the S14
// pull engine's apply tests + the S15+ differential lanes); the local-only
// tables carry their reads here (the Sync sheet's and the S25 media lane's).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Row types. Field names mirror the schema.go v5 columns; pointer fields are
// the nullable columns. Timestamps are TEXT ISO-8601, compared as strings.
// ---------------------------------------------------------------------------

// SadhanaTask mirrors one sadhana_tasks row (0018) — a To-do card.
type SadhanaTask struct {
	ID          string  // id
	UserID      string  // user_id
	Quadrant    int64   // quadrant: 1..4
	Title       string  // title
	Emoji       string  // emoji (default '📌')
	Fuzzy       *string // fuzzy: tom|48h|week|mon|3mo|6mo|ny | NULL
	DueDate     *string // due_date ('YYYY-MM-DD' display date)
	DueTime     *string // due_time ('HH:MM')
	Done        int64   // done (0/1)
	DeletedAt   *string // deleted_at (soft delete)
	Pinned      int64   // pinned (0/1)
	ClearedAt   *string // cleared_at (Monday sweep stamp)
	Position    int64   // position (manual order in the quadrant)
	Progress    string  // progress: untouched|in_progress|on_hold
	Note        string  // note
	Recurring   int64   // recurring (0/1)
	RecurType   *string // recur_type: daily|weekly|ndays|monthly | NULL
	RecurConfig string  // recur_config (weekly '0,2,4' | ndays '7' | monthly '1')
	RecurLast   *string // recur_last ('YYYY-MM-DD')
	CreatedAt   string  // created_at
	UpdatedAt   string  // updated_at
}

// SadhanaTag is one sadhana_tags join row: a To-do card's char tag (0018).
type SadhanaTag struct {
	TaskID string // task_id
	Tag    string // tag: w|p|sg|so|h
}

// SadhanaUpdate mirrors one sadhana_updates row — a To-do journal entry (0018).
type SadhanaUpdate struct {
	ID        string // id
	TaskID    string // task_id
	Text      string // text
	CreatedAt string // created_at
}

// SadhanaRecurHistory mirrors one sadhana_recur_history row (0018).
type SadhanaRecurHistory struct {
	ID          string // id
	TaskID      string // task_id
	CompletedOn string // completed_on ('YYYY-MM-DD')
	CreatedAt   string // created_at
}

// SadhanaQuadrantName mirrors one sadhana_quadrant_names row (0018 + 0025 + 0027).
type SadhanaQuadrantName struct {
	UserID      string  // user_id
	Quadrant    int64   // quadrant: 1..4
	Name        string  // name
	Subtitle    *string // subtitle (0025, nullable)
	IconID      *string // icon_id (0027, nullable)
	AccentColor *string // accent_color (0027, nullable)
}

// SyncStateMarker is the quadrant-order home row — the delta's pseudo-row
// served as upserts.sync_state_markers (SYNC.md §5): the one users-row VALUE
// the desktop mirrors (users.sadhana_quadrant_order, migration 0026).
type SyncStateMarker struct {
	Marker        string  // marker ('sadhana_quadrants')
	UpdatedAt     *string // updated_at (the server marker's stamp; NULL = never stamped — legacy users)
	QuadrantOrder string  // quadrant_order (e.g. '1,3,2,4' — migration 0026's default)
}

// QuickNote mirrors one quick_notes row (0010 + 0017 + 0020 + 0021 + 0028 + 0038).
type QuickNote struct {
	ID        string  // id
	UserID    string  // user_id
	Kind      string  // kind: note|list
	Title     string  // title
	Content   string  // content (note text | JSON task list)
	DeletedAt *string // deleted_at (soft delete)
	CreatedAt string  // created_at
	UpdatedAt string  // updated_at
	ProjectID *string // project_id (0017 — attach to a project; no FK by design)
	SortOrder int64   // sort_order (0020)
	Color     string  // color (0021, default 'yellow')
	NoteDate  *string // note_date (0028, 'YYYY-MM-DD' display date)
	Sticky    int64   // sticky (0028, 0/1)
	Done      int64   // done (0038, project-linked notes)
}

// NoteFolder mirrors one note_folders row (0057 + 0059) — the vault tree.
type NoteFolder struct {
	ID        string  // id
	UserID    string  // user_id
	ParentID  *string // parent_id (self-nesting)
	Name      string  // name
	SortOrder int64   // sort_order
	CreatedAt string  // created_at
	UpdatedAt string  // updated_at
	Icon      *string // icon (0059)
}

// VaultNote mirrors one vault_notes row (0057 + 0059).
type VaultNote struct {
	ID        string  // id
	UserID    string  // user_id
	FolderID  *string // folder_id (SET NULL server-side on folder delete)
	Title     string  // title
	Content   string  // content
	Tags      string  // tags (CSV)
	Starred   int64   // starred (0/1)
	DeletedAt *string // deleted_at (soft delete — Trash)
	CreatedAt string  // created_at
	UpdatedAt string  // updated_at
	Icon      *string // icon (0059)
	SortOrder int64   // sort_order (0059, manual drag rank)
}

// SparkFolder mirrors one spark_folders row (0037 + 0056 + 0063) — an Ideas shelf.
type SparkFolder struct {
	ID         string  // id
	UserID     string  // user_id
	Name       string  // name
	SortOrder  int64   // sort_order
	CreatedAt  string  // created_at
	Icon       *string // icon (0056, nullable)
	ColorFill  *string // color_fill (0063, nullable)
	ColorText  *string // color_text (0063, nullable)
	BannerPath *string // banner_path (0063, nullable)
}

// Conflict is one "Needs your attention" row (spec §5 S6 + §8.4): an item the
// server deleted while it was edited locally. LocalPayload is the local copy
// Restore-as-new re-creates from (with a fresh id); the resolution columns
// record the verdict once the Sync sheet's action runs.
type Conflict struct {
	ID            int64   // id (AUTOINCREMENT)
	Entity        string  // entity (e.g. 'dev_task', 'quick_note')
	EntityID      string  // entity_id (the row the server deleted)
	Reason        string  // reason (e.g. 'deleted_on_server')
	LocalPayload  string  // local_payload (the local copy, JSON)
	BaseUpdatedAt *string // base_updated_at (the local edit's base, nullable)
	DetectedAt    string  // detected_at
	ResolvedAt    *string // resolved_at (NULL = needs attention)
	Resolution    *string // resolution ('restored' | 'discarded' | …)
}

// MediaCacheEntry is one cached media file's metadata (S25's LRU lane).
type MediaCacheEntry struct {
	Key        string // key (the cache key, e.g. 'shot:<id>:thumb')
	Path       string // path (the file in the data folder)
	Bytes      int64  // bytes (the 500 MB accounting)
	MimeType   string // mime_type
	LastUsedAt string // last_used_at (the LRU clock)
}

// SyncStateRow is one scope's pull bookkeeping (SYNC.md §3) — the six scopes
// projects, kanban, todo, notes, ideas, clients (M13's sixth). Cursor is the
// applied watermark
// (server_time of the last FULLY-applied pull; NULL = never pulled).
type SyncStateRow struct {
	Scope          string  // scope
	Cursor         *string // cursor (the watermark; NULL = never pulled)
	LastServerTime *string // last_server_time (most recent observed, even unapplied)
	LastETag       *string // last_etag (the data-payload validator for If-None-Match)
	LastSuccessAt  *string // last_success_at (when the last complete pull finished)
}

// ---------------------------------------------------------------------------
// Delta upserts (the pull side).
// ---------------------------------------------------------------------------

const sqlUpsertSadhanaTask = `
INSERT INTO sadhana_tasks (
  id, user_id, quadrant, title, emoji, fuzzy, due_date, due_time, done,
  deleted_at, pinned, cleared_at, position, progress, note, recurring,
  recur_type, recur_config, recur_last, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  user_id = excluded.user_id, quadrant = excluded.quadrant, title = excluded.title,
  emoji = excluded.emoji, fuzzy = excluded.fuzzy, due_date = excluded.due_date,
  due_time = excluded.due_time, done = excluded.done, deleted_at = excluded.deleted_at,
  pinned = excluded.pinned, cleared_at = excluded.cleared_at, position = excluded.position,
  progress = excluded.progress, note = excluded.note, recurring = excluded.recurring,
  recur_type = excluded.recur_type, recur_config = excluded.recur_config,
  recur_last = excluded.recur_last, created_at = excluded.created_at,
  updated_at = excluded.updated_at`

// UpsertSadhanaTask writes one sadhana_tasks row keyed by id — the pull-side
// delta upsert (idempotent).
func (s *Store) UpsertSadhanaTask(ctx context.Context, t SadhanaTask) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, sqlUpsertSadhanaTask,
		t.ID, t.UserID, t.Quadrant, t.Title, t.Emoji, t.Fuzzy, t.DueDate, t.DueTime, t.Done,
		t.DeletedAt, t.Pinned, t.ClearedAt, t.Position, t.Progress, t.Note, t.Recurring,
		t.RecurType, t.RecurConfig, t.RecurLast, t.CreatedAt, t.UpdatedAt); err != nil {
		return fmt.Errorf("store: upsert sadhana task %s: %w", t.ID, err)
	}
	return nil
}

const sqlUpsertQuickNote = `
INSERT INTO quick_notes (
  id, user_id, kind, title, content, deleted_at, created_at, updated_at,
  project_id, sort_order, color, note_date, sticky, done
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  user_id = excluded.user_id, kind = excluded.kind, title = excluded.title,
  content = excluded.content, deleted_at = excluded.deleted_at,
  created_at = excluded.created_at, updated_at = excluded.updated_at,
  project_id = excluded.project_id, sort_order = excluded.sort_order,
  color = excluded.color, note_date = excluded.note_date, sticky = excluded.sticky,
  done = excluded.done`

// UpsertQuickNote writes one quick_notes row keyed by id — the pull-side
// delta upsert (idempotent).
func (s *Store) UpsertQuickNote(ctx context.Context, n QuickNote) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, sqlUpsertQuickNote,
		n.ID, n.UserID, n.Kind, n.Title, n.Content, n.DeletedAt, n.CreatedAt, n.UpdatedAt,
		n.ProjectID, n.SortOrder, n.Color, n.NoteDate, n.Sticky, n.Done); err != nil {
		return fmt.Errorf("store: upsert quick note %s: %w", n.ID, err)
	}
	return nil
}

const sqlUpsertNoteFolder = `
INSERT INTO note_folders (
  id, user_id, parent_id, name, sort_order, created_at, updated_at, icon
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  user_id = excluded.user_id, parent_id = excluded.parent_id, name = excluded.name,
  sort_order = excluded.sort_order, created_at = excluded.created_at,
  updated_at = excluded.updated_at, icon = excluded.icon`

// UpsertNoteFolder writes one note_folders row keyed by id — the pull-side
// delta upsert (idempotent). Tree integrity is the pull's job (no FKs, by
// the v5 doctrine); a delete-side sweep arrives with the S14 tombstone rules.
func (s *Store) UpsertNoteFolder(ctx context.Context, f NoteFolder) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, sqlUpsertNoteFolder,
		f.ID, f.UserID, f.ParentID, f.Name, f.SortOrder, f.CreatedAt, f.UpdatedAt, f.Icon); err != nil {
		return fmt.Errorf("store: upsert note folder %s: %w", f.ID, err)
	}
	return nil
}

const sqlUpsertVaultNote = `
INSERT INTO vault_notes (
  id, user_id, folder_id, title, content, tags, starred, deleted_at,
  created_at, updated_at, icon, sort_order
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  user_id = excluded.user_id, folder_id = excluded.folder_id, title = excluded.title,
  content = excluded.content, tags = excluded.tags, starred = excluded.starred,
  deleted_at = excluded.deleted_at, created_at = excluded.created_at,
  updated_at = excluded.updated_at, icon = excluded.icon,
  sort_order = excluded.sort_order`

// UpsertVaultNote writes one vault_notes row keyed by id — the pull-side
// delta upsert (idempotent).
func (s *Store) UpsertVaultNote(ctx context.Context, v VaultNote) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, sqlUpsertVaultNote,
		v.ID, v.UserID, v.FolderID, v.Title, v.Content, v.Tags, v.Starred, v.DeletedAt,
		v.CreatedAt, v.UpdatedAt, v.Icon, v.SortOrder); err != nil {
		return fmt.Errorf("store: upsert vault note %s: %w", v.ID, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Whole-set replaces (the pull side). One transaction each: DELETE the local
// set + INSERT the fresh set (SYNC.md §3 — the served whole set IS the
// complete user-scoped truth; an empty set means "replace with nothing").
// ---------------------------------------------------------------------------

// ReplaceSadhanaTags replaces the whole sadhana_tags set (DELETE-all + INSERT
// — the mirror is single-account, so this is exactly the user's set).
func (s *Store) ReplaceSadhanaTags(ctx context.Context, tags []SadhanaTag) error {
	return s.replaceSet(ctx, "sadhana_tags", "store: replace sadhana tags", len(tags), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sadhana_tags (task_id, tag) VALUES (?, ?)`)
		if err != nil {
			return err
		}
		for _, t := range tags {
			if _, err := stmt.ExecContext(ctx, t.TaskID, t.Tag); err != nil {
				return err
			}
		}
		return nil
	})
}

// replaceSet is the whole-set-replace skeleton: one transaction, DELETE FROM
// table, then the caller's INSERT pass. The mirror is single-account, so
// DELETE-all is the user-scoped replace — and it sweeps orphans (rows whose
// parent was tombstoned in an earlier pull, possible because the v5 tables
// carry no FKs by design).
func (s *Store) replaceSet(ctx context.Context, table, what string, n int, insert func(tx *sql.Tx) error) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after a successful Commit
	if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
		return fmt.Errorf("%s: delete: %w", what, err)
	}
	if err := insert(tx); err != nil {
		return fmt.Errorf("%s: insert %d rows: %w", what, n, err)
	}
	return tx.Commit()
}

// ReplaceSadhanaUpdates replaces the whole sadhana_updates set.
func (s *Store) ReplaceSadhanaUpdates(ctx context.Context, updates []SadhanaUpdate) error {
	return s.replaceSet(ctx, "sadhana_updates", "store: replace sadhana updates", len(updates), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sadhana_updates (id, task_id, text, created_at) VALUES (?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		for _, u := range updates {
			if _, err := stmt.ExecContext(ctx, u.ID, u.TaskID, u.Text, u.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceSadhanaRecurHistory replaces the whole sadhana_recur_history set.
func (s *Store) ReplaceSadhanaRecurHistory(ctx context.Context, hist []SadhanaRecurHistory) error {
	return s.replaceSet(ctx, "sadhana_recur_history", "store: replace sadhana recur history", len(hist), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sadhana_recur_history (id, task_id, completed_on, created_at) VALUES (?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		for _, h := range hist {
			if _, err := stmt.ExecContext(ctx, h.ID, h.TaskID, h.CompletedOn, h.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceSadhanaQuadrantNames replaces the whole sadhana_quadrant_names set
// (user-scoped server-side; the served set is the caller's complete quadrant
// family). A foreign user's row fails loudly — the fail-loudly doctrine.
func (s *Store) ReplaceSadhanaQuadrantNames(ctx context.Context, userID string, names []SadhanaQuadrantName) error {
	for _, n := range names {
		if n.UserID != userID {
			return fmt.Errorf("store: replace sadhana quadrant names: row for user %q in %q's set", n.UserID, userID)
		}
	}
	return s.replaceSet(ctx, "sadhana_quadrant_names", "store: replace sadhana quadrant names", len(names), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sadhana_quadrant_names (user_id, quadrant, name, subtitle, icon_id, accent_color) VALUES (?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		for _, n := range names {
			if _, err := stmt.ExecContext(ctx, n.UserID, n.Quadrant, n.Name, n.Subtitle, n.IconID, n.AccentColor); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceSparkFolders replaces the whole spark_folders set (ideas scope).
func (s *Store) ReplaceSparkFolders(ctx context.Context, userID string, folders []SparkFolder) error {
	for _, f := range folders {
		if f.UserID != userID {
			return fmt.Errorf("store: replace spark folders: row for user %q in %q's set", f.UserID, userID)
		}
	}
	return s.replaceSet(ctx, "spark_folders", "store: replace spark folders", len(folders), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO spark_folders (id, user_id, name, sort_order, created_at, icon, color_fill, color_text, banner_path) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		for _, f := range folders {
			if _, err := stmt.ExecContext(ctx, f.ID, f.UserID, f.Name, f.SortOrder, f.CreatedAt, f.Icon, f.ColorFill, f.ColorText, f.BannerPath); err != nil {
				return err
			}
		}
		return nil
	})
}

// ReplaceSyncStateMarkers replaces the whole sync_state_markers set — the
// delta's pseudo-collection (SYNC.md §5: the served set is the ONE marker row
// {marker, updated_at, quadrant_order}; replacing the local table with it
// applies the pseudo-row and nothing else). The To-do lane reads the quadrant
// order from here.
func (s *Store) ReplaceSyncStateMarkers(ctx context.Context, markers []SyncStateMarker) error {
	return s.replaceSet(ctx, "sync_state_markers", "store: replace sync state markers", len(markers), func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sync_state_markers (marker, updated_at, quadrant_order) VALUES (?, ?, ?)`)
		if err != nil {
			return err
		}
		for _, m := range markers {
			if _, err := stmt.ExecContext(ctx, m.Marker, m.UpdatedAt, m.QuadrantOrder); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetSadhanaQuadrantOrder reads the mirrored quadrant order (the To-do lane's
// board order). Absent row = the migration 0026 default '1,3,2,4' — the same
// default the server stamps at signup, so a never-pulled mirror still boards
// in the canonical order.
func (s *Store) GetSadhanaQuadrantOrder(ctx context.Context) (string, error) {
	var order string
	err := s.db.QueryRowContext(ctx,
		`SELECT quadrant_order FROM sync_state_markers WHERE marker = 'sadhana_quadrants'`).Scan(&order)
	if errors.Is(err, sql.ErrNoRows) {
		return "1,3,2,4", nil // migration 0026's default, verbatim
	}
	if err != nil {
		return "", fmt.Errorf("store: get quadrant order: %w", err)
	}
	return order, nil
}

// ---------------------------------------------------------------------------
// Conflicts — "Needs your attention" (spec §5 S6 + §8.4).
// ---------------------------------------------------------------------------

// AddConflict records one unresolved conflict and returns its row id.
func (s *Store) AddConflict(ctx context.Context, entity, entityID, reason, localPayload string, baseUpdatedAt *string) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO conflicts (entity, entity_id, reason, local_payload, base_updated_at, detected_at)
                 VALUES (?, ?, ?, ?, ?, ?)`,
		entity, entityID, reason, localPayload, baseUpdatedAt, nowISO())
	if err != nil {
		return 0, fmt.Errorf("store: add conflict %s %s: %w", entity, entityID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: add conflict %s %s: last insert id: %w", entity, entityID, err)
	}
	return id, nil
}

// ListConflicts returns the unresolved conflicts (resolved_at IS NULL) — the
// Sync sheet's "Needs your attention" list, oldest detection first.
func (s *Store) ListConflicts(ctx context.Context) ([]Conflict, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, entity, entity_id, reason, local_payload, base_updated_at, detected_at
                 FROM conflicts WHERE resolved_at IS NULL ORDER BY detected_at ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("store: list conflicts: %w", err)
	}
	defer rows.Close()
	var out []Conflict
	for rows.Next() {
		var c Conflict
		if err := rows.Scan(&c.ID, &c.Entity, &c.EntityID, &c.Reason, &c.LocalPayload,
			&c.BaseUpdatedAt, &c.DetectedAt); err != nil {
			return nil, fmt.Errorf("store: scan conflict: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list conflicts: %w", err)
	}
	return out, nil
}

// ResolveConflict marks a conflict resolved (resolution: "restored" after
// Restore-as-new re-created the item, "discarded" after Discard). The local
// copy stays in the row for the audit trail.
func (s *Store) ResolveConflict(ctx context.Context, id int64, resolution string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE conflicts SET resolved_at = ?, resolution = ? WHERE id = ?`,
		nowISO(), resolution, id); err != nil {
		return fmt.Errorf("store: resolve conflict %d: %w", id, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Media cache — metadata for cached bytes (the S25 lane's LRU cap).
// ---------------------------------------------------------------------------

// PutMedia upserts one cache entry (a re-put of the same key refreshes the
// LRU clock — a fresh fetch is a use).
func (s *Store) PutMedia(ctx context.Context, key, path, mimeType string, bytes int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO media_cache (key, path, bytes, mime_type, last_used_at)
                 VALUES (?, ?, ?, ?, ?)
                 ON CONFLICT(key) DO UPDATE SET
                   path = excluded.path, bytes = excluded.bytes,
                   mime_type = excluded.mime_type, last_used_at = excluded.last_used_at`,
		key, path, bytes, mimeType, nowISO()); err != nil {
		return fmt.Errorf("store: put media %s: %w", key, err)
	}
	return nil
}

// GetMedia reads one cache entry AND bumps its LRU clock (a read is a use).
// ok is false when the key is absent (a miss — the caller fetches online).
func (s *Store) GetMedia(ctx context.Context, key string) (e MediaCacheEntry, ok bool, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return e, false, err
	}
	defer tx.Rollback() // no-op after a successful Commit
	err = tx.QueryRowContext(ctx,
		`SELECT key, path, bytes, mime_type, last_used_at FROM media_cache WHERE key = ?`, key).
		Scan(&e.Key, &e.Path, &e.Bytes, &e.MimeType, &e.LastUsedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return e, false, nil
	}
	if err != nil {
		return e, false, fmt.Errorf("store: get media %s: %w", key, err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE media_cache SET last_used_at = ? WHERE key = ?`, nowISO(), key); err != nil {
		return e, false, fmt.Errorf("store: touch media %s: %w", key, err)
	}
	if err := tx.Commit(); err != nil {
		return e, false, err
	}
	return e, true, nil
}

// DeleteMedia removes one cache entry (the file bytes beside the db are the
// caller's to unlink — the row is the accounting).
func (s *Store) DeleteMedia(ctx context.Context, key string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM media_cache WHERE key = ?`, key); err != nil {
		return fmt.Errorf("store: delete media %s: %w", key, err)
	}
	return nil
}

// MediaTotalBytes returns the cache's total accounted size — the S25 lane's
// 500 MB cap evicts against this (LRU by last_used_at).
func (s *Store) MediaTotalBytes(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM media_cache`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: media total bytes: %w", err)
	}
	return n, nil
}

// ---------------------------------------------------------------------------
// Sync state — per-scope pull bookkeeping (SYNC.md §3).
// ---------------------------------------------------------------------------

// GetSyncState reads one scope's pull state; ok is false when the scope has
// never been pulled (no row — cursor NULL would mean the same, but the row
// only exists once a pull has recorded something).
func (s *Store) GetSyncState(ctx context.Context, scope string) (row SyncStateRow, ok bool, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT scope, cursor, last_server_time, last_etag, last_success_at FROM sync_state WHERE scope = ?`,
		scope).Scan(&row.Scope, &row.Cursor, &row.LastServerTime, &row.LastETag, &row.LastSuccessAt)
	if errors.Is(err, sql.ErrNoRows) {
		return row, false, nil
	}
	if err != nil {
		return row, false, fmt.Errorf("store: get sync state %s: %w", scope, err)
	}
	return row, true, nil
}

// UpsertSyncState writes one scope's pull state (upsert keyed by scope). The
// S14 pull engine stores the watermark ONLY after the whole page set of a
// pull applied in one transaction (SYNC.md §3) — this method is that write.
func (s *Store) UpsertSyncState(ctx context.Context, row SyncStateRow) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sync_state (scope, cursor, last_server_time, last_etag, last_success_at)
                 VALUES (?, ?, ?, ?, ?)
                 ON CONFLICT(scope) DO UPDATE SET
                   cursor = excluded.cursor, last_server_time = excluded.last_server_time,
                   last_etag = excluded.last_etag, last_success_at = excluded.last_success_at`,
		row.Scope, row.Cursor, row.LastServerTime, row.LastETag, row.LastSuccessAt); err != nil {
		return fmt.Errorf("store: upsert sync state %s: %w", row.Scope, err)
	}
	return nil
}
