> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — The mirror-v12 fold (the project-detail revisit, decision 66's named round)

**Written:** 2026-12-15, session M21 (the owner's own ask — the natural backlog's
first item). **Read at:** hibana-desktop full-port `bf17ffa` (the M20 records tail)
+ hibana-source main `0f9e297` (the pin `9a99e187` = v0.4.1.74 + one docs-only
commit). **Question:** what does the named revisit — the project-detail page
offline, a mirror v12 over `links` + `screenshots` + `project_history_log` —
actually require, and in what order does the law build it?

The answer in one line: **the fold is the M12/M16 class hybrid — two unstamped
tables with update arms need the S05 stamping round (migration 0078, the
owner's written approval), the third is born-stamped append-only (code-only),
and the family rides a ninth sync scope appended LAST; the web half is this
session (M21), the desktop half is M22 per the M16 precedent.**

## §1 The fold's three tables at the pin 9a99e187

All facts below were read from the source tree at the pin (column sets from
the migrations, mutation sites from `grep` walks of `src/`):

| Table | Born | Full column set at the pin | Stamped? |
|---|---|---|---|
| `links` | 0003 | id, project_id, label, url, created_at | **NO updated_at** |
| `screenshots` | 0004 (+0053 resolved, 0054 task_id/bytes, 0059 filename) | id, project_id, github_path, mime_type, caption, created_at, resolved, task_id, bytes, filename | **NO updated_at** — but **already served whole-set under `kanban` since S15** (the desktop mirror carries the 10-column table; see the dual-serve finding below) |
| `project_history_log` | 0002 (+0071 actor) | id, project_id, note, created_at, actor | INSERT-only — **born-stamped by created_at** |

None of the three carries `user_id` (0002/0003/0004 predate the discipline;
0004's own comment records it: "ownership flows through project_id") — the
sync collections scope through the projects JOIN (the hurdles/backlog_docs
precedent), never a whole-table set.

## §2 The mutation map (every write site, file:line, at the pin)

**links — three arms, one unstamped update:**
- `INSERT` — src/routes/core/links.ts:46 (`POST /api/projects/:projectId/links`,
  stamps the project via touchProject today, never the link row).
- **`UPDATE` — src/routes/core/links.ts:76 (`PATCH /api/links/:id`, the S161-era
  field-edit arm — sets label/url, bumps ONLY the project). The table's one
  update arm is why links is the S05 class, not the M17 born-stamped class.**
- `DELETE` — src/routes/core/links.ts:90 (`DELETE /api/links/:id`) — **bare: no
  tombstone** (the pre-read at :83 gates ownership but the delete commits
  alone). The one seam this table needs.

**screenshots — five write arms + two delete arms already tombstoned:**
- `INSERT` (upload) — src/routes/core/media.ts:206 (`POST /api/media`), stamps
  the project, never the shot row.
- `UPDATE` ×4 — media.ts:249 (caption), :252 (resolved), :256 (task pin), and
  the bytes self-heal at :317 inside the file-GET arm (a visible row change —
  the space meter reads it). None stamps the row.
- `DELETE` single — media.ts:362: **already tombstoned** (`screenshot` entity,
  the S25-era seam; the delete + tombstone + cover clear + project stamp ride
  one transaction).
- `DELETE` mass purge — media.ts:115: **already tombstoned** (per-row
  `writeTombstone`, same entity).

**project_history_log — fourteen INSERT sites, zero updates, zero deletes:**
devboard-helpers.ts:27, projects/index.ts ×5 (:827, :833, :931, :964, :987,
:1024), mcp/undo.ts:350, mcp/writes.ts ×2 (:53, :142), core/canvas.ts:179
(the promote journal), integrations/telegram-commands.ts ×2 (:96, :210). An
append-only journal — `created_at` IS the row's whole truth, the M17
canvas-elements class (whose LWW key was its own NOT NULL updated_at; here
created_at plays that role — the delta watermark aliases it).

**Cascade deletes (all three tables):** a project's hard deletes —
forceDeleteSpark (projects/index.ts:73), the trash purge (settings.ts:322),
the admin purge (admin.ts:713), the MCP hard delete (mcp/harddelete.ts:81) —
take the children with it, and **the project tombstone covers the cascading
children (the S04 cascade law, recorded at forceDeleteSpark's own comment:
"the client removes them with the project")**. No per-child seam is owed on
the cascade path; only the explicit single-row deletes need their own.

## §3 The verdict — the round's shape under the recorded laws

1. **`links` + `screenshots` = the S05-class stamping half** (the 0007/0077
   class): migration **0078** — `ALTER TABLE … ADD COLUMN updated_at TEXT`
   (additive, nullable), the `COALESCE(created_at)` backfill (each table's
   only honest legacy moment — links has no solved_at analogue; screenshots'
   resolved flips carry no timestamp of their own), and the rule-9
   `idx_<table>_updated` indexes (the 0077 shape). **Needs the owner's
   explicit written approval (the source repo's non-negotiable rule 4).**
2. **The S05 seams** at every mutation site above: links' INSERT stamps the
   birth moment, the PATCH arm stamps the row, screenshots' upload + four
   UPDATE arms stamp the row (the touchProject calls stay verbatim — the
   page's own semantics are untouched).
3. **The one tombstone seam**: links' DELETE gets the hurdles pattern
   verbatim (wrap the DELETE + `writeTombstone` in one transaction; the
   existing pre-read already gates it). Screenshots' deletes already seam.
   `project_history_log` needs no seam (append-only; cascade rides the
   project tombstone).
4. **The ninth sync scope `'detail'`, appended LAST** (the decision-149b
   law): three DELTA collections — `links`, `screenshots`,
   `project_history_log` — each with an explicit column allow-list, the
   projects-JOIN scoping (`p.user_id = ?`, **no `p.deleted_at` filter** —
   a trashed project's rows stay mirrored until the project's own tombstone
   removes the family, the hurdles precedent verbatim), and history's
   watermark aliased from `created_at`. Every pre-M21 desktop's explicit
   eight-scope pulls + cursors stay valid verbatim.
5. **THE DUAL-SERVE FINDING (the build's own correction to this audit's
   first draft): `screenshots` is not a new mirror table — it has ridden the
   KANBAN whole-table set since S15** (delta-collections.ts's
   `WHOLE_COLLECTIONS` entry, the 10-column allow-list). The round closes
   the overlap honestly: the whole set's allow-list gains the additive
   `updated_at` key (the M12/M16 wire-delta class — a pre-M21 desktop's
   pinned whole-set cols ignore the extra key; the S06 contract test's own
   pinned key set updated with it), so the kanban whole refresh and the
   detail delta agree on the row's LWW key. Without the key, a whole-set
   replace would land rows the desktop reads as stamp-less and the
   offline-write conflict model's bases would read wrong.
6. **The wire deltas are invisible to the pre-M21 desktop**: additive JSON
   keys (updated_at on served rows — the detail delta's AND the kanban
   whole-set's), the one new tombstone kind (`link`), and the new scope
   name. Zero public JS/CSS/HTML bytes change.

## §4 What the desktop half (M22) then holds — the preview, not this session's work

- **The re-pin ritual**: the island pin + SYNC_REF move together to the M21
  source head (the re-pin law; the M16/M17 precedents), the island gate
  re-run at the new pin.
- **Mirror v12** (schema_v12.go): the `links` + `project_history_log`
  tables are NEW to the mirror; `screenshots` already exists (the kanban
  whole-set table) — v12 ADDS the updated_at column to it + the wholeSet
  registry's pinned cols gain the key (the dual-serve finding above). The
  ninth pull scope in `internal/sync/pull.go`, the tombstone kinds wired
  (the `link` entity is new), the drift gates.
- **The reads + the page**: the detail payload's Lane B arm (the fold joins
  now mirror-carried tables), then project.html through the island pipeline
  (the reports/gallery shape) + the offline writes (links create/patch/delete,
  screenshot caption/resolved/pin/delete; upload rides the standing media
  queue lane).
- **The PARITY flips**: section A row 8 (the page) + the family's
  still-ONLINE endpoint rows — the register's 18 (projects/:id, logo×3,
  note, backlog×3, hurdles×5, links×4) — taking the strict counts
  **OFFLINE 145 → 163 · ONLINE 72 → 54** (the exact row set re-walked at
  M22's own note, the M19 register is the canonical table).
- **The battery + the lane line in the SAME commit** (the b9f7ebf/F-7
  lesson): the detail differential joins the sync-scenarios lane's localapi
  -run list as it lands.
- **The release v0.1.97** through the merge law at the fully-green checklist.

## §5 What this audit checked, and how

Read-only walks at the pin (no bytes changed): the three tables' full column
sets from `migrations/0002/0003/0004/0053/0054/0059/0071`; every mutation
site by a `grep` walk of `src/routes` + `src/services` (INSERT/UPDATE/DELETE
per table, file:line recorded above); the delete-path family including the
four project hard-delete arms and their recorded cascade law; the tombstone
registry (`src/services/sync/tombstones.ts` — the existing `screenshot`
entity, the absent `link`); the scope registry (`delta-collections.ts` /
`delta.ts` — the eight-scope set, the collection contract, the JOIN-scoping
precedents); the 0077 migration + the hurdles delete seam as the copy
patterns; PARITY's current row states for the family; Changelogs §1/§4/§9
for the ritual shapes. **Nothing was executed against any live system in
this audit; no credentials were needed beyond the repo clones.**

The one live-DB measurement this round's deploy verify should add (the M16
"young-family" precedent): the fold's row counts on both D1s at the read-only
verify — `links`/`screenshots`/`project_history_log` — so the backfill's
"zero NULLs" check has its denominators.
