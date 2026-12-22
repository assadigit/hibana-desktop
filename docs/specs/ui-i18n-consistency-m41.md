# The M41 spec — THE UI / I18N CONSISTENCY ROUND (the owner's 22 seeds, web + desktop, the DT-1 twin law)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-22 · Round: M41 ·
Audit: docs/audits/2026-12-22-ui-i18n-consistency-m41-audit.md (the recon's verified
citations + the honest deltas: F01's web probe ALIVE ×2, F03 NOT REPRODUCED, the
recycle's losses and the rebuild's equivalently-pinned replacements) ·
Slicing: **S1 the web half (hibana-source, one-to-two sessions — v0.4.1.85 dev →
prod)** → **S2 the desktop consumption half (hibana-desktop: the atomic re-pin
126→127 + the Go twins + the sync-island.mjs SOURCE edits + the v0.1.107-desktop
release through the merge law)** → the records tail. The web-first law owns the
order: ZERO desktop bytes before the web head exists. **NO build bytes before the
owner answers §5's gate questions** (the M25 ritual; this ceremony is the shaped
round awaiting the owner's gate).

## 0. The owner's order (verbatim)

1. The mandate, binding every seed: **"make sure these fixes are applied for both
   hibana web and desktop. so they become consistent."** — the DT-1 twin law, no
   exceptions.
2. The 22 seeds (the index; the audit §2 carries every seed's re-verified
   citation): F01-F22 as the audit lists them.
3. The pick: a fresh candidate from the M41 menu — "ANYTHING THE OWNER ORDERS".

## 1. Goal (plain language)

One consistency round across both artifacts: the settings + i18n surfaces speak
one language (the fa modals stop showing English buttons, the labels say
«تیره»/«شمسی»/«میلادی», the brand says «هیبانا» everywhere, the timezone picker
owns the world), the focus-mode bug stops resurrecting itself, the calendar
reads correctly at its edges + today's mark is visible, the guide stops
colliding with the toolbar, the counts sit centered in their badges, the
whiteboard's coordinates land where the pen touches, the gallery stops painting
broken glyphs, the desktop loses its redundant «کانبان» rows — and every fix
ships to BOTH the web and the desktop in one round.

## 2. Scope

**In:** the 22 seeds' web arms (S1) + their desktop twins (S2 — the re-pin, the
Go render twins, the sync-island.mjs source edits) + the records tail.

**Out of scope (recorded, not silently dropped):**
- ANY schema change — none owed (the timezone column already stores IANA keys;
  the focus-mode + calendar + gallery changes are pure front-end).
- The /api/export/calendar.ics ROUTE + the Settings export family (F15 removes
  the toolbar CHIP only).
- The `sw.js` `/api/*` always-network law — unchanged.
- The real-WebView2 evidence class (F12's root reproduce on a real Windows
  host) — the defensive fix ships; the root evidence stays the owner's machine.
- F03 — **ZERO bytes until the owner names the surface** (the audit's §2-F03:
  the citation does not reproduce at the pin on either tree).

## 3. Decisions (D-194…D-203)

