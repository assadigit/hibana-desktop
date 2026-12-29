# THE TWIN PORT — WEB-8..WEB-12: the desktop reaches the web's v0.4.1.101 level, then the release

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

**The owner's order (2026-12-30):** stop polishing the web; bring the desktop to the
web's level so the two polish together from now on ("*we reach hibana desktop to web's
level then polish both*"). The new desktop release must carry **every update and
improvement of the web version through WEB-12** (v0.4.1.101, the font-pack round).

**The shape:** ONE round, four milestones, in order — **M1** the mirror extension
(the store + the sync + the prefs carriage) → **M2** the Go twin family (byte-exact at
the pin) → **M3** the differentials + the full battery → **M4** the records + the merge
+ the release ladder (**v0.1.120-desktop**). Each milestone commits on its own; the
branch stays parked (never merged) until M3's differential is green.

---

## 0. The state at the open (verify, never assume)

Everything below was verified fresh at the wrap-up session (2026-12-30); re-verify the
cheap parts before building.

### The web (assadigit/hibana-source — READ-ONLY for this round)

- `main` @ `0713dcf0` (pushed, clean) — the WEB-12 docs tail. **The island pin is the
  feature commit `00729f56` = v0.4.1.101** (the commits after the pin are docs-only).
- Live: `hibana.ir` and `hibana.aliassadi.workers.dev` both `{ok, db:up, schema 88}`
  (migrations 0081–0088 applied on both D1s; 0088 = the font pair).
- The web GitHub release **v0.4.1.101** is published (2026-12-29T18:57:15Z).
- WEB-12's session record (`session-records/WEB-12-FIFTH-POLISH.md`) is the newest;
  WEB-8/9/10/11 records sit beside it. These five records ARE the requirements.

### The desktop (assadigit/hibana-desktop — THIS repo)

- **`web8-island-repin` @ `eb035b0`** (local = origin; the branch IS pushed) — 10
  commits carrying the island re-pins for **five web rounds**: WEB-8 (`86fadfd`),
  WEB-9 (`30fb713`), WEB-10 (`a9ccf15`+`e5ba8b1`), WEB-11 (`5bf3d17`+`1f6597c`),
  WEB-12 (`eb035b0`), plus the twin-port docs (`a27e0d1`, `fe5e841`).
- **The island: 154 files @ `00729f56` / v0.4.1.101** — `PIN_REF` in
  `scripts/sync-island.mjs` + the `desktop.yml` DT-1 twins (`WEB_REF`/`WEB_VERSION`/
  `SYNC_REF`, all `00729f56`) moved together; `sync --check OK`; the 15 pack woff2s
  joined the manifest (139→154).
- **`origin/main` @ `0cd70f7` = v0.1.119-desktop (released 2026-12-29T19:02:37Z,
  island @ `8f31cb88` / web v0.4.1.96)** — five web rounds BEHIND the branch. Two
  commits sit on main outside the branch: `7d4f1fd` (the Stremio-style Download
  section on every release page — `desktop.yml` only, +21 lines) and `0cd70f7`
  (the 0.1.119 autorelease bump).
- **`origin/full-port` @ `2222060`** — the S08b release-close records tail (RECON
  §90 + the PROGRESS header/S08b row + the worklog entry; ZERO product bytes) —
  NOT in main and NOT in this branch.
- The branch forked from main @ `d8d396a` (the 0.1.118 bump): the merge in M4 must
  reconcile branch + `7d4f1fd`/`0cd70f7` (main) + `2222060` (full-port).
