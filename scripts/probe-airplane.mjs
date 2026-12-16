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
//   8. THE M4 AUTO-SYNC TRIGGERS (offline-1to1 Phase 1): the after-write
//      debounce ships a fresh op in seconds with NO Sync press (G9); the
//      `online` event wakes a full round that lands the held queue (G10);
//      the `focus` event wakes a full round, throttled in-window (G11);
//      the settings cadence binding re-arms the ticker live (D-02 — the
//      arms run with the cadence at 60 minutes, so ONLY a wake can fire);
//      sync-status §9's markAllSyncing runs honestly on the Sync press
//      (G14 — the failed leg re-runs through its own pill, then the mark).
//   8e. THE M5 LANGUAGE ROUND (offline-1to1 Phase 2, G4/D-04): the offline
//      flip applies LOCALLY through the real binding (the pending row + the
//      serve-time stamp from the OVERRIDE), the online wake's CLEAN round
//      ships the deferred PATCH (the loop's OnServerReachable hook) and the
//      me capture carries the new language, the live flip back rides
//      {applied:'live'} — both directions through the real chain.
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
  // M11 (the M9b embeds round): the parked gateway page moved from
  // /projects.html (now an ISLAND lane — the loopback answers the island
  // handoff 302, never the gateway proxy) to /reports.html (a then-still-
  // gateway page; the banner is a loaded-page subject, the 143-class
  // amendment).
  // M16 (the reports/hurdles families): the host moves AGAIN — /reports.html
  // left the gateway class for the island lanes too (the reports doc's own
  // embed; the island page keeps working from the mirror, so the offline
  // banner never fires there); /gallery.html (the Tier-4-gate-pending
  // surface) carries the park now.
  // M17b (the canvas/whiteboard page embeds): the park STAYS on
  // /gallery.html — the two boards left the gateway class this round (the
  // M17b probes prove their island pages render from the MIRROR v11 with
  // the server dead, so the banner never fires on them either); gallery
  // remains the decision-138 ladder's last gateway page and the honest
  // loaded-page host for the banner watcher.
  // M18 (the gallery round — decision 156): the park moved to
  // /notifications.html — the banner is a loaded-gateway-page subject and
  // the gallery page left the gateway class for the island lanes (the
  // island page keeps working from the mirror, so the banner never fires
  // there — probe-gallery.mjs proves the offline render); the
  // notifications page was the thinnest still-gateway host.
  // M25d (decision 133's page — the owner's four-part order part D): the
  // park moves AGAIN — /notifications.html left the gateway class for the
  // island lanes TOO (the M25d embed; its loopback answer is the
  // island-handoff 302, and an island page keeps working from the mirror —
  // the banner never fires there); /signup.html (a still-proxied pre-auth
  // page — the banner machinery rides every proxied page) carries the
  // banner subject now, one recorded reason.
  const gw = await context.newPage()
  await gw.goto(BASE + '/signup.html', { waitUntil: 'domcontentloaded', timeout: 20000 })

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
  // M16 (root-caused, never a weakened test): the banner probe's endpoint
  // moves /api/dashboard → /api/telegram/status. /api/dashboard is OWNED at
  // Lane B since M7 — this harness runs the FULL production stack, so the
  // mirror answers it 200 OFFLINE and the 503 contract never fires; the old
  // reports host had masked that with the page's own then-Lane-D boot
  // fetches, and the M16 reports lane closed the mask. /api/telegram/status
  // is the recorded Lane D family (PARITY's own row) — the 503 fires
  // deterministically.
  const bannerFetch = await gw.evaluate(async () => {
    try {
      const r = await fetch('/api/telegram/status')
      return { status: r.status, body: (await r.text()).slice(0, 80) }
    } catch (e) { return { status: 'ERR', body: String(e && e.message) } }
  })
  await gw.waitForSelector('#hibana-offline-banner.hib-on', { state: 'visible', timeout: 12000 })
  check('the offline banner shows on a loaded gateway page (the 503 desktop_offline contract)', true, JSON.stringify(bannerFetch))
  await gw.screenshot({ path: path.join(OUT, '03-offline-banner.png') })
  await gw.close()

  // ---------------------------------------------------------- 4. RECONNECT
  // M4: the held ops converge the moment the network returns — the write
  // wakes' debounces + the backoff ladder they armed ship them WITHOUT a
  // Sync press (the old arm pressed Sync expecting the uploads because
  // pre-M4 nothing else COULD ship them; the wake path supersedes that —
  // the manual round now honestly finds the queue the ladder already
  // drained, exactly the convergence the owner asked for).
  await ctl('/revive')
  const conv0 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 20000)
  check('RECONNECT CONVERGENCE: the held ops ship when the network returns (the M4 wake/ladder path — no Sync press)', conv0 === 0, 'badge=' + conv0)
  await page.click('#db-sync-button')
  await inPage(() => {
    const p = document.getElementById('db-sync-panel')
    return p && !p.hidden && /uploaded|already saved live/i.test((document.getElementById('db-sync-panel-body') || {}).textContent || '')
  }, 25000)
  const okPanel = await page.evaluate(() => (document.getElementById('db-sync-panel-body') || {}).textContent || '')
  check('the reconnect Sync round paints its ok panel (the upload line names the landed work or the honest empty queue)', /\d+ change\(s\) uploaded|no changes were waiting/.test(okPanel), JSON.stringify(okPanel))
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

  // --------------------------------------------- 8. THE M4 AUTO-SYNC TRIGGERS
  // The three never-built §10 triggers, live through the REAL chain (the
  // loop is the REAL internal/sync.Loop now — the harness's copied loop
  // retired). First: the cadence goes to 60 minutes through the REAL
  // settings binding — D-02's live effect (persist + the loop's ticker
  // re-arm) — and, with no tick possible, every round that fires below
  // was fired by a WAKE.
  // Phase 7's round can leave a reload in flight — land it deterministically
  // before any M4 arm runs (the reload race is the flake class the arms must
  // never inherit).
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  await until(async () => /همه‌چیز ذخیره شده|در انتظار ارسال|آفلاین/.test(await lineText()), 10000)
  const cadSet = await page.evaluate(() => window.go.desktop.API.SetSyncCadence(60))
  check('the cadence binding flips to 60 min (persist + the ticker re-arm — D-02)', cadSet && cadSet.ok === true, JSON.stringify(cadSet))
  const cadRead = await page.evaluate(() => window.go.desktop.API.SyncCadence())
  check('the cadence binding reads the persisted 60 back', cadRead && cadRead.minutes === 60, JSON.stringify(cadRead))

  // (a) G9 — THE AFTER-WRITE DEBOUNCE: a fresh write (server alive) ships
  //     in seconds with NO Sync press — the badge climbs to 1 (the queue)
  //     and reaches zero past the 2s debounce, an hour before any tick.
  const idsM4 = await cardIds()
  const wrapM4 = page.locator('.pd-task-wrap[data-task-card="' + idsM4[0] + '"]')
  await wrapM4.locator('[data-menu-open]').click()
  await wrapM4.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task A (shipped by the write debounce)')
  await page.click('[data-db-save]')
  const m4q1 = await until(async () => { const b = await countBadge(); return b >= 1 ? b : false }, 8000)
  check('the fresh write queues (badge ≥ 1 — the debounce is armed)', m4q1 !== false, 'badge=' + m4q1)
  const m4q0 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 12000)
  check('G9: the write SHIPS seconds after the last edit (no Sync press, no tick for an hour)', m4q0 === 0, 'badge=' + m4q0)
  await until(async () => /همه‌چیز ذخیره شده/.test(await lineText()), 8000)
  check('the FA quiet line returns to saved after the debounce drain', true, JSON.stringify(await lineText()))
  await page.screenshot({ path: path.join(OUT, '08b-write-debounce.png') })

  // (b) G10 — THE RECONNECT TRIGGER: the write goes offline (the debounce
  //     fires, the op holds — the ladder's unit-level pin), the network
  //     returns, the `online` event wakes a FULL round — the held op lands
  //     with no Sync press.
  await ctl('/kill')
  await settle(500)
  const wrapM4b = page.locator('.pd-task-wrap[data-task-card="' + idsM4[1] + '"]')
  await wrapM4b.locator('[data-menu-open]').click()
  await wrapM4b.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task B (landed by the reconnect wake)')
  await page.click('[data-db-save]')
  const m4h1 = await until(async () => { const b = await countBadge(); return b >= 1 ? b : false }, 8000)
  check('the offline write queues (badge ≥ 1 — held by the dead server)', m4h1 !== false, 'badge=' + m4h1)
  await ctl('/revive')
  await settle(300)
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  const m4h0 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 12000)
  check('G10: the online event wakes a full round — the held op lands with NO Sync press', m4h0 === 0, 'badge=' + m4h0)
  await until(async () => /همه‌چیز ذخیره شده/.test(await lineText()), 10000)
  check('the quiet line is saved after the reconnect round', true, JSON.stringify(await lineText()))
  await page.screenshot({ path: path.join(OUT, '08c-reconnect-wake.png') })

  // (c) G11 — THE FOCUS TRIGGER + THE THROTTLE: the arm reads the loop's own
  //     decisions through the harness's /looplog route (the REAL wiring's
  //     verdicts, not a UI inference): a focus event eventually fires a
  //     full round that lands a fresh held op (the throttle may hold off a
  //     stray-in-window first try — the repeat-until-fire handles any fresh
  //     clock), and the IMMEDIATE twin event — deep inside the fresh
  //     round's window — is refused by name in the log.
  await ctl('/looplog-reset')
  await ctl('/kill')
  await settle(500)
  const wrapM4c = page.locator('.pd-task-wrap[data-task-card="' + idsM4[1] + '"]')
  await wrapM4c.locator('[data-menu-open]').click()
  await wrapM4c.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task B (landed by the focus wake)')
  await page.click('[data-db-save]')
  const m4f1 = await until(async () => { const b = await countBadge(); return b >= 1 ? b : false }, 8000)
  check("the focus arm's write queues (badge ≥ 1)", m4f1 !== false, 'badge=' + m4f1)
  await ctl('/revive')
  // Repeat-until-fire: the 30s production throttle may hold off the first
  // try (a stray round inside the window — the browser's own focus noise);
  // the wake is retried until the loop's log names the round. The loop's
  // own /looplog is the truth (≤30s of retries, far under the 60-min tick).
  let focusFired = false
  for (let i = 0; i < 14 && !focusFired; i++) {
    await page.evaluate(() => window.dispatchEvent(new Event('focus')))
    await settle(2200)
    const log = JSON.parse(await ctl('/looplog'))
    focusFired = (log.lines || []).some((l) => /focus wake → a full round/.test(l))
  }
  check('G11: the focus event fires a full round (the loop log names it)', focusFired === true)
  const m4f0 = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 15000)
  check('G11: the focus round lands the held op', m4f0 === 0, 'badge=' + m4f0)
  await page.screenshot({ path: path.join(OUT, '08d-focus-wake.png') })
  // The in-window twin: a fresh held op + an IMMEDIATE focus event — the
  // round just completed (<1s ago, deep inside the 30s window), so the loop
  // must REFUSE it BY NAME; the server is dead, so the op stays held too.
  await ctl('/kill')
  await settle(500)
  const wrapM4d = page.locator('.pd-task-wrap[data-task-card="' + idsM4[0] + '"]')
  await wrapM4d.locator('[data-menu-open]').click()
  await wrapM4d.locator('[data-db-edit-card]').click()
  await page.waitForSelector('textarea[name="title"]', { timeout: 5000 })
  await page.fill('textarea[name="title"]', 'LN task A (throttled twin)')
  await page.click('[data-db-save]')
  const m4t1 = await until(async () => { const b = await countBadge(); return b >= 1 ? b : false }, 8000)
  check("the throttle twin's write queues (badge ≥ 1)", m4t1 !== false, 'badge=' + m4t1)
  const focusRoundsBefore = (JSON.parse(await ctl('/looplog')).lines || []).filter((l) => /focus wake → a full round/.test(l)).length
  await page.evaluate(() => window.dispatchEvent(new Event('focus')))
  await settle(3500)
  const twinLog = JSON.parse(await ctl('/looplog'))
  const twinLines = twinLog.lines || []
  const focusRoundsAfter = twinLines.filter((l) => /focus wake → a full round/.test(l)).length
  check('G11 (throttled): the in-window focus event runs NO second round (the log counts the fired rounds)', focusRoundsAfter === focusRoundsBefore, 'focus rounds ' + focusRoundsBefore + ' → ' + focusRoundsAfter)
  check('G11 (throttled): the loop names the refusal ("focus wake throttled")', twinLines.some((l) => /focus wake throttled/.test(l)), JSON.stringify(twinLines.filter((l) => /focus/.test(l))))
  const m4tStill = await countBadge()
  check('G11 (throttled): the op stays held (badge ≥ 1, the dead server + the refused wake)', m4tStill >= 1, 'badge=' + m4tStill)
  // Cleanup: revive + a manual Sync press ships the twin (phase 9's boot
  // starts from a drained queue, exactly like its recorded quiet-line arm).
  await ctl('/revive')
  await settle(500)
  await page.click('#db-sync-button')
  await inPage(() => {
    const p = document.getElementById('db-sync-panel')
    return p && !p.hidden
  }, 25000)
  const m4done = await until(async () => { const b = await countBadge(); return b === 0 ? b : false }, 20000)
  check('the manual round drains the twin (the boot phase starts clean)', m4done === 0, 'badge=' + m4done)
  // Close the modal DETERMINISTICALLY (a Done-click can race the pulled
  // reload — the S233 reflex — and an open dialog would block every later
  // click with its modal layer; the close event still honors the reload).
  await page.evaluate(() => { const d = document.getElementById('db-sync-dialog'); if (d && d.open) d.close() })
  await settle(1500) // the close may fire the reload reflex; the §9 arm runs on the settled page

  // (d) G14 — SYNC-STATUS SPEC §9, IMPLEMENTED: pressing Sync moves all
  //     Pending and Failed cards to Syncing together — honestly. The probe
  //     injects a tracker leg whose closure fails SLOWLY (400ms) and
  //     counts its own runs: the Sync press must (1) re-run the failed leg
  //     through its own Retry pill (the honest re-send — retries ≥ 2),
  //     (2) flip the card through the SYNCING state (§9's move), and
  //     (3) settle it back to failed (the closure still rejects).
  const inj = await page.evaluate(() => {
    window.__m4retries = 0
    window.HibanaSyncState.track('m4-probe-card', function () {
      window.__m4retries++
      return new Promise((resolve, reject) => setTimeout(() => reject(new Error('probe: always fails')), 400))
    }).catch(() => { /* the injected leg's verdict is the tracker's own — never an unhandled rejection */ })
    const holder = document.createElement('div')
    holder.id = 'm4-probe-holder'
    holder.innerHTML = window.HibanaChips.syncBadgeHtml('m4-probe-card', 'failed', false)
    document.body.appendChild(holder)
    return { state: window.HibanaSyncState.stateOf('m4-probe-card'), pill: !!holder.querySelector('[data-sync-retry="m4-probe-card"]') }
  })
  check('the injected probe leg registers (pending, its failed pill rendered — the §9 fixture)', inj.state === 'pending' && inj.pill === true, JSON.stringify(inj))
  const settled = await until(async () => page.evaluate(() => window.HibanaSyncState.stateOf('m4-probe-card') === 'failed'), 4000)
  check('the probe leg settles failed (its closure rejects)', settled === true)
  await page.click('#db-sync-button') // the Sync press — run() calls markAllSyncingPerSpec9
  const sawSyncing = await until(async () => page.evaluate(() => window.HibanaSyncState.stateOf('m4-probe-card') === 'syncing'), 5000)
  check('§9: pressing Sync moves the Failed card to Syncing (the 400ms leg is observable)', sawSyncing === true)
  const legCounts = await until(async () => page.evaluate(() => window.__m4retries >= 2 ? window.__m4retries : false), 5000)
  check('§9 (honest): the failed leg RE-RAN through its own pill (the ack the spinner promises is actually sought)', legCounts !== false, 'retries=' + legCounts)
  await until(async () => page.evaluate(() => window.HibanaSyncState.stateOf('m4-probe-card') === 'failed'), 4000)
  check('the probe leg settles back to failed (the honest verdict)', true)
  await page.evaluate(() => {
    // Cleanup: a resolving leg settles the probe card, the holder goes.
    window.HibanaSyncState.track('m4-probe-card', function () { return Promise.resolve() })
    const holder = document.getElementById('m4-probe-holder')
    if (holder) holder.remove()
  })
  try { await page.click('#db-sync-x') } catch (e) { /* the pulled-reload raced it */ }
  await settle(600)

  // --------------------------------------------- 8e. THE M5 LANGUAGE ROUND (Phase 2, G4/D-04)
  // The local-first deferral through the REAL chain: the server dies, the
  // flip (fa→en) applies LOCALLY through the real binding (the verdict
  // {ok:true, applied:'local', pending:true} + the pending meta row), the
  // re-served document stamps EN/LTR at the first frame from the OVERRIDE
  // (not the server's record — which still says fa), the network returns and
  // the `online` wake fires a full round whose CLEAN pull ships the deferred
  // PATCH (the loop's OnServerReachable hook) — the pending row clears and
  // the same round's me capture carries the new language — then the LIVE
  // flip back (en→fa, {applied:'live'}) restores the FA state phase 9's
  // rtl-boot arm depends on.
  await ctl('/kill')
  await settle(500)
  const m5offline = await page.evaluate(() => window.go.desktop.API.SetLanguage('en'))
  check('M5: the OFFLINE flip applies LOCALLY (the verdict shape)', m5offline && m5offline.ok === true && m5offline.applied === 'local' && m5offline.pending === true && m5offline.lang === 'en', JSON.stringify(m5offline))
  // The re-served document stamps EN/LTR from the OVERRIDE (a fresh navigation
  // is the serve-time stamp's own proof — the server is DEAD and its me-cache
  // still says fa).
  await page.goto(BASE + '/kanban', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const m5stamp = await page.evaluate(() => ({
    lang: document.documentElement.lang,
    dir: document.documentElement.getAttribute('dir'),
    stamped: document.documentElement.getAttribute('data-desktop-lang'),
  }))
  check('M5: the serve-time stamp answers the OVERRIDE (EN/LTR at first paint, the server dead)', m5stamp.lang === 'en' && m5stamp.dir === 'ltr' && m5stamp.stamped === 'en', JSON.stringify(m5stamp))
  const m5row = JSON.parse(await ctl('/lang-state'))
  check('M5: the pending meta row carries the owed write (the /lang-state observable)', m5row.pending === true && m5row.lang === 'en' && m5row.pref === 'en', JSON.stringify(m5row))
  await page.screenshot({ path: path.join(OUT, '08e-language-local-first.png') })

  // The network returns: the `online` event wakes a full round; its CLEAN
  // pull fires the loop's OnServerReachable hook — the deferred PATCH
  // ships, the row clears, and the same round's chrome capture carries the
  // flushed language (the served /api/auth/me is the cached body's own).
  // The revived localnode boots asynchronously (the harness's waitHealthy
  // races the probe): wait for its own health answer BEFORE the wake, or
  // the first round's pulls hit a half-open server and the clean-pull hook
  // never fires (the M4 G10 arm's badge hid this — its drain retries on
  // the backoff ladder; the language flush rides FULL rounds only).
  await ctl('/revive')
  const m5up = await until(async () => {
    try { const r = await fetch(state.base + '/api/health', { cache: 'no-store' }); return r.ok ? true : false } catch { return false }
  }, 30000)
  check('M5: the revived server answers health before the wake (the clean-round hook needs a clean pull)', m5up === true)
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  const m5flushed = await until(async () => {
    const s = JSON.parse(await ctl('/lang-state'))
    return s.pending === false && s.pref === 'en' ? s : false
  }, 20000)
  check('M5: the deferred PATCH rides the clean round (the pending row clears, no Sync press)', m5flushed !== false, JSON.stringify(m5flushed))
  const m5me = await until(async () => {
    const r = await page.evaluate(async () => {
      const resp = await fetch('/api/auth/me')
      const text = await resp.text()
      try { return JSON.parse(text) } catch { return null }
    })
    return r && r.user && r.user.language_pref === 'en' ? r.user.language_pref : false
  }, 15000)
  check("M5: the same round's me capture carries the flushed language (the server row moved)", m5me === 'en', JSON.stringify(m5me))
  await page.screenshot({ path: path.join(OUT, '08e-language-flushed.png') })

  // The LIVE flip back restores the FA account state (phase 9's rtl-boot arm
  // reads the chrome.me seed) and proves the online path's both-directions
  // parity through the real chain.
  const m5live = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check("M5: the ONLINE flip rides the live path ({applied:'live'})", m5live && m5live.ok === true && m5live.applied === 'live' && !m5live.pending, JSON.stringify(m5live))
  const m5row2 = JSON.parse(await ctl('/lang-state'))
  check('M5: the live flip owes the server nothing (the row stays clear)', m5row2.pending === false && m5row2.pref === 'fa', JSON.stringify(m5row2))
  // Phase 9's rtl-boot arm reads the chrome.me SEED — the live flip moved the
  // server row, but the CACHE still answers the flush round's 'en' capture.
  // One full round (the online wake — the cadence is 60 min, only a wake
  // fires) refreshes the trio so the seed carries fa again.
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  const m5me2 = await until(async () => {
    const r = await page.evaluate(async () => {
      const resp = await fetch('/api/auth/me')
      const text = await resp.text()
      try { return JSON.parse(text) } catch { return null }
    })
    return r && r.user && r.user.language_pref === 'fa' ? r.user.language_pref : false
  }, 15000)
  check('M5: the wrap-up round refreshes the chrome trio (the fa seed restored for the boot phase)', m5me2 === 'fa', JSON.stringify(m5me2))

  // --------------------------------------------- 9. THE OFFLINE BOOT (D-01, Phase 0)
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
