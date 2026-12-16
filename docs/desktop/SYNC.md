# SYNC.md — the desktop sync contract (first draft, S06)

**Status:** first draft, session S06 (spec §15A row S06). The server half is live (after
the S06 deploy); the client half (the Go sync engine, mirror v5, outbox v2) is S12–S14.
This document is the contract both halves build against — the S14 pull engine
implements exactly what is written here; any divergence is a bug in one of the halves.

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

---

## 1. The one endpoint

```
GET /api/sync/changes?since=<server_time>&cursor=<opaque>&scope=<csv>
```

Session cookie auth (`__Host-hibana_session`, the Go-held session — Lane C rules).
Read-only: the endpoint never writes, never purges (runPurge owns the 30-day
tombstone retention). Answers, for the signed-in user ONLY:

```json
{
  "server_time": "2026-12-05T12:00:00.000Z",
  "upserts": { "projects": [ …rows… ], "tags": [ …rows… ] },
  "tombstones": [ { "entity": "dev_task", "entity_id": "…", "deleted_at": "…" } ],
  "next_cursor": "<opaque> | null"
}
```

| Status | Meaning |
|---|---|
| 200 | a page (may be empty of changes — the whole-table sets still ride page 1) |
| 304 | nothing changed since the client's `If-None-Match` (the ETag covers the DATA payload, not `server_time`) |
| 400 | bad `since` (not ISO), bad `scope` (unknown name), malformed `cursor`, or a cursor that disagrees with this request's `since`/`scope` |
| 401 | no/invalid session |
| 429 | rate limit — 60 requests / 60 s per IP (the sync cadence + paging bursts both fit; back off and retry) |
| 404 | the route does not exist on this deploy → **fall back to the full pulls** (spec §8.2.5) — the pre-S06 deploy shape |

**`since`** — the `server_time` of the last fully-applied pull. Absent = the initial
full pull. The server filters STRICTLY (`updated_at > since`, `deleted_at > since`).
The spec's 5-second overlap is applied **by the client** (§8.2.4): send
`since = stored_watermark − 5 s`. Rows land idempotently, so the re-fetched window
is free. Never expect the server to widen the window — it does not.

**`scope`** — csv of `projects,kanban,todo,notes,ideas`; absent = all five. Only the
collections of the requested scopes ride the response.

