#!/usr/bin/env node
// cdp-smoke.mjs — THE Gate G1 Windows spike (spec §6.5 + §15A S07).
//
// Launches the REAL production exe with
// WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=… and drives
// it over CDP, proving the pinned Wails v2.17.0 asset-server handler
// (Assets + Middleware + Handler mount, main.go's S07 wiring) delivers:
//
//   1. THREE representative gateway pages (dashboard, project detail,
//      settings) through Lane D — the upstream HTML reaches the WebView;
//   2. ONE write (POST /api/notes) with the body BYTE-EXACT and the
//      trusted Origin (the T6 gate) — the WebView's own wails.localhost
//      origin never crosses;
//   3. ONE multipart upload (FormData with a File) — the boundary and
//      the bytes arrive upstream untouched;
//   4. ONE streamed download (/api/export/calendar.ics, chunked) — the
//      FIRST chunk is in the page's hands BEFORE the upstream produces
//      the second (no whole-body buffering in the handler chain);
//   5. ONE redirect (/timeline → 301 /reports.html) delivered as-is —
//      the WebView's follow-up hop re-enters through the asset server;
//   6. the login round-trip's Set-Cookie: captured into the GO jar (the
//      authed /api/auth/me rides it) and NEVER delivered to the WebView
//      (CDP Network sees no set-cookie on the response).
//
// The upstream is a LOCAL fake (the §16A rule: automated tests never touch
// the live workers) reachable through HIBANA_BASE_URL — the app's base
// URL override for exactly this lane. Everything the upstream observes
// (bodies, origins, boundaries, timestamps) is read back through
// GET /_smoke/state and asserted in the driver.
//
// Zero dependencies — Node 22 (global WebSocket + fetch), matching the
// repo's scripts/* discipline. Artifacts land in cdp-artifacts/:
// smoke.log (the full transcript), verdict.json (every check), and a
// screenshot per page (the G1 evidence).

import { spawn } from 'node:child_process';
import { createServer } from 'node:http';
import net from 'node:net';
import fs from 'node:fs';
import path from 'node:path';

const ARTDIR = path.resolve('cdp-artifacts');
fs.mkdirSync(ARTDIR, { recursive: true });

// ---------------------------------------------------------------- logging
const logLines = [];
function log(line) {
  const stamped = new Date().toISOString() + ' ' + line;
  logLines.push(stamped);
  console.log(line);
}
function writeArtifacts() {
  try {
    fs.writeFileSync(path.join(ARTDIR, 'smoke.log'), logLines.join('\n') + '\n');
  } catch { /* best effort */ }
}
process.on('exit', writeArtifacts);

// ---------------------------------------------------------------- helpers
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function freePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.listen(0, '127.0.0.1', () => {
      const port = s.address().port;
      s.close(() => resolve(port));
    });
    s.on('error', reject);
  });
}

function check(name, ok, detail) {
  const tag = ok ? 'PASS' : 'FAIL';
  log(`[${tag}] ${name}${detail === undefined ? '' : ' — ' + detail}`);
  checks.push({ name, ok, detail: detail ?? '' });
  return ok;
}
const checks = [];

// ------------------------------------------------------------ the upstream
// The fake hibana server: the pages, the API shapes, and the /_smoke/state
// observation endpoint. Every write records exactly what crossed the wire
// so the driver can assert the asset-server handler's contract.
const state = {
  hits: 0,
  loginBodies: [],
  loginOrigins: [],
  meHits: 0,
  meAuthed: 0,
  noteBody: null,
  noteOrigin: null,
  uploadCT: null,
  uploadBytes: null,
  icsFirstFlushAt: null,
  icsSecondWriteAt: null,
};

