#!/usr/bin/env node
// ============================================================================
// probe-reports.mjs — the M16 REPORTS PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (the reports/hurdles families, rung 4 — decision 138's final
// Tier-3 read rung; PARITY row 20's offline test) — the reports home through
// the REAL chain (the m16 harness: the real localnode at SYNC_REF, the real
// mirror/engine/bridge/registry/router, the /wails blobs + event relay, the
// control route's /kill + /revive arms):
//
//   1. THE PAGE IS SERVED: /reports.html returns the island's document
//      (Lane A — the M16 embed) — the doc-lane markers + the login gate +
//      the TWO KEPT vendors (htmx — #feed's own transport, the S24 keep
//      class; alpine — the `report` x-data component, the projects shape) +
//      the page's own controller (reports-page.js) + the rail mount, with
//      the stripped chrome GONE (idiomorph/boot/hib-init/mobile-nav/
//      install-prompt — the projects strip list).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE ALPINE ARMS RENDER ONLINE (the page's OWN load): the snapshot's
//      stat strip carries the seeded project's status count (badge-
//      developing >= 1) + the heatmap grid renders + today's cell is lit
//      by the seeded SOLVED hurdle + the htmx feed carries the seeded
//      project's row (Lane B — this round's own read family).
//   4. THE OFFLINE RELOAD (the server DEAD): the page boots from the
//      island AND every arm renders the REAL mirrored data from the MIRROR
//      (Lane B — the honest answer, never the offline page).
//   5. THE RECONNECT ROUND: the revive + the page reloads green.
//   6. THE FA PASS: the real SetLanguage → dir=rtl + lang=fa + the FA h1
//      (گزارش‌ها), offline (the STAMP + the §36.3 law).
//   7. ZERO page errors through the whole story + the end-of-run revive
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
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-reports' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['reports.html', 'js/reports-page.js', 'vendor/htmx.min.js', 'vendor/alpine.min.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-reports'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m16 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// The harness's seeded fixture rows (m16_test.go's seed — the probe's arms
// read them back through the page's own surfaces): one developing project +
// one SOLVED hurdle (today's heatmap cell + the summary's totalHurdles) +
// one backlog doc (the family's other mirror table).
const SEED_PROJECT = 'LN M16 probe reports'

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
  const firstResp = await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  console.log('  [diag] /reports.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /reports.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('rep-back-board'),  // M41/F20: the back row is RETIRED
    // The M16 keep-set: htmx (the feed's transport) AND alpine (the `report`
    // x-data component) — the projects.html shape, NOT the clients strip.
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    alpine: !!document.querySelector('script[src="/vendor/alpine.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/reports-page.js"]'),
    rail: !!document.querySelector('[data-nav]'),
    reportBody: !!document.getElementById('report-body'),
    feedMount: !!document.getElementById('feed'),
    // the stripped chrome must be GONE (the M16 strip ops)
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s reports page (Lane A — the gate + the back link + the TWO KEPT vendors [htmx + alpine] + the page\'s own controller + the rail mount + the report body; the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.htmx && docShape.alpine && docShape.controller && docShape.rail && docShape.reportBody && docShape.feedMount &&
    docShape.noIdiomorph && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the reports page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE ALPINE ARMS RENDER ONLINE
  // The snapshot's stat strip (the seeded project's status count), the
  // heatmap grid (today's cell lit by the seeded SOLVED hurdle) + the htmx
  // feed (the seeded project's row) — the five Lane B arms behind them.
  const online = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const devBadge = document.querySelector('.stat .badge-developing')
      const devCount = devBadge ? parseInt(devBadge.textContent.trim() || '0', 10) : 0
      const cells = document.querySelectorAll('.heatmap-cell')
      const lit = [...document.querySelectorAll('.heatmap-cell')].filter((c) => !c.className.includes('heatmap-l0')).length
      const feedRows = document.querySelectorAll('#feed li').length
      const feedHasSeed = document.getElementById('feed') ? document.getElementById('feed').textContent.includes('LN M16 probe reports') : false
      return { devCount, cells: cells.length, lit, feedRows, feedHasSeed }
    }))
    return ok.devCount >= 1 && ok.cells > 0 && ok.lit >= 1 && ok.feedRows > 0 && ok.feedHasSeed ? ok : null
  }, 15000)
  check('the Alpine arms render online (the snapshot\'s developing badge + the heatmap grid with today\'s lit cell + the htmx feed\'s seeded row — Lane B)', !!online, JSON.stringify(online || {}))
  await page.screenshot({ path: path.join(OUT, '01-online-reports.png'), fullPage: true })

  // ---------------------------------------------- 4. THE OFFLINE RELOAD
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  const off = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => {
      const devBadge = document.querySelector('.stat .badge-developing')
      const devCount = devBadge ? parseInt(devBadge.textContent.trim() || '0', 10) : 0
      const cells = document.querySelectorAll('.heatmap-cell')
      const lit = [...document.querySelectorAll('.heatmap-cell')].filter((c) => !c.className.includes('heatmap-l0')).length
      const feedHasSeed = document.getElementById('feed') ? document.getElementById('feed').textContent.includes('LN M16 probe reports') : false
      const offlinePage = !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet')
      return { devCount, cells: cells.length, lit, feedHasSeed, offlinePage }
    }))
    return ok.devCount >= 1 && ok.cells > 0 && ok.lit >= 1 && ok.feedHasSeed && !ok.offlinePage ? ok : null
  }, 15000)
  check('the OFFLINE reload boots from the island AND every arm renders the mirrored data (the snapshot + the heatmap + the feed — Lane B; the offline page never shows)', !!off, JSON.stringify(off || {}))
  await page.screenshot({ path: path.join(OUT, '02-offline-reports.png'), fullPage: true })

  // ---------------------------------------------- 5. THE RECONNECT ROUND
  await reviveUpstream()
  await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  const back = await until(() => evalRetry(() => page.evaluate(() => {
    const feed = document.getElementById('feed')
    return !!(feed && feed.textContent.includes('LN M16 probe reports'))
  })), 12000)
  check('the reconnect round: the revived page renders again', back)

  // ---------------------------------------------- 6. THE FA PASS (offline)
  // The M5 override law (RECON §36.3-36.4): the offline flip applies to the
  // STAMP + the data-i18n surfaces on the RELOADED page (the h1's
  // pages.reports); the Alpine-rendered words follow the me cache's own
  // language until a round refreshes it (the recorded law).
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  await until(() => evalRetry(() => page.evaluate(() => {
    const feed = document.getElementById('feed')
    return !!(feed && feed.textContent.includes('LN M16 probe reports'))
  })), 12000)
  const faSet = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!faSet, JSON.stringify(faSet))
  await page.goto(BASE + '/reports.html', { waitUntil: 'load' })
  const fa = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('main h1') || { textContent: '' }).textContent.trim(),
    })))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'گزارش‌ها' ? ok : null
  }, 15000)
  check('the FA reports page: the STAMP flips (dir=rtl + lang=fa) + the h1 translates (گزارش‌ها — the M5 override law, offline)', !!fa, JSON.stringify(fa))
  await page.screenshot({ path: path.join(OUT, '03-fa-offline.png'), fullPage: true })

  // ---------------------------------------------- 7. the revive law + the errors
  await reviveUpstream()
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('\n[probe-reports] ' + failures.length + ' FAILURES: ' + failures.join(' / '))
    process.exit(1)
  }
  console.log('\n[probe-reports] ALL GREEN')
}

main().catch((e) => {
  console.error('[probe-reports] crashed:', e)
  process.exit(1)
})
