> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — The dashboard/projects search arm offline + the degraded-notes close-out (the M26 order part (a); the build lands in M27)

**Goal.** The dashboard + projects interaction-layer surfaces' last real gateway data lane —
`GET /api/search`, the command palette's 7-group search arm (PARITY row 505, the register's
only remaining ONLINE row in the two pages' whole family) — flips ONLINE→OFFLINE at Lane B
over a mirror-v15 FTS family: the five missing virtual tables land by the M5/v8 recipe, the
localapi arm answers the server's own seven-group SQL byte-exact (the differential battery ×2
vs the real localnode), the palette keeps its already-correct best-effort catch for cold
mirrors, and the register's two stale degrade notes (row 7's signals cell; the four
dashboard-family file-head comments) are amended to the truths the M16 round already shipped.
The one genuinely-remaining degrade — the dashboard section prefs (§4 of the audit) — rides as
the owner's open fork, NOT in this build. The round ends with the v0.1.101-desktop release
through the merge law.

**The audit:** `docs/audits/2026-12-17-dashboard-projects-audit.md` (the four-way truth split:
the search row; the stale row-7 cell; the stale comments; the prefs fork).

## §0 The standing teeth (run at every step of the build, never weakened)

gofmt = the 34 legacy files exactly (NEVER `gofmt -w` a legacy-list file; the tab-vs-space law
— patch Go files through byte-exact scripts) · `go vet` linux + windows EXIT=0 ·
`go test -race ./...` EXIT=0 (16 packages, 0 `--- SKIP:` lines — decision 108) · the island
gate `node scripts/sync-island.mjs --check` OK (125 files @ `7f6e8fe3` — unchanged this
round: NO re-pin, the pin-vs-main diff is empty) · the staged-diff secrets scan zero hits ·
the D-165 yaml parse-check before any workflow-file push (this round does not expect to touch
desktop.yml's job skeleton — only if a lane line moves; if it does: same-commit atomicity).

## §1 Scope — IN

1. **THE MIRROR v15 FTS FAMILY** (`internal/store/schema_v15.go`, new): the five virtual
   tables by the M5/v8 recipe VERBATIM — `quick_notes_fts`, `backlog_docs_fts`,
   `sadhana_tasks_fts`, `canvas_elements_fts`, `dev_tasks_fts` — each an external-content
   vtable (`content='<base>'`, the server migration's own DDL + column sets, the ai/ad/au
   trigger trios from the server's migrations verbatim) + the migration-final `'rebuild'`
   command so a warm v14 mirror backfills inside the same transaction. Additive only: five
   vtables + fifteen triggers + five rebuilds, nothing else. The store's
   `applied versions` assertion grows to 15 (the v5_test ladder-growth precedent — the same
   test's own list gains the v15 line, same commit).
2. **THE LOCALAPI ARM** (`internal/localapi/search.go`, new + the registry line): claims
   `GET /api/search` on a warm mirror, JSON shape only. The seven groups answered with the
   server's own SQL at the pin (the audit §1.1 table): the phrase MATCH grammar
   (`"q"` + inner-quote doubling), the snippet() windows (notes' 12-token; the vault's 64-char
   snippetOf), the vault LIKE + `ESCAPE '\'` + the wildcard escaping, the orderings
   (updated_at/created_at DESC), the LIMIT 20s, the rule-1 joins (backlog/tasks via
   projects; the soft-delete + archived filters). The `searchSchema` twin (empty/absent `q`
   or `q` > 200 → the same 400 invalid_input body). The ETag law. NO me-cache needed (the
   JSON body is pure data — verified in the audit). The arm DECLINES: the htmx shape (the S15
   law — no bundled page drives it; the gateway keeps the legacy fragment) and the cold
   mirror (the G8 passthrough — the palette's best-effort catch owns that surface).
3. **THE DIFFERENTIAL BATTERY** (`internal/localapi/difftest_search_test.go`, new):
   `TestM26DifferentialSearch` — the seven groups' arms ×2 consecutive vs the real localnode
   at SYNC_REF, both the empty world and the seeded world: the phrase hit (a two-word phrase
   finds the phrase, not the fuzzy variants), the per-group hit + miss, the notes' snippet
   window bytes, the vault's substring + escaped-wildcard arms (`%`/`_` in the query must not
   match everything), the ordering within a group, the rule-1 isolation (another user's row
   never leaks through any join), the 400 arms (empty q, 201-char q), and the JSON envelope's
   key set (`{projects, notes, backlog, sadhana, canvas, tasks, vault}` — exact key order).
4. **THE PROBE'S OFFLINE PAIR** (the F-7 atomicity — the probe change rides the arm's
   commit): `scripts/probe-notificationspage.mjs`'s palette check (the M25d settlement's
   owner of the search arm) gains the OFFLINE side: after the harness's offline kill, the
   palette's search STILL answers the fixture truth through the router (Lane B: the warm
   mirror's FTS family) — the online pair's assert re-pointed from "through the router,
   online" to "through the router — both worlds, the same bytes". The m25d harness reuses
   unchanged; the lane line's budget note re-verified (the probe adds no new lane).
5. **THE PARITY FLIPS + THE STALE-CELL AMENDMENTS** (`docs/desktop/PARITY.md`):
   - Row 505 flips ONLINE→OFFLINE (localapi · search; the citations grow diff:m26 +
     the probe's palette pair); the counts line moves **OFFLINE 172→173 · ONLINE 45→44**
     (re-tallied by script over the table; the move-history sentence gains the M26 clause —
     the first dashboard-family endpoint flip since M25c).
   - Row 5's "What it does" cell: "global search is the one honest online arm" → the M26
     truth (the search arm owns at Lane B over the mirror v15; the palette's best-effort
     catch keeps the cold-mirror honesty).
   - **Row 7's STALE CELL**: "the backlog/hurdles signals degrade honestly (decision 137's
     answer…)" → the M16 truth (the signals strip + the progress bar answer REAL over the
     mirror v10 since M16 — decision 145's recorded revisit; the cell carries the correction
     with its date + its law, the honest-amendment style of the M22b/M25c rows).
   - Row 423's amendment trail gains the same M16-truth sentence (the row's M11 amendment
     still narrates the zeros as current).
   - `scripts/parity-gen.mjs:116`'s seed line mirrors the flip (the M22b law: the register is
     NEVER wholesale-regenerated; the rows are curated).
