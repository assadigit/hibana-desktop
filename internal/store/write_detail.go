package store

// write_detail.go — M22 (the mirror-v12 round's desktop half): the detail
// family's WRITE cores, core/links.ts @ the island pin 9b12b7e0 ported
// route-for-route. The outbox entity spellings are the round's PINNED
// vocabulary — 'link', the tombstone kind's own name deltaTableFamily +
// tombstoneFamily already reserve (this round's registry entries): any other
// spelling wedges the dirty seam (the pull would not see the queued ops that
// own these rows).
//
// The parity sources (core/links.ts at the pin):
//
//      31  GET    /api/projects/:projectId/links   linksHtml | {links}
//      40  POST   /api/projects/:projectId/links   createLinkSchema
//      63  PATCH  /api/links/:id                   updateLinkSchema
//      89  DELETE /api/links/:id                   {ok:true} always (pre-read 404)
//
// The seams this file owns:
//
//   (a) the SPELLING — link.create/patch/delete, exactly the M21 server
//       tombstone kind's own name (the M15 clients-write precedent);
//   (b) the M12 composer law: the create's birth stamp is ONE now for both
//       created_at and updated_at (the server's own createLink seam);
//   (c) the PATCH's base — the row's OWN local updated_at (0078's stamp,
//       now mirror-carried: the offline-write conflict model's LWW base the
//       dual-serve finding closed; a NULL-stamped legacy row sends no base —
//       the honest window class);
//   (d) the DELETE's pre-read gate (a foreign/missing id answers the
//       server's 404 — the rowcount-agnostic era ended at Phase 1); the
//       local row's removal rides the coalesce cancel-out (a queued
//       never-synced create ships nothing);
//   (e) the PROJECT side-stamps (S161: every link mutation bumps the owning
//       project's updated_at — the touchProject calls the server makes;
//       the create + the DELETE own one, the PATCH's S161-era arm bumps the
//       project too via touchProject at the route — kept verbatim here).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// LinkCreateBody is createLinkSchema (validation/schemas.ts:114) — label
// optional with the 'Link' default (max 100), url required (https?/i, max
// 2000 — the zod .url() plus the scheme rule), id optional uuid.
type LinkCreateBody struct {
	ID    string
	Label string // "" = the server's 'Link' default
	URL   string
}

// LinkPatchBody is updateLinkSchema (validation/schemas.ts:124) — label?/
// url?, each independently optional (the empty body is the no-op).
type LinkPatchBody struct {
	Label    string
	LabelSet bool
	URL      string
	URLSet   bool
}

// LinkWriteResult is one core's outcome (Duplicate: the S05 §8.2.2 replay
// arm — the M24 consumption of the web half v0.4.1.76 / D-161).
type LinkWriteResult struct {
	OK        bool
	Code      WriteCode
	ID        string
	Duplicate bool
}

