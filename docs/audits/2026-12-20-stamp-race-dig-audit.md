# The stamp-race dig audit — the M15 delete-vs-edit seam's timestamp-resolution class (hit twice: 5523122 + run 50617191172)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-20 · Branch: full-port (post-M37b, the records tail d40579c) ·
Auditor: the M38 ritual session, ordered by the owner's call (the §70-promoted
candidate 1 + build in this session, the M36/M37 precedent).

The recorded candidate (RECON §70's honest find #1, verbatim): "the
timestamp-resolution race class has now hit TWICE (5523122 + 7c6d630) — a
third hit earns its own dig (the candidate list carries it)" — promoted by
§70 above the whiteboard-drain follow-up; the owner picked it at the M37
close. The dig's brief (the next-prompt's own words): the end-to-end audit of
the stamp-resolution seam + a deterministic local reproduction + a
deterministic fix or a recorded tolerance.

## 0. The failure's own shape (both recorded hits)

`TestM15DifferentialClientWrites` — the (D) block, "THE DELETE-VS-EDIT SEAM":
a server-known task is edited LOCALLY (a queued patch), deleted by ANOTHER
client through the live API, then `PullAll` lands the tombstone — and the
assertion at difftest_clients_write_test.go:744 demands exactly ONE conflict
row ("the delete-vs-edit seam must render ONE conflict … got 0").

- Hit 1 (§64, 2026-12-18, head 5523122): the sync-scenarios lane failed ONCE;
  the local reproduce answered fail 1 / pass 1; the failed-job re-run greened.
- Hit 2 (§70, 2026-12-20, run 50617191172 attempt 2): the same lane, the same
  assertion, "got 0"; the failed-job re-run greened; the full re-run ALL GREEN.

Both times: the server got the delete, the pull completed cleanly — and the
conflict never rendered. The row's fate in the failed runs: the moot patch op
was NOT swept, the row was kept, and the op drained to a named 404 drop
("gone server-side") — a local zombie (kept, never reconciled, no
"Needs your attention" surface).

## 1. The compared pair, pinned in the code (the §64 phrasing sharpened)

§64's close named the class "the live DELETE and the seam pull land within
the same stamp window". The dig's code walk pins the exact colliding pair —
the seam PULL is only where the comparison runs; the stamps themselves are
taken earlier:

- THE LOCAL EDIT'S STAMP — `PatchClientTask`
  (`internal/store/write_clients.go:179`, called from
  `clients_write.go:348` with `store.NowISO()`): the local PATCH bumps the
  mirror row's `updated_at` to the LOCAL clock's moment T1
  (`isoLayout = "2006-01-02T15:04:05.000Z"` — millisecond resolution,
  store.go:17), and enqueues the outbox patch op with
  `base = the pre-edit SERVED stamp` T0 (a SERVER moment, read from the row
  before the UPDATE).
- THE LIVE DELETE'S STAMP — the server's DELETE route
  (`hibana-source src/routes/module.ts:155`) writes the tombstone through
  `writeTombstone` with its default `deleted_at = new Date().toISOString()`
  (`src/services/sync/tombstones.ts:85`) — the SERVER clock's moment T2,
  same fixed-width millisecond shape.
- THE COMPARISON — `applyTombstonesTx`
  (`internal/store/delta_tombstones.go:194`):
  `if !exists || stamp >= t.DeletedAt { continue }` — where `stamp` is the
  local row's own moment (`localRowStampTx`: COALESCE(deleted_at, updated_at))
  and `t.DeletedAt` is the tombstone's. **`stamp` after a queued edit is the
  LOCAL clock's T1 — compared against the SERVER clock's T2.**