- **D-194 (the owner's seed, F09):** the focus-mode manual OFF PERSISTS —
  "the LAST key stays" retires; a lane-head OFF writes the toggle OFF + clears
  the last-lane key; focus-mode-s237 + task-view-s238 re-point with the
  intent (never weakened).
- **D-195 (the rebuild's pin, F02):** the A1 one-row-button audit rides the
  category-row fix — the audit sweeps every wrapping button-row family at
  ≥1024px; the fix is the compact grammar (icon-leading labels + tighter
  paddings), not a one-off.
- **D-196 (the index's tag, F03):** the fa sentence reuse-verbatim rule STANDS
  as the law for any future drift — but the finding itself did not reproduce
  at the pin (the audit's §2-F03 proof); the seed carries zero bytes until the
  owner names the surface.
- **D-197 (the owner's seed, F07):** the timezone select becomes system-default
  + the 38 zoneinfo-verified zones (§7's table — the rebuild's list, every
  offset verified through Node's full-ICU IANA database at 2026-12-22T12:00Z);
  the option values stay IANA keys (zero backend bytes).
- **D-198 (the owner's seed, F04):** the confirm helper localizes — every
  confirmLabel/title/cancelLabel passes the house tC(key, enText) pair; **fa
  delete = «پاک کردن»** (the confirm-modal buttons only; the dictionary's
  common.delete «حذف» stays untouched elsewhere).
- **D-199 (the rebuild's pin, F13):** the راهنما rework is MOCK-FIRST — the
  mock (the new step list + the collision-free geometry, fa + en) goes to the
  owner BEFORE any tour bytes.
- **D-200 (the owner's seed, F22):** the note-editor modal takes the standard
  dialog proportions + the low-opacity black rim retires (the scope — editor
  only vs the whole .modal family — is §5's third question; the recommended
  default is the whole family).
- **D-201 (the rebuild's pin, F18):** the DPR-2 class is reproduce-first —
  the whiteboard fix earns bytes ONLY after a deviceScaleFactor-2
  reproduction; no reproduction, no fix, honestly recorded.
- **D-202 (the owner's seed, F05):** the brand grep-pin — after the fix,
  `rg "هبانا"` over BOTH repos answers ZERO, checked in the exit list.
- **D-203 (the owner's seed, F08):** the gallery placeholder asset joins the
  island manifest → the count moves 126 → 127 exactly once, inside the ONE
  atomic re-pin per D-170.

## 4. The arms (per seed; the audit's §2 is the evidence base)

### S1 — the web half (hibana-source)

- **F01 labels:** i18n-en.js `'Claude dark'` → `'Dark'`; i18n-fa.js
  «تیرهٔ کلود» → «تیره» (the settings key + the tour body's mention). The web
  toggle itself needs ZERO bytes (probe-verified alive ×2 — the audit's §2-F01;
  the owner's "dead" half is the desktop settings sheet = F12's class).
- **F02 the row + A1:** the `.pd-cat-row` action cluster compacts; the A1
  sweep covers every wrapping button-row family the audit names; FA widths
  re-checked at the carrier pages.
- **F04 the confirm family:** the 31 census sites (10 files) pass the
  tC(key,en) pair for confirmLabel/title/cancelLabel; the new fa nouns ride
  both dictionaries; «پاک کردن» = the delete button.
- **F05 the brand:** the 7 web sites (i18n-fa.js ×4, detail-helpers.ts:33,
  mcp/oauth.ts:432/458) flip to «هیبانا»; D-202's grep-pin to zero.
- **F06 the calendar options:** «میلادی» / «شمسی» exactly (the Latin tails
  retire from the fa values).
- **F07 the timezone select:** system-default + the §7 table's 38 zones
  (label style = §5's first answer); settings.html is a SHELL mover.
- **F08 the gallery placeholder:** the generated placeholder asset +
  gallery-page.js's onerror swap.
- **F09 the focus-mode persistence:** D-194's grammar (clearFocus writes OFF);
  focus-mode-s237 + task-view-s238 re-pointed.
- **F10 the switcher popover:** ONE anchor geometry both directions + the
  fa/en screenshot probe acceptance.
- **F13 the tour rework:** the mock FIRST (§5's fourth answer approves it);
  then the rework per the approved mock.
- **F14 the calendar edges:** the neighbor month's day numbers render
  muted/covered (`.cal-cell.empty` → the other-month grammar), both edges,
  Jalali + Gregorian.
- **F15 the .ics chip:** the toolbar chip retires (the route + Settings
  export stay); calendar.html is a SHELL mover; `calendar.exportIcs` leaves
  both dictionaries (the parity gate).
- **F16 the rail today:** nav.js's UTC-day retire (local-day grammar) +
  layout.css's is-today strengthens to the filled brand badge (the rebuild's
  proposal — the recycled spec's exact style was lost).
- **F17 the sadhana headings:** the q-title scale lifts (12.5px → the board's
  title grammar; the two breakpoints lift proportionally).
- **F18 the whiteboard DPR:** the deviceScaleFactor-2 reproduction FIRST
  (D-201); the fix rides only a reproduced drift.
- **F19 the whiteboard background:** the mock to the owner (§5's sixth
  answer); then the bytes.
- **F21 the count badges:** the owner's surface pointer (§5's seventh
  answer) + the fresh screenshot; the centering grammar hardens for both
  digit systems.
- **F22 the note-editor:** the standard proportions + the rim retire (the
  scope = §5's third answer).
- **The S1 ladder:** `bun run verify` ×2 (tsc · eslint · vitest · the prod
  build · portability · fn-shape · import-boundaries) + `node --check` on
  touched JS + `check-cache-bust` (the SHELL movers settings.html +
  calendar.html → the sw bump hibana-v481 → v482) + `check-i18n-parity` +
  escape-lint + bundle-size + css-bundles fresh + the e2e family (FA/RTL AND
  EN/LTR, light AND dark, desktop AND 390px; the focus/board/calendar/gallery
  arms re-pointed) + the D-202 grep-pin zero + the F01-style live probes ×2 →
  **the release v0.4.1.85** (CI ×2 + the release lane + the CD lane ×2) →
  both workers {ok, schema 78} re-probed ×2.

### S2 — the desktop consumption half (hibana-desktop)

- **B1 the atomic re-pin (D-170 + D-203):** the pin moves to the S1 head /
  v0.4.1.85 + the island manifest gains the F08 placeholder asset → the gate
  count 126 → 127; the desktop.yml DT-1 twins move together; the
  strip/kept/banned anchors re-recorded in the same edit for every S1-touched
  island file (the sync script's own loud-fail law).
- **B2 the Go twins:** detail_card.go:41's agent-chip title flips to
  «هیبانا» (the F05 twin); every other Go-rendered string the S1 arms moved
  is enumerated at build (`rg` over internal/ per family) and mirrored —
  expected: none beyond F05 (the labels family already carries its fa
  sentence — the audit's §2-F03 proof).
- **B3 the sync-island.mjs SOURCE edits (the generated-file law):** F12's
  defensive openSheet (the paint chain wrapped so showModal ALWAYS runs +
  each paint's failure logged, never fatal) + F11's census-proven fixes
  (only where the ×2 FA probe finds raw English) + F20's back-row removals
  (the scope per §5's fifth answer) — ALL in scripts/sync-island.mjs, then the
  island regenerated; ZERO hand edits under frontend/dist.
- **B4 the batteries + probes:** the sync-scenarios/localapi lanes at the new
  pin ×2; the island gate --check 127; the F-7 atomicity at every lane flip;
  the DPR-2 whiteboard probe rides the S1 e2e family; the desktop FA probes
  (F11's label census ×2; the settings sheet's theme/focus segments).
- **B5 the release + the records tail:** the v0.1.107-desktop rung through
  the merge law, verbatim the M40 ladder — CI ×2 CONSECUTIVE at the pushed
  full-port head → the --no-ff merge carrying BOTH versions (desktop 0.1.107 +
  island @ the new pin / web v0.4.1.85) → the autorelease's lockstep bump +
  the annotated tag → the tag lane ALL SIX → every digest re-checked →
  /releases/latest answers → both workers re-probed ×2 → RECON §75 + PROGRESS
  + the worklog + the next prompt.

## 5. The gate questions (the owner's answers before any build bytes)

**ANSWERED 2026-12-22 (the owner, in chat, verbatim intent):**

1. **The timezone label style (F07):** (a) `Tehran (GMT+3:30)` [recommended —
   the current row's own style]; (b) `Asia/Tehran — GMT+3:30`; (c) `Tehran`
   only. Free answer welcome.
   → **ANSWER: (a)** — `Tehran (GMT+3:30)`; the city + the offset, every
   option the same shape (the UTC row stays "UTC (GMT+0:00)").
2. **F11's already-clean confirmation:** keep the seed as census + probe ×2
   with fix-only-on-found [recommended], or skip it this round?
   → **ANSWER: keep** — census + double-probe, fix only if found.
3. **F22's clean-edge scope:** the note-editor modal only, or the whole
   `.modal` family [recommended — the round's consistency mandate]?
   → **ANSWER: the whole dialog family** (the `.modal` family) — the
   recommended option, per the round's own consistency mandate.
4. **F13's mock:** approve the mock-first gate for the راهنما rework
   [recommended], or skip the rework this round?
   → **ANSWER: build it directly** — "Do it. I dont want to see the mock,
   check with vlm yourself." (D-199 AMENDED by the owner: the mock-first
   gate is WAIVED; the rework ships this round; the acceptance = the agent's
   own VLM check of the rendered tour in fa + en on the board + the
   dashboard, plus the owner's eyeball on the live release.)
5. **F20's scope:** all eight کانبان back rows go [recommended], or keepers?
   → **ANSWER: all eight go** — remove all eight «کانبان» back rows.
6. **F19's mock:** pick after the build session's two rendered candidates
   (plain paper vs a quieter wider-pitch dot grid), or pre-answer now.
   → **ANSWER: pre-answered** — the QUIETER, WIDER dot grid (the
   wider-pitch dot grid, no mock round; build it directly).
7. **F21's surface:** which count badge (the rail counts / the kanban lane
   heads / the sprint list) — a fresh screenshot when convenient, or the
   free answer.
   → **ANSWER (free):** "the count for task item count for each quadrant in
   to-do-list boxes" — the per-quadrant TASK-ITEM COUNT badges in the
   to-do-list (کارها) boxes — the sadhana quadrant counts (the same surface
   F17 lifts).
   Plus the deltas: **F03's surface pointer** (which page shows the
   untranslated Labels hint — a screenshot or URL + string) — zero bytes
   until it lands.
   → **ANSWER: the SETTINGS page** — the owner names the settings surface;
   the build session hunts the untranslated Labels hint on the settings page
   (fa render) and shapes the bytes from the found string.

## 6. The character-code table (the §73 authority — every Farsi byte this round writes)

| The string | The why | Codes (U+…) |
| --- | --- | --- |
| تیره | the dark label (F01 settings + tour) | 062A 06CC 0631 0647 |
| پاک کردن | the fa confirm-delete button (D-198) | 067E 0627 06A9 0020 06A9 0631 062F 0646 |
| شمسی | the Shamsi option (F06) | 0634 0645 0633 06CC |
| میلادی | the Gregorian option (F06) | 0645 06CC 0644 0627 062F 06CC |
| هیبانا | the brand (F05) | 0647 06CC 0628 0627 0646 0627 |
| همگام‌سازی | the sync label (F11 — verified already-correct at the pin) | 0647 0645 06AF 0627 0645 200C 0633 0627 0632 06CC |

Every write is re-proven with codes at build time (`python3 ord`); the echo is
never evidence. The retired strings («تیرهٔ کلود», «هبانا») leave both trees and
the D-202 grep pins the brand.

## 7. The timezone table (F07's options; every offset verified through Node's full-ICU IANA database at 2026-12-22T12:00Z — the rebuild's list)

| Zone | Offset (standard) | Zone | Offset (standard) |
| --- | --- | --- | --- |
| Asia/Tehran | UTC+03:30 | Asia/Seoul | UTC+09:00 |
| Asia/Dubai | UTC+04:00 | Asia/Tokyo | UTC+09:00 |
| Asia/Baghdad | UTC+03:00 | Australia/Perth | UTC+08:00 |
| Asia/Kabul | UTC+04:30 | Pacific/Auckland | UTC+13:00 |
| Asia/Istanbul | UTC+03:00 | Europe/London | UTC+00:00 |
| Europe/Moscow | UTC+03:00 | Europe/Paris | UTC+01:00 |
| Asia/Riyadh | UTC+03:00 | Australia/Sydney | UTC+11:00 |
| Asia/Jerusalem | UTC+02:00 | Australia/Brisbane | UTC+10:00 |
| Asia/Baku | UTC+04:00 | Pacific/Honolulu | UTC-10:00 |
| Asia/Yerevan | UTC+04:00 | America/Anchorage | UTC-09:00 |
| Asia/Tashkent | UTC+05:00 | America/Los_Angeles | UTC-08:00 |
| Asia/Almaty | UTC+05:00 | America/Denver | UTC-07:00 |
| Asia/Karachi | UTC+05:00 | America/Chicago | UTC-06:00 |
| Asia/Kolkata | UTC+05:30 | America/Toronto | UTC-05:00 |
| Asia/Kathmandu | UTC+05:45 | America/New_York | UTC-05:00 |
| Asia/Dhaka | UTC+06:00 | America/Mexico_City | UTC-06:00 |
| Asia/Bangkok | UTC+07:00 | Asia/Singapore | UTC+08:00 |
| Asia/Jakarta | UTC+07:00 | Asia/Shanghai | UTC+08:00 |
| Asia/Hong_Kong | UTC+08:00 | Asia/Taipei | UTC+08:00 |

(38 zones + the UTC row + the system-default row = 40 options. The offsets are
the STANDARD-time offsets at the verification instant — DST zones shift per
the season; the label style per §5's first answer carries the offset or not.)

## 8. The carriers + the cache-bust ladder (the gate's answer is the record)

- The SHELL movers: **settings.html + calendar.html** → the sw cache-name
  bump **hibana-v481 → v482** + the SHELL re-fetch.
- The JS movers (every carrying page's `?v=` bumps): settings-page.js ·
  board-page.js · app.js · gallery-page.js · calendar-page.js · nav.js ·
  tour.js · whiteboard.js · i18n-en.js · i18n.js (its lazy i18n-fa.js
  injector literal) · sadhana-page.js (if F17's CSS pulls it) — the exact list
  is `check-cache-bust`'s own answer at build time.
- The CSS movers: quicknotes.css (F02) · layout.css (F16) ·
  sadhana-board.css (F17) · canvas.css (F19, if approved) · components.css
  (F22, per its scope) · devboard.css/projects-bundle.css (F21, per its
  surface) — `css-bundles` fresh at the build.
- The i18n movers: i18n-en.js + i18n-fa.js move TOGETHER (check-i18n-parity).
- The island movers (S2's re-pin): every S1-touched public/ file + the F08
  placeholder asset (#127) + the pin interpolations.

## 9. The exit checklist (done = every box)

- [ ] §5's gate questions answered (or the owner's "just do it" recorded).
- [ ] F01 labels live (en 'Dark' / fa «تیره») — the web toggle untouched
      (probe-verified alive ×2, recorded).
- [ ] F02 the category rows one-line at the audit's widths + A1's sweep list
      recorded with its verdicts.
- [ ] F03 zero bytes (or the owner's surface pointer landed and the seed
      re-shaped).
- [ ] F04 the 31 confirm sites localized; «پاک کردن» live; parity green.
- [ ] F05 the brand «هیبانا» on all 8 sites (7 web + 1 Go) + the island copy;
      D-202's grep-pin ZERO both repos.
- [ ] F06 «شمسی»/«میلادی» exactly.
- [ ] F07 the timezone select live (39-40 options per §5's answer); the
      stored values IANA keys; zero backend bytes.
- [ ] F08 the placeholder live on the failed-image path; the island gate
      answers 127.
- [ ] F09 the manual OFF persists across reload (the re-pointed s237/s238
      suites green).
- [ ] F10 the popover hugs the same visual edge fa + en (the screenshot
      probe).
- [ ] F11 the census + the ×2 FA probes recorded; only SOURCE fixes where
      found.
- [ ] F12 the defensive openSheet live (the paint chain wrapped); the owner's
      machine remains the root-evidence witness.
- [ ] F13 the approved mock's rework live (or the mock honestly pending).
- [ ] F14 the neighbor-month day numbers muted at both edges, both calendars.
- [ ] F15 the toolbar chip gone; the route + the Settings export answering.
- [ ] F16 the local-day today + the strengthened is-today visible in fa + en.
- [ ] F17 the quadrant headings lifted (both breakpoints); the Go twin reviewed
      (expected CSS-only).
- [ ] F18 the DPR-2 reproduction recorded BEFORE any fix bytes (or the honest
      no-reproduce record).
- [ ] F19 the picked background live (or the mock honestly pending).
- [ ] F20 the back rows removed per §5's scope (the SOURCE edit).
- [ ] F21 the named badge's centering fixed (both digit systems) + the probe
      screenshots recorded.
- [ ] F22 the note-editor's standard proportions + the rim retired per the
      scope.
- [ ] The S1 ladder green ×2; the release v0.4.1.85 live; both workers
      {ok, schema 78} ×2.
- [ ] The S2 ladder: the atomic re-pin 126→127; the Go twins; the SOURCE
      edits; v0.1.107-desktop through the merge law; every lane green ×2;
      digests MATCH; /releases/latest answers.
- [ ] The standing teeth at every commit (the audit's §6 list).
- [ ] The records tail: RECON §75 + PROGRESS + the worklog + the next
      NEXT-SESSION-PROMPT.

## 10. Risks

- The 22-seed breadth → the slicing law (S1 → S2) + the carriers gate's exact
  answers keep the round honest; any seed that cannot finish its arm in S1
  records itself honestly and carries to the next session rather than
  shipping half-verified bytes.
- F18's reproduction risk (the class law — no bytes without the
  deviceScaleFactor-2 proof).
- The island count move is ONE commit (D-170/D-203); a second move is a red
  flag by construction.
- The F12 defensive fix ships blind (the real-WebView2 evidence stays with the
  owner's machine) — the arm is recorded as defensive, not a claimed cure.

## 11. The honest not-verified

- The real Windows desktop UI (F12's gear, F18's coordinates, F20's rows) —
  the owner's machine is the witness after v0.1.107.
- The logo live probe (the web session) — blocked on the owner's password or
  eyeball answer (the M40 witness carried forward).
- The 27-inch acceptance (the M40 witness carried forward).
- The recycled spec's exact §7 rows / F16 style / F21 badge / F13 mock — the
  rebuild's equivalents are pinned and marked as the rebuild's own.

credentials used, not stored
