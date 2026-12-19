> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Audit 2026-12-20 — THE OWNER'S ALL-CANDIDATES ORDER (the M35 close's six recorded candidates, all ordered; the M36 ritual)

The M35 close left the next round to the owner's own call (RECON §67). The
owner's call at this session's open: **do all of the candidates** — the five
buildable ones (the sixth, "anything the owner orders," adds nothing new).
This audit is the ritual's first half: one file carrying the facts for all
five, each verified against the real code and (where possible) live. The spec
(docs/specs/all-candidates-m36.md) carries the plan + the slicing; the
owner's standing answer ("do all") is the ritual's recorded ask-answer
(D-180…D-183 in the spec's DECISIONS section).

The state at the open (verified, never assumed — RECON §61's own law): both
repos re-cloned token-less · Go 1.27.5 at $HOME/.local/go · the web worktree
at the pin 47706ad + bun install + Playwright 1.64.0/chromium-1248 · the
localnode smoke 15/15 · PIN_REF 47706ad / PIN_PACKAGE_VERSION 0.4.1.81
(sync-island.mjs:502-503) · the desktop.yml DT-1 twins all at
47706ad/0.4.1.81 · the island gate `--check` OK (126 files) ·
/releases/latest = v0.1.103-desktop (published 2026-12-19T20:02:24Z) · both
workers {ok, schema 78} (prod hibana.ir + dev hibana.aliassadi.workers.dev).
The CI attempt-2 failure evidence (§3) was pulled live from the Actions API
with the fine-grained PAT (the classic ghp_ token answered 401 Bad
credentials — dead, as the M33 spec's own law recorded).

## 1. THE LIST-COMPOSER'S UNFLAGGED URLS (candidate 1 — the class is WIDER than recorded, proven live)

The recorded candidate named ONE call site: the dashboard composer's + in
list mode APPENDS to the last existing list through
`/api/notes/list/:id?mode=list` (a fresh create only when NO list exists —
the web's own v224 design, quicknotes.ts:282-307), and that URL carries no
dashboard flag, so the htmx answer re-renders the FULL notebook into the
compact `#notebook` (the two-faces law broken on that call site).

**The live audit found THREE unflagged client composer arms, not one.**
Every client-side composer call that bypasses the form's own markup posts
unflagged:

- **the note-mode Enter** (app.js:2104-2111): `htmx.ajax('POST',
  '/api/notes?mode=note', …)` — no flag. **Proven live at the pin** through
  the real localnode + Playwright (the scratch audit
  scripts/scratch-audit-composer.mjs, 2026-12-20): the compact face's
  composer typed `audit note one` + Enter → the POST went to
  `/api/notes?mode=note` → the htmx answer replaced the compact
  `#notebook.notebook-dash-wrap` with the FULL notebook (the face probe read
  `dash:false, radios:3, controls:true` after the swap — the view radios +
  the ⚙ controls of the full face inside the dashboard's compact slot).
  This arm predates the two-faces era and breaks the compact face on the
  MOST common action (type a note, press Enter).
- **the list-mode fresh create** (app.js:2147-2148): `/api/notes?mode=list`
  — no flag (the same line as the append's builder).
- **the list-mode append** (app.js:2147-2148): `/api/notes/list/:id?mode=list`
  — no flag — the M35 probe's recorded live find.

The form's own natural `hx-post="/api/notes?dashboard=1"`
(quicknotes-helpers.ts:454) carries the flag only for the JS-free + button
submit; all three JS arms above intercept and re-issue their own URL. The
server needs ZERO changes: `widget()` reads both the face flag and the mode
echo off the query (quicknotes.ts:73-81) and the list-add handler already
answers through `composerMode(c)` (:306). The fix is one client-side
face-aware URL builder — `notesComposeUrl(base)` mirroring `notesWidgetUrl()`
(app.js:1353-1360) — carried by all three arms. The dormant full-card face
(the pane, §5) keeps the unflagged defaults: the builder's flag rides only
`#notebook.notebook-dash-wrap`, exactly the GET twin's discriminator.

**The desktop's consumption**: after the web fix, the append POST
`/api/notes/list/:id?dashboard=1&mode=list` + HX-Request arrives offline —
`lookupNotebookWidget` (quicknotes_widget.go:52-77) currently owns only
GET/POST `/api/notes` + PATCH `/api/notes/:id` at the flagged gate; the
list-add arm falls through to `serveQnItemAdd`'s JSON arm (quicknotes_write.go:492)
whose `{ok:true}` answer would swap raw JSON into `#notebook`. The round
grows the Lane B arm: `serveNotebookWidgetItemAdd` (the S16 core write +
`qnWidgetRender`'s compact re-render, mirroring serveNotebookWidgetPatch's
shape) + the probe-dashboard's append arm re-pointed to the flagged URL +
the OFFLINE append arm (create → attach → append OFFLINE → the drain
reaching zero).

## 2. THE OVERLAY-VS-CREATE-SCHEMA AUDIT (candidate 2 — one live wedge class found)

The M35 find (a detach folded onto a still-queued create wrote
`project_id:null` into the create payload → `createNoteSchema` rejected it →
the drain 400'd → the queue wedged) was fixed for `quick_note.project_id`
(write_quicknotes.go:584-596 — the null now DELETES the key). The same class
lives wherever a patch folds onto a queued create. The five overlay families
(`grep overlay* internal/store/`), each checked against the WEB's own zod
create schemas at the pin:

| family | the overlay's null/clear arms | the web's create schema | verdict |
|---|---|---|---|
| quick_note (`overlayQuickNoteCreate`) | project_id null → delete (M35) · note_date null → `nil` | project_id `uuid.optional()` · note_date `iso.nullable().optional()` | SAFE (M35 closed it; note_date is nullable-on-create — no wedge) |
| sadhana_task (`overlaySadhanaCreate`, write_sadhana.go:554-613) | fuzzy/due_date/due_time nullish · recurring resolved | `createTaskSchema` (sadhana-helpers.ts:55-79) — deadlinish fields all nullable-on-create, BUT the `.superRefine` rejects **fuzzy+due_date together**, **due_time without due_date**, and recurring without recur_type | **THE LIVE WEDGE — the cross-field class** (below) |
| vault_note (`overlayVnCreate`) | folderId null → `nil` | vault/helpers.ts:24 `folderId: uuid.nullable().optional()` | SAFE (nullable-on-create) |
| note_folder (`overlayVfCreate`) | parentId null → `nil` | vault/helpers.ts:39 `parentId: uuid.nullable().optional()` | SAFE (nullable-on-create) |
| tag (`overlayQueuedCreate`) | only non-empty name/color ride | createTagSchema | SAFE (no nulls written) |

**The sadhana wedge, concretely** — the overlay can produce a create
payload that the server's superRefine REJECTS (the same 400-holds-and-wedges
S16 class, through cross-field refinement instead of a null type):

- (a) a queued create carrying `fuzzy` (a fuzzy-deadline task) + a patch
  setting `due_date` (an exact deadline) — both patches are individually
  valid (the PATCH's own superRefine only sees the patch body) and the web's
  own live PATCH core stores both on the row (tasks.ts:176-190 — the render
  then prefers fuzzy, render.ts:44). The overlaid create carries BOTH →
  `createTaskSchema.superRefine` answers "fuzzy and exact are mutually
  exclusive" → the create 400s at drain → the queue wedges.
- (b) a queued create carrying `due_date`+`due_time` + a patch nulling
  `due_date` — the web's own PATCH core clears `due_time` when `due_date`
  nulls (tasks.ts:186-188: `if (!body.due_date && body.due_time ===
  undefined) { due_time = null }`) — the overlay does NOT mirror that clear
  (write_sadhana.go:568-570 writes `due_date` alone) → the overlaid create
  carries `due_time` without `due_date` → the superRefine answers "exact
  time requires an exact date" → 400 → wedge.

The fix (the create-legality resolution, the overlay's own law: "the create
ships the user's final intent"): the overlay resolves the mutual exclusion
the way the schema demands — when `fuzzy` arrives, `due_date`+`due_time`
leave the payload; when `due_date` arrives, `fuzzy` leaves; when `due_date`
nulls, `due_time` clears with it (the web's own patch-core grammar). The
belt test family: for EVERY overlay family — queued create + the
null/cross-field patch + the drain against the REAL localnode → the create
2xx's + the truth lands (quick_note's arm already exists as the M35
regression; the family extends to all five rows).

## 3. THE FLAKE PAIR'S REAL DIG (candidate 3 — the attempt-2 evidence pulled from the CI API)

Both failures were re-read from the M35 head's attempt-2 run (50528139914,
attempt 2, conclusion failure): the probe job 155912070927 (the whiteboard
drain arm) + the build job 155912071116 (the g1-smoke, 41/42).

**The whiteboard drain arm** (probe-whiteboard.mjs:472-479): the observed
sequence — `OutboxStatus.waiting = 3` (the offline round's queue, PASS) →
the upstream revived → the probe's own SyncNow (the harness's manual round,
m17b_test.go:187: `code=ok uploaded=3 pulled=3` at 19:30:47.24) → the 30s
`OutboxStatus` poll NEVER saw `waiting===0` (FAIL at 19:31:17.41, the check
printing `{}` — the poll's last value is dropped) → the very next check (the
server-board convergence) PASSED (3 elements live on the server). So the
ops shipped, the server has the truth, and the local read never converged to
zero within the window. The check's evidence class: the poll discards its
last snapshot, so the failure cannot name WHICH state it kept reading
(pending? inflight? fresh re-enqueues?).

**The g1-smoke query-hop** (g1-smoke.mjs:870-871): `[FAIL] the query hop
carried its query (signup?id=g1)` — `pageReports.find(… id=g1 …)` found
NOTHING: the id=g1 visit's page report never arrived, while the chain
"completed" (the landing's `complete` report did) and the neighbor checks
passed. The loopback's 302 preserves `RawQuery` deterministically
(loopback.go:233-236 — the S09 Go tests pin the exact Location values), so
the query is not lost by the handoff. The surviving suspect: the DRIVER's
report fetch — `post = (obj) => fetch('/_smoke/report',
{…}).catch(() => {})` (g1-smoke.mjs:145-148) — a lost report is SILENTLY
swallowed; the check then fails with an empty detail and no mechanism
evidence.

**THE SHARED ROOT (the dig's own find)**: BOTH attempts' failure evidence is
GONE. The run's artifact list carries only the LATER passing attempts'
uploads (`g1-smoke-evidence` created 19:51:07 — the passing 19:48 run's;
the failed 19:27 run's upload is not in the list) — the same-named artifact
does not survive the re-run. A failed attempt's evidence NEVER survives,
which is exactly why these two classes have been re-recorded blind for three
rounds. The dig's first fix: per-attempt artifact names (the
`a${{ github.run_attempt }}` suffix on every evidence artifact in
desktop.yml).

The de-margin set (never silenced, each with its evidence): (a) the
per-attempt artifact names above; (b) the drain check prints the LAST
OutboxStatus snapshot it polled + the poll count (the next hit names its
state); (c) the g1 `post()` gains a one-retry belt (the surviving suspect
class gets a direct belt) + the query-hop check prints the full pageReports
list; (d) §4's DropOutbox surface — the engine-side suspect that matches
the drain symptom exactly (rows whose 2xx shipped but whose drop failed
would read `waiting>0` forever while the server holds the truth).

## 4. THE M32 CLOSE'S REMAINDER (candidate 4)

**The DropOutbox silent-error class (the M32 records' next dig's
suspect — now pinned to the code)**: the drain's 2xx arm discards the drop
error — `_ = e.store.DropOutbox(ctx, entry.Seq)` (outbox.go:552, and the
relogin-retry arm :588; the 404/409 arms :626/:633) — then `res.Done++`
counts the op as shipped. A failed drop leaves the row in place: the
outbox reads `waiting>0` while the server already holds the truth (the
exact whiteboard-drain symptom), and the next round replays the op —
idempotent for client-id creates, but the hurdle/backlog creates are
non-idempotent (the server mints its own uuids — outbox.go's own comment),
so a replayed create duplicates. The fix: surface it — a failed drop after
a 2xx counts into the round result (a `DropErrs` counter + `res.LastErr`)
and holds the round (FIFO: nothing behind it may jump the queue); the
sheet + the sync log see the failure; the row replays on the next round and
the retry's drop is the convergence. The 404/409 arms get the same belt.

**The real-WebView2 class**: honestly NOT VERIFIED from this Linux sandbox
— the real Windows app's devtools read needs a Windows host (the M32
close's own recorded shape). The CI arms (the sticky pair's probes + the
g1-smoke chain) keep pinning the behavior in the lane; the class stays
recorded, honestly, for a real-Windows session.

## 5. THE DORMANT FULL-CARD FAMILY (candidate 5 — the revival's facts)

Re-verified at the pin: the full-card family (`noteCard`,
quicknotes-helpers.ts:245-302 — the inline textarea + the title input +
`colorPickerHtml`'s baked-dots + the ⋯ menu's attach widget + the item
toggles/add/remove + the full branch of `notebookHtml` :473-554 with the
view/size radios + the sticky carousel) is mounted by NO page:
whiteboard.html (137 lines) is the toolbar + `#nb-page` fabric canvas +
zero `/api/notes` references; the family's htmx arms (`hx-target="#notebook"`,
unflagged) have no DOM to land in. The family is complete, server-rendered
by the unflagged `GET /api/notes` widget arm, and dormant only for want of a
mount.

The revival's design fork (the owner's call — answered: do all): the
recommended surface is **the whiteboard page's own notebook pane** — a
"Quick notes" section below the fabric sheet on the page that already owns
the Notebook name (the document title "Notebook — Hibana" + `nav.whiteboard`
"Notebook" + the dashboard's own "Go to notebook" link landing there). The
pane mounts the family through the page's own transport: a placeholder
`div` with `hx-get="/api/notes"` + `hx-trigger="load"` + `hx-swap="outerHTML"`
— the answer IS the full `#notebook` section, so every dormant arm (the
inline editors, the item toggles, the ⋯ menu, the full picker, the composer
in full mode, the view/size controls) comes alive on the spot, and the
two-faces law holds verbatim (the pane's `#notebook` is the plain `.notebook`
card — `notesWidgetUrl()`/`notesComposeUrl()` stay unflagged there).

**The desktop's honest treatment**: the pane's calls are the UNFLAGGED
shape — the class quicknotes_widget.go:22-34 records ("a request shape
cannot tell the two faces apart"): ONLINE they ride Lane C to the live
server (the pane works fully online); OFFLINE they honestly fail (the pane
shows the needs-internet state, the whiteboard's own offline grammar) — the
compact dashboard face stays the desktop's offline quick-notes surface.
The island's whiteboard.html strip ops change: htmx RETURNS to the page
(the M17b both-vendors-banned law amends — fabric stays, htmx is the
family's own transport; the sync re-records the op, the vendor file already
ships in the island).

## 6. THE BYTE SURFACES + THE TEST LANDSCAPE (what the web round touches)

- **The web carriers**: app.js v224→v225 (the `notesComposeUrl` builder +
  the three call sites) · whiteboard.html (the pane below the sheet + the
  re-bumped app.js tag) · quicknotes.css v52→v53 IF the pane needs its own
  spacing (the family's own styles already ship in the sheet; the pane adds
  only a section wrapper) · sw.js precache only if the budget moves (no new
  file; the whiteboard page is already in the SHELL list) · package.json
  0.4.1.81→0.4.1.82. NO migration, NO schema bytes, NO wire changes (every
  route + schema shape exists).
- **The battery arms to add**: the three composer URLs carry the flag on
  the compact face (the note-mode Enter + the list fresh-create + the
  append) + the compact face survives all three swaps + the pane mounts the
  full family + the pane's item toggle works (the full-card family's own
  grammar) + the full face's composer stays unflagged.
- **The e2e family**: the whiteboard page's own spec (notebook.spec.ts) —
  the pane below the sheet may move the page's geometry (the M34 s115
  precedent: re-point what moves, honestly); the dashboard's quick-note arms
  re-point to the compact face surviving the Enter/create/append.
- **The desktop round's bytes**: quicknotes_widget.go (the Lane B item-add
  arm) + quicknotes_widget_render.go (IF the web's markup moves — it should
  not: the append fix is URL-only) + the sync-island whiteboard ops + the
  probe arms (probe-dashboard's append + the whiteboard probe's pane arm) +
  write_sadhana.go (the overlay resolution) + the belt family +
  internal/sync/outbox.go (the DropOutbox surface) + scripts (the two
  flakes' evidence belts) + desktop.yml (the per-attempt artifacts).

## 7. THE STANDING TEETH this program must hold (carried into the spec)

gofmt = the 34 legacy files exactly (patch Go files through byte-exact
scripts, never the Edit tool's space drift) · vet linux + GOOS=windows ·
`go test -race ./...` with the `'--- SKIP:'` grep (decision 108) · the
island gate `--check` at the pin (the pin moves ONLY with the atomic
re-pin per D-170, with the Go twin + the probe arms in ONE commit) ·
node --check on touched .mjs · the staged-diff secrets scan · the D-165
yaml parse-check on any touched workflow · the F-7 atomicity at every
lane flip · the ×2 consecutive law for every battery/probe against the
real localnode at the pin · the merge law for the release · ZERO web
bytes outside S1's own web repo session.

credentials used, not stored
