package store

// write_devtask.go — the S16 Lane B dev-task write cores (spec §8.3): ONE
// SQLite transaction per mutation — guards, mirror apply, outbox enqueue —
// each a port of the server's own core (src/routes/devboard/tasks.ts at the
// SYNC_REF pin; the route file maps the cores onto the errJson shapes, and
// internal/localapi's handlers do the same here):
//
//      CreateDevTask      createDevTaskCore (tasks.ts:132)  POST /api/projects/:id/devtasks
//      PatchDevTask       updateDevTaskCore (tasks.ts:193)  PATCH /api/devtasks/:id
//      DeleteDevTask      the DELETE route (tasks.ts:332)   DELETE /api/devtasks/:id
//      ReorderDevTasks    the reorder route (tasks.ts:275)  POST …/devtasks/reorder
//      ArchiveDone        archive-done (tasks.ts:363)       POST …/devtasks/archive-done
//      ClearDone          clear-done (tasks.ts:439)         POST …/devtasks/clear-done
//      AddTaskTag         the link route (tasks.ts:483)    POST /api/devtasks/:id/tags
//      RemoveTaskTag      the unlink route (tasks.ts:514)  DELETE …/tags/:tagId
//      AddTaskDep         deps add (tasks.ts:556)          POST /api/devtasks/:id/deps
//      RemoveTaskDep      deps remove (tasks.ts:607)       DELETE …/deps/:blockerId
//
// The outbox ops ride the S13 route table (sync/pathFor) verbatim; the
// coalescing rules run in the same transaction (coalesceTx) so the mirror
// and the queue can never disagree. logHistory/journalWebAction are
// server-side only (write_helpers.go's header note).

import (
        "context"
        "database/sql"
        "encoding/json"
        "fmt"
        "strings"
)

// OptField is a tri-state optional field: Present distinguishes an absent
// key from an explicit null (the PATCH grammar's real distinction —
// sprint_id null means "no sprint", absent means "the defaulting arm").
type OptField struct {
        Present bool
        IsNull  bool // an explicit null (only meaningful when Present)
        Value   string
}

// OptInt is the integer arm of OptField (sort_order).
type OptInt struct {
        Present bool
        Value   int64
}

// DevTaskCreateBody is createDevTaskSchema's validated shape (schemas.ts:26).
type DevTaskCreateBody struct {
        ID         string // the client-supplied id; "" = the core mints one
        Title      string
        Status     string // "" = absent (the server defaults 'idea')
        Priority   string // "" = absent (the server defaults 'medium')
        CategoryID OptField
        SprintID   OptField
        StartAt    OptField
        EndAt      OptField
        DueAt      OptField
        Tags       []string // nil = absent
}

// DevTaskPatchBody is updateDevTaskSchema's validated shape (schemas.ts:50).
type DevTaskPatchBody struct {
        Title      string // "" = absent (a present-empty is impossible post-zod)
        Status     string
        Priority   string
        CategoryID OptField
        SprintID   OptField
        SortOrder  OptInt
        StartAt    OptField
        EndAt      OptField
        DueAt      OptField
        DueOrigin  OptField // the S245 ride-along (honored only on null→value)
        Tags       []string
}

// TaskTagJoinRow is the flat join row the responses carry (TaskTagJoin).
type TaskTagJoinRow = TaskTagJoin

// CreateDevTaskResult mirrors DevTaskCreateResult: OK with the id + the
// task's tag set, Duplicate for the idempotent replay (the same 200 shape),
// or the error code the route maps.
type CreateDevTaskResult struct {
        OK        bool
        Code      WriteCode
        ID        string
        Tags      []TaskTagJoin
        Duplicate bool
}

// PatchDevTaskResult mirrors DevTaskUpdateResult (Tags is nil when the body
// carried no tags array — the response then omits the key entirely, exactly
// as `{ok:true, tags: undefined}` serializes away).
type PatchDevTaskResult struct {
        OK      bool
        Code    WriteCode
        Tags    []TaskTagJoin
        TagsSet bool
}

// WriteCode is the core's error arm — the local twin of the route's errJson
// mapping (the handler owns the status; the codes are the server's own).
type WriteCode string

const (
        WriteOK              WriteCode = ""
        WriteInvalidInput    WriteCode = "invalid_input"
        WriteNotFound        WriteCode = "not_found"
        WriteSprintCompleted WriteCode = "sprint_completed" // 400 (the devtask route's explicit status)
        WriteIDConflict      WriteCode = "id_conflict"      // 409
        WriteDuplicateTag    WriteCode = "duplicate_tag"    // 409
        WriteTagInUse        WriteCode = "tag_in_use"       // 409
        WriteCycle           WriteCode = "cycle"            // 409 (the deps route's explicit status)

        // The S17 families' codes (the server's STATUS_BY_CODE map at the pin).
        WriteAlreadyStarted       WriteCode = "already_started"         // 400
        WriteDuplicate            WriteCode = "duplicate"              // 409 (sprint/strategy/category names)
        WriteDraftExists          WriteCode = "draft_exists"           // 409
        WriteSprintActiveExists   WriteCode = "sprint_active_exists"   // 409
        WriteSprintActive         WriteCode = "sprint_active"          // 409
        WriteSprintCompletedRoute WriteCode = "sprint_completed_route" // 400 (the sprint DELETE route's own status — errResult maps it to sprint_completed)
        WriteStrategyCompleted    WriteCode = "strategy_completed"     // 409
        WriteStrategyActiveSprint WriteCode = "strategy_active_sprint" // 409
        WriteTaskNotFound         WriteCode = "task_not_found"         // 404 (the screenshot pin)
        WriteFolderNotFound       WriteCode = "folder_not_found"       // 404 (the project patch)
        WriteProjectNotFound      WriteCode = "project_not_found"      // 400 (STATUS_BY_CODE — the S22 quick-notes attach guard)
        WriteParentNotFound       WriteCode = "parent_not_found"        // 400 (STATUS_BY_CODE — the S23 vault folder guards)
        WriteShotNotFound         WriteCode = "shot_not_found"         // 404 (the cover guard)
        WriteAlreadyArchived      WriteCode = "already_archived"       // 409

        // The S20 sadhana family's codes (the server's own STATUS_BY_CODE map).
        WriteInvalidName WriteCode = "invalid_name" // 400 (the quadrant rename's empty heading)
)