**`cursor`** — continuation pages. The pull protocol (§3): the first page carries no
cursor; every later page repeats `next_cursor` FROM the previous page **plus the same
`scope` and `since` the pull started with** (a cursor that disagrees with the
request's `since`/`scope` is a 400 — the cursor belongs to ONE pull).

## 2. Scopes and collections

**Delta collections** (served only when the row moved after `since`; keyed on
`updated_at`, which S05's stamp fixes made trustworthy — every visible mutation of
these rows now moves it):

| Scope | Collections |
|---|---|
| `projects` | `projects` |
| `kanban` | `dev_tasks`, `sprints`, `strategies` |
| `todo` | `sadhana_tasks` |
| `notes` | `quick_notes`, `note_folders`, `vault_notes` |
| `clients` | `tasks`, `payments` |
| `reports` (M16) | `hurdles`, `backlog_docs` |
| `canvas` (M17) | `canvas_elements` |
| `detail` (M22) | `links`, `screenshots`, `project_history_log` |
| (none — always in their scope's first page) | see whole-table below |

**Whole-table collections** (no trustworthy `updated_at` — RECON §7.2; the FULL
user-scoped set rides the FIRST page of EVERY pull, **present even when empty** —
an empty set means "replace your whole local set with nothing"):

| Scope | Collections |
|---|---|
| `kanban` | `tags`, `categories`, `project_categories`, `project_tags`, `dev_task_tags`, `dev_task_deps`, `project_archives`, `screenshots` (M22: the set's rows carry the additive `updated_at` key — the dual-serve finding; the kanban whole refresh and the `detail` delta agree on the row's LWW key) |
| `todo` | `sadhana_tags`, `sadhana_updates`, `sadhana_recur_history`, `sadhana_quadrant_names`, `sync_state_markers` (the pseudo-collection, §5) |
| `ideas` | `spark_folders` |

Row shapes: the explicit per-table column lists in
`hibana-source/src/services/sync/delta-collections.ts` are the contract (never
`SELECT *`; `users`, `invites`, `sessions`, `mcp_*`, `telegram_*` and every other
machinery table can never appear). A delta collection with no changes since the
watermark is OMITTED from `upserts` (absent = no change); a whole-table collection
is NEVER omitted from its scope's first page (absent vs empty must not be
confusable).

Soft-deleted rows ARE served (with `deleted_at` set) — trash is visible state the
client must mirror (restore, purge, the Notes trash UI).

## 3. The pull protocol

1. Request page 1: `GET /api/sync/changes?scope=<csv>[&since=<watermark−5s>]`.
   Remember `server_time` — every page of THIS pull reports the same value (the
   cursor carries it).
2. Apply the page: whole-table sets REPLACE the local sets (all-or-nothing per
   set); delta rows upsert idempotently; tombstones apply per §4.
3. If `next_cursor` is non-null, request the next page with the SAME `scope` +
   `since` plus `cursor=<next_cursor>` — apply it, repeat.
4. When a page answers `next_cursor: null`, the pull is COMPLETE. Only then store
   `server_time` as the new watermark (spec §8.4: only after the whole page set is
   applied in one transaction).
5. If any page fails: keep the old watermark. The next pull re-fetches from it.

Paging mechanics the client may rely on: at most **500 rows** per page across the
delta walk + tombstones (whole-table sets are uncapped, small by design); stable
ordering (delta rows by `id`, tombstones by `(deleted_at, id)`); the union of all
pages of one pull is exactly the change set — no duplicates, no gaps (pinned by the
S06 battery).

**`next_cursor` and mid-pull changes:** rows committed after page 1 was built but
inside the pull are either included in a later page (harmless, idempotent) or caught
by the next pull (the watermark is the pull's start time). Never re-base the
watermark mid-pull.

**ETag/304:** the weak ETag is computed over `(upserts, tombstones, next_cursor)` —
identical pulls yield identical validators. Send `If-None-Match` on the cadence
polls; a 304 means "nothing moved since your last identical request" — keep the
existing watermark.

## 4. Tombstone semantics (the client side)

- A tombstone says "row `<entity_id>` left table `<entity>` at `<deleted_at>`".
  Entities are singular table names (`dev_task`, `sprint`, `project`,
  `sadhana_task`, `vault_note`, `spark_folder`, …, plus the belt-and-braces
  whole-table rows and the composite `dev_task_tag` `"taskId:tagId"`).
- **Sequencing rule:** apply a tombstone only when it is NEWER than what you hold.
  Concretely: keep a mirrored row if a LATER upsert re-served it (restores stamp a
  fresh `updated_at`, decision 20), and keep a SOFT-deleted row (it carries its own
  `deleted_at` — it belongs in the trash view, not the void); a tombstone removes a
  row only when no upsert of that row survived past the tombstone's moment.
- **Whole-table rows:** the whole set already reflects the deletion (you replace
  the set wholesale); their tombstones are belt-and-braces (one ledger, S04's
  "single mechanism") — applying them changes nothing.
- **The 7-day trash purge:** the server's cron hard-deletes trashed rows WITHOUT a
  new tombstone (the soft-delete moment already wrote one — S04's no-double-write
  verify). A client that keeps trash rows locally will therefore hold rows the
  server purged. Design note for S14: age local trash rows out (7 days) or accept
  the residue (a restore then 404s and drops + re-pulls); do NOT expect the server
  to re-announce purges.
- Tombstones are NOT scope-filtered (a kanban-scope pull sees note tombstones
  too). Ignore entities you do not mirror.

## 5. The quadrant marker (a pseudo-collection)

`upserts.sync_state_markers` (todo scope, first page of every pull) carries ONE row:

```json
{ "marker": "sadhana_quadrants", "updated_at": "… | null", "quadrant_order": "1,3,2,4" }
```

`quadrant_order` is the LIVE value of the user's quadrant order (a users-row VALUE
— the `users` table itself is never served). `updated_at` is the marker row's stamp
or `null` when the user never stamped one (pre-migration-0075 users — their order
still travels). The quadrant family (`sadhana_quadrant_names` + the order) is
served WHOLE on every todo pull — apply both together whenever the marker's
`updated_at` moves (or unconditionally; it is four rows and one string).
Clock-skew backward moves of the stamp are absorbed by the client-side 5-second
overlap; there is no max() guard on the server (deliberate, S05's risk note).

**The mirror home (S12):** the local `sync_state_markers` table
(`internal/store`, mirror schema v5) stores the served pseudo-row verbatim
(marker PK + updated_at + quadrant_order, migration 0026's DEFAULT '1,3,2,4'
carried into the local DDL); the S14 pull engine whole-set-replaces the served
row into it, and `GetSadhanaQuadrantOrder` reads the order (the 0026 default
before the first pull).

## 6. Fallback (spec §8.2.5) and versioning

- **404 → full pulls:** if the endpoint answers 404 (older deploy), the engine
  falls back to today's whole-endpoint pulls (the v4 behavior) for that area.
- The response shape above is v1. Any future additive field will ride the same
  JSON — clients ignore unknown keys.

## 7. What S13/S14 owned — and S16/S17's handover

S17 (the Kanban REST families) extends the same write-path laws with one
addition the battery caught (RECON §19.1): **the category id-window split**
— a whole-set op (project.categories.set) carrying client-born ids never
drains the PUT (the bare category create mints a server uuid); the set ships
the server-known half through the PUT + the client-born half through the S152
find-or-reuse BY NAME, and a never-synced category's delete cancels the whole
family incl. the add ops. The archives' restore rides devtask.create with a
FRESH client id (Restore-as-new, the S14 precedent).

S13/S14 built the outbox v2, the drain, the delta pull, the conflicts table
and the sync-status UI with ZERO production enqueuers. S16 (the Kanban
writes) is the first producer: the local API's write cores call
EnqueueCoalesced in the same transaction as the mirror apply (spec §8.3),
with these additions the write path owns:

- **The id-window coalescing** (RECON §18.1): while a tag's create op is
  queued, a follow-up patch OVERLAYS the create's payload (never a separate
  op that would 404 on the client id); a merge/delete cancels the create and
  retargets/drops the by-name link references.
- **The sub-op cancelation** (RECON §18.3): a task leaving the board (a
  delete or clear-done) cancels its queued link ops in all three address
  shapes — the bare ids, the composites, and the blocker-side dep.add
  payloads (whose 400s would wedge the queue).
- **The verb-aware whole-set seam** (RECON §18.2): live verbs keep the
  local row against the served sets; gone verbs cancel the served row; the
  dep FK guard, the orphan sweeps, the reorder overlay and the archive-done
  project keep hold the pre-drain state together.

~~Scenario 2 (the restart mid-way)~~ — **done, S18**: TestS18SyncScenarios
(internal/sync scenarios_s18_test.go, the S13 harness's localnode gate): the
offline writes through the REAL Lane B, a REAL store close mid-send (the
row 'inflight'), the boot's RequeueInflight sweep, the reconnect FIFO
drain, the server truth read back — nothing lost.

The S18 airplane E2E round (TestS18AirplaneE2E, the R2 checklist's first
box) drives the engine's whole story through the REAL chain — the offline
writes, the drain, the 401 re-login resume, the 5xx dead-letter + Retry —
against a localnode booted AT SYNC_REF (decision 76: the island pin's
server predates the whole sync contract; the E2E's engine-driving harness
boots the contract generation).

Still open from the §14.3 list: scenario 9 (the media lane, S25),
scenario 12 (scale, S29).

S19's note (the To-do reads' lane): the sadhana family's four READS are
now Lane B (the board JSON + the archive JSON + the focus/rename
fragments — the me-cache ctx, decision 80); the chrome trio now captures
on login + every cadence round (decision 82 — the probe's find; the me
cache is the ctx source, so its freshness is now the To-do lane's own
contract).

~~The To-do scenarios (2-8) stay S20/S21's own~~ — **scenarios 2 + 3 are
done, S20**: TestS20TodoScenarios (internal/sync scenarios_s20_test.go,
the S18 harness's extension): the offline To-do writes through the REAL
Lane B (create/edit/reorder/complete/delete), the restart mid-way (the
fault-hang + the real store close with the head 'inflight' + the
RequeueInflight reopen), the reconnect FIFO drain, the server truth read
back, and the reconnect server-equals-local with the badges reaching
zero. The outbox's To-do vocabulary (S20): sadhana_task.* / sadhana_update.*
/ sadhana_quadrant.* / sadhana_archive.clear / sadhana_recur.clear —
decision 54's addressing, the coalescing's create→delete cancel-out +
the id-window overlay (decision 84) + the sub-op cancelation's payload
shape (decision 85) + the seam's S20 rules (decision 86, RECON §23.3).
~~Scenarios 4-8's remaining arms~~ — **done, S21**: TestS21TodoScenarios
(internal/sync scenarios_s21_test.go, the S20 harness's extension): 4 the
duplicate-safety kill-after-commit on a To-do create (hold → the
idempotent replay → exactly one row), 5 the same-field LWW conflict (the
rebase + the drain settle), 6 delete-vs-edit both directions with
Restore-as-new/Discard, 7 the tombstone propagation (the task + its
journal note). Scenario 8 (the recurrence parity, §9.4) is S21's own
round: the post-pull reset re-opens a due task with ZERO ops, the offline
board load, the second simulated day, the server's own board-load reset,
and the pull CONVERGES the two resets — plus the table-driven PARITY
BATTERY against the real server (TestS21RecurrenceParity, six timezone
arms) and the loop-driven E2E round (TestS21TodoAirplaneE2E — the 401
mid-drain, the dead-letter Retry, and the post-pull reset through the
real cadence loop). The §9.4 port itself: store/recurrence.go (the
§24 RECON facts), wired at the board read + after every pull.

S22's note (the quick/sticky notes lane): the /api/notes family is now
Lane B — the list JSON + the archive/attach fragments (decision 80's
frame; the htmx widget arms ride Lane C per the S15/S19/S20 law, EXCEPT
the DELETE whose route has no isHtmx branch) — and the writes ride the
quick_note.* vocabulary (create/patch/delete/restore/reorder/move +
pathFor; decisions 91-93: the item-content-patch law, the move's one-op
shape, the both-ops restore). quick_notes is a DELTA family — the S16
seam note's notes half is MOOT (no whole-table collection exists in the
notes scope; RECON §25.4), and the §8.4 dirty protection + rebase own the
pull side through the existing deltaTableFamily map.

S23's note (the notebook/vault lane): the /api/vault family is now Lane B
(bootstrap, the card list, the note read, export.md, the note lifecycle,
the folder CRUD, the two imports) — every arm owned unconditionally on a
warm mirror (NO vault route carries an isHtmx branch; RECON §26.1). The
writes ride the note_folder.* + vault_note.* vocabulary
(create/patch/delete + vault_note.restore/purge/reorder + pathFor; the
purge joins the delete-class cancel-out). note_folders + vault_notes are
DELTA families — no seam work (RECON §25.4's mootness carried to the
vault lane). The S23 laws: THE LWW-BASE LAW (every patch/delete op
carries the row's updated_at at act time — RECON §26.2), the starred
residual (§26.3), the restore-as-new camelCase alias coercion (§26.4),
the folder delete's queued-op sweep (§26.5), the imports' per-note create
decomposition (§26.6), and THE QUEUED-RESTORE-WINS ROUND (scenario 8:
a queued both-ops restore against another client's purge rebirths the
note — §26.7). The notes scenarios (2-8 for the notes area) are DONE,
S23: TestS23NotesScenarios (the S20/S21 harness's extension over the
vault family, green twice consecutively).

~~The outbox drain rules (§8.3)~~ — **done, S13**: the drain's state vocabulary,
status rules, coalescing and backoff live in `internal/sync/outbox.go` +
`internal/store/outbox_v2.go` (the exit checks: scenarios 4, 10, 11 green on the
real server, `internal/sync` TestS13SyncScenarios).

~~The pull engine + the merge rules (§8.4)~~ — **done, S14**: the engine is
`internal/sync/pull.go` (the five scopes, the client-side 5s overlap, the cursor
protocol, the per-page transactions with the watermark landing inside the final
page's own, the ETag/304 cadence polls, the shared 404→v1 fallback) and the
apply is `internal/store/dao_delta.go` + `delta_tombstones.go` (the parent-first
upserts with deferred FKs, the whole-set replaces with the §8.4 never-overwrite
preserve, the rebase + "changed on server", the tombstone sequencing, the
conflicts table with Restore-as-new/Discard — `internal/sync`
RestoreConflictAction/DiscardConflictAction). The exit checks: scenarios 1, 3,
5, 6, 7, 13 green on the real server (TestS14SyncScenarios, twice
consecutively) + the sheet probe green (scripts/probe-syncsheet.mjs). The
decisions the build took are PROGRESS decisions 57–62; the live facts are
RECON §16. Still open from the §14.3 list: scenario 2 (the restart mid-way,
S18), scenario 9 (the media lane, S25), scenario 12 (scale, S29).

The idempotent-create
contract the drain relies on (same user + same id → 200 same
body; foreign id → 409 `id_conflict`; absent id → byte-identical) is specified in
spec §8.2.2 and pinned by the S05 battery — this endpoint is its read-side
complement: the create the outbox replays is the create the delta serves.

**S24 (the Ideas part 1) note:** the ideas scope's writes landed — the
spark-folder family's outbox vocabulary (spark_folder.create/.patch/.delete/
.banner.delete) + pathFor; the LWW-base law's WHOLE-TABLE corollary
(decision 102): spark_folders carries no updated_at (the whole-table
reason), so no BaseUpdatedAt exists — the §8.4 protection rides decision
86's verb-aware whole-set seam (dao_delta's preserve, classifying
spark_folder since S12); delta_tombstones.go's noStampTables class owns the
tombstone read (a server tombstone always wins — the sequencer reads "").
The SPARK-ROW ops (project.create/patch/delete) keep the law (S17's
PatchProject). The banner-row DELETE rides Lane B; the banner UPLOAD's
object-store bytes are S25's media lane.

---

*Server implementation: `hibana-source` `src/routes/sync.ts` +
`src/services/sync/delta.ts` + `delta-collections.ts` (S06). Proof:
`src/tests/sync-changes-s06.test.ts` (35 tests, both adapters). The deployed
endpoint's behavior is byte-pinned by that battery — this document and the battery
change together or not at all.*

### M4's note — the §10 trigger contract is COMPLETE (offline-1to1 Phase 1)

The six triggers of the original contract (HIBANA-DESKTOP-SPEC §7 S7) are
all live as of v0.1.81, owned by the Loop (internal/sync/loop.go):

| Trigger | Owner since M4 |
|---|---|
| on app start | the Loop's boot round |
| every N minutes | the pull tick — N is the Settings row (1–60 min, default 5; the meta row sync.pull_every_minutes; the ticker re-arms on WakeCadence without a restart) |
| ~2s after the last local write | every Lane B write → SetOnWrite → Wake(WakeWrite) → the 2s debounce → the drain (a burst is ONE drain) |
| window focus | desktop-wake.js's focus listener → SyncWake → Wake(WakeFocus) → a full round, throttled ≥30s Go-side |
| after the internet returns | the same file's online listener → Wake(WakeOnline) → a full round now |
| manual | the Sync button (SyncRound) + the tray's "Sync now" (WakeManual) + the sheet's actions (the G12 full round) |

The backoff tick drains BOTH queues now (the JSON outbox then the media
queue, the SyncRound order) and the media queue arms its own ladder
(NextMediaDrainDelay — the longer of the two verdicts wins). Gateway pages
carry no wake listener (the F1 trust wall) — the cadence belt covers them
(RECON §35.2).

### S25's note — the media queue rides its own table (the whole-truth corollary)

The offline image queue is NOT outbox rows: media_queue (migration v7) is
its own table with its own drain pass (DrainMedia, inside the same round
serializer, after the JSON outbox — SyncRound and the cadence loop both run
it). The §8.3 coalescing rules do not apply (an upload is whole-state —
two queued banner swaps for one folder are two rows, the drain ships both,
the server's last-writer-wins is the object store's own); the dead-letter
ceiling (5 attempts) and the Retry semantics are the outbox's own
vocabulary restated. The pull REPLACES the whole-table families
(screenshots, spark_folders.banner_path) exactly as before — the queue's
rows are the only local truth for an un-drained upload, and the instant
thumbnail (the queued bytes served through the cache lane) swaps for the
server's own record through the drain + the next pull. OutboxStatus's
snapshot now carries a media field (the queue's pending/inflight/dead
count) — the sheet's and the probe's "queued work" reads the WHOLE truth.

### M5's note — the offline core UX + the standing honest behaviors (offline-1to1 Phase 2)

Two offline-core capabilities landed (v0.1.82): **the search** — the
list's VALID-q JSON arm is owned on a warm mirror, answering through the
v8-MIRRORED projects_fts (the server's own FTS5 DDL + triggers; the
differential battery proves the parity against the real server) + the S161
spark LIKE family with the S24 links degradation; **the language** — the
flip applies locally over a dead network (the ui.language_pending meta row
feeds the serve-time stamp + the identity surface), and the deferred PATCH
rides the Loop's round tail through the OnServerReachable hook (a clean
pull phase proves the server reachable AND the session live; the hook runs
before the chrome refresh so the same round's me capture carries the
flushed value). The flush is a retry-belt singleton, NOT an outbox family
— decision 130's §8.4 reasoning: a preference op has no mirrored row to
rebase and no id-window to coalesce; the meta row IS the latest value.

The standing honest behaviors RECORDED (no code, G6/G7/G8/G9 — RECON §36.6):
the media lane's honest 502 + self-heal (G6; the warm-media prefetch idea
is out-of-scope unless the owner asks); the chrome trio's cache law (G7:
serve the last known, never fail, never fabricate); the cold-start
passthrough (G8: every Lane B arm — the q arm included — declines until
the first pull lands); the htmx fragment riders (G9: web surfaces ride
Lane C, with the recorded owned exceptions). The S10 stageDeadSession
flake's belt-widening shipped with this round (RECON §35.7, closed).

