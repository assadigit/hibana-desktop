package sync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// The outbox v2 drain — spec §8.3's push rules, verbatim:
//
//	FIFO, ONE in-flight request at a time (ordering contracts like reorder
//	rewriting sort_order 0..n, and parent-before-child, assume sequential
//	application). Retry with exponential backoff 1s → cap 60s, +jitter —
//	BackoffDelay computes it and the shell's drain loop (main.go syncLoop)
//	paces the rounds; Drain itself does ONE round, one attempt per entry.
//
//	Status handling (the S05 server contract makes creates idempotent — same
//	user + same id → 200 same body — which is what lets a replay be SAFE):
//
//	  2xx        → done (row deleted)
//	  401        → re-auth then retry the same op ONCE — never drop
//	  403        → the T6 Origin header is always sent by our client, so a
//	               403 means ban → STOP the round, surface (retrying a ban
//	               is futile)
//	  404        → on patch/delete: deleted-or-archived server-side → drop
//	               the op + re-pull that entity (the next pull re-syncs the
//	               mirror — the S14 pull engine's half)
//	  409        → conflict (draft_exists, tag_in_use, id_conflict…) →
//	               drop + surface — retrying is futile, but the drop is
//	               NAMED (Surfaced), never silent
//	  429        → back off to the next 60s window → stop the round, KEEP
//	               the entry (the loop waits ~60s, not the attempt ladder)
//	  5xx        → retry later (attempts++); dead-letter after 5 — the row
//	               turns 'dead': it stops draining (the queue never wedges)
//	               but STAYS for the Sync sheet's "failed (Retry)" (§8.5)
//	  transport  → UNKNOWN outcome (the write may have landed) — attempts++
//	               + hold. Safe to replay NOW because creates are idempotent
//	               (the S05 server contract); an offline stretch racks these
//	               up WITHOUT dead-lettering (the op is not dead, the network
//	               is — only 5xx counts toward the letter).
//
// The state vocabulary (store.OutboxState*): pending (queued/held),
// inflight (mid-send — set before the request so a crash is visible; boot
// requeues), dead (dead-lettered, surfaced, retryable via RetryOutbox).
type DrainResult struct {
	Done    int // 2xx'd (incl. the one 401-retry success)
	Dropped int // 404/409 — permanently removed from the queue (named in Surfaced)
	// DropErrs counts shipped-verdict ops whose outbox row FAILED to drop
	// (M36/S4 — the DropOutbox silent-error class closed): the op reached the
	// server (2xx) or was permanently resolved (404/409) but the row lives on,
	// so the queue reads waiting>0 while the truth already landed (the
	// whiteboard-drain flake's recorded symptom). Surfaced through LastErr +
	// the held row (it replays idempotently on the next round) — never silent.
	DropErrs int
	Held     int   // still queued (backoff/ban/transport-unknown)
	Dead     int   // dead-lettered after 5 5xx attempts — kept as 'dead' rows (named in DeadOps)
	RateHit  bool  // a 429 stopped the round
	Stopped  bool  // the round stopped early (see LastErr)
	LastErr  error // the surfaced reason for the stop, if any

	// HeldOps names the still-queued entries ("entity id", e.g.
	// "devtask.create t12") in hold order — the manual sync round's pending
	// verdict quotes them (S217: held ops are NAMED, never hidden).
	HeldOps []string
	// DeadOps names the dead-lettered entries in verdict order — the Sync
	// sheet's "Needs your attention"-adjacent failed list (Retry lives on
	// these rows).
	DeadOps []string
	// Surfaced names every dropped op with its reason ("devtask.delete t12:
	// conflict tag_in_use") — a 404/409 drop is a user-visible data event,
	// never a silent disappearance.
	Surfaced []string
}

// hold records a still-queued entry: the count + its NAME ("entity id") so
// the manual sync round's pending verdict can quote it (S217).
func hold(res *DrainResult, entry *store.OutboxEntry) {
	res.Held++
	res.HeldOps = append(res.HeldOps, entry.Entity+" "+entry.EntityID)
}

// deadLetter records the 5-attempt verdict: the row turns 'dead' (kept for
// the sheet's Retry) and is named — the round CONTINUES past it (the queue
// cannot wedge on a dead row; NextOutbox skips it).
func deadLetter(res *DrainResult, entry *store.OutboxEntry, reason string) {
	res.Dead++
	res.DeadOps = append(res.DeadOps, entry.Entity+" "+entry.EntityID)
	res.Surfaced = append(res.Surfaced, entry.Entity+" "+entry.EntityID+": "+reason)
}

