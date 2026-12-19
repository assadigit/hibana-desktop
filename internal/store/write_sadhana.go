package store

// write_sadhana.go — the S20 To-do write cores (spec §15A row S20, §8.3, §6.2
// lane 3): ONE SQLite transaction per mutation — guards, mirror apply, outbox
// enqueue — each a port of the server's own core (src/routes/sadhana/tasks.ts
// + notes.ts + quadrants.ts + archive.ts at the SYNC_REF pin; the route files
// map the cores onto the errJson shapes, and internal/localapi's
// sadhana_write.go does the same here):
//
//	CreateSadhanaTask        POST /tasks (JSON arm)      tasks.ts:25
//	QuickAddSadhanaTask      POST /quadrants/:q          quadrants.ts:136
//	PatchSadhanaTask         PATCH /tasks/:id            tasks.ts:76
//	CompleteSadhanaTask      complete/uncomplete         tasks.ts:128-164
//	MoveSadhanaTask          POST /tasks/:id/move        tasks.ts:166
//	ReorderSadhanaTasks      POST /tasks/reorder         tasks.ts:185
//	SoftDeleteSadhanaTask    DELETE /tasks/:id           tasks.ts:213
//	HardDeleteSadhanaTask    DELETE /tasks/:id/hard      tasks.ts:239
//	RestoreSadhanaTask       POST /tasks/:id/restore     tasks.ts:263
//	ClearSadhanaRecurHistory DELETE /recur-history/:t    tasks.ts:286
//	CreateSadhanaNote        POST /tasks/:id/notes       notes.ts:41
//	CreateSadhanaUpdate      POST /tasks/:id/updates     notes.ts:123
//	PatchSadhanaUpdate       PATCH /updates/:id          notes.ts:177
//	DeleteSadhanaNote        DELETE /notes/:id           notes.ts:82
//	DeleteSadhanaUpdate      DELETE /updates/:id         notes.ts:154
//	ClearLegacySadhanaNote   DELETE /tasks/:id/notes/legacy  notes.ts:74
//	PatchSadhanaQuadrant     PATCH /quadrants/:q         quadrants.ts:158
//	ReorderSadhanaQuadrants  POST /quadrants/reorder     quadrants.ts:117
//	ClearSadhanaArchive      DELETE /archive             archive.ts:26
//
// THE S20 OUTBOX VOCABULARY (the sync_tombstones entity names — the
// deltaTableFamily precedent): sadhana_task.* (create/quickadd/patch/
// complete/uncomplete/move/reorder/delete/hard/restore/legacy),
// sadhana_update.* (create/log/patch/delete/remove), sadhana_quadrant.*
// (patch/reset/reorder), sadhana_archive.clear, sadhana_recur.clear.
//
// THE ID-WINDOW LAW (RECON §18.1, extended to its sadhana root): the server's
// S05 contract PRESERVES the client id on every sadhana create (tasks.ts:38
// `const id = body.id ?? uuid()`), so a follow-up op addressed to the client
// id can never 404 through FIFO — but the overlay is implemented anyway per
// the S16 tag lesson: while a create op is still queued (dead-lettered
// included), a patch OVERLAYS its resolved create-schema fields onto the
// create's payload (the create ships the user's final intent; the dead-create
// corner closes). pinned/progress — fields createTaskSchema does not carry —
// ride their own residual patch op (FIFO-safe; recorded as the residual).
//
// THE SUB-OP CANCELATION (RECON §18.3's payload-address shape): a task whose
// CREATE is canceled (the create→delete cancel-out) or hard-deleted takes its
// queued journal ops with it — sadhana_update.* rows whose payload task_id
// names the departing task (they would 404 on the never-shipped parent). The
// SOFT delete does NOT cancel them: the server keeps the task row, and FIFO
// lands the notes before the delete exactly like the online flow.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// The body shapes (the zod grammars' validated forms — the handlers parse)
// ---------------------------------------------------------------------------

// OptBool is a tri-state optional boolean (zod's union(boolean, preprocessed
// 'true'/'false'/'1'/'0') — the handler resolves the string arms).
type OptBool struct {
	Present bool
	Value   bool
}

// SdTaskCreateBody is createTaskSchema's validated shape (sadhana-helpers.ts:55).
type SdTaskCreateBody struct {
	ID         string // the client-supplied id; "" = the core mints one
	Quadrant   int64
	Title      string // 1..255, the trim-empty check ran at parse
	Emoji      string // "" = absent (the server: body.emoji || '')
	Note       string // "" = default ''
	Fuzzy      OptField
	DueDate    OptField
	DueTime    OptField
	Recurring  bool
	RecurType  OptField
	RecurCfg   string // the toEnDigits-normalized value; "" = default ''
	Tags       []string
}

// SdTaskPatchBody is patchTaskSchema's validated shape (sadhana-helpers.ts:80).
type SdTaskPatchBody struct {
	Title     OptField
	Emoji     OptField
	Note      OptField
	Fuzzy     OptField
	DueDate   OptField
	DueTime   OptField
	Pinned    OptBool
	Progress  OptField
	Recurring OptBool
	RecurType OptField
	RecurCfg  OptField
}

// SdQuickAddBody is quickAddSchema's validated shape (sadhana-helpers.ts:24).
type SdQuickAddBody struct {
	ID    string
	Title string
	Emoji string
}

// SdCreateUpdateBody is createUpdateSchema's validated shape (the journal
// note/entry create — text 1..500 trimmed + the optional client id).
type SdCreateUpdateBody struct {
	ID   string
	Text string
}

// SdQuadrantPatchBody is renameSchema's validated shape (sadhana-helpers.ts:133).
type SdQuadrantPatchBody struct {
	Name        OptField // nullable (null = the restore-default arm's key)
	Subtitle    OptField // nullable optional
	IconID      OptField
	AccentColor OptField // nullish: explicit null clears (the ∅ swatch)
}

// ---------------------------------------------------------------------------
// The results
// ---------------------------------------------------------------------------

