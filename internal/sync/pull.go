package sync

// THE DELTA PULL ENGINE (S14 — SYNC.md §1–§4, spec §8.4's pull half).
// One scope at a time: GET /api/sync/changes with the watermark minus the
// CLIENT-side 5-second overlap (the server filters strictly and never
// widens the window — §1), walk the cursor pages repeating the SAME scope
// and since (a disagreeing cursor is a 400 — the cursor belongs to ONE
// pull), apply every page in ONE transaction each, and store server_time
// as the watermark ONLY after the last page (the apply writes it inside
// the final page's own transaction).
//
// ETag/304 (§3): page 1 of a scope's pull is the cadence poll — the
// validator persisted from the last identical request rides If-None-Match
// (the api.Client's etag store, seeded from sync_state.last_etag; the
// ETag covers the DATA payload, so an unchanged world answers 304 and the
// watermark stands). Continuation pages never carry one.
//
// The 404 fallback (§6 / spec §8.2.5): an older deploy has no route — the
// kanban/projects scopes fall back to the v1-era full-board pulls
// (SyncOnce); the todo/notes/ideas scopes have no v1 shape to fall back
// on (their tables were never served whole-board) and the scope simply
// records fallback-unsupported — the areas stay unpulled, exactly as they
// were before the endpoint existed.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// newClientID mints the client-generated UUID the idempotent-create
// contract rides (S05: same user + same id → 200 same body). The library
// generator always produces the RFC 4122 variant nibble — the RECON §15.3
// lesson (synthetic ids without it 400 at the server's zod gate).
func newClientID() string { return uuid.NewString() }

// SyncScopes is SYNC.md §2's scope vocabulary (the endpoint's csv). M13 (the
// clients round's desktop half): the sixth `clients` scope arrived APPENDED
// LAST — the server's own canonical order (hibana-source delta.ts's
// SYNC_SCOPES), decision 149b's contract: every pre-M13 desktop's explicit
// five-scope pulls and cursors stay valid verbatim, and the new scope rides
// the tail. M16 (the reports round's desktop half): the seventh `reports`
// scope arrives APPENDED LAST-LAST — the same contract one rung further
// (every pre-M16 desktop's explicit six-scope pulls and cursors stay valid
// verbatim; the server's append order is the law). Both M13's and M16's
// scopes are DELTA-ONLY (M13: tasks + payments; M16: hurdles + backlog_docs;
// no whole-table sets ride either) and honor the omission law — an absent
// collection in a page means "no change", never "empty set".
// M17 (the canvas round's desktop half): the eighth `canvas` scope arrives
// APPENDED LAST-LAST-LAST — the same contract one more rung (every pre-M17
// desktop's explicit seven-scope pulls and cursors stay valid verbatim).
// Delta-only too (canvas_elements alone — user_id direct-scoped, both boards
// riding the one table; no whole-table sets).
// M22 (the mirror-v12 round's desktop half): the ninth `detail` scope arrives
// APPENDED LAST-LAST-LAST-LAST — the same contract one more rung (every
// pre-M22 desktop's explicit eight-scope pulls and cursors stay valid
// verbatim). Delta-only too: THREE delta collections — links +
// screenshots + project_history_log (the project-detail family's fold,
// decision 66's named revisit closed under the owner's written approval
// D-158) — with the dual-serve finding's shape: screenshots ALSO rides the
// kanban whole set (S15), and both serves carry the same updated_at stamp
// key, so the whole-set refresh and this delta agree on the row's LWW key.
// THE TWIN PORT (WEB-8..WEB-12): the tenth `scratch` + the eleventh
// `linkdump` scopes arrive APPENDED LAST, in the server's own canonical
// order (hibana-source delta.ts's SYNC_SCOPES at the pin: scratch tenth,
// linkdump last — the D-W2-1/D-W3-3 appended-scope law one rung further;
// every pre-port desktop's explicit nine-scope pulls and cursors stay
// valid verbatim). `scratch` is the ONE-row whole family (scratch_papers,
// the 0081 LWW + revision pair the applier consumes); `linkdump` is
// delta-only (link_dumps — id keyset + updated_at + the hard-DELETE
// tombstones).
var SyncScopes = []string{"projects", "kanban", "todo", "notes", "ideas", "clients", "reports", "canvas", "detail", "scratch", "linkdump"}

