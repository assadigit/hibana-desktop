package store

// write_clients.go — M15 (the Tier-3 clients round, part 4): the clients
// family's WRITE cores, module.ts:110-253 @ the island pin ec1df37d ported
// route-for-route. The outbox entity spellings are the PINNED decision-150c
// vocabulary — 'task'/'payment', the names deltaTableFamily +
// tombstoneFamily already reserve (M13): any other spelling wedges the dirty
// seam (the pull would not see the queued ops that own these rows).
//
// The parity sources (module.ts at the pin):
//
//	110  POST   /api/projects/:projectId/tasks      taskSchema
//	131  PATCH  /api/tasks/:id                      taskPatchSchema
//	155  DELETE /api/tasks/:id                      {ok:true} always
//	175  POST   /api/projects/:projectId/payments   paymentSchema
//	194  PATCH  /api/payments/:id                   {status?} — the ONLY arm
//	216  DELETE /api/payments/:id                   {ok:true} always
//	234  POST   /api/projects/:projectId/reminders  {enabled: 0|1}
//
// The seams this file owns (the M15 brief's watch-outs):
//
//   (a) the SPELLINGS — task.create/patch/delete + payment.create/patch/
//       delete, exactly the tombstone kinds' own names;
//   (b) the payments' created_at keeps its 0006 SQL-default clock — the
//       local INSERT omits the column (the mirror's own 0006-verbatim DDL
//       stamps the interim row; the outbox payload carries NO created_at —
//       the server's SQL default stamps the real row; the drain+pull lands
//       the server's own moment over the interim one);
//   (c) the delete-vs-edit seam — the coalesce cancel-out (create→edit→
//       delete of a never-synced item ships nothing) + the tombstone APPLY
//       arms (M13) which drop the moot patch ops server-side-deleted rows;
//   (d) the side-stamps — the task PATCH's done arm and the payment PATCH's
//       status arm stamp the PROJECT row's updated_at (module.ts:145/207),
//       exactly the devtask family's touchProject precedent; the creates
//       and the DELETEs stamp NO project (the server does not);
//   (e) the reminders toggle rides the EXISTING project.patch family —
//       payload {reminders_enabled}, entity_id the project — never a new
//       op kind (the drain ships PATCH /api/projects/:id, the server's
//       updateProjectSchema accepts the key; the route's own
//       POST /reminders pre-read has NO deleted_at filter, so the core
//       here matches the route verbatim — a trashed project's reminders
//       write lands, the server's own shape).
//
// The idempotent-create grammar: the client-supplied id rides the payload.
// The server's tasks/payments creates have NO replay arm (a duplicate id
// fails the INSERT and the wire answers 500 internal_error — captured
// live); the core answers the same 500 for the same request instead of
// attempting the insert (byte-parity with the wire, never a local 409).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// ClientTaskCreateBody is taskSchema (module.ts:18) — no trim (z.string()
// .min(1).max(300)), due_date the jsDate grammar.
type ClientTaskCreateBody struct {
	ID      string // "" = the core mints one (the client id the outbox carries)
	Title   string
	DueDate OptField
}

// ClientTaskPatchBody is taskPatchSchema (module.ts:19).
type ClientTaskPatchBody struct {
	Title    string // "" = absent
	TitleSet bool   // the title key was present-and-valid (≠ absent)
	Done     int64  // 0|1
	DoneSet  bool   // the done key was present-and-valid (≠ absent)
}

// ClientPaymentCreateBody is paymentSchema (module.ts:20) — the zod
// defaults applied (currency 'USD', status 'pending') when absent.
type ClientPaymentCreateBody struct {
	ID       string
	Label    string
	Amount   float64
	Currency string
	Status   string
}

// ClientPaymentPatchBody is the payments PATCH grammar ({status?} — the
// route's only arm).
type ClientPaymentPatchBody struct {
	Status    string // "" = absent (the no-op patch)
	StatusSet bool
}

// ClientWriteResult is one core's outcome.
type ClientWriteResult struct {
	OK   bool
	Code WriteCode
	ID   string
}

// WriteInternalError is the wire's unhandled-constraint arm (the duplicate
// id on a create: the server's INSERT fails; errResult's default maps 500).
const WriteInternalError WriteCode = "internal_error"

// ---- task.create -----------------------------------------------------------

