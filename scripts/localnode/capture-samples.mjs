#!/usr/bin/env node
// capture-samples.mjs — captures Lane B request/response samples into
// docs/desktop/samples/ (S03, spec §9.2 + RECON §1.2).
//
// Boots localnode (fresh temp SQLite + fixture user + the four-area fixtures),
// then walks the Lane B endpoint families below (pure-data manifests + a tiny
// engine) and records method + path + request body + status + normalized
// response headers + body for every endpoint, one JSON file per area
// (kanban.json, todo.json, notes.json, ideas.json, chrome.json).
//
// Rules baked in:
//   * Fixture credentials only (bench@local.test / localnode-fixture-password);
//     the session cookie VALUE is redacted in every sample — no real tokens,
//     no real-account material, ever (the S03 redaction rule).
//   * The JSON branch is the canonical sample for every endpoint (the
//     differential contract's normalizer consumes JSON, spec §14.2); the htmx
//     fragment variant (HX-Request: true) is additionally captured where the
//     bundled pages' primary flow is fragment-driven (sadhana board, quick-notes
//     widget). GET /api/sadhana/tasks/:id/updates answers HTML unconditionally
//     (no JSON branch) — captured as-is.
//   * Destructive endpoints run LAST in their area and on sacrificial entities
//     created inline, so reads that need the fixture rows run first.
//   * Binary bodies (media files) are recorded as {__binary, sha256, bytes};
//     text bodies over 16 KB are truncated with {__truncated, bytes}.
//
// Placeholders (interpolated deep — in paths AND in body string values):
//   {P}              the fixture Kanban project's base path (/api/projects/<id>)
//   {id:KEY}         a fixture id from ln.ids (dotted: {id:devTaskIds.0} = element 0)
//   {sac:KEY}        an id registered by a prior step (sac/sacFrom/pre)
//   {FIXTURE_USER} / {FIXTURE_PASSWORD}   the fixture credentials
//
// Response-shape quirks the first run taught (kept as manifest notes):
//   POST sprints 409s while a draft exists (draft_exists); sprint DELETE
//   refuses active/completed sprints; revive needs status 'awaiting_dev'
//   plus a body {status}; sadhana reorder needs {quadrant, ids} and devtask
//   reorder takes {ids}; quick-note move is the to-idea/to-do conversion
//   ({target}); vault purge only works on trashed notes (soft-delete first);
//   the quadrant quick-add answers {ok,id} on the JSON branch only.
//
// Usage: node scripts/localnode/capture-samples.mjs --src ../hibana-source
// Re-run whenever hibana-source's Lane B surface moves (S04-S06) and re-curate
// PARITY.md rows from the diff.

