#!/usr/bin/env node
// ============================================================================
// probe-settings.mjs — the v0.1.17 settings-page BROWSER PROBE (Chromium via
// Playwright).
//
// WHAT IT PROVES, against the REAL generated island bytes (frontend/dist):
//   1. THE GEAR: the toolbar's settings button exists in the account zone
//      (after the theme toggle, BEFORE Sign out — the row: Sprints | Labels |
//      Sync | Refresh | Update | theme | ⚙ | Log out), a ghost icon button
//      with the pin's own nav.settings aria, twin-sized with its neighbors.
//   2b. THE DEFENSIVE GEAR ARM (M31/S3 item 11): a sabotaged, throwing
//      paint (gear.setAttribute) never blocks the sheet — openSheet's
//      wrapped chain keeps dlg.showModal() running (the owner's real-PC
//      "does nothing" report's unconditional answer).
//   2. THE SHEET: the gear opens ONE wide native dialog carrying the owner's
//      FOUR sections in order (1. Sync 2. Update app 3. Login/logout
//      4. Appearance), the AppInfo version line (Hibana 0.1.16 · island
//      e6661c8 (v0.4.1.35)), and the AuthState account line
//      (ali · aliassadi@live.com).
//   3. THE MANUAL CHECK verdicts: before any check the status line claims
//      NOTHING (an unchecked app is not "latest"); none → "You're on the
//      latest version."; available → the version line + the Update-now
//      reveal; busy + unreachable → their own honest lines.
//   4. THE DELEGATION: Sync now / Update now / Sign out close the sheet
//      FIRST, then open the PROVEN modals (#db-sync-dialog /
//      #db-update-dialog / #db-logout-dialog) through the toolbar buttons'
//      own handlers — the modals never stack, zero new flows.
//   5. THE THEME SEGMENT: active from the served data-desktop-theme; a pick
//      rides SetTheme with the tray's full 3-state vocabulary and flips the
//      live look; the hibana:theme event keeps the segments in sync.
//   6. THE LANGUAGE SEGMENT (the round's one new capability; M5/G4 made it
//      local-first): the active state from the served data-desktop-lang; an
//      OFFLINE flip resolves {ok:true, applied:'local', pending:true} → the
//      control MOVES + the chrome flips LIVE + the ~700ms reload → the
//      re-booted document serves the new language at the FIRST frame (the
//      pending override feeds the serve-time stamp) + the STANDING will-sync
//      note paints at sheet open (the LanguagePending read) and clears LIVE
//      on the flush's hibana:lang {synced:true} emit; the session-expired
//      variant still refuses honestly (the control stays put, its own line);
//      the ONLINE flip rides the live path ({applied:'live'}) in BOTH
//      directions with the same first-frame serve-time stamp.
//   7. THE EVENT SYNC: hibana:lang moves the segmented control without a
//      reload (the tray/sheet agreement); hibana:update-available repaints
//      the status line live.
//   8. THE GITHUB-ACCESS ROW (v0.1.18 — the owner ask: "hibana desktop
//      might be a private repo so in setting, add a github credentials so it
//      can connect to the private repo"): a PASSWORD field + Save/Remove over
//      SetGithubToken/GithubTokenState — the no-token honesty line, the
//      saved+verified round (field CLEARED, the ghp_…stuv hint, Remove
//      revealed, and THE CONNECT-NOW RE-CHECK firing through the manual
//      check's own handler), the 401 rejection (nothing saved), Remove (the
//      anonymous-again line), and the malformed-shape rejection line. Since
//      v0.1.19 the row also carries the TEST button (the owner ask: "Yes add
//      a test connection") over TestGithubConnection: the anonymous verdict
//      ("" crossed the bridge, the public-repo line), the typed candidate
//      (accepted line + the field KEEPS its value — only Save clears), the
//      401 typed line, the ANONYMOUS 404 private-repo signal, the saved-token
//      verdict, and the malformed-shape rejection — with NOTHING ever written
//      and NO re-check fired.
//   9. THE FA/RTL DARK MIRROR: the FA boot paints the sheet in Persian
//      (تنظیمات title via the pin's own key, the FA STR pairs), RTL-mirrored,
//      in the dark look; the FA test-connection verdict paints its FA twin.
//   9t. WEB-14 — THE TYPING-SOUND TWIN ROW: the three-state segment + the
//      Play-a-sample button, proven end to end on the real island bytes — the
//      default darkness (no key, no module), the In-notes turn-on writing the
//      SAME 'hibana-typing-sound' key the web writes + loading the module
//      through app.js's lazy ensure() WITHOUT a reload, the four distinct
//      /audio/ MP3 wire hits (the D-W14-2 distinct-file contract), the sample
//      script (click → space → enter), the engine's pure key/scope laws (incl.
//      the password NEVER), a real keypress sounding under Everywhere, and
//      the Off pick SILENCING the loaded module on the very next keystroke
//      (the per-keydown pref read). The FA mirror asserts the pin's own
//      صدای تایپ family.
//   10. REDUCED MOTION: the segment tween stills.
//
// The mock bridge sits at the SAME boundary the Wails runtime occupies in
// production (window.go/window.runtime — byte-for-byte the same positions);
// the SetLanguage / CheckForUpdates mocks route through the probe's HTTP
// endpoints so every outcome is drivable deterministically.
//
// USAGE (playwright + browsers ship in hibana-source for its e2e suite):
//   node scripts/probe-settings.mjs --src /home/z/hibana-source \
//        [--dist frontend/dist] [--out /tmp/probe-settings]
// Exit 0 + screenshots on success; exit 1 with the failed assertion otherwise.
// ============================================================================

import { createRequire } from 'node:module'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

function parseArgs(argv) {
  const a = { src: '/home/z/hibana-source', dist: path.join(REPO_ROOT, 'frontend/dist'), out: '/tmp/probe-settings', port: 3139 }
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--src') a.src = argv[++i]
    else if (argv[i] === '--dist') a.dist = path.resolve(argv[++i])
    else if (argv[i] === '--out') a.out = argv[++i]
    else if (argv[i] === '--port') a.port = parseInt(argv[i], 10)
    else { console.error('[probe] unknown arg ' + argv[i]); process.exit(1) }
  }
  return a
}

const args = parseArgs(process.argv.slice(2))

// The island pin + the desktop's own version, read LIVE from the generated
// artifacts — the stub and the expected version line can never go stale on a
// pin move again (the v0.1.21 round's lesson: the hardcoded e6661c8/v0.4.1.35
// pair failed the moment the island moved to 7a3198b/v0.4.1.37).
const WEB_REF = JSON.parse(fs.readFileSync(path.join(args.dist, 'web-ref.json'), 'utf8'))
const DESKTOP_VERSION = JSON.parse(fs.readFileSync(path.join(REPO_ROOT, 'wails.json'), 'utf8')).info.productVersion
const VERSION_LINE = 'Hibana ' + DESKTOP_VERSION + ' · island ' + WEB_REF.ref + ' (v' + WEB_REF.packageVersion + ')'
const VERSION_LINE_FA = 'هیبانا ' + DESKTOP_VERSION + ' · جزیره ' + WEB_REF.ref + ' (v' + WEB_REF.packageVersion + ')'
for (const f of ['index.html', 'js/desktop-settings.js', 'css/desktop-settings.css', 'js/desktop-update.js', 'js/desktop-sync.js', 'js/desktop-logout.js', 'js/desktop-login.js', 'js/i18n-fa.js', 'icon.svg']) {
  if (!fs.existsSync(path.join(args.dist, f))) {
    console.error('[probe] missing ' + f + ' under ' + args.dist + ' — run scripts/sync-island.mjs first.')
    process.exit(1)
  }
}

// ---------------------------------------------------------------------------
// The probe state. The "running app" the mock reports: 0.1.16 over the
// e6661c8 island, the test account ali · aliassadi@live.com. langOutcome /
// checkOutcome drive the mocked bindings; langCalls / checkCalls / syncClicks
// capture what crossed the bridge.
// ---------------------------------------------------------------------------
const P1 = '11111111-1111-4111-8111-111111111111'
const AVAILABLE = {
  available: true,
  current: '0.1.16',
  latest: '0.1.17',
  kind: 'portable',
  size: 7560711,
  notes: 'Desktop 0.1.17 — auto-release: every update to main ships a release.',
  url: 'https://github.com/assadigit/hibana-desktop/releases/latest',
}
const probe = {
  authed: true,
  lang: 'en',
  theme: null, // null → the serve stamps 'system' (no data-theme)
  projects: [{ id: P1, title: 'Hibana Web', status: 'planning', type: 'personal' }],
  tasks: [
    { id: 't1', project_id: P1, title: 'Keep the fire alive', status: 'idea', priority: 'high', category_id: null, sprint_id: null, sort_order: 0, created_at: '2026-01-01T00:00:00.000Z', done_at: null, start_at: null, end_at: null, search_tags: '', updated_at: '2026-01-02T00:00:00.000Z', tags: [], shot_count: 0 },
  ],
  // S267 M3 — the invite-block mock state: the generate endpoint always answers
  // a code; the email endpoint's outcome flips per leg (the ok round + the honest
  // Resend-unconfigured 503 the real endpoint answers when the key is missing).
  inviteEmail: { mode: 'ok' },
  inviteGenerateCalls: 0,
  inviteEmailCalls: [],
  langOutcome: { ok: true, lang: 'fa' },
  langCalls: [],
  // M5 — the LanguagePending twin (the ui.language_pending row's mock): null
  // = no owed write; 'en'|'fa' = the standing will-sync note.
  langPending: null,
  checkOutcome: { available: false, current: '0.1.16', latest: '0.1.16' },
  checkCalls: 0,
  // v0.1.18 — the GitHub-access row's mock state: the stored-token truth
  // GithubTokenState reports, the verdict SetGithubToken resolves, and the
  // calls that crossed the bridge (the LAST one may be "" — the clear).
  token: { set: false, hint: 'ghp_…stuv' },
  tokenOutcome: { ok: true, saved: true, verified: true },
  tokenCalls: [],
  // v0.1.19 — the test-connection round's mock state: the verdict
  // TestGithubConnection resolves + the candidates that crossed the bridge
  // ("" = the stored-or-anonymous round Go-side decides).
  testOutcome: { ok: true, code: 'verified', using: 'anonymous' },
  testCalls: [],
  // M4 (offline-1to1 Phase 1, D-02) — the cadence row's mock state: the
  // persisted minutes the SyncCadence read answers, and the outcome shape
  // SetSyncCadence resolves (the Go binding's {ok, minutes, message}).
  cadence: 5,

  // S28 — the Hotkeys section's mock state: the HotkeysState truth the
  // sheet paints ({registered, quickCapture, stickyNote, messages}), the
  // verdict SetHotkey/ResetHotkey resolve (ok | conflict | invalid |
  // not_wired), the calls that crossed the bridge, and the Test calls.
  hotkeys: { registered: true, quickCapture: 'Ctrl+Alt+H', stickyNote: 'Ctrl+Alt+N', messages: [] },
  hotkeyOutcome: { ok: true, combo: 'Ctrl+Alt+J' },
  hotkeyCalls: [],
  hotkeyTests: [],
}
const MOCK_IPC_JS = 'window.WailsInvoke = function (m) { /* probe: no Go backend on the other side */ }\n'
// The runtime mock is built PER REQUEST from the live probe state (the v0.1.9
// lesson: a module-level constant froze the EN state into the FA pass).
const mockRuntimeJs = () => [
  'window.go = { desktop: { API: {',
  "  Login: function (login, password) { return Promise.resolve({ ok: true, user: { email: login } }) },",
  '  Logout: function () { return Promise.resolve({ ok: true }) },',
  "  AuthState: function () { return Promise.resolve({ authenticated: window.__probe.authed, user: window.__probe.authed ? { username: 'ali', email: 'aliassadi@live.com', language_pref: window.__probe.lang, calendar_pref: 'gregorian' } : null }) },",
  '  AppInfo: function () { return Promise.resolve({ version: ' + JSON.stringify(DESKTOP_VERSION) + ', webRef: ' + JSON.stringify(WEB_REF.ref) + ' }) },',
  '  SetTheme: function (pref) { window.__probeThemeCalls.push(pref); return Promise.resolve({ ok: true, pref: pref }) },',
  '  SetLanguage: function (lang) { return window.__probeSetLanguage(lang) },',
  // M5 — the standing will-sync note's read (the meta row's own truth).
  '  LanguagePending: function () { return fetch("/__probe/lang-pending").then(function (r) { return r.json() }) },',
  '  SetGithubToken: function (tok) { return window.__probeSetToken(tok) },',
  '  TestGithubConnection: function (tok) { return window.__probeTestConnection(tok) },',
  '  GithubTokenState: function () { return fetch("/__probe/tokenstate").then(function (r) { return r.json() }) },',
  // S28 — the Hotkeys section's bindings: the sheet's four rounds against
  // the mock state (the same boundary the Wails runtime occupies).
  '  HotkeysState: function () { return fetch("/__probe/hotkeys-state").then(function (r) { return r.json() }) },',
  '  SetHotkey: function (action, combo) { return fetch("/__probe/sethotkey", { method: "POST", body: JSON.stringify({ action: action, combo: combo }) }).then(function (r) { return r.json() }) },',
  '  ResetHotkey: function (action) { return fetch("/__probe/resethotkey", { method: "POST", body: JSON.stringify({ action: action }) }).then(function (r) { return r.json() }) },',
  '  TestHotkey: function (action) { return fetch("/__probe/testhotkey", { method: "POST", body: JSON.stringify({ action: action }) }).then(function (r) { return r.json() }) },',
  '  SyncNow: function () { return Promise.resolve({ ok: true, uploaded: 0, pulled: 0, projects: 1, boards: 1, at: new Date().toISOString() }) },',
  // M4/D-02 — the cadence row's bindings (the same boundary the Wails
  // runtime occupies): the read answers the persisted minutes; the write
  // mirrors the Go verdict shapes (the 1-60 gate resolves {ok:false}).
  '  SyncCadence: function () { return fetch("/__probe/cadence-state").then(function (r) { return r.json() }) },',
  '  SetSyncCadence: function (minutes) { return fetch("/__probe/setcadence", { method: "POST", body: JSON.stringify({ minutes: minutes }) }).then(function (r) { return r.json() }) },',
  '  CheckForUpdates: function () { return window.__probeCheck() },',
  '  ApplyUpdate: function () { return Promise.resolve({ ok: false, message: \'probe: apply is not this round\\\'s leg\' }) },',
  '} } }',
  // The Wails EventsOn contract is MULTI-LISTENER (every registered callback
  // fires per emit) — the v0.1.17 settings round co-listens on
  // hibana:update-available / hibana:theme, so the probe registry models
  // the real runtime faithfully (the single-slot registry silently
  // dropped the earlier registrant).
  'window.runtime = { EventsOn: function (name, cb) { (window.__probeEvents = window.__probeEvents || {}); (window.__probeEvents[name] = window.__probeEvents[name] || []).push(cb) } },',
  'window.__probeEmit = function (name, payload) { ((window.__probeEvents || {})[name] || []).forEach(function (cb) { try { cb(payload) } catch (e) {} }) },',
  'window.__probeThemeCalls = [];',
  'window.__probe = ' + JSON.stringify({ authed: probe.authed, lang: probe.lang }) + ';',
].join('\n') + '\n'

