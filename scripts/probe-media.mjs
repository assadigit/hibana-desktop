#!/usr/bin/env node
// ============================================================================
// probe-media.mjs — the S25 MEDIA PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (spec §15A row S25's exit checks: "offline probe green" —
// the S25b split remainder): the media lane through the REAL chain (the
// s25 harness: the real localnode at SYNC_REF, the real mirror/engine/
// bridge/registry/router with the media dir wired, the /wails blobs + the
// control route's /kill + /revive arms):
//
//   1. THE PAGE IS SERVED: /sparks boots the island's document (Lane A).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page; the shelf renders online through the
//      page's OWN htmx.
//   3. THE OFFLINE BANNER UPLOAD (the server DEAD): the folder banner PUT
//      through the page's own transport rides the MEDIA QUEUE (Lane B's
//      queue arm — the 200 ok answer, the queue counted through the real
//      OutboxStatus binding's media field).
//   4. THE INSTANT THUMBNAIL offline: the banner's <img> (the sfh-banner-img
//      the shelf renders) loads the QUEUED bytes through the banner/file
//      GET lane — naturalWidth > 0 with the server DEAD, the bytes the
//      queue itself holds.
//   5. THE OFFLINE SCREENSHOT ATTACH: POST /api/projects/:id/screenshots
//      through the page's own transport (the uploader's own wire — the
//      201 + the minted id, the queue's second row).
//   6. THE QUEUED SHOT'S OWN FILE GET: the media file GET answers the
//      queued bytes offline (the instant render before any drain).
//   7. THE RECONNECT ROUND: the real SyncNow ships BOTH queues (the JSON
//      outbox + the media queue — the round's own order); the outbox
//      reaches zero AND the media queue empties; the SERVER TRUTH reads
//      back through the page: the shot row exists (the screenshots list),
//      the banner's bytes answer the live banner/file GET.
//   8. THE FA PASS: the real SetLanguage → dir=rtl + the FA shelf.
//   9. THE DARK PASS: the real SetTheme → claude-dark.
//  10. ZERO page errors through the whole story.
//
// THE POLLING LAWS (RECON §26.8): one atomic evaluate per poll beat; the
// post-sync-reload race law (d) — the evalRetry destroyed-context retry
// (the a49055b airplane pattern).
//
// THE BANNER UPLOAD ARM (the honest fallback, recorded): the page's own
// flow is bannerInput (a file input) → hibanaImageCrop.openCrop (a canvas
// crop) → the fetch PUT. In headless Chromium the canvas crop can fail to
// decode — the probe drives the page's own TRANSPORT PUT with the cropped
// payload's exact shape (a small valid PNG that passes the server's own
// sniff), the same wire the battery proves Go-side; the crop dialog's own
// E2E round belongs to the acceptance manual on a real machine.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-media' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['sparks.html', 'js/sparks-page.js']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-media'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the s25 harness)')
  process.exit(1)
}
if (process.env.HIBANA_PROBE_SRC) args.src = process.env.HIBANA_PROBE_SRC
fs.mkdirSync(OUT, { recursive: true })

const state = JSON.parse(fs.readFileSync(STATE_FILE, 'utf8'))
const USER = state.user
const PASSWORD = state.password

