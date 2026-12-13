package store

// The outbox v2 drain vocabulary + the coalescing enqueue (spec §8.3, session
// S13). The v2 column set and the raw FIFO primitive (EnqueueOutbox) landed in
// S12 with the state column born 'pending' and NO vocabulary — this file is
// the vocabulary's owner plus the Lane B write path's enqueue entry point.
//
// The three coalescing rules, verbatim from spec §8.3:
//
//      several reorders of one list collapse to the last (a reorder restates the
//        WHOLE list order — intermediate member patches don't matter, so an
//        earlier queued reorder of the same list can never matter either);
//      create → edit → delete of a never-synced item cancels out (the create is
//        still queued ⇒ the item never reached the server ⇒ the whole family of
//        queued ops for that item is moot — drop them and enqueue nothing);
//      consecutive patches to one entity merge into one patch with later-field-
//        wins (consecutive FOR THAT ENTITY: any other queued op for the same
//        item between them — a status verb, a tag op — breaks mergeability, and
//        ops for OTHER entities in between never did).
//
// EnqueueOutbox (S12) stays the raw append primitive the drain tests use;
// EnqueueCoalesced is what the local write path (S15+) calls. Both produce
// byte-identical rows for the plain case (no earlier op to coalesce against).

import (
        "context"
        "database/sql"
        "encoding/json"
        "fmt"
        "strings"
)

// Outbox row states — S13's vocabulary for the state column (decision 50's
// note made S13 the owner; a closed CHECK would be a later additive
// migration, not taken — the column stays open like the server's enums).
//
// Completion is still DELETION (DropOutbox) — the states name a standing
// row's station, and 'dead' is the ONE state that survives indefinitely:
//
//      pending   queued work. Birth state; also where held entries live — retry
//                eligibility derives from attempts + the loop's backoff, not from a
//                separate 'held' state (kept out on purpose: fewer transitions to
//                keep honest, and the DrainResult already counts Held).
//      inflight  mid-send right now. Set at send start; a crash mid-send leaves
//                it here, and RequeueInflight sweeps it back to pending at boot —
//                safe to replay unconditionally because creates replay
//                idempotently (the S05 server contract: same user + same id →
//                200 same body).
//      dead      dead-lettered after OutboxMaxAttempts 5xx failures. Skipped by
//                NextOutbox (the queue never wedges on it) but KEPT: the Sync
//                sheet's "failed (Retry)" affordance (spec §8.5) needs the row,
//                and RetryOutbox revives it (attempts → 0, state → pending).
const (
        OutboxStatePending  = "pending"
        OutboxStateInflight = "inflight"
        OutboxStateDead     = "dead"
)

// RequeueInflight sweeps every inflight row back to pending — the boot-time
// crash recovery. A row left inflight by a killed process has an UNKNOWN
// outcome (the write may have landed); replaying is safe NOW because creates
// are idempotent and every other op kind is a patch/delete whose replay is
// either idempotent by construction (reorder, tag add/remove, dep add — the
// server's INSERT OR IGNORE / UPDATE-no-op arms) or last-writer-wins by the
// §8.4 merge rules. Returns the number of rows swept (0 in the normal boot).
func (s *Store) RequeueInflight(ctx context.Context) (int64, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        res, err := s.db.ExecContext(ctx,
                `UPDATE outbox SET state = ? WHERE state = ?`, OutboxStatePending, OutboxStateInflight)
        if err != nil {
                return 0, fmt.Errorf("store: requeue inflight outbox: %w", err)
        }
        n, _ := res.RowsAffected()
        return n, nil
}

// SetOutboxState names a standing row's station (the drain marks inflight at
// send start and dead on the dead-letter verdict). No validation beyond the
// caller's own — the drain owns the state machine.
func (s *Store) SetOutboxState(ctx context.Context, seq int64, state string) error {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        if _, err := s.db.ExecContext(ctx,
                `UPDATE outbox SET state = ? WHERE seq = ?`, state, seq); err != nil {
                return fmt.Errorf("store: set outbox %d state %q: %w", seq, state, err)
        }
        return nil
}