// CreateDevTask is createDevTaskCore verbatim (tasks.ts:132): the replay
// check BEFORE the guards, the category/sprint guards, the draft-then-open
// sprint defaulting, the INSERT columns, the label link ride-along, the
// project stamp — then the outbox create op in the SAME transaction.
func (s *Store) CreateDevTask(ctx context.Context, userID, projectID string, body DevTaskCreateBody, mintID, mintTag func() string, now string) (CreateDevTaskResult, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return CreateDevTaskResult{}, err
        }
        defer tx.Rollback() // no-op after a successful Commit

        // getOwnedProject (the route's first guard): user-scoped + live —
        // unknown, foreign and trashed projects are all simply not found.
        if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
                return CreateDevTaskResult{}, err
        } else if !ok {
                return CreateDevTaskResult{OK: false, Code: WriteNotFound}, nil
        }

        // S05 §8.2.2: the replay check runs BEFORE the guards (a replay answers
        // the original success). The server's idempotencyVerdict against the
        // mirror's own rows: mine → the same result (the live tag set re-read);
        // another user's id → the ownership refusal.
        if body.ID != "" {
                var owner string
                err := tx.QueryRowContext(ctx,
                        `SELECT p.user_id FROM dev_tasks t JOIN projects p ON p.id = t.project_id WHERE t.id = ?`,
                        body.ID).Scan(&owner)
                switch {
                case err == nil:
                        if owner != userID {
                                return CreateDevTaskResult{OK: false, Code: WriteIDConflict}, nil
                        }
                        tags, err := taskTagJoinsTx(ctx, tx, body.ID)
                        if err != nil {
                                return CreateDevTaskResult{}, err
                        }
                        return CreateDevTaskResult{OK: true, ID: body.ID, Tags: tags, Duplicate: true}, nil
                case err != sql.ErrNoRows:
                        return CreateDevTaskResult{}, fmt.Errorf("store: create devtask replay: %w", err)
                }
        }

        // The category must be a LIVE global category ENABLED on this project.
        if body.CategoryID.Present && !body.CategoryID.IsNull && body.CategoryID.Value != "" {
                ok, err := categoryEnabledOnProjectTx(ctx, tx, projectID, body.CategoryID.Value)
                if err != nil {
                        return CreateDevTaskResult{}, err
                }
                if !ok {
                        return CreateDevTaskResult{OK: false, Code: WriteInvalidInput}, nil
                }
        }
        // The sprint guard: owned + not completed (history is not assignable).
        if body.SprintID.Present && !body.SprintID.IsNull && body.SprintID.Value != "" {
                target, ok, err := ownedSprintTx(ctx, tx, userID, body.SprintID.Value)
                if err != nil {
                        return CreateDevTaskResult{}, err
                }
                if !ok {
                        return CreateDevTaskResult{OK: false, Code: WriteInvalidInput}, nil
                }
                if sprintStatusOfRow(target.Status, target.IsDraft, target.EndedAt) == "completed" {
                        return CreateDevTaskResult{OK: false, Code: WriteSprintCompleted}, nil
                }
        }

        // "Everything happens inside the active sprint": with no sprint_id key
        // at all, land the task in the project's DRAFT sprint, else its open
        // started sprint if one exists (at most one can be open).
        sprintID := bindOpt(body.SprintID)
        if !body.SprintID.Present {
                var preferred string
                err := tx.QueryRowContext(ctx,
                        `SELECT id FROM sprints WHERE project_id = ? AND is_draft = 1 ORDER BY created_at DESC LIMIT 1`,
                        projectID).Scan(&preferred)
                switch {
                case err == nil:
                        sprintID = &preferred
                case err == sql.ErrNoRows:
                        var open string
                        err = tx.QueryRowContext(ctx,
                                `SELECT id FROM sprints WHERE project_id = ? AND ended_at IS NULL AND is_draft = 0 ORDER BY started_at DESC LIMIT 1`,
                                projectID).Scan(&open)
                        if err == nil {
                                sprintID = &open
                        } else if err != sql.ErrNoRows {
                                return CreateDevTaskResult{}, fmt.Errorf("store: create devtask sprint default: %w", err)
                        }
                default:
                        return CreateDevTaskResult{}, fmt.Errorf("store: create devtask draft look: %w", err)
                }
        }

        id := body.ID
        if id == "" {
                id = mintID()
        }
        status := body.Status
        if status == "" {
                status = "idea"
        }
        priority := body.Priority
        if priority == "" {
                priority = "medium"
        }
        var doneAt any
        if status == "done" {
                doneAt = now
        }
        var dueOrigin any
        if body.DueAt.Present && !body.DueAt.IsNull {
                dueOrigin = now
        }
        if _, err := tx.ExecContext(ctx,
                `INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order, created_at, done_at, start_at, end_at, updated_at, due_at, due_origin_at)
                 VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?)`,
                id, projectID, body.Title, status, priority, bindOpt(body.CategoryID), sprintID,
                now, doneAt, bindOpt(body.StartAt), bindOpt(body.EndAt), now, bindOpt(body.DueAt), dueOrigin); err != nil {
                return CreateDevTaskResult{}, fmt.Errorf("store: create devtask insert: %w", err)
        }

        // Labels ride the create (find-or-create + link, one round-trip).
        var linked []TaskTagJoin
        if body.Tags != nil {
                if linked, err = setTaskTagsTx(ctx, tx, userID, id, body.Tags, mintTag, now); err != nil {
                        return CreateDevTaskResult{}, err
                }
        }
        if linked == nil {
                linked = []TaskTagJoin{}
        }
        if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
                return CreateDevTaskResult{}, err
        }

        // The outbox create (the payload is the validated body + the id — the
        // server re-runs its own defaults; the coalescing create rule needs the
        // id inside the payload, and pathFor reads the project_id).
        payload, err := json.Marshal(devTaskCreatePayload(body, id, projectID))
        if err != nil {
                return CreateDevTaskResult{}, err
        }
        if err := insertOutboxTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.create", EntityID: id, ClientID: id,
                Payload: string(payload), BaseUpdatedAt: "",
        }); err != nil {
                return CreateDevTaskResult{}, err
        }
        if err := tx.Commit(); err != nil {
                return CreateDevTaskResult{}, err
        }
        return CreateDevTaskResult{OK: true, ID: id, Tags: linked}, nil
}

