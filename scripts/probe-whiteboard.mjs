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
      // M32/9d: the seeded sticky's text GROWS through the probe's own edit
      // arm (the twin commits the typed char), so the match is the seed's own
      // head — the exact-text form would fail every later arm after the edit.
      if (inner && String(inner.text || '').startsWith(seedTx.slice(0, 12))) seedRendered = true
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
    backLink: !document.getElementById('wb-back-board'),  // M41/F20: the back row is RETIRED
    fabric: !!document.querySelector('script[src="/vendor/fabric.min.js?v=2"]'),
    queue: !!document.querySelector('script[src^="/js/queue.js"]'),
    history: !!document.querySelector('script[src^="/js/history.js"]'),
    sticky: !!document.querySelector('script[src^="/js/sticky.js"]'),
    controller: !!document.querySelector('script[src^="/js/whiteboard.js"]'),
    rail: !!document.querySelector('[data-nav]'),
    toolbar: !!document.getElementById('nb-toolbar'),
    board: !!document.getElementById('nb-board'),
    // M36/S2: htmx RETURNS to the page — the quick-notes pane below the sheet
    // carries the family's own hx- arms (the pane's hx-get mount + the
    // full-card family's attrs); idiomorph + alpine stay stripped (the morph
    // swaps degrade to the honest innerHTML fallback; the page is Alpine-free).
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s whiteboard page (Lane A — the gate + the back link + the fabric engine + the page\'s own trio [history + sticky + whiteboard.js] + queue.js + the rail + the toolbar + the sheet; htmx KEPT (M36/S2 — the notes pane\'s own transport) + idiomorph/alpine + the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.fabric && docShape.queue && docShape.history && docShape.sticky && docShape.controller && docShape.rail && docShape.toolbar && docShape.board &&
    docShape.htmx && docShape.noIdiomorph && docShape.noAlpine && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500)
  await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the whiteboard page (the gate never shows)', true)

  // ---------------------------------------------- 2-bis. M36 (D-180=A): THE QUICK-NOTES PANE
  // The dormant full-card family revived on its own page: the pane below the
  // fabric sheet mounts the family through the UNFLAGGED widget GET (the full
  // face's own grammar — Lane C ONLINE: the real server answers; offline the
  // pane honestly keeps its placeholder, the recorded class). Seed a list note,
  // reload, then read the family: the view radios + the full composer + the
  // list card's own grammar (the title input + the item toggles + the inline
  // add form) — none of which the compact face ever carries.
  await page.goto(BASE + '/whiteboard.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const pane = await untilVal(async () => {
    const st = await evalRetry(() => page.evaluate(() => {
      const pane = document.getElementById('wb-notes-pane')
      const nb = document.getElementById('notebook')
      const card = nb ? nb.querySelector('.note-card[data-kind="list"]') : null
      return {
        pane: !!pane,
        sheet: !!document.getElementById('nb-board'),
        fullFace: !!(nb && !nb.classList.contains('notebook-dash-wrap') && nb.querySelectorAll('.note-view-radio').length === 3),
        composer: !!(nb && nb.querySelector('form[data-note-compose]')),
        title: !!(card && card.querySelector('.note-title')),
        toggle: !!(card && card.querySelector('.hurdle .toggle')),
        addForm: !!(card && card.querySelector('form.note-add')),
        item: !!(card && card.textContent.includes('Localnode fixture list item')),
        radios: nb ? nb.querySelectorAll('.note-view-radio').length : 0,
      }
    }))
    return st && st.pane && st.fullFace && st.composer && st.title && st.toggle && st.addForm && st.item ? st : null
  }, 15000)
  check('M36 — THE QUICK-NOTES PANE mounts the dormant full-card family below the fabric sheet (the view radios + the full composer + the list card\'s title input + the item toggle + the inline add form — the compact face\'s grammar never shows here)',
    !!pane, JSON.stringify(pane || {}))
  // the pane rides BELOW the sheet (the DOM order: #nb-page before #wb-notes-pane)
  const paneOrder = await evalRetry(() => page.evaluate(() => {
    const sheet = document.getElementById('nb-page')
    const pane = document.getElementById('wb-notes-pane')
    if (!sheet || !pane) return null
    return { below: sheet.getBoundingClientRect().bottom <= pane.getBoundingClientRect().top + 1 }
  }))
  check('M36 — the pane sits BELOW the fabric sheet (the page\'s own scroll; the sheet\'s height law untouched)',
    !!paneOrder && paneOrder.below, JSON.stringify(paneOrder || {}))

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

  // ---------------------------------------------- 4b. ITEM 9d (M32): the sticky edit twin + the recolor palette
  // The canvas probe's twin arms, mirrored on the NOTEBOOK's own surface: the
  // sheet's stickies carry the same editing twin (double-click → the
  // top-level Textbox editor) + the same 7-pastel floating palette; the
  // audit found NO desktop probe had pinned either one here either. The
  // whiteboard's own canonical pastel accessor is __lightColor (objectToData
  // saves IT — the paper fill may be dark-themed); the select tool is the
  // default "move" tool.
  const seedGroupFacts = () => evalRetry(() => page.evaluate((seedTx) => {
    const nb = window.hibanaNotebook
    const c = nb && nb.getCanvas ? nb.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    for (const g of (c.getObjects() || [])) {
      if (g.type !== 'group' || !g.getObjects) continue
      const inner = g.getObjects().find((x) => x.type === 'textbox')
      if (inner && String(inner.text || '').startsWith(seedTx.slice(0, 12))) {
        return {
          text: String(inner.text || ''),
          innerVisible: !!inner.visible,
          lightColor: String(g.__lightColor || ''),
          paper: String((g.__paper && g.__paper.fill) || ''),
          groupSelected: act === g,
        }
      }
    }
    return null
  }, SEED_TX))
  const wbBoxA = await page.locator('canvas#nb-board').boundingBox()
  const seedPt = { x: wbBoxA.x + 120, y: wbBoxA.y + 100 } // the seeded sticky's own position (40,40 + its body)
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
    const host = p ? (p.closest('#nb-page') || p.parentElement) : null
    if (!p || !host) return null
    const pr = p.getBoundingClientRect()
    const hr = host.getBoundingClientRect()
    return {
      insideX: pr.left >= hr.left - 1 && pr.right <= hr.right + 1,
      insideY: pr.top >= hr.top - 1 && pr.bottom <= hr.bottom + 1,
      x: Math.round(pr.x), y: Math.round(pr.y), w: Math.round(pr.width), h: Math.round(pr.height),
    }
  }))
  check('ITEM 9d — the palette\'s positioning math lands INSIDE the notebook page (the desktop-chrome suspect class)',
    !!palGeom && palGeom.insideX && palGeom.insideY, JSON.stringify(palGeom || {}))

  // The edit twin: double-click the seeded sticky → the top-level Textbox
  // editor mounts → type a char → it mirrors live → exit on the empty sheet
  // → the twin commits through the save path (the badge flips to Saved).
  await page.mouse.dblclick(seedPt.x, seedPt.y)
  const twin = await untilVal(async () => evalRetry(() => page.evaluate((seedTx) => {
    const nb = window.hibanaNotebook
    const c = nb && nb.getCanvas ? nb.getCanvas() : null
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
  const mirrored = await untilVal(async () => evalRetry(() => page.evaluate(() => {
    const nb = window.hibanaNotebook
    const c = nb && nb.getCanvas ? nb.getCanvas() : null
    if (!c) return null
    const act = c.getActiveObject ? c.getActiveObject() : null
    if (!act || act.type !== 'textbox' || !act.isEditing) return null
    return { twinText: String(act.text || '') }
  })), 4000)
  check('ITEM 9d — the typed char mirrors into the twin live (the realtime mirror the twin paints)',
    !!mirrored && mirrored.twinText === SEED_TX + 'X', JSON.stringify(mirrored || {}))
  // exit: a click on the empty sheet (clear of every object) commits the twin
  await page.mouse.click(wbBoxA.x + wbBoxA.width * 0.92, wbBoxA.y + wbBoxA.height * 0.92)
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

  // The recolor: re-select the sticky + click the PINK swatch → the paper
  // repaints + the canonical pastel flips + the save lands + the reload
  // persists the pair.
  await page.mouse.click(seedPt.x, seedPt.y)
  await page.click('[data-sticky-palette] button[data-note-color="#fbcfe8"]')
  const recolored = await untilVal(async () => {
    const f = await seedGroupFacts()
    if (!f) return null
    const active = await evalRetry(() => page.evaluate(() => {
      const b = document.querySelector('[data-sticky-palette] button[data-note-color].active')
      return b ? b.dataset.noteColor : null
    }))
    return f.lightColor === '#fbcfe8' && active === '#fbcfe8' ? { lightColor: f.lightColor, paper: f.paper, active } : null
  }, 8000)
  check('ITEM 9d — THE RECOLOR lands (the pink swatch click repaints the paper + the canonical pastel + the active swatch flips)',
    !!recolored && recolored.lightColor === '#fbcfe8' && recolored.active === '#fbcfe8',
    JSON.stringify(recolored || {}))
  const recolorSaved = await untilVal(async () => {
    const b = await badgeText()
    return b && !b.hidden && /Saved|ذخیره/.test(b.text) ? b : null
  }, 15000)
  check('ITEM 9d — the recolor rides the persist path (the badge shows Saved — the color survives save/reload by the page\'s own contract)',
    !!recolorSaved, JSON.stringify(recolorSaved || {}))
  await page.reload({ waitUntil: 'load' })
  await page.waitForFunction(() => !document.querySelector('[data-board-loading]'), undefined, { timeout: 15000 })
  const colorPersisted = await untilVal(async () => {
    const f = await seedGroupFacts()
    return f && f.lightColor === '#fbcfe8' && f.text === SEED_TX + 'X' ? f : null
  }, 15000)
  check('ITEM 9d — the recolor + the edit PERSIST the reload (the record carries the pink + the committed text — the Lane B read renders both)',
    !!colorPersisted && colorPersisted.lightColor === '#fbcfe8' && colorPersisted.text === SEED_TX + 'X',
    JSON.stringify(colorPersisted || {}))
  await page.screenshot({ path: path.join(OUT, '01b-sticky-edit-palette.png'), fullPage: true })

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
  // M37 (the outbox-read dig): the rows the standing queue actually holds —
  // the evidence channel's own health arm, proven on EVERY run (the step-7
  // failure print rides this channel; a broken route would turn the next
  // marginal hit blind again). The story's standing rows are all
  // canvas_element.sync ops in the pending birth state (the seed edit +
  // the online sticky + the offline sticky — write_canvas.go's one op per
  // element, the M17 coalescing collapsing same-element edits).
  const rowsBefore = await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/__probe/go/OutboxRows', { method: 'POST' })
    return await r.json()
  }))
  check('M37 — the outbox rows are visible through the probe channel (ListOutbox projected: seq/entity/entity_id/state/attempts/created_at/last_error, NO payload — the evidence arm the drain check\'s failure print rides)',
    Array.isArray(rowsBefore) && rowsBefore.length >= 1 &&
      rowsBefore.every((r2) => r2.entity === 'canvas_element.sync' && r2.state === 'pending' && typeof r2.created_at === 'string' && typeof r2.seq === 'number'),
    JSON.stringify(rowsBefore))
  await page.screenshot({ path: path.join(OUT, '03-offline-write-whiteboard.png'), fullPage: true })

  // ---------------------------------------------- 7. THE RECONNECT CONVERGENCE
  const backUp = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', backUp)
  await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/__probe/go/SyncNow', { method: 'POST' })
    return await r.json()
  }))
  // M36/S4 (the flake pair's real dig): the check's own evidence — the last
  // OutboxStatus snapshot + the poll count print on failure (the M31/M32/M35
  // marginal class was re-recorded blind: the poll's last value was dropped,
  // so a hit could never name WHICH state it kept reading). The next
  // occurrence now carries its state in the failure detail.
  //
  // M37 (the outbox-read dig, D-184): the half-window RE-NUDGE + the row-list
  // evidence. The m17b harness runs NO sync loop (the write hook only emits
  // the event) — a row born after the manual round stands for the whole 30s
  // window while the PRODUCT would ship it ~2s later via the loop's
  // WakeWrite debounce (G9). ONE extra SyncNow at the half-window models the
  // product's own reconnect wake (WakeOnline): a WEDGED queue still reds
  // (the extra round makes no progress on a held row), while a legitimate
  // late row drains and the check greens WITH its own diag — the pre-nudge
  // snapshot + the standing rows through the OutboxRows channel — so a
  // manifested class stays visible in the log even when the nudge saves
  // the check.
  let lastOb = null
  let polls = 0
  const nudgeT0 = Date.now()
  let nudged = false
  let nudgeRows = null
  const drained = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    polls++
    lastOb = ob
    if (!nudged && ob && ob.waiting > 0 && Date.now() - nudgeT0 >= 15000) {
      nudged = true
      nudgeRows = await evalRetry(() => page.evaluate(async () => {
        const r = await fetch('/__probe/go/OutboxRows', { method: 'POST' })
        return await r.json()
      }))
      console.log('  [diag] M37 half-window re-nudge: the outbox still holds work at 15s — ' +
        JSON.stringify(ob) + ' rows=' + JSON.stringify(nudgeRows) +
        ' — firing ONE extra SyncNow (the product\'s own reconnect wake; the harness runs no loop)')
      await evalRetry(() => page.evaluate(async () => {
        const r = await fetch('/__probe/go/SyncNow', { method: 'POST' })
        return await r.json()
      }))
    }
    return ob && ob.waiting === 0 ? ob : null
  }, 30000)
  // M37: the failure detail carries the ACTUAL standing rows (RECON §68's
  // recorded plan): created_at discriminates a row born AFTER the round
  // (the harness no-loop gap — the re-nudge's own class) from a row the
  // round shipped but the queue still holds (the read's own lie — the
  // print IS the repro).
  let failRows = null
  if (!drained) {
    failRows = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxRows', { method: 'POST' })
      return await r.json()
    }))
  }
  check('the reconnect drain ships the notebook ops (SyncNow — the outbox empties; the M37 half-window re-nudge models the product\'s reconnect wake, D-184)',
    !!drained,
    JSON.stringify(lastOb || {}) + ' polls=' + polls + ' nudged=' + nudged +
      (nudged ? ' nudgeRows=' + JSON.stringify(nudgeRows) : '') +
      (failRows ? ' rows=' + JSON.stringify(failRows) : ''))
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
