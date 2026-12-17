> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Audit 2026-12-18 — THE M28 POLISH ROUND (the owner's 11 named frictions)

The owner's call at the M28 open was **A — a polish round from their own use**,
and they named eleven frictions (all MEDIUM). This audit is the M25 ritual's
first half: what the real code says about each named item, on BOTH surfaces
(the web repo at the pin 7f6e8fe3 — main 6fede563's src/+public/ diff vs the
pin verified EMPTY at this session's open — and the desktop repo at full-port
5026bfd, the v0.1.101-desktop release). The spec (docs/specs/polish-round-m28.md)
carries the plan + the session slicing; this file carries the facts.

THE CLASSIFICATION LAW that decides each item's home: the desktop's pages are
ISLAND bytes (frontend/dist — checksum-pinned copies of the web repo's files,
emitted by scripts/sync-island.mjs; NEVER hand-edited), so a fix in a file the
island carries (board-page.js, devboard.css, app.js, base.css, dashboard.ts's
render twins…) is a WEB round first (the web-first law), consumed by the
desktop through the re-pin. A fix in a desktop-owned amendment (the
sync-island.mjs insert blocks, desktop-*.js controllers, the Go lanes) is a
desktop-only round. Three items need a live reproduce before their fix is
known (items 3, 9, 11) — the reproduce-first law; their suspects are recorded
here.

## Item 1 — the first page must be the DASHBOARD (desktop shows kanban first)

- **The web is ALREADY compliant.** Web "/" (public/index.html:18) fetches
  /api/auth/me and lands on `/app` (authed) or `/login.html`; `/app`
  (src/app.ts:451) serves **dashboard.html**. Zero web bytes owed.
- **The desktop's "/" IS the kanban board.** frontend/dist/index.html is the
  board document (the board.html copy — "Progress board — Hibana"), and the
  whole boot machinery is board-shaped: the entry guard
  (board-page.js:29 `location.replace('/kanban')` when no ?project=), the
  root-alias lanes (internal/ui/authinject.go:60 — main.go rewrites /kanban +
  /kanban.html + /board.html to the root document; KanbanIndexMiddleware
  stamps the live-auth state + the Wails runtime scripts), the login-first
  boot (main.go's head comment: "a stored live session boots straight into the
  board"), and desktop-login.js's post-login `location.reload()` (same URL).
- **The fix shape is ALREADY PRECEDENTED in the repo**: the router has the
  per-document lane pattern for island pages that are NOT the root —
  SprintMiddleware (authinject.go:167+, "/sprint.html") and SadhanaMiddleware
  (the /to-do-list lane) serve their island documents with the same
  live-auth + runtime-injection recipe. A DashboardMiddleware lane ("/" →
  the island's dashboard.html bytes) is the same law. The kanban page keeps
  its own path (/kanban — already served + aliased today).
- **Consumers that must be re-checked when "/" flips**: desktop-login.js's
  reload (same-URL — lands on the dashboard after login: correct),
  desktop-logout.js (same-URL reload → the login gate on the dashboard:
  correct), the offline page's "Open Kanban" link (router/pages.go — points
  at /kanban, still valid), the tray/quickaccess package (launches the exe →
  boots "/" → the dashboard; no URL knowledge), probe-chrome's first-paint
  arms (they boot "/" expecting the board — the lane flip re-points them,
  the F-7/D-170 law), and every probe that navigates to "/" or asserts the
  board-first shape.
- **Desktop-owned.** Zero web bytes.

## Item 2 — remove the "Kanban" navbar on top of the dashboard's header

- **The element**: `#dsh-back-board` — frontend/dist/dashboard.html:162, the
  M11 desktop-owned back affordance ("← Kanban", href="/kanban",
  hx-preserve). It is EMITTED by scripts/sync-island.mjs's amendment block
  (~line 3494-3500, "M11: the desktop-owned back affordance — the board is
  the app's home surface"), so the removal deletes the amendment + re-runs
  the sync (the dist file is generated).
- **The family, honestly recorded**: the same "← Kanban" back-link exists on
  ~10 island pages (sd-back-board S19, nt-back-board S22, sp-back-board S24,
  spk-back-board, tsk-back-board M6, arc-back-board M6, cal-back-board M7,
  dsh-back-board M11, prj-back-board M11, settings-back-board M16…), each
  emitted by its own sync-island.mjs amendment and each pinned by a probe
  (probe-tier1.mjs:158/223/315, probe-sparks.mjs:176,
  probe-settingspage.mjs:144, probe-reports.mjs:142,
  probe-projects.mjs:159/370, probe-notes.mjs:244, probe-chrome.mjs:146).
  THE OWNER NAMED ONLY THE DASHBOARD ONE. Once the home flips (item 1), the
  family's founding reason ("the board is the app's home") dies everywhere —
  but the others still work as page-level links to the kanban, and the rail
  already carries the Kanban entry (the nav partial's S205 rail-btn). The
  spec scopes item 2 to the DASHBOARD link only; the family sweep is a
  recorded option the owner can name later. Removing the dashboard link
  re-points probe-chrome's + probe-dashboard's back-link asserts (the F-7
  law: the probe amendment rides the same commit as the removal).
- **Desktop-owned.** Zero web bytes.

## Item 3 — adding a task auto-enters focus mode; focus must be opt-in

- **The feature**: S237 Focus Mode — a settings-gated toggle
  (localStorage `hibana-focus-mode`, DEFAULT OFF "forever" —
  focus-core.js:35 parseToggle), live through the hibana:focus-mode event
  (desktop-settings.js:996-1015 writes the same key as web settings). The
  board controller (board-page.js:60-75) owns the DOM half: the per-lane
  head buttons ([data-db-focus] blur + [data-db-focus-sheet] enlarge), the
  F / [ / ] / Esc keyboard layer, the dim recipe re-applied at every render
  tail, and board-load AUTO-RESTORE (board-page.js:2029 —
  autoRestore(enabled, last): re-enters the remembered lane ONLY when the
  user's toggle is ON).
- **The add-task paths (both read as innocent statically)**: the column's
  "+ Add task" (data-add → openEditor, board-page.js:1372-1374 — NO setFocus
  call) and the enlarge-sheet's sticky quick-add (Enter creates; **the sheet
  STAYS OPEN** — probe-focus.mjs's own §5 pins it: "the lane count +1 → the
  sheet STAYS OPEN").
- **The suspects for the owner's experience** (reproduce on the real desktop
  FIRST, then classify): (a) the owner's toggle is ON (they explored the
  settings panel) → every board LOAD auto-restores a lane + the dim
  survives every re-render, which reads as "it goes into focus by itself";
  (b) the enlarge sheet's stay-open after a quick-add reads as "adding a
  task enters focus on that column"; (c) a desktop-owned breakage none of
  the static reading shows. The DESKTOP probes never pinned the add-task →
  no-auto-focus law (probe-focus pins toggle/dim/sheet/auto-restore, not
  the add path).
- **The owner's law for the fix**: focus mode is entered ONLY by explicit
  user click/tap (or key), never by adding a task. If the reproduce shows
  island-byte behavior (the sheet-stays-open grammar, an auto-enter bug in
  board-page.js), the fix is WEB-FIRST (board-page.js + its tests
  src/tests/focus-mode-s237.test.ts byte-evaluate focus-core.js — the
  decision core is pinned), then the re-pin. If it is the owner's own
  toggle state, the honest answer is the toggle itself (already opt-in) +
  the sheet-stays-open fork: the spec carries BOTH roads; the build session
  asks the owner ONE question after the reproduce (keep the sheet open after
  a quick-add Enter — recommended, it is a batch-capture tool — or close it
  per add).
- **Reproduce-first; likely web-first (island bytes).**

## Item 4 — the web's ideas-column collapse, on the desktop

- **What the owner means (resolved)**: the PROJECT board's column collapse —
  every box header carries a [data-pd-col-collapse] chevron, folding hides
  the card list + Add button, persisted in the
  `hibana-pd-cols-collapsed` localStorage store (project-page.js:1327-1355,
  the owner's own past ask: "it must remain collapsed until the user
  de-collapse them"). The desktop's Lane B render of the project board
  ALREADY emits the chevron (internal/localapi/detail_board.go:88-94) and
  the island carries project-page.js — **so the project-board collapse works
  on the desktop today**.
- **The gap**: the STANDALONE board (web /kanban + the desktop's whole
  surface, board-page.js) has NO lane collapse at all — five fixed lanes,
  no fold. The owner (who lives on the desktop board) wants the ideas lane
  (and by extension every lane) collapsible "to have more space".
- **The fix**: a NEW lane-collapse feature on the standalone board —
  board-page.js (the per-lane head grows a fold chevron; the fold hides the
  cards + add row, the column shrinks to its head) + devboard.css (the
  folded shape) + the persistence contract (the SAME
  hibana-pd-cols-collapsed pattern — a board-scoped localStorage store,
  client-owned, zero wire bytes) + the i18n keys. WEB-FIRST (it is a web
  feature the web does not have yet either), consumed by the desktop via
  the re-pin. The desktop's battery: the difftest-kanban + probe-view arms
  grow the fold pair (the F-7 law).
- **Web-first (a new feature on both surfaces).**

## Item 5 — the project-switcher dropdown collides with the left rail (desktop)

- **The elements**: the board title IS the project switcher (board.html:66 —
  #db-project-switch; board-page.js:1050+ opens the popover, renderSwitchRows
  fills it), and the popover is `.db-switch-pop` (devboard.css:1357 —
  position:absolute, z-index 80, "above the rail panel (z 60-70)").
- **The collision**: on the desktop's /kanban the rail is the EDGE-AUTO rail
  (nav.js RAIL_EDGE_PAGES — the kanban paths moved there at S206), which
  grows its labels on hover; the popover opens under the title at the
  board's left edge, and the hovering pointer's rail-expansion overlaps the
  popover's left rows (the owner reads it as the two colliding; the popover
  paints ABOVE the rail, covering it — worse when the rail is expanded).
- **The owner's named fix**: left padding/margin on the dropdown so the rail
  never sits under it. The honest shape: a DESKTOP-owned CSS offset (the
  desktop's board pages run at the same full-bleed geometry as the web, but
  the owner named the desktop; if the build session's web reproduce shows
  the same collision on the web /kanban, the offset lands web-first in
  devboard.css instead — record + ask before crossing surfaces).
- **Likely desktop-only (a CSS amendment); the web check rides the build.**

## Item 6 — Refresh and Sync carry the same icon (desktop toolbar)

- **The root cause, byte-verified**: the desktop toolbar's two buttons carry
  the BYTE-IDENTICAL double-arrow refresh glyph —
  scripts/sync-island.mjs:1191 (#db-sync-button, the Sync CTA) and :1497
  (#db-refresh-button, the ghost) both embed
  `M23 4v6h-6 … M3.5 9a9 9 0 0 1 14.9-3.4L23 10M1 14l4.6 4.4A9 9 0 0 0 20.5 15`.
- **The web has NO same-icon pair**: the web /kanban toolbar has no Sync or
  Refresh button at all (board.html's toolbar: Back / switcher / Sprints /
  Labels); the web's sync badge family (chip-render.js:418 SYNC_ICONS —
  pending cloud+↓, syncing = the same double-arrow glyph but shown ALONE,
  synced cloud+✓, failed cloud+!) is already semantically distinct, and its
  comment names the syncing glyph "the header Sync button's own arrows" —
  a comment that itself went stale when the desktop added the twin pair.
- **The fix**: swap the DESKTOP Sync CTA's glyph to an exchange/upload-download
  shape (the honest metaphor for push+pull) in the sync-island.mjs amendment +
  desktop-sync.js's panel icons stay as they are; Refresh keeps the circular
  arrows. The web's chip-render syncing glyph MAY ride the same swap for
  cross-surface consistency (one-line, zero-behavior) — the spec carries it
  as the web half, landing web-first with M30's shared-chrome round.
- **Desktop-owned (the pair); the web's one-line consistency swap optional.**

## Item 7 — a "+" icon on top of each kanban column for fast task creation

- **The current state**: the standalone board's add affordance is at each
  lane's BOTTOM ("+ Add task" — board-page.js:703
  `pd-task-add` data-add; also the empty-state's pd-empty-add :584). The
  column HEAD (columnHtml) carries the title + count + (when focus mode is
  on) the focus/enlarge pair + the ⋯ ellipsis menu — NO "+".
- **The fix**: the head gains a "+" ghost icon-button (data-add on the
  lane's status — the SAME openEditor path the bottom button uses, zero
  new seams) in board-page.js + devboard.css, with the i18n aria/title keys.
  WEB-FIRST, consumed by the re-pin. The desktop battery arms grow the
  head-add pair (probe-view/probe-focus + the difftest-kanban arms).
- **Web-first (a new affordance on both surfaces).**

## Item 8 — the DELETE button is too small to cover its text (everywhere)

- **The root cause, byte-verified**: base.css:519-531 gives
  `.ghost.danger:not(.btn):not(.small)` the 1.75rem (28px) ICON-SQUARE
  shape (`inline-size: 1.75rem; padding: 0`) — the rule's own comment says
  it is for icon squares and EXCLUDES text-wide danger buttons
  (".btn.ghost.danger AND .ghost.small.danger (text buttons like the
  modal's Delete…) are EXCLUDED — they need the auto-width shape").
  **The shared confirm dialog's OK/DELETE button violates that exclusion**:
  app.js:437 builds it as plain `class="ghost danger"` (no .btn, no
  .small) → the 28px square → "DELETE" overflows it. The same violation:
  devboard.js:2413-2417 smFoot's confirm button
  (`(danger ? ' class="ghost danger"' : '')`), devboard.js:1639's task-editor
  Delete (`btn ghost danger` — SAFE: carries .btn), and any other
  text-carrying `ghost danger` without .small/.btn — the sweep greps every
  one (the owner: "make sure similar problem doesn't appear somewhere else").
- **The fix**: (a) the CSS law gets enforced at the SOURCE — every
  text-carrying ghost-danger button gains .small (or .btn where the shape
  fits), starting with app.js's confirm OK + devboard's smFoot; (b) the
  belt: base.css's square-shape selector narrows so a button with visible
  text can never get the 28px shape (e.g. also exclude
  [data-hib-confirm="ok"] — or better, the confirm CSS pins its own
  auto-width rule); (c) the sweep: `rg "class=\"ghost danger\"" js/` over
  every island page controller, each hit classified (icon ✕ squares stay;
  text buttons fixed); (d) the visual regression: the confirm's DELETE
  button measured ≥ its text in both EN and FA (the RTL + the
  "حذف" case the comment already names), on the modal + the smFoot pair.
- **WEB-FIRST (app.js + devboard.js + base.css are all island bytes),
  consumed by the re-pin; the desktop's difftest-modals arms re-point.**

## Item 9 — no option to edit a sticky note; four colors (yellow, green, pink, blue)

- **The sticky-family map (all verified)**: FOUR sticky surfaces exist —
  (1) the CANVAS board's fabric stickies (canvas.js): double-click opens
  the editing twin (textarea overlay, canvas.js:844-875), selection floats
  the SEVEN-pastel recolor palette (canvas.js:952+,
  NOTE_COLORS = 7 pastels), recolors persist through the canvas save path;
  (2) the NOTEBOOK/whiteboard stickies (whiteboard.js): the same twin +
  the same 7-pastel palette at parity (whiteboard.js:684-745), with the
  dark-sheet theming; (3) the dashboard's QUICK-NOTES (quicknotes.ts):
  full create/patch CRUD with color + sticky fields, the widget's own edit
  flows in app.js (:3700-3900 block); (4) the notes page's sticky VIEW
  (app.js:4141-4148, view toggle). **The web carries editing + recolor on
  every sticky surface.**
- **The desktop**: the island byte-carries ALL of the above (dist has
  canvas.js/whiteboard.js/sticky.js with the same code + the
  .sticky-palette CSS), and the desktop's canvas/whiteboard Lane B arms
  (canvas.go) own the data reads/writes — but **NO desktop probe ever
  pinned the sticky editing twin or the recolor palette**
  (probe-canvas.mjs covers placement/persist/promote only), and the owner
  reports "no option to edit" on their surface.
- **The owner's color ask** — "yellow, green, pink, blue" — does NOT match
  the existing 7-pastel palette (which adds orange #fed7aa + purple
  #e9d5ff + a second yellow), which means the owner is almost certainly
  NOT seeing the existing palette at all (they would have described seven
  colors) → the desktop surface they use is likely NOT painting the
  palette/edit affordances → a real desktop-side breakage, OR the owner
  means a surface this audit has not matched to their words.
- **The open question for the owner (ONE, A/B/C)**: which sticky surface do
  you mean — (A) the Canvas board's sticky notes, (B) the Notebook
  (whiteboard) sticky notes, (C) the dashboard's yellow quick-notes? The
  recommended reading is (A) or (B) (the fabric stickies), because the four
  named colors are sticky-paper colors and the canvas family is where
  "sticky note" lives in the app's vocabulary — and the desktop reproduce
  opens exactly there. The fix then: reproduce on the real desktop build
  (select + double-click a sticky; the palette + the editing twin should
  paint — if they do not, find the desktop-side break — the suspects: the
  palette's positioning math under the desktop chrome, the selection
  events under WebView2, a JS error killing the twin's mount), THEN the
  color set: the palette keeps its seven pastels or the owner's four —
  the owner's four named colors map to the palette's yellow #FFF59D,
  green #bbf7d0, pink #fbcfe8, blue #bfdbfe (a palette curation is a
  one-line WEB change riding the same round if the owner wants exactly
  four).
- **Reproduce-first on the desktop; the color curation (if wanted) is
  web-first; a desktop-side break is desktop-only.**

## Item 10 — dashboard recent activity: remove the colored chips, make it a low-key log

- **The elements**: the web render — src/routes/dashboard.ts:239-247
  (activityItemHtml: the title link + `STATUS_BADGE(p.status)` — the colored
  stage chip, e.g. "developing" — + the muted sub-line) and the CSS
  (layout.css:1515-1528, .activity-item/.activity-main — the projects-bundle
  carries the twin). The desktop's Lane B twin —
  internal/localapi/dashboard_render.go:130-145 (dashActivityItem, the same
  statusBadge() chip).
- **The fix**: drop the STATUS_BADGE/statusBadge chip from the activity item
  on BOTH renders; the line becomes the plain log row (title + note + time,
  muted, low-key — the link stays, the row stays a list item). The stage
  information is not lost: the projects section on the same dashboard shows
  every stage box with its projects. WEB-FIRST (dashboard.ts), the desktop
  twin in the SAME desktop round as the re-pin consumption (the desktop's
  render is Go — it flips with the desktop session, no pin dependency).
- **Web-first; the Go twin rides the desktop round.**

## Item 11 — the settings button on kanban (PC client) does nothing

- **The button**: the toolbar gear #db-settings-button (index.html:696, the
  v0.1.17 amendment) → #db-settings-dialog (index.html:376) via
  desktop-settings.js:264-266 (`if (!gear || !dlg || typeof dlg.showModal
  !== 'function') return`) and :1273-1285 (openSheet → `dlg.showModal()`).
- **The wiring exists and the harness proves the sheet**
  (probe-settings.mjs pins the gear → sheet round). The owner's real-app
  "does nothing" is a REAL REPORT the static reading cannot fully explain —
  the suspects: (a) openSheet's synchronous paint chain
  (localize/paintUpdateStatus/paintLangSeg/paintThemeSeg/paintFocusSeg/
  paintHotkeys) has NO try/catch — one throw anywhere kills the click
  BEFORE dlg.showModal() (the harness's DOM never trips it; the real app
  might); (b) the owner means a DIFFERENT settings button — the rail's
  Settings rail-btn (→ /settings.html, the M25c-probed settings page: works
  per its probe) or a ⋯ menu row; (c) a runtime-tag/loading-order miss on
  the real build. **Reproduce on the real PC build first** (click the gear;
  open devtools; read the console), then fix the exact cause. The defensive
  fix regardless: openSheet wraps the paint chain in try/catch so
  showModal() ALWAYS runs (a settings sheet must open even if a paint
  stumbles — the fail-visible law's cousin).
- **Desktop-only; reproduce-first.**

## The standing teeth this round must hold (carried into the spec)

- gofmt = the 34 legacy files exactly (never -w a legacy-list file); new
  files are the lawful target. The tab-vs-space file law: patch Go files
  through byte-exact scripts (the Edit tool's space drift is the M27 find).
- vet linux + windows; `go test -race ./...` with the '--- SKIP:' grep
  (decision 108); the island gate `--check` (125 files @ 7f6e8fe3 — THE PIN
  DOES NOT MOVE unless a web round lands first; the desktop consumption
  session re-pins and the gate moves WITH the re-pin, the M25b shape);
  the staged-diff secrets scan before every commit; the D-165 yaml
  parse-check before any workflow push.
- The F-7 atomicity: every battery/probe + its CI lane line in the SAME
  commit; the D-170 law: any lane-dependent amendment lands WITH the flip.
- The ×2 consecutive law for every battery/probe against the real localnode
  at the pin. The merge law for the release. The lane budget notes.
- The pin-vs-main diff must be re-verified EMPTY at every desktop session's
  open until the web rounds land and the re-pin moves it.

credentials used, not stored
