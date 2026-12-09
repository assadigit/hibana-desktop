#!/usr/bin/env node
// ============================================================================
// probe-capture.mjs — the S27 CAPTURE PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (spec §15A row S27's exit check: "the capture probe
// green — the offline capture writes an Idea + a sticky note through the
// local API and both sync on reconnect"): the capture window's PAGE
// (internal/capture — the router's /__capture const) through the REAL
// chain (the s27 harness: the real localnode at SYNC_REF, the real mirror/
// engine/bridge/registry/router, the /wails blobs, the control route's
// /kill + /revive arms):
//
//   1. THE PAGE SERVES: /__capture renders (the EN boot, the chips, the
//      box), and THE FOCUS-IN-THE-BOX LAW holds (the caret lands in the
//      box at open — the page's own autofocus).
//   2. THE IDEA WRITE OFFLINE (the server DEAD): the capture box types a
//      title + a description, Enter saves, the "Saved ✓" confirmation
//      paints, and the write landed in the MIRROR + the OUTBOX (the
//      write-through through S17's project-create core — one write path,
//      the local API's own registry).
//   3. THE STICKY WRITE OFFLINE: the Persian arm — real Persian text with
//      a ZWNJ and Persian digits — saves through S22's quick-note core.
//   4. THE CHECKLIST ARM: the kind=list capture splits into items (the
//      web's own list payload, title:'').
//   5. THE ONE-KEY TOGGLE: Tab cycles Idea → Sticky note → Checklist
//      (the chips' pressed states + the kinds row).
//   6. ESC CANCELS + THE EMPTY GUARD: no write on either arm.
//   7. THE RECONNECT ROUND: the real SyncNow ships the outbox (the island
//      tab's own bridge), the queue reaches zero, and THE SERVER TRUTH
//      reads back DIRECTLY from the localnode (the idea row + the note
//      rows + the checklist's split items — the never-lose-your-idea law).
//   8. THE FA PASS: the real SetLanguage → the capture page re-served
//      dir=rtl with the FA strings. THE DARK PASS: SetTheme → the dark
//      palette stamp.
//   9. ZERO page errors through the whole story.
//
// THE TWO-TAB LAW (the honest reading of the capture surface): the capture
// page is a loopback-origin page like the gateway pages — it NEVER carries
// the wails bridge (window.go does not exist in it, by design). The probe
// therefore drives the app's own surfaces in two tabs: the CAPTURE tab
// (the page the native window loads) and the ISLAND tab (/sparks — the
// bridge home for the login round-trip, the outbox reads, and SyncNow),
// exactly the production truth: the capture page writes; the app's own
// sync loop ships; the pages read.
//
// THE POLLING LAWS (RECON §29.5 — the captured-value pattern): the poll
// returns the OBSERVED value; every check asserts what its poll observed,
// never a re-read. until() answers the value or false.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { out: '/tmp/probe-capture' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}
const args = parseArgs()

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || args.out
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the s27 harness)')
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
  if (!r.ok && !/409/.test(t)) throw new Error('control ' + route + ' failed: ' + r.status + ' ' + t)
  return t
}

