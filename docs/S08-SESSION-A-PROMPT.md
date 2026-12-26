# S08 SESSION A — THE WEB HALF (the owner's five orders, desktop-viewport scope)

You are the implementing session for Hibana S08 Session A. **Read AGENTS.md in the
repo root first and follow it for the whole session.** The round's spec is
`docs/S08-SPEC.md` (read it in full — the five orders F1–F5, the locked decisions,
the impact maps, the scope protections, the session plan). The owner answered the
clarification questions on 2026-12-26: **Archived** as a true 6th stage value /
both surfaces (the 6th dashboard box + the projects-page group) / remove the
identity-hue bar / bold to-do items on both surfaces / the check-in toggle default
On / **mobile and web are NEVER in the same session** — this session is the
desktop-viewport WEB half only; the mobile pass is Session B (a later session), the
PC twin half is Session A′ (immediately after this one).

**Twin law reminder:** every change in hibana web must be applied to hibana
desktop. This session lands the WEB half and pushes it; Session A′ (hibana-desktop)
does the Go twins + the island re-pin at this session's head. Your job here: make
the web half complete, verified, and pushed, then write the A′ prompt from the
actual state (the session-end protocol below).

## THE STATE AT THE OPEN (verify, never assume)

- Web repo `assadigit/hibana-source`, branch `main`, expected HEAD `7dc4a485`
  (the S07 release close; v0.4.1.94 CD-live on hibana.ir — carriers
  dashboard.css?v=53 + app.js?v=234). Confirm `git log --oneline -3` + a clean tree.
- The island pin = `0d9a98d2` (129 files). The desktop repo sits at v0.1.116-desktop
  (full-port `3ff0e63`). Do not touch the desktop repo this session.
- `public/js/app.js` = 4730 lines, `public/css/dashboard.css` = 1632, the SSR
  dashboard = `src/routes/dashboard.ts` (873 lines). All file:line cites in the spec
  were verified at `7dc4a485` — **re-verify every one at the pin before editing.**

## THE FIVE ORDERS (the spec §3 is the engineering detail; this is the order of work)

1. **F1 — Border parity.** `.stat-carousel .stat-box` gets the exact `.ov-box`
   surface: `border: 1px solid var(--line)` + `box-shadow: none` (the fill + radius
   already match — spec §2). Rewrite the "1px-no-ring law" comment block. CSS-only.
2. **F2 — Remove `.spr-bar`** from the carousel rows: SSR dashboard.ts:296 + the
   unit pin re-pinned to absence + the CSS block retired. Dashboard-only scope.
3. **F3 — Bold to-do items** with the P&T token set (`color: var(--text);
   font-weight: 600; font-size: 0.9rem; line-height: 1.4` + the two-line window):
   the dashboard rows (`[data-task-title]` in dashboard-todo.css) AND the
   /to-do-list page rows (locate its builder + CSS at the pin — spec §3/F3).
   Typography only — NOT a to-do redesign.