// overlapWindow is the spec §8.2.4 CLIENT-side 5-second overlap: the pull
// sends since = watermark − 5s, so clock/commit skew between the server's
// writers cannot hide a row stamped inside the window. Rows land
// idempotently, so the re-fetched window is free.
const overlapWindow = 5 * time.Second

// maxPullPages bounds one pull's page walk (a defensive ceiling — the
// server's cursor walk is finite; a bug that looped pages must fail loudly
// instead of spinning forever).
const maxPullPages = 2000

// changesPage is one wire page (SYNC.md §1's response shape; unknown keys
// are ignored per §6).
type changesPage struct {
	ServerTime string                      `json:"server_time"`
	Upserts    map[string][]map[string]any `json:"upserts"`
	Tombstones []store.DeltaTombstone      `json:"tombstones"`
	NextCursor *string                     `json:"next_cursor"`
}

// ScopePull is one scope's pull verdict (the round's and the sheet's
// counts ride these).
type ScopePull struct {
	Scope           string
	Applied         bool     // pages landed (the watermark advanced)
	NotModified     bool     // a 304 — nothing changed, the watermark stands
	Fallback        bool     // a 404 → the v1 full-board pulls ran
	FallbackBoards  int      // boards the v1 fallback pulled live (its "rows moved")
	NoFallback      bool     // a 404 on a scope with no v1 shape (todo/notes/ideas)
	Pages           int      // pages fetched (1 for a 304)
	Upserted        int      // delta rows upserted (rebases included)
	SetRows         int      // whole-set rows carried by the sets
	Deleted         int      // rows removed by tombstones
	Tombstones      int      // tombstones processed
	SkippedDirty    int      // rows kept local (an unsynced outbox entry owns them)
	Conflicts       []string // delete-vs-edit rows now in conflicts ("entity id")
	ChangedOnServer []string // locally-dirty items the server moved past their base
}

// errPullWrapped carries a pull error with its scope; Unwrap keeps the
// *api.StatusError chain reachable (the round and the loop branch on 401).
type errPullWrapped struct {
	scope string
	err   error
}

func (e *errPullWrapped) Error() string {
	return "sync: delta pull " + e.scope + ": " + e.err.Error()
}

func (e *errPullWrapped) Unwrap() error { return e.err }

// errDelta404 reports the endpoint's absence (the 404 → fallback signal,
// spec §8.2.5) — PullAll owns the fallback policy.
var errDelta404 = errors.New("sync: the delta endpoint is not present on this deploy (404)")

// PullAll runs one pull per scope (projects, kanban, todo, notes, ideas,
// clients).
// Errors are collected per scope — one broken scope must not stop the
// others (the same resilience SyncOnce shows per board).
//
// The 404 fallback is SHARED: the v1 full-board pull covers the projects
// AND kanban scopes in one pass (SyncOnce pulls the list + every board),
// so the first 404 on either scope runs it once and the other scope rides
// the same result — the round's "rows moved" count never double-counts a
// board. todo/notes/ideas have no v1 shape (their tables were never
// board-pulled) and the scope records NoFallback — the area stays
// unpulled exactly as before the endpoint existed.
func (e *Engine) PullAll(ctx context.Context) ([]ScopePull, []error) {
	e.roundMu.Lock() // the S18 round serializer (Engine's own doc): one round at a time
	defer e.roundMu.Unlock()
	var out []ScopePull
	var errs []error
	v1Done := false
	v1Boards := 0
	var v1Errs []error
	for _, scope := range SyncScopes {
		res, err := e.pullDelta(ctx, scope)
		if scope == "projects" && err == nil {
			e.markPulled(ctx) // the delta cadence's pull landed — Lane B's warm gate opens
		}
		if errors.Is(err, errDelta404) {
			err = nil
			switch scope {
			case "projects", "kanban":
				res.Fallback = true
				if !v1Done {
					v1Boards, v1Errs = e.SyncOnce(ctx)
					v1Done = true
					errs = append(errs, v1Errs...)
					res.FallbackBoards = v1Boards
				}
				// The second scope rides the shared pull: Fallback without
				// its own boards (the round's row count stays honest).
			default:
				// todo/notes/ideas (never board-pulled) + clients (M13: born with the
				// delta endpoint, no v1 shape exists) — the scope records
				// fallback-unsupported and stays unpulled, exactly as before.
				res.NoFallback = true
			}
		}
		out = append(out, res)
		if err != nil {
			errs = append(errs, err)
		}
	}
	// §9.4's "after every pull" half: the To-do recurrence reset re-runs
	// once the todo scope's pull completed (still INSIDE the round
	// serializer — never mid-drain, decision 77).
	e.postPullRecurrenceReset(ctx, out)
	return out, errs
}

