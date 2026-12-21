# The M40 audit — THE LOGO/IDENTITY CACHING + THE PROJECT-PAGE RESPONSIVE WIDTH (the owner's dd.png report + the owner's in-session clarification)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-22 · Round: M40 (opened by the owner's bug report + the dd.png screenshot) ·
Repos: hibana-desktop (full-port @ 73dc690, records home) + hibana-source (web @ the pin 6741cc05, read side audited at the pin tree).

## 0. The owner's report, verbatim intent

1. "the project's logo is not loaded from cloudflare. project logos and identities must be
   cached. (because they're static)" — the SportSignal project header shows a broken image.
2. "the width of kanban caused a lot of wasted space and unnecessary compacting which caused
   in messy words and not enough space, please fix it so kanban can enjoy from the most of the
   space of user's screen."
3. **The owner's in-session clarification (2026-12-22, the width seed's FINAL SHAPE — it
   supersedes the "kanban grabs the width" framing of item 2's fix clause):** "the project
   page should have standard margin and padding, so it is responsive in every monitor size,
   and bigger screens can benefit from their bigger size, so in this case of mine having a 27
   inch monitor, there is no grey wasted space." — read: this is NOT a board-targeted width
   grab; the PROJECT PAGE itself adopts the standard responsive shell — normal clamp gutters at
   every monitor size, the whole page body flowing with the viewport, big monitors eating
   their own width. **Acceptance: on a 27-inch monitor NO grey dead band flanks the page
   body.** Every section of #project-body flows (head card, board, archives, detail tabs) —
   no 64rem measure island remains on this page.

## 1. The screenshot evidence (dd.png, VLM-read this session)

- **The logo is BROKEN**: the project header shows the classic broken-image glyph + the
  overflowing alt text "SportSignal logo" (wrapped to two lines, clipped) — the `<img>` fails
  to load; there is no gray placeholder box, just the missing-image icon.
- **The width**: the main content (header card + board card) occupies only ~60% of the window
  (~18% dead margin left of the sidebar-side content, ~17% right, excluding the rail).
- **The compacting symptoms**: column titles wrap character-by-character in vertical slivers
  ("N e w / w i d e / a s", "Pr ob le m s"…); task-card titles collide with their MEDIUM
  PRIORITY banners; dates clip at card edges.
- The toolbar (New sprint · Categories · Labels · Full screen board · Sprints · search ·
  priority filters) + the header card (Save/Archive/Delete, description, "2 of 6 tasks done")
  identify the surface as **project.html's embedded board** (the pd-board), not the standalone
  /kanban page.

## 2. THE LOGO PIPELINE TODAY (facts at the pin 6741cc05)

### 2.1 Storage + serve (the web half)

- Logos live in the **private GitHub repo `assadigit/hibana-safe`** via the Contents API
  (services/github.ts; wrangler: GITHUB_OWNER=assadigit, GITHUB_REPO=hibana-safe). Screenshot
  bytes moved to the KV→R2→GitHub precedence chain (services/shotstore.ts) in S35/S39 —
  **logos, avatars and banners were explicitly left on GitHub-only** (r2.ts header comment).
- Upload (`PUT /api/projects/:id/logo`, index.ts:1045): magic-byte sniff → `gh.pushFile` to
  `project-logos/<project-id>/logo-<Date.now()>-<uuid8>.<ext>` → the row's `logo_path` updates.
  **Every upload writes a UNIQUE path — the bytes at a given path are immutable by
  construction.** (Live listing this session: 5 projects hold logos, 1.8 KB webp … 96.5 KB png.)
- Serve (`GET /api/projects/:id/logo/file`, index.ts:1079): session-authed →
  `getOwnedProject` → `gh.readBinary(logo_path)` **on every cache miss** →
  `Cache-Control: private, max-age=3600` (the P1-a-2/S69 authed-bytes law: never public-cacheable).
- **The serve URL carries no version** (`detail-helpers.ts:707`: `src="/api/projects/${p.id}/logo/file"`).
  After a logo swap the URL is unchanged → the browser may keep serving the OLD bytes up to
  1 h; there is no ETag to revalidate with. The route degrades a dead GitHub read to the
  same 404 as a missing row (S116) → the broken glyph.

### 2.2 The desktop half — the PROVEN root cause of the owner's broken glyph

- `internal/localapi/detail_family.go` `serveLogoFile` (line 769): reads the LOCAL media cache
  (`GetMediaFile("logo:"+projectID)`) → **on a miss: the honest 404 — there is NO wire-fill arm.**
  The only way logo bytes ever enter the desktop cache is an upload made ON that desktop
  (`serveLogoPut` line 737). **A logo set on the web (or another device) is a permanent 404 on
  the desktop — online or offline.**
- The wire seam EXISTS and is wired in production (`main.go:378 localAPI.SetMediaFetcher(client.Media)`),
  and two siblings already use it: **the avatar** (`settings.go:833-850`: cache miss →
  `mediaFetch("/api/settings/avatar/file")` → serve + `PutMediaFile`) and **the screenshots**
  (`media_lane.go serveMediaMiss`: fetch + serve + fill + offline placeholder). **The logo and
  the folder banner (`serveBannerFile`, media_lane.go:258 — same missing arm) are the two
  members of the family that never got the wire arm.**
- The desktop renders the same logo `<img>` server-side (`detail_fragment.go:333` — the Go twin
  of detail-helpers.ts:707, byte-identical by the difftest law), so the desktop UI shows the
  broken glyph exactly as the screenshot.

### 2.3 The "identities must be cached" state — today the caching is self-defeating

- The logo route: 1 h private cache, **no version param** (stale up to 1 h after a swap).
- The avatar sites do the OPPOSITE: `?v=' + Date.now()` at every render (hib-init.js:471,
  settings-page.js:614/627) — **a fresh URL every load, so the browser cache NEVER holds the
  avatar across renders**; every avatar render is a fresh worker→GitHub fetch on the web.
- `sw.js`: `/api/*` is ALWAYS network (the standing law) — no offline identity caching on the
  web side.
- The immutable-by-construction paths (§2.1) make a **version-stamped immutable contract
  available for free**: `?v=<hash-of-stored-path>` changes exactly when the bytes change, so
  `private, max-age=31536000, immutable` is CORRECT for a matching version and no swap can
  ever serve stale bytes. Nothing uses it today.

## 3. THE EMBEDDED-BOARD WIDTH TODAY (facts at the pin)

- `project.html` line 39: `<main class="shell">` → `layout.css:966`
  `.shell { padding: clamp(1.5rem, 3.5vw, 3rem); max-inline-size: 64rem; margin-inline: auto }`
  — **the 1024px reading measure**. The whole server-rendered project body (pd-head →
  pd-board → archives → detail tabs/panels) fills `#project-body` inside that measure.
- The standalone `/kanban` (board.html) is already **full-bleed**:
  `shell shell-flush board-shell` (`max-inline-size: none`, the 2026-09-06 owner order) with
  `repeat(5, minmax(11rem, 1fr))` lanes and the horizontal-scroll belt below the ~1000px floor
  (devboard.css §3.3). The S209 comment records the parity intent — but the embedded board
  kept the reading measure ("only the page-owning board is full-bleed").
- On a 1920px window the 64rem shell leaves ~18%/17% dead margins per side and five lanes
  at ~150px → the character-wrapped titles + card collisions the screenshot shows. The
  owner's new order supersedes the S209 measure call for the board.
- **The standing guards any fix must keep**: `viewport.spec.ts` pins document h-scroll ≤1px on
  the project page at 360/390/768px; the `.pd-board-grid` flex rules (2-up @900px, stack
  @540px); the FA/RTL + dark + 390px e2e family; the desktop min window 1100×720 (five lanes
  must stay visible). A `100vw` breakout hack would breach the h-scroll pin (100vw includes the
  scrollbar) — the safe shape is the one board.html already proves: **a flush main, the whole
  page body flowing under the standard clamp gutters** (the owner's §0.3 order — the clamp
  padding IS the standard margin; below 1024px `max-inline-size` never bites, so every
  small-screen pin is untouched by construction), zero vw games.
- **The clarified shape's load-bearing fact**: `.pd-board-grid` is already a flex equal-share
  track (projects-bundle.css:13684 — `.pd-col { flex: 1 1 0; min-inline-size: 0 }`), so the
  five lanes GROW into whatever width the flush main gives them with ZERO board bytes; the
  27" acceptance needs only the one class on project.html's main.

## 4. Credential + live-probe facts (this session, honestly recorded)

- **The fresh classic token in this session's block answers 401 Bad credentials** (api.github.com
  — user + repo probes) — the FIFTH dead classic in a row (the §70 class; the fine-grained PAT
  is the only live GitHub credential).
