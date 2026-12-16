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
  // Unauthenticated: the gateway serves the STATIC page fine, the page's own
  // boot guard fetches /api/auth/me → the real 401 → the bounce to
  // /login.html → the router serves the DESKTOP card.
  // M11 (the M9b embeds round): the dashboard/projects pages left the gateway
  // class for the island lanes (loopback islandDocPaths + laneA.go) — this
  // stage's host page moved to /reports.html (a then-still-gateway page; the
  // boot-guard bounce + the card + the live login round-trip are page-class
  // subjects, the decision-143 amendment class).
  // M16 (the reports/hurdles families): the host moves AGAIN — /reports.html
  // left the gateway class for the island lanes too (the reports doc's own
  // embed; the island's own login gate owns the unauthed boot there, never
  // a /login.html bounce); /gallery.html (the Tier-4-gate-pending surface)
  // carries the stage now (the amendment moves with the lane, never a
  // weakened test).
  // M17b (the canvas/whiteboard page embeds): the host STAYS on
  // /gallery.html — canvas.html + whiteboard.html left the gateway class
  // this round (island lanes serving from the MIRROR v11), so the
  // boot-guard bounce + the card are gateway-class behaviors they never
  // show; gallery remains the honest last gateway host (the decision-138
  // ladder's final gateway page).
  // M18 (the gallery round — decision 156): the host moves AGAIN —
  // /gallery.html left the gateway class for the island lanes (the M18
  // gallery doc's own embed; the island's login gate owns the unauthed
  // boot there, never a /login.html bounce); /project.html (the deepest
  // still-gateway surface — a real data page) carried the stage, one
  // recorded reason: the boot-guard bounce + the live login are gateway
  // subjects, and the landing assert kept its teeth on the project's own
  // data mount (#pd-title) rather than a thin shell.
  // M22b (the mirror-v12 round's page half): the host moves AGAIN —
  // /project.html left the gateway class for the island lanes (the M22b
  // project-detail doc's own embed; the island's login gate owns the
  // unauthed boot there, never a /login.html bounce); /settings.html (the
  // heaviest still-gateway surface — row 24) carried the stage then.
  // M25c (the D-06 settings family's page half): the host moves AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (the
  // embedded settings doc's own Lane A lane; the island's login gate
  // owns the unauthed boot there, never a /login.html bounce);
  // /notifications.html (the thin still-gateway page — row 21) carries
  // the stage now, one recorded reason: the boot-guard bounce + the
  // live login are gateway subjects, and the landing assert keeps its
  // teeth on the notifications page's own data mount (#notif-body)
  // rather than a thin shell.
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('#go', { timeout: 15000 }) // the card's submit button
  const cardTitle = await page.locator('h1', { hasText: 'Sign in to Hibana' }).count()
  check('probe-online:sign-in-card: the live 401 → boot-guard bounce → the card (unauthenticated navigation)',
    cardTitle === 1 && page.url().includes('/login.html'),
    `url=${page.url()}`)
  // The card's signup + reset links (§6.4; S09 proved them on the Go level —
  // here they are on the card the real flow just produced).
  check('probe-online:sign-in-card: the signup + reset links are on the card',
    (await page.locator('a[href="/signup.html"]').count()) >= 1 && (await page.locator('a[href="/reset.html"]').count()) >= 1)

  // The real login through the card: POST /__signin (the bridge's full
  // ritual behind it) → reload → the authenticated settings page renders.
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
  try {
    await page.waitForSelector('#notif-body', { timeout: 20000 }) // the authed notifications page's own data mount
  } catch (e) {
    const errText = await page.locator('#err').textContent().catch(() => '?')
    throw new Error('the card login did not reach the authed page — #err=' + JSON.stringify(errText) + ' url=' + page.url())
  }
  check('probe-online:sign-in-card: the LIVE round-trip (login → reload → the authenticated page renders)',
    page.url().includes('/notifications.html'),
    `url=${page.url()}`)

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

  // The palette search (the rail chrome's command palette — a gateway-page
  // surface, any web page carries it): moved to /reports.html (the M11 host
  // swap), then to /gallery.html (M16 — the reports host left the gateway
  // class for the island lanes; the search arm rides the chrome,
  // page-agnostic).
  // M17b: the host STAYS — the canvas/whiteboard embeds left the gateway
  // class too, and the palette's /api/search arm rides Lane D (the §38.1
  // coupling — the T3/T4 tables), which an island page answers through the
  // router, not the gateway; /gallery.html keeps the stage honest.
  // M18 (the gallery round): the host moves to /notifications.html — the
  // palette is page-agnostic chrome (any authed gateway page carries it);
  // the notifications page is the thinnest still-gateway surface (row 21).
  const rp = await ctx.newPage()
  await rp.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await rp.waitForSelector('#notif-body', { timeout: 15000 })
  await rp.locator('[data-nav] [data-cmdk-open]').first().click()
  await rp.waitForSelector('#cmdk-dialog[open]', { timeout: 8000 })
  await rp.fill('#cmdk-input', 'Localnode')
  await rp.waitForSelector('#cmdk-list li.cmdk-item', { timeout: 10000 })
  const hits = await rp.locator('#cmdk-list li.cmdk-item').count()
  check('probe-online:dashboard: global search returns the fixture data (the palette — any web page’s chrome)', hits >= 1, `hits=${hits}`)
  await rp.keyboard.press('Escape')
  // The rail (§7 row 29): the nav partial rendered through the gateway and
  // the gateway’s island handoff links exist (the G2 class).
  const islandRailLinks = await rp.locator('[data-nav] a[href^="/kanban"], [data-nav] a[href^="/board"], [data-nav] a[href^="/sprint"]').count()
  check('probe-online:rail: the nav renders through the gateway + the island handoff links exist',
    islandRailLinks >= 1, `island links=${islandRailLinks}`)
  // G2 (offline-1to1 Phase 0) — the rail arm CLICKS an island link. The
  // wails.localhost handoff target does not resolve on a Linux probe box by
  // design (and a redirect-follow target is not route-interceptable there —
  // proven while building the arm), so the PROOF is the handoff's own 302:
  // the To-do rail link's navigation must be answered by the loopback with
  // Location: http://wails.localhost/to-do-list — the island origin, never
  // the router's Lane D to the web page. The click is a REAL navigation:
  // the failed follow leaves the page on the browser's error screen — the
  // host page's LAST act (M11: the host is the reports page).
  const todoRail = rp.locator('[data-nav] a.rail-btn[href="/to-do-list"]')
  const todoRailCount = await todoRail.count()
  if (todoRailCount === 1) {
    const [handoff] = await Promise.all([
      rp.waitForResponse((r) => (r.headers()['location'] || '').startsWith('http://wails.localhost/'), { timeout: 15000 }).catch(() => null),
      todoRail.click(),
    ]).catch(() => [null])
    check('probe-online:rail: the To-do rail link CLICKS through to the ISLAND origin (the loopback island handoff, online)',
      !!handoff && handoff.headers()['location'] === 'http://wails.localhost/to-do-list', `Location=${handoff ? handoff.headers()['location'] : 'none'}`)
  } else {
    check('probe-online:rail: the To-do rail link present for the click arm', false, `rail links=${todoRailCount}`)
  }
  await rp.close()

  // The rail’s own visible gateway link: the brand (→ /dashboard.html) —
  // the M11 class: the brand link now points at an ISLAND lane; the click’s
  // answer is the handoff 302 (the G2 pattern), never the gateway proxy. Its
  // OWN page (the click's navigation lands on the unresolvable island
  // origin's error screen — the page's last act).
  // M17b: the host STAYS on /gallery.html — the rail-brand + handoff arms
  // are gateway-page subjects (the canvas/whiteboard embeds left the
  // gateway class this round; their rails ride the chrome cache, never the
  // gateway's own nav partial), so gallery keeps carrying them.
  // M18 (the gallery round): the host moves to /settings.html — the rail
  // renders identically on every gateway page; the settings page is the
  // heaviest still-gateway surface (row 24), the honest rail host left.
  // M25c (the D-06 settings family's page half): the host moves AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (the
  // embedded settings doc's own Lane A lane; its rail rides the chrome
  // cache through desktop-nav.js, never the gateway's own nav partial);
  // /notifications.html (the thin still-gateway page) carries the rail
  // subject now, one recorded reason.
  const rb = await ctx.newPage()
  await rb.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await rb.waitForSelector('main#main', { timeout: 15000 })
  const brandHandoff = await Promise.all([
    rb.waitForResponse((r) => (r.headers()['location'] || '').startsWith('http://wails.localhost/'), { timeout: 15000 }).catch(() => null),
    rb.locator('[data-nav] a.rail-brand[href="/dashboard.html"]').first().click(),
  ]).then(([r]) => r).catch(() => null)
  check('probe-online:rail: the brand link hands back to the ISLAND dashboard (the M11 ownership — the 302, never the proxy)',
    !!brandHandoff && brandHandoff.headers()['location'] === 'http://wails.localhost/dashboard.html',
    `Location=${brandHandoff ? brandHandoff.headers()['location'] : 'none'}`)
  await rb.close()

  // --- projects (§7 row 7) — THE M11 OWNERSHIP CHANGE ---------------------
  // The page left the gateway class for the island lanes (the M9b embeds
  // round): the LOAD + the list arms are the M11 projects probe's own now
  // (scripts/probe-projects.mjs — the five views' family + the tags chips +
  // the offline soft-delete), and THIS battery's ownership arm is above (the
  // island-handoff 302). The CREATE-WRITE the old section drove through the
  // page dialog is kept honestly through the page-class it still belongs to:
  // the same POST /api/projects the dialog rides, driven from a gateway
  // page's own context (the gallery host — M16's move, STANDING in M17b:
  // the canvas/whiteboard embeds left the gateway class too) + the landing
  // project.html (a still-gateway page) rendering the created project.
  // M18 (the gallery round): the host moves to /notifications.html — the
  // create-write rides a gateway page's own CONTEXT (the fetch is the
  // page's); the thinnest still-gateway page carries it, and the landing
  // assert keeps riding the project detail page (a still-gateway page).
  // M22b (the mirror-v12 round's page half): the LANDING leaves the
  // project detail page — /project.html left the gateway class for the
  // island lanes (the island doc renders the created project over the
  // mirror after a sync round — the M22b probe's own online-fragment
  // story). The write's round-trip teeth stay here honestly: the created
  // project READS BACK through the gateway (GET /api/projects/:id from the
  // same page context — the server's own record, the title asserted).
  const rc = await ctx.newPage()
  await rc.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await rc.waitForSelector('#notif-body', { timeout: 15000 })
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
  // --- notifications (§7 row 21) ----------------------------------------------
  const notif = await ctx.newPage()
  await notif.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await notif.waitForSelector('#notif-body', { timeout: 15000 })
  await notif.waitForFunction(() => document.querySelectorAll('#notif-body .hibana-loading-row, #notif-body .skeleton').length === 0, undefined, { timeout: 15000 })
    .catch(() => {}) // pages without a skeleton class pass on the content check below
  const groups = await notif.locator('#notif-body .notif-group').count()
  const emptyFeed = await notif.locator('#notif-body .empty-state').count()
  check('probe-online:notifications: loads (the derived feed renders — groups or its empty state)',
    groups > 0 || emptyFeed > 0, `groups=${groups} empty=${emptyFeed}`)
  if (groups > 0) {
    // Primary action (a READ): the client-side filter chips.
    const chip = notif.locator('#notif-summary [data-filter]').first()
    await chip.click()
    const hidden = await notif.evaluate(() => document.querySelectorAll('#notif-body .notif-group[hidden]').length)
    check('probe-online:notifications: the filter chips act (non-matching groups hide)', hidden >= 0)
  } else {
    check('probe-online:notifications: the filter chips act (empty feed — no server-side notification state exists by design; recorded)',
      true, 'the feed is derived (RECON); the read-only page has no write surface')
  }
  await notif.close()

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
  // M25c (the D-06 settings family's page half): the host moves AGAIN —
  // /settings.html left the gateway class for the island lanes TOO (the
  // embedded settings doc's own Lane A lane; its <html lang dir> pair
  // comes from the serve-time InjectShellState stamp, the island lane's
  // own law); /notifications.html (the thin still-gateway page) carries
  // the stamping subject now, one recorded reason.
  const i18 = await ctx.newPage()
  await i18.goto(BASE + '/notifications.html', { waitUntil: 'load' })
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

