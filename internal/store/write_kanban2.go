package store

// write_kanban2.go — the S17 Lane B write cores (spec §15A row S17, §8.3):
// the Kanban REST families beyond the S16 tasks/labels — sprints (CRUD + the
// lifecycle verbs), strategies, categories (the global library + the
// per-project set), the archives shelf (restore + hard delete), the
// screenshots metadata arms, and the project family (create/patch/lifecycle).
// ONE SQLite transaction per mutation — guards, mirror apply, outbox enqueue
// — each a port of the server's own core at the SYNC_REF pin (the file-path
// citations live on each core's comment).
//
// The STATEFUL sprint guards (the S17 watch-out b): the one-active window,
// the one-draft rule, the day-granular finish/reopen rules — all ported at
// the server's own SQL + JS semantics (assertSprintWindowOk,
// assertNoActiveSibling, assertLatestSprint, sprintNameTaken —
// devboard-helpers.ts at the pin).
//
// The category create is NOT idempotent server-side (the S13 risk note: the
// server mints its own uuid, zod strips the payload's id) — the LOCAL core
// keeps the client id in the mirror + the coalescing address (the id-window
// doctrine), the payload rides id-less, and a replay after an unknown
// transport outcome lands as the 409 `duplicate` the drain drops+surfaces
// (recoverable: the row EXISTS server-side; the pull reconciles the id).
//
// The archives' restore re-creates a BOARD task (watch-out d): the S14
// Restore-as-new precedent — the devtask.create op carries a FRESH client id
// (the archive row's id stays taken server-side; a same-id replay would hit
// the dev_tasks PK), the snapshot's labels ride the payload's tags array,
// and the archive row's delete rides the SAME transaction.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// The sprint family — the shared guard helpers (devboard-helpers.ts ports)
// ---------------------------------------------------------------------------

// ownedSprintFullRow is the sprint row the patch/lifecycle cores read (the
// full column set the guards + SET builders need).
type ownedSprintFullRow struct {
	ID          string
	ProjectID   string
	Name        string
	Version     *string
	Description string
	StartedAt   string
	EndedAt     *string
	IsDraft     int64
	Status      *string
	Emoji       *string
	DueAt       *string
	DueOrigin   *string
	UpdatedAt   *string
	StrategyID  *string
}

func ownedSprintFullTx(ctx context.Context, tx *sql.Tx, userID, sprintID string) (*ownedSprintFullRow, bool, error) {
	var s ownedSprintFullRow
	err := tx.QueryRowContext(ctx,
		`SELECT s.id, s.project_id, s.name, s.version, s.description, s.started_at, s.ended_at,
                        s.is_draft, s.status, s.emoji, s.due_at, s.due_origin_at, s.updated_at, s.strategy_id
                 FROM sprints s JOIN projects p ON p.id = s.project_id
                 WHERE s.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		sprintID, userID).Scan(&s.ID, &s.ProjectID, &s.Name, &s.Version, &s.Description, &s.StartedAt,
		&s.EndedAt, &s.IsDraft, &s.Status, &s.Emoji, &s.DueAt, &s.DueOrigin, &s.UpdatedAt, &s.StrategyID)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: owned sprint full %s: %w", sprintID, err)
	}
	return &s, true, nil
}

// sprintNameTakenTx is sprintNameTaken (helpers.ts:159): case-insensitive
// name uniqueness within the project across ALL lifecycle states.
func sprintNameTakenTx(ctx context.Context, tx *sql.Tx, projectID, name, excludeID string) (bool, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM sprints WHERE project_id = ? AND lower(trim(name)) = lower(trim(?))`,
		projectID, name)
	if err != nil {
		return false, fmt.Errorf("store: sprint name taken: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return false, fmt.Errorf("store: sprint name scan: %w", err)
		}
		if id != excludeID {
			return true, nil
		}
	}
	return false, rows.Err()
}

// strategyNameTakenTx is strategyNameTaken (helpers.ts:789).
func strategyNameTakenTx(ctx context.Context, tx *sql.Tx, projectID, name, excludeID string) (bool, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM strategies WHERE project_id = ? AND lower(trim(name)) = lower(trim(?))`,
		projectID, name)
	if err != nil {
		return false, fmt.Errorf("store: strategy name taken: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return false, fmt.Errorf("store: strategy name scan: %w", err)
		}
		if id != excludeID {
			return true, nil
		}
	}
	return false, rows.Err()
}

// strategyAssignableTx is strategyAssignable (helpers.ts:802): 'ok' |
// 'not_found' | 'completed' — active + paused are assignable, completed never.
func strategyAssignableTx(ctx context.Context, tx *sql.Tx, projectID, strategyID string) (string, error) {
	var status string
	err := tx.QueryRowContext(ctx,
		`SELECT status FROM strategies WHERE id = ? AND project_id = ?`, strategyID, projectID).Scan(&status)
	if err == sql.ErrNoRows {
		return "not_found", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: strategy assignable: %w", err)
	}
	if status == "completed" {
		return "completed", nil
	}
	return "ok", nil
}

// findActiveSprintTx is findActiveSprint (helpers.ts:144): the open,
// non-draft sprint whose coalesced status is active.
func findActiveSprintTx(ctx context.Context, tx *sql.Tx, projectID string) (*string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, is_draft, ended_at, status FROM sprints WHERE project_id = ? AND is_draft = 0 AND ended_at IS NULL`,
		projectID)
	if err != nil {
		return nil, fmt.Errorf("store: find active sprint: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var isDraft int64
		var endedAt *string
		var status *string
		if err := rows.Scan(&id, &isDraft, &endedAt, &status); err != nil {
			return nil, fmt.Errorf("store: find active scan: %w", err)
		}
		if sprintStatusOfRow(status, isDraft, endedAt) == "active" {
			return &id, nil
		}
	}
	return nil, rows.Err()
}

// assertNoActiveSiblingTx is assertNoActiveSibling (helpers.ts:70): another
// active sprint → the 409's active_id; self is exempt.
func assertNoActiveSiblingTx(ctx context.Context, tx *sql.Tx, projectID, selfID string) (string, bool, error) {
	active, err := findActiveSprintTx(ctx, tx, projectID)
	if err != nil {
		return "", false, err
	}
	if active != nil && *active != selfID {
		return *active, true, nil
	}
	return "", false, nil
}

