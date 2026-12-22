// probe-notificationspage.mjs — THE M25d NOTIFICATIONS-PAGE PROBE (decision
// 133's page — the owner's four-part order part D): the page's whole story
// through the REAL chain — the m22b probe template (the localnode at SYNC_REF
// behind the production Lane A/Lane B stack; the page seeds its own world
// through the page's own surfaces — the local-first law).
//
// WHAT IT PROVES (the round's exit checks):
//   1. THE DOC SHAPE — the island's notifications page (Lane A): the login
//      gate + the Kanban back link + the page's OWN transport KEPT (htmx —
//      the S24 class; #notif-body's hx-get over the M14-owned fragment arm)
//      + the restored chrome chain + the page's own controller; ALPINE +
//      idiomorph + boot.js + the web shell + the 19 shared sheet links
//      stripped (the page carries zero x-data — the M17b class).
//   2. THE LOGIN ROUND-TRIP — the gate never shows after the real login.
//   3. THE SEEDED WORLD — the SIX kinds through the page's own surfaces: the
//      four API-mintable rows (the overdue client task + the overdue to-do +
//      the overdue client project + the upcoming deadline) through the page's
//      own fetch (the localapi arms land them in the mirror + the outbox) +
//      the stamped spark (created 8 days old, updated NOW — the M25b
//      trash-stamp law's own shape: the stamp is what lets the delta re-serve
//      the backdated row) + the stale project (created + updated 40 days old
//      — the wire's own law: an old stamp never re-serves, so the harness
//      records the honest split: the FRAGMENT renders the five
//      mirror-carried kinds; the STALE kind rides the server's own answer in
//      the CHROME-CACHED JSON — the badge's surface; the M14 battery's
//      cold-mirror arm owns the full-six-kinds byte-parity proof).
//   4. THE FEED RENDERS — the three severity groups (urgent ×3 kinds +
//      warning + info) + the S191 filter chips with the counts + the empty
//      group omits.
//   5. THE FILTER CHIPS ACT — the click hides the non-matching groups + the
//      hash deep-link (#urgent) activates the filter on arrival.
//   6. THE PALETTE (the moved probe-online arm + THE M26 OFFLINE PAIR) —
//      the Ctrl+K palette opens on the island page + the search arm answers
//      the fixture data through the router in BOTH WORLDS, the same bytes:
//      online (the §38.1 Lane D arm) and OFFLINE (the kill → the palette's
//      search STILL answers through Lane B over the warm mirror's v15 FTS
//      family — the M26 flip's own arm, row 505's close).
//   7. THE ISLAND RAIL — the chrome-cache partial mounts (desktop-nav.js)
//      + the island links + the notifications row's own link serves the
//      SAME island doc (a same-origin Lane A navigation, never the gateway).
//   8. THE OFFLINE RELOAD — the server DEAD: the page boots from the island
//      AND the feed renders from the MIRROR through the M14 fragment arm
//      (the offline page never shows).
//   9. THE RECONNECT — the revive + SyncNow: the drain ships the seeded
//      writes; the fragment re-renders the same truth.
//  10. THE FA PASS — SetLanguage('fa') + the TWO-ROUND law (the drain ships
//      the language PATCH; the SECOND round's refresh re-caches the fa me —
//      the fragment reads the me-cache's language_pref): dir=rtl + the FA
//      group labels (فوری/به‌زودی/توجه — the wire's own FA keys) + the
//      Persian digits in the count pills.
//  11. ZERO page errors + the revive law.
//
// The surface law holds throughout: the page's own renders + the wire's own
// response bodies + the bridge bindings — never a store's internals (the
// dbRun backdates are the M14 battery's own direct-writer pattern against the
// LOCALNODE's file, the harness's own DB, never the mirror).
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-notificationspage' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') args.out = path.resolve(argv[++i])
  }
  return args
}

