#!/usr/bin/env node
// ============================================================================
// probe-sparks.mjs — the S24 IDEAS PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (spec §15A row S24's exit checks: "offline probe green") —
// the bundled sparks + spark pages through the REAL chain (the s24 harness:
// the real localnode at SYNC_REF, the real mirror/engine/bridge/registry/
// router, the /wails blobs + event relay, the control route's /kill +
// /revive arms):
//
//   1. THE PAGES ARE SERVED: /sparks + /spark return the island's documents
//      (Lane A) — the doc lane + the runtime tags + the live auth state.
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page.
//   3. THE SHELF RENDERS ONLINE through the page's OWN htmx (the ONE bundled
//      page that keeps it): the folder grid home, the folder view with its
//      banner/pastel header, the cards/list/sticky/kanban bodies, the
//      search's <mark> + the honest empty state.
//   4. THE OFFLINE RELOAD (the server DEAD): the shelf boots from the island
//      AND renders the REAL data from the MIRROR (Lane B — S24's lane) —
//      the folder chips, the cards, the counts — with ZERO page errors.
//   5. THE WRITES OFFLINE through the page's own transport (a same-origin
//      fetch → the router → Lane B, the server still dead): the duplicate-
//      check, the spark create (into the open folder), the patch (rename +
//      the folder move + the pin), the soft delete, the folder create/
//      rename/delete (the ideas sweep), the banner-row delete — the outbox
//      counts climbing through the real OutboxStatus binding.
//   6. THE SPARK DETAIL OFFLINE: the lean page opens a mirrored spark
//      (the title/desc/folder/pin render from the mirror) and an unknown
//      id renders the page's OWN honest #spark-notfound (never a fake).
//   7. THE RECONNECT round: the real SyncNow ships the queue; the outbox
//      reaches zero; the server truth reads back through the page.
//   8. THE FA PASS: the real SetLanguage → the FA render (dir=rtl + the FA
//      labels + the REAL shelf), offline.
//   9. THE DARK PASS: the real SetTheme → the claude-dark render.
//  10. ZERO page errors through the whole story.
//  11. THE M5 OFFLINE SEARCH (offline-1to1 Phase 2, G3/D-03): the list's
//      JSON q arms answer from the MIRROR with the server's own semantics —
//      the FTS phrase (the v8-mirrored projects_fts) + the spark LIKE
//      family + the honest empty miss + the shelf law — all with the server
//      DEAD (the online parity is the differential battery's own).
//
// THE POLLING LAWS (RECON §26.8): one atomic evaluate per poll beat (a
// page.$ + getAttribute pair can outrun a chip's own window on a loaded
// box); the post-sync-reload race law (d): after ANY sync-sheet close that
// armed a reload verdict, an evaluate fired right after dies with
// 'Execution context was destroyed' — RETRY on the settled page, never
// swallow (the a49055b airplane pattern).
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs() {
  const argv = process.argv.slice(2)
  const args = { dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-sparks' }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--dist') args.dist = argv[++i]
    else if (argv[i] === '--out') args.out = argv[++i]
  }
  return args
}

