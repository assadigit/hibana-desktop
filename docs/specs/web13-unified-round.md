# THE UNIFIED ROUND — WEB-13 + the desktop twin (the fonts' cull · the size ladder · the paper's bounds · the dashboard settings · the update modal · the drag reorder)

**Status at open:** SPEC'D (this document), ZERO product bytes anywhere. The next
session(s) build it.

**The trigger (the owner's message, 2026-12-30, verbatim):** "I want this changes
in both, I dont mind you do desktop or web first, but they must be identically
done. whether in single session ( next session) or this one. Plan and spec for
them , I will run in the next session." — followed by the thirteen items below,
each quoted in its section. The standing law the owner re-affirmed with the
credentials: "every change we do in hibana web, must be applied to hibana
desktop for a consistent experience."

**The order of execution (the spec's proposal, the owner's own words allow it):
the WEB round first (WEB-13 → v0.4.1.102), then the desktop twin + the
desktop-only items → v0.1.121-desktop.** Both in one session if it fits; two
sessions otherwise (the web half · the twin half) — the split law the owner
already used for the five-round gap and its twin port.

---

## 0. The state at open (verified this session, fresh)

- **The desktop:** `main` @ `0f0faa5` (v0.1.120-desktop RELEASED 2026-12-29;
  the twin port closed the five-round gap — the desktop at byte-parity with the
  web's v0.4.1.101 on the whole Quick Notebook family). `full-port` @ `01e8b63`
  (the records tail, CI all-five-green). The island: **154 files @ 00729f56 /
  v0.4.1.101**. The store: **schema v18** (scratch_papers + link_dumps). The
  sync scopes: **11** (… scratch, linkdump). `docs/desktop/RECON.md` §90–§95 are
  the freshest records; §94 is the twin-port record (the recipe for THIS round's
  desktop half).
- **The web:** `main` @ `0713dcf0` (the WEB-12 records tail; the round head
  `00729f56` = v0.4.1.101, live on hibana.ir, schema 88, migrations
  0081–0088). The next migration is **0089**. The next web version is
  **v0.4.1.102**.
- **The QA credential stays unburned** (invalid_credentials — do not burn
  attempts). The token rotation stays the owner's call.
- **The three owner screenshots ride THIS repo** at
  `docs/assets/web13-owner-shots/` (333-compose-field-font.png ·
  56565656-projects-tasks-breathing.png · floating-paper-editor-padding.png) —
  READ THEM in the build session before the CSS items; the spec session could
  not view them (the attachments arrived as omitted media — the items' grounding
  below comes from the owner's written descriptions + the source).

---

## 1. The item table (the owner's thirteen, mapped)

| # | The ask (the owner's words, compressed) | Surface | Web bytes | Desktop bytes |
|---|---|---|---|---|
| 1 | Scratch paper needs font sizing (only sticky has it) | modal + paper CSS | 0089 pref + CSS + JS | twin |
| 2 | Re-scale the size ladder: Medium=new small, Large=regular, XL=Large, XXL (BOTH paper + sticky) | prefs + CSS + modal | 0089 + CSS + JS | twin |
| 3 | Cull fonts: the 5 legacy Latin + "Handwriting" + Digi Ein-ghaf | every font menu | dicts + files + CSS | twin dicts |
| 4 | THE FONT HEARTATTACK (desktop bug: fonts reset to tahoma/arial until restart) | desktop only | — | diagnosis + fix |
| 5 | The compose field must NOT take the chosen font (paper only) | quicknotes.css | CSS only | island rides |
| 6 | The paper is BOUNDED: no scroll, max text = the max area | scratchpaper.js + CSS | JS + CSS | island rides |
| 7 | Kill the optgroup headings ("Handwriting (pack)") — bare names | modal HTML | HTML | twin |
| 8 | Paper border: thinner, slightly stronger color | scratchpaper.css | CSS only | island rides |
| 9 | Projects tasks bottom breathing ("borders need breathing space") | projects CSS | CSS only | island rides |
| 10 | Older versions get a modal: notify + one-click download + replace | desktop only | — | main.go + island template |
| 11 | Sticky notes: drag to reorder (left/right) on the dashboard | notes DnD | JS (endpoint exists) | reorder route twin |
| 12 | Dashboard settings tab: EVERY module + submodule toggle + drag-order | settings page + prefs | 0089 + HTML/JS | twin |
| 13 | The paper editor's left/right padding (floating.png) | scratchpaper.css | CSS only | island rides |

Two laws ride the whole round: **the shared-feature law** (identical bytes
wherever both sides exist) and **the island law** (the island is EMITTED by
`scripts/sync-island.mjs`, never hand-edited; CSS/JS changes land in the web
repo, then the re-pin carries them).

---

## 2. THE FONT FAMILY (items 1, 2, 3, 5, 7)

### 2.1 The paper's own size (item 1) + the ladder re-scale (item 2)

**The current truth (verified):** the sticky ladder is THREE rungs —
`sticky_font_size: 's' | 'm' | 'l'` (migration 0084) — with the CSS at
`public/css/quicknotes.css:2410-2416` (the whiteboard face's `nv-sticky`
radios at 257–261: 1.05/1.2/1.4rem; the attr-driven arms: **s = 0.86em, m =
inherited 1em, l = 1.18em** — plus the list-items arms 0.92/1.12em). The
paper has NO size pref at all: `scratchpaper.css:181` pins `font-size: 1rem`
(and the paper's family is `var(--font-sans)` at :180 — the paper never rides
the handwriting font; its face comes from the ruled-sheet design).

**The owner's complaint, measured:** "Even On large text size, the text size is
normal" — l = 1.18em ≈ body text. "small is too small" — s = 0.86em.

**THE LADDER (the spec's decision, the owner's mapping):**

- The enum becomes **`m | l | xl | xxl`** (four rungs). **`s` retires.**
- Display labels: **Small (m) · Regular (l) · Large (xl) · XX-Large (xxl)**
  (FA: «کوچک · معمولی · بزرگ · خیلی بزرگ» — §73: every Farsi byte re-proven
  with character codes at the build).
- The px rungs: **m = today's m (the inherited 1em)** · **l = today's l
  (1.18em)** · **xl = a NEW genuinely-large rung** · **xxl = the top**.
  Proposed starting values (VERIFY against the real render at the build, EN +
  FA, both faces): the note-render rungs m=1em, l=1.18em, xl=1.38em, xxl=1.6em;
  the list-items rungs follow the same offsets (0.92/1.0/1.15/1.3em); the
  whiteboard radios re-map to the same ladder.
- **The paper gets its OWN pref** (`sp_font_size`, default `'m'`), same
  four-rung ladder, its own CSS rungs on the paper's base (proposed:
  m=1rem, l=1.18rem, xl=1.38rem, xxl=1.6rem — measured at the build), its
  own segment group in the modal, and its own live-attr law
  (`#notebook[data-nb-paper-size]` — scratchpaper.css consumes it).
- **The migration (0089):** `ALTER TABLE users ADD COLUMN sp_font_size TEXT
  NOT NULL DEFAULT 'm'` + the ladder normalization
  `UPDATE users SET sticky_font_size = 'm' WHERE sticky_font_size = 's'`
  (no value ever maps to a retired rung; the route walls move in lockstep).
- **The walls:** the PATCH zod enums become `['m','l','xl','xxl']` (junk dies
  at 400 — the family shape verbatim). The desktop twin's
  `serveSettingsPatch` + `notebookPrefsOf` + `nbFontAttrs`-sibling size
  readers move in lockstep (the desktop's `settings.go` wall cases +
  `notebook_prefs.go`).
- **The modal (both sides):** the "Sticky note text size" group's segments
  become the four rungs; a NEW "Scratch paper text size" group beside it (the
  same `seg()` grammar; the desktop's `notebook_settings_render.go` twin
  group). The live apply: `applyStickySize` grows an
  `applyPaperSize` sibling (notebook-settings.js; the desktop island rides).
- **The page variant:** the whiteboard face's radio-driven ladder
  (257–261) re-maps to the same four rungs (the `ns-s/ns-m/ns-l` radio ids
  become `ns-m/ns-l/ns-xl/ns-xxl` — the pure-CSS view stays pure-CSS).

### 2.2 The font cull (item 3)

**The current truth (verified):** the Latin menu = the LEGACY FIVE
(`NB_FONT_SLUGS = ['kalam','patrick-hand','indie-flower','gloria','shadows']`,
quicknotes-helpers.ts:21) + the pack's NINE (`NB_FONT_PACK_LATIN`, :30-40,
where `'pen-script'` carries `label: 'Handwriting'`) under TWO optgroups
("Handwriting (web)" + "Handwriting (pack)", :604-605); the FA menu = the
pack's SIX (:41-47) under "Persian handwriting" (:607). The PATCH vocabulary
`NB_FONT_LATIN_CHOICES` (:59) includes the legacy five; the attr-presence law
('' falls to the legacy `nb_font` slug) + 'handwriting'→'kalam' live at
notebookPrefsOf (:74-92).

**THE CULL (the owner's list):** remove from EVERY font-choosing surface —

- Latin: `kalam` · `patrick-hand` · `indie-flower` · `gloria` · `shadows` ·
  `pen-script` (the pack face labeled "Handwriting" — the owner's list names
  "Handwriting" after the five; the interpretation is RECORDED here and flagged
  for the owner's one-glance confirm at the build).
- Farsi: `digi-ein-ghaf`.

**The surfaces:** the unified settings modal's two dropdowns (the
quicknotes-helpers.ts render) + **the board's font menu** (canvas.ts's font
family menu gained the 15 faces in WEB-12 — the same seven leave it) + the
PATCH vocab (`NB_FONT_LATIN_CHOICES`/`NB_FONT_FA_SLUGS`) + the composition
laws:

- `NB_FONT_SLUGS` DIES (the legacy dict empties) → **the attr-presence law's
  fallback dies with it**: `''` (never written) now composes `'default'`
  directly; the `'handwriting'→'kalam'` normalization dies (a stored
  'handwriting' = a removed slug = junk → 'default' at render).
- **Migration 0089's normalization UPDATEs** (so no stored row ever references
  a culled slug):
  `UPDATE users SET nb_font_latin = NULL WHERE nb_font_latin IN ('kalam','patrick-hand','indie-flower','gloria','shadows','pen-script')`
  + `... nb_font_fa = NULL WHERE nb_font_fa = 'digi-ein-ghaf'` +
  `... nb_font = NULL WHERE nb_font IN ('handwriting','kalam','patrick-hand','indie-flower','gloria','shadows')`.
