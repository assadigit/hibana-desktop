> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — The pre-auth page class (the gateway's honest remainder; the owner's M26 order part (b) — a real design fork)

**Written:** 2026-12-17, session M26 — THE RITUAL ONLY (the owner's standing order: spec and
plan this session, implementation in the next). **Read at:** hibana-desktop full-port `a078bf4`
+ hibana-source main `6fede563` (docs-only above the island pin `7f6e8fe3` = v0.4.1.78 —
verified this session: `git diff 7f6e8fe3 6fede563 -- public/ src/` is EMPTY). **Question:**
the M26 prompt names "(b) the pre-auth pages' own class (login/signup/reset/confirm — the
gateway's final remainder; note the register keeps them gateway BY DESIGN, so this is a real
fork, not a gap)" — what does this class actually consist of, what does the current design
already own, and what would taking it into the island honestly cost and buy?

The answer in one line: **the pre-auth class is FIVE pages + FIFTEEN endpoint rows split
across two ownership shapes — the desktop already owns the two surfaces the user actually
lives in (the native sign-in CARD at `/login.html` + the native recovery card behind
`/api/auth/recover/*`), while the four card-linked/email-linked pages (signup, reset,
confirm, recover) ride the gateway as the real web pages proxied through the loopback with
the stampHTML machinery (lang/dir tag pair + the boot seeds + the offline banner) — and the
fork is genuinely REAL because the only thing an embed would buy is the page SHELL (the data
arms — captcha, invites, register, reset, verify, recover — are inherently server-bound and
would stay Lane D regardless), at the cost of a four-page strip/keep ritual + a Lane A lane
each + a 143-class host wave that M25d JUST settled onto exactly these pages — so the honest
recommendation is (A) KEEP the by-design record, with (C) the card-linked pair (signup +
reset only) as the real road if the owner wants the in-app consistency, and (B) the full four
named with its costs so the choice is informed, not default.**

## §1 The class's own surface map at the pin 7f6e8fe3

### 1.1 The five pages