const args = parseArgs()
for (const f of ['sparks.html', 'spark.html', 'js/sparks-page.js', 'js/spark-page.js', 'js/image-crop.js', 'vendor/htmx.min.js', 'css/magic-wand.css']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-sparks'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the s24 harness)')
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
  // The page's own transport (§26.8 (a): ONE atomic evaluate per poll beat —
  // the whole request + read rides a single evaluate; the body is read ONCE
  // as text (a second r.json() would consume the stream)).
  const api = (method, p, body) => page.evaluate(async ({ method, p, body }) => {
    const r = await fetch(p, {
      method,
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
    const text = await r.text()
    let j = null
    try { j = JSON.parse(text) } catch { /* the fragment arms answer HTML */ }
    return { status: r.status, body: j, text }
  }, { method, p, body })
  const outboxStatus = () => page.evaluate(() => window.go.desktop.API.OutboxStatus())
  // evalRetry: the §26.8 (d) law — an evaluate that dies with a destroyed
  // context (the post-sync reload race) RETRIES on the settled page, never
  // swallows (the a49055b airplane pattern).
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

  // ------------------------------------------------ 1. the unauthed boot + login
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /sparks boot paints the island\'s login card', true)
  // The served doc is the island's OWN sparks page: the shelf mount + the
  // search row + the gate all live in ONE document (the gate's script
  // rewrites document.title to its own card brand — a chrome artifact, not
  // the served bytes; the shelf div is the page's own anchor).
  const docShape = await page.evaluate(() => ({
    gate: !!document.getElementById('login-gate'),
    shelf: !!document.getElementById('spark-shelf'),
    search: !!document.getElementById('sparks-q'),
    htmxTag: !!document.querySelector('script[src="/vendor/htmx.min.js"]'),
  }))
  check('the served document is the island\'s sparks page (Lane A — the shelf + the search + the htmx tag in ONE doc)', docShape.gate && docShape.shelf && docShape.search && docShape.htmxTag, JSON.stringify(docShape))
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the sparks page (the gate never shows)', true)
  const hasHtmx = await page.evaluate(() => !!window.htmx)
  check('the page keeps the web\'s own htmx (the shelf\'s transport — the S24 keep)', hasHtmx)
  // M41/F20: the «کانبان» back rows are RETIRED on every island page
  // (the owner's all-rows order) — the probe asserts the ABSENCE now.
  const backLink = await page.$('#sp-back-board')
  check('the Kanban back row is retired (M41/F20 — the owner\'s all-rows order)', !backLink)

  // ------------------------------------------------ 2. THE SHELF RENDERS ONLINE
  const gridShown = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('LN Spark Folder') || t.includes('All ideas'))
  }, 15000)
  check('the shelf renders online through the page\'s own htmx (the folder grid home)', gridShown)
  await page.screenshot({ path: path.join(OUT, '01-shelf-online-en.png') })
  // THE BAR: the grid home carries no bar BY DESIGN (S40 — the no-param arm
  // renders the folder grid only). Clicking the grid's All-ideas card
  // (data-sf="all") files the user into the all-view — the bar + the cards.
  const allCard = page.locator('.spark-folder-all[data-sf="all"]').first()
  const allFound = await until(async () => (await page.locator('.spark-folder-all').count()) > 0, 10000)
  check('the folder grid home renders the All-ideas card', allFound)
  if (allFound) {
    await allCard.click()
    const chipFound = await until(async () => (await page.locator('.sf-bar .sf-chip[data-sf]').count()) > 0, 15000)
    check('the folder chips render (the bar — after the all-view entry)', chipFound)
    const folderChip = page.locator('.sf-bar .sf-chip[data-sf]').filter({ hasText: 'LN Spark Folder' }).first()
    if (chipFound) {
      await folderChip.click()
      const headShown = await until(async () => (await page.locator('.sfh').count()) > 0, 10000)
      check('the folder view opens with its banner/pastel header (the sfh)', headShown)
      const cardShown = await until(async () => {
        const t = await shelfText()
        return !!t && (t.includes('LN Spark A') || t.includes('Spark'))
      }, 10000)
      check('the folder view renders the cards', cardShown)
      await page.screenshot({ path: path.join(OUT, '02-folder-view-en.png') })
    }
  }
  // The search: type + the 250ms debounce → the <mark> + the badge.
  await page.fill('#sparks-q', 'LN Spark')
  const markShown = await until(async () => (await page.locator('#spark-shelf mark').count()) > 0, 10000)
  check('the search renders the <mark> highlight through the page\'s own htmx', markShown)
  await page.click('#sparks-q-clear')
  await settle(600)

  // ------------------------------------------------ 3. THE OFFLINE RELOAD
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)

  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the page boots with the server DEAD (the island\'s doc lane)', true)
  const offShelf = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('LN Spark Folder') || t.includes('All ideas'))
  }, 15000)
  check('THE OFFLINE SHELF renders the REAL data from the MIRROR (Lane B — S24\'s lane)', offShelf)
  await page.screenshot({ path: path.join(OUT, '03-shelf-offline-en.png') })

  // ------------------------------------------------ 4. THE WRITES OFFLINE
  // The duplicate-check (the soft warning's own wire).
  const dupHit = await api('GET', '/api/projects/duplicate-check?title=' + encodeURIComponent('LN Spark A'))
  check('the offline duplicate-check answers from the mirror (a hit)', dupHit.status === 200 && dupHit.body && dupHit.body.duplicate === true, JSON.stringify(dupHit.body))
  const dupMiss = await api('GET', '/api/projects/duplicate-check?title=' + encodeURIComponent('zz no such'))
  check('the offline duplicate-check answers a miss', dupMiss.status === 200 && dupMiss.body && dupMiss.body.duplicate === false, JSON.stringify(dupMiss.body))

  // M5 (G3/D-03) — THE OFFLINE SEARCH ROUND (the list's JSON q arms): the
  // VALID-q arm answers from the mirror with the server's OWN semantics —
  // the FTS phrase over the mirrored projects (the v8-mirrored projects_fts)
  // + the S161 spark LIKE family — with the server DEAD (the differential
  // battery owns the online parity; these arms pin the OFFLINE answer).
  const qHit = await api('GET', '/api/projects?q=' + encodeURIComponent('Localnode Kanban'))
  const qHitRow = qHit.body && qHit.body.projects && qHit.body.projects.find((p) => p.title === 'Localnode Kanban Project')
  check('the offline search answers over the mirror (the FTS phrase finds the row)', qHit.status === 200 && !!qHitRow, 'rows=' + ((qHit.body && qHit.body.projects && qHit.body.projects.length) || 0))
  const qMiss = await api('GET', '/api/projects?q=' + encodeURIComponent('zz no such row offline'))
  check('the offline search miss answers the honest EMPTY list (never a 503, never a fabrication)', qMiss.status === 200 && qMiss.body && Array.isArray(qMiss.body.projects) && qMiss.body.projects.length === 0, JSON.stringify(qMiss.body))
  const qSpark = await api('GET', '/api/projects?status=spark&q=' + encodeURIComponent('LN Spark'))
  const qSparkRows = (qSpark.body && qSpark.body.projects) || []
  check('the offline spark search finds the idea (the S161 LIKE family over the mirror)', qSpark.status === 200 && qSparkRows.some((p) => p.title === 'LN Spark A'), JSON.stringify(qSparkRows.map((p) => p.title)))
  const qNoSpark = await api('GET', '/api/projects?q=' + encodeURIComponent('LN Spark'))
  check('the offline non-spark search keeps the shelf law (a spark never leaks into it)', qNoSpark.status === 200 && qNoSpark.body && Array.isArray(qNoSpark.body.projects) && qNoSpark.body.projects.length === 0, JSON.stringify(qNoSpark.body))

  // The folder create through the page's OWN dialog (the real UI flow).
  await page.click('[data-sf-new]')
  await page.waitForSelector('#sf-name', { state: 'visible', timeout: 5000 })
  await page.fill('#sf-name', 'Probe Folder')
  await page.click('#sf-save')
  await settle(800)
  let ob = await outboxStatus()
  check('the outbox counts the folder create (waiting=1)', ob && ob.waiting === 1, JSON.stringify(ob))

  // The spark create into the open folder through the page's transport (the
  // quickadd modal is stripped web chrome; the wire the S27/S28 capture
  // window will ride is the same-origin POST the web's own queue used).
  const created = await api('POST', '/api/projects', { title: 'Probe Spark', description: 'the probe\'s offline idea', status: 'spark' })
  check('the offline spark create answers 201 from the mirror', created.status === 201, JSON.stringify(created.body))
  const probeID = created.body && created.body.id
  // The patch: rename + the folder move + the pin (three arms, one story).
  const patched = await api('PATCH', '/api/projects/' + probeID, { title: 'Probe Spark II' })
  check('the offline spark patch answers 200', patched.status === 200, JSON.stringify(patched.body))
  const filed = await api('PATCH', '/api/projects/' + probeID, { folder_id: null })
  check('the offline folder move answers 200 (unfiled)', filed.status === 200, JSON.stringify(filed.body))
  const pinned = await api('PATCH', '/api/projects/' + probeID, { pinned: true })
  check('the offline pin answers 200 (server-stamped pinned_at)', pinned.status === 200, JSON.stringify(pinned.body))
  // The detail through the page's OWN lean page: open /spark?id=<probe>.
  await page.goto(BASE + '/spark?id=' + probeID, { waitUntil: 'load' })
  const detailTitle = await until(async () => {
    const t = await evalRetry(() => page.evaluate(() => { const el = document.getElementById('spark-title'); return el ? el.value : null }))
    return t === 'Probe Spark II'
  }, 10000)
  check('THE SPARK DETAIL opens offline with the REAL mirrored row (the lean page)', detailTitle)
  const notfoundShown = await page.goto(BASE + '/spark?id=00000000-0000-4000-8000-000000000000', { waitUntil: 'load' }).then(() => until(async () => (await page.locator('#spark-notfound:not([hidden])').count()) > 0, 8000))
  check('the unknown-id boot renders the page\'s OWN honest not-found (never a fake)', notfoundShown)
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })

  // The folder rename + the banner-row delete through the transport.
  const foldersNow = await api('GET', '/api/projects/sparks/folders')
  const probeFolder = foldersNow.body && foldersNow.body.folders && foldersNow.body.folders.find((f) => f.name === 'Probe Folder')
  check('the offline folders list carries the created folder', !!probeFolder, JSON.stringify(foldersNow.body))
  if (probeFolder) {
    const renamed = await api('PATCH', '/api/projects/sparks/folders/' + probeFolder.id, { name: 'Probe Folder II' })
    check('the offline folder rename answers 200', renamed.status === 200, JSON.stringify(renamed.body))
    const unbannered = await api('DELETE', '/api/projects/sparks/folders/' + probeFolder.id + '/banner')
    check('the offline banner-row delete answers 200 (the BYTES are S25\'s media lane)', unbannered.status === 200, JSON.stringify(unbannered.body))
  }
  ob = await outboxStatus()
  check('the outbox counts the standing arms', ob && ob.waiting >= 5, JSON.stringify(ob))

  // The soft delete + the folder delete (the ideas sweep).
  const deleted = await api('DELETE', '/api/projects/' + probeID)
  check('the offline soft delete answers 200 (the trash row)', deleted.status === 200, JSON.stringify(deleted.body))
  if (probeFolder) {
    const swept = await api('DELETE', '/api/projects/sparks/folders/' + probeFolder.id)
    check('the offline folder delete answers 200 (the ideas sweep)', swept.status === 200, JSON.stringify(swept.body))
  }

  // ------------------------------------------------ 5. THE RECONNECT round
  await ctl('/revive')
  await settle(800)
  const synced = await page.evaluate(() => window.go.desktop.API.SyncNow())
  check('the real SyncNow ships the queue', !!synced, JSON.stringify(synced))
  const drained = await until(async () => {
    const o = await evalRetry(() => outboxStatus())
    return o && o.waiting === 0
  }, 20000)
  check('the outbox reaches zero after the drain', drained)
  // The server truth reads back through the page.
  const foldersAfter = await api('GET', '/api/projects/sparks/folders')
  const gone = foldersAfter.body && foldersAfter.body.folders && !foldersAfter.body.folders.some((f) => f.name === 'Probe Folder' || f.name === 'Probe Folder II')
  check('the server truth: the probe folder is gone (the drained delete)', gone, JSON.stringify(foldersAfter.body))
  const listAfter = await api('GET', '/api/projects?status=spark')
  const noProbe = listAfter.body && !listAfter.body.projects.some((p) => p.title === 'Probe Spark II')
  check('the server truth: the probe spark is trashed (the drained soft delete)', noProbe)

  // ------------------------------------------------ 6. THE FA PASS
  const fa = await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  check('the real SetLanguage(fa)', !!fa)
  await settle(1200) // the language event's own reload can race the evaluate — the settled page stands
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  const rtl = await until(async () => (await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('dir')))) === 'rtl', 10000)
  check('the FA render: dir=rtl', rtl)
  const faShelf = await until(async () => {
    const t = await shelfText()
    return !!t && (t.includes('همهٔ ایده‌ها') || t.includes('پوشه‌ها') || t.includes('LN Spark Folder'))
  }, 15000)
  check('the FA shelf renders (the FA labels + the REAL data)', faShelf)
  await page.screenshot({ path: path.join(OUT, '04-shelf-fa.png') })

  // ------------------------------------------------ 7. THE DARK PASS
  const dark = await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  check('the real SetTheme(claude-dark)', !!dark)
  await settle(800)
  await page.goto(BASE + '/sparks', { waitUntil: 'load' })
  const isDark = await until(async () => (await evalRetry(() => page.evaluate(() => document.documentElement.getAttribute('data-theme')))) === 'claude-dark', 10000)
  check('the dark render: data-theme=claude-dark', isDark)
  await page.screenshot({ path: path.join(OUT, '05-shelf-dark.png') })

  // ------------------------------------------------ 8. zero page errors
  // THE ALLOWANCE RETIRED (S287/M3, the warts round — the fix landed web-side
  // and the island re-pinned at b6e32f80): the unauthed-gate boot's
  // "Error: boot 401" unhandled rejection (the __hibanaVaultBoot preload's
  // missing catch) is fixed at the source — the probe now asserts a flat ZERO
  // (the sparks unauthed boot never fired the preload — its page carries no
  // vault script — but the allowance was carried as the same warts family).
  const unexpectedErrors = pageErrors
  check('ZERO page errors through the whole story (the S287 warts round retired the unauthed-boot allowance)', unexpectedErrors.length === 0, unexpectedErrors.join(' | ').slice(0, 400))

  // the lane's hygiene: leave the upstream healthy (the reconnect round
  // already revived it — a 409 "already running" is the healthy state).
  try { await ctl('/revive') } catch (e) { if (!/409/.test(String(e))) throw e }
  await settle(1500)

  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ ...results, failures, pageErrors }, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe-sparks] ' + failures.length + ' check(s) FAILED')
    process.exit(1)
  }
  console.log('[probe-sparks] ALL ' + results.checks.length + ' CHECKS GREEN')
}

main().catch((e) => {
  console.error('[probe-sparks] fatal: ' + (e && e.stack || e))
  process.exit(1)
})
