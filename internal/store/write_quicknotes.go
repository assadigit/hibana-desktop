package store

// write_quicknotes.go — the S22 quick/sticky-notes write cores (spec §15A row
// S22, §8.3, §9.2): ONE SQLite transaction per mutation — guards, mirror
// apply, outbox enqueue — each a port of the server's own core (src/routes/
// quicknotes-cores.ts + the route-local item/move/reorder handlers in
// src/routes/quicknotes.ts at the SYNC_REF pin; the route files map the cores
// onto the errJson shapes, and internal/localapi's quicknotes_write.go does
// the same here):
//
//	CreateQuickNote       POST /api/notes               quicknotes-cores.ts:55
//	PatchQuickNote        PATCH /api/notes/:id          quicknotes-cores.ts:95
//	DeleteQuickNote       DELETE /api/notes/:id         quicknotes-cores.ts:125
//	RestoreQuickNote      POST /api/notes/:id/restore   quicknotes-cores.ts:147
//	ReorderQuickNotes     POST /api/notes/reorder       quicknotes.ts:421
//	MoveQuickNote         POST /api/notes/:id/move      quicknotes.ts:366
//	AddQuickNoteItem      POST /api/notes/list/:id      quicknotes.ts:265
//	ToggleQuickNoteItem   PATCH /api/notes/list/:itemId quicknotes.ts:293
//	RemoveQuickNoteItem   DELETE /api/notes/list/:itemId quicknotes.ts:320
//
// THE S22 OUTBOX VOCABULARY (the sync_tombstones entity names — the
// deltaTableFamily precedent): quick_note.create / .patch / .delete /
// .restore / .reorder / .move. quick_notes is a DELTA family (SYNC.md §2), so
// the whole-set seam never sees it — the §8.4 dirty-row protection + rebase
// own the pull side (family "quick_note", dao_delta.go's map), and the S16
// seam note's "todo/notes whole families" half is MOOT: the notes scope has
// zero whole-table collections.
//
// THE ITEM-CONTENT-PATCH LAW (the S22 design decision): the checklist items
// live INSIDE the note's content JSON, and the server's item routes MINT
// THEIR OWN item uuids server-side (`items.push({ id: uuid(), … })` —
// quicknotes.ts:276; no client-id contract exists on the item field). An
// item-addressed outbox op would 404 at drain against the server-minted ids
// and DROP the user's toggle. The item writes therefore ride the NOTE-level
// content patch — the full items-array restatement (exactly the reorder/
// set/clear class: a later restatement subsumes every earlier one) — which
// replays idempotently (the patch route stores list content VERBATIM,
// cores.ts:105) and converges by the pull serving the same bytes back.
//
// THE MOVE'S ONE-OP SHAPE: the server's move route creates the destination
// row itself (a project INSERT with its own uuid + sort_order = COUNT(*), or
// a sadhana task in quadrant 1) and soft-deletes the note. The local core
// mirrors ONLY the soft-delete + ONE quick_note.move op draining to the SAME
// route — the destination row lands via the pull after the drain (the
// server's own row, its own id, its own position). A local placeholder row
// would go stale the moment the pull serves the real one (the ids can never
// agree: the move route accepts no destination id), so NO local destination
// row exists. Replay safety: a replayed move finds the note already trashed
// → owned() filters deleted_at → the route 404s → the drain DROPS the op —
// both interleavings converge (landed, or landed-then-dropped).
//
// THE ID-WINDOW LAW (decision 84's quick_note twin): while a create op is
// queued (dead-lettered included), a patch — a field patch OR an item
// content restatement — OVERLAYS its resolved create-schema fields onto the
// create's payload; fields createNoteSchema does not carry (done) ride a
// residual patch op (FIFO-safe after the create).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// The body shapes (the zod grammars' validated forms — the handlers parse)
// ---------------------------------------------------------------------------

