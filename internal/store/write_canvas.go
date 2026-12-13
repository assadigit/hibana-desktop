package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// write_canvas.go — M17 (the canvas/whiteboard round, the write half —
// RECON §49's recorded design): the family's ONE write core. The web's own
// conflict machinery is queue.js + POST /api/canvas/sync's idempotent LWW
// (the batch upsert: per-element zod tolerance, newest-per-id dedupe, the
// stored-row-newer skip); the desktop's answer keeps the SAME contract:
//
//   - the write core applies the LWW batch to the MIRROR (the same
//     newest-per-id dedupe + the same stored-newer skip) and enqueues one
//     outbox op per element (canvas_element.sync — the full-state payload
//     the batch wraps, base = the local truth's own moment) in the SAME
//     transaction;
//   - the page's own queue.js keeps working VERBATIM inside the window:
//     the flush POSTs /api/canvas/sync → Lane B answers 200 → the page's
//     IndexedDB queue clears + the badge shows Saved — the server
//     round-trip rides the desktop's own outbox drain instead (the M11
//     composer precedent);
//   - the delta apply's dirty seam does the rest (dao_delta.go's LWW-verdict
//     arm): a queued op's local truth survives pulls until the drain ships
//     it; a served row past the base converges the mirror and drops the
//     moot op (the same verdict the web's long-offline flush suffers).
//
// The promote arm (POST /api/canvas/elements/:id/promote) is deliberately
// NOT owned: the web's own page never queues it (canvas.js sends it direct
// — it is an online action by the web's own design), so the desktop matches
// the web 1:1 (Lane C: online the gateway answers it, offline it honestly
// fails exactly as the web's offline page does).

// CanvasElement is one validated element of the sync batch (the zod grammar
// localapi/canvas.go ports; the write core takes validated rows only).
type CanvasElement struct {
	ID              string
	Type            string
	X, Y            float64
	Width, Height   *float64
	Color           string
	Content         string
	FontSize        *int64
	TextAlign       *string
	PromotedProject *string
	ZIndex          int64
	Deleted, Locked int64
	Angle           *float64
	Board           string
	CreatedAt       string
	UpdatedAt       string
}

// CanvasSyncResult is the wire response shape: the applied ids (in the
// batch's newest-per-id order), the skipped count (validation rejects +
// LWW losers), and the server-shape serverUpdatedAt (MAX over the user's
// rows — the mirror's whole board, not one board: the route's own answer).
type CanvasSyncResult struct {
	Applied         []string
	Skipped         int
	ServerUpdatedAt string
}

// canvasPayload builds the outbox op's payload: the batch-of-one the drain
// ships ({"elements":[…]} — the same wire the page's own flush sends). The
// key order is the map's (irrelevant: the payload is opaque to the dirty
// seam and re-validated by the server's own zod).
func canvasPayload(el CanvasElement) string {
	row := map[string]any{
		"id": el.ID, "type": el.Type, "x": el.X, "y": el.Y,
		"width": nil, "height": nil, "color": el.Color, "content": el.Content,
		"font_size": nil, "text_align": nil, "promoted_project_id": nil,
		"z_index": el.ZIndex, "deleted": el.Deleted, "locked": el.Locked,
		"angle": nil, "board": el.Board, "created_at": el.CreatedAt,
		"updated_at": el.UpdatedAt,
	}
	if el.Width != nil {
		row["width"] = *el.Width
	}
	if el.Height != nil {
		row["height"] = *el.Height
	}
	if el.FontSize != nil {
		row["font_size"] = *el.FontSize
	}
	if el.TextAlign != nil {
		row["text_align"] = *el.TextAlign
	}
	if el.PromotedProject != nil {
		row["promoted_project_id"] = *el.PromotedProject
	}
	if el.Angle != nil {
		row["angle"] = *el.Angle
	}
	raw, err := json.Marshal(map[string]any{"elements": []any{row}})
	if err != nil {
		return "" // unreachable: every value is JSON-shaped by the validator
	}
	return string(raw)
}

