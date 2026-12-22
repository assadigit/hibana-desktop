#!/usr/bin/env node
// ============================================================================
// probe-tier2.mjs — the M7 CALENDAR TIER PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (offline-1to1 Phase 3 Tier 2, spec §3.3 + PARITY rows 15/
// 194/219's offline test names) — the calendar page through the REAL chain
// (the m7 harness: the real localnode at SYNC_REF, the real mirror/engine/
// bridge/registry/router, the /wails blobs + event relay, the control
// route's /kill + /revive arms):
//
//   1. THE PAGE IS SERVED: /calendar.html returns the island's document
//      (Lane A) — the doc-lane markers + the login gate + the OWN
//      controller tag (NO htmx: the page's transport is fetch).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE GRID RENDERS ONLINE through the page's OWN controller: the
//      month cells + the seeded dated items' dots (the project + the
//      to-do + the sticky + the day note — the three mirrored families).
//   4. THE DAY PANEL + THE ?date= DEEP-LINK: the cell click opens the
//      detail panel with the items' own words; the deep link boots onto
//      the day.
//   5. THE OFFLINE RELOAD (the server DEAD): the page boots from the
//      island AND renders the REAL month data from the MIRROR (Lane B —
//      this round's own lane) — with ZERO page errors.
//   6. THE WRITE OFFLINE through the page's own transport: the day-note
//      composer (POST /api/notes — S22's owned write) — the note saves,
//      the dot renders after the page's own dayRefresh, the outbox counts
//      the op through the real OutboxStatus binding.
//   7. THE ICS EXPORT OFFLINE: the feed answers from the MIRROR through
//      the page's own origin (Lane B) — the VCALENDAR shape + the
//      canonical-origin UIDs + the event count.
//   8. THE RECONNECT ROUND: the real SyncNow ships the queue; the outbox
//      reaches zero; the note survives the pull.
//   9. THE FA PASS: the real SetLanguage → dir=rtl + the FA words on the
//      page, offline (the STAMP + the client-i18n surfaces — the §36.3
//      law; the me-cache language rides its own round).
//  10. THE DARK PASS: the real SetTheme → the claude-dark render.
//  11. ZERO page errors through the whole story + the end-of-run revive
//      (§37.5 — never leave the localnode dead).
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
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-tier2' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['calendar.html', 'js/calendar-page.js', 'js/jalali-holidays.js', 'vendor/jalaali.min.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-tier2'
const DAY_A = process.env.HIBANA_PROBE_DAY_A
const DAY_B = process.env.HIBANA_PROBE_DAY_B
const DAY_C = process.env.HIBANA_PROBE_DAY_C
if (!BASE || !CONTROL || !STATE_FILE || !DAY_A || !DAY_B || !DAY_C) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE/HIBANA_PROBE_DAY_A/B/C must be set (the m7 harness)')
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
  const cellInfo = (day) => evalRetry(() => page.evaluate((d) => {
    const cell = document.querySelector('.cal-cell[data-date="' + d + '"]')
    if (!cell) return null
    return {
      hasItems: cell.classList.contains('has-items'),
      dots: cell.querySelectorAll('.cal-dot').length,
      project: !!cell.querySelector('.cal-dot-project'),
      sadhana: !!cell.querySelector('.cal-dot-sadhana'),
      sticky: !!cell.querySelector('.cal-dot-sticky'),
      note: !!cell.querySelector('.cal-dot-note'),
    }
  }, day))
  // ensureDayVisible: the seeded days are +10/+11/+12 days out — when today
  // sits late in the month they land in the NEXT month, so the CURRENT
  // month's grid carries no cell for them. Walk #cal-next (up to 2 flips —
  // a +12-day horizon crosses at most one boundary, the second click is the
  // belt) until the cell exists. THE DATE-WINDOW BELT (the 2026-12-20 CI
  // find, reproduced locally the same day): when the +12-day horizon crosses
  // the boundary, DAY_C's own ensureDayVisible leaves the view on the NEXT
  // month, and a later call for a day still sitting in the CURRENT month
  // walks #cal-next AWAY from it (Dec -> Jan -> Feb) — the one-way walk can
  // never come back, the click after the helper then times out on a cell
  // the grid no longer shows. The walk home: #cal-prev, up to 3 flips — the
  // helper's own failed forward walk lands the view at most +2 months past
  // entry, and entry is at most +1 past the target's month (the seeded days
  // are +10/+11/+12 of ONE horizon), so three clicks always return; the
  // has() check after each flip stops the walk on the exact month the cell
  // lives in.
  const ensureDayVisible = async (day) => {
    const has = () => evalRetry(() => page.evaluate((d) => !!document.querySelector('.cal-cell[data-date="' + d + '"]'), day))
    if (await has()) return true
    for (let flips = 0; flips < 2; flips++) {
      await page.click('#cal-next')
      if (await until(has, 8000)) return true
    }
    for (let flips = 0; flips < 3; flips++) {
      await page.click('#cal-prev')
      if (await until(has, 8000)) return true
    }
    return false
  }

  // ------------------------------------------------ 1. the unauthed boot + login
  const firstResp = await page.goto(BASE + '/calendar.html', { waitUntil: 'load' })
  console.log('  [diag] /calendar.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  try {
    await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  } catch (e) {
    const dump = await page.evaluate(() => ({
      title: document.title,
      hasGate: !!document.getElementById('login-gate'),
      authed: document.documentElement.getAttribute('data-desktop-authed'),
      bodyStart: (document.body.textContent || '').slice(0, 200),
    }))
    console.log('  [diag] gate wait failed: ' + JSON.stringify(dump, null, 2))
    throw e
  }
  check('the unauth /calendar.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('cal-back-board'),  // M41/F20: the back row is RETIRED
    controller: !!document.querySelector('script[src^="/js/calendar-page.js"]'),
    holidays: !!document.querySelector('script[src^="/js/jalali-holidays.js"]'),
    noHtmx: !document.querySelector('script[src="/vendor/htmx.min.js"]'),
    grid: !!document.getElementById('cal-grid'),
  }))
  check('the served document is the island\'s calendar page (Lane A — the shell + the OWN controller + NO htmx in ONE doc; the back row retired per M41/F20)',
    docShape.gate && docShape.backLink && docShape.controller && docShape.holidays && docShape.noHtmx && docShape.grid, JSON.stringify(docShape))
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload

  // ------------------------------------------------ 2. THE GRID RENDERS ONLINE
  await page.goto(BASE + '/calendar.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the calendar page (the gate never shows)', true)
  const cells = await until(async () => {
    const n = await page.evaluate(() => document.querySelectorAll('#cal-grid .cal-cell[data-date]').length)
    return n > 0 ? n : 0
  }, 15000)
  check('the month grid renders online through the page\'s own controller (the cells paint)', cells > 0, 'cells=' + cells)
  const title = await page.evaluate(() => (document.getElementById('cal-title') || { textContent: '' }).textContent.trim())
  check('the month title paints (the heading IS the month)', !!title, title)
  await ensureDayVisible(DAY_A)
  const a = await cellInfo(DAY_A)
  check('the seeded PROJECT + DAY-NOTE dots render on their day (the projects + quick_notes families)', !!a && a.hasItems && a.project && a.note, JSON.stringify(a))
  await ensureDayVisible(DAY_B)
  const b = await cellInfo(DAY_B)
  check('the seeded TO-DO dot renders on its day (the sadhana family)', !!b && b.sadhana, JSON.stringify(b))
  await ensureDayVisible(DAY_C)
  const c = await cellInfo(DAY_C)
  check('the seeded STICKY dot renders on its day (the colored chip)', !!c && c.sticky, JSON.stringify(c))
  await page.screenshot({ path: path.join(OUT, '01-calendar-online-en.png') })

  // ------------------------------------------------ 3. THE DAY PANEL + DEEP-LINK
  await ensureDayVisible(DAY_B)
  await page.click('.cal-cell[data-date="' + DAY_B + '"]')
  const panel = await until(async () => {
    const ok = await page.evaluate(() => ({
      visible: !document.getElementById('cal-day-detail').hidden,
      text: (document.getElementById('cal-day-list') || { textContent: '' }).textContent,
    }))
    return ok.visible && ok.text.includes('LN M7 probe dated todo') ? ok : null
  }, 10000)
  check('the day panel opens on the cell click with the seeded to-do\'s own words', !!panel, panel ? String(panel.text).slice(0, 60) : 'never settled')
  await page.goto(BASE + '/calendar.html?date=' + DAY_C, { waitUntil: 'load' })
  await ensureDayVisible(DAY_C)
  const deep = await until(async () => {
    const ok = await page.evaluate(() => ({
      visible: !document.getElementById('cal-day-detail').hidden,
      text: (document.getElementById('cal-day-list') || { textContent: '' }).textContent,
      selected: !!document.querySelector('.cal-cell.selected[data-date]'),
    }))
    return ok.visible && ok.text.includes('LN M7 probe sticky') ? ok : null
  }, 12000)
  check('the ?date= deep-link boots onto the pinned day (the notebook chip\'s contract)', !!deep)

  // ------------------------------------------------ 4. THE OFFLINE RELOAD
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/calendar.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the calendar page boots with the server DEAD (the island\'s doc lane)', true)
  const offCells = await until(async () => {
    const n = await page.evaluate(() => document.querySelectorAll('#cal-grid .cal-cell[data-date]').length)
    return n > 0 ? n : 0
  }, 15000)
  check('the month grid answers from the MIRROR offline (Lane B — the cells render with the server dead)', offCells > 0, 'cells=' + offCells)
  await ensureDayVisible(DAY_A)
  const offA = await cellInfo(DAY_A)
  await ensureDayVisible(DAY_C)
  const offC = await cellInfo(DAY_C)
  check('the offline dots survive (the project + note on day A, the sticky on day C — the mirror owns the whole month)', !!offA && offA.project && offA.note && !!offC && offC.sticky,
    JSON.stringify({ a: offA, c: offC }))
  await page.screenshot({ path: path.join(OUT, '02-calendar-offline-en.png') })

  // ------------------------------------------------ 5. THE WRITE OFFLINE
  // The day-note composer: the page's own fetch POST /api/notes (S22's
  // owned write through the router) + the page's own dayRefresh re-read.
  await ensureDayVisible(DAY_A)
  await page.click('.cal-cell[data-date="' + DAY_A + '"]')
  await until(async () => !(await page.evaluate(() => document.getElementById('cal-day-detail').hidden)), 8000)
  let ob0 = null
  try { ob0 = await outboxStatus() } catch {}
  const before = (ob0 && ob0.waiting) || 0
  await page.click('#cal-add-note')
  await page.fill('#cal-note-text', 'm7 probe offline note')
  await page.click('#cal-note-form button[type="submit"]')
  const wrote = await until(async () => {
    const ok = await page.evaluate(() => ({
      err: !document.getElementById('cal-add-error').hidden,
      panel: (document.getElementById('cal-day-list') || { textContent: '' }).textContent,
    }))
    return ok.panel.includes('m7 probe offline note') ? ok : (ok.err ? { failed: true, err: ok.err } : null)
  }, 12000)
  check('THE OFFLINE WRITE: the day-note composer saves through the page\'s own fetch (S22\'s owned write) + the panel re-renders', !!wrote && !wrote.failed, wrote ? JSON.stringify(wrote).slice(0, 120) : 'never settled')
  let newNoteDots = 0
  const newNoteCell = await until(async () => {
    const n = await page.evaluate((d) => {
      const cell = document.querySelector('.cal-cell[data-date="' + d + '"]')
      return cell ? cell.querySelectorAll('.cal-dot').length : 0
    }, DAY_A)
    if (n >= 3) newNoteDots = n
    return n >= 3
  }, 12000)
  check('the new note\'s dot renders in the grid (the page\'s own dayRefresh read the mirror)', newNoteCell && newNoteDots >= 3, 'dots=' + newNoteDots)
  const ob1 = await outboxStatus()
  check('the outbox counts the note op (the real OutboxStatus binding)', ob1 && ob1.waiting === before + 1, JSON.stringify(ob1))
  await page.screenshot({ path: path.join(OUT, '03-calendar-write-offline.png') })

  // ------------------------------------------------ 6. THE ICS EXPORT OFFLINE
  const ics = await page.evaluate(async () => {
    const r = await fetch('/api/export/calendar.ics')
    const text = await r.text()
    return { status: r.status, events: r.headers.get('x-hibana-events'), text: text.slice(0, 400) }
  })
  check('THE ICS EXPORT OFFLINE: the feed answers from the MIRROR through the page\'s own origin (Lane B)',
    ics.status === 200 && ics.text.includes('BEGIN:VCALENDAR') && Number(ics.events) > 0,
    JSON.stringify({ status: ics.status, events: ics.events }))
  const icsBody = await page.evaluate(async () => (await (await fetch('/api/export/calendar.ics')).text()))
  check('the offline feed carries the seeded families (the VEVENTs + the canonical-origin UIDs)',
    icsBody.includes('BEGIN:VEVENT') && icsBody.includes('@hibana.ir') && icsBody.includes('LN M7 probe dated project'), 'vevents=' + (icsBody.match(/BEGIN:VEVENT/g) || []).length)
  await page.screenshot({ path: path.join(OUT, '04-calendar-ics-offline.png') })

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
  await page.goto(BASE + '/calendar.html?date=' + DAY_A, { waitUntil: 'load' })
  const survived = await until(async () => {
    const t = await page.evaluate(() => (document.getElementById('cal-day-list') || { textContent: '' }).textContent)
    return t.includes('m7 probe offline note') ? t : null
  }, 15000)
  check('the offline note survives the round (the drained truth re-reads)', !!survived)

  // ------------------------------------------------ 8. THE FA PASS (offline)
  await ctl('/kill')
  await settle(500)
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage flips to FA', !!fa, JSON.stringify(fa))
  await page.goto(BASE + '/calendar.html', { waitUntil: 'load' })
  // THE M5 OVERRIDE LAW (RECON §36.3-36.4): the OFFLINE flip applies NOW to
  // the STAMP + the client-i18n surfaces (the data-i18n elements); the
  // FRAGMENT words follow the me cache's own language until a round
  // refreshes it. The arms assert the stamp + the client words.
  const faShape = await until(async () => {
    const ok = await page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      // M41/F20: the back row is retired — the TODAY button's own
      // data-i18n surface (calendar.today: EN 'Today' / FA «امروز») is the
      // client-i18n witness now.
      today: (document.getElementById('cal-today') || { textContent: '' }).textContent.trim(),
    }))
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.today && !ok.today.includes('Today') ? ok : null
  }, 15000)
  check('the FA calendar page: the STAMP flips (dir=rtl + lang=fa) + the client i18n translates the TODAY button (the M5 override law, offline)',
    !!faShape, faShape ? JSON.stringify({ dir: faShape.dir, today: faShape.today }) : 'never settled')
  await page.screenshot({ path: path.join(OUT, '05-calendar-offline-fa.png') })

  // ------------------------------------------------ 9. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme flips to claude-dark', !!dark, JSON.stringify(dark))
  await settle(800)
  await page.goto(BASE + '/calendar.html', { waitUntil: 'load' })
  const darkOK = await until(async () => {
    const t = await page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.documentElement.className)
    return String(t).includes('claude-dark')
  }, 10000)
  check('the dark render lands on the calendar page (the serve-time stamp)', darkOK)
  await page.screenshot({ path: path.join(OUT, '06-calendar-dark.png') })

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
    console.error('[probe-tier2] FAILED: ' + failures.length + ' checks: ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe-tier2] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => { console.error(e); process.exit(1) })
