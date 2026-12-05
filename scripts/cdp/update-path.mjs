#!/usr/bin/env node
// ============================================================================
// update-path.mjs — THE S11 UPDATE-PATH TEST (spec §14.5 + §15A S11, the
// Windows lane's own next-patch proof).
//
// WHAT IT PROVES, with the REAL production exe in the REAL WebView2 on
// windows-latest: the app's OWN update path end to end —
//
//   build N (the lane's own exe, -X stamped) boots in a portable-mode
//   SANDBOX against a LOCAL FAKE RELEASE SERVER (HIBANA_UPDATE_API — the
//   sixth CI-only env hook; HIBANA_SMOKE_UPDATE_DRIVER — the seventh: the
//   driver script injected INTO THE ISLAND, the one origin the Wails bridge
//   exists on; gateway pages never carry the bindings — internal/loopback):
//
//     1. the driver (on the island, through the real bridge) signs in via
//        the real Login binding → session.bin is written Go-side;
//     2. CheckForUpdates (the real bridge binding) → the fake GitHub's
//        releases/latest JSON → available, latest = N+1;
//     3. ApplyUpdate (the real bridge binding) → Prepare downloads the
//        portable zip from the fake server, verifies it against the fake
//        checksums.txt (sha256 of the zip AND of the hibana.exe INSIDE
//        it), Apply spawns the detached PowerShell helper → the app quits
//        (quitRequested bypasses close-to-tray) → the helper waits for the
//        parent PID, swaps the exe IN PLACE, relaunches it;
//     4. the relaunched exe — now build N+1 — boots against the same fake
//        upstream with the SAME env (the helper's Start-Process inherits
//        it): the driver hook re-fires (a fresh process = a fresh once),
//        and the driver's ROUND 2 reports AppInfo().version = N+1 (THE
//        SWAP) and GET /api/auth/me through the real chain answering 200
//        with the Go jar's RESTORED cookie (THE SESSION SURVIVED — no
//        re-login);
//     5. the harness verifies the FILE swap (the sandbox exe's sha256 now
//        equals the N+1 exe's), the DATA dir survived (session.bin
//        present), and the app log carries boot #2 at version N+1 with
//        "session restored".
//
// THE DRIVER TRANSPORT: the driver is a <script src> injected into the
// island (no CSP on the island's own page; the island's files untouched);
// its reports ride IMAGE BEACONS to the fake server (GET /_smoke/r?d=… —
// cross-origin image loads need no CORS, unlike a JSON POST).
//
// The v0.1.64/v0.1.66 Kanban installs are NOT this test's subject: they
// watch hibana-kanban by design (§12 step 2 — the maintenance line); the
// full app's own next-patch path is what R1 must prove (the S11 prompt's
// recorded interpretation). Installing the full app's installer at R1
// supersedes a Kanban install in place (same app identity, same data
// folder) — that hand-migration stays the owner-acceptance round's step.
//
// THE SANDBOX (why a copy): the harness copies the lane's N exe into
// <artifacts>/sandbox/ next to a zero-byte portable.marker — the app boots
// in portable mode with its data dir INSIDE the sandbox (<sandbox>/data),
// fully isolated from the g1-smoke instance's real %LOCALAPPDATA% profile,
// and the helper's swap only ever touches the sandbox copy: build/bin/
// hibana.exe (the lane's own artifact) is never mutated by this test.
//
// ENV (the workflow sets all of them):
//   HIBANA_EXE            the build-N exe to copy into the sandbox (required)
//   HIBANA_NEXT_EXE       the build N+1 exe file — hashed for checksums (required)
//   HIBANA_NEXT_ZIP       the build N+1 portable zip to serve (required)
//   HIBANA_UPDATE_VERSION the plain N+1 version string, e.g. "0.1.67" (required)
// Artifacts land in update-path-artifacts/ (verdict.json + app.log +
// smoke.log). Exit 0 = every check green; 1 otherwise.
// ============================================================================
import { createServer } from 'node:http'
import { spawn, execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import os from 'node:os'
import { createHash } from 'node:crypto'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..') // <repo>/scripts/cdp → the repo root
const EXE = process.env.HIBANA_EXE || path.join('build', 'bin', 'hibana.exe')
const NEXT_EXE = process.env.HIBANA_NEXT_EXE
const NEXT_ZIP = process.env.HIBANA_NEXT_ZIP
const NEXT = process.env.HIBANA_UPDATE_VERSION

for (const [k, v] of Object.entries({ HIBANA_EXE: EXE, HIBANA_NEXT_EXE: NEXT_EXE, HIBANA_NEXT_ZIP: NEXT_ZIP, HIBANA_UPDATE_VERSION: NEXT })) {
  if (!v) { console.error('[update-path] missing env ' + k); process.exit(2) }
}

const ARTDIR = path.join(root, 'update-path-artifacts')
fs.mkdirSync(ARTDIR, { recursive: true })
const LOGFILE = path.join(ARTDIR, 'smoke.log')
const log = (m) => { const line = `[update-path] ${new Date().toISOString()} ${m}`; console.log(line); try { fs.appendFileSync(LOGFILE, line + '\n'); } catch {} }

const sha256 = (p) => createHash('sha256').update(fs.readFileSync(p)).digest('hex')
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const freePort = () => new Promise((res) => { const s = createServer(); s.listen(0, '127.0.0.1', () => { const p = s.address().port; s.close(() => res(p)); }); })

// ---------------------------------------------------------------- the checks
const checks = []
function check(name, ok, detail) {
  const line = `[${ok ? 'PASS' : 'FAIL'}] ${name}${detail === undefined ? '' : ' — ' + detail}`
  console.log(line)
  checks.push({ name, ok, detail: detail === undefined ? '' : String(detail) })
}

// ------------------------------------------------------------ the fake server
// One port carries everything: the fake GitHub API (/repos/.../latest +
// /dl assets — the updater's own traffic) AND the fake web upstream (the
// login/me fixture + the driver script + the beacon sink).
const UP_PORT = await freePort()
const BASE = `http://127.0.0.1:${UP_PORT}`
const REPO = 'assadigit/hibana-desktop'
const ZIP_NAME = `hibana-portable-${NEXT}.zip`
const TAG = `v${NEXT}-desktop`
const DRIVER_URL = `${BASE}/_smoke/update-driver.js`

const zipBytes = fs.readFileSync(NEXT_ZIP)
const zipSha = createHash('sha256').update(zipBytes).digest('hex')
const exeSha = sha256(NEXT_EXE) // the zip's hibana.exe entry — same bytes by construction
const checksumsBody = `${zipSha}  ${ZIP_NAME}\n${exeSha}  hibana.exe\n`

const state = {
  reports: [], // the driver's beacons, decoded ({phase, …})
  beacons: [],
  logins: 0,
  sessions: {},
  apiHits: 0,
  assetDownloads: 0,
  checksumsDownloads: 0,
  driverServed: 0,
}

const ghFixture = JSON.stringify({
  tag_name: TAG,
  name: `Hibana ${NEXT} (island @ island-pin)`,
  body: `Desktop ${NEXT} — the update-path test's fake release (build N+1; the release notes ride the tag).`,
  published_at: new Date().toISOString(),
  prerelease: false,
  draft: false,
  assets: [
    { name: ZIP_NAME, size: zipBytes.length, browser_download_url: `${BASE}/dl/${ZIP_NAME}` },
    { name: 'checksums.txt', size: checksumsBody.length, browser_download_url: `${BASE}/dl/checksums.txt` },
  ],
})

// THE DRIVER — served as a classic <script> (injected into the island by
// main.go's HIBANA_SMOKE_UPDATE_DRIVER hook; the island's page has no CSP).
// Round 1 (build N): login → check → apply. Round 2 (build N+1, relaunched
// by the helper): report AppInfo + the authed me-read. The rounds are told
// apart by AppInfo().version — the one fact that only exists after the
// swap. Reports ride image beacons (GET /_smoke/r?d=<encoded json> — a
// cross-origin image load needs no CORS).
const DRIVER_JS = `
(function () {
  'use strict'
  window.__hibanaUpdateDriverLoaded = true // the bootstrap's self-check key (a load that never announces itself gets re-injected)
  var beaconed = {}
  function report(obj) {
    var key = obj.phase + ':' + (obj.version || '')
    if (beaconed[key]) return // idempotent per round — a retry never double-posts
    beaconed[key] = true
    try { (new Image()).src = '${BASE}/_smoke/r' + '?d=' + encodeURIComponent(JSON.stringify(obj)) + '&t=' + Date.now() } catch (e) {}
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
        if (Date.now() - t0 > (deadline || 8000)) return res(false)
        setTimeout(poll, 200)
      })()
    })
  }
  waitForBridge(8000).then(function (ok) {
    if (!ok) { report({ phase: 'driver', error: 'the bridge never appeared on the island' }); return }
    var appInfo = resolve('AppInfo')
    appInfo().then(function (info) {
      var version = String((info && info.version) || '')
      if (version === '${NEXT}') {
        // ---- ROUND 2: the relaunched build N+1 --------------------------
        fetch('/api/auth/me').then(function (r) {
          report({ phase: 'round2', version: version, webRef: String((info && info.webRef) || ''), meStatus: r.status, path: location.pathname })
        }, function () {
          report({ phase: 'round2', version: version, meStatus: 0, path: location.pathname })
        })
        return
      }
      // ---- ROUND 1: build N — login, check, apply ----------------------
      // THE ACTION GUARD (S11): the bootstrap's load-retry can execute this
      // script MORE THAN ONCE (an observed run served it 3 times — 3 logins,
      // 3 checks, 3 APPLIES, 3 helpers trampling one stage dir). The report
      // map only deduped the beacons; the ACTIONS need their own window
      // flag. A fresh window (the relaunched exe's round 2) starts clean.
      if (window.__hibanaUpdateDriverActed) { report({ phase: 'driver', note: 'a retry execution skipped — the round-1 actions already ran' }); return }
      window.__hibanaUpdateDriverActed = true
      var login = resolve('Login')
      if (!login) { report({ phase: 'driver', error: 'no Login binding', version: version }); return }
      login('bench@local.test', 'localnode-fixture-password').then(function (r) {
        fetch('/api/auth/me').then(function (mr) {
          report({ phase: 'login', ok: !!(r && r.ok), meStatus: mr.status, version: version })
          var check = resolve('CheckForUpdates')
          if (!check) { report({ phase: 'driver', error: 'no CheckForUpdates binding' }); return }
          // THE BUSY-RETRY: the shell's own updateLoop checks at +10s on
          // the SAME single-flight guard — a collision retries, never fails.
          function tryCheck(attempt) {
            return check().then(null, function (e) {
              var msg = String(e && e.message || e)
              if (/already running/.test(msg) && attempt < 4) {
                return new Promise(function (r) { setTimeout(r, 2500) }).then(function () { return tryCheck(attempt + 1) })
              }
              throw e
            })
          }
          tryCheck(0).then(function (res) {
            report({ phase: 'checked', available: !!(res && res.available), latest: String((res && res.latest) || ''), current: String((res && res.current) || ''), kind: String((res && res.kind) || '') })
            var apply = resolve('ApplyUpdate')
            if (!apply) { report({ phase: 'driver', error: 'no ApplyUpdate binding' }); return }
            apply().then(function (out) {
              report({ phase: 'applied', ok: !!(out && out.ok), message: String((out && out.message) || '') })
            }, function (e) {
              report({ phase: 'applied', ok: false, message: String(e && e.message || e) })
            })
          }, function (e) { report({ phase: 'driver', error: 'check failed: ' + String(e && e.message || e) }) })
        }, function () { report({ phase: 'login', ok: !!(r && r.ok), meStatus: 0, version: version }) })
      }, function (e) {
        report({ phase: 'login', ok: false, error: String(e && e.message || e), version: version })
      })
    }, function (e) {
      report({ phase: 'driver', error: 'AppInfo failed: ' + String(e && e.message || e) })
    })
  })
})()
`

// THE S09 LESSON (RECON §11.4a): validate the EVALUATED driver string —
// what the browser parses — not the raw template text.
const evaluated = eval('`' + DRIVER_JS + '`')
new Function(evaluated) // throws on a parse error
log('driver.js validated against the evaluated template string (parse OK)')

const PAGE_TOKEN = () => `tok-${++state.logins}-${Date.now()}`

const server = createServer((req, res) => {
  const u = new URL(req.url, BASE)
  const p = u.pathname
  // the fake GitHub API (the updater's own traffic — straight HTTP)
  if (req.method === 'GET' && p === `/repos/${REPO}/releases/latest`) {
    state.apiHits++
    res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' })
    res.end(ghFixture)
    return
  }
  if (req.method === 'GET' && p === `/dl/${ZIP_NAME}`) {
    state.assetDownloads++
    res.writeHead(200, { 'Content-Type': 'application/zip', 'Content-Length': zipBytes.length })
    res.end(zipBytes)
    return
  }
  if (req.method === 'GET' && p === '/dl/checksums.txt') {
    state.checksumsDownloads++
    res.writeHead(200, { 'Content-Type': 'text/plain; charset=utf-8', 'Cache-Control': 'no-store' })
    res.end(checksumsBody)
    return
  }
  // the driver script (the island-injected harness side)
  if (req.method === 'GET' && p === '/_smoke/update-driver.js') {
    state.driverServed++
    log('driver.js served (attempt #' + state.driverServed + ')')
    res.writeHead(200, { 'Content-Type': 'application/javascript; charset=utf-8', 'Cache-Control': 'no-store' })
    res.end(DRIVER_JS)
    return
  }
  // the driver's report beacon (an image GET — no CORS)
  if (req.method === 'GET' && p === '/_smoke/r') {
    const d = u.searchParams.get('d') || ''
    try { state.reports.push(JSON.parse(decodeURIComponent(d))) } catch {}
    state.beacons.push(d.slice(0, 200))
    res.writeHead(204)
    res.end()
    return
  }
  // the fake web upstream: login + me (the real routes the Login binding
  // and the round-2 me-read drive, exactly the shapes the g1-smoke's
  // fixture and internal/api's own tests use)
  if (req.method === 'POST' && p === '/api/auth/login') {
    let body = ''
    req.on('data', (d) => { body += d })
    req.on('end', () => {
      let login = ''
      try { login = JSON.parse(body).login } catch {}
      if (!login) { res.writeHead(400); res.end('{"error":"invalid_input"}'); return }
      const tok = PAGE_TOKEN()
      state.sessions[tok] = true
      res.writeHead(200, {
        'Content-Type': 'application/json',
        'Set-Cookie': '__Host-hibana_session=' + tok + '; Path=/; Secure; HttpOnly; SameSite=Lax',
      })
      res.end('{"ok":true,"user":{"id":"u1"}}')
    })
    return
  }
  if (req.method === 'GET' && p === '/api/auth/me') {
    const ck = (req.headers.cookie || '').match(/__Host-hibana_session=([^;]+)/)
    if (ck && state.sessions[ck[1]]) {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end('{"user":{"id":"u1","email":"bench@local.test","authed":true}}')
    } else {
      res.writeHead(401, { 'Content-Type': 'application/json' })
      res.end('{"error":"unauthorized"}')
    }
    return
  }
  // Everything else (the app's own boot traffic: sync pulls, nav, …) —
  // the same honest 404 the g1-smoke's upstream answers.
  res.writeHead(404, { 'Content-Type': 'application/json' })
  res.end('{"error":"not_found"}')
})
await new Promise((r) => server.listen(UP_PORT, '127.0.0.1', r))
log(`fake release server + upstream listening on ${BASE} (fake latest = ${TAG}; the driver rides ${DRIVER_URL})`)

// ------------------------------------------------------------- the sandbox
const SANDBOX = path.join(ARTDIR, 'sandbox')
fs.rmSync(SANDBOX, { recursive: true, force: true })
fs.mkdirSync(SANDBOX, { recursive: true })
const SANDBOX_EXE = path.join(SANDBOX, 'hibana.exe')
fs.copyFileSync(EXE, SANDBOX_EXE)
fs.writeFileSync(path.join(SANDBOX, 'portable.marker'), '') // zero-byte → portable mode for EVERY launch (incl. the helper's arg-less relaunch)
const APPLOG = path.join(SANDBOX, 'app.log')
const nSha = sha256(EXE)
const nextSha = sha256(NEXT_EXE)
log(`sandbox: ${SANDBOX_EXE} (N sha256 ${nSha.slice(0, 12)}…) — the data dir will be ${path.join(SANDBOX, 'data')}`)

const child = spawn(SANDBOX_EXE, [], {
  cwd: SANDBOX,
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    HIBANA_UPDATE_API: BASE, // THE SIXTH CI-ONLY HOOK: the updater talks to the fake GitHub, never the real one
    HIBANA_SMOKE_UPDATE_DRIVER: DRIVER_URL, // THE SEVENTH: the driver injected into the island (the bridge's home origin)
    HIBANA_LOGFILE: APPLOG,
  },
  stdio: ['ignore', 'ignore', 'ignore'],
})
log(`launched build N (pid ${child.pid}) with HIBANA_UPDATE_API=${BASE} + the island driver hook`)
function readAppLog() {
  try { return fs.readFileSync(APPLOG, 'utf8') } catch { return '' }
}

