package store

// write_sparks.go — the S24 spark-folder write cores (spec §15A row S24,
// §8.3): ONE transaction per core — guards + mirror apply + EnqueueCoalesced.
//
// THE SPARK ROWS THEMSELVES ride the S17 cores (CreateProject with the
// spark-folder guard + the client-id replay belt; PatchProject with the
// folder/cover guards + the pinned stamping + THE LWW-BASE LAW (decision 95
// — BaseUpdatedAt since S17); ProjectSoftDelete/ProjectRestore with the
// trash row). S24 adds the FOLDER family only:
//
//   - CreateSparkFolder   index.ts:561 (the pair validation + the idempotent
//                          replay (mine → 200 {folder}, foreign → 409) +
//                          sort_order = MAX+1)
//   - PatchSparkFolder    index.ts:605 (the presence discipline: undefined =
//                          keep, null = clear; the pair validation; 404)
//   - DeleteSparkFolder   index.ts:641 (THE IDEAS SWEEP — the folder's sparks
//                          STAMP back to unfiled (RECON §6.7 gap 9's fix,
//                          the source's own behavior) + THE QUEUED-OP SWEEP
//                          (§26.5's spark twin): every queued spark_folder op
//                          for the id dies + every queued project.create/
//                          patch payload whose folder_id points at the folder
//                          is REWRITTEN to null (a stale folder_id would
//                          404-drop the whole op at drain and lose the
//                          user\'s idea))
//   - DeleteFolderBanner  index.ts:727 (the banner row clear — banner_path =
//                          NULL + the queued op; the BYTES live on the object
//                          store (S25\'s media lane — the drain\'s route
//                          deletes them best-effort, "may be gone" is its own
//                          comment))
//
// THE LWW-BASE LAW (decision 95) AT ITS WHOLE-TABLE COROLLARY: spark_folders
// carries NO updated_at column (0037+0056+0063 — the whole-table family, the
// reason it is one), so a BaseUpdatedAt would be a base against nothing.
// The law\'s rebase gate is updated_at-keyed; for spark_folder ops the
// §8.4 protection rides the VERB-AWARE WHOLE-SET SEAM instead (decision 86
// — dao_delta.go\'s preserve, already classifying spark_folder since S12).
// The SPARK-ROW ops keep the law (S17\'s PatchProject carries it).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// SparkFolderCreateBody is the POST /sparks/folders body (sparkFolderSchema
// extended with the optional client id — the S05 contract).
type SparkFolderCreateBody struct {
	ID        string  // optional client id ("" = server mints)
	Name      string  // 1..50 (trimmed)
	Icon      *string // emoji token or null
	ColorFill *string // the curated pair or null
	ColorText *string
	PairGiven bool // color_fill/color_text present in the body
}

// SparkFolderCreateResult is the create\'s outcome.
type SparkFolderCreateResult struct {
	OK        bool
	Code      WriteCode
	Duplicate bool // the replay (same user + same id)
	Folder    *SparkFolderReplayBody
}

// SparkFolderReplayBody is the replay\'s {folder:{id,name,icon,n}} body.
type SparkFolderReplayBody struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Icon *string `json:"icon"`
	N    int     `json:"n"`
}

// SparkFolderPatchBody is the PATCH body (the presence discipline).
type SparkFolderPatchBody struct {
	Name      string
	Icon      *string // nil = absent (keep); non-nil = the value (may be nil-valued JSON null → keep-clear semantics by caller)
	IconGiven bool
	Fill      *string // the pair when given whole
	Ink       *string
	PairGiven bool
}

// CreateSparkFolder — index.ts:561.
func (s *Store) CreateSparkFolder(ctx context.Context, userID string, body SparkFolderCreateBody, mintID func() string, now string) (SparkFolderCreateResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SparkFolderCreateResult{}, err
	}
	defer tx.Rollback()

	// The replay check (BEFORE the gates, the S05 contract).
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx, `SELECT user_id FROM spark_folders WHERE id = ?`, body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner == userID {
				// mine → 200 {folder:{id,name,icon,n}} (n re-counted from the live rows).
				var name string
				var icon *string
				if err := tx.QueryRowContext(ctx, `SELECT name, icon FROM spark_folders WHERE id = ? AND user_id = ?`, body.ID, userID).Scan(&name, &icon); err != nil {
					return SparkFolderCreateResult{}, err
				}
				var n int
				if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE folder_id = ? AND user_id = ?`, body.ID, userID).Scan(&n); err != nil {
					return SparkFolderCreateResult{}, err
				}
				if err := tx.Commit(); err != nil {
					return SparkFolderCreateResult{}, err
				}
				return SparkFolderCreateResult{OK: true, Duplicate: true, Folder: &SparkFolderReplayBody{ID: body.ID, Name: name, Icon: icon, N: n}}, nil
			}
			return SparkFolderCreateResult{OK: false, Code: WriteIDConflict}, nil
		case err != sql.ErrNoRows:
			return SparkFolderCreateResult{}, fmt.Errorf("store: create spark folder replay: %w", err)
		}
	}

	id := body.ID
	if id == "" {
		id = mintID()
	}
	var max int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order), -1) FROM spark_folders WHERE user_id = ?`, userID).Scan(&max); err != nil {
		return SparkFolderCreateResult{}, fmt.Errorf("store: create spark folder max: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO spark_folders (id, user_id, name, icon, color_fill, color_text, sort_order, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, body.Name, body.Icon, body.ColorFill, body.ColorText, max+1, now); err != nil {
		return SparkFolderCreateResult{}, fmt.Errorf("store: create spark folder insert: %w", err)
	}

	payload, err := json.Marshal(map[string]any{
		"id": id, "name": body.Name,
		"icon": body.Icon, "color_fill": body.ColorFill, "color_text": body.ColorText,
	})
	if err != nil {
		return SparkFolderCreateResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "spark_folder.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return SparkFolderCreateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SparkFolderCreateResult{}, err
	}
	return SparkFolderCreateResult{OK: true, Code: WriteOK, Folder: &SparkFolderReplayBody{ID: id, Name: body.Name, Icon: body.Icon, N: 0}}, nil
}