// devTaskCreatePayload rebuilds the request body the drain ships: the id,
// the project_id (pathFor's parent), and the validated fields — the
// absent/null/value distinction round-trips exactly (zod's grammar).
func devTaskCreatePayload(body DevTaskCreateBody, id, projectID string) map[string]any {
        m := map[string]any{"id": id, "project_id": projectID, "title": body.Title}
        if body.Status != "" {
                m["status"] = body.Status
        }
        if body.Priority != "" {
                m["priority"] = body.Priority
        }
        putOpt(m, "category_id", body.CategoryID)
        putOpt(m, "sprint_id", body.SprintID)
        putOpt(m, "start_at", body.StartAt)
        putOpt(m, "end_at", body.EndAt)
        putOpt(m, "due_at", body.DueAt)
        if body.Tags != nil {
                m["tags"] = body.Tags
        }
        return m
}

func putOpt(m map[string]any, key string, f OptField) {
        if !f.Present {
                return
        }
        if f.IsNull {
                m[key] = nil
                return
        }
        m[key] = f.Value
}

func bindOpt(f OptField) any {
        if !f.Present || f.IsNull {
                return nil
        }
        return f.Value
}

// PatchDevTask is updateDevTaskCore verbatim (tasks.ts:193): the category +
// sprint guards (re-asserting the CURRENT sprint stays legal), the
// SET-builder with the done_at enter/leave rule and the due_at origin rules,
// the re-scoped UPDATE, the replace-set labels, the project stamp — then the
// outbox patch op (base = the task's PRE-patch updated_at) in the same
// transaction.
func (s *Store) PatchDevTask(ctx context.Context, userID, taskID string, body DevTaskPatchBody, mintTag func() string, now string) (PatchDevTaskResult, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return PatchDevTaskResult{}, err
        }
        defer tx.Rollback()

        task, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID)
        if err != nil {
                return PatchDevTaskResult{}, err
        }
        if !ok {
                return PatchDevTaskResult{OK: false, Code: WriteNotFound}, nil
        }

        if body.CategoryID.Present && !body.CategoryID.IsNull && body.CategoryID.Value != "" {
                enabled, err := categoryEnabledOnProjectTx(ctx, tx, task.ProjectID, body.CategoryID.Value)
                if err != nil {
                        return PatchDevTaskResult{}, err
                }
                if !enabled {
                        return PatchDevTaskResult{OK: false, Code: WriteInvalidInput}, nil
                }
        }
        // The completed-sprint guard on RE-ASSIGNMENT: moving to a completed
        // sprint is rejected; re-asserting the task's CURRENT sprint (the Edit
        // modal resends every field verbatim) stays legal, as does an explicit
        // null and any planned/active/paused target.
        if body.SprintID.Present && !body.SprintID.IsNull && body.SprintID.Value != "" {
                target, ok, err := ownedSprintTx(ctx, tx, userID, body.SprintID.Value)
                if err != nil {
                        return PatchDevTaskResult{}, err
                }
                if !ok {
                        return PatchDevTaskResult{OK: false, Code: WriteInvalidInput}, nil
                }
                current := ""
                if task.SprintID != nil {
                        current = *task.SprintID
                }
                if target.ID != current && sprintStatusOfRow(target.Status, target.IsDraft, target.EndedAt) == "completed" {
                        return PatchDevTaskResult{OK: false, Code: WriteSprintCompleted}, nil
                }
        }

        // The generic SET-builder (tags/due_at pull out BEFORE it — they are
        // never plain columns; due_origin_at rides the deadline rules).
        var sets []string
        var args []any
        push := func(col string, val any) {
                sets = append(sets, col+" = ?")
                args = append(args, val)
        }
        if body.Title != "" {
                push("title", body.Title)
        }
        if body.Status != "" {
                push("status", body.Status)
        }
        if body.Priority != "" {
                push("priority", body.Priority)
        }
        if body.CategoryID.Present {
                push("category_id", bindOpt(body.CategoryID))
        }
        if body.SprintID.Present {
                push("sprint_id", bindOpt(body.SprintID))
        }
        if body.SortOrder.Present {
                push("sort_order", body.SortOrder.Value)
        }
        if body.StartAt.Present {
                push("start_at", bindOpt(body.StartAt))
        }
        if body.EndAt.Present {
                push("end_at", bindOpt(body.EndAt))
        }
        // The done_at enter/leave rule (the user's timeline model).
        if body.Status != "" && body.Status != task.Status {
                if body.Status == "done" && task.DoneAt == nil {
                        push("done_at", now)
                } else if body.Status != "done" && task.DoneAt != nil {
                        push("done_at", nil)
                }
        }
        // The deadline origin rules: null→value stamps the origin (the first
        // assignment — honoring the S245 ride-along when sent); value→different
        // PRESERVES the origin; value→null CLEARS both.
        if body.DueAt.Present {
                push("due_at", bindOpt(body.DueAt))
                if body.DueAt.IsNull {
                        push("due_origin_at", nil)
                } else if task.DueAt == nil {
                        origin := now
                        if body.DueOrigin.Present && !body.DueOrigin.IsNull {
                                origin = body.DueOrigin.Value
                        }
                        push("due_origin_at", origin)
                }
        }

        // The no-op arm: no columns, no tags → {ok:true} (no tags key).
        if len(sets) == 0 && body.Tags == nil {
                if err := tx.Commit(); err != nil {
                        return PatchDevTaskResult{}, err
                }
                return PatchDevTaskResult{OK: true}, nil
        }

        if len(sets) > 0 {
                // The task's own stamp (0061) + the mirror-only effective triple
                // NULLs (decision 57 — a moved row's inputs moved; the read side
                // re-derives).
                push("updated_at", now)
                push("effective_due_at", nil)
                push("effective_due_source", nil)
                push("effective_due_origin_at", nil)
                args = append(args, taskID, userID)
                if _, err := tx.ExecContext(ctx,
                        `UPDATE dev_tasks SET `+strings.Join(sets, ", ")+
                                ` WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`, args...); err != nil {
                        return PatchDevTaskResult{}, fmt.Errorf("store: patch devtask update: %w", err)
                }
        }

        // Labels ride the PATCH (replace-set); the response carries the FINAL
        // set (with server-assigned palette colors).
        var applied []TaskTagJoin
        if body.Tags != nil {
                if applied, err = setTaskTagsTx(ctx, tx, userID, taskID, body.Tags, mintTag, now); err != nil {
                        return PatchDevTaskResult{}, err
                }
        }
        if err := touchProjectTx(ctx, tx, task.ProjectID, now); err != nil {
                return PatchDevTaskResult{}, err
        }

        // The outbox patch: base = the row's PRE-patch updated_at (the rebase
        // rule's comparison point), payload = the body as the island sent it.
        base := ""
        if task.UpdatedAt != nil {
                base = *task.UpdatedAt
        }
        payload, err := json.Marshal(devTaskPatchPayload(body))
        if err != nil {
                return PatchDevTaskResult{}, err
        }
        canceled, err := coalesceTx(ctx, tx, OutboxOp{
                Op: "PATCH", Entity: "devtask.patch", EntityID: taskID,
                Payload: string(payload), BaseUpdatedAt: base,
        }, "devtask", "patch")
        if err != nil {
                return PatchDevTaskResult{}, err
        }
        if !canceled {
                if err := insertOutboxTx(ctx, tx, OutboxOp{
                        Op: "PATCH", Entity: "devtask.patch", EntityID: taskID,
                        Payload: string(payload), BaseUpdatedAt: base,
                }); err != nil {
                        return PatchDevTaskResult{}, err
                }
        }
        if err := tx.Commit(); err != nil {
                return PatchDevTaskResult{}, err
        }
        return PatchDevTaskResult{OK: true, Tags: applied, TagsSet: body.Tags != nil}, nil
}