// postPullRecurrenceReset is §9.4's "after every pull" half: once a pull
// round completed the todo scope (pages applied OR a 304 — a new local day
// can make tasks due even when the server sent nothing, and a served row can
// carry a done=1 the server has not reset yet), the local resetDueRecurring
// pass re-runs against the mirror. Best-effort by design: a failed reset
// never fails the pull — the board load owns the primary pass, and the next
// round retries this one. The reset enqueues NO outbox op (the idempotence
// law, store/recurrence.go's file comment): the server performs the same
// deterministic reset itself.
func (e *Engine) postPullRecurrenceReset(ctx context.Context, pulls []ScopePull) {
	for _, p := range pulls {
		if p.Scope == "todo" && (p.Applied || p.NotModified) {
			e.resetDueRecurringBestEffort(ctx)
			return
		}
	}
}

// resetDueRecurringBestEffort runs the local recurrence reset with the me
// cache's timezone (the same ctx source the board read derives its tz from —
// decision 80; no me cache means no honest tz, and the pass is skipped until
// the chrome capture lands it).
func (e *Engine) resetDueRecurringBestEffort(ctx context.Context) {
	user, ok, err := e.store.MirrorUserID(ctx)
	if err != nil || !ok {
		return
	}
	entry, ok, err := e.store.GetChrome(ctx, "me")
	if err != nil || !ok {
		return // no me cache — no honest tz (the board read's gate agrees)
	}
	var me struct {
		User struct {
			Timezone string `json:"timezone"`
		} `json:"user"`
	}
	if err := json.Unmarshal([]byte(entry.Body), &me); err != nil {
		return
	}
	_, _ = e.store.ResetDueRecurring(ctx, user, store.TodayIn(me.User.Timezone), store.NowISO())
}

