> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Audit 2026-12-19 — THE DASHBOARD QUICK-NOTES' INLINE EDIT + RECOLOR (the M32 close's freshest fork, opened as the M33 ritual)

The M32/S4 close carried one fork to the owner (RECON §65, the item-9d decode):
the dashboard quick-notes' compact card has NO edit affordance and NO recolor
dots by the web's own S179 design, while the owner's four named colors ARE the
quick-notes' own NOTE_COLORS family. The owner's call at this session's open:
open that fork as a round (Candidate 1) through the full M25 ritual. This
audit is the ritual's first half — what the real code says, on the web at the
pin 49e8a366 (= v0.4.1.80, the island pin; main a0840405 is docs-only on top —
the src/+public/ diff vs the pin verified EMPTY at this session's open) and on
the desktop at full-port 809ddc8 (main carries the v0.1.102-desktop release).
The spec (docs/specs/quicknotes-edit-recolor-m33.md) carries the plan + the
session slicing; this file carries the facts. The owner's three answers at the
ritual's ask are recorded in the spec's DECISIONS section (D-177…D-179).

## 1. The color family — the owner's four ARE the quick-notes' own (re-confirmed)

- `NOTE_COLORS = ['yellow','green','pink','blue']`, stored BY NAME;
  `NOTE_COLOR_HEX` = #FFF59D / #BBF7D0 / #FBCFE8 / #BFDBFE
  (src/routes/quicknotes-helpers.ts:32-40). The owner's four named colors from
  the M28 round are exactly this family — the M32 decode, re-verified at the
  pin. The card paints it inline (`--note-color`, noteCard :243 + dashNoteCard
  :306).
- **The recolor API already exists**: `PATCH /api/notes/:id` accepts
  `{color}` (patchNoteSchema :59 → patchStickyCore; quicknotes.ts:210-227).
  The htmx response re-renders the widget through `widget()`
  (quicknotes.ts:73-74), which reads `?dashboard=1` off the query to pick the
  compact face — **the two-faces law**: every htmx/fetch request the compact
  face makes must carry the flag or the swap renders the FULL notebook into
  the compact `#notebook` (app.js:1349-1360 `notesWidgetUrl()` is the client
  side of the same law; the composer's own `hx-post` carries it from the
  markup, quicknotes-helpers.ts:406).
- `colorPickerHtml(n, lang)` (:118-130) renders the four hover-revealed dots
  with baked htmx attrs (`hx-patch="/api/notes/ID"` + `hx-target="#notebook"`
  + `hx-swap="morph"`) — mounted ONLY on the full card (noteCard :272 + :287).
  The baked shape carries NO dashboard flag and NO composer-mode echo; a
  compact-card mount of this exact shape would regress the compact face on
  every recolor (the response renders the full widget). The compact face's
  dots must ride the delegated fetch path (the doneBtn/move/delete shape:
  `fetch PATCH → notesWidgetUrl() re-GET`, app.js:1400-1416) — the mode+face
  echo is live client state the baked attrs cannot carry.

## 2. The compact card is the ONLY live card face (the dormant-family decode)

- `notebookHtml(dashboard=true)` (quicknotes-helpers.ts:383-423) renders the
  compact widget: composer + the 5 most recent compact cards
  (`dashNoteCard` :304-345) + "View all (N)". dashboard.ts:644 mounts it in
  the dashboard fragment; `GET /api/notes` (htmx) re-renders either face by
  the flag (quicknotes.ts:87-94).
- **The full-card face (`noteCard` :240-297 — the inline textarea, the title
  input, colorPickerHtml, the ⋯ menu, itemsHtml's toggles) is mounted by NO
  page at the pin.** Verified: zero `public/*.html` references `/api/notes`;
  `#notebook` exists only as the dashboard's `.notebook-dash-wrap` (app.js's
  own refs); whiteboard.html is the FABRIC sheet since the M17b-era swap
  (`#nb-page`, whiteboard.js — canvas.js:3188-3201 only CREATES notes
  "so it shows on the dashboard"). This is the handoff's own decode, now
  byte-verified: the color dots + the inline editors are the full-card family
  **no page mounts since the whiteboard became the fabric sheet**.
- Consequence for the round: this is not "bring the whiteboard's affordances
  over" — the compact card IS the only live surface, and the affordances must
  be built ON it. The full-card markup is the pattern source, nothing more.

## 3. The edit affordances' honest state on the compact card (the gaps)

- **The reader-modal hop is half-wired on the dashboard.** A long note's
  click opens the reader (the clamp gate, app.js:4122-4130) and the body
  renders (from `.note-render`), but:
  - the reader's **Edit button is a silent no-op**: it calls
    `enterNoteEdit(card)` (app.js:3804-3808), which adds a class and focuses
    `card.querySelector('.note-text')` (:3836-3840) — the compact card has NO
    `.note-text`, so nothing happens (the M32 probe pinned the button's
    PRESENCE, not its function — RECON §65's honest shape);
  - **Copy-as-Markdown copies an empty string**: the raw source reads
    `.note-text` (notes) or `.note-title`/`.hurdle` (lists) — app.js:3850-3862
    — none exist on the compact card.
- **A short note's click is the same silent no-op** (the split at
  app.js:4127: clamped → reader, short → `enterNoteEdit` → nothing on the
  compact card).
- **The modal editor (`openNoteEditor`, app.js:4095-4116) reads `.note-text`/
  `.note-title` too** — pointed at a compact card it would open EMPTY.
- **The modal editor's list-kind save is a data-loss class**: `patchNoteSchema
  .content` accepts `''` (quicknotes-helpers.ts:56) and `patchStickyCore`
  stores list content verbatim (quicknotes-cores.ts:103-105) — a modal save
  with no content source would WIPE the list's items JSON. The class is
  latent on the dormant full-card face as well (its ⋯ "Edit in modal" on a
  list card has no `.note-text` either). The round's edit twin MUST guard
  this (the save never patches `content` unless a real content source
  existed) — the guard is the twin's own safety, in scope.
- **A quick-note LIST's items are read-only on the whole web UI at the pin**:
  the toggles/add/remove ride the dormant full-card face; the compact list
  card renders 2 read-only items + a count and its "Open the notebook" link
  hops to the FABRIC sheet (:338) — a page that cannot edit quick-note lists.
  The only live list mutations: create, move, delete, recolor, restore.
- **The archive rows carry the raw-text precedent**: `data-raw` on every row
  (archiveHtml :185, esc'd) is what the reader's copy consumes from the
  archive dialog. The compact card growing the SAME one carrier
  (note: the raw markdown; list: the title + `- [x] item` lines — the exact
  grammar the reader's copy builds, app.js:3852-3858) serves BOTH the
  reader's copy source AND the modal editor's content field. One carrier,
  two consumers, one grammar.

## 4. The 0040 flag gap (the register's named future web fix — this round's D-178=A)

PARITY row 13's recorded declined arms: the widget's DETACH
(quicknotes-helpers.ts:354) + the attach-picker's option buttons
(quicknotes.ts:248) post UNFLAGGED `hx-patch` calls — the web's own 0040 gap
("those two call sites never grew the dashboard echo"). A request shape
cannot tell the two faces apart, so the desktop keeps them Lane C (online
they answer the live server — the server re-renders the FULL notebook into
the compact `#notebook`, the web's own live behavior; offline they honestly
fail — quicknotes_widget.go:22-34 records the whole class). The owner's
answer D-178=A closes the gap in this round: both call sites grow the
dashboard echo (+ the mode echo where the face needs it), and the desktop's
arms flip to Lane B at the re-pin.

