// desktop-theme-settings.js — the island's settings theme-row bridge (M42/G03,
// D-206). GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by
// scripts/sync-island.mjs into frontend/dist/js/ + checksummed in
// frontend/island.checksums.json. Loaded ONLY on settings.html, right after
// the kept web controller (js/settings-page.js) + before vendor/alpine.min.js.
//
// WHY THIS FILE EXISTS: the web's theme row writes the WEB-ONLY localStorage
// key 'hibana-theme' — a key the desktop's theme system ignores BY DESIGN
// (the Go meta row ui.theme is the one source of truth, desktop-theme.js's
// own law) — so on the desktop the row was a DEAD CONTROL (M42/G03, the
// audit's honest root: dead by architecture).
//
// THE BRIDGE: the Alpine 'theme' component re-registered with the DESKTOP
// guts. 't' reads the LIVE desktop pref (the data-desktop-theme attribute);
// set(t) calls the Go SetTheme binding + flips the live document; the
// hibana:theme relay (the tray / the toolbar toggle / the Go sheet changes)
// repaints the row's active state through the reactive 't'. NO localStorage —
// the desktop pref never forks from the Go meta row.
(function () {
  'use strict'
  var html = document.documentElement
  var DARK = 'claude-dark'
  var LIGHT = 'light'

  // The bridge resolver — the same defensive chain desktop-theme.js +
  // desktop-login.js use (the duplication is by design so the bridge keeps
  // working even if the shim's internal shape ever evolves).
  function pick(root, keys) {
    var cur = root
    for (var i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    var fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    var go = window.go
    if (go && typeof go === 'object') {
      var pkgs = Object.keys(go)
      for (var p = 0; p < pkgs.length; p++) {
        fn = pick(go[pkgs[p]], ['API', name]) || pick(go[pkgs[p]], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }
  function osDark() {
    try { return matchMedia('(prefers-color-scheme: dark)').matches } catch (e) { return false }
  }
  function pref() {
    var p = html.getAttribute('data-desktop-theme')
    return p === DARK || p === LIGHT || p === 'system' ? p : 'system'
  }

  // The hydrated component instance (the relay repaints it; one listener per
  // page load — never re-registered per soft-nav hydration).
  var live = null

  window.addEventListener('alpine:init', function () {
    if (!window.Alpine || typeof window.Alpine.data !== 'function') return
    // THE BRIDGE REGISTRATION — the LAST Alpine.data('theme') before the tree
    // walk wins (the shim's drain registered the web component first; this
    // listener fires after it, before Alpine's tree walk hydrates the row).
    window.Alpine.data('theme', function () {
      return {
        t: pref(),
        resolve: function (v) {
          if (v === LIGHT) return LIGHT
          if (v === DARK || v === 'dark') return DARK
          return osDark() ? DARK : LIGHT
        },
        set: function (v) {
          if (v !== LIGHT && v !== DARK && v !== 'system') return
          this.t = v
          html.setAttribute('data-desktop-theme', v) // an explicit pick leaves 'system' only when 'system' is chosen
          html.dataset.theme = this.resolve(v)
          if (window.hibana && typeof window.hibana.paintThemeButton === 'function') window.hibana.paintThemeButton()
          // THE GO BRIDGE: persist through the meta row (the tray + the toolbar
          // toggle + the Go sheet + the next boot all read the SAME row).
          var setTheme = resolveBoundMethod('SetTheme')
          if (setTheme) {
            try { setTheme(v).catch(function () {}) } catch (e) {}
          }
        },
        init: function () {
          live = this
          html.dataset.theme = this.resolve(this.t)
        },
      }
    })
    // The relay arm: desktop-theme.js's own hibana:theme listener flips the
    // document; THIS one repaints the row's active state so the settings page
    // agrees with the tray / the toolbar / the Go sheet.
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:theme', function (payload) {
        var p = payload && typeof payload === 'object' ? (payload.pref || '') : String(payload || '')
        if (p !== DARK && p !== LIGHT && p !== 'system') p = 'system'
        if (live) live.t = p
      })
    }
  })
})()
