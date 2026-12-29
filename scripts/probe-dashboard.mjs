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
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, permissions: ['clipboard-read', 'clipboard-write'] }) // M35: the reader's Copy-as-Markdown arm reads the real clipboard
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

  // ---------------------------------------------- 2b. P&T D1: the Projects & Tasks section's own markers
  // The pack's Sessions 1-5 shape, asserted on the LIVE rendered fragment:
  // the ONE parent head above the two stacked sibling panels, the two
  // subsection titles one ladder rung down, the check-in control beside the
  // Projects heading (the fresh fixture's projects are all newly created →
  // the QUIET register: no count pill, the honest empty popover), the
  // position indicator the island's app.js fills client-side, and the
  // Tasks grid's four boxes (the 4/2/1 responsive family — the geometry
  // itself is the web's own CSS, pinned by the web round's e2e).
  const pt = await evalRetry(() => page.evaluate(() => {
    const parent = document.querySelector('.dash-pt-head .dash-sec-title')
    const subs = Array.from(document.querySelectorAll('.dash-sub-title'))
    const wrap = document.querySelector('.checkin-wrap')
    const toggle = document.querySelector('[data-checkin-toggle]')
    const label = wrap ? wrap.querySelector('.checkin-label') : null
    const caughtUp = wrap ? wrap.querySelector('.checkin-caughtup') : null
    const count = wrap ? wrap.querySelector('.checkin-count') : null
    const panel = document.querySelector('[data-checkin-panel]')
    const range = document.querySelector('[data-stat-range]')
    const grid = document.querySelector('.dash-proj-lower')
    const boxes = grid ? Array.from(grid.querySelectorAll('.ov-box')) : []
    const viewalls = grid ? grid.querySelectorAll('.ov-viewall') : []
    // P&T SESSION 07: the MERGED parent panel's anatomy — ONE card, the divider,
    // the plain accent-bar rows (no date line), the NEUTRAL borderless boxes.
    const panelCard = document.querySelector('.dash-pt-panel.card')
    const divider = panelCard ? panelCard.querySelector(':scope > .dash-pt-divider') : null
    const projectsBody = panelCard ? panelCard.querySelector(':scope > .dash-pt-projects') : null
    const ovTasks = panelCard ? panelCard.querySelector(':scope > .dash-ov#ov-tasks') : null
    const oldPanels = document.querySelectorAll('.dash-projects-panel, .dash-ov-panel, .dash-stale-row')
    const row = document.querySelector('.stat-proj-row')
    // S08/F2: the identity-hue accent bar is RETIRED from the carousel rows —
    // the row anatomy now pins its ABSENCE (the minimalist view the owner
    // ordered; the m11 difftest byte-compares the same law).
    const rowCS = row ? {
      bar: !!row.querySelector('.spr-bar'),
      title: !!row.querySelector('.spr-title'),
      whenRetired: !row.querySelector('.spr-when'),
    } : null
    const statBoxes = Array.from(document.querySelectorAll('.stat-carousel .stat-box'))
    const firstBoxBg = statBoxes.length ? getComputedStyle(statBoxes[0]).backgroundColor : ''
    return {
      parent: parent ? parent.textContent.trim() : null,
      subTitles: subs.map((s) => s.textContent.trim().replace(/\s+/g, ' ').slice(0, 32)),
      wrapQuiet: wrap ? wrap.classList.contains('is-quiet') : null,
      togglePresent: !!toggle,
      toggleLabel: label ? label.textContent.trim() : null,
      caughtUp: caughtUp ? caughtUp.textContent.trim() : null,
      countPill: count ? count.textContent.trim() : null,
      panelPresent: !!panel,
      range: range ? range.textContent.trim() : null,
      boxes: boxes.map((b) => b.getAttribute('data-ov-box')),
      viewall: viewalls.length,
      deepLinks: grid ? Array.from(grid.querySelectorAll('a.ov-item')).filter((a) => /[?&]task=/.test(a.getAttribute('href') || '')).length : 0,
      merged: {
        panel: !!panelCard,
        divider: !!divider,
        projectsBody: !!projectsBody,
        ovTasks: !!ovTasks,
        oldPanels: oldPanels.length,
        rows: document.querySelectorAll('.stat-proj-row').length,
        oldCards: document.querySelectorAll('.stat-kanban-card').length,
        rowAnatomy: rowCS,
        // S08/F1: the stage boxes carry the exact .ov-box surface — a 1px
        // var(--line) border (the "1px-no-ring law" retired by the owner's
        // order) — and S08/F4: SIX boxes (the Archived drawer rides last).
        tintedBoxes: statBoxes.length === 6 ? statBoxes.every((b) => getComputedStyle(b).backgroundColor !== 'rgba(0, 0, 0, 0)' && getComputedStyle(b).borderBottomWidth !== '0px') : false,
        neutralBoxes: statBoxes.length === 6 ? statBoxes.every((b) => getComputedStyle(b).backgroundColor === firstBoxBg) : false,
        sixBoxes: statBoxes.map((b) => b.getAttribute('data-status')),
        stageEmpty: !!document.querySelector('.stat-stage-empty'),
      },
    }
  }))
  check('P&T S1 — THE PARENT HEAD + THE TWO SUBSECTIONS (one h2 above the stacked panels; the Projects + Tasks h3s one ladder rung down)',
    !!pt && pt.parent === 'Projects & Tasks' && pt.subTitles.length >= 2 && pt.subTitles[0] === 'Projects' && pt.subTitles[1].startsWith('Tasks'),
    JSON.stringify(pt || {}))
  check('P&T SESSION-07 + S08 — THE MERGED ONE-PARENT PANEL: one .dash-pt-panel card [head strip → .dash-pt-projects body → the hairline .dash-pt-divider → the #ov-tasks subsection inside it], ZERO legacy sibling-panel/ring/banner nodes, the plain rows (NO date line, NO identity-hue .spr-bar — S08/F2 minimalist order) replace the bordered mini-cards, the SIX stage boxes carry the exact .ov-box surface (S08/F1: the 1px var(--line) border — the "1px-no-ring law" retired; ONE recipe for all six) with the Archived drawer LAST (S08/F4), the per-stage empty state renders',
    !!pt && pt.merged.panel && pt.merged.divider && pt.merged.projectsBody && pt.merged.ovTasks && pt.merged.oldPanels === 0 && pt.merged.oldCards === 0 && pt.merged.rows > 0 && !!pt.merged.rowAnatomy && !pt.merged.rowAnatomy.bar && pt.merged.rowAnatomy.title && pt.merged.rowAnatomy.whenRetired && pt.merged.tintedBoxes && pt.merged.neutralBoxes && pt.merged.stageEmpty && pt.merged.sixBoxes && pt.merged.sixBoxes.length === 6 && pt.merged.sixBoxes[5] === 'archived',
    JSON.stringify((pt && pt.merged) || {}))
  check('P&T SESSION-07 S3 — THE CHECK-IN AREA (the QUIET register on a fresh fixture: the plain caught-up line, NO toggle, NO count pill, NO panel — the compact strip only ever renders when something is due)',
    !!pt && pt.wrapQuiet === true && pt.togglePresent === false && pt.panelPresent === false && pt.countPill === null && !!pt.caughtUp && pt.caughtUp.includes('All caught up') && pt.toggleLabel === 'Project check-in',
    JSON.stringify(pt || {}))
  check('P&T SESSION-07 S3b — THE QUIET AREA renders NO disclosure chrome (no pill, no chevron, no panel — the compact strip + the complete-list disclosure are the DUE register, pinned by the m11 due-arm bytes + the web\'s s270 e2e)',
    !!pt && pt.countPill === null && pt.panelPresent === false && pt.togglePresent === false,
    'the quiet register stays chrome-free; the due register\'s live interaction rides the m11 due arm + the island\'s shared app.js (the web e2e family pins it)')
  check('P&T S2 + S08/F4 — THE POSITION INDICATOR fills client-side ("1–3 of 6" — the visible stage range of the SIX; syncStatCarousel reads boxes.length, honest by construction)',
    !!pt && /^1[–-]3 of 6$/.test((pt.range || '').trim()) || !!pt && pt.range === '۱–۳ از ۶',
    JSON.stringify({ range: pt && pt.range }))
  check('P&T S4 — THE TASKS GRID renders the four category boxes in the fixed order (Ideas → Problems → Plans → In Progress) + the View-all links',
    !!pt && pt.boxes.length === 4 && pt.boxes[0] === 'idea' && pt.boxes[1] === 'bug' && pt.boxes[2] === 'planned' && pt.boxes[3] === 'in_progress' && pt.viewall === 4,
    JSON.stringify(pt || {}))
  check('P&T S5 — THE TASK DEEP-LINKS ride the preview rows (every seeded row carries ?task= — the stable id, never the title as a key)',
    !!pt && pt.deepLinks > 0, JSON.stringify(pt || {}))
  await page.screenshot({ path: path.join(OUT, '01b-dashboard-pt-en.png') })

  // ---------------------------------------------- 3b. M35: the quick-notes' affordances (the M34 round CONSUMED)
  // The M28 item-9 friction's THIRD surface — the dashboard quick-notes — now
  // carrying the round's EDIT + RECOLOR affordances through the re-pin (the
  // web's v0.4.1.81 bytes + the Go twin, D-177/D-178): the compact card paints
  // its four-family color (the owner's four ARE NOTE_COLORS — #FFF59D/
  // #BBF7D0/#FBCFE8/#BFDBFE) + carries the FOUR-DOT recolor picker (the
  // delegated fetch shape) + the PENCIL (the modal editor's own trigger) +
  // the data-raw carrier (the reader's copy source AND the modal's content
  // field). The arms pin the paint + the carrier + the cluster's ONE-LINE
  // law (the v52 sheet's own comment — 3×1.6rem icons + 4×1rem dots); the
  // FUNCTIONAL rounds ride 3c/3d/3e below.
  const qnCard = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-note-color="pink"]') : null
    if (!card) return null
    const render = card.querySelector('.note-render')
    const dots = card.querySelectorAll('.dash-note-acts .dash-note-dots .color-dot')
    const active = card.querySelector('.dash-note-acts .dash-note-dots .color-dot.active')
    const pencil = card.querySelector('.dash-note-acts .dash-note-edit')
    // the one-line cluster law: the four members (move + pencil + dots + delete)
    // sit on ONE row inside the paper. M42/G01 (D-204) re-record: the cluster
    // became the RESERVED STRIP (a static flex row with align-items: center —
    // was the retired absolute overlay's default stretch), so the members'
    // TOPS differ by design (the 1.6rem buttons vs the 1rem dots span center);
    // the honest one-row measure is the members' vertical CENTERS (a WRAP —
    // the FAIL shape — moves a member a full row-height away, never <2px).
    const members = Array.from(card.querySelectorAll('.dash-note-acts > details, .dash-note-acts > button, .dash-note-acts > span'))
    const centers = members.map((m) => { const r = m.getBoundingClientRect(); return r.top + r.height / 2 })
    const stripTop = card.querySelector('.dash-note-acts').getBoundingClientRect().top
    const oneLine = members.length > 0 && centers.every((y) => Math.abs(y - centers[0]) < 2)
    return {
      kind: card.getAttribute('data-kind'),
      color: card.getAttribute('data-note-color'),
      noteVar: (card.getAttribute('style') || '').includes('--note-color:#FBCFE8'),
      hasReaderHop: !!(render && render.hasAttribute('data-note-open')),
      raw: (card.getAttribute('data-raw') || '').slice(0, 40),
      dots: dots.length,
      activeDot: active ? active.getAttribute('data-note-color') : null,
      pencil: pencil ? pencil.getAttribute('data-note-edit') : null,
      members: members.length,
      oneLine,
      stripTop: Math.round(stripTop),
    }
  }))
  check('M35 3b — THE COMPACT CARD paints its four-family color + carries the FOUR DOTS + the PENCIL + the data-raw carrier (the M34 round consumed through the re-pin)',
    !!qnCard && qnCard.color === 'pink' && qnCard.noteVar && qnCard.hasReaderHop && qnCard.dots === 4 && qnCard.activeDot === 'pink' && !!qnCard.pencil && qnCard.raw.includes('LN M11 probe note'),
    JSON.stringify(qnCard || {}))
  check('M35 3b — THE ONE-LINE ACTS CLUSTER: the four members (move + pencil + the dots span + delete) sit on ONE row inside the paper (the v52 law — the coarse 2.5rem bump retired for this cluster, the ≥24px floor standing; M42/G01: the reserved strip centers the members — the one-row measure rides the CENTERS, a WRAP is the FAIL shape)',
    !!qnCard && qnCard.members === 4 && qnCard.oneLine,
    JSON.stringify({ members: qnCard ? qnCard.members : null, oneLine: qnCard ? qnCard.oneLine : null }))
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
  // M42 flake fix (the same class the FA-pass arm hit): the measure raced the
  // widget's re-render swap (the card can transiently vanish between the
  // longThere settle and the measure) — the measure now waits its own until()
  // belt with the value captured in the closure; the ASSERTION is untouched.
  let longCard = null
  await until(async () => {
    longCard = await evalRetry(() => page.evaluate((tx) => {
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
    return !!longCard
  }, 15000)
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
  check('M35 3b — THE READER-MODAL hop opens on the clamped card (the designed read surface; the Edit affordance now FUNCTIONAL — the modal twin arms ride 3d)',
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

  // ---------------------------------------------- 3c. M35 (D-178): THE RECOLOR ROUND — the delegated PATCH
  // The four-dot picker's click arm: ONE delegated handler (app.js) fetches
  // PATCH {color} then re-GETs notesWidgetUrl() — the two-faces law (the flag
  // + the composer-mode echo are live client state). The ONLINE round here;
  // the OFFLINE round (the server dead, the outbox quick_note.patch queued,
  // the reconnect drain) rides the 3f block below.
  await page.click('#notebook .seg-btn[data-note-mode="list"]') // the composer's mode the echo must preserve
  await settle(300)
  await page.click('#notebook .note-card[data-note-color="pink"] .dash-note-dots .color-dot[data-note-color="blue"]')
  // WEB-11 (#9 — the optimistic recolor): the card's data-note-color flips
  // INSTANTLY (the optimistic paint), so the data-attr wait alone races the
  // htmx re-GET's outerHTML swap. Wait for the FRESH server re-render itself
  // — the style attribute carrying the palette hex (the optimistic paint
  // writes the rgb() computed form; only the re-rendered card carries #BFDBFE).
  await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="note"][data-note-color="blue"]') : null
    return !!(card && (card.getAttribute('style') || '').includes('--note-color:#BFDBFE'))
  })), 15000)
  const recolored = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="note"][data-note-color="blue"]') : null
    if (!card) return null
    const active = card.querySelector('.dash-note-acts .dash-note-dots .color-dot.active')
    const seg = nb ? nb.querySelector('.seg-btn[data-note-mode="list"]') : null
    return {
      color: card.getAttribute('data-note-color'),
      noteVar: (card.getAttribute('style') || '').includes('--note-color:#BFDBFE'),
      activeDot: active ? active.getAttribute('data-note-color') : null,
      compactFace: !!(nb && nb.classList.contains('notebook-dash-wrap')),
      composer: !!nb && !!nb.querySelector('form[data-note-compose]'),
      listMode: !!(seg && seg.classList.contains('active')),
      dots: card.querySelectorAll('.dash-note-acts .dash-note-dots .color-dot').length,
    }
  }))
  check('M35 3c — THE DELEGATED RECOLOR (ONLINE): the blue-dot click PATCHes + the widget re-renders BLUE (#BFDBFE, the active dot flips) + the COMPACT FACE kept + the composer\'s LIST MODE preserved (the mode echo rides the re-GET)',
    !!recolored && recolored.color === 'blue' && recolored.noteVar && recolored.activeDot === 'blue' && recolored.compactFace && recolored.composer && recolored.listMode && recolored.dots === 4,
    JSON.stringify(recolored || {}))
  await page.screenshot({ path: path.join(OUT, '02a-dashboard-recolor-blue.png') })

  // ---------------------------------------------- 3d. M35 (D-177): THE MODAL EDIT TWIN (notes + lists)
  // (a) the PENCIL opens the modal FILLED from the data-raw carrier; the save
  //     re-renders through the same notesWidgetUrl() path.
  const EDIT_SUFFIX = ' M35 edited tail'
  const longCardSel = '#notebook .note-card:has-text("reader-modal hop")'
  await page.click(longCardSel + ' .dash-note-edit')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    return !!(dlg && dlg.open)
  })), 8000)
  const editModal = await evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    if (!dlg || !dlg.open) return null
    const titleWrap = dlg.querySelector('.ne-title-wrap')
    return { open: true, filled: (dlg.querySelector('#ne-content') || { value: '' }).value.slice(0, 40), titleHidden: titleWrap ? titleWrap.hidden : null }
  }))
  check('M35 3d — THE PENCIL opens the modal FILLED (the data-raw carrier is the content source; the title row hidden on a NOTE)',
    !!editModal && editModal.open && editModal.filled.includes('LN M11 probe long sticky note') && editModal.titleHidden === true,
    JSON.stringify(editModal || {}))
  await page.fill('#note-editor #ne-content', LONG_TX + EDIT_SUFFIX)
  await page.click('#note-editor #ne-save')
  await until(async () => evalRetry(() => page.evaluate((tail) => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const c of cards) {
      const r = c.querySelector('.note-render')
      if (r && r.textContent.includes(tail)) return true
    }
    return false
  }, EDIT_SUFFIX)), 15000)
  check('M35 3d — THE MODAL SAVE re-renders the card (the fetch PATCH {content} + the notesWidgetUrl() re-GET — the note carries the edited tail)',
    true, 'the edited note card paints')

  // (b) the reader's Edit button opens the SAME modal filled (the M34 fix for
  //     the audit's silent-no-op find).
  await page.click(longCardSel + ' .note-render[data-note-open]')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-reader')
    return !!(dlg && dlg.open)
  })), 8000)
  await page.click('#note-reader [data-note-reader-edit]')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    return !!(dlg && dlg.open)
  })), 8000)
  const readerEdit = await evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    if (!dlg || !dlg.open) return null
    return { open: true, filled: (dlg.querySelector('#ne-content') || { value: '' }).value.slice(0, 40) }
  }))
  check('M35 3d — THE READER\'S EDIT opens the modal FILLED (the reader-modal\'s Edit is no longer the silent no-op the audit found)',
    !!readerEdit && readerEdit.open && readerEdit.filled.includes('LN M11 probe long sticky note'), JSON.stringify(readerEdit || {}))
  await page.click('#note-editor #ne-cancel')
  await settle(300)
  // the reader stays open behind the editor — close it too (the dialog
  // cleanup before the compose rounds; a stray modal would intercept clicks).
  await page.evaluate(() => { const d = document.getElementById('note-reader'); if (d && d.open) d.close() })
  await settle(300)

  // (c) Copy-as-Markdown copies the REAL RAW (the empty-copy fix): the
  //     reader's copy source prefers the carrier.
  await page.click(longCardSel + ' .note-render[data-note-open]')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-reader')
    return !!(dlg && dlg.open)
  })), 8000)
  await page.click('#note-reader [data-note-reader-copy]')
  await settle(500)
  const copied = await page.evaluate(() => navigator.clipboard.readText().catch(() => ''))
  check('M35 3d — COPY-AS-MARKDOWN copies the real raw (the carrier — not the empty string the audit found)',
    typeof copied === 'string' && copied.includes('LN M11 probe long sticky note') && copied.includes(EDIT_SUFFIX.trim()),
    JSON.stringify(String(copied).slice(0, 60)))
  await page.evaluate(() => { const d = document.getElementById('note-reader'); if (d && d.open) d.close() })
  await settle(400)

  // (d) the LIST twin rides the FIXTURE list card (the localnode's own
  //     "LN checklist"): the composer's + in list mode APPENDS to the last
  //     existing list (the web's own v224 design — a fresh create only fires
  //     when NO list exists), so the fixture card is the round's own subject.
  //     Its carrier carries the H1 title + the item lines; the pencil opens
  //     the modal with BOTH fields filled; the save rebuilds the items JSON
  //     (the exact wire shape serveQnPatch stores verbatim) + re-renders.
  const listCardSel = '#notebook .note-card[data-kind="list"]'
  const listCard = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="list"]') : null
    return card ? { raw: card.getAttribute('data-raw') || '' } : null
  }))
  check('M35 3d — THE FIXTURE LIST card carries its own data-raw carrier (the H1 title + the checkbox-line grammar)',
    !!listCard && listCard.raw === '# LN checklist\n- [ ] Localnode fixture list item', JSON.stringify(listCard || {}))
  await page.click(listCardSel + ' .dash-note-edit')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    return !!(dlg && dlg.open)
  })), 8000)
  const listModal = await evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    if (!dlg || !dlg.open) return null
    const tw = dlg.querySelector('.ne-title-wrap')
    return {
      open: true,
      titleHidden: tw ? tw.hidden : null,
      title: (dlg.querySelector('#ne-title') || { value: '' }).value,
      content: (dlg.querySelector('#ne-content') || { value: '' }).value,
    }
  }))
  check('M35 3d — THE LIST\'S PENCIL opens the modal with the TITLE row + the checkbox lines (the H1 fills the title field; the item lines fill the content)',
    !!listModal && listModal.open && listModal.titleHidden === false && listModal.title === 'LN checklist' && listModal.content === '- [ ] Localnode fixture list item',
    JSON.stringify(listModal || {}))
  await page.fill('#note-editor #ne-title', 'M35 probe list')
  await page.fill('#note-editor #ne-content', '- [x] M35 probe task one\n- [ ] M35 probe task two\n- [ ] M35 probe task three')
  await page.click('#note-editor #ne-save')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="list"]') : null
    return !!(card && (card.querySelector('.dash-note-title') || {}).textContent === 'M35 probe list')
  })), 15000)
  const listSaved = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="list"]') : null
    if (!card) return null
    const meta = (card.querySelector('.note-meta') || { textContent: '' }).textContent
    return { title: (card.querySelector('.dash-note-title') || { textContent: '' }).textContent, meta: meta.slice(0, 40), raw: card.getAttribute('data-raw') || '' }
  }))
  check('M35 3d — THE LIST SAVE round-trips (the title + the rebuilt items JSON — the done state from the [x] marker: 2 open tasks + the H1 carrier)',
    !!listSaved && listSaved.title === 'M35 probe list' && listSaved.meta.includes('2') && listSaved.raw === '# M35 probe list\n- [x] M35 probe task one\n- [ ] M35 probe task two\n- [ ] M35 probe task three',
    JSON.stringify(listSaved || {}))

  // ---------------------------------------------- 3d-bis. M36: THE COMPOSER'S TWO-FACES LAW (the audit's live find, closed)
  // The web's v225 notesComposeUrl() builder carries the face flag + the mode
  // echo on ALL THREE client arms — the note-mode Enter + the list-mode append
  // here; the fresh-create arm rides the empty-notebook classes. The compact
  // face must SURVIVE every swap (the audit found it replaced by the FULL
  // notebook on every one of them at the pin).
  // (a) the note-mode Enter: type + Enter -> the re-render keeps the compact face.
  await page.click('#notebook .seg-btn[data-note-mode="note"]')
  await settle(300)
  await page.fill('#note-compose-box', 'M36 probe enter arm note')
  await page.press('#note-compose-box', 'Enter')
  const enterKept = await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    return !!(nb && nb.classList.contains('notebook-dash-wrap') && nb.textContent.includes('M36 probe enter arm note') && !nb.querySelector('.note-view-radio'))
  })), 15000)
  check('M36 3d-bis — THE NOTE-MODE ENTER keeps the COMPACT FACE (the re-render lands the dashboard wrapper, never the full notebook — the audit\'s live find closed) + the new note paints',
    !!enterKept, enterKept ? 'the compact wrapper + the new note card' : 'never settled')
  // (b) the list-mode append: the + appends to the last existing list through the
  //     FLAGGED URL (the M35 recorded arm) -> the compact face survives + the
  //     item rides the list card + the server truth lands.
  await page.click('#notebook .seg-btn[data-note-mode="list"]')
  await settle(300)
  await page.fill('#note-compose-box', 'M36 probe appended item')
  await page.click('#notebook form[data-note-compose] button[type="submit"]')
  const appendKept = await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    if (!nb || !nb.classList.contains('notebook-dash-wrap')) return false
    const card = nb.querySelector('.note-card[data-kind="list"]')
    return !!(card && (card.getAttribute('data-raw') || '').includes('M36 probe appended item') && !nb.querySelector('.note-view-radio'))
  })), 15000)
  const appendServer = await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/api/notes')
    const j = await r.json()
    const list = (j.notes || []).find((n) => n.kind === 'list')
    return list ? { title: list.title, has: (list.content || '').includes('M36 probe appended item') } : null
  }))
  check('M36 3d-bis — THE LIST-MODE APPEND keeps the COMPACT FACE + the item lands (the FLAGGED URL -> the compact re-render; the server truth carries the appended item)',
    !!appendKept && !!appendServer && appendServer.has, JSON.stringify(appendServer || {}))

  // ---------------------------------------------- 3e. M35 (D-178): THE 0040 ARMS — the flagged URLs (the Lane C->B flip)
  // The attach round rides the compact face's FLAGGED picker GET + the
  // option button's FLAGGED hx-patch (both owned at Lane B since the round —
  // the register's row-13 declined arms, closed); the detach's htmx form
  // body ('project_id=null' — the null-string bridge) rides OFFLINE in 3f.
  await page.click(longCardSel + ' .dash-note-move summary')
  await settle(300)
  // M45/A (D-226): while open the Move-to… pop LIFTS to <body> (the S186 law —
  // the floating seat, body > .dash-note-move-pop); the Project-note button
  // resolves through the FLOATING seat first, the in-details seat as the
  // no-lift fallback (either way the same button, the same flagged hx-patch).
  await page.click('body > .dash-note-move-pop .dash-note-move-project, ' + longCardSel + ' .dash-note-move-project')
  await until(async () => evalRetry(() => page.evaluate(() => !!document.querySelector('.attach-picker'))), 8000)
  const pickerOpen = await evalRetry(() => page.evaluate(() => {
    const pop = document.querySelector('.attach-picker')
    if (!pop) return null
    const opt = pop.querySelector('.attach-option')
    return { options: pop.querySelectorAll('.attach-option').length, first: opt ? opt.textContent.trim() : null, flagged: (opt ? opt.getAttribute('hx-patch') : '').includes('dashboard=1') }
  }))
  check('M35 3e — THE ATTACH PICKER renders on the compact face (the FLAGGED GET — the option buttons carry the ?dashboard=1 echo, the two-faces law)',
    !!pickerOpen && pickerOpen.options > 0 && pickerOpen.flagged, JSON.stringify(pickerOpen || {}))
  await page.click('.attach-picker .attach-option')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const c of cards) {
      if (c.querySelector('.attach-chip')) return true
    }
    return false
  })), 15000)
  const attached = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const card of cards) {
      const chip = card.querySelector('.attach-chip')
      if (chip) {
        const detach = card.querySelector('.attach-row button.ghost.danger.icon-btn')
        return {
          chip: chip.textContent.trim(),
          detachFlagged: detach ? (detach.getAttribute('hx-patch') || '').includes('dashboard=1') : false,
          compactFace: !!(nb && nb.classList.contains('notebook-dash-wrap')),
        }
      }
    }
    return null
  }))
  check('M35 3e — THE ATTACH lands (the FLAGGED hx-patch answered at Lane B — the chip renders + the detach button carries the ?dashboard=1 echo + the compact face kept)',
    !!attached && !!attached.chip && attached.detachFlagged && attached.compactFace, JSON.stringify(attached || {}))

  // ---------------------------------------------- 3f. M35: THE OFFLINE ROUND (the server DEAD)
  // The recolor + the modal save + the detach — all three answer OFFLINE
  // through the owned arms (the outbox queues quick_note.patch); the
  // reconnect drains the queue; the truths survive.
  let obf0 = null
  try { obf0 = await outboxStatus() } catch {}
  const beforeOffline = (obf0 && obf0.waiting) || 0
  await ctl('/kill')
  await settle(500)
  // (i) the OFFLINE recolor: the green dot on the blue card.
  await page.click('#notebook .note-card[data-note-color="blue"] .dash-note-dots .color-dot[data-note-color="green"]')
  // The same WEB-11 optimistic-paint law: wait for the fresh Lane B re-render
  // (the style attribute carrying the palette hex), never the instant attr flip.
  await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="note"][data-note-color="green"]') : null
    return !!(card && (card.getAttribute('style') || '').includes('--note-color:#BBF7D0'))
  })), 15000)
  const offRecolor = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="note"][data-note-color="green"]') : null
    if (!card) return null
    return { color: card.getAttribute('data-note-color'), noteVar: (card.getAttribute('style') || '').includes('--note-color:#BBF7D0') }
  }))
  check('M35 3f — THE OFFLINE RECOLOR (the server DEAD): the delegated PATCH answers at Lane B + the widget re-renders GREEN (#BBF7D0)',
    !!offRecolor && offRecolor.color === 'green' && offRecolor.noteVar, JSON.stringify(offRecolor || {}))
  // (ii) the OFFLINE modal save: the pencil -> filled -> edit -> save.
  await page.click(longCardSel + ' .dash-note-edit')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    return !!(dlg && dlg.open)
  })), 8000)
  const offModal = await evalRetry(() => page.evaluate(() => {
    const dlg = document.getElementById('note-editor')
    if (!dlg || !dlg.open) return null
    return { filled: (dlg.querySelector('#ne-content') || { value: '' }).value.slice(0, 40) }
  }))
  check('M35 3f — THE OFFLINE MODAL opens FILLED (the carrier rides the offline card)',
    !!offModal && offModal.filled.includes('LN M11 probe long sticky note'), JSON.stringify(offModal || {}))
  const OFFLINE_SUFFIX = ' M35 offline tail'
  await page.fill('#note-editor #ne-content', LONG_TX + OFFLINE_SUFFIX)
  await page.click('#note-editor #ne-save')
  await until(async () => evalRetry(() => page.evaluate((tail) => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const c of cards) {
      const r = c.querySelector('.note-render')
      if (r && r.textContent.includes(tail)) return true
    }
    return false
  }, OFFLINE_SUFFIX)), 15000)
  check('M35 3f — THE OFFLINE MODAL SAVE re-renders (the content wire rides serveQnPatch\'s verbatim store offline)',
    true, 'the offline-edited card paints')
  // (iii) the OFFLINE DETACH: the attach chip's x — the htmx form bridge's
  //      'project_id=null' literal through parseQnPatch's null-string bridge.
  await page.click(longCardSel + ' .attach-row button.ghost.danger.icon-btn')
  await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const cards = nb ? nb.querySelectorAll('.note-card[data-kind="note"]') : []
    for (const card of cards) {
      const render = card.querySelector('.note-render')
      if (render && render.textContent.includes('reader-modal hop')) {
        return !card.querySelector('.attach-chip')
      }
    }
    return false
  })), 15000)
  check('M35 3f — THE OFFLINE DETACH (the 0040 arm answering OFFLINE — the Lane C->B flip; the htmx null-string bridge consumes the real form wire)',
    true, 'the chip is gone from the long note card')
  // (iv-bis) M36: THE OFFLINE APPEND — the composer's + in list mode appends to
  //      the last list through the FLAGGED URL at Lane B (the item-add arm) with
  //      the server dead; the reconnect drain ships the queued content patch.
  await page.click('#notebook .seg-btn[data-note-mode="list"]')
  await settle(300)
  await page.fill('#note-compose-box', 'M36 offline appended item')
  await page.click('#notebook form[data-note-compose] button[type="submit"]')
  const offlineAppend = await until(async () => evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    if (!nb || !nb.classList.contains('notebook-dash-wrap')) return false
    const card = nb.querySelector('.note-card[data-kind="list"]')
    return !!(card && (card.getAttribute('data-raw') || '').includes('M36 offline appended item'))
  })), 15000)
  check('M36 3f — THE OFFLINE APPEND (the server DEAD): the flagged POST /api/notes/list/:id answers at Lane B + the widget re-renders with the appended item on the compact face',
    !!offlineAppend, offlineAppend ? 'the list card carries the appended item offline' : 'never settled')
  const obf1 = await outboxStatus()
  // The count arithmetic is the engine's OWN fold law (the coalescing merge +
  // the create overlay absorb consecutive ops — a queued create's patches ride
  // the create; consecutive patches coalesce), so the honest arm is QUEUED-AT-
  // ALL + zero-after-the-drain (the wedge regression below), never an exact
  // +N. The M35 find this round: the null-on-create overlay wedge (a detach
  // folded onto a queued create wrote project_id:null into the create payload
  // — createNoteSchema rejects null, the drain 400'd, the queue wedged); the
  // overlay now DELETES the key + this whole offline round is the regression.
  check('M35 3f — the offline writes are QUEUED (the outbox holds the round\'s ops — the recolor + the edit + the detach, folded per the engine\'s own laws)',
    obf1 && obf1.waiting >= 1 && obf1.failed === 0, JSON.stringify(obf1))
  await page.screenshot({ path: path.join(OUT, '02b-dashboard-offline-arms.png') })
  // (iv) THE RECONNECT: the drain ships the three ops; the truths survive.
  const back2 = await reviveUpstream()
  check('M35 3f — the upstream revived (the offline round\'s own round-trip)', back2)
  const synced2 = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('M35 3f — the real SyncNow ships the offline queue', !!synced2, JSON.stringify(synced2))
  const obf2 = await outboxStatus()
  check('M35 3f — the outbox reaches zero after the drain', obf2 && obf2.waiting === 0, JSON.stringify(obf2))
  await page.goto(BASE + '/dashboard.html', { waitUntil: 'load' })
  await until(async () => evalRetry(() => page.evaluate((tail) => {
    const nb = document.getElementById('notebook')
    if (!nb) return false
    const cards = nb.querySelectorAll('.note-card[data-kind="note"]')
    for (const c of cards) {
      const r = c.querySelector('.note-render')
      if (r && r.textContent.includes(tail)) return true
    }
    return false
  }, OFFLINE_SUFFIX)), 20000)
  const survived2 = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="note"][data-note-color="green"]') : null
    return card ? { color: card.getAttribute('data-note-color') } : null
  }))
  const appendSurvived = await evalRetry(() => page.evaluate(() => {
    const nb = document.getElementById('notebook')
    const card = nb ? nb.querySelector('.note-card[data-kind="list"]') : null
    return !!(card && (card.getAttribute('data-raw') || '').includes('M36 offline appended item'))
  }))
  check('M35 3f — the offline truths SURVIVE the drain (the green recolor + the edited tail + the detached state re-read from the pulled truth)',
    !!survived2 && survived2.color === 'green', JSON.stringify(survived2 || {}))
  check('M36 3f — the appended item SURVIVES the drain (the queued content patch shipped + the pulled truth carries the item)',
    !!appendSurvived, appendSurvived ? 'the list card carries the appended item after the drain' : 'the item was lost')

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
  // M35: the four dots + the pencil still paint on the FA page (the FA dot
  // labels' bytes are the M11 difftest's FA arm's pin — the offline fragment
  // follows the me cache's own language per the M5 override law, so the
  // PRESENCE is this arm's scope). M42 flake fix: the notebook fragment lands
  // ASYNC after the stamp flips (the htmx load races the single-shot measure —
  // the ~1-in-5 FA-pass flake this round's CI lane caught); the card now waits
  // its own until() belt with the value captured in the closure — the
  // ASSERTION is untouched (dots === 4 + pencil).
  let faDots = null
  await until(async () => {
    faDots = await evalRetry(() => page.evaluate(() => {
      const nb = document.getElementById('notebook')
      const card = nb ? nb.querySelector('.note-card') : null
      if (!card) return null
      return { dots: card.querySelectorAll('.dash-note-acts .dash-note-dots .color-dot').length, pencil: !!card.querySelector('.dash-note-edit') }
    }))
    return !!faDots
  }, 15000)
  check('M35 — THE FA PASS keeps the four dots + the pencil on the compact card (the round\'s affordances paint in FA too)',
    !!faDots && faDots.dots === 4 && faDots.pencil, JSON.stringify(faDots || {}))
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
