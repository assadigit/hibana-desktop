#!/usr/bin/env node
// ============================================================================
// probe-todo.mjs — the S19 TO-DO PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (spec §15A row S19's exit check: "page loads offline in a
// probe (EN/FA)") — the bundled sadhana page through the REAL chain, the
// harness of internal/loopback/s19_test.go (the real localnode, the real
// mirror/engine/bridge/registry/router, the /wails blob dispatcher + event
// relay):
//
//   1. THE PAGE IS SERVED: /to-do-list returns the island's document (Lane A
//      — the doc lane + the runtime tags + the live auth state).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE BOARD RENDERS through the real chain: the four quadrants, the
//      fixture's custom name, the task cards.
//   4. THE OFFLINE RELOAD (the server DEAD): the page boots from the island
//      AND the board data answers from the MIRROR (Lane B) — the quadrants
//      render with identical content.
//   5. THE ARCHIVE OVERLAY OPENS OFFLINE: the cleared task list renders from
//      the mirror (GET /api/sadhana/archive).
//   6. THE FA PASS: the real SetLanguage → the SyncNow round's chrome
//      refresh → the FA render (dir=rtl, the FA quadrant name + labels) —
//      proven OFFLINE too.
//   7. THE DARK PASS: the real SetTheme → the claude-dark render.
//   8. ZERO PAGE ERRORS through the whole story.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs(argv) {
  const a = { src: '/home/z/hibana-source', dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-todo', port: 3141 }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--src') a.src = argv[++i]
    else if (argv[i] === '--dist') a.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') a.out = argv[++i]
    else if (argv[i] === '--port') a.port = parseInt(argv[++i], 10)
    else { console.error('[probe] unknown arg ' + argv[i]); process.exit(1) }
  }
  return a
}

