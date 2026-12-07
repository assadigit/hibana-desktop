package store

// write_labels.go — the S16 Lane B label-library write cores (spec §15A row
// S16's labels family), ports of hibana-source src/routes/tags.ts at the
// SYNC_REF pin:
//
//	CreateTag      the POST route (tags.ts:96)   POST /api/tags
//	PatchTag       the PATCH route (tags.ts:111)  PATCH /api/tags/:id
//	MergeTag       the merge route (tags.ts:171) POST /api/tags/:id/merge
//	DeleteTag      the delete route (tags.ts:205) DELETE /api/tags/:id[?force=1]
//
// The merge geometry (rename-with-collision, the explicit merge, and the
// force-delete's cascade) is ONE shared shape: retarget the dev-task +
// project links onto the target (INSERT OR IGNORE — a task linked to both
// keeps ONE row, the PK), drop the source's rows, delete the source tag,
// rewrite the affected tasks' search_tags, stamp the affected tasks (S05
// gap 11 — the merged-away label is visible state of every task that
// carried it), recount both tags' usage. The outbox ops drain through the
// S13 route table (tag.create / tag.patch / tag.merge / tag.delete?force=1)
// — the SERVER re-runs its own merge semantics, so one op carries the whole
// flow.
//
// THE NON-IDEMPOTENT-CREATE RISK (RECON §15.4, the S13 inventory): the
// server's POST /api/tags mints its OWN uuid (zod strips the payload's
// "id"), so a replay after an unknown outcome 409s duplicate_tag — the
// drain's drop-and-surface is the recovery (proven by the S16 differential
// battery's label arm). Until the next pull's whole-set tags replace lands
// the server's row, the local mirror keeps the client-minted id — a tag
// op addressed to the client id in that window 404s server-side and drops
// + surfaces (the S13-accepted class; the sheet names it).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// queuedTagCreate reports whether this tag's CREATE op is still queued
// (the tag row is client-born — its id is a client uuid the server has never
// seen) and returns the create's payload.
//
// THE ID-WINDOW CONTRACT (the differential write battery's find): a tag op
// addressed to a client-born id drains to a 404 (the server minted its own
// uuid at the create) and DROPS — the user's offline edit would silently
// vanish. The write path therefore COALESCES the follow-up ops into the
// still-queued create (the S13 consecutive-patch rule extended to its
// create root): a patch overlays its fields onto the create's payload; a
// merge/delete with the create queued CANCELS it (the source never ships —
// the retargeted links drain by NAME through their own ops).
func queuedTagCreate(ctx context.Context, tx *sql.Tx, tagID string) (string, bool, error) {
	var payload string
	err := tx.QueryRowContext(ctx,
		`SELECT payload FROM outbox WHERE entity = 'tag.create' AND entity_id = ? LIMIT 1`,
		tagID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: queued tag create read: %w", err)
	}
	return payload, true, nil
}

