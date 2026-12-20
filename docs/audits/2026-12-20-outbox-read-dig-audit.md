# The outbox-read dig audit — the whiteboard-drain marginal class's next dig (M37's candidate 1 + the tier2 rider)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-20 · Branch: full-port (post-M36, the records tail 5181a61) ·
Auditor: the M37 ritual session, ordered by the owner's call (the recorded
candidate 1 + the tier2 rider, build in this session).

The recorded candidate (RECON §68's honest find #1, verbatim): "the
whiteboard-drain outbox-read race hit ONE more time (21b08f9's attempt 1) —
the S4 evidence arm captured its state for the first time (waiting:1 +
polls=148 + the round code=ok uploaded=3 + the convergence PASS); the next
dig now carries its mechanism evidence — the remaining suspect is the outbox
READ's own consistency (a future round could print the outbox's actual row
list at failure)."

## 0. The failure's own shape (all five recorded hits share it)

`scripts/probe-whiteboard.mjs` step 7 — "the reconnect drain ships the
notebook ops (SyncNow — the outbox empties)": after the reconnect, the probe
fires ONE manual `SyncNow` round, then polls
`POST /__probe/go/OutboxStatus` for `waiting === 0` for 30 s (~150 polls).
The recorded hits (M31 · M32 · M35 · 21b08f9's attempt 1, and the S4 re-read
of run 50528139914 attempt 2): the poll NEVER sees 0 while

- the manual round answered `code=ok uploaded=3 pulled=3`,
- the CONVERGENCE check PASSES (the server's notebook board equals the local
  truth, count >= 3, the seed present), and
- (since M36/S4) the failure detail prints the LAST snapshot
  `waiting:1 @ polls=148`.

So the server got everything, the round finished cleanly, and the queue still
claims one waiting row 30 seconds later.

## 1. The read path audited (the recorded "outbox READ's own consistency" suspect)

The whole read path, end to end:

- `probe-whiteboard.mjs` → `POST /__probe/go/OutboxStatus`
- `m17b_test.go:304` → `bridge.OutboxStatus()`
- `internal/ui/sync.go:273` → `e.OutboxCards(ctx)` (a fresh 30 s-budget call
  per poll — no caching anywhere on the path)
- `internal/sync/sheet.go:220` → `e.store.ListOutbox(pending, inflight, dead)`
  → `internal/store/outbox_v2.go:132` — ONE plain
  `SELECT … FROM outbox [WHERE state IN (…)] ORDER BY seq ASC`.

Facts pinned from the code:

1. `waiting` counts the JSON outbox's `pending` + `inflight` rows ONLY
   (dead counts into `failed`; the media queue rides its own additive fields
   `media`/`mediaWaiting` — `internal/sync/sheet.go:201-217`).
2. The store opens SQLite through DSN pragmas
   `busy_timeout(5000) + foreign_keys(1) + journal_mode(WAL)`
   (`internal/store/store.go:61`). WAL + `database/sql`'s pool means every
   `QueryContext` is its own implicit read transaction reading the LATEST
   COMMITTED state — there is no long-lived read snapshot on this path.
3. The writer and the reader share the one `*sql.DB` pool on the one store
   instance (the harness wires one engine + one store into both the router
   and the bridge — `m17b_test.go:136-184`).
4. The count and the row list come from the SAME rows in the SAME read — so
   "waiting:1 with an empty row list" is impossible by construction. **The
   read-consistency suspect can only be closed with evidence: PRINT THE
   ACTUAL ROWS at failure.** If the print shows one real standing row, the
   read is honest and the class is a standing-row mechanism (below); if it
   shows rows that contradict the count, the read is broken and the print is
   the repro. Either way the recorded plan (RECON §68: "a future round could
   print the outbox's actual row list at failure") closes the suspect.

## 2. The harness's no-loop gap (the standing-row mechanism's home)

`m17b_test.go` runs the production stack — engine + router + bridge + the
real localnode upstream — but NOT the sync LOOP. The write hook is
`reg.SetOnWrite(func() { hub.emit("hibana:outbox", nil) })` (line 183): the
event fires, but nothing wakes a drain. The only rounds in the harness are
the boot pull (line 170), the post-login pull goroutine (line 200), and the
manual `SyncNow` the probe fires.

In the REAL product, any outbox row born after a round ships ~2 s later via
the loop's `WakeWrite` debounce (G9 — `internal/sync/loop.go:18,374-375`:
every Lane B write wakes the loop; the 2 s debounce drains), with the 5-min
cadence as the belt. **In the harness, a row born after the manual round
stands for the whole 30 s poll window — nothing ever drains it.**

And the round's own window closes: `Drain` loops `NextOutbox` until the
empty read (`internal/sync/outbox.go:549-556`) — a row born after that final
empty read is invisible to THIS round. `NextOutbox` selects
`state != 'dead'` (`internal/store/dao.go:875`), so a standing row of ANY
state (pending or inflight) would be picked by a NEXT round — there just
never is one in the harness.

## 3. The late-writer landscape (who could enqueue after the round)

The page (whiteboard.html + its JS at the island pin 6741cc05) is the only
writer active after `SyncNow`:

1. **queue.js's periodic retry** (`public/js/queue.js:238`):
   `setInterval(scheduleFlush, 15000)` runs FOREVER — online or not — and
   `scheduleFlush` arms a 1.5 s debounce into `flush()`. The flush's
   `navigator.onLine === false` early-return (line 115) NEVER blocks in the
   desktop/harness context (the local Lane B server is always up; the
   harness's Chromium has an OS network). An empty queue no-ops at
   `items.length === 0 → return true` (line 120) — so the tick alone writes
   nothing. **But a queue that RE-GAINED an item late posts it 1.5 s later,
   landing a new outbox row at Lane B → `EnqueueCoalesced` → a standing
   row the harness never drains.** A 15 s tick landing inside the 30 s poll
   window is exactly a marginal, timing-dependent class.
2. **whiteboard.js's save path** (`public/js/whiteboard.js:54-60`): every
   element change enqueues `{kind:'canvas', op:'upsert', data}` per element.
   A late fabric event (a debounced save, an `object:modified`/`text:editing:exited`
   firing after the probe's last interaction) would enqueue one element's op.
3. **The pre-beacon commit hook** (`whiteboard.js:1380`,
   `queue.js:254-256`): `pagehide` commits live text edits synchronously
   (`commitLiveEdits` → `enqueue` + the beacon re-send). The probe does no
   reload between `SyncNow` and the poll — so this arm needs an unexpected
   navigation to fire.
4. The desktop's own post-success arms are ruled OUT by the code:
   `retargetClientBorn` touches only hurdle/backlog_doc creates
   (`internal/sync/outbox.go:752-761`) and `clearSettingsSeats` only
   settings ops (lines 785-792) — neither enqueues for the canvas family.
   The pull writes mirror tables, never outbox rows.

## 4. The count arithmetic (why "born after the round" is the leading theory)

The probe's story enqueues exactly three outbox rows by the time of the
manual round:

| # | The story's write | The outbox row |
|---|-------------------|----------------|
| 1 | step 4 — the ONLINE sticky ("LN M17b wb sticky", drag + type + Escape) | `canvas_element.sync` (the new element) |
| 2 | step 4b — the seed's EDIT ('X') + the RECOLOR (pink) | ONE `canvas_element.sync` for the seed — the M17 coalescing collapses the two (`outbox_v2.go:314-327`: a later full-state sync of the same element deletes the earlier row) |
| 3 | step 6 — the OFFLINE sticky (drag + type + Escape, flushed at Lane B) | `canvas_element.sync` (the offline element) |

The round reported `uploaded=3` — **exactly the three**. The queue was
empty at the round's end (FIFO-until-empty would have shipped any fourth
row). Therefore a `waiting:1` poll-seconds later is either (a) a row BORN
AFTER the round (§2/§3 — the harness never drains it), or (b) the read
lying (§1 — the row-list print closes it with evidence). The print's
`created_at` alone discriminates: born-after-the-round timestamps name
mechanism (a); a pre-round timestamp on a shipped row would mean the drop
never landed — now excluded by the S4 surface (a failed drop reds with
DropErrs/Held, and the round was `code=ok`).

## 5. The evidence arm this dig builds (the recorded plan)

1. **A probe-only bridge method + route**: `/__probe/go/OutboxRows` →
   `ListOutbox` rows projected to `{seq, entity, entity_id, state, attempts,
   created_at, last_error}` (payloads deliberately excluded — no data spill
   into evidence logs). Probe-only: the m17b dispatcher (`m17b_test.go:264`)
   gains the case; ZERO product bytes (the sheet's own `OutboxStatus`
   surface is untouched).
2. **probe-whiteboard.mjs's failing check prints the row list**: the drain
   check's failure detail gains the rows (the same place the S4 arm prints
   the last snapshot + polls). The next hit names its mechanism verbatim:
   born-after vs born-before, entity + entity_id (which element), state,
   attempts.
3. **The local repro attempt (honest, bounded)**: run the probe locally and,
   independent of the check's verdict, dump `/__probe/go/OutboxRows` at
   +5 s / +15 s / +35 s after the manual round — the 15 s retry tick's
   window. If a row appears, the class reproduces deterministically enough
   to name the writer from the row itself. If not, the arm stands for the
   next CI hit. (The class is MARGINAL — a local green run proves nothing
   either way; the belt is the print, not the run.)

## 6. The fix arms, decided by what the row list names (NOT pre-built)

- **If the row is born-after-the-round** (the leading theory, §4): the
  HARNESS's no-loop gap is the cause, not a product bug — the product ships
  a late row in ~2 s via the write-debounce. The check's honest de-margin:
  while `waiting > 0` inside the poll window, re-fire the manual round
  (bounded — e.g. one extra `SyncNow` at ~half-window); a WEDGED queue still
  fails (a held row never drains regardless of rounds — the re-round makes
  no progress and the poll reds), while a legitimate late row drains. This
  keeps the check's teeth (a wedged queue reds) and stops the false red.
- **If the row list contradicts the count** (§1's (b)): the read is broken —
  the print IS the repro, and the fix rides what it shows.
- **If the row is pre-round with attempts > 0**: a real drain-class find —
  the round lied (code=ok with a held row) and the LastErr names it.

## 7. The tier2 rider (the recorded one-line CI amend)

`desktop.yml:733` — the M7 tier probe's evidence upload keeps the plain name
`probe-tier2` while all 23 other evidence uploads carry
`-a${{ github.run_attempt }}` (the S4 sweep's per-attempt evidence law: a
failed attempt's evidence must survive the re-run; the M7 attempt-2 evidence
zip had to be pulled locally before the re-run to survive it). The tier2
upload has NO consumer (the workflow's only download-artifact consumer is
the release job's name-stable `hibana-windows`, lines 1162-1163 — the S4-ter
law), so it is pure evidence and the suffix is lawful. **The amend:
`name: probe-tier2` → `name: probe-tier2-a${{ github.run_attempt }}`.**

## 8. What this audit did NOT do

- No local reproduction of the marginal class was achieved (nor expected —
  the recorded hits are rare and timing-dependent; the honest belt is the
  evidence arm, which names the mechanism on the next hit).
- The real-WebView2 class stays NOT VERIFIED from Linux (D-183, unchanged).
- The g1-smoke query-hop class: no new hit recorded (the one-retry belt +
  the pageReports print stand; nothing in this dig touches them).

credentials used, not stored
