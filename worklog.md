# Worklog S23 — the notebook/vault lane (2026-12-08)

Session S23 of the desktop port (spec §15A row S23 — NOTES PART 2). The
package: the vault's read family (bootstrap, the card list with every
view/sort/filter, the note read, the export.md download), the write family
(12 cores — the note lifecycle incl. the both-ops restore's vault twin,
the folder CRUD with both cycle rejections, the two copy-never-move
imports), the 8-arm differential battery, the notes scenarios 2-8, and
the probe's vault arms (69 checks) — all green, both exit checks met.
Every milestone pushed the moment it went green (the S22 lesson held —
four pushes, zero lost work).

THE FIND of the session: THE LWW-BASE LAW — the vault cores shipped patch
ops without BaseUpdatedAt, and the §8.4 rebase silently skips the
changed-on-server flag without a base; the scenarios' first run caught it
and the fix is now a recorded law for every future write family
(decision 95 + RECON §26.2). The other S23 laws: the starred residual
(96), the folder delete's queued-op sweep (97), the queued-restore-wins
round (98), the camelCase alias coercion (99).

The probe's own finds: the save-chip poll must be ATOMIC (the 'saved'
state lives 2200ms; a page.$ + getAttribute pair can step over the whole
window on a loaded box) + the persisted-view quirk (the view rides
localStorage — return to All-notes before asserting list surfaces after a
reload). Both root-caused, never worked around.

VERIFIED: the battery + the scenarios + the probe green TWICE
CONSECUTIVELY against the real localnode at SYNC_REF; vet linux/windows +
go test -race all 14 packages green at the final tree; the island
checksum gate 69 files @ cae1f1f6; hibana-source main verified unmoved
(READ-ONLY all session). CI at the pushed head (the probe lane renamed
S22+S23 + the sync-scenarios + localapi lanes grown the S23 tests).

ADDENDUM (the follow-up health-check session, same day): the close-out's
CI line did not survive contact with the first FULL run — `f193d69`'s
probe lane ran RED (the S18 airplane E2E's FA-pass SetLanguage evaluate
racing the S233 post-sync reload the corner ✕ close fires when a
Retry-land drain pulled rows; the airplane step also blocked the
S19/S21/S22+S23 probe steps, so the notes probe never ran at that head —
the build + localnode + sync-scenarios lanes were green). Root-caused
(desktop-sync.js's close listener honors the pulled-boards verdict BY
DESIGN; the PROBE raced it — a 40ms window; the same app code passed
the airplane step at every S23 milestone head M1-M3, so a rare timing
race, not a regression) and fixed
in `a49055b`: the evaluate RETRIES on the settled page (SetLanguage is
idempotent; the goto's dir=rtl check stays the flip's proof — the
#db-sync-done tolerance pattern with verification, RECON §26.8 (d));
GREEN ×2 CONSECUTIVELY locally (35 checks, 65.0s + 64.0s). The
follow-up session re-verified at `a49055b`: vet linux+windows, `go test
-race ./...` all 14 packages, the island checksum gate (69 files @
cae1f1f6), the S23 exit checks fresh (TestS23NotesScenarios PASS +
TestS23DifferentialNotesVault PASS vs the real localnode at SYNC_REF),
hibana-source main still unmoved at cae1f1f6, and CI green on the pushed
head. The honest intermediate-head CI history (the expected Retry-arm
churn at M1-M3, the YAML colon at M4) is recorded in the S23 ledger row.

---

# Worklog S22 — the quick/sticky notes lane (2026-12-08)

Session S22 of the desktop port (spec §15A row S22 — NOTES PART 1). The
package: the notes.html island embed (the fourth page document, 63→69
files), the quick/sticky notes Lane B (13 endpoints — the reads + the
writes + the full markdown render stack), the 10-arm differential battery,
and the 41-check offline probe — all green, both exit checks met. One real
design gap found + fixed (the moot-family corner → the both-ops restore);
one upstream web wart found + recorded (the unauthed-boot preload
rejection); the pre-existing lazy emoji-data gap closed as a side effect.
ONE sandbox recycle hit mid-session with two milestones local-only — both
lost + rebuilt from the record; every later milestone pushed the moment it
went green (the C1 lesson paid in full).

## What happened

1. Health check: CI green at 952be89 (run 47968236722); vet linux+windows;
   -race 14 packages ALL GREEN; the island gate OK (63 files @ cae1f1f6);
   source verified unmoved at cae1f1f6.
2. The recon: quicknotes.ts + quicknotes-cores.ts + quicknotes-helpers.ts
   (the 13 routes, the zod grammars, the shared cores, the fragment
   templates); notes.html's graph (21 sheets, 19 scripts, the S105
   guardian, the reveal gate); the items' storage shape (content JSON, no
   satellite table); the transport law (the widget is htmx = the ONLINE
   dashboard's; the direct arms are JSON); the icon set's gaps (4 new
   glyphs in the shared iconBody).
3. THE BUNDLE: the manifest + NOTES strip/insert ops + the serving lanes
   (ui.NotesMiddleware + LaneA) + the verifyDist gates; the cascade audit
   (notes.css mid-cascade — RECON §25.2); the reveal-gate swap (the
   InjectShellState anchor — §25.1).
4. THE READS + THE WRITES + THE BATTERY: 9 store cores (the
   item-content-patch law — decision 91; the move's one-op shape —
   decision 92; the id-window overlay), the render stack (the full
   markdown.ts port), the handlers (the zod grammars + the htmx law), the
   outbox vocabulary + pathFor. The battery's 10 arms green twice
   consecutively; three first-pass build bugs fixed at the root (the
   bare-POST dispatch fallthrough, the note_date NULL scan, the slash
   guard).
5. THE PROBE: 41 checks — and the two finds: the moot-family corner (the
   both-ops restore — decision 93) + the unauthed-boot preload wart (the
   named allowance — RECON §25.6). One flake root-caused to the
   revive-timing arm (the reconnect now retries the manual round once).
6. THE RECYCLE: after M1+M2-M4 were committed locally but NOT pushed, the
   sandbox recycled — both lost. Rebuilt from the session record with
   every fix pre-baked (the battery went green on the rebuild's FIRST
   run); M1+M2-M4 re-landed as 4457788 + c8d306e; M5 landed as e205cc2
   after the SECOND recycle (which cost nothing — everything was pushed).
7. The docs: PROGRESS (the S22 row + decisions 91-94), RECON §25, SYNC
   §7's S22 note, PARITY (row 13 + the 13 endpoint rows), the CI lanes
   (the probe lane 45→50m + the battery in the sync-scenarios lane).

## Verification

vet linux+windows + go test -race ALL GREEN at the final tree; the battery
green twice consecutively + re-proven after the both-ops change; the probe
41 checks green twice consecutively + 6 more runs after the hardening; the
island checksum gate 69 files @ cae1f1f6 (deterministic, the existing 63
byte-identical); CI green at 4457788 + c8d306e, e205cc2 in flight at the
docs commit.

---

# Worklog S21 — the recurrence port (2026-12-08)

Session S21 of the desktop port (spec §15A row S21 — TO-DO PART 3). The
package: resetDueRecurring ported exactly + its parity battery (six timezone
arms against the real localnode), the two wiring homes (the board read +
after every pull), scenarios 4-8 for the To-do, the probe's write arms
(EN/FA/dark), and the airplane round — all green. Two local bugs found +
fixed + pinned (the S20 parser's null arm; the restore's row→body grammar);
one genuine upstream web bug found + recorded (the undeclared undoTimer).
hibana-source READ-ONLY all session (verified unmoved at cae1f1f6;
resetDueRecurring itself was found CLEAN — the read-only exemption never
triggered).

## What happened

1. Health check: CI green at e81cbc7 (run 48007900444); vet linux+windows;
   -race 14 packages ALL GREEN; the island checksum gate OK (63 files @
   cae1f1f6); the Go SDK re-provisioned (1.27.2, /tmp wiped); bun install;
   pw browsers re-provisioned.
2. The recon: services/sadhana.ts's resetDueRecurring chain (todayIn's IANA
   shape test + the Intl fallback; recurringDue's pure grammar — the empty
   CSV's Number('')===0 Monday quirk, the JS Number() decimal/exponent/hex
   parsing, the 'YYYY-MM' month compare, the NaN arms); the call sites
   (the board load + the 03:17 cron); THE STAMP VERIFIED (sadhana.ts:144
   carries updated_at = now — the server STAMPS every reset); the delta
   apply's merge (a served non-dirty row REPLACES the local one — no LWW
   compare on the plain upsert path).
3. internal/store/recurrence.go — the port (TodayIn moved here from localapi
   as the ONE shared twin; RecurringDue; ResetDueRecurring — ONE transaction,
   the SELECT gate verbatim incl. the no-cleared_at law, the UPDATE with the
   stamp, NO outbox op). The wiring: serveSadhanaBoard's reset before
   loadSadhanaAll + Engine.PullAll's post-pull pass (inside the round
   serializer; the me cache the tz source).