func devTaskPatchPayload(body DevTaskPatchBody) map[string]any {
        m := map[string]any{}
        if body.Title != "" {
                m["title"] = body.Title
        }
        if body.Status != "" {
                m["status"] = body.Status
        }
        if body.Priority != "" {
                m["priority"] = body.Priority
        }
        putOpt(m, "category_id", body.CategoryID)
        putOpt(m, "sprint_id", body.SprintID)
        if body.SortOrder.Present {
                m["sort_order"] = body.SortOrder.Value
        }
        putOpt(m, "start_at", body.StartAt)
        putOpt(m, "end_at", body.EndAt)
        putOpt(m, "due_at", body.DueAt)
        putOpt(m, "due_origin_at", body.DueOrigin)
        if body.Tags != nil {
                m["tags"] = body.Tags
        }
        return m
}

// DeleteDevTask is the DELETE route (tasks.ts:332): the hard delete with
// the link cascade + the usage recount — plus the S16 write path's own
// cancelation: the task's queued sub-ops (tag/dep links) are mooted in the
// same transaction (the S13 note the write path owns), and the §8.3
// create→delete cancel decides whether a delete op is even needed.
func (s *Store) DeleteDevTask(ctx context.Context, userID, taskID string, now string) (WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return WriteOK, err
        }
        defer tx.Rollback()

        task, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID)
        if err != nil {
                return WriteOK, err
        }
        if !ok {
                return WriteNotFound, nil
        }

        // The linked tags' usage must follow the cascade (B2: no ghosts).
        var linked []string
        rows, err := tx.QueryContext(ctx, `SELECT tag_id FROM dev_task_tags WHERE task_id = ?`, taskID)
        if err != nil {
                return WriteOK, fmt.Errorf("store: delete devtask links: %w", err)
        }
        for rows.Next() {
                var id string
                if err := rows.Scan(&id); err != nil {
                        rows.Close()
                        return WriteOK, err
                }
                linked = append(linked, id)
        }
        rows.Close()

        // The S16 sub-op cancelation (outbox_v2.go's cancelDevTaskSubOps) —
        // before the family cancel (disjoint ids, either order is safe).
        if err := cancelDevTaskSubOps(ctx, tx, taskID); err != nil {
                return WriteOK, err
        }

        if _, err := tx.ExecContext(ctx, `DELETE FROM dev_tasks WHERE id = ?`, taskID); err != nil {
                return WriteOK, fmt.Errorf("store: delete devtask: %w", err)
        }
        if _, err := tx.ExecContext(ctx, `DELETE FROM dev_task_tags WHERE task_id = ?`, taskID); err != nil {
                return WriteOK, fmt.Errorf("store: delete devtask tag links: %w", err)
        }
        if err := refreshTagUsageTx(ctx, tx, linked); err != nil {
                return WriteOK, err
        }
        if err := touchProjectTx(ctx, tx, task.ProjectID, now); err != nil {
                return WriteOK, err
        }

        // The family cancel decides the op's fate (create→delete cancels out).
        canceled, err := coalesceTx(ctx, tx, OutboxOp{
                Op: "DELETE", Entity: "devtask.delete", EntityID: taskID,
        }, "devtask", "delete")
        if err != nil {
                return WriteOK, err
        }
        if !canceled {
                base := ""
                if task.UpdatedAt != nil {
                        base = *task.UpdatedAt
                }
                if err := insertOutboxTx(ctx, tx, OutboxOp{
                        Op: "DELETE", Entity: "devtask.delete", EntityID: taskID, BaseUpdatedAt: base,
                }); err != nil {
                        return WriteOK, err
                }
        }
        if err := tx.Commit(); err != nil {
                return WriteOK, err
        }
        return WriteOK, nil
}

