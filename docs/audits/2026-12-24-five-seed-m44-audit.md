# The M44 audit — THE FIVE-SEED ACCEPTANCE ROUND (the owner's v0.4.1.88 acceptance feedback, the five seeds)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-24 · Round: M44 (opened by the owner's v0.4.1.87 acceptance
feedback — the NEXT-SESSION-PROMPT's own law: the owner's reports are the
seeds, the roots measured, never guessed) · Repos: hibana-desktop (main @
61f292 + the annotated tag v0.1.110-desktop; the M43 records tail) +
hibana-source (web main @ c50032b0 = v0.4.1.87 — the exact head the island
pins, 128 files, verified at the open).

## 1. The state at the open (verified live, never assumed)

- Web main = c50032b0 (v0.4.1.87), clean; the island gate answers OK 128 @
  the pin; both workers live on sw hibana-v484 (probed over HTTP this
  session: /js/i18n-fa.js?v=116 200/143,134B on hibana.ir AND
  hibana.aliassadi.workers.dev; /dist/i18n-fa.eeae7258.js 200/245,574B;
  the served dictionary carries all 1931 keys with calendar.today =
  «امروز» — the LIVE chain is healthy).
- The owner's five reports read against the code + reproduced locally
  (Playwright on the real Node server, the e2e harness's own env contract).

## 2. The owner's order (verbatim, the five seeds)

1. «when right clicking on a note item (on note tool) user must be able to
   remove it, or rename it's title on the sidebar. when selecting a note
   " ... " there is no option to delete a note.»
2. «for access tokens, there is no option to delete access tokens, each
   token must have and easily recognizable delete icon.»
3. «all of the calender must have a container bg, so it has layering. all
   boxes of calender must have same size, currently some of them are
   different sizes, instead of resizing the box, make the text on it appear
   in multiple lines. also for the passed days , in this screenshot 28 29
   30 , show a box and border (which is muted) signaling that those days
   are passed.»
4. «when user chooses farsi, everything must be farsi , nothing english
   and vice versa. make sure you apply this.»
5. «make sure all fields in account setting of hibana are aligned.»

## 3. The measured roots (each reproduced before the fix)

- **I01**: the vault's note items carry NO context menu and NO per-item ⋯
  (notes-page.js renders data-vault-card + the tree's data-vault-note
  bare; the editor's own kebab has Move to Trash, but the sidebar rows
  never did). Measured: right-click on a card = the browser's native menu.
- **I02**: the MCP grant card shows a token COUNT (Tokens: N) — the
  tokens themselves never render (settings.html's mcp-item has no token
  rows; mcp-settings.js fetches them only inside editToken). The backend
  already owns the delete: POST /api/mcp-settings/tokens/:id/revoke →
  revokeToken (tokens.ts:70 — the row's hash lookup misses on the very
  next request). ZERO wire bytes needed.
- **I03**: calendar.html's #cal-grid sat DIRECTLY on the page (no wrapper
  surface); .cal-cell columns were plain 1fr (a nowrap .cal-hol-badge
  [polish-batch.css] forced day 1's column past its 1/7 share — measured
  on the owner's screenshot with the house VLM: the day-1 cell visibly
  wider, row 1 taller, the leading 28/29/30 "plain borderless numbers");
  .cal-cell.other-month was border-color/background: transparent.