4. The batteries: TestRecurringDueGrammar + TestResetDueRecurringCore
   (always-on, 50+ grammar arms + the core's gates); TestS21RecurrenceParity
   (six tz arms, the probe-row today oracle, the API-created + direct-stamped
   + byte-identical-copied fixtures); TestS21TodoScenarios (4-8, the
   recurrence idempotence round as scenario 8).
5. The probes: probe-todo.mjs's write arms (the offline create/edit/
   complete/delete through the page, the recurrence reopen at the board
   load, the reconnect round — 34 checks); the airplane round
   (TestS21TodoAirplaneE2E + probe-todoair.mjs: the 401 mid-drain, the
   dead-letter Retry, the loop's post-pull reset — 18 checks).
6. THE FINDS: the S20 parser's null arm (the page's edit modal always sends
   the deadline nulls — every page-driven edit 400'd at Lane B; fixed at
   the root + pinned in the S20 battery); the restore's row→body coercion
   (scenario 6's wedge class); the upstream undoTimer (recorded; the
   probe's named allowance). The airplane arm's own harness lesson: a
   direct DB stamp that must reach the mirror through a pull has to move
   updated_at (RECON §24.4).
7. CI: the sync-scenarios lane grows the two S21 batteries; the probe lane
   grows the airplane round (35→45m). All green at every pushed head.

## Credentials used, not stored.

## Status

Done and verified: the four exit checks (the parity test green; scenarios
2-8 for the To-do green; the UI probes EN/FA/dark green; the offline
end-to-end green). Not verified: the Windows-side runtime (no Windows host
in the sandbox; the Windows CI lane green). The undoTimer web fix is the
next source session's call.

# Worklog S20 — the To-do writes (2026-12-08)

Session S20 of the desktop port (spec §15A row S20). The package: the To-do
WRITE path end to end — the store write cores, the outbox's To-do entities,
the id-window overlay, the sub-op cancelation, the whole-set seam's S20
rules, the handlers + the two fragment arms, the differential write battery
and the scenarios-2+3 battery — all green twice consecutively against the
real localnode at SYNC_REF. hibana-source READ-ONLY all session (verified
unmoved at cae1f1f6). A latent S19 fragment bug (the fa-IR hour padding)
found by the battery + fixed.

## What happened

1. Health check: CI green at c9f147e + 9be9d1b (run 47921357776); vet
   linux+windows; -race 14 packages ALL GREEN; the island checksum gate OK
   (63 files @ cae1f1f6); the Go SDK re-provisioned (1.27.2); bun install;
   hibana-source main verified unmoved (the S285 OTP row the only landing
   since S18 — its desktop half already paid at S19's pin move).
2. The writes' recon: tasks.ts + notes.ts + quadrants.ts + archive.ts against
   the samples' write arms; the S05 client-id/tombstone contracts they carry;
   the S16/S17 write-core pattern. KEY VERIFICATION: the bundled page speaks
   PURE JSON (17 write call sites through its api() helper — zero htmx), and
   the server PRESERVES the client id on every sadhana create.
3. internal/store/write_sadhana.go — 19 write cores (each ONE transaction):
   the task lifecycle, the journal's two route arms, the legacy clear, the
   quadrants, the purge, the recurrence-history clear. The id-window overlay
   with the superRefine guard + the residual pinned/progress op; the sub-op
   cancelation's payload shape (only the never-shipped + hard-deleted sweep).
4. internal/sync/outbox.go pathFor's To-do kinds + the quickadd/note create
   belts + the clear-verb collapse; dao_delta.go's seam switch-on (the
   journal keep/exclude, the tags/history keeps, the quadrant/marker keeps,
   the archive-clear delta skip, the heldPosition overlay, the orphan
   sweeps).
5. internal/localapi/sadhana_write.go — the zod grammars field-for-field
   (toEnDigits, the toBool strings, renameSchema's required-nullable name),
   the htmx-vs-JSON decision (decision 83), the edit + updates fragments
   byte-exact (the arrow-right icon + the {title} fill + the Number('')===0
   day-0 quirk ported).
6. The batteries: TestS20DifferentialTodoWrites (11 arms) +
   TestS20TodoScenarios (scenarios 2+3) + the store battery (16 tests) —
   green TWICE consecUTIVELY; the full CI-lane suite (37 localapi subtests +
   12 sync subtests) green; vet linux+windows + -race clean.
7. THE S19 FIND: noteDate's fa-IR short time had a zero-padded hour (ICU's
   pattern is H:mm — '۰:۴۰' not '۰۰:۴۰'); only visible at single-digit
   hours — every prior run's clock masked it. Fixed in sadhana_render.go;
   the lesson recorded (RECON §23.4).
8. Docs: PARITY's 23 remaining diff:todo rows ticked; PROGRESS's S20 row +
   decisions 83-86; RECON §23; SYNC §7's scenario note; the S21 prompt.

## Verification

- TestS20DifferentialTodoWrites: green twice consecutively (the real
  localnode at SYNC_REF, the drain, the server state read back).
- TestS20TodoScenarios: scenarios 2 + 3 green twice.
- The full gated suite (S13/S14/S18/S20 sync + S15/S16/S17/S19/S20 localapi):
  all green locally.
- go vet linux + GOOS=windows; go test -race ./... — 14 packages clean.
- The store battery (16 tests) green.
- NOT verified: the Windows runtime (no Windows host — the CI Windows lane
  builds it); the page-level offline write story (S21's UI probes).

## Notes

- The htmx write arms stay Lane C (decision 83) — the page never sends them.
- The overlay's honest record: the S05 contract means the 404-window class
  cannot arise through FIFO; the overlay closes the dead-create corner
  (decision 84).
- The recurrence boundary held (RECON §22.6): no write-side reset; S21's
  parity test owns it.

# Worklog S16 — the Kanban writes (2026-12-07)

Session S16 of the desktop port (spec §15A row S16). The package: the cadence
switch + the tracker re-base, the task write endpoints through the outbox, the
labels family, the differential write battery — all green on the real server
three consecutive runs. hibana-source untouched (desktop-side only).

## What happened

1. Health check: CI green at 14b2067 (run 47725337336); vet linux+windows; -race
   14 packages; island gate (58 files @ 53315f85); bun install; the S13/S14/S15
   batteries re-proven green before any change.
2. The cadence switch (RECON §17.5's discrepancy closed): syncLoop + SetOnLogin
   onto PullAll; the counts re-based onto rows.
3. The store write cores (write_devtask.go / write_helpers.go / write_labels.go):
   guards + mirror apply + EnqueueCoalesced in ONE transaction; the S13 route
   table's payload shapes; the sub-op cancelation (the bare + composite +
   blocker-side dep.add payload shapes — the third would wedge the queue on a
   400; the battery's unit twin pins it).
4. The whole-set seam completed (dao_delta.go): the verb-aware keep/exclude, the
   dep FK guard (a served edge for a locally-absent task filtered at insert — the
   deferred constraint would fail the COMMIT), the orphan sweeps (with the
   queued-tag.add placeholder exception), the reorder overlay, the archive-done
   project keep.
5. The handlers (kanban_write.go + labels.go): the zod grammars field-for-field,
   the server's error codes at the server's statuses, the warm-gate Lookup,
   GET /api/tags's JSON arm.
6. THE FIND: the differential battery's labels arm went red on its second run —
   a follow-up op on a locally-created label 404s at drain (the server mints its
   own uuid; zod strips the payload's id) and DROPS. The id-window coalescing
   closes it: a queued create means the patch OVERLAYS the create (+ rewrites the
   by-name link ops); a merge/delete cancels the create. Root-caused, not
   normalized away (decision 69, RECON §18.1).
7. The tracker re-base (decision 60): OutboxCards + OutboxStatus + the
   hibana:outbox event + the desktop-sync.js overlay (the badges through the
   island's own HibanaChips renderer; the count/line read tracker+outbox).
8. The differential write battery: live vs router→cores→drain, the server state
   read back live as the assertion; green on the real server 3×; the
   label-race 409-drop-and-surface proven; the outbox empty at every checkpoint.

## Verification

- go vet ./internal/... + GOOS=windows go vet ./... PASS.
- go test -race ./... 14 packages ALL GREEN.
- TestS13SyncScenarios + TestS14SyncScenarios + TestS15DifferentialKanban green
  against localnode @ SYNC_REF (cae1f1f6).
- TestS16DifferentialWrites green on the real server THREE consecutive runs.
- The island regenerates byte-identical (--check OK, pin 53315f85 unchanged);
  desktop-sync.js regenerated with the overlay (the verifyDist tripwires +
  the OutboxStatus/hibana:outbox needles).
- CI: desktop.yml's sync-scenarios lane now runs the S16 battery on every push.

## Not verified

- The Windows runtime (the CI lanes are the only Windows surface; no Windows
  host in the sandbox).
- The live-prod write (localnode at SYNC_REF is the deployed generation).


# Worklog — the full Hibana desktop port

> **This worklog starts at the repo split.** This repository
> (`assadigit/hibana-desktop`) was seeded from `assadigit/hibana-kanban@95b66d6`
> on 2026-12-04 (the split procedure is `HIBANA-DESKTOP-SPEC.md` §12, session
> S01). The full history of the Kanban-only app — sessions S211–S280, the M1+M2
> milestones, every dogfood round — lives in hibana-kanban's worklog:
> https://github.com/assadigit/hibana-kanban/blob/main/worklog.md
>
> The port is delivered in 30 sessions (`HIBANA-DESKTOP-SPEC.md` §15A). The
> session ledger and verification record live in
> `docs/desktop/PROGRESS.md`. Entries below are the full-port sessions
> (S01…S30), newest first.

## Session S15 — Lane B framework + Kanban reads (2026-12-07)

The port's Phase 4 opens: **the mirror is READ for the first time** (RECON §1's
"nothing reads the mirror" is closed). Desktop-side only — hibana-source
untouched, no working branch, both pins ride unchanged (island 53315f85, SYNC_REF
cae1f1f6 on desktop.yml's sync-scenarios lane, decision 55).

**The framework (internal/localapi):** ONE registry, TWO dispatchers — the
router's Lane B and the bridge's ui.Request consult the same Lookup (the
island's hibanaFetch seam stays until S17's migration). Ownership is
request-shaped: method-exact; the kanban reads owned only on a WARM mirror
(`mirror.user_id` + `mirror.pulled`, both cadences stamp — the cold-start
passthrough keeps a fresh install's first board render byte-identical to the
old app); the list's htmx arm + a VALID q arm ride Lane C; the chrome trio
owned exactly when cached. The validators port the server's zod semantics
(whole-parse-failure→defaults, the legacy status map, the empty-string
tolerances, the uuid VARIANT nibble rule — RECON §15.3) and errjson.go carries
the server's errJson shape + the weak FNV-1a-over-UTF-16 ETag, cross-pinned
against the server's own recipe on ASCII/Persian/astral vectors. NO mirror
migration: the identity/pulled/chrome rows ride the meta table.

**The reads:** GET /api/projects (the JSON arm — the conds, the ORDER BY
grammar, loadTags' per-project TagRow arrays) and GET /api/projects/:id/devboard
+ ?lean=1 (the eight-key payload; the effective-deadline triple RE-DERIVED
read-side — decision 57's read half, a dangling sprint_id reads unassigned; the
☑ doc_checked grammar; shot_count; the empty-set guards) — ported
query-for-query with file:line citations to the server source.

**The differential battery (§14.2), GREEN on the real server three consecutive
runs:** the same fixtures into the localnode AND the mirror (pulled through the
PRODUCTION path — PullAll's delta + RefreshChrome's chrome capture), the same
requests live vs local (through the REAL router), with the documented
normalizer (status/content-type exact; ETag presence+grammar with the value
excluded — the chrome cache the exception, its values compare AND match; JSON
objects unordered, arrays ORDERED; ids/timestamps/sets EXACT — nothing else
normalized, a difference is a real divergence). Cases: 11 switcher arms, 6
board arms (every deadline arm + the 404s + lean), the trashed-project flow,
the chrome trio byte-exact, the fall-through contract. The battery's FIRST run
caught a real bug (the lean payload's empty sets marshaled null) — fixed at the
root.

**Two latent bugs the extended fixtures exposed, both root-caused:** (1) the
api.Client's list decoder read `tags` as strings — the wire carries TagRow
objects, so ANY real account with project tags failed the whole v1 list pull's
decode (a production bug that predates S15; fixed in api/types.go, the sync
fake re-pinned to the real shape); (2) scenario 1's mirror==server count only
spanned the fixture board — honestly widened to every server board. The
fixtures gained an additive deadline block (a second board covering every
effective-deadline arm + a category-linked task + a dep edge + a pinned
screenshot + a project-tag link); the localnode smoke passes at the ISLAND pin
and the S13+S14 batteries stay green.

**Decisions 63–66** (the warm gate, the read-side triple, the chrome cache, the
GET /api/projects/:id reclassification) + **RECON §17** (the normalizer's
ceiling, the cadence discrepancy — S14's message claims the cadence rides
PullAll but main.go still calls SyncOnce; the S16 first-task candidate) +
PARITY: 5 rows ticked Done, 1 row reclassify-noted. desktop.yml's
sync-scenarios lane now runs the differential battery on every push.

**Honest limits:** the Windows runtime lanes rode the pushed heads (the
post-R1 flow); the live-prod read through Lane B is not run in this sandbox
(the reads are proven against the localnode at SYNC_REF — the deployed
generation); the island's offline PAGE flows (kill-the-server probes) are
S17/S18's island-migration work.

**Next (S16):** Kanban writes — tasks CRUD/move/reorder/complete/delete/
archive-done/clear-done, labels + task labels, the outbox rows verified; the
cadence switch + decision 60's tracker re-base first.

## Session S14 — DELTA PULL + CONFLICTS + SYNC UI: the pull engine, the merge rules, the Sync sheet, and the scenario battery (2026-12-07)

**The package (spec §15A S14 + §8.4/§8.5 + SYNC.md §1–§6):** the pull side of
the unified sync engine — the delta endpoint's client, the §8.4 merge rules,
the conflicts actions, and the §8.5 status UI. Exit checks met: **scenarios
1, 3, 5, 6, 7, 13 green on the real server (twice consecutively) + the sheet
probe green.**

**What landed:**

1. **The pull engine** (internal/sync pull.go): the five scopes; strict-since
   + the CLIENT-side 5s overlap (since = watermark − 5s); the cursor protocol
   (the same scope+since every page, next_cursor verbatim); pages applied ONE
   transaction each with the watermark landing inside the FINAL page's own
   transaction; ETag/304 cadence polls (the page-1 validator persisted per
   scope, a 304 keeps the watermark); the 404 → v1 fallback SHARED between
   projects+kanban (one SyncOnce pass — no double-counted boards; decision 59).
2. **The store's page apply** (dao_delta.go + delta_tombstones.go):
   parent-first delta upserts (projects→strategies→sprints→dev_tasks) with
   `PRAGMA defer_foreign_keys` as the same-page belt (decision 57); whole-set
   replaces that PRESERVE rows an unsynced outbox entry owns (the §8.4
   never-overwrite seam, checked inside the apply transaction); the rebase
   (a patch whose server updated_at moved past base_updated_at: the fresh row
   + the local patch overlaid + "changed on server"); the tombstone
   sequencing (newer-upsert-wins, the soft-delete echo keeps the trash row,
   unmirrored entities ignored); delete-vs-edit → the conflicts row carrying
   the LOCAL EDIT (the row + the queued patch overlay — decision 61) with the
   moot ops dropped; the 7-day local trash aging (decision 62); migration v6
   (the project_tags home) with the §14.3 recipe extended.
3. **The conflict actions**: RestoreConflictAction (a fresh client UUID —
   google/uuid promoted to a direct dep — EnqueueCoalesced create + resolve)
   and DiscardConflictAction (drop the copy + the family's ops + resolve).
4. **The sync status UI (§8.5)**: the modal's Sync-details section (last sync
   time, per-area counts, the NAMED held ops, the dead ops with Retry,
   Needs-your-attention with Restore-as-new/Discard — the Go SyncStatus
   binding, click-time resolution, escaped server strings); the toolbar's
   QUIET STATUS LINE (Everything is saved / N changes waiting to send /
   Offline — the SAME tracker source as the button's count, decision 60);
   EN/FA, logical properties, reduced-motion; main.go's cadence + post-login
   pulls and the round's sync step all ride PullAll (pulled = ROWS now).
5. **The scenario battery** (scenarios_s14_test.go, the S13 harness's shared
   gate + the proxy's new OFFLINE script — a hijack-close BEFORE the server,
   a real transport failure): scenario 1 the first full pull; 3
   offline→reconnect (the one-held-head-per-round contract, the FIFO drain);
   5 the same-field race (rebase + LWW); 6 delete-vs-edit both directions
   (Restore re-creates the edited copy with a fresh id; Discard drops); 7
   tombstone propagation across the Kanban family + the project soft-delete's
   trash row; 13 the v4 snapshot (store.MigrationSQL, the §14.3 accessor)
   → v6 → the 404 fallback with the legacy rows surviving.
6. **The sheet probe** (scripts/probe-syncsheet.mjs): 26 checks on the real
   island bytes — the three quiet-line states + no layout shift, the sheet's
   sections + actions, the FA/RTL/dark mirror, zero page errors. ALL PASS.

**The two scenario-forced root causes (both fixed in the store, pinned):**
the conflict verdict had to become IDEMPOTENT across scopes (tombstones are
not scope-filtered — every scope's apply walks them; a standing unresolved
conflict now guards the row — decision 58, RECON §16.1), and the conflict's
local copy had to carry the EDIT overlay (Restore re-creates the edited
truth, never the stale pre-edit row — decision 61).

**The honest limits:** the Windows runtime is proven only by the CI lanes
(building green on the pushed head at the time of writing; no Windows host
in this sandbox — unchanged since S01). The engine's delta pull is proven
against the localnode at the SYNC_REF pin (the deployed generation); the
owner's own machine's first live pull rides the R2 dogfood. hibana-source
untouched (desktop-side only, per the plan). The tracker→outbox re-base for
the badges is deliberately left to S16 (decision 60 — the seam is recorded).

**Next (S15):** the Lane B framework + Kanban reads (spec §15A S15) — the
handler registry, the validators, the chrome endpoints from cache, the
differential-test harness + normalizer, and the Kanban read endpoints.

## Session S13 — OUTBOX V2: the drain rules, coalescing, the full Kanban route set, and the §14.3 harness (2026-12-07)

**The package (spec §15A S13 + §8.3):** the outbox's v2 drain — the spec's
push contract verbatim on the S12 shape — plus the coalescing enqueue, the
Kanban family's complete route set, and the first three §14.3 sync scenarios
proven against the REAL server. Exit checks met: **scenarios 4, 10, 11 green
on Kanban entities** (twice consecutively locally; the lane's first CI run
green).

**What landed:**

1. **The state vocabulary** (decision 52): `pending` / `inflight` / `dead`.
   No 'held' state (attempts + the loop's backoff derive retry eligibility);
   'inflight' marks mid-send and store.Open's RequeueInflight sweep replays
   crash victims at boot (safe — idempotent creates, the S05 contract);
   'dead' KEEPS its row for the Sync sheet's §8.5 "failed (Retry)" (the v1
   drop is superseded; the dead-letter test re-pinned to the stronger
   contract: row kept → dead-only queues no-op → Retry revives → the revived
   op lands).
2. **The drain rules** (internal/sync/outbox.go): the §8.3 status table —
   409 now drops AND SURFACES by name (DrainResult.Surfaced — a drop is a
   user-visible data event); 5xx dead-letters after 5 as a standing 'dead'
   row; transport-unknown holds+stops but NEVER dead-letters (decision 53 —
   offline is not op death); the backoff ladder BackoffDelay 1s→60s+jitter +
   NextDrainDelay (RateHit → the next 60s window) wired into main.go
   syncLoop's new adaptive drain timer.
3. **Coalescing** (store.EnqueueCoalesced — the S15+ Lane B entry point;
   EnqueueOutbox stays the raw primitive): reorders (and the whole-set
   categories.set verb) collapse to the last; create→edit→delete of a
   never-synced item cancels the whole family; consecutive patches merge
   later-field-wins (explicit null clears; any non-patch op for the same
   item breaks mergeability; dead rows are never merge targets). Creates
   are refused at enqueue without the client id in BOTH the column and the
   payload (the idempotent-replay belt enforced at the write path).
4. **pathFor — the Kanban family's full route set** (35 entity kinds,
   table-tested): projects/devtasks/sprints/strategies/tags/categories/
   archives/screenshot-metadata. The v2 addressing (decision 54): entity_id
   = the item's canonical id; the parent rides the payload's project_id;
   composites "taskId:tagId". The screenshot UPLOAD is deliberately
   unmapped (S25's multipart choreography).
5. **The §14.3 harness** (internal/sync TestS13SyncScenarios, opt-in via
   HIBANA_S13_SCENARIOS + HIBANA_S13_SRC): localnode boots the REAL
   hibana-source and the real engine drains through a fault-injecting
   proxy — scenario 4's kill-after-commit (Hijacker close after the
   server's full response), scenario 10's session-kill (direct SQLite
   DELETE FROM sessions), scenario 11's real-shaped 429/5xx injections +
   the Retry revive. Every assertion reads the SERVER state back through
   the real API.
6. **The CI lane** (desktop.yml `sync-scenarios`): clones hibana-source at
   the NEW SYNC_REF pin — the load-bearing finding (RECON §15.1): the
   island pin 53315f85 PREDATES the S04–S06 sync contract (merge-base
   proves it), so the harness pins the deployed generation (cae1f1f6 =
   v0.4.1.66). GREEN on its first CI run (47699970061).

**The honest limits:** a server-MINTED 429/5xx against a drained write is
not verifiable (no mutations rate bucket by design; a healthy localnode
cannot 500 on demand) — those arms ride the fault proxy's byte-exact
injections (decision 56). Tags/categories creates are not idempotent
server-side (the replay 409s duplicate — dropped+surfaced, recoverable);
recorded for S16 (risk note). No Windows-host verification beyond the green
CI lanes; hibana-source untouched (desktop-side only).

**The two first-run CI flakes (closed at `b19ce38`, run 47700937872 all
lanes green):** the probe lane's stageDeadSession (85/86 — S11's own recorded
residual; its prescribed cache-busted /app navigation + retry belt finally
taken) and the build lane's streamed-download test (a docs-only head proved
the timing: the client's read on socket-buffered bytes can beat the upstream
goroutine's channel close — the "impossible" guard was a race in the TEST;
now a blocking wait, the assertion set unchanged). Both root-caused from the
run logs, never re-run blind.

**Next (S14):** the delta pull + conflicts + sync UI (spec §15A S14) —
scenarios 1, 3, 5, 6, 7, 13 on Kanban.

## Session S12 — MIRROR SCHEMA V5: the four offline areas' tables, outbox v2, and the load-bearing v4→v5 upgrade (2026-12-07)

**The package (spec §15A S12 + §8.1):** the mirror schema generation v5 —
everything the unified sync engine (S13–S14) and the offline lanes (S15+)
will write against, in ONE numbered idempotent forward-only migration
(version 5, matching the spec's "mirror schema v5" vocabulary; decision 49).

1. **The nine mirrored tables** (`sadhana_tasks`, `sadhana_tags`,
   `sadhana_updates`, `sadhana_recur_history`, `sadhana_quadrant_names`,
   `quick_notes`, `note_folders`, `vault_notes`, `spark_folders`) — columns,
   types, defaults and CHECK constraints VERBATIM from hibana-source's
   current migrations (every later column-adding migration folded in at its
   natural position). **The verbatim claim is mechanical, not eyeballed**: a
   throwaway script applied the server's 75 migrations to one SQLite and the
   mirror's v1–v5 consts to another, then compared PRAGMA table_info + every
   CHECK clause — all nine tables IDENTICAL (RECON §14.1; the ritual for
   every future change). FK clauses dropped (decision 48): users is never
   mirrored, and parent FKs would make the delta's set-application
   order-sensitive — integrity is the pull's whole-set semantics.
   `sadhana_reminder_logs` NOT mirrored (spec §8.1: server-only).
2. **The quadrant order's mirror home** — `sync_state_markers` (the local
   table), shaped exactly as the delta's pseudo-row (SYNC.md §5: marker PK +
   updated_at + quadrant_order, migration 0026's DEFAULT '1,3,2,4'
   verbatim). `GetSadhanaQuadrantOrder` returns the 0026 default before the
   first pull (decision 50).
3. **Outbox v2** — the spec's exact column set (seq, entity, op, entity_id,
   client_id, payload, base_updated_at, attempts, last_error, created_at,
   state) via an in-place rebuild that carries every queued v1 row over
   (id→entity_id, idempotency_key→client_id, base_updated_at NULL, state
   'pending'). Real v4 files' outboxes are empty (RECON §1.4) but the
   migration preserves rows anyway — proven with three queued v1 rows in the
   upgrade test. The drain runs the v1-era rules byte-identically on the new
   shape; the state vocabulary is S13's (no CHECK ahead of it — decision 50).
4. **conflicts / media_cache / sync_state** — "Needs your attention"
   (local_payload for Restore-as-new + the resolution columns), the LRU
   accounting for S25's 500 MB cap, and the per-scope pull bookkeeping
   (cursor/server_time/etag/success).
5. **The DAOs** (`dao_v5.go`): delta upserts for the four delta-able tables;
   whole-set replaces (one tx, DELETE-all + INSERT — single-account semantics
   that also sweep orphans) for the whole families, with the foreign-user
   loud-check where the set carries user_id; conflicts add/list/resolve;
   media put/get(touch)/delete/total; sync-state get/upsert;
   Enqueue→EnqueueOutbox; ResetAccount wipes the v5 tables (media FILES are
   S25's lane, noted).

**The exit checks, both green:** the store tests pass, and
`TestUpgradeV4SnapshotKeepsAllKanbanData` builds a REAL v4 snapshot (the
v1–v4 DDL through the same runner + v4-era writes + three queued v1-shaped
outbox rows), migrates it via the production Open(), and verifies EVERY
Kanban row survived (row-by-row), the outbox carried into the v2 shape
FIFO-intact (the failed row's scars kept), AUTOINCREMENT survives (the
fresh enqueue mints seq 4), and the v4-era write paths still work on the
upgraded file. `TestV5MirrorCoversDeltaAllowLists` adds the drift gate
(decision 51): the nine tables' columns are pinned EXACTLY to
delta-collections.ts's served allow-lists — a future server migration
changing a mirrored table fails this test before the pull lands.

**Verification:** health check first (CI green at e898c20 + the main-push
lanes incl. the PW-H probe rerun; vet linux+windows; `go test -race ./...`
12/12 + root; island checksum gate OK — pin 53315f85 UNCHANGED; the Go SDK
re-provisioned to /tmp/go-sdk). At the package head `e441733`: the same
battery + `go test ./internal/store/` green. The Windows CI lane ran on the
pushed head (run 47692521289, the established post-R1 flow).

**Honest limits:** desktop-side only (hibana-source untouched — no source
worklog row this session); nothing user-visible ships until R2 (S18). The
OTP web-side deploy state was checked per instruction (Changelogs row 284:
LIVE at prod, schema 76, v0.4.1.66) and recorded, not acted on.

**Next (S13):** Outbox v2 — the drain rules (§8.3), coalescing, client ids,
pathFor for every entity; sync scenarios 4, 10, 11 green on Kanban.

## PW-H — THE HOME-ENTRY HOTFIX: the island board gains its first link into the full app (2026-12-06)

**The trigger (the owner's report, the morning after R1):** "I tried even
Hibana V1.68 only opens Kanban. Both portable and installer. it seems like
you only worked on hibana's kanban, I can't access the full hibana in
windows." Verified in the shipped tree: the report is a REAL product defect,
not a misreading — the R1 island is chrome-less BY DESIGN (§3.2 strips the
web rail; the board never had one), and every organic exit the board carried
was deliberately intercepted (the /projects.html links → the create dialog),
so a signed-in user landed on the board with ZERO working links into the
online app. The full web was embedded AND proven (S10's 87/87 × 3 + the CI
lane) but unreachable by mouse; the URL-driven probes could never catch the
class (they drive pages BY URL — they prove every page works while no link
to them exists). INSTALL.md's "the left rail takes you to every other page"
described the gateway pages' rail, never the island board.

**The fix — the v0.1.69 home-entry round (one pinned-line HTML op in
sync-island.mjs):** a LABELED **Dashboard** anchor (`#db-home-button`,
`href="/app"` — the web's own authed dashboard entry, app.ts:449 @ the pin)
as the toolbar row's FIRST action (right after the flex-gap, before Sprints —
the web rail's own first item is Dashboard), riding the pin's own
nav.dashboard key (EN 'Dashboard' / FA 'پیشخوان') via data-i18n. A plain
`<a>` — ZERO new JavaScript: the browser's own navigation rides the F1
handoff (asset-chain Lane D 302 → the loopback → the real gateway page), the
web's own rail takes over on the dashboard, an expired session meets the
sign-in card's ?next restore, a dead internet meets the bundled offline page
— every downstream shape already proven by the S10 battery. The island
regenerated at the same pin (58 files @ 53315f85; only index.html + the
checksums row changed). **Guards:** verifyDist's (1s9) tripwire (the anchor +
the row-head order + exactly-one /app href), the no-404 checker's ONE
recorded route exemption (the `clean === '/app'` continue), and
`TestIslandHomeEntryAffordance` in main_test.go (reads the EMBEDDED island —
the affordance half the URL-driven probes could never see). INSTALL.md §2
corrected (the board → the Dashboard toolbar button → the site's left rail).

**The ship:** built ON origin/main (the OTP round + the 0.1.68 bumps
included — full-port was 2 bumps + 1 round behind and is reconciled by the
same push), the full local battery green (`go vet` linux + windows, `go test
-race` across every package + the root, island checksum gate, node checks),
pushed to main → the autorelease cut **v0.1.69-desktop** → the owner's
existing installs self-update through the proven in-app updater path. The
desktop-port plan resumes at S12 unchanged.

## Session S11 — RELEASE GATE R1: the PARITY walk, the lockstep, the update-path test, INSTALL.md, the merge (2026-12-06)

**The package (spec §15A S11):** every online row of PARITY.md ticked with
the S10 evidence; the version lockstep verified; THE UPDATE-PATH TEST
green on the Windows lane; `docs/desktop/INSTALL.md` written; the C4 merge
full-port → main + the autorelease's Release confirmed.

**The health check:** CI green at the pushed head (5cef84b); go vet
linux+windows; `go test -race ./...` all green; the island checksum gate OK
(58 files @ 53315f85); the Go SDK re-provisioned to /tmp (the recurring
wipe).

**The PARITY walk:** 16 page rows + the blocklist rows + 93 ONLINE
endpoint rows + D7/D8 ticked with the probe family evidence (87/87 × three
local runs + the CI probe lane); the S25-marker media rows and the Lane B
families stay grey by design; the walk's convention is recorded in
PARITY's header note.

**The lockstep:** all six surfaces at 0.1.66 at the merge base; the
autorelease lane owns the merge's bump — decision 3's v0.1.67-desktop.

**THE UPDATE-PATH TEST — the hardest R1 check, and the session's real
work.** Four red CI runs, every one root-caused, none re-run blind:

1. The ics-timing F1 flake RECURRED with the prescribed fix in place →
   the driver's timing snapshot can serve STALE (the §9.3 cache family) →
   the check now derives its horizon from the immutable firstFlushAt
   (decision 43, RECON §13.1).
2. The probe lane's two flakes: the stageDeadSession SQLite lock
   (busy_timeout) + the Tags chips render wait (decision-free harness
   fixes, RECON §13.2).
3. The update-path driver's first design pointed at a gateway page —
   which never carries the Wails bindings (the first exercise proved it
   exactly) → the driver rides THE ISLAND via the seventh CI-only env hook
   (HIBANA_SMOKE_UPDATE_DRIVER), reports by image beacons, retries its
   load, and guards its round-1 actions (decisions 44/46, RECON §13.3/13.5).
4. The helper's SILENT DEATH → the transcript breadcrumb + the manual
   foreground rerun caught it: **Expand-Archive hangs indefinitely before
   creating the stage dir on windows-latest** → the raw .NET
   ExtractToDirectory (decision 44, RECON §13.5).

**GREEN: run 47580585031, the build lane — the smoke 45/45 + the
update-path 10/10** (login → check → apply → the sha256 swap → the
relaunch as N+1 → the me-read 200 with the restored cookie → both boots +
"session restored" → the data dir intact). The Kanban-line question is
decision 45: the full app's own next-patch path is R1's subject; a
Kanban-line install moves by running the full app's installer at R1
(superseding in place).

**The C4 merge + the release, PERFORMED + CONFIRMED:** the merge `a4aae2c`
pushed to main once the gate rows were green at `99ba135`; the autorelease
cut exactly decision 3's **v0.1.67-desktop** (the bump commit `dae86e4` +
the annotated tag + the Release with the installer + the portable zip +
checksums.txt + notes carrying BOTH versions); all four triggered runs
GREEN (the tag lane 47582753819 built + published the release; the bump
tree's Windows lane 47582753823 — the smoke + the update-path test on the
bumped tree); the lockstep verified at the bumped tree (wails.json
0.1.67 + versioninfo.json 0.1.67.0 + make-portable 0.1.67 + main.go
0.1.67-dev + the placeholder + the tag). The R1 checklist in
`docs/desktop/PROGRESS.md` is fully ticked.

**Honest limits:** the real-gesture surfaces and the avatar's
GitHub-assets round-trip remain the recorded harness limits (S09/S10);
the owner's own machine's update is the owner-acceptance round;
hibana-source untouched (no source worklog/Changelogs entry — desktop-side
only, per the plan).

**Next (S12):** mirror schema v5 (spec §15A S12) — the new tables, the
migration runner additions, the DAOs, the v4→v5 upgrade test.

## Session S10 — ONLINE-PAGE PROBES: every online row proven against the real web pages (2026-12-06)

The S10 package (spec §15A S10 + §14.4) built and ran the ONLINE-PAGE
PROBES — every online row of §7 proven with the REAL web pages through the
REAL gateway chain on Linux: **87/87 checks green, three consecutive
runs** (scripts/probe-online.mjs — Playwright Chromium — driven by
internal/loopback's TestS10OnlineProbes harness: the F1 stack + a
test-only control route for the upstream kill/revive, against
scripts/localnode booting the real hibana-source at the island pin), plus
the desktop.yml probe lane that runs the same battery on ubuntu-latest
(green on its first CI run). The probes did exactly what they exist for:
**FIVE real defects the fake-upstream suites could never see, all
live-proven, all fixed the same session** (decisions 39-42, RECON §12):

- **THE SIGN-IN CARD's POST never worked in a real browser** — the fetch
  was built `'/'+SignInPath` → PROTOCOL-RELATIVE (`//__signin` = the HOST
  `__signin`; only Go tests ever drove /__signin). And the card at the
  web's own /login.html?next bounce re-served itself forever after a
  successful login (the bare reload). Both fixed + pinned
  (TestS10SignInCardHonorsNext + the live round-trip).
- **The island-handoff FS-hit arm CSP-blocked the real pages' own
  assets** — the real pages' unhashed root-relative assets (/js/app.js,
  /vendor/*) got hijacked to wails.localhost where the upstream's CSP
  ('self') blocks them; gateway assets now proxy same-origin. The island
  handoff is the islandDocPaths document lanes only.
- **The SW stub's navigation control stranded pages at tokenless URLs** —
  a SW-passthrough navigation carries Accept: */* (not text/html), so the
  normalization missed it; the stub now unregisters itself.
- **The web's own soft navigation stripped the loopback token** — nav.js
  pushStates the link's root-relative href without a server round trip;
  the injected script now re-prefixes the token on
  pushState/replaceState (the rail was one click from breaking the app
  on the real desktop).

The battery itself: every online row loads + performs its primary action
(the dashboard quick-note WRITE + the global search; the projects create;
the project description PATCH; the calendar day detail + the .ics anchor;
the canvas + whiteboard sticky drags with the queue flush + reload
persistence; the gallery image bytes; the archive Restore; the reports
granularity + the blob CSV; the notifications feed; the clients
add-dialog; the tasks status switch; the 404 page; the i18n stamping; the
rail); EVERY included Settings section (12/12) + the hidden D6 surfaces +
the category create + the avatar crossing + the Save-as export family
(json/md/csv/obsidian.zip/ics through the Save seam, the ics byte-exact vs
the page-fetched copy — the composition rule on the real buttons); the
LIVE sign-in round-trips (both S09 known limits owned: the unauth bounce
and the mid-session 401 with the sessions table deleted on demand); the
§14.6 security list re-run on real pages (the blocklist + the
double-encoded variant + the token gate from a browser context + the
/__extopen refusals + the interceptor's scope edges incl. the ctrl+click
popup); the offline banner (the 503 desktop_offline contract) + every
page's bundled offline page on server-kill + the revive.

The Windows smoke gained the S10 battery (the probes' Windows halves): the
**blob-download question ANSWERED WITH EVIDENCE — WebView2's default
download path LANDS blob downloads** (the runner-wide search found
hibana-s10-blob-probe.txt in Downloads on CI — the S09 known limit closed,
NO interceptor needed) + the modified-click edge (the ctrl+click on
target=_blank never navigates the WebView and it stays alive; the real
new-window outcome needs a human hand — recorded in notVerified).

The honest harness limits recorded: the avatar's full round-trip needs
the real GitHub assets repo (the route's gh().pushFile 500s on the dummy
token — the input + the PUT crossing proven); the tasks chip's soft-nav
body swap aborts on the localnode static path's .css-as-text/plain MIME
gap (harness-only; the URL switch + the direct-navigation render proven);
the full signup account-creation needs the mail integration (the
register route rolls back on the dummy send — the captcha + validation +
the server branch proven; confirm's FULL seeded-code round-trip IS
proven). Plus the WEB's own Tags-create form bug found + recorded (the
Alpine @submit race wipes the taglist — present at the pin AND main;
hibana-source business, untouched). go vet linux+windows + `go test -race
./...` ALL GREEN at the final tree; the island checksum gate OK (58
files @ 53315f85); the DRIVER_JS edit validated against the EVALUATED
string (the S09 lesson). Next: **S11 — Release gate R1** (the PARITY
walk, the version lockstep, the update-path test, INSTALL.md, the
full-port → main merge; PARITY's online rows are ready to tick — the
probe suite's check names map to them).

## Session S09 — GATEWAY COMPLETENESS: the user-facing edges of the F1 gateway (2026-12-06)

The F1 gateway got its user-facing edges (spec §15A S09 + §6.4's
downloads/file-inputs/external-links/offline-banner paragraphs; the
banner + the hiding were S08's — this session is everything else), all
green in CI at the final head (run 47554258283 — the Windows G1+F1+S09
smoke **42/42**):

- **DOWNLOADS — the Save-as flow (decision 35).** The proxy intercepts a
  download-triggered attachment response BEFORE the WebView sees it
  (internal/gateway/download.go): the wired Save (main.go: wails
  `runtime.SaveFileDialog` with the Content-Disposition filename — RFC
  5987 filename* parsing included, path-sanitized) streams the body
  straight into the chosen file, and the WebView's request answers **204**
  — its own unmanaged download pipeline (wails v2.17.0 has no download
  manager, RECON §3.2) never starts, the page stays. The composition
  rule: page fetches (Sec-Fetch-Mode: cors) keep STREAMING AT THE PAGE —
  the smoke's F1 transport probe still passes (live-proven both ways in
  one run: the clicked download lands at 128KiB while the fetched copy
  streams). THE TRIGGER DISCOVERY (RECON §11.1): a `<a download>` request
  carries **Sec-Fetch-Dest: EMPTY + Sec-Fetch-Mode: NAVIGATE + an empty
  Accept** — not the document-dest shape the first cut assumed; the rule
  shipped as Mode: navigate (the navigation class), caught by a local
  end-to-end repro (the real loopback + router + Save seam + a
  Playwright-driven anchor click) BEFORE the CI round.
- **EXTERNAL LINKS — page-side interception + the router's /__extopen
  (decision 36).** wails v2.17.0 registers no NewWindowRequested
  (module-verified, RECON §11.2), so the interception happens at page JS:
  the stamping injects a capture-phase click listener (cross-host
  http/https anchors, target=_blank included) + a window.open override;
  both post to `/__extopen` (both mounts, token-gated at the loopback)
  which validates (absolute http/https; the base host and wails.localhost
  refused — same-host rides the app) and calls wails
  `runtime.BrowserOpenURL`. The blocked page's "Open in browser" button
  rides the same route. CI-proven: the clicked URL lands in the sink
  while the WebView's location never changes.
- **FILE DROP + PASTE (decision 37 — the trust wall).** EnableFileDrop:
  true + `runtime.OnFileDrop` wired Go-side (island pages deliver absolute
  paths Go-side, logged for the future drop features); the loopback origin
  is NOT added to BindingsAllowedOrigins (the wails file:drop gate
  origin-checks the sender — widening would hand the server's page JS
  bridge access; rejected). The injected drop guard mirrors wails'
  draganddrop.js on loopback pages (external file drags always
  preventDefaulted — no accidental file:// navigation) while the web
  app's own drop zones read dataTransfer.files natively (CI-proven: the
  page's drop zone received the File while the guard preventDefault'd).
  The file-input picker is native WebView2 — CI-proven (assignment +
  read-back + a byte-exact multipart upload). Paste is native Chromium
  clipboard events — the surface CI-proven with synthetic events.
- **THE SETTINGS CARD + the sign-in links + the rail (decision 38).**
  /settings.html gains a Desktop settings card in the page's own
  vocabulary pointing at the island's real settings surface (the toolbar
  gear) + the /kanban rail link, EN/FA per the live language. The sign-in
  card carries the signup + reset links (§6.4's rows 2-3). The rail's
  two-hop chain (normalize → the island handoff) is pinned by the Go
  tests with the exact Locations and exercised end-to-end in the smoke.

**The route to green took 6 CI runs — each root-caused** (the honest
record, RECON §11.4): 47548148653 (the S08-era timing-pairing ambiguity —
28/29 with the streaming itself passed; fixed by the index-paired
ics-timing), 47548536795/47550206207/47550242427/47551163923 (**four
zero-report runs from ONE escape-class bug**: a `\n` where the DRIVER_JS
template literal needs `\\n` — Node's evaluation turned it into real
newlines inside the served driver's string literal, the driver.js never
parsed in the WebView; the image-GET beacons discriminated it in one run:
ZERO beacons = the script never ran), 47552589100 (the download-request
shape — the escape fix had brought the battery back and exposed the real
Save failure), then **47554258283 GREEN 42/42** at `ede3e27`. The
permanent additions from the debugging: the beacons (zero-report
diagnostics that cross even when the POST path is broken), the
validate-the-EVALUATED-string rule for every driver edit, and the
index-paired timing.

**Also this session:** the health check (CI green at the pushed head, go
vet linux+windows, `go test -race ./...`, the island checksum gate — all
green before any new work); the 15 island probes re-run green at the final
tree (§9.1 holds — the island's serving chain untouched); hibana-source
untouched (desktop-side only). Credentials used, not stored.

**Next (S10):** the online-page probes — every online row of §7 loads,
shows the offline banner when the server is killed, performs its primary
action; every included Settings section; the full gateway security list
(§14.6).

## Session S08 — THE F1 BUILD: the loopback HTTP server + the gateway core riding it (2026-12-06)

G1's adopted fallback became the app's new primary data path. The package
(spec §15A S08, reshaped by decision 30; the mount per D32), all green in
CI at the final head (run 47543463714 — the Windows G1+F1 smoke 29/29):

1. **internal/loopback — the F1 SERVER**: a REAL net/http server on
   127.0.0.1:<random free port> serving the SAME router instance the asset
   chain mounts, every request gated on the per-launch random path token
   (32 crypto/rand bytes; 404 without it — the plain 404, no hints) via the
   path prefix, the per-launch cookie, or the Referer arm; NAVIGATION
   NORMALIZATION keeps every document the WebView shows under the token;
   island paths redirect back to wails.localhost (the S249 bridge lesson —
   the wails runtime blobs are internal-only).
2. **THE MOUNT (D32)**: the window boots on the island untouched (§9.1 —
   the 15 probes stayed green); the asset-chain Lane D hands the WebView
   off with a 302 to the loopback; from that hop every gateway page rides
   the real HTTP server. The spec's fetch/XHR shim: not needed at S08
   (recorded — the island rides the bridge).
3. **THE GATEWAY CORE**: the redirect rewrite (same-host Locations stay
   inside the app), the 304/cache translation (decision 31: conditionals
   stripped, validators stripped, explicit Cache-Control stamped), the
   401/login-redirect→sign-in card (all three trigger shapes; /__signin
   runs the bridge's FULL login ritual), the real offline page + the
   injected offline banner, the blocklist (every encoded variant pinned),
   and the serve-time lang/dir/theme stamping + boot seeds + the
   settings-hiding stylesheet (RECON §4's selectors).
4. **THE F1 PROOF** (the spec's "if F1, F1 proven the same way" —
   discharged on windows-latest): the streamed download PASSES at the page
   through the real HTTP server (chunk 1 before chunk 2 exists) while the
   same endpoint through the wails.localhost chain is still buffered whole
   — both transports live-asserted; the 304/cache translation observable;
   the token gates probed from Node.

The route to green took four CI runs, each root-caused with evidence (the
per-path upstream hit map + the HIBANA_LOGFILE app-log tee are now
permanent smoke diagnostics): the transitional old-smoke-meets-new-handoff
run; the blind-failure run that produced the diagnostics; the
Set-Cookie-never-lands discovery (RECON §10.1 — WebView2 does not process
Set-Cookie from WebResourceRequested responses; the normalization fix made
the chain cookie-independent); and the two harness state-pairing fixes.
Decisions 32-34, the risks (the cookie gap, the fresh-per-launch loopback
origin), and the four spec deviations are recorded in PROGRESS.md.

## Session S07 — Gate G1: the router skeleton + the Windows smoke — decided: Fallback F1 (2026-12-06)

Gate G1 was the whole session's question, and it is ANSWERED: **F1 adopted**
(with the live + source evidence). The delivered package, all green in CI
(47531424018):

- **internal/router** — the one §6.2 handler: the lane order (runtime paths
  never proxy, the sw.js stub answers GET/HEAD, Lane B's registry seam — nil
  until S15, Lanes C/D ride one shared proxy), the offline contract (503 JSON
  for /api/*, the EN/FA stand-in page otherwise), and LaneA.go — the island's
  document lanes + media proxy extracted VERBATIM from main.go so production
  and the tests build the identical chain. main.go mounts it as
  `assetserver.Options.Handler` (the pinned module's documented dispatch).
- **internal/gateway** — the shared Lane C/D proxy: the trusted Origin on
  writes (T6), the jar SHARED with the api.Client (one session, two
  transports — the login Set-Cookie lands in the jar the bridge reads),
  Set-Cookie captured + never delivered, hop-by-hop hygiene both ways, bodies
  byte-exact (JSON + multipart) under the 100MB cap, per-write flushes,
  redirects passed through.
- **The loopback replica** (headless Linux): the Wails v2.17.0 asset-server
  dispatch reproduced — 13 router tests + 7 gateway tests incl. the
  island-never-touches-upstream proof, the multipart upload, and the streamed
  download (deterministic channel gate — clock-free after Windows' ns
  collapse made the timestamp comparison flaky).
- **The Windows G1 smoke** — page-driven (the spec's CDP mechanism proved
  IMPOSSIBLE on the pinned stack: go-webview2 v1.0.22 blanks the env var at
  package init, wails v2.17.0 has no args option — RECON §9.1), riding the
  REAL exe + real WebView2 + real pinned handler: 23/23 checks.

**The verdict's shape**: bodies, multipart, redirects, Set-Cookie round-trip —
all PASS byte-exact. **Streaming FAILS** — wails v2.17.0's Windows
responseWriter buffers every response body whole (bytes.Buffer, no Flusher,
response built at Finish) — live-reproduced AND source-verified, asserted as
checks in the smoke so a future wails upgrade that fixes it fails the check
and forces re-evaluation. The conditional-header finding (page-set
If-None-Match stripped by the browser; the wails 304→500 rewrite
source-verified but unreachable; the WebView2 cache serving stale without
honoring no-cache) is recorded with its S08 design consequence. F1 (the
loopback server + path token + fetch/XHR shim) is the reshaped S08 package —
NEXT-SESSION-PROMPT.md written for it.

## Session S06 — Server: GET /api/sync/changes + the first server deploy (C3) (2026-12-05)

Phase 1 (the server additions, S04–S06) is CLOSED: the delta endpoint is built,
tested, MERGED to hibana-source main (`5f3e9f14`) and DEPLOYED to both workers
(the first server deploy of the port, the C3 ritual). The desktop side of this
session is docs + tooling only: **PARITY regenerated** against source `34fc7595`
(the decision-15 ritual — parity-walk 267 routes, re-validated 267/267 against
the runtime Hono route table like S03 did for 266; parity-gen's new rule
classifies `GET /api/sync/changes` OFFLINE, owner `sync engine (Go) — the delta
feed`, test `sync:delta (S14 scenarios 1/3/13 + the 404 full-pull fallback)`;
the rest of the diff is the accumulated S04–S06 registration line-number
re-anchors as the pin moved e3117752→34fc7595). NO sample recapture — the
capture manifest walks ALL five areas per run (no additive-route support), so
the /api/sync/changes sample lands at the next island re-pin (decision 26).
**RECON** gains the §7.2 `project_tags` row + the §7.4 S06 addendum: the link
set joined the whole-table families at build time, because §7.1's "never needs
a separate feed" note held only while the switcher's tag chips were re-read live
through the bridge — local-first Lane B must rebuild GET /api/projects' inline
`tags: [...]` offline, and the attach/detach stamp says only WHEN a project's
tags moved, not WHAT they are. **SYNC.md's first draft** (the S06 exit check):
the endpoint contract for the S13/S14 engine implementer — params + statuses +
the strict-since rule (the 5-second overlap is CLIENT-side), the scope/collection
tables (delta vs whole + the empty-set semantic), the pull protocol (the
500-row pages, the fixed server_time watermark, the cursor repeating
scope+since, ETag/304 on cadence polls), the tombstone semantics (sequencing by
timestamp, trash rows kept, the whole-table belt-and-braces, the 7-day purge
residue note), the quadrant marker pseudo-collection, the §8.2.5 404 fallback,
and the S13/S14 boundary. The deploy itself (migrations 0074+0075 to both D1s
ahead of the code, the bookmarks, CI run 47428139155 green, CD green, dev +
prod each verified with real calls — a delta call, an idempotent create, a
tombstone — zero residue on both) is recorded in PROGRESS.md's C3 deploy
record; hibana-source's worklog S284 + Changelogs row 283 carry the source-side
record. Next: **S07 — Gate G1** (the router skeleton + the Windows CDP smoke
that decides pass or Fallback F1; everything in Phase 2 builds on that
verdict).

## Session S05 — Server: tombstones for To-do/Notes/Ideas + client ids + stamps (2026-12-05)

*(Backfilled by S06 — the S05 session updated PROGRESS.md's ledger + the handoff
but missed this worklog's entry; the content is factual from the S05 row +
hibana-source's worklog S283.)* All in hibana-source on `desktop/sync-tombstones`
(NOT merged, NOT deployed at the time): migration **0075** `sync_state_markers`
(the per-user quadrant state marker, keyed 'sadhana_quadrants') + tombstones
same-tx on every remaining delete path (To-do/Notes/Ideas + the MCP surfaces +
the decision-19 screenshots) + client-supplied create ids on every area create
(same user + same id → 200 SAME body; foreign → 409 id_conflict; absent →
byte-identical, checks BEFORE the gates) + all 11 RECON §6.7 stamp gaps closed.
The two batteries (90 tests, both adapters, the S04 positive-then-rollback
shape) prove it; verify EXIT 0 at 132 files / 1327 tests. The desktop side of
S05 was the end-of-session docs commit only (`3347560`). C3 stayed S06's.

## Session S04 — Server: tombstones, Kanban family (2026-12-05)

The port's Phase 1 begins — in hibana-source, on the new branch
`desktop/sync-tombstones` (off main `e3117752`; pushed, NOT merged, NOT
deployed — C3 is S06's package). This session's desktop-repo work is
documentation only: no Go byte changed, both suites stay green.

**What shipped (source branch, commits `b138e3bf` + `57e02b3f` +
`f5d998dd`):** migration **0074** `sync_tombstones` (id, user_id, entity,
entity_id, deleted_at + the (user_id, deleted_at) delta-scan index); the
helper `writeTombstone(tx, userId, entity, entityId, deletedAt?)` at
`src/services/sync/tombstones.ts` — it takes the **Tx, never the Db**:
D1's transaction is a queued batch and a db-shaped helper would run
outside it (a separate transaction) while looking correct on Node; and
the tombstone wired into EVERY Kanban-family delete path in the SAME
transaction as the delete: dev task delete + clear-done + label unlink
(composite `task:tag` id, pre-read gated so idempotent no-ops write no
phantom), the three tag flows (rename-collision merge, explicit merge,
force-delete), category delete, sprint delete, strategy delete,
archive-row delete, backlog doc delete, project soft delete (the
tombstone mirrors the row's own deleted_at — the spec's "single
mechanism") + spark force-delete; plus the MCP surfaces (hard_delete_item
task + idea, deleteProjectCore, and the undoSoftDelete task restore —
which also now stamps the restored task a FRESH updated_at, the app
restore's own semantics: a byte-exact re-insert would be invisible to an
updated_at-keyed delta forever). runPurge owns the 30-day tombstone
retention (the existing scheduler, per spec). The [MOVE] flows
(archive-done, /finish, deleteTaskCore, the app restore) stay
tombstone-free per decision 10 — now pinned by a test.

**Verification (the exit check):** `src/tests/sync-tombstones-s04.test.ts`
— 40 tests, one per path, ALL on BOTH adapters (Node/SQLite + the new
`makeTestD1Db`: the real `createD1Db` code path over a node:sqlite fake
whose batch() is BEGIN…COMMIT all-or-nothing). Each test has a positive
phase (the tombstone row exists, user-owned, ISO-stamped) and a rollback
phase (sync_tombstones dropped → the delete 500s → **the source row
survives** — delete and tombstone commit or roll back together, the exit
check's exact wording). The full ladder at the head: `bun run verify`
exit 0 — 130 files / **1237 tests** (1197 inherited + 40 new), tsc,
eslint, prod build, portability, fn-shape (4 FN-ALLOWLIST pins re-anchored
— pure import-line shifts), import-boundaries. The localnode smoke: 15/15
against the branch, response shapes unchanged (no sample re-capture, no
PARITY regen — no routes moved). The backup drift guard forced the
conscious exclusion of sync_tombstones from snapshots (sync machinery, not
user content — replaying a stale ledger on restore would resurrect
deletes).

**Not verified:** the real Cloudflare D1 runtime (the D1-style adapter is
a semantics-faithful fake — the first real-D1 exercise is S06's deploy
verify); hibana-source CI on the branch head (ci.yml fires on main only —
the branch's verification is the local ladder; CI runs at merge); the
Windows runtime, as every session (CI lanes only). One sandbox-load flake
at main head recorded honestly (`mcp-workers-durability` R14 timed out
under the 2-core 129-file load, passes in isolation).

**Found and recorded for later:** hibana-source's ci.yml/cd.yml carry a
byte-level `branches: ain]` (a historical mangling of `[main]`) — main
pushes still fire CI+CD empirically, but the PR/workflow_run matcher
semantics are untested, so S04 pushed the branch only and the risk note
says: no PRs against main until someone verifies the matcher with Ali.

**Next (S05):** the remaining tombstone families (To-do/Notes/Ideas +
screenshots + the MCP tails), the client-supplied-ID idempotent creates,
and the 11 `updated_at` stamping fixes — full brief in
`docs/desktop/NEXT-SESSION-PROMPT.md`.


## Session S03 — Recon B + test infrastructure (2026-12-06)

Session S03 of the 30-session plan (§15A): the Phase 0 recon B landing +
the test infrastructure every later session rides. Four commits on
`full-port`: `8b580bb` (scripts/localnode + fixtures + parity-walk + the
desktop.yml localnode Linux lane), `acaa072` (docs/desktop/samples + the
capture script), `f04c450` (RECON §7–8), `796d98b` (PARITY.md +
parity-gen). All green in CI on every head (build + localnode jobs both
success; run 47359174781 on `796d98b`).

**Health check first (16A A):** `git status` clean; CI green on the
inherited head `f2e3ac2`; `go vet ./internal/...` PASS; `go test
./internal/...` 8/8 packages ok; island checksum gate OK (58 files @
53315f85 / v0.4.1.65); probe-login ALL PASS. Sandbox Node v24.23.0
(≥24 — node:sqlite, recorded per the handoff's ask).

**scripts/localnode** — the harness (spec §14.2's wording is the
contract): boots hibana-source on plain Node via the e2e pattern
(`node --import tsx src/server.ts` with playwright.config.ts's exact env
contract, migrations auto-run, a fresh temp SQLite file, a free port);
inserts the FIXED fixture user directly (seed-admin.mjs's PBKDF2 shape
+ `email_verified_at` set — login refuses unverified accounts) with
fixture-only credentials (bench@local.test /
localnode-fixture-password); seeds the four-area fixtures THROUGH THE
REAL API (so rows carry the server's own stamps + journal
side-effects); tears down cleanly (SIGTERM → SIGKILL fallback → rm -rf
the temp dir; every post-spawn failure path kills the child — the
orphaned-`tsx` lesson the first failed runs taught). The `smoke` CLI
verifies 15 endpoint families (chrome + one per area) and exits 0/1;
the `up` CLI prints `LOCALNODE_READY {json}` + honors SIGTERM/SIGINT —
the shape Go tests and probes will spawn. The matching desktop.yml
`localnode` Linux CI lane (Node 24 + the setup-bun pin + hibana-source
at the island pin) is green in CI on every pushed head.

**docs/desktop/samples/** — 135 Lane B request/response samples (55
kanban + 28 todo + 32 notes + 15 ideas + 5 chrome), every family of
spec §9.2 + RECON §1.2, all 2xx against hibana-source `e3117752`,
captured by `scripts/localnode/capture-samples.mjs` (pure-data manifests
+ a placeholder-interpolation engine; JSON branch canonical, htmx
fragment variants where the bundled pages drive fragments; destructive
captures ride sacrificial entities; session-cookie VALUES redacted;
binary bodies as sha256 stubs; >16KB bodies truncated). Secret-scanned
clean: no cookie values, no token-like strings, fixture credentials
only.

**RECON §7** — the per-table delta classification: 8 delta-able tables
(projects, dev_tasks, sprints, strategies, quick_notes, vault_notes,
note_folders, sadhana_tasks — keyed `updated_at`, deleted via the S04
tombstones) + 13 whole-table-return families (tags, categories, the
link tables, project_archives, screenshots, spark_folders, the
sadhana_* small sets, the quadrant marker) + the out-of-scope list +
the delta-contract sketch that feeds S06. **RECON §8** indexes the
samples.

**PARITY.md** — the full parity ledger: 252 API endpoint rows (every
route registered under src/routes/), each with mode/owner/test/status
(OFFLINE 121 · ONLINE 95 · EXCLUDED 18 · AUTH 3 · n/a 15), plus the
32-row page/feature table, 8 desktop-only rows, and the 14 app.ts root
page routes. Generated by `scripts/parity-gen.mjs` riding
`scripts/parity-walk.mjs` (the static Hono-tree walk), which was
**validated 266/266 against the runtime route table** (booted the app
with a stub config and diffed — the runtime's extra rows are `use()`
middleware + inline-middleware chain duplicates, all reconciled). The
spec's "about 237" estimate reconciled: 266 routes = 252 under
src/routes/ + 14 app.ts page routes.

**Honest limits:** Windows-side runtime remains untestable in this
sandbox (no Windows host). The localnode smoke covers boot/seed/reads —
Lane B write paths get automated coverage first at S15+; until then the
samples are reference material. The htmx fragment variants cover the
sadhana board + quick-notes widget only. One web-side oddity noticed,
not touched: magic-wand.js:551's no-chips fallback PATCHes
`/api/dev/tasks/:id`, a route that does not exist (the real one is
`/api/devtasks/:id`, used correctly by project-page.js:4333).

**Next (S04):** the server work begins — the `sync_tombstones`
migration (0074) + one same-transaction helper + the wiring of every
Kanban-family delete path + a vitest per path, on a hibana-source
branch, no deploy (see docs/desktop/NEXT-SESSION-PROMPT.md).

## Session S02 — Recon A: RECON.md §1–6 (2026-12-05)

Session S02 of the 30-session plan (§15A): the Phase 0 recon landing.
Deliverable: `docs/desktop/RECON.md` §1–6, committed on `full-port` as
`bbf4253` — every S02 **[verify in Phase 0]** item resolved with
file:line references, verified against hibana-desktop `ed115f7` (island
pin `53315f85` @ v0.4.1.65) and hibana-source main `e3117752`.

**Health check first (16A A):** `git status` clean; CI green on both
full-port heads (`ed115f7`, `d1b1235`); `go mod verify` + `go vet
./internal/...` PASS; `go test ./internal/...` 8/8 packages ok; island
checksum gate OK (58 files); island pinned-ref gate OK (fresh sync from
the session's local clone reproduces the checksums byte-identical);
probes login + settings + uiredesign ALL PASS (chromium headless shell
1248 under PLAYWRIGHT_BROWSERS_PATH=/tmp/pw-browsers).

**§1 — mirror vs live:** nothing reads the mirror. Every island read and
write goes live through the one bridge binding (`ui.Request` →
`client.RequestFresh`, interactive GETs unconditional by design); the
mirror is a write-only pull cache read only by the engine's own
bookkeeping, and its only visible effect is the sync modal's
pulled-boards `location.reload()`. The outbox is fully built (Enqueue,
Drain, pathFor) with ZERO production enqueuers — the offline-write UI
was never wired, exactly as the spec said.

**§2 — DPAPI:** none exists. `session.bin` (auth.go:75) and
`github-token` (token.go:84) are 0600 plaintext; the M5 TODO comments
say so in the code. Recorded the %LOCALAPPDATA% vs %APPDATA%
disagreement with spec §13 (repo wins).

**§3 — Wails v2.17.0 (from the pinned module source):** file drop exists
(`DragAndDrop.EnableFileDrop`, `runtime.OnFileDrop` on `wails:file-drop`,
WebView2 `postMessageWithAdditionalObjects` ≥ 1.0.1774.30, absolute
paths Go-side); downloads have NO built-in manager — but
`runtime.SaveFileDialog` exists, which is the Save-as half the gateway
needs; assetserver `Handler`/`Middleware` mount facts recorded for the
router design.

**§4 — settings selectors:** `#owner-tools` (hidden, revealed by
hib-init.js:459 on role=owner — so the injected CSS needs
`display:none !important`) and `#settings-clipper`, plus the
`[data-admin-link]` belt.

**§5 — tasks.html:** the All-tasks view — a static htmx shell loading
`GET /api/ov-tasks?status=` (every open dev-task of one status across
all active projects, most-recently-updated first). ONLINE via gateway;
not part of the island.

**§6.1–§8 — the inventory:** all 97 non-test `DELETE FROM` sites in
routes/services classified [T]/[MOVE]/[STAMPED]/[GAP]/[OUT]; all
soft-delete sites stamp `updated_at` in the same statement; the
stamping-gap list for §8.2.3 grows to 11 items (8 new Phase-0 finds,
including the vault-reorder gap that would be invisible to an
updated_at-based delta); per-table column facts for the delta design;
`sync_tombstones` confirmed absent (S04 creates it); the quadrant-order
[verify] answered (`users.sadhana_quadrant_order`, migration 0026:3);
the maintenance cron identified as the tombstone-purge home
(admin.ts:704-725); the MCP delete surfaces recorded as tombstone
scope.

Bookkeeping: PROGRESS.md S02 row set Done with the full verification
record, decisions 9–12, three new risks, NEXT-SESSION-PROMPT.md for
S03. Nothing else touched; no code changed on either side (docs-only
session — the island checksum gate and the Go suites re-ran green
after the push, unchanged inputs).

## Session S01 — baseline + the repo split (2026-12-04)

The split procedure is `HIBANA-DESKTOP-SPEC.md` §12, executed end to end.

**The baseline (both repos, before any split step):** desktop (then still
`assadigit/hibana-desktop`, main `453bbf9` = v0.1.63): `go vet ./internal/...`
+ `GOOS=windows go vet ./...` + `go test ./internal/...` all PASS; the island
checksum gate OK (58 files @ pin 53315f85 / v0.4.1.65); the island pinned-ref
gate OK (a fresh sync from hibana-source@53315f85 reproduces the committed
checksums); all 15 island probes PASS (login, logout, newproject, refresh,
soundfx, completefacts, update, settings, uiredesign, focus, view, sprint,
sprintdeadline, labels, harddelete). Source (main `70ec552b`): `bun run verify`
PASS (tsc + eslint + vitest + build + portability + fn-shapes +
import-boundaries), the six CI fast gates (escape-lint, bundle-size,
precache-size, cache-bust, css-bundles, i18n-parity) PASS, smoke PASS; the
e2e + Lighthouse lanes green on CI at the last code head `de0cd367` (the
delta to `70ec552b` is docs-only, verified by commit stat).

**The split (§12 steps 1–8):**
1. Freeze — kanban main green at `453bbf9` (v0.1.63).
2. `f6306b3` points the updater + the GitHub-access token store at
   `assadigit/hibana-kanban`; the autorelease lane published
   **v0.1.64-desktop** (installer + portable zip + checksums).
3. The repo was renamed to **`assadigit/hibana-kanban`** (GitHub API PATCH;
   history, releases, tags, secrets carried over); `96a6d18` repointed
   `GH_REPO`, the Go doc comments, the probe fixtures, added the README
   archive banner, and removed the three HIBANA-DESKTOP-* root files.
   That push red the CI pinned-ref gate — the `sync-island.mjs` comment
   repoint sat inside the emitted `DESKTOP_UPDATE_JS` template literal, so
   the fresh sync no longer reproduced the committed island bytes (the
   v0.1.65-desktop tag was cut but its build failed → no release exists for
   it). `0aedf8e` reverted that one file; the lane published
   **v0.1.66-desktop** — the final Kanban release, all green.
4. The new **`assadigit/hibana-desktop`** was created (public) and seeded
   from `hibana-kanban@95b66d6` (single commit `b74e60d`, tagged
   `v0.1.66-desktop`): the updater + GH_REPO + probe fixtures + doc comments
   watch this repo; worklog.md resets with a header pointing at the origin;
   the spec pack (SPEC + START-PROMPT + END-SESSION-PROMPT) sits at the root;
   the spec also landed in `hibana-source/docs/desktop/` (`8dabca06`).
5. `RELEASE_PAT` + `HIBANA_SOURCE_TOKEN` were set on the new repo via the
   REST API (the session's classic PAT, repo+workflow scopes) — no owner
   step was needed.
6. Updater continuity verified by API: `releases/latest` on both repos
   returns v0.1.66-desktop with all three assets (the exact URL pattern
   internal/update polls; its logic is unit-tested against a fake server).
   The full update-path test (a real exe self-update) is S11's Windows-lane
   check — NOT VERIFIED here (no Windows host).
7. CI green on every head that matters: kanban main (desktop + autorelease
   workflows), the new repo's seed push (desktop build green, autorelease
   guard-2 green, the tag lane published the seed release v0.1.66-desktop
   after a delete + re-push of the identical tag object — the first
   content push does not fire the tag event for a second ref).
8. Branch **`full-port`** created from the seed; `desktop.yml` now triggers
   the build+test lane on `full-port` pushes too (the release lane stays
   tag-driven only).

**Honest limits:** the Windows runtime itself (installer run, WebView2 boot,
the auto-update swap) is proven only by the green Windows CI lanes building
exe + installer + portable zip on both repos — no Windows host exists in
this sandbox. The seed's release notes carry the annotated tag's message
verbatim (the existing lane mechanism).

**Next (S02):** Recon A → `docs/desktop/RECON.md` §1–6 per the spec row.

## S17 (2026-12-07) — Kanban rest: the REST families + the differential battery (the island migration split to S17b)

Health check first: CI green at the inherited head 7b619b2 (run 47738719899); go vet linux+windows PASS; go test -race 14/14 packages; island checksum gate OK (58 files @ 53315f85); the Go SDK re-provisioned (/tmp wiped; 1.27.2 the pinned toolchain); bun install + pw browsers re-provisioned; the S13–S16 batteries re-proven green before any change.

THE PACKAGE (full-port 67f2303 + the CI lane at e068e52, both pushed, CI green):
- internal/store write_kanban2.go: the sprint family (create/patch/start/pause/resume/finish/reopen/delete at the server's own guards — the one-draft rule, the one-active window, the day-granular overlap check with the zero-day exception, the auto-close at the day boundary, the ended_at⇔status lock-step, the label-snapshot archive move, the unassign stamp + the snapshot rename), the strategies, the categories (the 16-tile pairs, the soft archive, the hard delete's cascade, the per-project whole-set PUT, the S152 find-or-reuse), the archives (restore-as-new with a fresh client id), the screenshots' metadata arms, the project family.
- internal/localapi kanban_rest.go: the handlers + the zod grammars + the Lookup arms; GET /api/projects/:id reclassified ONLINE (decision 66, unregistered); the ownership pins re-based; the fall-through probe re-pointed at the sadhana board; pathFor gains project.note.
- internal/localapi difftest_rest_test.go: the S17 differential battery, 6 arms, GREEN on the real server; the CI sync-scenarios lane runs it.

THE BATTERY'S FIVE FINDS (root-caused, fixed, recorded as RECON §19 + decisions 71–72): the sprint replay's 200; THE CATEGORY ID-WINDOW SPLIT (the 400-wedge class — the set now splits server-known/client-born halves, and a never-synced category's delete cancels the family incl. the add ops); the restore's null-tags payload; the archive-arm lookup ordering; the missing project.note route.

THE SPLIT (decision 73): the island migration did not start — the row's second half is S17b (the sizing rule; the probe fleet's mock re-point is the bulk of that work). 14/15 probes green at the final tree; probe-harddelete's 304 arm is S17b's first root-cause task.

Docs: PROGRESS (S17 row Partly done + S17b row + decisions 71–73 + risks), RECON §19, PARITY (35 S17 rows Done + the :id reclassification), SYNC §7, this worklog, the S17b next-session prompt.

## S17b (2026-12-07) — THE ISLAND MIGRATION (spec §15A row S17's second half, decision 73's split remainder)

Health check first: CI green at the inherited head 3295caa (run 47756818198); go vet linux+windows PASS; go test -race 14/14 packages; island checksum gate OK (58 files @ 53315f85); the pinned-ref gate re-proven (fresh sync reproduces the committed island); the Go SDK re-provisioned (/tmp wiped; 1.27.2); bun install + pw browsers re-provisioned; the FULL 15-probe baseline green BEFORE any change.

THE ROOT-CAUSE (the row's first task, commit 196304c): probe-harddelete's red was S14 WORDING DEBT — the 8337bb9 row-wording re-record re-pinned probe-refresh and missed probe-harddelete (its EN/FA ok-panel asserts still read '{n} board(s) updated from the cloud' / 'ابر هیبانا به‌روزرسانی'); no boot pull exists (the S17 record's hypothesis corrected — the one live-200 was step 3's own round, resolved fine, the panel painted the new wording, the probe waited 8s for the dead phrase and threw before the 304 arm). Re-pinned per the probe-refresh precedent, same strength: 21/21 green, live200s:3 + skips304s:1.

THE MIGRATION (commit 53462d8, ONE COMMIT): the shim's hibanaFetch rides a REAL same-origin fetch() through the asset chain (the router is the Handler fallback — Lane B/C answer /api/* on the same origin); the bridge dispatch RETIRED; the AbortError pre-check kept, headers/cache/signal forwarded (the web's abort/retry semantics live again), the body buffered once (json()/text() multi-call), the response shape byte-kept (the etag VALUE the documented divergence — Lane C strips validators, decision 31); the toast/confirm/focusTrap + hibanaXHR surfaces untouched; verifyDist's (1g) tripwires pin the migration; ONLY js/desktop-shim.js changes among the 58 island files (pin 53315f85 unchanged). The 16 Request-mocking probes re-pointed at the HTTP surface (each probe server answers /api/* with real statuses; the Request mock binding retired from every runtime mock — a stale dispatch fails loudly); probe-completefacts' media route moved ABOVE the dispatcher (the Lane A order — the transformer's first ordering shadowed the tile <img>, root-caused); the stale Go seam comments updated (the Edit tool's space re-indent of the 4 tab-indented files caught in the pre-commit review, re-patched byte-exactly).

VERIFIED: vet linux+windows + go test -race ALL GREEN; the S13+S14 scenarios + the S15/S16/S17 differential batteries green on the real localnode (SYNC_REF cae1f1f6); ALL 16 PROBES GREEN on the migrated island (667 checks); CI at 53462d8 ALL GREEN incl. the Windows build lane's G1+F1 smoke (the first real Windows boot of the migrated island) + the update-path test.

Docs: PROGRESS (S17 + S17b rows Done, decisions 74–75, the S17b risks closed), RECON §20, this worklog, the S18 next-session prompt.

## S18 — RELEASE GATE R2 (2026-12-07)

Health check: CI green at the inherited head b51f1fa (run 47844275178);
go vet linux+windows PASS; go test -race ./... 14 packages ALL GREEN; island
checksum gate OK (58 files @ 53315f85 — the pin UNCHANGED all session); the
Go SDK re-provisioned (/tmp wiped; 1.27.2); bun install + pw browsers
re-provisioned; the S13+S14 scenarios + the S15/S16/S17 batteries re-proven
green BEFORE any change.

The package, in order:

1. SCENARIO 2 (the restart mid-way) — scenarios_test.go's fault proxy grows
   scriptHang (a parked request: no forward, no answer — the row
   'inflight'); scenarios_s18_test.go rides the S13 harness's localnode
   gate: the offline writes through the REAL Lane B (create/edit/reorder/
   complete/delete), a REAL store.Close mid-send, the reopen IS store.Open
   (the RequeueInflight sweep), NOTHING LOST, the reconnect FIFO drain, the
   server truth read back. Race-clean; the S13+S14 batteries green on the
   extended harness.
2. THE AIRPLANE-MODE E2E ROUND — internal/loopback s18_test.go +
   scripts/probe-airplane.mjs (34 checks): the full production stack on one
   origin (the real localnode, the real router/Lane B/engine/bridge + the
   syncLoop; the /wails blobs synthesized: a generic binding dispatcher
   over the REAL bridge + a live-handshake event relay), the offline
   writes with the server DEAD, the badges/line/sheet/banner EN+FA, the
   reconnect drain, the 401 card + re-login resume, the 5xx dead-letter +
   Retry, the FA/RTL pass. Green 5x consecutively locally + ON CI.
3. THE THREE REAL FINDS, root-caused + fixed: the badge vocabulary
   (OutboxCards said 'waiting' — the renderer fell it to the SYNCED look;
   now 'pending'); the round serializer (roundMu on PullAll/Drain — the
   concurrent-pull lost update; TestRoundSerialization pins it); the E2E's
   server pin (SYNC_REF not the island pin — the wire trace showed
   /api/sync/changes 404ing at the island pin: no delta endpoint, no
   idempotent creates, the patch on the client id 404ing as 'gone
   server-side').
4. The S10 lane flake recurred once (stageDeadSession — the S13-recorded
   class) and exposed the artifact-upload '?' bug (the failure shot's
   name) — fixed the name; the flake did not recur on the re-run.
5. The PARITY walk (row 9 + 224/225/227 ticked with evidence; row 226's
   reclassification executed; row 264 the honest grey) + the PROGRESS/
   RECON §21/SYNC §7 updates + decisions 76-78.
6. THE C4 GATE: the version lockstep verified (the surfaces consistent at
   0.1.68 on full-port; the ladder at v0.1.69; the merge's release =
   v0.1.70-desktop) → the merge (--no-ff, the R2 message) → the
   autorelease → the GET /releases/latest confirmation (the installer +
   the portable zip + the checksums).

hibana-source: READ-ONLY all session (no source worklog row — desktop-side
only, per the plan).

The gate's tail (post-release hardening, both branches): the stageDeadSession
flake recurred on the v0.1.70 TAG RUN — root-caused as THE STALE KEEP-ALIVE
BELT class (the gateway proxy's pooled connections to the killed server;
each idempotent GET burns one; the offline stage's 17 page loads had pooled
several — two cache-busted attempts both missed): the proxy now purges the
idle pool + retries once on a transport error (TestStaleKeepAliveRetry pins
the two-generation same-port shape; a genuinely dead upstream still answers
the offline contract). The airplane probe's SetLanguage evaluate became
navigation-tolerant (the language event's own reload races the resolution;
the PATCH itself landed). The ladder: v0.1.70 (the R2 release) → v0.1.71
(the belt) → v0.1.72 (the widened purge) → v0.1.73 (the tolerance) — CI green
at every head, releases/latest = v0.1.73-desktop with all three assets.

## Session S19 — TO-DO PART 1: the sadhana bundle + the To-do Lane B reads (2026-12-07)

Session S19 of the desktop port (spec §15A row S19). The package: the
sadhana.html bundling (the island pin's re-pin to cae1f1f6), the four
Lane B reads (the board JSON, the archive JSON, the focus fragment, the
rename fragment), the differential battery, and the offline page probe —
all green locally (twice consecutively for the battery + the probe) + the
CI lanes wired. hibana-source READ-ONLY all session (no server bug found
— the one real bug was desktop-side: the chrome-capture gap).

## What happened

1. Health check: CI green at the inherited head 5049012 (run 47894732003);
   vet linux+windows; -race 14 packages; the island checksum gate (58 files
   @ 53315f85); the Go SDK + bun + pw-browsers re-provisioned (/tmp wiped).
2. THE BUNDLE: sync-island.mjs's S19 ops — the strip set (the web chrome +
   the PWA chrome + the FAB stack + the 19 shared sheets → the ONE
   board-bundle.css), the desktop-owned chain (theme→shim→audio→login +
   the gate + the Kanban back link), the page's own 4 files, TWO
   boot-contract seams (the login redirect + the theme clobber), the
   verifyDist drift gates (the banned list + the kept marks + the asset
   drift gate + the 10-fetch tripwire). The pin moved to cae1f1f6 (the
   measured drift: the i18n trio only — every seam patch held; the S267
   dict patch dropped out; the twins moved together). The serving lanes:
   ui.SadhanaMiddleware + the router's /to-do-list dispatch.
3. THE READS: sadhana.go + sadhana_render.go + sadhana_fragments.go — the
   board JSON (loadAll verbatim), the archive JSON, the focusZone
   fragment (the full render stack ported string-for-string incl. the
   repo's own Jalali chain + the Intl noteDate port), the rename form;
   the ownership laws (decision 80); the htmx arms deliberately unowned.
4. THE BATTERY: TestS19DifferentialTodo — the JSON arms deep-compared
   (the SETS rule, decision 81), the fragments BYTE-EXACT q1-4, the FA arm,
   the 400 arms, the htmx + cold fall-through arms; the S15 fall-through
   re-pointed to /api/settings. Green twice consecutively + -race on the
   whole package; the CI sync-scenarios lane wired.
5. THE PROBE: TestS19TodoProbe + probe-todo.mjs (16 checks) — the login
   gate, the quadrants through the real chain, THE OFFLINE RELOAD (the
   server dead — the offline screenshot BYTE-IDENTICAL to the online one
   by md5), the archive overlay offline, the FA/RTL + dark passes, zero
   page errors. THE REAL FIND: the chrome me-cache never landed after
   login (RefreshChrome's only live caller was the manual SyncRound) —
   fixed in main.go (the login + the cadence round capture the trio;
   decision 82).
6. Docs: PARITY rows 97/276/278/279/285 ticked; RECON §22; SYNC §7; the
   S19 PROGRESS row + decisions 80-82 + the header; the S20 next-session
   prompt.

VERIFIED: vet linux+windows + go test -race ALL GREEN at the final tree;
the S19 battery + the probe green twice consecutively locally; the island
checksum gate 63 files @ cae1f1f6. CI at the pushed head (the sync-scenarios
lane + the probe lane wired with the S19 rows).

## Session S24 — Ideas part 1: the sparks/spark bundle + the ideas Lane B (2026-12-08)

Session S24 of the desktop port (spec §15A row S24). The package: the
sparks.html + spark.html bundling (the island's 7th+8th docs, 69→75 files),
the ideas Lane B (the spark-shelf fragment + the folders list + the
duplicate-check + the spark detail + the folder writes with the ideas
sweep), the 8-arm differential battery, and the offline probe — all green
(battery ×2, probe 38 checks ×2). hibana-source READ-ONLY all session.

### What happened

1. Health check: CI green at the inherited head 5eca0d0; vet linux+windows;
   -race 14 packages; the island checksum gate (69 files @ cae1f1f6,
   byte-identical); /tmp re-provisioned (Go 1.27.2, bun, pw-browsers);
   hibana-source main verified unmoved.
2. M1 THE BUNDLE (3ff72d3): the two page embeds — the S22 strip discipline
   + THE HTMX KEEP (the ONE bundled page that keeps /vendor/htmx.min.js;
   spark.html carries none) + the serving lanes + the verifyDist gates;
   the island 69→75 (the 69 byte-identical).
3. M2 THE READS (a0547fe): sparks.go + sparks_render.go — the shelf
   fragment's full walk (byte-exact render ports: CAT_PAIRS, folderPair,
   timeAgo, hlSpark, the badges), the folders list, the duplicate-check,
   the spark detail (the isLiveSpark gate).
4. M3 THE WRITES (6ad1c9e + 10358e9): write_sparks.go + sparks_write.go —
   the folder CRUD cores + the banner-row delete; pathFor's
   spark_folder.* vocabulary.
5. M4 THE BATTERY (02eb9b1): TestS24DifferentialIdeas GREEN ×2 — THE
   FALL-THROUGH LAW (decision 100), THE LINKS DEGRADATION + THE
   noStampTables CLASS (decision 102), the ideas sweep + the queued-op
   sweep (decision 103) — RECON §27.
6. M5 THE PROBE (6af6f2d): probe-sparks.mjs + s24_test.go — 38 checks
   GREEN ×2 through the real chain; the CI probe + battery lanes wired.
7. Docs: the PARITY ticks (rows 11 + 12 + the 7 endpoint rows + the
   projects row's exception annotation), RECON §27, SYNC §7's S24 note,
   PROGRESS decisions 100-103 + the S24 ledger row, this worklog, the
   S25 next-session prompt.

VERIFIED: the battery + the probe green twice consecutively; vet
linux+windows + -race all green; CI at the pushed heads (the probe lane +
the battery lane ride the same SYNC_REF pin).


## Session S25 — Media part 1: the offline upload queue + the cache + the cap (2026-12-08)

Session S25 of the desktop port (spec §15A row S25). Done this session: the
ledger REPAIR (the S24 close-out had accidentally dropped 30 PROGRESS ledger
rows — restored byte-identical from the parent, pushed 0bb4966), the Go half
of the media lane (M1-M3: migration v7 media_queue + the store's
enqueue/lifecycle/cap + the server-identical validation + DrainMedia + the
Lane B arms — the banner PUT, the screenshot POST, the two file GETs; M4:
TestS25DifferentialMedia + TestS25MediaScenarios — scenario 9 green). The
offline PROBE splits to S25b (the sizing rule — recorded, never shrunk).
hibana-source READ-ONLY all session.

### What happened

1. Health check: CI green at dc66633 (all 4 lanes); vet linux+windows;
   -race 14 packages; the island gate 75 files @ cae1f1f6 byte-identical;
   /tmp re-provisioned (Go 1.27.2, pw-browsers); bun install in the source.
2. THE REPAIR (0bb4966): the S24 close-out's PROGRESS.md lost rows S02-S30
   (the table went 31→1; the S01 row truncated + carried pasted prompt
   text). Restored from the parent 5eca0d0 byte-identical, the S24 row
   re-recorded as the close-out's own record.
3. M1-M3 (ccbb0f4): migration v7 (media_queue); internal/store/media.go +
   media_validate.go (the server's own grammar: the 5 MB cap + the mime
   list + the sniff for screenshots; the 3.5 MB + image/(png|jpeg|webp)
   for banners); internal/sync/media.go (DrainMedia — the round serializer
   holds it; the outbox grammar restated); localapi/media_lane.go (the
   Lane B arms; sparks_write's PUT decline now falls through); SyncRound +
   the syncLoop + main.go's SetMediaDir wiring; the store battery green.
4. M4 (9f79e11): TestS25DifferentialMedia (the grammar parity verdicts +
   the offline attach → drain → the server state read back + the banner
   round) + TestS25MediaScenarios (scenario 9: the restart mid-way's media
   twin + the instant thumbnail + the cap) — both green against the real
   localnode at SYNC_REF; vet + -race all green.

VERIFIED: the store battery + both media batteries green locally against
the real localnode; vet linux+windows + -race all 14 packages green at
every pushed head. NOT VERIFIED: the offline probe (S25b's own).


## Session S25 — addendum: the offline probe landed (M5, the split retired)

The S25b sizing split (drafted in the first close-out) never shipped: the
budget recovered and the probe landed in the same session.

1. M5 (15a6847): scripts/probe-media.mjs — 24 checks GREEN ×2 consecutively
   through the real chain: the login round-trip, the offline banner PUT
   through the page's own transport riding the MEDIA QUEUE, THE INSTANT
   THUMBNAIL offline (naturalWidth > 0 with the server DEAD — the
   banner/file GET serves the QUEUED bytes), the folder view's banner <img>
   (the instant-banner render law), the offline screenshot attach (201 +
   the minted id), the queued shot's own file GET, the reconnect round
   (SyncNow ships BOTH queues; the outbox AND the media queue reach zero;
   the server truth reads back — the shot row + the banner's live bytes),
   the FA/RTL + dark passes, ZERO page errors.
2. THREE real root-causes on the way: (1) the OutboxCards media fold (the
   snapshot's new media field carries the queue's count — the whole-truth
   law); (2) sparkFoldersWithCounts' instant-banner law (a queued swap
   renders its banner <img> — banner_path lands only after the drain +
   pull); (3) the MediaMiddleware's Lane B consult (the /api/media/*
   serve lane asks the registry before the wire — the 502 the probe
   caught) + the /banner/file-before-/banner suffix-order fix (decision
   72's law, the lane's own ordering bug) + the s25 harness's
   SetLocalAPI wiring (the s18 law).
3. The probe's PNG: a REAL 1×1 PNG (the battery's twin sniff payload never
   decodes — naturalWidth 0; RECON §28.5 records the gap).
4. The desktop.yml S25 probe lane + the artifacts step wired; the PARITY
   media rows ticked (the banner PUT + the two file GETs + the POST — the
   S24 carve-outs retired); RECON §28; SYNC §7's S25 note; the ledger row
   → Done.

VERIFIED: the probe 24 checks ×2 consecutive; the battery + scenario 9
re-green after every fix; vet linux+windows + -race all green at every
pushed head. The FA/RTL/dark passes rode the media probe's round.

## Session S26 — RELEASE GATE R3: the sweep + the walk + the merge + the release (2026-12-08)

Session S26 of the desktop port (spec §15A row S26 — the third release
gate). The package in one line: all four offline areas proven end to end
at ONE head, the PARITY ledger walked to its final shape, the merge to
main, the release published.

1. Health check (§16A A): CI green at a2b6950 (run 48151581055); vet
   linux+windows + -race all 14 packages green; island gate OK (75 files
   @ cae1f1f6/v0.4.1.66); /tmp re-provisioned from a full sandbox wipe
   (Go SDK 1.27.2 → /tmp/go-sdk, pw-browsers, bun install). Source
   READ-ONLY all session — cae1f1f6 verified unmoved (the twins
   together).
2. THE SCENARIO SWEEP (the gate's own runner, scripts/s26-sweep.sh):
   PART A the whole scenario set (1,2,3,4,5,6,7,10,11,13 + the To-do
   arms 2-8 + the notes arms 2-8 + trash/purge) + scenario 9's media
   twin; PART B all ten differential batteries; PART C the seven area
   probes as the CI lane runs them; PART D the island probe fleet + the
   media standalone ×2. RUN#1R + RUN#2: ALL GREEN ×2 CONSECUTIVE
   (28 PASS / 0 FAIL each, real screenshots per round).
   THE FIND: decision 108 — a skipped probe reads as green (go test
   exits 0 on a SKIP; the runner must export the env gate exactly like
   the CI lane and grep for `--- SKIP:` after every pass). Run#1's
   Parts C/D "passed" in ~1s each on unexported gates; root-caused and
   re-run properly (1R), then ×2 (run2).
3. THE PARITY WALK: 249 Done · 17 n/a · 1 Partly (D3 — the Hotkeys
   section is S27-S28's own row) · 1 Not started (D5 — same tier).
   Decision 107 retired the last grey (projects/reorder → ONLINE, the
   decision-66 precedent); the stale stragglers re-ticked with their
   sessions' real evidence (D2, D6, the AUTH pair, the delta feed, the
   15 n/a rows re-worded). Mode counts: OFFLINE 121 · ONLINE 96.
4. THE MERGE + THE RELEASE (C4): the R3 merge (--no-ff, the message
   carrying BOTH versions) → the autorelease cut the tag
   v0.1.75-desktop → the Release confirmed (installer + portable zip +
   checksums + the both-versions notes). The R3 checklist's third box
   carries the exact URLs + sizes.

VERIFIED: the sweep ×2 (the verdict lists above); the walk (every row
opened); the merge + release (the URLs answered the new version exactly
like the S01 baseline). NOT VERIFIED: the Windows runtime itself (no
Windows host — the Windows CI lane at the merged head is the record,
the smoke + the update-path test ran there green).

## Session S26 — addendum: the C4+C4b record (the merge + the release)

The merge (1ff120a) resolved the R2-era topology: main's hardening ladder
(the keep-alive belt + the navigation tolerance + the v0.1.7x ladder) met
full-port's S19-S26; the one code conflict (probe-airplane's SetLanguage
arm) took full-port's S23-hardened retry — the exact shape the ×2 sweep
proved green. A real trap fixed in the same push: the bare `desktop`
.gitignore entry root-anchored (d7eb9e4) — it silently ignored NEW files
under docs/desktop/ (the S29/S30 ACCEPTANCE/OWNER-STEPS/FINAL-REPORT trap).

The push fired the autorelease → the tag v0.1.75-desktop at the bump fd70fce
→ the tag lane 48167981643 ALL FIVE JOBS GREEN (build incl. the Windows
G1+F1 smoke + the update-path test; probe = the four areas' e2e at the
merged head; localnode; sync-scenarios; release) → the Release confirmed:
installer 10,987,979 + portable zip 9,372,480 + checksums 266 bytes, all
uploaded; the title "Hibana 0.1.75 (island @ cae1f1f6)"; the notes carry
BOTH versions; /releases/latest answers v0.1.75-desktop.

VERIFIED: everything above by the live API + the run's job list. The
Windows runtime itself stays the CI lane's record (no host here).