function startUpstream(port) {
  const server = createServer((req, res) => {
    state.hits++;
    const url = new URL(req.url, `http://127.0.0.1:${port}`);
    const p = url.pathname;

    if (req.method === 'GET' && p === '/_smoke/state') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(state));
      return;
    }

    if (p === '/api/auth/login' && req.method === 'POST') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        state.loginBodies.push(Buffer.concat(chunks).toString('utf8'));
        state.loginOrigins.push(req.headers.origin || '');
        res.writeHead(200, {
          'Content-Type': 'application/json',
          'Set-Cookie': '__Host-hibana_session=g1-cdp-token; Path=/; Secure; HttpOnly',
        });
        res.end('{"ok":true,"user":{"id":"u1","email":"bench@local.test","role":"member"}}');
      });
      return;
    }

    if (p === '/api/auth/me') {
      state.meHits++;
      const cookie = req.headers.cookie || '';
      if (cookie.includes('g1-cdp-token')) {
        state.meAuthed++;
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"user":{"id":"u1","email":"bench@local.test","role":"member"},"authed":true}');
      } else {
        res.writeHead(401, { 'Content-Type': 'application/json' });
        res.end('{"error":"unauthorized"}');
      }
      return;
    }

    if (p === '/api/notes' && req.method === 'POST') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        state.noteBody = Buffer.concat(chunks).toString('utf8');
        state.noteOrigin = req.headers.origin || '';
        res.writeHead(201, { 'Content-Type': 'application/json' });
        res.end('{"ok":true,"id":"note-cdp"}');
      });
      return;
    }

    if (p === '/api/import/obsidian' && req.method === 'POST') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        state.uploadCT = req.headers['content-type'] || '';
        state.uploadBytes = Buffer.concat(chunks);
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"ok":true,"imported":1}');
      });
      return;
    }

    if (p === '/api/export/calendar.ics') {
      // THE STREAM: two 64KiB chunks, 600ms apart, flushed as they are
      // produced — the driver proves the page holds chunk 1 before chunk
      // 2 exists (no whole-body buffering anywhere in the chain).
      res.writeHead(200, {
        'Content-Type': 'text/calendar; charset=utf-8',
        'Content-Disposition': 'attachment; filename="hibana.ics"',
      });
      const X = Buffer.alloc(64 * 1024, 0x58); // 'X'
      const Y = Buffer.alloc(64 * 1024, 0x59); // 'Y'
      res.write(X, () => {
        state.icsFirstFlushAt = Date.now();
      });
      setTimeout(() => {
        state.icsSecondWriteAt = Date.now();
        res.end(Y);
      }, 600);
      return;
    }

    if (p === '/timeline') {
      res.writeHead(301, { Location: '/reports.html' });
      res.end();
      return;
    }

    const pages = {
      '/dashboard.html': 'g1-dashboard-marker',
      '/project.html': 'g1-project-marker',
      '/settings.html': 'g1-settings-marker',
      '/reports.html': 'g1-reports-marker',
    };
    if (req.method === 'GET' && pages[p]) {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(
        `<!doctype html><html><head><meta charset="utf-8"><title>${p}</title></head>` +
          `<body><h1>${p}</h1><p>${pages[p]}</p>` +
          `<p>server_time noted; query: ${url.searchParams.toString() || '(none)'}</p></body></html>`
      );
      return;
    }

    // Everything else (the app's own boot traffic: sync pulls, nav, …)
    res.writeHead(404, { 'Content-Type': 'application/json' });
    res.end('{"error":"not_found"}');
  });
  return new Promise((resolve) => server.listen(port, '127.0.0.1', () => resolve(server)));
}

async function upstreamState() {
  const r = await fetch(`http://127.0.0.1:${UP_PORT}/_smoke/state`);
  return r.json();
}

// ------------------------------------------------------------ the CDP side
class CDP {
  constructor(wsUrl) {
    this.wsUrl = wsUrl;
    this.nextId = 1;
    this.pending = new Map();
    this.events = [];
    this.waiters = [];
    this.listeners = [];
  }
  connect() {
    return new Promise((resolve, reject) => {
      this.ws = new WebSocket(this.wsUrl);
      this.ws.onopen = () => resolve();
      this.ws.onerror = (e) => reject(new Error('cdp ws: ' + (e.message || 'error')));
      this.ws.onmessage = (ev) => this._onMessage(String(ev.data));
      this.ws.onclose = () => {};
    });
  }
  _onMessage(data) {
    let m;
    try { m = JSON.parse(data); } catch { return; }
    if (m.id && this.pending.has(m.id)) {
      const { resolve, reject } = this.pending.get(m.id);
      this.pending.delete(m.id);
      if (m.error) reject(new Error(m.error.message));
      else resolve(m.result);
      return;
    }
    if (m.method) {
      this.events.push(m);
      for (const cb of this.listeners) cb(m);
      this.waiters = this.waiters.filter((w) => !w(m));
    }
  }
  send(method, params) {
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.ws.send(JSON.stringify({ id, method, params: params || {} }));
    });
  }
  onEvent(cb) { this.listeners.push(cb); }
  waitEvent(method, timeoutMs) {
    const hit = this.events.find((e) => e.method === method);
    if (hit) {
      this.events = this.events.filter((e) => e !== hit);
      return Promise.resolve(hit.params);
    }
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        reject(new Error(`timeout waiting for CDP event ${method}`));
      }, timeoutMs);
      this.waiters.push((m) => {
        if (m.method === method) {
          clearTimeout(timer);
          resolve(m.params);
          return true;
        }
        return false;
      });
    });
  }
  close() { try { this.ws.close(); } catch {} }
}

