# Hibana desktop — the final report (FINAL-REPORT.md)

**Spec §18, delivered at S30 — the port is complete.** Plain language, for
Ali. The one-paragraph version: Hibana now exists as a full Windows desktop
app — the same account, the same data, the same look as hibana.ir — where
**Kanban, To-do, Notes and Ideas work completely offline (edits included)
and sync by themselves when the internet returns**, every other Hibana
page opens online inside the same window through the app's own gateway,
and two global hotkeys (`Ctrl+Alt+H` idea capture, `Ctrl+Alt+N` sticky
note) capture from anywhere in Windows. All 30 planned work sessions are
Done; every promised feature is built, tested and released.

## What was built

- **The whole app in one window** (R1): the built-in gateway serves every
  online page of hibana.ir inside the desktop window — dashboard, projects,
  project detail, calendar, canvas, whiteboard, gallery, archive, reports,
  notifications, client-work, tasks, all settings — with working downloads
  (the Save-as dialog), uploads and file drop, external links opening in
  the system browser, the offline banner when the internet drops, and the
  admin console / web clipper / owner tools deliberately blocked or hidden
  (D6). Sign-in, signup, reset and confirm all work through the gateway.
- **Four fully offline areas** (R2 the Kanban, R3 the rest): the To-do list
  (four quadrants, tags, fuzzy + exact dates, recurrence with the server's
  exact reset logic ported to Go and parity-tested, pin, progress, per-task
  journal, focus view, quadrant rename/style/reorder, archive, soft delete
  + undo), sticky/quick notes **and** the notebook/vault (folders, star,
  tags, duplicate, reorder, trash/restore/purge, local `.md` export,
  imports from sparks/quick notes), Ideas (list, detail, folders, banners,
  pinned, duplicate check, quick add), and the Kanban (create/edit/move/
  reorder/complete/delete, labels manager, sprints, strategies,
  archive-done, screenshots) — every action works with the server dead,
  saves instantly to the local SQLite mirror, and syncs later. Images added
  offline queue and upload on reconnect (the 500 MB LRU cache caps disk
  use).
- **The sync engine**: delta pulls via the additive `GET /api/sync/changes`
  endpoint (with the whole-pull fallback for old deploys), tombstones for
  every delete path, idempotent client-made IDs (an interrupted sync can
  never duplicate a row), last-writer-wins per field, delete-vs-edit
  conflicts surfaced in the "Needs your attention" list with Restore-as-new
  and Discard (the local edit is never silently lost), per-item sync pills,
  the Sync button + sheet with per-area counts and named held operations,
  EN/FA/RTL everywhere.
- **Two global hotkeys + the capture window** (S27–S28): quick capture and
  sticky-note capture from anywhere in Windows, even while the app sits in
  the tray; editable combos in Settings → Hotkeys with a never-silent
  conflict message; the capture window follows theme/language/RTL, takes
  Persian input (ZWNJ tested), and writes through the local API so it
  works offline.
- **Security hardening** (S29): the session cookie and the optional GitHub
  token are wrapped with Windows DPAPI at rest (with the read-time re-wrap
  migration that upgrades older plaintext files in place); a CI security
  lane runs govulncheck, the secrets scan and npm audit on every push; a
  log-redaction audit confirmed zero data-layer logging. The full record:
  [`SECURITY.md`](SECURITY.md).

## What was verified, and how

- **Continuously, on every push to `full-port`** — five CI lanes, all green
  at the final pre-merge head 2f0a594: the Windows build lane (exe + NSIS
  installer + portable zip + checksums, the G1/F1 smoke, the 25/25 capture
  end-to-end, the real-DPAPI tests, and the **update-path test**: build N →
  N+1 through the real updater with a fake release server — data and
  session survive a real relaunch); the probe lane (the 87-check online
  sweep + the airplane E2E + every area probe); the sync-scenarios lane (13
  end-to-end scenarios incl. the scale harness: 12,523 rows, cold pull
  0.86 s against a 30 s budget, every budget asserted in CI —
  [`TESTING.md`](TESTING.md)); the localnode lane (the real hibana-source
  on Node); and the security lane (govulncheck, the secrets scan, npm
  audit at the island pin).