- **The fine-grained PAT is ALIVE**: it sees hibana-source, hibana-desktop AND hibana-safe
  (200s), and lists `project-logos/` (5 projects) + `avatars/` (2 users) — the assets-repo read
  path works through it, so it can rotate the workers' `GITHUB_TOKEN` secret if that proves dead.
- **The test account `aliassadi@live.com` answers 401 invalid_credentials on BOTH workers**
  (prod hibana.ir + dev hibana.aliassadi.workers.dev) with the block's password — the live
  web-side logo route cannot be probed until the owner confirms the current password. The
  bytes exist in hibana-safe; if the logo is ALSO broken in a plain browser, the workers'
  stored `GITHUB_TOKEN` secret (set long ago, never re-verified in records) is the prime
  suspect and the rotation is a wrangler secret put with a live token.
- The prod login flow itself is healthy through the CSRF guard (Origin/Referer required on
  POSTs — verified by probe: without → 403, with → the credential check).
- **The continuation session (2026-12-22, the ritual/spec session) carries NO credentials at
  all** — the previous session's tokens are gone with its context (the law: credentials used,
  not stored). The ceremony commit therefore lands locally and waits for a live token per the
  §70 mechanics (a fine-grained PAT through the login-username form only; a classic ghp_* works
  through all forms — the last five classics answered 401, so a fine-grained PAT is the
  recommended ask). Nothing else is blocked: the audit/spec/shaping work is repo-local; the
  push + the live arms ride the owner's next credential drop.

