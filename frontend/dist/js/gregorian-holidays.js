// The Gregorian holiday register (M46/J3, D-234) — the jalali-holidays.js
// twin for the Gregorian calendar view. The owner's order: «in gregorian
// calender, dont show jalali events and holidays, show the global events, and
// holidays (the general ones so it's not country specific) with a setting in
// option to make it catered toward a nation's calender, for example if user
// switched to gregorian they be able to see holidays and events of
// Australia.»
//
// Provides `getHolidays(gy, gm, country)` → Map<dayNumber, {name, nameEn, type}>
// for one Gregorian month — the exact contract calendar-page.js's flagsMap
// already consumes for the Jalali register.
//
// Two registers, both DB-free and always-correct-by-construction:
//  1. GLOBAL — the general, non-country-specific observances (New Year's
//     Day, Christmas as holidays; Valentine's Day, International Women's Day,
//     April Fools', Earth Day, Halloween, Christmas Eve, New Year's Eve as
//     type:'event' — the muted observance badge, never off-day grammar).
//  2. COUNTRY — six national registers as RULES, not tables: fixed dates,
//     nth-weekday laws, the Anonymous Gregorian Easter for the movable family
//     (verified against the US Census table: 2026-04-05, 2027-03-28,
//     2028-04-16, 2029-04-01), and the per-country weekend-substitute law
//     (US: Sat→Fri before / Sun→Mon after; UK+AU+CA: the substitute Monday,
//     pushed to Tuesday when the Monday is already a holiday — e.g. Boxing
//     Day Sun 2027 → Tue Dec 28; FR/DE: no substitutes, the day is the day).
//
// The AU set is the nationwide-majority register per the RBA's own 2026
// table: the seven national core days + Easter Saturday + Easter Sunday +
// the King's Birthday on the 2nd Monday of June («(most states)» — QLD rides
// the 1st Mon Oct, WA late Sep); Anzac Day never substitutes (most states);
// Boxing Day observes Monday Dec 28 2026. Names carry fa + en; the label's
// own language follows the UI register (holLabel), never this module.