// MarkOutboxAttemptState is the drain's attempt recorder: attempts++,
// last_error set ("" clears to NULL), and the row's state named in the same
// UPDATE — returning the NEW attempts count so the caller can rule on the
// dead-letter ceiling without a re-read. The plain MarkOutboxAttempt (S12)
// stays for compat; this is the v2 drain's arm.
func (s *Store) MarkOutboxAttemptState(ctx context.Context, seq int64, errMsg, state string) (int64, error) {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        var le any
        if errMsg != "" {
                le = errMsg
        }
        if _, err := s.db.ExecContext(ctx,
                `UPDATE outbox SET attempts = attempts + 1, last_error = ?, state = ? WHERE seq = ?`,
                le, state, seq); err != nil {
                return 0, fmt.Errorf("store: mark outbox attempt %d: %w", seq, err)
        }
        var attempts int64
        if err := s.db.QueryRowContext(ctx, `SELECT attempts FROM outbox WHERE seq = ?`, seq).Scan(&attempts); err != nil {
                return 0, fmt.Errorf("store: mark outbox attempt %d re-read: %w", seq, err)
        }
        return attempts, nil
}

// RetryOutbox revives a dead-lettered row — the Sync sheet's Retry button
// (spec §8.5 "failed (Retry)"): state → pending, attempts → 0, last_error →
// NULL. Reviving a non-dead row is a no-op reset of its scars (harmless; the
// sheet only offers Retry on dead rows).
func (s *Store) RetryOutbox(ctx context.Context, seq int64) error {
        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        if _, err := s.db.ExecContext(ctx,
                `UPDATE outbox SET state = ?, attempts = 0, last_error = NULL WHERE seq = ?`,
                OutboxStatePending, seq); err != nil {
                return fmt.Errorf("store: retry outbox %d: %w", seq, err)
        }
        return nil
}

// ListOutbox returns the queued rows in FIFO order, filtered by state when
// states are given (the Sync sheet's pending + dead listing).
func (s *Store) ListOutbox(ctx context.Context, states ...string) ([]OutboxEntry, error) {
        q := `SELECT seq, entity, op, entity_id, client_id, payload, base_updated_at, attempts, last_error, created_at, state
              FROM outbox`
        args := []any{}
        if len(states) > 0 {
                q += ` WHERE state IN (` + strings.TrimSuffix(strings.Repeat("?,", len(states)), ",") + `)`
                for _, st := range states {
                        args = append(args, st)
                }
        }
        q += ` ORDER BY seq ASC`
        rows, err := s.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, fmt.Errorf("store: list outbox: %w", err)
        }
        defer rows.Close()
        var out []OutboxEntry
        for rows.Next() {
                var e OutboxEntry
                if err := rows.Scan(&e.Seq, &e.Entity, &e.Op, &e.EntityID, &e.ClientID, &e.Payload, &e.BaseUpdatedAt,
                        &e.Attempts, &e.LastError, &e.CreatedAt, &e.State); err != nil {
                        return nil, fmt.Errorf("store: list outbox scan: %w", err)
                }
                out = append(out, e)
        }
        return out, rows.Err()
}

// splitEntity splits an outbox entity name into family + verb on the LAST
// dot: "devtask.patch" → ("devtask", "patch"); "devtask.tag.remove" →
// ("devtask.tag", "remove") — sub-resource verbs never collide with the
// parent resource's create/patch/delete (family "devtask.tag" ≠ "devtask").
func splitEntity(entity string) (family, verb string, ok bool) {
        i := strings.LastIndex(entity, ".")
        if i <= 0 || i == len(entity)-1 {
                return "", "", false
        }
        return entity[:i], entity[i+1:], true
}

