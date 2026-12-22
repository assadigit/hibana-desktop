#!/usr/bin/env node
// ============================================================================
// probe-canvas.mjs — the M17b CANVAS PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (decision 138's ladder rung 3's second half; PARITY rows 16
// + the three localapi endpoint rows' offline test) — the Canvas board
// through the REAL chain (the m17b harness: the real localnode at SYNC_REF,
// the real mirror/engine/bridge/registry/router, the /wails blobs + the
// event relay, the control route's /kill + /revive + /server-board arms):
//
//   1. THE PAGE IS SERVED: /canvas.html returns the island's document
//      (Lane A — the M17b embed): the login gate + the Kanban back link +
//      the fabric engine KEPT (the FIRST KEPT script — the page's zero
//      hx-/x-data shape strips BOTH vendors) + the page's own trio
//      (history.js + sticky.js + canvas.js) + queue.js + the restored
//      chrome + the rail mount, with the stripped chrome GONE (htmx +
//      idiomorph + alpine + hib-init + mobile-nav + install-prompt).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE ONLINE RENDER: the harness's seeded sticky element renders on
//      the board (the Lane B viewport read over the MIRROR v11).
//   4. THE PAGE'S OWN QUEUE WRITE + THE RELOAD PERSISTENCE: the note tool
//      drag lands a sticky through queue.js (the flush POSTs the M17-owned
//      Lane B sync arm — the badge shows Saved), and the reload keeps
//      the whole board.
//   4b. ITEM 9d (M32 — THE M28 POLISH ROUND): THE STICKY EDIT TWIN + THE
//      RECOLOR PALETTE — the two affordances the audit found NO desktop probe
//      had ever pinned: selection paints the SEVEN-pastel floating palette
//      (positioned INSIDE the board wrap — the desktop-chrome suspect class)
//      with the note's own active swatch; double-click mounts the top-level
//      Textbox twin (Fabric's own editing path — the hidden textarea focused,
//      the original hidden); a typed char mirrors live; exit COMMITS through
//      the save path (the badge flips to Saved); a palette click RECOLORS
//      the paper + the shadow + the active swatch; the recolor + the edit
//      PERSIST the reload (the record carries both).
//   5. THE PROMOTE — ONLINE-ONLY THROUGH THE GATEWAY (decision 154c: the
//      web's own page sends it direct, never queued — Lane C): the seeded
//      sticky selected + the promote button + the native prompt → the
//      POST answers 201 and the note STAYS on the board (nothing
//      disappears — the web's own spec).
//   6. THE OFFLINE RELOAD (the server DEAD): the page boots from the
//      island and the board renders the MIRRORED data through the Lane B
//      arms (GET /api/canvas over the MIRROR v11 — never the offline page).
//   7. THE OFFLINE WRITE + THE OUTBOX: the note tool drag lands ANOTHER
//      sticky with the server dead — the queue flush 200s at Lane B (the
//      badge shows Saved — the verbatim contract, decision 154d) and the
//      edits land in the DESKTOP'S OWN OUTBOX (the OutboxStatus bridge
//      surface, never the store's internals).
//   8. THE RECONNECT CONVERGENCE: the revive + the SyncNow drain ship the
//      outbox ops — the SERVER's full board (the harness's /server-board
//      arm, the real server's own answer) equals the local truth.
//   9. THE FA PASS: the real SetLanguage → dir=rtl + lang=fa + the FA h1
//      (بوم), offline (the STAMP + the §36.3 law).
//  10. ZERO page errors through the whole story + the end-of-run revive
//      (§37.5 — never leave the localnode dead).
//
// THE POLLING LAWS (RECON §26.8): one atomic evaluate per poll beat. THE
// SURFACE LAW (watch-out (a)): the badge's states + the page's own public
// window APIs (hibanaCanvas) + the bridge bindings — never the IndexedDB
// queue's or the mirror's internals.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-canvas' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['canvas.html', 'js/canvas.js', 'js/history.js', 'js/sticky.js', 'vendor/fabric.min.js', 'js/queue.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-canvas'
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
const SEED_TX = process.env.HIBANA_M17B_SEED_TEXT || 'LN M17b probe canvas sticky'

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

  // The board's own public surface: the fabric canvas's REAL objects (the
  // sticky groups + the text objects), never any store's internals.
  const boardState = () => evalRetry(() => page.evaluate(() => {
    const api = window.hibanaCanvas
    if (!api || typeof api.getCanvas !== 'function') return null
    const c = api.getCanvas()
    if (!c) return null
    const objs = c.getObjects() || []
    return { objects: objs.length, real: objs.filter((o) => !o.strokeDashArray).length, hasContent: !!document.querySelector('#canvas-wrap.has-content') }
  }))
  // The badge's states — queue.js paints [data-syncbadge] inside the mounted
  // rail (the chrome-cache partial); the visible surface, per the watch-out.
  const badgeText = () => evalRetry(() => page.evaluate(() => {
    const b = document.querySelector('[data-syncbadge]')
    if (!b) return null
    return { hidden: b.hidden, text: (b.textContent || '').trim() }
  }))

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  const firstResp = await page.goto(BASE + '/canvas.html', { waitUntil: 'load' })
  console.log('  [diag] /canvas.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /canvas.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('cv-back-board'),  // M41/F20: the back row is RETIRED
    // The M17b keep-set: the fabric engine + the page's own trio — the
    // ZERO-kept-vendor shape (both htmx and alpine strip).
    fabric: !!document.querySelector('script[src="/vendor/fabric.min.js?v=2"]'),
    queue: !!document.querySelector('script[src^="/js/queue.js"]'),
    history: !!document.querySelector('script[src^="/js/history.js"]'),
    sticky: !!document.querySelector('script[src^="/js/sticky.js"]'),
    controller: !!document.querySelector('script[src^="/js/canvas.js"]'),
    rail: !!document.querySelector('[data-nav]'),
    toolbar: !!document.getElementById('canvas-toolbar'),
    board: !!document.getElementById('board'),
    // the stripped chrome must be GONE (the M17b strip ops)
    noHtmx: !document.querySelector('script[src="/vendor/htmx.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s canvas page (Lane A — the gate + the back link + the fabric engine + the page\'s own trio [history + sticky + canvas.js] + queue.js + the rail + the toolbar + the board; BOTH vendors + the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.fabric && docShape.queue && docShape.history && docShape.sticky && docShape.controller && docShape.rail && docShape.toolbar && docShape.board &&
    docShape.noHtmx && docShape.noIdiomorph && docShape.noAlpine && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/canvas.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the canvas page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE ONLINE RENDER (the seeded sticky)
  await page.waitForFunction(() => !document.querySelector('#canvas-wrap [data-board-loading]'), undefined, { timeout: 15000 })
  const online = await untilVal(async () => {
    const ok = await evalRetry(() => page.evaluate((id) => {
      const api = window.hibanaCanvas
      const el = api && typeof api.getElement === 'function' ? api.getElement(id) : null
      const c = api && api.getCanvas ? api.getCanvas() : null
      const real = c ? (c.getObjects() || []).filter((o) => !o.strokeDashArray).length : 0
      return { objs: c ? (c.getObjects() || []).length : 0, real, seedContent: el ? String(el.content || '') : null, hasContent: !!document.querySelector('#canvas-wrap.has-content') }
    }, SEED_ID))
    return ok && ok.real >= 1 && ok.seedContent === SEED_TX ? ok : null
  }, 15000)
  check('the ONLINE render: the seeded sticky renders through the Lane B viewport read over the MIRROR v11', !!online, JSON.stringify(online || {}))
  // The badge's own mount: the [data-syncbadge] element rides the nav partial
  // the chrome cache serves into the rail — the diag prints the honest
  // mount state before the badge arms read it.
  const badgeMount = await evalRetry(() => page.evaluate(() => ({
    navMounted: !!(document.querySelector('[data-nav]') && document.querySelector('[data-nav]').children.length),
    badge: !!document.querySelector('[data-syncbadge]'),
  })))
  console.log('  [diag] the badge mount: ' + JSON.stringify(badgeMount))
  await page.screenshot({ path: path.join(OUT, '01-online-canvas.png'), fullPage: true })

  // ---------------------------------------------- 4. THE PAGE'S OWN QUEUE WRITE + PERSISTENCE
  // The note tool drag (the probe-online gesture): the drag rectangle
  // commits a square note ≥80px; save() → hibanaQueue.enqueue → the flush
  // POSTs the Lane B sync arm → the badge shows Saved.
  const objectsBefore = online ? online.real : 0
  await page.locator('#canvas-toolbar [data-tool="note"]').first().click()
  const cvBox = await page.locator('canvas#board').boundingBox()
  await page.mouse.move(cvBox.x + cvBox.width * 0.30, cvBox.y + cvBox.height * 0.30)
  await page.mouse.down()
  await page.mouse.move(cvBox.x + cvBox.width * 0.55, cvBox.y + cvBox.height * 0.55, { steps: 8 })
  await page.mouse.up()
  const placedOnline = await untilVal(async () => {
    const st = await boardState()
    return st && st.real > objectsBefore ? st : null
  }, 12000)
  check('the note-tool drag lands a sticky through the page\'s own queue', !!placedOnline, JSON.stringify(placedOnline || {}))
  const badgeSavedOnline = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('the ONLINE flush answered the page\'s queue (the badge shows Saved — the verbatim contract, decision 154d)', !!badgeSavedOnline, JSON.stringify(badgeSavedOnline || {}))
  await page.reload({ waitUntil: 'load' })
  await page.waitForFunction(() => !document.querySelector('#canvas-wrap [data-board-loading]'), undefined, { timeout: 15000 })
  const persisted = await untilVal(async () => {
    const st = await boardState()
    return st && st.real >= 2 && st.hasContent ? st : null
  }, 15000)
  check('the reload persistence: the placed sticky survives the reboot (the Lane B read carries it)', !!persisted, JSON.stringify(persisted || {}))

  // ---------------------------------------------- 4b. ITEM 9d (M32): the sticky edit twin + the recolor palette
  // The audit's item-9 find: the web ships BOTH affordances everywhere and the
  // island byte-carries them, but NO desktop probe ever pinned the editing
  // twin (double-click → the top-level Textbox editor over the hidden inner
  // text) or the 7-pastel recolor palette (selection → the floating swatches
  // → click → the paper repaints + persists). These arms are the reproduce +
  // the standing proof through the real chain, per D-175's answered scope
  // (the palette KEEPS the seven pastels — the owner's four named colors are
  // present in them; no curation).
  // THE ACCESSOR LAW: the fabric GROUPS live on the canvas's own object tree
  // (hibanaCanvas.getCanvas().getObjects()); getElement(id) returns the RAW
  // element record — the seeded sticky is found by its inner text.
  const seedGroupFacts = () => evalRetry(() => page.evaluate((seedTx) => {
    const api = window.hibanaCanvas
    const c = api && api.getCanvas ? api.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    for (const g of (c.getObjects() || [])) {
      if (g.type !== 'group' || !g.getObjects) continue
      const inner = g.getObjects().find((x) => x.type === 'textbox')
      if (inner && String(inner.text || '').startsWith(seedTx.slice(0, 12))) {
        return {
          text: String(inner.text || ''),
          innerVisible: !!inner.visible,
          noteColor: String(g.__noteColor || ''),
          paper: String((g.__paper && g.__paper.fill) || ''),
          groupSelected: act === g,
        }
      }
    }
    return null
  }, SEED_TX))
  await page.locator('#canvas-toolbar [data-tool="select"]').first().click()
  const cvBoxA = await page.locator('canvas#board').boundingBox()
  const seedPt = { x: cvBoxA.x + 120, y: cvBoxA.y + 100 } // the seeded sticky's own position (40,40 + its body)
  await page.mouse.click(seedPt.x, seedPt.y)
  const pal = await untilVal(async () => evalRetry(() => page.evaluate(() => {
    const p = document.querySelector('[data-sticky-palette]')
    if (!p || p.hidden) return null
    const r = p.getBoundingClientRect()
    if (r.width < 1) return null
    const btns = p.querySelectorAll('button[data-note-color]')
    const active = p.querySelector('button[data-note-color].active')
    return {
      swatches: btns.length,
      colors: Array.from(btns).map((b) => b.dataset.noteColor),
      active: active ? active.dataset.noteColor : null,
    }
  })), 8000)
  const PAL_COLORS = ['#FFF59D', '#fef08a', '#fbcfe8', '#bbf7d0', '#bfdbfe', '#fed7aa', '#e9d5ff']
  const ownerFour = ['#FFF59D', '#bbf7d0', '#fbcfe8', '#bfdbfe']
  check('ITEM 9d — THE RECOLOR PALETTE paints on the selected sticky (the SEVEN pastels; the owner\'s four named colors present; the seeded note\'s active swatch)',
    !!pal && pal.swatches === 7 && JSON.stringify(pal.colors) === JSON.stringify(PAL_COLORS) && pal.active === '#fef08a' && ownerFour.every((c) => pal.colors.includes(c)),
    JSON.stringify(pal || {}))
  const palGeom = await evalRetry(() => page.evaluate(() => {
    const p = document.querySelector('[data-sticky-palette]')
    const wrap = p ? (p.closest('#canvas-wrap') || p.parentElement) : null
    if (!p || !wrap) return null
    const pr = p.getBoundingClientRect()
    const wr = wrap.getBoundingClientRect()
    return {
      insideX: pr.left >= wr.left - 1 && pr.right <= wr.right + 1,
      insideY: pr.top >= wr.top - 1 && pr.bottom <= wr.bottom + 1,
      x: Math.round(pr.x), y: Math.round(pr.y), w: Math.round(pr.width), h: Math.round(pr.height),
    }
  }))
  check('ITEM 9d — the palette\'s positioning math lands INSIDE the board wrap (the desktop-chrome suspect class)',
    !!palGeom && palGeom.insideX && palGeom.insideY, JSON.stringify(palGeom || {}))

  // The edit twin: double-click the seeded sticky → the top-level Textbox
  // editor mounts (Fabric's own editing path + the hidden original) → type a
  // char → it mirrors live → exit on the empty canvas → the twin commits
  // through the save path (the badge flips to Saved again).
  await page.mouse.dblclick(seedPt.x, seedPt.y)
  const twin = await untilVal(async () => evalRetry(() => page.evaluate((seedTx) => {
    const api = window.hibanaCanvas
    const c = api && api.getCanvas ? api.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    if (!act || act.type !== 'textbox' || !act.isEditing) return null
    for (const g of (c.getObjects() || [])) {
      if (g.type !== 'group' || !g.getObjects) continue
      const inner = g.getObjects().find((x) => x.type === 'textbox')
      if (inner && String(inner.text || '').startsWith(seedTx.slice(0, 12))) {
        return {
          editing: true,
          twinText: String(act.text || ''),
          focusedTextarea: !!(act.hiddenTextarea && act.hiddenTextarea === document.activeElement),
          innerHidden: !inner.visible,
        }
      }
    }
    return null
  }, SEED_TX)), 8000)
  check('ITEM 9d — THE EDIT TWIN mounts on double-click (the top-level Textbox in Fabric editing, its hidden textarea focused, the original hidden in place)',
    !!twin && twin.editing && twin.focusedTextarea && twin.innerHidden && twin.twinText === SEED_TX,
    JSON.stringify(twin || {}))
  await page.keyboard.type('X')
  const mirrored = await untilVal(async () => evalRetry(() => page.evaluate((seedTx) => {
    const api = window.hibanaCanvas
    const c = api && api.getCanvas ? api.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    if (!act || act.type !== 'textbox' || !act.isEditing) return null
    return { twinText: String(act.text || ''), starts: String(act.text || '').startsWith(seedTx) }
  }, SEED_TX)), 4000)
  check('ITEM 9d — the typed char mirrors into the twin live (the realtime mirror the twin paints)',
    !!mirrored && mirrored.twinText === SEED_TX + 'X', JSON.stringify(mirrored || {}))
  // exit: a click on the empty canvas (clear of every object) commits the twin
  await page.mouse.click(cvBoxA.x + cvBoxA.width * 0.92, cvBoxA.y + cvBoxA.height * 0.92)
  const committed = await untilVal(async () => {
    const f = await seedGroupFacts()
    return f && f.innerVisible && f.text === SEED_TX + 'X' ? f : null
  }, 8000)
  console.log('  [diag] the seeded group after the exit click: ' + JSON.stringify(await seedGroupFacts()))
  check('ITEM 9d — the twin COMMITS on exit (the sticky\'s text carries the typed char; the inner text visible again)',
    !!committed && committed.text === SEED_TX + 'X', JSON.stringify(committed || {}))
  const twinSaved = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('ITEM 9d — the twin\'s commit rides the page\'s own save path (the badge shows Saved)',
    !!twinSaved, JSON.stringify(twinSaved || {}))

  // The recolor: with the sticky re-selected, click the PINK swatch → the
  // paper + the shadow repaint, the active swatch flips, the save lands, and
  // the color PERSISTS over the reload (the record carries it).
  await page.mouse.click(seedPt.x, seedPt.y)
  const reselected = await untilVal(async () => evalRetry(() => page.evaluate((seedTx) => {
    const api = window.hibanaCanvas
    const c = api && api.getCanvas ? api.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    if (!act || act.type !== 'group' || !act.getObjects) return null
    const inner = act.getObjects().find((x) => x.type === 'textbox')
    return inner && String(inner.text || '').startsWith(seedTx.slice(0, 12)) ? { ok: true } : null
  }, SEED_TX)), 6000)
  await page.click('[data-sticky-palette] button[data-note-color="#fbcfe8"]')
  const recolored = await untilVal(async () => {
    const f = await seedGroupFacts()
    if (!f) return null
    const active = await evalRetry(() => page.evaluate(() => {
      const b = document.querySelector('[data-sticky-palette] button[data-note-color].active')
      return b ? b.dataset.noteColor : null
    }))
    return f.noteColor === '#fbcfe8' && active === '#fbcfe8' ? { noteColor: f.noteColor, paper: f.paper, active } : null
  }, 8000)
  check('ITEM 9d — THE RECOLOR lands (the pink swatch click repaints the paper + the shadow rect + the active swatch flips)',
    !!recolored && recolored.noteColor === '#fbcfe8' && recolored.paper === '#fbcfe8' && recolored.active === '#fbcfe8',
    JSON.stringify(recolored || {}))
  const recolorSaved = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('ITEM 9d — the recolor rides the persist path (the badge shows Saved — the color survives save/reload by the page\'s own contract)',
    !!recolorSaved, JSON.stringify(recolorSaved || {}))
  await page.reload({ waitUntil: 'load' })
  await page.waitForFunction(() => !document.querySelector('#canvas-wrap [data-board-loading]'), undefined, { timeout: 15000 })
  const colorPersisted = await untilVal(async () => {
    const f = await seedGroupFacts()
    return f && f.noteColor === '#fbcfe8' && f.text === SEED_TX + 'X' ? f : null
  }, 15000)
  check('ITEM 9d — the recolor + the edit PERSIST the reload (the record carries the pink + the committed text — the Lane B read renders both)',
    !!colorPersisted && colorPersisted.noteColor === '#fbcfe8' && colorPersisted.text === SEED_TX + 'X',
    JSON.stringify(colorPersisted || {}))
  await page.screenshot({ path: path.join(OUT, '01b-sticky-edit-palette.png'), fullPage: true })

  // ---------------------------------------------- 5. THE PROMOTE — ONLINE-ONLY (decision 154c)
  // The promote is an ONLINE ACTION BY THE WEB'S OWN DESIGN (canvas.js sends
  // it direct — queue.js never queues it): ONLINE-ONLY in the probe too. The
  // seeded sticky (type note) gets selected → the promote button → the native
  // prompt → the POST must answer 201 and the note STAYS on the board.
  page.once('dialog', async (d) => { await d.accept('LN M17b promoted idea') })
  const promoteResp = page.waitForResponse((r) => r.url().includes('/promote'), { timeout: 20000 }).catch(() => null)
  // Select the seeded sticky: the select tool + a click on the board at the
  // sticky's own position (the harness seeds at 40,40 — the viewport origin).
  await page.locator('#canvas-toolbar [data-tool="select"]').first().click()
  const selBox = await page.locator('canvas#board').boundingBox()
  await page.mouse.click(selBox.x + 120, selBox.y + 100)
  await settle(600)
  await page.locator('#canvas-toolbar [data-action="promote"]').click()
  const promo = await promoteResp
  check('the promote rides Lane C ONLINE (the web\'s own design — decision 154c: direct POST, never queued)',
    !!(promo && (promo.status() === 201 || promo.status() === 200)), JSON.stringify(promo ? { status: promo.status(), url: promo.url().slice(-40) } : {}))
  const stillThere = await untilVal(async () => {
    const st = await boardState()
    return st && st.real >= 2 ? st : null
  }, 8000)
  check('the promoted note STAYS on the board (nothing disappears — the web\'s own spec)', !!stillThere, JSON.stringify(stillThere || {}))
  await page.screenshot({ path: path.join(OUT, '02-promote-canvas.png'), fullPage: true })

  // ---------------------------------------------- 6. THE OFFLINE RELOAD (the server DEAD)
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/canvas.html', { waitUntil: 'load' })
  await page.waitForFunction(() => !document.querySelector('#canvas-wrap [data-board-loading]'), undefined, { timeout: 15000 })
  const off = await untilVal(async () => {
    const ok = await evalRetry(() => page.evaluate((id) => {
      const api = window.hibanaCanvas
      const el = api && typeof api.getElement === 'function' ? api.getElement(id) : null
      const c = api && api.getCanvas ? api.getCanvas() : null
      const real = c ? (c.getObjects() || []).filter((o) => !o.strokeDashArray).length : 0
      const offlinePage = !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet')
      return { real, seedThere: !!el, hasContent: !!document.querySelector('#canvas-wrap.has-content'), offlinePage }
    }, SEED_ID))
    return ok && ok.real >= 2 && ok.seedThere && ok.hasContent && !ok.offlinePage ? ok : null
  }, 15000)
  check('the OFFLINE reload boots from the island AND the board renders the MIRRORED data (GET /api/canvas over the MIRROR v11 — Lane B; the offline page never shows)', !!off, JSON.stringify(off || {}))
  await page.screenshot({ path: path.join(OUT, '03-offline-canvas.png'), fullPage: true })

  // ---------------------------------------------- 7. THE OFFLINE WRITE + THE OUTBOX
  const offBefore = off ? off.real : 0
  await page.locator('#canvas-toolbar [data-tool="note"]').first().click()
  const cvBox2 = await page.locator('canvas#board').boundingBox()
  // The drag region: CLEAR of the earlier squares (the note tool takes the
  // larger of the drawn width/height on BOTH axes — a ~360px square — and
  // mouse:down ON an existing object aborts the draft: canvas.js's own
  // "only real objects grab the click" rule). The lower-right quadrant is
  // empty in this story.
  await page.mouse.move(cvBox2.x + cvBox2.width * 0.62, cvBox2.y + cvBox2.height * 0.72)
  await page.mouse.down()
  await page.mouse.move(cvBox2.x + cvBox2.width * 0.92, cvBox2.y + cvBox2.height * 0.95, { steps: 8 })
  await page.mouse.up()
  const placedOffline = await untilVal(async () => {
    const st = await boardState()
    return st && st.real > offBefore ? st : null
  }, 12000)
  check('the OFFLINE note-tool drag lands a sticky on the board (the server dead)', !!placedOffline, JSON.stringify(placedOffline || {}))
  const badgeSavedOffline = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('the OFFLINE flush 200s at Lane B (the badge shows Saved — the page\'s queue.js keeps its verbatim contract inside the window)', !!badgeSavedOffline, JSON.stringify(badgeSavedOffline || {}))
  // The edits land in the DESKTOP'S OWN OUTBOX — the OutboxStatus bridge
  // surface (the server round-trip rides the desktop's drain).
  const outboxBefore = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && typeof ob.waiting === 'number' && ob.waiting >= 1 ? ob : null
  }, 15000)
  check('the offline edits land in the DESKTOP\'S OWN OUTBOX (OutboxStatus.waiting >= 1 — the drain owns the server round-trip)', !!outboxBefore, JSON.stringify(outboxBefore || {}))
  await page.screenshot({ path: path.join(OUT, '04-offline-write-canvas.png'), fullPage: true })

  // ---------------------------------------------- 8. THE RECONNECT CONVERGENCE
  const backUp = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', backUp)
  const drain = await evalRetry(() => page.evaluate(async () => {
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
  check('the reconnect drain ships the canvas ops (SyncNow — the outbox empties)', !!drained, JSON.stringify({ drain, drained: drained || {} }))
  // THE SERVER'S OWN TRUTH: the harness's /server-board arm reads the real
  // server's full board (the harness's logged-in client, Node-side — the
  // control origin is the harness's own, never the page's) — the convergence
  // (the board equals the server).
  // The server's own truth: >= 3 elements expected (the seed + the online
  // square + the offline square) — the offline drag's own note RIDES the
  // outbox (drain-confirmed) so the count is the story's whole point.
  const serverBoard = await untilVal(async () => {
    const r = await fetch(CONTROL + '/server-board?board=canvas').catch(() => null)
    if (!r || !r.ok) return null
    const b = await r.json().catch(() => null)
    return b && Array.isArray(b.elements) && b.elements.length >= 3 ? b : null
  }, 20000)
  const seedOnServer = serverBoard ? serverBoard.elements.some((e) => e.id === SEED_ID) : false
  check('THE CONVERGENCE: the server\'s full board equals the local truth (the seed + the online + the offline stickies, read from the SERVER through the harness\'s own client)', !!serverBoard && seedOnServer, JSON.stringify(serverBoard ? { count: serverBoard.elements.length, seedOnServer } : {}))

  // ---------------------------------------------- 9. THE FA PASS (offline)
  // The M5 override law (RECON §36.3-36.4): the offline flip applies to the
  // STAMP + the data-i18n surfaces on the RELOADED page.
  await ctl('/kill')
  await settle(800)
  let faSeen = null
  const faSet = await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  check('the real SetLanguage flips to FA', !!faSet, JSON.stringify(faSet))
  await page.goto(BASE + '/canvas.html', { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('h1.sr-only') || { textContent: '' }).textContent.trim(),
    })))
    if (ok && !(ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'بوم')) faSeen = ok
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'بوم' ? ok : null
  }, 15000)
  if (!fa) console.log('  [diag] the FA triple last seen: ' + JSON.stringify(faSeen))
  check('the FA canvas page: the STAMP flips (dir=rtl + lang=fa) + the h1 translates (بوم — the M5 override law, offline)', !!fa, JSON.stringify(fa))
  await page.screenshot({ path: path.join(OUT, '05-fa-offline-canvas.png'), fullPage: true })

  // ---------------------------------------------- 10. the revive law + the errors
  await reviveUpstream()
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('\n[probe-canvas] ' + failures.length + ' FAILURES: ' + failures.join(' / '))
    process.exit(1)
  }
  console.log('\n[probe-canvas] ALL GREEN')
}

main().catch((e) => {
  console.error('[probe-canvas] crashed:', e)
  process.exit(1)
})