// CreateClientTask is POST /api/projects/:projectId/tasks (module.ts:110):
// getOwnedProject (user-scoped + LIVE — trashed is not found), the duplicate
// id's 500 parity, the INSERT (completed_at NULL at birth — the server's
// INSERT never sets it), NO project stamp (the server's create does not
// touch projects.updated_at), then the outbox create op in the same tx.
func (s *Store) CreateClientTask(ctx context.Context, userID, projectID string, body ClientTaskCreateBody, mintID func() string, now string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback() // no-op after a successful Commit

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return ClientWriteResult{}, err
	} else if !ok {
		return ClientWriteResult{OK: false, Code: WriteNotFound}, nil
	}

	id := body.ID
	if id == "" {
		id = mintID()
	}
	// The duplicate-id parity arm: the server's plain INSERT fails on the
	// tasks PK and the wire answers 500 internal_error (captured live — the
	// route has no replay). Same request, same answer.
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM tasks WHERE id = ?`, id).Scan(&exists)
	switch {
	case err == nil:
		return ClientWriteResult{OK: false, Code: WriteInternalError}, nil
	case err != sql.ErrNoRows:
		return ClientWriteResult{}, fmt.Errorf("store: create client task dup check: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tasks (id, project_id, title, done, due_date, created_at, updated_at)
		 VALUES (?, ?, ?, 0, ?, ?, ?)`,
		id, projectID, body.Title, bindOpt(body.DueDate), now, now); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: create client task: %w", err)
	}

	payload, err := json.Marshal(clientTaskCreatePayload(body, id, projectID))
	if err != nil {
		return ClientWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "task.create", EntityID: id,
		ClientID: id, Payload: string(payload),
	}); err != nil {
		return ClientWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true, ID: id}, nil
}

// clientTaskCreatePayload is the drain body: the server's grammar (id?,
// title, due_date?) plus project_id for pathFor's parent lookup (zod
// strips the unknown key — the devtask.create precedent).
func clientTaskCreatePayload(body ClientTaskCreateBody, id, projectID string) map[string]any {
	m := map[string]any{"id": id, "project_id": projectID, "title": body.Title}
	putOpt(m, "due_date", body.DueDate)
	return m
}

// ---- task.patch ------------------------------------------------------------

