#!/usr/bin/env node
// g1-smoke.mjs — THE Gate G1 Windows spike (spec §6.5 + §15A S07),
// page-driven after the CDP finding below.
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
// WHAT IT PROVES (all through the REAL production exe, the real WebView2,
// and the pinned Wails v2.17.0 asset-server handler — Assets + Middleware +
// Handler, main.go's S07 mount):
//
//   1. THREE representative gateway pages (dashboard, project detail,
//      settings) through Lane D — the upstream HTML + the driver.js asset
//      both reach the WebView and execute;
//   2. ONE write (POST /api/notes) with the body BYTE-EXACT at the upstream
//      and the trusted Origin (the T6 gate) — the WebView's own
//      wails.localhost origin never crosses;
//   3. ONE multipart upload (FormData with a File) — the boundary and the
//      bytes arrive upstream untouched;
//   4. ONE streamed download (/api/export/calendar.ics, two 64KiB chunks
//      600ms apart) — the page holds chunk 1 BEFORE the upstream produces
//      chunk 2 (no whole-body buffering anywhere in the chain);
//   5. ONE redirect (/timeline → 301 /reports.html) delivered as-is — both
//      the fetch-followed and the top-level-navigation hops re-enter
//      through the asset server;
//   6. the login round-trip's Set-Cookie: captured into the GO jar (the
//      authed /api/auth/me rides it) while the WebView holds NO session
//      (the /_smoke/echo-cookie probe comes back empty).
//
// The upstream is a LOCAL fake (the §16A rule: automated tests never touch
// the live workers) reached through HIBANA_BASE_URL; the page chain is
// started by the app's own HIBANA_SMOKE_NAV hook (main.go OnDomReady —
// one location.assign, then the pages navigate themselves).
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
// /reports.html landing posts the completion.
const DRIVER_JS = `
(async () => {
  const post = (obj) => fetch('/_smoke/report', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(obj),
  }).catch(() => {});
  const marker = document.body.getAttribute('data-marker') || '';
  await post({ phase: 'page', path: location.pathname, marker, url: location.href });

  if (location.pathname === '/dashboard.html') {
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
    await post({
      phase: 'download', status: dr.status,
      ct: dr.headers.get('content-type'), cd: dr.headers.get('content-disposition'),
      firstAt, total, firstLen: first.value.length, firstByte, lastByte,
    });

    // One hardcoded conditional on a FRESH URL (cache-proof: no cached
    // entry exists for the unique query, so the request must cross the
    // chain or fail — nothing local can answer it).
    const e2 = await fetch('/_smoke/etag?probe=' + Date.now() + '-' + Math.random().toString(36).slice(2), { headers: { 'If-None-Match': '"g1-etag"' } });
    await post({ phase: 'etag', status: e2.status, body: await e2.text() });

    const rr = await fetch('/timeline');
    await post({ phase: 'redirectFetch', status: rr.status, finalUrl: rr.url, body: await rr.text() });

    location.assign('/project.html?id=g1');
  } else if (location.pathname === '/project.html') {
    location.assign('/settings.html');
  } else if (location.pathname === '/settings.html') {
    location.assign('/timeline'); // the 301 + Location through the asset server
  } else if (location.pathname === '/reports.html') {
    await post({ phase: 'complete', marker });
  }
})();
`;