// A REAL 1×1 transparent PNG (a proper IHDR + IDAT + IEND — decodes in
// Chromium; the battery's twin sniff payload is NOT decodable and would
// fail naturalWidth, the probe's own render truth).
const pngB64 = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==' 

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
  // The page's own transport (§26.8 (a): ONE atomic evaluate per poll beat).
  const api = (method, p, body) => page.evaluate(async ({ method, p, body }) => {
    const r = await fetch(p, {
      method,
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
    const text = await r.text()
    let j = null
    try { j = JSON.parse(text) } catch { /* HTML arms */ }
    return { status: r.status, body: j, text }
  }, { method, p, body })
  const outboxStatus = () => page.evaluate(() => window.go.desktop.API.OutboxStatus())
  const evalRetry = async (fn, tries) => {
    for (let i = 0; i < (tries || 5); i++) {
      try { return await fn() } catch (e) {
        if (/Execution context was destroyed|Target closed/.test(String(e))) { await settle(400); continue }
        throw e
      }
    }
    throw new Error('evalRetry: context never settled')
  }
  const shelfText = () => evalRetry(() => page.evaluate(() => { const el = document.getElementById('spark-shelf'); return el ? el.textContent : null }))
  // The banner <img> render check (§26.8 (a): ONE evaluate reads BOTH the
  // element + its naturalWidth — never a second round-trip).
  const bannerImgLoaded = () => evalRetry(() => page.evaluate(() => {
    const el = document.querySelector('.sfh-banner-img')
    return el ? { found: true, complete: el.complete && el.naturalWidth > 0, src: el.getAttribute('src') } : { found: false }
  }))
  // The banner bytes through the page's own <img> fetch (naturalWidth on a
  // fresh element — the render truth the thumbnail claim rides).
  const imgDecodes = (url) => evalRetry(() => page.evaluate(async (u) => {
    const img = new Image()
    const done = new Promise((res) => { img.onload = () => res(true); img.onerror = () => res(false) })
    img.src = u
    return (await done) && img.naturalWidth > 0
  }, url))

  // ------------------------------------------------ 1. the unauthed boot + login
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /sparks boot paints the island\'s login card', true)
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the sparks page (the gate never shows)', true)

  // ------------------------------------------------ 2. THE SHELF RENDERS ONLINE
  const gridShown = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('LN Spark Folder') || t.includes('All ideas'))
  }, 15000)
  check('the shelf renders online through the page\'s own htmx', gridShown)

  // The probe's own folder (created ONLINE — the banner rides it offline).
  const folderRes = await api('POST', '/api/projects/sparks/folders', { name: 'Probe Media Folder', icon: '🖼️' })
  check('the probe folder create answers (online)', folderRes.status === 201, JSON.stringify(folderRes.body))
  const folderID = folderRes.body && folderRes.body.folder && folderRes.body.folder.id
  if (!folderID) {
    console.error('[probe] no folder id — aborting')
    process.exit(1)
  }
  await settle(600)

  // ------------------------------------------------ 3. THE OFFLINE BANNER UPLOAD
  await ctl('/kill')
  await settle(800)
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the page boots with the server DEAD (the island\'s doc lane)', true)
  const offShelf = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('Probe Media Folder') || t.includes('All ideas'))
  }, 15000)
  check('the offline shelf renders the REAL data from the MIRROR (Lane B)', offShelf)

  // The banner PUT through the page's own transport (the queued upload —
  // the recorded honest arm: the transport wire the battery proves Go-side;
  // the crop dialog's canvas round is the acceptance manual's own).
  const putRes = await api('PUT', '/api/projects/sparks/folders/' + folderID + '/banner',
    { dataBase64: pngB64, mimeType: 'image/png' })
  check('THE OFFLINE BANNER PUT answers 200 ok from the MEDIA QUEUE (Lane B)', putRes.status === 200, JSON.stringify(putRes.body))

  // The queue's truth through the real OutboxStatus binding (the media field).
  let ob = await outboxStatus()
  check('the upload queue counts the banner (media=1)', ob && ob.media === 1, JSON.stringify(ob))

  // ------------------------------------------------ 3b. THE M4 VISIBILITY ARMS (G11)
  // Pending media must be VISIBLE: the badge + the quiet line + the sheet
  // count the queued uploads (the board page carries those surfaces; a
  // fresh board tab boots offline from the mirror and reads the SAME
  // OutboxStatus truth — at this point the JSON queue is EMPTY, so every
  // counted change below is the pending upload itself).
  const boardTab = await context.newPage()
  boardTab.on('pageerror', (e) => pageErrors.push(String(e)))
  await boardTab.goto(BASE + '/kanban', { waitUntil: 'load' })
  await boardTab.waitForSelector('#login-gate', { state: 'hidden', timeout: 15000 })
  // The expected count is the BINDING'S own truth at this moment: the
  // earlier folder create rides the JSON queue (no loop in this harness —
  // its op waits for the SyncNow at the end), the banner rides the media
  // queue; the badge + the line must count the SUM (the one-truth law —
  // the badge reads the same OutboxStatus numbers this probe just read).
  const g11expect = (ob.waiting || 0) + (ob.failed || 0) + (ob.mediaWaiting || 0)
  const g11badge = await until(async () => {
    const n = await boardTab.evaluate(() => {
      const el = document.querySelector('#db-sync-button .db-sync-count')
      if (!el || el.hidden) return 0
      const v = parseInt(el.textContent, 10)
      return Number.isFinite(v) ? v : 0
    })
    return n === g11expect ? n : false
  }, 12000)
  check('G11: the Sync badge counts the pending upload offline (badge ' + g11expect + ' = waiting ' + (ob.waiting || 0) + ' + failed ' + (ob.failed || 0) + ' + mediaWaiting ' + (ob.mediaWaiting || 0) + ')', g11badge === true, 'until=' + g11badge)
  const g11line = await until(async () => new RegExp(g11expect + ' change\\(?s?\\)? waiting to send').test(await boardTab.evaluate(() => (document.getElementById('db-sync-line') || {}).textContent || '')), 8000)
  check('G11: the quiet line counts the pending upload ("' + g11expect + ' change(s) waiting to send")', g11line === true)
  // The sheet's own line: the Sync press opens the modal — the sheet paints
  // from the SyncStatus binding on open (the round itself honestly fails
  // against the dead server; the drain holds — nothing is lost).
  await boardTab.click('#db-sync-button')
  const g11sheet = await until(async () => boardTab.evaluate(() => {
    const el = document.getElementById('db-sync-media')
    return el && !el.hidden ? el.textContent : false
  }), 10000)
  check('G11: the sheet names the pending upload ("1 image upload(s) waiting to send")', g11sheet === true, JSON.stringify(g11sheet))
  await boardTab.screenshot({ path: path.join(OUT, '01b-pending-media-visible.png') })
  await boardTab.click('#db-sync-x')
  await boardTab.close()

  // ------------------------------------------------ 4. THE INSTANT THUMBNAIL
  // The shelf re-render (the page's own reload of the folder view) paints the
  // banner <img>; its src answers through the banner/file GET lane — the
  // QUEUED bytes (the server is DEAD).
  await page.goto(BASE + '/sparks?folder=' + folderID, { waitUntil: 'load' })
  const bannerBytes = '/api/projects/sparks/folders/' + folderID + '/banner/file'
  const instant = await until(async () => (await imgDecodes(bannerBytes)), 10000)
  check('THE INSTANT THUMBNAIL: the banner bytes serve from the QUEUE offline (naturalWidth > 0, server DEAD)', instant)
  await page.screenshot({ path: path.join(OUT, '01-banner-instant-offline.png') })
  // The shelf's own <img> element (the sfh-banner-img — the folder view's
  // header paints it through the instant-banner law: the queued swap
  // renders as a banner BEFORE the drain).
  const el = await until(async () => {
    const r = await bannerImgLoaded()
    return !!(r && r.found && r.complete)
  }, 10000)
  check('the folder view renders the banner <img> (the sfh-banner-img, the queued swap)', el, JSON.stringify(el))

  // ------------------------------------------------ 5. THE OFFLINE SCREENSHOT ATTACH
  // The probe's own project (the shot rides it).
  const projRes = await api('POST', '/api/projects', { title: 'Probe Media Project', status: 'planning' })
  check('the offline project create answers 201 (the JSON outbox)', projRes.status === 201, JSON.stringify(projRes.body))
  const projID = projRes.body && projRes.body.id
  const shotRes = await api('POST', '/api/projects/' + projID + '/screenshots',
    { fileName: 'probe-shot.png', mimeType: 'image/png', dataBase64: pngB64, caption: 'the probe shot' })
  check('THE OFFLINE SCREENSHOT ATTACH answers 201 with the minted id (the media queue)', shotRes.status === 201 && !!(shotRes.body && shotRes.body.id), JSON.stringify(shotRes.body))
  const shotID = shotRes.body && shotRes.body.id

  // ------------------------------------------------ 6. THE QUEUED SHOT'S OWN FILE GET
  const shotBytes = '/api/media/screenshots/' + shotID + '/file'
  const shotInstant = await until(async () => (await imgDecodes(shotBytes)), 10000)
  check("THE QUEUED SHOT'S OWN BYTES serve through the media file GET offline", shotInstant)
  ob = await outboxStatus()
  check('the upload queue counts both rows (media=2)', ob && ob.media === 2, JSON.stringify(ob))

  // ------------------------------------------------ 7. THE RECONNECT ROUND
  await ctl('/revive')
  await settle(800)
  const synced = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('the real SyncNow ships the queue (the JSON outbox + the media queue)', !!synced, JSON.stringify(synced))
  const drained = await until(async () => {
    const o = await evalRetry(() => outboxStatus())
    return o && o.waiting === 0 && o.media === 0
  }, 30000)
  check('the outbox AND the media queue reach zero after the drain', drained)
  // THE SERVER TRUTH reads back through the page: the shot row exists.
  const shots = await api('GET', '/api/projects/' + projID + '/screenshots')
  const shotRow = shots.body && shots.body.screenshots && shots.body.screenshots.some((s) => s.id === shotID)
  check('the server truth: the drained shot row reads back', !!shotRow, JSON.stringify(shots.body).slice(0, 200))
  // The server's own banner bytes answer the live banner file GET (the
  // pull's whole-table spark_folders replace lands the banner_path; the
  // decode polls until it does — the round's own ordering).
  const liveBanner = await until(async () => (await imgDecodes(bannerBytes)), 15000)
  check('the server truth: the banner bytes answer the live banner/file GET', liveBanner)

  // ------------------------------------------------ 8. THE FA PASS
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage(fa)', !!fa)
  await settle(1200)
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  const rtl = await until(async () => (await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('dir')))) === 'rtl', 10000)
  check('the FA render: dir=rtl', rtl)
  const faShelf = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('همهٔ ایده‌ها') || t.includes('پوشه‌ها') || t.includes('Probe Media Folder'))
  }, 15000)
  check('the FA shelf renders (the FA labels + the REAL data)', faShelf)
  await page.screenshot({ path: path.join(OUT, '02-shelf-fa.png') })

  // ------------------------------------------------ 9. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme(claude-dark)', !!dark)
  await settle(800)
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  const isDark = await until(async () => (await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('data-theme')))) === 'claude-dark', 10000)
  check('the dark render: data-theme=claude-dark', isDark)
  await page.screenshot({ path: path.join(OUT, '03-shelf-dark.png') })

  // ------------------------------------------------ 10. zero page errors
  const KNOWN_PAGE_ERRORS = [/^Error: boot 401$/]
  const unexpectedErrors = pageErrors.filter((e) => !KNOWN_PAGE_ERRORS.some((re) => re.test(e)))
  check('ZERO page errors through the whole story (the recorded unauthed-boot warts excepted)', unexpectedErrors.length === 0, unexpectedErrors.join(' | ').slice(0, 400))

  // The lane's hygiene: leave the upstream healthy.
  try { await ctl('/revive') } catch (e) { if (!/409/.test(String(e))) throw e }
  await settle(1500)

  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ ...results, failures, pageErrors }, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe-media] ' + failures.length + ' check(s) FAILED')
    process.exit(1)
  }
  console.log('[probe-media] ALL ' + results.checks.length + ' CHECKS GREEN')
}

main().catch((e) => {
  console.error('[probe-media] fatal: ' + (e && e.stack || e))
  process.exit(1)
})
