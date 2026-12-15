> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — The D-06 settings family (the web Settings page offline — the owner's four-part order part C, the "multi-session mirror race")

**Status: OPEN — the owner's four answers recorded in-session at the ask-clarify
ritual (2026-12-15): the two-session slice (M25b the web seams + the desktop data
half, M25c the page half + the flips + the release), the FULL-NINE offline depth,
the 29 server-only rows KEEP their recorded rule-outs, and the tags-create wire
behavior PINNED as-is.** The four answers are the decision rows D-166…D-169 in
PROGRESS; the evidence base is `docs/audits/2026-12-15-settings-family-audit.md`
(read its §1 section map, §2 data verdict, §3 mutation map and finds, §4 verdict
before building). NO migration is in this round anywhere — rule 4's approval
ritual is not triggered.

---

## 1. Goal

Take the register's biggest remaining gateway block offline: **the D-06 settings
family — section A page row 24 (/settings.html, the heaviest still-gateway
surface) + nine of its 38 endpoint rows** flip OFFLINE (GET/PATCH /api/settings ·
GET /api/settings/overview · the trash trio GET/empty/purge · the avatar trio
PUT/DELETE/file), the strict counts move **OFFLINE 163 → 172 · ONLINE 54 → 45**
(re-tallied by script over the table), and the register's D-06 line refreshes the
same way decision 66's did: **29 rows (the 22 MCP-settings rows, the Telegram
link trio, the Obsidian import, the three file exports) KEEP their recorded
rule-outs with re-verified reasons** — mirror only what has an offline story.
Carried by release **v0.1.99** under the merge law.

## 2. Scope / out of scope

**In scope, M25b (the web seams + the desktop data half — its own session behind
a start prompt):**

- **The web half (hibana-source main, web-first per the shared-feature law):**
  the two AP-32 stamp seams at settings.ts:291/:316 — the trash purge/empty arms'
  `UPDATE quick_notes SET project_id = NULL …` sweeps gain `updated_at = ?` (the
  S05 seam class; every sibling null-out stamps — categories.ts:192,
  projects/index.ts:659, vault/folders.ts:188, mcp/undo.ts:247/:264; `quick_notes`
  is a delta family, so the stamp is what lets every desktop learn the swept
  attach is gone). Code-only, zero public JS/CSS/HTML bytes, no migration. A
  small battery arm (both adapters) proves the round-trip: after a trash purge of
  a project with attached notes, the swept notes' updated_at moves past a
  pre-pull watermark (the delta re-serves them). The version bump rides the code
  commit (the M17/M21/M23 shape) → the web release **v0.4.1.78**.
