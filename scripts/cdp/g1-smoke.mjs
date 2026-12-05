#!/usr/bin/env node
// g1-smoke.mjs — THE Gate G1 Windows spike (spec §6.5 + §15A S07),
// page-driven after the CDP finding, EXTENDED AT S08 into the F1 PROOF
// (spec §15A S07's "if F1, F1 proven the same way" — decision 30/32).
//
// WHY NOT CDP (the spec's assumed mechanism): the pinned stack makes
// WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=… IMPOSSIBLE
// — go-webview2 v1.0.22's webviewloader BLANKS that env var at package init
// (env_create.go:18 preventEnvAndRegistryOverrides — deliberate: external
// env/registry overrides must never beat the COM options), and wails v2.17.0
// exposes no additional-browser-args option (the WindowsOptions.AdditionalBrowserArgs
// workaround you find in the wild rides wails v3). So the real-mechanics
// evidence is driven FROM THE PAGES: the fake upstream serves every page of
// the chain with a driver.js that runs the scenarios INSIDE the real
// WebView2 and reports byte-level results back through the same chain.
//
// WHAT IT PROVES (all through the REAL production exe + the real WebView2):
//
//   THE S07 BATTERY (now riding the F1 transport): the page chain starts
//   at the island (wails.localhost, HIBANA_SMOKE_NAV) → the asset chain's
//   Lane D answers with the 302 HANDOFF to the loopback (the F1 mount,
//   D32) → from that hop every page, subresource and fetch rides the REAL
//   HTTP server on 127.0.0.1:<port>: three+ representative gateway pages,
//   one write + one multipart upload byte-exact with the trusted Origin
//   (T6), the login Set-Cookie round-trip into the Go jar, the 301
//   redirect both hops — all still green over the new transport;
//
//   THE F1 PROOF (S08's exit check): the streamed download PASSES at the
//   page through the real HTTP server — the page's first read resolves
//   BEFORE the upstream produces chunk 2 (firstLen < total, firstAt <
//   secondWriteAt), the thing the pinned wails v2.17.0 Windows
//   responseWriter could never deliver (RECON §9.2); and the same
//   endpoint fetched CROSS-ORIGIN through the wails.localhost chain is
//   still buffered whole (the pinned-stack fact stays asserted live — a
//   future wails fix fails that check and forces re-evaluation);
//
//   THE 304/CACHE TRANSLATION OBSERVABLE (decision 31): an upstream URL
//   answering with ETag + no Cache-Control arrives at the page with NO
//   ETag and an EXPLICIT Cache-Control (stripped + stamped Go-side);
//
//   THE TOKEN (the F1 security model): the app logs the loopback ADDRESS
//   only (never the token) — the smoke probes the real server from Node:
//   no token → the plain 404; a wrong token → the plain 404.
//
// The upstream is a LOCAL fake (the §16A rule: automated tests never touch
// the live workers) reached through HIBANA_BASE_URL; the page chain is
// started by the app's own HIBANA_SMOKE_NAV hook (main.go OnDomReady —
// one location.assign, then the 302 handoff + the pages navigate
// themselves; both env hooks are CI-only by contract, never shipped
// defaults).
//
// Zero dependencies — Node 22. Artifacts land in g1-artifacts/:
// smoke.log (the transcript incl. periodic state dumps) and verdict.json
// (every check). Screenshots are NOT capturable without CDP on this stack —
// recorded as such in the verdict (§14.5: state exactly what could not be
// verified).

import { spawn } from 'node:child_process';
import { createServer } from 'node:http';
import net from 'node:net';
import fs from 'node:fs';
import path from 'node:path';

const ARTDIR = path.resolve('g1-artifacts');
fs.mkdirSync(ARTDIR, { recursive: true });

const logLines = [];
function log(line) {
  logLines.push(new Date().toISOString() + ' ' + line);
  console.log(line);
}
function writeArtifacts() {
  try { fs.writeFileSync(path.join(ARTDIR, 'smoke.log'), logLines.join('\n') + '\n'); } catch {}
}
process.on('exit', writeArtifacts);

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function freePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.listen(0, '127.0.0.1', () => { const p = s.address().port; s.close(() => resolve(p)); });
    s.on('error', reject);
  });
}

