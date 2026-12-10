package sync

// THE SYNC SHEET'S STATUS SURFACE (S14 — spec §8.5): the engine-side reads
// behind the ui bindings — one snapshot for the sheet's sections (last
// sync time, per-area counts, the NAMED held ops, the dead ops with Retry,
// the "Needs your attention" list) plus the two conflict actions
// (RestoreConflictAction / DiscardConflictAction live in pull.go).
//
// The per-item badges and the Sync button's count badge stay the island's
// tracker (sync-state.js — the live-edit states, ONE source with the
// button); this snapshot is the OUTBOX + conflicts truth (the queued
// work's standing state, read from the store). The two surfaces meet in
// the sheet: the round's verdict names held/dead/conflicted work, the
// sheet lists it with actions.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"hibana/desktop/internal/store"
)

// SheetOp is one standing outbox row as the sheet lists it (the held and
// the dead lists share the shape).
type SheetOp struct {
	Seq       int64  `json:"seq"`
	Entity    string `json:"entity"`
	EntityID  string `json:"entityId"`
	Op        string `json:"op"`
	Attempts  int64  `json:"attempts"`
	LastError string `json:"lastError,omitempty"`
	State     string `json:"state"`
}

// Name renders "entity entityId" — the round's own naming convention.
func (o SheetOp) Name() string { return o.Entity + " " + o.EntityID }

// SheetConflict is one unresolved "Needs your attention" row.
type SheetConflict struct {
	ID         int64  `json:"id"`
	Entity     string `json:"entity"`
	EntityID   string `json:"entityId"`
	Reason     string `json:"reason"`
	Title      string `json:"title,omitempty"` // a human label off the local copy
	DetectedAt string `json:"detectedAt"`
}

// SheetArea is one offline area's counts (plain language: "Kanban — 128
// cards, 2 changes waiting").
type SheetArea struct {
	Area    string `json:"area"` // kanban | todo | notes | ideas
	Rows    int64  `json:"rows"`
	Pending int64  `json:"pending"` // queued ops of the area's families
}

// SheetScope is one scope's pull bookkeeping as the sheet states it.
type SheetScope struct {
	Scope          string `json:"scope"`
	LastSyncAt     string `json:"lastSyncAt,omitempty"` // "" = never pulled
	LastServerTime string `json:"lastServerTime,omitempty"`
}

// SheetStatus is the whole snapshot (the ui.SyncStatus binding's wire
// shape — additive fields only, the JS ignores unknowns).
type SheetStatus struct {
	LastSyncAt string          `json:"lastSyncAt,omitempty"` // the newest scope's success
	Scopes     []SheetScope    `json:"scopes"`
	Areas      []SheetArea     `json:"areas"`
	Projects   int64           `json:"projects"` // live mirror rows (the switcher's count)
	PendingOps []SheetOp       `json:"pendingOps"`
	DeadOps    []SheetOp       `json:"deadOps"`
	Conflicts  []SheetConflict `json:"conflicts"`
	// Media is the S25 upload queue's own PENDING+INFLIGHT count (M4/G11 —
	// the media-lane polish): the sheet paints "N image upload(s) waiting"
	// beside the areas so queued uploads are visible in the sheet exactly
	// like the badge and the quiet line. Dead media rows do NOT count here
	// (the badge's failed count already owns them — the two queues' retry
	// classes stay separate; a seq collision between the tables must never
	// route a sheet Retry at the wrong row).
	Media int64 `json:"media"`
}

// areaOfFamilies maps the outbox entity families to the sheet's areas
// (decision 54's vocabulary; the four-area split of spec §8.5).
var areaOfFamilies = map[string]string{
	"devtask": "kanban", "project": "kanban", "sprint": "kanban", "strategy": "kanban",
	"tag": "kanban", "category": "kanban", "archive": "kanban", "screenshot": "kanban",
	"sadhana_task": "todo", "quick_note": "notes", "note_folder": "notes",
	"vault_note": "notes", "spark_folder": "ideas",
}

