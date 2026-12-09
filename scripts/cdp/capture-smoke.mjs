#!/usr/bin/env node
// ============================================================================
// capture-smoke.mjs — THE S28 OFFLINE CAPTURE END-TO-END (spec §15A row S28 +
// §10.1): the Windows lane's REAL-WINDOW ARM — the runtime surface S27
// recorded as not verified (a hotkey press opening the actual native capture
// window + the typed save landing as a row).
//
// WHAT IT PROVES, with the REAL production exe in the REAL WebView2 on
// windows-latest — every check inside the REAL app, driven by the two
// page-side drivers (CDP is impossible on the pinned stack — RECON §9.1;
// the update-path driver grammar):
//
//   1. THE REAL HOTKEY CHAIN: the island driver POSTs the app's own
//      /__smoke/fire-hotkey loopback route (the CI-only HIBANA_SMOKE_HOTKEYS
//      hook) → the Go side synthesizes the REAL keybd_event press for the
//      action's CURRENT registration → the OS routes it through
//      RegisterHotKey → WM_HOTKEY → the Manager → the capture shell — the
//      capture window OPENS (the /__smoke/window-state route's native
//      captureVisible fact + the page's own boot report).
//   2. THE REAL PAGE IN THE REAL WINDOW: the capture driver (injected by
//      the CI-only HIBANA_SMOKE_CAPTURE_DRIVER hook) rides the window's own
//      WebView2 — the focus-in-the-box law, the typed text, Enter, the
//      'Saved ✓' state.
//   3. THE OFFLINE WRITE LANDS: the server is KILLED when the fire round
//      starts — the capture's POST /api/projects rides Lane B (the warm
//      mirror) → the outbox → the island driver reads the row BACK through
//      the app's own chain while the server is DEAD (the offline truth).
//   4. THE TRAY-HIDDEN BEHAVIOR (§10.1's "active while the app is running
//      (including when only the tray icon is visible)"): the main window is
//      hidden (window.runtime.WindowHide — the exact ShowWindow(SW_HIDE)
//      the close-to-tray contract rides) → the sticky-note hotkey STILL
//      fires → the capture window opens + saves → THE NEVER-RESTORE LAW:
//      /__smoke/window-state still answers mainVisible:false after the
//      capture round (the capture window never forces the main window up)
//      → WindowShow restores (the tray contract).
//   5. THE RECONNECT DRAIN: the server revives → the driver's SyncNow ships
//      the queued rows → the fake upstream RECEIVED the web's own
//      quick-capture payloads (the idea {id,title,description,status:'spark'}
//      + the sticky {id,kind:'note',content}) — the server truth.
//
// THE MECHANISM: one fake upstream serves the login/me + the sync delta
// feed (the empty first page per scope — the mirror warms, Lane B owns the
// writes) + the island driver + the report beacons + the phase plan; the
// CAPTURE DRIVER rides its own NEVER-DIE server (run 6's lesson: round 2
// loads its driver while the upstream is dead — a script tag pointed at
// the killable server died with it); the app boots in a portable-mode
// SANDBOX (the update-path pattern — the capture WebView's profile lives
// in the sandbox data dir); the kill/revive arms are a server-side flag
// (the dead window answers nothing — the honest offline shape).
//
// RUN 6's TWO ROOT CAUSES (the S29 fixes, both in the smoke's own
// choreography — the product surface was green all along):
//   1. THE SPARK-SHELF VIEW — the read-back polled /api/projects?sort=
//      recent, but the captured idea is a project with status='spark' and
//      the list's DEFAULT view EXCLUDES sparks (their own shelf); the
//      mirror was warm (the Lane B write's own mirror row + outbox op
//      prove it — mirror.pulled's final value is just the LAST stamp).
//      Fixed: findRow rides ?status=spark, and the WARM-GATE LAW makes
//      the gate itself an asserted fact (window-state's mirrorWarm +
//      the driver polls until it opens, retrying SyncNow).
//   2. THE NEVER-DIE DRIVER HOME — round 2's capture page navigated fine
//      (no Navigate error in the app log, which receives the WebView2
//      error log), but its <script src> pointed at the DEAD upstream, so
//      the driver never ran: nothing typed, nothing saved, no close (the
//      window stayed open the whole 90s). Fixed: the driver script is
//      served by its own server that never goes down with the kill arm.
//
// ENV (the workflow sets them):
//   HIBANA_EXE  the built exe (required; copied into the sandbox — never mutated)
// Artifacts land in capture-smoke-artifacts/ (verdict.json + app.log +
// smoke.log). Exit 0 = every check green; 1 otherwise.
// ============================================================================
import { createServer } from 'node:http'
import { spawn, execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..') // <repo>/scripts/cdp → the repo root
const EXE = process.env.HIBANA_EXE || path.join('build', 'bin', 'hibana.exe')
if (!fs.existsSync(EXE)) { console.error('[capture-smoke] missing exe ' + EXE); process.exit(2) }

const ARTDIR = path.join(root, 'capture-smoke-artifacts')
fs.mkdirSync(ARTDIR, { recursive: true })
const LOGFILE = path.join(ARTDIR, 'smoke.log')
const log = (m) => { const line = `[capture-smoke] ${new Date().toISOString()} ${m}`; console.log(line); try { fs.appendFileSync(LOGFILE, line + '\n') } catch {} }
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const freePort = () => new Promise((res) => { const s = createServer(); s.listen(0, '127.0.0.1', () => { const p = s.address().port; s.close(() => res(p)) }) })

// ---------------------------------------------------------------- the checks
const checks = []
function check(name, ok, detail) {
  const line = `[${ok ? 'PASS' : 'FAIL'}] ${name}${detail === undefined ? '' : ' — ' + detail}`
  console.log(line)
  checks.push({ name, ok, detail: detail === undefined ? '' : String(detail) })
}

// ------------------------------------------------------------ the fake server
const UP_PORT = await freePort()
const BASE = `http://127.0.0.1:${UP_PORT}`
const ISLAND_DRIVER_URL = `${BASE}/_smoke/island-driver.js`

// THE NEVER-DIE DRIVER HOME (run 6's second root cause): round 2's capture
// page loads while the fake upstream is DEAD — the offline round is the
// whole point — so a <script src> pointed at the upstream could never load
// (the page navigated fine; only the driver died with the server, so
// nothing was typed, saved or closed). The capture driver therefore rides
// its OWN server, one that never goes down with the kill arm; the driver's
// REPORTS still ride the fake upstream's buffered beacons (the design's
// own queue — they flush at the revive).
const DRV_PORT = await freePort()
const DRV_BASE = `http://127.0.0.1:${DRV_PORT}`
const CAPTURE_DRIVER_URL = `${DRV_BASE}/_smoke/capture-driver.js`

const IDEA_TITLE = 'S28 smoke idea — visible round'
const IDEA_DESC = 'The offline capture end-to-end on the Windows lane'
const STICKY_TEXT = 'S28 smoke sticky — the tray-hidden round'

const state = {
  dead: false,          // the kill arm: while true the server answers NOTHING
  phase: 'round1',      // the driver's phase plan: round1 → round2 → drain
  sessions: {},
  reports: [],
  beacons: 0,
  projectPosts: [],     // the drained idea payloads (the server truth)
  notePosts: [],        // the drained sticky payloads
  logins: 0,
  syncPulls: 0,
}

const meFixture = JSON.stringify({
  user: {
    id: 'u-s28', email: 's28@local.test', username: 's28', authed: true,
    language_pref: 'en', calendar_pref: 'gregorian', timezone: 'UTC',
  },
})

// ---------------------------------------------------------- the island driver
// Runs in the MAIN window's island (injected through main.go's
// HIBANA_SMOKE_UPDATE_DRIVER OnDomReady hook — the S11 mechanism verbatim).
// Reports ride BUFFERED image beacons: the round-1 window is OFFLINE (the
// harness kills the server at the fire), so the beacon loop flushes the
// queue whenever the server is alive and retries otherwise.
const ISLAND_DRIVER_JS = `
(function () {
  'use strict'
  window.__hibanaUpdateDriverLoaded = true
  var queue = []
  var flushing = false
  var beaconRetries = 0 // unused without the cap — kept for the done() reset symmetry
  function flush() {
    if (flushing || !queue.length) return
    flushing = true
    var item = queue[0]
    var img = new Image()
    var done = function () {
      queue.shift(); beaconRetries = 0; flushing = false; flush()
    }
    // A lost report beats a wedged queue: after 12 failed attempts of the
    // same head, drop it (the harness's own deadline fails loudly on the
    // missing phase — the honest shape) instead of retrying forever.
    var again = function () {
      flushing = false
      // NO drop cap: the OFFLINE window's reports can only flush after the
      // harness's revive (minutes away) — a cap would discard exactly the
      // evidence the exit check needs (the third run's lesson). The retry
      // is bounded by the harness's own watchdog.
      setTimeout(flush, 1200)
    }
    img.onload = done
    img.onerror = again
    img.src = '${BASE}/_smoke/r?d=' + encodeURIComponent(JSON.stringify(item)) + '&t=' + Date.now()
  }
  function report(obj) {
    obj.at = Date.now()
    queue.push(obj)
    flush()
  }
  function pick(obj, trail) {
    var cur = obj
    for (var i = 0; i < trail.length; i++) { if (!cur || typeof cur !== 'object') return null; cur = cur[trail[i]] }
    return typeof cur === 'function' ? cur : null
  }
  function resolve(name) {
    var fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    var go = window.go
    if (go && typeof go === 'object') {
      for (var pkg in go) {
        if (!Object.prototype.hasOwnProperty.call(go, pkg)) continue
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }
  function waitForBridge(deadline) {
    return new Promise(function (res) {
      var t0 = Date.now()
      ;(function poll() {
        if (resolve('AppInfo')) return res(true)
        if (Date.now() - t0 > (deadline || 10000)) return res(false)
        setTimeout(poll, 200)
      })()
    })
  }
  // THE UNTIL LAW (run 5's fix): AWAIT the value — a promise-returning fn's
  // pending object is always truthy (the old check adopted it on the first
  // poll, resolving with its first VALUE — null for a not-yet-landed row —
  // so every read-back exited after one poll instead of looping).
  function until(fn, deadline) {
    return new Promise(function (res) {
      var t0 = Date.now()
      ;(function poll() {
        Promise.resolve().then(function () { return fn() }).then(function (v) {
          if (v) return res(v)
          if (Date.now() - t0 > (deadline || 60000)) return res(null)
          setTimeout(poll, 400)
        }, function () {
          if (Date.now() - t0 > (deadline || 60000)) return res(null)
          setTimeout(poll, 400)
        })
      })()
    })
  }
  function loopback(path, opts) {
    return fetch(path, opts || {}).then(function (r) { return r.json() })
  }
  function windowState() {
    return loopback('/__smoke/window-state')
  }
  function fireHotkey(action) {
    return loopback('/__smoke/fire-hotkey', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: action }) })
  }
  function findRow() {
    // THE SPARK-SHELF VIEW (run 6's first root cause): the captured idea is
    // a project row with status='spark', and the list's DEFAULT view
    // excludes sparks (they live on their own shelf) — ?sort=recent could
    // never see the row. The spark arm is the honest read-back surface.
    return fetch('/api/projects?status=spark').then(function (r) { return r.json() }).then(function (b) {
      var list = (b && b.projects) || []
      for (var i = 0; i < list.length; i++) if (list[i].title === '${IDEA_TITLE}') return list[i]
      return null
    })
  }
  function findSticky() {
    return fetch('/api/notes').then(function (r) { return r.json() }).then(function (b) {
      var list = (b && b.notes) || []
      for (var i = 0; i < list.length; i++) if (list[i].content === '${STICKY_TEXT}') return list[i]
      return null
    })
  }
  function plan() {
    return fetch('${BASE}/_smoke/plan').then(function (r) { return r.json() }).catch(function () { return null })
  }

  waitForBridge(10000).then(function (ok) {
    if (!ok) { report({ phase: 'driver', error: 'the bridge never appeared on the island' }); return }
    if (window.__s28DriverActed) return
    window.__s28DriverActed = true
    var login = resolve('Login')
    var syncNow = resolve('SyncNow')
    if (!login || !syncNow) { report({ phase: 'driver', error: 'missing bindings (login=' + !!login + ' syncNow=' + !!syncNow + ')' }); return }
    report({ phase: 'boot', path: location.pathname })
    login('s28@local.test', 'localnode-fixture-password').then(function (r) {
      report({ phase: 'login', ok: !!(r && r.ok) })
      // The deterministic warm round: the pull lands (the empty first page
      // per scope) + MarkPulled fires — Lane B owns the writes from here.
      syncNow().then(function (s) {
        report({ phase: 'synced', ok: !!(s && s.ok), pulled: s && s.pulled, uploaded: s && s.uploaded })
        // THE WARM-GATE LAW (the S29 determinism): never fire until the
        // app's OWN gate says the mirror is warm (window-state's mirrorWarm
        // fact — SyncRound's PullAll stamps markPulled when the delta feed
        // answers; a slow runner's first round may still be in flight). A
        // closed gate retries SyncNow (bounded), never fires into the cold.
        ;(function awaitWarm(attempt) {
          windowState().then(function (ws) {
            if (ws && ws.mirrorWarm) {
              report({ phase: 'warm', ok: true, attempt: attempt })
              // ROUND 1 (the visible round — the server ALIVE, the beacons flow
              // immediately): the fire + the offline-proven write path (S27's
              // capture probe) + the visible-round window truth. The OFFLINE round
              // is round 2 below (round 1's capture page would die at round 2's
              // re-navigation, taking its queued beacons with it — the fourth
              // run's design law: a page's queued reports only survive if the
              // page itself survives).
              setTimeout(function () {
                fireHotkey('quick_capture').then(function (f) {
                  report({ phase: 'fire1', ok: !!(f && f.ok), combo: String((f && f.combo) || '') })
                  until(function () {
                    return findRow().then(function (row) { return row || null })
                  }, 90000).then(function (row) {
                    windowState().then(function (ws) {
                      report({ phase: 'round1', rowFound: !!row, rowId: row ? String(row.id || '') : '', mainVisible: !!(ws && ws.mainVisible), captureVisible: !!(ws && ws.captureVisible) })
                      // ROUND 2 (the tray-hidden round): the harness kills the upstream when round1 lands; the 8s window covers the kill, then the fixed
                      // schedule owns the round; the plan is only the drain gate.
                      setTimeout(function () {
                      ;(function () {
                        if (!(window.runtime && window.runtime.WindowHide)) { report({ phase: 'driver', error: 'no window runtime' }); return }
                        window.runtime.WindowHide()
                        until(function () {
                          return windowState().then(function (ws) { return (ws && !ws.mainVisible) ? ws : null })
                        }, 20000).then(function (hidden) {
                          report({ phase: 'hidden', ok: !!hidden })
                          fireHotkey('sticky_note').then(function (f2) {
                            report({ phase: 'fire2', ok: !!(f2 && f2.ok), combo: String((f2 && f2.combo) || '') })
                            until(function () {
                              return findSticky().then(function (n) { return n || null })
                            }, 90000).then(function (note) {
                              windowState().then(function (ws2) {
                                // THE NEVER-RESTORE LAW: the capture round has come and
                                // gone; the main window must STILL be hidden.
                                var neverRestored = !!(ws2 && !ws2.mainVisible)
                                var captureVisible = !!(ws2 && ws2.captureVisible)
                                window.runtime.WindowShow()
                                until(function () {
                                  return windowState().then(function (ws3) { return (ws3 && ws3.mainVisible) ? ws3 : null })
                                }, 20000).then(function (shown) {
                                  report({ phase: 'round2', stickyFound: !!note, neverRestored: neverRestored, captureVisibleDuring: captureVisible, restored: !!shown })
                                  until(function () {
                                    return plan().then(function (p) { return (p && p.phase === 'drain') ? p : null })
                                  }, 120000).then(function () {
                                    syncNow().then(function (s2) {
                                      report({ phase: 'drained', ok: !!(s2 && s2.ok), uploaded: s2 ? s2.uploaded : -1 })
                                    }, function (e2) {
                                      report({ phase: 'drained', ok: false, error: String(e2 && e2.message || e2) })
                                    })
                                  })
                                })
                              })
                            })
                          })
                        })
                      })()
                      }, 8000)
                    })
                  })
                }, function (e) { report({ phase: 'fire1', ok: false, error: String(e && e.message || e) }) })
              }, 5000)
              return
            }
            if (attempt >= 10) {
              report({ phase: 'warm', ok: false, error: 'the mirror warm gate never opened (10 SyncNow retries)' })
              return
            }
            setTimeout(function () {
              syncNow().then(function () { awaitWarm(attempt + 1) }, function () { awaitWarm(attempt + 1) })
            }, 3000)
          }, function () {
            if (attempt >= 10) {
              report({ phase: 'warm', ok: false, error: 'window-state unreachable through the loopback' })
              return
            }
            setTimeout(function () { awaitWarm(attempt + 1) }, 1500)
          })
        })(0)
      }, function (e) { report({ phase: 'synced', ok: false, error: String(e && e.message || e) }) })
    }, function (e) { report({ phase: 'login', ok: false, error: String(e && e.message || e) }) })
  })
})()
`
// -------------------------------------------------------- the capture driver
// Runs INSIDE THE CAPTURE WINDOW's own WebView (injected into the router's
// /__capture page by the CI-only HIBANA_SMOKE_CAPTURE_DRIVER hook): the
// page contract is the S27 probe's own (data-capture-ready, #box, #state,
// the 'Saved ✓' line) — the driver types, presses Enter through the page's
// own keydown handler, and reports the states.
const CAPTURE_DRIVER_JS = `
(function () {
  'use strict'
  // THE BUFFERED BEACON (the island driver's own channel): the capture
  // window opens INSIDE the offline window (the server is DEAD) — a
  // fire-once image beacon would die silently and its evidence (the boot
  // report, the focus law, the saved state) would never land. The queue
  // retries until the harness's revive flushes it.
  var queue = []
  var flushing = false
  function flush() {
    if (flushing || !queue.length) return
    flushing = true
    var item = queue[0]
    var img = new Image()
    var done = function () { queue.shift(); flushing = false; flush() }
    var again = function () { flushing = false; setTimeout(flush, 1200) }
    img.onload = done
    img.onerror = again
    img.src = '${BASE}/_smoke/r?d=' + encodeURIComponent(JSON.stringify(item)) + '&t=' + Date.now()
  }
  function report(obj) {
    obj.at = Date.now()
    queue.push(obj)
    flush()
  }
  function until(fn, deadline) {
    return new Promise(function (res) {
      var t0 = Date.now()
      ;(function poll() {
        Promise.resolve().then(function () { return fn() }).then(function (v) {
          if (v) return res(v)
          if (Date.now() - t0 > (deadline || 30000)) return res(null)
          setTimeout(poll, 250)
        }, function () {
          if (Date.now() - t0 > (deadline || 30000)) return res(null)
          setTimeout(poll, 250)
        })
      })()
    })
  }
  var q = new URLSearchParams(location.search)
  var target = q.get('target') === 'sticky' ? 'sticky' : 'idea'
  until(function () { return document.body && document.body.getAttribute('data-capture-ready') === '1' }, 20000).then(function (ready) {
    report({ phase: 'capture-boot', target: target, ready: !!ready, url: location.pathname + location.search })
    var box = document.getElementById('box')
    if (!box || !ready) { report({ phase: 'capture-error', error: 'the page never announced ready' }); return }
    until(function () { return document.activeElement === box ? true : null }, 8000).then(function (focused) {
      report({ phase: 'capture-focus', target: target, focusInBox: !!focused })
      box.value = target === 'idea' ? '${IDEA_TITLE}\\n${IDEA_DESC}' : '${STICKY_TEXT}'
      box.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
      until(function () {
        var s = document.getElementById('state')
        return s && s.textContent.indexOf('Saved') >= 0 ? s.textContent : null
      }, 30000).then(function (saved) {
        report({ phase: 'capture-saved', target: target, saved: saved === null ? false : String(saved) })
      })
    })
  })
})()
`
// The S09 lesson (validate what the browser PARSES): both consts are
// template literals evaluated ONCE at definition (the ${…} interpolations
// are already resolved) — the string the page receives IS the const, so a
// direct new Function() validates exactly what ships. NO SECOND
// eval('`…`') round: the update-path harness's double evaluation would
// re-run the escapes — a \\n in the source (the idea's title/description
// split) survived the FIRST evaluation as \n and the SECOND turned it into
// a REAL line break inside a single-quoted string (the first lane run's
// SyntaxError, root-caused from the job log).
new Function(ISLAND_DRIVER_JS)
new Function(CAPTURE_DRIVER_JS)
log('both drivers validated (new Function parse OK on the served strings)')

const server = createServer((req, res) => {
  if (state.dead) { res.destroy(); return } // the kill arm: NOTHING answers
  const u = new URL(req.url, BASE)
  const p = u.pathname
  if (req.method === 'GET' && p === '/_smoke/island-driver.js') {
    res.writeHead(200, { 'Content-Type': 'application/javascript; charset=utf-8', 'Cache-Control': 'no-store' })
    res.end(ISLAND_DRIVER_JS)
    return
  }
  // (the capture driver moved to its own NEVER-DIE server — see DRV_BASE
  // above; this upstream answers nothing for it by design)
  // The drivers' report beacon. THE ACK IS A REAL 1x1 GIF, never a bare
  // 204: an image response with ZERO decodable bytes fires onerror in
  // Chromium EVEN THOUGH the request reached the server — the second lane
  // run's wedged queue (one 'boot' report retried ~200×, the login report
  // stuck behind it though the login itself SUCCEEDED, the app log's own
  // post-login pull proves it) was exactly that. A real GIF makes onload
  // fire + the queue advance.
  if (req.method === 'GET' && p === '/_smoke/r') {
    state.beacons++
    try { state.reports.push(JSON.parse(decodeURIComponent(u.searchParams.get('d') || ''))) } catch {}
    res.writeHead(200, { 'Content-Type': 'image/gif', 'Cache-Control': 'no-store' })
    res.end(Buffer.from('R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7', 'base64'))
    return
  }
  if (req.method === 'GET' && p === '/_smoke/plan') {
    res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' })
    res.end(JSON.stringify({ phase: state.phase }))
    return
  }
  if (req.method === 'POST' && p === '/api/auth/login') {
    let body = ''
    req.on('data', (d) => (body += d))
    return req.on('end', () => {
      let login = ''
      try { login = JSON.parse(body).login } catch {}
      if (!login) { res.writeHead(400); res.end('{"error":"invalid_input"}'); return }
      const tok = 'tok-' + (++state.logins) + '-' + Date.now()
      state.sessions[tok] = true
      res.writeHead(200, {
        'Content-Type': 'application/json',
        'Set-Cookie': '__Host-hibana_session=' + tok + '; Path=/; Secure; HttpOnly; SameSite=Lax',
      })
      res.end('{"ok":true,"user":{"id":"u-s28"}}')
    })
  }
  if (req.method === 'GET' && p === '/api/auth/me') {
    const ck = (req.headers.cookie || '').match(/__Host-hibana_session=([^;]+)/)
    if (ck && state.sessions[ck[1]]) {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(meFixture)
    } else {
      res.writeHead(401, { 'Content-Type': 'application/json' })
      res.end('{"error":"unauthorized"}')
    }
    return
  }
  // THE SYNC DELTA FEED: the empty first page per scope (the projects scope's
  // success stamps markPulled — the warm gate opens; absent delta
  // collections mean "no change", so the mirror keeps its local rows).
  if (req.method === 'GET' && p === '/api/sync/changes') {
    const ck = (req.headers.cookie || '').match(/__Host-hibana_session=([^;]+)/)
    if (!(ck && state.sessions[ck[1]])) {
      res.writeHead(401, { 'Content-Type': 'application/json' })
      res.end('{"error":"unauthorized"}')
      return
    }
    state.syncPulls++
    res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' })
    res.end(JSON.stringify({ server_time: new Date().toISOString(), upserts: {}, tombstones: [], next_cursor: null }))
    return
  }
  // THE DRAIN TARGETS: the quick-capture payloads arrive here after the
  // reconnect (recorded — the server truth).
  if (req.method === 'POST' && p === '/api/projects') {
    let body = ''
    req.on('data', (d) => (body += d))
    return req.on('end', () => {
      let b = null
      try { b = JSON.parse(body) } catch {}
      state.projectPosts.push(b)
      res.writeHead(201, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ ok: true, id: b ? b.id : '', title: b ? b.title : '', status: b ? b.status : '' }))
    })
  }
  if (req.method === 'POST' && p === '/api/notes') {
    let body = ''
    req.on('data', (d) => (body += d))
    return req.on('end', () => {
      let b = null
      try { b = JSON.parse(body) } catch {}
      state.notePosts.push(b)
      res.writeHead(201, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ ok: true, id: b ? b.id : '', kind: b ? b.kind : '' }))
    })
  }
  res.writeHead(404, { 'Content-Type': 'application/json' })
  res.end('{"error":"not_found"}')
})
await new Promise((r) => server.listen(UP_PORT, '127.0.0.1', r))
log(`fake upstream listening on ${BASE} (the island driver rides ${ISLAND_DRIVER_URL})`)