// EnqueueCoalesced appends one mutation through the §8.3 coalescing rules
// (the header block). It is the Lane B write path's enqueue (S15+); the raw
// append primitive stays EnqueueOutbox. All rule work happens in ONE
// transaction with writeMu held, so the queue is never observed mid-coalesce.
//
// Enforces the v2 enqueue contract up front: creates MUST carry the
// client-generated id (both as ClientID and inside the payload's "id" — the
// idempotent-replay belt; a create without it cannot replay safely after an
// unknown transport outcome and is refused loudly here, at the write path,
// instead of failing quietly at drain time).
func (s *Store) EnqueueCoalesced(ctx context.Context, op OutboxOp) error {
        family, verb, ok := splitEntity(op.Entity)
        if !ok {
                return fmt.Errorf("store: enqueue %q: entity must be <family>.<verb>", op.Entity)
        }
        if err := validateEnqueue(op, family, verb); err != nil {
                return err
        }
        if verb == "create" && op.EntityID == "" {
                op.EntityID = op.ClientID // the item's canonical address
        }

        s.writeMu.Lock()
        defer s.writeMu.Unlock()
        tx, err := s.db.BeginTx(ctx, nil)
        if err != nil {
                return err
        }
        defer tx.Rollback() // no-op after a successful Commit
        canceled, err := coalesceTx(ctx, tx, op, family, verb)
        if err != nil {
                return err
        }
        if !canceled {
                if err := insertOutboxTx(ctx, tx, op); err != nil {
                        return err
                }
        }
        return tx.Commit()
}

// validateEnqueue is the v2 enqueue contract (the create-must-carry-id rule).
// The sadhana quick-add verb (S20) is a create in disguise — its route mints
// the same idempotent-replay grammar, so the belt covers it too.
func validateEnqueue(op OutboxOp, family, verb string) error {
        if verb == "create" || verb == "quickadd" {
                if op.ClientID == "" {
                        return fmt.Errorf("store: enqueue %s: creates must carry a client-generated id", op.Entity)
                }
                if !payloadCarriesID(op.Payload, op.ClientID) {
                        return fmt.Errorf("store: enqueue %s: the payload must carry the client id as \"id\"", op.Entity)
                }
        }
        return nil
}

