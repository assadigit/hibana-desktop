#!/usr/bin/env node
// ============================================================================
// probe-notes.mjs — the S22 + S23 NOTES PAGE PROBE (Chromium via Playwright).
//
// WHAT IT PROVES (spec §15A rows S22 + S23's exit checks: "offline probe
// green") — the bundled notes page through the REAL chain, the harness of
// internal/loopback/s22_test.go (the real localnode at SYNC_REF, the real
// mirror/engine/bridge/registry/router, the /wails blob dispatcher + event
// relay):
//
//   1. THE PAGE IS SERVED: /notes returns the island's document (Lane A —
//      the doc lane + the runtime tags + the live auth state).
//   2. THE LOGIN GATE: the unauthed boot paints the card; the real login
//      round-trip boots the page (the reveal lifts — notes-page.js's own
//      hibana:page-ready).
//   3. THE VAULT RENDERS ONLINE through the real chain (Lane C): the tree,
//      the fixture folder, the note cards.
//   4. THE OFFLINE RELOAD (the server DEAD): the page boots from the island
//      AND the vault panes render the REAL data from the MIRROR (Lane B —
//      S23's lane; the S22-era honest Retry state RETIRED with it): the
//      tree, the note index, the cards — with ZERO page errors.
//   5. THE QUICK-NOTES ARMS OFFLINE through the page's own transport (a
//      same-origin fetch → the router → Lane B, the server still dead):
//      the list read, the note + list creates, the item add + toggle, the
//      patch, the archive fragment, the reorder, the delete + restore, and
//      the move — the outbox counts climbing through the real OutboxStatus
//      binding, the sheet's Notes area through the real SyncStatus.
//   6. THE VAULT ARMS OFFLINE (S23) through the page's OWN UI: the note
//      opens (the card click → the editor), THE AUTOSAVE (the editor's own
//      900ms debounced save — the real page flow, not a raw PATCH), the
//      trash view (the smart view + the restore/delete-forever buttons),
//      the trash round on a sacrificial note (the real kebab → Move to
//      Trash → the trash view → Delete forever), the export.md (the real
//      kebab → the browser download, asserted by filename + bytes) + the
//      transport bytes, and the two IMPORTS (sparks + quick notes → the
//      created counts + the tree's new folders after the offline reload).
//   7. THE RECONNECT round: the real SyncNow ships the queue; the outbox
//      reaches zero; the server truth reads back through the page (the
//      S22 story's notes + the S23 story's autosave, restore, purge and
//      imports all live server-side).
//   8. THE FA PASS: the real SetLanguage → the SyncNow round's chrome
//      refresh → the FA render (dir=rtl + the FA vault labels + the REAL
//      tree), offline.
//   9. THE DARK PASS: the real SetTheme → the claude-dark render.
//  10. ZERO page errors through the whole story (the one recorded upstream
//      unauthed-boot wart excepted — see the allowance below).
//
// THE S22 SURFACE LAW (the honest reading, recorded in RECON): the notes
// page's OWN controller drives /api/vault/* — S23 made it Lane B, so the
// offline vault now renders the REAL mirrored data (the S82/S84 Retry
// design retired with the lane). The quick-notes family (PARITY row 13's
// /api/notes)
// has NO page surface on this page (the widget + the FAB live on the ONLINE
// dashboard/whiteboard, and the FAB is stripped from the island — the S27/S28
// rounds own capture), so the probe drives the family through the page's own
// TRANSPORT (the same-origin fetch the web pages themselves use — the exact
// wire the S27/S28 capture window will ride).
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs(argv) {
  const a = { src: '/home/z/hibana-source', dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-notes', port: 3143 }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--src') a.src = argv[++i]
    else if (argv[i] === '--dist') a.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') a.out = argv[++i]
    else if (argv[i] === '--port') a.port = parseInt(argv[i + 1], 10)
    else { console.error('[probe] unknown arg ' + argv[i]); process.exit(1) }
  }
  return a
}

