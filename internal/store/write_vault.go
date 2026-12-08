package store

// write_vault.go — the S23 vault write cores (spec §15A row S23, §8.3,
// §9.2): ONE SQLite transaction per mutation — guards, mirror apply, outbox
// enqueue — each a port of the server's own route core (src/routes/vault/
// {notes,folders,imports}.ts at the SYNC_REF pin; the route files map the
// cores onto the errJson shapes, and internal/localapi's vault_write.go does
// the same here):
//
//      CreateVaultNote        POST   /api/vault/notes            notes.ts:84
//      PatchVaultNote         PATCH  /api/vault/notes/:id        notes.ts:112
//      DuplicateVaultNote     POST   /api/vault/notes/:id/duplicate  notes.ts:147
//      ReorderVaultNotes      POST   /api/vault/notes/reorder    notes.ts:172
//      DeleteVaultNote        DELETE /api/vault/notes/:id        notes.ts:216
//      RestoreVaultNote       POST   /api/vault/notes/:id/restore    notes.ts:237
//      PurgeVaultNote         POST   /api/vault/notes/:id/purge      notes.ts:253
//      CreateVaultFolder      POST   /api/vault/folders          folders.ts:105
//      PatchVaultFolder       PATCH  /api/vault/folders/:id      folders.ts:135
//      DeleteVaultFolder      DELETE /api/vault/folders/:id      folders.ts:173
//      ImportVaultFromSparks  POST   /api/vault/import/sparks    imports.ts:26
//      ImportVaultFromQuickNotes  POST /api/vault/import/quicknotes  imports.ts:88
//
// THE S23 OUTBOX VOCABULARY (decision 54's family names, the
// sync_tombstones/deltaTableFamily precedent — "note_folder"/"vault_note"):
// note_folder.create/.patch/.delete + vault_note.create/.patch/.delete/
// .restore/.purge/.reorder. Both tables are DELTA families (SYNC.md §2) —
// the whole-set seam never sees them; the §8.4 dirty protection + rebase own
// the pull side (RECON §25.4's mootness carried to the vault lane).
//
// THE ID-WINDOW LAW (decision 84's vault twins): while a create op is queued
// (dead-lettered included), a patch OVERLAYS its resolved create-schema
// fields onto the create's payload — for notes: title/content/folderId/tags
// (starred/icon are not create-schema fields and ride a residual patch op);
// for folders: name/parentId (icon rides the residual).
//
// THE BOTH-OPS RESTORE (decision 93's vault twin): the moot-family corner
// (create → delete → restore all before any drain) exists identically here —
// the restore re-enqueues a CREATE rebuilt from the mirror row (the note's
// own id, the S05 replay belt) whenever no vault_note.create is queued.
//
// THE PURGE'S COALESCE CLASS: "purge" joins the delete-class cancel-out (a
// never-synced note's purge cancels its whole family — the server never saw
// it; the purge op itself is not enqueued), exactly like a delete.
//
// THE FOLDER DELETE'S QUEUED-OP SWEEP: the local subtree delete must keep the
// outbox convergent — every queued note_folder op for a subtree id dies (the
// rows are gone locally; the server re-runs the whole subtree delete through
// the ROOT op, and a never-synced root implies a never-synced subtree: the
// wire guards forbid a server-known child under a never-synced parent), and
// every queued vault_note create/patch payload whose folderId points into
// the subtree is rewritten to null (the unfile — the server's own sweep
// semantics), so no op can 404-drop on the vanished folder.
//
// THE IMPORTS' DECOMPOSITION: both imports are copy-never-move (the source
// rows — projects sparks / quick_notes — are only READ); the local core
// mirrors the import's INSERTs with CLIENT-minted ids and enqueues ONE
// vault_note.create per imported note (each replays idempotently by its own
// id) + the find-or-create folder's own note_folder.create when the folder
// is new (the mirror is the find-or-create's truth: a server-known 'Ideas'/
// 'Notebook' folder is in the mirror post-pull, so a fresh create op can
// only ever be the first one).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------------
// The body shapes (the zod grammars' validated forms — the handlers parse)
// ---------------------------------------------------------------------------

// VnCreateInput is createNoteSchema's validated shape (+ the optional client
// id — the S05 replay belt).
type VnCreateInput struct {
	ID       string
	Title    *string  // absent = nil — the core stores (title ?? "").trim()
	Content  *string  // absent = nil — the core stores content ?? ""
	FolderID OptField // the nullable optional (null = unfiled)
	Tags     *string  // absent = nil — the core stores normalizeTags(tags)
}

// VnPatchInput is patchNoteSchema's validated shape: every field optional;
// folderId + icon are the nullable arms (null = unfile / clear).
type VnPatchInput struct {
	Title    OptField // ≤300, never null (a JSON null FAILS the parse)
	Content  OptField // ≤200000, never null
	FolderID OptField // nullable uuid (null = unfile)
	Tags     OptField // ≤500, never null
	Starred  OptBool
	Icon     OptField // nullable ≤32 (null/'' clears — sanitizeIcon stores NULL)
}

// VfCreateInput is createFolderSchema's validated shape (+ the client id).
type VfCreateInput struct {
	ID       string
	Name     string   // 1..80 at parse
	ParentID OptField // the nullable optional
}

// VfPatchInput is patchFolderSchema's validated shape.
type VfPatchInput struct {
	Name     OptField // 1..80 when present, never null
	ParentID OptField // nullable (null = move to root)
	Icon     OptField // nullable ≤32
}

// VnWriteResult is the vault cores' shared outcome (SdWriteResult's vault
// twin — the arms' payloads ride the fields the handlers shape).
type VnWriteResult struct {
	OK       bool
	Code     WriteCode
	ID       string // the created/restored/purged/duplicated id
	Dup      bool   // the idempotent-replay arm (200, not 201)
	Moved    int    // the reorder's moved count
	Unfiled  int    // the folder delete's unfiled count
	Created  int    // the imports' created count
	Skipped  int    // the imports' skipped count
	FolderID string // the imports' destination folder
}

// ---------------------------------------------------------------------------
// The tx-scoped reads (ownership.ts's ports)
// ---------------------------------------------------------------------------

