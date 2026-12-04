# Hibana desktop port — progress

Last updated: 2026-12-05 · Session: S02 · Branch heads: desktop full-port bbf4253 (RECON §1–6) + end-of-session docs head / source main e3117752

The plan: `HIBANA-DESKTOP-SPEC.md` §15A (30 sessions, gates R1–R4). The protocol: §16A.
This file is the single ledger — the first row that is not Done is the next session's package.

## Ledger

| Session | Package | Status | Date | Commits | Verified | Not verified |
|---|---|---|---|---|---|---|
| S01 | Baseline + repo split (§12 steps 1–8; full-port trigger; this ledger) | **Done** | 2026-12-04 | kanban `f6306b3, 96a6d18, 0aedf8e` (+autorelease `791bfe6, 39fd2b8, 95b66d6`); desktop seed `b74e60d` + full-port head (see Last handoff); source `8dabca06` | Baseline: desktop `go vet ./internal/...` + `GOOS=windows go vet ./...` + `go test ./internal/...` all PASS; island checksum gate OK (58 files @ 53315f85/v0.4.1.65); island pinned-ref gate OK (fresh sync reproduces checksums); 15/15 island probes PASS. Source: `bun run verify` PASS (tsc+eslint+vitest+build+portability+fn-shapes+import-boundaries) + escape-lint, bundle-size, precache-size, cache-bust, css-bundles, i18n-parity, smoke all PASS at head. Split: CI green on both repos; releases v0.1.64-desktop + v0.1.66-desktop published in hibana-kanban with installer+portable zip+checksums; seed release v0.1.66-desktop published in hibana-desktop (3 assets); `GET /repos/assadigit/hibana-kanban/releases/latest` = v0.1.66-desktop (the exact URL a Kanban build polls); `GET /repos/assadigit/hibana-desktop/releases/latest` = v0.1.66-desktop | Windows-side runtime (installer run, WebView2 boot, the auto-update swap on a real machine) — no Windows host in the sandbox; the Windows CI lanes built both sides green. Source e2e+Lighthouse lanes run on CI only (green at de0cd367; the delta to head is docs-only, verified by commit stat) |
| S02 | Recon A → RECON.md §1–6 (kanban read/write path; DPAPI; Wails file-drop/download @ v2.17.0; settings-page selectors; what tasks.html is; hard-delete + updated_at inventory) | **Done** | 2026-12-05 | full-port `bbf4253` (RECON.md §1–6) + the end-of-session docs head | Health check: git status clean; CI green on full-port heads `ed115f7` + `d1b1235` (desktop runs 47288196777 / 47287741775, both success); `go mod verify` PASS; `go vet ./internal/...` PASS; `go test ./internal/...` 8/8 packages ok (api, auth, quickaccess, store, sync, tray, ui, update); island checksum gate OK (58 files @ 53315f85 / v0.4.1.65); island pinned-ref gate OK (a fresh sync from the session's local hibana-source clone reproduces island.checksums.json byte-identical); probes login + settings + uiredesign ALL PASS. RECON.md §1–6 written, every S02 [verify in Phase 0] item resolved with file:line references: §1 mirror-vs-live (NOTHING reads the mirror — every island read and write goes live through the bridge; the mirror is a write-only pull cache read only by the engine; the outbox is fully built with zero production enqueuers); §2 DPAPI (none exists — session.bin + github-token are 0600 plaintext, the M5 TODO comments; %LOCALAPPDATA% vs spec's %APPDATA% recorded); §3 Wails v2.17.0 from the pinned module source (EnableFileDrop + runtime.OnFileDrop + WebView2 postMessageWithAdditionalObjects ≥1.0.1774.30; NO download manager but runtime.SaveFileDialog exists; assetserver Handler/Middleware mount facts); §4 selectors (#owner-tools [hidden, revealed by hib-init.js:459 on role=owner] + #settings-clipper + [data-admin-link] belt, display:none !important); §5 tasks.html = the All-tasks view (static htmx shell + GET /api/ov-tasks fragment; ONLINE via gateway); §6 the full inventory — all 97 non-test DELETE FROM sites classified [T]/[MOVE]/[STAMPED]/[GAP]/[OUT], the 11-item stamping-gap list for §8.2.3, the per-table updated_at/deleted_at column facts, and the quadrant-order [verify] answer (users.sadhana_quadrant_order, migrations/0026:3) | Windows runtime still not verifiable in this sandbox (no Windows host; the Windows CI lane remains the only Windows verification). Wails options verified from the pinned v2.17.0 module source, not a live WebView2 — G1 (S07) proves live behavior |
| S03 | Recon B + test infra (scripts/localnode; Lane B samples; per-table delta classification; PARITY.md all ~237 endpoints) | Not started | | | | |
| S04 | Server: tombstones, Kanban family (hibana-source branch) | Not started | | | | |
| S05 | Server: tombstones To-do/Notes/Ideas + client IDs + updated_at stamps | Not started | | | | |
| S06 | Server: GET /api/sync/changes + deploy (C3) | Not started | | | | |
| S07 | Gate G1 (router skeleton, Lane C passthrough, Windows CDP smoke; decide pass or Fallback F1) | Not started | | | | |
| S08 | Gateway core (fetch, cookie capture, redirect rewrite, streaming, sw.js stub, offline page, blocklist, lang/dir/theme stamping) | Not started | | | | |
| S09 | Gateway completeness (downloads, uploads, file drop, external links, hidden sections, Desktop settings card, offline banner, sign-in links, rail) | Not started | | | | |
| S10 | Online-page probes (every online row of §7; gateway security 14.6) | Not started | | | | |
| S11 | Release gate R1 (walk PARITY online rows; lockstep; update-path test; INSTALL.md; merge full-port→main; C4) | Not started | | | | |
| S12 | Mirror schema v5 (new tables verbatim DDL, local-only tables, DAOs, v4→v5 upgrade test) | Not started | | | | |
| S13 | Outbox v2 (client IDs, base_updated_at, coalescing, drain rules, pathFor) | Not started | | | | |
| S14 | Delta pull + conflicts + sync UI (pull engine + fallback, tombstone apply, conflicts table, LWW/changed-on-server/needs-attention, badges + sheet) | Not started | | | | |
| S15 | Lane B framework + Kanban reads (registry, validators, chrome endpoints, differential harness, normalizer) | Not started | | | | |
| S16 | Kanban writes (tasks CRUD/move/reorder/complete/delete/archive/clear-done; labels) | Not started | | | | |
| S17 | Kanban rest + island migration (sprints, strategies, archives, screenshots, switcher; island onto the router; retire hibanaFetch seam) | Not started | | | | |
| S18 | Release gate R2 (Kanban airplane-mode e2e scenarios 2–6, 9–11; merge; C4) | Not started | | | | |
| S19 | To-do part 1 (bundle sadhana.html; Lane B reads) | Not started | | | | |
| S20 | To-do part 2 (writes; journal; quadrants; archive; outbox entities) | Not started | | | | |
| S21 | To-do part 3 (recurrence port + parity test; conflict/tombstone scenarios; UI probes; offline e2e) | Not started | | | | |
| S22 | Notes part 1 (bundle notes.html; quick/sticky notes Lane B) | Not started | | | | |
| S23 | Notes part 2 (notebook/vault Lane B; export.md; imports) | Not started | | | | |
| S24 | Ideas part 1 (bundle sparks/spark; ideas Lane B, folders, duplicate-check) | Not started | | | | |
| S25 | Ideas part 2 + media (image queue, thumbnail cache, originals on demand, 500MB LRU; FA/RTL/dark probes) | Not started | | | | |
| S26 | Release gate R3 (four areas airplane-mode scenarios 2–12; merge; C4) | Not started | | | | |
| S27 | Hotkeys part 1 (internal/hotkeys + capture window; write-through local API; EN/FA/RTL) | Not started | | | | |
| S28 | Hotkeys part 2 (Hotkeys settings section; tray-hidden behavior; offline capture e2e) | Not started | | | | |
| S29 | Hardening (scale scenario 12; security review; govulncheck, npm audit, secrets scan; log redaction; DPAPI re-wrap) | Not started | | | | |
| S30 | Parity audit + final release R4 (walk all PARITY rows; RTL/Farsi/dark pass; docs; ACCEPTANCE.md; FINAL-REPORT.md; merge; C4) | Not started | | | | |

## Gate checklists

### R1 (session S11) — the app becomes a strict superset of the Kanban app
- [ ] Every online row of PARITY.md walked and Done (or recorded exception)
- [ ] Version lockstep verified (tag ↔ -X stamps ↔ wails.json ↔ versioninfo.json ↔ desktop.yml placeholder ↔ make-portable ↔ release notes)
- [ ] Update-path test: previous Kanban-only build → full app (data + session survive; fake release server, Windows lane)
- [ ] docs/desktop/INSTALL.md written
- [ ] full-port merged → main; Windows CI lane green on main
- [ ] GitHub Release exists with installer + portable zip + checksums

### R2 (session S18) — the Kanban works offline with sync
- [ ] Kanban airplane-mode end-to-end green (scenarios 2–6, 9–11)
- [ ] Per-item badges + Sync sheet green (EN/FA/RTL)
- [ ] Kanban rows of PARITY.md marked Done
- [ ] full-port merged → main; Release published (installer + zip + checksums)

### R3 (session S26) — all four areas offline
- [ ] Scenarios 2–12 green for To-do, Notes, Ideas
- [ ] PARITY.md rows for the four areas marked Done
- [ ] full-port merged → main; Release published (installer + zip + checksums)

### R4 (session S30) — definition of done (§14.8)
- [ ] Every PARITY.md row Done or an approved exception recorded
- [ ] All suites green in CI; Windows lane produces installer + portable zip
- [ ] Security review of the whole diff (§4 + §13) green
- [ ] Docs complete (SYNC.md, SECURITY.md, TESTING.md, INSTALL.md, ACCEPTANCE.md, OWNER-STEPS.md if needed)
- [ ] FINAL-REPORT.md delivered; releases R1–R4 published; update-path test (Kanban-only → full app) green
- [ ] full-port merged → main; Release published

## Decisions and assumptions (numbered, newest last)

1. **(S01)** The final Kanban release's "bump the version in lockstep" (§12 step 2) is performed by the existing `autorelease` lane (push to main → lane bumps all version files, cuts the tag, publishes) rather than a manual bump — same lockstep outcome, hard rule 9 enforced mechanically. Result: v0.1.64-desktop.
2. **(S01)** The first rename-cleanup push red the CI pinned-ref gate (the `sync-island.mjs` comment repoint sat inside the emitted `DESKTOP_UPDATE_JS` template literal → changed fresh-sync bytes). Fix: revert that file (v0.1.66-desktop). Consequence: the final Kanban release is **v0.1.66-desktop**; the tag `v0.1.65-desktop` exists in hibana-kanban with **no release** (build failed → release job skipped). The v0.1.65 bump's file changes were superseded by the v0.1.66 bump.
3. **(S01)** The seed repo's tag ladder starts with an annotated `v0.1.66-desktop` at the seed commit (same version the seed's files are stamped with — lockstep holds) so the autorelease lane has a seed; the seed push carried branch + tag in one push, so the autorelease guard-2 (HEAD already tagged) exited green instead of cutting a duplicate. The first post-R1 push to main will cut v0.1.67-desktop.
4. **(S01)** `RELEASE_PAT` and `HIBANA_SOURCE_TOKEN` were set on the new repo via the REST API (the session's classic PAT, repo+workflow scopes). The §12 step 5 owner step (GitHub secret screens) was NOT needed — `docs/desktop/OWNER-STEPS.md` not created.
5. **(S01)** `scripts/sync-island.mjs`'s textual mentions of `assadigit/hibana-desktop` stay **frozen** in both repos (one line lives inside the emitted `DESKTOP_UPDATE_JS` template; repointing it would change island bytes at pin 53315f85). The functional repo identity lives in `main.go` (the updater + token store) and `desktop.yml` (`GH_REPO`) only. In the full-port repo the script's comments are already correct (they say hibana-desktop).
6. **(S01)** Verified by API: a Kanban build polls `GET https://api.github.com/repos/assadigit/hibana-kanban/releases/latest` (the internal/update URL pattern, unit-tested against a fake server) — that URL returns v0.1.66-desktop with all three assets, which is how "a Kanban build finds the final release in hibana-kanban" was verified without a Windows host. The full fake-release-server update-path test is S11's exit check (Windows lane).
7. **(S01)** Ops lesson: the first push that CREATES workflow files does not fire the tag-push event for the other ref in the same push — the seed tag had to be deleted and re-pushed (identical annotated tag object) to fire the tag lane. Do not assume tag events on first-content pushes.
8. **(S01)** The sandbox terminal display eats the two characters `[m` when printing bracketed text (ANSI-escape interpretation) — file contents were verified with a byte-preserving reader (the Read tool / python repr) wherever brackets mattered. No repo file was affected.
9. **(S02)** Spec §13 says the mirror lives in `%APPDATA%\hibana\`; the repo fact is `%LOCALAPPDATA%\hibana\` installed / `.\data\` portable (main.go `resolveDataDir`, WPP §8). Repo wins for facts; recorded in RECON §2. No action — the data folder never moves (S2 same-identity rule).
10. **(S02)** RECON §6 classifies archive flows (archive-done, sprint /finish, restore, MCP deleteTaskCore) as **[MOVE]** (task↔project_archives), not [T]: no per-row tombstone for the moved row itself — the §8.4 "archived ≠ deleted" rule reconciles it on the client. S04 revisits if the tombstone table would be simpler with MOVE paths included.
11. **(S02)** The stamping-gap list (RECON §6.7) extends spec §8.2.3's three named fixes with 8 Phase-0 finds (label-set replace, task deps, sprint-delete unassign, category-null, recur-history clear, vault reorder, spark-folder sweep, tag-merge label rewrites). S05's package absorbs all 11.
12. **(S02)** The island's `i18n.js:73` plain-`fetch('/api/auth/me')` fallback never runs on the island (`window.__hibanaMe` is always defined first, desktop-login.js:65) — no asset-server route needed for /api/auth/me. Recorded so nobody adds one.
13. **(S02)** Ops lesson (extends decision 8): a large python-heredoc patch wrote THREE mangled characters into PROGRESS.md/worklog.md mid-string (§4/§5/§6 arrived as U+00A4/U+00A5/U+00A6 with the digit eaten — intermittent transport corruption of backslash-u escapes in big command payloads; an isolated re-test of the same escape passed clean, so it is not deterministic). Caught by post-write byte verification and fixed. Rule going forward: write content-bearing files through the Write tool (safe in this session), build special chars with chr() in shell patches, and ALWAYS re-read what was written with a byte-preserving reader before committing.

## Risks and open questions

- **Which line is Ali's installed app on?** Installs that updated to v0.1.64/v0.1.66 (published 2026-12-04, ~07:00 UTC) now watch `hibana-kanban` (the intended maintenance line, §12 step 2) and will NOT auto-migrate to the full app; installs on ≤0.1.63 watch `hibana-desktop` and will be offered the full app at R1 (§12 step 6, S2). If Ali's own machine took the v0.1.64/v0.1.66 update in the ~35-minute window today, his app stays on the maintenance line — installing the full app's installer at R1 supersedes it in place (same app identity, same data folder, S2).
- The tag `v0.1.65-desktop` in hibana-kanban has no release (the failed cut). Harmless — the ladder stepped past it (v0.1.66 exists).
- The Windows CI lane is the only Windows verification available to this project (no Windows host in the sandbox); every Windows-runtime claim must stay tied to a green CI run or be marked NOT VERIFIED.
- **(S02)** The vault-note reorder gap (vault/notes.ts:188 — no `updated_at` stamp) is masked today by the full-snapshot board pull; between S12 (schema v5) and S05's §8.2.3 fix landing in production, a delta built on `updated_at` would MISS vault reorders. Sequencing note: the delta endpoint (S06) ships after the stamp fixes (S04–S05) — keep that order.
- **(S02)** MCP writes/harddelete/undo are additional delete paths over the same user tables (RECON §6.6) — S04/S05 tombstone wiring must cover them, not just the app routes.
- **(S02)** /tmp wipes between sessions took the Go SDK, module cache and Playwright browsers (re-provisioned this session at /tmp/go-sdk, /tmp/gomodcache, /tmp/pw-browsers, ~4 min). Sessions should budget for the re-setup; the repos themselves are safe on GitHub.

## Spec deviations

- None in S01. (The v0.1.65 CI failure was an execution error, caught and fixed in-session; see decision 2.)

## Unrelated issues noticed (not touched)

- `gofmt -l` flags three pre-existing files in the inherited Kanban tree: `internal/api/client.go`, `internal/api/client_test.go`, `internal/sync/sync_test.go` (CI runs `go vet`, not `gofmt`, so this is invisible to CI). Left as-is — not this session's scope.
- hibana-source main head `8dabca06` (the spec-copy commit) is docs-only; its CI is skipped by design (`paths-ignore: **.md`). The last code-bearing head `de0cd367` is CI-green including both e2e shards.
- **(S02)** `gofmt -l` still flags the same three inherited files (carried from S01; unchanged).
- **(S02)** `src/routes/tasks.ts` carries a D1-deploy-ahead belt (updated_at fallback to born-order) — harmless, noted only because RECON §5 cites the route.
- **(S02)** `hibana-source`'s Playwright resolved to 1.64.0 (chromium_headless_shell-1248 / Chrome for Testing 156) — probes green; nothing to do.

## Last handoff

~~~
Continue the Hibana desktop port as session S03: Recon B + test infrastructure.
Repos: assadigit/hibana-desktop (branch full-port, head bbf4253 at the time of writing, plus this session's end-of-session docs commit that follows it — verify with `git ls-remote`) and assadigit/hibana-source (branch main, head e3117752 at the time of writing).
First read HIBANA-DESKTOP-SPEC.md Section 15A row S03 and Section 16A, then docs/desktop/PROGRESS.md.
State of the work: S02 (Recon A) is done and pushed — docs/desktop/RECON.md §1–6 lives on full-port and resolves every S02 [verify in Phase 0] item with file:line references: nothing reads the mirror today (every island read AND write goes live through the bridge; the mirror is a write-only pull cache; the outbox is fully built with zero production enqueuers), no DPAPI exists (session.bin + github-token are 0600 plaintext; the M5 TODO), the Wails v2.17.0 file-drop options exist (EnableFileDrop + runtime.OnFileDrop, WebView2 ≥ 1.0.1774.30) while downloads have no built-in manager (runtime.SaveFileDialog is the Save-as half), the settings-page hide selectors are #owner-tools + #settings-clipper (+ [data-admin-link]), tasks.html is the All-tasks view (GET /api/ov-tasks htmx fragment, ONLINE), and the full hard-delete/soft-delete/updated_at inventory is classified with an 11-item stamping-gap list (RECON §6.7) that S05's server work absorbs. Nothing of the port itself is designed or built beyond that — the mirror is still schema v4, sync is still the Kanban pull engine, and no router/gateway/localapi code exists.
Start with: the health check (Section 16A part A: git status clean; CI green on the full-port head; the fast subset that ran green in S01/S02: `go vet ./internal/... && go test ./internal/...`, `node scripts/sync-island.mjs --ref 53315f85 --src ../hibana-source --check`, and any probe). Then the first three concrete tasks of Recon B: (1) build `scripts/localnode` — boots hibana-source on plain Node 24+ with a temp SQLite file, a free port, a seeded user and fixtures for the four areas; it is the harness every later differential contract test and UI probe rides (reference the existing e2e boot pattern in hibana-source: playwright.config.ts's E2E_PORT/E2E_DB/E2E_SHOTS parametrization, `npm run migrate:node`, `npm run seed:admin:node`, `npm run start:node`; the spec §14.2 wording is the contract); (2) capture request/response samples for every Lane B endpoint into `docs/desktop/samples/` (the endpoint families are spec §9.2 plus the read sites in RECON §1.2 — Kanban board/labels/sprints/strategies/archives/screenshots, To-do GET /api/sadhana JSON branch + task CRUD + journal + quadrants + archive, Notes /api/notes + /api/vault/*, Ideas sparks + spark folders, chrome /api/nav + /api/auth/me + /api/notifications); (3) classify each table delta-able vs full-snapshot (RECON §6.8's column facts are the starting point — the tables with no `updated_at` are the whole-table-return family) and write RECON §7. Then finish `PARITY.md` — every page, feature and endpoint (about 237; one row per route registered under src/routes/).
Watch out for: (a) the sandbox terminal eats the two characters `[m` when PRINTING bracketed text — verify file contents with a byte-preserving reader, never by eyeballing bash output; (b) scripts/sync-island.mjs must never be edited casually — one of its "comments" is inside the emitted DESKTOP_UPDATE_JS template literal (the S01 CI failure; PROGRESS.md decision 2); (c) background processes die between tool calls in this sandbox — run long jobs in the foreground; /home/z is slow for many-small-file writes, /tmp is fast but wiped between sessions (this session re-extracted the Go SDK to /tmp/go-sdk from go.dev/dl go1.27.2, GOMODCACHE=/tmp/gomodcache, PLAYWRIGHT_BROWSERS_PATH=/tmp/pw-browsers with chromium_headless_shell-1248 — re-provision before running Go/probes; budget ~4 minutes); (d) the island probes need hibana-source's node_modules (`bun install --frozen-lockfile`) and the PLAYWRIGHT_BROWSERS_PATH above; (e) hibana-source CI ignores `**.md` pushes — docs-only commits there trigger no CI/CD; (f) never push to hibana-desktop main (auto-releases; main moves only at R1–R4) — all work goes to full-port; (g) localnode needs Node 24+ for node:sqlite — check `node --version` first and record what the sandbox provides; (h) the samples must contain no secrets — seed a fixture user with fixture credentials; never capture real tokens or the spec's test-account password into docs/desktop/samples/; (i) PARITY.md is big — generate the endpoint walk programmatically (grep the route registrations in src/routes/ and src/app.ts) rather than by hand, then curate.
Exit checks for this session (spec §15A S03): `localnode` boots and tears down cleanly in CI on Linux; `PARITY.md` has a row for every endpoint under `src/routes/`; samples committed.
Checkpoints: C1, C2. Do the end-of-session protocol when the package is done or the budget is about 80% used.
~~~