- **The woff2 files leave the island** (they are lazy unicode-range-gated
  @font-faces — with no slug able to name them, the @font-face blocks +
  `/fonts/` files retire): Kalam-Regular.woff2, PatrickHand, IndieFlower,
  GloriaHallelujah, ShadowsIntoLight, Handwriting-Regular (pen-script),
  DigiEinGhaf — **the island shrinks 154 → ~147** (verify the count at the
  re-pin; the exe sheds their bytes). The OFL license txt files that shipped
  only for them leave too. ⚠ If ANY other surface still names a face
  (grep the whole web repo for the family names before deleting — the board's
  own default or the paper's ruled-sheet must not depend on a culled face),
  that face STAYS and only its menu entries die — the honest build-session
  check, recorded either way.
- **The desktop twin:** `internal/localapi/notebook_prefs.go` — the legacy
  dict + the order slices shrink in lockstep (the slugs never existed as
  stored truth post-migration); the PATCH walls' enums shrink; the modal twin's
  option lists shrink; the m11 differential's font arms (the kalam legacy arm
  + the adabelle+paeez pair arm) re-shape for the new vocabulary.

### 2.3 The compose field's font leak (item 5 — 333.png)

**The current truth (verified):** the composed stack at
`quicknotes.css:2368-2376` — `font-family: var(--nb-latin-face),
var(--nb-fa-face), var(--font-sans)` — is applied to `.note-card .note-render`
+ `.dash-note-listlink .dash-note-title` + **`.note-compose-text`** (the
textarea IS in the selector list), and the per-face x-height hacks at
2385-2394 include the compose arm. The ::placeholder already speaks the app's
face (WEB-12 #2, :2381-2383).

**The fix (CSS-only):** remove `.note-compose-text` from the composed-stack
selector list (2368-2376) + remove the compose arm from the per-face size
hacks (2385-2394 — the whole blocks die anyway with the legacy cull) — the
field takes the app's own stack (`--font-sans`/`--font-fa`), the chosen face
renders ONLY on the paper (the cards + the list links). The paper's own editor
already speaks `var(--font-sans)` (scratchpaper.css:180) — untouched. The
desktop island rides the CSS; the m11 differential re-pins the compose arm's
bytes.

### 2.4 The optgroup headings die (item 7)

**The fix:** the Latin dropdown renders ONE flat list (the surviving pack
faces, bare `<option>`s — the "Handwriting (web)"/"Handwriting (pack)"
optgroups retire with the legacy five anyway); the FA dropdown renders its
five bare options ("Persian handwriting" heading dies). The board menu's
grouping flattens the same way. The desktop twin's
`notebook_settings_render.go` optgroups die in lockstep.

### 2.5 THE FONT HEARTATTACK (item 4 — the desktop bug, diagnosed in the spec, fixed at the build)

**The owner's report:** "i was checking fonts, then it got reset to
tahoma/aria (became styleless) I had to quit the app and start .exe again, and
choose some latin fonts, to even farsi font show correct again, it was like a
font heartattack and hiccup."

**The grounded candidates (read this session; the build reproduces first,
then fixes the CONFIRMED root — never a blind patch):**

1. **THE FA STACK RUNNING OUT (the strongest):** `--font-fa: 'Vazir',
   'VazirFA', 'General Sans', Tahoma, system-ui` (variables.css:366) —
   "reset to tahoma/aria" IS the FA stack exhausting its webfonts and landing
   on Tahoma. That means **Vazir/VazirFA (+ the chosen pack faces) failed to
   FETCH through the desktop's loopback asset server in a burst** — the
   @font-face lazy loads (unicode-range) fire on attr flips; a failed/stalled
   woff2 through the island's asset lane leaves the family unresolvable.
   RESTART re-fetches (the cache was warm next boot) — exactly the owner's
   "quit and start .exe again" cure. The build's repro: the desktop devtools'
   network lane on /fonts/*.woff2 + `document.fonts` (FontFace statuses) while
   flipping fonts; check the asset server's responses (status/MIME/length) +
   any connection-reset pattern.
2. **The two-slot composition window:** the attr-flip (applyFontPref) → the
   CSS var re-resolution (`--nb-latin-face`/`--nb-fa-face`) → the unicode-range
   fetch: during the window the stack computes against unset faces; if the
   fetch fails (not just late), the window never closes.
3. **A htmx morph re-render race** (the widget re-GET swaps the section while
   the modal's optimistic attr flip holds) — lower probability (the server
   re-renders the same attrs) but check it in the repro.

**The fix's shape (decided by the repro):** if (1): harden the asset lane for
the font files (the correct MIME + a retry/Cache-Control law + the
font-display behavior) — the desktop's asset server (ui/assetserver*.go) gets
the font path arm; if (2): a `document.fonts.load()` kick in applyFontPref
(notebook-settings.js — the pack's own lazy-load law gets an explicit
fetch-ahead for the chosen face + its unicode-ranges, both scripts). **The fix
lands BOTH sides when the root is shared** (the JS/CSS is island-borne); the
asset-server arm is desktop-only. The m11 differential + a NEW repro arm (the
font-flip battery: choose faces across both slots, assert the computed stack
+ the FontFace statuses) pin it.

---

## 3. THE PAPER'S BOUNDS (items 6, 8, 13)

### 3.1 The bounded paper (item 6 — "a drastic change")

**The current truth:** the paper is a contenteditable div with a ~800ms
debounced PUT; NO input cap exists client-side (the only wall is the route's
20000-char zod); the paper's HEIGHT is the pref's ruled rows (sp_height s/m/l
= 4/6/10 rows) and the content SCROLLS past it.

**THE LAW (the owner's words):** "the scratch paper must have a limited text,
meaning it doesnt scroll if you write too much, the maximum allowed of writing
text must be the maximum allowed area you have no more."

**The implementation (the area is the truth, not a char count):**

- **The enforcement:** a beforeinput/paste gate on the paper — after every
  accepted change, if `paper.scrollHeight > paper.clientHeight + ε` the change
  is REJECTED (prevented / trimmed for paste); typing simply STOPS at the
  paper's edge (the caret refuses the next glyph) — no scroll ever appears
  (`overflow: hidden` as the belt).
- **The budget self-adapts**: the area-based gate naturally follows the
  paper's height pref (sp_height) AND the new size pref (sp_font_size) AND the
  script (FA glyphs are wider) — no per-locale char tables to maintain.
- **The honest UX:** a full paper shows a quiet "full" hint (the paper's own
  small muted line — EN "The page is full" / FA «صفحه پر شد» — §73 re-proven);
  deletion always works (the gate only blocks growth).
- **Both sides:** the JS rides the island (scratchpaper.js); the PUT wall
  stays 20000 (the outer bound, never reached through the area gate); the
  route's honest answer is unchanged. **The desktop twin: the island JS is the
  whole client; the m11 differential adds the paper-full arm (the bounded PUT
  still lands; the overflow never ships).** ⚠ The sync truth: a HUGE stored
  row (written by an older client, or another device's web session with a
  taller paper) still serves — the render clips it (`overflow: hidden`) and the
  gate blocks GROWTH only; the record is honest: the bound is a CLIENT cap,
  never a data cap (the LWW truth stays whole).

### 3.2 The paper border (item 8) + the editor's padding (item 13)

**The current truth:** `scratchpaper.css:174` — `border: 2px solid
var(--line-strong, var(--line))` (the WEB-10 doubling); the editor's side air:
`padding-inline: 1.5rem 1.5rem` (:166) — the owner's floating.png says the
left/right air is too thin.

**The fix (CSS-only, measured at the build against floating.png):**

- The border: **1px** (half) + a STRONGER color than `--line-strong` (a
  dedicated `--sp-line` token ~15–20% deeper — the exact value measured
  against the render, light + dark both).
- The editor's inline padding: up (1.5rem → ~2rem; verify against the
  screenshot — the owner's "enough space and enough padding from left and
  right").

### 3.3 The projects tasks breathing (item 9 — 56565656.png)

**The current truth:** the projects page's task rows live in the bundle's
`.ov-*`/`.dash-pt-panel` family (projects-bundle.css:5050+) — the owner's
screenshot shows the tasks block's BOTTOM breathing margin too low.

**The fix (CSS-only):** the tasks container's block-end padding grows
(measured against 56565656.png — find the exact container class in the build
with the screenshot beside the DOM; the family's own rhythm token —
`clamp()`-shaped like its siblings — not a hard px). **The standing rule the
owner set (record it in the web repo's css conventions comment): "borders
need breathing space" — every bordered row/panel ships with the margin law.**
The island re-pin carries it; the desktop island rides.

---

## 4. THE DASHBOARD ROUND (items 11, 12)

### 4.1 The sticky drag-reorder on the dashboard (item 11)

**The current truth:** the web HAS the reorder endpoint (quicknotes.ts:457 —
`POST /api/notes/reorder`, the client ships the full visual order, `sort_order`
written so DESC renders top-first, stray/foreign ids ignored) — it serves the
NOTEBOOK page's sticky-view drag today. The DASHBOARD's `.dash-note-row` cards
have NO drag. **The desktop has NO notes reorder route twin at all** (grep:
hurdles/devtasks/projects/sadhana have theirs; notes does not).

**The build:**

- **Web:** the DnD on the dashboard cards (the HTML5 grammar the settings
  page already uses — dragstart/dragover/drop — or pointer events if the
  touch law matters; the card is draggable ONLY by a drag handle or the card
  body minus its buttons — the move menu/pencil/dots/✕ must not start drags).
  On drop: the full order ships to `/api/notes/reorder`; the widget re-GETs
  (the same htmx grammar the family already rides).
- **Desktop:** the `localapi` notes reorder route twin (`serveQuickNotesReorder`
  — the sort_order write + the widget re-render) + the outbox entity
  (`notes.reorder` → `/api/notes/reorder`, the payload the whole id list; the
  coalesce: a reorder swallows nothing — it lands as its own op) + the drain +
  the differential arm (drag → the local reorder → the drain → the live server
  state read back equal).
- **The battery:** an m11 arm (the reorder + the re-render byte-exact) + a
  scenarios arm (the drain convergence).

### 4.2 THE DASHBOARD SETTINGS TAB (item 12 — "EVERY EVERY EVERY MODULE")

**The current truth (verified):** the settings page HAS tabs
(settings.html:71-79: Preferences/Appearance/Account/Telegram/Data/AI Access)
and the dashboard view-sort UI EXISTS — the Alpine `dashboard` component
(settings-page.js:455-545) with the toggle rows + the drag/drop + move buttons
for `[header, todo, projects, notebook, activity]` + the checkin toggle below
(the non-orderable sub-feature row) — today it lives inside one of the existing
sections, fed by the 0022-family columns (`dash_show_header/projects/todo/
notebook/activity/checkin` + `dash_order` CSV, settings.ts:31-38+73). The
dashboard render honors them (dashboard.ts:786-800: the allowlist+dedupe+append
order resolution; the FORCED todo-before-projects splice at :796-801).

**The owner's ask:** EVERY module AND submodule — toggleable + drag-orderable —
on a DASHBOARD TAB of the settings page.

**The build:**

- **The new tab:** `settings.html` gains a "Dashboard" tab (`data-settings-tab=
  "dashboard"`, the tablist's own grammar + the i18n pair — §73) — the existing
  view-sort block MOVES into it and becomes the full inventory.
- **The full inventory (the render tree walked at the build; the known
  blocks):** the greeting header (`dash_show_header` — exists) · the **vault
  banner** (NO toggle today — its localStorage dismissal is not a settings
  truth; give it a row: `dash_show_vault`, 0089, default 1 — the render keys
  off it INSTEAD of vaultCount-only) · the P&T panel (`dash_show_projects` —
  exists) · **the check-in strip** (`dash_show_checkin` — exists, rides the P&T
  panel) · the To-do section (`dash_show_todo` — exists) · the Quick Notebook
  (`dash_show_notebook` — exists) with its THREE submodules as indented child
  rows — scratch (`scratch_visible`), sticky notes (`notes_visible`), read
  later (`link_dump_visible` — all three exist as prefs, their toggles today
  live only in the notebook's unified ⋯ modal; the rows JOIN the tab, the
  modal KEEPS its own copies — one truth, two doors) · the activity section
  (`dash_show_activity` — exists).
- **The drag-order:** the existing DnD list extends to every ORDERABLE row
  (the four sections + the header if the render allows it — the header is
  chrome, verify whether it can move; the submodules order WITHIN their parent
  (the notebook's three children reorder among themselves — a nested list;
  the render composes them in the child order).
- **The forced todo-before-projects constraint (dashboard.ts:796-801):**
  retire it IF the drag is to be honest (the owner's order is the truth) —
  verify visually at the build that no layout law breaks (the quadrant grid +
  the carousel stack); if one genuinely breaks, the row pair's drag is
  disabled with the honest reason recorded — never a silent re-write of the
  owner's order.
- **The prefs:** only the MISSING columns join 0089 (`dash_show_vault` — and
  any other gap the render-tree walk finds); `dash_order`'s vocabulary widens
  if the header/vault become orderable (the regex wall stays the CSV shape).
- **The desktop twin:** the `settings.go` carriage gains the new columns (+
  the PATCH walls); the dashboard Go twin (`dashboard_render.go`) honors the
  same order/visibility for the offline render; the m11 differential's
  dashboard arms extend (the hidden-module + the reordered-fragment bytes);
  the settings page itself rides the island (the Alpine component + the HTML
  are island-borne; the /api/settings PATCH twin serves it offline).

---

## 5. THE UPDATE MODAL (item 10 — desktop-only)

**The current truth (verified):** the updater is FULLY BUILT — the check
(FetchLatest vs releases/latest, the token lane, the verification chain),
the apply path (the staged download + the checksum verification + the
replace + restart — apply_windows.go), the island's modal
(`frontend/dist/js/desktop-update.js` — EMITTED by `scripts/sync-island.mjs`
at DESKTOP_UPDATE_JS, sync-island.mjs:8108 — the generated-file law!) with
the progress bar, the restarting panel, the Later button. **THE GAP: the
modal only opens when the USER clicks the toolbar pill — and the pill itself
only appears after a MANUAL check.** The auto loop (main.go updateLoop
:1327-1352) checks every ~2h and only LOGS "the Update button is on the
toolbar" — it never relays. An owner on an old build sees NOTHING.

**The fix (two bytes, both DESKTOP-repo):**

1. `main.go` updateLoop: on `res.Available` → `bridge.NotifyUpdateAvailable(res)`
   (the existing relay — internal/ui/update.go:93 — fires the
   `hibana:update-available` event the island already listens for).
2. The `DESKTOP_UPDATE_JS` template in `scripts/sync-island.mjs`: the
   `hibana:update-available` handler (desktop-update.js:287-299) grows the
   POP — `dlg.showModal()` on the event, **once per version** (a dismissed
   version never re-pops this session: a `hibana-update-seen-<version>`
   marker in localStorage; the pill stays for the manual path; a NEWER
   version pops again). The strings exist (title/version/kind/dataNote/
   Later/go — the modal's own vocabulary).

"The older must be deleted and replaced" = the apply path's existing law
(the staged file replaces the exe + restarts; data + sign-in stay). Verify
the whole path live at the build: an old-version test (env override or a
scratch build stamped lower) → the modal pops → one click → the progress →
the restart into the new version.

---

## 6. The milestones (the build order)

- **M1 — the WEB round (WEB-13 → v0.4.1.102):** migrations 0089 (sp_font_size +
  the ladder normalization + the cull UPDATEs + dash_show_vault) · the modal
  re-shape (the four-rung ladders ×2 groups + the flat font lists) · the CSS
  re-scale (the sticky ladder + the paper's + the compose-field fix + the
  border/padding/breathing) · the font cull (dicts + PATCH vocab + the
  @font-faces + the files) · scratchpaper.js's area gate · the dashboard DnD
  JS · the settings Dashboard tab · the web battery (verify + i18n +
  cache-bust + e2e + the font-flip repro arm) · the web release.
- **M2 — the island re-pin:** the pin moves to the web round's head; the
  desktop.yml DT-1 twins move together; the count re-verifies (expect ~147 —
  the culled woff2); the desktop battery re-runs on the re-pinned tree.
- **M3 — the desktop twins:** the Go bytes in lockstep (the prefs carriage +
  the PATCH walls + the modal twin + the notebookPrefsOf laws + the notes
  reorder route + the outbox + the dashboard render's order/visibility) · the
  m11 differential arms re-shaped for the new vocabulary + the NEW arms (the
  paper-full gate · the reorder · the dashboard module order) · the store
  battery (the v18 family unchanged; the settings seats extend) · the full
  battery (vet ×2 OS · tests · race ×2 · gofmt · the island gate · the
  probes).
- **M4 — the desktop-only items:** the font-heartattack fix (the confirmed
  root; both sides if shared) · the update modal's proactive pop (main.go +
  the sync-island template — the emitted-file law) · the live verification.
- **M5 — the release ladder:** CI ×2 all-five-green at the pushed head · the
  --no-ff merge carrying BOTH versions (desktop 0.1.121 + the new island pin /
  web v0.4.1.102) · the autorelease + the tag lane (six green) · the release
  published + the digests re-checked ×4 · the records (RECON §96+ · PROGRESS ·
  worklog) · both workers re-probed · the TLDR.

**One session or two:** the owner said either. If two: the split is M1+M2
(the web half + the re-pin) then M3+M4+M5 (the twin + the release). NEVER a
web-only landing without the twin scheduled in the same breath (the
shared-feature law).

---

## 7. The done-criteria checklist

- [ ] The paper: its own size pref + the four-rung ladder, live-applied, both
      sides; the modal's new group byte-twins the web's.
- [ ] The ladder: m/l/xl/xxl everywhere (sticky + paper + the whiteboard
      radios); `s` retired + migrated; the walls moved; the desktop's
      notebookPrefsOf + the PATCH walls in lockstep.
- [ ] The cull: the seven faces gone from every menu (the modal + the board
      menu); the stored rows normalized (0089); the woff2 + licenses gone
      (or the honest record of any face that had to stay); the island count
      re-verified; the desktop dicts in lockstep.
- [ ] The heartattack: REPRODUCED (the repro recipe recorded), the root
      CONFIRMED from the live evidence, the fix on the confirmed root (both
      sides if shared), the font-flip battery pinning it green ×2.
- [ ] The compose field: the app's own face; the paper renders the chosen
      face — pinned by the differential.
- [ ] The bounded paper: the area gate (beforeinput + paste + overflow
      hidden); the full hint; the sync truth honest (the stored row serves
      whole, the client caps growth); the m11 paper-full arm green.
- [ ] The optgroups gone (flat lists, both sides).
- [ ] The paper border 1px + the stronger line + the editor's inline padding
      — measured against the owner's floating.png.
- [ ] The projects tasks breathing — measured against 56565656.png; the
      "borders need breathing space" rule recorded in the css conventions.
- [ ] The update modal: pops once per version on the loop's event; one click
      → download → verify → replace → restart; the live old→new path verified.
- [ ] The sticky drag: the dashboard cards reorder through the endpoint; the
      desktop route twin + outbox + drain + the differential arm green.
- [ ] The Dashboard tab: every module + submodule row (the inventory walked +
      recorded); drag-order honest (the forced splice retired or its reason
      recorded); the vault banner's pref; the desktop render twin honors the
      same truth; the differential arms green.
- [ ] The full battery green ×2 everywhere it runs; the release ladders
      (web v0.4.1.102 + desktop v0.1.121-desktop) landed with the digests
      re-checked; the records written.
- [ ] The final report with AGENTS.md §9's status words, honestly.

## 8. The read-first list (in order)

1. `AGENTS.md` (the web repo) + `AGENTS.md` (this repo) — the whole-session law.
2. THIS SPEC, end to end.
3. The three owner screenshots: `docs/assets/web13-owner-shots/` — READ THEM
   before any CSS item.
4. `docs/desktop/RECON.md` §94 (the twin-port record — the exact recipe for
   the desktop half) + §95 (the release ladder).
5. The web's sources at the CURRENT head: `src/routes/quicknotes-helpers.ts`
   (the modal + the dicts) · `src/routes/settings.ts` (the prefs schema) ·
   `src/routes/dashboard.ts` (the section registry + the order law) ·
   `src/routes/quicknotes.ts:457` (the reorder) · `public/js/notebook-settings.js`
   (the live applies) · `public/js/scratchpaper.js` (the paper's editor) ·
   `public/js/settings-page.js:455-545` (the Alpine dashboard component) ·
   `public/css/quicknotes.css:2140-2440` + `public/css/scratchpaper.css` +
   `public/css/variables.css:347-366` (the font stacks).
6. This repo's twins: `internal/localapi/notebook_prefs.go` +
   `notebook_settings_render.go` + `quicknotes_render.go` +
   `scratchpaper_render.go` + `settings.go` + `dashboard_render.go` +
   `internal/sync/outbox.go` (the pathFor registry) + `scripts/sync-island.mjs`
   (the DESKTOP_UPDATE_JS template — the generated-file law) + `main.go`'s
   updateLoop.

## 9. Out of scope (the honest boundaries)

- Any NEW web work beyond the thirteen items (the maintenance seeds stay
  recorded, untouched: the jalali.js `?v=` pair · the To-Do mid-word wrap at
  980px · the mobile-nav overlap — they are the polish rounds' own).
- Session B — the MOBILE pass (its own session, the owner's split law).
- The live QA credential stays unburned; the token rotation stays the
  owner's call.
- The images' contents: this spec session could NOT view them (omitted
  media) — the grounding above is the owner's written words + the source
  truth; the build session reads the PNGs from the repo and reconciles any
  drift (a drift = a recorded amendment, not a silent re-interpretation).

credentials used, not stored
