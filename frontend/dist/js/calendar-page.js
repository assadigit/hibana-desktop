    window.__hibanaPage = window.__hibanaPage || ((d) => (window.__hibanaPageQueue = window.__hibanaPageQueue || []).push(d))
    window.__hibanaPage({
      name: 'calendar',
      mount(ctx) {
        const _t = (k, f) => window.hibanaI18n?.t(k) || f

        // ---- Calendar-system selection (B4.5 + Task 24 #4): fa → Jalali (default), en →
        // Gregorian — PLUS a manual شمسی/میلادی switch persisted in localStorage, so a
        // Persian user can flip to the international calendar (hotel bookings etc.).
        // calSys: null = follow language ('auto'), 'jalali', 'gregorian' = pinned.
        // The backend is Gregorian-only (due_date is 'YYYY-MM-DD' Gregorian); the client
        // converts the displayed month to a Gregorian [start, end] range and maps each
        // grid cell's Gregorian date back to the byDay lookup.
        let lang = (window.hibanaI18n?.lang?.() || 'en')
        let calSys = null
        try { const s = localStorage.getItem('hibana.calSys'); if (s === 'jalali' || s === 'gregorian') calSys = s } catch { /* private mode */ }
        const computeJalali = () => (calSys === 'jalali' ? true : calSys === 'gregorian' ? false : lang === 'fa')
        let isJalali = computeJalali()

        // M46/J3 (D-234): the Gregorian register's country setting —
        // localStorage 'hibana.calHolCountry' (absent/unknown = global, the
        // general non-country-specific register the owner ordered by default).
        // Validated against the module's own registry; re-read on hibana:calhol.
        let holCountry = null
        const readHolCountry = () => {
          try {
            const c = localStorage.getItem('hibana.calHolCountry')
            holCountry = (c && window.hibanaGregorianHolidays?.COUNTRIES?.includes(c)) ? c : null
          } catch { holCountry = null }
        }
        readHolCountry()

        // R9 FIX: Inline the Jalali conversion math (pure math, ~60 lines) instead of
        // relying on the vendor jalaali.min.js loading via `defer`. The old code had a
        // race condition — if jalaali hadn't loaded when the calendar initialized, the
        // identity fallback turned August (Gregorian month 8) into Jalali month 8 (Aban)
        // instead of the correct Shahrivar (month 6). Inlining eliminates this entirely.
        // Algorithm: the standard jalaali-js (MIT), same as src/lib/jalali.ts.
        const _BREAKS = [-61,9,38,199,426,686,756,818,1111,1181,1210,1635,2060,2097,2192,2262,2324,2394,2456,3178]
        const _div = (a, b) => ~~(a / b)
        const _mod = (a, b) => a - ~~(a / b) * b
        function _jalCal(jy) {
          const bl = _BREAKS.length
          const gy = jy + 621
          let leapJ = -14, jp = _BREAKS[0], jm = 0, jump = 0
          for (let i = 1; i < bl; i++) { jm = _BREAKS[i]; jump = jm - jp; if (jy < jm) break; leapJ += _div(jump, 33) * 8 + _div(_mod(jump, 33), 4); jp = jm }
          let n = jy - jp
          leapJ += _div(n, 33) * 8 + _div(_mod(n, 33) + 3, 4)
          if (_mod(jump, 33) === 4 && jump - n === 4) leapJ += 1
          const leapG = _div(gy, 4) - _div((_div(gy, 100) + 1) * 3, 4) - 150
          const march = 20 + leapJ - leapG
          if (jump - n < 6) n = n - jump + _div(jump + 4, 33) * 33
          let leap = _mod(_mod(n + 1, 33) - 1, 4)
          if (leap === -1) leap = 4
          return { leap, gy, march }
        }
        function _g2d(gy, gm, gd) {
          let d = _div((gy + _div(gm - 8, 6) + 100100) * 1461, 4) + _div(153 * _mod(gm + 9, 12) + 2, 5) + gd - 34840408
          d = d - _div(_div(gy + 100100 + _div(gm - 8, 6), 100) * 3, 4) + 752
          return d
        }
        function _d2g(jdn) {
          let j = 4 * jdn + 139361631
          j = j + _div(_div(4 * jdn + 183187720, 146097) * 3, 4) * 4 - 3908
          const i = _div(_mod(j, 1461), 4) * 5 + 308
          // 22-a #1 BUG FIX: the gy term used to read `_div(8 - _mod(_div(i, 153), 12) + 1, 6)`
          // (= div(10 − gm, 6)), one step off from the canonical jalaali-js `div(8 - gm, 6)`.
          // Only Gregorian March/April sit on the wrong side of the floor-division boundary,
          // so EVERY Jalali→Gregorian conversion landing in Mar/Apr came back a FULL YEAR
          // LATE (toG(1405,1,1) → 2027-03-21 instead of 2026-03-21). Verified against
          // vendor jalaali over 2024–2031 after the fix (0 mismatches).
          return { gy: _div(j, 1461) - 100100 + _div(7 - _mod(_div(i, 153), 12), 6), gm: _mod(_div(i, 153), 12) + 1, gd: _div(_mod(i, 153), 5) + 1 }
        }
        function _d2j(jdn) {
          let gy = _d2g(jdn).gy, jy = gy - 621
          const r = _jalCal(jy), jdn1f = _g2d(gy, 3, r.march)
          let k = jdn - jdn1f
          if (k >= 0) { if (k <= 185) return { jy, jm: 1 + _div(k, 31), jd: _mod(k, 31) + 1 }; k -= 186 }
          else { jy -= 1; k += 179; if (r.leap === 1) k += 1 }
          return { jy, jm: 7 + _div(k, 30), jd: _mod(k, 30) + 1 }
        }
        function _j2d(jy, jm, jd) { const r = _jalCal(jy); return _g2d(r.gy, 3, r.march) + (jm - 1) * 31 - _div(jm, 7) * (jm - 7) + jd - 1 }
        // Public API — same signature as the vendor lib.
        const toJ = (gy, gm, gd) => _d2j(_g2d(gy, gm, gd))
        const toG = (jy, jm, jd) => _d2g(_j2d(jy, jm, jd))
        const faDig = (s) => String(s).replace(/\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[Number(d)])
        const pad = (n) => String(n).padStart(2, '0')

        // ISO ↔ local Date helpers (Task 24): selISO is the FOCUSED day — navigation jumps
        // chain from it, day clicks set it, and its cell wears the .selected ring.
        const isoOf = (d) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
        const fromISO = (s) => new Date(Number(s.slice(0, 4)), Number(s.slice(5, 7)) - 1, Number(s.slice(8, 10)))
        // F10 (session 9): "now" in the PROFILE timezone, not the browser's — the
        // dashboard computes today server-side via todayIn(user.timezone), so a
        // browser-TZ ≠ profile-TZ user saw the dashboard a day ahead of/behind the
        // calendar (audit: ۱۷ شهریور vs ۱۶). hibanaI18n.tz() resolves after /me;
        // before that (and on any bad tz id) we fall back to browser-local, and
        // repaintAfterI18n re-targets once the profile TZ lands.
        const nowInTz = () => {
          const tz = window.hibanaI18n?.tz?.()
          if (tz) {
            try {
              // 'en-CA' + these options formats as YYYY-MM-DD
              const s = new Intl.DateTimeFormat('en-CA', { timeZone: tz, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date())
              const [y, m, d] = s.split('-').map(Number)
              if (y > 0 && m > 0 && d > 0) return { y, m, d }
            } catch { /* invalid tz id → browser-local fallback below */ }
          }
          const n = new Date(); return { y: n.getFullYear(), m: n.getMonth() + 1, d: n.getDate() }
        }
        const todayISO = () => { const { y, m, d } = nowInTz(); return `${y}-${pad(m)}-${pad(d)}` }
        // F10: still-on-today detector for the post-i18n re-target — ALWAYS the boot-day
        // GUESS, never the deep link below: a deep-linked non-today day must not equal
        // bootTodayISO or the tz re-target would clobber it back to "today".
        const bootTodayISO = todayISO()
        // S70: ?date=YYYY-MM-DD deep link — the notebook's day-binding chip links here
        // («سنجاق‌شده به یک روز — در تقویم باز کنید»). Strictly validated (shape AND a
        // real calendar date; a malformed param silently falls back to today so no link
        // can ever break the boot).
        let deepLinkedISO = null
        try {
          const qd = new URLSearchParams(location.search).get('date')
          if (qd && /^\d{4}-\d{2}-\d{2}$/.test(qd)) {
            const [y, m, d] = qd.split('-').map(Number)
            const chk = new Date(Date.UTC(y, m - 1, d))
            if (chk.getUTCFullYear() === y && chk.getUTCMonth() === m - 1 && chk.getUTCDate() === d) deepLinkedISO = qd
          }
        } catch { /* location/search unavailable — boot as today */ }
        let selISO = deepLinkedISO || todayISO()

        // ---- Day creators (user request 2026-08-30) ---------------------------------
        // The sticky palette mirrors quicknotes.ts NOTE_COLOR_HEX so calendar chips and
        // notebook cards render the identical pastel for the same stored color name.
        const STICKY_COLORS = { yellow: '#FFF59D', green: '#BBF7D0', pink: '#FBCFE8', blue: '#BFDBFE' }
        // Pin dots use the same hues one step SATURATED (2026-08-29 user request): the
        // pale chip pastels are near-invisible as 14px dots on the near-white calendar.
        const STICKY_DOT_COLORS = { yellow: '#E8C33E', green: '#6EC98B', pink: '#EF9BC8', blue: '#8AB8F0' }
        let stickyColor = 'yellow'
        let curDay = null              // { date, items } — the open day panel
        let lastByDay = {}             // latest month payload, so a create can reopen the day
        let lastFlags = new Map()      // ISO → { name, nameEn } real holidays (no plain Fridays)
        let quadsCache = null          // quadrant picker data in the active language
        let projectsCache = null       // project picker data (client-task composer)

        // Gregorian month names (en) + Jalali month names (fa) — mirrors src/lib/jalali.ts.
        const G_MONTHS = ['January','February','March','April','May','June','July','August','September','October','November','December']
        const J_MONTHS = ['فروردین','اردیبهشت','خرداد','تیر','مرداد','شهریور','مهر','آبان','آذر','دی','بهمن','اسفند']
        // Weekday headers. Gregorian: Sun-first (0=Sun..6=Sat). Jalali: Sat-first (Persian week).
        const DOW_G = ['Sun','Mon','Tue','Wed','Thu','Fri','Sat']
        const DOW_J = ['شنبه','یکشنبه','دوشنبه','سه‌شنبه','چهارشنبه','پنجشنبه','جمعه'] // Sat-first
        const WD_FA = ['یکشنبه','دوشنبه','سه‌شنبه','چهارشنبه','پنجشنبه','جمعه','شنبه'] // by getDay (0=Sun)
        const WD_EN = ['Sunday','Monday','Tuesday','Wednesday','Thursday','Friday','Saturday']
        const PROJECT_STATUSES = ['spark', 'planning', 'queued', 'developing', 'awaiting_dev', 'operational', 'archived'] // batch q lifecycle (0060 rename; S08/F4: the archived stage joins, last)

        // 22-a #1 (display-layer rule): EVERY user-visible date string on this page is
        // formatted through dateLabel — following the ACTIVE calendar system (which the
        // user can now pin via the switch): Jalali month name + Persian digits when
        // Jalali, Gregorian otherwise. Storage and the API stay ISO 'YYYY-MM-DD'
        // (Gregorian) untouched; conversion happens only at the render edge.
        function dateLabel(iso) {
          const gy = Number(iso.slice(0, 4)), gm = Number(iso.slice(5, 7)), gd = Number(iso.slice(8, 10))
          if (isJalali) {
            const j = toJ(gy, gm, gd)
            return `${faDig(j.jd)} ${J_MONTHS[j.jm - 1]} ${faDig(j.jy)}`
          }
          return `${gd} ${G_MONTHS[gm - 1].slice(0, 3)} ${gy}`
        }
        const escAttr = (s) => String(s || '').replace(/[&<>"']/g, (c) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))
        const holLabel = (hol) => (lang === 'fa' ? hol.name : (hol.nameEn || hol.name))

        // Weekend convention follows the calendar SYSTEM (Task 24 #4): Jalali week →
        // جمعه (Friday); Gregorian week → Saturday + Sunday (international).
        const isWeekendDow = (dow) => (isJalali ? dow === 5 : dow === 0 || dow === 6)

        // M46/J3 (D-234): the holiday REGISTER follows the ACTIVE SYSTEM now —
        // Jalali mode keeps the jalali module byte-unchanged (the Iranian
        // official holidays + the lunar Islamic detection); Gregorian mode
        // consults the gregorian module (global + the owner's country setting)
        // and NEVER the jalali one — the owner's order: «in gregorian calender,
        // dont show jalali events and holidays, show the global events, and
        // holidays (the general ones so it's not country specific) with a
        // setting in option to make it catered toward a nation's calender».
        // Built as an ISO-keyed map over the displayed range (UTC math —
        // no DST drift); plain «جمعه تعطیل» entries stay dropped (weekend
        // striping is computed from the weekday per mode instead).
        function flagsMap(startISO, endISO) {
          const out = new Map()
          if (!isJalali && window.hibanaGregorianHolidays) {
            for (let t = Date.parse(startISO); t <= Date.parse(endISO); t += 86400000) {
              const D = new Date(t)
              const hol = window.hibanaGregorianHolidays.getHolidays(D.getUTCFullYear(), D.getUTCMonth() + 1, holCountry).get(D.getUTCDate())
              if (hol) out.set(D.toISOString().slice(0, 10), hol)
            }
            return out
          }
          if (!window.hibanaJalaliHolidays) return out
          const byMonth = new Map()
          for (let t = Date.parse(startISO); t <= Date.parse(endISO); t += 86400000) {
            const D = new Date(t)
            const j = toJ(D.getUTCFullYear(), D.getUTCMonth() + 1, D.getUTCDate())
            const key = `${j.jy}-${j.jm}`
            if (!byMonth.has(key)) byMonth.set(key, window.hibanaJalaliHolidays.getHolidays(j.jy, j.jm))
            const hol = byMonth.get(key).get(j.jd)
            if (hol && !(hol.type === 'holiday' && hol.name === 'جمعه تعطیل')) out.set(D.toISOString().slice(0, 10), hol)
          }
          return out
        }

        // Current "display month" cursor — always (year, month) in the ACTIVE calendar
        // system (Gregorian or Jalali), 1-based month. Derived from the focused day so
        // the switch/mode changes keep the view anchored on the same real date.
        let curYear, curMonth
        function cursorFromDate(iso) {
          const gy = Number(iso.slice(0, 4)), gm = Number(iso.slice(5, 7)), gd = Number(iso.slice(8, 10))
          if (isJalali) { const j = toJ(gy, gm, gd); curYear = j.jy; curMonth = j.jm }
          else { curYear = gy; curMonth = gm }
        }
        cursorFromDate(selISO)

        // Compute the Gregorian [start, end] range for the current display month.
        function monthRange(year, month) {
          let firstG, lastG
          if (isJalali) {
            // First day of the Jalali month → Gregorian.
            firstG = toG(year, month, 1)
            // First day of the NEXT Jalali month → Gregorian; last day = the day before.
            const nj = month === 12 ? { jy: year + 1, jm: 1 } : { jy: year, jm: month + 1 }
            const nextFirstG = toG(nj.jy, nj.jm, 1)
            const lastMs = Date.UTC(nextFirstG.gy, nextFirstG.gm - 1, nextFirstG.gd) - 86400000
            const lastD = new Date(lastMs)
            lastG = { gy: lastD.getUTCFullYear(), gm: lastD.getUTCMonth() + 1, gd: lastD.getUTCDate() }
          } else {
            firstG = { gy: year, gm: month, gd: 1 }
            const lastDay = new Date(year, month, 0).getDate()
            lastG = { gy: year, gm: month, gd: lastDay }
          }
          return {
            start: `${firstG.gy}-${pad(firstG.gm)}-${pad(firstG.gd)}`,
            end: `${lastG.gy}-${pad(lastG.gm)}-${pad(lastG.gd)}`,
            firstG, lastG,
          }
        }

        // Number of days in the current display month + the weekday of day 1 (0=Sun..6=Sat).
        function monthMeta(year, month) {
          if (isJalali) {
            const firstG = toG(year, month, 1)
            const firstDow = new Date(Date.UTC(firstG.gy, firstG.gm - 1, firstG.gd)).getUTCDay()
            // Robust: count days via the Gregorian span.
            const r = monthRange(year, month)
            const days = Math.round((Date.UTC(r.lastG.gy, r.lastG.gm - 1, r.lastG.gd) - Date.UTC(r.firstG.gy, r.firstG.gm - 1, r.firstG.gd)) / 86400000) + 1
            return { firstDow, days }
          }
          const firstDow = new Date(year, month - 1, 1).getDay()
          const days = new Date(year, month, 0).getDate()
          return { firstDow, days }
        }

        // Convert a grid day number (1..days) to its Gregorian 'YYYY-MM-DD' (the byDay key).
        function dayToDate(year, month, day) {
          if (isJalali) {
            const g = toG(year, month, day)
            return `${g.gy}-${pad(g.gm)}-${pad(g.gd)}`
          }
          return `${year}-${pad(month)}-${pad(day)}`
        }

        // Is the given (year, month, day) today, in the active calendar?
        function isToday(year, month, day) {
          const n = nowInTz() // F10: profile TZ — same "now" as todayISO/selISO
          if (isJalali) {
            const j = toJ(n.y, n.m, n.d)
            return j.jy === year && j.jm === month && j.jd === day
          }
          return n.y === year && n.m === month && n.d === day
        }

        // Empty cells before day 1, based on the week start convention.
        // Gregorian: Sun-first → leading = firstDow.
        // Jalali: Sat-first → leading = (firstDow + 1) % 7  (Sat→0, Sun→1, … Fri→6).
        function leadingEmpties(firstDow) {
          return isJalali ? (firstDow + 1) % 7 : firstDow
        }

        // Selected-day ring (Task 24 #1): exactly one .selected cell — the focused day.
        function markSelected() {
          const grid = document.getElementById('cal-grid')
          if (!grid) return
          grid.querySelectorAll('.cal-cell.selected').forEach((c) => c.classList.remove('selected'))
          grid.querySelector(`.cal-cell[data-date="${selISO}"]`)?.classList.add('selected')
        }

        async function loadCurrent() {
          const grid = document.getElementById('cal-grid')
          const title = document.getElementById('cal-title')
          if (!grid) return
          // RTL grid for Jalali (Persian week flows right-to-left: شنبه on the right).
          grid.dir = isJalali ? 'rtl' : 'ltr'
          // Task 24 #3: the page heading IS the month — «مهر ۱۴۰۵» / “October 2026”.
          if (title) {
            title.textContent = isJalali ? `${J_MONTHS[curMonth - 1]} ${faDig(curYear)}` : `${G_MONTHS[curMonth - 1]} ${curYear}`
            title.dir = isJalali ? 'rtl' : 'ltr'
          }
          // Weekend legend follows the active system (Friday vs Sat+Sun).
          const wl = document.getElementById('cal-weekend-legend')
          if (wl) wl.textContent = _t(isJalali ? 'calendar.weekendLegend' : 'calendar.weekendLegendG', isJalali ? 'Weekend (Fridays)' : 'Weekend (Sat & Sun)')
          // Weekday header row (weekend columns muted-red like the جمعه header was).
          const dow = isJalali ? DOW_J : DOW_G
          grid.innerHTML = dow.map((d, i) => {
            const wk = isJalali ? i === 6 : i === 0 || i === 6
            return `<div class="cal-dow${wk ? ' cal-dow-weekend' : ''}">${d}</div>`
          }).join('')
          grid.classList.add('loading')
          try {
            const r = monthRange(curYear, curMonth)
            const res = await fetch(`/api/calendar?start=${r.start}&end=${r.end}`)
            const data = res.ok ? await res.json() : { byDay: {} }
            grid.classList.remove('loading')
            lastByDay = data.byDay || {}
            lastFlags = flagsMap(r.start, r.end)
            renderGrid(lastByDay, lastFlags)
          } catch {
            grid.classList.remove('loading')
            grid.innerHTML += '<div class="cal-empty muted">Failed to load.</div>'
          }
        }

        function renderGrid(byDay, flags) {
          flags = flags || new Map()
          const grid = document.getElementById('cal-grid')
          const meta = monthMeta(curYear, curMonth)
          const lead = leadingEmpties(meta.firstDow)
          const dow = isJalali ? DOW_J : DOW_G
          let html = dow.map((d, i) => {
            const wk = isJalali ? i === 6 : i === 0 || i === 6
            return `<div class="cal-dow${wk ? ' cal-dow-weekend' : ''}">${d}</div>`
          }).join('')
          // M41/F14: the LEADING edge renders the PREVIOUS month's real day
          // numbers (muted/covered, non-interactive — no data-date, no click).
          // M44/I03 (D-221): the edge cells carry the is-past class DATE-WISE
          // (leading 28/29/30 of the previous month are before today whenever the
          // displayed month is today's or later; a trailing edge can be past too
          // when browsing back — the class answers the DATE, never the position).
          const prevY = curMonth === 1 ? curYear - 1 : curYear
          const prevM = curMonth === 1 ? 12 : curMonth - 1
          const prevLen = monthMeta(prevY, prevM).days
          const tISO = todayISO()
          const isoOf = (y, m, d) => `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`
          const otherCellAt = (y, m, num) => `<div class="cal-cell other-month${isoOf(y, m, num) < tISO ? ' is-past' : ''}"><span class="cal-day-num">${isJalali ? faDig(num) : String(num)}</span></div>`
          const leadingCell = (num) => otherCellAt(prevY, prevM, num)
          const trailingCell = (num) => otherCellAt(curMonth === 12 ? curYear + 1 : curYear, curMonth === 12 ? 1 : curMonth + 1, num)
          for (let i = 0; i < lead; i++) html += leadingCell(prevLen - lead + 1 + i)
          for (let day = 1; day <= meta.days; day++) {
            const dateStr = dayToDate(curYear, curMonth, day)
            const items = byDay[dateStr] || []
            const today = isToday(curYear, curMonth, day)
            const hasItems = items.length > 0
            const hol = flags.get(dateStr)
            const dowNum = new Date(Number(dateStr.slice(0, 4)), Number(dateStr.slice(5, 7)) - 1, Number(dateStr.slice(8, 10))).getDay()
            const isWeekend = isWeekendDow(dowNum)
            // M46/J3 (D-234): the gregorian register's two card types — a
            // 'holiday' keeps the full holiday grammar (badge + stripes + the
            // «تعطیل رسمی» label); an 'event' (Valentine's, Halloween, …) is
            // a MUTED observance badge: no cal-holiday class, no stripes, no
            // official-holiday label — an observance, never a day off.
            const isEvent = !!hol && hol.type === 'event'
            const isHoliday = !!hol && !isEvent
            // 22-a #9: every pin carries a tooltip — the item's own text plus its kind and
            // its date rendered through dateLabel (Jalali in fa). Text is attribute-escaped.
            const dotTitle = (it) => {
              const kl = it.kind === 'note'
                ? (it.sticky ? _t('calendar.addSticky', 'Sticky note') : _t('calendar.legendNote', 'Note'))
                : it.kind === 'sadhana' ? _t('calendar.sadhana', 'To-do')
                : it.kind === 'task' ? _t('calendar.task', 'Task') : _t('calendar.project', 'Project')
              return ` title="${escAttr(`${kl} · ${dateLabel(it.date)} · ${it.title}`)}"`
            }
            // Task 24 #2: pins rescale so they ALL fit — ≤4 keep the 24px pin look,
            // 5–8 shrink a step (.many), 9+ go tiny (.lots). No more “+N” truncation.
            const sizeCls = items.length >= 9 ? ' lots' : items.length >= 5 ? ' many' : ''
            const dots = items.map((it) => {
              if (it.kind === 'note') {
                // Sticky notes carry their own pastel; plain day notes get the green Note dot.
                return it.sticky
                  ? `<span class="cal-dot cal-dot-sticky"${dotTitle(it)} style="background:${STICKY_DOT_COLORS[it.color] || STICKY_DOT_COLORS.yellow}"></span>`
                  : `<span class="cal-dot cal-dot-note"${dotTitle(it)}></span>`
              }
              const cls = it.kind === 'sadhana' ? 'cal-dot-sadhana' : it.kind === 'task' ? 'cal-dot-task' : 'cal-dot-project'
              const done = it.done ? ' cal-dot-done' : ''
              return `<span class="cal-dot ${cls}${done}"${dotTitle(it)}></span>`
            }).join('')
            const dayLabel = isJalali ? faDig(day) : String(day)
            // M44/I03 (D-221): is-past rides every current-month day before today
            // (the muted box+border register — the owner's "signaling that those
            // days are passed"); today + selected + has-items keep their own looks.
            const isPast = dateStr < tISO
            const cellClasses = [
              'cal-cell',
              today ? 'today' : '',
              isPast ? 'is-past' : '',
              dateStr === selISO ? 'selected' : '',
              hasItems ? 'has-items' : '',
              isWeekend ? 'cal-weekend' : '',
              isHoliday ? 'cal-holiday' : '',
              isEvent ? 'cal-event' : '',
            ].filter(Boolean).join(' ')
            const holBadge = hol ? `<span class="cal-hol-badge${isEvent ? ' cal-hol-event' : ''}" title="${escAttr(holLabel(hol))}">${escAttr(holLabel(hol))}</span>` : ''
            // M45/C (D-228, brief §6): the weekday official-holiday label — a small
            // faded «تعطیل رسمی» / «Public Holiday» mark under the name badge, so the
            // day reads as an OFFICIAL holiday even when the name is truncated by the
            // 3-line clamp. Weekday-only by the brief's own exception: a holiday that
            // falls on an existing weekend day keeps the weekend treatment alone (the
            // stripes already say it).
            const holOff = isHoliday && !isWeekend
              ? `<span class="cal-hol-off">${escAttr(_t('calendar.publicHoliday', 'Public Holiday'))}</span>`
              : ''
            const holTooltip = hol ? ` data-tooltip="${escAttr(holLabel(hol))}"` : ''
            html += `<div class="${cellClasses}" data-date="${dateStr}" role="button" tabindex="0"${holTooltip}>
              <span class="cal-day-num">${dayLabel}</span>
              ${holBadge}
              ${holOff}
              ${hasItems ? `<div class="cal-dots${sizeCls}">${dots}</div>` : ''}
            </div>`
          }
          // M41/F14: the TRAILING edge — the next month's first days fill the
          // grid's last row (the same muted/covered grammar).
          {
            const rows = Math.ceil((lead + meta.days) / 7)
            const trail = rows * 7 - lead - meta.days
            for (let i = 1; i <= trail; i++) html += trailingCell(i)
          }
          grid.innerHTML = html
          grid.querySelectorAll('[data-date]').forEach((cell) => {
            cell.addEventListener('click', () => {
              selISO = cell.dataset.date
              markSelected()
              showDay(cell.dataset.date, byDay[cell.dataset.date] || [], flags)
            })
            cell.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); cell.click() } })
          })
        }

        function showDay(date, items, flags) {
          flags = flags || new Map()
          const panel = document.getElementById('cal-day-detail')
          const title = document.getElementById('cal-day-title')
          const list = document.getElementById('cal-day-list')
          if (!panel) return
          curDay = { date, items }
          selISO = date
          markSelected()
          // Warm the quadrant cache so the Task composer's select is populated the
          // instant it opens (fillQuadSelect still re-checks; this is just a prefetch).
          loadQuads().catch(() => {})
          // Show the date in the user's language + active calendar system.
          const gy = Number(date.slice(0, 4)), gm = Number(date.slice(5, 7)), gd = Number(date.slice(8, 10))
          const wd = new Date(gy, gm - 1, gd).getDay()
          const hol = flags.get(date)
          const holIsEvent = !!hol && hol.type === 'event'
          let holName = ''
          if (lang === 'fa') {
            title.textContent = `${WD_FA[wd]} ${dateLabel(date)}`
            title.dir = 'rtl'
            if (hol) holName = holLabel(hol)
            else if (isWeekendDow(wd)) holName = isJalali ? 'جمعه تعطیل' : 'تعطیل هفتگی (شنبه و یکشنبه)'
          } else {
            title.textContent = `${WD_EN[wd]}, ${dateLabel(date)}`
            title.dir = 'ltr'
            if (hol) holName = holLabel(hol)
            else if (isWeekendDow(wd)) holName = isJalali ? 'Friday (weekend)' : 'Weekend'
          }
          // Holiday/event badge at the top of the detail panel — the event
          // variant rides the muted observance ink (M46/J3, D-234).
          const holBadgeHtml = holName ? `<li class="cal-day-holiday"><span class="cal-hol-badge${holIsEvent ? ' cal-hol-event' : ''}">${escAttr(holName)}</span></li>` : ''
          const escH = (s) => String(s || '').replace(/[&<>"']/g, (c) => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))
          if (!items.length && !holName) {
            list.innerHTML = `<li class="muted">${_t('calendar.nothing', 'Nothing due on this day.')}</li>`
          } else {
            list.innerHTML = holBadgeHtml + items.map((it) => {
              // Day-bound notes (0028): stickies render as colored chips, plain notes as
              // note rows — both deletable right here without leaving the calendar.
              if (it.kind === 'note') {
                if (it.sticky) {
                  return `<li class="cal-day-sticky" style="--sticky-bg:${STICKY_COLORS[it.color] || STICKY_COLORS.yellow}"><span class="cal-day-sticky-text">${escH(it.title)}</span><button type="button" class="cal-note-x" data-note-del="${it.id}" aria-label="${_t('common.delete', 'Delete')}">✕</button></li>`
                }
                return `<li class="cal-day-item cal-day-note"><span class="cal-note-glyph" aria-hidden="true">📝</span><span class="cal-day-note-text">${escH(it.title)}</span><button type="button" class="cal-note-x" data-note-del="${it.id}" aria-label="${_t('common.delete', 'Delete')}">✕</button></li>`
              }
              const kindLabel = it.kind === 'sadhana' ? _t('calendar.sadhana', 'To-do') : it.kind === 'task' ? _t('calendar.task', 'Task') : _t('calendar.project', 'Project')
              const doneMark = it.done ? '✓ ' : ''
              const statusBadge = it.status ? ` <span class="badge badge-${it.status}">${it.status}</span>` : ''
              const t = escH(it.title)
              // 22-a #2: tasks are deletable in place — quadrant tasks (the ones this page
              // adds) soft-delete via /api/sadhana/tasks/:id; client-project tasks hard
              // delete via the user-scoped /api/tasks/:id. Projects stay undeletable from
              // a date view (too destructive for a calendar row).
              const delKind = it.kind === 'sadhana' ? 'sadhana' : it.kind === 'task' ? 'ptask' : ''
              const delBtn = delKind
                ? `<button type="button" class="cal-note-x" data-task-del="${it.id}" data-del-kind="${delKind}" aria-label="${_t('common.delete', 'Delete')}" title="${_t('common.delete', 'Delete')}">✕</button>`
                : ''
              return `<li class="cal-day-item"><a href="${it.href}">${doneMark}${t}</a><span class="cal-kind">${kindLabel}</span>${statusBadge}${delBtn}</li>`
            }).join('')
          }
          // Day creators: reset any open composer + errors when the panel (re)opens.
          closeComposers()
          panel.hidden = false
        }

        // After a navigation jump (Task 24 #1): open the focused day's panel — the title
        // literally shows which day the jump landed on («پنجشنبه ۱۴ شهریور ۱۴۰۵»).
        function openSelPanel() {
          showDay(selISO, lastByDay[selISO] || [], lastFlags)
          document.getElementById('cal-day-detail')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
        }

        // Navigation: prev/next arrows move through the active calendar's months (pure
        // month flips — the focused-day ring follows when it lands inside them).
        function prevMonth() {
          if (curMonth === 1) { curMonth = 12; curYear-- } else curMonth--
          loadCurrent()
        }
        function nextMonth() {
          if (curMonth === 12) { curMonth = 1; curYear++ } else curMonth++
          loadCurrent()
        }
        function goToday() {
          selISO = todayISO()
          cursorFromDate(selISO)
          loadCurrent().then(openSelPanel).catch(() => {})
        }

        document.getElementById('cal-prev')?.addEventListener('click', prevMonth)
        document.getElementById('cal-next')?.addEventListener('click', nextMonth)
        document.getElementById('cal-today')?.addEventListener('click', goToday)

        // Task 24 #1: «هفته بعد»/«ماه بعد» land on THE EXACT DAY, chained from the
        // focused day (today initially, or whatever day was clicked/jumped last):
        //   هفته بعد  → same weekday, +7 days (e.g. ۷ شهریور → ۱۴ شهریور)
        //   ماه بعد   → the SAME DAY NUMBER in the next month of the active calendar
        //               (۷ شهریور → ۷ مهر; ۳۱ مهر → ۳۰ آبان clamped to month length)
        // The target day gets the .selected ring and its detail panel opens.
        function jumpWeek(n) {
          const d = fromISO(selISO)
          d.setDate(d.getDate() + n)
          selISO = isoOf(d)
          cursorFromDate(selISO)
          loadCurrent().then(openSelPanel).catch(() => {})
        }
        function jumpMonth(n) {
          if (isJalali) {
            const d = fromISO(selISO)
            const j = toJ(d.getFullYear(), d.getMonth() + 1, d.getDate())
            let jy = j.jy, jm = j.jm + n
            while (jm > 12) { jm -= 12; jy++ }
            while (jm < 1) { jm += 12; jy-- }
            const len = monthMeta(jy, jm).days
            const g = toG(jy, jm, Math.min(j.jd, len))
            selISO = `${g.gy}-${pad(g.gm)}-${pad(g.gd)}`
          } else {
            const d = fromISO(selISO)
            const first = new Date(d.getFullYear(), d.getMonth() + n, 1)
            const len = new Date(first.getFullYear(), first.getMonth() + 1, 0).getDate()
            selISO = isoOf(new Date(first.getFullYear(), first.getMonth(), Math.min(d.getDate(), len)))
          }
          cursorFromDate(selISO)
          loadCurrent().then(openSelPanel).catch(() => {})
        }
        document.getElementById('cal-next-week')?.addEventListener('click', () => jumpWeek(7))
        document.getElementById('cal-next-month')?.addEventListener('click', () => jumpMonth(1))

        // ---- Calendar-system switch (Task 24 #4 + M46/J2, D-233: THE SYNC LAW) --
        // ONE shared state (hibana.calSys), THREE writers — the main grid's
        // switcher, the rail mini-calendar's own switcher (nav.js), and the
        // Settings row. Every writer applies + dispatches the document-level
        // 'hibana:calsys' event; every listener only READS and repaints (no
        // re-dispatch — no loops by construction). The rail's flip moves this
        // grid in the same beat, and this grid's flip moves the rail.
        function syncSysButtons() {
          document.querySelectorAll('[data-cal-sys]').forEach((b) => {
            b.classList.toggle('on', (b.dataset.calSys === 'jalali') === isJalali)
            b.setAttribute('aria-pressed', String((b.dataset.calSys === 'jalali') === isJalali))
          })
        }
        function applySys(sys, { dispatch = false } = {}) {
          calSys = sys
          try { localStorage.setItem('hibana.calSys', sys) } catch { /* private mode */ }
          isJalali = sys === 'jalali'
          syncSysButtons()
          cursorFromDate(selISO) // keep the view anchored on the same real date
          loadCurrent()
          if (dispatch) document.dispatchEvent(new CustomEvent('hibana:calsys', { detail: { sys } }))
        }
        syncSysButtons()
        document.querySelectorAll('[data-cal-sys]').forEach((btn) => {
          btn.addEventListener('click', () => {
            const sys = btn.dataset.calSys
            if (sys === calSys) return
            applySys(sys, { dispatch: true })
          })
        })
        // The OTHER writers' flips (the rail switcher + the Settings row) land
        // here — read-only, never re-dispatched. sys: 'jalali' | 'gregorian'
        // | null (null = follow language, the Settings row's auto option).
        ctx.on('hibana:calsys', (e) => {
          const sys = e && e.detail ? e.detail.sys : undefined
          if (sys === 'jalali' || sys === 'gregorian') {
            if (sys === calSys) return
            calSys = sys
            isJalali = sys === 'jalali'
          } else if (sys === null) {
            if (calSys === null) return
            calSys = null
            isJalali = lang === 'fa'
          } else return
          syncSysButtons()
          cursorFromDate(selISO)
          loadCurrent()
        })
        // The country setting flip (Settings → Holidays) re-flags the open
        // month without leaving the calendar — read-only, the same beat.
        ctx.on('hibana:calhol', () => {
          readHolCountry()
          loadCurrent()
        })

        // ---- Legend drag-to-day (Task 24 #5) ----------------------------------------
        // The four kind dots are draggable (native HTML5 DnD + touch-drag.js long-press
        // on mobile). Dropping one on a day opens that day's panel with the matching
        // creator: project → new project due that day · task → client-project task due
        // that day · sadhana → the quadrant to-do composer · note → the day-note composer.
        let legendDrag = null
        let dropOver = null
        const clearDropOver = () => { if (dropOver) { dropOver.classList.remove('cal-drop'); dropOver = null } }
        ctx.on('dragstart', (e) => {
          const it = e.target.closest ? e.target.closest('[data-legend-kind]') : null
          if (!it) return
          legendDrag = it.dataset.legendKind
          try { e.dataTransfer.effectAllowed = 'copy'; e.dataTransfer.setData('text/plain', legendDrag) } catch { /* synthetic events carry their own dt */ }
          it.classList.add('dragging')
        })
        ctx.on('dragend', (e) => {
          legendDrag = null
          clearDropOver()
          document.querySelectorAll('.cal-legend-item.dragging').forEach((el) => el.classList.remove('dragging'))
        })
        const calGrid = document.getElementById('cal-grid')
        calGrid?.addEventListener('dragover', (e) => {
          if (!legendDrag) return
          const cell = e.target.closest ? e.target.closest('.cal-cell[data-date]') : null
          if (!cell) return
          e.preventDefault()
          try { e.dataTransfer.dropEffect = 'copy' } catch { /* synthetic */ }
          if (dropOver !== cell) { clearDropOver(); dropOver = cell; cell.classList.add('cal-drop') }
        })
        calGrid?.addEventListener('dragleave', (e) => {
          const cell = e.target.closest ? e.target.closest('.cal-cell[data-date]') : null
          if (cell && cell === dropOver && !cell.contains(e.relatedTarget)) clearDropOver()
        })
        calGrid?.addEventListener('drop', (e) => {
          if (!legendDrag) return
          const cell = e.target.closest ? e.target.closest('.cal-cell[data-date]') : null
          if (!cell) return
          e.preventDefault()
          const kind = legendDrag
          const date = cell.dataset.date
          legendDrag = null
          clearDropOver()
          document.querySelectorAll('.cal-legend-item.dragging').forEach((el) => el.classList.remove('dragging'))
          showDay(date, lastByDay[date] || [], lastFlags)
          if (kind === 'note') toggleComposer('cal-note-form', 'cal-add-note')
          else if (kind === 'sadhana') toggleComposer('cal-task-form', 'cal-add-task', fillQuadSelect)
          else if (kind === 'task') toggleComposer('cal-ctask-form', null, fillProjectSelect)
          else if (kind === 'project') toggleComposer('cal-project-form', null, fillProjectStatusSelect)
          document.getElementById('cal-day-detail')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
        })

        document.getElementById('cal-day-close')?.addEventListener('click', () => {
          document.getElementById('cal-day-detail').hidden = true
          closeComposers()
        })

        // ---- Right-click day menu (22-a #6) ---------------------------------------
        // contextmenu on any calendar day opens the three day-creators for that date,
        // reusing the exact add-flows the day panel already has (showDay sets the target
        // day, toggleComposer opens the matching form). Closes on outside click / Esc.
        let calMenu = null
        function closeCalMenu() {
          if (calMenu) { calMenu.remove(); calMenu = null }
        }
        function openCalMenu(date, x, y) {
          closeCalMenu()
          showDay(date, lastByDay[date] || [], lastFlags) // target day + panel
          calMenu = document.createElement('div')
          calMenu.className = 'cal-ctx-menu'
          calMenu.setAttribute('role', 'menu')
          calMenu.innerHTML = `
            <div class="cal-ctx-date">${escAttr(dateLabel(date))}</div>
            <button type="button" role="menuitem" data-act="note">${_t('calendar.newNote', 'New note')}</button>
            <button type="button" role="menuitem" data-act="task">${_t('calendar.newTask', 'New task')}</button>
            <button type="button" role="menuitem" data-act="sticky">${_t('calendar.newSticky', 'New sticky note')}</button>`
          calMenu.addEventListener('click', (e) => {
            const b = e.target.closest('[data-act]')
            if (!b) return
            const act = b.dataset.act
            closeCalMenu()
            if (act === 'note') toggleComposer('cal-note-form', 'cal-add-note')
            else if (act === 'task') toggleComposer('cal-task-form', 'cal-add-task', fillQuadSelect)
            else if (act === 'sticky') toggleComposer('cal-sticky-form', 'cal-add-sticky', renderStickyColors)
            document.getElementById('cal-day-detail')?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
          })
          document.body.appendChild(calMenu)
          // Clamp inside the viewport (clientX/Y are viewport coords — direction-agnostic,
          // so RTL needs no special casing). Fixed positioning keeps it under the cursor.
          const r = calMenu.getBoundingClientRect()
          calMenu.style.left = `${Math.max(8, Math.min(x, window.innerWidth - r.width - 8))}px`
          calMenu.style.top = `${Math.max(8, Math.min(y, window.innerHeight - r.height - 8))}px`
          calMenu.querySelector('button')?.focus()
        }
        document.getElementById('cal-grid')?.addEventListener('contextmenu', (e) => {
          const cell = e.target.closest('[data-date]')
          if (!cell) return
          e.preventDefault()
          openCalMenu(cell.dataset.date, e.clientX, e.clientY)
        })
        // ctx.on (document-level) so soft navigation auto-removes these listeners.
        ctx.on('click', (e) => { if (calMenu && !calMenu.contains(e.target)) closeCalMenu() }, true)
        ctx.on('keydown', (e) => { if (e.key === 'Escape') closeCalMenu() })
        window.addEventListener('resize', closeCalMenu)
        ctx.on('scroll', closeCalMenu, true)

        // ---- Day creators: sticky note / quadrant task / plain note / project / client task ----
        const COMPOSERS = ['cal-sticky-form', 'cal-task-form', 'cal-note-form', 'cal-project-form', 'cal-ctask-form']
        function closeComposers() {
          for (const id of COMPOSERS) {
            const f = document.getElementById(id)
            if (f) { f.hidden = true; f.reset() }
          }
          const err = document.getElementById('cal-add-error')
          if (err) { err.hidden = true; err.textContent = '' }
          for (const id of ['cal-add-sticky', 'cal-add-task', 'cal-add-note']) {
            document.getElementById(id)?.setAttribute('aria-expanded', 'false')
          }
        }
        function toggleComposer(formId, btnId, prep) {
          const form = document.getElementById(formId)
          const wasHidden = !form || form.hidden
          closeComposers()
          if (!wasHidden) return
          if (prep) prep()
          form.hidden = false
          if (btnId) document.getElementById(btnId)?.setAttribute('aria-expanded', 'true')
          const first = form.querySelector('textarea, input, select')
          if (first) first.focus()
        }
        const calErr = (msg) => {
          const el = document.getElementById('cal-add-error')
          if (el) { el.textContent = msg; el.hidden = false }
        }
        async function dayRefresh() {
          // Re-fetch the month (new dots) and repaint the open day panel with fresh items.
          await loadCurrent()
          if (curDay) showDay(curDay.date, lastByDay[curDay.date] || [], lastFlags)
        }

        // Sticky color dots (same palette + names as the notebook hover picker).
        function renderStickyColors() {
          const wrap = document.getElementById('cal-sticky-colors')
          if (!wrap) return
          wrap.innerHTML = Object.entries(STICKY_COLORS).map(([name, hex]) => {
            const label = _t(`calendar.color_${escAttr(name)}`, escAttr(name))
            return `<button type="button" class="cal-color-dot${stickyColor === name ? ' active' : ''}" data-color="${escAttr(name)}" style="background:${escAttr(hex)}" role="radio" aria-checked="${String(stickyColor === name)}" aria-label="${escAttr(label)}" title="${escAttr(label)}"></button>`
          }).join('')
        }
        document.getElementById('cal-sticky-colors')?.addEventListener('click', (e) => {
          const b = e.target.closest('[data-color]')
          if (!b) return
          stickyColor = b.dataset.color
          renderStickyColors()
        })

        // Quadrant picker: names come from the board (custom names respected), localized
        // for the active language; the defaults mirror sadhana.ts if the fetch fails.
        async function loadQuads() {
          if (quadsCache) return quadsCache
          try {
            const res = await fetch('/api/sadhana')
            const data = res.ok ? await res.json() : null
            if (data && Array.isArray(data.quads) && data.quads.length) {
              quadsCache = data.quads.map((q) => ({ id: q.id, icon: q.icon, name: lang === 'fa' ? q.name_fa : q.name_en }))
              return quadsCache
            }
          } catch { /* offline → defaults below */ }
          quadsCache = [
            { id: 1, icon: '⚙️', name: lang === 'fa' ? 'امروز' : 'Today' },
            { id: 3, icon: '🚨', name: lang === 'fa' ? 'فوری و باارزش' : 'Urgent & High Value' },
            { id: 2, icon: '🏔️', name: lang === 'fa' ? 'استراتژیک' : 'Strategic' },
            { id: 4, icon: '🍃', name: lang === 'fa' ? 'شخصی و احساسی' : 'Personal & Sentimental' },
          ]
          return quadsCache
        }
        async function fillQuadSelect() {
          const sel = document.getElementById('cal-task-quad')
          if (!sel) return
          const quads = await loadQuads()
          // Only repaint when the options actually changed (a repaint mid-selection
          // would reset the user's pick; loadQuads caches per language so this is cheap).
          const want = quads.map((q) => `${q.id}:${q.name}`).join('|')
          const have = [...sel.options].map((o) => `${o.value}:${o.textContent.replace(/^\S+\s/, '')}`).join('|')
          if (want !== have) sel.innerHTML = quads.map((q) => `<option value="${q.id}">${esc(q.icon)} ${esc(q.name)}</option>`).join('')
        }

        // Project picker (Task 24 #5, client-task composer): the user's projects.
        async function loadProjects() {
          if (projectsCache) return projectsCache
          try {
            const res = await fetch('/api/projects')
            const data = res.ok ? await res.json() : null
            if (data && Array.isArray(data.projects)) projectsCache = data.projects
          } catch { /* offline → empty */ }
          return projectsCache || []
        }
        async function fillProjectSelect() {
          const sel = document.getElementById('cal-ctask-project')
          if (!sel) return
          const projects = await loadProjects()
          if (!projects.length) {
            sel.innerHTML = `<option value="">${_t('calendar.noProjects', 'No projects yet — create one first')}</option>`
            return
          }
          sel.innerHTML = projects.map((p) => `<option value="${p.id}">${escAttr(p.title)}</option>`).join('')
        }
        function fillProjectStatusSelect() {
          const sel = document.getElementById('cal-project-status')
          if (!sel) return
          sel.innerHTML = PROJECT_STATUSES.map((s) => `<option value="${esc(s)}">${_t('status.' + s, s)}</option>`).join('')
        }

        document.getElementById('cal-add-sticky')?.addEventListener('click', () => {
          toggleComposer('cal-sticky-form', 'cal-add-sticky', renderStickyColors)
        })
        document.getElementById('cal-add-task')?.addEventListener('click', () => {
          toggleComposer('cal-task-form', 'cal-add-task', fillQuadSelect)
        })
        document.getElementById('cal-add-note')?.addEventListener('click', () => {
          toggleComposer('cal-note-form', 'cal-add-note')
        })

        document.getElementById('cal-sticky-form')?.addEventListener('submit', async (e) => {
          e.preventDefault()
          const text = document.getElementById('cal-sticky-text').value.trim()
          if (!text || !curDay) return
          try {
            const res = await fetch('/api/notes', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ kind: 'note', content: text, color: stickyColor, note_date: curDay.date, sticky: true }),
            })
            if (!res.ok) throw new Error(String(res.status))
            window.hibana?.toast(_t('calendar.stickyAdded', 'Sticky note added'), 'ok')
            await dayRefresh()
          } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
        })

        document.getElementById('cal-task-form')?.addEventListener('submit', async (e) => {
          e.preventDefault()
          const title = document.getElementById('cal-task-title').value.trim()
          if (!title || !curDay) return
          try {
            const quad = Number(document.getElementById('cal-task-quad').value || 1)
            const res = await fetch('/api/sadhana/tasks', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ quadrant: quad, title, due_date: curDay.date }),
            })
            if (!res.ok) throw new Error(String(res.status))
            window.hibana?.toast(_t('calendar.taskAdded', 'Task added'), 'ok')
            await dayRefresh()
          } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
        })

        document.getElementById('cal-note-form')?.addEventListener('submit', async (e) => {
          e.preventDefault()
          const text = document.getElementById('cal-note-text').value.trim()
          if (!text || !curDay) return
          try {
            const res = await fetch('/api/notes', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ kind: 'note', content: text, note_date: curDay.date, sticky: false }),
            })
            if (!res.ok) throw new Error(String(res.status))
            window.hibana?.toast(_t('calendar.noteAdded', 'Note added'), 'ok')
            await dayRefresh()
          } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
        })

        // Task 24 #5: legend-drop composers — a whole project due this day (creates it
        // with that due date + chosen stage) and a client-project task due this day.
        document.getElementById('cal-project-form')?.addEventListener('submit', async (e) => {
          e.preventDefault()
          const title = document.getElementById('cal-project-title').value.trim()
          if (!title || !curDay) return
          const status = document.getElementById('cal-project-status').value || 'spark'
          try {
            const res = await fetch('/api/projects', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ title, status, due_date: curDay.date }),
            })
            if (!res.ok) throw new Error(String(res.status))
            window.hibana?.rail?.refresh?.() // S148: the rail's projects section follows the legend-drop create in the same beat
            window.hibana?.toast(_t('calendar.projectAdded', 'Project added'), 'ok')
            await dayRefresh()
          } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
        })

        document.getElementById('cal-ctask-form')?.addEventListener('submit', async (e) => {
          e.preventDefault()
          const title = document.getElementById('cal-ctask-title').value.trim()
          const projectId = document.getElementById('cal-ctask-project').value
          if (!title || !projectId || !curDay) return
          try {
            const res = await fetch(`/api/projects/${projectId}/tasks`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ title, due_date: curDay.date }),
            })
            if (!res.ok) throw new Error(String(res.status))
            window.hibana?.toast(_t('calendar.taskAdded', 'Task added'), 'ok')
            await dayRefresh()
          } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
        })

        // Delete a day note / sticky straight from the day panel (soft delete, same as the notebook).
        document.getElementById('cal-day-list')?.addEventListener('click', async (e) => {
          const noteBtn = e.target.closest('[data-note-del]')
          if (noteBtn) {
            try {
              const res = await fetch(`/api/notes/${noteBtn.dataset.noteDel}`, { method: 'DELETE' })
              if (!res.ok) throw new Error(String(res.status))
              window.hibana?.toast(_t('calendar.deleted', 'Deleted'), 'ok')
              await dayRefresh()
            } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
            return
          }
          // Delete a task from the day panel (22-a #2): quadrant tasks → sadhana soft
          // delete; client-project tasks → /api/tasks/:id. Same «حذف شد» toast as notes.
          const taskBtn = e.target.closest('[data-task-del]')
          if (taskBtn) {
            const delUrl = taskBtn.dataset.delKind === 'ptask'
              ? `/api/tasks/${taskBtn.dataset.taskDel}`
              : `/api/sadhana/tasks/${taskBtn.dataset.taskDel}`
            try {
              const res = await fetch(delUrl, { method: 'DELETE' })
              if (!res.ok) throw new Error(String(res.status))
              window.hibana?.toast(_t('calendar.deleted', 'Deleted'), 'ok')
              await dayRefresh()
            } catch { calErr(_t('calendar.addFailed', "Couldn't save — try again.")) }
          }
        })

        // RTL the grid when Jalali (the weekday row + cells flow the same, but the page
        // direction is handled by the html[lang="fa"] rule in app.css for the whole tree).
        // S70: a deep-linked day (?date=…) opens its day panel right after the first grid
        // render — the same goToday() contract (ring + panel + scroll into view), so a
        // notebook chip click lands you ON the pinned day with its items visible.
        loadCurrent().then(() => { if (deepLinkedISO) openSelPanel() }).catch(() => {})

        // Language-race fix (same class as the Alpine label races fixed 2026-08-29):
        // the calendar system default follows the user's language, which resolves from an
        // async /api/auth/me fetch — AFTER this mount ran. On a hard load, boot.js mounts
        // page defs on alpine:init and Alpine loads BEFORE i18n.js, so window.hibanaI18n
        // doesn't even exist yet here — reach it via the 'hibana:i18n' DOM event instead
        // (fired at the end of every apply()). Handler is idempotent: language labels
        // refresh, and the system only switches when the user hasn't pinned one.
        const repaintAfterI18n = () => {
          const newLang = (window.hibanaI18n?.lang?.() || 'en')
          const langChanged = newLang !== lang
          lang = newLang
          syncSysButtons()
          // F10 (session 9): the profile timezone just resolved (hibanaI18n.tz()).
          // If the focused day is still the boot-day guess and the profile TZ moved
          // "today" (browser UTC 23:30 → Tehran is already tomorrow), re-target the
          // focus + the month cursor; the .today ring follows nowInTz() on its own.
          const tzToday = todayISO()
          if (selISO === bootTodayISO && tzToday !== bootTodayISO) {
            selISO = tzToday
            cursorFromDate(selISO)
          }
          if (!calSys) {
            const nj = lang === 'fa'
            if (nj !== isJalali) {
              isJalali = nj
              if (langChanged) quadsCache = null // quadrant labels re-localize on the next open
              const sel = document.getElementById('cal-task-quad')
              if (sel) sel.innerHTML = ''
              cursorFromDate(selISO)
            }
          }
          loadCurrent()
        }
        if (window.hibanaI18n?.ready) {
          window.hibanaI18n.ready.then(repaintAfterI18n).catch(() => {})
        }
        // ctx.on (not addEventListener) so soft navigation auto-removes this listener.
        ctx.on('hibana:i18n', repaintAfterI18n)

        // Soft-nav cleanup (nav.js calls this when another page mounts): drop the window
        // resize listener ctx.on can't own (resize fires on window, not document) and
        // dismiss any open right-click menu / drop highlight.
        return () => {
          window.removeEventListener('resize', closeCalMenu)
          closeCalMenu()
          clearDropOver()
          legendDrag = null
        }
      },
    })
