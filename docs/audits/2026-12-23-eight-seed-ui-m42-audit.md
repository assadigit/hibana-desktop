# The M42 audit — THE EIGHT-SEED UI HONESTY ROUND (the owner's eight-fix order)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-23 · Round: M42 (opened by the owner's eight-seed order — the
honesty mandate: "Note: some of these items should have been fixed in previous
version, it seems that you didn't implement some of them, so for this round
make sure they are all done completely and honestly.") ·
Repos: hibana-desktop (full-port @ 9168c27, the M41 records head; main @ the
bump 61f00fb + the annotated tag v0.1.107-desktop) + hibana-source (web main @
fc5ea21f, the M41/S1 worklog head; the pin the island embeds = 9ed6a71c =
v0.4.1.85).

## 1. The state at the open (verified live this session, never assumed)

- The fresh re-clones (the sandbox recycled between sessions and took the
  working copies with it — everything re-verified from the pushed heads):
  desktop full-port = 9168c27 (RECON §75, the M41 records tail); desktop main
  = 61f00fb + the annotated tag v0.1.107-desktop (verified on the remote);
  web main = fc5ea21f; the web release tag v0.4.1.85 → 92ed59a5 (the pin the
  island embeds = 9ed6a71c, the precache-budget re-pin head).
- The island gate: `node scripts/sync-island.mjs --check` → **OK, 127 files**
  @ pin 9ed6a71c / v0.4.1.85.
- The standing teeth re-run on the fresh clone: `gofmt -l` = the 34 legacy
  files exactly; `go vet ./...` EXIT=0 (linux) and `GOOS=windows` EXIT=0
  (Go 1.27.5 reinstalled from the go.dev tarball per the standing prompt).
- The owner's screenshot pack (screenshot-pack.rar at the desktop repo's
  main): downloaded, extracted (RAR v5), and READ — every picture analyzed
  with the house VLM (the F13-precedented "check with vlm yourself" lane).
  Seven pictures: 1 (G01's sticky hover), 2 (G02's kanban toolbar + the drawn
  marker), 3 (G03's settings theme row), 4 (G04's two-row create button),
  5 + 5.1 (G05's edit-vs-read views), 6 (G06's expanded activity card). G07
  and G08 carry no picture — the owner's words are their whole surface.
- All pictures are DESKTOP-app shots (the "Hibana Kanban" window chrome is
  visible) — the reports ride the v0.1.107-desktop generation, the island @
  9ed6a71c. The DT-1 twin law applies to every fix anyway.

## 2. The owner's order (verbatim, the eight seeds)

1. "When hovering sticky notes, the color options and etc is colliding with the
   content, there must be standard safe space between them."
2. "in kanban, in persian locale, the dropdown menu of projects has too many
   padding, it must be closer to the edge, and be placed approximately where i
   drawn a rectangle with a cross inside it. (mirror the english version but
   for RTL)"
3. "the theme buttons in settings are not responsive and doesnt work."
4. "The button of '+ ساخت' in دسته ها has been portrayed in two rows, while it
   must be exactly like the button above the 'ساخت' button of برچسب ها
   section."
5. "the note tool, the editing and writing a content in farsi works okay, but
   when you choose 'خواندن' it becomes LTR and not readable enough. (see 5 and
   5.1 pictures)"
6. "the section فعالیت های اخیر must be collapsed by default and only be
   shown when user explicitely clicked on it's link or button."
7. "the section of کارهای همه پروژه ها needs a layering, so a bg layer must
   appear behind them so they are in that container."
8. "the kanban background is still too messy and cluttered i want a more
   minimal version."

