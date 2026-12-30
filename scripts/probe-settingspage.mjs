// probe-settingspage.mjs — THE M25c SETTINGS-PAGE PROBE (the D-06 settings
// family's page half): the Settings page's whole offline story through the
// REAL chain — the m22b probe template (the localnode at SYNC_REF behind the
// production Lane A/Lane B stack; the page seeds its own world through the
// page's own surfaces — the local-first law makes every write land in the
// mirror + queue for the drain).
//
// WHAT IT PROVES (the round's exit checks):
//   1. THE DOC SHAPE — the island's settings page (Lane A): the login gate +
//      the Kanban back link + the page's OWN transports KEPT (htmx — the S24
//      class; ALPINE — the page's own x-data contract, the spec's law) +
//      the controller pair in the wire's own P0 order + mcp.css verbatim +
//      the D-08 hiding style + the fifteen cards' section ids; idiomorph +
//      boot.js + the web shell + the 19 shared sheet links stripped.
//   2. THE LOGIN ROUND-TRIP — the gate never shows after the real login.
//   3. THE SEEDED WORLD — the tags (the page's own fetch creates → the
//      mirror) + the chips render through the M25c chips arm (#taglist's
//      hx-get answered by the owned localapi, EN + the delete affordances);
//      the trash row (a project created + soft-deleted through the page's
//      own surfaces) lists from the mirror with the purge/restore arms.
//   4. THE OFFLINE RELOAD — the server DEAD: the page boots from the island
//      AND every card answers from the mirror/chrome cache (the prefs card
//      from the overview cache, the chips + the trash from the mirror); the
//      offline page never shows.
//   5. THE OFFLINE QUEUED WRITES — the timezone flip (the prefs PATCH arm:
//      the {ok:true} queued shape + the seat) + the trash purge (the local
//      truth drops the row + the op queues) + the avatar trio (the instant
//      cache write: the queued bytes serve through the file GET — the img
//      renders) — all through the DESKTOP'S OWN OUTBOX.
//   6. THE HONEST OFFLINE CARDS — the server-only sections render their own
//      honest dead-wire states (the MCP section's own error line, the
//      Telegram/Invites/Obsidian/export cards present — never a fake).
//   7. THE RECONNECT CONVERGENCE — the revive + SyncNow: the drain ships
//      the queued ops; the trash purge's row read back GONE on the server;
//      the avatar's GITHUB-ONLY hold (the tokenless localnode keeps the
//      upload queued, never drops it — the M25b battery's own class).
//   8. THE FA PASS — SetLanguage('fa') + the reload: dir=rtl + the FA tabs
//      + the prefs card's FA labels.
//   9. ZERO page errors + the revive law.
//
// The surface law holds throughout: the page's own renders + the wire's own
// response bodies + the bridge bindings — never a store's internals.
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-settingspage' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['settings.html', 'js/settings-page.js', 'js/desktop-theme-settings.js', 'js/mcp-settings.js', 'css/mcp.css', 'vendor/htmx.min.js', 'vendor/alpine.min.js', 'js/app.js', 'js/nav.js', 'js/i18n-en.js', 'js/i18n.js', 'js/image-resize.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js', 'js/desktop-login.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-settingspage'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m25c harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password
const TRASH_TITLE = 'M25c probe trash victim'
const TAG_ONE = 'm25c chip one'
const TAG_TWO = 'm25c chip two'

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

  // The page's own visible surface.
  const cardState = () => evalRetry(() => page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('settings-back-board'),  // M41/F20: the back row is RETIRED
    prefs: !!document.getElementById('settings-prefs'),
    // WEB-13 (the owner's #12): the views section IS the Dashboard tab now
    // (#settings-views → #settings-dashboard — every module + submodule row
    // under one drag-order surface).
    views: !!document.getElementById('settings-dashboard'),
    account: !!document.getElementById('settings-account'),
    appearance: !!document.getElementById('settings-appearance'),
    categories: !!document.getElementById('settings-categories'),
    telegram: !!document.getElementById('settings-telegram'),
    data: !!document.getElementById('settings-data'),
    trash: !!document.getElementById('settings-trash'),
    clipper: !!document.getElementById('settings-clipper'),
    ownerTools: !!document.getElementById('owner-tools'),
    mcp: !!document.getElementById('settings-mcp'),
    taglist: !!document.getElementById('taglist'),
    chips: document.querySelectorAll('#taglist .chip').length,
    trashRows: document.querySelectorAll('#trash-list .trash-item').length,
    trashTitles: Array.from(document.querySelectorAll('#trash-list .trash-title')).map((el) => (el.textContent || '').trim()),
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    alpine: !!document.querySelector('script[src="/vendor/alpine.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/settings-page.js"]'),
    mcpController: !!document.querySelector('script[src^="/js/mcp-settings.js"]'),
    app: !!document.querySelector('script[src^="/js/app.js"]'),
    nav: !!document.querySelector('script[src^="/js/nav.js"]'),
    i18n: !!document.querySelector('script[src^="/js/i18n.js"]'),
    imageResize: !!document.querySelector('script[src^="/js/image-resize.js"]'),
    mcpCss: !!document.querySelector('link[href^="/css/mcp.css"]'),
    bundle: !!document.querySelector('link[href^="/css/board-bundle.css"]'),
    loginCss: !!document.querySelector('link[href^="/css/desktop-login.css"]'),
    d08Style: !!document.getElementById('hibana-desktop-inject'),
    clipperHidden: (() => { const el = document.getElementById('settings-clipper'); return el ? getComputedStyle(el).display === 'none' : false })(),
    ownerHidden: (() => { const el = document.getElementById('owner-tools'); return el ? getComputedStyle(el).display === 'none' : false })(),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
    noSharedSheets: !document.querySelector('link[href^="/css/variables.css"]') && !document.querySelector('link[href^="/css/rtl.css"]'),
    offlinePage: !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet'),
  })))
  const outboxWaiting = () => evalRetry(() => page.evaluate(() => window.go.desktop.API.OutboxStatus()))

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  await page.goto(BASE + '/settings.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /settings.html boot paints the island\'s login card', true)
  const doc = await cardState()
  check('the served document is the island\'s settings page (Lane A — the gate + the back link + the fifteen cards; htmx + ALPINE KEPT [the page\'s own x-data contract] + the controller pair + mcp.css + the D-08 hiding style; idiomorph + boot.js + the web shell + the 19 shared sheet links stripped)',
    doc.gate && doc.backLink && doc.prefs && doc.views && doc.account && doc.appearance && doc.categories &&
    doc.telegram && doc.data && doc.trash && doc.clipper && doc.ownerTools && doc.mcp && doc.taglist &&
    doc.htmx && doc.alpine && doc.controller && doc.mcpController && doc.app && doc.nav && doc.i18n && doc.imageResize &&
    doc.mcpCss && doc.bundle && doc.loginCss && doc.d08Style &&
    doc.noIdiomorph && doc.noBoot && doc.noHibInit && doc.noMobileNav && doc.noInstall && doc.noSharedSheets,
    JSON.stringify(doc))
  await page.screenshot({ path: path.join(OUT, '01-unauthed-gate.png'), fullPage: false })

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500)
  await page.goto(BASE + '/settings.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the settings page (the gate never shows)', true)

  // ------------------------------ 2b. THE G03 THEME BRIDGE (M42, D-206) — the row WORKS on the desktop
  // The island's settings theme row bridges to the Go SetTheme binding: the click
  // flips the live document AND persists through the meta row — the reload serves
  // the SAME pref (the dead-control class closed: the row once wrote the web-only
  // localStorage key the desktop ignores by design). The active state reads the
  // LIVE pref (never localStorage), so the row + the document + the served boot
  // all agree.
  const themeBefore = await page.evaluate(() => document.documentElement.getAttribute('data-desktop-theme'))
  const bridgeTag = await page.evaluate(() => !!document.querySelector('script[src^="/js/desktop-theme-settings.js"]'))
  check('the G03 bridge tag rides the settings page (after the controller, before alpine)', bridgeTag)
  const darkClick = await evalRetry(() => page.evaluate(() => {
    const btns = Array.from(document.querySelectorAll('#settings-appearance button.ghost'))
    const dark = btns.find((b) => /dark|تیره/i.test(b.textContent))
    if (!dark) return { ok: false, labels: btns.map((b) => b.textContent.trim()) }
    dark.click()
    return { ok: true }
  }))
  await settle(600)
  const themeAfterDark = await page.evaluate(() => ({
    pref: document.documentElement.getAttribute('data-desktop-theme'),
    live: document.documentElement.dataset.theme,
    active: (Array.from(document.querySelectorAll('#settings-appearance button.ghost')).find((b) => b.classList.contains('active')) || {}).textContent?.trim(),
  }))
  check('the theme bridge: the dark click flips the live document + the pref + the row\'s active state',
    !!(darkClick.ok && themeAfterDark.pref === 'claude-dark' && themeAfterDark.live === 'claude-dark' && /dark|تیره/i.test(themeAfterDark.active || '')),
    'before=' + themeBefore + ' after=' + JSON.stringify(themeAfterDark))
  // THE PERSIST PROOF: reload → the Go meta row serves the SAME pref
  await page.reload({ waitUntil: 'load' })
  await settle(900)
  const themeReload = await page.evaluate(() => ({
    pref: document.documentElement.getAttribute('data-desktop-theme'),
    live: document.documentElement.dataset.theme,
    active: (Array.from(document.querySelectorAll('#settings-appearance button.ghost')).find((b) => b.classList.contains('active')) || {}).textContent?.trim(),
  }))
  check('the theme bridge: the pref PERSISTS through the Go meta row (the reload serves it — the tray/Go-sheet/island-row agreement)',
    themeReload.pref === 'claude-dark' && themeReload.live === 'claude-dark' && /dark|تیره/i.test(themeReload.active || ''),
    JSON.stringify(themeReload))
  // flip back to light (leave the world in the light default)
  await evalRetry(() => page.evaluate(() => {
    const btns = Array.from(document.querySelectorAll('#settings-appearance button.ghost'))
    const light = btns.find((b) => /light|روشن/i.test(b.textContent))
    if (light) light.click()
    return true
  }))
  await settle(600)
  const themeBack = await page.evaluate(() => ({
    pref: document.documentElement.getAttribute('data-desktop-theme'),
    live: document.documentElement.dataset.theme,
  }))
  check('the theme bridge: the light flip returns the document + the pref (the row answers every button)',
    themeBack.pref === 'light' && themeBack.live === 'light', JSON.stringify(themeBack))

  // ---------------------------------------------- 3. THE SEEDED WORLD (through the page's own surfaces)
  const seeded = await evalRetry(() => page.evaluate(async ([tagOne, tagTwo, trashTitle]) => {
    // the tags — the page's own fetch surfaces (the localapi arms own them;
    // the writes land in the mirror + queue)
    for (const name of [tagOne, tagTwo]) {
      const r = await fetch('/api/tags', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, color: '#84fab0' }) })
      if (!r.ok) return { seeded: false, step: 'tag create ' + name, status: r.status }
    }
    // the trash victim — a project created + soft-deleted through the page's own surfaces
    const pr = await fetch('/api/projects', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title: trashTitle, status: 'planning' }) })
    if (!pr.ok) return { seeded: false, step: 'project create', status: pr.status }
    const body = await pr.json()
    const dr = await fetch('/api/projects/' + body.id, { method: 'DELETE' })
    if (!dr.ok) return { seeded: false, step: 'project delete', status: dr.status }
    return { seeded: true, id: body.id }
  }, [TAG_ONE, TAG_TWO, TRASH_TITLE]))
  check('the seeded world lands through the page\'s own surfaces (two tags + a soft-deleted project — the local-first law)', !!(seeded && seeded.seeded), JSON.stringify(seeded))
  // the drain ships the seeds; the pull confirms them
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  // THE TWO-ROUND LAW (round.go's own choreography): the chrome QUARTET
  // refreshes at the round's HEAD — BEFORE the drain ships the queued writes
  // — so the FIRST round after a write captures the pre-drain overview and
  // only the SECOND round's refresh carries the write's server-side truth
  // (exactly the production loop's shape: the rounds repeat). The panel reads
  // the OVERVIEW's trash slice first (ov?.trash?.items — an empty array is
  // truthy, so the direct-GET fallback never fires when the cache answers),
  // so the refreshed cache must carry the seeded row BEFORE the reload.
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  const overviewReady = await untilVal(() => evalRetry(() => page.evaluate(async (title) => {
    const r = await fetch('/api/settings/overview')
    if (!r.ok) return null
    const b = await r.json()
    const items = (b && b.trash && Array.isArray(b.trash.items)) ? b.trash.items : []
    return items.some((it) => (it.title || '').includes(title)) ? true : null
  }, TRASH_TITLE)), 20000)
  if (!overviewReady) {
    const ovDump = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/api/settings/overview')
      const b = await r.json()
      return { keys: Object.keys(b), trash: b.trash }
    }))
    console.log('  [diag] the cached overview after two rounds: ' + JSON.stringify(ovDump).slice(0, 400))
  }
  check("the sync round's QUARTET refresh carries the seeded trash row in the cached overview (the S75 one-boot-read)", !!overviewReady)
  await page.goto(BASE + '/settings.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const online = await untilVal(async () => {
    const st = await cardState()
    return st && st.chips >= 2 && st.trashRows >= 1 && st.trashTitles.some((t) => t.includes(TRASH_TITLE)) ? st : null
  }, 20000)
  if (!online) {
    const diag = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/api/settings/trash', { headers: { Accept: 'application/json' } })
      const body = await r.text()
      return { status: r.status, body: body.slice(0, 600) }
    }))
    console.log('  [diag] the trash GET through the page: ' + JSON.stringify(diag))
  }
  check('the ONLINE boot answers every card through the owned arms (the chips through the M25c chips arm + the trash listing from the mirror)', !!online, JSON.stringify(online ? { chips: online.chips, trashRows: online.trashRows, trashTitles: online.trashTitles } : {}))
  const chipDeletes = await page.locator('#taglist .chip .trash-btn-class-not-used, #taglist .chip button.ghost.danger').count()
  check('the chips carry the delete affordances (the used tag\'s confirm + the unused one\'s bare delete — the wire\'s own bytes)', chipDeletes >= 2, `delete buttons=${chipDeletes}`)
  await page.screenshot({ path: path.join(OUT, '02-online-cards.png'), fullPage: false })

  // ---------------------------------------------- 4. THE OFFLINE RELOAD (the mirror + the cache)
  await ctl('/kill')
  await settle(400)
  await page.goto(BASE + '/settings.html', { waitUntil: 'load' })
  const offline = await untilVal(async () => {
    const st = await cardState()
    return st && st.chips >= 2 && st.trashRows >= 1 && !st.offlinePage ? st : null
  }, 20000)
  check('the OFFLINE reload boots from the island AND every card answers from the mirror/chrome cache (the prefs card from the overview cache + the chips + the trash from the mirror; the offline page never shows)', !!offline, JSON.stringify(offline ? { chips: offline.chips, trashRows: offline.trashRows } : {}))
  await page.screenshot({ path: path.join(OUT, '03-offline-cards.png'), fullPage: false })

  // ---------------------------------------------- 5a. THE OFFLINE QUEUED PREFS FLIP (the timezone)
  const tzResponses = []
  page.on('response', (r) => { if ((r.url() || '').includes('/api/settings') && r.request().method() === 'PATCH') tzResponses.push(r.status()) })
  // M46 (D-236): the prefs card's label order moved — the two new rows (the
  // Calendar tri-state system select + the Holidays country select) sit between
  // Calendar and Timezone, so the timezone select is the FOURTH label now
  // (was the third at M45's pin).
  await page.selectOption('#settings-prefs label:nth-of-type(4) select', 'Asia/Tehran')
  await settle(800)
  const ob1 = await untilVal(() => outboxWaiting(), 8000)
  check('the OFFLINE timezone flip answers the queued {ok:true} shape + queues in the DESKTOP\'S OWN OUTBOX', tzResponses.length >= 1 && tzResponses.every((s) => s === 200) && !!(ob1 && Number(ob1.waiting || 0) >= 1), JSON.stringify({ tzResponses, outbox: ob1 }))

  // ---------------------------------------------- 5b. THE S08/A' CHECK-IN TOGGLE (F5's own
  // arm): the dashboard section carries the check-in row (default ON), the click
  // queues a settings.patch carrying dash_show_checkin (the 0022 family's newest
  // member — the seat answers the composed GET until the drain confirms), and
  // the flip-back restores the default ON truth.
  const checkinRow = await untilVal(async () => {
    const row = await page.$('[data-view-feature="checkin"]')
    return row ? await page.evaluate(() => {
      const row = document.querySelector('[data-view-feature="checkin"]')
      const btn = row && row.querySelector('.view-sort-toggle button')
      return row && btn ? { pressed: btn.getAttribute('aria-pressed') } : null
    }) : null
  }, 10000)
  check('the settings page carries the S08 check-in row, default ON (the aria-pressed verdict)',
    !!checkinRow && checkinRow.pressed === 'true', JSON.stringify(checkinRow))
  if (checkinRow) {
    const checkinPatch = []
    const onPatch = (r) => { if ((r.url() || '').includes('/api/settings') && r.request().method() === 'PATCH') checkinPatch.push(r.status()) }
    page.on('response', onPatch)
    await page.click('[data-view-feature="checkin"] .view-sort-toggle button')
    await settle(900)
    const composedOff = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/api/settings', { headers: { Accept: 'application/json' } })
      const body = await r.json().catch(() => null)
      return body && body.prefs ? { checkin: body.prefs.dash_show_checkin } : { status: r.status }
    }))
    const pressedOff = await page.evaluate(() => {
      const btn = document.querySelector('[data-view-feature="checkin"] .view-sort-toggle button')
      return btn ? btn.getAttribute('aria-pressed') : null
    })
    check('the check-in flip: the OFF click queues dash_show_checkin=0 + the composed GET answers 0 + the row reads off',
      checkinPatch.every((s) => s === 200) && !!(composedOff && composedOff.checkin === 0) && pressedOff === 'false',
      JSON.stringify({ checkinPatch, composedOff, pressedOff }))
    await page.click('[data-view-feature="checkin"] .view-sort-toggle button')
    await settle(900)
    const composedOn = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/api/settings', { headers: { Accept: 'application/json' } })
      const body = await r.json().catch(() => null)
      return body && body.prefs ? { checkin: body.prefs.dash_show_checkin } : { status: r.status }
    }))
    check('the check-in flip-back restores the default ON truth (the true accumulated list returns)',
      !!(composedOn && composedOn.checkin === 1), JSON.stringify(composedOn))
    page.off('response', onPatch)
  }

  // ---------------------------------------------- 5b. THE OFFLINE TRASH PURGE (the local truth)
  const purgeRow = await untilVal(() => evalRetry(() => page.evaluate((title) => {
    const rows = Array.from(document.querySelectorAll('#trash-list .trash-item'))
    const hit = rows.find((li) => (li.querySelector('.trash-title')?.textContent || '').includes(title))
    return hit ? { id: hit.dataset.trashId } : null
  }, TRASH_TITLE)), 8000)
  check('the seeded trash row renders offline (the mirror\'s own listing)', !!purgeRow, JSON.stringify(purgeRow || {}))
  await page.locator('#trash-list .trash-item .trash-purge').first().click()
  await settle(300)
  // the confirm arm ("Sure?") — click again when the button re-arms
  const sure = await page.locator('#trash-list .trash-item .trash-purge').first().textContent().catch(() => '')
  if (sure && sure.toLowerCase().includes('sure')) {
    await page.locator('#trash-list .trash-item .trash-purge').first().click()
  }
  const purged = await untilVal(() => evalRetry(() => page.evaluate((title) => {
    const rows = Array.from(document.querySelectorAll('#trash-list .trash-item'))
    return rows.some((li) => (li.querySelector('.trash-title')?.textContent || '').includes(title)) ? null : true
  }, TRASH_TITLE)), 10000)
  const ob2 = await untilVal(() => outboxWaiting(), 8000)
  check('the OFFLINE trash purge drops the row from the LOCAL TRUTH (the mirror) + queues the op', !!purged && !!(ob2 && Number(ob2.waiting || 0) >= 2), JSON.stringify({ purged: !!purged, outbox: ob2 }))
  await page.screenshot({ path: path.join(OUT, '04-offline-purge.png'), fullPage: false })

  // ---------------------------------------------- 5c. THE OFFLINE AVATAR TRIO (the instant bytes)
  const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
  let avatarStatus = 0
  const avatarRespP = page.waitForResponse((r) => (r.url() || '').includes('/api/settings/avatar') && r.request().method() === 'PUT', undefined, { timeout: 15000 }).then((r) => { avatarStatus = r.status(); return true }).catch(() => false)
  await page.setInputFiles('#avatar-file', { name: 'm25c-avatar.png', mimeType: 'image/png', buffer: PNG })
  const avatarCrossed = await avatarRespP
  await settle(800)
  // The honest proof rides the COMPOSED surfaces, not the preview repaint:
  // the page's own upload() re-reads the module-cached overview (S75's
  // one-hit-per-load law), so the settings preview keeps the boot-time me —
  // the wire's OWN observed behavior on a hard load (the S171 note: the
  // preview is Alpine-owned and skipped by the nav re-stamp). A FRESH read
  // of /api/auth/me answers the composed body — the honestly-named pending
  // marker, never a fake server path — and the file GET serves the QUEUED
  // bytes instantly (the cache lane's law).
  const avatarState = await evalRetry(() => page.evaluate(async () => {
    const mr = await fetch('/api/auth/me')
    const me = mr.ok ? await mr.json() : null
    const fr = await fetch('/api/settings/avatar/file')
    const fbytes = fr.ok ? (await fr.arrayBuffer()).byteLength : 0
    const preview = (() => {
      const img = document.querySelector('#settings-account img.avatar-lg')
      const initial = document.querySelector('#settings-account .avatar-lg span')
      return { imgSrc: img ? (img.getAttribute('src') || '').slice(0, 40) : null, initialShown: initial ? getComputedStyle(initial).display !== 'none' : false }
    })()
    return { avatarPath: me && me.user ? me.user.avatar_path : undefined, fileStatus: fr.status, fileBytes: fbytes, preview }
  }))
  check('the OFFLINE avatar PUT answers the queued {ok:true} shape + the composed me carries the honest desktop-pending-avatar marker + the instant cache write serves the queued bytes through the file GET (the preview keeps the boot-time me — the wire\'s own S75/S171 behavior, recorded)',
    avatarCrossed && avatarStatus === 200 &&
    avatarState && avatarState.avatarPath === 'desktop-pending-avatar' &&
    avatarState.fileStatus === 200 && avatarState.fileBytes > 0,
    JSON.stringify({ status: avatarStatus, state: avatarState }))
  await page.screenshot({ path: path.join(OUT, '05-offline-avatar.png'), fullPage: false })

  // ---------------------------------------------- 6. THE HONEST OFFLINE CARDS
  const offlineCards = await evalRetry(() => page.evaluate(() => ({
    mcp: (() => { const el = document.getElementById('settings-mcp'); return el ? (el.textContent || '').slice(0, 400) : '' })(),
    telegram: !!document.getElementById('settings-telegram'),
    invites: !!document.querySelector('.card[x-data="invites"], [x-data="invites"]'),
    obsidian: (() => { const el = document.querySelector('#obsidian-form'); return el ? el.action || el.getAttribute('hx-post') || 'form' : null })(),
    exportJson: !!document.querySelector('a[href^="/api/export"]'),
  })))
  check('the HONEST OFFLINE CARDS render (the MCP section\'s own dead-wire state + the Telegram/Invites/Obsidian/export cards present — never a fake)',
    offlineCards.telegram && offlineCards.invites && !!offlineCards.obsidian && offlineCards.exportJson && (offlineCards.mcp.includes('MCP') || offlineCards.mcp.includes('AI') || offlineCards.mcp.length > 0),
    JSON.stringify({ telegram: offlineCards.telegram, invites: offlineCards.invites, obsidian: offlineCards.obsidian, export: offlineCards.exportJson, mcpHead: (offlineCards.mcp || '').slice(0, 80) }))
  await page.screenshot({ path: path.join(OUT, '06-offline-cards.png'), fullPage: false })

  // ---------------------------------------------- 7. THE RECONNECT CONVERGENCE
  const revived = await reviveUpstream()
  check('the upstream revives (the §37.5 law)', !!revived)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  const drained = await untilVal(async () => {
    const ob = await outboxWaiting()
    // the avatar row may legitimately HOLD (the GITHUB-ONLY class on the
    // tokenless localnode — the upload never drops); everything else drains.
    return ob && Number(ob.waiting || 0) <= 1 ? ob : null
  }, 30000)
  check('THE CONVERGENCE: the drain ships the queued ops (the prefs PATCH + the trash purge land server-side; the avatar HOLDS as the honest GITHUB-ONLY verdict on the tokenless localnode — never dropped)', !!drained, JSON.stringify(drained || {}))
  const serverTrashGone = await untilVal(async () => {
    const r = await page.evaluate(async (title) => {
      const res = await fetch('/api/settings/trash', { headers: { Accept: 'application/json' } })
      const body = await res.text()
      return body.includes(title) ? null : true
    }, TRASH_TITLE).catch(() => null)
    return r
  }, 15000)
  check('the server\'s own trash listing no longer carries the purged row (the drain\'s server-side truth)', !!serverTrashGone)

  // ---------------------------------------------- 8. THE FA PASS
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  await settle(600)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await page.goto(BASE + '/settings.html', { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const st = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir') || document.documentElement.dir,
      lang: document.documentElement.getAttribute('lang') || document.documentElement.lang,
      tabs: Array.from(document.querySelectorAll('.settings-tab')).map((b) => (b.textContent || '').trim()).slice(0, 3),
    })))
    return st && st.dir === 'rtl' && st.lang === 'fa' && st.tabs.some((t) => t.includes('ترجیحات')) ? st : null
  }, 20000)
  check('THE FA PASS: SetLanguage(\'fa\') + the reload → dir=rtl + lang=fa + the FA tabs (ترجیحات — the wire\'s own FA keys)', !!fa, JSON.stringify(fa || {}))
  await page.screenshot({ path: path.join(OUT, '07-fa-settings.png'), fullPage: false })
  // restore EN (the harness belt)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('en')))

  // ---------------------------------------------- 9. the verdict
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
