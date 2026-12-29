package store

// write_linkdump.go — THE TWIN PORT (WEB-8..WEB-12) — the Link Dump's
// LOCAL write cores (the web's src/routes/linkdump.ts at the pin
// 00729f56, ported row-for-row): the account-level URL holding area —
// captures (the CLIENT-generated id is the idempotent replay identity —
// rule 2's offline-creatable class), hard deletes (+ the server's own
// tombstone write when the op drains), the clear + the clear-UNDO restore
// arms. The route layer owns the URL normalizer + the note cleaner (the
// web's zod walls); this file takes the validated fields and owns the
// mirror rows + the queued ops:
//
//   · link_dump.create  → POST /api/linkdump        (the idempotent
//     capture — same user + same id answers the existing row; the payload
//     rides the RAW body so the drain replays the web client's own bytes);
//   · link_dump.delete  → DELETE /api/linkdump/:id  (the hard delete; the
//     server writes its own tombstone same-tx when the op drains);
//   · link_dump.clear   → POST /api/linkdump/clear  (ONE entity for both
//     arms: the clear rides payload {} and the clear-UNDO restore rides
//     payload {"restore":[…]} — the web's own one-route shape; the
//     coalesce clear-verb collapses consecutive clears so the LAST one
//     restates the collection's whole truth, exactly the web's queue
//     order law).
//
// The 409 id_conflict class (another account holds the id) answers through
// the drain (the single-account mirror cannot see it locally) — the
// idempotent-create family's standing law.

import (
	"context"
	"database/sql"
	"fmt"
)

// LinkDumpRow is one link_dumps row (the wire's own SELECT * field order).
type LinkDumpRow struct {
	ID         string
	UserID     string
	URL        string
	Domain     string
	Title      *string
	FaviconURL *string
	ThumbURL   *string
	MetaStatus string
	Note       *string
	CreatedAt  string
	UpdatedAt  string
}

const linkDumpCols = `id, user_id, url, domain, title, favicon_url, thumb_url, meta_status, note, created_at, updated_at`

// LinkDumpList is GET /api/linkdump's read: the newest-first page + the
// true total (the web's listRows + countRows pair, ORDER BY created_at
// DESC, rowid DESC — the collection's canonical ordering).
func (s *Store) LinkDumpList(ctx context.Context, userID string, limit, offset int) ([]LinkDumpRow, int, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+linkDumpCols+` FROM link_dumps WHERE user_id = ? ORDER BY created_at DESC, rowid DESC LIMIT ? OFFSET ?`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("store: linkdump list: %w", err)
	}
	defer rows.Close()
	var out []LinkDumpRow
	for rows.Next() {
		l, serr := scanLinkDumpRow(rows)
		if serr != nil {
			return nil, 0, serr
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM link_dumps WHERE user_id = ?`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: linkdump count: %w", err)
	}
	return out, total, nil
}

func scanLinkDumpRow(sc interface{ Scan(...any) error }) (LinkDumpRow, error) {
	var l LinkDumpRow
	if err := sc.Scan(&l.ID, &l.UserID, &l.URL, &l.Domain, &l.Title, &l.FaviconURL,
		&l.ThumbURL, &l.MetaStatus, &l.Note, &l.CreatedAt, &l.UpdatedAt); err != nil {
		return l, fmt.Errorf("store: linkdump scan: %w", err)
	}
	return l, nil
}

// LinkDumpCaptureResult is the capture core's verdict (the wire's own
// {ok, deduped, link} arm; NotFound replaces the web's 404-on-empty-row —
// the localapi layer renders both).
type LinkDumpCaptureResult struct {
	OK      bool
	Deduped bool
	Row     *LinkDumpRow
}

// CaptureLinkDump is the capture core (the web's capture arm): the
// idempotent id replay answers the EXISTING local row (never a second row
// — the offline queue's replay + the Undo re-capture both ride this);
// otherwise the row lands locally + the create op queues. The url/domain/
// note/createdAt arrive VALIDATED (the localapi layer's normalizer + the
// note cleaner — the web's own route walls).
func (s *Store) CaptureLinkDump(ctx context.Context, userID, id, url, domain string, note *string, createdAt, now, payload string) (LinkDumpCaptureResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LinkDumpCaptureResult{}, err
	}
	defer tx.Rollback()

	// The idempotency key: a client-supplied id that already exists
	// (locally — the replay / the Undo re-capture) answers the row itself.
	if id != "" {
		var existing LinkDumpRow
		err := tx.QueryRowContext(ctx,
			`SELECT `+linkDumpCols+` FROM link_dumps WHERE id = ?`, id).
			Scan(&existing.ID, &existing.UserID, &existing.URL, &existing.Domain, &existing.Title,
				&existing.FaviconURL, &existing.ThumbURL, &existing.MetaStatus, &existing.Note,
				&existing.CreatedAt, &existing.UpdatedAt)
		if err == nil {
			if existing.UserID != userID {
				// The id_conflict class's local arm: another account's row
				// (a residue the pull never serves) — never confirm, never
				// ship; the honest local decline.
				return LinkDumpCaptureResult{OK: false}, nil
			}
			return LinkDumpCaptureResult{OK: true, Deduped: true, Row: &existing}, nil
		}
		if err != sql.ErrNoRows {
			return LinkDumpCaptureResult{}, fmt.Errorf("store: linkdump capture read: %w", err)
		}
	}

	if id == "" {
		id = uuidString()
	}
	if createdAt == "" {
		createdAt = now
	}
	row := LinkDumpRow{
		ID: id, UserID: userID, URL: url, Domain: domain,
		Title: nil, FaviconURL: nil, ThumbURL: nil,
		MetaStatus: "pending", Note: note,
		CreatedAt: createdAt, UpdatedAt: now,
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO link_dumps (`+linkDumpCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		row.ID, row.UserID, row.URL, row.Domain, row.Title, row.FaviconURL, row.ThumbURL,
		row.MetaStatus, row.Note, row.CreatedAt, row.UpdatedAt); err != nil {
		return LinkDumpCaptureResult{}, fmt.Errorf("store: linkdump capture insert: %w", err)
	}

	op := OutboxOp{Op: "POST", Entity: "link_dump.create", EntityID: id, ClientID: id, Payload: payload}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return LinkDumpCaptureResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return LinkDumpCaptureResult{}, err
	}
	return LinkDumpCaptureResult{OK: true, Row: &row}, nil
}

