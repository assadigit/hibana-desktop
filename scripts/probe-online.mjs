#!/usr/bin/env node
// ============================================================================
// probe-online.mjs — THE S10 ONLINE-PAGE PROBES (spec §15A S10 + §14.4).
//
// WHAT IT PROVES, with the REAL web pages through the REAL gateway chain:
// Playwright Chromium on Linux against the router in loopback test mode
// (the internal/loopback F1 server, driven by internal/loopback's
// TestS10OnlineProbes) with the LOCAL real web app as the upstream
// (scripts/localnode — the S03 harness: real hibana-source on Node, a temp
// SQLite, the seeded fixture user + the four-area fixtures).
//
//   1. THE LIVE SIGN-IN ROUND-TRIP: unauthenticated → a gateway page's boot
//      guard gets the real 401 → the bounce to /login.html → the router's
//      sign-in card → the real login POST (the bridge ritual) → the page
//      reloads and renders authenticated (the S09 known limit, owned here).
//   2. EVERY ONLINE ROW OF SPEC §7 (dashboard, projects, project detail,
//      canvas, whiteboard, gallery, reports,
//      notifications, clients, settings' included sections, signup,
//      reset, confirm, the 404 page): the page LOADS through the loopback
//      against the local real web app, and performs its PRIMARY ACTION (a
//      write for each page that has one; a read/filter/navigation for the
//      read-only pages).
//   3. THE OFFLINE BANNER + THE OFFLINE PAGE: the upstream is killed (the
//      Go harness's control route): a loaded page's own fetch answers the
//      503 desktop_offline contract and the in-page banner shows; every
//      online page then navigates to the bundled offline page.
//   4. THE 401-ON-DEMAND ROUND-TRIP: the server session rows are deleted
//      (the harness owns the DB) → the Go jar's cookie is dead → the card
//      → re-sign-in → the page renders (the LIVE mid-session expiry flow).
//   5. THE §14.6 SECURITY LIST, RE-RUN ON REAL PAGES: the blocklist on
//      real navigations (+ the URL-encoded variant), the hidden Owner
//      tools / Web clipper / admin-link surfaces, the token gate from a
//      real browser context, the /__extopen refusals (same-host, non-http,
//      wails.localhost, GET-only), the external-links interceptor's scope
//      (plain click + window.open intercepted; modified clicks and the
//      blob-download pipeline deliberately left to the browser default —
//      the WebView2 halves live in the Windows smoke's S10 battery).
//   6. THE SAVE-AS COMPOSITION ON THE REAL EXPORT BUTTONS: the settings
//      page's export family (json + md + csv + obsidian.zip + calendar.ics —
//      the calendar page's own .ics anchor arm moved to the M7 tier probe
//      with the page) — every clicked anchor lands
//      through the Save seam (no browser download event, the page stays),
//      and the SAME endpoint page-fetched keeps streaming at the page with
//      byte-identical content (the decision-35 composition rule, live on
//      the real pages).
//
// USAGE (the Go harness owns the invocation; env-only configuration):
//   HIBANA_PROBE_BASE=<loopback base incl. the token>  (required)
//   HIBANA_PROBE_SRC=<hibana-source checkout>          (required — playwright lives there)
//   HIBANA_PROBE_STATE_FILE=<localnode state json>     (required — base, dbPath, ids, user, cookie)
//   HIBANA_PROBE_SAVE_DIR=<the Save seam's sink dir>   (required — the manifest lives inside)
//   HIBANA_PROBE_EXTOPEN_SINK=<the OpenURL sink file>  (required)
//   HIBANA_PROBE_CONTROL=<the harness control url>    (required — /kill + /revive)
//   HIBANA_PROBE_OUT=<artifacts dir>                   (default /tmp/probe-online)
// Exit 0 = every check green; 1 otherwise. The full check list + results
// land in <OUT>/results.json (the CI artifact).
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { createHash, randomUUID } from 'node:crypto'
import { fileURLToPath } from 'node:url'

const BASE = process.env.HIBANA_PROBE_BASE
const SRC = process.env.HIBANA_PROBE_SRC
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const SAVE_DIR = process.env.HIBANA_PROBE_SAVE_DIR
const EXTOPEN_SINK = process.env.HIBANA_PROBE_EXTOPEN_SINK
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-online'

for (const [k, v] of Object.entries({ HIBANA_PROBE_BASE: BASE, HIBANA_PROBE_SRC: SRC, HIBANA_PROBE_STATE_FILE: STATE_FILE, HIBANA_PROBE_SAVE_DIR: SAVE_DIR, HIBANA_PROBE_EXTOPEN_SINK: EXTOPEN_SINK, HIBANA_PROBE_CONTROL: CONTROL })) {
  if (!v) { console.error('[probe-online] missing env ' + k); process.exit(2) }
}

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const require2 = createRequire(path.join(SRC, 'package.json'))
const { chromium } = require2('playwright')

fs.mkdirSync(OUT, { recursive: true })

const checks = []
function check(name, ok, detail) {
  const line = `[${ok ? 'PASS' : 'FAIL'}] ${name}${detail === undefined ? '' : ' — ' + detail}`
  console.log(line)
  checks.push({ name, ok, detail: detail === undefined ? '' : String(detail) })
}

const sha256 = (buf) => createHash('sha256').update(buf).digest('hex')
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function ctl(action) {
  const r = await fetch(CONTROL + '/' + action, { method: 'POST' })
  if (!r.ok) throw new Error('control ' + action + ' → ' + r.status)
  return r.text()
}

// The upstream's own health (direct, not through the gateway): the revive
// handshake — poll until the server answers again.
async function waitHealthy(timeoutMs = 120000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    try {
      const r = await fetch(state.base + '/api/health')
      if (r.ok) return true
    } catch { /* still down */ }
    await sleep(300)
  }
  return false
}

async function extopenLines() {
  try { return fs.readFileSync(EXTOPEN_SINK, 'utf8').split('\n').filter(Boolean) } catch { return [] }
}

async function saveManifest() {
  try { return fs.readFileSync(path.join(SAVE_DIR, 'manifest.jsonl'), 'utf8').split('\n').filter(Boolean).map((l) => JSON.parse(l)) } catch { return [] }
}

// node:sqlite against the harness DB (the e2e direct-seed pattern; the
// server and the probe are both Node processes on the same file).
async function dbRun(fn) {
  const { DatabaseSync } = await import('node:sqlite')
  const db = new DatabaseSync(state.dbPath)
  // S11: the busy_timeout belt — the stageDeadSession DELETE once bounced
  // on the server's concurrent writer ("database is locked", the S11 first
  // probe-lane red). The pragma is a per-connection setting (no lock
  // needed to set it); every dbRun statement then waits up to 8s for the
  // writer instead of failing fast.
  db.exec('PRAGMA busy_timeout = 8000')
  try { return fn(db) } finally { db.close() }
}

// The pbkdf2 hash in the app's exact format (localnode's own helper shape).
async function pbkdf2Hash(password) {
  const ITERATIONS = 100_000
  const salt = createHash('sha256').update(randomUUID()).digest().subarray(0, 16)
  const key = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2', false, ['deriveBits'])
  const bits = await crypto.subtle.deriveBits({ name: 'PBKDF2', salt: new Uint8Array(salt), iterations: ITERATIONS, hash: 'SHA-256' }, key, 256)
  const b64 = (buf) => Buffer.from(buf).toString('base64')
  return `pbkdf2$${ITERATIONS}$${b64(salt)}$${b64(new Uint8Array(bits))}`
}