// assertLatestSprintTx is assertLatestSprint (helpers.ts:82): only the
// LATEST non-draft sprint by started_at may reopen. Returns false when any
// sibling starts strictly after selfStart (the caller answers invalid_input).
func assertLatestSprintTx(ctx context.Context, tx *sql.Tx, projectID, selfID, selfStart string, others []sprintSiblingRow) (bool, error) {
	if others == nil {
		rows, err := tx.QueryContext(ctx,
			`SELECT id, started_at, ended_at, status, is_draft FROM sprints WHERE project_id = ? AND id != ? AND is_draft = 0`,
			projectID, selfID)
		if err != nil {
			return false, fmt.Errorf("store: latest sprint read: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var s sprintSiblingRow
			if err := rows.Scan(&s.ID, &s.StartedAt, &s.EndedAt, &s.Status, &s.IsDraft); err != nil {
				return false, fmt.Errorf("store: latest sprint scan: %w", err)
			}
			others = append(others, s)
		}
		if err := rows.Err(); err != nil {
			return false, err
		}
	}
	self, ok := parseInstantMS(selfStart)
	if !ok {
		return true, nil
	}
	for _, o := range others {
		if t, ok := parseInstantMS(o.StartedAt); ok && t > self {
			return false, nil // not latest
		}
	}
	return true, nil
}

// sprintSiblingRow is the sibling scan's shape (assertSprintWindowOk input).
type sprintSiblingRow struct {
	ID        string
	StartedAt string
	EndedAt   *string
	Status    *string
	IsDraft   int64
}

// sprintSiblingsTx is the canonical sibling scan (the PATCH route's own
// query): the project's non-draft sprints, started_at order.
func sprintSiblingsTx(ctx context.Context, tx *sql.Tx, projectID string) ([]sprintSiblingRow, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, started_at, ended_at, status, is_draft FROM sprints WHERE project_id = ? AND is_draft = 0 ORDER BY started_at`,
		projectID)
	if err != nil {
		return nil, fmt.Errorf("store: sprint siblings: %w", err)
	}
	defer rows.Close()
	var out []sprintSiblingRow
	for rows.Next() {
		var s sprintSiblingRow
		if err := rows.Scan(&s.ID, &s.StartedAt, &s.EndedAt, &s.Status, &s.IsDraft); err != nil {
			return nil, fmt.Errorf("store: sprint siblings scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// parseInstantMS is Date.parse for the shapes the surfaces send (ms epoch).
func parseInstantMS(s string) (float64, bool) {
	t, ok := parseJSDate(s)
	if !ok {
		return 0, false
	}
	return float64(t.UnixMilli()), true
}

// jsDateLayouts mirrors kanban_write.go's jsDateOK list (Date.parse's
// acceptance for the shapes the surfaces send).
var jsDateLayouts = []string{
	"2006-01-02T15:04:05.000Z07:00", "2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05.000Z", "2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05.000", "2006-01-02T15:04:05",
	"2006-01-02", "2006/01/02",
}

func parseJSDate(s string) (time.Time, bool) {
	for _, layout := range jsDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// assertSprintWindowOkTx is assertSprintWindowOk (helpers.ts:214): the
// day-granular overlap check with the zero-day touching exception, the
// open-end = +∞ rule, and the paused-sibling skip (S240's D1). sprintID ""
// means a new sprint (nothing excluded).
func assertSprintWindowOkTx(sprintID string, newStart string, newEnd *string, siblings []sprintSiblingRow) bool {
	dayIdx := func(x string) int {
		ms, ok := parseInstantMS(x)
		if !ok {
			return math.MinInt32 / 2
		}
		return int(math.Floor(ms / 86400000))
	}
	sameMs := func(a, b string) bool {
		ma, oka := parseInstantMS(a)
		mb, okb := parseInstantMS(b)
		return oka && okb && ma == mb
	}
	sameMsPtr := func(a *string, b *string) bool {
		if a == nil || b == nil {
			return false
		}
		return sameMs(*a, *b)
	}
	aZero := newEnd != nil && dayIdx(newStart) == dayIdx(*newEnd)
	for _, x := range siblings {
		if sprintID != "" && x.ID == sprintID {
			continue
		}
		if sprintStatusOfRow(x.Status, x.IsDraft, x.EndedAt) == "paused" {
			continue // S240: paused keeps its window, blocks nobody
		}
		bZero := x.EndedAt != nil && dayIdx(x.StartedAt) == dayIdx(*x.EndedAt)
		if (bZero || aZero) &&
			(sameMs(newStart, x.StartedAt) || sameMsPtr(&newStart, x.EndedAt) ||
				sameMsPtr(newEnd, &x.StartedAt) || sameMsPtr(newEnd, x.EndedAt)) {
			continue
		}
		aS := float64(dayIdx(newStart))
		aE := math.Inf(1)
		if newEnd != nil {
			aE = float64(dayIdx(*newEnd))
		}
		bS := float64(dayIdx(x.StartedAt))
		bE := math.Inf(1)
		if x.EndedAt != nil {
			bE = float64(dayIdx(*x.EndedAt))
		}
		if aS <= bE && bS <= aE {
			return false // overlap
		}
	}
	return true
}

// SprintCreateBody is createSprintSchema's validated shape (schemas.ts:101).
type SprintCreateBody struct {
	ID                 string // the client id; "" = the core mints one
	Name               string // "" = absent (the auto-name arm)
	Version            string // "" = absent
	Description        string
	DescriptionPresent bool
	Emoji              OptField // nullish: absent/null/value all distinct server-side
	DueAt              OptField
	StartedAt          OptField // present-non-null = create as STARTED
	EndedAt            OptField
	StrategyID         OptField
}

// SprintCreateResult is the create's outcome: the row's identity for the
// response ({ok, id, name, version, draft}) or the guard's code. Duplicate
// marks the idempotent replay (the same user + same client id → 200 with
// the create's SAME body shape — the S05 contract).
type SprintCreateResult struct {
	OK        bool
	Code      WriteCode
	Extra     string // the 409 body's extra key value (draft_id / active_id)
	ID        string
	Name      string
	Version   string // "" = null on the wire
	Draft     bool
	Duplicate bool
}

// CreateSprint is the POST route (sprints.ts:56) verbatim: the replay check
// BEFORE the guards, the auto-name bump arm, the one-draft rule, the
// strategy-assignment guard, the name-uniqueness gate, the create-with-dates
// arm (the pre-close window view, the auto-close) and the draft arm — the
// outbox create rides the same transaction.
func (s *Store) CreateSprint(ctx context.Context, userID, projectID string, body SprintCreateBody, mintID func() string, now string) (SprintCreateResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintCreateResult{}, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return SprintCreateResult{}, err
	} else if !ok {
		return SprintCreateResult{OK: false, Code: WriteNotFound}, nil
	}

	// The replay check (S05 §8.2.2): BEFORE the draft/name gates.
	if body.ID != "" {
		var owner, name string
		var version *string
		var isDraft int64
		err := tx.QueryRowContext(ctx,
			`SELECT p.user_id, s.name, s.version, s.is_draft
                         FROM sprints s JOIN projects p ON p.id = s.project_id WHERE s.id = ?`,
			body.ID).Scan(&owner, &name, &version, &isDraft)
		switch {
		case err == nil:
			if owner != userID {
				return SprintCreateResult{OK: false, Code: WriteIDConflict}, nil
			}
			ver := ""
			if version != nil {
				ver = *version
			}
			return SprintCreateResult{OK: true, ID: body.ID, Name: name, Version: ver, Draft: isDraft == 1, Duplicate: true}, nil
		case err != sql.ErrNoRows:
			return SprintCreateResult{}, fmt.Errorf("store: create sprint replay: %w", err)
		}
	}

	// The auto-name arm (S240): bump past case-insensitive collisions, bounded 50.
	name := body.Name
	if name == "" {
		rows, err := tx.QueryContext(ctx, `SELECT name FROM sprints WHERE project_id = ?`, projectID)
		if err != nil {
			return SprintCreateResult{}, fmt.Errorf("store: sprint names read: %w", err)
		}
		taken := map[string]bool{}
		count := 0
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				rows.Close()
				return SprintCreateResult{}, fmt.Errorf("store: sprint names scan: %w", err)
			}
			taken[strings.ToLower(strings.TrimSpace(n))] = true
			count++
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return SprintCreateResult{}, err
		}
		base := count + 1
		name = fmt.Sprintf("Sprint %d", base)
		for bump := 1; bump <= 50; bump++ {
			if !taken[strings.ToLower(strings.TrimSpace(name))] {
				break
			}
			name = fmt.Sprintf("Sprint %d", base+bump)
		}
	}

	// The one-draft rule.
	var draftID string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM sprints WHERE project_id = ? AND is_draft = 1`, projectID).Scan(&draftID)
	if err == nil {
		return SprintCreateResult{OK: false, Code: WriteDraftExists, Extra: draftID}, nil
	}
	if err != sql.ErrNoRows {
		return SprintCreateResult{}, fmt.Errorf("store: sprint draft check: %w", err)
	}

	// The strategy-assignment guard (S250).
	if body.StrategyID.Present && !body.StrategyID.IsNull && body.StrategyID.Value != "" {
		verdict, err := strategyAssignableTx(ctx, tx, projectID, body.StrategyID.Value)
		if err != nil {
			return SprintCreateResult{}, err
		}
		if verdict == "not_found" {
			return SprintCreateResult{OK: false, Code: WriteNotFound}, nil
		}
		if verdict == "completed" {
			return SprintCreateResult{OK: false, Code: WriteStrategyCompleted}, nil
		}
	}

	// The name-uniqueness gate (S240, all lifecycle states).
	if taken, err := sprintNameTakenTx(ctx, tx, projectID, name, ""); err != nil {
		return SprintCreateResult{}, err
	} else if taken {
		return SprintCreateResult{OK: false, Code: WriteDuplicate}, nil
	}

	id := body.ID
	if id == "" {
		id = mintID()
	}

	var versionVal any
	if body.Version != "" {
		versionVal = body.Version
	}
	var emojiVal any
	if body.Emoji.Present && !body.Emoji.IsNull {
		emojiVal = body.Emoji.Value
	}
	var dueVal, dueOriginVal any
	if body.DueAt.Present && !body.DueAt.IsNull {
		dueVal = body.DueAt.Value
		dueOriginVal = now
	}
	var strategyVal any
	if body.StrategyID.Present && !body.StrategyID.IsNull {
		strategyVal = body.StrategyID.Value
	}
	description := body.Description

	// The create-with-dates arm: a STARTED sprint (is_draft=0).
	if body.StartedAt.Present && !body.StartedAt.IsNull {
		startedAt := body.StartedAt.Value
		var endedAt any
		if body.EndedAt.Present && !body.EndedAt.IsNull {
			endedAt = body.EndedAt.Value
		}
		// BE-7: validate the window BEFORE closing the active sprint,
		// against the POST-CLOSE view (the active sprint's end pre-stamped
		// to its close point — the day before the new start, zero-day
		// clamped to the active sprint's own start).
		siblings, err := sprintSiblingsTx(ctx, tx, projectID)
		if err != nil {
			return SprintCreateResult{}, err
		}
		var activeID *string
		var actStart string
		for i := range siblings {
			sp := sprintStatusOfRow(siblings[i].Status, siblings[i].IsDraft, siblings[i].EndedAt)
			if siblings[i].EndedAt == nil && sp == "active" {
				activeID = &siblings[i].ID
				actStart = siblings[i].StartedAt
				break
			}
		}
		var closeMS *float64
		if activeID != nil {
			startMS, ok1 := parseInstantMS(startedAt)
			actMS, ok2 := parseInstantMS(actStart)
			if ok1 && ok2 {
				cm := math.Max(startMS-86400000, actMS)
				closeMS = &cm
			}
		}
		if closeMS != nil {
			preStamps := make([]sprintSiblingRow, len(siblings))
			copy(preStamps, siblings)
			for i := range preStamps {
				if preStamps[i].ID == *activeID {
					stamp := msToISO(*closeMS)
					preStamps[i].EndedAt = &stamp
				}
			}
			siblings = preStamps
		}
		var endPtr *string
		if body.EndedAt.Present && !body.EndedAt.IsNull {
			v := body.EndedAt.Value
			endPtr = &v
		}
		if !assertSprintWindowOkTx("", startedAt, endPtr, siblings) {
			return SprintCreateResult{OK: false, Code: WriteInvalidInput}, nil
		}
		// The auto-close (stamps ended_at + status='completed' — the legacy
		// timeline mechanic; a PAUSED sibling keeps its open window).
		if activeID != nil && closeMS != nil {
			if _, err := tx.ExecContext(ctx,
				`UPDATE sprints SET ended_at = ?, status = 'completed', updated_at = ? WHERE id = ?`,
				msToISO(*closeMS), now, *activeID); err != nil {
				return SprintCreateResult{}, fmt.Errorf("store: sprint auto-close: %w", err)
			}
		}
		status := "active"
		if endedAt != nil {
			status = "completed" // a created-with-both-dates window is completed
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO sprints (id, project_id, name, version, description, started_at, ended_at, is_draft, created_at, status, emoji, due_at, due_origin_at, updated_at, strategy_id)
                         VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?)`,
			id, projectID, name, versionVal, description, startedAt, endedAt, now, status, emojiVal, dueVal, dueOriginVal, now, strategyVal); err != nil {
			return SprintCreateResult{}, fmt.Errorf("store: create sprint insert: %w", err)
		}
		payload, err := json.Marshal(sprintCreatePayload(body, id, projectID, name))
		if err != nil {
			return SprintCreateResult{}, err
		}
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "POST", Entity: "sprint.create", EntityID: id, ClientID: id, Payload: string(payload),
		}); err != nil {
			return SprintCreateResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return SprintCreateResult{}, err
		}
		return SprintCreateResult{OK: true, ID: id, Name: name, Version: body.Version, Draft: false}, nil
	}

	// The draft arm (is_draft=1, status 'planned').
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sprints (id, project_id, name, version, description, started_at, ended_at, is_draft, created_at, status, emoji, due_at, due_origin_at, updated_at, strategy_id)
                 VALUES (?, ?, ?, ?, ?, ?, NULL, 1, ?, 'planned', ?, ?, ?, ?, ?)`,
		id, projectID, name, versionVal, description, now, now, emojiVal, dueVal, dueOriginVal, now, strategyVal); err != nil {
		return SprintCreateResult{}, fmt.Errorf("store: create sprint draft insert: %w", err)
	}
	payload, err := json.Marshal(sprintCreatePayload(body, id, projectID, name))
	if err != nil {
		return SprintCreateResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "sprint.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return SprintCreateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintCreateResult{}, err
	}
	return SprintCreateResult{OK: true, ID: id, Name: name, Version: body.Version, Draft: true}, nil
}

// sprintCreatePayload rebuilds the request body the drain ships (the id, the
// project_id for pathFor, the resolved name, the body's own fields).
func sprintCreatePayload(body SprintCreateBody, id, projectID, name string) map[string]any {
	m := map[string]any{"id": id, "project_id": projectID, "name": name}
	if body.Version != "" {
		m["version"] = body.Version
	}
	if body.DescriptionPresent {
		m["description"] = body.Description
	}
	putOptNullish(m, "emoji", body.Emoji)
	putOpt(m, "due_at", body.DueAt)
	putOpt(m, "started_at", body.StartedAt)
	putOpt(m, "ended_at", body.EndedAt)
	putOpt(m, "strategy_id", body.StrategyID)
	return m
}

// putOptNullish writes a nullish (absent/null/value) field — the emoji
// grammar: an explicit null IS a legal value (clears the glyph), so it must
// survive the payload round-trip (putOpt's plain optional drops nulls).
func putOptNullish(m map[string]any, key string, f OptField) {
	if !f.Present {
		return
	}
	if f.IsNull {
		m[key] = nil
		return
	}
	m[key] = f.Value
}

// SprintPatchBody is updateSprintSchema's validated shape (schemas.ts:121).
type SprintPatchBody struct {
	Name        string // "" = absent (a present-empty is impossible post-zod)
	NamePresent bool
	Version     OptField
	Description OptField
	Emoji       OptField
	DueAt       OptField
	StartedAt   OptField
	EndedAt     OptField
	StrategyID  OptField
}

// SprintPatchResult carries the guard arms' codes (+ the 409's extra key).
type SprintPatchResult struct {
	OK    bool
	Code  WriteCode
	Extra string
}

