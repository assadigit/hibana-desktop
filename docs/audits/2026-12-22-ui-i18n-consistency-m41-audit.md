# The M41 audit — THE UI / I18N CONSISTENCY ROUND (the owner's 22-seed order: "make sure these fixes are applied for both hibana web and desktop. so they become consistent.")

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-22 · Round: M41 (opened by the owner's 22-seed order — a fresh
candidate-pick from the M41 menu's "ANYTHING THE OWNER ORDERS" entry) ·
Repos: hibana-desktop (full-port @ 23dace4, the M40 records head — the records
home; main @ 7b3784a + the annotated tag v0.1.106-desktop) + hibana-source
(web @ the pin 14ebf03b = v0.4.1.84, read side audited at the pin tree).

**The recycle fact, honestly recorded first:** the sandbox recycled between
sessions and EVERYTHING under `/home/z/my-project/` went with it — including
the shaped spec's own copy (`HIBANA-M41-SPEC-22-SEEDS.md` in the download
folder). The shaping work was never pushed to either repo, so the spec's bytes
survive only in the owner's own opening prompt (the 22-seed index with its
file:line citations and its D-194…D-203 tags). THIS session therefore re-verified
every citation the index names against the real trees — the ritual's own law
("the recon re-verifies every file:line the spec cites") — and rebuilds the
round's audit + spec from that verification. The repo spec
(docs/specs/ui-i18n-consistency-m41.md, this ceremony) is the canonical copy
from here on. The decisions D-194…D-203 carry the index's own tags verbatim;
where the index names a decision number without a seed-side pin, the rebuild
records its assignment and says so.

## 0. The owner's order (verbatim intent)

1. **The mandate, verbatim, binding every seed:** "make sure these fixes are
   applied for both hibana web and desktop. so they become consistent." — the
   DT-1 twin law, no exceptions: a seed that moves web bytes moves its desktop
   twin (the Go render twin, the island re-pin, or the sync-island.mjs source
   edit) in the same round.
2. **The 22 seeds** (the index, each re-verified this session — §2): F01 the
   settings theme toggle dead + the «تیره» label · F02 the دسته‌ها button wrap +
   the A1 one-row audit · F03 the Labels fa hint · F04 the fa modals' English
   buttons · F05 the brand «هیبانا» · F06 the calendar option labels · F07 the
   timezone options · F08 the gallery placeholder · F09 THE FOCUS-MODE
   PERSISTENCE BUG · F10 the switcher popover position · F11 the «همگام‌سازی»
   sweep · F12 the settings gear · F13 the راهنما rework · F14 the calendar's
   muted edge days · F15 the .ics toolbar chip retire · F16 the rail calendar's
   today · F17 the sadhana headings · F18 the whiteboard DPR-2 coordinates ·
   F19 the whiteboard background · F20 the کانبان back rows · F21 the count
   badge alignment · F22 the note-editor modal.
3. **The web-first law owns the order:** S1 the web half (hibana-source,
   v0.4.1.85 dev → prod) → S2 the desktop consumption half (the atomic re-pin
   126→127 + the Go twins + the sync-island.mjs source edits + v0.1.107-desktop
   through the merge law) → the records tail. **NO build bytes before the owner
   answers the spec's §5 gate questions** (the M25 ritual).

## 1. The state at the open (verified this session, never assumed)