6. **THE STALE COMMENT CLEANUP** (the four dashboard-family file heads —
   `dashboard_fragment.go:14-16`, `dashboard_render.go:26`, `dashboard_render_todo.go:319`,
   `dashboard.go:15-20`): the honest re-write — solvedThisWeek = the M16 flip (real since
   v10); the P-signal zeros = the §38.1 WEB-PARITY shape (the S115 retirement: the web itself
   renders only the bug bubble; fetched-then-unrendered), never "unmirrored". Byte-exact
   comment edits only — zero code changes in these files.
7. **THE RECORDS TAIL + THE RELEASE** (the M25d template): the RECON §62 build record + the
   PROGRESS M27 row + the worklog + the NEXT-SESSION-PROMPT · the v0.1.101-desktop release
   through the merge law at the fully-green checklist (CI green ×2 at the pushed head → the
   --no-ff merge with BOTH versions [island @ 7f6e8fe3 / web v0.4.1.78] → the autorelease's
   bump + the annotated tag → the tag lane ALL SIX green → every asset's digest re-checked
   against the release API's own → both workers re-probed {ok, schema 78}).

## §2 Scope — OUT (recorded, never silent)

- **The dashboard section prefs** (`users.dash_show_*`/`dash_order`) — the audit §4's fork:
  the recorded degrade stands until the owner answers (keep vs the web-first
  `sync_state_markers` extension). NOT this build.
- **The htmx branch of /api/search** — no bundled page drives it; the S15 law keeps it
  gateway.
- **Any web-repo change** — the pin-vs-main diff is empty (verified in the audit); NO re-pin,
  no web session, the web-first law not triggered.
- **The palette's client code** — zero changes owed (the audit §1.2: the best-effort catch is
  already the correct cold-mirror shape).
- **changelogs_fts** — dead server-side (the P2.5 removal); nothing to mirror.
- **The projects page's signals/progress code** — already REAL since M16 (the audit §1.4);
  this round amends RECORDS ONLY.

## §3 Done-criteria (the checklist, closed one by one)

- [ ] The store test's applied-versions list reads 15 and the v14→v15 upgrade test backfills
      a warm mirror's five FTS tables (the `'rebuild'` arm) — ×2 green.
- [ ] `TestM26DifferentialSearch` green ×2 consecutive against the real localnode at
      SYNC_REF — all seven groups + the 400 arms + the isolation arms, 0 SKIP.
- [ ] The localapi arm declines the htmx shape + the cold mirror (the registry's own test
      arms assert BOTH declines).
- [ ] probe-notificationspage green ×2 with the offline search pair (19 checks + the gained
      pair — the count moves, the checklist line updated); the palette's ONLINE pair
      re-verified after the flip (the same fixture bytes through Lane B).
- [ ] The island gate --check OK ×2 (125 files @ 7f6e8fe3 — unchanged).
- [ ] PARITY: row 505 flipped + rows 5/7/423's cells amended + the counts re-tallied by
      script = OFFLINE 173 · ONLINE 44 + the seed line moved + the M26 note.
- [ ] The four stale file-head comments re-written (byte-exact comment edits; zero code).
- [ ] The standing teeth green at every step (§0's list).
- [ ] The v0.1.101-desktop release published through the merge law; every asset digest
      re-checked MATCH; both workers {ok, schema 78} re-probed at the close.
- [ ] The records tail (RECON §62 + PROGRESS M27 + worklog + NEXT-SESSION-PROMPT) complete.

## §4 The build session's own slicing (M27 — one session, the commit order)

1. The mirror v15 migration + the store's version-ladder test (the M5 shape) — commit, teeth,
   push.
2. The localapi arm + the registry line + the battery (the F-7 atomicity: the arm + its
   battery in the SAME commit) — commit, teeth, push.
3. The probe's offline pair + the palette re-point (same commit as any lane-line touch if
   one is needed) — commit, teeth, push.
4. The PARITY flips + the stale-cell amendments + the seed + the comment cleanup — commit,
   teeth, push.
5. The release through the merge law + the records tail.

## §5 The owner's open fork (answer at the M27 open; does not block §1)

**The dashboard section order/visibility** — (A) keep the recorded offline degrade (the
default set; zero code; the web's Settings page owns the arrangement online) — RECOMMENDED:
the prefs are a personal arrangement made once, the offline default renders the same four
sections, and the web-first marker extension is a real web round for a cosmetic delta · or
(B) the web-first `sync_state_markers` extension (the five prefs travel; the fragment reads
the served order; a named web round + the re-pin + the desktop consumption half). The answer
lands as the next decision number (D-172 if the (b) fork takes D-171; else D-171).
