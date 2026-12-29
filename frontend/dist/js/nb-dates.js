// nb-dates.js — WEB-9 (the owner's calendar ask: "even though the setting is set
// for jalali calender, the scratch paper and sticky papers and read later show
// gregorian dates — fix it").
//
// The server cannot read the user's calendar choice — it lives in localStorage
// (hibana.calSys: 'auto' | 'jalali' | 'gregorian', the settings page's Calendar
// row + the calendar page's switcher — M46/J2's shared client state), so every
// server-rendered date speaks the LANGUAGE-derived face (fa → Jalali, en →
// Gregorian — the 2026-08-25 law). This module is the CLIENT half of the fix:
// the notebook's date nodes carry their ISO stamp in a data attribute, and this
// pass re-renders them through i18n.js's calendar-aware formatters — which read
// the EFFECTIVE calendar (the calSys choice outranks the language, so an English
// UI on a Jalali calendar shows Jalali dates: "Tuesday 8 Dey 03:57").
//
// The hooks (all optional, all idempotent — a node without its attr never moves):
//   [data-nb-stamp]  ISO timestamp → weekday + day + month + HH:MM
//                    (the sticky cards' + the archive rows' meta chips)
//   [data-nb-long]   ISO date      → weekday, day month year (the To-Do header's today)
//   [data-nb-short]  ISO timestamp → day + month (the read-later rows' quiet date)
//   [data-nb-ymd]    ISO date      → y/m/d (the pinned-day chips)
//
// The scratch paper's stamp does NOT ride this pass — scratchpaper.js paints it
// through the same i18n formatters directly (it re-renders on every save).
//
// Triggers: the i18n apply (hibana:i18n fires on every language/calendar apply,
// including the first), every htmx swap (the morph re-renders server faces), and
// a MutationObserver on #notebook (the same churn pattern scratchpaper.js and
// notebook-settings.js ride). set() writes ONLY on change — a rewrite with the
// same string would itself mutate the DOM and re-fire the observer forever.
;(() => {
  function paint() {
    const i18n = window.hibanaI18n
    if (!i18n || typeof i18n.fmtDayTime !== 'function') return
    const set = (el, s) => { if (el.textContent !== s) el.textContent = s }
    document.querySelectorAll('[data-nb-stamp]').forEach((el) => set(el, i18n.fmtDayTime(el.getAttribute('data-nb-stamp') || '')))
    document.querySelectorAll('[data-nb-long]').forEach((el) => set(el, i18n.fmtLongDay(el.getAttribute('data-nb-long') || '')))
    document.querySelectorAll('[data-nb-short]').forEach((el) => set(el, i18n.fmtShortDay(el.getAttribute('data-nb-short') || '')))
    document.querySelectorAll('[data-nb-ymd]').forEach((el) => set(el, i18n.fmtYmd(el.getAttribute('data-nb-ymd') || '')))
  }

  function mount() {
    // The FIRST apply resolves asynchronously (the /api/auth/me read); hibana:i18n
    // fires on every apply — including the first — so the initial paint rides it.
    document.addEventListener('hibana:i18n', paint)
    // htmx swaps re-render server faces everywhere (the notebook morph + the todo
    // section + the archive dialog) — re-paint after each.
    document.body.addEventListener('htmx:afterSwap', paint)
    // The notebook's own morph churn (same observer grammar as scratchpaper.js).
    new MutationObserver(() => paint()).observe(document.getElementById('notebook') || document.body, { childList: true, subtree: true })
    // Belt: if the i18n apply already settled before this script mounted (a cached
    // page, a soft navigation), the event may have fired without a listener.
    paint()
    window.hibanaI18n?.ready?.then?.(paint)
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true })
  else mount()
})()
