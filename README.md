# hibana-desktop

The **full Hibana Windows desktop client** — a Go + [Wails v2](https://wails.io) + WebView2 +
`modernc.org/sqlite` application built as a **1:1 port of the whole Hibana web app**
(same account, same data, same look, EN/FA). Four areas — **Kanban, To-do, Notes, Ideas** —
work **fully offline, edits included**, and sync automatically when the internet returns;
every other page works online inside the same window through the built-in gateway.
Two global hotkeys give instant capture of an idea or a sticky note from anywhere in Windows.

**The build plan:** `HIBANA-DESKTOP-SPEC.md` (repo root) — 30 work sessions (§15A),
four release gates R1–R4, the ledger and verification record in
[`docs/desktop/PROGRESS.md`](docs/desktop/PROGRESS.md). All port work happens on
branch `full-port`; `main` moves only at the release gates.

**Where this repo comes from:** it was seeded (2026-12-04, session S01) from the final
Kanban-only app at [`assadigit/hibana-kanban@95b66d6`](https://github.com/assadigit/hibana-kanban)
— same app identity, same data folder, so the full app supersedes the Kanban-only app
in place (the Kanban-only maintenance line lives on in hibana-kanban).

## Status (at the port's completion, session S30)

| Milestone | State |
|---|---|
| The Kanban port (the seed) | **DONE + live** — everything hibana-kanban shipped through v0.1.66 |
| **The full port** (spec §15A, S01–S30) | **DONE** — all 30 packages Done in [`docs/desktop/PROGRESS.md`](docs/desktop/PROGRESS.md); the §14.8 definition of done met at session S30 |
| Offline areas | **Kanban, To-do, Notes (quick + notebook), Ideas — fully offline, edits included**, with per-item sync badges, a Sync sheet, conflict handling ("Needs your attention") and automatic sync |
| Desktop extras | **Both capture hotkeys** (Idea + sticky note, editable in Settings → Hotkeys), tray, start-with-Windows, EN/FA + light/dark |
| Releases | R1 `v0.1.67-desktop` · R2 `v0.1.70-desktop` (ladder through v0.1.73) · R3 `v0.1.75-desktop` · R4 the final release (see [releases](https://github.com/assadigit/hibana-desktop/releases)) |

The owner-facing pages: [`docs/desktop/INSTALL.md`](docs/desktop/INSTALL.md) (install +
first run), [`docs/desktop/ACCEPTANCE.md`](docs/desktop/ACCEPTANCE.md) (the optional
5-minute eyeball round), [`docs/desktop/FINAL-REPORT.md`](docs/desktop/FINAL-REPORT.md)
(the end-of-port report).

## How the app works (the four-lane router)

Every page is served by one in-process router (spec §6) with four lanes:

- **Bundled offline pages** — the four areas' own web pages, shipped as the
  checksummed *island* and served from the app itself; they read and write
  through the **local API (Lane B)**, which mirrors the server's API
  byte-for-byte (the differential batteries prove it against a real local
  server on every push).
- **Local API (Lane B)** — the offline areas' data lives in the local SQLite
  mirror (schema v5+, the server's own DDL); writes land locally first and
  enqueue into the **outbox**, which drains to the server in order with
  duplicate-safety, retry, dead-letter and per-item status.
- **Online API passthrough (Lane C)** — the live API endpoints, the Go side
  owning the cookie jar and the trusted `Origin` stamp on writes.
- **The gateway (Lane D)** — every other page of hibana.ir is fetched live and
  rendered inside the window, byte-identical to the web: not an open proxy
  (one configured base URL), `Set-Cookie` captured Go-side, admin/clipper
  blocked, external links to the system browser, downloads/uploads supported.

One **sync engine** ties the mirror to the cloud: delta pull
(`/api/sync/changes`) with whole-table fallback, tombstones, last-writer-wins
with a "Needs your attention" list for delete-vs-edit conflicts, and the
5-minute cadence + the manual Sync button. Secrets (session, optional GitHub
token) are DPAPI-wrapped at rest on Windows (`internal/dpapi`).

## Layout

```
main.go                     bootstrap: window, single-instance, portable-mode lock,
                            the router mount, the sync loop, hotkeys wiring, tray,
                            the close-to-tray contract, theme + language stamping
internal/router/            the four-lane router + the blocklist + serve-time
                            lang/dir/theme stamping for every lane
internal/loopback/          the F1 loopback server (127.0.0.1, per-launch token) —
                            the second origin the gateway pages and the capture
                            window load from; also hosts the probe harnesses
internal/gateway/           Lane D: proxy, downloads (Save-as), uploads, external
                            links, the offline page, the sign-in card
internal/localapi/          Lane B: the handler registry mirroring the server API,
                            validators, the differential-test harness
internal/store/             the SQLite mirror (modernc.org/sqlite): schema v5+,
                            DAOs, outbox v2 (coalescing, client ids), conflicts,
                            media queue + 500 MB LRU thumbnail cache
internal/sync/              the engine: delta pull + fallback, tombstone apply,
                            LWW merge, drain, media drain, the sync scenarios
internal/api/               the cloud client: cookie jar, Origin stamping, ETag
                            cheap-poll, retry/pacing
internal/auth/              login + session restore (FileStore; DPAPI at rest)
internal/dpapi/             the Windows DPAPI seam (dpapi1: container + the
                            read-time re-wrap of legacy plaintext files)
internal/hotkeys/           RegisterHotKey backend + pure layer + fakes
internal/capture/            the quick-capture window page (Idea / sticky note),
                            served at /__capture, write-through to local API
internal/ui/                the JS↔Go bridge, login surface, settings sheet
                            (Sync, Update, GitHub access, Account, Appearance,
                            Hotkeys), sync sheet, theme, upload, hotkeys bindings
internal/tray/  internal/quickaccess/  internal/update/  internal/winshell/
                            tray + start-with-Windows + the GitHub-Releases
                            updater (checksum-verified) + Windows shell bits
frontend/dist/              THE ISLAND — the checksummed snapshot of the web
                            pages (board, to-do, notes, sparks, spark, login…),
                            generated by scripts/sync-island.mjs. NEVER hand-edit.
scripts/sync-island.mjs     the island sync: content-addressed reads from
                            hibana-source at the pinned ref + checksums + --check
scripts/probe-*.mjs         the island probes (login, logout, settings, sync
                            sheet, media, …) driven at the exact Wails boundary
scripts/localnode.mjs        boots hibana-source on Node (temp SQLite, seeded
                            user + fixtures) — the harness every Go suite uses
scripts/secrets-scan.mjs    the secrets scanner (diff vs main + tracked tree)
build/windows/              versioninfo + icon (wails build consumes these)
installer/hibana.nsi        the NSIS installer spec (per-user, leaves-no-residue)
scripts/make-portable.ps1   hibana.exe → hibana-portable-<ver>.zip
.github/workflows/desktop.yml       the CI: 5 lanes (build+smoke on windows-latest,
                            probe, sync-scenarios, localnode, security) + the
                            tag-driven Release lane
.github/workflows/autorelease.yml  every push to main cuts the next patch release
```

## The island pin (the parity contract)

`frontend/island.checksums.json` seals the embedded web snapshot.
Current pin: **`cae1f1f6` / `v0.4.1.66`** (recorded in `scripts/sync-island.mjs`
and mirrored in `desktop.yml`'s `WEB_REF`/`WEB_VERSION` — they move together).
CI's `sync-island.mjs --check` FAILS if the island drifts from the pin; moving
the island = bump the pin consts in the script, re-sync, release. Both versions
(desktop semver + web ref) are stamped into the binary:

```bash
wails build -platform windows/amd64 \
  -ldflags "-s -w -X main.Version=0.1.76 -X main.WebRef=cae1f1f6"
```

A plain-Go cross-build from Linux works too (the Windows target is cgo-free):

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=0.1.76 -X main.WebRef=cae1f1f6" -o hibana.exe .
```

The canonical build host is Windows (or the CI's `windows-latest`) — `wails build`
adds the icon/VERSIONINFO resources and can emit the NSIS installer (`-nsis`).

## Tests

```bash
export PATH=/tmp/go-sdk/bin:$PATH     # the pinned Go SDK (toolchain go1.27.4)
go vet ./internal/... && GOOS=windows go vet ./...
go test -race ./...                                     # the fast suite (all packages)

# the gated suites (the CI lanes' own sets) — need a hibana-source checkout
# bun-installed at the pin (bun install --frozen-lockfile):
export HIBANA_S13_SCENARIOS=1 HIBANA_S13_SRC=../hibana-source
go test -run '^TestS13SyncScenarios$|^TestS14SyncScenarios$|^TestS18SyncScenarios$|^TestS20TodoScenarios$|^TestS21TodoScenarios$|^TestS23NotesScenarios$' ./internal/sync -v -count=1 -timeout 15m
go test -run '^TestS15DifferentialKanban$|^TestS16DifferentialWrites$|^TestS17DifferentialRest$|^TestS19DifferentialTodo$|^TestS20DifferentialTodoWrites$|^TestS21RecurrenceParity$|^TestS22DifferentialNotesQuick$|^TestS23DifferentialNotesVault$|^TestS24DifferentialIdeas$|^TestS25DifferentialMedia$' ./internal/localapi -v -count=1 -timeout 20m
go test -run '^TestS25MediaScenarios$|^TestS29ScaleScenario$' ./internal/sync -v -count=1 -timeout 10m

# the UI probes (Playwright chromium; PLAYWRIGHT_BROWSERS_PATH as you like) —
# the S10 online round, the S18/S21 airplane E2E rounds, the S19 to-do, S22
# notes, S24 ideas, S25 media, S27 capture and S28 settings probes:
export PLAYWRIGHT_BROWSERS_PATH=/tmp/pw-browsers
env HIBANA_S10_PROBE=1 HIBANA_S10_SRC=../hibana-source HIBANA_S10_OUT=/tmp/probe-s10-out \
  go test -run '^TestS10OnlineProbes$' ./internal/loopback -v -count=1 -timeout 20m

# the island probe fleet (the legacy Kanban surface, still green):
node scripts/probe-login.mjs --src ../hibana-source
node scripts/probe-logout.mjs --src ../hibana-source
node scripts/probe-syncsheet.mjs --src ../hibana-source
node scripts/probe-media.mjs --src ../hibana-source    # …and the rest of probe-*.mjs

# the gates:
node scripts/sync-island.mjs --ref cae1f1f6 --check    # the island drift gate
node scripts/secrets-scan.mjs                          # the secrets scan
```

Every gated probe run is grepped for `--- SKIP:` after a green pass (decision 108's
law — a silently-skipped arm must never read as green).

## Hard rules (the builder's ten commandments)

1. **No secrets in the binary. Ever.**
2. **The cloud stays the single source of truth**; the mirror is a cache + offline workspace.
3. **Don't "fix" the deliberate web-surface exceptions** without owner input.
4. **Keep the seam thin** — one adapter; a new call site means re-run the sync, not a hand-patch.
5. **Origin on every write** — the Go client owns it, the island never knows.
6. **Never mix data dirs** — installed vs portable locks at first launch.
7. **M0 before desktop mutations** — the offline creates depend on the server contract (spec §8.2).
8. **The web suite stays green** through anything shared.
9. **Both versions on every release** — desktop semver + embedded web ref, in lockstep everywhere (the tag, the `-X` stamps, wails.json, versioninfo.json, the desktop.yml dev placeholder, make-portable, the release notes).
10. **The bridge is an API surface** — one Request method, allow-lists, validated inputs.