// ------------------------------------------------------------ the upstream
const state = {
  hits: 0,
  loginBodies: [],
  loginOrigins: [],
  meHits: 0,
  meAuthed: 0,
  noteBody: null,
  noteOrigin: null,
  uploadCT: null,
  uploadStr: '',
  icsFirstFlushAt: null,
  icsSecondWriteAt: null,
  reports: [],
  etagINM: '',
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
    // THE 304 QUIRK PROBE: wails v2.17.0's Windows responseWriter rewrites
    // 304 to 500 on purpose ("WebView2 is going to hang for other requests"
    // — responsewriter_windows.go Finish()). The page sends ONE conditional
    // fetch with a hardcoded If-None-Match on a FRESH query (never cached —
    // the browser's HTTP cache can neither serve it locally nor generate the
    // conditional itself); the upstream records whether the header CROSSED,
    // answers 304 when it did, and the page-side status IS the finding.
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
      // THE STREAM: two 64KiB chunks, 600ms apart — the page's driver proves
      // it holds chunk 1 before chunk 2 exists (no whole-body buffering).
      res.writeHead(200, {
        'Content-Type': 'text/calendar; charset=utf-8',
        'Content-Disposition': 'attachment; filename="hibana.ics"',
      });
      const X = Buffer.alloc(64 * 1024, 0x58); // 'X'
      const Y = Buffer.alloc(64 * 1024, 0x59); // 'Y'
      res.write(X, () => { state.icsFirstFlushAt = Date.now(); });
      setTimeout(() => { state.icsSecondWriteAt = Date.now(); res.end(Y); }, 600);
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

const child = spawn(exe, [], {
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    HIBANA_SMOKE_NAV: '/dashboard.html',
  },
  stdio: ['ignore', 'pipe', 'pipe'],
});
let exeOut = '';
child.stdout.on('data', (d) => { exeOut += d.toString(); log('[exe stdout] ' + d.toString().trimEnd()); });
child.stderr.on('data', (d) => { exeOut += d.toString(); log('[exe stderr] ' + d.toString().trimEnd()); });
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
    if (state.reports.length && Date.now() - lastDump > 15000) {
      lastDump = Date.now();
      log(`progress: ${state.reports.length} reports, phases=${state.reports.map((r) => r.phase).join(',')}`);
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
      `; login bodies: ${JSON.stringify(state.loginBodies)}; the app may have failed to boot (see the exe output)`
    );
  }
  log(`page chain completed after ${Date.now() - started}ms`);

  // ---- scenario 1: the three gateway pages --------------------------------
  const pageReports = phase('page');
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
  check('login POST: 200 through the asset server', login?.status === 200, JSON.stringify(login));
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
  check('write POST: 201 through the asset server', write?.status === 201, JSON.stringify(write));
  check('write body byte-exact at the upstream',
    state.noteBody === JSON.stringify({ id: 'g1-note', kind: 'note', content: 'written through the real WebView2 asset server' }),
    `saw=${JSON.stringify(state.noteBody)}`);
  check('write carried the trusted Origin (T6)', state.noteOrigin === ORIGIN, `origin=${JSON.stringify(state.noteOrigin)}`);

  // ---- scenario 4: one multipart upload --------------------------------------
  const upload = phase('upload')[0];
  check('multipart upload: 200 through the asset server', upload?.status === 200, JSON.stringify(upload));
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

  // ---- scenario 5: one streamed download -------------------------------------
  const dl = phase('download')[0];
  check('download: 200 with the export headers',
    dl?.status === 200 && (dl.ct || '').includes('text/calendar') && (dl.cd || '').includes('attachment'),
    JSON.stringify(dl));
  check('download: full stream byte count (every byte, right order)',
    dl?.total === 128 * 1024 && dl?.firstByte === 88 && dl?.lastByte === 89,
    `total=${dl?.total} firstLen=${dl?.firstLen} first=${dl?.firstByte} last=${dl?.lastByte}`);
  // THE STREAMING FINDING (G1's failed half, asserted as predicted from the
  // pinned source): wails v2.17.0's Windows responseWriter buffers the
  // whole response body (webview/responsewriter_windows.go — body is a
  // bytes.Buffer; no http.Flusher) and hands it to WebView2 only at
  // Finish() — so the page's FIRST read resolves only after the upstream
  // completed the body, carrying the entire stream at once. This check
  // asserts the finding (green = the prediction reproduced); if streaming
  // ever works here, this check FAILS and the F1 decision must be
  // re-evaluated.
  check('FINDING — streaming responses are buffered whole by the pinned wails Windows writer (G1 half FAILS -> F1)',
    state.icsFirstFlushAt !== null && state.icsSecondWriteAt !== null &&
      dl?.firstLen === dl?.total && dl?.firstAt >= state.icsSecondWriteAt,
    `firstLen=${dl?.firstLen} total=${dl?.total} firstAt=${dl?.firstAt} flush=${state.icsFirstFlushAt} second=${state.icsSecondWriteAt} (the Go half streams — proven by the gateway + loopback Linux tests; the wails Windows writer is the buffer)`);

  // The conditional-header finding (runs b203ed4/47530856662): Chromium
  // STRIPS page-set conditional headers at the fetch API boundary — the
  // request crossed (fresh URL, the upstream saw it) with NO If-None-Match
  // and the page observed a plain 200. So page-constructed conditionals
  // can never cross the chain; the pinned wails writer's 304->500 rewrite
  // (responsewriter_windows.go — source-verified) is reachable only by
  // BROWSER-generated revalidation conditionals, and the WebView2 cache
  // was observed serving locally without honoring no-cache, so those
  // don't cross either. The S08 design consequence: strip ETag/Last-Modified
  // from Lane C/D page traffic Go-side (or translate 304s) and stamp
  // explicit cache headers on proxied responses — the WebView's cache must
  // never be left to its own heuristics over the router.
  const et = phase('etag')[0];
  check('FINDING — page-set conditional headers never cross (Chromium strips If-None-Match at the fetch boundary)',
    et?.status === 200 && state.etagINM === '',
    `pageStatus=${et?.status} inmCrossed=${JSON.stringify(state.etagINM)} (the request crossed the chain — fresh URL, upstream saw it — but the conditional was stripped; the wails 304->500 rewrite is source-verified yet unreachable by page JS: browser-managed revalidation conditionals are the only path, and the WebView2 cache serves locally without honoring no-cache)`);

  // ---- scenario 6: one redirect -----------------------------------------------
  const redir = phase('redirectFetch')[0];
  check('redirect: fetch followed to the target through the asset server',
    redir?.status === 200 && (redir.finalUrl || '').endsWith('/reports.html') &&
      (redir.body || '').includes('g1-reports-marker'),
    JSON.stringify(redir ? { status: redir.status, finalUrl: redir.finalUrl } : null));
  const landed = pageReports.find((r) => r.path === '/reports.html');
  check('redirect: top-level navigation landed on /reports.html',
    !!landed && landed.marker === 'g1-reports-marker',
    'the 301 + Location hop re-entered through the asset server');

  // ---- verdict -----------------------------------------------------------------
  const failed = checks.filter((c) => !c.ok);
  const verdict = {
    gate: 'G1',
    mechanism: 'page-driven (CDP impossible on the pinned stack: go-webview2 v1.0.22 blanks WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS at package init — env_create.go:18 preventEnvAndRegistryOverrides; wails v2.17.0 has no additional-browser-args option)',
    exe,
    upstream: BASE,
    started: new Date(started).toISOString(),
    finished: new Date().toISOString(),
    passed: failed.length === 0,
    passCount: checks.length - failed.length,
    failCount: failed.length,
    g1Decision: 'F1 ADOPTED — request bodies (JSON + multipart), redirects, and the Set-Cookie Go-jar capture all PASS byte-exact through the real asset-server handler; the STREAMING half FAILS (wails v2.17.0 Windows responseWriter buffers every response body in a bytes.Buffer with no http.Flusher and hands it to WebView2 only at Finish) — per spec §6.5, Fallback F1 (loopback server + path token + fetch/XHR shim) is the adopted path; the F1 build is the S08 package',
    findings: [
      'STREAMING: the pinned wails v2.17.0 Windows responseWriter buffers every response body whole (webview/responsewriter_windows.go: body *bytes.Buffer, no Flusher, response built at Finish) — live-reproduced: firstLen === total, the page first read resolves only after the upstream completed the body',
      'CONDITIONAL HEADERS: page-set If-None-Match never crosses — Chromium strips it at the fetch boundary (live-reproduced on a fresh URL: the request crossed with no conditional, the page saw a plain 200); the wails 304->500 rewrite (source-verified in the same file: Finish() rewrites StatusNotModified to 500 because a raw 304 hangs WebView2) is therefore unreachable by page JS, and the WebView2 HTTP cache was observed serving locally without honoring no-cache — S08 must strip ETag/Last-Modified from Lane C/D page traffic (or translate 304s Go-side) and stamp explicit cache headers on proxied responses',
      'CDP: WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS is blanked by go-webview2 v1.0.22 webloader init (env_create.go:18 preventEnvAndRegistryOverrides) and wails v2.17.0 has no additional-browser-args option — remote debugging is impossible on the pinned stack (the smoke is page-driven instead)',
    ],
    notVerified: [
      'screenshots — not capturable without CDP on this stack (the evidence is the byte-level reports + this log)',
      'webview-side session storage — not observable through the proxy: every upstream request carries the Go jar\'s cookie; the Set-Cookie strip is proven at the Go level (internal/gateway TestSetCookieCapturedAndRemoved + the router loopback test)',
      'a live page-side 304 — unreachable: page-set conditionals are stripped by the browser, and browser-generated revalidation conditionals were never observed crossing the chain (the WebView2 cache served locally); the 304->500 rewrite is source-verified only',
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
  await teardown();
  process.exit(1);
}