- CI (`desktop.yml`) triggers ONLY on pushes to `[main, full-port]` and tags
  `v*-desktop` — **branch pushes run nothing** (that is why the branch can be pushed
  while parked). Five lanes: probe · build · sync-scenarios · security · localnode
  (+ the release lane on the tag, six jobs). The sync-scenarios lane sets
  `HIBANA_S13_SCENARIOS=1` (the m11 differential's opt-in) at `SYNC_REF`.
- The Go battery on the branch tree (per the re-pin commits): `go vet` +
  `GOOS=windows` build + `go test -count=1 ./...` 16 packages ok — **with the m11
  differential SKIPPED locally** (it is opt-in). At the pin the differential's
  #notebook arms would be RED: the web fragment carries the whole WEB-6..12 family
  while the Go twin is still the pre-WEB-6 shape. **That red is exactly why the
  branch is parked, and exactly what this port closes.**

### The sandbox laws (recorded, re-apply on a recycle)

- `git config core.fileMode false` in BOTH repos (§69 — this repo's canonical mode
  is 755 for scripts/yaml/json; check `git diff --cached --summary` before commits).
- Go 1.27.5 at `$HOME/.local/go` (reinstall from the go.dev tarball if recycled;
  `PATH=$PATH:/home/z/.local/go/bin`). Playwright's browsers ride the WEB repo's
  npm (`cd hibana-source && npx playwright install chromium`; the desktop probes
  want `chromium_headless_shell-1260+`).
- §70 push-mechanics: the classic `ghp_` tokens answer 401; the fine-grained PAT is
  the live form (the origin remote already embeds it — `git ls-remote` is the probe).
- §73 echo law: every Farsi byte claim is re-proven with character codes.
- The localnode (`scripts/localnode/localnode.mjs`) boots the REAL web server from
  `../hibana-source` at the pin — the differential's truth source. The web repo
  checkout must sit at `00729f56` (or its docs-only descendants) when the
  differential runs.

---

## 1. Already DONE — do not redo

- **The island re-pins, all five rounds** (154 files @ the pin, anchors re-recorded,
  `sync --check OK`). Every CSS/JS/font byte of WEB-8..12 is already embedded.
- **The whiteboard retirement's desktop half** (WEB-11, `5bf3d17`): `whiteboard.html`
  + `js/whiteboard.js` left the island; the Lane A route pair (`laneA.go`),
  `WhiteboardMiddleware` (`authinject.go`), `TestM17bWhiteboardProbe` +
  `scripts/probe-whiteboard.mjs`, the CI probe lane + artifacts step, and the loopback
  island-walk entries all retired; `detail_fragment.go` routes every board element to
  `/canvas.html`; `quicknotes_widget_render.go` lost "Go to notebook" and the list
  card's hop-link became the `data-note-edit` trigger.
- **The sadhana quadrant defaults twin** (WEB-12, `eb035b0`):
  `sadhana_render.go`'s `quadrantsAll` carries Today ☀️ / Urgent 🔥 / No deadline ♾️ /
  Personal 👤 byte-exact with the web's `sadhana.ts` at the pin (the glyph field
  carries the emoji itself).
- **The Stremio-style Download section on every desktop release page** (`7d4f1fd`,
  on main — comes to the branch at the M4 merge).
- The desktop's notebook rides ONLINE through the gateway: the web rounds are
  already VISIBLE on the online desktop. The port's job is the OFFLINE/local truth
  (the Go twins + the mirror) and the release that ships it.

---

## 2. The gap (verified this session — what the port owes)

| Surface | The web at `00729f56` | The desktop today |
|---|---|---|
| `quicknotes_widget_render.go` | — | The **pre-WEB-6** dashboard shape (the compact card, the "Quick note" label row, no scratch paper, no read-later, no settings modal, no `data-nb-*` attrs) |
| `/api/scratchpaper` (GET + PUT + PATCH) | The account row (content, color incl. `'paper'`, pattern, updated_at, revision) | **No local route** (grep-verified: zero hits in router/localapi) |
| `/api/linkdump` (GET · POST capture+undo-replay · DELETE /:id · POST /clear) | The rows (url, domain, title, favicon_url, thumb_url, meta_status, note, created_at, updated_at) | **No local route** |
| The store | `scratch_papers` + `link_dumps` tables (0081+0083+0085 / 0082+0084 shapes) | **No tables** (grep-verified) |
| The sync | The web's delta protocol exposes the **`linkdump` scope** (D-W3-3; `note` is in the field allow-list); the scratch row is a single-row LWW+revision store designed for the desktop applier | `SyncScopes` = {projects, kanban, todo, notes, ideas, clients, reports, canvas, detail} — **no linkdump scope client** |
| The prefs | 11 `users` notebook-pref columns (0082–0088) + `scratch_papers.pattern`, PATCHed through `/api/settings` | **No carriage** (grep-verified: zero of the 11 keys in `write_settings.go`/`settings.go`) |