Plus the note (the round's own law): "some of these items should have been
fixed in previous version … make sure they are all done completely and
honestly."

## 3. The per-seed recon (every citation verified against the pin tree)

### G01 — the sticky hover cluster collides with the content

The surface: the notes vault's sticky-view card family. The card
(quicknotes-helpers.ts:245-299 `noteCard`) is a three-track grid — headbar +
content + footer — and the hover-revealed control cluster rides INLINE in the
content-adjacent rows, not in a reserved strip:

- The headbar (quicknotes-helpers.ts:254-257) packs the done + delete buttons;
  the ⋯ menu is injected into it client-side (app.js:3947-3967
  `injectNoteMenus`).
- The color picker (`.ln` — quicknotes.css:324-335) is `display: none` until
  `.note-card:hover` reveals it INLINE inside `note-head-right` (list kind,
  quicknotes-helpers.ts:292-293) or `note-footer-right` (note kind,
  :277-278) — the same rows that carry the title input and the content.
- The VLM read of picture 1 confirms the collision live on v0.1.107: the
  chip row (×, the color dots, the pen, the arrow) sits directly ON the title
  line, "no separator bar … no intermediate container".

The previous-round reconciliation (honest): the S115 fix separated the ⋯ and
✕ to opposite corners; the Session-28 fix made the headbar slim; M41's F02
compacted the PROJECT-DETAIL row's action cluster. No round ever reserved a
safe strip for the hover cluster on the vault card — the owner is right, the
class stands. The fix shape: the revealed cluster owns a RESERVED strip (the
headbar track grows to carry it; the content rows never share it), with the
standard safe space the owner orders.

### G02 — the kanban project switcher's RTL seat

The surface: the board page's toolbar (board.html:57-73) — the project
switcher IS the title (`#db-project-switch` inside `h2.db-title`, with
`.db-flex-gap` pushing Sprints/Labels to the far end; devboard.css:9-11:
`.db-toolbar` flex + `.db-title { flex: 1 1 auto }`).

The VLM read of picture 2 (the fa board): the switcher sits "noticeably not
flush right — a wide empty gap" between it and the window's right edge, and
the owner's drawn rectangle-with-cross marker (the target seat, per the
order) sits at the far top-right of the same toolbar band over empty area.
The mandate: "mirror the english version but for RTL" — in EN the switcher
hugs its edge (inline-start, right after the back link); in fa it must hug
the mirrored edge.

The previous-round reconciliation (honest): M41's F10 fixed the switch
POPOVER's anchor geometry (the panel's position — insetInlineStart + the
single clamp arm); the SELECTOR'S OWN SEAT in the toolbar was never moved.
S206/S207 reshaped the toolbar's title register and the mother container;
neither touched the fa seat. The build measures the real offset in fa at
≥1024px (the live probe, both the board page and the sprint page —
`#sp-title` shares `.db-title`) and moves the switcher to the mirrored
inline-start seat with the standard toolbar padding (~0.9rem from the edge),
the F10 popover law kept.

### G03 — the theme buttons "not responsive and doesn't work" (THE HONEST ONE)

The web arm is unchanged and was probe-verified ALIVE ×2 in M41 (F01: a hard
load, every button clicked, zero Alpine warnings — settings.html:293-299,
the Alpine `theme` component at settings-page.js:475-493 writes
`localStorage.hibana-theme` + flips `document.documentElement.dataset.theme`).

The owner's report is a DESKTOP shot (picture 3 = the island's settings page
inside the app — the Appearance tab, the پوسته row). The audit's static dig
found the architectural root, recorded here for the first time:

- **The desktop owns theme natively**: the ONE source of truth is the Go meta
  row `ui.theme`, served as `data-desktop-theme` on `<html>` and applied
  pre-paint by the generated `desktop-theme.js` (frontend/dist/js/
  desktop-theme.js:15-33: "NO localStorage: the desktop pref never forks from
  the Go meta row (the web's 'hibana-theme' key stays web-only…)").
- The island's settings page carries the WEB's theme row verbatim (the
  island manifest comment for `js/settings-page.js` names all eight Alpine
  components including `theme`); its `set()` writes the WEB-ONLY localStorage
  key and flips the live document — **nothing bridges it to the Go SetTheme
  binding**. On the desktop the row's clicks can flip the live sheet at best
  (if Alpine hydrates) but never persist, never reach the tray / the toolbar
  toggle / the Go settings sheet, and disagree with the served pref at the
  next boot. Worse, the row's active state reads the web localStorage key —
  which the desktop's theme system ignores by design.
- The desktop's own settings-page probe (scripts/probe-settingspage.mjs)
  never click-tests the theme row — its arms cover the login card and the
  composed surfaces. The M41 F12 wrap + failure log cover the GO SHEET's
  opening (the gear → openSheet chain, sync-island.mjs:9737-9745), which is
  a different surface from the island's settings page.

The previous-round reconciliation (honest): M41's F01 record said "the
web toggle itself … probe-verified ALIVE ×2 — the owner's 'dead' half rides
F12's desktop class." That was TRUE of the web arm and INCOMPLETE as a
verdict: the desktop arm was never wired, probed, or bridged — on the
desktop the row is a dead control BY ARCHITECTURE (writes to a key the
desktop ignores). The owner's report outranks the probe. The fix: the
desktop's island settings theme row bridges to the Go `SetTheme` binding
(the same `resolveBoundMethod('SetTheme')` chain desktop-theme.js:134-137
uses), the row's state reads the LIVE desktop pref (the `data-desktop-theme`
attribute + the `hibana:theme` relay — paintThemeSeg's own family), and a
desktop click probe asserts the round-trip ×2. The web arm keeps its own
localStorage grammar untouched.

### G04 — the «+ ساخت» button portrayed in two rows

The surface: the SETTINGS page's Tags section vs its Categories section
(settings.html:302-313 vs :315-329). Both create buttons carry the IDENTICAL
compact markup (an icon + a `<span data-i18n="settings.create">`), and NO CSS
targets `#cat-add-form` or its button — the audit verified both forms' rules
are the ambient `.row` + base button grammar. The VLM read of picture 4
confirms the live split: the برچسب‌ها button renders "compact single-row
«+ ساخت» inline" while the دسته‌ها button renders "a large rounded square
with the plus icon stacked above the word «ساخت»", sitting apart from its
input over the pastel swatch row (`#cat-add-swatches`, settings.html:329).

The previous-round reconciliation (honest): M41's F02 compacted the PROJECT
DETAIL page's `.pd-cat-row-actions` (quicknotes.css:1559-1671) — a different
surface entirely; the settings page's create button was never in any
round's sweep. The owner is right. The fix: the categories create button
mirrors the tags create button EXACTLY (the same one-row grammar, same
markup, same compact button class), verified by the live fa measure at the
narrow shell width. The fix is measured-first: the build boots settings.html
in fa, captures the button's box, and lands the twin.

### G05 — the note tool's «خواندن» view renders LTR

The surface: the notes vault's mode tabs (notes-page.js:641-644 — ویرایش /
دوپنجره / خواندن) and the read pane: `.vault-body[data-mode='read']` (the
editor hidden) shows `.vault-preview` whose body is
`<div class="markdown-body" data-vault-preview-body dir="auto">`
(notes-page.js:653).

The root class: `dir="auto"` re-detects direction from the FIRST STRONG
character of the RENDERED HTML — markdown block syntax (`#`, `-`, `>`,
fences, list markers) is direction-neutral, so a Farsi note whose rendered
body leads with neutral or Latin characters lays out LTR: left-aligned lines,
punctuation at the wrong end, exactly what pictures 5/5.1 show (the VLM: "the
Farsi body content is rendered LTR … left-aligned instead of right-aligned"
in the خواندن view, while the ویرایش view is correct). The fix: the reading
pane's direction follows the note's OWN detected direction — the same
detector the editor textarea uses — or the locale's grammar when the note
carries no strong character; never a fresh `dir="auto"` on the rendered
markdown. A regression probe (a fa note with a leading `#` heading or list)
asserts `dir="rtl"` + right alignment in the read mode ×2.

### G06 — «فعالیت‌های اخیر» must be collapsed by default

The surface: the DASHBOARD's activity section (src/routes/dashboard.ts:645-660
— the `dash-activity-panel` card: the head with «فعالیت‌های اخیر» + the
«رفتن به بخش پروژه‌ها» link — matching picture 6 exactly — and the
`<ul class="activity">` feed of project rows). The section has NO collapse
affordance today, while sibling sections already carry the house's collapse
grammar (`data-dash-collapse` buttons — dashboard.ts:635 names the pattern
on the ov-tasks head).