// overlayQueuedCreate merges a patch body onto a still-queued create's
// payload (later field wins — the create ships with the user's final
// intent; the patch itself enqueues nothing).
func overlayQueuedCreate(ctx context.Context, tx *sql.Tx, tagID string, body TagPatchBody) error {
	payload, ok, err := queuedTagCreate(ctx, tx, tagID)
	if err != nil || !ok {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(payload), &m); err != nil {
		return nil // a non-object payload overlays nothing (never data loss)
	}
	if body.Name != "" {
		m["name"] = body.Name
	}
	if body.Color != "" {
		m["color"] = body.Color
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE outbox SET payload = ? WHERE entity = 'tag.create' AND entity_id = ?`,
		string(out), tagID); err != nil {
		return fmt.Errorf("store: overlay queued tag create: %w", err)
	}
	return nil
}

// rewriteQueuedLinkNames rewrites the queued link ops that reference a tag
// by NAME (devtask.tag.add payloads) and the tags arrays riding queued
// devtask create/patch payloads: after a merge (or a used delete), every
// task that carried the SOURCE label carries the TARGET (or none). Without
// the rewrite the ops would re-create the source name server-side and the
// post-pull board would show BOTH labels.
func rewriteQueuedLinkNames(ctx context.Context, tx *sql.Tx, fromName, toName string) error {
	if fromName == "" {
		return nil
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT seq, entity, payload FROM outbox WHERE entity IN ('devtask.tag.add', 'devtask.create', 'devtask.patch')`)
	if err != nil {
		return fmt.Errorf("store: rewrite link names read: %w", err)
	}
	type opRow struct {
		seq     int64
		entity  string
		payload string
	}
	var ops []opRow
	for rows.Next() {
		var r opRow
		if err := rows.Scan(&r.seq, &r.entity, &r.payload); err != nil {
			rows.Close()
			return err
		}
		ops = append(ops, r)
	}
	rows.Close()
	for _, r := range ops {
		var body map[string]any
		if err := json.Unmarshal([]byte(r.payload), &body); err != nil {
			continue
		}
		changed := false
		if r.entity == "devtask.tag.add" {
			if name, _ := body["name"].(string); strings.EqualFold(name, fromName) {
				body["name"] = toName
				changed = true
			}
		}
		if tags, ok := body["tags"].([]any); ok {
			for i, v := range tags {
				if name, _ := v.(string); strings.EqualFold(name, fromName) {
					tags[i] = toName
					changed = true
				}
			}
		}
		if !changed {
			continue
		}
		out, err := json.Marshal(body)
		if err != nil {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE outbox SET payload = ? WHERE seq = ?`, string(out), r.seq); err != nil {
			return fmt.Errorf("store: rewrite link names: %w", err)
		}
	}
	return nil
}

// dropQueuedLinkNames removes every queued reference to a tag BY NAME (a
// never-shipped tag's delete): the devtask.tag.add ops naming it DROP (the
// links are gone with the tag), and the tags arrays riding queued devtask
// create/patch payloads STRIP the name (the server's setTaskTags would
// re-create it otherwise).
func dropQueuedLinkNames(ctx context.Context, tx *sql.Tx, gone string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT seq, entity, payload FROM outbox WHERE entity IN ('devtask.tag.add', 'devtask.create', 'devtask.patch')`)
	if err != nil {
		return fmt.Errorf("store: drop link names read: %w", err)
	}
	type opRow struct {
		seq     int64
		entity  string
		payload string
	}
	var ops []opRow
	for rows.Next() {
		var r opRow
		if err := rows.Scan(&r.seq, &r.entity, &r.payload); err != nil {
			rows.Close()
			return err
		}
		ops = append(ops, r)
	}
	rows.Close()
	for _, r := range ops {
		var body map[string]any
		if err := json.Unmarshal([]byte(r.payload), &body); err != nil {
			continue
		}
		if r.entity == "devtask.tag.add" {
			if name, _ := body["name"].(string); strings.EqualFold(name, gone) {
				if _, err := tx.ExecContext(ctx, `DELETE FROM outbox WHERE seq = ?`, r.seq); err != nil {
					return fmt.Errorf("store: drop link names: %w", err)
				}
			}
			continue
		}
		tags, ok := body["tags"].([]any)
		if !ok {
			continue
		}
		var kept []any
		for _, v := range tags {
			if name, _ := v.(string); strings.EqualFold(name, gone) {
				continue
			}
			kept = append(kept, v)
		}
		if len(kept) == len(tags) {
			continue
		}
		if kept == nil {
			kept = []any{}
		}
		body["tags"] = kept
		out, err := json.Marshal(body)
		if err != nil {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE outbox SET payload = ? WHERE seq = ?`, string(out), r.seq); err != nil {
			return fmt.Errorf("store: drop link names strip: %w", err)
		}
	}
	return nil
}

// dropQueuedTagCreate cancels a still-queued tag create (a merge/delete of
// a never-shipped tag — the server must never learn the name).
func dropQueuedTagCreate(ctx context.Context, tx *sql.Tx, tagID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity = 'tag.create' AND entity_id = ?`, tagID); err != nil {
		return fmt.Errorf("store: drop queued tag create: %w", err)
	}
	return nil
}

// TagCreateBody is createTagSchema's validated shape (validation/schemas.ts:109).
type TagCreateBody struct {
	Name  string // 1..50, NOT pre-trimmed (the server trims at INSERT)
	Color string // "" = absent (the '#f6d365' default resolves at insert)
}

// TagPatchBody is tagUpdateSchema's validated shape (tags.ts:26).
type TagPatchBody struct {
	Name  string // "" = absent; present = trim 1..60
	Color string // "" = absent; present = #rrggbb
}

// TagPatchResult carries the merge outcome (the route's merged_into body).
type TagPatchResult struct {
	OK         bool
	Code       WriteCode
	MergedInto string // the collision target when the rename doubled as a merge
}

// CreateTag is the POST route (tags.ts:96): the INSERT with the server's
// default color, the exact-name duplicate refusal (the UNIQUE(user_id,
// name) catch — BINARY collation, case-SENSITIVE, exactly like the server's
// constraint), and the outbox create (the payload carries the client id —
// zod strips it server-side, but the coalescing contract and the belt want
// it present).
func (s *Store) CreateTag(ctx context.Context, userID string, body TagCreateBody, mintID func() string, now string) (string, WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", WriteOK, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx,
		`SELECT 1 FROM tags WHERE user_id = ? AND name = ?`, userID, body.Name).Scan(&one)
	if err == nil {
		return "", WriteDuplicateTag, nil
	}
	if err != sql.ErrNoRows {
		return "", WriteOK, fmt.Errorf("store: create tag dupe check: %w", err)
	}
	id := mintID()
	color := body.Color
	if color == "" {
		color = "#f6d365"
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tags (id, user_id, name, color, usage_count, created_at) VALUES (?, ?, ?, ?, 0, ?)`,
		id, userID, strings.TrimSpace(body.Name), color, now); err != nil {
		return "", WriteOK, fmt.Errorf("store: create tag insert: %w", err)
	}
	payload, err := json.Marshal(tagCreatePayload(body, id))
	if err != nil {
		return "", WriteOK, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "tag.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return "", WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return "", WriteOK, err
	}
	return id, WriteOK, nil
}

// tagCreatePayload carries the id (the coalescing create contract) + the
// name + the color when the request carried one (absent color lets the
// server resolve its own default).
func tagCreatePayload(body TagCreateBody, id string) map[string]any {
	m := map[string]any{"id": id, "name": body.Name}
	if body.Color != "" {
		m["color"] = body.Color
	}
	return m
}

// PatchTag is the PATCH route (tags.ts:111): a rename whose target name
// already exists (exact + NOCASE, id ≠ self) doubles as a MERGE; a plain
// rename/color change is the UPDATE + the FTS rewrite (the server stamps
// the affected tasks only on the MERGE/force-delete arms — the plain rename
// does NOT stamp; tags are a whole-table family, the name travels with the
// set. Mirrored exactly.).
func (s *Store) PatchTag(ctx context.Context, userID, tagID string, body TagPatchBody, mintTag func() string, now string) (TagPatchResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TagPatchResult{}, err
	}
	defer tx.Rollback()

	var name string
	err = tx.QueryRowContext(ctx,
		`SELECT name FROM tags WHERE id = ? AND user_id = ?`, tagID, userID).Scan(&name)
	if err == sql.ErrNoRows {
		return TagPatchResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return TagPatchResult{}, fmt.Errorf("store: patch tag read: %w", err)
	}

	// THE CLIENT-BORN WINDOW (the id-window contract, queuedTagCreate's
	// header): a tag whose create is still queued never enqueues a separate
	// patch op — the patch overlays the create (a plain rename/recolor) or
	// cancels it (a rename-collision merge: the source never ships).
	_, queued, err := queuedTagCreate(ctx, tx, tagID)
	if err != nil {
		return TagPatchResult{}, err
	}

	// RENAME with collision = MERGE (exact + NOCASE collisions, id ≠ self).
	if body.Name != "" && body.Name != name {
		var target string
		err = tx.QueryRowContext(ctx,
			`SELECT id FROM tags WHERE user_id = ? AND name = ? COLLATE NOCASE AND id != ?`,
			userID, body.Name, tagID).Scan(&target)
		if err == nil {
			if queued {
				// The source never ships: cancel its create + retarget every
				// queued link op that names it. The merge op itself is moot
				// (nothing to merge server-side) — the retargeted links drain
				// by NAME onto the target.
				if err := dropQueuedTagCreate(ctx, tx, tagID); err != nil {
					return TagPatchResult{}, err
				}
				var targetName string
				if err := tx.QueryRowContext(ctx,
					`SELECT name FROM tags WHERE id = ?`, target).Scan(&targetName); err != nil {
					return TagPatchResult{}, err
				}
				if err := rewriteQueuedLinkNames(ctx, tx, name, targetName); err != nil {
					return TagPatchResult{}, err
				}
			}
			if err := mergeTagTx(ctx, tx, userID, tagID, target, mintTag, now); err != nil {
				return TagPatchResult{}, err
			}
			if !queued {
				payload, merr := json.Marshal(tagPatchPayload(body))
				if merr != nil {
					return TagPatchResult{}, merr
				}
				if err := insertOutboxTx(ctx, tx, OutboxOp{
					Op: "PATCH", Entity: "tag.patch", EntityID: tagID, Payload: string(payload),
				}); err != nil {
					return TagPatchResult{}, err
				}
			}
			if err := tx.Commit(); err != nil {
				return TagPatchResult{}, err
			}
			return TagPatchResult{OK: true, MergedInto: target}, nil
		}
		if err != sql.ErrNoRows {
			return TagPatchResult{}, fmt.Errorf("store: patch tag clash: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE tags SET name = ? WHERE id = ?`, body.Name, tagID); err != nil {
			return TagPatchResult{}, fmt.Errorf("store: rename tag: %w", err)
		}
		// The plain rename rewrites every affected task's search_tags (the
		// FTS text) — NOT the task stamps (the server's own scope).
		if err := rewriteSearchTagsForTagTx(ctx, tx, tagID); err != nil {
			return TagPatchResult{}, err
		}
		if queued {
			// The rename rides the create (the server creates the row under
			// the new name) + every queued link op that names the old name
			// must follow it.
			if err := rewriteQueuedLinkNames(ctx, tx, name, body.Name); err != nil {
				return TagPatchResult{}, err
			}
		}
	}
	if body.Color != "" {
		if _, err := tx.ExecContext(ctx,
			`UPDATE tags SET color = ? WHERE id = ?`, body.Color, tagID); err != nil {
			return TagPatchResult{}, fmt.Errorf("store: recolor tag: %w", err)
		}
	}
	if queued {
		if err := overlayQueuedCreate(ctx, tx, tagID, body); err != nil {
			return TagPatchResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return TagPatchResult{}, err
		}
		return TagPatchResult{OK: true}, nil
	}
	payload, err := json.Marshal(tagPatchPayload(body))
	if err != nil {
		return TagPatchResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "tag.patch", EntityID: tagID, Payload: string(payload),
	}); err != nil {
		return TagPatchResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return TagPatchResult{}, err
	}
	return TagPatchResult{OK: true}, nil
}

