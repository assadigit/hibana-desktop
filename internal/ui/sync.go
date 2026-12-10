package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"hibana/desktop/internal/api"
	hibanasync "hibana/desktop/internal/sync"
)

// THE MANUAL SYNC BINDING (S217 — v0.1.6): the island's #db-sync-button →
// the Go round (engine.SyncRound), with the modal proving every transition
// live. This file is the BRIDGE HALF only — the busy guard, the deadline,
// the emit relay, and the wire mapping; the choreography lives in
// internal/sync/round.go, the shell's wiring in main.go:
//
//      SetSyncEmit → EventsEmit hibana:sync-progress {step, state, detail}
//      SetSyncRun  → engine.SyncRound + the session outcome → NotifyAuthLost
//                   (the login card reopens ABOVE the modal)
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

// --- THE M4 WAKE BINDING (offline-1to1 Phase 1: G10 + G11) -----------------
//
// desktop-wake.js (all six island pages) binds the WebView's own `online`
// and `focus` events to SyncWake: online → the loop runs a FULL round the
// moment the network is back (held outbox work converges without a Sync
// press); focus → a full round throttled Go-side to ≥30s since the last
// (the JS side stays stateless — the throttle's clock lives beside the
// rounds it gates, in the loop). The kind allow-list is the hostile-input
// law: anything else is a rejected promise the wake file's own catch
// swallows; the write wake NEVER crosses this bridge (it rides the local
// registry's SetOnWrite hook in-process, where every Lane B write already
// fires).

// SetSyncWake wires the loop relay (main.go: loop.Wake — the only path the
// WebView's events reach the sync loop).
func (a *API) SetSyncWake(fn func(kind string)) {
	a.syncMu.Lock()
	a.syncWake = fn
	a.syncMu.Unlock()
}

// wakeKinds is the binding's allow-list (the errBadTheme discipline).
func wakeKinds() map[string]hibanasync.WakeKind {
	return map[string]hibanasync.WakeKind{
		string(hibanasync.WakeOnline): hibanasync.WakeOnline,
		string(hibanasync.WakeFocus):  hibanasync.WakeFocus,
	}
}

// SyncWake is the binding desktop-wake.js calls with 'online' | 'focus'.
func (a *API) SyncWake(kind string) error {
	k, ok := wakeKinds()[kind]
	if !ok {
		return errBadWake
	}
	a.syncMu.Lock()
	fn := a.syncWake
	a.syncMu.Unlock()
	if fn == nil {
		// Not wired (tests / a shell that never wired the loop) — the
		// honest not-wired verdict, never a silent pretend-wake.
		return fmt.Errorf("bridge: sync wake: not wired")
	}
	fn(string(k))
	return nil
}

// errBadWake keeps the invalid-kind path out of fmt (and the JS console
// gets Wails' rejected-promise shape — the errBadLanguage precedent).
var errBadWake = &wakeError{}

type wakeError struct{}

func (*wakeError) Error() string { return "bridge: sync wake: unknown kind" }

// --- THE CADENCE BINDINGS (M4/D-02 — the settings row) ---------------------
//
// The Sync section's cadence row ("Auto-sync every N minutes", 1–60,
// default 5 — the contract's own number): SyncCadence reads the persisted
// row so the sheet paints the input from the ONE truth; SetSyncCadence
// validates 1–60, persists through the shell's hook (the meta row
// sync.pull_every_minutes — the SetThemePersist precedent; the store's
// SetMeta carries busy_timeout from Open, decision 122's law), and WAKES
// the loop so the new cadence takes effect without a restart. The loop's
// re-read closes the loop: one row, one ticker, one truth.

// SyncCadenceResult is what SyncCadence resolves to JS: the live minutes.
type SyncCadenceResult struct {
	Minutes int    `json:"minutes"`
	Message string `json:"message,omitempty"` // the honest not-wired note
}

// SetSyncCadenceResult is what SetSyncCadence resolves to JS (the
// SetLanguageResult shape — {ok:false, message} on a refusal, never a
// rejected promise for a merely-invalid number).
type SetSyncCadenceResult struct {
	OK      bool   `json:"ok"`
	Minutes int    `json:"minutes,omitempty"`
	Message string `json:"message,omitempty"`
}

