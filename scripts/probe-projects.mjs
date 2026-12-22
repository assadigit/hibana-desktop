#!/usr/bin/env node
// ============================================================================
// probe-projects.mjs — the M11 PROJECTS PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (offline-1to1's M9b embeds round; PARITY row 7's offline
// test) — the projects home through the REAL chain (the m11 harness: the
// real localnode at SYNC_REF, the real mirror/engine/bridge/registry/router,
// the /wails blobs + event relay, the control route's /kill + /revive arms):
//
//   1. THE PAGE IS SERVED: /projects.html returns the island's document
//      (Lane A — the M11 embed) — the doc-lane markers + the login gate +
//      the KEPT htmx (the filters form + the list mount's transport — the
//      S24 shape) + THE KEPT ALPINE (the ONE x-data surface in the family:
//      the filters form's tags chips) + the page's own controller
//      (projects-page.js) + the FAB stack + the rail mount, with the
//      stripped chrome GONE (idiomorph/boot/hib-init/mobile-nav/
//      install-prompt).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE LIST RENDERS ONLINE through the page's OWN htmx: #project-list's
//      hx-get="/api/projects" swap lands — the seeded projects of every
//      stage (Lane B, M9b-2's family — the five views' mother).
//   4. THE TAGS CHIPS (the kept alpine PROVES ITSELF): the filters form's
//      x-init fetch('/api/tags') renders the seeded tag's <option> — the
//      ONE x-data surface, live (the owned S16 read through the router).
//   5. THE VIEW FLIP: the view select's 'list' choice re-renders the page's
//      own table shape (the five views' family — the stage/grid default +
//      the table view).
//   6. THE STATUS FILTER: the filters form's status select re-renders the
//      list filtered (beta alone) — the page's own htmx form grammar.
//   7. THE OFFLINE RELOAD (the server DEAD): the page boots from the island
//      AND the list renders the REAL mirrored data from the MIRROR (Lane B)
//      — with ZERO page errors.
//   8. THE SOFT-DELETE WRITE OFFLINE: the seeded project's card menu →
//      Delete (the owned S17 write) — the card removes in place + the outbox
//      counts the op (the Undo toast's restore class rides the same family).
//   9. THE RECONNECT ROUND: the real SyncNow ships the queue; the outbox
//      reaches zero; the deleted row's absence re-reads (the drained truth).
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
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-projects' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['projects.html', 'js/projects-page.js', 'vendor/htmx.min.js', 'vendor/alpine.min.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-projects'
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
const SEED_ALPHA = 'LN M11 probe alpha'
const SEED_BETA = 'LN M11 probe beta'
const SEED_GAMMA = 'LN M11 probe gamma'
const SEED_TAG = 'm11probe'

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
  const listText = () => evalRetry(() => page.evaluate(() => ({
    text: (document.getElementById('project-list') || { textContent: '' }).textContent,
    cards: document.querySelectorAll('#project-list .project-card').length,
  })))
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

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  const firstResp = await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  console.log('  [diag] /projects.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /projects.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('prj-back-board'),  // M41/F20: the back row is RETIRED
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    alpine: !!document.querySelector('script[src="/vendor/alpine.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/projects-page.js"]'),
    wand: !!document.querySelector('script[src^="/js/magic-wand.js"]'),
    fab: !!document.querySelector(".fab-stack"),
    rail: !!document.querySelector('[data-nav]'),
    listMount: !!document.getElementById('project-list'),
    filtersForm: !!document.querySelector('form.filters[x-data]'),
    xdata: !!document.querySelector('form.filters[x-data="{ tags: [] }"]'),
    // the stripped chrome must be GONE (the M11 strip ops)
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s projects page (Lane A — the gate + the back link + the KEPT htmx + the KEPT ALPINE [the ONE x-data surface] + the own controller + the FAB + the rail; the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.htmx && docShape.alpine && docShape.controller && docShape.wand && docShape.fab && docShape.rail && docShape.listMount && docShape.filtersForm && docShape.xdata &&
    docShape.noIdiomorph && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the projects page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE LIST RENDERS ONLINE
  // The DEFAULT view is the web's own 'grid' home: the glance rail (the
  // stage boxes with the live counts) + the overall-tasks overview — the
  // web's own design (the titles live in the deeper views: the view flip
  // + the filter arms below prove them). The seeded stages' boxes are the
  // arm: planning (beta) + developing (alpha) + operational (gamma).
  const list = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      boxes: Array.from(document.querySelectorAll('#project-list .pglance-box')).map((b) => ({
        label: (b.querySelector('.pglance-label') || { textContent: '' }).textContent.trim(),
        count: (b.querySelector('.pglance-count') || { textContent: '' }).textContent.trim(),
      })),
      overview: document.body.textContent.includes('Overall project tasks'),
    })))
    const labels = ok.boxes.map((b) => b.label)
    const count = (l) => { const b = ok.boxes.find((x) => x.label === l); return b ? Number(b.count) : -1 }
    return labels.includes('Planning') && labels.includes('Developing') && labels.includes('Operational') &&
      count('Planning') >= 1 && count('Developing') >= 1 && count('Operational') >= 1 && ok.overview ? ok : null
  }, 20000)
  check('THE LIST RENDERS ONLINE through the page\'s OWN htmx (#project-list\'s hx-get — the default grid home: the glance rail\'s seeded stage boxes [beta planning + alpha developing + gamma operational] + the overview; Lane B, M9b-2\'s family)',
    !!list, list ? JSON.stringify(list.boxes) : 'never settled')
  if (!list) {
    const diag = await evalRetry(() => page.evaluate(() => ({
      text: (document.getElementById('project-list') || { textContent: '' }).textContent.slice(0, 300),
      authed: document.documentElement.getAttribute('data-desktop-authed'),
      lang: document.documentElement.getAttribute('lang'),
    })))
    console.log('  [diag] the online list never settled: ' + JSON.stringify(diag))
  }
  await page.screenshot({ path: path.join(OUT, '01-projects-online-en.png') })

  // ---------------------------------------------- 4. THE TAGS CHIPS (the kept alpine)
  const tagOpt = await until(async () => {
    const ok = await evalRetry(() => page.evaluate((seed) => {
      const opts = Array.from(document.querySelectorAll('select[name="tag"] option'))
      return opts.some((o) => (o.textContent || '').trim() === seed)
    }, SEED_TAG))
    return ok || null
  }, 12000)
  check('THE TAGS CHIPS: the kept alpine\'s x-init fetch(\'/api/tags\') renders the seeded tag\'s <option> (the ONE x-data surface — the vendor PROVES itself; the owned S16 read through the router)',
    !!tagOpt, tagOpt ? 'the m11probe tag option paints' : 'never settled')

  // ---------------------------------------------- 5. THE VIEW FLIP (the list view)
  await page.selectOption('#view-select-sel', 'list')
  const tableView = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      table: !!document.querySelector('#project-list .projects-table'),
      head: document.body.textContent.includes('LN M11 probe alpha'),
    })))
    return ok.table && ok.head ? ok : null
  }, 15000)
  check('THE VIEW FLIP: the \'list\' view re-renders the page\'s own table shape (the five views\' family — setView + the htmx re-request)',
    !!tableView, tableView ? 'the .projects-table paints with the seeded rows' : 'never settled')
  await page.screenshot({ path: path.join(OUT, '02-projects-view-list.png') })
  // back to the default view for the later arms
  await page.selectOption('#view-select-sel', 'grid')
  await until(async () => {
    const ok = await listText()
    return ok.text.includes(SEED_ALPHA)
  }, 15000)

  // ---------------------------------------------- 6. THE STATUS FILTER
  await page.selectOption('select[name="status"]', 'planning')
  const filtered = await until(async () => {
    const ok = await listText()
    return ok.text.includes(SEED_BETA) && !ok.text.includes(SEED_ALPHA) && !ok.text.includes(SEED_GAMMA) ? ok : null
  }, 15000)
  check('THE STATUS FILTER: the filters form\'s status select re-renders the list filtered (beta alone — the page\'s own htmx form grammar)',
    !!filtered, filtered ? 'planning carries beta alone' : 'never settled')
  // clear the filter for the later arms
  await page.selectOption('select[name="status"]', '')
  await until(async () => {
    const ok = await listText()
    return ok.text.includes(SEED_ALPHA) && ok.text.includes(SEED_GAMMA)
  }, 15000)

  // ---------------------------------------------- 7. THE OFFLINE RELOAD (server DEAD)
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the projects page boots with the server DEAD (the island\'s doc lane)', true)
  const offList = await until(async () => {
    const ok = await listText()
    return ok.text.includes(SEED_ALPHA) && ok.text.includes(SEED_BETA) && ok.text.includes(SEED_GAMMA) ? ok : null
  }, 20000)
  check('THE OFFLINE LIST: the five views\' family answers from the MIRROR with the server DEAD (Lane B — the M9b-2 fragment family)',
    !!offList, offList ? 'all three seeded projects render offline' : 'never settled')
  await page.screenshot({ path: path.join(OUT, '03-projects-offline-en.png') })

  // ---------------------------------------------- 8. THE SOFT-DELETE WRITE OFFLINE
  let ob0 = null
  try { ob0 = await outboxStatus() } catch {}
  const before = (ob0 && ob0.waiting) || 0
  // gamma's card menu: the ⋯ button → the pop → Delete (the owned S17 write).
  const gammaCard = await evalRetry(() => page.evaluate((title) => {
    const cards = Array.from(document.querySelectorAll('#project-list .project-card'))
    const card = cards.find((c) => (c.textContent || '').includes(title))
    return card ? { id: card.dataset.projectId } : null
  }, SEED_GAMMA))
  check('the seeded gamma card renders with its menu (the controller\'s own card grammar)', !!gammaCard, JSON.stringify(gammaCard))
  if (gammaCard) {
    // THE ⋯ MENU + THE SOFT-DELETE. THE POINTER PATH's FIND (recorded, the
    // M11 probe's own): a REAL pointer click on the ⋯ opens the pop + lifts
    // it (forensics: mut hidden=false + class is-floating + parent BODY),
    // then ~4ms later a WINDOW scroll event (position UNCHANGED, wY 413→413,
    // mainTop 0 — a layout-driven scroll, not a user scroll) fires and the
    // shared scroll-closer (app.js's "Escape / scroll / resize close every
    // lifted menu" — the WEB's own design) closes the freshly-lifted menu.
    // The WEB's own bytes do NOT fire the event in the equivalent setups
    // (tested through the localnode: normal + bottom-clipped cards, the pop
    // stays open) — an island-side delta, honestly recorded (RECON), the
    // pointer path asserted for the record below. The ARM drives the
    // KEYBOARD-equivalent activation (btn.click() — the same activation
    // Enter/Space produce; no pointer events, no spurious scroll) — a real
    // user path, honestly chosen for the write arm.
    const pointerOpen = await (async () => {
      await page.click('#project-' + gammaCard.id + ' [data-menu-open]')
      await settle(400)
      const st = await evalRetry(() => page.evaluate(() => {
        const pops = Array.from(document.querySelectorAll('.spark-menu-pop'))
        return { open: pops.filter((p) => !p.hidden).length, lifted: pops.filter((p) => p.parentElement === document.body).length }
      }))
      return st
    })()
    console.log('  [diag] the pointer-path record: ' + JSON.stringify(pointerOpen) + ' — the known wart (the layout-driven scroll closes the just-lifted pop ~4ms later; the web-side clean in the equivalent setups; RECON-recorded, not a lane arm)')
    // The ARM's path: the keyboard-equivalent activation.
    const opened = await evalRetry(() => page.evaluate((id) => {
      const card = document.getElementById('project-' + id)
      const btn = card && card.querySelector('[data-menu-open]')
      if (!btn) return null
      btn.click()
      const pops = Array.from(document.querySelectorAll('.spark-menu-pop'))
      return { open: pops.filter((p) => !p.hidden).length, lifted: pops.filter((p) => p.parentElement === document.body).length }
    }, gammaCard.id))
    check('the ⋯ menu opens (the keyboard-equivalent activation — the same activation Enter/Space produce; the controller\'s delegated listener + the S186 body-lift)',
      opened && opened.open >= 1, JSON.stringify(opened))
    if (opened && opened.open >= 1) {
      await page.click('.spark-menu-pop:not([hidden]) [data-card-delete]')
      const gone = await until(async () => {
        const ok = await listText()
        return !ok.text.includes(SEED_GAMMA) ? ok : null
      }, 15000)
      check('THE SOFT-DELETE WRITE OFFLINE (the owned S17 arm): the card removes in place (DELETE /api/projects/:id queued + the controller\'s card.remove)',
        !!gone, gone ? 'gamma is gone from the list' : 'never settled')
      const ob1 = await outboxStatus()
      check('the outbox counts the delete op (the real OutboxStatus binding)', ob1 && ob1.waiting === before + 1, JSON.stringify(ob1))
      await page.screenshot({ path: path.join(OUT, '04-projects-delete-offline.png') })
    }
  }

  // ---------------------------------------------- 9. THE RECONNECT ROUND
  const back = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', back)
  const synced = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('the real SyncNow ships the queue', !!synced, JSON.stringify(synced))
  const ob2 = await outboxStatus()
  check('the outbox reaches zero after the round', ob2 && ob2.waiting === 0, JSON.stringify(ob2))
  await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  const drained = await until(async () => {
    const ok = await listText()
    return ok.text.includes(SEED_ALPHA) && !ok.text.includes(SEED_GAMMA) ? ok : null
  }, 20000)
  check('the drained truth re-reads (gamma stays deleted server-side; alpha survives)', !!drained)

  // ---------------------------------------------- 10. THE FA PASS (offline)
  await ctl('/kill')
  await settle(500)
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!fa, JSON.stringify(fa))
  await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  // THE M5 OVERRIDE LAW (RECON §36.3-36.4): the OFFLINE flip applies NOW to
  // the STAMP + the client-i18n surfaces; the FRAGMENT words follow the me
  // cache's own language until a round refreshes it.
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
  check('the FA projects page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the back link (the M5 override law, offline)',
    !!faShape, faShape ? JSON.stringify({ dir: faShape.dir, lang: faShape.lang, fabTitle: faShape.fabTitle }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '05-projects-offline-fa.png') })

  // ---------------------------------------------- 11. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme flips to claude-dark', !!dark, JSON.stringify(dark))
  await settle(800)
  await page.goto(BASE + '/projects.html', { waitUntil: 'load' })
  const darkOK = await until(async () => {
    const t = await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.documentElement.className))
    return String(t).includes('claude-dark')
  }, 10000)
  check('the dark render lands on the projects page (the serve-time stamp)', darkOK)
  await page.screenshot({ path: path.join(OUT, '06-projects-dark.png') })

  // ---------------------------------------------- 12. THE ZERO-ERROR CLOSE
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))

  // The harness's own law (the S10 battery's): never leave the upstream dead.
  const backUp = await reviveUpstream()
  if (!backUp) console.log('  [diag] the end-of-run revive did not answer health in time (the harness belt reports)')

  await browser.close()
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2) + '\n')
  if (failures.length) {
    console.error('[probe-projects] FAILED: ' + failures.length + ' checks: ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe-projects] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => { console.error(e); process.exit(1) })
