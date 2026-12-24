# The M44 spec — THE FIVE-SEED ACCEPTANCE ROUND (the owner's v0.4.1.88 order)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Round: M44 · the audit docs/audits/2026-12-24-five-seed-m44-audit.md (the
owner's order §2, the measured roots §3) · the build pre-approved by the
owner's imperative order — NO gate round; the §5 defaults ride where the
order leaves a value open.

## 1. Goal

The owner's five v0.4.1.87 acceptance reports closed COMPLETELY and HONESTLY
on BOTH halves (the DT-1 twin law): the note items' right-click
rename/remove + the "…" delete path, the access tokens' per-token delete
icon, the calendar's container layer + equal boxes + wrapped text + muted
passed days, the TOTAL Farsi/English language register, and the account
card's aligned field column — verified by the acceptance spec ×2 + the
sweep, shipped as v0.4.1.88 (web) and v0.1.111-desktop (the merge law).

## 2. Scope

IN: I01–I05 (below) + the ladder pins that ride the carriers + the records
tail. OUT: schema/migration/wire bytes (ZERO — the token delete rides the
EXISTING POST /tokens/:id/revoke; the note rename rides the EXISTING PATCH
/api/vault/notes/:id); any new kanban/dashboard visuals; the tasks-page
layout; the logo live probe (the standing M40 rotation witness — no fresh
credential supplied; nothing claimed).

## 3. The decisions

- **D-219 — I01, the note item menu.** notes-page.js: ONE menu grammar for
  the sidebar's note items — right-click on a list card OR a tree row opens
  the note's own floating menu AT the cursor (Open / Rename… / Move to
  folder… / Duplicate / '-' / Move to Trash; the trash view answers Restore
  / Delete forever); every card ALSO carries a visible ⋯
  (data-vault-card-kebab, notes.css's own quiet-ghost grammar) so the
  delete path never depends on the mouse button. Rename commits IN PLACE
  through the tree's inline composer box (box.dataset.noteRename → PATCH
  {title} → the open editor + the index + the cards refresh). openMenu
  gains the optional rect override (the cursor seat).
- **D-220 — I02, the token delete register.** settings.html + mcp-settings.js
  + mcp.css: each grant's token rows ride the grant card (refresh() loads
  them per grant through the masked GET /grants/:id/tokens); every ACTIVE
  row carries the unmistakable TRASH button (title/aria localized); the
  confirm → POST /tokens/:id/revoke (the existing endpoint IS the delete —
  the hash lookup misses on the next request) → the refresh re-renders the
  row muted with its Revoked badge. The editor's rotate/revoke flows are
  untouched.
