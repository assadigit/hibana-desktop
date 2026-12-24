# The M45 spec — THE THREE-SEED REFINEMENT ROUND (D-226…D-231)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Owner's order: the three-seed v0.4.1.89 follow-up (the menu collision + the
grant delete + the nine-section calendar refinement brief), closing with the
twin-law reminder («both web and desktop versions must be affected»).
Audit: `docs/audits/2026-12-24-three-seed-m45-audit.md` (the measured roots).

> NOTE (the S1b re-target, this tail): the build landed at 5e288ccf/v0.4.1.89
> (the S1b lifted-seat roving fix the first push's CI caught — see RECON §79),
> not 186a14b8; the island pin, the DT-1 twins and SYNC_REF all ride the S1b
> head. The spec's §-numbers below keep their D-226…D-231 shape.

## Goal

Close the owner's three reports on BOTH builds: the Move-to… menu never
clipped or colliding again; a completely visible Delete button on every MCP
access card (next to Edit access + Test) that really removes the grant; the
calendar refined per the nine-section brief — on web first (S1), consumed by
the desktop island (S2), v0.4.1.89 / v0.1.112-desktop.

## Scope — in

- **D-226 (A)**: the lift law for the compact sticky's Move-to… details pop
  (app.js + quicknotes.css; the body-level portal grammar; the Escape/scroll/
  outside-click closers; the S180 roving through the floating seat).
- **D-227 (B)**: DELETE /api/mcp-settings/grants/:id (admin.ts + the
  deleteGrant service transaction; the audit trail outlives by design) + the
  unconditional Delete button (settings.html + mcp-settings.js) + the i18n
  EN+FA pair + the vitest arm + the e2e B01 arm.
- **D-228 (C)**: the calendar refinement §1 (the dark board layer),
  §4 (the integrated switcher), §5 (the flat 12px indicators + the legend
  grammar + the many/lots rescale), §6 (the weekday «تعطیل رسمی»/“Public
  Holiday” label + its i18n pair) — calendar.css + polish-batch.css +
  claude-dark-theme.css + calendar-page.js.
- **D-229**: the version ladder (app.js v227→228 · quicknotes v55→56 ·
  calendar v12→13 · polish-batch v32→33 · claude-dark-theme v33→34 ·
  board-bundle v10→11 · projects-bundle v10→11 · calendar-page v8→v9 ·
  mcp-settings v12→13 · i18n.js v177→178 [the lazy i18n-fa.js?v=118
  injector] · i18n-en v123→124 · i18n-fa v117→118 · sw hibana-v486→v487 ·
  package.json 0.4.1.89) + the 10 ladder-pin suites + the M44-pair pins
  moved with the carriers.
- **D-230 (S2)**: the atomic island re-pin (15faa4a2/0.4.1.88 → the M45
  head/0.4.1.89; the count 128 STAYS) + the desktop.yml DT-1 twins + the
  probe family ×2 + the desktop teeth + THE RELEASE v0.1.112-desktop
  through the merge law.
- **D-231**: the records tail (this spec + the audit ride the ceremony
  commit; RECON §78 + the PROGRESS M45 row + the worklog entry + the
  NEXT-SESSION-PROMPT refresh — covering the M44 records debt too).

## Scope — out

- Any calendar FUNCTIONALITY change (the brief's §7 preserve list is
  byte-untouched: the switch, the nav, the deep links, the drag-to-plan
  dots, the composers, the tooltips, the responsive floors).
- Any migration/schema bytes (the grant delete rides the existing FK graph;
  the cascade order made explicit in the transaction instead).
- The M43/F15-retired .ics surface, the rail calendar, the report feeds.
- Any new island files (frontend/dist stays 128 — emitted only).

## Decisions

1. **A rides the S186 shared lift** (`window.hibanaMenu.floatPop`) — no new
   positioning code, the ⋯ menu's own geometry (clamp + flip) re-used; the
   in-flow absolute rules stay as the no-JS fallback seat.
2. **B's delete is a hard delete** (revoke stays for history); the
   transaction deletes the dependents explicitly (the Node SQLite path may
   run FKs off — the cascade is never assumed); no audit row (the revoke
   route's own precedent — the activity timeline is the agents' record).
3. **C keeps the four kind hues on the design-system tokens** (info blue /
   warning amber / brand teal / ok green — the brief's suggested direction);
   only the RENDERING flattens. The weekend stripes + the holiday fills
   keep their own distinct treatments (the brief's §5 note).
4. **The weekday label is gated on `isHoliday && !isWeekend`** (the active
   system's weekend convention) — Friday holidays never carry it.

## Step-by-step plan

1. **S1 (hibana-source)**: the A/B/C bytes + the ladder (D-229) + the
   build + the teeth (verify ×2: tsc/eslint/vitest 148/1566 + the checks) +
   the probe family (six combos) + the acceptance spec 4/4 ×2 + the full
   e2e family + the commit + the push + the release v0.4.1.89 (wrangler,
   the deploy script's own gate chain).
2. **S2 (hibana-desktop)**: the ceremony (this spec + the audit, zero
   product bytes) → the atomic re-pin (sync-island.mjs PIN_REF/
   PIN_PACKAGE_VERSION + desktop.yml WEB_REF/WEB_VERSION + the regen + the
   gate --check 128) → the probes ×2 + the m11 difftest ×2 → the Go teeth
   (gofmt 34 byte-exact · vet linux + windows · test -race ×2 with the
   SKIP grep) → the secrets scan + the D-165 parse-check → the push → the
   merge law → THE RELEASE v0.1.112-desktop.
3. **The records tail (D-231)**: RECON §78 + PROGRESS M45 + worklog.md +
   the NEXT-SESSION-PROMPT (M44's debt included) — zero product bytes.

## Done-criteria (the checklist)

- [x] The Move-to… pop opens as a body-level fixed portal, fully inside the
      viewport, on every card position (the last-card probe arm).
- [x] Escape (summary seat AND floating-roving seat) + outside click +
      scroll + resize all fold + dock it; the arrow roving works while
      lifted (A01).
- [x] Every grant card — active, expired, revoked — shows Delete directly
      after Test; the delete removes the card + its token rows; foreign ids
      and re-deletes 404 (B01 + the vitest arm).
- [x] The calendar: layered surface both themes (the dark board ≠ the cells),
      integrated divider-less switcher with the restrained selected fill,
      flat 12px indicators everywhere (cells + legend), the weekday
      «تعطیل رسمی»/“Public Holiday” label, equal cells, the muted past
      register, the today/selected rings (C01/C01b + the six-combo probe).
- [x] The full web battery ×2 + the impacted e2e families + the checks
      (cache-bust, i18n parity 1962/1962, css-bundles, bundle-size, the
      precache re-pin with the written reason, escape-lint).
- [x] The island gate --check 128 at the new pin ×2 (5e288ccf/v0.4.1.89, the S1b head)
      + the desktop teeth + the merge-law release v0.1.112-desktop + both workers
      re-probed (sw hibana-v488, {ok, db:up, schema 78} ×2).
- [x] The records tail landed (RECON §79 [the §78 in D-231 anticipated M44's tail,
      the actual next section was §79] + PROGRESS M45 + the worklog entry + the
      NEXT-SESSION-PROMPT + the honest screenshot-pack pending-with-reason).

credentials used, not stored
