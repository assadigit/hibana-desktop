> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — Decision 133's notifications page (the last section-A gateway page, the owner's four-part order part D)

**Written:** 2026-12-16, session M25d (the owner's four-part order part D — the LAST surface of
the order; the M22b/M25c page-half pattern is the round's template). **Read at:** hibana-desktop
full-port `6add4ed` (the M25c records tail; main = the release `b68c759` + the tag
`v0.1.99-desktop`) + hibana-source main `6fede563` (docs-only above the island pin `7f6e8fe3` =
v0.4.1.78, verified: `git diff 7f6e8fe3 HEAD -- public/notifications.html
public/js/notifications-page.js public/css/notifications.css src/routes/notifications.ts` is
EMPTY — the page's bytes are identical at the pin and at main's tip, so NO re-pin and NO web
release is owed). **Question:** what does taking the register's LAST section-A gateway page —
row 21, "the thin still-gateway page" that since M25c also carries every 143-class probe host —
offline actually require, and where do the five probe-online stages go when their host leaves
the gateway class?

The answer in one line: **the page is the lightest embed the island has ever taken — its whole
data story is ALREADY OWNED (the htmx fragment arm at M14 over the mirror, the JSON + ?counts=1
arms at the chrome cache since S15, and the route is read-only: ZERO write arms exist at the pin
— so the round owes ZERO localapi code, ZERO migrations, and ZERO batteries), leaving exactly
four owned deliverables: (1) the island embed (the M6 tasks-shape strip/keep — the same 19
shared sheets + the same six script strips; htmx KEPT; alpine STRIPPED [zero x-data, verified];
the page's own controller + the restored chrome chain kept), (2) the Lane A lane + the loopback
pair, (3) the 143-class amendment wave — the honest one — the notifications page is the host for
FIVE probe-online stages + the S18 airplane park + the g1-smoke chain's first page + four Go
test hosts, and every one of them moves to the still-gateway auth pages (login/signup/reset/
confirm — the gateway class's own remainder) or retires with one recorded reason each, and
(4) the probe (probe-notificationspage.mjs, the m22b template) + the PARITY page-row flip +
the release through the merge law.**

## §1 The page's own surface map at the pin 7f6e8fe3

`public/notifications.html` (70 lines) is a static htmx shell — the thinnest page class the
island has embedded (the tasks.html/archive.html M6 shape). The map, line by line:

| # | Surface (the pin's own lines) | What it does | Class |
|---|---|---|---|
| 1 | The 19 shared stylesheet links (`notifications.html:10-28`) — variables → rtl, `notifications.css?v=12` sheet 12 | the app's shared cascade | the S19 sadhana shape: strip all 19, insert the ONE `/css/board-bundle.css?v=4` |
| 2 | `vendor/htmx.min.js` (line 30) | `#notif-body`'s `hx-get="/api/notifications" hx-trigger="load" hx-swap="innerHTML" hx-indicator="#notif-loading"` — the page's OWN transport | KEPT (the S24 sparks class; the M14 fragment arm answers it) |
| 3 | `vendor/idiomorph-ext.min.js` (line 31) | the morph swap extension | STRIPPED — zero `hx-morph` attributes on the page (verified by grep at the pin) |
| 4 | `js/boot.js?v=7` (line 32) | the web pre-paint boot | STRIPPED (desktop-theme.js + the shim own the pre-paint) |
| 5 | `vendor/alpine.min.js` (line 33) | Alpine | STRIPPED — zero `x-data` on the page (verified by grep at the pin; the M6/M17b/M22b zero-x-data class) |
| 6 | `js/queue.js?v=3` + `js/app.js?v=222` + `js/touch-drag.js?v=2` (lines 34-37) | the web shell chrome | KEPT — the M9 restored chrome chain (app.js's 4 recorded seams; queue verbatim) |
| 7 | `js/hib-init.js?v=13` (line 36) | the web chrome wiring (the rail mount + the badge poll) | STRIPPED — desktop-nav.js re-owns the rail; the badge rides the cached chrome (the M9 law) |
| 8 | `js/i18n-en.js?v=119` + `js/i18n.js?v=172` (lines 38-39) | the i18n pair | KEPT (the page's own `data-i18n` keys + notifications-page.js's `hibanaI18n` consumer) |
| 9 | `js/nav.js?v=45` + `js/command-palette.js?v=20` + `js/zen-mode.js?v=1` + `js/micro-interactions.js?v=1` + `js/go-to.js?v=4` (lines 40-45) | the restored chrome | KEPT (the M9 keep-set) |
| 10 | `js/mobile-nav.js?v=17` (line 42) | the mobile nav | STRIPPED (N/A by platform — D-07) |
| 11 | `js/install-prompt.js?v=1` (line 46) | the PWA banner | STRIPPED (the desktop is not a PWA) |
| 12 | `#notif-body` (line 61) with the skeleton | the data mount — htmx swaps the M14-owned fragment into it | the page's ONE data surface |
| 13 | `#notif-summary` (line 59, `hidden`) | the S191 filter chips — built by the page's own JS from the DOM (counts read from the landed groups; NO second fetch) | the page's own controller |
| 14 | `js/notifications-page.js?v=2` (line 69, body-tail) | the page's own controller: `__hibanaPage('notifications')` — builds the chips, `applyFilter` + the hash deep-links (`#urgent/#warning/#info`), the `htmx:afterSwap` rebuild, the no-htmx fallback poll, the `hibana:i18n` re-localize | KEPT — the manifest gains exactly ONE file (v2, verbatim) |
| 15 | The `data-i18n` keys | `a11y.skipToMain`, `notif.title`, `notif.subtitle`, `notif.filterHint`, `notif.filterAll`, `notif.urgent`, `notif.warning`, `notif.info` | all in i18n-en.js/i18n-fa.js (the i18n trio rides the island manifest already) |

The page has NO D-08 subject (no `#owner-tools`, no `#settings-clipper`, no `[data-admin-link]`
in its own markup — verified by grep at the pin; the rail's own admin row is desktop-nav.js's
role-gated branch, already the M9 law on every island page) and NO body-tail beyond the
controller. `<body>` appears exactly once (line 48 — no comment-swallow bug here, unlike
settings.html's own P0 find at M25c) and the main mount is `<main class="shell" id="main"
tabindex="-1">` (line 53 — the tasks.html twin, the same back-link anchor).

## §2 The data verdict — everything is already owned

The page's whole wire surface is ONE route, `GET /api/notifications`
(`src/routes/notifications.ts:38`), with three arms — and ALL THREE are owned:

| Arm | Who owns it | Since | The row in the register |
|---|---|---|---|
| `?counts=1` — the badge's `{count,urgent,warning,info}` | the chrome cache (the QUARTET's notifications entry — captured on login + every round, served verbatim offline) | S15 | row 267's family, OFFLINE |
| the JSON arm — `{count, notifications}` | the chrome cache (the last-known list, byte-equal + the validator) | S15 | row 419, OFFLINE |
| the HTMX fragment arm — `notifListHtml` (the page's own body) | `localapi · notifications-fragment` — the six aggregate queries verbatim over the mirror, the S24 fall-through law (a cold mirror declines to the chrome lane) | M14 (`internal/localapi/notifications_fragment.go` + `TestM14DifferentialNotificationsFragment`, riding the sync-scenarios lane since M14) | row 419's M14 amendment, OFFLINE |

The six aggregate queries' mirror coverage (notifications.ts:48-99 at the pin), re-verified
against the ninth pull scope: `tasks JOIN projects` (client tasks — mirrored M13/M14, the
overdue-task arm) · `sadhana_tasks` (the S19 mirror, the overdue-sadhana arm) · `projects`
type=client (the overdue-project + upcoming-deadline arms) · `projects` status=spark (the
unreviewed-spark arm) · `projects` status IN (developing, operational) (the stale-project arm)
— every table and every column (`due_date`, `done`, `deleted_at`, `archived_state`,
`created_at`, `updated_at`, `type`, `status`) is mirror-carried. The day boundaries ride
`todayIn(user.timezone)` — the me-cache's tz, the M14 harness's own pattern.

**The mutation map: ZERO write arms.** The route registers exactly one `app.get` and no writes
anywhere in the file (verified by reading notifications.ts end to end at the pin) — decision
133's own M6-era verification ("the web app has NO mark-read/mute write arms... nothing to
port, nothing invented") still holds at v0.4.1.78. No mark-read, no mute, no per-notification
state: the feed is derived view over existing columns by the route's own design. So the round
owes NO outbox op kinds, NO media-queue kinds, NO migration, NO S14 scenario bump, NO battery.

## §3 The 143-class host map — the round's real work

The register's own watch-out (b) is the round's own inventory: the notifications page is the
probe-online host for FIVE stages (since the M25c amendments), plus the S18 airplane park, plus
the g1-smoke chain's first page, plus four Go test hosts. When the page leaves the gateway
class (its loopback answer becomes the island-handoff 302 → `wails.localhost`, which the S10
harness cannot resolve — the M25c CI catch's own class), every one of these needs a recorded
move or a recorded retirement. The honest map, subject by subject:

| # | The host usage today | The subject it asserts | The M25d call |
|---|---|---|---|
| 1 | `stageSignIn` — goto `/notifications.html` unauth → the page's own boot guard 401s → the `/login.html?next=` bounce → the card → the LIVE login → the landing asserts `#notif-body` | the boot-guard bounce + the card + the live login round-trip | the host moves to `/login.html` DIRECT (the §6.4 third trigger — a direct navigation to the web's login page serves the card; router.go:469-472). The card + the signup/reset links + the live `POST /__signin` arms keep their teeth verbatim. The BOOT-GUARD BOUNCE arm RETIRES — its subject class (an authed gateway page's own 401 bounce) dies with the page: after this round the gateway class is the pre-auth pages only (login/signup/reset/confirm + the 404 + the blocked + the offline), and every island page's unauthed boot rides the island's OWN login gate (every embed's law since M11). The LANDING assert moves to the fetch-level proof from the card page's own context (a fresh `GET /api/auth/me` answers 200 + the fixture's user — the authed round-trip through the real gateway), with the page-side render the M25d probe's own login arm |
| 2 | the palette search arm (`rp` on `/notifications.html`) — Ctrl+K + `Localnode` + the hits | the palette chrome + the `/api/search` Lane D arm on a real authed page | MOVES to the M25d probe — the island notifications page carries the FULL restored chrome chain (command-palette.js is in the manifest), so the probe asserts the palette on the island page itself (open + search + hits through the router, online). probe-online has no palette-carrying host left (the auth pages load no command-palette.js — verified at the pin) |
| 3 | the rail arms — `[data-nav]` links + the To-do rail CLICK (the G2 handoff 302) + the brand CLICK (the G2 handoff) on a gateway page's own rail | the rail renders through the gateway + the loopback islandDocPaths handoff answers rail-click navigations | RETIRES from probe-online, one recorded reason: NO gateway page carries the rail anymore (the rail is island chrome — desktop-nav.js mounts the chrome-cache partial on every island page). The loopback's islandDocPaths handoff itself stays pinned by `TestIslandPathsRedirectBack` (the Go walk — which this round EXTENDS with the `/notifications` pair, the walk's own law). The island-side rail (the notifications page's own render through the chrome cache) becomes an M25d probe check |
| 4 | the create-write arm (`rc` on `/notifications.html`) — `POST /api/projects` from a real page context + the `GET /api/projects/:id` readback | a gateway-context ONLINE write through Lane C to the real server | the host moves to the CARD page's post-login context (`/login.html` — the router's own page at the loopback origin; the jar carries the authed cookie; the fetch rides the same lanes). The assert keeps its teeth verbatim (201 + `{ok,id}` + the readback title) |
| 5 | the notifications feed arm (`notif` on `/notifications.html`) — `#notif-body` + the groups/empty + the filter-chip click | the page's own render through the gateway | RETIRES — the stageSettings M25c precedent: the page's whole story (the doc shape + the feed + the chips + the deep-links + the offline reload + the FA pass) becomes `probe-notificationspage.mjs`'s own checklist through the REAL asset chain |
| 6 | the i18n serve-time stamping host (`i18` on `/notifications.html`) — the `<html lang dir>` pair + `window.__hibanaBanner` armed | the gateway's stampHTML on a proxied page | the host moves to `/signup.html` (a still-proxied gateway page; stampHTML injects the tag pair + the boot seeds + the banner machinery into EVERY 200 text/html proxied response — gateway/pages.go's stampHTML, verified). One recorded reason |
| 7 | `stageSecurity` host (`p` on `/notifications.html`) — the blocklist fetches from a page context + the token gate + the `__extopen` refusals + the interceptor clicks | the proxied-context security subjects | the host moves to `/signup.html` (the same proxied-context class). The blocklist goto-arms and the token-gate arm are host-independent and stay verbatim. One recorded reason |
| 8 | `stageOffline` park (`p` on `/notifications.html`) — kill the server → the page's own fetch 503s → the offline banner shows + the offline rail-click arm | the offline banner on a LOADED gateway page + the offline island handoff | the park moves to `/signup.html` (the banner machinery is injected there too). The OFFLINE RAIL-CLICK arm RETIRES with the rail (row 3's twin). The offline WALK's notifications row LEAVES (its loopback answer becomes the island handoff 302, never the offline page — the M22b project-row precedent). One recorded reason each |
| 9 | `stageDeadSession` host (cache-busted `/notifications.html?_dead=…`) — dead cookie → the upstream 302 → the card → the re-sign-in → the `#notif-body` landing | the mid-session 401 → the card → the recovery | the host moves to `/login.html` direct: the sessions delete → the cache-busted goto → the card (the router serves it at `/login.html` regardless of auth state) → the LIVE re-sign-in → the fetch-level authed proof (row 1's twin). The "upstream 302 → the card" arm RETIRES — the gateway no longer proxies any auth-required page, so the 302-trigger shape is gone with the class (the island pages' 401 recovery is the island login gate — the M25d probe's story). One recorded reason |
| 10 | `probe-airplane.mjs`'s gateway park (line 197 — `/notifications.html` loaded alive, then the kill) | the offline banner on a loaded gateway page during the airplane round | the park moves to `/signup.html` (the S18 lane's own host class — the same shape as rows 6-9) |
| 11 | `g1-smoke.mjs` — the chain's FIRST page (`HIBANA_SMOKE_NAV=/notifications.html` + the fake upstream's marker page + the driver's scenario host) + the redirect hop (`location.assign('/notifications')` → the fake's 301) | the Windows G1+F1 smoke: the real exe's chain + the API scenarios through the loopback | the chain's first page moves to `/signup.html` (a still-gateway page the fake upstream serves with the driver) + the redirect hop moves to `/register` (the web's OWN still-live 301 pair: app.ts 301s `/register` → `/signup` — the honest equivalent of the retired `/notifications` fixture hop; the fake's arm mirrors the real web's own redirect). The marker walk + the landing asserts adjust together. One recorded reason |
| 12 | `loopback_test.go` — the TOKEN ARM (`TestToken...`'s representative token'd page = `/notifications.html`) | the token'd page serves through the proxy | the host moves to `/reset.html` (a still-Lane D page) |
| 13 | `loopback_test.go` — `TestNavigationNormalizationToTokenPath` + `TestNormalizationRequiresAuthorization` (hosts on `/notifications.html?id=g1` / `/notifications.html`) | the navigation normalization + the tokenless 404 | the hosts move to `/signup.html` (the query `?id=g1` rides the same) |
| 14 | `loopback_test.go` — `TestFivePagesThroughTheRealServer`'s redirect-passthrough hop (extensionless `/notifications` → the fixture's 302 → `/reset.html`) | the upstream redirect passthrough on a still-Lane D path | the host path moves to `/register` (the web's own 301 shape — the fixture + the assert move together, the M16/M18/M25c precedent), landing on `/signup.html`. The plainPages fixture's dead `/notifications.html` + `/notifications` arms retire-with-comment (the M16 `/timeline` style: "no desktop test reaches it") |
| 15 | `router_test.go` — the Lane D pages walk (`[notifications, signup, reset]` × 3 upstream hits) | the pages proxy through Lane D | the notifications row LEAVES the walk (its loopback answer is the island handoff) — the walk becomes `[signup, reset]` × 2 hits |
| 16 | `router_test.go` — the redirect test (`client.Get(lb.URL + "/notifications")` → the 301) | the redirect-passthrough twin | the host path moves to `/register` (row 14's twin; the fixture + the assert move together) |
| 17 | `blocklist_test.go` — the query-preservation hop (`/notifications.html?id=g1&x=2`) | the blocklist redirect keeps the query | the host moves to `/signup.html?id=g1&x=2` |
| 18 | `TestIslandPathsRedirectBack` — the Go walk over islandDocPaths | every island doc route hands back to wails.localhost | the walk GAINS the `/notifications` + `/notifications.html` pair (the walk mirrors laneA.go's dispatch — the every-round law) |

The still-gateway host inventory after this round (the honest remainder of the gateway
class, all pre-auth or error surfaces): `/login.html` (the router's card), `/signup.html`,
`/reset.html`, `/confirm.html`, the 404, the blocked pages, the offline page. Every one of
the moves above lands on that inventory — no invented surfaces, no weakened asserts.

## §4 The verdict — the round's shape under the recorded laws

**A PAGE-ONLY round, one session, the M22b/M25c page-half shape.** The M25b/M25c two-session
splitting does NOT apply — its data half (the localapi arms + the battery + the F-7 lane line)
landed at M14/S15 under the Tier-3 clients round; this round owes the page half only: the
embed + the Lane A lane + the probe (+ its lane line, the F-7 atomicity) + the 143-class
amendment wave + the PARITY page-row flip + the release through the merge law (the autorelease
bumps the patch: v0.1.99 → v0.1.100) + the records tail. The standing template laws hold:
the S19 sadhana sheet discipline (a web-side sheet bump makes the strips miss and the sync
fails loudly), the M22b script law (the page's OWN transports kept verbatim), the ×2
consecutive law for the probe against the real localnode at the pin, the D-165 parse-check
before the workflow push, the S14 lesson is NOT triggered (no migration → no store_v5 ladder
amendment → no S14 scenario bump — the M25b lesson's converse), and the secrets scan at
every commit.

**The two audit finds, honestly recorded:**

1. **THE 143-CLASS HOST WAVE IS THE ROUND'S OWN REAL WORK** — not the embed. The embed is the
M6 tasks-shape copy (the same strip list byte-for-byte, the same `<main>` anchor, the same
gate insert); the amendment wave is eighteen recorded host moves/retirements across
probe-online.mjs, probe-airplane.mjs, g1-smoke.mjs, and four Go test files. The five-stage
wave's design rule, recorded for the spec: a subject MOVES when a still-gateway page still
carries it (the card on /login.html; the proxied-context + banner + stamping on /signup.html;
the create-write from the card page's context), and RETIRES when its subject class dies with
the page (the boot-guard bounce; the gateway rail + its G2 click arms; the mid-session-401
302; the notifications feed arm) — every retirement keeps its teeth elsewhere (the island
probe owns the page-side stories; TestIslandPathsRedirectBack owns the handoff table), the
M25c stageSettings precedent's own law.
2. **THE FALL-THROUGH COLD-MIRROR STATE IS THE PAGE'S ONE HONEST DEGRADE** — a cold mirror +
a missing me-cache declines the fragment arm to the chrome lane's last-known JSON (the M14
record's own state), which on the ISLAND page only occurs before the first login (the login
gate owns the unauthed boot; the post-login boot PullAll + RefreshChrome warm both). The
probe's offline arms therefore run on a warmed world — the production boot's own shape.

**The rule-outs, re-verified:** nothing new — the page has no server-only sections (the whole
page is the one derived feed), no MCP rows, no export arms. The web-first law is NOT triggered:
the audit found no server-side need (the route's bytes are unchanged since v0.4.1.76's S191
chips; the page rides the pin as-is), so no web session and no re-pin is owed — the owner's
own framing ("NO web half is in scope UNLESS the audit finds a server-side need") holds.

## §5 What this audit checked, and how

Read-only, code-and-records: `public/notifications.html` + `public/js/notifications-page.js`
+ `src/routes/notifications.ts` read end to end AT THE PIN (git show; the pin-vs-main diff
verified empty) · the x-data/hx-morph/`<body>`-count greps at the pin (0 / 0 / 1) · the M14
fragment arm + the M14 battery + the chrome cache arms read in the desktop tree (the owned
arms + the fall-through law confirmed) · the ninth pull scope checked against the six
queries' tables/columns · the S10 probe's five stages + the airplane park + the g1-smoke chain
+ the four Go test hosts enumerated by grep (`notifications.html` across internal/ +
scripts/) and each subject read in its source · the router's card/gate flow read
(router.go:287-498, pages.go:116-200) · the auth pages' script sets verified at the pin
(login/signup/reset/confirm: no rail, no palette — the gateway remainder's own limits) · the
autorelease's ladder read (the patch bump) · no live system touched, no credentials beyond the
public clones.