// SdWriteResult is the shared core outcome: OK, the error code the handler
// maps (WriteInvalidInput / WriteNotFound / WriteIDConflict /
// WriteInvalidName), and the arms' payloads.
type SdWriteResult struct {
	OK   bool
	Code WriteCode
	ID   string // the created/restored/purged id
	// CreateSadhanaNote/CreateSadhanaUpdate replay arms:
	Duplicate bool
	Text      string
	Ts        string
	// ClearSadhanaRecurHistory / ClearSadhanaArchive:
	Removed int
	// ReorderSadhanaQuadrants:
	Order []int
	// PatchSadhanaTask: whether the whole patch overlaid a queued create
	// (the handler still answers {ok:true}; the flag is the battery's).
	Overlaid bool
}

// sdTaskRow is the owned-task read (ownedTask's SELECT * — the columns the
// cores consult: quadrant/recurring/recur_last/updated_at).
type sdTaskRow struct {
	ID        string
	Quadrant  int64
	Title     string
	Recurring int64
	RecurLast sql.NullString
	UpdatedAt string
}

func ownedSadhanaTaskTx(ctx context.Context, tx *sql.Tx, userID, taskID string) (*sdTaskRow, bool, error) {
	var t sdTaskRow
	err := tx.QueryRowContext(ctx,
		`SELECT id, quadrant, title, recurring, recur_last, updated_at FROM sadhana_tasks WHERE id = ? AND user_id = ?`,
		taskID, userID).Scan(&t.ID, &t.Quadrant, &t.Title, &t.Recurring, &t.RecurLast, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: sadhana owned task read: %w", err)
	}
	return &t, true, nil
}

// sdReplaySadhanaTask is the S05 idempotency verdict against the mirror's own
// rows (the server's idempotencyVerdict): a row the user owns → the replay
// arm; the mirror is single-account so a foreign id reads as absent (the
// fresh-create arm — a genuinely foreign id 409s at drain, drop + surface).
func sdReplaySadhanaTaskTx(ctx context.Context, tx *sql.Tx, userID, id string) (bool, error) {
	var owner string
	err := tx.QueryRowContext(ctx, `SELECT user_id FROM sadhana_tasks WHERE id = ?`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: sadhana replay read: %w", err)
	}
	return owner == userID, nil
}

// ---------------------------------------------------------------------------
// The task family
// ---------------------------------------------------------------------------