The 11 users prefs: `link_dump_visible` (0082) · `scratch_visible`, `notes_visible`,
`sticky_default_color` (0083) · `nb_font`, `sticky_font_size` (0084) · `sp_toolbar`
(0085) · `nb_weight` (0086) · `sp_height` (0087) · `nb_font_latin`, `nb_font_fa`
(0088). Plus the row-level `scratch_papers.pattern` (0083).

---

## 3. M1 — the mirror extension (the store + the sync + the prefs carriage)

1. **`internal/store/schema_v18.go`** (the desktop's own migration family, the v17
   recipe): the two NEW tables, column-for-column with the web's migrations at the
   pin (they are additive creates — no rebuild, no cascade guards needed):
   - `scratch_papers`: `user_id TEXT PRIMARY KEY`, `content TEXT NOT NULL DEFAULT ''`,
     `color TEXT NOT NULL DEFAULT 'yellow' CHECK (color IN ('paper','yellow','green','pink','blue'))`
     (the 0085 five-name CHECK), `updated_at TEXT NOT NULL`, `revision INTEGER NOT NULL
     DEFAULT 1`, `pattern TEXT NOT NULL DEFAULT 'lines'` (0083).
   - `link_dumps`: `id TEXT PRIMARY KEY`, `user_id TEXT NOT NULL`, `url`, `domain`,
     `title`, `favicon_url`, `thumb_url`, `meta_status TEXT NOT NULL DEFAULT 'pending'
     CHECK (…'pending','fetched','failed')`, `note TEXT` (0084), `created_at`,
     `updated_at`, + the web's three indexes (user; user+created_at DESC; updated_at).
   - The migrations ladder pin in `store_v5_test.go` grows again (the S08 s14 lesson:
   the ladder count is a CI rung — move it WITH the schema, not after CI catches it).
   - The users table is NEVER served (the scope registry's law): the 11 prefs ride
     the settings carriage (next item), NOT a users mirror.
2. **The prefs carriage** — extend `internal/localapi/settings.go` +
   `internal/store/write_settings.go` with the 11 keys, mirroring the web's
   `settings.ts` PATCH wall at the pin: the junk-dies Zod-equivalent walls
   (`sp_height` giant/null → `'m'`; `nb_font` `'handwriting'` normalizes to
   `'kalam'`; `nb_font_latin`/`nb_font_fa` are `''` | `'default'` | a known slug —
   **`''` (never written) and `'default'` (explicit revert) are different truths**
   (the attr-presence law, WEB-12 find #2); the enums: `sticky_font_size` s|m|l,
   `sp_toolbar` auto|always, `nb_weight` regular|bold, `pattern` lines|grid|dots,
   `sticky_default_color` the four names). The composed-truth readers follow the §87
   F5 pattern (cached prefs + seats, defaults when the cache is cold).
3. **The `linkdump` sync scope client** — add the scope to `SyncScopes` +
   the pull/apply path (`pull.go`/`sheet.go`), consuming the web's existing delta
   scope (additive on the wire — the S13 gate must stay green at `SYNC_REF`).
   Offline writes ride the outbox (capture/DELETE/clear + the undo re-capture =
   idempotent re-POSTs by client id, the same identity law as the web's queue ops).
4. **The scratch paper sync** — the row-level path (GET the row / PUT-PATCH with
   LWW `updated_at` + the monotonic `revision`, exactly the keys the web's 0081
   designed for the desktop applier). VERIFY at the open: the web's exact transport
   for the row (the `/api/scratchpaper` endpoints vs a delta scope) and mirror it.
5. **The local routes** — the localapi handler switch (the `quicknotes.go`
   `path ==` pattern) gains `/api/scratchpaper` (GET/PUT/PATCH) and `/api/linkdump`
   (GET/POST/DELETE /:id/POST /clear) backed by the mirror, byte-compatible with
   the web's JSON envelopes at the pin.
6. **PARITY.md** — the notebook-family endpoint rows flip gateway→localapi; the
   counts line moves (the register's own convention; re-tallied by script).

**VERIFY at the open (do not assume):** how the m11 differential seeds the local
mirror (the S13 setup) — the linkdump scope client must be part of the seeding path
so the twin renders the seeded rows; if the differential seeds the store directly,
the scope client still ships (the offline truth) but the differential arms prove the
render, not the pull.

---

## 4. M2 — the Go twin family (byte-exact at `00729f56`, EN + FA)

Port the CURRENT shape of the web's render helpers — the parity source is
`hibana-source` at the pin, function by function; the m11 differential is the proof.

**The web sources to port** (read them first, whole):
- `src/routes/quicknotes-helpers.ts` — `notebookHtml` (the dashboard branch),
  `notebookSettingsHtml`, `notebookPrefsOf`, `PAPER_COLORS`/`PAPER_COLOR_HEX`,
  the `data-nb-stamp`/`data-nb-ymd` hooks, `dashNoteCard`.
- `src/routes/scratchpaper-helpers.ts` — `scratchPaperHtml` (the paper section).
- `src/routes/linkdump-helpers.ts` — `linkDumpHtml` + `linkRowHtml` (the row's
  domain heading, the URL line with the link glyph, the note line, the date chip).
- `src/routes/dashboard.ts` — the notebook section's call + the todo header's
  `data-nb-long` hook. `src/lib/jalali.ts` — `formatDayMonth`.

**The twin files** (the one-file-one-responsibility law — the widget twin shrinks,
the sections get their own files):
- `quicknotes_widget_render.go` — REWRITTEN to the current `notebookHtml`: the ⋯
  settings head (alone — "Go to notebook" stays retired), `#notebook`'s attr family
  (`data-nb-font`, `data-nb-font-latin`/`-fa` **only when a face is chosen**, 
  `data-nb-sticky-size`, `data-nb-toolbar`, `data-nb-weight`, `data-nb-sp-height`),
  the scratch paper section, the `.dash-note-headrow` (the "Sticky notes" h3 + View
  all on one line), the composer (NO label, the hidden `sticky_default_color`
  input, the placeholder), the cards row, the read-later section, the settings
  modal, the foot.
- NEW `scratchpaper_render.go` — the paper section twin (the head + the
  contenteditable surface + the pattern/color state from the row + the prefs).
- NEW `linkdump_render.go` — the read-later twin: the ONE-LINE compose grid
  `[ URL | note | + ]`, the rows (domain 0.95rem/600 · URL one size down + the link
  glyph ahead · the note's quiet italic line · the quiet DATE chip `data-nb-short`
  · the 2rem ✕), the "See more (N)" fold (list-view only), **NO view segment on
  the head** (WEB-12 moved it into the modal).
- NEW `notebook_settings_render.go` — the settings modal twin: the **TEN
  `.nb-set-grp` groups** in the two-column body — module visibility (scratch /
  sticky / read-later toggles) · paper color (the FIVE names incl. `'paper'`) ·
  pattern (lines|grid|dots) · sticky default color · sticky size (s|m|l) · writing
  weight (regular|bold) · toolbar (On selection|Always show) · paper height
  (Small|Normal|Tall) · **the font pair: TWO DROPDOWNS** (Latin = Default + the
  legacy five + the pack's nine English faces; Persian = Default + the pack's six
  Digi/Paeez faces — every option previewing its own face) · **the read-later view
  segment (List|Grid|Carousel)** — plus the compact `nb-settings-close` and the
  Close|Save foot (`[data-nb-save]`).
- The date hooks ride the fragments byte-exact (`data-nb-stamp` on the sticky +
  archive stamps, `data-nb-short` on the read-later rows, `data-nb-ymd` on the
  pinned-day chips) — attrs + the language-derived fallback text only (the client's
  `nb-dates.js` repaints them).
- The data wiring: `dashboard_render.go`/`dashboard_fragment.go` pull the prefs +
  the link rows + the paper row from the mirror into the section builder; the
  widget re-render arm (POST `/api/notes?dashboard=1`) re-renders the same truth.
- **i18n:** every new string's EN/FA pair byte-matches the web's dictionaries at
  the pin (`i18n-en` v138 / `i18n-fa` v129 — including the `font.pack*` keys and
  the retired `ld.view*` quartet that must NOT appear). The FA arm of the
  differential is pinned — کاغذ یادداشت and friends ride the §73 echo law.

**Inherited web truths (no desktop action, record-only):** the pack's known source
gaps (Adabelle lacks `( ) -`; `pen-script` is letters-only; Digi Asra lacks the
Arabic decimal separator) and the lazy-loading law (the 15 woff2 ride
unicode-range lazy — never precached on the web; on the desktop they embed in the
exe, so the Windows build size grows ~637KB — expected, note it in the release).

---

## 5. M3 — the differentials + the battery (the proof)

1. **The m11 differential** (`TestM11DifferentialDashboardFragment`, opt-in via
   `HIBANA_S13_SCENARIOS=1`) — the #notebook widget arms (GET + POST
   `/api/notes?dashboard=1`, EN + FA) **byte-exact against the real localnode at
   `00729f56`**, now rendering the FULL family: the scratch paper section (with a
   seeded row + a `'paper'`-colored row), the sticky module (hidden AND visible
   pref arms), the read-later section (seeded rows with notes + the date chips +
   the fold), the settings modal (all ten groups + both dropdowns' full option
   sets + the Save foot), the attr-presence law (`''` vs `'default'` vs a slug),
   and the FA arm (RTL + the Farsi pairs). Add arms for the scratchpaper GET/PUT
   and the linkdump route envelopes.
2. **The full battery, fresh at the head:** `go vet ./...` linux + `GOOS=windows`
   build EXIT=0 · `go test -count=1 ./...` (16+ packages) · `go test -race` ×2
   consecutive (the SKIP-grep empty) · gofmt = the legacy files exactly · the
   island gate `--check` (154 @ `00729f56`/v0.4.1.101) + the regen idempotent ·
   the localnode smoke · the m22b/m25c/s22 probes · the D-165 yaml parse ·
   `node --check` on touched `.mjs` · the staged-diff secrets scan.
3. **The store battery:** the v18 migration tests (the warm-reopen survival, the
   CHECK walls incl. `'paper'`, the ladder rung) + the sync scenarios for the
   linkdump scope (pull + the outbox write ops + the undo identity) + the prefs
   PATCH walls (the junk-dies arms).
4. **PARITY.md** row at the pin.

---

## 6. M4 — the records + the merge + the release (v0.1.120-desktop)

1. **The records debt (honest, owed before the merge):**
   - The WEB-12 re-pin (`eb035b0`) shipped with NO RECON/PROGRESS/worklog rows —
     write them (the island 139→154, the anchors, the sadhana twin, the battery).
   - The 0.1.119 interlude (`7d4f1fd` + `0cd70f7`) shipped with NO records tail —
     write the honest row (the Download section twin + the release).
   - This port's own records: RECON §92+ (the session record), the PROGRESS
     header + ledger row, the worklog entry, the DECISIONS-class entries the
     round earns (they ride the commit messages per this repo's convention).
2. **The branch reconciliation, THEN the merge:** merge `origin/main`
   (`7d4f1fd` + `0cd70f7`) and `origin/full-port` (`2222060` — RECON §90 + the
   PROGRESS/worklog tails) into the branch FIRST (records-only + the
   release-template bytes; expect trivial conflicts in RECON/PROGRESS/worklog
   appends and `desktop.yml` — resolve keeping BOTH in order, §90 before §91/§92),
   re-run the island gate + the battery on the reconciled tree, push the branch.
3. **CI ×2 at the pushed head** (all five lanes green, twice — the ×2 law; a red
   is read LIVE from the logs before any re-run; the second consecutive red is a
   real regression).
4. **The merge to main** (`--no-ff`, the message prepared in a FILE + byte-verified,
   carrying BOTH versions: desktop 0.1.120 + island @ `00729f56` / web v0.4.1.101),
   then the **autorelease** (the lockstep bump + the annotated tag
   `v0.1.120-desktop`), then the **tag lane ALL SIX GREEN**, then the release
   published (installer + portable zip + checksums.txt; every digest re-checked
   against the release API's own values AND checksums.txt's lines) →
   `/releases/latest` answers.
5. **Post-release:** both workers re-probed (`/api/health` — schema 88 unchanged;
   the desktop's local SQLite migrates its own schema independently); full-port
   carries the records; the release notes carry BOTH versions + the round's
   feature list (the five rounds' owner-visible changes: the editor family, the
   fonts incl. the pack's two dropdowns, the read-later views, the quadrant
   defaults, the whiteboard retirement, the paper settings).
6. **The owner's acceptance is the witness:** deployment + green tests + the
   release are NOT acceptance. The owner inspects (web live at v0.4.1.101; desktop
   through the ~2h auto-updater).

---

## 7. Out of scope (the honest boundaries)

- **Any NEW web work.** The web repo is READ-ONLY this round (the localnode
  checkout feeds the differentials; zero edits). The web's own recorded bugs (the
  `sadhana-page.js` `undoTimer` ReferenceError) stay the web's.
- **Session B — the MOBILE pass** — still un-run (the owner's split law: mobile is
  its own session, never mixed).
- The maintenance seeds stay recorded, untouched (the jalali.js `?v=1`/`?v=2`
  latent pair; the To-Do mid-word wrap at 980px; the mobile-nav overlap at the
  tablet breakpoint).
- The live QA credential (invalid_credentials through fourteen+ records — do not
  burn attempts); the token rotation (the owner's call).

---

## 8. The done-criteria checklist

- [ ] The mirror: schema_v18 lands (both tables, the CHECK walls, the indexes, the
      ladder rung); the v18 battery green.
- [ ] The prefs: all 11 keys PATCH-able through the local settings twin with the
      web's walls (junk dies; `''` ≠ `'default'`; `'handwriting'`→`'kalam'`).
- [ ] The sync: the linkdump scope pulls + the outbox writes + the undo identity;
      the scratch row syncs (LWW + revision); the S13 sync-scenarios lane green.
- [ ] The twins: the four render files port the web's shape at `00729f56`; the
      m11 notebook arms (EN + FA) byte-exact against the real localnode.
- [ ] The routes: `/api/scratchpaper` + `/api/linkdump` answer locally with the
      web's envelopes; PARITY.md's rows + counts move.
- [ ] The battery: vet ×2 OS · tests · race ×2 · gofmt · island gate (154 @ pin) ·
      the probes · the yaml parse · the secrets scan — all green, fresh.
- [ ] The records: the WEB-12 re-pin rows + the 0.1.119 rows + this round's rows
      (RECON/PROGRESS/worklog) written.
- [ ] The reconciliation: main + full-port merged into the branch; the gate +
      battery re-run on the reconciled tree; pushed.
- [ ] CI ×2 all-five-green at the pushed head.
- [ ] The merge + the autorelease + the tag lane (six green) + the release
      published with the digests re-checked; `/releases/latest` = v0.1.120-desktop.
- [ ] The release notes carry BOTH versions + the five rounds' feature list.
- [ ] The final report uses the status words of AGENTS.md §9, honestly.

## 9. The read-first list (in order)

1. `AGENTS.md` (this repo) + `AGENTS.md` (hibana-source — the read-only law).
2. This spec.
3. `docs/desktop/RECON.md` §87 (the S08 A′ Go-twin pattern — the exact recipe for
   twins + store + re-pin + battery), §88 (the release ladder), §89–§91.
4. hibana-source `session-records/WEB-8-EDITOR-POLISH.md` → `WEB-9-SECOND-POLISH.md`
   → `WEB-10-THIRD-POLISH.md` → `WEB-11-FOURTH-POLISH.md` → `WEB-12-FIFTH-POLISH.md`
   (the five requirements tables — every row is a parity demand).
5. hibana-source at `00729f56`: `src/routes/quicknotes-helpers.ts`,
   `scratchpaper-helpers.ts`, `linkdump-helpers.ts`, `src/routes/dashboard.ts`,
   `src/routes/settings.ts` (the PATCH wall), `migrations/0081–0088`.
6. This repo: `internal/localapi/quicknotes_widget_render.go` + `quicknotes.go` +
   `settings.go`, `internal/localapi/difftest_m11_test.go`, `internal/store/schema_v17.go`
   (the migration recipe), `internal/sync/pull.go` + `sheet.go`,
   `scripts/sync-island.mjs` (the island law), `.github/workflows/desktop.yml`.

credentials used, not stored.
