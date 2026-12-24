# The M45 audit — THE THREE-SEED REFINEMENT ROUND (the owner's v0.4.1.88→0.4.1.89 follow-up: the menu collision, the grant delete, the calendar polish brief)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-24 · Round: M45 (opened by the owner's three-seed order on the
M44 generation — the NEXT-SESSION-PROMPT's own law: the owner's reports are
the seeds, the roots measured, never guessed) · Repos: hibana-desktop (main @
05e8313 = the M44/S2 island consumption, v0.1.111-desktop's rung) +
hibana-source (web main @ 15faa4a2 = v0.4.1.88 — the exact head the island
pins, 128 files, verified at the open).

## 1. The state at the open (verified live, never assumed)

- Web main = 15faa4a2 (v0.4.1.88, package.json + the sw hibana-v486 header),
  clean tree at the clone; the island gate answers OK 128 @ 15faa4a2/0.4.1.88.
- The owner's three reports read against the code + reproduced locally
  (Playwright on the real Node server, the e2e harness's own env contract,
  port 3117 + a seeded fixture user; the screenshots re-read with the house
  VLM the M42/M43/M44 way).

## 2. The owner's order (verbatim, the three seeds)

1. «see vvvvv...png, when tried to use arrow icon to open up it's menu the
   menu went below the sidebar and collided, fix it.»
2. «there is no option to delete tokens of mcp. only edit, it needs a delete
   button for each token created completely visible (next to edit access and
   test).»
3. «about calendar (vvvs.png):» — the nine-section CALENDAR UI/UX REFINEMENT
   IMPLEMENTATION BRIEF (layered surface · standardized cells · muted past
   days · the Jalali/Gregorian switcher redesign · modern flat Project/Task/
   To-do/Note indicators · the weekday «تعطیل رسمی»/“Public Holiday” label ·
   preserve all functionality · visual quality expectations · verification
   matrix), closing with «both web and desktop versions must be affected.»

## 3. The measured roots (each reproduced before the fix)

- **A (D-226) — the Move-to… menu collision**: the dashboard compact sticky's
  arrow opens a NATIVE `<details class="dash-note-move">` whose
  `.dash-note-move-pop` is absolutely positioned INSIDE the notebook column
  (quicknotes.css: `position:absolute; inset-block-start: calc(100% + 0.25rem)`),
  opening downward with no viewport awareness — the same S82 class the ⋯ menu
  measured in its own round ("the sticky carousel's scrollport clips anything
  that escapes the card"). The house VLM read of the owner's screenshot: the
  pop clipped at the sidebar's edge and overlapping the note content — the
  collision the owner pictured. Measured live: the pop's own geometry is
  in-flow; nothing clamps or flips it.
- **B (D-227) — the grant delete**: settings.html's `.mcp-item-actions` row
  carries Edit access + Test + Replace secret + Revoke — and BOTH of the
  destructive pair ride `x-show="g.status === 'active'"`. The owner's dd.png
  shows the live list: «Bridge check» (Expired) and «Phase5 live check c»
  (Revoked) — for THOSE cards only Edit access + Test render, so an expired or
  revoked grant had NO way out of the list, ever. And even for active ones,
  Revoke ≠ delete (it keeps the row as history). The backend owns no
  DELETE /grants/:id at all (admin.ts's grant family: GET/POST/PATCH grants,
  POST revoke, the token routes — no DELETE). This is a WIRE change, ordered
  by the owner by name ("it needs a delete button"), so the migration-free
  route + service land this round (0.4.1.89's own one: no schema bytes, the
  FK cascade order made explicit in one transaction).
- **C (D-228) — the calendar brief, measured gap-by-gap against the repo
  head (NOT the deployed screenshots — M44/I03 already landed the board
  layer, the equal boxes, the wrapped badge, the muted passed days; the
  owner's vvvs.png predates it):
  1. **Layered surface**: `.cal-board` = `var(--bg-soft)` — in claude-dark
     `--bg-soft` and `--card` are the SAME #1f1e1c, so the dark board sat
     FLUSH with its own day cells (measured: identical computed backgrounds).
  2. **Standardized cells**: already equal at the head (minmax(0,1fr) × 1fr
     rows) — holds; only the responsive floor needed to stay (untouched).
  3. **Past days**: already date-wise muted at the head — holds (today/
     selected/has-items keep their own looks by the M44 specificity ladder).
  4. **The switcher**: `.cal-sys` = a white `--card` pill + a hard
     `border-inline-start` divider + the saturated `--cta` solid fill — the
     exact "two independent buttons glued together" look the brief rejects,
     and the white gap divorced it from the ghost nav family beside it.
  5. **The indicators**: `.cal-dot` = the 22-a PIN grammar — 24px circles
     with a 2.5px `--card` separation ring, an inset white gloss
     (`inset 0 2px 2px rgb(255 255 255 / 0.4)`) and a twin drop shadow: the
     "3D/beveled appearance… heavy shadows and glossy effects… plastic
     buttons" the brief retires. The legend carries the same 24px pins.
  6. **The public-holiday label**: NO weekday «تعطیل رسمی»/“Public Holiday”
     label existed anywhere (renderGrid emits the name badge only).

## 4. The fix (the web half, S1 — hibana-source @ the M45 head)

- **A**: the pop joins the S186 LIFT LAW — while open it is a body-level
  portal (`position:fixed` via the new `body > .dash-note-move-pop` rule)
  anchored to its summary through the shared `window.hibanaMenu.floatPop`
  geometry (logical trailing edge + 8px gutter clamp + flip-above when the
  viewport bottom is near); closing docks it back inside the details. The
  toggle listener resolves the pop through `details.__movePop` FIRST (on
  close it is already lifted — the in-details querySelector misses it, the
  acceptance probe's own find); outside-click, scroll (capture), resize and
  Escape (incl. the seat where the arrow-roving focus rides the FLOATING
  pop — `e.target.closest('.dash-note-move')` misses a body-level button,
  the probe's second find) all fold it; the S180 keyboard roving reads the
  floating seat through `menu.__movePop`.
- **B**: the NEW `DELETE /api/mcp-settings/grants/:id` (admin.ts) +
  `deleteGrant` (grants.ts) — one transaction: grant + tokens + scope rows +
  pending proposals + oauth rows; the audit trail outlives it by 0068's own
  schema design (mcp_audit_log.grant_id carries no FK); no audit row for
  user-side settings mutations (the revoke route's own precedent). The UI:
  the unconditional Delete button on EVERY grant card (expired/revoked
  included — the exact "completely visible" order), placed directly after
  Test; the tL-reactive confirm/toast pair; i18n EN+FA (mcp.delete /
  mcp.deleteConfirm / mcp.deleted). The vitest arm covers the full round-trip
  + the dependent-row cascade + the foreign-id/re-delete 404s.
- **C**: §1 the dark board now mixes a shade between the page bg and the
  card (`color-mix(in srgb, var(--bg) 55%, var(--bg-soft))` — the cells sit a
  step above it; the light board keeps its M44 surface) · §4 the switcher is
  ONE integrated quiet track (a whisper of the well surface, hairline ring,
  NO divider, the selected option a restrained `--accent-soft` fill + the
  AA `--link` ink, unselected transparent + muted — the ghost-nav register)
  · §5 the 22-a pin era RETIRES: flat 12px circles (no ring, no gloss, no
  shadow; the kind hues keep the design-system tokens: info blue / warning
  amber / brand teal / ok green — the brief's own color direction), the
  legend rides the same grammar, many/lots rescale 10/9px flat · §6 the
  weekday official-holiday label `«تعطیل رسمی»/“Public Holiday”`
  (calendar-page.js renders it under the name badge, weekend-exempt by the
  brief's own rule; i18n EN+FA). Functionality preserved: the switch, the
  nav buttons, the deep links, the drag-to-plan dots, the composers, the
  tooltips — zero behavior bytes touched.

## 5. The verification (all on the real local server, the probe + the spec)

- The probe (the seeded fixture user, EN + FA × light + dark × Jalali +
  Gregorian — six combos): the lifted pop fixed + fully in-viewport + Escape
  docks; every grant card (active/expired/revoked) shows Delete and the
  revoked card's delete really removes it; the calendar answers the title,
  the divider 0px, the selected `accent-soft`+`--link`, the dots flat
  12px/shadow-none/border-0, the day-1 badge + «تعطیل رسمی», the dark board
  ≠ the cell background, equal cells, the past register, the today ring.
- The VLM read of the FA light calendar: the three-layer separation, the
  uniform 7-column grid, the integrated segmented control, the flat legend
  markers, no clipping/overflow/collision.
- The acceptance spec `e2e/m45-three-seed.spec.ts` (A01/B01/C01/C01b) 4/4
  GREEN; the impacted families re-run GREEN (m44-five-seed, viewport,
  m42-eight-seed, fa-locale-guard, m43-v109-regressions, m30-delete-button,
  m41-s1-ui-i18n); the full e2e family re-run at the head; vitest 148 files
  / 1566 tests (the M45 grant-delete arm included) EXIT=0; tsc + eslint
  0/0; node --check on every touched file; check-cache-bust PASS (injector
  literals cross-checked); check-i18n-parity PASS 1962/1962 (+4 keys);
  check-css-bundles PASS; bundle-size PASS; the precache budget re-pinned
  2424→2440 KB with the written M45 reason (measured 2424.6 KB — the M44
  pin's own rounding boundary).

## 6. The desktop half (S2 — this repo)

- THE RE-PIN: PIN_REF 15faa4a2/0.4.1.88 → the M45 web head/0.4.1.89 (the
  island byte-delta = every M45-touched carrier: app.js v228 + quicknotes
  v56 + calendar v13 + polish-batch v33 + claude-dark-theme v34 + the two
  bundles v11 + calendar-page v9 + mcp-settings v13 + the i18n trio + sw
  hibana-v487); THE COUNT 128 STAYS (no new island files); the desktop.yml
  DT-1 twins move with the re-pin.
- THE GO TWIN: none owed this round — all three seeds live in the island's
  own JS/CSS surfaces + the web backend (the gateway serves the API); no
  Go file renders any of the touched surfaces.
- THE PROBES: the m25c settings probe (the grant cards through the island)
  + the s22 notes probe (the dashboard sticky family) + the uiredesign
  probe re-run at the new pin ×2; the m11 dashboard-fragment difftest GREEN
  (app.js is not its carrier, but the belt runs anyway).
- THE RELEASE: v0.1.112-desktop through the merge law (CI ×2 CONSECUTIVE at
  the pushed full-port head → the --no-ff merge carrying BOTH versions →
  the autorelease + the annotated tag → the tag lane → the digests →
  /releases/latest → both workers re-probed).

## 7. The recommended defaults (the owner pre-approves or answers)

1. The calendar's past-day register keeps the M44 grammar (muted box +
   border, content keeps its colors) — the brief's §3 satisfied without
   touching it.
2. The Delete/Revoke pair KEEPS both verbs on active cards (Revoke = stop,
   keep history; Delete = remove entirely) — the confirm dialogs carry the
   distinction. If the owner prefers Delete-only on active cards, one
   x-show flip in S2's wake.
3. The flat dots stay 12px (the brief's "small, clean color markers"); the
   24px pin era is recorded as RETIRED, recoverable from this audit.

credentials used, not stored
