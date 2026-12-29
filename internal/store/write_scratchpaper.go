package store

// write_scratchpaper.go — THE TWIN PORT (WEB-8..WEB-12) — the Scratch
// Paper's LOCAL write core (the web's src/routes/scratchpaper.ts at the
// pin 00729f56, ported row-for-row): the account's ONE row (user_id PK),
// whole-object upsert semantics — the canvas_elements LWW law verbatim:
//
//   · the CLIENT's edit moment (body.updated_at, UTC ISO) is the LWW key —
//     stored as-is, so a long-offline queued edit keeps its TRUE moment and
//     a newer row wins the compare;
//   · an incoming write applies only when its stamp is STRICTLY newer than
//     the stored row's; an EQUAL stamp is an idempotent no-op and an OLDER
//     stamp is skipped (applied:false) — both answer 200 with the row's
//     CURRENT truth so the losing writer reconciles without a second fetch
//     (never a 409);
//   · `revision` bumps only on the applied write (the same-moment
//     tiebreak the queue's double-drain needs — and the desktop applier's
//     second monotonic key);
//   · the field-less body is a read-only no-op (a "touch" write would bump
//     the stamp for nothing).
//
// The queued op: entity scratch_paper.patch (Op PUT — the coalesce patch
// verb merges consecutive local writes field-wise, the newest moment
// winning), EntityID "paper" (the one row), Payload the RAW request body
// verbatim (the drain replays it byte-for-byte — the settings.patch
// precedent). The server's own writeRow runs the SAME LWW verdict
// server-side; the next `scratch` pull re-serves the row and the local LWW
// compare converges.

import (
	"context"
	"database/sql"
	"fmt"
)

// ScratchPaperRow is the paper's whole row (the GET's answer shape — the
// wire's own field order: content, color, pattern, updated_at, revision).
type ScratchPaperRow struct {
	Content   string  `json:"content"`
	Color     string  `json:"color"`
	Pattern   string  `json:"pattern"`
	UpdatedAt *string `json:"updated_at"`
	Revision  int64   `json:"revision"`
}

// ScratchPaperResult is the PUT/PATCH core's verdict (the wire's own
// answer: {ok, applied, ...row}).
type ScratchPaperResult struct {
	OK      bool
	Applied bool
	Row     ScratchPaperRow
}

// ReadScratchPaper is the web's readRow + the honest defaults: the row, or
// the born truth for an account that never wrote ({”, 'yellow', 'lines',
// null, 0} — a READ never creates the row).
func (s *Store) ReadScratchPaper(ctx context.Context, userID string) (ScratchPaperRow, error) {
	row := ScratchPaperRow{Color: "yellow", Pattern: "lines", Revision: 0}
	err := s.db.QueryRowContext(ctx,
		`SELECT content, color, pattern, updated_at, revision FROM scratch_papers WHERE user_id = ?`,
		userID).Scan(&row.Content, &row.Color, &row.Pattern, &row.UpdatedAt, &row.Revision)
	if err == sql.ErrNoRows {
		return ScratchPaperRow{Color: "yellow", Pattern: "lines", Revision: 0}, nil
	}
	if err != nil {
		return row, fmt.Errorf("store: read scratch paper: %w", err)
	}
	if row.Pattern == "" {
		row.Pattern = "lines" // the pre-0083 NULL-pattern twin (the web's own read guard)
	}
	return row, nil
}

// ScratchPaperWrite is the validated PUT/PATCH body (putSchema's parsed
// form — the fields that moved this edit; HasField carries the field's
// PRESENCE so a JSON null vs an absent key stay distinct exactly as the
// zod .optional() grammar keeps them).
type ScratchPaperWrite struct {
	Content   *string
	Color     *string
	Pattern   *string
	UpdatedAt *string
}

// WriteScratchPaper is the web's writeRow core: the whole-row replace with
// the LWW verdict + the revision bump + the queued op, ONE transaction.
// `now` stamps the write when the body carries no client moment (an
// online debounced save — newer than any stored stamp, always applies).
func (s *Store) WriteScratchPaper(ctx context.Context, userID string, w ScratchPaperWrite, payload string, now string) (ScratchPaperResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ScratchPaperResult{}, err
	}
	defer tx.Rollback()

	// readRow (the same SELECT the GET rides).
	prev := ScratchPaperRow{Color: "yellow", Pattern: "lines", Revision: 0}
	haveRow := false
	err = tx.QueryRowContext(ctx,
		`SELECT content, color, pattern, updated_at, revision FROM scratch_papers WHERE user_id = ?`,
		userID).Scan(&prev.Content, &prev.Color, &prev.Pattern, &prev.UpdatedAt, &prev.Revision)
	if err == nil {
		haveRow = true
	} else if err != sql.ErrNoRows {
		return ScratchPaperResult{}, fmt.Errorf("store: scratch paper read: %w", err)
	}
	if prev.Pattern == "" {
		prev.Pattern = "lines" // the pre-0083 NULL (the web's prevPattern guard)
	}

	// The field-less body — the read-only no-op (the stored truth untouched).
	if w.Content == nil && w.Color == nil && w.Pattern == nil {
		if !haveRow {
			prev.UpdatedAt = nil
		}
		return ScratchPaperResult{OK: true, Applied: false, Row: prev}, nil
	}

	incoming := now
	if w.UpdatedAt != nil && *w.UpdatedAt != "" {
		incoming = *w.UpdatedAt
	}
	// The LWW verdict: a stored row with a stamp answers only to a
	// STRICTLY newer write (equal = the replayed op's echo, older = the
	// stale queued edit); a NULL stamp always loses (the write applies).
	if haveRow && prev.UpdatedAt != nil && incoming <= *prev.UpdatedAt {
		return ScratchPaperResult{OK: true, Applied: false, Row: prev}, nil
	}

	next := prev
	if w.Content != nil {
		next.Content = *w.Content
	}
	if w.Color != nil {
		next.Color = *w.Color
	}
	if w.Pattern != nil {
		next.Pattern = *w.Pattern
	}
	next.UpdatedAt = &incoming
	next.Revision = prev.Revision + 1

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO scratch_papers (user_id, content, color, updated_at, revision, pattern)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET content = excluded.content, color = excluded.color,
		   updated_at = excluded.updated_at, revision = excluded.revision, pattern = excluded.pattern`,
		userID, next.Content, next.Color, *next.UpdatedAt, next.Revision, next.Pattern); err != nil {
		return ScratchPaperResult{}, fmt.Errorf("store: scratch paper upsert: %w", err)
	}

	op := OutboxOp{Op: "PUT", Entity: "scratch_paper.patch", EntityID: "paper", Payload: payload}
	merged, err := coalesceTx(ctx, tx, op, "scratch_paper", "patch")
	if err != nil {
		return ScratchPaperResult{}, err
	}
	if !merged {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return ScratchPaperResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ScratchPaperResult{}, err
	}
	return ScratchPaperResult{OK: true, Applied: true, Row: next}, nil
}