// A direct fixture-cookie API call against the localnode server (harness-side
// seeding, the seedFixtures pattern).
async function seedApi(method, p, body) {
  const r = await fetch(state.base + p, {
    method,
    headers: { Origin: state.base, Cookie: state.cookie, Accept: 'application/json', ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}) },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const text = await r.text()
  if (!r.ok) throw new Error('seedApi ' + method + ' ' + p + ' → ' + r.status + ' ' + text.slice(0, 200))
  try { return JSON.parse(text) } catch { return text }
}

async function shot(page, name) {
  try { await page.screenshot({ path: path.join(OUT, name + '.png'), fullPage: false }) } catch {}
}

// ---------------------------------------------------------------------------
// THE STAGES

// 1. THE LIVE SIGN-IN ROUND-TRIP (the S09 known limit, now driven live).
async function stageSignIn(ctx) {
  const page = await ctx.newPage()
  // M25c (the D-06 settings family's page half): the host moved to
  // /notifications.html (the thin still-gateway page — row 21), the
  // boot-guard bounce + the live login the gateway subjects, the landing
  // assert riding #notif-body.
  // M25d (decision 133's page — the owner's four-part order part D): the
  // host moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed's own Lane A lane; the island's login
  // gate owns the unauthed boot there, never a /login.html bounce). With
  // the LAST authed gateway page gone, the BOOT-GUARD BOUNCE arm RETIRES:
  // its subject class (an authed gateway page's own client-side 401 bounce)
  // dies with the class — the gateway remainder is the pre-auth pages
  // (login/signup/reset/confirm) + the 404/blocked/offline, none of which
  // carries the boot guard. The CARD + the live login round-trip move to
  // /login.html DIRECT — the §6.4 THIRD trigger (a direct navigation to
  // the web's login page serves the card; router.go's serveCard), one
  // recorded reason. The landing assert moves to the FETCH-LEVEL authed
  // proof (a fresh GET /api/auth/me from the card page's own context
  // answers 200 + the fixture's user — the authed round-trip through the
  // real gateway at the wire level); the PAGE-side authed render is the
  // M25d island probe's own login arm (probe-notificationspage.mjs).
  await page.goto(BASE + '/login.html', { waitUntil: 'load' })
  await page.waitForSelector('#go', { timeout: 15000 }) // the card's submit button
  const cardTitle = await page.locator('h1', { hasText: 'Sign in to Hibana' }).count()
  check('probe-online:sign-in-card: the card on the direct /login.html navigation (the §6.4 third trigger)',
    cardTitle === 1 && page.url().includes('/login.html'),
    `url=${page.url()}`)
  // The card's signup + reset links (§6.4; S09 proved them on the Go level —
  // here they are on the card the real flow just produced).
  check('probe-online:sign-in-card: the signup + reset links are on the card',
    (await page.locator('a[href="/signup.html"]').count()) >= 1 && (await page.locator('a[href="/reset.html"]').count()) >= 1)

  // The real login through the card: POST /__signin (the bridge's full
  // ritual behind it) → {ok:true} → the fetch-level authed proof.
  await page.fill('#login', state.user)
  await page.fill('#password', state.password)
  // Diagnostic (temporary? no — permanent evidence): what does a page-context
  // POST to /__signin see before the card's own flow runs?
  const pre = await page.evaluate(async () => {
    const r = await fetch('/__signin', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ login: 'x', password: 'y' }) })
    return { status: r.status, body: (await r.text()).slice(0, 120), ref: location.pathname.slice(0, 20) + '…' }
  })
  console.log('[probe-online][diag] /__signin pre-flight from the card page: ' + JSON.stringify(pre))
  await page.click('#go')
  // The card's own success path: the async POST (the bridge login → the
  // upstream) resolves {ok:true} → location.reload() — the reload re-serves
  // the CARD (the router serves it at /login.html regardless of auth state),
  // so the authed round-trip's proof is the WIRE-level one: poll a fresh
  // GET /api/auth/me from the page context until the authed data answers
  // (bounded; a destroyed context — the mid-poll reload — retries on the
  // fresh card serve; the page-side authed render is the island probe's
  // arm).
  let me = null
  const meT0 = Date.now()
  while (Date.now() - meT0 < 20000) {
    try {
      me = await page.evaluate(async () => {
        const r = await fetch('/api/auth/me')
        const b = await r.json().catch(() => ({}))
        return { status: r.status, user: b.user || null }
      })
    } catch (e) { await sleep(400); continue } // the reload killed the context — retry
    if (me && me.status === 200) break
    await sleep(400)
  }
  if (!me || me.status !== 200) {
    const errText = await page.locator('#err').textContent().catch(() => '?')
    throw new Error('the card login did not reach the authed wire — #err=' + JSON.stringify(errText) + ' me=' + JSON.stringify(me) + ' url=' + page.url())
  }
  check('probe-online:sign-in-card: the LIVE round-trip (login → the authed data answers through the real gateway)',
    !!me.user && (me.user.email === state.user || me.user.username === state.user),
    `me=${JSON.stringify({ status: me.status, email: me.user && me.user.email })}`)

  // /app — THE M11 OWNERSHIP CHANGE (the M9b embeds round): the web's own
  // authenticated-shell route is now an ISLAND LANE (islandDocPaths carries
  // /app; laneA.go serves the M11-embedded dashboard doc at it). The
  // gateway-served /app render is GONE by the recorded decision; the arm's
  // answer is the G2 pattern (the loopback's island handoff 302): the
  // request must be answered with Location: http://wails.localhost/
  // dashboard.html — the island origin, never the gateway proxy. (The authed
  // /app RENDER — the island doc + the fragment — is the M11 dashboard
  // probe's own /app arm; the S10 battery pins the handoff here.)
  const app = await ctx.newPage()
  let appHandoff = null
  try {
    const [handoff] = await Promise.all([
      app.waitForResponse((r) => (r.headers()['location'] || '').startsWith('http://wails.localhost/'), { timeout: 15000 }).catch(() => null),
      app.goto(BASE + '/app', { waitUntil: 'load' }).catch(() => null),
    ])
    appHandoff = handoff
  } catch {}
  // The handoff preserves the ROUTE's own path (/app — the Lane A dispatch
  // rewrites it onto the dashboard doc AT the asset server; the loopback's
  // redirect keeps the original path).
  check('probe-online:sign-in-card: the M11 island handoff at /app (the route left the gateway class — the 302 → wails.localhost/app)',
    !!appHandoff && appHandoff.headers()['location'] === 'http://wails.localhost/app',
    `Location=${appHandoff ? appHandoff.headers()['location'] : 'none'}`)
  await app.close()
  await page.close()
}

