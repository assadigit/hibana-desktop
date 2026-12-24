# The M46 spec — THE CALENDAR SYSTEM ROUND (D-232…D-237)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Owner's order: the v0.4.1.89 acceptance opener («IT looks much better now»)
+ the three calendar-system seeds (the rail switcher, the sync law, the
Gregorian holiday register with the nation setting), closing with the DT-1
reminder («both web and desktop versions must be affected»).
Audit: `docs/audits/2026-12-25-calendar-system-m46-audit.md` (the measured roots).

## Goal

The calendar SYSTEM becomes one shared, user-pinned choice across every
surface: the main grid's switcher, the rail mini-calendar's own new
switcher, and a real Settings row — all reading/writing one state, any flip
moving every surface in the same beat. In the Gregorian grid the Jalali
events/holidays retire; the GLOBAL (general, non-country-specific) events +
holidays render, plus an optional nation's own register picked in Settings
(Australia included — the owner's own named interest). On web first (S1),
consumed by the desktop island (S2), v0.4.1.90 / v0.1.113-desktop.

## Scope — in

- **D-232 (J1)**: the rail switcher (nav.js: the shared-state read + the
  compact segmented control in the rail-cal head + the system-keyed digits/
  direction/weekday header/stepping/upcoming-date labels).
- **D-233 (J2)**: the sync law (the `hibana:calsys` DOM event, the
  three-writer/reader-only law, the main grid's applySys, the Settings
  tri-state Calendar row replacing the disabled stub; the
  `hibana:calhol` sibling for the country setting).
- **D-234 (J3)**: public/js/gregorian-holidays.js (the NEW module: the
  global register + AU/CA/FR/DE/GB/US as rules — fixed dates, nth-weekday
  laws, the Anonymous Gregorian Easter, the per-country weekend-substitute
  entries; fa+en names) + the system-aware flagsMap (Jalali mode
  byte-unchanged) + the event/holiday type split (the muted event badge +
  the legend's Event item) + the Settings «Holidays (Gregorian view)»
  country select (`hibana.calHolCountry`, Global default).
- **D-235**: the ladder (gregorian-holidays.js v1 NEW + calendar-page.js
  v9→v10 + nav.js v47→v48 + settings-page.js v24→v25 + calendar.css v13→v14
  + layout.css v69→v70 + polish-batch.css v33→v34 [the event badge grammar]
  + the i18n trio [the new keys] + calendar.html + settings.html + sw.js
  hibana-v488→v489 + package.json 0.4.1.90) + the ladder-pin suites moved
  with the carriers.
- **D-236 (S2)**: the atomic island re-pin (5e288ccf/0.4.1.89 → the M46
  head/0.4.1.90; **the island count 128 → 129** — the new
  gregorian-holidays.js, the first move since M42's G03 bridge, the reason
  recorded) + the desktop.yml DT-1 twins + the probe family ×2 + the desktop
  teeth + THE RELEASE v0.1.113-desktop through the merge law.
- **D-237**: the records tail (RECON §80 + the PROGRESS M46
  header/row + worklog.md + the NEXT-SESSION-PROMPT refresh — this spec +
  the audit ride the ceremony commit; the web repo's worklog + Changelogs
  row 303 land with the S1 records).

## Scope — out

- Any backend/API/schema byte (both settings are client-side localStorage
  display preferences; the PATCH family never carries them).
- The Jalali register's own bytes (jalali-holidays.js stays byte-untouched;
  Jalali mode's holiday rendering is unchanged).
- The rail's holiday display (none exists today, none added — the rail keeps
  its due-dots-only grammar).
- The .ics export family, the deep links, the drag-to-plan dots, the
  composers, the tooltips, the responsive floors (the M45 preserve list).
- More nations than the six (the registry is additive by design — a future
  round extends the module's country table).

## Decisions

1. **The sync law = one state, three writers, read-only listeners** —
   `hibana.calSys` (null = follow language, the existing key) is the single
   source; the rail switcher, the main switcher, and the Settings row all
   write it + dispatch `hibana:calsys`; listeners only repaint (no
   re-dispatch — no loops by construction).
2. **The holiday country = `hibana.calHolCountry`** (absent = global), the
   `hibana.calSys` display-preference precedent — zero wire bytes; the
   server's derived `calendar_pref` field stays untouched (a display
   curiosity, never a client contract).
3. **The Gregorian register is RULES, not tables** — fixed dates + nth-weekday
   laws + the Anonymous Gregorian Easter (verified against the US Census
   table: 2026-04-05, 2027-03-28, 2028-04-16, 2029-04-01) + the per-country
   weekend-substitute laws (US/CA observed Fri/Mon, UK/AU substitute Monday,
   FR/DE none) — always correct for any year, no annual table maintenance.
4. **The AU register is the nationwide-majority set per the RBA's own 2026
   table** (the 7 national core days + Easter Saturday + Easter Sunday +
   King's Birthday 2nd-Mon-June "(most states)"; Anzac Day never substitutes;
   Boxing Day observes the Monday when it falls on a weekend — Dec 28 2026).
5. **Events ≠ holidays in the render grammar** — type:'event' (Valentine's,
   Halloween, …) shows a muted badge, no stripes, no «تعطیل رسمی», no
   off-day semantics; type:'holiday' keeps the full holiday grammar. The
   legend gains the Event item.
6. **The holiday names ride the module** (fa+en inside
   gregorian-holidays.js), the jalali-holidays.js precedent — data, not
   i18n-dict chrome; the parity gate counts only the new UI keys.

## Step-by-step plan

1. **S1 (hibana-source)**: the J1/J2/J3 bytes + the ladder (D-235) + the
   build + the teeth (verify ×2 + every gate) + the acceptance spec (the
   J1/J2/J3 arms ×2, the screenshot family docs/assets/m46/) + the full e2e
   family + the commit + the push + the release v0.4.1.90 (the CD's own
   gate chain).
2. **S2 (hibana-desktop)**: the atomic re-pin (sync-island.mjs PIN_REF/
   PIN_PACKAGE_VERSION + desktop.yml WEB_REF/WEB_VERSION + the regen + the
   gate --check **129**) + the probes ×2 (the m25c settings probe re-armed
   for the two new rows) + the Go teeth + the secrets scan + the D-165
   parse-check + the push + the merge law → THE RELEASE v0.1.113-desktop.
3. **The records tail (D-237)**: the web worklog + Changelogs row 303 +
   RECON §80 (M46) + the PROGRESS M46 rows + the
   NEXT-SESSION-PROMPT — zero product bytes.

## Done-criteria (the checklist)

- [x] The rail mini-calendar carries its own Jalali/Gregorian switcher;
      flipping it re-renders the rail's title/grid/direction/digits in the
      same beat (fa + en, light + dark).
- [x] Flipping EITHER switcher (or the Settings row) moves BOTH surfaces;
      the choice persists across reloads; the Settings Calendar row is a
      real tri-state select (Follow language / Jalali / Gregorian).
- [x] In the Gregorian grid NO Jalali event/holiday renders (the 2026-12-22
      badge the owner's own screenshot carried is gone in Gregorian mode);
      the global register renders (Christmas, New Year's Eve, Valentine's
      as events); picking Australia renders Australia Day/Anzac Day/the
      Boxing Day observed Dec 28 2026; the Jalali mode's badge on 2026-12-22
      stays (the regression arm).
- [x] The full web battery ×2 + the gates (cache-bust, i18n parity 1971/1971,
  css-bundles, bundle-size, precache +8 KB headroom, escape-lint 240) + the M46
  acceptance spec 6/6 ×2 + the impacted families + the full family on the CI lane.
- [x] The island gate --check **129** at the new pin ×2 (71fd8a56/0.4.1.90)
      + the desktop teeth + the merge-law release v0.1.113-desktop (the merge
      cecdc6d + the annotated tag) + both workers re-probed (sw hibana-v489,
      {ok, db:up, schema 78} ×2).
- [x] The records tail landed (RECON §80 + the PROGRESS M46 + the worklog +
      the prompt; the web worklog + the Changelogs row 303 rode the S1 commit).

credentials used, not stored
