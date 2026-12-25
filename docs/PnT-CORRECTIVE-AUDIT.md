# P&T Corrective Round — Pre-Implementation Audit (Session: AUDIT-1)

Date: 2026-12-25 · Scope: **audit only, zero product bytes changed** · Web at
`5f2858ac` (main; island pin `69a6fcd0` = v0.4.1.91, live on hibana.ir, both D1s at
schema 79), desktop at `516c544` (branch `full-port`, past the `v0.1.114-desktop`
release published 2026-12-25T13:48:21Z).

Inputs compared: (a) this corrective specification, (b) the uploaded approved visual
concept `Hibana Projects and Tasks Dashboard.png` (two VLM passes), (c) the real code
in both repos, (d) the original implementation pack (`Hibana-Projects-and-Tasks-Implementation-Pack.zip`).

---

## 0. Executive summary

The original P&T round (sessions 00–06b + D1) delivered the **structure and the
behavior** almost exactly to spec, and shipped live on both platforms. The corrective
round is therefore **a composition + presentation correction**, not a rebuild:

1. **One true defect of redundancy**: the old S72 amber banner "Untouched for 2+
   weeks" (`dash-stale-row`) was never retired when the check-in control landed —
   two competing "attention" surfaces in the same Projects panel.
2. **The check-in "badge 31"**: it is the honest `due.length` of a query that has
   **no status filter** — it counts **`spark` (raw idea) projects too**, and since
   migration 0079 gave every pre-existing project `last_checked_at = NULL` (read as
   `created_at`), nearly every old project in the account is "due". The concept's
   "3 projects to check" counts only the **five lifecycle states**. 31 is real per
   the current query but **over-scoped vs. the approved design**.
3. **Composition drift vs. the concept**: the concept is **one white parent card →
   borderless tinted subsection surfaces → plain rows**. The implementation is
   **bordered panel → bordered box → bordered row** (3 outlined layers on each
   side). This is the "layers of outlined boxes" the spec calls out.
4. **Task typography**: confirmed at CSS level — `.ov-item-title` renders in
   **teal** (`a { color: var(--link) }` inherits), weight **400**, `0.85rem`; the
   project line rides at `0.72rem` at **72% opacity**. Both are the exact defects
   §5 describes.

---

## 1. Component inventory (where everything actually lives)

### Web (`/home/z/my-project/hibana-source`)

| Concern | File | Evidence |
| --- | --- | --- |
| P&T section render (parent head, Projects panel, check-in control, stale row, stage carousel builder, Tasks panel) | `src/routes/dashboard.ts` | `dash-pt-head` 673–675 · Projects head + check-in 683–689 · stale row 695–706 · `stageCarouselHtml` 623–635 · `statBox` 286–318 · `tasksPanelHtml` 642–660 · `checkInControlHtml` 597–610 · due query 179–185 |
| Task aggregation (4 categories + per-surface cap + per-task attribution + hue) | `src/routes/projects/helpers.ts` | `loadOverviewData` 412–466 (cap arg; dashboard passes 5 at dashboard.ts:193) · `ovBoxHtml` 525–561 · `dashboardOverviewRowHtml` 586–588 (fixed order Ideas→Problems→Plans→In Progress) · `projectHueVar` 519–523 |
| Check-in domain rule (14d, UTC-safe, one definition) | `src/lib/checkin.ts` | whole file |
| Check-in reset endpoint (stamps ONLY `last_checked_at`) | `src/routes/projects/index.ts` | POST `/api/projects/:id/check-in` |
| Project-page once-guard reset | `public/js/project-page.js` (v93) | the entry POST seam |
| Carousel driver (stride, dots, `1–3 of 5` range fill, at-start/at-end) | `public/js/app.js` (v232) | `syncStatCarousel` family, 2296–2360 region |
| Check-in popover wiring (FAB-menu recipe, Esc, outside click) | `public/js/app.js` | 1202–1230 region |
| Deep-link locate + flash on the Kanban | `public/js/project-page.js` | `pdLocateDeepTask` |
| Dashboard CSS (panels, carousel, stage boxes, kanban rows, check-in, stale) | `public/css/dashboard.css` (v50) | stage-box chrome 1004–1010 · kanban card border 376–388 · title-only row 399–405 · ov inner layer 216–222 · stale row 1062–1108 · empty-stage hide ≤640px 302–304 |
| Shared ov card/row CSS (**also used by projects.html + tasks.html**) | `public/css/misc.css` (v26) | `.ov-box` 1161 · `.ov-item-title` **1195–1201 (no weight, no color → teal link)** · `.ov-item-proj` 1238–1248 (72% muted) |
| Teal link ink (the title color root cause) | `public/css/base.css:289` | `a { color: var(--link) }` |
| Theme tokens | `public/css/variables.css` | `--st-planning/-queued/-developing/-awaiting_dev/-operational` 210–214 · text ladder 447+ · `--warn` 154 |
| Bundles that inline the above (must be rebuilt on any CSS change) | `scripts/build.mjs` | board-bundle.css, projects-bundle.css include dashboard.css + misc.css |
| Stage vocabulary | `src/lib/html.ts:15–21` | Planning / Up Next / Developing / On Hold / Operational |
| Unit suite pinning the P&T behavior | `src/tests/projects-tasks-dashboard.test.ts` | 18 pins incl. cap-5, per-task attribution, due list, eligibility, scope |
| e2e pinning P&T visuals | `e2e/` | s121, s140, s184, s258, analytics, viewport, a11y, fa-locale-guard, screenshots.spec (visual baseline) |

