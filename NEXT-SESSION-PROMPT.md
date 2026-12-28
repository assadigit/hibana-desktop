# WEB-8 DESKTOP HALF — the next session's one objective

> Agents: read AGENTS.md in the repo root first, and follow it for the whole session.

The WEB-8 round's island re-pin is DONE on the branch `web8-island-repin` (86fadfd):
the pin 8f31cb88→91cb9a42, the ?v= anchors re-recorded, six new island files, the
DT-1 twins moved, `sync --check OK` (135 files). The Go battery on that tree is
green (vet + windows build + 16 packages + race). What REMAINS is the twin port +
the mirror extension — this session's one objective — after which the branch merges
to full-port per the shared-feature law and the release rides the merge law.

## Read first

1. `AGENTS.md` (this repo) — the operating rules.
2. This file — the objective.
3. hibana-source @ 91cb9a42: `src/routes/quicknotes-helpers.ts` (notebookHtml +
   notebookSettingsHtml + notebookPrefsOf), `src/routes/scratchpaper-helpers.ts`
   (scratchPaperHtml), `src/routes/linkdump-helpers.ts` (linkDumpHtml +
   linkRowHtml), `src/routes/dashboard.ts` (the notebook section's call), and
   `session-records/WEB-8-EDITOR-POLISH.md` (the round's full record).
4. This repo: `internal/localapi/quicknotes_widget_render.go` (the twin to port),
   `internal/localapi/difftest_m11_test.go` (the differential that must pass),
   `internal/store/schema*.go` (the mirror's migrations), `internal/sync/pull.go`
   + `sheet.go` (the scope vocabulary).

## The milestones

**M1 — the mirror extension (the desktop store).**
- New tables: `scratch_papers` (the web's 0081 shape: id, user_id, content, color,
  pattern, updated_at) + `link_dumps` (the web's 0082+0084 shape: id, user_id,
  url, domain, title, favicon_url, thumb_url, meta_status, note, created_at,
  updated_at). A new schema_vN.go migration, the desktop's own migration family.
- The users mirror gains the notebook prefs columns (scratch_visible,
  notes_visible, sticky_default_color, nb_font, sticky_font_size,
  link_dump_visible — the chrome sync carries them; check write_settings.go's
  existing prefs carriage first).
- The sync scopes: the web's delta family already serves `scratch` (scratch_papers)
  and `linkdump` (link_dumps) — the desktop's pull/sheet vocabulary adds the two
  families + the tombstone entities (`scratch_paper`, `link_dump`).

**M2 — the Go twin port (byte-exact at 91cb9a42).**
- `quicknotes_widget_render.go`: port the CURRENT `notebookHtml` dashboard branch —
  the ⋯ settings head, the `#notebook` data-nb-font/data-nb-sticky-size attrs, the
  scratch paper section (scratchPaperHtml), the `.dash-note-headrow` (the h3 +
  View all on one line — the WEB-7 grammar), the composer (NO label, the hidden
  color input), the cards row, the read-later section (linkDumpHtml with the NOTE
  input + the note rows + the fold), and the settings modal (notebookSettingsHtml
  with the font + size segments + the patterns + the swatches).
- New files for the section twins (the repo's one-file-one-responsibility law):
  `scratchpaper_render.go` + `linkdump_render.go` + the settings-modal twin.
- The data wiring: `dashNotebookSectionHTML` + the widget re-render arm pull the
  prefs + the link rows + (if mirrored) the paper row from the desktop store.
- The i18n pairs: every new string's EN/FA pair must byte-match the web's trL
  pairs (the differential compares both languages — the FA arm is pinned).

**M3 — the battery + the merge.**
- The full five lanes green, INCLUDING the sync-scenarios lane's
  `TestM11DifferentialDashboardFragment` (the notebook widget arms byte-exact
  EN + FA at the new SYNC_REF).
- `docs/desktop/PARITY.md` gets/updates its row at the pin.
- The records: the PROGRESS row + the RECON entry + the worklog.
- The merge law: `--no-ff` to full-port at the green gate → main → the
  autorelease's lockstep bump → the tag → the release notes carry BOTH versions
  (desktop semver + web 0.4.1.97).

## Known problems / notes

- The web's `/api/notes?dashboard=1` fragment at 91cb9a42 carries the WHOLE
  notebook family (the paper + the read-later + the settings modal). The m11
  harness seeds notes via the live API and syncs them down — the scratch paper +
  the link rows need the same seeded-state convergence (extend m11Boot's seed
  list: a scratch row PUT + two link captures + the prefs PATCH, then the same
  through the desktop's mirror).
- The scratch paper's content is SANITIZED HTML (the web's allowlist wall) — the
  twin renders it verbatim (the sanitizer already ran at save time on the web
  side; the mirror carries the sanitized bytes).
- The `note` column is NULL for every pre-0084 row — the twin renders no note
  line for null/blank (the web's linkRowHtml law).
- `hibana-source` must be cloned at 91cb9a42 for the differential (the CI lane
  does this itself; locally: `git -C <src> checkout 91cb9a42`).

## Done criteria

- All five desktop lanes green at the new pin, on full-port.
- The release published (the merge law), the notes carrying web 0.4.1.97.
- The branch `web8-island-repin` merged + deleted.

credentials used, not stored — never in any file.