// PatchSprint is the PATCH route (sprints.ts:317): the rename gate, the
// strategy re-assignment guard, then the draft arm (no dates) or the started
// arm (the end-after-start rule, the reopen guards, the overlap check, the
// ended_at⇔status lock-step).
func (s *Store) PatchSprint(ctx context.Context, userID, sprintID string, body SprintPatchBody, now string) (SprintPatchResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintPatchResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintPatchResult{}, err
	}
	if !ok {
		return SprintPatchResult{OK: false, Code: WriteNotFound}, nil
	}

	// The rename gate (self-excluded).
	if body.NamePresent {
		if taken, err := sprintNameTakenTx(ctx, tx, sp.ProjectID, body.Name, sp.ID); err != nil {
			return SprintPatchResult{}, err
		} else if taken {
			return SprintPatchResult{OK: false, Code: WriteDuplicate}, nil
		}
	}
	// The re-assignment guard (explicit null always legal).
	if body.StrategyID.Present && !body.StrategyID.IsNull && body.StrategyID.Value != "" {
		verdict, err := strategyAssignableTx(ctx, tx, sp.ProjectID, body.StrategyID.Value)
		if err != nil {
			return SprintPatchResult{}, err
		}
		if verdict == "not_found" {
			return SprintPatchResult{OK: false, Code: WriteNotFound}, nil
		}
		if verdict == "completed" {
			return SprintPatchResult{OK: false, Code: WriteStrategyCompleted}, nil
		}
	}

	base := ""
	if sp.UpdatedAt != nil {
		base = *sp.UpdatedAt
	}

	sets := map[string]any{}
	if body.NamePresent {
		sets["name"] = body.Name
	}
	if body.Version.Present {
		if body.Version.IsNull {
			sets["version"] = nil
		} else {
			sets["version"] = body.Version.Value
		}
	}
	if body.Description.Present {
		if body.Description.IsNull {
			sets["description"] = ""
		} else {
			sets["description"] = body.Description.Value
		}
	}
	if body.Emoji.Present {
		if body.Emoji.IsNull {
			sets["emoji"] = nil
		} else {
			sets["emoji"] = body.Emoji.Value
		}
	}
	if body.StrategyID.Present {
		if body.StrategyID.IsNull {
			sets["strategy_id"] = nil
		} else {
			sets["strategy_id"] = body.StrategyID.Value
		}
	}
	// pushDueOrigin (sprints.ts:467): null→value stamps the origin;
	// value→value PRESERVES it; null clears both.
	if body.DueAt.Present {
		if body.DueAt.IsNull {
			sets["due_at"] = nil
			sets["due_origin_at"] = nil
		} else {
			sets["due_at"] = body.DueAt.Value
			if sp.DueAt == nil {
				sets["due_origin_at"] = now
			}
		}
	}

	if sp.IsDraft != 0 {
		// patchDraftSprint: dates are /start's job, never PATCH's.
		if body.StartedAt.Present || body.EndedAt.Present {
			return SprintPatchResult{OK: false, Code: WriteInvalidInput}, nil
		}
	} else {
		// patchStartedSprint: the window + reopen guards.
		newStart := sp.StartedAt
		if body.StartedAt.Present && !body.StartedAt.IsNull {
			newStart = body.StartedAt.Value
			sets["started_at"] = body.StartedAt.Value
		}
		var newEnd *string
		if body.EndedAt.Present {
			if body.EndedAt.IsNull {
				sets["ended_at"] = nil
			} else {
				v := body.EndedAt.Value
				newEnd = &v
				sets["ended_at"] = body.EndedAt.Value
			}
			// The ended_at⇔status lock-step (S240): a set end = completed,
			// a cleared end = active; a no-op re-assert on an already-open
			// end leaves the status where it was.
			if !body.EndedAt.IsNull || sp.EndedAt != nil {
				if body.EndedAt.IsNull {
					sets["status"] = "active"
				} else {
					sets["status"] = "completed"
				}
			}
		} else if sp.EndedAt != nil {
			cp := *sp.EndedAt
			newEnd = &cp
		}
		// A set end must be strictly after the start.
		if newEnd != nil {
			endMS, ok1 := parseInstantMS(*newEnd)
			startMS, ok2 := parseInstantMS(newStart)
			if ok1 && ok2 && endMS <= startMS {
				return SprintPatchResult{OK: false, Code: WriteInvalidInput}, nil
			}
		}
		// Reopening (a SET end → null): only the LATEST sprint may be open,
		// and only while no OTHER sprint is active.
		if newEnd == nil && sp.EndedAt != nil {
			siblings, err := sprintSiblingsTx(ctx, tx, sp.ProjectID)
			if err != nil {
				return SprintPatchResult{}, err
			}
			var others []sprintSiblingRow
			for _, sb := range siblings {
				if sb.ID != sp.ID {
					others = append(others, sb)
				}
			}
			latest, err := assertLatestSprintTx(ctx, tx, sp.ProjectID, sp.ID, newStart, others)
			if err != nil {
				return SprintPatchResult{}, err
			}
			if !latest {
				return SprintPatchResult{OK: false, Code: WriteInvalidInput}, nil
			}
			activeID, clash, err := assertNoActiveSiblingTx(ctx, tx, sp.ProjectID, sp.ID)
			if err != nil {
				return SprintPatchResult{}, err
			}
			if clash {
				return SprintPatchResult{OK: false, Code: WriteSprintActiveExists, Extra: activeID}, nil
			}
		}
		// The overlap check over the sibling set.
		siblings, err := sprintSiblingsTx(ctx, tx, sp.ProjectID)
		if err != nil {
			return SprintPatchResult{}, err
		}
		if !assertSprintWindowOkTx(sp.ID, newStart, newEnd, siblings) {
			return SprintPatchResult{OK: false, Code: WriteInvalidInput}, nil
		}
	}

	if len(sets) == 0 {
		if err := tx.Commit(); err != nil {
			return SprintPatchResult{}, err
		}
		return SprintPatchResult{OK: true}, nil
	}
	sets["updated_at"] = now
	cols := make([]string, 0, len(sets))
	args := make([]any, 0, len(sets)+1)
	for col, v := range sets {
		cols = append(cols, col+" = ?")
		args = append(args, v)
	}
	args = append(args, sp.ID)
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET `+strings.Join(cols, ", ")+` WHERE id = ?`, args...); err != nil {
		return SprintPatchResult{}, fmt.Errorf("store: patch sprint: %w", err)
	}
	payload, err := json.Marshal(sprintPatchPayload(body))
	if err != nil {
		return SprintPatchResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "sprint.patch", EntityID: sp.ID, Payload: string(payload), BaseUpdatedAt: base,
	}); err != nil {
		return SprintPatchResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintPatchResult{}, err
	}
	return SprintPatchResult{OK: true}, nil
}

// sprintPatchPayload rebuilds the PATCH body the drain ships.
func sprintPatchPayload(body SprintPatchBody) map[string]any {
	m := map[string]any{}
	if body.NamePresent {
		m["name"] = body.Name
	}
	putOpt(m, "version", body.Version)
	if body.Description.Present {
		if body.Description.IsNull {
			m["description"] = nil
		} else {
			m["description"] = body.Description.Value
		}
	}
	putOptNullish(m, "emoji", body.Emoji)
	putOpt(m, "due_at", body.DueAt)
	putOpt(m, "started_at", body.StartedAt)
	putOpt(m, "ended_at", body.EndedAt)
	putOpt(m, "strategy_id", body.StrategyID)
	return m
}

// SprintVerbResult is the lifecycle verbs' shared outcome.
type SprintVerbResult struct {
	OK     bool
	Code   WriteCode
	Extra  string // the 409's active_id
	Active bool   // /reopen's already-open no-op answer
}

// StartSprint is POST /start (sprints.ts:229): planned/paused only (the
// legacy already_started for active+completed), the completed-strategy
// guard, the one-active rule, the start-window overlap check, the resume
// semantics for a paused row (the window stays).
func (s *Store) StartSprint(ctx context.Context, userID, sprintID, now string) (SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !ok {
		return SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	status := sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt)
	if status != "planned" && status != "paused" {
		return SprintVerbResult{OK: false, Code: WriteAlreadyStarted}, nil
	}
	if sp.StrategyID != nil {
		verdict, err := strategyAssignableTx(ctx, tx, sp.ProjectID, *sp.StrategyID)
		if err != nil {
			return SprintVerbResult{}, err
		}
		if verdict == "completed" {
			return SprintVerbResult{OK: false, Code: WriteStrategyCompleted}, nil
		}
	}
	activeID, clash, err := assertNoActiveSiblingTx(ctx, tx, sp.ProjectID, sp.ID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if clash {
		return SprintVerbResult{OK: false, Code: WriteSprintActiveExists, Extra: activeID}, nil
	}
	if status == "paused" {
		// Resume semantics: the window is history and stays put.
		if _, err := tx.ExecContext(ctx,
			`UPDATE sprints SET status = 'active', updated_at = ? WHERE id = ?`, now, sp.ID); err != nil {
			return SprintVerbResult{}, fmt.Errorf("store: sprint resume: %w", err)
		}
		if err := sprintVerbOp(ctx, tx, sp.ID, "sprint.start"); err != nil {
			return SprintVerbResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return SprintVerbResult{}, err
		}
		return SprintVerbResult{OK: true}, nil
	}
	// The start-window overlap check (S235: "now" open-ended could land
	// inside a closed sibling's range).
	siblings, err := sprintSiblingsTx(ctx, tx, sp.ProjectID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !assertSprintWindowOkTx(sp.ID, now, nil, siblings) {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET started_at = ?, ended_at = NULL, is_draft = 0, status = 'active', updated_at = ? WHERE id = ?`,
		now, now, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: sprint start: %w", err)
	}
	if err := sprintVerbOp(ctx, tx, sp.ID, "sprint.start"); err != nil {
		return SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintVerbResult{}, err
	}
	return SprintVerbResult{OK: true}, nil
}

// PauseSprint is POST /pause (sprints.ts:282): ACTIVE only; the window
// stays (ended_at NULL), tasks + due dates untouched.
func (s *Store) PauseSprint(ctx context.Context, userID, sprintID, now string) (SprintVerbResult, error) {
	return s.sprintSimpleVerb(ctx, userID, sprintID, now, "pause", "paused", "active", "sprint.pause")
}

// ResumeSprint is POST /resume (sprints.ts:296): PAUSED only; the
// completed-strategy + one-active guards apply (an ACTIVATION).
func (s *Store) ResumeSprint(ctx context.Context, userID, sprintID, now string) (SprintVerbResult, error) {
	return s.sprintActivationVerb(ctx, userID, sprintID, now, "resume", "paused", "sprint.resume")
}