// QnCreateInput is StickyCreateInput's validated shape (the handler resolved
// the zod defaults; Title "" = absent, ProjectID/Color/NoteDate nil = absent).
type QnCreateInput struct {
	ID        string
	Kind      string // "note" | "list"
	Title     string
	Content   string  // the RAW create body's content (the core splits lists)
	ProjectID *string // absent = NULL
	Color     *string // absent = the core's default (note: 'yellow'; list: the table default)
	NoteDate  *string // the nullable optional — nil pointer = absent
	Sticky    bool
}

// QnPatchInput is StickyPatchInput's validated shape (every field optional;
// OptField carries the nullable grammar — Present+IsNull = the explicit
// clear arm zod's .nullable() accepts).
type QnPatchInput struct {
	Title     OptField
	Content   OptField
	ProjectID OptField // nullable (null = detach)
	Color     OptField
	NoteDate  OptField // nullable
	Sticky    OptBool
	Done      OptBool // only a project-linked note carries it (cores.ts:112)
}

// qnItem is one checklist item — the content JSON's shape [{id, t, d}]
// (t = text, d = done 0|1; the key order is the wire contract).
type qnItem struct {
	ID string `json:"id"`
	T  string `json:"t"`
	D  int    `json:"d"`
}

// qnParseItems is parseItems (quicknotes-helpers.ts:89): JSON array, each
// entry kept only when id is a string, t is a string and d is exactly 0 or 1;
// anything malformed answers the empty list.
func qnParseItems(content string) []qnItem {
	var parsed []any
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil
	}
	var out []qnItem
	for _, x := range parsed {
		m, ok := x.(map[string]any)
		if !ok || m == nil {
			continue
		}
		id, idOK := m["id"].(string)
		t, tOK := m["t"].(string)
		d, dOK := m["d"].(float64)
		if !idOK || !tOK || !dOK || (d != 0 && d != 1) {
			continue
		}
		out = append(out, qnItem{ID: id, T: t, D: int(d)})
	}
	return out
}

