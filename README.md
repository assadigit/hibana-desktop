# hibana-desktop

The **full Hibana Windows desktop client** — a Go + [Wails v2](https://wails.io) + WebView2 +
`modernc.org/sqlite` application, a **1:1 port of the whole Hibana web app**
(same account, same data, same look, EN/FA). Four areas — **Kanban, To-do, Notes, Ideas** —
work **fully offline, edits included**, and sync automatically when the internet returns;
every other page works online inside the same window through the app's own secure gateway.
Two global hotkeys give instant capture of an idea or a sticky note from anywhere in Windows.

**The port is COMPLETE** (session S30, release gate R4 — the plan was
`HIBANA-DESKTOP-SPEC.md` §15A, 30 sessions S01–S30, four release gates R1–R4):
all 30 ledger rows are Done in
[`docs/desktop/PROGRESS.md`](docs/desktop/PROGRESS.md); every row of
[`docs/desktop/PARITY.md`](docs/desktop/PARITY.md) is walked and Done (or an
explicitly recorded exception). The releases: **R1 = v0.1.67** (every online
page through the gateway), **R2 = v0.1.70** (Kanban offline + sync),
**R3 = v0.1.75** (all four areas offline), **R4 = [v0.1.78-desktop](https://github.com/assadigit/hibana-desktop/releases/tag/v0.1.78-desktop)**
(the final release — the
[releases page](https://github.com/assadigit/hibana-desktop/releases) carries
installer + portable zip + checksums for each; installed builds auto-update
via [/releases/latest](https://github.com/assadigit/hibana-desktop/releases/latest)).

**Where this repo comes from:** it was seeded (2026-12-04, session S01) from the final
Kanban-only app at [`assadigit/hibana-kanban@95b66d6`](https://github.com/assadigit/hibana-kanban)
— same app identity, same data folder, so the full app supersedes the Kanban-only app
in place (the Kanban-only maintenance line lives on in hibana-kanban).
Port work lived on branch `full-port`; `main` moved only at the release gates.

## Working on Hibana from now on: the shared-feature law (the standing rule)

Since the offline-1to1 program's certification (M10, 2026-12-12), the two apps
are maintained **as one product on two platforms** — Ali's own standing rule,
codified in `docs/specs/offline-1to1.md` §7:

1. **One feature, both apps.** Every user-facing change starts **web-first** in
   [hibana-source](https://github.com/assadigit/hibana-source), under that
   repo's own session protocol (its AGENTS.md, its verify battery, its records).
2. **The same round re-pins the island.** The desktop half lands in the SAME
   round: `scripts/sync-island.mjs`'s `PIN_REF`/`PIN_PACKAGE_VERSION` + the
   `desktop.yml` `WEB_REF`/`WEB_VERSION`/`SYNC_REF` twins move to the new web
   head, the island regenerates through the pipeline (never a hand-edit — any
   desktop-owned delta is a recorded seam in the script, and a seam whose
   subject matter the web adopts gets DELETED, as S289 did), and the gates
   re-run at the new pin.
3. **PARITY gets or updates its row at pin time** — PARITY never goes grey.
4. **Web deploy + desktop release ship together.** A web change without its
   desktop half is an unfinished round; the paired desktop release rides the
   merge law (full-port → main at a green gate fires the autorelease).
5. **Desktop-native features** (tray, hotkeys, capture, auto-update) land
   desktop-first; any web-visible half of them goes web-first per 1.
6. **The five verification lanes always**; the merge law unchanged.

The first fully closed cycles under this law: **S289** (the go-to.js hint-pill
rAF race — web fix + same-round re-pin + the seam deleted; RECON §41) and
**S290** (the command palette's Alt guard — a real web bug the desktop's own
probe caught; RECON §42).

## The desktop-only docs (the port's own record)

| Doc | What it holds |
|---|---|
| [`docs/desktop/PROGRESS.md`](docs/desktop/PROGRESS.md) | the 30-session ledger, gate checklists R1–R4, every decision (1–120+), risks, deviations |
| [`docs/desktop/PARITY.md`](docs/desktop/PARITY.md) | the parity audit: every page, feature and ~253 endpoints, each with its test evidence |
| [`docs/desktop/RECON.md`](docs/desktop/RECON.md) | the recon facts, session by session (§1–§41) |
| [`docs/desktop/SYNC.md`](docs/desktop/SYNC.md) | the sync contract (scopes, collections, the pull protocol, tombstones) |
| [`docs/desktop/SECURITY.md`](docs/desktop/SECURITY.md) | the §13 security review: threats, walls, what is not protected, token rotation |
| [`docs/desktop/TESTING.md`](docs/desktop/TESTING.md) | the scale budgets (scenario 12) and how to reproduce them |
| [`docs/desktop/INSTALL.md`](docs/desktop/INSTALL.md) | install + first run (installer vs portable, what works offline) |
| [`docs/desktop/ACCEPTANCE.md`](docs/desktop/ACCEPTANCE.md) | the owner-acceptance steps (v2: twelve steps incl. the offline boot, the hands-off reconnect, the keyboard chrome) |
| [`docs/desktop/FINAL-REPORT.md`](docs/desktop/FINAL-REPORT.md) | the end-of-port report (spec §18) |

## Layout (the full app)

```
main.go                     bootstrap: window, single-instance, portable-mode data dir
                            (the never-mix rule), the router + gateway + loopback mounts,
                            the 5-minute sync loop, the hotkey manager, the capture
                            window, close-to-tray, theme wiring
internal/router/            Lane A (the bundled island documents) + the lane dispatch,
                            the serve-time lang/dir/theme stamping
internal/gateway/           Lane D — the secure gateway to hibana.ir (cookie capture,
                            redirect handling, blocklist, streaming, downloads/uploads)
internal/loopback/          the F1 loopback origin (127.0.0.1, per-launch random token)
internal/localapi/           Lane B — the local API (differential parity with the server)
internal/api/               the cloud client (cookie jar, ETag cheap-poll, pacing)
internal/auth/              login + session restore (DPAPI-wrapped at rest, S29)
internal/dpapi/             the Windows DPAPI container + the legacy re-wrap migration
internal/store/             the SQLite mirror (modernc.org/sqlite): DDL verbatim from
                            the server migrations, outbox + meta + deletion-shadow
internal/sync/              the engine: delta pull + conflicts + the outbox drain
internal/hotkeys/           RegisterHotKey wrapper + the queue-must-exit law (S29 fix)
internal/capture/           the quick-capture window (Go const page, EN+FA, RTL)
internal/ui/                the JS↔Go bridge: ONE bound Request method + the login
                            surface + the settings sheet (incl. Hotkeys, S28)
internal/tray/              the notification-area icon + its menus
internal/update/            the auto-updater (checksum-verified portable zip)
internal/winshell/          the Windows shell bits (shortcuts, start-with-Windows)
frontend/dist/              THE ISLAND — a checksum-pinned snapshot of the web pages
                            (board, to-do, notes, sparks, spark + the desktop-owned
                            layers) — all generated by scripts/sync-island.mjs.
                            NEVER hand-edit; re-sync instead.
scripts/                    the island sync, the probes (probe-*.mjs), localnode,
                            make-portable, the secrets scan
cmd/acceptance/             the M1 acceptance round-trip (live, env-only credentials)
build/windows/              versioninfo + icon (wails build consumes these)
installer/hibana.nsi        the NSIS installer spec (per-user, leaves-no-residue)
.github/workflows/desktop.yml     the CI: five lanes (build+smokes on windows-latest,
                                  localnode, probe, sync-scenarios, security)
.github/workflows/autorelease.yml every push to main cuts the next patch release
```

## The island pin (the parity contract)

`frontend/dist/web-ref.json` records the sealed web ref this island was synced from —
**`dae2fc6` / `v0.4.1.71`** (the S290 palette Alt-guard re-pin; the same ref is the
sync-contract pin SYNC_REF). CI's `sync-island.mjs --check` FAILS if the island drifts from the pin;
moving the island = bump the pin consts in the script, re-sync, release. Both versions
(desktop semver + web ref) are stamped into the binary:

```bash
wails build -platform windows/amd64 \
  -ldflags "-s -w -X main.Version=<version> -X main.WebRef=dae2fc6"
```

A plain-Go cross-build from Linux works too (the Windows target is cgo-free):

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=<version> -X main.WebRef=dae2fc6" -o hibana.exe .
```

The canonical build host is Windows (or the CI's `windows-latest`) — `wails build`
adds the icon/VERSIONINFO resources and can emit the NSIS installer (`-nsis`).

## Tests

```bash
go vet ./... && GOOS=windows go vet ./...   # vet, both targets
go test -race ./...                          # the whole pure-Go core (runs anywhere)
node scripts/sync-island.mjs --ref dae2fc6 --check   # the island drift gate

# The opt-in batteries (the exact env-gates the CI lanes set):
HIBANA_S13_SCENARIOS=1 HIBANA_S13_SRC=../hibana-source \
  go test -run '^TestS13SyncScenarios$|...' ./internal/sync      # the sync scenarios
HIBANA_S22_PROBE=1 HIBANA_S22_SRC=../hibana-source PLAYWRIGHT_BROWSERS_PATH=/tmp/pw-browsers \
  go test -run '^TestS22NotesProbe$' ./internal/loopback           # a UI probe (Playwright)
```

Every UI probe has its own driver test (`internal/loopback/s*_test.go` — S10 online,
S18 airplane, S19/S21 to-do, S22 notes, S24 sparks, S25 media, S27 capture,
S28 settings) and runs green in the CI probe lane on every push, together with the
`--- SKIP:` grep (decision 108 — a probe that silently skipped its arms never reads
green). The performance budgets live in `TestS29ScaleScenario`
([TESTING.md](docs/desktop/TESTING.md) is the human record).

## Hard rules (the builder's ten commandments)

1. **No secrets in the binary. Ever.**
2. **The cloud stays the single source of truth**; the mirror is a cache + offline workspace.
3. **Don't "fix" the deliberate web-surface exceptions** without owner input.
4. **Keep the seam thin** — one adapter; a new call site means re-run the sync, not a hand-patch.
5. **Origin on every write** — the Go client owns it, the island never knows.
6. **Never mix data dirs** — installed vs portable locks at first launch.
7. **M0 before desktop mutations** — the offline creates depend on the server contract (spec §8.2).
8. **The web suite stays green** through anything shared.
9. **Both versions on every release** — desktop semver + embedded web ref, in lockstep everywhere.
10. **The bridge is an API surface** — one Request method, allow-lists, validated inputs.