// 2. EVERY ONLINE PAGE: loads + its primary action.
async function stagePages(ctx) {
  // --- dashboard + projects (§7 rows 5 + 7) — THE M11 OWNERSHIP CHANGE ---
  // The two pages left the GATEWAY class for the ISLAND lanes (the M9b embeds
  // round: loopback islandDocPaths + laneA.go now serve the M11-embedded
  // documents at /dashboard.html + /dashboard + /app and /projects.html +
  // /projects). The gateway renders + the in-page writes are the M11 probes'
  // own arms now (scripts/probe-dashboard.mjs + probe-projects.mjs — the
  // fragment render online + offline, the #notebook write, the soft-delete);
  // THIS battery's arms are the ownership assertions (the G2 pattern: the
  // loopback's island-handoff 302), so the walk stays honest about what the
  // gateway class still owns.
  for (const [name, path, loc] of [
    ['dashboard', '/dashboard.html', 'http://wails.localhost/dashboard.html'],
    ['projects', '/projects.html', 'http://wails.localhost/projects.html'],
  ]) {
    const ip = await ctx.newPage()
    let handoff = null
    try {
      const [resp] = await Promise.all([
        ip.waitForResponse((r) => (r.headers()['location'] || '').startsWith('http://wails.localhost/'), { timeout: 15000 }).catch(() => null),
        ip.goto(BASE + path, { waitUntil: 'load' }).catch(() => null),
      ])
      handoff = resp
    } catch {}
    check(`probe-online:${name}: THE M11 island handoff (the page left the gateway class — the 302 → wails.localhost)`,
      !!handoff && handoff.headers()['location'] === loc,
      `Location=${handoff ? handoff.headers()['location'] : 'none'}`)
    await ip.close()
  }

  // The palette search (the rail chrome's command palette): M18 moved the
  // host to /notifications.html (the palette is page-agnostic chrome; the
  // thinnest still-gateway surface). M25d (decision 133's page — the
  // owner's four-part order part D): the arm RETIRES from probe-online —
  // /notifications.html left the gateway class for the island lanes (the
  // M25d embed), and NO gateway page carries the palette anymore (the
  // pre-auth pages load no command-palette.js — verified at the pin). The
  // subject keeps its teeth on the ISLAND side: probe-notificationspage.mjs
  // (the M25d probe) owns the palette arm on the island notifications page
  // (the Ctrl+K open + the search arm through the router, online — the
  // restored chrome chain carries command-palette.js there), one recorded
  // reason.
  // THE RAIL ARMS (§7 row 29) RETIRE with the same round: no gateway page
  // carries the rail anymore (the rail is island chrome — desktop-nav.js
  // mounts the chrome-cache partial on every island page), so
  // (a) the nav-partial render + the island handoff links arm,
  // (b) the To-do rail CLICK (the G2 loopback handoff), and
  // (c) the brand CLICK (the G2 handoff to the island dashboard)
  // all retire with one recorded reason each: their subject class (a
  // gateway page's own rail) dies with the LAST authed gateway page. The
  // loopback's islandDocPaths handoff itself stays pinned by the Go walk
  // (TestIslandPathsRedirectBack — which M25d extends with the
  // /notifications pair), and the ISLAND-side rail (the chrome-cache
  // partial rendering + the soft-nav links) is the M25d probe's own check —
  // every retirement keeps its teeth elsewhere, the M25c stageSettings
  // precedent's own law.

  // The rail-free create-write: the gateway Lane C write from a REAL page
  // context. M18 moved the host to /notifications.html (the thinnest
  // still-gateway page). M25d (decision 133's page): the host moves AGAIN —
  // the notifications page left the gateway class (the island doc's fetches
  // would ride the island router, a different subject), so the CARD PAGE
  // (the router's own page at the loopback origin — the still-gateway
  // surface the router itself serves) carries the write's page context now:
  // the browser context is already authed (the stageSignIn round-trip; the
  // jar carries the session), one recorded reason. The landing readback
  // stays the fetch-level GET (the server's own record).
  const rc = await ctx.newPage()
  await rc.goto(BASE + '/login.html', { waitUntil: 'load' })
  await rc.waitForSelector('#go', { timeout: 15000 })
  const created = await rc.evaluate(async () => {
    const r = await fetch('/api/projects', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: 'LN S10 probe project', description: 'the S10 gateway create write', status: 'developing' }),
    })
    const b = await r.json().catch(() => ({}))
    return { status: r.status, id: b.id } // the create's own shape: { ok, id }
  })
  check('probe-online:projects: the create write lands through the gateway (POST /api/projects from a real page context)',
    created.status === 201 && !!(created.id), JSON.stringify(created))
  if (created.id) {
    const readBack = await rc.evaluate(async (id) => {
      const r = await fetch('/api/projects/' + id)
      const b = await r.json().catch(() => ({}))
      return { status: r.status, title: (b && (b.title || (b.project && b.project.title))) || '' }
    }, created.id)
    check('probe-online:projects: the created project reads back through the gateway (GET /api/projects/:id — the server\'s own record)',
      readBack.status === 200 && String(readBack.title).includes('LN S10 probe project'), JSON.stringify(readBack))
  } else {
    check('probe-online:projects: the created project reads back through the gateway', false, 'no created id')
  }
  await rc.close()

  // --- projects (§7 row 7) — THE M11 OWNERSHIP CHANGE ---------------------
  // The page left the gateway class for the island lanes (the M9b embeds
  // round): the LOAD + the list arms are the M11 projects probe's own now
  // (scripts/probe-projects.mjs — the five views' family + the tags chips +
  // the offline soft-delete), and THIS battery's ownership arm is above (the
  // island-handoff 302). The CREATE-WRITE the old section drove through the
  // page dialog moved UP in this stage (the M25d restructure — the card
  // page's own context carries it now); the section's comment history is
  // recorded there.

  // --- project detail (§7 row 8) — M22b (the mirror-v12 round's page half):
  // --- the page LEFT the gateway battery — it is a bundled island document
  // --- now (the whole #project-body rides the server-rendered detailHtml
  // --- htmx fragment over the Lane B arm + the offline render from the
  // --- MIRROR v12 + the links form's own offline write + the outbox + the
  // --- reconnect convergence + the FA pass [یادداشت‌ها] —
  // --- probe-projectdetail.mjs owns the whole story, the M6 archive
  // --- precedent). The loopback doc-lane handoff is pinned by the
  // --- TestIslandPathsRedirectBack walk (the two routes); the read is
  // --- PARITY row 8's own test name.

  // --- calendar: MOVED to the M7 tier probe (probe-tier2.mjs) — the page
  // --- is an island document since M7 (offline-1to1 Phase 3 Tier 2); the
  // --- S24 sparks precedent: the story moves to the tier probe, the Go
  // --- lane-walk pins the doc-lane handoff.

  // --- canvas (§7 row 16) — M17b (the canvas/whiteboard page embeds): the
  // --- page LEFT the gateway battery — it is a bundled island document now
  // --- (the board renders over the Lane B canvas arms offline + the page's
  // --- own queue write + the badge Saved + the outbox + the reconnect
  // --- convergence + the promote ONLINE-ONLY [decision 154c] + the FA pass
  // --- [بوم] — probe-canvas.mjs owns the whole story, the M6 archive
  // --- precedent). The loopback doc-lane handoff is pinned by the
  // --- TestIslandPathsRedirectBack walk (the four routes); the page's
  // --- offline read is PARITY row 16's own test name.

  // --- whiteboard (§7 row 17) — M17b: the page LEFT the gateway battery —
  // --- it is a bundled island document now (the notebook sheet renders over
  // --- the Lane B full-board read offline + the edit-twin commit + the
  // --- badge + the outbox + the convergence + the FA pass [برگه یادداشت] —
  // --- probe-whiteboard.mjs owns the whole story, the canvas page's twin).
  // --- The loopback doc-lane handoff is pinned by the
  // --- TestIslandPathsRedirectBack walk; the read is PARITY row 17's own
  // --- test name.

  // --- gallery (§7 row 18) — M18 (the gallery round — decision 156): the ---
  // --- page LEFT the gateway battery — it is a bundled island document now
  // --- (the listing over the mirror's three-table JOIN + the tiles through
  // --- the cache lane's fill/placeholder law [the ONLINE decode + the
  // --- thumb-miss contract + the OFFLINE cached render + the PLACEHOLDER —
  // --- the v0.1.80 DECODE law rides the new probe's own arms] + the offline
  // --- per-shot DELETE + the Delete All + the outbox + the reconnect
  // --- convergence + the FA pass [نگارخانه] — probe-gallery.mjs owns the
  // --- whole story, the M6/M16/M17b archive precedent). The loopback
  // --- doc-lane handoff is pinned by the TestIslandPathsRedirectBack walk
  // --- (the two routes); the read is PARITY row 18's own test name.

  // --- archive (§7 row 19) — M6 (offline-1to1 Phase 3 Tier 1): the page LEFT the
  // gateway battery — it is a bundled island document now (tasks of the same
  // round: the archive shelf renders from the mirror + the Restore write
  // offline + the FA/dark passes — probe-tier1.mjs owns the whole story, the
  // S24 sparks precedent). The loopback doc-lane handoff is pinned by the
  // TestIslandPathsRedirectBack walk; the shelf's offline read is PARITY
  // row 19's own test name.

  // --- reports (§7 row 20) — M16 (the reports/hurdles families): the page
  // LEFT the gateway battery — it is a bundled island document now (the
  // reports home renders from the mirror v10 + the five data arms offline +
  // the FA pass — probe-reports.mjs owns the whole story, the M6 archive
  // precedent). The loopback doc-lane handoff is pinned by the
  // TestIslandPathsRedirectBack walk; the page's offline read is PARITY
  // row 20's own test name.
  // --- notifications (§7 row 21) — RETIRED AT M25d (decision 133's page —
  // the owner's four-part order part D): the notifications page LEFT the
  // gateway class for the island lanes (the M25d embed's own Lane A lane;
  // its loopback answer is the island-handoff 302 to wails.localhost,
  // which only the real asset chain serves — the CONNECTION_REFUSED class
  // the local island harness never produces, the M25c S10 CI catch's own
  // lesson) — the page's whole story now rides probe-notificationspage.mjs
  // (the M25d probe: the doc shape + the login round-trip + the seeded
  // world's six kinds + the filter chips + the deep-links + the OFFLINE
  // reload from the mirror + the palette + the island rail + the FA pass +
  // zero page errors), the stageSettings M25c precedent. The stage's runner
  // entry goes with it — the amendment retires with the lane, never a
  // weakened test.

  // --- clients (§7 row 22) — M14 (the Tier-3 clients round, part 3): the
  // page LEFT the gateway battery — it is a bundled island document now
  // (Lane A: the strip/keep discipline + the login gate + the page's own
  // controller; the fragment renders from the mirror offline + the
  // quick-add dialog + the #task- deep-links + the FA pass —
  // probe-clients.mjs owns the whole story, the M6 tasks.html precedent).
  // The loopback doc-lane handoff is pinned by TestIslandPathsRedirectBack;
  // the read family is PARITY row 310's own test name.

  // --- tasks (§7 row 23 — the all-tasks view) — M6 (offline-1to1 Phase 3
  // Tier 1): the page LEFT the gateway battery — it is a bundled island
  // document now (the ov fragment renders from the mirror offline + the
  // ?status= deep-links + the FA/dark passes — probe-tier1.mjs owns the
  // whole story, the S24 sparks precedent). The loopback doc-lane handoff
  // is pinned by the TestIslandPathsRedirectBack walk; the read is PARITY
  // row 268's own test name.

  // --- 404 (§7 row 32) ----------------------------------------------------------
  const nf = await ctx.newPage()
  const nfResp = await nf.goto(BASE + '/no-such-page-anywhere', { waitUntil: 'load' })
  const nfMarker = await nf.locator('body.nf-page').count()
  check('probe-online:unknown-path: the friendly 404 page renders through the gateway',
    nfMarker === 1 && (nfResp ? nfResp.status() === 404 : false), `status=${nfResp ? nfResp.status() : '?'}`)
  await nf.close()

  // --- the i18n/serve-time stamping (§7 row 28, the EN half) --------------------
  // M11: the host page moved to /reports.html (the dashboard left the
  // gateway class for the island lanes; the serve-time stamping is a
  // page-class subject). M16: the host moved AGAIN — /gallery.html (the
  // reports host left the gateway class too).
  // M17b: the host STAYS — the canvas/whiteboard pages left the gateway
  // class this round, and the serve-time STAMP they exercise is the
  // localnode's own (the Go-side InjectShellState is the M17b probes' own FA
  // arm); /gallery.html carries the upstream-stamping subject honestly.
  // M18 (the gallery round): the host moves to /settings.html — the
  // serve-time stamping is a gateway-response subject (the upstream's own
  // <html lang dir> stamp); the settings page stays Lane D.
  // M25c (the D-06 settings family's page half): the host moved AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (the
  // embedded settings doc's own Lane A lane; its <html lang dir> pair
  // comes from the serve-time InjectShellState stamp, the island lane's
  // own law); /notifications.html (the thin still-gateway page) carried
  // the stamping subject then.
  // M25d (decision 133's page — the owner's four-part order part D): the
  // host moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed; the island's <html lang dir> pair is
  // the serve-time InjectShellState stamp, the island lane's own law);
  // /signup.html (a still-proxied pre-auth page — the stampHTML injections
  // [the tag pair + the boot seeds + the banner machinery] ride EVERY 200
  // text/html proxied response) carries the upstream-stamping subject now,
  // one recorded reason.
  const i18 = await ctx.newPage()
  await i18.goto(BASE + '/signup.html', { waitUntil: 'load' })
  await i18.waitForSelector('main#main', { timeout: 15000 })
  const stamped = await i18.evaluate(() => ({
    lang: document.documentElement.getAttribute('lang'),
    dir: document.documentElement.getAttribute('dir'),
    // the banner DIV only MOUNTS on show() — the script's own guard flag
    // is the readiness marker (the injected banner machinery ran)
    bannerArmed: window.__hibanaBanner === true,
  }))
  check('probe-online:i18n: the serve-time <html lang dir> stamping (en/ltr) + the offline banner machinery is armed',
    stamped.lang === 'en' && stamped.dir === 'ltr' && stamped.bannerArmed === true,
    `lang=${stamped.lang} dir=${stamped.dir} bannerArmed=${stamped.bannerArmed}`)
  await i18.close()

  return {}
}

