# The M46 audit — THE CALENDAR SYSTEM ROUND (the owner's v0.4.1.89 acceptance + the three calendar-system seeds: the rail switcher, the sync law, the Gregorian holiday register)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-25 · Round: M46 (opened by the owner's message on the M45
generation — the NEXT-SESSION-PROMPT's own law: the owner's reports are the
seeds, the roots measured, never guessed) · Repos: hibana-desktop (full-port @ f3640b9 = the M45
records tail [RECON §79 + the PROGRESS M45 header/row + the worklog + the
prompt] on the fully-released v0.1.112-desktop generation; main @ 1f56217 =
the bot bump) + hibana-source (web main @ 5e288ccf = v0.4.1.89
— the exact head the island pins, 128 files, verified at the open).

## 1. The state at the open (verified live, never assumed)

- Web main = 5e288ccf (v0.4.1.89, package.json + the sw hibana-v488 header),
  clean tree at the clone; the island gate answers OK 128 @ 5e288ccf/0.4.1.89.
- The M45 round is LIVE and accepted: the owner's opener «IT looks much better
  now» is the M45 calendar refinement's acceptance (the nine-section brief's
  surfaces — the board layer, the integrated switcher, the flat indicators —
  no rework seeds from M45); v0.4.1.89 released 2026-12-24T13:30:52Z + CI green
  + the CD green + both workers live on sw hibana-v488 ({ok, db:up, schema 78}
  re-probed at the open: prod hibana.ir + hibana.aliassadi.workers.dev).
- THE LOGO LIVE PROBE ran at this open with the owner-supplied fresh
  test-account credential and answered **401 invalid_credentials** on
  hibana.ir (login POST /api/auth/login, the Origin-header CSRF gate satisfied
  first — the 403 «forbidden» of a bare curl is app.ts's T6 origin law, not a
  login verdict) — the M40 rotation class's TENTH session, honestly recorded;
  the owner's input stays (the current password or the eyeball).

## 2. The owner's order (verbatim, the three seeds + the acceptance)

0. «IT looks much better now, but the calender on sidebar doesnt have
   gregorian/jalali switcher. the sidebar calender needs a switcher, also when
   you switch to jalali on main calender, the sidebar keeps showing gregorian,
   they must sync with each other, with switchers for independent control.»