// drop records a permanent removal with its reason (404 gone / 409 conflict).
func drop(res *DrainResult, entry *store.OutboxEntry, reason string) {
	res.Dropped++
	res.Surfaced = append(res.Surfaced, entry.Entity+" "+entry.EntityID+": "+reason)
}

// shippedDrop drops a row whose verdict is final (2xx shipped / 404 gone /
// 409 conflict). A FAILED drop surfaces instead of vanishing (M36/S4: the
// old `_ =` discard counted the op Done while the row lived on — the queue
// read waiting>0 forever while the server held the truth, and the next
// round replayed an op nobody knew had already landed). The row is HELD +
// the round stops (FIFO — nothing behind may jump); it replays idempotently
// on the next round (creates answer the idempotent 200) and the retry's own
// drop is the convergence.
func (e *Engine) shippedDrop(ctx context.Context, res *DrainResult, entry *store.OutboxEntry, verdict string) bool {
	if err := e.store.DropOutbox(ctx, entry.Seq); err != nil {
		res.DropErrs++
		res.LastErr = fmt.Errorf("sync: drop failed after the %s verdict (%s %s %s): %w", verdict, entry.Op, entry.Entity, entry.EntityID, err)
		hold(res, entry)
		res.Stopped = true
		return false
	}
	return true
}

// parentOf peeks a create payload's parent scope (e.g. devtask.create's
// project_id) — parent-scoped creates keep entity_id = the ITEM's client id
// (the coalescing address), so the route's parent rides the payload.
func parentOf(entry *store.OutboxEntry, key string) (string, bool) {
	if entry.Payload == "" {
		return "", false
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(entry.Payload), &body); err != nil {
		return "", false
	}
	if v, ok := body[key].(string); ok && v != "" {
		return v, true
	}
	return "", false
}

// splitID splits a composite entity_id ("taskId:tagId" — the tombstone
// precedent's shape) on the first ':'.
func splitID(id string) (a, b string, ok bool) {
	if i := strings.IndexByte(id, ':'); i > 0 && i < len(id)-1 {
		return id[:i], id[i+1:], true
	}
	return "", "", false
}

