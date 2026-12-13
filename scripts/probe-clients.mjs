#!/usr/bin/env node
// ============================================================================
// probe-clients.mjs — the M14 CLIENTS PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (the Tier-3 clients round, part 3 — decision 138's rung 3;
// PARITY row 22's offline test) — the client-work home through the REAL
// chain (the m14 harness: the real localnode at SYNC_REF, the real
// mirror/engine/bridge/registry/router, the /wails blobs + event relay,
// the control route's /kill + /revive arms):
//
//   1. THE PAGE IS SERVED: /clients.html returns the island's document
//      (Lane A — the M14 embed) — the doc-lane markers + the login gate +
//      the KEPT htmx (the page's OWN transport — the S24 sparks shape) +
//      the page's own controller (clients-page.js) + the rail mount, with
//      the stripped chrome GONE (idiomorph/alpine/boot/hib-init/mobile-nav/
//      install-prompt).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE FRAGMENT RENDERS ONLINE through the page's OWN htmx: the
//      #client-body hx-get="/api/clients" swap lands — the seeded client
//      project's card + its task + its payment badge (Lane B — this
//      round's own read family).
//   4. THE QUICK-ADD DIALOG (online): the data-clientquickadd dialog opens,
//      the debounced duplicate-check answers, the create rides POST
//      /api/projects (the owned S17 family) through the router and lands
//      on the project page.
//   5. THE OFFLINE RELOAD (the server DEAD): the page boots from the
//      island AND the fragment renders the REAL mirrored data from the
//      MIRROR (Lane B — the honest answer, never the offline page).
//   6. THE RECONNECT ROUND: the revive + the page reloads green.
//   7. THE FA PASS: the real SetLanguage → dir=rtl + the FA words on the
//      client-i18n surfaces, offline (the STAMP + the §36.3 law).
//   8. ZERO page errors through the whole story + the end-of-run revive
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
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-clients' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['clients.html', 'js/clients-page.js', 'vendor/htmx.min.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-clients'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m14 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// The harness's seeded fixture rows (m14_test.go's seed — the probe's arms
// read them back through the page's own surfaces).
const SEED_CLIENT = 'LN M14 probe client'
const SEED_TASK = 'LN M14 probe task'
const SEED_PAYMENT = 'LN M14 probe payment'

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
  const firstResp = await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  console.log('  [diag] /clients.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /clients.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !!document.getElementById('cli-back-board'),
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/clients-page.js"]'),
    rail: !!document.querySelector('[data-nav]'),
    quickAdd: !!document.querySelector('[data-clientquickadd]'),
    bodyMount: !!document.getElementById('client-body'),
    // the stripped chrome must be GONE (the M14 strip ops)
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s clients page (Lane A — the gate + the back link + the KEPT htmx + the page\'s own controller + the rail mount + the quick-add; the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.htmx && docShape.controller && docShape.rail && docShape.quickAdd && docShape.bodyMount &&
    docShape.noIdiomorph && docShape.noAlpine && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the clients page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE FRAGMENT RENDERS ONLINE
  const frag = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      client: document.body.textContent.includes('LN M14 probe client'),
      task: document.body.textContent.includes('LN M14 probe task'),
      payment: document.body.textContent.includes('LN M14 probe payment'),
      card: !!document.querySelector('.project-card'),
    })))
    return ok.client && ok.task && ok.payment && ok.card
  }, 12000)
  check('the fragment renders online through the page\'s own htmx (the seeded client card + its task + its payment — Lane B)', frag)
  await page.screenshot({ path: path.join(OUT, '01-online-fragment.png'), fullPage: true })

  // ---------------------------------------------- 4. THE QUICK-ADD DIALOG (online)
  await page.click('[data-clientquickadd]')
  await page.waitForSelector('#client-form', { timeout: 8000 })
  await page.fill('#c-client', 'LN M14 probe new client')
  await page.fill('#c-title', 'LN M14 probe created project')
  await page.locator('#client-form button[type="submit"], #client-form .btn').last().click()
  const landed = await until(() => page.url().includes('project.html?id='), 12000)
  if (!landed) {
    const diag = await evalRetry(() => page.evaluate(() => ({
      url: location.href,
      err: (document.getElementById('c-error') || { textContent: '' }).textContent,
      dialogOpen: !!(document.getElementById('client-form') && document.getElementById('client-form').checkVisibility()),
      hasNav: !!window.hibanaNav,
    })))
    console.log('  [diag] quick-add: ' + JSON.stringify(diag))
  }
  check('the quick-add dialog creates a client project through the owned POST /api/projects (the project page lands)', landed, page.url())

  // ---------------------------------------------- 5. THE OFFLINE RELOAD
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  const off = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      client: document.body.textContent.includes('LN M14 probe client'),
      task: document.body.textContent.includes('LN M14 probe task'),
      payment: document.body.textContent.includes('LN M14 probe payment'),
      offlinePage: !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet'),
    })))
    return ok.client && ok.task && ok.payment && !ok.offlinePage
  }, 12000)
  check('the OFFLINE reload boots from the island AND the fragment renders the mirrored client data (Lane B — the offline page never shows)', off)
  await page.screenshot({ path: path.join(OUT, '02-offline-fragment.png'), fullPage: true })

  // ---------------------------------------------- 6. THE RECONNECT ROUND
  await reviveUpstream()
  await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  const back = await until(() => evalRetry(() => page.evaluate(() => document.body.textContent.includes('LN M14 probe client'))), 12000)
  check('the reconnect round: the revived page renders again', back)

  // ---------------------------------------------- 7. THE FA PASS (offline)
  // The M5 override law (RECON §36.3-36.4, the dashboard probe's own shape):
  // the offline flip applies to the STAMP + the client-i18n surfaces on the
  // RELOADED page (the data-i18n elements — the h1's pages.clients); the
  // FRAGMENT words follow the me cache's own language until a round
  // refreshes it (the recorded law).
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  await until(() => evalRetry(() => page.evaluate(() => document.body.textContent.includes('LN M14 probe client'))), 12000)
  const faSet = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!faSet, JSON.stringify(faSet))
  await page.goto(BASE + '/clients.html', { waitUntil: 'load' })
  const fa = await until(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('main h1') || { textContent: '' }).textContent.trim(),
    })))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'مشتری‌ها' ? ok : null
  }, 15000)
  check('the FA clients page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the h1 (the M5 override law, offline)', !!fa, JSON.stringify(fa))
  await page.screenshot({ path: path.join(OUT, '03-fa-offline.png'), fullPage: true })

  // ---------------------------------------------- 8. the revive law + the errors
  await reviveUpstream()
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('\n[probe-clients] ' + failures.length + ' FAILURES: ' + failures.join(' / '))
    process.exit(1)
  }
  console.log('\n[probe-clients] ALL GREEN')
}

main().catch((e) => {
  console.error('[probe-clients] crashed:', e)
  process.exit(1)
})