// DeleteLinkDump is the DELETE core (the web's /:id arm): the ownership
// WHERE is the guard (a foreign/absent row answers the localapi layer's
// 404), the row drops locally, the delete op queues (the server's own
// tombstone write rides the drain). A create still queued for the row
// cancels out inside coalesceTx's delete verb — the never-synced capture
// ships nothing.
func (s *Store) DeleteLinkDump(ctx context.Context, userID, id, now string) (*LinkDumpRow, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var row LinkDumpRow
	err = tx.QueryRowContext(ctx,
		`SELECT `+linkDumpCols+` FROM link_dumps WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&row.ID, &row.UserID, &row.URL, &row.Domain, &row.Title, &row.FaviconURL,
			&row.ThumbURL, &row.MetaStatus, &row.Note, &row.CreatedAt, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil // the localapi layer's 404
	}
	if err != nil {
		return nil, fmt.Errorf("store: linkdump delete read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM link_dumps WHERE id = ? AND user_id = ?`, id, userID); err != nil {
		return nil, fmt.Errorf("store: linkdump delete: %w", err)
	}

	op := OutboxOp{Op: "DELETE", Entity: "link_dump.delete", EntityID: id}
	canceled, err := coalesceTx(ctx, tx, op, "link_dump", "delete")
	if err != nil {
		return nil, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &row, nil
}

// LinkDumpClearResult is the clear core's verdict (the wire's own arms:
// the clear answers {ok, cleared, links}; the restore answers
// {ok, restored, total}).
type LinkDumpClearResult struct {
	OK       bool
	Cleared  int
	Restored int
	Total    int
	Links    []LinkDumpRow // the cleared arm's answer (the Undo body's source)
}

// ClearLinkDump is the clear core (the web's POST /clear two arms). The
// clear arm (entries nil): the WHOLE visible collection drops locally +
// the clear op queues (payload {} — the web client's own body); the rows
// answer back so the caller's Undo holds the exact collection. The
// restore arm (entries non-nil): every entry re-lands locally
// (INSERT-OR-IGNORE semantics — a row that somehow returned on its own is
// never duplicated) + the clear op queues with the restore payload (the
// web's own one-route transport: the server's restore arm re-lands them
// idempotently when the op drains).
func (s *Store) ClearLinkDump(ctx context.Context, userID string, entries []LinkDumpRestoreEntry, now string) (LinkDumpClearResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LinkDumpClearResult{}, err
	}
	defer tx.Rollback()

	payload := "{}"
	if entries != nil {
		// The restore arm: re-land every entry locally (the normalizer
		// already validated the urls — the caller owns that wall, the
		// web's restore-arm loop shape).
		restored := 0
		body := `{"restore":[`
		for i, e := range entries {
			if i > 0 {
				body += ","
			}
			body += linkDumpRestoreJSON(e)
			ins, ierr := tx.ExecContext(ctx,
				`INSERT OR IGNORE INTO link_dumps (`+linkDumpCols+`) VALUES (?, ?, ?, ?, NULL, NULL, NULL, 'pending', ?, ?, ?)`,
				e.ID, userID, e.URL, e.Domain, e.Note, e.CreatedAt, now)
			if ierr != nil {
				return LinkDumpClearResult{}, fmt.Errorf("store: linkdump restore insert: %w", ierr)
			}
			if n, _ := ins.RowsAffected(); n > 0 {
				restored++
			}
		}
		body += `]}`
		payload = body
		var total int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM link_dumps WHERE user_id = ?`, userID).Scan(&total); err != nil {
			return LinkDumpClearResult{}, fmt.Errorf("store: linkdump restore count: %w", err)
		}
		op := OutboxOp{Op: "POST", Entity: "link_dump.clear", EntityID: "dump", Payload: payload}
		collapsed, cerr := coalesceTx(ctx, tx, op, "link_dump", "clear")
		if cerr != nil {
			return LinkDumpClearResult{}, cerr
		}
		if !collapsed {
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return LinkDumpClearResult{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return LinkDumpClearResult{}, err
		}
		return LinkDumpClearResult{OK: true, Restored: len(entries), Total: total}, nil
	}

	// The clear arm: the WHOLE collection (not just the first page — the
	// web's own every-rows read), each row answered back for the Undo.
	rows, err := tx.QueryContext(ctx,
		`SELECT `+linkDumpCols+` FROM link_dumps WHERE user_id = ? ORDER BY created_at DESC, rowid DESC`, userID)
	if err != nil {
		return LinkDumpClearResult{}, fmt.Errorf("store: linkdump clear read: %w", err)
	}
	var every []LinkDumpRow
	for rows.Next() {
		l, serr := scanLinkDumpRow(rows)
		if serr != nil {
			rows.Close()
			return LinkDumpClearResult{}, serr
		}
		every = append(every, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return LinkDumpClearResult{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM link_dumps WHERE user_id = ?`, userID); err != nil {
		return LinkDumpClearResult{}, fmt.Errorf("store: linkdump clear: %w", err)
	}
	op := OutboxOp{Op: "POST", Entity: "link_dump.clear", EntityID: "dump", Payload: payload}
	collapsed, cerr := coalesceTx(ctx, tx, op, "link_dump", "clear")
	if cerr != nil {
		return LinkDumpClearResult{}, cerr
	}
	if !collapsed {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return LinkDumpClearResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return LinkDumpClearResult{}, err
	}
	return LinkDumpClearResult{OK: true, Cleared: len(every), Links: every}, nil
}

// LinkDumpRestoreEntry is one row of the clear-UNDO body (the web's
// clearSchema restore member — the exact identity + ordering law).
type LinkDumpRestoreEntry struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	Domain    string  `json:"domain"`
	Note      *string `json:"note"`
	CreatedAt string  `json:"created_at"`
}

// linkDumpRestoreJSON renders one restore entry (the undo body's member —
// the web client's own field set: id, url, note, created_at).
func linkDumpRestoreJSON(e LinkDumpRestoreEntry) string {
	note := "null"
	if e.Note != nil {
		note = jsonStr(*e.Note)
	}
	return `{"id":` + jsonStr(e.ID) + `,"url":` + jsonStr(e.URL) + `,"note":` + note +
		`,"created_at":` + jsonStr(e.CreatedAt) + `}`
}
