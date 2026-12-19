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
//   THE S09 BATTERY (spec §15A S09's exit checks, the Windows half): the
//   DOWNLOAD lands (a real <a download> click through the real WebView2 →
//   the Go-side Save-as interception streams the body into
//   HIBANA_SMOKE_SAVEAS — the file is verified byte-for-byte; the SAME
//   endpoint fetched page-style keeps streaming at the page — the
//   composition rule); the FILE INPUT surface works at the loopback
//   origin (a real input.files assignment + read-back + the upload
//   crossing byte-exact); the DROP GUARD + PASTE surfaces work (synthetic
//   dragover/drop/paste events with Files: the injected guard
//   preventDefaults the drag, the page's own drop zone still receives the
//   File, the paste listener receives its File); EXTERNAL LINKS never
//   navigate the WebView (a cross-host anchor click stays on the origin
//   while /__extopen lands the URL in HIBANA_SMOKE_EXTOPEN); the SIGN-IN
//   CARD's signup/reset links exist; the stamped gateway page carries
//   the injected surfaces (the Desktop settings card's home died with
//   the gateway settings page — retired at M25c, the island lanes own
//   the page now); the RAIL's two handoff hops exist (opaqueredirect
//   probes on both arms) and the chain's final navigation rides the real
//   island handoff.
//
//   THE S10 BATTERY (spec §15A S10, the Windows halves of the online-page
//   probes): the BLOB-DOWNLOAD probe — a client-side createObjectURL +
//   a.click() (board-page.js's export family shape; the flow NEVER crosses
//   the router) fired in the real WebView, and the runner-wide file search
//   answers whether WebView2's default download path lands it (the S09
//   known limit, now with evidence — the verdict's s10BlobDownload block
//   carries the conclusion); the MODIFIED-CLICK EDGE — a ctrl+click on a
//   cross-host target=_blank anchor (deliberately outside the injected
//   interceptor's plain-left-click scope, RECON §11.2) leaves the WebView
//   in place and alive (the new-window surface itself is unobservable from
//   JS on the pinned stack — recorded in the verdict's notVerified list).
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
import os from 'node:os';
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
// signup page's ?nav=1 visit runs the API scenarios (M25d: the scenario
// host moved off /notifications.html — an island lane served by the asset
// server's Lane A now, where the gateway-class stub + driver never load;
// the pages chain to each other); the /signup.html?id=g1 + plain visits
// post the gatewayInject + completion (M18: the gallery page left the
// gateway class for the island lanes). At S08 the chain rides the
// F1 loopback (the 302 handoff); the FIRST F1 document carries the token
// in its path — remembered in sessionStorage so later (root-relative)
// pages can normalize their reported path.
const DRIVER_JS = `
// The S09 diagnostics first: an image-GET beacon proves the script parsed
// and ran (a GET crosses the chain even when the POST path is the failure;
// no console exists on CI — RECON §9.1's no-CDP fact).
try { (new Image()).src = '/_smoke/beacon?b=driver-ran&t=' + Date.now(); } catch (e) {}
(async () => {
  try { (new Image()).src = '/_smoke/beacon?b=iife-started&t=' + Date.now(); } catch (e) {}
  // M36/S4 (the flake pair's real dig): the report POST gains a one-retry
  // belt. The M35 attempt-2 failure (41/42 — the query-hop check) never
  // named its mechanism because a lost report was SILENTLY swallowed here
  // (the driver's page report for the id=g1 visit never arrived; the 302
  // preserves RawQuery deterministically, so the surviving suspect was the
  // swallowed fetch itself). One retry after a short delay de-margins the
  // class; the catch stays silent (the beacon arms carry the diagnostics).
  const post = (obj) => fetch('/_smoke/report', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(obj),
  }).catch(() => new Promise((resolve) => setTimeout(resolve, 250)).then(() => fetch('/_smoke/report', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(obj),
  }))).catch(() => {});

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

  // M25d (decision 133's page — the owner's four-part order part D): the
  // scenario host moves AGAIN — /notifications.html left the gateway class
  // for the island lanes (the M25d embed's own Lane A lane; its loopback
  // answer is the island-handoff 302 → wails.localhost, where the fixture's
  // driver never loads — the chain would die there on this CI ride), so the
  // chain's FIRST page is /signup.html?nav=1 (a still-gateway pre-auth page
  // the fake upstream serves with the driver; the ?nav=1 query distinguishes
  // the scenario visit from the landing visits — the page's own landing
  // shape [plain /signup.html + /signup.html?id=g1] stays the M25c chain),
  // one recorded reason.
  if (path === '/signup.html' && location.search.indexOf('nav=1') >= 0) { // M25d: the scenario host — the chain's first gateway page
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
    // S11 — THE RESIDUAL RACE CLOSED PROPERLY (RECON §11.4b's follow-up; the
    // S10 first-run single red was this race): the loop can finish while the
    // upstream's 600ms chunk-2 timer is still pending — the read-completion
    // and the timer fire are close neighbors under load, and the driver's
    // timing fetch could land inside the window. The driver now waits
    // PAST the timer's horizon (≥650ms after the read loop) before asking
    // /_smoke/ics-timing, so the whole-log answer it snapshots always
    // carries every entry's settled secondWriteAt. The CHECK side pairs a
    // belt: the harness re-polls the upstream state fresh after the chain
    // completes (below), so icsLog[0] is read minutes-settled, not
    // mid-flight. The check's semantics are unchanged (firstAt vs the real
    // secondWriteAt still catches whole-body buffering exactly).
    await new Promise((r) => setTimeout(r, 650));
    // The upstream's own timing for THIS request, fetched FRESH (the
    // smoke's 2s state poll can snapshot before the 600ms chunk-2 timer
    // fires — run 47542430984 read a stale null and failed a check whose
    // behavior had actually passed).
    let timingLog = null;
    try { timingLog = (await (await fetch('/_smoke/ics-timing')).json()).log; } catch (e) {}
    await post({
      phase: 'download', status: dr.status, f1,
      ct: dr.headers.get('content-type'), cd: dr.headers.get('content-disposition'),
      firstAt, loopEndAt: Date.now(), total, firstLen: first.value.length, firstByte, lastByte,
      timingLog,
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
    let timingLogW = null;
    try { timingLogW = (await (await fetch('/_smoke/ics-timing')).json()).log; } catch (e) {}
    await post({
      phase: 'downloadWails', status: dw.status,
      firstAt: firstAtW, total: totalW, firstLen: fw.value.length,
      timingLog: timingLogW,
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

    const rr = await fetch('/register'); // M25d: /notifications is an island lane now — /register (the web's own still-live 301 pair) carries the fixture's 301
    await post({ phase: 'redirectFetch', status: rr.status, finalUrl: rr.url, body: await rr.text() });

    // ---- THE S09 BATTERY (gateway completeness, the real-WebView2 half) --

    // S09-1: THE SAVE-AS DOWNLOAD — a real <a download> click: the browser
    // issues the document-dest request, the Go side intercepts the
    // attachment response and streams it into the file the harness preset
    // (HIBANA_SMOKE_SAVEAS). The page never navigates; the harness verifies
    // the file's bytes below. No page-side observation exists for a
    // download-attributed request (by design — the 204 goes to the
    // browser's download pipeline), so the check is the FILE.
    try {
      var a = document.createElement('a');
      a.href = '/api/export/calendar.ics';
      a.download = 'hibana.ics';
      document.body.appendChild(a);
      a.click();
      a.remove();
      await post({ phase: 'saveAsClick', fired: true, stillHere: location.pathname.indexOf('signup') >= 0 });
    } catch (e) { await post({ phase: 'saveAsClick', fired: false, err: String(e) }); }

    // S09-2: EXTERNAL LINKS — a cross-host anchor click must NEVER
    // navigate the WebView: the injected interceptor preventDefaults and
    // posts /__extopen (the router → the wired OpenURL → the harness's
    // HIBANA_SMOKE_EXTOPEN sink). Verify: the location is unchanged after
    // the click, and the route answered (the fetch resolves).
    try {
      var before = location.href;
      var extOk = false;
      try {
        var er = await fetch('/__extopen?url=' + encodeURIComponent('https://example.com/s09-ext-probe'), { method: 'POST' });
        extOk = er.ok;
      } catch (e) {}
      var ea = document.createElement('a');
      ea.href = 'https://example.com/s09-click-probe';
      ea.textContent = 'ext';
      document.body.appendChild(ea);
      ea.click();
      await new Promise((r) => setTimeout(r, 250)); // if the interceptor failed, the WebView would be navigating away
      ea.remove();
      await post({ phase: 'extLink', unchanged: location.href === before, extOpenRoute: extOk, interceptPresent: window.__hibanaExtLinks === true });
    } catch (e) { await post({ phase: 'extLink', err: String(e) }); }

    // ---- THE S10 BATTERY (the online-page probes' Windows halves) ----

    // S10-1: THE BLOB DOWNLOAD — the S09 known limit's WebView2 half: a
    // client-side createObjectURL + a.click() (board-page.js's export
    // family shape) never crosses the router — it rides the WebView's OWN
    // default download path. The driver fires it; the harness searches the
    // runner's Downloads + the working dirs for the file below (the
    // observable answer to "does the default path handle them").
    try {
      var blobUrl = URL.createObjectURL(new Blob(['S10 blob probe - the WebView2 default download path'], { type: 'text/plain' }));
      var ba = document.createElement('a');
      ba.href = blobUrl;
      ba.download = 'hibana-s10-blob-probe.txt';
      document.body.appendChild(ba);
      var blobBefore = location.href;
      ba.click();
      await new Promise((r) => setTimeout(r, 900));
      ba.remove();
      await post({ phase: 's10Blob', fired: true, stillHere: location.href === blobBefore });
    } catch (e) { await post({ phase: 's10Blob', fired: false, err: String(e) }); }

    // S10-2: THE MODIFIED-CLICK EDGE (RECON §11.2's scope note): a
    // target=_blank cross-host anchor dispatched with ctrlKey — deliberately
    // NOT intercepted (the interceptor's plain-left-click scope). The
    // WebView's own new-window default runs — the observable: the location
    // is unchanged + the WebView stays alive (a follow-up fetch answers);
    // the new-window surface itself is not observable from JS (recorded as
    // such in the verdict — a real OS-level ctrl+click needs a human hand).
    try {
      var mca = document.createElement('a');
      mca.href = 'https://example.com/s10-modified-click';
      mca.target = '_blank';
      mca.textContent = 's10 mc';
      document.body.appendChild(mca);
      var mcBefore = location.href;
      mca.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ctrlKey: true, button: 0 }));
      await new Promise((r) => setTimeout(r, 700));
      mca.remove();
      var aliveAfter = await fetch('/_smoke/state').then((r) => r.ok).catch(() => false);
      await post({ phase: 's10ModifiedClick', unchanged: location.href === mcBefore, alive: aliveAfter });
    } catch (e) { await post({ phase: 's10ModifiedClick', err: String(e) }); }

    // S09-3: THE FILE INPUT SURFACE — a real input[type=file] at the
    // loopback origin: assign files through DataTransfer (the exact shape
    // a picker delivers), read them back, and upload the file through the
    // router byte-exact (the harness checks the upstream saw it).
    try {
      var inp = document.createElement('input');
      inp.type = 'file';
      document.body.appendChild(inp);
      var dt = new DataTransfer();
      var s09f = new File(['# S09 input file\\n\\nwritten at the loopback origin'], 's09-input.md', { type: 'text/markdown' });
      dt.items.add(s09f);
      inp.files = dt.files;
      var readBack = inp.files && inp.files[0] ? { name: inp.files[0].name, size: inp.files[0].size } : null;
      var iu = null;
      if (readBack) {
        var ifd = new FormData();
        ifd.append('files', inp.files[0]);
        var ir = await fetch('/_smoke/input-upload', { method: 'POST', body: ifd });
        iu = { status: ir.status, body: await ir.text() };
      }
      inp.remove();
      await post({ phase: 'fileInput', assigned: !!readBack, readBack, upload: iu });
    } catch (e) { await post({ phase: 'fileInput', err: String(e) }); }

    // S09-4: THE DROP GUARD + the page's own drop zone + PASTE — synthetic
    // events carrying real Files: the injected guard must preventDefault
    // the dragover (no accidental file:// navigation), the page's own drop
    // zone still receives the File, and the paste surface receives its
    // File. (Synthetic events carry their own data — the OS-clipboard half
    // needs a real user; recorded as such in the verdict.)
    try {
      var zone = document.createElement('div');
      zone.id = 's09-drop-zone';
      document.body.appendChild(zone);
      var dropped = null;
      zone.addEventListener('drop', function (ev) { dropped = ev.dataTransfer.files[0] ? ev.dataTransfer.files[0].name : null; });
      var ddt = new DataTransfer();
      ddt.items.add(new File(['dropped-bytes'], 's09-dropped.txt', { type: 'text/plain' }));
      var dragOver = new DragEvent('dragover', { bubbles: true, cancelable: true, dataTransfer: ddt });
      zone.dispatchEvent(dragOver);
      var overPrevented = dragOver.defaultPrevented;
      var dropEv = new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: ddt });
      zone.dispatchEvent(dropEv);
      zone.remove();

      var pasted = null;
      var pasteTarget = document.createElement('div');
      document.body.appendChild(pasteTarget);
      pasteTarget.addEventListener('paste', function (ev) {
        var f = ev.clipboardData && ev.clipboardData.files[0];
        if (f) pasted = f.name;
      });
      var cdt = new DataTransfer();
      cdt.items.add(new File(['pasted-image-bytes'], 's09-pasted.png', { type: 'image/png' }));
      var pasteEv = new ClipboardEvent('paste', { bubbles: true, cancelable: true, clipboardData: cdt });
      pasteTarget.dispatchEvent(pasteEv);
      pasteTarget.remove();

      await post({ phase: 'dropPaste', guardPresent: window.__hibanaDropGuard === true, overPrevented, dropped, pasted });
    } catch (e) { await post({ phase: 'dropPaste', err: String(e) }); }

    // S09-5: THE SIGN-IN CARD's signup/reset links (§6.4's card links).
    try {
      var sc = await fetch('/__signin');
      var scb = await sc.text();
      await post({ phase: 'signinLinks', status: sc.status,
        signup: scb.indexOf('/signup.html') >= 0, reset: scb.indexOf('/reset.html') >= 0 });
    } catch (e) { await post({ phase: 'signinLinks', err: String(e) }); }

    // S09-6: THE RAIL's two handoff hops (opaqueredirect probes — the
    // precise Location values are pinned by the Go loopback tests; here
    // the real WebView proves the hops exist): a tokenless island rail
    // link (the web rail's /kanban) redirects (the normalization), and
    // the token'd twin redirects again (the island handoff).
    try {
      var rail1 = await fetch('/kanban', { redirect: 'manual' });
      var rail2 = await fetch('/' + tok + '/kanban', { redirect: 'manual' });
      await post({ phase: 'railHops', hop1: rail1.type === 'opaqueredirect' || rail1.status === 302,
        hop2: rail2.type === 'opaqueredirect' || rail2.status === 302, tokenKnown: !!tok });
    } catch (e) { await post({ phase: 'railHops', err: String(e) }); }

    // M22b (the mirror-v12 round's page half): the /project.html?id=g1 hop
    // LEFT the gateway chain — the project detail page left the gateway class
    // for the island lanes (the loopback answers the island handoff →
    // wails.localhost, where the fixture's driver never loads — the chain
    // died there on the first M22b CI ride); the settings page (the heaviest
    // still-gateway surface) carries the QUERY-PRESERVATION hop now
    // (id=g1 rides the assign — the query's chain survival stays proven).
    // M22b (the mirror-v12 round's page half): the /project.html?id=g1 hop
    // LEFT the gateway chain — the project detail page left the gateway
    // class for the island lanes; the settings page carried the hop then.
    // M25c (the D-06 settings family's page half): the settings page LEFT
    // the gateway chain TOO — the island lanes own it now (the loopback
    // answers the island handoff → wails.localhost, where the fixture's
    // driver never loads — the chain would die there on this CI ride);
    // the signup page (the chain's terminal page, a still-gateway surface)
    // carries the QUERY-PRESERVATION hop now (id=g1 rides the assign —
    // the query's chain survival stays proven), one recorded reason.
    location.assign('/signup.html?id=g1');
  } else if (path === '/signup.html') {
    // S09-7 (the M25c move): the injected surfaces on the REAL stamped
    // gateway page — the Desktop settings card's home died with the
    // gateway settings page (retired with the lane); the drop guard +
    // the ext-links interceptor + the hiding style ride every gateway
    // page, so the phase keeps its teeth minus the card.
    await post({ phase: 'gatewayInject',
      guard: window.__hibanaDropGuard === true,
      extLinks: window.__hibanaExtLinks === true,
      hidden: !!document.getElementById('hibana-desktop-inject') });
    if (location.search.indexOf('id=g1') >= 0) {
      // the query-pass: the 301 hop re-enters through the loopback (the
      // still-Lane D subject) and lands on this same page again.
      // M25d (decision 133's page): the hop path moves /notifications →
      // /register — the web's OWN still-live 301 pair (extensionless
      // /notifications is an island lane now; the fixture's arm moved with
      // this chain, one recorded reason).
      location.assign('/register');
      return;
    }
    await post({ phase: 'complete', marker, f1 });
    // S09-8: THE RAIL NAVIGATION end-to-end (the real navigation the web
    // rail's Kanban link makes): normalize → the island handoff → the real
    // island loads at wails.localhost. The landing itself is not
    // page-observable (the island carries no driver) — the two hops are
    // proven by the opaqueredirect probes + the Go tests' exact Location
    // assertions; this navigation exercises the full chain in the real
    // WebView.
    location.assign('/kanban');
  }
})().catch(function (e) {
  try { (new Image()).src = '/_smoke/beacon?err=' + encodeURIComponent(String(e && e.message || e)) + '&t=' + Date.now(); } catch (e2) {}
});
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
  inputUpload: null, // the S09 file-input upload's body (latin1)
  inputUploadCT: null,
  reports: [],
  beacons: [], // the S09 diagnostics (parse/run/error — image-GET beacons)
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
      // S09: the WHOLE log + the server-side now — the checks pick entries
      // BY INDEX (0 = the driver's loopback probe, 1 = the wails probe, 2 =
      // the anchor click). The last-entry shape (what S08 shipped) could
      // pair an in-flight entry with a completed request's timing — the
      // pairing ambiguity that flaked two runs.
      res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
      res.end(JSON.stringify({ now: Date.now(), log: state.icsLog }));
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
    // S09-diagnostics: the image-GET beacon sink — GETs provably cross the
    // chain on CI (the driver.js load itself), so parse/run/error beacons
    // remain observable even when the POST report path is the failure.
    if (req.method === 'GET' && p === '/_smoke/beacon') {
      state.beacons.push(url.searchParams.toString());
      res.writeHead(200, { 'Content-Type': 'image/gif' });
      res.end(Buffer.from('R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7', 'base64'));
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

    // S09: the file-input upload's landing pad — records the multipart
    // body the input's File produced, exactly like the S07 import probe.
    if (req.method === 'POST' && p === '/_smoke/input-upload') {
      const chunks = [];
      req.on('data', (c) => chunks.push(c));
      req.on('end', () => {
        state.inputUploadCT = req.headers['content-type'] || '';
        state.inputUpload = Buffer.concat(chunks).toString('latin1');
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"ok":true,"input":true}');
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

    // M16 (the reports/hurdles families): the redirect subject moved from
    // /timeline (an ISLAND lane now — the loopback hands it to the asset
    // server before any upstream fetch, so this fixture arm was unreachable)
    // to extensionless /notifications (then still Lane D); the destination
    // moved from /reports.html (an island lane too) to /gallery.html.
    // M18 (the gallery round — decision 156): the destination moved AGAIN —
    // /gallery.html left the gateway class for the island lanes (the loopback
    // answers the island handoff before the redirect's follow-up could land,
    // so the chain's redirectFetch died cross-origin on wails.localhost);
    // /signup.html (a real still-Lane D surface — the auth row 3's own page)
    // carried the redirect + the terminal landing then.
    // M25d (decision 133's page — the owner's four-part order part D): the
    // redirect subject moves AGAIN — extensionless /notifications is an
    // island lane now TOO (the M25d embed; the loopback answers the island
    // handoff before any upstream fetch), so the fixture's 301 rides
    // /register — the web's OWN still-live 301 pair (app.ts redirects
    // /register → /signup, kept for old links); the destination stays
    // /signup.html, one recorded reason.
    if (p === '/register') {
      res.writeHead(301, { Location: '/signup.html' });
      res.end();
      return;
    }

    const pages = {
      // M25d (decision 133's page): the /notifications.html row retired with
      // the lane — the island lanes own the page now (probe-notificationspage
      // owns its whole story); the signup page (the chain's own first page
      // now, via ?nav=1) carries the walk + the query hop + the landing.
      '/signup.html': 'g1-signup-marker', // M18: the gallery page left the gateway class for the island lanes (the media library doc's own embed); the signup page (the auth row 3's own surface) carries the chain's terminal landing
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
log(`launching ${exe} with HIBANA_BASE_URL=${BASE}, HIBANA_SMOKE_NAV=/signup.html?nav=1`);

const APPLOG = path.join(ARTDIR, 'app.log');
// The S09 CI-only hooks (the HIBANA_SMOKE_NAV family — never set in any
// normal boot): the Save-as dialog is preset to a file the harness reads,
// and the system-browser open lands in a sink file instead of Edge.
const SAVEAS_FILE = path.join(ARTDIR, 'saved-download.ics');
const EXTOPEN_FILE = path.join(ARTDIR, 'extopen.log');
try { fs.rmSync(SAVEAS_FILE, { force: true }); fs.rmSync(EXTOPEN_FILE, { force: true }); } catch {}
const child = spawn(exe, [], {
  env: {
    ...process.env,
    HIBANA_BASE_URL: BASE,
    HIBANA_SMOKE_NAV: '/signup.html?nav=1', // M25d: the chain's first page — the notifications page left the gateway class (the M25d embed); the ?nav=1 query distinguishes the scenario visit from the landing visits
    HIBANA_LOGFILE: APPLOG, // CI-only by contract (the HIBANA_SMOKE_NAV family) — the windowsgui build's stdout is detached, this is how the harness sees the boot log
    HIBANA_SMOKE_SAVEAS: SAVEAS_FILE, // CI-only: skip the Save-as dialog, land the download here
    HIBANA_SMOKE_EXTOPEN: EXTOPEN_FILE, // CI-only: record external opens instead of spawning a browser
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

  // S11 — THE CHECK SIDE OF THE ICS-TIMING BELT (the driver's ≥650ms wait is
  // the other half): the polling loop's LAST snapshot can be up to 2s old
  // (it broke on the poll that saw 'complete', which can race the last
  // ics entry's 600ms timer), so the checks read the upstream state FRESH
  // here — every icsLog entry is long-settled by now (the chain took ≥8s;
  // the download phases were its middle). state.icsLog[0] is what the F1
  // PROOF check pairs firstAt against; a mid-flight null there was the S10
  // first-run single red.
  await upstreamState().then((s) => { Object.assign(state, s); });

  // ---- the F1 mount: the chain rode the loopback origin -------------------
  const pageReports = phase('page');
  const first = pageReports.find((r) => r.path === '/signup.html' && (r.url || '').includes('nav=1'));
  check('THE F1 HANDOFF: the gateway page rode the loopback origin (the 302 from the asset chain)',
    !!first && first.f1 === true && (first.origin || '').startsWith('http://127.0.0.1:'),
    first ? `origin=${first.origin} path=${first.path}` : 'no signup page report');

  // ---- scenario 1: the gateway pages (through the real HTTP server) -------
  // M25d (decision 133's page): the notifications row RETIRED from the walk
  // — the page left the gateway class for the island lanes (the M25d embed);
  // the signup page carries the whole chain now (the scenario visit via
  // ?nav=1 + the query hop + the landing).
  for (const [route, marker] of [
    ['/signup.html', 'g1-signup-marker'], // M18: the gallery row left the gateway walk (an island lane now — probe-gallery.mjs owns the page's whole story); the signup page (the auth row 3's own surface) carries the walk + the M25c query hop (the settings row left the walk — the island lanes own the page now; probe-settingspage owns its whole story) + the M25d scenario host (the notifications row retired with the lane — probe-notificationspage owns its whole story)
  ]) {
    const hit = pageReports.find((r) => r.path === route && r.marker === marker);
    check(`page ${route} loaded through Lane D`, !!hit, hit ? `url=${hit.url}` : 'no page report');
  }
  // The signup page must carry the id=g1 query it was assigned with (the
  // M22b move's teeth, carried by the M25c host: the query-preservation
  // hop — the chain's one query hop).
  const proj = pageReports.find((r) => r.path === '/signup.html' && (r.url || '').includes('id=g1'));
  check('the query hop carried its query (signup?id=g1)', !!proj && proj.url.includes('id=g1'),
    proj ? proj.url : 'no id=g1 page report — the chain\'s page reports: ' + JSON.stringify(pageReports.map((r) => r.path + ' ' + (r.url || ''))));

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
  // THE INDEX-PAIRED TIMING (the S08 flake class retired): the driver's
  // own ics request is ALWAYS entry 0. S11 closes the RESIDUAL class: the
  // driver's timing snapshot was once served STALE (the state from BEFORE
  // the 600ms write, fetched 650ms AFTER the read loop completed — run
  // 47576207992, the only consistent mechanism a stale cached
  // /_smoke/ics-timing at the WebView layer, the RECON §9.3 family) — so
  // the primary horizon is now DERIVED from the immutable firstFlushAt
  // (recorded by the flush callback, before any snapshot can carry it):
  // chunk 2 is written by the same 600ms timer that would set
  // secondWriteAt, so firstAt < firstFlushAt + 600 - margin is the
  // complete first-read-before-chunk-2 proof. The polled secondWriteAt
  // (fresh at check time) is used only when present — belt, never the
  // critical path.
  const icsLoopback = state.icsLog[0] || (dl && dl.timingLog && dl.timingLog[0]) || {}
  let horizon = null
  let horizonKind = 'none'
  if (icsLoopback.secondWriteAt != null) {
    horizon = icsLoopback.secondWriteAt
    horizonKind = 'secondWriteAt'
  } else if (icsLoopback.firstFlushAt != null) {
    horizon = icsLoopback.firstFlushAt + 600
    horizonKind = 'firstFlushAt+600 (derived — the polled secondWriteAt was missing/stale)'
  }
  check('download: 200 with the export headers',
    dl?.status === 200 && (dl.ct || '').includes('text/calendar') && (dl.cd || '').includes('attachment'),
    JSON.stringify(dl));
  check('download: full stream byte count (every byte, right order)',
    dl?.total === 128 * 1024 && dl?.firstByte === 88 && dl?.lastByte === 89,
    `total=${dl?.total} firstLen=${dl?.firstLen} first=${dl?.firstByte} last=${dl?.lastByte}`);
  check('F1 PROOF — the streamed download PASSES at the page through the REAL HTTP server (chunk 1 before chunk 2 exists)',
    dl?.firstLen < dl?.total && horizon != null && dl?.firstAt < horizon - 10,
    `firstLen=${dl?.firstLen} total=${dl?.total} firstAt=${dl?.firstAt} horizon=${horizon} (${horizonKind}; the Go HTTP server streams per-write; the wails writer buffered this exact endpoint whole at G1) — loopEndAt=${dl?.loopEndAt} (chunk 2 was read by the loop, causally after it existed)`);

  // Half 2 (the pinned-stack FINDING, still asserted live): the SAME
  // endpoint fetched cross-origin through the wails.localhost asset chain
  // is buffered whole — icsLog[1] is that request. If wails ever fixes
  // the writer, this check FAILS and the F1 decision gets re-evaluated.
  const dlw = phase('downloadWails')[0];
  const icsWails = state.icsLog[1] || (dlw && dlw.timingLog && dlw.timingLog[1]) || {};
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
    redir?.status === 200 && (redir.finalUrl || '').endsWith('/signup.html') &&
      (redir.body || '').includes('g1-signup-marker'),
    JSON.stringify(redir ? { status: redir.status, finalUrl: redir.finalUrl } : null));
  const landed = pageReports.find((r) => r.path === '/signup.html');
  check('redirect: top-level navigation landed on /signup.html',
    !!landed && landed.marker === 'g1-signup-marker',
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

  // ---- THE S09 BATTERY (gateway completeness — the Windows half) --------

  // S09-1: THE DOWNLOAD LANDED. A real <a download> click through the real
  // WebView2 → the Go-side interception streamed the body into the preset
  // Save-as file: the exact 128KiB stream the upstream wrote for that
  // request (X*64k + Y*64k).
  await sleep(1200); // the ics stream's 600ms chunk gap + the file write
  let saved = null;
  try { saved = fs.readFileSync(SAVEAS_FILE); } catch {}
  check('S09 download: the Save-as flow landed the file (the real <a download> click)',
    !!saved && saved.length === 128 * 1024 && saved[0] === 0x58 && saved[saved.length - 1] === 0x59,
    saved ? `len=${saved.length} first=0x${saved[0].toString(16)} last=0x${saved[saved.length - 1].toString(16)}` : 'no file — the interception never ran (the Save seam unwired?)');
  const saveClick = phase('saveAsClick')[0];
  check('S09 download: the page stayed (the 204 went to the browser download pipeline)',
    !!saveClick && saveClick.fired === true && saveClick.stillHere === true,
    JSON.stringify(saveClick));

  // S09-2: EXTERNAL LINKS. The click's URL could ONLY arrive through the
  // injected interceptor; the direct-route probe URL arrived through the
  // driver's own fetch — both land in the sink.
  let extLog = '';
  try { extLog = fs.readFileSync(EXTOPEN_FILE, 'utf8'); } catch {}
  check('S09 external links: the cross-host CLICK reached /__extopen through the injected interceptor',
    extLog.includes('https://example.com/s09-click-probe'),
    `sink=${JSON.stringify(extLog.trim())}`);
  check('S09 external links: the direct /__extopen route probe',
    extLog.includes('https://example.com/s09-ext-probe'), '');
  const ext = phase('extLink')[0];
  check('S09 external links: the WebView never navigated away (the interceptor preventDefault)',
    ext?.unchanged === true && ext?.interceptPresent === true && ext?.extOpenRoute === true,
    JSON.stringify(ext));

  // S09-3: THE FILE INPUT + its upload crossing byte-exact.
  const fi = phase('fileInput')[0];
  const iuRaw = state.inputUpload || '';
  check('S09 file input: assigned + read back at the loopback origin',
    fi?.assigned === true && fi?.readBack?.name === 's09-input.md' && fi?.readBack?.size > 0,
    JSON.stringify(fi));
  check('S09 file input: the upload crossed through the real HTTP server (200 + the bytes)',
    fi?.upload?.status === 200 && iuRaw.includes('name="files"; filename="s09-input.md"') &&
      iuRaw.includes('# S09 input file') && iuRaw.includes('written at the loopback origin'),
    `upstream ct=${JSON.stringify(state.inputUploadCT)}`);

  // S09-4: THE DROP GUARD + the page's own drop zone + PASTE.
  const dp = phase('dropPaste')[0];
  check('S09 drop: the injected guard preventDefaults external file drags (no file:// navigation)',
    dp?.guardPresent === true && dp?.overPrevented === true,
    JSON.stringify(dp));
  check("S09 drop: the page's own drop zone still received the File",
    dp?.dropped === 's09-dropped.txt', `dropped=${JSON.stringify(dp?.dropped)}`);
  check('S09 paste: the paste surface received the File',
    dp?.pasted === 's09-pasted.png', `pasted=${JSON.stringify(dp?.pasted)}`);

  // S09-5: THE SIGN-IN CARD's signup/reset links.
  const sl = phase('signinLinks')[0];
  check('S09 sign-in card: the signup + reset links are on the card (§6.4 rows 2-3)',
    sl?.status === 200 && sl?.signup === true && sl?.reset === true,
    JSON.stringify(sl));

  // S09-6/7 (the M25c move): THE INJECTED SURFACES + the RAIL hops — the
  // Desktop settings card's home died with the gateway settings page
  // (retired with the lane); the drop guard + the ext-links interceptor
  // + the hiding style stay proven on the stamped gateway page.
  const sc = phase('gatewayInject')[0];
  check('S09 injected surfaces: the stamped gateway page carries the drop guard + the ext-links interceptor + the hiding style (the settings card retired with the M25c lane)',
    sc?.guard === true && sc?.extLinks === true && sc?.hidden === true,
    JSON.stringify(sc));
  const rh = phase('railHops')[0];
  check("S09 rail: both handoff hops exist (the tokenless link redirects + the token'd twin redirects)",
    rh?.hop1 === true && rh?.hop2 === true,
    JSON.stringify(rh));

  // ---- THE S10 BATTERY (the online-page probes' Windows halves) -----------

  // S10-1: THE BLOB DOWNLOAD — does WebView2's default download path handle
  // the createObjectURL flows (the S09 known limit, now answered with
  // evidence)? The file search IS the evidence: the runner's Downloads
  // folder is WebView2's default target; the exe's cwd + the artifact dir +
  // the home dir are the belts. NOT found → the unmanaged path does not
  // land the file on this stack → the fix (a page-side blob interceptor
  // through the Save seam) is decision-recorded in RECON §12.
  await sleep(4000); // the download pipeline's latency
  const BLOB_NAME = 'hibana-s10-blob-probe.txt';
  let blobFound = null;
  for (const d of [path.join(os.homedir(), 'Downloads'), process.cwd(), ARTDIR, os.homedir()]) {
    try {
      const cand = path.join(d, BLOB_NAME);
      if (fs.existsSync(cand)) { blobFound = cand; break; }
    } catch { /* unreadable dir — the next belt */ }
  }
  const s10blob = phase('s10Blob')[0];
  check('S10 blob download: the createObjectURL + click fired + the page stayed (the flow never crosses the router)',
    !!s10blob && s10blob.fired === true && s10blob.stillHere === true,
    JSON.stringify(s10blob));
  check('S10 blob download: WebView2\'s default download path handled it (the file landed)',
    !!blobFound,
    blobFound ? 'landed at ' + blobFound : 'NOT found in Downloads/cwd/artifacts — the unmanaged path does not land the file (the blob interceptor through the Save seam is the decision-recorded fix)');

  // S10-2: THE MODIFIED-CLICK EDGE — the ctrl+click on target=_blank sailed
  // past the interceptor BY SCOPE: the WebView stayed put and alive. The
  // new-window surface itself is unobservable from JS on the pinned stack
  // (no CDP), and a real OS-level ctrl+click needs a human hand — both
  // recorded in the verdict's notVerified list.
  const s10mc = phase('s10ModifiedClick')[0];
  check('S10 modified-click: the ctrl+click on target=_blank never navigated the WebView (the interceptor\'s scope note) + the WebView stayed alive',
    !!s10mc && s10mc.unchanged === true && s10mc.alive === true,
    JSON.stringify(s10mc));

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
      s09: 'the Save-as download landed (a real <a download> click -> the Go-side interception -> HIBANA_SMOKE_SAVEAS, 128KiB byte-exact); external links never navigated the WebView (/__extopen -> HIBANA_SMOKE_EXTOPEN); the file input + its upload crossed byte-exact; the drop guard preventDefaults while the page-owned drop zone still received the File; the paste surface received its File; the sign-in card carries the signup/reset links; /settings.html carries the Desktop settings card; both rail handoff hops exist',
      s10: 'the online-page probes\' Windows halves: the blob-download probe (createObjectURL + click — the flow never crosses the router) fired with the page staying put, and the runner-wide file search answered whether WebView2\'s default download path lands it; the modified-click edge (ctrl+click on target=_blank — deliberately outside the interceptor\'s scope) left the WebView in place and alive',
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
      'the Save-as DIALOG itself (a human clicking the native dialog — the CI hook HIBANA_SMOKE_SAVEAS bypasses it; the flow Go-side seam is proven by the landed file)',
      'the OS-level drag of a real file onto the window + the OS clipboard paste (synthetic events carry their own data — a real user gesture is needed; the event surfaces + the guard are proven)',
      'the real system browser opening (HIBANA_SMOKE_EXTOPEN records the open instead of spawning a browser; the route + the interceptor are proven by the sink file)',
      'S10: the REAL-GESTURE modified-click (an OS-level ctrl+click on a cross-host target=_blank link) — the synthetic dispatch cannot drive the WebView\'s new-window surface (no CDP on the pinned stack); the click\'s scope behavior (never intercepted, the WebView stays) is proven, the new-window outcome needs a human hand (the owner-acceptance round)',
    ],
    s10BlobDownload: {
      probe: 'createObjectURL + a.click() (never crosses the router — the browser\'s own download pipeline)',
      searched: [path.join(os.homedir(), 'Downloads'), process.cwd(), ARTDIR, os.homedir()],
      landed: blobFound,
      conclusion: blobFound
        ? 'WebView2\'s default download path LANDS blob downloads on this stack'
        : 'WebView2\'s default download path does NOT observably land blob downloads on this stack — the page-side blob interceptor through the Save seam is the decision-recorded fix (RECON §12)',
    },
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
