# S08 — The Owner's Five Orders: Spec (web + desktop twins)

Filed 2026-12-26, the S08 clarification session. ZERO product bytes this session —
this file + the session prompt (`S08-SESSION-A-PROMPT.md`) are the round's brief.
Everything below was verified against the repos at the open (web `main` @
`7dc4a485`, v0.4.1.94 CD-live; desktop `full-port` @ `3ff0e63`, v0.1.116-desktop
released, island @ `0d9a98d2` = v0.4.1.94). **Re-verify every file:line at the pin —
never assume this map is still exact.**

## 0. The owner's five orders (verbatim intent, from 44.png + 69.png)

- **F1** — Border parity: the stage boxes (Planning / Up Next / Developing / On-Hold
  / Operational) are currently borderless; they must carry **exactly the same border
  as the task category boxes** (Ideas / Problems / Plans / In Progress).
- **F2** — The colored line next to project names in the carousel (next to "Building
  Second Brain", "GitCurator", …) has no meaning and is not liked: **remove it** for
  the minimalist view.
- **F3** — The to-do list items (69.png, the dashboard To-Do section) must be **bold
  and carry the same text style as the P&T task titles** (44.png).
- **F4** — A **new project category** aside from Planning/Up Next/Developing etc.
  for projects that are working/operational but out of the production line or
  obsolete — "most likely I won't develop anymore, but want to keep a clue of them
  in Hibana."
- **F5** — The project check-in panel (44.png) must be **optional**: a Settings
  toggle (on/off) so the user can toggle it off and **never see it**.

## 1. The locked decisions (the owner answered, 2026-12-26)

| Question | Decision |
| --- | --- |
| Category name | **Archived** (FA: بایگانی) |
| Mechanism | **A true 6th stage value** — `status = 'archived'` joins the stage vocabulary everywhere (NOT the archived_state hybrid) |
| Visibility | **Both** — a 6th "Archived" box on the dashboard carousel AND a visible "Archived" group on the projects page |
| Colored line | **Remove entirely** (dashboard carousel rows only; other surfaces keep what they have) |
| To-do bold scope | **Both** — the dashboard To-Do section AND the full /to-do-list page |
| Check-in toggle default | **On** (current behavior preserved; off = the strip never renders) |
| Session structure | **Spec first** (this session = no product code). Session A = desktop-viewport web; Session A′ = the PC twin half; Session B = the mobile-view pass — **mobile and web never in the same session** (the owner's order) |

## 2. Established facts at the open (verified, with citations)

- The stage cards and task boxes **already share the same fill**:
  `.stat-carousel .stat-box` = `background: color-mix(in srgb, var(--line) 10%, var(--card)); border: none` (dashboard.css:1095-1103, the "1px-no-ring law" comment block 1085-1094);
  `.dash-pt-panel .ov-box` = `border: 1px solid var(--line); box-shadow: none;` + the identical fill (dashboard.css:1593-1597). **F1 is a one-rule delta.**
- The colored line is `.spr-bar` — 3px wide, `background: var(--proj-hue, var(--line-strong))`
  (dashboard.css:475-481), rendered per row with `--proj-hue: ${projectHueVar(p.id)}`:
  web SSR `src/routes/dashboard.ts:296`, Go twin `internal/localapi/dashboard_render.go:209`,
  pinned by `src/tests/dashboard.test.ts:120`.
- The P&T task title token set: `.dash-pt-panel .ov-item-title` — `color: var(--text); font-weight: 600; font-size: 0.9rem; line-height: 1.4` + the S07 two-line window (dashboard.css:1598-1607).
- The dashboard to-do row title element: `<span data-task-title="${task.id}">` inside `.dash-todo-check` (src/routes/dashboard.ts:386-387); Go twin `dashboard_render_todo.go:77`; styles in `public/css/dashboard-todo.css`.
- The to-do board page is a **worker-served page route**: `/to-do-list` ∈ `WORKER_PAGE_ROUTES` (src/app.ts:281) — locate its builder at the pin (the sadhana/board routes family; the quadrants deep-link `/to-do-list#Q<id>`).
- The stage vocabulary is **enforced by CHECK constraints on both sides**: web D1 `migrations/0060_project_status_rename.sql:39` — `CHECK (status IN ('spark','planning','queued','developing','awaiting_dev','operational'))`; desktop store twin `internal/store/schema.go:32-34` mirrors it. **F4 requires a D1 migration (0080) + the desktop store v16→v17 bump.**
- The vocabulary list appears in (the full sweep — `grep -rn "awaiting_dev"` both repos): `src/types.ts:166,169` (PROJECT_STAGES + ProjectStatus), `src/routes/mcp/tools.ts:362,367,524` (z.enums), `src/routes/mcp/writes.ts:134-150` (StatusAction), `src/routes/mcp/dispatch.ts:274`, `public/js/projects-page.js:42` (LEGACY_STATUS — **'archived' currently maps to 'awaiting_dev'; must change**) + `:376` (the editor dropdown), `public/js/calendar-page.js:153`, `public/js/reports-page.js:277`, `public/js/board-page.js:1036`, `public/js/command-palette.js:387`, `public/js/nav.js:615`, `public/js/project-page.js:1031` (the stage icon map).
- Hibana ALREADY has a separate cold-storage archive: `archived_state` ('online'/'offline'; migrations 0002/0031), the project-page archive control (`POST /:id/archive`, project-page.js:482), the Archive page (archive.html, S35), MCP `archive`/`unarchive`/`revive` actions (mcp/writes.ts:134-152, "Archived — parked, not deleted"). Every dashboard/rail query already excludes `archived_state = 'offline'` (dashboard.ts:71,75,82,178,839; rail.ts:81,94,149). **F4 does NOT touch this flow — the two-tier model is: the Archived STAGE = the visible category (a clue, in the 6th box + the projects page group); archived_state = the hidden cold storage (unchanged, the Archive page's domain).**
- The check-in due query (dashboard.ts:176-183; Go twin checkin_render.go:91-94) has **no status filter today** (the recorded '31' audit finding: sparks ride in). With a 6th stage it MUST choose: **due = the five ACTIVE stages only** (status IN planning/queued/developing/awaiting_dev/operational, AND the archived_state guard stays) — archived projects never nag; sparks leave the count (the '31' discrepancy closes as a necessary consequence — the live badge count may DROP; record it honestly).
- The check-in toggle has a ready-made family: `dash_show_header/projects/todo/notebook/activity` + `dash_order` on the users table (added migration 0022; the schema whitelist `prefsSchema` settings.ts:24-44; the GET prefs block :150-160; the settings UI `settings-page.js:470-518` shownMap; the desktop twin `internal/localapi/settings.go:123-127` + the seats switch ~:207-215; `diff` difftest_settings_test.go). **F5 = one more member of this family: `dash_show_checkin`.**

## 3. The orders, engineered

### F1 — Stage-box border parity (CSS-only)

- `public/css/dashboard.css` `.stat-carousel .stat-box`: `border: none` → `border: 1px solid var(--line)` + add `box-shadow: none` (the exact `.ov-box` set; the fill + radius already match). Rewrite the 1085-1094 comment block: the S08 order retires the "1px-no-ring law" (the owner: "exactly the same border as the task boxes").
- Twins: **no markup change → no Go twin change**; the CSS is an island file, the desktop rides the re-pin.
- Tests: the visual baselines re-pinned (the G07/H02 family per the S07 precedent); verify s270-pt-session07's "five neutral surfaces" arm doesn't pin borderlessness (re-pin if it does); the VLM screenshot family.

### F2 — Remove the identity-hue bar (dashboard carousel only)

- Web SSR: delete the `<span class="spr-bar">` line (dashboard.ts:296). Then check `projectHueVar` callers — if that was the last caller in the dashboard builder, retire the local usage (the helper may serve other surfaces — do NOT delete a shared helper still used elsewhere; verify with grep at the pin).
- Go twin: delete the identical line (dashboard_render.go:209) — the m11 difftest byte-compare is the proof.
- CSS: delete the `.spr-bar` block (dashboard.css:475-481); keep `.spr-main` and the row layout.
- Unit pin: `src/tests/dashboard.test.ts:120` `expect(strip).toContain('class="spr-bar"')` → re-pin to assert **absence**.
- Scope: the dashboard carousel rows ONLY. The projects home / rail / project page keep whatever they render today (out of scope, the owner's screenshots were the dashboard).
- e2e s270 + the visual families re-pinned.

### F3 — To-do items: the P&T task title style (both surfaces, CSS-only)

- The token set to apply (from `.dash-pt-panel .ov-item-title`): `color: var(--text); font-weight: 600; font-size: 0.9rem; line-height: 1.4` + the two-line window (`-webkit-line-clamp: 2`) where rows can run long — match the S07 two-line law, never truncate to a fragment.
- Dashboard surface: restyle the `[data-task-title]` text inside `.dash-todo-check` in `public/css/dashboard-todo.css` (find the current title rule at the pin). Markup UNCHANGED (SSR dashboard.ts:386-387, Go twin dashboard_render_todo.go:77 — verify byte-parity still holds, no twin edit needed).
- The /to-do-list page: locate the page's row builder (WORKER_PAGE_ROUTES fall-through; the sadhana/board family) + its Go twin + its CSS (to-do-list.css / sadhana-board.css at the pin) — apply the same token set to its task title element.
- Do NOT touch: the edit form input, the menu labels, the quadrant headings, the progress labels, the date header, the "Go to to-do list" link. Typography of the item titles only — this is NOT a to-do redesign.
- Tests: the VLM/visual families (EN/FA); any e2e pinning the to-do row typography; the m11 todo arm (markup unchanged — the diff must stay green with zero twin edits).

### F4 — The Archived stage (the heavy one: migration + vocabulary sweep + twins)

Data model:
- **Web migration 0080**: rebuild the projects CHECK to `('spark','planning','queued','developing','awaiting_dev','operational','archived')` (the 0060/0031 rebuild precedents); DEFAULT stays 'spark'. No row data changes (empty stage at ship).
- **Desktop store v16 → v17**: schema.go:32-34 CHECK twin + the warm-mirror upgrade arm + the S14 ladder rung count re-pin.
- Moving a project to Archived = a normal stage `set` (status='archived', updated_at moves, history logs it). Un-archiving = moving back to any other stage through the same dropdown. **archived_state is never touched by stage moves.**

Web sweep (verify each at the pin; `grep -rn "awaiting_dev"` is the sweep's own map):
- `src/types.ts`: keep `PROJECT_STAGES` = the five ACTIVE (the due query + the active fetch dashboard.ts:82 consume it); add the six-box list where the carousel builds (e.g. `PROJECT_STAGES_ALL = [...PROJECT_STAGES, 'archived']`); `ProjectStatus` gains 'archived'.
- `src/routes/dashboard.ts`: the carousel renders **six boxes** (Archived last, same neutral surface, its own count pill + quiet empty state); the indicator i18n fill reads "1–3 of 6"; a dedicated fetch for status='archived' rows (same cap as the stage boxes, updated_at DESC); the due query (176-183) gains the active-five filter.
- `src/routes/mcp/*`: the z.enums gain 'archived' (the list filter + the set-status union); the archive/unarchive/revive actions (archived_state semantics) UNTOUCHED.
- `public/js/projects-page.js`: the editor dropdown (:376) gains 'archived' (last); **LEGACY_STATUS (:42): 'archived' now maps to itself / passes through** (today it maps to 'awaiting_dev' — leaving it would silently convert the new value back); 'halted' stays → 'awaiting_dev'. Check for a server-side legacy twin (grep at the pin).
- The projects page gains the visible **Archived group** (after Operational; same grouping pattern the page already uses; the group follows the page's existing empty-stage behavior — match it, do not invent).
- The remaining vocabulary lists: calendar-page.js:153, reports-page.js:277 (archived rides last), board-page.js:1036 + command-palette.js:387 (label maps + their i18n keys), nav.js:615 (verify the sidebar taxonomy needs it), project-page.js:1031 (the stage icon map — the archive icon THROUGH the ONE icon vocabulary, never a hand-drawn SVG: the S07 law, the m11 byte-compare is the teeth).
- The rail (rail.ts:149 already excludes spark): exclude the archived stage too (the rail is planned ACTIVE work; archived = out of production).
- Search/timeline: archived projects stay findable (a clue = findable) — no change.
- i18n-en/fa: `status.archived` ('Archived' / بایگانی), the Archived box's empty-state keys, the projects-page group heading — the i18n parity check grows accordingly; the FA bytes re-proven glyph-by-glyph (the echo law).
- Stage visuals: `--st-archived` token (a quiet neutral gray, the variables.css --st-* family) + the per-stage pill keeps its `--badge-fg` derivation.

Desktop twins (A′): dashboard_fragment.go (the six-box carousel + the new fetch + the indicator), checkin_render.go (the due twin's active-five filter), projects_fragment.go (the Archived group), the store v17 (schema + upgrade + the S14 ladder), the m11 difftest re-pins (the fixture seeds one archived project; the "1–3 of 5" arm becomes "1–3 of 6"; the due list excludes it), m22b (the editor dropdown), the sync: status is an existing synced column — no allow-list change; the S06 battery re-run (add a stage-value arm if the battery pins values).

### F5 — The check-in toggle (dash_show_checkin, default on)

- Migration 0080 also adds `users.dash_show_checkin INTEGER NOT NULL DEFAULT 1` (the migration-0022 family pattern, settings.ts:31 comment).
- `src/routes/settings.ts`: prefsSchema (:24-44) + the GET prefs block (:150-160) gain the field.
- SSR: the check-in strip render in dashboard.ts (the block that builds `.checkin-wrap`; locate the exact render at the pin) runs only when the pref is 1; when 0, skip the strip AND the due query (the whole feature is dark on the dashboard).
- The timer model is UNTOUCHED: project-page visits still stamp `last_checked_at`; the 14-day rule keeps running silently; re-enabling shows the true accumulated due list.
- settings.html + settings-page.js: the toggle joins the Dashboard section's shownMap (:470-518), placed with the other dashboard section toggles; i18n EN/FA (reuse the strip's own established FA term for "Project check-in" — verify at the pin; never a fresh translation).
- Desktop twins (A′): settings.go struct (:123-127) + the seats switch (~:207-215) + the local PATCH + the m25c probe + the m11 dashboard arms (strip-present by default; strip-absent when off) + difftest_settings re-pin.

## 4. The session plan (the owner's split, locked)

- **Session A — the web half, desktop-viewport scope.** All five orders, web only (front-end + worker + migrations 0080), the full web battery, cache-bust ladder, pushed, v0.4.1.95 CD-live. Ends by writing the A′ prompt from actual state (the desktop half).
- **Session A′ — the PC twin half.** The Go twins byte-exact + the store v17 + the D-170 island re-pin (WEB_REF/WEB_VERSION/SYNC_REF + desktop.yml, atomic; island count verify — no new island files expected, still 129) + the full desktop battery. The release ladder when the owner calls it.
- **Session B — the mobile-view pass.** All five orders verified (and refined where the small viewport needs it: the 6th box on the phone carousel, the check-in strip hidden/off at 390px, the bold to-do rows, the border parity) + the mobile screenshot families (EN/FA × light/dark at 390px/980px, the S07 evidence pattern) + its own island bump. **Never in the same session as A/A′ (the owner's order).**

## 5. Test re-pin inventory

Web (Session A): `npm run verify` green (the count grows); unit — dashboard.test.ts (the spr-bar pin → absence; the six-box counts; the settings prefs shape; the due-query active-five), the settings routes tests, the 0080 migration tests; e2e — s270 re-pinned + the NEW S08 spec (the next free ID in e2e/): the six-box indicator, archived excluded from due, the toggle off → strip absent / on → present, the border parity, the bar absence, the bold to-do titles; the visual baselines (G07/H02); the screenshots family; `check-i18n-parity` (new keys EN/FA); `check-cache-bust` (the ladder: dashboard.css, dashboard-todo.css, app.js, i18n-en/fa, settings-page.js, projects-page.js, project-page.js + every HTML ?v= anchor that moves); the S06 sync battery (the stage-value arm); the S07 s270 family stays green.
Desktop (A′): the island gate `--check` (129); `go vet` linux + GOOS=windows; `go test ./...`; race ×2 (SKIP-grep empty); gofmt (the 33 legacy files exactly); the m11 differential family vs the real localnode at the pin (re-pinned for the six-box + the due filter + the toggle arms + the seeded archived fixture); m22b + m25c + s22 probes; the D-165 parse-check; the store v17 arms + the S14 ladder rung.
Honest limits: the Windows exe build rides CI's tag lane; live QA stays blocked on the owner's credential (invalid_credentials, 14 honest records); the owner's visual acceptance is the round's close — implemented ≠ accepted.

## 6. Scope protections (this round does NOT)

- The existing cold-storage archive flow (project-page Archive button, archive.html, MCP archive/unarchive/revive, archived_state) — untouched; F4 only ADDS the visible stage.
- No redesign of the to-do list beyond the item-title typography; no Kanban, Continue, Quick notebook, Recent activity, project detail, or board work.
- The '31' spark exclusion rides ONLY as the due query's active-five filter (a necessary consequence of the 6th stage; record the live-count change honestly — do not "fix" anything else about the count).
- The jalali.js `?v=1/v=2` harmonization + the two non-P&T observations (the standing maintenance seeds) stay out.
- No token rotation in-session; no use of the owner's personal login for automation; credentials used, not stored.

## 7. Version ladder

Web: package.json 0.4.1.94 → **0.4.1.95** (Session A's identity; the A′ re-pin cites it). Desktop: 0.1.116-desktop stands until A′ + the owner's release call. Sessions A/A′/B each end with the full records tail (status row, changelog entry, worklog, the next prompt) per the standing protocol.