4. **F4 — The Archived stage.** Migration 0080 (the projects CHECK gains
   'archived' + `users.dash_show_checkin INTEGER NOT NULL DEFAULT 1`), the six-box
   carousel (Archived last, its own fetch + quiet empty state + the "1–3 of 6"
   indicator + `--st-archived` + the archive icon through the ONE icon
   vocabulary), the due query gains the active-five filter (archived never nags;
   sparks leave the count — the '31' closes; record the live-count consequence),
   the editor dropdown + **LEGACY_STATUS 'archived' → itself** (projects-page.js:42),
   the projects-page Archived group, the full vocabulary sweep (spec §3/F4 has the
   map: types.ts, mcp/*, calendar/reports/board/command-palette/nav/project-page),
   the rail excludes the archived stage, i18n EN/FA (`status.archived` = Archived /
   بایگانی — echo-law the FA bytes). MCP archive/unarchive/revive + archived_state
   (the cold storage) stay UNTOUCHED — the two-tier model, spec §2.
5. **F5 — The check-in toggle.** `dash_show_checkin` joins the migration-0022
   family: prefsSchema + the GET prefs block (settings.ts:24-44, :150-160), the SSR
   condition (strip + due query both skip when 0 — timers keep recording silently),
   the Settings UI row in the Dashboard section (settings-page.js:470-518) +
   settings.html + i18n (reuse the strip's established FA term — verify at the pin).
   Default 1.

Work in the spec's order (F1 → F2 → F3 are small; F4 is the round's weight; F5
rides F4's migration). The version bump: package.json → **0.4.1.95** + the full
cache-bust ladder (dashboard.css, dashboard-todo.css, app.js if the client
carousel/i18n fill changes, i18n-en/fa, settings-page.js, projects-page.js,
project-page.js + every HTML ?v= anchor that moves — `check-cache-bust` is the
teeth).

## THE TEETH (the standing law, every commit)

`npm run verify` green (the count grows with the new arms) · the new unit arms
(dashboard.test.ts: the spr-bar ABSENCE + the six-box counts + the due-query
active-five + the prefs shape; the 0080 migration tests) · e2e: s270 re-pinned +
the NEW S08 spec (the next free ID in e2e/): the six-box indicator, archived
excluded from due, the toggle off/on, the border parity, the bar absence, the bold
to-do titles · the visual baselines re-pinned (the G07/H02 family) ·
`check-i18n-parity` · `check-cache-bust` · the S06 sync battery (the stage-value
arm) · the VLM screenshot family under `docs/assets/` (the S07 evidence pattern:
the owner-shaped fleet — six boxes with 1+ archived project, the due list, the
toggle off, the bold to-do — EN/FA × light/dark at 1456×977). The M42/M43
measurement families re-run if the border shifts any pinned rhythm.
**The desktop twins are byte-exact** — after every SSR edit, keep the exact HTML
shape in mind for A′ (the m11 difftest is Session A′'s teeth, but Session A's HTML
is the contract; do not leave the web half in a shape its twin cannot mirror).

## SCOPE PROTECTIONS (do NOT)

Touch the cold-storage archive flow (project-page Archive button, archive.html,
MCP archive/unarchive/revive, archived_state) · redesign the to-do list beyond the
item-title typography · touch Kanban / Continue / Quick notebook / Recent activity
/ the project detail page · "fix" anything else about the check-in count beyond
the active-five filter · the jalali.js `?v=1/v=2` seeds · the two non-P&T
observations · use the owner's personal login for automation. Credentials used,
not stored.

## SESSION-END PROTOCOL

1. Records tail (web repo): the IMPLEMENTATION-STATUS S08 row (implemented state,
   the evidence trail) + §4 pointer + the CHANGELOG entry + the worklog entry +
   the screenshot family filed. Push `main`.
2. Verify CD-live at v0.4.1.95 (the carriers byte-match on hibana.ir).
3. **Write the Session A′ prompt** (the desktop half: the Go twins map for every
   SSR/markup change you made, the store v16→v17 schema + the migration twin + the
   S14 ladder rung, the island re-pin D-170 @ this session's head, the m11/m22b/
   m25c/s22 probe re-pins, the full desktop battery) — from the ACTUAL state, with
   your real commit hashes; file it as `docs/S08-SESSION-A2-PROMPT.md` and point
   the desktop repo's NEXT-SESSION-PROMPT at it (A′ edits that repo itself — you
   only file the web-side copy of the brief).
4. Note for Session B (the mobile pass — a SEPARATE session per the owner's
   order): the six boxes at 390px, the check-in strip hidden/off on mobile, the
   bold to-do rows at small widths, the mobile screenshot families. Do not do any
   mobile-view work in this session beyond what the responsive CSS already
   carries.
5. OWNER ACCEPTANCE: PENDING — never declare it. Implemented ≠ accepted.

Environment facts: the fine-grained PAT pushes (the classic ghp_ answers 401);
`core.fileMode false` on a sandbox recycle (check `git diff --cached --summary`
before every commit — no mode noise); explicit file staging only (never
`git add -A`); the staged-diff secrets scan before every push; Playwright's
chromium rides this repo's npm; the owner-supplied live QA credential has answered
invalid_credentials through 14 honest records — do not burn attempts on it.