// pullDelta does one scope's pull (the §3 protocol):
//
//  1. page 1: GET /api/sync/changes?scope=<scope>[&since=<watermark−5s>]
//     — the stored ETag rides If-None-Match (the cadence cheap-poll).
//  2. 304 → done (nothing changed; the watermark stands).
//  3. 404 → errDelta404 (PullAll owns the fallback policy).
//  4. 200 → decode, apply in one transaction, repeat while next_cursor
//     is non-null with the SAME scope + since + cursor=<next_cursor>.
//  5. The apply of the FINAL page writes the watermark (in its own
//     transaction); after completion the engine persists page 1's ETag
//     (SetSyncStateETag) so the next cadence poll revalidates cheaply.
//
// Any failure keeps the old watermark — the next pull re-fetches from it.
func (e *Engine) pullDelta(ctx context.Context, scope string) (ScopePull, error) {
	res := ScopePull{Scope: scope}

	state, ok, err := e.store.GetSyncState(ctx, scope)
	if err != nil {
		return res, &errPullWrapped{scope, fmt.Errorf("read sync state: %w", err)}
	}
	since := ""
	if ok && state.Cursor != nil && *state.Cursor != "" {
		// The CLIENT-side overlap (§1): send since = watermark − 5s.
		s, serr := minusOverlap(*state.Cursor)
		if serr != nil {
			return res, &errPullWrapped{scope, fmt.Errorf("watermark %q: %w", *state.Cursor, serr)}
		}
		since = s
	}

	path := "/api/sync/changes?scope=" + scope
	if since != "" {
		path += "&since=" + since
	}

	// Seed the cadence validator (the client's etag store is in-memory;
	// sync_state.last_etag is the durable half). The path key is exact —
	// the same watermark always builds the same query.
	if ok && state.LastETag != nil && *state.LastETag != "" && e.client.ETag(path) == "" {
		e.client.SetETag(path, *state.LastETag)
	}

	resp, err := e.client.Request(ctx, http.MethodGet, path, nil)
	if err != nil {
		if errors.Is(err, api.ErrNotModified) {
			res.NotModified = true
			res.Pages = 1
			return res, nil // the cheap poll did its job (§3)
		}
		if se, ok := err.(*api.StatusError); ok && se.Status == http.StatusNotFound {
			// The 404 → the fallback signal (PullAll owns the policy).
			return res, &errPullWrapped{scope, errDelta404}
		}
		return res, &errPullWrapped{scope, err}
	}

	var page1ETag = resp.ETag
	cursor := ""
	pages := 0
	for {
		pages++
		if pages > maxPullPages {
			return res, &errPullWrapped{scope, fmt.Errorf("page walk exceeded %d pages", maxPullPages)}
		}
		var page changesPage
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			return res, &errPullWrapped{scope, fmt.Errorf("page %d decode: %w", pages, err)}
		}
		final := page.NextCursor == nil
		apply, aerr := e.store.ApplyDeltaPage(ctx, scope, page.ServerTime, store.DeltaPage{
			Upserts:    page.Upserts,
			Tombstones: page.Tombstones,
		}, final)
		if aerr != nil {
			return res, &errPullWrapped{scope, fmt.Errorf("page %d apply: %w", pages, aerr)}
		}
		res.Upserted += apply.Upserted
		res.SetRows += apply.SetRows
		res.Deleted += apply.Deleted
		res.Tombstones += apply.Tombstones
		res.SkippedDirty += apply.SkippedDirty
		res.Conflicts = append(res.Conflicts, apply.Conflicts...)
		res.ChangedOnServer = append(res.ChangedOnServer, apply.ChangedOnServer...)

		if final {
			res.Applied = true
			res.Pages = pages
			// The completed pull's cheap-poll validator: page 1's ETag over
			// THIS watermark's query (the next identical request 304s).
			if page1ETag != "" {
				if eerr := e.store.SetSyncStateETag(ctx, scope, page1ETag); eerr != nil {
					return res, &errPullWrapped{scope, fmt.Errorf("persist etag: %w", eerr)}
				}
			}
			return res, nil
		}
		cursor = *page.NextCursor

		// Continuation: the SAME scope + since the pull started with, plus
		// the cursor (a cursor that disagrees with either is a 400 — §1).
		next := "/api/sync/changes?scope=" + scope
		if since != "" {
			next += "&since=" + since
		}
		next += "&cursor=" + cursor
		resp, err = e.client.Request(ctx, http.MethodGet, next, nil)
		if err != nil {
			// A page-2+ 304 is impossible (no validator was sent for a
			// cursor path); any error aborts the pull with the watermark
			// kept — the next pull restarts from page 1.
			return res, &errPullWrapped{scope, fmt.Errorf("page %d fetch: %w", pages+1, err)}
		}
	}
}

// minusOverlap subtracts the 5-second client overlap from a watermark
// (ISO-8601 TEXT, string-comparable — re-rendered in the same layout).
func minusOverlap(watermark string) (string, error) {
	t, err := time.Parse(time.RFC3339, watermark)
	if err != nil {
		return "", err
	}
	return t.Add(-overlapWindow).UTC().Format("2006-01-02T15:04:05.000Z"), nil
}

// RestoreConflictAction re-creates a conflicted item from its local copy
// with a NEW id (spec §8.4 / S6: "Restore as new") — the item's family
// gets a fresh client id, the local payload carries it (the idempotent
// create contract), and the create op enqueues through the coalescing
// write path (the drain lands it; the sheet then runs its round). The
// conflict row resolves "restored" only when the enqueue landed.
func (e *Engine) RestoreConflictAction(ctx context.Context, conflictID int64) (string, error) {
	c, ok, err := e.store.GetConflict(ctx, conflictID)
	if err != nil || !ok {
		return "", fmt.Errorf("sync: restore conflict %d: not found", conflictID)
	}
	family := restoreFamily(c.Entity)
	if family == "" {
		return "", fmt.Errorf("sync: restore conflict %d: unmapped entity %q", conflictID, c.Entity)
	}
	newID := newClientID()
	payload, err := restorePayload(c.LocalPayload, newID)
	if err != nil {
		return "", fmt.Errorf("sync: restore conflict %d: %v", conflictID, err)
	}
	if err := e.store.EnqueueCoalesced(ctx, store.OutboxOp{
		Op:       "POST",
		Entity:   family + ".create",
		EntityID: newID,
		ClientID: newID,
		Payload:  payload,
	}); err != nil {
		return "", fmt.Errorf("sync: restore conflict %d: enqueue: %v", conflictID, err)
	}
	if err := e.store.ResolveConflict(ctx, conflictID, "restored"); err != nil {
		return newID, fmt.Errorf("sync: restore conflict %d: resolve: %v", conflictID, err)
	}
	return newID, nil
}