- Both repos re-cloned (the recycle); AGENTS.md both repos read whole; the
  records read: RECON §74 (the M40 close) + §73 (the echo law) + §70 (the
  push-mechanics law) + PROGRESS M40 header/row + the worklog M40 entries (the
  desktop tail + the web S1/S1b pair) + the M40 audit + the M40 spec + the
  NEXT-SESSION-PROMPT (the M40 close's own).
- desktop main = **7b3784a** (the autorelease's bump) + the annotated tag
  **v0.1.106-desktop** (tag object 7043af2d, `git cat-file -t` = tag);
  full-port = **23dace4** (the M40 records head, docs-only ahead of main's merge).
- The pin: `PIN_REF 14ebf03b` / `PIN_PACKAGE_VERSION 0.4.1.84`
  (scripts/sync-island.mjs:547-548); the desktop.yml DT-1 twins agree
  (`WEB_REF: 14ebf03b`, `WEB_VERSION: "0.4.1.84"`, `SYNC_REF: 14ebf03b`).
- **The island gate**: `node scripts/sync-island.mjs --check --src …` →
  `--check OK: 126 files under frontend/dist are byte-identical to
  island.checksums.json (pin 14ebf03b @ v0.4.1.84)` — the count UNMOVED at the
  open; M41 moves it to **127** through the F08 placeholder asset (D-203), ONE
  atomic re-pin per D-170.
- **Both workers** `{ok:true, db:"up", schema_version:"78"}` re-probed ×2
  (prod hibana.ir + dev hibana.aliassadi.workers.dev, 2026-12-22T11:16–11:17Z,
  the v0.4.1.84 generation).
- `/releases/latest` = **v0.1.106-desktop** ("Hibana 0.1.106 (island @
  14ebf03b)", published 2026-12-22T01:50:54Z, 3 assets: checksums.txt +
  hibana-amd64-installer.exe + hibana-portable-0.1.106.zip) — answered live
  through the API this session.
- Go 1.27.5 reinstalled at `$HOME/.local/go` from the go.dev tarball (the
  recycle took it); `gofmt -l .` = **exactly the 34 legacy files** (the baseline
  list unchanged); `go vet ./...` EXIT=0 + `GOOS=windows go vet ./...` EXIT=0.
- The §69 file-mode law applied at the open (core.fileMode false both repos;
  both trees clean). The §70 live form: the fine-grained PAT through the
  login-username URL (the dry-run push is the only write-scope proof — §5).

## 2. The seeds, re-verified citation by citation (this session's recon)

Each item: the index's citation → what the tree actually says at the pin.

### F01 — the settings theme toggle "dead" + the label fix
- settings.html:262 ✓ (the theme row 258-264; the Claude-dark button at 262);
  settings-page.js:466-484 ✓ (the Alpine `theme` component — the S87 shape);
  i18n-fa.js:231 ✓ `'settings.claudeDark': 'تیرهٔ کلود'`; i18n-fa.js:81 ✓ (the
  tour body's «تیرهٔ کلود» mention); i18n-en.js:230-231 ✓ `'Claude dark'`.
- **THE LIVE PROBE (the honest finding):** the web settings theme row is ALIVE —
  a Playwright probe against the real local server (the e2e rig, the e2e user)
  clicked every button on a HARD load of /settings.html: claude-dark →
  `data-theme=claude-dark`, light → `light`, system → the OS-resolved value,
  **zero Alpine expression warnings, run twice** (the ×2 law). The e2e family's
  own pin (`e2e/alpine-hard-load.spec.ts:103` "settings page: hard load
  registers all eight Alpine components") is green in CI at the pin — the
  hard-load path is covered by boot.js's alpine:init queue drain (verified in
  the file's own header comment).
- **Where the deadness lives:** the owner's machine is the DESKTOP — the
  settings surface there is the desktop-owned sheet (`#db-settings-dialog`),
  and its opening gear (#db-settings-button, index.html:703 — wired at
  desktop-settings.js:264-268 with the `typeof dlg.showModal !== 'function'`
  early return) is **F12's own class** (the reopened M31/S3 real-WebView2
  family). The toolbar's theme toggle (desktop-theme.js) works — exactly the
  owner's "only the toolbar works". F01's dead half therefore RIDES F12: no web
  toggle bytes are owed for the "dead" half; the desktop settings sheet's own
  theme segment (desktop-settings.js:978-987, the onThemePick wiring) is
  probe-proven in the harness per the M31/S3 record.
- **The label fix (the real F01 bytes):** en `"Claude dark"` → `"Dark"`, fa
  «تیرهٔ کلود» → «تیره» (both the settings key at i18n-fa.js:231 and the tour
  body's mention at :81). The desktop settings sheet's own labels are ALREADY
  the clean pair (`themeDark: 'Dark'` / `themeDark: 'تیره'`,
  desktop-settings.js:98/183) — the web moves TO the desktop's existing words
  (the DT-1 direction this once: web converges on the cleaner labels).

### F02 — the دسته‌ها settings buttons wrap + the A1 audit
- quicknotes.css:1647-1659 ✓ (the `.pd-cat-row` family — the Settings library
  list's row: chip + usage + actions, `flex-wrap: wrap` + the S172 note). The
  FA action labels («ویرایش»/«آرشیو»/«حذف»…) plus the usage noun are long
  enough that the row folds to two lines at the owner's widths.
- **A1 (the global audit):** sweep every button-row family that wraps to two
  rows at ≥1024px (the `.pd-cat-row` + the settings' other library rows) — the
  fix: the action cluster compacts (icon-leading labels, tighter paddings, the
  usage noun shortening) so the row reads ONE line; each surface's FA widths
  re-checked. The CSS arm + the label nouns ride S1; the island CSS rides the
  re-pin (quicknotes.css is an island file).

### F03 — the Labels hint untranslated in fa — **NOT REPRODUCED at the pin**
- tags.ts:76 ✓ — the web's chips hint carries the EN/FA pair
  ('Rename/merge for tags lives on the board (Labels)…' /
  «تغییر نام و ادغام برچسب‌ها در برد (برچسب‌ها) انجام می‌شود. حذف برچسبِ در حال
  استفاده، آن را از کارهایش هم حذف می‌کند.»).
- labels.go:128-133 ✓ — **the Go twin carries the SAME fa sentence, verbatim,
  byte-identical** (proven with character codes per §73's law: the 117-char
  sentence's codepoints — 062A 063A 06CC 06CC 0631 … 0645 06CC 200C 06A9 0646
  062F — appear in BOTH files at the pin; the byte-compare script found the
  only difference to be the surrounding Go backticks vs TS quotes). The fa
  sentence has lived in the Go twin since **M25c** (f5b9352, the chips fragment
  arm's own record: "the wire's own EN/FA muted line via meLang"); the
  chips-parity-fa battery (TestM25cDifferentialChips) pins the language flip
  green in CI ever since.
- The sweep for any OTHER missing fa: a scan over every `t(lang, …)` call in
  internal/localapi/*.go found **zero two-backtick forms** (no t() call with an
  EN-only text); the board drawer's labels hint (`db.labelsHint`,
  devboard.js:3016) is bilingual in both dictionaries (i18n-fa.js:973).
- **The honest verdict:** F03's citation does not reproduce on either tree at
  the pin. Two possibilities, both recorded: (a) the shaping session compared a
  different surface than the one the owner sees, or (b) the report predates
  M25c. **The seed carries ZERO bytes until the owner names the surface** (a
  screenshot or the page's URL + the string they saw). This is one of the
  round's deltas reported in the ceremony report — it needs an owner answer,
  not a guess.

### F04 — fa modals with English buttons (the confirmLabel class)
- settings-page.js:1057 ✓ (the owner's case: `confirmLabel: 'Delete'` +
  `title: 'Delete category'` — both hardcoded EN inside the FA render).
- The full census at the pin: **31 sites across 10 files** (app.js 5 ·
  board-page.js 2 · devboard.js 6 · gallery-page.js 3 · project-page.js 6 ·
  sadhana-page.js 3 · settings-page.js 2 · spark-page.js 1 · sparks-page.js 1 ·
  sprint-page.js 2) — each passing raw-English `confirmLabel` / `title` /
  `cancelLabel` strings into `window.hibana.confirm()`.
- The helper's own defaults already localize (app.js:399-400:
  `_t('common.delete','Delete')` / `_t('common.ok','OK')` /
  `_t('common.cancel','Cancel')`) — the callers' overrides are the leak.
- **D-198's shape:** the helper gains the localization point — the cleanest
  form: every caller passes the `tC(key, enText)` pair the codebase already
  speaks (the confirm-family sites become `confirmLabel: tC('common.delete',
  'Delete')`-shaped), and the fa dictionary gains the action nouns it lacks;
  **fa delete = «پاک کردن»** per the owner's own pick (the current
  common.delete «حذف» stays untouched elsewhere — D-198's scope is the
  confirm-modal buttons only). The new fa keys ride BOTH dictionaries
  (check-i18n-parity moves together).

### F05 — the brand is «هیبانا» NOT «هبانا»
- The wrong spelling's complete census at the pin: **web 7 sites** —
  i18n-fa.js:1305, 1306, 1333, 1420 (the mcp family's «هبانا») +
  detail-helpers.ts:33 (the agent chip's title) + mcp/oauth.ts:432, 458 (the
  consent + shell strings); **desktop 1 Go site** — detail_card.go:41 (the Go
  twin of the agent chip) + the island's i18n-fa.js copy (4 — generated, rides
  the re-pin).
- The correct «هیبانا» already lives in 10+ sites (the i18n-fa dictionary body,
  the telegram family, the emails) — the fix converges the stragglers.
- **D-202: the grep-pin** — after the fix, `rg "هبانا"` over both repos
  answers ZERO (the correct form هیبانا does not contain the wrong byte
  sequence — ه-ی-ب vs ه-ب — so the pin is clean). The pin lands as a CI-green
  check in the round's exit list (a one-line grep in the build session's
  verify ladder + recorded in the spec's §9).

### F06 — the fa calendar options
- i18n-fa.js:229 ✓ — `'settings.calGregorian': 'میلادی (Gregorian)'` /
  `'settings.calShamsi': 'شمسی (Jalali)'` → exactly **«میلادی» / «شمسی»**
  (the parenthesized Latin tails retire; the en side's "(Miladi)"/"(Jalali)"
  tails stay — the FA reader needs no Latin echo). The en dictionary's twin
  keys are not touched by the fix's fa half (parity is key-count, not
  value-count).

### F07 — the timezone options
- settings.html:96-101 ✓ — the select carries exactly five options (UTC +
  Asia/Tehran + Europe/London + America/New_York + America/Los_Angeles).
- **D-197's shape:** the select becomes **"System default" + the 38
  zoneinfo-verified zones** (the spec's §7 table — this session rebuilt the
  table from Node's full-ICU IANA database, every offset verified at
  2026-12-22T12:00Z; the recycle took the original §7 rows, so the rebuilt
  list is recorded as the rebuild with the verification method named). The
  option VALUES stay IANA keys (the stored `user.timezone` column + every
  consumer — `todayIn(user.timezone)` server-side, the Go twins — is
  zone-key-driven, string≤64, no whitelist server-side; ZERO backend bytes
  owed). The "System default" option resolves the device's own zone
  (`Intl.DateTimeFormat().resolvedOptions().timeZone`) at pick time and stores
  the resolved key — the stored value stays a real IANA zone (the desktop +
  the server never see a pseudo-value).
- The label style is the owner's gate answer (§4's first question).

### F08 — the gallery placeholder
- gallery-page.js:324-341 ✓ (loadTile's catch: the fallback sets
  `img.src = thumbUrl(id)` — a second failure paints the browser's
  broken-image glyph; there is NO placeholder today).
- **The fix:** a generated placeholder asset (an inline-SVG tile carrying the
  shot glyph + the quiet «تصویر در دسترس نیست» / "Image unavailable" state,
  theme-aware) served on the tile's error path — the asset lives in
  `public/icons/` beside the empty-state family (the icons/empty-state/*.png
  precedent, all island-carried), the JS gains the onerror swap, and the
  island manifest carries the file → **the gate count 126 → 127** (D-203 —
  ONE atomic re-pin per D-170; the count move is the D-203 record).

### F09 — THE VERY IMPORTANT FOCUS-MODE BUG (the manual OFF must PERSIST)
- board-page.js:121-125 ✓ — `clearFocus()` sets `focus.focusedStatus = null`
  with the comment **"the LAST key stays — it remembers the lane"** — the
  root cause exactly as the index pins it: a lane-head OFF clears the live
  focus but leaves `hibana-focus-mode='on'` + `hibana-focus-last=<lane>`
  standing, so the next boot's `autoRestore` (focus-core.js's own contract:
  "restore ONLY when the toggle is on AND the remembered lane is valid") +
  every `resolveFKey` fallback re-arms the focus the owner just dismissed.
- **D-194 retires the comment + the behavior:** a manual OFF (the lane-head
  OFF — the user's own gesture) PERSISTS: the OFF writes the toggle to 'off'
  (and clears the last-lane key), so focus mode stays off across reloads until
  deliberately re-armed. The web arm re-points **focus-mode-s237.test.ts +
  task-view-s238.test.ts** (both evaluate focus-core.js byte-for-byte — the
  autoRestore/clear contracts change, the pins move WITH the intent, never
  weakened). The desktop twin: the island's board-page.js + focus-core.js
  ride the re-pin; the desktop settings sheet's own focus segment
  (desktop-settings.js's onFocusPick) already writes the same storage keys —
  no Go bytes.

### F10 — the switcher popover position fa ≠ en
- board-page.js:1040-1055 ✓ (positionSwitch — the RTL branch anchors
  `style.right = innerWidth − r.right`, the LTR branch `style.left = r.left`;
  the clamp arms differ per direction) + 1143 ✓ (the click wiring) + 2127 ✓
  (the unmount cleanup). The reported asymmetry: the FA popover lands where
  the EN one does not (and vice versa) — the anchor grammar itself differs
  per direction. The fix: ONE anchor geometry for both directions
  (inset-inline-start anchored on the button's inline-start edge + the same
  clamp), verified by a probe that screenshots both languages at the same
  viewport (the acceptance: the popover hugs the SAME visual edge in fa and
  en, RTL-mirrored, never off-screen).

### F11 — fa "sync" → «همگام‌سازی»
- desktop-sync.js:76 ✓ / desktop-settings.js:131 ✓ — **the honest finding the
  index already carries: the pin ALREADY paints «همگام‌سازی»** (the fa
  blocks' btn/btnLabel/syncNow/syncHeading are all the correct form; the en
  side carries 'Sync now'/'Sync'). The remaining M41 arm is the census +
  probe: enumerate EVERY sync-label surface on the desktop (the toolbar
  button + its span + aria/title, the settings sheet's Sync section, the
  sync modal's every line, the outbox/conflict strings), probe ×2 in the FA
  locale, and fix ONLY at the SOURCE (scripts/sync-island.mjs — the
  generated-file law: an artifact edit dies at regeneration) where any raw
  English survives in the FA render (the known candidate: the generated
  index.html's `aria-label="Sync now" title="Sync now"` on #db-sync-button
  — whether the runtime's fa block retitles them is a probe question, not an
  assumption).

### F12 — the kanban settings gear does nothing
- index.html:703 ✓ (the #db-settings-button, the generated island toolbar row)
  + desktop-settings.js:264-268 ✓ (the ready() guard: `!gear || !dlg ||
  typeof dlg.showModal !== 'function'` → return).
- The M31/S3 record (RECON §66/§2.11, the polish-round audit's item 11) pinned
  the class: the gear is WIRED and probe-proven in the Linux harness; the
  real-WebView2 report needs the owner's machine, and the recorded suspect is
  **openSheet's synchronous paint chain having no try/catch before
  dlg.showModal()** — one thrown paint (localize/paintUpdateStatus/
  paintLangSeg/paintThemeSeg/paintFocusSeg/paintHotkeys) kills the click.
- **The M41 arm:** the defensive fix rides regardless (the paint chain
  wrapped so showModal ALWAYS runs; each paint's own failure logged, not
  fatal), the file's SOURCE is scripts/sync-island.mjs (desktop-settings.js
  is EMITTED — the artifact edit dies at regeneration), and the owner's real
  machine stays the witness (the M41 report asks for the localapi log's wire
  arm print if the gear still dies after v0.1.107).

### F13 — the راهنما guide TOTAL rework
- tour.js ✓ (364 lines — the S89 full-walk rewrite; the steps target the rail
  icons + the account chip + the theme button; `placeCardBeside` positions the
  card beside each target's rect). The owner's friction: the tour's card
  collides with the toolbar rows (the board's db-toolbar family) — the
  positioning grammar + the step set need a total rework, **mocked to the
  gate BEFORE any bytes** (the gate's fourth question): the mock shows the
  new step list + the card placement + the collision-free geometry on both
  the board and the dashboard, fa + en.
- The rail's help entry («راهنما», nav.help — "replay the intro tour") is the
  replay affordance; the rework keeps it.

### F14 — the calendar's passed month-edge days
- calendar-page.js:312 ✓ — `'<div class="cal-cell empty"></div>'` — the
  leading empties render as BLANK cells (and the grid's trailing edge alike).
- The fix: the edge days render the NEIGHBOR month's real day numbers
  (muted/covered — the `.cal-cell.empty` becomes `.cal-cell other-month`
  carrying the day number, styled quiet + non-interactive), both edges; the
  Jalali + Gregorian renders both move (the monthMeta math already knows the
  neighbor month). The i18n + the parity: no new copy owed (numbers only).

### F15 — remove «خروجی .ics» from the calendar toolbar
- calendar.html:80 ✓ — the `<a … href="/api/export/calendar.ics" download
  data-i18n="calendar.exportIcs">Export .ics</a>` toolbar chip.
- The retire: the toolbar chip goes; **the /api/export/calendar.ics ROUTE
  stays + the Settings export family stays** (the index's own scope). The
  carrier: calendar.html is a SHELL page in sw.js's precache (verified in the
  list) → the sw cache-name bump + the SHELL re-fetch ride the ladder
  (v481 → v482, this round's two SHELL movers: settings.html + calendar.html).
  The i18n keys `calendar.exportIcs` retire from BOTH dictionaries together
  (the parity gate).

### F16 — today highlighted in the rail's mini calendar
- nav.js:1131 ✓ — `const todayISO = new Date().toISOString().slice(0, 10)` —
  **the UTC day**: the highlight compares the cell's local ISO against a
  UTC-sliced "today", so outside 00:00–24:00 UTC the highlight marks the
  wrong day or none (Iran = UTC+3:30: the evening hours miss). The fix: the
  today key derives from the LOCAL calendar components (the same
  local-day grammar the app's `todayIn` family uses server-side).
- layout.css:825-831 ✓ — `.rail-cal-day.is-today` = the accent-soft
  background + the inset ring — **too quiet per the owner**. The fix: the
  filled brand badge shape (the S188 count-pill grammar: solid
  `--brand`/`--cta` fill + the contrasting numeral) — the day reads AT A
  GLANCE. (The exact strength is the spec's pin; the rebuilt spec proposes
  the filled-chip form and marks it the rebuild's proposal — the original
  spec's exact style was recycled.)

### F17 — the sadhana quadrant headings too small in «کارها»
- sadhana-board.css:223 ✓ — `.sadhana-wrap .q-title{font-size:12.5px; …}` with
  the smaller breakpoints at :852 (12px) and :926 (11.5px) — the quadrant
  headings on /to-do-list read as whispers. The fix: the heading scale lifts
  to the board's own title grammar (≈15-16px + 700, the breakpoints lifted
  proportionally) — the CSS is the island-carried sheet (rides the re-pin);
  **the Go twin** (sadhana_render.go — the server-rendered sadhana page's
  markup) is checked for any inline size echoes of the same values at build
  time (the twin review is the S2 arm; no Go byte is owed if the twin renders
  through the same CSS classes — the file's own render uses the shared sheet,
  so the expected delta is CSS-only).

### F18 — the whiteboard coordinates land at 2× the drawn point
- whiteboard.js ✓ (the sticky palette's positioning reads
  `canvas.lowerCanvasEl.getBoundingClientRect()` at :726 on the fixed
  #nb-page sheet — the family of the bug class; the DPR-2 geometry: CSS
  pixels vs device pixels diverge at deviceScaleFactor 2).
- **The class law, per the index: reproduce with deviceScaleFactor 2 BEFORE
  claiming** — the build session boots the e2e rig with
  `deviceScaleFactor: 2`, clicks a point on the whiteboard sheet, and asserts
  where the element actually lands; only a REPRODUCED 2× drift earns the fix
  bytes (the M40 record's own honest class: the whiteboard's DPR bug was
  recorded but never reproduced from Linux — the reproduction IS the arm).
  The fix shape (if reproduced): the sheet's coordinate math normalizes
  through `devicePixelRatio` (the fabric retina grammar: lowerCanvasEl CSS
  size vs the backing store's device pixels).

### F19 — the whiteboard background more minimal
- canvas.css:595-605 ✓ — `.notebook-page` carries the paper color + a 26px
  SQUARE grid (two linear-gradient lines). The owner wants the background
  MORE MINIMAL — candidates: retire the grid to a plain paper (or a much
  quieter dot grid at a wider pitch). **A MOCK goes to the gate** (the gate's
  sixth question): two candidates rendered (plain paper vs the quiet dot
  pitch), the owner picks, then the bytes.

### F20 — remove the کانبان row atop non-kanban views (desktop)
- **The census (this session's sweep):** EIGHT island pages carry the
  desktop-owned "← Kanban" back row (the S19-era affordance):
  sadhana.html:140 · tasks.html:111 · reports.html:122 · projects.html:117 ·
  settings.html:127 · whiteboard.html:124 · spark.html:135 · sparks.html:123
  — each a `btn ghost small` linking `/kanban` labeled nav.kanban («کانبان»).
  The desktop now owns the full nav rail (desktop-nav.js) + the "/" boots the
  DASHBOARD (the M31/S3 flip) — the rows are redundant chrome atop
  non-kanban views.
- **The fix rides the SOURCE** (scripts/sync-island.mjs's insert ops emit
  those rows — the generated-file law) and **the scope is the gate's seventh
  question**: all eight rows go, or any keepers (e.g. the spark detail page's
  breadcrumb-style back)? The gate answers before the bytes.

### F21 — the task-count numbers misaligned in their circles
- **The honest recycle fact:** the recon's exact-badge screenshot (ffff.png)
  was recycled with the sandbox — the upload folder is empty. The candidate
  census at the pin: the rail's count circles `.rail-group-count`
  (layout.css — the S188 badge: inline-grid + place-items center, 1.25rem
  circle, `line-height:1`, `font-size:.625rem` — the FA digits in Vazir sit
  differently in the circle) + the board's lane count pills
  `.detail-tab-count` (projects-bundle.css:10596 + devboard.css:1923 — the
  lane-tinted pill) + the sprint list's group counts.
- **The arm:** the gate's seventh-ish question is the owner's own pointer —
  WHICH surface (the rail's mini counts / the kanban lane heads / the sprint
  list)? — plus a fresh screenshot when convenient. The fix (whichever
  surface): the badge's centering grammar hardens (the numeral's optical
  centering for BOTH digit systems — the FA digits' Vazir metrics vs the Latin
  tabular-nums), pinned by a DPR-1 + DPR-2 screenshot probe in fa and en.

### F22 — the sticky-note edit modal (the #note-editor)
- app.js:4105 ✓ — the #note-editor dialog (the sticky-note edit modal —
  `dlg.className='dialog'`, the `.modal` form). components.css:215-223 ✓ —
  the `.modal`'s "Strong elevation" three-layer black shadow
  (`0 32px 80px rgb(0 0 0/0.42)` + `0 12px 28px …/0.32` + `0 2px 8px …/0.24`)
  = **the low-opacity black rim** the owner retires (D-200).
- **The fix:** the note-editor modal takes the app's STANDARD dialog
  proportions (the house modal size grammar — the same width/height family
  the other editors use) + the rim retires to the quiet hairline elevation
  the app's other dialogs carry. **The scope gate (the third question):**
  retire the rim on the note-editor ONLY, or the whole `.modal` family (every
  centered dialog — the components.css block serves them all)? The owner
  answers; the default (recommended) is the whole family for consistency —
  the very mandate of this round.

## 3. The cross-cutting classes (the round's own laws)

- **The DT-1 twin law (the owner's mandate verbatim):** every seed's web half
  ships with its desktop twin in the SAME round — the Go render twins
  (labels family, detail_card.go:41), the island re-pin (the CSS/JS/HTML the
  island byte-carries), and the sync-island.mjs SOURCE edits (every
  desktop-owned island file: desktop-settings.js, desktop-sync.js, the
  per-page back-row inserts, the new placeholder asset's manifest row).
- **The cache-bust ladder:** this round's SHELL movers are settings.html +
  calendar.html (both in sw.js's precache list — verified) → the sw
  cache-name bump **hibana-v481 → v482** + the SHELL re-fetch; every touched
  JS (settings-page.js, board-page.js, app.js, gallery-page.js,
  calendar-page.js, nav.js, tour.js, whiteboard.js, i18n-en.js/i18n-fa.js)
  bumps `?v=` on EVERY carrying HTML page; `check-cache-bust` owns the exact
  carrier list — the gate's answer is the record.
- **The i18n parity:** both dictionaries move together on every key change
  (`check-i18n-parity`); the Farsi bytes this round writes are the spec's §6
  character-code table's exact strings (the §73 law: every Farsi byte is
  re-proven with character codes, never the echo).
- **The island count law:** 126 → 127 exactly once (D-203), inside the ONE
  atomic re-pin per D-170; the pin moves ONLY with that commit; the island
  gate --check at the pin is the standing check.
- **The generated-file law:** desktop-owned island files are EMITTED — their
  source is scripts/sync-island.mjs; an artifact edit dies at regeneration
  (F11, F12, F20 all fix at the source).
- **The ×2 consecutive law:** every battery/probe re-run (the F01-style live
  probes included — this session's own probe ran twice).

## 4. The gate questions (the owner answers BEFORE any build bytes)

**ANSWERED 2026-12-22 (the owner, in chat, verbatim intent; zero build bytes
before these landed — they have now landed):**

1. **The timezone label style (F07):** how should the 39 options read? (a)
   `Tehran (GMT+3:30)` — the city + the offset, the current row's own style,
   [recommended]; (b) `Asia/Tehran — GMT+3:30` — the IANA key spelled out;
   (c) `Tehran` only, no offset. Free answer welcome.
   → **(a)** — `Tehran (GMT+3:30)`, every option the same shape.
2. **F11's already-clean confirmation:** the desktop's sync labels are
   verified «همگام‌سازی» at the pin (this audit §2-F11) — keep the seed as
   the census + ×2 probe with fix-only-on-found (recommended), or skip it
   entirely this round?
   → **keep** — the census + double-probe, fix only if found.
3. **F22's clean-edge scope:** retire the black-rim shadow on the
   note-editor modal only, or on the whole `.modal` family (recommended —
   the round's own consistency mandate)?
   → **the whole dialog family** (the `.modal` family).
4. **F13's mock:** the راهنما rework is mocked before bytes — approve the
   mock-first gate (recommended), or skip the rework this round?
   → **"Do it. I dont want to see the mock, check with vlm yourself."** —
   the rework builds THIS round, no owner mock; D-199 amended: the
   acceptance = the agent's own VLM check (fa + en screenshots of the
   rendered tour on the board + the dashboard) + the owner's live eyeball.
5. **F20's scope:** all eight کانبان back rows go (recommended), or keep
   any (which)?
   → **all eight go.**
6. **F19's mock:** two background candidates (plain paper vs a quieter,
   wider-pitch dot grid) — pick after seeing the mocks (the build session
   renders them into the report), or pre-answer now.
   → **pre-answered: the quieter, wider-pitch dot grid** (builds directly).
7. **F21's surface:** which count badge misaligns (the rail's mini-calendar
   rail counts / the kanban lane heads / the sprint list) — a fresh
   screenshot when convenient, or the free answer.
   → **the free answer: "the count for task item count for each quadrant in
   to-do-list boxes"** — the per-quadrant TASK-ITEM COUNT badges in the
   to-do-list (کارها) boxes — the sadhana quadrant counts (the same surface
   F17 lifts).
   (Plus the round's deltas: F03's surface pointer — which page shows the
   untranslated Labels hint — and F01's desktop half rides F12, recorded.)
   → **F03's surface pointer: the SETTINGS page** — the build session hunts
   the untranslated Labels hint there (the fa render) and shapes the bytes
   from the found string.

## 5. The push mechanics (the §70 law, this session's live proofs)

The classic tokens are DEAD (seven 401s through the records) — the
fine-grained PAT is the live form, ONLY through the login-username URL
`https://assadigit:<PAT>@github.com/…`; the dry-run push answering without a
401/403 is the ONLY write-scope proof (identity GETs prove nothing — §57's
sharpened law). The ceremony commit (this audit + the spec + the prompt)
pushes FIRST, after the dry-run proof. The §73 echo law holds for the whole
round: any mojibake/"weird Farsi" claim is re-proven with character codes.

## 6. Risks + the standing teeth

- **The carry risk:** 22 seeds in one round — the spec's slicing (S1 the web
  half, S2 the desktop half) keeps each session one-verifiable-object; the
  seeds' carriers ride the check-cache-bust gate's exact answers.
- **The F18 reproduction risk:** the DPR-2 claim is NOT a fix until
  reproduced with deviceScaleFactor 2 (the class law).
- **The F03 zero-byte risk:** no bytes for an unreproduced seed — the owner's
  pointer comes first.
- **The standing teeth at every commit (the standing law):** gofmt = the 34
  legacy files exactly (byte-exact scripts, never the Edit tool's space
  drift) · vet linux + GOOS=windows EXIT=0 · `go test -race ./...` EXIT=0
  with the '--- SKIP:' grep · the island gate --check at the pin (the pin
  moves ONLY with the atomic re-pin per D-170) · `node --check` on touched
  .mjs · the staged-diff secrets scan · the D-165 yaml parse-check · the F-7
  atomicity at every lane flip · the ×2 consecutive law for every
  battery/probe · the merge law for the release · the release-asset
  NAME-STABLE law · the §73 character-code re-proofs · check-cache-bust (the
  exact carrier ladder — the SHELL pages settings.html + calendar.html move
  → the sw.js bump v481→v482) · check-i18n-parity (both dictionaries move
  together) · escape-lint · bundle-size · css-bundles fresh · the
  generated-file law (desktop-owned files are EMITTED — their source is
  scripts/sync-island.mjs).
- **The supply-chain law (the M40 record):** a fresh npm-audit red is FIRST
  reproduced locally + read, never re-run blind.

## 7. The honest not-verified

- **The real Windows desktop UI** (D-183's class — F12's gear, F18's DPR, and
  F20's rows are all owner-machine witnesses; the CI arms keep pinning the
  pairs; the owner's machine takes v0.1.107 through the auto-updater).
- **The logo live probe through the web session** — still blocked (the test
  account aliassadi@live.com answers 401 on both workers with the block's
  password — the credential-rotation class; the owner's ONE input: the
  current password or the eyeball answer — does the SportSignal logo load in
  a plain browser at hibana.ir?).
- **The 27-inch acceptance** — the owner's own eyeball after the v0.1.106
  update (the M40 round's open witness; if the logo still breaks there after
  the update, the next dig starts at the wire arm's own print — the localapi
  log).
- **The F01 web-toggle deadness** — not reproduced (the probe says alive ×2);
  the deadness rides F12's desktop class per this audit's §2.
- **The original spec's §7 table + the F19/F16 style pins + F21's badge
  screenshot + F13's mock** — recycled with the sandbox; the rebuild's
  equivalents are pinned and marked as the rebuild's own proposals.

credentials used, not stored