- **D-221 — I03, the calendar board layer.** calendar.html wraps the month
  head + grid + legend in ONE .cal-board containing surface (the .db-frame
  grammar the owner ordered for the kanban: bg-soft + the hairline ring +
  the house radius — "container bg, so it has layering"). calendar.css:
  minmax(0, 1fr) columns + grid-auto-rows: 1fr ("all boxes of calender
  must have same size" — the holiday badge can no longer blow its column,
  every row answers the tallest); the badge wraps multi-line (clamped at
  3 — "make the text on it appear in multiple lines"); calendar-page.js
  marks is-past DATE-WISE (any cell whose date < today: the leading
  28/29/30 AND current-month days already gone) and the other-month cells
  carry the muted box grammar ("show a box and border (which is muted)
  signaling that those days are passed").
- **D-222 — I04, the language register (the total-sweep law).** The
  one-pass FA/EN DOM sweep is the instrument; the leaks it found close:
  (a) the sadhana page's whole static family repaints through
  paintStaticLang (the Quick Add modal's labels/buttons, the deadline
  picker's tabs/foot, the quadrant editor, the archive shell, the undo
  toast's resting fallback, the carousel hint, the header aria-labels) +
  the page follows the GLOBAL hibana:i18n event; (b) the FAB stack's
  aria-labels (5 pages) + the projects/sparks toolbar's + the notes page's
  chrome + the settings statics + the gallery filter + the sparks loading
  aria localize through data-i18n-aria-label; (c) the Alpine early-eval
  class (the moveUp/moveDown titles, the reports export titles, the mcp
  $t aria bindings, the AI model note) rides the components' i18nTick law;
  (d) hib-init's password-toggle aria re-localizes on hibana:i18n; (e)
  ensureFaDict RETRIES once before the EN fallback; a failed /api/auth/me
  falls back to the LAST-SUCCESSFUL language memo (localStorage
  hibana-lang) instead of navigator.language — a transient blip no longer
  flips an FA user's whole page English; (f) the clients hint's "(spec
  §5.9)" dev reference retires from the UI string + both dictionaries; the
  calendar legend's bilingual "Holiday / تعطیل" fallback goes plain EN
  (the dict speaks both directions); (g) 27 new EN+FA keys, parity held;
  the dashboard fragment's swatch aria/title carries the localized "Pastel
  color" phrase (was the raw token "accent-1") — the Go twin mirrors it
  (D-224).
- **D-223 — I05, the account column.** canvas.css's
  `.shell.narrow label { display: block }` RETIRES its display half (it
  beat polish-ui.css's `.settings-section label { display: grid }` on
  specificity 0,2,1 > 0,1,1 and forced the account card's email/password
  rows into inline label→input flow — the measured sawtooth: four inputs
  at four offsets, 228–254px content-widths); the margin rhythm stays.
  polish-ui.css's field grammar extends to input[type=email] +
  input[type=password] — one column, one width. The categories'
  #cat-add-form exemption (M42/G04) is untouched (ID specificity still
  wins).
- **D-224 — the Go twin.** internal/localapi's dashboard fragment render
  mirrors D-222 (g)'s swatch label change byte-exactly (the m11
  differential battery is the proof; the parity arm re-runs ×2).
- **D-225 — the release law.** Web v0.4.1.88 (sw hibana-v485; the carrier
  ladder in the audit §6) → the desktop re-pin (the island count 128
  STAYS — every touched file is already an island member) → the desktop
  release v0.1.111-desktop through the merge law (CI ×2 consecutive →
  the --no-ff merge carrying both versions → the autorelease + the tag →
  the tag lane → the digests → /releases/latest → both workers ×2).

## 4. The S1 web ladder (the exit checklist)

bun run verify ×2 CONSECUTIVE (tsc · eslint 0 · vitest 148/1565 · prod
build · portability · fn-shape · import-boundaries) + node --check on every
touched JS + check-cache-bust PASS (the injector literals cross-checked) +
check-i18n-parity PASS (1958/1958) + check-css-bundles PASS + escape-lint
PASS + bundle-size PASS + precache 2422/2424 (the budget re-pinned DOWN-
law-ward with the written M44 reason) + THE M44 ACCEPTANCE SPEC 6/6 ×2 +
the FULL e2e family in the two shards + the sw v485 shell re-fetch + the
secrets scan on the staged diff + §70 push mechanics.

## 5. The S2 desktop ladder

B1 the re-pin (c50032b0/v0.4.1.87 → the new web head/v0.4.1.88; the count
128 stays; desktop.yml's WEB_REF/WEB_VERSION + SYNC_REF move) · B2 the Go
twin (D-224) · B3 the probes ×2 (the m11 difftest GREEN, the settings/
notes/calendar pages through the m11 harness where applicable) · B4 the
teeth (gofmt = the 34 legacy files exactly · vet linux+windows EXIT=0 ·
go test -race EXIT=0 ×2 + the SKIP grep empty · node --check on the
touched .mjs · the island gate --check OK 128 · the regen idempotent ·
the secrets scan · the D-165 yaml parse) · the release through the merge
law (§3 D-225).

## 6. Records

The worklog entry + the PROGRESS row + the Changelogs row + the next
NEXT-SESSION-PROMPT — the round's story in the repo's own voice.