// pathFor maps an outbox entry to its API path (op = the HTTP method). The
// Kanban family's full offline-write route set (spec §15A S13: "pathFor for
// every entity" — Kanban first per the phase plan; the To-do/Notes/Ideas
// kinds land with their lanes, S19+).
//
//	entity_id addressing:
//	  · item ops carry the item's canonical id (the CLIENT id for creates —
//	    it rides the payload's "id" too, the idempotent-replay belt);
//	  · parent-scoped creates (devtask/sprint/strategy/project-category)
//	    read the parent from the payload (project_id) — entity_id stays the
//	    item's address so coalescing can match create↔patch↔delete;
//	  · list ops (reorders, archive-done, clear-done, category sets) carry
//	    the list's id (the project id / the status group);
//	  · two-id ops (task tag/dep links, archive rows) carry the composite
//	    "parentId:childId" — the sync_tombstones precedent.
func pathFor(entry *store.OutboxEntry) (string, error) {
	e, id := entry.Entity, entry.EntityID
	switch e {
	// ---- projects (the switcher + the idea header) ----
	case "project.create":
		return "/api/projects", nil // the client id rides the payload (idempotent replay)
	case "project.patch", "project.delete":
		return "/api/projects/" + id, nil
	case "project.archive":
		return "/api/projects/" + id + "/archive", nil
	case "project.unarchive":
		return "/api/projects/" + id + "/unarchive", nil
	case "project.revive":
		return "/api/projects/" + id + "/revive", nil
	case "project.restore":
		return "/api/projects/" + id + "/restore", nil
	case "project.reorder":
		return "/api/projects/reorder", nil // entity_id = the status group; payload {ids, status}
	case "project.note":
		return "/api/projects/" + id + "/note", nil // payload {note}
	case "project.checkin":
		// P&T D1: the check-in's own drain (the server's POST /api/projects/:id/check-in
		// re-stamps with its own now — the payload is empty and the drain is an
		// idempotent re-stamp; the project_checkins whole set converges the
		// server's value back into the mirror on the next pull).
		return "/api/projects/" + id + "/check-in", nil

	// ---- dev tasks ----
	case "devtask.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/devtasks", nil
	case "devtask.patch", "devtask.delete":
		return "/api/devtasks/" + id, nil
	case "devtask.reorder":
		return "/api/projects/" + id + "/devtasks/reorder", nil
	case "devtask.archive-done":
		return "/api/projects/" + id + "/devtasks/archive-done", nil
	case "devtask.clear-done":
		return "/api/projects/" + id + "/devtasks/clear-done", nil
	case "devtask.tag.add":
		return "/api/devtasks/" + id + "/tags", nil // payload {name, color?} — find-or-create
	case "devtask.tag.remove":
		task, tag, ok := splitID(id)
		if !ok {
			return "", fmt.Errorf("sync: %s: entity_id must be taskId:tagId, got %q", e, id)
		}
		return "/api/devtasks/" + task + "/tags/" + tag, nil
	case "devtask.dep.add":
		return "/api/devtasks/" + id + "/deps", nil // payload {blocker_id}; re-add is idempotent
	case "devtask.dep.remove":
		task, blocker, ok := splitID(id)
		if !ok {
			return "", fmt.Errorf("sync: %s: entity_id must be taskId:blockerId, got %q", e, id)
		}
		return "/api/devtasks/" + task + "/deps/" + blocker, nil

	// ---- sprints ----
	case "sprint.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/sprints", nil
	case "sprint.patch", "sprint.delete":
		return "/api/sprints/" + id, nil
	case "sprint.start", "sprint.pause", "sprint.resume", "sprint.finish", "sprint.reopen":
		return "/api/sprints/" + id + "/" + strings.TrimPrefix(e, "sprint."), nil

	// ---- strategies ----
	case "strategy.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/strategies", nil
	case "strategy.patch", "strategy.delete":
		return "/api/strategies/" + id, nil

	// ---- labels (the global tag library) ----
	case "tag.create":
		return "/api/tags", nil
	case "tag.patch":
		return "/api/tags/" + id, nil // rename-with-collision merges server-side
	case "tag.delete":
		// force=1 mirrors the web's confirmed delete (the label manager's
		// hx-confirm shape); on an unused tag the flag is inert.
		return "/api/tags/" + id + "?force=1", nil
	case "tag.merge":
		return "/api/tags/" + id + "/merge", nil // payload {into}

	// ---- categories (the global library + per-project enablement) ----
	case "category.create":
		return "/api/categories", nil
	case "category.patch", "category.delete":
		return "/api/categories/" + id, nil
	case "category.archive":
		return "/api/categories/" + id + "/archive", nil
	case "project.category.add":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/categories", nil // create-and-enable (S152)
	case "project.categories.set":
		return "/api/projects/" + id + "/categories", nil // PUT — the whole-set replace

	// ---- archives (done-task rows) ----
	case "archive.restore":
		proj, aid, ok := splitID(id)
		if !ok {
			return "", fmt.Errorf("sync: %s: entity_id must be projectId:archiveId, got %q", e, id)
		}
		return "/api/projects/" + proj + "/archives/" + aid + "/restore", nil
	case "archive.delete":
		proj, aid, ok := splitID(id)
		if !ok {
			return "", fmt.Errorf("sync: %s: entity_id must be projectId:archiveId, got %q", e, id)
		}
		return "/api/projects/" + proj + "/archives/" + aid, nil

	// ---- the To-do family (S20; entity names = the sync_tombstones
	// vocabulary, decision 54's deltaTableFamily precedent) ----
	case "sadhana_task.create":
		return "/api/sadhana/tasks", nil // the client id rides the payload (idempotent replay)
	case "sadhana_task.quickadd":
		// The quadrant quick-add's OWN route (quadrants.ts:136): its INSERT
		// differs from POST /tasks (recur_last = today at insert, no tags), so
		// the op drains to the same route the local handler owns.
		q, ok := parentOf(entry, "quadrant")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no quadrant", e, id)
		}
		return "/api/sadhana/quadrants/" + q, nil
	case "sadhana_task.patch", "sadhana_task.delete":
		return "/api/sadhana/tasks/" + id, nil
	case "sadhana_task.complete", "sadhana_task.uncomplete", "sadhana_task.move", "sadhana_task.restore":
		return "/api/sadhana/tasks/" + id + "/" + strings.TrimPrefix(e, "sadhana_task."), nil
	case "sadhana_task.hard":
		return "/api/sadhana/tasks/" + id + "/hard", nil
	case "sadhana_task.reorder":
		return "/api/sadhana/tasks/reorder", nil // entity_id = the quadrant; payload {quadrant, ids}
	case "sadhana_task.legacy":
		return "/api/sadhana/tasks/" + id + "/notes/legacy", nil

	// ---- the To-do journal (sadhana_updates; two route families share the
	// table — the /notes arm the standalone page drives, the /updates arm
	// the legacy htmx journal — so the verbs stay separate) ----
	case "sadhana_update.create":
		parent, ok := parentOf(entry, "task_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no task_id", e, id)
		}
		return "/api/sadhana/tasks/" + parent + "/notes", nil
	case "sadhana_update.log":
		parent, ok := parentOf(entry, "task_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no task_id", e, id)
		}
		return "/api/sadhana/tasks/" + parent + "/updates", nil
	case "sadhana_update.patch":
		return "/api/sadhana/updates/" + id, nil
	case "sadhana_update.delete":
		return "/api/sadhana/notes/" + id, nil // the standalone page's delete arm
	case "sadhana_update.remove":
		return "/api/sadhana/updates/" + id, nil // the legacy journal's delete arm

	// ---- the To-do quadrants (names/style + the order) ----
	case "sadhana_quadrant.patch", "sadhana_quadrant.reset":
		// Both arms ride the SAME route — the server branches on the body
		// (renameSchema's name:null restore-default); the verbs differ so the
		// whole-set seam can tell LIVE (patch) from GONE (reset).
		return "/api/sadhana/quadrants/" + id, nil
	case "sadhana_quadrant.reorder":
		return "/api/sadhana/quadrants/reorder", nil // entity_id = the marker's name; payload {ids}

	// ---- the To-do archive purge + the recurrence-history clear ----
	case "sadhana_archive.clear":
		return "/api/sadhana/archive", nil // entity_id = the cleared list ("cleared")
	case "sadhana_recur.clear":
		return "/api/sadhana/recur-history/" + id, nil // entity_id = the task

	// ---- the quick/sticky notes (S22; entity names = the
	// sync_tombstones vocabulary, deltaTableFamily's quick_notes map) ----
	case "quick_note.create":
		return "/api/notes", nil // the client id rides the payload (idempotent replay)
	case "quick_note.patch", "quick_note.delete":
		return "/api/notes/" + id, nil
	case "quick_note.restore":
		return "/api/notes/" + id + "/restore", nil
	case "quick_note.move":
		return "/api/notes/" + id + "/move", nil // payload {target}
	case "quick_note.reorder":
		return "/api/notes/reorder", nil // entity_id = the notebook ("notebook"); payload {ids}

	// ---- the vault (S23; entity names = the sync_tombstones vocabulary,
	// deltaTableFamily's note_folders/vault_notes maps) ----
	case "note_folder.create":
		return "/api/vault/folders", nil // the client id rides the payload (idempotent replay)
	case "note_folder.patch", "note_folder.delete":
		return "/api/vault/folders/" + id, nil
	case "vault_note.create":
		return "/api/vault/notes", nil // the client id rides the payload (idempotent replay)
	case "vault_note.patch", "vault_note.delete":
		return "/api/vault/notes/" + id, nil
	case "vault_note.restore":
		return "/api/vault/notes/" + id + "/restore", nil
	case "vault_note.purge":
		return "/api/vault/notes/" + id + "/purge", nil
	case "vault_note.reorder":
		return "/api/vault/notes/reorder", nil // entity_id = the list ("notes"); payload {ids}

	// ---- the spark folders (S24; the WHOLE-TABLE family — decision 86's
	// seam rules own the pull side; no BaseUpdatedAt exists (no
	// updated_at column on 0037+0056+0063 — the whole-table reason),
	// the LWW-base law's whole-table corollary, RECON §27) ----
	case "spark_folder.create":
		return "/api/projects/sparks/folders", nil // the client id rides the payload (idempotent replay)
	case "spark_folder.patch", "spark_folder.delete":
		return "/api/projects/sparks/folders/" + id, nil
	case "spark_folder.banner.delete":
		return "/api/projects/sparks/folders/" + id + "/banner", nil

	// ---- screenshots (metadata; the offline UPLOAD queue is S25's media
	// lane — its multipart choreography cannot ride this JSON path) ----
	case "screenshot.patch":
		return "/api/screenshots/" + id, nil // caption/resolved/taskId
	case "screenshot.delete":
		return "/api/screenshots/" + id, nil
	case "media.screenshots.purge":
		return "/api/media/screenshots", nil // the gallery's bulk purge (no body)

	// ---- the clients family (M15; the PINNED decision-150c spellings —
	// 'task'/'payment', the names deltaTableFamily + tombstoneFamily
	// already reserve; any other spelling wedges the dirty seam) ----
	case "task.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/tasks", nil
	case "task.patch", "task.delete":
		return "/api/tasks/" + id, nil
	case "payment.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/payments", nil
	case "payment.patch", "payment.delete":
		return "/api/payments/" + id, nil

	// ---- the canvas family (M17; the document-table conflict model's
	// push side — one outbox row per element, the payload ALREADY the
	// batch shape {"elements":[…]} the server's idempotent LWW endpoint
	// takes; consecutive syncs of the same element collapse in
	// coalesceTx's sync arm, so the queue holds the element's newest
	// full state exactly as the web's own IndexedDB queue does) ----
	case "canvas_element.sync":
		return "/api/canvas/sync", nil

	// ---- the links family (M22; the PINNED 'link' spelling — the M21
	// tombstone kind's own name, the round's registry entries; the create
	// carries project_id for the parent lookup, the M15 clients shape) ----
	case "link.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/links", nil
	case "link.patch", "link.delete":
		return "/api/links/" + id, nil

	// ---- the hurdles family (M22b; the PINNED 'hurdle' spelling — the
	// M16 tombstone kind's own name; the create + the reorder carry
	// project_id for the parent lookup; THE NON-IDEMPOTENT CREATE: the
	// server mints its own uuids (the payload's id is schema-legal but
	// route-ignored) — the drain's 2xx SWEEPS the client-born row and the
	// pull lands the server's canonical row (sweepClientBorn below) ----
	case "hurdle.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/hurdles", nil
	case "hurdle.reorder":
		return "/api/projects/" + id + "/hurdles/reorder", nil
	case "hurdle.patch", "hurdle.delete":
		return "/api/hurdles/" + id, nil

	// ---- the backlog plan-doc family (M22b; the PINNED 'backlog_doc'
	// spelling — the M16 tombstone kind's own name; the create is the same
	// NON-IDEMPOTENT class as the hurdles create — the sweep owns the
	// reconciliation) ----
	case "backlog_doc.create":
		pid, ok := parentOf(entry, "project_id")
		if !ok {
			return "", fmt.Errorf("sync: %s %s: payload carries no project_id", e, id)
		}
		return "/api/projects/" + pid + "/backlog/docs", nil
	case "backlog_doc.patch", "backlog_doc.delete":
		return "/api/backlog/docs/" + id, nil

	// ---- the logo family's remove (M22b; the PUT rides the MEDIA queue —
	// the banner class — only the DELETE rides the outbox) ----
	case "project.logo.delete":
		return "/api/projects/" + id + "/logo", nil

	// ---- the settings family (M25b; the D-06 queued write family — the
	// LWW-by-nature route set: no ids to conflict, no 409 class; the
	// trash arms' 404 is the residue class — the cron got there first,
	// the drain's generic 404 drops + surfaces it; the avatar PUT rides
	// the MEDIA queue (the logo/banner class) — only the DELETE rides
	// the outbox) ----
	case "settings.patch":
		return "/api/settings", nil // entity_id = "prefs" (the one LWW entity; consecutive patches merge in the outbox's own patch arm)
	case "settings.trash_purge":
		return "/api/settings/trash/purge", nil // payload {kind,id} verbatim
	case "settings.trash_empty":
		return "/api/settings/trash/empty", nil // no body (the wire reads none)
	case "settings.avatar.delete":
		return "/api/settings/avatar", nil

	// ---- THE TWIN PORT (WEB-8..WEB-12): the Quick Notebook Expansion
	// family's queued writes — the Scratch Paper's whole-row replace
	// (PUT /api/scratchpaper, the LWW + revision verdict server-side; the
	// payload is the RAW body verbatim so consecutive local writes merge
	// in the outbox's own patch arm) + the Link Dump family's three (the
	// idempotent client-id capture, the hard delete, the clear +
	// clear-UNDO restore — one entity, the web's own one-route shape) ----
	case "scratch_paper.patch":
		return "/api/scratchpaper", nil // entity_id = "paper" (the one row; the LWW pair rides the payload)
	case "link_dump.create":
		return "/api/linkdump", nil // the client id rides the payload (idempotent replay — never a duplicate)
	case "link_dump.delete":
		return "/api/linkdump/" + id, nil
	case "link_dump.clear":
		return "/api/linkdump/clear", nil // payload {} (the clear) or {"restore":[…]} (the undo arm)

	default:
		return "", fmt.Errorf("sync: unknown outbox entity %q", e)
	}
}