// The capture driver's NEVER-DIE server: it answers through the whole kill
// window (round 2's page must load its driver while the upstream is dead —
// run 6's second root cause), serving ONLY the driver script.
const driverServer = createServer((req, res) => {
  if (req.method === 'GET' && new URL(req.url, DRV_BASE).pathname === '/_smoke/capture-driver.js') {
    res.writeHead(200, { 'Content-Type': 'application/javascript; charset=utf-8', 'Cache-Control': 'no-store' })
    res.end(CAPTURE_DRIVER_JS)
    return
  }
  res.writeHead(404, { 'Content-Type': 'application/json' })
  res.end('{"error":"not_found"}')
})
await new Promise((r) => driverServer.listen(DRV_PORT, '127.0.0.1', r))
log(`capture-driver home listening on ${DRV_BASE} (the NEVER-DIE server — round 2 loads it while the upstream is dead)`)

// ------------------------------------------------------------- the sandbox
const SANDBOX = path.join(ARTDIR, 'sandbox')
fs.rmSync(SANDBOX, { recursive: true, force: true })
fs.mkdirSync(SANDBOX, { recursive: true })
const SANDBOX_EXE = path.join(SANDBOX, 'hibana.exe')
fs.copyFileSync(EXE, SANDBOX_EXE)
fs.writeFileSync(path.join(SANDBOX, 'portable.marker'), '') // portable mode: the data dir (incl. the capture WebView's profile) stays inside the sandbox
const APPLOG = path.join(SANDBOX, 'app.log')
log(`sandbox: ${SANDBOX_EXE} (the data dir will be ${path.join(SANDBOX, 'data')})`)