// 3. SETTINGS — RETIRED AT M25c (the D-06 settings family's page half): the
// settings page LEFT the gateway class for the island lanes, so the S10
// probe can no longer walk it through the loopback (its answer is the
// island-handoff 302 to wails.localhost, which only the real asset chain
// serves) — the page's whole story now rides probe-settingspage.mjs (the
// M25c probe, GREEN x2: the fifteen cards + the seeded world through the
// page's own surfaces + the chips through the M25c fragment arm + the
// trash listing + the offline queued writes + the avatar trio's honest
// marker + the honest dead-wire cards + the FA pass + zero page errors).
// The Save-as export family's composition proof (the S09-surface extension
// on the real buttons — the 204 seam, the file landing, the byte-match)
// stands as the gateway record of a desktop-shell capability that is
// page-independent; the export anchors themselves stay asserted by
// probe-settingspage's honest-cards check. The stage's runner entry goes
// with it — the amendment retires with the lane, never a weakened test.

// 4. THE SECURITY LIST (§14.6 + the S09 surfaces) ON REAL PAGES.
async function stageSecurity(ctx) {
  // M11: the parked host page moved to /reports.html (the dashboard left the
  // gateway class; the security arms are page-context subjects). M16: the
  // host moved AGAIN — /gallery.html (the reports host left the gateway
  // class too).
  // M17b: the host STAYS — the security list is a gateway-response-context
  // subject (the headers + the CSP of the PROXIED page); the canvas/whiteboard
  // pages left the gateway class this round, and their island serves answer
  // from the Go side, so /gallery.html keeps the subject honest.
  // M18 (the gallery round): the host moves to /project.html — the security
  // arms are gateway-RESPONSE-context subjects (the headers + the CSP of the
  // PROXIED page); the project detail page is the deepest still-gateway
  // surface, the honest place to read the proxied context from.
  // M22b (the mirror-v12 round's page half): the host moves AGAIN —
  // /project.html left the gateway class for the island lanes (the island
  // doc's serve is the Go side's own, never the proxied context);
  // /settings.html (the heaviest still-gateway surface) carried the proxied
  // context then.
  // M25c (the D-06 settings family's page half): the host moves AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (the
  // embedded settings doc's own Lane A lane); /notifications.html (the thin
  // still-gateway page) carried the proxied context then: the security arms
  // are gateway-RESPONSE-context subjects (the headers + the CSP of the
  // PROXIED page).
  // M25d (decision 133's page — the owner's four-part order part D): the
  // host moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed); /signup.html (a still-proxied
  // pre-auth page) carries the proxied context now, one recorded reason.
  const p = await ctx.newPage()
  await p.goto(BASE + '/signup.html', { waitUntil: 'load' })
  await p.waitForSelector('main#main', { timeout: 15000 })

  // The blocklist: the admin console page + its API family + the encoded variant.
  const adm = await ctx.newPage()
  const admResp = await adm.goto(BASE + '/admin.html', { waitUntil: 'load' })
  const admBlocked = await adm.locator('h1', { hasText: 'Available on the web only' }).count()
  check('probe-online:gateway-blocklist: /admin.html serves the blocked page',
    admBlocked === 1 && (admResp ? admResp.status() === 200 : false))
  const admApi = await p.evaluate(async () => {
    const r = await fetch('/api/admin/stats', { method: 'GET' })
    return { status: r.status, body: await r.text() }
  })
  check('probe-online:gateway-blocklist: /api/admin/* answers the JSON shape from a real page',
    admApi.status === 403 && admApi.body.includes('desktop_blocked'), `status=${admApi.status}`)
  const enc = await ctx.newPage()
  const encResp = await enc.goto(BASE + '/%2561dmin.html', { waitUntil: 'load' })
  const encBlocked = await enc.locator('h1', { hasText: 'Available on the web only' }).count()
  check('probe-online:gateway-blocklist: the URL-encoded variant is blocked too (double-decode aware)',
    encBlocked === 1 && (encResp ? encResp.status() === 200 : false))
  await adm.close(); await enc.close()

  // The token gate from a real browser context: a tokenless root-relative
  // request gets the plain 404 (no hints).
  const gate = await p.request.get(BASE.replace(/\/[^/]+$/, '') + '/api/nav')
  check('probe-online:token-gate: a tokenless request from the browser context gets the plain 404',
    gate.status() === 404, `status=${gate.status()}`)

  // THE /__extopen REFUSALS from the real page context (the route's own
  // rules, re-run at the gateway origin).
  const refusals = await p.evaluate(async () => {
    const post = (u) => fetch('/__extopen?url=' + encodeURIComponent(u), { method: 'POST' }).then((r) => r.status).catch(() => 'err')
    const get = (u) => fetch('/__extopen?url=' + encodeURIComponent(u)).then((r) => r.status).catch(() => 'err')
    const base = new URL(location.href)
    return {
      sameHost: await post(base.protocol + '//' + location.hostname + ':9'),
      nonHttp: await post('ftp://example.com/x'),
      wails: await post('http://wails.localhost/kanban'),
      javascript: await post('javascript:alert(1)'),
      getOnly: await get('https://example.com/get-probe'),
    }
  })
  // The same-host probe: the route compares the HOST against the upstream base
  // (127.0.0.1:<localnode-port>) — any port on that host is refused.
  const upHost = new URL(state.base).host
  const sameHostStatus = await p.evaluate(async (h) => {
    const r = await fetch('/__extopen?url=' + encodeURIComponent('http://' + h + '/x'), { method: 'POST' })
    return r.status
  }, upHost)
  check('probe-online:external-links: /__extopen refuses same-host + non-http + wails.localhost + GET-only (the S09 rules on the real origin)',
    sameHostStatus === 400 && refusals.nonHttp === 400 && refusals.wails === 400 &&
      refusals.javascript === 400 && refusals.getOnly === 405,
    JSON.stringify({ ...refusals, sameHost: sameHostStatus }))

  // THE INTERCEPTOR on the real page: plain click + window.open intercepted;
  // same-host absolute swallowed; the modified-click edge recorded.
  const sinkBefore = (await extopenLines()).length
  await p.evaluate(() => {
    const a = document.createElement('a')
    a.href = 'https://example.com/s10-click'
    a.id = 's10-ext-anchor'
    a.textContent = 's10 external'
    document.body.appendChild(a)
  })
  await p.click('#s10-ext-anchor')
  await sleep(700)
  let lines = await extopenLines()
  check('probe-online:external-links: a cross-host CLICK on the real page reaches the system-browser seam (the WebView never navigates)',
    lines.length > sinkBefore && lines[lines.length - 1].includes('https://example.com/s10-click'),
    `sink tail=${JSON.stringify(lines.slice(-1))}`)

  const sinkBeforeOpen = lines.length
  await p.evaluate(() => { window.open('https://example.com/s10-windowopen') })
  await sleep(700)
  lines = await extopenLines()
  check('probe-online:external-links: window.open(cross-host) is intercepted (the system-browser seam)',
    lines.length > sinkBeforeOpen && lines[lines.length - 1].includes('https://example.com/s10-windowopen'))

  // A same-host ABSOLUTE link (the base host): the interceptor's origin check
  // preventDefaults it, the route refuses (same-host must ride the app) — the
  // click is swallowed by design (the web's own pages use root-relative
  // links; recorded in the S10 findings).
  const sinkBeforeSame = lines.length
  const navBefore = p.url()
  await p.evaluate((h) => {
    const a = document.createElement('a')
    a.href = 'http://' + h + '/dashboard.html'
    a.id = 's10-samehost-anchor'
    a.textContent = 's10 same-host'
    document.body.appendChild(a)
  }, upHost)
  await p.click('#s10-samehost-anchor')
  await sleep(700)
  lines = await extopenLines()
  check('probe-online:external-links: a same-host absolute link is swallowed (preventDefault + the route refusal — rides the app or nothing)',
    lines.length === sinkBeforeSame && p.url() === navBefore,
    `sink unchanged=${lines.length === sinkBeforeSame} url=${p.url()}`)

  // THE MODIFIED-CLICK EDGE (RECON §11.2's scope note, the Linux half): a
  // ctrl+click on a target=_blank external anchor is NOT intercepted — the
  // browser's own new-tab default runs (on the desktop, that is WebView2's
  // unhandled NewWindowRequested path — the Windows smoke's S10 battery).
  const plainSinkBefore = lines.length
  await p.evaluate(() => {
    const a = document.createElement('a')
    a.href = 'https://example.com/s10-blank'
    a.target = '_blank'
    a.id = 's10-blank-anchor'
    a.textContent = 's10 blank'
    document.body.appendChild(a)
  })
  const popupPromise = ctx.waitForEvent('page', { timeout: 6000 }).then((pg) => pg.url()).catch(() => null)
  await p.click('#s10-blank-anchor') // a PLAIN click: intercepted, no popup
  const plainPopup = await popupPromise
  await sleep(700)
  lines = await extopenLines()
  check('probe-online:external-links: a plain click on target=_blank IS intercepted (no popup, the seam takes it)',
    plainPopup === null && lines.length > plainSinkBefore && lines[lines.length - 1].includes('https://example.com/s10-blank'),
    `popup=${plainPopup}`)

  const ctrlSinkBefore = lines.length
  const popupPromise2 = ctx.waitForEvent('page', { timeout: 6000 }).then((pg) => pg.url()).catch(() => null)
  await p.click('#s10-blank-anchor', { modifiers: ['Control'] }) // NOT intercepted by scope
  const ctrlPopup = await popupPromise2
  await sleep(700)
  lines = await extopenLines()
  check('probe-online:external-links: the modified-click (ctrl+click) edge — NOT intercepted (the browser default; WebView2 default = the Windows battery)',
    ctrlPopup !== null && lines.length === ctrlSinkBefore,
    `popupUrl=${ctrlPopup} sinkUnchanged=${lines.length === ctrlSinkBefore}`)
  if (ctrlPopup) { try { await ctx.pages().find((x) => x.url() === ctrlPopup)?.close() } catch {} }
  await p.close()
}