// CreateSadhanaTask is POST /api/sadhana/tasks' JSON arm (tasks.ts:25-68):
// the replay check BEFORE anything, the INSERT columns verbatim (title
// trimmed at INSERT, recur_last = today for recurring), the tags ride-along —
// then the outbox create op in the SAME transaction.
func (s *Store) CreateSadhanaTask(ctx context.Context, userID string, body SdTaskCreateBody, mintID func() string, today, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	if body.ID != "" {
		mine, err := sdReplaySadhanaTaskTx(ctx, tx, userID, body.ID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if mine {
			return SdWriteResult{OK: true, ID: body.ID, Duplicate: true}, nil // the 200 replay arm
		}
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}

	var fuzzy, dueDate, dueTime, recurType any
	if body.Fuzzy.Present && !body.Fuzzy.IsNull {
		fuzzy = body.Fuzzy.Value
	}
	if body.DueDate.Present && !body.DueDate.IsNull {
		dueDate = body.DueDate.Value
	}
	if body.DueTime.Present && !body.DueTime.IsNull {
		dueTime = body.DueTime.Value
	}
	if body.RecurType.Present && !body.RecurType.IsNull {
		recurType = body.RecurType.Value
	}
	var recurLast any
	if body.Recurring {
		recurLast = today
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, emoji, note, fuzzy, due_date, due_time, recurring, recur_type, recur_config, recur_last, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, body.Quadrant, strings.TrimSpace(body.Title), body.Emoji, body.Note,
		fuzzy, dueDate, dueTime, boolInt(body.Recurring), recurType, body.RecurCfg, recurLast, now, now); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana create: %w", err)
	}
	for _, tg := range body.Tags {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sadhana_tags (task_id, tag) VALUES (?, ?)`, id, tg); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: sadhana create tag: %w", err)
		}
	}

	payload := sdTaskCreatePayload(body, id)
	op := OutboxOp{Op: "POST", Entity: "sadhana_task.create", EntityID: id, ClientID: id, Payload: payload}
	if err := validateEnqueue(op, "sadhana_task", "create"); err != nil {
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

// sdTaskCreatePayload is the drained create body (createTaskSchema's accepted
// set; the htmx-only `focus` flag never rides it).
func sdTaskCreatePayload(body SdTaskCreateBody, id string) string {
	m := map[string]any{"id": id, "quadrant": body.Quadrant, "title": strings.TrimSpace(body.Title)}
	if body.Emoji != "" {
		m["emoji"] = body.Emoji
	}
	m["note"] = body.Note
	putOptNullish(m, "fuzzy", body.Fuzzy)
	putOptNullish(m, "due_date", body.DueDate)
	putOptNullish(m, "due_time", body.DueTime)
	m["recurring"] = body.Recurring
	putOptNullish(m, "recur_type", body.RecurType)
	m["recur_config"] = body.RecurCfg
	if body.Tags != nil {
		m["tags"] = body.Tags
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// QuickAddSadhanaTask is POST /api/sadhana/quadrants/:q (quadrants.ts:136-156):
// the minimal INSERT (no tags, no deadline — recur_last = today at insert),
// its own route at drain (the INSERT differs from POST /tasks).
func (s *Store) QuickAddSadhanaTask(ctx context.Context, userID string, quadrant int64, body SdQuickAddBody, mintID func() string, today, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	if body.ID != "" {
		mine, err := sdReplaySadhanaTaskTx(ctx, tx, userID, body.ID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if mine {
			return SdWriteResult{OK: true, ID: body.ID, Duplicate: true}, nil
		}
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, emoji, recur_last, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, quadrant, strings.TrimSpace(body.Title), body.Emoji, today, now, now); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana quick-add: %w", err)
	}
	// The payload carries the quadrant as a STRING for pathFor's parent peek
	// (decision 54's parent-scoped-create pattern); the server's zod strips
	// the unknown key silently.
	payload := map[string]any{"id": id, "title": strings.TrimSpace(body.Title)}
	if body.Emoji != "" {
		payload["emoji"] = body.Emoji
	}
	payload["quadrant"] = strconv.FormatInt(quadrant, 10)
	pb, _ := json.Marshal(payload)
	op := OutboxOp{Op: "POST", Entity: "sadhana_task.quickadd", EntityID: id, ClientID: id, Payload: string(pb)}
	if err := validateEnqueue(op, "sadhana_task", "quickadd"); err != nil {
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

// PatchSadhanaTask is PATCH /api/sadhana/tasks/:id (tasks.ts:76-126): the
// field-diff UPDATE ported statement-for-statement — including the
// due_date-clears-due_time rule, the recurring arm's recur_* resolution and
// the recur_last backfill on a null clock — then the outbox patch op (with
// the base updated_at) or the create-overlay in the SAME transaction.
func (s *Store) PatchSadhanaTask(ctx context.Context, userID, taskID string, body SdTaskPatchBody, today, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}

	// The resolved column set (the server's sets/params construction, in the
	// route's own order).
	type setCol struct {
		col string
		val any
	}
	var sets []setCol
	if body.Title.Present {
		sets = append(sets, setCol{"title", strings.TrimSpace(body.Title.Value)})
	}
	if body.Emoji.Present {
		sets = append(sets, setCol{"emoji", body.Emoji.Value})
	}
	if body.Note.Present {
		sets = append(sets, setCol{"note", body.Note.Value})
	}
	if body.Fuzzy.Present {
		sets = append(sets, setCol{"fuzzy", sdNullish(body.Fuzzy)})
	}
	if body.DueDate.Present {
		sets = append(sets, setCol{"due_date", sdNullish(body.DueDate)})
		if body.DueDate.IsNull || body.DueDate.Value == "" {
			if !body.DueTime.Present {
				sets = append(sets, setCol{"due_time", nil})
			}
		}
	}
	if body.DueTime.Present {
		sets = append(sets, setCol{"due_time", sdNullish(body.DueTime)})
	}
	if body.Pinned.Present {
		sets = append(sets, setCol{"pinned", boolInt(body.Pinned.Value)})
	}
	if body.Progress.Present {
		sets = append(sets, setCol{"progress", body.Progress.Value})
	}
	if body.Recurring.Present {
		sets = append(sets, setCol{"recurring", boolInt(body.Recurring.Value)})
		if body.Recurring.Value {
			rt := "daily"
			if body.RecurType.Present && !body.RecurType.IsNull && body.RecurType.Value != "" {
				rt = body.RecurType.Value
			}
			rc := ""
			if body.RecurCfg.Present && !body.RecurCfg.IsNull {
				rc = body.RecurCfg.Value
			}
			sets = append(sets, setCol{"recur_type", rt}, setCol{"recur_config", rc})
			if !task.RecurLast.Valid {
				sets = append(sets, setCol{"recur_last", today})
			}
		} else {
			sets = append(sets, setCol{"recur_type", nil}, setCol{"recur_config", ""}, setCol{"recur_last", nil})
		}
	} else if body.RecurType.Present {
		sets = append(sets, setCol{"recur_type", sdNullish(body.RecurType)})
	}

	// The drained patch body: ONLY the fields the request carried (the raw
	// zod-validated body — the server re-runs its own resolution).
	payloadMap := map[string]any{}
	if body.Title.Present {
		payloadMap["title"] = body.Title.Value
	}
	if body.Emoji.Present {
		payloadMap["emoji"] = body.Emoji.Value
	}
	if body.Note.Present {
		payloadMap["note"] = body.Note.Value
	}
	if body.Fuzzy.Present {
		payloadMap["fuzzy"] = sdJSONNullish(body.Fuzzy)
	}
	if body.DueDate.Present {
		payloadMap["due_date"] = sdJSONNullish(body.DueDate)
	}
	if body.DueTime.Present {
		payloadMap["due_time"] = sdJSONNullish(body.DueTime)
	}
	if body.Pinned.Present {
		payloadMap["pinned"] = body.Pinned.Value
	}
	if body.Progress.Present {
		payloadMap["progress"] = body.Progress.Value
	}
	if body.Recurring.Present {
		payloadMap["recurring"] = body.Recurring.Value
	}
	if body.RecurType.Present {
		payloadMap["recur_type"] = sdJSONNullish(body.RecurType)
	}
	if body.RecurCfg.Present {
		payloadMap["recur_config"] = body.RecurCfg.Value
	}
	payload, _ := json.Marshal(payloadMap)

	if len(sets) > 0 {
		cols := make([]string, len(sets)+1)
		args := make([]any, len(sets)+1)
		for i, sc := range sets {
			cols[i] = sc.col + " = ?"
			args[i] = sc.val
		}
		cols[len(sets)] = "updated_at = ?"
		args[len(sets)] = now
		args = append(args, taskID, userID)
		if _, err := tx.ExecContext(ctx,
			`UPDATE sadhana_tasks SET `+strings.Join(cols, ", ")+` WHERE id = ? AND user_id = ?`, args...); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: sadhana patch: %w", err)
		}
	}

	// THE ID-WINDOW OVERLAY: a still-queued create (or quickadd) absorbs the
	// patch's create-schema fields (later field wins — the create ships the
	// final intent); pinned/progress ride a residual patch op.
	if createPayload, hasCreate, err := queuedSadhanaTaskCreateTx(ctx, tx, taskID); err != nil {
		return SdWriteResult{}, err
	} else if hasCreate {
		merged, residual := overlaySadhanaCreate(createPayload, body)
		if err := updateQueuedPayloadTx(ctx, tx, "sadhana_task.create", "sadhana_task.quickadd", taskID, merged); err != nil {
			return SdWriteResult{}, err
		}
		if len(residual) > 0 {
			rb, _ := json.Marshal(residual)
			op := OutboxOp{Op: "PATCH", Entity: "sadhana_task.patch", EntityID: taskID, Payload: string(rb), BaseUpdatedAt: task.UpdatedAt}
			canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "patch")
			if err != nil {
				return SdWriteResult{}, err
			}
			if !canceled {
				if err := insertOutboxTx(ctx, tx, op); err != nil {
					return SdWriteResult{}, err
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return SdWriteResult{}, err
		}
		return SdWriteResult{OK: true, Overlaid: true}, nil
	}

	op := OutboxOp{Op: "PATCH", Entity: "sadhana_task.patch", EntityID: taskID, Payload: string(payload), BaseUpdatedAt: task.UpdatedAt}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "patch")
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

// queuedSadhanaTaskCreateTx reports the still-queued create op's payload for a
// task id (create or quickadd — dead-lettered rows count: an un-landed create
// is an un-landed create).
func queuedSadhanaTaskCreateTx(ctx context.Context, tx *sql.Tx, taskID string) (string, bool, error) {
	var payload string
	err := tx.QueryRowContext(ctx,
		`SELECT payload FROM outbox WHERE entity IN ('sadhana_task.create', 'sadhana_task.quickadd') AND entity_id = ? LIMIT 1`,
		taskID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: sadhana queued create read: %w", err)
	}
	return payload, true, nil
}

// updateQueuedPayloadTx rewrites the queued create's payload (either verb).
func updateQueuedPayloadTx(ctx context.Context, tx *sql.Tx, entityA, entityB, id, payload string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE outbox SET payload = ? WHERE entity IN (?, ?) AND entity_id = ?`,
		payload, entityA, entityB, id); err != nil {
		return fmt.Errorf("store: sadhana overlay queued create: %w", err)
	}
	return nil
}

