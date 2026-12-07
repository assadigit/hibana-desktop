#!/usr/bin/env node
// ============================================================================
// probe-harddelete.mjs — MCP v2 Phase 6's hard-delete-never-arrives BROWSER
// PROBE (Chromium via Playwright), the island lane. The engine lane is
// TestPullAgentHardDeleteLosesRow (internal/sync/sync_test.go) — the two lanes
// together are the Phase 6 checklist's "hard-delete-never-arrives desktop
// probe" (REPORT.md, docs/mcp/e2e/REPORT.md §The v2 deviations and recorded
// notes; Ali's steps (v2) step 2 points here).
//
// WHAT IT PROVES, against the REAL generated island bytes (frontend/dist):
//   1. The owner's exact Phase-6 scenario, end to end: the board boots with
//      TWO cards (the owner's + one the AGENT created); the agent
//      HARD-DELETES its task through the MCP surface (the V8 immediate
//      delete — the mock's payload loses the row server-side); NO delete
//      event ever reaches the desktop (no push channel — the still-booted
//      island KEEPS both cards on screen, the honest before).
//   2. THE SYNC CONTRACT lands the loss: one sync round's conditional pull
//      sees the rolled validator → the live 200 → the mocked SyncNow
//      resolves the ENGINE-shaped outcome {ok:true, pulled:1} (the outcome
//      the real Go engine resolves in exactly this wire situation — pinned
//      by the engine lane's test); the ok panel names the pulled changes;
//      Done closes + reloads the island → the agent's card is simply GONE,
//      the owner's card intact, zero errors. "The desktop board just loses
//      the row through the sync contract."
//   3. The contract is stable on both sides of the delete: the settled
//      round (nothing changed server-side) answers the conditional pull
//      with the 304 skip → pulled=0 → the panel claims NO update → closing
//      reloads NOTHING (the screen was already the cloud's truth).
//   4. The second hard delete empties the board cleanly (0 cards, no error
//      UI, no residue) — the row-loss generalizes to the empty board.
//   5. The FA/RTL mirror in the dark look — and the row-ARRIVES direction:
//      the agent's CREATE also rolls the validator → the FA round's pull
//      answers the live 200 → the FA panel carries the FA fact (تغییر از
//      ابر هیبانا دریافت شد…) → the close reloads → the agent's new card ARRIVES on
//      the FA board. The contract carries creates and deletes alike.
//
// THE ENGINE MODEL, honestly scoped: the mock's /__probe/engine-pull
// implements the real conditional-pull semantics (the validator the engine
// last stored vs the payload's CURRENT validator — match → the 304 skip →
// pulled=0; mismatch → the live 200 → pulled=1, the store absorbs the new
// validator). The REAL engine running those semantics against a real wire is
// pinned by TestPullAgentHardDeleteLosesRow; this probe drives the REAL island
// bytes (desktop-sync.js's modal, the close-reload reflex, the boot render)
// against outcomes derived from the same semantics.
//
// USAGE (playwright + browsers ship in hibana-source for its e2e suite):
//   node scripts/probe-harddelete.mjs --src /home/z/hibana-source \
//        [--dist frontend/dist] [--out /tmp/probe-harddelete]
// Exit 0 + screenshots on success; exit 1 with the failed assertion otherwise.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs(argv) {
  const a = { src: '/home/z/hibana-source', dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-harddelete', port: 3142 }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--src') a.src = argv[++i]
    else if (argv[i] === '--dist') a.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') a.out = argv[++i]
    else if (argv[i] === '--port') a.port = parseInt(argv[i], 10)
    else { console.error('[probe] unknown arg ' + argv[i]); process.exit(1) }
  }
  return a
}