// serveDocument mirrors ui.InjectShellState's output byte-for-byte in shape:
// the served <html> carries lang + dir + data-desktop-lang (the settings
// round's serve-time stamping) + the auth + theme attrs.
const serveDocument = (send) => {
  let html = fs.readFileSync(path.join(args.dist, 'index.html'), 'utf8')
  const l = probe.lang === 'fa' ? 'fa' : 'en'
  const theme = probe.theme || 'system'
  const attrs = ' lang="' + l + '" dir="' + (l === 'fa' ? 'rtl' : 'ltr') + '" data-desktop-lang="' + l + '"' +
    ' data-desktop-authed="' + (probe.authed ? 'true' : 'false') + '"' +
    ' data-desktop-theme="' + theme + '"' +
    (theme === 'light' || theme === 'claude-dark' ? ' data-theme="' + theme + '"' : '')
  html = html.replace('<html lang="en">', '<html' + attrs + '>')
  html = html.replace('<head>', '<head>\n<script src="/wails/ipc.js"></script><script src="/wails/runtime.js"></script><script src="/__probe.js"></script>')
  return send(200, 'text/html; charset=utf-8', html)
}

const devboardPayload = (p) => JSON.stringify({
  project: { id: p.id, title: p.title, status: p.status, type: p.type },
  tasks: probe.tasks, categories: [], sprints: [], tags: [], task_tags: [],
})

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://probe.local')
  const p = url.pathname
  const send = (code, type, body) => {
    res.writeHead(code, { 'Content-Type': type, 'Cache-Control': 'no-store' })
    res.end(body)
  }
  if (p === '/wails/ipc.js') return send(200, 'application/javascript', MOCK_IPC_JS)
  if (p === '/wails/runtime.js') return send(200, 'application/javascript', mockRuntimeJs())
  if (p === '/__probe.js') {
    return send(200, 'application/javascript', [
      'window.__probeSetLanguage = function (lang) {',
      '  return fetch("/__probe/setlang", { method: "POST", body: JSON.stringify({ lang: lang }) }).then(function (r) { return r.json() })',
      '}',
      'window.__probeCheck = function () {',
      '  return fetch("/__probe/check", { method: "POST" }).then(function (r) { return r.json() }).then(function (body) {',
      '    if (body && body.reject) return Promise.reject(new Error(body.message || ""))',
      '    return body',
      '  })',
      '}',
      'window.__probeSetToken = function (tok) {',
      '  return fetch("/__probe/settoken", { method: "POST", body: JSON.stringify({ token: tok }) }).then(function (r) { return r.json() }).then(function (body) {',
      '    if (body && body.reject) return Promise.reject(new Error(body.message || ""))',
      '    return body',
      '  })',
      '}',
      'window.__probeTestConnection = function (tok) {',
      '  return fetch("/__probe/testconnection", { method: "POST", body: JSON.stringify({ token: tok }) }).then(function (r) { return r.json() }).then(function (body) {',
      '    if (body && body.reject) return Promise.reject(new Error(body.message || ""))',
      '    return body',
      '  })',
      '}',
    ].join('\n') + '\n')
  }
  if (p === '/__probe/lang-pending') {
    return send(200, 'application/json', JSON.stringify({ pending: !!probe.langPending, lang: probe.langPending || '' }))
  }
  if (p === '/__probe/setlang' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      probe.langCalls.push(String(body.lang || ''))
      // The mock's a.me + M5's override: an OK verdict moves the language
      // the next serve reads (the Go binding's un-stale for the live path;
      // the LanguagePref override for the pending one) — and a PENDING ok
      // mints the owed write while a LIVE ok clears it (the Go binding's
      // live-supersedes law).
      const out = Object.assign({}, probe.langOutcome)
      if (out.ok && (body.lang === 'en' || body.lang === 'fa')) {
        out.lang = body.lang
        probe.lang = body.lang
        if (out.pending) probe.langPending = body.lang
        else probe.langPending = null
      }
      send(200, 'application/json', JSON.stringify(out))
    })
  }
  if (p === '/__probe/check' && req.method === 'POST') {
    probe.checkCalls++
    const out = Object.assign({}, probe.checkOutcome)
    if (out.reject) send(200, 'application/json', JSON.stringify(out))
    else send(200, 'application/json', JSON.stringify(out))
    return
  }
  if (p === '/__probe/cadence-state') {
    return send(200, 'application/json', JSON.stringify({ minutes: probe.cadence }))
  }
  if (p === '/__probe/setcadence' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      const n = Math.trunc(Number(body.minutes))
      if (!Number.isFinite(n) || n < 1 || n > 60) {
        return send(200, 'application/json', JSON.stringify({ ok: false, message: 'Enter a number between 1 and 60.' }))
      }
      probe.cadence = n
      return send(200, 'application/json', JSON.stringify({ ok: true, minutes: n }))
    })
  }
  if (p === '/__probe/tokenstate') {
    return send(200, 'application/json', JSON.stringify(probe.token.set ? { set: true, hint: probe.token.hint } : { set: false }))
  }
  if (p === '/__probe/settoken' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      probe.tokenCalls.push(String(body.token == null ? '' : body.token))
      const out = Object.assign({}, probe.tokenOutcome)
      // The mock's stored state moves exactly the way the Go binding's file
      // write does: a saved round stores the hint, a cleared round empties it.
      if (out.ok && out.saved) probe.token = { set: true, hint: 'ghp_…stuv' }
      if (out.ok && out.cleared) probe.token = { set: false, hint: '' }
      send(200, 'application/json', JSON.stringify(out))
    })
  }
  if (p === '/__probe/testconnection' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      probe.testCalls.push(String(body.token == null ? '' : body.token))
      // A pure READ: the verdict resolves and the stored state never moves.
      send(200, 'application/json', JSON.stringify(Object.assign({}, probe.testOutcome)))
    })
  }
  // S28 — the Hotkeys section's endpoints: the state read + the edit/reset/
  // test rounds. The state's combos move EXACTLY the way the Go binding's
  // Manager does: a successful Set rebinds, a failure leaves the old combo.
  if (p === '/__probe/hotkeys-state') {
    return send(200, 'application/json', JSON.stringify(probe.hotkeys))
  }
  if (p === '/__probe/sethotkey' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      const action = String(body.action || '')
      const combo = String(body.combo || '')
      probe.hotkeyCalls.push({ action, combo })
      const out = Object.assign({}, probe.hotkeyOutcome)
      // The mock's Manager: on ok the combo moves; on failure the state
      // keeps the OLD combo and the resolve's combo field answers it.
      if (out.ok && (action === 'quick_capture' || action === 'sticky_note')) {
        if (action === 'quick_capture') probe.hotkeys.quickCapture = combo
        else probe.hotkeys.stickyNote = combo
        out.combo = combo
      } else if (!out.ok) {
        out.combo = action === 'quick_capture' ? probe.hotkeys.quickCapture : probe.hotkeys.stickyNote
      }
      send(200, 'application/json', JSON.stringify(out))
    })
  }
  if (p === '/__probe/resethotkey' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      const action = String(body.action || '')
      probe.hotkeyCalls.push({ action, combo: '' })
      const out = Object.assign({}, probe.hotkeyOutcome)
      if (out.ok) {
        if (action === 'quick_capture') probe.hotkeys.quickCapture = 'Ctrl+Alt+H'
        else if (action === 'sticky_note') probe.hotkeys.stickyNote = 'Ctrl+Alt+N'
        out.combo = action === 'quick_capture' ? 'Ctrl+Alt+H' : action === 'sticky_note' ? 'Ctrl+Alt+N' : out.combo
      } else {
        out.combo = action === 'quick_capture' ? probe.hotkeys.quickCapture : probe.hotkeys.stickyNote
      }
      send(200, 'application/json', JSON.stringify(out))
    })
  }
  if (p === '/__probe/testhotkey' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      const body = JSON.parse(raw || '{}')
      probe.hotkeyTests.push(String(body.action || ''))
      send(200, 'application/json', JSON.stringify({ ok: true }))
    })
  }
  // S17b — THE HTTP TRANSPORT: the island's hibanaFetch rides a REAL same-origin
  // fetch (the router's surface), so the probe server answers /api/* DIRECTLY with
  // the same mock JSON the old /__probe/request envelope carried — status codes as
  // REAL HTTP statuses now (the arms reconstruct the path+query string the old
  // bridge handed over verbatim). The bridge's Request mock binding is RETIRED: a
  // stale in-process dispatch would fail loudly, exactly like the seam's own
  // retirement contract.
  if (p.startsWith('/api/')) {
    const rp = p + (url.search || '')
    const rm = req.method
    let raw = ''
    req.on('data', (c) => (raw += c))
    return req.on('end', () => {
      if (!probe.authed) return send(401, 'application/json', '{"error":"unauthorized"}')
      if (rp === '/api/projects?sort=recent') {
        return send(200, 'application/json', JSON.stringify({ projects: probe.projects }))
      }
      const m = /^\/api\/projects\/([^/]+)\/devboard(\?lean=1)?$/.exec(rp)
      if (m) {
        const found = probe.projects.find((x) => x.id === m[1])
        if (!found) return send(404, 'application/json', '{"error":"not_found"}')
        return send(200, 'application/json', devboardPayload(found))
      }
      // S267 M3 — the invite endpoints (the settings sheet's invite block rides
      // hibanaFetch through the same same-origin surface the router occupies).
      if (rp === '/api/auth/invites' && rm === 'POST') {
        probe.inviteGenerateCalls++
        return send(201, 'application/json', JSON.stringify({ ok: true, code: 'probeinvite01' }))
      }
      if (rp === '/api/auth/invites/email' && rm === 'POST') {
        let email = ''
        try { email = (JSON.parse(raw || '{}') || {}).email || '' } catch { email = '' }
        probe.inviteEmailCalls.push(email)
        if (probe.inviteEmail.mode === 'unconfigured') {
          return send(503, 'application/json', JSON.stringify({ error: 'email_not_configured', detail: 'Resend key or assets binding missing — set RESEND_KEY as a Worker secret' }))
        }
        return send(201, 'application/json', JSON.stringify({ ok: true, sent_to: email, code: 'probeinvite02' }))
      }
      send(200, 'application/json', '{}')
    })
  }
  if (p === '/' || p === '/kanban' || p === '/kanban.html' || p === '/board.html') return serveDocument(send)
  const file = path.join(args.dist, path.normalize(p).replace(/^([/\\])+/, ''))
  if (fs.existsSync(file) && fs.statSync(file).isFile()) {
    const types = { '.css': 'text/css', '.js': 'application/javascript', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json', '.mp3': 'audio/mpeg' }
    return send(200, types[path.extname(file)] || 'application/octet-stream', fs.readFileSync(file))
  }
  send(404, 'text/plain', 'not found')
})