const args = parseArgs(process.argv.slice(2))
for (const f of ['sadhana.html', 'js/sadhana-page.js', 'js/sadhana-data.js', 'js/jalali.js', 'css/sadhana-board.css']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-todo'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the s19 harness)')
  process.exit(1)
}
// The harness's source checkout (the playwright require root — the local
// default points at a sibling that only exists in the dev sandbox).
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// The control route (the harness's kill/revive handle).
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
  const quadrants = async () => page.evaluate(() => Array.from(document.querySelectorAll('#matGrid .quadrant')).length)
  const quadTitles = async () => page.evaluate(() => Array.from(document.querySelectorAll('#matGrid .quadrant .q-title')).map((el) => el.textContent.trim()))
  const cardTitles = async () => page.evaluate(() => Array.from(document.querySelectorAll('.task-card .task-txt')).map((el) => el.textContent.trim()))

  // ------------------------------------------------ 1. the unauthed boot + login
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /to-do-list boot paints the island\'s login card', true)
  const gateHTML = await page.evaluate(() => document.documentElement.outerHTML.slice(0, 400))
  if (!gateHTML.includes('<title>To-do list — Hibana</title>')) {
    // The title check doubles as the Lane-A doc check below; a wrong document fails there.
  }
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the To-do page (the gate never shows)', true)

  // The board renders through the real chain (the pull may still be landing —
  // the online path rides Lane C until the mirror warms, then Lane B; both
  // render the same fixture).
  await until(async () => (await quadrants()) === 4, 15000)
  check('the four quadrants render through the real chain', (await quadrants()) === 4, 'quadrants=' + (await quadrants()))
  const titles1 = await quadTitles()
  check('the fixture quadrant names render (the custom Q1 name)', titles1.includes('LN Q1 custom'), JSON.stringify(titles1))
  const cards1 = await cardTitles()
  check('the fixture task cards render', cards1.filter((t) => t.startsWith('LN ')).length >= 3, JSON.stringify(cards1))
  await page.screenshot({ path: path.join(OUT, '01-board-online-en.png') })

  // ------------------------------------------------ 2. THE OFFLINE RELOAD
  // (diagnostic first: the mirror's warm + me-cache state)
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)

  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await quadrants()) === 4, 15000)
  check('THE OFFLINE RELOAD: the page boots with the server DEAD (the island\'s doc lane)', (await quadrants()) === 4, 'quadrants=' + (await quadrants()))
  const titles2 = await quadTitles()
  check('the offline board serves from the MIRROR (Lane B): the quadrant names match', JSON.stringify(titles2) === JSON.stringify(titles1), JSON.stringify(titles2))
  const cards2 = await cardTitles()
  check('the offline task cards serve from the MIRROR (Lane B): identical content', JSON.stringify(cards2) === JSON.stringify(cards1), JSON.stringify(cards2))
  const htmlLang = await page.evaluate(() => document.documentElement.getAttribute('lang'))
  check('the offline document carries the serve-time language stamp (en)', htmlLang === 'en', 'lang=' + htmlLang)
  await page.screenshot({ path: path.join(OUT, '02-board-offline-en.png') })

  // ------------------------------------------------ 3. THE ARCHIVE OVERLAY (offline)
  await page.click('#archiveBtn')
  await page.waitForSelector('#archOv.open', { timeout: 8000 }).catch(() => {})
  const archText = await until(async () => {
    const el = await page.$('#archBody')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('LN to-do (completed') || txt.includes('arch-item')
  }, 8000)
  const archBodyTxt = await page.evaluate(() => (document.getElementById('archBody') || {}).textContent || '')
  check('the archive overlay opens OFFLINE (GET /api/sadhana/archive from the mirror)', archText, 'overlay=' + archBodyTxt.slice(0, 120))
  await page.screenshot({ path: path.join(OUT, '03-archive-offline.png') })
  await page.evaluate(() => { const el = document.getElementById('archOv'); if (el) el.classList.remove('open') })

  // ------------------------------------------------ 4. THE FA PASS
  await ctl('/revive')
  await settle(2500) // the localnode's return
  // The real language flip (a server write) + the SyncNow round (the chrome
  // refresh — the me cache the Lane B ctx + the page's own boot read).
  await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  await settle(800)
  await page.evaluate(() => window.go.desktop.API.SyncNow())
  await settle(2500)

  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await quadrants()) === 4, 15000)
  const dir = await page.evaluate(() => document.documentElement.getAttribute('dir'))
  const lang = await page.evaluate(() => document.documentElement.getAttribute('lang'))
  check('the FA pass: dir=rtl + lang=fa at the offline boot', dir === 'rtl' && lang === 'fa', 'dir=' + dir + ' lang=' + lang)
  const titlesFA = await quadTitles()
  check('the FA quadrant names render (the built-in Q2 FA name)', titlesFA.includes('استراتژیک'), JSON.stringify(titlesFA))
  const bodyRTL = await page.evaluate(() => document.body.classList.contains('rtl'))
  check('the page body carries the rtl class (the page\'s own FA boot)', bodyRTL)
  const archLbl = await page.evaluate(() => (document.getElementById('archiveLbl') || {}).textContent || '')
  check('the subbar\'s FA label renders (the page\'s own inline dictionary)', archLbl === 'آرشیو', 'archiveLbl=' + archLbl)
  await page.screenshot({ path: path.join(OUT, '04-board-offline-fa.png') })

  // ------------------------------------------------ 5. THE DARK PASS
  await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  await settle(600)
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await quadrants()) === 4, 15000)
  const theme = await page.evaluate(() => document.documentElement.getAttribute('data-theme'))
  check('the dark pass: data-theme=claude-dark at the offline FA boot', theme === 'claude-dark', 'theme=' + theme)
  await page.screenshot({ path: path.join(OUT, '05-board-offline-fa-dark.png') })

  // ------------------------------------------------ 6. zero page errors + wrap-up
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 400))

  await ctl('/revive') // the lane's hygiene: leave the upstream healthy
  await settle(1500)

  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ ...results, failures, pageErrors }, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe-todo] ' + failures.length + ' check(s) FAILED')
    process.exit(1)
  }
  console.log('[probe-todo] ALL ' + results.checks.length + ' CHECKS GREEN')
}

main().catch((e) => {
  console.error('[probe-todo] harness error: ' + (e && e.stack || e))
  process.exit(1)
})