// SheetStatus builds the snapshot (one store read per list; the counts are
// SQLite COUNTs — always cheap).
func (e *Engine) SheetStatus(ctx context.Context) (SheetStatus, error) {
	var out SheetStatus

	// The scopes' bookkeeping (the last-sync line is the newest success).
	newest := ""
	for _, scope := range SyncScopes {
		row := SheetScope{Scope: scope}
		if st, ok, err := e.store.GetSyncState(ctx, scope); err == nil && ok {
			if st.LastSuccessAt != nil {
				row.LastSyncAt = *st.LastSuccessAt
				if row.LastSyncAt > newest {
					newest = row.LastSyncAt
				}
			}
			if st.LastServerTime != nil {
				row.LastServerTime = *st.LastServerTime
			}
		}
		out.Scopes = append(out.Scopes, row)
	}
	out.LastSyncAt = newest

	// Per-area rows + projects.
	tasks, _ := e.store.CountRows(ctx, "dev_tasks")
	todo, _ := e.store.CountRows(ctx, "sadhana_tasks")
	quick, _ := e.store.CountRows(ctx, "quick_notes")
	vault, _ := e.store.CountRows(ctx, "vault_notes")
	sparks, _ := e.store.CountSparks(ctx)
	out.Areas = []SheetArea{
		{Area: "kanban", Rows: tasks},
		{Area: "todo", Rows: todo},
		{Area: "notes", Rows: quick + vault},
		{Area: "ideas", Rows: sparks},
	}
	live, _ := e.store.CountLiveProjects(ctx)
	out.Projects = live

	// The standing outbox rows (pending + inflight = held; dead = the Retry
	// list), named per the round's convention, with the area pending counts.
	pending := map[string]int64{}
	listOps := func(states ...string) []SheetOp {
		rows, err := e.store.ListOutbox(ctx, states...)
		if err != nil {
			return nil
		}
		ops := make([]SheetOp, 0, len(rows))
		for _, r := range rows {
			op := SheetOp{Seq: r.Seq, Entity: r.Entity, EntityID: r.EntityID, Op: r.Op,
				Attempts: r.Attempts, State: r.State}
			if r.LastError != nil {
				op.LastError = *r.LastError
			}
			ops = append(ops, op)
			if family, _, ok := splitEntityFamily(r.Entity); ok {
				if area := areaOfFamilies[family]; area != "" {
					pending[area]++
				}
			}
		}
		return ops
	}
	out.PendingOps = listOps(store.OutboxStatePending, store.OutboxStateInflight)
	out.DeadOps = listOps(store.OutboxStateDead)
	for i := range out.Areas {
		out.Areas[i].Pending = pending[out.Areas[i].Area]
	}

	// The conflicts ("Needs your attention"), titled from the local copy.
	if rows, err := e.store.ListConflicts(ctx); err == nil {
		for _, c := range rows {
			sc := SheetConflict{ID: c.ID, Entity: c.Entity, EntityID: c.EntityID,
				Reason: c.Reason, DetectedAt: c.DetectedAt}
			var body map[string]any
			if err := json.Unmarshal([]byte(c.LocalPayload), &body); err == nil {
				if t, ok := body["title"].(string); ok && t != "" {
					sc.Title = t
				}
			}
			out.Conflicts = append(out.Conflicts, sc)
		}
	}
	// THE S25 MEDIA QUEUE's pending count (M4/G11 — the media-lane polish):
	// the sheet's own visibility arm — the badge and the quiet line read the
	// same truth through OutboxSnapshot.MediaWaiting below.
	if mrows, merr := e.store.ListMediaQueue(ctx, store.MediaQueueStatePending, store.MediaQueueStateInflight); merr == nil {
		out.Media = int64(len(mrows))
	}
	return out, nil
}

// OutboxCard is one board card's queued-work state (the tracker re-base's
// overlay — decision 60: with writes flowing through the outbox, the
// per-card badges read the QUEUE's truth, not the live-edit tracker alone).
type OutboxCard struct {
	ID    string `json:"id"`
	State string `json:"state"` // waiting | failed
}

// OutboxSnapshot is the outbox-changed event's payload shape: the standing
// ops' counts (waiting = pending + inflight; failed = dead — the Retry list)
// plus the BOARD cards those ops own (the devtask family's items: the
// task-addressed verbs and composites, the links' task parts, and every id
// a queued reorder restates). Non-card families (labels, sprints,
// strategies, projects) count toward the numbers but own no card — their
// surfaces are the sheet's.
type OutboxSnapshot struct {
	Waiting int `json:"waiting"`
	Failed  int `json:"failed"`
	// Media is the S25 upload queue's own pending+inflight+dead count (the
	// offline image queue rides a table of its own — the JSON outbox's
	// counts alone would hide it; the probe + the sheet's quiet line read
	// the one honest "queued work" truth).
	Media int `json:"media"`
	// MediaWaiting is the queue's PENDING+INFLIGHT half (M4/G11): the count
	// the badge and the quiet line ADD to waiting — dead media rows already
	// count in Failed above, so a single whole-count here would double-count
	// them. The S25 `media` field keeps its original whole-queue semantics
	// (the media probe pins it); additive fields only, the JS ignores
	// unknowns.
	MediaWaiting int          `json:"mediaWaiting"`
	Cards        []OutboxCard `json:"cards"`
}