// vnTxNote is the tx-scoped vault_notes row (the columns the cores consult).
type vnTxNote struct {
	ID        string
	FolderID  sql.NullString
	Title     string
	Content   string
	Tags      string
	Starred   int64
	DeletedAt sql.NullString
	CreatedAt string
	UpdatedAt string
}

// vnOwnedNoteTx is ownedNote (ownership.ts:40) inside a transaction.
func vnOwnedNoteTx(ctx context.Context, tx *sql.Tx, userID, noteID string, includeDeleted bool) (*vnTxNote, error) {
	q := `SELECT id, folder_id, title, content, tags, starred, deleted_at, created_at, updated_at
              FROM vault_notes WHERE id = ? AND user_id = ?`
	if !includeDeleted {
		q += ` AND deleted_at IS NULL`
	}
	var n vnTxNote
	err := tx.QueryRowContext(ctx, q, noteID, userID).
		Scan(&n.ID, &n.FolderID, &n.Title, &n.Content, &n.Tags, &n.Starred, &n.DeletedAt, &n.CreatedAt, &n.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// vfOwnedFolderTx is ownedFolder (ownership.ts:14) inside a transaction.
func vfOwnedFolderTx(ctx context.Context, tx *sql.Tx, userID, folderID string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM note_folders WHERE id = ? AND user_id = ?`, folderID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// vfSubtreeIdsTx is subtreeIds (ownership.ts:24) inside a transaction: the
// folder itself + every descendant, BFS with the cycle guard.
func vfSubtreeIdsTx(ctx context.Context, tx *sql.Tx, userID, rootID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, parent_id FROM note_folders WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	type edge struct {
		id       string
		parentID sql.NullString
	}
	var all []edge
	for rows.Next() {
		var e edge
		if err := rows.Scan(&e.id, &e.parentID); err != nil {
			rows.Close()
			return nil, err
		}
		all = append(all, e)
	}
	rows.Close()
	var out []string
	queue := []string{rootID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		dup := false
		for _, id := range out {
			if id == cur {
				dup = true
				break
			}
		}
		if dup {
			continue // cycle guard (shouldn't happen — moves check cycles)
		}
		out = append(out, cur)
		for _, e := range all {
			if e.parentID.Valid && e.parentID.String == cur {
				queue = append(queue, e.id)
			}
		}
	}
	return out, nil
}

// vnReplayTx is the idempotency verdict's vault_notes arm (S05 §8.2.2).
func vnReplayTx(ctx context.Context, tx *sql.Tx, userID, id string) (mine bool, exists bool, err error) {
	var owner string
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM vault_notes WHERE id = ?`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return owner == userID, true, nil
}

// vfReplayTx is the idempotency verdict's note_folders arm.
func vfReplayTx(ctx context.Context, tx *sql.Tx, userID, id string) (mine bool, exists bool, err error) {
	var owner string
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM note_folders WHERE id = ?`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return owner == userID, true, nil
}

// ---------------------------------------------------------------------------
// The payload builders + the id-window overlays
// ---------------------------------------------------------------------------

// vnCreatePayloadMap is the drained create body (createNoteSchema's accepted
// set): the id (the replay belt), the stored title/content/tags (the server
// re-trims/re-normalizes them to themselves), the resolved folderId.
func vnCreatePayloadMap(id string, title, content, tags string, folderID OptField) map[string]any {
	m := map[string]any{"id": id, "title": title, "content": content, "tags": tags}
	if folderID.Present {
		if folderID.IsNull {
			m["folderId"] = nil
		} else {
			m["folderId"] = folderID.Value
		}
	}
	return m
}

// vnPatchPayloadMap is the drained patch body (patchNoteSchema's accepted
// set — only the PRESENT fields; explicit nulls ride as nulls: the clear
// arms zod's .nullable() accepts).
func vnPatchPayloadMap(in VnPatchInput) map[string]any {
	m := map[string]any{}
	if in.Title.Present && !in.Title.IsNull {
		m["title"] = in.Title.Value
	}
	if in.Content.Present && !in.Content.IsNull {
		m["content"] = in.Content.Value
	}
	if in.FolderID.Present {
		if in.FolderID.IsNull {
			m["folderId"] = nil
		} else {
			m["folderId"] = in.FolderID.Value
		}
	}
	if in.Tags.Present && !in.Tags.IsNull {
		m["tags"] = in.Tags.Value
	}
	if in.Starred.Present {
		m["starred"] = in.Starred.Value
	}
	if in.Icon.Present {
		if in.Icon.IsNull {
			m["icon"] = nil
		} else {
			m["icon"] = in.Icon.Value
		}
	}
	return m
}

// queuedVnCreateTx finds the note's still-queued create payload (dead rows
// included — an un-landed create is an un-landed create; decision 84).
func queuedVnCreateTx(ctx context.Context, tx *sql.Tx, noteID string) (string, bool, error) {
	var payload sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT payload FROM outbox WHERE entity = 'vault_note.create' AND entity_id = ? LIMIT 1`,
		noteID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return payload.String, true, nil
}

// overlayVnCreate merges a patch onto a queued note create's payload: the
// create-schema fields the patch resolves (title/content/folderId/tags, in
// their STORED forms — the server re-derives the same values) overlay the
// create's; starred + icon (not create-schema fields) ride the residual.
func overlayVnCreate(createPayload string, in VnPatchInput, storedTitle, storedTags string) (merged string, residual map[string]any) {
	var m map[string]any
	if err := json.Unmarshal([]byte(createPayload), &m); err != nil || m == nil {
		m = map[string]any{}
	}
	residual = map[string]any{}
	if in.Title.Present && !in.Title.IsNull {
		m["title"] = storedTitle
	}
	if in.Content.Present && !in.Content.IsNull {
		m["content"] = in.Content.Value
	}
	if in.FolderID.Present {
		if in.FolderID.IsNull {
			m["folderId"] = nil
		} else {
			m["folderId"] = in.FolderID.Value
		}
	}
	if in.Tags.Present && !in.Tags.IsNull {
		m["tags"] = storedTags
	}
	if in.Starred.Present {
		residual["starred"] = in.Starred.Value
	}
	if in.Icon.Present {
		if in.Icon.IsNull {
			residual["icon"] = nil
		} else {
			residual["icon"] = in.Icon.Value
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return createPayload, residual
	}
	return string(b), residual
}

// queuedVfCreateTx finds the folder's still-queued create payload.
func queuedVfCreateTx(ctx context.Context, tx *sql.Tx, folderID string) (string, bool, error) {
	var payload sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT payload FROM outbox WHERE entity = 'note_folder.create' AND entity_id = ? LIMIT 1`,
		folderID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return payload.String, true, nil
}

// overlayVfCreate merges a patch onto a queued folder create's payload:
// name/parentId overlay; icon rides the residual (createFolderSchema carries
// no icon).
func overlayVfCreate(createPayload string, in VfPatchInput, storedName string) (merged string, residual map[string]any) {
	var m map[string]any
	if err := json.Unmarshal([]byte(createPayload), &m); err != nil || m == nil {
		m = map[string]any{}
	}
	residual = map[string]any{}
	if in.Name.Present && !in.Name.IsNull {
		m["name"] = storedName
	}
	if in.ParentID.Present {
		if in.ParentID.IsNull {
			m["parentId"] = nil
		} else {
			m["parentId"] = in.ParentID.Value
		}
	}
	if in.Icon.Present {
		if in.Icon.IsNull {
			residual["icon"] = nil
		} else {
			residual["icon"] = in.Icon.Value
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return createPayload, residual
	}
	return string(b), residual
}

// ---------------------------------------------------------------------------
// The note cores
// ---------------------------------------------------------------------------

// CreateVaultNote is the POST /api/vault/notes core (notes.ts:84): the
// folder-ownership guard, the idempotent-replay verdict, the INSERT (title
// trimmed, content verbatim, tags normalized, starred 0), the create op.
func (s *Store) CreateVaultNote(ctx context.Context, userID string, in VnCreateInput, mintID func() string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	if in.FolderID.Present && !in.FolderID.IsNull {
		ok, err := vfOwnedFolderTx(ctx, tx, userID, in.FolderID.Value)
		if err != nil {
			return VnWriteResult{}, err
		}
		if !ok {
			return VnWriteResult{OK: false, Code: WriteFolderNotFound}, nil
		}
	}
	if in.ID != "" {
		mine, exists, err := vnReplayTx(ctx, tx, userID, in.ID)
		if err != nil {
			return VnWriteResult{}, err
		}
		if exists {
			if mine {
				return VnWriteResult{OK: true, ID: in.ID, Dup: true}, nil // the 200 replay arm
			}
			return VnWriteResult{OK: false, Code: WriteIDConflict}, nil
		}
	}
	id := in.ID
	if id == "" {
		id = mintID()
	}

	title := ""
	if in.Title != nil {
		title = JSTrimSpace(*in.Title)
	}
	content := ""
	if in.Content != nil {
		content = *in.Content
	}
	tags := ""
	if in.Tags != nil {
		tags = VaultNormalizeTags(*in.Tags)
	}
	var folderArg any
	if in.FolderID.Present && !in.FolderID.IsNull {
		folderArg = in.FolderID.Value
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO vault_notes (id, user_id, folder_id, title, content, tags, starred, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		id, userID, folderArg, title, content, tags, now, now); err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault note create: %w", err)
	}
	payload, err := json.Marshal(vnCreatePayloadMap(id, title, content, tags, in.FolderID))
	if err != nil {
		return VnWriteResult{}, err
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "vault_note", "create"); err != nil {
		return VnWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return VnWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: id}, nil
}

// PatchVaultNote is the PATCH /api/vault/notes/:id core (notes.ts:112): the
// LIVE-note read (a trashed note is frozen until restored), the folder guard,
// the dynamic SET build in the server's field order, the id-window overlay.
func (s *Store) PatchVaultNote(ctx context.Context, userID, noteID string, in VnPatchInput, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	n, err := vnOwnedNoteTx(ctx, tx, userID, noteID, false)
	if err != nil {
		return VnWriteResult{}, err
	}
	if n == nil {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if in.FolderID.Present && !in.FolderID.IsNull {
		ok, err := vfOwnedFolderTx(ctx, tx, userID, in.FolderID.Value)
		if err != nil {
			return VnWriteResult{}, err
		}
		if !ok {
			return VnWriteResult{OK: false, Code: WriteFolderNotFound}, nil
		}
	}

	// The SET build (notes.ts:120-127) — the server's own field order.
	var sets []string
	var params []any
	addSet := func(col string, v any) {
		sets = append(sets, col+" = ?")
		params = append(params, v)
	}
	storedTitle, storedTags := n.Title, n.Tags
	if in.Title.Present && !in.Title.IsNull {
		storedTitle = JSTrimSpace(in.Title.Value)
		addSet("title", storedTitle)
	}
	if in.Content.Present && !in.Content.IsNull {
		addSet("content", in.Content.Value)
	}
	if in.Tags.Present && !in.Tags.IsNull {
		storedTags = VaultNormalizeTags(in.Tags.Value)
		addSet("tags", storedTags)
	}
	if in.FolderID.Present {
		if in.FolderID.IsNull {
			addSet("folder_id", nil)
		} else {
			addSet("folder_id", in.FolderID.Value)
		}
	}
	if in.Starred.Present {
		addSet("starred", boolInt(in.Starred.Value))
	}
	var storedIcon any
	if in.Icon.Present {
		raw := in.Icon.Value
		if in.Icon.IsNull {
			raw = ""
		}
		ic := VaultSanitizeIcon(&raw)
		storedIcon = iconArg(ic)
		addSet("icon", storedIcon)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		params = append(params, now)
		params = append(params, n.ID, userID)
		if _, err := tx.ExecContext(ctx,
			`UPDATE vault_notes SET `+strings.Join(sets, ", ")+` WHERE id = ? AND user_id = ?`, params...); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault note patch: %w", err)
		}
	}

	// The id-window law: a queued create absorbs the create-schema fields;
	// starred/icon ride the residual patch op.
	createPayload, queued, err := queuedVnCreateTx(ctx, tx, noteID)
	if err != nil {
		return VnWriteResult{}, err
	}
	if queued {
		merged, residual := overlayVnCreate(createPayload, in, storedTitle, storedTags)
		if err := updateQueuedPayloadTx(ctx, tx, "vault_note.create", "vault_note.create", noteID, merged); err != nil {
			return VnWriteResult{}, err
		}
		if len(residual) > 0 {
			payload, err := json.Marshal(residual)
			if err != nil {
				return VnWriteResult{}, err
			}
			// The residual rides the row's own base (the LWW contract — the
			// rebase compares the served updated_at against it).
			op := OutboxOp{Op: "PATCH", Entity: "vault_note.patch", EntityID: noteID, Payload: string(payload), BaseUpdatedAt: n.UpdatedAt}
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return VnWriteResult{}, err
			}
		}
	} else {
		payload, err := json.Marshal(vnPatchPayloadMap(in))
		if err != nil {
			return VnWriteResult{}, err
		}
		op := OutboxOp{Op: "PATCH", Entity: "vault_note.patch", EntityID: noteID, Payload: string(payload), BaseUpdatedAt: n.UpdatedAt}
		canceled, err := coalesceTx(ctx, tx, op, "vault_note", "patch")
		if err != nil {
			return VnWriteResult{}, err
		}
		if !canceled {
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return VnWriteResult{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: noteID}, nil
}

// DuplicateVaultNote is the POST /api/vault/notes/:id/duplicate core
// (notes.ts:147): a verbatim copy — same folder, "(copy)"-suffixed title
// (the 300-cap minus the suffix), content/tags/starred copied (the server's
// INSERT copies no icon, no sort_order — ported exactly).
//
// THE STARRED RESIDUAL: the duplicate's row copies starred, but
// createNoteSchema carries no starred — the create op alone would land the
// server's copy with starred=0 and the pull would flip the local twin. A
// residual vault_note.patch {starred:true} rides FIFO behind the create so
// both rows agree before the pull ever compares them.
func (s *Store) DuplicateVaultNote(ctx context.Context, userID, noteID string, mintID func() string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	n, err := vnOwnedNoteTx(ctx, tx, userID, noteID, false)
	if err != nil {
		return VnWriteResult{}, err
	}
	if n == nil {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	id := mintID()
	base := n.Title
	if base == "" {
		base = "Untitled"
	}
	title := JSRunesCap(base, 293) + " (copy)"
	var folderArg any
	if n.FolderID.Valid {
		folderArg = n.FolderID.String
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO vault_notes (id, user_id, folder_id, title, content, tags, starred, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, folderArg, title, n.Content, n.Tags, n.Starred, now, now); err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault note duplicate: %w", err)
	}
	var folder OptField
	if n.FolderID.Valid {
		folder = OptField{Present: true, Value: n.FolderID.String}
	}
	payload, err := json.Marshal(vnCreatePayloadMap(id, title, n.Content, n.Tags, folder))
	if err != nil {
		return VnWriteResult{}, err
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "vault_note", "create"); err != nil {
		return VnWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return VnWriteResult{}, err
	}
	if n.Starred == 1 {
		residual, err := json.Marshal(map[string]any{"starred": true})
		if err != nil {
			return VnWriteResult{}, err
		}
		rop := OutboxOp{Op: "PATCH", Entity: "vault_note.patch", EntityID: id, Payload: string(residual)}
		if err := insertOutboxTx(ctx, tx, rop); err != nil {
			return VnWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: id}, nil
}

// ReorderVaultNotes is the POST /api/vault/notes/reorder core (notes.ts:172,
// the S86 manual rank): the client's view ids renumbered 0..n-1, every other
// live note pushed after them (existing relative order kept), ONLY the rows
// whose sort_order actually moves get stamped (S05 §8.2.3 — the delta must
// see a reorder; untouched rows stay honest for 'Recently edited').
func (s *Store) ReorderVaultNotes(ctx context.Context, userID string, ids []string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, sort_order, updated_at FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL`, userID)
	if err != nil {
		return VnWriteResult{}, err
	}
	type liveRow struct {
		id        string
		sortOrder int64
		updatedAt string
	}
	var live []liveRow
	byID := map[string]*liveRow{}
	for rows.Next() {
		var r liveRow
		if err := rows.Scan(&r.id, &r.sortOrder, &r.updatedAt); err != nil {
			rows.Close()
			return VnWriteResult{}, err
		}
		live = append(live, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return VnWriteResult{}, err
	}
	if len(live) == 0 {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	for i := range live {
		byID[live[i].id] = &live[i]
	}
	// Unknown/foreign ids drop silently; duplicates collapse to their first
	// position (a stale tab can't reorder what it can't see).
	var ordered []string
	seenOrder := map[string]bool{}
	for _, id := range ids {
		if _, ok := byID[id]; ok && !seenOrder[id] {
			seenOrder[id] = true
			ordered = append(ordered, id)
		}
	}
	if len(ordered) == 0 {
		return VnWriteResult{OK: false, Code: WriteInvalidInput}, nil
	}
	// The rest keep their current relative order, after the renumbered block
	// (sort_order ASC, updated_at DESC tiebreak — the JS comparator's
	// insertion-order stability for exact ties, via SliceStable).
	rest := make([]liveRow, 0, len(live))
	for i := range live {
		if !seenOrder[live[i].id] {
			rest = append(rest, live[i])
		}
	}
	sort.SliceStable(rest, func(i, j int) bool {
		if rest[i].sortOrder != rest[j].sortOrder {
			return rest[i].sortOrder < rest[j].sortOrder
		}
		return rest[i].updatedAt > rest[j].updatedAt
	})
	finalOrder := append([]string{}, ordered...)
	for i := range rest {
		finalOrder = append(finalOrder, rest[i].id)
	}
	for i, nid := range finalOrder {
		prev := byID[nid]
		if prev == nil || prev.sortOrder == int64(i) {
			continue // order didn't move — nothing to write
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE vault_notes SET sort_order = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			int64(i), now, nid, userID); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault note reorder: %w", err)
		}
	}
	// The whole-set restatement: entity_id names the list ("notes"); an
	// earlier queued reorder collapses (the coalesceTx reorder arm). The
	// payload carries the client's own view ids — the server drops the
	// unknowns itself, exactly like the live route.
	payload, err := json.Marshal(map[string]any{"ids": ids})
	if err != nil {
		return VnWriteResult{}, err
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.reorder", EntityID: "notes", Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "vault_note", "reorder")
	if err != nil {
		return VnWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return VnWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, Moved: len(ordered)}, nil
}

// DeleteVaultNote is the DELETE /api/vault/notes/:id core (notes.ts:216):
// the pre-read gate (an absent or already-trashed note answers not_found
// WITHOUT a phantom op), then the soft delete + the updated_at stamp. The
// SERVER writes its own sync tombstone when the op drains (the single
// mechanism, server-side).
func (s *Store) DeleteVaultNote(ctx context.Context, userID, noteID, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	var deletedAt, baseAt sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT deleted_at, updated_at FROM vault_notes WHERE id = ? AND user_id = ?`, noteID, userID).Scan(&deletedAt, &baseAt)
	if err == sql.ErrNoRows || (err == nil && deletedAt.Valid) {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return VnWriteResult{}, err
	}
	base := ""
	if baseAt.Valid {
		base = baseAt.String
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE vault_notes SET deleted_at = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, now, noteID, userID); err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault note delete: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "vault_note.delete", EntityID: noteID, BaseUpdatedAt: base}
	canceled, err := coalesceTx(ctx, tx, op, "vault_note", "delete")
	if err != nil {
		return VnWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return VnWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: noteID}, nil
}

// RestoreVaultNote is the POST /api/vault/notes/:id/restore core
// (notes.ts:237): only a trashed row restores; anything else is not_found.
//
// THE BOTH-OPS RESTORE (decision 93's vault twin): a create → delete →
// restore all before any drain leaves the delete's cancel-out having mooted
// the family, so a bare restore op would drain to a 404 and the note would
// ghost locally forever. The restore therefore ALSO re-enqueues a CREATE
// (rebuilt from the mirror row, carrying the note's own id — the S05 replay
// belt) whenever no vault_note.create is still queued for the id. Every
// interleaving converges: the moot family rebirths (the create lands, the
// restore 404-drops honestly); the server-known trashed row un-trashes (the
// create replays duplicate, the restore lands); the queued create ships FIFO
// and the restore follows.
func (s *Store) RestoreVaultNote(ctx context.Context, userID, noteID, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE vault_notes SET deleted_at = NULL, updated_at = ? WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		now, noteID, userID)
	if err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault note restore: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	// The both-ops belt: re-enqueue the create when none is queued (the
	// starred residual rides behind it — the duplicate's symmetric twin: the
	// create schema carries no starred, and the pull would otherwise flip the
	// local star off after the rebirth).
	if _, queued, qerr := queuedVnCreateTx(ctx, tx, noteID); qerr != nil {
		return VnWriteResult{}, qerr
	} else if !queued {
		row, rerr := vnOwnedNoteTx(ctx, tx, userID, noteID, true)
		if rerr != nil {
			return VnWriteResult{}, rerr
		}
		if row != nil {
			var folder OptField
			if row.FolderID.Valid {
				folder = OptField{Present: true, Value: row.FolderID.String}
			}
			payload, merr := json.Marshal(vnCreatePayloadMap(noteID, row.Title, row.Content, row.Tags, folder))
			if merr != nil {
				return VnWriteResult{}, merr
			}
			cop := OutboxOp{Op: "POST", Entity: "vault_note.create", EntityID: noteID, ClientID: noteID, Payload: string(payload)}
			if verr := validateEnqueue(cop, "vault_note", "create"); verr != nil {
				return VnWriteResult{}, verr
			}
			if ierr := insertOutboxTx(ctx, tx, cop); ierr != nil {
				return VnWriteResult{}, ierr
			}
			if row.Starred == 1 {
				residual, rerr2 := json.Marshal(map[string]any{"starred": true})
				if rerr2 != nil {
					return VnWriteResult{}, rerr2
				}
				rop := OutboxOp{Op: "PATCH", Entity: "vault_note.patch", EntityID: noteID, Payload: string(residual), BaseUpdatedAt: row.UpdatedAt}
				if ierr := insertOutboxTx(ctx, tx, rop); ierr != nil {
					return VnWriteResult{}, ierr
				}
			}
		}
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.restore", EntityID: noteID}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return VnWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: noteID}, nil
}

// PurgeVaultNote is the POST /api/vault/notes/:id/purge core (notes.ts:253):
// the ONLY information-destroying endpoint, reachable only from the Trash
// view — the hard delete. The op joins the delete-class cancel-out (a
// never-synced note's purge cancels its whole family and ships nothing).
func (s *Store) PurgeVaultNote(ctx context.Context, userID, noteID string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	var deletedAt sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT deleted_at FROM vault_notes WHERE id = ? AND user_id = ?`, noteID, userID).Scan(&deletedAt)
	if err == sql.ErrNoRows || (err == nil && !deletedAt.Valid) {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return VnWriteResult{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM vault_notes WHERE id = ? AND user_id = ?`, noteID, userID); err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault note purge: %w", err)
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.purge", EntityID: noteID}
	canceled, err := coalesceTx(ctx, tx, op, "vault_note", "purge")
	if err != nil {
		return VnWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, op); err != nil {
			return VnWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: noteID}, nil
}

// ---------------------------------------------------------------------------
// The folder cores
// ---------------------------------------------------------------------------

// CreateVaultFolder is the POST /api/vault/folders core (folders.ts:105):
// the parent-ownership guard, the replay verdict, the INSERT (sort_order 0).
func (s *Store) CreateVaultFolder(ctx context.Context, userID string, in VfCreateInput, mintID func() string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	if in.ParentID.Present && !in.ParentID.IsNull {
		ok, err := vfOwnedFolderTx(ctx, tx, userID, in.ParentID.Value)
		if err != nil {
			return VnWriteResult{}, err
		}
		if !ok {
			return VnWriteResult{OK: false, Code: WriteParentNotFound}, nil
		}
	}
	if in.ID != "" {
		mine, exists, err := vfReplayTx(ctx, tx, userID, in.ID)
		if err != nil {
			return VnWriteResult{}, err
		}
		if exists {
			if mine {
				return VnWriteResult{OK: true, ID: in.ID, Dup: true}, nil
			}
			return VnWriteResult{OK: false, Code: WriteIDConflict}, nil
		}
	}
	id := in.ID
	if id == "" {
		id = mintID()
	}
	name := JSTrimSpace(in.Name)
	var parentArg any
	if in.ParentID.Present && !in.ParentID.IsNull {
		parentArg = in.ParentID.Value
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO note_folders (id, user_id, parent_id, name, sort_order, created_at, updated_at)
                 VALUES (?, ?, ?, ?, 0, ?, ?)`,
		id, userID, parentArg, name, now, now); err != nil {
		return VnWriteResult{}, fmt.Errorf("store: vault folder create: %w", err)
	}
	m := map[string]any{"id": id, "name": name}
	if in.ParentID.Present {
		if in.ParentID.IsNull {
			m["parentId"] = nil
		} else {
			m["parentId"] = in.ParentID.Value
		}
	}
	payload, err := json.Marshal(m)
	if err != nil {
		return VnWriteResult{}, err
	}
	op := OutboxOp{Op: "POST", Entity: "note_folder.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "note_folder", "create"); err != nil {
		return VnWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return VnWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: id}, nil
}

// PatchVaultFolder is the PATCH /api/vault/folders/:id core (folders.ts:135):
// rename / move with the cycle rejections (a folder cannot become its own
// descendant — the tree must stay a tree), the icon sanitizer, the overlay.
func (s *Store) PatchVaultFolder(ctx context.Context, userID, folderID string, in VfPatchInput, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	ok, err := vfOwnedFolderTx(ctx, tx, userID, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	if !ok {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	var folderBase string
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(updated_at,'') FROM note_folders WHERE id = ? AND user_id = ?`, folderID, userID).Scan(&folderBase); err != nil {
		return VnWriteResult{}, err
	}
	if in.ParentID.Present && !in.ParentID.IsNull {
		if in.ParentID.Value == folderID {
			return VnWriteResult{OK: false, Code: WriteCycle}, nil
		}
		pok, err := vfOwnedFolderTx(ctx, tx, userID, in.ParentID.Value)
		if err != nil {
			return VnWriteResult{}, err
		}
		if !pok {
			return VnWriteResult{OK: false, Code: WriteParentNotFound}, nil
		}
		subtree, err := vfSubtreeIdsTx(ctx, tx, userID, folderID)
		if err != nil {
			return VnWriteResult{}, err
		}
		for _, id := range subtree {
			if id == in.ParentID.Value {
				return VnWriteResult{OK: false, Code: WriteCycle}, nil
			}
		}
	}

	var sets []string
	var params []any
	addSet := func(col string, v any) {
		sets = append(sets, col+" = ?")
		params = append(params, v)
	}
	storedName := ""
	if in.Name.Present && !in.Name.IsNull {
		storedName = JSTrimSpace(in.Name.Value)
		addSet("name", storedName)
	}
	if in.ParentID.Present {
		if in.ParentID.IsNull {
			addSet("parent_id", nil)
		} else {
			addSet("parent_id", in.ParentID.Value)
		}
	}
	if in.Icon.Present {
		raw := in.Icon.Value
		if in.Icon.IsNull {
			raw = ""
		}
		ic := VaultSanitizeIcon(&raw)
		addSet("icon", iconArg(ic))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		params = append(params, now)
		params = append(params, folderID, userID)
		if _, err := tx.ExecContext(ctx,
			`UPDATE note_folders SET `+strings.Join(sets, ", ")+` WHERE id = ? AND user_id = ?`, params...); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault folder patch: %w", err)
		}
	}

	// The id-window law (the folder twin): name/parentId overlay a queued
	// create; icon rides the residual.
	createPayload, queued, err := queuedVfCreateTx(ctx, tx, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	if queued {
		merged, residual := overlayVfCreate(createPayload, in, storedName)
		if err := updateQueuedPayloadTx(ctx, tx, "note_folder.create", "note_folder.create", folderID, merged); err != nil {
			return VnWriteResult{}, err
		}
		if len(residual) > 0 {
			payload, err := json.Marshal(residual)
			if err != nil {
				return VnWriteResult{}, err
			}
			op := OutboxOp{Op: "PATCH", Entity: "note_folder.patch", EntityID: folderID, Payload: string(payload), BaseUpdatedAt: folderBase}
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return VnWriteResult{}, err
			}
		}
	} else {
		m := map[string]any{}
		if in.Name.Present && !in.Name.IsNull {
			m["name"] = in.Name.Value
		}
		if in.ParentID.Present {
			if in.ParentID.IsNull {
				m["parentId"] = nil
			} else {
				m["parentId"] = in.ParentID.Value
			}
		}
		if in.Icon.Present {
			if in.Icon.IsNull {
				m["icon"] = nil
			} else {
				m["icon"] = in.Icon.Value
			}
		}
		payload, err := json.Marshal(m)
		if err != nil {
			return VnWriteResult{}, err
		}
		op := OutboxOp{Op: "PATCH", Entity: "note_folder.patch", EntityID: folderID, Payload: string(payload), BaseUpdatedAt: folderBase}
		canceled, err := coalesceTx(ctx, tx, op, "note_folder", "patch")
		if err != nil {
			return VnWriteResult{}, err
		}
		if !canceled {
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return VnWriteResult{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, ID: folderID}, nil
}

// iconArg lifts the sanitized icon (nil = NULL) to an INSERT/SET argument.
func iconArg(ic *string) any {
	if ic == nil {
		return nil
	}
	return *ic
}

// DeleteVaultFolder is the DELETE /api/vault/folders/:id core
// (folders.ts:173): notes in the subtree are UNFILED (never deleted — the
// owner rule), then the folders go — chunked IN lists (the D1 param cap).
// The queued-op sweep keeps the outbox convergent (the file header's law).
func (s *Store) DeleteVaultFolder(ctx context.Context, userID, folderID, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	ok, err := vfOwnedFolderTx(ctx, tx, userID, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	if !ok {
		return VnWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	ids, err := vfSubtreeIdsTx(ctx, tx, userID, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	for i := 0; i < len(ids); i += 98 {
		end := i + 98
		if end > len(ids) {
			end = len(ids) // JS slice(i, i+98) clamps; a Go slice expression panics
		}
		part := ids[i:end]
		marks := strings.TrimSuffix(strings.Repeat("?,", len(part)), ",")
		args := make([]any, 0, len(part)+2)
		args = append(args, now, userID)
		for _, id := range part {
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE vault_notes SET folder_id = NULL, updated_at = ? WHERE user_id = ? AND folder_id IN (`+marks+`)`, args...); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault folder unfile: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM note_folders WHERE user_id = ? AND id IN (`+marks+`)`, args[1:]...); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault folder delete: %w", err)
		}
	}

	// THE QUEUED-OP SWEEP: every note_folder op for a subtree id dies (the
	// rows are gone locally; the server re-runs the subtree delete through
	// the ROOT op); the root's own create, if queued, makes the whole family
	// moot (the delete op itself does not ship).
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM outbox WHERE entity LIKE 'note_folder.%' AND entity_id = ?`, id); err != nil {
			return VnWriteResult{}, fmt.Errorf("store: vault folder op sweep: %w", err)
		}
	}
	_, rootCreateQueued, err := queuedVfCreateTx(ctx, tx, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	if !rootCreateQueued {
		op := OutboxOp{Op: "DELETE", Entity: "note_folder.delete", EntityID: folderID}
		canceled, err := coalesceTx(ctx, tx, op, "note_folder", "delete")
		if err != nil {
			return VnWriteResult{}, err
		}
		if !canceled {
			if err := insertOutboxTx(ctx, tx, op); err != nil {
				return VnWriteResult{}, err
			}
		}
	}

	// The queued vault_note create/patch payloads whose folderId points into
	// the subtree are rewritten to null (the unfile) — a stale folderId would
	// 404-drop the whole create/patch at drain and lose the user's note.
	if err := vnRewriteQueuedFolderRefs(ctx, tx, ids); err != nil {
		return VnWriteResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, Unfiled: len(ids)}, nil
}

// vnRewriteQueuedFolderRefs rewrites the queued vault_note create/patch
// payloads' folderId to null when it points at a deleted folder (the local
// unfile's outbox twin — runs INSIDE the caller's transaction).
func vnRewriteQueuedFolderRefs(ctx context.Context, tx *sql.Tx, deletedIDs []string) error {
	if len(deletedIDs) == 0 {
		return nil
	}
	gone := map[string]bool{}
	for _, id := range deletedIDs {
		gone[id] = true
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT seq, payload FROM outbox WHERE entity IN ('vault_note.create', 'vault_note.patch')`)
	if err != nil {
		return err
	}
	type rewrite struct {
		seq     int64
		payload string
	}
	var rewrites []rewrite
	for rows.Next() {
		var seq int64
		var payload sql.NullString
		if err := rows.Scan(&seq, &payload); err != nil {
			rows.Close()
			return err
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(payload.String), &m); err != nil || m == nil {
			continue
		}
		v, has := m["folderId"]
		if !has {
			continue
		}
		fid, isStr := v.(string)
		if !isStr || !gone[fid] {
			continue
		}
		m["folderId"] = nil
		b, err := json.Marshal(m)
		if err != nil {
			continue
		}
		rewrites = append(rewrites, rewrite{seq: seq, payload: string(b)})
	}
	rows.Close()
	for _, rw := range rewrites {
		if _, err := tx.ExecContext(ctx, `UPDATE outbox SET payload = ? WHERE seq = ?`, rw.payload, rw.seq); err != nil {
			return fmt.Errorf("store: vault folder ref rewrite: %w", err)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// The imports (copy-never-move: the source rows are only ever READ)
// ---------------------------------------------------------------------------

// vnFindOrCreateImportFolder is the imports' find-or-create (imports.ts:34 /
// :96): a folder named exactly (COLLATE NOCASE) 'Ideas'/'Notebook', reused
// when one exists; created with a CLIENT id (its own note_folder.create op)
// when none does — the mirror is the truth (a server-known folder is in the
// mirror post-pull, so a fresh create op can only be the first).
func vnFindOrCreateImportFolder(ctx context.Context, tx *sql.Tx, userID, name string, mintID func() string, now string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM note_folders WHERE user_id = ? AND name COLLATE NOCASE = ?`, userID, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	id = mintID()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO note_folders (id, user_id, parent_id, name, sort_order, created_at, updated_at)
                 VALUES (?, ?, NULL, ?, 0, ?, ?)`, id, userID, name, now, now); err != nil {
		return "", err
	}
	payload, err := json.Marshal(map[string]any{"id": id, "name": name})
	if err != nil {
		return "", err
	}
	op := OutboxOp{Op: "POST", Entity: "note_folder.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "note_folder", "create"); err != nil {
		return "", err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return "", err
	}
	return id, nil
}

// vnImportInsertOne is the imports' shared INSERT + create op (one imported
// note: a client id, the destination folder, the capped title/body, the
// riding tag).
func vnImportInsertOne(ctx context.Context, tx *sql.Tx, userID, folderID, title, body, tag string, mintID func() string, now string) error {
	id := mintID()
	title = JSRunesCap(title, 300)
	body = JSRunesCap(body, 200000)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO vault_notes (id, user_id, folder_id, title, content, tags, starred, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		id, userID, folderID, title, body, tag, now, now); err != nil {
		return err
	}
	payload, err := json.Marshal(vnCreatePayloadMap(id, title, body, tag, OptField{Present: true, Value: folderID}))
	if err != nil {
		return err
	}
	op := OutboxOp{Op: "POST", Entity: "vault_note.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "vault_note", "create"); err != nil {
		return err
	}
	return insertOutboxTx(ctx, tx, op)
}

// vnPresentTitles is the imports' dedupe set: the LIVE notes' titles in the
// destination folder, trimmed + lowercased.
func vnPresentTitles(ctx context.Context, tx *sql.Tx, userID, folderID string) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT title FROM vault_notes WHERE user_id = ? AND folder_id = ? AND deleted_at IS NULL`, userID, folderID)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			rows.Close()
			return nil, err
		}
		out[strings.ToLower(JSTrimSpace(title))] = true
	}
	rows.Close()
	return out, nil
}

// ImportVaultFromSparks is the POST /api/vault/import/sparks core
// (imports.ts:26): every live spark materialized as a vault note in the
// find-or-create 'Ideas' folder, deduped by title (case-insensitive) —
// body = description + the spark's where-I-left-off note as a markdown
// quote; the 'idea' tag rides every imported note. COPY, never move.
func (s *Store) ImportVaultFromSparks(ctx context.Context, userID string, mintID func() string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, title, description, latest_note FROM projects
                 WHERE user_id = ? AND status = 'spark' AND deleted_at IS NULL ORDER BY updated_at DESC`, userID)
	if err != nil {
		return VnWriteResult{}, err
	}
	type sparkRow struct {
		id, title, description, latestNote string
	}
	var sparks []sparkRow
	for rows.Next() {
		var r sparkRow
		var description, latestNote sql.NullString
		if err := rows.Scan(&r.id, &r.title, &description, &latestNote); err != nil {
			rows.Close()
			return VnWriteResult{}, err
		}
		if description.Valid {
			r.description = description.String
		}
		if latestNote.Valid {
			r.latestNote = latestNote.String
		}
		sparks = append(sparks, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return VnWriteResult{}, err
	}
	if len(sparks) == 0 {
		if err := tx.Commit(); err != nil {
			return VnWriteResult{}, err
		}
		return VnWriteResult{OK: true}, nil // {ok, created: 0, skipped: 0} — no folder
	}

	folderID, err := vnFindOrCreateImportFolder(ctx, tx, userID, "Ideas", mintID, now)
	if err != nil {
		return VnWriteResult{}, err
	}
	present, err := vnPresentTitles(ctx, tx, userID, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	created, skipped := 0, 0
	for _, sp := range sparks {
		title := JSTrimSpace(sp.title)
		if title == "" {
			title = "Untitled idea"
		}
		if present[strings.ToLower(title)] {
			skipped++
			continue
		}
		var sections []string
		if d := JSTrimSpace(sp.description); d != "" {
			sections = append(sections, d)
		}
		if ln := JSTrimSpace(sp.latestNote); ln != "" {
			sections = append(sections, "> "+strings.ReplaceAll(ln, "\n", "\n> "))
		}
		body := strings.Join(sections, "\n\n")
		if err := vnImportInsertOne(ctx, tx, userID, folderID, title, body, "idea", mintID, now); err != nil {
			return VnWriteResult{}, err
		}
		created++
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, Created: created, Skipped: skipped, FolderID: folderID}, nil
}

// ImportVaultFromQuickNotes is the POST /api/vault/import/quicknotes core
// (imports.ts:88): every live quick note materialized as a vault note in the
// find-or-create 'Notebook' folder — kind 'note' takes the first line as the
// title (heading markers stripped); kind 'list' renders the items as plain
// markdown bullets with the done ones struck through (NO task-list syntax,
// the S53 owner rule). Dedupe by derived title; the 'quicknote' tag rides
// every imported note. COPY, never move — quick_notes rows are never touched
// (the S22 lane's own table, read-only here).
func (s *Store) ImportVaultFromQuickNotes(ctx context.Context, userID string, mintID func() string, now string) (VnWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VnWriteResult{}, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, kind, title, content FROM quick_notes
                 WHERE user_id = ? AND deleted_at IS NULL ORDER BY updated_at DESC`, userID)
	if err != nil {
		return VnWriteResult{}, err
	}
	type qnRow struct {
		id, kind, title, content string
	}
	var qns []qnRow
	for rows.Next() {
		var r qnRow
		var title sql.NullString
		if err := rows.Scan(&r.id, &r.kind, &title, &r.content); err != nil {
			rows.Close()
			return VnWriteResult{}, err
		}
		if title.Valid {
			r.title = title.String
		}
		qns = append(qns, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return VnWriteResult{}, err
	}
	if len(qns) == 0 {
		if err := tx.Commit(); err != nil {
			return VnWriteResult{}, err
		}
		return VnWriteResult{OK: true}, nil
	}

	folderID, err := vnFindOrCreateImportFolder(ctx, tx, userID, "Notebook", mintID, now)
	if err != nil {
		return VnWriteResult{}, err
	}
	present, err := vnPresentTitles(ctx, tx, userID, folderID)
	if err != nil {
		return VnWriteResult{}, err
	}
	created, skipped := 0, 0
	for _, q := range qns {
		var title, body string
		if q.kind == "list" {
			var items []map[string]any
			_ = json.Unmarshal([]byte(q.content), &items)
			firstItemT := ""
			var lines []string
			for _, it := range items {
				if it == nil {
					continue
				}
				t, ok := it["t"].(string)
				if !ok {
					continue
				}
				if firstItemT == "" {
					firstItemT = t
				}
				ts := JSTrimSpace(t)
				if jsTruthy(it["d"]) {
					lines = append(lines, "- ~~"+ts+"~~")
				} else {
					lines = append(lines, "- "+ts)
				}
			}
			qTitle := JSTrimSpace(q.title)
			first := JSTrimSpace(firstItemT)
			title = qTitle
			if title == "" {
				title = first
			}
			if title == "" {
				title = "List"
			}
			body = strings.Join(lines, "\n")
		} else {
			text := strings.ReplaceAll(q.content, "\r\n", "\n")
			firstLine := ""
			for _, line := range strings.Split(text, "\n") {
				if tl := JSTrimSpace(line); tl != "" {
					firstLine = tl
					break
				}
			}
			title = JSRunesCap(JSHeadingStrip(firstLine), 80)
			body = text
		}
		title = JSTrimSpace(title)
		if title == "" {
			title = "Untitled note"
		}
		if JSTrimSpace(body) == "" || present[strings.ToLower(title)] {
			skipped++
			continue
		}
		if err := vnImportInsertOne(ctx, tx, userID, folderID, title, body, "quicknote", mintID, now); err != nil {
			return VnWriteResult{}, err
		}
		created++
	}
	if err := tx.Commit(); err != nil {
		return VnWriteResult{}, err
	}
	return VnWriteResult{OK: true, Created: created, Skipped: skipped, FolderID: folderID}, nil
}

// jsTruthy is JS truthiness over the JSON-decoded value (the list import's
// `it.d ?` arm — d rides as 0/1 in practice, but the parser accepts
// anything).
func jsTruthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t != ""
	}
	return true
}