import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { resolve, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { bootLocalnode } from './localnode.mjs'

const REPO = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..')
const OUT_DIR = join(REPO, 'docs', 'desktop', 'samples')
const TRUNCATE_AT = 16384

let src = null
for (let i = 2; i < process.argv.length; i++) {
  if (process.argv[i] === '--src') src = resolve(process.argv[++i])
  else { console.error('[capture] unknown arg ' + process.argv[i]); process.exit(1) }
}

const TINY_PNG = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=='

// --- the capture engine -------------------------------------------------------
// A step is: { name, m, p, body?, htmx?, note?, binary?, sac?, sacFrom?, sacKey?, pre? }
//   sac       register an id from the response body (b.id ?? b.note?.id ?? b.folder?.id)
//   sacFrom   'regex:...' — register capture group 1 from the response text
//   pre       async (ln, ctx) setup before the request (extra fixtures via ln.api)
async function run(ln, area, steps) {
  const ctx = { sac: {} }
  const out = []

  const resolveDotted = (root, key) =>
    key.split('.').reduce((obj, part) => (obj == null ? undefined : obj[part]), root)

  const interpStr = (s) =>
    s
      .replace('{P}', () => '/api/projects/' + ln.ids.kanbanProjectId)
      .replace(/\{id:([A-Za-z0-9.]+)\}/g, (_m, k) => resolveDotted(ln.ids, k))
      .replace(/\{sac:([A-Za-z0-9]+)\}/g, (_m, k) => {
        if (ctx.sac[k] === undefined) throw new Error('[capture] ' + area + ' / "' + steps.name + '": sac:' + k + ' not registered before use')
        return ctx.sac[k]
      })
      .replace('{FIXTURE_USER}', () => ln.user)
      .replace('{FIXTURE_PASSWORD}', () => ln.password)

  const interp = (v) => {
    if (typeof v === 'string') return interpStr(v)
    if (Array.isArray(v)) return v.map(interp)
    if (v && typeof v === 'object') {
      const o = {}
      for (const [k, val] of Object.entries(v)) o[k] = interp(val)
      return o
    }
    return v
  }

  for (const step of steps) {
    ctx.self = step
    if (step.pre) await step.pre(ln, ctx)
    ctx.self = null
    const path = interpStr(step.p)
    const headers = { Cookie: ln.cookie, Origin: ln.base, Accept: step.htmx ? '*/*' : 'application/json' }
    if (step.htmx) headers['HX-Request'] = 'true'
    const body = step.body === undefined ? undefined : interp(step.body)
    const hasBody = body !== undefined
    if (hasBody) headers['Content-Type'] = 'application/json'
    const res = await fetch(ln.base + path, { method: step.m, headers, body: hasBody ? JSON.stringify(body) : undefined })
    const ct = res.headers.get('content-type') || ''
    let respBody
    if (step.binary) {
      const buf = Buffer.from(await res.arrayBuffer())
      respBody = { __binary: true, contentType: ct, bytes: buf.length, sha256: createHash('sha256').update(buf).digest('hex') }
    } else {
      const text = await res.text()
      if (text.length > TRUNCATE_AT) respBody = { __truncated: true, bytes: text.length, text: text.slice(0, TRUNCATE_AT) }
      else if (ct.includes('json')) { try { respBody = JSON.parse(text) } catch { respBody = { __raw: text } } }
      else respBody = text
    }
    const headersPick = {}
    for (const h of ['content-type', 'cache-control', 'etag', 'location', 'x-etabuster']) {
      const v = res.headers.get(h)
      if (v !== null) headersPick[h] = v
    }
    if (res.headers.has('set-cookie')) headersPick['set-cookie'] = '<redacted: session cookie value>'
    out.push({
      name: step.name,
      endpoint: step.m + ' ' + path,
      variant: step.htmx ? 'htmx' : 'json',
      ...(hasBody ? { request: { body } } : {}),
      ...(step.note ? { note: step.note } : {}),
      response: { status: res.status, headers: headersPick, body: respBody },
    })
    process.stdout.write(res.ok ? '.' : '!')
    if (step.sac) {
      const b = out[out.length - 1].response.body
      const id = b && typeof b === 'object' ? (b.id ?? b.note?.id ?? b.folder?.id) : undefined
      if (id === undefined) throw new Error('[capture] ' + area + ' / "' + step.name + '": sacrificial id not found in response: ' + JSON.stringify(b).slice(0, 120))
      ctx.sac[step.sac] = id
    }
    if (step.sacFrom) {
      const text = typeof respBody === 'string' ? respBody : JSON.stringify(respBody)
      const m = new RegExp(step.sacFrom.replace(/^regex:/, '')).exec(text)
      if (!m) throw new Error('[capture] ' + area + ' / "' + step.name + '": sacFrom regex found nothing')
      ctx.sac[step.sacKey] = m[1]
    }
  }
  return out
}

// --- the manifests (ordered; destructive ops last, on sacrificial rows) --------
const kanbanSteps = [
  { name: 'project switcher list', m: 'GET', p: '/api/projects?sort=recent' },
  { name: 'project detail', m: 'GET', p: '{P}' },
  { name: 'project create (client id accepted)', m: 'POST', p: '/api/projects', body: { title: 'LN capture project (sacrificial)', status: 'developing', description: 'Capture-only project; deleted later in this area.' }, sac: 'project' },
  { name: 'project patch', m: 'PATCH', p: '{P}', body: { description: 'LN fixture project (patched by capture).' } },
  { name: 'project halt (status to awaiting_dev)', m: 'PATCH', p: '/api/projects/{sac:project}', body: { status: 'awaiting_dev' }, note: 'the precondition for revive (revive only answers awaiting_dev rows)' },
  { name: 'board read', m: 'GET', p: '{P}/devboard' },
  { name: 'board read (lean)', m: 'GET', p: '{P}/devboard?lean=1', note: 'the island boot read (RECON §1.2)' },
  { name: 'task create', m: 'POST', p: '{P}/devtasks', body: { title: 'LN capture task (sacrificial)', status: 'planned', priority: 'low' }, sac: 'task' },
  { name: 'task patch', m: 'PATCH', p: '/api/devtasks/{id:devTaskIds.0}', body: { title: 'LN task A (patched by capture)', priority: 'high' } },
  { name: 'task delete', m: 'DELETE', p: '/api/devtasks/{sac:task}', note: 'destructive — sacrificial task' },
  { name: 'task reorder', m: 'POST', p: '{P}/devtasks/reorder', body: { ids: ['{id:devTaskIds.0}', '{id:devTaskIds.1}'] }, note: 'devtaskReorderSchema = {ids}' },
  { name: 'task label link', m: 'POST', p: '/api/devtasks/{id:devTaskIds.0}/tags', body: { name: 'ln-label-2', color: '#84fab0' } },
  { name: 'task label unlink', m: 'DELETE', p: '/api/devtasks/{id:devTaskIds.0}/tags/{id:taskTagId}' },
  { name: 'task dependency add', m: 'POST', p: '/api/devtasks/{id:devTaskIds.1}/deps', body: { blocker_id: '{id:devTaskIds.0}' } },
  { name: 'task dependency remove', m: 'DELETE', p: '/api/devtasks/{id:devTaskIds.1}/deps/{id:devTaskIds.0}' },
  { name: 'labels list', m: 'GET', p: '/api/tags' },
  { name: 'label create', m: 'POST', p: '/api/tags', body: { name: 'ln-capture-label', color: '#a8edea' }, sac: 'label' },
  { name: 'label rename', m: 'PATCH', p: '/api/tags/{id:tagIds.0}', body: { name: 'ln-label-renamed' } },
  { name: 'label recolor', m: 'PATCH', p: '/api/tags/{id:tagIds.0}', body: { color: '#fbc2eb' } },
  { name: 'label merge', m: 'POST', p: '/api/tags/{sac:label}/merge', body: { into: '{id:tagIds.0}' }, note: 'destructive — sacrificial label merged away' },
  {
    name: 'label delete',
    m: 'DELETE',
    p: '/api/tags/{sac:labelDelete}',
    note: 'destructive — its own sacrificial (the merged-away row answers 404, not 200)',
    pre: async (ln, ctx) => {
      const t = await ln.api('POST', '/api/tags', { name: 'ln-capture-label-2', color: '#c2e9fb' })
      ctx.sac.labelDelete = t.id
    },
  },
  { name: 'sprint doc read', m: 'GET', p: '/api/sprints/{id:sprintId}/doc', note: 'the island read (RECON §1.2)' },
  { name: 'sprint patch', m: 'PATCH', p: '/api/sprints/{id:sprintId}', body: { description: 'LN fixture sprint (patched by capture).' } },
  { name: 'sprint start', m: 'POST', p: '/api/sprints/{id:sprintId}/start' },
  { name: 'sprint pause', m: 'POST', p: '/api/sprints/{id:sprintId}/pause' },
  { name: 'sprint resume', m: 'POST', p: '/api/sprints/{id:sprintId}/resume' },
  { name: 'sprint finish', m: 'POST', p: '/api/sprints/{id:sprintId}/finish' },
  { name: 'sprint reopen', m: 'POST', p: '/api/sprints/{id:sprintId}/reopen' },
  { name: 'sprint create', m: 'POST', p: '{P}/sprints', body: { name: 'LN capture sprint (sacrificial)', version: 'v2' }, sac: 'sprint', note: 'the draft gate — only one draft per project at a time' },
  { name: 'sprint delete', m: 'DELETE', p: '/api/sprints/{sac:sprint}', note: 'destructive — the sacrificial draft sprint (deletable: planned/paused only; active sprints 409 sprint_active, completed never delete)' },
  { name: 'strategy create', m: 'POST', p: '{P}/strategies', body: { name: 'LN capture strategy (sacrificial)' }, sac: 'strategy' },
  { name: 'strategy patch', m: 'PATCH', p: '/api/strategies/{id:strategyId}', body: { description: 'LN fixture strategy (patched by capture).' } },
  { name: 'strategy delete', m: 'DELETE', p: '/api/strategies/{sac:strategy}', note: 'destructive — sacrificial strategy' },
  { name: 'category list (global)', m: 'GET', p: '/api/categories' },
  { name: 'category create', m: 'POST', p: '/api/categories', body: { name: 'LN capture category', color_fill: '#F0CCCC', color_text: '#682727' }, sac: 'category' },
  { name: 'category rename', m: 'PATCH', p: '/api/categories/{id:categoryId}', body: { name: 'LN Category (renamed)' } },
  { name: 'category archive', m: 'POST', p: '/api/categories/{sac:category}/archive', note: 'destructive — sacrificial category archived' },
  { name: 'category delete', m: 'DELETE', p: '/api/categories/{sac:category}', note: 'destructive — sacrificial category' },
  { name: 'per-project category list', m: 'GET', p: '{P}/categories' },
  { name: 'per-project category attach', m: 'PUT', p: '{P}/categories', body: { ids: ['{id:categoryId}'] } },
  {
    name: 'archive list',
    m: 'GET',
    p: '{P}/archives',
    note: 'the island read (RECON §1.2)',
    pre: async (ln, ctx) => {
      // A second archive row: a sacrificial done task swept by archive-done.
      const done = await ln.api('POST', '/api/projects/' + ln.ids.kanbanProjectId + '/devtasks', { title: 'LN capture archived task (sacrificial)', status: 'done' })
      ctx.sac.doneArchive = done.id
      await ln.api('POST', '/api/projects/' + ln.ids.kanbanProjectId + '/devtasks/archive-done', {})
    },
  },
  { name: 'archive-done (sweep done tasks)', m: 'POST', p: '{P}/devtasks/archive-done' },
  { name: 'archive restore (task to board)', m: 'POST', p: '{P}/archives/{id:archiveId}/restore', note: 'destructive — the fixture archive row goes back to the board' },
  { name: 'archive hard delete', m: 'DELETE', p: '{P}/archives/{sac:doneArchive}', note: 'destructive — sacrificial archive row' },
  {
    name: 'clear-done (hard delete of done board tasks)',
    m: 'POST',
    p: '{P}/devtasks/clear-done',
    note: 'destructive — sacrificial done-on-board task',
    pre: async (ln, ctx) => {
      const done = await ln.api('POST', '/api/projects/' + ln.ids.kanbanProjectId + '/devtasks', { title: 'LN capture done-on-board task (sacrificial)', status: 'done' })
      ctx.sac.doneBoard = done.id
    },
  },
  { name: 'screenshots list', m: 'GET', p: '{P}/screenshots', note: 'the island read (RECON §1.2)' },
  { name: 'screenshot upload (base64 JSON)', m: 'POST', p: '{P}/screenshots', body: { fileName: 'ln-capture.png', mimeType: 'image/png', dataBase64: TINY_PNG, caption: 'LN capture screenshot (sacrificial)' } },
  { name: 'screenshot file read', m: 'GET', p: '/api/media/screenshots/{id:screenshotId}/file', binary: true, note: 'the media tile route (RECON §1.2)' },
  { name: 'project archive', m: 'POST', p: '{P}/archive', note: 'archived_state parking (NOT trash)' },
  { name: 'project unarchive', m: 'POST', p: '{P}/unarchive' },
  { name: 'project note (latest_note)', m: 'POST', p: '{P}/note', body: { note: 'LN capture note' } },
  { name: 'project revive (from awaiting_dev)', m: 'POST', p: '/api/projects/{sac:project}/revive', body: { status: 'planning' }, note: 'the sacrificial project was halted above' },
  { name: 'project soft delete', m: 'DELETE', p: '/api/projects/{sac:project}', note: 'destructive — sacrificial project (soft delete to trash)' },
  { name: 'project restore (undo soft delete)', m: 'POST', p: '/api/projects/{sac:project}/restore', note: 'brings the sacrificial project back' },
  { name: 'screenshot mass delete (user-wide)', m: 'DELETE', p: '/api/media/screenshots', note: 'destructive — LAST kanban capture; deletes every user screenshot (the fixture screenshot dies here)' },
]

const todoSteps = [
  { name: 'board read (JSON branch)', m: 'GET', p: '/api/sadhana' },
  { name: 'board read (htmx zone fragment)', m: 'GET', p: '/api/sadhana', htmx: true, note: 'the bundled page fragment flow' },
  { name: 'task create', m: 'POST', p: '/api/sadhana/tasks', body: { title: 'LN capture to-do (sacrificial)', quadrant: 2 }, sac: 'todo' },
  { name: 'quadrant quick-add', m: 'POST', p: '/api/sadhana/quadrants/2', body: { title: 'LN capture quick-add (sacrificial)' }, note: 'JSON branch answers {ok,id}; the fragment flow is the htmx variant' },
  { name: 'task edit form fragment', m: 'GET', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/edit', htmx: true },
  { name: 'task patch', m: 'PATCH', p: '/api/sadhana/tasks/{id:todoTaskIds.0}', body: { title: 'LN to-do quadrant 1 (patched)', emoji: 'LN' } },
  { name: 'task complete', m: 'POST', p: '/api/sadhana/tasks/{id:todoTaskIds.1}/complete', htmx: true },
  { name: 'task uncomplete', m: 'POST', p: '/api/sadhana/tasks/{id:todoTaskIds.1}/uncomplete', htmx: true },
  { name: 'task move (quadrant change)', m: 'POST', p: '/api/sadhana/tasks/{id:todoTaskIds.1}/move', body: { quadrant: 1 }, htmx: true },
  { name: 'task reorder', m: 'POST', p: '/api/sadhana/tasks/reorder', body: { quadrant: 2, ids: ['{sac:todo}'] }, note: 'sadhana reorder = {quadrant, ids}' },
  { name: 'focus view', m: 'GET', p: '/api/sadhana/focus/3', htmx: true },
  { name: 'journal notes list', m: 'GET', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/notes' },
  { name: 'journal note add', m: 'POST', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/notes', body: { text: 'LN capture journal note.' }, sac: 'journal' },
  { name: 'updates list (always HTML)', m: 'GET', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/updates', note: 'this route answers a zone fragment unconditionally — no JSON branch exists; the update id is parsed from the hx-delete target', sacFrom: 'regex:/api/sadhana/updates/([0-9a-f-]{36})', sacKey: 'update' },
  { name: 'update add', m: 'POST', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/updates', body: { text: 'LN capture update.' }, note: 'JSON branch answers {ok} only — no id in the response' },
  { name: 'update edit', m: 'PATCH', p: '/api/sadhana/updates/{sac:update}', body: { text: 'LN capture update (edited).' } },
  { name: 'update delete', m: 'DELETE', p: '/api/sadhana/updates/{sac:update}', note: 'destructive — sacrificial update' },
  { name: 'journal delete (by id)', m: 'DELETE', p: '/api/sadhana/notes/{sac:journal}', note: 'destructive — sacrificial journal note' },
  { name: 'journal delete (legacy, task-scoped)', m: 'DELETE', p: '/api/sadhana/tasks/{id:todoTaskIds.0}/notes/legacy', note: 'idempotent 200 — the sacrificial note is already gone' },
  { name: 'quadrant rename form fragment', m: 'GET', p: '/api/sadhana/rename/1', htmx: true },
  { name: 'quadrant rename', m: 'PATCH', p: '/api/sadhana/quadrants/2', body: { name: 'LN Q2 custom', subtitle: 'LN capture subtitle' } },
  { name: 'quadrant reorder', m: 'POST', p: '/api/sadhana/quadrants/reorder', body: { ids: [2, 1, 3, 4] } },
  { name: 'archive list', m: 'GET', p: '/api/sadhana/archive' },
  { name: 'task soft delete', m: 'DELETE', p: '/api/sadhana/tasks/{sac:todo}', note: 'destructive — sacrificial (soft to trash, restorable)' },
  { name: 'task restore', m: 'POST', p: '/api/sadhana/tasks/{sac:todo}/restore', htmx: true },
  { name: 'task hard delete', m: 'DELETE', p: '/api/sadhana/tasks/{sac:todo}/hard', note: 'destructive — sacrificial (hard, no tombstone)' },
  { name: 'recur-history delete', m: 'DELETE', p: '/api/sadhana/recur-history/{id:todoRecurringId}', note: 'destructive — clears the recurring task history (RECON §6.7 gap 7)' },
  { name: 'archive purge', m: 'DELETE', p: '/api/sadhana/archive', note: 'destructive — LAST todo capture; purges the archived to-do (todoTaskIds[3])' },
]

const notesSteps = [
  { name: 'widget read (JSON)', m: 'GET', p: '/api/notes' },
  { name: 'widget read (htmx fragment)', m: 'GET', p: '/api/notes', htmx: true },
  { name: 'quick note create', m: 'POST', p: '/api/notes', body: { kind: 'note', title: 'LN capture sticky (sacrificial)', content: 'LN capture body.', sticky: true, color: 'green' }, sac: 'note' },
  { name: 'quick note patch', m: 'PATCH', p: '/api/notes/{id:quickNoteIds.0}', body: { title: 'LN sticky note (patched)', content: 'LN fixture sticky body (patched).' } },
  { name: 'archive read', m: 'GET', p: '/api/notes/archive' },
  { name: 'attach read (project attach widget)', m: 'GET', p: '/api/notes/attach?note_id={id:quickNoteIds.0}' },
  { name: 'attach picker fragment', m: 'GET', p: '/api/notes/attach-picker?note_id={id:quickNoteIds.0}', htmx: true },
  { name: 'checklist item add', m: 'POST', p: '/api/notes/list/{id:quickNoteIds.1}', body: { text: 'LN capture list item' }, note: 'JSON branch answers {ok}; item ids live in the note content', pre: async (ln, ctx) => { ctx.sac.checklistNote = ln.ids.quickNoteIds[1] } },
  {
    name: 'checklist item patch (toggle done)',
    m: 'PATCH',
    p: '/api/notes/list/{sac:item}',
    body: { done: 1 },
    pre: async (ln, ctx) => {
      const w = await ln.api('GET', '/api/notes')
      const n = (w.notes || []).find((x) => x.id === ctx.sac.checklistNote)
      const items = JSON.parse(n.content)
      ctx.sac.item = items[items.length - 1].id
    },
  },
  { name: 'checklist item delete', m: 'DELETE', p: '/api/notes/list/{sac:item}', note: 'destructive — sacrificial checklist item' },
  { name: 'quick note reorder', m: 'POST', p: '/api/notes/reorder', body: { ids: ['{id:quickNoteIds.0}', '{id:quickNoteIds.1}'] } },
  { name: 'quick note move (convert to idea)', m: 'POST', p: '/api/notes/{sac:note}/move', body: { target: 'idea' }, note: 'move = the to-idea/to-do conversion; the note is soft-deleted into trash by the move' },
  { name: 'quick note soft delete (to trash)', m: 'DELETE', p: '/api/notes/{id:quickNoteIds.0}', note: 'the 7-day trash path (soft delete)' },
  { name: 'quick note restore (from trash)', m: 'POST', p: '/api/notes/{id:quickNoteIds.0}/restore' },
  { name: 'vault bootstrap', m: 'GET', p: '/api/vault/bootstrap' },
  { name: 'vault folder create', m: 'POST', p: '/api/vault/folders', body: { name: 'LN capture vault folder (sacrificial)' }, sac: 'folder' },
  { name: 'vault folder patch (rename)', m: 'PATCH', p: '/api/vault/folders/{sac:folder}', body: { name: 'LN capture vault folder (renamed)' } },
  { name: 'vault notes list', m: 'GET', p: '/api/vault/notes' },
  { name: 'vault notes list (trash view)', m: 'GET', p: '/api/vault/notes?view=trash' },
  { name: 'vault note create', m: 'POST', p: '/api/vault/notes', body: { title: 'LN capture vault note (sacrificial)', content: 'LN capture vault body.', folderId: '{id:vaultFolderId}', tags: '#lncapture' }, sac: 'vaultNote' },
  { name: 'vault note read', m: 'GET', p: '/api/vault/notes/{id:vaultNoteIds.0}' },
  { name: 'vault note patch', m: 'PATCH', p: '/api/vault/notes/{id:vaultNoteIds.0}', body: { title: 'LN vault note 1 (patched)', tags: '#ln,#lncapture' } },
  { name: 'vault note duplicate', m: 'POST', p: '/api/vault/notes/{id:vaultNoteIds.0}/duplicate' },
  { name: 'vault note reorder', m: 'POST', p: '/api/vault/notes/reorder', body: { ids: ['{id:vaultNoteIds.0}'] } },
  { name: 'vault note export (markdown)', m: 'GET', p: '/api/vault/notes/{id:vaultNoteIds.0}/export.md' },
  {
    name: 'vault note soft delete (to trash)',
    m: 'DELETE',
    p: '/api/vault/notes/{sac:vaultNote}',
    note: 'destructive — the LIVE sacrificial note (the fixture trash row is already deleted: DELETE on it answers 404)',
    pre: async (ln, ctx) => {
      const n = await ln.api('POST', '/api/vault/notes', { title: 'LN capture vault note (sacrificial)', content: 'LN capture vault body.', folderId: ln.ids.vaultFolderId })
      ctx.sac.vaultNote = n.note.id
    },
  },
  { name: 'vault note restore (from trash)', m: 'POST', p: '/api/vault/notes/{sac:vaultNote}/restore' },
  {
    name: 'vault duplicate soft delete (to trash)',
    m: 'DELETE',
    p: '/api/vault/notes/{sac:dup}',
    note: 'purge only works on trashed notes — trash the sacrificial duplicate first',
    pre: async (ln, ctx) => {
      const d = await ln.api('POST', '/api/vault/notes/' + ln.ids.vaultNoteIds[0] + '/duplicate')
      ctx.sac.dup = d.note.id
    },
  },
  { name: 'vault note purge (hard delete from trash)', m: 'POST', p: '/api/vault/notes/{sac:dup}/purge', note: 'destructive — sacrificial duplicate purged' },
  { name: 'vault folder delete', m: 'DELETE', p: '/api/vault/folders/{sac:folder}', note: 'destructive — sacrificial folder' },
  { name: 'vault import (sparks)', m: 'POST', p: '/api/vault/import/sparks', note: 'creates vault notes from the fixture sparks (an Ideas folder appears)' },
  { name: 'vault import (quick notes)', m: 'POST', p: '/api/vault/import/quicknotes', note: 'creates vault notes from the fixture quick notes (a Notebook folder appears)' },
]

const ideasSteps = [
  { name: 'project list (ideas filter client-side)', m: 'GET', p: '/api/projects', note: 'the Ideas page reads the project list and filters sparks client-side' },
  { name: 'spark create (into folder)', m: 'POST', p: '/api/projects', body: { title: 'LN capture spark (sacrificial)', status: 'spark', folder_id: '{id:sparkFolderId}' }, sac: 'spark' },
  { name: 'spark patch', m: 'PATCH', p: '/api/projects/{id:sparkProjectIds.0}', body: { description: 'LN fixture idea (patched by capture).' } },
  { name: 'spark promote (status change)', m: 'PATCH', p: '/api/projects/{id:sparkProjectIds.1}', body: { status: 'planning' } },
  { name: 'duplicate check (hit)', m: 'GET', p: '/api/projects/duplicate-check?title=' + encodeURIComponent('LN Spark A') },
  { name: 'duplicate check (miss)', m: 'GET', p: '/api/projects/duplicate-check?title=' + encodeURIComponent('LN no such spark') },
  { name: 'spark folders list', m: 'GET', p: '/api/projects/sparks/folders' },
  { name: 'spark folder create', m: 'POST', p: '/api/projects/sparks/folders', body: { name: 'LN capture spark folder (sacrificial)' }, sac: 'folder' },
  { name: 'spark folder patch (rename)', m: 'PATCH', p: '/api/projects/sparks/folders/{sac:folder}', body: { name: 'LN capture spark folder (renamed)' } },
  { name: 'spark folder banner set (base64 JSON)', m: 'PUT', p: '/api/projects/sparks/folders/{sac:folder}/banner', body: { mimeType: 'image/png', dataBase64: TINY_PNG } },
  { name: 'spark folder banner file read', m: 'GET', p: '/api/projects/sparks/folders/{sac:folder}/banner/file', binary: true },
  { name: 'spark folder banner delete', m: 'DELETE', p: '/api/projects/sparks/folders/{sac:folder}/banner' },
  { name: 'spark screenshots list', m: 'GET', p: '/api/projects/{id:sparkProjectIds.0}/screenshots', note: 'empty list — the fixture spark carries no screenshot' },
  { name: 'spark soft delete', m: 'DELETE', p: '/api/projects/{sac:spark}', note: 'destructive — sacrificial spark (soft to trash)' },
  { name: 'spark folder delete', m: 'DELETE', p: '/api/projects/sparks/folders/{sac:folder}', note: 'destructive — LAST ideas capture (sweeps member sparks to unfiled, RECON §6.7 gap 9)' },
]

const chromeSteps = [
  { name: 'nav fragment', m: 'GET', p: '/api/nav' },
  { name: 'auth me (identity)', m: 'GET', p: '/api/auth/me' },
  { name: 'notifications read', m: 'GET', p: '/api/notifications' },
  { name: 'login (fixture credentials)', m: 'POST', p: '/api/auth/login', body: { login: '{FIXTURE_USER}', password: '{FIXTURE_PASSWORD}' }, note: 'the bridge login round-trip (RECON §1.2); Set-Cookie value redacted' },
  { name: 'logout', m: 'POST', p: '/api/auth/logout', note: 'LAST capture overall — the session cookie dies here' },
]

const MANIFESTS = { kanban: kanbanSteps, todo: todoSteps, notes: notesSteps, ideas: ideasSteps, chrome: chromeSteps }
const AREAS = Object.keys(MANIFESTS)

// --- run -----------------------------------------------------------------------
const ln = await bootLocalnode({ src })
const captured = {}
for (const area of AREAS) {
  captured[area] = await run(ln, area, MANIFESTS[area])
  process.stdout.write(' [' + area + ' ok]\n')
}
await ln.close()

const rev = spawnSync('git', ['-C', src, 'rev-parse', '--short', 'HEAD'], { encoding: 'utf8' })

mkdirSync(OUT_DIR, { recursive: true })
let total = 0
const nonOk = []
for (const area of AREAS) {
  const samples = captured[area]
  total += samples.length
  for (const s of samples) if (s.response.status >= 300) nonOk.push(area + ': ' + s.name + ' → ' + s.response.status)
  const doc = {
    area,
    generated: new Date().toISOString(),
    source: { repo: 'assadigit/hibana-source', ref: (rev.stdout || '').trim(), note: 'samples captured by scripts/localnode/capture-samples.mjs against a seeded localnode boot' },
    fixtureUser: { email: ln.user, password: ln.password, note: 'fixture-only credentials (docs/desktop/samples/README.md)' },
    count: samples.length,
    samples,
  }
  writeFileSync(join(OUT_DIR, area + '.json'), JSON.stringify(doc, null, 2) + '\n')
}
process.stdout.write('\n[capture] ' + total + ' samples across ' + AREAS.length + ' areas → ' + OUT_DIR + '\n')
if (nonOk.length > 0) {
  process.stdout.write('[capture] NON-2XX CAPTURES (inspect + fix the manifest):\n  ' + nonOk.join('\n  ') + '\n')
  process.exit(1)
}
process.stdout.write('[capture] all samples 2xx\n')