- **The re-pin (the M22 ritual's shape verbatim):** PIN_REF 77dc7084 → the M25b
  source head + PIN_PACKAGE_VERSION 0.4.1.77 → 0.4.1.78 + the desktop.yml
  WEB_REF/WEB_VERSION/SYNC_REF twins moved together — the SIXTH genuine
  wire-generation move since S19, carrying the AP-32 seams alone. The island
  re-synced; the island gate `--check` green at the new pin.
- **The desktop data half:**
  - **THE 4TH CHROME ENTRY** — the settings overview joins the chrome class:
    `internal/sync/chrome.go`'s `chromeRefreshPaths` gains `/api/settings/overview`
    (cache name `settings_overview`) + `internal/localapi/chrome.go`'s
    `chromeNames` gains the pair — both pinned contracts extended additively (the
    shared cache-row contract named in chrome.go's own comment). Offline the
    localapi serves the cached body VERBATIM (the chrome law); a never-captured
    cache answers the honest desktop_offline 503, never a fake. The round's
    RefreshChrome refreshes it with the trio.
  - **GET /api/settings (the composing arm)** — the prefs answer composed from
    the cached overview's prefs slice + the pending-prefs seats (below), the
    S75 shape byte-for-byte (each field the wire serves). The differential
    battery pins it against the real localnode wire for the same user state.
  - **PATCH /api/settings (the queued arm, the D-04=A local-first law
    generalized)** — validate the web's prefsSchema grammar verbatim
    (language_pref enum · calendar derived via the same fa→shamsi rule ·
    timezone ≤64 · dash_show_* 0|1 · dash_order regex) → apply LOCALLY (the
    language seat the sheet already owns — `SetLangPersist`'s law, so the sheet
    and the page never disagree — plus a pending-prefs meta row for the other
    fields; the GET arms compose cache + seats, the local truth winning until the
    round refresh confirms) → queue the op (kind `settings.patch`, payload = the
    validated body verbatim) → answer the wire's own shapes: JSON `{ok:true}` /
    the htmx toast arm (isHtmx, the wire's `toastHtml('Preferences saved', …)`).
    NO 409 class — the route is LWW by nature (no ids); the drain replays and
    drops on 2xx, then RefreshChrome re-caches.
  - **GET /api/settings/trash (the composing arm)** — collectTrashItems' EXACT
    shape from the mirror (projects + quick_notes + sadhana_tasks rows with
    deleted_at, per-family LIMIT 50, the list-wide 100, days_left, the note
    snippet rule incl. the list-kind JSON first-line parse), served FRESH from
    the mirror (never the stale cache slice) + **the age-out view filter**: rows
    with deleted_at older than the 7-day window drop from the listing (SYNC.md
    §4's recorded doctrine — the mirror's trash view ages out on the server's
    own cron schedule; live rows are never touched, ghosts never surface).
  - **POST /api/settings/trash/purge + /trash/empty (the queued arms)** — the
    local truth applies immediately (the project/note/todo rows drop from the
    mirror + the AP-32 null-out sweep applies locally WITH the local stamps —
    byte-parity with the seamed web behavior), the op queues (kinds
    `settings.trash_purge` / `settings.trash_empty`, payload = the wire's own
    body), the answers are the wire's shapes ({ok,kind,id} / {ok,purgedProjects,
    purgedNotes,purgedTodos} — the counts the LOCAL drops produced, the honest
    local truth). The drain: 200 → drop; 404 (the cron got there first — the
    residue class) → drop + surface, the recorded shape.
  - **THE AVATAR TRIO (the logo/banner family's shape verbatim):** PUT —
    validate {dataBase64 ≤3.5MB, mimeType png|jpeg|webp} + the SEC-9 sniff
    parity → enqueue the media queue's `avatar` kind + **the instant cache
    write** (`avatar` key — the queued bytes serve through the file GET the
    moment the queue holds them) → answer `{"ok":true}` (the queued shape; the
    wire's `path` key is the server's own mint — a queued upload cannot know it,
    the logo family's standing answer class; the page's own handler is verified
    body-agnostic, `if (!r.ok) throw` + the overview re-read). DELETE — clear
    locally (the pending-avatar seat) + queue the op; answer `{ok:true}`. GET
    /avatar/file — the cache-lane law: a QUEUED upload serves its own bytes;
    else the cached bytes (filled online through the wire seam, one wire touch
    per avatar generation); no avatar → the honest 404; never a placeholder
    fake (the page's own broken-img state is the honest render).
  - **THE COMPOSED ME SLICE** — the localapi's `/api/auth/me` + overview arms
    compose the cached me with the pending seats: a queued avatar upload marks
    `avatar_path` with an honestly-named pending marker (never a fake server
    path — `pic = !!user.avatar_path` renders and the file GET serves the real
    queued bytes), and the pending prefs seats ride the prefs slices. The
    differential battery pins the composed shapes.
  - **THE M25b BATTERY** (the M24 five-arm shape): the GET prefs arm byte-equal
    live vs local · the trash listing byte-equal live vs local (same seeded
    state) · the age-out filter arm (an 8-day-old deleted row never lists) ·
    the queued PATCH round-trip (local apply + the drain + the RefreshChrome
    convergence — the S05-class seam proven end to end: the swept note's
    updated_at moves past a pre-pull watermark ON THE WIRE) · the avatar queued
    trio (the instant bytes + the drain verdict — the honest GITHUB-ONLY note:
    the localnode has no `cfg.github.token`, so the wire's happy-path PUT body
    is honestly unprovable in the battery; the arm pins the queued shape, the
    same class the M22b logo arm recorded). **The lane line in the SAME commit
    (the F-7 law): ^TestM25bDifferentialSettings$ joins the sync-scenarios
    lane's localapi -run list.**
- **The records tail (M25b):** RECON §57 + SYNC's M25b note (the chrome
  QUARTET — the 4th entry's contract + the queued-prefs/avatar/trash op kinds +
  the age-out doctrine arm) + the PROGRESS M25b row + the worklog block + the
  M25c NEXT-SESSION-PROMPT.

**In scope, M25c (the page half + the flips + the release — its own session):**
see §5's checklist.

**Out of scope:** the 29 rule-out rows (D-168 — no MCP display mirroring, no
offline json/md/csv/obsidian.zip exports, no Telegram-link/Invites/Obsidian
offline arms, no password-change offline arm); the web tags-create fragment fix
(D-169 — the battery PINS the wire's 201-JSON-into-#taglist behavior; a fix is a
named later round if the owner asks); any migration (none needed); the auth
pages family; decision 133's notifications page (the owner's order part D, the
next round after this one); the D2 human round; any web UI byte (zero public
JS/CSS/HTML changes beyond the two stamp seams).

## 3. Decisions

- **D-166 (the round's slicing, the owner's answer):** M25b = the web seams +
  the re-pin + the desktop data half (the battery + the lane line; NO release —
  the row flips and the release ride M25c); M25c = the page embed + the probes +
  the PARITY flips + the v0.1.99 release. The M21/M22/M22b precedent shape.
- **D-167 (the offline depth, the owner's answer):** the FULL NINE —
  GET/PATCH /api/settings, GET /api/settings/overview, the trash trio, and the
  avatar trio all flip OFFLINE; the avatar rides the media-queue + cache-lane
  classes (the logo/banner family's own precedents), the prefs ride the
  chrome-cache + local-first-seat classes, the trash rides the mirror.
- **D-168 (the server-only sections, the owner's answer):** KEEP the recorded
  rule-outs — the 22 MCP rows (the server's live consent control plane), the
  Telegram link trio (the webhook's own surface), the Obsidian import (a
  server-side file lane), the three file exports (the .ics precedent stays the
  one offline export, M7's), the auth-family rows the page hosts (invites,
  password). The register's D-06 line refreshes its reason the same way decision
  66's did — a named partial close, never a silent gap.
- **D-169 (the tags-create wire behavior, the owner's answer):** PIN AS-IS —
  the differential battery pins the wire's truth (the 201 JSON answer swapped
  into #taglist until the next reload); the web fix (a 201 fragment arm or an
  HX-Trigger re-get) is a named later round if the owner asks. Recorded as the
  audit's §3 second find.
- **Standing laws carried:** the re-pin law (the twins move together, only at
  M25b's landed web half); the chrome-cache law (verbatim bodies, honest 503
  when never captured, only 2xx cached); the differential law (byte-parity with
  the wire, the GITHUB-ONLY honest exception class recorded where it applies);
  the local-first D-04=A law (a preference flip never needs the network); the
  no-double-write tombstone doctrine (the purge arms owe NO tombstone — the
  soft-delete moment already wrote one; SYNC.md §4's residue law + the age-out
  arm); the F-7 lane-line atomicity; the decision-143 amendment class (a test
  whose subject page leaves a class moves WITH the lane, one recorded reason
  each); the D-165 parse-check law (any desktop.yml edit parse-checked before
  the push); the merge law (the notes carry BOTH versions).

## 4. Work items — M25b (one session, six items)

1. **W1 — the web seams (hibana-source):** the two stamp lines + the battery
   arm + `npm run verify` green + the version bump 0.4.1.78 + the push → CI/CD
   green → the release lane → the source records tail (Changelogs row + the §1
   chain + worklog M25b).
2. **W2 — the re-pin:** the pin consts + the desktop.yml twins + the island
   re-sync + the island gate `--check` green at the new head (119 → the grown
   count recorded).
3. **W3 — the 4th chrome entry + the trash listing arm** (the two reads): the
   sync-side refresh path + the localapi cache row + the composing trash arm
   with the age-out filter.
4. **W4 — the queued write family:** the PATCH prefs arm + the seats, the
   trash purge/empty arms + the local AP-32 sweep, the avatar trio through the
   media queue + the cache lane, the composed me slice.
5. **W5 — the M25b battery + the lane line in the SAME commit** (the F-7 law);
   the standing teeth at the change (gofmt = the 34 · vet linux+windows ·
   `go test -race ./...` with the '--- SKIP:' grep · the island gate ×2 · the
   secrets scan); the batteries green ×2 consecutive against the REAL localnode
   at the new pin with the gate env.
6. **W6 — the records tail:** RECON §57 + SYNC's M25b note + the PROGRESS
   M25b row + the worklog block + the M25c NEXT-SESSION-PROMPT. NO release
   this session (the merge law waits for M25c's fully-green checklist).

## 5. M25c's checklist (the page half — recorded here so the next session's
prompt can point at it)

- [ ] **The island embed:** settings.html through the pipeline at the SAME pin
      (the M22b project.html precedent) — the page's own needs class (htmx
      KEPT: the tags/cards' own transport; Alpine KEPT: the page's x-data
      contract — prefs/views/account/avatar/telegram/invites/mcpSettings;
      image-resize.js KEPT: the avatar's client-side square-crop), the desktop
      sheet's own inserts untouched (desktop-settings.js/css are island files
      already), the drift gates green, the island gate ×2.
- [ ] **THE LANE A LANE (the M17b/M22b lesson — the lane lands WITH the
      probe, never the doc alone):** laneA.go's dispatch + loopback.go's
      islandDocPaths pair + the settings middleware's login bridge (the
      ProjectDetailMiddleware class) — /settings + /settings.html.
- [ ] **The chips fragment arm:** GET /api/tags' HX chips arm (chipsHtml
      ported byte-exact from tags.ts:79 — the fragment law, EN+FA) — the S16
      round's own "NOT owned" gap closes; the create form's flow PINS the
      wire's observed behavior (D-169).
- [ ] **The honest offline cards:** the server-only sections degrade honestly
      — invites/telegram-link/import/exports/MCP/password answer their own
      error states through the dead-wire (the placeholder/dead-wire classes,
      never a fake); the overview cache serves the last-known slices (the
      chrome doctrine); .ics stays offline (M7).
- [ ] **The probe:** probe-settings grows the page's offline story (the
      settings-page.js boot through the localapi arms + the offline prefs
      flip + the trash panel from the mirror + the restore round + the queued
      purge/empty + the avatar queued round + the FA pass) — every probe run
      ×2 consecutive; the S10 amendments per the decision-143 class (the
      probe-online:settings row's hosts move to the remaining gateway
      surfaces, one recorded reason each).
- [ ] **THE PARITY FLIPS:** page row 24 + the nine endpoint rows → OFFLINE;
      the register's D-06 line refreshes (38 → 29, the rule-out reasons
      re-verified — the decision-66 refresh class); the counts re-tallied by
      script (**OFFLINE 163 → 172 · ONLINE 54 → 45**; 45 = 10 auth + 3
      server-side integrations + 29 D-06 remainder + 1 decision-107 + 1
      decision-154c + 1 §38.1 search); parity-gen's seed.