func tagPatchPayload(body TagPatchBody) map[string]any {
	m := map[string]any{}
	if body.Name != "" {
		m["name"] = body.Name
	}
	if body.Color != "" {
		m["color"] = body.Color
	}
	return m
}

// MergeTag is the explicit merge route (tags.ts:171): {into: targetTagId} —
// one shared geometry (mergeTagTx) + the outbox op (the server re-runs the
// whole retarget on the same ids).
func (s *Store) MergeTag(ctx context.Context, userID, srcID, dstID string, mintTag func() string, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var srcOne, dstOne int
	if err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM tags WHERE id = ? AND user_id = ?`, srcID, userID).Scan(&srcOne); err == sql.ErrNoRows {
		return WriteNotFound, nil
	} else if err != nil {
		return WriteOK, err
	}
	if err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM tags WHERE id = ? AND user_id = ?`, dstID, userID).Scan(&dstOne); err == sql.ErrNoRows {
		return WriteNotFound, nil
	} else if err != nil {
		return WriteOK, err
	}
	if srcID == dstID {
		return WriteNotFound, nil
	}
	// THE CLIENT-BORN SOURCE (the id-window contract): a never-shipped
	// source needs no server-side merge at all — cancel its create, retarget
	// every queued link op that names it, apply the local merge, ship
	// nothing.
	var srcName, dstName string
	if err := tx.QueryRowContext(ctx,
		`SELECT name FROM tags WHERE id = ? AND user_id = ?`, srcID, userID).Scan(&srcName); err != nil {
		return WriteOK, err
	}
	if err := tx.QueryRowContext(ctx,
		`SELECT name FROM tags WHERE id = ? AND user_id = ?`, dstID, userID).Scan(&dstName); err != nil {
		return WriteOK, err
	}
	if _, queued, err := queuedTagCreate(ctx, tx, srcID); err != nil {
		return WriteOK, err
	} else if queued {
		if err := dropQueuedTagCreate(ctx, tx, srcID); err != nil {
			return WriteOK, err
		}
		if err := rewriteQueuedLinkNames(ctx, tx, srcName, dstName); err != nil {
			return WriteOK, err
		}
		if err := mergeTagTx(ctx, tx, userID, srcID, dstID, mintTag, now); err != nil {
			return WriteOK, err
		}
		return WriteOK, tx.Commit()
	}
	if err := mergeTagTx(ctx, tx, userID, srcID, dstID, mintTag, now); err != nil {
		return WriteOK, err
	}
	payload, err := json.Marshal(map[string]any{"into": dstID})
	if err != nil {
		return WriteOK, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "tag.merge", EntityID: srcID, Payload: string(payload),
	}); err != nil {
		return WriteOK, err
	}
	return WriteOK, tx.Commit()
}