// overlaySadhanaCreate merges a patch's resolved create-schema fields onto the
// queued create's payload and returns the residual (pinned/progress — fields
// createTaskSchema lacks; they ride their own patch op, FIFO-safe after the
// create). The recurring arm overlays its RESOLVED recur_type/recur_config so
// the overlaid create can never fail the server's superRefine
// (recurring-without-type) and wedge the queue on a 400.
func overlaySadhanaCreate(createPayload string, body SdTaskPatchBody) (merged string, residual map[string]any) {
	var m map[string]any
	if err := json.Unmarshal([]byte(createPayload), &m); err != nil || m == nil {
		return createPayload, nil // a non-object payload overlays nothing (never data loss)
	}
	residual = map[string]any{}
	if body.Title.Present {
		m["title"] = strings.TrimSpace(body.Title.Value)
	}
	if body.Emoji.Present {
		m["emoji"] = body.Emoji.Value
	}
	if body.Note.Present {
		m["note"] = body.Note.Value
	}
	// M36/S3 (the overlay-vs-create audit): createTaskSchema's superRefine rejects
	// fuzzy+due_date together ("fuzzy and exact are mutually exclusive") and
	// due_time without due_date ("exact time requires an exact date") — a patch
	// folded onto a queued create could produce BOTH shapes (a fuzzy create +
	// a due_date patch; a dated create + a due_date:null patch) and wedge the
	// queue on the 400 at drain (the M35 null-on-create class, cross-field).
	// The overlay resolves the create-legality the way the schema demands,
	// mirroring the web's own patch-core grammar (tasks.ts:176-190): a fuzzy
	// label clears the exact deadline; an exact date clears the fuzzy label;
	// a null due_date clears due_time with it.
	if body.Fuzzy.Present {
		m["fuzzy"] = sdJSONNullish(body.Fuzzy)
		if !body.Fuzzy.IsNull {
			delete(m, "due_date") // the mutual exclusion, resolved at the overlay
			delete(m, "due_time")
		}
	}
	if body.DueDate.Present {
		m["due_date"] = sdJSONNullish(body.DueDate)
		if !body.DueDate.IsNull {
			delete(m, "fuzzy") // the mirror twin of the fuzzy arm
		} else {
			delete(m, "due_time") // the web's own null-date clears the time (tasks.ts:186-188)
		}
	}
	if body.DueTime.Present {
		m["due_time"] = sdJSONNullish(body.DueTime)
		// a time without a date is superRefine-rejected: keep it only when the
		// overlaid create carries (or just gained) a due_date.
		if v, ok := m["due_date"]; !ok || v == nil {
			delete(m, "due_time")
		}
	}
	if body.Recurring.Present {
		m["recurring"] = body.Recurring.Value
		if body.Recurring.Value {
			rt := "daily"
			if body.RecurType.Present && !body.RecurType.IsNull && body.RecurType.Value != "" {
				rt = body.RecurType.Value
			}
			rc := ""
			if body.RecurCfg.Present && !body.RecurCfg.IsNull {
				rc = body.RecurCfg.Value
			}
			m["recur_type"] = rt
			m["recur_config"] = rc
		} else {
			m["recur_type"] = nil
			m["recur_config"] = ""
		}
	} else if body.RecurType.Present {
		m["recur_type"] = sdJSONNullish(body.RecurType)
	}
	if body.Pinned.Present {
		residual["pinned"] = body.Pinned.Value
	}
	if body.Progress.Present {
		residual["progress"] = body.Progress.Value
	}
	out, err := json.Marshal(m)
	if err != nil {
		return createPayload, residual
	}
	return string(out), residual
}

