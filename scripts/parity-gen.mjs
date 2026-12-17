#!/usr/bin/env node
// parity-gen.mjs — generates docs/desktop/PARITY.md (S03; spec §7 Phase-0 expansion).
//
// Combines the endpoint walk (scripts/parity-walk.mjs — the validated 266-route
// Hono walk of hibana-source) with the mode/owner/test classification rules
// below and the page/feature seed (spec §7 rows 1–32 + the desktop-only
// extras), and writes the full parity ledger: one row per page, per
// user-visible feature, per API endpoint.
//
// Modes (spec §7): OFFLINE = bundled page + local API (Lane B) · ONLINE =
// gateway (Lane D) · AUTH = sign-in surfaces · EXCLUDED = deliberately not in
// the desktop app (D6) · n/a = not an app surface (server-side/dev/redirects).
//
// Re-run when hibana-source's route set moves (S04–S06) and re-curate the
// classification rules + the feature rows from the diff:
//   node scripts/parity-gen.mjs --src ../hibana-source
// The generator FAILS (exit 1) if any endpoint row misses every rule — no
// silent defaults. Rules are ordered; the first match wins.

import { spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync, mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { resolve, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const REPO = resolve(HERE, '..')
let src = null
for (let i = 2; i < process.argv.length; i++) {
  if (process.argv[i] === '--src') src = resolve(process.argv[++i])
  else { console.error('[parity-gen] unknown arg ' + process.argv[i]); process.exit(1) }
}
if (!src) src = resolve(REPO, '..', 'hibana-source')

// --- 1. the endpoint walk -------------------------------------------------------
const tmp = mkdtempSync(join(tmpdir(), 'parity-gen-'))
const tsvPath = join(tmp, 'walk.tsv')
const walk = spawnSync(process.execPath, [join(HERE, 'parity-walk.mjs'), '--src', src, '--tsv', tsvPath], { encoding: 'utf8' })
if (walk.status !== 0) {
  console.error('[parity-gen] parity-walk failed:\n' + walk.stderr)
  process.exit(1)
}
const walkLines = readFileSync(tsvPath, 'utf8').split('\n').filter(Boolean)
const rows = walkLines.map((l) => {
  const [method, path, where] = l.split('\t')
  return { method, path, where }
})

// --- 2. classification rules (ordered; first match wins) ------------------------
// Each rule: { when: (r) => boolean, ...mode/owner/test/note }
const L = (area, session) => ({ mode: 'OFFLINE', owner: 'localapi · ' + area, test: 'diff:' + area + ' (' + session + ')' })
const G = (page) => ({ mode: 'ONLINE', owner: 'gateway (Lane D)', test: 'probe-online:' + page })
const X = { mode: 'EXCLUDED', owner: 'gateway blocklist', test: 'gateway-blocklist (S08/S10)' }
const NA = (why) => ({ mode: 'n/a', owner: '—', test: '—', note: why })
const R = (when, then) => ({ when, ...then })

const RULES = [
  // n/a — server-side / external-client / dev surfaces the app never calls
  R((r) => r.method === 'ALL' && r.path === '/mcp', NA('server-side: the MCP endpoint for external AI clients (Bearer, no session)')),
  R((r) => r.path.startsWith('/oauth/'), NA('server-side: MCP OAuth for external clients')),
  R((r) => r.path.startsWith('/.well-known/'), NA('server-side: MCP discovery documents')),
  R((r) => r.path === '/api/health', NA('monitors + the localnode harness; never an app surface')),
  // S06: the desktop sync ENGINE's delta feed (spec §8.2.4) — the Go engine calls it
  // directly with the Go-held cookie (the bundled pages never do); §8.2.5: an older
  // deploy answers 404 → the engine falls back to full pulls. Serves the four
  // offline areas' data, so the mode is OFFLINE; the S14 scenarios own its tests.
  R((r) => r.path === '/api/sync/changes', { mode: 'OFFLINE', owner: 'sync engine (Go) — the delta feed', test: 'sync:delta (S14 scenarios 1/3/13 + the 404 full-pull fallback)' }),
  R((r) => r.path === '/api/dev/telegram-webhook', NA('server-side: the dev Telegram callback')),
  R((r) => r.path === '/api/devboard/ping', NA('dev helper (the devboard ping)')),
  R((r) => r.path === '/api/telegram/webhook', NA('server-side: the Telegram callback (rule 11 secret-token)')),
  R((r) => r.path === '/api/dev/github-ping' || r.path === '/api/dev/test-email', NA('owner/dev helpers; no page calls them')),
  // EXCLUDED — the blocked surfaces (spec §7 rows 25–27)
  R((r) => r.path.startsWith('/api/admin/'), X),
  // AUTH lane
  R((r) => r.path === '/api/auth/login' || r.path === '/api/auth/logout', { mode: 'AUTH', owner: 'ui bridge (existing) + gateway', test: 'probe-login' }),
  R((r) => r.path === '/api/auth/me', { mode: 'AUTH', owner: 'localapi · chrome (cache)', test: 'diff:chrome (S15)' }),
  // chrome served from cache (spec §9.2)
  R((r) => r.path === '/api/nav' || r.path === '/api/notifications', { mode: 'OFFLINE', owner: 'localapi · chrome (cache)', test: 'diff:chrome (S15)' }),
  // To-do — Lane B (sadhana)
  R((r) => r.path.startsWith('/api/sadhana'), L('todo', 'S19/S20/S21')),
  // Notes — Lane B (quick notes + vault)
  R((r) => r.path === '/api/notes' || r.path.startsWith('/api/notes/'), L('notes-quick', 'S22')),
  R((r) => r.path.startsWith('/api/vault/'), L('notes-vault', 'S23')),
  // Ideas — Lane B (sparks family; the banner FILE read is media/Lane C)
  R((r) => r.path === '/api/projects/duplicate-check', L('ideas', 'S24')),
  R((r) => /^\/api\/projects\/sparks\/folders\/[^/]+\/banner\/file$/.test(r.path), G('ideas (banner bytes; S25 media cache)')),
  R((r) => r.path.startsWith('/api/projects/sparks/'), L('ideas', 'S24')),
  // Kanban — Lane B (the devboard island families)
  R((r) => /^\/api\/projects\/[^/]+\/devboard/.test(r.path), L('kanban', 'S15')),
  R((r) => /^\/api\/projects\/[^/]+\/devtasks/.test(r.path), L('kanban', 'S16')),
  R((r) => r.path.startsWith('/api/devtasks/'), L('kanban', 'S16')),
  R((r) => r.path.startsWith('/api/sprints/'), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/sprints/.test(r.path), L('kanban', 'S17')),
  R((r) => r.path.startsWith('/api/strategies/'), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/strategies/.test(r.path), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/archives/.test(r.path), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/screenshots/.test(r.path), L('kanban', 'S17')),
  R((r) => r.path === '/api/media/screenshots' && r.method === 'DELETE', L('kanban', 'S17')),
  R((r) => r.path.startsWith('/api/tags'), L('kanban', 'S16')),
  R((r) => r.path === '/api/categories', L('kanban', 'S17')),
  R((r) => r.path.startsWith('/api/categories/'), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/categories$/.test(r.path), L('kanban', 'S17')),
  R((r) => /^\/api\/projects\/[^/]+\/tags(\/.+)?$/.test(r.path), L('kanban', 'S17')),
  R((r) => r.path === '/api/screenshots' || r.path.startsWith('/api/screenshots/'), L('kanban', 'S17')),
  R((r) => r.path.startsWith('/api/backlog/'), G('project detail (plan docs)')),
  R((r) => r.path.startsWith('/api/clients') || r.path.startsWith('/api/payments') || r.path.startsWith('/api/hurdles') || r.path.startsWith('/api/links') || r.path.startsWith('/api/tasks'), G('clients (client-work)')),
  // project CRUD — Lane B (the switcher/CRUD family; §9.2 "project create/patch")
  R((r) => r.path === '/api/projects' && (r.method === 'GET' || r.method === 'POST'), L('kanban', 'S15/S17')),
  R((r) => /^\/api\/projects\/[^/]+$/.test(r.path), L('kanban', 'S15/S17')),
  R((r) => /^\/api\/projects\/[^/]+\/(restore|revive|archive|unarchive)$/.test(r.path), L('kanban', 'S17')),
  // media file reads — Lane C (gateway) with the S25 local cache
  R((r) => r.path.startsWith('/api/media/'), G('media files (S25 local cache)')),
  R((r) => /^\/api\/projects\/[^/]+\/logo\/file$/.test(r.path), G('project (logo bytes)')),
  // ONLINE — everything else, by page family (spec §7 rows)
  R((r) => r.path.startsWith('/api/dashboard'), G('dashboard')),
  // M26/M27 (the dashboard/projects search round): the register's last
  // dashboard-family ONLINE row flips OFFLINE over the mirror v15 FTS family.
  R((r) => r.path.startsWith('/api/search'), L('search', 'M26/M27')),
  R((r) => r.path.startsWith('/api/reports') || r.path.startsWith('/api/timeline'), G('reports')),
  R((r) => r.path.startsWith('/api/export'), G('settings (export & backup)')),
  R((r) => r.path.startsWith('/api/calendar'), G('calendar')),
  R((r) => r.path.startsWith('/api/canvas'), G('canvas')),
  R((r) => r.path.startsWith('/api/media'), G('gallery')),
  // M25c (the D-06 settings family's page half — decision 167's FULL NINE): the
  // settings family's NINE endpoint rows flip OFFLINE (the M25b data half's
  // localapi arms + the M25c page embed + the chips fragment arm). The 29
  // server-only rows KEEP their recorded rule-outs BELOW (D-168 — the
  // exports, the Telegram trio, the Obsidian import, the MCP family; the
  // decision-66 refresh class: a named partial close, never a silent gap).
  R((r) => r.method === 'GET' && r.path === '/api/settings', L('settings', 'S75/M25b/M25c')),
  R((r) => r.method === 'PATCH' && r.path === '/api/settings', L('settings', 'S75/M25b/M25c')),
  R((r) => r.method === 'GET' && r.path === '/api/settings/overview', L('settings (chrome QUARTET)', 'S75/M25b/M25c')),
  R((r) => r.method === 'GET' && r.path === '/api/settings/trash', L('settings (mirror + the age-out filter)', 'M25b/M25c')),
  R((r) => r.method === 'POST' && r.path === '/api/settings/trash/purge', L('settings (queued purge)', 'M25b/M25c')),
  R((r) => r.method === 'POST' && r.path === '/api/settings/trash/empty', L('settings (queued empty)', 'M25b/M25c')),
  R((r) => r.method === 'PUT' && r.path === '/api/settings/avatar', L('settings (media queue)', 'M25b/M25c')),
  R((r) => r.method === 'DELETE' && r.path === '/api/settings/avatar', L('settings (the seat + the un-landed-upload cancel)', 'M25b/M25c')),
  R((r) => r.method === 'GET' && r.path === '/api/settings/avatar/file', L('settings (cache lane)', 'M25b/M25c')),
  R((r) => r.path.startsWith('/api/settings'), G('settings')),
  R((r) => r.path.startsWith('/api/auth/'), G('signup/reset (auth pages)')),
  R((r) => r.path.startsWith('/api/telegram'), G('settings (Telegram)')),
  R((r) => r.path === '/api/dev/telegram-status', G('settings (Telegram)')),
  R((r) => r.path.startsWith('/api/import'), G('settings (Obsidian import)')),
  R((r) => r.path.startsWith('/api/mcp-settings'), G('settings (AI Access)')),
  R((r) => r.path.startsWith('/api/ai'), G('everywhere (Magic Button)')),
  R((r) => r.path === '/api/rail', G('everywhere (rail panel)')),
  R((r) => r.path === '/api/ov-tasks', G('tasks (All-tasks view)')),
  R((r) => /^\/api\/projects\/[^/]+\/(hurdles|links|payments|reminders|tasks|backlog|note|logo)/.test(r.path), G('project detail')),
]

const classify = (r) => {
  for (const rule of RULES) {
    if (rule.when(r)) return rule
  }
  return null
}

const classified = []
const missed = []
for (const r of rows) {
  // app.ts's own registrations are PAGE routes (section B) — not API endpoint rows.
  if (r.where.startsWith('src/app.ts')) continue
  if (r.path === '*') continue // the final fallback — page-level row 32 (the bundled 404)
  const c = classify(r)
  if (!c) missed.push(r.method + ' ' + r.path + ' (' + r.where + ')')
  classified.push({ ...r, ...c, note: c && c.note ? c.note : '' })
}
if (missed.length > 0) {
  console.error('[parity-gen] UNCLASSIFIED ENDPOINTS (add rules):\n  ' + missed.join('\n  '))
  process.exit(1)
}

// --- 3. the page/feature seed (spec §7 rows 1–32 + desktop-only extras) --------
const PAGES = [
  ['1', 'Sign in', 'login.html', 'AUTH', 'The existing split-layout sign-in card; sign-out + sign-in as a different account wipes account-scoped local data (existing).', 'router/auth (existing) + gateway', 'probe-login', 'Done (existing)'],
  ['2', 'Create account with invite code', 'signup.html', 'ONLINE', 'Reachable from the sign-in card; works through the gateway.', 'gateway', 'probe-online:signup', 'Not started'],
  ['3', 'Forgot / reset password', 'reset.html', 'ONLINE', 'Reachable from the sign-in card.', 'gateway', 'probe-online:reset', 'Not started'],
  ['4', 'Email confirmation', 'confirm.html', 'ONLINE', 'Opens in the system browser from the email; the app needs nothing.', 'system browser', '—', 'n/a (system browser)'],
  ['5', 'Dashboard (search, widgets, quick-notes widget)', 'dashboard.html', 'ONLINE', 'All widgets render and act. Global search works.', 'gateway', 'probe-online:dashboard', 'Not started'],
  ['6', 'To-do list (four quadrants, tags, fuzzy dates, exact due date/time, recurrence, pin, progress, per-task journal, focus view, quadrant rename/style/reorder, archive + restore, soft delete + undo, Monday sweep)', 'sadhana.html (/to-do-list)', 'OFFLINE', 'Every action works offline and syncs; recurrence resets match the server (§9.4).', 'bundled page + localapi · todo', 'diff:todo + offline e2e (S19–S21)', 'Not started'],
  ['7', 'Projects list (folders, filters, create)', 'projects.html', 'ONLINE', 'Create, edit, filter, archive.', 'gateway', 'probe-online:projects', 'Not started'],
  ['8', 'Project detail (description, hurdles, links, payments, reminders, embedded board, screenshots)', 'project.html', 'OFFLINE', 'The whole page offline: the doc from the island, the whole #project-body rides the server-rendered detailHtml htmx fragment over the Lane B arm (the mirror v12 detail fold); the writes queue through the outbox.', 'bundled page + localapi · detail (the M22b fragment arm)', 'probe-projectdetail (M22b)', 'Done (M22b — the PARITY register row carries the full record; the generator seed mirrors the flipped state)'],
  ['9', 'Kanban (five lanes, ⋯ lane menus, labels manager, sprints, strategies, archive-done, drag, screenshots)', 'board.html (/kanban)', 'OFFLINE', 'Existing features + offline edits (create, edit, move, reorder, complete, delete, label, archive-done, screenshot attach) with per-card sync badges.', 'bundled island + localapi · kanban', 'diff:kanban + offline e2e (S15–S18)', 'Partly (online island works today; offline edits not started)'],
  ['10', 'Sprint page (sprints, strategies, deadlines, together-assignment)', 'sprint.html', 'OFFLINE', 'Already bundled; extend to offline writes.', 'bundled page + localapi · kanban', 'diff:kanban (S17)', 'Not started'],
  ['11', 'Ideas list (folders, banners, pinned, cover, duplicate check, quick add)', 'sparks.html', 'OFFLINE', 'Offline create/edit/move/pin/delete; quick add offline.', 'bundled page + localapi · ideas', 'diff:ideas + offline e2e (S24–S25)', 'Not started'],
  ['12', 'Idea detail (text, folder, screenshots/images, promote to project)', 'spark.html', 'OFFLINE', 'Offline edit; images queued offline. "Promote" works offline if it is a plain field change; otherwise queued.', 'bundled page + localapi · ideas', 'diff:ideas + offline e2e (S24–S25)', 'Not started'],
  ['13', 'Notes: sticky/quick notes (note + checklist, color, sticky, date, archive, move, restore, project attach)', 'notes.html, /api/notes', 'OFFLINE', 'All actions offline.', 'page (dashboard widget is ONLINE) + localapi · notes-quick', 'diff:notes-quick + offline e2e (S22)', 'Not started'],
  ['14', 'Notes: notebook/vault (folders, notes, star, tags, duplicate, reorder, trash, restore, purge, export .md, import from sparks/quick notes)', 'notes.html, /api/vault/*', 'OFFLINE', 'All actions offline; export .md generated locally; imports local too.', 'page + localapi · notes-vault', 'diff:notes-vault + offline e2e (S23)', 'Not started'],
  ['15', 'Calendar (and ICS export)', 'calendar.html', 'ONLINE', 'Page works; ICS download works.', 'gateway', 'probe-online:calendar', 'Not started'],
  ['16', 'Canvas', 'canvas.html', 'ONLINE', 'Works; its own offline queue keeps working inside the window.', 'gateway', 'probe-online:canvas', 'Not started'],
  ['17', 'Whiteboard', 'whiteboard.html', 'ONLINE', 'Works.', 'gateway', 'probe-online:whiteboard', 'Not started'],
  ['18', 'Gallery', 'gallery.html', 'ONLINE', 'Works; images load.', 'gateway', 'probe-online:gallery', 'Not started'],
  ['19', 'Archive', 'archive.html', 'ONLINE', 'Works.', 'gateway', 'probe-online:archive', 'Not started'],
  ['20', 'Reports', 'reports.html', 'ONLINE', 'Works.', 'gateway', 'probe-online:reports', 'Not started'],
  // M25d (decision 133's page — the owner's four-part order part D): the
  // seed mirrors the flipped state (the M22b law) — the register's LAST
  // section-A gateway page is a bundled island document.
  ['21', 'Notifications', 'notifications.html', 'OFFLINE', 'The whole page offline: the doc from the island (the M25d embed), the feed over the M14 fragment arm on the mirror, the badge over the chrome cache.', 'bundled page (M25d) + localapi · notifications-fragment (M14) + chrome (badge cache)', 'probe-notificationspage (M25d) + diff:notif (M14)', 'Done (M25d — the register row carries the full record; the generator seed mirrors the flipped state)'],
  ['22', 'Client-work (clients, payments, reminders)', 'clients.html + project sections', 'ONLINE', 'Works. (No Windows notifications in this version.)', 'gateway', 'probe-online:clients', 'Not started'],
  ['23', 'All-tasks view', 'tasks.html', 'ONLINE', 'Works — verified: the static htmx shell + GET /api/ov-tasks fragment (RECON §5).', 'gateway', 'probe-online:tasks', 'Not started'],
  ['24', 'Settings: Preferences, View options, Account (avatar), Theme, Tags, Categories, Invites, Telegram, Obsidian import (one-time), Export & backup, Trash, AI Access (MCP) tokens/consent/activity', 'settings.html', 'OFFLINE', 'The whole page offline: the doc from the island (the M25c embed), the prefs read composes the chrome QUARTET cached overview + the pending seats, the writes queue through the outbox (the PATCH prefs + the trash purge/empty) + the media queue (the avatar trio), the chips ride the M25c fragment arm; the 29 server-only sections render their honest dead-wire states (D-168 rule-outs: the MCP rows, the Telegram trio, the Obsidian import, the file exports).', 'bundled page + localapi \u00b7 settings (M25b arms + the M25c chips arm)', 'probe-settingspage (M25c) + TestM25bDifferentialSettings + TestM25cDifferentialChips', 'Done (M25c \u2014 the PARITY register row carries the full record; the generator seed mirrors the flipped state)'],
  ['25', 'Settings → Owner tools', 'settings.html', 'EXCLUDED', 'Hidden (§6.4; selectors verified in RECON §4).', 'gateway (hide + blocklist)', 'gateway-blocklist (S08/S10)', 'Not started'],
  ['26', 'Settings → Web clipper', 'settings.html, clip.html', 'EXCLUDED', 'Hidden / blocked page.', 'gateway (hide + blocklist)', 'gateway-blocklist (S08/S10)', 'Not started'],
  ['27', 'Admin console', 'admin.html, /api/admin/*', 'EXCLUDED', 'Blocked page with "Open in browser".', 'gateway blocklist', 'gateway-blocklist (S08/S10)', 'Not started'],
  ['28', 'Language switch EN/FA, theme, calendar type', 'everywhere', 'all', 'Persists; applies instantly in every lane (serve-time lang/dir/theme stamping extended to gateway HTML).', 'router (stamp) + gateway', 'probe-online:i18n + FA/RTL probes', 'Not started'],
  ['29', 'Left rail / navigation', 'everywhere', 'all', 'Identical to the web; rail links between offline pages and gateway pages work seamlessly in one window.', 'router + gateway', 'probe-online:rail', 'Not started'],
  ['30', 'Telegram, MCP server, email reminders', 'server-side', 'n/a', 'Unchanged; configured through Settings (row 24).', 'server', '—', 'n/a'],
  ['31', 'External links', 'everywhere', 'all', 'Open in the system browser.', 'gateway', 'probe-online:external-links', 'Not started'],
  ['32', '404 / unknown path', 'any', 'all', 'Friendly bundled page.', 'router (bundled 404)', 'probe-online:unknown-path', 'Not started'],
]

const DESKTOP_ONLY = [
  ['D1', 'Sign-in card / different account', 'the desktop shell', 'AUTH', 'Existing behavior kept.', 'ui bridge (existing)', 'probe-login (existing)', 'Done (existing)'],
  ['D2', 'Sync button + sheet + per-item badges', 'every offline page', 'OFFLINE', 'The four states per item; toolbar count badge; quiet status line; Sync sheet (last sync, per-area counts, named held ops, Needs-your-attention).', 'ui/sync (extend)', 'sync e2e scenarios (S14+)', 'Not started'],
  ['D3', 'Desktop settings sheet (Sync, Update app, GitHub access, Account, Appearance, Hotkeys, close-to-tray, start-with-Windows)', 'the desktop shell', 'OFFLINE', 'All sections work incl. Hotkeys (S27–S28).', 'ui/desktop-settings', 'probe-settings (existing + S28)', 'Partly (existing sections done; Hotkeys S28)'],
  ['D4', 'Tray + close-to-tray', 'the desktop shell', 'OFFLINE', 'Kept as today.', 'ui/tray (existing)', 'existing unit tests', 'Done (existing)'],
  ['D5', 'Quick-capture hotkeys + capture window', 'system-wide', 'OFFLINE', 'Ctrl+Alt+H Idea / Ctrl+Alt+N sticky note; frameless always-on-top capture; writes through the local API.', 'internal/hotkeys + internal/capture', 'hotkey unit tests + offline capture e2e (S27–S28)', 'Not started'],
  ['D6', '"Needs your attention" list (conflicts)', 'Sync sheet', 'OFFLINE', 'Delete-vs-edit conflicts with Restore-as-new + Discard.', 'sync (conflicts table)', 'sync e2e scenario 6 (S14)', 'Not started'],
  ['D7', 'Offline page ("This page needs the internet")', 'non-bundled pages while offline', 'OFFLINE', 'Buttons to the four offline areas.', 'router (offline page)', 'probe-online:offline-banner (S10)', 'Not started'],
  ['D8', 'Blocked page (admin/clipper)', 'EXCLUDED paths', 'EXCLUDED', '"Open in browser" for blocked surfaces.', 'gateway', 'gateway-blocklist (S08)', 'Not started'],
]

const ROOT_ROUTES = [
  ['GET /app', 'AUTH/ONLINE', 'The authenticated shell → Dashboard (requireAuth + assets).', 'probe-online:dashboard'],
  ['GET /kanban', 'OFFLINE', 'The bundled board entry (requireAuth-gated, loginNext preserved).', 'offline probe (S18)'],
  ['GET /to-do-list', 'OFFLINE', 'The bundled to-do board (sadhana.html).', 'offline probe (S19)'],
  ['GET /signup · /confirm', 'ONLINE', 'Signup + confirmation pages through the gateway.', 'probe-online:signup'],
  ['GET /register · /verify · /register.html · /verify.html', 'n/a', '301 redirects to /signup · /confirm (kept for old links).', '—'],
  ['GET /timeline · /timeline.html', 'n/a', '301 redirect to /reports.html (activity merged into Reports).', '—'],
  ['GET /to-do-list.html · /kanban.html', 'n/a', '301 redirects to the canonical short forms.', '—'],
  ['GET *', 'OFFLINE', 'The final assets fallback → branded 404 (page row 32).', 'probe-online:unknown-path'],
]

// --- 4. assemble -----------------------------------------------------------------
const byMode = {}
for (const r of classified) byMode[r.mode] = (byMode[r.mode] || 0) + 1
const nRows = classified.length
const rev = spawnSync('git', ['-C', src, 'rev-parse', '--short', 'HEAD'], { encoding: 'utf8' }).stdout.trim()

const esc = (s) => String(s).replace(/\|/g, '\\|')
const out = []
out.push('# Hibana desktop port — PARITY (Phase 0 expansion, S03)')
out.push('')
out.push('One row per page, per user-visible feature, and per API endpoint (spec §7).')
out.push('Generated by `scripts/parity-gen.mjs` from `scripts/parity-walk.mjs`\'s validated')
out.push('endpoint walk of hibana-source @ `' + rev + '`: **' + nRows + ' API endpoint rows** (every route')
out.push('registered under src/routes/) + the 14 app.ts root page routes (section B) + the')
out.push('page/feature tables (section A). The walk was validated 266/266 (S03) and')
out.push('re-validated 267/267 (S06, the /api/sync/changes addition) against the')
out.push('runtime Hono route table (the runtime table\'s extra rows are middleware')
out.push('`use()` handlers and inline-middleware duplicates, not endpoints).')
out.push('')
out.push('**Modes:** OFFLINE = bundled page + local API (Lane B) · ONLINE = gateway (Lane D) ·')
out.push('AUTH = sign-in surfaces · EXCLUDED = deliberately not in the desktop app (D6) ·')
out.push('n/a = not an app surface (server-side/dev/redirect). **Status:** nothing is "done"')
out.push('until its row has a passing test; "Done (existing)" marks behavior the Kanban app')
out.push('already ships.')
out.push('')
out.push('Endpoint mode counts: ' + Object.entries(byMode).sort().map(([k, v]) => k + ' ' + v).join(' · ') + '.')
out.push('The captured Lane B request/response samples live in `docs/desktop/samples/` (135')
out.push('samples; RECON §8 indexes them); the per-table delta classification lives in RECON §7.')
out.push('')
out.push('---')
out.push('')
out.push('## A. Pages and user-visible features (spec §7 seed, curated)')
out.push('')
out.push('| # | Page / feature | Path | Mode | Desktop acceptance | Owner | Test | Status |')
out.push('|---|---|---|---|---|---|---|---|')
for (const p of PAGES) out.push('| ' + p[0] + ' | ' + esc(p[1]) + ' | ' + p[2] + ' | ' + p[3] + ' | ' + esc(p[4]) + ' | ' + p[5] + ' | ' + p[6] + ' | ' + p[7] + ' |')
out.push('')
out.push('### Desktop-only extras (spec §7 tail; D5)')
out.push('')
out.push('| # | Feature | Where | Mode | Desktop acceptance | Owner | Test | Status |')
out.push('|---|---|---|---|---|---|---|---|')
for (const p of DESKTOP_ONLY) out.push('| ' + p[0] + ' | ' + esc(p[1]) + ' | ' + p[2] + ' | ' + p[3] + ' | ' + esc(p[4]) + ' | ' + p[5] + ' | ' + p[6] + ' | ' + p[7] + ' |')
out.push('')
out.push('## B. Root page routes (app.ts)')
out.push('')
out.push('| Route | Mode | Notes | Test |')
out.push('|---|---|---|---|')
for (const r of ROOT_ROUTES) out.push('| ' + r[0] + ' | ' + r[1] + ' | ' + esc(r[2]) + ' | ' + r[3] + ' |')
out.push('')
out.push('## C. API endpoints (every route registered under src/routes/, ' + nRows + ' rows)')
out.push('')
out.push('| Method | Path | Registered at | Mode | Owner | Test | Status |')
out.push('|---|---|---|---|---|---|---|')
for (const r of classified) {
  out.push('| ' + r.method + ' | ' + esc(r.path) + ' | ' + r.where + ' | ' + r.mode + ' | ' + esc(r.owner) + (r.note ? ' (' + esc(r.note) + ')' : '') + ' | ' + r.test + ' | Not started |')
}
out.push('')

writeFileSync(join(REPO, 'docs', 'desktop', 'PARITY.md'), out.join('\n'))
rmSync(tmp, { recursive: true, force: true })
console.log('[parity-gen] ' + nRows + ' endpoint rows + ' + PAGES.length + ' page rows + ' + DESKTOP_ONLY.length + ' desktop-only rows → docs/desktop/PARITY.md')
console.log('[parity-gen] modes: ' + Object.entries(byMode).sort().map(([k, v]) => k + '=' + v).join(' '))