// PatchClientTask is PATCH /api/tasks/:id (module.ts:131): the ownership
// JOIN pre-read (ANY project of the user — the route's subquery carries no
// deleted_at filter, so a trashed project's task patch lands, the server's
// own shape), the done arm (tasks + completed_at + the PROJECT side-stamp
// module.ts:145), the title arm (tasks only — no project stamp), the no-op
// empty body (no writes, no op), then the coalesced patch op.
func (s *Store) PatchClientTask(ctx context.Context, userID, taskID string, body ClientTaskPatchBody, now string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id, updated_at FROM tasks WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		taskID, userID).Scan(&row.ProjectID, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return ClientWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: patch client task pre-read: %w", err)
	}

	wrote := false
	if body.DoneSet {
		var completedAt any
		if body.Done == 1 {
			completedAt = now
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE tasks SET done = ?, completed_at = ?, updated_at = ? WHERE id = ? AND project_id = ?`,
			body.Done, completedAt, now, taskID, row.ProjectID); err != nil {
			return ClientWriteResult{}, fmt.Errorf("store: patch client task done: %w", err)
		}
		// module.ts:145 — the side-stamp the done arm rides.
		if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
			return ClientWriteResult{}, err
		}
		wrote = true
	}
	if body.TitleSet {
		if _, err := tx.ExecContext(ctx,
			`UPDATE tasks SET title = ?, updated_at = ? WHERE id = ? AND project_id = ?`,
			body.Title, now, taskID, row.ProjectID); err != nil {
			return ClientWriteResult{}, fmt.Errorf("store: patch client task title: %w", err)
		}
		wrote = true
	}
	if !wrote {
		// The server's empty patch: no UPDATE, no op, {ok:true}.
		if err := tx.Commit(); err != nil {
			return ClientWriteResult{}, err
		}
		return ClientWriteResult{OK: true}, nil
	}

	base := ""
	if row.UpdatedAt != nil {
		base = *row.UpdatedAt
	}
	payload, err := json.Marshal(clientTaskPatchPayload(body))
	if err != nil {
		return ClientWriteResult{}, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "task.patch", EntityID: taskID,
		Payload: string(payload), BaseUpdatedAt: base,
	}, "task", "patch")
	if err != nil {
		return ClientWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "task.patch", EntityID: taskID,
			Payload: string(payload), BaseUpdatedAt: base,
		}); err != nil {
			return ClientWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true}, nil
}

// clientTaskPatchPayload is the drain body: only the keys the request
// carried (the server's SET builders walk the present keys).
func clientTaskPatchPayload(body ClientTaskPatchBody) map[string]any {
	m := map[string]any{}
	if body.TitleSet {
		m["title"] = body.Title
	}
	if body.DoneSet {
		m["done"] = body.Done
	}
	return m
}

// ---- task.delete -----------------------------------------------------------

// DeleteClientTask is DELETE /api/tasks/:id (module.ts:155): the pre-read
// gates the removal to rows that really exist under the user's projects;
// the {ok:true} contract holds for a missing row (the htmx arms may
// re-fire). The outbox delete rides the coalesce cancel-out: a queued
// never-synced create for this id cancels the whole family and ships
// nothing (the server never saw the row).
func (s *Store) DeleteClientTask(ctx context.Context, userID, taskID string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id FROM tasks WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		taskID, userID).Scan(&row.ProjectID)
	if err == sql.ErrNoRows {
		// The server's contract: {ok:true} with no tombstone, no op.
		if err := tx.Commit(); err != nil {
			return ClientWriteResult{}, err
		}
		return ClientWriteResult{OK: true}, nil
	}
	if err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: delete client task pre-read: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, taskID); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: delete client task: %w", err)
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "task.delete", EntityID: taskID,
	}, "task", "delete")
	if err != nil {
		return ClientWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "task.delete", EntityID: taskID,
		}); err != nil {
			return ClientWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true}, nil
}

// ---- payment.create --------------------------------------------------------

// CreateClientPayment is POST /api/projects/:projectId/payments
// (module.ts:175): the INSERT carries NO created_at (the mirror's own
// 0006-verbatim DDL default stamps the interim row — the server's SQL
// default stamps the real one; the payload carries NO created_at either)
// and NO paid_at (the server's create leaves it NULL even for
// status='paid' — captured live).
func (s *Store) CreateClientPayment(ctx context.Context, userID, projectID string, body ClientPaymentCreateBody, mintID func() string, now string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return ClientWriteResult{}, err
	} else if !ok {
		return ClientWriteResult{OK: false, Code: WriteNotFound}, nil
	}

	id := body.ID
	if id == "" {
		id = mintID()
	}
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM payments WHERE id = ?`, id).Scan(&exists)
	switch {
	case err == nil:
		return ClientWriteResult{OK: false, Code: WriteInternalError}, nil
	case err != sql.ErrNoRows:
		return ClientWriteResult{}, fmt.Errorf("store: create client payment dup check: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO payments (id, project_id, label, amount, currency, status, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, projectID, body.Label, body.Amount, body.Currency, body.Status, now); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: create client payment: %w", err)
	}

	payload, err := json.Marshal(clientPaymentCreatePayload(body, id, projectID))
	if err != nil {
		return ClientWriteResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "payment.create", EntityID: id,
		ClientID: id, Payload: string(payload),
	}); err != nil {
		return ClientWriteResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true, ID: id}, nil
}

// clientPaymentCreatePayload is the drain body: the server's grammar
// (label, amount, currency?, status? — the zod defaults applied by the
// parser) plus the pathFor parent.
func clientPaymentCreatePayload(body ClientPaymentCreateBody, id, projectID string) map[string]any {
	return map[string]any{
		"id": id, "project_id": projectID, "label": body.Label,
		"amount": body.Amount, "currency": body.Currency, "status": body.Status,
	}
}

// ---- payment.patch ---------------------------------------------------------

