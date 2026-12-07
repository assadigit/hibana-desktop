package ui

import (
	"context"
	"fmt"
	"time"

	hibanasync "hibana/desktop/internal/sync"
)

// THE MANUAL SYNC BINDING (S217 — v0.1.6): the island's #db-sync-button →
// the Go round (engine.SyncRound), with the modal proving every transition
// live. This file is the BRIDGE HALF only — the busy guard, the deadline,
// the emit relay, and the wire mapping; the choreography lives in
// internal/sync/round.go, the shell's wiring in main.go:
//
//	SetSyncEmit → EventsEmit hibana:sync-progress {step, state, detail}
//	SetSyncRun  → engine.SyncRound + the session outcome → NotifyAuthLost
//	             (the login card reopens ABOVE the modal)
//
// The internal/sync package imports aliased hibanasync — this package also
// uses the stdlib sync (the API struct's Mutex), so the names would collide.

// syncDeadline bounds one manual round. It equals the relogin wait cap by
// design: the drain's 401 path may legitimately WAIT for the user to sign
// back in via the login card (§10's re-auth-then-retry-once), and a sync
// that covers a re-login is a SUCCESS, not a timeout. A VAR so the timeout
// branch is testable in milliseconds.
var syncDeadline = 10 * time.Minute

// SetSyncRun wires the round runner (main.go: engine.SyncRound + the session
// outcome's NotifyAuthLost). Without it SyncNow resolves as not-wired — the
// modal's own "The desktop bridge is not wired — restart the app." panel.
func (a *API) SetSyncRun(fn func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error)) {
	a.syncMu.Lock()
	a.syncRun = fn
	a.syncMu.Unlock()
}

// SetSyncEmit wires the transition relay (main.go: EventsEmit
// "hibana:sync-progress" {step, state, detail} — js/desktop-sync.js paints
// the step rows live).
func (a *API) SetSyncEmit(fn func(step, state, detail string)) {
	a.syncMu.Lock()
	a.syncEmit = fn
	a.syncMu.Unlock()
}

// SyncNow is the binding the sync button calls (click-time resolution in
// js/desktop-sync.js — no arguments, so there is nothing hostile to
// validate). The busy guard makes the round single-flight: a second click
// while one runs resolves {code:"busy"} (the modal's own busy panel), and
// the guard RE-ARMS on every exit path — success, failure, or timeout —
// so a finished round can always start a new one.
func (a *API) SyncNow() (hibanasync.RoundOutcome, error) {
	if !a.syncBusy.CompareAndSwap(false, true) {
		return hibanasync.RoundOutcome{Code: "busy"}, nil
	}
	defer a.syncBusy.Store(false) // the re-arm: every exit path unguards

	a.syncMu.Lock()
	run := a.syncRun
	emitFn := a.syncEmit
	a.syncMu.Unlock()
	if run == nil {
		// Not wired (tests / a shell that never wired the round) — reject
		// the JS promise; the modal's onReject shows its not-wired panel.
		return hibanasync.RoundOutcome{}, fmt.Errorf("bridge: sync: not wired")
	}

	ctx, cancel := context.WithTimeout(context.Background(), syncDeadline)
	defer cancel()

	relay := func(step hibanasync.Step, state hibanasync.State, detail string) {
		if emitFn != nil {
			emitFn(string(step), string(state), detail)
		}
	}
	out, err := run(ctx, relay)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			// The honest timeout: the round ran out of its 10-minute window
			// (a relogin that never came, a stuck request). The red panel
			// offers Try again — nothing was lost; the outbox keeps its ops.
			return hibanasync.RoundOutcome{Code: hibanasync.OutcomeError, Message: "the sync round timed out — try again"}, nil
		}
		return hibanasync.RoundOutcome{Code: hibanasync.OutcomeError, Message: err.Error()}, nil
	}
	return out, nil
}

// --- THE S14 SYNC SHEET BINDINGS (spec §8.5) -------------------------------
//
// The sheet's data surface: one snapshot (SyncStatus) the JS paints on
// modal open + after every round, and the three actions — RetryOutboxOp
// (a dead op's revive), ResolveConflictAction ("restore" = Restore-as-new
// with a fresh client id through the coalescing enqueue; "discard" = drop
// the local copy + its queued ops). The engine is wired once by the shell
// (SetSyncEngine); before that the bindings resolve their honest
// not-wired shapes.

// SetSyncEngine wires the sheet's engine (the shell's own engine — the
// same one the round and the loop drive; one truth).
func (a *API) SetSyncEngine(e *hibanasync.Engine) {
	a.syncMu.Lock()
	a.syncEngine = e
	a.syncMu.Unlock()
}

// syncEngineLocked reads the wired engine under the lock.
func (a *API) syncEngineLocked() *hibanasync.Engine {
	a.syncMu.Lock()
	defer a.syncMu.Unlock()
	return a.syncEngine
}

// SyncStatus is the sheet's snapshot binding: the scopes' last sync times,
// the per-area counts, the named held ops, the dead ops (the Retry list),
// and the unresolved conflicts ("Needs your attention"). A nil engine
// resolves an empty snapshot (the honest not-wired sheet — nothing
// invented).
func (a *API) SyncStatus() (hibanasync.SheetStatus, error) {
	e := a.syncEngineLocked()
	if e == nil {
		return hibanasync.SheetStatus{}, fmt.Errorf("bridge: sync sheet: not wired")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return e.SheetStatus(ctx)
}

// OutboxStatus is the tracker re-base's binding (decision 60, S16): the
// standing outbox work as one snapshot — the waiting/failed op counts plus
// the BOARD CARDS the queued devtask-family ops own. The quiet line, the
// Sync button's count badge and the per-card badges repaint from it (the
// JS overlay in desktop-sync.js), refreshed by the hibana:outbox event.
func (a *API) OutboxStatus() (hibanasync.OutboxSnapshot, error) {
	e := a.syncEngineLocked()
	if e == nil {
		return hibanasync.OutboxSnapshot{}, fmt.Errorf("bridge: sync sheet: not wired")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return e.OutboxCards(ctx)
}

// RetryOutboxOp revives one dead op (the sheet's Retry button).
func (a *API) RetryOutboxOp(seq int64) error {
	e := a.syncEngineLocked()
	if e == nil {
		return fmt.Errorf("bridge: sync sheet: not wired")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := e.RetryOp(ctx, seq); err != nil {
		return err
	}
	// The revived op ships now (not on the cadence): the sheet's action
	// completes visibly — one drain round, the queue's own rules.
	_, _ = e.SyncSheetNow(ctx)
	return nil
}

// ResolveConflictAction runs one conflict's sheet action: "restore"
// (Restore-as-new — a fresh client id, the create enqueued, the verdict
// carrying the new id) or "discard" (the local copy + queued ops go). The
// restore's create ships immediately (the same drain nudge Retry uses).
func (a *API) ResolveConflictAction(id int64, action string) (string, error) {
	e := a.syncEngineLocked()
	if e == nil {
		return "", fmt.Errorf("bridge: sync sheet: not wired")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	switch action {
	case "restore":
		newID, err := e.RestoreConflictAction(ctx, id)
		if err != nil {
			return "", err
		}
		_, _ = e.SyncSheetNow(ctx) // the restored item ships now
		return newID, nil
	case "discard":
		if err := e.DiscardConflictAction(ctx, id); err != nil {
			return "", err
		}
		return "", nil
	default:
		return "", fmt.Errorf("bridge: sync sheet: unknown action %q (want restore|discard)", action)
	}
}