const child = spawn(SANDBOX_EXE, [], {
  cwd: SANDBOX,
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    HIBANA_SMOKE_UPDATE_DRIVER: ISLAND_DRIVER_URL, // the S11 mechanism, verbatim: the island driver rides the OnDomReady hook
    HIBANA_SMOKE_CAPTURE_DRIVER: CAPTURE_DRIVER_URL, // the S28 hook: the capture window's own driver
    HIBANA_SMOKE_HOTKEYS: '1', // the S28 hook: the fire-hotkey + window-state routes
    HIBANA_LOGFILE: APPLOG,
  },
  stdio: ['ignore', 'ignore', 'ignore'],
})
log(`launched the app (pid ${child.pid}) with the three S28 smoke hooks + the fake upstream`)
function readAppLog() {
  try { return fs.readFileSync(APPLOG, 'utf8') } catch { return '' }
}

// ------------------------------------------------------------- the watchdog
const started = Date.now()
const WATCHDOG_MS = 360000 // boot + login + sync + round 1 + the 75s offline window + round 2 + the drain (the lane step allows 8 min)
let verdict = null
const watchdog = setTimeout(() => {
  log('WATCHDOG: the capture round exceeded 5.5 minutes — tearing down')
  finish(false, 'watchdog')
}, WATCHDOG_MS)