// ReopenSprint is POST /reopen (sprints.ts:390): completed → active; the
// already-open no-op 200; the latest-sprint + one-active guards.
func (s *Store) ReopenSprint(ctx context.Context, userID, sprintID, now string) (SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !ok {
		return SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	if sp.IsDraft != 0 {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	status := sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt)
	if status == "active" {
		if err := tx.Commit(); err != nil {
			return SprintVerbResult{}, err
		}
		return SprintVerbResult{OK: true, Active: true}, nil // the legacy no-op
	}
	if status != "completed" {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if sp.StrategyID != nil {
		verdict, err := strategyAssignableTx(ctx, tx, sp.ProjectID, *sp.StrategyID)
		if err != nil {
			return SprintVerbResult{}, err
		}
		if verdict == "completed" {
			return SprintVerbResult{OK: false, Code: WriteStrategyCompleted}, nil
		}
	}
	latest, err := assertLatestSprintTx(ctx, tx, sp.ProjectID, sp.ID, sp.StartedAt, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !latest {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	activeID, clash, err := assertNoActiveSiblingTx(ctx, tx, sp.ProjectID, sp.ID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if clash {
		return SprintVerbResult{OK: false, Code: WriteSprintActiveExists, Extra: activeID}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET ended_at = NULL, status = 'active', updated_at = ? WHERE id = ?`, now, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: sprint reopen: %w", err)
	}
	if err := sprintVerbOp(ctx, tx, sp.ID, "sprint.reopen"); err != nil {
		return SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintVerbResult{}, err
	}
	return SprintVerbResult{OK: true}, nil
}

// sprintSimpleVerb is the pause shape: a status flip guarded on fromStatus.
func (s *Store) sprintSimpleVerb(ctx context.Context, userID, sprintID, now, verb, toStatus, fromStatus, entity string) (SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !ok {
		return SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	if sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt) != fromStatus {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET status = ?, updated_at = ? WHERE id = ?`, toStatus, now, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: sprint %s: %w", verb, err)
	}
	if err := sprintVerbOp(ctx, tx, sp.ID, entity); err != nil {
		return SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintVerbResult{}, err
	}
	return SprintVerbResult{OK: true}, nil
}

// sprintActivationVerb is the resume shape: PAUSED → ACTIVE with the
// completed-strategy + one-active guards.
func (s *Store) sprintActivationVerb(ctx context.Context, userID, sprintID, now, verb, fromStatus, entity string) (SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !ok {
		return SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	if sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt) != fromStatus {
		return SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if sp.StrategyID != nil {
		verdict, err := strategyAssignableTx(ctx, tx, sp.ProjectID, *sp.StrategyID)
		if err != nil {
			return SprintVerbResult{}, err
		}
		if verdict == "completed" {
			return SprintVerbResult{OK: false, Code: WriteStrategyCompleted}, nil
		}
	}
	activeID, clash, err := assertNoActiveSiblingTx(ctx, tx, sp.ProjectID, sp.ID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if clash {
		return SprintVerbResult{OK: false, Code: WriteSprintActiveExists, Extra: activeID}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET status = 'active', updated_at = ? WHERE id = ?`, now, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: sprint %s: %w", verb, err)
	}
	if err := sprintVerbOp(ctx, tx, sp.ID, entity); err != nil {
		return SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintVerbResult{}, err
	}
	return SprintVerbResult{OK: true}, nil
}

// FinishSprint is POST /finish (sprints.ts:343): a draft refuses (the old
// is_draft 400); the sprint's done tasks move to project_archives (the
// label snapshots BEFORE the cascade, sprint_id kept, the
// sprint_name_snapshot) and leave dev_tasks; the tag usage follows; the
// project stamps. Re-finishing a completed sprint stays legal (idempotent).
func (s *Store) FinishSprint(ctx context.Context, userID, sprintID, now string) (int, SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return 0, SprintVerbResult{}, err
	}
	if !ok {
		return 0, SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	if sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt) == "planned" {
		return 0, SprintVerbResult{OK: false, Code: WriteInvalidInput}, nil
	}

	// The sprint's done tasks (the archive set).
	type doneRow struct {
		ID         string
		Title      string
		Priority   string
		CategoryID *string
		DoneAt     *string
		CreatedAt  string
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT id, title, priority, category_id, done_at, created_at FROM dev_tasks
                 WHERE project_id = ? AND sprint_id = ? AND status = 'done'`, sp.ProjectID, sp.ID)
	if err != nil {
		return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint tasks: %w", err)
	}
	var tasks []doneRow
	for rows.Next() {
		var t doneRow
		if err := rows.Scan(&t.ID, &t.Title, &t.Priority, &t.CategoryID, &t.DoneAt, &t.CreatedAt); err != nil {
			rows.Close()
			return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, SprintVerbResult{}, err
	}

	// The label snapshots (foldTagSnapshots — the same fold archive-done
	// uses): names + colors JSON per task, BEFORE the cascade.
	taskIDset := map[string]bool{}
	for _, t := range tasks {
		taskIDset[t.ID] = true
	}
	lrows, err := tx.QueryContext(ctx,
		`SELECT tt.task_id, tg.id, tg.name, tg.color FROM dev_task_tags tt
                 JOIN tags tg ON tg.id = tt.tag_id WHERE tt.task_id IN (SELECT id FROM dev_tasks WHERE project_id = ?)`,
		sp.ProjectID)
	if err != nil {
		return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint links: %w", err)
	}
	tagsByTask := map[string][]map[string]string{}
	var touched []string
	for lrows.Next() {
		var taskID, tagID, name, color string
		if err := lrows.Scan(&taskID, &tagID, &name, &color); err != nil {
			lrows.Close()
			return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint link scan: %w", err)
		}
		if taskIDset[taskID] {
			tagsByTask[taskID] = append(tagsByTask[taskID], map[string]string{"name": name, "color": color})
			touched = append(touched, tagID)
		}
	}
	lrows.Close()
	if err := lrows.Err(); err != nil {
		return 0, SprintVerbResult{}, err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET ended_at = ?, status = 'completed', updated_at = ? WHERE id = ?`, now, now, sp.ID); err != nil {
		return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint update: %w", err)
	}
	for _, t := range tasks {
		snap := tagsByTask[t.ID]
		if snap == nil {
			snap = []map[string]string{}
		}
		snapJSON, err := json.Marshal(snap)
		if err != nil {
			return 0, SprintVerbResult{}, err
		}
		var catID any
		if t.CategoryID != nil {
			catID = *t.CategoryID
		}
		var doneAt any
		if t.DoneAt != nil {
			doneAt = *t.DoneAt
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO project_archives (id, project_id, title, status, priority, category_id, sprint_id, done_at, original_created_at, archived_at, tags, sprint_name_snapshot)
                         VALUES (?, ?, ?, 'done', ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, sp.ProjectID, t.Title, t.Priority, catID, sp.ID, doneAt, t.CreatedAt, now, string(snapJSON), sp.Name); err != nil {
			return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint archive insert: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM dev_tasks WHERE sprint_id = ? AND status = 'done'`, sp.ID); err != nil {
		return 0, SprintVerbResult{}, fmt.Errorf("store: finish sprint delete: %w", err)
	}
	// The cascaded dev_task_tags rows dropped with the tasks — usage follows.
	if len(touched) > 0 {
		if err := refreshTagUsageTx(ctx, tx, touched); err != nil {
			return 0, SprintVerbResult{}, err
		}
	}
	if err := touchProjectTx(ctx, tx, sp.ProjectID, now); err != nil {
		return 0, SprintVerbResult{}, err
	}
	if err := sprintVerbOp(ctx, tx, sp.ID, "sprint.finish"); err != nil {
		return 0, SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return 0, SprintVerbResult{}, err
	}
	return len(tasks), SprintVerbResult{OK: true}, nil
}

// DeleteSprint is DELETE /api/sprints/:id (sprints.ts:422): active refuses
// (sprint_active), completed refuses (sprint_completed — the ROUTE's
// explicit 400); planned + paused delete with the task unassignment stamp
// (S05 gap 4) and the archive snapshot rename ("<name> (deleted)", D3).
func (s *Store) DeleteSprint(ctx context.Context, userID, sprintID, now string) (SprintVerbResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SprintVerbResult{}, err
	}
	defer tx.Rollback()

	sp, ok, err := ownedSprintFullTx(ctx, tx, userID, sprintID)
	if err != nil {
		return SprintVerbResult{}, err
	}
	if !ok {
		return SprintVerbResult{OK: false, Code: WriteNotFound}, nil
	}
	status := sprintStatusOfRow(sp.Status, sp.IsDraft, sp.EndedAt)
	if status == "active" {
		return SprintVerbResult{OK: false, Code: WriteSprintActive}, nil
	}
	if status == "completed" {
		return SprintVerbResult{OK: false, Code: WriteSprintCompletedRoute}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE dev_tasks SET sprint_id = NULL, updated_at = ? WHERE sprint_id = ?`, now, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: delete sprint unassign: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE project_archives SET sprint_name_snapshot = ?, sprint_id = NULL WHERE sprint_id = ?`,
		sp.Name+" (deleted)", sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: delete sprint snapshot rename: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sprints WHERE id = ?`, sp.ID); err != nil {
		return SprintVerbResult{}, fmt.Errorf("store: delete sprint: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "sprint.delete", EntityID: sp.ID, Payload: "",
	}); err != nil {
		return SprintVerbResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SprintVerbResult{}, err
	}
	return SprintVerbResult{OK: true}, nil
}

// sprintVerbOp enqueues a lifecycle verb op (the S13 route table's
// sprint.<verb> entities — bare id, empty payload).
func sprintVerbOp(ctx context.Context, tx *sql.Tx, sprintID, entity string) error {
	return insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: entity, EntityID: sprintID, Payload: "",
	})
}

// ---------------------------------------------------------------------------
// The strategies family
// ---------------------------------------------------------------------------

// StrategyCreateBody is createStrategySchema's validated shape (schemas.ts:144).
type StrategyCreateBody struct {
	ID          string
	Name        string
	Description string
	DescPresent bool
	Emoji       OptField
	Priority    string // "" = absent (medium default)
}

// CreateStrategy is the POST route (strategies.ts:33): the replay check
// BEFORE the name gate, the case-insensitive name uniqueness, the INSERT
// with the defaults (priority medium, status active, sort_order 0).
func (s *Store) CreateStrategy(ctx context.Context, userID, projectID string, body StrategyCreateBody, mintID func() string, now string) (string, WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", WriteOK, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return "", WriteOK, err
	} else if !ok {
		return "", WriteNotFound, nil
	}

	// The replay check (S05): BEFORE the name gate.
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx,
			`SELECT p.user_id FROM strategies st JOIN projects p ON p.id = st.project_id WHERE st.id = ?`,
			body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner != userID {
				return "", WriteIDConflict, nil
			}
			return body.ID, WriteOK, nil
		case err != sql.ErrNoRows:
			return "", WriteOK, fmt.Errorf("store: create strategy replay: %w", err)
		}
	}

	if taken, err := strategyNameTakenTx(ctx, tx, projectID, body.Name, ""); err != nil {
		return "", WriteOK, err
	} else if taken {
		return "", WriteDuplicate, nil
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}
	priority := body.Priority
	if priority == "" {
		priority = "medium"
	}
	var emojiVal any
	if body.Emoji.Present && !body.Emoji.IsNull {
		emojiVal = body.Emoji.Value
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO strategies (id, project_id, name, description, priority, status, emoji, sort_order, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, 'active', ?, 0, ?, ?)`,
		id, projectID, body.Name, body.Description, priority, emojiVal, now, now); err != nil {
		return "", WriteOK, fmt.Errorf("store: create strategy insert: %w", err)
	}
	payload, err := json.Marshal(strategyCreatePayload(body, id, projectID))
	if err != nil {
		return "", WriteOK, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "strategy.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return "", WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return "", WriteOK, err
	}
	return id, WriteOK, nil
}

// strategyCreatePayload rebuilds the drain body (the server's zod accepts
// the id — the S05 replay grammar).
func strategyCreatePayload(body StrategyCreateBody, id, projectID string) map[string]any {
	m := map[string]any{"id": id, "project_id": projectID, "name": body.Name}
	if body.DescPresent {
		m["description"] = body.Description
	}
	putOptNullish(m, "emoji", body.Emoji)
	if body.Priority != "" {
		m["priority"] = body.Priority
	}
	return m
}

// StrategyPatchBody is updateStrategySchema's validated shape (schemas.ts:153).
type StrategyPatchBody struct {
	Name        string
	NamePresent bool
	Description OptField
	Emoji       OptField
	Priority    string
	Status      string // "" = absent; active|paused|completed
}

// StrategyPatchResult carries the completion guard's arms.
type StrategyPatchResult struct {
	OK   bool
	Code WriteCode
}

// PatchStrategy is the PATCH route (strategies.ts:70): the completion guard
// (an ACTIVE sprint still serving this strategy blocks →completed), the name
// gate (self-excluded), the SET builder.
func (s *Store) PatchStrategy(ctx context.Context, userID, strategyID string, body StrategyPatchBody, now string) (StrategyPatchResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return StrategyPatchResult{}, err
	}
	defer tx.Rollback()

	var st struct {
		ID        string
		ProjectID string
		Status    string
		UpdatedAt *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT st.id, st.project_id, st.status, st.updated_at
                 FROM strategies st JOIN projects p ON p.id = st.project_id
                 WHERE st.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		strategyID, userID).Scan(&st.ID, &st.ProjectID, &st.Status, &st.UpdatedAt)
	if err == sql.ErrNoRows {
		return StrategyPatchResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return StrategyPatchResult{}, fmt.Errorf("store: owned strategy: %w", err)
	}

	// The completion guard (owner decision #9).
	if body.Status == "completed" && st.Status != "completed" {
		var one int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM sprints WHERE strategy_id = ? AND status = 'active' LIMIT 1`, st.ID).Scan(&one)
		if err == nil {
			return StrategyPatchResult{OK: false, Code: WriteStrategyActiveSprint}, nil
		}
		if err != sql.ErrNoRows {
			return StrategyPatchResult{}, fmt.Errorf("store: strategy active sprint check: %w", err)
		}
	}
	// The name gate.
	if body.NamePresent {
		if taken, err := strategyNameTakenTx(ctx, tx, st.ProjectID, body.Name, st.ID); err != nil {
			return StrategyPatchResult{}, err
		} else if taken {
			return StrategyPatchResult{OK: false, Code: WriteDuplicate}, nil
		}
	}

	sets := map[string]any{}
	if body.NamePresent {
		sets["name"] = body.Name
	}
	if body.Description.Present {
		if body.Description.IsNull {
			sets["description"] = ""
		} else {
			sets["description"] = body.Description.Value
		}
	}
	if body.Emoji.Present {
		if body.Emoji.IsNull {
			sets["emoji"] = nil
		} else {
			sets["emoji"] = body.Emoji.Value
		}
	}
	if body.Priority != "" {
		sets["priority"] = body.Priority
	}
	if body.Status != "" {
		sets["status"] = body.Status
	}
	if len(sets) == 0 {
		if err := tx.Commit(); err != nil {
			return StrategyPatchResult{}, err
		}
		return StrategyPatchResult{OK: true}, nil
	}
	sets["updated_at"] = now
	cols := make([]string, 0, len(sets))
	args := make([]any, 0, len(sets)+1)
	for col, v := range sets {
		cols = append(cols, col+" = ?")
		args = append(args, v)
	}
	args = append(args, st.ID)
	if _, err := tx.ExecContext(ctx,
		`UPDATE strategies SET `+strings.Join(cols, ", ")+` WHERE id = ?`, args...); err != nil {
		return StrategyPatchResult{}, fmt.Errorf("store: patch strategy: %w", err)
	}
	payload, err := json.Marshal(strategyPatchPayload(body))
	if err != nil {
		return StrategyPatchResult{}, err
	}
	base := ""
	if st.UpdatedAt != nil {
		base = *st.UpdatedAt
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "strategy.patch", EntityID: st.ID, Payload: string(payload), BaseUpdatedAt: base,
	}); err != nil {
		return StrategyPatchResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return StrategyPatchResult{}, err
	}
	return StrategyPatchResult{OK: true}, nil
}

func strategyPatchPayload(body StrategyPatchBody) map[string]any {
	m := map[string]any{}
	if body.NamePresent {
		m["name"] = body.Name
	}
	if body.Description.Present {
		if body.Description.IsNull {
			m["description"] = nil
		} else {
			m["description"] = body.Description.Value
		}
	}
	putOptNullish(m, "emoji", body.Emoji)
	if body.Priority != "" {
		m["priority"] = body.Priority
	}
	if body.Status != "" {
		m["status"] = body.Status
	}
	return m
}

// DeleteStrategy is the DELETE route (strategies.ts:110): the FK's ON
// DELETE SET NULL semantics run as the explicit statement (the mirror's
// doctrine — the sprints' strategy_id clears, history survives).
func (s *Store) DeleteStrategy(ctx context.Context, userID, strategyID string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT st.id FROM strategies st JOIN projects p ON p.id = st.project_id
                 WHERE st.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		strategyID, userID).Scan(&id)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: owned strategy delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sprints SET strategy_id = NULL WHERE strategy_id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete strategy unassign: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM strategies WHERE id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete strategy: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "strategy.delete", EntityID: id, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ---------------------------------------------------------------------------
// The categories family
// ---------------------------------------------------------------------------

// CatPairs is CAT_PAIRS verbatim (lib/categories.ts:15) — the 16 curated
// tiles; a pair is valid only when BOTH halves come from the same tile.
var CatPairs = [][2]string{
	{"#F0CCCC", "#682727"}, {"#F0D9CC", "#683F27"}, {"#F0E7CC", "#685727"},
	{"#ECF0CC", "#5F6827"}, {"#DEF0CC", "#476827"}, {"#D0F0CC", "#2F6827"},
	{"#CCF0D5", "#276837"}, {"#CCF0E2", "#27684F"}, {"#CCF0F0", "#276868"},
	{"#CCE2F0", "#274F68"}, {"#CCD5F0", "#273768"}, {"#D0CCF0", "#2F2768"},
	{"#DECCF0", "#472768"}, {"#ECCCF0", "#5F2768"}, {"#F0CCE7", "#682757"},
	{"#F0CCD9", "#68273F"},
}

// ValidCatPair is isValidCatPair (lib/categories.ts:38).
func ValidCatPair(fill, ink string) bool {
	f := strings.ToUpper(fill)
	i := strings.ToUpper(ink)
	for _, p := range CatPairs {
		if p[0] == f && p[1] == i {
			return true
		}
	}
	return false
}

// normCatName is normCatName (lib/categories.ts:45): trim, then fold.
func normCatName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// liveCategoryNameOwnerTx is liveNameOwner (categories.ts:60): the LIVE
// (is_archived=0) row of the CALLER's library carrying the name.
func liveCategoryNameOwnerTx(ctx context.Context, tx *sql.Tx, userID, name, excludeID string) (string, bool, error) {
	var id string
	var exclude any
	if excludeID != "" {
		exclude = excludeID
	}
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM categories WHERE user_id = ? AND lower(trim(name)) = ? AND is_archived = 0
                 AND (? IS NULL OR id != ?) LIMIT 1`,
		userID, normCatName(name), exclude, exclude).Scan(&id)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: live cat name owner: %w", err)
	}
	return id, true, nil
}

// CategoryCreateResult carries the create's outcome — the S152 inline
// create-and-enable path may find an existing row (existing=true, 200).
type CategoryCreateResult struct {
	OK       bool
	Code     WriteCode
	Extra    string // the duplicate 409's id
	ID       string
	Existing bool
}

// CreateCategory is POST /api/categories (categories.ts:101): the curated
// pair check, the trim-empty check, the LIVE duplicate refusal. The
// category create is NOT idempotent server-side (the S13 risk note) — the
// payload rides id-less; the client id stays the local coalescing address.
func (s *Store) CreateCategory(ctx context.Context, userID string, name, fill, ink string, mintID func() string, now string) (CategoryCreateResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CategoryCreateResult{}, err
	}
	defer tx.Rollback()

	if !ValidCatPair(fill, ink) {
		return CategoryCreateResult{OK: false, Code: WriteInvalidInput}, nil
	}
	n := strings.TrimSpace(name)
	if n == "" {
		return CategoryCreateResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if owner, ok, err := liveCategoryNameOwnerTx(ctx, tx, userID, n, ""); err != nil {
		return CategoryCreateResult{}, err
	} else if ok {
		return CategoryCreateResult{OK: false, Code: WriteDuplicate, Extra: owner}, nil
	}
	id := mintID()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO categories (id, user_id, name, color_fill, color_text, is_archived, created_at)
                 VALUES (?, ?, ?, ?, ?, 0, ?)`,
		id, userID, n, strings.ToUpper(fill), strings.ToUpper(ink), now); err != nil {
		return CategoryCreateResult{}, fmt.Errorf("store: create category insert: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"name": n, "color_fill": fill, "color_text": ink})
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "category.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return CategoryCreateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CategoryCreateResult{}, err
	}
	return CategoryCreateResult{OK: true, ID: id}, nil
}

// CategoryPatchResult is the rename/recolor outcome.
type CategoryPatchResult struct {
	OK   bool
	Code WriteCode
}

// PatchCategory is PATCH /api/categories/:id (categories.ts:127): LIVE rows
// only; the name's trim-empty check + duplicate gate (self-excluded); the
// pair check over the MERGED colors (either half alone rides the row's own).
func (s *Store) PatchCategory(ctx context.Context, userID, categoryID string, name, fill, ink string, namePresent, fillPresent, inkPresent bool) (CategoryPatchResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CategoryPatchResult{}, err
	}
	defer tx.Rollback()

	var cat struct {
		ID        string
		ColorFill string
		ColorText string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT id, color_fill, color_text FROM categories WHERE id = ? AND user_id = ? AND is_archived = 0`,
		categoryID, userID).Scan(&cat.ID, &cat.ColorFill, &cat.ColorText)
	if err == sql.ErrNoRows {
		return CategoryPatchResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return CategoryPatchResult{}, fmt.Errorf("store: owned category: %w", err)
	}

	sets := map[string]any{}
	if namePresent {
		n := strings.TrimSpace(name)
		if n == "" {
			return CategoryPatchResult{OK: false, Code: WriteInvalidInput}, nil
		}
		if _, dup, err := liveCategoryNameOwnerTx(ctx, tx, userID, n, cat.ID); err != nil {
			return CategoryPatchResult{}, err
		} else if dup {
			return CategoryPatchResult{OK: false, Code: WriteDuplicate}, nil
		}
		sets["name"] = n
	}
	if fillPresent || inkPresent {
		f := cat.ColorFill
		i := cat.ColorText
		if fillPresent {
			f = fill
		}
		if inkPresent {
			i = ink
		}
		if !ValidCatPair(f, i) {
			return CategoryPatchResult{OK: false, Code: WriteInvalidInput}, nil
		}
		sets["color_fill"] = strings.ToUpper(f)
		sets["color_text"] = strings.ToUpper(i)
	}
	if len(sets) == 0 {
		if err := tx.Commit(); err != nil {
			return CategoryPatchResult{}, err
		}
		return CategoryPatchResult{OK: true}, nil
	}
	cols := make([]string, 0, len(sets))
	args := make([]any, 0, len(sets)+1)
	for col, v := range sets {
		cols = append(cols, col+" = ?")
		args = append(args, v)
	}
	args = append(args, cat.ID)
	if _, err := tx.ExecContext(ctx,
		`UPDATE categories SET `+strings.Join(cols, ", ")+` WHERE id = ?`, args...); err != nil {
		return CategoryPatchResult{}, fmt.Errorf("store: patch category: %w", err)
	}
	payload := map[string]any{}
	if namePresent {
		payload["name"] = name
	}
	if fillPresent {
		payload["color_fill"] = fill
	}
	if inkPresent {
		payload["color_text"] = ink
	}
	pb, _ := json.Marshal(payload)
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "category.patch", EntityID: cat.ID, Payload: string(pb),
	}); err != nil {
		return CategoryPatchResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CategoryPatchResult{}, err
	}
	return CategoryPatchResult{OK: true}, nil
}

// ArchiveCategory is POST /api/categories/:id/archive (categories.ts:162):
// the SOFT archive — the row stays, every task keeps its category_id, the
// category merely leaves the NEW-selection surfaces.
func (s *Store) ArchiveCategory(ctx context.Context, userID, categoryID string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM categories WHERE id = ? AND user_id = ? AND is_archived = 0`, categoryID, userID).Scan(&id)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: archive category read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE categories SET is_archived = 1 WHERE id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: archive category: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "category.archive", EntityID: id, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// DeleteCategory is DELETE /api/categories/:id (categories.ts:181): the HARD
// delete — the tasks' category_id NULLs with the stamp (S05 gap 5), the
// archive snapshots' category_id NULLs (AP-27), the per-project enables
// cascade, the row goes. Works on archived rows too.
func (s *Store) DeleteCategory(ctx context.Context, userID, categoryID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM categories WHERE id = ? AND user_id = ?`, categoryID, userID).Scan(&id)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete category read: %w", err)
	}
	// The id-window cancel (the §8.3 create→delete rule, the categories'
	// shape): a delete addressed to a CLIENT-BORN id whose create is still
	// queued means the row never reached the server — cancel the whole
	// family (the create + this delete) and skip the DELETE op entirely
	// (the server minted its own uuid; the op would 404 and linger).
	var queued int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM outbox WHERE entity = 'category.create' AND entity_id = ?`, id).Scan(&queued); err == nil && queued > 0 {
		// The whole family dies: the create, the archive/patch ops, AND the
		// S152 project.category.add ops addressed to the same client id
		// (their by-name find-or-reuse would RE-CREATE the row server-side —
		// the exact leak this cancel exists to prevent).
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM outbox WHERE (entity LIKE 'category.%' OR entity = 'project.category.add') AND entity_id = ?`, id); err != nil {
			return WriteOK, fmt.Errorf("store: delete category cancel: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return WriteOK, err
		}
		return WriteOK, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE dev_tasks SET category_id = NULL, updated_at = ? WHERE category_id = ?`, now, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete category unassign: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE project_archives SET category_id = NULL WHERE category_id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete category snapshots: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM project_categories WHERE category_id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete category enables: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE id = ?`, id); err != nil {
		return WriteOK, fmt.Errorf("store: delete category: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "category.delete", EntityID: id, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// SetProjectCategories is PUT /api/projects/:id/categories
// (categories.ts:224): the whole-set replace — every id must be a LIVE
// category of the CALLER's library (a foreign id is a 400, never a
// half-applied set).
func (s *Store) SetProjectCategories(ctx context.Context, userID, projectID string, ids []string) ([]string, WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, WriteOK, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return nil, WriteOK, err
	} else if !ok {
		return nil, WriteNotFound, nil
	}
	seen := map[string]bool{}
	var uniq []string
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		uniq = append(uniq, id)
	}
	for _, id := range uniq {
		var one int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM categories WHERE id = ? AND user_id = ? AND is_archived = 0`, id, userID).Scan(&one)
		if err == sql.ErrNoRows {
			return nil, WriteInvalidInput, nil
		}
		if err != nil {
			return nil, WriteOK, fmt.Errorf("store: set categories check: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM project_categories WHERE project_id = ?`, projectID); err != nil {
		return nil, WriteOK, fmt.Errorf("store: set categories clear: %w", err)
	}
	for _, id := range uniq {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO project_categories (project_id, category_id) VALUES (?, ?)`,
			projectID, id); err != nil {
			return nil, WriteOK, fmt.Errorf("store: set categories insert: %w", err)
		}
	}

	// THE ID-WINDOW SPLIT (decision 69's doctrine, the categories' shape —
	// the S17 differential battery's own find): a set whose ids reference
	// CLIENT-BORN categories (their create still queued — the server's bare
	// POST /api/categories mints its OWN uuid, zod strips the payload's id,
	// so the client id would 400 at drain and a 400 HOLDS + STOPS every
	// round: the queue would wedge) ships the SERVER-KNOWN half through the
	// PUT and the client-born half through the S152 find-or-reuse route BY
	// NAME (POST /api/projects/:id/categories — idempotent by name, the
	// exact property the bare create lacks). The set restates the project's
	// whole truth: any queued project.category.add ops for this project are
	// canceled first (their enable is either restated by this set or
	// intentionally dropped).
	clientBorn := map[string]bool{}
	rows, err := tx.QueryContext(ctx,
		`SELECT entity_id FROM outbox WHERE entity IN ('category.create', 'project.category.add')`)
	if err != nil {
		return nil, WriteOK, fmt.Errorf("store: set categories queued reads: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, WriteOK, fmt.Errorf("store: set categories queued scan: %w", err)
		}
		clientBorn[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, WriteOK, err
	}

	// A later set supersedes the earlier adds' enables — cancel them.
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM outbox WHERE entity = 'project.category.add' AND json_extract(payload, '$.project_id') = ?`,
		projectID); err != nil {
		return nil, WriteOK, fmt.Errorf("store: set categories cancel adds: %w", err)
	}

	var serverKnown []string
	for _, id := range uniq {
		if !clientBorn[id] {
			serverKnown = append(serverKnown, id)
		}
	}
	if serverKnown == nil {
		serverKnown = []string{}
	}
	payload, _ := json.Marshal(map[string]any{"ids": serverKnown, "project_id": projectID})
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PUT", Entity: "project.categories.set", EntityID: projectID, Payload: string(payload),
	}); err != nil {
		return nil, WriteOK, err
	}
	for _, id := range uniq {
		if !clientBorn[id] {
			continue
		}
		var name, fill, ink string
		if err := tx.QueryRowContext(ctx,
			`SELECT name, color_fill, color_text FROM categories WHERE id = ?`, id).
			Scan(&name, &fill, &ink); err != nil {
			return nil, WriteOK, fmt.Errorf("store: set categories client-born read: %w", err)
		}
		addPayload, _ := json.Marshal(map[string]any{
			"name": name, "color_fill": fill, "color_text": ink, "project_id": projectID,
		})
		if err := insertOutboxTx(ctx, tx, OutboxOp{
			Op: "POST", Entity: "project.category.add", EntityID: id, ClientID: id, Payload: string(addPayload),
		}); err != nil {
			return nil, WriteOK, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, WriteOK, err
	}
	return uniq, WriteOK, nil
}