const args = parseArgs(process.argv.slice(2))
for (const f of ['index.html', 'js/desktop-sync.js', 'js/desktop-login.js', 'icon.svg']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

// ---------------------------------------------------------------------------
// The probe state. projects[] carries the seeded set; tasks[] is the live
// board payload — the probe's AGENT mutates it exactly the way the MCP
// surface's hard delete does server-side: the row is REMOVED from the
// payload entirely (no tombstone, no deleted_at, no event) and the payload's
// VALIDATOR rolls — the only signal the desktop ever receives. engineEtag is
// the validator the mocked engine last stored (the client's ETag store);
// validator is the payload's current one. engine304s/engine200s count the
// conditional pull's outcomes so the assertions can pin the wire semantics,
// not just the UI.
// ---------------------------------------------------------------------------
const P1 = '11111111-1111-4111-8111-111111111111'
const probe = {
  authed: true,
  lang: 'en',
  theme: null, // null = light boot; 'claude-dark' = the explicit dark boot
  projects: [{ id: P1, title: 'Hibana Web', status: 'planning', type: 'personal' }],
  tasks: [
    { id: 't1', project_id: P1, title: 'agent notes', status: 'idea', priority: 'high', category_id: null, sprint_id: null, sort_order: 0, created_at: '2026-01-01T00:00:00.000Z', done_at: null, start_at: null, end_at: null, search_tags: '', updated_at: '2026-01-02T00:00:00.000Z', tags: [], shot_count: 0 },
    { id: 't2', project_id: P1, title: 'ship the desktop port', status: 'planned', priority: 'medium', category_id: null, sprint_id: null, sort_order: 1, created_at: '2026-01-01T00:00:00.000Z', done_at: null, start_at: null, end_at: null, search_tags: '', updated_at: '2026-01-02T00:00:00.000Z', tags: [], shot_count: 0 },
  ],
  // The conditional-pull semantics: validator = the payload's CURRENT
  // validator (rolls on every agent mutation); engineEtag = what the mocked
  // engine stored at its last live 200.
  validator: 'W/"hd1"',
  engineEtag: 'W/"hd0"', // stale by one — the boot pull below is the live 200
  engine304s: 0,
  engine200s: 0,
  agentSeq: 1, // the mutation counter — every agent write rolls the validator
}
const rollValidator = () => { probe.agentSeq++; probe.validator = 'W/"hd' + probe.agentSeq + '"' }
const MOCK_IPC_JS = 'window.WailsInvoke = function (m) { /* probe: no Go backend on the other side */ }\n'
// The runtime mock is built PER REQUEST from the live probe state (the v0.1.9
// lesson: a module-level constant froze the EN state into the FA pass).
const mockRuntimeJs = () => [
  'window.go = { desktop: { API: {',
  "  Login: function (login, password) { return Promise.resolve({ ok: true, user: { email: login } }) },",
  '  Logout: function () { return Promise.resolve({ ok: true }) },',
  "  AuthState: function () { return Promise.resolve({ authenticated: window.__probe.authed, user: window.__probe.authed ? { email: 'probe@hibana.ir', language_pref: window.__probe.lang, calendar_pref: 'gregorian' } : null }) },",
  '  Request: function (method, p, body) { return window.__probeRequest(method, p, body) },',
  "  SetTheme: function (pref) { return Promise.resolve({ ok: true, pref: pref }) },",
  '  SyncNow: function () { return window.__probeSyncNow() },',
  '} } }',
  'window.runtime = { EventsOn: function (name, cb) { (window.__probeEvents = window.__probeEvents || {}); (window.__probeEvents[name] = window.__probeEvents[name] || []).push(cb) } },',
  'window.__probeEmit = function (name, payload) { ((window.__probeEvents || {})[name] || []).forEach(function (cb) { try { cb(payload) } catch (e) {} }) },',
  'window.__probe = ' + JSON.stringify({ authed: probe.authed, lang: probe.lang }) + ';',
].join('\n') + '\n'

const serveDocument = (send) => {
  let html = fs.readFileSync(path.join(args.dist, 'index.html'), 'utf8')
  const attrs = ' data-desktop-authed="' + (probe.authed ? 'true' : 'false') + '"' +
    (probe.theme ? ' data-desktop-theme="' + probe.theme + '" data-theme="' + probe.theme + '"' : ' data-desktop-theme="light"')
  html = html.replace('<html lang="en">', '<html lang="' + (probe.lang === 'fa' ? 'fa' : 'en') + '"' + attrs + '>')
  html = html.replace('<head>', '<head>\n<script src="/wails/ipc.js"></script><script src="/wails/runtime.js"></script><script src="/__probe.js"></script>')
  return send(200, 'text/html; charset=utf-8', html)
}

const devboardPayload = (p) => JSON.stringify({
  project: { id: p.id, title: p.title, status: p.status, type: p.type },
  tasks: probe.tasks, categories: [], sprints: [], tags: [], task_tags: [],
})

// The ENGINE-SHAPED round outcome: the conditional-pull semantics above decide
// pulled. {ok, uploaded, pulled, projects, boards, at} is exactly the shape
// round.go resolves to the island's SyncNow caller (round_test.go pins the
// real choreography; TestSyncRoundPulledZeroMeansScreenAlreadyCurrent pins
// the 0-shape).
const enginePull = () => {
  if (probe.engineEtag === probe.validator) {
    probe.engine304s++
    return { ok: true, uploaded: 0, pulled: 0, projects: 1, boards: 1, at: new Date().toISOString() }
  }
  probe.engine200s++
  probe.engineEtag = probe.validator // the store absorbs the rolled validator
  return { ok: true, uploaded: 0, pulled: 1, projects: 1, boards: 1, at: new Date().toISOString() }
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://probe.local')
  const p = url.pathname
  const send = (code, type, body) => {
    res.writeHead(code, { 'Content-Type': type, 'Cache-Control': 'no-store' })
    res.end(body)
  }
  if (p === '/wails/ipc.js') return send(200, 'application/javascript', MOCK_IPC_JS)
  if (p === '/wails/runtime.js') return send(200, 'application/javascript', mockRuntimeJs())
  if (p === '/__probe.js') {
    return send(200, 'application/javascript', [
      'window.__probeSyncNow = function () {',
      '  return fetch("/__probe/engine-pull", { method: "POST" }).then(function (r) { return r.json() })',
      '}',
      'window.__probeRequest = function (method, p, body) {',
      '  return fetch("/__probe/request", { method: "POST", body: JSON.stringify({ method, p, body }) }).then(function (r) { return r.json() })',
      '}',
    ].join('\n') + '\n')
  }
  if (p === '/__probe/engine-pull' && req.method === 'POST') {
    // The mocked Go SyncNow binding reads the engine's round outcome — here
    // the real conditional-pull semantics decide it, not a canned response.
    return send(200, 'application/json', JSON.stringify(enginePull()))
  }
  if (p === '/__probe/request' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const { p: rp } = JSON.parse(raw)
      if (!probe.authed) return send(200, 'application/json', JSON.stringify({ status: 401, body: '{"error":"unauthorized"}' }))
      if (rp === '/api/projects?sort=recent') {
        return send(200, 'application/json', JSON.stringify({ status: 200, etag: null, body: JSON.stringify({ projects: probe.projects }) }))
      }
      const m = /^\/api\/projects\/([^/]+)\/devboard(\?lean=1)?$/.exec(rp)
      if (m) {
        const found = probe.projects.find((x) => x.id === m[1])
        if (!found) return send(200, 'application/json', JSON.stringify({ status: 404, body: '{"error":"not_found"}' }))
        return send(200, 'application/json', JSON.stringify({ status: 200, etag: null, body: devboardPayload(found) }))
      }
      send(200, 'application/json', JSON.stringify({ status: 200, etag: null, body: '{}' }))
    })
  }
  if (p === '/' || p === '/kanban' || p === '/kanban.html' || p === '/board.html') return serveDocument(send)
  const file = path.join(args.dist, path.normalize(p).replace(/^([/\\])+/, ''))
  if (fs.existsSync(file) && fs.statSync(file).isFile()) {
    const types = { '.css': 'text/css', '.js': 'application/javascript', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' }
    return send(200, types[path.extname(file)] || 'application/octet-stream', fs.readFileSync(file))
  }
  send(404, 'text/plain', 'not found')
})

