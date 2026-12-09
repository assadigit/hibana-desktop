# FINAL-REPORT.md — the Hibana desktop port, end of Phase 8 (session S30, 2026-12-09)

Spec §18: the final report, in plain language. The 30-session plan (§15A) is
complete; releases R1–R4 are published; the definition of done (§14.8) is met.

## What was built

Hibana for Windows is no longer "the Kanban app" — it is the **whole Hibana
desktop client**. One window, one sign-in (your hibana.ir account), and:

- **The four areas work fully offline, edits included** — Kanban (tasks,
  labels, sprints, strategies, screenshots), To-do (recurrence, journal,
  archive), Notes (quick/sticky notes and the notebook/vault) and Ideas
  (sparks, folders, images). Everything you change offline is saved locally
  first, shows a waiting-to-send badge, and syncs by itself the moment the
  internet returns — duplicate-safe, order-keeping, with a "Needs your
  attention" list for the rare same-item conflict (your edit is never
  silently lost).
- **Every other page of the website works inside the same window** —
  Dashboard, Projects, Calendar, Canvas, Whiteboard, Gallery, Archive,
  Reports, Notifications, Clients, Tasks, Settings — live through a built-in
  secure gateway (not a browser tab: same look, same behavior, downloads and
  uploads included; the admin console and web clipper are deliberately
  blocked).
- **Two global capture hotkeys** — Ctrl+Alt+H (instant Idea) and
  Ctrl+Alt+N (instant sticky note) — work from anywhere in Windows, online
  or offline, and can be changed in Settings → Desktop → Hotkeys.
- **EN + FA (full RTL), light/dark following Windows, Gregorian + Shamsi** —
  everywhere, including the offline pages.
- **The same app identity as the old Kanban app** — the installed app
  updates itself into the full app (nothing to migrate, nothing to re-enter);
  installer + portable zip + checksums on every release; DPAPI wraps the
  stored session at rest.

Server-side (hibana-source, sessions S04–S06): small, additive, migration-
numbered changes only — delete records (tombstones), app-made IDs for
idempotent creates, trustworthy timestamps, and one new endpoint
(`GET /api/sync/changes`). The web app behaves exactly as before; its whole
existing test suite stayed green throughout.

## What was verified, and how

The parity contract lives in `docs/desktop/PARITY.md` — **301 table rows
(32 pages/features + 6 desktop-only + 9 root routes + 253 API endpoints)**.
Every row is **Done** (280) or **n/a — server-side, never an app surface**
(20); zero Partly, zero Not-started, zero grey. Each Done row cites the test
or probe that proves it. The S30 walk (this session) re-verified the whole
ledger against its cited evidence with the suites re-run locally at the
final code head (`2f0a594`, island pin `cae1f1f6`):

- **The parity suites, re-run locally (S30):** `go vet` (Linux + Windows
  target) PASS · `go test -race ./...` 16/16 packages green · the six sync
  scenario batteries + the ten differential batteries + the media scenarios
  + the scale scenario, **18/18 PASS, zero skipped** · the localnode smoke
  15/15 · the **nine UI probes all green with zero skipped arms — 483 checks
  total** (S10 online 87 · S18 Kanban airplane 35 · S19 To-do 34 · S21
  To-do airplane 18 · S22 Notes 69 · S24 Ideas 38 · S25 Media 24 · S27
  Capture 25 · S28 Settings+Hotkeys 153) · the fifteen legacy island probes
  (login…syncsheet) green · the security battery: govulncheck
  "No vulnerabilities found", the secrets scan clean, `npm audit` 0
  production findings at the pin · the island checksum gate OK (75 files at
  `cae1f1f6`/v0.4.1.66) · `gofmt` clean except the 34 recorded legacy files
  (untouched by policy).
- **The performance budgets** (`docs/desktop/TESTING.md`, enforced by
  `TestS29ScaleScenario` on every push): at 12,523 seeded rows the cold pull
  measures **0.88 s** (budget 30 s), the warm pull **25 ms** (10 s), the
  convergence pull **12 ms / 0 rows**, the store reopen **1.2 ms** (5 s),
  every windowed read/search **12 µs–48 ms** (2 s each).
- **The RTL/Farsi/dark pass on every new screen (S19–S28)** — the probes'
  own arms, re-run this session with their artifacts kept: the Kanban
  airplane round's FA/RTL pass, the To-do board in FA and in FA+dark, the
  Notes vault in FA and FA+dark, the Ideas shelf in FA and dark, the Media
  shelf in FA and dark, the Capture window in FA/RTL and dark, the Settings
  sheet (incl. Hotkeys) in FA+dark — plus the S10 i18n checks for the
  gateway pages' serve-time lang/dir/theme stamping. All green; the dark
  screenshots verified as rendered content, not blank frames.
- **The recorded exceptions, re-verified:** decision 107's reclassification
  of `POST /api/projects/reorder` (ONLINE by design — the projects page's
  own drag; the recorded-exception line stands on the row) and the one thing
  only Ali can do — the **interactive human round** — which is exactly what
  `docs/desktop/ACCEPTANCE.md` (spec §14.7: optional, five minutes, not
  blocking) now gives him.
- **CI on every push** (five lanes: the windows-latest build+smoke lane, the
  probe lane, the sync-scenarios lane, the localnode lane, and since S29 the
  security lane) — all green at the final code head `2f0a594`, and re-run by
  the R4 tag lane at the released tree.

## What could NOT be verified — and where it was instead