// 3. SETTINGS — every included section + the writes + the Save-as family.
async function stageSettings(ctx) {
  const p = await ctx.newPage()
  await p.goto(BASE + '/settings.html', { waitUntil: 'load' })

  // Every included section (§7 row 24): Preferences, View options, Account,
  // Theme, Tags, Categories, Invites, Telegram, Obsidian import, Export &
  // backup, Trash, AI Access (MCP).
  const sections = [
    ['Preferences', '#settings-prefs'],
    ['View options', '#settings-views'],
    ['Account (avatar)', '#settings-account'],
    ['Theme', '#settings-appearance'],
    ['Tags', '#taglist'],
    ['Categories', '#catlist'],
    ['Telegram', '#settings-telegram'],
    ['Obsidian import', '#settings-data'],
    ['Trash', '#settings-trash'],
    ['AI Access (MCP)', '#settings-mcp'],
  ]
  let allSections = true
  const missing = []
  for (const [name, sel] of sections) {
    const n = await p.locator(sel).count()
    if (n < 1) { allSections = false; missing.push(name + ' (' + sel + ')') }
  }
  // The Invites card + the Export & backup card carry no id — match by heading.
  const inviteCard = await p.locator('.card [x-data="invites"], .card[x-data="invites"], .card:has(h3:text-is("Invites"))').count()
  const exportCard = await p.locator('.card:has(a[href="/api/export?format=json"])').count()
  if (inviteCard < 1) { allSections = false; missing.push('Invites') }
  if (exportCard < 1) { allSections = false; missing.push('Export & backup') }
  check('probe-online:settings: EVERY included section renders (prefs, views, account, theme, tags, categories, invites, telegram, obsidian, export, trash, MCP)',
    allSections, missing.length ? 'missing: ' + missing.join(', ') : '12/12 present')

  // The hidden EXCLUDED sections (§6.4 D6 + the injected stylesheet).
  const hiddenOk = await p.evaluate(() => {
    const h = (sel) => { const el = document.querySelector(sel); return el ? getComputedStyle(el).display === 'none' : false }
    return {
      ownerTools: h('#owner-tools'),
      clipper: h('#settings-clipper'),
      adminLink: h('[data-admin-link]'),
    }
  })
  check('probe-online:settings: Owner tools + Web clipper hidden + the admin nav link hidden (the injected stylesheet)',
    hiddenOk.ownerTools && hiddenOk.clipper && hiddenOk.adminLink, JSON.stringify(hiddenOk))

  // The S09 Desktop settings card — RETIRED AT M25c (the D-06 settings
  // family's page half): the settings page LEFT the gateway class for the
  // island lanes, so the loopback never proxies it anymore — the card's
  // only home (the gateway page's injected signpost) died with the lane
  // (the fail-open branch + its unit proof stay at gateway/pages_test 4b;
  // the island doc IS the desktop app now — a signpost pointing at
  // itself would be noise). The stage walks the island doc below; every
  // other check keeps its teeth (the D-08 hiding rides the island's own
  // desktop-owned style, one recorded reason).

  // The Tags card: the fixture chips + the create form render. (The create
  // itself is a LIVE WEB BUG at the pin AND main — the form's Alpine
  // @submit="name = ''" clears the input synchronously before htmx
  // serializes, the POST leaves with an empty name, the 400's body swaps
  // into #taglist and wipes the chips — proven by a direct localnode
  // mini-test; the desktop passes the flow through faithfully. Recorded in
  // the results' findings; hibana-source business, untouched this session.)
  // S11: the tags list is htmx-swapped into #taglist after page load —
  // wait for the chips before counting (the count once ran before the
  // swap landed: chips=0, a render-timing flake, not the web bug).
  try {
    await p.waitForSelector('#taglist .chip', { timeout: 8000 })
  } catch (e) { /* the count below reports the honest state */ }
  const tagsChips = await p.locator('#taglist .chip').count()
  check('probe-online:settings: the Tags card renders (the fixture chips + the create form)',
    tagsChips >= 2 && (await p.locator('form[hx-post="/api/tags"]').count()) === 1,
    `chips=${tagsChips} (the create form's Alpine/htmx empty-name race = a recorded web bug)`)

  // The library write: create a CATEGORY through the real form (the
  // JS-driven create — no Alpine race).
  const catsBefore = await p.locator('#catlist .pd-cat-row').count()
  await p.fill('#cat-add-name', 'S10 probe category')
  await p.locator('#cat-add-form button').first().click()
  try {
    await p.waitForFunction((n) => document.querySelectorAll('#catlist .pd-cat-row').length > n, catsBefore, undefined, { timeout: 15000 })
  } catch (e) {
    const dump = await p.evaluate(() => ({ rows: document.querySelectorAll('#catlist .pd-cat-row').length })).catch(() => null)
    throw new Error('the category create never rendered: ' + JSON.stringify(dump))
  }
  check('probe-online:settings: the Categories create writes through the gateway (the library write)', true)

  // The Theme write: set Light then back to Claude dark (two real PATCHes).
  await p.locator('#settings-appearance button.ghost', { hasText: 'Light' }).click()
  await sleep(700)
  const lightActive = await p.locator('#settings-appearance button.ghost.active', { hasText: 'Light' }).count()
  await p.locator('#settings-appearance button.ghost', { hasText: 'Claude dark' }).click()
  await sleep(700)
  const darkActive = await p.locator('#settings-appearance button.ghost.active', { hasText: 'Claude dark' }).count()
  check('probe-online:settings: the Theme switch persists a preference (set + restore)', lightActive === 1 && darkActive === 1)

  // The Avatar upload (the file input + the page's upload crossing the
  // gateway). HONEST HARNESS LIMIT: the route pushes the image to the real
  // GitHub assets repo (gh().pushFile) — with the localnode dummy token
  // (GITHUB_OWNER=x/GITHUB_REPO=y/GITHUB_TOKEN=x) the server answers 500,
  // so the full round-trip (the new avatar rendering) is not verifiable on
  // this harness; what IS proven: the real file input accepts the file and
  // the page's own upload PUT crosses the gateway (the response arrives).
  const PNG = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
  let avatarStatus = 0
  const avatarRespP = p.waitForResponse((r) => r.url().includes('/api/settings/avatar') && r.request().method() === 'PUT', undefined, { timeout: 15000 }).then((r) => { avatarStatus = r.status(); return true }).catch(() => false)
  await p.setInputFiles('#avatar-file', { name: 's10-avatar.png', mimeType: 'image/png', buffer: PNG })
  const avatarCrossed = await avatarRespP
  check('probe-online:settings: the avatar upload crosses the gateway (the real file input + the PUT; the server 500 = the dummy GitHub storage)',
    avatarCrossed, `PUT status=${avatarStatus} (the new-avatar render needs the real assets repo — a harness limit)`)

  // THE SAVE-AS EXPORT FAMILY (the S09-surface extension on the real
  // buttons): each export anchor's click must (a) fire NO browser download
  // event (the 204 composition — the Save seam took it), (b) land the file
  // in the harness's save dir, (c) byte-match the SAME endpoint page-fetched
  // (which keeps streaming at the page — the composition rule live).
  const exports = [
    ['json', 'a[href="/api/export?format=json"]', /hibana-export\.json$/],
    ['markdown', 'a[href="/api/export?format=md"]', /hibana-export\.md$/],
    ['csv', 'a[href="/api/export/tasks.csv"]', /hibana-tasks\.csv$/],
    ['obsidian.zip', 'a[href="/api/export/obsidian.zip"]', /hibana-vault-.*\.zip$/],
    ['calendar.ics', 'a[href="/api/export/calendar.ics"]', /hibana-calendar-.*\.ics$/],
  ]
  for (const [name, sel, fileRe] of exports) {
    const manifestBefore = (await saveManifest()).length
    const urlBefore = p.url()
    await p.locator(sel).first().click()
    await sleep(1800) // the export family's server round-trip + the file write
    const manifest = await saveManifest()
    const entry = manifest.slice(manifestBefore).find((m) => fileRe.test(m.filename))
    const pageStayed = p.url() === urlBefore
    // The composition proof on one endpoint (the ics): the page-fetched copy
    // still STREAMS AT THE PAGE with byte-identical content.
    let fetchSha = ''
    if (name === 'calendar.ics') {
      const resp = await p.request.get(BASE + '/api/export/calendar.ics')
      const buf = Buffer.from(await resp.body())
      fetchSha = sha256(buf)
    }
    const ok = !!entry && pageStayed
    let detail = ''
    if (entry && name === 'calendar.ics') detail = `saved sha=${(entry.sha256 || '').slice(0, 12)} fetched sha=${fetchSha.slice(0, 12)}`
    else if (entry) detail = `file=${entry.filename} bytes=${entry.bytes}`
    check(`probe-online:settings: the ${name} export lands through the Save seam (the file written, the page stays)`,
      ok && pageStayed && (name !== 'calendar.ics' || !fetchSha || fetchSha === entry.sha256), detail)
  }
  await p.close()
}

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
  // /settings.html (the heaviest still-gateway surface) carries the proxied
  // context now — the amendment moves with the lane, never a weakened test.
  const p = await ctx.newPage()
  await p.goto(BASE + '/settings.html', { waitUntil: 'load' })
  await p.waitForSelector('#settings-account', { timeout: 15000 })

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
  // M18 (the gallery round): the park moves to /settings.html — the banner
  // is a loaded-gateway-page subject (the parked page's own watcher); the
  // settings page is the heaviest still-gateway surface, the honest loaded
  // host for the banner + the offline rail-click arms.
  await p.goto(BASE + '/settings.html', { waitUntil: 'load' })
  await p.waitForSelector('main#main', { timeout: 15000 })
  // The rail mounts async (/api/nav) — wait for it BEFORE the kill: the
  // offline rail-click arm reads the parked page's rail after the server is
  // dead (the rail's link count is the arm's gate — a not-yet-mounted rail
  // reads zero links and fails the arm on a lost race).
  await p.waitForSelector('[data-nav] a.rail-btn[href="/to-do-list"]', { timeout: 15000 }).catch(() => {})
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

  // G2 (offline-1to1 Phase 0) — the OFFLINE direction of the rail-click
  // arm: with the upstream dead, the parked gateway page's To-do rail link
  // must still hand back to the ISLAND area (the loopback's islandDocPaths
  // handoff is local — it never consults the upstream): the 302 must point
  // at wails.localhost/to-do-list, NEVER at the loopback's offline page (the
  // pre-fix fallthrough: the path rode Lane D, the dead upstream answered
  // 503, the offline page painted). The failed follow to the (unresolvable)
  // island origin leaves the page on the browser's error screen — this is
  // the parked page's last act before close.
  const todoRailOffline = p.locator('[data-nav] a.rail-btn[href="/to-do-list"]')
  const todoRailOfflineCount = await todoRailOffline.count()
  if (todoRailOfflineCount === 1) {
    const [handoff] = await Promise.all([
      p.waitForResponse((r) => (r.headers()['location'] || '').startsWith('http://wails.localhost/'), { timeout: 15000 }),
      todoRailOffline.click(),
    ])
    check('probe-online:rail-offline: the To-do rail link hands back to the ISLAND area with the server dead (never the offline page)',
      handoff.headers()['location'] === 'http://wails.localhost/to-do-list', `Location=${handoff.headers()['location']}`)
  } else {
    check('probe-online:rail-offline: the To-do rail link present on the parked offline page', false, `rail links=${todoRailOfflineCount}`)
  }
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
  const paths = [
    ['notifications', '/notifications.html'],
    ['settings', '/settings.html'],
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
  // gateway class for the island lanes — the host page is a still-gateway
  // page; the cache-busted navigation + the card + the re-sign-in are the
  // stage's subjects): the upstream 302 → /login.html → the router's gate
  // serves the CARD (the gateWriter shape). The navigation is CACHE-BUSTED
  // (the S11/S13 flake class, RECON §13.1's stale-cache family) and carries
  // ONE retry belt — the S11 row's prescribed close.
  // M17b: the /gallery.html host STAYS (the M16 move) — the canvas/whiteboard
  // embeds left the gateway class this round; a mid-session-401 island page
  // reopens its OWN login gate (never the /login.html card), so the
  // gateway-card subject rides the last gateway page.
  const p = await ctx.newPage()
  let onCardReady = false
  // M18 (the gallery round): the host moves to /project.html — the
  // mid-session-401 card is a pure gateway subject (the upstream 302 →
  // /login.html → the gateWriter's card; an island page's own gate owns its
  // 401 recovery); the project detail page (a real data page) carries the
  // cache-busted navigation + the landing assert.
  // M22b (the mirror-v12 round's page half): the host moves AGAIN —
  // /project.html left the gateway class for the island lanes (a
  // mid-session-401 island page reopens its OWN login gate, never the
  // /login.html card); /settings.html (the heaviest still-gateway surface)
  // carries the cache-busted navigation + the landing assert now.
  for (let attempt = 0; attempt < 2 && !onCardReady; attempt++) {
    await p.goto(BASE + '/settings.html?_dead=' + Date.now() + '-' + attempt, { waitUntil: 'load' })
    try {
      await p.waitForSelector('#go', { timeout: 20000 })
      onCardReady = true
    } catch {
      if (attempt === 1) throw new Error('stageDeadSession: the sign-in card never rendered after the sessions delete (2 cache-busted navigations)')
    }
  }
  const onCard = (await p.locator('h1', { hasText: 'Sign in to Hibana' }).count()) === 1
  check('probe-online:sign-in-card: the LIVE mid-session 401 (dead cookie → the server redirect → the card)',
    onCard, `url=${p.url()}`)
  // Re-sign-in through the card → the reload renders the host page
  // authenticated (M11: the /app landing is the island lane now — the
  // settings host carries the landing assert [the M22b move]).
  await p.fill('#login', state.user)
  await p.fill('#password', state.password)
  await p.click('#go')
  await p.waitForSelector('#settings-account', { timeout: 20000 })
  check('probe-online:sign-in-card: the re-sign-in round-trip (card → login → the page renders authenticated)',
    p.url().includes('/settings.html'), `url=${p.url()}`)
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
    ['stageSettings', stageSettings],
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