function check(name, ok, detail) {
  log(`[${ok ? 'PASS' : 'FAIL'}] ${name}${detail === undefined ? '' : ' — ' + detail}`);
  checks.push({ name, ok, detail: detail ?? '' });
}
const checks = [];

// ------------------------------------------------------ the page-side driver
// Served as /_smoke/driver.js through Lane D (a JS asset through the
// router is itself part of the proof). Every page reports itself; the
// dashboard runs the API scenarios; the pages chain to each other; the
// /reports.html landing posts the completion. At S08 the chain rides the
// F1 loopback (the 302 handoff); the FIRST F1 document carries the token
// in its path — remembered in sessionStorage so later (root-relative)
// pages can normalize their reported path.
const DRIVER_JS = `
(async () => {
  const post = (obj) => fetch('/_smoke/report', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(obj),
  }).catch(() => {});

  // Remember the loopback token from the FIRST F1 document (the 302
  // target carries it; the following root-relative navigations do not).
  try {
    if (location.origin.startsWith('http://127.0.0.1') && !sessionStorage.getItem('lbToken')) {
      const seg = location.pathname.split('/')[1];
      if (seg) sessionStorage.setItem('lbToken', seg);
    }
  } catch (e) {}
  let tok = '';
  try { tok = sessionStorage.getItem('lbToken') || ''; } catch (e) {}
  const norm = (p) => {
    let q = p;
    if (tok && (q === '/' + tok || q.startsWith('/' + tok + '/'))) q = q.slice(tok.length + 1) || '/';
    return q;
  };

  const path = norm(location.pathname);
  const marker = document.body.getAttribute('data-marker') || '';
  const f1 = location.origin.startsWith('http://127.0.0.1');
  await post({ phase: 'page', path, marker, url: location.href, f1, origin: location.origin });

  if (path === '/dashboard.html') {
    const loginBody = JSON.stringify({ login: 'bench@local.test', password: 'localnode-fixture-password' });
    const lr = await fetch('/api/auth/login', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: loginBody,
    });
    await post({ phase: 'login', status: lr.status, body: await lr.text() });

    const mr = await fetch('/api/auth/me');
    await post({ phase: 'me', status: mr.status, body: await mr.text() });

    const noteBody = JSON.stringify({ id: 'g1-note', kind: 'note', content: 'written through the real WebView2 asset server' });
    const wr = await fetch('/api/notes', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: noteBody,
    });
    await post({ phase: 'write', status: wr.status, body: await wr.text() });

    const fd = new FormData();
    fd.append('mode', 'import');
    fd.append('files', new File(['# Imported note\\n\\nwritten in WebView2'], 'note-g1.md', { type: 'text/markdown' }));
    const ur = await fetch('/api/import/obsidian', { method: 'POST', body: fd });
    await post({ phase: 'upload', status: ur.status, body: await ur.text() });

    // THE F1 PROOF, half 1 — the streamed download through the REAL HTTP
    // server (same-origin at the loopback): the first read must resolve
    // BEFORE the upstream produces chunk 2.
    const dr = await fetch('/api/export/calendar.ics');
    const reader = dr.body.getReader();
    const first = await reader.read();
    const firstAt = Date.now();
    let total = first.value.length;
    let lastByte = first.value.length ? first.value[first.value.length - 1] : null;
    const firstByte = first.value.length ? first.value[0] : null;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (value && value.length) { total += value.length; lastByte = value[value.length - 1]; }
    }
    // The upstream's own timing for THIS request, fetched FRESH (the
    // smoke's 2s state poll can snapshot before the 600ms chunk-2 timer
    // fires — run 47542430984 read a stale null and failed a check whose
    // behavior had actually passed).
    let timing = null;
    try { timing = await (await fetch('/_smoke/ics-timing')).json(); } catch (e) {}
    await post({
      phase: 'download', status: dr.status, f1,
      ct: dr.headers.get('content-type'), cd: dr.headers.get('content-disposition'),
      firstAt, total, firstLen: first.value.length, firstByte, lastByte,
      timing,
    });

    // THE F1 PROOF, half 2 — the SAME endpoint CROSS-ORIGIN through the
    // wails.localhost asset chain (the pinned writer): still buffered
    // whole. The finding stays asserted live; a future wails fix fails
    // this and forces re-evaluation of the F1 decision.
    const dw = await fetch('http://wails.localhost/api/export/calendar.ics', { mode: 'cors' });
    const rw = dw.body.getReader();
    const fw = await rw.read();
    const firstAtW = Date.now();
    let totalW = fw.value.length;
    for (;;) {
      const { done, value } = await rw.read();
      if (done) break;
      if (value && value.length) { totalW += value.length; }
    }
    let timingW = null;
    try { timingW = await (await fetch('/_smoke/ics-timing')).json(); } catch (e) {}
    await post({
      phase: 'downloadWails', status: dw.status,
      firstAt: firstAtW, total: totalW, firstLen: fw.value.length,
      timing: timingW,
    });

    // THE 304/CACHE TRANSLATION OBSERVABLE (decision 31): the upstream
    // answers this fresh URL with an ETag and NO Cache-Control; the page
    // must observe NO ETag and an EXPLICIT Cache-Control.
    const cq = await fetch('/_smoke/cache-probe?fresh=' + Date.now() + '-' + Math.random().toString(36).slice(2));
    await post({
      phase: 'cacheProbe', status: cq.status,
      etag: cq.headers.get('etag'), cc: cq.headers.get('cache-control'),
    });

    // One hardcoded conditional on a FRESH URL (cache-proof: no cached
    // entry exists for the unique query, so the request must cross the
    // chain or fail — nothing local can answer it). The CONDITIONAL-STRIP
    // FINDING (S07): Chromium strips page-set If-None-Match at the fetch
    // boundary — asserted unchanged at the F1 origin.
    const e2 = await fetch('/_smoke/etag?probe=' + Date.now() + '-' + Math.random().toString(36).slice(2), { headers: { 'If-None-Match': '"g1-etag"' } });
    await post({ phase: 'etag', status: e2.status, body: await e2.text() });

    const rr = await fetch('/timeline');
    await post({ phase: 'redirectFetch', status: rr.status, finalUrl: rr.url, body: await rr.text() });

    location.assign('/project.html?id=g1');
  } else if (path === '/project.html') {
    location.assign('/settings.html');
  } else if (path === '/settings.html') {
    location.assign('/timeline'); // the 301 + Location through the loopback
  } else if (path === '/reports.html') {
    await post({ phase: 'complete', marker, f1 });
  }
})();
`;

