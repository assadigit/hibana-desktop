// probe-gallery.mjs — THE M18 GALLERY PROBE (decision 138's ladder's LAST
// rung — the owner's call, decision 156): the media library's whole offline
// story through the REAL chain — the m17b probe template (the localnode at
// SYNC_REF behind the production Lane A/Lane B stack; the harness seeds a
// project + twenty REAL-PNG screenshots through the real upload POST).
//
// WHAT IT PROVES (the round's exit checks):
//   1. THE DOC SHAPE — the island's gallery page (Lane A): the login gate +
//      the Kanban back link + the page's own controller + the restored
//      chrome (incl. nav.js + magic-wand) + BOTH vendors + the web shell
//      stripped (the second zero-kept-vendor family).
//   2. THE LOGIN ROUND-TRIP — the gate never shows after the real login.
//   3. THE ONLINE LISTING — GET /api/media over the MIRROR's three-table
//      JOIN (Lane B): the tiles + the space meter + the JOINED project chip
//      (the seed project's title on the tile).
//   4. THE ONLINE DECODE — the tiles' <img> bytes really decode
//      (naturalWidth === 1 — the seeded REAL 1×1 PNGs; the v0.1.80 lesson:
//      aria-busy=false fires while the bytes are still in flight) + the wire
//      answered the thumb-miss contract (X-Hibana-Thumb: miss — the seeds
//      carry no .thumb tiles; the FILL rides the same pass).
//   5. THE OFFLINE RELOAD — the listing renders FROM THE MIRROR with the
//      server dead (the island page never shows the offline page) + the
//      CACHED tiles still render (the online pass's FILL) .
//   6. THE PLACEHOLDER (decision 156b — the owner's own ask): the uncached
//      bottom tiles (a NARROW viewport's tall grid — the lazy observer's
//      700px margin never reached them on the online pass) answer the
//      bilingual connect-to-sync card (naturalWidth === 320 — the SVG's own
//      intrinsic size) + the X-Hibana-Placeholder: offline marker on the
//      wire.
//   7. THE OFFLINE WRITES — the per-shot DELETE + the Delete All through the
//      page's own buttons (the S17-owned arms): the tile leaves, the grid
//      empties, the ops land in the DESKTOP'S OWN OUTBOX.
//   8. THE RECONNECT CONVERGENCE — the drain ships (SyncNow); the SERVER's
//      own listing (the harness's /server-media arm) answers the truth: the
//      purge landed server-side.
//   9. THE FA PASS — SetLanguage('fa') + the reload: dir=rtl + lang=fa + the
//      h1 translates (نگارخانه — the M5 override law).
//  10. ZERO page errors + the revive law.
//
// The surface law holds throughout: the grid's own renders, the <img>
// naturalWidths, the wire's own response headers, the confirm dialogs'
// buttons, and the bridge bindings — never a store's or the cache's
// internals.
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-gallery' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['gallery.html', 'js/gallery-page.js', 'js/app.js', 'js/nav.js', 'js/magic-wand.js', 'css/board-bundle.css', 'css/desktop-login.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-gallery'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m18 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password
const SEED_PROJECT = process.env.HIBANA_M18_SEED_PROJECT || 'M18 probe gallery'
const SEED_COUNT = Number(process.env.HIBANA_M18_SEED_COUNT || '20')
const EXPECTED_TILES = Number(process.env.HIBANA_M18_EXPECTED_TILES || String(SEED_COUNT + 2))
// The harness's LAST seed — the listing's NEWEST tile: its file URL is
// ROUTE-BLOCKED through the online pass (a real-world fetch failure — the
// bytes never reach the cache), so the offline reload answers it with the
// placeholder (decision 156b's deterministic arm).
const UNCACHED_ID = process.env.HIBANA_M18_UNCACHED_ID || ''
const uncachedRoute = (route) => route.abort()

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
  // THE WIRE's own answers (the placeholder arm reads the headers the page
  // itself received — never a store's internals).
  const tileResponses = []
  page.on('response', (r) => {
    const u = r.url() || ''
    if (u.includes('/api/media/screenshots/') && u.includes('/file')) {
      tileResponses.push({
        status: r.status(),
        type: r.headers()['content-type'] || '',
        placeholder: r.headers()['x-hibana-placeholder'] || '',
        thumbMiss: r.headers()['x-hibana-thumb'] || '',
      })
    }
  })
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

  // The grid's own visible surface (the listing's render): the tile count +
  // the busy flag + the space meter + the joined chips.
  const gridState = () => evalRetry(() => page.evaluate(() => {
    const grid = document.querySelector('#gallery-grid')
    if (!grid) return null
    return {
      busy: grid.getAttribute('aria-busy'),
      tiles: grid.querySelectorAll('figure.shot[data-shot]').count ? grid.querySelectorAll('figure.shot[data-shot]').length : grid.querySelectorAll('figure.shot[data-shot]').length,
      stats: (document.querySelector('#gallery-stats') || { textContent: '' }).textContent.trim(),
      statsHidden: (document.querySelector('#gallery-stats') || { hidden: true }).hidden,
      emptyState: !!grid.querySelector('.empty-state'),
      offlinePage: !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet'),
    }
  }))
  // The tiles' <img> DECODE states (the v0.1.80 law: naturalWidth, never
  // aria-busy): the seeded REAL PNGs answer 1; the placeholder's own SVG
  // answers 320×220.
  const imgDecodeStates = () => evalRetry(() => page.evaluate(() => {
    const imgs = Array.from(document.querySelectorAll('#gallery-grid img'))
    return {
      total: imgs.length,
      decoded: imgs.filter((i) => i.complete && i.naturalWidth > 0).length,
      real: imgs.filter((i) => i.complete && i.naturalWidth === 1).length,
      placeholder: imgs.filter((i) => i.complete && i.naturalWidth === 320 && i.naturalHeight === 220).length,
    }
  }))

  // THE UNCACHED TILE'S ROUTE BLOCK (decision 156b's deterministic arm): the
  // harness's last seed — the listing's NEWEST tile — has its file URL
  // blocked through the WHOLE online story (a real-world fetch failure: the
  // bytes never reach the machine, exactly like a fetch that failed on the
  // wire); the offline reload then owns its story (the placeholder).
  if (UNCACHED_ID) {
    await context.route('**/api/media/screenshots/' + UNCACHED_ID + '/file**', uncachedRoute)
  }

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  const firstResp = await page.goto(BASE + '/gallery.html', { waitUntil: 'load' })
  console.log('  [diag] /gallery.html first load: status=' + (firstResp ? firstResp.status() : 'none') + ' url=' + page.url())
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /gallery.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('gal-back-board'),  // M41/F20: the back row is RETIRED
    // The M18 keep-set: the page's own controller + the restored chrome
    // (incl. nav.js — the rail's own file — + magic-wand, the note editor's
    // wand); the ZERO-kept-vendor shape (both htmx and alpine strip).
    controller: !!document.querySelector('script[src^="/js/gallery-page.js"]'),
    app: !!document.querySelector('script[src^="/js/app.js"]'),
    nav: !!document.querySelector('script[src^="/js/nav.js"]'),
    wand: !!document.querySelector('script[src^="/js/magic-wand.js"]'),
    grid: !!document.getElementById('gallery-grid'),
    deleteAll: !!document.getElementById('gallery-delete-all-btn'),
    // the stripped chrome must be GONE (the M18 strip ops)
    noHtmx: !document.querySelector('script[src="/vendor/htmx.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src="/js/install-prompt.js"]'),
  }))
  check('the served document is the island\'s gallery page (Lane A — the gate + the back link + the page\'s own controller + the restored chrome [app + nav + magic-wand] + the grid + the Delete All; BOTH vendors + boot.js + the web shell stripped)',
    docShape.gate && docShape.backLink && docShape.controller && docShape.app && docShape.nav && docShape.wand && docShape.grid && docShape.deleteAll &&
    docShape.noHtmx && docShape.noIdiomorph && docShape.noAlpine && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/gallery.html', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the gallery page (the gate never shows)', true)

  // ---------------------------------------------- 3. THE ONLINE LISTING (the mirror JOIN)
  const onlineList = await untilVal(async () => {
    const st = await gridState()
    return st && st.busy === 'false' && st.tiles >= EXPECTED_TILES && !st.emptyState && !st.offlinePage ? st : null
  }, 20000)
  check('the ONLINE listing renders over the MIRROR\'s three-table JOIN (Lane B — GET /api/media: the tiles + the aria-busy=false contract)', !!onlineList, JSON.stringify(onlineList || {}))
  const chip = await untilVal(() => evalRetry(() => page.evaluate((title) => {
    const chips = Array.from(document.querySelectorAll('#gallery-grid a.gal-project'))
    return chips.some((c) => (c.textContent || '').includes(title))
  }, SEED_PROJECT)), 10000)
  check('the JOINED project chip renders on the seed tiles (the listing\'s own joined field — ' + SEED_PROJECT + ')', !!chip)
  const meter = onlineList && !onlineList.statsHidden && /\d+\s+pictures/i.test(onlineList.stats)
  check('the space meter renders the listing\'s own count (the stats row: "N pictures · ≈…")', !!meter, JSON.stringify(onlineList ? { stats: onlineList.stats, hidden: onlineList.statsHidden } : {}))
  await page.screenshot({ path: path.join(OUT, '01-online-gallery.png'), fullPage: true })

  // ---------------------------------------------- 4. THE ONLINE DECODE (the fill's pass)
  const onlineDecode = await untilVal(async () => {
    const st = await imgDecodeStates()
    return st && st.decoded >= 1 && st.real >= 1 && st.placeholder === 0 ? st : null
  }, 20000)
  check('the ONLINE tiles\' image bytes really DECODE (naturalWidth === 1 — the seeded REAL 1×1 PNGs; the v0.1.80 law: never aria-busy)', !!onlineDecode, JSON.stringify(onlineDecode || {}))
  const onlineWire = tileResponses.filter((r) => r.status === 200 && r.type === 'image/png')
  const missContract = onlineWire.filter((r) => r.thumbMiss === 'miss')
  check('the wire answered the tile fetches with the server\'s own bytes + the thumb-miss contract (200 image/png + X-Hibana-Thumb: miss — the seeds carry no .thumb tiles; the FILL rides the same pass)',
    onlineWire.length >= 1 && missContract.length >= 1, JSON.stringify({ ok: onlineWire.length, miss: missContract.length, all: tileResponses.length }))
  await settle(1200) // the self-heal thumb PATCHes (the page's own best-effort) settle
  if (UNCACHED_ID) {
    await context.unroute('**/api/media/screenshots/' + UNCACHED_ID + '/file**', uncachedRoute)
  }

  // ---------------------------------------------- 5. THE OFFLINE RELOAD (the mirror listing)
  await ctl('/kill')
  await settle(400)
  // DIAG (node-side): what does the app server itself answer for the
  // uncached tile's URL with the upstream dead?
  const nodeProbe = await fetch(BASE + '/api/media/screenshots/' + UNCACHED_ID + '/file?variant=thumb').then(async (r) => ({ status: r.status, type: r.headers.get('content-type'), ph: r.headers.get('x-hibana-placeholder'), body: (await r.text()).slice(0, 60) })).catch((e) => ({ ERR: String(e).slice(0, 90) }))
  console.log('  [diag] node-side uncached fetch (offline): ' + JSON.stringify(nodeProbe))
  await page.goto(BASE + '/gallery.html', { waitUntil: 'load' })
  const offList = await untilVal(async () => {
    const st = await gridState()
    return st && st.busy === 'false' && st.tiles >= EXPECTED_TILES && !st.emptyState && !st.offlinePage ? st : null
  }, 20000)
  check('the OFFLINE reload boots from the island AND the listing renders FROM THE MIRROR (GET /api/media over Lane B; the offline page never shows)', !!offList, JSON.stringify(offList || {}))
  await page.screenshot({ path: path.join(OUT, '02-offline-gallery.png'), fullPage: true })
  const cachedDecode = await untilVal(async () => {
    const st = await imgDecodeStates()
    return st && st.real >= 1 ? st : null
  }, 15000)
  check('the CACHED tiles still render offline (the online pass\'s FILL — the cached bytes serve with the server dead)', !!cachedDecode, JSON.stringify(cachedDecode || {}))
  // ---------------------------------------------- 6. THE PLACEHOLDER (decision 156b)
  // The route-blocked tile (the listing's newest — the FIRST tile) was never
  // cached: offline, its file GET answers the bilingual connect-to-sync card
  // (the SVG's own intrinsic 320×220) — the owner's own ask, deterministically.
  const placeholderSeen = await untilVal(async () => {
    const st = await imgDecodeStates()
    return st && st.placeholder >= 1 && st.real >= 1 ? st : null
  }, 20000)
  check('THE PLACEHOLDER: the uncached tile answers the bilingual connect-to-sync card offline (naturalWidth === 320×220 — the SVG\'s own intrinsic size, the owner\'s ask: "show a placeholder … ask user to connect to internet to sync")', !!placeholderSeen, JSON.stringify(placeholderSeen || {}))
  const placeholderWire = tileResponses.filter((r) => r.placeholder === 'offline' && r.type === 'image/svg+xml' && r.status === 200)
  // DIAG (the honest failure trail): what did the wire answer + where is the
  // uncached tile's img?
  const diag = await evalRetry(() => page.evaluate((uid) => {
    const figures = Array.from(document.querySelectorAll('#gallery-grid figure.shot[data-shot]'))
    const idx = figures.findIndex((f) => f.getAttribute('data-shot') === uid)
    const img = idx >= 0 ? figures[idx].querySelector('img') : null
    return {
      uncachedIndex: idx,
      img: img ? { complete: img.complete, naturalWidth: img.naturalWidth, src: String(img.src).slice(0, 60), cls: img.className } : null,
      firstIds: figures.slice(0, 3).map((f) => String(f.getAttribute('data-shot')).slice(0, 8)),
      uncachedHead: String(uid).slice(0, 8),
    }
  }, UNCACHED_ID))
  console.log('  [diag] the uncached tile: ' + JSON.stringify(diag))
  console.log('  [diag] the wire tail: ' + JSON.stringify(tileResponses.slice(-6)))
  check('the placeholder\'s own wire contract (200 image/svg+xml + X-Hibana-Placeholder: offline — never cached, never mistaken for the shot\'s bytes)', placeholderWire.length >= 1, JSON.stringify({ placeholders: placeholderWire.length, diag }))
  await page.screenshot({ path: path.join(OUT, '03-offline-placeholder.png'), fullPage: true })

  // ---------------------------------------------- 7. THE OFFLINE WRITES (the S17 arms)
  const beforeDelete = offList ? offList.tiles : 0
  await page.locator('#gallery-grid figure.shot[data-shot] [data-gal-del]').first().click()
  await page.waitForSelector('[data-hib-confirm="ok"]', { timeout: 8000 })
  await page.locator('[data-hib-confirm="ok"]').click()
  const afterDelete = await untilVal(async () => {
    const st = await gridState()
    return st && st.busy === 'false' && st.tiles === beforeDelete - 1 ? st : null
  }, 15000)
  check('the OFFLINE per-shot DELETE through the page\'s own button (the tile leaves; the mirror row goes; the S17-owned arm)', !!afterDelete, JSON.stringify({ before: beforeDelete, after: afterDelete ? afterDelete.tiles : -1 }))
  const outboxOne = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && typeof ob.waiting === 'number' && ob.waiting >= 1 ? ob : null
  }, 15000)
  check('the offline delete lands in the DESKTOP\'S OWN OUTBOX (OutboxStatus.waiting >= 1 — the drain owns the server round-trip)', !!outboxOne, JSON.stringify(outboxOne || {}))
  await page.locator('#gallery-delete-all-btn').click()
  await page.waitForSelector('[data-hib-confirm="ok"]', { timeout: 8000 })
  await page.locator('[data-hib-confirm="ok"]').click()
  const emptied = await untilVal(async () => {
    const st = await gridState()
    return st && st.busy === 'false' && st.tiles === 0 && st.emptyState ? st : null
  }, 15000)
  check('the OFFLINE DELETE ALL through the page\'s own button (the grid empties to the page\'s own empty state; the S17-owned purge arm)', !!emptied, JSON.stringify(emptied || {}))
  const outboxAll = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && typeof ob.waiting === 'number' && ob.waiting >= 2 ? ob : null
  }, 15000)
  check('both offline writes sit in the outbox (waiting >= 2 — the per-shot delete + the purge)', !!outboxAll, JSON.stringify(outboxAll || {}))
  await page.screenshot({ path: path.join(OUT, '04-offline-deleteall.png'), fullPage: true })

  // ---------------------------------------------- 8. THE RECONNECT CONVERGENCE
  const backUp = await reviveUpstream()
  check('the upstream revived (the harness round-trip)', backUp)
  const drain = await evalRetry(() => page.evaluate(async () => {
    const r = await fetch('/__probe/go/SyncNow', { method: 'POST' })
    return await r.json()
  }))
  const drained = await untilVal(async () => {
    const ob = await evalRetry(() => page.evaluate(async () => {
      const r = await fetch('/__probe/go/OutboxStatus', { method: 'POST' })
      return await r.json()
    }))
    return ob && ob.waiting === 0 ? ob : null
  }, 30000)
  check('the reconnect drain ships both ops (SyncNow — the outbox empties)', !!drained, JSON.stringify({ drain, drained: drained || {} }))
  const serverMedia = await untilVal(async () => {
    const r = await fetch(CONTROL + '/server-media').catch(() => null)
    if (!r || !r.ok) return null
    const b = await r.json().catch(() => null)
    return b && typeof b.count === 'number' && b.count === 0 && Array.isArray(b.screenshots) && b.screenshots.length === 0 ? b : null
  }, 20000)
  check('THE CONVERGENCE: the SERVER\'s own listing answers the truth (the harness\'s /server-media arm: count === 0 — the purge + the delete landed server-side)', !!serverMedia, JSON.stringify(serverMedia || {}))

  // ---------------------------------------------- 9. THE FA PASS (offline)
  // The M5 override law (RECON §36.3-36.4): the offline flip applies to the
  // STAMP + the data-i18n surfaces on the RELOADED page.
  await ctl('/kill')
  await settle(800)
  let faSeen = null
  const faSet = await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  check('the real SetLanguage flips to FA', !!faSet, JSON.stringify(faSet))
  await page.goto(BASE + '/gallery.html', { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const ok = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir'),
      lang: document.documentElement.getAttribute('lang'),
      h1: (document.querySelector('h1[data-i18n="gallery.title"]') || { textContent: '' }).textContent.trim(),
    })))
    if (ok && !(ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'نگارخانه')) faSeen = ok
    return ok.dir === 'rtl' && ok.lang === 'fa' && ok.h1 === 'نگارخانه' ? ok : null
  }, 15000)
  if (!fa) console.log('  [diag] the FA triple last seen: ' + JSON.stringify(faSeen))
  check('the FA gallery page: the STAMP flips (dir=rtl + lang=fa) + the h1 translates (نگارخانه — the M5 override law, offline)', !!fa, JSON.stringify(fa))
  await page.screenshot({ path: path.join(OUT, '05-fa-offline-gallery.png'), fullPage: true })

  // ---------------------------------------------- 10. the revive law + the errors
  await reviveUpstream()
  check('ZERO page errors through the whole story', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('\n[probe-gallery] ' + failures.length + ' FAILURES: ' + failures.join(' / '))
    process.exit(1)
  }
  console.log('\n[probe-gallery] ALL GREEN')
}

main().catch((e) => {
  console.error('[probe-gallery] crashed:', e)
  process.exit(1)
})
