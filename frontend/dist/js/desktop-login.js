// desktop-login.js — the login gate controller (GO-DESKTOP-IMPLEMENTATION-GUIDE.md
// §5.5 — the M2 pick: the island-rendered login card).
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-shim.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS:
//   1. The gate's form flow: submit → the Go Login binding (internal/ui.API.Login —
//      POST /api/auth/login happens Go-SIDE; the session cookie NEVER crosses back
//      into JS, it lands in the Go cookie jar + the DPAPI-at-M5 store) → on ok a
//      location.reload() so the island boots with a live session and the kanban
//      loads. Auth failures resolve {ok:false, code, message} so the card branches
//      wrong-password vs suspended vs rate-limited; transport trouble rejects and
//      the card reports it cannot reach hibana.ir.
//   2. window.__hibanaMe — the async identity hook i18n.js:69-77 ALREADY prefers:
//      the island's language resolution goes through the Go bridge (AuthState) —
//      FA users get the FA dictionary + RTL with ZERO island network (the M3 note
//      in desktop-shim.js's header, pulled forward because login now exists).
//   3. Session-expiry recovery (guide §5.5: "401 mid-session → the session-expiry
//      dialog → re-POST → the failing op retries once"): the Go side emits
//      hibana:auth-required (a 401 crossing the bridge, the pull loop, or the
//      outbox drain); the gate reopens with the expiry note; a successful sign-in
//      reloads, and Go wakes the outbox's retry-once.
//
// WHAT IT MUST NEVER OWN: no cookie/token handling, no storage of credentials, no
// Origin forging, no theme bootstrap, no caching — all Go-side or island-owned.
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain desktop-shim.js uses (both files
  // are generated + drift-controlled; the duplication is by design so the login
  // gate keeps working even if the shim's internal shape ever evolves).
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

  // ---- bridge resolution: LAZY, at USE time — never a parse-time snapshot (the
  // v0.1.1 dogfood lesson: "The desktop bridge is not wired — restart the app." fired
  // with a live bridge one script tag away, because the snapshot ran on a document
  // whose Wails runtime tags were missing; v0.1.2 both injects them on every lane
  // AND makes the gate resolve at submit time like the shim resolves per call). ----

  // ---- language resolution (i18n.js:69-77): the hook wins, no island network ----
  window.__hibanaMe = async function () {
    const authState = resolveBoundMethod('AuthState')
    if (!authState) return { ok: false, body: null }
    try {
      const st = await authState()
      if (st && st.authenticated && st.user) return { ok: true, body: { user: st.user } }
      return { ok: false, body: null }
    } catch (e) {
      return { ok: false, body: null }
    }
  }

  // ---- the recovery card's OWN strings (0076): EN/FA pairs — the desktop-logout.js
  // precedent. The pinned island dictionaries predate the web feature's
  // auth.recover* keys, so the card's new copy cannot ride data-i18n; the labels
  // that DO exist at the pin (auth.email / auth.newPassword / the link rows) ride
  // data-i18n and are flipped by i18n.js, while these pairs are flipped here off
  // html[lang]. ----
  var RECOVER_STR = {
    en: {
      title: 'Recover your password',
      sub: 'Enter your account email — a 6-digit code arrives within a minute.',
      emailMe: 'Email me a code',
      sent: 'Check your inbox — the code expires in 15 minutes.',
      codeLabel: '6-digit code',
      setNew: 'Set new password',
      needEmail: 'Enter your email address.',
      invalidCode: 'That code is invalid or expired — request a new one.',
      shortPass: 'Enter a password of at least 8 characters.',
      tooMany: 'Too many attempts — wait a minute and try again.',
      emailFailed: 'The recovery email could not be sent — try again in a minute.',
      notWired: 'The desktop bridge is not wired — restart the app.',
      unreachable: 'Cannot reach hibana.ir — check your connection and try again.'
    },
    fa: {
      title: 'بازیابی رمز عبور',
      sub: 'نشانی ایمیل حساب را وارد کنید — کد شش‌رقمی ظرف یک دقیقه ارسال می‌شود.',
      emailMe: 'کد بازیابی را ایمیل کنید',
      sent: 'ایمیل خود را بررسی کنید — کد تا ۱۵ دقیقه اعتبار دارد.',
      codeLabel: 'کد شش‌رقمی',
      setNew: 'تنظیم رمز عبور جدید',
      needEmail: 'نشانی ایمیل را وارد کنید.',
      invalidCode: 'این کد نامعتبر است یا منقضی شده — کد جدید بگیرید.',
      shortPass: 'رمز عبور دست‌کم ۸ نویسه وارد کنید.',
      tooMany: 'تلاش‌های بسیار — یک دقیقه صبر کنید و دوباره امتحان کنید.',
      emailFailed: 'ایمیل بازیابی ارسال نشد — کمی بعد دوباره امتحان کنید.',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      unreachable: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.'
    }
  }
  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (RECOVER_STR[lang()] && RECOVER_STR[lang()][key]) || RECOVER_STR.en[key] || key }
  // Persian digits → ASCII (the web schema's F-M20 contract at 6 digits — an FA
  // keyboard renders inputmode='numeric' as ۰-۹).
  function normalizeDigits(str) {
    var fa = '۰۱۲۳۴۵۶۷۸۹'
    var out = ''
    for (var i = 0; i < str.length; i++) {
      var idx = fa.indexOf(str.charAt(i))
      out += idx >= 0 ? String(idx) : str.charAt(i)
    }
    return out
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var gate = document.getElementById('login-gate')
    var form = document.getElementById('login-gate-form')
    var loginInput = document.getElementById('login-gate-login')
    var passInput = document.getElementById('login-gate-password')
    var submit = document.getElementById('login-gate-submit')
    var spinner = document.getElementById('login-spinner')
    var errEl = document.getElementById('login-error')
    var sub = document.getElementById('login-gate-sub')
    var head = document.getElementById('login-gate-head')
    var loginLinks = document.getElementById('login-gate-links')
    var recoverGate = document.getElementById('recover-gate')
    var recoverLink = document.getElementById('login-gate-recover')
    var recoverBack = document.getElementById('recover-back')
    var reqForm = document.getElementById('recover-request-form')
    var confForm = document.getElementById('recover-confirm-form')
    var reqBtn = document.getElementById('recover-request-btn')
    var confBtn = document.getElementById('recover-confirm-btn')
    var reqSpinner = document.getElementById('recover-request-spinner')
    var recSpinner = document.getElementById('recover-spinner')
    var recEmail = document.getElementById('recover-gate-email')
    var recCode = document.getElementById('recover-gate-code')
    var recPass = document.getElementById('recover-gate-pass')
    var recErr = document.getElementById('recover-gate-error')
    var recSent = document.getElementById('recover-gate-sent')
    var recSub = document.getElementById('recover-gate-sub')
    var recTitle = document.getElementById('recover-gate-title')
    var recCodeLabel = document.getElementById('recover-gate-code-label')
    if (!gate || !form) return

    // ---- the card swap (0076): the forgot link trades the login card for the
    // recovery card; the back link restores it. The .auth-split photo panel
    // stays — only the .auth-form panel's contents swap. ----
    function showLoginCard() {
      if (head) head.hidden = false
      form.hidden = false
      if (loginLinks) loginLinks.hidden = false
      if (recoverGate) recoverGate.hidden = true
      if (errEl) errEl.hidden = true
      if (recErr) recErr.hidden = true
    }
    function showRecoverCard() {
      if (head) head.hidden = true
      form.hidden = true
      if (loginLinks) loginLinks.hidden = true
      if (recoverGate) recoverGate.hidden = false
      if (reqForm) reqForm.hidden = false
      if (confForm) confForm.hidden = true
      if (errEl) errEl.hidden = true
      if (recErr) recErr.hidden = true
      if (recEmail) recEmail.focus()
    }

    var authedAtBoot = document.documentElement.getAttribute('data-desktop-authed') === 'true'

    function busy(on) {
      if (submit) submit.disabled = on
      if (spinner) spinner.classList.toggle('busy', on)
    }
    function fail(msg) {
      if (!errEl) return
      errEl.textContent = msg
      errEl.hidden = false
    }
    function openGate(reason) {
      document.documentElement.setAttribute('data-desktop-authed', 'false')
      if (reason === 'expired' && sub) sub.textContent = 'Your session expired — sign in again to reconnect and load your boards.'
      if (errEl) errEl.hidden = true
      if (loginInput) loginInput.value = ''
      if (passInput) passInput.value = ''
      if (loginInput) loginInput.focus()
      showLoginCard()
    }

    // The form is wired even while the gate is hidden — the expiry event can
    // reopen it long after boot.
    form.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (errEl) errEl.hidden = true
      var login = loginInput ? String(loginInput.value || '').trim() : ''
      var password = passInput ? String(passInput.value || '') : ''
      if (!login || !password) {
        fail('Enter your email and password.')
        return
      }
      var bridgeLogin = resolveBoundMethod('Login')
      if (!bridgeLogin) {
        fail('The desktop bridge is not wired — restart the app.')
        return
      }
      busy(true)
      bridgeLogin(login, password).then(
        function (res) {
          if (res && res.ok) {
            // v0.1.13 — the login chime (the sound round's cue #1): the
            // welcome fifth plays on the ok resolve, and the reload WAITS
            // ~700ms so the chime lands before the document unloads (a
            // reload kills the AudioContext — an immediate one clips the
            // cue to silence). The submit stays busy through the chime so
            // a second click can never double-schedule; with no engine the
            // reload is immediate, exactly as before.
            if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
              window.hibanaAudio.play('login')
              setTimeout(function () { location.reload() }, 700)
            } else {
              // Reload with the live session: the Go shell now serves this
              // document with data-desktop-authed="true", the card never
              // appears, and the island boots straight into the boards.
              location.reload()
            }
            return
          }
          busy(false)
          fail((res && res.message) || 'Sign-in failed — try again.')
        },
        function () {
          busy(false)
          fail('Cannot reach hibana.ir — check your connection and try again.')
        }
      )
    })

    if (!authedAtBoot && loginInput) loginInput.focus()

    // Session expiry mid-session (guide §5.5) — emitted by the Go shell when a
    // 401 crosses the bridge, the pull loop, or the outbox drain.
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:auth-required', function () {
        openGate('expired')
      })
    }

    // ---- the recovery card's wiring (0076 — the OTP channel's desktop half).
    // The bridge resolves at SUBMIT time (the v0.1.1 parse-time lesson — the
    // same chain the login form uses); server-shaped failures resolve with a
    // message the card branches (wrong code vs rate-limited vs provider down),
    // transport trouble reports the can't-reach line. ----
    function recBusy(on) {
      if (reqBtn) reqBtn.disabled = on
      if (confBtn) confBtn.disabled = on
      if (reqSpinner) reqSpinner.classList.toggle('busy', on)
      if (recSpinner) recSpinner.classList.toggle('busy', on)
    }
    function recFail(msg) {
      if (!recErr) return
      recErr.textContent = msg
      recErr.hidden = false
    }
    function recoverMessage(res) {
      var code = res && res.code ? String(res.code) : ''
      if (code === 'invalid_code' || code === 'invalid_input') return t('invalidCode')
      if (code === 'rate_limited') return t('tooMany')
      if (code === 'email_failed') return t('emailFailed')
      return (res && res.message) || t('invalidCode')
    }

    if (recoverLink) recoverLink.addEventListener('click', function (ev) {
      ev.preventDefault()
      showRecoverCard()
    })
    if (recoverBack) recoverBack.addEventListener('click', function (ev) {
      ev.preventDefault()
      showLoginCard()
      if (loginInput) loginInput.focus()
    })

    // Step 1 — request the code (the server's answer is generic either way).
    if (reqForm) reqForm.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (recErr) recErr.hidden = true
      var email = recEmail ? String(recEmail.value || '').trim() : ''
      if (!email) { recFail(t('needEmail')); return }
      var bridgeRequest = resolveBoundMethod('RecoverRequest')
      if (!bridgeRequest) { recFail(t('notWired')); return }
      recBusy(true)
      bridgeRequest(email).then(function (res) {
        recBusy(false)
        if (res && res.ok) {
          // ONE-STEP confirm (Q3): the request form swaps to the code +
          // new-password form — code and password submit TOGETHER.
          if (reqForm) reqForm.hidden = true
          if (confForm) confForm.hidden = false
          if (recSent) recSent.textContent = t('sent')
          if (recCode) recCode.focus()
          return
        }
        recFail(recoverMessage(res))
      }, function () {
        recBusy(false)
        recFail(t('unreachable'))
      })
    })

    // Step 2 — the ONE-STEP confirm: code + new password together.
    if (confForm) confForm.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (recErr) recErr.hidden = true
      var email = recEmail ? String(recEmail.value || '').trim() : ''
      var code = normalizeDigits(recCode ? String(recCode.value || '').trim() : '')
      var password = recPass ? String(recPass.value || '') : ''
      if (code.length !== 6) { recFail(t('invalidCode')); return }
      if (password.length < 8) { recFail(t('shortPass')); return }
      var bridgeConfirm = resolveBoundMethod('RecoverConfirm')
      if (!bridgeConfirm) { recFail(t('notWired')); return }
      recBusy(true)
      bridgeConfirm(email, code, password).then(function (res) {
        if (res && res.ok) {
          // Auto-login (Q5): the fresh session is already in the Go jar — the
          // same chime + reload a sign-in gets (the chime first: the reload
          // kills the AudioContext).
          if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
            window.hibanaAudio.play('login')
            setTimeout(function () { location.reload() }, 700)
          } else {
            location.reload()
          }
          return
        }
        recBusy(false)
        recFail(recoverMessage(res))
      }, function () {
        recBusy(false)
        recFail(t('unreachable'))
      })
    })

    // EN/FA live localization of the recovery card's own strings (the
    // desktop-logout.js precedent: html[lang] is owned by i18n.js — relabel on
    // every flip, at boot and live).
    function recoverLocalize() {
      if (recTitle) recTitle.textContent = t('title')
      if (recSub) recSub.textContent = t('sub')
      if (reqBtn) reqBtn.textContent = t('emailMe')
      if (recCodeLabel) recCodeLabel.textContent = t('codeLabel')
      if (confBtn) confBtn.textContent = t('setNew')
      if (recSent) recSent.textContent = t('sent')
    }
    recoverLocalize()
    try {
      new MutationObserver(recoverLocalize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the boot language */ }
  })
})()