1. «in gregorian calender, dont show jalali events and holidays, show the
   global events, and holidays (the general ones so it's not country specific)
   with a setting in option to make it catered toward a nation's calender, for
   example if user switched to gregorian they be able to see holidays and
   events of Australia. (it's a personal matter for me).»
   — closing with the standing DT-1 reminder («every change we do in hibana
   web, must be applied to hibana desktop for a consistent experience»).

## 3. The measured roots (each verified at the repo head, file:line)

- **J1 (D-232) — the rail mini-calendar has no switcher and the wrong
  system source**: `renderRailCalendar` (nav.js:1111-1144) derives the
  displayed calendar from the UI LANGUAGE alone — `const fa = lang === 'fa'`
  (nav.js:1112-1113) — and never reads `localStorage 'hibana.calSys'`, the key
  the main grid's pinned system owns (calendar-page.js:14-18). The rail head
  (nav.js:1175-1180) renders only ‹ title ›; no switcher exists anywhere in
  the panel. So a Persian user with the grid pinned to Jalali under an EN
  interface (or any user who flips the main switcher) sees the rail keep the
  language-derived system — the owner's exact report («when you switch to
  jalali on main calender, the sidebar keeps showing gregorian»).
- **J2 (D-233) — no sync path exists at all**: the main switcher's flip
  handler (calendar-page.js:535-552) writes `hibana.calSys` and re-renders the
  MAIN grid only — no event fires, and nav.js owns no listener for a system
  flip (it listens for `hibana:i18n` only, nav.js's own repaint family).
  Nothing in the rail could ever flip the system either: the two surfaces are
  write-isolated. The Settings stub compounds it: settings.html:87-92 renders
  the Calendar select **disabled** («Follows your language — Farsi uses the
  Jalali calendar»), a placeholder never wired — settings-page.js:355 seeds
  `calendar_pref` from the server record and the save() PATCH (line 363-364)
  never sends it (the field is server-DERIVED from language, a display
  curiosity with no client control).
- **J3 (D-234) — the Jalali holiday register shows in BOTH systems**:
  `flagsMap` (calendar-page.js:168-181) consults `window.hibanaJalaliHolidays`
  for every displayed range regardless of the active system — the code's own
  comment records the pre-M46 law («Real holidays … stay visible in BOTH
  modes — a Persian user flipped to Gregorian still has those days off»).
  The owner's order reverses exactly this: in the Gregorian grid NO Jalali
  event or holiday may render; the Gregorian register must show the GENERAL
  (non-country-specific) events + holidays, plus an optional nation's own
  register. The tree owns exactly ONE holiday module — jalali-holidays.js
  (window.hibanaJalaliHolidays.getHolidays(jy, jm) → Map<day, {name, nameEn,
  type}>, the fixed Jalali table + the Intl islamic-umalqura lunar detection,
  jalali-holidays.js:102-141); NO Gregorian source, NO country concept exists
  anywhere in the storage or the settings family.

## 4. The fix (the web half, S1 — hibana-source @ the M46 head)

- **D-232 (J1) THE RAIL SWITCHER**: `renderRailCalendar` re-keys the system
  from the shared state (localStorage `hibana.calSys` > language fallback —
  the same `computeJalali` grammar calendar-page.js owns), and the rail head
  gains a compact two-chip Jalali/Gregorian segmented control (the .cal-sys
  quiet register, the rail's own sizing; localized through the i18n dict's
  existing calendar.jalali/calendar.gregorian pair + a rail-scope aria label;
  honest aria-pressed on both chips). The digits (`faDig`), the grid
  direction, the weekday header, the month stepping (`railCalStep` — today
  keyed on lang, the same re-key) and the upcoming list's localized dates all
  follow the ACTIVE SYSTEM instead of the language.
- **D-233 (J2) THE SYNC LAW**: ONE calendar-system state, THREE writers — the
  main grid's switcher, the rail's switcher, and the Settings row. Every
  writer writes the same `hibana.calSys` and dispatches the same
  `document`-level `hibana:calsys` DOM event (the `hibana:i18n` precedent);
  every listener only READS the state and repaints (never re-dispatches — no
  loops). nav.js listens (re-renders the open rail panel incl. the switcher's
  own .on state); calendar-page.js listens (applySys: the anchor-preserving
  re-render the [data-cal-sys] handler already owns); the settings row joins
  as a REAL tri-state select (Follow language / Jalali / Gregorian) replacing
  the disabled stub — zero API bytes, the PATCH never carries it.
- **D-234 (J3) THE GREGORIAN HOLIDAY REGISTER**: the NEW
  public/js/gregorian-holidays.js (the jalali-holidays.js twin:
  `window.hibanaGregorianHolidays.getHolidays(gy, gm, country)` → Map<day,
  {name, nameEn, type}>) carries the GLOBAL register (the general,
  non-country-specific observances — New Year's Day + Christmas as holidays;
  Valentine's Day, International Women's Day, April Fools', Earth Day,
  Halloween, Christmas Eve, New Year's Eve as EVENTS) and SIX national
  registers — Australia (the owner's own named interest), Canada, France,
  Germany, United Kingdom, United States — as RULES not tables (fixed dates,
  nth-weekday laws, the Anonymous Gregorian Easter for the movable family
  [verified: 2026-04-05, 2027-03-28, 2028-04-16, 2029-04-01 — the US Census
  table], and the weekend-substitute entries per country's own law: US/CA
  observed Mon/Fri, UK/AU substitute Mondays, FR/DE none). The AU set carries
  the nationwide-majority register per the RBA's own 2026 table (Easter
  Saturday + Easter Sunday + King's Birthday 2nd-Mon-June "(most states)";
  the Anzac Day NO-substitute rule; Boxing Day observed Dec 28 2026).
  `flagsMap` becomes system-aware: Jalali mode keeps the jalali module
  (byte-unchanged); Gregorian mode consults the gregorian module with the
  owner's country setting — the Jalali events/holidays NEVER render in the
  Gregorian grid again. The `type:'event'` observances render as a MUTED
  badge (no holiday stripes, no «تعطیل رسمی» label, no off-day grammar — the
  holiday grammar gates on type:'holiday'); the legend gains the Event item
  beside Holiday. The country setting lives in Settings → Preferences as a
  «Holidays (Gregorian view)» select (Global default; the six nations;
  localized names) writing `hibana.calHolCountry` + dispatching
  `hibana:calhol` (calendar-page.js re-flags the open month on it). The
  holiday NAMES (fa+en) ride the module like jalali-holidays.js — data, not
  i18n-dict chrome (the parity gate stays untouched by data bytes).

## 5. The verification (planned, the S1 battery)

- The full ladder ×2 (tsc · eslint 0/0 · vitest · the prod build ·
  portability · fn-shape · import-boundaries) + node --check on every
  touched JS + the gates (cache-bust movers · i18n parity · css-bundles ·
  bundle-size · precache · escape-lint).
- THE M46 ACCEPTANCE SPEC (e2e/m46-calendar-sys.spec.ts): J1 the rail
  switcher exists + flips the rail's own title/grid/direction (fa + en) ·
  J2 the sync law BOTH directions (rail→grid on the calendar page, grid→rail)
  + the persistence across reload + the Settings tri-state row · J3 the
  Gregorian register (NO jalali badge in the Gregorian grid on a known
  Jalali-holiday date — 25 Rajab 1448 = 2026-12-22, the owner's own
  screenshot's red badge · the global register rendering — Christmas +
  New Year's Eve in December · the event/holiday type split · the country
  setting: Australia → Australia Day + Anzac Day + the Boxing Day observed
  Dec 28 2026 · Jalali mode's regression: the 2026-12-22 badge STAYS) · the
  screenshot family docs/assets/m46/.

## 6. The desktop half (S2 — this repo)

- The atomic re-pin 5e288ccf/0.4.1.89 → the M46 head/0.4.1.90; **THE ISLAND
  COUNT MOVES 128 → 129** (the NEW public/js/gregorian-holidays.js joins the
  island manifest — the first count move since M42's G03 bridge file, the
  recorded reason rides the S2 commit + the PROGRESS row); the desktop.yml
  DT-1 twins + SYNC_REF; the probe family ×2 (the m25c settings probe re-arms
  for the two new Preferences rows; the m11 browser probe's calendar surface)
  + the m11 difftest ×2 + the Go teeth (gofmt 34 · vet linux+windows ·
  test -race ×2) · the merge law → THE RELEASE v0.1.113-desktop.

## 7. The recommended defaults (the owner pre-approves or answers)

1. **The sync law reads ONE state** (localStorage > language) with three
   writers — recommended, the owner's own «they must sync with each other,
   with switchers for independent control» (each surface carries its own
   switcher; any flip moves both).
2. **The country register ships six nations** (AU/CA/FR/DE/GB/US + Global
   default) — recommended; the registry is additive, a future round can add
   nations without schema bytes.
3. **The holiday country setting is client-side localStorage**
   (`hibana.calHolCountry`, the `hibana.calSys` precedent) — recommended:
   zero API/wire/schema bytes; a server-side preference would need a column +
   a PATCH arm for a display-only register.
4. **Events render as a muted badge, not a holiday** — recommended: the
   owner's «global events, and holidays» wording itself splits the two
   registers; Valentine's Day striped as a day off would be wrong.

credentials used, not stored