### Desktop (`/home/z/my-project/hibana-desktop`, branch `full-port`)

| Concern | File |
| --- | --- |
| Byte-exact fragment twins | `internal/localapi/dashboard_fragment.go` (dashProjectsSectionHTML) · `checkin_render.go` (control + due query + popover) · `dashboard_render.go` |
| Store v16 (check-in column) + sync contract + write twin | `internal/store/…`, `POST /api/projects/:id/check-in` in `detail_family.go` |
| The island (byte-copy of the web's public/ + `?v=` refs) | island re-pin ritual, `scripts/re-pin-anchors.mjs`, `desktop.yml` WEB_REF/WEB_VERSION/SYNC_REF |
| P&T probe arm | m11 browser probe (59 checks) + m22b project-detail probe + the difftest family |

**Law to carry into the corrective round:** every web HTML/CSS/JS byte that changes in
the P&T area has a Go twin or an island byte — the twins must land byte-exact in the
same round, with the version bumps (`app.js`, `i18n-en.js`, `i18n.js`+lazy fa,
`dashboard.css`, `misc.css`, `project-header.css` when touched), the bundle rebuild,
the D-170 atomic re-pin, and the battery re-run.

---

## 2. The "31" — what it actually represents (spec §1 audit ask)

`checkin-count` renders `due.length` from `src/routes/dashboard.ts:179–185`
(twinned in `checkin_render.go:loadCheckinRows`):

```sql
SELECT id, title, status, last_checked_at, created_at FROM projects
WHERE user_id = ? AND deleted_at IS NULL AND (archived_state IS NULL OR archived_state != 'offline')
  AND ((last_checked_at IS NULL AND created_at <= ?) OR last_checked_at <= ?)   -- ? = now − 14d
ORDER BY COALESCE(last_checked_at, created_at) ASC, title ASC
```

Facts, established from code (live probe blocked — see §8):

- **It is NOT a duration and NOT the total project count.** It is the number of
  rows this query returns — projects whose effective check-in
  (`COALESCE(last_checked_at, created_at)`) is older than 14 days.
- **There is no status filter.** `status='spark'` (raw idea captures — a sixth
  status that is NOT one of the five lifecycle states) is counted. The pack's
  Session 3 spec says "All five lifecycle states are eligible"; the concept shows
  "3 projects to check" over the lifecycle projects (Building Second Brain,
  GitCurator, Elixir). The carousel itself only shows the five
  (`PROJECT_STAGES` filter, dashboard.ts:82) — so the badge counts a **wider
  population than the section it sits in**, dominated by sparks.
- **Migration 0079 never backfilled stamps** (documented policy: NULL reads
  `created_at`). So for the owner's account, every project not opened since the
  feature shipped reads due on its creation date — the number is dominated by
  "never checked since the feature existed", which the concept's example data
  (real check-in ages: 3 months / 2 months / 26 days) does not model.
- **Conclusion / recommendation:** 31 = the count of ALL active projects (sparks
  included) past the 14-day threshold on that account. To match the approved
  concept the corrective round should scope the due query (and its desktop twin)
  to `status IN (PROJECT_STAGES)` — the five lifecycle states — making the badge
  count exactly the population the Projects subsection displays. This is a
  **decision point for the owner** (flagged in the next-session prompt): if the
  owner wants sparks trackable for check-in, keep the scope and the number is
  honest — but then the concept's "3" is unreachable on that account and the
  panel must paginate/scroll the list (the popover already scrolls at 18rem).

## 3. Task counts & aggregation — verified consistent (spec §1 audit ask)

- Category counts come from ONE `COUNT(*) GROUP BY status` query
  (`loadOverviewData`, statuses `idea/planned/in_progress/bug`) scoped to active
  projects (deleted + archived-offline excluded); the preview rows come from the
  same scope, capped per-surface (5 on the dashboard) — count pill shows the FULL
  count while only 5 previews render (unit-pinned at
  `projects-tasks-dashboard.test.ts:141,177`).
- The Tasks head total `{n} open` = `idea + planned + in_progress + bug`
  (dashboard.ts:645) — the same four buckets, one addition. The spec's worked
  example (18 + 2 + 14 + 0 = 34) matches the formula. **No competing source of
  truth found; nothing to fix here — preserve.**

## 4. Concept vs implementation — the visual gap list (VLM, two passes)

The approved concept, precisely: **one large white parent card** ("Projects &
Tasks" header with subtext) containing the Projects area, a thin divider, then the
Tasks area; **no nested outlines anywhere** — the only outlined elements are the
circular carousel arrows. Specifically:

| Concept | Current implementation | Verdict |
| --- | --- | --- |
| Check-in: compact **panel** in the Projects head row — icon + "Project check-in" + "You haven't checked on some projects recently." + "3 projects to check" pill + chevron; project list with dates | Compact **pill toggle** (`checkin-toggle`, clock icon + label + count) with a hidden popover carrying title/list/dates | **Rebuild presentation** — the "which projects / when" info must be visible without a click (panel), per spec §3 |
| Orange "Untouched for 2+ weeks" banner: **absent** | **Present** (`dash-stale-row`, dashboard.ts:695–706 + dashboard.css:1062–1108, amber border + lead bar + chips) | **Remove entirely** (redundant with check-in; the spec explicitly retires it) |
| Stage cards: **borderless, stage-tinted backgrounds** (light blue / mint / peach), icon chip + label + count pill | White cards with 1px border + shadow (`dashboard.css:1004–1010`) | **Restyle to tinted borderless** |
| Project rows: plain text, **colored vertical accent bar**, bold name, **calendar + "N units ago" date** | Bordered mini-cards (`.card.stat-kanban-card`), title-only face (S115 removed the meta line), no date | **Restyle to rows + accent bar + date** (use the check-in vocabulary: "Checked {x}" / last-checked; fall back to updated/created per the 0079 policy for never-checked rows) |
| Stage header: icon in tinted circle + bold label + count pill; equal cards | Same anatomy (`board-col-head`) — **already correct** | Preserve |
| Carousel footer: "1–3 of 5" pill + "Project stages" caption + "Browse all projects →" | `stat-range` (JS-filled) beside dots + per-box "View all" muted links + head "Go to projects" | Position indicator ✓ present; copy/link placement is minor polish |
| Empty stage: (not visible in concept — spec: "professional empty state", "keep empty stages accessible") | `kanban-empty` "Nothing here yet" + **hidden ≤640px** (`is-empty`, dashboard.css:302–304) | New empty-state copy + **un-hide on mobile** (dots recompute dynamically — safe) |
| Tasks: four **borderless surface cards**; head "Tasks · 34 open" + "Explore all tasks →" | Tasks panel card → **inner containing layer with its own border** (`dash-proj-lower`, dashboard.css:216–222) → four bordered `.ov-box` cards | **Drop the inner layer ring; soften the box chrome** (M42/G07 + M43/H02 orders are superseded by this corrective spec on the dashboard surface) |
| Task rows: strong dark titles; (concept shows a shared footer project name — **superseded by spec §5**) | `.ov-item-title` teal / 400 / 0.85rem; per-task `.ov-item-proj` 0.72rem @ 72% muted with hue dot | **Fix typography** (neutral ink, ≥600 weight, better contrast); KEEP the per-task attribution + hue dot (already better than the concept) |
| Empty category: icon + "No tasks in progress" + helper line | `ov-empty` "Nothing here" | Replace copy per category (quiet, not broken-looking) |
| Parent: ONE card, Projects + divider + Tasks | TWO sibling panel cards under a plain `dash-pt-head` h2 strip | **Merge to one parent panel** (see §5-A) |

## 5. Corrective plan skeleton (for the implementing session — ordered by the spec's priorities)

### A. Composition (spec §2+§6 — highest priority)
- Merge the two sibling panels into **one parent panel card** ("Projects & Tasks"
  head strip) with Projects body → hairline divider → Tasks body.
  - The collapse-store id `ov-tasks` and the Settings hide keys must survive: keep
    the ids on the subsection elements (the collapse button + `.is-collapsed`
    behavior target the subsection, not the removed panel). Same for the
  `dash-projects-section` grid + section-order settings (todo/projects/notebook/
  activity) — the merged block stays ONE entry in the order list.
  - Desktop twin: `dashboard_fragment.go`'s `dashProjectsSectionHTML` follows
    byte-exact.
- Remove: the `dash-proj-lower` inner ring (Tasks side), the stat-box own card
  chrome (Projects side — becomes tinted borderless), the `stat-kanban-card`
  border (rows become plain rows with accent bars).
- Keep: one hairline divider between subsections; spacing/typography hierarchy.
- **Shared-surface guard:** `.ov-box/.ov-item` classes are shared with
  projects.html (`overallTasksHtml`) and tasks.html. Restyle the dashboard surface
  through **panel-scoped selectors** (`.dash-ov-panel .ov-item-title {…}`) OR fork
  the builders — do NOT blanket-change the shared classes without re-running the
  projects-home/task-page suites. Recommendation: scoped overrides first; fork
  only if the projects home must stay exactly as-is.
- Rebuild the bundles (`scripts/build.mjs`), bump carriers, refresh `?v=` refs.

### B. Check-in (spec §3)
- Delete the `dash-stale-row` render from `dashboard.ts` (and the desktop twin
  builder) + retire its CSS block; `projects.html?stale=1` filter page stays.
- Replace the pill toggle with the **compact reminder panel** in the Projects
  head row (concept anatomy): icon + "Project check-in" + reason line + "N
  projects to check" pill + chevron/`Review projects` action; the due list
  (name + "Checked {x}" / "Not checked yet", oldest first) opens from it —
  keep the existing popover/aria/Focus-restore machinery and the **40px tap law**
  (a11y baseline), or expand inline if that reads better; the zero state stays
  quiet ("All caught up").
- **Scope decision (owner)**: add `AND status IN (planning, queued, developing,
  awaiting_dev, operational)` to the due query + the Go twin, or keep sparks. See
  §2. If scoped: re-pin `projects-tasks-dashboard.test.ts` eligibility/scope pins
  (:306, :339) and the desktop m11 due-state arm.
- Business rules are UNCHANGED (14d, once-guard reset, NULL→created_at, sync
  monotonic law) — do not touch `lib/checkin.ts`, the POST route, or the sync
  contract beyond the scope filter if chosen.

### C. Carousel cards (spec §4)
- Tinted borderless stage surfaces (per-stage tint tokens; dark-theme twins in
  `claude-dark-theme.css`), keep equal card heights, plain rows with accent bar +
  bold name + last-checked/updated date, professional empty state copy, un-hide
  empty stages at 640px, keep the drag-to-change-status + whole-card navigation +
  snap rail + dots + range indicator + at-start/at-end behavior.

### D. Tasks (spec §5)
- Title: `var(--text)`, weight 600, `0.85–0.9rem`; project line: keep hue dot,
  raise to ~`0.75rem` at full-opacity muted; consistent row rhythm + subtle
  separators; per-category quiet empty state ("No tasks in progress" +
  helper line); keep 5 previews, counts, View all, deep-links, order.

### E. Verification (spec §9+§11)
- Light + dark, EN + FA (RTL), 1440/980/390; the five stages; attribution;
  check-in reset flow; live screenshots before/after; VLM compare against the
  concept; `npm run verify` (unit+e2e full battery, ~3–4 min), i18n parity,
  cache-bust + dist-wiring checks; desktop: byte-parity difftests, m11 probe
  ×2, race ×2, go vet/test, island regen idempotent, D-165 yaml parse; release
  only per the merge law.

## 6. Tests that will need re-pinning (inventory)

- `src/tests/projects-tasks-dashboard.test.ts` — the render-beside-heading pin
  (:274) if the control becomes a panel; eligibility/scope (:306/:339) if the
  due query is scoped.
- `e2e/s184-section-grammar.spec.ts` — subsection title rungs (16px) survive the
  merge; verify.
- `e2e/s121-projects-overview.spec.ts`, `s140-ov-tasks.spec.ts`, `s258-ux-polish.spec.ts`,
  `analytics.spec.ts` (deep-link href + grid pins), `viewport.spec.ts`,
  `a11y.spec.ts` (tap floor), `fa-locale-guard.spec.ts` (new EN/FA pairs),
  `screenshots.spec.ts` (dashboard visual baseline height re-pin — the M42
  house precedent).
- Desktop: m11 browser probe P&T arm (parent head, subsections, quiet control,
  popover zero state, `1–3 of 5`, four-box order, `?task=` deep-links) + the
  m11 due-state arm + the m22b detail probe; the full differential family.

## 7. What is already correct — preserve (do not rebuild)

- Five-state carousel with equal 3/2/1 responsive stride, snap, dots, range
  indicator, disabled ends, stage vocabulary.
- Check-in **business logic** end-to-end (14d rule, once-guard, sync contract,
  monotonic newest-wins, store v16).
- Task aggregation + per-task attribution + hue dots + stable-ID deep-links +
  flash locate; counts consistency.
- The collapse store, Settings hide keys, section order settings, skeletons.
- The Kanban board itself, project detail, to-do, notebook, activity,
  Continue strip (scope protection).

## 8. Honest limits of this audit session

- **Live probe blocked**: the supplied test account (`aliassadi@live.com`) answers
  `invalid_credentials` on `https://hibana.ir/api/auth/login` (email + username
  variants, 4 attempts, well under the 30/60s limiter — no lockout). The live
  dashboard could not be fetched, so the "31" breakdown (how many of the 31 are
  sparks) is established from code, not measured. **Action for owner:** verify the
  password / supply a fresh one for the implementing session's live QA pass.
- **The classic GitHub token (`ghp_…`) is REVOKED** — it answered 401 at this
  session's push (the D1b release close already recorded the same); pushes this
  session rode the fine-grained PAT. The corrective session should use the
  fine-grained PAT.
- The working trees show ~1697 mode-only changes (0 insertions/deletions — clone
  umask artifact); ignore them; never `git add -A`.
- Sandbox state: Go 1.27.5 at `/home/z/.local/go` (`GOTOOLCHAIN=local`);
  web deps installed; `npm run verify` ≈ 3–4 min.