- **The Windows-native arms never ran on this (Linux) workbench:** the real
  DPAPI round-trip, the WebView2 windowed smoke (Gate G1/F1), the real-key
  capture smoke (25/25), the synthetic-key OS test, and the update-path
  test (build N → N+1 through the real updater). These are **verified on the
  windows-latest CI lanes on every push and again by the R4 tag run** —
  recorded as "verified on the Windows CI lane, not locally" throughout
  `PROGRESS.md`; never claimed as local results.
- **The look on Ali's real machine.** The probes screenshot everything at
  1440×900 Chromium; a real Windows desktop with a real GPU is the
  optional ACCEPTANCE round.

## Assumptions and decisions (S-list + the port's own)

All spec author defaults (S1–S17) held; Ali's D1–D10 were never reopened.
The port's own decision log lives in `docs/desktop/PROGRESS.md` (numbered,
currently through decision 118; S30 adds: **119** — OWNER-STEPS.md is not
needed, the release secrets were set via the API and nothing in the
finished port needs owner hands; **120** — the S30 walk's re-run set: every
CI lane re-run locally where the platform allows, the Windows arms cited to
their lanes, and the media probe's standalone form requires the Go harness
env — its evidence class is `TestS25MediaProbe`, green).

## Spec deviations (all recorded in PROGRESS.md, none silent)

The material ones: **Gate G1 was replaced by Fallback F1** (the pinned Wails
v2.17.0 stack makes the CDP smoke impossible; the loopback HTTP server
carries the same evidence contract — RECON §9, decision 30); the update-path
test's subject is the full app's own N→N+1 path per decision 45 (the
Kanban-line arrangement); the S18 harness runs the sync loop at a 20 s tick
inside probes (production's 5-min loop is verbatim); the R2-era scenario-9
carve-out was retired when S25's media lane landed; decision 107's
`projects/reorder` reclassification. The **four upstream hibana-source
warts stand record-only** (RECON §27.7 + the S21/S22 pair) — the source repo
is read-only for this port.

## Risks

- **Fallback F1 is in use** (not G1) — proven end-to-end on windows-latest
  (the smoke, the capture window, the update path all ride it) and stable
  through 30 releases; recorded as the port's architecture.
- **Unsigned binary** (S12): Windows SmartScreen warns on first portable
  launch — documented in `docs/desktop/INSTALL.md`.
- **The S18 offline-DELETE transient** (the hover-reveal race, once, on one
  runner): evidence-classified and confirmed green twice since; it did not
  recur in this session's walk re-run (35/35 clean). Recorded in PROGRESS
  risks.
- **Upstream web drift:** the island is pinned (`cae1f1f6`); moving it is a
  deliberate re-pin, never a silent drift (the checksum gate enforces it on
  every push).

## Unrelated issues noticed, not touched

Recorded in PROGRESS.md ("Unrelated issues"): the hibana-source items (the
`undoTimer` web bug on To-do delete, the magic-wand 404 fallback, the CI
trigger-string mangling, the gofmt-flagged inherited files — now the
recorded 34) — all upstream or out-of-scope, listed there verbatim.

## New dependencies and why

`golang.org/x/net v0.62.0` + toolchain `go1.27.4` (the S29 govulncheck
findings — all four were AFFECTING code paths, fixed in-session);
`go-webview2` promoted to the direct require block where it always belonged.
The island's own package tree is the web's (read-only, 0 production
vulnerabilities at the pin). Nothing else was added.

## The exact remaining steps for Ali

**Required: nothing.** The app updates itself (within 2 hours of the R4
release, or immediately via the Update button). Optional, five minutes,
not blocking: the ten-step eyeball round in
[`docs/desktop/ACCEPTANCE.md`](ACCEPTANCE.md). When the project is fully
retired, per repo policy, rotate the credentials that were used during
development (GitHub PAT, Cloudflare, Telegram, healthchecks) — say
"credentials used, not stored" applies to this whole port.

## Where everything lives

| Doc | Path |
|---|---|
| The plan + the definition of done | `HIBANA-DESKTOP-SPEC.md` (§14.8) |
| The ledger + the decision log + the gate checklists | `docs/desktop/PROGRESS.md` |
| The parity contract (every page, feature, endpoint) | `docs/desktop/PARITY.md` |
| The recon facts, session by session | `docs/desktop/RECON.md` |
| Install + first run (owner-facing) | `docs/desktop/INSTALL.md` |
| The optional owner acceptance round | `docs/desktop/ACCEPTANCE.md` |
| The sync protocol | `docs/desktop/SYNC.md` |
| Security: the review + what is/is not protected | `docs/desktop/SECURITY.md` |
| The performance budgets + how to reproduce | `docs/desktop/TESTING.md` |
| The session history | `worklog.md` |

## The releases

| Gate | Release | What it made the app |
|---|---|---|
| R1 | [`v0.1.67-desktop`](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.67-desktop) | every online page inside the window (a strict superset of the Kanban app) |
| R2 | [`v0.1.70-desktop`](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.70-desktop) (ladder through v0.1.73) | the Kanban works offline, edits included |
| R3 | [`v0.1.75-desktop`](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.75-desktop) | To-do, Notes and Ideas offline too — all four areas |
| **R4** | **[`v0.1.78-desktop`](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.78-desktop)** | the final release: hardening + the parity audit + the finished docs (the ladder's next patch after v0.1.77, cut automatically by the merge) |

Every release carries the installer (`hibana-amd64-installer.exe`), the
portable zip (`hibana-portable-<ver>.zip`), `checksums.txt`, and notes that
name **both** versions (app + embedded web island `cae1f1f6`/v0.4.1.66) —
the version lockstep (hard rule 9) verified at every tag.