// ------------------------------------------------------------ the upstream
const state = {
  hits: 0,
  paths: {}, // per-path hit counts — the S08 diagnostics: WHERE the chain stopped
  loginBodies: [],
  loginOrigins: [],
  meHits: 0,
  meAuthed: 0,
  noteBody: null,
  noteOrigin: null,
  uploadCT: null,
  uploadStr: '',
  icsLog: [], // one entry per /api/export/calendar.ics request: {firstFlushAt, secondWriteAt}
  reports: [],
  etagINM: '',
  echoCookies: [],
};

function startUpstream(port) {
  const server = createServer((req, res) => {
    state.hits++;
    const url = new URL(req.url, `http://127.0.0.1:${port}`);
    const p = url.pathname;
    state.paths[req.method + ' ' + p] = (state.paths[req.method + ' ' + p] || 0) + 1;

    if (req.method === 'GET' && p === '/_smoke/ics-timing') {
      res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
      res.end(JSON.stringify(state.icsLog[state.icsLog.length - 1] || null));
      return;
    }
    if (req.method === 'GET' && p === '/_smoke/state') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(state));
      return;
    }
    if (req.method === 'GET' && p === '/_smoke/driver.js') {
      res.writeHead(200, { 'Content-Type': 'application/javascript; charset=utf-8', 'Cache-Control': 'no-store' });
      res.end(DRIVER_JS);
      return;
    }
    if (req.method === 'GET' && p === '/_smoke/echo-cookie') {
      state.echoCookies.push(req.headers.cookie || '');
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ cookie: req.headers.cookie || '' }));
      return;
    }
    if (req.method === 'POST' && p === '/_smoke/report') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        try { state.reports.push(JSON.parse(Buffer.concat(chunks).toString('utf8'))); } catch {}
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"ok":true}');
      });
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

    if (p === '/_smoke/etag') {
    // THE 304 QUIRK PROBE (S07, unchanged): the page sends ONE conditional
    // fetch with a hardcoded If-None-Match on a FRESH query; the upstream
    // records whether the header CROSSED, answers 304 when it did, and the
    // page-side status IS the finding (Chromium strips page-set
    // conditionals at the fetch boundary — the request crosses WITHOUT
    // the header).
    state.etagINM = req.headers['if-none-match'] || '';
    if (state.etagINM === '"g1-etag"') {
      res.writeHead(304, { ETag: '"g1-etag"' });
      res.end();
    } else {
      res.writeHead(200, { 'Content-Type': 'application/json', ETag: '"g1-etag"' });
      res.end('{"etag":true}');
    }
    return;
  }

    // THE 304/CACHE TRANSLATION PROBE (S08, decision 31): an ETag with NO
    // Cache-Control — the desktop proxy must strip the validator and stamp
    // an explicit cache contract; the page observes both.
    if (p === '/_smoke/cache-probe') {
      res.writeHead(200, { 'Content-Type': 'application/json', ETag: '"s08-probe"' });
      res.end('{"cache":true}');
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
        res.end('{"ok":true,"id":"note-g1"}');
      });
      return;
    }

    if (p === '/api/import/obsidian' && req.method === 'POST') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        state.uploadCT = req.headers['content-type'] || '';
        state.uploadStr = Buffer.concat(chunks).toString('latin1');
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"ok":true,"imported":1}');
      });
      return;
    }

    if (p === '/api/export/calendar.ics') {
      // THE STREAM: two 64KiB chunks, 600ms apart — one entry in icsLog
      // per request (the loopback request first, then the cross-origin
      // wails.localhost one; ACAO lets the page read the cross-origin
      // body). The page's driver proves the loopback copy streams and the
      // wails copy buffers.
      const entry = { firstFlushAt: null, secondWriteAt: null };
      state.icsLog.push(entry);
      res.writeHead(200, {
        'Content-Type': 'text/calendar; charset=utf-8',
        'Content-Disposition': 'attachment; filename="hibana.ics"',
        'Access-Control-Allow-Origin': '*',
      });
      const X = Buffer.alloc(64 * 1024, 0x58); // 'X'
      const Y = Buffer.alloc(64 * 1024, 0x59); // 'Y'
      res.write(X, () => { entry.firstFlushAt = Date.now(); });
      setTimeout(() => { entry.secondWriteAt = Date.now(); res.end(Y); }, 600);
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
        `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>${p}</title></head>` +
          `<body data-marker="${pages[p]}"><h1>${p}</h1><p>${pages[p]}</p>` +
          `<p>query: ${url.searchParams.toString() || '(none)'}</p>` +
          `<script src="/_smoke/driver.js"></script></body></html>`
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
const phase = (name) => state.reports.filter((r) => r.phase === name);

// ------------------------------------------------------------------ main
const UP_PORT = await freePort();
const BASE = `http://127.0.0.1:${UP_PORT}`;
const ORIGIN = BASE; // api.New: origin = base.String() — the trusted T6 origin

const exe = process.env.HIBANA_EXE || path.join('build', 'bin', 'hibana.exe');
if (!fs.existsSync(exe)) {
  console.error(`g1-smoke: exe not found: ${exe}`);
  process.exit(2);
}

const upstream = await startUpstream(UP_PORT);
log(`fake upstream listening on ${BASE}`);
log(`launching ${exe} with HIBANA_BASE_URL=${BASE}, HIBANA_SMOKE_NAV=/dashboard.html`);

const APPLOG = path.join(ARTDIR, 'app.log');
const child = spawn(exe, [], {
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    HIBANA_SMOKE_NAV: '/dashboard.html',
    HIBANA_LOGFILE: APPLOG, // CI-only by contract (the HIBANA_SMOKE_NAV family) — the windowsgui build's stdout is detached, this is how the harness sees the boot log
  },
  stdio: ['ignore', 'pipe', 'pipe'],
});
function readAppLog() {
  try { return fs.readFileSync(APPLOG, 'utf8').split('\n').slice(-40).join(' | '); } catch { return '(no app log — HIBANA_LOGFILE produced nothing)'; }
}
let exeOut = '';
child.stdout.on('data', (d) => { exeOut += d.toString(); log('[exe stdout] ' + d.toString().trimEnd()); });
child.stderr.on('data', (d) => { exeOut += d.toString(); log('[exe stderr] ' + d.toString().trimEnd()); });
child.on('exit', (code) => log(`exe exited code=${code}`));