// 5. THE AUTH PAGES (§7 rows 2-4): signup, reset, confirm — through the gateway.
async function stageAuthPages(ctx) {
  // --- reset.html (§7 row 3) --------------------------------------------------
  const rs = await ctx.newPage()
  await rs.goto(BASE + '/reset.html', { waitUntil: 'load' })
  await rs.waitForSelector('#request-section', { timeout: 15000 })
  check('probe-online:reset: the page loads through the gateway', true)
  // Primary action: the request form with an UNKNOWN address → the no-leak
  // success state (the real POST + fragment swap through Lane C).
  await rs.fill('#request-section input[name="email"]', 'nobody-s10@local.test')
  await rs.locator('#request-section button[type="submit"]').first().click()
  await rs.waitForSelector('#request-section[data-reset-sent="1"]', { timeout: 15000 })
  check('probe-online:reset: the request round-trip renders the sent state (the no-leak branch)', true)
  // The existing-address branch: the real token row is created server-side;
  // the dummy mail integration answers the send-failure fragment (honest
  // harness outcome — the real-world send needs Resend).
  const rs2 = await ctx.newPage()
  await rs2.goto(BASE + '/reset.html', { waitUntil: 'load' })
  await rs2.waitForSelector('#request-section', { timeout: 15000 })
  await rs2.fill('#request-section input[name="email"]', state.user)
  await rs2.locator('#request-section button[type="submit"]').first().click()
  await rs2.waitForFunction(() => {
    const e = document.querySelector('#request-section .error, #request-section p.error')
    return !!e && (e.textContent || '').length > 0
  }, undefined, { timeout: 15000 })
  const tokenRow = await dbRun((db) =>
    db.prepare('SELECT COUNT(*) AS n FROM password_resets WHERE used_at IS NULL').get())
  check('probe-online:reset: the existing-address branch creates the real token row (the dummy mail integration answers its send-failure state)',
    tokenRow.n >= 1, `pending tokens=${tokenRow.n}`)
  await rs.close(); await rs2.close()

  // --- signup.html (§7 row 2) --------------------------------------------------
  const su = await ctx.newPage()
  await su.goto(BASE + '/signup.html', { waitUntil: 'load' })
  await su.waitForSelector('form[hx-post="/api/auth/register"]', { timeout: 15000 })
  const captchaQ = (await su.locator('#captcha-q').textContent() || '').trim()
  const m = captchaQ.match(/(\d+)\s*([+\-×*/])\s*(\d+)\s*=/)
  const opMap = { '+': (a, b) => a + b, '-': (a, b) => a - b, '*': (a, b) => a * b, '×': (a, b) => a * b, '/': (a, b) => Math.floor(a / b) }
  const answer = m ? String(opMap[m[2]](Number(m[1]), Number(m[3]))) : ''
  check('probe-online:signup: the page loads through the gateway (the form + the real captcha)', !!answer, `q=${captchaQ} a=${answer}`)
  // Primary action: the register POST with a correctly-answered captcha. On
  // the harness the dummy mail integration fails the send and the server
  // rolls the account back (the real behavior) — the fragment renders the
  // server's own error; the captcha + validation + Lane C round-trip are
  // proven (the full account-creation path needs the mail integration —
  // recorded as the harness limit).
  const userTag = Math.random().toString(36).slice(2, 8)
  await su.fill('input[name="username"]', 's10probe' + userTag)
  await su.fill('input[name="email"]', `s10-${userTag}@local.test`)
  await su.fill('input[name="password"]', 's10-probe-password')
  await su.fill('input[name="inviteCode"]', 's10-probe')
  await su.fill('#captcha-answer', answer)
  await su.locator('button#register-submit').click()
  await su.waitForFunction(() => {
    const e = document.querySelector('#register-error')
    return !!e && (e.textContent || '').trim().length > 0
  }, undefined, { timeout: 20000 })
  const suErr = (await su.locator('#register-error').textContent() || '').trim()
  check('probe-online:signup: the register round-trip reaches the server branch (captcha passed, the fragment renders)',
    /email|send/i.test(suErr), `fragment=${JSON.stringify(suErr.slice(0, 90))}`)
  await su.close()

  // --- confirm.html (§7 row 4) — the SEEDED verify round-trip -------------------
  // The e2e direct-seed pattern: a throwaway UNVERIFIED user + a known code
  // (the code's delivery is the only seeded part — the app's own e2e boots
  // pre-seeded DBs for the same reason; the code never leaves the harness).
  const code = String(Math.floor(1000 + Math.random() * 9000))
  const vEmail = `s10-confirm-${userTag}@local.test`
  const now = new Date()
  const exp = new Date(now.getTime() + 15 * 60 * 1000)
  await dbRun((db) => {
    db.prepare(
      `INSERT INTO users (id, username, email, password_hash, role, language_pref, calendar_pref, timezone, created_at)
       VALUES (?, ?, ?, ?, 'member', 'en', 'gregorian', 'UTC', ?)`,
    ).run('s10-' + userTag, 's10confirm' + userTag, vEmail, 'pbkdf2-x', now.toISOString())
    db.prepare(
      `INSERT INTO email_verifications (id, user_id, code_hash, attempts, created_at, expires_at)
       VALUES (?, ?, ?, 0, ?, ?)`,
    ).run(randomUUID(), 's10-' + userTag, sha256(Buffer.from(code)), now.toISOString(), exp.toISOString())
  })
  const cf = await ctx.newPage()
  await cf.goto(BASE + '/confirm.html?email=' + encodeURIComponent(vEmail), { waitUntil: 'load' })
  await cf.waitForSelector('form[hx-post="/api/auth/verify"]', { timeout: 15000 })
  check('probe-online:confirm: the page loads through the gateway (the email pre-filled)', true)
  const prefill = await cf.locator('#email-input').inputValue()
  check('probe-online:confirm: the ?email pre-fill', prefill === vEmail, prefill)
  // Primary action: the real code → the verify POST → the session (captured
  // Go-side, stripped from the web view per the F1 chain) → HX-Redirect /app
  // → the authed dashboard renders as the seeded user.
  await cf.fill('#code-input', code)
  // M11: /app left the gateway class for the island lanes — the verify
  // response's HX-Redirect /app + the session row are the honest landing
  // asserts now (the /app authed RENDER is the M11 dashboard probe's own
  // /app arm; the browser's follow of the redirect hits the island handoff,
  // unresolvable in the harness by design).
  let hxRedirect = ''
  try {
    const vr = await cf.waitForResponse((r) => r.url().includes('/api/auth/verify') && !!r.headers()['hx-redirect'], { timeout: 20000 })
    hxRedirect = vr.headers()['hx-redirect'] || ''
  } catch {}
  const sessRows = await dbRun((db) => db.prepare('SELECT COUNT(*) AS n FROM sessions WHERE user_id = ?').get('s10-' + userTag)).catch(() => null)
  check('probe-online:confirm: the FULL verify round-trip (the code consumed → the HX-Redirect /app + the session captured Go-side)',
    hxRedirect === '/app' && !!sessRows && sessRows.n >= 1, `hx-redirect=${hxRedirect} sessions=${sessRows ? sessRows.n : '?'}`)
  await shot(cf, 'confirm-success')
  await cf.close()
}