async function killHibana() {
  try { execFileSync('taskkill', ['/F', '/IM', 'hibana.exe', '/T'], { stdio: 'ignore' }); log('killed hibana.exe (taskkill)') } catch { /* nothing running */ }
  try { child.kill() } catch {}
}

async function finish(ok, reason) {
  clearTimeout(watchdog)
  if (verdict) return
  const failed = checks.filter((c) => !c.ok)
  verdict = {
    gate: 'S28 offline capture end-to-end (the Windows real-window arm)',
    mechanism: 'the two page-side drivers (the island driver through the HIBANA_SMOKE_UPDATE_DRIVER OnDomReady hook + the capture driver through the S28 HIBANA_SMOKE_CAPTURE_DRIVER serve-time injection) + the two S28 loopback routes (fire-hotkey + window-state, the HIBANA_SMOKE_HOTKEYS hook); CDP is impossible on the pinned stack (RECON §9.1)',
    upstream: BASE,
    started: new Date(started).toISOString(),
    finished: new Date().toISOString(),
    passed: ok && failed.length === 0,
    passCount: checks.length - failed.length,
    failCount: failed.length,
    failReason: ok ? '' : (reason || ''),
    flow: 'the driver signed in + warmed the mirror → ROUND 1 (visible, the server alive): the quick-capture hotkey fired through the real OS chain (keybd_event → RegisterHotKey → WM_HOTKEY) → the capture window opened + typed + saved → the idea row read back through Lane B → the server KILLED → ROUND 2 (the tray-hidden OFFLINE round): the main window hidden to the tray → the sticky hotkey fired + saved → the sticky row read back through Lane B with the server DEAD → the never-restore law asserted (mainVisible stayed false) → the window restored → the timer-based revive + SyncNow drained both rows to the fake upstream',
    reports: state.reports,
    serverReceipts: { projects: state.projectPosts, notes: state.notePosts },
    checks,
  }
  await killHibana()
  fs.writeFileSync(path.join(ARTDIR, 'verdict.json'), JSON.stringify(verdict, null, 2) + '\n')
  try { fs.copyFileSync(APPLOG, path.join(ARTDIR, 'app-final.log')) } catch { /* the log is best-effort; verdict.json carries the record */ }
  log(`verdict: ${verdict.passed ? 'PASS' : 'FAIL'} — ${verdict.passCount}/${checks.length} checks (${verdict.failCount} failing) — artifacts in ${ARTDIR}`)
  process.exit(verdict.passed ? 0 : 1)
}