### M6's note — the gateway-page tier (offline-1to1 Phase 3 Tier 1)

The tier's offline story is READS-ONLY on the sync side: NO new tables, NO
new scopes, NO pull/drain changes — the two families the tier owns
(GET /api/ov-tasks + the archive shelf fragment pair) read the tables the
board pull already lands (dev_tasks + projects + categories + tags). The
one WRITE is an existing op (S17's unarchive — the outbox row is unchanged;
M6 owns the RESPONSE shape for its htmx shelf=1 arm).

The owned set this round: GET /api/ov-tasks (both arms, the JSON + the
fragment — the 4-status allowlist + the 400 invalid_status + the COALESCE
order + the 200 cap, byte-exact against the localnode EN/FA); the
archived=1 htmx fragment (the S24 spark-fragment exception's twin — the
list's OTHER fragments stay Lane C); the unarchive shelf=1 htmx re-render
(the remaining parked rows in the web's own updated_at DESC order). The
two bundled pages (tasks.html + archive.html) joined the island at the
SAME pin — the checksums moved 76 → 78 with zero re-pin, the only
sync-relevant fact of the embed round.

The deferred calls the tier recorded (decisions 132/133, RECON §37.1): the
projects-list PAGE (its fragment family needs backlog_docs + hurdles —
mirror additions that belong to a real scope round, not a thin tier) and
the notifications PAGE (its aggregate needs the client-tasks table — the
Tier-3 clients round). The notifications READ stays the S15 chrome cache
(row 267) — the last-known list, never failing, never fabricating.

### M7's note — the calendar tier (offline-1to1 Phase 3 Tier 2)

- M7 (Phase 3 Tier 2, 2026-12-11): the tier is READS-ONLY on the sync side — no new tables, no scope changes, no pull/drain changes (the reads answer from the already-mirrored projects + dev_tasks + quick_notes + vault_notes + sadhana_tasks families); the one new Registry dependency is SetBaseURL (the ICS export's canonical-origin UIDs — a constructor-config value, never a sync artifact); the pin stays b6e32f80 (no re-pin — the calendar page was already on the web as-is).

### M8's note — the decision gate (offline-1to1 Phase 3's D-06 close)

- M8 (the decision gate, 2026-12-11): the session touched NOTHING on the sync side — no tables, no scopes, no pull/drain changes. THE ONE RE-PIN THE SESSION DID CARRY is the FORCED WEB ROUND's (decision 139 + RECON §39.7): the pin moved b6e32f80 → 102b6c66 (web v0.4.1.69 — the third side of the SQLite belt: busy_timeout on the Node adapter's own connection, a SRC-ONLY change; every web-copied island byte IDENTICAL, the sync contract's WIRE unchanged — the same endpoint set, scopes, and shapes; the desktop.yml SYNC_REF twin moved with the deliberate-move note recorded). The five Tier 3/4 families' sync-side costs stay recorded below unchanged. The gate's evaluation (RECON §39) measured the FIVE Tier 3/4 families' sync-side cost honestly for the record: clients needs a new `clients` scope (tasks + payments — both UNSTAMPED [no updated_at, 0006] and their DELETEs carry no tombstones: the S05-class stamping migration + the tombstone seams + the delta collections + the C3 deploy first [the source round], then the desktop mirror v9 + the pull-scope extension [the S12/S14 shape]); reports needs the hurdles mirror (0003, unstamped — the same scope-addition class, the projects-page fragment's shared blocker); canvas/whiteboard need the canvas_elements document-table round (19 columns, the LWW batch-upsert conflict model, its own 7-day deleted sweep — the largest sub-project); gallery needs the media-cache completeness pass (the §36.6 unless-asked law). The ladder's recorded order (decision 138): the Phase-4 chrome restoration FIRST (M9 — no sync-side change of its own: the chrome files join the island's keep-set at the SAME pin), the clients round the first post-chrome sub-project.

### M9's note — the chrome restoration (offline-1to1 Phase 4)

- M9 (the chrome restoration, 2026-12-11): the round touched NOTHING on the sync contract — no tables, no scopes, no pull/drain changes, NO re-pin (the pin stays 102b6c66 — the chrome files are already on the web as-is; the island's own keep-set grew 81→92 files at the same pin, the M6/M7 embed law). THE ONE SYNC-SIDE-ADJACENT ADDITION: the LANE B RAIL READ MODEL (internal/localapi/rail.go — GET /api/rail owned on a warm mirror) — a READ over already-mirrored families (projects, spark_folders, note_folders, vault_notes, sadhana_tasks, sadhana_quadrant_names, dev_tasks + the quadrant-order row), never a pull/drain change; the one honest degradation: the `tasks` list answers [] (the CLIENT-tasks table is unmirrored — decision 135's other half; the Tier-3 clients round's mirror v9 owns the real list). The outbox semantics are UNCHANGED: the FAB's writes ride the ALREADY-OWNED write families through the router (queue.js's IndexedDB flush POSTs through Lane B → the local write + the outbox op — the probe proves all three FAB writes counting in the real outbox offline and converging on reconnect). The clients round remains the first post-chrome sub-project (decision 138's ladder).

### S289-desktop's note — the go-to.js re-pin (the shared-feature-law twin of hibana-source S289)

- S289-desktop (the go-to.js re-pin, 2026-12-12): the round touched NOTHING on the sync contract — no tables, no scopes, no pull/drain changes. THE RE-PIN IT CARRIES (the shared-feature law's same-round discipline): the pin moved 102b6c66 → 95c20fbb (web v0.4.1.70 — public/js/go-to.js's hint-pill rAF race closed with the one-line closure capture: a PUBLIC-JS-ONLY change; the sync contract's WIRE is unchanged — the same endpoint set, scopes, and shapes; the desktop.yml SYNC_REF twin moved with the deliberate-move note recorded). THE SEAM CLOSE rides this re-pin: the go-to.js seam rule is DELETED (the web adopted the seam's exact recorded bytes — the island's go-to.js is web-identical; RECON §41.2 the close). The island byte-delta: the nine island pages' go-to <script> tags (?v=3 → ?v=4) + the sealed-pin metadata; js/go-to.js itself ZERO-delta (byte-identical to the seam's output). The differential + scenario batteries proven on the 102b6c66 generation hold verbatim (TestM9DifferentialRail ×2 re-proven green at the new pin).

### S290-desktop's note — the palette Alt-guard re-pin (the M10 CI-red round's web twin)

- S290-desktop (the palette Alt-guard re-pin, 2026-12-12): the round touched NOTHING on the sync contract — no tables, no scopes, no pull/drain changes. THE RE-PIN IT CARRIES (the shared-feature law's same-round discipline, the second closed cycle): the pin moved 95c20fbb → dae2fc6 (web v0.4.1.71 — command-palette.js:742's Ctrl+K arm gains !e.altKey: a PUBLIC-JS-ONLY keyboard guard; the sync contract's WIRE is unchanged — the same endpoint set, scopes, and shapes; the desktop.yml SYNC_REF twin moved with the deliberate-move note recorded). The island byte-delta: js/command-palette.js (the one-token guard, web-identical, zero desktop-owned bytes, NO seam) + the nine island pages' palette tags (?v=19 → ?v=20) + the sealed-pin metadata. The differential + scenario batteries proven on the earlier generations hold verbatim (the rail + dashboard batteries re-proven green at the new pin).

### M11's note — the M9b embeds round (the dashboard + projects page embeds)

- M11 (the M9b embeds round, 2026-12-12): the round touched NOTHING on the sync contract — no tables, no scopes, no pull/drain changes, NO re-pin (the pin stays dae2fc6 @ v0.4.1.71 — the M6/M7 embed law: both pages were already on the web as-is; the island's own keep-set grew 92→100 files at the same pin). The round is PAGE-TIER: the two embedded documents + their page-script families + the htmx fragment read arms. THE LANE B ADDITIONS ARE ALL READS over already-mirrored families: GET /api/dashboard's htmx fragment arm (M9b-1 — the M7 JSON arm's own family, the degradations carried verbatim), the #notebook widget's dashboard-flagged arms (M9b-1 — GET/POST/PATCH /api/notes?dashboard=1: the POST/PATCH ride S22's OWNED quick-notes write family + its existing op semantics — no new op kinds, no new outbox shapes), and GET /api/projects's five-view fragment family (M9b-2 — the S15/M5 read family's own htmx surface; the backlog/hurdles signal arms honestly decline to the web's own zeros [decision 145 — the tables stay unmirrored]). The outbox semantics are UNCHANGED: the round's offline writes ride the ALREADY-OWNED families (the #notebook composer → S22's POST /api/notes; the projects soft-delete → S17's DELETE /api/projects/:id) — the probe proves both counting in the real outbox offline and converging on reconnect. The next sync-side sub-project stays the Tier-3 clients round (decision 138's ladder: the S05-class stamping round + the mirror v9/pull-scope extension — THAT round carries the first real sync-contract change of the ladder).

### M12's note — the clients round's stamping half (the ladder's first real sync-contract change — server-side only)

- M12 (the Tier-3 clients round's stamping half, 2026-12-12): THE SERVER GREW THE CONTRACT — the sixth scope `clients` (two delta collections: tasks + payments, explicit allow-lists, the dev_tasks project-join scoping precedent, no whole-table sets) + the `task`/`payment` tombstone kinds (module.ts's two hard-DELETE seams — same-tx, pre-read-gated, the {ok:true} contract kept) + the stamps (migration 0007's tasks+payments `updated_at`, additive + nullable + the 0061 COALESCE backfills + the rule-9 indexes; module.ts's S05 seams move it on every visible mutation). THE DESKTOP CONSUMES NOTHING YET: the pull vocabulary stays the five scopes verbatim (pull.go's SyncScopes — the pre-M12 pulls + cursors verified live against the new server on BOTH workers, 19/19 each); the new tombstone kinds fall to delta_tombstones' `default:` ignored arm (the backlog_doc test pin's class, re-run green in the race battery); the additive `updated_at` key never reaches a five-scope pull — and would be ignored under dao_delta's unknown-keys law anyway. THE RE-PIN rides the same round (the shared-feature law): the pin moved dae2fc6 → ec1df37d (web v0.4.1.72) — SERVER-ONLY, zero island bytes (the S288 belt class; the island byte-delta = the sealed-pin metadata alone); BOTH pins move together (WEB_REF = SYNC_REF = ec1df37d — the FIRST move since S19 where the sync contract's wire genuinely changed at the moved ref; the batteries re-proven at the new pin: the S10 online probe ×2 + the S18 airplane E2E at the new generation, ALL GREEN, 0 '--- SKIP:' lines). The M13 package owns the desktop half of the contract: the mirror v9 (the tasks + payments tables + the `clients` collections in the Registry) + the pull-scope extension (the six-scope csv) + the drift gates moving TOGETHER (the S12+S14 law).

### M13's note — the clients round's desktop half (the mirror v9 + the pull-scope extension + the flip)

- M13 (the Tier-3 clients round's desktop half, 2026-12-13): THE DESKTOP CONSUMES THE M12 CONTRACT — the mirror v9 (the tasks + payments mirror tables carrying the delta collections' EXACT allow-listed columns — the served shape is the contract; 0006+0007 DDL verbatim, the payments' created_at keeps its 0006 SQL-default clock; FK dropped per the mirrorSchemaV5 doctrine; the ladder's v9 arm additive-only — a warm v8 mirror upgrades in place, pinned by its own arm) + the Registry (dao_delta.go's order/columns/pk gain both collections; deltaTableFamily pins the rung-3 write families' "task"/"payment" spellings) + the pull-scope extension (SyncScopes gains `clients` APPENDED LAST — the server's canonical order, decision 149b; delta-only, the omission law pinned live) + the tombstone vocabulary FLIP (tombstoneTable/Family gain task→tasks + payment→payments — the kinds APPLY now instead of falling to the ignored default arm; the project cascade sweeps the family per the S04 cascade law; the backlog_doc pin stays for the truly-unmirrored). THE NOT-SCOPE-FILTERED LAW GOT ITS LIVE PROOF: a five-scope page (the pre-M13 desktop's own csv) carries the task+payment tombstones verbatim — rung 2 never needed the six-scope pull for them to arrive, only for them to APPLY. NO re-pin (the island stays @ ec1df37d; the wire unchanged since round 1), NO page/Lane B bytes (rung 3's own package: the clients PAGE + its reads + the write families adopting the recorded spellings). The drift gates: the mirror-columns gate (the v5 precedent) + the scope-vocabulary static gate + the live six-family probe (the served collection keys — the scope NAMES ride the cursor, never the body).

### M14's note — the clients round's reads + page (rung 3: the desktop CONSUMES at the page tier)

- M14 (the Tier-3 clients round, part 3, 2026-12-13): the sync contract is
  UNTOUCHED — no tables, no scopes, no pull/drain changes, NO re-pin (the
  island stays @ ec1df37d; the page embed lands at the SAME pin, the M6/M7
  embed law — the byte-delta = the keep-set alone [clients.html +
  js/clients-page.js]). The round is READ-TIER + PAGE-TIER: GET
  /api/clients's two arms (JSON + the htmx fragment) over the mirror v9, the
  notifications page's fragment arm (decision 133 — the five aggregate
  queries, the overdue-CLIENT-tasks arm the rung-2 mirror unblocked), the
  calendar's client-tasks list (decision 136 — the month grid + the ICS
  feed), the rail's Coming-up list (decision 135 — the [today, today+14]
  window in the USER's timezone via the me-cache's tz), and the
  clients.html embed (Lane A + the loopback doc-paths + the probe). The
  quick-add create rides the ALREADY-OWNED S17 project family (the
  legacy-status find: the local create arm's LEGACY_STATUS twin carried
  only archived/halted — schemas.ts's full table landed this round). The
  WRITE FAMILIES (the five task/payment routes + the reminders toggle
  under decision 150c's pinned spellings) are the recorded FOLLOW-UP — the
  brief's own conditional, Ali's own answer at the open.

### M15's note — the clients write families (rung 4: the desktop WRITES through the outbox)

- M15 (the Tier-3 clients round, part 4, 2026-12-13): the sync contract is
  UNTOUCHED — no tables, no scopes, no pull changes, NO re-pin (the island
  stays @ ec1df37d; the round moved ZERO island bytes — the page and its
  htmx transport were already embedded at M14). The round is WRITE-TIER:
  the outbox arms for the clients family's five routes + the reminders
  toggle, under the PINNED 'task'/'payment' spellings (decision 150c —
  deltaTableFamily + tombstoneFamily reserved the names in M13; the dirty
  seam + the delete-vs-edit seam came alive with zero engine changes).
  The reminders op rides the EXISTING project.patch family (payload
  {reminders_enabled} — the drain ships PATCH /api/projects/:id; never a
  new op kind). The payments' created_at keeps its 0006 SQL-default clock:
  the local mirror's own DDL stamps the interim row, the op payload
  carries NONE, the server's SQL default stamps the real row, and the
  drain+pull lands the server's own moment. The tombstone APPLY arms (the
  M13 flip) own the delete-vs-edit seam for the family: a queued patch on
  a server-deleted row renders the conflict (the row kept for
  Restore-as-new carrying the local edit) and sweeps the moot ops.

### M16's note — the reports family (the seventh scope + the mirror v10)

- M16 (the reports/hurdles families, decision 138's rung 4, 2026-12-13):
  the seventh sync scope `reports` — two DELTA collections (hurdles +
  backlog_docs) over the mirror v10 (schema_v10.go; migration 0077's stamp
  + the S05 seams are the SERVER half, live at v0.4.1.73). The scope
  APPENDS LAST (decision 149b's law, the clients precedent): every
  pre-M16 desktop's explicit six-scope pulls and cursors stay valid
  verbatim — proven live on both workers AND by the M16 scenario
  battery's six-scope wire-proof arm (both tombstone kinds ride a
  six-scope page — not scope-filtered — then the seven-scope PullAll
  applies them). No whole-table sets ride the scope (both families are
  delta-shaped); the omission law holds. The `backlog_doc` tombstone
  kind (on the wire since S04) finally owns its mirror table — the flip
  class the M13 task/payment pair set. No write op family exists yet
  (the reports page is a read surface; the hurdle/backlog composers are
  the project page's — a future rung's own decision, the spellings
  reserved in deltaTableFamily/tombstoneFamily).

### M17's note — the canvas family (the eighth scope + the mirror v11 + the conflict model)

- M17 (the canvas/whiteboard family's data half, decision 138's rung 3,
  2026-12-14): the eighth sync scope `canvas` — ONE DELTA collection over
  canvas_elements (the 19-field allow-list, DIRECT user_id scoping — the
  table carries its own user_id, the quick_notes precedent; no projects
  JOIN) — over the mirror v11 (schema_v11.go; the server half is CODE-ONLY:
  the family was BORN STAMPED [0005's own updated_at is the LWW key — no
  migration, no approval ritual] and the 7-day sweep gained the S04-class
  tombstone seam, the source's v0.4.1.74). The scope APPENDS LAST (decision
  149b's law): every pre-M17 desktop's explicit seven-scope pulls and
  cursors stay valid verbatim — proven live by the M17 scenario battery's
  seven-scope wire-proof arm. deleted=1 rows are SERVED (a soft delete is
  visible row state); the sweep's canvas_element tombstone converges a
  desktop that missed the whole soft-delete window (deletedAt = the row's
  own soft-delete moment — a newer LOCAL edit survives it: the resurrect
  semantic the web's own 8-day-old queue flush already has).
- THE DOCUMENT-TABLE CONFLICT MODEL (RECON §49.3, the round's own design):
  the Lane B sync write enqueues canvas_element.sync ops (verb "sync",
  base = the local truth's own updated_at, payload = the batch-of-one the
  server's endpoint takes); the delta apply's dirty seam owns the two arms
  (keep-local-until-drain + the LWW-verdict convergence with the moot-op
  drop); the coalescing 'sync' verb collapses consecutive full-state syncs
  of the same element (queue.js's own one-row-per-edit law).
- No whole-table sets ride the scope; the omission law holds.

### M17b's note — the page embeds; the contract's own consumer is live

- M17b (the canvas/whiteboard page embeds, 2026-12-14): NO WIRE CHANGE —
  the round is desktop-side alone (the island grew the two pages + their
  keep-sets at the SAME pin 9a99e187; SYNC_REF UNMOVED; the re-pin law
  holds: a re-pin is its own same-round package). What the round DID
  change: the sync contract's own consumer is now LIVE END TO END — the
  pages' queue.js flush POSTs the M17-owned Lane B sync arm, whose
  CanvasSyncLocal enqueues the canvas_element.sync ops this file records,
  and the desktop's own drain ships them to the same server endpoint the
  eighth scope serves. The probes' convergence arm (the /server-board
  read through the harness's own client) is the round's proof that the
  document-table conflict model's two arms behave through the REAL chain:
  the offline writes ride keep-local-until-drain, the drain ships the
  local truths, the server's LWW accepts them, and the post-drain pull
  serves the winners back.
- The promote arm stays OUT of every queue by the web's own design
  (decision 154c): canvas.js sends it direct — the desktop answers it
  through Lane C online and honestly fails it offline, exactly as the web
  does; no outbox op, no sync verb, no mirror write.

### M18's note — the media cache is a sync-contract consumer now

- M18 (the gallery round, 2026-12-14): NO WIRE CHANGE — the round is
  desktop-side alone (the island grew the media library doc at the SAME
  pin 9a99e187; SYNC_REF UNMOVED; the re-pin law holds). What the round
  DID add on this file's surface: the media cache is now a REAL CONSUMER
  of the sync contract's own data — the gallery's listing (GET /api/media
  at Lane B) renders from the mirror's pulled rows (the screenshots +
  projects + dev_tasks collections this file already records), and the
  file GET's offline arms key off those same rows (a known row with no
  local bytes answers the placeholder; a 404 from the wire converges via
  the pull's tombstones — the screenshot entity's S05 seam). The cache's
  FILL is view-driven (never a sync round's job — no new scope, no new
  collection, no wire generation change); the DELETE arms' outbox ops are
  the S17-recorded screenshot.patch/screenshot.delete/
  media.screenshots.purge spellings, unchanged.

### M22's note — the ninth scope `detail` (the project-detail family's fold)

- M22 (the mirror-v12 round's desktop half, 2026-12-15): the ninth sync
  scope `detail` — THREE DELTA collections: `links` + `screenshots` +
  `project_history_log` (the project-detail family's fold, decision 66's
  named revisit closed under the owner's written approval D-158 — the
  server half went live in the source's v0.4.1.75: migration 0078 + the
  S05 seams + the one links-delete tombstone seam). The scope APPENDS
  LAST (decision 149b's law, now D-159): every pre-M22 desktop's explicit
  eight-scope pulls + cursors stay valid verbatim — the amended M13/M16/
  M17 scenario batteries re-prove it live at this pin (the nine-scope
  PullAll, detail applied last). All three scope through the projects
  JOIN server-side (`p.user_id = ?`, NO `deleted_at` filter — the S04
  cascade law, the hurdles precedent); history's watermark is aliased
  from `created_at` (the born-stamped append-only family — the M17 canvas
  class, code-only; the mirror stores the wire's alias as its own column).
- THE DUAL-SERVE FINDING (the round's own): `screenshots` ALSO rides the
  KANBAN whole-table set since S15 — the whole set's allow-list gained the
  additive `updated_at` key (the M12/M16 wire-delta class: a pre-M22
  desktop's pinned whole-set cols ignore the extra key) so the kanban
  whole refresh and the detail delta agree on the row's LWW key. The
  desktop's apply order (the scopes pull sequentially: kanban before
  detail) never lets a whole-set replace clobber a dirty row's stamp —
  the keep rules own the dirty rows (the standing §8.4 seam; the M16
  battery proved the pattern, the M22 battery re-proves it: the whole-set
  re-serve of a queued-op row preserves the local truth).
- The tombstone coverage: links' one explicit hard-DELETE writes its own
  `link` tombstone (M21's seam, the hurdles pattern — the kind APPLIES on
  the mirror since v12; NOT scope-filtered, so an eight-scope-era pull
  receives it too); screenshots' two delete arms already write the
  S25-era `screenshot` entity; history has no kind of its own (append-only
  — the cascade rides the project tombstone, which sweeps the family).
- The offline write family: the links create/patch/delete queue under the
  PINNED `link` spelling (the kind's own name) with the PATCH's base =
  the row's own local updated_at (0078's stamp — the offline-write
  conflict model's LWW base); the screenshot caption/resolved/pin/delete
  arms are the S17-recorded `screenshot` spellings, unchanged (their
  stamps now ride the dual-serve key). The detail READ (the payload's
  JSON arm) is owned at Lane B on a warm mirror — the loadDetail fold is
  mirror-carried end to end, with the ONE honest degradation the v10
  doctrine records (backlog_doc_revisions is not served by any delta
  collection, so the local backlog feed carries the planned-item events
  only). The page's own htmx fragment arm (the server-side detailHtml
  render the page's body rides) stays Lane C until the page-embed round
  — the M17b precedent's split.

### M22b's note — the ninth scope's page half (the fragment family + the offline writes close)

- M22b (the mirror-v12 round's desktop half part 2, 2026-12-15): the page's
  own htmx FRAGMENT arm — the Lane C sentence above — is OWNED at Lane B
  now (detail_fragment.go: the whole #project-body render, byte-exact vs
  the wire, EN + FA; the spark HX-Redirect hand-off + the etag class). The
  links' own htmx fragment arms land with it (linksListHTML + the POST's
  201 fragment + the DELETE's re-render + the PATCH's toast), and the
  hurdles/backlog/note/logo write families join the offline story (the
  hurdles family under the PINNED `hurdle` spelling route-for-route; the
  backlog docs under `backlog_doc`; the note POST over the ProjectNote
  core; the logo PUT through the media queue's `logo` kind + the file GET
  through the cache lane + the DELETE's un-landed-upload cancel).
- THE NON-IDEMPOTENT CREATE RECONCILIATION (the round's own doctrine, the
  S13 category class adapted for delta families): the hurdles + backlog-doc
  creates are the two routes whose server MINTS ITS OWN IDS — the create's
  OWN 2xx body carries the server's id, and RetargetClientBorn renames the
  mirror row + every queued op + the reorder payloads in ONE transaction.
  The honest risk of the class WITHOUT a server 409 guard, recorded: a
  transport-unknown first attempt (the request landed but the response was
  lost) can duplicate server-side — the web's own dedupe surface (a 409 on
  a client-known id) is the future shared-feature round.
- The FA law the probe pinned: the fragment's language rides the me CHROME
  cache (meLang), which the sync round's own RefreshChrome refreshes — a
  SetLanguage flip reaches the fragment on the NEXT round, exactly as the
  production loop delivers it (the battery's fragment_parity_fa does the
  same RefreshChrome explicitly).
- The Lane A lane closed the round's own gap: the island commit had landed
  the doc without the dispatch — ProjectDetailMiddleware + laneA.go's
  /project + /project.html + islandDocPaths' pair landed with the probe
  (the M17b lesson re-learned; RECON §55.5.3).

### M23's note — the create-dedupe contract (the 409-on-client-id round, web half; the S05 §8.2.2 extension the M22b note named the "future shared-feature round")

- M23 (the owner's four-part order part A, 2026-12-15, web-first — hibana-source v0.4.1.76 @ 9fae0e31): the detail family's three creates join the idempotent-create contract. The three verdicts (the existing `idempotencyVerdict` service, project scope): 'mine' (a replay of a landed client id) → 200 with the create's SAME body shape + `duplicate:true` — never a second row, never a 500 on the PK; 'foreign' → 409 `id_conflict`, never confirming existence; 'absent' → byte-identical behavior with the CLIENT ID CANONICAL (the row the server stores carries the desktop's own id — the Canvas/quick-add class, AGENTS rule 2). No sync-protocol change, no wire-delta beyond the optional `id` request keys and the new response arms — invisible to every pre-M23 client.
- THE HONEST RISK THIS CLOSES (the M22b note's own record): a transport-unknown first attempt (the request landed, the response was lost) could duplicate server-side on replay — the hurdles/backlog-doc creates minted a second visible row; the links create (whose grammar already carried the id, D-161) answered 500 on the PK and dead-lettered the queued op instead (the stuck-badge form). With the contract: the replay IS the success.
- The desktop consumption contract (M24): the drained create payloads carry the local id (the hurdles payload already does; the backlog-doc payload's id key is M24's one seam), the 2xx body's id equals the client's so `RetargetClientBorn` no-ops by design (the machinery stays as belt-and-braces for a server-minted path), and the drain's existing 409 arm (drop + surface) already answers the foreign collision class. The localapi's own create arms gain the same verdicts for byte-parity with the live wire (the differential law).

### M24's note — the consumption half (the create-dedupe contract consumed end to end at the desktop; the B fragment fix riding the same re-pin)

- M24 (the owner's four-part order parts A-consumption + B, 2026-12-15 — desktop v0.1.98 @ the island 77dc7084 / web v0.4.1.77): the re-pin moved the twins together to the one ref carrying BOTH web halves (the create-dedupe contract of v0.4.1.76 + the canvasPromos backlinks fix of v0.4.1.77, the owner's own call — one re-pin carries both). The consumption map executed: the ONE seam (CreateBacklogDoc's queued payload gains the id — every detail-family create op now drains with the client id canonical) + the three localapi guard arms for byte-parity (the hurdles D-162 single-line grammar + the replay guard, the backlog-doc guard, the links guard replacing the pre-M24 500-parity arm) + the B mirror (canvasPromosBlock renders the real backlinks rows offline — the '[object Object]' era retired at the same pin).
- THE DRAIN'S OWN TRUTH (the M23 note's contract, now PROVEN by the M24 battery's fifth arm): a re-queued create op whose row already landed (the transport-unknown window — the first attempt's response was lost) drains to the 200-duplicate and DROPS — Done, never Held, never Dead — the server's row count unchanged, and the 2xx body's id equals the client's so `RetargetClientBorn` no-ops by design. The stuck-badge class and the duplicate-row class are BOTH closed end to end: the non-idempotent create risk the M22b note recorded retires.
- The round's own operational find (the lane-line YAML break — three colon-space pairs in a workflow name scalar killed the whole workflow parse, run 49557911509 with ZERO jobs): the standing law going forward is parse-check desktop.yml after every lane-name edit (the file's own idiom never uses colon-space in a name scalar — em-dashes instead). The repair f7415b8 + the full re-proof (the batteries ×2 consecutive with the gate env) rode the same round; CI green at every head that followed (49562108944 at the repair, then the merge + tag lanes).
### M25b's note — the settings family's data half (the chrome QUARTET + the queued op kinds + the age-out doctrine arm; the page embed + the PARITY flips LANDED AT M25c — see RECON §59: the settings page is a bundled island document, the chips fragment arm owns #taglist through the real outbox, and the nine rows flipped OFFLINE in the register)

- M25b (the owner's four-part order part C's first build slice, 2026-12-16 — the consumption at the island pin 7f6e8fe3
  / web v0.4.1.78): THE CHROME QUARTET — /api/settings/overview joins nav/me/notifications as the 4th cached read
  (both pinned contracts extended additively together: sync/chrome.go's chromeRefreshPaths + localapi/chrome.go's
  chromeNames; the S75 one-boot-read — the page's eight-load-GETs composition cached at the round + re-served
  VERBATIM offline; the never-captured arm answers the chrome law's honest 503, never a fabricated body). The
  COMPOSITION ARMS own /api/auth/me + /api/settings/overview BEFORE the chrome lane exactly while a seat is owed (the
  M14 precedent) — the seats patch in, nothing owed the arms decline and the verbatim law holds by construction.
- THE QUEUED OP KINDS — four new outbox entities ride the drain: settings.patch (the LWW-by-nature prefs route — no
  ids, no 409 class; consecutive patches coalesce in the outbox's own patch arm; the drain's 2xx dissolves the
  pending-prefs seat via clearSettingsSeats, the retargetClientBorn shape), settings.trash_purge (the wire's own
  {kind,id} payload; a 404 means the server's cron won the race first — the residue class: drop + surface, the pull
  owns the truth), settings.trash_empty (no body; the same counts shape), settings.avatar.delete (the avatar's PUT
  never rides the outbox — it rides the MEDIA QUEUE as the new 'avatar' kind, MIGRATION 14: the v13 logo precedent's
  CHECK-wider rebuild, 'avatar' appended, every queue row survives verbatim; the MIRROR's own local chain alone,
  never a D1 byte). The delete CANCELS the un-landed upload (the id-window ordering law — a stuck drain would re-set
  the avatar the user just removed), and the drain's 2xx clears the avatar seat unless a NEWER upload is still
  queued.
- THE AGE-OUT VIEW FILTER — SYNC.md §4's doctrine arm made real: the mirror's trash view drops rows whose deleted_at
  is older than the 7-day window (the server's cron already purged them server-side; the mirror's ghosts never
  surface), a VIEW filter only — live rows are never touched, and the boundary is the server's own math (day-7 rows
  still show at days_left 0 — "purges today" — until the cron runs; the filter cuts at strictly-past the window).
- The LOCAL TRUTH stamps byte-parity with the seamed web: the trash purge/empty arms' AP-32 null-out sweeps apply
  LOCALLY WITH the local stamps (v0.4.1.78's S05 seam — the sweep is VISIBLE state of the swept notes; the stamp is
  what lets the delta re-serve them), and the drain replays the wire's own arms so every OTHER desktop learns the
  same truth through its own pull.
- The battery (TestM25bDifferentialSettings, 5 arms, green ×2 on the real localnode at the pin) rides the
  sync-scenarios lane from this commit (the F-7 law, the lane line in the same commit); the lane's localapi -run list
  now carries 23 batteries. THE PUSH QUEUE waits on a fresh GitHub token (the taskbook's token answers 401 — the
  honest block recorded in RECON §58); CI green + the lane's first battery ride land with the push — THE ADDENDUM
  (2026-12-16, the same session's continuation): the owner's second token authenticates but carries only
  metadata:read (no Contents write), so the push still 403s on both repos; the full diagnosis + the one-step fix
  live in RECON §58's addendum; the queue waits unchanged.