// CreateProjectCategory is the S152 inline quick-add (misc.ts:38): create
// in the caller's library AND enable on this project in one beat; a LIVE
// same-named row (the caller's own) is REUSED (enabled + returned with
// existing=true, 200).
func (s *Store) CreateProjectCategory(ctx context.Context, userID, projectID, name, fill, ink string, mintID func() string, now string) (CategoryCreateResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CategoryCreateResult{}, err
	}
	defer tx.Rollback()

	if !ValidCatPair(fill, ink) {
		return CategoryCreateResult{OK: false, Code: WriteInvalidInput}, nil
	}
	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return CategoryCreateResult{}, err
	} else if !ok {
		return CategoryCreateResult{OK: false, Code: WriteNotFound}, nil
	}
	n := strings.TrimSpace(name)
	if n == "" {
		return CategoryCreateResult{OK: false, Code: WriteInvalidInput}, nil
	}
	var existing string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM categories WHERE user_id = ? AND lower(trim(name)) = ? AND is_archived = 0 LIMIT 1`,
		userID, normCatName(n)).Scan(&existing)
	if err == nil {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO project_categories (project_id, category_id) VALUES (?, ?)`,
			projectID, existing); err != nil {
			return CategoryCreateResult{}, fmt.Errorf("store: project category enable: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return CategoryCreateResult{}, err
		}
		return CategoryCreateResult{OK: true, ID: existing, Existing: true}, nil
	}
	if err != sql.ErrNoRows {
		return CategoryCreateResult{}, fmt.Errorf("store: project category find: %w", err)
	}
	id := mintID()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO categories (id, user_id, name, color_fill, color_text, is_archived, created_at)
                 VALUES (?, ?, ?, ?, ?, 0, ?)`,
		id, userID, n, strings.ToUpper(fill), strings.ToUpper(ink), now); err != nil {
		return CategoryCreateResult{}, fmt.Errorf("store: project category insert: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO project_categories (project_id, category_id) VALUES (?, ?)`, projectID, id); err != nil {
		return CategoryCreateResult{}, fmt.Errorf("store: project category link: %w", err)
	}
	// The route's own grammar: the create + the enable ride ONE request —
	// the drain replays exactly this shape (the server's find-or-reuse arm
	// answers the idempotency the bare category create lacks).
	payload, _ := json.Marshal(map[string]any{
		"name": name, "color_fill": fill, "color_text": ink, "project_id": projectID,
	})
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.category.add", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return CategoryCreateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CategoryCreateResult{}, err
	}
	return CategoryCreateResult{OK: true, ID: id}, nil
}