// ReorderDevTasks is the reorder route (tasks.ts:275): the full affected
// list restated — sort_order = the array index + the S255 stamp on every
// moved row (a reorder that stamped nothing would let a conditional poll
// 304 past the new order).
func (s *Store) ReorderDevTasks(ctx context.Context, userID, projectID string, ids []string, now string) (WriteCode, error) {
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
                        `UPDATE dev_tasks SET sort_order = ?, updated_at = ? WHERE id = ? AND project_id = ?`,
                        i, now, id, projectID); err != nil {
                        return WriteOK, fmt.Errorf("store: reorder devtask: %w", err)
                }
        }
        payload, err := json.Marshal(map[string]any{"ids": ids})
        if err != nil {
                return WriteOK, err
        }
        canceled, err := coalesceTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.reorder", EntityID: projectID, Payload: string(payload),
        }, "devtask", "reorder")
        if err != nil {
                return WriteOK, err
        }
        if !canceled {
                if err := insertOutboxTx(ctx, tx, OutboxOp{
                        Op: "POST", Entity: "devtask.reorder", EntityID: projectID, Payload: string(payload),
                }); err != nil {
                        return WriteOK, err
                }
        }
        return WriteOK, tx.Commit()
}

// archiveDoneTask is the archive-done row shape (the done tasks the sweep moves).
type archiveDoneTask struct {
        ID         string
        Title      string
        Priority   string
        CategoryID *string
        SprintID   *string
        DoneAt     *string
        CreatedAt  string
}

