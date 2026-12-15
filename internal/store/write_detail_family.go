package store

// write_detail_family.go — M22b (the mirror-v12 round's desktop half, part
// 2): the project-detail family's WRITE cores — core/hurdles.ts +
// devboard/misc.ts's backlog-doc routes + the logo remove (index.ts:1113)
// @ the island pin 9b12b7e0, ported route-for-route.
//
// The outbox entity spellings are the families' PINNED tombstone kinds —
// 'hurdle' (deltaTableFamily's own map) and 'backlog_doc' — plus
// project.logo.delete for the remove; any other spelling wedges the dirty
// seam (the pull would not see the queued ops that own these rows).
//
// The parity sources:
//
//      42  POST   /api/projects/:projectId/hurdles        createHurdleSchema
//      83  POST   /api/projects/:projectId/hurdles/reorder hurdleReorderSchema
//      99  PATCH  /api/hurdles/:id                        updateHurdleSchema
//     120  DELETE /api/hurdles/:id                        pre-read 404 + tombstone
//      92  POST   /api/projects/:projectId/backlog/docs   createBacklogDocSchema
//     114  PATCH  /api/backlog/docs/:id                   updateBacklogDocSchema
//     135  DELETE /api/backlog/docs/:id                   pre-read 404 + tombstone
//     1113 DELETE /api/projects/:id/logo                  logo_path = NULL
//
// The server's history-log rows (the note POST's change trail + the backlog
// routes' logHistory calls) are NOT mirrored into the local feed — the
// drain ships the route, the SERVER writes its own history row, the pull
// brings it: the honest degradation class the M22 record set (the feed's
// note/doc events land with the round-trip, never locally fabricated).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ---- the hurdles -----------------------------------------------------------

// HurdleCreateBody is createHurdleSchema (validation/schemas.ts:92) — id?
// uuid, text 1..5000 (the route splits the lines; each lands its own row,
// sliced to 500 chars).
type HurdleCreateBody struct {
	ID   string
	Text string
}

// HurdlePatchBody is updateHurdleSchema (:99) — text? 1..500, status?
// open|solved, sort_order? int (ACCEPTED but ignored: the route's own arms
// read only status + text).
type HurdlePatchBody struct {
	Text      string
	TextSet   bool
	Status    string
	StatusSet bool
}

// HurdleWriteResult is one core's outcome (Duplicate: the S05 §8.2.2
// replay arm — a landed client id answers the create's SAME body shape at
// 200 with duplicate:true, never a second row; the M24 consumption of the
// M23 web half).
type HurdleWriteResult struct {
	OK        bool
	Code      WriteCode
	IDs       []string
	Duplicate bool
}

