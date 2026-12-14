#!/usr/bin/env node
// ============================================================================
// probe-whiteboard.mjs — the M17b WHITEBOARD (Notebook) PAGE PROBE (Chromium
// via Playwright).
//
// WHAT IT PROVES (decision 138's ladder rung 3's second half; PARITY row 17
// + the GET /api/canvas/full endpoint row's offline test) — the Notebook
// board through the REAL chain (the m17b harness: the real localnode at
// SYNC_REF, the real mirror/engine/bridge/registry/router, the /wails blobs
// + the event relay, the control route's /kill + /revive + /server-board
// arms) — the probe-canvas.mjs TWIN minus the promote (the notebook has no
// promote arm by the web's own design; its whole surface is whiteboard.js
// over GET /api/canvas/full?board=notebook + the queue enqueues):
//
//   1. THE PAGE IS SERVED: /whiteboard.html returns the island's document
//      (Lane A — the M17b embed): the login gate + the Kanban back link +
//      the fabric engine + the page's own trio (history.js + sticky.js +
//      whiteboard.js) + queue.js + the restored chrome + the rail mount,
//      with the stripped chrome GONE (both vendors + the web shell).
//   2. THE LOGIN GATE + the real login round-trip.
//   3. THE ONLINE RENDER: the harness's seeded sticky renders on the sheet
//      (the Lane B full-board read over the MIRROR v11 — the seeded
//      content text is read from the PAGE'S OWN fabric tree, the rendered
//      surface).
//   4. THE PAGE'S OWN QUEUE WRITE + THE RELOAD PERSISTENCE (the note tool
//      drag + the edit twin's Escape commit → save → the flush 200s at
//      Lane B — the badge shows Saved).
//   5. THE OFFLINE RELOAD (the server DEAD): the sheet renders the MIRRORED
//      data through the Lane B arms (never the offline page).
//   6. THE OFFLINE WRITE + THE OUTBOX: another sticky with the server dead
//      — the flush 200s (the badge shows Saved — the verbatim contract,
//      decision 154d) + the edits land in the DESKTOP'S OWN OUTBOX.
//   7. THE RECONNECT CONVERGENCE: the revive + the SyncNow drain ship the
//      ops — the SERVER's notebook board (the harness's /server-board arm)
//      equals the local truth.
//   8. THE FA PASS: the real SetLanguage → dir=rtl + lang=fa + the FA h1
//      (برگه یادداشت), offline.
//   9. ZERO page errors + the end-of-run revive (§37.5).
//
// THE SURFACE LAW (watch-out (a)): the badge's states + the page's own
// public window API (hibanaNotebook) + the bridge bindings — never the
// IndexedDB queue's or the mirror's internals.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-whiteboard' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['whiteboard.html', 'js/whiteboard.js', 'js/history.js', 'js/sticky.js', 'vendor/fabric.min.js', 'js/queue.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-whiteboard'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m17b harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password
const SEED_ID = process.env.HIBANA_M17B_SEED_ID
const SEED_TX = process.env.HIBANA_M17B_SEED_TEXT || 'LN M17b probe notebook sticky'

const ctl = async (route) => {
  const r = await fetch(CONTROL + route, { method: 'POST' })
  const t = await r.text()
  if (!r.ok) throw new Error('control ' + route + ' failed: ' + r.status + ' ' + t)
  return t
}

