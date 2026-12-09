# Hibana desktop — the security record (SECURITY.md)

The §13 deliverable (spec: "Write `docs/desktop/SECURITY.md` (threat list,
what is and is not protected, how to rotate the GitHub token)"), written at
S29 as the backbone of the hardening session's **security review of the
whole full-port diff against Sections 4 and 13** (spec §15A row S29). Every
§13 item below is ticked with its enforcing mechanism or explained with its
recorded exception. The review covered `main...full-port` at `fe1d7b0` (the
whole port, R1→now — not just the latest session).

## The battery (what S29 ran, what it will keep running)

| Check | Where | S29 verdict |
|---|---|---|
| `govulncheck ./...` | the CI `security` lane (pinned `v1.10.0`) | 4 findings (2× golang.org/x/net 0.56, 2× Go 1.27.2 stdlib) — **all fixed in-session** (x/net → 0.62.0, toolchain → 1.27.4); re-run: **no findings** |
| `npm audit` (the island's package.json at the pin, lock generated on the fly — READ-ONLY, never fixed from here) | the CI `security` lane | **0 production vulnerabilities** at cae1f1f6 (the 15 dev-tooling findings — vite/vitest/undici/brace-expansion — are hibana-source's own build-time tooling; the same command the source's own green CI gate runs) |
| The secrets scan (the whole diff vs main + the tracked worktree) | `scripts/secrets-scan.mjs`, the CI `security` lane | **0 findings** (the ghp_/github_pat_/cfut_/hcw_/hcr_ families, the Telegram bot shape, the gitleaks classics; the explicit in-file allowlist carries the named test-fixture shapes only) |
| `go vet` linux + `GOOS=windows`, `go test -race ./...` | every CI push | green at the review head |
| The S28 settings probe + every lane | every CI push | green |

## §13 item by item

- **Session at rest** — **Done.** `session.bin` is DPAPI-wrapped on Windows
  (`internal/dpapi`, S29: the `dpapi1:` container + the legacy-plaintext
  re-wrap migration, the windows-lane test `TestRealDPAPISessionFile`).
  Never exposed to JS: the token lives in Go (`internal/auth`); the island
  receives only the identity (`AuthState`) and the login card never sees
  the cookie. Sign-out wipes the cookie, the session file, the ETag cache
  and the account-scoped mirror rows (the `bindings.go` logout round,
  pinned by tests). The Linux dev/test builds keep the 0600 plaintext file —
  the honest stub (recorded, never a claim).
- **GitHub token** — **Done.** DPAPI-wrapped at rest (S29, same seam),
  shape-validated on save and on load, only the masked hint
  (`ghp_…ABCD`) crosses to the UI, never logged. **To rotate:** open
  Settings → GitHub access → Remove (clears the file), then save the new
  token. A leaked token should also be revoked at GitHub (Fine-grained
  tokens → revoke; the token only ever holds read access to the update
  repo). The file is `github-token` in the data dir; removing it by hand is
  always safe (the app falls back to the anonymous update round).
- **Gateway** — **Done.** Not an open proxy *by construction*: the proxy
  and the api client are built from ONE configured base URL (default
  `https://hibana.ir`); requests contribute only path + query — a foreign
  host is not expressible (`proxy.go`/`client.go`). `Host`, `Cookie` and
  `Authorization` from the web view are stripped (the proxy builds its own
  header set; the Go-held cookie is the only credential on the wire, and it
  never crosses into the view). Upstream `Set-Cookie` is captured into the
  Go jar and never reaches the WebView (pinned by
  `TestSetCookieCapturedAndRemoved` + the live S08 finding that WebView2
  does not process Set-Cookie from WebResourceRequested responses anyway —
  two independent walls). Header-injection and path-traversal attempts are
  the blocklist's normalized-path territory (`TestBlocklistAllSpellings`:
  16 spellings — single/double-encoded, dot segments, traversal, trailing
  slashes, encoded slashes, the `/admin*` + `/api/admin/*` + clipper
  families, query riders). Request size caps: `TestOversizedBodyRefused`.
  Redirects are delivered, not followed (`TestRedirectDeliveredNotFollowed`);
  a cross-host `Location` rides the external-links law (the system browser,
  `TestExtOpenSameHostRefused` pins the same-host refusal).
- **Router** — **Done.** Same-origin only; zero `Access-Control-Allow-*`
  headers anywhere in the tree (grep-verified). Lane B validates exactly
  like the server — the differential batteries' whole contract (the 400-arms
  proved byte-identical against the real server, S15–S25). No endpoint on
  any network interface: Lane B answers only inside the process; the F1
  loopback binds `127.0.0.1` with a per-launch random token
  (`TestTokenRequiredPlain404`, `TestTokenUniquePerLaunch`,
  `TestWrongTokenAlso404`) — a wrong token reads as a plain 404 (no oracle).