async function waitForJsonVersion(cdpPort, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`http://127.0.0.1:${cdpPort}/json/version`);
      if (r.ok) return await r.json();
    } catch { /* not up yet */ }
    await sleep(1500);
  }
  throw new Error(`CDP endpoint never answered within ${timeoutMs}ms (the app may have failed to boot — see the exe output in smoke.log)`);
}

async function waitForPageTarget(cdpPort, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`http://127.0.0.1:${cdpPort}/json/list`);
      if (r.ok) {
        const targets = await r.json();
        const page = targets.find((t) => t.type === 'page');
        if (page) return page;
      }
    } catch { /* not up yet */ }
    await sleep(1000);
  }
  throw new Error(`no CDP page target appeared within ${timeoutMs}ms`);
}

// Runtime.evaluate an async expression in the page (main world).
async function evaluate(cdp, expression) {
  const r = await cdp.send('Runtime.evaluate', {
    expression,
    awaitPromise: true,
    returnByValue: true,
  });
  if (r.exceptionDetails) {
    throw new Error('page evaluation threw: ' + JSON.stringify(r.exceptionDetails.exception?.description || r.exceptionDetails));
  }
  return r.result?.value;
}

async function navigate(cdp, url) {
  await cdp.send('Page.navigate', { url });
  await cdp.waitEvent('Page.loadEventFired', 30000);
  await sleep(200); // post-load settle
}

async function screenshot(cdp, name) {
  const r = await cdp.send('Page.captureScreenshot', { format: 'png' });
  fs.writeFileSync(path.join(ARTDIR, name), Buffer.from(r.data, 'base64'));
}

// ------------------------------------------------------------------ main
const UP_PORT = await freePort();
const CDP_PORT = await freePort();
const BASE = `http://127.0.0.1:${UP_PORT}`;
const ORIGIN = BASE; // api.New: origin = base.String() — the trusted T6 origin

const exe = process.env.HIBANA_EXE || path.join('build', 'bin', 'hibana.exe');
if (!fs.existsSync(exe)) {
  console.error(`cdp-smoke: exe not found: ${exe}`);
  process.exit(2);
}

const upstream = await startUpstream(UP_PORT);
log(`fake upstream listening on ${BASE}`);
log(`launching ${exe} with HIBANA_BASE_URL=${BASE}, CDP port ${CDP_PORT}`);

const child = spawn(exe, [], {
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS: `--remote-debugging-port=${CDP_PORT}`,
  },
  stdio: ['ignore', 'pipe', 'pipe'],
});
let exeOut = '';
child.stdout.on('data', (d) => { exeOut += d.toString(); });
child.stderr.on('data', (d) => { exeOut += d.toString(); });
child.on('exit', (code) => log(`exe exited code=${code}`));

const started = Date.now();
const watchdog = setTimeout(() => {
  log('WATCHDOG: the smoke exceeded 8 minutes — tearing down');
  writeArtifacts();
  try { child.kill(); } catch {}
  process.exit(1);
}, 8 * 60 * 1000);

async function teardown() {
  clearTimeout(watchdog);
  try { child.kill(); } catch {}
  cdp?.close();
  await sleep(500);
  upstream.close();
}

