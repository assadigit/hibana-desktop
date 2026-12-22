#!/usr/bin/env node
// ============================================================================
// probe-tier1.mjs — the M6 GATEWAY-PAGE TIER PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (offline-1to1 Phase 3 Tier 1, spec §3.3 + PARITY rows 19/23/
// 268's offline test names) — the two THIN gateway pages through the REAL
// chain (the m6 harness: the real localnode at SYNC_REF, the real mirror/
// engine/bridge/registry/router, the /wails blobs + event relay, the
// control route's /kill + /revive arms):
//
//   1. THE PAGES ARE SERVED: /tasks + /archive return the island's documents
//      (Lane A) — the doc-lane markers + the login gate + the htmx tag.
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE LIST/SELF RENDER ONLINE through the page's OWN htmx: the ov
//      fragment (the heading, the count badge, the switcher chips, the rows
//      with their hue dots + the category chips) + the shelf fragment (the
//      parked row, its stage badge, the tag chips, the Restore button).
//   4. THE ?status= DEEP-LINK: the page's own inline allowlist script copies
//      the query onto hx-get before htmx boots (the seeded bug row + the
//      honest idea empty state).
//   5. THE OFFLINE RELOAD (the server DEAD): both pages boot from the island
//      AND render the REAL data from the MIRROR (Lane B — this round's own
//      lane) — with ZERO page errors.
//   6. THE WRITE OFFLINE through the page's own transport: the archive
//      page's Restore button (htmx POST → the router → Lane B: S17's owned
//      unarchive write + this round's shelf re-render) — the row disappears
//      IN PLACE, the outbox counts the op through the real OutboxStatus
//      binding.
//   7. THE RECONNECT round: the real SyncNow ships the queue; the outbox
//      reaches zero; the shelf's truth survives the pull.
//   8. THE FA PASS: the real SetLanguage → dir=rtl + the FA words on both
//      pages, offline.
//   9. THE DARK PASS: the real SetTheme → the claude-dark render.
//  10. ZERO page errors through the whole story.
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
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-tier1' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['tasks.html', 'archive.html', 'vendor/htmx.min.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-tier1'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m6 harness)')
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
  // The page's own transport (§26.8 (a): ONE atomic evaluate per poll beat).
  const api = (method, p, body) => page.evaluate(async ({ method, p, body }) => {
    const r = await fetch(p, {
      method,
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
    const text = await r.text()
    let j = null
    try { j = JSON.parse(text) } catch { /* the fragment arms answer HTML */ }
    return { status: r.status, body: j, text }
  }, { method, p, body })
  const outboxStatus = () => page.evaluate(() => window.go.desktop.API.OutboxStatus())
  const evalRetry = async (fn, tries) => {
    for (let i = 0; i < (tries || 5); i++) {
      try { return await fn() } catch (e) {
        if (/Execution context was destroyed|Target closed/.test(String(e))) { await settle(400); continue }
        throw e
      }
    }
    throw new Error('evalRetry: context never settled')
  }
  const bodyText = (sel) => evalRetry(() => page.evaluate((sel) => { const el = document.querySelector(sel); return el ? el.textContent : null }, sel))

  // ------------------------------------------------ 1. the unauthed boot + login
  const firstResp = await page.goto(BASE + '/tasks', { waitUntil: 'load' })
  console.log('  [diag] /tasks first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  try {
    await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  } catch (e) {
    const dump = await page.evaluate(() => ({
      title: document.title,
      hasGate: !!document.getElementById('login-gate'),
      gateHidden: document.getElementById('login-gate') ? document.getElementById('login-gate').className : null,
      authed: document.documentElement.getAttribute('data-desktop-authed'),
      bodyStart: (document.body.textContent || '').slice(0, 200),
      headStart: (document.head.innerHTML || '').slice(0, 400),
    }))
    console.log('  [diag] gate wait failed: ' + JSON.stringify(dump, null, 2))
    throw e
  }
  check('the unauth /tasks boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    tasksBody: !!document.getElementById('tasks-body'),
    backLink: !document.getElementById('tsk-back-board'),  // M41/F20: the back row is RETIRED
    htmxTag: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
  }))
  check('the served document is the island\'s tasks page (Lane A — the shell + the back link + the htmx tag in ONE doc)',
    docShape.gate && docShape.tasksBody && docShape.backLink && docShape.htmxTag, JSON.stringify(docShape))
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload

  // ------------------------------------------------ 2. THE LIST RENDERS ONLINE
  await page.goto(BASE + '/tasks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the tasks page (the gate never shows)', true)
  const hasHtmx = await page.evaluate(() => !!window.htmx)
  check('the page keeps the web\'s own htmx (the fragment\'s transport — the S24-family keep)', hasHtmx)
  const plannedShown = await until(async () => {
    const t = await bodyText('#tasks-body')
    return !!t && (t.includes('LN task A') || t.includes('LN task B') || t.includes('planned'))
  }, 15000)
  check('the ov fragment renders online through the page\'s own htmx (the planned heading + the fixture rows)', plannedShown)
  const headShape = await until(async () => {
    const ok = await page.evaluate(() => ({
      section: !!document.querySelector('#tasks-body .ovt[data-ovt-status="planned"]'),
      count: !!document.querySelector('#tasks-body .ov-box-n'),
      chips: document.querySelectorAll('#tasks-body .ovt-switch-chip').length,
      rows: document.querySelectorAll('#tasks-body .ovt-list a.ov-item').length,
      hueDot: !!document.querySelector('#tasks-body .ov-proj-dot'),
    }))
    return ok.chips === 4 && ok.rows > 0 ? ok : null
  }, 12000)
  check('the section carries the status attribute + the count badge + all FOUR switcher chips + the rows with hue dots',
    !!headShape, headShape ? JSON.stringify(headShape) : 'shape never settled')
  await page.screenshot({ path: path.join(OUT, '01-tasks-online-en.png') })

  // ------------------------------------------------ 3. THE ?status= DEEP-LINK
  await page.goto(BASE + '/tasks?status=bug', { waitUntil: 'load' })
  const bugShown = await until(async () => {
    const t = await bodyText('#tasks-body')
    return !!t && t.includes('LN M6 bug task')
  }, 15000)
  check('the ?status=bug deep-link renders the seeded bug row (the page\'s own inline allowlist script)', bugShown)
  await page.goto(BASE + '/tasks?status=idea', { waitUntil: 'load' })
  const ideaEmpty = await until(async () => {
    const t = await bodyText('#tasks-body')
    return !!t && t.includes('Nothing here')
  }, 15000)
  check('the ?status=idea arm renders the honest EMPTY state (never a fake, never an error)', ideaEmpty)
  // The inline script's own guard: an unknown status stays on the default.
  await page.goto(BASE + '/tasks?status=bogus', { waitUntil: 'load' })
  const bogusDefault = await until(async () => {
    const s = await page.evaluate(() => { const el = document.querySelector('#tasks-body .ovt'); return el ? el.getAttribute('data-ovt-status') : null })
    return s === 'planned'
  }, 15000)
  check('the ?status=bogus arm falls back to the default (planned) — the page\'s allowlist guard', bogusDefault)

  // ------------------------------------------------ 4. THE SHELF RENDERS ONLINE
  await page.goto(BASE + '/archive', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const arcShape = await until(async () => {
    const ok = await page.evaluate(() => ({
      row: !!document.querySelector('#archive-list article.arc-row[data-project-id]'),
      badge: !!document.querySelector('#archive-list .badge'),
      chip: !!document.querySelector('#archive-list .pd-tag-chip'),
      restore: !!document.querySelector('#archive-list button[hx-post$="/unarchive?shelf=1"]'),
      backLink: !document.getElementById('arc-back-board'),  // M41/F20: the back row is RETIRED
      total: !!document.querySelector('#archive-list ~ .arc-total, #archive-list .arc-total') || (document.querySelector('#archive-list') || { parentElement: { querySelector: () => null } }).parentElement.querySelector('.arc-total'),
    }))
    return ok.row && ok.restore && ok.badge ? ok : null
  }, 15000)
  check('the shelf fragment renders online through the page\'s own htmx (the parked row + the stage badge + the tag chip + the Restore button)',
    !!arcShape, arcShape ? JSON.stringify(arcShape) : 'the shelf never settled')
  await page.screenshot({ path: path.join(OUT, '02-archive-online-en.png') })

  // ------------------------------------------------ 5. THE OFFLINE RELOAD
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)

  await page.goto(BASE + '/tasks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the tasks page boots with the server DEAD (the island\'s doc lane)', true)
  const offRows = await until(async () => {
    const n = await page.evaluate(() => document.querySelectorAll('#tasks-body .ovt-list a.ov-item').length)
    return n > 0 ? n : 0
  }, 12000)
  check('the ov fragment answers from the MIRROR offline (Lane B — the rows render with the server dead)', offRows > 0, 'rows=' + offRows)
  const offChips = await page.evaluate(() => document.querySelectorAll('#tasks-body .ovt-switch-chip').length)
  check('the offline switcher still renders all four chips (the mirror owns the whole fragment)', offChips === 4, 'chips=' + offChips)
  await page.screenshot({ path: path.join(OUT, '03-tasks-offline-en.png') })

  await page.goto(BASE + '/archive', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the archive page boots with the server DEAD (the island\'s doc lane)', true)
  const offShelf = await until(async () => {
    const ok = await page.evaluate(() => ({
      row: !!document.querySelector('#archive-list article.arc-row[data-project-id]'),
      restore: !!document.querySelector('#archive-list button[hx-post$="/unarchive?shelf=1"]'),
    }))
    return ok.row && ok.restore ? ok : null
  }, 12000)
  check('the shelf fragment answers from the MIRROR offline (Lane B — the parked row + the Restore button render with the server dead)', !!offShelf)
  await page.screenshot({ path: path.join(OUT, '04-archive-offline-en.png') })

  // ------------------------------------------------ 6. THE WRITE OFFLINE
  // The Restore button: the page's own htmx POST → the router → Lane B →
  // S17's owned write + this round's shelf re-render (the row leaves in place).
  const parkedID = await page.evaluate(() => { const el = document.querySelector('#archive-list article.arc-row[data-project-id]'); return el ? el.getAttribute('data-project-id') : null })
  check('the parked row\'s id is readable from the DOM (the write arm\'s subject)', !!parkedID, parkedID || 'none')
  let ob0 = null
  try { ob0 = await outboxStatus() } catch {}
  const before = (ob0 && ob0.waiting) || 0
  await page.click('#archive-list button[hx-post$="/unarchive?shelf=1"]')
  const goneRow = await until(async () => {
    const still = await page.evaluate((id) => !!document.querySelector('#archive-list article.arc-row[data-project-id="' + id + '"]'), parkedID)
    return !still
  }, 12000)
  check('THE OFFLINE WRITE: the Restore click removes the row IN PLACE (the shelf re-render arm)', goneRow)
  const ob1 = await outboxStatus()
  check('the outbox counts the unarchive op (the real OutboxStatus binding)', ob1 && ob1.waiting === before + 1, JSON.stringify(ob1))
  await page.screenshot({ path: path.join(OUT, '05-archive-restored-offline.png') })

  // ------------------------------------------------ 7. THE RECONNECT ROUND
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
  const afterShelf = await page.evaluate(() => { const el = document.querySelector('#archive-list'); return el ? el.textContent : null })
  check('the shelf\'s truth survives the round (the restored row stays gone)', !!afterShelf && !afterShelf.includes('m6 probe parked'), (afterShelf || '').slice(0, 80))

  // ------------------------------------------------ 8. THE FA PASS (offline)
  await ctl('/kill')
  await settle(500)
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!fa, JSON.stringify(fa))
  await page.goto(BASE + '/tasks', { waitUntil: 'load' })
  // THE M5 OVERRIDE LAW (RECON §36.3-36.4): the OFFLINE flip applies NOW to
  // the STAMP (lang/dir on the served doc) + the client-side i18n surfaces
  // (the data-i18n elements); the FRAGMENT words follow the me cache's own
  // language until a round refreshes it — the recorded standing behavior the
  // S18 M5 phase pinned. The arms assert the stamp + the client words.
  const faShape = await until(async () => {
    const ok = await page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      // M41/F20: the back row is retired — the page's OWN skip-link surface
      // (a11y.skipToMain: EN 'Skip to content' / FA «پرش به محتوا») is the
      // client-i18n witness now: it rides EVERY page's chrome, is never
      // removed by a load (the loading row vanishes once data lands), and
      // the page carries no FAB.
      skipText: (document.querySelector('.skip-link[data-i18n="a11y.skipToMain"]') || { textContent: '' }).textContent.trim(),
    }))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.skipText && !ok.skipText.includes('Skip') ? ok : null
  }, 15000)
  check('the FA tasks page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the page\'s own skip-link surface (the M5 override law, offline)', !!faShape, faShape ? JSON.stringify(faShape) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '06-tasks-offline-fa.png') })
  await page.goto(BASE + '/archive', { waitUntil: 'load' })
  const faShelf = await until(async () => {
    const ok = await page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('#main h1') || { textContent: '' }).textContent.trim(),
    }))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1.includes('بایگانی') ? ok : null
  }, 15000)
  check('the FA archive page: the stamp flips + the client i18n translates the page\'s own h1 (pages.archive)', !!faShelf, faShelf ? JSON.stringify({ dir: faShelf.dir, h1: faShelf.h1 }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '07-archive-offline-fa.png') })

  // ------------------------------------------------ 9. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme flips to claude-dark', !!dark, JSON.stringify(dark))
  await settle(800)
  await page.goto(BASE + '/archive', { waitUntil: 'load' })
  const darkOK = await until(async () => {
    const t = await page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.documentElement.className)
    return String(t).includes('claude-dark')
  }, 10000)
  check('the dark render lands on the archive page (the serve-time stamp)', darkOK)
  await page.screenshot({ path: path.join(OUT, '08-archive-dark.png') })

  // ------------------------------------------------ 10. THE ZERO-ERROR CLOSE
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))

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
    console.error('[probe-tier1] FAILED: ' + failures.length + ' checks: ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe-tier1] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => { console.error(e); process.exit(1) })