- **Local data** — **Done.** The mirror lives in `%LOCALAPPDATA%\hibana\`
  (RECON §2's recorded repo-wins location). The outbox never stores
  credentials. Logs: see the audit below.
- **Updates** — **Done.** Checksums.txt (sha256) verified for the zip AND
  for the exe entry inside the archive; refuse on mismatch; the release-page
  fallback stands (`internal/update`, pinned by its tests). The optional
  GitHub token rides `Authorization` on the check/fetch/download calls only.
- **Dependencies** — **Done.** `govulncheck` + `npm audit` (at the island
  pin) + the secrets scan run in the CI `security` lane on every push; Go
  versions pinned by `go.mod` (toolchain go1.27.4); the island is
  checksum-pinned (`sync-island.mjs --check`, 75 files). No new network
  destinations: the app talks to the configured Hibana base, the GitHub
  release/download endpoints, and the media origin the server itself names
  (the same destinations the Kanban app already used).
- **Hotkeys** — **Done.** `RegisterHotKey`/`UnregisterHotKey` are the only
  keyboard APIs in the tree (grep-verified: no `SetWindowsHookEx`, no
  global hooks). The capture window never touches the clipboard
  (grep-verified: no clipboard API calls anywhere — pasting rides the
  WebView's own user-triggered paste).

## The log-redaction audit (§13's "IDs and counts only" law)

The walk at S29 (`fe1d7b0`), over every logging site in the tree:

- **The architecture is the control: zero logging in the data layer.**
  `internal/{store,sync,router,gateway,loopback,localapi,api,update,auth,
  capture,hotkeys}` contain **no** log statements at all — errors are
  returned, never logged; the engine's values never reach a logger. All 80
  logging sites live in the shell (`main.go`, `internal/ui`, `internal/tray`)
  and log only: error values, counts (rows pulled, done/held/dead), paths
  (the loopback address, the update target file), preferences (theme,
  tray, the hotkey combos — settings, not secrets), and the boot sequence.
- **No cookies, tokens, passwords, or note/task bodies** in any log line
  (grep-verified over every site; the two audit-flagged shapes below are
  the only borderline classes, both accepted consciously):
  1. The account email appears in three shell lines (`signed in as %s`,
     `session restored (%s)`, `signed out (%s)`) — the app's own identity
     display, in a local-only log file inside the user's own profile. Not
     a credential; the same identity rides the login card.
  2. The bridge line `hibana bridge: %s %s → %d` logs method + path +
     status **for failed calls only** — a search term can ride a path
     (`/api/vault/notes?q=…`); bodies never do. Local-only log.
- **The DPAPI re-wrap migration is silent by design** (the at-rest state —
  the `dpapi1:` container prefix — is directly observable in the file; the
  data layer never logs, and this migration lives in the data layer's law).
- **The CI evidence artifacts** (the smokes' logs/screenshots) carry only
  the fixture identity (`bench@local.test` / `localnode-fixture-password`,
  decision 14's fixed fixture-only pair — public-by-design test material)
  and the app log above; no real user data exists on the CI runners.

## The threat list (what this app faces, what it does about it)

| Threat | The wall |
|---|---|
| A malicious page reaches the loopback origin | The per-launch random path token; wrong tokens read as plain 404s |
| The web view exfiltrates the session cookie | The cookie never enters the view (Go-held; `Set-Cookie` from upstream is captured, and WebView2 ignores injected ones anyway) |
| A compromised upstream admin page | The blocklist (every spelling, encoded variants) answers the bundled page — admin never loads in the desktop |
| The update download is tampered with | sha256 checksums for the zip + the inner exe; refuse on mismatch; the release-page fallback |
| Local disk theft (laptop lost) | DPAPI on both secrets (the mirror itself is not encrypted — S17's recorded decision: user content, not credentials, and spec'd so) |
| A token leaks into the repo | The secrets scan on every push (both the diff and the tree) + the §7 scan-before-commit law in AGENTS.md |
| Supply-chain (a dependency CVE) | govulncheck + npm audit on every push, pinned toolchain + checksum-pinned island |
| A hostile installer/update mirror | The updater only talks to `api.github.com` / `github.com` for `assadigit/hibana-desktop` releases, over TLS, with checksum verification |

## What is NOT protected (recorded honestly)

- The mirror SQLite file and the media cache are **not encrypted at rest**
  (spec §13/S17: user content in the user's own profile — DPAPI was asked
  only for the two secrets; a change here is a spec change, not a bug).
- The Linux dev/test builds store both secrets as 0600 plaintext (no DPAPI
  off-Windows — the honest stub; production ships Windows-only).
- The portable (`.\\data\\`) mode on a shared drive carries the DPAPI
  current-user caveat documented in the packaging plan §8.
- `HIBANA_BASE_URL` (and the HIBANA_SMOKE family) are CI-only env hooks —
  if a user ever set the base URL env var, the app would talk to their
  server instead of hibana.ir (recorded since S07; it never has a shipped
  default).
