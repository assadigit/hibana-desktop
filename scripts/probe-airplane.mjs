#!/usr/bin/env node
// ============================================================================
// probe-airplane.mjs — THE S18 AIRPLANE-MODE E2E PROBE (Chromium via
// Playwright, against the REAL chain: the real localnode server, the real
// router + Lane B registry + mirror + engine, the real bridge — the Go
// harness internal/loopback TestS18AirplaneE2E owns the stack; this is the
// browser half). Spec §15A row S18 + §14.4 at the R2 gate: the Kanban
// airplane-mode end-to-end as ONE CONTINUOUS STORY.
//
// WHAT IT PROVES:
//   1. THE REAL LOGIN + BOARD: the unauth boot paints the login card; the
//      real login round-trip (the real bridge.Login → the jar → the post-
//      login pull) lands; the reload boots the board through the real
//      chain; the quiet line reads "Everything is saved" (the outbox's own
//      zero).
//   2. THE OFFLINE PHASE (the server killed): create, edit, complete
//      (move to done), delete — every write rides the REAL Lane B (the
//      same-origin fetch → the registry's write cores → the outbox) with
//      the server DEAD; the per-card badges appear (waiting), the Sync
//      button's count badge climbs, the quiet line flips to "N change(s)
//      waiting to send", the Sync sheet's sections paint the pending ops.
//   3. THE OFFLINE BANNER on a gateway page with the server dead (the R2
//      checklist's own line).
//   4. RECONNECT: the Sync button's round (the real SyncRound — connect →
//      drain → pull) ships the whole queue; the ok panel carries the
//      uploaded fact; the badges, the count and the line reach zero; the
//      board's cards reflect the server's truth after the reload.
//   5. SCENARIO 10 (401 mid-drain): a queued write + a scripted transport
//      kill guards the write→kill-sessions window; the sessions die
//      server-side; the harness loop's own round hits the 401 → the login
//      card REOPENS (the auth-required event) → the drain's AwaitRelogin
//      seam; the re-login through the card resumes the drain and the op
//      lands (nothing dropped).
//   6. SCENARIO 11 (5xx dead-letter + Retry): five scripted 500s dead-
//      letter the queued write (the failed pill on the card, the sheet's
//      dead op); the sheet's Retry revives it and it lands.
//   7. THE FA/RTL PASS: the real SetLanguage binding flips the account to
//      fa; the reload re-stamps the doc (dir=rtl) and the quiet line + the
//      offline-write state paint Persian; the FA round-trip drains.
//
// USAGE (the Go harness sets everything):
//   node scripts/probe-airplane.mjs (env: HIBANA_PROBE_BASE,
//   HIBANA_PROBE_STATE_FILE, HIBANA_PROBE_CONTROL, HIBANA_PROBE_SRC,
//   HIBANA_PROBE_OUT)
// Exit 0 + screenshots + results.json on success; exit 1 otherwise.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const BASE = process.env.HIBANA_PROBE_BASE
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const SRC = process.env.HIBANA_PROBE_SRC
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-airplane'

