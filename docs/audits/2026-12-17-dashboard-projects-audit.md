> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — The dashboard + projects interaction-layer pages (the heaviest remaining OFFLINE-with-degraded-notes surfaces; the owner's M26 order part (a))

**Written:** 2026-12-17, session M26 — THE RITUAL ONLY (the owner's standing order: spec and plan
this session, implementation in the next). **Read at:** hibana-desktop full-port `a078bf4` (the
M25d records tail; main = the release `d9e513a` + the tag `v0.1.100-desktop`) + hibana-source
main `6fede563` (docs-only above the island pin `7f6e8fe3` = v0.4.1.78 — verified this session:
`git diff 7f6e8fe3 6fede563 -- public/ src/` is EMPTY, so the subject's bytes are identical at
the pin and at main's tip: NO re-pin, NO web session, the web-first law not triggered).
**Question:** the M26 prompt names "(a) the dashboard + projects INTERACTION-layer pages
(decisions 134/137 — the G18 chrome family the S24/M9 restoration unblocked; the heaviest
remaining OFFLINE-with-degraded-notes surfaces)" — what do these two surfaces still actually
owe, honestly, at the pin?

The answer in one line: **the pages themselves owe NOTHING page-shaped — both are bundled
island documents since M11 (decision 134/137's page-tier blockers lifted by the M9 chrome; row 5
+ row 7 OFFLINE since then), and the register's own "degraded notes" language has quietly split
into FOUR different truths this audit separates: (1) ONE real remaining ONLINE endpoint row —
GET /api/search (row 505, the palette's 7-group search arm, the dashboard family's last gateway
data lane), unblocked since the Tier-3/4 ladder closed every base table it spans — owning it is
a mirror-v15 FTS family (five missing vtables, the M5/v8 recipe) + one localapi arm + a
differential battery + the probe's offline pair; (2) the projects-signals degrade note on row 7
is STALE — the M16 flip (decision 145's recorded revisit) already answers the backlog/hurdles
signals + the hurdles progress over the mirror v10 in code (`projects_render.go`), so the row's
cells lag the truth and owe an amendment, not code; (3) the dashboard fragment's solvedThisWeek
chip is ALREADY FLIPPED at M16 too (`dashboard_render.go:279`) — only four stale file-head
comments still narrate the M7-era zeros, a comment-debt cleanup; and (4) ONE honest degrade
genuinely remains — the dashboard's section order/visibility (`users.dash_show_*`/`dash_order`)
reads the DEFAULT offline because the users row never travels through the sync scopes (only
`sadhana_quadrant_order` rides the `sync_state_markers` pseudo-collection) — a real FORK for
the owner: keep the recorded degrade, or extend the web's pseudo-collection web-first.**

## §1 The subject's own surface map at the pin 7f6e8fe3

### 1.1 GET /api/search — the one real remaining ONLINE row (src/routes/search.ts:34)

The command palette's data arm; the only consumer is `public/js/command-palette.js:316`
(`fetch('/api/search?q=' + …)` — JSON only; verified by grep across public/ + src/ at the pin:
no other JS consumer, no `hx-get`/`hx-post` on the route — the htmx branch has NO bundled-page
driver). The route's shape:

| # | Group (search.ts's own lines at the pin) | Source | Mirrored at the pin? | FTS vtable in the mirror? |
|---|---|---|---|---|
| 1 | projects — `projects_fts MATCH` ⋈ projects, deleted/archived filtered, updated_at DESC, LIMIT 20 (search.ts:48-57) | `projects_fts` | projects ✓ (whole set) | **✓ projects_fts (mirror v8, the M5 round)** |
| 2 | notes — `quick_notes_fts MATCH` + `snippet(quick_notes_fts,1,'','','…',12)` (search.ts:63-70) | `quick_notes_fts` | quick_notes ✓ (S22) | ✗ MISSING |
| 3 | backlog — `backlog_docs_fts MATCH` ⋈ projects (rule 1 via the join) (search.ts:81-89) | `backlog_docs_fts` | backlog_docs ✓ (v10/M16) | ✗ MISSING |
| 4 | sadhana — `sadhana_tasks_fts MATCH` (search.ts:94-99) | `sadhana_tasks_fts` | sadhana_tasks ✓ (S19/S20) | ✗ MISSING |
| 5 | canvas — `canvas_elements_fts MATCH` + the type filter `('note','comment','block')` + `deleted = 0` (search.ts:101-104) | `canvas_elements_fts` | canvas_elements ✓ (v11/M17) | ✗ MISSING |
| 6 | tasks — `dev_tasks_fts MATCH` ⋈ projects (search.ts:114-122) | `dev_tasks_fts` | dev_tasks ✓ (kanban whole set) | ✗ MISSING |
| 7 | vault — a LIKE scan on `vault_notes` (title/content, `ESCAPE '\'`, substring semantics — NOT FTS) ⋈ `note_folders` + the 64-char snippetOf window (search.ts:131-158) | `vault_notes` + `note_folders` | both ✓ (S23) | n/a — plain SQL, no schema work |

Plus the shared envelope: `searchSchema` (`q` 1-200, else 400 invalid_input), the exact-phrase
MATCH grammar (`"q"` with inner quotes doubled), `requireAuth`, and the htmx branch
(search.ts:163-172: a project-list fragment — the legacy web surface; NO island page drives it,
so under the S15 law it stays gateway even after the JSON arm owns). The JSON body is pure data
— zero localized strings — so the arm needs NO me-cache (unlike the fragment arms; the palette
renders every label client-side).

### 1.2 The palette's own degrade (command-palette.js:299-332)

`refresh(q)` fetches the JSON arm; on ANY failure the `.catch { /* search is best-effort */ }`
leaves the seven groups empty and the palette renders only the fuzzy-scored ACTIONS. Row 505's
record: "OFFLINE the palette answers its own honest best-effort empty groups — never fabricated
— the probe pins both directions". After the flip this catch stays as the COLD-mirror honesty
(the G8 passthrough decline → the gateway unreachable → the same empty groups), so the CLIENT
owes zero changes — the arm owns or declines; the palette's shape is already correct for both
worlds.

### 1.3 The dashboard fragment's three narrated degradations — the honest re-read

`dashboard_fragment.go`'s head comment lists three; the code tells a different story today:

| The narrated degrade (file head) | The code's truth at `a078bf4` | The verdict |
|---|---|---|
| "solvedThisWeek answers 0 (hurdles unmirrored)" (dashboard_fragment.go:14) | `dashboard_render.go:279-288`: "the M16 FLIP (the M7 record's honest 0)" — `solvedHurdlesThisWeek` computes the REAL 7-day count over the mirror v10; the JSON arm flipped the same round (`dashboard.go:387`) | CLOSED at M16 — the file-head comments (dashboard_fragment.go:14, dashboard_render.go:26, dashboard_render_todo.go:319, dashboard.go:15-20) are STALE: comment debt only |
| "the P-signal backlog/hurdles arms answer 0 (backlog_docs unmirrored)" (dashboard_fragment.go:16, the dev_tasks bugs/ideas arms real at :95-116) | TRUE in code — but it is WEB PARITY, not a degrade: the web's own fragment renders only the bug bubble (the S115 signal retirement — RECON §38.1: "the fragment renders NO backlog/hurdles data at all… the sigBl/sigH rows are fetched-then-unrendered, and their own .catch arms answer [] on a server without the tables — the same shape the local arm's omission takes") | NOT A GAP — the recorded §38.1 shape; the comment should SAY so (web parity, not unmirrored-honesty) |
| "the section order/visibility reads the DEFAULT… the users-row dash_show_*/dash_order prefs do not travel through the sync scopes" (dashboard_fragment.go:18-21, :126-128) | TRUE — and genuinely remaining: `users` is never served (the registry law); the delta carries exactly ONE users-row value (`sadhana_quadrant_order` via the `sync_state_markers` pseudo-collection, schema.go:246-251); the D-06 settings audit already recorded "dash_show_*/dash_order are carried by NO cache" (2026-12-15-settings-family-audit.md:66) | THE REAL FORK — see §4 |

### 1.4 The projects-signals degrade note on row 7 — the register's stale cell

Row 7's "What it does" still reads "the backlog/hurdles signals degrade honestly (decision
137's answer, the same zeros the web itself answers on a store without the tables)" — written
at M11 (2026-12-12), BEFORE the M16 round. The code's truth: `projects_render.go:48-51` —
"the M16 FLIP (decision 145's recorded revisit, 'the zeros then close'): the dev_tasks
bugs/ideas arms verbatim + the backlog_docs + hurdles arms REAL since the v10 mirror (the
web's own batched arms' exact queries)" — `loadProjectSignalsLocal` answers the real backlog
count/latest + the real open-hurdles count; `loadProjectProgressLocal:144-147` answers the
hurdles ratio ("the M11-era honest zero closes"). The M16 note in PARITY even records the flip
("THE THREE DEGRADED CONSUMERS FLIP … the projects fragment's signals strip + progress bar")
— but row 7's own Mode-adjacent cell + row 423's M11 amendment text were never touched (the
M16 round amended rows 5/20/205/206-adjacent; the page-row cell edit slipped). The row owes an
AMENDMENT (the cells carry the M16 truth + this round's flips), not code.

## §2 The data verdict — what owning GET /api/search actually requires

Every base table the route spans is ALREADY in the mirror (§1.1's table — the Tier-3/4 ladder
closed them all: projects S15, quick_notes S22, backlog_docs v10, sadhana_tasks S19, canvas
v11, dev_tasks S15, vault_notes + note_folders S23). What is missing is exactly the FTS layer:

1. **Five virtual tables + their trigger trios** — `quick_notes_fts`, `backlog_docs_fts`,
   `sadhana_tasks_fts`, `canvas_elements_fts`, `dev_tasks_fts` — the M5 recipe verbatim
   (schema_v8.go's own law: external-content vtable, `content='<base>'`, the server's own DDL
   from its migrations, the ai/ad/au triggers, and the migration-final `'rebuild'` so a warm
   v14 mirror backfills in the same transaction). The engine is the same on both sides
   (modernc.org/sqlite — the M5 record's own point: "the same engine the server's D1/localnode
   runs… never a looser local re-invention"); the driver already carries projects_fts since
   v8. **A mirror v15 migration — additive only** (five vtables + fifteen triggers + rebuilds,
   nothing else; the §14.3 recipe).
2. **The writer paths keep the index current for free** — the M5 record's own list: the delta
   pull's upserts (au) + tombstone deletes (ad), the local write cores' create/patch/delete
   (ai/au/ad), the whole-set seams. The five tables' local write cores already exist
   (write_quicknotes.go, write_detail_family.go [backlog_docs + hurdles], write_sadhana.go,
   write_canvas.go, write_devtask.go) — the triggers ride once the vtables exist. The audit
   verified each base table has a local write core at `a078bf4`.
3. **The localapi arm** — `search.go` (the S15 registry shape): claims
   `GET /api/search` + the JSON shape on a warm mirror; answers the seven groups with the
   server's own SQL verbatim (the §1.1 table's queries — phrase MATCH, snippet windows, the
   vault LIKE ESCAPE, the orderings, the LIMIT 20s, the joins' rule-1 filters); the
   `searchSchema` validation (the same 400 invalid_input); the ETag law; NO me-cache needed
   (pure-data JSON). The arm DECLINES the htmx shape (the S15 law: no bundled page drives it —
   the gateway keeps the legacy fragment) and declines the cold mirror (the G8 passthrough —
   the palette's best-effort catch owns that surface honestly).
4. **Zero sync-wire changes** — GET /api/search is read-only at the pin (verified: no POST/
   PATCH/DELETE on the route; zero writes to re-serve; no tombstones, no S14 sync-engine bump,
   no scope extension, no battery owed on the sync side).

## §3 The mutation map

| Surface | Owed by the (a) round | Law |
|---|---|---|
| `internal/store/schema_v15.go` (new) + the v14→v15 migration | the five FTS vtables + triggers + rebuilds | the M5/v8 recipe, additive-only |
| `internal/localapi/search.go` (new) + the registry line | the seven-group JSON arm; declines the htmx shape + cold mirrors | the S15 registry + G8 laws |
| `internal/localapi/difftest_search_test.go` (new) | `TestM26DifferentialSearch` — the seven groups ×2 consecutive vs the real localnode at SYNC_REF (phrase hits, snippet windows, LIKE escapes + wildcards, the empty world, the ordering, the rule-1 joins) | the differential law |
| The M25d probe's palette check | gains the OFFLINE pair: the kill → the palette's search still answers the fixture truth through the router (Lane B) | the F-7 atomicity (the probe change rides the arm's commit) |
| `docs/desktop/PARITY.md` | row 505 flips ONLINE→OFFLINE + row 5's note + **row 7's stale cell amended to the M16 truth** + the counts line (OFFLINE 172→173 · ONLINE 45→44, re-tallied by script) + the M26 note | the M22b seed law: `scripts/parity-gen.mjs:116`'s row mirrors the flip; the register is NEVER wholesale-regenerated |
| The four stale file-head comments (dashboard_fragment.go:14-16, dashboard_render.go:26, dashboard_render_todo.go:319, dashboard.go:15-20) | the honest re-write: solvedThisWeek = the M16 flip; the P-signals = the §38.1 web-parity shape | the honest-records law |
| The release v0.1.101-desktop | through the merge law at the fully-green checklist | §9's law |

## §4 The fork the audit carries to the owner (the ONE open question)

**The dashboard section order/visibility (`users.dash_show_*` + `dash_order`).** The offline
fragment renders the DEFAULT set (todo, projects, notebook, activity) in the DEFAULT order.
The web reads the user's own arrangement from the users row. The users row never travels
through the delta (the registry law: `users` is never served; the one users-row value that
travels is `sadhana_quadrant_order` via `sync_state_markers`, SYNC.md §5). Options:

- **(A) Keep the recorded degrade** — the register's current stance; the web's own Settings
  page owns the arrangement online; the offline fragment honestly renders the default. Zero
  code. The row's note already says so.
- **(B) Extend the web's `sync_state_markers` pseudo-collection** (web-first: a new marker
  family or widening the existing one to carry the five prefs) + the pull-side whole-set
  replace + the fragment reads the served order + the differential battery. A real web round
  (the S05/S19 stamping-class ritual: migration? none needed — the marker row is additive
  JSON; but the serve-side change + the re-pin + the desktop consumption half are owed).

This audit does NOT choose: (a)'s spec carries the search round as its buildable core; the
prefs question rides as the owner's fork (AGENTS.md §1's format), answerable at the M27 open
without blocking the search work.

## §5 What this audit checked, and how

- `git diff 7f6e8fe3 6fede563 -- public/ src/` — EMPTY (the pin == main's code bytes; no
  re-pin, no web session owed for (a)'s core).
- The route read in full at the pin (`src/routes/search.ts:1-172`): the seven groups' SQL, the
  searchSchema, the htmx branch, the changelogs_fts removal note (P2.5 — the table is dead
  server-side; nothing to mirror).
- The consumer grep across `public/js` + `public/partials` + inline page scripts at the pin:
  `command-palette.js:316` is the ONLY `/api/search` caller; zero `hx-*` references.
- The mirror walked at `a078bf4`: `schema_v8.go` (the projects_fts recipe + the M5 law),
  schema.go's mirror-table index (:224-247 — the users-row law), the five base tables' write
  cores exist; `projects_render.go`'s M16 flip read in full (loadProjectSignalsLocal +
  loadProjectProgressLocal — the backlog/hurdles arms REAL); `dashboard_render.go:279-288` +
  `dashboard.go:387` (the solvedThisWeek flip) read in full.
- PARITY's rows re-read: 5, 7, 248/250 (the page rows), 423 (GET /api/projects), 505
  (GET /api/search), the M9/M11/M16/M25c/M25d notes + the counts line at :18 + the 45-breakdown
  at :662.
- RECON §38.1 (the S115 signal retirement + the search coupling's original record), §43 (the
  M11 embeds + decision 145's deferral), the M16 note (the three flipped consumers).
- The 143-class inventory: probe-online.mjs's current stage list at `a078bf4` (the M25d
  settlement — the palette arm lives on probe-notificationspage; probe-online:search retired at
  M25d), desktop.yml's probe lane lines (:998-1016) + the lane budget note.
- What this audit did NOT run: no probes, no batteries, no gates — this is the ritual session
  (the owner's standing order: spec and plan only; the standing teeth run at the M27 build's
  every step, and the ritual's own teeth list rides the spec's §0).