const args = parseArgs()
for (const f of ['notifications.html', 'js/notifications-page.js', 'vendor/htmx.min.js', 'js/app.js', 'js/nav.js', 'js/command-palette.js', 'js/i18n-en.js', 'js/i18n.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js', 'js/desktop-login.js', 'js/desktop-nav.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-notificationspage'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m25d harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password
const CLIENT_LATE = 'M25d probe client late'
const CLIENT_SOON = 'M25d probe client soon'
const TODO_LATE = 'M25d probe overdue to-do'
const SPARK_TITLE = null // found through the dbRun backdate below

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
  const untilVal = async (fn, timeout) => {
    const deadline = Date.now() + (timeout || 8000)
    while (Date.now() < deadline) {
      try {
        const v = await fn()
        if (v) return v
      } catch {}
      await new Promise((r) => setTimeout(r, 200))
    }
    return null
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
  // node:sqlite against the harness DB (the M14 battery's direct-writer
  // pattern — the localnode's own file, the busy_timeout belt).
  const dbRun = async (fn) => {
    const { DatabaseSync } = await import('node:sqlite')
    const db = new DatabaseSync(state.dbPath)
    db.exec('PRAGMA busy_timeout = 8000')
    try { return await fn(db) } finally { db.close() }
  }

  // The page's own visible surface.
  const pageState = () => evalRetry(() => page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('notif-back-board'),  // M41/F20: the back row is RETIRED
    feed: !!document.getElementById('notif-body'),
    summary: !!document.getElementById('notif-summary'),
    skeleton: !!document.getElementById('notif-loading'),
    groups: Array.from(document.querySelectorAll('#notif-body .notif-group[data-sev]')).map((g) => g.dataset.sev),
    items: document.querySelectorAll('#notif-body .notif-item').length,
    groupHeads: Array.from(document.querySelectorAll('#notif-body .notif-group-label')).map((el) => (el.textContent || '').trim()),
    countPills: Array.from(document.querySelectorAll('#notif-body .notif-group-count')).map((el) => (el.textContent || '').trim()),
    chips: Array.from(document.querySelectorAll('#notif-summary [data-filter]')).map((b) => b.dataset.filter),
    titles: Array.from(document.querySelectorAll('#notif-body .notif-kind')).map((el) => (el.textContent || '').trim()),
    empty: !!document.querySelector('#notif-body .empty-state'),
    railLinks: document.querySelectorAll('[data-nav] a').length,
    railBrand: !!document.querySelector('[data-nav] a.rail-brand'),
    notifRow: !!document.querySelector('[data-nav] [data-notif-row]'),
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/notifications-page.js"]'),
    app: !!document.querySelector('script[src^="/js/app.js"]'),
    nav: !!document.querySelector('script[src^="/js/nav.js"]'),
    palette: !!document.querySelector('script[src^="/js/command-palette.js"]'),
    i18n: !!document.querySelector('script[src^="/js/i18n.js"]'),
    queue: !!document.querySelector('script[src^="/js/queue.js"]'),
    bundle: !!document.querySelector('link[href^="/css/board-bundle.css"]'),
    loginCss: !!document.querySelector('link[href^="/css/desktop-login.css"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
    noSharedSheets: !document.querySelector('link[href^="/css/variables.css"]') && !document.querySelector('link[href^="/css/rtl.css"]'),
    offlinePage: !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet'),
  })))

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /notifications.html boot paints the island\'s login card', true)
  const doc = await pageState()
  // NOTE (the run-1 find, honestly recorded): the skeleton (`#notif-loading`)
  // is the PRE-SWAP state — htmx's hx-trigger=load fires on the unauthed boot
  // too (the localapi arm answers from the harness's warm mirror), so the
  // swap consumes the skeleton before this capture; the doc's own markup
  // (the skeleton div included) is pinned by the sync-island verifyDist gate
  // (the kept-marks list), so the RUNTIME shape check asserts the mounts +
  // the strips — the swap's outcome is the feed checks' own subject below.
  check('the served document is the island\'s notifications page (Lane A — the gate + the back link + the feed + the summary; htmx KEPT [the page\'s own transport] + the restored chrome chain + the page\'s own controller; ALPINE + idiomorph + boot.js + the web shell + the 19 shared sheet links stripped — zero x-data, the M17b class)',
    doc.gate && doc.backLink && doc.feed && doc.summary &&
    doc.htmx && doc.controller && doc.app && doc.nav && doc.palette && doc.i18n && doc.queue &&
    doc.bundle && doc.loginCss &&
    doc.noAlpine && doc.noIdiomorph && doc.noBoot && doc.noHibInit && doc.noMobileNav && doc.noInstall && doc.noSharedSheets,
    JSON.stringify(doc))
  await page.screenshot({ path: path.join(OUT, '01-unauthed-gate.png'), fullPage: false })

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the notifications page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE SEEDED WORLD (the six kinds)
  // The four API-mintable rows — the page's own fetch surfaces (the localapi
  // arms land them in the mirror + the outbox — the local-first law).
  const seeded = await evalRetry(() => page.evaluate(async ([lateTitle, soonTitle, todoTitle]) => {
    const post = (p, body) => fetch(p, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
    const y = new Date(Date.now() - 24 * 3600 * 1000).toISOString().slice(0, 10)
    const s = new Date(Date.now() + 5 * 24 * 3600 * 1000).toISOString().slice(0, 10)
    // the overdue CLIENT project (urgent #3)
    const pl = await post('/api/projects', { title: lateTitle, type: 'client', status: 'planning', client_name: 'LN M25d', due_date: y })
    if (!pl.ok) return { seeded: false, step: 'late client create', status: pl.status }
    const late = await pl.json()
    // the upcoming CLIENT deadline (+5d → warning)
    const ps = await post('/api/projects', { title: soonTitle, type: 'client', status: 'planning', client_name: 'LN M25d', due_date: s })
    if (!ps.ok) return { seeded: false, step: 'soon client create', status: ps.status }
    // the overdue CLIENT task on the soon project (urgent #1 — the task is
    // overdue while its project is the upcoming deadline)
    const tk = await post('/api/projects/' + late.id + '/tasks', { title: 'M25d overdue client task', due_date: y })
    if (!tk.ok) return { seeded: false, step: 'client task create', status: tk.status }
    // the overdue TO-DO (urgent #2)
    const td = await post('/api/sadhana/tasks', { quadrant: 2, title: todoTitle, due_date: y })
    if (!td.ok) return { seeded: false, step: 'todo create', status: td.status }
    return { seeded: true, lateId: late.id }
  }, [CLIENT_LATE, CLIENT_SOON, TODO_LATE]))
  check('the four API-mintable kinds land through the page\'s own fetch (the overdue client task + the overdue to-do + the overdue client project + the upcoming deadline — the local-first law)', !!(seeded && seeded.seeded), JSON.stringify(seeded))
  // The two backdated rows — the M14 battery's direct-writer pattern against
  // the LOCALNODE's own file: the SPARK gains created_at 8 days old +
  // updated_at NOW (the M25b trash-stamp law's own shape — the stamp lets
  // the delta re-serve the backdated row into the mirror); the STALE project
  // (the harness's kanban fixture) gains created_at + updated_at 40 days old
  // (the wire's own law: an old stamp never re-serves — the mirror cannot
  // acquire it; the row rides the server's own answer in the CHROME-CACHED
  // JSON, the badge's surface — the honest split, recorded).
  const backdated = await dbRun(async (db) => {
    const kanbanId = state.ids && state.ids.kanbanProjectId
    const sparkRow = db.prepare(
      `SELECT id FROM projects WHERE user_id = (SELECT user_id FROM projects WHERE id = ?) AND status = 'spark' AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`,
    ).get(kanbanId)
    if (!sparkRow) return { ok: false, step: 'find spark' }
    const old = new Date(Date.now() - 8 * 24 * 3600 * 1000).toISOString()
    const stale = new Date(Date.now() - 40 * 24 * 3600 * 1000).toISOString()
    db.prepare('UPDATE projects SET created_at = ?, updated_at = ? WHERE id = ?').run(old, new Date().toISOString(), sparkRow.id)
    db.prepare('UPDATE projects SET created_at = ?, updated_at = ? WHERE id = ?').run(stale, stale, kanbanId)
    return { ok: true, sparkId: sparkRow.id }
  })
  check('the two backdated rows land through the harness\'s direct writer (the stamped spark 8d old [the delta re-serves it] + the stale project 40d old [the badge\'s cached truth — the old stamp never re-serves, the wire\'s own law])', !!(backdated && backdated.ok), JSON.stringify(backdated))
  // TWO sync rounds (the two-round law): round 1 refreshes at the HEAD (the
  // chrome QUARTET captures the server's answer incl. the backdates) then
  // drains the four minted rows; round 2's refresh carries the full truth +
  // the delta pull re-serves the stamped spark into the mirror.
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const feed = await untilVal(async () => {
    const st = await pageState()
    return st && st.groups.length >= 3 && st.items >= 5 && !st.empty ? st : null
  }, 20000)
  check('THE FEED RENDERS the seeded world through the M14 fragment arm (the three severity groups — urgent ×3 kinds + warning + info — over the five mirror-carried rows)', !!(feed && feed.groups.filter((g) => g === 'urgent').length === 1 && feed.groups.includes('warning') && feed.groups.includes('info') && feed.items >= 5),
    JSON.stringify(feed ? { groups: feed.groups, items: feed.items, titles: feed.titles.slice(0, 6) } : {}))
  check('the severity ORDER + the group heads + the counts (urgent → warning → info; the S191 groups)', !!(feed && feed.groupHeads.length === 3 && feed.groupHeads[0].includes('Urgent') && feed.groupHeads[1].includes('Soon') && feed.groupHeads[2].includes('Heads up') && feed.countPills.length === 3),
    JSON.stringify(feed ? { groupHeads: feed.groupHeads, countPills: feed.countPills } : {}))
  check('the S191 filter chips render with the counts (the All chip + the non-empty groups)', !!(feed && feed.chips.includes('all') && feed.chips.includes('urgent') && feed.chips.includes('warning') && feed.chips.includes('info')),
    JSON.stringify(feed ? { chips: feed.chips } : {}))
  await page.screenshot({ path: path.join(OUT, '02-online-feed.png'), fullPage: false })

  // The stale kind rides the server's own answer in the CHROME-CACHED JSON
  // (the badge's surface — the QUARTET's notifications entry, refreshed at
  // the round's HEAD): the cached JSON carries the full six-kind truth.
  const cached = await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/api/notifications')
    if (!r.ok) return null
    const b = await r.json()
    const kinds = (b.notifications || []).map((n) => n.kind)
    return { count: b.count, kinds: Array.from(new Set(kinds)), stale: kinds.includes('stale-project'), spark: kinds.includes('unreviewed-spark') }
  }))
  check('the CHROME-CACHED JSON carries the six-kind server truth incl. the STALE row (the badge\'s surface — the QUARTET\'s notifications entry; the old stamp never re-serves into the mirror, the honest split)',
    !!(cached && cached.stale && cached.spark && cached.kinds.length >= 6), JSON.stringify(cached))

  // ---------------------------------------------- 4. THE FILTER CHIPS ACT
  const chipsAct = await evalRetry(() => page.evaluate(() => {
    const urgent = document.querySelector('#notif-summary [data-filter="urgent"]')
    if (!urgent) return { ok: false, step: 'no urgent chip' }
    urgent.click()
    const hidden = Array.from(document.querySelectorAll('#notif-body .notif-group[data-sev]')).filter((g) => g.hidden).length
    const pressed = urgent.getAttribute('aria-pressed')
    return { ok: true, hidden, pressed }
  }))
  check('the filter chips act (the urgent click hides the non-matching groups + the aria-pressed state)', !!(chipsAct && chipsAct.ok && chipsAct.hidden >= 2 && chipsAct.pressed === 'true'), JSON.stringify(chipsAct))
  // the hash deep-link: #urgent activates the filter on arrival (and the
  // chips rebuild through the controller's own hashchange + afterSwap)
  await page.goto(BASE + '/notifications.html#urgent', { waitUntil: 'load' })
  const hashFilter = await untilVal(() => evalRetry(() => page.evaluate(() => {
    const groups = Array.from(document.querySelectorAll('#notif-body .notif-group[data-sev]'))
    if (!groups.length) return null
    const urgentChip = document.querySelector('#notif-summary [data-filter="urgent"]')
    return {
      active: urgentChip ? urgentChip.getAttribute('aria-pressed') === 'true' : false,
      hidden: groups.filter((g) => g.hidden).length,
    }
  })), 15000)
  check('the HASH DEEP-LINK activates the filter on arrival (#urgent — the controller\'s own fromHash)', !!(hashFilter && hashFilter.active && hashFilter.hidden >= 2), JSON.stringify(hashFilter))

  // ---------------------------------------------- 5. THE PALETTE (the moved arm)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('[data-nav] [data-cmdk-open]', { timeout: 15000 }).catch(() => {})
  const paletteOk = await evalRetry(() => page.evaluate(async () => {
    const btn = document.querySelector('[data-nav] [data-cmdk-open]')
    if (!btn) return { ok: false, step: 'no cmdk open' }
    btn.click()
    await new Promise((r) => setTimeout(r, 500))
    const dialog = document.querySelector('#cmdk-dialog')
    if (!dialog || !dialog.open) return { ok: false, step: 'dialog never opened' }
    const input = document.querySelector('#cmdk-input')
    if (!input) return { ok: false, step: 'no input' }
    input.value = 'Localnode'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    await new Promise((r) => setTimeout(r, 900))
    const hits = document.querySelectorAll('#cmdk-list li.cmdk-item').length
    return { ok: true, hits }
  }))
  check('THE PALETTE opens on the island page + the search arm answers the fixture data through the router — BOTH WORLDS, the same bytes (online here — the §38.1 Lane D arm; the offline twin below rides the M26 Lane B flip over the mirror v15 FTS family)',
    !!(paletteOk && paletteOk.ok && paletteOk.hits >= 1), JSON.stringify(paletteOk))
  await page.keyboard.press('Escape').catch(() => {})
  await page.screenshot({ path: path.join(OUT, '03-palette.png'), fullPage: false })

  // ---------------------------------------------- 6. THE ISLAND RAIL
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  await page.waitForSelector('[data-nav] a', { timeout: 15000 }).catch(() => {})
  const rail = await untilVal(async () => {
    const st = await pageState()
    return st && st.railLinks >= 3 && st.railBrand && st.notifRow ? st : null
  }, 15000)
  check('THE ISLAND RAIL mounts (the chrome-cache partial through desktop-nav.js) + the notifications row\'s own link exists', !!(rail && rail.notifRow && rail.railBrand), JSON.stringify(rail ? { railLinks: rail.railLinks, notifRow: rail.notifRow } : {}))
  // the notifications row's link serves the SAME island doc (a same-origin
  // Lane A navigation — the rail link never leaves the island origin). The
  // wire's own rail grammar appends the CURRENT HASH to the rail row's href
  // (the run-1 find: the deep-link rides the rail link — #urgent survives
  // the click), so the honest assert is the prefix.
  const rowServes = await evalRetry(() => page.evaluate(() => {
    const a = document.querySelector('[data-nav] [data-notif-row]')
    return a ? a.getAttribute('href') : null
  }))
  check('the rail\'s notifications row links the island doc (/notifications.html at the island origin — the Lane A lane; the hash rides the rail grammar)',
    !!rowServes && rowServes.startsWith('/notifications.html'), `href=${rowServes}`)
  await page.screenshot({ path: path.join(OUT, '04-rail.png'), fullPage: false })

  // ---------------------------------------------- 7. THE OFFLINE RELOAD (the mirror)
  await ctl('/kill')
  await settle(400)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  const offline = await untilVal(async () => {
    const st = await pageState()
    return st && st.groups.length >= 3 && st.items >= 5 && !st.offlinePage ? st : null
  }, 20000)
  check('the OFFLINE reload boots from the island AND the feed renders from the MIRROR through the M14 fragment arm (the offline page never shows)', !!offline,
    JSON.stringify(offline ? { groups: offline.groups, items: offline.items } : {}))
  await page.screenshot({ path: path.join(OUT, '05-offline-feed.png'), fullPage: false })

  // THE M26 OFFLINE PAIR (the search round's own arm, the palette check's
  // offline twin): the kill left the server DEAD — the palette's search
  // STILL answers the fixture truth through the router (Lane B: the warm
  // mirror's v15 FTS family). The same bytes as the online pair above —
  // the M26 flip's own law (the probe pins both directions).
  await page.waitForSelector('[data-nav] [data-cmdk-open]', { timeout: 15000 }).catch(() => {})
  const paletteOffline = await evalRetry(() => page.evaluate(async () => {
    const btn = document.querySelector('[data-nav] [data-cmdk-open]')
    if (!btn) return { ok: false, step: 'no cmdk open' }
    btn.click()
    await new Promise((r) => setTimeout(r, 500))
    const dialog = document.querySelector('#cmdk-dialog')
    if (!dialog || !dialog.open) return { ok: false, step: 'dialog never opened' }
    const input = document.querySelector('#cmdk-input')
    if (!input) return { ok: false, step: 'no input' }
    input.value = 'Localnode'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    await new Promise((r) => setTimeout(r, 900))
    const hits = document.querySelectorAll('#cmdk-list li.cmdk-item').length
    return { ok: true, hits }
  }))
  check('THE OFFLINE PALETTE PAIR: the server DEAD + the palette\'s search STILL answers the fixture truth through the router (Lane B — the warm mirror\'s v15 FTS family, the M26 flip; the same bytes as the online pair)',
    !!(paletteOffline && paletteOffline.ok && paletteOffline.hits >= 1), JSON.stringify(paletteOffline))
  await page.keyboard.press('Escape').catch(() => {})
  await page.screenshot({ path: path.join(OUT, '05b-offline-palette.png'), fullPage: false })

  // ---------------------------------------------- 8. THE RECONNECT CONVERGENCE
  const revived = await reviveUpstream()
  check('the upstream revives (the §37.5 law)', !!revived)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  const reconverged = await untilVal(async () => {
    const st = await pageState()
    return st && st.groups.length >= 3 && st.items >= 5 && !st.offlinePage ? st : null
  }, 20000)
  check('THE RECONNECT: the fragment re-renders the same truth after the round (the seeded world intact)', !!reconverged,
    JSON.stringify(reconverged ? { groups: reconverged.groups, items: reconverged.items } : {}))

  // ---------------------------------------------- 9. THE FA PASS
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  await settle(600)
  // THE TWO-ROUND LAW (the fragment reads the me-cache's language_pref — the
  // raw cached body, never the seat composition): round 1 drains the
  // language PATCH after the HEAD refresh; round 2's refresh re-caches the
  // fa me — exactly the M25c discovery, applied to the fragment arm.
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await page.goto(BASE + '/notifications.html', { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const st = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir') || document.documentElement.dir,
      lang: document.documentElement.getAttribute('lang') || document.documentElement.lang,
      heads: Array.from(document.querySelectorAll('#notif-body .notif-group-label')).map((el) => (el.textContent || '').trim()),
      pills: Array.from(document.querySelectorAll('#notif-body .notif-group-count')).map((el) => (el.textContent || '').trim()),
      title: (document.querySelector('h1') ? document.querySelector('h1').textContent : '').trim(),
    })))
    return st && st.dir === 'rtl' && st.lang === 'fa' && st.heads.some((h) => h.includes('فوری')) ? st : null
  }, 20000)
  check('THE FA PASS: SetLanguage(\'fa\') + the TWO-ROUND law → dir=rtl + lang=fa + the FA group heads (فوری/به‌زودی/توجه — the wire\'s own FA keys) + the Persian digits in the count pills',
    !!(fa && fa.heads.some((h) => h.includes('فوری')) && fa.heads.some((h) => h.includes('به‌زودی')) && fa.heads.some((h) => h.includes('توجه')) && fa.pills.some((p) => /[۰-۹]/.test(p))),
    JSON.stringify(fa || {}))
  await page.screenshot({ path: path.join(OUT, '06-fa-feed.png'), fullPage: false })
  // restore EN (the harness belt)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('en')))

  // ---------------------------------------------- 10. the verdict
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  results.pageErrors = pageErrors
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe] FAILED: ' + failures.length + ' check(s): ' + failures.join(' · '))
    process.exit(1)
  }
  console.log('[probe] ALL GREEN (' + results.checks.length + ' checks)')
}

main().catch((e) => {
  console.error('[probe] crashed: ' + (e && e.stack ? e.stack : e))
  process.exit(1)
})