| Page | The web's own shape at the pin | The desktop's current answer |
|---|---|---|
| `login.html` | the app.js chain (app/hib-init/i18n trio) + the plain form POST `/api/auth/login` + the inline card script (login.html:21-24, 44-46, 71) | **THE NATIVE CARD** — router.go:469 serves the card at `/login.html` DIRECT (§6.4's third trigger); the gateWriter wraps the proxy so ANY 401/login-redirect shape also lands the card; the card's POST runs the `__signin` bridge; the recovery card lives behind the same family |
| `signup.html` | the app.js chain + htmx + idiomorph + touch-drag + `signup-page.js?v=2` — the CAPTCHA flow (`/api/auth/captcha`), the invite-code form, the register POST, the Login.webp art | **GATEWAY** — the real page proxied; reachable from the card's "Create account" link (pages.go:158/162); the stamping + security + offline-banner machinery rides every proxied 200 (the M25d settlement) |
| `reset.html` | the app.js chain + htmx + idiomorph + TWO htmx forms: `hx-post /api/auth/reset/request` (#request-section) + `hx-post /api/auth/reset/confirm` (#confirm-section) (reset.html:49,58) | **GATEWAY** — the card's "Forgot password?" link (pages.go:159/163) |
| `confirm.html` | the app.js chain + htmx + `hx-post /api/auth/verify` + the resend arm (`/api/auth/verify/resend`) (confirm.html:48) | **SYSTEM BROWSER** (row 4: the email's link opens there per the external-links law) + the gateway for in-app navigation |
| `recover.html` | the app.js chain + htmx + `hx-post /api/auth/recover/request` (recover.html:51) | **GATEWAY for the page** — but the FLOW already has a native twin: the recovery card (the Go client's RecoverRequest/RecoverConfirm + the session adoption, rows 337-338, S285 + the M3/G17 rows) |

### 1.2 The fifteen endpoint rows (PARITY §C)

- **The five AUTH rows** (owned, the bridges + the cache): `POST /api/auth/login` (the card's
  bridge) · `POST /api/auth/logout` (sign-out wipes account-scoped local data) ·
  `GET /api/auth/me` (the chrome cache since S15) · `POST /api/auth/recover/request` +
  `POST /api/auth/recover/confirm` (the native recovery card — Go bindings tests own them).
- **The ten ONLINE rows** (Lane D, the proxied pages' own arms, all "Done" since S10):
  `GET /api/auth/captcha` · `GET /api/auth/invites` · `POST /api/auth/invites` ·
  `POST /api/auth/invites/email` · `PATCH /api/auth/password` · `POST /api/auth/register` ·
  `POST /api/auth/reset/request` · `POST /api/auth/reset/confirm` · `POST /api/auth/verify` ·
  `POST /api/auth/verify/resend`. Plus the two legacy 301 pairs in section B
  (`/register`·`/verify` → `/signup`·`/confirm` — the g1-smoke chain's own redirect hop).

### 1.3 The 143-class hosts — the M25d settlement, the round's real cost side

M25d moved EVERY gateway-page-dependent probe host onto exactly these pages (the D-170
host-wave record): the five probe-online stages (the card on `/login.html` direct + the
polled fetch-level authed proof; the i18n stamping + stageSecurity + offline-banner hosts on
`/signup.html`; the create-write on the card page's post-login context; the dead-session
re-sign-in on the card; the g1-smoke chain on `/signup.html?nav=1` + the `/register` hop) ·
the airplane park on `/signup.html` · the four Go test hosts (the token arm on `/reset.html`;
the normalization hosts on `/signup.html`; the redirect hops on `/register`; the blocklist
query hop). ANY page that leaves the gateway class re-triggers the whole wave — the D-170
law: the lane flip + every Windows-lane-dependent amendment land in the SAME commit.

## §2 What the current design already owns (the by-design record, re-verified)

- The CARD is deliberately native (pages.go's own file header: first-paint authed state, no
  JS round-trip, no flash — the island's every page carries its own login gate since M25d,
  and the card is the one at `/login.html`).
- The proxied pages carry the stamping machinery — the M25d record: "stampHTML injects the
  tag pair + the boot seeds + the banner machinery into EVERY 200 text/html proxied
  response" — so lang/dir/theme + the offline banner already work on them.
- The register's own stance (the M25d close): "the section-A table's only gateway remainder
  is the pre-auth pages (rows 1-4) + the EXCLUDED rows, every one by design."

## §3 The fork — the three roads, honestly weighed

| | (A) KEEP the by-design record | (C) The card-linked pair (signup + reset) | (B) The full four (adds confirm + recover) |
|---|---|---|---|
| What it is | Zero moves; the rows' rule-outs re-verified + the note refreshed | The two pages the CARD itself links to become island documents (the M25c/d ritual shape); their `/api/auth/*` arms stay Lane D | All four pre-auth pages embed; confirm + recover join |
| What it buys | Nothing new — the current UX IS the design | In-app consistency for the two links a user actually clicks from the card; the pages' shell renders without the gateway; the app's own offline/`connect` states instead of the proxy's | "Every page in the app is an island document" — completion |
| What it costs | A records-only session | A two-page strip/keep ritual (signup carries the app.js chain + htmx + signup-page.js + the captcha + the Login.webp art; reset carries the two htmx forms) + two Lane A lanes + two probes + the 143-class host wave (probe-online's stamping/security/banner hosts + the airplane park + the g1-smoke chain + the Go test hosts all move AGAIN) + the rows' MODE cells need an honest new annotation ("bundled page + gateway arms" — the register's OFFLINE mode means Lane B data, which these pages can never have) | (C)'s costs ×2 more pages + the honest near-zero value: confirm's real home is the system browser (row 4's own n/a), and recover already has its native card twin |
| The honest verdict | The register's stance; the M25d settlement stays put | The only road with real user value IF the owner wants it | Completion for completion's sake — the audit cannot name a user story for it |

**The data arms are the fork's own anchor:** none of the ten ONLINE rows can ever go Lane B —
captcha tokens, invite validation, registration, password reset, and email verification are
the SERVER's own security rituals (the register's AUTH-mode law: "sign-in surfaces"). So
whatever the owner picks, "pre-auth offline" means at most an offline SHELL around online
arms — the honest note the spec carries into whichever road.

## §4 The verdict

The class is healthy AS DESIGNED: the two surfaces the user lives in are native (the card +
the recovery card); the four page surfaces are the gateway's own job; the register's
rule-outs are recorded and the probes own every byte of the current shape. The fork goes to
the owner in AGENTS.md §1's format (the spec §0): **(A) keep — RECOMMENDED** (one sentence:
the arms are server-bound by nature, the shell-only win does not justify re-walking the
143-class hosts M25d just settled) · (C) the card-linked pair · (B) the full four. If the
owner picks (A), (b) closes as a records-only round (the D-06-line rule-out refresh, zero
code, no release); (C)/(B) open a page-embed round (the M25c/d template) whose full plan the
spec §2/§3 carries so the build session can execute either answer without a new ritual.

## §5 What this audit checked, and how

- The five pages read at the pin (`public/{login,signup,reset,confirm,recover}.html`): every
  script tag, every form action, every `hx-post` target mapped (§1.1's table).
- `signup-page.js` read in full (the captcha load-failure note class, the register-note race
  comment, the invite flow); `command-palette.js` NOT on any pre-auth page (the M25d
  settlement's own verified fact, re-honored here).
- The desktop side at `a078bf4`: `router.go:460-480` (the card trigger + the gateWriter),
  `pages.go:120-200` (the native card's own markup + the `__signin` bridge + the signup/reset
  links + the open-redirect guard), the loopback's index handling, `authinject.go` (the card's
  first-paint law).
- PARITY rows 1-4 + the fifteen endpoint rows (§C:329-343) + the section-B redirect pairs +
  the M25d/M25c notes' host inventories re-read; RECON §60's 143-class wave re-read as the
  cost side.
- The web's auth routes' shapes verified by the rows' own citations (registration.ts, reset.ts,
  recover.ts, auth.ts — the rows' Done cells carry the S10/S285 evidence; no re-derivation
  owed at the ritual stage).
- What this audit did NOT run: no probes, no browsers, no gates — the ritual session's own
  law; the build session re-proves whatever road the owner picks.
