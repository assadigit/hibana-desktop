#!/usr/bin/env node
// ============================================================================
// probe-dashboard.mjs — the M11 DASHBOARD PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (offline-1to1's M9b embeds round — the post-certification
// ladder's first rung; PARITY row 5's offline test) — the web app's own HOME
// page through the REAL chain (the m11 harness: the real localnode at
// SYNC_REF, the real mirror/engine/bridge/registry/router, the /wails blobs +
// event relay, the control route's /kill + /revive arms):
//
//   0. THE M31/S3 HOME FLIP (the M28 polish round's item 1): "/" boots the
//      DASHBOARD — the web app's own home (the desktop's "/" WAS the board
//      doc — the owner's named friction); /kanban keeps the board document
//      at its own path. The arms: the "/" boot serves the dashboard doc's
//      markers (never the board's #db-board); /kanban still serves the board
//      doc; the login round-trip happens AT "/" (the post-login reload
//      lands on the dashboard).
//   1. THE PAGE IS SERVED: /dashboard.html returns the island's document
//      (Lane A — the M11 embed) — the doc-lane markers + the login gate +
//      the KEPT htmx (the page's OWN transport — the S24 sparks shape) + the
//      page's own family (resume.js + magic-wand + ai-autopolish +
//      emoji-picker) + THE DESKTOP TOUR VARIANT's tag (decision 140) + the
//      FAB stack + the rail mount, with the stripped chrome GONE (idiomorph/
//      alpine/boot/hib-init/mobile-nav/install-prompt/tour.js).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE FRAGMENT RENDERS ONLINE through the page's OWN htmx: the main's
//      hx-get="/api/dashboard" swap lands — the h1 + the stats + the seeded
//      words of every mirrored family (the recent project, the to-do task,
//      the #notebook widget's note — Lane B, M9b-1's own arm).
//   4. THE RESUME STRIP: resume.js's GET /api/dashboard/resume-seed (the
//      owned M7 read) paints the seeded project ("continue where you left
//      off").
//   5. THE DESKTOP TOUR VARIANT (decision 140): the first-run walk fires on
//      the fresh fixture account — the 15 steps (the web's 13 + the
//      desktop's own TRAY + CAPTURE-HOTKEYS pair), the dots + Next + Skip +
//      the TOUR_KEY set (the web's own key — one profile-first flag).
//   6. THE /app ROUTE: the web's own authenticated shell route serves the
//      island's dashboard doc (Lane A — the M11 lane's third route; the
//      board toolbar's v0.1.69 Dashboard anchor lands here).
//   7. THE OFFLINE RELOAD (the server DEAD): the page boots from the island
//      AND the fragment renders the REAL mirrored data from the MIRROR
//      (Lane B) — with ZERO page errors.
//   8. THE #notebook WRITE OFFLINE (decision 141's own round): the
//      composer's hx-post="/api/notes?dashboard=1" — the note saves, the
//      widget re-renders (the honest innerHTML fallback for the morph swap
//      — idiomorph stays stripped, the composer's cleared-after-submit
//      shape is swap-style-agnostic), the outbox counts the op through the
//      real OutboxStatus binding.
//   9. THE RECONNECT ROUND: the real SyncNow ships the queue; the outbox
//      reaches zero; the note survives the pull.
//  10. THE FA PASS: the real SetLanguage → dir=rtl + the FA words on the
//      client-i18n surfaces, offline (the STAMP + the §36.3 law).
//  11. THE DARK PASS: the real SetTheme → the claude-dark render.
//  12. ZERO page errors through the whole story + the end-of-run revive
//      (§37.5 — never leave the localnode dead).
//
// THE POLLING LAWS (RECON §26.8): one atomic evaluate per poll beat.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-dashboard' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['dashboard.html', 'js/resume.js', 'js/ai-autopolish.js', 'js/desktop-tour.js', 'vendor/htmx.min.js', 'css/task-controls.css', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-dashboard'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m11 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// The harness's seeded fixture rows (m11_test.go's seed — the probe's arms
// read them back through the page's own surfaces).
const SEED_PROJECT = 'LN M11 probe alpha'
const SEED_TODO = 'LN M11 probe todo'
const SEED_NOTE = 'LN M11 probe note'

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

  // ---------------------------------- 0. THE M31/S3 HOME FLIP (item 1)
  const rootResp = await page.goto(BASE + '/', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  const rootShape = await page.evaluate(() => ({
    path: location.pathname,
    gate: !!document.getElementById('login-gate'),
    mainGet: !!document.querySelector('main[hx-get="/api/dashboard"]'),
    tourVariant: !!document.querySelector('script[src^="/js/desktop-tour.js"]'),
    boardDoc: !!document.getElementById('db-board'),
    boardPageTag: !!document.querySelector('script[src^="/js/board-page.js"]'),
  }))
  check("THE HOME FLIP: '/' boots the DASHBOARD (status 200 + the dashboard doc markers + the login gate; NEVER the board doc)",
    rootResp && rootResp.status() === 200 && rootShape.gate && rootShape.mainGet && rootShape.tourVariant && !rootShape.boardDoc && !rootShape.boardPageTag,
    JSON.stringify(rootShape))
  const kanbanResp = await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  const kanbanShape = await page.evaluate(() => ({
    path: location.pathname,
    board: !!document.getElementById('db-board'),
    boardPageTag: !!document.querySelector('script[src^="/js/board-page.js"]'),
    mainGet: !!document.querySelector('main[hx-get="/api/dashboard"]'),
  }))
  check("THE HOME FLIP: /kanban KEEPS the board document (status 200 + #db-board + board-page.js; never the dashboard doc)",
    kanbanResp && kanbanResp.status() === 200 && kanbanShape.board && kanbanShape.boardPageTag && !kanbanShape.mainGet,
    JSON.stringify(kanbanShape))
  await page.goto(BASE + '/', { waitUntil: 'load' })

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  const firstResp = await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  console.log('  [diag] /dashboard.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /dashboard.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    noBackBoard: !document.getElementById('dsh-back-board'),
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    resume: !!document.querySelector('script[src^="/js/resume.js"]'),
    autopolish: !!document.querySelector('script[src^="/js/ai-autopolish.js"]'),
    wand: !!document.querySelector('script[src^="/js/magic-wand.js"]'),
    emoji: !!document.querySelector('script[src^="/js/emoji-picker.js"]'),
    tourVariant: !!document.querySelector('script[src^="/js/desktop-tour.js"]'),
    fab: !!document.querySelector(".fab-stack"),
    rail: !!document.querySelector('[data-nav]'),
    mainGet: !!document.querySelector('main[hx-get="/api/dashboard"]'),
    // the stripped chrome must be GONE (the M11 strip ops)
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
    noWebTour: !document.querySelector('script[src^="/js/tour.js"]'),
  }))
  check("the served document is the island's dashboard page (Lane A — the gate + the M31/S3 back-link-free head + the KEPT htmx + the page's own family + the tour variant + the FAB + the rail; the web shell stripped)",
    docShape.gate && docShape.noBackBoard && docShape.htmx && docShape.resume && docShape.autopolish && docShape.wand && docShape.emoji && docShape.tourVariant && docShape.fab && docShape.rail && docShape.mainGet &&
    docShape.noIdiomorph && docShape.noAlpine && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall && docShape.noWebTour,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  // THE M31/S3 HOME FLIP's own arm: the login happens AT "/" — the gate's
  // own post-login location.reload() is same-URL, so the authed boot lands
  // ON the dashboard (the root), exactly the after-login done-criterion.
  await page.goto(BASE + '/', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload (same URL)
  await page.goto(BASE + '/', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const rootAuthed = await page.evaluate(() => ({
    path: location.pathname,
    boardDoc: !!document.getElementById('db-board'),
    mainGet: !!document.querySelector('main[hx-get="/api/dashboard"]'),
  }))
  check('the real login round-trip AT the ROOT boots the dashboard (the gate never shows; the post-login reload lands on the dashboard doc, never the board)',
    !rootAuthed.boardDoc && rootAuthed.mainGet, JSON.stringify(rootAuthed))

  // ---------------------------------------------- 3. THE FRAGMENT RENDERS ONLINE
  const frag = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      h1: (document.querySelector('main h1') || { textContent: '' }).textContent.trim(),
      project: document.body.textContent.includes('LN M11 probe alpha'),
      todo: document.body.textContent.includes('LN M11 probe todo'),
      note: document.body.textContent.includes('LN M11 probe note'),
      notebook: !!document.getElementById('notebook'),
      stats: document.querySelectorAll('.stat-count').length,
      skeleton: !!document.getElementById('dash-skeleton'),
    })))
    return ok.h1 && ok.project && ok.todo && ok.notebook && ok.stats > 0 ? ok : null
  }, 20000)
  check('THE FRAGMENT RENDERS ONLINE through the page\'s OWN htmx (the main\'s hx-get — the h1 + the stats + the project\'s + the to-do\'s + the #notebook\'s seeded words; Lane B, M9b-1\'s arm)',
    !!frag, frag ? JSON.stringify({ h1: frag.h1, stats: frag.stats }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '01-dashboard-online-en.png') })

  // ---------------------------------------------- 3b. ITEM 9d (M32): the quick-notes' own designed affordances
  // The audit's item-9 map's THIRD surface — the dashboard quick-notes — with
  // the honest decode this round's reproduce landed: the owner's four named
  // colors (yellow/green/pink/blue) are the quick-notes' OWN color family
  // (quicknotes-helpers.ts NOTE_COLORS, stored by name — #FFF59D/#BBF7D0/
  // #FBCFE8/#BFDBFE), so the friction reads against THIS family: the compact
  // card (S179's design — no inline editor; the read path is the reader
  // modal; the recolor dots are the full-card family no page mounts since
  // the whiteboard became the fabric sheet). The arms pin the desktop
  // chain's truth: the card paints its four-family color + a LONG note's
  // click opens the reader modal (the designed read surface with the Edit
  // affordance). The inline editor + the recolor dots on the dashboard card
  // are the WEB's own design state — zero web bytes this session; the fork
  // rides the records tail.
  const qnCard = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-note-color="pink"]') : null
    if (!card) return null
    const render = card.querySelector('.note-render')
    return {
      kind: card.getAttribute('data-kind'),
      color: card.getAttribute('data-note-color'),
      noteVar: (card.getAttribute('style') || '').includes('--note-color:#FBCFE8'),
      hasReaderHop: !!(render && render.hasAttribute('data-note-open')),
      text: render ? render.textContent.trim().slice(0, 30) : null,
    }
  }))
  check('ITEM 9d — THE QUICK-NOTE card paints its four-family color (the seeded pink #FBCFE8 — the quick-notes\' own yellow/green/pink/blue family the owner named)',
    !!qnCard && qnCard.color === 'pink' && qnCard.noteVar && qnCard.hasReaderHop, JSON.stringify(qnCard || {}))
  // The reader-modal hop needs a CLAMPED (long) note — a short note's click
  // is the web's own enterNoteEdit hop (dead on the compact card by design).
  // Compose a long note ONLINE, wait for the widget's re-render, click its
  // clamped render, and the reader modal opens.
  const LONG_TX = 'LN M11 probe long sticky note for the reader-modal hop — this note is deliberately long so the compact card clamps it to its three lines and the click opens the full-note reader modal instead of the short-note edit hop.'
  await page.fill('#note-compose-box', LONG_TX)
  await page.click('#notebook form[data-note-compose] button[type="submit"]')
  const longThere = await until(async () => evalRetry(() => page.evaluate((tx) => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const c of cards) {
      const r = c.querySelector('.note-render')
      if (r && r.textContent.includes(tx.slice(0, 24))) return true
    }
    return false
  }, LONG_TX)), 15000)
  const longCard = await evalRetry(() => page.evaluate((tx) => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const c of cards) {
      const r = c.querySelector('.note-render')
      if (r && r.textContent.includes(tx.slice(0, 24))) {
        return { clamped: r.scrollHeight > r.clientHeight + 2 }
      }
    }
    return null
  }, LONG_TX))
  check('ITEM 9d — the long note\'s card renders CLAMPED (the compact card\'s own three-line law — the reader-modal hop\'s gate)',
    !!longThere && !!longCard && longCard.clamped, JSON.stringify(longCard || {}))
  await page.click('#notebook .note-card:has-text("reader-modal hop") .note-render[data-note-open]')
  const readerOpen = await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-reader')
    return !!(dlg && dlg.open)
  })), 8000)
  const reader = await evalRetry(() => page.evaluate((tx) => {
    const dlg = document.getElementById('note-reader')
    if (!dlg) return null
    const body = (dlg.querySelector('.note-reader-body') || { textContent: '' }).textContent
    const editBtn = dlg.querySelector('[data-note-reader-edit]')
    return {
      open: !!dlg.open,
      carries: body.includes(tx.slice(0, 24)),
      editBtn: editBtn ? !editBtn.hidden : false,
    }
  }, LONG_TX))
  check('ITEM 9d — THE READER-MODAL hop opens on the clamped card (the quick-notes\' designed read surface, the Edit affordance present — the inline editor itself is the web\'s own S179 design state, carried as the round\'s fork)',
    !!readerOpen && !!reader && reader.open && reader.carries && reader.editBtn, JSON.stringify(reader || {}))
  await page.keyboard.press('Escape')
  await settle(400)

  // ---------------------------------------------- 4. THE RESUME STRIP (M7's owned read)
  const strip = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const strip = document.getElementById('resume-strip')
      return { present: !!strip, text: strip ? strip.textContent : '' }
    }))
    return ok.present && ok.text.includes('LN M11 probe alpha') ? ok : null
  }, 12000)
  check('THE RESUME STRIP: resume.js reads the owned M7 resume-seed + paints the seeded project ("continue where you left off")',
    !!strip, strip ? 'strip paints the alpha project' : 'never settled')

  // ---------------------------------------------- 5. THE DESKTOP TOUR VARIANT (140)
  // The first-run walk fires ~1200ms after DOMContentLoaded on the fresh
  // fixture account (created_at = now → the age gate passes; TOUR_KEY unset).
  const tour = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const overlay = document.querySelector('.tour-overlay')
      if (!overlay) return null
      return {
        title: (overlay.querySelector('.tour-title') || { textContent: '' }).textContent.trim(),
        dots: overlay.querySelectorAll('.tour-dot').length,
        next: !!overlay.querySelector('.tour-next'),
      }
    }))
    return ok && ok.dots === 15 ? ok : null
  }, 15000)
  check('THE DESKTOP TOUR VARIANT fires on the fresh account (decision 140) — the 15 steps: the web\'s 13-step walk + the desktop\'s own TRAY + CAPTURE-HOTKEYS pair',
    !!tour, tour ? JSON.stringify({ title: tour.title, dots: tour.dots }) : 'the overlay never painted (or the dots != 15)')
  if (tour) {
    await page.click('.tour-next') // step 1 → the rail step
    await settle(400)
    const walked = await evalRetry(() => page.evaluate(() => {
      const overlay = document.querySelector('.tour-overlay')
      return overlay ? { dots: overlay.querySelectorAll('.tour-dot').length, active: (overlay.querySelector('.tour-dot.active') || {}).dataset || {} } : null
    }))
    check('the tour walks (Next advances the card)', !!walked && Number(walked.active.step) === 1, JSON.stringify(walked && walked.active))
    await page.click('.tour-skip')
    const skipped = await evalRetry(() => page.evaluate(() => {
      try { return localStorage.getItem('hibana-tour-done') } catch { return null }
    }))
    check('Skip closes the overlay + sets the web\'s own TOUR_KEY (one profile-first flag for both worlds)', skipped === '1' && !(await evalRetry(() => page.evaluate(() => !!document.querySelector('.tour-overlay')))))
    await page.screenshot({ path: path.join(OUT, '02-dashboard-tour.png') })
  }

  // ---------------------------------------------- 6. THE /app ROUTE (the web's shell)
  await page.goto(BASE + '/app', { waitUntil: 'load' })
  const appLane = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      h1: (document.querySelector('main h1') || { textContent: '' }).textContent.trim(),
      project: document.body.textContent.includes('LN M11 probe alpha'),
      noBackBoard: !document.getElementById('dsh-back-board'),
    })))
    return ok.h1 && ok.project && ok.noBackBoard ? ok : null
  }, 20000)
  check('the web\'s own AUTHENTICATED SHELL route /app serves the island\'s dashboard doc (the M11 lane\'s third route — the board toolbar\'s Dashboard anchor lands here, not the gateway)',
    !!appLane, appLane ? JSON.stringify({ h1: appLane.h1 }) : 'never settled')

  // ---------------------------------------------- 7. THE OFFLINE RELOAD (server DEAD)
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the dashboard page boots with the server DEAD (the island\'s doc lane)', true)
  const offFrag = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      project: document.body.textContent.includes('LN M11 probe alpha'),
      todo: document.body.textContent.includes('LN M11 probe todo'),
      note: document.body.textContent.includes('LN M11 probe note'),
      stats: document.querySelectorAll('.stat-count').length,
    })))
    return ok.project && ok.todo && ok.note && ok.stats > 0 ? ok : null
  }, 20000)
  check('THE OFFLINE FRAGMENT: the dashboard renders the REAL mirrored data with the server DEAD (Lane B — the fragment arm reads the mirror)',
    !!offFrag, offFrag ? 'the project + the to-do + the note + the stats all render offline' : 'never settled')
  const offStrip = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const strip = document.getElementById('resume-strip')
      return strip ? strip.textContent.includes('LN M11 probe alpha') : false
    }))
    return ok || null
  }, 10000)
  check('the resume strip answers OFFLINE (the owned M7 read from the mirror)', !!offStrip)
  await page.screenshot({ path: path.join(OUT, '03-dashboard-offline-en.png') })

  // ---------------------------------------------- 8. THE #notebook WRITE OFFLINE (141)
  let ob0 = null
  try { ob0 = await outboxStatus() } catch {}
  const before = (ob0 && ob0.waiting) || 0
  await page.fill('#note-compose-box', 'm11 probe offline note')
  await page.click('#notebook form[data-note-compose] button[type="submit"]')
  const wrote = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const nb = document.getElementById('notebook')
      return nb ? { text: nb.textContent } : null
    }))
    return ok && ok.text.includes('m11 probe offline note') ? ok : null
  }, 15000)
  check('THE #notebook WRITE OFFLINE (decision 141\'s own round): the composer saves + the widget re-renders with the new note (the honest innerHTML fallback for the morph swap — the re-render lands identically)',
    !!wrote, wrote ? 'the new note card paints in #notebook' : 'never settled')
  const ob1 = await outboxStatus()
  check('the outbox counts the note op (the real OutboxStatus binding)', ob1 && ob1.waiting === before + 1, JSON.stringify(ob1))
  await page.screenshot({ path: path.join(OUT, '04-dashboard-notebook-write.png') })

  // ---------------------------------------------- 9. THE RECONNECT ROUND
  const back = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', back)
  const synced = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('the real SyncNow ships the queue', !!synced, JSON.stringify(synced))
  const ob2 = await outboxStatus()
  check('the outbox reaches zero after the round', ob2 && ob2.waiting === 0, JSON.stringify(ob2))
  await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  const survived = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const nb = document.getElementById('notebook')
      return nb ? nb.textContent.includes('m11 probe offline note') : false
    }))
    return ok || null
  }, 20000)
  check('the offline note survives the round (the drained truth re-reads)', !!survived)

  // ---------------------------------------------- 10. THE FA PASS (offline)
  await ctl('/kill')
  await settle(500)
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!fa, JSON.stringify(fa))
  await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  // THE M5 OVERRIDE LAW (RECON §36.3-36.4): the OFFLINE flip applies NOW to
  // the STAMP + the client-i18n surfaces (the data-i18n elements); the
  // FRAGMENT words follow the me cache's own language until a round
  // refreshes it. The arms assert the stamp + the FAB's own title (the
  // static chrome's data-i18n-title — the back link + the h1 are
  // fragment-landed words, the me cache's own language, the recorded law).
  const faShape = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      fabTitle: (document.querySelector('.fab[data-fab-toggle]') || { title: '' }).title,
    })))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.fabTitle === 'جدید' ? ok : null
  }, 15000)
  check('the FA dashboard page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the FAB title (the M5 override law, offline)',
    !!faShape, faShape ? JSON.stringify({ dir: faShape.dir, lang: faShape.lang, fabTitle: faShape.fabTitle }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '05-dashboard-offline-fa.png') })

  // ---------------------------------------------- 11. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme flips to claude-dark', !!dark, JSON.stringify(dark))
  await settle(800)
  await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  const darkOK = await until(async () => {
    const t = await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.documentElement.className))
    return String(t).includes('claude-dark')
  }, 10000)
  check('the dark render lands on the dashboard page (the serve-time stamp)', darkOK)
  await page.screenshot({ path: path.join(OUT, '06-dashboard-dark.png') })

  // ---------------------------------------------- 12. THE ZERO-ERROR CLOSE
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))

  // The harness's own law (the S10 battery's): never leave the upstream dead —
  // a poisoned localnode would fail every later suite on a shared lane.
  const backUp = await reviveUpstream()
  if (!backUp) console.log('  [diag] the end-of-run revive did not answer health in time (the harness belt reports)')

  await browser.close()
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2) + '\n')
  if (failures.length) {
    console.error('[probe-dashboard] FAILED: ' + failures.length + ' checks: ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe-dashboard] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => { console.error(e); process.exit(1) })
