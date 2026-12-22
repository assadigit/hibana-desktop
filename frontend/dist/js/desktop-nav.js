// desktop-nav.js — the rail mounter (M9, offline-1to1 Phase 4 — the chrome
// restoration, G18/D-07). hib-init.js is STRIPPED on the island (the web
// chrome wiring); this file re-owns its RAIL role through the Go bindings.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-login.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS:
//   1. The nav partial mount: fetch('/api/nav') — the chrome cache (S15's trio)
//      serves the LAST-KNOWN partial offline; a cold cache answers the honest 503
//      and the mount stays empty (the page's own state, never fabricated). Every
//      [data-nav] host's innerHTML + the aria-busy strip + the i18n re-apply.
//   2. The account chip [data-user]: fetch('/api/auth/me') (the chrome cache —
//      the same offline-serve law) → the avatar + the name; the avatar <img> is a
//      Lane C asset — onerror removes it so the letter tile stands (the web's
//      own fallback is a broken img; the tile is the honest desktop shape).
//      The owner row [data-admin-link] unhides for role === 'owner' (the S90
//      fidelity — the row's /admin.html stays the blocked page, D-08).
//   3. The attention badge: fetch('/api/notifications') (the chrome cache) →
//      {count, notifications} → the urgent/warning/info severities derived
//      client-side (the counts=1 twin) → the chip's corner pill + the menu
//      row's pill + the smart deep-link, hib-init's own paint carried over.
//   4. [data-logout]: the Go Logout binding → location.reload() (the
//      desktop-logout.js flow's twin, NO confirm — the web rail's own contract;
//      the reload re-serves with data-desktop-authed="false" → the login gate).
//   5. [data-cmdk-open]: window.hibanaCmdK.open() — command-palette.js's own
//      API (the search button's contract).
//   6. The rail's current-page marking (aria-current — hib-init's norm twin).
// [data-theme-toggle] is deliberately NOT wired here: desktop-theme.js's
// delegated law owns every [data-theme-toggle] + .theme-floater surface; the
// icon paints through app.js's own paintThemeButton (the kept web shell).
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain every desktop-owned
  // controller uses (all generated + drift-controlled; the duplication is
  // by design: each controller stays independently load-order-proof).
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

  var t = function (key, fb) {
    try {
      var v = window.hibanaI18n && window.hibanaI18n.t ? window.hibanaI18n.t(key) : null
      return (v && v !== key) ? v : fb
    } catch (e) { return fb }
  }
  var isFA = function () {
    try {
      return (window.hibanaI18n && window.hibanaI18n.lang && window.hibanaI18n.lang()) === 'fa' || document.documentElement.lang === 'fa'
    } catch (e) { return false }
  }
  var faNum = function (v) { return String(v).replace(/[0-9]/g, function (d) { return '۰۱۲۳۴۵۶۷۸۹'[+d] }) }
  var pillText = function (n) { return n > 99 ? '99+' : (isFA() ? faNum(n) : String(n)) }

  function applyI18n() {
    try { if (window.hibanaI18n && typeof window.hibanaI18n.apply === 'function') window.hibanaI18n.apply() } catch (e) {}
  }
  function paintThemeIcons() {
    // app.js's paintThemeButton (the kept web shell) paints [data-theme-toggle]
    // with the live look; guarded for the pre-i18n moment.
    try { if (window.hibana && typeof window.hibana.paintThemeButton === 'function') window.hibana.paintThemeButton() } catch (e) {}
  }

  // ---- the badge (hib-init's wireNotifBadge paint, the counts derived from the
  //      full list the chrome cache serves — the ?counts=1 twin's shape) -------
  function paintBadge(count, urgent, warning) {
    var sev = urgent > 0 ? 'urgent' : warning > 0 ? 'warning' : 'info'
    var chip = document.querySelector('.rail-user-chip')
    if (chip) {
      var badge = chip.querySelector('.chip-notif-badge')
      if (count > 0) {
        if (!badge) {
          badge = document.createElement('span')
          badge.className = 'chip-notif-badge'
          badge.setAttribute('aria-hidden', 'true')
          chip.appendChild(badge)
        }
        badge.className = 'chip-notif-badge chip-notif-' + sev
        badge.textContent = pillText(count)
      } else if (badge) badge.remove()
      var base = t('nav.accountHint', 'Account menu')
      chip.setAttribute('aria-label', count > 0
        ? t('notif.needsAttention', '{n} needing attention').split('{n}').join(pillText(count)) + ' — ' + base
        : base)
    }
    var row = document.querySelector('.user-menu-item[data-notif-row]')
    if (row) {
      var pill = row.querySelector('.menu-count-pill')
      if (count > 0) {
        if (!pill) {
          pill = document.createElement('span')
          pill.className = 'menu-count-pill'
          pill.setAttribute('aria-hidden', 'true')
          row.appendChild(pill)
        }
        pill.className = 'menu-count-pill menu-count-' + sev
        pill.textContent = pillText(count)
      } else if (pill) pill.remove()
      row.setAttribute('href', count > 0 ? ('/notifications.html#' + sev) : '/notifications.html')
    }
  }

  function fetchNotifCounts() {
    fetch('/api/notifications', { credentials: 'same-origin' }).then(function (r) {
      return r.ok ? r.json() : null
    }).then(function (d) {
      if (!d || typeof d.count !== 'number') return
      var urgent = 0, warning = 0
      var list = Array.isArray(d.notifications) ? d.notifications : []
      for (var i = 0; i < list.length; i++) {
        if (list[i] && list[i].severity === 'urgent') urgent++
        else if (list[i] && list[i].severity === 'warning') warning++
      }
      paintBadge(d.count, urgent, warning)
    }).catch(function () { /* the chrome cache's own failure is the page's truth */ })
  }

  // ---- the account chip (the me chrome cache — the avatar + name + role) -------
  function fillUser() {
    fetch('/api/auth/me', { credentials: 'same-origin' }).then(function (r) {
      return r.ok ? r.json() : null
    }).then(function (body) {
      if (!body || !body.user) return
      var u = body.user
      if (u.role === 'owner') {
        document.querySelectorAll('[data-admin-link], [data-owner-tools]').forEach(function (el) { el.hidden = false })
      }
      var userEl = document.querySelector('[data-user]')
      if (!userEl) return
      var name = u.username || u.email || ''
      userEl.textContent = ''
      var avatar = document.createElement('span')
      avatar.className = 'avatar'
      if (u.avatar_path) {
        // M40/S2 (the identity caching law): version-stamped by the stored
        // path's basename — every upload writes a NEW path, so a fresh upload
        // still shows on the next render while the WebView2 cache holds each
        // generation (the Date.now() stamp retired: it forced a fresh
        // localnode→wire fetch on EVERY page load).
        var v = u.avatar_path.split('/').pop() || ''
        var img = document.createElement('img')
        img.src = /^[A-Za-z0-9._-]+$/.test(v) ? '/api/settings/avatar/file?v=' + v : '/api/settings/avatar/file'
        img.alt = ''
        img.decoding = 'async'
        img.onerror = function () { if (img.parentNode) img.parentNode.removeChild(img) }
        avatar.appendChild(img)
      } else {
        avatar.textContent = (name[0] || '?').toUpperCase()
      }
      var label = document.createElement('span')
      label.className = 'user-name'
      label.textContent = name
      userEl.appendChild(avatar)
      userEl.appendChild(label)
    }).catch(function () { /* offline + cold cache: the chip stays minimal */ })
  }

  // ---- the current-page marking (hib-init's norm twin) -------------------------
  function markCurrent() {
    var norm = function (p) {
      var b = p && p.indexOf('.html') === p.length - 5 ? p.slice(0, -5) : (p || '')
      if (b === '/app' || b === '/dashboard') return '/dashboard'
      if (b === '/project') return '/projects'
      if (b === '/sadhana') return '/to-do-list'
      return b
    }
    var here = norm(location.pathname)
    document.querySelectorAll('.rail .rail-primary a').forEach(function (a) {
      if (norm(a.getAttribute('href') || '') === here) a.setAttribute('aria-current', 'page')
    })
  }

  // ---- the rail wiring (the partial is in the DOM now) --------------------------
  function wireRail() {
    document.querySelectorAll('[data-logout]').forEach(function (b) {
      b.addEventListener('click', function (e) {
        e.preventDefault()
        var logout = resolveBoundMethod('Logout')
        if (!logout) return
        Promise.resolve(logout()).then(function () { window.location.reload() }).catch(function () {})
      })
    })
    document.querySelectorAll('[data-cmdk-open]').forEach(function (b) {
      b.addEventListener('click', function (e) {
        e.preventDefault()
        if (window.hibanaCmdK && typeof window.hibanaCmdK.open === 'function') window.hibanaCmdK.open()
      })
    })
    paintThemeIcons()
    markCurrent()
    fetchNotifCounts()
  }

  // ---- the mount ----------------------------------------------------------------
  function mount() {
    var hosts = document.querySelectorAll('[data-nav]')
    if (!hosts.length) return
    fetch('/api/nav', { credentials: 'same-origin' }).then(function (r) {
      if (!r.ok) return null
      return r.text()
    }).then(function (html) {
      if (!html) return
      hosts.forEach(function (m) {
        m.innerHTML = html
        m.removeAttribute('aria-busy')
      })
      applyI18n()
      wireRail()
      fillUser()
    }).catch(function () { /* the chrome cache's own failure is the page's truth */ })
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function () { mount(); paintThemeIcons() }, { once: true })
  } else {
    mount()
    paintThemeIcons()
  }
  // The rail can land after i18n.js's own apply (a slow cache read): re-apply
  // once more after the whole page settles — idempotent, cheap, drift-proof.
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', applyI18n, { once: true })
  } else {
    applyI18n()
  }
})()
