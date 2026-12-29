# THE TWIN PORT — WEB-8..WEB-12 — the next session's one objective

> Agents: read AGENTS.md in the repo root first, and follow it for the whole session.

**THE SPEC IS WRITTEN: `docs/specs/twin-port-web8-web12.md`. Read it first — it is
this file's authority (the state at the open, the four milestones M1–M4, the
done-criteria checklist, the read-first list). This file is the summary.**

The island re-pin is DONE on this branch (`web8-island-repin` @ `eb035b0`, pushed)
and carries **FIVE web rounds**: WEB-8 (`91cb9a42`), WEB-9 (`174a4ac3`), WEB-10
(`9b68d2cb`+`72a28e75`), WEB-11 (`60feef74`+`7e19d4a6` — the whiteboard retirement's
desktop half included), and WEB-12 (`00729f56` = v0.4.1.101, the font pack — the
sadhana quadrant-defaults twin included). The pin: **154 files @ `00729f56` /
v0.4.1.101**, the DT-1 twins moved together, `sync --check OK`. The desktop's
notebook rides ONLINE through the gateway, so the web rounds are already VISIBLE on
the online desktop — what remains is the OFFLINE truth and the release:

- **M1 — the mirror extension**: `schema_v18.go` (`scratch_papers` + `link_dumps`,
  the web's 0081+0083+0085 / 0082+0084 shapes), the 11 notebook prefs on the settings
  carriage (`write_settings.go` — verified absent today), the `linkdump` sync scope
  client (the web's D-W3-3 delta scope is live and waiting), the scratch row sync
  (LWW + `revision`), and the local `/api/scratchpaper` + `/api/linkdump` routes
  (verified absent today).
- **M2 — the Go twin family, byte-exact at `00729f56`**: `quicknotes_widget_render.go`
  rewritten to the current `notebookHtml` (the ⋯ settings head, the `data-nb-*` attr
  family incl. the font-pair presence law, the scratch paper section, the
  `.dash-note-headrow`, the composer, the cards, the read-later section) + NEW
  `scratchpaper_render.go` + `linkdump_render.go` + `notebook_settings_render.go`
  (the TEN groups — the two font DROPDOWNS, the ld-view segment, the Save foot).
- **M3 — the differentials + the battery**: the m11 #notebook arms (EN + FA)
  byte-exact against the real localnode at the pin; the full battery + the store
  v18 + sync-scenario arms; PARITY.md.
- **M4 — the records + the merge + the release (v0.1.120-desktop)**: the records
  debt (the WEB-12 re-pin rows + the 0.1.119 interlude rows), the branch
  reconciliation (main's `7d4f1fd`/`0cd70f7` + full-port's `2222060`), CI ×2, the
  `--no-ff` merge carrying BOTH versions, the autorelease + tag lane, the release
  with the digests re-checked.

**The parked-branch law stands until M3 is green:** the branch pushes run NO CI
(only `[main, full-port]` + tags trigger), and merging before the twin port would
red the sync-scenarios lane's m11 #notebook arms at `SYNC_REF` — that red is exactly
the gap this port closes. After it ships, desktop and web polish TOGETHER (the
owner's order: reach parity, then both).
