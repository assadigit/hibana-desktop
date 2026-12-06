#!/usr/bin/env node
// ============================================================================
// probe-syncsheet.mjs — the S14 SYNC SHEET BROWSER PROBE (Chromium via
// Playwright). The sheet's exit check (spec §15A S14: "the sheet probe
// green").
//
// WHAT IT PROVES, against the REAL generated island bytes (frontend/dist):
//   1. THE QUIET STATUS LINE (spec §8.5): "Everything is saved" at a clean
//      boot; "N change(s) waiting to send" the moment the tracker holds an
//      unsynced edit (the SAME source the Sync button's count badge reads —
//      driven through the tracker's own API, exactly the way devboard's
//      mutations drive it); "Offline — changes are saved on this computer"
//      under a real context offline flip. The line keeps its height (no
//      layout shift between states).
//   2. THE SHEET'S DATA SECTIONS (the SyncStatus snapshot): the modal opens
//      and paints the last sync time, the per-area counts (named, with the
//      waiting counts), the NAMED held operations, the dead operations with
//      their Retry buttons, and the "Needs your attention" conflicts with
//      Restore-as-new + Discard.
//   3. THE ACTIONS: Retry revives a dead op (the Go binding called with the
//      row's seq; the refreshed sheet drops the row); Restore-as-new runs
//      the conflict action and ships the create through a visible round
//      (SyncNow re-invoked); Discard drops the row.
//   4. THE FA/RTL MIRROR in the dark look: the section titles + the action
//      buttons paint Persian, the sheet mirrors, and the quiet line flips
//      with the language.
//
// The mock bridge sits at the SAME boundary the Wails runtime occupies in
// production (window.go/window.runtime — byte-for-byte the same positions).
// The three sheet bindings (SyncStatus / RetryOutboxOp / ResolveConflict
// Action) resolve PROBE-CONTROLLED state, read at CALL time like live Go
// bindings would.
//
// USAGE (playwright + browsers ship in hibana-source for its e2e suite):
//   node scripts/probe-syncsheet.mjs --src /home/z/hibana-source \
//        [--dist frontend/dist] [--out /tmp/probe-syncsheet]
// Exit 0 + screenshots on success; exit 1 with the failed assertion otherwise.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs(argv) {
  const a = { src: '/home/z/hibana-source', dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-syncsheet', port: 3137 }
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
for (const f of ['index.html', 'js/desktop-sync.js', 'css/desktop-sync.css', 'js/desktop-login.js', 'icon.svg']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

// ---------------------------------------------------------------------------
// The probe state: the SyncStatus snapshot the mocked binding serves (mutated
// by the actions so the refreshed sheet paints the new truth), the action
// call logs, and the round outcome.
// ---------------------------------------------------------------------------
const P1 = '11111111-1111-4111-8111-111111111111'
const probe = {
  authed: true,
  lang: 'en',
  theme: null,
  projects: [{ id: P1, title: 'Hibana Web', status: 'planning', type: 'personal' }],
  tasks: [
    { id: 't1', project_id: P1, title: 'Keep the fire alive', status: 'idea', priority: 'high', category_id: null, sprint_id: null, sort_order: 0, created_at: '2026-01-01T00:00:00.000Z', done_at: null, start_at: null, end_at: null, search_tags: '', updated_at: '2026-01-02T00:00:00.000Z', tags: [], shot_count: 0 },
  ],
  status: {
    lastSyncAt: '2026-12-06T10:30:00.000Z',
    scopes: [{ scope: 'kanban', lastSyncAt: '2026-12-06T10:30:00.000Z' }],
    areas: [
      { area: 'kanban', rows: 128, pending: 1 },
      { area: 'todo', rows: 42, pending: 0 },
      { area: 'notes', rows: 9, pending: 0 },
      { area: 'ideas', rows: 17, pending: 0 },
    ],
    projects: 7,
    pendingOps: [
      { seq: 21, entity: 'devtask.patch', entityId: 't12', op: 'PATCH', attempts: 1, lastError: 'transport: connection reset', state: 'pending' },
    ],
    deadOps: [
      { seq: 22, entity: 'devtask.create', entityId: 'c-77', op: 'POST', attempts: 5, lastError: 'server error 500', state: 'dead' },
    ],
    conflicts: [
      { id: 31, entity: 'dev_task', entityId: 't9', reason: 'deleted_on_server', title: 'The locally edited card', detectedAt: '2026-12-06T11:00:00.000Z' },
    ],
  },
  retries: [],
  resolves: [],
  syncCalls: 0,
  syncOutcome: null,
}
const MOCK_IPC_JS = 'window.WailsInvoke = function (m) { /* probe: no Go backend on the other side */ }\n'
const mockRuntimeJs = () => [
  'window.go = { desktop: { API: {',
  "  Login: function (login, password) { return Promise.resolve({ ok: true, user: { email: login } }) },",
  '  Logout: function () { return Promise.resolve({ ok: true }) },',
  "  AuthState: function () { return Promise.resolve({ authenticated: window.__probe.authed, user: window.__probe.authed ? { email: 'probe@hibana.ir', language_pref: window.__probe.lang, calendar_pref: 'gregorian' } : null }) },",
  '  Request: function (method, p, body) { return window.__probeRequest(method, p, body) },',
  "  SetTheme: function (pref) { return Promise.resolve({ ok: true, pref: pref }) },",
  '  SyncNow: function () { return window.__probeSyncNow() },',
  '  SyncStatus: function () { return window.__probeSyncStatus() },',
  '  RetryOutboxOp: function (seq) { return window.__probeRetryOp(seq) },',
  '  ResolveConflictAction: function (id, action) { return window.__probeResolve(id, action) },',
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
      '  return fetch("/__probe/syncnow", { method: "POST" }).then(function (r) { return r.json() })',
      '}',
      'window.__probeSyncStatus = function () {',
      '  return fetch("/__probe/status", { method: "POST" }).then(function (r) { return r.json() })',
      '}',
      'window.__probeRetryOp = function (seq) {',
      '  return fetch("/__probe/retry?seq=" + seq, { method: "POST" }).then(function (r) { return r.json() })',
      '}',
      'window.__probeResolve = function (id, action) {',
      '  return fetch("/__probe/resolve?id=" + id + "&action=" + action, { method: "POST" }).then(function (r) { return r.json() })',
      '}',
      'window.__probeRequest = function (method, p, body) {',
      '  return fetch("/__probe/request", { method: "POST", body: JSON.stringify({ method, p, body }) }).then(function (r) { return r.json() })',
      '}',
    ].join('\n') + '\n')
  }
  if (p === '/__probe/syncnow' && req.method === 'POST') {
    probe.syncCalls++
    return send(200, 'application/json', JSON.stringify(probe.syncOutcome))
  }
  if (p === '/__probe/status' && req.method === 'POST') {
    return send(200, 'application/json', JSON.stringify(probe.status))
  }
  if (p === '/__probe/retry' && req.method === 'POST') {
    const seq = parseInt(url.searchParams.get('seq'), 10)
    probe.retries.push(seq)
    probe.status.deadOps = probe.status.deadOps.filter((o) => o.seq !== seq)
    return send(200, 'application/json', JSON.stringify({}))
  }
  if (p === '/__probe/resolve' && req.method === 'POST') {
    const id = parseInt(url.searchParams.get('id'), 10)
    const action = url.searchParams.get('action')
    probe.resolves.push([id, action])
    probe.status.conflicts = probe.status.conflicts.filter((c) => c.id !== id)
    return send(200, 'application/json', JSON.stringify(action === 'restore' ? '99999999-1111-4111-8111-999999999999' : ''))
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
  const lineText = () => page.evaluate(() => (document.getElementById('db-sync-line') || {}).textContent || '')
  const lineBox = () => page.evaluate(() => {
    const el = document.getElementById('db-sync-line')
    if (!el) return null
    const r = el.getBoundingClientRect()
    return { h: Math.round(r.height * 10) / 10, visible: r.width > 0 && r.height > 0 }
  })

  try {
    // ---- 1. THE QUIET STATUS LINE ------------------------------------------
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 5000 })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    await page.waitForFunction(() => (document.getElementById('db-sync-line') || {}).textContent !== '', null, { timeout: 5000 })
    check('the quiet line renders at a clean boot (the toolbar owns its slot)', (await lineText()) === 'Everything is saved', JSON.stringify(await lineText()))
    const cleanBox = await lineBox()
    check('the quiet line is visible and height-stable', cleanBox && cleanBox.visible && cleanBox.h > 10, JSON.stringify(cleanBox))

    // An unsynced edit: the SAME tracker API devboard's mutations drive.
    await page.evaluate(() => {
      window.HibanaSyncState.track('probe-pending', function () { return new Promise(function () {}) })
    })
    await page.waitForFunction(() => (document.getElementById('db-sync-line') || {}).textContent.indexOf('waiting to send') !== -1, null, { timeout: 5000 })
    check('a queued edit flips the line to "1 change(s) waiting to send"', (await lineText()) === '1 change(s) waiting to send', JSON.stringify(await lineText()))
    const busyBox = await lineBox()
    check('the line NEVER shifts layout between states (height stable)', Math.abs(cleanBox.h - busyBox.h) < 1, cleanBox.h + 'px → ' + busyBox.h + 'px')

    // Offline: the offline line (the context's own offline flip).
    await context.setOffline(true)
    await page.waitForFunction(() => /Offline/.test((document.getElementById('db-sync-line') || {}).textContent || ''), null, { timeout: 5000 })
    check('the offline flip paints "Offline — changes are saved on this computer"', /Offline — changes are saved on this computer/.test(await lineText()), JSON.stringify(await lineText()))
    await context.setOffline(false)

    await page.screenshot({ path: path.join(args.out, 'status-line.png') })

    // ---- 2. THE SHEET'S DATA SECTIONS ---------------------------------------
    probe.syncOutcome = { ok: true, uploaded: 0, pulled: 0, projects: 1, boards: 1, at: new Date().toISOString() }
    await page.click('#db-sync-button')
    await page.waitForFunction(() => {
      const d = document.getElementById('db-sync-details')
      return d && !d.hidden
    }, null, { timeout: 8000 })
    const sheet = await page.evaluate(() => {
      const q = (id) => (document.getElementById(id) || {})
      return {
        last: q('db-sync-last').textContent || '',
        areas: Array.from(document.querySelectorAll('#db-sync-areas .db-sync-area')).map((el) => el.textContent.trim()),
        heldHidden: q('db-sync-held').hidden,
        held: Array.from(document.querySelectorAll('#db-sync-held-list .db-sync-op')).map((el) => el.textContent.trim()),
        deadHidden: q('db-sync-dead').hidden,
        dead: Array.from(document.querySelectorAll('#db-sync-dead-list .db-sync-op')).map((el) => el.textContent.trim()),
        deadRetry: !!document.querySelector('[data-sync-retry-op="22"]'),
        conflictsHidden: q('db-sync-conflicts').hidden,
        conflicts: Array.from(document.querySelectorAll('#db-sync-conflicts-list .db-sync-op')).map((el) => el.textContent.trim()),
        restore: !!document.querySelector('[data-sync-conflict="restore"][data-sync-conflict-id="31"]'),
        discard: !!document.querySelector('[data-sync-conflict="discard"][data-sync-conflict-id="31"]'),
        modal: !!document.getElementById('db-sync-dialog').open,
      }
    })
    check('the modal opened with the details section painted', sheet.modal)
    check('the last sync time paints', /Last synced/.test(sheet.last), JSON.stringify(sheet.last))
    check('the four areas paint with their counts', sheet.areas.length === 4 && sheet.areas.some((a) => /Kanban/.test(a)) && sheet.areas.some((a) => /128/.test(a) && /1 waiting/.test(a)), JSON.stringify(sheet.areas))
    check('the NAMED held op paints (devtask.patch t12)', !sheet.heldHidden && sheet.held.join('|').includes('devtask.patch t12'), JSON.stringify(sheet.held))
    check('the dead op paints with its Retry button', !sheet.deadHidden && sheet.dead.join('|').includes('devtask.create c-77') && sheet.deadRetry, JSON.stringify(sheet.dead))
    check('the conflict paints with Restore-as-new AND Discard', !sheet.conflictsHidden && sheet.conflicts.join('|').includes('The locally edited card') && sheet.restore && sheet.discard, JSON.stringify(sheet.conflicts))

    await page.screenshot({ path: path.join(args.out, 'sheet.png') })

    // ---- 3. THE ACTIONS ------------------------------------------------------
    // Retry: the Go binding receives the row's seq; the refreshed sheet drops it.
    await page.click('[data-sync-retry-op="22"]')
    await page.waitForFunction(() => document.querySelectorAll('#db-sync-dead-list .db-sync-op').length === 0, null, { timeout: 8000 })
    check('Retry called the Go binding with the row seq (revive + ship)', probe.retries.length === 1 && probe.retries[0] === 22, JSON.stringify(probe.retries))
    check('the refreshed sheet drops the revived row', true)

    // Restore-as-new: the action runs + a VISIBLE round ships the create.
    const syncCallsBefore = probe.syncCalls
    await page.click('[data-sync-conflict="restore"][data-sync-conflict-id="31"]')
    await page.waitForFunction(() => document.querySelectorAll('#db-sync-conflicts-list .db-sync-op').length === 0, null, { timeout: 8000 })
    check('Restore-as-new called the Go binding (restore, 31)', probe.resolves.length === 1 && probe.resolves[0][0] === 31 && probe.resolves[0][1] === 'restore', JSON.stringify(probe.resolves))
    check('the refreshed sheet drops the resolved conflict', true)
    // The restore's create ships through the VISIBLE round: the steps re-run
    // and the ok panel paints — SyncNow was re-invoked from the action.
    await page.waitForFunction(() => {
      const panel = document.getElementById('db-sync-panel')
      return panel && !panel.hidden
    }, null, { timeout: 8000 })
    const called = probe.syncCalls > syncCallsBefore
    check('the restore ships through a visible round (SyncNow re-invoked)', called, 'calls ' + syncCallsBefore + ' → ' + probe.syncCalls)

    // Discard: the second conflict shape (re-seed one) drops without a round.
    probe.status.conflicts.push({ id: 32, entity: 'dev_task', entityId: 't8', reason: 'deleted_on_server', title: 'Second conflict', detectedAt: '2026-12-06T12:00:00.000Z' })
    await page.click('#db-sync-x') // close the modal
    await page.click('#db-sync-button') // reopen — the fresh status paints
    await page.waitForFunction(() => document.querySelectorAll('#db-sync-conflicts-list .db-sync-op').length === 1, null, { timeout: 8000 })
    const discardBefore = probe.resolves.length
    await page.click('[data-sync-conflict="discard"][data-sync-conflict-id="32"]')
    await page.waitForFunction(() => document.querySelectorAll('#db-sync-conflicts-list .db-sync-op').length === 0, null, { timeout: 8000 })
    check('Discard called the Go binding (discard, 32)', probe.resolves.length === discardBefore + 1 && probe.resolves[probe.resolves.length - 1][1] === 'discard', JSON.stringify(probe.resolves))
    check('the discarded conflict leaves the list', true)

    await page.screenshot({ path: path.join(args.out, 'actions.png') })

    // ---- 4. THE FA/RTL MIRROR in the dark look -------------------------------
    probe.lang = 'fa'
    probe.theme = 'claude-dark'
    probe.status.conflicts.push({ id: 33, entity: 'dev_task', entityId: 't7', reason: 'deleted_on_server', title: 'FA conflict', detectedAt: '2026-12-06T13:00:00.000Z' })
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForFunction(() => /همه‌چیز ذخیره شده|در انتظار ارسال|آفلاین/.test((document.getElementById('db-sync-line') || {}).textContent || ''), null, { timeout: 8000 })
    const faLine = await lineText()
    check('the FA quiet line paints Persian', /همه‌چیز ذخیره شده/.test(faLine), JSON.stringify(faLine))
    probe.syncOutcome = { ok: true, uploaded: 0, pulled: 0, projects: 1, boards: 1, at: new Date().toISOString() }
    await page.click('#db-sync-button')
    await page.waitForFunction(() => {
      const d = document.getElementById('db-sync-details')
      return d && !d.hidden
    }, null, { timeout: 8000 })
    const faSheet = await page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      last: (document.getElementById('db-sync-last') || {}).textContent || '',
      areas: Array.from(document.querySelectorAll('#db-sync-areas .db-sync-area')).map((el) => el.textContent.trim()),
      held: (document.getElementById('db-sync-held-title') || {}).textContent || '',
      dead: (document.getElementById('db-sync-dead-title') || {}).textContent || '',
      conflicts: (document.getElementById('db-sync-conflicts-title') || {}).textContent || '',
    }))
    check('the FA sheet mirrors (dir=rtl)', faSheet.dir === 'rtl', JSON.stringify(faSheet.dir))
    check('the FA last-sync line paints Persian', /آخرین همگام‌سازی/.test(faSheet.last), JSON.stringify(faSheet.last))
    check('the FA areas paint the Persian labels', faSheet.areas.some((a) => /کانبان/.test(a)) && faSheet.areas.some((a) => /در انتظار/.test(a)), JSON.stringify(faSheet.areas))
    check('the FA section titles paint Persian', faSheet.held === 'در انتظار ارسال' && faSheet.dead === 'همگام‌سازی انجام نشد' && faSheet.conflicts === 'نیاز به توجه شما', JSON.stringify([faSheet.held, faSheet.dead, faSheet.conflicts]))
    const faButtons = await page.evaluate(() => ({
      restore: !!document.querySelector('[data-sync-conflict="restore"]'),
      restoreLabel: (document.querySelector('[data-sync-conflict="restore"]') || {}).textContent || '',
    }))
    check('the FA Restore-as-new button paints Persian', faButtons.restore && /بازگردانی/.test(faButtons.restoreLabel), JSON.stringify(faButtons.restoreLabel))

    await page.screenshot({ path: path.join(args.out, 'sheet-fa-dark.png') })
  } catch (err) {
    failures.push('threw: ' + err.message)
    console.error('[probe] ' + err.message)
  } finally {
    await browser.close().catch(() => {})
    server.close()
  }

  check('ZERO page errors through the whole round', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 200))

  if (failures.length) {
    console.error('\n[probe] FAILED (' + failures.length + '): ' + failures.join('; '))
    process.exit(1)
  }
  console.log('\n[probe] ALL PASS — screenshots in ' + args.out + ' (status-line.png, sheet.png, actions.png, sheet-fa-dark.png)')
}

main().catch((err) => {
  console.error('[probe] ' + err)
  process.exit(1)
})