// CompleteSadhanaTask is the shared complete/uncomplete core (tasks.ts:128-164):
// completing a RECURRING task loops it (done=1 + a recur-history row + the
// clock restamp) while a normal task archives immediately (cleared_at); the
// uncomplete revives either shape back to the board. NOTE (S21's boundary,
// RECON §22.6): the server's board-load resetDueRecurring is NOT ported —
// the write path performs no recurrence reset of its own.
func (s *Store) CompleteSadhanaTask(ctx context.Context, userID, taskID string, done bool, mintID func() string, today, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	verb := "uncomplete"
	if done {
		verb = "complete"
		if task.Recurring == 1 {
			if _, err := tx.ExecContext(ctx,
				`UPDATE sadhana_tasks SET done = 1, updated_at = ? WHERE id = ? AND user_id = ?`, now, task.ID, userID); err != nil {
				return SdWriteResult{}, fmt.Errorf("store: sadhana complete recurring: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO sadhana_recur_history (id, task_id, completed_on, created_at) VALUES (?, ?, ?, ?)`,
				mintID(), task.ID, today, now); err != nil {
				return SdWriteResult{}, fmt.Errorf("store: sadhana recur history insert: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE sadhana_tasks SET recur_last = ? WHERE id = ? AND user_id = ?`, today, task.ID, userID); err != nil {
				return SdWriteResult{}, fmt.Errorf("store: sadhana recur clock: %w", err)
			}
		} else {
			if _, err := tx.ExecContext(ctx,
				`UPDATE sadhana_tasks SET done = 1, cleared_at = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
				today, now, task.ID, userID); err != nil {
				return SdWriteResult{}, fmt.Errorf("store: sadhana complete: %w", err)
			}
		}
	} else {
		if _, err := tx.ExecContext(ctx,
			`UPDATE sadhana_tasks SET done = 0, cleared_at = NULL, updated_at = ? WHERE id = ? AND user_id = ?`,
			now, task.ID, userID); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: sadhana uncomplete: %w", err)
		}
	}
	op := OutboxOp{Op: "POST", Entity: "sadhana_task." + verb, EntityID: task.ID}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", verb)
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

// MoveSadhanaTask is POST /api/sadhana/tasks/:id/move (tasks.ts:166-183).
func (s *Store) MoveSadhanaTask(ctx context.Context, userID, taskID string, quadrant int64, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET quadrant = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		quadrant, now, task.ID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana move: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"quadrant": quadrant})
	op := OutboxOp{Op: "POST", Entity: "sadhana_task.move", EntityID: task.ID, Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "move")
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

// ReorderSadhanaTasks is POST /api/sadhana/tasks/reorder (tasks.ts:185-211):
// only the user's OPEN, non-deleted cards in the stated quadrant get new
// positions; stray ids are ignored (spec §6.16).
func (s *Store) ReorderSadhanaTasks(ctx context.Context, userID string, quadrant int64, ids []string, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM sadhana_tasks WHERE user_id = ? AND quadrant = ? AND done = 0 AND deleted_at IS NULL`,
		userID, quadrant)
	if err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana reorder read: %w", err)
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

	position := 0
	for _, id := range ids {
		if !owned[id] {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE sadhana_tasks SET position = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			position, now, id, userID); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: sadhana reorder: %w", err)
		}
		position++
	}
	payload, _ := json.Marshal(map[string]any{"quadrant": quadrant, "ids": ids})
	op := OutboxOp{Op: "POST", Entity: "sadhana_task.reorder", EntityID: strconv.FormatInt(quadrant, 10), Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "reorder")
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

// SoftDeleteSadhanaTask is DELETE /api/sadhana/tasks/:id (tasks.ts:213-234):
// the 7-day trash window. The queued journal ops SURVIVE (the server keeps
// the row; FIFO lands them before the delete exactly like the online flow) —
// only the create→delete cancel-out (the never-shipped task) sweeps them.
func (s *Store) SoftDeleteSadhanaTask(ctx context.Context, userID, taskID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET deleted_at = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, now, task.ID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana soft delete: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "sadhana_task.delete", EntityID: task.ID, BaseUpdatedAt: task.UpdatedAt}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "delete")
	if err != nil {
		return SdWriteResult{}, err
	}
	if canceled {
		// The never-shipped task: its journal ops would 404 on the missing
		// parent — cancel them (the payload-address shape).
		if err := cancelSadhanaNoteOps(ctx, tx, task.ID); err != nil {
			return SdWriteResult{}, err
		}
	} else if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: task.ID}, nil
}

// HardDeleteSadhanaTask is DELETE /api/sadhana/tasks/:id/hard (tasks.ts:239-261):
// the task AND its satellite rows (tags, journal, recurrence history) in one
// transaction — the explicit "erase it for real" path.
func (s *Store) HardDeleteSadhanaTask(ctx context.Context, userID, taskID string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_tags WHERE task_id = ?`, task.ID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana hard delete tags: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_updates WHERE task_id = ?`, task.ID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana hard delete updates: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_recur_history WHERE task_id = ?`, task.ID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana hard delete history: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_tasks WHERE id = ? AND user_id = ?`, task.ID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana hard delete: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "sadhana_task.hard", EntityID: task.ID, BaseUpdatedAt: task.UpdatedAt}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "hard")
	if err != nil {
		return SdWriteResult{}, err
	}
	if canceled {
		if err := cancelSadhanaNoteOps(ctx, tx, task.ID); err != nil {
			return SdWriteResult{}, err
		}
	} else if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: task.ID}, nil
}

// RestoreSadhanaTask is POST /api/sadhana/tasks/:id/restore (tasks.ts:263-281):
// only a soft-DELETED row restores (the fresh updated_at stamp is what makes
// the restore delta-visible — the S04 RECON §7.1 find).
func (s *Store) RestoreSadhanaTask(ctx context.Context, userID, taskID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM sadhana_tasks WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		taskID, userID).Scan(&id)
	if err == sql.ErrNoRows {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana restore read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET deleted_at = NULL, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, id, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana restore: %w", err)
	}
	op := OutboxOp{Op: "POST", Entity: "sadhana_task.restore", EntityID: id}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "restore")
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