The fix: the activity section joins the collapse family — COLLAPSED BY
DEFAULT (the owner's explicit order), expanded only on the explicit click of
its own toggle; the feed lazy-renders or stays server-rendered-but-hidden
(the build picks the lighter grammar — the collapse is presentational, zero
API bytes). The Go render twin (dashboard_render.go's activity family) is
reviewed for its own copy (expected CSS/JS-only, zero Go bytes — the desktop
consumes the island's dashboard).

### G07 — «کارهای همهٔ پروژه‌ها» needs its background layer

The surface: the dashboard projects section's overview row
(src/routes/dashboard.ts:638 — `<div class="dash-proj-lower" role="group"
aria-label="کارهای همهٔ پروژه‌ها">`; the four status cards ride
`dashboardOverviewRowHtml`). Its CSS (public/css/dashboard.css:904-933): a
grid of cards sitting DIRECTLY on the section's background — no containing
panel behind the row (`.dash-ov-panel > .dash-proj-lower` only pads; the
cards themselves are the only boxed surfaces).

The fix: the overview row gains its CONTAINING LAYER — a bg surface (the
house card grammar: the panel with the hairline ring + the soft fill) behind
the four cards so the group reads as one container, per the owner's ask.
The layer is scoped so RTL mirrors free (logical properties only) and the
dark theme rides the tokens.

### G08 — the kanban background "still too messy and cluttered"

The current chrome (the audit's census at the pin): the five lane heads wear
the S88 per-status PASTEL TINTS (`--pd-h`, project-header.css:386-411 —
`.pd-col-head { background: var(--pd-h, transparent) }`, the per-status
`--pd-c/--pd-ink/--pd-h/--pd-dot` set), the lanes sit in the mother container
(`.db-frame`, devboard.css:29-53), each lane boxed with its own ring
(.pd-col: project-header.css:241), the cards stack with the priority banners
+ category chips + sprint rows, the filter strip + the toolbar ride above.

The previous-round reconciliation (honest): M41's F19 quieted the
WHITEBOARD's dot grid (canvas.css) — a different surface. No round ever
claimed to minimize the KANBAN board's chrome; the owner's "still" refers to
the standing de-cluttering asks (the S88 pastel round itself was a partial
quieting). The minimal proposal (spec §5 carries the concrete defaults):
the lane heads' pastel fills retire — the status coding survives on the
status DOT + the title's ink alone; the lanes lose their boxed rings in
favor of hairline separators on the mother container; the lane body chrome
(dashed edges, grips) minimizes to the quiet grammar; the mother container
stays the one calm surface. Verified by screenshots in fa+en, light+dark,
plus the owner's eyeball after release.

## 4. The gate (the owner pre-ordered the build)

The owner's own hand-off: "then start implementing in next session" + the
honesty note — the build is PRE-APPROVED. NO gate questions stand between
this ceremony and the build; every ambiguity carries its recommended default
inside the spec (§5), and the builder proceeds with those defaults. The
one class kept mock-first-free: G08's minimal proposal is concrete enough
(values enumerated) that it builds directly; the acceptance is the
screenshot family + the owner's eyeball.

## 5. The shaped round (the slicing)

S1 the web half (hibana-source) → S2 the desktop consumption half
(the atomic re-pin + the Go twins + the sync-island.mjs SOURCE edits + the
v0.1.108-desktop rung through the merge law) → the records tail. The
web-first law owns the order: ZERO desktop bytes before the web head exists.
G03's desktop bridge is the one seed whose center of gravity is S2 (the
generated desktop-theme/desktop-settings family + the probe) — its web arm
is the standing re-probe.

## 6. The standing teeth verified on the fresh clone (this session)

gofmt = the 34 legacy files exactly · `go vet` linux + `GOOS=windows`
EXIT=0 both · the island gate `--check` OK 127 files @ 9ed6a71c/v0.4.1.85
(the pin UNMOVED) · the staged-diff secrets scan on the ceremony's diff
(zero hits) · the §70 dry-run push proof before the real push.

credentials used, not stored
