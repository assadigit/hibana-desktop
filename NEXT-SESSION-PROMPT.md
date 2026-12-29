# WEB-8 + WEB-9 DESKTOP HALF — the next session's one objective

> Agents: read AGENTS.md in the repo root first, and follow it for the whole session.

The island re-pin is DONE on the branch `web8-island-repin` and now carries FIVE web
rounds: 91cb9a42 (WEB-8), 174a4ac3 (WEB-9), 9b68d2cb+72a28e75 (WEB-10), and 7e19d4a6
(WEB-11, v0.4.1.100 — the fourth polish round + THE WHITEBOARD RETIREMENT: the
island lost whiteboard.html + js/whiteboard.js [141→139 files], the Lane A route,
WhiteboardMiddleware, the probe lane; the Go twins lost "Go to notebook" + the
list hop-link became the data-note-edit trigger; detail_fragment routes every
board element to /canvas.html).
The pin 8f31cb88→174a4ac3, the ?v= anchors re-recorded, SEVEN island files in the
notebook family (scratchpaper.css v9, linkdump.css v7, scratchpaper.js v9,
linkdump.js v5, notebook-settings.js v3, nb-dates.js v1 NEW, fonts/Kalam-Bold.woff2
— the Caveat→Kalam swap), `sync --check OK` (136 files). The Go battery on that tree
is green (vet + windows build + go test + race — the island files don't touch Go).
What REMAINS is the twin port + the mirror extension — this session's one objective —
after which the branch merges to full-port per the shared-feature law and the release
rides the merge law.

## Read first

1. `AGENTS.md` (this repo) — the operating rules.
2. This file — the objective.
3. hibana-source @ 174a4ac3: `src/routes/quicknotes-helpers.ts` (notebookHtml +
   notebookSettingsHtml + notebookPrefsOf + PAPER_COLORS/PAPER_COLOR_HEX + the
   data-nb-stamp/ymd hooks), `src/routes/scratchpaper-helpers.ts` (scratchPaperHtml),
   `src/routes/linkdump-helpers.ts` (linkDumpHtml + linkRowHtml with the row's
   date chip), `src/routes/dashboard.ts` (the notebook section's call + the todo
   header's data-nb-long hook), `src/lib/jalali.ts` (formatDayMonth), and
   `session-records/WEB-8-EDITOR-POLISH.md` + the WEB-9 record (this round).
4. This repo: `internal/localapi/quicknotes_widget_render.go` (the twin to port),
   `internal/localapi/difftest_m11_test.go` (the differential that must pass),
   `internal/store/schema*.go` (the mirror's migrations), `internal/sync/pull.go`
   + `sheet.go` (the scope vocabulary).

## The milestones

**M1 — the mirror extension (the desktop store).**
- New tables: `scratch_papers` (the web's 0081+0085 shape: user_id PK, content,
  color — CHECK now includes 'paper', updated_at, revision, pattern) + `link_dumps`
  (the web's 0082+0084 shape: id, user_id, url, domain, title, favicon_url,
  thumb_url, meta_status, note, created_at, updated_at). A new schema_vN.go
  migration, the desktop's own migration family.
- The users mirror gains the notebook prefs columns (scratch_visible,
  notes_visible, sticky_default_color, nb_font, sticky_font_size,
  link_dump_visible, sp_toolbar — the chrome sync carries them; check
  write_settings.go's existing prefs carriage first).

**M2 — the Go twin port (byte-exact at 174a4ac3 — WEB-8 + WEB-9 combined).**
- `quicknotes_widget_render.go`: port the CURRENT `notebookHtml` dashboard branch —
  the ⋯ settings head, the `#notebook` data-nb-font/data-nb-sticky-size/
  data-nb-toolbar attrs, the scratch paper section (scratchPaperHtml), the
  `.dash-note-headrow` (the h3 + View all on one line), the composer (NO label,
  the hidden color input), the cards row, the read-later section (linkDumpHtml:
  the ONE-LINE compose + the note input + the row's DATE chip + the note rows +
  the fold), and the settings modal (notebookSettingsHtml: the SEVEN .nb-set-grp
  groups — the font + size + TOOLBAR segments, the FIVE-name paper palette incl.
  'paper', the patterns, the sticky swatches, the compact nb-settings-close).
- New files for the section twins (the repo's one-file-one-responsibility law):
  `scratchpaper_render.go` + `linkdump_render.go` + the settings-modal twin.
- The date hooks ride the fragments: `data-nb-stamp` on the sticky/archive stamps,
  `data-nb-short` on the read-later rows, `data-nb-ymd` on the pinned-day chips —
  byte-exact with the web (the client's nb-dates.js repaints them; the twin only
  ships the attrs + the language-derived fallback text).
- The data wiring: `dashNotebookSectionHTML` + the widget re-render arm pull the
  prefs + the link rows + (if mirrored) the paper row from the desktop store.
- The i18n pairs: every new string's EN/FA pair must byte-match the web's trL
  pairs (the differential compares both languages — the FA arm is pinned).

**M3 — the battery + the merge.**
- The full five lanes green, INCLUDING the sync-scenarios lane's
  `TestM11DifferentialDashboardFragment` (the notebook widget arms byte-exact
  EN + FA at the new SYNC_REF 174a4ac3).
- `docs/desktop/PARITY.md` gets/updates its row at the pin.

## The WEB-9 deltas the port must carry (on top of WEB-8)

- The `sp_toolbar` pref + the settings modal's toolbar segment (On selection |
  Always show) + `data-nb-toolbar` on #notebook (both faces).
- The FIVE-name paper palette (PAPER_COLORS with 'paper' — the warm white).
- The read-later compose's ONE-LINE grid (URL | note | +) + the pill fields.
- The row's quiet DATE chip (`ld-line1` + `data-nb-short`).
- The stamp wrappers (`data-nb-stamp`) on the sticky + archive meta lines.
- The settings modal's grouped/two-column body (`.nb-set-grp` ×7) + the compact
  close button class.
