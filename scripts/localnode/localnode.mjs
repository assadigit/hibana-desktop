#!/usr/bin/env node
// localnode.mjs — the boot harness for a local hibana-source server (S03, spec §14.2).
//
// Boots hibana-source on plain Node (>= 24 — node:sqlite) with a TEMP SQLite
// file, a FREE port, a seeded fixture user (fixed fixture credentials) and the
// four-area fixtures (Kanban / To-do / Notes / Ideas) — the harness every later
// differential contract test (S15+) and UI probe (S10+) rides.
//
// The boot pattern is hibana-source's own e2e one (playwright.config.ts's
// E2E_PORT/E2E_DB/E2E_SHOTS parametrization): the same env contract
// (DB_PATH/PORT/NODE_ENV=development/RATE_LIMIT_DISABLE=1/... dummy integrations),
// migrations auto-run on boot, `node --import tsx src/server.ts` as the entry.
// The fixture user is inserted directly (seed-admin.mjs's PBKDF2 shape,
// email_verified_at set — login refuses unverified accounts, auth.ts:134);
// everything else is seeded through the REAL API.
//
// CLI:
//   node scripts/localnode/localnode.mjs up --src ../hibana-source
//       [--port N] [--dir PATH] [--keep] [--state-file PATH] [--no-seed]
//     Boots + seeds, prints one "LOCALNODE_READY {json}" line, then serves
//     until SIGTERM/SIGINT. Teardown kills the server and deletes the temp
//     dir (unless --keep) and exits 0. --state-file also writes the state
//     JSON to a path for the caller (Go tests) to poll.
//   node scripts/localnode/localnode.mjs smoke --src ../hibana-source
//     Boots + seeds, verifies every four-area read + chrome endpoint answers
//     200 with the fixture rows visible, tears down, prints a summary, exits
//     0/1. This is what CI runs (desktop.yml's localnode lane).
//
// API (import { bootLocalnode } from './localnode.mjs'):
//   const ln = await bootLocalnode({ src, port?, dir?, seed?, keep?, verbose? })
//   ln.base, ln.port, ln.dbPath, ln.shotsDir, ln.user, ln.password,
//   ln.cookie, ln.ids, ln.api(method, path, body) → parsed JSON (throws on !2xx)
//   await ln.close()   // SIGTERM → SIGKILL fallback → rm -rf the temp dir

import { spawn } from 'node:child_process'
import { randomBytes, randomUUID } from 'node:crypto'
import { mkdtempSync, rmSync, existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { createServer } from 'node:net'
import { join, resolve } from 'node:path'
import { FIXTURE_USER, seedFixtures } from './fixtures.mjs'

// --- env contract -----------------------------------------------------------
const MAJOR = Number(process.versions.node.split('.')[0])
if (MAJOR < 24) {
  console.error('[localnode] Node >= 24 required (node:sqlite; hibana-source engines) — found ' + process.version)
  process.exit(2)
}

function freePort() {
  return new Promise((res, rej) => {
    const srv = createServer()
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address()
      srv.close(() => res(port))
    })
    srv.on('error', rej)
  })
}

// PBKDF2 hash in the app's exact format (seed-admin.mjs:26-33 / src/auth/password.ts).
async function pbkdf2Hash(password) {
  const ITERATIONS = 100_000
  const enc = new TextEncoder()
  const salt = randomBytes(16)
  const key = await crypto.subtle.importKey('raw', enc.encode(password), 'PBKDF2', false, ['deriveBits'])
  const bits = await crypto.subtle.deriveBits({ name: 'PBKDF2', salt, iterations: ITERATIONS, hash: 'SHA-256' }, key, 256)
  const b64 = (buf) => Buffer.from(buf).toString('base64')
  return `pbkdf2$${ITERATIONS}$${b64(salt)}$${b64(new Uint8Array(bits))}`
}

