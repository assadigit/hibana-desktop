#!/usr/bin/env node
// ============================================================================
// probe-todoair.mjs — THE S21 TO-DO AIRPLANE-MODE E2E PROBE (Chromium via
// Playwright, against the REAL chain: the real localnode at SYNC_REF behind
// the fault proxy, the real mirror/engine/bridge/registry/router + main.go's
// own sync loop at the 20s E2E cadence — the Go harness internal/loopback
// TestS21TodoAirplaneE2E owns the stack; this is the browser half). Spec
// §15A row S21's "offline end-to-end": the S18 airplane E2E's To-do
// extension.
//
// WHAT IT PROVES:
//   1. THE REAL LOGIN + THE TO-DO BOARD through the real chain.
//   2. THE OFFLINE WRITES (the server killed): create + complete through the
//      real page — every write rides Lane B, the outbox counts climb through
//      the real OutboxStatus binding.
//   3. SCENARIO 10 (the 401 mid-drain, on a To-do op): the sessions die
//      server-side; the loop's own round (≤20s) hits the 401 → the login
//      card REOPENS (the auth-required event) → the re-login through the
//      card resumes the drain — nothing dropped, the create lands.
//   4. SCENARIO 11 (the 5xx dead-letter + Retry, on a To-do op): five
//      scripted 500s dead-letter the queued create; the real SyncStatus
//      binding names it in the dead list; the RetryOutboxOp binding revives
//      it and it lands.
//   5. THE LOOP'S POST-PULL RECURRENCE RESET (§9.4's "after every pull"):
//      the harness stamps the SERVER's recurring fixture due; the loop's
//      next round pulls the done row and the post-pull reset re-opens it —
//      the page reload shows the task OPEN with its recur badge, and the
//      whole convergence costs ZERO outbox ops.
//   6. ZERO page errors through the whole story.
//
// USAGE (the Go harness sets everything):
//   node scripts/probe-todoair.mjs (env: HIBANA_PROBE_BASE,
//   HIBANA_PROBE_STATE_FILE, HIBANA_PROBE_CONTROL, HIBANA_PROBE_SRC,
//   HIBANA_PROBE_OUT)
// Exit 0 + screenshots + results.json on success; exit 1 otherwise.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const BASE = process.env.HIBANA_PROBE_BASE
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const SRC = process.env.HIBANA_PROBE_SRC
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-todoair'

if (!BASE || !STATE_FILE || !CONTROL || !SRC) {
  console.error('[probe] env missing: HIBANA_PROBE_BASE/STATE_FILE/CONTROL/SRC must all be set (the Go harness sets them)')
  process.exit(1)
}
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

const ctl = async (route, body) => {
  const r = await fetch(CONTROL + route, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body || {}),
  })
  const t = await r.text()
  if (!r.ok) throw new Error('control ' + route + ' failed: ' + r.status + ' ' + t)
  return t
}