// SetCadenceAccess wires the settings row's three seats (main.go): the read
// (the meta row, normalized), the persist (mirror.SetMeta), and the wake
// (loop.Wake(WakeCadence)). nil = the honest not-wired verdicts.
func (a *API) SetCadenceAccess(read func() int, persist func(minutes int) error, wake func()) {
	a.settingsMu.Lock()
	a.cadenceRead, a.cadencePersist, a.cadenceWake = read, persist, wake
	a.settingsMu.Unlock()
}

// cadenceSeats snapshots the three hooks under the settings lock.
func (a *API) cadenceSeats() (read func() int, persist func(minutes int) error, wake func()) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.cadenceRead, a.cadencePersist, a.cadenceWake
}

// SyncCadence reports the persisted cadence in whole minutes (the sheet
// paints the row's input from this read).
func (a *API) SyncCadence() (SyncCadenceResult, error) {
	read, _, _ := a.cadenceSeats()
	if read == nil {
		return SyncCadenceResult{Minutes: hibanasync.DefaultCadenceMinutes,
			Message: "The sync cadence is not wired — restart the app."}, nil
	}
	return SyncCadenceResult{Minutes: read()}, nil
}

// SetSyncCadence is the cadence row's write: the 1–60 gate (D-02's range —
// the settings row's own error line carries the refusal), the persist, the
// wake. The value is a UI number, not hostile text — a refusal resolves
// {ok:false} like SetLanguage's failed write, never a rejected promise.
func (a *API) SetSyncCadence(minutes int) (SetSyncCadenceResult, error) {
	if minutes < hibanasync.MinCadenceMinutes || minutes > hibanasync.MaxCadenceMinutes {
		return SetSyncCadenceResult{
			Message: "Enter a number between 1 and 60.",
		}, nil
	}
	_, persist, wake := a.cadenceSeats()
	if persist == nil {
		return SetSyncCadenceResult{
			Message: "The sync cadence is not wired — restart the app.",
		}, nil
	}
	if err := persist(minutes); err != nil {
		return SetSyncCadenceResult{Message: "Couldn't save the cadence — try again."}, nil
	}
	if wake != nil {
		wake()
	}
	return SetSyncCadenceResult{OK: true, Minutes: minutes}, nil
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
	// M4/G12: the sheet's nudge is a FULL round now (pull + both drains),
	// so the deadline moves to ResolveConflictAction's 2-minute budget —
	// the drain's 401 relogin seam may legitimately WAIT for the user to
	// sign back in through the card (§10's re-auth-then-retry), and a 30s
	// window would abort mid-relogin.
	ctx, cancel := context.WithTimeout(context.Background(), sheetRoundDeadline)
	defer cancel()
	if err := e.RetryOp(ctx, seq); err != nil {
		return err
	}
	// The revived op ships on the FULL round (not on the cadence): the
	// sheet's action completes visibly — the pull refreshes the stale rows
	// the dead-op window left behind, the drains ship the revived op.
	res, err := e.SyncSheetNow(ctx)
	a.relaySheetPull401(res.PullErrs)
	if err != nil {
		return err
	}
	return nil
}

// sheetRoundDeadline bounds one sheet action's full round (the
// ResolveConflictAction precedent — the relogin-wait budget).
const sheetRoundDeadline = 2 * time.Minute

// relaySheetPull401 walks a sheet round's pull errors for the session
// verdict — the same relay the cadence loop's own rounds carry (a 401
// reopens the login card ABOVE the sheet; the relogin seam resumes the
// drain when the user signs back in).
func (a *API) relaySheetPull401(errs []error) {
	for _, er := range errs {
		var se *api.StatusError
		if errors.As(er, &se) && se.Status == http.StatusUnauthorized {
			a.NotifyAuthLost("sheet-pull-401")
			return
		}
	}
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
		// M4/G12: the restored item ships on the FULL round — the pull
		// refreshes the stale rows behind the conflict, the drains ship the
		// restored create (and any pending media of its own).
		res, serr := e.SyncSheetNow(ctx)
		a.relaySheetPull401(res.PullErrs)
		_ = serr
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