// ------------------------------------------------------------- the choreography
async function waitForReport(phase, deadlineMs) {
  const t0 = Date.now()
  for (;;) {
    const r = state.reports.find((x) => x.phase === phase)
    if (r) return r
    if (Date.now() - t0 > deadlineMs) return null
    await sleep(300)
  }
}

;(async () => {
  // 1. The app boots: the loopback + the hotkeys registered (the log's own
  //    never-silent lines).
  const bootLog = await (async () => {
    const t0 = Date.now()
    for (;;) {
      const txt = readAppLog()
      if (/global hotkeys active/.test(txt)) return txt
      if (Date.now() - t0 > 90000) return txt
      await sleep(500)
    }
  })()
  check('the app log records the hotkeys registered (the never-silent boot line)', /global hotkeys active \(quick capture Ctrl\+Alt\+H, sticky note Ctrl\+Alt\+N\)/.test(bootLog))
  check('the app log records the loopback listening', /F1 loopback listening on/.test(bootLog))

  // 2. The island driver's warm round: boot + login + the sync pull.
  const repBoot = await waitForReport('boot', 60000)
  check('the island driver booted on the bridge home', !!repBoot)
  const repLogin = await waitForReport('login', 60000)
  check('the driver signed in through the real Login binding', !!(repLogin && repLogin.ok))
  const repSynced = await waitForReport('synced', 90000)
  check('the warm round completed (SyncNow pulled the delta feed; Lane B owns the writes)', !!(repSynced && repSynced.ok))
  if (!(repSynced && repSynced.ok)) return finish(false, 'the warm round never completed — the capture writes would ride Lane C, not the offline truth')

  // THE WARM-GATE LAW's own check: the app's MirrorWarm fact said YES
  // before the fire (the gate the read-backs and the offline writes ride).
  const repWarm = await waitForReport('warm', 90000)
  check('the mirror warm gate OPENED before the fire (the app\'s own MirrorWarm fact)', !!(repWarm && repWarm.ok), JSON.stringify(repWarm))
  if (!(repWarm && repWarm.ok)) return finish(false, 'the mirror warm gate never opened — Lane B would never own the writes')

  // 3. ROUND 1 (the visible round — the server ALIVE): the fire + the
  //    real capture window + the Lane B write + the read-back. All the
  //    reports flow immediately (the beacons ack in real time).
  const repFire1 = await waitForReport('fire1', 60000)
  check('the fire-hotkey route answered ok (the real keybd_event synthesis)', !!(repFire1 && repFire1.ok), JSON.stringify(repFire1))
  check('the fire reported the live combo (Ctrl+Alt+H)', !!(repFire1 && repFire1.combo === 'Ctrl+Alt+H'))

  const capBoot = await waitForReport('capture-boot', 90000)
  check('THE CAPTURE WINDOW OPENED on the Idea target (the real OS chain → the shell → the page)', !!(capBoot && capBoot.target === 'idea'), JSON.stringify(capBoot))
  const capFocus = await waitForReport('capture-focus', 30000)
  check('the focus-in-the-box law held in the REAL window (the caret in the box)', !!(capFocus && capFocus.focusInBox))
  const capSaved = await waitForReport('capture-saved', 60000)
  check('the typed save reached the Saved ✓ state in the REAL window', !!(capSaved && capSaved.target === 'idea' && capSaved.saved))

  const repRound1 = await waitForReport('round1', 90000)
  check('THE IDEA ROW LANDED (read back through Lane B on the warm mirror)', !!(repRound1 && repRound1.rowFound), JSON.stringify(repRound1))
  check('the row carries the client-born uuid (the S05 idempotent-create law)', !!(repRound1 && repRound1.rowId && /^[0-9a-f-]{36}$/i.test(repRound1.rowId)))
  check('the visible round: the main window was VISIBLE (the control)', !!(repRound1 && repRound1.mainVisible))

  // 4. THE TRAY-HIDDEN OFFLINE ROUND: the kill happens HERE (round 1 is
  //    online; round 2 carries the offline arm — its capture page survives
  //    hidden after the save, so its queued beacons flush at the revive;
  //    round 1's page would have died at the round-2 navigation). The
  //    revive is TIMER-BASED (never report-driven — a report-driven revive
  //    deadlocks: the reports can only flush after the revive).
  state.dead = true
  log('the server is KILLED at round1 (the tray-hidden OFFLINE round opens — the driver fires the sticky hotkey in 8s)')
  const OFFLINE_WINDOW_MS = 75000
  setTimeout(() => {
    state.dead = false
    state.phase = 'drain'
    log('the offline window closed — the server REVIVED + the plan advanced to drain (the reports flush now)')
  }, OFFLINE_WINDOW_MS)
  const repHidden = await waitForReport('hidden', OFFLINE_WINDOW_MS + 60000)
  check('the main window HID to the tray (window.runtime.WindowHide — the close-to-tray state)', !!(repHidden && repHidden.ok))
  const repFire2 = await waitForReport('fire2', 60000)
  check('THE HOTKEY STILL FIRED WHILE TRAY-HIDDEN (the §10.1 tray contract)', !!(repFire2 && repFire2.ok), JSON.stringify(repFire2))
  // THE PER-TARGET BEACON WAIT (run 8's catch): the round-2 beacons ride the
  // CAPTURE driver's OWN buffered queue, whose 1.2s retry timer is
  // independent of the island driver's — right after the revive the island
  // queue can flush first (hidden/fire2/round2) while the capture queue is
  // still mid-wait, and a plain phase-keyed waitForReport('capture-boot')
  // finds the ROUND-1 (idea) boot instantly, never giving the sticky
  // beacons their moment. The wait is therefore phase+TARGET-aware: poll
  // until the sticky boot/saved facts land (bounded — the page survives
  // hidden, its queue keeps retrying).
  const waitForStickyReport = async (phase, deadlineMs) => {
    const t0 = Date.now()
    for (;;) {
      const r = state.reports.filter((x) => x.phase === phase && x.target === 'sticky').pop()
      if (r) return r
      if (Date.now() - t0 > deadlineMs) return null
      await sleep(300)
    }
  }
  const capBootSticky = await waitForStickyReport('capture-boot', 60000)
  check('the capture window opened ON THE STICKY TARGET while the main window was hidden', !!(capBootSticky && capBootSticky.target === 'sticky'), JSON.stringify(capBootSticky || null))
  const capSaved2 = await waitForStickyReport('capture-saved', 60000)
  check('the sticky round typed + saved in the REAL window while tray-hidden', !!(capSaved2 && capSaved2.saved), JSON.stringify(capSaved2 || null))
  const repRound2 = await waitForReport('round2', 120000)
  check('THE OFFLINE STICKY NOTE LANDED (read back through Lane B while tray-hidden)', !!(repRound2 && repRound2.stickyFound), JSON.stringify(repRound2))
  check('THE NEVER-RESTORE LAW: the main window stayed HIDDEN through the whole capture round', !!(repRound2 && repRound2.neverRestored))
  check('the window RESTORED through the tray contract (WindowShow)', !!(repRound2 && repRound2.restored))

  // 5. THE RECONNECT DRAIN: the revive timer already advanced the plan;
  //    the driver's SyncNow ships the queued rows.
  const repDrained = await waitForReport('drained', OFFLINE_WINDOW_MS + 120000)
  check('the reconnect SyncNow completed', !!(repDrained && repDrained.ok), JSON.stringify(repDrained))

  // 6. THE SERVER TRUTH: the fake upstream received the web's own
  //    quick-capture payloads through the real drain.
  const ideaPost = state.projectPosts.find((x) => x && x.title === IDEA_TITLE)
  check('the drained idea payload is the web quick-add\'s own shape ({id,title,description,status:spark})',
    !!(ideaPost && ideaPost.id && ideaPost.description === IDEA_DESC && ideaPost.status === 'spark'),
    JSON.stringify(ideaPost || null))
  const notePost = state.notePosts.find((x) => x && x.content === STICKY_TEXT)
  check('the drained sticky payload is the quick-note core\'s own shape ({id,kind:note,content})',
    !!(notePost && notePost.id && notePost.kind === 'note' && notePost.content === STICKY_TEXT),
    JSON.stringify(notePost || null))
  check('the sync delta feed was pulled through the real engine (the fake feed answered the scopes)', state.syncPulls >= 2)

  await finish(true, '')
})().catch((e) => {
  log('threw: ' + (e && e.message))
  finish(false, 'threw: ' + (e && e.message))
})