// ClearSadhanaRecurHistory is DELETE /api/sadhana/recur-history/:taskId
// (tasks.ts:286-312): the completion-log clear (the {n}× counter reset; the
// task itself stays) + the task's updated_at stamp (the counter is visible
// state — the S05 gap-7 stamp).
func (s *Store) ClearSadhanaRecurHistory(ctx context.Context, userID, taskID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM sadhana_tasks WHERE id = ? AND user_id = ?`, taskID, userID).Scan(&id)
	if err == sql.ErrNoRows {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana recur clear read: %w", err)
	}
	// The pre-read count doubles as the removed number (the tx returns no
	// changes — the server's own NOTE).
	var removed int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sadhana_recur_history WHERE task_id = ?`, id).Scan(&removed); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana recur count: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_recur_history WHERE task_id = ?`, id); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana recur clear: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET updated_at = ? WHERE id = ? AND user_id = ?`, now, id, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana recur stamp: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "sadhana_recur.clear", EntityID: id}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_recur", "clear")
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
	return SdWriteResult{OK: true, ID: id, Removed: removed}, nil
}

// ---------------------------------------------------------------------------
// The journal family (sadhana_updates — the /notes arm the standalone page
// drives + the /updates arm the legacy htmx journal uses)
// ---------------------------------------------------------------------------

// stampSadhanaTaskTx is the S05 gap-6 stamp: a journal write is visible state
// of its TASK (notes.ts stampTaskTx).
func stampSadhanaTaskTx(ctx context.Context, tx *sql.Tx, taskID, userID, now string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET updated_at = ? WHERE id = ? AND user_id = ?`, now, taskID, userID); err != nil {
		return fmt.Errorf("store: sadhana task stamp: %w", err)
	}
	return nil
}

// sdOwnedNoteTx is the journal row's user-scoped join read (notes.ts:85-88):
// the note + its parent task, through the task's user_id.
func sdOwnedNoteTx(ctx context.Context, tx *sql.Tx, userID, noteID string) (taskID string, ok bool, err error) {
	err = tx.QueryRowContext(ctx,
		`SELECT u.id, u.task_id FROM sadhana_updates u JOIN sadhana_tasks t ON t.id = u.task_id WHERE u.id = ? AND t.user_id = ?`,
		noteID, userID).Scan(&noteID, &taskID)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: sadhana note read: %w", err)
	}
	return taskID, true, nil
}

// sdReplaySadhanaNoteTx is the journal create's idempotency verdict (the
// mirror's own rows — the server's idempotencyVerdict with the task scope).
func sdReplaySadhanaNoteTx(ctx context.Context, tx *sql.Tx, userID, noteID string) (mine bool, id, text, ts string, err error) {
	var owner string
	err = tx.QueryRowContext(ctx,
		`SELECT t.user_id, u.id, u.text, u.created_at FROM sadhana_updates u JOIN sadhana_tasks t ON t.id = u.task_id WHERE u.id = ?`,
		noteID).Scan(&owner, &id, &text, &ts)
	if err == sql.ErrNoRows {
		return false, "", "", "", nil
	}
	if err != nil {
		return false, "", "", "", fmt.Errorf("store: sadhana note replay read: %w", err)
	}
	return owner == userID, id, text, ts, nil
}

// CreateSadhanaNote is POST /api/sadhana/tasks/:id/notes (notes.ts:41-72):
// the standalone page's journal add — the response ECHOES text + ts (the
// 2026-09-02 fix the page paints the fresh row from).
func (s *Store) CreateSadhanaNote(ctx context.Context, userID, taskID string, body SdCreateUpdateBody, mintID func() string, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if body.ID != "" {
		mine, id, text, ts, err := sdReplaySadhanaNoteTx(ctx, tx, userID, body.ID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if mine {
			return SdWriteResult{OK: true, ID: id, Text: text, Ts: ts, Duplicate: true}, nil // the 200 replay arm
		}
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}
	text := strings.TrimSpace(body.Text)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sadhana_updates (id, task_id, text, created_at) VALUES (?, ?, ?, ?)`,
		id, task.ID, text, now); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana note insert: %w", err)
	}
	if err := stampSadhanaTaskTx(ctx, tx, task.ID, userID, now); err != nil {
		return SdWriteResult{}, err
	}
	payload, _ := json.Marshal(map[string]any{"id": id, "text": text, "task_id": task.ID})
	op := OutboxOp{Op: "POST", Entity: "sadhana_update.create", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "sadhana_update", "create"); err != nil {
		return SdWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, op); err != nil {
		return SdWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SdWriteResult{}, err
	}
	return SdWriteResult{OK: true, ID: id, Text: text, Ts: now}, nil
}