So the colliding pair is **the LOCAL EDIT's stamp vs the LIVE DELETE's
tombstone stamp**, compared at the seam pull. The test runs the local PATCH
(in-process, microseconds) then the live DELETE (localhost HTTP to the
localnode, ~1–5 ms) back-to-back: when both stamps land in the SAME
MILLISECOND, `T1 == T2`, the freshness skip fires ("a fresher local state
survives the tombstone"), the delete-vs-edit arm at line 212 is never
reached, and the conflict count answers 0. Sub-millisecond localhost round
trips on a warm CI runner make the collision rare but real — twice in the
recorded corpus, "nondeterministic at the margins" exactly as §64 closed it.

## 2. The product-level severity (this is not only a test flake)

The same comparison runs in the REAL product — and there the two clocks are
DIFFERENT machines. A user whose PC clock runs even a millisecond ahead of
the server at that moment suppresses the delete-vs-edit conflict for an
edited row; a skew of seconds suppresses it for a whole skew-window of rows.
The consequence chain (pinned in the code): the tombstone is skipped → no
conflicts row → the moot patch op is NOT swept → the drain ships it → the
server answers 404 (the row is gone) → the drain's 404 arm drops the op and
NAMES the drop in the round message (round.go:287-294) → **the mirror row
stays forever: kept with the local edit, never reconciled, and the §8.4
"Needs your attention" surface (Restore-as-new / Discard) never renders**.
The edit itself is never silently lost (the row + the named drop) — but the
seam's whole contract (spec §8.4: "never lose the edit silently" THROUGH THE
CONFLICT SURFACE) is suppressed by a clock comparison it was never meant to
carry. The 5s watermark overlap re-serves the tombstone on the next pulls,
and each re-serve hits the same skip (the row's stamp is unchanged) — until
the overlap window passes and the tombstone stops arriving.

## 3. The rest of the seam audited (no other cross-clock comparison)

Every other stamp comparison on the pull path is SAME-CLOCK (server vs
server) or coarse:

1. `rowFreshness >= t.DeletedAt` (delta_tombstones.go:185) — same-page
   upserts' `updated_at` (served) vs the tombstone (served): the
   newer-upsert-wins belt, the soft-delete's own echo — both SERVER moments.
2. The rebase arm `updated > *entry.base` (dao_delta.go:543) — the served
   row's `updated_at` vs the patch's base (the last SERVED stamp): server vs
   server. Deterministic.
3. The canvas LWW arm `updated > *entry.base` (dao_delta.go:523) — the
   served stamp vs the CLIENT-supplied `updated_at` — cross-clock BY
   CONTRACT (the web's own LWW semantics, the M17 decision, recorded); not
   this class, unchanged.
4. The watermark `since = cursor − 5s` + the server's STRICT `updated_at >
   since, deleted_at > since` (sync.ts:10) — the overlap belt covers the
   window; the tombstone is always served in the seam's shape.
5. `trashRetention` (7d aging) — coarse by design.
6. The queued-DELETE verb: `DeleteClientTask` removes the local row
   outright (write_clients.go:311) — `!exists` skips on the tombstone, the
   op drains; no stamp comparison, no race.

**The one cross-clock comparison that decides a verdict is the (2) skip's
`stamp` for a row whose only freshness is a QUEUED LOCAL EDIT.** That is the
class's whole home.

## 4. The deterministic local reproduction (designed, store-level)

The class reproduces DETERMINISTICALLY at the store level with literal
stamps — no clocks, no timing, no harness:

1. Seed a clients-family task row through `ApplyDeltaPage` with
   `updated_at = T0` (the served stamp).
2. Enqueue the patch op: `Entity "task.patch"`, `BaseUpdatedAt = T0` —
   exactly what `PatchClientTask` enqueues.
3. Bump the row's `updated_at` to `T1` (the local edit's stamp — what the
   local write path does), chosen EQUAL to the tombstone's moment below.
4. Apply a delta page carrying `{Entity "task", DeletedAt = T1}` — the
   same-millisecond collision, manufactured verbatim.
5. Assert the fixed law: ONE conflict renders, the row is kept, the moot op
   is swept. On the CURRENT code this answers "no conflict" — the repro
   fails before the fix and greens after it, which IS the mechanism's proof
   (the M37 audit's "print is the repro" spirit, one level deeper: the
   literal-stamp test is the repro).

The belt's companion arms (the fix's regression pins): the STALE-tombstone
case (a restore re-served the row AFTER the delete: `base > DeletedAt` → the
row + its queued patch must stand, no conflict) and the TRASH-echo case (a
soft-delete family row whose `deleted_at` equals the tombstone's stamp → the
trash view keeps it, unchanged semantics — TestApplyDeltaTombstoneSequencing
(3) already pins this and must stay green untouched).

## 5. The fix arms (decided by the mechanism, not pre-built)

- **THE DETERMINISTIC FIX (the leading arm)**: for a row with a QUEUED
  PATCH, the delete-vs-edit verdict must not consult the local row's stamp
  at all — the honest comparison is the TOMBSTONE vs THE EDIT'S BASE
  (`t.DeletedAt` vs `entry.base`), both SERVER moments, same clock,
  deterministic in both directions:
  - `base == nil || t.DeletedAt >= base` → the server's delete postdates the
    state the edit was built on → the delete-vs-edit CONFLICT renders (the
    row kept for Restore-as-new, the moot ops swept) — regardless of where
    the local clock sits.
  - `base > t.DeletedAt` → the tombstone is stale (a restore re-served the
    row after that delete; the serve the edit was built on already saw past
    it) → the row and its queued patch stand; the patch drains onto the
    restored row.
  - The local-stamp skip keeps its current semantics for every OTHER row
    (soft-deleted trash rows, plain mirrored rows, queued-delete rows) —
    for those, the row's stamp is a served or trash moment (same clock as
    the tombstone), and the trash-echo protection must be preserved: a
    locally soft-deleted row (`deleted_at` set) keeps its `deleted_at >=
    DeletedAt → skip` arm BEFORE the patch decision, so the trash view and
    its echo are untouched.
  - The standing-conflict dedupe stays before any conflict insert.
- **THE TOLERANCE ARM (rejected as the primary)**: a `time.Sleep(2ms)`
  between the edit and the delete in the harness would make the TEST
  deterministic (two different milliseconds) but leaves the product seam —
  the real-user clock-skew suppression of §8.4's surface — standing. It is
  the band-aid; recorded here for completeness.
- **THE EVIDENCE-ONLY ARM (rejected)**: print the compared stamps at the
  skip and wait for hit 3 — the class has already hit twice and the
  mechanism is now provable locally; waiting adds nothing.

The fix's blast radius: `applyTombstonesTx` (one function, the (2)/(4) arm
order for patch-dirty rows + the trash guard for soft-delete tables) + the
repro/belt tests. NO server bytes, NO island bytes, NO pin movement, no
workflow bytes. The harness (D) seam assertion stays EXACTLY as written —
with the fix it is deterministic (any same-ms collision still renders the
conflict), so the flake dies without touching the test's teeth.

## 6. What this audit did NOT do

- No live-UI verification (the class is a store-level seam; the harness
  battery TestM15DifferentialClientWrites exercises it end-to-end against
  the real localnode — that battery stays the round's end-to-end proof).
- The real-WebView2 class stays NOT VERIFIED from Linux (D-183, unchanged).
- The desktop.yml branches-mangling cleanup stays recorded (the S04 risk
  note — its own future round).
- The whiteboard-drain class's arms (the M37 channel + re-nudge + print)
  stay armed and untouched by this round.

credentials used, not stored
