# Worklog — the full Hibana desktop port

> **This worklog starts at the repo split.** This repository
> (`assadigit/hibana-desktop`) was seeded from `assadigit/hibana-kanban@95b66d6`
> on 2026-12-04 (the split procedure is `HIBANA-DESKTOP-SPEC.md` §12, session
> S01). The full history of the Kanban-only app — sessions S211–S280, the M1+M2
> milestones, every dogfood round — lives in hibana-kanban's worklog:
> https://github.com/assadigit/hibana-kanban/blob/main/worklog.md
>
> The port is delivered in 30 sessions (`HIBANA-DESKTOP-SPEC.md` §15A). The
> session ledger and verification record live in
> `docs/desktop/PROGRESS.md`. Entries below are the full-port sessions
> (S01…S30), newest first.

## Session S01 — baseline + the repo split (2026-12-04)

The split procedure is `HIBANA-DESKTOP-SPEC.md` §12, executed end to end.

**The baseline (both repos, before any split step):** desktop (then still
`assadigit/hibana-desktop`, main `453bbf9` = v0.1.63): `go vet ./internal/...`
+ `GOOS=windows go vet ./...` + `go test ./internal/...` all PASS; the island
checksum gate OK (58 files @ pin 53315f85 / v0.4.1.65); the island pinned-ref
gate OK (a fresh sync from hibana-source@53315f85 reproduces the committed
checksums); all 15 island probes PASS (login, logout, newproject, refresh,
soundfx, completefacts, update, settings, uiredesign, focus, view, sprint,
sprintdeadline, labels, harddelete). Source (main `70ec552b`): `bun run verify`
PASS (tsc + eslint + vitest + build + portability + fn-shapes +
import-boundaries), the six CI fast gates (escape-lint, bundle-size,
precache-size, cache-bust, css-bundles, i18n-parity) PASS, smoke PASS; the
e2e + Lighthouse lanes green on CI at the last code head `de0cd367` (the
delta to `70ec552b` is docs-only, verified by commit stat).

**The split (§12 steps 1–8):**
1. Freeze — kanban main green at `453bbf9` (v0.1.63).
2. `f6306b3` points the updater + the GitHub-access token store at
   `assadigit/hibana-kanban`; the autorelease lane published
   **v0.1.64-desktop** (installer + portable zip + checksums).
3. The repo was renamed to **`assadigit/hibana-kanban`** (GitHub API PATCH;
   history, releases, tags, secrets carried over); `96a6d18` repointed
   `GH_REPO`, the Go doc comments, the probe fixtures, added the README
   archive banner, and removed the three HIBANA-DESKTOP-* root files.
   That push red the CI pinned-ref gate — the `sync-island.mjs` comment
   repoint sat inside the emitted `DESKTOP_UPDATE_JS` template literal, so
   the fresh sync no longer reproduced the committed island bytes (the
   v0.1.65-desktop tag was cut but its build failed → no release exists for
   it). `0aedf8e` reverted that one file; the lane published
   **v0.1.66-desktop** — the final Kanban release, all green.
4. The new **`assadigit/hibana-desktop`** was created (public) and seeded
   from `hibana-kanban@95b66d6` (single commit `b74e60d`, tagged
   `v0.1.66-desktop`): the updater + GH_REPO + probe fixtures + doc comments
   watch this repo; worklog.md resets with a header pointing at the origin;
   the spec pack (SPEC + START-PROMPT + END-SESSION-PROMPT) sits at the root;
   the spec also landed in `hibana-source/docs/desktop/` (`8dabca06`).
5. `RELEASE_PAT` + `HIBANA_SOURCE_TOKEN` were set on the new repo via the
   REST API (the session's classic PAT, repo+workflow scopes) — no owner
   step was needed.
6. Updater continuity verified by API: `releases/latest` on both repos
   returns v0.1.66-desktop with all three assets (the exact URL pattern
   internal/update polls; its logic is unit-tested against a fake server).
   The full update-path test (a real exe self-update) is S11's Windows-lane
   check — NOT VERIFIED here (no Windows host).
7. CI green on every head that matters: kanban main (desktop + autorelease
   workflows), the new repo's seed push (desktop build green, autorelease
   guard-2 green, the tag lane published the seed release v0.1.66-desktop
   after a delete + re-push of the identical tag object — the first
   content push does not fire the tag event for a second ref).
8. Branch **`full-port`** created from the seed; `desktop.yml` now triggers
   the build+test lane on `full-port` pushes too (the release lane stays
   tag-driven only).

**Honest limits:** the Windows runtime itself (installer run, WebView2 boot,
the auto-update swap) is proven only by the green Windows CI lanes building
exe + installer + portable zip on both repos — no Windows host exists in
this sandbox. The seed's release notes carry the annotated tag's message
verbatim (the existing lane mechanism).

**Next (S02):** Recon A → `docs/desktop/RECON.md` §1–6 per the spec row.