// ---------------------------------------------------------------------------
// The archives shelf
// ---------------------------------------------------------------------------

// ArchiveRestoreResult carries the restore's outcome (the re-created task's
// FRESH client id + the snapshot's tag names).
type ArchiveRestoreResult struct {
	OK   bool
	Code WriteCode
	ID   string // the new dev task's client id
	Tags []string
}

// RestoreArchive is POST /api/projects/:id/archives/:aid/restore
// (archives.ts:96): the row moves back to dev_tasks as a 'done' task — the
// S14 Restore-as-new precedent (watch-out d): a FRESH client id (the
// archive row's id stays taken server-side — a same-id replay would hit the
// dev_tasks PK), the dangling category/sprint belt (AP-27), the label
// find-or-create by name, sort_order = max+1.
func (s *Store) RestoreArchive(ctx context.Context, userID, projectID, archiveID string, mintID, mintTag func() string, now string) (ArchiveRestoreResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ArchiveRestoreResult{}, err
	}
	defer tx.Rollback()

	if ok, err := ownedProjectTx(ctx, tx, userID, projectID); err != nil {
		return ArchiveRestoreResult{}, err
	} else if !ok {
		return ArchiveRestoreResult{OK: false, Code: WriteNotFound}, nil
	}
	var a struct {
		ID                string
		Title             string
		Priority          string
		CategoryID        *string
		SprintID          *string
		DoneAt            *string
		OriginalCreatedAt string
		Tags              string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT id, title, priority, category_id, sprint_id, done_at, original_created_at, tags
                 FROM project_archives WHERE id = ? AND project_id = ?`, archiveID, projectID).
		Scan(&a.ID, &a.Title, &a.Priority, &a.CategoryID, &a.SprintID, &a.DoneAt, &a.OriginalCreatedAt, &a.Tags)
	if err == sql.ErrNoRows {
		return ArchiveRestoreResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("store: archive read: %w", err)
	}

	// The AP-27 belt: keep only ids that still exist.
	if a.CategoryID != nil {
		var one int
		if err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM categories WHERE id = ?`, *a.CategoryID).Scan(&one); err == sql.ErrNoRows {
			a.CategoryID = nil
		} else if err != nil {
			return ArchiveRestoreResult{}, fmt.Errorf("store: archive cat belt: %w", err)
		}
	}
	if a.SprintID != nil {
		var one int
		if err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM sprints WHERE id = ?`, *a.SprintID).Scan(&one); err == sql.ErrNoRows {
			a.SprintID = nil
		} else if err != nil {
			return ArchiveRestoreResult{}, fmt.Errorf("store: archive sprint belt: %w", err)
		}
	}

	// The snapshot's label names (tolerating pre-0051 rows).
	var names []string
	var snap []map[string]any
	if json.Unmarshal([]byte(a.Tags), &snap) == nil {
		for _, x := range snap {
			if name, ok := x["name"].(string); ok && name != "" {
				name = JSRunesCap(name, 48)
				names = append(names, name)
			}
		}
	}

	var nextOrder int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(sort_order), -1) + 1 FROM dev_tasks WHERE project_id = ?`, projectID).Scan(&nextOrder); err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("store: archive order: %w", err)
	}

	// A nil names slice marshals as JSON null — zod's optional rejects it.
	if names == nil {
		names = []string{}
	}

	// The FRESH client id (Restore-as-new — the S14 precedent).
	id := mintID()
	var catID, sprintID, doneAt any
	if a.CategoryID != nil {
		catID = *a.CategoryID
	}
	if a.SprintID != nil {
		sprintID = *a.SprintID
	}
	if a.DoneAt != nil {
		doneAt = *a.DoneAt
	} else {
		doneAt = now
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO dev_tasks (id, project_id, title, status, priority, category_id, sprint_id, sort_order, created_at, done_at, updated_at)
                 VALUES (?, ?, ?, 'done', ?, ?, ?, ?, ?, ?, ?)`,
		id, projectID, a.Title, a.Priority, catID, sprintID, nextOrder, a.OriginalCreatedAt, doneAt, now); err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("store: archive restore insert: %w", err)
	}

	// B1 relabel: the find-or-create setTaskTags ride-along.
	if len(names) > 0 {
		if _, err := setTaskTagsTx(ctx, tx, userID, id, names, mintTag, now); err != nil {
			return ArchiveRestoreResult{}, err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM project_archives WHERE id = ? AND project_id = ?`, archiveID, projectID); err != nil {
		return ArchiveRestoreResult{}, fmt.Errorf("store: archive restore delete: %w", err)
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return ArchiveRestoreResult{}, err
	}

	// The devtask.create op (the fresh id + the snapshot's labels + the
	// project_id for pathFor); the archive row's delete rides the same tx.
	createPayload, err := json.Marshal(map[string]any{
		"id": id, "project_id": projectID, "title": a.Title, "status": "done", "priority": a.Priority,
		"tags": names,
	})
	if err != nil {
		return ArchiveRestoreResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "devtask.create", EntityID: id, ClientID: id, Payload: string(createPayload),
	}); err != nil {
		return ArchiveRestoreResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "archive.delete", EntityID: projectID + ":" + archiveID, Payload: "",
	}); err != nil {
		return ArchiveRestoreResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ArchiveRestoreResult{}, err
	}
	if names == nil {
		names = []string{}
	}
	return ArchiveRestoreResult{OK: true, ID: id, Tags: names}, nil
}