// DeleteTag is the delete route (tags.ts:205): an UNUSED tag deletes
// outright; a USED tag answers 409 tag_in_use UNLESS the client confirms
// with force — then the cascade, exactly like a merge with no target. The
// drain's pathFor carries ?force=1 (the web's confirmed-delete shape).
func (s *Store) DeleteTag(ctx context.Context, userID, tagID string, force bool, mintTag func() string, now string) (int, WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, WriteOK, err
	}
	defer tx.Rollback()

	var usage int64
	err = tx.QueryRowContext(ctx,
		`SELECT usage_count FROM tags WHERE id = ? AND user_id = ?`, tagID, userID).Scan(&usage)
	if err == sql.ErrNoRows {
		return 0, WriteNotFound, nil
	}
	if err != nil {
		return 0, WriteOK, fmt.Errorf("store: delete tag read: %w", err)
	}
	if usage > 0 && !force {
		return 0, WriteTagInUse, nil
	}

	// THE NEVER-SHIPPED TAG (the id-window contract): its queued link ops
	// drain find-or-create BY NAME and would RE-CREATE it server-side —
	// drop the link ops that name it + strip it from every queued patch's
	// tags array (the coalesceTx cancel below then removes the create).
	_, queued, err := queuedTagCreate(ctx, tx, tagID)
	if err != nil {
		return 0, WriteOK, err
	}
	if queued {
		var gone string
		if err := tx.QueryRowContext(ctx,
			`SELECT name FROM tags WHERE id = ? AND user_id = ?`, tagID, userID).Scan(&gone); err != nil {
			return 0, WriteOK, err
		}
		if err := dropQueuedLinkNames(ctx, tx, gone); err != nil {
			return 0, WriteOK, err
		}
	}

	// The cascade: every dev-task + project link drops; the affected tasks'
	// search_tags + stamps follow; the usage recounts to zero at the DELETE.
	affected, err := tagTaskIDsTx(ctx, tx, tagID)
	if err != nil {
		return 0, WriteOK, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM dev_task_tags WHERE tag_id = ?`, tagID); err != nil {
		return 0, WriteOK, fmt.Errorf("store: delete tag task links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM project_tags WHERE tag_id = ?`, tagID); err != nil {
		return 0, WriteOK, fmt.Errorf("store: delete tag project links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tags WHERE id = ?`, tagID); err != nil {
		return 0, WriteOK, fmt.Errorf("store: delete tag: %w", err)
	}
	for _, tid := range affected {
		if err := syncTaskSearchTagsTx(ctx, tx, tid); err != nil {
			return 0, WriteOK, err
		}
	}
	if err := stampAffectedTasksTx(ctx, tx, userID, affected, now); err != nil {
		return 0, WriteOK, err
	}

	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "tag.delete", EntityID: tagID,
	}, "tag", "delete")
	if err != nil {
		return 0, WriteOK, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "tag.delete", EntityID: tagID,
		}); err != nil {
			return 0, WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, WriteOK, err
	}
	return len(affected), WriteOK, nil
}