// THE F1 LOOPBACK ADDRESS: the app logs it (the TOKEN is never logged —
// the smoke's tokenless probes rely on NOT knowing it). The windowsgui
// build's stdout is detached, so the APP LOG (HIBANA_LOGFILE) is the
// source — the first F1 run's lesson.
function loopbackAddr() {
  const src = (() => { try { return fs.readFileSync(APPLOG, 'utf8'); } catch { return ''; } })();
  const m = /F1 loopback listening on (127\.0\.0\.1:\d+)/.exec(src);
  return m ? m[1] : null;
}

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
  await sleep(500);
  upstream.close();
}

let finished = false;
try {
  // ---- wait for the page chain to complete (poll the upstream state) -----
  const DEADLINE = Date.now() + 300000; // the app boot + the whole chain
  let lastDump = 0;
  while (Date.now() < DEADLINE) {
    await upstreamState().then((s) => { Object.assign(state, s); });
    if (Date.now() - lastDump > 15000) {
      lastDump = Date.now();
      log(`progress: ${state.reports.length} reports (${state.reports.map((r) => r.phase).join(',') || 'none'}), upstream paths=${JSON.stringify(state.paths)}`);
    }
    if (phase('complete').length > 0) { finished = true; break; }
    if (child.exitCode !== null && child.exitCode !== undefined) {
      throw new Error(`the exe exited early (code=${child.exitCode}) before the chain completed`);
    }
    await sleep(2000);
  }
  if (!finished) {
    throw new Error(
      `the page chain never completed within 300s — reports seen: ${JSON.stringify(state.reports)}` +
        `; login bodies: ${JSON.stringify(state.loginBodies)}; upstream paths=${JSON.stringify(state.paths)}` +
        `; app log=${readAppLog()}` +
        `; the app may have failed to boot (see the app log)`
    );
  }
  log(`page chain completed after ${Date.now() - started}ms`);

  // ---- the F1 mount: the chain rode the loopback origin -------------------
  const pageReports = phase('page');
  const dash = pageReports.find((r) => r.path === '/dashboard.html');
  check('THE F1 HANDOFF: the gateway page rode the loopback origin (the 302 from the asset chain)',
    !!dash && dash.f1 === true && (dash.origin || '').startsWith('http://127.0.0.1:'),
    dash ? `origin=${dash.origin} path=${dash.path}` : 'no dashboard page report');

  // ---- scenario 1: the gateway pages (through the real HTTP server) -------
  for (const [route, marker] of [
    ['/dashboard.html', 'g1-dashboard-marker'],
    ['/project.html', 'g1-project-marker'],
    ['/settings.html', 'g1-settings-marker'],
    ['/reports.html', 'g1-reports-marker'],
  ]) {
    const hit = pageReports.find((r) => r.path === route && r.marker === marker);
    check(`page ${route} loaded through Lane D`, !!hit, hit ? `url=${hit.url}` : 'no page report');
  }
  // The project detail page must carry the id=g1 query it was assigned with.
  const proj = pageReports.find((r) => r.path === '/project.html');
  check('project detail carried its query', !!proj && proj.url.includes('id=g1'), proj?.url || '');

  // ---- scenario 2: the login round-trip -----------------------------------
  const login = phase('login')[0];
  check('login POST: 200 through the real HTTP server', login?.status === 200, JSON.stringify(login));
  check('login body byte-exact at the upstream',
    state.loginBodies.includes(JSON.stringify({ login: 'bench@local.test', password: 'localnode-fixture-password' })),
    `saw=${JSON.stringify(state.loginBodies)}`);
  check('login carried the trusted Origin (T6)', state.loginOrigins[0] === ORIGIN,
    `origin=${JSON.stringify(state.loginOrigins[0])}`);

  const me = phase('me')[0];
  check('Set-Cookie captured into the Go jar (authed me)',
    me?.status === 200 && (me.body || '').includes('authed'), JSON.stringify(me));

  // ---- scenario 3: one write ----------------------------------------------
  const write = phase('write')[0];
  check('write POST: 201 through the real HTTP server', write?.status === 201, JSON.stringify(write));
  check('write body byte-exact at the upstream',
    state.noteBody === JSON.stringify({ id: 'g1-note', kind: 'note', content: 'written through the real WebView2 asset server' }),
    `saw=${JSON.stringify(state.noteBody)}`);
  check('write carried the trusted Origin (T6)', state.noteOrigin === ORIGIN, `origin=${JSON.stringify(state.noteOrigin)}`);

  // ---- scenario 4: one multipart upload --------------------------------------
  const upload = phase('upload')[0];
  check('multipart upload: 200 through the real HTTP server', upload?.status === 200, JSON.stringify(upload));
  const m = /boundary=(.+)$/.exec(state.uploadCT || '');
  const raw = state.uploadStr || '';
  check('multipart Content-Type + boundary preserved',
    (state.uploadCT || '').startsWith('multipart/form-data; boundary=') && !!m,
    `ct=${JSON.stringify(state.uploadCT)}`);
  if (m) {
    const b = m[1];
    check('multipart bytes: boundary lines intact',
      raw.includes(`--${b}\r\n`) && raw.trimEnd().endsWith(`--${b}--`),
      `boundary=${b} bytes=${raw.length}`);
    check('multipart bytes: the file part survived',
      raw.includes('name="files"; filename="note-g1.md"') &&
        raw.includes('# Imported note') && raw.includes('written in WebView2'));
    check('multipart bytes: the mode field survived', raw.includes('name="mode"'));
  }

  // ---- scenario 5: THE F1 PROOF — the streamed download --------------------
  // Half 1 (the PROOF): through the REAL HTTP server, the page's first
  // read resolves BEFORE the upstream produces chunk 2 — the thing the
  // wails writer could never deliver (RECON §9.2). icsLog[0] is the
  // loopback request (the driver's first download probe).
  const dl = phase('download')[0];
  const icsLoopback = (dl && dl.timing) || state.icsLog[0] || {};
  check('download: 200 with the export headers',
    dl?.status === 200 && (dl.ct || '').includes('text/calendar') && (dl.cd || '').includes('attachment'),
    JSON.stringify(dl));
  check('download: full stream byte count (every byte, right order)',
    dl?.total === 128 * 1024 && dl?.firstByte === 88 && dl?.lastByte === 89,
    `total=${dl?.total} firstLen=${dl?.firstLen} first=${dl?.firstByte} last=${dl?.lastByte}`);
  check('F1 PROOF — the streamed download PASSES at the page through the REAL HTTP server (chunk 1 before chunk 2 exists)',
    dl?.firstLen < dl?.total && dl?.firstAt < icsLoopback.secondWriteAt,
    `firstLen=${dl?.firstLen} total=${dl?.total} firstAt=${dl?.firstAt} secondWriteAt=${icsLoopback.secondWriteAt} (the Go HTTP server streams per-write; the wails writer buffered this exact endpoint whole at G1)`);

  // Half 2 (the pinned-stack FINDING, still asserted live): the SAME
  // endpoint fetched cross-origin through the wails.localhost asset chain
  // is buffered whole — icsLog[1] is that request. If wails ever fixes
  // the writer, this check FAILS and the F1 decision gets re-evaluated.
  const dlw = phase('downloadWails')[0];
  const icsWails = (dlw && dlw.timing) || state.icsLog[1] || {};
  check('FINDING — the pinned wails v2.17.0 Windows writer still buffers whole (the F1 rationale, asserted live)',
    dlw?.status === 200 && dlw?.firstLen === dlw?.total && dlw?.firstAt >= icsWails.secondWriteAt,
    `firstLen=${dlw?.firstLen} total=${dlw?.total} firstAt=${dlw?.firstAt} secondWriteAt=${icsWails.secondWriteAt} (webview/responsewriter_windows.go: bytes.Buffer, no Flusher, built at Finish)`);

  // ---- scenario 6: the 304/cache translation observable (decision 31) ------
  const cp = phase('cacheProbe')[0];
  check('the 304/cache translation observable: ETag stripped + explicit Cache-Control stamped (decision 31)',
    cp?.status === 200 && (cp.etag === null || cp.etag === '') && !!cp.cc,
    `etag=${JSON.stringify(cp?.etag)} cache-control=${JSON.stringify(cp?.cc)} (the upstream sent ETag "s08-probe" with no Cache-Control)`);

  // The conditional-header finding (S07, unchanged at the F1 origin):
  // Chromium STRIPS page-set conditional headers at the fetch API boundary.
  const et = phase('etag')[0];
  check('FINDING — page-set conditional headers never cross (Chromium strips If-None-Match at the fetch boundary)',
    et?.status === 200 && state.etagINM === '',
    `pageStatus=${et?.status} inmCrossed=${JSON.stringify(state.etagINM)} (the request crossed the chain — fresh URL, upstream saw it — but the conditional was stripped; browser-managed revalidation conditionals are the only 304 path, and the F1 proxy strips the validators so those never seed either)`);

  // ---- scenario 7: one redirect -----------------------------------------------
  const redir = phase('redirectFetch')[0];
  check('redirect: fetch followed to the target through the real HTTP server',
    redir?.status === 200 && (redir.finalUrl || '').endsWith('/reports.html') &&
      (redir.body || '').includes('g1-reports-marker'),
    JSON.stringify(redir ? { status: redir.status, finalUrl: redir.finalUrl } : null));
  const landed = pageReports.find((r) => r.path === '/reports.html');
  check('redirect: top-level navigation landed on /reports.html',
    !!landed && landed.marker === 'g1-reports-marker',
    'the 301 + Location hop re-entered through the loopback');

  // ---- scenario 8: THE TOKEN (the F1 security model, Node-side) -------------
  const lbAddr = loopbackAddr();
  check('the app logged the loopback address (the token is never logged)', !!lbAddr, lbAddr || 'no match in the exe output');
  if (lbAddr) {
    const r1 = await fetch(`http://${lbAddr}/dashboard.html`).catch((e) => null);
    const b1 = r1 ? await r1.text() : '';
    check('the token gate: no token → the plain 404 (no app hints)',
      r1?.status === 404 && b1.includes('404 page not found') && !b1.toLowerCase().includes('hibana'),
      `status=${r1?.status} body=${JSON.stringify(b1.slice(0, 60))}`);
    const r2 = await fetch(`http://${lbAddr}/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA/dashboard.html`).catch((e) => null);
    check('the token gate: a wrong token → the plain 404', r2?.status === 404, `status=${r2?.status}`);
  }

  // ---- verdict -----------------------------------------------------------------
  const failed = checks.filter((c) => !c.ok);
  const verdict = {
    gate: 'G1+S08-F1',
    mechanism: 'page-driven (CDP impossible on the pinned stack: go-webview2 v1.0.22 blanks WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS at package init — env_create.go:18 preventEnvAndRegistryOverrides; wails v2.17.0 has no additional-browser-args option)',
    exe,
    upstream: BASE,
    loopback: lbAddr,
    started: new Date(started).toISOString(),
    finished: new Date().toISOString(),
    passed: failed.length === 0,
    passCount: checks.length - failed.length,
    failCount: failed.length,
    g1Decision: 'F1 ADOPTED (S07, decision 30) — request bodies (JSON + multipart), redirects, and the Set-Cookie Go-jar capture all PASS byte-exact through the real asset-server handler; the STREAMING half FAILED (wails v2.17.0 Windows responseWriter buffers every response body in a bytes.Buffer with no http.Flusher and hands it to WebView2 only at Finish) — per spec §6.5, Fallback F1 is the adopted path',
    f1: {
      mount: 'D32 — the window boots on the island (wails.localhost, the bridge, §9.1 untouched); the asset-chain Lane D hands the WebView off with a 302 to http://127.0.0.1:<port>/<token>/<path>; from that hop every gateway page/subresource/fetch rides the REAL HTTP server; island paths at the loopback redirect back to wails.localhost (the S249 bridge lesson)',
      token: 'per-launch random path token (32 crypto/rand bytes) accepted via the path prefix or the per-launch HttpOnly cookie set by the handoff; the token is never logged (the app logs the address only)',
      proof: 'the streamed download PASSES at the page through the real HTTP server (chunk 1 before chunk 2 exists) while the SAME endpoint through the wails.localhost chain is still buffered whole — the pinned-stack finding asserted live',
      cacheTranslation: 'decision 31 observable: an upstream ETag + no Cache-Control arrives at the page with NO ETag and an explicit Cache-Control (stripped + stamped Go-side)',
    },
    findings: [
      'STREAMING (G1, S07): the pinned wails v2.17.0 Windows responseWriter buffers every response body whole (webview/responsewriter_windows.go: body *bytes.Buffer, no Flusher, response built at Finish) — re-proved live at S08 through the cross-origin wails.localhost probe (firstLen === total)',
      'F1 (S08): the same endpoint through the REAL loopback HTTP server streams — the page holds chunk 1 before chunk 2 exists (firstLen < total, firstAt < secondWriteAt) — the F1 exit proof',
      'CONDITIONAL HEADERS (G1, S07): page-set If-None-Match never crosses — Chromium strips it at the fetch boundary; combined with decision 31 (the validators stripped Go-side, explicit Cache-Control stamped), the WebView2 cache is never left to its own heuristics over the router',
      'CDP (G1, S07): WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS is blanked by go-webview2 v1.0.22 webloader init (env_create.go:18 preventEnvAndRegistryOverrides) and wails v2.17.0 has no additional-browser-args option — remote debugging is impossible on the pinned stack (the smoke is page-driven instead)',
    ],
    notVerified: [
      'screenshots — not capturable without CDP on this stack (the evidence is the byte-level reports + this log)',
      'webview-side session storage — not observable through the proxy: every upstream request carries the Go jar\'s cookie; the Set-Cookie strip is proven at the Go level (internal/gateway TestSetCookieStillCapturedUnderS08 + the loopback test)',
      'a live page-side 304 — unreachable by design now: page-set conditionals are stripped by the browser, and the F1 proxy strips the response validators so browser-generated revalidation conditionals never seed',
    ],
    checks,
    reports: state.reports,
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
  log('---- app log (HIBANA_LOGFILE, last 60 lines) ----');
  try { fs.readFileSync(APPLOG, 'utf8').split('\n').slice(-60).forEach((l) => l && log('[app] ' + l)); } catch {}
  await teardown();
  process.exit(1);
}