// ---------------------------------------------------------------------------
async function main() {
  const require2 = createRequire(path.join(args.src, 'package.json'))
  const { chromium } = require2('playwright')
  fs.mkdirSync(args.out, { recursive: true })

  await new Promise((r) => server.listen(args.port, '127.0.0.1', r))
  const base = 'http://127.0.0.1:' + args.port
  const browser = await chromium.launch()
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  const pageErrors = []
  page.on('pageerror', (e) => pageErrors.push(String(e)))
  const failures = []
  const check = (name, cond, extra) => {
    console.log((cond ? '  PASS ' : '  FAIL ') + name + (extra ? ' — ' + extra : ''))
    if (!cond) failures.push(name)
  }
  const cardCount = () => page.evaluate(() => document.querySelectorAll('.pd-task').length)
  const cardTitles = () => page.evaluate(() => Array.from(document.querySelectorAll('.pd-task > .pd-task-title, .pd-task .pd-task-title')).map(function (el) { return el.textContent.trim() }).filter(Boolean))
  const rebootWatcher = async () => {
    // The reload proof: a window property planted pre-click must be GONE after
    // the document re-boots (the fresh window never carried it).
    await page.evaluate(() => { window.__probeMarker = 'planted' })
  }
  const openSyncAndWaitForOk = async () => {
    await page.click('#db-sync-button')
    await page.waitForFunction(() => {
      const p = document.getElementById('db-sync-panel')
      return p && !p.hidden
    }, null, { timeout: 8000 })
  }
  const panelBody = () => page.evaluate(() => (document.getElementById('db-sync-panel-body') || {}).textContent || '')

  try {
    // ---- 1. the boot: the gate never shows, BOTH cards render ----
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 5000 })
    check('the stored-session boot hides the gate at first paint', true)
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 2, null, { timeout: 8000 })
    check('the board boots with BOTH cards — the owner\'s and the agent\'s', (await cardCount()) === 2, 'cards=' + (await cardCount()))
    await page.screenshot({ path: path.join(args.out, '01-boot-two-cards.png') })

    // ---- 2. THE AGENT'S V8 HARD DELETE — server-side, through the MCP surface
    //         (the mock's equivalent: the payload loses the row + the validator
    //         rolls; NO event ever reaches the desktop) ----
    probe.tasks = probe.tasks.filter((t) => t.id !== 't1')
    rollValidator()
    await page.waitForTimeout(300) // no island-side poll exists — the render must stand
    check('the hard delete NEVER arrives as an event — the booted island still shows 2 cards (the honest before)', (await cardCount()) === 2, 'cards=' + (await cardCount()))

    // ---- 3. the sync round lands the loss through the sync contract ----
    const engine200sBefore = probe.engine200s
    await openSyncAndWaitForOk()
    await page.waitForFunction(() => /received from the cloud/.test((document.getElementById('db-sync-panel-body') || {}).textContent || ''), null, { timeout: 8000 })
    check('the round\'s conditional pull answered the LIVE 200 (the rolled validator — exactly the engine-lane test\'s wire situation)', probe.engine200s === engine200sBefore + 1, 'engine200s=' + probe.engine200s)
    check('the ok panel names the pulled changes (S14: the delta counts rows)', /1 change\(s\) received from the cloud/.test(await panelBody()), JSON.stringify(await panelBody()))
    check('the ok panel says the board shows it on close (the reload is never a surprise)', /when you close this/.test(await panelBody()))
    check('the Done button is the ok panel\'s exit', await page.evaluate(() => (document.getElementById('db-sync-done') || {}).hidden === false))
    await page.screenshot({ path: path.join(args.out, '02-sync-modal-pulled.png') })

    await rebootWatcher()
    await page.click('#db-sync-done')
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    check('closing the modal (Done) after a pulled round reloads the island', true)
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    check('THE ROW IS SIMPLY GONE — the desktop board lost the agent\'s card through the sync contract (1 card)', (await cardCount()) === 1, 'cards=' + (await cardCount()))
    const survivor = await cardTitles()
    check('the surviving card is the OWNER\'S, byte-intact', survivor.length === 1 && /ship the desktop port/i.test(survivor[0]), JSON.stringify(survivor))
    await page.screenshot({ path: path.join(args.out, '03-after-one-card.png') })

    // ---- 4. the settled no-op round: the 304 skip claims nothing, reloads nothing ----
    const engine304sBefore = probe.engine304s
    await openSyncAndWaitForOk()
    await page.waitForFunction(() => !/received from the cloud/.test((document.getElementById('db-sync-panel-body') || {}).textContent || '') && (document.getElementById('db-sync-panel') || {}).hidden === false, null, { timeout: 8000 })
    check('the settled round\'s conditional pull answered the 304 SKIP (nothing changed server-side)', probe.engine304s === engine304sBefore + 1, 'engine304s=' + probe.engine304s)
    check('the settled panel claims NO update', !/received from the cloud/.test(await panelBody()), JSON.stringify(await panelBody()))
    await rebootWatcher()
    await page.click('#db-sync-done')
    await page.waitForTimeout(700)
    check('closing after a pulled=0 round reloads NOTHING (the screen was already the cloud\'s truth)', await page.evaluate(() => !!window.__probeMarker))

    // ---- 5. the second hard delete empties the board cleanly ----
    probe.tasks = probe.tasks.filter((t) => t.id !== 't2')
    rollValidator()
    await openSyncAndWaitForOk()
    await rebootWatcher()
    await page.click('#db-sync-done')
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 0, null, { timeout: 8000 })
    check('the second hard delete lands too — the board EMPTIES cleanly through the contract (0 cards)', (await cardCount()) === 0, 'cards=' + (await cardCount()))
    await page.screenshot({ path: path.join(args.out, '04-empty-board.png') })

    // ---- 6. the FA/RTL mirror in the dark look — and the row-ARRIVES direction ----
    probe.lang = 'fa'
    probe.theme = 'claude-dark'
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForFunction(() => document.documentElement.getAttribute('dir') === 'rtl', null, { timeout: 8000 })
    check('the FA boot applies dir=rtl', true)
    const themePainted = await page.evaluate(() => (document.documentElement.getAttribute('data-theme') || document.documentElement.getAttribute('data-desktop-theme')))
    check('the dark look painted at first boot', themePainted === 'claude-dark', JSON.stringify(themePainted))
    // The agent's CREATE also rolls the validator — the same contract carries rows in.
    probe.tasks = [{ id: 't3', project_id: P1, title: 'agent draft', status: 'idea', priority: 'medium', category_id: null, sprint_id: null, sort_order: 0, created_at: '2026-01-03T00:00:00.000Z', done_at: null, start_at: null, end_at: null, search_tags: '', updated_at: '2026-01-03T00:00:00.000Z', tags: [], shot_count: 0 }]
    rollValidator()
    await openSyncAndWaitForOk()
    await page.waitForFunction(() => /ابر هیبانا دریافت/.test((document.getElementById('db-sync-panel-body') || {}).textContent || ''), null, { timeout: 8000 })
    check('the FA ok panel carries the FA pulled-changes fact (the round pulled the agent\'s create)', true)
    await rebootWatcher()
    await page.click('#db-sync-done')
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    check('the FA round\'s close reloads — the agent\'s NEW card ARRIVES on the FA board (the row-in direction)', (await cardCount()) === 1, 'cards=' + (await cardCount()))
    await page.screenshot({ path: path.join(args.out, '05-fa-dark.png') })
  } catch (err) {
    failures.push('threw: ' + err.message)
    console.error('[probe] ' + err.message)
  } finally {
    await browser.close().catch(() => {})
    server.close()
  }

  check('ZERO page errors through the whole round', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 200))
  check('the conditional-pull wire semantics were exercised on both sides (live 200s AND 304 skips)', probe.engine200s >= 3 && probe.engine304s >= 1, JSON.stringify({ live200s: probe.engine200s, skips304s: probe.engine304s }))

  if (failures.length) {
    console.error('\n[probe] FAILED (' + failures.length + '): ' + failures.join('; '))
    process.exit(1)
  }
  console.log('\n[probe] ALL PASS — screenshots in ' + args.out + ' (01-boot-two-cards.png, 02-sync-modal-pulled.png, 03-after-one-card.png, 04-empty-board.png, 05-fa-dark.png)')
}

main().catch((err) => {
  console.error('[probe] ' + err)
  process.exit(1)
})