- **I04**: the one-pass FA sweep (the instrument: a Playwright DOM walk
  over 14 chrome pages in FA + EN, user-content containers excluded) found
  the leaks: the SADHANA page booted HALF-ENGLISH for an FA account (the
  Quick Add modal's labels + buttons, the deadline picker's Fuzzy/Pick
  date/Clear/Done, the quadrant editor's Save/Cancel/Pastel color, the
  archive shell's Archive/Close/Loading, the undo toast's resting EN, the
  Swipe hint — a whole static family that only ever repainted on its OWN
  events); the FAB stack's aria-labels (5 pages), the projects/sparks
  toolbar's View/Search/Status/Tag aria, the notes page's Notes folders/
  Notes list/Note editor aria, the settings statics (Settings sections/
  Show password ×3/Move up-down ×5/Pick a color/Invite email/Activity
  filters/the AI prompt placeholder), the gallery Filter, the sparks
  Loading ideas, the swatch tokens' "accent-1" labels, the clients hint's
  "(spec §5.9)" dev reference, the calendar legend's bilingual "Holiday /
  تعطیل" fallback. Plus the FRAGILITY class: a transient /api/auth/me
  failure resolved lang from navigator.language (an FA user's whole page
  flips English — the same half-English signature as the owner's
  calendar screenshot), and the lazy fa dict has NO retry. The EN sweep
  found only the hidden shamsi-format placeholders (a designed format
  example, x-show-gated — recorded, not a leak).
- **I05**: CDP's CSS.getMatchedStylesForNode on the account card's
  password label: the winning declaration is
  **canvas.css:827 `.shell.narrow label { display: block }`** (specificity
  0,2,1 beats polish-ui.css:758's `.settings-section label { display:
  grid }` 0,1,1) — the labels flow inline, each input starts right after
  its own label text (measured on the owner's screenshot + locally: four
  inputs at x=855/860 with widths 228/254 instead of one column). The
  field grammar's selector missed input[type=email]/[type=password] too.

## 4. The honest notes

- The local web's FA calendar rendered FULLY Persian at the open (the
  lazy dict loads fine locally AND live) — the owner's English-calendar
  screenshot signature (Persian JS-rendered parts + English data-i18n
  chrome) is exactly the dict-failure render; the retry + the
  language-memo fallback (D-222 e) close the transient class, and the
  accepted EN-degradation contract (offline first-visit) stays as the
  SW's documented S80 law.
- Alpine-timing sweep catches that were NOT leaks (the bindings carry
  keys and localize once Alpine renders after the dict): moveUp/moveDown
  titles, the Who/Date/From filter arias, the reports export titles —
  these still rode the i18nTick law this round (the early-eval class is
  real: a plain t() binding evaluates once at init; the components'
  existing i18nTick pattern now covers them).
- The mcp token rows' delete on a REVOKED row hides (x-show) — the row
  stays listed as the audit trail, muted at 55% with its Revoked badge.
- ZERO migration/schema/wire bytes; +27 dictionary keys in BOTH
  dictionaries (parity 1958/1958); the precache budget re-pinned
  2410→2424 KB with the written M44 reason (the measured 2422 KB growth
  is the round's own features — the ratchet law stays DOWN-only).

## 5. The recommended defaults

The swatch label phrase = the localized «Pastel color»/«رنگ پاستلی» (both
renderers); the note menu's family = Open/Rename/Move/Duplicate/Move-to-
Trash; the token row's icon = the 16px trash bin on the end edge; the
is-past register = border color-mix 80% + card 45% + the muted number.

## 6. The carriers (the ladder this round rides)

calendar.css v11→v12 (20p) · polish-batch.css v31→v32 · polish-ui.css
v40→v41 · canvas.css v12→v13 · notes.css v22→v23 · mcp.css v2→v3 ·
board-bundle.css v9→v10 (board+sprint) · projects-bundle.css v9→v10
(regenerated) · calendar-page.js v7→v8 · notes-page.js v25→v26 ·
sadhana-page.js v17→v18 · mcp-settings.js v10→v11 · hib-init.js v14→v15
(25p) · i18n.js v175→v177 (27p — the lazy i18n-fa.js?v=117 injector) ·
i18n-en.js v122→v123 (27p) · i18n-fa.js v116→v117 (lazy) ·
settings-page.js v23→v24 · reports-page.js v11→v12 · sw.js
hibana-v484→v485 · package.json 0.4.1.88 · the ladder pins in 10 test
suites moved with the carriers (the standing law).
