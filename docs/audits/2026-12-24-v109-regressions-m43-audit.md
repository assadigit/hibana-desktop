# The M43 audit — THE V0.1.109 REGRESSION ROUND (the owner's acceptance feedback, the five seeds)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-24 · Round: M43 (opened by the owner's v0.1.109 acceptance
feedback — the standing NEXT-SESSION-PROMPT's own law: "if the owner reports
regressions from v0.1.109, those are the seeds, with the file:line citations
re-verified at the new pin — never guessed") ·
Repos: hibana-desktop (full-port @ 4283d14, the M42 records tail; main @ the
bump b12e872 + the annotated tag v0.1.109-desktop) + hibana-source (web main
@ 14c64937 = v0.4.1.86 — the exact head the island pins).

## 1. The state at the open (verified live this session, never assumed)

- Both repos' heads verified after the sandbox recycle (the working copies
  survived under /home/z/my-project/repos): desktop full-port = 4283d14 (clean,
  in sync with origin); web main = 14c64937 (clean, in sync); the tag
  v0.1.109-desktop answers on the remote.
- The island gate: `node scripts/sync-island.mjs --check` → **OK, 128 files**
  @ pin 14c64937 / v0.4.1.86.
- Go 1.27.5 reinstalled from the go.dev tarball to $HOME/.local/go (the
  recycle took it). `gofmt -l` = the 34 legacy files exactly; `go vet ./...`
  EXIT=0 (linux) and `GOOS=windows` EXIT=0.
- **THE M11 DASHBOARD DIFFTEST RUN RED AT THE OPEN — the round's first
  measured fact**: `go test -run '^TestM11DifferentialDashboardFragment$'
  ./internal/localapi` (HIBANA_S13_SCENARIOS=1, the localnode at the current
  web checkout) FAILS at offset 93160 — the LIVE web fragment answers
  `<section class="activity-section is-collapsed" id="dashboard-activity">`
  while the DESKTOP's own render answers `<section class="activity-section">`
  (96,980 live bytes vs 96,233 local bytes). The desktop's activity twin was
  never landed in M42 — the honest root of seed 1, caught by the battery that
  exists but rides NO CI lane (the S13 lane's -run list carries the M7
  calendar arm, never the M11 dashboard fragment arm; the browser-probe lane
  `TestM11EmbedsProbe` drives the page, not the fragment diff). The audit
  records this as the round's own lane-gap fix (D-218).