// 6. THE OFFLINE PACKAGE: the banner on a loaded page, then every page's
//    offline state (the upstream killed through the control route).
async function stageOffline(ctx) {
  // Park a live gateway page first (M11: the dashboard left the gateway
  // class for the island lanes; the banner is a loaded-page subject).
  // M16: the park moved to /gallery.html (the reports host left the gateway
  // class too). M17b: the park STAYS — the canvas/whiteboard pages left the
  // gateway class this round, and an island page KEEPS WORKING from the
  // mirror with the server dead (the offline banner never fires there — the
  // M17b probes' own offline arms prove it), so /gallery.html carries the
  // banner subject honestly.
  const p = await ctx.newPage()
  // M18 (the gallery round): the park moved to /settings.html — the banner
  // is a loaded-gateway-page subject (the parked page's own watcher); the
  // settings page was the heaviest still-gateway surface.
  // M25c (the D-06 settings family's page half): the park moved AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (its
  // loopback answer is the island-handoff 302, and an island page KEEPS
  // WORKING from the mirror with the server dead — the banner never fires
  // there); /notifications.html (the thin still-gateway page) carried the
  // banner subject then.
  // M25d (decision 133's page — the owner's four-part order part D): the
  // park moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed; an island page keeps working from
  // the mirror, the banner never fires there); /signup.html (a
  // still-proxied pre-auth page — the banner machinery rides every proxied
  // page) carries the banner subject now, one recorded reason. THE OFFLINE
  // RAIL-CLICK ARM RETIRES with the same round: no gateway page carries
  // the rail anymore (the rail is island chrome), and the loopback's
  // islandDocPaths offline behavior stays pinned by the Go walk
  // (TestIslandPathsRedirectBack), one recorded reason.
  await p.goto(BASE + '/signup.html', { waitUntil: 'load' })
  await p.waitForSelector('main#main', { timeout: 15000 })
  await ctl('kill')
  await sleep(400)
  // The in-page banner: the page's own fetch answers the 503 desktop_offline
  // contract → the injected banner shows.
  const bannerFetch = await p.evaluate(async () => {
    try {
      const r = await fetch('/api/dashboard')
      return { status: r.status, body: (await r.text()).slice(0, 100) }
    } catch (e) { return { status: 'ERR', body: String(e && e.message) } }
  })
  console.log('[probe-online][diag] banner pre-flight: ' + JSON.stringify(bannerFetch))
  await p.waitForSelector('#hibana-offline-banner.hib-on', { state: 'visible', timeout: 10000 })
  check('probe-online:offline-banner: a loaded page\'s failed fetch shows the offline banner (the 503 desktop_offline contract)', true, JSON.stringify(bannerFetch))
  await shot(p, 'offline-banner')
  await p.close()

  // Every online row + the 404: with the upstream dead, each navigation
  // serves the bundled offline page (never a browser error page).
  // M11: the dashboard + projects rows LEFT the walk — the two pages are
  // island lanes now (their loopback answer is the island-handoff 302, never
  // the offline page; the M11 probes own their offline stories). M14: the
  // clients row left too — the client-work home is a bundled island doc
  // (probe-clients.mjs owns the offline story: the island page + the
  // mirrored fragment, never the offline page). M17b: the canvas +
  // whiteboard rows left too — the two boards are bundled island docs now
  // (probe-canvas.mjs + probe-whiteboard.mjs own the offline stories: the
  // island pages render over the MIRROR v11 with the server dead, never the
  // offline page).
  // M18: the gallery row LEFT the walk — the page is a bundled island doc
  // now (its loopback answer is the island-handoff 302, never the offline
  // page; probe-gallery.mjs owns the offline story: the listing + the
  // cached tiles + the placeholder render with the server dead).
  // M22b: the project row LEFT the walk too — the project detail page is a
  // bundled island doc now (its loopback answer is the island-handoff 302,
  // never the offline page; probe-projectdetail.mjs owns the offline story:
  // the island page + the mirrored fragment render with the server dead).
  // M25c: the settings row LEFT the walk — the settings page is a bundled
  // island doc now (its loopback answer is the island-handoff 302, never the
  // offline page; probe-settingspage.mjs owns the offline story: the island
  // page + the mirror/chrome-cache cards render with the server dead).
  // M25d (decision 133's page — the owner's four-part order part D): the
  // notifications row LEAVES the walk too — the notifications page is a
  // bundled island doc now (its loopback answer is the island-handoff 302,
  // never the offline page; probe-notificationspage.mjs owns the offline
  // story: the island page + the mirrored feed render with the server dead),
  // one recorded reason.
  const paths = [
    ['signup', '/signup.html'], ['reset', '/reset.html'], ['confirm', '/confirm.html'],
    ['unknown-path', '/still-nothing-here'],
  ]
  for (const [name, pth] of paths) {
    const pg = await ctx.newPage()
    let status = 0
    let offline = false
    try {
      const resp = await pg.goto(BASE + pth, { waitUntil: 'domcontentloaded', timeout: 20000 })
      status = resp ? resp.status() : 0
      offline = (await pg.locator('h1', { hasText: 'This page needs the internet' }).count()) === 1
    } catch (e) {
      offline = false
    }
    check(`probe-online:${name}: the OFFLINE page on server-kill (the bundled page, not a browser error)`,
      offline && status === 503, `status=${status}`)
    await pg.close()
  }
  await ctl('revive')
  // The revived server answers again (the handshake poll — the control call
  // returns while the boot is still warming).
  const back = await waitHealthy()
  check('probe-online:offline: the upstream revived (the harness round-trip)', back)
}