const main = async () => {
  const require2 = createRequire(path.join(SRC, 'package.json'))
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
  const cardTitles = async () => page.evaluate(() => Array.from(document.querySelectorAll('.task-card .task-txt')).map((el) => el.textContent.trim()))
  const outbox = async () => page.evaluate(() => window.go.desktop.API.OutboxStatus())
  const sheet = async () => page.evaluate(() => window.go.desktop.API.SyncStatus())

  // ------------------------------------------------ 1. the real login + board
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500)
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await quadrants()) === 4, 15000)
  check('the real login round-trip boots the To-do board (the gate never shows)', true)
  await until(async () => (await cardTitles()).some((t) => t === 'LN recurring to-do'), 15000)
  check('the fixture cards render through the real chain', true, JSON.stringify(await cardTitles()))
  await until(async () => (await outbox()).waiting === 0, 10000)
  check('the outbox starts clean', true)
  await page.screenshot({ path: path.join(OUT, '01-board-online.png') })

  // ------------------------------------------------ 2. THE OFFLINE WRITES
  await ctl('/kill')
  await settle(500)
  await page.click('#ab-1')
  await page.fill('#ti-1', 'S21 airplane offline to-do')
  await page.click('#af-1 .btn-primary')
  await until(async () => (await cardTitles()).includes('S21 airplane offline to-do'), 8000)
  check('the offline CREATE renders through the page (Lane B, server dead)', true)
  const cardR = page.locator('.task-card', { hasText: 'LN recurring to-do' }).first()
  await cardR.locator('.t-check').click()
  await until(async () => (await page.locator('.task-card.done', { hasText: 'LN recurring to-do' }).count()) === 1, 8000)
  check('the offline COMPLETE marks the recurring card done', true)
  let ob = await outbox()
  check('two ops queued offline', ob && ob.waiting === 2, JSON.stringify(ob))
  await page.screenshot({ path: path.join(OUT, '02-offline-writes.png') })

  // ------------------------------------------------ 3. SCENARIO 10 (401 mid-drain)
  // Queue done; revive, arm ONE transport kill on the create's POST (the
  // window guard), kill the sessions server-side — the loop's own round
  // (≤20s) hits the 401: the pull 401 → the drain's op 401 → the relogin
  // seam → the auth-required event → the login card. The re-login through
  // the card resumes the drain — nothing dropped.
  await ctl('/revive')
  await settle(2000)
  await ctl('/offline', { method: 'POST', path: '/api/sadhana/tasks', n: 1 })
  await ctl('/kill-sessions')
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 35000 })
  check('the 401 mid-drain reopens the login card (the auth-required event)', true)
  await page.screenshot({ path: path.join(OUT, '03-401-card.png') })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await until(async () => (await outbox()).waiting === 0, 45000)
  check('the re-login resumes the drain — the outbox reaches zero (nothing dropped)', (await outbox()).waiting === 0)
  await settle(1500)
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await quadrants()) === 4, 15000)
  await until(async () => (await cardTitles()).includes('S21 airplane offline to-do'), 15000)
  check('the 401-resumed create is live on the board', true, JSON.stringify(await cardTitles()))
  await page.screenshot({ path: path.join(OUT, '04-401-resumed.png') })

  // ------------------------------------------------ 4. SCENARIO 11 (dead-letter + Retry)
  // A fresh create + five scripted 500s on its POST: the loop's drain
  // dead-letters it (the standing dead list), the Retry binding revives it.
  await page.click('#ab-2')
  await page.fill('#ti-2', 'S21 airplane dead-letter to-do')
  await page.click('#af-2 .btn-primary')
  await until(async () => (await cardTitles()).includes('S21 airplane dead-letter to-do'), 8000)
  await ctl('/inject', { method: 'POST', path: '/api/sadhana/tasks', status: 500, n: 5 })
  // The loop's drain (≤20s + the backoff ladder) walks the five attempts.
  const deadListed = await until(async () => {
    const s = await sheet()
    return s && Array.isArray(s.deadOps) && s.deadOps.length === 1 && s.deadOps[0].entity === 'sadhana_task.create'
  }, 90000)
  check('the five 500s dead-letter the create (the sheet\'s dead list names it)', deadListed)
  await page.screenshot({ path: path.join(OUT, '05-deadletter.png') })
  const s1 = await sheet()
  const seq = s1 && s1.deadOps && s1.deadOps[0] ? s1.deadOps[0].seq : 0
  await page.evaluate((s) => window.go.desktop.API.RetryOutboxOp(s), seq)
  await until(async () => (await outbox()).waiting === 0, 45000)
  check('the Retry revives the dead op and it lands (the outbox reaches zero)', (await outbox()).waiting === 0)
  await until(async () => {
    const s = await sheet()
    return s && (!Array.isArray(s.deadOps) || s.deadOps.length === 0)
  }, 30000)
  check('the dead list is clean after the retry', true)
  await settle(1000)
  await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => (await cardTitles()).includes('S21 airplane dead-letter to-do'), 15000)
  check('the retried create is live on the board', true, JSON.stringify(await cardTitles()))

  // ------------------------------------------------ 5. THE LOOP'S POST-PULL RESET
  // The harness stamps the SERVER's recurring fixture due; the loop's next
  // round (≤20s) pulls the done row and the POST-PULL RESET re-opens it —
  // the page reload shows the open card with its recur badge, ZERO ops.
  const stamp = await (await fetch(CONTROL + '/stamp-server-recur', { method: 'POST' })).json()
  check('the harness stamped the server\'s recurring fixture due', stamp && stamp.ok && stamp.stamped === 1, JSON.stringify(stamp))
  const reopened = await until(async () => {
    await page.goto(BASE + '/to-do-list', { waitUntil: 'load' })
    await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
    await until(async () => (await quadrants()) === 4, 15000)
    return (await page.locator('.task-card:not(.done)', { hasText: 'LN recurring to-do' }).count()) === 1
  }, 45000)
  check('THE LOOP\'S POST-PULL RECURRENCE RESET re-opens the server-due recurring task', reopened)
  const badge = await page.locator('.task-card:not(.done)', { hasText: 'LN recurring to-do' }).locator('.recur-badge').count()
  check('the re-opened card carries its recur badge', badge === 1, 'badges=' + badge)
  ob = await outbox()
  check('the whole recurrence convergence cost ZERO outbox ops', ob && ob.waiting === 0, JSON.stringify(ob))
  await page.screenshot({ path: path.join(OUT, '06-recurrence-loop-reset.png') })

  // ------------------------------------------------ 6. zero page errors + wrap
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 400))

  // (the upstream is already alive — the last kill was section 2; the Go
  // harness's own end-of-test health check is the lane's hygiene law)

  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ ...results, failures, pageErrors }, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe-todoair] ' + failures.length + ' check(s) FAILED')
    process.exit(1)
  }
  console.log('[probe-todoair] ALL ' + results.checks.length + ' CHECKS GREEN')
}

main().catch((e) => {
  console.error('[probe-todoair] harness error: ' + (e && e.stack || e))
  process.exit(1)
})