- The rail calendar math REPRODUCED in isolation (the verbatim nav.js
  conversion block extracted and run against the vendored jalaali.min.js):
  `toG(1405,10,1)` — nav.js answers **2026-12-02**, the vendor answers
  **2026-12-22** (a 20-day drift); `toJ` answers MATCH both (the drift only
  bites the Jalali→Gregorian direction — the rail grid's start). Simulating
  the render walk for 2026-12-23: title «دی 1405», gridStart 2026-12-02,
  **todayCell# 22** — the owner's «22 دی» report reproduced exactly.
- The fa dashboard rendered live through the real server + Playwright
  (fresh DB, an fa/shamsi/Tehran user, two projects + four-status tasks) and
  read with the house VLM: the ov boxes measured border-in-container
  (`box0.border = 1px solid rgba(0,0,0,0)` — the rings retired by M42/G07);
  the item rows' title rides the link teal `rgb(41,112,115)` vs the meta's
  muted `rgb(92,92,92)`; the VLM's zoom read caught **the meta lines under
  LATIN project names rendering LTR (left-aligned, the dot on the left) while
  their Persian task titles render RTL** — seed 5's class, live.
- The kanban lane measured on /board.html at the pin: `border: 0px`,
  `background: rgba(0,0,0,0)`, `radius: 0px`, the head transparent + one
  hairline rule — M42/G08's minimal board, the exact state the owner rejects.

## 2. The owner's order (verbatim, the five seeds)

1. "You forgot to implement this: 1. فعالیت های اخیر section must be by
   default collapsed and only be shown by a button."
2. "in کارهای همه پروژه ها add some border box for each box. also the meta
   data (for example project name should have lighter and brighter text
   compare to main title ) for example (title) (less opacity and brighter
   color meta data) currently both text have same text color."
3. "you also removed the background behind all kanban board, each box needs
   a border box + a wrapp background that contain all of them , revert to
   the old kanban look (previous version) currently it's borderless and
   ugly."
4. "currently in to do list box , the subheading keeps ltr, while the main
   heading is rtl, make them both rtl, or ltr."
5. "the calender in sidebar, looks wrong it shows 22 دی while it is
   23 december and 2 دی."

## 3. The per-seed recon (every citation verified against the pin tree)

### H01 — the desktop's «فعالیت‌های اخیر» collapse twin (the honest miss)

The web arm shipped in M42/S1 and is live-correct (measured this session:
`#dashboard-activity` carries `is-collapsed`, the feed is
server-rendered-but-hidden, the toggle answers `aria-expanded="false"`, a
reload re-collapses). The DESKTOP's fragment is Go-rendered —
`internal/localapi/dashboard_render.go:413-431` `dashActivitySectionHTML`
emits `<section class="activity-section">` with NO `is-collapsed`, NO toggle
button (the head carries only the «رفتن به بخش پروژه‌ها» link) — the feed
rides expanded, and there is no affordance at all. The M42 audit's own
assumption ("expected CSS/JS-only, zero Go bytes — the desktop consumes the
island's dashboard") was wrong: the desktop consumes the island's
dashboard.html SHELL but renders the /api/dashboard FRAGMENT itself. The m11
difftest (§1) is the measured proof. The fix: the Go render joins the web's
exact grammar (`is-collapsed` + the toggle button + the honest
aria-expanded="false") — the CSS (dashboard-todo.css's
`section#dashboard-activity.is-collapsed` rule) and the JS (app.js v227's
initCollapseButtons) already ride the island, so the Go bytes complete the
twin with zero island bytes.

### H02 — the «کارهای همهٔ پروژه‌ها» per-box rings

M42/G07 (D-210) painted the row's containing layer (the owner's own order —
«کارهای همهٔ پروژه‌ها needs a layering, a bg layer behind them») and retired
the four cards' own rings inside it
(`public/css/dashboard.css:132-136`: `.dash-ov-panel > .dash-proj-lower >
.card { background: transparent; border-color: transparent; box-shadow:
none; }`). The owner's new order: "add some border box for each box" — the
four status boxes each get their ring back (the container layer STAYS — both
of his orders live together: the bg layer behind them + a border box on each
box). The desktop rides the same island CSS (board-bundle v8 carries
dashboard.css) and its Go fragment markup already renders the `.card
ov-box` family (ov_render.go:212) — CSS-only, the island flows it.

### H03 — the meta register (the project-name line lighter than the title)

Measured at the pin (fa, light): the item's title rides the LINK teal
`#297073` (the `<a>`'s grammar) at 0.85rem and the project line the MUTED
`#5C5C5C` at 0.72rem (`public/css/misc.css:1232-1242` `.ov-item-proj`) —
different tokens, but in the claude dark theme the pair (`--link:#d9997f`
vs `--muted:#9C9C9B`) sits close enough to read as one family, and the
owner's eye says "same text color" — his order outranks the token math. The
fix: the meta line steps DOWN to the obviously-lighter register the owner
draws ("less opacity and brighter") — `color: color-mix(in srgb, var(--muted)
72%, transparent)` on the text carrier (the project dot's identity hue is a
BACKGROUND — it keeps its full strength), applied to the whole ov-item-proj
family (the dashboard's four boxes + the tasks page's ovt rows + the
desktop's twins, which ride the same sheet).

### H04 — the kanban look REVERTED to the M41 generation (the owner's rejection of the minimal board)

M42/G08 (D-211) retired the lane heads' pastel tints + the lanes' boxed
rings (project-header.css: the `.pd-col` base ring at :246-248, the
per-status colored ring + 3px lead edge at :408-410, the drag-over edge,
the q-arrived accent border, the pastel head strip + rounded corners, the
0.55rem dot; devboard.css: the /kanban lanes' `var(--card)` fill + 14px
radius + 1px border at :1476-1490, the 0.65rem dot) — the owner's verdict:
"currently it's borderless and ugly… revert to the old kanban look
(previous version)". The revert restores the v0.4.1.85 (M41) hunks verbatim
(project-header.css: the whole M42 diff is G08 — a clean file revert;
devboard.css: the three G08 hunks revert, the G02 comment block stays — the
owner's fixed fa seat is NOT touched) + the bundles regenerate. The mother
container's wrapper background (`.db-frame`'s `var(--card)` fill,
devboard.css:36-41) was never removed — it stands, exactly the "wrapp
background that contain all of them" the owner asks for.

### H05 — the subheading's direction (the dir="auto" split)

The ov-item pair carries `dir="auto"` on BOTH lines independently
(src/routes/projects/helpers.ts:528-529 — the dashboard's four boxes;
src/routes/tasks.ts:50-51 — the tasks page rows; the desktop twins
ov_render.go:202-203 + ovtasks_render.go:70-71): the TITLE resolves its own
first-strong character and the META resolves its OWN — a Persian task title
(RTL) under a Latin project name (LTR) renders the two lines in OPPOSITE
directions in one card. The VLM caught it live on the seeded fa dashboard
(the "Branding Sprint" meta lines left-aligned with the dot on the left
while every Persian title reads RTL). The owner's order: "make them both
rtl, or ltr" — ONE direction per row. The fix: `dir="auto"` moves to the
ROW (the `<a class="ov-item">` — its first strong character IS the title's,
the row's first content) and both spans drop their own attribute, so the
meta line follows the title's direction everywhere (a Latin name inside an
RTL row renders as an embedded run, right-aligned with its dot at the
start edge — the bidi-correct, consistent shape). The same class on the
dashboard's quadrant head (the name strong + the sub span,
dashboard.ts:437-440 + the desktop twin dashboard_render_todo.go:210-211)
gets the same treatment (the pair follows the name) — the belt for the
"to do list box" reading of the owner's words.

### H06 — the rail calendar's «22 دی» (the swapped gd term)

`public/js/nav.js:1059` — the inlined jalaali `jcD2G`'s day-of-month term
reads `gd: jcMod(jcDiv(i, 153), 5) + 1`; the vendored library, calendar-
page.js's own inline (:59), jalali-holidays.js (:45), and src/lib/jalali.ts
(:47) ALL read `div(mod(i, 153), 5) + 1` — the two calls are transposed in
nav.js ONLY. The toJ direction happens to survive (it consumes only the
gy term), which is why every date LABEL in the app is right while the rail
grid's START (jcToG) is 20 days early: Dey 1 answers Dec 2 instead of Dec
22, the walk maps today (Dec 23) onto cell #22, and the owner reads
"today = 22 دی" under the «دی» title. The fix: the one-term swap + the
regression arm (a clock-pinned Playwright probe: Dec 23 2026 → the rail
title «دی ۱۴۰۵» + the today cell «۲», ×2). The desktop rides the island's
nav.js — the re-pin flows it.

## 4. The gate (the owner's order is imperative)

The message's verbs ARE the order ("must", "add", "revert", "make them
both") — the standing continuation instruction pre-approves the build with
no gate round. Every ambiguity carries its recommended default inside the
spec (§5): the revert's exact generation (M41/v0.4.1.85), the meta register
value, the direction law's shape, and the desktop lane-gap fix. The
one-sentence answers the round does NOT guess: none — every seed's root is
measured in §1/§3.

## 5. The shaped round (the slicing)

S1 the web half (hibana-source: H02+H03+H05 CSS/markup + H06 nav.js + the
M42 acceptance spec's G07/G08 arms re-recorded with the revert's intent +
the NEW M43 acceptance spec + verify ×2 + the full e2e family + the release
v0.4.1.87 + the CD ×2) → S2 the desktop consumption half (the atomic
D-170 re-pin to the S1 head [128 stays] + H01's Go twin + H05's Go twins +
the m11 difftest GREEN ×2 + the probe twin-sweep + the D-218 lane arm +
the v0.1.110-desktop rung through the merge law) → the records tail
(RECON §77 + PROGRESS + the worklog + the next prompt). The web-first law
owns the order: ZERO desktop bytes before the web head exists.

## 6. The standing teeth verified on the fresh clone (this session)

gofmt = the 34 legacy files exactly · `go vet` linux + `GOOS=windows`
EXIT=0 both · the island gate `--check` OK **128** files @ 14c64937/v0.4.1.86
(the pin UNMOVED) · the m11 difftest RED recorded (§1 — the H01
measurement, not a flake) · the staged-diff secrets scan before every
commit · the §70 dry-run push proof before every push.

credentials used, not stored