## 5. The desktop state — the consumption is pre-wired end to end

- **The island**: frontend/dist byte-carries dashboard.html + app.js v223 +
  quicknotes.css v51 (the 126-file island @ 49e8a366; the gate `--check` OK
  at this session's open). dist is GENERATED — the desktop consumes the web
  bytes through the re-pin (sync-island.mjs at the new web ref; any seam op
  whose find-string anchors inside the changed regions is re-recorded — the
  sync's loud failure catches stale anchors, the M31 missed-carrier lesson).
- **The Go twin**: internal/localapi/quicknotes_widget_render.go
  (`notebookDashHTML` + `qnDashNoteCard`) is the byte-exact port of
  notebookHtml's dashboard branch + dashNoteCard. ANY markup change on the
  compact card (the pencil, the dots, the data-raw carrier) lands in the Go
  twin ATOMICALLY with the re-pin (the D-170 lane law);
  TestM11DifferentialDashboardFragment re-points (the byte-exact contract).
- **The offline write path already exists for every arm this round adds**:
  - the outbox verb `quick_note.patch` → `PATCH /api/notes/:id`
    (internal/sync/outbox.go:321-322);
  - the offline JSON write `serveQnPatch` with `parseQnPatch` accepting the
    color enum + title + content (quicknotes_write.go:109, :244-285);
  - **the dashboard-flagged htmx arm is OWNED**: `serveNotebookWidgetPatch`
    (quicknotes_widget.go:53-75, :204+) — the gate is HX-Request +
    `?dashboard=1` + warm mirror; it patches through the store, queues the
    op, and re-renders the COMPACT widget (decision 141's shape). If the
    web's new affordances carry the flag (they must, per §1), the desktop
    gets offline edit + recolor through the re-pin with ZERO new engine
    code.
- **The probe**: probe-dashboard's 3b arms (25→28 checks at M32) pin the
  designed state — the compact card paints its four-family color + the long
  note's reader opens with the Edit affordance PRESENT. The build session
  re-points those arms to the new truth (the affordances FUNCTIONAL) and
  grows the recolor + modal-edit + raw-copy arms (the F-7 law: the probe
  re-points land in the same commit as the re-pin).

## 6. The carriers + the test landscape (what the web build touches)

- **The byte surface (web S1)**: quicknotes-helpers.ts (dashNoteCard's acts
  cluster + the data-raw carrier + the compact dots; the 0040 detach site) ·
  quicknotes.ts (the 0040 attach-picker site) · app.js v223→v224 (the
  delegated recolor + the reader's raw source + the modal's compact wiring +
  the list-aware save + the empty-content guard) · quicknotes.css v51→v52
  (the compact dots/pencil shapes — the sheet already ships on
  dashboard.html) · dashboard.html's re-bumped tags · sw.js precache (the
  budget 2404 KB, measured 2398 — an additive change rides within, else the
  written-reason raise per the gate's law) · package.json 0.4.1.80→0.4.1.81.
  The dots' + pencil's labels are server-rendered trL pairs (the Go twin
  carries the same pairs); ZERO new i18n.js keys owed unless app.js grows a
  client string (the modal's existing keys cover it).
- **No absence pins break**: the battery pins are behavioral — S180's inline
  color/stamp/cap/view-all (quicknotes.test.ts:796-834), the section shape
  (dashboard.test.ts:337), the e2e counts (qn-archive's 5 compact cards) —
  all additive-safe. The round ADDS battery arms (the dots render + the
  delegated PATCH + the face-preserved re-render + the modal round-trip +
  the raw-copy + the list grammar + the 0040 flag echo).
- **The web teeth** (the M28 S1/S2 list): tsc · eslint · vitest · prod
  build · portability · fn-shape · boundaries · i18n parity ·
  check-cache-bust/dist-wiring · the e2e lanes that touch the notebook
  family re-pinned if their anchors move.

## 7. The standing teeth this round must hold (carried into the spec)

gofmt = the 34 legacy files exactly (never `-w` a legacy file) · the
tab-vs-space law for Go files (byte-exact scripts, never the Edit tool's
space drift) · vet linux + GOOS=windows · `go test -race ./...` with the
`'--- SKIP:'` grep (decision 108) · the island gate `--check` at the pin
(the pin moves ONLY with the S2 re-pin, ATOMIC with the Go twin per D-170) ·
the staged-diff secrets scan before every commit · the D-165 yaml
parse-check before any workflow push · the F-7 atomicity at every lane flip ·
the ×2 consecutive law for every battery/probe against the real localnode at
the pin · NO migration / NO schema bytes / NO wire changes (this round owes
none — the PATCH shapes all exist) · the merge law for the desktop release.

credentials used, not stored