// mergeTagTx is the ONE shared merge geometry (the rename-collision arm of
// PATCH, the explicit merge, and — with no target — the force-delete's
// cascade shape): retarget the links INSERT OR IGNORE (a task linked to both
// keeps ONE row, the PK), drop the source's rows, delete the source tag,
// rewrite the affected tasks' search_tags, stamp them (S05 gap 11), recount
// both tags' usage. Runs INSIDE the caller's transaction.
func mergeTagTx(ctx context.Context, tx *sql.Tx, userID, srcID, dstID string, mintTag func() string, now string) error {
	affected, err := tagTaskIDsTx(ctx, tx, srcID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO dev_task_tags (task_id, tag_id) SELECT task_id, ? FROM dev_task_tags WHERE tag_id = ?`,
		dstID, srcID); err != nil {
		return fmt.Errorf("store: merge tag task links: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO project_tags (project_id, tag_id) SELECT project_id, ? FROM project_tags WHERE tag_id = ?`,
		dstID, srcID); err != nil {
		return fmt.Errorf("store: merge tag project links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM dev_task_tags WHERE tag_id = ?`, srcID); err != nil {
		return fmt.Errorf("store: merge tag drop task links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM project_tags WHERE tag_id = ?`, srcID); err != nil {
		return fmt.Errorf("store: merge tag drop project links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tags WHERE id = ?`, srcID); err != nil {
		return fmt.Errorf("store: merge tag delete source: %w", err)
	}
	for _, tid := range affected {
		if err := syncTaskSearchTagsTx(ctx, tx, tid); err != nil {
			return err
		}
	}
	if err := stampAffectedTasksTx(ctx, tx, userID, affected, now); err != nil {
		return err
	}
	if err := refreshTagUsageTx(ctx, tx, []string{srcID, dstID}); err != nil {
		return err
	}
	_ = mintTag
	return nil
}

// tagTaskIDsTx reads the tasks currently linked to a tag (the merge/delete
// rewrite sets' inputs).
func tagTaskIDsTx(ctx context.Context, tx *sql.Tx, tagID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT task_id FROM dev_task_tags WHERE tag_id = ?`, tagID)
	if err != nil {
		return nil, fmt.Errorf("store: tag task ids: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// stampAffectedTasksTx is stampAffectedTasks (tags.ts:38): the merge
// rewrote every affected task's visible labels — stamp them (owner-scoped,
// chunked; a no-op writes nothing).
func stampAffectedTasksTx(ctx context.Context, tx *sql.Tx, userID string, taskIDs []string, now string) error {
	if len(taskIDs) == 0 {
		return nil
	}
	for i := 0; i < len(taskIDs); i += 97 {
		part := taskIDs[i:]
		if len(part) > 97 {
			part = part[:97]
		}
		marks := make([]string, len(part))
		args := make([]any, 0, len(part)+1)
		for j, id := range part {
			marks[j] = "?"
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE dev_tasks SET updated_at = ? WHERE id IN (`+strings.Join(marks, ",")+
				`) AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
			append([]any{now}, append(args, userID)...)...); err != nil {
			return fmt.Errorf("store: stamp affected tasks: %w", err)
		}
	}
	return nil
}

// rewriteSearchTagsForTagTx is the plain rename's FTS tail: every task that
// carries the tag gets its search_tags recomputed (the S200 batched form's
// local twin — one UPDATE, no stamps).
func rewriteSearchTagsForTagTx(ctx context.Context, tx *sql.Tx, tagID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE dev_tasks SET search_tags = COALESCE(
		   (SELECT group_concat(tg.name, ' ') FROM dev_task_tags tt JOIN tags tg ON tg.id = tt.tag_id
		    WHERE tt.task_id = dev_tasks.id), '')
		 WHERE dev_tasks.id IN (SELECT task_id FROM dev_task_tags WHERE tag_id = ?)`,
		tagID); err != nil {
		return fmt.Errorf("store: rewrite search tags for tag: %w", err)
	}
	return nil
}