// CreateHurdles is POST /api/projects/:projectId/hurdles (hurdles.ts:42):
// the multi-line composer — every non-empty line (max 50) its own row,
// sliced to 500 chars, sort_order continuing the count, the birth stamp ONE
// now for created_at + updated_at (the M16 composer law), the project touch,
// and one idempotent hurdle.create op PER LINE (the client ids ride the
// payloads).
//
// M24 (the create-dedupe consumption, the web half v0.4.1.76): the route
// now honors the carried id — one op → one row → one id (decision D-162 in
// PROGRESS): an id-bearing create is SINGLE-LINE (id + a multi-line text is
// ambiguous and answers invalid_input, exactly the wire's grammar), and a
// landed id replays through the S05 §8.2.2 guard ('mine' → 200 same-body +
// duplicate:true; 'foreign' → 409 id_conflict; the store's WriteCode arm).
// The desktop's drained create ops are always single-line (one queued op per
// line), so the grammar is dead-honest for the drain.
func (s *Store) CreateHurdles(ctx context.Context, userID, projectID string, body HurdleCreateBody, mintID func() string, now string) (HurdleWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return HurdleWriteResult{}, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return HurdleWriteResult{}, err
	} else if !ok {
		return HurdleWriteResult{OK: false, Code: WriteNotFound}, nil
	}

	// The composer's line grammar: split on \r?\n+, trim, drop empties,
	// cap at 50.
	rawLines := strings.Split(body.Text, "\n")
	var lines []string
	for _, ln := range rawLines {
		ln = strings.TrimSuffix(ln, "\r")
		ln = strings.TrimSpace(ln)
		if ln != "" {
			lines = append(lines, ln)
		}
	}
	if len(lines) > 50 {
		lines = lines[:50]
	}
	if len(lines) == 0 {
		return HurdleWriteResult{OK: false, Code: WriteInvalidInput}, nil
	}
	// M24 (D-162, the wire's own grammar — hurdles.ts:88): the id-bearing
	// create is SINGLE-LINE — one op → one row → one id; an id + a
	// multi-line text is ambiguous and answers invalid_input.
	if body.ID != "" && len(lines) > 1 {
		return HurdleWriteResult{OK: false, Code: WriteInvalidInput}, nil
	}
	// M24 (the S05 §8.2.2 guard, the web half v0.4.1.76): a landed client id
	// replays — 'mine' answers the create's SAME body shape at 200 with
	// duplicate:true (never a second row, never a 500 on the PK, no phantom
	// project re-stamp); 'foreign' answers the ownership failure (409
	// id_conflict). The CreateDevTask replay shape verbatim.
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx,
			`SELECT p.user_id FROM hurdles h JOIN projects p ON p.id = h.project_id WHERE h.id = ?`,
			body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner != userID {
				return HurdleWriteResult{OK: false, Code: WriteIDConflict}, nil
			}
			return HurdleWriteResult{OK: true, IDs: []string{body.ID}, Duplicate: true}, nil
		case err != sql.ErrNoRows:
			return HurdleWriteResult{}, fmt.Errorf("store: create hurdles replay: %w", err)
		}
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM hurdles WHERE project_id = ?`, projectID).Scan(&count); err != nil {
		return HurdleWriteResult{}, fmt.Errorf("store: create hurdles count: %w", err)
	}
	sortOrder := count
	ids := make([]string, 0, len(lines))
	for _, line := range lines {
		id := body.ID
		if id == "" {
			id = mintID()
		}
		if r := []rune(line); len(r) > 500 {
			line = string(r[:500])
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO hurdles (id, project_id, text, status, sort_order, created_at, updated_at)
                         VALUES (?, ?, ?, 'open', ?, ?, ?)`,
			id, projectID, line, sortOrder, now, now); err != nil {
			return HurdleWriteResult{}, fmt.Errorf("store: create hurdle: %w", err)
		}
		sortOrder++
		ids = append(ids, id)
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return HurdleWriteResult{}, err
	}
	for i, id := range ids {
		payload, err := json.Marshal(map[string]any{"id": id, "project_id": projectID, "text": lineOf(lines, i)})
		if err != nil {
			return HurdleWriteResult{}, err
		}
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "POST", Entity: "hurdle.create", EntityID: id,
			ClientID: id, Payload: string(payload),
		}); err != nil {
			return HurdleWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return HurdleWriteResult{}, err
	}
	return HurdleWriteResult{OK: true, IDs: ids}, nil
}

// lineOf is the i-th line's SLICED text (the drained body's slice mirrors
// the stored row — the server slices at its own insert the same way).
func lineOf(lines []string, i int) string {
	line := lines[i]
	if r := []rune(line); len(r) > 500 {
		return string(r[:500])
	}
	return line
}

