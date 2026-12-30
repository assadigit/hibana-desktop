// desktop-settings.js — the settings page controller (v0.1.17 + the
// v0.1.18 GitHub-access row + the v0.1.19 test-connection round — the owner
// asks: "Plan for a settings page for hibana's desktop" with four sections:
// 1. Sync 2. Update app ("check the latest release of github, if there were
// newer version. update.") 3. Login/logout 4. fa/en + dark mode/light mode).
// The settings page is a COMPOSITION: one wide native dialog opened from the
// toolbar's gear, whose sections delegate to the live, proven rounds. This
// controller owns: the gear → showModal wiring, the live facts (AppInfo's
// version line, AuthState's account line, GithubTokenState's hint line), the
// manual Check-for-updates verdict paint, the GitHub-access row (v0.1.18 —
// Save/Remove over SetGithubToken, Enter-to-save, the connect-now re-check;
// v0.1.19 — the Test button over TestGithubConnection: verify the typed
// candidate / the stored token / the anonymous round, nothing written),
// the two segmented controls (Language through the Go SetLanguage binding;
// Theme through the existing SetTheme with the tray's full 3-state
// vocabulary), the delegation clicks (Sync now / Update now / Sign out → the
// toolbar buttons' own flows, this sheet closing FIRST so the modals never
// stack), and the hibana:lang / hibana:theme / hibana:update-available event
// listeners so the tray, the toolbar, and this sheet always agree.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
// Loads blocking, right after desktop-update.js, BEFORE every deferred island
// script.
(function () {
  'use strict'

  // The sealed pin's package version (the sync script interpolates it at emit
  // time — the AppInfo binding carries version + webRef, and the island's own
  // package version rides the web-ref.json the script already knows).
  var PIN_PACKAGE_VERSION = '0.4.1.103'

  // The desktop-owned strings. The title rides the pin's own nav.settings key
  // and Sign out rides nav.signout (both in the markup via data-i18n); every
  // other label is this round's own EN/FA pair (the desktop-update.js STR
  // pattern — the pin's dictionaries carry no desktop-settings keys beyond
  // nav.settings, verified @ the pin).
  var STR = {
    en: {
      btn: 'Settings',
      syncHeading: 'Sync',
      syncBody: "Boards sync on launch and every {n} minutes. A manual round uploads local changes first, then pulls the cloud's truth.",
      syncNow: 'Sync now',
      // M4 (offline-1to1 Phase 1, D-02) — the cadence row.
      cadenceLabel: 'Auto-sync every',
      cadenceUnit: 'minutes',
      cadenceSaved: 'Saved — boards sync every {n} minute(s).',
      cadenceInvalid: 'Enter a number between 1 and 60.',
      cadenceUnwired: 'The sync cadence is not wired — restart the app.',
      updateHeading: 'Update app',
      versionLine: 'Hibana {version} · island {ref} (v{pin})',
      statusLatest: "You're on the latest version.",
      statusAvailable: 'Hibana {cur} → {new} is available ({size}).',
      checkBtn: 'Check for updates',
      checkBusy: 'Checking…',
      updateNow: 'Update now',
      statusBusy: 'An update is already in progress.',
      statusUnreachable: "Couldn't reach GitHub — check your connection.",
      notWired: 'The desktop bridge is not wired — restart the app.',
      // v0.1.18 — the GitHub-access row (the owner ask: "hibana desktop
      // might be a private repo so in setting, add a github credentials
      // so it can connect to the private repo").
      tokenLabel: 'GitHub access',
      tokenPlaceholder: 'ghp_… (optional)',
      tokenSave: 'Save',
      tokenRemove: 'Remove',
      tokenSaving: 'Verifying…',
      tokenNone: 'No token — anonymous GitHub access (fine for public repos).',
      tokenSaved: 'Token saved ({hint}) — release checks use it.',
      tokenSavedUnverified: 'Saved ({hint}) — GitHub was unreachable to verify; the next check uses it.',
      tokenRejected: 'GitHub rejected the token — nothing was saved.',
      tokenNoAccess: 'The token cannot see this repository — nothing was saved.',
      tokenCleared: 'Token removed — release checks are anonymous again.',
      tokenInvalid: 'That does not look like a GitHub token (ghp_…).',
      tokenSaveFailed: "Couldn't save the token — try again.",
      // v0.1.19 — the TEST-CONNECTION row (the owner ask: "Yes add a test
      // connection"): one cheap GET /repos/<repo> through the Go
      // TestGithubConnection binding — the typed candidate, the stored
      // token, or the honest anonymous round — with NOTHING written. The
      // using field on the resolve picks the line.
      tokenTest: 'Test',
      tokenTesting: 'Testing…',
      testOkTyped: 'GitHub accepted the token — the repository is visible.',
      testOkSaved: 'The saved token works — GitHub sees the repository.',
      testOkAnon: 'GitHub is reachable and the repository is public — no token needed.',
      testInvalidTyped: 'GitHub rejected this token.',
      testInvalidSaved: 'GitHub rejected the saved token — remove it or paste a new one.',
      testNoAccessToken: 'The token cannot see this repository — check its repository access.',
      testNoAccessAnon: "GitHub can't see the repository without credentials — if it's private, save a token with access.",
      testUnreachable: "Couldn't reach GitHub — check your connection and try again.",
      accountHeading: 'Account',
      accountBody: 'Your boards live safe on the Hibana cloud — sign in again any time.',
      appearanceHeading: 'Appearance',
      langLabel: 'Language',
      langEn: 'English',
      langFa: 'فارسی',
      themeLabel: 'Theme',
      themeLight: 'Light',
      themeDark: 'Dark',
      themeSystem: 'System',
      // S237 (Focus Mode) — the Appearance section's focus row.
      focusLabel: 'Focus mode',
      focusOn: 'On',
      focusOff: 'Off',
      focusHint: 'Adds focus and enlarge controls to each board column. Off by default.',
      // S28 — the Hotkeys section (spec §10.1's settings paragraph): both
      // combos editable (press the keys), Test, Reset, the plain conflict
      // message. The combo string itself is language-neutral (Latin, dir=ltr).
      hotkeysHeading: 'Hotkeys',
      hotkeysBody: 'Two global shortcuts — they work while the app runs, including when only the tray icon is visible.',
      hotkeyQuick: 'Quick capture',
      hotkeySticky: 'New sticky note',
      hotkeyTest: 'Test',
      hotkeyReset: 'Reset',
      hotkeyPress: 'Press the keys… (Esc cancels)',
      hotkeySaved: 'Saved — {combo} is live now.',
      hotkeyResetDone: 'Back to the default: {combo}',
      hotkeyConflict: 'The shortcut {combo} is already used by Windows or another app — pick a different one.',
      hotkeyInvalid: 'That shortcut is not valid — use one or more modifiers (Ctrl, Alt, Shift, Win) plus a letter, a digit or F1–F12.',
      hotkeyBadKey: 'That key is not supported — use a letter, a digit, or F1–F12.',
      hotkeyNoMod: 'Add at least one modifier (Ctrl, Alt, Shift or Win) — a single plain key would fire everywhere.',
      hotkeyTested: 'The capture window opened — type, then press Enter to save.',
      hotkeysNotActive: 'Global hotkeys are not active — the app’s local service did not start. A restart usually fixes it.',
      hotkeysReport: 'A shortcut could not be registered:',
      langUnreachable: "Couldn't reach hibana.ir — the language is unchanged.",
      langSession: 'Your session expired — sign in again.',
      langPending: 'Applied on this computer — it will sync to hibana.ir when the connection returns.',
      done: 'Done'
    },
    fa: {
      btn: 'تنظیمات',
      syncHeading: 'همگام‌سازی',
      syncBody: 'تخته‌ها هنگام اجرا و هر {n} دقیقه همگام می‌شوند. یک دور دستی ابتدا تغییرات محلی را بارگذاری می‌کند و سپس حقیقت ابر را می‌گیرد.',
      syncNow: 'همگام‌سازی کن',
      // M4 (offline-1to1 Phase 1, D-02) — the cadence row.
      cadenceLabel: 'همگام‌سازی خودکار هر',
      cadenceUnit: 'دقیقه',
      cadenceSaved: 'ذخیره شد — تخته‌ها هر {n} دقیقه همگام می‌شوند.',
      cadenceInvalid: 'عددی بین ۱ تا ۶۰ وارد کنید.',
      cadenceUnwired: 'بازه همگام‌سازی وصل نیست — برنامه را دوباره باز کنید.',
      updateHeading: 'بروزرسانی برنامه',
      versionLine: 'هیبانا {version} · جزیره {ref} (v{pin})',
      statusLatest: 'شما روی آخرین نسخه هستید.',
      statusAvailable: 'هیبانا {cur} → {new} در دسترس است ({size}).',
      checkBtn: 'بررسی بروزرسانی',
      checkBusy: 'در حال بررسی…',
      updateNow: 'بروزرسانی کن',
      statusBusy: 'یک بروزرسانی دیگر در جریان است.',
      statusUnreachable: 'اتصال به گیت‌هاب برقرار نشد — اینترنت خود را بررسی کنید.',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      // v0.1.18 — the GitHub-access row's FA twins.
      tokenLabel: 'دسترسی گیت‌هاب',
      tokenPlaceholder: 'ghp_… (اختیاری)',
      tokenSave: 'ذخیره',
      tokenRemove: 'حذف',
      tokenSaving: 'در حال بررسی…',
      tokenNone: 'توکنی ذخیره نشده — دسترسی ناشناس به گیت‌هاب (برای مخازن عمومی کافی است).',
      tokenSaved: 'توکن ذخیره شد ({hint}) — بررسی بروزرسانی از آن استفاده می‌کند.',
      tokenSavedUnverified: 'ذخیره شد ({hint}) — گیت‌هاب برای تأیید در دسترس نبود؛ بررسی بعدی از آن استفاده می‌کند.',
      tokenRejected: 'گیت‌هاب این توکن را نپذیرفت — چیزی ذخیره نشد.',
      tokenNoAccess: 'این توکن به این مخزن دسترسی ندارد — چیزی ذخیره نشد.',
      tokenCleared: 'توکن حذف شد — بررسی بروزرسانی دوباره ناشناس است.',
      tokenInvalid: 'این شبیه توکن گیت‌هاب نیست (ghp_…).',
      tokenSaveFailed: 'ذخیره توکن ممکن نشد — دوباره تلاش کنید.',
      // v0.1.19 — the TEST-CONNECTION row's FA twins.
      tokenTest: 'تست',
      tokenTesting: 'در حال تست…',
      testOkTyped: 'گیت‌هاب این توکن را پذیرفت — مخزن قابل مشاهده است.',
      testOkSaved: 'توکن ذخیره‌شده کار می‌کند — گیت‌هاب مخزن را می‌بیند.',
      testOkAnon: 'گیت‌هاب در دسترس است و مخزن عمومی است — نیازی به توکن نیست.',
      testInvalidTyped: 'گیت‌هاب این توکن را نپذیرفت.',
      testInvalidSaved: 'گیت‌هاب توکن ذخیره‌شده را نپذیرفت — حذفش کنید یا توکن جدیدی جای آن بگذارید.',
      testNoAccessToken: 'این توکن به این مخزن دسترسی ندارد — دسترسی مخزن آن را بررسی کنید.',
      testNoAccessAnon: 'گیت‌هاب بدون اعتبارنامه مخزن را نمی‌بیند — اگر خصوصی است، توکنی با دسترسی ذخیره کنید.',
      testUnreachable: 'اتصال به گیت‌هاب برقرار نشد — اینترنت خود را بررسی کنید و دوباره تلاش کنید.',
      accountHeading: 'حساب',
      accountBody: 'تخته‌های شما در ابر هیبانا امن هستند — هر وقت خواستید دوباره وارد شوید.',
      appearanceHeading: 'ظاهر',
      langLabel: 'زبان',
      langEn: 'English',
      langFa: 'فارسی',
      themeLabel: 'پوسته',
      themeLight: 'روشن',
      themeDark: 'تیره',
      themeSystem: 'سیستم',
      // S237 (حالت تمرکز) — ردیف تمرکش بخش ظاهر.
      focusLabel: 'حالت تمرکز',
      focusOn: 'روشن',
      focusOff: 'خاموش',
      focusHint: 'کنترل‌های تمرکز و بزرگ‌نمایی به هر ستون برد اضافه می‌کند. پیش‌فرض خاموش است.',
      // S28 — ردیف کلیدهای میانبر (نیمهٔ فارسی بخش Hotkeys).
      hotkeysHeading: 'کلیدهای میانبر',
      hotkeysBody: 'دو میانبر سراسری — تا زمانی که برنامه اجراست کار می‌کنند، حتی وقتی فقط نماد سینی دیده می‌شود.',
      hotkeyQuick: 'ثبت سریع',
      hotkeySticky: 'یادداشت چسبان جدید',
      hotkeyTest: 'تست',
      hotkeyReset: 'بازنشانی',
      hotkeyPress: 'کلیدها را فشار دهید… (Esc لغو می‌کند)',
      hotkeySaved: 'ذخیره شد — {combo} فعال است.',
      hotkeyResetDone: 'به پیش‌فرض برگشت: {combo}',
      hotkeyConflict: 'میانبر {combo} از قبل در ویندوز یا برنامه دیگری استفاده می‌شود — یکی دیگر انتخاب کنید.',
      hotkeyInvalid: 'این میانبر معتبر نیست — یک یا چند کلید تغییردهنده (Ctrl، Alt، Shift، Win) به‌همراه یک حرف، رقم یا F1–F12 به کار ببرید.',
      hotkeyBadKey: 'این کلید پشتیبانی نمی‌شود — حرف، رقم یا F1–F12 را به کار ببرید.',
      hotkeyNoMod: 'حداقل یک کلید تغییردهنده (Ctrl، Alt، Shift یا Win) اضافه کنید — یک کلید تنها همه‌جا فعال می‌شد.',
      hotkeyTested: 'پنجرهٔ ثبت باز شد — بنویسید و برای ذخیره Enter را بزنید.',
      hotkeysNotActive: 'کلیدهای میانبر سراسری فعال نیستند — سرویس محلی برنامه راه‌اندازی نشد. معمولاً اجرای دوباره برنامه درستش می‌کند.',
      hotkeysReport: 'یک میانبر ثبت نشد:',
      langUnreachable: 'اتصال به hibana.ir برقرار نشد — زبان تغییر نکرد.',
      langSession: 'نشست شما منقضی شده — دوباره وارد شوید.',
      langPending: 'این تغییر روی همین رایانه اعمال شد — با بازگشت اتصال، در hibana.ir همگام می‌شود.',
      done: 'انجام شد'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }
  function fmt(key, map) {
    var s = t(key)
    for (var k in map) s = s.split('{' + k + '}').join(String(map[k]))
    return s
  }

  // The bridge resolver — the same defensive chain desktop-update.js /
  // desktop-sync.js / desktop-theme.js use (all generated + drift-controlled;
  // the duplication is by design).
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

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  // fmtSize — the update modal's own honest MB round (under 10: one decimal).
  function fmtSize(bytes) {
    var n = Number(bytes)
    if (!(n > 0)) return ''
    var mb = n / (1024 * 1024)
    return (mb >= 10 ? Math.round(mb) : Math.round(mb * 10) / 10) + ' MB'
  }

  ready(function () {
    var gear = document.getElementById('db-settings-button')
    var dlg = document.getElementById('db-settings-dialog')
    if (!gear || !dlg || typeof dlg.showModal !== 'function') return

    var els = {
      version: document.getElementById('db-settings-version'),
      updateStatus: document.getElementById('db-settings-update-status'),
      updateError: document.getElementById('db-settings-update-error'),
      updateNow: document.getElementById('db-settings-update-now'),
      check: document.getElementById('db-settings-check'),
      tokenInput: document.getElementById('db-settings-token-input'),
      tokenTest: document.getElementById('db-settings-token-test'),
      tokenSave: document.getElementById('db-settings-token-save'),
      tokenRemove: document.getElementById('db-settings-token-clear'),
      tokenStatus: document.getElementById('db-settings-token-status'),
      tokenError: document.getElementById('db-settings-token-error'),
      account: document.getElementById('db-settings-account'),
      // S267 M3 — the invite block (the web-parity rows in the Account section).
      inviteEmail: document.getElementById('db-settings-invite-email'),
      inviteSend: document.getElementById('db-settings-invite-send'),
      inviteGenerate: document.getElementById('db-settings-invite-generate'),
      inviteCodeRow: document.getElementById('db-settings-invite-code-row'),
      inviteCode: document.getElementById('db-settings-invite-code'),
      inviteCopy: document.getElementById('db-settings-invite-copy'),
      inviteStatus: document.getElementById('db-settings-invite-status'),
      inviteError: document.getElementById('db-settings-invite-error'),
      langError: document.getElementById('db-settings-lang-error'),
      langPending: document.getElementById('db-settings-lang-pending'),
      langEn: document.getElementById('db-settings-lang-en'),
      langFa: document.getElementById('db-settings-lang-fa'),
      themeLight: document.getElementById('db-settings-theme-light'),
      themeDark: document.getElementById('db-settings-theme-claude-dark'),
      themeSystem: document.getElementById('db-settings-theme-system'),
      focusOn: document.getElementById('db-settings-focus-on'),
      focusOff: document.getElementById('db-settings-focus-off'),
      // WEB-14 — the typing-sound twin row (the Appearance section, under
      // Focus mode — the web settings page's own placement).
      typingOff: document.getElementById('db-settings-typing-off'),
      typingNotes: document.getElementById('db-settings-typing-notes'),
      typingEverywhere: document.getElementById('db-settings-typing-everywhere'),
      typingTest: document.getElementById('db-settings-typing-test'),
      // S28 — the Hotkeys section's elements (one row per combo; the chips
      // carry the action on data-hotkey-action).
      hotOffline: document.getElementById('db-settings-hotkeys-offline'),
      hotStatus: document.getElementById('db-settings-hotkeys-status'),
      hotError: document.getElementById('db-settings-hotkeys-error'),
      hotCombos: document.querySelectorAll('.db-settings-hotkey-combo'),
      hotTestQuick: document.getElementById('db-settings-hotkey-test-quick_capture'),
      hotTestSticky: document.getElementById('db-settings-hotkey-test-sticky_note'),
      hotResetQuick: document.getElementById('db-settings-hotkey-reset-quick_capture'),
      hotResetSticky: document.getElementById('db-settings-hotkey-reset-sticky_note')
    }

    // The Go shell's last check verdict (display state — the Update-now
    // delegation re-earns everything in the proven modal). null = no check
    // has landed this boot: the status line claims NOTHING (an unchecked app
    // is not "latest" — the auto-update honesty rule).
    var updateVerdict = null
    var checking = false
    var langFlipping = false

    // v0.1.18 — the GitHub-access row's own state: null = the GithubTokenState
    // round has not landed (the same claim-nothing honesty); {set, hint}
    // after it does. The token VALUE never lives here — it crosses the
    // bridge inside the Save click and dies with it.
    var tokenState = null
    var tokenBusy = false

    function setText(id, text) { var el = document.getElementById(id); if (el) el.textContent = text }

    // ---- localization (every label this controller owns; the title, the
    //      gear's aria/title, and Sign out ride the pin's own keys) ----
    function localize() {
      gear.setAttribute('aria-label', t('btn'))
      gear.setAttribute('title', t('btn'))
      setText('db-settings-sync-heading', t('syncHeading'))
      paintSyncBody()
      setText('db-settings-sync-now-label', t('syncNow'))
      // M4/D-02 — the cadence row's labels (the input's VALUE is the live
      // persisted number, never a translated string; paintCadence seeds it).
      setText('db-settings-cadence-label', t('cadenceLabel'))
      setText('db-settings-cadence-unit', t('cadenceUnit'))
      hideCadenceError()
      setText('db-settings-update-heading', t('updateHeading'))
      setText('db-settings-check-label', t('checkBtn'))
      setText('db-settings-update-now-label', t('updateNow'))
      setText('db-settings-token-label', t('tokenLabel'))
      setText('db-settings-token-save-label', t('tokenSave'))
      setText('db-settings-token-test-label', t('tokenTest'))
      setText('db-settings-token-clear-label', t('tokenRemove'))
      if (els.tokenInput) {
        els.tokenInput.setAttribute('placeholder', t('tokenPlaceholder'))
        els.tokenInput.setAttribute('aria-label', t('tokenLabel'))
      }
      setText('db-settings-account-heading', t('accountHeading'))
      setText('db-settings-account-body', t('accountBody'))
      setText('db-settings-appearance-heading', t('appearanceHeading'))
      setText('db-settings-lang-label', t('langLabel'))
      setText('db-settings-theme-label', t('themeLabel'))
      if (els.langEn) els.langEn.textContent = t('langEn')
      if (els.langFa) els.langFa.textContent = t('langFa')
      if (els.themeLight) els.themeLight.textContent = t('themeLight')
      if (els.themeDark) els.themeDark.textContent = t('themeDark')
      if (els.themeSystem) els.themeSystem.textContent = t('themeSystem')
      setText('db-settings-focus-label', t('focusLabel'))
      setText('db-settings-focus-hint', t('focusHint'))
      if (els.focusOn) els.focusOn.textContent = t('focusOn')
      if (els.focusOff) els.focusOff.textContent = t('focusOff')
      // S28 — the Hotkeys section's labels (the combo chips paint from the
      // live state, never from the dictionary — the string is the canonical
      // form, language-neutral).
      setText('db-settings-hotkeys-heading', t('hotkeysHeading'))
      setText('db-settings-hotkeys-body', t('hotkeysBody'))
      setText('db-settings-hotkey-label-quick_capture', t('hotkeyQuick'))
      setText('db-settings-hotkey-label-sticky_note', t('hotkeySticky'))
      setText('db-settings-hotkey-test-label-quick_capture', t('hotkeyTest'))
      setText('db-settings-hotkey-test-label-sticky_note', t('hotkeyTest'))
      setText('db-settings-hotkey-reset-label-quick_capture', t('hotkeyReset'))
      setText('db-settings-hotkey-reset-label-sticky_note', t('hotkeyReset'))
      setText('db-settings-done-label', t('done'))
      if (versionInfo) paintVersion()
      if (accountInfo) paintAccount()
    }

    // ---- the live facts (resolved at OPEN time — the v0.1.1 parse-time
    //      snapshot lesson) ----
    var versionInfo = null
    var accountInfo = null

    function paintVersion() {
      if (!versionInfo || !els.version) return
      els.version.textContent = fmt('versionLine', {
        version: String(versionInfo.version || ''),
        ref: String(versionInfo.webRef || ''),
        pin: PIN_PACKAGE_VERSION
      })
    }

    function paintAccount() {
      if (!els.account || !accountInfo) return
      var name = String(accountInfo.username || '')
      var email = String(accountInfo.email || '')
      els.account.textContent = name && name !== email ? name + ' · ' + email : email
    }

    function resolveLive() {
      var appInfo = resolveBoundMethod('AppInfo')
      if (appInfo) {
        try {
          Promise.resolve(appInfo()).then(function (info) {
            versionInfo = info && typeof info === 'object' ? info : null
            paintVersion()
          }, function () {})
        } catch (e) {}
      }
      var authState = resolveBoundMethod('AuthState')
      if (authState) {
        try {
          Promise.resolve(authState()).then(function (st) {
            accountInfo = st && st.authenticated && st.user ? st.user : null
            paintAccount()
          }, function () {})
        } catch (e) {}
      }
      // v0.1.18 — the GitHub-access row's display state ({set, hint}); the
      // verdict's own copy rides the Save resolve.
      resolveTokenState()
      // S28 — the Hotkeys section's display state (the live combos + the
      // never-silent registration report); the edit rounds repaint after
      // their own resolves.
      resolveHotkeysState()
      // M4/D-02 — the cadence row's display state (the persisted minutes).
      resolveCadence()
    }

    // ---- SECTION 1's CADENCE ROW (M4/D-02 — the auto-sync interval): the
    //      persisted minutes seed the input, the live value paints the body
    //      copy, and a change validates 1-60 locally then saves through the
    //      Go SetSyncCadence binding (which re-validates the range, persists
    //      the sync.pull_every_minutes meta row, and WAKES the sync loop —
    //      the new cadence is live without a restart). The verdict lines
    //      ride the row's own status + error paragraphs (the token row's
    //      shape). ----
    var cadenceMinutes = 0 // 0 = not read yet; paintSyncBody falls back to the 5 default
    function paintSyncBody() {
      setText('db-settings-sync-body', fmt('syncBody', { n: cadenceMinutes || 5 }))
    }
    function paintCadence() {
      var el = document.getElementById('db-settings-cadence-input')
      if (el && cadenceMinutes >= 1 && cadenceMinutes <= 60) el.value = String(cadenceMinutes)
      paintSyncBody()
    }
    function showCadenceError(msg) {
      var el = document.getElementById('db-settings-cadence-error')
      if (el) { el.textContent = msg || ''; el.hidden = !msg }
    }
    function hideCadenceError() { showCadenceError('') }
    function resolveCadence() {
      var m = resolveBoundMethod('SyncCadence')
      if (!m) return
      Promise.resolve(m()).then(function (res) {
        if (!res || typeof res !== 'object') return
        if (typeof res.minutes === 'number' && res.minutes >= 1 && res.minutes <= 60) {
          cadenceMinutes = res.minutes
          paintCadence()
        }
        if (res.message) showCadenceError(t('cadenceUnwired')) // the read's honest not-wired note
      }, function () { /* the row stays at the default paint */ })
    }
    var cadenceInput = document.getElementById('db-settings-cadence-input')
    if (cadenceInput) {
      cadenceInput.addEventListener('change', function () {
        var v = parseInt(cadenceInput.value, 10)
        if (!Number.isFinite(v) || v < 1 || v > 60) {
          showCadenceError(t('cadenceInvalid'))
          paintCadence() // the refused value never sticks — the persisted number repaints
          return
        }
        hideCadenceError()
        var set = resolveBoundMethod('SetSyncCadence')
        if (!set) { showCadenceError(t('cadenceUnwired')); return }
        Promise.resolve(set(v)).then(function (res) {
          if (res && typeof res === 'object' && res.ok) {
            cadenceMinutes = v
            paintSyncBody()
            var st = document.getElementById('db-settings-cadence-status')
            if (st) st.textContent = fmt('cadenceSaved', { n: v })
          } else {
            showCadenceError((res && res.message) || t('cadenceInvalid'))
            paintCadence() // the refused write never sticks either
          }
        }, function () { showCadenceError(t('cadenceUnwired')) })
      })
    }

    // ---- SECTION 2's status line + the Update-now reveal ----
    function paintUpdateStatus() {
      if (els.updateStatus) {
        if (updateVerdict && updateVerdict.available) {
          els.updateStatus.textContent = fmt('statusAvailable', {
            cur: String(updateVerdict.current || ''),
            new: String(updateVerdict.latest || ''),
            size: fmtSize(updateVerdict.size)
          })
        } else if (updateVerdict) {
          els.updateStatus.textContent = t('statusLatest')
        } else {
          els.updateStatus.textContent = ''
        }
      }
      if (els.updateNow) els.updateNow.hidden = !(updateVerdict && updateVerdict.available)
    }

    function showUpdateError(msg) {
      if (els.updateError) { els.updateError.textContent = msg; els.updateError.hidden = false }
    }
    function hideUpdateError() { if (els.updateError) els.updateError.hidden = true }
    function showLangError(msg) {
      if (els.langError) { els.langError.textContent = msg; els.langError.hidden = false }
    }
    function hideLangError() { if (els.langError) els.langError.hidden = true }

    // M5 (G4/D-04) — the standing "will sync" note: an offline flip applied
    // locally and the server write is still owed. paintLangPendingState asks
    // the Go side (LanguagePending — the ui.language_pending meta row's own
    // truth) so the note is a FACT, never an inference from the live attrs.
    function showLangPending(msg) {
      if (!els.langPending) return
      els.langPending.textContent = msg || t('langPending')
      els.langPending.hidden = false
    }
    function hideLangPending() { if (els.langPending) els.langPending.hidden = true }
    function paintLangPendingState() {
      var pending = resolveBoundMethod('LanguagePending')
      if (!pending) { hideLangPending(); return }
      try {
        Promise.resolve(pending()).then(function (p) {
          if (p && p.pending && (p.lang === 'en' || p.lang === 'fa')) showLangPending()
          else hideLangPending()
        }, function () { hideLangPending() })
      } catch (e) { hideLangPending() }
    }

    // ---- THE DELEGATION (the plan §1.3): this sheet closes FIRST, then the
    //      proven toolbar button's own click handler opens its modal — the
    //      modals never stack, zero new flows. ----
    function delegate(id) {
      if (dlg.open) dlg.close()
      var el = document.getElementById(id)
      if (el) el.click()
    }

    var syncNowBtn = document.getElementById('db-settings-sync-now')
    if (syncNowBtn) syncNowBtn.addEventListener('click', function () { delegate('db-sync-button') })
    if (els.updateNow) els.updateNow.addEventListener('click', function () { delegate('db-update-button') })
    var signoutBtn = document.getElementById('db-settings-signout')
    if (signoutBtn) signoutBtn.addEventListener('click', function () { delegate('db-logout-button') })
    var doneBtn = document.getElementById('db-settings-done')
    if (doneBtn) doneBtn.addEventListener('click', function () { dlg.close() })
    // S233: the corner ✕ — the Done button's twin (a plain close; the sheet's
    // sections own no unsaved state — every control saves on its own click).
    var xBtn = document.getElementById('db-settings-x')
    if (xBtn) xBtn.addEventListener('click', function () { dlg.close() })

    // ---- SECTION 2's manual check (the auto-update loop keeps its boot+2h
    //      cadence untouched; this row is the manual trigger + the idle-time
    //      surface the owner asked for). The honest verdicts: available /
    //      latest / busy / unreachable — never a claim that was not earned. ----
    function onCheckDone(res) {
      checking = false
      if (els.check) els.check.disabled = false
      if (!res || typeof res !== 'object') res = {}
      updateVerdict = res
      hideUpdateError()
      paintUpdateStatus()
    }

    function onCheckFail(err) {
      checking = false
      if (els.check) els.check.disabled = false
      updateVerdict = null
      if (els.updateStatus) els.updateStatus.textContent = ''
      var msg = (err && (err.message || String(err))) || ''
      // The busy guard rejects with "already running" — the honest busy line,
      // never the can't-reach line (a check DID happen; it was refused).
      if (/already running|already in progress/i.test(msg)) showUpdateError(t('statusBusy'))
      else showUpdateError(t('statusUnreachable'))
    }

    if (els.check) els.check.addEventListener('click', function () {
      if (checking) return
      var check = resolveBoundMethod('CheckForUpdates')
      hideUpdateError()
      if (!check) { showUpdateError(t('notWired')); return }
      checking = true
      els.check.disabled = true
      if (els.updateStatus) els.updateStatus.textContent = t('checkBusy')
      try {
        Promise.resolve(check()).then(onCheckDone, onCheckFail)
      } catch (e) { onCheckFail(e) }
    })

    // ---- SECTION 2's GitHub-access row (v0.1.18 — the owner ask: "hibana
    //      desktop might be a private repo so in setting, add a github
    //      credentials so it can connect to the private repo"). The row is
    //      a PASSWORD input + Save/Remove over the Go SetGithubToken /
    //      GithubTokenState bindings: the token crosses the bridge ONCE
    //      (the login password's discipline — never stored JS-side, never
    //      in localStorage, the field cleared on every resolve); only the
    //      ghp_…ABCD hint ever crosses back. A SAVED token immediately
    //      re-checks (the row's whole point — connect now), riding the
    //      manual-check flow above through its own click handler. ----
    function showTokenError(msg) {
      if (els.tokenError) { els.tokenError.textContent = msg; els.tokenError.hidden = false }
    }
    function hideTokenError() { if (els.tokenError) els.tokenError.hidden = true }

    function paintToken() {
      if (els.tokenStatus) {
        if (tokenState == null) els.tokenStatus.textContent = ''
        else if (tokenState.set) els.tokenStatus.textContent = fmt('tokenSaved', { hint: String(tokenState.hint || '') })
        else els.tokenStatus.textContent = t('tokenNone')
      }
      if (els.tokenRemove) els.tokenRemove.hidden = !(tokenState && tokenState.set)
    }

    function resolveTokenState(after) {
      var state = resolveBoundMethod('GithubTokenState')
      if (!state) { if (after) after(); return }
      try {
        Promise.resolve(state()).then(function (s) {
          tokenState = s && typeof s === 'object' && s.set
            ? { set: true, hint: String(s.hint || '') }
            : { set: false, hint: '' }
          paintToken()
          if (after) after()
        }, function () { if (after) after() })
      } catch (e) { if (after) after() }
    }

    function setTokenBusy(on) {
      tokenBusy = on
      if (els.tokenTest) els.tokenTest.disabled = on
      if (els.tokenSave) els.tokenSave.disabled = on
      if (els.tokenRemove) els.tokenRemove.disabled = on
    }

    function onTokenSaveDone(res) {
      setTokenBusy(false)
      hideTokenError()
      if (!res || typeof res !== 'object') res = {}
      if (res.cleared) {
        if (els.tokenInput) els.tokenInput.value = ''
        tokenState = { set: false, hint: '' }
        paintToken()
        if (els.tokenStatus) els.tokenStatus.textContent = t('tokenCleared')
        return
      }
      if (res.ok && res.saved) {
        // The field never keeps the secret — the value lives Go-side only.
        if (els.tokenInput) els.tokenInput.value = ''
        var unverified = !res.verified
        resolveTokenState(function () {
          if (unverified && tokenState && tokenState.set && els.tokenStatus) {
            els.tokenStatus.textContent = fmt('tokenSavedUnverified', { hint: String(tokenState.hint || '') })
          } else {
            paintToken()
          }
        })
        // THE CONNECT-NOW REFLEX — the row's whole point: a saved token is
        // used by the very next check, so fire one immediately through the
        // manual-check flow's own handler (busy/disable/verdict paint all
        // reused; a check already in flight is simply left alone).
        if (els.check && !checking) { try { els.check.click() } catch (e) {} }
        return
      }
      var code = String(res.code || '')
      // The verdict's failure paths RESTORE the status line to the stored
      // state's truth (the probe caught the stuck "Verifying…" — a refused
      // save must never leave the busy line on screen).
      paintToken()
      if (code === 'invalid') showTokenError(t('tokenRejected'))
      else if (code === 'no_access') showTokenError(t('tokenNoAccess'))
      else if (code === 'not_wired') showTokenError(t('notWired'))
      else showTokenError(t('tokenSaveFailed'))
    }

    // The ONLY rejected promise this binding returns is the malformed-shape
    // refusal (errBadGithubToken) — the catch paints the shape line. The
    // status line restores the stored truth (nothing was saved).
    function onTokenSaveFail() {
      setTokenBusy(false)
      hideTokenError()
      paintToken()
      showTokenError(t('tokenInvalid'))
    }

    if (els.tokenSave) els.tokenSave.addEventListener('click', function () {
      if (tokenBusy) return
      var value = els.tokenInput ? String(els.tokenInput.value || '') : ''
      hideTokenError()
      if (!value) return // nothing to save — Remove is the clear path
      var save = resolveBoundMethod('SetGithubToken')
      if (!save) { showTokenError(t('notWired')); return }
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenSaving')
      try {
        Promise.resolve(save(value)).then(onTokenSaveDone, onTokenSaveFail)
      } catch (e) { onTokenSaveFail() }
    })

    if (els.tokenRemove) els.tokenRemove.addEventListener('click', function () {
      if (tokenBusy) return
      var save = resolveBoundMethod('SetGithubToken')
      if (!save) { showTokenError(t('notWired')); return }
      hideTokenError()
      if (els.tokenInput) els.tokenInput.value = ''
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenSaving')
      try {
        Promise.resolve(save('')).then(onTokenSaveDone, onTokenSaveFail) // "" = the Go clear contract
      } catch (e) { onTokenSaveFail() }
    })

    // ---- THE TEST-CONNECTION ROUND (v0.1.19 — the owner ask: "Yes add a
    //      test connection"). One cheap GET /repos/<repo> through the Go
    //      TestGithubConnection binding: the FIELD's value when one is
    //      typed (verify-before-save — nothing is written), else the
    //      STORED token, else the honest anonymous round — the exact
    //      credential mix the next release check would ride. The field is
    //      NEVER cleared by a test (only Save clears it — the value stays
    //      for the Save click the verdict invites); no connect-now re-check
    //      either (a test changes no state). The resolve's using field
    //      picks the line: typed / saved / anonymous. ----
    function onTestDone(res) {
      setTokenBusy(false)
      hideTokenError()
      if (!res || typeof res !== 'object') res = {}
      var using = String(res.using || (tokenState && tokenState.set ? 'saved' : 'anonymous'))
      if (res.ok) {
        if (els.tokenStatus) {
          els.tokenStatus.textContent = using === 'typed' ? t('testOkTyped')
            : using === 'saved' ? t('testOkSaved')
            : t('testOkAnon')
        }
        return
      }
      // The failure verdicts: the stored truth restores on the status line
      // (a test never changed it) and the error line carries the verdict.
      paintToken()
      var code = String(res.code || '')
      if (code === 'invalid') showTokenError(using === 'saved' ? t('testInvalidSaved') : t('testInvalidTyped'))
      else if (code === 'no_access') showTokenError(using === 'anonymous' ? t('testNoAccessAnon') : t('testNoAccessToken'))
      else if (code === 'not_wired') showTokenError(t('notWired'))
      else showTokenError(t('testUnreachable'))
    }

    // The only rejected promise is the malformed-shape refusal — the catch
    // paints the shape line (the SetGithubToken discipline).
    function onTestFail() {
      setTokenBusy(false)
      hideTokenError()
      paintToken()
      showTokenError(t('tokenInvalid'))
    }

    if (els.tokenTest) els.tokenTest.addEventListener('click', function () {
      if (tokenBusy) return
      var test = resolveBoundMethod('TestGithubConnection')
      if (!test) { showTokenError(t('notWired')); return }
      hideTokenError()
      var value = els.tokenInput ? String(els.tokenInput.value || '') : ''
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenTesting')
      try {
        Promise.resolve(test(value)).then(onTestDone, onTestFail)
      } catch (e) { onTestFail() }
    })

    // Enter in the field SAVES — a method="dialog" form would otherwise
    // swallow the keypress as a submit (closing the sheet mid-save).
    if (els.tokenInput) els.tokenInput.addEventListener('keydown', function (ev) {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        if (els.tokenSave && !tokenBusy) els.tokenSave.click()
      }
    })

    // ---- SECTION 3's INVITE BLOCK (S267 M3 — the web parity): the email
    //      sender + the code generator, both through hibanaFetch over the
    //      existing bridge (any /api/ path passes — NO Go change). Every
    //      label/status string rides the PIN'S OWN dictionaries (the keys
    //      shipped with the web dicts); only the API's own honest error
    //      text (body.detail/body.error) is painted raw. The clipboard
    //      uses the WebView2 navigator.clipboard; the toast is the shim's
    //      web toast (the app.js contract). ----
    var inviteBusy = false
    // Dictionary string with the EN fallback (the sheet's own STR pattern
    // does not apply — these keys exist in the pin's dicts; the fallback
    // covers a dictionary-load failure only).
    function dstr(key, fallback) {
      var v = window.hibanaI18n && typeof window.hibanaI18n.t === 'function' ? window.hibanaI18n.t(key) : ''
      return v || fallback
    }
    function inviteSetStatus(msg) {
      if (els.inviteStatus) { els.inviteStatus.textContent = msg || ''; els.inviteStatus.hidden = !msg }
      if (msg && els.inviteError) els.inviteError.hidden = true
    }
    function inviteShowError(msg) {
      if (els.inviteError) { els.inviteError.textContent = msg || ''; els.inviteError.hidden = !msg }
      if (msg && els.inviteStatus) els.inviteStatus.hidden = true
    }
    function invitePaintCode(code) {
      if (els.inviteCodeRow && els.inviteCode) {
        els.inviteCode.textContent = code
        els.inviteCodeRow.hidden = false
      }
    }
    if (els.inviteEmail) els.inviteEmail.addEventListener('keydown', function (ev) {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        if (els.inviteSend && !inviteBusy) els.inviteSend.click()
      }
    })
    if (els.inviteSend) els.inviteSend.addEventListener('click', function () {
      var email = (els.inviteEmail && els.inviteEmail.value || '').trim()
      if (!email) {
        inviteShowError(dstr('settings.inviteEmailRequired', 'Enter an email first'))
        return
      }
      if (inviteBusy) return
      inviteBusy = true
      inviteSetStatus('…')
      window.hibanaFetch('/api/auth/invites/email', {
        method: 'POST',
        body: JSON.stringify({ email: email })
      }).then(function (r) {
        return r.json().then(function (b) { return { ok: r.ok, status: r.status, b: b } })
      }).then(function (out) {
        inviteBusy = false
        if (out.ok && out.b && out.b.ok) {
          if (els.inviteEmail) els.inviteEmail.value = ''
          inviteSetStatus(dstr('settings.inviteSent', 'Invitation sent to') + ' ' + email)
        } else {
          var b = out.b || {}
          inviteShowError(String(b.detail || b.error || dstr('settings.inviteFailed', 'Invite failed')))
        }
      }).catch(function () {
        inviteBusy = false
        inviteShowError(dstr('settings.inviteFailed', 'Invite failed'))
      })
    })
    if (els.inviteGenerate) els.inviteGenerate.addEventListener('click', function () {
      if (inviteBusy) return
      inviteBusy = true
      window.hibanaFetch('/api/auth/invites', { method: 'POST' }).then(function (r) {
        return r.json().then(function (b) { return { ok: r.ok, b: b } })
      }).then(function (out) {
        inviteBusy = false
        if (out.ok && out.b && out.b.code) {
          invitePaintCode(out.b.code)
          inviteSetStatus(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + out.b.code)
          if (window.hibana && typeof window.hibana.toast === 'function') {
            window.hibana.toast(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + out.b.code)
          }
        } else {
          var b = out.b || {}
          inviteShowError(String(b.detail || b.error || dstr('settings.inviteFailed', 'Invite creation failed')))
        }
      }).catch(function () {
        inviteBusy = false
        inviteShowError(dstr('settings.inviteFailed', 'Invite creation failed'))
      })
    })
    if (els.inviteCopy) els.inviteCopy.addEventListener('click', function () {
      var code = els.inviteCode ? String(els.inviteCode.textContent || '') : ''
      if (!code) return
      var done = function () {
        inviteSetStatus(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + code)
        if (window.hibana && typeof window.hibana.toast === 'function') {
          window.hibana.toast(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + code)
        }
      }
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(code).then(done, done)
      } else done()
    })

    // ---- SECTION 4's segmented controls ----
    function currentLang() {
      var l = document.documentElement.getAttribute('data-desktop-lang')
      if (l !== 'en' && l !== 'fa') l = document.documentElement.lang === 'fa' ? 'fa' : 'en'
      return l
    }

    function currentTheme() {
      var p = document.documentElement.getAttribute('data-desktop-theme')
      return p === 'light' || p === 'claude-dark' || p === 'system' ? p : 'system'
    }

    // The tray-radio grammar: the active state IS aria-pressed (css/
    // desktop-settings.css branches on it).
    function setSeg(btn, active) {
      if (!btn) return
      btn.setAttribute('aria-pressed', active ? 'true' : 'false')
    }

    function paintLangSeg() {
      var cur = currentLang()
      setSeg(els.langEn, cur === 'en')
      setSeg(els.langFa, cur === 'fa')
    }

    function paintThemeSeg() {
      var cur = currentTheme()
      setSeg(els.themeLight, cur === 'light')
      setSeg(els.themeDark, cur === 'claude-dark')
      setSeg(els.themeSystem, cur === 'system')
    }

    // THE LANGUAGE FLIP (the plan §2.3; M5/G4 made it local-first): on
    // {ok:true} the chrome flips LIVE for immediate feedback (html[lang]/
    // [dir], then hibanaI18n.apply() re-reads the Go-side un-staled
    // __hibanaMe, lazy-loads the FA dict, injects Vazir, and sweeps
    // [data-i18n]), the sheet closes, and the ~700ms reload re-renders the
    // BOARD in the new language (i18n.js's dynamic-markup law — a live-only
    // flip would leave the rendered board behind). M5: {ok:true,
    // applied:'local', pending:true} is the OFFLINE flip — the same live
    // flip + reload (the local override feeds the serve-time stamp, so the
    // re-booted document paints the new language at the FIRST frame), plus
    // the honest will-sync note. On a genuine failure the control STAYS PUT
    // (the server never moved, nothing applied) and the line says why.
    function onLangDone(res, next) {
      langFlipping = false
      if (res && res.ok) {
        document.documentElement.setAttribute('data-desktop-lang', next)
        document.documentElement.setAttribute('lang', next)
        document.documentElement.setAttribute('dir', next === 'fa' ? 'rtl' : 'ltr')
        if (window.hibanaI18n && typeof window.hibanaI18n.apply === 'function') {
          try { window.hibanaI18n.apply() } catch (e) {}
        }
        if (res.pending) showLangPending()
        else hideLangPending()
        paintLangSeg()
        if (dlg.open) dlg.close() // the reload lands on the board, not a modal
        setTimeout(function () { location.reload() }, 700)
        return
      }
      var msg = res && res.message ? String(res.message) : ''
      if (msg.indexOf('session expired') !== -1) showLangError(t('langSession'))
      else showLangError(t('langUnreachable'))
      paintLangSeg()
    }

    function onLangPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-lang')
      if (!next || (next !== 'en' && next !== 'fa') || next === currentLang() || langFlipping) return
      hideLangError()
      var setLanguage = resolveBoundMethod('SetLanguage')
      if (!setLanguage) { showLangError(t('notWired')); return }
      langFlipping = true
      try {
        Promise.resolve(setLanguage(next)).then(function (res) { onLangDone(res, next) }, function () { onLangDone(null, next) })
      } catch (e) { onLangDone(null, next) }
    }

    if (els.langEn) els.langEn.addEventListener('click', onLangPick)
    if (els.langFa) els.langFa.addEventListener('click', onLangPick)

    // The theme flip — desktop-theme.js's own optimistic discipline: the live
    // document flips FIRST (the Go persist can never make the toggle feel
    // broken), the segmented state follows, and the SetTheme resolve is
    // belt-only. 'system' resolves the OS scheme exactly the way the boot
    // bootstrap does.
    function resolveTheme(p) {
      if (p === 'light' || p === 'claude-dark') return p
      try { return matchMedia('(prefers-color-scheme: dark)').matches ? 'claude-dark' : 'light' } catch (e) { return 'light' }
    }

    function onThemePick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-theme')
      if (!next || (next !== 'light' && next !== 'claude-dark' && next !== 'system') || next === currentTheme()) return
      document.documentElement.setAttribute('data-desktop-theme', next)
      document.documentElement.dataset.theme = resolveTheme(next)
      paintThemeSeg()
      var setTheme = resolveBoundMethod('SetTheme')
      if (setTheme) {
        try { setTheme(next).catch(function () {}) } catch (e) {}
      }
    }

    if (els.themeLight) els.themeLight.addEventListener('click', onThemePick)
    if (els.themeDark) els.themeDark.addEventListener('click', onThemePick)
    if (els.themeSystem) els.themeSystem.addEventListener('click', onThemePick)

    // S237 (Focus Mode) — the board's focus toggle. PURE client pref (the SAME
    // hibana-focus-mode key the web settings page writes): click writes the key +
    // dispatches hibana:focus-mode on the document; the BOARD controller's own
    // listener re-reads the key and re-renders the five lane heads LIVE (no Go
    // binding, no reload). The segmented state mirrors localStorage at OPEN time
    // and after every pick (the tray-radio aria-pressed grammar).
    function currentFocusMode() {
      try { return localStorage.getItem('hibana-focus-mode') === 'on' ? 'on' : 'off' } catch (e) { return 'off' }
    }
    function paintFocusSeg() {
      var cur = currentFocusMode()
      setSeg(els.focusOn, cur === 'on')
      setSeg(els.focusOff, cur === 'off')
    }
    function onFocusPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-focus')
      if (next !== 'on' && next !== 'off') return
      if (next === currentFocusMode()) return
      try { localStorage.setItem('hibana-focus-mode', next) } catch (e) { /* private mode */ }
      document.dispatchEvent(new CustomEvent('hibana:focus-mode', { detail: { on: next === 'on' } }))
      paintFocusSeg()
    }
    if (els.focusOn) els.focusOn.addEventListener('click', onFocusPick)
    if (els.focusOff) els.focusOff.addEventListener('click', onFocusPick)

    // WEB-14 (the typing-sounds round's twin) — the mechanical-keyboard pref.
    // PURE client pref (the SAME 'hibana-typing-sound' localStorage key the
    // web settings page writes — off|notes|everywhere, default off): a pick
    // writes the key and calls app.js's OWN lazy loader
    // (window.hibanaTypingSoundEnsure) so the module + its four MP3s load
    // WITHOUT a reload; the engine re-reads the key on every keydown, so Off
    // silences a loaded module on the very next keystroke. The sample button
    // (hidden while Off — the web row's own law) plays click → space → enter
    // at the web row's own 0/140/300ms spacing through the loaded engine's
    // unthrottled play(). The ensure call is guarded: on a surface that
    // carries no app.js the row silently stays visual (never throws).
    function currentTypingSound() {
      try {
        var v = localStorage.getItem('hibana-typing-sound')
        return v === 'notes' || v === 'everywhere' ? v : 'off'
      } catch (e) { return 'off' }
    }
    function paintTypingSeg() {
      var cur = currentTypingSound()
      setSeg(els.typingOff, cur === 'off')
      setSeg(els.typingNotes, cur === 'notes')
      setSeg(els.typingEverywhere, cur === 'everywhere')
      if (els.typingTest) els.typingTest.hidden = cur === 'off'
    }
    function onTypingPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-typing')
      if (next !== 'off' && next !== 'notes' && next !== 'everywhere') return
      if (next === currentTypingSound()) return
      try { localStorage.setItem('hibana-typing-sound', next) } catch (e) { /* private mode */ }
      paintTypingSeg()
      if (next !== 'off' && typeof window.hibanaTypingSoundEnsure === 'function') {
        try { window.hibanaTypingSoundEnsure() } catch (e) { /* the loader guards itself */ }
      }
    }
    if (els.typingOff) els.typingOff.addEventListener('click', onTypingPick)
    if (els.typingNotes) els.typingNotes.addEventListener('click', onTypingPick)
    if (els.typingEverywhere) els.typingEverywhere.addEventListener('click', onTypingPick)
    if (els.typingTest) els.typingTest.addEventListener('click', function () {
      var p = typeof window.hibanaTypingSoundEnsure === 'function' ? window.hibanaTypingSoundEnsure() : null
      Promise.resolve(p).then(function () {
        var mod = window.hibanaTypingSound
        if (!mod) return
        try {
          mod.play('click')
          setTimeout(function () { mod.play('space') }, 140)
          setTimeout(function () { mod.play('enter') }, 300)
        } catch (e) { /* a locked context stays silent, never broken */ }
      }, function () { /* a failed load is silent */ })
    })

    // ---- SECTION 5's HOTKEYS (S28 — spec §10.1's settings paragraph): the
    //      two global-shortcut rows. The chip IS the editor: click →
    //      "Press the keys…" → the next modifier+key press builds the
    //      CANONICAL string and applies instantly through SetHotkey (the
    //      bridge validates through hotkeys.ParseCombo — the canonical
    //      form is the ONE vocabulary, and the Go Manager rebinds live: a
    //      failed rebind leaves the OLD combo registered and the resolve
    //      repaints it + the plain conflict line — the never-silent law).
    //      Test opens the capture window exactly as the hotkey would;
    //      Reset restores the S13 default and clears the persisted row. ----
    var hotkeysState = null       // the HotkeysState truth (null = the round never landed)
    var hotkeyListening = null    // the action name while the chip captures the next press
    var hotkeyBusy = false

    function hotkeyChip(action) {
      for (var i = 0; i < (els.hotCombos ? els.hotCombos.length : 0); i++) {
        if (els.hotCombos[i].getAttribute('data-hotkey-action') === action) return els.hotCombos[i]
      }
      return null
    }

    function showHotkeyError(msg) {
      if (els.hotError) { els.hotError.textContent = msg; els.hotError.hidden = false }
      if (msg && els.hotStatus) els.hotStatus.hidden = true
    }
    function hideHotkeyError() { if (els.hotError) els.hotError.hidden = true }
    function setHotkeyStatus(msg) {
      hideHotkeyError()
      if (els.hotStatus) { els.hotStatus.textContent = msg || ''; els.hotStatus.hidden = !msg }
    }

    // The never-silent boot report: the localized prefix + the raw Plain()
    // lines (the record form — rare, exact, and the user needs the reason).
    function paintHotkeys() {
      if (!hotkeysState) return
      var quick = hotkeyChip('quick_capture')
      var sticky = hotkeyChip('sticky_note')
      if (quick && !hotkeyListening) quick.textContent = String(hotkeysState.quickCapture || '')
      if (sticky && hotkeyListening !== 'sticky_note') sticky.textContent = String(hotkeysState.stickyNote || '')
      if (!hotkeysState.registered) {
        if (els.hotOffline) {
          els.hotOffline.textContent = t('hotkeysNotActive')
          els.hotOffline.hidden = false
        }
        setHotkeyStatus('')
        return
      }
      if (els.hotOffline) els.hotOffline.hidden = true
      var msgs = (hotkeysState.messages || []).filter(function (m) { return !!m })
      setHotkeyStatus(msgs.length ? t('hotkeysReport') + ' ' + msgs.join(' ') : '')
    }

    function resolveHotkeysState() {
      var state = resolveBoundMethod('HotkeysState')
      if (!state) return
      try {
        Promise.resolve(state()).then(function (s) {
          hotkeysState = s && typeof s === 'object' ? s : null
          paintHotkeys()
        }, function () {})
      } catch (e) {}
    }

    // The key→canonical-name map over ParseCombo's whole vocabulary.
    function hotkeyKeyName(raw) {
      if (/^[a-z]$/i.test(raw)) return raw.toUpperCase()
      if (/^[0-9]$/.test(raw)) return raw
      if (/^F([1-9]|1[0-2])$/i.test(raw)) return raw.toUpperCase()
      return null
    }
    function isModifierKey(raw) {
      return raw === 'Control' || raw === 'Shift' || raw === 'Alt' || raw === 'Meta' || raw === 'OS' || raw === 'Dead'
    }

    function stopHotkeyListening() {
      if (!hotkeyListening) return
      var act = hotkeyListening
      hotkeyListening = null
      var chip = hotkeyChip(act)
      if (chip) {
        chip.setAttribute('aria-pressed', 'false')
        chip.removeAttribute('aria-keyshortcuts')
        if (hotkeysState) {
          if (act === 'quick_capture' && hotkeysState.quickCapture) chip.textContent = String(hotkeysState.quickCapture)
          if (act === 'sticky_note' && hotkeysState.stickyNote) chip.textContent = String(hotkeysState.stickyNote)
        }
      }
    }

    function onHotkeyChipClick(ev) {
      var chip = ev.currentTarget
      var act = chip.getAttribute('data-hotkey-action')
      if (!act || hotkeyBusy) return
      hideHotkeyError()
      if (hotkeyListening === act) { stopHotkeyListening(); return }
      stopHotkeyListening()
      hotkeyListening = act
      chip.setAttribute('aria-pressed', 'true')
      chip.textContent = t('hotkeyPress')
    }

    if (els.hotCombos) {
      for (var ci = 0; ci < els.hotCombos.length; ci++) {
        els.hotCombos[ci].addEventListener('click', onHotkeyChipClick)
      }
    }

    // The one-press capture: runs on the DOCUMENT while a chip listens
    // (the native dialog keeps keydown flowing). Esc cancels; a plain Tab
    // cancels and lets the dialog's focus navigation live; modifier-only
    // presses wait for the full combo; an unsupported key or a bare key
    // with no modifier paints its own honest line.
    document.addEventListener('keydown', function (ev) {
      if (!hotkeyListening) return
      if (ev.key === 'Escape') { ev.preventDefault(); stopHotkeyListening(); return }
      if (ev.key === 'Tab' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.shiftKey) { stopHotkeyListening(); return }
      if (isModifierKey(ev.key)) return // mid-combo: wait for the real key
      var name = hotkeyKeyName(ev.key)
      var hasMod = ev.ctrlKey || ev.altKey || ev.shiftKey || ev.metaKey
      ev.preventDefault()
      if (!hasMod) { showHotkeyError(t('hotkeyNoMod')); return }
      if (!name) { showHotkeyError(t('hotkeyBadKey')); return }
      var combo = (ev.ctrlKey ? 'Ctrl+' : '') + (ev.altKey ? 'Alt+' : '') + (ev.shiftKey ? 'Shift+' : '') + (ev.metaKey ? 'Win+' : '') + name
      applyHotkey(hotkeyListening, combo)
    })

    function applyHotkey(action, combo) {
      var set = resolveBoundMethod('SetHotkey')
      if (!set) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hotkeyBusy = true
      try {
        Promise.resolve(set(action, combo)).then(function (res) {
          hotkeyBusy = false
          if (!res || typeof res !== 'object') res = {}
          // The resolve's Combo is the LIVE truth (the new combo on success,
          // the OLD still-registered one on failure) — paint it either way.
          if (res.combo && hotkeysState) {
            if (action === 'quick_capture') hotkeysState.quickCapture = String(res.combo)
            else if (action === 'sticky_note') hotkeysState.stickyNote = String(res.combo)
          }
          // Paint order matters: paintHotkeys repaints the chips AND resets
          // the status to the boot-report state — so the round's own verdict
          // line paints AFTER it (never clobbered by the repaint).
          if (res.ok) { paintHotkeys(); setHotkeyStatus(fmt('hotkeySaved', { combo: String(res.combo || combo) })); return }
          if (res.combo) paintHotkeys()
          // The conflict line names the REFUSED combo (the one the user just
          // pressed) — Plain()'s own subject — while the chip repaints the
          // OLD still-registered combo from res.combo above.
          if (res.code === 'conflict') showHotkeyError(fmt('hotkeyConflict', { combo: combo }))
          else if (res.code === 'invalid') showHotkeyError(t('hotkeyInvalid'))
          else if (res.code === 'not_wired') showHotkeyError(t('hotkeysNotActive'))
          else showHotkeyError(String(res.message || t('hotkeyInvalid')))
        }, function () {
          hotkeyBusy = false
          showHotkeyError(t('notWired'))
        })
      } catch (e) {
        hotkeyBusy = false
        showHotkeyError(t('notWired'))
      }
    }

    function onHotkeyResetClick(ev) {
      var btn = ev.currentTarget
      var action = btn.id === 'db-settings-hotkey-reset-sticky_note' ? 'sticky_note' : 'quick_capture'
      if (hotkeyBusy) return
      var reset = resolveBoundMethod('ResetHotkey')
      if (!reset) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hideHotkeyError()
      hotkeyBusy = true
      try {
        Promise.resolve(reset(action)).then(function (res) {
          hotkeyBusy = false
          if (!res || typeof res !== 'object') res = {}
          if (res.combo && hotkeysState) {
            if (action === 'quick_capture') hotkeysState.quickCapture = String(res.combo)
            else hotkeysState.stickyNote = String(res.combo)
          }
          if (res.ok) { paintHotkeys(); setHotkeyStatus(fmt('hotkeyResetDone', { combo: String(res.combo || '') })); return }
          if (res.code === 'conflict') {
            // The reset's refused combo IS the S13 default (the markup's own
            // initial chip text — the same constants, no second source).
            var defCombo = action === 'quick_capture' ? 'Ctrl+Alt+H' : 'Ctrl+Alt+N'
            if (res.combo) paintHotkeys()
            showHotkeyError(fmt('hotkeyConflict', { combo: defCombo }))
          }
          else showHotkeyError(String(res.message || t('notWired')))
        }, function () {
          hotkeyBusy = false
          showHotkeyError(t('notWired'))
        })
      } catch (e) {
        hotkeyBusy = false
        showHotkeyError(t('notWired'))
      }
    }

    if (els.hotResetQuick) els.hotResetQuick.addEventListener('click', onHotkeyResetClick)
    if (els.hotResetSticky) els.hotResetSticky.addEventListener('click', onHotkeyResetClick)

    function onHotkeyTestClick(ev) {
      var action = ev.currentTarget.id === 'db-settings-hotkey-test-sticky_note' ? 'sticky_note' : 'quick_capture'
      if (hotkeyBusy) return
      var test = resolveBoundMethod('TestHotkey')
      if (!test) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hideHotkeyError()
      try {
        Promise.resolve(test(action)).then(function (res) {
          if (res && res.ok) { setHotkeyStatus(t('hotkeyTested')); return }
          showHotkeyError(String((res && res.message) || t('hotkeysNotActive')))
        }, function () { showHotkeyError(t('notWired')) })
      } catch (e) { showHotkeyError(t('notWired')) }
    }

    if (els.hotTestQuick) els.hotTestQuick.addEventListener('click', onHotkeyTestClick)
    if (els.hotTestSticky) els.hotTestSticky.addEventListener('click', onHotkeyTestClick)

    // ---- THE GO SHELL'S RELAYS (main.go's emit wiring): the tray and this
    //      sheet must agree on both segmented controls, and the update loop's
    //      verdict reaches the status line the same way the pill does. ----
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:theme', function (payload) {
        var p = payload
        if (p && typeof p === 'object') p = p.pref || ''
        if (p !== 'light' && p !== 'claude-dark' && p !== 'system') p = 'system'
        document.documentElement.setAttribute('data-desktop-theme', p)
        paintThemeSeg()
      })
      window.runtime.EventsOn('hibana:lang', function (payload) {
        var l = payload
        var pend = false
        var synced = false
        if (l && typeof l === 'object') { pend = l.pending === true; synced = l.synced === true; l = l.lang || '' }
        if (l !== 'en' && l !== 'fa') return
        document.documentElement.setAttribute('data-desktop-lang', l)
        paintLangSeg()
        // M5: the local flip's own emit (pending) paints the standing note;
        // the deferred PATCH's flush emit (synced) clears it live — the
        // sheet (open or closed) agrees with the meta row either way.
        if (pend) showLangPending()
        else if (synced) hideLangPending()
      })
      window.runtime.EventsOn('hibana:update-available', function (payload) {
        if (!payload || typeof payload !== 'object') return
        updateVerdict = payload
        paintUpdateStatus()
      })
    }

    // ---- the gear ----
    // M31/S3 (item 11, the owner's real-PC "the gear does nothing" report —
    // the DEFENSIVE fix that rides regardless of the reproduce): every paint
    // step is wrapped so a throwing step can never block dlg.showModal() —
    // the sheet OPENS even if a paint stumbles (the fail-visible law's
    // cousin: a settings sheet must open). The harness round is green (the
    // s28 probe's gear->sheet arm); the exact real-app cause rides the
    // owner's reproduce on the real build — this wrap closes the whole
    // "one throw kills the click" class either way. The probe's new arm
    // sabotages gear.setAttribute to prove the wrap BITES.
    function openSheet() {
      var steps = [localize, paintUpdateStatus, paintLangSeg, paintLangPendingState, paintThemeSeg, paintFocusSeg, paintTypingSeg, paintHotkeys, resolveLive]
      for (var i = 0; i < steps.length; i++) {
        // M41/F12: the failure is LOGGED (never fatal — the sheet still opens;
        // a silent catch hid the real-WebView2 clue the dig needs).
        try { steps[i]() } catch (e) { try { console.warn('[hibana-settings] paint step failed (sheet still opens):', e && e.message) } catch (e2) {} }
      }
      dlg.showModal()
    }
    gear.addEventListener('click', openSheet)

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    paintLangSeg()
    paintThemeSeg()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the boot language */ }
  })
})()