// ArchiveDoneDevTasks is the archive-done route (tasks.ts:363): the done
// tasks MOVE to project_archives with their LABEL SNAPSHOTS (names +
// colors, JSON — restore relinks by name) in ONE transaction, the tag usage
// recounted, the project stamped — the outbox op carries the move.
func (s *Store) ArchiveDoneDevTasks(ctx context.Context, userID, projectID, now string) (int, WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return 0, WriteOK, err
        }
        defer tx.Rollback()

        if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
                return 0, WriteOK, err
        } else if !ok {
                return 0, WriteNotFound, nil
        }

        tasks, err := func() ([]archiveDoneTask, error) {
                rows, err := tx.QueryContext(ctx,
                        `SELECT id, title, priority, category_id, sprint_id, done_at, created_at FROM dev_tasks WHERE project_id = ? AND status = 'done'`,
                        projectID)
                if err != nil {
                        return nil, err
                }
                defer rows.Close()
                var out []archiveDoneTask
                for rows.Next() {
                        var t archiveDoneTask
                        if err := rows.Scan(&t.ID, &t.Title, &t.Priority, &t.CategoryID, &t.SprintID, &t.DoneAt, &t.CreatedAt); err != nil {
                                return nil, err
                        }
                        out = append(out, t)
                }
                return out, rows.Err()
        }()
        if err != nil {
                return 0, WriteOK, fmt.Errorf("store: archive-done read: %w", err)
        }
        if len(tasks) == 0 {
                return 0, WriteOK, tx.Commit() // the server's no-op arm: {ok:true, archived:0}
        }

        // The link read, SQL-side filtered by the same done predicate (the
        // server's grammar), folded Set-keyed per task.
        links, err := func() (map[string][]TaskTagJoin, error) {
                rows, err := tx.QueryContext(ctx,
                        `SELECT tt.task_id, tg.id, tg.name, tg.color FROM dev_task_tags tt
                         JOIN dev_tasks t ON t.id = tt.task_id JOIN tags tg ON tg.id = tt.tag_id
                         WHERE t.project_id = ? AND t.status = 'done' ORDER BY tg.name`, projectID)
                if err != nil {
                        return nil, err
                }
                defer rows.Close()
                out := map[string][]TaskTagJoin{}
                for rows.Next() {
                        var j TaskTagJoin
                        if err := rows.Scan(&j.TaskID, &j.ID, &j.Name, &j.Color); err != nil {
                                return nil, err
                        }
                        out[j.TaskID] = append(out[j.TaskID], j)
                }
                return out, rows.Err()
        }()
        if err != nil {
                return 0, WriteOK, fmt.Errorf("store: archive-done links: %w", err)
        }

        touched := map[string]bool{}
        for _, task := range tasks {
                snapshot := links[task.ID]
                if snapshot == nil {
                        snapshot = []TaskTagJoin{}
                }
                b, err := json.Marshal(snapshot)
                if err != nil {
                        return 0, WriteOK, err
                }
                if _, err := tx.ExecContext(ctx,
                        `INSERT INTO project_archives (id, project_id, title, status, priority, category_id, sprint_id, done_at, original_created_at, archived_at, tags)
                         VALUES (?, ?, ?, 'done', ?, ?, ?, ?, ?, ?, ?)`,
                        task.ID, projectID, task.Title, task.Priority, task.CategoryID, task.SprintID,
                        task.DoneAt, task.CreatedAt, now, string(b)); err != nil {
                        return 0, WriteOK, fmt.Errorf("store: archive-done insert: %w", err)
                }
                for _, j := range snapshot {
                        touched[j.ID] = true
                }
                // The moved task's queued sub-ops are moot (the same cancel the
                // single delete runs — the task leaves the board).
                if err := cancelDevTaskSubOps(ctx, tx, task.ID); err != nil {
                        return 0, WriteOK, err
                }
        }
        for i := 0; i < len(tasks); i += 99 {
                part := tasks[i:]
                if len(part) > 99 {
                        part = part[:99]
                }
                marks := make([]string, len(part))
                args := make([]any, 0, len(part))
                for j, t := range part {
                        marks[j] = "?"
                        args = append(args, t.ID)
                }
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM dev_tasks WHERE id IN (`+strings.Join(marks, ",")+`)`, args...); err != nil {
                        return 0, WriteOK, fmt.Errorf("store: archive-done delete: %w", err)
                }
        }
        var touchedIDs []string
        for id := range touched {
                touchedIDs = append(touchedIDs, id)
        }
        if err := refreshTagUsageTx(ctx, tx, touchedIDs); err != nil {
                return 0, WriteOK, err
        }
        if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
                return 0, WriteOK, err
        }

        canceled, err := coalesceTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.archive-done", EntityID: projectID,
        }, "devtask", "archive-done")
        if err != nil {
                return 0, WriteOK, err
        }
        if !canceled {
                if err := insertOutboxTx(ctx, tx, OutboxOp{
                        Op: "POST", Entity: "devtask.archive-done", EntityID: projectID,
                }); err != nil {
                        return 0, WriteOK, err
                }
        }
        if err := tx.Commit(); err != nil {
                return 0, WriteOK, err
        }
        return len(tasks), WriteOK, nil
}

// ClearDoneDevTasks is clear-done (tasks.ts:439): the destructive twin —
// nothing snapshotted, nothing restorable — with the same cancel discipline
// for the cleared tasks' queued sub-ops.
func (s *Store) ClearDoneDevTasks(ctx context.Context, userID, projectID, now string) (int, WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return 0, WriteOK, err
        }
        defer tx.Rollback()

        if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
                return 0, WriteOK, err
        } else if !ok {
                return 0, WriteNotFound, nil
        }

        var ids []string
        var linkedTags []string
        if err := func() error {
                rows, err := tx.QueryContext(ctx, `SELECT id FROM dev_tasks WHERE project_id = ? AND status = 'done'`, projectID)
                if err != nil {
                        return err
                }
                for rows.Next() {
                        var id string
                        if err := rows.Scan(&id); err != nil {
                                rows.Close()
                                return err
                        }
                        ids = append(ids, id)
                }
                rows.Close()
                rows, err = tx.QueryContext(ctx,
                        `SELECT DISTINCT tt.tag_id FROM dev_task_tags tt JOIN dev_tasks t ON t.id = tt.task_id
                         WHERE t.project_id = ? AND t.status = 'done'`, projectID)
                if err != nil {
                        return err
                }
                for rows.Next() {
                        var id string
                        if err := rows.Scan(&id); err != nil {
                                rows.Close()
                                return err
                        }
                        linkedTags = append(linkedTags, id)
                }
                return rows.Err()
        }(); err != nil {
                return 0, WriteOK, fmt.Errorf("store: clear-done read: %w", err)
        }
        if len(ids) == 0 {
                return 0, WriteOK, tx.Commit() // {ok:true, deleted:0}
        }
        for _, id := range ids {
                if err := cancelDevTaskSubOps(ctx, tx, id); err != nil {
                        return 0, WriteOK, err
                }
        }
        for i := 0; i < len(ids); i += 99 {
                part := ids[i:]
                if len(part) > 99 {
                        part = part[:99]
                }
                marks := make([]string, len(part))
                args := make([]any, 0, len(part))
                for j, id := range part {
                        marks[j] = "?"
                        args = append(args, id)
                }
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM dev_tasks WHERE id IN (`+strings.Join(marks, ",")+`)`, args...); err != nil {
                        return 0, WriteOK, fmt.Errorf("store: clear-done delete: %w", err)
                }
        }
        if err := refreshTagUsageTx(ctx, tx, linkedTags); err != nil {
                return 0, WriteOK, err
        }
        if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
                return 0, WriteOK, err
        }
        canceled, err := coalesceTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.clear-done", EntityID: projectID,
        }, "devtask", "clear-done")
        if err != nil {
                return 0, WriteOK, err
        }
        if !canceled {
                if err := insertOutboxTx(ctx, tx, OutboxOp{
                        Op: "POST", Entity: "devtask.clear-done", EntityID: projectID,
                }); err != nil {
                        return 0, WriteOK, err
                }
        }
        if err := tx.Commit(); err != nil {
                return 0, WriteOK, err
        }
        return len(ids), WriteOK, nil
}