let cdp = null;
try {
  // ---- boot ----------------------------------------------------------------
  await waitForJsonVersion(CDP_PORT, 120000);
  log(`CDP answered after ${Date.now() - started}ms`);
  const target = await waitForPageTarget(CDP_PORT, 60000);
  log(`page target: ${target.url}`);
  cdp = new CDP(target.webSocketDebuggerUrl);
  await cdp.connect();
  await cdp.send('Page.enable');
  await cdp.send('Runtime.enable');
  await cdp.send('Network.enable');

  // collect Network.responseReceived headers for the set-cookie check
  const netResponses = [];
  cdp.onEvent((m) => {
    if (m.method === 'Network.responseReceived') {
      netResponses.push(m.params.response);
    }
  });

  // ---- scenario 1: the three gateway pages ---------------------------------
  for (const [route, marker, shot] of [
    ['/dashboard.html', 'g1-dashboard-marker', 'page-dashboard.png'],
    ['/project.html?id=g1', 'g1-project-marker', 'page-project.png'],
    ['/settings.html', 'g1-settings-marker', 'page-settings.png'],
  ]) {
    const url = `http://wails.localhost${route}`;
    await navigate(cdp, url);
    const ev = await evaluate(cdp, `(async () => ({ url: location.href, body: document.body.innerText }))()`);
    check(`page ${route} loaded through Lane D`, ev.body.includes(marker), `final=${ev.url}`);
    await screenshot(cdp, shot);
  }

  // ---- scenario 2: the login round-trip (bodies + Set-Cookie capture) ------
  const loginBody = JSON.stringify({ login: 'bench@local.test', password: 'localnode-fixture-password' });
  const login = await evaluate(cdp, `(async () => {
    const r = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: ${JSON.stringify(loginBody)},
    });
    return { status: r.status, body: await r.text() };
  })()`);
  check('login POST: 200 through the asset server', login.status === 200, `status=${login.status} body=${login.body}`);

  const st1 = await upstreamState();
  check('login body byte-exact at the upstream', st1.loginBodies.includes(loginBody),
    `saw=${JSON.stringify(st1.loginBodies)}`);
  check('login carried the trusted Origin (T6)', st1.loginOrigins[0] === ORIGIN,
    `origin=${JSON.stringify(st1.loginOrigins[0])}`);

  // The authed read rides the GO-held cookie (the webview never saw one).
  const me = await evaluate(cdp, `(async () => {
    const r = await fetch('/api/auth/me');
    return { status: r.status, body: await r.text() };
  })()`);
  check('Set-Cookie captured into the Go jar (authed me)', me.status === 200 && me.body.includes('authed'),
    `status=${me.status} body=${me.body}`);

  // The login response as the WEBVIEW saw it: no set-cookie delivered.
  const loginNet = netResponses.find((r) => r.url.endsWith('/api/auth/login'));
  check('Set-Cookie removed from the delivered response',
    !!loginNet && !('set-cookie' in (loginNet.headers || {})),
    `netHeaders=${JSON.stringify(loginNet?.headers || {})}`);

  // ---- scenario 3: one write ------------------------------------------------
  const noteBody = JSON.stringify({ id: 'cdp-note', kind: 'note', content: 'written through the real WebView2 asset server' });
  const write = await evaluate(cdp, `(async () => {
    const r = await fetch('/api/notes', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: ${JSON.stringify(noteBody)},
    });
    return { status: r.status, body: await r.text() };
  })()`);
  check('write POST: 201 through the asset server', write.status === 201, `status=${write.status} body=${write.body}`);

  const st2 = await upstreamState();
  check('write body byte-exact at the upstream', st2.noteBody === noteBody, `saw=${JSON.stringify(st2.noteBody)}`);
  check('write carried the trusted Origin (T6)', st2.noteOrigin === ORIGIN, `origin=${JSON.stringify(st2.noteOrigin)}`);

  // ---- scenario 4: one multipart upload --------------------------------------
  const upload = await evaluate(cdp, `(async () => {
    const fd = new FormData();
    fd.append('mode', 'import');
    fd.append('files', new File(['# Imported note\\n\\nwritten in WebView2'], 'note-g1.md', { type: 'text/markdown' }));
    const r = await fetch('/api/import/obsidian', { method: 'POST', body: fd });
    return { status: r.status, body: await r.text() };
  })()`);
  check('multipart upload: 200 through the asset server', upload.status === 200, `status=${upload.status} body=${upload.body}`);

  const st3 = await upstreamState();
  const m = /boundary=(.+)$/.exec(st3.uploadCT || '');
  const raw = (st3.uploadBytes || Buffer.alloc(0)).toString('latin1');
  check('multipart Content-Type + boundary preserved',
    (st3.uploadCT || '').startsWith('multipart/form-data; boundary=') && !!m,
    `ct=${JSON.stringify(st3.uploadCT)}`);
  if (m) {
    const b = m[1];
    check('multipart bytes: boundary lines intact',
      raw.includes(`--${b}\r\n`) && raw.trimEnd().endsWith(`--${b}--`),
      `boundary=${b} bytes=${st3.uploadBytes.length}`);
    check('multipart bytes: the file part survived',
      raw.includes('name="files"; filename="note-g1.md"') &&
        raw.includes('# Imported note') && raw.includes('written in WebView2'));
    check('multipart bytes: the mode field survived', raw.includes('name="mode"'));
  }

  // ---- scenario 5: one streamed download -------------------------------------
  const dl = await evaluate(cdp, `(async () => {
    const r = await fetch('/api/export/calendar.ics');
    const ct = r.headers.get('content-type');
    const cd = r.headers.get('content-disposition');
    const reader = r.body.getReader();
    const first = await reader.read();
    const firstAt = Date.now();
    let total = first.value.length;
    let lastByte = first.value.length ? first.value[first.value.length - 1] : null;
    const firstByte = first.value.length ? first.value[0] : null;
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      if (value && value.length) { total += value.length; lastByte = value[value.length - 1]; }
    }
    return { status: r.status, ct, cd, firstAt, total, firstByte, lastByte, firstLen: first.value.length };
  })()`);
  const st4 = await upstreamState();
  check('download: 200 with the export headers',
    dl.status === 200 && (dl.ct || '').includes('text/calendar') && (dl.cd || '').includes('attachment'),
    `status=${dl.status} ct=${dl.ct} cd=${dl.cd}`);
  check('download: full stream byte count',
    dl.total === 128 * 1024 && dl.firstLen === 64 * 1024 && dl.firstByte === 88 && dl.lastByte === 89,
    `total=${dl.total} firstLen=${dl.firstLen} first=${dl.firstByte} last=${dl.lastByte}`);
  // THE streaming gate: the page held chunk 1 BEFORE the upstream produced
  // chunk 2 (and after the upstream actually flushed chunk 1).
  check('download: streamed, not buffered (first chunk early)',
    dl.firstAt > st4.icsFirstFlushAt && dl.firstAt < st4.icsSecondWriteAt,
    `firstAt=${dl.firstAt} flush=${st4.icsFirstFlushAt} second=${st4.icsSecondWriteAt}`);

  // ---- scenario 6: one redirect -----------------------------------------------
  const redir = await evaluate(cdp, `(async () => {
    const r = await fetch('/timeline');
    return { status: r.status, finalUrl: r.url, body: await r.text() };
  })()`);
  check('redirect: fetch followed to the target through the asset server',
    redir.status === 200 && redir.finalUrl.endsWith('/reports.html') && redir.body.includes('g1-reports-marker'),
    `status=${redir.status} final=${redir.finalUrl}`);

  await navigate(cdp, 'http://wails.localhost/timeline');
  const after = await evaluate(cdp, `(async () => ({ path: location.pathname, body: document.body.innerText }))()`);
  check('redirect: top-level navigation landed on /reports.html',
    after.path === '/reports.html' && after.body.includes('g1-reports-marker'),
    `path=${after.path}`);
  await screenshot(cdp, 'page-after-redirect.png');

  // ---- verdict -----------------------------------------------------------------
  const failed = checks.filter((c) => !c.ok);
  const verdict = {
    gate: 'G1',
    exe,
    upstream: BASE,
    cdpPort: CDP_PORT,
    started: new Date(started).toISOString(),
    finished: new Date().toISOString(),
    passed: failed.length === 0,
    passCount: checks.length - failed.length,
    failCount: failed.length,
    checks,
  };
  fs.writeFileSync(path.join(ARTDIR, 'verdict.json'), JSON.stringify(verdict, null, 2));
  log(`VERDICT: ${verdict.passed ? 'PASS' : 'FAIL'} — ${verdict.passCount}/${checks.length} checks green`);
  await teardown();
  process.exit(verdict.passed ? 0 : 1);
} catch (err) {
  log('SMOKE ERROR: ' + (err.stack || err.message || String(err)));
  if (exeOut.trim()) {
    log('---- exe output (last 4000 chars) ----');
    log(exeOut.slice(-4000));
  }
  await teardown();
  process.exit(1);
}