// CreateLink is POST /api/projects/:projectId/links (core/links.ts:40): the
// owned-project gate (getOwnedProject — deleted_at IS NULL), the S05 §8.2.2
// create-id guard (M24 — the web half v0.4.1.76, decision D-161's
// stuck-badge close: the grammar always carried the optional client id but
// the create rode UNGUARDED — a replay of a landed id answered 500 on the
// primary key: never a duplicate, but the op dead-lettered after 5 attempts
// and the unsynced badge never cleared. 'mine' now answers the create's
// SAME body shape at 200 with duplicate:true; 'foreign' answers 409
// id_conflict), the birth stamp = ONE now (the M12 composer law, the M21
// server seam), the project side-stamp (S161), and the idempotent
// link.create op (the client id rides the payload).
func (s *Store) CreateLink(ctx context.Context, userID, projectID string, body LinkCreateBody, mintID func() string, now string) (LinkWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LinkWriteResult{}, err
	}
	defer tx.Rollback() // no-op after a successful Commit

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return LinkWriteResult{}, err
	} else if !ok {
		return LinkWriteResult{OK: false, Code: WriteNotFound}, nil
	}

	// M24 (the S05 §8.2.2 guard — the CreateDevTask replay shape verbatim;
	// replaces the pre-M24 duplicate-id 500 parity arm, which mirrored the
	// UNGUARDED wire the same round closed): 'mine' → the create's same body
	// shape at 200 + duplicate:true (the replay IS the success — the drain
	// drops the op, the badge clears); 'foreign' → the ownership failure.
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx,
			`SELECT p.user_id FROM links l JOIN projects p ON p.id = l.project_id WHERE l.id = ?`,
			body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner != userID {
				return LinkWriteResult{OK: false, Code: WriteIDConflict}, nil
			}
			return LinkWriteResult{OK: true, ID: body.ID, Duplicate: true}, nil
		case err != sql.ErrNoRows:
			return LinkWriteResult{}, fmt.Errorf("store: create link replay: %w", err)
		}
	}

	id := body.ID
	if id == "" {
		id = mintID()
	}

	label := body.Label
	if label == "" {
		label = "Link" // the schema's default
	}
	// The birth stamp: created_at and updated_at ride ONE moment (the M12
	// composer law — the server's own M21 seam).
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO links (id, project_id, label, url, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?)`,
		id, projectID, label, body.URL, now, now); err != nil {
		return LinkWriteResult{}, fmt.Errorf("store: create link: %w", err)
	}
	// S161 (spec #3): a link add is a field edit — the project bumps.
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return LinkWriteResult{}, err
	}

	payload, err := json.Marshal(linkCreatePayload(body, id, projectID, label))
	if err != nil {
		return LinkWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "link.create", EntityID: id,
		ClientID: id, Payload: string(payload),
	}); err != nil {
		return LinkWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return LinkWriteResult{}, err
	}
	return LinkWriteResult{OK: true, ID: id}, nil
}

// linkCreatePayload is the drain body: the server's grammar (id?, label?,
// url) plus project_id for pathFor's parent lookup (zod strips the unknown
// key — the devtask.create precedent).
func linkCreatePayload(body LinkCreateBody, id, projectID, label string) map[string]any {
	return map[string]any{"id": id, "project_id": projectID, "label": label, "url": body.URL}
}

// PatchLink is PATCH /api/links/:id (core/links.ts:63): the ownership JOIN
// pre-read (ANY project of the user — the route's subquery carries NO
// deleted_at filter, so a trashed project's link patch lands, the server's
// own shape), the field edits + the ROW stamp (0078's seam — the detail
// delta's LWW key), the S161 project side-stamp, the no-op empty body
// (no writes, no op), then the coalesced patch op carrying the base = the
// row's own updated_at (the offline-write conflict model's LWW base).
func (s *Store) PatchLink(ctx context.Context, userID, linkID string, body LinkPatchBody, now string) (LinkWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LinkWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id, updated_at FROM links WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		linkID, userID).Scan(&row.ProjectID, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return LinkWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return LinkWriteResult{}, fmt.Errorf("store: patch link pre-read: %w", err)
	}

	// The local UPDATE: the present keys + the row's stamp (0078's seam).
	// An all-optional schema means an EMPTY body still passes the route's
	// parse and its SET loop falls to the stamp alone — the server's own
	// behavior (the row's stamp moves; the op ships); mirrored verbatim.
	sets := `SET updated_at = ?`
	args := []any{now}
	if body.LabelSet {
		sets = `SET label = ?, updated_at = ?`
		args = append([]any{body.Label}, args...)
	}
	if body.URLSet {
		if len(args) == 1 {
			sets = `SET url = ?, updated_at = ?`
		} else {
			sets = `SET label = ?, url = ?, updated_at = ?`
		}
		args = append([]any{body.URL}, args...)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE links `+sets+` WHERE id = ? AND project_id = ?`,
		append(args, linkID, row.ProjectID)...); err != nil {
		return LinkWriteResult{}, fmt.Errorf("store: patch link: %w", err)
	}
	// The S161 project side-stamp (links.ts's touchProject — the PATCH arm
	// carries it too).
	if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
		return LinkWriteResult{}, err
	}

	base := ""
	if row.UpdatedAt != nil {
		base = *row.UpdatedAt
	}
	payload, err := json.Marshal(linkPatchPayload(body))
	if err != nil {
		return LinkWriteResult{}, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "link.patch", EntityID: linkID,
		Payload: string(payload), BaseUpdatedAt: base,
	}, "link", "patch")
	if err != nil {
		return LinkWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "link.patch", EntityID: linkID,
			Payload: string(payload), BaseUpdatedAt: base,
		}); err != nil {
			return LinkWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return LinkWriteResult{}, err
	}
	return LinkWriteResult{OK: true}, nil
}

// linkPatchPayload is the drain body: only the keys the request carried
// (the server's SET builder walks the present keys).
func linkPatchPayload(body LinkPatchBody) map[string]any {
	m := map[string]any{}
	if body.LabelSet {
		m["label"] = body.Label
	}
	if body.URLSet {
		m["url"] = body.URL
	}
	return m
}

// DeleteLink is DELETE /api/links/:id (core/links.ts:89): the pre-read gates
// the removal to rows that really exist under the user's projects (a
// foreign/missing id is a 404 — the rowcount-agnostic era ended at Phase
// 1); the local row goes + the S161 project side-stamp + the coalesced
// link.delete op (a queued never-synced create cancels the whole family and
// ships nothing — the server never saw the row).
func (s *Store) DeleteLink(ctx context.Context, userID, linkID string, now string) (LinkWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LinkWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id FROM links WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		linkID, userID).Scan(&row.ProjectID)
	if err == sql.ErrNoRows {
		return LinkWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return LinkWriteResult{}, fmt.Errorf("store: delete link pre-read: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM links WHERE id = ?`, linkID); err != nil {
		return LinkWriteResult{}, fmt.Errorf("store: delete link: %w", err)
	}
	// S161 (spec #3): a link remove bumps the owning project too.
	if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
		return LinkWriteResult{}, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "link.delete", EntityID: linkID,
	}, "link", "delete")
	if err != nil {
		return LinkWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "link.delete", EntityID: linkID,
		}); err != nil {
			return LinkWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return LinkWriteResult{}, err
	}
	return LinkWriteResult{OK: true}, nil
}