// BackoffDelay is the §8.3 exponential retry ladder for a held entry:
// 1s · 2s · 4s · 8s · 16s · 32s · 60s (cap), plus jitter (up to +1s) so a
// fleet of clients never re-aligns. attempts is the entry's CURRENT attempts
// count (after the failure being backed off from): the first retry waits
// ~1s, the second ~2s…
func BackoffDelay(attempts int64) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	base := time.Second << uint64(attempts-1)
	if base > 60*time.Second || base <= 0 { // <=0: the shift overflowed
		base = 60 * time.Second
	}
	return base + time.Duration(rand.Int63n(int64(time.Second)))
}

// rateWindowWait is the 429 arm: the server's rate limiter runs FIXED 60s
// windows (ratelimit.ts), so the next attempt waits out the window plus
// jitter — not the attempt ladder (§8.3 "429 → next window").
func rateWindowWait() time.Duration {
	return 60*time.Second + time.Duration(rand.Int63n(int64(time.Second)))
}

// NextDrainDelay tells the shell's drain loop when the next outbox round is
// warranted, straight from the last round's verdict (§8.3's backoff is the
// LOOP's job — Drain does one round):
//
//	RateHit → the next 60s window + jitter;
//	Held    → BackoffDelay over the HEAD entry's attempts (the held entry is
//	          the queue's head by construction — FIFO stops at it);
//	otherwise → 0: nothing queued that a retry would help (an empty queue,
//	          or dead-only — Retry is a user action on the Sync sheet).
//
// The pull cadence (main.go syncLoop, every 5 min) stays the belt: its
// rounds drain too, so local writes enqueued between timers still ship.
func (e *Engine) NextDrainDelay(ctx context.Context, res DrainResult) time.Duration {
	switch {
	case res.RateHit:
		return rateWindowWait()
	case res.Held > 0:
		if head, ok, err := e.store.NextOutbox(ctx); err == nil && ok {
			return BackoffDelay(head.Attempts)
		}
		return BackoffDelay(1)
	default:
		return 0
	}
}