// qnMarshalItems is JSON.stringify(items) — the Go struct marshal emits the
// same key order (id, t, d) and the same string escaping.
func qnMarshalItems(items []qnItem) string {
	if items == nil {
		return "[]"
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// qnSplitLines is JS split(/\r?\n+/): CRLF- or LF-separated, blank lines
// swallowed by the \n+ (a run of newlines is ONE separator).
func qnSplitLines(s string) []string {
	var out []string
	start := 0
	i := 0
	for i < len(s) {
		if s[i] == '\n' {
			line := s[start:i]
			line = strings.TrimSuffix(line, "\r")
			out = append(out, line)
			// swallow the run of newlines (+ an optional \r before each)
			i++
			for i < len(s) {
				if s[i] == '\n' {
					i++
				} else if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
					i++
				} else {
					break
				}
			}
			start = i
		} else {
			i++
		}
	}
	out = append(out, s[start:])
	return out
}

// qnRunesCap is JS slice(0, n) on a UTF-16 string: BMP characters count one
// per rune (astral pairs would count two — the app's text is Persian + Latin,
// all BMP); byte-slicing could split a Persian rune mid-sequence.
func qnRunesCap(s string, n int) string {
	if n < 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// nullStrPtrToAny lifts a *string to an any for the NULL-able INSERT params.
func nullStrPtrToAny(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

// qnNote is the owned-note read (owned()'s SELECT * — the columns the cores
// consult).
type qnNote struct {
	ID        string
	Kind      string
	Title     string
	Content   string
	ProjectID sql.NullString
	DeletedAt sql.NullString
}

// qnOwnedNoteTx is owned() inside a transaction: the user's LIVE note or nil.
func qnOwnedNoteTx(ctx context.Context, tx *sql.Tx, userID, noteID string) (*qnNote, error) {
	var n qnNote
	err := tx.QueryRowContext(ctx,
		`SELECT id, kind, title, content, project_id, deleted_at FROM quick_notes
		 WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, noteID, userID).
		Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.ProjectID, &n.DeletedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// qnOwnProjectTx is ownProject (quicknotes-cores.ts:48): an attach target
// must be the user's own live project; a NULL target is trivially owned.
func qnOwnProjectTx(ctx context.Context, tx *sql.Tx, userID, projectID string) (bool, error) {
	if projectID == "" {
		return true, nil
	}
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// qnReplayTx is the idempotency verdict's quick_notes arm (S05 §8.2.2): the
// same user + same id → 'mine' (the 200 replay); another user's id →
// 'foreign' (the 409); absent → the create proceeds.
func qnReplayTx(ctx context.Context, tx *sql.Tx, userID, id string) (mine bool, exists bool, err error) {
	var owner string
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM quick_notes WHERE id = ?`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return owner == userID, true, nil
}

// ---------------------------------------------------------------------------
// The cores
// ---------------------------------------------------------------------------

// CreateQuickNote is the POST /api/notes core (createStickyCore,
// quicknotes-cores.ts:55): the empty guard, the attach-ownership guard, the
// idempotent-replay verdict, the kind-split INSERT (lists store the split
// items JSON; notes store the trimmed body; the color column rides ONLY the
// note arm — the list INSERT predates the palette and lets the table default
// answer), and the quick_note.create op.
func (s *Store) CreateQuickNote(ctx context.Context, userID string, in QnCreateInput, mintID func() string, now string) (SdWriteResult, error) {
	if strings.TrimSpace(in.Content) == "" {
		return SdWriteResult{OK: false, Code: WriteInvalidInput}, nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	if in.ProjectID != nil {
		ok, err := qnOwnProjectTx(ctx, tx, userID, *in.ProjectID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if !ok {
			return SdWriteResult{OK: false, Code: WriteProjectNotFound}, nil
		}
	}
	if in.ID != "" {
		mine, exists, err := qnReplayTx(ctx, tx, userID, in.ID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if exists {
			if mine {
				return SdWriteResult{OK: true, ID: in.ID, Duplicate: true}, nil // the 200 replay arm
			}
			return SdWriteResult{OK: false, Code: WriteIDConflict}, nil
		}
	}
	id := in.ID
	if id == "" {
		id = mintID()
	}

	// sort_order = the current highest (COUNT of live notes — cores.ts:72).
	var pos int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL`,
		userID).Scan(&pos); err != nil {
		return SdWriteResult{}, err
	}

	var content string
	if in.Kind == "list" {
		// Every Enter adds one task; lines split server-side (cores.ts:76-80 —
		// /\r?\n+/, so blank lines vanish; each line trims, empties drop, the
		// text caps at 300 UTF-16 units = 300 runes on the BMP).
		var items []qnItem
		for _, line := range qnSplitLines(in.Content) {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			items = append(items, qnItem{ID: mintID(), T: qnRunesCap(t, 300), D: 0})
		}
		content = qnMarshalItems(items)
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO quick_notes (id, user_id, kind, title, content, project_id, sort_order, note_date, sticky, created_at, updated_at)
			 VALUES (?, ?, 'list', ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, userID, in.Title, content, nullStrPtrToAny(in.ProjectID), pos, nullStrPtrToAny(in.NoteDate), boolInt(in.Sticky), now, now); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quick note create (list): %w", err)
		}
	} else {
		// The note arm (cores.ts:86-89): trim FIRST, then the 20k cap.
		content = qnRunesCap(strings.TrimSpace(in.Content), 20000)
		color := "yellow"
		if in.Color != nil {
			color = *in.Color
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO quick_notes (id, user_id, kind, title, content, project_id, sort_order, color, note_date, sticky, created_at, updated_at)
			 VALUES (?, ?, 'note', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, userID, in.Title, content, nullStrPtrToAny(in.ProjectID), pos, color, nullStrPtrToAny(in.NoteDate), boolInt(in.Sticky), now, now); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quick note create (note): %w", err)
		}
	}

	op := OutboxOp{Op: "POST", Entity: "quick_note.create", EntityID: id, ClientID: id, Payload: qnCreatePayload(in, id, content)}
	if err := validateEnqueue(op, "quick_note", "create"); err != nil {
		return SdWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: id}, nil
}

// qnCreatePayload is the drained create body (createNoteSchema's accepted
// set): the id (the replay belt), the kind, the title when set, the content
// as the user sent it (the server re-splits lists itself), and the optional
// attach/palette/date/sticky fields when present.
func qnCreatePayload(in QnCreateInput, id, storedContent string) string {
	m := map[string]any{"id": id, "kind": in.Kind}
	if in.Title != "" {
		m["title"] = in.Title
	}
	m["content"] = in.Content
	if in.ProjectID != nil {
		m["project_id"] = *in.ProjectID
	}
	if in.Color != nil {
		m["color"] = *in.Color
	}
	if in.NoteDate != nil {
		m["note_date"] = *in.NoteDate
	}
	if in.Sticky {
		m["sticky"] = true
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// PatchQuickNote is the PATCH /api/notes/:id core (patchStickyCore,
// quicknotes-cores.ts:95): the owned-live read, the attach-ownership guard
// (a NULL target passes — it is the detach), the dynamic SET build in the
// server's own field order, the done flag only on a project-linked note, and
// the id-window overlay (a queued create absorbs the create-schema fields;
// the rest rides a residual patch op).
func (s *Store) PatchQuickNote(ctx context.Context, userID, noteID string, in QnPatchInput, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	n, err := qnOwnedNoteTx(ctx, tx, userID, noteID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if n == nil {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if in.ProjectID.Present && !in.ProjectID.IsNull {
		ok, err := qnOwnProjectTx(ctx, tx, userID, in.ProjectID.Value)
		if err != nil {
			return SdWriteResult{}, err
		}
		if !ok {
			return SdWriteResult{OK: false, Code: WriteProjectNotFound}, nil
		}
	}

	// The SET build (cores.ts:100-115) — the server's own field order.
	var sets []string
	var params []any
	addSet := func(col string, v any) {
		sets = append(sets, col+" = ?")
		params = append(params, v)
	}
	if in.Title.Present && !in.Title.IsNull {
		addSet("title", qnRunesCap(in.Title.Value, 120))
	}
	if in.Content.Present && !in.Content.IsNull {
		if n.Kind == "list" {
			addSet("content", in.Content.Value) // lists ride VERBATIM (cores.ts:105)
		} else {
			addSet("content", qnRunesCap(strings.TrimSpace(in.Content.Value), 20000))
		}
	}
	if in.ProjectID.Present {
		if in.ProjectID.IsNull {
			addSet("project_id", nil)
		} else {
			addSet("project_id", in.ProjectID.Value)
		}
	}
	if in.Color.Present && !in.Color.IsNull {
		addSet("color", in.Color.Value)
	}
	if in.NoteDate.Present {
		if in.NoteDate.IsNull {
			addSet("note_date", nil)
		} else {
			addSet("note_date", in.NoteDate.Value)
		}
	}
	if in.Sticky.Present {
		addSet("sticky", boolInt(in.Sticky.Value))
	}
	if in.Done.Present && n.ProjectID.Valid && n.ProjectID.String != "" {
		addSet("done", boolInt(in.Done.Value))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		params = append(params, now)
		params = append(params, n.ID, userID)
		if _, err := tx.ExecContext(ctx,
			`UPDATE quick_notes SET `+strings.Join(sets, ", ")+` WHERE id = ? AND user_id = ?`, params...); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quick note patch: %w", err)
		}
	}

	overlaid, err := qnEnqueuePatchTx(ctx, tx, noteID, in)
	if err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, Overlaid: overlaid}, nil
}

// qnEnqueuePatchTx enqueues one patch op through the id-window law: a queued
// create absorbs the patch's resolved create-schema fields (the create ships
// the user's final intent — the dead-create corner closes); anything the
// create schema does not carry rides a residual patch op. Runs INSIDE the
// caller's transaction; reports whether the overlay absorbed the whole op.
func qnEnqueuePatchTx(ctx context.Context, tx *sql.Tx, noteID string, in QnPatchInput) (bool, error) {
	createPayload, queued, err := queuedQuickNoteCreateTx(ctx, tx, noteID)
	if err != nil {
		return false, err
	}
	if queued {
		merged, residual := overlayQuickNoteCreate(createPayload, in)
		if err := updateQueuedPayloadTx(ctx, tx, "quick_note.create", "quick_note.create", noteID, merged); err != nil {
			return false, err
		}
		if len(residual) == 0 {
			return true, nil // the whole patch rode the create
		}
		payload, err := json.Marshal(residual)
		if err != nil {
			return false, err
		}
		op := OutboxOp{Op: "PATCH", Entity: "quick_note.patch", EntityID: noteID, Payload: string(payload)}
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return false, err
		}
		return true, nil
	}
	// No create in the window: the plain patch op (the coalescing merge
	// folds consecutive patches — a later full-content restatement subsumes
	// an earlier one, exactly the reorder/set/clear argument).
	payload, err := json.Marshal(qnPatchPayload(in))
	if err != nil {
		return false, err
	}
	op := OutboxOp{Op: "PATCH", Entity: "quick_note.patch", EntityID: noteID, Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "quick_note", "patch")
	if err != nil {
		return false, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return false, err
		}
	}
	return false, nil
}

// queuedQuickNoteCreateTx finds the note's still-queued create payload (dead
// rows included — an un-landed create is an un-landed create; decision 84).
func queuedQuickNoteCreateTx(ctx context.Context, tx *sql.Tx, noteID string) (string, bool, error) {
	var payload sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT payload FROM outbox WHERE entity = 'quick_note.create' AND entity_id = ? LIMIT 1`,
		noteID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return payload.String, true, nil
}

// qnPatchPayload is the drained patch body (patchNoteSchema's accepted set —
// only the PRESENT fields ride; explicit nulls ride as nulls: the clear arms
// zod's .nullable() accepts).
func qnPatchPayload(in QnPatchInput) map[string]any {
	m := map[string]any{}
	putOptNullish(m, "title", in.Title)
	putOptNullish(m, "content", in.Content)
	putOptNullish(m, "project_id", in.ProjectID)
	putOptNullish(m, "color", in.Color)
	putOptNullish(m, "note_date", in.NoteDate)
	if in.Sticky.Present {
		m["sticky"] = in.Sticky.Value
	}
	if in.Done.Present {
		m["done"] = in.Done.Value
	}
	return m
}

// overlayQuickNoteCreate merges a patch onto a queued create's payload: the
// create-schema fields the patch resolves overlay the create's (later wins);
// the fields createNoteSchema does not carry (done) ride the residual map.
// The grammar mirrors overlaySadhanaCreate (decision 84) — including the
// kind-scoped content rule: a NOTE's content is trimmed server-side, so the
// overlaid value stays the raw body; a LIST's content is split server-side,
// so the overlaid value stays the raw multi-line text (the server re-splits
// and re-mints its own item ids — the item-content-patch law's drain twin).
func overlayQuickNoteCreate(createPayload string, in QnPatchInput) (merged string, residual map[string]any) {
	var m map[string]any
	if err := json.Unmarshal([]byte(createPayload), &m); err != nil || m == nil {
		m = map[string]any{}
	}
	residual = map[string]any{}
	if in.Title.Present && !in.Title.IsNull {
		m["title"] = qnRunesCap(in.Title.Value, 120)
	}
	if in.Content.Present && !in.Content.IsNull {
		m["content"] = in.Content.Value
	}
	if in.ProjectID.Present {
		if in.ProjectID.IsNull {
			// M35 (the probe's catch, the 400-wedge class): a detach folded onto a
			// still-queued create must REMOVE the key — createNoteSchema's
			// project_id is uuid-optional (NOT nullable), so a null would 400 the
			// create at drain and wedge the whole queue (the S16 law: a 400 holds +
			// stops every round). The attach never shipped server-side; the create
			// ships WITHOUT it.
			delete(m, "project_id")
		} else {
			m["project_id"] = in.ProjectID.Value
		}
	}
	if in.Color.Present && !in.Color.IsNull {
		m["color"] = in.Color.Value
	}
	if in.NoteDate.Present {
		if in.NoteDate.IsNull {
			m["note_date"] = nil
		} else {
			m["note_date"] = in.NoteDate.Value
		}
	}
	if in.Sticky.Present {
		m["sticky"] = in.Sticky.Value
	}
	if in.Done.Present {
		residual["done"] = in.Done.Value // not a create-schema field
	}
	b, err := json.Marshal(m)
	if err != nil {
		return createPayload, residual
	}
	return string(b), residual
}

// DeleteQuickNote is the DELETE /api/notes/:id core (deleteStickyCore,
// quicknotes-cores.ts:125): the pre-read gate (an absent or already-trashed
// note answers not_found WITHOUT a phantom tombstone — the S04 label-unlink
// pattern), then the soft delete + updated_at stamp. The outbox op IS the
// delete — the SERVER writes its own sync tombstone in the same transaction
// when the op drains (the single mechanism, server-side).
func (s *Store) DeleteQuickNote(ctx context.Context, userID, noteID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	var deletedAt sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT deleted_at FROM quick_notes WHERE id = ? AND user_id = ?`, noteID, userID).Scan(&deletedAt)
	if err == sql.ErrNoRows || (err == nil && deletedAt.Valid) {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return SdWriteResult{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET deleted_at = ?, updated_at = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		now, now, noteID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note delete: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "quick_note.delete", EntityID: noteID}
	canceled, err := coalesceTx(ctx, tx, op, "quick_note", "delete")
	if err != nil {
		return SdWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return SdWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID}, nil
}

// RestoreQuickNote is the POST /api/notes/:id/restore core
// (restoreStickyCore, cores.ts:147): the changes-count verdict — only a
// trashed row restores; anything else is not_found.
//
// THE BOTH-OPS RESTORE (the S22 probe's find — the moot-family corner): a
// create → delete → restore ALL before any drain leaves the delete's
// cancel-out having mooted the family (the create never reached the
// server), so a bare restore op would drain to a 404 and the note would
// ghost locally forever. The restore therefore ALSO re-enqueues a CREATE
// (rebuilt from the mirror row, carrying the note's own id — the S05
// idempotent-replay belt) whenever no quick_note.create is still queued for
// the id. Every interleaving converges:
//
//	family moot (the cancel fired): the rebuilt create LANDS (the note is
//	  reborn server-side, the item texts survive; a list's done flags reset
//	  — the raw draft is not recoverable, recorded) and the restore op
//	  404-drops (the note is live — the drop is the honest surfacing);
//	server-known + trashed (the delete drained): the create REPLAYS
//	  duplicate (the trashed row still exists — 200, stays trashed) and the
//	  restore op UN-TRASHES it;
//	create still queued: the queued create ships the note, the restore op
//	  follows in FIFO and un-trashes nothing (404-drop) — or un-trashes
//	  when a delete op sits between them.
func (s *Store) RestoreQuickNote(ctx context.Context, userID, noteID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET deleted_at = NULL, updated_at = ? WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		now, noteID, userID)
	if err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note restore: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	// The both-ops belt: re-enqueue the create when none is queued.
	if _, queued, qerr := queuedQuickNoteCreateTx(ctx, tx, noteID); qerr != nil {
		return SdWriteResult{}, qerr
	} else if !queued {
		var row struct {
			Kind      string
			Title     string
			Content   string
			ProjectID sql.NullString
			Color     string
			NoteDate  sql.NullString
			Sticky    int64
		}
		if serr := tx.QueryRowContext(ctx,
			`SELECT kind, title, content, project_id, color, note_date, sticky FROM quick_notes WHERE id = ? AND user_id = ?`,
			noteID, userID).Scan(&row.Kind, &row.Title, &row.Content, &row.ProjectID, &row.Color, &row.NoteDate, &row.Sticky); serr != nil {
			return SdWriteResult{}, serr
		}
		in := QnCreateInput{ID: noteID, Kind: row.Kind, Title: row.Title, Content: row.Content, Sticky: row.Sticky == 1}
		if row.ProjectID.Valid {
			v := row.ProjectID.String
			in.ProjectID = &v
		}
		if row.Color != "" {
			v := row.Color
			in.Color = &v
		}
		if row.NoteDate.Valid {
			v := row.NoteDate.String
			in.NoteDate = &v
		}
		if row.Kind == "list" {
			// The create route splits content by lines and mints its own
			// item ids — the stored items JSON must ride as the re-joined
			// TEXTS (the done flags reset; the raw draft is not recoverable
			// — the recorded corner's cost).
			var lines []string
			for _, it := range qnParseItems(row.Content) {
				lines = append(lines, it.T)
			}
			in.Content = strings.Join(lines, "\n")
		}
		cop := OutboxOp{Op: "POST", Entity: "quick_note.create", EntityID: noteID, ClientID: noteID, Payload: qnCreatePayload(in, noteID, row.Content)}
		if verr := validateEnqueue(cop, "quick_note", "create"); verr != nil {
			return SdWriteResult{}, verr
		}
		if ierr := insertOutboxTx(ctx, tx, cop); ierr != nil {
			return SdWriteResult{}, ierr
		}
	}
	op := OutboxOp{Op: "POST", Entity: "quick_note.restore", EntityID: noteID}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID}, nil
}

// ReorderQuickNotes is the POST /api/notes/reorder core (quicknotes.ts:421):
// the client ships the full visual order (top → bottom); under the DESC
// render the visual TOP gets the HIGHEST sort_order, so the ids are walked
// REVERSED with i++ (the bottom gets 0, the top gets N-1); stray ids (not
// the user's, not live) are silently ignored — rule 1 + ownership. Every
// OWNED id restamps updated_at (the server's own UPDATE carries it).
func (s *Store) ReorderQuickNotes(ctx context.Context, userID string, ids []string, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL`, userID)
	if err != nil {
		return SdWriteResult{}, err
	}
	owned := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return SdWriteResult{}, err
		}
		owned[id] = true
	}
	rows.Close()

	for i := len(ids) - 1; i >= 0; i-- {
		id := ids[i]
		if !owned[id] {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE quick_notes SET sort_order = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			int64(len(ids)-1-i), now, id, userID); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quick note reorder: %w", err)
		}
	}
	// The whole-set restatement: entity_id names the list ("notebook" — the
	// user's whole quick-notebook order); an earlier queued reorder collapses
	// (the coalesceTx reorder arm).
	op := OutboxOp{Op: "POST", Entity: "quick_note.reorder", EntityID: "notebook"}
	payload, err := json.Marshal(map[string]any{"ids": ids})
	if err != nil {
		return SdWriteResult{}, err
	}
	op.Payload = string(payload)
	canceled, err := coalesceTx(ctx, tx, op, "quick_note", "reorder")
	if err != nil {
		return SdWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return SdWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true}, nil
}

// MoveQuickNote is the POST /api/notes/:id/move core (quicknotes.ts:366):
// the capture finds its home — an Idea becomes a new spark project, a To-do
// becomes a quadrant-1 task — and the note SOFT-DELETES (it leaves the
// notebook). The local core mirrors ONLY the soft-delete + ONE
// quick_note.move op draining to the SAME route: the server creates the
// destination row itself (its own uuid + position — the route accepts no
// destination id, so a local placeholder could never converge), and the pull
// lands the real row after the drain (see the file header's move note).
func (s *Store) MoveQuickNote(ctx context.Context, userID, noteID, target, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	n, err := qnOwnedNoteTx(ctx, tx, userID, noteID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if n == nil {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET deleted_at = ?, updated_at = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		now, now, noteID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note move delete: %w", err)
	}
	payload, err := json.Marshal(map[string]any{"target": target})
	if err != nil {
		return SdWriteResult{}, err
	}
	op := OutboxOp{Op: "POST", Entity: "quick_note.move", EntityID: noteID, Payload: string(payload)}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID}, nil
}

// AddQuickNoteItem is the POST /api/notes/list/:id core (quicknotes.ts:265):
// the client drafts several lines and commits them at once — the append
// splits the newline-joined text just like the create path, one item per
// line, each capped at 300 chars. The outbox rides the item-content-patch
// law: the full items restatement as a note-level content patch.
func (s *Store) AddQuickNoteItem(ctx context.Context, userID, noteID, text string, mintID func() string, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	n, err := qnOwnedNoteTx(ctx, tx, userID, noteID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if n == nil || n.Kind != "list" {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	items := qnParseItems(n.Content)
	for _, line := range qnSplitLines(text) {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		items = append(items, qnItem{ID: mintID(), T: qnRunesCap(t, 300), D: 0})
	}
	content := qnMarshalItems(items)
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET content = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		content, now, noteID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note item add: %w", err)
	}
	overlaid, err := qnEnqueueContentPatchTx(ctx, tx, noteID, content)
	if err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID, Overlaid: overlaid}, nil
}

// qnEnqueueContentPatchTx is the item writes' enqueue half: the full content
// restatement rides a quick_note.patch op (or overlays a queued create).
func qnEnqueueContentPatchTx(ctx context.Context, tx *sql.Tx, noteID, content string) (bool, error) {
	in := QnPatchInput{Content: OptField{Present: true, Value: content}}
	return qnEnqueuePatchTx(ctx, tx, noteID, in)
}

// ToggleQuickNoteItem is the PATCH /api/notes/list/:itemId core
// (quicknotes.ts:293): the item id lives in SOME list's content JSON — the
// scan walks the user's live lists exactly like the server (rows.find over
// parseItems) — and the toggle flips the one item's d.
func (s *Store) ToggleQuickNoteItem(ctx context.Context, userID, itemID string, done bool, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	noteID, content, found, err := qnFindItemNoteTx(ctx, tx, userID, itemID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !found {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	items := qnParseItems(content)
	d := 0
	if done {
		d = 1
	}
	for i := range items {
		if items[i].ID == itemID {
			items[i].D = d
		}
	}
	newContent := qnMarshalItems(items)
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET content = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		newContent, now, noteID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note item toggle: %w", err)
	}
	overlaid, err := qnEnqueueContentPatchTx(ctx, tx, noteID, newContent)
	if err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID, Overlaid: overlaid}, nil
}

// RemoveQuickNoteItem is the DELETE /api/notes/list/:itemId core
// (quicknotes.ts:320): the same scan, then the filter.
func (s *Store) RemoveQuickNoteItem(ctx context.Context, userID, itemID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	noteID, content, found, err := qnFindItemNoteTx(ctx, tx, userID, itemID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !found {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	items := qnParseItems(content)
	var kept []qnItem
	for _, it := range items {
		if it.ID != itemID {
			kept = append(kept, it)
		}
	}
	newContent := qnMarshalItems(kept)
	if _, err := tx.ExecContext(ctx,
		`UPDATE quick_notes SET content = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		newContent, now, noteID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quick note item remove: %w", err)
	}
	overlaid, err := qnEnqueueContentPatchTx(ctx, tx, noteID, newContent)
	if err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: noteID, Overlaid: overlaid}, nil
}

// qnFindItemNoteTx is the item scan (quicknotes.ts:298-301): every live list
// of the user, the first whose parsed items contain the id.
func qnFindItemNoteTx(ctx context.Context, tx *sql.Tx, userID, itemID string) (noteID, content string, found bool, err error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, content FROM quick_notes WHERE user_id = ? AND kind = 'list' AND deleted_at IS NULL`, userID)
	if err != nil {
		return "", "", false, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, c string
		if err := rows.Scan(&id, &c); err != nil {
			return "", "", false, err
		}
		for _, it := range qnParseItems(c) {
			if it.ID == itemID {
				return id, c, true, nil
			}
		}
	}
	return "", "", false, rows.Err()
}