// AddTaskTag is the label-link route (tasks.ts:483): the shared find-or-create
// (NOCASE, race-safe), the INSERT OR IGNORE link, the task stamp, the usage
// recount + the search_tags rewrite — the outbox op drains find-or-create BY
// NAME (the server's own semantics), so the link core never enqueues a tag
// create (the pull's whole-set tags replace reconciles the minted id).
func (s *Store) AddTaskTag(ctx context.Context, userID, taskID, name, color string, mintTag func() string, now string) (string, WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return "", WriteOK, err
        }
        defer tx.Rollback()

        task, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID)
        if err != nil {
                return "", WriteOK, err
        }
        if !ok {
                return "", WriteNotFound, nil
        }
        if color == "" {
                color = tagColorForTx(ctx, tx, userID)
        }
        tagID, err := findOrCreateTagTx(ctx, tx, userID, mintTag(), name, color, now)
        if err != nil {
                return "", WriteOK, err
        }
        if _, err := tx.ExecContext(ctx,
                `INSERT OR IGNORE INTO dev_task_tags (task_id, tag_id) VALUES (?, ?)`, taskID, tagID); err != nil {
                return "", WriteOK, fmt.Errorf("store: add task tag: %w", err)
        }
        if _, err := tx.ExecContext(ctx,
                `UPDATE dev_tasks SET updated_at = ? WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
                now, taskID, userID); err != nil {
                return "", WriteOK, fmt.Errorf("store: add task tag stamp: %w", err)
        }
        if err := refreshTagUsageTx(ctx, tx, []string{tagID}); err != nil {
                return "", WriteOK, err
        }
        if err := syncTaskSearchTagsTx(ctx, tx, taskID); err != nil {
                return "", WriteOK, err
        }
        payload, err := json.Marshal(map[string]any{"name": name, "color": color})
        if err != nil {
                return "", WriteOK, err
        }
        if err := insertOutboxTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.tag.add", EntityID: taskID, Payload: string(payload),
        }); err != nil {
                return "", WriteOK, err
        }
        _ = task
        if err := tx.Commit(); err != nil {
                return "", WriteOK, err
        }
        return tagID, WriteOK, nil
}

// RemoveTaskTag is the unlink route (tasks.ts:514): the pre-read gate (an
// absent link still answers 200 — the idempotent no-op writes NOTHING: no
// mirror change, no outbox op).
func (s *Store) RemoveTaskTag(ctx context.Context, userID, taskID, tagID string, now string) (WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return WriteOK, err
        }
        defer tx.Rollback()

        task, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID)
        if err != nil {
                return WriteOK, err
        }
        if !ok {
                return WriteNotFound, nil
        }
        var linked int
        if err := tx.QueryRowContext(ctx,
                `SELECT 1 FROM dev_task_tags WHERE task_id = ? AND tag_id = ?`, taskID, tagID).Scan(&linked); err == sql.ErrNoRows {
                return WriteOK, tx.Commit() // the no-op arm: 200, nothing written
        } else if err != nil {
                return WriteOK, err
        }
        if _, err := tx.ExecContext(ctx,
                `DELETE FROM dev_task_tags WHERE task_id = ? AND tag_id = ?`, taskID, tagID); err != nil {
                return WriteOK, fmt.Errorf("store: remove task tag: %w", err)
        }
        if _, err := tx.ExecContext(ctx,
                `UPDATE dev_tasks SET updated_at = ? WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
                now, taskID, userID); err != nil {
                return WriteOK, fmt.Errorf("store: remove task tag stamp: %w", err)
        }
        if err := refreshTagUsageTx(ctx, tx, []string{tagID}); err != nil {
                return WriteOK, err
        }
        if err := syncTaskSearchTagsTx(ctx, tx, taskID); err != nil {
                return WriteOK, err
        }
        if err := insertOutboxTx(ctx, tx, OutboxOp{
                Op: "DELETE", Entity: "devtask.tag.remove", EntityID: taskID + ":" + tagID,
        }); err != nil {
                return WriteOK, err
        }
        _ = task
        return WriteOK, tx.Commit()
}

