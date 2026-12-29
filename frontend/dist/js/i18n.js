// i18n + calendar layer (spec §14 — Phase 3/5). Language & calendar prefs live on the user
// record. Server-rendered htmx fragments are already translated server-side (src/lib/i18n.ts);
// this script handles the static chrome (nav, headings, labels, JS-built strings) on the client:
//   - [data-i18n]             text content        e.g. <h1 data-i18n="pages.projects">
//   - [data-i18n-placeholder] placeholder attr     e.g. <input data-i18n-placeholder="filter.search">
//   - [data-i18n-title]       title attr
// Plus Vazir font injection + absolute-date calendar conversion ([data-date], UTC in storage).
// t('key') is the programmatic lookup used by app.js/queue.js/Alpine toasts & the quick-add modal.
// NOTE (S45/S1): apply() scans the STATIC DOM only — dynamically injected markup is
// NEVER re-scanned. JS that builds DOM must translate at RENDER time via t() (the
// sprint page's renderSide/popovers were the bug that proved this law).

window.hibanaI18n = (() => {
  // P2 (Focus 2): dict.fa is loaded lazily — EN users never download i18n-fa.js (17KB gz).
  // When apply() resolves to fa, ensureFaDict() injects /js/i18n-fa.js?v=129 dynamically and
  // awaits it. The build pipeline's fixpoint loop rewrites the path to /dist/i18n-fa.<hash>.js.
  const dict = {
    en: window.__hibanaDictEN,
    fa: window.__hibanaDictFA || null, // null until ensureFaDict() loads it
  }

  let lang = 'en'
  let cal = 'gregorian'
  let tz = 'UTC'
  // Resolves after the first apply() settles (see the tail of apply()).
  let readyResolve
  const ready = new Promise((resolve) => (readyResolve = resolve))

  // WEB-9: the shared Jalali conversion module (/js/jalali.js — the same math the
  // sadhana + reports pages load via their own tags) is lazily injected whenever a
  // shamsi calendar resolves and window.__hibJalali is absent. One promise guards
  // against double-injection (the ensureFaDict pattern); a failed load degrades to
  // the Gregorian face (the date never blanks).
  let jalaliPromise = null
  function ensureJalali() {
    if (window.__hibJalali) return Promise.resolve()
    if (jalaliPromise) return jalaliPromise
    jalaliPromise = new Promise((resolve) => {
      const s = document.createElement('script')
      s.src = '/js/jalali.js?v=2' // the SAME rung the sadhana/reports pages link (the cache-bust gate's one-entry law)
      s.onload = () => resolve()
      s.onerror = () => { jalaliPromise = null; resolve() }
      document.head.appendChild(s)
    })
    return jalaliPromise
  }

  // ── WEB-9: THE DATE FORMATTERS (the notebook's calendar-aware faces) ─────────
  // All read the EFFECTIVE calendar (calSys override → language default) + lang.
  // Full ISO stamps convert in the reader's LOCAL time; date-only strings
  // ('YYYY-MM-DD') read their parts directly (a UTC midnight parse would shift a
  // day for readers west of UTC). Gregorian rides the engine's own locale formats
  // (byte-identical with the faces the components rendered before WEB-9); shamsi
  // rides the shared __hibJalali tables — Persian month/weekday names + digits for
  // fa, English transliterations (Dey, Bahman…) for an English UI on a Jalali
  // calendar (the owner's own case).
  const FA_D = (s) => String(s).replace(/\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[+d])
  function jalaliOf(value) {
    const J = window.__hibJalali
    if (!J) return null
    if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
      // date-only: read the parts directly (a UTC-midnight parse shifts a day west of UTC)
      const y = Number(value.slice(0, 4))
      const m = Number(value.slice(5, 7))
      const d = Number(value.slice(8, 10))
      const a = J.g2j(y, m, d)
      return { jy: a[0], jm: a[1], jd: a[2], wd: new Date(Date.UTC(y, m - 1, d)).getUTCDay() }
    }
    const dt = new Date(value)
    if (isNaN(dt.getTime())) return null
    const a = J.g2j(dt.getFullYear(), dt.getMonth() + 1, dt.getDate())
    return { jy: a[0], jm: a[1], jd: a[2], wd: dt.getDay() }
  }
  /** weekday + day + month + HH:MM — the sticky stamp + the scratch paper's stamp. */
  function fmtDayTime(iso) {
    if (cal === 'shamsi' && window.__hibJalali) {
      const j = jalaliOf(iso)
      if (j) {
        const J = window.__hibJalali
        const day = lang === 'fa' ? `${J.WEEKDAY_FA[j.wd]} ${FA_D(j.jd)} ${J.J_MONTHS[j.jm - 1]}` : `${J.WEEKDAY_EN[j.wd]} ${j.jd} ${J.J_MONTHS_EN[j.jm - 1]}`
        const dt = new Date(iso)
        const time = lang === 'fa' ? FA_D(String(dt.getHours()).padStart(2, '0') + ':' + String(dt.getMinutes()).padStart(2, '0')) : String(dt.getHours()).padStart(2, '0') + ':' + String(dt.getMinutes()).padStart(2, '0')
        return `${day} ${time}`
      }
    }
    const loc = lang === 'fa' ? 'fa-IR' : 'en-GB'
    const d = new Date(iso)
    return `${d.toLocaleDateString(loc, { weekday: 'long', day: 'numeric', month: 'short' })} ${d.toLocaleTimeString(loc, { hour: '2-digit', minute: '2-digit', hour12: false })}`
  }
  /** weekday, day month year — the To-Do header's today line. */
  function fmtLongDay(value) {
    if (cal === 'shamsi' && window.__hibJalali) {
      const j = jalaliOf(value)
      if (j) {
        const J = window.__hibJalali
        if (lang === 'fa') return `${J.WEEKDAY_FA[j.wd]}، ${FA_D(j.jd)} ${J.J_MONTHS[j.jm - 1]} ${FA_D(j.jy)}`
        return `${J.WEEKDAY_EN[j.wd]}, ${j.jd} ${J.J_MONTHS_EN[j.jm - 1]} ${j.jy}`
      }
    }
    const loc = lang === 'fa' ? 'fa-IR' : 'en-GB'
    const d = /^\d{4}-\d{2}-\d{2}$/.test(value) ? new Date(value + 'T00:00:00') : new Date(value)
    if (isNaN(d.getTime())) return String(value)
    return d.toLocaleDateString(loc, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })
  }
  /** day + month — the read-later row's quiet date. */
  function fmtShortDay(iso) {
    if (cal === 'shamsi' && window.__hibJalali) {
      const j = jalaliOf(iso)
      if (j) {
        const J = window.__hibJalali
        return lang === 'fa' ? `${FA_D(j.jd)} ${J.J_MONTHS[j.jm - 1]}` : `${j.jd} ${J.J_MONTHS_EN[j.jm - 1]}`
      }
    }
    const loc = lang === 'fa' ? 'fa-IR' : 'en-GB'
    const d = new Date(iso)
    if (isNaN(d.getTime())) return String(iso)
    return d.toLocaleDateString(loc, { day: 'numeric', month: 'short' })
  }
  /** y/m/d — the pinned-day chip. */
  function fmtYmd(value) {
    if (cal === 'shamsi' && window.__hibJalali) {
      const j = jalaliOf(value)
      if (j) {
        const s = `${j.jy}/${String(j.jm).padStart(2, '0')}/${String(j.jd).padStart(2, '0')}`
        return lang === 'fa' ? FA_D(s) : s
      }
    }
    const g = String(value).slice(0, 10)
    return lang === 'fa' ? FA_D(g) : g
  }

  /** Programmatic lookup — returns the English fallback for unknown keys or when FA dict hasn't loaded yet. */
  function t(key) {
    return (dict[lang] && dict[lang][key]) ?? dict.en[key] ?? key
  }

  // Vazir for Farsi: injected only when fa is active (spec font decision — CLAUDE.md
  // "Manrope + Vazir fonts"), and re-run on language change so it survives client toggling.
  function ensureVazir() {
    if (!(lang === 'fa') || document.querySelector('link[data-vazir]')) return
    const link = document.createElement('link')
    link.rel = 'stylesheet'
    link.dataset.vazir = '1'
    link.href = '/vendor/vazir/font-face.css'
    document.head.appendChild(link)
  }

  // P2 (Focus 2): lazy-load the FA dictionary. Returns immediately if already loaded.
  // Follows the queue.js injection pattern (app.js:13) — /js/i18n-fa.js?v=129 is rewritten
  // to /dist/i18n-fa.<hash>.js by the build pipeline's fixpoint loop.
  let faDictPromise = null // guards against double-injection if apply() fires twice
  function ensureFaDict() {
    if (dict.fa) return Promise.resolve()
    if (faDictPromise) return faDictPromise
    faDictPromise = new Promise((resolve) => {
      // M44/I04 (D-222): ONE retry before the EN fallback — a transient blip or a
      // worker cold-start window used to leave an FA user's whole page in English
      // (the JS-rendered parts spoke Farsi, every data-i18n chrome string didn't —
      // the owner's "everything must be farsi" order). The load is idempotent.
      const inject = (attempt) => {
        const s = document.createElement('script')
        s.src = '/js/i18n-fa.js?v=129'
        s.onload = () => { dict.fa = window.__hibanaDictFA || {}; resolve() }
        s.onerror = () => {
          if (attempt === 0) { inject(1); return }
          dict.fa = {}; resolve() // graceful: t() falls back to EN (the accepted contract)
        }
        document.head.appendChild(s)
      }
      inject(0)
    })
    return faDictPromise
  }

  async function apply() {
    let me = null
    try {
      // S75: ride the shared per-page memo (window.__hibanaMe, defined in app.js —
      // every page loads app.js before i18n). Pages without app.js (clip popup) fall
      // back to a direct fetch. Language toggles call the memo's force-refresh BEFORE
      // apply() so the just-PATCHed language_pref is what we read here.
      if (window.__hibanaMe) {
        const env = await window.__hibanaMe()
        me = env && env.ok ? env.body : null
      } else {
        me = await fetch('/api/auth/me').then((r) => (r.ok ? r.json() : null))
      }
    } catch { /* offline / 500 → fall back to English until the next apply */ }
    // P4.2 (F-H3): when the user is NOT logged in (401 → me is null), fall back to
    // navigator.language so the auth pages (login/signup/confirm/reset) render in the
    // browser's language. Was hardcoded 'en' — FA browsers saw English-only auth pages.
    if (me?.user?.language_pref) {
      lang = me.user.language_pref
    } else if (!me) {
      // M44/I04 (D-222): the LAST-SUCCESSFUL-LANGUAGE MEMO outranks navigator.language —
      // a transient /api/auth/me failure no longer flips an authenticated FA user's
      // whole page to English (the page rendered half-English exactly like a missing
      // dictionary: JS-built parts Farsi, every data-i18n string English).
      let memo = null
      try { memo = localStorage.getItem('hibana-lang') } catch { /* storage unavailable */ }
      lang = memo === 'fa' || memo === 'en' ? memo : (/^fa/i.test(navigator.language) ? 'fa' : 'en')
    } else {
      lang = 'en'
    }
    cal = lang === 'fa' ? 'shamsi' : 'gregorian' // calendar follows the language (2026-08-25)
    // WEB-9 (the owner's ask: "even though the setting is set for jalali calender…
    // fix it"): the user's CALENDAR CHOICE (the settings page's Calendar row + the
    // calendar page's switcher — the shared hibana.calSys localStorage state, M46/J2)
    // now outranks the language-derived default. 'auto' (or absent) keeps the
    // language face; 'jalali' forces shamsi (even under an English UI — the owner's
    // exact case); 'gregorian' forces gregorian. The server keeps rendering the
    // language-derived face (it cannot read localStorage); nb-dates.js re-renders
    // the notebook's date nodes from THIS choice, and [data-date] below reads it
    // on every page.
    try {
      const sys = localStorage.getItem('hibana.calSys')
      if (sys === 'jalali') cal = 'shamsi'
      else if (sys === 'gregorian') cal = 'gregorian'
    } catch { /* storage unavailable — the language face stands */ }
    tz = me?.user?.timezone ?? 'UTC'

    // P2 (Focus 2): if the resolved language is FA, ensure the FA dictionary is loaded
    // before translating. EN users never trigger this fetch.
    if (lang === 'fa') await ensureFaDict()
    // WEB-9: a shamsi calendar needs the conversion math — ensure the shared
    // /js/jalali.js module is loaded before the date passes below (the FA pages
    // load it via their own tags; everywhere else it rides this lazy inject).
    if (cal === 'shamsi') await ensureJalali()

    document.documentElement.lang = lang
    document.documentElement.dir = lang === 'fa' ? 'rtl' : 'ltr'
    ensureVazir()
    // M5 fix (2026-09-10): cache the resolved lang/dir so boot.js can apply them
    // SYNCHRONOUSLY before first paint on the next page load. Without this, every page
    // starts as lang=en dir=ltr and flashes to fa/rtl when this async apply() resolves —
    // a visible LTR/English FOUC for Farsi users on every navigation.
    try { localStorage.setItem('hibana-lang', lang) } catch { /* storage unavailable */ }

    // Localized document title (visible in browser chrome / PWA / history — user request
    // 2026-08-29 "every item translated"). Only mapped app pages; login/signup stay EN.
    // S64 additions: /notes.html (the 0057 Vault, S53) and /gallery.html (S39) shipped
    // after this map was last touched — FA users kept seeing English tab titles for them.
    // S71 fix: S70 made extensionless page URLs first-class on BOTH runtimes
    // (/projects serves projects.html on Node since then — CF assets always did).
    // The map's .html-only keys meant every extensionless load kept its EN tab title
    // in FA. Normalize by stripping .html, key the map extensionless only.
    const TITLE_PAGES = {
      '/app': 'nav.dashboard', '/dashboard': 'nav.dashboard',
      '/to-do-list': 'nav.sadhana', '/sadhana': 'nav.sadhana',
      '/projects': 'nav.projects', '/sparks': 'nav.sparks', '/spark': 'nav.sparks',
      '/canvas': 'nav.canvas', '/calendar': 'nav.calendar',
      '/notifications': 'nav.notifications', '/reports': 'nav.reports',
      '/archive': 'nav.archive', '/settings': 'nav.settings',
      '/clients': 'nav.clients', '/gallery': 'nav.gallery',
      '/notes': 'nav.notes',
      '/admin': 'nav.admin', '/404': 'nf.title',
    }
    // S64 bug fix: the branded 404 is served AT the miss URL (app.ts notFoundPage
    // re-serves /404.html's bytes for ANY unknown path), so the '/404' key above
    // almost never matches — an EN user landing on /no-such-page kept the static
    // Persian <title> from 404.html's head. The page itself carries .nf-page on
    // <body>; that marker is the reliable signal, whatever the URL is.
    const is404Page = document.body.classList.contains('nf-page')
    const normalizedPath = location.pathname.replace(/\.html$/i, '')
    const titleKey = TITLE_PAGES[normalizedPath] || (is404Page ? 'nf.title' : null)
    if (titleKey) document.title = `${t(titleKey)} — Hibana`

    document.querySelectorAll('[data-i18n]').forEach((el) => {
      const s = t(el.dataset.i18n)
      if (s !== el.dataset.i18n) {
        // textContent would wipe any nested form control (a <label> wrapping an input/select)
        // — never destroy children; skip so the markup's English fallback stays (2026-08-26).
        if (el.children.length) return
        el.textContent = s
      }
    })
    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
      const s = t(el.dataset.i18nPlaceholder)
      if (s !== el.dataset.i18nPlaceholder) el.placeholder = s
    })
    document.querySelectorAll('[data-i18n-title]').forEach((el) => {
      const s = t(el.dataset.i18nTitle)
      if (s !== el.dataset.i18nTitle) el.title = s
    })
    // WEB-12: [data-i18n-label] — the label ATTRIBUTE (canvas.html's font-menu
    // optgroups; an <optgroup> has no text node to swap, only its label attr).
    document.querySelectorAll('[data-i18n-label]').forEach((el) => {
      const s = t(el.dataset.i18nLabel)
      if (s !== el.dataset.i18nLabel) el.setAttribute('label', s)
    })
    // aria-labels (JS-built chrome like the mobile bottom bar — 2026-08-29).
    document.querySelectorAll('[data-i18n-aria-label]').forEach((el) => {
      const s = t(el.dataset.i18nAriaLabel)
      if (s !== el.dataset.i18nAriaLabel) el.setAttribute('aria-label', s)
    })
    // R5.1: translate [data-tooltip] via [data-i18n-tooltip] (the CSS-only tooltip component).
    document.querySelectorAll('[data-i18n-tooltip]').forEach((el) => {
      const s = t(el.dataset.i18nTooltip)
      if (s !== el.dataset.i18nTooltip) el.setAttribute('data-tooltip', s)
    })

    // Active-language rows in the user menu (audit 13): highlight + check mark.
    document.querySelectorAll('[data-lang-toggle]').forEach((el) => {
      const active = el.dataset.langToggle === lang
      el.classList.toggle('active', active)
      el.setAttribute('aria-pressed', String(active))
    })

    // Convert displayed absolute dates (data-date) to the chosen calendar + timezone.
    // fa gets Persian digits so the date matches the counters' numeral system (2026-08-25).
    // WEB-9: the conversion rides fmtYmd (the shared __hibJalali math via ensureJalali,
    // not the jalaali vendor most pages never loaded — a shamsi user's [data-date]
    // nodes silently stayed Gregorian on every page without the vendor script).
    document.querySelectorAll('[data-date]').forEach((el) => {
      const iso = el.dataset.date
      if (!iso) return
      el.textContent = fmtYmd(iso)
    })

    // Resolved once the first apply() has settled the language. Alpine components
    // (settings view options, reports summary, telegram badge) render labels via
    // x-text that evaluates BEFORE this async fetch resolves — they await `ready`
    // and bump a reactive tick so the labels re-render in the right language.
    readyResolve?.()
    // And a DOM event for non-Alpine pages whose mount ran before this script loaded
    // (boot.js mounts page defs on alpine:init, and Alpine loads before i18n.js —
    // so window.hibanaI18n is still undefined at mount time there; those pages
    // can't reach `ready` and listen for this instead). Fired on every apply(),
    // handlers are expected to be idempotent.
    document.dispatchEvent(new CustomEvent('hibana:i18n', { detail: { lang } }))
  }

  return { apply, t, lang: () => lang, cal: () => cal, tz: () => tz, fmtDayTime, fmtLongDay, fmtShortDay, fmtYmd, ready }
})()

document.addEventListener('DOMContentLoaded', () => window.hibanaI18n.apply())
