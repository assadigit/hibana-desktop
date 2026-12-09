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
  typing in the capture window, and doing the ten steps of
  [`ACCEPTANCE.md`](ACCEPTANCE.md) on Ali's own PC. The CI proved the same
  chains with synthetic key events and driven pages (the capture smoke
  25/25, the real-window arm, the focus law); the human round is the one
  recorded open arm of PARITY row D2 — Ali's own optional 5 minutes.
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
The only optional, non-blocking task is the 5-minute acceptance round:
[`ACCEPTANCE.md`](ACCEPTANCE.md) — ten numbered steps on your own PC; if
all ten behave as described, the port is accepted end to end.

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