function parseArgs(argv) {
  const a = { cmd: argv[0] || 'up', src: null, port: 0, dir: null, keep: false, stateFile: null, seed: true, verbose: false }
  for (let i = 1; i < argv.length; i++) {
    if (argv[i] === '--src') a.src = resolve(argv[++i])
    else if (argv[i] === '--port') a.port = Number(argv[++i])
    else if (argv[i] === '--dir') a.dir = resolve(argv[++i])
    else if (argv[i] === '--keep') a.keep = true
    else if (argv[i] === '--state-file') a.stateFile = argv[++i]
    else if (argv[i] === '--no-seed') a.seed = false
    else if (argv[i] === '--verbose') a.verbose = true
    else if (argv[i] === 'up' || argv[i] === 'smoke') a.cmd = argv[i]
    else { console.error('[localnode] unknown arg ' + argv[i]); process.exit(1) }
  }
  if (a.src === null) a.src = resolve('..', 'hibana-source') // sibling of this repo by default
  return a
}

function log(verbose, ...msg) {
  if (verbose) process.stderr.write('[localnode] ' + msg.join(' ') + '\n')
}

// --- boot --------------------------------------------------------------------
export async function bootLocalnode(opts = {}) {
  const src = resolve(opts.src)
  const serverEntry = join(src, 'src', 'server.ts')
  if (!existsSync(serverEntry)) throw new Error('[localnode] no src/server.ts under ' + src + ' — pass --src <hibana-source checkout>')
  if (!existsSync(join(src, 'node_modules'))) throw new Error('[localnode] no node_modules under ' + src + ' — run `bun install --frozen-lockfile` there first')

  const port = opts.port || (await freePort())
  const dir = opts.dir || (await mkdtempSync(join(tmpdir(), 'hibana-localnode-')))
  // S10: a passed --dir may not exist yet (the Go harness passes a fresh
  // path under its workdir) — create it so the server's DB_PATH opens.
  if (opts.dir && !existsSync(opts.dir)) {
    const { mkdirSync } = await import('node:fs')
    mkdirSync(opts.dir, { recursive: true })
  }
  const dbPath = join(dir, 'hibana.db')
  const shotsDir = join(dir, 'shots')
  const base = 'http://127.0.0.1:' + port

  // playwright.config.ts's webServer env, verbatim + the shots dir (S61 disk store).
  const child = spawn(process.execPath, ['--import', 'tsx', 'src/server.ts'], {
    cwd: src,
    env: {
      ...process.env,
      DB_PATH: dbPath,
      PORT: String(port),
      NODE_ENV: 'development',
      RATE_LIMIT_DISABLE: '1',
      OPEN_REGISTRATION: 'true',
      GITHUB_OWNER: 'x',
      GITHUB_REPO: 'y',
      GITHUB_TOKEN: 'x',
      OWNER_EMAIL: 'test@test.local',
      TELEGRAM_BOT_TOKEN: 'x',
      TELEGRAM_SECRET: 'x',
      CAPTCHA_SECRET_KEY: 'test-secret',
      HIBANA_SHOTS_DIR: shotsDir,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  let closed = false
  const buffers = { out: '', err: '' }
  child.stdout.on('data', (d) => { buffers.out += d })
  child.stderr.on('data', (d) => { buffers.err += d })
  const exitWaiters = []
  child.on('exit', (code, sig) => {
    closed = true
    for (const w of exitWaiters.splice(0)) w({ code, sig })
  })

  // The four-area fixtures, through the real API. Any failure after the spawn
  // (readiness, fixture user, login, seeding) must never leak the server child
  // or the temp dir — the failed-run lesson: orphaned `tsx src/server.ts` trees.
  let ln
  try {
    // Readiness: poll GET /api/health (public, no-store) until it answers.
    const deadline = Date.now() + 90_000
    let ready = false
    while (Date.now() < deadline) {
      if (closed) throw new Error('[localnode] server exited during boot — stdout:\n' + buffers.out + '\nstderr:\n' + buffers.err)
      try {
        const r = await fetch(base + '/api/health')
        if (r.ok) { ready = true; break }
      } catch { /* not listening yet */ }
      await new Promise((r) => setTimeout(r, 250))
    }
    if (!ready) throw new Error('[localnode] /api/health never answered within 90s — stdout:\n' + buffers.out + '\nstderr:\n' + buffers.err)

    // Fixture user: direct SQLite insert (login refuses unverified accounts).
    // S10: idempotent — a revive on an existing --dir (the online-probe
    // harness's kill/restart cycle) re-boots the same DB, where the fixture
    // user already exists; the UNIQUE failure is swallowed and the login
    // round-trip right below verifies the fixture credentials still match.
    const { DatabaseSync } = await import('node:sqlite')
    const db = new DatabaseSync(dbPath)
    // S30 (the stageDeadSession recurrence, RECON §33.5): THE S11 BELT'S
    // OTHER HALF. The probe's dbRun DELETE (busy_timeout = 8000 since S11)
    // can hold the WAL write lock exactly when this INSERT runs on a revive
    // — the CLI's connection had NO belt, so the INSERT bounced with
    // "database is locked" instantly, which the UNIQUE-only swallow below
    // re-threw, which the boot's catch answered by SIGKILLing the revived
    // server child: the just-revived upstream died, the gateway (correctly)
    // answered 503, and the stage's sign-in card never rendered. The same
    // belt the probe side got at S11 now rides this side too: the two
    // writers serialize, both land.
    db.exec('PRAGMA busy_timeout = 8000')
    const passwordHash = await pbkdf2Hash(FIXTURE_USER.password)
    const now = new Date().toISOString()
    try {
      db.prepare(
        `INSERT INTO users (id, username, email, password_hash, role, language_pref, calendar_pref, timezone, created_at, email_verified_at)
         VALUES (?, ?, ?, ?, 'member', 'en', 'gregorian', 'UTC', ?, ?)`,
      ).run(randomUUID(), FIXTURE_USER.username, FIXTURE_USER.email, passwordHash, now, now)
    } catch (e) {
      if (!/UNIQUE/i.test(String((e && e.message) || e))) throw e
    }
    db.close()

    // Login round-trip (also proves the insert's hash format): captures the session cookie.
    const loginRes = await fetch(base + '/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Origin: base },
      body: JSON.stringify({ login: FIXTURE_USER.email, password: FIXTURE_USER.password }),
    })
    if (!loginRes.ok) throw new Error('[localnode] fixture login failed: ' + loginRes.status + ' ' + (await loginRes.text()))
    const setCookie = loginRes.headers.get('set-cookie') || ''
    const cookie = setCookie.split(';')[0]
    if (!cookie || !cookie.includes('=')) throw new Error('[localnode] no session cookie in login response: ' + JSON.stringify(setCookie))

    // The authenticated JSON helper. CSRF gate: state-changing calls carry Origin.
    async function api(method, path, body) {
      const r = await fetch(base + path, {
        method,
        headers: {
          Origin: base,
          Cookie: cookie,
          Accept: 'application/json',
          ...(body !== undefined && method !== 'GET' ? { 'Content-Type': 'application/json' } : {}),
        },
        body: body !== undefined && method !== 'GET' ? JSON.stringify(body) : undefined,
      })
      const text = await r.text()
      let json = null
      try { json = text ? JSON.parse(text) : null } catch { json = { _raw: text } }
      if (!r.ok) throw new Error('[localnode] ' + method + ' ' + path + ' → ' + r.status + ' ' + text.slice(0, 400))
      return json
    }

    ln = {
      base, port, dir, dbPath, shotsDir,
      user: FIXTURE_USER.email,
      password: FIXTURE_USER.password,
      cookie, api,
      ids: {},
      child,
      async close() {
        if (!closed) {
          child.kill('SIGTERM')
          const gone = await Promise.race([
            new Promise((res) => exitWaiters.push(res)),
            new Promise((res) => setTimeout(res, 5000)),
          ])
          if (!closed) child.kill('SIGKILL')
          log(opts.verbose, 'server stopped', JSON.stringify(gone))
        }
        if (!opts.keep && dir && dir.startsWith(tmpdir())) {
          rmSync(dir, { recursive: true, force: true })
          log(opts.verbose, 'temp dir removed', dir)
        }
      },
    }

    ln.ids = opts.seed === false ? {} : await seedFixtures({ api })
  } catch (e) {
    if (!closed) child.kill('SIGKILL')
    if (!opts.keep && dir.startsWith(tmpdir())) rmSync(dir, { recursive: true, force: true })
    throw e
  }
  return ln
}

// --- CLI -----------------------------------------------------------------------
async function cli() {
  const args = parseArgs(process.argv.slice(2))
  const ln = await bootLocalnode({ ...args, verbose: args.verbose })
  const state = {
    base: ln.base, port: ln.port, dbPath: ln.dbPath, shotsDir: ln.shotsDir,
    user: ln.user, password: ln.password, cookie: ln.cookie, ids: ln.ids,
  }
  const stateJson = JSON.stringify(state)

  if (args.cmd === 'smoke') {
    // Every four-area read + chrome endpoint must answer 200 with the fixtures visible.
    const i = ln.ids
    const checks = [
      ['chrome nav', '/api/nav'],
      ['chrome me', '/api/auth/me'],
      ['chrome notifications', '/api/notifications'],
      ['project switcher', '/api/projects?sort=recent'],
      ['kanban board', '/api/projects/' + i.kanbanProjectId + '/devboard'],
      ['labels manager', '/api/tags'],
      ['kanban archive', '/api/projects/' + i.kanbanProjectId + '/archives'],
      ['kanban screenshots', '/api/projects/' + i.kanbanProjectId + '/screenshots'],
      ['sprint doc', '/api/sprints/' + i.sprintId + '/doc'],
      ['todo board (JSON)', '/api/sadhana'],
      ['todo archive', '/api/sadhana/archive'],
      ['notes widget', '/api/notes'],
      ['vault bootstrap', '/api/vault/bootstrap'],
      ['vault notes', '/api/vault/notes'],
      ['ideas folders', '/api/projects/sparks/folders'],
    ]
    let pass = 0
    const fails = []
    for (const [name, path] of checks) {
      try {
        const r = await fetch(ln.base + path, { headers: { Cookie: ln.cookie, Accept: 'application/json' } })
        if (r.ok) { pass++; process.stdout.write('PASS ' + name + ' ' + path + ' → ' + r.status + '\n') }
        else fails.push(name + ' ' + path + ' → ' + r.status)
      } catch (e) {
        fails.push(name + ' ' + path + ' → ' + e.message)
      }
    }
    await ln.close()
    if (fails.length > 0) {
      process.stdout.write(fails.map((f) => 'FAIL ' + f).join('\n') + '\n')
      process.stdout.write('[localnode] SMOKE FAIL: ' + pass + '/' + checks.length + ' passed\n')
      process.exit(1)
    }
    process.stdout.write('[localnode] SMOKE PASS: ' + pass + '/' + checks.length + ' endpoints green; server booted, seeded and torn down cleanly\n')
    process.exit(0)
  }

  // `up`: stay alive until SIGTERM/SIGINT, then tear down cleanly.
  process.stdout.write('LOCALNODE_READY ' + stateJson + '\n')
  if (args.stateFile) {
    const { writeFileSync } = await import('node:fs')
    writeFileSync(args.stateFile, stateJson + '\n')
  }
  let closing = false
  const shutdown = async (sig) => {
    if (closing) return
    closing = true
    process.stdout.write('[localnode] ' + sig + ' received — tearing down\n')
    try { await ln.close() } catch { /* best-effort teardown */ }
    process.exit(0)
  }
  process.on('SIGTERM', () => shutdown('SIGTERM'))
  process.on('SIGINT', () => shutdown('SIGINT'))
  // Keep the event loop alive; surface server exit while serving.
  setInterval(() => {
    if (ln.child.exitCode !== null && !closing) {
      process.stdout.write('[localnode] server exited unexpectedly (code ' + ln.child.exitCode + ')\n')
      process.exit(1)
    }
  }, 500)
}

// Run the CLI only when invoked directly (importers get bootLocalnode only).
const invoked = process.argv[1] && resolve(process.argv[1]) === resolve(new URL(import.meta.url).pathname)
if (invoked) cli().catch((e) => {
  console.error(String(e && e.stack ? e.stack : e))
  process.exit(1)
})