;(() => {
  // ---- Anonymous Gregorian Easter (computus) -------------------------------
  function easterSunday(gy) {
    const a = gy % 19
    const b = ~~(gy / 100), c = gy % 100
    const d = ~~(b / 4), e = b % 4
    const f = ~~((b + 8) / 25), g = ~~((b - f + 1) / 3)
    const h = (19 * a + b - d - g + 15) % 30
    const i = ~~(c / 4), k = c % 4
    const l = (32 + 2 * e + 2 * i - h - k) % 7
    const m = ~~((a + 11 * h + 22 * l) / 451)
    return { m: ~~((h + l - 7 * m + 114) / 31), d: ((h + l - 7 * m + 114) % 31) + 1 }
  }

  // ---- Date helpers (UTC math — no DST drift) -------------------------------
  const utcOf = (gy, m, d) => Date.UTC(gy, m - 1, d)
  const dowOf = (gy, m, d) => new Date(utcOf(gy, m, d)).getUTCDay() // 0=Sun..6=Sat
  const addDays = (gy, md, n) => {
    const t = new Date(utcOf(gy, md.m, md.d) + n * 86400000)
    return { m: t.getUTCMonth() + 1, d: t.getUTCDate() }
  }
  // The n-th <weekday> of <month> (weekday 0=Sun..6=Sat); n=0 → the LAST one.
  function nthWeekday(gy, month, weekday, n) {
    if (n > 0) {
      const firstDow = dowOf(gy, month, 1)
      const offset = (weekday - firstDow + 7) % 7 + (n - 1) * 7
      return { m: month, d: 1 + offset }
    }
    // Last <weekday>: walk back from the month's last day.
    let d = new Date(utcOf(gy, month + 1, 0)).getUTCDate()
    while (dowOf(gy, month, d) !== weekday) d--
    return { m: month, d }
  }
  // Victoria Day (CA): the Monday PRECEDING May 25 (always May 18–24).
  function mondayBefore(gy, month, day) {
    const back = (dowOf(gy, month, day) + 6) % 7 || 7 // Mon itself → 7 back
    return addDays(gy, { m: month, d: day }, -back)
  }

  // ---- The GLOBAL register (general, non-country-specific) ------------------
  // type:'holiday' = the full holiday grammar (badge + stripes + «تعطیل رسمی»);
  // type:'event'   = the muted observance badge — never a day off.
  const GLOBAL = [
    { m: 1, d: 1, name: 'سال نو میلادی', nameEn: "New Year's Day", type: 'holiday' },
    { m: 2, d: 14, name: 'روز والنتاین', nameEn: "Valentine's Day", type: 'event' },
    { m: 3, d: 8, name: 'روز جهانی زن', nameEn: "International Women's Day", type: 'event' },
    { m: 4, d: 1, name: 'روز دروغ آوریل', nameEn: "April Fools' Day", type: 'event' },
    { m: 4, d: 22, name: 'روز زمین', nameEn: 'Earth Day', type: 'event' },
    { m: 10, d: 31, name: 'هالووین', nameEn: 'Halloween', type: 'event' },
    { m: 12, d: 24, name: 'آستانهٔ کریسمس', nameEn: 'Christmas Eve', type: 'event' },
    { m: 12, d: 25, name: 'کریسمس', nameEn: 'Christmas Day', type: 'holiday' },
    { m: 12, d: 31, name: 'شب سال نو میلادی', nameEn: "New Year's Eve", type: 'event' },
  ]

  // ---- The national registers (rules; sub = the weekend-substitute law) ------
  // sub:'monday' — Sat→+2 / Sun→+1 (the substitute Monday; pushed to Tuesday
  //               when the Monday is already a holiday — the GB/AU gazette law)
  // sub:'us'     — US federal: Sat→the Friday before, Sun→the Monday after.
  const COUNTRY_RULES = {
    AU: (gy, E, push) => {
      const rel = (n) => addDays(gy, E, n)
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday', 'monday')
      push({ m: 1, d: 26 }, 'روز استرالیا', 'Australia Day', 'holiday', 'monday')
      push(rel(-2), 'جمعه نیک', 'Good Friday', 'holiday')
      push(rel(-1), 'شنبهٔ عید پاک', 'Easter Saturday', 'holiday')
      push(rel(0), 'یکشنبهٔ عید پاک', 'Easter Sunday', 'holiday')
      push(rel(1), 'دوشنبهٔ عید پاک', 'Easter Monday', 'holiday')
      push({ m: 4, d: 25 }, 'روز انزک', 'Anzac Day', 'holiday') // never substitutes (most states)
      const kb = nthWeekday(gy, 6, 1, 2)
      push(kb, 'تولد پادشاه (اغلب ایالت‌ها)', "King's Birthday (most states)", 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday', 'monday')
      push({ m: 12, d: 26 }, 'باکسینگ دی', 'Boxing Day', 'holiday', 'monday')
    },
    CA: (gy, E, push) => {
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday', 'monday')
      push(addDays(gy, E, -2), 'جمعه نیک', 'Good Friday', 'holiday')
      const vd = mondayBefore(gy, 5, 25)
      push(vd, 'روز ویکتوریا', 'Victoria Day', 'holiday')
      push({ m: 7, d: 1 }, 'روز کانادا', 'Canada Day', 'holiday', 'monday')
      const ld = nthWeekday(gy, 9, 1, 1)
      push(ld, 'روز کارگر', 'Labour Day', 'holiday')
      const tg = nthWeekday(gy, 10, 1, 2)
      push(tg, 'روز شکرگزاری', 'Thanksgiving', 'holiday')
      push({ m: 11, d: 11 }, 'روز یادبود', 'Remembrance Day', 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday')
    },
    FR: (gy, E, push) => {
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday')
      push(addDays(gy, E, 1), 'دوشنبهٔ عید پاک', 'Easter Monday', 'holiday')
      push({ m: 5, d: 1 }, 'روز کارگر', 'Labour Day', 'holiday')
      push({ m: 5, d: 8 }, 'سالروز پیروزی ۱۹۴۵', 'Victory in Europe Day', 'holiday')
      push(addDays(gy, E, 39), 'عروج مسیح', 'Ascension Day', 'holiday')
      push(addDays(gy, E, 50), 'دوشنبهٔ پنتکاست', 'Whit Monday', 'holiday')
      push({ m: 7, d: 14 }, 'روز ملی فرانسه', 'Bastille Day', 'holiday')
      push({ m: 8, d: 15 }, 'عروج مریم', 'Assumption Day', 'holiday')
      push({ m: 11, d: 1 }, 'روز قدیسان', "All Saints' Day", 'holiday')
      push({ m: 11, d: 11 }, 'آرمیستیس', 'Armistice Day', 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday')
    },
    DE: (gy, E, push) => {
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday')
      push(addDays(gy, E, -2), 'جمعه نیک', 'Good Friday', 'holiday')
      push(addDays(gy, E, 1), 'دوشنبهٔ عید پاک', 'Easter Monday', 'holiday')
      push({ m: 5, d: 1 }, 'روز کارگر', 'Labour Day', 'holiday')
      push(addDays(gy, E, 39), 'عروج مسیح', 'Ascension Day', 'holiday')
      push(addDays(gy, E, 50), 'دوشنبهٔ پنتکاست', 'Whit Monday', 'holiday')
      push({ m: 10, d: 3 }, 'روز وحدت آلمان', 'German Unity Day', 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday')
      push({ m: 12, d: 26 }, 'روز دوم کریسمس', 'Second Christmas Day', 'holiday')
    },
    GB: (gy, E, push) => {
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday', 'monday')
      push(addDays(gy, E, -2), 'جمعه نیک', 'Good Friday', 'holiday')
      push(addDays(gy, E, 1), 'دوشنبهٔ عید پاک', 'Easter Monday', 'holiday')
      const em = nthWeekday(gy, 5, 1, 1)
      push(em, 'تعطیل بانکی اوایل مه', 'Early May bank holiday', 'holiday')
      const sm = nthWeekday(gy, 5, 1, 0)
      push(sm, 'تعطیل بانکی بهار', 'Spring bank holiday', 'holiday')
      const su = nthWeekday(gy, 8, 1, 0)
      push(su, 'تعطیل بانکی تابستان', 'Summer bank holiday', 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday', 'monday')
      push({ m: 12, d: 26 }, 'باکسینگ دی', 'Boxing Day', 'holiday', 'monday')
    },
    US: (gy, E, push) => {
      push({ m: 1, d: 1 }, 'سال نو میلادی', "New Year's Day", 'holiday', 'us')
      const mlk = nthWeekday(gy, 1, 1, 3)
      push(mlk, 'روز مارتین لوتر کینگ', 'Martin Luther King Jr. Day', 'holiday')
      const pr = nthWeekday(gy, 2, 1, 3)
      push(pr, 'روز رؤسای‌جمهور', "Presidents' Day", 'holiday')
      const me = nthWeekday(gy, 5, 1, 0)
      push(me, 'روز یادبود', 'Memorial Day', 'holiday')
      push({ m: 6, d: 19 }, 'جونتین', 'Juneteenth', 'holiday', 'us')
      push({ m: 7, d: 4 }, 'روز استقلال', 'Independence Day', 'holiday', 'us')
      const la = nthWeekday(gy, 9, 1, 1)
      push(la, 'روز کارگر', 'Labor Day', 'holiday')
      const co = nthWeekday(gy, 10, 1, 2)
      push(co, 'روز کلمب', 'Columbus Day', 'holiday')
      push({ m: 11, d: 11 }, 'روز کهن‌سربازان', 'Veterans Day', 'holiday', 'us')
      const th = nthWeekday(gy, 11, 4, 4)
      push(th, 'روز شکرگزاری', 'Thanksgiving Day', 'holiday')
      push({ m: 12, d: 25 }, 'کریسمس', 'Christmas Day', 'holiday', 'us')
    },
  }

  const COUNTRIES = ['AU', 'CA', 'FR', 'DE', 'GB', 'US']

  // Resolve the country argument: null/'global'/unknown → the global register
  // alone; a known code → the global register + that nation's rules, the
  // nation's entry winning on a same-day collision (the more specific card).
  function yearEntries(gy, country) {
    const list = []
    const taken = new Set()
    const push = (md, name, nameEn, type, sub) => {
      const key = md.m + '-' + md.d
      if (taken.has(key)) return
      taken.add(key)
      list.push({ m: md.m, d: md.d, name, nameEn, type, sub })
    }
    for (const g of GLOBAL) push(g, g.name, g.nameEn, g.type)
    if (COUNTRIES.includes(country)) {
      // Country entries outrank the global card on the same day (e.g. 12/25):
      // drop the global twin first, then add the national card.
      const national = []
      const npush = (md, name, nameEn, type, sub) => national.push({ m: md.m, d: md.d, name, nameEn, type, sub })
      COUNTRY_RULES[country](gy, easterSunday(gy), npush)
      for (const n of national) {
        taken.delete(n.m + '-' + n.d)
        const gi = list.findIndex((x) => x.m === n.m && x.d === n.d)
        if (gi >= 0) list.splice(gi, 1)
      }
      for (const n of national) push(n, n.name, n.nameEn, n.type, n.sub)
    }
    // Weekend substitutes (the per-country law) — appended with their own
    // labels, so the actual day keeps its name AND the day-off is visible.
    const subs = []
    for (const e of list) {
      if (!e.sub) continue
      const dow = dowOf(gy, e.m, e.d)
      if (dow !== 0 && dow !== 6) continue
      let t
      if (e.sub === 'us') t = addDays(gy, e, dow === 6 ? -1 : 1)
      else {
        t = addDays(gy, e, dow === 6 ? 2 : 1) // Sat→Mon(+2), Sun→Mon(+1)
        while (taken.has(t.m + '-' + t.d)) t = addDays(gy, t, 1) // Mon taken → Tue
      }
      if (taken.has(t.m + '-' + t.d)) continue
      taken.add(t.m + '-' + t.d)
      subs.push({
        m: t.m, d: t.d,
        name: e.name + ' (تعطیل جبرانی)',
        nameEn: e.nameEn + (e.sub === 'us' ? ' (observed)' : ' (substitute day)'),
        type: e.type,
      })
    }
    return list.concat(subs)
  }
  function getHolidays(gy, gm, country) {
    const out = new Map()
    for (const e of yearEntries(gy, country)) {
      if (e.m === gm) out.set(e.d, { name: e.name, nameEn: e.nameEn, type: e.type })
    }
    return out
  }

  window.hibanaGregorianHolidays = { getHolidays, COUNTRIES }
})()