// DeleteArchive is DELETE /api/projects/:id/archives/:aid (archives.ts:140):
// the permanent delete of the shelf row.
func (s *Store) DeleteArchive(ctx context.Context, userID, projectID, archiveID string) (WriteCode, error) {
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
	res, err := tx.ExecContext(ctx,
		`DELETE FROM project_archives WHERE id = ? AND project_id = ?`, archiveID, projectID)
	if err != nil {
		return WriteOK, fmt.Errorf("store: delete archive: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return WriteNotFound, nil
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "archive.delete", EntityID: projectID + ":" + archiveID, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ---------------------------------------------------------------------------
// The screenshots metadata arms
// ---------------------------------------------------------------------------

// ScreenshotPatchBody is patchScreenshotSchema's validated shape
// (media.ts:224): caption / resolved / taskId (thumbBase64 is the S69
// object-store self-heal — an ONLINE surface, never mirrored locally).
type ScreenshotPatchBody struct {
	Caption  OptField
	Resolved *int64   // nil = absent; 0|1
	TaskID   OptField // "" = unpin; null = unpin; value = pin
}

// ownedScreenshotProjectTx resolves the shot's project through the owning
// user (ownedRecord — the projects join, rule 1).
func ownedScreenshotProjectTx(ctx context.Context, tx *sql.Tx, userID, shotID string) (string, bool, error) {
	var projectID string
	err := tx.QueryRowContext(ctx,
		`SELECT s.project_id FROM screenshots s JOIN projects p ON p.id = s.project_id
                 WHERE s.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`, shotID, userID).Scan(&projectID)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: owned screenshot: %w", err)
	}
	return projectID, true, nil
}

// PatchScreenshot is PATCH /api/screenshots/:id (media.ts:233): the caption
// / resolved / task pin — the pin must reference an OWNED task of the SAME
// project (task_not_found 404 otherwise); the project stamps.
func (s *Store) PatchScreenshot(ctx context.Context, userID, shotID string, body ScreenshotPatchBody, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	projectID, ok, err := ownedScreenshotProjectTx(ctx, tx, userID, shotID)
	if err != nil {
		return WriteOK, err
	}
	if !ok {
		return WriteNotFound, nil
	}
	if body.TaskID.Present && !body.TaskID.IsNull && body.TaskID.Value != "" {
		var one int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM dev_tasks dt JOIN projects p ON p.id = dt.project_id
                         WHERE dt.id = ? AND p.user_id = ? AND p.deleted_at IS NULL AND dt.project_id = ?`,
			body.TaskID.Value, userID, projectID).Scan(&one)
		if err == sql.ErrNoRows {
			return WriteTaskNotFound, nil
		}
		if err != nil {
			return WriteOK, fmt.Errorf("store: shot pin check: %w", err)
		}
	}
	if body.Caption.Present && !body.Caption.IsNull {
		if _, err := tx.ExecContext(ctx,
			`UPDATE screenshots SET caption = ? WHERE id = ? AND project_id = ?`,
			body.Caption.Value, shotID, projectID); err != nil {
			return WriteOK, fmt.Errorf("store: shot caption: %w", err)
		}
	}
	if body.Resolved != nil {
		if _, err := tx.ExecContext(ctx,
			`UPDATE screenshots SET resolved = ? WHERE id = ? AND project_id = ?`,
			*body.Resolved, shotID, projectID); err != nil {
			return WriteOK, fmt.Errorf("store: shot resolved: %w", err)
		}
	}
	if body.TaskID.Present {
		var target any
		if !body.TaskID.IsNull && body.TaskID.Value != "" {
			target = body.TaskID.Value
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE screenshots SET task_id = ? WHERE id = ? AND project_id = ?`,
			target, shotID, projectID); err != nil {
			return WriteOK, fmt.Errorf("store: shot pin: %w", err)
		}
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return WriteOK, err
	}
	payload := map[string]any{}
	if body.Caption.Present && !body.Caption.IsNull {
		payload["caption"] = body.Caption.Value
	}
	if body.Resolved != nil {
		payload["resolved"] = *body.Resolved
	}
	if body.TaskID.Present {
		if body.TaskID.IsNull || body.TaskID.Value == "" {
			payload["taskId"] = ""
		} else {
			payload["taskId"] = body.TaskID.Value
		}
	}
	pb, _ := json.Marshal(payload)
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "screenshot.patch", EntityID: shotID, Payload: string(pb),
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// DeleteScreenshot is DELETE /api/screenshots/:id (media.ts:334): the row
// delete + the cover clear (the projects whose cover_shot_id pointed here
// fall back to NULL) + the project stamp.
func (s *Store) DeleteScreenshot(ctx context.Context, userID, shotID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	projectID, ok, err := ownedScreenshotProjectTx(ctx, tx, userID, shotID)
	if err != nil {
		return WriteOK, err
	}
	if !ok {
		return WriteNotFound, nil
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM screenshots WHERE id = ? AND project_id = ?`, shotID, projectID); err != nil {
		return WriteOK, fmt.Errorf("store: delete shot: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET cover_shot_id = NULL WHERE cover_shot_id = ? AND user_id = ?`, shotID, userID); err != nil {
		return WriteOK, fmt.Errorf("store: delete shot cover clear: %w", err)
	}
	if err := touchProjectTx(ctx, tx, projectID, now); err != nil {
		return WriteOK, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "screenshot.delete", EntityID: shotID, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// PurgeScreenshots is DELETE /api/media/screenshots (media.ts:95): EVERY
// shot the user owns, across all projects — the gallery's Delete All (the
// remote bytes are the server's own cleanup; the row is the truth).
func (s *Store) PurgeScreenshots(ctx context.Context, userID string) (int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`DELETE FROM screenshots WHERE project_id IN (SELECT id FROM projects WHERE user_id = ?)`, userID)
	if err != nil {
		return 0, fmt.Errorf("store: purge shots: %w", err)
	}
	n, _ := res.RowsAffected()
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "media.screenshots.purge", EntityID: "all", Payload: "",
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(n), nil
}

// ---------------------------------------------------------------------------
// The project family
// ---------------------------------------------------------------------------

// ProjectCreateBody is createProjectSchema's validated shape
// (validation/schemas.ts:34).
type ProjectCreateBody struct {
	ID               string
	Title            string
	Description      string
	Type             string // "" = personal default
	Status           string // "" = spark default
	Tags             []ProjectTagSeed
	ClientName       OptField
	DueDate          OptField
	RemindersEnabled int64 // 0|1
	FolderID         OptField
}

// ProjectTagSeed is the create's optional tags array ({name, color?}) —
// exported: the local API parser constructs the seeds.
type ProjectTagSeed struct {
	Name  string
	Color string
}

// ProjectCreateResult is the create's outcome.
type ProjectCreateResult struct {
	OK        bool
	Code      WriteCode
	ID        string
	Duplicate bool
}

// CreateProject is POST /api/projects (projects/index.ts:450): the replay
// check (same user + same id → {ok:true, duplicate:true} 200; foreign →
// id_conflict), the folder resolution (spark-born only), the INSERT, the
// optional tag find-or-create links.
func (s *Store) CreateProject(ctx context.Context, userID string, body ProjectCreateBody, mintID, mintTag func() string, now string) (ProjectCreateResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ProjectCreateResult{}, err
	}
	defer tx.Rollback()

	status := body.Status
	if status == "" {
		status = "spark"
	}
	typ := body.Type
	if typ == "" {
		typ = "personal"
	}
	id := body.ID
	if id == "" {
		id = mintID()
	}

	// The replay check.
	if body.ID != "" {
		var owner string
		err := tx.QueryRowContext(ctx,
			`SELECT user_id FROM projects WHERE id = ?`, body.ID).Scan(&owner)
		switch {
		case err == nil:
			if owner == userID {
				return ProjectCreateResult{OK: true, ID: body.ID, Duplicate: true}, nil
			}
			return ProjectCreateResult{OK: false, Code: WriteIDConflict}, nil
		case err != sql.ErrNoRows:
			return ProjectCreateResult{}, fmt.Errorf("store: create project replay: %w", err)
		}
	}

	// The folder (spark-born only).
	var folderID any
	if body.FolderID.Present && !body.FolderID.IsNull && status == "spark" {
		var fid string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM spark_folders WHERE id = ? AND user_id = ?`, body.FolderID.Value, userID).Scan(&fid)
		if err == nil {
			folderID = fid
		} else if err != sql.ErrNoRows {
			return ProjectCreateResult{}, fmt.Errorf("store: create project folder: %w", err)
		}
	}

	var clientName, dueDate any
	if body.ClientName.Present && !body.ClientName.IsNull {
		clientName = body.ClientName.Value
	}
	if body.DueDate.Present && !body.DueDate.IsNull {
		dueDate = body.DueDate.Value
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO projects (id, user_id, title, description, type, status, sort_order, latest_note, reminders_enabled, client_name, due_date, folder_id, created_at, updated_at)
                 VALUES (?, ?, ?, ?, ?, ?, 0, '', ?, ?, ?, ?, ?, ?)`,
		id, userID, body.Title, body.Description, typ, status, body.RemindersEnabled, clientName, dueDate, folderID, now, now); err != nil {
		return ProjectCreateResult{}, fmt.Errorf("store: create project insert: %w", err)
	}

	// The optional tags (find-or-create per user, then link).
	var tagIDs []string
	for _, t := range body.Tags {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		color := t.Color
		if color == "" {
			color = "#f6d365"
		}
		tagID, err := findOrCreateTagTx(ctx, tx, userID, mintTag(), name, color, now)
		if err != nil {
			return ProjectCreateResult{}, err
		}
		tagIDs = append(tagIDs, tagID)
	}
	for _, tagID := range tagIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO project_tags (project_id, tag_id) VALUES (?, ?)`, id, tagID); err != nil {
			return ProjectCreateResult{}, fmt.Errorf("store: create project tag link: %w", err)
		}
	}
	if len(tagIDs) > 0 {
		if err := refreshTagUsageTx(ctx, tx, tagIDs); err != nil {
			return ProjectCreateResult{}, err
		}
	}

	payload, err := json.Marshal(projectCreatePayload(body, id))
	if err != nil {
		return ProjectCreateResult{}, err
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.create", EntityID: id, ClientID: id, Payload: string(payload),
	}); err != nil {
		return ProjectCreateResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ProjectCreateResult{}, err
	}
	return ProjectCreateResult{OK: true, ID: id}, nil
}

// projectCreatePayload rebuilds the drain body (the server's zod accepts
// the id — the S05 idempotent-create grammar).
func projectCreatePayload(body ProjectCreateBody, id string) map[string]any {
	m := map[string]any{"id": id, "title": body.Title}
	if body.Description != "" {
		m["description"] = body.Description
	}
	if body.Type != "" {
		m["type"] = body.Type
	}
	if body.Status != "" {
		m["status"] = body.Status
	}
	if body.Tags != nil {
		tags := make([]map[string]any, 0, len(body.Tags))
		for _, t := range body.Tags {
			tm := map[string]any{"name": t.Name}
			if t.Color != "" {
				tm["color"] = t.Color
			}
			tags = append(tags, tm)
		}
		m["tags"] = tags
	}
	putOpt(m, "client_name", body.ClientName)
	putOpt(m, "due_date", body.DueDate)
	if body.RemindersEnabled != 0 {
		m["reminders_enabled"] = body.RemindersEnabled
	}
	putOpt(m, "folder_id", body.FolderID)
	return m
}

// ProjectPatchBody is updateProjectSchema's validated shape
// (validation/schemas.ts:54) — the fields the Kanban surfaces send.
type ProjectPatchBody struct {
	Title            string
	TitlePresent     bool
	Description      OptField
	Status           string
	SortOrder        *int64
	LatestNote       OptField
	ArchivedState    OptField
	ClientName       OptField
	DueDate          OptField
	RemindersEnabled *int64
	FolderID         OptField
	Pinned           *bool
	CoverShotID      OptField
}

// ProjectPatchResult carries the patch's guard arms.
type ProjectPatchResult struct {
	OK   bool
	Code WriteCode
}

// PatchProject is PATCH /api/projects/:id (projects/index.ts:777): the
// folder guard (spark-only, own folders), the cover guard (one of the
// project's OWN image shots), the pinned_at stamp rule, the SET builder.
// The history-log rows are server-side only (write_helpers.go's note).
func (s *Store) PatchProject(ctx context.Context, userID, projectID string, body ProjectPatchBody, now string) (ProjectPatchResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ProjectPatchResult{}, err
	}
	defer tx.Rollback()

	var p struct {
		ID         string
		Status     string
		LatestNote string
		UpdatedAt  *string
	}
	err = tx.QueryRowContext(ctx,
		`SELECT id, status, latest_note, updated_at FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&p.ID, &p.Status, &p.LatestNote, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return ProjectPatchResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ProjectPatchResult{}, fmt.Errorf("store: owned project patch: %w", err)
	}

	// The folder guard: only while the project stays a spark.
	folderPresent := body.FolderID.Present
	if folderPresent && !body.FolderID.IsNull {
		staysSpark := p.Status == "spark" || body.Status == "spark"
		if !staysSpark {
			folderPresent = false // dropped, exactly as the route deletes the key
		} else {
			var one int
			err := tx.QueryRowContext(ctx,
				`SELECT 1 FROM spark_folders WHERE id = ? AND user_id = ?`, body.FolderID.Value, userID).Scan(&one)
			if err == sql.ErrNoRows {
				return ProjectPatchResult{OK: false, Code: WriteFolderNotFound}, nil
			}
			if err != nil {
				return ProjectPatchResult{}, fmt.Errorf("store: patch project folder: %w", err)
			}
		}
	}
	// The cover guard: one of the project's OWN image shots.
	if body.CoverShotID.Present && !body.CoverShotID.IsNull {
		var one int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM screenshots WHERE id = ? AND project_id = ? AND mime_type LIKE 'image/%'`,
			body.CoverShotID.Value, p.ID).Scan(&one)
		if err == sql.ErrNoRows {
			return ProjectPatchResult{OK: false, Code: WriteShotNotFound}, nil
		}
		if err != nil {
			return ProjectPatchResult{}, fmt.Errorf("store: patch project cover: %w", err)
		}
	}

	sets := map[string]any{}
	if body.TitlePresent {
		sets["title"] = body.Title
	}
	if body.Description.Present {
		if body.Description.IsNull {
			sets["description"] = ""
		} else {
			sets["description"] = body.Description.Value
		}
	}
	if body.Status != "" {
		sets["status"] = body.Status
	}
	if body.SortOrder != nil {
		sets["sort_order"] = *body.SortOrder
	}
	if body.LatestNote.Present {
		if body.LatestNote.IsNull {
			sets["latest_note"] = ""
		} else {
			sets["latest_note"] = body.LatestNote.Value
		}
	}
	if body.ArchivedState.Present {
		if body.ArchivedState.IsNull {
			sets["archived_state"] = nil
		} else {
			sets["archived_state"] = body.ArchivedState.Value
		}
	}
	if body.ClientName.Present {
		if body.ClientName.IsNull {
			sets["client_name"] = nil
		} else {
			sets["client_name"] = body.ClientName.Value
		}
	}
	if body.DueDate.Present {
		if body.DueDate.IsNull {
			sets["due_date"] = nil
		} else {
			sets["due_date"] = body.DueDate.Value
		}
	}
	if body.RemindersEnabled != nil {
		sets["reminders_enabled"] = *body.RemindersEnabled
	}
	if folderPresent {
		if body.FolderID.IsNull {
			sets["folder_id"] = nil
		} else {
			sets["folder_id"] = body.FolderID.Value
		}
	}
	// S161 spec #5: pinned is a SERVER-stamped boolean.
	if body.Pinned != nil {
		if *body.Pinned {
			sets["pinned_at"] = now
		} else {
			sets["pinned_at"] = nil
		}
	}
	if body.CoverShotID.Present {
		if body.CoverShotID.IsNull {
			sets["cover_shot_id"] = nil
		} else {
			sets["cover_shot_id"] = body.CoverShotID.Value
		}
	}
	if len(sets) == 0 {
		if err := tx.Commit(); err != nil {
			return ProjectPatchResult{}, err
		}
		return ProjectPatchResult{OK: true}, nil
	}
	sets["updated_at"] = now
	cols := make([]string, 0, len(sets))
	args := make([]any, 0, len(sets)+2)
	for col, v := range sets {
		cols = append(cols, col+" = ?")
		args = append(args, v)
	}
	args = append(args, p.ID, userID)
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET `+strings.Join(cols, ", ")+` WHERE id = ? AND user_id = ?`, args...); err != nil {
		return ProjectPatchResult{}, fmt.Errorf("store: patch project: %w", err)
	}
	payload, err := json.Marshal(projectPatchPayload(body, folderPresent))
	if err != nil {
		return ProjectPatchResult{}, err
	}
	base := ""
	if p.UpdatedAt != nil {
		base = *p.UpdatedAt
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "PATCH", Entity: "project.patch", EntityID: p.ID, Payload: string(payload), BaseUpdatedAt: base,
	}); err != nil {
		return ProjectPatchResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ProjectPatchResult{}, err
	}
	return ProjectPatchResult{OK: true}, nil
}