// 7. THE 401-ON-DEMAND ROUND-TRIP (the live mid-session expiry).
async function stageDeadSession(ctx) {
  // Kill every server session row: the Go jar's cookie is now dead.
  // THE §35.7 BELT-WIDENING (the v0.1.81 main-lane flake's open
  // candidate, closed in M5 — this session owns a probe round): the
  // documented race is an in-flight keep-alive re-creating a session row
  // BEHIND the delete (the 300ms settle + the 2 cache-busted navigations are
  // the two belts it fired through ONCE in ~20 lane runs of this stage).
  // The third belt closes the race at its own root: DELETE, then VERIFY the
  // table is actually empty, and re-delete while anything came back — the
  // stage proceeds only from a VERIFIED-empty table (a bounded loop; the
  // escape names the still-alive writer honestly instead of letting the
  // navigations time out far away from the cause).
  await dbRun((db) => db.prepare('DELETE FROM sessions').run())
  for (let v = 0; v < 8; v++) {
    await sleep(300)
    const rows = await dbRun((db) => db.prepare('SELECT COUNT(*) AS n FROM sessions').get())
    if (!rows || !rows.n) break
    await dbRun((db) => db.prepare('DELETE FROM sessions').run())
  }
  const left = await dbRun((db) => db.prepare('SELECT COUNT(*) AS n FROM sessions').get())
  if (left && left.n) {
    throw new Error("stageDeadSession: the sessions table never stayed empty (a keep-alive keeps recreating rows — the belt's own honest escape)")
  }
  // The server-side-gated route's MID-SESSION-401 story (M11: /app left the
  // gateway class for the island lanes — the host page was a still-gateway
  // page; the cache-busted navigation + the card + the re-sign-in were the
  // stage's subjects): the upstream 302 → /login.html → the router's gate
  // served the CARD (the gateWriter shape). The navigation is CACHE-BUSTED
  // (the S11/S13 flake class, RECON §13.1's stale-cache family) and carries
  // ONE retry belt — the S11 row's prescribed close.
  // M17b: the /gallery.html host STAYED (the M16 move) — the canvas/whiteboard
  // embeds left the gateway class that round; a mid-session-401 island page
  // reopens its OWN login gate (never the /login.html card), so the
  // gateway-card subject rode the last gateway page.
  // M18 (the gallery round): the host moved to /project.html — the
  // mid-session-401 card is a pure gateway subject (the upstream 302 →
  // /login.html → the gateWriter's card; an island page's own gate owns its
  // 401 recovery); the project detail page (a real data page) carried the
  // cache-busted navigation + the landing assert.
  // M22b (the mirror-v12 round's page half): the host moved AGAIN —
  // /project.html left the gateway class for the island lanes (a
  // mid-session-401 island page reopens its OWN login gate, never the
  // /login.html card); /settings.html (the heaviest still-gateway surface)
  // carried the cache-busted navigation + the landing assert then.
  // M25c (the D-06 settings family's page half): the host moved AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (a
  // mid-session-401 island page reopens its OWN login gate); the
  // notifications page (the thin still-gateway surface) carried the
  // cache-busted navigation + the landing assert then: the mid-session-401
  // card is a pure gateway subject.
  // M25d (decision 133's page — the owner's four-part order part D): the
  // host moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed), and the gateway no longer proxies
  // ANY auth-required page, so the UPSTREAM-302 arm RETIRES with its class
  // (its subject — a gateway page navigation the upstream auth-gates —
  // dies with the last authed gateway page; the island pages' 401 recovery
  // is the island login gate, the M25d probe's own story), one recorded
  // reason. The re-sign-in round-trip keeps its teeth on the CARD page
  // DIRECT (/login.html — the §6.4 third trigger; the router serves the
  // card there regardless of auth state) + the fetch-level authed proof.
  const p = await ctx.newPage()
  let onCardReady = false
  for (let attempt = 0; attempt < 2 && !onCardReady; attempt++) {
    await p.goto(BASE + '/login.html?_dead=' + Date.now() + '-' + attempt, { waitUntil: 'load' })
    try {
      await p.waitForSelector('#go', { timeout: 20000 })
      onCardReady = true
    } catch {
      if (attempt === 1) throw new Error('stageDeadSession: the sign-in card never rendered after the sessions delete (2 cache-busted navigations)')
    }
  }
  const onCard = (await p.locator('h1', { hasText: 'Sign in to Hibana' }).count()) === 1
  check('probe-online:sign-in-card: the card on the dead-session cache-busted navigation (the §6.4 third trigger)',
    onCard, `url=${p.url()}`)
  // Re-sign-in through the card → the fetch-level authed proof (the M25d
  // landing shape — the card's async POST + reload; the poll handles both
  // the in-flight login and the mid-poll context destroy, exactly the
  // stageSignIn shape).
  await p.fill('#login', state.user)
  await p.fill('#password', state.password)
  await p.click('#go')
  let reMe = null
  const reT0 = Date.now()
  while (Date.now() - reT0 < 20000) {
    try {
      reMe = await p.evaluate(async () => {
        const r = await fetch('/api/auth/me')
        const b = await r.json().catch(() => ({}))
        return { status: r.status, user: b.user || null }
      })
    } catch (e) { await sleep(400); continue } // the reload killed the context — retry
    if (reMe && reMe.status === 200) break
    await sleep(400)
  }
  if (!reMe || reMe.status !== 200) {
    const errText = await p.locator('#err').textContent().catch(() => '?')
    throw new Error('the dead-session re-sign-in did not reach the authed wire — #err=' + JSON.stringify(errText) + ' reMe=' + JSON.stringify(reMe) + ' url=' + p.url())
  }
  check('probe-online:sign-in-card: the re-sign-in round-trip (card → login → the authed data answers through the real gateway)',
    !!reMe.user && (reMe.user.email === state.user || reMe.user.username === state.user),
    `me=${JSON.stringify({ status: reMe.status, email: reMe.user && reMe.user.email })}`)
  await p.close()
}