// Drain runs one outbox round: every ready entry (state != dead), one at a
// time, in FIFO order, paced politely (≤5 mutations/s — the server has no
// mutations bucket, this is politeness + breathing room for the
// reorder-ordering contract). One attempt per entry per round: retries are
// the loop's (BackoffDelay), not the round's.
func (e *Engine) Drain(ctx context.Context) (DrainResult, error) {
	e.roundMu.Lock() // the S18 round serializer (Engine's own doc): one round at a time
	defer e.roundMu.Unlock()
	var res DrainResult
	pause := time.NewTicker(200 * time.Millisecond)
	defer pause.Stop()
	for {
		entry, ok, err := e.store.NextOutbox(ctx)
		if err != nil {
			return res, err
		}
		if !ok {
			return res, nil // queue empty — round complete
		}
		path, err := pathFor(entry)
		if err != nil {
			// Unroutable forever — a programming error in the enqueue path;
			// dead-letter it loudly (kept as 'dead' + named) so the queue
			// can't wedge AND the mistake surfaces (queue.js's lesson).
			_ = e.store.MarkOutboxAttempt(ctx, entry.Seq, err.Error())
			_ = e.store.SetOutboxState(ctx, entry.Seq, store.OutboxStateDead)
			deadLetter(&res, entry, "unroutable: "+err.Error())
			res.LastErr = err
			continue
		}

		// In-flight, visibly: a crash between here and the verdict leaves
		// the row 'inflight' — boot's RequeueInflight sweep replays it
		// (safe: idempotent creates).
		_ = e.store.SetOutboxState(ctx, entry.Seq, store.OutboxStateInflight)

		resp, err := e.client.Request(ctx, entry.Op, path, outboxBody(entry))

		// 2xx → done (the drop failure surfaces — never silent).
		if err == nil && resp.Status >= 200 && resp.Status < 300 {
			if !e.shippedDrop(ctx, &res, entry, "2xx") {
				return res, nil
			}
			e.retargetClientBorn(ctx, entry, resp.Body)
			e.clearSettingsSeats(ctx, entry)
			res.Done++
			e.pace(ctx, pause)
			continue
		}

		// Transport-level failure (deadline/connection): UNKNOWN outcome —
		// attempts++ + hold + stop the round (FIFO: nothing behind it may
		// jump the queue). Safe to replay NOW (idempotent creates); the
		// loop's backoff paces the retry. No dead-letter: an offline
		// stretch must not kill queued work.
		if err != nil && !isStatus(err) {
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, "transport: "+err.Error(), store.OutboxStatePending)
			hold(&res, entry)
			res.Stopped = true
			res.LastErr = err
			return res, nil
		}

		se := asStatus(err)
		if se == nil && err == nil {
			// A non-2xx that came back without an error object (defensive).
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, fmt.Sprintf("unexpected status %d", resp.Status), store.OutboxStatePending)
			hold(&res, entry)
			continue
		}

		switch se.Status {
		case http.StatusUnauthorized:
			// Re-auth then retry the SAME op once (§8.3) — never drop.
			if e.relogin != nil {
				if rerr := e.relogin(ctx); rerr == nil {
					resp2, err2 := e.client.Request(ctx, entry.Op, path, outboxBody(entry))
					if err2 == nil && resp2.Status >= 200 && resp2.Status < 300 {
						if !e.shippedDrop(ctx, &res, entry, "401-retry 2xx") {
							return res, nil
						}
						e.retargetClientBorn(ctx, entry, resp2.Body)
						e.clearSettingsSeats(ctx, entry)
						res.Done++
						e.pace(ctx, pause)
						continue
					}
					if err2 != nil && !isStatus(err2) {
						_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, "transport(retry): "+err2.Error(), store.OutboxStatePending)
						hold(&res, entry)
						res.Stopped = true
						res.LastErr = err2
						return res, nil
					}
					se = asStatus(err2)
				}
			}
			// Still 401 (or no relogin hook): hold + surface — the shell
			// opens the session-expiry dialog; the entry survives.
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, "unauthorized: session expired", store.OutboxStatePending)
			hold(&res, entry)
			res.Stopped = true
			res.LastErr = se
			return res, nil

		case http.StatusForbidden:
			// Our client always sends Origin (the T6 gate) — a 403 is a ban.
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, "forbidden: "+se.Code, store.OutboxStatePending)
			hold(&res, entry)
			res.Stopped = true
			res.LastErr = se
			return res, nil

		case http.StatusNotFound:
			// Deleted-or-archived server-side → drop + re-pull that entity
			// (the next pull re-syncs the mirror; S14's engine owns the
			// pull half of this rule).
			_ = e.store.MarkOutboxAttempt(ctx, entry.Seq, "dropped: gone server-side")
			if !e.shippedDrop(ctx, &res, entry, "404 gone") {
				return res, nil
			}
			drop(&res, entry, "gone server-side (404)")

		case http.StatusConflict:
			// draft_exists / tag_in_use / id_conflict — retrying is futile.
			// Drop + SURFACE (named, with the server's code).
			_ = e.store.MarkOutboxAttempt(ctx, entry.Seq, "dropped: conflict "+se.Code)
			if !e.shippedDrop(ctx, &res, entry, "409 conflict "+se.Code) {
				return res, nil
			}
			drop(&res, entry, "conflict "+se.Code)

		case http.StatusTooManyRequests:
			// Back off to the next 60s window (ratelimit.ts fixed windows):
			// stop the round, keep the entry — the loop waits ~60s (not the
			// attempt ladder).
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, "rate-limited: waiting for the next window", store.OutboxStatePending)
			hold(&res, entry)
			res.RateHit = true
			res.Stopped = true
			res.LastErr = se
			return res, nil

		default:
			if se.Status >= 500 {
				attempts, aerr := e.store.MarkOutboxAttemptState(ctx, entry.Seq,
					fmt.Sprintf("server error %d: %s", se.Status, se.Code), store.OutboxStatePending)
				if aerr == nil && attempts >= store.OutboxMaxAttempts {
					// ≤5 retries then dead-letter — the row turns 'dead'
					// (kept for the sheet's Retry), the round continues.
					_ = e.store.SetOutboxState(ctx, entry.Seq, store.OutboxStateDead)
					deadLetter(&res, entry, fmt.Sprintf("dead-lettered after %d attempts: server error %d", attempts, se.Status))
					res.LastErr = fmt.Errorf("sync: dead-lettered %s %s after %d attempts: server error %d", entry.Op, path, attempts, se.Status)
					continue
				}
				hold(&res, entry)
				res.Stopped = true
				res.LastErr = se
				return res, nil
			}
			// Any other 4xx: unexpected but permanent-ish — surface + hold.
			_, _ = e.store.MarkOutboxAttemptState(ctx, entry.Seq, fmt.Sprintf("status %d: %s", se.Status, se.Code), store.OutboxStatePending)
			hold(&res, entry)
			res.Stopped = true
			res.LastErr = se
			return res, nil
		}
	}
}