- [ ] **The standing teeth** at the change + **the release v0.1.99 through the
      merge law** (CI green at the pushed head all five lanes → the --no-ff
      merge carrying BOTH versions → the autorelease bump + the tag lane green
      → every asset digest re-checked → /releases/latest answers) → the records
      tail + the D-round NEXT-SESSION-PROMPT (decision 133's notifications
      page — the owner's order part D).

## 6. Done-criteria — the round (both sessions)

- [ ] The web seams: both null-out sweeps stamp; the battery proves the delta
      re-serves the swept notes; zero public bytes; verify green; v0.4.1.78
      released; both workers health re-probed.
- [ ] The re-pin: the twins moved together; the island gate green; the pin law
      held (no re-apply of any migration, no D1 touches).
- [ ] The 4th chrome entry: the overview cached + refreshed every round +
      served verbatim offline; the never-captured 503 honest.
- [ ] The reads: GET /api/settings + GET /api/settings/trash byte-equal the
      wire for the same state (the battery arms); the age-out filter proven.
- [ ] The writes: the queued PATCH/purge/empty/avatar arms answer the wire's
      shapes, apply the local truth, and drain (the battery arms + the drain
      verdicts).
- [ ] The battery in the CI lane (F-7); the batteries green ×2 consecutive
      with the gate env against the real localnode at the new pin.
- [ ] The page: settings.html an island document with the Lane A lane; the
      offline story proven by the probe ×2; the honest cards verified.
- [ ] The flips: the exact nine rows + page 24; the counts 172/45 re-tallied
      by script; the register refreshed.
- [ ] The release v0.1.99 confirmed end to end (the merge law's checklist).
- [ ] The records tails (RECON + SYNC + PROGRESS + worklog) + the D-round
      NEXT-SESSION-PROMPT.

**Exit checks (the M25 ritual session — this doc's own):** the standing teeth
re-run on the desktop tree at its unmoved pin (gofmt = the 34 legacy files
exactly · vet linux+windows · `go test -race ./...` with 0 '--- SKIP:' lines ·
the island gate `--check` at 77dc7084 · the secrets scan on every staged diff);
C1 after every logical step; C2 at session end; NO desktop release, NO re-pin,
ZERO product bytes (the ritual's own law — the pin + SYNC_REF unmoved at
77dc7084 until M25b's own landed web half).