// ------------------------------------------------------------- the watchdog
const started = Date.now()
const WATCHDOG_MS = 240000 // boot + login + check + apply + quit + swap + relaunch + round 2
const watchdog = setTimeout(() => {
  log('WATCHDOG: the update-path round exceeded 4 minutes — tearing down')
  finish(false, 'watchdog')
}, WATCHDOG_MS)

async function killHibana() {
  // The relaunched process is NOT our child (the helper spawned it); the
  // runner-scoped kill is the honest teardown on the isolated CI machine.
  try { execFileSync('taskkill', ['/F', '/IM', 'hibana.exe', '/T'], { stdio: 'ignore' }); log('killed hibana.exe (taskkill)') } catch { /* nothing running */ }
  try { child.kill(); } catch {}
}

let swapDiagnostics = null
let verdict = null
async function finish(ok, reason) {
  clearTimeout(watchdog)
  if (verdict) return // already finalized
  const failed = checks.filter((c) => !c.ok)
  verdict = {
    gate: 'S11 update-path (R1)',
    mechanism: 'the real bridge bindings driven on the island (the driver injected by the CI-only HIBANA_SMOKE_UPDATE_DRIVER hook; CDP impossible on the pinned stack); the updater retargeted by the CI-only HIBANA_UPDATE_API env hook',
    versions: { next: NEXT, tag: TAG },
    sandbox: SANDBOX,
    upstream: BASE,
    started: new Date(started).toISOString(),
    finished: new Date().toISOString(),
    passed: ok && failed.length === 0,
    passCount: checks.length - failed.length,
    failCount: failed.length,
    failReason: ok ? '' : (reason || ''),
    updateFlow: 'build N booted in the sandbox → the driver signed in through the real Login binding → CheckForUpdates against the fake releases/latest → ApplyUpdate (Prepare: the zip + checksums.txt verified against the fake release) → the detached helper swapped the sandbox exe in place → the relaunch booted build N+1 with the session restored',
    kanbanInstalls: "the v0.1.64/v0.1.66 Kanban installs watch hibana-kanban by design (§12 step 2) and are not this test's subject; installing the full app's installer at R1 supersedes such an install in place (same app identity, same data folder)",
    checks,
    swapDiagnostics,
    reports: state.reports,
    beacons: state.beacons,
    helperTranscript: (() => { try { return fs.readFileSync(path.join(SANDBOX, 'data', 'updates', 'update-transcript.log'), 'utf8') } catch { return '(no transcript — the helper never started)' } })(),
    appLog: readAppLog().split('\n').slice(-80),
  }
  fs.writeFileSync(path.join(ARTDIR, 'verdict.json'), JSON.stringify(verdict, null, 2))
  log(`VERDICT: ${verdict.passed ? 'PASS' : 'FAIL'} — ${verdict.passCount}/${checks.length} checks green${reason ? ' (' + reason + ')' : ''}`)
  await killHibana()
  await sleep(400)
  server.close()
  process.exit(verdict.passed ? 0 : 1)
}

