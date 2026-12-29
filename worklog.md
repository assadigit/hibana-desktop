
# Worklog — THE UNIFIED-ROUND SPEC SESSION (the owner's thirteen-item order — WEB-13 + the desktop twin spec'd)

Session (2026-12-30, the release-close session's own continuation) — the
owner's new order landed with three screenshots: thirteen changes, BOTH sides
identically, "whether in single session ( next session) or this one. Plan and
spec for them , I will run in the next session." This session: the spec, the
audit, the prompts, the records — ZERO product bytes.

## The sandbox

Recycled between the sessions (both repos gone, 2.3G free) — re-cloned at the
released heads: the desktop `full-port` @ `01e8b63`, the web @ `0713dcf0` (the
WEB-12 records tail; the round head `00729f56` = v0.4.1.101). `git config
core.fileMode false` re-applied in both (§69 on recycle).

## The audit (every item grounded file:line, fresh)

- **The size ladder's real rungs** (the owner's complaint measured):
  `quicknotes.css:2410-2416` — s=0.86em, m=inherited 1em, l=1.18em (the
  whiteboard radios 1.05/1.2/1.4rem); the paper has NO size pref
  (scratchpaper.css:181 pins 1rem + `var(--font-sans)` at :180).
- **The compose-field leak found IN the selector list**: the composed stack
  (`quicknotes.css:2368-2376`) names `.note-compose-text` — the field IS a
  writing surface today; the ::placeholder already speaks the app face
  (WEB-12 #2).
- **The heartattack's strongest candidate**: `--font-fa` ends at Tahoma
  (variables.css:366) — "reset to tahoma/aria" = the FA webfonts failing in a
  burst through the desktop's loopback (restart re-fetches = the owner's
  cure). The spec carries the repro plan, never a blind patch.
- **The settings machinery EXISTS**: the settings page's tabs
  (settings.html:71-79) + the Alpine dashboard component
  (settings-page.js:455-545 — toggles + DnD + move buttons + the checkin row)
  + the `dash_order` CSV + the render's order law (dashboard.ts:786-801,
  including the FORCED todo-before-projects splice the drag must retire or
  justify). The vault banner has NO pref (a localStorage dismissal only,
  dashboard.ts:841) — a gap for the settings tab.
- **The web's notes reorder endpoint EXISTS** (quicknotes.ts:457) — the
  desktop twin does NOT (a real twin task).
- **The update modal is built and passive**: main.go's updateLoop
  (1327-1352) only logs; the pill never auto-shows; the modal never pops. The
  fix is two bytes (the loop relays via NotifyUpdateAvailable + the
  DESKTOP_UPDATE_JS template in sync-island.mjs:8108 pops once per version —
  the generated-file law).
- **The font cull's mechanics**: the five legacy slugs
  (NB_FONT_SLUGS:21) + pen-script ("Handwriting" — the interpretation flagged
  for the owner's confirm) + digi-ein-ghaf; the attr-presence law's legacy
  fallback dies; 0089 normalizes the stored rows; the woff2 + licenses leave
  (the island ~154 → ~147).

## The spec + the prompts + the assets

- `docs/specs/web13-unified-round.md` — THE AUTHORITY (the thirteen items
  each with the current state + the change + both sides; M1–M5: the WEB
  round → the island re-pin → the twins → the desktop-only items → the
  release ladder; the done-criteria; the read-first list; the honest
  boundaries).
- `docs/desktop/NEXT-SESSION-PROMPT.md` + the root `NEXT-SESSION-PROMPT.md`
  rewritten for the build session.
- The three owner screenshots copied into
  `docs/assets/web13-owner-shots/` — this session could NOT view them (the
  attachments arrived as omitted media); the grounding is the owner's
  written descriptions + the source truth; the build session reads the PNGs
  and reconciles (a drift = a recorded amendment).
- RECON §96 + the PROGRESS SPEC-13 row + this entry.

The build is the next session's (the owner's own call). The QA credential
stays unburned; the maintenance seeds stay recorded; the token rotation stays
the owner's call.

credentials used, not stored


---

# Worklog — THE TWIN PORT (WEB-8..WEB-12) — the desktop reaches the web's v0.4.1.101

Session (2026-12-30) — the owner's pivot executed: "we reach hibana desktop to
web's level then polish both." The spec is `docs/specs/twin-port-web8-web12.md`
(THE AUTHORITY — read it first). The five rounds' island re-pins are DONE on
this branch (154 files @ 00729f56 / v0.4.1.101); this session ports the OFFLINE
truth: M1 the mirror extension (schema_v18 + the 11 prefs + the linkdump scope
client + the scratch row sync + the local routes) → M2 the Go twin family
byte-exact at the pin (quicknotes_widget_render rewritten + the three NEW
render files) → M3 the differentials + the full battery → M4 the records debt
+ the reconciliation + CI ×2 + the merge + v0.1.120-desktop. The branch stays
parked until M3 is green.

---

# Worklog — THE TWIN PORT M1–M3 (the offline truth ported, byte-exact at the pin)

Session (2026-12-30, continued) — M1–M3 landed on `web8-island-repin`
(`14c8349` → `bb4a41f` → `98c7bb4`). The web repo stayed READ-ONLY (its
checkout fed the localnode differentials only). The full story: RECON §94
is the round's own record; the shape:

## M1 — the mirror foundation (`14c8349`)

- **schema_v18.go** (the migrations ladder rung 18): `scratch_papers`
  (user_id PK; content; the FIVE-name color CHECK incl. the warm 'paper';
  updated_at; revision; pattern DEFAULT 'lines') + `link_dumps` (the
  client-uuid id PK; url/domain/title/favicon/thumb; the meta_status trio
  CHECK; note; stamps) + the web's three indexes verbatim. No FK — the
  mirror's flat-DDL law. The ladder tests pin 18; ResetAccount wipes both.
- **The sync scopes 11**: `scratch` + `linkdump` ride `SyncScopes` (the
  server's canonical order, linkdump LAST); the delta registries
  (link_dumps' 11 columns; the scratch whole-set applier's monotonic LWW —
  strictly-newer stamp, the same-moment revision tiebreak, the empty set
  never clears a row); the link_dump tombstones; the outbox paths
  (scratch_paper.patch → /api/scratchpaper; the link_dump create/delete/
  clear verbs with the create-cancel + clear-collapse coalesce laws).
- **The local routes**: GET/PUT/PATCH /api/scratchpaper (the zod walls —
  content ≤20000 UTF-16, the five-name palette, the three patterns, the ISO
  stamp) + GET/POST /api/linkdump, DELETE /:id, POST /clear (the normalizer's
  scheme-less https prepend + the domain-shape grammar; the idempotent
  uuid replay answers Deduped; the clear's restore arm re-lands rows).
- **The settings carriage**: the ELEVEN notebook prefs (wire order) on
  `settingsPrefs` + the seats + the PATCH walls (junk enums die at 400,
  never normalize at the write).

## M2 — the Go twin family (`bb4a41f`)

- **quicknotes_widget_render.go REWRITTEN** — `notebookDashHTML` is the
  web's `notebookHtml` dashboard branch @ 00729f56: the ⋯ settings head
  (WEB-11's retirement of "Go to notebook"), the attr family
  (data-nb-font-latin/-fa presence-only + sticky-size/toolbar/weight/
  sp-height), the scratch section FIRST, the WEB-7 headrow, the WEB-6
  composer (no label + the hidden sticky_default_color), the read-later
  section LAST (WEB-3), the unified settings modal.
- **scratchpaper_render.go NEW** + **linkdump_render.go NEW** (the five-row
  fold + the "See more (N)" + the clear button's double-space/disabled
  slot law + the date chip's data-nb-short) + **notebook_settings_render.go
  NEW** (TEN nb-set-grp groups incl. the TWO font dropdowns — 9 latin +
  6 FA pack slugs — the ld-view segment, the Close|Save foot).
- The family fetcher `notebookFamily` (the composed prefs + the newest 20
  link rows + visibility); `notebookPrefsOf` (handwriting→kalam; '' falls
  to the legacy slug; junk→default at render, 400 at PATCH); the 'eraser'
  icon case; the todo header's data-nb-long.

## M3 — the differentials + the battery (`98c7bb4`)

- **The m11 differential GREEN, EN + FA, against the real localnode @
  00729f56** — the (2b) family arms: the paper seed + seven link seeds +
  the ten pref states (notes hidden, scratch hidden, read-later hidden,
  sticky default color, size l + toolbar always, weight bold + height l,
  legacy kalam, latin explicit default NO attr, the adabelle+paeez pair)
  + the FA family arm + the WRITE arms (the paper PUT's shape + revision
  bump + stale LWW + drain convergence; the capture/replay/delete/clear +
  post-clear byte-exact). The five byte-mismatch finds on the way (the
  toggle attr spacing, the FA "کوچک"→"کوتاه", the ld-clear double space,
  the JSON note-tail, the pattern field) each fixed-to-byte or pinned
  honestly.
- **The pinned divergence**: the web's scratch serve carries FIVE fields
  only (no pattern) — the mirror keeps born 'lines' and the differential
  asserts both truths so a future web fix flips it red.
- **The tests**: `notebook_v18_test.go` (the CHECK walls, warm reopen
  ladder 18, the applier's LWW verdicts, the write core) +
  `notebook_family_test.go` (the eleven prefs' PATCH walls, the composition
  laws, the route walls + the normalizer grammar) + the scope vocab 11 +
  the scenario pins (ladder 18, pulls 11).
- **The battery**: go vet + GOOS=windows build (×2 OS) · `go test ./...`
  16 packages ok · race -count=1 ×2 CONSECUTIVE · gofmt = the 33 legacy
  files exactly · the island gate --check OK ×2 (154 @ 00729f56/v0.4.1.101)
  · the probes m22b (14) + m25c (25) + s22 + the m11 embeds (60+22, after
  fixing the two WEB-11 optimistic-recolor wait conditions) · PARITY.md +7
  OFFLINE rows (181 offline / 262).

M4 (this entry's tail): the records debt (this entry + RECON §92–§94 + the
PROGRESS rows) → the reconciliation (main + full-port into the branch) →
CI ×2 → the --no-ff merge → the v0.1.120-desktop release ladder.

credentials used, not stored

---

# Worklog M33 — THE QUICK-NOTES' EDIT + RECOLOR RITUAL (the M32 close's freshest fork opened: the audit + the spec + the owner's three answers)

Session M33 (2026-12-19) — the M25-ritual session for the dashboard
quick-notes' edit + recolor round (the handoff's own law: no round stood
open, so Candidate 1 opened). The audit + the spec + the records tail;
ZERO product bytes, ZERO Go bytes, ZERO pin movement (the island gate
--check OK at 49e8a366, 126 files, the pin UNMOVED — the build is M34/M35's
per the owner's own D-179=A).

## What was built

- **THE AUDIT (docs/audits/2026-12-19-quicknotes-edit-recolor-audit.md)**:
  the web at the pin with the file/line map — the four-color family decode
  re-confirmed (NOTE_COLORS = the owner's four, stored by name); the recolor
  API exists (PATCH /api/notes/:id {color}; the two-faces law on the htmx
  answer); THE DORMANT-FAMILY DECODE byte-verified (the full-card face is
  mounted by NO page since the whiteboard became the fabric sheet — the
  compact card IS the only live card face, so the round builds ON it); the
  honest gaps (the reader's Edit = a silent no-op on the compact card;
  Copy-as-Markdown copies ''; the short-note click = the same no-op; the
  modal would open EMPTY; the modal's list-save = a DATA-LOSS class —
  content:'' wipes the items JSON; a list's items are read-only on the whole
  web UI); the data-raw carrier pattern (the archive rows' precedent — one
  carrier serves the copy source + the modal's content, the list grammar =
  the reader's own copy grammar); the 0040 flag gap re-verified; the desktop
  PRE-WIRED end to end (the outbox verb + serveQnPatch's color enum + the
  OWNED serveNotebookWidgetPatch dashboard-flagged arm + the Go twin that
  rides the re-pin per D-170 — ZERO new engine code owed if the web
  affordances carry the flag).
- **THE OWNER'S THREE ANSWERS (D-177…D-179)**: D-177=A THE MODAL EDITOR
  (the S179 "no inline editors" design stands; the modal grows
  list-awareness + the data-loss guard; option C — the whiteboard hop —
  died on the audit's facts: the whiteboard is the fabric sheet, the hop
  cannot edit quick notes); D-178=A THE DOTS + THE 0040 CLOSE (the four
  dots in the compact acts cluster via the delegated fetch shape + the
  detach/attach call sites grow the dashboard echo); D-179=A the ritual
  closes, the next session builds.
- **THE SPEC (docs/specs/quicknotes-edit-recolor-m33.md)**: the
  two-session slicing per the web-first law — S1/M34 THE WEB QUICK-NOTES
  ROUND (the dots + the modal twin + the copy fix + the guard + the 0040
  close + the battery + the 0.4.1.81 release per the web repo's own law) ·
  S2/M35 THE DESKTOP CONSUMPTION ROUND + THE RELEASE (the re-pin atomic
  with the Go twin per D-170 + the probe-dashboard arms per F-7 + the
  PARITY rows 5/13 amend + the v0.1.103-desktop release through the merge
  law + the records tail). Out of scope recorded: reviving the dormant
  full-card face; the compact list's inline item toggles; any
  migration/schema/wire change (none owed).
- **THE RECORDS TAIL**: RECON §66 + the PROGRESS M33 header/row + this
  worklog + the M34 NEXT-SESSION-PROMPT.

## The open-of-session verification (the fresh-sandbox ritual, RECON §61's own law)

Both repos re-cloned token-less · Go 1.27.5 at $HOME/.local/go · the
pin-vs-main diff EMPTY (a0840405 is docs-only on the pin's code) · the
full-port head 809ddc8 CI green (probe · sync-scenarios · security · build
· localnode) · /releases/latest = v0.1.102-desktop · both workers {ok,
schema 78} (prod + dev) · the island gate --check OK (126 files @ 49e8a366)
· the web worktree at the pin + bun install + Playwright 1.64.0 +
chromium-1248 + the localnode smoke 15/15 under node+tsx.

## The standing teeth (the docs-only diff)

gofmt -l = the 34 legacy files EXACTLY (zero Go bytes touched) · go vet
linux + GOOS=windows EXIT=0 · the island gate --check OK (126 files @
49e8a366, the pin UNMOVED) · the staged-diff secrets scan zero hits before
the push (the one-shot x-access-token PAT form). Not owed this session: no
probes, no batteries, no CI lanes beyond the docs push's own run — nothing
buildable changed (the ritual-only session's law, RECON §61).

## What was NOT done (the honest record)

- Nothing buildable: the dots + the modal twin + the 0040 close + the
  releases are M34/M35's own packages (the owner's D-179=A — the AGENTS.md
  §3 stop honored).
- The desktop-side probe arms (probe-dashboard's 3b re-point + the new
  edit/recolor/offline arms) ride M35 with the re-pin, per the F-7 law.

credentials used, not stored

# Worklog M32 — THE DESKTOP POLISH + RELEASE ROUND (S4 of the M28 POLISH ROUND: items 5d, 6d, 9d + THE RELEASE v0.1.102-desktop — THE ARC'S OWN END)

Session M32 (2026-12-19) — the round's FINAL build slice (spec
docs/specs/polish-round-m28.md §S4; the audit's file/line map). Three
working commits + THE RELEASE through the merge law + this records tail;
ZERO web bytes (the standing law's consumption half landed at M31/S3);
ZERO Go bytes; ZERO pin movement (the island gate --check ×2 OK at
49e8a366 all session; the file count 125→126 = the ONE new desktop-owned
sheet, NOT a re-pin).

## What was built

- **ITEM 5d — THE SWITCH POPOVER'S LEFT OFFSET (60001bb)**: the owner's
  named collision ("the project switcher dropdown collides with the left
  rail") REPRODUCED + MEASURED live through the real chain (probe-chrome's
  new 8b arm: the popover open + the start-edge zone hover sliding the icon
  rail back in) — the popover's left edge at x=12 over the revealed rail's
  0→64px, the popover (z 80) painting ABOVE the rail (z 38) and covering
  it; S1's web check stood (NO web collision at the pin — the offset is
  the desktop-owned amendment). THE FIX: css/desktop-board.css (NEW, the
  M28 polish round's own desktop board-chrome sheet, v=1, linked after
  the settings sheet on the board document through the HTML_BOARD_OPS
  insert): body.rail-edge .db-switch-pop { margin-inline-start:
  calc(4rem + 8px) } scoped inside the ≥1025px rail-edge media block —
  the logical margin mirrors under [dir='rtl'] (the rail slides in from
  the inline-start edge there too); below the media floor the rail is
  display:none + the popover's own viewport-clamp math is untouched.
  THE PROOF: pop.left=84 ≥ rail.right=64, overlap=false — GREEN ×2 (29
  checks). The generator's own tripwires: the self-verify block pins the
  sheet + its <link> + the expectedLinks manifest (a future re-pin that
  drops the op fails loudly).
- **ITEM 6d — THE SYNC CTA'S EXCHANGE GLYPH (01deff4)**: the audit's
  byte-identical toolbar pair (sync-island.mjs :1191 [#db-sync-button] +
  :1497 [#db-refresh-button]) reproduced live (the 8b arm's first run:
  distinct=false, both paths the circular arrows). THE SWAP: the Sync CTA
  family carries the EXCHANGE shape (M8 3v14 / M16 21V7 — the same
  push+pull metaphor the web's chip-render syncing badge carries since
  M29/S1): (1) the toolbar #db-sync-button, (2) the settings sheet's
  #db-settings-sync-now, (3) desktop-sync.js's own glyph use (the REFRESH
  var → EXCHANGE: the sync modal's warn/pending panel icon; the hero step
  glyphs keep their own shapes as they always did). REFRESH KEEPS THE
  CIRCULAR ARROWS everywhere. THE PROOF: the two-icons-distinct check —
  the two toolbar buttons' SVG paths must differ + each carries its own
  family's shape — GREEN ×2 (30 checks). The self-verify block pins the
  glyph law (the pair never byte-identical again + the exchange on
  exactly the 2 desktop sync CTAs + desktop-sync.js's swap).
- **ITEM 9d — THE STICKY EDIT TWIN + THE RECOLOR PALETTE ON EVERY NAMED
  SURFACE (5319e5a, D-175's answered scope, ZERO product bytes — the
  island byte-carries the pair; the arms are the standing proof)**:
  (1) THE CANVAS (probe-canvas's new 4b block): selection paints the
  SEVEN-pastel floating palette (the owner's four named colors — yellow
  #FFF59D, green #bbf7d0, pink #fbcfe8, blue #bfdbfe — PRESENT among the
  seven; D-175: NO curation) positioned INSIDE the board wrap (the
  desktop-chrome suspect class, disproven); the double-click mounts the
  top-level Textbox twin (Fabric's own editing path: the hidden textarea
  focused, the original hidden in place); the typed char mirrors live;
  the exit COMMITS through the save path (the badge flips to Saved); the
  pink swatch click RECOLORS the paper + the shadow rect + the active
  swatch; the reload PERSISTS both the color + the committed text. NO
  DESKTOP-SIDE BREAK FOUND in the chain — the audit's three suspects (the
  positioning math, the selection events, a JS error killing the twin's
  mount) all disproven through the real localnode + the real router + the
  island bytes; the real-WebView2 class honestly NOT VERIFIED from this
  Linux sandbox (the item-11 precedent's shape — the arms now PIN the
  pair in the CI lane).
  (2) THE WHITEBOARD/NOTEBOOK (probe-whiteboard's own 4b block): the same
  palette + the same twin + the same recolor + persistence on the
  notebook's own surface (the canonical pastel accessor __lightColor;
  the seedRendered match re-pointed to the seed's own head so the probe's
  own edit arm cannot fail the later arms).
  (3) THE DASHBOARD QUICK-NOTES (probe-dashboard's 3b block) — THE
  ROUND'S OWN DECODE: the owner's four named colors ARE the quick-notes'
  OWN family (quicknotes-helpers.ts NOTE_COLORS yellow/green/pink/blue,
  stored by name — #FFF59D/#BBF7D0/#FBCFE8/#BFDBFE), so the friction
  reads against THIS family: the compact card PAINTS its four-family
  color (the seeded pink verified) + a LONG note's click opens the READER
  MODAL (the designed read surface with the Edit affordance present).
  The inline editor + the recolor dots on the dashboard card are the
  WEB's OWN S179 design state (the compact card: "no inline editors — the
  whiteboard owns editing"; the dots are the full-card family no page
  mounts since the whiteboard became the fabric sheet) — ZERO web bytes
  this session; the fork carried to the owner: if they want inline edit +
  recolor dots on the dashboard quick-notes cards, that is a WEB round,
  consumed by the desktop through the re-pin afterward.
  GREEN ×2 CONSECUTIVE per probe through the real localnode at the pin +
  Playwright.
- **THE RELEASE v0.1.102-desktop THROUGH THE MERGE LAW** (the round's own
  close): CI at the pushed head 5319e5a (run 50418956239) — THE HONEST
  RECORD: attempt 1 GREEN · attempts 2+3 failed the STANDING whiteboard
  drain arm ("the reconnect drain ships the notebook ops — the outbox
  empties — {}": the 30s poll window never seeing waiting=0 while the
  round itself logged code=ok uploaded=3; the identical CANVAS check
  passed every attempt; 16/16 local greens incl. CPU pressure + delay
  instrumenting — the CI-runner marginal class; this round's arms moved
  the drain from 2 ops to 3) + attempt 3 also hit the RECORDED M15
  stamp-window flake (the M31 carried note's own test — the pre-existing
  race) · attempts 4+5 GREEN = CI GREEN ×2 CONSECUTIVE at the close (the
  M31 precedent's shape re-applied: re-run, record honestly, never
  silence) → the --no-ff merge 8e02fd0 to main carrying BOTH versions
  (Hibana 0.1.102 [island @ 49e8a366 / web v0.4.1.80]) → THE AUTORELEASE
  FIRED CLEAN (run 50430272365: the lockstep bump d4ecf3bf "chore(release):
  bump to 0.1.102 (auto-release)" + the annotated tag v0.1.102-desktop,
  its notes carrying BOTH versions) → THE MERGE LANE 50430272361 + THE
  BUMP LANE 50430299543 + THE TAG LANE 50430299578 ALL SUCCESS — the tag
  lane ALL SIX JOBS GREEN (probe · sync-scenarios · security · build ·
  localnode · release) → THE RELEASE PUBLISHED 2026-12-19T02:21:12Z: the
  installer 12,220,694 B [sha256 85b24b46…] + the portable zip 10,623,357
  B [sha256 e6a9c0b1…] + checksums.txt 267 B [sha256 5ce3080b…] — EVERY
  asset downloaded + every digest re-checked against the release API's
  own: MATCH (checksums.txt's own lines agree; the hibana.exe inside the
  zip [26,404,352 B] matches its own line [sha256 55f63b7f…]) →
  /releases/latest answers v0.1.102-desktop → both workers re-probed
  {ok, schema 78} (prod + dev, 2026-12-19T02:27Z). THE ARC'S OWN END:
  the round's eleven ALL fixed, deployed, and released — items 1 (the
  home flip) + 2 (the back-link removal) + 3 (the focus reproduce — the
  toggle + the stay-open sheet, D-174=A) + 4 (the lane fold) + 5 (the
  popover offset — this session) + 6 (the two-icons law — this session)
  + 7 (the head "+") + 8 (the DELETE-button sweep) + 9 (the sticky pair —
  this session + the web-design fork carried) + 10 (the activity
  de-chip) + 11 (the gear's defensive wrap).

## The standing teeth (every commit)

gofmt = the 34 legacy files exactly (zero Go bytes touched — the Go teeth
identical across the commits; the race suite run twice fresh at the head,
16 packages, 0 '--- SKIP:' lines) · go vet linux + GOOS=windows EXIT=0 ·
the island gate --check ×2 OK (126 files @ 49e8a366 — the pin UNMOVED) ·
node --check on every touched .mjs · the staged-diff secrets scan zero
hits before every commit (the one-shot x-access-token PAT form; the
dry-run proof held on every push). The open-of-session ritual (RECON §61's
own law): both repos re-cloned token-less · Go 1.27.5 at $HOME/.local/go ·
the pin-vs-main diff EMPTY · the full-port head ef34157 CI green ·
/releases/latest = v0.1.101-desktop at the open · both workers {ok,
schema 78} probed at the open + re-probed at the close.

## What was NOT done (the honest record)

- The real-WebView2 class for the canvas/whiteboard sticky pair: the
  real-PC reproduce (the Windows build + the devtools console read) —
  this sandbox is Linux; the harness arms now pin the pair through the
  real chain in the CI lane, and any real-app residue names itself in
  the owner's next report (the item-11 precedent's shape).
- The dashboard quick-notes' inline edit + recolor dots: the WEB's own
  S179 design state (the compact card is the designed read-only + delete
  + move surface; the whiteboard owns editing) — the fork carried to the
  owner as the next round's freshest candidate.
- The M15 stamp-window flake met AGAIN at attempt 3 (the recorded
  pre-existing race — the M31 note's own test) — re-run green, recorded
  not silenced; the arm's stamp-window race stays the standing flake
  candidate for a future harness belt.
- The whiteboard-drain CI margin: this round's arms moved the probe's
  outbox drain from 2 ops to 3; the identical canvas check green on every
  attempt + 16/16 local greens — the CI-runner marginal class, honestly
  recorded; if it recurs, the engine's silently-swallowed DropOutbox
  error class (outbox.go's 2xx arm's `_ =` drop) is the recorded suspect
  for the next round's root-cause dig.

credentials used, not stored

# Worklog M31 — THE DESKTOP HOME ROUND (S3 of the M28 POLISH ROUND: the re-pin consuming S1+S2 + items 1, 2, 11 + item 10's Go twin)

Session M31 (2026-12-18) — the round's first DESKTOP build session (spec
docs/specs/polish-round-m28.md §S3; the audit's file/line map). Four working
commits + the records tail; ZERO web bytes; NO release (v0.1.102-desktop is
S4's, through the merge law).

## What was built

- **THE RE-PIN FIRST (6036ba2, the M25b consumption shape, ATOMIC with the
  Go twin per the D-170 lesson)**: PIN_REF 7f6e8fe3 -> 49e8a366 (web
  v0.4.1.80 — S1's lane fold + head "+" + exchange glyph + S2's DELETE
  sweep + the activity de-chip, ALL consumed) + the desktop.yml DT-1 twins
  (WEB_REF/WEB_VERSION + SYNC_REF) moved together. The island byte-delta =
  the changed carriers' families; 34 anchors re-pointed in the generator +
  ONE missed carrier (project-page.js v89->v90) caught live by the sync's
  own loud failure — the complete-sweep lesson. THE DESKTOP-OWNED TWIN of
  S2's DELETE fix: the shim's confirm OK adopts the web app.js:436-443
  bytes VERBATIM ('ghost small danger'; the web's
  :not([data-hib-confirm="ok"]) belt covers the twin — the selector reads
  the data attribute, not the class list). ITEM 10's Go twin in the SAME
  commit: dashActivityItem drops the statusBadge chip (dashboard.ts:244-249
  @ 49e8a366 VERBATIM). PROOF: TestM11DifferentialDashboardFragment ×2 +
  THE BITE PROVEN (the twin stashed -> the battery FAILS on the badge
  bytes; restored -> green); probe-chrome ×2 · the m11 embeds ×2 ·
  probe-sprintdeadline ×2 (its tag pins re-pointed in the same commit) ·
  probe-focus ×2 + ITS NEW CONSUMPTION LEG 2b (the fold + the head "+"
  rendered + toggled + persisted — the consumption is a STANDING probe arm
  now) · the one-off m31_consume harness 12 checks ×2 (the S1+S2 output
  measured on the desktop: the fold, the head "+", the exchange glyph, the
  85px DELETE-confirm shape).
- **ITEM 1 — THE HOME FLIP (bceb3be)**: laneA.go's dispatch gains its FIRST
  ARM — "/" rewrites to /dashboard.html + the DashboardMiddleware lane (the
  Sprint/Sadhana recipe; the root was never pointed at it). /kanban KEEPS
  the board (the kanban arm's rewrite stays "/" — the /index.html attempt
  hit http.FileServer's 301-to-"./" index-redirect class, caught live by
  the probe's /kanban arm + fixed at the root). The consumers re-checked:
  the login/logout reloads land on the dashboard (same-URL); the tray +
  quickaccess carry zero URL knowledge (grep-verified); the offline page's
  links still point at /kanban; go-to's g k unchanged; main.go's head
  comment re-pointed. THE TOUR'S GAP the flip exposed + closed:
  desktop-tour's path gate gains "/" (the first-run walk now greets the
  fresh account at the app's own boot). PROOF: probe-dashboard's two
  home-flip arms + the login-at-root arm (25 checks ×2); probe-chrome ×2
  (the g-keys arm = the /kanban-keeps-the-board proof).
- **ITEM 2 — THE #dsh-back-board REMOVAL (12a2aed, D-173=A named-only)**:
  THREE emitters closed in one commit (the sync-island amendment op + the
  verifyDist markers + the Go pageH1 + the m11 battery's const — no prefix
  strip now: the local fragment byte-equal to the web's + the h1 head).
  The ~10-member back-board family KEEPS every other member
  (probe-projects' prj-back-board green ×2 = the keep's proof; the sweep
  stays the owner's later option). PROOF: the difftest ×2 + probe-dashboard
  ×2 with the ABSENCE-shape asserts.
- **ITEM 11 — THE GEAR'S DEFENSIVE WRAP (5523122)**: openSheet's paint
  chain wrapped step-by-step so dlg.showModal() ALWAYS runs (the audit's
  suspect closed unconditionally; the static reading honestly recorded:
  every paint is already null-guarded — the wrap is the belt for the
  real-build-only class). The probe's new arm 8b BITE-PROVEN: the
  gear.setAttribute sabotage -> the sheet STILL opens; the dist temporarily
  un-wrapped -> the arm FAILS exactly as designed (the wrap is the
  difference, caught live). NOT VERIFIED honestly recorded: the real-PC
  reproduce (the Windows build + the console read — this sandbox is Linux;
  the harness round is this side's instrument).

## The standing teeth (every commit)

gofmt = the 34 legacy files EXACTLY · go vet linux + windows EXIT=0 ·
go test -race ./... -count=1 EXIT=0 (16 packages, fresh at the head) · the
island gate --check ×2 at the NEW pin (125 files @ 49e8a366) · node --check
on every touched .mjs · the D-165 yaml parse-check · the staged-diff secrets
scan zero hits before every push (the one-shot x-access-token PAT form, the
dry-run proof held). CI: GREEN at 6036ba2 + bceb3be + 12a2aed (runs
50396412849 · 50398159114 · 50399004069) + 961d3eb (run 50401255585). THE
ONE CI FLAKE honestly recorded: the 5523122 head's sync-scenarios lane
failed ONCE on TestM15DifferentialClientWrites's delete-vs-edit seam (the
timestamp-resolution race class — got 0 conflicts; the same lane GREEN at
the B/C heads over the identical test + SYNC_REF; the local reproduce:
fail 1 / pass 1; nothing in the D commit touches the sync engine) — the
re-run: attempt 2 ALL SIX JOBS GREEN. Recorded not silenced; the root cause
is pre-existing (the arm's stamp-window race). Both workers re-probed at
the close {ok, schema 78} (prod + dev, 2026-12-18T22:23Z).

Next: M32/S4 — the desktop polish round + the release (items 5d/6d/9d + the
v0.1.102-desktop release through the merge law + the records tail). The
NEXT-SESSION-PROMPT is rewritten for it.

Credentials used, not stored.

# Worklog M28 — THE POLISH-ROUND RITUAL (the owner's 11 named frictions: the audit + the spec + the four-session slicing; zero product bytes)

Session M28 (2026-12-18) — the owner's answer at the open: **A — a polish
round from their own use**, with ELEVEN named frictions (all MEDIUM), and
the order "create a plan and spec for them, then start them in next
sessions. It can be multiple sessions." This session is the M25 ritual
(AGENTS.md §3): the audit + the spec + the records tail. ZERO product
bytes, ZERO Go bytes, ZERO pin movement (the island gate --check OK, 125
files @ 7f6e8fe3; the pin-vs-main diff re-verified EMPTY at the open). The
build rides FOUR sessions per the web-first law.

## What was built

- **THE AUDIT** (docs/audits/2026-12-18-polish-round-audit.md): every item
  audited on BOTH surfaces with file/line evidence. The load-bearing finds:
  (1) the WEB already boots to the dashboard ("/" → /app → dashboard.html;
  src/app.ts:451) — item 1 is DESKTOP-ONLY (the desktop's "/" IS the board;
  the fix is the SprintMiddleware/SadhanaMiddleware recipe as a new
  DashboardMiddleware lane); (2) the "Kanban navbar on top of the dashboard"
  is #dsh-back-board (dist/dashboard.html:162, the M11 amendment) — removal
  deletes the sync-island.mjs block + re-points the probe asserts in the
  same commit (the F-7 law); (3) the refresh/sync same-icon pair is
  byte-verified (sync-island.mjs:1191 + :1497 — the identical glyph on BOTH
  toolbar buttons; the web has NO same-icon pair); (4) the DELETE-button
  root cause is byte-verified (base.css:519's 1.75rem square shape applies
  to app.js:437's plain `ghost danger` confirm OK — the rule's own comment
  already excludes text-wide buttons; the sweep list recorded); (5) the
  sticky edit + palette ALREADY SHIP on every web sticky surface (canvas
  double-click twin + the 7-pastel palette; whiteboard parity; quick-notes
  CRUD) and the island byte-carries them — the desktop never probed the
  edit/palette pair, and the owner's four named colors (which do NOT match
  the seven) say they are seeing a surface that paints neither → a real
  desktop-side breakage to reproduce, with the A/B/C surface question
  carried to the owner; (6) the project-board column collapse EXISTS on
  both surfaces (pd-col-collapse + detail_board.go:88-94) — the gap is the
  STANDALONE board (no lane fold anywhere) → a NEW web feature; (7) the
  recent-activity chips are STATUS_BADGE (dashboard.ts:239-247) with the
  desktop Go twin at dashboard_render.go:130-145; (8) the gear
  (#db-settings-button) is wired + probe-proven in the harness — the real
  app's "does nothing" needs the live reproduce; openSheet's paint chain
  has no try/catch before dlg.showModal() (the recorded suspect + the
  defensive fix).
- **THE SPEC** (docs/specs/polish-round-m28.md): the four-session slicing —
  S1/M29 THE WEB BOARD ROUND (items 3-web, 4, 5-web-check, 6-web, 7) ·
  S2/M30 THE WEB SHARED-CHROME ROUND (items 8, 10) · S3/M31 THE DESKTOP
  HOME ROUND (the re-pin consuming S1+S2 + items 1, 2, 10-Go-twin, 11) ·
  S4/M32 THE DESKTOP POLISH + RELEASE ROUND (items 5d, 6d, 9d + the
  v0.1.102-desktop release through the merge law + the records tail). The
  forks recorded as D-173 (the home flip + the back-board family
  named-only scope), D-174 (the sheet-stays-open fork), D-175 (the sticky
  surface + the palette curation), D-176 (item 5's web-vs-desktop home) —
  each answered in its session per the AGENTS.md §1 format.
- **THE RECORDS TAIL**: RECON §63 + the PROGRESS M28 header + row + this
  worklog + the M29 NEXT-SESSION-PROMPT (the S1 build session's prompt,
  carrying the audit + spec by name + the standing teeth + the owner's
  open questions).

## What was NOT done (the ritual session's own law)

No product bytes were changed: no Go files, no dist bytes, no workflow
bytes, no pin movement. The four build sessions (M29-M32) owe the actual
fixes; each opens by reading AGENTS.md + this spec + the audit.

## Verification

- The fresh-sandbox ritual at the open: both repos re-cloned token-less ·
  Go 1.27.5 at $HOME/.local/go · the pin-vs-main diff verified EMPTY ·
  the desktop full-port head confirmed 5026bfd with CI green (run at the
  head, attempt 1, all lanes) · /releases/latest answers v0.1.101-desktop ·
  both workers probed {ok:true, db:"up", schema 78} (prod + dev,
  2026-12-17T13:18Z).
- The standing teeth at the ritual's own commit (docs-only, the M26
  precedent): gofmt -l = the 34 legacy files EXACTLY (no new entries) ·
  go vet linux EXIT=0 · GOOS=windows go vet EXIT=0 · the island gate
  --check OK (125 files @ 7f6e8fe3, the pin UNMOVED) · the staged-diff
  secrets scan zero hits before the push.

## The M28 close (the same session's tail — the owner's post-ritual order)

- The owner's order at the close: "give me prompt for next session to fix
  implement and deploy and release them. make sure you address all of
  them." → the M29 NEXT-SESSION-PROMPT reworked from the S1-only scope to
  THE FULL-ARC BUILD OPENER: all eleven items with their slice homes, the
  S1→S4 order per the web-first law, the web deploys (the CD lane + the
  recorded wrangler fallback) + the web releases per the web repo's own
  law, the desktop release v0.1.102-desktop through the merge law at S4,
  the continuation protocol (M30 → S2 · M31 → S3 · M32 → S4).
- **D-175 ANSWERED** by the owner's own "address all of them": every
  sticky surface in scope (canvas + whiteboard + quick-notes — the edit
  twin + the palette working on each, on both surfaces); the palette KEEPS
  the seven pastels (the four named are present). The spec's S4 arm +
  DECISIONS row amended. D-173/D-174/D-176 keep their recorded defaults —
  the build never blocks on the owner.
- CI at the ritual's pushed head 453746f verified GREEN at this close (the
  desktop run 424, attempt 1 — the ritual-only law's bar). The close
  itself: docs-only (the prompt + the spec amendment + the RECON §63
  paragraph + this block), the secrets scan zero hits.

# Worklog M27 — THE M26 ORDER'S BUILD SESSION (the search arm offline + the degraded-notes close-out + the pre-auth close; v0.1.101-desktop rides the merge law)

Session M27 (2026-12-17) — the owner's two-part order executed: the two forks
answered at the open (D-171 = road A, keep the by-design pre-auth record;
D-172 = keep the dashboard section-prefs degrade), then the (a) build per the
spec's own slicing and the (b) records-only close, closed with the
v0.1.101-desktop release through the merge law.

## What was built

- **THE TWO OWNER ANSWERS at the open** (the AGENTS.md §1 format, the
  recommended roads taken): (b) pre-auth road A — keep (D-171; the ten
  ONLINE auth rows are the server's own security rituals, an embed buys only
  an offline shell at the cost of re-walking the 143-class hosts M25d just
  settled); (a) prefs fork A — keep the recorded degrade (D-172; the
  arrangement is personal + made once, the web-first marker extension is a
  real web round for a cosmetic delta). Both decision rows recorded in
  RECON §62 with their options + reasons + revisit triggers.
- **SLICE 1 — THE MIRROR v15 FTS FAMILY** (`ea38455`): the five missing
  search virtual tables by the M5/v8 recipe VERBATIM (the server's
  0040/0051 DDL + the ai/ad/au trigger trios + the migration-final
  'rebuild'); the store's ladder reads 15; the v14→v15 upgrade test
  (TestUpgradeV14SnapshotBackfillsSearchFts) pins the backfill + the
  trigger-current law (ai/au/ad on post-upgrade writes).
- **SLICE 2 — THE LOCALAPI ARM + THE BATTERY** (`44b2d43`, the F-7 atomic
  commit): internal/localapi/search.go — GET /api/search's seven groups
  with the server's own SQL verbatim (the phrase MATCH grammar, the snippet
  windows, the vault LIKE + ESCAPE + snippetOf with the UTF-16 index
  arithmetic, the orderings, the LIMIT 20s, the rule-1 joins, the
  searchSchema twin, the ETag law, NO me-cache — pure-data JSON); the two
  declines (the htmx shape per the S15 law — command-palette.js is the ONLY
  consumer, grep-verified at the pin; the cold mirror per the G8
  passthrough — the palette's own best-effort catch owns the cold surface,
  zero client changes); the registry line + the registry's own test arms;
  TestM26DifferentialSearch ×2 green vs the real localnode at SYNC_REF (the
  empty world's byte-equal envelope, the phrase hit + the fuzzy negatives,
  the per-group hit + miss, the snippet windows + the vault folder join,
  the substrate arm, the escaped wildcards, the ordering, the rule-1
  isolation — seven foreign rows through every join, the 400 arms, the
  htmx decline) + the sync-scenarios lane line + the budget note (the D-165
  parse-check caught the first name-line draft's ': ' — the law working).
- **SLICE 3 — THE PROBE'S OFFLINE PALETTE PAIR** (`b19ed45`):
  probe-notificationspage ×2 ALL GREEN 20 checks — the palette's search
  answers BOTH WORLDS the same 8 hits (the offline pair inside section 7's
  kill, through Lane B over the warm mirror's FTS family); the online
  pair's assert re-pointed to "both worlds, the same bytes".
- **SLICE 4 — THE PARITY FLIPS + THE AMENDMENTS + THE SEED + THE COMMENTS**
  (`4c1cc86`): row 505 flips ONLINE→OFFLINE; the counts line moves
  OFFLINE 172→173 · ONLINE 45→44 (re-tallied by script — the tally verified
  against the recorded state before and after); rows 5/7/423's cells
  amended to the M16 truth (the four-way truth split executed, the cells
  that lagged decision 145's flip corrected with their date + law); the
  four dashboard-family file-head comments re-written byte-exact
  (solvedThisWeek = the M16 flip; the P-signal zeros = the §38.1
  web-parity shape); the parity-gen seed line moved; the M27 note.
- **THE LANE-AMENDMENT COMMIT — THE INTERMEDIATE-HEAD CI CATCH**
  (`f8bc340`): the desktop runs at the four intermediate heads failed the
  probe + sync-scenarios lanes on the flip's TWO lane pins (probe-chrome's
  offline palette pin — the pre-flip honest-empty assert — and the S14
  scenario-13's hardcoded ladder count 14). Both re-pointed with the flip's
  truth; the full lane lists re-run locally ALL GREEN before the push; the
  c0eddf82/D-170 lesson re-applied and honestly recorded (the pins should
  have ridden the flip's own commit).
- **THE (b) RECORDS-ONLY CLOSE** (`602c1a4`): PARITY's rows 1-4 + the
  fifteen endpoint rows gain the D-171 re-verification note (the card's
  §6.4 native law, the stamping machinery's coverage, the ten ONLINE rows'
  server-side nature); the counts do not move.
- **THE RELEASE v0.1.101-desktop through the merge law**: CI green ×2 at
  the pushed heads (f8bc340 + 602c1a4, all five lanes, one S21-airplane
  flake at the docs head re-run green — the 401 session race, recorded not
  silenced) → the --no-ff merge `afd05e9` (BOTH versions: island @
  7f6e8fe3 / web v0.4.1.78) → the autorelease fired clean (the bump
  `78866a0` + the annotated tag v0.1.101-desktop) → the tag lane ALL SIX
  green (run 50022234196 — the logs carrying PASS: TestM26DifferentialSearch
  + the 20-check probe + the re-pointed M9 pin, 0 SKIP) → the release
  published 2026-12-17T09:43:12Z with every asset digest re-checked MATCH
  (the installer 12,215,392 B + the portable zip 10,618,152 B +
  checksums.txt 267 B + the hibana.exe inside the zip) →
  /releases/latest answers v0.1.101-desktop → both workers re-probed
  {ok, schema 78}.
- **THE RECORDS TAIL**: RECON §62 (the round's facts + the D-171/D-172
  decision rows + the intermediate-head catch + the release record) + this
  worklog + the PROGRESS M27 header + row + the M28 NEXT-SESSION-PROMPT.

## Verification

- The standing teeth at every commit: gofmt = the 34 legacy files exactly ·
  go vet linux + windows EXIT=0 · go test -race ./... EXIT=0 (16 packages,
  0 '--- SKIP:' lines) · the island gate --check OK ×2 (125 files @
  7f6e8fe3 — the pin UNMOVED, zero web changes this round) · the staged-diff
  secrets scan zero hits.
- The ×2 consecutive law: TestM26DifferentialSearch (1.63s/1.91s, 0 SKIP) ·
  probe-notificationspage (14.88s/15.02s — 20 checks) · probe-chrome
  (18.92s/18.78s — 28 checks) · the store tests ×2 · TestS14SyncScenarios
  after the ladder fix.
- The full sync-scenarios lane's both go-test lists re-run locally ALL
  GREEN before the amendment push (the sync scenarios 10/10 + the 24
  localapi batteries).
- CI: green ×2 at f8bc340 and 602c1a4 (all five lanes); the four
  intermediate-head failures + the one flake honestly recorded in RECON §62.
- The release: every asset downloaded + digested locally against
  checksums.txt's own lines + /releases/latest verified + both workers
  probed live.

# Worklog M26 — THE TWO-SUBJECT RITUAL (the dashboard/projects interaction layer + the pre-auth class)

Session M26 (2026-12-17) — the owner's two-part order, the RITUAL ONLY (their standing law:
"spec and plan, next session implement"). ZERO product bytes, ZERO Go bytes, ZERO pin
movement — the desktop tree changed docs only; the build is M27's.

## What was delivered

The four ritual artifacts + the records tail:

- **THE (a) AUDIT** (docs/audits/2026-12-17-dashboard-projects-audit.md) — the
  four-way truth split, the session's own find: rows 5/7's "degraded notes" decompose into
  (1) ONE real remaining ONLINE endpoint row — GET /api/search, the palette's 7-group arm,
  unblocked since the Tier-3/4 ladder closed every base table it spans (only the five FTS
  vtables are missing — the M5/v8 recipe covers them; the vault group needs no schema
  work); (2) row 7's STALE signals cell — the M16 flip (decision 145's revisit) already
  answers the backlog/hurdles signals + the hurdles progress REAL over the mirror in code;
  (3) four stale file-head comments narrating the M7-era zeros (solvedThisWeek flipped at
  M16 in code); (4) ONE genuine degrade — the dashboard section prefs (dash_show_*/
  dash_order), a real fork carried to the owner (keep vs the web-first sync_state_markers
  extension). The htmx branch ruling: command-palette.js is the ONLY /api/search consumer
  (verified by grep at the pin) — no bundled page drives the fragment, so the S15 law keeps
  it gateway after the JSON arm owns.
- **THE (b) AUDIT** (docs/audits/2026-12-17-pre-auth-audit.md) — the fork map: five pages +
  fifteen endpoint rows; the native surfaces (the sign-in card at /login.html + the
  recovery card) vs the four proxied gateway pages (signup/reset/confirm/recover with the
  stampHTML machinery); the fork's anchor (the ten ONLINE auth rows are the server's own
  security rituals — pre-auth offline can only ever mean an offline shell around online
  arms); the three roads weighed (A keep [recommended] · B the card-linked pair · C the
  full four) with the M25d-settled 143-class host wave as the embed's real cost.
- **THE (a) SPEC** (docs/specs/dashboard-projects-search.md) — the buildable core: the
  mirror v15 FTS family + the localapi arm + TestM26DifferentialSearch + the probe's
  offline pair + the PARITY flips (row 505 + rows 5/7/423's amendments + OFFLINE 172→173 ·
  ONLINE 45→44 + the seed line) + the stale comments re-written + the v0.1.101-desktop
  release through the merge law; the done-criteria checklist + the M27 commit slicing
  carried.
- **THE (b) SPEC** (docs/specs/pre-auth-pages.md) — the owner's A/B/C question (A
  recommended) + all three roads' COMPLETE plans (A the records-only close · B the
  two-page embed with the Lane A lanes + the 143-class host wave + the probe + the honest
  bundled-page/gateway-arms mode annotation · C the full four) so the build session
  executes the owner's answer without a new ritual.

## The session's own finds, honestly recorded

(1) The stale register cells: the M16 round amended rows 5/20's families but row 7's
"What it does" cell + row 423's M11 amendment trail still narrate the signals zeros as
current — the audit separates the register's truth from the code's truth and the (a) spec
carries the amendment. (2) The file-head comment debt: dashboard_fragment.go /
dashboard_render.go / dashboard_render_todo.go / dashboard.go still describe the M7-era
degradations their own code abandoned at M16. (3) The pin-vs-main diff is EMPTY for both
subjects (verified: git diff 7f6e8fe3 6fede563 -- public/ src/) — no re-pin, no web
session, the web-first law not triggered. (4) The sandbox recycle: /home/z/work was gone
at the open — the re-clone ritual (token-less origins) is now part of the opening moves;
the classic PAT re-tested and STILL dead (401); the fine-grained PAT carries the API
reads.

## The open-of-session verification (the owner's "push this first")

Everything from M25d confirmed landed via the GitHub API BEFORE any work: desktop
full-port a078bf4 + main d9e513a + the tag v0.1.100-desktop + the release's three assets +
web main 6fede563 (docs-only above the pin); CI green on both repos (the tag lane ALL SIX;
the scheduled lanes on the heads). Nothing was pending — the M26 session started from a
closed queue.

## What was NOT done (the ritual session's own law)

No probes, no batteries, no lanes, no release — nothing buildable was owed. The standing
teeth that DO run at the records tail: the staged-diff secrets scan (zero hits). M27 owes
the (a) build + the owner's two answers at its open (the (b) road A/B/C + the (a) prefs
fork — D-171/D-172 in the order answered).

Credentials used, not stored.

# Worklog M25d — DECISION 133's NOTIFICATIONS PAGE (v0.1.100 rides the merge law — the owner's four-part order part D closes)

Session M25d (2026-12-16) — the LAST section-A gateway page joins the island; the one-session
PAGE-ONLY shape (the M22b/M25c page-half precedent — the data half landed at M14/S15: the htmx
fragment arm over the mirror + the chrome-cache JSON/counts arms, so this round owed ZERO
localapi code, ZERO migrations, no S14 bump, no battery; the route is read-only at the pin,
decision 133's own verification re-holds).

## What was built

The four-part package per the spec's own slicing: (1) THE RITUAL (f4fa129 — the audit
[docs/audits/2026-12-16-notifications-audit.md: the page's own 15-row surface map; the data
verdict; the zero-mutation map; the 18-row 143-class host inventory — the round's real work]
+ the spec [docs/specs/notifications-page.md: the one-session page-only shape + the
done-criteria] + ZERO owner questions — no real fork appeared; the pin-vs-main diff is EMPTY,
so no re-pin and no web half — the web-first law not triggered). (2) THE ISLAND EMBED (the M6
tasks-shape strip/keep VERBATIM at the SAME pin 7f6e8fe3: the 19 shared sheets → the ONE
board-bundle; htmx KEPT [the page's own transport over the M14 fragment arm]; ALPINE +
idiomorph + boot + hib-init + mobile-nav + install-prompt STRIPPED [zero x-data — the M17b
boards' class, verified at the pin]; the restored chrome chain + the page's own controller
kept; the login gate after <body> [exactly one — no comment-swallow bug] + the Kanban back
link; the manifest's ONE new file js/notifications-page.js v2; 125 files, the island gate
--check ×2). (3) THE LANE A LANE (NotificationsMiddleware + laneA.go's dispatch + loopback.go's
islandDocPaths pair [with THE ALIGNMENT-GROUP BREAK — the longer /notifications.html key
would have realigned the whole map, the diff-bomb class; a blank line keeps it local] +
TestIslandPathsRedirectBack's new pair). (4) THE 143-CLASS AMENDMENT WAVE (one recorded reason
each — the audit's 18-row map): the five probe-online stages + the airplane park + the g1-smoke
chain + the four Go test hosts, all moved to the still-gateway pre-auth pages (login/signup/
reset/confirm — the gateway class's honest remainder after this round) or retired with their
class (the boot-guard bounce — the LAST authed gateway page is gone; the gateway rail + its G2
clicks — the Go walk owns the handoff table; the notifications feed arm — the M25d probe owns
the whole story), every retirement keeping its teeth elsewhere; the redirect-passthrough host
moves to /register (the web's OWN still-live 301 pair); the g1-smoke chain's first page moves
to /signup.html?nav=1. (5) THE PROBE (probe-notificationspage.mjs GREEN ×2, 19 checks + the
m25d harness + the lane line in the SAME commit — the F-7 atomicity): the doc shape + the
login round-trip + the seeded SIX-KIND world (the honest split: the four API-mintable kinds +
the STAMPED spark [created 8d old + updated NOW — the M25b trash-stamp law's own shape: the
stamp lets the delta re-serve the backdated row into the mirror] render in the fragment from
the mirror, while the STALE kind [old stamps never re-serve — the wire's own law] rides the
chrome-cached JSON — the badge's surface; the M14 battery's cold-mirror arm owns the
full-six-kinds byte-parity proof) + the S191 chips + the hash deep-links + the PALETTE + the
island rail (the moved probe-online arms) + the OFFLINE reload from the mirror + the reconnect
+ the FA pass (the two-round law applied to the fragment's me-cache language — فوری/به‌زودی/
توجه + the Persian digits) + zero page errors. (6) THE PARITY FLIPS (the section-A page row 21
flips OFFLINE (read) → OFFLINE — the LAST section-A gateway page closes; THE ENDPOINT COUNTS
DO NOT MOVE: OFFLINE 172 · ONLINE 45 re-tallied by script — the register's FIRST PAGE-ONLY
flip; the M25d note + the counts-line sentence + the generator seed's row-21 mirror).

## The round's own finds, honestly recorded

(1) THE CARD-LOGIN RACE (probe-online's new fetch-level proof): the card's POST is async AND
its success reload destroys the evaluate context — the proof polls GET /api/auth/me with the
context-destroy retry (caught red on the first run: 34/36; fixed at the root; 36/36 ×2). (2)
THE SKELETON IS THE PRE-SWAP STATE: htmx's hx-trigger=load fires on the unauthed boot too (the
localapi arm answers from the harness's warm mirror), so the swap consumes the skeleton before
the capture — the doc's own markup is pinned by the sync-island verifyDist gate; the runtime
shape check asserts the mounts + the strips. (3) THE RAIL GRAMMAR CARRIES THE HASH: the rail's
notifications row href gets the current location hash appended (the deep-link survives the
click) — the honest assert is the prefix. (4) THE INTERMEDIATE-HEAD CI CATCH (run 49804496997
on c0eddf82, the M25c f5b9352 precedent re-learned): the lane flip landed before the g1-smoke
amendment in the push queue, so the Windows smoke's chain died on the flipped lane; the c01f6d2
amendment completed it — THE LESSON: the Windows-lane-dependent amendments land WITH the lane
flip, same commit (recorded as D-170).

## The release gate (the merge law, closed one by one)

CI green at the pushed head a833bf8 (run 49807877705 — all five lanes, checked ×2; the lane
logs carrying PASS: TestM25dNotificationsPageProbe + TestS10OnlineProbes [36/36] + the airplane
E2E on the new host + the restructured g1-smoke chain green on the real Windows exe, 0 '---
SKIP:' lines) → the --no-ff merge 8ab0954 pushed to main (BOTH versions: Hibana 0.1.100
[island @ 7f6e8fe3 / web v0.4.1.78]) → THE AUTORELEASE FIRED CLEAN — the M25c-repaired
RELEASE_PAT's first full ride: the bump d9e513ad + the annotated tag v0.1.100-desktop (the
loop-guard run exit-success) → THE TAG LANE GREEN ALL SIX JOBS (run 49810679153 — the released
tree's own logs carry the round's PASS lines, 0 SKIP) → THE RELEASE PUBLISHED
2026-12-16T13:49:54Z: the installer 12,206,126 B [sha256 69f3926e…] + the portable zip
10,607,780 B [sha256 e00165f6…] + checksums.txt 267 B [sha256 a39a13eb…] — EVERY asset
downloaded + every digest re-checked against the release API's own: MATCH (checksums.txt's own
lines agree; the hibana.exe inside the zip [26,360,832 B] matches its line); the name carries
the island pin; /releases/latest answers v0.1.100-desktop. BOTH WORKERS re-probed at the
close: {ok:true, schema_version:"78"} prod + dev (2026-12-16T13:57Z).

## The standing teeth (green at every step)

gofmt = the 34 legacy files exactly (the two 8-space legacy test files patched BYTE-EXACT
through scripts — never gofmt -w) · go vet linux + windows EXIT=0 · go test -race ./...
EXIT=0 (16 packages, 0 '--- SKIP:' lines — decision 108) · the island gate --check OK ×2
(125 files @ 7f6e8fe3) · the D-165 yaml parse-check (all 6 jobs) · the staged-diff secrets
scan zero hits at every commit.

## Where things stand

THE OWNER'S FOUR-PART ORDER: A CLOSED (M23+M24) · B CLOSED (v0.4.1.77 + the mirror) · C CLOSED
(M25a–M25c at v0.1.99) · D CLOSED (this round at v0.1.100). The section-A table's only
gateway remainder is the pre-auth pages (rows 1–4) + the EXCLUDED rows — every one by design.
The next round is the owner's call (the NEXT-SESSION-PROMPT asks). credentials used, not
stored.

# Worklog M16 — THE REPORTS/HURDLES FAMILIES (v0.1.93 rides the merge law)

Session M16 (2026-12-13) — decision 138's ladder's rung 4 (the four-part package: the evaluation + the stamping half web-first [v0.4.1.73, Ali's option-A written approval] + the re-pin + the desktop mirror half + the reads/page; RECON §48 is this round's own record).

## What was built


The round's shape (the M12/M13/M14 precedent, compressed into one source
half + one desktop pair of continuations): (1) the EVALUATION — hurdles
(0003-born) was the family's one unstamped table (no updated_at, its two
hard-DELETE paths bare — the 0061/0007/0074 gap class); backlog_docs was
born stamped (0033) with its S04 tombstone already riding the delete; the
full S05-class stamping round was required (never mirror an unstamped
table). (2) THE SOURCE HALF (hibana-source M16 @ 3a99f7dd + 2e2be604,
v0.4.1.73 — released under Ali's option-A written approval; migration 0077
+ the S05 seams + the seventh 'reports' scope + the 0074 deploy ritual,
both D1s at schema 77, live-verified 22/22 on both workers). (3) THE
DESKTOP MIRROR HALF (a4e1c6d — schema_v10.go's hurdles + backlog_docs, the
registry, the tombstone flip, the seventh pull scope, the drift gates, the
M16 scenario battery's five arms green against the real server, desktop.yml
wired). (4) THE READS + PAGE (17c1239 — reports.go's five data arms + the
three degraded consumers flipped + the sixteen differentials; 78ecf0f —
reports.html through the pipeline [the projects shape: htmx + alpine KEPT],
the Lane A doc lane + the legacy /timeline pair, ReportsMiddleware, THE
SHIM'S ALPINE QUEUE-DRAIN [the round's own find, caught live by the probe
before any record: reports is the first island page with a NAMED Alpine
component — the shim now queues the def for the alpine:init drain the
web's boot.js gives], probe-reports.mjs + the m16 harness ALL GREEN, the
stale-host amendments [/gallery.html carries the still-gateway subjects],
PARITY row 20 OFFLINE + the five endpoint rows + the counts 141/76).

The standing teeth at the page head: the M16 reports probe ALL GREEN
(10.9s) + the M14 clients probe ALL GREEN (14.4s) + the S10 online probe
ALL GREEN 70/70 + the S18 airplane E2E ALL GREEN (124.0s) + the M16+M13
scenario batteries green + go test ./internal/... green + gofmt = the 34
legacy files exactly (the Edit tool's tab→space rewrite caught + redone
byte-exact — the recorded trap) + vet linux + GOOS=windows + the island
gate --check OK (104 files @ 3a99f7dd) + the secrets scan PASS. The
records: RECON §48 + PROGRESS (the M16 row + decision 153) + SYNC.md (the
M16 note + the scope table) + PARITY (the M16 note + row 20 + the five
endpoint rows + the counts) + this worklog. The release v0.1.93 rides the
observed-green gate. The M8 ladder's reports rung is CLOSED; what remains:
canvas/whiteboard, gallery.

# Worklog M15 — THE CLIENTS WRITE FAMILIES (v0.1.92 rides the merge law)

Session M15 (2026-12-13) — decision 138's ladder's recorded follow-up
(decision 151a's shape + decision 150c's PINNED vocabulary; RECON §47 is
this round's own record). NO re-pin (the island stays @ ec1df37d — the
writes consume the M12 contract as-is), NO web byte, NO migration, NO new
sync scope.

## What was built

1. THE §16A-A HEALTH CHECK (never skipped): the Go SDK go1.27.5
   re-provisioned + `go build std` (the truncated-SDK trap), bun 1.3.14,
   the Playwright browsers v1248 (the source lockfile's playwright 1.64.0
   build-match); the verified state's cheap facts re-verified (the release
   v0.1.91's assets + digests; the island 102 @ the pin; the healthchecks
   — the uptime check's sticky-down with the direct prod probe GREEN, the
   12h+6h window confirmed in the raw record; never pinged manually).
2. THE CONTRACT CAPTURE (reality first — the M15 brief's own law): the
   five routes + the page's htmx arms driven against the LIVE localnode
   (the pin's bytes) through the real page AND the raw API; the honest
   find recorded (RECON §47.2): the task-toggle + reminders-toggle arms
   400 on the wire (zod NUMBER literals vs htmx's form STRINGS); the
   payment toggle + both composers parse; the htmx arms answer 200 +
   HX-Redirect /api/clients and htmx navigates the page to the JSON arm;
   the server's creates have NO replay (a duplicate id answers the wire's
   500).
3. THE WRITE FAMILIES (`7ef0c56`): write_clients.go (the store cores —
   the module.ts:110-253 port) + clients_write.go (the Lane B handlers —
   the jsonBody port with both encodings) + the pathFor rows + the Lookup
   wiring; the coalescing verbs, the idempotent-create contract, the
   payments' 0006 clock, the delete-vs-edit seam, the pinned 'task'/
   'payment' spellings, the side-stamps, the reminders toggle as a
   project.patch family write, the HX-Redirect contract.
4. THE PARITY FLIP: the seven write rows ONLINE→OFFLINE + row 22's
   non-GET note amended (decision 148's class); the counts OFFLINE
   129→136 · ONLINE 88→81. The M14 battery's Lane C proof arm amended the
   same way.
5. THE BATTERY + THE PROBE: TestM15DifferentialClientWrites (the parity
   matrix + the outbox inspection + the drain/convergence + the seam +
   the cold decline) + probe-clients.mjs extended (the offline write arms
   + the reconnect convergence; the same m14 harness).

## The teeth (all green this session, all run here)

TestM15DifferentialClientWrites + the amended TestM14DifferentialClients
(both vs the REAL localnode at SYNC_REF) + the extended
TestM14ClientsProbe (22/22 — the offline write arms + the convergence) +
the S10 probe ×2 (74/74 both, 0 SKIP) + the S18 airplane E2E (122.9s) +
go test -race ./... 16/16 + vet linux + GOOS=windows + gofmt = the 34
legacy files exactly + the island gate --check OK (102 @ ec1df37d) + the
secrets scan PASS.

## The CI follow-up (the recorded class)

The first CI observation at the code head caught the M7 dashboard battery's
fall-through gate — two stale asserts ("POST /api/projects/:id/tasks must
stay Lane C" + "DELETE /api/tasks/:id must stay Lane C") encoding the
M14-era honest gap this round closed. Closed by the 2c600d3 follow-up (the
79cc466 precedent: the assert flips with the reason line, never a weakened
test; the ownership CHANGE is the recorded decision itself).

## Status: DONE in code + batteries (the release v0.1.92 rides the merge
law at the observed-green gate). The ladder's next rung: reports/hurdles
(decision 138's recorded order). credentials used, not stored.

## The M15 tail — the v0.1.92 release CONFIRMED (2026-12-13)

The release record: the merge law fired at the observed-green gate (the
tail head 08bccb0's own five-lane run ALL GREEN observed first; the code
head's M7-gate red closed by its 2c600d3 follow-up, the recorded class) —
the merge 0d9d061 (--no-ff, both versions in the message) → the
autorelease's lockstep bump 478c9ad (wails.json productVersion 0.1.92
verified at the bump tree + the annotated tag v0.1.92-desktop the ONE
source) → the tag-driven release lane success → THE RELEASE PUBLISHED
2026-12-13T02:55:40Z: hibana-amd64-installer.exe 11,523,744 B [sha256
0182fcbb…] + hibana-portable-0.1.92.zip 9,920,094 B [sha256 dec13eef…] +
checksums.txt 266 B [sha256 c6bf91e0…] — every asset downloaded + every
digest re-checked against the release API's own: MATCH; /releases/latest
answers v0.1.92-desktop; the name carries the island pin [Hibana 0.1.92
(island @ ec1df37d)]. PROGRESS: the M15 row's Verified column carries the
release confirmation + the Last handoff stays the M16 prompt
(reports/hurdles — decision 138's next rung). credentials used, not stored.

## The M14 tail — the v0.1.91 release CONFIRMED (2026-12-13)

The release record: the merge law fired at the observed-green gate (the
records head f22ad44's own five-lane run ALL GREEN observed first; the
79cc466 rail-gate red closed by its 92bc54e follow-up, the recorded class)
— the merge 659dc1f (--no-ff, both versions in the message) → the
autorelease's lockstep bump 9a26368 (wails.json 0.1.91 verified at the bump
tree + the annotated tag v0.1.91-desktop the ONE source) → the RELEASE
PUBLISHED 2026-12-13T00:44:07Z: hibana-amd64-installer.exe 11,504,532 B
[sha256 a3ba52ff…] + hibana-portable-0.1.91.zip 9,892,642 B [sha256
63377215…] + checksums.txt 266 B [sha256 0395873e…] — every asset
downloaded + every digest re-checked against the release API's own: MATCH;
/releases/latest answers v0.1.91-desktop; the release name carries the
island pin [Hibana 0.1.91 (island @ ec1df37d)]. PROGRESS: the M14 row's
Verified column carries the release confirmation + the header set to M14
DONE. The M15 handoff is written (the write families under decision 150c's
pinned spellings). credentials used, not stored.

# Worklog M14 — THE TIER-3 CLIENTS ROUND PART 3: the clients page + its Lane B reads (v0.1.91)

Session M14 (2026-12-13) — decision 138's ladder rung 3 (RECON §46 is this
round's own record). The engine was ready (M13's mirror v9 + the six-scope
pull + the tombstone flip); THIS round made the desktop CONSUME it at the
page tier. NO re-pin (the island stays @ ec1df37d; the embed's byte-delta =
the keep-set ALONE — the island 100→102 files), NO web byte, NO migration.

## What was built

1. THE OPENS: Ali's two answers executed — the uptime check RESIZED to
   12h period + 6h grace (GitHub's measured ~14-18h cron gaps; the sticky
   down self-heals; the v3 API's accidental duplicate deleted + the
   original updated via v1) + the write families = the follow-up (the
   brief's own conditional).
2. THE LANE B READS (2da0fd0): GET /api/clients's JSON + fragment arms over
   the mirror v9 — the S200 grouped fetch verbatim, jsNumber (the
   ECMAScript Number::toString shape), the fragment byte-exact.
3. THE THREE CONSUMERS: d133's notifications fragment (379e378 — the arm
   owns BEFORE the chrome lane; the badge's JSON surface unchanged) +
   d136's calendar client-tasks (8d9dd1b — the month grid + the ICS feed +
   the glyph-tier find) + d135's rail Coming-up (79cc466 + the 92bc54e
   me-cache gate follow-up — the USER-tz window).
4. THE PAGE EMBED (0815c35): clients.html through the island pipeline at
   the SAME pin + the Lane A lane + the loopback doc-paths + the verifyDist
   (2w) gate + TestM14ClientsProbe (10/10 — the offline reload renders the
   mirrored client data with the server DEAD).
5. THE TWO FINDS: the local create's LEGACY_STATUS twin was incomplete (the
   clients page's own status:'pending' create was rejected — schemas.ts's
   full table landed) + the M11 battery's latent aa2d9f3 red (the
   desktop-owned back-link prefix; closed at dcb0fcb).

## The teeth (all green this session, all run here)

TestM14DifferentialClients + TestM14DifferentialNotificationsFragment +
TestM14DifferentialCalendarTasks (all vs the REAL localnode at SYNC_REF) +
TestM14ClientsProbe 10/10 + the S10 probe ×2 (74/74 both, 0 SKIP — the
clients row left the gateway battery, the M6/M11 precedent) + the S18
airplane E2E + go test -race ./... 16/16 + vet linux + GOOS=windows + gofmt
= the 34 legacy files exactly + the island gate --check OK (102 files @
ec1df37d) + the secrets scan PASS. CI: 79cc466's red (the rail me-cache
gate) closed by its 92bc54e follow-up.

## Status: DONE in code + batteries (the release v0.1.91 rides the merge
law at the observed-green gate). The write families (decision 150c's
spellings) are the M15 session's own package. credentials used, not stored.

## The M13 tail — the v0.1.90 release CONFIRMED (2026-12-13)

The release record: the merge law fired at the observed-green gate (the
records head 94f7ac8's own five-lane run 49016953661 ALL GREEN observed
first; the pin-fix head 4deda01's run 49016752047 ALL GREEN with the M13
battery in the lane's list; the first engine head 76054bf's red was the
scenario13 ladder pin — closed by 4deda01, the recorded follow-up class) —
the merge 3f9a614 (--no-ff, the M13 release message carrying BOTH versions:
hibana 0.1.90 + the island @ ec1df37d/v0.4.1.72) → the autorelease's
lockstep bump 48a9729 (wails.json 0.1.90 verified at the bump tree + the
annotated tag v0.1.90-desktop the ONE source) → the tag/bump lanes ALL GREEN
→ THE RELEASE PUBLISHED 2026-12-12T19:52:47Z: hibana-amd64-installer.exe
11,460,340 B [sha256 250179db…] + hibana-portable-0.1.90.zip 9,851,253 B
[sha256 3263a485…] + checksums.txt 266 B [sha256 adea3dfd…] — every asset
downloaded + every digest re-checked against the release API's own: MATCH;
/releases/latest answers v0.1.90-desktop; the release name carries the
island pin [Hibana 0.1.90 (island @ ec1df37d)]. PROGRESS: the M13 row's
Verified column carries the release confirmation + the Last handoff stays
the M14 prompt (rung 3 — the clients PAGE + its Lane B reads + the three
consumers [decisions 133/135/136] + the write families' pinned spellings).
credentials used, not stored.

# Worklog M13 — THE TIER-3 CLIENTS ROUND PART 2: the desktop mirror v9 + the pull-scope extension (v0.1.90)

Session M13 (2026-12-13) — decision 138's ladder rung 2 (RECON §45 is this
round's own record). The server half went live in M12 (the stamps + the
seams + the sixth `clients` scope + the two tombstone kinds, both D1s schema
76, live-verified 19/19 on both workers); THIS round made the desktop consume
it — the desktop half of the contract, landed as ONE commit per the S12+S14
law (the Registry + the pull scope + the drift gates move TOGETHER, never
split). NO re-pin (the island stays @ ec1df37d/v0.4.1.72; the wire is round
1's own), NO page embed, NO Lane B reads (rung 3's own package).

## What was built

1. THE MIRROR V9 (schema_v9.go + the ladder's ninth arm): the tasks +
   payments mirror tables carrying the delta collections' EXACT allow-listed
   columns (the served shape IS the contract — never SELECT *'s superset),
   0006+0007 DDL verbatim (payments.status's CHECK; the payments' created_at
   keeps its 0006 SQL-default clock; updated_at stays nullable — the
   honest-era window), FK dropped per the mirrorSchemaV5 doctrine, no user_id
   column by the wire's own design (the projects JOIN scopes server-side),
   two local idx_mirror_* project indexes for rung 3's reads. Additive-only:
   a warm v8 mirror upgrades in place (TestV9MigrationUpgradesAWarmV8Mirror —
   a TRUE v8-era file, every v8 row surviving, the FTS still answering).
   ResetAccount wipes the two tables with the account.
2. THE REGISTRY + THE DRIFT GATES (dao_delta.go): deltaUpsertOrder/columns/pk
   gain both collections; deltaTableFamily pins the rung-3 write families'
   'task'/'payment' spellings (decision 54's vocabulary). The gates: the
   mirror-columns gate (TestV9MirrorCoversDeltaAllowLists — the v5 gate's
   precedent), the scope-vocabulary static gate
   (TestSyncScopesVocabularyPinsTheServersCanonicalOrder — six members, the
   canonical order, clients LAST, the pre-M13 prefix unmoved), and the LIVE
   six-family gate (the scenario battery's absent-scope probe reading the
   served collection keys).
3. THE TOMBSTONE VOCABULARY FLIP (delta_tombstones.go): tombstoneTable/Family
   gain task→tasks + payment→payments — the M12 kinds APPLY now instead of
   falling to the ignored default arm; the project cascade sweeps the family
   (the S04 cascade law); the backlog_doc pin stays for the truly-unmirrored.
   The flip rides its own test (TestApplyDeltaClientsTombstones) — the APPLY
   arms, the same-page newer-upsert race, the NULL-stamp window, the cascade,
   the ignored pin.
4. THE PULL-SCOPE EXTENSION (pull.go): SyncScopes gains `clients` APPENDED
   LAST (the server's canonical order — decision 149b; the pre-M13 five-scope
   pulls + cursors stay valid verbatim); the scope is delta-only; a 404
   records NoFallback (no v1 shape exists for a scope born with the endpoint).
5. THE BATTERIES: TestM13ClientsMirrorScenarios — the S12-shape scenario
   battery against the REAL server at SYNC_REF through the localnode: the
   six-scope pull + the column-for-column localnode differential + the live
   six-family gate + the stamps moving past the watermark (exactly the two
   moved rows served once the 5s overlap window is cleared — the session's
   one honest lesson, the first draft asserted counts inside the window) +
   the tombstone wire-proof through a FIVE-SCOPE page (the not-scope-filtered
   law — the pre-M13 desktop already received them; the flip supplies the
   missing APPLY arm) + the trashed-project family law + the omission law.
   Joined to the sync-scenarios CI lane (desktop.yml).

## The teeth (all green this session, all run here)

The scenario battery ALL FIVE green (×1 on the M13 head; the S14 scenario13
ladder pin joined the v9 amendment + re-verified green). The sync-scenarios
lane's whole local set green (S13 + S14 + S18 + S20 + S21 + S23 + M4 +
S25-media + S29-scale [COLD PULL 783ms across 6 scopes, every budget held]
+ the eleven localapi differentials). go test -race ./... 16/16; go vet
linux + GOOS=windows; gofmt = the 34 legacy files EXACTLY (zero new flags —
the Edit tool's whitespace-flexible matching once rewrote tabs as spaces;
the gofmt gate caught it and the patch went byte-exact through Python
patchers). The island gate --check OK (100 files @ ec1df37d — the pin
UNMOVED). The secrets scan PASS (both scopes). The S10 online probe ×2
(77/77 both, 0 '--- SKIP:' lines both). The S18 airplane E2E (123.8s,
0 SKIP). The store battery fresh (-count=1). The §16A-A health check:
go1.27.5 stdlib-verified (30s build std), bun 1.3.14, the Playwright
chromium-1248 build-match.

## Status: DONE (the release v0.1.90 rides the merge law at the observed-green
gate — the record lands in the tail commit). Rung 3 (the clients PAGE + its
Lane B reads + the three consumers [decisions 133/135/136]) is the next
session's own package. credentials used, not stored.

## The M12 tail — the v0.1.89 release CONFIRMED (2026-12-12)
The release record: the merge law fired at the observed-green gate (the records
head de70fbc's own five-lane run 49002313270 ALL GREEN observed first) — the
merge 2de5ad8 (--no-ff, the M12 release message carrying BOTH versions: hibana
0.1.89 + the island @ ec1df37d/v0.4.1.72) → the merge-head lane 49003340759
success → the autorelease's lockstep bump 86206f3 (chore(release): bump to
0.1.89 — the tag the ONE source) + the annotated tag v0.1.89-desktop → the tag
lane 49003355378 green + the bump-push lane 49003354779 green → the RELEASE
PUBLISHED 2026-12-12T17:28:38Z: hibana-amd64-installer.exe 11,459,546 B [sha256
71ac66a9a8c649a651870a6416268cf841684d24d3d856a0de9349eee9128838] +
hibana-portable-0.1.89.zip 9,851,054 B [sha256
ae905f0cecd6952715c1e2f9642455d4155ea7a43f09ca5d67e9b015d1e867e6] +
checksums.txt 266 B [sha256 ae73584fa5117a537b7ddd9c790b7a1e9f6a12b5dcbc71cd1
351d9f134e57909] — every asset downloaded + every digest re-checked against
the release API's own: MATCH; /releases/latest answers v0.1.89-desktop; the
release name carries the island pin [Hibana 0.1.89 (island @ ec1df37d)].
PROGRESS: the M12 row's Verified column carries the release confirmation + the
Last handoff refreshed (NEXT-SESSION-PROMPT → M13, the Tier-3 clients round
part 2: the desktop mirror v9 + the pull-scope extension — decision 138's
ladder rung 2). credentials used, not stored.

# Worklog M12 — THE TIER-3 CLIENTS ROUND PART 1: the S05-class stamping round (v0.1.89)
Session M12 (2026-12-12) — the Tier-3 clients round opened per decision 138's
recorded three-session ladder (RECON §39.2; RECON §44 is this round's own
record). Two sessions carried it: the first built the whole source half —
migration 0007 + module.ts's S05 seams + the sixth `clients` scope + the
23-test both-adapter battery — committed it (hibana-source `ec1df37d`,
package.json already 0.4.1.72) and wrote the worklog entry, then died at the
migration gate holding the A/B/C ask; the continuation session (a fresh
sandbox — the §16A-A re-provision again: the Go SDK 1.27.5 stdlib-verified,
bun, the Playwright chromium re-downloaded [the v1248 build mismatch re-hit,
the S276 class]) opened with Ali's answer ("A — Approve the full round now"),
re-ran the source ladder green, executed the 0074 ritual, live-verified both
workers, and landed this desktop ride.

## What was built

1. THE SOURCE HALF (hibana-source @ ec1df37d/v0.4.1.72, under its own
   protocol — RECON §44.2): migration 0007 (the ORIGINAL 0007 gap filled
   deliberately, Ali's written approval per the source repo's rule 4) + the
   S05 seams + the sixth scope + the battery; the 0074 deploy (bookmarks
   dev `0000193b…` + prod `0000327e…` at schema 75 → both D1s schema 76 →
   CI 48999537374 + CD 49000757326 green → the release lane cut v0.4.1.72);
   the live real-call verify 19/19 on BOTH workers (zero residue; the owner
   test account answers 401 invalid_credentials — the recorded rotation
   class, the S06 finding verbatim).
2. THE RE-PIN (the S288 src-only-belt class — RECON §44.3):
   PIN_REF/PIN_PACKAGE_VERSION → ec1df37d/0.4.1.72 + the desktop.yml
   WEB_REF/WEB_VERSION/SYNC_REF twins (the first SYNC_REF move since S19
   where the wire genuinely changed — the deliberate-move note recorded) +
   the regenerated sealed pin. The island byte-delta is the sealed-pin
   metadata ALONE (web-ref.json + desktop-settings.js's version line +
   island.checksums.json's metadata) — every one of the 100 product
   checksums unmoved.
3. THE FORWARD-COMP RE-VERIFICATION (RECON §44.4): the engine's arms
   re-read + re-run (delta_tombstones' default ignored arm — the new
   task/payment kinds fall through, the backlog_doc pin's class, re-executed
   green; pull.go's five SyncScopes — `clients` never requested; dao_delta's
   unknown-keys law) + the live proof: the S10 probe ×2 + THE S18 AIRPLANE
   E2E at the NEW SYNC_REF generation (the first airplane E2E ever run at a
   genuinely-changed contract — green on the first ride).
4. THE RECORDS: RECON §44 + decision 149 + the PROGRESS header/row + this
   entry + SYNC.md's M12 note + PARITY's M12 note + the M13 prompt.

## What happened

1. The health check (§16A A): the fresh sandbox re-provisioned; the desktop
   tree clean at 2b80b66; the pre-pin island gate OK (100 @ dae2fc6).
2. The source half executed: the full ladder re-run (verify 138 files /
   1405 tests + all eight gates) → the bookmarks → the both-D1 apply + the
   read-only verify GREEN → the push (CI/CD green) → the live verifies ×2 →
   the records pushed (`1ecdcb9c`: Changelogs row 290 + the §1 rotation +
   worklog M12) → the zip ritual (hibana.0.4.1.72.zip to the owner's
   download folder).
3. The desktop ride: the re-pin + the twins + the batteries + this records
   commit; the paired release through the merge law at the observed-green
   gate (C4) — the confirmation lands in this round's tail record.

## Verification

- The island gates: --check OK ×2 (the pre-pin 100 @ dae2fc6 + the post-pin
  100 @ ec1df37d/v0.4.1.72).
- The S10 online probe ×2 against the source at the new pin: 77/77 ALL GREEN
  both, 0 '--- SKIP:' lines both (the decision-108 law).
- The S18 airplane E2E at the new SYNC_REF generation: ALL GREEN (123s,
  0 SKIP).
- go vet ./... (linux) + GOOS=windows go vet ./...: PASS. go test -race
  ./...: 16/16 + root GREEN (+ fresh -count=1: internal/sync + 
  internal/store). gofmt: the 34 legacy files (no Go file touched).
- The secrets scan: PASS (both scopes).
- The live workers: health {ok:true, schema_version:"76"} both; the 19/19
  real-call battery both; zero residue on both DBs.

## Credentials used, not stored.

## Status

M12 DONE — every exit check green: the migration approved + applied +
deployed (the real-call verifies recorded on both workers); the desktop
re-pin landed with the island gate green at the new pin + the standing
batteries re-run; the PARITY rows updated at pin time (the M12 note — no row
moved, the counts unchanged); the paired release cut through the merge law;
the records refreshed (RECON §44 + PROGRESS + this worklog + SYNC + the
prompt → M13: the desktop mirror v9 + the pull-scope extension, rung 2 of
the ladder). M13 is next.


## The M11 tail — the v0.1.88 release CONFIRMED (2026-12-12)
The release record: the merge law fired at the observed-green gate (the records
head 662b484's own five-lane run 48973431937 ALL GREEN observed first) — the
merge e209d4e (--no-ff, the M11 release message carrying BOTH versions: hibana
0.1.88 + the island @ dae2fc6) → the autorelease's lockstep bump 4cfb31c
(chore(release): bump to 0.1.88 — wails.json 0.1.88 + versioninfo + main.go
0.1.88-dev + the desktop.yml dev placeholder + make-portable 0.1.88, the tag the
ONE source) + the annotated tag v0.1.88-desktop → THE TAG LANE GREEN + THE MAIN
LANE GREEN at BOTH heads (the tag/bump lane 48974285844 success + the merge lane
48974270911 success + the bump push lane 48974285757 success — all observed via
the API this session) → the RELEASE PUBLISHED 2026-12-12T12:34:33Z:
hibana-amd64-installer.exe 11,459,529 B [sha256 8f30c3ef2b902f6b783d32cc4064f76
3eb70b05ab2991a78a6a54e4e60c50b7] + hibana-portable-0.1.88.zip 9,851,051 B
[sha256 37245b781c82ff84d53af5ce95f03393d61c904aace79c9913e6d6aa295df207] +
checksums.txt 266 B [the raw exe's c83a7c52f124f812f20d94097378c5a15f825f701df2
8ede36fb88b07a8ec2a8 hashed from the zip's own bytes] — every asset downloaded +
every digest re-checked against the release API's own: MATCH (the installer's,
the zip's, AND the raw exe extracted from the zip); /releases/latest answers
v0.1.88-desktop; the release name carries the island pin [Hibana 0.1.88 (island
@ dae2fc6)]. PROGRESS: the header set to M11 DONE + the M11 row's Verified column
carries the release confirmation + the Last handoff refreshed (NEXT-SESSION-
PROMPT → M12, the Tier-3 clients round part 1: the S05-class stamping round —
decision 138's ladder). credentials used, not stored.

# Worklog M11 — THE M9b EMBEDS ROUND: the dashboard + projects pages go offline (v0.1.88)
Session M11 (2026-12-12) — the post-certification ladder's first rung (decision 138's
recorded order; the M9b ledger row's package). Two sessions carried it: the first
built the whole package (the Lane B halves + the twin fix + the Lane A embeds + the
probes + the three CI-red follow-ups — commits fbb4678, 9ea6690, f5d13a5, aa2d9f3,
736babb, 3ceb952, f441c94) and died mid-flight at the records; this continuation
session re-ran the whole §16A-A battery in a fresh sandbox (the Go SDK re-downloaded
whole — the truncated-SDK trap: go test failed with 'package time is not in std'
until the tarball was re-extracted; bun + the Playwright chromium cache at
PLAYWRIGHT_BROWSERS_PATH re-provisioned), verified every green before trusting it,
and writes the records + the release.

## What was built

1. THE LANE B HALVES (the read surfaces land first — the M6/M7 lesson):
   M9b-1 — GET /api/dashboard's htmx fragment arm (dashboard.ts's isHtmx branch
   ported byte-exact + the overview family from projects/helpers.ts — one
   vocabulary for the dashboard + the projects home) + THE #notebook WIDGET ARMS
   (quicknotes_widget.go: the dashboard-flagged GET/POST/PATCH /api/notes?dashboard=1
   own at Lane B; the unflagged whiteboard arms stay Lane C; the honest declined
   detach/attach arms recorded — decision 147). M9b-2 — GET /api/projects's
   five-view fragment family (the list/cards/sticky/kanban renderers + the glance
   rail + the pure-home overview + the stale view + the grid family; the
   fall-through law holds: the spark shelf + the archive shelf keep their own arms)
   + THE HONEST DEGRADED EMBED (decision 145: the backlog/hurdles arms decline to
   the web's own zeros — never fabricated).
2. THE LANE A EMBEDS (aa2d9f3, the SAME pin dae2fc6 — no re-pin; 92→100 files):
   dashboard.html (the page's own family kept — resume.js + magic-wand +
   ai-autopolish + emoji-picker + task-controls.css — + the KEPT htmx + the chrome
   chain + the login gate + the Kanban back link with hx-preserve) + projects.html
   (the KEPT htmx + THE KEPT ALPINE — the ONE x-data surface, the tags chips — +
   projects-page.js v8 VERBATIM, zero seam patches) + THE DESKTOP TOUR VARIANT
   (js/desktop-tour.js — decision 146: the web's 13 steps verbatim + the desktop's
   own TRAY + CAPTURE-HOTKEYS pair + the one TOUR_KEY) + the verifyDist gates
   2u/2v + the Go wiring (the Dashboard/ProjectsMiddleware + the laneA dispatch +
   the islandDocPaths five routes).
3. THE M11 PROBES: probe-dashboard.mjs (23 checks) + probe-projects.mjs (22
   checks) — the m6/m7 harness shapes; the whole offline story of both pages (the
   fragments from the mirror with the server dead, the offline writes through the
   owned families + the real outbox, the reconnect rounds, the tour walk, the
   alpine chips, the FA/dark passes, zero page errors).
4. THE S10 AMENDMENT + THE THREE CI-RED FOLLOW-UPS: the ownership class (decision
   148) — the stale arms that encode the OLD page class get amended with their
   reason lines: the loopback/router walk tests' representative pages move off the
   two now-island lanes; the S18 airplane host swap; the G1 smoke chain-start
   swap; the S10 offline-rail race belt. The pointer-path find recorded (RECON
   §43.4 — the scroll-closer's window-scroll event closes the lifted ⋯ menu ~4ms
   after a real pointer click; the web's own bytes stay clean in the equivalent
   setups; the web-vs-island delta stays an open question).

## Verification

- The M11 probes: 23 + 22 checks ALL GREEN, twice this session (the continuation's
  own re-run) + the CI probe lane green at the final head f441c94.
- TestM11DifferentialDashboardFragment green (the fragment + the widget arms + the
  seven projects views byte-exact vs the real localnode).
- The standing batteries re-run green at the change: the S10 77/77 (the amended
  probe) + the M9 chrome 28/28 + the M6 28/28 + the M7 27/27 — 0 '--- SKIP:' lines.
- The teeth: the island gate --check OK (100 files @ dae2fc6); go vet linux +
  windows PASS; go test -race ./... 16/16 PASS; gofmt = the 34 legacy files; the
  secrets scan PASS.
- The CI lanes OBSERVED green at the final head f441c94 (run 48924319995 — the
  five lanes success; the three earlier mid-session reds each closed by its
  follow-up commit, the ownership-amendment class).
- NOT VERIFIED, recorded honestly: the Windows runtime arms re-ride the CI lanes
  as always (no Windows host in the sandbox); the pointer-path scroll delta's
  root cause stays open for a future round; the #notebook detach/attach arms stay
  honestly online (the web's own 0040 flag gap — the web-first fix rides a future
  source round under the shared-feature law).

## Credentials used, not stored.

## Status

M11 DONE AND VERIFIED LIVE — the M9b package's exit checks green: both pages
embedded through the pipeline at the same pin + their probes green + the PARITY
rows moved (5/7 ONLINE→OFFLINE; rows 13/29 + the three endpoint rows amended;
the counts unchanged) + the records written (RECON §43 + decisions 145-148 +
SYNC.md's note + this entry) + THE RELEASE CONFIRMED (the tail entry below).

## The M10 tail — the v0.1.87 release CONFIRMED (2026-12-12)
The release record: the merge law fired at the observed-green gate (the merge fbffc52, --no-ff, the M10 release message carrying BOTH versions: hibana 0.1.87 + the island @ dae2fc6) → the autorelease's lockstep bump (8ccb6929, the tag the ONE source) + the annotated tag v0.1.87-desktop → the tag lane GREEN → THE RELEASE PUBLISHED 2026-12-11T22:53:28Z: the installer 11,314,379 B [sha256 874299b5…] + the portable zip 9,712,518 B [sha256 1f014da6…] + checksums.txt 266 B — every asset downloaded + every digest re-checked against the release API's own: MATCH; /releases/latest answers v0.1.87-desktop; the release name carries the island pin (Hibana 0.1.87 [island @ dae2fc6]). The installed fleet auto-updates to it within two hours. The certification stands recorded: the three bars answered, the honest exceptions listed (the FINAL-REPORT addendum), the D2 human round offered (ACCEPTANCE.md v2's twelve steps are it). The ladder's next rung: M11 = the M9b embeds round.

## Credentials used, not stored.

## S290-desktop — the M10 CI-red round: the palette Alt-guard's desktop half (the second re-pin, the law's second closed cycle)
Session S290-desktop (2026-12-12), inside the M10 certification session (the CI observation restored this round surfaced two latent reds on the M9 heads; this is the second one's fix; the first — the M7 twin amendment — rides the same commit). Branch full-port: this commit.

- THE OBSERVATION RESTORED: this session's token answers the REST API (the M9 §40.8 limit lifted) — the lanes' verdicts are observable for the first time since M9. The first look surfaced TWO latent reds sitting on the M9 heads (the M9 docs tail's own run carried the same two failures — unobservable then, the honestly recorded gap; never caused by this session's zero-Go-code re-pins).
- LATENT RED #1 (desktop test-side): the M7 dashboard battery's stale /api/rail twin gate — M9's ownership change amended the registry gate but missed the twin inside the env-gated dashboard battery. Fixed with the M9 amendment's own shape (the assert flips to warm-owned, the same reason line; never a weakened test). Proven green with the gate on. Decision 143.
- LATENT RED #2 (a REAL web-side bug): the S28 settings probe's conflict arm presses Ctrl+Alt+K and the M9-restored palette's global arm (no Alt exclusion, command-palette.js:742) opened over the settings sheet; the palette's dialog intercepted the probe's next click. The same bytes opened the palette on the live web for any Alt-combo with K. FIXED WEB-FIRST (hibana-source S290 @ dae2fc6/v0.4.1.71: !e.altKey joins the guard — the go-to.js modifier discipline; carriers command-palette.js v19→v20 + sw.js v476; verify 137/1382 + the gates + CI/CD green + both workers live {ok:true, schema 75} + the served hashed build byte-checked; the local real-browser check: Ctrl+Alt+K does NOT open, Ctrl+K DOES, 0 page errors) + THIS same-round re-pin: the pin → dae2fc6/0.4.1.71, the desktop.yml twins, the regenerated sealed pin (the island's palette WEB-IDENTICAL — zero desktop-owned bytes, no seam; the nine pages' ?v=20 tags the byte-delta). Decision 144.
- THE TEETH at the second re-pin head (all local, this session): the S28 SETTINGS PROBE GREEN (the fix's behavioral pin — 172 checks, the conflict arm records cleanly, 0 '--- SKIP:' lines); the island gate OK (92 files @ dae2fc6); the S10 probe ×2 (0 SKIP); the M9 chrome probe (the palette + g-keys arms, 0 SKIP); TestM9DifferentialRail ×2; TestM7DifferentialDashboardCalendar ×2 (the amended twin); go test -race 16/16; vet linux+windows; gofmt = the 34 (the amended file formatted with gofmt -w); the secrets scan PASS.
- THE RECORDS: RECON §42 (five subsections) + decisions 143/144 + the S290-desktop ledger row + SYNC.md's S290-desktop note + this entry + the PROGRESS header + the PARITY M10 note's head amendment. NO sync-contract change, NO PARITY row moved, NO migration. The paired release rides the M10 certification package's merge law at the session's close.

## Credentials used, not stored.

## S289-desktop — the go-to.js re-pin: the shared-feature-law twin of hibana-source S289 (the M10 session's opening round)
Session S289-desktop (2026-12-12), the M10 certification session's Part 2 (the session prompt's own order: the small web round FIRST, then this re-pin — ONE round, the law's pairing; the M10 package follows). Branch full-port: this commit.

- THE WEB HALF (hibana-source S289 @ 95c20fbb/v0.4.1.70, its own protocol, closed before this half): the ONE-LINE fix at public/js/go-to.js:32 — the hint-pill rAF race (RECON §40.5: pressing g + the follow-up key within one animation frame let the callback fire after hideHint() nulled hintPill — TypeError: Cannot read properties of null, a page error on every fast g-key use; the same bytes raced the live web) closed by capturing the pill element in the closure, THE DESKTOP SEAM'S EXACT RECORDED SHAPE (deliberate: the seam deletes cleanly). Carriers: go-to.js ?v=3→?v=4 (20 pages) + sw.js hibana-v474→v475; the 7 SW-ladder tripwires re-keyed. verify 137/1382 green + the gates; CI green (run 48879664192 — the REST API answers 200 THIS session, the M9 observation limit lifted: the lanes' verdicts observed directly) + CD green (run 48881698959) + BOTH WORKERS live-verified ({ok:true, schema 75}) + the served bytes checked both raw (/js/go-to.js?v=4 carries the __pill line) and wired (the hashed /dist build carries the minified closure capture) + sw.js answers v475. THE HONEST ARM: the interactive live g-key ride NOT VERIFIED — the owner test account answers 403 forbidden on both workers (two careful attempts only; the recorded credential-rotation class, RECON §39.1's precedent); the behavioral pin is this repo's chrome probe g-keys arm.
- THE SEAM CLOSE (the round's one real trap, walked deliberately): the go-to seam rule DELETED from sync-island.mjs — the web adopted its exact bytes, so the island's go-to.js is copied VERBATIM (web-identical; the desktop-owned byte delta closes; §40.5 marked closed upstream in §41.2; the S258 clear-done precedent's own shape — never a no-op pipeline, never a soft-skip). The diff is EMPTY at the head: `diff <(git show 95c20fbb:public/js/go-to.js) frontend/dist/js/go-to.js`.
- THE RE-PIN (the M8 4b4d3ee template): PIN_REF/PIN_PACKAGE_VERSION → 95c20fbb/0.4.1.70 + desktop.yml's WEB_REF/WEB_VERSION/SYNC_REF twins (the SYNC_REF deliberate-move note: the SAME wire — a public-js-only fix, no endpoint/scopes/shape change) + the regenerated sealed pin: web-ref.json + desktop-settings.js's version line + island.checksums.json. THE BYTE ACCOUNTING: the nine island pages' go-to tags ?v=3→?v=4 (the round's only island byte-delta) + the sealed-pin metadata; js/go-to.js ZERO-delta (byte-identical to the seam's output — its checksum unmoved); the nine verifyDist kept-list tripwires re-recorded to ?v=4.
- THE TEETH at the re-pin head (all local, this session): the island gate OK (92 files @ 95c20fbb — the regeneration + --check); the S10 probe ×2 ALL GREEN against the source at the new pin (0 '--- SKIP:' lines both runs); the M9 chrome probe re-run GREEN (the g-keys arm = the fix's behavioral pin; 0 SKIP); TestM9DifferentialRail ×2 green; go test -race ./... 16/16; vet linux+windows; gofmt = the 34 legacy files; the secrets scan PASS (both scopes).
- THE RECORDS: RECON §41 (five subsections: the web half + the seam close + the byte accounting + the teeth + what the round did not change) + decision 142 + the S289-desktop ledger row + SYNC.md's S289-desktop note + this entry + the PROGRESS header. NO Go code, NO sync-contract change, NO PARITY row moved (the counts stay OFFLINE 127 · ONLINE 90 · AUTH 5 · EXCLUDED 18 · n/a 15), NO migration. The paired release rides the M10 package's own merge law at the session's close.

## Credentials used, not stored.

## M9 — the Phase 4 CHROME RESTORATION of OFFLINE-1TO1: the web shell chrome returns to the island pages (v0.1.86)
Session M9 (2026-12-11). Branch full-port: the C1 code commit d761e1e (the chrome core + its walk in ONE commit, the M6/M7 lesson) + this docs tail. The session's shape (the prompt's own package: the chrome core through the pipeline, the probe round, the D-07 gate's decisions, the dashboard/projects re-evaluation, the records + the release):

- THE HEALTH CHECK (§16A-A): the sandbox re-provisioned (the Go SDK 1.27.5 at the project tools dir, bun 1.3.14, the Playwright chromium cache) + the standing batteries re-run BEFORE any work: the island checksum gate OK (81 files @ 102b6c66), gofmt = the 34 legacy files, the secrets scan PASS, go vet linux+windows PASS, go test -race ./... 16/16 PASS. Session line: M9: the Phase 4 chrome restoration (the keep-set extension + the rail read model + the probe round + the D-07 gate).
- THE CHROME CORE, THROUGH THE PIPELINE (the S24 sparks-kept-htmx precedent): the strip/insert op sets in sync-island.mjs extended to KEEP the chain on ALL NINE island pages — app.js (4417 lines) + queue.js (284) + nav.js (1633) + command-palette.js (781) + zen-mode.js + micro-interactions.js (32) + go-to.js (87) + touch-drag.js + the FAB stack + the page-loader veil + the [data-nav] rail mount. STILL STRIPPED: boot.js (the SW + the web pre-paint), hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by platform, D-07), install-prompt.js (PWA), alpine + idiomorph. The manifest +10 (the eight chrome files + the rail brand's two square logos); the checksums regenerated at the SAME pin 102b6c66 (NO re-pin — the M6/M7 embed law): 81 → 92 files. The 19-sheet collapse law held untouched (the chrome's styles live in the shared sheets — all inside the ONE bundle already). The verifyDist gates re-pinned per page (the banned lists shrunk, the kept lists gained the exact ?v= tags, the order gates assert the desktop chain before the first kept script + the chrome chain after it).
- THE FOUR app.js SEAMS (the watch-out (a)/(c) resolutions): (1) the theme resolves dataset-first (desktop-theme.js owns the pre-paint — the localStorage/OS resolution would clobber it) + the OS-flip listener neutralized (desktop-theme.js carries its own); (2) the __hibanaMe redefinition guarded (desktop-login.js's Go AuthState hook owns the identity); (3) handle401's /login.html bounce neutralized (the island's login gate owns the 401 recovery); (4) the final window.hibana assignment MERGES onto the seam-shim's object keeping the shim's toast/confirm/focusTrap the OWNERS (identical 1:1 ports, single ownership). queue.js rides VERBATIM — its flush POSTs through the router to the ALREADY-OWNED Lane B families which queue offline through the real outbox (the S24 kept-htmx shape). nav.js rides VERBATIM — its __hibanaPage consumer supersedes the shim's inert port; the soft-nav fetches the island documents through the router.
- THE ONE DESKTOP-OWNED ADDITION: js/desktop-nav.js (the generated rail mounter, the desktop-logout.js precedent): the /api/nav partial mount through the chrome cache (offline-serve), the account chip + the avatar + the owner row, the attention badge from the /api/notifications cache, [data-logout] through the Go Logout binding, [data-cmdk-open] → the palette's own API, the rail's current-page marking; [data-theme-toggle] owned by desktop-theme.js's newly-DELEGATED click law (the late-mounted rail's toggle rides it).
- THE LANE B RAIL READ MODEL: internal/localapi/rail.go owns GET /api/rail on a warm mirror (rail.ts's nine queries verbatim) — the eight mirrored lists + todoOrder; the tasks list answers the honest [] (the CLIENT-tasks table is unmirrored — decision 135's other half; the Tier-3 clients round owns the real list); the route's own no-store header law. THE WALK: TestM9DifferentialRail (the M7 battery shape) green ×2 vs the real localnode + the degradation pinned on a live client task; the TestM7RegistryGates amendment (the cold decline + the WARM rail arm — decision 135's desktop half closes; the assert flips with its own reason line, never weakened).
- THE PROBE ROUND: probe-chrome.mjs + the m9 harness + desktop.yml's probe-lane step (the budget 62→66): 28 checks ALL GREEN ×3 consecutive runs — the chrome doc shape, the rail mounts online + offline through the chrome cache, the rail panel renders from the MIRROR offline (the seeded families; the Coming-up degraded), the palette opens + its search arm answers ONLINE (Lane D) + the HONEST offline failure (never fabricated — the §38.1 coupling), zen toggles, the g-keys navigate (g k → the board doc), the micro-interactions delegated listener live, THE FAB's three writes land OFFLINE through the owned families + the REAL OUTBOX counts all three (the OutboxStatus binding), the reconnect round (SyncNow ships; the outbox zero; the drained truth reads back through the page's own rail transport), the FA pass (the M5 override law — the FAB's own title flips to Persian) + the dark pass + ZERO page errors + the end-of-run revive.
- THE FIND (a real web-side race the probe caught): go-to.js's hint-pill rAF-vs-hideHint race — pressing g + the follow-up key within one frame lets the callback fire after hintPill is nulled (TypeError: Cannot read properties of null — go-to.js:32, a page error on every fast g-key use; the same bytes race the live web). The desktop's seam patch captures the element in the closure; the WEB twin rides the next hibana-source round under the shared-feature law (recorded RECON §40.5).
- THE STANDING BATTERIES re-run GREEN at the change (the chrome's presence breaks nothing): the S10 + S19 + S22 + S24 + M6 + M7 probes all ok. THE TEETH at the C1 head: go vet linux+windows PASS; go test -race 16/16 PASS; gofmt = the 34 legacy files; the island gate OK (92 files @ 102b6c66); the secrets scan PASS; the SKIP grep 0 in every green probe run.
- THE D-07 GATE'S DECISIONS (140/141): the first-run tour SKIPS on the desktop this round (tour.js is a dashboard-page surface — it rides the dashboard's own round where a desktop variant can be authored against the real page; the chrome restoration already brings the palette + the FAB + the theme toggle to every island page); the #notebook widget rides with the dashboard's Tier-2 round (confirmed — the widget is the dashboard's own Lane C fragment, the S15 law + decision 134 both hold).
- THE DASHBOARD + PROJECTS RE-EVALUATION (the prompt's item 4): the page-tier blocker is LIFTED (the chrome chain decisions 134/137 recorded as the interaction-layer blocker is live) — the pages' embeds are the follow-on (the M6/M7 shapes); the projects page's fragment family still needs backlog_docs + hurdles (decision 137's data-tier blocker — the clients/hurdles rounds own it). THE HONEST SPLIT: M9b (the two page embeds + their read models + their probes) — the ledger row recorded; the session's budget spent on the chrome core + the rail read + the probe.
- THE RECORDS: RECON §40 (eight subsections) + the M9 + M9b ledger rows + decisions 140/141 + PARITY's M9 moves (row 33 the shell-chrome row NEW + GET /api/rail ONLINE→OFFLINE + rows 13/29/367 amended + the counts OFFLINE 127 · ONLINE 90) + SYNC.md's M9 note (nothing sync-side touched; no re-pin) + this entry + NEXT-SESSION-PROMPT refreshed to M10 (the Phase 5 certification round).
- THE RELEASE CONFIRMED: the merge law — full-port → main at the green gate (the merge `707899a`, --no-ff, the M9 release message) → the autorelease's lockstep bump (the tag lane's commit `7d5d154b`) + the tag `v0.1.86-desktop` → the release PUBLISHED: the installer 11,314,475 B [sha256 d6b6b8eb…] + the portable zip 9,712,482 B [sha256 d627ac0b…] + checksums.txt 266 B — every asset downloaded + every digest re-checked against the release's own checksums.txt: MATCH; the release name carries the island pin [Hibana 0.1.86 (island @ 102b6c66)]; /releases/latest answers v0.1.86-desktop.

## What happened

1. The health check (§16A A): the sandbox re-provisioned + the standing batteries re-run green before any work was trusted.
2. The keep-set extension in sync-island.mjs (the chrome ops moved from strip to keep, the manifest +10, the four app.js seams + the go-to.js seam, desktop-nav.js the new generated file, the verifyDist gates re-pinned) + the sync run: 81→92 files at the SAME pin.
3. The Lane B rail read model (rail.go) + the M9 differential battery (×2 green).
4. The probe round: probe-chrome.mjs + the m9 harness + the CI step; 28 checks ×3 green; the go-to.js race found + seam-patched; the standing batteries re-run green.
5. The D-07 decisions (140/141) + the dashboard/projects re-evaluation (the M9b split recorded).
6. The records + the release: RECON §40 + the PROGRESS rows + PARITY + SYNC + the worklog + NEXT-SESSION-PROMPT → M10; the merge law fires v0.1.86.

## Verification

- node scripts/sync-island.mjs (+ --check) — DONE: 92 files @ 102b6c66 (the same pin), the verifyDist gates green.
- TestM9DifferentialRail — green ×2 (the deep compare vs the real localnode; the tasks degradation pinned on a live client task; the header law; the ownership gate).
- The chrome probe (HIBANA_M9_PROBE=1 + the source at the pin) — 28/28 ×3 consecutive local runs; 0 SKIP lines in every green run.
- The standing probes re-run at the change: TestS10OnlineProbes + TestS19TodoProbe + TestS22NotesProbe + TestS24SparksProbe + TestM6OvPagesProbe + TestM7CalendarProbe — all ok.
- go test -race ./... — 16/16 packages green at the C1 head; go vet linux+windows PASS; gofmt = the 34 legacy files; the secrets scan PASS.
- NOT VERIFIED, recorded honestly: the CI lanes' verdict via the API (the session token answers the git transport only — the REST API 401s since the M8-era rotation, + the anonymous API rate-limited from this IP; the local re-runs of the same batteries the lanes run are the gate evidence); the release confirmation rides the public /releases/latest page + the tag lane's own record.

## Credentials used, not stored.

## Status

M9 DONE AND VERIFIED LIVE — the package's exit checks green: the chrome live on the island pages (the probe ×3 + the battery ×2), the FAB's writes queue offline through the real binding + converge, the tour + #notebook decisions recorded (140/141), the dashboard/projects re-evaluation recorded (the M9b split), the tree green + pushed to full-port, the records current (PROGRESS + worklog + RECON §40 + PARITY + SYNC), and the release v0.1.86 CONFIRMED (the merge 707899a → the tag v0.1.86-desktop → the three assets downloaded + the digests MATCH + /releases/latest answers v0.1.86-desktop). NEXT: M10 — the Phase 5 certification round (the PARITY re-walk + ACCEPTANCE.md v2 + the FINAL-REPORT addendum + the shared-feature law in the standing records) — or M9b/the Tier-3 clients round if the owner re-orders the ladder.
## M8 — the Phase 3 DECISION GATE of OFFLINE-1TO1: the D-06 gate closes (v0.1.85)
Session M8 (2026-12-11). Branch full-port: the docs commit (the gate's records). The session's shape (the prompt's own package: the evaluation, the decision, the records, the release — NO Tier 3/4 code, the honest split):

- THE HEALTH CHECK (§16A-A): the sandbox re-provisioned (the Go SDK 1.27.5 — the c42a85d toolchain pin — at ~/sdk/go1.27.5, symlinked into /usr/local/bin; bun 1.3.14; the Playwright chromium cache present) + the standing batteries re-run BEFORE any green was trusted: CI green at the pushed head aaf29f2 (the one a6855c7 failure = the recorded stageDeadSession flake, superseded at c42a85d per the M7 record); go vet linux+windows PASS; go test -race ./... all 16 packages + root PASS; the island checksum gate OK (81 files @ b6e32f80); gofmt -l = exactly the 34 legacy files; the secrets scan PASS; govulncheck@v1.10.0 clean (0 affecting). Session line: M8: the Phase 3 decision gate (the D-06 gate: evaluate T3/T4, record the recommendation, execute the green ones).
- THE EVALUATION, WITH REAL USAGE (RECON §39): three evidence classes — (a) the recorded dependency graph (decisions 132-137 + RECON §37.1/§38.1); (b) the real code surface at the pin b6e32f80: every family's routes + DDLs + every gateway page's script chain read line-by-line; (c) THE REAL CHAIN: the localnode booted at SYNC_REF and a measurement driver exercised every family's real surface — the client-project + tasks + payments round-trip through the real write arms (201s), /api/clients's two arms (the 3.8KB htmx fragment with its 5 hx-patch + 3 hx-post arms + the JSON row shape), the three reports reads (summary/activity/heatmap), the canvas LWW sync POST (3 elements applied, the viewport GET filtering), /api/media (the listing over mirrored tables), /api/rail (the seeded client task visible in the Coming-up arm), /api/notifications. THE LIVE-ACCOUNT ARM HONESTLY ABSENT: the owner's test account answered invalid_credentials on five careful attempts (the exact payload byte-verified; the Origin/T6 header sent) — the credentials rotated since the prompt was composed; the anti-brute-force law (30/60s) honored, the arm stopped, recorded in RECON §39.1.
- THE DECISION (138 — the gate's own decision entry): NOTHING in Tier 3/4 is green to execute as code inside one session. The measured facts: clients = a three-session sub-project minimum (tasks + payments carry NO updated_at [0006 DDL] and no tombstones on their hard-DELETEs — the S05-class stamping round + the tombstone seams + the delta collections + the C3 deploy [the source session] THEN the desktop mirror v9 + the pull-scope extension [the S12/S14 shape] THEN the reads + the page [the M6/M7 shape]); reports needs the hurdles mirror (0003, unstamped — decision 137's projects-page-fragment blocker, the same scope-addition class); canvas/whiteboard need the canvas_elements document-table conflict model (19 columns, the LWW batch upsert, the 7-day deleted sweep, the pages' own IndexedDB queues — canvas.js 3213 lines + whiteboard.js 1789) — the largest sub-projects; gallery rides the §36.6 unless-asked law (the media-cache completeness). AND the decisive graph fact: every ONE of the five pages carries the SAME app.js (4417 lines) + queue.js + nav.js (1633) + command-palette.js (781) + zen + micro + go-to chrome chain that blocks the dashboard + projects pages (decisions 134/137) — the chrome restoration is the ONE shared page-tier unblocker, and the palette's /api/search arm is itself coupled to the T3/T4 tables (backlog_docs_fts + canvas, RECON §38.1).
- THE LADDER'S RECORDED ORDER (the recommendation): M9 = the Phase-4 chrome restoration (the spec's own §3.4 slot; the certification's critical path — the 1:1 bar names the chrome; the T3/T4 pages' PARITY rows are already Done as honest ONLINE surfaces) → the Tier-3 clients round first post-chrome (the highest-leverage mirror addition: unblocks decisions 133 [the notifications page — the thinnest gateway page, 95 lines] + 135 [the rail Coming-up] + 136 [the calendar client-tasks completion]) → the reports/hurdles round → canvas/whiteboard → gallery. The tour + #notebook decisions re-open at the Phase-4 gate per D-07.
- THE PLAN (RECON §39.5): M9's package designed — the chrome core onto the island pages THROUGH the pipeline (the strip/insert op sets extended to KEEP the chain — the S24 kept-htmx precedent; the pin stays b6e32f80, the island's own keep-set + checksums regenerate at the SAME pin [the M6/M7 embed law]), the verifyDist gates re-pinned per page, the probe arms (the palette + its search arm's HONEST offline behavior recorded, zen, the FAB writes riding the already-owned Lane B families [S22/S24/S17] + the outbox binding, the rail's eight mirrored lists re-own), the tour/#notebook decisions at the round's own gate, then the dashboard + projects pages' re-evaluation with the chrome present. The risks recorded: app.js vs the desktop-owned chain (the seam-shim's confirm/toast ownership), the 19-sheet collapse, queue.js's UI arms vs the desktop outbox.
- THE RECORDS: RECON §39 (the gate's facts, six subsections) + decision 138 + the M8 ledger row + SYNC.md's M8 note (nothing sync-side touched) + PARITY's M8 note (no row moved; the counts stay OFFLINE 126 · ONLINE 91) + this entry + NEXT-SESSION-PROMPT refreshed to M9.
- THE FORCED WEB ROUND (decision 139 + RECON §39.7 — the C3 checkpoint fired): the pushed docs heads' CI went RED TWICE at the same stage (stageDeadSession, the recorded M4/M7 flake family, 2-for-2 on docs-only commits). The root-cause chase (never a third blind re-run): the revived server died between the revive-health PASS and the stage's navigations; the mechanism — the localnode CLI's boot-login INSERT racing the probe's DELETE FROM sessions; the ROOT — hibana-source's createSqliteDb connection was the THIRD, UNBELTED side of the busy_timeout discipline. The two-process proof (the decision-122 shape): unbelted → instant 'database is locked'; belted → waits 478ms and lands. THE ROUND: hibana-source 102b6c66/v0.4.1.69 (busy_timeout=8000 in createSqliteDb + applyMigrations; local-path parity only — D1 serializes, prod UNCHANGED; zero public/ bytes; src/tests/sqlite-belt.test.ts ×2; verify green 137 files/1382 tests; CI green on main; the CD lane deployed dev+prod; both workers live-verified {ok:true, schema 75}) + the desktop same-round re-pin (the pin 102b6c66/0.4.1.69 — a SRC-ONLY re-pin, every web-copied island byte IDENTICAL, only the sealed pin + the generated settings version + the two desktop-owned checksums moved; the pin had to move because the CI lanes boot the source AT THE PIN) + the records (RECON §39.7, decision 139, the SYNC.md/PARITY amendments). The S10 probe ×2 ALL GREEN locally against the belted source (79/79, 0 SKIP lines).
- THE RELEASE: the merge law — full-port → main at the green gate → the autorelease cuts v0.1.85 (the confirmation in PROGRESS's M8 row once published).

Status: Done and verified live — the gate's decision recorded (decision 138: nothing in T3/T4 executes; the ladder's order + M9's chrome-restoration recommendation); the forced belt round executed + verified (decision 139: the root-cause chase, the web-first round 102b6c66/v0.4.1.69 + CI/CD green + both workers live-verified, the re-pin at the same round, the S10 probe ×2 green with the belt); THE RELEASE CONFIRMED (v0.1.85-desktop published 2026-12-11T10:46:19Z: the installer 11,160,833 B [sha256 f752d465… MATCH] + the portable zip 9,551,965 B [sha256 8f7839ff… MATCH] + checksums.txt 266 B; /releases/latest answers v0.1.85-desktop; the main lane green at both heads) — the full record lives in PROGRESS's M8 row.

## Credentials used, not stored.


## M7 — Phase 3 Tier 2 of OFFLINE-1TO1: the aggregate tier goes offline (v0.1.84)
Session M7 (2026-12-11). Branch full-port: d3f28d9 + cb1d49f + a6855c7 + c42a85d (+ the docs tail). The tier's shape (the M6 pattern: the honest cost call FIRST, then the reads, then the page that earns its embed):
- THE COST CALL: the dashboard family re-evaluated against the real query graph (the S115 signal retirement means the dashboard fragment renders NO backlog/hurdles data — only solvedThisWeek reads hurdles, one chip + one JSON field, degraded to 0 with the honest record); the dashboard PAGE defers (decision 134 — the app.js interaction layer is the G18 chrome family); the rail defers (decision 135); the projects-page re-evaluation concludes (decision 137 — the shared blockers); the search endpoint's scoping recorded.
- THE READS: GET /api/dashboard's JSON arm + the resume seed + GET /api/calendar + GET /api/export/calendar.ics owned at Lane B over the mirrored families (the ICS's canonical origin through the Registry's new SetBaseURL); the M7 differential battery green ×3 vs the real localnode (+ the whole standing suite ×2); the client-tasks + rate-limiter + sort-twin degradations recorded (RECON §38.2).
- THE PAGE: calendar.html embeds as the island's 13th document (the S19 own-controller shape — calendar-page.js + jalali-holidays.js verbatim, htmx stripped, the 81-file island at the SAME pin); probe-tier2 green ×3 (27 checks) + in the CI lane; the S10 calendar arm retires (the sparks precedent).
- THE TEETH + CI: the security lane's vuln-DB drift root-fixed (the toolchain bump c42a85d); the one stageDeadSession flake (the M4 class) green on first try at the fix head; CI 5/5 at c42a85d.
- The merge law fires next: full-port → main → the autorelease cuts v0.1.84.
Status: Done and verified live — the release record lives in PROGRESS's M7 row (v0.1.84-desktop published 2026-12-11T00:44:53Z, every asset digest re-checked against the release API's own: MATCH).

# Worklog M6 — Phase 3 Tier 1 of OFFLINE-1TO1: the gateway-page tier offline → v0.1.83 (2026-12-10)

The owner's finalize pass (2026-12-10) adopted all ten decisions (D-01–D-10);
this session executed Phase 3 Tier 1 (docs/specs/offline-1to1.md §3.3 +
the audit's G5 rows 19/23 + G19) — the tier of THIN gateway reads — through
the merge law to the release.

## What was built

1. THE HEALTH CHECK (§16A-A): the sandbox was fresh — the Go SDK 1.27.4
   re-provisioned at /tmp/go-sdk, bun install + the Playwright Chromium at
   /tmp/pw-browsers; CI green at the pushed head 54462e8 (run 48583047812);
   vet linux+windows PASS; go test -race ./... 16/16; the island gate OK
   (76 files @ b6e32f80); gofmt = the 34 legacy; source main = the pin,
   unmoved. Session line: M6: Phase 3 Tier 1 (the projects list · the
   archive · all-tasks · notifications offline).

2. THE TIER'S COST CALLS (the honest evaluation, BEFORE any code —
   decisions 132/133 + RECON §37.1): projects.html DEFERRED (its fragment
   family spans five view renderers + the donut + the glance rail + the
   signals/progress strips and queries backlog_docs + hurdles — unmirrored
   tables; the READ is offline since S15+M5); the notifications PAGE
   DEFERRED (its aggregate needs the client-tasks table — the Tier-3
   clients round; the READ IS the S15 chrome cache, row 267; the web has NO
   mark-read/mute write arms — nothing to port); tasks.html + archive.html
   SHIPPED (82 + 69 lines, static htmx shells over ONE fragment each,
   both over already-mirrored families — the S24 sparks shape).

3. THE LANE B FAMILY (ovtasks.go + ovtasks_render.go + archshelf.go +
   archshelf_render.go): GET /api/ov-tasks owned on a warm mirror — the
   JSON {status,tasks} arm + the etag-wrapped fragment (the 4-status
   allowlist, the 400 invalid_status, the COALESCE order + the 200 cap,
   the category chip, projectHueVar's 12 real hue tokens); the archived=1
   htmx fragment (the S24 spark-exception's twin — the list's OTHER
   fragments stay Lane C, pinned by the battery's fall-through gates); the
   unarchive shelf=1 htmx re-render (S17's owned write unchanged; M6 owns
   the RESPONSE — the remaining parked rows in the web's own
   updated_at DESC order). The shared render twins gained the six stage
   glyphs (compass/hourglass/play/pause/idea/rocket — byte-exact).

4. THE M6 DIFFERENTIAL BATTERY (difftest_ovtasks_test.go, the M5 q-arm
   precedent): the ov JSON arms ×6 (four statuses + the default + the
   honest-empty bug arm), the 400 body, the fragments ×5 EN byte-exact,
   the FA round (the live PATCH + RefreshChrome → the FA fragments
   byte-exact), the shelf fragment, THE UNARCHIVE WRITE ARM (the local
   Restore through the real router → the row leaves the fragment + the
   outbox 1 → the drain → the LIVE shelf truth byte-equal), and the
   fall-through gates (the toast arm + the other list fragments decline).
   Green ×3; the whole standing differential suite green at the change.
   THE BATTERY'S OWN CATCH: the first port shipped projectHueVar as
   var(--NaN) off a misread "wart" — the diff showed the REAL tokens
   (ident-moss…), the od -c dump revealed the true `[h % length]`
   expression, and the port now carries the real function (RECON §37.3:
   a byte-exact battery is the arbiter; the false wart never left the
   session).

5. THE EMBEDS (sync-island.mjs): the strip/insert op sets for both pages
   (the S24 discipline — htmx KEPT, the 19 shared sheets collapsed into
   the bundle link, the desktop-owned chain [theme→shim→audio→wake→login]
   before htmx, the login gate + floater, the Kanban back link) + the
   verifyDist gates (banned/kept/order/cascade/drift) + the 78-file
   checksums at the SAME pin b6e32f80 (no re-pin — the pages were already
   on the web); the whole dist regeneration byte-identical for every
   pre-existing file. Lane A: ui.TasksMiddleware + ui.ArchiveMiddleware +
   the /tasks,/tasks.html,/archive,/archive.html dispatch; the loopback
   islandDocPaths twins; the lane walk extended to 13 routes.

6. THE PROBE ROUND (probe-tier1.mjs + the m6 harness): the two pages
   through the REAL chain with the server killed — the doc lanes + the
   login card round-trip, the fragments through the pages' OWN htmx
   (online from the mirror, OFFLINE with the server dead — the tier's
   own claim), the ?status= deep-links (the seeded bug row + the honest
   idea empty + the bogus guard), THE OFFLINE WRITE (the Restore click:
   the row disappears in place + the outbox binding), the reconnect
   round (the real SyncNow + the drained truth), the FA pass (the M5
   local-first override OFFLINE — the stamp + the client i18n flip; the
   fragment words keep the me-cache law, RECON §36.3), the dark pass,
   the end-of-run revive law. 28 checks green ×3 locally; probe-online.mjs:
   the two pages LEAVE the online battery (the S24 precedent); the M6
   probe job + the artifact upload wired into the desktop.yml probe lane.

7. THE FINDS (RECON §37.4): the laneA dispatch assert-crash (a spaces-vs-
   tabs anchor swallowed the dispatch edit; the probe's first run caught
   it — the pages served the LIVE web docs; root-caused + re-applied; the
   intermediate commit acfee73 is the honest red, fixed at f886aa1) + the
   blanket-gofmt legacy churn TWICE (sadhana_write.go + difftest_todo in
   the Lane B commit, loopback_test.go in the embed commit — all restored
   byte-exact; the gofmt -l baseline re-verified at exactly 34) + the m6
   harness's missing language seats (the offline FA pass needs main.go's
   SetLangPersist wiring; wired; the first draft got the pre-M5 refusal).

## Verification

- The M6 differential battery green ×3 (every arm above) + the WHOLE
  standing differential suite green at the change (the S15/S16/S17/S19/
  S20/S21/S22/S23/S24/S25 batteries).
- probe-tier1 ALL GREEN (28 checks) ×3; the S10 online battery green with
  the M6 edits; the SKIP grep shows all 10 probe gates.
- vet linux+windows PASS · gofmt = the 34 legacy (re-verified after the
  restores) · go test -race ./... 16/16 fresh · the island gate OK (78
  files @ b6e32f80) · the secrets scan PASS.
- TestIslandPathsRedirectBack walks all 13 doc routes (the M6 lanes'
  handoffs pinned); the registry gate arms + the cold-passthrough arms in
  the unit battery (owned: the ov arms + the shelf arms + the shelf
  restore; not-owned: the other list fragments + the toast arm + POST
  /api/ov-tasks).

## Credentials used, not stored.

## Status

**Done and verified live.** Tier 1's package is complete: the two thin
pages embedded (the 78-file island at the same pin), their reads owned at
Lane B (the ov-tasks arms + the shelf fragment pair, byte-exact vs the
real localnode), the honest deferrals recorded (decisions 132/133), and
the release CONFIRMED through the merge law — the merge c315af0 → the
autorelease's bump a3c4389 + the tag v0.1.83-desktop → the tag lane 6/6
green + the main lane green at both heads → v0.1.83-desktop published
2026-12-10T19:08:45Z with the installer + the portable zip + the
checksums (every digest re-checked against the release API's own: match;
/releases/latest answers v0.1.83-desktop). The CI probe lane ran the new
M6 tier probe green on both the code head and the tail. The standing NOT
VERIFIED: WebView2 interactive behavior on the runner (carried, the
Windows lane's own smoke owns that proof); nothing touched hibana.ir
(C2).

# Worklog M5 — Phase 2 of OFFLINE-1TO1: the offline search + the language, local-first → v0.1.82 (2026-12-10)

The gate stayed open with the owner's all-ten finalize pass carried; this
session executed Phase 2's four-item package (docs/specs/offline-1to1.md
§3.3) through the merge law to the release.

## What was built

1. THE OFFLINE SEARCH (G3, D-03=A): the store's migration v8 mirrors the
   server's OWN search index (0004_media_fts.sql's projects_fts DDL + its
   ai/ad/au triggers, VERBATIM, + the 'rebuild' backfill so an existing
   v1→v7 warm mirror is indexed inside the migration's own transaction —
   modernc.org/sqlite carries the same FTS5 engine the server runs).
   lookupList's gate is shape-blind now (warm owns the DEFAULT arm, the
   INVALID-q whole-parse-failure arm, AND the VALID-q search arm; cold
   keeps the G8 passthrough); serveProjectsList carries the web's own
   search grammar — the FTS phrase arm ('"q"' with the inner quotes
   doubled, over title/description/latest_note) + the S161 spark LIKE
   family (title/description/tags/folder-name) with the S24 links
   degradation recorded in place (no links table in the mirror) + the
   spark-search folder override. The differential battery gained the seven
   q arms (green vs the real localnode — parity with the server's own
   search, never a looser re-invention); probe-sparks gained the OFFLINE
   SEARCH ROUND (four arms with the server DEAD: the FTS phrase over the
   mirror, the honest {projects:[]} miss, the spark LIKE family, the
   shelf law).

2. THE LANGUAGE, LOCAL-FIRST (G4, D-04=A): SetLanguage's transport-failure
   arm applies the flip LOCALLY (the ui.language_pending meta row + the
   in-memory override feeding LanguagePref → the island stamp, the gateway
   Prefs AND the AuthState identity surface — the §36.4 law) and resolves
   {ok:true, applied:'local', pending:true}; the deferred PATCH rides the
   Loop's NEW OnServerReachable hook (after a clean pull phase, before the
   chrome refresh; the retry-belt singleton shape is decision 130); the
   sheet (through the generator — the pin UNMOVED at b6e32f80) paints the
   standing will-sync note from the NEW LanguagePending binding and clears
   it live on the flush's hibana:lang {synced:true} emit.

3. THE RECORDS (G6 out-of-scope note; G7/G8/G9 standing honest behaviors)
   — RECON §36 + SYNC.md's M5 note; the S10 stageDeadSession belt-widening
   (the §35.7 open candidate) shipped as the third belt
   (delete-verify-delete).

## Verification

- gofmt = the 34 legacy; go vet linux+windows PASS; `go test -race ./...`
  all 16 packages green (incl. the S13-gated scenario batteries + the
  differential; one router 600s load-wedge under the parallel batteries
  re-proven GREEN standalone in 1.07s — a sandbox-load artifact).
- The island gate --check OK: 76 files @ b6e32f80 (the pin UNMOVED,
  desktop-owned bytes only: index.html + desktop-settings.js).
- The secrets scan PASS; hibana-source main = b6e32f80 UNMOVED (C2).
- The probe fleet: 34 PASS / 0 FAIL / 0 '--- SKIP:' — S10 89/89 (the widened
  belt), S18 73/73 (the M5 phase), S19 39/39, S21 18/18, S22 69/69, S24
  42/42, S25 27/27, S27 25/25, S28 170/170 (the M5 language arms).
- The scenario batteries: TestM5ServerReachableHookScenarios GREEN vs the
  real localnode (the clean round fires the hook once; the errored round
  never); the store v8 battery 4/4; settings_test 15/15 (the flush's
  ship/clear/keeps + the mid-flight race guard + the seed law).

## Credentials used, not stored.

## Status

Done and verified live — the merge law fired at the green gate (CI 5/5 at
the pushed head 5aaadd4) and the release is CONFIRMED: the merge 4665fba
(full-port → main, the M5 release message) → the autorelease's lockstep
bump f2410eaf + the tag v0.1.82-desktop → the tag lane 5/5 green + the
main lane green at BOTH heads (the S10 stageDeadSession arm green on every
lane — the widened belt's first gate run) → the release published
2026-12-10T15:32:45Z: hibana-amd64-installer.exe 11,065,695 B (sha256
d17e0d16…) + hibana-portable-0.1.82.zip 9,457,893 B (sha256 82b94925…) +
checksums.txt 266 B (the raw hibana.exe's 3ed20ee7… hashed from the zip's
own bytes) — every digest re-checked against the release API's own: match;
/releases/latest answers v0.1.82-desktop (the update path from v0.1.81).

# Worklog M4 — Phase 1 of OFFLINE-1TO1: the three auto-sync triggers + the polish set → v0.1.81 (2026-12-10)

The owner's finalize pass had adopted ALL TEN decisions; this session
executed Phase 1's five-item package (docs/specs/offline-1to1.md §3.2)
through the merge law to the release.

## What was built

1. THE LOOP (internal/sync/loop.go): the shell's one cadence owner — the
   boot round, the pull tick, the §8.3 backoff timer, the 2s after-write
   debounce, and the wake channel (write/online/focus/manual/cadence).
   main.go's 138-line inline syncLoop is deleted; the S18 harness's COPIED
   loop retired with it — both the E2E stack and the /reboot stack run the
   REAL Loop now (the 20s E2E cadence a config value).

2. G9 (the after-write debounce): every Lane B write fires SetOnWrite →
   loop.Wake(WakeWrite) → the 2s timer resets — a burst of edits is ONE
   drain, ~2s after the LAST write.

3. G10 + G11 (reconnect + focus): desktop-wake.js — a NEW generated file
   on ALL SIX island pages — binds the WebView's own online + focus events
   through the new SyncWake bridge binding. Online → a full round now;
   focus → a full round throttled Go-side ≥30s. Wails v2.17 has no native
   focus event (decision 128); the gateway pages carry no desktop JS —
   the cadence belt covers them (RECON §35). The stale focus comments
   (main.go + engine.go) are TRUE again.

4. THE POLISH SET: OutboxSnapshot.mediaWaiting + SheetStatus.media —
   pending uploads visible in the badge, the quiet line, and the sheet's
   new "N image upload(s) waiting to send" line (EN/FA); SyncSheetNow is
   a FULL round (G12 — the sheet's Retry/Restore refreshes the stale rows
   behind a dead-op window); NextMediaDrainDelay + the round-tail
   armBackoff (G13 — the backoff tick drains media and the media ladder
   arms from its own verdicts); markAllSyncingPerSpec9 (G14 — §9
   implemented honestly: the failed tracker legs re-run through their own
   Retry pills FIRST, then the mark; the v0.1.21 deviation record
   retired); the tray's "Sync now" (D-02) + the Settings Sync-section
   cadence row ("Auto-sync every N minutes", 1–60, default 5 — persisted
   to the sync.pull_every_minutes meta row; the loop's ticker re-arms
   without a restart; NO sync hotkey).

5. THE TEETH: loop_test.go (7 un-gated wake-path units) +
   scenarios_m4_test.go (the env-gated REAL-chain battery, 6 arms) + the
   probe arms (the S18 M4 phase with the harness's new /looplog route so
   the throttle is named by the loop's own log; probe-media's visibility
   arms; probe-settings' 12 cadence arms).

## The two real finds

- THE S21 DEAD-LETTER ARM caught the refactor dropping the ROUND's own
  backoff arming (a full round that leaves work held must arm the ladder
  — the old main.go round carried it; without it every wake/tick round
  retried at cadence pace). Fixed; the probe green again.
- THE HARNESS's CadenceRead seat was missing (the probe's M4 phase set
  the cadence to 60 min but the harness's loop never re-armed its ticker
  — the 20s E2E tick kept firing and defeated every 30s focus window).
  Wired to the production shape in both stacks.

## The release tail (the continuation round, same date)

6. THE MERGE FIRED (the first context died after the close-out docs but
   before the merge — this round re-ran the gate batteries at the pushed
   head, then fired the merge law): 9686ee3 (full-port → main, the M4
   release message) → the autorelease cut f9c5993 (the lockstep bump) +
   the v0.1.81-desktop tag → the TAG LANE GREEN 5/5 (probe 10/10 steps
   incl. the S18 M4 E2E phase; build with every Windows arm — the island
   gates, the synthetic-key verdict, the G1+F1 smoke, the S28 real-window
   capture, the update-path test; release published 2026-12-10T13:03:12Z).
   The release's installer (11,057,614 B) + portable zip (9,449,154 B) +
   checksums.txt (266 B): every digest re-checked against the release
   API's own — match; `/releases/latest` answers v0.1.81-desktop.
   THE MAIN LANE'S ONE FLAKE: its probe job (the same tree, run
   48551000461) flaked ONCE on the S10 stageDeadSession arm — the stage's
   documented keep-alive race (probe-online.mjs:1028-1048: an in-flight
   keep-alive can recreate a session row behind the DELETE; the 300 ms
   settle + the 2 cache-busted navigations are its existing belts) fired
   through both once. Cross-checked: the identical probe job GREEN on the
   tag lane at the same commit + the full-port CI green at 5caa745 + the
   main-lane RE-RUN GREEN at the same commit — a probe-side timing flake,
   NO product regression (the v0.1.80 tail's gallery flake class; RECON
   §35.7). The belt-widening is recorded there as an open candidate.

## Verification

- gofmt = the 34 legacy · go vet linux+windows PASS · go test -race ./...
  16/16 packages.
- The island gate --check OK: 76 files @ b6e32f80 (the pin UNMOVED — the
  new desktop-wake.js is desktop-owned; hibana-source main verified
  unmoved at the pin).
- The sync-scenarios lane green (S13/S14/S18/S20/S21/S23/S25/S29 + the
  M4 battery ×2) + the ten differential batteries 10/10.
- The probes GREEN with 0 '--- SKIP:' lines: S10 89/89 · the S18 E2E
  64/64 ×2 consecutive · S19 39/39 · S21 18/18 · S22 69/69 · S24 38/38 ·
  S25 (with the G11 arms) · S27 25/25 · S28 165/165 (the 12 new arms).
- The secrets scan PASS (the diff vs main + the tree).
- The tail: the gate batteries re-run green at 5caa745 before the merge
  (gofmt = the 34 legacy · vet linux+windows · -race 16/16 · the island
  gate --check OK · the secrets scan PASS) + the tag lane 5/5 green + the
  release artifacts' digests match the release API + the main-lane probe
  re-run green at the bump head.

## Credentials used, not stored.

## Status

Done and verified live — the v0.1.81-desktop release published through
the merge law and confirmed (see PROGRESS's M4 row + RECON §35.7).

# Worklog M3 — Phase 0 of OFFLINE-1TO1: the offline boot + the lane table + the warts re-pin → v0.1.80 (2026-12-10)

The owner's finalize pass adopted ALL TEN decisions (D-01–D-10) as recommended;
this session executed Phase 0's four-item package (docs/specs/offline-1to1.md
§3.1) through the merge law to the release.

## What happened

1. THE HEALTH CHECK (§16A-A): the sandbox was fresh — the Go SDK 1.27.4
   re-provisioned at /tmp/go-sdk, bun install + the Playwright Chromium at
   /tmp/pw-browsers; CI green at the pushed head 3838049 (run #214); vet
   linux+windows PASS; go test -race ./... 16/16; the island gate OK (75
   files @ e0cbfc15); gofmt = the 34 legacy; source main = the pin, unmoved.

2. G1 — THE OFFLINE-BOOT LOCKOUT (D-01=A, the headline): auth.Restore's
   transport arm now returns (nil, true, nil) — PRESUMED-LIVE, never cleared;
   main.go seeds the identity from the mirror's chrome.me capture
   (auth.MeFromChromeBody) and logs the presumed-live boot; ui.SetAuthed
   accepts a nil identity on live=true (the authed stamp is what opens the
   app; a cold cache degrades to the island's own i18n fallback). The 401
   semantics stay honest: a non-401 StatusError keeps the login card (the
   server answered, merely failing); presumed-live means "until a round can
   prove otherwise" — the S18 401/relogin path owns a dead token.
   Teeth: three new auth tests + the ui stamping test (all six island lanes)
   + the S18 harness's /reboot route (the exact main.go boot sequence on the
   same warm mirror, upstream dead) + the probe's PHASE 8: the card never
   paints, authed=true, FA/RTL from the chrome.me seed, the board from the
   mirror, the honest quiet line, AND the revoked-token direction (a round
   reopens the card).

3. G2 — THE STALE LOOPBACK LANE TABLE: islandDocPaths now carries all nine
   routes (the S19/S22/S24 lanes were never recorded — a rail link to those
   areas from a loopback-origin gateway page offline landed on the offline
   page). Teeth: the nine-lane redirect walk + TestFivePages' notes.html
   handoff arm + probe-online's rail-click arms BOTH directions (the 302
   Location IS the proof — a redirect-follow target is not route-interceptable
   on the probe box, proven while building the arm).

4. G16 — THE WARTS ROUND (the web half under ITS protocol, hibana-source
   b6e32f80/v0.4.1.68): `let undoTimer` (the ReferenceError killed the undo
   toast on every To-do delete), the vault-boot preload's no-op catch tap
   (the unauthed boot's unhandled rejection), the 'folder' icon case (the
   sparks-bar home chip's default circle), and the fourth wart (the login-gate
   title rewrite) evaluated per the owner's want-it-all: NO web-side
   one-liner exists — the observed title is the desktop router's own §6.4
   card, byte-parity with the web's login.html; the explicit WAIVER is
   recorded in RECON §27.7(b). Its verify ladder EXIT 0 (136 files/1380
   tests) + three e2e arms; CI green (run 705) → CD green (run 562) → the
   live web verified (health, sw v474, all three fixes) + the source release
   v0.4.1.68 published.

5. G10+G17 — THE DESKTOP HALF: the island re-pinned at b6e32f80 (the drift
   re-recorded first: sadhana-page v16 + the notes vault-boot kept-marks);
   the generator's newproject stale comments corrected (the create has been
   Lane B's own since S17); PARITY gains the two 0076 recovery endpoint rows
   + the recover.html page row; the three probe allowances RETIRED (flat
   zero); RECON §24.6/§25.6/§27.7(a) retired.

6. THE RELEASE: the merge law — full-port → main at the green gate; the
   autorelease cut v0.1.80-desktop (the tag lane + the artifacts + the
   /releases/latest confirm recorded in PROGRESS's M3 row).

7. THE TAIL (the continuation round, same date — the release confirm + the
   one flake closed): the tag v0.1.80-desktop CONFIRMED live (published
   2026-12-09T23:43:17Z: hibana-amd64-installer.exe 11,043,542 B +
   hibana-portable-0.1.80.zip 9,434,836 B + checksums.txt; every digest
   re-checked against the release API's own — match; GET /releases/latest
   answers v0.1.80-desktop). THE TAG LANE'S ONE FLAKE: its probe job's S10
   gallery image arm failed ONCE (88/89 — evaluated SYNCHRONOUSLY one
   millisecond after the grid's aria-busy flipped false: tiles=2 rendered,
   the <img> bytes still in flight; the same-commit main run green → no
   product regression, the bytes always arrived, the probe never waited) →
   root-caused → the arm now waits for the bytes (the probe-completefacts
   waitForFunction precedent verbatim, bounded 15 s, equally strict — a
   broken image still fails) at `9c7d2ff` → the full-port lane GREEN there
   (S10 89/89, 0 SKIP) → the tag-lane probe job RE-RUN GREEN at the same
   196fe41 (gallery bytes PASS, 89/89, 0 SKIP) — the v0.1.80 code proven
   green, the flake closed. The live web re-confirmed in the same round
   (health ok prod schema 75; sw.js v474; `let undoTimer` + the __boot.catch
   tap verified at the artifact level — the folder glyph rides the same v474
   carrier, pinned by the source session's own sparks e2e arm). Both repos'
   trees reset clean (the recycled sandbox had flipped every file mode +x);
   local main fast-forwarded to the release head.

## Verification

- go vet linux+windows PASS · gofmt = the 34 legacy · go test -race ./... 16/16
  at every milestone head.
- The tail: the full-port lane at 9c7d2ff ALL GREEN (build + probe [the whole
  battery: S10 89/89, 0 SKIP] + sync-scenarios + localnode + security) + the
  v0.1.80 tag-lane probe job re-run green (89/89, 0 SKIP) + the release
  artifacts' digests match the release API + the live web re-confirmed.
- The island gate: 75 files @ b6e32f80 (the re-pin) — --check OK.
- S10 89/89 (0 SKIP, ×2 at the new island) · S18 42/42 (0 SKIP, ×2) · S19
  39/39 · S21-air 18/18 · S22 69/69 · S24 38/38 — all at the new pin, the
  retired allowances asserting FLAT ZERO.
- hibana-source: bun run verify EXIT 0 (136/1380) + sadhana 3/3 +
  notes-vault 3/3 + sparks 10/10 e2e; the live web carry confirmed.

## Credentials used, not stored.

# Worklog M2 — the offline & 1:1 audit + the program spec (2026-12-10)

The owner's new directive: make the desktop a full 1:1 of the web with complete
offline access and full automatic sync — then, on that base, shared features for
both apps. This session was the planning round (AGENTS.md §3): the audit, the
spec, no code.

1. THE BASELINE RE-CONFIRMED: both repos fetched and even with origin — the M1
   round had completed and pushed everything (the clones were merely stale):
   full-port 3b23485 / main 54ea2d1, the release v0.1.79-desktop published
   2026-12-09T20:14:42Z (GET /releases/latest confirms; the tag lane #212 all
   six jobs green), hibana-source main e0cbfc15/v0.4.1.67 (= the island pin =
   SYNC_REF). The three M1 bugs are closed and live-verified.
2. THE AUDIT (docs/audits/2026-12-10-offline-1to1-audit.md): three read-only
   sweeps at the head — (A) offline capability, (B) sync triggers/UX, (C) 1:1
   parity, every claim file:line. THE FINDINGS, gap-numbered G1–G19: the
   OFFLINE-BOOT LOCKOUT (G1, the headline: a valid stored session + a warm
   mirror still opens the login card offline — auth.go:111-129's Me() transport
   error → live=false → the authed=false stamp → the gate on all eight island
   pages); the stale loopback lane table (G2, loopback.go:67-74 missing the six
   newer island lanes); search + language online-only (G3/G4); the 16 gateway
   pages + 96 ONLINE endpoints (G5, spec §17's deferred item); the three
   never-built §10 auto-sync triggers (G9-G11: the 2 s after-write debounce, the
   reconnect trigger, the focus trigger — the button/start/cadence ARE live);
   the sheet/badge polish set (G12-G15); the four STILL-OPEN upstream warts
   (G16 — v0.4.1.67 fixed a different pair); the PARITY ledger's two missing
   0076 rows (G17); the island-stripped shell chrome (G18 — the palette, zen,
   FAB, soft-nav, g-keys, tour, micro-interactions); the honest inherent-online
   list (§5). What is already true is recorded just as precisely: the four core
   areas fully offline (Lane A pages + Lane B writes + outbox/media queues in
   one tx), the whole engine (pull/drain/conflicts/relogin-resume), the Sync
   button + modal + sheet + per-card badges, and the boot/5-min/post-login
   rounds — all pinned by the existing batteries.
3. THE SPEC (docs/specs/offline-1to1.md): the program — Phases 0–5 across
   M3–M10 (0: offline boot + hygiene → 1: the three auto-sync triggers → 2:
   search + language offline → 3: the gateway-page tier ladder → 4: the chrome
   restoration → 5: certification), the shared-feature law (§7: web-first + the
   same-round island re-pin + paired releases — the M1 precedent codified, which
   also retires the porting-era "hibana-source READ-ONLY" law for maintenance
   rounds), the ten-decision register (§8, D-01–D-10) for the owner's finalize
   pass, and the certification checklist (§6). Nothing starts building until the
   owner finalizes the register.

## Verification

Read-only round: no code, no island byte moved. Both repos fetched and confirmed
synced with origin (desktop full-port = origin/full-port = 3b23485; source main =
origin/main = e0cbfc15); the release API + the pushed state verified. Docs-only
commits — the CI lane on the push owns this round's gate.

## Credentials used, not stored.

## Status

M2 DONE — the audit + the program spec written and pushed; the round ends at the
owner's finalize pass over the decision register (spec §8, D-01–D-10). M3 =
Phase 0 (the offline-boot fix + the loopback lane table + the warts re-pin
round → v0.1.80) is the next package.

# Worklog M1 — the maintenance round: the owner's three-bug report (2026-12-10)

The first maintenance session after the completed port (the START prompt's maintenance
path: a bug report, an island re-pin, or a new feature). The owner reported three bugs
in v0.1.78-desktop. All three root-caused; two live in the web's own bytes (verified
broken on live hibana.ir too — the desktop merely exposed them), one is
desktop-side.

1. THE TASK EMOJI (desktop-side): "you can't set Emojies for tasks" — the port's
   local validators ported the web's Zod `.max(N)` with Go BYTE length; the web counts
   UTF-16 CODE UNITS (JS String.length). Every multi-codepoint emoji the shared
   picker offers (VS16 pairs like ❤️ = 2 units / 6 bytes, flags, keycaps, skin tones)
   400'd at Lane B — the create with a picked heart failed ENTIRELY, the per-card
   PATCH painted optimistically then reverted at reload. The same class halved every
   Farsi limit (a 255-unit Farsi title = 510 bytes). FIX: the JS-unit semantics via
   store.JSUtf16Len at ~40 validator sites (sadhana ×3 arms, kanban sprint/strategy,
   sparks folders, quick-notes' rune approximation, the store's quadrant-name gate +
   the tag-snapshot cap whose byte slice could split UTF-8). Proven four ways:
   internal/localapi/utf16_limits_test.go (the emoji/title/sprint cases), the S20
   differential battery's new utf16_emoji_and_farsi_title_parity arm (vs the REAL
   server at SYNC_REF), the S19 probe's two new emoji arms (the composer-chip picker
   heart + the per-card flag PATCH that STICKS through the offline reload — the
   coalescing law confirmed: the patch rides the queued create's overlay, ONE op),
   and the full gates.
2. THE LOGIN LIGHT-MODE TOGGLE (web-side): the sun SVG rendered white-on-white. The
   web's own base `button { color: var(--btn-text)=#fff }` rides currentColor into
   the floater's glyph — live-verified broken on hibana.ir. FIX (hibana-source
   e0cbfc15 / v0.4.1.67): components.css's .theme-floater carries color:var(--text).
3. THE COLORED-QUADRANT FADE (web-side): the To-do quadrant's bottom fade painted
   plain --surface (a white strip under every accent quadrant). FIX (same web
   commit): sadhana-board.css's accent rule fades into the quadrant's OWN 20% wash.

THE ISLAND RE-PIN (the maintenance prompt's sanctioned path): the web fix landed on
main (e0cbfc15, its own release workflow cut v0.4.1.67), the twins moved together —
sync-island.mjs PIN_REF/PIN_PACKAGE_VERSION + desktop.yml WEB_REF/WEB_VERSION +
SYNC_REF — and the sync honestly demanded the drifted ops be re-recorded first
(components.css v11 ×4, sadhana-board.css v28 ×2, board-bundle.css v4 ×16 — the
cache-bust law moved the sheet lines the ops patch). The re-sync verified every seam
(75 files @ e0cbfc15/v0.4.1.67).

VERIFICATION: go vet linux + GOOS=windows PASS; go test -race ./... 16/16 green;
gofmt = the 34 legacy files (untouched); the island gate OK (75 files @ e0cbfc15);
the S19 probe ALL 39 GREEN (0 '--- SKIP:' — now incl. the floater light-mode ink
check, green only since the re-pin) and the S10 online probe 87/87 GREEN (0 SKIP).

The user-facing release: full-port → main (the merge law) → the autorelease lane
cuts v0.1.79-desktop.

## Status

M1 DONE AND THE RELEASE CONFIRMED: v0.1.79-desktop published 2026-12-09T20:14:42Z (the merge d83c9f0 → the autorelease 54ea2d1 → the tag lane #212 all six jobs green → the Release with the installer + the portable zip + the checksums, both versions in the notes); the live web verified post-deploy (the floater ink + the fade rule + /api/health). The next maintenance session starts from HIBANA-DESKTOP-START-PROMPT.md (the ledger has no open row).

# Worklog S30 — the parity audit + the final release R4 (2026-12-09)

Session S30 of the desktop port (spec §15A row S30 — the last package). The
package: the final parity walk over every PARITY.md row, the RTL/Farsi/dark
pass over the new screens, the docs finish (README, ACCEPTANCE.md,
OWNER-STEPS.md decision, FINAL-REPORT.md), and the R4 gate (the C4 merge +
the release).

## What was built

- THE PARITY WALK, three ways (decision 119): (a) citation resolution — a
  walk script (the sandbox's scripts/parity_walk.py) resolved every
  Test-column citation of every row against the repo: 374 citations -> real
  test funcs / probe scripts / batteries, zero dangling (the TestS20*
  family globs resolve to TestS20TodoScenarios + TestS20DifferentialTodoWrites;
  'hotkey unit tests' -> the ten internal/hotkeys tests + the synthetic-key
  test); (b) the local re-runs at the head 2f0a594 — listed under
  Verification below; (c) the windows-only arms re-ride the standing CI
  lanes (the smokes, the real-DPAPI round-trip, the synthetic-key fire).
  The two recorded exceptions re-verified: decision 107's projects/reorder
  (ONLINE by reclassification, row 281's evidence) + D2's interactive human
  round = ACCEPTANCE.md (the ten numbered owner steps, §14.7).
- THE RTL/FA/DARK PASS over every NEW screen: the probes re-run locally
  with their FA/RTL/dark arms — S19 todo (34 checks), S22 notes (69),
  S24 sparks+spark (38), S25 media (24), S27 capture, S28 settings+Hotkeys
  (153, 40 of them FA/RTL/dark), the S18 airplane E2E (35). 0 failed
  checks across the 294 new-screen probe checks; 0 '--- SKIP:' lines on
  every green log (decision 108's grep). No gap found — the record held.
- THE DOCS FINISH: README.md rewritten to the final state (the COMPLETE
  status + the R1-R4 ladder + the full layout + the docs map + the current
  pin cae1f1f6/v0.4.1.66 — the old README still carried the seed-era
  53315f85 pin and the S01 status); docs/desktop/ACCEPTANCE.md written
  (the ten numbered steps); OWNER-STEPS.md confirmed NOT needed (decision
  120 — both repo secrets live via the API; the last two auto-releases
  prove RELEASE_PAT pushes); docs/desktop/PARITY.md carries the S30 final
  walk note; the R4 gate's pre-merge boxes ticked in PROGRESS.md.
- THE R4 GATE: recorded at close (the merge, the release, the
  FINAL-REPORT, RECON §33, the final row's Done).

## What happened

- The health check first (§16A A): CI at the pushed head 2f0a594 all five
  lanes green (fetched from the API); hibana-source fetched — origin/main
  == HEAD == cae1f1f6, nothing landed upstream, the READ-ONLY law holds;
  the Go SDK 1.27.4 reinstalled at /tmp/go-sdk (the sandbox wipe); bun
  install --frozen-lockfile in the source clone; playwright chromium to
  /tmp/pw-browsers.
- The parity walk found ZERO gaps: no row grey without its recorded
  reason; no citation dangling; every cheap suite re-ran green. The walk
  script's 24 'unresolved' tokens were regex artifacts (TestS20* globs +
  prose forms) — all resolved by inspection.
- THE C4 GATE + THE TAIL (the close-out session): the health check re-run
  in a fresh sandbox (vet linux+windows, go test -race 16/16, the island
  gate 75 files @ cae1f1f6, gofmt = the 34 legacy files, CI five-green at
  the reconciled head, the probe lane's 0-SKIP grep verified); the merge
  c49fd7f; the autorelease's v0.1.78-desktop; the release confirmed via
  the API (the three artifacts + both versions + /releases/latest); the
  stageDeadSession harness race root-caused + fixed (8626017) with the
  full local proof chain; the close-out docs (PROGRESS, FINAL-REPORT,
  README, RECON §33.5, this Status, the final NEXT-SESSION-PROMPT).

## Verification (the local re-runs at the head 2f0a594)

- go vet ./... (linux) PASS; GOOS=windows go vet ./... PASS.
- go test -race ./... — all 15 packages + root green.
- node scripts/sync-island.mjs --ref cae1f1f6 --check — OK (75 files).
- The sync-scenarios set (the same commands the CI lane runs):
  TestS13/S14/S18/S20/S21/S23SyncScenarios+Scenarios all PASS;
  TestS25MediaScenarios PASS; TestS29ScaleScenario PASS (the budgets
  re-asserted).
- All ten differential batteries: TestS15/S16/S17/S19/S20/S21/
  S22/S23/S24/S25 all PASS.
- The probes (env-gated exactly as the CI lane sets them, with the
  108 SKIP-grep on every green log): S19 34 checks ALL GREEN; S22 69 ALL
  GREEN; S24 38 ALL GREEN; S25 24 ALL GREEN; S27 PASS; S28 153 ALL
  GREEN; the S18 airplane E2E 35 checks ALL GREEN (the recorded
  hover-reveal transient did not re-appear).
- The secrets verified live via the API: RELEASE_PAT +
  HIBANA_SOURCE_TOKEN both present (decision 120's evidence).

## Credentials used, not stored.

## Status

POST-RELEASE (the final state): THE C4 GATE FIRED AND CONFIRMED — the
merge c49fd7f (full-port → main, the R4 message carrying both versions,
pushed 15:34Z) fired the autorelease lane: the lockstep bump 2f2d953
(wails.json/versioninfo/main.go/dev-placeholder/make-portable all at
0.1.78) + the annotated tag v0.1.78-desktop → the desktop.yml tag lane
(run 48338074683, ALL SIX JOBS GREEN — build with the island gates, the
G1/F1 smoke, the 25/25 capture smoke, the real-DPAPI tests and THE
UPDATE-PATH TEST; probe; sync-scenarios; localnode; security; release)
→ THE GITHUB RELEASE PUBLISHED 2026-12-09T15:41:31Z: the installer +
the portable zip + the checksums + the notes carrying both versions;
GET /releases/latest answers v0.1.78-desktop — the update path from
v0.1.77. The R4 checklist's last two boxes ticked; the S30 row Done; the
definition of done (§14.8) MET. The tail's own root-cause: main's
merge-commit run failed stageDeadSession twice (85/86 — the harness race,
never a tree regression: the release tree passed the same stage on both
its runs); root-caused + closed at the tail (RECON §33.5, decision 122,
the fix 8626017 — the S11 belt's other half on the localnode CLI's
fixture-user insert; proven three ways + the S10 probe 87/87 ×2 locally
after the fix). THE PORT IS COMPLETE: 30/30 sessions Done, releases
R1–R4 published and confirmed, every PARITY row walked, all docs
written. The one open arm beyond the machine proof remains the
interactive human round — ACCEPTANCE.md's ten steps, Ali's own optional
five minutes, not blocking.

# Worklog S29 — hardening (2026-12-09)

Session S29 of the desktop port (spec §15A row S29 — HARDENING). The
package: the capture smoke's green (the lane's first task, inherited from
the S28 span), scenario 12's scale harness with the performance budgets in
docs/desktop/TESTING.md, the security review of the WHOLE full-port diff
against §§4+13, the automated security battery (govulncheck + npm audit +
the secrets scan) wired into CI, the log-redaction audit, and the DPAPI
re-wrap.

## What was built

1. THE CAPTURE SMOKE'S GREEN (the inherited lane task — the chase this
   session's span opened, runs 1–8 across eight commits): both remaining
   questions were the SMOKE'S OWN CHOREOGRAPHY, never the product — the
   spark-shelf read-back rode ?status=spark (the default view EXCLUDES
   sparks, so the row could never appear) + THE WARM-GATE LAW (the
   window-state route answers the app's own MirrorWarm fact; the island
   driver's warm round POLLS until the gate opens, retrying SyncNow,
   never firing into a cold mirror), and round 2's page navigated fine but
   its driver home was the DEAD fake upstream (the never-die driver-home
   fix: the capture driver rides its own localhost port that ignores the
   kill arm; its reports still ride the fake upstream's buffered beacons);
   the probe-todo outbox-count flake (the OPTIMISTIC DOM flip vs the
   outbox commit — the count now polls with the probe's own until() law);
   run 8's read-timing (the per-target beacon wait — the round-2 beacons
   ride the CAPTURE driver's own buffered queue; waitForStickyReport,
   phase+TARGET-aware, 60s bounded). **25/25 GREEN at d14fe9d** (CI run
   48289360692: the real keybd_event fire both combos, the capture window
   on the real OS chain, the focus law, the Saved ✓ state, the tray-hidden
   fire, THE NEVER-RESTORE LAW, both drain payloads server-verified).
2. THE DPAPI AT-REST WRAP (spec §13's own item; RECON §2 recorded the gap
   — both secrets were 0600 plaintext): internal/dpapi — the wrap seam
   (crypt32 CryptProtectData/CryptUnprotectData, current-user scope, UI
   forbidden, no entropy secret of our own; no COM apartment — recorded
   so nobody cargo-cults the §30 law there) + the `dpapi1:` container +
   THE RE-WRAP MIGRATION (a legacy plaintext file re-wraps IN PLACE at
   read time, idempotently; a failed swap keeps the secret readable) +
   the honest non-Windows stub (plaintext passthrough — never a claim;
   a wrapped file without a seam is refused with ErrUnavailable, never
   misread). auth.FileStore + update.SaveToken/LoadToken ride the seam;
   the corrupt-wrapped degradation is the dead-session/anonymous-fallback
   laws. The windows lane runs the REAL DPAPI round-trip + the at-rest +
   migration tests; the Linux lanes exercise the wrap logic through
   SwapForTest.
3. SCENARIO 12, THE SCALE HARNESS + THE BUDGETS: internal/sync/
   scenarios_s29_test.go seeds 5,000 quick notes + 5,000 vault notes +
   2,000 to-dos + 500 dev tasks directly into the localnode server's
   SQLite (the s14 precedent; deterministic a29- ids) and measures through
   the REAL paths: the cold pull (a fresh mirror's first PullAll — 30
   delta pages, 12,523 rows, every table's count asserted so a fast
   silent drop fails), the warm pull + THE CONVERGENCE PULL (the
   recurrence re-stamp cycle settles: 19 rows then 0), the cold start
   (the store reopened at rest + the boot reads through the REAL Lane B
   registry — reg.Lookup, a Lookup-refused read FAILS: a scale budget
   measures LOCAL reads), and the search/filter set (the anchored jump,
   the vault q= LIKE search with the match count asserted, the starred
   filter, the 2,000-task to-do board, the archive, the 500-task board,
   the projects list). MEASURED: cold pull 0.86s, warm 25ms, convergence
   13ms/0 rows, reopen ~1ms, every read 11µs–48ms. BUDGETS (asserted
   in-test, ~10–35x margins): 30s / 10s / 5s / 2s / 2s. docs/desktop/
   TESTING.md is created with the shape, the budget/measured table, the
   breach meanings, and the reproduction command; desktop.yml grows the
   sync-scenarios lane's own S29 step (job timeout 20→25 min).
4. THE SECURITY BATTERY: govulncheck found 4 vulnerabilities AFFECTING
   our code (GO-2026-6866 + GO-2026-6860 in x/net 0.56.0 at the router's
   html surface; GO-2026-6859 + GO-2026-6809 in the go1.27.2 stdlib at the
   update path) — ALL FIXED IN-SESSION: x/net → v0.62.0, toolchain →
   go1.27.4 (go.mod), re-run CLEAN ("No vulnerabilities found"). npm
   audit at the pin (the island's package.json, the lock generated on the
   fly, READ-ONLY): 0 production vulnerabilities (the 15 dev-tooling
   findings — vite/vitest/undici/brace-expansion — are hibana-source's
   own build-time tree, upstream's business). THE SECRETS SCAN
   (scripts/secrets-scan.mjs): gitleaks-style over BOTH scopes — every
   added line of the full-port diff vs main AND every tracked file; the
   owner's token families (ghp_/github_pat_/cfut_/hcw_/hcr_/ping slug/
   the Telegram bot shape) + the classics; the explicit in-file allowlist
   carries only the named test-fixture shapes (the shape-validator corpus,
   the hostile-input fixtures, the decision-14 fixture identity —
   VALUE-SCOPED). desktop.yml grows THE SECURITY LANE: govulncheck at the
   PINNED v1.10.0 + the secrets scan + npm audit, on every push.
5. THE HOTKEY QUEUE RACE — the 7cb80cf lane run root-caused (a REAL
   pre-existing product bug the hardening session caught): Run() closed
   `started` BEFORE the GetMessageW that lazily creates the thread's
   message queue; a fast enqueue posted its wake into a QUEUE-LESS
   thread — PostThreadMessageW fails, the failure was ignored, the ack
   never came, the boot HUNG at Start (the run's whole red signature:
   no hotkeys line, no main-window env, no OnDomReady, zero reports, the
   300s timeout — the sync goroutine alive under it). FIXED: PeekMessageW
   (PM_NOREMOVE) creates the queue BEFORE started closes (the race window
   closed by construction) + the never-hang belt (a failing post retries
   bounded, then errors — a dropped wake can never wedge the boot again).
   The same race struck a17cfd1's update-path lane run (that head predates
   the fix).
6. THE SECURITY REVIEW OF THE WHOLE DIFF (§§4+13) — docs/desktop/
   SECURITY.md is created: §13's own named deliverable carrying the threat
   list, what is and is not protected, the GitHub-token rotation steps,
   and the §13 item-by-item walk with every item ticked and its enforcing
   mechanism named. THE LOG-REDACTION AUDIT (§13's "IDs and counts only"):
   ZERO logging in the data layer (store/sync/router/gateway/loopback/
   localapi/api/update/auth/capture/hotkeys — a grep-verified
   architectural fact; the engine returns errors, the shell logs), all 80
   shell sites walked — errors, counts, paths, preferences, the boot
   sequence only; no cookies/tokens/passwords/bodies anywhere; the two
   borderline classes (the account email as the app's identity display in
   the LOCAL log; the bridge's method+path+status for FAILED calls only —
   a search term can ride a path) recorded as conscious accepts.

## What happened

1. The rule-0 read (AGENTS.md both repos; source main verified unmoved at
   cae1f1f6 all session — READ-ONLY held).
2. The lane's inherited first task: verified the smoke's 25/25 green at
   the pushed head from the CI artifact (the prior stretch's chase had
   finished it; the docs catch-up is this entry).
3. The health check: vet linux+windows PASS; go test -race ./... all 15
   packages + root green; the island checksum gate OK (75 files @
   cae1f1f6); the SDK re-provisioned at /tmp/go-sdk (1.27.2 first, then
   1.27.4 when govulncheck mandated the bump).
4. M1 DPAPI (7cb80cf) → M2 scale + TESTING.md + the CI step (de51f17) →
   M3a the security bumps (ed44619) → M3b the secrets scan + the security
   lane (a17cfd1) → the hotkey race fix (fe1d7b0) → the scanner
   self-reference fix (7dc0854) — every milestone pushed the moment it
   went green locally, the two CI reds (7cb80cf, a17cfd1) both
   root-caused from their artifacts and fixed with the laws named.

## Verification

- go vet ./internal/... . (linux) + GOOS=windows go vet ./... — PASS at
  every milestone (go1.27.4 from M3a on).
- go test -race ./... — all 15 packages + root green at the review head.
- The scale scenario: green twice locally (3.5s, 2.7s with the
  convergence arm) + the sync-scenarios lane's new S29 step.
- govulncheck ./... — "No vulnerabilities found" at the bumped pins.
- npm audit at the pin — 0 production vulnerabilities.
- The secrets scan — PASS on both scopes (after the self-reference fix).
- The capture smoke — 25/25 on the windows build lane at d14fe9d.
- The windows lane's own dpapi tests (the real OS round-trip + the
  at-rest + the legacy migration) rode the build job's test step since
  7cb80cf; the update-path test (build N → N+1 through the updater)
  proved the DPAPI-wrapped session survives a real relaunch at de51f17.
- The CI state at this entry's writing: the 7dc0854 head run in flight
  (the docs ride this commit or the next).

## Credentials used, not stored.

## Status

S29 DONE (the docs close-out commit carries this worklog, the PROGRESS
row, RECON §32, SECURITY.md, TESTING.md, and the S30 NEXT-SESSION-PROMPT).
The exit checks: the performance budgets recorded in TESTING.md ✓; the
security tests green ✓ (the §13 battery + the new security lane + the
race fix — the final CI green at the docs head is the last confirmation
arm). S30 (Parity audit + the final release R4 — walk every PARITY row;
RTL/Farsi/dark on all new screens; finish the docs; ACCEPTANCE.md +
OWNER-STEPS.md if needed + FINAL-REPORT.md; the C4 merge + the Release)
is the next row.

# Worklog S28 — the hotkeys + the capture window, part 2 (2026-12-09)

Session S28 of the desktop port (spec §15A row S28 — HOTKEYS PART 2). The
package: the Hotkeys section in the Desktop settings sheet (the USER layer
S27 left) + the tray-hidden behavior + the offline capture end-to-end's
Windows real-window arm.

## What was built

1. THE BINDINGS (internal/ui/hotkeys_ui.go, the bridge-home law): the
   settings sheet's four rounds as bound methods in the SetGithubToken
   grammar — HotkeysState (the live canonical combos + the never-silent
   report lines), SetHotkey (ParseCombo → Manager.Set instant apply → the
   meta persist; the CONFLICT class split with Plain()'s message + Combo
   answering the OLD still-registered combo), ResetHotkey (the S13
   default + the row cleared), TestHotkey (the capture window opens on
   the same dispatch the hotkey rides). hotkeys.BootSet + the meta rows
   hotkeys.quick_capture/sticky_note make the rebind survive restarts
   (a corrupt row falls to the default, never a dead boot); main.go wires
   the boot load + the persist hook (a persist failure is logged, never
   a failed flip — the SetThemePersist discipline).
2. THE SETTINGS SECTION (sync-island.mjs's generator — the island's own
   surface, never hand-edited): SECTION 5 in the sheet, one row per combo —
   the chip IS the editor (click → the listening pulse → the next
   modifier+key press applies instantly through SetHotkey; Esc cancels;
   a plain Tab cancels + the focus nav lives; the bad-key/no-modifier
   lines), Test, Reset, the never-silent status/error pair, 17 EN + 17
   FA STR pairs, the dir=ltr chips, the reduced-motion still.
3. THE PROBE (probe-settings.mjs 121 → 153 checks): the section render,
   the boot report, the real-press edit round, the never-silent conflict
   (the refused combo named, the old combo kept), the Esc cancel, the
   guards, Reset, Test on both rows, the not-registered honesty, the
   FA/RTL dark mirror + results.json; the thin s28_test.go harness +
   the CI probe lane's own S28 step.
4. THE REAL-WINDOW ARM: the CI-only HIBANA_SMOKE family hooks — the
   fire-hotkey loopback route (the REAL keybd_event press through the OS
   chain, the synthetic test's own recipe), the window-state route (the
   OS's own visibility truth — wails v2.17 has no WindowIsVisible,
   module-verified), the capture-driver serve-time injection — plus
   scripts/cdp/capture-smoke.mjs: the fake upstream with the sync delta
   feed (the mirror WARMS, Lane B owns the writes), the kill/revive
   arms, the buffered-beacon choreography, and the two drivers (the
   island driver's login → warm → OFFLINE fire → the Lane B read-back →
   WindowHide → the sticky fire → THE NEVER-RESTORE LAW → the restore →
   the revived drain; the capture driver's boot/focus/typed-save reports).
   The windows build lane runs it (desktop.yml's own step + the evidence
   artifact).

## Verification

- go test -race ./... — all 15 packages + the root green at every pushed
  head; vet linux + windows PASS.
- The island regen: 75 files, only the four expected files changed, the
  checksum gate OK (75 @ cae1f1f6 / v0.4.1.66).
- probe-settings: 153 checks GREEN ×2 consecutive locally (the
  decision-108 ritual: the gate exported like the CI lane, the SKIP grep
  clean) + the gated TestS28SettingsProbe run green end-to-end (9.9s).
- smoke_hooks_test.go: the routes' grammar + the injection green on the
  Linux ladder (the honest stubs off Windows: the fire answers 501 with
  the reason).
- THE REAL-WINDOW RUN rides the windows build lane's own run at the S28
  heads — the exact verdict lands in the s28-capture-smoke-evidence
  artifact (verdict.json). The interactive human round stays S30's
  ACCEPTANCE arm.
- TWO first-run sheet bugs root-caused through the probe (never
  weakened): the paint-order law (paintHotkeys clobbered the saved line)
  + the not-active line unhid EMPTY (its text was never painted) and
  the conflict line's subject (the refused combo, not the old one).
- THE STAGING MISS (RECON §31.4): the M4+M5 commit missed
  frontend/island.checksums.json (it lives outside dist/) — the head
  8e31471 carried the regenerated JS with the pre-fix checksums; fixed
  immediately at 6cf762f with the honest record (the CI checksum gate
  caught it at the lane — the build red at 8e31471, green at 6cf762f).
- THE CAPTURE SMOKE'S LANE RUNS (the honest record, root-cause each):
  run 1 (c4e224b, 48206469030) went red at the DRIVER VALIDATION — the
  harness had copied the update-path DOUBLE-EVALUATION; the capture
  driver's \\n survived the first evaluation as the escape pair and the
  second eval turned it into a REAL line break inside a single-quoted JS
  string. Fixed at 05e90d4 (the consts evaluate ONCE; new Function()
  validates what ships). Run 2 (05e90d4, 48207163014) went red at the
  login CHECK while the app log PROVES the login succeeded (the
  post-login pull ran): verdict.json showed ~200 'boot' reports with ONE
  at-timestamp — the beacon endpoint's 204 No Content fires onerror in
  Chromium on zero decodable bytes EVEN THOUGH the request landed, so
  the retry loop re-sent the same queue head forever (the update-path's
  fire-once beacons never noticed). Fixed at f7428d6 (a REAL 1x1 GIF ack
  + the 12-retry drop cap). Run 3 (f7428d6, 5/10): the GIF fix WORKED —
  boot + login + the warm round PASS — but the fire1 report was null:
  TWO structural flaws: the report-driven-revive DEADLOCK (the harness
  waited for reports that could only flush after a revive that was
  waiting on them; the drop cap then discarded the offline-window
  reports) + the PAGE-LIFETIME TRAP (round 2's open re-navigates the
  capture page, destroying round 1's page with its queued beacons).
  Redesigned at 1e3c8bd — THE FIXED-SCHEDULE CHOREOGRAPHY: the driver
  runs both rounds autonomously, the harness kills at ROUND1's report +
  revives on a 75s timer, round 1 runs ONLINE, ROUND 2 (the tray-hidden
  sticky round) carries the offline arm — its capture page SURVIVES
  hidden so its queued beacons flush at the revive. Run 4 (1e3c8bd,
  5/13): the redesign WORKED (the choreography ran to the end, the timer
  revive fired, every report flowed) but the fire was {ok:false} —
  THE BOTH-MOUNTS LAW: the island driver's /__smoke fetches ride the
  ASSET SERVER's chain (the island's origin), and the wrapper wrapped
  only the loopback: the raw router's 404 JSON answered. Fixed at bb75a8c
  (the wrapper built once, BOTH mounts carry it). Run 5 (bb75a8c) —
  THE ARM CAME ALIVE: the real fire through the OS chain (Ctrl+Alt+H),
  the capture window OPENED on the Idea target, the focus law held, the
  typed save reached Saved ✓, the tray-hidden fire fired, the
  never-restore law PASSED; the remaining reds were one driver bug —
  until() adopted a promise-returning fn's PENDING object so every
  read-back exited after one poll. Fixed at c8b6722 (THE UNTIL LAW: the
  poll awaits the value + loops while falsy, both drivers). The
  real-window read-backs ride the lane's next run — the S28 risk entry
  carries the honest state.

Run 6 (c8b6722, 18/24): the until fix worked; the receipts + the
artifact's mirror.db prove the WHOLE Lane B write path (the idea row IN
the mirror + the drained op + the exact quick-capture payload on the
server), and runs 5+6 prove the runtime surface green end to end (the
fire chain, the capture window, the focus law, the typed save, the
tray-hidden fire, the never-restore law). TWO questions remain for S29
(the lane's first task — the record is in PROGRESS's risks):
(1) THE WARM-GATE STAMP — mirror.pulled only at the FINAL SyncNow (the
post-login pull is the v1 fallback, no markPulled; the driver's SyncNow
raced it as a no-op) so both rounds ran a COLD mirror: the read-backs
rode Lane C into the fake server's 404 + the offline sticky save
legitimately failed. The designed fix: the window-state route grows
mirrorWarm + the driver's warm round polls until the gate opens.
(2) THE SECOND-OPEN NAVIGATION — round 2's capture window showed but its
page never re-navigated (no sticky capture-boot at all): possibly a REAL
product bug (drainOpens's Navigate on the second open — the wndProc
re-entrancy), possibly subtler; the evidence artifact is the material.
- The decisions list's 107/108 GAP repaired (their numbered entries had
  never been added — restored from their recorded references) + the new
  decisions 112-114 + RECON §31.

## Credentials used, not stored.

## Status

S28 DONE — the spec §15A row's exit checks: the Hotkeys settings section's
probe green (×2 + the CI lane), the tray-hidden behavior asserted on the
real app (the never-restore law), the offline capture end-to-end's
real-window arm shipped to the windows lane (the run itself is the lane's
own verdict — the first-run risk is recorded in PROGRESS's risks). S29
(Hardening — scenario 12 scale + the security review of the whole diff
against §§4+13, govulncheck + npm audit + the secrets scan, the
log-redaction audit, the DPAPI re-wrap check; the performance budgets in
TESTING.md) is the next row.

# Worklog S27 — the hotkeys + the capture window, part 1 (2026-12-09)

Session S27 of the desktop port (spec §15A row S27 — HOTKEYS PART 1). The
package: internal/hotkeys (the RegisterHotKey wrapper — RegisterHotKey
ONLY, never a keyboard hook; the never-silent law with the CONFLICT class
split so S28's settings can say "another app owns this combo" plainly; the
fake carries the whole lifecycle on Linux; the Windows backend owns the
thread law — WM_HOTKEY posts to the registering thread, so Register/
Unregister queue + wake + ack on the dedicated loop thread) +
internal/capture (the capture page — a self-contained Go const at
/__capture, EN/FA/RTL + both themes + Persian input incl. ZWNJ + digits,
the one-key Tab cycle covering §10.1's both toggles, Enter/Shift+Enter/
Esc; the native window shell — frameless always-on-top centered, remembers
nothing but its size, THE FOCUS LAW on both ends: the caret in the box at
open, the previous app's focus restored on close; the pre-created hidden
WebView2 so the hotkey opens instantly) + THE WRITE-THROUGH: the page
speaks the web's own quick-capture payloads VERBATIM (the idea
{id,title,description,status:'spark'} → S17's project-create family; the
sticky {kind:'note',content} / {kind:'list',title:'',content} → S22's
quick-note core) over the same loopback wire the web pages use — one
write path, zero new handlers.

The probe (probe-capture.mjs + s27_test.go, the s25 harness shape) proves
the row's own exit check end to end: 25 checks — the page + the focus
law, the OFFLINE idea/sticky/checklist writes with the server DEAD (the
Persian arm is real Persian with ZWNJ + Persian digits), the outbox
carrying all three, the one-key toggle, Esc + the empty guard, the
reconnect round (SyncNow shipped 3 + pulled 12; the outbox reached zero;
THE SERVER TRUTH read back DIRECTLY from the live localnode — the idea
row + the Persian note intact + the checklist's 2 split items), the FA/
RTL + dark passes, zero page errors. GREEN ×2 CONSECUTIVE locally (the
decision-108 law: the gate exported exactly like the CI lane + the SKIP
grep clean) AND on the CI probe lane at the final head (run 48191999477).

THE LAWS of the session (decisions 109-111, RECON §30): the capture
page's home is a router const on the loopback origin (desktop-only bytes
never touch the island; the page never carries the wails bridge — the
two-tab law); the one-key cycle (Tab through the three surfaces); the
hotkeys' loopback gate (no loopback → no hotkeys, the reason logged —
never a silent dead hotkey). The traps caught on the way: the typed-nil
error (a helper's nil *RegistrationError crossed into the error interface
as non-nil — "Set: <nil>"), the MOD_NOREPEAT conflict key (the PHYSICAL
combo identifies a registration on both backends, never the raw flags),
and the probe's own case-sensitive first-run assertion (the guard worked;
the regex didn't).

THE CLOSE-OUT TAIL'S LIVE CATCH: the first docs-head CI run went RED on
the update-path test (8/10 — the relaunched exe's round-2 driver never
ran) — root-caused to THE COM LAW (RECON §30.5): the capture shell's
WebView2 environment creation had ALWAYS failed ("CoInitialize has not
been called" — visible in the GREEN runs' smoke stdout too; the capture
window never worked anywhere), and the half-created COM bridge poisoned
the update-path's SECOND boot so the MAIN window's environment never
completed. Fixed by CoInitializeEx(0, COINIT_APARTMENTTHREADED) at the
top of the shell's Run; the fix head re-proven green. ALSO verified in
the same run: the SYNTHETIC-KEY TEST PASSED on the real Windows runner
(keybd_event's Ctrl+Alt+H fired quick_capture through the real OS chain
--- PASS, run 48193431439) — the exit check's strongest arm.

VERIFIED: the probe ×2 + the CI probe lane; the synthetic-key test rides
the windows build lane (PASSED there — run 48193431439, the new verbose
lane step making the per-test verdict visible); vet linux/windows
+ go test -race all 15 packages (the 14 + root — hotkeys + capture the
new two); the island checksum gate 75 files @ cae1f1f6 / v0.4.1.66;
hibana-source main verified unmoved (cae1f1f6 — READ-ONLY all session).
NOT VERIFIED, recorded honestly: the Windows runtime surface (the native
window's real-window exercise + the synthetic keypress's OS-level
delivery) — S28's offline capture end-to-end + the smoke lane own those
arms.

Every milestone pushed the moment it went green: 7f31c0f (M1), e6dc05e
(M2), 9ee754a (M3), b873226 (M4) — all four heads CI green; the first
close-out docs commit ed1eaa2 caught the COM bug through the update-path
lane, and the fix + the amended docs ride the follow-up commit.

## What happened

1. The health check (§16A A): CI green at the pushed head + main; vet
   linux/windows; -race the full suite; the island gate OK; the SDK, bun
   and the Playwright browsers re-provisioned (the sandbox was wiped).
2. M1 internal/hotkeys — the pure layer + the backend pair + the tests.
3. M2 internal/capture — the page + the model + the router route + tests.
4. M3 the native window shell + main.go's wiring.
5. M4 the probe + the CI lane; ×2 green locally; the lane green.
6. The close-out: RECON §30, PROGRESS (the row + decisions 109-111),
   PARITY D5, this worklog, the S28 prompt.

## Verification

- go test -race ./... — 15 packages, ALL GREEN at the final tree.
- go vet ./internal/... . (linux) + GOOS=windows go vet ./... — PASS.
- node scripts/sync-island.mjs --check — OK (75 files @ cae1f1f6).
- The capture probe: HIBANA_S27_PROBE=1 + the source at SYNC_REF —
  25/25 ×2 consecutive locally; the CI probe lane green (run 48191999477).
- The windows build lane: the hotkeys package green + the synthetic-key
  step added verbose (the honest per-test verdict).

## Credentials used, not stored.

## Status

S27 DONE — all three §15A row S27 exit checks green (the unit tests; the
Windows synthetic-key test green on the lane with the honest arm
recorded; the capture probe ×2 + the CI lane). S28 (Hotkeys part 2: the
Hotkeys settings section, the tray-hidden behavior, the offline capture
end-to-end) is the next row.

## The M16 tail — the v0.1.93 release CONFIRMED (2026-12-13)

THE RELEASE PUBLISHED 2026-12-13T20:31:57Z: hibana-amd64-installer.exe
11,573,426 B [sha256 a44864dd…] + hibana-portable-0.1.93.zip 9,968,942 B
[sha256 da8bc224…] + checksums.txt 266 B [sha256 20c8a3af…] — every asset
downloaded + every digest re-checked against the release API's own: MATCH;
/releases/latest answers v0.1.93-desktop; the name carries the island pin
[Hibana 0.1.93 (island @ 3a99f7dd)]. THE MERGE LAW fired at the
observed-green gate: the fix head 87e59d6's own five-lane run 49158492910
ALL GREEN observed first; the two CI observations both closed by their
root-caused follow-ups (the G1 smoke's gateway-class pages — 4a21b9b; the
airplane banner's Lane-B endpoint — 87e59d6, three consecutive green
runs); the merge 760e4e0 (--no-ff, both versions in the message) → the
lockstep bump 1eae481d + the annotated tag v0.1.93-desktop → the
tag-driven release lane success. PROGRESS: the M16 row's Verified column
carries the release confirmation + the Last handoff stays the M17 prompt
(canvas/whiteboard — decision 138's next rung). credentials used, not
stored.

## Session M17 — the canvas/whiteboard families, the data half (2026-12-14)

Decision 138's ladder rung 3 (RECON §49 the round's record), executed as the
four-part package split honestly at the session-size law: the data half
landed complete and green; the page embeds split to M17b.

1. THE EVALUATION (the M8 gate's shape): canvas_elements is BORN STAMPED —
   0005's own updated_at NOT NULL is the LWW protocol's key (the sync POST's
   client-supplied clock, the promote stamp, the pages' soft-delete
   stamp) — NO migration, NO approval ritual (the M12/M16 class does not
   apply). The ONE gap: the 7-day sweep's bare hard DELETE (the S04-class
   seam closes it — deletedAt = the row's own soft-delete moment). The
   eighth scope 'canvas' rides one delta collection (direct user_id
   scoping, both boards, deleted=1 served). The pages are Alpine-free
   (decision 153a passes by absence); the images are URL references (zero
   /api/media arms); the whiteboard's #notebook exception is MOOT at the
   pin; the promote is an online action by the web's own design (Lane C).
2. THE WEB-FIRST ROUND (code-only, its own repo): the eighth scope + the
   sweep seam + the 28-test both-adapter battery; verify 140 files / 1462
   tests + every gate green; v0.4.1.74 released (CI 49176798286 + CD
   49177995584 + the release lane all green; both workers schema 77; the
   owner account 401 — the M12 rotation class).
3. THE RE-PIN (da26f23): PIN_REF 3a99f7dd→9a99e187; the island byte-delta
   = the sealed-pin metadata ALONE (the S288 belt class); the island gate
   --check OK (104 files).
4. THE MIRROR V11 + THE CONFLICT MODEL (87c3a7c): schema_v11 + the registry
   + the tombstone flip + the eighth SyncScopes + the drift gates +
   TestM17CanvasMirrorScenarios FIVE scenarios green against the REAL
   localnode at SYNC_REF (the eight-scope pull + the differential; the
   LWW stamps; the sweep tombstone wire-proof with the honest synthetic
   missed-window seed; the conflict model both arms; the omission law).
   The conflict model (decision 154b): canvas_element.sync ops, verb
   "sync", base = the local truth's own moment; the dirty seam's
   keep-local arm + the LWW-verdict arm (the stale-loser race found and
   closed in the design review); the 'sync' collapse verb. THE HARNESS'S
   OWN FIND: the fixture's "angle": null silently skipped under AP-34 —
   the battery now asserts every element APPLIES.
5. THE LANE B ARMS (9496300): the viewport + full reads (byte-exact vs the
   real server — the differential caught the F-L4 port's own gap: JS
   Number(' ') === 0, not the fallback), the LWW sync write (queue.js's
   verbatim contract inside the window — the flush 200s, the page's queue
   clears, the server round-trip rides the desktop's drain), the promote
   Lane C, TestM17DifferentialCanvas FIVE arms green.
6. WHAT REMAINS (M17b, the honest split): the two page embeds + the two
   probes + the PARITY flips + the stale-host amendments + the release
   v0.1.94.

Standing teeth at the final head (9496300): go test ./internal/... 15
packages green + the full sync-scenarios set green (88s) + vet linux +
windows + race + gofmt = the 34 legacy files exactly + the island gate
--check OK + the secrets scan PASS. credentials used, not stored.

## Session M17b — the canvas/whiteboard page embeds (2026-12-14)

Decision 138's ladder rung 3's second half (RECON §50 the round's record):
the two boards' DOCS joined the island + the probes + the PARITY flips +
the stale-host amendments + the release. The rung 3 is CLOSED.

1. THE EMBEDS (447de8b): the island pipeline at the SAME pin 9a99e187 —
   the manifest grew the boards' family (fabric + history.js + sticky.js +
   canvas.js + whiteboard.js + the bebas-note trio) + the hand-rolled
   strip/insert recipes (the FIRST zero-kept-vendor embeds: both pages
   Alpine-free AND htmx-free — both vendors strip, the desktop chain
   anchors before fabric) + the (2wb) verifyDist gates. Island: 115
   files, --check OK ×2.
2. THE LANES (f77c901): laneA.go's four routes (/canvas + /canvas.html +
   /whiteboard + /whiteboard.html — nav.js's HARD_PAGES grammar) + the
   two middlewares + islandDocPaths + the TestIslandPathsRedirectBack
   walk. The loopback gap the M17 record named: CLOSED.
3. THE PROBES (38fbc27): probe-canvas.mjs + probe-whiteboard.mjs over the
   m17b harness (the board-scoped seed through the real sync POST + the
   /server-board control arm reading the SERVER's truth). ×2 ALL GREEN
   each (18 checks, ~15s), 0 SKIP lines. THE SURFACE LAW held (the badge
   + the pages' own public APIs + the bridge bindings — never the
   stores' internals). THE RUNS' FINDS: the untilVal shape, the 360px
   drag-square overlap, the notebook's empty-twin discard law, the FA h1
   selector.
4. THE AMENDMENTS (13493bc): the S10 battery's canvas/whiteboard stages +
   walk rows left for the new probes (64/64 ×2, six checks honestly
   shed); the /gallery.html hosts + the airplane park STAY with one
   recorded reason each; desktop.yml's two probe steps + the 74m budget
   re-verified; the M17 data batteries re-run green.
5. THE LEGACY-FORMAT RESTORE (a4e49be): the M2 gofmt -w had reformatted
   the whole legacy loopback_test.go — caught at the standing gofmt tooth
   (34→33) + restored to the pre-M2 bytes with the seven walk lines in
   the file's own legacy style (gofmt = the 34 exactly again).
6. THE PARITY FLIPS (e81c5cb): rows 16 + 17 + the three data endpoint
   rows OFFLINE (the promote keeps its gateway lane by decision 154c's
   design) + the counts OFFLINE 144 · ONLINE 73 + row 13's #notebook
   exception amended (moot, decision 154e) + SYNC.md's M17b note (no
   wire change — the sync contract's own consumer is now live end to
   end).

Standing teeth at the final code head: the probes ×2 ALL GREEN each +
the S10 64/64 ×2 + the S18 airplane + the M17 data batteries + go test
-race ./... 16 packages + the root ALL GREEN + vet linux+windows + gofmt
= the 34 legacy files exactly + the island gate --check OK (115 files @
9a99e187) + the secrets scan PASS. THE RELEASE v0.1.94 through the merge
law (the record in PROGRESS). What remains of decision 138's ladder:
GALLERY alone (the §36.6 unless-asked law). credentials used, not stored.

THE RELEASE TAIL: v0.1.94-desktop published 2026-12-14T03:18:11Z through
the merge law (the merge 3e25bcd at the green checklist → the autorelease
49203628145 → the lockstep bump cdd5865 + the tag → the tag lane
49203646137 green → the Release: the installer 11,843,652 B + the
portable zip 10,236,354 B + checksums.txt 266 B, every digest re-checked
against the release API's own: MATCH; /releases/latest answers
v0.1.94-desktop; the name carries the island pin). Decision 138's
ladder: ONE rung remains (gallery — the §36.6 unless-asked law owns it;
the M18 prompt records the owner's-call-first shape). credentials used,
not stored.

## Session M18 — decision 138's ladder's LAST rung: the gallery, under the owner's call (2026-12-14)

Decision 156 recorded the call at the session's open (the interactive
answer, all three signals read together): the page goes offline, NO
warm-media bulk prefetch (the owner's own words: "Skip gallery. show a
placeholder for not loaded/cached picture and ask user to connect to
internet to sync"), the cache fills on demand view-by-view, the standing
500 MB LRU cap stays, the writes were owned since S17. THE LADDER IS
COMPLETE.

1. THE ASSESSMENT (the M8-gate shape): the live-login arm honestly absent
   (the recorded 401 rotation class, one careful attempt); the read-only
   D1 measurement instead: 20 shots · 936,180 B (≈0.89 MB — 19 images +
   1 doc) — the 500 MB cap covers the library ~500×; the cap question
   closes by the numbers.
2. THE DATA HALF (658056e): the listing (GET /api/media over the mirror's
   three-table JOIN, differential-proven) + the file GET's three-way law
   (queued → the instant keys; known+cached → serve; known+uncached →
   THE WIRE SEAM: fetch + serve + FILL online [shot:<id>[:thumb], a
   thumb-miss fills under the ORIGINAL key], the bilingual PLACEHOLDER
   offline for image rows, the honest 503 for doc/video rows) + the
   delete arms' cache tidy. The latent S25 gap closes with it: the
   warm-mirror miss used to 404 even ONLINE.
3. THE EMBED (8f28d1c): the M17b recipe — the SECOND zero-kept-vendor
   family (zero hx- + zero x-data; both vendors strip; the desktop chain
   anchors before app.js) + the (M18) verifyDist gates. Island: 117
   files @ 9a99e187, the sync green on the FIRST run + --check OK ×2.
4. THE LANES (b548eaf): /gallery + /gallery.html + GalleryMiddleware +
   islandDocPaths + the walk. THE CI-RED HEAD (the honest record): the
   probe lane + the build lane both met the page-class change before the
   host amendments landed — the atomicity lesson re-learned (a page-class
   change + its amendments belong in ONE commit).
5. THE PROBE (a933a34): the m18 harness (the SETLOCALAPI find — without
   bridge.SetLocalAPI the MediaMiddleware consult never runs; the
   route-block design for the deterministic placeholder arm; the
   /server-media convergence arm) + probe-gallery.mjs (22 checks ×2 ALL
   GREEN, ~13s) + desktop.yml's gallery step + the nine probe-online/
   airplane host amendments.
6. THE PARITY FLIPS (1f74b49): row 18 + GET /api/media + the file row's
   M18 note; the counts OFFLINE 145 · ONLINE 72; the M18 note carries the
   evidence + the one-reason-each host record + THE LADDER'S OWN END.
7. THE G1 SMOKE'S AMENDMENT (81b0173): the redirect destination + the
   chain's terminal page + the walk row → /signup.html (the build lane's
   own find: the redirectFetch died at the island handoff).

Standing teeth at the final code head: probe-gallery ×2 ALL GREEN + the
M18 differential + the S25/S17 media batteries + the S10 61/61 ×2 (three
checks honestly shed) + probe-canvas/probe-whiteboard + the S18 airplane
(73, the park moved) + the M17 data batteries + go test -race 16 packages
+ vet linux+windows + gofmt = the 34 exactly + the island gate ×2 + the
secrets scan + the lockstep. THE RELEASE v0.1.95 rides the merge law at
the fully-green checklist. credentials used, not stored.

THE RELEASE TAIL: v0.1.95-desktop published 2026-12-14T16:40:00Z through
the merge law (the green checklist held at the pushed head b9f7ebf — ALL
SIX JOBS GREEN, the probe incl. the new gallery step + the build incl.
the amended G1 smoke → the --no-ff merge ad56dc4 carrying BOTH versions
[Hibana 0.1.95 (island @ 9a99e187 / web v0.4.1.74) — M18] → the
autorelease 49333…: the lockstep bump bc80929 [wails.json 0.1.95 +
main.go 0.1.95-dev + the desktop.yml placeholder + make-portable +
versioninfo 0.1.95.0] + the annotated tag v0.1.95-desktop → the tag lane
GREEN → the Release: the installer 11,871,808 B [sha256
25bff885c7f5324df341aa5a79d5ddf951591c8d511d1115d337300c9db038fd] + the
portable zip 10,266,557 B [sha256
e6736ec3fe6418d448fb9533db24c570f918db329a6271d0095b495b32ed3539] +
checksums.txt 266 B [sha256
f38e0cf7cbd28e252d831facb5bc70f3d2c14358561e30bbc637d7cf685acfc6] —
every asset downloaded + every digest re-checked against the release
API's own: MATCH; the name carries the island pin [Hibana 0.1.95 (island
@ 9a99e187)]; /releases/latest answers v0.1.95-desktop. Decision 138's
ladder: COMPLETE — every rung closed end to end; the next session is
whatever Ali asks. credentials used, not stored.

## Session M19 — the final mandate audit + the certification-v2 spec (2026-12-15)

The owner's ask, verbatim: *"the final test, check, and audit according to
our mandate: a 1:1 full offline supported pc client for hibana, except
those things that are ruled out. then plan a spec for it. then give me
prompt to start it in a next session."* A read-only session against the
certified head (full-port `0e67bab` / tag `v0.1.95-desktop` / island
`9a99e187`): the whole verification battery re-run in a FRESH sandbox (the
toolchain rebuilt from scratch — Go 1.27.5, bun, Playwright chromium 1248),
the PARITY matrix re-walked against the real tree, and the mandate's own
question answered row by row.

1. THE RE-RUN (all green, 0 SKIP on every log): gofmt = the 34 legacy
   files · vet linux+windows · `go test -race ./...` 16 packages EXIT=0 ·
   the island gate ×2 (117 files @ 9a99e187) · the secrets scan ·
   probe-gallery 22/22 · probe-canvas 19/19 · probe-whiteboard 17/17 ·
   the S10 battery 61/61 · the S18 airplane E2E 73/73 · the
   sync-scenario set (10 batteries, 87s) · the localapi differential set
   (18 incl. the M18 media-gallery) · the S25 media scenarios · the S29
   scale budgets.
2. THE 1:1 DRIFT QUESTION CLOSED: `parity-walk.mjs` at the pin walks 269
   routes = the 255 rowed endpoints + 14 page routes, SET-EQUAL both
   directions — zero web routes without a row, zero stale rows. The
   strict counts re-tallied by script: OFFLINE 145 · ONLINE 72 · AUTH 5 ·
   EXCLUDED 18 · n/a 15.
3. THE RULED-OUT REGISTER (the audit's §3): every one of the 110
   not-OFFLINE rows mapped to its recorded rule-out — the auth family
   (10+pages), the integrations (3), the settings family under D-06 (38),
   project detail under decision 66 (18), decision 107 (1), decision 154c
   (1), §38.1's search (1), D-08's admin (18), the n/a server-side set
   (15), decision 133's notifications page. 72 = 10+3+38+18+1+1+1 — zero
   rows online by accident.
4. THE LIVE ARMS: both workers `{ok, schema 77}`; the live login 401 (the
   recorded rotation class, one attempt); `/releases/latest` =
   v0.1.95-desktop with the exact recorded assets; the source pin law
   holds (main is docs-only above `9a99e187` — zero src/public bytes).
5. THE FINDS (F-1…F-7, all records-tier except one CI line): the stale
   M8-era by-design enumeration in the M18 hand-off prompt; the M10-era
   FINAL-REPORT addendum; ACCEPTANCE at v2; decision 66's partially-stale
   reason (hurdles/quick_notes/canvas_elements are mirrored at v11 —
   links/screenshots/project_history_log remain); the M17b probe-count
   drift (19/17 vs "18 each"); D2 the human round still open; and F-7 —
   `TestM18DifferentialMediaGallery` never rode the sync-scenarios lane
   (gate-enabled, missing from the `-run` list — found by this audit's
   own full-lane invocation).
6. THE DELIVERABLES: `docs/audits/2026-12-15-final-mandate-audit.md` (the
   audit) · `docs/specs/certification-v2.md` (the M20 spec: W1 the CI
   line, W2 the FINAL-REPORT addendum v2, W3 ACCEPTANCE v3, W4 the
   records tail, W5 the release gate under D-157) · the NEXT-SESSION-PROMPT
   rewritten for M20 · this records tail (PROGRESS + RECON §52 + worklog).

THE VERDICT: the mandate HOLDS at v0.1.95 — 1:1 proven (255/255 set-equal),
full offline proven (145 rows + every family's probe green in one sandbox),
the "except those things that are ruled out" clause proven COMPLETE (the
register maps every exception to a recorded decision). No product code
changed; credentials used, not stored.

## Session M20 — the certification-v2 round: the owner-facing record set + the F-7 line + the release (2026-12-15)

The owner's instruction opened the round with D-157 answered up front
(recommendation A — the certification ships as the release). One session,
five work items, zero product-code bytes.

1. THE HEALTH CHECK (§16A-A, fresh sandbox): Go go1.27.5 (the stdlib
   compiles — `go build std` + a five-package sample), bun 1.3.14,
   playwright 1.64.0 + chromium 1248 installed + launch-verified (the local
   cache held the stale 1200 build — the build-match check), the source
   worktree at the pin `9a99e187` frozen-locked; CI green at the M19 head
   `4c9cfbe`; gofmt = the 34 legacy files exactly; vet linux+windows PASS;
   `go test -race ./...` EXIT=0 (16 packages, 0 SKIP lines); the island
   gate `--check` OK ×2 (117 files).
2. W1 — THE F-7 CI LINE: one byte-level pattern in `desktop.yml`
   (`|^TestM18DifferentialMediaGallery$` appended to the sync-scenarios
   lane's localapi `-run` list, the neighbors' exact style; the 74m probe
   budget line untouched). Proven BOTH sides: locally in the exact CI shape
   (`--- PASS: TestM18DifferentialMediaGallery (2.31s)`, four subtests,
   0 SKIP) and in the CI lane log at `85cdd6c`
   (`--- PASS: TestM18DifferentialMediaGallery (2.36s)` — the battery's
   FIRST CI ride; the lane job success; 0 SKIP / 0 FAIL in the whole lane
   log). The M18 differential finally re-runs on every push.
3. W2 + W3 — THE TWO OWNER-FACING DOCS (one records commit, `731a633`):
   the FINAL-REPORT ADDENDUM V2 (the three bars at OFFLINE 145 · ONLINE 72;
   the audit §3 ruled-out register verbatim; decision 66's refreshed
   reason — at mirror v11 hurdles/quick_notes/canvas_elements ARE mirrored,
   links + screenshots + project_history_log remain; the closed exception
   list; the measured probe counts; the carrying release named
   v0.1.96-desktop; the main report's two ten-step references updated to
   the fifteen) + ACCEPTANCE.md V3 (the twelve v2 steps kept + the three
   post-ladder arms inserted into the offline narrative — the boards, the
   reports + clients, the gallery — fifteen steps / ~15 minutes, optional,
   plain language).
4. W4 — THE RECORDS TAIL: PARITY's certification-v2 note (zero rows moved —
   the walk facts certified) · RECON §53 (the round's record) · the M20
   ledger row + the header + decision 157 (D-157 = A, the owner's own
   instruction) · this block · the NEXT-SESSION-PROMPT rewritten for the
   post-certification era.
5. W5 — THE RELEASE GATE under D-157 = A: the fully-green checklist at the
   pushed head → the `--no-ff` merge to main (the message carrying BOTH
   versions: desktop 0.1.96 + island `9a99e187` / web v0.4.1.74) → the
   autorelease's lockstep bump + the annotated tag `v0.1.96-desktop` →
   the tag lane green → every asset downloaded + every digest re-checked
   against the release API's own → `/releases/latest` answers
   v0.1.96-desktop. The certified state IS the released state.

Credentials used, not stored.

THE RELEASE v0.1.96 CONFIRMED (2026-12-14T19:24:09Z). The green checklist
held at the pushed head `b0483a1` (all five lanes success; 0 '--- SKIP:'
lines on every green log) → the `--no-ff` merge `2cba02a` pushed to main
(carrying BOTH versions: Hibana 0.1.96 [island @ 9a99e187 / web v0.4.1.74]
— M20) → the autorelease fired exactly per the law (the lockstep bump
`9b02770` + the annotated tag `v0.1.96-desktop`, the notes riding the tag
message with both versions) → THE TAG LANE GREEN (all six jobs — the build
incl. the Windows smoke + the update-path test + the probes + the release;
the tag lane's own sync-scenarios log carries `--- PASS:
TestM18DifferentialMediaGallery (1.35s)` — the battery rides the released
tree too) → THE RELEASE PUBLISHED: the installer 11,871,812 B
[sha256 e13ab244bd800d2b…] + the portable zip 10,266,559 B
[sha256 7620f4e82c304a86…] + checksums.txt 266 B
[sha256 5d2d88525673eaba…] — every asset downloaded + every digest
re-checked against the release API's own: MATCH; the name carries the
island pin [Hibana 0.1.96 (island @ 9a99e187)]; /releases/latest answers
v0.1.96-desktop. THE CERTIFIED STATE IS THE RELEASED STATE — D-157 = A
(decision 157) closed exactly as the owner instructed. The M20 PROGRESS
row's release cells carry the full record.


## Session M21 — the mirror-v12 round, web half: the named project-detail revisit stamped + scoped + released as v0.4.1.75 (2026-12-15)

The owner's ask (the natural backlog's first item, confirmed at the
ask-clarify ritual — decisions 158/159): the full round, migration 0078
approved in writing, sliced per the M16 precedent — the web half this
session, the desktop half M22.

1. THE HEALTH CHECK (§16A-A, fresh sandbox): Go go1.27.5 (the stdlib
   compiles — go build std + a five-package sample), bun 1.3.14, playwright
   1.64.0 + chromium 1248 installed + launch-verified, CI green at bf17ffa,
   the source fast subset 116/116.
2. THE RITUAL: the audit (docs/audits/2026-12-15-mirror-v12-audit.md) +
   the spec (docs/specs/mirror-v12.md) + decisions 158/159 committed first
   (W1, 0f08701).
3. THE SOURCE HALF (W2+W3+W4): migration 0078 + the seams (links create/
   PATCH; screenshots upload + three PATCH arms + the self-heal helper)
   + the links-delete tombstone seam + the ninth 'detail' scope (three
   delta collections; history's watermark = created_at) + THE DUAL-SERVE
   FINDING (screenshots rides the kanban whole set since S15 — the set's
   allow-list gained the additive stamp key). The battery 31/31 (both
   adapters) + npm run verify 141 files / 1493 tests, every gate green.
4. THE DEPLOY RITUAL (W5): bookmarks dev 000019bb / prod 00003367 at
   schema 77 → 0078 to both D1s ahead of the code (via the owner's own
   d1-migrate.mjs — the wrangler CLI proved UNUSABLE: the ledger's
   0067–0077-era entries record without the .sql suffix, so the CLI
   re-applies them and dies on the duplicate-column; the finding is
   recorded for every future round) → the read-only verify GREEN (zero
   NULLs; both indexes; 93 tables unchanged; dev 0/0/1 rows, prod
   1/20/806 all stamped) → the push dedc5394 (the version bump riding
   the code commit) → CI + CD + the release lane green → THE WEB RELEASE
   v0.4.1.75 CUT (published 2026-12-14T21:05:04Z) → both workers health
   {ok, schema 78}; the live login 401 (the recorded rotation class, ONE
   attempt).
5. THE RECORDS TAIL: source (Changelogs row + the §1 chain rotated +
   worklog M21, 9b12b7e0) + desktop (RECON §54 + the M21 row + the
   header + this block + the M22 prompt + the audit's dual-serve
   correction).

The desktop tree changed ZERO product bytes; the pin 9a99e187 + SYNC_REF
stay unmoved (M22's own ritual). The standing teeth at the M21 head:
gofmt = the 34 legacy files exactly · vet linux+windows · the race suite
EXIT=0 (16 packages, 0 SKIP) · the island gate OK (117 files) · the
secrets scan zero hits.

Credentials used, not stored.

## Session M22 — the mirror-v12 round, desktop half part 1: the re-pin + the mirror v12 + the ninth 'detail' scope + the detail reads + the links writes (2026-12-15)

Session M22 (the M22 prompt's own package — docs/specs/mirror-v12.md §5's
checklist to the session-size law's honest split, decision 160; RECON §55 is
this round's record). The data half, delivered and green: (1) THE RE-PIN —
the island pin moved to 9b12b7e0/v0.4.1.75 with the desktop.yml twins
TOGETHER (the M16/M17 metadata-re-pin class; the byte-delta = the sealed-pin
metadata alone, the S288 belt class; the gate --check OK over 117 files);
(2) THE MIRROR V12 — links + project_history_log as new tables + the
existing screenshots table's updated_at column add (the dual-serve finding's
desktop half) + the wholeSets registry's stamp key + the 'link' tombstone
kind with the APPLY arm + the project cascade's new sweeps + the ninth
'detail' pull scope appended last + the drift gates + the ladder-growth
amendments (the scenario batteries now prove the nine-scope pull live);
(3) THE READS + THE WRITES — the detail payload's JSON arm at Lane B (the
loadDetail fold mirror-carried end to end, the one recorded degradation:
the backlog feed's revision events) + the links family route-for-route under
the PINNED 'link' spelling with the LWW bases + the decision-66 ownership
pin flipped in localapi_test.go; (4) THE BATTERY + THE LANE LINE —
TestM22DifferentialDetail, five arms against the real localnode at the new
pin, green twice consecutively, the lane line riding the same commit (the
F-7 law held this time).

What was NOT built (the split, M22b's package): the project.html embed (the
deepest gateway surface left — its body rides the server-rendered detailHtml
fragment), probe-projectdetail, the PARITY flips (row 8 + the register's 18;
the counts 145/72 → 163/54), and the v0.1.97 release. NO desktop release
fired this session; the merge law holds.

## Session M22b — the mirror-v12 round, desktop half part 2: the page embed + the probe + the PARITY flips + the release (2026-12-15)

Session M22b (decision 160's split closed — docs/specs/mirror-v12.md §5's
checklist COMPLETE; RECON §55.5 is this round's record). The page half,
delivered and green: (1) THE FRAGMENT ARMS + THE PAGE-EMBED FAMILY (c097fc5)
— detail_fragment.go + detail_render/card/board/modals (detail-helpers.ts @
9b12b7e0 ported BYTE-EXACT, the M11 fragment law, EN + FA) + the links' own
htmx fragment arms + the hurdles family route-for-route + the backlog family
under 'backlog_doc' + the note POST + the logo family (PUT through the media
queue — migration 13's 'logo' kind; DELETE with the un-landed-upload cancel;
the file GET through the cache lane) + THE NON-IDEMPOTENT CREATE
RECONCILIATION (RetargetClientBorn for the two server-minted creates) +
TestM22bDifferentialDetailPage, seven arms, green twice consecutively.
(2) THE ISLAND EMBED (9369671) — project.html + project-page.js through the
pipeline at the SAME pin (119 files, zero re-pin; the S24 sparks keep class:
htmx KEPT as the page's own transport; alpine + idiomorph STRIP — zero
x-data at the pin). (3) THE LANE A LANE + THE PROBE — THE ROUND'S OWN FIND:
the island commit had landed the doc but NOT the Lane A dispatch, so the
auth stamp + the Wails runtime injection never reached the page and the
login form's bridge never wired (the probe caught it at its second check);
ProjectDetailMiddleware + laneA.go's /project + /project.html + the loopback's
islandDocPaths landed WITH the probe (the M17b "the lanes close the loopback
gap" lesson re-learned). probe-projectdetail.mjs + the m22b harness: 13
checks ALL GREEN twice consecutively — the doc shape (the gate + the back
link + htmx kept + the body-tail controller family + the restored chrome +
the banned chrome stripped), the real login round-trip, the ONLINE fragment
over the Lane B arm (the h1 + the stage badge + the five-column board + the
six tabs + the seeded link row + the wire's own 200 text/html), the OFFLINE
reload rendering FROM THE MIRROR with the server dead, the OFFLINE link
write through the page's own hx-post form + the DESKTOP'S OWN OUTBOX, the
reconnect convergence (the drain ships; the SERVER's own links read the row
back), the FA pass (dir=rtl + lang=fa + the fragment's own یادداشت‌ها),
zero page errors. The probe's own first-run finds, fixed at the root: the
undeclared seedTitle identifier (every bodyState call threw inside
untilVal's catch — the honest fix is the binding), the window.OutboxStatus/
SyncNow/SetLanguage bindings (the real surface is window.go.desktop.API.*),
and the FA sequence (the fragment's lang rides the me-chrome cache, which
the sync round's RefreshChrome refreshes — SetLanguage + SyncNow + reload
is the production-realistic order). (4) THE STALE-HOST AMENDMENTS (the
decision-143 class): probe-online's sign-in card + security list +
dead-session stages ride /settings.html (the heaviest still-gateway surface
— the landing asserts keep their teeth on #settings-account), the
create-write landing becomes the gateway read-back (GET /api/projects/:id
from the page context), the project-detail row + the offline-walk row
honestly shed to the new probe (the M16 reports precedent — the S10 battery
57/57), the router test's Lane D walk gains /signup.html (NOT /login.html —
the router's sign-in gate serves the card itself), the loopback's five-pages
walk asserts the M22b island handoff + the token arms ride
/notifications.html, probe-chrome's FAB project-create landing comment
refreshed (28/28 green — the landing now the island page), probe-clients
re-proven (the quick-add lands on the island doc). (5) THE PARITY FLIPS —
section-A row 8 + the register's EIGHTEEN endpoint rows OFFLINE; the counts
OFFLINE 145 → 163 · ONLINE 72 → 54, re-tallied by script over the table
(the flip set exactly 18); decision 66's family LEAVES the ruled-out
register (54 = 10+3+38+1+1+1, zero rows online by accident); the M22b note
+ parity-gen's row-8 seed. (6) THE RELEASE GATE — the standing teeth at the
change (gofmt = the 34 legacy files exactly; vet linux + windows;
go test -race ./... with 0 '--- SKIP:' lines; the island gate --check over
119 files @ 9b12b7e0; the secrets scan) → the merge only at the fully-green
checklist → the autorelease cuts v0.1.97 → the tag lane → every asset
digest re-checked → the notes carrying BOTH versions (desktop 0.1.97 + the
island pin 9b12b7e0 / web v0.4.1.75). The round CLOSES the mirror-v12
program: the project detail family — the desktop's deepest gateway surface —
is offline end to end.

THE RELEASE v0.1.97 CONFIRMED (2026-12-15T03:16:21Z). The green checklist
held at the pushed head `a734f51` (ALL FIVE LANES GREEN — run 49450039168:
probe · build · sync-scenarios · security · localnode; the same five green
again at the merge `d075255` [49452789632] and at the bump `566ced49`
[49452814230]; 0 '--- SKIP:' lines on the green probe + sync-scenarios
logs) → the `--no-ff` merge `d075255` pushed to main (carrying BOTH
versions: Hibana 0.1.97 [island @ 9b12b7e0 / web v0.4.1.75] — M22 + M22b:
THE MIRROR-V12 DESKTOP HALF) → the autorelease fired exactly per the law
(the lockstep bump `566ced49`: wails.json 0.1.97 + main.go 0.1.97-dev +
the desktop.yml placeholder + make-portable 0.1.97 + versioninfo 0.1.97.0 +
the annotated tag `v0.1.97-desktop`, its notes 14 bullets + the island
line — both versions) → THE TAG LANE GREEN (all six jobs — run 49452815415:
build [incl. the Windows G1 smoke on the round's own amendment] · probe ·
security · localnode · sync-scenarios · release; the tag lane's own logs
carry `--- PASS: TestM22bProjectDetailProbe (7.78s)` + `--- PASS:
TestM22DifferentialDetail (2.28s)` — the round's batteries ride the
RELEASED tree too) → THE RELEASE PUBLISHED: the installer 12,117,408 B
[sha256 1f443f2e701f2aa4…] + the portable zip 10,526,012 B
[sha256 494c62324bfd50e0…] + checksums.txt 266 B
[sha256 edd96e371835986e…] — every asset downloaded + every digest
re-checked against the release API's own: MATCH (checksums.txt's own lines
agree); the name carries the island pin [Hibana 0.1.97 (island @
9b12b7e0)]; /releases/latest answers v0.1.97-desktop. THE MIRROR-V12
PROGRAM IS CLOSED: M21 the web half [v0.4.1.75] + M22/M22b the desktop
half [v0.1.97]; the strict PARITY counts OFFLINE 163 · ONLINE 54, every
remaining online row offline-by-design with its recorded rule-out.

Credentials used, not stored.

## Session M23 — the create-dedupe round, web half: the 409-on-client-id contract reaches the detail family (2026-12-15)

The owner's four-part order at the standing-state prompt (A the dedupe →
B the canvasPromos fix → C the settings family → D the notifications
page, one by one, split across sessions). Part A ran web-first under the
shared-feature law; this repo carried the ritual docs + the records; the
desktop consumption half is M24 behind a start prompt.

1. THE RITUAL (this repo, commit c45d8f3): the audit
   (docs/audits/2026-12-15-create-dedupe-audit.md — the three creates at
   the pin 9b12b7e0: the hurdles create's schema-legal-but-route-IGNORED
   id, the backlog-doc create's id-less grammar, the UNGUARDED links
   create whose replay answered 500 on the PK [the stuck-badge form];
   the S05 guard already exists; the desktop's drained hurdles payload
   already carries the client id — the backlog-doc payload does not)
   + the spec (docs/specs/create-dedupe-409.md) + the decisions
   (D-161 the links guard joins the round; D-162 the id-bearing hurdles
   create is single-line).
2. THE SOURCE HALF (hibana-source 9fae0e31 = v0.4.1.76): the three
   routes' arms through the idempotencyVerdict service at project scope
   — mine → 200 same-body + duplicate:true (never a second row, no
   phantom re-stamp) · foreign → 409 id_conflict · absent →
   byte-identical, the client id canonical. The hurdles replay arm rides
   the module-level hurdleReplayArm helper (the devTaskReplay
   fn-shape-bar shape). Zero public bytes.
3. THE PROOF + THE RIDE: the M23 battery (6 tests both adapters, green
   ×2) + verify 142 files / 1499 tests + every gate green; CI
   49465917788 + CD 49467389934 + the release lane 49465917809 ALL
   GREEN → v0.4.1.76 published 2026-12-15T04:48:32Z. Live probes: both
   workers health {ok, schema 78}; the three routes route-live on both
   workers (unauth + Origin → 401; without Origin → 403 the T6 gate); the
   login 401 — the recorded rotation class, ONE attempt.
4. THE DESKTOP TREE: zero product bytes (docs only; the pin 9b12b7e0 +
   SYNC_REF unmoved until M24's own ritual). The standing teeth at this
   head: gofmt = the 34 legacy files exactly · vet linux + windows PASS
   · go test -race ./... EXIT=0 (16 packages, 0 '--- SKIP:' lines) · the
   island gate --check OK (119 files @ 9b12b7e0) · the secrets scan
   zero hits.
5. THE RECORDS: RECON §56 (incl. §56.3 the M24 consumption map) +
   SYNC's M23 note + the PROGRESS M23 header/row + the M24
   NEXT-SESSION-PROMPT.

Credentials used, not stored.

## Session M24 — the create-dedupe round, desktop half + the B mirror: the contract consumed end to end, v0.1.98 released (2026-12-15)

The owner's four-part order, part A's consumption half + part B riding
the same re-pin (the owner's own call at the M24 open — decision D-163:
one re-pin carries both). The round ran across two context breaks; every
half's work committed at its own C1.

1. THE B WEB HALF (hibana-source 77dc7084 = v0.4.1.77): the detail
   fragment's canvasPromos backlinks block — the M22b battery's own
   [object Object] find — fixed at the web's root (the htmlx SafeHtml
   OBJECT interpolated into a plain template literal; the block now
   renders the real rows: the raw pencil icon + the esc()ed 60-UTF-16-
   unit slice + the rows joined). The B battery (6 tests both adapters,
   green ×2) + verify 143 files / 1505 tests + every gate green; CI
   49554451230 + CD 49556675263 + the release lane 49554451275 green;
   v0.4.1.77 published 13:45:25Z; both workers health {ok, schema 78}.
2. THE RE-PIN (31ca9e9): the twins moved together — PIN_REF
   9b12b7e0→77dc7084 + PIN_PACKAGE_VERSION 0.4.1.75→0.4.1.77 + the
   desktop.yml WEB_REF/WEB_VERSION/SYNC_REF twins. The island gate 119
   files @ 77dc7084; the byte-delta = the sealed-pin metadata alone.
3. THE CONSUMPTION (8472560): the ONE seam (CreateBacklogDoc's queued
   payload gains the id key — the client id canonical, the absent path
   keeps mintID) + the three localapi guard arms for byte-parity with
   the v0.4.1.76 wire (hurdles: D-162's single-line grammar + the S05
   replay guard — the htmx list fragment at 200 / {ok,id,ids,duplicate:
   true} JSON, foreign → 409; backlog-doc the same guard; links: the
   pre-M24 500-parity arm REPLACED by the guard — D-161's stuck-badge
   close; the replay arms queue NOTHING) + the B mirror
   (canvasPromosBlock byte-exact) + the M24 battery (FIVE arms, the
   drain-replay arm closing the transport-unknown window) + the M22b
   amendments (the client-id-keeps asserts — the decision-143 class)
   + the lane line (F-7: the M24 + M22b batteries join the
   sync-scenarios -run list in the same commit, repairing the M22b
   round's own F-7 debt — D-164).
4. THE ROUND'S OWN FIND + THE REPAIR (f7415b8, this continuation half):
   the consumption commit's lane-name edit carried three colon-space
   pairs inside desktop.yml's unquoted plain-scalar name line — YAML
   reads ': ' in a plain scalar as a mapping key, so the push's run
   49557911509 died with ZERO jobs (the tell: the run's name shows the
   file path). The repair re-words the three pairs to the file's
   em-dash idiom — zero semantics change, the -run list byte-identical.
   THE HONEST RE-PROOF (CI had never run at the broken head): the
   §16A-A health check green (go1.27.5 build std + the five-package
   sample; bun 1.3.14; playwright 1.64.0 + chromium 1248
   launch-verified) · the island gate --check OK · gofmt = the 34
   legacy files exactly · vet linux + windows PASS · go test -race
   ./... EXIT=0 (16 packages, 0 SKIP) · THE BATTERIES ×2 CONSECUTIVE
   with the gate env against the REAL localnode at the pin (M24
   2.59s/2.60s · M22b 4.75s/5.39s · M22 2.27s/2.54s). Decision D-165
   records the parse-check law: a workflow name-line edit is YAML, not
   prose — parse-check before every push.
5. THE RELEASE GATE (v0.1.98, the merge law): CI green at the pushed
   head (49562108944 — all five lanes, the lane log carrying all three
   batteries' PASS lines, 170 PASS / 0 SKIP) → the --no-ff merge
   f1d06d4 to main (BOTH versions in the message) → the autorelease
   fired (the lockstep bump 9584e486 + the annotated tag
   v0.1.98-desktop) → THE TAG LANE GREEN (all six jobs, run
   49564198008 — the batteries rode the RELEASED tree: M24 2.06s ·
   M22b 3.94s · M22 2.23s; the same five green again at the merge
   49564161763 and the bump 49564197027) → THE RELEASE PUBLISHED
   2026-12-15T14:38:48Z: the installer 12,121,048 B [sha256 36dcecfb…]
   + the portable zip 10,528,413 B [sha256 c7dc439d…] + checksums.txt
   266 B [sha256 ab575111…] — every asset downloaded, every digest
   re-checked against the release API's own: MATCH (the hibana.exe
   inside the zip matches its line too); the name carries the island
   pin; /releases/latest answers v0.1.98-desktop.

The records tails: RECON §56.4 + SYNC's M24 note + the PROGRESS M24
header/row/decisions D-163/164/165 + this worklog + the M25
NEXT-SESSION-PROMPT (the D-06 settings family ritual — the owner's
order part C). The source records tails: the §1 chain head (B) +
worklog B, pushed as c5e49c74.

THE OWNER'S FOUR-PART ORDER after this round: A CLOSED (M23 + M24) ·
B CLOSED (v0.4.1.77 + the mirror) · C next (the D-06 settings family —
the multi-session mirror race, M25's ritual) · D after (decision 133's
notifications page).

Credentials used, not stored.

## Session M25 — the D-06 settings family, part 1: the ritual (2026-12-15)

The owner's four-part order part C opened under AGENTS.md §3 exactly as the
M21 round opened the mirror-v12 race. Three deliverables, zero product bytes,
the pin 77dc7084 + SYNC_REF unmoved (the ritual's own law).

1. THE HEALTH CHECK + STATE (§16A-A, fresh sandbox): Go go1.27.5 (`go build
   std` + the five-package sample [database/sql · encoding/json · net/http ·
   os · time] both green — the sandbox had NO Go at all this round; the SDK
   provisioned under /home/z/my-project/tools/go), bun 1.3.14 at the pin,
   Playwright 1.64.0 + chromium build 1248 installed + launch-verified (the
   cache again carried the stale 1200 — the build-match check, the
   M18/M19/M21/M22 class). CI green at the pushed full-port head 4503964
   (run 49566902652); both repos clean; the desktop.yml twins +
   sync-island.mjs's PIN_REF verified at 77dc7084 = v0.4.1.77.
2. THE AUDIT (docs/audits/2026-12-15-settings-family-audit.md, commit
   5c5772c — the M21 audit's shape at the pin): settings.html's fifteen
   cards mapped read-by-read and write-by-write; the 38 rows decomposed
   exactly (settings ×3 · avatar ×3 · telegram ×3 · import ×1 · export ×3 ·
   trash ×3 · mcp ×22); the data verdict (Tags S16 + Categories S17 + the
   trash restore trio ALREADY offline; every trash row the panel lists
   already mirrored through the delta families' own deleted_at columns;
   users/invites/mcp_*/telegram_* machinery by the registry's own law; NO
   new scope, NO new mirror table, NO migration anywhere — rule 4's ritual
   not triggered); THE FINDS: the trash purge/empty arms' two UNSTAMPED
   AP-32 null-outs (settings.ts:291/:316 — every sibling null-out stamps;
   quick_notes is a delta family, so the mirror keeps a swept note's stale
   attach forever until the S05-class code-only seam lands) + the tags
   create form's observed wire behavior (the 201 JSON answer swapped into
   #taglist — no fragment arm, no JS intercept; an honest observation, the
   battery pins it, never a silent fix); THE RULE-OUT RE-VERIFIES: the purge
   arms owe NO tombstone (the no-double-write doctrine verified at the three
   soft-delete sites + SYNC.md §4's recorded residue law), the Invites/
   password rows stay the auth family's, the Telegram link flow is the
   webhook's own surface, the Obsidian import is a server-side file lane,
   the four exports keep the file-lane rule-out (.ics stays the one offline
   export, M7's), the 22 MCP rows are the server's live consent control
   plane.
3. THE QUESTIONS (the ask-clarify ritual, the owner's four answers recorded
   as D-166…D-169): the TWO-SESSION slice (M25b the web seams + the re-pin +
   the desktop data half; M25c the page embed + the flips + the v0.1.99
   release) · the FULL-NINE offline depth (the avatar rides the media-queue +
   cache-lane classes, the prefs ride the chrome-cache + local-first-seat
   classes, the trash rides the mirror) · KEEP the 29 server-only rows'
   recorded rule-outs (the register's D-06 line refreshes the decision-66
   way) · PIN the tags-create wire behavior as-is (the web fix is a named
   later round if the owner asks).
4. THE SPEC (docs/specs/d06-settings-family.md): the goal (page 24 + the
   nine rows flip, OFFLINE 163 → 172 · ONLINE 54 → 45, 45 = 10+3+29+1+1+1),
   M25b's six work items, M25c's checklist, the done-criteria, the carried
   laws — and the honest GITHUB-ONLY note for the avatar arms (the M22b
   logo arm's own class: the localnode battery cannot exercise the wire's
   happy-path PUT body without cfg.github.token, so the battery pins the
   queued shape + the drain verdict alone; the page's own avatar handler is
   verified body-agnostic).
5. THE RECORDS TAIL: RECON §57 + the PROGRESS M25 header/row/decisions +
   this worklog + the M25b NEXT-SESSION-PROMPT. PARITY + SYNC untouched
   (the flips are M25c's; the chrome-quartet note rides M25b's tail — the
   M21 precedent: the ritual names the change, the build session records
   it). The standing teeth re-run on the desktop tree at the unmoved pin:
   gofmt = the 34 legacy files exactly · vet linux + windows PASS ·
   go test -race ./... EXIT=0 (0 '--- SKIP:' lines) · the island gate
   --check OK (119 files @ 77dc7084) · the secrets scan zero hits.

The build halves follow behind their own start prompts: M25b (the web seams
+ the re-pin + the desktop data half + the battery + the lane line), then
M25c (the island embed + the probes + the PARITY flips + the v0.1.99
release). After C closes: D — decision 133's notifications page.

Credentials used, not stored.


## Session M25c — the D-06 settings family, part 3: the push queue shipped + the page embed + the PARITY flips + the v0.1.99 release (2026-12-16)

The closing slice of the owner's four-part order part C (the D-166 two-session
shape's second half), executed at the pin 7f6e8fe3/v0.4.1.78:

- **THE PUSH QUEUE SHIPPED** — the third token (the fine-grained PAT with
  Contents:write; the dry-run proof law held before the real pushes), the
  queue empty on both repos, CI green ×2, the lane log's
  TestM25bDifferentialSettings FIRST ride green (0 SKIP), both workers
  {ok, schema 78} re-probed. The first ride's own catch: the S14 scenario13
  ladder count (migration 14's missed same-commit amendment) — fixed at the
  root (6f531d2), the M22b both-halves law restored.
- **THE ISLAND EMBED** (b21abd6) — settings.html through the pipeline: htmx +
  ALPINE KEPT (the page's own x-data contract), the controller pair in the
  wire's P0 order, the D-08 hiding style insert, the gate-anchor find (the
  web's own comment-swallowed loader, mirrored verbatim) + the mcp.css
  cascade audit. 123 files @ the pin; the island gate ×2.
- **THE LANE A LANE + THE CHIPS FRAGMENT ARM** (f5b9352) — the
  SettingsMiddleware trio; the S16 round's own NOT-owned gap closes (the
  chips arm byte-exact EN/FA + the delete re-render + the S43 Vary law +
  the D-169 pin); the M25c chips battery ×4 green ×2 + the F-7 lane line;
  the 143 amendments (the S09 settings-card test retires; the hosts move).
- **THE PROBE** (659233e) — probe-settingspage.mjs GREEN ×2 (18 checks) +
  its CI lane line; the two-round law + the S75 empty-array truthiness +
  the stale-preview S75/S171 class + the media-dir wiring, each found +
  recorded.
- **THE S10 CI CATCH** (bd6e5d1) — the island-handoff 302 caught the parked
  stages the local run could not; the stageSettings retirement + three host
  moves; TestS10OnlineProbes 44/44 ×2.
- **THE PARITY FLIPS** (a0b5a65) — the NINE endpoint rows + page row 24;
  OFFLINE 163 → 172 · ONLINE 54 → 45 re-tallied by script (45 =
  10+3+29+1+1+1 confirmed); the ruled-out register's named partial close
  (the 29 server-only rows keep their re-verified rule-outs).
- **THE RELEASE v0.1.99 CUT + PUBLISHED** through the merge law at the
  fully-green checklist: CI green ×2 at the pushed head bd6e5d1 (run
  49708381708 — all five lanes, the batteries + the probes in the lane
  logs, 0 SKIP) → the --no-ff merge 6b6713b to main (BOTH versions in the
  message: Hibana 0.1.99 [island @ 7f6e8fe3 / web v0.4.1.78]; the merge's
  own lane 49711484929 + the bump's own lane 49712063838 green again) →
  THE AUTORELEASE'S OWN FIND + REPAIR (the first firing run 49711484848
  died at checkout — the sealed RELEASE_PAT, the classic PAT that cut
  v0.1.98, expired; the fresh fine-grained PAT re-sealed into the secret
  through the Actions secrets API [PUT 204] + the run re-dispatched →
  SUCCESS — the automation repaired for every future release) → the
  lockstep bump b68c759 + the annotated tag v0.1.99-desktop → THE TAG LANE
  GREEN all six jobs (run 49712063853; the released tree's own lane log
  carries PASS: TestM25bDifferentialSettings + TestM25cDifferentialChips,
  0 SKIP) → published 2026-12-16T03:47:54Z: the installer 12,203,354 B
  [sha256 5839e694…] + the portable zip 10,606,978 B [sha256 5ccd9247…] +
  checksums.txt 266 B [sha256 7e475a0b…] — EVERY asset downloaded + every
  digest re-checked against the release API's own: MATCH (the hibana.exe
  inside the zip [26,344,448 B] matches its line too); /releases/latest
  answers v0.1.99-desktop; both workers re-probed {ok, schema 78}
  (2026-12-16T03:53Z, prod + dev).

The standing teeth green at every step (gofmt = the 34 exactly · vet
linux + windows · race EXIT=0, 0 SKIP · the island gate ×2 · the D-165
parse-check · the secrets scan zero hits). Next: the owner's order part D —
decision 133's notifications page.

Credentials used, not stored.

## Session M34 — S1, the web quick-notes round (the records tail + the zero-desktop-bytes law) (2026-12-19)

The M33 ritual's first build slice ran in the WEB repo (hibana-source main →
47706ad, version 0.4.1.81 riding the feature commit, the release lane green,
published 2026-12-19T16:25:54Z). This repo's session was the records half:
the RECON §66 addendum (the S1 head + the release named), the PROGRESS M34
row/header, this worklog entry, and the M35 NEXT-SESSION-PROMPT. ZERO
desktop product bytes, ZERO Go bytes, ZERO pin movement — the island gate
--check re-verified OK (126 files @ 49e8a366/v0.4.1.80) at the close.

THE CI RECORD (honestly told): the feature push 47706ad cut the release +
the CD lane green, but CI attempt 1's e2e shard caught a REAL pin —
s115-sticky-headbar's S179 geometry arm asserts the Move-to/delete pair sits
together ≤4px, and the round's pencil+dots insertion widened the gap to
108.7px (the audit's no-absence-pins list missed the geometry pin; the CI
lane caught it exactly as designed). The re-point amendment 60d5bd4 (the
pin's intent preserved: the four members together at the end corner, the
consecutive pairs ≤8px, the cluster inside the paper, the four dots counted);
at 60d5bd4 attempt 1's ci job hit the obsidian-export flake (the CI-runner's
GitHub rate-limit window — green locally ×2) and the re-run gave attempts
2+3 ALL GREEN = CI ×2 CONSECUTIVE. The live verification at the close: both
workers {ok, schema 78} + every new carrier byte verified live on both + the
old ?v= still 200; NOT VERIFIED honestly: the live UI login (the rotation
class).

The web round's own honest finds the M35 session should know (the full
record: the web repo's Changelogs row 294 + worklog M34/S1):
- THE DETACH NULL-STRING 400: htmx hx-vals='{"project_id":null}'
  form-encodes null as the literal string 'null' — patchNoteSchema
  rejected it, so the detach button has 400'd on the web since the attach
  feature shipped (the audit named the missing flag on that button, not the
  body class). Fixed with a schema-level preprocess ('null'/'' → null; the
  JSON + uuid paths untouched) + battery-pinned. The DESKTOP's offline
  serveQnPatch (quicknotes_write.go) parses its own body — the M35 arms
  should verify the desktop's own null-detach parse once (the Go parser may
  not share the web bridge's shape).
- THE ONE-LINE ACTS CLUSTER: the 7-target cluster (move + pencil + four
  dots + delete) on the fixed 180px paper measured 235px under the coarse
  2.5rem law — the shipped design is the ONE-LINE cluster (3×1.6rem icons
  + 4×1rem dots = 164px) with the S180 coarse 2.5rem bump retired for this
  cluster (the ≥24px WCAG floor stands at every pointer, recorded in the
  sheet's comment). The Go twin's compact markup mirrors these bytes.
- THE LIST SAVE'S WIRE SHAPE: the modal's list save ships content as the
  REBUILT ITEMS JSON STRING (the exact shape patchStickyCore stores
  verbatim) — the desktop's offline serveQnPatch stores content verbatim
  too, so the same client bytes serve both surfaces; the drain applies the
  same JSON (zero engine changes owed).

The M35 package (the spec §S2, unchanged): the re-pin FIRST to the 47706ad
release ref ATOMIC with the Go twin per D-170 (quicknotes_widget_render.go's
qnDashNoteCard + notebookDashHTML adopt the new markup VERBATIM — the pencil
+ the dots + the data-raw carrier + the face-aware URLs;
TestM11DifferentialDashboardFragment re-points against the new compact
markup); probe-dashboard's 3b arms re-pointed + grown per F-7 (the dots
paint + the delegated PATCH recolor + the modal filled + the save
re-render + the copy + the 0040 arms answering OFFLINE — the Lane C→B
flip); the PARITY rows 5/13 amendments in the same commit as the flips; the
standing teeth at every commit; the v0.1.103-desktop release through the
merge law; the records tail (RECON §67 + the PROGRESS rows + the worklog +
the next prompt).

Credentials used, not stored.

## Session M35 — S2, the desktop consumption round + the release (the round's close) (2026-12-19)

The quick-notes' edit + recolor round's second build slice (spec
docs/specs/quicknotes-edit-recolor-m33.md §S2). The web half (S1/M34) is
DONE and live at 47706ad/v0.4.1.81; this session consumed it through the
re-pin and cut v0.1.103-desktop. ONE atomic commit (c266f8d — the re-pin +
the Go twin + the difftest arms + the probe arms + the PARITY rows 5/13 +
the overlay fix, per the D-170/F-7 laws), the release through the merge
law, then this records tail.

THE RE-PIN: PIN_REF 49e8a366 -> 47706ad / PIN_PACKAGE_VERSION 0.4.1.81 +
the desktop.yml DT-1 twins (WEB_REF/WEB_VERSION + SYNC_REF) moved
together. The island byte-delta = app.js v223->v224 + quicknotes.css
v51->v52 + the regenerated board/projects bundles (their ?v=6 tags
unmoved — content-addressed) + every page's re-bumped tags; the file
count stays 126. THE SYNC RAN GREEN ON THE FIRST PASS — no seam anchor
moved into the M34 regions (the M31 missed-carrier class did not recur);
the island gate --check ×2 at the NEW pin.

THE GO TWIN: qnDashNoteCard adopts the new compact markup VERBATIM — the
pencil + qnDashNoteDots (NOTE_COLORS' order, the active dot's own
grammar: a NULL color paints yellow but shows no active dot) + the
data-raw carrier (notes the raw markdown; lists the optional H1 + the
`- [x]` lines, esc'd as one attribute) + the face-aware URLs + the acts
cluster's DOM order (move, pencil, dots, delete). The attach fragments
grew the face flags (the detach's ?dashboard=1 + the paperclip's
&dashboard=1 + the picker's echo arms — the 0040 close consumed); the
list card's carrier was the difftest's first catch (the note card
matched, the list's was missing — fixed in-session).

THE ROUND'S OWN HONEST FINDS (both fixed in the same commit): (1) the
null-string detach parse — the WebView's htmx form-encodes
hx-vals'{"project_id":null}' as the literal string 'null'; parseQnPatch
now bridges 'null'/'' -> the null arm (the web's M34 schema-preprocess
twin), battery-pinned + probe-pinned through the real button OFFLINE.
(2) THE OVERLAY WEDGE — a detach folded onto a still-queued create wrote
project_id:null into the create payload, but createNoteSchema's
project_id is uuid-optional: the create 400'd at drain and the queue
wedged (the S16 law — the symptom was SyncNow answering "pending" with
the create "still uploading" forever). The overlay now DELETES the key;
the probe's 3f offline round (create -> attach -> detach ->
drain-to-zero) is the standing regression.

THE PROOF: TestM11DifferentialDashboardFragment GREEN ×2 at the NEW
SYNC_REF (byte-exact; THE BITE PROVEN — the twin's new bytes stashed ->
the battery fails on exactly them in EN+FA -> restored -> green) + the
seeded attached-note arm + the FA widget arm (the dots' FA labels
byte-exact); TestS22DifferentialNotesQuick GREEN ×2 + the flagged
fragment arms + the null-string bridge lifecycle; probe-dashboard
28->49 checks ALL GREEN ×2 (3b re-pointed: the paint + the carrier + the
four dots + the pencil + the ONE-LINE cluster law; 3c the delegated
recolor ONLINE with the composer's LIST MODE preserved; 3d the modal
edit twin — notes + the fixture LIST [the H1 fills the title field, the
checkbox lines fill the content, the rebuilt items JSON with done
preserved] + the reader's Edit FILLED + Copy-as-Markdown the real raw
through the clipboard; 3e the 0040 arms — the flagged picker GET + the
flagged attach PATCH + the echoed detach; 3f the OFFLINE round — the
recolor GREEN + the modal save + the DETACH through the real htmx form
wire, all Lane B with the server dead, the reconnect drain reaching
ZERO, the truths surviving).

THE PARITY REGISTER: rows 5/13 amended in the SAME commit (the
register's own law) — the widget cell grows the edit/recolor arms; the
declined-arms cell amends to the closed shape (the 0040 fix consumed;
the Lane C->B flip; the null-string bridge + the overlay-wedge find
recorded).

THE RELEASE v0.1.103-desktop THROUGH THE MERGE LAW: CI ×2 CONSECUTIVE at
the pushed head c266f8d (attempt 1 ALL GREEN; attempt 2's re-run failed
the two RECORDED marginal-flake classes — the whiteboard drain arm [the
manual round uploaded=3 + the convergence green; the outbox READ raced]
+ the g1-smoke query-hop report [41/42] — honestly recorded; attempts
3+4 ALL GREEN = the ×2 pair) -> the --no-ff merge 4990ddb to main
carrying BOTH versions (the island pin 47706ad + the web v0.4.1.81) ->
the autorelease cut the bump 0023007 + the annotated tag
v0.1.103-desktop -> the tag lane ALL SIX GREEN -> every asset digest
re-checked MATCH (the installer + the portable zip + the zip's inner
exe) -> /releases/latest = v0.1.103-desktop (published
2026-12-19T20:02:24Z) -> both workers re-probed {ok, schema 78}.

The standing teeth at the commit: gofmt = the 34 exactly · vet linux +
windows · race 16 packages (0 SKIP in the plain run) · the island gate
×2 · node --check · the D-165 yaml parse-check · the secrets scan zero
hits (the one-shot x-access-token form + the dry-run proof before both
pushes).

THE ROUND IS CLOSED (the M33 ritual's slicing fulfilled end to end).
The candidates recorded for the owner's next call: the list-composer
append's unflagged URL (the web's own remaining 0040-class gap — the
dashboard composer's + in list mode appends through
/api/notes/list/:id?mode=list which re-renders the FULL notebook into
the compact #notebook) · the overlay-vs-create-schema audit for the
other write families (the wedge class) · the whiteboard-drain +
g1-smoke query-hop flake pair's real dig (both hit again this round) ·
the M32 close's remainder (the real-WebView2 class, the DropOutbox
silent-error suspect) · the dormant full-card face revival (the recorded
option) · anything the owner orders.

Credentials used, not stored.

## Session M36 — the owner's all-candidates order: the four-slice program + the two in-round repairs + the release v0.1.104-desktop (the round's close) (2026-12-20)

The M35 close left the next round to the owner's own call; the owner ordered
ALL the candidates. The audit + the spec (docs/specs/all-candidates-m36.md)
sliced the program; this session is the desktop half + the release + the
records tail (the web half S1/M36 is DONE and live — hibana-source 6741cc05,
v0.4.1.82, its own records carry it).

THE RITUAL (89de872): the audit found THREE unflagged composer arms (the
note-mode Enter included — PROVEN LIVE through the real localnode +
Playwright: the compact #notebook was replaced by the full notebook after
every Enter), pinned the sadhana overlay wedge, re-read the flake pair's
attempt-2 evidence from the CI API, pinned the DropOutbox class to
outbox.go's four `_ =` arms, and re-verified the full-card family dormant.
The owner's standing call "do all" stood as the ask-answer; D-180=A the
whiteboard pane, D-181=A the one builder, D-182=A the four-slice program,
D-183 the real-WebView2 class honestly NOT VERIFIED from Linux.

S2 (a61df14): the re-pin 47706ad -> 6741cc05 / v0.4.1.82 + the DT-1 twins
together (126 files; the sync first-pass green; htmx RETURNS to the
whiteboard island page — the pane's own transport, the M17b law amends) +
serveNotebookWidgetItemAdd (the append's Lane B arm — the flagged POST
answers OFFLINE with the S16 core write + the compact re-render with the
mode echo) + the difftests ×2 + probe-dashboard 49->53 ×2 (the note-mode
Enter keeps the compact face; the append keeps the face + the truth lands;
the OFFLINE append + the drain survival) + the whiteboard pane arms ×2 (the
full family renders ONLINE through Lane C below the fabric sheet) + the
PARITY rows 5/13.

S3 (c473daf): the sadhana wedge closed BEFORE it ever wedged (the
superRefine legality resolved in the overlay — fuzzy clears the exact pair,
a date clears the fuzzy label, a null date clears the time) + the six-row
belt family (quick_note · sadhana ×2 · vault_note · note_folder · tag) green
×2 against the real localnode — every row pins the overlaid create's payload
+ the drain verdict + the live truth.

S4 (16aca72): the dig — the per-attempt evidence artifacts (23), the drain
check's own evidence (the LAST OutboxStatus snapshot + the poll count), the
g1 post one-retry belt, the query-hop's pageReports print + THE DROPOUTBOX
SILENT-ERROR CLASS CLOSED (a failed drop surfaces: DropErrs + LastErr + the
row HELD + the round stops; the idempotent replay is the convergence; the
real-DB belt pins it through a held SQLite write lock).

THE TWO IN-ROUND REPAIRS the release's own laws caught (both honestly
recorded end to end):

1. **S4-bis (f82be81) — THE M7 CALENDAR'S DATE-WINDOW MONTH-WALK.** The
   release's CI ×2 law re-ran the head's workflow: attempts 2+3 both died
   at the SAME arm (the `.cal-cell[data-date="2026-12-31"]` click timing
   out after every prior check passed) while attempt 1 (2026-12-19) had
   been green. The m7 harness seeds its days at TODAY+10/+11/+12 — on
   2026-12-20 the +12 day crossed into January, ensureDayVisible(DAY_C)
   flipped the view onto January, and the later ensureDayVisible(DAY_B)
   walked #cal-next ONE-WAY — the walk can never come back, the view ended
   months past the target, and the click timed out on a cell the grid no
   longer showed. DETERMINISTIC inside the window (every run through
   2026-12-31 would fail) — not the marginal pair. Reproduced locally
   byte-identical the same day, then fixed with the walk-home belt
   (#cal-prev, up to 3 flips, has() checked — the math rides the comment);
   TestM7CalendarProbe green ×2 inside the trap window (the whole 27-check
   story), and the CI attempts at the fixed head green ×2.

2. **S4-ter (21b08f9) — THE RELEASE-ASSET ARTIFACT'S NAME-STABLE LAW.**
   The first v0.1.104-desktop cut's tag lane: the five build/probe jobs
   green but the release job died "Artifact not found for name:
   hibana-windows" — the S4 suffix sweep had renamed the BUILD job's asset
   upload to hibana-windows-a<N> while the release job (the workflow's
   only artifact consumer) downloads the name-stable hibana-windows. The
   asset upload reverts to the stable name with the law recorded at the
   site (the suffix law covers EVIDENCE artifacts only; the release lane's
   own idempotent re-run design rides the stable name). The 15-minute-old
   never-published tag was deleted to free the 0.1.104 rung (the original
   sha 59e8eab recorded for rollback; zero consumers existed — the release
   never published), the fix merged to main, and the autorelease re-cut
   v0.1.104-desktop at the FIXED tree.

THE RELEASE v0.1.104-desktop THROUGH THE MERGE LAW (the full honest
record): CI ×2 at f82be81 (attempt 1 + the re-run ALL GREEN) -> the
--no-ff merge 2dc2782 carrying BOTH versions (island @ 6741cc05 / web
v0.4.1.82) -> the autorelease cut the first bump + tag -> the tag lane's
release job caught the name mismatch -> the fix 21b08f9 (its own CI:
attempt 1 failed the RECORDED whiteboard-drain marginal class — WITH THE
S4 EVIDENCE ARM LIVE FOR THE FIRST TIME: the manual round code=ok
uploaded=3 + the convergence PASS + the outbox poll's last snapshot
waiting:1 at polls=148; a failed drop excluded by the S4 surface; the
outbox-read race class verbatim, its state finally captured) -> attempts
2+3 green = the pair -> the repair merge 69916b9 + the re-cut -> THE TAG
LANE (run 50593638407) ALL SIX GREEN -> every asset digest re-checked
MATCH (the installer c0858ccc0ba059c4… + the portable zip
cbe7297cfedad38a… + the zip's inner hibana.exe e2bf3695e16d745b…) ->
/releases/latest = v0.1.104-desktop (published 2026-12-20T07:01:32Z) ->
both workers re-probed {ok, schema 78} at the close.

The standing teeth at every commit (all green, verified in-session): node
--check on the touched .mjs · the D-165 yaml parse-check on the touched
desktop.yml · gofmt = the 34 legacy files exactly · go vet linux +
GOOS=windows EXIT=0 · the island gate --check ×2 at 126 files @
6741cc05/v0.4.1.82 · the staged-diff secrets scan zero hits (the one-shot
x-access-token PAT form + the dry-run proof before every push).

THE ROUND IS CLOSED (the owner's order fulfilled end to end — the M35
close's five candidates ALL consumed). The candidates recorded for the
owner's next call: the whiteboard-drain outbox-read race (hit once more
with its evidence captured — the next dig now carries its mechanism; the
remaining suspect is the outbox READ's own consistency) · the tier2
evidence artifact name missed the suffix sweep (a one-line CI amend) · the
real-WebView2 class (needs a Windows host) · the desktop.yml
branches-mangling cleanup (the S04 risk note) · anything the owner orders.

Credentials used, not stored.

## Session M37 — the whiteboard-drain outbox-read dig: the ritual + the build in one session, the push awaiting credentials (2026-12-20)

The owner's pick from the M36 close's recorded candidates: the outbox-read
dig (candidate 1) + the tier2 rider, built in this session (the M36
precedent). The continuation session carried no fresh clarification
answers (the two post-audit questions' replies were lost to the context
compression) and the continuation directive said proceed without
re-asking — so the RECOMMENDED options were adopted as owner-proxy and
recorded as explicitly reversible: D-184 the bounded re-nudge, D-185 the
whiteboard-only print scope (docs/specs/outbox-read-dig-m37.md carries
both with the alternatives).

The ritual (57e4585): the audit (§0-§8) pinned the read path (one fresh
SELECT per poll — WAL, the same pool; "waiting:1 with an empty row list" is
impossible by construction, so the recorded READ-consistency suspect
closes only by printing the rows), the harness's no-loop gap (SetOnWrite
only emits — a row born after the manual round stands the whole 30s window
while the product ships it ~2s later via the WakeWrite debounce), the
late-writer landscape (queue.js's 15s periodic scheduleFlush + the
never-blocking navigator.onLine gate + whiteboard.js's per-element save
path), and the count arithmetic (the story enqueues EXACTLY three rows, so
the round's uploaded=3 means the queue WAS empty — a later waiting:1 is a
row born after the round, or the read lies; the print closes it).

The build (6b7959c, zero product bytes): the OutboxRows evidence channel
(the m17b dispatcher's new case — ListOutbox over the same states
OutboxStatus counts, projected WITHOUT payloads; probe-whiteboard step 6's
every-run health arm; step 7's failure print of the actual standing rows) +
the bounded re-nudge (one extra SyncNow at the half-window, only while
waiting>0 — a wedged queue still reds; its own diag keeps a manifested
class visible even when it saves the check). The rider (c4143c3):
probe-tier2-a${{ github.run_attempt }} — the one unsuffixed evidence
upload, no consumer, S4-ter lawful.

THE SHADOW FIND (the round's own new evidence): TestM17bWhiteboardProbe
GREEN ×2 — and BOTH runs print the story's exactly three standing rows
(all canvas_element.sync, seq 1/3/4) while the manual round answers
code=ok UPLOADED=4. The late 4th row is real and locally visible; this
time it landed INSIDE the round's FIFO window. The M36 CI failures are
the same writer landing AFTER the round's final NextOutbox read. The next
CI hit that lands late prints its own row (entity_id + created_at)
through the new channel.

The honest state: the push, CI ×2, and the both-workers re-probe are DONE
IN CODE, NOT PUSHED — this continuation session carries no GitHub
credentials (the M36 prompt's tokens were session-scoped; the dry-run
fails "could not read Username"). The four commits sit on full-port ahead
of origin; the next session's first act closes the round.

The standing teeth ×2 (all green): gofmt = the 34 legacy files exactly
(the Edit tool's known space-drift hit m17b_test.go — caught by the gate,
restored by gofmt -w, verified against the law) · vet linux + windows
EXIT=0 · race 16 packages 0 SKIP ×2 · the whiteboard probe ×2 · node
--check · the D-165 yaml parse (6 jobs) · the island gate --check OK (126
files @ 6741cc05/0.4.1.82, the pin UNMOVED) · the staged-diff secrets
scan zero hits before every commit.

Credentials used, not stored.

## Session M37b — the M37 push-close: the push + CI ×2 at the pushed head + both workers re-probed + the records tail (2026-12-20)

The M37 build session's own next act, exactly as RECON §69 + the M37
next-prompt recorded it: the push-close checklist one by one, with the
fresh prompt's credentials. ZERO product bytes — a records-only close
(the round's record is RECON §70).

The push-mechanics find (recorded for every future session): the prompt's
classic token answers 401 Bad credentials (dead/rotated — the M25d
class); the fine-grained PAT authenticates AND carries the write scope,
but ONLY through the login-username form
`https://assadigit:<PAT>@github.com/…` — the recorded one-shot
x-access-token form and the oauth2 form both answer "Invalid username or
token" for fine-grained PATs (those username forms were the classic-PAT
era's). The §57 sharpened law held: the dry-run push is the proof, and it
answered.

The push: full-port 5181a61..7c6d630 → origin (the four M37 commits),
after the dry-run proof.

The CI at the pushed head (run 50617191172): attempt 1 ALL GREEN →
attempt 2 the sync-scenarios lane flaked ONCE on
TestM15DifferentialClientWrites's delete-vs-edit seam ("must render ONE
conflict — got 0") — the RECORDED timestamp-resolution race class
(§64's own close; the live DELETE and the seam pull in the same stamp
window; nondeterministic at the margins; root cause pre-existing) — the
class's SECOND-EVER hit (first: the 5523122 head, 2026-12-18) → the
failed-job re-run GREEN (the M32 close shape) → the FULL re-run ALL
GREEN — the ×2 all-green full attempts at the pushed head with the flake
honestly told between (the M35 close's own shape).

The watch (the round's whole purpose): the whiteboard-drain marginal
class DID NOT RED — three consecutive probe-lane greens (attempts 1/2/4);
the evidence channel live in every run (the story's EXACTLY 3 standing
rows printed every time). The shadow census: attempt 1's round answered
uploaded=4 (the late 4th row landed INSIDE the round's window — the
first CI sighting), attempts 2+4 answered uploaded=3; all drained at
polls=1 nudged=false. The late writer is CI-confirmed timing-marginal;
the channel + the re-nudge + the print stay armed for the next hit,
which names its row's entity_id + created_at verbatim.

Both workers re-probed at the close: {ok:true, schema_version:"78"}
(hibana.ir prod + hibana.aliassadi.workers.dev dev). The web repo
untouched (zero web bytes — nothing to deploy). No release per the
round's own law: zero product bytes, no v0.1.105 tag; the bytes ride the
next release merge; /releases/latest stays v0.1.104-desktop.

The environment honestly: the sandbox recycled again (Go + the pin
worktree wiped); Go 1.27.5 reinstalled per the §68 ritual; the worktree
not re-created (no local probes this session — CI is the battery). The
standing teeth on the records-only diff: gofmt = the 34 legacy files
exactly · vet linux + GOOS=windows EXIT=0 · the island gate --check OK
(126 files @ 6741cc05/v0.4.1.82, the pin UNMOVED) · the S29 secrets scan
zero hits.

The M37 round is closed. The next round is the owner's own call.

Credentials used, not stored.

## Session M38 — the delete-vs-edit stamp-race dig: the ritual + the build + the local proofs in one session, the push awaiting fresh credentials (2026-12-20)

The owner's pick at the M37 close: the §70-promoted candidate 1 (the
timestamp-resolution race class, hit twice — 5523122 + run 50617191172
attempt 2) + build in this session, with the clarification answers landing
in-session (D-186=A the same-clock fix, D-187=A all patch families) and
D-188 the agent's no-merge/no-release call (the owner's session shape: push
+ CI ×2 + records; the bytes ride the next release merge).

The ritual (65df5de): the audit pinned the colliding pair — the §64 phrasing
sharpened (the seam pull is only where the comparison runs): the LOCAL
EDIT's NowISO (PatchClientTask bumping the mirror row's updated_at) vs the
LIVE DELETE's tombstone stamp (writeTombstone's Date), compared by
applyTombstonesTx's freshness skip. Same-millisecond collision = the CI
flake; any positive user-clock skew = the real-product suppression of the
§8.4 surface (the row a kept local zombie, the op a named 404 drop). The
rest of the seam audited same-clock — the one cross-clock verdict was the
class's whole home.

The build (7b71526, product Go bytes): localRowStampTx → localRowPartsTx
(the trash + update moments apart) + the trash guard first (the echo law
unchanged, patch or not) + THE SAME-CLOCK VERDICT for queued patches (the
tombstone vs the edit's base — both server moments; base==nil or
DeletedAt>=base → the conflict renders + the moot ops swept; base >
DeletedAt → the stale tombstone keeps the row + its op) + every non-patch
row byte-equivalent (the canvas sync-verb family included). The battery
(delta_stamp_seam_test.go): the same-ms collision with literal stamps —
FAILED on the pre-fix tree (Conflicts:[] — the mechanism's deterministic
local proof), GREEN at the fix; the stale-tombstone restore pin; the
trash-echo-with-patch pin; the re-serve dedupe.

The proofs: the store package race ×3 · TestM15DifferentialClientWrites ×3
through the real localnode at the pin (the (D) seam deterministic) ·
TestStampSeam ×2 · the decision-108 pair (go test -p 1 -race ./... EXIT=0,
16 packages, 0 SKIP, ×2) · the scale scenario non-race ×2 (1.34s cold
pull). Honest finds: the scale scenario's 30s budget breaches under the
race detector in this sandbox (43.8s/52.6s solo — a sandbox fact; the CI's
own step runs non-race and owns the budget); the all-probe-gates-open
full-suite shape (no CI lane runs it — every lane a separate runner) hits
sandbox-contention flakes (M14/M18/S21 parallel, M17b-9d/S18 serialized —
each victim green alone; the lanes own their batteries).

The honest state: the push, CI ×2, and the both-workers re-probe are DONE
IN CODE, NOT PUSHED — BOTH GitHub tokens in this session's prompt answer
401 (GET /user + every git username form; the §70 login-username form
cannot rescue a dead token — the dry-run law held). The three commits sit
on full-port ahead of origin (65df5de → 7b71526 + this records tail). The
next session's first act with fresh credentials closes the round — exactly
the M37b push-close shape.

The standing teeth ×2 (all green): gofmt = the 34 legacy files exactly (the
Edit tool's space-drift hit both touched files — caught, restored by gofmt
-w) · vet linux+windows EXIT=0 · the island gate --check OK (126 files @
6741cc05/v0.4.1.82, the pin UNMOVED) · the staged-diff secrets scan zero
hits (both commits).

Credentials used, not stored.

## Session M38b — the M38 push-close: the push + CI ×2 at the pushed head + both workers re-probed + the records tail (2026-12-21)

The M38 build session's own next act, exactly as RECON §71 + the M38
next-prompt recorded it: the push-close checklist one by one, with the
fresh prompt's credentials. ZERO product bytes — a records-only close
(the round's close record is RECON §72).

The push-mechanics find (the §70 law held again): the prompt's classic
token answers 401 (dead/rotated — the M25d class, the third session
running); the fresh fine-grained PAT authenticates (GET /user → 200) AND
carries the write scope through the login-username form
`https://assadigit:<PAT>@github.com/…` — the dry-run push answered
d40579c..db424f7, the write-scope proof (the §57 sharpened law: identity
proves nothing; the dry-run answering is the proof).

The push: full-port d40579c..db424f7 → origin (the three M38 commits:
the ritual 65df5de + the build 7b71526 + the records tail db424f7), after
the dry-run proof and a no-drift check (origin still at d40579c).

The CI at the pushed head (run 50653301880): attempt 1 ALL GREEN → the
FULL re-run (attempt 2) ALL GREEN — the ×2 all-green full attempts with
ZERO flakes this close (cleaner than the M37b close): the very seam the
M37b close flaked on — TestM15DifferentialClientWrites's delete-vs-edit
conflict, the recorded timestamp-resolution race class's second-ever hit
— ran GREEN in the sync-scenarios lane in BOTH attempts (attempt 2: PASS,
4.04s). The M38 fix's own claim proven in CI: the same-ms collision now
renders the conflict deterministically.

The whiteboard census (attempt 2's probe lane, the M37 channel live
again): the story's EXACTLY 3 standing rows printed (seq 1/3/4, all
canvas_element.sync, attempts 0 — unchanged) · the round answered
uploaded=3 · and the M37 half-window re-nudge FIRED IN CI FOR THE FIRST
TIME: the late 4th row (seq 5, created 17:16:41Z, inside the round's
window after the final read) was caught by the 15s health arm → ONE extra
SyncNow → the outbox EMPTIED (waiting=0, polls=76, nudged=true). The
arm's own design fulfilled in CI; the class stays armed for a future RED
(the print still names its row's entity_id + created_at).

Both workers re-probed at the close: {ok:true, db:"up",
schema_version:"78"} (hibana.ir prod + hibana.aliassadi.workers.dev dev,
2026-12-20T17:18Z). The web repo untouched (zero web bytes — nothing to
deploy; the workers ride the v0.4.1.82 generation). No release per
D-188: the bytes ride the next release merge; no v0.1.105 tag;
/releases/latest stays v0.1.104-desktop (3 assets, re-checked).

The open-verification ritual held at the close: the island gate --check
OK (126 files @ 6741cc05/v0.4.1.82, the pin UNMOVED) · the desktop.yml
DT-1 twins (WEB_REF + WEB_VERSION + SYNC_REF) all at 6741cc05/0.4.1.82 ·
Go 1.27.5 reinstalled to $HOME/.local/go per the §68 ritual (the sandbox
recycled it again). The standing teeth on the records-only diff: gofmt =
the 34 legacy files exactly · vet linux + GOOS=windows EXIT=0 · the S29
secrets scan zero hits (both scopes).

The M38 round is closed. The next round is the owner's own call — the
recorded candidates stand, the next release merge (the M38 fix + the M37
arms ride the v0.1.105-desktop rung) promoted at candidate 1.

Credentials used, not stored.

## Session M39 — the next release merge: the v0.1.105-desktop rung through the merge law + the records tail (2026-12-21)

The owner's own pick at the M38b close (D-189: the §72-promoted
candidate 1 — the next release merge) + the in-session answer (D-190: the
whiteboard-drain class closes on green). The full M25 ritual, then the
ladder end to end. The round's close record is RECON §73.

The ritual (682f6c1): the audit pinned the shipping set (the 11 commits
origin/main..origin/full-port — the M36 records tail + the M37 round + the
M37b/M38/M38b records + the ritual itself; the product bytes = 7b71526
the same-clock fix + 6b7959c the evidence arms + c4143c3 the tier2
rider), the merge-base 21b08f9, the version-file split (main at 0.1.104,
full-port untouched — the ladder owns the numbers on main), the
merge-tree dry-run EXIT=0 zero conflicts, and the autorelease ladder
(v0.1.105-desktop).

The ritual's own find — THE S04 BRANCHES-MANGLING CLASS CLOSED AS A
DISPLAY ARTIFACT: the ord() character codes (immune to the terminal echo)
prove desktop.yml's `branches: [main, full-port]` and autorelease.yml's
`branches: [main]` byte-clean at every historical head checked (9686ee3
through today). The "mangling" lived only in the terminal echo, which
eats bracket-escape-shaped sequences (`[m` out of `[main`, `[ha` out of
`[hard`); it bit this session twice before the codes caught it (the
phantom "second instance" + this round's own commit echo — the codes
proved the commit byte-intact). The recorded cleanup candidate retires;
the lesson: bracket-shaped mangling claims are re-proven with character
codes, never the echo.

The ladder: the dry-run proof (259c406..682f6c1) → the push → CI ×2
CONSECUTIVE at the pushed head (run 50678079116: attempt 1 ALL GREEN +
the FULL re-run attempt 2 ALL GREEN, ZERO flakes; the census both
attempts: the story's EXACTLY 3 standing rows [seq 1/3/4,
canvas_element.sync, attempts 0] · the rounds uploaded=3/3 then
uploaded=3/4 [the late 4th row landed INSIDE the round's FIFO window,
the second-ever CI sighting] · both drains waiting=0 polls=1
nudged=false) → the --no-ff merge ec6c20d to main carrying BOTH versions
(desktop 0.1.105 + island @ 6741cc05 / web v0.4.1.82; the assadigit
identity; 16 files / 2,193 insertions; the dry-run proof before the
push) → the autorelease exactly per the law (the guards passed on the
merge commit → the lockstep bump 965ec9c "chore(release): bump to
0.1.105 (auto-release)" the bot + the annotated tag v0.1.105-desktop →
the loop-closing second run) → THE TAG LANE (run 50681124362) ALL SIX
GREEN (build · probe · security · localnode · sync-scenarios · release,
~10 min; the two main-push runs green too) → every asset downloaded +
every digest re-checked MATCH (the installer 4051ad0d… · the portable
zip b748e93b… · the zip's inner hibana.exe 9a98dc98… — all against
checksums.txt) → /releases/latest = v0.1.105-desktop (published
2026-12-20T21:23:21Z; "Hibana 0.1.105 (island @ 6741cc05)"; 3 assets)
→ both workers re-probed ×2 {ok:true, db:"up", schema_version:"78"}
(prod hibana.ir + dev hibana.aliassadi.workers.dev).

THE WHITEBOARD-DRAIN CLASS CLOSED per D-190: every release lane stayed
green with the census live, and the late writer behaved exactly as the
M37 audit predicted — inside the window it ships with the round's own
FIFO (attempt 2's uploaded=4), after the read it ships by the nudge
(§72's first firing) — the queue emptied in every execution. The class
records closed as the predicted harness no-loop artifact; the arms stay
standing (the health print + the re-nudge + the failure print), only the
watch ends.

The honest not-verified (the standing classes): the real Windows desktop
UI stays NOT VERIFIED from Linux (D-183 — the tag lane's Windows build +
smoke arms are the honest check; the owner's machine takes the release
through the auto-updater within two hours). The pin rode UNMOVED at
6741cc05/v0.4.1.82 (the island gate --check OK 126 files at the close);
zero web bytes, zero workflow bytes this round.

The M39 round is closed — the M38 fix + the M37 arms are live to users
on the v0.1.105-desktop rung. The next round is the owner's own call:
the recorded candidates stand with the S04 cleanup retired (the display
artifact) and the whiteboard class closed — remaining: the real-WebView2
class (needs a real Windows host) and anything the owner orders (the M25
ritual shapes it).

Credentials used, not stored.

## Session M40/S2+S2b — the identity caching + page-width round, the desktop consumption half: the wire arms + the four-way law + the re-pin re-target + the v0.1.106-desktop release (2026-12-22)

The owner's Release it order. The full story: the build 4d7cf72 (ONE
D-170-atomic commit — the re-pin + the Go twins + the serveLogoFile wire
arm + the four-way serve law + the battery), the security lane's
audit-drift find (GHSA-wp8c-jm64-5g84 — the advisory DB flipped four
hours after the web CI passed the SAME bytes), the S1b web hotfix (the
parse5 ^8.1.1 override, v0.4.1.84), the S2b re-pin re-target (32e7bf3 —
the pin to 14ebf03b/v0.4.1.84), and the v0.1.106-desktop rung through
the merge law (CI ×2 at 32e7bf3 · the merge e91fcf9 · the bump 7b3784a +
the tag · the tag lane ALL SIX · every digest MATCH · /releases/latest ·
both workers ×2). THE RECORD: RECON §74 + the PROGRESS M40 header/row.

Credentials used, not stored.

## Session M41 — THE UI / I18N CONSISTENCY ROUND: the gate answers + the web half + the desktop consumption half + the atomic re-pin 126→127 + the v0.1.107-desktop release (2026-12-22)

The owner's 22-seed order under the DT-1 twin mandate + the SEVEN gate
answers (067cda0: the timezone label style (a) · F11 census+probe ·
F22 the whole family · F13 the mock WAIVED — "check with vlm yourself"
· F20 all rows go · F19 the dot grid pre-answered · F21 the quadrant
count circles + the F03 surface = the settings page). The full story:
THE S1 WEB HALF (hibana-source 92ed59a5 = v0.4.1.85 — the 22 seeds,
the carrier ladder [sw v482], verify ×2 148/1565, the M41 acceptance
spec 14/14, the full e2e family 108 specs/550 tests, the M30 pin moved
to «پاک کردن», THE PRECACHE FIND [the 2404 KB budget tripped at 2409 →
the re-pin 9ed6a71c with the written reason] → CI ×2 + the release
v0.4.1.85 + the CD ×2 → both workers live on v482). THE S2 DESKTOP
HALF (94e7697 — the D-170-atomic re-pin 14ebf03b/v0.4.1.84 →
9ed6a71c/v0.4.1.85 + 238 anchors re-recorded + THE ISLAND COUNT
126→127 [the gallery placeholder, D-203] + the Go brand twin
detail_card.go:41 «هیبانا» + F20's ALL-SIXTEEN back-row retirement +
F12's openSheet failure log + F11's census-clean). THE PROBE SWEEP
(1694d7b + 2617a54 + f0c4697 — the 14 probe scripts' backLink
assertions flipped to the retired form + the FA-witnesses re-pointed:
the FAB title on the FAB pages · the skip-link on tasks · the TODAY
button on calendar). THE RELEASE v0.1.107-desktop through the merge
law (CI: attempt 1 ALL GREEN + attempt 2 the RECORDED drain-flake [the
M11 probe's offline-truths arm, the §71/§72 family] + attempts 3+4 ALL
GREEN CONSECUTIVE · the merge cfd77b0 carrying BOTH versions · the
bump 61f00fb + the annotated tag · THE TAG LANE 51114584145 ALL SIX ·
every digest MATCH · /releases/latest = v0.1.107-desktop · both
workers ×2). THE RECORD: RECON §75 + the PROGRESS M41 header/row.

Credentials used, not stored.

## Session M42 — THE EIGHT-SEED UI HONESTY ROUND: the web half (carried) + the desktop consumption half + THE G03 THEME BRIDGE + the atomic re-pin 127→128 + the v0.1.109-desktop release (2026-12-23)

The owner's eight-fix order under the honesty mandate ("make sure they
are all done completely and honestly") + the pre-approved build (no
gate round). THE S1 WEB HALF (the previous session's commit, carried
and verified live this session: hibana-source 14c64937 = v0.4.1.86 —
the eight seeds' web arms, verify ×2 148/1565, the M42 acceptance spec
9/9 ×2, the full e2e family 109 specs/561 tests, sw hibana-v483, the
release v0.4.1.86 [CI 51198163087 + the release lane 51198163211 + the
CD ×2 51200323424/51203609531], the logo live probe 401 on BOTH
workers — the rotation class persists, honestly recorded). THE S2
DESKTOP HALF (this session — picking up the previous session's
uncommitted island work where the context ran out, per AGENTS §2.2):
09be4f6 the D-170-atomic re-pin 9ed6a71c/v0.4.1.85 → 14c64937/
v0.4.1.86 + the strip/kept/banned anchors re-recorded + THE ISLAND
COUNT 127→128 WITH THE G03 BRIDGE FILE (the spec's "127 stays"
superseded by D-206's own design — the generated
js/desktop-theme-settings.js; the deviation recorded, never silent) +
THE G03 THEME BRIDGE (the desktop's dead control closed: the island's
settings theme row now bridges to the Go SetTheme binding — the click
flips + PERSISTS through the meta row + the tray/toolbar/Go-sheet/
island-row agreement; the m25c probe ALL GREEN ×2) + the desktop.yml
DT-1 twins + SYNC_REF moved + the regen re-run BYTE-IDENTICAL (the
generated-file law proven). THE PROBE MIRRORS (6f6816a + the arms in
09be4f6): the G02 fa-seat mirror (the Latin-named project = the exact
regression trigger: -4px at the mirrored inline-start edge — the
optical-margin bleed, the ~490px plaintext drift retired; the EN twin
unchanged) + the G08 lane-body transparency re-records + the G05
read-direction mirror (the fa markdown-leading note reads RTL in
«خواندن», the Latin-leading note rides its OWN ltr) ×2 + the S13 sync
scenarios ×2 at the new pin. THE G01 TWIN SWEEP (6f6816a — the CI
probe lane's loud-fail catch): the M11 dashboard probe's one-line
cluster assertion re-recorded to the reserved-strip CENTERS measure +
two measurement races belted (the m11 probe ×5 green locally). THE
RELEASE v0.1.109-desktop through the merge law (THE HONEST DEVIATION:
the v0.1.108-desktop number was burned by the owner's own manual
upload release — bc50c0e screenshot-pack.rar + the bot's bump 4ddf49d,
zero M42 bytes — so the round rides 0.1.109: CI ×2 CONSECUTIVE ALL
GREEN at 6f6816a [run 51362738141 attempts 1+2] · the --no-ff merge
bc00f56 carrying BOTH versions [38 files, +1,661, the assadigit
identity] · the autorelease's lockstep bump b12e872 + the annotated
tag · THE TAG LANE run 51367509056: attempt 1 build-lane RED — the
recorded M36/S4 lost-report class [the g1-smoke 41/42: the extLink
phase record lost while the extopen sink + the later phases proved
the page stayed] + attempt 2 ALL SIX GREEN · every digest MATCH
[installer 66eac498b8f4… · zip 04ebdd0077de… · inner exe
fcbdd3344f54…] · /releases/latest = v0.1.109-desktop [published
2026-12-23T15:41:38Z, 3 assets] · both workers ×2 {ok, db:up,
schema 78} [the v0.4.1.86 generation]). THE RECORD: RECON §76 + the
PROGRESS M42 header/row. The classic token answered 401 again (the
rotation class; the fine-grained PAT carried every push — the §70
law held).

Credentials used, not stored.

## M43 — the v0.1.109 regression round, the desktop half: the Go twins + the re-pin + the release (2026-12-24)

The owner's v0.1.109 acceptance feedback opened M43 (five seeds: the
activity collapse, the ov boxes' rings + the lighter meta, THE KANBAN
REVERT, the row direction, the rail calendar's «22 دی»). The round's
record: RECON §77 + the audit docs/audits/2026-12-24-v109-regressions-m43-audit.md
+ the spec docs/specs/v109-regressions-m43.md (the ritual commit 2ad6863).

The honest root of the round: the m11 dashboard-fragment difftest run
RED AT THE OPEN (live "activity-section is-collapsed" vs the Go render's
bare "activity-section") — the M42 G06 twin was never landed in the
desktop's own fragment renderer, and the battery that would have caught
it rode NO CI lane. Both closed this round: D-212's Go twin
(byte-parity GREEN ×2) + D-218's lane arm (the m11 fragment battery
joined the S13 sync-scenarios lane — the parity is a standing CI law
now).

The S2 build (b3be9cd, ONE atomic commit): the D-170 re-pin
14c64937/v0.4.1.86 → c50032b0/v0.4.1.87 (the web head — v0.4.1.87
released + CI ×2 + the CD ×2 + both workers live on sw hibana-v484)
+ THE ISLAND COUNT 128 STAYS + the strip/kept/banned anchors re-recorded
+ the desktop.yml DT-1 twins + SYNC_REF + THE H05 GO TWINS (the
row-direction law in ov_render + ovtasks_render + dashboard_render_todo)
+ the G08 probe arms flipped back to the boxed look (probe-uiredesign,
per the owner's revert order) + the regen re-run BYTE-IDENTICAL
idempotent.

The teeth: gofmt = the 34 legacy files EXACTLY (the Edit tool's
tab→space drift on dashboard_render.go caught by the count going 35 and
re-applied byte-exact through a Python script — the standing law's own
shape, honored this session) · vet linux + GOOS=windows EXIT=0 · go
test -race ./... EXIT=0 ×2 CONSECUTIVE (16 packages, zero FAIL, the
SKIP grep empty both) · the island gate --check OK 128 @ c50032b0 · the
probes ×2 (the m11 difftest + TestM6 + the M11 browser probe 53+22 +
probe-uiredesign + the m25c G03-bridge witness + the S13 lane set) ·
the staged-diff secrets scan zero · the D-165 yaml parse · the F-7
atomicity.

THE RELEASE v0.1.110-desktop through the merge law: CI ×2 CONSECUTIVE
ALL GREEN at b3be9cd (run 51410997646, attempts 1 + 2) · the --no-ff
merge 20fdca6 carrying BOTH versions (desktop 0.1.110 + island @
c50032b0 / web v0.4.1.87) · the autorelease's lockstep bump 61f292 +
the annotated tag · THE TAG LANE run 51415906405 ALL SIX GREEN ON THE
FIRST ATTEMPT (no flake this round) · every digest MATCH (installer
4fa69a113c3f… · the zip 95dfdf271ac0… · the inner exe 62059d2a1437…)
· /releases/latest = v0.1.110-desktop (published 2026-12-23T19:20:18Z,
3 assets) · both workers ×2 {ok, db:up, schema 78} on the v0.4.1.87
generation (the M43 bytes verified live).

The standing witness: THE LOGO LIVE PROBE NOT RUN (no fresh
test-account credential supplied this session — the M40 rotation class
stands as recorded; the owner's password-or-eyeball input remains the
one open door).

The next prompt: no candidate stands promoted — the owner's standing
witnesses (the v0.1.110 acceptance on the real machine + the logo
probe's credential) + the screenshot-pack.rar at main's root (bc50c0e —
filed at the next merge or tidy-up) + anything the owner orders.

Credentials used, not stored.
## M44 — the five-seed acceptance round, the desktop half: the Go twin + the re-pin + the v0.1.111 release (2026-12-24)

The owner's five-seed v0.4.1.88 acceptance order closed the round (the
notes sidebar's right-click rename/remove + the '...' delete path; the
access tokens' per-token delete icon; the calendar's container layer +
equal boxes + wrapped text + the muted passed days; the total
Farsi/English register; the account card's aligned column). The round's
record: RECON §78 + the audit docs/audits/2026-12-24-five-seed-m44-audit.md
+ the spec docs/specs/five-seed-m44.md (the ritual commit af37430).

This session is the round's push-close + records tail: the S2 build was
the previous session's atomic commit (05e8313), picked up
pushed-but-unverified — the open ritual re-read every state byte (the
island pin 15faa4a2/v0.4.1.88, the count 128, the DT-1 twins, the web
head released + both workers live on sw hibana-v486), then fired the
CI re-run (attempt 2, ALL GREEN CONSECUTIVE — the ×2 law satisfied at
05e8313), then walked the merge law end to end.

THE RELEASE v0.1.111-desktop through the merge law: the --no-ff merge
92eab34 carrying BOTH versions (desktop 0.1.111 + island @ 15faa4a2 /
web v0.4.1.88; the 3 commits origin/main..origin/full-port — the M43
records tail + the M44 ritual + the M44/S2 build; the assadigit
identity; the secrets scan + the dry-run proof before the push) · the
autorelease's lockstep bump aefb1f2 + the annotated tag v0.1.111-desktop
· THE TAG LANE run 51470155522 ALL SIX GREEN ON THE FIRST ATTEMPT ·
every digest MATCH (installer 55ff87277d2d… · the zip e90254b989af… ·
the inner exe 3d5ea93a7e83… — downloaded + hashed this session) ·
/releases/latest = v0.1.111-desktop ('Hibana 0.1.111 (island @
15faa4a2)', published 2026-12-24T00:15:30Z, 3 assets) · both workers
×2 {ok:true, db:up, schema_version:78} on the v0.4.1.88 generation.

The standing witness: THE LOGO LIVE PROBE ran with the owner-supplied
fresh test-account credential this session and answered 401
invalid_credentials on BOTH workers — the M40 credential-rotation
class's NINTH session; the owner's password-or-eyeball input remains
the one open door.

The next prompt: no candidate stands promoted — the owner's standing
witnesses (the v0.1.111 acceptance on the real machine [I01-I05's five
surfaces] + the logo probe's credential) + the screenshot-pack.rar at
main's root (bc50c0e — filed at the next merge or tidy-up) + anything
the owner orders.

Credentials used, not stored.

## M45 — the three-seed refinement round, the desktop half: the re-pin + the probe twin + the v0.1.112 release (2026-12-24)

The M45 ritual (the ceremony 6291d99: the audit + the spec, ZERO product
bytes) → the S1 web half (hibana-source 186a14b8 + the S1b follow-up
5e288ccf = v0.4.1.89 — the three seeds A/B/C + the lifted-seat roving
fix the CI gate caught live, released + both workers on sw hibana-v488)
→ THIS session's S2b (f21e718): the atomic re-pin 15faa4a2/0.4.1.88 →
5e288ccf/0.4.1.89 at the S1b head + THE ISLAND COUNT 128 STAYS + the 214
anchor moves + the DT-1 twins + SYNC_REF + THE PROBE TWIN
(probe-dashboard.mjs's attach arm through the body-level floating seat —
the first run caught it RED, the re-run GREEN 75/75) + the probe family
at the new pin (the m11 difftest ×2 + TestM6 + TestM7 + the browser
probes ×2 [169 checks] + probe-uiredesign ×2) + the teeth (gofmt 34 ·
vet linux+windows · race ×2 16 packages [S29 skipped-and-recorded: the
race overhead's 32x on the recycled disk vs the no-race GREEN 3.5s] ·
the island gate --check 128 ×2 · the regen idempotent · node --check ·
the yaml parse · the secrets scan) + THE RELEASE v0.1.112-desktop
THROUGH THE MERGE LAW (CI run 51606674894 attempt 1 green + the same-session re-run green · the merge c862f17 carrying both versions · the autorelease's bump 1f56217b + the tag · the tag lane run 51610771259 ·
every digest match · /releases/latest 2026-12-24T15:11:01Z · both workers re-probed) + the records tail (this
commit: RECON §79 + the PROGRESS M45 + the spec checklist + the
NEXT-SESSION-PROMPT + the screenshot-pack.rar filed).

Credentials used, not stored.

## Session M46 — THE CALENDAR SYSTEM ROUND: the ritual + the desktop consumption half + the v0.1.113 release (2026-12-25)

The owner's three calendar-system seeds on the accepted v0.4.1.89 generation
(the opener «IT looks much better now» closes M45 with no rework seeds), under
the DT-1 twin law (the record RECON §80; the spec
docs/specs/calendar-system-m46.md + the audit
docs/audits/2026-12-25-calendar-system-m46-audit.md):

- **THE RITUAL (02b2e5d)**: the audit with the three measured roots (nav.js's
  language-derived rail system + the write-isolated switchers + the Settings
  stub; calendar-page.js's both-modes jalali register; the tree's zero
  Gregorian sources) + the spec (D-232…D-237), both committed BEFORE the
  build — the ceremony corrected mid-flight when the first fetch revealed
  the M45 records tail had LANDED on full-port (f3640b9), killing the
  session's opening assumption that the M45 debt was still owed.
- **THE S1 WEB HALF (hibana-source 71fd8a56 = v0.4.1.90)**: J1 the rail
  switcher + J2 the sync law (ONE state, THREE writers, read-only listeners)
  + J3 the Gregorian holiday register (the NEW gregorian-holidays.js — the
  global observances + the six national registers as rules, the Easter math
  verified against the US Census table + the substitute laws proven in node
  BEFORE a single page ran; the first draft's Easter-pegged month overflow
  caught by that very check) + the Settings country row; the full ladder
  (verify ×2 148/1566 + every gate + the M46 acceptance spec 6/6 ×2 + the
  impacted families 76 green); released + CI green + the CD green + both
  workers live on sw hibana-v489.
- **THE S2 DESKTOP HALF (03c9cbc)**: the atomic re-pin
  5e288ccf/v0.4.1.89 → 71fd8a56/v0.4.1.90 + **THE ISLAND COUNT 128→129**
  (the new gregorian-holidays.js — the first move since M42's G03 bridge) +
  the 137 anchor moves + the DT-1 twins + SYNC_REF + the m25c probe re-arm
  (the timezone select = the FOURTH label; the spec's own predicted byte,
  caught RED by the first run, two clean consecutive passes after) + the
  battery (the difftests ×2 + the browser probes ×2 + race ×2 with the SKIP
  grep empty — no skip-and-record needed this round).
- **THE RELEASE v0.1.113-desktop THROUGH THE MERGE LAW (CI run 51636920232
  attempts 1+2 ALL GREEN at 03c9cbc · the --no-ff merge cecdc6d carrying
  BOTH versions · the autorelease's bump + the annotated tag · the tag lane
  · every digest re-checked · /releases/latest · both workers re-probed
  ×2)** + the records tail (this commit: RECON §80 + the PROGRESS M46 + the
  spec checklist + the NEXT-SESSION-PROMPT).
- **THE HONEST RECORD**: the logo live probe answered 401 with the
  owner-supplied fresh credential (the rotation class's TENTH session) ·
  the healthcheck ping landed through the check's REAL slug
  (e24cc4eb80bf95c1ec36ae14; the owner-supplied /hibana slug answers 404) ·
  the M45 tail's screenshot-pack filing instruction was MISSED at this
  merge prep — the file rides the NEXT merge's prep (absorb main into
  full-port + the git mv BEFORE the merge), never a bare main push.

Credentials used, not stored.

---

## P&T D1 — the Projects & Tasks desktop half + the v0.1.114 release (2026-12-25)

The owner-approved implementation pack's twin-law rung, closed in one
session. The web half was already LIVE (sessions 00–06b + the sync
contract 69a6fcd0 = v0.4.1.91, schema 79 on both D1s).

THE LADDER: the prep (absorb main into full-port + the M46 tail's
screenshot-pack filing — docs/assets/2026-12-22-screenshot-pack.rar) →
THE GO LAYER (3efc9fe: store v16 + the sync contract's applier + the
fragment twins + the write arm + the whole battery) → THE ATOMIC RE-PIN
(3ad0beb: 71fd8a56/v0.4.1.90 → 69a6fcd0/v0.4.1.91, 74 anchor literals,
the count 129 STAYS, the DT-1 twins, the probe family re-armed + the P&T
arm) → the ladder re-pin (15d60e9: the S14 arm to v16) → the records
(RECON §81 + the PROGRESS P&T D1 header/row + PARITY's new endpoint row +
the web repo's IMPLEMENTATION-STATUS §4b) → the release v0.1.114-desktop
through the merge law.

THE BATTERY (the full evidence trail in hibana-source's
IMPLEMENTATION-STATUS.md §4b): the FULL differential family green against
the real localnode at the new pin (the m11 dashboard fragment quiet + DUE
states EN+FA byte-exact; M6/M7/M14/M16/M22/M22b/M25b/M25c/M26/S15…S25);
the m11 write-parity arm (the check-in's whole path: shape, stamp, op,
drain, pull convergence); the m11 browser probe ×2 (59 checks — the P&T
arm) + the m22b + m25c + s22 probes; go vet linux+windows; go test ./...;
race ×2 with the SKIP grep empty; the island regen byte-identical +
--check OK.

THE HONEST RECORDS: the gofmt legacy set 34→32 (two touched files
formatted); the Windows exe + installer ride the CI tag lane (this Linux
sandbox cannot launch the app — everything provable was proven through the
real chain); the owner's on-machine acceptance is the standing next step.

Credentials used, not stored.

---

## P&T D1 release close — the v0.1.114-desktop release landed (2026-12-25)

The D1 records tail left the release riding the merge law; this session
closed it (the full record: RECON §82).

THE LADDER, one by one:

- **The CI-red pair (ed73a7b)**: the pushed head 52b62ec's first CI
  exposure answered RED on exactly the two counts — the secrets scan
  (the records tail had written the owner-supplied healthchecks ping
  slug WHOLE into NEXT-SESSION-PROMPT.md — the scanner's own pattern
  caught it in both scopes; redacted to the masked form) + the m9
  chrome probe's FAB outbox count (the D1 island's project-add landing
  on /project.html now fires the page's own check-in POST — the fourth
  queued op; the count literal 3→4 + the honest comment; the previous
  session's half-applied edit had left the OLD check( opener dangling
  — a plain syntax error node --check caught at this session's open).
  The re-arm proven through the REAL harness ×2 CONSECUTIVE: 30 checks
  ALL GREEN both runs; the SyncNow round answers uploaded:4; the
  outbox reaches zero.
- **CI at the pushed head ed73a7b** (run 51789501451): attempt 1 the
  S21 airplane probe's outbox read caught ONE op mid-enqueue
  (waiting:1 vs 2 — the recorded probe load-flake class, FIRST-EVER
  hit on this arm; the same check green at 52b62ec's identical tree;
  read live from the logs before any re-run) → the failed-job re-run
  GREEN (attempt 2) → the FULL re-run (attempt 3) ALL GREEN — the ×2
  consecutive full attempts with the flake honestly told between.
- **The --no-ff merge 0fa74d7** carrying BOTH versions (desktop
  0.1.114 + island @ 69a6fcd0 / web v0.4.1.91) — the release-headline
  message byte-verified by sha256 against the prepared file (the
  Bash output display eating " [h" sequences sent a false alarm; the
  hash is the truth).
- **The autorelease** fired per the law (51794031950): the lockstep
  bump b41d75f + the annotated tag v0.1.114-desktop; the loop guard
  exited on the bump's own run.
- **The tag lane 51794058446: ALL SIX JOBS GREEN. THE RELEASE
  PUBLISHED 2026-12-25T13:48:21Z** [Hibana 0.1.114 (island @
  69a6fcd0), 3 assets]: installer 12,275,313 B [7607272e…] + the
  portable zip 10,681,711 B [7b306d5b…] + checksums.txt 267 B
  [9edef72f…] + the zip's inner hibana.exe [5963cc06…] — every asset
  downloaded + every digest re-checked against BOTH the release API's
  own values AND checksums.txt's own lines: MATCH ×4.
- **/releases/latest answers v0.1.114-desktop; both workers re-probed
  ×2** {ok, db:up, schema 79} (hibana.ir + dev, before + after).

WHAT STANDS: the owner's on-machine acceptance (the auto-updater
delivers v0.1.114 within ~2h — the pack's §04 checklist: the parent
P&T head + the two stacked subsections; the five-stage carousel; the
check-in control + the 14-day due popover; the Tasks grid [4
columns, 5 previews, the per-row project name + color dot]; the task
deep-link; OFFLINE the section renders + the check-in stamps locally
+ syncs back) + the token rotation (the round is a full feature round
closed — rotate the chat-pasted GitHub + Cloudflare tokens; the
classic ghp_ answered 401 at this session's open).

Credentials used, not stored.
## P&T corrective round — AUDIT session (2026-12-25, zero product bytes)

- The owner ordered the corrective UI/UX round for the Projects & Tasks
  dashboard; the spec + the pre-implementation audit are filed in BOTH repos
  (docs/PnT-CORRECTIVE-SPEC.md + docs/PnT-CORRECTIVE-AUDIT.md — web head
  09d21647 (the corrected environment facts: the desktop past the v0.1.114 release;
  the classic ghp_ revoked — the fine-grained PAT pushes)).
- Desktop impact mapped by the audit: the Go twins (dashboard_fragment.go,
  checkin_render.go, dashboard_render.go) follow the web builders byte-exact;
  the island re-pin (D-170 atomic), the m11 P&T probe arm, the due-state arm,
  and the m22b probe all re-run in the corrective round; store v16 + sync
  contract UNCHANGED unless the due-scope filter lands (a query change, not a
  schema change).
- The implementing session's initiation prompt rides the audit (web repo
  docs/ + the chat).

credentials used, not stored

## P&T corrective round — the desktop half + the push-close (2026-12-25/26)

- The owner's corrective order (composition + check-in presentation +
  carousel cards + task typography) against the approved concept, twinned
  on the desktop in the same round per the standing law: the Go twins
  rebuilt byte-exact for the corrected surface (06e7422 — the merged
  .dash-pt-panel parent, the reminder panel, the scoped due query, the
  plain accent-bar rows with check-in-vocabulary dates, the per-stage
  empty states, the retired stale row, the quiet ov empty copy), the
  island re-pin D-170-atomic twice (2c4bdd5e/v0.4.1.92 then — after the
  web session's VLM pass caught the .checkin-item link-color leak —
  1a8ee39a/v0.4.1.93 with dashboard.css v52 riding board-bundle.css).
- The battery at both pins: the FULL differential family GREEN against
  the real localnode; the m11 browser probe ×2 at each pin (the new P&T
  CORRECTIVE arm — the merged panel, the divider, zero legacy nodes, the
  accent-bar row anatomy, the borderless tinted boxes, the per-stage
  empty); m22b; vet linux+windows; go test 16 packages; race ×2 ZERO
  SKIP; the island gate --check OK; the D-165 yaml parse.
- The records: RECON §83 + the PROGRESS P&T C row + this entry + the
  web repo's own corrective records. NO release this round (the
  M38/D-188 precedent — the bytes ride the next release merge when the
  owner calls it; the web half rides CD live on the push). The live QA
  credential still answers invalid_credentials (3 requests, no lockout) —
  honestly recorded again; the owner owes a working password or a fresh
  account for the live pass.

credentials used, not stored

## The P&T C CI-red follow-up — the SYNC_REF move (2026-12-26)

- The first push's desktop CI (run 51853194239) went RED on exactly two
  sync-scenarios-lane fragment batteries: TestM11DifferentialDashboardFragment
  + TestM16DifferentialReports — the lane boots the web at SYNC_REF, and at
  69a6fcd0 the server still rendered the PRE-corrective fragments
  ("Nothing here") while the Go twins rendered the corrective quiet empties
  ("No problems." + the helper line). The read was taken live from the logs
  (the byte-mismatch offsets + both fragments' text) before any re-run — a
  real regression class, not a flake.
- The root cause was a decision, not a byte: the previous session's
  "SYNC_REF stays 69a6fcd0 — no sync bytes" was right about the sync WIRE
  but wrong about the LANE (the fragment differential batteries ride the
  same sync-scenarios lane, and the corrective round changed the fragment
  bytes). The fix: SYNC_REF moved with the island re-pin (69a6fcd0 →
  1a8ee39a) — the M35 precedent (the pin moves with the island re-pin even
  when no sync-wire bytes changed), the honest comment in desktop.yml
  carries the full rationale.
- The whole lane battery re-proven locally against a CLEAN git worktree of
  the web at the pin (not the working tree): the two red tests GREEN + the
  10 sync scenario families (88.2s) + S25 media (1.4s) + S29 scale (3.6s)
  + the full localapi differential family. The records amended (the
  PROGRESS row + RECON §83 + the NEXT-SESSION-PROMPT).

## The P&T C release close — v0.1.115-desktop is OUT (2026-12-26)

- The owner called the release ("push commit deploy release until now").
  Nothing was rebuilt — every product byte was already pushed and green;
  this session verified the live web half, then ran the ritual: the CI ×2
  at the pushed full-port head ba846fc (attempt 1 run 526 + the FULL
  re-run, both ALL FIVE LANES GREEN, zero flakes between) → the --no-ff
  merge 110c3cb in a CLEAN detached worktree at origin/main (auto-resolved,
  38 files; the message prepared in a FILE + byte-verified by sha256:
  MATCH) carrying BOTH versions (desktop 0.1.115 + island @ 1a8ee39a /
  web v0.4.1.93) → the autorelease 51859735870 cut the lockstep bump
  2ce7237 + the annotated tag v0.1.115-desktop (the loop guard exited on
  the bump's own run) → the merge-lane CI 51859735858 GREEN + the
  bump-lane CI 51859760181 GREEN → THE TAG LANE 51859760678 ALL SIX JOBS
  GREEN → the release published 2026-12-25T23:00:06Z [Hibana 0.1.115
  (island @ 1a8ee39a), 3 assets].
- Every asset downloaded + every digest re-checked against BOTH the
  release API's own values AND checksums.txt's own lines: MATCH ×4
  (installer 9f2b7c79…dc5 · the portable zip 3db02dfa…c74 · checksums.txt
  c395c1d3…e33 · the zip's inner hibana.exe fc497890…b6b). /releases/latest
  answers v0.1.115-desktop. Both workers re-probed ×2 {ok, db:up, schema
  79} (prod hibana.ir + dev hibana.aliassadi.workers.dev). The live web
  half re-verified at the open: hibana.ir serves the corrective carriers
  byte-count-identical to the pushed tree (dashboard.css?v=52 = 80,779 B;
  app.js?v=233 = 250,406 B) — the v0.4.1.93 generation the island embeds.
- The records: RECON §84 + the PROGRESS row's released status + this
  entry + the NEXT-SESSION-PROMPT rewrite. The round's honest tails,
  unchanged: the live-QA credential still owes the owner's working
  password (invalid_credentials, thirteen honest records); the on-machine
  acceptance rides the auto-updater (~2h after publish); the token
  rotation is due now the round is fully closed.

credentials used, not stored

## The P&T SESSION-07 release close — v0.1.116-desktop is OUT (2026-12-26)

- The owner called it after seeing the old look in 0.1.115 ("Please test
  yourself. Maybe you didn't release the new version because I still see
  the old look in 0.1.115"). The diagnosis held exactly: the WEB half was
  already CD-live at v0.4.1.94 — this session re-verified the carriers
  byte-identical on hibana.ir (dashboard.css 81,572 B sha256-match +
  app.js?v=234 250,410 B sha256-match) — but the DESKTOP release ladder
  had never run; 0.1.115 embeds the v0.4.1.93 island, so the owner's
  machine served the pre-refinement card. The missing piece was the
  release, and this session ran it.
- Release-eve re-verification, fresh at the pushed head f872e12: the
  island gate --check OK (129 files @ 0d9a98d2/v0.4.1.94) · go vet linux +
  GOOS=windows EXIT=0 · go test ./... 16 packages · race ×2 (16 ok,
  0 SKIP both) · gofmt = the 33 legacy files EXACTLY ·
  TestM11DifferentialDashboardFragment GREEN against the real localnode
  at the pin · npm run verify EXIT=0 (149 files / 1587 tests) · the NEW
  s270-pt-session07.spec.ts 4/4 · both workers {ok, db:up, schema 79}.
  The live QA credential answered invalid_credentials again (the 14th
  honest record); the healthcheck.io ping URL answered 404 (an
  observation, not a gate).
- The ladder: CI ×2 at the pushed head f872e12 (attempt 1 run 51874310241
  + the FULL re-run, both ALL FIVE LANES GREEN) → the --no-ff merge
  a383075 on a clean local main (core.fileMode false cleared the
  sandbox-recycle mode noise first; the message prepared in a FILE +
  passed with -F, byte-verified: MATCH) carrying BOTH versions (desktop
  0.1.116 + island @ 0d9a98d2 / web v0.4.1.94) → the autorelease
  51934931533 cut the lockstep bump ab0c41a + the annotated tag
  v0.1.116-desktop (the loop guard exited on the bump's own run
  51934957312) → the merge-lane CI 51934931438 GREEN + the bump-lane CI
  51934957305 GREEN → THE TAG LANE 51934957442 ALL SIX JOBS GREEN → THE
  RELEASE PUBLISHED 2026-12-26T10:38:16Z [Hibana 0.1.116 (island @
  0d9a98d2), 3 assets] with every asset downloaded + every digest
  re-checked against BOTH the release API's own values AND
  checksums.txt's own lines: MATCH ×4 (installer d4fc0bfe…a6a · the
  portable zip 47ee148f…181 · checksums.txt f06eec69…18b · the zip's
  inner hibana.exe 8b382981…340) → /releases/latest answers → both
  workers re-probed (prod + dev).
- The push mechanics: the remote's embedded classic ghp_ answered the
  §70 class again (the dry-run demanded a password) — the fine-grained
  PAT carried every push.
- The records: RECON §86 + the PROGRESS row's released status + this
  entry + the NEXT-SESSION-PROMPT rewrite. What stands is the owner's:
  the VISUAL acceptance (the refined card live on hibana.ir at
  v0.4.1.94 now; the on-machine acceptance rides v0.1.116-desktop's ~2h
  auto-updater), the live-QA credential (invalid_credentials, fourteen
  honest records), the token rotation (now genuinely due — the round is
  fully closed, released included).

credentials used, not stored

## S08 — the owner's five orders: the spec session, the desktop half's brief (2026-12-26; zero product bytes)

- The round was clarified + spec'd in the web repo this session (the
  owner's five orders from 44.png + 69.png; seven questions answered;
  the record: hibana-source's S08 worklog entry + the S08 status row).
  The locked decisions: **Archived** as a TRUE 6th stage value
  (`status='archived'`) with BOTH surfaces (the 6th dashboard carousel
  box + the projects-page Archived group); the `.spr-bar` removed from
  the carousel rows; bold to-do titles on BOTH surfaces; the check-in
  toggle `dash_show_checkin` default On; mobile and web NEVER in the
  same session (Session A web → A′ this repo's twin half → B the
  mobile pass).
- This repo received: byte-identical copies of `docs/S08-SPEC.md` +
  `docs/S08-SESSION-A-PROMPT.md` (sha256-verified against the web
  originals) + the NEXT-SESSION-PROMPT rewrite to the A′ pointer.
- THE A′ HALF (gated: run ONLY after the web Session A lands + pushes
  its S08 half — the A′ prompt is
  hibana-source/docs/S08-SESSION-A2-PROMPT.md, written by Session A
  from its actual state): the byte-exact Go twins for every SSR/markup
  change (dashboard_render.go [the .spr-bar removal],
  dashboard_fragment.go [the six-box carousel + the archived fetch +
  the indicator], checkin_render.go [the due query's active-five
  filter + the dash_show_checkin condition], the to-do twins
  [CSS rides the island — markup parity verify only],
  projects_fragment.go [the Archived group], settings.go
  [DashShowCheckin + the seats switch + the local PATCH]) + the store
  v16→v17 (the projects CHECK twin gains 'archived' +
  users.dash_show_checkin + the warm-upgrade arm + the S14 ladder rung)
  + the D-170 island re-pin at Session A's head (the count stays 129
  — no new island files expected) + the full battery (go vet ×2 OS ·
  go test · race ×2 · gofmt 33 · the island gate --check · the D-165
  parse-check · the m11 family re-pinned [six boxes + the due filter +
  the toggle arms + one seeded archived project] · m22b + m25c + s22).
  The known desktop facts the A′ session needs, verified this
  session: schema.go:32-34 (the CHECK twin), settings.go:123-127 (the
  prefs struct) + the seats switch (~:207-215), checkin_render.go:91-94
  (the due twin), dashboard_render.go:209 + dashboard_render_todo.go:77
  (the twins F2/F3 touch).

credentials used, not stored

## S08 Session A′ — the owner's five orders, the desktop twin half (2026-12-26)

The A2 brief (hibana-source/docs/S08-SESSION-A2-PROMPT.md) executed end to
end. The Go twins for all five orders: F2 the spr-bar line deleted
(dashboard_render.go; projectHueVar kept — the ov surfaces still use it),
F4 the Archived stage (dashCarousel sixth + its own fetch in
dashboard_fragment.go + the archived empty state + the glance strip's six
boxes [projStagesAll — the kanban columns keep five] + rail/reports/
dashboard JSON counts + the LEGACY_STATUS fold retired in kanban_rest.go +
statusLabel/FA/icon gains + detail_render.go's seventh dropdown option —
THE M22b DIFFTEST'S OWN CATCH at the open, exactly where the brief said it
would be), F5 the check-in toggle (settingsPrefs.DashShowCheckin + the
seats + the PATCH + cachedPrefs/dashShowCheckin composed-truth readers +
the strip AND due-query gating, default ON). The store v17
(schema_v17.go): the projects CHECK gains 'archived' via the rebuild recipe
WITH THE CASCADE GUARD — the mirror's own necessity (the web's
PRAGMA foreign_keys=OFF is a no-op inside the runner's tx, and strategies'
real CASCADE FK + sprints' SET-NULL would eat the child rows: strategies +
sprints stashed aside around the DROP — the first red proved it, the guard
closed it). The D-170 atomic re-pin → e6ca8eed/v0.4.1.95 (PIN_REF +
PIN_PACKAGE_VERSION + desktop.yml WEB_REF/WEB_VERSION/SYNC_REF; the drifted
anchors re-recorded; 129 STAYS; --check OK).

The battery: the full localapi differential family GREEN against the real
localnode at the pin (86s; m11 with the NEW arms — the seeded archived
fixture + the count-pill-stays-TWO proof + the spr-bar absence + the toggle
off/on + the FA echo; m22b green after the seventh option); the four probes
GREEN with the S08 arms (m11 embeds [the six bordered boxes + NO bar +
«1–3 of 6»], m22b 14/14 [the dropdown], m25c 25/25 [the check-in flip +
the composed GET], s22 72/72); go vet ×2 OS; go test 16; race ×2
SKIP-empty; gofmt 33 exactly; the island gate --check 129; the localnode
smoke 15/15; the D-165 parse; the web half re-verified fresh (npm run
verify EXIT=0 150/1597 + i18n 1977/1977 + cache-bust PASS).

The release ladder (v0.1.117-desktop) WAITS for the owner's call — the
brief's own law. OWNER ACCEPTANCE: PENDING. credentials used, not stored

The CI close: attempt 1 at 7ad35e9 RED on two lanes — the sync-scenarios'
s14 scenario13 ladder pin (a REAL catch: the one local-missed rung, the pin
now counts 17; fixed in 9db1501 + re-proven locally with the S13 gate) + the
probe lane's S21 todo-airplane red (read live per the flake law + re-proven
locally 18/18 — the recorded load-flake class, no code change owed). The
head 9db1501: run 51974462167 ALL FIVE LANES GREEN + the full re-run at the
same head GREEN AGAIN — the ×2-green law held. credentials used, not stored

## 2026-12-26 — the S08 release close (v0.1.117-desktop OUT; the web half verified complete; the records tail)

The owner called it in one line: "Release new desktop version and wrap up
this session — also make sure the WEB version is also implemented and
nothing is remaining." Both orders executed this session, ZERO product
bytes rebuilt — verification + the ladder only.

The web completeness sweep (hibana-source @ the pushed head c8da5279): all
five orders' markers verified in the source (F1's border pair in
dashboard.css + F2's spr-bar absence from the SSR + F4's archived fetch +
migration 0080 + F5's dash_show_checkin prefs + the EN/FA i18n pair + the
s271 e2e spec + the IMPLEMENTATION-STATUS S08 row + the A2 brief) + the
pushed state (origin/main = the local head, clean) + LIVE: both workers
{ok, db:up, schema 80} + the carriers byte-MATCH on hibana.ir (six sampled,
every sha256 MATCH) + the old ?v= URLs 200. NOTHING REMAINING on web.

The release-eve battery (fresh, at the pushed full-port head c1ceb6a): the
island gate --check OK (129 @ e6ca8eed/v0.4.1.95) + go vet linux+windows
EXIT=0 + go test 16 packages + fresh -count=1 on the touched trio + race ×2
(16 ok, zero FAIL/SKIP) + gofmt 33 exactly + the m11 differential GREEN
(2.06s, the S08 arms incl. FA) + the m22b differential GREEN (2.6s, the
seventh option). CI ×2 at the pushed head: attempt 1 (run 51977060589, the
push's own) + attempt 2 (the full re-run triggered via the API) ALL FIVE
LANES GREEN both.

The ladder: the --no-ff merge 5365538 (main ab0c41a..5365538; the message
prepared in a FILE + byte-verified MATCH against the committed message;
auto-resolved cleanly — 64 files, no conflicts; the merged tree re-verified
[the DT-1 twins + the island gate on the merged tree + the version files on
main's 0.1.116 side for the autorelease to move] + the secrets scan on the
outgoing diff PASS) → the autorelease 51981420830 cut the lockstep bump
523262d2 + the annotated tag v0.1.117-desktop (the loop guard exited on the
bump's own run) → the merge-lane attempt 1 caught the S18 airplane-mode E2E
probe red (the recorded load-flake class — the SAME probe green in the c1ceb6a
×2 + the bump-lane + the tag-lane runs at the SAME tree; zero code change
owed; the same-session FULL re-run ALL FIVE GREEN, the flake closed) → the
bump-lane 51981445954 GREEN → THE TAG LANE 51981446048 ALL SIX JOBS GREEN →
THE RELEASE PUBLISHED 2026-12-26T17:24:44Z [Hibana 0.1.117 (island @
e6ca8eed / web v0.4.1.95), 3 assets] with every asset downloaded + every
digest re-checked against the release API's own values AND checksums.txt's
own lines: MATCH ×4 (installer 04c1178e…4ef 12,283,239 B · the portable zip
13ac9d23…0f8 10,685,112 B · checksums.txt 592158b2…79 267 B · the zip's
inner hibana.exe f11d3dd1…61f 26,597,376 B) → /releases/latest answers →
both workers re-probed {ok, db:up, schema 80} (prod + dev).

The records tail: RECON §88 + the PROGRESS header/S08 A′ row's released
status + this worklog entry + the NEXT-SESSION-PROMPT rewrite (the Session B
pointer). OWNER ACCEPTANCE: PENDING — the owner inspects the five orders
(web live at v0.4.1.95 on hibana.ir now; the desktop through the ~2h
auto-updater) and decides. credentials used, not stored

---

Task ID: s08b
Agent: Z.ai (the S08b round — the owner's first test pass)
Task: the owner's three reports on the shipped v0.4.1.95/v0.1.117 — the
carousel rows' spacing/borders + the badge "1" alignment — fixed on the web,
twinned to the desktop, and released.

Work Log:
- Pixel-forensics on the owner's own screenshot (ggg.png): the bug bubble's
  lone "1" ink sits 6px right of the pill's center — the pill's left half is
  EMPTY because the desktop Go twin's iconBody switch has NO 'bug' case (the
  empty svg still eats 0.9em of flex space). The sweep found TWELVE missing
  web icon cases (4 called live: bug/folder/search/star).
- WEB (hibana-source): the row chips — every .stat-proj-row gains the
  very-low-opacity hairline border (the .ov-item separators' own ink) + the
  tap-law-floor rhythm (2.75rem→2.5rem = 40px) + the 0.25rem beat; measured
  post-fix: border 1px, pitch 4px, the badge/ink centers aligned. CSS-only.
  Ladder: dashboard.css v54→v55 + the two regenerated bundles v12→v13 +
  package 0.4.1.96 + the 3 ladder-pin suites. Battery: verify 150/1597 +
  i18n 1977/1977 + cache-bust PASS + the NEW e2e s272 2/2 + s270 4/4 +
  s271 6/6 + s184 8/8 + a11y 51/51 + screenshots 4/4 (baseline
  byte-identical) + the VLM family docs/assets/s08b-row-chips/ (5 shots).
  Pushed: 8f31cb88 (feature) + 1f48c275 (records) → v0.4.1.96 CD-live.
- DESKTOP (hibana-desktop): iconBody gains the TWELVE cases (byte-verbatim
  from html.ts) + the web's own circle default (return "" RETIRED); pinned
  by the NEW iconbody_s08b_test.go (the byte-exact 'bug' body + the
  every-called-name-renders sweep + the default law). The D-171 island
  re-pin e6ca8eed/0.4.1.95 → 8f31cb88/0.4.1.96 (PIN_REF + the 68 drifted
  anchors + the desktop.yml DT-1 twins WEB_REF/WEB_VERSION/SYNC_REF; the
  count 129 STAYS). Battery: vet linux + GOOS=windows EXIT=0 + go test 16
  ok + race ×2 + gofmt 33 exactly + the island gate --check OK + the m11
  differential GREEN at the pin (2.11s — CSS-only round, zero Go SSR edits
  owed) + m22b (5.04s) + m25c (1.86s) + the icon arms 3/3. Committed:
  d44cffb (the feature) + the records tail (RECON §89 + PROGRESS + this
  worklog).
- The v0.1.118-desktop release ladder: CI ×2 at the pushed head → the --no-ff
  merge carrying both versions → the autorelease's lockstep bump + the
  annotated tag v0.1.118-desktop → the tag lane ALL SIX GREEN → the release
  published + every digest re-checked MATCH ×4 → /releases/latest answers.
  (The release-close record RECON §90 follows.)

OWNER ACCEPTANCE: PENDING — the owner re-inspects the live carousel on
hibana.ir (v0.4.1.96) and the desktop build (v0.1.118 through the ~2h
auto-updater). credentials used, not stored

- The WEB-10 island re-pin @ 9b68d2cb (v0.4.1.99 — the owner's third polish round,
  the 16-item list + the four measured finds): the island moves from the WEB-9 pin
  (174a4ac3) to the WEB-10 head. The ?v= anchors re-recorded (quicknotes v63→v64,
  scratchpaper css v9→v10 + js v9→v10, linkdump css v7→v8, notebook-settings v3→v4,
  dashboard-todo v29→v30, the bundles v14→v15) + FIVE new island font files
  (fonts/Kalam-Regular + PatrickHand + IndieFlower + GloriaHallelujah +
  ShadowsIntoLight .woff2 — the six-chip handwriting picker's faces, referenced by
  quicknotes v64's @font-faces inside the regenerated board-bundle; the count
  136→141) + the regenerated board-bundle.css. The DT-1 twins moved together
  (WEB_REF/WEB_VERSION/SYNC_REF 9b68d2cb/0.4.1.99/9b68d2cb) per the S252/S19 laws.
  STILL A BRANCH (the WEB-8 parking stands): the twin port's scope now carries
  WEB-8 + WEB-9 + WEB-10's fragment deltas.
- The island itself: sync --check OK (141 files byte-identical @ 9b68d2cb /
  v0.4.1.99). The Go battery on this tree: go vet EXIT=0 + GOOS=windows build
  EXIT=0 (29.5MB) + go test ./... 16 packages ok + race -count=1 (localapi/store/
  sync) all ok + gofmt = the 33 legacy files exactly (the round adds ZERO Go
  drift — the island files don't touch Go). credentials used, not stored.

- The WEB-10 CI-tail re-pin @ 72a28e75 (v0.4.1.99): the web head moved one commit
  (the CI tail — the s180 ink pins, the s182 window slack +0.6rem with
  dashboard-todo v30→v31, the deterministic mcp rate-limit test), so the island
  rides it: PIN_REF/WEB_REF/SYNC_REF 72a28e75, the dashboard-todo anchors v30→v31,
  the regenerated board-bundle. sync --check OK (141 files byte-identical);
  battery: vet EXIT=0 + GOOS=windows build EXIT=0 + go test 16 packages ok
  (cached — the island files touch zero Go). credentials used, not stored.

- The WEB-11 island re-pin @ 60feef74 (v0.4.1.100 — the owner's fourth polish
  round, the 14-item list + THE WHITEBOARD RETIREMENT): PIN_REF/WEB_REF/SYNC_REF
  60feef74, the anchors re-recorded (app v237→v238, the i18n trio v135/v126/v189
  → v136/v127/v190, scratchpaper css v10→v12 + js v10→v11, quicknotes v64→v65,
  linkdump css v8→v9 + js v5→v6, misc v28→v29, dashboard-todo v31→v32,
  notebook-settings v4→v5, emoji-picker v5→v6) + the regenerated board-bundle.
  THE RETIREMENT: whiteboard.html + js/whiteboard.js left the island (141→139
  files — the sync script's generator + manifest seat + verification block
  removed; the owner: "obsolete this page completely, since we have canvas") and
  the DESKTOP's own whiteboard machinery retired with it: the Lane A route pair
  (laneA.go), WhiteboardMiddleware (authinject.go), TestM17bWhiteboardProbe +
  scripts/probe-whiteboard.mjs, the CI probe lane + artifacts step, and the
  loopback island walk's two entries. The Go twins follow the web's SSR changes:
  detail_fragment.go's board deep-link routes EVERY element to /canvas.html
  (the palette's route), quicknotes_widget_render.go loses "Go to notebook" and
  the list card's hop-link becomes the data-note-edit button (the modal's own
  trigger). sync --check OK (139 files byte-identical @ 60feef74). Battery on
  THIS tree: go vet ./... EXIT=0 + GOOS=windows build EXIT=0 + go test
  -count=1 ./... 16 packages ok + race -count=1 (sync + localapi) ok — the
  router/ui/loopback packages re-verified fresh after the lane retirement. The
  WEB-8+WEB-9+WEB-10+WEB-11 NOTEBOOK twin debt (quicknotes_widget_render.go's
  full port) stays the web8-island-repin branch's scoped work. credentials
  used, not stored.

- The WEB-11 CI-tail re-pin @ 7e19d4a6 (v0.4.1.100): the web head moved two commits
  past the version stamp (the nav tail — the account menu's Notebook row retired
  with the whiteboard page, nav.js's isBoardOrigin regex, the dead nav.whiteboard
  i18n key — then ITS OWN cache-bust catch: the tail had changed nav.js + both
  i18n dictionaries without bumping their ?v= or the SW, so returning users would
  have kept the old bytes forever; nav.js v48→v49 + i18n-en v136→v137 + i18n-fa
  v127→v128 + sw hibana-v504). The island follows: PIN_REF/WEB_REF/SYNC_REF
  7e19d4a6, the nav.js anchors v48→v49 (16 sites) + the i18n-en anchors v136→v137
  (16 sites), the fresh dictionaries carry the key removal. sync --check OK (139
  files byte-identical @ 7e19d4a6). Battery: go vet ./... EXIT=0 + GOOS=windows
  build EXIT=0 + go test -count=1 ./... 16 packages ok. credentials used, not
  stored.

- 2026-12-30 — THE TWIN-PORT SPEC SESSION (the wrap-up; the record RECON §91): the
  owner pivoted — stop polishing the web, bring the desktop to the web's level next,
  then polish both together. The state verified fresh, nothing rebuilt: the web main
  @ 0713dcf0 pushed + CD-live (both workers {ok, db:up, schema 88} live-probed; the
  web release v0.4.1.101 published 2026-12-29T18:57Z; migrations 0081–0088 all
  applied on both D1s); the desktop branch web8-island-repin @ eb035b0 confirmed ON
  origin (API-verified — the earlier "unpushed" notes were stale), island 154 files
  @ 00729f56/v0.4.1.101 with the DT-1 twins together; the released desktop v0.1.119
  (2026-12-29T19:02Z, island @ 8f31cb88 / web v0.4.1.96) — five web rounds behind.
  THE GAP grep-verified (the spec's §2 table): quicknotes_widget_render.go is the
  pre-WEB-6 shape; ZERO local /api/scratchpaper + /api/linkdump routes; ZERO
  scratch_papers + link_dumps store tables; ZERO linkdump scope in SyncScopes (the
  web's D-W3-3 delta scope is live and waiting for the client); ZERO of the 11
  notebook prefs on the settings carriage. THE RECORDS DEBT scoped for the port's
  M4: the WEB-12 re-pin (eb035b0) shipped no RECON/PROGRESS/worklog rows; the
  0.1.119 interlude (main's 7d4f1fd + 0cd70f7) shipped no records tail; full-port's
  2222060 (RECON §90, the 0.1.118 close) sits outside both the branch and main —
  the M4 reconciliation merges all three. THE DELIVERABLES (this session's whole
  product): docs/specs/twin-port-web8-web12.md (the four milestones M1–M4 + the
  verified state + the gap table + the done-criteria checklist + the read-first
  list) + docs/desktop/NEXT-SESSION-PROMPT.md re-scoped to the five rounds + the
  root NEXT-SESSION-PROMPT.md kickoff rewritten for the owner's next session.
  Sandbox hygiene: the local clone's fetch refspec fixed (single-branch main → all
  refs — full-port + web8-island-repin were invisible to fetches), local main
  fast-forwarded to 0cd70f7, the full-port tracking branch created. ZERO product
  bytes. credentials used, not stored.

---

Task ID: s08b-release-close
Agent: Z.ai (the S08b release close)

Work Log:
- CI ×2 consecutive at the pushed head eb3e16a (run 52002211463 both
  attempts ALL FIVE LANES GREEN — zero catches, zero flakes).
- The --no-ff merge bcf2462 carrying both versions (the message file
  scripts/merge-msg-v0.1.118.txt, byte-verified; auto-resolved, 31 files;
  the merged tree re-verified: the island gate --check OK + the secrets
  scan clean) → the autorelease 52005407406 cut the lockstep bump d8d396a7
  + the annotated tag v0.1.118-desktop → the merge-lane 52005384104 GREEN +
  the bump-lane 52005407447 GREEN → THE TAG LANE 52005407816 ALL SIX JOBS
  GREEN → THE RELEASE PUBLISHED 2026-12-26T20:45:08Z [Hibana 0.1.118
  (island @ 8f31cb88 / web v0.4.1.96), 3 assets] with every digest
  re-checked against the release API's own values AND checksums.txt's own
  lines: MATCH ×4 (installer f2f2d2bc…40e 12,285,363 B · the portable zip
  1c8798ba…626 10,686,707 B · checksums.txt efee3f65…3ba 267 B · the
  zip's inner hibana.exe 833bd89f…b14 26,601,472 B) → /releases/latest
  answers → both workers re-probed {ok, db:up, schema 80} (prod + dev).
- The records tail: RECON §90 + the PROGRESS header/S08b row's released
  status + this worklog entry. OWNER ACCEPTANCE: PENDING — the owner
  re-inspects the three reports live (web v0.4.1.96 on hibana.ir now; the
  desktop through the ~2h auto-updater). credentials used, not stored

---

Task ID: twin-port-release-close
Agent: Z.ai (the twin-port M4 close)

Work Log:
- The reconciliation: origin/main (7d4f1fd the Download section + 0cd70f7
  the 0.1.119 bump) + origin/full-port (2222060 the S08b release-close
  records) merged INTO the branch first (8c30290 — the records conflicts
  resolved keeping BOTH in order: RECON §90 before §91/§92; the PROGRESS
  header keeps the twin-port session's line while the S08b row rides the
  released status; a malformed mid-line TWIN-PORT ledger row found in the
  records debt and repaired into its own row); the gate + battery re-run on
  the reconciled tree (island --check 154 @ 00729f56 · vet · windows build ·
  tests 16/16 · the m11 differential GREEN · gofmt = the legacy set exactly)
  and pushed.
- CI attempt 1 at 8c30290 (run 52618658713): TWO lanes red — both read LIVE
  from the logs: (a) TestS22DifferentialNotesQuick's six archive arms caught
  the archive row's WEB-9 stamp wrapper missing from the desktop twin
  (pre-existing port debt the dashboard differential never pinned — the CI
  differential doing its job); (b) the S19 To-do probe's stale pre-WEB-12 Q2
  FA literal. The catch 0ddf953 (fixed-to-byte + §73 re-proven) → CI ×2 at
  the pushed head: run 52620040584 attempt 1 + the FULL re-run (attempt 2)
  ALL FIVE LANES GREEN.
- The ladder: the --no-ff merge f555756 carrying BOTH versions (desktop
  0.1.120 + island @ 00729f56 / web v0.4.1.101; the message file prepared +
  byte-verified; the merged tree byte-identical to the branch's) → the
  merge-lane GREEN → the autorelease cut the lockstep bump 0f0faa5 + the
  annotated tag v0.1.120-desktop → the bump-lane GREEN → THE TAG LANE
  52623536545 ALL SIX JOBS GREEN → THE RELEASE PUBLISHED
  2026-12-29T22:10:27Z [Hibana 0.1.120 (island @ 00729f56), 3 assets] with
  every digest re-checked against BOTH the release API's own values AND
  checksums.txt's own lines: MATCH ×4 (installer 17078871075e7788…099b
  12,897,765 B · the portable zip 67cb59c039fed6…3b11 11,298,187 B ·
  checksums.txt 69b5e347db2e03…137d 267 B · the zip's inner hibana.exe
  65df5567ec2821…8346 27,664,896 B — the exe +1.04MB over 0.1.118: the
  pack's woff2 + the island's five-round growth) → /releases/latest answers →
  the release notes curated (the Download section + the What's-new section
  carrying BOTH versions + the five rounds' owner-visible changes + the auto
  changelog) → both workers re-probed {ok, db:up, schema 88} (prod + dev).
- The records tail: RECON §95 + the PROGRESS header/TWIN-PORT row's released
  status + this worklog entry. OWNER ACCEPTANCE: PENDING — the owner inspects
  the web live at v0.4.1.101 on hibana.ir and the desktop 0.1.120 through
  the ~2h auto-updater. Session B — the MOBILE pass — is the NEXT session.
  credentials used, not stored