// DiscardConflictAction drops the conflicted item: the local copy goes,
// every queued op of its family goes with it, and the conflict row
// resolves "discarded" (spec §8.4: the edit is abandoned, nothing
// re-creates it).
func (e *Engine) DiscardConflictAction(ctx context.Context, conflictID int64) error {
	c, ok, err := e.store.GetConflict(ctx, conflictID)
	if err != nil || !ok {
		return fmt.Errorf("sync: discard conflict %d: not found", conflictID)
	}
	family := restoreFamily(c.Entity)
	if family != "" {
		if _, derr := e.store.DropOutboxFamily(ctx, family, c.EntityID); derr != nil {
			return fmt.Errorf("sync: discard conflict %d: drop ops: %v", conflictID, derr)
		}
	}
	if derr := e.store.DeleteMirroredEntity(ctx, c.Entity, c.EntityID); derr != nil {
		return fmt.Errorf("sync: discard conflict %d: delete row: %v", conflictID, derr)
	}
	if err := e.store.ResolveConflict(ctx, conflictID, "discarded"); err != nil {
		return fmt.Errorf("sync: discard conflict %d: resolve: %v", conflictID, err)
	}
	return nil
}

// restoreFamily maps a conflicts row's entity (the tombstone spelling)
// to the outbox family that creates it (decision 54's vocabulary).
func restoreFamily(entity string) string {
	switch entity {
	case "dev_task":
		return "devtask"
	case "project", "sprint", "strategy", "tag", "category",
		"sadhana_task", "quick_note", "note_folder", "vault_note", "spark_folder":
		return entity
	default:
		return ""
	}
}

// restorePayload rewrites the local copy's id to the fresh client id (the
// create contract: the payload carries the id the row will wear) — and runs
// the row→create-body coercion (the local copy is the mirror ROW plus the
// overlaid edit; the drained create must never 400-and-wedge on a
// row-vs-body quirk).
func restorePayload(localPayload, newID string) (string, error) {
	var body map[string]any
	if err := json.Unmarshal([]byte(localPayload), &body); err != nil {
		return "", fmt.Errorf("local copy is not JSON: %w", err)
	}
	body["id"] = newID
	coerceRestoreCreateBody(body)
	b, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// coerceRestoreCreateBody applies the per-family row→create-body coercions
// (decision 84's overlay grammar, at its restore root — the S21 scenario
// battery caught the quirk). The conflict's local copy carries the mirror
// row's columns: the sadhana family's `recurring` is a 0/1 INTEGER (SQLite
// booleans) while createTaskSchema wants a BOOLEAN — toBool coerces the
// '1'/'0' STRINGS but passes raw numbers through, so an uncoerced restore
// 400s at drain and WEDGES the queue. And a recurring create without a
// recur_type 400s at the server's superRefine (the same wedge class the
// overlay guards) — the 'daily' default resolves it exactly like the
// id-window overlay does. The coercion is FIELD-scoped (`recurring` is the
// sadhana family's own column; no other restore family carries it).
func coerceRestoreCreateBody(body map[string]any) {
	if n, ok := body["recurring"].(float64); ok {
		body["recurring"] = n != 0
	}
	if rec, _ := body["recurring"].(bool); rec {
		if rt, ok := body["recur_type"].(string); !ok || rt == "" {
			body["recur_type"] = "daily"
		}
	}
	// The vault families (S23): the conflict's local copy carries the
	// mirror row's snake_case columns while the vault create schemas
	// speak camelCase (folderId/parentId) — the ALIAS rides beside the
	// original so every family keeps its own accepted spelling (the
	// projects family still accepts folder_id; zod strips the unknown
	// twin server-side). Without the alias a vault restore lands
	// unfiled/rooted — decision 89's field-scoped coercion, the vault
	// root.
	if fid, ok := body["folder_id"].(string); ok && fid != "" {
		body["folderId"] = fid
	}
	if pid, ok := body["parent_id"].(string); ok && pid != "" {
		body["parentId"] = pid
	}
}