// coalesceTx runs the §8.3 coalescing rules over the outbox INSIDE a caller's
// transaction (writeMu held by the caller — EnqueueCoalesced or one of the
// S16 write cores, whose mirror applies + enqueue must land atomically).
// A "delete" of a never-synced item returns canceled=true: the caller drops
// the op entirely (the whole family was moot).
func coalesceTx(ctx context.Context, tx *sql.Tx, op OutboxOp, family, verb string) (canceled bool, err error) {
        switch verb {
        case "delete", "purge":
                // "purge" (S23's vault_note.purge) rides the delete class: a
                // never-synced item's hard delete cancels its whole family and
                // ships nothing — the server never saw the row, and its own
                // tombstone write happens when a REAL purge op drains.
                // create → … → delete of a never-synced item cancels out. The create
                // still being queued (dead-lettered included — a dead create is just
                // as un-landed) means the item never reached the server; every queued
                // op of its family is moot. Sub-resource rows (tag/dep links) carry
                // composite entity_ids and never match — the S16 write cores cancel
                // them for their own items (cancelDevTaskSubOps); a stray one drains
                // to a 404 and drops.
                var createSeq sql.NullInt64
                err := tx.QueryRowContext(ctx,
                        `SELECT seq FROM outbox WHERE entity = ? AND entity_id = ? LIMIT 1`,
                        family+".create", op.EntityID).Scan(&createSeq)
                switch {
                case err == sql.ErrNoRows:
                        // already-synced item (or never created here) — a real delete
                case err != nil:
                        return false, fmt.Errorf("store: coalesce delete lookup: %w", err)
                default:
                        if _, err := tx.ExecContext(ctx,
                                `DELETE FROM outbox WHERE entity LIKE ? AND entity_id = ?`,
                                family+".%", op.EntityID); err != nil {
                                return false, fmt.Errorf("store: coalesce cancel %s %s: %w", family, op.EntityID, err)
                        }
                        return true, nil // the delete itself is NOT enqueued — canceled out
                }

        case "patch":
                // Consecutive patches to one entity merge (later field wins). The
                // merge target is the LAST queued op for this item, and only if that
                // op is itself a patch of the same family — anything else for the
                // item in between (a status verb, the create) breaks consecutiveness
                // and the new patch appends. Dead rows are never merge targets (a
                // dead patch does not drain; merging into it would swallow the edit).
                var lastEntity, lastPayload string
                var lastSeq int64
                err := tx.QueryRowContext(ctx,
                        `SELECT entity, seq, payload FROM outbox
                         WHERE entity LIKE ? AND entity_id = ? AND state != ?
                         ORDER BY seq DESC LIMIT 1`,
                        family+".%", op.EntityID, OutboxStateDead).Scan(&lastEntity, &lastSeq, &lastPayload)
                if err == nil && lastEntity == family+".patch" {
                        merged, mergeable := mergePatchPayloads(lastPayload, op.Payload)
                        if mergeable {
                                var base any
                                if op.BaseUpdatedAt != "" {
                                        base = op.BaseUpdatedAt
                                }
                                if _, err := tx.ExecContext(ctx,
                                        `UPDATE outbox SET payload = ?, base_updated_at = ? WHERE seq = ?`,
                                        merged, base, lastSeq); err != nil {
                                        return false, fmt.Errorf("store: coalesce patch merge %s %s: %w", family, op.EntityID, err)
                                }
                                return true, nil // merged — nothing appends
                        }
                        // Unmergeable payloads (not both JSON objects) — append instead.
                } else if err != nil && err != sql.ErrNoRows {
                        return false, fmt.Errorf("store: coalesce patch lookup: %w", err)
                }

        case "reorder", "set", "clear":
                // Several reorders of one list collapse to the last — and the same
                // argument carries the whole-set verbs (project.categories.set
                // restates the project's whole category set) and the S20 clear verbs
                // (sadhana_archive.clear / sadhana_recur.clear restate the whole
                // ABSENCE — an earlier queued clear of the same list can never matter:
                // the new one removes at least everything the old one did). An earlier
                // queued op of the same verb + list can never matter: the new one
                // restates everything it said. Dead rows collapse too (a dead reorder
                // of this list is superseded, not retried).
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM outbox WHERE entity = ? AND entity_id = ?`,
                        op.Entity, op.EntityID); err != nil {
                        return false, fmt.Errorf("store: coalesce %s collapse: %w", verb, err)
                }

        case "sync":
                // M17 (the canvas round's document-table conflict model): a later
                // canvas_element.sync of the SAME element restates everything the
                // earlier one said — the payload is the element's FULL state and the
                // server's own LWW compares the client-supplied updated_at, so an
                // earlier queued full-state batch of the same element can never
                // matter. The web's own queue.js rides the same law (one IndexedDB
                // row per edit; the flush's newest-per-id dedupe on the server).
                // Dead rows collapse too (a dead sync is superseded, not retried).
                if _, err := tx.ExecContext(ctx,
                        `DELETE FROM outbox WHERE entity = ? AND entity_id = ?`,
                        op.Entity, op.EntityID); err != nil {
                        return false, fmt.Errorf("store: coalesce sync collapse: %w", err)
                }
        }
        return false, nil
}

// cancelDevTaskSubOps is the S16 write path's half of the delete-cancel
// contract (the S13 note: composite entity_ids never match the family
// cancel): a task leaving the board makes its queued link ops moot — the
// tag adds/removes and dep adds/removes addressed to it. THREE address
// shapes matter: the bare task id (the tag/dep ADD verbs), the "T:…"
// composites (the REMOVE verbs), and the BLOCKER-side dep adds — their
// entity_id is the BLOCKED task but the payload's blocker_id names the
// deleted one; when the delete cancels a never-synced create, that op
// would drain to a 400 (ownedTask fails on the never-created blocker) and
// a 400 holds + STOPS every round — the queue would wedge. Dep adds
// referencing a SERVER-known task ship before the delete in FIFO and the
// cascade cleans them server-side, but canceling them loses nothing (the
// delete's cascade removes the edge anyway). UUIDs contain no colons, so
// the LIKE arms cannot cross-match. Runs INSIDE the caller's transaction.
func cancelDevTaskSubOps(ctx context.Context, tx *sql.Tx, taskID string) error {
        // 'devtask.%.%' matches ONLY the sub-resource families (devtask.tag.* /
        // devtask.dep.*) — the item's own create/patch/delete ops (ONE dot)
        // stay for the family cancel to rule on (the create→delete cancel-out
        // must see the create to cancel BOTH).
        if _, err := tx.ExecContext(ctx,
                `DELETE FROM outbox WHERE entity LIKE 'devtask.%.%' AND (
                   entity_id = ? OR entity_id LIKE ? OR entity_id LIKE ?)`,
                taskID, escapeLike(taskID)+":%", "%:"+escapeLike(taskID)); err != nil {
                return fmt.Errorf("store: cancel sub-ops %s: %w", taskID, err)
        }
        // The blocker-side dep adds: the payload names the deleted task.
        if _, err := tx.ExecContext(ctx,
                `DELETE FROM outbox WHERE entity = 'devtask.dep.add' AND json_extract(payload, '$.blocker_id') = ?`,
                taskID); err != nil {
                return fmt.Errorf("store: cancel blocker-side deps %s: %w", taskID, err)
        }
        return nil
}

// escapeLike neutralizes a literal for a LIKE pattern (uuids never carry %
// or _, but the belt is one line).
func escapeLike(s string) string {
        r := strings.NewReplacer("%", "\\%", "_", "\\_")
        return r.Replace(s)
}

// insertOutboxTx is the shared plain INSERT (EnqueueOutbox's shape, the
// 'pending' birth state) usable inside a caller's transaction.
func insertOutboxTx(ctx context.Context, tx *sql.Tx, op OutboxOp) error {
        var clientID, baseUpdatedAt any
        if op.ClientID != "" {
                clientID = op.ClientID
        }
        if op.BaseUpdatedAt != "" {
                baseUpdatedAt = op.BaseUpdatedAt
        }
        if _, err := tx.ExecContext(ctx,
                `INSERT INTO outbox (entity, op, entity_id, client_id, payload, base_updated_at, created_at, state)
                 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
                op.Entity, op.Op, op.EntityID, clientID, op.Payload, baseUpdatedAt, nowISO(), OutboxStatePending); err != nil {
                return fmt.Errorf("store: enqueue %s %s: %w", op.Op, op.EntityID, err)
        }
        return nil
}

// payloadCarriesID reports whether the payload JSON carries id == clientID
// (the S05 idempotent-create grammar: the server accepts the optional id and
// replays the same row for the same user).
func payloadCarriesID(payload, clientID string) bool {
        if payload == "" {
                return false
        }
        var body map[string]any
        if err := json.Unmarshal([]byte(payload), &body); err != nil {
                return false
        }
        return body["id"] == clientID
}

// mergePatchPayloads overlays later onto earlier, top-level field by field
// (later wins; an explicit null in later clears the field — PATCH semantics).
// Both payloads must decode as JSON objects; anything else is unmergeable
// and the caller appends instead (never a data loss).
func mergePatchPayloads(earlier, later string) (string, bool) {
        if earlier == "" || later == "" {
                return "", false
        }
        var a, b map[string]any
        if err := json.Unmarshal([]byte(earlier), &a); err != nil {
                return "", false
        }
        if err := json.Unmarshal([]byte(later), &b); err != nil {
                return "", false
        }
        for k, v := range b {
                a[k] = v
        }
        out, err := json.Marshal(a) // map marshal = deterministic sorted keys
        if err != nil {
                return "", false
        }
        return string(out), true
}