const args = parseArgs(process.argv.slice(2))
for (const f of ['notes.html', 'js/notes-page.js', 'js/magic-wand.js', 'js/emoji-data.js', 'css/notes.css', 'css/magic-wand.css']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

const BASE = process.env.HIBANA_PROBE_BASE
const CONTROL = process.env.HIBANA_PROBE_CONTROL
const STATE_FILE = process.env.HIBANA_PROBE_STATE_FILE
const OUT = process.env.HIBANA_PROBE_OUT || '/tmp/probe-notes'
if (!BASE || !CONTROL || !STATE_FILE) {
  console.error('[probe] HIBANA_PROBE_BASE/HIBANA_PROBE_CONTROL/HIBANA_PROBE_STATE_FILE must be set (the s22 harness)')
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
  // The page's own transport: a same-origin fetch INSIDE the page (the exact
  // wire the web pages use — the router consults Lane B before Lane C). The
  // body is read ONCE as text (a failed r.json() would consume the stream —
  // the fragment arms would answer an empty text on the second read).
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
  const sheetStatus = () => page.evaluate(() => window.go.desktop.API.SyncStatus())
  // saveChipReached polls the editor's own save chip ATOMICALLY (one evaluate
  // per beat — a page.$ + getAttribute pair can outrun the chip's 2200ms
  // 'saved' window on a loaded box). The fallback: 'idle' observed AFTER
  // 'dirty' can only mean the debounced save landed (the 'saved' state's own
  // 2200ms timer is the only path back to idle; 'error' is sticky).
  const saveChipReached = async (timeout) => {
    let sawDirty = false
    return until(async () => {
      const st = await page.evaluate(() => { const el = document.querySelector('[data-vault-save]'); return el ? el.getAttribute('data-state') : null })
      if (st === 'dirty' || st === 'saving') sawDirty = true
      return st === 'saved' || (sawDirty && st === 'idle')
    }, timeout || 8000)
  }

  // ------------------------------------------------ 1. the unauthed boot + login
  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'visible', timeout: 8000 })
  check('the unauth /notes boot paints the island\'s login card', true)
  const docTitle = await page.evaluate(() => document.title)
  check('the served document is the island\'s notes page (Lane A)', docTitle === 'Notes — Hibana', 'title=' + docTitle)
  await page.fill('#login-gate-login', USER)
  await page.fill('#login-gate-password', PASSWORD)
  await page.click('#login-gate-submit')
  await settle(1500) // the login round-trip + the gate's reload
  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('the real login round-trip boots the notes page (the gate never shows)', true)

  // ------------------------------------------------ 2. THE VAULT RENDERS ONLINE
  // The tree + the cards land through the real chain (Lane C — S23's lane;
  // the page reveals itself on the first real paint).
  const folderShown = await until(async () => {
    const el = await page.$('[data-vault-tree]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('LN Vault Folder')
  }, 15000)
  check('the vault tree renders online through the real chain (the fixture folder)', folderShown)
  const cardShown = await until(async () => {
    const el = await page.$('[data-vault-cards]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('LN vault note 1')
  }, 15000)
  check('the vault cards render online (the fixture note)', cardShown)
  const veilHidden = await page.evaluate(() => { const v = document.getElementById('hibana-page-loader'); return !v || v.classList.contains('is-hidden') })
  check('the page reveals itself (notes-page.js\'s own page-ready belt)', veilHidden)
  await page.screenshot({ path: path.join(OUT, '01-vault-online-en.png') })

  // ------------------------------------------------ 3. THE OFFLINE RELOAD
  // (diagnostic first: the mirror's warm + me-cache state)
  const ms = await (await fetch(CONTROL + '/mirror-state')).json()
  console.log('  [diag] mirror-state: ' + JSON.stringify(ms))
  await ctl('/kill')
  await settle(500)

  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  check('THE OFFLINE RELOAD: the page boots with the server DEAD (the island\'s doc lane)', true)
  // S23: the vault panes render the REAL data from the MIRROR (Lane B) —
  // the S22-era honest Retry state (the S82/S84 design) RETIRED with the
  // lane: the tree (the folders + the S105 note index) + the cards all
  // serve from the mirrored vault_notes/note_folders.
  const bootOffline = await api('GET', '/api/vault/bootstrap')
  check('the offline BOOTSTRAP serves from the mirror (the tree + the counts)', bootOffline.status === 200 && bootOffline.body && bootOffline.body.counts && bootOffline.body.counts.all >= 1 && Array.isArray(bootOffline.body.folders), JSON.stringify(bootOffline.body && bootOffline.body.counts))
  const offlineTree = await until(async () => {
    const el = await page.$('[data-vault-tree]')
    if (!el) return false
    return (await el.textContent()).includes('LN Vault Folder')
  }, 12000)
  check('the offline vault renders the REAL tree (the fixture folder, Lane B)', offlineTree)
  // The S105 note index: expand the fixture folder's twisty → the nested
  // note row renders (the Obsidian-style tree).
  const fixFolderId = ((bootOffline.body && bootOffline.body.folders) || []).find((f) => f.name === 'LN Vault Folder')
  const tw = fixFolderId ? await page.$('[data-vault-tw="' + fixFolderId.id + '"]') : null
  if (tw) await tw.click()
  const noteRowShown = await until(async () => {
    const el = await page.$('[data-vault-tree]')
    if (!el) return false
    return (await el.textContent()).includes('LN vault note 1')
  }, 8000)
  check('the expanded folder nests its note row (the S105 note index, from the mirror)', noteRowShown)
  const offlineCards = await until(async () => {
    const el = await page.$('[data-vault-cards]')
    if (!el) return false
    return (await el.textContent()).includes('LN vault note 1')
  }, 12000)
  check('the offline vault renders the REAL cards (the fixture note, Lane B)', offlineCards)
  const vaultListOffline = await api('GET', '/api/vault/notes')
  const fixCard = (vaultListOffline.body.notes || []).find((n) => n.title === 'LN vault note 1')
  check('the offline card list serves the fixture (the excerpt + the word count)', !!fixCard && fixCard.excerpt === 'Localnode fixture vault note body.' && fixCard.word_count === 5, JSON.stringify(fixCard && fixCard.excerpt))
  const htmlLang = await page.evaluate(() => document.documentElement.getAttribute('lang'))
  check('the offline document carries the serve-time language stamp (en)', htmlLang === 'en', 'lang=' + htmlLang)
  // M41/F20: the «کانبان» back rows are RETIRED on every island page
  // (the owner's all-rows order) — the probe asserts the ABSENCE now.
  const backLink = await page.locator('#nt-back-board').count()
  check('the Kanban back row is retired (M41/F20 — the owner\'s all-rows order)', backLink === 0)
  await page.screenshot({ path: path.join(OUT, '02-vault-offline-retry.png') })

  // ------------------------------------------------ 4. THE QUICK-NOTES ARMS OFFLINE
  // (the page's own transport → Lane B, the server still dead)
  const fixList = await api('GET', '/api/notes')
  check('the offline LIST read serves from the MIRROR (Lane B)', fixList.status === 200 && fixList.body && fixList.body.total >= 2 && Array.isArray(fixList.body.notes), 'total=' + (fixList.body && fixList.body.total))
  const fixSticky = (fixList.body.notes || []).find((n) => n.title === 'LN sticky note')
  const fixChecklist = (fixList.body.notes || []).find((n) => n.title === 'LN checklist')
  check('the fixtures are on the offline list', !!fixSticky && !!fixChecklist)

  // CREATE a note.
  const created = await api('POST', '/api/notes', { kind: 'note', content: 'S22 offline note body', color: 'blue' })
  check('the offline CREATE answers 201 {ok,id} through the page transport', created.status === 201 && created.body && created.body.ok === true && !!created.body.id, JSON.stringify(created.body))
  const noteID = created.body && created.body.id
  let ob = await outboxStatus()
  check('the outbox counts the create (waiting=1)', ob && ob.waiting === 1, JSON.stringify(ob))

  // CREATE a list.
  const createdList = await api('POST', '/api/notes', { kind: 'list', title: 'S22 offline list', content: 'first offline item\nsecond offline item' })
  check('the offline LIST create answers 201', createdList.status === 201 && createdList.body && createdList.body.ok === true, JSON.stringify(createdList.body))
  const listID = createdList.body && createdList.body.id
  ob = await outboxStatus()
  check('the outbox counts both creates (waiting=2)', ob && ob.waiting === 2, JSON.stringify(ob))

  // ADD an item (multi-line).
  const added = await api('POST', '/api/notes/list/' + listID, { text: 'third offline item\n\nfourth offline item' })
  check('the offline item ADD answers {ok:true}', added.status === 200 && added.body && added.body.ok === true, JSON.stringify(added.body))

  // TOGGLE an item (the ITEM id from the list's content).
  const listNow = (await api('GET', '/api/notes')).body.notes.find((n) => n.id === listID)
  const items = JSON.parse(listNow.content)
  const firstItem = items[0]
  const toggled = await api('PATCH', '/api/notes/list/' + firstItem.id, { done: 1 })
  check('the offline item TOGGLE answers {ok:true} (the item id addressed through the page transport)', toggled.status === 200 && toggled.body && toggled.body.ok === true, JSON.stringify(toggled.body))
  const listAfter = (await api('GET', '/api/notes')).body.notes.find((n) => n.id === listID)
  check('the toggled item carries d=1 in the list\'s content', JSON.parse(listAfter.content)[0].d === 1, listAfter.content)

  // PATCH the note.
  const patched = await api('PATCH', '/api/notes/' + noteID, { title: 'S22 offline note (edited)', color: 'green' })
  check('the offline PATCH answers {ok:true}', patched.status === 200 && patched.body && patched.body.ok === true, JSON.stringify(patched.body))

  // THE ARCHIVE FRAGMENT (the fetch-driven HTML arm).
  const arch = await api('GET', '/api/notes/archive')
  const archText = arch.text || ''
  check('the offline ARCHIVE fragment serves from the MIRROR (the ctx render — the rows carry the CONTENT excerpt, not the title)', arch.status === 200 && archText.includes('Localnode fixture sticky body.') && archText.includes('qa-rows') && archText.includes('S22 offline note'), 'len=' + archText.length)

  // REORDER (the visual order restatement).
  const ids = [noteID, listID, fixSticky.id]
  const reordered = await api('POST', '/api/notes/reorder', { ids })
  check('the offline REORDER answers {ok:true}', reordered.status === 200 && reordered.body && reordered.body.ok === true, JSON.stringify(reordered.body))
  const afterReorder = (await api('GET', '/api/notes')).body.notes
  check('the reordered list serves the new order (Lane B)', afterReorder.length >= 3 && afterReorder[0].id === noteID && afterReorder[1].id === listID, afterReorder.slice(0, 3).map((n) => n.title).join(' | '))

  // DELETE + RESTORE (the moot-family corner: the delete's cancel-out moots
  // the queued list create; the restore's BOTH-OPS belt re-enqueues it — the
  // S22 find, pinned end to end).
  const deleted = await api('DELETE', '/api/notes/' + listID)
  check('the offline DELETE answers {ok,id,soft:true}', deleted.status === 200 && deleted.body && deleted.body.soft === true && deleted.body.id === listID, JSON.stringify(deleted.body))
  const restored = await api('POST', '/api/notes/' + listID + '/restore')
  check('the offline RESTORE answers {ok:true}', restored.status === 200 && restored.body && restored.body.ok === true, JSON.stringify(restored.body))
  const afterRestore = (await api('GET', '/api/notes')).body.notes.find((n) => n.id === listID)
  check('the restored list is back on the list read', !!afterRestore)

  // MOVE to the To-do (the cross-family arm).
  const moved = await api('POST', '/api/notes/' + noteID + '/move', { target: 'todo' })
  check('the offline MOVE answers {ok,id,target}', moved.status === 200 && moved.body && moved.body.target === 'todo', JSON.stringify(moved.body))

  // THE HONEST COUNT (the id-window law at work): the note create (the
  // patch + the move's subject), the list create (the item add + toggle
  // overlaid onto it — ONE op), the reorder, and the restore's BOTH-OPS
  // pair (the rebuilt create + the restore op — the delete canceled the
  // list's original create, so the restore re-enqueues it). 5 standing ops.
  ob = await outboxStatus()
  check('the outbox counts the standing arms (the overlays + the both-ops restore compressed the flow to 5)', ob && ob.waiting === 5, JSON.stringify(ob))

  // The sheet's own source (the real SyncStatus binding) names the Notes area.
  const sheet = await sheetStatus()
  const notesArea = (sheet && sheet.areas || []).find((a) => a.area === 'notes')
  check('the sheet\'s Notes area carries the pending count (5)', notesArea && notesArea.pending === 5, JSON.stringify(sheet && sheet.areas))
  await page.screenshot({ path: path.join(OUT, '03-quicknotes-offline-arms.png') })

  // ------------------------------------------------ 5. THE VAULT ARMS OFFLINE (S23)
  // (the page's OWN UI — the editor, the autosave, the trash view, the
  // kebab flows, the download; the imports ride the page transport, the
  // exact wire the empty-state CTA drives)

  // OPEN the fixture note (the card click → the editor).
  await page.click('[data-vault-card="' + fixCard.id + '"]')
  const editorOpen = await until(async () => {
    const el = await page.$('[data-vault-title]')
    if (!el) return false
    return (await el.inputValue()) === 'LN vault note 1'
  }, 8000)
  check('the offline note opens (the card click → the editor, Lane B)', editorOpen)
  const srcValue = await page.evaluate(() => { const el = document.querySelector('[data-vault-src]'); return el ? el.value : '' })
  check('the editor serves the note\'s content from the mirror', srcValue === 'Localnode fixture vault note body.', JSON.stringify(srcValue))

  // THE AUTOSAVE (the editor's OWN debounced save — the real page flow):
  // type into the title, wait out the 900ms debounce, the save chip flips
  // dirty → saving → Saved, the card re-renders, the patch queues.
  await page.fill('[data-vault-title]', 'LN vault note 1 (autosaved offline)')
  const saveSaved = await saveChipReached(8000)
  check('the editor\'s OWN debounced autosave lands (the save chip: Saved)', saveSaved)
  const cardEdited = await until(async () => {
    const el = await page.$('[data-vault-cards]')
    if (!el) return false
    return (await el.textContent()).includes('LN vault note 1 (autosaved offline)')
  }, 8000)
  check('the autosaved title re-renders on the card (the editor\'s in-place patch)', cardEdited)
  const autoBody = await api('GET', '/api/vault/notes/' + fixCard.id)
  check('the autosaved note reads back through the transport (the mirror\'s truth)', autoBody.status === 200 && autoBody.body.note.title === 'LN vault note 1 (autosaved offline)', JSON.stringify(autoBody.body && autoBody.body.note && autoBody.body.note.title))
  ob = await outboxStatus()
  check('the outbox counts the quick-notes five + the autosave patch (6)', ob && ob.waiting === 6, JSON.stringify(ob))

  // THE EXPORT.MD — the transport bytes first (the harness's page transport
  // reads the download body as text), then the REAL download (the kebab →
  // the browser download, asserted by filename + bytes).
  const exp = await api('GET', '/api/vault/notes/' + fixCard.id + '/export.md')
  check('the offline export.md serves the generated bytes (Lane B)', exp.status === 200 && exp.text === '# LN vault note 1 (autosaved offline)\n\nLocalnode fixture vault note body.', JSON.stringify((exp.text || '').slice(0, 80)))
  const dlPromise = page.waitForEvent('download', { timeout: 10000 })
  await page.click('[data-vault-kebab]')
  await page.waitForSelector('.vault-pop-item', { timeout: 5000 })
  await page.click('.vault-pop-item:has-text("Export as .md")')
  const dl = await dlPromise
  const dlName = dl.suggestedFilename()
  const dlPath = await dl.path()
  const dlBytes = dlPath ? fs.readFileSync(dlPath, 'utf8') : ''
  check('the REAL download fires (the kebab → the browser download)', dlName === 'LN-vault-note-1-autosaved-offline.md' && dlBytes === '# LN vault note 1 (autosaved offline)\n\nLocalnode fixture vault note body.', dlName + ' / ' + JSON.stringify(dlBytes.slice(0, 60)))

  // THE TRASH ROUND on a sacrificial note — the page's real flow end to
  // end: New note → type (the autosave rides the queued create through the
  // id-window overlay) → the kebab's Move to Trash → the trash view →
  // Delete forever.
  await page.click('[data-vault-new]')
  const newOpen = await until(async () => {
    const el = await page.$('[data-vault-title]')
    if (!el) return false
    return (await el.inputValue()) === ''
  }, 8000)
  check('the offline New note opens the editor (the real create flow)', newOpen)
  await page.fill('[data-vault-title]', 'S23 probe sacrificial note')
  await page.fill('[data-vault-src]', 'sacrificial body')
  const sacSaved = await saveChipReached(8000)
  check('the sacrificial note\'s autosave lands (the overlay rides the queued create)', sacSaved)
  const vaultNow = await api('GET', '/api/vault/notes')
  const sacCard = (vaultNow.body.notes || []).find((n) => n.title === 'S23 probe sacrificial note')
  check('the created note serves on the offline card list', !!sacCard)
  await page.click('[data-vault-kebab]')
  await page.waitForSelector('.vault-pop-item', { timeout: 5000 })
  await page.click('.vault-pop-item:has-text("Move to Trash")')
  const sacTrashed = await until(async () => {
    const list = await api('GET', '/api/vault/notes')
    return !(list.body.notes || []).some((n) => n.title === 'S23 probe sacrificial note')
  }, 8000)
  check('the kebab\'s Move to Trash lands (the note leaves the live cards)', sacTrashed)
  // The trash view: the smart view button → the trashed rows with their own
  // Restore + Delete forever buttons (the fixture trash row rides along).
  await page.click('[data-vault-view="trash"]')
  const trashShown = await until(async () => {
    const el = await page.$('[data-vault-cards]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('S23 probe sacrificial note') && txt.includes('LN vault note 2 (trashed)')
  }, 8000)
  check('the trash view renders the trashed rows (the sacrificial + the fixture)', trashShown)
  // RESTORE the fixture's trashed note (the real button).
  const fixTrashed = await api('GET', '/api/vault/notes?view=trash')
  const fixTrashRow = (fixTrashed.body.notes || []).find((n) => n.title === 'LN vault note 2 (trashed)')
  await page.click('[data-vault-restore="' + fixTrashRow.id + '"]')
  const fixRestored = await until(async () => {
    const list = await api('GET', '/api/vault/notes?view=trash')
    return !(list.body.notes || []).some((n) => n.title === 'LN vault note 2 (trashed)')
  }, 8000)
  check('the trash view\'s Restore button lands (the fixture note returns)', fixRestored)
  // DELETE FOREVER the sacrificial note (the real button).
  await page.click('[data-vault-purge="' + sacCard.id + '"]')
  const sacPurged = await until(async () => {
    const list = await api('GET', '/api/vault/notes?view=trash')
    return !(list.body.notes || []).some((n) => n.title === 'S23 probe sacrificial note')
  }, 8000)
  check('the trash view\'s Delete forever lands (the hard delete)', sacPurged)
  await page.screenshot({ path: path.join(OUT, '03b-vault-offline-arms.png') })

  // THE IMPORTS (the page transport — the exact wire the empty-state CTA
  // drives): sparks → the Ideas folder, quick notes → the Notebook folder.
  const impSparks = await api('POST', '/api/vault/import/sparks')
  check('the offline sparks import creates the notes (copy-never-move)', impSparks.status === 200 && impSparks.body && impSparks.body.created === 2 && impSparks.body.skipped === 0, JSON.stringify(impSparks.body))
  const impQN = await api('POST', '/api/vault/import/quicknotes')
  // Three source rows: the fixtures' sticky + checklist + the S22 story's
  // offline list (still live in quick_notes — the move only took the note).
  check('the offline quick-notes import creates the notes (copy-never-move)', impQN.status === 200 && impQN.body && impQN.body.created === 3 && impQN.body.skipped === 0, JSON.stringify(impQN.body))
  // The offline reload proves the imports landed in the MIRROR: the tree
  // renders the Ideas + Notebook folders + the imported cards.
  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const treeImported = await until(async () => {
    const el = await page.$('[data-vault-tree]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('Ideas') && txt.includes('Notebook')
  }, 12000)
  check('the offline tree renders the imported folders (Ideas + Notebook)', treeImported)
  // The persisted view still rides the story's Trash selection — return to
  // the All-notes smart view before asserting the imported cards.
  await page.click('[data-vault-view="all"]')
  const cardsImported = await until(async () => {
    const el = await page.$('[data-vault-cards]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('LN Spark A') && txt.includes('Localnode fixture sticky body.')
  }, 12000)
  check('the offline cards render the imported notes', cardsImported)
  ob = await outboxStatus()
  // The standing queue: the quick-notes five + the autosave patch + the
  // restore pair (the fixture is server-known: the rebuilt create replays
  // duplicate + the restore lands) + the purge + the imports' seven creates
  // (2 folders + 5 notes: the two sparks + the three quick notes) = 16 ops.
  check('the outbox counts the whole offline story (16 standing ops)', ob && ob.waiting === 16, JSON.stringify(ob))

  // ------------------------------------------------ 6. RECONNECT
  await ctl('/revive')
  await settle(2500) // the localnode's return
  let round = await page.evaluate(() => window.go.desktop.API.SyncNow())
  // A slow localnode revival can hold the first round (the transport
  // errors; the ops stay queued — nothing is lost). ONE retry after a beat
  // (the harness has no cadence loop; the manual round IS the retry).
  if (!round || !round.ok || round.uploaded < 14) {
    await settle(3000)
    round = await page.evaluate(() => window.go.desktop.API.SyncNow())
  }
  // 16 ops: 14 land (the S22 story's 4 + the autosave patch + the fixture
  // restore pair + the imports' 7 creates) + 2 honest 404-drops (the S22
  // list's restore op — the re-created list is LIVE server-side — and the
  // sacrificial note's purge — its create was canceled by the trash, so the
  // server never saw it; both drops surface in the round's message, the
  // queue never wedges).
  check('the reconnect round ships the queue (14 land + the 2 honest 404-drops)', round && round.ok && round.uploaded === 14, JSON.stringify(round))
  await until(async () => (await outboxStatus()).waiting === 0, 20000)
  check('the outbox reaches zero after the drain', (await outboxStatus()).waiting === 0)
  // The server truth through the page: the created notes live server-side,
  // the moved note is gone from the notebook, and its To-do destination
  // landed through the pull (the one-op move design).
  const serverList = await api('GET', '/api/notes')
  const serverTitles = (serverList.body.notes || []).map((n) => n.title)
  check('the offline list create is live on the server after the drain (the both-ops rebirth)', serverTitles.includes('S22 offline list'), serverTitles.join(' | '))
  check('the moved note left the notebook server-side', !serverTitles.includes('S22 offline note (edited)'), serverTitles.join(' | '))
  const board = await api('GET', '/api/sadhana')
  const boardTitles = []
  for (const q of Object.values(board.body.tasks || {})) for (const t of q) boardTitles.push(t.title)
  check('the moved note\'s To-do destination landed through the pull', boardTitles.includes('S22 offline note (edited)'), boardTitles.join(' | '))
  // THE S23 TRUTHS: the autosaved title, the restored fixture, the purge,
  // and the imports all live server-side.
  const serverVault = await api('GET', '/api/vault/notes?limit=500')
  const svTitles = (serverVault.body.notes || []).map((n) => n.title)
  check('the offline AUTOSAVE is live on the server', svTitles.includes('LN vault note 1 (autosaved offline)'), svTitles.join(' | '))
  check('the trash-restored fixture note is live on the server', svTitles.includes('LN vault note 2 (trashed)'), svTitles.join(' | '))
  check('the purged sacrificial note is gone server-side', !svTitles.includes('S23 probe sacrificial note'), svTitles.join(' | '))
  check('the imported spark notes are live on the server', svTitles.includes('LN Spark A') && svTitles.includes('LN Spark B (unfiled)'), svTitles.join(' | '))
  const serverBoot = await api('GET', '/api/vault/bootstrap')
  const sbFolders = (serverBoot.body.folders || []).map((f) => f.name)
  check('the imported folders (Ideas + Notebook) are live on the server', sbFolders.includes('Ideas') && sbFolders.includes('Notebook'), sbFolders.join(' | '))
  await page.screenshot({ path: path.join(OUT, '04-reconnected.png') })

  // ------------------------------------------------ 6. THE FA PASS
  await page.evaluate(() => window.go.desktop.API.SetLanguage('fa'))
  await settle(800)
  await page.evaluate(() => window.go.desktop.API.SyncNow())
  await settle(2500)
  await ctl('/kill')
  await settle(500)
  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const dir = await page.evaluate(() => document.documentElement.getAttribute('dir'))
  const lang = await page.evaluate(() => document.documentElement.getAttribute('lang'))
  check('the FA pass: dir=rtl + lang=fa at the offline boot', dir === 'rtl' && lang === 'fa', 'dir=' + dir + ' lang=' + lang)
  // The view rides the page's persisted prefs (the story left it on Trash) —
  // return to the All-notes smart view, then assert the FA title.
  await page.click('[data-vault-view="all"]')
  const faTitle = await until(async () => {
    const el = await page.$('[data-vault-view-title]')
    if (!el) return false
    return (await el.textContent()).includes('همهٔ یادداشت‌ها')
  }, 12000)
  check('the vault\'s FA title renders (the page\'s own FA dictionary)', faTitle)
  const faOffline = await until(async () => {
    const el = await page.$('[data-vault-tree]')
    if (!el) return false
    const txt = await el.textContent()
    return txt.includes('LN Vault Folder') && txt.includes('Ideas') && txt.includes('Notebook')
  }, 12000)
  check('the offline vault\'s FA tree renders the REAL data (the folders + the imported set)', faOffline)
  // M42/G05 (D-208) — the «خواندن» reading-direction MIRROR (the island's own
  // noteDir, re-pinned this round): a FA note leading with markdown syntax (the
  // direction-neutral `#`/list bytes that defeated the old dir=auto — pictures
  // 5/5.1) must read RTL in the read pane; a Latin-leading note rides its OWN
  // direction (the honest editor twin). Driven through the page's own editor
  // (the fill → the 140ms preview timer → the 900ms autosave debounce).
  await page.click('[data-vault-card="' + fixCard.id + '"]')
  await until(async () => !!(await page.$('[data-vault-src]')), 8000)
  const faMd = '# یادداشت فارسی\n\n- [ ] کار اول\n\nاین متن فارسی است و باید راست‌به‌چپ خوانده شود.'
  await page.fill('[data-vault-src]', faMd)
  await settle(500)
  const faPane = await page.evaluate(() => {
    const body = document.querySelector('[data-vault-preview-body]')
    if (!body) return null
    const cs = getComputedStyle(body)
    const block = body.querySelector('h1, p, li')
    return { dir: body.getAttribute('dir'), eff: cs.direction, align: block ? getComputedStyle(block).textAlign : '' }
  })
  check('M42/G05: the FA note with leading markdown reads RTL (noteDir — the rendered dir=auto retired)', !!faPane && faPane.dir === 'rtl' && faPane.eff === 'rtl' && faPane.align === 'start', JSON.stringify(faPane))
  await page.click('[data-vault-mode="read"]')
  await settle(300)
  const faRead = await page.evaluate(() => {
    const body = document.querySelector('[data-vault-preview-body]')
    const pane = body ? body.closest('.vault-preview') : null
    const vis = pane ? getComputedStyle(pane).display !== 'none' && getComputedStyle(body.closest('.vault-body')).display !== 'none' : false
    return body ? { dir: body.getAttribute('dir'), vis } : null
  })
  check('M42/G05: the خواندن mode shows the RTL pane (the read pane, offline)', !!faRead && faRead.dir === 'rtl' && faRead.vis, JSON.stringify(faRead))
  await page.click('[data-vault-mode="edit"]')
  const latinLead = ' Hibana sync checklist\n\n- [ ] بررسی همگام‌سازی\n\nاین متن فارسی است.'
  await page.fill('[data-vault-src]', latinLead)
  await settle(500)
  const latinPane = await page.evaluate(() => {
    const body = document.querySelector('[data-vault-preview-body]')
    return body ? { dir: body.getAttribute('dir'), eff: getComputedStyle(body).direction } : null
  })
  check('M42/G05: the Latin-leading note rides its OWN direction (ltr — the honest editor twin)', !!latinPane && latinPane.dir === 'ltr' && latinPane.eff === 'ltr', JSON.stringify(latinPane))
  await settle(1200) // let the autosave land (offline → the outbox)
  // The quick-notes fragment in FA (the archive read through the ctx's lang).
  const archFA = await api('GET', '/api/notes/archive')
  check('the offline ARCHIVE fragment renders FA (the ctx render)', archFA.status === 200 && (archFA.text || '').includes('باز کردن یادداشت'), 'len=' + (archFA.text || '').length)
  await page.screenshot({ path: path.join(OUT, '05-vault-offline-fa.png') })

  // ------------------------------------------------ 7. THE DARK PASS
  await page.evaluate(() => window.go.desktop.API.SetTheme('claude-dark'))
  await settle(600)
  await page.goto(BASE + '/notes', { waitUntil: 'load' })
  await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 10000 })
  const theme = await page.evaluate(() => document.documentElement.getAttribute('data-theme'))
  check('the dark pass: data-theme=claude-dark at the offline FA boot', theme === 'claude-dark', 'theme=' + theme)
  await page.screenshot({ path: path.join(OUT, '06-vault-offline-fa-dark.png') })

  // ------------------------------------------------ 8. zero page errors + wrap-up
  // THE ALLOWANCE RETIRED (S287/M3, the warts round — the fix landed web-side
  // and the island re-pinned at b6e32f80): the S105 asset guardian fires the
  // __hibanaVaultBoot preload at PARSE time — before any auth guard could
  // run — so an UNAUTHENTICATED /notes load rejected the preload promise
  // ("Error: boot 401") before notes-page.js's await attached its catch. The
  // no-op catch tap landed in hibana-source b6e32f80 (v0.4.1.68) — the
  // rejection is marked handled without being consumed; the probe now
  // asserts a flat ZERO page errors.
  const unexpectedErrors = pageErrors
  check('ZERO page errors through the whole story (the S287 warts round retired the unauthed-boot preload allowance)', unexpectedErrors.length === 0, unexpectedErrors.join(' | ').slice(0, 400))

  await ctl('/revive') // the lane's hygiene: leave the upstream healthy
  await settle(1500)

  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ ...results, failures, pageErrors }, null, 2))
  await browser.close()
  if (failures.length) {
    console.error('[probe-notes] ' + failures.length + ' check(s) FAILED')
    process.exit(1)
  }
  console.log('[probe-notes] ALL ' + results.checks.length + ' CHECKS GREEN')
}

main().catch((e) => {
  console.error('[probe-notes] harness error: ' + (e && e.stack || e))
  process.exit(1)
})