// ReorderHurdles is POST /api/projects/:projectId/hurdles/reorder
// (hurdles.ts:83): each id's sort_order = its index + the row stamp (0077),
// the project touch, one hurdle.reorder op (the whole-order payload; the
// op replaces the previous queued reorder of the same project — the
// coalesce family key).
func (s *Store) ReorderHurdles(ctx context.Context, userID, projectID string, ids []string, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return WriteOK, err
	} else if !ok {
		return WriteNotFound, nil
	}
	for i, id := range ids {
		if _, err := tx.ExecContext(ctx,
			`UPDATE hurdles SET sort_order = ?, updated_at = ? WHERE id = ? AND project_id = ?`,
			i, now, id, projectID); err != nil {
			return WriteOK, fmt.Errorf("store: reorder hurdle: %w", err)
		}
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return WriteOK, err
	}
	payload, err := json.Marshal(map[string]any{"ids": ids})
	if err != nil {
		return WriteOK, err
	}
	// One standing reorder per project: the older queued reorder of the same
	// project is superseded (its ids are stale by construction).
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity = 'hurdle.reorder' AND entity_id = ?`, projectID); err != nil {
		return WriteOK, fmt.Errorf("store: reorder hurdle supersede: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "hurdle.reorder", EntityID: projectID,
		Payload: string(payload),
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// PatchHurdle is PATCH /api/hurdles/:id (hurdles.ts:99): the ownership
// pre-read (ANY project of the user — no deleted_at filter, the route's own
// subquery), the status arm (status + solved_at + the row stamp + the
// project touch) then the text arm (text + the row stamp), the coalesced
// patch op carrying the base = the row's own updated_at (0077's stamp).
func (s *Store) PatchHurdle(ctx context.Context, userID, hurdleID string, body HurdlePatchBody, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id, updated_at FROM hurdles WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		hurdleID, userID).Scan(&row.ProjectID, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: patch hurdle pre-read: %w", err)
	}
	if body.StatusSet {
		solved := any(nil)
		if body.Status == "solved" {
			solved = now
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE hurdles SET status = ?, solved_at = ?, updated_at = ? WHERE id = ?`,
			body.Status, solved, now, hurdleID); err != nil {
			return WriteOK, fmt.Errorf("store: patch hurdle status: %w", err)
		}
		if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
			return WriteOK, err
		}
	}
	if body.TextSet {
		if _, err := tx.ExecContext(ctx,
			`UPDATE hurdles SET text = ?, updated_at = ? WHERE id = ?`,
			body.Text, now, hurdleID); err != nil {
			return WriteOK, fmt.Errorf("store: patch hurdle text: %w", err)
		}
	}
	base := ""
	if row.UpdatedAt != nil {
		base = *row.UpdatedAt
	}
	payload, err := json.Marshal(hurdlePatchPayload(body))
	if err != nil {
		return WriteOK, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "hurdle.patch", EntityID: hurdleID,
		Payload: string(payload), BaseUpdatedAt: base,
	}, "hurdle", "patch")
	if err != nil {
		return WriteOK, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "hurdle.patch", EntityID: hurdleID,
			Payload: string(payload), BaseUpdatedAt: base,
		}); err != nil {
			return WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

func hurdlePatchPayload(body HurdlePatchBody) map[string]any {
	m := map[string]any{}
	if body.TextSet {
		m["text"] = body.Text
	}
	if body.StatusSet {
		m["status"] = body.Status
	}
	return m
}

// DeleteHurdle is DELETE /api/hurdles/:id (hurdles.ts:120): the pre-read
// gates the removal (a foreign/missing id is the 404), the local row goes +
// the project touch + the coalesced hurdle.delete op.
func (s *Store) DeleteHurdle(ctx context.Context, userID, hurdleID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var projectID string
	err = tx.QueryRowContext(ctx,
		`SELECT project_id FROM hurdles WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		hurdleID, userID).Scan(&projectID)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete hurdle pre-read: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM hurdles WHERE id = ?`, hurdleID); err != nil {
		return WriteOK, fmt.Errorf("store: delete hurdle: %w", err)
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return WriteOK, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "hurdle.delete", EntityID: hurdleID,
	}, "hurdle", "delete")
	if err != nil {
		return WriteOK, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "hurdle.delete", EntityID: hurdleID,
		}); err != nil {
			return WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ---- the backlog plan docs --------------------------------------------------

// BacklogDocBody is createBacklogDocSchema + updateBacklogDocSchema
// (devboard/schemas.ts): the create carries title 1..200 + content 0..50000
// + (M24, the web half v0.4.1.76) the OPTIONAL uuid id — the S05 §8.2.2
// client-id contract; the patch carries the two optional fields (the Set
// flags distinguish absent from present).
type BacklogDocBody struct {
	ID         string
	Title      string
	Content    string
	TitleSet   bool
	ContentSet bool
}

// CreateBacklogDoc is POST /api/projects/:projectId/backlog/docs
// (misc.ts:92): the INSERT (birth stamp ONE now), the project touch, the
// idempotent backlog_doc.create op. The revision + the history rows are the
// server's own (the drain lands them; the pull brings the history event).
//
// M24 (the create-dedupe consumption, the web half v0.4.1.76): the optional
// client id is CANONICAL — the row carries it, the drained payload rides it
// (THE round's one seam: the payload gains the id key), and a landed id
// replays through the S05 §8.2.2 guard ('mine' → 200 same-body +
// duplicate:true; 'foreign' → 409 id_conflict). With the server honoring
// the payload id, the create's 2xx body id equals the client's and the
// drain's RetargetClientBorn no-ops by design (the machinery stays as
// belt-and-braces for a server-minted path).
func (s *Store) CreateBacklogDoc(ctx context.Context, userID, projectID string, body BacklogDocBody, mintID func() string, now string) (HurdleWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return HurdleWriteResult{}, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return HurdleWriteResult{}, err
	} else if !ok {
		return HurdleWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	// M24 (the S05 §8.2.2 guard — the CreateDevTask replay shape verbatim):
	// a landed client id is the replay of a create whose first response was
	// lost (the transport-unknown window) — 'mine' answers the create's SAME
	// body shape at 200 with duplicate:true, never a second row; 'foreign'
	// answers the ownership failure.
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx,
			`SELECT p.user_id FROM backlog_docs d JOIN projects p ON p.id = d.project_id WHERE d.id = ?`,
			body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner != userID {
				return HurdleWriteResult{OK: false, Code: WriteIDConflict}, nil
			}
			return HurdleWriteResult{OK: true, IDs: []string{body.ID}, Duplicate: true}, nil
		case err != sql.ErrNoRows:
			return HurdleWriteResult{}, fmt.Errorf("store: create backlog doc replay: %w", err)
		}
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO backlog_docs (id, project_id, title, content, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?)`,
		id, projectID, body.Title, body.Content, now, now); err != nil {
		return HurdleWriteResult{}, fmt.Errorf("store: create backlog doc: %w", err)
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return HurdleWriteResult{}, err
	}
	payload, err := json.Marshal(map[string]any{"id": id, "title": body.Title, "content": body.Content, "project_id": projectID})
	if err != nil {
		return HurdleWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "backlog_doc.create", EntityID: id,
		ClientID: id, Payload: string(payload),
	}); err != nil {
		return HurdleWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return HurdleWriteResult{}, err
	}
	return HurdleWriteResult{OK: true, IDs: []string{id}}, nil
}

// PatchBacklogDoc is PATCH /api/backlog/docs/:id (misc.ts:114): the owned
// pre-read, the merged title/content (each falls to the row's own), the row
// stamp, the project touch, the coalesced patch op with the LWW base.
func (s *Store) PatchBacklogDoc(ctx context.Context, userID, docID string, body BacklogDocBody, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
		Title     string
		Content   string
		UpdatedAt string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT d.project_id, d.title, d.content, d.updated_at FROM backlog_docs d
                 JOIN projects p ON p.id = d.project_id
                 WHERE d.id = ? AND p.user_id = ?`, docID, userID).
		Scan(&row.ProjectID, &row.Title, &row.Content, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: patch backlog doc pre-read: %w", err)
	}
	title, content := row.Title, row.Content
	if body.TitleSet {
		title = body.Title
	}
	if body.ContentSet {
		content = body.Content
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE backlog_docs SET title = ?, content = ?, updated_at = ? WHERE id = ?`,
		title, content, now, docID); err != nil {
		return WriteOK, fmt.Errorf("store: patch backlog doc: %w", err)
	}
	if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
		return WriteOK, err
	}
	payloadM := map[string]any{}
	if body.TitleSet {
		payloadM["title"] = body.Title
	}
	if body.ContentSet {
		payloadM["content"] = body.Content
	}
	payload, err := json.Marshal(payloadM)
	if err != nil {
		return WriteOK, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "backlog_doc.patch", EntityID: docID,
		Payload: string(payload), BaseUpdatedAt: row.UpdatedAt,
	}, "backlog_doc", "patch")
	if err != nil {
		return WriteOK, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "backlog_doc.patch", EntityID: docID,
			Payload: string(payload), BaseUpdatedAt: row.UpdatedAt,
		}); err != nil {
			return WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// DeleteBacklogDoc is DELETE /api/backlog/docs/:id (misc.ts:135): the
// owned pre-read gates the 404, the local row goes, the coalesced
// backlog_doc.delete op.
func (s *Store) DeleteBacklogDoc(ctx context.Context, userID, docID string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var projectID string
	err = tx.QueryRowContext(ctx,
		`SELECT d.project_id FROM backlog_docs d
                 JOIN projects p ON p.id = d.project_id
                 WHERE d.id = ? AND p.user_id = ?`, docID, userID).Scan(&projectID)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete backlog doc pre-read: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM backlog_docs WHERE id = ?`, docID); err != nil {
		return WriteOK, fmt.Errorf("store: delete backlog doc: %w", err)
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "backlog_doc.delete", EntityID: docID,
	}, "backlog_doc", "delete")
	if err != nil {
		return WriteOK, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "backlog_doc.delete", EntityID: docID,
		}); err != nil {
			return WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ---- the logo remove ---------------------------------------------------------

// DeleteProjectLogo is DELETE /api/projects/:id/logo (index.ts:1113): the
// owned project gate, logo_path = NULL + the row stamp, the
// project.logo.delete op (the server deletes the GitHub bytes when the op
// drains). The cache's logo:<id> bytes stay (the placeholder renders from
// the NULL row; the bytes are harmless until evicted).
func (s *Store) DeleteProjectLogo(ctx context.Context, userID, projectID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return WriteOK, err
	} else if !ok {
		return WriteNotFound, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET logo_path = NULL, updated_at = ? WHERE id = ?`, now, projectID); err != nil {
		return WriteOK, fmt.Errorf("store: delete project logo: %w", err)
	}
	// THE UN-LANDED UPLOAD CANCEL (the id-window ordering law): a pending
	// media-queue logo PUT for the same project is MOOT — the remove wins
	// locally, and letting the stuck upload drain later would RE-SET the
	// logo the user just removed (the two lanes carry no cross-ordering).
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM media_queue WHERE kind = 'logo' AND target_id = ? AND state != ?`,
		projectID, MediaQueueStateDead); err != nil {
		return WriteOK, fmt.Errorf("store: delete project logo (cancel upload): %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "project.logo.delete", EntityID: projectID,
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// RetargetClientBorn renames a client-born row to the server's canonical id
// when its non-idempotent create drained (the M22b reconciliation): the
// mirrored row's id, every queued op of the family addressing it, and the
// reorder payloads that name it all move to the server's id in ONE
// transaction — the family's later ops ship against the id the server
// knows and the pull upserts the same row.
func (s *Store) RetargetClientBorn(ctx context.Context, table, family, clientID, serverID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE `+table+` SET id = ? WHERE id = ?`, serverID, clientID); err != nil {
		return fmt.Errorf("store: retarget %s row: %w", table, err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE outbox SET entity_id = ? WHERE entity LIKE ? AND entity_id = ?`,
		serverID, family+".%", clientID); err != nil {
		return fmt.Errorf("store: retarget %s ops: %w", family, err)
	}
	// The reorder payloads name the client id inside their ids array — swap
	// it in place (a uuid never overlaps another in the JSON text).
	rows, err := tx.QueryContext(ctx,
		`SELECT seq, payload FROM outbox WHERE entity = ? AND payload LIKE ?`,
		family+".reorder", "%"+clientID+"%")
	if err != nil {
		return fmt.Errorf("store: retarget %s reorder read: %w", family, err)
	}
	type rope struct {
		seq     int64
		payload string
	}
	var ropes []rope
	for rows.Next() {
		var r rope
		if err := rows.Scan(&r.seq, &r.payload); err != nil {
			rows.Close()
			return fmt.Errorf("store: retarget %s reorder scan: %w", family, err)
		}
		ropes = append(ropes, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: retarget %s reorder walk: %w", family, err)
	}
	for _, r := range ropes {
		fixed := strings.ReplaceAll(r.payload, clientID, serverID)
		if fixed == r.payload {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE outbox SET payload = ? WHERE seq = ?`, fixed, r.seq); err != nil {
			return fmt.Errorf("store: retarget %s reorder write: %w", family, err)
		}
	}
	return tx.Commit()
}