## 5. The desktop surface is the owner's likely witness

The owner just took v0.1.105-desktop via the auto-updater; the desktop serves the project
page through the localnode (the island copy + the Go fragment twin), and its logo route is
the proven-broken one (§2.2). Whether the web browser also shows the broken glyph (the
worker-secret hypothesis, §4) stays UNVERIFIED until the test login unblocks.

## 6. The fix shape this audit recommends (the spec will pin the arms after the owner's answers)

1. **The immutable versioned caching law for the identity family (web)**: every logo/avatar
   img site renders `?v=<short-hash-of-stored-path>`; the byte routes answer
   `private, max-age=31536000, immutable` when the version matches the row's current path hash,
   and keep today's `private, max-age=3600` otherwise (stale pages/bookmarks self-heal on the
   next render). The avatar `Date.now()` sites retire (they defeat caching today).
   *(The spec refines the recipe: the version is the **basename of the stored path** — the
   upload grammar (`logo-<ms>-<uuid8><ext>` / `avatar-…` / `banner-…`, routes/projects/index.ts:1062,
   routes/settings.ts:225, routes/projects/index.ts:696) writes a UNIQUE basename per
   generation, so it carries the same change-exactly-when-the-bytes-change guarantee as the
   hash, with pure string ops both render sides share byte-identically — no async
   `crypto.subtle` in the render path, no crypto import in the Go twin, and the
   `[A-Za-z0-9._-]`-only charset makes URL-encoding a no-op on both platforms.)*
2. **The logo wire-fill arm (desktop)** — the avatar's exact pattern in `serveLogoFile`:
   cache miss → `mediaFetch("/api/projects/:id/logo/file")` → 200 → serve + `PutMediaFile`
   (one wire touch per logo generation; the offline miss keeps the honest 404). The banner is
   the same-class member (the owner's scope call). The desktop's own serves answer the same
   immutable-on-match law so the WebView2 cache holds them.
3. **The project-page responsive width (the owner's clarified shape)**: project.html's main
   goes flush (the `shell-flush` shape board.html proves) and the WHOLE #project-body flows
   under the standard clamp gutters — head card, board, archives, detail tabs alike (the
   owner's §0.3 order; NO measure island remains on the page). The main element is page-static
   markup, so the width arm itself is the one class on project.html:39 + the sw.js/SHELL
   re-fetch the cache-bust ladder owns; the board lanes grow with zero board bytes (§3); both
   renders stay byte-identical per the DT-1 law (the fragments don't move — the class change
   is in the page shell the island syncs at the re-pin); the difftest seam ops re-recorded
   only where regions move.
4. **The release ladder**: web S1 (the verify ladder + the e2e family + the web release +
   both workers re-probed) → desktop S2 (the re-pin ATOMIC per D-170 + the island sync +
   the Go twins + the battery/difftest arms + the release v0.1.106-desktop through the
   merge law) → the records tail (RECON §74+ · PROGRESS · worklog · the next prompt).

## 7. Risks + standing teeth (the round's own list)

- The fragment markup moves (the measure wrapper) → the Go twin mirrors byte-identically +
  the difftest seam ops re-record (the M36 precedent) + the pinned e2e arms re-checked
  (viewport noDocHScroll, s209-kanban-parity, the board geometry family).
- The ?v hash must be byte-identical between TS (`crypto.subtle`) and Go (`crypto/sha256`)
  — pin the exact recipe (UTF-8 path → SHA-256 → first 8 hex chars) in the spec.
- The pin law: the island gate `--check` at the new pin; the count moves only if the web
  round adds files (the CSS class rides existing files — it should not).
- The standing teeth at every commit (gofmt 34 · vet ×2 · race + SKIP grep · island gate ·
  node --check · the secrets scan · the yaml parse · F-7 · ×2 consecutive · the merge law ·
  the release-asset name-stable law).
- The worker-secret rotation (if the web side proves dead) is a deploy-ops arm under the
  standing approval, done with the live fine-grained PAT, verified by the logo route answering
  200 through the real session.

credentials used, not stored
