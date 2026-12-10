// desktop-wake.js — the auto-sync triggers' JS half (M4 — offline-1to1 Phase
// 1: the reconnect + focus triggers, the two halves of §10's contract that
// were never built; the audit's G10+G11). The WebView's OWN events forward
// through the Go SyncWake binding into the sync loop's wake channel:
//   online → a FULL round the moment the network is back — held outbox and
//            media work converges without a Sync press (the 5-min cadence
//            stays the belt under it);
//   focus  → a full round, THROTTLED GO-SIDE to ≥30s since the last
//            completed round (this file stays stateless — the throttle's
//            clock lives beside the rounds it gates, in the loop, where every
//            round source already converges behind the serializer).
// sync-state.js's own online listener keeps its per-card live-leg resume; the
// two listeners never overlap (this one owns the QUEUE, that one the cards).
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain desktop-sync.js and
  // desktop-theme.js use (all generated + drift-controlled; the duplication
  // is by design: each controller stays independently load-order-proof).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function wake(kind) {
    var m = resolveBoundMethod('SyncWake')
    if (!m) return // not wired (tests / a shell without the loop) — the cadence belt always fires next
    try {
      Promise.resolve(m(kind)).catch(function () { /* best-effort by contract; never a page error */ })
    } catch (e) { /* the bridge's own rejection shapes never break the page */ }
  }

  // G10 — THE RECONNECT TRIGGER: the browser's own online event → a full
  // round now. The event fires once per offline→online transition; a
  // flapping link only costs cheap 304 rounds behind the loop's serializer.
  window.addEventListener('online', function () { wake('online') })

  // G11 — THE FOCUS TRIGGER: the window's own focus event (the native window
  // activating — WebView2 propagates it to the page) → a full round,
  // throttled Go-side.
  window.addEventListener('focus', function () { wake('focus') })
})()