// PatchSparkFolder — index.ts:605 (the presence discipline; 404 on a miss).
func (s *Store) PatchSparkFolder(ctx context.Context, userID, folderID string, body SparkFolderPatchBody) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	sets := []string{"name = ?"}
	args := []any{body.Name}
	if body.IconGiven {
		sets = append(sets, "icon = ?")
		args = append(args, body.Icon)
	}
	if body.PairGiven {
		if body.Fill != nil && body.Ink != nil {
			sets = append(sets, "color_fill = ?", "color_text = ?")
			args = append(args, *body.Fill, *body.Ink)
		} else {
			sets = append(sets, "color_fill = NULL", "color_text = NULL")
		}
	}
	args = append(args, folderID, userID)
	res, err := tx.ExecContext(ctx, `UPDATE spark_folders SET `+strings.Join(sets, ", ")+` WHERE id = ? AND user_id = ?`, args...)
	if err != nil {
		return WriteOK, fmt.Errorf("store: patch spark folder: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return WriteNotFound, nil
	}

	payload, err := json.Marshal(map[string]any{
		"name":       body.Name,
		"icon_given": body.IconGiven, "icon": body.Icon,
		"pair_given": body.PairGiven, "fill": body.Fill, "ink": body.Ink,
	})
	if err != nil {
		return WriteOK, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "spark_folder.patch", EntityID: folderID, Payload: string(payload),
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// DeleteSparkFolder — index.ts:641: the ideas sweep (STAMPED — the source\'s
// own behavior, RECON §6.7 gap 9\'s fix) + the folder row delete + THE
// QUEUED-OP SWEEP (§26.5\'s spark twin).
func (s *Store) DeleteSparkFolder(ctx context.Context, userID, folderID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM spark_folders WHERE id = ? AND user_id = ?`, folderID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder read: %w", err)
	}

	// (a) THE IDEAS SWEEP — the folder\'s sparks stamp back to UNFILED.
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET folder_id = NULL, updated_at = ? WHERE folder_id = ? AND user_id = ?`, now, folderID, userID); err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder sweep: %w", err)
	}
	// (b) the folder row delete.
	if _, err := tx.ExecContext(ctx, `DELETE FROM spark_folders WHERE id = ? AND user_id = ?`, folderID, userID); err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder row: %w", err)
	}
	// (c) THE QUEUED-OP SWEEP: every queued spark_folder op for the id dies
	// (the server re-runs the whole delete through the ROOT op; a never-
	// synced root implies a never-synced subtree family here — the S23
	// law). The delete\'s own op ships only when no create is queued (the
	// cancel-out semantics: a never-synced folder\'s whole family is moot).
	var hasQueuedCreate bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM outbox WHERE entity = 'spark_folder.create' AND entity_id = ? AND state != 'dead')`, folderID).Scan(&hasQueuedCreate); err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder queued-check: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity IN ('spark_folder.create', 'spark_folder.patch', 'spark_folder.banner.delete') AND entity_id = ?`, folderID); err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder op sweep: %w", err)
	}
	// (d) every queued project.create/patch payload whose folder_id points
	// at the folder is REWRITTEN to null (a stale folder_id would 404-drop
	// the whole op at drain — folder_not_found — and lose the user\'s idea).
	rows, err := tx.QueryContext(ctx,
		`SELECT rowid, entity, payload FROM outbox WHERE entity IN ('project.create', 'project.patch') AND payload LIKE '%'||?||'%'`, folderID)
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete spark folder payload scan: %w", err)
	}
	type pending struct {
		rowid   int64
		entity  string
		payload string
	}
	var pend []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.rowid, &p.entity, &p.payload); err != nil {
			rows.Close()
			return WriteOK, fmt.Errorf("store: delete spark folder payload read: %w", err)
		}
		pend = append(pend, p)
	}
	rows.Close()
	for _, p := range pend {
		var m map[string]any
		if err := json.Unmarshal([]byte(p.payload), &m); err != nil {
			continue
		}
		if fid, _ := m["folder_id"].(string); fid != folderID {
			continue
		}
		m["folder_id"] = nil
		nb, err := json.Marshal(m)
		if err != nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE outbox SET payload = ? WHERE rowid = ?`, string(nb), p.rowid); err != nil {
			return WriteOK, fmt.Errorf("store: delete spark folder payload rewrite: %w", err)
		}
	}
	if !hasQueuedCreate {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "spark_folder.delete", EntityID: folderID, Payload: "",
		}); err != nil {
			return WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// DeleteFolderBanner — index.ts:727: the banner row clear (banner_path =
// NULL) + the queued op; the drain\'s route deletes the bytes best-effort
// (the object store is S25\'s media lane — "may be gone" is the route\'s
// own comment; the ROW is the mirrored truth).
func (s *Store) DeleteFolderBanner(ctx context.Context, userID, folderID string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM spark_folders WHERE id = ? AND user_id = ?`, folderID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete folder banner read: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE spark_folders SET banner_path = NULL WHERE id = ?`, folderID); err != nil {
		return WriteOK, fmt.Errorf("store: delete folder banner row: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "spark_folder.banner.delete", EntityID: folderID, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}
