// probe-projectdetail.mjs — THE M22b PROJECT-DETAIL PROBE (decision 160's
// split — the round's page half): the project detail page's whole offline
// story through the REAL chain — the m18 probe template (the localnode at
// SYNC_REF behind the production Lane A/Lane B stack; the harness seeds a
// project + a link + a dev task through the real API).
//
// WHAT IT PROVES (the round's exit checks):
//   1. THE DOC SHAPE — the island's project page (Lane A): the login gate +
//      the Kanban back link + the page's own transport KEPT (htmx — the S24
//      sparks class) + the body-tail controller family + the restored chrome
//      (incl. nav.js + resume + magic-wand) + alpine/idiomorph/boot/web shell
//      stripped + #project-body's own __ID__ skeleton.
//   2. THE LOGIN ROUND-TRIP — the gate never shows after the real login.
//   3. THE ONLINE FRAGMENT — /project.html?id=<seed>: the page's own boot
//      substitutes the id + htmx's hx-get fires through the router and the
//      Lane B detailHtml fragment renders (the h1 title + the stage badge +
//      the five-column board + the six tabs + the seeded link row).
//   4. THE OFFLINE RELOAD — the server DEAD: the page boots from the island
//      AND the fragment renders FROM THE MIRROR (Lane B answers htmx
//      offline; the offline page never shows; the seeded rows persist).
//   5. THE OFFLINE LINK WRITE — the links tab's own form (hx-post): the row
//      lands offline + the op queues in the DESKTOP'S OWN OUTBOX (the
//      OutboxStatus bridge surface).
//   6. THE RECONNECT CONVERGENCE — the revive + SyncNow drain: the SERVER's
//      own links (the harness's /server-links arm) carry the offline row.
//   7. THE FA PASS — SetLanguage('fa') + the reload: dir=rtl + the tabs
//      translate (یادداشت‌ها — the fragment's own FA arm).
//   8. ZERO page errors + the revive law.
//
// The surface law holds throughout: #project-body's own renders, the wire's
// own response headers, and the bridge bindings — never a store's internals.
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-projectdetail' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['project.html', 'js/project-page.js', 'vendor/htmx.min.js', 'js/devboard.js', 'js/app.js', 'js/nav.js', 'js/resume.js', 'js/magic-wand.js', 'css/board-bundle.css', 'css/desktop-login.css', 'css/magic-wand.css', 'js/desktop-theme.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-projectdetail'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the m22b harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password
const SEED_PROJECT_ID = process.env.HIBANA_M22B_PROJECT_ID || ''
const SEED_TITLE = process.env.HIBANA_M22B_SEED_TITLE || 'M22b probe detail'
const SEED_LINK_LABEL = process.env.HIBANA_M22B_SEED_LINK || 'Seed repo'
const OFFLINE_LABEL = 'Offline link'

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
  const fragmentResponses = []
  page.on('response', (r) => {
    const u = r.url() || ''
    if (u.includes('/api/projects/' + SEED_PROJECT_ID) && !u.includes('/links') && !u.includes('/hurdles') && !u.includes('/backlog') && !u.includes('/logo')) {
      fragmentResponses.push({ status: r.status(), type: r.headers()['content-type'] || '' })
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

  // The page's own visible surface: #project-body's render (the h1 + the
  // stage badge + the board + the tabs + the links list). (The evaluate's
  // arg is SEED_TITLE — the M22b first-run find: the undeclared `seedTitle`
  // identifier threw at every bodyState call, and untilVal's own catch
  // swallowed it into a null — the honest fix is the binding, never a
  // looser wait.)
  const bodyState = () => evalRetry(() => page.evaluate((seedTitle) => {
    const body = document.getElementById('project-body')
    if (!body) return null
    const h1 = body.querySelector('header h1')
    return {
      gone: body.textContent.includes("This project doesn't exist"),
      title: h1 ? h1.textContent.replace(/\s*$/, '') : '',
      stageBadge: !!body.querySelector('#pd-stage-badge .badge'),
      board: !!body.querySelector('#pd-board'),
      cols: body.querySelectorAll('.pd-col').length,
      tabs: body.querySelectorAll('.detail-tab').length,
      skeleton: !!body.querySelector('.skeleton-loading'),
      links: Array.from(body.querySelectorAll('#links li a, #links div.empty-state')).map((a) => (a.textContent || '').trim()),
      taskAdds: body.querySelectorAll('[data-pd-add]').length,
      offlinePage: !!document.querySelector('body.nf-page') || document.body.textContent.includes('This page needs the internet'),
    }
  }, SEED_TITLE))

  // ---------------------------------------------- 1. the unauthed boot + doc shape
  await page.goto(BASE + '/project.html?id=' + SEED_PROJECT_ID, { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /project.html boot paints the island\'s login card', true)
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    backLink: !document.getElementById('prj-detail-back-board'),  // M41/F20: the back row is RETIRED
    body: !!document.getElementById('project-body'),
    // The M22b keep-set: the page's OWN transport (htmx — the S24 class) +
    // the body-tail controller family + the restored chrome.
    htmx: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
    controller: !!document.querySelector('script[src^="/js/project-page.js"]'),
    devboard: !!document.querySelector('script[src^="/js/devboard.js"]'),
    syncState: !!document.querySelector('script[src^="/js/sync-state.js"]'),
    jalaali: !!document.querySelector('script[src="/vendor/jalaali.min.js"]'),
    chipRender: !!document.querySelector('script[src^="/js/chip-render.js"]'),
    imageResize: !!document.querySelector('script[src^="/js/image-resize.js"]'),
    app: !!document.querySelector('script[src^="/js/app.js"]'),
    nav: !!document.querySelector('script[src^="/js/nav.js"]'),
    resume: !!document.querySelector('script[src^="/js/resume.js"]'),
    wand: !!document.querySelector('script[src^="/js/magic-wand.js"]'),
    // the stripped chrome must be GONE
    noAlpine: !document.querySelector('script[src="/vendor/alpine.min.js"]'),
    noIdiomorph: !document.querySelector('script[src="/vendor/idiomorph-ext.min.js"]'),
    noBoot: !document.querySelector('script[src^="/js/boot.js"]'),
    noHibInit: !document.querySelector('script[src^="/js/hib-init.js"]'),
    noMobileNav: !document.querySelector('script[src^="/js/mobile-nav.js"]'),
    noInstall: !document.querySelector('script[src^="/js/install-prompt.js"]'),
    noBundle: !document.querySelector('link[href^="/css/projects-bundle.css"]'),
  }))
  check('the served document is the island\'s project page (Lane A — the gate + the back link + #project-body; htmx KEPT [the page\'s own transport] + the body-tail controller family + the restored chrome [app + nav + resume + magic-wand]; alpine + idiomorph + boot.js + the web shell + the projects bundle stripped)',
    docShape.gate && docShape.backLink && docShape.body && docShape.htmx && docShape.controller && docShape.devboard && docShape.syncState && docShape.jalaali && docShape.chipRender && docShape.imageResize && docShape.app && docShape.nav && docShape.resume && docShape.wand &&
    docShape.noAlpine && docShape.noIdiomorph && docShape.noBoot && docShape.noHibInit && docShape.noMobileNav && docShape.noInstall && docShape.noBundle,
    JSON.stringify(docShape))

  // ---------------------------------------------- 2. the login round-trip
  const loginDiag = []
  page.on('response', (r) => { if ((r.url() || '').includes('/__probe/go/')) loginDiag.push(r.status() + ' ' + (r.url() || '').split('/').pop()) })
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  console.log('  [diag] login bridge calls: ' + JSON.stringify(loginDiag))
  console.log('  [diag] gate error text: ' + JSON.stringify(await page.evaluate(() => {
    const el = document.querySelector('#login-gate .error, #login-gate [role="alert"], #login-gate-error')
    return el ? el.textContent.trim() : null
  })))
  await page.goto(BASE + '/project.html?id=' + SEED_PROJECT_ID, { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the project page (the gate never shows)', true)

  // ---------------------------------------------- 2b. THE S08/A' STAGE DROPDOWN (F4's own
  // browser-side read): the project editor's stage select carries the SEVEN
  // stages with Archived LAST — the island's detail fragment and the Go twin's
  // own select speak the same bytes (the m22b difftest proves the fragment;
  // this reads the rendered DOM).
  const stageOpts = await page.evaluate(() => {
    const sel = document.querySelector('#pd-stage')
    return sel ? Array.from(sel.options).map((o) => o.value) : null
  })
  check('the project editor\'s stage dropdown carries the SEVEN stages with Archived LAST (S08/F4)',
    Array.isArray(stageOpts) && stageOpts.length === 7 && stageOpts[6] === 'archived',
    JSON.stringify(stageOpts))

  // ---------------------------------------------- 3. THE ONLINE FRAGMENT (Lane B)
  const online = await untilVal(async () => {
    const st = await bodyState()
    return st && !st.skeleton && !st.gone && st.title.includes(SEED_TITLE) && st.board && st.cols === 5 && st.tabs === 6 && !st.offlinePage ? st : null
  }, 20000)
  check('the ONLINE fragment renders through Lane B (the page\'s boot substitutes the id + htmx\'s hx-get rides the router to the owned detailHtml arm: the h1 title + the stage badge + the five-column board + the six tabs)', !!online, JSON.stringify(online || {}))
  const seededLink = online && online.links.some((l) => l.includes(SEED_LINK_LABEL))
  check('the seeded link row renders in the links list', !!seededLink, JSON.stringify(online ? online.links : []))
  const frag200 = fragmentResponses.filter((r) => r.status === 200 && /text\/html/.test(r.type))
  check('the wire answered the fragment with the arm\'s own content type (200 text/html)', frag200.length >= 1, JSON.stringify(fragmentResponses.slice(0, 3)))
  await page.screenshot({ path: path.join(OUT, '01-online-detail.png'), fullPage: false })

  // ---------------------------------------------- 4. THE OFFLINE RELOAD (the mirror)
  await ctl('/kill')
  await settle(400)
  await page.goto(BASE + '/project.html?id=' + SEED_PROJECT_ID, { waitUntil: 'load' })
  const offline = await untilVal(async () => {
    const st = await bodyState()
    return st && !st.skeleton && !st.gone && st.title.includes(SEED_TITLE) && st.board && !st.offlinePage ? st : null
  }, 20000)
  check('the OFFLINE reload boots from the island AND the fragment renders FROM THE MIRROR (Lane B answers htmx with the server DEAD; the offline page never shows)', !!offline, JSON.stringify(offline || {}))
  await page.screenshot({ path: path.join(OUT, '02-offline-detail.png'), fullPage: false })

  // ---------------------------------------------- 5. THE OFFLINE LINK WRITE (the outbox)
  // Open the links tab + fill the page's own form (hx-post through htmx).
  await page.click('[data-detail-tab="links"]')
  await settle(300)
  const linkCountBefore = (await bodyState()).links.length
  await page.fill('#detail-links input[name="label"]', OFFLINE_LABEL)
  await page.fill('#detail-links input[name="url"]', 'https://example.com/offline-link')
  await page.click('#detail-links form button')
  const offLink = await untilVal(async () => {
    const st = await bodyState()
    return st && st.links.some((l) => l.includes(OFFLINE_LABEL)) ? st : null
  }, 10000)
  check('the OFFLINE link write lands through the page\'s own form (hx-post → Lane B: the row renders with the server dead)', !!offLink, JSON.stringify(offLink ? offLink.links : []))
  const outbox = await untilVal(() => evalRetry(() => page.evaluate(() => window.go.desktop.API.OutboxStatus())), 8000)
  check('the write queued in the DESKTOP\'S OWN OUTBOX (the OutboxStatus bridge surface — the server is dead, the row is queued and will not vanish)', !!(outbox && Number(outbox.waiting || 0) >= 1), JSON.stringify(outbox || {}))
  await page.screenshot({ path: path.join(OUT, '03-offline-link.png'), fullPage: false })

  // ---------------------------------------------- 6. THE RECONNECT CONVERGENCE
  const revived = await reviveUpstream()
  check('the upstream revives (the §37.5 law)', !!revived)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  const serverLinks = await untilVal(async () => {
    const r = await fetch(CONTROL + '/server-links').catch(() => null)
    if (!r || !r.ok) return null
    const body = await r.json()
    const labels = (body.links || []).map((l) => l.label)
    return labels.includes(OFFLINE_LABEL) ? labels : null
  }, 30000)
  check('THE CONVERGENCE: the drain ships the offline link + the SERVER\'s own links read back the row (the harness\'s /server-links arm)', !!serverLinks, JSON.stringify(serverLinks || []))

  // ---------------------------------------------- 7. THE FA PASS
  // The production-realistic sequence: SetLanguage('fa') PATCHes the server
  // (the bridge's a.me flips at once — the DOC stamp follows) and the
  // FRAGMENT's lang rides the me CHROME cache, which the sync round's own
  // RefreshChrome refreshes (round.go's chrome-trio law — the battery's
  // fragment_parity_fa does the same RefreshChrome explicitly). One SyncNow
  // between the flip and the reload is exactly what the production loop does.
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('fa')))
  await settle(600)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SyncNow()))
  await settle(600)
  await page.goto(BASE + '/project.html?id=' + SEED_PROJECT_ID, { waitUntil: 'load' })
  const fa = await untilVal(async () => {
    const st = await evalRetry(() => page.evaluate(() => ({
      dir: document.documentElement.getAttribute('dir') || document.documentElement.dir,
      lang: document.documentElement.getAttribute('lang') || document.documentElement.lang,
      notesTab: (document.querySelector('[data-detail-tab="notes"]') || { textContent: '' }).textContent.trim(),
    })))
    return st && st.dir === 'rtl' && st.lang === 'fa' && st.notesTab.includes('یادداشت') ? st : null
  }, 20000)
  check('THE FA PASS: SetLanguage(\'fa\') + the reload → dir=rtl + lang=fa + the fragment\'s own FA tab (یادداشت‌ها)', !!fa, JSON.stringify(fa || {}))
  await page.screenshot({ path: path.join(OUT, '04-fa-detail.png'), fullPage: false })
  // restore EN (the harness belt)
  await evalRetry(() => page.evaluate(() => window.go.desktop.API.SetLanguage('en')))

  // ---------------------------------------------- 8. the verdict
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