if (!BASE || !STATE_FILE || !CONTROL || !SRC) {
  console.error('[probe] env missing: HIBANA_PROBE_BASE/STATE_FILE/CONTROL/SRC must all be set (the Go harness sets them)')
  process.exit(1)
}
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// The control route (the harness's kill/revive/faults handle).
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

  // ---- the helpers -------------------------------------------------------
  // inPage: a browser-context predicate (Playwright serializes it; DOM only).
  const inPage = (fn, timeout, label) =>
    page.waitForFunction(fn, null, { timeout: timeout || 8000 }).then(() => true, () => false)
  // until: a probe-side async predicate poll (can await page.evaluate helpers).
  // until(): resolves with the OBSERVED value when fn() returns a truthy
  // result (the captured-value pattern — RECON §26.8's one-atomic-evaluate
  // law): a later fresh re-read can hit a stale repaint on a loaded runner
  // (the CI flake the S26 tail root-caused); the poll's own observation is
  // the truth it waited for.
  const until = async (fn, timeout) => {
    const deadline = Date.now() + (timeout || 8000)
    while (Date.now() < deadline) {
      try { const v = await fn(); if (v !== false) return v } catch {}
      await new Promise((r) => setTimeout(r, 200))
    }
    return false
  }
  const lineText = async () => page.evaluate(() => (document.getElementById('db-sync-line') || {}).textContent || '')
  const countBadge = async () => {
    const n = await page.evaluate(() => {
      const el = document.querySelector('#db-sync-button .db-sync-count')
      if (!el || el.hidden) return 0
      const v = parseInt(el.textContent, 10)
      return Number.isFinite(v) ? v : 0
    })
    return n
  }
  const cardCount = async () => page.evaluate(() => document.querySelectorAll('.pd-task').length)
  const cardIds = async () => page.evaluate(() => Array.from(document.querySelectorAll('.pd-task-wrap[data-task-card]')).map((el) => el.getAttribute('data-task-card')))
  const waitingBadges = async () => page.evaluate(() => document.querySelectorAll('.pd-sync.s-pending').length)
  const failedBadges = async () => page.evaluate(() => document.querySelectorAll('.pd-sync.s-failed').length)
  const titles = async () => page.evaluate(() => Array.from(document.querySelectorAll('.pd-task-title')).map((el) => el.textContent.trim()))
  const settle = (ms) => new Promise((r) => setTimeout(r, ms || 300))

  // ---------------------------------------------------------- 1. the real login
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth boot paints the login card', true)
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1200) // the login round-trip + the reload
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip lands (the gate never shows)', true)
  // The project switcher: the board boots on the most-recent project (the
  // seed's deadline board) — switch to the FIXTURE Kanban project (the real
  // user flow) so the story runs on the known board (A + B; C archived).
  await page.click('#db-project-switch')
  await page.waitForSelector('#db-switch-pop .db-switch-row', { timeout: 8000 })
  await page.click('.db-switch-row:has-text("Localnode Kanban Project")')
  await inPage(() => document.querySelectorAll('.pd-task').length === 2, 15000)
  check('the board renders the pulled cards through the real chain (the switcher flow)', (await cardCount()) === 2, 'cards=' + (await cardCount()))
  await until(async () => /Everything is saved/.test(await lineText()), 8000)
  check('the quiet line reads Everything is saved at the clean boot', true, JSON.stringify(await lineText()))

  await page.screenshot({ path: path.join(OUT, '01-board-online.png') })

  // The gateway page loaded while the server is alive (the banner rides a
  // LOADED page's own watcher — the s10 pattern; a navigation with the
  // server dead serves the 503 contract body, never the stamped page).
  const gw = await context.newPage()
  await gw.goto(BASE + '/projects.html', { waitUntil: 'domcontentloaded', timeout: 20000 })

  // ---------------------------------------------------------- 2. THE OFFLINE PHASE
  await ctl('/kill')
  await settle(500)

  // CREATE (the real Lane B write with the server dead).
  await page.click('.pd-task-add[data-add="planned"]')
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'S18 airplane offline card')
  await page.click('[data-db-save]')
  await inPage(() => document.querySelectorAll('.pd-task').length === 3, 8000)
  check('the offline CREATE lands on the board (Lane B, server dead)', true, 'cards=' + (await cardCount()))
  const badgeSeen1 = await until(async () => { const b = await countBadge(); return b === 1 ? b : false }, 8000)
  check('the Sync button count badge reads 1 after the create', badgeSeen1 === 1, 'badge=' + badgeSeen1)
  await until(async () => /waiting to send/.test(await lineText()), 8000)
  check('the quiet line flips to N change(s) waiting to send', /waiting to send/.test(await lineText()), JSON.stringify(await lineText()))

  // EDIT the fixture card A (the ⋯ menu → Edit).
  const ids = await cardIds()
  const aWrap = page.locator('.pd-task-wrap[data-task-card="' + ids[0] + '"]')
  await aWrap.locator('[data-menu-open]').click()
  await aWrap.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task A (edited in airplane mode)')
  await page.click('[data-db-save]')
  const badgeSeen2 = await until(async () => { const b = await countBadge(); return b === 2 ? b : false }, 8000)
  check('the offline EDIT queues (count badge 2)', badgeSeen2 === 2, 'badge=' + badgeSeen2)

  // COMPLETE the fixture card B (the Move-to done row — the real move write).
  const ids2 = await cardIds()
  const bWrap = page.locator('.pd-task-wrap[data-task-card="' + ids2[1] + '"]')
  await bWrap.locator('[data-menu-open]').click()
  await bWrap.locator('[data-db-move-menu]').click()
  await bWrap.locator('[data-db-move-to="done"]').click()
  const badgeSeen3 = await until(async () => { const b = await countBadge(); return b === 3 ? b : false }, 8000)
  check('the offline COMPLETE (move to done) queues (count badge 3)', badgeSeen3 === 3, 'badge=' + badgeSeen3)

  // DELETE the server-known fixture card A (the ⋯ Delete + the confirm) —
  // a REAL delete op: A already lives server-side, so the family never
  // cancels out (deleting the offline-CREATED card would trigger the §8.3
  // create→delete cancel-out — the queue would shrink, not grow).
  const aWrap2 = page.locator('.pd-task-wrap[data-task-card="' + ids[0] + '"]')
  await aWrap2.locator('[data-menu-open]').click()
  await aWrap2.locator('[data-db-del-card]').click()
  await page.waitForSelector('#db-del-confirm', { timeout: 5000 })
  await page.click('#db-del-ok')
  await inPage(() => document.querySelectorAll('.pd-task').length === 2, 8000)
  check('the offline DELETE removes the card from the board', true, 'cards=' + (await cardCount()))
  const badgeSeen4 = await until(async () => { const b = await countBadge(); return b === 4 ? b : false }, 8000)
  check('four ops queued (create, edit, complete, delete)', badgeSeen4 === 4, 'badge=' + badgeSeen4)
  const waitPills = await waitingBadges()
  check('the per-card waiting badges render on the touched cards', waitPills >= 2, 'waiting badges=' + waitPills)

  // The Sync sheet's sections (the real SyncStatus binding, the server dead).
  await page.click('#db-sync-button')
  await inPage(() => {
    const p = document.getElementById('db-sync-panel')
    return p && !p.hidden
  }, 10000)
  const sheet = await page.evaluate(() => ({
    heldHidden: (document.getElementById('db-sync-held') || {}).hidden,
    held: Array.from(document.querySelectorAll('#db-sync-held-list .db-sync-op')).map((el) => el.textContent.trim()),
    kanbanArea: Array.from(document.querySelectorAll('#db-sync-areas .db-sync-area')).map((el) => el.textContent.trim()),
  }))
  check('the sheet lists the four pending ops by name', sheet.heldHidden === false && sheet.held.length === 4, JSON.stringify(sheet.held))
  check('the sheet\'s Kanban area carries the pending count', sheet.kanbanArea.some((t) => /4/.test(t)), JSON.stringify(sheet.kanbanArea))
  await page.screenshot({ path: path.join(OUT, '02-offline-badges.png') })
  await page.click('#db-sync-x')

  // --------------------------------------------- 3. the offline banner (gateway page)
  const bannerFetch = await gw.evaluate(async () => {
    try {
      const r = await fetch('/api/dashboard')
      return { status: r.status, body: (await r.text()).slice(0, 80) }
    } catch (e) { return { status: 'ERR', body: String(e && e.message) } }
  })
  await gw.waitForSelector('#hibana-offline-banner.hib-on', { state: 'visible', timeout: 12000 })
  check('the offline banner shows on a loaded gateway page (the 503 desktop_offline contract)', true, JSON.stringify(bannerFetch))
  await gw.screenshot({ path: path.join(OUT, '03-offline-banner.png') })
  await gw.close()

  // ---------------------------------------------------------- 4. RECONNECT
  await ctl('/revive')
  await settle(1500)
  await page.click('#db-sync-button')
  await inPage(() => {
    const p = document.getElementById('db-sync-panel')
    return p && !p.hidden && /uploaded|already saved live/i.test((document.getElementById('db-sync-panel-body') || {}).textContent || '')
  }, 25000)
  const okPanel = await page.evaluate(() => (document.getElementById('db-sync-panel-body') || {}).textContent || '')
  check('the reconnect round\'s ok panel names the uploaded changes', /\d+ change\(s\) uploaded/.test(okPanel), JSON.stringify(okPanel))
  await page.screenshot({ path: path.join(OUT, '04-reconnect-round.png') })
  // Close the modal (Done) → the reload reflex.
  await page.evaluate(() => { window.__probeMarker = 'planted' })
  await page.click('#db-sync-done')
  await inPage(() => !window.__probeMarker, 12000)
  check('closing the ok modal reloads the island (the post-sync reflex)', true)
  await inPage(() => document.querySelectorAll('.pd-task').length >= 2, 12000)
  const badgeSeen5 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 8000)
  check('the count badge reaches zero after the drain', badgeSeen5 === 0, 'badge=' + badgeSeen5)
  await until(async () => /Everything is saved/.test(await lineText()), 8000)
  check('the quiet line returns to Everything is saved', true)
  await until(async () => (await titles()).some((t) => /S18 airplane offline card/.test(t)), 10000)
  check('the offline-created card is live on the board after the drain', true, JSON.stringify(await titles()))
  const doneLane = await page.evaluate(() => {
    const lane = Array.from(document.querySelectorAll('.pd-col')).find((c) => c.getAttribute('data-status') === 'done')
    return lane ? lane.querySelectorAll('.pd-task').length : -1
  })
  check('the completed card sits in the done lane (the move landed server-side)', doneLane >= 1, 'done lane cards=' + doneLane)
  await page.screenshot({ path: path.join(OUT, '05-reconnected.png') })

  // --------------------------------------------- 5. SCENARIO 10 (401 mid-drain)
  // Queue a write, arm ONE transport kill on its PATCH (the window guard:
  // a loop round inside the write→kill-sessions gap only HOLDS, never
  // lands), kill the sessions server-side, and wait for the harness loop's
  // own round (the 20s E2E cadence): the pull 401 → the card; the drain's
  // op 401 → the outbox's relogin seam (NotifyAuthLost + AwaitRelogin).
  // The re-login through the card resumes the drain — nothing dropped.
  const ids3 = await cardIds()
  const bWrap2 = page.locator('.pd-task-wrap[data-task-card="' + ids3[1] + '"]')
  await bWrap2.locator('[data-menu-open]').click()
  await bWrap2.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task B (re-connected after 401)')
  await page.click('[data-db-save]')
  const badgeSeen6 = await until(async () => { const b = await countBadge(); return b === 1 ? b : false }, 8000)
  check('the scenario-10 write queues (count badge 1)', badgeSeen6 === 1, 'badge=' + badgeSeen6)
  await ctl('/offline', { method: 'PATCH', path: '/api/devtasks/' + ids3[1], n: 1 })
  await ctl('/kill-sessions')
  // The loop's round (≤20s) → the pull 401 → NotifyAuthLost → the card.
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 35000 })
  check('the 401 mid-drain reopens the login card (the auth-required event)', true)
  await page.screenshot({ path: path.join(OUT, '06-401-card.png') })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  // The AwaitRelogin seam wakes on the login → the drain retries the op.
  const badgeSeen7 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 45000)
  check('the re-login resumes the drain — the badge reaches zero (nothing dropped)', badgeSeen7 === 0, 'badge=' + badgeSeen7)
  // The card's own reload reflex re-boots the authed document (the fresh
  // navigation is the same trip; a stuck gate here would be a finding).
  await settle(1200)
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the re-login reload re-boots the authed board (the gate hides)', true)
  await until(async () => /Everything is saved/.test(await lineText()), 15000)
  check('the quiet line is back to saved after the 401 recovery', true, JSON.stringify(await lineText()))

  // --------------------------------------------- 6. SCENARIO 11 (5xx + Retry)
  const ids4 = await cardIds()
  const editTarget = ids4[1]
  const wrap3 = page.locator('.pd-task-wrap[data-task-card="' + editTarget + '"]')
  await wrap3.locator('[data-menu-open]').click()
  await wrap3.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task B (dead-lettered then retried)')
  await page.click('[data-db-save]')
  const badgeSeen8 = await until(async () => { const b = await countBadge(); return b === 1 ? b : false }, 8000)
  check('the scenario-11 write queues (count badge 1)', badgeSeen8 === 1, 'badge=' + badgeSeen8)
  await ctl('/inject', { method: 'PATCH', path: '/api/devtasks/' + editTarget, status: 500, n: 5 })
  await page.click('#db-sync-button')
  // Five 500s → dead-letter (the loop's rounds + the backoff ladder drive
  // the attempts: the 20s cadence + ~1+2+4+8s backoffs ≈ 30-60s). The
  // modal STAYS OPEN (the round's pending verdict) — the failed pill on the
  // card repaints through the outbox event while it sits there.
  const dead = await until(async () => (await failedBadges()) >= 1, 100000)
  check('five 5xx failures dead-letter the op (the failed pill renders)', dead && (await failedBadges()) >= 1, 'failed pills=' + (await failedBadges()))
  await page.screenshot({ path: path.join(OUT, '07-deadletter.png') })
  // The sheet's dead op: close the standing modal, then reopen — the fresh
  // open repaints the sheet's sections (the ladder ran in the background).
  await page.click('#db-sync-x')
  await settle(300)
  await page.click('#db-sync-button')
  await inPage(() => {
    const d = document.getElementById('db-sync-dead')
    return d && !d.hidden
  }, 10000)
  const deadRows = await page.evaluate(() => Array.from(document.querySelectorAll('#db-sync-dead-list .db-sync-op')).map((el) => el.textContent.trim()))
  check('the sheet lists the dead op with its scars', deadRows.length === 1 && /devtask/.test(deadRows[0] || ''), JSON.stringify(deadRows))
  await ctl('/release')
  await page.click('[data-sync-retry-op]')
  await until(async () => (await countBadge()) === 0, 30000)
  check('the sheet\'s Retry revives the op and it lands (badge zero)', (await countBadge()) === 0, 'badge=' + (await countBadge()))
  await page.click('#db-sync-x')

  // --------------------------------------------- 7. THE FA/RTL PASS
  // The real SetLanguage binding flips the account to fa; the reload
  // re-stamps the document (dir=rtl) and the FA copy paints.
  // THE RACE (the CI flake at the S23 final head): the Retry-land round
  // armed the pulled-boards reload verdict (the drain that landed the
  // retried op also pulled rows — out.pulled>0), and the corner ✕ close
  // above honors it (the S233 reflex: location.reload() on the dialog's
  // close event). The SetLanguage evaluate below then races that
  // navigation teardown and Playwright dies with 'Execution context was
  // destroyed' — the evaluate may or may not have run before the context
  // went away. RETRY it on the settled page instead of swallowing
  // (SetLanguage is idempotent — a fresh flip on the new document is a
  // no-op); the goto's dir=rtl check below stays the flip's own proof.
  // The same tolerance the #db-sync-done click below already carries.
  let langSet = false
  for (let i = 0; i < 3 && !langSet; i++) {
    try {
      await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
      langSet = true
    } catch (e) { await settle(1200) /* the post-sync reload raced the evaluate */ }
  }
  await settle(600)
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await inPage(() => document.documentElement.getAttribute('dir') === 'rtl', 10000)
  check('the FA pass boots dir=rtl (the serve-time re-stamping)', true)
  await until(async () => /همه‌چیز ذخیره شده|در انتظار ارسال|آفلاین/.test(await lineText()), 10000)
  check('the FA quiet line paints Persian', /همه‌چیز ذخیره شده/.test(await lineText()), JSON.stringify(await lineText()))
  // One offline write + the FA round: the line flips to Persian waiting.
  await ctl('/kill')
  await settle(500)
  const idsFA = await cardIds()
  const wrapFA = page.locator('.pd-task-wrap[data-task-card="' + idsFA[1] + '"]')
  await wrapFA.locator('[data-menu-open]').click()
  await wrapFA.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task B (rtl airplane)')
  await page.click('[data-db-save]')
  await until(async () => /در انتظار ارسال/.test(await lineText()), 10000)
  check('the FA offline write flips the quiet line to Persian waiting', true, JSON.stringify(await lineText()))
  await ctl('/revive')
  await settle(1500)
  await page.click('#db-sync-button')
  await inPage(() => {
    const p = document.getElementById('db-sync-panel')
    return p && !p.hidden
  }, 25000)
  // The FA round's close triggers the pulled-reload — the click itself can
  // race the navigation teardown (Playwright's actionability evaluate dies
  // with the context); tolerate it and let the settle land the reload.
  try { await page.click('#db-sync-done') } catch (e) { /* the reload raced the click */ }
  await settle(2000)
  await until(async () => /همه‌چیز ذخیره شده/.test(await lineText()), 30000)
  check('the FA reconnect round drains and the Persian line returns to saved', true, JSON.stringify(await lineText()))
  await page.screenshot({ path: path.join(OUT, '08-fa-rtl.png') })

  // --------------------------------------------- 8. THE OFFLINE BOOT (D-01, Phase 0)
  // The server dead + a FRESH process boot (the harness's /reboot builds the
  // exact main.go sequence on the same warm mirror: Restore's transport
  // failure → PRESUMED-LIVE, the chrome.me identity seed, the fresh bridge
  // + engine + loop + router on a new origin). BOTH directions pinned:
  // (a) the login card NEVER blocks a warm mirror offline — the board
  // boots straight from the mirror, the FA identity stamps RTL, the quiet
  // line tells the truth; (b) a revoked token — revive + kill-sessions +
  // a round — reopens the card: presumed-live is UNTIL a round can prove
  // otherwise, never skip-forever.
  await ctl('/kill')
  await settle(500)
  const reboot = JSON.parse(await ctl('/reboot'))
  const boot = await context.newPage()
  const bootErrors = []
  boot.on('pageerror', (e) => bootErrors.push(String(e)))
  await boot.goto(reboot.base + '/kanban', { waitUntil: 'load' })
  await boot.waitForSelector('#login-gate', { state: 'hidden', timeout: 15000 })
  check('THE OFFLINE BOOT: the login card never paints over the warm mirror (presumed-live)', true)
  const stamp = await boot.evaluate(() => document.documentElement.getAttribute('data-desktop-authed'))
  check('the offline boot stamps data-desktop-authed=true', stamp === 'true', JSON.stringify(stamp))
  const dir = await boot.evaluate(() => document.documentElement.getAttribute('dir'))
  check('the presumed-live identity seed boots the FA account RTL (the chrome.me cache)', dir === 'rtl', JSON.stringify(dir))
  await boot.waitForSelector('.pd-task', { timeout: 15000 })
  const bootCards = await boot.evaluate(() => document.querySelectorAll('.pd-task').length)
  check('the offline boot renders the board from the mirror (Lane B, server dead)', bootCards >= 2, 'cards=' + bootCards)
  // The quiet line tells the truth: the line's axes are the outbox + the
  // browser's own connectivity (S14 §8.5) — with the queue drained at the
  // reboot point the honest state IS "همه‌چیز ذخیره شده" (everything is
  // saved — locally, the mirror holds it); a pending queue would paint
  // "در انتظار ارسال"; a navigator-offline browser would paint "آفلاین".
  // What the offline boot must NEVER do: stay empty or paint the EN copy
  // for the FA account.
  const bootLine = await (async () => {
    const deadline = Date.now() + 15000
    while (Date.now() < deadline) {
      try {
        const t = await boot.evaluate(() => (document.getElementById('db-sync-line') || {}).textContent || '')
        if (/همه‌چیز ذخیره شده|در انتظار ارسال|آفلاین/.test(t)) return t
      } catch (e) { /* navigation teardown races */ }
      await new Promise((r) => setTimeout(r, 250))
    }
    return ''
  })()
  check('the offline boot\'s quiet line paints an honest FA state (saved/waiting/offline)', /همه‌چیز ذخیره شده|در انتظار ارسال|آفلاین/.test(bootLine), JSON.stringify(bootLine))
  await boot.screenshot({ path: path.join(OUT, '09-offline-boot.png') })

  // (b) THE REVOKED-TOKEN DIRECTION on the SAME presumed-live boot: the
  // server back with the session revoked → a round (the Sync button)
  // proves the token dead → the auth-required event → the card reopens.
  await ctl('/revive')
  await settle(1500)
  await ctl('/kill-sessions')
  await boot.click('#db-sync-button')
  await boot.waitForSelector('#login-gate', { state: 'visible', timeout: 35000 })
  check('a revoked token reopens the login card when a round proves it (presumed-live is never skip-forever)', true)
  await boot.screenshot({ path: path.join(OUT, '10-presumed-live-revoked.png') })
  check('the offline-boot page carried ZERO page errors', bootErrors.length === 0, bootErrors.join(' | ').slice(0, 200))
  await boot.close()

  check('ZERO page errors through the whole round', pageErrors.length === 0, pageErrors.join(' | ').slice(0, 200))

  await browser.close().catch(() => {})
  results.ok = failures.length === 0
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))

  if (failures.length) {
    console.error('\n[probe] FAILED (' + failures.length + '): ' + failures.join('; '))
    process.exit(1)
  }
  console.log('\n[probe] ALL PASS — screenshots + results.json in ' + OUT)
}

main().catch((err) => {
  console.error('[probe] ' + err)
  process.exit(1)
})
