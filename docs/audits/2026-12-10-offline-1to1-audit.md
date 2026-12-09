> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# The offline & 1:1 audit (M2 — 2026-12-10)

The owner's directive this round: *"first we need to make sure desktop port is
full 1:1 version of web and full offline access"* — then, on that base, shared
features for both apps. This audit is the measured truth that the program spec
(`docs/specs/offline-1to1.md`) is built on.

**Baseline:** full-port `3b23485` (v0.1.79-desktop released 2026-12-09, lane run
#212 all green), island pin `e0cbfc15`/v0.4.1.67, hibana-source main `e0cbfc15`
(= the pin = SYNC_REF), PARITY **281 Done · 20 n/a · 0 grey**. Read-only session —
no code changed. Three sweeps (offline capability, sync triggers/UX, 1:1 parity);
every claim carries file:line evidence from the tree at that head.

---

## 1. What is already true (the base the program builds on)

- **The four core areas are fully offline on a warm mirror.** The pages are Lane A
  (bundled island documents — zero network to render, fonts vendored), the data is
  Lane B (local SQLite mirror, schema v7), and **every write lands locally and
  queues in the same transaction**: outbox v2 (with reorder-collapse, create→edit→delete
  cancel-out, consecutive-patch merge — `internal/store/outbox_v2.go:1-27`) or the
  media queue (banners/screenshots — its own table, S25). Families owned offline:
  Kanban board (tasks, labels, sprints, strategies, categories, archives, screenshots
  metadata), Sprint timeline, To-do/Sadhana in full (board, archive overlay, focus
  view, recurrence resets at load, journal, quadrant ops), Notes in full (QuickNotes +
  Vault lifecycle, folders, trash/restore/purge, export.md, imports), Ideas (shelf,
  folders, duplicate-check, create/move/pin/delete, banner via the media queue).
- **The sync engine is real and battle-tested.** Delta pull with cursor + ETag/304
  (`internal/sync/pull.go`), FIFO drain with the full status vocabulary (401 relogin
  resume, 403 surface, 404 drop+repull, 409 drop+surface, 429 windowed, 5×5xx
  dead-letter with Retry, transport→hold — never lost), media drain in the same round
  serializer, boot `RequeueInflight` sweep. The scenario batteries pin restart
  mid-drain (S18), the To-do airplane E2E (S18/S21), LWW rebase + delete-vs-edit
  conflicts with the Restore-as-new/Discard sheet (S14/S21), notes/vault scenarios
  (S23), the ideas round (S24/S25).
- **The sync UX exists.** A labeled toolbar **Sync button** with a pending/fail count
  badge (`frontend/dist/index.html:591-605`), a proof modal with three live steps and
  honest verdict codes (`internal/sync/round.go:88-94`), a settings "Sync now"
  (`index.html:374`), the quiet line ("N change(s) waiting to send" / "Offline —
  changes are saved on this computer"), per-card pending/syncing/synced/failed badges
  with real Retry pills, the sheet with named held ops + dead ops Retry + the
  "Needs your attention" conflict list, EN/FA + RTL + reduced-motion.
- **Auto-sync today:** a full round at app boot (`main.go:512` → syncLoop ~`:1292`),
  the 5-minute cadence (`pullEvery`, `main.go:84` + `:1293`), a post-login pull
  (`main.go:458-477`), and the adaptive drain-backoff timer (1s→60s + jitter, only
  armed when work is held — `outbox.go:377-393`).
- **Offline surfaces already pinned by tests** (do not re-spec): the S18 airplane
  E2E (`scripts/probe-airplane.mjs` + `internal/loopback/s18_test.go`), the S21
  To-do airplane (`probe-todoair.mjs`), the S10 offline page/banner battery
  (`probe-online.mjs`), the offline-reload probes (todo/sparks/notes/media), the
  capture-window offline smoke (S28).

## 2. The offline gaps (ranked by user impact)

1. **G1 — Offline boot locks the user out. THE headline gap.** A previously
   signed-in user who boots with no network gets the login card, not their boards —
   even with a valid stored session and a warm mirror. The chain: the session IS
   persisted (DPAPI-wrapped `session.bin`, `internal/auth/auth.go:111-129` /
   `internal/dpapi`), but boot's `Restore` calls `Me()` over the network with a
   3s+10s deadline (`api/client.go:580-590`); a transport error returns
   `live=false` → `SetAuthed(nil,false)` (`main.go:320-327`, the only production
   call site `:391`) → every island page is stamped `data-desktop-authed="false"`
   (`internal/ui/authinject.go:91-112`) → the login gate covers all eight island
   pages. Submitting the card offline fails honestly ("Cannot reach hibana.ir").
   Nothing ever re-flips `authed` when the network returns — only a manual sign-in
   does. No test pins the offline-boot arm. Fix direction (D-01): on transport
   error treat the session as presumed-live and open into the mirror; the 401
   path already handles a truly-dead token (relogin resume, S18).
2. **G2 — The loopback `islandDocPaths` table is stale** (`internal/loopback/
   loopback.go:67-74`): it lists the board/sprint lanes but NOT `/to-do-list`,
   `/sadhana.html`, `/notes`, `/sparks`, `/spark`. A rail link to those areas from
   a gateway page (loopback origin) proxies the **web** page via Lane D — online
   that is web parity, offline it lands on the offline page instead of the
   bundled island area. The S19/S22/S24 lanes never updated the table;
   `probe-online.mjs:238-244` asserts the links exist but never clicks them.
3. **G3 — Search is online-only**: `GET /api/projects?q=…` declines Lane B
   (`internal/localapi/localapi.go:129-131`) and rides the proxy — offline search
   answers 503. (D-03: a mirror-warm local fallback is feasible.)
4. **G4 — Language switch requires the server**: Settings → language PATCHes
   `/api/settings` (`internal/ui/settings.go:104-152`); offline it fails honestly
   ("Couldn't reach hibana.ir — the language is unchanged"). No local-first deferral.
   (D-04.)
5. **G5 — The gateway-page surface is online-only by design** (spec §17's deferred
   item, now in scope): 16 web pages — dashboard, projects list, project detail,
   calendar, canvas, whiteboard, gallery, archive, reports, notifications, clients,
   all-tasks, the web settings page, signup, reset, confirm, recover — ride Lane D;
   96 ONLINE endpoints (PARITY §A/§B). Offline each shows the bundled offline page
   (honest, never data loss), a loaded page shows the offline banner. Tiered
   plan in the spec (D-06).
6. **G6 — Media cache misses offline**: a screenshot/banner GET with no cached or
   queued copy proxies live → 502; the tile self-heals on retry
   (`internal/ui/upload.go:160-165`). The instant-thumbnail queue covers new
   uploads offline; older uncached media shows placeholders offline.
7. **G7 — The chrome trio is only as good as its cache**: `/api/nav`, `/api/auth/me`,
   `/api/notifications` are served from captured bodies (`internal/sync/chrome.go`,
   `internal/localapi/chrome.go`); a never-synced account has no cache → the page
   shows its own error state (never fabricated).
8. **G8 — Cold-mirror first run is online-only by design** (the cold-start
   passthrough law — every Lane B arm declines until the first pull lands).
9. **G9 (minor) — htmx fragment arms of otherwise-offline families ride Lane C**
   (`localapi.go:123-125`); the bundled pages never send them, but web pages do.
10. **G10 (docs) — stale comments**: `desktop-newproject.js:24-30` claims "NO
    offline queue" — false since S17 (`write_kanban2.go:2638-2641`); rides the next
    island re-pin. `main.go:84,509-511` + `engine.go:27-29` claim an "on focus"
    trigger that was never built (see §3) — true again once Phase 1 wires it.

## 3. The automatic-sync gaps (vs the original §10 contract and the owner's ask)

The desktop spec's own contract (HIBANA-DESKTOP-SPEC.md:57): sync *"at start, when
the window gains focus, every 5 minutes, 2 seconds after the last local write
(debounced), after the internet returns, and on the manual Sync button."*

| Trigger | Status | Evidence |
|---|---|---|
| Manual Sync button | **shipped** | toolbar `#db-sync-button` → `SyncRound` (`round.go:118-299`) + settings delegation + in-modal Try again |
| On app start | **shipped** | boot round `main.go:512`→`~1292` + post-login pull `main.go:458` |
| Every 5 minutes | **shipped** (hardcoded) | `pullEvery = 5 * time.Minute` (`main.go:84`, ticker `:1293`) |
| 2 s after the last local write (debounced) | **NOT BUILT** | local writes fire the UI-only `hibana:outbox` event (`main.go:436-440`); nothing wakes the drain — a fresh op waits ≤5 min, the armed backoff timer, or a manual Sync |
| When the internet returns | **NOT BUILT** | no Go-side connectivity watcher; the JS `online` event only repaints badges/quiet line and retries per-card live edits (`desktop-sync.js:515`, `sync-state.js:209-213`) — the outbox is untouched until the cadence or a manual Sync (`probe-airplane.mjs:23-24` documents exactly that) |
| When the window gains focus | **NOT BUILT** | no focus trigger anywhere; the comments claiming it are stale (`main.go:84,509-511`, `engine.go:27-29`) |

Polish items found in the same sweep:

- **G11 — pending media is invisible**: `OutboxSnapshot.Media` rides the wire
  (`sheet.go:187-196`) but no JS consumes it — the button badge and quiet line count
  JSON ops only; only dead media enters `failed`.
- **G12 — sheet actions never pull**: `SyncSheetNow` is drain-only
  (`internal/ui/sync/sheet.go:287-297`) — a Retry or Restore runs no pull.
- **G13 — the backoff-drain tick skips the media queue** (`main.go:1301-1314` runs
  `Drain` only).
- **G14 — `markAllSyncing` is dead code**: the sync-status spec §9 ("Pressing Sync
  moves all Pending and Failed cards to Syncing together") is defined
  (`sync-state.js:181-190`) with zero callers; `desktop-sync.js:182-192` records the
  honest deviation. Implement or record — D-05.
- **G15 — cadence is not configurable** (no settings surface; D-02: tray "Sync
  now" + a 1–60 min setting are cheap adds).

## 4. The 1:1 gaps

- **G16 — all four recorded upstream warts are STILL OPEN** (v0.4.1.67 fixed a
  different pair — the floater ink + the quadrant fade, M1):
  1. RECON §24.6 — `sadhana-page.js:1043` uses `undoTimer` undeclared →
     `ReferenceError` on EVERY To-do delete (on the live web too); the data path
     survives, the undo toast never paints. Fix = one word (`let undoTimer`).
  2. RECON §25.6 — `notes.html:41-42` stores the vault-boot fetch promise with no
     `.catch` → unhandled rejection on unauthed boot.
  3. RECON §27.7(a) — `helpers.ts:866` calls `icon('folder', …)` but `html.ts` has
     no `'folder'` case → the wrong glyph in the sparks bar.
  4. RECON §27.7(b) — the login gate's title rewrite (cosmetic; probe-hygiene
     record, no fix).
  All are one-line web-side fixes → hibana-source rounds + an island re-pin.
- **G17 — PARITY ledger drift**: the 0076 password-recovery endpoints
  (`POST /api/auth/recover/request|confirm`) have no PARITY rows (the desktop
  serves them through its own bridge — `RecoverRequest`/`RecoverConfirm`,
  `internal/api/client.go:598,624` — the recovery card in every login gate);
  `recover.html` is the only web page with neither an island copy nor a PARITY
  row. Ledger hygiene, no code.
- **G18 — the island-stripped shell chrome**: on the web versions of the very six
  island pages, the web carries: the command palette (Ctrl+K), zen mode, the
  first-run tour, the FAB stack (quick add idea/project/note/quick-note), the
  `#notebook` quick-notes widget, soft navigation, Vim-style `g`-key shortcuts,
  micro-interactions. The island copies were deliberately stripped during the
  port; the desktop's gateway pages (online) still carry them. For 100% 1:1 this
  is the visible feature gap inside the core pages — restoration rides the
  web→island pipeline, never a hand-edit (D-07).
- **G19 — the PWA breadth asymmetry** (folds into G5): the web's sw.js precaches
  27 page shells; the island carries 6 pages. Everything else offline → the
  offline page.
- **Recorded exclusions standing** (D6, by design): admin.html + clip.html +
  the 18 `/api/admin/*` endpoints + the owner-tools/clipper settings sections —
  blocked with "Open in browser". Keep or revisit at finalize (D-08).
- **Desktop extras (kept, not gaps)**: tray, global hotkeys, the capture window,
  quick-access shortcuts, the offline mirror + sync engine, auto-update, DPAPI at
  rest, the desktop settings sheet.
- The 20 PARITY n/a rows re-checked: 15 are server-side machinery (MCP/OAuth
  discovery + endpoints, telegram webhook, dev helpers, health), 3 are 301
  redirect routes, 2 are feature rows (confirm.html = system browser; Telegram/
  MCP/email reminders = server-side). All legitimate n/a — none is a hidden gap.

## 5. The inherent-online list (what "full offline" honestly cannot cover)

First sign-in · signup · password reset (the 0076 email-OTP round) · invites ·
server-side integrations (Telegram bot, MCP for external AI clients, email
reminders) · update checks and downloads (GitHub) · the admin console · the very
first sync of an account (the cold mirror). Everything else in the program's
scope. Web PWA install/share-target/mobile-nav surfaces are N/A by platform.

## 6. External endpoints (complete list)

`https://hibana.ir` — all Lane C/D traffic + the Go client (login, me, pulls,
drains, chrome refresh, language PATCH, logout, invites, media proxy misses).
`https://api.github.com` + `https://github.com/.../releases/download/...` — the
update check (first at ~10 s, then 2 h) and the verified asset download
(+ optional PAT verify in Settings). **The island itself contacts zero external
hosts** (fonts vendored; grep-verified). No telemetry anywhere. Offline behavior of
each is honest (503 `desktop_offline` JSON / the offline page / logged retry).

---

*The program that closes these gaps: `docs/specs/offline-1to1.md`. Sweep evidence
was gathered read-only at full-port `3b23485`; nothing was modified.*