// projectPatchPayload rebuilds the PATCH body the drain ships (only the
// keys the body carried — the server's SET builder walks Object.entries).
func projectPatchPayload(body ProjectPatchBody, folderPresent bool) map[string]any {
	m := map[string]any{}
	if body.TitlePresent {
		m["title"] = body.Title
	}
	putOpt(m, "description", body.Description)
	if body.Status != "" {
		m["status"] = body.Status
	}
	if body.SortOrder != nil {
		m["sort_order"] = *body.SortOrder
	}
	putOpt(m, "latest_note", body.LatestNote)
	putOpt(m, "archived_state", body.ArchivedState)
	putOpt(m, "client_name", body.ClientName)
	putOpt(m, "due_date", body.DueDate)
	if body.RemindersEnabled != nil {
		m["reminders_enabled"] = *body.RemindersEnabled
	}
	if folderPresent {
		putOpt(m, "folder_id", body.FolderID)
	}
	if body.Pinned != nil {
		m["pinned"] = *body.Pinned
	}
	putOpt(m, "cover_shot_id", body.CoverShotID)
	return m
}

// ProjectLifecycleResult is the lifecycle arms' outcome.
type ProjectLifecycleResult struct {
	OK       bool
	Code     WriteCode
	Archived *bool // the archive/unarchive answers' flag
}

// ProjectArchive is POST /api/projects/:id/archive (index.ts:953): the
// parked-not-deleted archive — already-archived refuses (409).
func (s *Store) ProjectArchive(ctx context.Context, userID, projectID, now string) (ProjectLifecycleResult, error) {
	return s.projectArchivedState(ctx, userID, projectID, now, "project.archive", "offline")
}

// ProjectUnarchive is POST /api/projects/:id/unarchive (index.ts:977).
func (s *Store) ProjectUnarchive(ctx context.Context, userID, projectID, now string) (ProjectLifecycleResult, error) {
	return s.projectArchivedState(ctx, userID, projectID, now, "project.unarchive", "online")
}

// projectArchivedState is the archive/unarchive shape: the guard (the
// archive arm refuses an already-archived row), the transition, the verb op.
func (s *Store) projectArchivedState(ctx context.Context, userID, projectID, now, entity, toState string) (ProjectLifecycleResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ProjectLifecycleResult{}, err
	}
	defer tx.Rollback()

	var archivedState *string
	err = tx.QueryRowContext(ctx,
		`SELECT archived_state FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&archivedState)
	if err == sql.ErrNoRows {
		return ProjectLifecycleResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ProjectLifecycleResult{}, fmt.Errorf("store: project lifecycle read: %w", err)
	}
	if entity == "project.archive" && archivedState != nil && *archivedState == "offline" {
		return ProjectLifecycleResult{OK: false, Code: WriteAlreadyArchived}, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET archived_state = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		toState, now, projectID, userID); err != nil {
		return ProjectLifecycleResult{}, fmt.Errorf("store: project %s: %w", entity, err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: entity, EntityID: projectID, Payload: "",
	}); err != nil {
		return ProjectLifecycleResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ProjectLifecycleResult{}, err
	}
	arch := toState == "offline"
	return ProjectLifecycleResult{OK: true, Archived: &arch}, nil
}

// ProjectRevive is POST /api/projects/:id/revive (index.ts:920): the halted
// (awaiting_dev) row returns to the caller's chosen status; the archived
// state clears.
func (s *Store) ProjectRevive(ctx context.Context, userID, projectID, status, now string) (ProjectLifecycleResult, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ProjectLifecycleResult{}, err
	}
	defer tx.Rollback()

	var pStatus string
	err = tx.QueryRowContext(ctx,
		`SELECT status FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&pStatus)
	if err == sql.ErrNoRows || (err == nil && pStatus != "awaiting_dev") {
		return ProjectLifecycleResult{OK: false, Code: WriteNotFound}, nil
	}
	if err != nil {
		return ProjectLifecycleResult{}, fmt.Errorf("store: project revive read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET status = ?, archived_state = NULL, updated_at = ? WHERE id = ? AND user_id = ?`,
		status, now, projectID, userID); err != nil {
		return ProjectLifecycleResult{}, fmt.Errorf("store: project revive: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"status": status})
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.revive", EntityID: projectID, Payload: string(payload),
	}); err != nil {
		return ProjectLifecycleResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ProjectLifecycleResult{}, err
	}
	return ProjectLifecycleResult{OK: true}, nil
}

// ProjectSoftDelete is DELETE /api/projects/:id (index.ts:852): the default
// arm — the soft delete to trash (deleted_at stamps). The spark force=1
// hard-delete arm is a web-only confirm path (the island never sends force)
// and rides Lane C.
func (s *Store) ProjectSoftDelete(ctx context.Context, userID, projectID, now string) (bool, WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, WriteOK, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, WriteNotFound, nil
	}
	if err != nil {
		return false, WriteOK, fmt.Errorf("store: project delete read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET deleted_at = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, now, projectID, userID); err != nil {
		return false, WriteOK, fmt.Errorf("store: project soft delete: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "DELETE", Entity: "project.delete", EntityID: projectID, Payload: "",
	}); err != nil {
		return false, WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return false, WriteOK, err
	}
	return true, WriteOK, nil // soft: true
}

// ProjectRestore is POST /api/projects/:id/restore (index.ts:892): only a
// row actually IN trash restores (AP-31 — every sibling surface 404s).
func (s *Store) ProjectRestore(ctx context.Context, userID, projectID, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var deletedAt *string
	err = tx.QueryRowContext(ctx,
		`SELECT deleted_at FROM projects WHERE id = ? AND user_id = ?`, projectID, userID).Scan(&deletedAt)
	if err == sql.ErrNoRows || (err == nil && deletedAt == nil) {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: project restore read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET deleted_at = NULL, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, projectID, userID); err != nil {
		return WriteOK, fmt.Errorf("store: project restore: %w", err)
	}
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.restore", EntityID: projectID, Payload: "",
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ProjectNote is POST /api/projects/:id/note (index.ts:1007): the
// where-left-off note (latest_note).
func (s *Store) ProjectNote(ctx context.Context, userID, projectID, note, now string) (WriteCode, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return WriteNotFound, nil
	}
	if err != nil {
		return WriteOK, fmt.Errorf("store: project note read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET latest_note = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		note, now, projectID, userID); err != nil {
		return WriteOK, fmt.Errorf("store: project note: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"note": note})
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.note", EntityID: projectID, Payload: string(payload),
	}); err != nil {
		return WriteOK, err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, err
	}
	return WriteOK, nil
}

// ProjectCheckIn is POST /api/projects/:id/check-in (index.ts:1047, the P&T
// pack's Session 3 twin): the dedicated project page's own successful ENTRY
// fires this exactly once per page load (the island project-page.js's
// afterSwap once-guard) — task edits, board moves, notes and background
// refreshes never do. The write touches ONLY last_checked_at: a check-in is
// not a content change, so updated_at (the recents/activity ordering + the
// sync content delta's watermark) must stay untouched. No journal entry for
// the same reason. The op drains to the server's own route (the server
// re-stamps with ITS drain-time now — the cloud stays the source of truth,
// and the project_checkins whole set converges it back on the next pull).
// The stamp answers as the second return, so the localapi twin can mirror
// the server's {ok:true, lastCheckedAt} response shape byte-exact.
func (s *Store) ProjectCheckIn(ctx context.Context, userID, projectID, now string) (WriteCode, string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return WriteOK, "", err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, userID).Scan(&one)
	if err == sql.ErrNoRows {
		return WriteNotFound, "", nil
	}
	if err != nil {
		return WriteOK, "", fmt.Errorf("store: project check-in read: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE projects SET last_checked_at = ? WHERE id = ? AND user_id = ?`,
		now, projectID, userID); err != nil {
		return WriteOK, "", fmt.Errorf("store: project check-in: %w", err)
	}
	// No payload: the server's route ignores the body and stamps its own now
	// (the idempotent replay belt — every drain of a queued check-in is a
	// fresh, harmless re-stamp). The ProjectNote insertOutboxTx recipe.
	if err := insertOutboxTx(ctx, tx, OutboxOp{
		Op: "POST", Entity: "project.checkin", EntityID: projectID, Payload: "{}",
	}); err != nil {
		return WriteOK, "", err
	}
	if err := tx.Commit(); err != nil {
		return WriteOK, "", err
	}
	return WriteOK, now, nil
}

// msToISO renders a JS epoch-ms instant as the ISO string the server stamps
// (new Date(ms).toISOString()).
func msToISO(ms float64) string {
	sec := int64(ms / 1000)
	nsec := int64(math.Mod(ms, 1000) * 1e6)
	return time.Unix(sec, nsec).UTC().Format("2006-01-02T15:04:05.000Z")
}
