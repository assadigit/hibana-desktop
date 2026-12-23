# The M42 spec — THE EIGHT-SEED UI HONESTY ROUND (the owner's eight fixes, web + desktop, the DT-1 twin law)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-23 · Round: M42 ·
Audit: docs/audits/2026-12-23-eight-seed-ui-m42-audit.md (the recon's verified
citations + the honest reconciliation of every "should have been fixed"
claim) ·
Slicing: **S1 the web half (hibana-source, one session — v0.4.1.86 dev →
prod)** → **S2 the desktop consumption half (hibana-desktop: the atomic
re-pin + the Go twins where owed + the sync-island.mjs SOURCE edits + the
v0.1.108-desktop release through the merge law)** → the records tail. The
web-first law owns the order: ZERO desktop bytes before the web head exists.
**The build is PRE-APPROVED by the owner** ("then start implementing in next
session" + "make sure they are all done completely and honestly") — NO gate
round; the recommended defaults in §5 are the law the builder follows.

## 0. The owner's order (verbatim)

The eight seeds G01-G08 exactly as the audit §2 quotes them, plus the note:
"Note: some of these items should have been fixed in previous version, it
seems that you didn't implement some of them, so for this round make sure
they are all done completely and honestly." — the round's own law: every
seed lands COMPLETE, verified on the real surface, nothing half-shipped, and
the previous claims reconciled honestly in the audit.

## 1. Goal (plain language)

One honesty round across both artifacts: the sticky cards get their safe
space, the kanban project switcher hugs the mirrored edge in fa, the
desktop's theme buttons actually work (bridged to the app's real theme),
the categories create button is the exact twin of the tags one, the Farsi
note reads right-to-left in reading mode, the recent-activity card ships
collapsed, the all-projects task row sits in its own container, and the
kanban board's chrome goes minimal — every fix on BOTH the web and the
desktop, with the previously-claimed-fixed items re-verified rather than
assumed.

## 2. Scope

**In:** the eight seeds' web arms (S1) + their desktop twins (S2 — the
re-pin + G03's theme bridge + any Go render twins the census finds) + the
records tail.

**Out of scope (recorded, not silently dropped):**
- ANY schema change — none owed (every seed is presentation/behavior).
- The Go settings SHEET's own theme segment (it already works through
  SetTheme) — G03's bridge targets the ISLAND settings page's row.
- The web theme row's localStorage grammar — unchanged (verified alive).
- The whiteboard/canvas surfaces' own palettes (their geometry already
  carries the 8px standoff — canvas.js:977-981) — G01 targets the vault
  card family.

## 3. Decisions (D-204…D-211)

- **D-204 (G01, the safe-space law):** the hover-revealed control cluster on
  the sticky/grid cards owns a RESERVED strip — the headbar track grows to
  carry the revealed cluster (color dots + done + ⋯ + ✕) and the content
  rows (title/text/footer meta) NEVER share it; the standard safe space =
  the strip's own min-block size + the row gap, applied identically in list/
  sticky/grid views + the dashboard's compact sticky.
- **D-205 (G02, the RTL seat law):** the board's project switcher hugs the
  SAME visual edge as EN, RTL-mirrored — the inline-start seat right after
  the back link, at the toolbar's own padding (~0.9rem) from the frame edge,
  measured in fa at ≥1024px (not guessed); the sprint page's shared
  `.db-title` family gets the same measure; M41-F10's popover anchor law
  is KEPT (the panel still opens under the switcher, clamped).
- **D-206 (G03, the theme bridge law):** on the desktop, the island's
  settings theme row bridges to the app's real theme — the click calls the
  Go `SetTheme` binding (the desktop-theme.js chain), the row's active state
  reads the LIVE pref (`data-desktop-theme` + the `hibana:theme` relay), so
  the tray, the toolbar toggle, the Go sheet, and the island row all agree;
  a desktop click probe asserts the round-trip ×2. The web row's own grammar
  is untouched.
- **D-207 (G04, the twin-button law):** the categories create button
  mirrors the tags create button EXACTLY — the same one-row compact
  grammar (icon + label inline), verified by the fa measure at the narrow
  shell; the swatch row below keeps its own rhythm.
