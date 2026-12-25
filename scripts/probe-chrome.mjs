#!/usr/bin/env node
// ============================================================================
// probe-chrome.mjs — THE M9 CHROME RESTORATION PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (offline-1to1 Phase 4, spec §3.4 + D-07/G18 — the chrome is
// LIVE on the island pages, through the REAL chain): the restored shell
// chrome on the sparks page (the richest chrome surface: the FAB + queue.js
// + the palette + zen + the rail + the g-keys):
//
//   1. THE SERVED DOC IS THE CHROME-RESTORED ISLAND PAGE (Lane A): the KEPT
//      chrome tags (app.js/queue.js/nav.js/command-palette.js/zen-mode/
//      micro-interactions/go-to/touch-drag) + the desktop-owned chain +
//      desktop-nav.js + the FAB stack + the [data-nav] rail mount + the login
//      gate + the Kanban back link.
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE RAIL MOUNTS: desktop-nav.js fetches /api/nav (the chrome cache) —
//      the rail markup + the account chip + the theme toggle paint.
//   4. THE RAIL PANEL answers from the MIRROR (this round's own Lane B read
//      model): the sparks panel opens with the seeded families ONLINE, and
//      STILL renders with the server DEAD (the eight mirrored lists; the
//      Coming-up client-tasks list is the honest degraded [] — decision 135's
//      other half, no client tasks seeded).
//   5. THE COMMAND PALETTE (Ctrl+K): opens; its search arm's HONEST ONLINE
//      behavior (the seeded project's row answers through Lane D — the live
//      server) and its HONEST OFFLINE behavior — THE M26 FLIP (the server
//      dead: the palette's search answers the MIRROR's truth at Lane B over
//      the v15 FTS family, so the seeded row stays PRESENT — never
//      fabricated, never the old honest-empty; the §38.1 coupling closed).
//   6. ZEN MODE (Ctrl+.): body.zen-mode + the exit pill; Esc exits.
//   7. THE VIM G-KEYS: g k → /kanban (the island's board doc answers).
//   8. THE MICRO-INTERACTIONS: a To-do checkbox's is-just-done pop on
//      /to-do-list (the delegated task-pop animation).
//   9. THE FAB'S THREE WRITES OFFLINE (the server DEAD): the quick note
//      (POST /api/notes — S22's owned family), the idea create (queue.js's
//      enqueue + flush → POST /api/projects — S17/S24's family), and the
//      project create (POST /api/projects — S17) — each lands in the mirror +
//      the REAL OUTBOX counts all three ops (the real OutboxStatus binding);
//      the queue.js badge (the web's own UI arm) rides its IndexedDB drain.
//  10. THE RECONNECT ROUND: the real SyncNow ships the queue; the outbox
//      reaches zero; the FAB's idea renders on the reloaded shelf (the
//      server truth pulled back).
//  11. THE FA PASS (the real SetLanguage offline — the M5 override law
//      §36.3/§36.4) + THE DARK PASS + ZERO page errors + the end-of-run
//      revive law (§37.5).
//
// THE POLLING LAWS (RECON §26.8): one atomic evaluate per poll beat; the
// evalRetry law (d) for the post-sync reload race.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-chrome' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['sparks.html', 'js/app.js', 'js/queue.js', 'js/nav.js', 'js/command-palette.js', 'js/zen-mode.js', 'js/micro-interactions.js', 'js/go-to.js', 'js/touch-drag.js', 'js/desktop-nav.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js', 'logo-square-light.png', 'logo-square-dark.png']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-chrome'
const SEED_TITLE = process.env.HIBANA_PROBE_SEED_TITLE
const SEED_FOLDER = process.env.HIBANA_PROBE_SEED_FOLDER
if (!BASE || !CONTROL || !STATE_FILE || !SEED_TITLE || !SEED_FOLDER) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE/HIBANA_PROBE_SEED_TITLE/HIBANA_PROBE_SEED_FOLDER must be set (the m9 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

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
  page.on('pageerror', (e) => pageErrors.push((e && e.stack) ? e.stack : String(e)))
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
  const outboxStatus = () => page.evaluate(() => window.go.desktop.API.OutboxStatus())

  // ------------------------------------------------ 1. the unauthed boot + login
  const firstResp = await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  console.log('  [diag] /sparks.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /sparks.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('sp-back-board'),  // M41/F20: the back row is RETIRED
    app: !!document.querySelector('script[src^="/js/app.js"]'),
    queue: !!document.querySelector('script[src^="/js/queue.js"]'),
    nav: !!document.querySelector('script[src^="/js/nav.js"]'),
    palette: !!document.querySelector('script[src^="/js/command-palette.js"]'),
    zen: !!document.querySelector('script[src^="/js/zen-mode.js"]'),
    micro: !!document.querySelector('script[src^="/js/micro-interactions.js"]'),
    goTo: !!document.querySelector('script[src^="/js/go-to.js"]'),
    touch: !!document.querySelector('script[src^="/js/touch-drag.js"]'),
    navMounter: !!document.querySelector('script[src^="/js/desktop-nav.js"]'),
    fab: !!document.querySelector('.fab-stack[data-fab]'),
    fabToggle: !!document.querySelector('[data-fab-toggle]'),
    railMount: !!document.querySelector('[data-nav]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noAlpine: !document.querySelector('script[src^="/vendor/alpine.min.js"]'),
  }))
  check('THE SERVED DOC IS THE CHROME-RESTORED ISLAND PAGE (the kept chrome chain + the FAB + the rail mount + the desktop chain; hib-init/mobile-nav/boot/alpine still stripped)',
    docShape.gate && docShape.backLink && docShape.app && docShape.queue && docShape.nav && docShape.palette && docShape.zen && docShape.micro && docShape.goTo && docShape.touch && docShape.navMounter && docShape.fab && docShape.fabToggle && docShape.railMount && docShape.noHibInit && docShape.noMobileNav && docShape.noBoot && docShape.noAlpine,
    JSON.stringify(docShape))
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload

  // ------------------------------------------------ 2. the rail mounts (online)
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the chrome-restored page (the gate never shows)', true)
  const rail = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const mount = document.querySelector('[data-nav]')
      const rail = mount ? mount.querySelector('nav.rail') : null
      return {
        rail: !!rail,
        icons: rail ? rail.querySelectorAll('.rail-btn').length : 0,
        userChip: !!document.querySelector('[data-user]'),
        toggle: !!document.querySelector('[data-theme-toggle]'),
        brand: !!document.querySelector('.rail-logo'),
      }
    }))
    return ok.rail && ok.icons >= 5 ? ok : null
  }, 15000)
  check('THE RAIL MOUNTS: desktop-nav.js fetches /api/nav (the chrome cache) — the rail icons + the account chip + the theme toggle + the brand logo paint',
    !!rail, rail ? JSON.stringify(rail) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '01-chrome-rail-online.png') })

  // ------------------------------------------------ 3. the rail panel (online)
  // The sparks icon (data-rail-panel + data-rail-nav) on /sparks.html opens the
  // panel AND re-targets the SAME page (go('/sparks.html') — the tap-to-top no-op),
  // so the panel render is observable without leaving the page. The /api/rail
  // read rides Lane D ONLINE here; the OFFLINE arm (below) is this round's own
  // Lane B read model.
  await page.click('a[data-rail-panel="sparks"]')
  const panelOnline = await until(async () => {
    const ok = await evalRetry(() => page.evaluate((folder) => {
      const box = document.querySelector('[data-rail-panel-box]')
      const body = box ? box.querySelector('.rail-panel-body') : null
      return {
        open: !!(box && !box.hidden),
        folder: body ? body.textContent.includes(folder) : false,
      }
    }, SEED_FOLDER))
    return ok && ok.open && ok.folder ? ok : null
  }, 12000)
  if (!panelOnline) {
    const dump = await evalRetry(() => page.evaluate(() => {
      const box = document.querySelector('[data-rail-panel-box]')
      const body = box ? box.querySelector('.rail-panel-body') : null
      return {
        hidden: box ? box.hidden : null,
        text: body ? body.textContent.slice(0, 300) : null,
        groups: body ? body.querySelectorAll('.rail-group').length : 0,
      }
    }))
    console.log('  [diag] panel online dump: ' + JSON.stringify(dump))
  }
  check('THE RAIL PANEL opens with the seeded folder + spark (the /api/rail read, online through the real chain)',
    !!panelOnline, panelOnline ? JSON.stringify(panelOnline) : 'never settled')
  await page.keyboard.press('Escape') // close the panel
  await settle(300)

  // ------------------------------------------------ 4. the palette ONLINE (Ctrl+K)
  await page.keyboard.press('Control+k')
  await page.waitForSelector('#cmdk-dialog', { state: 'visible', timeout: 6000 })
  check('THE COMMAND PALETTE opens on Ctrl+K', true)
  await page.fill('#cmdk-input', SEED_TITLE.slice(0, 12))
  const palOnline = await until(async () => {
    const hit = await evalRetry(() => page.evaluate((title) => {
      const list = document.getElementById('cmdk-list')
      return list ? list.textContent.includes(title) : false
    }, SEED_TITLE))
    return hit
  }, 10000)
  check('the palette\'s search arm answers ONLINE (the seeded project row — Lane D, the live server)', !!palOnline)
  await page.keyboard.press('Escape') // close the palette
  await settle(300)
  await page.screenshot({ path: path.join(OUT, '02-palette-online.png') })

  // ------------------------------------------------ 5. zen mode (Ctrl+.)
  await page.keyboard.press('Control+.')
  const zen = await until(async () => evalRetry(() => page.evaluate(() => ({
    on: document.body.classList.contains('zen-mode'),
    pill: !!document.querySelector('.zen-exit'),
  }))), 4000)
  check('ZEN MODE toggles on Ctrl+. (body.zen-mode + the exit pill)', !!zen && zen.on && zen.pill, JSON.stringify(zen))
  await page.screenshot({ path: path.join(OUT, '03-zen.png') })
  await page.keyboard.press('Escape')
  const zenOff = await until(async () => evalRetry(() => page.evaluate(() => !document.body.classList.contains('zen-mode'))), 4000)
  check('Esc exits zen mode', zenOff)

  // ------------------------------------------------ 6. the offline reload + the rail panel OFFLINE
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the chrome-restored page boots with the server DEAD (the island doc lane)', true)
  const railOff = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => !!document.querySelector('[data-nav] nav.rail')))
    return ok
  }, 15000)
  check('the rail still mounts OFFLINE (the chrome cache\'s last-known partial)', !!railOff)
  await page.click('a[data-rail-panel="sparks"]')
  await settle(800) // the panel's async render (the boot-restore's twin render
  // can collide with the click's — the settle lets the fetch + the render land)
  const panelOff = await until(async () => {
    const ok = await evalRetry(() => page.evaluate((folder) => {
      const box = document.querySelector('[data-rail-panel-box]')
      const body = box ? box.querySelector('.rail-panel-body') : null
      return {
        open: !!(box && !box.hidden),
        folder: body ? body.textContent.includes(folder) : false,
        failed: body ? body.textContent.includes('Could not reach the server') : false,
      }
    }, SEED_FOLDER))
    return ok && ok.open ? ok : null
  }, 12000)
  if (!panelOff || !panelOff.folder) {
    const dump = await evalRetry(() => page.evaluate(() => {
      const box = document.querySelector('[data-rail-panel-box]')
      const body = box ? box.querySelector('.rail-panel-body') : null
      return { hidden: box ? box.hidden : null, text: body ? body.textContent.slice(0, 300) : null }
    }))
    console.log('  [diag] panel offline dump: ' + JSON.stringify(dump))
  }
  check('THE RAIL PANEL still renders OFFLINE from the MIRROR (Lane B\'s read model — the seeded families render; the Coming-up list is the honest degraded empty)',
    !!panelOff && panelOff.folder && !panelOff.failed, panelOff ? JSON.stringify(panelOff) : 'never settled')
  await page.keyboard.press('Escape')
  await settle(300)

  // ------------------------------------------------ 7. the palette OFFLINE (the M26 flip — Lane B)
  await page.keyboard.press('Control+k')
  await page.waitForSelector('#cmdk-dialog', { state: 'visible', timeout: 6000 })
  await page.fill('#cmdk-input', SEED_TITLE.slice(0, 12))
  await settle(1200) // the search arm's MIRROR answer settles (the M26 flip — Lane B owns offline)
  const palOff = await evalRetry(() => page.evaluate((title) => {
    const list = document.getElementById('cmdk-list')
    return {
      serverHit: list ? list.textContent.includes(title) : false,
      open: !!(document.getElementById('cmdk-dialog') && document.getElementById('cmdk-dialog').open),
    }
  }, SEED_TITLE))
  check('the palette\'s search arm answers the MIRROR\'S TRUTH OFFLINE — THE M26 FLIP (the server dead: the seeded row stays PRESENT through Lane B over the warm mirror\'s v15 FTS family — never fabricated, the §38.1 honest-empty era closed)',
    !!palOff && palOff.open && !!palOff.serverHit, palOff ? JSON.stringify(palOff) : 'never evaluated')
  // The palette stays USABLE: clear the query → the actions list renders.
  await page.fill('#cmdk-input', '')
  await settle(600)
  const palUsable = await evalRetry(() => page.evaluate(() => {
    const list = document.getElementById('cmdk-list')
    return {
      rows: list ? list.querySelectorAll('.cmdk-item').length : 0,
      open: !!(document.getElementById('cmdk-dialog') && document.getElementById('cmdk-dialog').open),
    }
  }))
  check('the palette stays USABLE offline (the cleared query renders the actions list)',
    !!palUsable && palUsable.open && palUsable.rows >= 1, JSON.stringify(palUsable))
  await page.keyboard.press('Escape')
  await settle(300)
  await page.screenshot({ path: path.join(OUT, '04-chrome-offline.png') })

  // ------------------------------------------------ 8. the g-keys (g k → the board)
  await page.keyboard.press('g')
  await page.keyboard.press('k')
  const onBoard = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => !!document.getElementById('db-board')))
    return ok
  }, 12000)
  check('THE VIM G-KEYS navigate (g k → the island\'s board document answers)', !!onBoard)

  // ------------------------------------------------ 8b. M32: the toolbar's sync pair + the switch popover vs the rail
  // ITEM 6d (the M28 polish round's final slice): the desktop toolbar's Sync CTA
  // and Refresh carried the BYTE-IDENTICAL refresh glyph (the audit's :1191/:1497
  // find — the owner's named friction). The Sync CTA now carries the EXCHANGE
  // shape (the web chip-render family's syncing glyph — the push+pull metaphor);
  // Refresh keeps the circular arrows. The arm pins the pair DISTINCT.
  const syncPair = await evalRetry(() => page.evaluate(() => {
    const sy = document.getElementById('db-sync-button')
    const re = document.getElementById('db-refresh-button')
    if (!sy || !re) return { present: false }
    const paths = (b) => Array.from(b.querySelectorAll('svg path')).map((p) => p.getAttribute('d') || '').join(' ')
    return { present: true, sync: paths(sy), refresh: paths(re), distinct: paths(sy) !== paths(re) }
  }))
  check('ITEM 6d — THE SYNC PAIR is DISTINCT (the toolbar Sync CTA = the exchange shape [M8 3v14]; Refresh keeps the circular arrows [M23 4v6h-6]; never the byte-identical pair again)',
    !!syncPair && syncPair.present && syncPair.distinct && /M8 3v14/.test(syncPair.sync) && /M23 4v6h-6/.test(syncPair.refresh),
    JSON.stringify(syncPair || {}))

  // ITEM 5d (the same round): the project-switcher popover vs the EDGE-AUTO rail
  // (the /kanban rail-edge page): the popover opens under the title at the
  // board's left edge, and the pointer hovering the start edge slides the icon
  // rail back in as an overlay — the owner reads the two as colliding (the
  // popover paints above the rail, covering it). The arm opens the popover,
  // expands the rail through the real edge-zone hover, and requires the
  // popover's left edge to CLEAR the revealed rail's right edge — the
  // desktop-owned offset's own law (the F-7 arm that lands with the fix).
  if (onBoard) {
    await page.click('#db-project-switch')
    const popOpen = await until(async () => evalRetry(() => page.evaluate(() => {
      const p = document.getElementById('db-switch-pop')
      return !!(p && !p.hidden && p.getBoundingClientRect().height > 0)
    })), 8000)
    // hover the start-edge tripwire (the 1rem zone) so nav.js slides the icon
    // rail back in as the overlay (body.rail-edge-open)
    await page.mouse.move(8, 320)
    await settle(450)
    const geo = await evalRetry(() => page.evaluate(() => {
      const pop = document.getElementById('db-switch-pop')
      const rail = document.querySelector('.rail')
      if (!pop || !rail) return null
      const pr = pop.getBoundingClientRect()
      const rr = rail.getBoundingClientRect()
      return {
        railEdge: document.body.classList.contains('rail-edge'),
        railOpen: document.body.classList.contains('rail-edge-open'),
        rail: { x: Math.round(rr.left), right: Math.round(rr.right), w: Math.round(rr.width) },
        pop: { x: Math.round(pr.left), y: Math.round(pr.y), w: Math.round(pr.width) },
        // the collision law: the popover's left edge must sit at or past the
        // revealed rail's right edge (the rail never under the popover)
        overlap: pr.left < rr.right - 1,
      }
    }))
    console.log('  [diag] the popover-vs-rail geometry: ' + JSON.stringify(geo))
    check('ITEM 5d — THE SWITCH POPOVER clears the revealed edge rail (the popover open + the rail expanded through the real zone hover, no overlap — the owner\'s named collision closed)',
      !!geo && geo.railOpen && !geo.overlap, JSON.stringify(geo || {}))
    await page.keyboard.press('Escape')
    await page.mouse.move(620, 320)
    await settle(350)
  }

  // ------------------------------------------------ 9. micro-interactions (the delegated pop)
  // The pop's OWN surface is the dashboard's to-do preview (decision 134 —
  // the dashboard page is deferred); on the island pages the file rides the
  // chain as the delegated document listener. The probe proves the listener
  // is LIVE: a real change event from a checkbox inside a .sadhana-card
  // scope (the file's own selector) must pick up the is-just-done class
  // inside the 0.32s animation window.
  const popped = await (async () => {
    const armed = await page.evaluate(() => {
      const scope = document.createElement('div')
      scope.className = 'sadhana-card'
      const cb = document.createElement('input')
      cb.type = 'checkbox'
      scope.appendChild(cb)
      document.body.appendChild(scope)
      cb.checked = true
      cb.dispatchEvent(new Event('change', { bubbles: true }))
      return true
    })
    if (!armed) return { found: false }
    const deadline = Date.now() + 2500
    while (Date.now() < deadline) {
      try {
        const cls = await page.evaluate(() => {
          const cb = document.querySelector('.sadhana-card input[type="checkbox"]')
          return cb ? cb.className : ''
        })
        if (String(cls).includes('is-just-done')) return { found: true, cls }
      } catch {}
      await new Promise((r) => setTimeout(r, 60))
    }
    return { found: false }
  })()
  check('MICRO-INTERACTIONS: the delegated listener is LIVE (a real change event picks up is-just-done within the 0.32s window)',
    !!popped.found, JSON.stringify(popped))

  // ------------------------------------------------ 10. THE FAB's three writes OFFLINE
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  let base = 0
  try { base = (await outboxStatus()).waiting } catch {}
  // (a) the quick note — POST /api/notes (S22's family)
  await page.click('[data-fab-toggle]')
  await settle(300)
  await page.click('[data-notequickadd]')
  await page.waitForSelector('#quicknote-dialog', { state: 'visible', timeout: 6000 })
  await page.fill('#quicknote-text', 'm9 probe chrome offline quick note')
  await page.click('#quicknote-save')
  await settle(800)
  const qnOpen = await page.evaluate(() => !(document.getElementById('quicknote-dialog') || { open: true }).open)
  check('THE FAB\'s QUICK-NOTE write lands OFFLINE (the modal closes on the 201 — S22\'s owned family through Lane B)', qnOpen)
  // (b) the idea create — queue.js's enqueue + flush → POST /api/projects (S17/S24's family)
  await page.click('[data-fab-toggle]')
  await settle(300)
  await page.click('[data-quickadd-open]')
  await page.waitForSelector('#quickadd-dialog', { state: 'visible', timeout: 6000 })
  await page.fill('#qa-title', 'M9 probe chrome offline idea')
  await page.click('#qa-save')
  // the queue.js flush drains through Lane B (the IndexedDB queue empties);
  // the success path reloads/refreshes the shelf.
  const ideaSaved = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      closed: !(document.getElementById('quickadd-dialog') || { open: true }).open,
    })))
    return ok.closed ? ok : null
  }, 12000)
  check('THE FAB\'s IDEA write lands OFFLINE (queue.js enqueues + flushes through Lane B — the S24 kept-htmx shape; the modal closes on the drain)', !!ideaSaved)
  // (c) the project create — POST /api/projects (S17's family)
  await page.click('[data-fab-toggle]')
  await settle(300)
  await page.click('[data-projectquickadd]')
  await page.waitForSelector('#projectadd-dialog', { state: 'visible', timeout: 6000 })
  await page.fill('#pa-title', 'M9 probe chrome offline project')
  await page.click('#pa-save')
  // the project-add's success path navigates to /project.html — an ISLAND
  // document since M22b (the mirror-v12 round's page half): offline it boots
  // from the island AND the fragment renders the just-created row FROM THE
  // MIRROR (Lane B) — the desktop's own offline page never shows; the WRITE
  // already landed in the outbox either way. Return to the sparks page
  // FIRST, then read the binding.
  await settle(1200)
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const obFAB = await outboxStatus()
  // P&T D1 re-record: the count moved 3 -> 4. The project-add's success path
  // navigates to /project.html (the M22b island document), and the page's
  // own entry now fires the P&T check-in POST (project-page.js v93's
  // once-guard) — the fourth queued op is the project.checkin stamp, the
  // offline write the pack's Session 3 prescribes.
  check('THE FAB\'S THREE WRITES + THE CHECK-IN queue OFFLINE through the REAL outbox (the OutboxStatus binding counts all four: the note + the idea + the project + the project page\'s own check-in stamp — the P&T D1 addition)',
    obFAB && obFAB.waiting === base + 4, JSON.stringify(obFAB))
  await page.screenshot({ path: path.join(OUT, '05-fab-writes-offline.png') })

  // ------------------------------------------------ 11. THE RECONNECT ROUND
  await ctl('/revive')
  const back = await (async () => {
    const deadline = Date.now() + 60000
    while (Date.now() < deadline) {
      const r = await fetch(state.base + '/api/health').catch(() => null)
      if (r && r.ok) return true
      await settle(1000)
    }
    return false
  })()
  check('the upstream revived (the harness round-trip)', back)
  const synced = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('the real SyncNow ships the queue', !!synced, JSON.stringify(synced))
  const ob2 = await outboxStatus()
  check('the outbox reaches zero after the round', ob2 && ob2.waiting === 0, JSON.stringify(ob2))
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  // The shelf's own card list renders inside the OPEN folder (the group view
  // carries only headers), so the honest convergence proof reads the drained
  // truth through the page's own transport: the rail read (Lane B, warm) —
  // the pulled mirror must carry the FAB's idea.
  const ideaLive = await until(async () => {
    const hit = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/api/rail')
      if (!r.ok) return false
      const d = await r.json()
      return (d.sparks || []).some((x) => (x.title || '').includes('M9 probe chrome offline idea'))
    }))
    return hit
  }, 15000)
  check('the FAB\'s offline idea SURVIVES the round (the drained truth reads back through the page\'s own rail transport)', !!ideaLive)

  // ------------------------------------------------ 12. THE FA PASS (offline)
  await ctl('/kill')
  await settle(500)
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!fa, JSON.stringify(fa))
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  // THE M5 OVERRIDE LAW (RECON §36.3-36.4): the OFFLINE flip applies NOW to
  // the STAMP + the client-i18n surfaces (the data-i18n elements — the
  // restored chrome's own keys ride the island dictionaries).
  const faShape = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      // M41/F20: the back row is retired — the FAB's data-i18n-title
      // (fab.new: EN 'New' / FA «جدید») is the client-i18n witness now.
      fabTitle: (document.querySelector('[data-fab-toggle]') || { title: '' }).title,
    })))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.fabTitle && !ok.fabTitle.includes('New') ? ok : null
  }, 15000)
  check('the FA chrome page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the restored chrome surfaces (the M5 override law, offline)',
    !!faShape, faShape ? JSON.stringify({ dir: faShape.dir, fabTitle: faShape.fabTitle }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '06-chrome-fa.png') })

  // ------------------------------------------------ 13. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme flips to claude-dark', !!dark, JSON.stringify(dark))
  await settle(800)
  await page.goto(BASE + '/sparks.html', { waitUntil: 'load' })
  const darkOK = await until(async () => {
    const t = await page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.documentElement.className)
    return String(t).includes('claude-dark')
  }, 10000)
  check('the dark render lands on the chrome-restored page (the serve-time stamp)', darkOK)
  await page.screenshot({ path: path.join(OUT, '07-chrome-dark.png') })

  // ------------------------------------------------ 14. THE ZERO-ERROR CLOSE
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  for (const e of pageErrors.slice(0, 3)) console.log('  [diag] pageerror: ' + e.split('\n').slice(0, 4).join(' | '))

  // The harness's own law (the S10 battery's): never leave the upstream dead —
  // a poisoned localnode would fail every later suite on a shared lane.
  await ctl('/revive')
  const backUp = await (async () => {
    const deadline = Date.now() + 60000
    while (Date.now() < deadline) {
      const r = await fetch(state.base + '/api/health').catch(() => null)
      if (r && r.ok) return true
      await settle(1000)
    }
    return false
  })()
  if (!backUp) console.log('  [diag] the end-of-run revive did not answer health in time (the harness belt reports)')

  await browser.close()
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2) + '\n')
  if (failures.length) {
    console.error('[probe-chrome] FAILED: ' + failures.length + ' checks: ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe-chrome] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => { console.error(e); process.exit(1) })