// ---------------------------------------------------------------------------
async function main() {
  const require2 = createRequire(path.join(args.src, 'package.json'))
  const { chromium } = require2('playwright')
  fs.mkdirSync(args.out, { recursive: true })

  await new Promise((r) => server.listen(args.port, '127.0.0.1', r))
  const base = 'http://127.0.0.1:' + args.port
  const browser = await chromium.launch()
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  const pageErrors = []
  page.on('pageerror', (e) => pageErrors.push(String(e)))
  const failures = []
  const checks = []
  const check = (name, cond, extra) => {
    console.log((cond ? '  PASS ' : '  FAIL ') + name + (extra ? ' — ' + extra : ''))
    if (!cond) failures.push(name)
    checks.push({ name, ok: !!cond, detail: extra === undefined ? '' : String(extra) })
  }
  const emit = (name, payload) => page.evaluate(([n, x]) => {
    window.__probeEmit(n, x)
  }, [name, payload])

  try {
    // ---- 1. the stored-session EN boot: the gear exists in the account zone ----
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForSelector('#login-gate', { state: 'hidden', timeout: 5000 })
    check('the stored-session boot hides the gate at first paint', true)
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    check('the board boots with its task card', true)

    const row = await page.evaluate(() => {
      const ids = ['db-sprint-link', 'db-labels-btn', 'db-sync-button', 'db-refresh-button', 'db-update-button', 'db-theme-toggle', 'db-settings-button', 'db-logout-button']
      const out = {}
      for (const id of ids) {
        const el = document.getElementById(id)
        if (!el) { out[id] = null; continue }
        const r = el.getBoundingClientRect()
        out[id] = { x: Math.round(r.x * 10) / 10, h: Math.round(r.height * 10) / 10, visible: r.width > 0 && r.height > 0, hidden: el.hidden, aria: el.getAttribute('aria-label') || '', cls: el.className }
      }
      // The Update pill is HIDDEN at boot (no update = no button, the honest
      // default — the probe-update round's own law), so the row ORDER is read
      // from the DOM chain (compareDocumentPosition), not from geometry.
      const domOrder = {}
      const els = ids.map((id) => document.getElementById(id))
      els.forEach((a, i) => {
        domOrder[ids[i]] = els.filter((b) => b && a && b.compareDocumentPosition(a) & Node.DOCUMENT_POSITION_FOLLOWING).length
      })
      return { els: out, domOrder }
    })
    for (const id of Object.keys(row.els)) {
      if (id === 'db-update-button') continue // covered below (the hidden default)
      check('the toolbar renders ' + id, row.els[id] !== null && row.els[id].visible)
    }
    check('the Update pill EXISTS but stays HIDDEN at boot (no update = no button, the honest default)', row.els['db-update-button'] && row.els['db-update-button'].hidden)
    const ord = row.domOrder
    check('the row order is Sprints | Labels | Sync | Refresh | Update | theme | ⚙ Settings | Log out (the account zone)',
      ord['db-sprint-link'] < ord['db-labels-btn'] && ord['db-labels-btn'] < ord['db-sync-button'] && ord['db-sync-button'] < ord['db-refresh-button'] &&
      ord['db-refresh-button'] < ord['db-update-button'] && ord['db-update-button'] < ord['db-theme-toggle'] && ord['db-theme-toggle'] < ord['db-settings-button'] && ord['db-settings-button'] < ord['db-logout-button'],
      JSON.stringify(ord))
    const heights = [row.els['db-sprint-link'].h, row.els['db-labels-btn'].h, row.els['db-sync-button'].h, row.els['db-refresh-button'].h, row.els['db-logout-button'].h]
    const spread = Math.max(...heights) - Math.min(...heights)
    check('the labeled pills stay twin-sized (heights spread ' + spread.toFixed(1) + 'px)', spread < 1.5)
    const gearSpread = Math.abs(row.els['db-settings-button'].h - row.els['db-theme-toggle'].h)
    check('the gear is twin-sized with the theme toggle (the icon-only grammar)', gearSpread < 1.5, 'gear ' + row.els['db-settings-button'].h + 'px vs toggle ' + row.els['db-theme-toggle'].h + 'px')
    check('the gear is the ghost grammar (Settings is chrome, not a CTA)', /(^|\s)ghost(\s|$)/.test(row.els['db-settings-button'].cls), JSON.stringify(row.els['db-settings-button'].cls))
    check('the gear aria reads the pin\'s own nav.settings key', row.els['db-settings-button'].aria === 'Settings', JSON.stringify(row.els['db-settings-button'].aria))
    check('the serve stamped data-desktop-lang="en" (the serve-time stamping)', await page.evaluate(() => document.documentElement.getAttribute('data-desktop-lang') === 'en'))

    await page.screenshot({ path: path.join(args.out, 'settings-row.png') })

    // ---- 2. the gear opens the sheet: the owner's four sections in order ----
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    check('the gear opens ONE native dialog (#db-settings-dialog)', true)

    const sheet = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      const heads = ['db-settings-sync-heading', 'db-settings-update-heading', 'db-settings-account-heading', 'db-settings-appearance-heading'].map((id) => (g(id) || {}).textContent || '')
      return {
        title: (g('db-settings-title') || {}).textContent || '',
        heads,
        // S233: the sheet's top-right close — the ✕ rides the title row's inline
        // end (the Done button's twin). The probe pins it: present, aria'd, and
        // it actually CLOSES the sheet.
        xPresent: !!g('db-settings-x'),
        xAria: (g('db-settings-x') || {}).getAttribute('aria-label') || '',
        xInTitleRow: !!(g('db-settings-x') || {}).closest('.row.spread') && !!(g('db-settings-x') || {}).closest('.row.spread').querySelector('#db-settings-title'),
        version: (g('db-settings-version') || {}).textContent || '',
        status: (g('db-settings-update-status') || {}).textContent || '',
        account: (g('db-settings-account') || {}).textContent || '',
        updateNowHidden: (g('db-settings-update-now') || {}).hidden,
        langEnPressed: (g('db-settings-lang-en') || {}).getAttribute('aria-pressed'),
        langFaPressed: (g('db-settings-lang-fa') || {}).getAttribute('aria-pressed'),
        themeLightPressed: (g('db-settings-theme-light') || {}).getAttribute('aria-pressed'),
        themeDarkPressed: (g('db-settings-theme-claude-dark') || {}).getAttribute('aria-pressed'),
        themeSystemPressed: (g('db-settings-theme-system') || {}).getAttribute('aria-pressed'),
        wide: !!(document.querySelector('#db-settings-dialog.dialog-wide')),
        modalClass: ((document.querySelector('.db-settings-modal') || {}).className || ''),
      }
    })
    check('the sheet title rides the pin\'s own nav.settings key', sheet.title === 'Settings', JSON.stringify(sheet.title))
    // S233: the owner's ask — every modal carries a close on its top right.
    check('the sheet carries the S233 top-right ✕ (the Done twin)', sheet.xPresent, 'the #db-settings-x button is missing')
    check('the ✕ aria rides the pin\'s own common.close key', sheet.xAria === 'Close', JSON.stringify(sheet.xAria))
    check('the ✕ sits in the title row (the row-spread grammar)', sheet.xInTitleRow)
    await page.click('#db-settings-x')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === false, null, { timeout: 5000 })
    check('the ✕ CLOSES the sheet (re-openable via the gear)', true)
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    check('the owner\'s four sections render IN ORDER (1. Sync 2. Update app 3. Account 4. Appearance)',
      sheet.heads[0] === 'Sync' && sheet.heads[1] === 'Update app' && sheet.heads[2] === 'Account' && sheet.heads[3] === 'Appearance',
      JSON.stringify(sheet.heads))
    check('the sheet is the wide-dialog grammar', sheet.wide && /modal/.test(sheet.modalClass))
    check('the version line names the app + the island pin (AppInfo + the baked package version)',
      sheet.version === VERSION_LINE, JSON.stringify(sheet.version))
    check('the account line names the signed-in identity (AuthState)', sheet.account === 'ali · aliassadi@live.com', JSON.stringify(sheet.account))
    check('before any check the status line claims NOTHING (an unchecked app is not "latest")', sheet.status === '', JSON.stringify(sheet.status))
    check('Update now is hidden before an available verdict', sheet.updateNowHidden === true)
    check('the language segment carries the served active state (en)', sheet.langEnPressed === 'true' && sheet.langFaPressed === 'false')
    check('the theme segment carries the served active state (system)', sheet.themeSystemPressed === 'true' && sheet.themeLightPressed === 'false' && sheet.themeDarkPressed === 'false')

    // ---- 2a. M4 (offline-1to1 Phase 1, D-02) — THE CADENCE ROW: the input
    //      seeds from the persisted minutes, the body copy carries the live
    //      number, a good change saves + paints the verdict line, and a
    //      refused value never sticks (the input restores the persisted
    //      truth — never a silent accept). ----
    const cadRead = await page.evaluate(() => window.go.desktop.API.SyncCadence())
    check('the cadence read answers the persisted default (5)', cadRead && cadRead.minutes === 5, JSON.stringify(cadRead))
    const cadRow = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      const input = g('db-settings-cadence-input')
      const labelEl = g('db-settings-cadence-label')
      return {
        label: (labelEl || {}).textContent || '',
        value: (input || {}).value,
        min: (input || {}).min,
        max: (input || {}).max,
        type: (input || {}).type,
        unit: (g('db-settings-cadence-unit') || {}).textContent || '',
        body: (g('db-settings-sync-body') || {}).textContent || '',
        inSyncSection: !!(labelEl && labelEl.closest('.db-settings-section') && labelEl.closest('.db-settings-section').querySelector('#db-settings-sync-heading')),
        status: (g('db-settings-cadence-status') || {}).textContent || '',
        errHidden: (g('db-settings-cadence-error') || {}).hidden,
      }
    })
    check('the cadence row renders INSIDE the Sync section (label + input + unit)', cadRow.inSyncSection && cadRow.label === 'Auto-sync every' && cadRow.unit === 'minutes', JSON.stringify(cadRow))
    check('the input is a 1-60 number seeded with the persisted 5', cadRow.type === 'number' && cadRow.min === '1' && cadRow.max === '60' && cadRow.value === '5', JSON.stringify(cadRow))
    check('the Sync body copy carries the live minutes ("every 5 minutes")', /every 5 minutes/.test(cadRow.body), JSON.stringify(cadRow.body))
    // A good change: 15 → the save verdict + the body repaint.
    await page.fill('#db-settings-cadence-input', '15')
    await page.evaluate(() => { document.getElementById('db-settings-cadence-input').dispatchEvent(new Event('change')) })
    await page.waitForFunction(() => /boards sync every 15 minute/.test((document.getElementById('db-settings-cadence-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('a good change saves (the verdict line: "Saved — boards sync every 15 minute(s)")', true)
    await page.waitForFunction(() => /every 15 minutes/.test((document.getElementById('db-settings-sync-body') || {}).textContent || ''), null, { timeout: 5000 })
    check('the body copy repaints with the new cadence', true)
    // A refused value: 0 → the local 1-60 gate, the error line, the restore.
    await page.fill('#db-settings-cadence-input', '0')
    await page.evaluate(() => { document.getElementById('db-settings-cadence-input').dispatchEvent(new Event('change')) })
    await page.waitForFunction(() => !((document.getElementById('db-settings-cadence-error') || {}).hidden), null, { timeout: 5000 })
    const cadRefused = await page.evaluate(() => ({
      err: (document.getElementById('db-settings-cadence-error') || {}).textContent || '',
      value: (document.getElementById('db-settings-cadence-input') || {}).value,
    }))
    check('a refused value shows the 1-60 error line', /between 1 and 60/.test(cadRefused.err), JSON.stringify(cadRefused))
    check('the refused value never sticks (the input restores the persisted 15)', cadRefused.value === '15', JSON.stringify(cadRefused))
    const cadRead2 = await page.evaluate(() => window.go.desktop.API.SyncCadence())
    check('the persisted truth answers 15 (one row, one ticker, one truth)', cadRead2 && cadRead2.minutes === 15, JSON.stringify(cadRead2))

    await page.screenshot({ path: path.join(args.out, 'settings-sheet.png') })

    // ---- 2b. S267 M3 — the INVITE block (the web parity in the Account
    //      section): the labels ride the PIN'S OWN dictionaries + the ONE
    //      patched key (settings.copyCode); the flows ride the mock bridge
    //      at the exact Wails boundary. ----
    const inviteBlock = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      return {
        heading: (g('db-settings-invite-heading') || {}).textContent || '',
        sendLabel: (g('db-settings-invite-send') || {}).textContent || '',
        generateLabel: (g('db-settings-invite-generate') || {}).textContent || '',
        copyLabel: (g('db-settings-invite-copy') || {}).textContent || '',
        codeRowHidden: (g('db-settings-invite-code-row') || {}).hidden,
        emailPresent: !!g('db-settings-invite-email'),
        inAccountSection: !!(g('db-settings-invite-heading') || {}).closest('.db-settings-section') && !!(g('db-settings-invite-heading') || {}).closest('.db-settings-section').querySelector('#db-settings-account-heading'),
        beforeSignout: false,
      }
    })
    // the block sits INSIDE the Account section (after the identity line, before Sign out)
    {
      const order = await page.evaluate(() => {
        const sec = document.querySelector('#db-settings-account-heading').closest('.db-settings-section')
        const kids = Array.from(sec.querySelectorAll('.db-settings-invite, .db-settings-actions'))
        return kids.length === 2 && kids[0].classList.contains('db-settings-invite') && kids[1].classList.contains('db-settings-actions')
      })
      inviteBlock.beforeSignout = order
    }
    check('the invite block renders INSIDE the Account section, before Sign out', inviteBlock.inAccountSection && inviteBlock.beforeSignout)
    check('the invite labels ride the pin\'s own dictionary keys (Invites / Send invite / Generate invite code)',
      inviteBlock.heading === 'Invites' && inviteBlock.sendLabel === 'Send invite' && inviteBlock.generateLabel === 'Generate invite code',
      JSON.stringify({ heading: inviteBlock.heading, send: inviteBlock.sendLabel, generate: inviteBlock.generateLabel }))
    check('the copy button rides the PATCHED dictionary key (settings.copyCode — Copy code)', inviteBlock.copyLabel === 'Copy code', JSON.stringify(inviteBlock.copyLabel))
    check('the generated-code row starts HIDDEN (nothing until a code exists)', inviteBlock.codeRowHidden === true)
    check('the email input is present', inviteBlock.emailPresent)

    // 2b-1. the empty-email guard paints the dictionary's own line
    await page.click('#db-settings-invite-send')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-invite-error')
      return e && !e.hidden && /Enter an email first/.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the empty-email guard paints settings.inviteEmailRequired (the pin\'s own key)', true)

    // 2b-2. the generate round: the bridge answers a code → the <code> chip +
    //       the copy button reveal + the status line
    await page.click('#db-settings-invite-generate')
    await page.waitForFunction(() => {
      const row = document.getElementById('db-settings-invite-code-row')
      const code = document.getElementById('db-settings-invite-code')
      return row && !row.hidden && code && code.textContent === 'probeinvite01'
    }, null, { timeout: 5000 })
    check('Generate invite code → the mock bridge answers a code + the <code> chip reveals', true)
    check('the mocked POST /api/auth/invites crossed the bridge once', probe.inviteGenerateCalls === 1, 'calls=' + probe.inviteGenerateCalls)
    // the copy round: the status line paints the copied line (the WebView
    // clipboard path is exercised; the probe asserts the paint, not the OS)
    await page.click('#db-settings-invite-copy')
    await page.waitForFunction(() => /Copied invite code/.test((document.getElementById('db-settings-invite-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the copy button paints the inviteCopied status (the pin\'s own key)', true)

    // 2b-3. the email round: the ok path paints the sent-to line
    await page.fill('#db-settings-invite-email', 'friend@example.com')
    await page.click('#db-settings-invite-send')
    await page.waitForFunction(() => {
      const s = document.getElementById('db-settings-invite-status')
      const e = document.getElementById('db-settings-invite-error')
      return s && !s.hidden && /Invitation sent to friend@example.com/.test(s.textContent) && (!e || e.hidden)
    }, null, { timeout: 5000 })
    check('Send invite → the mock\'s {ok:true} paints "Invitation sent to friend@example.com"', true)
    check('the email crossed the bridge with the typed address', probe.inviteEmailCalls.length === 1 && probe.inviteEmailCalls[0] === 'friend@example.com', JSON.stringify(probe.inviteEmailCalls))
    check('the email field CLEARS after the send', (await page.inputValue('#db-settings-invite-email')) === '')

    // 2b-4. the email ERROR path: the honest 503 (the Resend-unconfigured shape)
    //       paints the endpoint's own detail — never a silent nothing
    probe.inviteEmail = { mode: 'unconfigured' }
    await page.fill('#db-settings-invite-email', 'friend@example.com')
    await page.click('#db-settings-invite-send')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-invite-error')
      return e && !e.hidden && /Resend key or assets binding missing/.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the 503 error path paints the endpoint\'s own honest detail (body.detail)', true)
    probe.inviteEmail = { mode: 'ok' }
    await page.screenshot({ path: path.join(args.out, 'settings-invite.png') })

    // ---- 3. the manual Check-for-updates verdicts ----
    // 3a. none → "You're on the latest version."
    await page.click('#db-settings-check')
    await page.waitForFunction(() => /latest version/i.test((document.getElementById('db-settings-update-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the none verdict paints "You\'re on the latest version."', true)
    check('the mocked CheckForUpdates binding was exercised', probe.checkCalls === 1, 'calls=' + probe.checkCalls)

    // 3b. available → the version line + the Update-now reveal
    probe.checkOutcome = AVAILABLE
    await page.click('#db-settings-check')
    await page.waitForFunction(() => {
      const s = document.getElementById('db-settings-update-status')
      const u = document.getElementById('db-settings-update-now')
      return s && /0\.1\.17/.test(s.textContent) && u && !u.hidden
    }, null, { timeout: 5000 })
    const avail = await page.evaluate(() => ({
      status: (document.getElementById('db-settings-update-status') || {}).textContent || '',
      go: (document.getElementById('db-settings-update-now') || {}).textContent || '',
    }))
    check('the available verdict paints the version line + the honest size', avail.status === 'Hibana 0.1.16 → 0.1.17 is available (7.2 MB).', JSON.stringify(avail.status))
    check('the revealed Update now is LABELED', /Update now/.test(avail.go), JSON.stringify(avail.go))

    await page.screenshot({ path: path.join(args.out, 'settings-available.png') })

    // 3c. busy → the honest busy line (a refused check is not a dead network)
    probe.checkOutcome = { reject: true, message: 'bridge: update: a check or update is already running' }
    await page.click('#db-settings-check')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-update-error')
      return e && !e.hidden && /already in progress/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the busy rejection paints its own honest line', true)

    // 3d. unreachable → the can't-reach line
    probe.checkOutcome = { reject: true, message: 'update: github: deadline exceeded' }
    await page.click('#db-settings-check')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-update-error')
      return e && !e.hidden && /Couldn't reach GitHub/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the unreachable rejection paints the can\'t-reach line', true)

    // ---- 4. THE DELEGATION: the sheet closes FIRST, the proven modal opens ----
    // 4a. Sync now → #db-sync-dialog (the round resolves ok with pulled=0 —
    //     the exit button is Done, and closing reloads NOTHING).
    await page.click('#db-settings-sync-now')
    await page.waitForFunction(() => {
      const s = document.getElementById('db-settings-dialog')
      const y = document.getElementById('db-sync-dialog')
      return s && !s.open && y && y.open
    }, null, { timeout: 5000 })
    check('Sync now closes the sheet and opens the PROVEN sync modal', true)
    await page.waitForFunction(() => {
      const d = document.getElementById('db-sync-done')
      return d && !d.hidden
    }, null, { timeout: 5000 })
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await page.click('#db-sync-done')
    await page.waitForFunction(() => (document.getElementById('db-sync-dialog') || {}).open === false, null, { timeout: 5000 })
    await page.waitForTimeout(400)
    check('the delegated sync round (pulled=0) reloads NOTHING (the screen was already the truth)', await page.evaluate(() => !!window.__probeMarker))

    // 4b. Update now → #db-update-dialog (re-earn the verdict first — the
    // busy/unreachable legs cleared it; the settings surface is the manual
    // trigger the owner asked for, so the check runs through the sheet).
    probe.checkOutcome = AVAILABLE
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    await page.click('#db-settings-check')
    await page.waitForFunction(() => {
      const u = document.getElementById('db-settings-update-now')
      return u && !u.hidden
    }, null, { timeout: 5000 })
    await page.click('#db-settings-update-now')
    await page.waitForFunction(() => {
      const s = document.getElementById('db-settings-dialog')
      const u = document.getElementById('db-update-dialog')
      return s && !s.open && u && u.open
    }, null, { timeout: 5000 })
    check('Update now closes the sheet and opens the PROVEN update modal', true)
    await page.click('#db-update-later')
    await page.waitForFunction(() => (document.getElementById('db-update-dialog') || {}).open === false, null, { timeout: 5000 })

    // 4c. Sign out → #db-logout-dialog (the existing confirm)
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    await page.click('#db-settings-signout')
    await page.waitForFunction(() => {
      const s = document.getElementById('db-settings-dialog')
      const l = document.getElementById('db-logout-dialog')
      return s && !s.open && l && l.open
    }, null, { timeout: 5000 })
    check('Sign out closes the sheet and opens the PROVEN logout confirm', true)
    await page.click('#db-logout-cancel')
    await page.waitForFunction(() => (document.getElementById('db-logout-dialog') || {}).open === false, null, { timeout: 5000 })
    check('the delegation exercised ZERO new flows (the modals never stack)', true)

    // ---- 5. the theme segmented control (the tray's full 3-state vocabulary) ----
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    await page.click('#db-settings-theme-claude-dark')
    const darkPick = await page.evaluate(() => ({
      pressed: document.getElementById('db-settings-theme-claude-dark').getAttribute('aria-pressed'),
      lightPressed: document.getElementById('db-settings-theme-light').getAttribute('aria-pressed'),
      served: document.documentElement.getAttribute('data-desktop-theme'),
      look: document.documentElement.getAttribute('data-theme'),
      calls: window.__probeThemeCalls,
    }))
    check('the Dark pick rides SetTheme with the tray vocabulary', darkPick.calls.includes('claude-dark'), JSON.stringify(darkPick.calls))
    check('the segmented active state moves to Dark', darkPick.pressed === 'true' && darkPick.lightPressed === 'false')
    check('the live look flips (data-theme=claude-dark)', darkPick.served === 'claude-dark' && darkPick.look === 'claude-dark', JSON.stringify({ served: darkPick.served, look: darkPick.look }))

    // The tray's hibana:theme event keeps the segments honest (no reload).
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await emit('hibana:theme', { pref: 'light' })
    await page.waitForFunction(() => document.getElementById('db-settings-theme-light').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
    const traySync = await page.evaluate(() => ({
      light: document.getElementById('db-settings-theme-light').getAttribute('aria-pressed'),
      dark: document.getElementById('db-settings-theme-claude-dark').getAttribute('aria-pressed'),
      served: document.documentElement.getAttribute('data-desktop-theme'),
    }))
    check('the tray-driven hibana:theme moves the segment (the tray/sheet agreement)', traySync.light === 'true' && traySync.dark === 'false' && traySync.served === 'light')

    // The update-available relay repaints the status line with the sheet open.
    await emit('hibana:update-available', AVAILABLE)
    await page.waitForFunction(() => /0\.1\.17/.test((document.getElementById('db-settings-update-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the hibana:update-available relay repaints the open sheet\'s status line', true)

    // ---- 5t. WEB-14 — THE TYPING-SOUND TWIN ROW (the mechanical keyboard's
    //           desktop half): the three-state segment + the Play-a-sample
    //           ghost button, the SAME 'hibana-typing-sound' localStorage key
    //           the web settings page writes, the module loading through
    //           app.js's OWN lazy ensure() — the whole round's wire in one
    //           row, proven on the real island bytes. ----
    {
      // The default state: OFF, the sample hidden, the key unstored, the
      // module NOT loaded (the darkness contract — zero bytes until a
      // device opts in; app.js's loader self-called at boot and declined).
      const baseline = await page.evaluate(() => ({
        stored: (() => { try { return localStorage.getItem('hibana-typing-sound') } catch (e) { return 'ERR' } })(),
        module: !!window.hibanaTypingSound,
        ensure: typeof window.hibanaTypingSoundEnsure,
        off: document.getElementById('db-settings-typing-off')?.getAttribute('aria-pressed'),
        notes: document.getElementById('db-settings-typing-notes')?.getAttribute('aria-pressed'),
        everywhere: document.getElementById('db-settings-typing-everywhere')?.getAttribute('aria-pressed'),
        label: (document.getElementById('db-settings-typing-label') || {}).textContent,
        sampleHidden: (document.getElementById('db-settings-typing-test') || {}).hidden,
        hint: (document.getElementById('db-settings-typing-hint') || {}).textContent,
      }))
      check('the typing row renders OFF by default (the darkness contract: no stored key, no loaded module)', baseline.stored === null && !baseline.module && baseline.off === 'true' && baseline.notes === 'false', JSON.stringify({ stored: baseline.stored, module: baseline.module }))
      check('the loader is present but dormant (app.js\u2019s own hibanaTypingSoundEnsure)', baseline.ensure === 'function')
      check('the sample button is HIDDEN while Off (the web row\u2019s own law)', baseline.sampleHidden === true)
      check('the row labels ride the pin\u2019s own dictionary (Typing sounds)', baseline.label === 'Typing sounds' && /Mechanical-keyboard feedback/.test(baseline.hint || ''), JSON.stringify({ label: baseline.label }))

      // The wire check: baseline the /audio/ + typing-sound requests BEFORE
      // the turn-on (the accumulator trap — the count is asserted as the
      // DISTINCT file set, per D-W14-2).
      let audioFiles = []
      const audioReq = (r) => { const u = new URL(r.url()); if (u.pathname.startsWith('/audio/')) audioFiles.push(u.pathname) }
      page.on('request', audioReq)

      // Turn ON "In notes only": the key is written, the segment moves, the
      // sample unhides, and the module LOADS through the lazy ensure() — no
      // reload (the loader injects /js/typing-sound.js?v=2, the mock serves
      // the real dist bytes, the pools preload the four MP3s).
      await page.click('#db-settings-typing-notes')
      await page.waitForFunction(() => !!window.hibanaTypingSound && window.hibanaTypingSound.stats && window.hibanaTypingSound.stats.attached === true, null, { timeout: 8000 })
      const notesOn = await page.evaluate(() => ({
        stored: localStorage.getItem('hibana-typing-sound'),
        notes: document.getElementById('db-settings-typing-notes').getAttribute('aria-pressed'),
        off: document.getElementById('db-settings-typing-off').getAttribute('aria-pressed'),
        sampleHidden: document.getElementById('db-settings-typing-test').hidden,
        scope: window.hibanaTypingSound.stats ? null : null,
      }))
      check('the In-notes pick writes the SAME key the web writes (\u2019notes\u2019)', notesOn.stored === 'notes', JSON.stringify(notesOn.stored))
      check('the segment moves to In-notes-only + the sample button unhides', notesOn.notes === 'true' && notesOn.off === 'false' && notesOn.sampleHidden === false)
      check('the module LOADS through the lazy ensure() without a reload (window.hibanaTypingSound attached)', true)

      // The four MP3s hit the wire — exactly the FOUR distinct files (the
      // pools share the HTTP cache; a browser may issue many request events
      // but the DISTINCT set is the contract).
      await page.waitForFunction(() => window.hibanaTypingSound && window.hibanaTypingSound.stats && window.hibanaTypingSound.stats.loadedFiles === 4, null, { timeout: 8000 })
      const distinct = [...new Set(audioFiles)].sort()
      check('the pools fetch exactly the FOUR distinct MP3s from the island', distinct.join(',') === '/audio/click.mp3,/audio/delete.mp3,/audio/enter.mp3,/audio/space.mp3', distinct.join(','))
      check('all four sounds load their files (no broken fallback)', await page.evaluate(() => window.hibanaTypingSound.stats.broken.length === 0), JSON.stringify(await page.evaluate(() => window.hibanaTypingSound.stats.broken)))
      page.removeListener('request', audioReq)

      // The sample button: click → space → enter at the web row's own
      // spacing (the play() path is never throttled — D-W14-3).
      const playsBefore = await page.evaluate(() => JSON.parse(JSON.stringify(window.hibanaTypingSound.stats.plays)))
      await page.click('#db-settings-typing-test')
      await page.waitForTimeout(450)
      const playsAfter = await page.evaluate(() => JSON.parse(JSON.stringify(window.hibanaTypingSound.stats.plays)))
      check('Play-a-sample plays click \u2192 space \u2192 enter', playsAfter.click > playsBefore.click && playsAfter.space > playsBefore.space && playsAfter.enter > playsBefore.enter, JSON.stringify({ before: playsBefore, after: playsAfter }))

      // The engine's pure laws through the live module (the web engine,
      // byte-identical): the key map + the scope gates.
      const laws = await page.evaluate(() => {
        const M = window.hibanaTypingSound
        const mk = (o) => Object.assign({ ctrlKey: false, metaKey: false, altKey: false, isComposing: false }, o)
        const probe = document.createElement('input')
        probe.type = 'text'
        const pw = document.createElement('input')
        pw.type = 'password'
        const notesBox = document.createElement('div')
        notesBox.id = 'notebook'
        const notesEdit = document.createElement('div')
        notesEdit.setAttribute('data-vault-editor', '')
        notesBox.appendChild(notesEdit)
        const t = document.createElement('textarea')
        notesBox.appendChild(t)
        return {
          enter: M.resolveKey(mk({ key: 'Enter' })),
          del: M.resolveKey(mk({ key: 'Backspace' })),
          space: M.resolveKey(mk({ key: ' ' })),
          click: M.resolveKey(mk({ key: 'a' })),
          chord: M.resolveKey(mk({ key: 'a', ctrlKey: true })),
          ime: M.resolveKey(mk({ key: 'a', isComposing: true })),
          arrow: M.resolveKey(mk({ key: 'ArrowDown' })),
          notesTextarea: M.inScope(t, 'notes'),
          notesChild: M.inScope(notesEdit, 'notes'),
          boardInput: M.inScope(probe, 'notes'),
          everywhereText: M.inScope(probe, 'everywhere'),
          everywherePw: M.inScope(pw, 'everywhere'),
        }
      })
      check('the key rules hold (Enter/Backspace/Space/click map; chords + IME + arrows silent)',
        laws.enter === 'enter' && laws.del === 'delete' && laws.space === 'space' && laws.click === 'click' && laws.chord === null && laws.ime === null && laws.arrow === null,
        JSON.stringify(laws))
      check('the notes scope gates (a textarea inside #notebook yes, a plain board input no)',
        laws.notesTextarea === true && laws.notesChild === true && laws.boardInput === false, JSON.stringify({ notesTextarea: laws.notesTextarea, notesChild: laws.notesChild, boardInput: laws.boardInput }))
      check('the everywhere scope gates (a text input yes, a password NEVER)', laws.everywhereText === true && laws.everywherePw === false)

      // The live keydown wire: with scope Everywhere I type, a real keypress
      // in the sheet\u2019s email field sounds; the Off pick then SILENCES the
      // loaded module on the very next keystroke (the per-keydown key read).
      await page.click('#db-settings-typing-everywhere')
      await page.click('#db-settings-invite-email')
      const s0 = await page.evaluate(() => JSON.parse(JSON.stringify(window.hibanaTypingSound.stats)))
      await page.keyboard.press('a')
      await page.waitForTimeout(120)
      const s1 = await page.evaluate(() => JSON.parse(JSON.stringify(window.hibanaTypingSound.stats)))
      check('a real keypress in an email field sounds under Everywhere I type', s1.plays.click > s0.plays.click, JSON.stringify({ before: s0.plays.click, after: s1.plays.click }))
      await page.click('#db-settings-typing-off')
      await page.keyboard.press('b')
      await page.waitForTimeout(120)
      const s2 = await page.evaluate(() => JSON.parse(JSON.stringify(window.hibanaTypingSound.stats)))
      check('the Off pick silences the LOADED module on the very next keystroke (the per-keydown key read)', s2.silenced > s1.silenced && s2.plays.click === s1.plays.click, JSON.stringify({ silenced: s2.silenced, plays: s2.plays.click }))
      check('the Off pick re-hides the sample button', await page.evaluate(() => document.getElementById('db-settings-typing-test').hidden === true))
      // Leave the row OFF (the probe\u2019s world stays as it found it).
      await page.evaluate(() => { try { localStorage.removeItem('hibana-typing-sound') } catch (e) {} })
    }

    // ---- 5½. THE GITHUB-ACCESS ROW (v0.1.18 — the owner ask: "hibana desktop
    //      might be a private repo so in setting, add a github credentials so
    //      it can connect to the private repo") ----
    // 5½a. the honest default: no token stored → the anonymous line, Remove hidden.
    // THE ASYNC-PAINT WAIT (the FA leg's 5748d6a runner loss taught it): the
    // token status paints from resolveTokenState's fetch — wait for the
    // painted truth before the read (the same law both legs).
    await page.waitForFunction(() => {
      const s = (document.getElementById('db-settings-token-status') || {}).textContent || ''
      return s.length > 0
    }, null, { timeout: 5000 })
    const tokenRow0 = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      const input = g('db-settings-token-input')
      return {
        type: input ? input.getAttribute('type') : null,
        autoComplete: input ? input.getAttribute('autocomplete') : null,
        status: (g('db-settings-token-status') || {}).textContent || '',
        removeHidden: (g('db-settings-token-clear') || {}).hidden,
        label: (g('db-settings-token-label') || {}).textContent || '',
        saveLabel: (g('db-settings-token-save-label') || {}).textContent || '',
        removeLabel: (g('db-settings-token-clear-label') || {}).textContent || '',
        placeholder: input ? input.getAttribute('placeholder') : null,
      }
    })
    check('the GitHub-access field is a PASSWORD input (the token never renders in clear)', tokenRow0.type === 'password', JSON.stringify(tokenRow0.type))
    check('the field opts out of autocomplete', tokenRow0.autoComplete === 'off')
    check('the row is labeled GitHub access + Save/Remove', tokenRow0.label === 'GitHub access' && tokenRow0.saveLabel === 'Save' && tokenRow0.removeLabel === 'Remove', JSON.stringify({ label: tokenRow0.label, save: tokenRow0.saveLabel, remove: tokenRow0.removeLabel }))
    check('no token stored → the anonymous honesty line', tokenRow0.status === 'No token — anonymous GitHub access (fine for public repos).', JSON.stringify(tokenRow0.status))
    check('Remove stays hidden while no token is stored', tokenRow0.removeHidden === true)

    // 5½b. THE SAVED+VERIFIED ROUND: field cleared, the hint line, Remove
    //      revealed, and THE CONNECT-NOW RE-CHECK (the row's whole point).
    const checkCallsBeforeSave = probe.checkCalls
    await page.fill('#db-settings-token-input', 'ghp_0123456789abcdefghijklmnopqrstuv')
    await page.click('#db-settings-token-save')
    await page.waitForFunction(() => /Token saved/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    const tokenRow1 = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      return {
        status: (g('db-settings-token-status') || {}).textContent || '',
        fieldValue: (g('db-settings-token-input') || {}).value || '',
        removeHidden: (g('db-settings-token-clear') || {}).hidden,
        errHidden: (g('db-settings-token-error') || {}).hidden,
      }
    })
    check('the saved round paints the hint line (never the token itself)', tokenRow1.status === 'Token saved (ghp_…stuv) — release checks use it.', JSON.stringify(tokenRow1.status))
    check('the field is CLEARED on the resolve (the value lives Go-side only)', tokenRow1.fieldValue === '')
    check('Remove is revealed once a token is stored', tokenRow1.removeHidden === false)
    check('the saved round stays error-free', tokenRow1.errHidden === true)
    await page.waitForFunction(() => document.getElementById('db-settings-token-save').disabled === false, null, { timeout: 5000 })
    check('a SAVED token immediately re-checks (the connect-now reflex)', probe.checkCalls === checkCallsBeforeSave + 1, 'calls=' + probe.checkCalls + ' (was ' + checkCallsBeforeSave + ')')
    check('the token crossed the bridge exactly once, verbatim', probe.tokenCalls.length === 1 && probe.tokenCalls[0] === 'ghp_0123456789abcdefghijklmnopqrstuv', JSON.stringify(probe.tokenCalls))
    await page.screenshot({ path: path.join(args.out, 'settings-token-saved.png') })

    // 5½c. the 401 rejection: GitHub refused the token — nothing was saved.
    probe.tokenOutcome = { ok: false, code: 'invalid', message: 'GitHub rejected the token — nothing was saved.' }
    await page.fill('#db-settings-token-input', 'ghp_0000000000000000000000000000000000')
    await page.click('#db-settings-token-save')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-token-error')
      return e && !e.hidden && /GitHub rejected the token/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the 401 verdict paints the honest rejected line', true)
    check('the rejected round leaves the stored state untouched (the hint line still paints)', /Token saved/.test(await page.evaluate(() => (document.getElementById('db-settings-token-status') || {}).textContent || '')))
    check('the rejected round does NOT re-check (nothing changed)', probe.checkCalls === checkCallsBeforeSave + 1, 'calls=' + probe.checkCalls)

    // 5½d. the malformed-shape rejection (the binding's rejected promise).
    probe.tokenOutcome = { reject: true, message: 'bridge: github token: malformed value' }
    await page.fill('#db-settings-token-input', 'not a token')
    await page.click('#db-settings-token-save')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-token-error')
      return e && !e.hidden && /does not look like a GitHub token/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the malformed shape paints its own line (the hostile-input law)', true)

    // 5½e. REMOVE: the Go clear contract rides SetGithubToken("").
    probe.tokenOutcome = { ok: true, cleared: true }
    await page.click('#db-settings-token-clear')
    await page.waitForFunction(() => /anonymous again/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    const tokenRow2 = await page.evaluate(() => ({
      status: (document.getElementById('db-settings-token-status') || {}).textContent || '',
      removeHidden: (document.getElementById('db-settings-token-clear') || {}).hidden,
    }))
    check('Remove paints the anonymous-again line', tokenRow2.status === 'Token removed — release checks are anonymous again.', JSON.stringify(tokenRow2.status))
    check('Remove hides itself once no token is stored', tokenRow2.removeHidden === true)
    check('Remove rode the empty-string clear contract (the last call is "")', probe.tokenCalls[probe.tokenCalls.length - 1] === '', JSON.stringify(probe.tokenCalls))

    // ---- 5½f. THE TEST-CONNECTION ROUND (v0.1.19 — the owner ask: "Yes add
    //      a test connection"): verify-before-save over the Go
    //      TestGithubConnection binding — the field's value when typed, else
    //      "" (Go picks stored-vs-anonymous) — and NOTHING is ever written. ----
    const checkCallsBeforeTest = probe.checkCalls
    const tokenCallsBeforeTest = probe.tokenCalls.length
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => /no token needed/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    const testRow0 = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      return {
        status: (g('db-settings-token-status') || {}).textContent || '',
        errHidden: (g('db-settings-token-error') || {}).hidden,
        testLabel: (g('db-settings-token-test-label') || {}).textContent || '',
        testDisabled: (g('db-settings-token-test') || {}).disabled,
        saveDisabled: (g('db-settings-token-save') || {}).disabled,
      }
    })
    check('the row renders a Test button (labeled, re-enabled after the round)', testRow0.testLabel === 'Test' && testRow0.testDisabled === false && testRow0.saveDisabled === false, JSON.stringify(testRow0))
    check('the anonymous test paints the public-repo verdict line', testRow0.status === 'GitHub is reachable and the repository is public — no token needed.', JSON.stringify(testRow0.status))
    check('the test round stays error-free', testRow0.errHidden === true)
    check('a test NEVER re-checks (it changes no state)', probe.checkCalls === checkCallsBeforeTest, 'calls=' + probe.checkCalls)
    check('a test NEVER writes (the save binding is untouched)', probe.tokenCalls.length === tokenCallsBeforeTest, 'calls=' + probe.tokenCalls.length)
    check('the empty-field test crossed the bridge with "" (Go picks the credential)', probe.testCalls.length === 1 && probe.testCalls[0] === '', JSON.stringify(probe.testCalls))

    // The typed-candidate verdict: paste a token, Test, the accepted line
    // paints — and the FIELD KEEPS ITS VALUE (only Save clears it; the value
    // stays for the Save click the verdict invites).
    probe.testOutcome = { ok: true, code: 'verified', using: 'typed' }
    await page.fill('#db-settings-token-input', 'ghp_0123456789abcdefghijklmnopqrstuv')
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => /accepted the token/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    const testRow1 = await page.evaluate(() => ({
      status: (document.getElementById('db-settings-token-status') || {}).textContent || '',
      fieldValue: (document.getElementById('db-settings-token-input') || {}).value || '',
    }))
    check('the typed test paints the accepted verdict line', testRow1.status === 'GitHub accepted the token — the repository is visible.', JSON.stringify(testRow1.status))
    check('the test round NEVER clears the field (Save is the clear path)', testRow1.fieldValue === 'ghp_0123456789abcdefghijklmnopqrstuv', JSON.stringify(testRow1.fieldValue))
    check('the typed candidate crossed the bridge once, verbatim', probe.testCalls.length === 2 && probe.testCalls[1] === 'ghp_0123456789abcdefghijklmnopqrstuv')

    // The 401 typed verdict → its own honest line.
    probe.testOutcome = { ok: false, code: 'invalid', using: 'typed' }
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-token-error')
      return e && !e.hidden && /GitHub rejected this token/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the 401 typed test paints its own honest line', true)

    // THE OWNER'S PRIVATE-REPO SIGNAL: nothing in play, GitHub 404s the
    // anonymous ask → the credential-gap line (the exact scenario the
    // GitHub-access row exists for).
    probe.testOutcome = { ok: false, code: 'no_access', using: 'anonymous' }
    await page.fill('#db-settings-token-input', '')
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-token-error')
      return e && !e.hidden && /without credentials/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the anonymous 404 paints the private-repo signal (the credential-gap line)', true)

    // The saved-token verdict: the mock stores one, the field stays empty,
    // the round rides the STORED token Go-side ("using":"saved").
    probe.testOutcome = { ok: true, code: 'verified', using: 'saved' }
    probe.token = { set: true, hint: 'ghp_…stuv' }
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => /saved token works/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the saved-token test paints its own verdict line (the stored token rode the round)', true)

    // The malformed-shape rejection (the binding's rejected promise).
    probe.testOutcome = { reject: true }
    await page.fill('#db-settings-token-input', 'not a token')
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-token-error')
      return e && !e.hidden && /does not look like a GitHub token/i.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the malformed test candidate paints the shape line (the hostile-input law)', true)
    await page.screenshot({ path: path.join(args.out, 'settings-token-test.png') })
    // Restore the no-token state for the FA mirror leg below.
    probe.token = { set: false, hint: '' }
    probe.testOutcome = { ok: true, code: 'verified', using: 'anonymous' }

    // ---- 5h. S28 — THE HOTKEYS SECTION (spec §10.1's settings paragraph):
    //      the two rows render from the live state, the chip-editor round
    //      (click → press the keys → SetHotkey → the instant repaint), the
    //      never-silent conflict (the OLD combo stays + the plain line),
    //      the Esc cancel, the no-modifier/bad-key guards, Reset, Test,
    //      and the not-registered honesty. ----
    {
      const hot = await page.evaluate(() => {
        const g = (id) => document.getElementById(id)
        const sec = g('db-settings-hotkeys-heading')
        return {
          present: !!sec,
          afterAppearance: !!(sec && sec.closest('.db-settings-section').previousElementSibling && sec.closest('.db-settings-section').previousElementSibling.querySelector('#db-settings-appearance-heading')),
          heading: (sec || {}).textContent || '',
          quickLabel: (g('db-settings-hotkey-label-quick_capture') || {}).textContent || '',
          stickyLabel: (g('db-settings-hotkey-label-sticky_note') || {}).textContent || '',
          quickChip: (g('db-settings-hotkey-combo-quick_capture') || {}).textContent || '',
          stickyChip: (g('db-settings-hotkey-combo-sticky_note') || {}).textContent || '',
          quickDir: (g('db-settings-hotkey-combo-quick_capture') || {}).getAttribute('dir') || '',
          testBtns: !!g('db-settings-hotkey-test-quick_capture') && !!g('db-settings-hotkey-test-sticky_note'),
          resetBtns: !!g('db-settings-hotkey-reset-quick_capture') && !!g('db-settings-hotkey-reset-sticky_note'),
          offlineHidden: (g('db-settings-hotkeys-offline') || {}).hidden,
          status: (g('db-settings-hotkeys-status') || {}).textContent || '',
        }
      })
      check('the Hotkeys section renders after Appearance (the D3 order)', hot.present && hot.afterAppearance)
      check('the Hotkeys heading + both row labels paint (EN)', hot.heading === 'Hotkeys' && hot.quickLabel === 'Quick capture' && hot.stickyLabel === 'New sticky note',
        JSON.stringify({ heading: hot.heading, quick: hot.quickLabel, sticky: hot.stickyLabel }))
      check('the chips paint the live canonical combos from HotkeysState', hot.quickChip === 'Ctrl+Alt+H' && hot.stickyChip === 'Ctrl+Alt+N',
        JSON.stringify({ quick: hot.quickChip, sticky: hot.stickyChip }))
      check('the chips are dir=ltr (a Latin combo never bidi-scrambles in the FA sheet)', hot.quickDir === 'ltr')
      check('both rows carry the Test + Reset buttons', hot.testBtns && hot.resetBtns)
      check('the not-active line stays hidden while registered (the honest default)', hot.offlineHidden === true)
      check('no boot report → the status line claims nothing', hot.status === '', JSON.stringify(hot.status))

      // The never-silent boot report: a registration failure at boot paints
      // the localized prefix + the raw Plain() line (the record form).
      probe.hotkeys.messages = ['The shortcut Ctrl+Alt+H is already used by Windows or another app — pick a different one.']
      await page.click('#db-settings-x')
      await page.click('#db-settings-button')
      await page.waitForFunction(() => /could not be registered/.test((document.getElementById('db-settings-hotkeys-status') || {}).textContent || ''), null, { timeout: 5000 })
      check('the never-silent boot report paints the prefix + the plain conflict line (registered but one combo failed)', true)
      probe.hotkeys.messages = []
      await page.click('#db-settings-x')
      await page.click('#db-settings-button')
      await page.waitForFunction(() => (document.getElementById('db-settings-hotkeys-status') || {}).textContent === '', null, { timeout: 5000 })

      // THE EDIT ROUND (press the keys): click the quick chip → the
      // listening state → a REAL Ctrl+Alt+J press → the canonical string
      // crosses the bridge → the chip repaints the new combo instantly.
      const callsBefore = probe.hotkeyCalls.length
      await page.click('#db-settings-hotkey-combo-quick_capture')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
      const listening = await page.evaluate(() => (document.getElementById('db-settings-hotkey-combo-quick_capture') || {}).textContent || '')
      check('the chip enters the listening state (aria-pressed + the Press-the-keys copy)', listening === 'Press the keys… (Esc cancels)', JSON.stringify(listening))
      await page.keyboard.press('Control+Alt+J')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').textContent === 'Ctrl+Alt+J', null, { timeout: 5000 })
      check('a real Ctrl+Alt+J press rebinds the chip instantly (the canonical string)', true)
      check('the SetHotkey binding crossed with the canonical combo + the action name',
        probe.hotkeyCalls.length === callsBefore + 1 && probe.hotkeyCalls[callsBefore].action === 'quick_capture' && probe.hotkeyCalls[callsBefore].combo === 'Ctrl+Alt+J',
        JSON.stringify(probe.hotkeyCalls[callsBefore]))
      await page.waitForFunction(() => /is live now/.test((document.getElementById('db-settings-hotkeys-status') || {}).textContent || ''), null, { timeout: 5000 })
      check('the saved line paints (Saved — Ctrl+Alt+J is live now.)', true)
      check('the chip left the listening state (aria-pressed=false)', await page.evaluate(() => document.getElementById('db-settings-hotkey-combo-quick_capture').getAttribute('aria-pressed') === 'false'))

      // THE NEVER-SILENT CONFLICT: the target combo is owned → the OLD combo
      // stays in the chip + the plain conflict line with the combo named.
      probe.hotkeyOutcome = { ok: false, code: 'conflict', combo: 'Ctrl+Alt+J' }
      await page.click('#db-settings-hotkey-combo-quick_capture')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
      await page.keyboard.press('Control+Alt+K')
      await page.waitForFunction(() => {
        const e = document.getElementById('db-settings-hotkeys-error')
        return e && !e.hidden && /already used by Windows or another app/.test(e.textContent)
      }, null, { timeout: 5000 })
      const conflictChip = await page.evaluate(() => ({
        chip: (document.getElementById('db-settings-hotkey-combo-quick_capture') || {}).textContent || '',
        err: (document.getElementById('db-settings-hotkeys-error') || {}).textContent || '',
      }))
      check('the conflict keeps the OLD combo in the chip (never a half-bound state)', conflictChip.chip === 'Ctrl+Alt+J', JSON.stringify(conflictChip.chip))
      check('the plain conflict line names the refused combo (never silent)',
        conflictChip.err === 'The shortcut Ctrl+Alt+K is already used by Windows or another app — pick a different one.', JSON.stringify(conflictChip.err))

      // THE ESC CANCEL: a listening chip restores the combo, no bridge call.
      const escBefore = probe.hotkeyCalls.length
      await page.click('#db-settings-hotkey-combo-quick_capture')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
      await page.keyboard.press('Escape')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').textContent === 'Ctrl+Alt+J', null, { timeout: 5000 })
      check('Esc cancels the listening chip (the combo restores, no bridge call)',
        probe.hotkeyCalls.length === escBefore)
      check('the sheet SURVIVES the Esc (it cancels the capture, not the sheet)', await page.evaluate(() => document.getElementById('db-settings-dialog').open === true))

      // THE EDITOR GUARDS: a bare key → the no-modifier line; an unsupported
      // key with a modifier → the bad-key line; both stay honest.
      await page.click('#db-settings-hotkey-combo-quick_capture')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
      await page.keyboard.press('k')
      await page.waitForFunction(() => /Add at least one modifier/.test((document.getElementById('db-settings-hotkeys-error') || {}).textContent || ''), null, { timeout: 5000 })
      check('a bare key press paints the no-modifier line (still listening)', true)
      await page.keyboard.press('Control+ArrowDown')
      await page.waitForFunction(() => /not supported/.test((document.getElementById('db-settings-hotkeys-error') || {}).textContent || ''), null, { timeout: 5000 })
      check('an unsupported key with a modifier paints the bad-key line', true)
      await page.keyboard.press('Escape')

      // THE RESET ROUND: the S13 default restores + the status line.
      probe.hotkeyOutcome = { ok: true, combo: 'Ctrl+Alt+H' }
      const resetBefore = probe.hotkeyCalls.length
      await page.click('#db-settings-hotkey-reset-quick_capture')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-quick_capture').textContent === 'Ctrl+Alt+H', null, { timeout: 5000 })
      check('Reset restores the S13 default in the chip (Ctrl+Alt+H)', true)
      check('the ResetHotkey binding crossed with the action name',
        probe.hotkeyCalls.length === resetBefore + 1 && probe.hotkeyCalls[resetBefore].action === 'quick_capture' && probe.hotkeyCalls[resetBefore].combo === '',
        JSON.stringify(probe.hotkeyCalls[resetBefore]))
      await page.waitForFunction(() => /Back to the default/.test((document.getElementById('db-settings-hotkeys-status') || {}).textContent || ''), null, { timeout: 5000 })
      check('the reset line paints (Back to the default: Ctrl+Alt+H)', true)

      // THE TEST ROUND: both rows' Test crosses TestHotkey with the action
      // name (the same dispatch the hotkey rides — the capture opens).
      await page.click('#db-settings-hotkey-test-quick_capture')
      await page.click('#db-settings-hotkey-test-sticky_note')
      await page.waitForFunction(() => /capture window opened/.test((document.getElementById('db-settings-hotkeys-status') || {}).textContent || ''), null, { timeout: 5000 })
      check('the Test round paints the opened line (the capture window opened)', true)
      check('TestHotkey crossed with BOTH action names (quick_capture + sticky_note)',
        probe.hotkeyTests.length === 2 && probe.hotkeyTests[0] === 'quick_capture' && probe.hotkeyTests[1] === 'sticky_note',
        JSON.stringify(probe.hotkeyTests))

      // THE NOT-REGISTERED HONESTY: registered:false → the offline line +
      // the chips still paint the defaults (the never-blank row).
      probe.hotkeys.registered = false
      await page.click('#db-settings-x')
      await page.click('#db-settings-button')
      await page.waitForFunction(() => {
        const e = document.getElementById('db-settings-hotkeys-offline')
        return e && !e.hidden && /not active/.test(e.textContent || '')
      }, null, { timeout: 5000 })
      const offChips = await page.evaluate(() => ({
        quick: (document.getElementById('db-settings-hotkey-combo-quick_capture') || {}).textContent || '',
        sticky: (document.getElementById('db-settings-hotkey-combo-sticky_note') || {}).textContent || '',
      }))
      check('the not-registered state paints the honest not-active line', true)
      check('the rows never blank while not registered (the defaults answer)', offChips.quick === 'Ctrl+Alt+H' && offChips.sticky === 'Ctrl+Alt+N', JSON.stringify(offChips))
      probe.hotkeys.registered = true
      await page.click('#db-settings-x')
      await page.click('#db-settings-button')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkeys-offline').hidden === true, null, { timeout: 5000 })
      await page.screenshot({ path: path.join(args.out, 'settings-hotkeys.png') })
    }

    // ---- 6. THE LANGUAGE SEGMENT (the round's one capability; M5/G4 made
    //      it local-first — the flip applies now, the server PATCH defers) ----
    // 6a. THE OFFLINE FLIP: {ok:true, applied:'local', pending:true} → the
    //     control MOVES + the chrome flips LIVE + the reload reflex lands →
    //     the re-booted document serves FA/RTL at the FIRST frame (the
    //     pending override feeds the serve-time stamp — D-04's headline).
    probe.langOutcome = { ok: true, applied: 'local', pending: true, message: 'Applied on this computer — it will sync to hibana.ir when the connection returns.' }
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await page.click('#db-settings-lang-fa')
    await page.waitForFunction(() => {
      const h = document.documentElement
      return h.lang === 'fa' && h.getAttribute('dir') === 'rtl' && h.getAttribute('data-desktop-lang') === 'fa'
    }, null, { timeout: 5000 })
    check('the OFFLINE flip applies LOCALLY: html[lang]=fa + dir=rtl + data-desktop-lang=fa (the control moves)', true)
    check('the sheet closed before the reload (the offline flip rides the SAME reflex)', await page.evaluate(() => !document.getElementById('db-settings-dialog').open))
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    check('the offline flip DOES reload (the whole board re-renders in the new language)', true)
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    const localBoot = await page.evaluate(() => ({
      lang: document.documentElement.lang,
      dir: document.documentElement.getAttribute('dir'),
      stamped: document.documentElement.getAttribute('data-desktop-lang'),
      fa: document.getElementById('db-settings-lang-fa').getAttribute('aria-pressed'),
    }))
    check('M5: the re-booted document serves FA/RTL at the FIRST frame (the pending override feeds the stamp)', localBoot.lang === 'fa' && localBoot.dir === 'rtl' && localBoot.stamped === 'fa', JSON.stringify(localBoot))
    check('the mocked SetLanguage crossed once with fa', probe.langCalls.length === 1 && probe.langCalls[0] === 'fa', JSON.stringify(probe.langCalls))

    // 6a′. THE STANDING NOTE: a server write is owed — the reopened sheet
    //      paints the will-sync note from the LanguagePending read (the meta
    //      row's own truth), EN copy while the sheet is EN.
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-lang-pending')
      return e && !e.hidden && e.textContent.length > 0
    }, null, { timeout: 5000 })
    const pendingNote = await page.evaluate(() => (document.getElementById('db-settings-lang-pending') || {}).textContent || '')
    // The note follows the LIVE document language (the sheet's t() reads
    // html[lang]) — the offline flip left the document FA, so the FA copy
    // paints (the EN twin rides the FA-mirror leg's dark context below and
    // the Go-side pair is pinned by the generated STR tripwires).
    check('M5: the reopened sheet paints the standing will-sync note (LanguagePending, the live document\'s language)', /در hibana.ir همگام/.test(pendingNote), JSON.stringify(pendingNote))
    check('the FA segment stays active (the flip applied)', await page.evaluate(() => document.getElementById('db-settings-lang-fa').getAttribute('aria-pressed') === 'true'))

    // 6a″. THE DEFERRED PATCH LANDS: the flush's hibana:lang
    //      {lang, pending:false, synced:true} emit clears the note LIVE (the
    //      loop's clean-round hook shipped the PATCH — the real chain's arm
    //      rides probe-airplane's M5 phase; this pins the sheet's contract).
    await emit('hibana:lang', { lang: 'fa', pending: false, synced: true })
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-lang-pending')
      return e && e.hidden
    }, null, { timeout: 5000 })
    check('M5: the flush emit clears the standing note LIVE (the deferred PATCH is observable)', true)
    check('the FA segment stays active after the flush relay', await page.evaluate(() => document.getElementById('db-settings-lang-fa').getAttribute('aria-pressed') === 'true'))
    probe.langPending = null // the flush cleared the row

    // 6b. the session-expired variant still refuses honestly: the control
    //     STAYS PUT (now at FA — the flip that applied stands), its own line
    //     (the document is FA, so the FA STR pair paints — the EN twin is
    //     pinned by the generated-STR tripwires + the Go-side tests).
    probe.langOutcome = { ok: false, message: 'Your session expired — sign in again.' }
    await page.click('#db-settings-lang-en')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-lang-error')
      return e && !e.hidden && /منقضی شده/.test(e.textContent)
    }, null, { timeout: 5000 })
    check('the session-expired verdict paints its own line (the FA pair — the doc is FA)', true)
    check('the failed session flip keeps the control at FA (a refusal never moves it)', await page.evaluate(() => document.getElementById('db-settings-lang-fa').getAttribute('aria-pressed') === 'true'))

    // 6c. THE FLIP RIDES WHEN ONLINE (fa→en, the live path): {applied:'live'}
    //     → the same live flip + reload → EN/LTR at the first frame.
    probe.langOutcome = { ok: true, applied: 'live' }
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await page.click('#db-settings-lang-en')
    await page.waitForFunction(() => document.documentElement.lang === 'en' && document.documentElement.getAttribute('dir') === 'ltr', null, { timeout: 5000 })
    check('the ONLINE flip rides the live path (the control moves)', true)
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    check('the live flip re-boots to EN/LTR at the first frame (direction 1 of 2)', await page.evaluate(() => document.documentElement.lang === 'en' && document.documentElement.getAttribute('data-desktop-lang') === 'en'))
    const afterLive = await page.evaluate(() => {
      const e = document.getElementById('db-settings-lang-pending')
      return { noteHidden: !e || e.hidden }
    })
    check('the live flip clears the standing note (the live 2xx supersedes)', afterLive.noteHidden === true, JSON.stringify(afterLive))

    // 6d. THE MIRROR (en→fa, the live path again — both directions ride).
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    check('the EN sheet opens after the live flip (the labels follow the boot language)', await page.evaluate(() => (document.getElementById('db-settings-sync-heading') || {}).textContent === 'Sync'))
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await page.click('#db-settings-lang-fa')
    await page.waitForFunction(() => !window.__probeMarker, null, { timeout: 8000 })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    check('the live en→fa flip re-boots FA/RTL at the first frame (direction 2 of 2)', await page.evaluate(() => document.documentElement.lang === 'fa' && document.documentElement.getAttribute('data-desktop-lang') === 'fa'))
    check('the FA dictionary is live (the flip loaded i18n-fa.js)', await page.evaluate(() => !!window.__hibanaDictFA))
    check("the FA boot reads the gear aria from the pin's own key", await page.evaluate(() => (document.getElementById('db-settings-button') || {}).getAttribute('aria-label') === 'تنظیمات'))

    // 6e. the hibana:lang event moves the segment WITHOUT a reload (the
    //     tray/sheet agreement — the event is Go's, not the click's; M5's
    //     payload fields pass through untouched).
    await page.evaluate(() => { window.__probeMarker = 'planted' })
    await emit('hibana:lang', { lang: 'en' })
    await page.waitForFunction(() => document.getElementById('db-settings-lang-en').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
    const langEvent = await page.evaluate(() => ({
      en: document.getElementById('db-settings-lang-en').getAttribute('aria-pressed'),
      stamped: document.documentElement.getAttribute('data-desktop-lang'),
    }))
    check('the hibana:lang relay moves the segment (the tray/sheet agreement)', langEvent.en === 'true' && langEvent.stamped === 'en', JSON.stringify(langEvent))
    await page.waitForTimeout(950)
    check('the hibana:lang relay alone NEVER reloads (the marker survives)', await page.evaluate(() => !!window.__probeMarker))
    // Restore the FA state for the mirror leg below (the event only moved the
    // live attr — the mock's session language is untouched).
    await emit('hibana:lang', { lang: 'fa' })
    await page.waitForFunction(() => document.getElementById('db-settings-lang-fa').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
    // ---- 7. the FA/RTL dark mirror of the whole sheet ----
    probe.lang = 'fa'
    probe.theme = 'claude-dark'
    await page.goto(base + '/kanban', { waitUntil: 'load' })
    await page.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    await page.click('#db-settings-button')
    await page.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 })
    // The token row paints from an ASYNC resolve (resolveTokenState's fetch to
    // /__probe/tokenstate fires at sheet open; until it resolves the status
    // line is the null-state ''). The 5748d6a runner lost that race once —
    // wait for the PAINTED truth before the sheet snapshot (the probe's own
    // waitForFunction law; the dialog-open wait alone never covered it).
    await page.waitForFunction(() => {
      const s = (document.getElementById('db-settings-token-status') || {}).textContent || ''
      return s.length > 0
    }, null, { timeout: 5000 })
    const faSheet = await page.evaluate(() => {
      const g = (id) => document.getElementById(id)
      return {
        title: (g('db-settings-title') || {}).textContent || '',
        heads: ['db-settings-sync-heading', 'db-settings-update-heading', 'db-settings-account-heading', 'db-settings-appearance-heading'].map((id) => (g(id) || {}).textContent || ''),
        version: (g('db-settings-version') || {}).textContent || '',
        syncNow: (g('db-settings-sync-now-label') || {}).textContent || '',
        check: (g('db-settings-check-label') || {}).textContent || '',
        signout: (g('db-settings-signout') || {}).textContent || '',
        langLabel: (g('db-settings-lang-label') || {}).textContent || '',
        themeLabel: (g('db-settings-theme-label') || {}).textContent || '',
        themeDark: (g('db-settings-theme-claude-dark') || {}).textContent || '',
        typingLabel: (g('db-settings-typing-label') || {}).textContent || '',
        typingOff: (g('db-settings-typing-off') || {}).textContent || '',
        typingNotes: (g('db-settings-typing-notes') || {}).textContent || '',
        typingEverywhere: (g('db-settings-typing-everywhere') || {}).textContent || '',
        typingSample: (g('db-settings-typing-test') || {}).textContent || '',
        done: (g('db-settings-done-label') || {}).textContent || '',
        tokenLabel: (g('db-settings-token-label') || {}).textContent || '',
        tokenTest: (g('db-settings-token-test-label') || {}).textContent || '',
        tokenSave: (g('db-settings-token-save-label') || {}).textContent || '',
        tokenRemove: (g('db-settings-token-clear-label') || {}).textContent || '',
        tokenStatus: (g('db-settings-token-status') || {}).textContent || '',
        tokenPlaceholder: (g('db-settings-token-input') || {}).getAttribute('placeholder') || '',
        // S267 M3 — the invite block's FA labels (the pin's own keys + the patched
        // settings.copyCode — the FA mirror of the EN leg).
        inviteHeading: (g('db-settings-invite-heading') || {}).textContent || '',
        inviteSend: (g('db-settings-invite-send') || {}).textContent || '',
        inviteGenerate: (g('db-settings-invite-generate') || {}).textContent || '',
        inviteCopy: (g('db-settings-invite-copy') || {}).textContent || '',
        // S28 — the Hotkeys section's FA labels + chips.
        hotHeading: (g('db-settings-hotkeys-heading') || {}).textContent || '',
        hotQuick: (g('db-settings-hotkey-label-quick_capture') || {}).textContent || '',
        hotSticky: (g('db-settings-hotkey-label-sticky_note') || {}).textContent || '',
        hotQuickChip: (g('db-settings-hotkey-combo-quick_capture') || {}).textContent || '',
        hotTest: (g('db-settings-hotkey-test-label-quick_capture') || {}).textContent || '',
        hotReset: (g('db-settings-hotkey-reset-label-sticky_note') || {}).textContent || '',
        hotChipDir: (g('db-settings-hotkey-combo-quick_capture') || {}).getAttribute('dir') || '',
        // M4/D-02 — the cadence row's FA labels + the body copy (the value
        // stays the persisted Latin number, dir=ltr).
        cadLabel: (g('db-settings-cadence-label') || {}).textContent || '',
        cadUnit: (g('db-settings-cadence-unit') || {}).textContent || '',
        cadValue: (g('db-settings-cadence-input') || {}).value,
        cadBody: (g('db-settings-sync-body') || {}).textContent || '',
        dir: document.documentElement.getAttribute('dir'),
        darkActive: (g('db-settings-theme-claude-dark') || {}).getAttribute('aria-pressed'),
        faActive: (g('db-settings-lang-fa') || {}).getAttribute('aria-pressed'),
      }
    })
    check('the FA sheet title rides the pin\'s own nav.settings key (تنظیمات)', faSheet.title === 'تنظیمات', JSON.stringify(faSheet.title))
    check('the FA sections keep the owner\'s order', faSheet.heads[0] === 'همگام‌سازی' && faSheet.heads[1] === 'بروزرسانی برنامه' && faSheet.heads[2] === 'حساب' && faSheet.heads[3] === 'ظاهر', JSON.stringify(faSheet.heads))
    check('the FA version line names the app + the island pin', faSheet.version === VERSION_LINE_FA, JSON.stringify(faSheet.version))
    check('the FA Sync-now + Check labels', faSheet.syncNow === 'همگام‌سازی کن' && faSheet.check === 'بررسی بروزرسانی', JSON.stringify({ syncNow: faSheet.syncNow, check: faSheet.check }))
    check('the FA Sign out rides the pin\'s own nav.signout key (خروج)', faSheet.signout === 'خروج', JSON.stringify(faSheet.signout))
    check('the FA labels: Language/Theme + the Dark option', faSheet.langLabel === 'زبان' && faSheet.themeLabel === 'پوسته' && faSheet.themeDark === 'تیره', JSON.stringify({ langLabel: faSheet.langLabel, themeLabel: faSheet.themeLabel, themeDark: faSheet.themeDark }))
    // WEB-14 — the typing row rides the pin's own dictionary keys, so the FA
    // pass localizes the whole family for free (the S267 data-i18n law).
    check('the FA typing row reads the pin\'s own keys (صدای تایپ + the three scopes + the sample)', faSheet.typingLabel === 'صدای تایپ' && faSheet.typingOff === 'خاموش' && faSheet.typingNotes === 'فقط در یادداشت‌ها' && faSheet.typingEverywhere === 'همه‌جا که تایپ می‌کنم' && faSheet.typingSample === 'پخش نمونه', JSON.stringify({ label: faSheet.typingLabel, off: faSheet.typingOff, notes: faSheet.typingNotes, everywhere: faSheet.typingEverywhere, sample: faSheet.typingSample }))
    check('the FA Done label', faSheet.done === 'انجام شد', JSON.stringify(faSheet.done))
    check('the FA GitHub-access row: label + Test/Save/Remove + the placeholder',
      faSheet.tokenLabel === 'دسترسی گیت‌هاب' && faSheet.tokenTest === 'تست' && faSheet.tokenSave === 'ذخیره' && faSheet.tokenRemove === 'حذف' && faSheet.tokenPlaceholder === 'ghp_… (اختیاری)',
      JSON.stringify({ label: faSheet.tokenLabel, test: faSheet.tokenTest, save: faSheet.tokenSave, remove: faSheet.tokenRemove, placeholder: faSheet.tokenPlaceholder }))
    check('the FA GitHub-access row paints the no-token honesty line', faSheet.tokenStatus === 'توکنی ذخیره نشده — دسترسی ناشناس به گیت‌هاب (برای مخازن عمومی کافی است).', JSON.stringify(faSheet.tokenStatus))
    check('the FA invite block: the labels ride the pin\'s keys + the patched copyCode (دعوت‌ها / ارسال دعوت / تولید کد دعوت / کپی کد)',
      faSheet.inviteHeading === 'دعوت‌ها' && faSheet.inviteSend === 'ارسال دعوت' && faSheet.inviteGenerate === 'تولید کد دعوت' && faSheet.inviteCopy === 'کپی کد',
      JSON.stringify({ heading: faSheet.inviteHeading, send: faSheet.inviteSend, generate: faSheet.inviteGenerate, copy: faSheet.inviteCopy }))

    // S28 — the Hotkeys section's FA mirror: the labels paint Persian, the
    // combo chips stay the canonical Latin strings (dir=ltr), and a real FA
    // edit round saves with the FA line (the STR pair's FA half).
    check('the FA Hotkeys section paints the Persian labels',
      faSheet.hotHeading === 'کلیدهای میانبر' && faSheet.hotQuick === 'ثبت سریع' && faSheet.hotSticky === 'یادداشت چسبان جدید',
      JSON.stringify({ heading: faSheet.hotHeading, quick: faSheet.hotQuick, sticky: faSheet.hotSticky }))
    check('the FA Test/Reset labels paint (تست / بازنشانی)', faSheet.hotTest === 'تست' && faSheet.hotReset === 'بازنشانی', JSON.stringify({ test: faSheet.hotTest, reset: faSheet.hotReset }))
    check('the FA cadence row paints the Persian labels (همگام‌سازی خودکار هر / دقیقه)',
      faSheet.cadLabel === 'همگام‌سازی خودکار هر' && faSheet.cadUnit === 'دقیقه',
      JSON.stringify({ label: faSheet.cadLabel, unit: faSheet.cadUnit }))
    check('the FA cadence value stays the persisted Latin number (15, the one truth)', faSheet.cadValue === '15', JSON.stringify(faSheet.cadValue))
    check('the FA Sync body copy carries the live minutes in Persian (هر 15 دقیقه — the {n} fills the Latin number, one truth)', /هر 15 دقیقه/.test(faSheet.cadBody), JSON.stringify(faSheet.cadBody))
    check('the FA chips stay the canonical Latin combos (dir=ltr)', faSheet.hotQuickChip === 'Ctrl+Alt+H' && faSheet.hotChipDir === 'ltr', JSON.stringify({ chip: faSheet.hotQuickChip, dir: faSheet.hotChipDir }))
    probe.hotkeyOutcome = { ok: true, combo: 'Ctrl+Shift+H' }
    await page.click('#db-settings-hotkey-combo-sticky_note')
    await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-sticky_note').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
    const faListening = await page.evaluate(() => (document.getElementById('db-settings-hotkey-combo-sticky_note') || {}).textContent || '')
    check('the FA chip enters the listening state with the FA copy', faListening === 'کلیدها را فشار دهید… (Esc لغو می‌کند)', JSON.stringify(faListening))
    await page.keyboard.press('Control+Shift+H')
    await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-sticky_note').textContent === 'Ctrl+Shift+H', null, { timeout: 5000 })
    await page.waitForFunction(() => /فعال است/.test((document.getElementById('db-settings-hotkeys-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the FA edit round saves with the FA line (ذخیره شد — فعال است.)', true)
    check('the FA conflict twin paints on a refused combo', await (async () => {
      probe.hotkeyOutcome = { ok: false, code: 'conflict', combo: 'Ctrl+Shift+H' }
      await page.click('#db-settings-hotkey-combo-sticky_note')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-sticky_note').getAttribute('aria-pressed') === 'true', null, { timeout: 5000 })
      await page.keyboard.press('Control+Alt+9')
      await page.waitForFunction(() => {
        const e = document.getElementById('db-settings-hotkeys-error')
        return e && !e.hidden && /از قبل در ویندوز یا برنامه دیگری استفاده می‌شود/.test(e.textContent)
      }, null, { timeout: 5000 })
      const chip = await page.evaluate(() => (document.getElementById('db-settings-hotkey-combo-sticky_note') || {}).textContent || '')
      probe.hotkeyOutcome = { ok: true, combo: 'Ctrl+Alt+N' }
      await page.click('#db-settings-hotkey-reset-sticky_note')
      await page.waitForFunction(() => document.getElementById('db-settings-hotkey-combo-sticky_note').textContent === 'Ctrl+Alt+N', null, { timeout: 5000 })
      return chip === 'Ctrl+Shift+H'
    })())

    // The v0.1.19 test-connection round's FA twin: the anonymous verdict
    // paints its FA line through the same STR pair the EN round rode.
    await page.click('#db-settings-token-test')
    await page.waitForFunction(() => /نیازی به توکن نیست/.test((document.getElementById('db-settings-token-status') || {}).textContent || ''), null, { timeout: 5000 })
    check('the FA anonymous test verdict paints its FA twin', true)
    check('the FA sheet is RTL (dir=rtl)', faSheet.dir === 'rtl')
    check('the FA/dark serve stamps the active states (fa + claude-dark)', faSheet.faActive === 'true' && faSheet.darkActive === 'true')

    // M5 (G4/D-04) — the FA mirror of the STANDING NOTE: an owed write on an
    // FA sheet paints the FA copy (در hibana.ir همگام), through the same
    // LanguagePending read.
    probe.langPending = 'fa'
    await page.click('#db-settings-x')
    await page.click('#db-settings-button')
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-lang-pending')
      return e && !e.hidden && e.textContent.length > 0
    }, null, { timeout: 5000 })
    const faPendingNote = await page.evaluate(() => (document.getElementById('db-settings-lang-pending') || {}).textContent || '')
    check('M5: the FA sheet paints the standing note in Persian (the FA STR pair)', /در hibana.ir همگام/.test(faPendingNote), JSON.stringify(faPendingNote))
    probe.langPending = null
    await emit('hibana:lang', { lang: 'fa', pending: false, synced: true })
    await page.waitForFunction(() => {
      const e = document.getElementById('db-settings-lang-pending')
      return e && e.hidden
    }, null, { timeout: 5000 })
    check('M5: the flush relay clears the FA note live too', true)

    await page.screenshot({ path: path.join(args.out, 'settings-fa-dark.png') })

    // ---- 8. reduced motion: the segment tween stills ----
    await context.close()
    const rmContext = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce' })
    const rmPage = await rmContext.newPage()
    rmPage.on('pageerror', (e) => pageErrors.push('rm: ' + String(e)))
    await rmPage.goto(base + '/kanban', { waitUntil: 'load' })
    await rmPage.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    const rmTransition = await rmPage.evaluate(() => {
      const b = document.querySelector('.db-settings-seg-btn')
      return b ? getComputedStyle(b).transitionDuration : ''
    })
    // Chromium may serialize a stilled transition as "0s" or as a Blink
    // epsilon ("1e-05s"); the gate proves the TWEEN IS GONE (never the base
    // 0.18s).
    const rmSecs = parseFloat(rmTransition)
    check('prefers-reduced-motion stills the segment tween', rmSecs === 0 || rmSecs < 0.05, JSON.stringify(rmTransition))
    await rmContext.close()

    // ---- 8b. M31/S3 (item 11) — THE DEFENSIVE GEAR ARM: a stumbling paint
    //      never blocks the sheet (openSheet's paint chain is wrapped so
    //      dlg.showModal ALWAYS runs). The sabotage proves the wrap BITES:
    //      a throwing gear.setAttribute kills the OLD chain before the
    //      modal ever opened; the wrapped sheet still opens. ----
    const dgContext = await browser.newContext({ viewport: { width: 1440, height: 900 } })
    const dgPage = await dgContext.newPage()
    dgPage.on('pageerror', (e) => pageErrors.push('dg: ' + String(e)))
    await dgPage.goto(base + '/kanban', { waitUntil: 'load' })
    await dgPage.waitForFunction(() => document.querySelectorAll('.pd-task').length === 1, null, { timeout: 8000 })
    await dgPage.evaluate(() => {
      const gear = document.getElementById('db-settings-button')
      gear.setAttribute = function () { throw new Error('probe: a stumbling paint') }
    })
    await dgPage.click('#db-settings-button')
    const dgOpen = await dgPage.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 }).then(() => true).catch(() => false)
    check('THE DEFENSIVE GEAR ARM: a throwing paint (the gear.setAttribute sabotage) never blocks the sheet — the dialog STILL opens (openSheet\'s wrap: showModal ALWAYS runs)', dgOpen)
    await dgPage.screenshot({ path: path.join(args.out, 'settings-defensive-gear.png') })
    await dgPage.keyboard.press('Escape')
    await dgPage.evaluate(() => { delete document.getElementById('db-settings-button').setAttribute })
    await dgPage.click('#db-settings-button')
    const dgAgain = await dgPage.waitForFunction(() => (document.getElementById('db-settings-dialog') || {}).open === true, null, { timeout: 5000 }).then(() => true).catch(() => false)
    check('the restored gear opens the sheet normally (the sabotage leaves no residue)', dgAgain)
    await dgContext.close()
  } catch (err) {
    failures.push('threw: ' + err.message)
    console.error('[probe] ' + err.message)
  }

  const total = failures.length
  if (pageErrors.length) {
    console.log('  PAGE ERRORS:')
    for (const e of pageErrors) console.log('    ' + e)
  }
  // The results artifact (the family's law: the out dir carries results.json
  // beside the screenshots — the CI lane uploads it as the durable record).
  try {
    fs.mkdirSync(args.out, { recursive: true })
    fs.writeFileSync(path.join(args.out, 'results.json'), JSON.stringify({
      probe: 'probe-settings',
      when: new Date().toISOString(),
      pass: checks.length - failures.length,
      fail: total,
      checks,
      pageErrors,
    }, null, 2) + '\n')
  } catch { /* the artifact never gates the verdict */ }
  await browser.close().catch(() => {})
  server.close()
  if (total || pageErrors.length) {
    console.error('[probe-settings] FAIL — ' + total + ' failing assertion(s), ' + pageErrors.length + ' page error(s).')
    process.exit(1)
  }
  console.log('[probe-settings] ALL GREEN — the settings page is proven on the real island bytes (screenshots in ' + args.out + ').')
  process.exit(0)
}

main().catch((e) => { console.error('[probe-settings] ' + e); process.exit(1) })
