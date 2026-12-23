# The M43 spec — THE V0.1.109 REGRESSION ROUND (the five seeds' build law)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Round: M43 · the audit docs/audits/2026-12-24-v109-regressions-m43-audit.md
(the owner's order §2, the measured roots §3) · the build pre-approved by
the owner's imperative order + the standing continuation instruction — NO
gate round; the §5 defaults ride where the order leaves a value open.

## 1. Goal

The owner's five v0.1.109 acceptance reports closed COMPLETELY and HONESTLY
on BOTH halves (the DT-1 twin law): the desktop's activity collapse, the
ov boxes' rings + the meta register, the kanban look reverted to the M41
generation, the row-direction consistency, and the rail calendar's date
math — each verified by a live probe ×2, shipped as v0.4.1.87 (web) and
v0.1.110-desktop (the merge law).

## 2. Scope

IN: H01–H06 (below) + the M42 acceptance spec's G07/G08 arms re-recorded
with this round's intent + the m11 dashboard-fragment difftest joined to
the S13 CI lane (D-218) + the carrier ladder + the records tail.
OUT: any further kanban redesign past the verbatim M41 revert (the owner
named the generation; nothing new is invented); any ov-item anatomy change
past the direction law; the tasks-page layout; the activity feed's content
or API (zero API bytes — the collapse is presentational, the M42 law);
schema/migration/wire/dictionary bytes (zero); the logo live probe (the
standing 401 witness — no fresh credential was supplied this session; the
witness stands, honestly recorded, nothing more).

## 3. The decisions

- **D-212 — H01, the desktop's activity twin.** `dashActivitySectionHTML`
  (internal/localapi/dashboard_render.go:413-431) gains the web's exact
  grammar: `<section class="activity-section is-collapsed"
  id="dashboard-activity">` + the toggle button
  (`data-dash-collapse="dashboard-activity" aria-expanded="false"`, the same
  chevron svg the sibling heads carry) between the link and the panel's
  close. The is-collapsed class + the button ship COLLAPSED BY DEFAULT; the
  island's app.js v227 (initCollapseButtons) + dashboard-todo.css's
  `section#dashboard-activity.is-collapsed` rule already ride the desktop
  through board-bundle v8 — ZERO island bytes, Go bytes only, byte-parity
  with the web fragment proven by the m11 difftest GREEN ×2.
- **D-213 — H02, the per-box rings.** `public/css/dashboard.css`: G07's
  ring-retirement rule (`.dash-ov-panel > .dash-proj-lower > .card`) is
  REPLACED by the keep-the-ring law — each of the four status boxes carries
  its own 1px var(--line) ring + var(--card) fill + the house radius INSIDE
  the containing layer (both of the owner's orders live together: the bg
  layer behind them + a border box on each box). The container layer
  (G07's own ask) stays untouched.
- **D-214 — H03, the meta register.** `public/css/misc.css`
  `.ov-item-proj`: `color: color-mix(in srgb, var(--muted) 72%, transparent)`
  — the obviously-lighter, brighter register the owner draws ("less
  opacity and brighter"); the project dot's identity hue is a background
  and keeps its full strength; both themes ride the same mix; the family
  covers the dashboard's boxes + the tasks page's ovt rows + the desktop
  twins (same sheet through the island).
- **D-215 — H04, the kanban revert (the M41 generation, verbatim).**
  project-header.css: the whole M42/G08 diff retires (a clean revert to the
  fc5ea21f bytes — the per-status colored ring + the 3px inline-start lead
  edge + the pastel head strip + the rounded corners + the 0.55rem dot +
  the drag-over edge + the q-arrived accent border). devboard.css: the
  three G08 hunks retire (the /kanban lanes' `var(--card)` fill + 1px
  border + 14px radius + the head's rounded corners + the 0.65rem dot);
  the G02 comment block + every other M42 byte STAYS (the owner's fixed fa
  seat). The mother container's `var(--card)` wrapper background stands
  (never removed). The bundles regenerate (board-bundle v9 +
  projects-bundle v9). The M42 acceptance spec's G08 arms flip to assert
  the RESTORED look (the assertions move WITH the round's intent — the
  M41/F20 lane's own law, comments carrying the M43 order).
- **D-216 — H05, the row-direction law.** `dir="auto"` moves to the row:
  the `<a class="ov-item">` carries it; the title + proj spans drop their
  own attribute (helpers.ts:527-530 + tasks.ts:49-51 + the desktop twins
  ov_render.go:201-204 + ovtasks_render.go:69-72). The dashboard quadrant
  head joins: `dir="auto"` moves to the `.dash-todo-qcol` wrapper, the name
  strong drops it (dashboard.ts:437-440 + dashboard_render_todo.go:210-212)
  — the pair follows the heading's own language, one direction per card.
  The regression arm: a Latin-named project's meta renders on the SAME
  start edge as its Persian task title (the seeded fa probe, ×2).
- **D-217 — H06, the rail calendar's gd term.** `public/js/nav.js:1059`:
  `gd: jcMod(jcDiv(i, 153), 5) + 1` → `gd: jcDiv(jcMod(i, 153), 5) + 1`
  (the one-term transposition; every other copy in the tree already reads
  the correct order — the vendor, calendar-page.js, jalali-holidays.js,
  src/lib/jalali.ts). The regression arm: the Playwright clock pins
  2026-12-23 (fa) → the rail title «دی ۱۴۰۵» + the today cell's text «۲» +
  the cell's iso 2026-12-23 (the probe asserts the walk end to end, ×2).
- **D-218 — the lane arm (the honest process fix).** The S13 sync-scenarios
  lane's localapi `-run` list gains `|^TestM11DifferentialDashboardFragment`
  (the battery that caught H01 exists but rode NO lane — the m11 dashboard
  fragment byte-parity joins the standing CI law, the desktop.yml edit with
  the D-165 yaml parse-check).

## 4. The plan (the slicing)

- **S1 — the web half (hibana-source, ONE feature commit + the release):**
  D-213/D-214/D-215 (CSS + the bundle regen) + D-216 (markup) + D-217
  (nav.js) + the M42 spec's G07/G08 arms re-recorded + the new
  `e2e/m43-v109-regressions.spec.ts` (the five arms: H01's web re-pin
  [already green — the arm stands as the regression guard], H02 the ring
  measure, H03 the computed meta color, H05 the direction measure, H06 the
  clock-pinned rail calendar; fa+en, light+dark, ×2) + the carrier ladder
  (misc v25→v26 [21 pages] + dashboard v44→v45 [20] + project-header
  v52→v53 [20] + devboard v51→v52 [20] + nav.js v46→v47 [18] +
  board-bundle v8→v9 [2] + projects-bundle v8→v9 [2] + sw.js
  hibana-v483→v484 with the PREVIOUS anchor + package.json 0.4.1.87) + the
  ladder: `bun run verify` ×2 CONSECUTIVE + node --check on the touched JS
  + check-cache-bust + check-i18n-parity + escape-lint + bundle-size +
  precache (2410 KB ceiling — CSS-only deltas; a re-pin needs its written
  reason) + css-bundles fresh + the M43 acceptance spec ×2 + the FULL e2e
  family (the 5 chunks) + the push (the §70 dry-run proof first) → CI ×2 →
  the release lane cuts v0.4.1.87 → the CD ×2 → both workers re-probed ×2.
- **S2 — the desktop consumption half (hibana-desktop, the atomic D-170
  shape):** B1 the re-pin 14c64937/v0.4.1.86 → the S1 head/v0.4.1.87 + the
  strip/kept/banned anchors re-recorded for every S1-touched carrier + the
  desktop.yml DT-1 twins (WEB_REF + WEB_VERSION) + SYNC_REF + D-218's lane
  arm; B2 the Go twins (D-212's dashActivitySectionHTML + D-216's
  ov_render/ovtasks_render/dashboard_render_todo pairs); B3 the probes: the
  m11 difftest GREEN ×2 (the H01 byte-parity proof) + the S13 scenarios ×2
  at the new pin + the m25c settings probe (the standing G03 witness
  untouched) + probe-uiredesign's G08 assertions flipped BACK to the boxed
  look ×2 + the M11 browser probe's dashboard assertions re-recorded where
  the surfaces moved; B4 the release v0.1.110-desktop through the merge law
  (CI ×2 CONSECUTIVE at the pushed full-port head → the --no-ff merge
  carrying BOTH versions → the autorelease + the annotated tag → the tag
  lane ALL SIX → the digests re-checked → /releases/latest → both workers
  ×2).
- **The records tail:** RECON §77 + the PROGRESS M43 header/row + the
  worklog M43 entry + the next NEXT-SESSION-PROMPT + the spec §8 exit
  checklist closed one by one.

## 5. The recommended defaults (the owner pre-approved the build; these ride where the order leaves a value open)

- The revert's generation: **the M41/v0.4.1.85 bytes** ("the old kanban
  look (previous version)" — the immediately-previous look, verbatim, no
  invention). The M42/G08 comments retire with the hunks.
- The meta register's value: **72% of the muted token** (a visibly lighter
  line that still clears the AA floor at 0.72rem — the owner's "less
  opacity and brighter" read literally).
- The direction law's shape: **the row follows its heading's own language**
  (`dir="auto"` on the row/head wrapper — "make them both rtl, or ltr"
  answered as "both follow ONE direction, per row").
- The H01 toggle's shape: the exact web grammar (the chevron button the
  sibling heads carry — no new affordance design).
- The desktop release number: **v0.1.110-desktop** (the number is free —
  no owner burn since v0.1.109).
- The web release number: **v0.4.1.87** (the standing fourth-field ladder).

## 6. The exit checklist (done = every line checked, ×2 where the law says)

- [ ] H01: the m11 difftest GREEN ×2 at the S2 head; the desktop probe
      answers is-collapsed + the toggle works through the real app chain.
- [ ] H02: the four ov boxes each carry a ring, measured, fa+en light+dark.
- [ ] H03: the meta's computed color is lighter than the title's, measured
      (the luminance delta asserted), fa+en light+dark.
- [ ] H04: the lanes' rings + fills + pastel heads restored, measured on
      /kanban + /board.html + the project board, fa+en light+dark; the
      M42 spec's G08 arms flipped and green.
- [ ] H05: the Latin-meta-under-fa-title row renders ONE direction,
      measured; the tasks-page rows + the dashboard boxes + the quadrant
      heads all follow the law.
- [ ] H06: the clock-pinned rail calendar answers «۲» for Dec 23 + the
      vendor-parity arm (toG over the 1405–1406 year) green ×2.
- [ ] The carrier ladder: every mover's ?v= bumped on every page + sw
      hibana-v484 + check-cache-bust PASS.
- [ ] verify ×2 CONSECUTIVE (tsc · eslint 0 warnings · vitest · the prod
      build · portability · fn-shape · import-boundaries) + the full e2e
      family green + i18n parity + escape-lint + bundle-size + precache +
      css-bundles fresh.
- [ ] S2: the island gate --check OK **128** @ the S1 head; gofmt = the 34
      legacy files; vet linux + GOOS=windows EXIT=0; go test -race ./...
      EXIT=0 ×2 with the `--- SKIP:` grep empty; the S13 scenarios ×2; the
      staged-diff secrets scan zero; the D-165 yaml parse-check (the
      desktop.yml edit).
- [ ] The release: CI ×2 CONSECUTIVE → the --no-ff merge carrying BOTH
      versions → the annotated tag v0.1.110-desktop → the tag lane ALL SIX
      → the digests MATCH → /releases/latest answers → both workers
      re-probed ×2 {ok, schema 78}.
- [ ] The records: RECON §77 + PROGRESS + the worklog + the next prompt,
      every door ×2 green, the standing witnesses honestly carried (the
      logo probe's 401 class — no fresh credential this session).

## 7. The carriers ladder (S1)

app pages' ?v= bumps: misc.css v25→v26 (21) + dashboard.css v44→v45 (20) +
project-header.css v52→v53 (20) + devboard.css v51→v52 (20) + nav.js
v46→v47 (18) + board-bundle.css v8→v9 (board+sprint) + projects-bundle.css
v8→v9 (projects+project) + sw.js hibana-v483→v484 (the one SHELL re-fetch
picks up every moved ref) + package.json 0.4.1.86→0.4.1.87.

## 8. Zero-byte laws

ZERO migration/schema/wire/dictionary bytes. ZERO API bytes (the activity
feed stays server-rendered-but-hidden — the M42 law). ZERO Go bytes outside
D-212/D-216's four render functions + D-218's one workflow line. The
logo live probe: NOT RUN (no fresh credential supplied this session) —
the standing witness carried honestly, nothing claimed.

credentials used, not stored