// CreateSadhanaUpdate is POST /api/sadhana/tasks/:id/updates (notes.ts:123-152):
// the legacy journal's add — the fresh create keeps its ORIGINAL 200
// {ok:true} (byte-identical absent-id behavior, the S05 note).
func (s *Store) CreateSadhanaUpdate(ctx context.Context, userID, taskID string, body SdCreateUpdateBody, mintID func() string, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if body.ID != "" {
		mine, _, _, _, err := sdReplaySadhanaNoteTx(ctx, tx, userID, body.ID)
		if err != nil {
			return SdWriteResult{}, err
		}
		if mine {
			return SdWriteResult{OK: true, ID: body.ID, Duplicate: true}, nil // the 200 replay arm
		}
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sadhana_updates (id, task_id, text, created_at) VALUES (?, ?, ?, ?)`,
		id, task.ID, strings.TrimSpace(body.Text), now); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana update insert: %w", err)
	}
	if err := stampSadhanaTaskTx(ctx, tx, task.ID, userID, now); err != nil {
		return SdWriteResult{}, err
	}
	payload, _ := json.Marshal(map[string]any{"id": id, "text": strings.TrimSpace(body.Text), "task_id": task.ID})
	op := OutboxOp{Op: "POST", Entity: "sadhana_update.log", EntityID: id, ClientID: id, Payload: string(payload)}
	if err := validateEnqueue(op, "sadhana_update", "log"); err != nil {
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

// PatchSadhanaUpdate is PATCH /api/sadhana/updates/:id (notes.ts:177-195).
func (s *Store) PatchSadhanaUpdate(ctx context.Context, userID, noteID, text, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	taskID, ok, err := sdOwnedNoteTx(ctx, tx, userID, noteID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sadhana_updates SET text = ? WHERE id = ?`, text, noteID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana update edit: %w", err)
	}
	if err := stampSadhanaTaskTx(ctx, tx, taskID, userID, now); err != nil {
		return SdWriteResult{}, err
	}
	payload, _ := json.Marshal(map[string]any{"text": text})
	op := OutboxOp{Op: "PATCH", Entity: "sadhana_update.patch", EntityID: noteID, Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_update", "patch")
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

// DeleteSadhanaNote is DELETE /api/sadhana/notes/:id (notes.ts:82-100) — the
// standalone page's delete arm (the /notes route).
func (s *Store) DeleteSadhanaNote(ctx context.Context, userID, noteID, now string) (SdWriteResult, error) {
	return s.deleteSadhanaJournalRow(ctx, userID, noteID, "sadhana_update.delete", now)
}

// DeleteSadhanaUpdate is DELETE /api/sadhana/updates/:id (notes.ts:154-171) —
// the legacy journal's delete arm (the /updates route).
func (s *Store) DeleteSadhanaUpdate(ctx context.Context, userID, noteID, now string) (SdWriteResult, error) {
	return s.deleteSadhanaJournalRow(ctx, userID, noteID, "sadhana_update.remove", now)
}

func (s *Store) deleteSadhanaJournalRow(ctx context.Context, userID, noteID, entity, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	taskID, ok, err := sdOwnedNoteTx(ctx, tx, userID, noteID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sadhana_updates WHERE id = ?`, noteID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana note delete: %w", err)
	}
	if err := stampSadhanaTaskTx(ctx, tx, taskID, userID, now); err != nil {
		return SdWriteResult{}, err
	}
	op := OutboxOp{Op: "DELETE", Entity: entity, EntityID: noteID}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_update", strings.TrimPrefix(entity, "sadhana_update."))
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

// ClearLegacySadhanaNote is DELETE /api/sadhana/tasks/:id/notes/legacy
// (notes.ts:74-80): the pre-0038 single-note field's clear (note = '').
func (s *Store) ClearLegacySadhanaNote(ctx context.Context, userID, taskID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	task, ok, err := ownedSadhanaTaskTx(ctx, tx, userID, taskID)
	if err != nil {
		return SdWriteResult{}, err
	}
	if !ok {
		return SdWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sadhana_tasks SET note = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		"", now, task.ID, userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: sadhana legacy clear: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "sadhana_task.legacy", EntityID: task.ID}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_task", "legacy")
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

// cancelSadhanaNoteOps cancels the queued journal ops that name a departing
// task (the payload-address shape — RECON §18.3's third shape): their entity
// ids are NOTE ids, the parent rides the payload's task_id.
func cancelSadhanaNoteOps(ctx context.Context, tx *sql.Tx, taskID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity LIKE 'sadhana_update.%' AND json_extract(payload, '$.task_id') = ?`,
		taskID); err != nil {
		return fmt.Errorf("store: cancel sadhana note ops %s: %w", taskID, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// The quadrant family
// ---------------------------------------------------------------------------

// PatchSadhanaQuadrant is PATCH /api/sadhana/quadrants/:q (quadrants.ts:158-209):
// the restore-default arm (name:null with nothing else → the row delete, a
// complete no-op when no custom row exists — the phantom guards) and the
// upsert arm (empty heading rejected; unset fields preserve the saved ones;
// explicit null clears the pastel).
func (s *Store) PatchSadhanaQuadrant(ctx context.Context, userID string, quadrant int64, body SdQuadrantPatchBody, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	payload, _ := json.Marshal(sdQuadrantPayload(body))
	qs := strconv.FormatInt(quadrant, 10)

	// The restore-default arm: name === null AND (subtitle null or
	// undefined) AND icon_id undefined AND accent_color undefined.
	if body.Name.Present && body.Name.IsNull &&
		(!body.Subtitle.Present || body.Subtitle.IsNull) &&
		!body.IconID.Present && !body.AccentColor.Present {
		var exists int
		err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sadhana_quadrant_names WHERE user_id = ? AND quadrant = ?`, userID, quadrant).Scan(&exists)
		if err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quadrant reset read: %w", err)
		}
		if exists == 0 {
			return SdWriteResult{OK: true}, tx.Commit() // the complete no-op: no op, no marker
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM sadhana_quadrant_names WHERE user_id = ? AND quadrant = ?`, userID, quadrant); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: quadrant reset: %w", err)
		}
		op := OutboxOp{Op: "PATCH", Entity: "sadhana_quadrant.reset", EntityID: qs, Payload: string(payload)}
		canceled, err := coalesceTx(ctx, tx, op, "sadhana_quadrant", "reset")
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

	// The upsert arm.
	name := (*string)(nil)
	if body.Name.Present && !body.Name.IsNull {
		trimmed := strings.TrimSpace(body.Name.Value)
		name = &trimmed
	}
	if name != nil && (*name == "" || JSUtf16Len(*name) > 60) {
		return SdWriteResult{OK: false, Code: WriteInvalidName}, nil // §6.27: empty heading rejected
	}
	var prevName, prevSub, prevIcon, prevAccent sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT name, subtitle, icon_id, accent_color FROM sadhana_quadrant_names WHERE user_id = ? AND quadrant = ?`,
		userID, quadrant).Scan(&prevName, &prevSub, &prevIcon, &prevAccent)
	hasRow := err == nil
	if err != nil && err != sql.ErrNoRows {
		return SdWriteResult{}, fmt.Errorf("store: quadrant read: %w", err)
	}
	var nextName any
	if name != nil {
		nextName = *name
	} else if hasRow {
		nextName = prevName.String
	} else {
		nextName = nil
	}
	var nextSub any
	if body.Subtitle.Present {
		nextSub = sdNullish(body.Subtitle)
	} else if hasRow {
		nextSub = nullAny(prevSub)
	} else {
		nextSub = nil
	}
	var nextIcon any
	if body.IconID.Present {
		nextIcon = sdNullish(body.IconID)
	} else if hasRow {
		nextIcon = nullAny(prevIcon)
	} else {
		nextIcon = nil
	}
	var nextAccent any
	if body.AccentColor.Present {
		if body.AccentColor.IsNull {
			nextAccent = nil // the ∅ swatch — explicit null CLEARS
		} else {
			nextAccent = body.AccentColor.Value
		}
	} else if hasRow {
		nextAccent = nullAny(prevAccent)
	} else {
		nextAccent = nil
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sadhana_quadrant_names (user_id, quadrant, name, subtitle, icon_id, accent_color) VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, quadrant) DO UPDATE SET name = excluded.name, subtitle = excluded.subtitle, icon_id = excluded.icon_id, accent_color = excluded.accent_color`,
		userID, quadrant, nextName, nextSub, nextIcon, nextAccent); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quadrant upsert: %w", err)
	}
	op := OutboxOp{Op: "PATCH", Entity: "sadhana_quadrant.patch", EntityID: qs, Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_quadrant", "patch")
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

// sdQuadrantPayload is the drained quadrant body: ONLY the keys the request
// carried (renameSchema's absent-key semantics are the route's whole grammar).
func sdQuadrantPayload(body SdQuadrantPatchBody) map[string]any {
	m := map[string]any{}
	if body.Name.Present {
		if body.Name.IsNull {
			m["name"] = nil
		} else {
			m["name"] = body.Name.Value
		}
	}
	if body.Subtitle.Present {
		if body.Subtitle.IsNull {
			m["subtitle"] = nil
		} else {
			m["subtitle"] = body.Subtitle.Value
		}
	}
	if body.IconID.Present {
		m["icon_id"] = body.IconID.Value
	}
	if body.AccentColor.Present {
		if body.AccentColor.IsNull {
			m["accent_color"] = nil
		} else {
			m["accent_color"] = body.AccentColor.Value
		}
	}
	return m
}

// ReorderSadhanaQuadrants is POST /api/sadhana/quadrants/reorder
// (quadrants.ts:117-134): the users-row order write server-side; the LOCAL
// home is the sync_state_markers row (the served pseudo-row's mirror, SYNC.md
// §5) — the order + the marker stamp ride one statement here.
func (s *Store) ReorderSadhanaQuadrants(ctx context.Context, order []int, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	ids := make([]string, len(order))
	for i, q := range order {
		ids[i] = strconv.Itoa(q)
	}
	orderCSV := strings.Join(ids, ",")
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sync_state_markers (marker, updated_at, quadrant_order) VALUES ('sadhana_quadrants', ?, ?)
		 ON CONFLICT(marker) DO UPDATE SET updated_at = excluded.updated_at, quadrant_order = excluded.quadrant_order`,
		now, orderCSV); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: quadrant reorder: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"ids": order})
	op := OutboxOp{Op: "POST", Entity: "sadhana_quadrant.reorder", EntityID: "sadhana_quadrants", Payload: string(payload)}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_quadrant", "reorder")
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
	return SdWriteResult{OK: true, Order: order}, nil
}

// ---------------------------------------------------------------------------
// The archive purge
// ---------------------------------------------------------------------------

// ClearSadhanaArchive is DELETE /api/sadhana/archive (archive.ts:26-45): the
// "Purge all" — user-owned, cleared, not soft-deleted tasks + their satellite
// rows in one transaction, no undo by design. The purged tasks' queued ops
// stay: FIFO lands them BEFORE the clear exactly like the online flow (the
// server they address still exists until the clear drains).
func (s *Store) ClearSadhanaArchive(ctx context.Context, userID, now string) (SdWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SdWriteResult{}, err
	}
	defer tx.Rollback()

	var purged int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND cleared_at IS NOT NULL`,
		userID).Scan(&purged); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: archive purge count: %w", err)
	}
	if purged == 0 {
		return SdWriteResult{OK: true, Removed: 0}, tx.Commit() // {ok:true, purged:0} — no op
	}
	for _, table := range []string{"sadhana_tags", "sadhana_updates", "sadhana_recur_history"} {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+table+` WHERE task_id IN (SELECT id FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND cleared_at IS NOT NULL)`,
			userID); err != nil {
			return SdWriteResult{}, fmt.Errorf("store: archive purge %s: %w", table, err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND cleared_at IS NOT NULL`,
		userID); err != nil {
		return SdWriteResult{}, fmt.Errorf("store: archive purge: %w", err)
	}
	op := OutboxOp{Op: "DELETE", Entity: "sadhana_archive.clear", EntityID: "cleared"}
	canceled, err := coalesceTx(ctx, tx, op, "sadhana_archive", "clear")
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
	return SdWriteResult{OK: true, Removed: purged}, nil
}

// ---------------------------------------------------------------------------
// The small shared helpers
// ---------------------------------------------------------------------------

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// sdNullish binds an OptField for SQL (nil for absent/null — the caller's
// absent arm never writes the column).
func sdNullish(f OptField) any {
	if f.IsNull || !f.Present {
		return nil
	}
	return f.Value
}

// sdJSONNullish renders an OptField for a JSON payload (nil for null; absent
// keys are simply not set by the caller).
func sdJSONNullish(f OptField) any {
	if f.IsNull {
		return nil
	}
	return f.Value
}

// nullAny binds a sql.NullString for SQL.
func nullAny(ns sql.NullString) any {
	if !ns.Valid {
		return nil
	}
	return ns.String
}