func outboxBody(entry *store.OutboxEntry) []byte {
	if entry.Payload == "" {
		return nil
	}
	return []byte(entry.Payload)
}

func isStatus(err error) bool {
	var se *api.StatusError
	return errors.As(err, &se)
}

func asStatus(err error) *api.StatusError {
	var se *api.StatusError
	if errors.As(err, &se) {
		return se
	}
	return nil
}

func (e *Engine) pace(ctx context.Context, t *time.Ticker) {
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// retargetClientBorn is the NON-IDEMPOTENT create families' reconciliation
// helper (the drain's 2xx arm calls it for every entity — a no-op unless the
// family is named): a create whose server-minted id differs from the
// client's sweeps the local row + its queued family to the canonical id.
// (M22b — the S13 category doctrine adapted for delta families): the
// hurdles + backlog-doc creates are the two routes whose server mints its
// own ids (the payload's id is schema-legal but route-ignored), so the
// client-born local row can never be reconciled by the delta alone (the
// server's row would carry a different id and no tombstone ever names the
// client's). The create's OWN 2xx body carries the server's id ({ok,id}):
// the row, every queued op of the family, and the reorder payloads all
// RETARGET to it in one transaction — the later patch/delete/reorder ops
// ship against the id the server knows, and the pull upserts the very same
// row (no phantom, no window). The honest risk of the class WITHOUT a
// server 409 guard: a transport-unknown first attempt that actually landed
// can duplicate the row server-side on the replay (visible + user-
// deletable, never silent data loss).
func (e *Engine) retargetClientBorn(ctx context.Context, entry *store.OutboxEntry, body []byte) {
	var family, table string
	switch entry.Entity {
	case "hurdle.create":
		family, table = "hurdle", "hurdles"
	case "backlog_doc.create":
		family, table = "backlog_doc", "backlog_docs"
	default:
		return
	}
	var res struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(body, &res) != nil || res.ID == "" || res.ID == entry.EntityID {
		return
	}
	_ = e.store.RetargetClientBorn(ctx, table, family, entry.EntityID, res.ID)
}

// clearSettingsSeats is the D-06 queued family's 2xx reconciliation (M25b —
// the retargetClientBorn shape: the drain calls it for EVERY entity, a no-op
// unless the family is named). A landed settings op's seats dissolve:
//   - settings.patch    → the pending-prefs row clears (SettingsPrefsPendingKey
//     — the round's RefreshChrome re-caches the overview with the server's
//     confirmed truth, and the composed GETs answer it verbatim again). The
//     LANGUAGE seat never clears here — it is the sheet's own row and the
//     loop's FlushPendingLanguage owns its lifecycle (the queued op ships
//     the same value the flush ships; LWW by nature, both writes agree).
//   - settings.avatar.delete → the avatar seat clears (the server's own
//     null is the truth; the next me/overview re-cache carries it).
//
// Best-effort by law: a failed meta write never fails the drain (the seat
// self-heals at the next landed op — the row is idempotent).
func (e *Engine) clearSettingsSeats(ctx context.Context, entry *store.OutboxEntry) {
	switch entry.Entity {
	case "settings.patch":
		_ = e.store.DeleteMeta(ctx, store.SettingsPrefsPendingKey)
	case "settings.avatar.delete":
		_ = e.store.ClearAvatarSeatUnlessQueued(ctx)
	}
}