// CanvasSyncLocal applies one validated LWW batch to the mirror + enqueues
// the per-element outbox ops, in ONE transaction (the write core's own law).
// The callers hand the zod-validated rows (the invalid ones already counted
// as skipped — the AP-34 per-element tolerance, ported).
func (s *Store) CanvasSyncLocal(ctx context.Context, userID string, elements []CanvasElement) (CanvasSyncResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CanvasSyncResult{}, err
	}
	defer tx.Rollback()

	// The newest-per-id dedupe (the route's own pre-upsert step: the offline
	// queue can hold several writes for one element, and array order is not
	// time order — the queue's keys are random uuids).
	newest := make(map[string]CanvasElement, len(elements))
	var order []string
	for _, el := range elements {
		if cur, ok := newest[el.ID]; ok && el.UpdatedAt <= cur.UpdatedAt {
			continue
		}
		if _, ok := newest[el.ID]; !ok {
			order = append(order, el.ID)
		}
		newest[el.ID] = el
	}

	out := CanvasSyncResult{Applied: []string{}}
	for _, id := range order {
		el := newest[id]
		// The LWW compare (Q4-A verbatim): a stored row newer or equal
		// than the incoming edit keeps the row (the skip — the response's
		// applied list stays without it).
		var stored string
		err := tx.QueryRowContext(ctx,
			`SELECT updated_at FROM canvas_elements WHERE id = ? AND user_id = ?`, id, userID).Scan(&stored)
		switch {
		case err == sql.ErrNoRows:
			// a new element — falls through to the upsert
		case err != nil:
			return CanvasSyncResult{}, fmt.Errorf("store: canvas sync read %s: %w", id, err)
		default:
			if el.UpdatedAt <= stored {
				continue // LWW: the stored row wins
			}
		}
		if err := upsertCanvasTx(ctx, tx, userID, el); err != nil {
			return CanvasSyncResult{}, err
		}
		// The coalesceTx 'sync' arm's collapse, inline (the write core's own
		// one-tx law — the outbox never accumulates superseded full-state
		// batches): a queued canvas_element.sync of the same element is
		// restated in full by this one — the earlier op can never matter
		// (the server's own LWW compares the same clock).
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM outbox WHERE entity = ? AND entity_id = ?`,
			"canvas_element.sync", el.ID); err != nil {
			return CanvasSyncResult{}, fmt.Errorf("store: canvas sync collapse %s: %w", el.ID, err)
		}
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op:            "POST",
			Entity:        "canvas_element.sync",
			EntityID:      el.ID,
			Payload:       canvasPayload(el),
			BaseUpdatedAt: el.UpdatedAt,
		}); err != nil {
			return CanvasSyncResult{}, fmt.Errorf("store: canvas sync enqueue %s: %w", el.ID, err)
		}
		out.Applied = append(out.Applied, el.ID)
	}

	// The route's serverUpdatedAt: MAX over the user's WHOLE set (both
	// boards — the sync response's own shape).
	var maxStamp sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT MAX(updated_at) FROM canvas_elements WHERE user_id = ?`, userID).Scan(&maxStamp); err != nil {
		return CanvasSyncResult{}, fmt.Errorf("store: canvas sync max: %w", err)
	}
	out.ServerUpdatedAt = maxStamp.String
	if err := tx.Commit(); err != nil {
		return CanvasSyncResult{}, fmt.Errorf("store: canvas sync commit: %w", err)
	}
	return out, nil
}

// upsertCanvasTx writes one element row (the mirror's column set — the
// served allow-list verbatim).
func upsertCanvasTx(ctx context.Context, tx *sql.Tx, userID string, el CanvasElement) error {
	createdAt := el.CreatedAt
	if createdAt == "" {
		createdAt = el.UpdatedAt // the route's own createdAt default (the stored row's, else now)
	}
	var width, height, fontSize, textAlign, promoted, angle any
	if el.Width != nil {
		width = *el.Width
	}
	if el.Height != nil {
		height = *el.Height
	}
	if el.FontSize != nil {
		fontSize = *el.FontSize
	}
	if el.TextAlign != nil {
		textAlign = *el.TextAlign
	}
	if el.PromotedProject != nil {
		promoted = *el.PromotedProject
	}
	if el.Angle != nil {
		angle = *el.Angle
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO canvas_elements (id, user_id, type, x, y, width, height, color, content,
                   font_size, text_align, promoted_project_id, z_index, deleted, locked, angle,
                   board, created_at, updated_at)
                 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
                 ON CONFLICT(id) DO UPDATE SET
                   type = excluded.type, x = excluded.x, y = excluded.y, width = excluded.width,
                   height = excluded.height, color = excluded.color, content = excluded.content,
                   font_size = excluded.font_size, text_align = excluded.text_align,
                   promoted_project_id = excluded.promoted_project_id, z_index = excluded.z_index,
                   deleted = excluded.deleted, locked = excluded.locked, angle = excluded.angle,
                   board = excluded.board, updated_at = excluded.updated_at
                 WHERE canvas_elements.user_id = ?`,
		el.ID, userID, el.Type, el.X, el.Y, width, height, el.Color, el.Content,
		fontSize, textAlign, promoted, el.ZIndex, el.Deleted, el.Locked, angle,
		el.Board, createdAt, el.UpdatedAt, userID); err != nil {
		return fmt.Errorf("store: canvas upsert %s: %w", el.ID, err)
	}
	return nil
}

// CanvasMaxUpdated answers MAX(updated_at) over one board's live set — the
// GET /api/canvas/full response's serverUpdatedAt arm (” over an empty
// board; the caller renders null).
func (s *Store) CanvasMaxUpdated(ctx context.Context, userID, board string) (string, error) {
	var maxStamp sql.NullString
	if err := s.db.QueryRowContext(ctx,
		`SELECT MAX(updated_at) FROM canvas_elements WHERE user_id = ? AND board = ? AND deleted = 0`,
		userID, board).Scan(&maxStamp); err != nil {
		return "", fmt.Errorf("store: canvas max updated: %w", err)
	}
	return maxStamp.String, nil
}

// RawQueryAll reads arbitrary rows as decoded maps (the localapi reads'
// shape-agnostic helper — RawQueryRow's sibling; Lane B arms over tables
// whose column sets the served contract owns).
func (s *Store) RawQueryAll(ctx context.Context, query string, args []any) ([]map[string]any, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: raw query all: %w", err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("store: raw query columns: %w", err)
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("store: raw query scan: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				row[c] = string(b)
			} else {
				row[c] = vals[i]
			}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