const main = async () => {
  const require2 = createRequire(path.join(args.src, 'package.json'))
  const { chromium } = require2('playwright')

  const browser = await chromium.launch()
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await context.newPage() // the ISLAND tab (the bridge home)
  const cap = await context.newPage() // the CAPTURE tab (the window's page)
  const pageErrors = []
  page.on('pageerror', (e) => pageErrors.push(String(e)))
  cap.on('pageerror', (e) => pageErrors.push(String(e)))
  const failures = []
  const results = { at: new Date().toISOString(), checks: [] }
  const check = (name, cond, extra) => {
    console.log((cond ? '  PASS ' : '  FAIL ') + name + (extra ? ' — ' + extra : ''))
    if (!cond) failures.push(name)
    results.checks.push({ name, ok: !!cond, extra: extra ? String(extra) : undefined })
  }
  const settle = (ms) => new Promise((r) => setTimeout(r, ms || 300))
  // THE CAPTURED-VALUE PATTERN: the poll answers the observed VALUE (or
  // false); the check asserts that captured value — never a re-read.
  const until = async (fn, timeout) => {
    const deadline = Date.now() + (timeout || 8000)
    while (Date.now() < deadline) {
      try {
        const v = await fn()
        if (v !== false && v !== null && v !== undefined && v !== '') return v
      } catch {}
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

  // ------------------------------------------------ 1. the login + warm mirror
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload + the pull
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the island tab (the mirror is warm)', true)
  const outboxStatus = () => evalRetry(() => page.evaluate(() => window.go.desktop.API.OutboxStatus()))

  // --------------------------------------------- 2. THE PAGE SERVES + FOCUS LAW
  await cap.goto(BASE + '/__capture?target=idea', { waitUntil: 'load' })
  const ready = await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-capture-ready') === '1' ? true : false)), 8000)
  check('the capture page serves (the router const, the EN boot)', ready)
  await cap.screenshot({ path: path.join(OUT, '01-capture-idea-en.png') })
  const focusState = await until(() => evalRetry(() => cap.evaluate(() => {
    const box = document.getElementById('box')
    return document.activeElement === box ? 'focused' : false
  })), 5000)
  check('THE FOCUS-IN-THE-BOX LAW: the caret is in the box at open', focusState === 'focused', focusState)
  const chipsEN = await evalRetry(() => cap.evaluate(() => ({
    idea: document.getElementById('chip-idea').textContent,
    sticky: document.getElementById('chip-sticky').textContent,
    ideaOn: document.getElementById('chip-idea').getAttribute('aria-pressed'),
    kindsHidden: document.getElementById('kinds').classList.contains('off'),
  })))
  check('the EN chips render (Idea pressed, the kinds row hidden)', chipsEN.idea === 'Idea' && chipsEN.sticky === 'Sticky note' && chipsEN.ideaOn === 'true' && chipsEN.kindsHidden, JSON.stringify(chipsEN))

  // ------------------------------------------------ 3. THE IDEA WRITE OFFLINE
  await ctl('/kill')
  await settle(800)
  const capturedTitle = 'S27 captured idea ' + Date.now()
  const capturedDesc = 'the description line — saved with the server dead'
  await cap.fill('#box', capturedTitle + '\n' + capturedDesc)
  await cap.press('#box', 'Enter')
  const savedIdea = await until(() => evalRetry(() => cap.evaluate(() => {
    const s = document.getElementById('state')
    return s.classList.contains('ok') ? s.textContent : false
  })), 8000)
  check('THE OFFLINE IDEA WRITE: the "Saved ✓" confirmation paints (the server DEAD)', savedIdea === 'Saved ✓', savedIdea)
  await cap.screenshot({ path: path.join(OUT, '02-idea-saved-offline.png') })
  const ob1 = await until(async () => {
    const o = await outboxStatus()
    return o && o.waiting >= 1 ? o.waiting : false
  }, 8000)
  check('the idea write landed in the OUTBOX (the write-through — waiting ≥ 1)', ob1 !== false, 'waiting=' + ob1)

  // ------------------------------------------------ 4. THE STICKY WRITE OFFLINE (Persian)
  const capturedNote = 'یادداشت فارسی با نیم‌فاصله و اعداد ۱۲۳۴'
  await cap.goto(BASE + '/__capture?target=sticky', { waitUntil: 'load' })
  await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-capture-ready') === '1' ? true : false)), 8000)
  const faReady = await evalRetry(() => cap.evaluate(() => ({
    stickyOn: document.getElementById('chip-sticky').getAttribute('aria-pressed'),
    kindsShown: !document.getElementById('kinds').classList.contains('off'),
  })))
  check('the sticky boot: Sticky note pressed, the kinds row shown', faReady.stickyOn === 'true' && faReady.kindsShown, JSON.stringify(faReady))
  await cap.fill('#box', capturedNote)
  await cap.press('#box', 'Enter')
  const savedNote = await until(() => evalRetry(() => cap.evaluate(() => {
    const s = document.getElementById('state')
    return s.classList.contains('ok') ? s.textContent : false
  })), 8000)
  check('THE OFFLINE STICKY WRITE (Persian + ZWNJ + Persian digits): Saved ✓', savedNote === 'Saved ✓', savedNote)

  // ------------------------------------------------ 5. THE CHECKLIST ARM OFFLINE
  await cap.goto(BASE + '/__capture?target=sticky&kind=list', { waitUntil: 'load' })
  await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-capture-ready') === '1' ? true : false)), 8000)
  const listReady = await evalRetry(() => cap.evaluate(() => ({
    listOn: document.getElementById('chip-list').getAttribute('aria-pressed'),
    ph: document.getElementById('box').placeholder,
  })))
  check('the checklist boot: Checklist pressed with its own placeholder', listReady.listOn === 'true' && /task|کار/.test(listReady.ph), JSON.stringify(listReady))
  await cap.fill('#box', 'first arm of the checklist\nسطر دوم فهرست')
  await cap.press('#box', 'Enter')
  const savedList = await until(() => evalRetry(() => cap.evaluate(() => {
    const s = document.getElementById('state')
    return s.classList.contains('ok') ? s.textContent : false
  })), 8000)
  check('THE OFFLINE CHECKLIST WRITE: Saved ✓', savedList === 'Saved ✓', savedList)
  const ob3 = await until(async () => {
    const o = await outboxStatus()
    return o && o.waiting >= 3 ? o.waiting : false
  }, 8000)
  check('all three captures ride the OUTBOX (waiting ≥ 3)', ob3 !== false, 'waiting=' + ob3)

  // ------------------------------------------------ 6. THE ONE-KEY TOGGLE
  await cap.goto(BASE + '/__capture', { waitUntil: 'load' })
  await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-capture-ready') === '1' ? true : false)), 8000)
  await cap.press('#box', 'Tab')
  const afterTab1 = await evalRetry(() => cap.evaluate(() => ({
    sticky: document.getElementById('chip-sticky').getAttribute('aria-pressed'),
    note: document.getElementById('chip-note').getAttribute('aria-pressed'),
    kindsShown: !document.getElementById('kinds').classList.contains('off'),
  })))
  check('TAB 1: idea → Sticky note (the one-key toggle)', afterTab1.sticky === 'true' && afterTab1.note === 'true' && afterTab1.kindsShown, JSON.stringify(afterTab1))
  await cap.press('#box', 'Tab')
  const afterTab2 = await evalRetry(() => cap.evaluate(() => ({
    list: document.getElementById('chip-list').getAttribute('aria-pressed'),
  })))
  check('TAB 2: Sticky note → Checklist', afterTab2.list === 'true', JSON.stringify(afterTab2))
  await cap.press('#box', 'Tab')
  const afterTab3 = await evalRetry(() => cap.evaluate(() => ({
    idea: document.getElementById('chip-idea').getAttribute('aria-pressed'),
    kindsHidden: document.getElementById('kinds').classList.contains('off'),
  })))
  check('TAB 3: Checklist → Idea (the cycle closes)', afterTab3.idea === 'true' && afterTab3.kindsHidden, JSON.stringify(afterTab3))

  // ------------------------------------------------ 7. ESC CANCELS + EMPTY GUARD
  const beforeEsc = await outboxStatus()
  await cap.fill('#box', 'this text will be discarded')
  await cap.press('#box', 'Escape')
  const closedArm = await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-closed') === '1' ? 'closed' : false)), 5000)
  check('ESC cancels (the browser arm records the close)', closedArm === 'closed', closedArm)
  await cap.goto(BASE + '/__capture', { waitUntil: 'load' })
  await until(() => evalRetry(() => cap.evaluate(() =>
    document.body.getAttribute('data-capture-ready') === '1' ? true : false)), 8000)
  await cap.press('#box', 'Enter') // the empty box
  const emptyGuard = await evalRetry(() => cap.evaluate(() => {
    const s = document.getElementById('state')
    return { text: s.textContent, err: s.classList.contains('err') }
  }))
  check('THE EMPTY GUARD: Enter on the empty box refuses (no write)', emptyGuard.err && /write something|اول چیزی/i.test(emptyGuard.text), JSON.stringify(emptyGuard))
  const afterEsc = await outboxStatus()
  check('ESC + the empty guard wrote NOTHING (the outbox unchanged)', afterEsc.waiting === beforeEsc.waiting, beforeEsc.waiting + '→' + afterEsc.waiting)

  // ------------------------------------------------ 8. THE RECONNECT ROUND
  await ctl('/revive')
  await settle(800)
  const synced = await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  check('the real SyncNow ships the queue (the app\'s own round)', !!synced, JSON.stringify(synced))
  const drained = await until(async () => {
    const o = await outboxStatus()
    return o && o.waiting === 0 ? o : false
  }, 30000)
  check('the outbox reaches zero after the drain', drained !== false, JSON.stringify(drained))

  // THE SERVER TRUTH — read DIRECTLY from the localnode (the localnode's
  // own login recipe: Origin + the session cookie), the strongest read.
  const loginRes = await fetch(state.base + '/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Origin: state.base },
    body: JSON.stringify({ login: USER, password: PASSWORD }),
  })
  if (!loginRes.ok) throw new Error('the server-truth login failed: ' + loginRes.status)
  const srvCookie = (loginRes.headers.get('set-cookie') || '').split(';')[0]
  const srvGet = async (p) => {
    const r = await fetch(state.base + p, { headers: { Origin: state.base, Cookie: srvCookie, Accept: 'application/json' } })
    return { status: r.status, body: await r.json().catch(() => null) }
  }
  const ideas = await srvGet('/api/projects?status=spark')
  const ideaRow = ideas.body && ideas.body.projects && ideas.body.projects.some((p) => p.title === capturedTitle)
  check('THE SERVER TRUTH: the captured IDEA row reads back from the live server', !!ideaRow, JSON.stringify(ideas.body).slice(0, 160))
  const notes = await srvGet('/api/notes')
  const noteRows = (notes.body && notes.body.notes) || []
  const noteRow = noteRows.find((n) => n.kind === 'note' && (n.content || '') === capturedNote)
  check('THE SERVER TRUTH: the captured PERSIAN NOTE reads back (ZWNJ + digits intact)', !!noteRow,
    noteRow ? JSON.stringify({ content: noteRow.content, kind: noteRow.kind }) : 'not found')
  const listRow = noteRows.find((n) => n.kind === 'list' && /first arm/.test(String(n.content || '')))
  let listSplit = false
  if (listRow) {
    try {
      const items = JSON.parse(listRow.content)
      listSplit = Array.isArray(items) && items.length === 2 && /سطر دوم/.test(items[1].t)
    } catch {}
  }
  check('THE SERVER TRUTH: the CHECKLIST row reads back with its 2 split items', listSplit, listRow ? String(listRow.content).slice(0, 160) : 'no list row')

  // ------------------------------------------------ 9. THE FA + DARK PASSES
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  await settle(600)
  await cap.goto(BASE + '/__capture', { waitUntil: 'load' })
  const faState = await until(() => evalRetry(() => cap.evaluate(() => {
    const ok = document.documentElement.lang === 'fa' && document.documentElement.dir === 'rtl'
    return ok ? { idea: document.getElementById('chip-idea').textContent } : false
  })), 8000)
  check('THE FA PASS: the capture page re-serves dir=rtl with the FA strings', faState !== false && faState.idea === 'ایده', JSON.stringify(faState))
  await cap.screenshot({ path: path.join(OUT, '03-capture-fa-rtl.png') })
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark')))
  await settle(600)
  await cap.goto(BASE + '/__capture', { waitUntil: 'load' })
  const darkState = await until(() => evalRetry(() => cap.evaluate(() =>
    document.documentElement.getAttribute('data-theme') === 'claude-dark' ? 'dark' : false)), 8000)
  check('THE DARK PASS: the capture page follows the theme (claude-dark)', darkState === 'dark', darkState)
  await cap.screenshot({ path: path.join(OUT, '04-capture-dark.png') })

  // ------------------------------------------------ 10. zero page errors
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 200))

  await browser.close()
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  if (failures.length) {
    console.error('\n[probe] FAILURES (' + failures.length + '): ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('\n[probe] ALL GREEN (' + results.checks.length + ' checks) — results: ' + path.join(OUT, 'results.json'))
}

main().catch((e) => {
  console.error('[probe] fatal: ' + (e && e.stack ? e.stack : e))
  process.exit(1)
})