// PatchClientPayment is PATCH /api/payments/:id (module.ts:194): the status
// arm only — status, paid_at (paid → now, else NULL), updated_at, plus the
// PROJECT side-stamp (module.ts:207). The no-op body (no status key) is
// the server's {ok:true} with no writes.
func (s *Store) PatchClientPayment(ctx context.Context, userID, paymentID string, body ClientPaymentPatchBody, now string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id, updated_at FROM payments WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		paymentID, userID).Scan(&row.ProjectID, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return ClientWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: patch client payment pre-read: %w", err)
	}

	if !body.StatusSet {
		if err := tx.Commit(); err != nil {
			return ClientWriteResult{}, err
		}
		return ClientWriteResult{OK: true}, nil
	}
	var paidAt any
	if body.Status == "paid" {
		paidAt = now
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE payments SET status = ?, paid_at = ?, updated_at = ? WHERE id = ? AND project_id = ?`,
		body.Status, paidAt, now, paymentID, row.ProjectID); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: patch client payment: %w", err)
	}
	// module.ts:207 — the status arm's project side-stamp.
	if err := touchProjectTx(ctx, tx, row.ProjectID, now); err != nil {
		return ClientWriteResult{}, err
	}

	base := ""
	if row.UpdatedAt != nil {
		base = *row.UpdatedAt
	}
	payload, err := json.Marshal(clientPaymentPatchPayload(body))
	if err != nil {
		return ClientWriteResult{}, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "payment.patch", EntityID: paymentID,
		Payload: string(payload), BaseUpdatedAt: base,
	}, "payment", "patch")
	if err != nil {
		return ClientWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "payment.patch", EntityID: paymentID,
			Payload: string(payload), BaseUpdatedAt: base,
		}); err != nil {
			return ClientWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true}, nil
}

func clientPaymentPatchPayload(body ClientPaymentPatchBody) map[string]any {
	m := map[string]any{}
	if body.StatusSet {
		m["status"] = body.Status
	}
	return m
}

// ---- payment.delete --------------------------------------------------------

// DeleteClientPayment is DELETE /api/payments/:id (module.ts:216) — the
// tasks twin: the pre-read gates the removal, the {ok:true} contract holds
// for a missing row, the coalesce cancel-out owns the never-synced case.
func (s *Store) DeleteClientPayment(ctx context.Context, userID, paymentID string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ProjectID string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT project_id FROM payments WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		paymentID, userID).Scan(&row.ProjectID)
	if err == sql.ErrNoRows {
		if err := tx.Commit(); err != nil {
			return ClientWriteResult{}, err
		}
		return ClientWriteResult{OK: true}, nil
	}
	if err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: delete client payment pre-read: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM payments WHERE id = ?`, paymentID); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: delete client payment: %w", err)
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "payment.delete", EntityID: paymentID,
	}, "payment", "delete")
	if err != nil {
		return ClientWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "DELETE", Entity: "payment.delete", EntityID: paymentID,
		}); err != nil {
			return ClientWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true}, nil
}

// ---- the reminders toggle (the project.patch family) ----------------------

// SetClientReminders is POST /api/projects/:projectId/reminders
// (module.ts:234): the route's own pre-read (id + user_id — NO deleted_at
// filter: a trashed project's toggle lands, the server's own shape), the
// row UPDATE (reminders_enabled + updated_at), then the outbox op riding
// the EXISTING project.patch family (payload {reminders_enabled} — the
// drain ships PATCH /api/projects/:id, the server's updateProjectSchema
// accepts the key; NEVER a new op kind, watch-out (e)).
func (s *Store) SetClientReminders(ctx context.Context, userID, projectID string, enabled int64, now string) (ClientWriteResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientWriteResult{}, err
	}
	defer tx.Rollback()

	var row struct {
		ID        string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT id, updated_at FROM projects WHERE id = ? AND user_id = ?`,
		projectID, userID).Scan(&row.ID, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return ClientWriteResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: reminders pre-read: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET reminders_enabled = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		enabled, now, row.ID, userID); err != nil {
		return ClientWriteResult{}, fmt.Errorf("store: reminders update: %w", err)
	}

	base := ""
	if row.UpdatedAt != nil {
		base = *row.UpdatedAt
	}
	payload, err := json.Marshal(map[string]any{"reminders_enabled": enabled})
	if err != nil {
		return ClientWriteResult{}, err
	}
	canceled, err := coalesceTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "project.patch", EntityID: row.ID,
		Payload: string(payload), BaseUpdatedAt: base,
	}, "project", "patch")
	if err != nil {
		return ClientWriteResult{}, err
	}
	if !canceled {
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "PATCH", Entity: "project.patch", EntityID: row.ID,
			Payload: string(payload), BaseUpdatedAt: base,
		}); err != nil {
			return ClientWriteResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return ClientWriteResult{}, err
	}
	return ClientWriteResult{OK: true}, nil
}