// AddTaskDep is the deps route (tasks.ts:556): the self-edge + same-project
// guards, the recursive-CTE cycle check (the verbatim walk), the idempotent
// re-add (200 existing:true, nothing written — no op), the insert + stamp.
func (s *Store) AddTaskDep(ctx context.Context, userID, taskID, blockerID, now string) (existing bool, code WriteCode, err error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return false, WriteOK, err
        }
        defer tx.Rollback()

        task, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID)
        if err != nil {
                return false, WriteOK, err
        }
        if !ok {
                return false, WriteNotFound, nil
        }
        // Spec §14.2: a task may not depend on itself.
        if blockerID == taskID {
                return false, WriteInvalidInput, nil
        }
        // Spec §14.1: both ends the caller's tasks in the SAME project.
        blocker, ok, err := ownedDevTaskTx(ctx, tx, userID, blockerID)
        if err != nil {
                return false, WriteOK, err
        }
        if !ok || blocker.ProjectID != task.ProjectID {
                return false, WriteInvalidInput, nil
        }
        // Spec §14.2 — no cycles: adding X→Y closes a loop iff Y already
        // (transitively) BLOCKS X (the server's recursive CTE, verbatim).
        var cyc int
        if err := tx.QueryRowContext(ctx,
                `WITH RECURSIVE reach(blocked) AS (
                   SELECT blocked_task_id FROM dev_task_deps WHERE blocker_task_id = ?
                   UNION
                   SELECT d.blocked_task_id FROM dev_task_deps d JOIN reach r ON d.blocker_task_id = r.blocked
                 ) SELECT COUNT(*) AS n FROM reach WHERE blocked = ?`,
                taskID, blockerID).Scan(&cyc); err != nil {
                return false, WriteOK, fmt.Errorf("store: dep cycle check: %w", err)
        }
        if cyc > 0 {
                return false, WriteCycle, nil
        }
        // Idempotent re-add: the edge either exists (200, nothing written) or
        // appears (201).
        var one int
        if err := tx.QueryRowContext(ctx,
                `SELECT 1 FROM dev_task_deps WHERE blocker_task_id = ? AND blocked_task_id = ?`,
                blockerID, taskID).Scan(&one); err == nil {
                return true, WriteOK, tx.Commit()
        } else if err != sql.ErrNoRows {
                return false, WriteOK, err
        }
        if _, err := tx.ExecContext(ctx,
                `INSERT INTO dev_task_deps (blocker_task_id, blocked_task_id, created_at) VALUES (?, ?, ?)`,
                blockerID, taskID, now); err != nil {
                return false, WriteOK, fmt.Errorf("store: add dep: %w", err)
        }
        if _, err := tx.ExecContext(ctx,
                `UPDATE dev_tasks SET updated_at = ? WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
                now, taskID, userID); err != nil {
                return false, WriteOK, fmt.Errorf("store: add dep stamp: %w", err)
        }
        payload, err := json.Marshal(map[string]any{"blocker_id": blockerID})
        if err != nil {
                return false, WriteOK, err
        }
        if err := insertOutboxTx(ctx, tx, OutboxOp{
                Op: "POST", Entity: "devtask.dep.add", EntityID: taskID, Payload: string(payload),
        }); err != nil {
                return false, WriteOK, err
        }
        _ = task
        if err := tx.Commit(); err != nil {
                return false, WriteOK, err
        }
        return false, WriteOK, nil
}

// RemoveTaskDep is the dep-remove route (tasks.ts:607): the same pre-read
// gate as the tag unlink (an absent edge is still a 200, nothing written).
func (s *Store) RemoveTaskDep(ctx context.Context, userID, taskID, blockerID, now string) (WriteCode, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return WriteOK, err
        }
        defer tx.Rollback()

        if _, ok, err := ownedDevTaskTx(ctx, tx, userID, taskID); err != nil {
                return WriteOK, err
        } else if !ok {
                return WriteNotFound, nil
        }
        var one int
        if err := tx.QueryRowContext(ctx,
                `SELECT 1 FROM dev_task_deps WHERE blocker_task_id = ? AND blocked_task_id = ?`,
                blockerID, taskID).Scan(&one); err == sql.ErrNoRows {
                return WriteOK, tx.Commit() // the no-op arm
        } else if err != nil {
                return WriteOK, err
        }
        if _, err := tx.ExecContext(ctx,
                `DELETE FROM dev_task_deps WHERE blocker_task_id = ? AND blocked_task_id = ?`,
                blockerID, taskID); err != nil {
                return WriteOK, fmt.Errorf("store: remove dep: %w", err)
        }
        if _, err := tx.ExecContext(ctx,
                `UPDATE dev_tasks SET updated_at = ? WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
                now, taskID, userID); err != nil {
                return WriteOK, fmt.Errorf("store: remove dep stamp: %w", err)
        }
        if err := insertOutboxTx(ctx, tx, OutboxOp{
                Op: "DELETE", Entity: "devtask.dep.remove", EntityID: taskID + ":" + blockerID,
        }); err != nil {
                return WriteOK, err
        }
        return WriteOK, tx.Commit()
}