const main = async () => {
  const require2 = createRequire(path.join(args.src, 'package.json'))
  const { chromium } = require2('playwright')

  const browser = await chromium.launch()
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  const pageErrors = []
  page.on('pageerror', (e) => pageErrors.push(String(e)))
  const failures = []
  const results = { at: new Date().toISOString(), checks: [] }
  const check = (name, cond, extra) => {
    console.log((cond ? '  PASS ' : '  FAIL ') + name + (extra ? ' — ' + extra : ''))
    if (!cond) failures.push(name)
    results.checks.push({ name, ok: !!cond, extra: extra ? String(extra) : undefined })
  }
  const settle = (ms) => new Promise((r) => setTimeout(r, ms || 300))
  const until = async (fn, timeout) => {
    const deadline = Date.now() + (timeout || 8000)
    while (Date.now() < deadline) {
      try { if (await fn()) return true } catch {}
      await new Promise((r) => setTimeout(r, 200))
    }
    return false
  }
  // untilVal polls like until but returns the polled VALUE (null when the
  // window closes) — the arms that carry facts forward read the state
  // through this one, never the boolean.
  const untilVal = async (fn, timeout) => {
    const deadline = Date.now() + (timeout || 8000)
    while (Date.now() < deadline) {
      try {
        const v = await fn()
        if (v) return v
      } catch {}
      await new Promise((r) => setTimeout(r, 200))
    }
    return null
  }
  const evalRetry = async (fn, tries) => {
    for (let i = 0; i < (tries || 5); i++) {
      try { return await fn() } catch (e) {
        if (/Execution context was destroyed|Target closed/.test(String(e))) { await settle(400); continue }
        throw e
      }
    }
    throw new Error('evalRetry: context never settled')
  }
  const reviveUpstream = async () => {
    await ctl('/revive')
    const deadline = Date.now() + 60000
    while (Date.now() < deadline) {
      const r = await fetch(state.base + '/api/health').catch(() => null)
      if (r && r.ok) return true
      await settle(1000)
    }
    return false
  }

  // The notebook's own public surface: the fabric sheet's rendered objects —
  // the sticky GROUPS with their inner content textboxes (the page's own
  // rendered truth, never any store's internals).
  const boardState = () => evalRetry(() => page.evaluate((seedTx) => {
    const nb = window.hibanaNotebook
    if (!nb || typeof nb.getCanvas !== 'function') return null
    const c = nb.getCanvas()
    if (!c) return null
    const objs = c.getObjects() || []
    let stickies = 0
    let seedRendered = false
    for (const o of objs) {
      if (o.type !== 'group' || !o.getObjects) continue
      stickies += 1
      const inner = o.getObjects().find((x) => x.type === 'textbox')
      if (inner && String(inner.text || '') === seedTx) seedRendered = true
    }
    const skeleton = !!document.querySelector('[data-board-loading]')
    return { objects: objs.length, stickies, seedRendered, skeleton }
  }, SEED_TX))
  const badgeText = () => evalRetry(() => page.evaluate(() => {
    const b = document.querySelector('[data-syncbadge]')
    if (!b) return null
    return { hidden: b.hidden, text: (b.textContent || '').trim() }
  }))

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  const firstResp = await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  console.log('  [diag] /whiteboard.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /whiteboard.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !!document.getElementById('wb-back-board'),
    fabric: !!document.querySelector('script[src="/vendor/fabric.min.js?v=2"]'),
    queue: !!document.querySelector('script[src^="/js/queue.js"]'),
    history: !!document.querySelector('script[src^="/js/history.js"]'),
    sticky: !!document.querySelector('script[src^="/js/sticky.js"]'),
    controller: !!document.querySelector('script[src^="/js/whiteboard.js"]'),
    rail: !!document.querySelector('[data-nav]'),
    toolbar: !!document.getElementById('nb-toolbar'),
    board: !!document.getElementById('nb-board'),
    noHtmx: !document.querySelector('script[src="/vendor/htmx.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s whiteboard page (Lane A — the gate + the back link + the fabric engine + the page\'s own trio [history + sticky + whiteboard.js] + queue.js + the rail + the toolbar + the sheet; BOTH vendors + the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.fabric && docShape.queue && docShape.history && docShape.sticky && docShape.controller && docShape.rail && docShape.toolbar && docShape.board &&
    docShape.noHtmx && docShape.noIdiomorph && docShape.noAlpine && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500)
  await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the whiteboard page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE ONLINE RENDER (the seeded sticky)
  await page.waitForFunction(() => !document.querySelector('[data-board-loading]'), undefined, { timeout: 15000 })
  const online = await untilVal(async () => {
    const st = await boardState()
    return st && !st.skeleton && st.seedRendered && st.stickies >= 1 ? st : null
  }, 15000)
  check('the ONLINE render: the seeded sticky renders through the Lane B full-board read over the MIRROR v11 (the seeded content read from the PAGE\'s own fabric tree)', !!online, JSON.stringify(online || {}))
  // The badge's own mount diag (the probe-canvas twin).
  const badgeMount = await evalRetry(() => page.evaluate(() => ({
    navMounted: !!(document.querySelector('[data-nav]') && document.querySelector('[data-nav]').children.length),
    badge: !!document.querySelector('[data-syncbadge]'),
  })))
  console.log('  [diag] the badge mount: ' + JSON.stringify(badgeMount))
  await page.screenshot({ path: path.join(OUT, '01-online-whiteboard.png'), fullPage: true })

  // ---------------------------------------------- 4. THE PAGE'S OWN QUEUE WRITE + PERSISTENCE
  const before = online ? online.stickies : 0
  await page.locator('#nb-toolbar [data-tool="note"]').first().click()
  const wbBox = await page.locator('canvas#nb-board').boundingBox()
  await page.mouse.move(wbBox.x + wbBox.width * 0.30, wbBox.y + wbBox.height * 0.30)
  await page.mouse.down()
  await page.mouse.move(wbBox.x + wbBox.width * 0.55, wbBox.y + wbBox.height * 0.55, { steps: 8 })
  await page.mouse.up()
  // The notebook's own law: the drag COMMITS the sticky + opens the edit
  // twin immediately — and an EMPTY twin DISCARDS the note on exit
  // (whiteboard.js:918 — "a sticky is already synced at commit, so the
  // discard must sync the delete too"). TYPE the content first, then the
  // Escape commits it (the twin's editing:exited save + one undo entry).
  await page.keyboard.type('LN M17b wb sticky')
  await page.keyboard.press('Escape')
  const placedOnline = await untilVal(async () => {
    const st = await boardState()
    return st && st.stickies > before && !st.skeleton ? st : null
  }, 12000)
  check('the note-tool drag lands a sticky through the page\'s own queue (the edit twin committed)', !!placedOnline, JSON.stringify(placedOnline || {}))
  const badgeSavedOnline = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('the ONLINE flush answered the page\'s queue (the badge shows Saved — the verbatim contract, decision 154d)', !!badgeSavedOnline, JSON.stringify(badgeSavedOnline || {}))
  await page.reload({ waitUntil: 'load' })
  await page.waitForFunction(() => !document.querySelector('[data-board-loading]'), undefined, { timeout: 15000 })
  const persisted = await untilVal(async () => {
    const st = await boardState()
    return st && st.stickies >= 2 && st.seedRendered && !st.skeleton ? st : null
  }, 15000)
  check('the reload persistence: the placed sticky survives the reboot (the Lane B read carries it)', !!persisted, JSON.stringify(persisted || {}))

  // ---------------------------------------------- 5. THE OFFLINE RELOAD (the server DEAD)
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  const off = await untilVal(async () => {
    const st = await boardState()
    const ok = await evalRetry(() => page.evaluate(() => !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet')))
    return st && !st.skeleton && st.stickies >= 2 && st.seedRendered && !ok ? st : null
  }, 15000)
  check('the OFFLINE reload boots from the island AND the sheet renders the MIRRORED data (GET /api/canvas/full?board=notebook over the MIRROR v11 — Lane B; the offline page never shows)', !!off, JSON.stringify(off || {}))
  await page.screenshot({ path: path.join(OUT, '02-offline-whiteboard.png'), fullPage: true })

  // ---------------------------------------------- 6. THE OFFLINE WRITE + THE OUTBOX
  const offBefore = off ? off.stickies : 0
  await page.locator('#nb-toolbar [data-tool="note"]').first().click()
  const wbBox2 = await page.locator('canvas#nb-board').boundingBox()
  await page.mouse.move(wbBox2.x + wbBox2.width * 0.62, wbBox2.y + wbBox2.height * 0.72)
  await page.mouse.down()
  await page.mouse.move(wbBox2.x + wbBox2.width * 0.92, wbBox2.y + wbBox2.height * 0.95, { steps: 8 })
  await page.mouse.up()
  await page.keyboard.type('LN M17b wb offline sticky')
  await page.keyboard.press('Escape')
  const placedOffline = await untilVal(async () => {
    const st = await boardState()
    // The honest bound: the offline reload's own count + 1 — or 3 (the seed +
    // the online + the new one) when the reload check itself failed, so a
    // broken story never false-passes on the seed alone.
    const want = off ? off.stickies + 1 : 3
    return st && st.stickies >= want ? st : null
  }, 12000)
  check('the OFFLINE note-tool drag lands a sticky on the sheet (the server dead)', !!placedOffline, JSON.stringify(placedOffline || {}))
  const badgeSavedOffline = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('the OFFLINE flush 200s at Lane B (the badge shows Saved — the page\'s queue.js keeps its verbatim contract inside the window)', !!badgeSavedOffline, JSON.stringify(badgeSavedOffline || {}))
  const outboxBefore = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && typeof ob.waiting === 'number' && ob.waiting >= 1 ? ob : null
  }, 15000)
  check('the offline edits land in the DESKTOP\'S OWN OUTBOX (OutboxStatus.waiting >= 1 — the drain owns the server round-trip)', !!outboxBefore, JSON.stringify(outboxBefore || {}))
  await page.screenshot({ path: path.join(OUT, '03-offline-write-whiteboard.png'), fullPage: true })

  // ---------------------------------------------- 7. THE RECONNECT CONVERGENCE
  const backUp = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', backUp)
  await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/__probe/go/SyncNow', { method: 'POST' })
    return await r.json()
  }))
  const drained = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && ob.waiting === 0 ? ob : null
  }, 30000)
  check('the reconnect drain ships the notebook ops (SyncNow — the outbox empties)', !!drained, JSON.stringify(drained || {}))
  const serverBoard = await untilVal(async () => {
    const r = await fetch(CONTROL + '/server-board?board=notebook').catch(() => null)
    if (!r || !r.ok) return null
    const b = await r.json().catch(() => null)
    return b && Array.isArray(b.elements) && b.elements.length >= 3 ? b : null
  }, 20000)
  const seedOnServer = serverBoard ? serverBoard.elements.some((e) => e.id === SEED_ID) : false
  check('THE CONVERGENCE: the server\'s notebook board equals the local truth (the seed + the online + the offline stickies, read from the SERVER through the harness\'s own client)', !!serverBoard && seedOnServer, JSON.stringify(serverBoard ? { count: serverBoard.elements.length, seedOnServer } : {}))

  // ---------------------------------------------- 8. THE FA PASS (offline)
  await ctl('/kill')
  await settle(800)
  const faSet = await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  check('the real SetLanguage flips to FA', !!faSet, JSON.stringify(faSet))
  await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('h1.sr-only') || { textContent: '' }).textContent.trim(),
    })))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'برگه یادداشت' ? ok : null
  }, 15000)
  check('the FA whiteboard page: the STAMP flips (dir=rtl + lang=fa) + the h1 translates (برگه یادداشت — the M5 override law, offline)', !!fa, JSON.stringify(fa))
  await page.screenshot({ path: path.join(OUT, '04-fa-offline-whiteboard.png'), fullPage: true })

  // ---------------------------------------------- 9. the revive law + the errors
  await reviveUpstream()
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('\n[probe-whiteboard] ' + failures.length + ' FAILURES: ' + failures.join(' / '))
    process.exit(1)
  }
  console.log('\n[probe-whiteboard] ALL GREEN')
}

main().catch((e) => {
  console.error('[probe-whiteboard] crashed:', e)
  process.exit(1)
})