child.on('exit', (code) => log(`build N exited code=${code} (the update restart — the helper takes it from here)`))

// ------------------------------------------------------------ the main flow
async function main() {
  const phase = (name) => state.reports.filter((r) => r.phase === name)

  // 1. ROUND 1: the login + the check + the apply (poll the beacons; the
  //    app quits ~1.5s after the apply resolves — the driver's page dies
  //    with it; the helper owns everything after).
  const R1_DEADLINE = Date.now() + 90000
  while (Date.now() < R1_DEADLINE) {
    await sleep(1000)
    if (phase('login').length && phase('checked').length && phase('applied').length) break
    if (phase('driver').some((r) => r.error)) break // the driver failed early — report it
  }
  const login = phase('login')[0]
  check('round 1: the Login binding round-tripped (session.bin written Go-side)',
    login?.ok === true && login?.meStatus === 200,
    JSON.stringify(login))
  const checked = phase('checked')[0]
  check('round 1: CheckForUpdates found the fake release (available, latest = the N+1 version)',
    checked?.available === true && checked?.latest === NEXT,
    JSON.stringify(checked))
  const applied = phase('applied')[0]
  check('round 1: ApplyUpdate resolved ok (the helper spawned; the restart follows)',
    applied?.ok === true,
    JSON.stringify(applied))
  if (checks.some((c) => !c.ok)) { await finish(false, 'a round-1 check failed'); return }

  // 2. THE SWAP: wait for the sandbox exe's bytes to become the N+1 build.
  //    The helper: Wait-Process (the parent exit) + a 1200ms drain + the
  //    Copy-Item + the relaunch.
  const SWAP_DEADLINE = Date.now() + 90000
  let swapped = false
  while (Date.now() < SWAP_DEADLINE) {
    await sleep(1500)
    try { if (sha256(SANDBOX_EXE) === nextSha) { swapped = true; break } } catch { /* the swap mid-write */ }
  }
  check('the swap: the sandbox exe\'s bytes are now the N+1 build (sha256 replaced in place)',
    swapped,
    swapped ? `sha256 ${nextSha.slice(0, 12)}… (was ${nSha.slice(0, 12)}…)` : 'the exe never became the N+1 bytes — the helper did not finish the swap')
  if (!swapped) {
    // THE FORENSIC RERUN (S11): the helper died silently somewhere between
    // spawn and Expand-Archive — no stage dir, no swap, no relaunch. Re-run
    // the WRITTEN helper script manually (a different parent — this Node
    // process) with stdio captured: if the manual rerun completes the swap,
    // the script is sound and the spawn-context (the CI job object / the
    // detached-process survival) is the fault; if it errors, the script is
    // the fault and the output says so. Either way the evidence lands in
    // the verdict for the record.
    const helper = path.join(SANDBOX, 'data', 'updates', 'apply-update.ps1')
    const zipStaged = path.join(SANDBOX, 'data', 'updates', ZIP_NAME)
    let rerun = { helperExists: false, ran: false }
    try { rerun.helperExists = fs.existsSync(helper); rerun.zipExists = fs.existsSync(zipStaged) } catch {}
    if (rerun.helperExists && rerun.zipExists) {
      rerun.ran = true
      const out = execFileSync('powershell.exe', [
        '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', helper,
        '-Mode', 'zip', '-Asset', zipStaged, '-Exe', SANDBOX_EXE, '-ParentPid', '0',
      ], {
        encoding: 'utf8', timeout: 60000, stdio: ['ignore', 'pipe', 'pipe'],
        // carry the smoke env so the rerun's own relaunch ALSO runs the
        // round-2 driver (the richer evidence: the swap + the boot + the
        // session check in one rerun)
        env: {
          ...process.env,
          HIBANA_BASE_URL: BASE,
          HIBANA_UPDATE_API: BASE,
          HIBANA_SMOKE_UPDATE_DRIVER: DRIVER_URL,
          HIBANA_LOGFILE: APPLOG,
        },
      }).toString()
      rerun.output = out
      log('helper manual rerun output: ' + JSON.stringify(out.slice(0, 400)))
      try { if (sha256(SANDBOX_EXE) === nextSha) { swapped = true } } catch {}
    }
    let procs = ''
    try { procs = execFileSync('tasklist', ['/FI', 'IMAGENAME eq powershell.exe', '/FO', 'CSV'], { encoding: 'utf8', timeout: 15000 }).toString() } catch (e) { procs = 'tasklist failed: ' + String(e.message) }
    log('the process table at the swap failure: ' + procs.replace(/\r?\n/g, ' | ').slice(0, 400))
    swapDiagnostics = { rerun, procs: procs.slice(0, 800), swappedAfterRerun: swapped }
  }

  // 3. ROUND 2: the relaunched build N+1 — the driver hook re-fires on the
  //    island (a fresh process = a fresh once) and the driver's round 2
  //    reports AppInfo + the authed me-read through the real chain.
  const R2_DEADLINE = Date.now() + 120000
  let round2 = null
  while (Date.now() < R2_DEADLINE) {
    await sleep(1500)
    round2 = phase('round2')[0]
    if (round2) break
  }
  check('round 2: the relaunched exe booted as build N+1 (AppInfo().version through the bridge)',
    round2?.version === NEXT,
    JSON.stringify(round2 || 'no round2 report — the relaunched driver never ran'))
  check('round 2: the session SURVIVED the update (the me-read through the real chain answered 200 with the Go jar\'s restored cookie — no re-login)',
    round2?.meStatus === 200,
    `meStatus=${round2?.meStatus}`)

  // 4. THE DATA + THE APP LOG: the data dir survived on disk; boot #2
  //    logged the new version + the session restore.
  const sessionFile = path.join(SANDBOX, 'data', 'session.bin')
  let sessionPresent = false
  try { sessionPresent = fs.existsSync(sessionFile) } catch {}
  check('the data dir survived (session.bin still present; the never-mix rule keeps it off the replace path)',
    sessionPresent, sessionFile)
  const applog = readAppLog()
  const boots = (applog.match(/hibana (\S+) \(island pin/g) || [])
  check('the app log carries BOTH boots (build N then build N+1 at the same data dir)',
    boots.length >= 2 && boots[0] !== boots[boots.length - 1],
    `boot lines: ${JSON.stringify(boots)}`)
  check('boot #2 logged the session restored (no live-session → login card → session restored)',
    /no live session/.test(applog) && /session restored/.test(applog),
    /session restored/.test(applog) ? 'both boot phases present in the log' : 'missing the session-restored line')

  // 5. THE FAKE SERVER'S OWN LEDGER: the updater actually consulted the
  //    fake GitHub + downloaded + verified both artifacts.
  check('the updater consulted the fake release server (the API fixture + the zip + the checksums)',
    state.apiHits >= 1 && state.assetDownloads >= 1 && state.checksumsDownloads >= 1,
    `apiHits=${state.apiHits} assetDownloads=${state.assetDownloads} checksumsDownloads=${state.checksumsDownloads} driverServed=${state.driverServed}`)

  await finish(true, '')
}

main().catch(async (err) => {
  log('UPDATE-PATH ERROR: ' + (err.stack || err.message || String(err)))
  log('---- app log (last 60 lines) ----')
  try { readAppLog().split('\n').slice(-60).forEach((l) => l && log('[app] ' + l)); } catch {}
  await finish(false, 'harness error: ' + (err.message || String(err)))
})