- **D-208 (G05, the reading direction law):** the vault's reading pane
  follows the note's OWN detected direction — the same detector the editor
  textarea uses — or the locale grammar when no strong character exists;
  the fresh `dir="auto"` on the rendered markdown body retires; a regression
  probe (fa note leading with `#`/list syntax) asserts RTL + right alignment
  in «خواندن» ×2.
- **D-209 (G06, the collapsed default):** the dashboard's
  «فعالیت‌های اخیر» ships COLLAPSED by default, expanded only by its own
  explicit toggle (the house `data-dash-collapse` grammar); the feed stays
  server-rendered (hidden), zero API bytes; the preference is session-only
  (the explicit click), no new stored column.
- **D-210 (G07, the layer):** the «کارهای همهٔ پروژه‌ها» overview row gains
  its containing background layer — the house card grammar (the hairline
  ring + the soft fill) behind the four cards, logical properties only so
  RTL mirrors free, dark-theme tokens ride along.
- **D-211 (G08, the minimal board):** the kanban board's chrome goes
  minimal — the lane heads' pastel fills retire (the status coding stays on
  the status dot + the title's ink), the lanes lose their boxed rings for
  hairline separators on the mother container, the lane-body chrome quiets;
  the concrete values ride §5's defaults; acceptance = the screenshot family
  (fa+en, light+dark) + the owner's eyeball after release.

## 4. The arms (per seed; the audit §3 is the evidence base)

### S1 — the web half (hibana-source)

- **G01:** the reserved strip (quicknotes.css's headbar/footer grammar +
  quicknotes-helpers.ts's card rows reorder if needed — the revealed cluster
  lives in the strip, the content rows untouched); measured at the sticky
  view (s/m/l sizes) in fa+en.
- **G02:** the switcher's seat (board.html's toolbar order as needed +
  devboard.css's .db-title/.db-flex-gap grammar) + the fa measure probe
  (the offset from the frame edge, fa vs en — the mirror asserted); the
  sprint page's shared family measured.
- **G03:** the web row re-probed alive ×2 (the standing M41 record re-run,
  the live local server, zero Alpine warnings) — the row's bytes unchanged.
- **G04:** the categories button mirrors the tags button (settings.html
  315-329's form + the fa measure at the narrow shell; the twin asserted by
  a screenshot/DOM probe: one row, same compact height).
- **G05:** the reading direction (notes-page.js:653 + the detector reuse);
  the regression probe ×2 (fa note with markdown-leading content).
- **G06:** the collapsed default (dashboard.ts:645-660 + the collapse
  grammar + dashboard.css); the dashboard probe asserts the default-collapsed
  + the click-expands arm.
- **G07:** the containing layer (dashboard.css's .dash-proj-lower family +
  the house card grammar); the screenshot probe.
