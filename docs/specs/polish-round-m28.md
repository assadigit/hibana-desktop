> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Spec — THE M28 POLISH ROUND (the owner's 11 named frictions, sliced into sessions)

Goal: fix the eleven frictions the owner named at the M28 open (the audit:
docs/audits/2026-12-18-polish-round-audit.md — every file/line fact this spec
builds on). The register's endpoint walk is at its recorded end state; this
round is the owner's own use calling surfaces by name. The round is SLICED
into four build sessions behind this ritual (the web-first law: every change
in a file the desktop island carries lands on the WEB repo first, in its own
session, then the desktop consumes it through the re-pin).

Scope: exactly the 11 items. Out of scope: any surface the owner did not name;
the back-board family sweep beyond the dashboard link (a recorded option,
the owner can name it later); any pin movement before the web rounds land.

## THE SESSION SLICING (four build sessions; each with its own done-criteria)

### S1 = M29 — THE WEB BOARD ROUND (hibana-source, the board family)

Items 3(web), 4, 5(web check), 6(web half), 7 — all in the board family files.

1. **Item 7 — the column-head "+"**: board-page.js's columnHtml grows a ghost
   "+" icon-button in the lane head (data-add on the lane's status — the
   SAME openEditor path; zero new seams), devboard.css the icon shape, i18n
   the aria/title keys (EN + FA). The head renders it with focus mode on
   AND off.
2. **Item 4 — the lane collapse**: the standalone board grows the project
   board's fold law — a per-lane-head fold chevron ([data-db-col-fold]),
   the fold hides the cards + the bottom add row (the column shrinks to
   its head), persistence in a board-scoped localStorage store (the
   hibana-pd-cols-collapsed pattern), devboard.css the folded shape, i18n
   the keys. The fold survives re-renders (the render-tail re-apply, the
   focus dim's own law).
3. **Item 3's web half — reproduce + classify**: open the web /kanban, run
   the add-task paths, and confirm whether ANY path auto-enters focus
   (static reading says no; the suspects are the sheet-stays-open grammar
   + the owner's own toggle). Fix ONLY what the reproduce shows; if the
   island bytes change, the focus-core.js/board-page.js tests
   (src/tests/focus-mode-s237.test.ts byte-evaluates focus-core.js) hold.
   Carry the sheet-stays-open fork to the owner (A: keep open after an
   Enter-add — recommended, it is a batch-capture tool; B: close per add).
4. **Item 5's web check**: open the web /kanban, force the collision (the
   edge rail + the switch popover at narrow widths). If the web collides
   too, the offset lands HERE in devboard.css (the desktop inherits it via
   the re-pin); if not, the offset is S3's desktop amendment.
5. **Item 6's web half (one line, optional)**: chip-render.js's syncing
   glyph swaps to the exchange shape for cross-surface consistency (the
   desktop's Sync CTA swaps in S3; the web's badge family stays distinct).
6. The web repo's own teeth: tsc · eslint · vitest · prod build ·
   portability · fn-shape · boundaries; the release lands per the web
   repo's own law (version bump + the worklog + the CI ×2).

Done-criteria S1: the + renders on every lane head (EN + FA, focus on/off) ·
the fold works + persists + survives re-renders · the add-task paths never
auto-enter focus (reproduced, classified, fixed or recorded as the owner's
toggle with the fork asked) · the web 5-check answered (bytes landed or
"no web collision" recorded) · every gate green ×2 · released · the web
worklog records the round · ZERO desktop bytes.

### S2 = M30 — THE WEB SHARED-CHROME ROUND (hibana-source, the confirm + the dashboard)

Items 8, 10 — app.js/base.css/dashboard.ts family.

1. **Item 8 — the DELETE-button sweep**: app.js's confirm OK button + every
   text-carrying `ghost danger` button (the devboard smFoot pair first —
   the sweep greps every island controller) gain the excluded shape
   (.small / .btn); base.css narrows the 28px square-shape selector so a
   text button can never get it; the visual regression measures the
   DELETE button ≥ its text in EN + FA (the "حذف" case), on the shared
   confirm + the smFoot pair, desktop + mobile widths. Every hit
   classified: icon ✕ squares stay squares.
2. **Item 10 — the activity log**: dashboard.ts's activityItemHtml drops
   STATUS_BADGE (the line becomes title + note + time, muted); layout.css's
   activity rows get the low-key log treatment; the FA render checked.
   (The desktop's Go twin rides S3 — the render twin is desktop code.)
3. The web teeth (S1's list) + the release.

Done-criteria S2: the DELETE button covers its text on every confirm
surface (measured, EN + FA) · the sweep's hit list recorded (every classed
line) · the activity list renders chip-less + low-key (EN + FA) · every
gate green ×2 · released · the web worklog records the round · ZERO
desktop bytes.

### S3 = M31 — THE DESKTOP HOME ROUND (hibana-desktop, full-port)

Items 1, 2, 11 + the re-pin consuming S1+S2 + item 10's Go twin.

1. **The re-pin FIRST** (the M25b consumption shape): sync-island.mjs runs
   at the new web release; the island gate moves WITH the re-pin; every
   desktop probe/battery that the re-pin touches re-runs ×2 (the F-7 law:
   the lane lines that the re-pin re-points land in the SAME commit as the
   re-pin — the D-170 lesson).
2. **Item 10's Go twin**: dashboard_render.go's dashActivityItem drops the
   statusBadge chip (the web's new shape VERBATIM); the difftest-dashboard
   arms re-point.
3. **Item 1 — the home flip**: the new DashboardMiddleware lane ("/" serves
   the island's dashboard.html bytes with the live-auth + runtime
   injections — the SprintMiddleware/SadhanaMiddleware recipe,
  authinject.go's own pattern); the kanban keeps /kanban; the login/logout
   reloads land on the dashboard; probe-chrome's first-paint arms +
   every "/" boot expectation re-point in the SAME commit; the tray +
   quickaccess re-checked (no URL knowledge — boots "/").
4. **Item 2 — remove #dsh-back-board**: the sync-island.mjs amendment block
   deleted; the sync re-run; probe-chrome's + probe-dashboard's back-link
   asserts re-pointed (same commit).
5. **Item 11 — the gear reproduce + fix**: on the real PC build, click the
   gear; read the console; fix the exact cause. The defensive fix rides
   regardless: openSheet's paint chain wrapped so showModal ALWAYS runs.
   The probe grows the gear-click arm if it was missing one.
6. The desktop teeth at every commit: gofmt = the 34 exactly · vet linux +
   windows · go test -race ./... (0 SKIP) · the island gate --check ×2 at
   the NEW pin · the secrets scan · the probe lanes re-pointed with their
   flips.

Done-criteria S3: the desktop boots to the dashboard (cold + warm + after
login + after logout) · /kanban still serves the board · the "← Kanban" is
gone from the dashboard · the gear opens the sheet on the real build
(reproduced + fixed) · the re-pin consumed S1+S2 (the + on lane heads, the
fold, the DELETE shape, the activity log — all visible on the desktop) ·
the standing teeth green · CI green ×2 at the pushed heads.

### S4 = M32 — THE DESKTOP POLISH ROUND + THE RELEASE (hibana-desktop)

Items 5(desktop), 6(desktop), 9(desktop) + the release v0.1.102-desktop.

1. **Item 5's desktop fix**: the switch popover's left offset (the
   sync-island.mjs CSS amendment or the desktop CSS layer — wherever the
   web check landed; if S1 already fixed it in devboard.css, this arm
   verifies + re-probes instead).
2. **Item 6's desktop fix**: the Sync CTA's glyph swaps to the exchange
   shape (sync-island.mjs:1191 amendment + desktop-sync.js's own glyph
   uses); Refresh keeps the circular arrows; the probe-chrome sync-pair
   arm grows the two-icons-distinct check.
3. **Item 9's desktop reproduce + fix**: the scope ANSWERED at the M28
   close (the owner's own "address all of them") — EVERY sticky surface
   (the Canvas board's stickies + the Notebook/whiteboard stickies + the
   dashboard quick-notes), the edit twin + the palette working on EACH,
   on BOTH surfaces; reproduce on the desktop, fix the exact break per
   surface; the palette KEEPS the seven pastels (the owner's four named
   colors are present in it — D-175 answered, no curation); the
   probe-canvas grows the edit + palette arms (the F-7 law).
4. **The release v0.1.102-desktop through the merge law**: CI green ×2 at
   the pushed heads → the --no-ff merge to main (BOTH versions: the new
   island pin + the web release) → the autorelease fires → the tag lane
   ALL SIX green → every asset digest re-checked → /releases/latest
   answers → both workers re-probed.
5. **The records tail**: RECON §64 + the PROGRESS rows + the worklog
   entries + the next NEXT-SESSION-PROMPT.

Done-criteria S4: the popover clears the rail (measured) · the two toolbar
icons distinct (probe-armed) · the sticky edit + palette work on the real
desktop build (the owner's named surface) · the release published +
verified live · the records tail complete.

## DECISIONS (the forks the build sessions carry; each lands as a D-row when answered)

- D-173 (S3): the desktop home flips to the dashboard; /kanban keeps its
  path; the back-board family keeps every other member (the dashboard's
  link removed only). Options: (A) named-only [recommended — the smallest
  change that fully solves the ask] · (B) sweep the whole family now.
- D-174 (S1): the sheet-stays-open fork after an Enter quick-add.
  (A) keep open [recommended — batch capture] · (B) close per add.
- D-175 (S4) — ANSWERED at the M28 close by the owner's own order
  ("make sure you address all of them"): the scope = EVERY sticky surface
  (the Canvas board's stickies + the Notebook/whiteboard stickies + the
  dashboard quick-notes — each probed + fixed on both surfaces); the
  palette = KEEP the seven pastels (the owner's four — yellow, green,
  pink, blue — are present in it; no curation unless the owner names one
  later).
- D-176 (S1/S3): item 5's home — the web devboard.css offset if the web
  collides, else the desktop amendment [the reproduce decides].

## THE STANDING TEETH (every session, every commit)

gofmt = the 34 legacy files exactly (never -w a legacy file; new files are
the lawful target) · the tab-vs-space law: patch Go files through byte-exact
scripts, never the Edit tool's space drift · vet linux + windows EXIT=0 ·
`go test -race ./...` EXIT=0 with the '--- SKIP:' grep (decision 108) · the
island gate --check at the pin (the pin moves ONLY with a re-pin commit) ·
the staged-diff secrets scan before every commit · the D-165 yaml
parse-check before any workflow push · the F-7 atomicity + the D-170 law at
every lane flip · the ×2 consecutive law for every battery/probe against the
real localnode · the merge law for the release · the lane budget note if any
probe lane line moves.

## WHAT THIS RITUAL SESSION (M28) DELIVERS

This audit + this spec + the records tail (RECON §63 + the PROGRESS row +
the worklog + the M29 NEXT-SESSION-PROMPT), committed + pushed to
full-port, CI green at the head. ZERO product bytes, ZERO Go bytes, ZERO pin
movement — the build is the four sessions above.

credentials used, not stored
