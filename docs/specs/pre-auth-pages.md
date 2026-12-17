> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — The pre-auth page class (the M26 order part (b): a real design fork; the owner's answer opens the build session)

**Goal.** Decide, and then execute, ONE of the three roads for the register's honest gateway
remainder — the pre-auth page class (login/signup/reset/confirm/recover + their fifteen
endpoint rows) — with the decision recorded as the next decision number, and the chosen
road's build landed in the M27 session. This spec carries all three roads' full plans so the
build session executes the owner's answer directly, without a new ritual.

**The audit:** `docs/audits/2026-12-17-pre-auth-audit.md` (the class's surface map, the
by-design record re-verified, the three roads weighed, the data-arms anchor: the ten ONLINE
rows are the server's own security rituals and can never go Lane B).

## §0 THE OWNER'S QUESTION (answer at the M27 open — this is the fork, in §1's format)

What should the pre-auth page class be?

- **(A) Keep the by-design record** — RECOMMENDED. The two surfaces the user lives in are
  already native (the sign-in card + the recovery card); the four page surfaces are the
  gateway's own job (their arms — captcha, invites, register, reset, verify — are
  server-bound security rituals that stay Lane D regardless); an embed buys only an offline
  SHELL, at the cost of re-walking the 143-class host wave M25d just settled onto exactly
  these pages.
- **(B) The card-linked pair embeds** — signup.html + reset.html (the two links the card
  itself offers) become island documents; their data arms stay gateway; confirm/recover
  stay as today.
- **(C) The full four embed** — adds confirm.html + recover.html for completeness; the
  audit cannot name a user story for them (confirm's real home is the system browser;
  recover has its native card twin).

Reason in one sentence: "pre-auth offline" can only ever mean an offline shell around online
arms, so the honest default is the register's own recorded design.

## §1 ROAD (A) — keep (the recommended close)

1. The D-06-line rule-out refresh: PARITY's rows 1-4 + the fifteen endpoint rows get the M26
   re-verification note (the audit §2's facts re-stated as the rows' own record: the card's
   §6.4 law, the stamping machinery's coverage, the ten ONLINE rows' server-side nature).
2. The RECON §62 sentence + the PROGRESS M27 row's (b) half + the worklog.
3. Done-criteria: the rows' notes refreshed · the standing teeth green · no code, no release
   (nothing moves — the counts stay OFFLINE 173 · ONLINE 44 if (a) shipped in the same
   session, else 172 · 45).

## §2 ROAD (B) — the card-linked pair (signup + reset) as island documents

1. **The island embeds** (the M25c/d ritual shape, `scripts/sync-island.mjs`):
   - `signup.html`: the strip/keep at the SAME pin — the 19 shared sheets → the board-bundle
     insert; the app.js restored-chrome chain KEPT; htmx + idiomorph KEPT (the register +
     reset arms' own transport); `signup-page.js` KEPT (the manifest's new file); the
     captcha's `fetch('/api/auth/captcha')` rides Lane D through the router (the arm stays
     gateway — the S15 law's twin for auth surfaces); the Login.webp art decision recorded
     (bundle vs strip — the island's own art law); the login gate NOT owed (the page is
     pre-auth — the card is the gate's own surface).
   - `reset.html`: the same shape; the two htmx forms' `hx-post` arms stay Lane D verbatim.
2. **The Lane A lanes**: the `SignupMiddleware`/`ResetMiddleware` pair (authinject.go's
   indexMiddleware shape) + laneA.go's dispatch pairs (`/signup` + `/signup.html`,
   `/reset` + `/reset.html`) + loopback.go's islandDocPaths pairs (the alignment-group
   break law if the longer keys force a realign — the M25d gofmt lesson) +
   `TestIslandPathsRedirectBack`'s new pairs.
3. **The 143-class host wave** (the D-170 law — every Windows-lane-dependent amendment lands
   WITH the lane flip, SAME commit): probe-online's i18n-stamping + stageSecurity +
   offline-banner hosts move OFF `/signup.html` (the pages leave the gateway class — the
   honest hosts become the still-gateway `/recover.html` or retire with their class); the
   airplane park moves; the g1-smoke chain's first page moves (with the `?nav=1` marker
   re-verified); the Go test hosts (the normalization hosts, the redirect-passthrough hop
   re-anchored on the still-live `/register` 301, the blocklist query hop) — one recorded
   reason each, the audit §1.3's inventory walked row by row.
4. **The offline honesty**: the pages' shells render offline; the arms' failures render the
   honest states (the captcha's own load-failure note already exists — signup-page.js's
   `captchaBroken` class; reset's forms degrade to their no-JS POST shapes). The probes pin
   both worlds.
5. **The probes**: `probe-preauth.mjs` (the m25d template) — the doc shapes (the strip/keep
   per page), the captcha round-trip ONLINE, the register 400/409 arms, the reset request/
   confirm fragments ONLINE, the OFFLINE shell render (the kill → the doc paints, the arms
   fail honestly), the FA/RTL pass (the pages' own data-i18n keys), the card's links reach
   the island docs — ×2 consecutive + the m27 harness + the lane line (the F-7 atomicity;
   the lane budget re-verified).
6. **The PARITY flips**: rows 2/3 flip ONLINE→OFFLINE-with-gateway-arms (the honest new
   annotation the audit names: the MODE cell reads the bundled-page truth; the endpoint
   rows 329-343's citations gain the probe) + the counts (re-tallied by script — the page
   rows are section-A, the endpoint counts DO NOT MOVE: the register's M25d page-only-flip
   law) + the seed's row mirrors + the M27 note.
7. The release through the merge law + the records tail.

**Done-criteria (B):** the two docs embedded + the island gate --check OK ×2 · the Lane A
pairs + the walk green · the 143-class wave complete (one reason each) · the probe green ×2 ·
PARITY flipped + re-tallied · the standing teeth green at every step · the release verified.

## §3 ROAD (C) — the full four

Road (B) verbatim, plus: `confirm.html` (the verify + resend arms — same shapes) and
`recover.html` (the recover-request arm; the honest note: the native recovery card keeps its
own surface — the page embed is the web-parity twin for in-app navigation). The audit's
recorded verdict rides the row: completion without a named user story. The extra costs: two
more strip/keeps + two more Lane A pairs + the probe's two extra doc arms + the 143-class
hosts' second-order moves.

## §4 Scope — OUT (all roads)

- The ten ONLINE endpoint rows NEVER go Lane B (the data-arms anchor — the audit §3's table).
- The CARD stays native (every road; it is the design, not a fallback).
- Any web-repo change: the pin-vs-main diff is empty (verified this session); roads (B)/(C)
  embed pages at the SAME pin — NO re-pin, no web session, the web-first law not triggered.
- The EXCLUDED rows (admin/clipper/owner-tools) stay excluded (D-08's blocklist).

## §5 The decision record

The owner's answer at the M27 open lands as the next decision number — D-171 if it precedes
(a)'s prefs question, D-172 if not — with the road's reason in one sentence, the options
considered, and the revisit trigger (a future owner ask for in-app pre-auth consistency).