- **The S30 parity audit** (both halves of the closing session, recorded
  together): all **301 data rows** of [`PARITY.md`](PARITY.md) walked —
  **281 Done / 20 honestly `n/a` / 0 grey** (the n/a set: server-side-only
  surfaces like MCP OAuth and the Telegram webhook, system-browser pages
  like email confirmation, 301 redirects). **Citation resolution:** every
  Test-column citation maps to a real test, probe or battery in the tree —
  374 citations, zero dangling. **Local re-runs at the head:** vet
  linux+windows, `go test -race ./...` (15 packages + root), the island
  checksum gate (75 files @ `cae1f1f6`), the whole sync-scenarios set, all
  ten differential batteries, the S29 scale budgets, and the new-screen
  probes with their FA/RTL/dark arms — plus the S30 sweep's own additions:
  the S21 to-do airplane E2E (18/18) and the S10 online sweep (87/87) —
  **0 failed checks, 0 `--- SKIP:` lines** on every green log (decision
  108's grep law).
- **The RTL/Farsi/dark pass**: every new screen's probe carries its own
  FA/RTL/dark mirror arm — the to-do page (10 FA/RTL/dark checks), notes
  (11), sparks/spark (10), the capture window (the Persian sticky write +
  the ZWNJ checklist word), the Hotkeys settings section (40 checks incl.
  the FA listening/saved/conflict twins + the Latin chips' `dir=ltr`),
  media — all green in the same re-runs; the recorded hover-reveal
  transient did not re-appear (its evidence-based classification stands).
- **Releases R1–R3**, each confirmed with installer + portable zip +
  checksums and both versions (desktop + island) in the notes:
  [R1 — v0.1.67-desktop](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.67-desktop) (every online page) ·
  [R2 — v0.1.70-desktop](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.70-desktop) (Kanban offline) ·
  [R3 — v0.1.75-desktop](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.75-desktop) (all four areas offline) ·
  [R4 — v0.1.78-desktop](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.78-desktop)
  (the final release, published 2026-12-09 and confirmed with the installer +
  the portable zip + the checksums and both versions in the notes;
  [/releases/latest](https://github.com/assadigit/hibana-desktop/releases/latest)
  answers it, so every installed build — including the v0.1.77 tail —
  auto-updates to it within two hours).

## What could NOT be verified (and why)

- **The interactive human round**: a real hand pressing the hotkeys,
  typing in the capture window, and doing the fifteen steps of
  [`ACCEPTANCE.md`](ACCEPTANCE.md) on Ali's own PC. The CI proved the same
  chains with synthetic key events and driven pages (the capture smoke
  25/25, the real-window arm, the focus law); the human round is the one
  recorded open arm of PARITY row D2 — Ali's own optional ~15 minutes.
- **Real-DPAPI at rest outside the Windows lane**: the wrap's real
  round-trip and the at-rest container tests run on the Windows CI lane
  (green at the final head); Linux exercises the wrap/migration logic
  through the test seam (`dpapi.SwapForTest`) only.
- **The Windows-runtime hotkey surface** on a real desktop: the CI lane's
  synthetic `keybd_event` chain (RegisterHotKey → WM_HOTKEY → the
  Manager) plus the real-window smoke are the verification; no Windows
  host exists in the build sandbox (the standing law, recorded since S02).
- **The four recorded upstream warts** in hibana-source (the S21 undoTimer
  ReferenceError that throws on every To-do delete on the live web too —
  RECON §24.6; the S22 vault-boot 401 rejection — §25.6; the folder-chip
  icon and the login-gate title rewrite — §27.7): the source repo is
  READ-ONLY by the standing law; each stands recorded with its one-line
  upstream fix named, waiting for the next hibana-source session.

## Assumptions and decisions (the S-list, and the session's own)

The spec's S1–S17 defaults held throughout. The load-bearing late
decisions: **Fallback F1 for the gateway** (S1's stack proved unable to
carry request bodies through the Wails asset server; the per-launch
loopback server is the adopted path — RECON §9–§10 record the why), the
sync-contract pin SYNC_REF = the island pin since S19, the
chip-is-the-editor hotkeys law (112), the DPAPI container + read-time
re-wrap (115), the queue-must-exist hotkey fix (117), the scanner's own
laws (118), the walk's own mechanics + OWNER-STEPS not needed (119–120).
All 120 numbered decisions live in [`PROGRESS.md`](PROGRESS.md).

## Spec deviations

All recorded in [`PROGRESS.md`](PROGRESS.md) as they happened — none
silent, none weakening a requirement. The largest: the update-path test's
subject is the full app's own next-patch path (decision 45 — the Kanban
installs were pointed at the `hibana-kanban` maintenance line at S01 per
the spec's own §12 step 2, so the "previous Kanban-only → full app"
migration is covered by that same updater line); the Windows build lane's
timeout was extended 30 → 40 minutes at S11 for the smoke + update-path
test.

## Risks and open questions

- The **unsigned build** still triggers Windows SmartScreen on first
  install ("More info → Run anyway") — documented in
  [`INSTALL.md`](INSTALL.md); code signing remains possible later work.
- **Upstream drift**: the island is pinned at hibana-source `cae1f1f6`
  (v0.4.1.66). Moving to a newer web version = bump the pin consts in
  `scripts/sync-island.mjs` + `desktop.yml` (WEB_REF/WEB_VERSION/SYNC_REF),
  re-sync, release — the checksum + pinned-ref gates enforce the ritual.
- The four upstream warts above retire on the web side, one line each.
- Possible later work (spec §17): native Windows notifications, "open in
  app" deep links from Telegram, offline mode for the remaining pages,
  code signing, optional database encryption, a merge UI for conflicts.

## New dependencies and why

Desktop: `golang.org/x/sys` (Windows APIs — hotkeys, DPAPI, window
state), `github.com/wailsapp/go-webview2` (the pinned window stack, now a
direct require), the `golang.org/x/net` bump to v0.62.0 + toolchain
`go1.27.4` (the S29 govulncheck fixes). Server: none beyond the spec's
Phase-1 additions (`sync_tombstones` + `sync_state_markers`, migrations
0074/0075, deployed to both D1s at S06 and live since).

## The exact remaining steps for Ali

**Nothing is required.** Both repo secrets were verified live via the API
(decision 120: RELEASE_PAT + HIBANA_SOURCE_TOKEN; the v0.1.76/v0.1.77
auto-releases prove the lane pushes) — `OWNER-STEPS.md` was never needed.
The only optional, non-blocking task is the ~15-minute acceptance round:
[`ACCEPTANCE.md`](ACCEPTANCE.md) — fifteen numbered steps on your own PC; if
all fifteen behave as described, the port is accepted end to end.

## Where each doc lives

[`docs/desktop/PROGRESS.md`](PROGRESS.md) (the 30-session ledger, gates
R1–R4, decisions 1–120) · [`docs/desktop/PARITY.md`](PARITY.md) (the
301-row parity record) · [`docs/desktop/RECON.md`](RECON.md) (§1–§33, the
verified facts) · [`docs/desktop/SYNC.md`](SYNC.md) (the sync contract) ·
[`docs/desktop/SECURITY.md`](SECURITY.md) (the §13 security record) ·
[`docs/desktop/TESTING.md`](TESTING.md) (the performance budgets) ·
[`docs/desktop/INSTALL.md`](INSTALL.md) (install + first run) ·
[`docs/desktop/ACCEPTANCE.md`](ACCEPTANCE.md) (the ten owner steps) ·
this file. The spec: `HIBANA-DESKTOP-SPEC.md` (repo root).

*Credentials used, not stored. The port's development sessions had live
credentials; when everything is accepted, rotate the tokens that were
shared with the agent sessions.*

---

# The addendum v2 — the post-ladder certification (M20, 2026-12-15)

The offline-1to1 mandate (docs/specs/offline-1to1.md, the owner's 2026-12-10
directive: "a 1:1 version for desktop, then all options available offline,
with sync button and automatic sync" — restated by the owner at M19 as "a
1:1 full offline supported pc client for hibana, except those things that
are ruled out") is **certified v2, at the post-ladder truth**. This
addendum rewrites the M10-era v1 statement (which lives on verbatim in git
history) after decision 138's Tier-3/4 ladder completed (M14–M18) and the
M19 final mandate audit re-proved every bar in one fresh sandbox at
v0.1.95. The evidence base: `docs/audits/2026-12-15-final-mandate-audit.md`
(the M19 audit — the whole battery re-run, the PARITY re-walk, the
ruled-out register mapped row by row); the M10-era counts OFFLINE 128 ·
ONLINE 89 are now **145 · 72**. The release that carries this record:
**v0.1.96-desktop** (the M10 precedent — the v1 addendum rode v0.1.87).

## The three bars

**1:1 — CERTIFIED.** Every user-visible capability of the web app exists
and works inside the desktop app. The M19 drift question — did the web grow
a route the parity matrix never rowed? — was closed with the walker itself:
269 routes walked from 52 files at the pin `9a99e187` = the 255 rowed
endpoint rows + the 14 app.ts page routes, **set-equal 255/255 both
directions** (zero web routes without a row, zero stale rows). All 40
feature rows Done with their citations. The shell chrome (M9), the tour
variant and the #notebook widget (M11 — decisions 146/147), and every
post-ladder page — the boards (M17b), the gallery (M18), the reports
(M16), the client-work page (M14) — are bundled island documents. The
desktop extras are green (the tray, the global hotkeys + capture window,
quick access, the DPAPI wrap, the auto-updater). The D-08 exclusions
(admin console, web clipper, owner tools) are recorded with the blocklist
tests that enforce them.

**2: Full offline — CERTIFIED at OFFLINE 145 · ONLINE 72** (strict
counts, script-tallied over the table; the two cache-lane rows count
OFFLINE, decision 107's row counts ONLINE — the M10 strict-walk rule).
With the network completely absent, a signed-in user with a warm mirror
boots straight into the board (D-01), reads and writes every core area,
and every offline write queues in the real outbox and converges
automatically when the internet returns (the airplane E2E proves it end to
end). Every offline family's own probe was re-run green in the M19 fresh
sandbox — the MEASURED counts (find F-5's precision): **probe-gallery
22/22 · probe-canvas 19/19 · probe-whiteboard 17/17 · the S10 online
battery 61/61 · the S18 airplane E2E 73/73 — 0 SKIP on every log** — plus
the sync-scenario set 10/10, the localapi differential set 18/18 (the M18
media-gallery differential included — it joins the CI sync-scenarios lane
this round), and the S29 scale budgets (12,524 rows seeded, cold pull
821 ms against the 30 s budget).

**3: Sync button + automatic sync — CERTIFIED, all six triggers live**
(unchanged since v1, re-proven at the M19 head): on start · every
5 minutes (configurable 1–60) · window focus (throttled ≥30 s) · ~2 s
after the last local write · when the internet returns · the manual
button — plus the polish set (pending media visible in the badge/quiet
line/sheet, Retry/Restore, the tray's "Sync now").

## The ruled-out register (the mandate's "except" clause — verbatim from the M19 audit §3)

Every not-OFFLINE row of the 255, mapped to the recorded decision that
rules it out. **Nothing is ONLINE by accident.**

| Rule-out class | Rows | The recorded authority |
|---|---|---|
| **The auth/account lifecycle** (signup, reset, verify, invites, captcha, password change) | 10 endpoint rows + section A rows 2, 3, 3b, 4 | the audit's §5 inherent-online list (first sign-in, signup, recovery, invites — honestly online by nature) |
| **Server-side integrations** (the AI proxy, the dev Telegram status) | 3 endpoint rows | audit §5 (server-side integrations: AI/MCP, email, Telegram) |
| **The web Settings page family** (settings, avatar, trash, Telegram link, the 22 MCP-settings rows, Obsidian import, the three server-side exports) | 38 endpoint rows + section A row 24 | **D-06**: the web settings page stays online; the desktop Settings sheet (D3) is the offline surface — every one of these is a settings-page or server-side surface |
| **The project-detail page family** (projects/:id, logo×3, note, backlog×3, hurdles×5, links×4, the :id PATCH/DELETE arms) | 18 endpoint rows + section A row 8 | **decision 66** (§19.3/§17.6): the detail payload folds tables the mirror does not carry — *see the refreshed reason below* |
| **The projects drag reorder** | 1 endpoint row | **decision 107**: the projects page's own drag surface; the island's board never calls it |
| **The canvas promote** | 1 endpoint row | **decision 154c**: the web's own page sends it direct, never queued — an online action by the web's own design |
| **The palette search arm** | 1 endpoint row | **§38.1**: spans unmirrored FTS families; offline it answers its own honest best-effort empty groups |
| **The admin console** | 18 EXCLUDED endpoint rows + section A rows 25/26/27 | **D-08**: admin console, web clipper, owner tools — browser/server surfaces by nature, offered as "open in browser" |
| **Server-side/dev surfaces** (MCP OAuth, webhooks, health, dev ping) | 15 n/a rows + section A row 30 | never app surfaces (PARITY's own header class) |
| **The notifications PAGE** | section A row 21 (page half) | **decision 133**: the READ is offline since S15 (the chrome cache serves the last-known feed verbatim); the page itself stays a gateway surface — no web write arms exist to port |

72 = 10 + 3 + 38 + 18 + 1 + 1 + 1. The auth family's 5 AUTH rows (login,
logout, me, the two 0076 recovery endpoints) are the bridge's own card —
the relogin resume is the battle-tested S18 arm.

## Decision 66's reason, refreshed (the one precision fix)

The v1-era record named the detail payload's unmirrored tables as
"hurdles, links, screenshots, project_history_log, quick_notes and
canvas_elements — four of those the mirror does not carry". At **mirror
v11** the truth is: **hurdles (M16), quick_notes and canvas_elements
(M17) ARE mirrored; links, screenshots and project_history_log remain
the unmirrored fold.** The rule-out still holds in substance — the
detail payload still folds tables the mirror does not carry — so the
project-detail page (row 8) stays the recorded by-design ONLINE surface.
The revisit is named honestly: a project-detail offline round would need
a mirror v12 (links + screenshots + history) — its own round under the
ladder law, never a gap in the mandate.

## The closed exception list (what the v1 statement carried as open)

- **The Tier-3/4 ladder — CLOSED (M14–M18).** Client work (M14/M15:
  the page, the reads, the write families), reports + hurdles (M16),
  canvas/whiteboard (M17/M17b), gallery (M18) — every family closed end
  to end: bundled page, mirrored data, offline writes, own probes. What
  remains of decision 138's ladder is nothing.
- **The tour + the #notebook widget — CLOSED (M11).** The first-run
  tour variant (decision 146) and the #notebook widget arms (decision
  147) landed with the dashboard/projects embeds; decisions 140/141
  retire as recorded-closed.
- **The M9b dashboard/projects page deferral — CLOSED (M11).** Both
  pages are bundled island documents (probe-dashboard 23 + probe-projects
  22 checks, all green); the reads were already Lane B-owned since
  M6/M7.
- **The client-tasks "Coming-up" degradation — CLOSED (M14).** The
  rail list reads offline from the mirror now; decision 135's other
  half retired with the clients round.

What the certification does NOT claim today is exactly the register
above — the by-design ONLINE set (the auth family, the integrations, the
web settings family, project detail under decision 66's refreshed
reason, the one-row rule-outs: the drag reorder, the canvas promote, the
palette search arm, the notifications page half), the D-08 exclusions,
and the one arm the machines cannot close for Ali: **D2, the interactive
human round** — [`ACCEPTANCE.md`](ACCEPTANCE.md) v3's fifteen steps are
it; whenever he takes his ~15 minutes, the certification's last open
arm closes.

## What could NOT be verified, and by whom it was

The Windows-runtime arms (the real hotkey surface, the real DPAPI wrap
at rest, the installer's SmartScreen path) verify on the CI's Windows
lane — no Windows host exists in this build sandbox (the standing law
since S02). The live-login arm stays honestly absent (the recorded
credential-rotation class — the M19 audit's single careful 401). The
interactive human round above is Ali's own optional pass. Everything
else in this statement was re-run or re-walked at the audited head in
the M19 fresh sandbox, and the release that carries this record is
confirmed by its own artifacts (installer + portable zip + checksums,
every digest re-checked against the release API's own).
