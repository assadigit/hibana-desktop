# The M40 spec — THE IDENTITY CACHING LAW + THE PROJECT-PAGE RESPONSIVE WIDTH (the owner's dd.png report + the owner's in-session clarification)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-22 · Round: M40 ·
Audit: docs/audits/2026-12-22-logo-cache-kanban-width-m40-audit.md (the facts + the proven root cause) ·
Slicing: **S1 the web half (hibana-source, one session — the M34/S1 precedent)** → **S2 the desktop consumption half (hibana-desktop: the re-pin + the Go twins + the v0.1.106-desktop release)** → the records tail. The web-first law owns the order: zero desktop bytes before the web head exists.

## 0. The owner's order (verbatim, both messages + the clarification)

1. "the project's logo is not loaded from cloudflare. project logos and identities must be
   cached. (because they're static)" — the dd.png screenshot: the SportSignal project header
   shows the broken-image glyph + the clipped alt text.
2. "the width of kanban caused a lot of wasted space and unnecessary compacting which caused in
   messy words and not enough space, please fix it so kanban can enjoy from the most of the
   space of user's screen."
3. **The in-session clarification (the width seed's FINAL SHAPE):** "the project page should
   have standard margin and padding, so it is responsive in every monitor size, and bigger
   screens can benefit from their bigger size, so in this case of mine having a 27 inch
   monitor, there is no grey wasted space."

## 1. Goal (plain language)

- **The logo stops breaking and the identity images stop re-downloading.** The desktop's
  proven root cause (a logo set on the web NEVER reaches a desktop's cache — `serveLogoFile`
  has no wire-fill arm) is fixed with the avatar's exact pattern, and every identity image
  (project logo, avatar, idea-folder banner) carries a version stamp so the browser/WebView2
  cache holds each generation forever — one download per change instead of one per render
  (today's avatar sites force a fresh worker→GitHub fetch on EVERY page load).
- **The project page uses the screen.** The page body flows edge-to-edge under the standard
  clamp gutters at every monitor size; on the owner's 27-inch monitor no grey dead band
  remains. Below 1024px nothing changes by construction (`max-inline-size` never bites there),
  so every small-screen pin stays green untouched.

## 2. Scope

**In:** the identity family = the project logo + the user avatar + the spark-folder banner
(byte routes + img sites + desktop wire arms); the project-page width (project.html's shell).

**Out of scope (recorded, not silently dropped):**
- Other pages' shells — dashboard/notes/tasks/… keep their 64rem measure this round; a global
  fluid pass is a separate candidate if the owner wants it after seeing the project page.
- ANY schema change — none owed: the version derives from the existing `logo_path` /
  `avatar_path` / `banner_path` columns (the upload grammar already writes a unique path per
  generation). AGENTS.md §14 rule 4 (owner approval for schema) is not triggered.
- The `sw.js` `/api/*` always-network law — stands unchanged.
- Public cacheability of authed bytes — NEVER (the P1-a-2/S69 law: the shared-cache tier does
  not key on cookies). "Cached because they're static" is delivered as **browser/WebView2
  immutable caching keyed to the version**, not as Cloudflare edge-caching of private bytes.
- The workers' `GITHUB_TOKEN` secret rotation — a CONDITIONAL deploy-ops arm (A5), fired only
  if the live probe proves the web side also broken.

## 3. Decisions

- **D-191 (the owner, 2026-12-22):** the width fix is PAGE-LEVEL. The project page's whole
  `#project-body` (head card, board, archives, detail tabs) flows under the standard clamp
  gutters — not a board-only width grab. For this page it supersedes the S209-era measure call
  ("only the page-owning board is full-bleed"); the standalone `/kanban` and the embedded board
  now share the flush shape, which *improves* the S209 parity intent.
- **D-192 (the agent, the cheap-reversible rule):** the spark-folder banner joins the identity
  family. It is the same-class member with the same desktop wire-arm gap (`serveBannerFile`,
  media_lane.go:258); the arm is the avatar's exact pattern (~15 lines), reversible, and
  prevents the same broken-image bug the owner just hit. Revisit: any owner "no banner" answer
  drops the two banner arms; nothing else moves.
- **D-193 (the agent):** the version recipe is the **basename of the stored path** (not a hash
  of it). The upload grammar (`logo-<ms>-<uuid8><ext>` · `avatar-<ms>-<uuid8><ext>` ·
  `banner-<ms>-<uuid8><ext>`) writes a UNIQUE basename per generation, so it changes exactly
  when the bytes change — the same immutability guarantee the audit's hash recipe gives, with
  pure string ops both render sides share byte-identically (no async `crypto.subtle` in the
  render path, no crypto import in the Go twin), and the `[A-Za-z0-9._-]`-only charset makes
  URL-encoding a no-op on both platforms. **Guard:** a basename outside `[A-Za-z0-9._-]+`
  renders NO `?v` and the route keeps today's 1h law (safe fallback — short cache, never stale).

## 4. The arms

### A0 — The version grammar (one recipe for the family)

- `version(path)` = the substring after the last `/` (the basename, extension included).
- An img site appends `?v=<version>` **iff** the basename matches `[A-Za-z0-9._-]+`; else no
  param (D-193's guard).
- A byte route computes `expected = version(row's current path)` and compares the request's
  `?v`:
  - **match** → `Cache-Control: private, max-age=31536000, immutable` (the bytes at that
    path are immutable by construction — every upload writes a new path).
  - **absent or mismatch** → today's `private, max-age=3600` unchanged (stale pages,
    bookmarks, and post-swap renders self-heal on the next render).

### A1 — The web byte routes (three, one law)

- `GET /api/projects/:id/logo/file` — src/routes/projects/index.ts:1079. The S116
  dead-GitHub-read→404 degradation and the `github_not_configured` guard stay as they are;
  only the Cache-Control line becomes the A0 two-way law.
- `GET /api/settings/avatar/file` — src/routes/settings.ts:233. Same law from
  `user.avatar_path`.
- `GET /api/projects/sparks/folders/:id/banner/file` — src/routes/projects/index.ts:710.
  Same law from `banner_path` (D-192).
- Reuse before creating: ONE shared helper for the version + the two-way Cache-Control if the
  routes' layout permits; three inline copies otherwise — the build session picks the shape
  the fn-shape gate smiles at.

### A2 — The web img sites (version-stamped src, alt/aria bytes untouched)

- src/routes/projects/detail-helpers.ts:707 — the server-rendered logo `<img>` (the TS half
  of the DT-1 twin; `p.logo_path` is in scope).
- public/js/hib-init.js:471 — the avatar site; the `?v=Date.now()` retires; the comment's
  intent ("a fresh upload shows on next load") is PRESERVED (a fresh upload = a new path = a
  new version). The build verifies the user's `avatar_path` is in scope at that site and
  wires it.
- public/js/settings-page.js:614 + 627 — same retirement; `user.avatar_path` already in scope.
- The banner img site(s) — located at build (wherever `banner_path` renders an `<img>`); same
  law.
- The full-site sweep: `rg "logo/file|avatar/file|banner/file"` over src/ + public/ answers
  the complete site list; every site moves or is recorded why not.

### A3 — The web width arm (the one class)

- public/project.html:39 `<main class="shell">` → `<main class="shell shell-flush">`. ZERO
  CSS bytes owed — layout.css:969 already carries `.shell.shell-flush { max-inline-size:
  none }` (the shape board.html proves since 2026-09-06), and the clamp padding
  (`clamp(1.5rem, 3.5vw, 3rem)`) IS the owner's "standard margin and padding".
- `.pd-board-grid` is already a flex equal-share track (projects-bundle.css:13684) — the
  lanes grow into the freed width with zero board bytes.
- Cache-bust law: project.html is in the SW precache SHELL (sw.js:63) → the SW cache-name
  bump + the SHELL re-fetch; hib-init.js + settings-page.js bumps on every carrying page.
  `check-cache-bust` owns the exact carrier list — the gate's answer is the record.

### A4 — The web tests + the ladder

- Re-pointed pins (intent preserved, the M34/s115 precedent — never weakened):
  - src/tests/isolation-fixes.test.ts:195-198 — the logo header pin becomes the three-way
    contract (match → `private, max-age=31536000, immutable`; no-v → 1h; mismatch → 1h).
  - src/tests/avatar.test.ts — the avatar route's header arms, same three-way shape.
  - Any banner-route pin, same.
- New arms: the version-stamped src (the logo `<img>` carries `?v=<basename>`; a swap changes
  the src), the retired `Date.now()` grammar (a grep-pin: no `Date.now()` on any identity
  src), the width geometry (at ≥1024px viewports `#project-body`'s content width ≈ viewport −
  clamp padding, NOT capped at 64rem — a viewport.spec.ts arm; at 360/390/768 the existing
  h-scroll pins stay green UNTOUCHED).
- Any pinned screenshot that legitimately moves re-points with its intent recorded.
- The ladder: `npm run verify` (tsc · eslint · vitest · prod build · portability · fn-shape)
  + `node --check` on touched JS + `check-cache-bust` + `check-i18n-parity` (zero new copy —
  a no-op pass) + the e2e family (FA/RTL **and** EN/LTR, light **and** dark, desktop **and**
  390px; the localnode at the pin, ×2 consecutive where the law demands).

### A5 — The web release + the live arms

- Version → v0.4.1.83 (package.json + the carriers per the cache-bust gate) → deploy dev →
  live probe → deploy prod → live probe (console 0 / page errors 0) → both workers
  `{ok, schema 78}` re-probed ×2 (prod hibana.ir + dev hibana.aliassadi.workers.dev).
- **THE LOGO LIVE PROBE** (blocked on one owner input — see §7): with a real session, the
  logo route answers 200 + the two-way Cache-Control, and the page's `<img>` carries the
  version. If the WEB side is ALSO broken (the bytes exist in hibana-safe but the route
  fails), the workers' stored `GITHUB_TOKEN` secret is the prime suspect → the rotation arm:
  `wrangler secret put` with a live token, re-probe green ×2 (the standing deploy-ops
  approval).
- The web repo's own records per its law (worklog + Changelogs row + the §1 chain + the zip
  ritual if the owner wants the artifact this round).

### B1 — The desktop re-pin (atomic, D-170)

After the web head exists: `node scripts/sync-island.mjs` + the pin move (PIN_REF /
PIN_PACKAGE_VERSION → the new web ref / v0.4.1.83) + the DT-1 twins in desktop.yml — ONE
atomic commit; the island gate `--check` answers the file count (expect 126 — the round adds
zero new island files; the gate's answer is the record).

### B2 — The Go twins (byte-identical per the difftest law)

- internal/localapi/detail_fragment.go:333 — the logoBlock `<img>` gains the same `?v`
  (byte-twin of detail-helpers.ts:707).
- Every Go-rendered avatar/banner site enumerated at build (`rg "avatar/file|banner/file"`
  over internal/) — same stamp; the difftest seam ops re-recorded wherever fragment bytes
  move (the M36 precedent).
- The A0 grammar in Go: basename + the same charset guard — identical semantics, no crypto.

### B3 — The desktop local routes (the wire arms + the law)

- `serveLogoFile` (detail_family.go:769) — **THE WIRE ARM** (the avatar's exact pattern,
  settings.go:833-851): cache miss + online → `mediaFetch("/api/projects/:id/logo/file")`
  → 200 → `PutMediaFile("logo:"+id)` + serve; miss + offline → the honest 404. PLUS the A0
  law on the desktop serve: `?v` matches the local row's `logo_path` basename → serve with
  `private, max-age=31536000, immutable`; mismatch + online → wire refetch + cache overwrite
  + serve under the new version's immutable header; **mismatch + offline → serve the cached
  bytes under today's 1h law WITHOUT the immutable claim** (never stale-pinned; the old logo
  beats the broken glyph). The wire fetch URL carries NO `?v` (a fill wants the current
  bytes; the 1h-private answer is correct for it).
- `serveAvatarFile` (settings.go:~820) — the wire arm already stands; ADD the same
  version-aware serve law (the same four-way semantics).
- `serveBannerFile` (media_lane.go:258, per D-192) — the wire arm + the same law.
- The `GetMediaFile`/`PutMediaFile` cache keys unchanged (`logo:` / `AvatarCacheKey` /
  `banner:`) — a swap overwrites under the same key; the `?v` is the freshness truth, not
  the key.

### B4 — The desktop batteries + probes

- The difftest arms re-recorded where fragment bytes move; difftest_settings_test.go:486/537
  re-pointed to the new route contract.
- The localapi unit arms: the logo route's four-way contract (match-serve ·
  mismatch-online-refetch · mismatch-offline-1h · miss-offline-404) + the avatar/banner
  twins.
- probe-projectdetail re-pointed (the fragment's `?v`); the F-7 atomicity at every lane flip;
  the ×2 consecutive law against the real localnode at the new pin.

### B5 — The release + the records tail

- The v0.1.106-desktop rung through the merge law, verbatim the M39 ladder: the dry-run
  proof → CI ×2 CONSECUTIVE at the pushed head (including the ceremony commit pushed FIRST
  with the live token per §70) → the `--no-ff` merge carrying BOTH versions (desktop
  0.1.106 + island @ the new pin / web v0.4.1.83) → the autorelease's lockstep bump + the
  annotated tag → the tag lane ALL SIX → every digest re-checked → `/releases/latest`
  answers v0.1.106-desktop → both workers re-probed ×2.
- The records tail: RECON §74 + the PROGRESS M40 header/row + the worklog M40 entry + the
  next NEXT-SESSION-PROMPT.

## 5. Done-criteria (the checklist)

- [ ] A0 the recipe + the guard live in one place per side; the three routes answer the
      two-way Cache-Control (unit-pinned).
- [ ] A1 the three web byte routes carry the law; S116 + github_not_configured unchanged.
- [ ] A2 every identity img site version-stamped; zero `Date.now()` identity srcs remain
      (grep-pinned); the alt/aria bytes untouched.
- [ ] A3 project.html's main flush; the sw.js/SHELL re-fetch green through check-cache-bust;
      zero CSS bytes added.
- [ ] A4 the verify ladder GREEN; the re-pointed + new test/e2e arms green ×2; viewport.spec
      + the FA/RTL + dark + 390px family green UNTOUCHED.
- [ ] A5 v0.4.1.83 released; dev + prod deployed + probed; both workers {ok, schema 78} ×2;
      the logo live probe answered (or honestly recorded blocked with the owner input
      named).
- [ ] B1 the re-pin atomic; the island gate --check OK at the new pin; the count recorded.
- [ ] B2 the Go twins byte-identical; the difftest seams re-recorded green.
- [ ] B3 the three desktop routes answer the wire arm + the law (unit-pinned, four-way).
- [ ] B4 the batteries + probes green ×2; F-7 held.
- [ ] B5 v0.1.106-desktop through the merge law; every lane green; digests MATCH;
      /releases/latest answers; the records tail landed (RECON §74 · PROGRESS · worklog ·
      the next prompt).
- [ ] The owner's acceptance restated in the report: the 27-inch monitor shows no grey dead
      band on the project page (the owner's own eyeball after the release).

## 6. Risks + the standing teeth

- **The byte-parity risk** (the fragments move): the difftest law is the net; any drift is a
  red test, not a shipped bug.
- **The carrier risk**: check-cache-bust is the gate; a missed bump is a stale-cache bug
  report waiting (the repo's own history: ~4 of them).
- **The pin risk**: the island gate answers the count; the pin moves only in the atomic
  re-pin (D-170).
- **The desktop min-window fact**: at 1100px flush the five lanes sit ≈196px — above the
  standalone board's own 11rem floor; no new guard owed.
- **The workers-secret class**: the live probe decides; the rotation is reversible and
  recorded as a deploy-ops arm under the standing approval.
- **The standing teeth at every commit** (the standing law): gofmt = the 34 legacy files
  exactly · vet linux + GOOS=windows EXIT=0 · `go test -race ./...` EXIT=0 with the
  '--- SKIP:' grep · the island gate --check at the pin · `node --check` on touched .mjs ·
  the staged-diff secrets scan · the D-165 yaml parse-check on any touched workflow · the
  F-7 atomicity · the ×2 consecutive law · the merge law for the release · the
  release-asset NAME-STABLE law.

## 7. The honest not-verified

- **The live web login stays blocked** until the owner answers ONE of: (a) the current
  password for the test account `aliassadi@live.com` (the audit's block password answers
  401 on both workers), or (b) the owner's own eyeball — "does the SportSignal logo load in
  your plain browser at hibana.ir?" Either answer routes A5's live arms; the DESKTOP root
  cause is proven regardless and needs no permission to fix.
- **The real Windows UI** (D-183) — the CI arms keep pinning the pair; the owner's machine
  takes the release through the auto-updater.
- **The 27-inch acceptance** — the e2e geometry pins prove the ≥1024 flush on the bots; the
  owner's monitor is the final witness.

credentials used, not stored