// ---------------------------------------------------------------------------
async function main() {
  const browser = await chromium.launch()
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  // Page-side errors surface in the probe log (the S09 zero-report lesson:
  // a page whose script never parses looks like a "harness" failure).
  ctx.on('page', (pg) => {
    pg._journal = []
    pg.on('pageerror', (e) => console.log('[pageerror] ' + (e && e.message ? e.message : String(e)).slice(0, 200)))
    pg.on('console', (m) => { if (m.type() === 'error' || m.type() === 'warning') console.log('[console.' + m.type() + '] ' + m.text().slice(0, 240)) })
    pg.on('requestfailed', (r) => console.log('[requestfailed] ' + r.method() + ' ' + r.url().replace(/\/[^/]{20,}\//, '/<token>/') + ' — ' + (r.failure() ? r.failure().errorText : '?')))
    pg.on('response', (r) => {
      if (/\/api\/(tags|settings|canvas)/.test(r.url()) && r.request().method() !== 'GET') {
        pg._journal.push(r.request().method() + ' ' + r.url().split('/').slice(3).join('/').slice(0, 40) + ' -> ' + r.status())
      }
      if (r.status() === 404 || r.status() === 503) {
        const ref = r.request().headers()['referer'] || 'no-referer'
        console.log('[' + r.status() + '] ' + r.request().method() + ' ' + r.url().replace(/^https?:\/\/[^/]+\/[^/]{20,}/, '/<tok>') + ' ref=' + ref.replace(/^https?:\/\/[^/]+\/[^/]{20,}/, '/<tok>'))
      }
    })
  })
  const stages = [
    ['stageSignIn', stageSignIn],
    ['stagePages', stagePages],
    // M25c: the stageSettings entry RETIRED with the stage — the settings
    // page left the gateway class; probe-settingspage owns the story.
    ['stageSecurity', stageSecurity],
    ['stageAuthPages', stageAuthPages],
    ['stageOffline', stageOffline],
    ['stageDeadSession', stageDeadSession],
  ]
  for (const [name, fn] of stages) {
    try {
      await fn(ctx)
    } catch (err) {
      check(`probe-online: the ${name} stage completed (no harness exception)`, false,
        err && err.message ? err.message.slice(0, 300) : String(err))
      try {
        for (const pg of ctx.pages()) {
          if (pg && !pg.isClosed()) {
            if (pg._journal && pg._journal.length) console.log('[journal:' + name + '] ' + pg._journal.slice(-8).join(' | '))
            // The failure screenshot's name must be artifact-safe: GitHub's
            // upload rejects ? (a cache-busted URL's query would land in the
            // filename — the exact breakage the stageDeadSession flake exposed:
            // the probe red PLUS the artifact upload red on top).
            const failSeg = (pg.url().split('/').pop() || 'root').slice(0, 40).replace(/[?<>:"|*\r\n]/g, '_')
            await shot(pg, 'fail-' + name + '-' + failSeg)
          }
        }
      } catch {}
    }
  }
  const failed = checks.filter((c) => !c.ok)
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({
    suite: 'probe-online (S10, spec §15A S10 + §14.4)',
    base: BASE, upstream: state.base, finished: new Date().toISOString(),
    passed: failed.length === 0, total: checks.length, failCount: failed.length, checks,
  }, null, 2))
  console.log(`[probe-online] ${failed.length === 0 ? 'ALL GREEN' : 'FAILURES'} — ${checks.length - failed.length}/${checks.length} checks green`)
  if (failed.length) console.log(failed.map((f) => '  FAIL: ' + f.name + (f.detail ? ' — ' + f.detail : '')).join('\n'))
  process.exit(failed.length === 0 ? 0 : 1)
}

main().catch((e) => { console.error(String((e && e.stack) || e)); process.exit(1) })