- **G08:** the minimal pass (project-header.css:386-411's tint family +
  devboard.css's lane/frame chrome, the §5 values); the screenshot family
  fa+en, light+dark.
- **The S1 ladder:** `bun run verify` ×2 (tsc · eslint · vitest · the prod
  build · portability · fn-shape · import-boundaries) + `node --check` on
  touched JS + `check-cache-bust` (the SHELL movers among settings.html/
  notes.html/dashboard.html/board.html → the sw bump hibana-v482 → v483) +
  `check-i18n-parity` + escape-lint + bundle-size + css-bundles fresh + the
  M42 acceptance spec (every seed's arm ×2 languages, light+dark, desktop+
  390px where the surface is responsive) + the e2e family → **the release
  v0.4.1.86** (CI ×2 + the release lane + the CD lane ×2) → both workers
  {ok, schema 78} re-probed ×2.

### S2 — the desktop consumption half (hibana-desktop)

- **B1 the atomic re-pin (D-170):** the pin moves to the S1 head /
  v0.4.1.86; the desktop.yml DT-1 twins move together; the strip/kept/
  banned anchors re-recorded for every S1-touched island file (the sync
  script's own loud-fail law); the island count STAYS 127 (no new asset
  this round — any change is a red flag).
- **B2 THE THEME BRIDGE (D-206, G03's desktop arm):** the island's settings
  theme row wires to the Go theme — the generated settings family gains the
  bridge (the `SetTheme` binding call + the live-pref state paint + the
  `hibana:theme` relay agreement), implemented in scripts/sync-island.mjs
  (the generated-file law — ZERO hand edits under frontend/dist), the Go
  side reviewed for the meta-row flush (expected ZERO Go bytes — the
  binding already exists); the desktop click probe (probe-settingspage.mjs
  gains the theme row arm) asserts the round-trip ×2: click → the document
  flips + the pref persists + the tray/Go-sheet agree on reopen.
- **B3 the sync-island.mjs SOURCE edits (the generated-file law):** every
  S1 carrier rides the re-pin; any desktop-owned behavior this round needs
  (the G03 bridge above) lands in the SOURCE, then the island regenerated.
- **B4 the batteries + probes:** the sync-scenarios/localapi lanes at the
  new pin ×2; the island gate --check 127; the F-7 atomicity at every lane
  flip; the desktop FA probes ×2 (the settings theme row's new arm + the
  board switcher's fa seat + the vault read-mode direction probe mirrored
  on the island copy).
- **B5 the release + the records tail:** the v0.1.108-desktop rung through
  the merge law, verbatim the M41 ladder — CI ×2 CONSECUTIVE at the pushed
  full-port head → the --no-ff merge carrying BOTH versions (desktop 0.1.108
  + island @ the new pin / web v0.4.1.86) → the autorelease's lockstep bump
  + the annotated tag → the tag lane ALL SIX → every digest re-checked →
  /releases/latest answers → both workers re-probed ×2 → RECON §76 +
  PROGRESS + the worklog + the next prompt.

## 5. The recommended defaults (the pre-approved law)

- **G02's seat:** the switcher's button box starts at the toolbar's own
  0.9rem-from-the-edge seat (the EN-mirrored inline-start), the counts
  riding inline after it — the drawn rectangle in picture 2 is the target
  band; the exact pixel offset recorded from the fa measure in the build's
  own record.
- **G08's minimal values:** lane heads = transparent bg + the 1px hairline
  block-end rule + the status DOT (the existing `--pd-dot` swatch, 6px) +
  the title in the muted eyebrow register; lane rings retire (the mother
  container's own hairline is the boundary); the lane body bg stays
  transparent; the fold chevron + count + ⋯ keep their current quiet
  grammar; dark theme rides the same shape through the tokens (the dot +
  the ink carry the coding, the tints never return).
- **G01's safe space:** the reserved strip = the headbar's own min-block
  (1.9rem today, grown if the cluster needs it) + the 0.15rem row gap; the
  cluster never overlaps the title/text/footer tracks at any card size
  (s/m/l) or hover state.
- **G06's toggle:** the same chevron button grammar the sibling sections
  wear (`data-dash-collapse`), aria-expanded honest, the feed hidden (not
  re-fetched) until the first explicit click.
- **G07's layer:** the panel = var(--card) fill + the 1px var(--line) ring +
  var(--radius) corners + the 0.75rem inner padding, the four cards losing
  their own boxed rings inside the layer (one container, quiet contents).

## 6. The character-code table (the §73 authority — every Farsi byte this round references)

| The string | The why | Codes (U+…) |
| --- | --- | --- |
| ساخت | the create buttons (G04's twin pair) | 0633 0627 062E 062A |
| دسته‌ها | the categories section label | 062F 0633 062A 0647 200C 0647 0627 |
| برچسب‌ها | the labels section label | 0628 0631 0686 0633 0628 200C 0647 0627 |
| خواندن | the reading-mode tab (G05) | 062E 0648 0627 0646 062F 0646 |
| فعالیت‌های اخیر | the activity section (G06) | 0641 0639 0627 0644 06CC 062A 200C 0647 0627 06CC 0020 0627 062E 06CC 0631 |
| کارهای همهٔ پروژه‌ها | the overview row (G07) | 06A9 0627 0631 0647 0627 06CC 0020 0647 0645 0647 200C 067E 0631 0648 062C 0647 0647 0627 |

The round writes no NEW Farsi copy (every label above already lives in the
dictionaries); any byte that must change rides the codes re-proven at build
time (`python3 ord`) — the echo is never evidence.

## 7. The carriers + the cache-bust ladder (the gate's answer is the record)

- The SHELL movers (the pages whose markup changes): settings.html (G04 +
  G03's probe) · notes.html (G05's read pane, if markup moves) ·
  dashboard.html (G06/G07 shells, if markup moves) · board.html (G02, if
  the toolbar markup moves) → the sw cache-name bump **hibana-v482 →
  v483** + the SHELL re-fetch. The exact SHELL list is `check-cache-bust`'s
  own answer at build time.
- The JS movers: notes-page.js (G05) · board-page.js/devboard.js (G02/G08,
  as touched) · settings-page.js (only if bytes move) · app.js (G01, if the
  cluster wiring moves) — the exact list is the gate's answer.
- The CSS movers: quicknotes.css (G01) · devboard.css + project-header.css
  (G02/G08) · dashboard.css (G06/G07) · notes.css (G05, if touched) · the
  regenerated bundles (projects-bundle/board-bundle/dashboard bundle) —
  `css-bundles` fresh at the build.
- The i18n movers: none expected (zero dictionary bytes this round) —
  parity green by construction, re-checked anyway.
- The island movers (S2's re-pin): every S1-touched public/ file + the pin
  interpolations; the count STAYS 127.

## 8. The exit checklist (done = every box)

- [ ] G01 the hover cluster owns its reserved strip — the collision probe
      (sticky view, fa+en, s/m/l) GREEN ×2; the picture-1 shape gone.
- [ ] G02 the switcher hugs the mirrored edge in fa — the fa-vs-en offset
      measure recorded; the F10 popover law still green.
- [ ] G03 the desktop's theme row WORKS: click → flip + persist + the
      tray/Go-sheet/toolbar agreement probe ×2; the web row re-probed
      alive ×2 (unchanged bytes).
- [ ] G04 the categories button = the tags button exactly — the fa one-row
      twin probe GREEN.
- [ ] G05 «خواندن» renders RTL for Farsi notes (leading-markdown regression
      probe ×2 GREEN); the edit view untouched.
- [ ] G06 the activity section collapsed by default; the explicit toggle
      expands; the dashboard probe GREEN ×2.
- [ ] G07 the overview row sits in its container layer — the screenshot
      family (fa+en, light+dark) recorded.
- [ ] G08 the minimal board live — the screenshot family recorded; the
      status coding still readable (the dot + the title ink) in every
      theme.
- [ ] The S1 ladder green ×2; the release v0.4.1.86 live; both workers
      {ok, schema 78} ×2.
- [ ] The S2 ladder: the atomic re-pin (127 stays); the theme bridge; the
      desktop probes ×2; v0.1.108-desktop through the merge law; every lane
      green ×2; digests MATCH; /releases/latest answers.
- [ ] The standing teeth at every commit (the audit's §6 list).
- [ ] The records tail: RECON §76 + PROGRESS + the worklog + the next
      NEXT-SESSION-PROMPT.

## 9. Risks

- The eight-seed breadth → the slicing law + the carriers gate's exact
  answers keep the round honest; any seed that cannot finish its arm in S1
  records itself honestly and carries to the next session rather than
  shipping half-verified bytes.
- G03's bridge touches the generated settings family — the generated-file
  law (the SOURCE edit + the regen, never a hand patch under dist/) and
  the probe must both hold before the re-pin rides.
- G08's minimal pass is a design change shipped pre-approved — the concrete
  defaults in §5 are the guardrail; the owner's eyeball after release is
  the acceptance, and a regression lane (the status coding's readability)
  rides the screenshots.
- G02's seat move must not break the EN seat (the measure probe asserts
  both directions, not just fa).

## 10. The honest not-verified

- The real Windows desktop UI for every seed — the owner's machine is the
  witness after v0.1.108 (the auto-updater delivers it ~2 h after release).
- The logo live probe — STILL blocked on the test account's 401 (the
  credential-rotation class; the owner's hand-off this round included the
  test-account credential — the build session may finally run it, and it is
  recorded here as the standing witness it has been).
- G02's exact pixel offset in fa — recorded at build time from the live
  measure (the audit deliberately records the class, not an invented
  number).

credentials used, not stored