// OutboxCards builds the snapshot (one listing read; the mapping is pure).
func (e *Engine) OutboxCards(ctx context.Context) (OutboxSnapshot, error) {
	rows, err := e.store.ListOutbox(ctx, store.OutboxStatePending, store.OutboxStateInflight, store.OutboxStateDead)
	if err != nil {
		return OutboxSnapshot{}, fmt.Errorf("sync: outbox cards: %w", err)
	}
	var out OutboxSnapshot
	add := func(id, state string) {
		if id == "" {
			return
		}
		out.Cards = append(out.Cards, OutboxCard{ID: id, State: state})
	}
	for _, r := range rows {
		// The CARD state speaks the badge renderer's own vocabulary
		// (chip-render.js: pending/syncing/failed/synced). The S18 E2E
		// caught the original "waiting" word falling through the renderer's
		// normalization to the SYNCED look — an offline-queued card painted
		// as confirmed-synced, the exact lie the badges exist to prevent.
		state := "pending"
		if r.State == store.OutboxStateDead {
			state = "failed"
			out.Failed++
		} else {
			out.Waiting++
		}
		family, verb, ok := splitEntityFamily(r.Entity)
		if !ok {
			continue
		}
		switch family {
		case "devtask":
			switch verb {
			case "create", "patch", "delete":
				add(r.EntityID, state) // the item's own address
			case "reorder":
				var body struct {
					IDs []string `json:"ids"`
				}
				if err := json.Unmarshal([]byte(r.Payload), &body); err == nil {
					for _, id := range body.IDs {
						add(id, state)
					}
				}
			}
		case "devtask.tag", "devtask.dep":
			// The link families: the ADD verbs carry the BARE task id; the
			// REMOVE verbs the "taskId:…" composite (the task part maps).
			if strings.Contains(r.EntityID, ":") {
				if a, _, ok := splitID(r.EntityID); ok {
					add(a, state)
				}
			} else {
				add(r.EntityID, state)
			}
		}
	}
	// THE S25 MEDIA QUEUE's own count (the offline upload queue rides its
	// own table — decision 104): the snapshot's Waiting/Failed numbers stay
	// the JSON outbox's own; the Media field carries the queued uploads so
	// the probe + the sheet see the WHOLE queued-work truth. A dead media
	// row counts into Failed as well (the sheet's Retry owns it).
	if mrows, merr := e.store.ListMediaQueue(ctx, store.MediaQueueStatePending, store.MediaQueueStateInflight, store.MediaQueueStateDead); merr == nil {
		for _, mr := range mrows {
			out.Media++
			if mr.State == store.MediaQueueStateDead {
				out.Failed++
			} else {
				out.MediaWaiting++
			}
		}
	}
	return out, nil
}

// RetryOp revives one dead outbox row (the sheet's Retry button —
// RetryOutbox: attempts → 0, state → pending, scars cleared).
func (e *Engine) RetryOp(ctx context.Context, seq int64) error {
	return e.store.RetryOutbox(ctx, seq)
}

// splitEntityFamily is the store's splitEntity over the sync package's
// names (family + verb on the LAST dot).
func splitEntityFamily(entity string) (family, verb string, ok bool) {
	i := strings.LastIndex(entity, ".")
	if i <= 0 || i == len(entity)-1 {
		return "", "", false
	}
	return entity[:i], entity[i+1:], true
}

// SyncSheetNow runs a FULL round immediately (M4/G12 — the sheet's
// post-action nudge): a Retry revives a dead op, a Restore enqueues a
// create — and the sheet's own action now PULLS TOO, exactly like the
// cadence round's shape. The rationale is the audit's G12: a dead op almost
// always means the server moved (the 5xx window, the deleted-while-edited
// race) — shipping the revived op without the pull left the mirror's rows
// stale until the next cadence tick, so the sheet's user saw "landed" while
// the board behind them still carried the old truth. The round is the
// loop-round shape: the delta pull, the chrome refresh, then BOTH drains in
// the SyncRound order (the media queue included — a restored item's
// pending banner upload ships in the same nudge). Pull errors ride the
// summary (the caller relays a 401 through NotifyAuthLost — the engine
// cannot reach the bridge); the hard error stays the store/queue-read class
// the drain has always owned.
func (e *Engine) SyncSheetNow(ctx context.Context) (SheetRoundResult, error) {
	var out SheetRoundResult
	pulls, errs := e.PullAll(ctx)
	out.PullErrs = errs
	for _, p := range pulls {
		out.Pulled += p.Upserted + p.Deleted
		if p.Fallback {
			out.Pulled += p.FallbackBoards
		}
	}
	_ = e.RefreshChrome(ctx)
	res, err := e.Drain(ctx)
	out.Drain = res
	if err != nil {
		return out, fmt.Errorf("sync: sheet drain: %w", err)
	}
	mres, merr := e.DrainMedia(ctx)
	out.Media = mres
	if merr != nil {
		return out, fmt.Errorf("sync: sheet media drain: %w", merr)
	}
	return out, nil
}

// SheetRoundResult is the sheet-nudge round's summary (M4/G12): the drain
// verdicts (the JSON outbox + the media queue) plus the pull's own rows and
// errors so the caller can relay a 401 the same way the loop does.
type SheetRoundResult struct {
	Pulled   int              // rows that moved (the delta pull)
	PullErrs []error          // the pull's errors (a 401 relays to the login card)
	Drain    DrainResult      // the JSON outbox's verdict
	Media    MediaDrainResult // the upload queue's verdict
}
