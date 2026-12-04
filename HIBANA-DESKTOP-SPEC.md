# HIBANA-DESKTOP-SPEC.md

**Project:** Hibana for Windows — the full desktop client (repo `assadigit/hibana-desktop`, after the split in Section 12)
**Companion repo:** `assadigit/hibana-source` (the web app on Cloudflare; small additive server changes in Phase 1)
**Owner:** Ali
**Status:** Approved for build (v2: delivered as a 30-session plan, Section 15A). This file is the source of truth. Read all of it before writing code.
**Written:** 2026-12-04 (v2), AFTER reading both repos (unlike the MCP spec, this one was written with the code in hand; facts below were checked in the repos, and each is marked **[verified]** or **[verify in Phase 0]**).

---

## 0. How to use this file (for the coding agent)

1. Read, in this order: this file; `AGENTS.md` in both repos (the shared agent rules — they win over anything convenient); `README.md` and `worklog.md` of both repos; `docs/project-kanban/` in `hibana-source` (ten documents: port plan, API and sync contract, data model, feature inventory, Go implementation guide, packaging plan); `docs/SETTINGS-PAGE-PLAN.md` and `docs/hibana-sync-status-spec.md` in `hibana-desktop`.
2. Facts marked **[verified]** were read in the code. Everything marked **[verify in Phase 0]** is an assumption you must check and record in `docs/desktop/RECON.md`. When the repo and this spec disagree, **the repo wins for facts (what exists), this spec wins for behavior (what must happen)**. Record every disagreement.
3. Never invent an API, flag, package, file path, or version. Check installed versions and current official docs (Wails v2.17.0, Go toolchain pin, modernc.org/sqlite, WebView2, GitHub REST API, Hono, Cloudflare Workers/D1) before using them.
4. **The work is delivered in about 30 sessions** (Section 15A). Every session has one bounded work package, exit checks and checkpoints (commit, push, deploy or release as stated). Do exactly the package of the next unfinished session, run the end-of-session protocol (Section 16A), and stop. Do not skip ahead, do not merge two packages into one session, and never start a package you cannot finish and verify in the same session. The phases in Section 15 are the logical roadmap; Section 15A is how it is cut into sessions.
5. **Ali cannot read or patch code.** Do everything yourself, end to end. Leave NO manual steps for Ali, with the single exception in Section 12, step 5 (items that need his own GitHub account or screens, written as exact copy-paste steps in `docs/desktop/OWNER-STEPS.md`).
6. If you cannot reach one of the two repos with your credentials, stop at once and say so plainly. Do not continue on guesses.

---

## 1. Goal in one paragraph

Ali runs Hibana (his personal project, ideas, notes, to-do and client-work manager) on Cloudflare Workers. Today a small Windows app (`hibana-desktop`) exists, but it carries **only the Kanban board**. The goal is a **1:1 Windows desktop client of the whole Hibana web app**: same account, same data, same look, same features, in English and Farsi. Four areas — **Kanban, To-do list, Notes (sticky notes + notebook) and Ideas** — must work **fully offline, including edits**, and sync automatically when the internet returns (with an automatic sync, a manual Sync button, and a per-item sync status). Every other page works **online only**, shown inside the same app window. The app also gets two global keyboard shortcuts for instant capture (an idea or a sticky note) from anywhere in Windows.

---

## 2. Decisions already made by Ali (do not reopen)

| # | Decision |
|---|---|
| D1 | A full 1:1 port of Hibana as a Windows desktop client. Every user-facing feature of the web app is reachable from the desktop app (except what D6 excludes). |
| D2 | Pages other than the four offline areas are **online-only for now**, built the easiest reliable way. (Chosen design: the "gateway", Section 6.4. It is easier than rebuilding those pages and keeps them identical to the web.) |
| D3 | Must work **offline, including edits**: **Kanban, To-do list, Notes & Ideas.** "Notes" means both the sticky/quick notes and the notebook (vault). "Ideas" means the sparks area (list, detail, folders, images). |
| D4 | **Approved:** all the small, additive server changes needed for safe offline sync — app-made task IDs, deletion records, tag timestamps, and a "changes since" request. (Schema changes still follow every safety rule in `AGENTS.md`: numbered migration, dev first, backup before production.) |
| D5 | Desktop extras chosen: **a global quick-capture hotkey** and **a shortcut to add sticky notes**. |
| D6 | Settings and admin screens: **everything except the admin console and the web clipper.** |
| D7 | The existing Kanban-only app moves to a new repo called **`hibana-kanban`**. The name **`hibana-desktop`** is then used for the full port. |
| D8 | Same account and same data as the Cloudflare version of Hibana. |
| D9 | English and Farsi, RTL and LTR, Gregorian and Shamsi calendars, system dark/light mode using the app's own dark variants. |
| D10 | Plain-language explanations to Ali. Quality over speed. No manual steps for Ali. |

**Not selected in this round, therefore NOT built now:** native Windows notifications for client-work reminders; "open in app" deep links from Telegram messages. Do not add scaffolding for them. (They are listed in Section 17 as possible later work.)

---

## 3. Decisions made by the spec author (defaults; Ali can change later)

| # | Default | Why |
|---|---|---|
| S1 | **Technology stays Go + Wails v2 (pinned at the version CI uses today) + WebView2 + `modernc.org/sqlite`.** | ADR-001 (`GO-DESKTOP-IMPLEMENTATION-GUIDE.md` §0) is already decided by Ali, the CI, installer, portable zip and updater are built on it. |
| S2 | **One app identity.** The full app keeps the same app name, data folder (`hibana`), installer identity and shortcuts, so it **supersedes** the Kanban-only app in place, and a Kanban-only install auto-updates into the full app. The two must never be installed side by side. | One data folder, one login, no duplicated sync. |
| S3 | **Architecture = a single in-process request router** (Section 6.2) with four lanes: bundled offline pages, a local API for the four offline areas, online API passthrough, and the gateway for online pages. | Keeps every page identical to the web without rewriting server-drawn pages. |
| S4 | **Local-first for the four offline areas, even when online:** reads come from the local database, writes go to the local database first and into the outbox, and sync runs in the background. | Same behavior online and offline; no "mode switch" bugs; instant UI. |
| S5 | **Conflict policy = last-writer-wins per field**, with a "changed on server" notice when a pull overtakes a local unsynced edit (the policy in `API-AND-SYNC-CONTRACT.md` §10). | Single-user product; a merge UI is overkill. |
| S6 | **Deleted-on-server vs edited-locally:** never lose Ali's edit silently. The item moves to a **"Needs your attention"** list in the Sync sheet with two actions: **Restore as new** and **Discard**. | Honest, no data loss. |
| S7 | **Sync cadence:** at start, when the window gains focus, every 5 minutes, 2 seconds after the last local write (debounced), after the internet returns, and on the manual Sync button. | Matches today's cadence plus fast push of local edits. |
| S8 | **Images (screenshots):** thumbnails are always mirrored; originals are fetched on demand and kept in an on-disk cache capped at 500 MB (least-recently-used removal). Images added offline are queued (the server's own 5 MB limit applies) and uploaded on drain. | Bounded disk use. |
| S9 | **Auth stays as today:** the session cookie (`__Host-hibana_session`, 30-day rolling) lives only inside Go, the Go side stamps the trusted `Origin` header on writes, a 401 reopens the sign-in card and a successful re-login resumes the outbox. **No device tokens** are added. | Already built and tested; fewer moving parts. |
| S10 | **Release strategy:** work on branch `full-port` of the new `hibana-desktop`. A push to `main` auto-releases to Ali's machine (the existing `autorelease.yml`), so merge to `main` only at the four **release gates** R1–R4 (Section 15A). | Ali's installed app auto-updates every 2 hours; half-built versions must never reach it. |
| S11 | **Windows 10 and 11** are both supported (as today). | Already the packaging plan. |
| S12 | **Unsigned build for now** (as today). Document the SmartScreen warning in `docs/desktop/INSTALL.md`. | Code signing costs money; Ali has not asked for it. |
| S13 | **Hotkey defaults:** quick capture `Ctrl+Alt+H`, new sticky note `Ctrl+Alt+N`; both changeable in Desktop settings; the app checks the choice is free and says so plainly if it is taken. | Avoids common launcher combos such as `Ctrl+Shift+Space`. |
| S14 | **Start page:** the last page Ali used; on first launch, the Dashboard when online, the To-do list when offline. | Predictable. |
| S15 | **Desktop settings entry points:** the gear on the offline pages' toolbar (as today), the tray menu item "Desktop settings", the shortcut `Ctrl+,`, and a "Desktop" card injected at the top of the web Settings page (best effort, skipped silently if the anchor is missing). The web Settings page itself stays reachable from the rail. | One predictable home for desktop-only options. |
| S16 | **No telemetry, no analytics, no crash upload.** | Privacy; none requested. |
| S17 | **The local database is not encrypted** (same as today; protected by the Windows user profile). Only secrets (session, GitHub token) use Windows DPAPI. Document this in `docs/desktop/SECURITY.md`. | Matches the existing design; keep scope bounded. |

---

## 4. Non-negotiable rules

These come from Ali's existing Hibana rules (`AGENTS.md`, `HIBANA-MCP-SPEC.md` §4) and safe engineering practice. They override convenience.

**Product rules**
- **Additive only.** Do not change or remove existing behavior, screens, routes or data. The web app must behave exactly as before for every existing client. If a refactor is unavoidable, make it small, tested and report it.
- **The Kanban's deliberate 1:1 exceptions stay** (`docs/project-kanban/FEATURE-INVENTORY.md` §13). Do not "fix" them.
- **The island is never hand-edited.** Bundled web pages come only from `scripts/sync-island.mjs` at a pinned `hibana-source` commit, with the checksum gate and the pinned-ref gate in CI (existing mechanism). Extend the script; never edit generated files by hand.
- **Free tier only**, no credit card. No paid Cloudflare features, no paid services.
- **Portability stays.** The server code runs on Cloudflare Workers (D1) and on plain Node 24+ (`node:sqlite`) behind one `Db` interface. Every server change must work on both.
- **Every user-owned table has `user_id` and every query is scoped by it.** The new "changes since" endpoint must never return another user's row.
- **Schema changes use numbered migrations**, developed on the dev database first, a backup bookmark before every production migration (`npm run bookmark:prod`), backward compatible (new tables/columns only; no drops, no renames).
- **UI rules:** minimal, generous white space, rounded edges, pastel accents, the app's own Scandinavian style. Dark/light follows the system using the existing dark variants. **Full RTL** with logical CSS properties. **Every new text exists in English and Farsi** (use the existing i18n mechanism). Gregorian + Shamsi dates follow the user's setting.
- **Plain-language UI.** Ali is not technical: "Everything is saved", "Waiting to send", "Needs your attention" are good; "outbox", "tombstone", "LWW" belong only in docs.
- **Version lockstep (hard rule 9 in the desktop `AGENTS.md`):** the tag, the `-X` stamps, `wails.json`, `versioninfo.json`, the `desktop.yml` dev placeholder and the release notes always carry the same version, and the release notes carry both the app version and the web (island) version.

**Security rules (highest priority)**
- Secrets never go in code, logs, commits, replies or the repo. Tokens (session, GitHub token) never cross into the web view; only a masked hint may.
- The gateway (Section 6.4) is **not an open proxy.** It talks only to the configured Hibana base URL (default `https://hibana.ir`), refuses every other host, never forwards cookies or `Authorization` headers that came from the web view, and never lets upstream `Set-Cookie` reach the web view.
- Validate everything at the boundary (method, path, size). Parameterized SQL only, in Go and in the server.
- Never weaken a test, lint rule or check to get green. Never ignore an error.

---

## 5. What exists today (verified in the repos)

### 5.1 `hibana-desktop` (Kanban-only app) **[verified]**
- Go + Wails **v2.17.0** (pinned in CI) + WebView2 + `modernc.org/sqlite`. Windows-only. Packages: `internal/api` (cloud client), `auth`, `store` (SQLite mirror, schema v4 incl. strategies), `sync` (pull engine, outbox, rounds), `ui` (bridge bindings, login surface, settings, sync, update, theme, upload), `tray`, `quickaccess` (start-with-Windows / shortcuts), `update` (GitHub Releases updater), `winshell`.
- **The island:** `frontend/dist` is a checksum-pinned snapshot of the web Kanban pages from `hibana-source`, produced by `scripts/sync-island.mjs`, gated in CI (checksum gate + pinned-ref gate). Network calls from the island go through one JS function `window.hibanaFetch` (and `hibanaXHR` for uploads) into Go, so **Go owns the cookie jar, stamps `Origin` on writes** (the server's CSRF-style gate returns 403 to headerless writes), keeps the ETag cache and the retry rules.
- **Sync today:** pull on startup and every 5 minutes with an ETag cheap-poll, a manual Sync button with a live-proof modal, a per-card sync badge, an outbox drain (FIFO, one in-flight request, backoff, dead-letter after 5). The outbox understands `devtask.*` and `project.*` operations. **The offline-write UI of the Kanban was never wired** (port plan milestone M3 "not started"). **[verify in Phase 0 exactly which reads come from the mirror and which go live.]**
- Login-first boot with the web login page's own split layout; dark/light/system; EN/FA; close-to-tray; tray; start-with-Windows; auto-update every 2 hours from GitHub Releases (optional GitHub token for private repos); NSIS installer + portable zip; 14 Playwright probe scripts (`scripts/probe-*.mjs`) run against the island bytes with a mock bridge.
- CI: `desktop.yml` (windows-latest build, tests, installer, portable zip, checksums; tag-driven release `v*-desktop`) and `autorelease.yml` (**every push to `main` cuts the next patch release automatically** using the repo secret `RELEASE_PAT`; `HIBANA_SOURCE_TOKEN` is a second optional secret).

### 5.2 `hibana-source` (the web app) **[verified]**
- 27 HTML pages: `404, admin, archive, board, calendar, canvas, clients, clip, confirm, dashboard, gallery, index, login, notes, notifications, project, projects, reports, reset, sadhana (served at /to-do-list), settings, signup, spark, sparks, sprint, tasks, whiteboard`. About 237 API endpoints across `src/routes/`. Left rail: Dashboard, To-do, Projects, Kanban, Ideas, Notes, Calendar, Canvas, Settings; plus Notifications, Reports, Archive, Gallery, Whiteboard, Admin, Sign out.
- **Two page styles.** The Kanban, To-do (`GET /api/sadhana` has a JSON branch), Ideas and Notes pages draw themselves in the browser from JSON. Many other pages (project detail, dashboard, project links/payments/reminders, parts of settings) are drawn **by the server** and delivered as HTML fragments (htmx). That is why those pages are served by the gateway instead of being re-implemented.
- Session cookie `__Host-hibana_session` (30-day rolling). Writes need an allowed `Origin`.
- The web service worker never caches `/api/*` (offline → `503 {error:'offline'}`); the web's own IndexedDB queue (`public/js/queue.js`) covers only canvas sync and project creates.
- Offline-area data (verified tables): **To-do:** `sadhana_tasks` (soft delete `deleted_at`, `cleared_at`, recurrence fields), `sadhana_tags`, `sadhana_updates` (journal), `sadhana_recur_history`, `sadhana_reminder_logs`, `sadhana_quadrant_names` (+ later columns for subtitle, order, style). **Notes:** `quick_notes` (kind note/list, soft delete, later columns for project link, order, color, sticky, note date), `note_folders`, `vault_notes` (starred, tags, soft delete). **Ideas:** `projects` rows with `status='spark'`, `spark_folders`, `screenshots`. **Kanban:** `projects`, `dev_tasks`, `sprints`, `strategies`, `categories`, `tags`, `dev_task_tags`, `project_categories`, `project_archives`, `screenshots`.
- To-do recurrence resets run **on the server at board load** (`resetDueRecurring` in `src/services/sadhana.ts`). The desktop must run the same logic locally (Section 9.4).

### 5.3 Server gaps for safe offline use **[verified]**
1. Several creates cannot take an app-made ID: To-do tasks (`src/routes/sadhana/tasks.ts`, `uuid()`), Kanban tasks (`src/routes/devboard/tasks.ts`, `uuid()`), and likely To-do journal entries, notebook notes/folders, spark folders, sprints, strategies. (Quick notes already accept `body.id`; project create already accepts `body.id`.)
2. **Many deletes are hard deletes with no trace** (sprints, strategies, dev tasks, dev task tags, tags, categories, spark folders, notebook folders, purged notes, To-do hard delete and archive purge, journal entries, project archives, backlog docs).
3. **No "changes since" request exists** for any module.
4. Some changes do not stamp the parent's `updated_at` (adding/removing a task label, editing a journal entry).
5. The earlier plan for these (called "M0" in the port plan) was never built.

---

## 6. Architecture

### 6.1 The picture

~~~
 ┌──────────────────────────── Hibana.exe (Wails v2) ─────────────────────────────┐
 │  WebView2 window  ──── same-origin requests ────►  ROUTER (Go http.Handler)    │
 │   (the web UI)                                      │                           │
 │                                                     ├─ Lane A  bundled offline pages (embedded "island")
 │   JS bridge (login, sync, hotkeys,                  ├─ Lane B  LOCAL API  ──► SQLite mirror + OUTBOX
 │   settings, updates, files)  ◄──► Go bindings       ├─ Lane C  online API passthrough (cookie + Origin by Go)
 │                                                     └─ Lane D  GATEWAY: online pages fetched from hibana.ir
 │  SYNC ENGINE (pull deltas, drain outbox, status) ◄──────────────┐               │
 │  TRAY · HOTKEYS · CAPTURE WINDOW · UPDATER · SESSION (DPAPI)    │               │
 └─────────────────────────────────────────────────────────────────┼───────────────┘
                                                                   ▼
                     https://hibana.ir  (Cloudflare Worker + D1; unchanged except Phase 1 additions)
~~~

### 6.2 The router (`internal/router`)
One `http.Handler` that is the **only** place that decides where a request goes. It must be a plain Go handler so it can be tested with `httptest` and run headless on Linux (and mounted as the Wails asset-server handler on Windows). Order of decisions for each request:

1. **Wails runtime paths** → untouched.
2. **Lane A — bundled pages and their static files** (the offline areas, Section 7) → served from the embedded island.
3. **Lane B — local API:** a request to an endpoint that belongs to an offline area (the table in Section 9.2) is answered **by Go from the mirror**, and mutations are applied to the mirror and queued (Section 8.3). The response has **exactly the shape the web server returns** (Section 6.3).
4. **Lane C — online API passthrough:** any other `/api/*` request goes to the server with the Go-held cookie and the trusted `Origin`.
5. **Lane D — gateway:** every other path is an online page or file and is fetched from the server (Section 6.4).
6. If a lane D/C request cannot reach the internet, return the bundled **"This page needs the internet"** page (EN/FA, with buttons to the offline areas) — never a browser error page.

Requests from the existing Kanban island that still arrive through `hibanaFetch` are dispatched **into the same router in-process**, so there is one code path. The existing `hibanaFetch` seam is kept until Gate G1 proves the HTTP path (Section 6.5); only then may it be retired, in its own small commit.

### 6.3 The local API (Lane B) and "response parity"
The bundled pages are the real web pages and expect the server's exact JSON. The local API therefore re-implements, in Go, the **same endpoints with the same request and response shapes** for the offline areas only (list in Section 9.2), including validation and error codes (`errJson` codes), ordering rules, caps (for example the To-do journal's latest-20 window with the true total), ETag behavior where the page uses it, and chrome endpoints the pages call at load (`/api/nav`, `/api/auth/me`, `/api/notifications`: served from cached copies, never failing offline).

**Response parity is proven, not hoped for:** Section 14.2 requires **differential contract tests** — the same fixtures and the same requests run against a real local Node `hibana-source` and against the Go local API, and the normalized JSON must match. A divergence fails CI.

### 6.4 The gateway (Lane D) — how the online pages work
Goal: every online page looks and behaves exactly like the web, with zero page rebuilding.

- The router fetches the page (HTML, JS, CSS, images, fonts, uploads, downloads) from the base URL using the Go client: **Go attaches the session cookie and the trusted `Origin`**; the web view never holds the session.
- Upstream `Set-Cookie` is captured into the Go jar and **removed** from the response; redirects are rewritten to stay inside the app; a redirect to `/login.html` or a 401 triggers the in-app sign-in card, and after sign-in the page reloads.
- Hop-by-hop headers are stripped; `Host`, `Cookie`, `Authorization` coming from the web view are dropped; `Accept-Encoding` is handled by Go; large uploads and downloads are **streamed**, not buffered.
- The web service worker (`sw.js`) is replaced by a harmless stub inside the app (the router makes the data path, not a service worker).
- **Excluded by D6:** `/admin.html`, `/api/admin/*`, `/clip.html` and the clipper bookmarklet. The router answers with a small bundled page ("Available on the web only") with an "Open in browser" button. In `settings.html`, the **Owner tools** and **Web clipper** sections are hidden by a small injected stylesheet, using stable selectors found in Phase 0 **[verify in Phase 0]**; if a section cannot be hidden reliably, its link targets the blocked page above.
- **External links** (any host other than the base URL) open in the system browser, never inside the app.
- **Downloads** (data export, ICS calendar export, note export `.md`, backups) must produce a Windows "Save as" dialog or save to Downloads with a visible confirmation **[verify the Wails/WebView2 behavior in Phase 2 and implement the one that works]**.
- **File inputs and drag-drop** (avatar, Obsidian import, canvas/whiteboard images, screenshots) must work **[verify the pinned Wails version's file-drop option in Phase 2]**.
- A small **offline banner** appears on gateway pages when the internet is gone ("Offline — this page needs the internet. To-do, Notes, Ideas and Kanban still work.").

### 6.5 Gate G1 — the feasibility spike (Phase 2, first task)
The gateway and Lane B/C rely on the Wails asset-server handler delivering **request bodies for POST/PATCH/PUT/DELETE and multipart uploads**, **streaming responses**, and **redirects** correctly in the pinned Wails/WebView2 versions. This was **not verified** in Phase 0 reading. Prove it first, on a real Windows runner, before building on it:
- a CDP-driven Playwright smoke (`WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=…`) on `windows-latest` that loads three representative gateway pages (dashboard, project detail, settings), performs one write and one file upload, and one download; **and**
- the same scenarios headless on Linux against the router run as a loopback test server.

**If G1 fails on Windows**, use **Fallback F1** and record why in `RECON.md`: serve the router on `127.0.0.1:<random port>` (bound to loopback only, random per-launch path token required on every request), point the Wails window at it for gateway pages, and inject one generic fetch/XHR shim for the bundled pages. Do not proceed to Phase 3 until one of the two paths is proven.

### 6.6 Package layout (additive to today's)
~~~
internal/router/      the one http.Handler (lanes A–D), headers, errors, offline page
internal/gateway/     Lane D: proxy, redirects, cookie capture, injection, blocklist
internal/localapi/    Lane B: per-area handlers (kanban, todo, notes, ideas, chrome) + validators
internal/store/       mirror schema v5+ (migrations), DAOs, outbox v2, conflicts table, media cache
internal/sync/        delta pull, outbox drain, rounds, status model
internal/hotkeys/     global hotkeys (Windows RegisterHotKey via golang.org/x/sys/windows)
internal/capture/     the small capture window
frontend/             island (generated) + desktop-only static pages (offline page, blocked page, capture)
scripts/              sync-island.mjs (extended), probes, e2e runners
docs/desktop/         RECON.md PARITY.md SYNC.md SECURITY.md TESTING.md INSTALL.md ACCEPTANCE.md OWNER-STEPS.md
~~~

---

## 7. Feature-by-feature parity checklist

**Modes:** **OFFLINE** = bundled page + local API (works with no internet, edits included). **ONLINE** = gateway (needs internet). **AUTH** = sign-in surfaces. **EXCLUDED** = deliberately not in the desktop app (D6).

Phase 0 expands this seed into `docs/desktop/PARITY.md`: **one row per page, per user-visible feature, and per API endpoint (about 237)**, each with mode, owner module, test name and status. Nothing is "done" until its row has a passing test. The seed below is the minimum.

| # | Web page / feature | Path | Mode | Desktop acceptance |
|---|---|---|---|---|
| 1 | Sign in | `login.html` | AUTH | The existing split-layout sign-in card; sign-out + sign in as a different account wipes account-scoped local data (existing). |
| 2 | Create account with invite code | `signup.html` | ONLINE | Reachable from the sign-in card; works through the gateway. |
| 3 | Forgot / reset password | `reset.html` | ONLINE | Reachable from the sign-in card. |
| 4 | Email confirmation | `confirm.html` | ONLINE | Opens in the system browser from the email; the app needs nothing. |
| 5 | Dashboard (search, widgets, quick-notes widget) | `dashboard.html` | ONLINE | All widgets render and act. Global search works. |
| 6 | **To-do list** (four quadrants, tags, fuzzy dates, exact due date/time, recurrence, pin, progress, per-task journal, focus view, quadrant rename/style/reorder, archive and restore, soft delete + undo, Monday sweep) | `/to-do-list` (`sadhana.html`) | **OFFLINE** | Every action works offline and syncs; recurrence resets match the server (Section 9.4). |
| 7 | Projects list (folders, filters, create) | `projects.html` | ONLINE | Create, edit, filter, archive. |
| 8 | Project detail (description, hurdles, links, payments, reminders, embedded board, screenshots) | `project.html` | ONLINE | All sections work. |
| 9 | **Kanban** (five lanes, ⋯ lane menus, labels manager, sprints, strategies, archive-done, drag, screenshots) | `/kanban`, `board.html` | **OFFLINE** | Existing features + **offline edits** (create, edit, move, reorder, complete, delete, label, archive-done, screenshot attach) with per-card sync badges. |
| 10 | Sprint page (sprints, strategies, deadlines, together-assignment) | `sprint.html` | **OFFLINE** | Already bundled; extend to offline writes. |
| 11 | **Ideas** list (folders, banners, pinned, cover, duplicate check, quick add) | `sparks.html` | **OFFLINE** | Offline create/edit/move/pin/delete; quick add offline. |
| 12 | **Idea detail** (text, folder, screenshots/images, promote to project) | `spark.html` | **OFFLINE** | Offline edit; images queued offline. "Promote" works offline if it is a plain field change; otherwise queued. |
| 13 | **Notes**: sticky/quick notes (note + checklist, color, sticky, date, archive, move, restore, project attach) | `notes.html`, `/api/notes` | **OFFLINE** | All actions offline. |
| 14 | **Notes**: notebook/vault (folders, notes, star, tags, duplicate, reorder, trash, restore, purge, export `.md`, import from sparks/quick notes) | `notes.html`, `/api/vault/*` | **OFFLINE** (export `.md` is generated locally) | All actions offline; "import from sparks/quick notes" is local too. |
| 15 | Calendar (and ICS export) | `calendar.html` | ONLINE | Page works; ICS download works. |
| 16 | Canvas | `canvas.html` | ONLINE | Works; its own offline queue keeps working inside the window. |
| 17 | Whiteboard | `whiteboard.html` | ONLINE | Works. |
| 18 | Gallery | `gallery.html` | ONLINE | Works; images load. |
| 19 | Archive | `archive.html` | ONLINE | Works. |
| 20 | Reports | `reports.html` | ONLINE | Works. |
| 21 | Notifications | `notifications.html` | ONLINE | Works; the rail badge uses the last known count when offline. |
| 22 | Client-work (clients, payments, reminders) | `clients.html` + project sections | ONLINE | Works. (No Windows notifications in this version.) |
| 23 | All-tasks view | `tasks.html` | ONLINE | Works **[verify in Phase 0 what this page is]**. |
| 24 | **Settings:** Preferences, View options, Account (avatar), Theme, Tags, Categories, Invites, Telegram, Obsidian import (one-time), Export & backup, Trash, **AI Access (MCP)** tokens/consent/activity | `settings.html` | ONLINE | All listed sections work, including file upload (avatar, Obsidian import) and downloads (export/backup). |
| 25 | Settings → **Owner tools** | `settings.html` | **EXCLUDED** | Hidden (Section 6.4). |
| 26 | Settings → **Web clipper** | `settings.html`, `clip.html` | **EXCLUDED** | Hidden / blocked page. |
| 27 | **Admin console** | `admin.html`, `/api/admin/*` | **EXCLUDED** | Blocked page with "Open in browser". |
| 28 | Language switch EN/FA, theme, calendar type | everywhere | all | Persists; applies instantly in every lane (serve-time `lang`/`dir`/theme stamping already exists; extend it to gateway HTML). |
| 29 | Left rail / navigation | everywhere | all | Identical to the web; rail links between offline pages and gateway pages work seamlessly in one window. |
| 30 | Telegram, MCP server, email reminders | server-side | n/a | Unchanged; configured through Settings (row 24). |
| 31 | External links | everywhere | all | Open in the system browser. |
| 32 | 404 / unknown path | any | all | Friendly bundled page. |

**Desktop-only (not in the web app):** sign-in card, Sync button + sheet + per-item badges, Desktop settings sheet (Sync, Update app, GitHub access, Account, Appearance, **Hotkeys**, close-to-tray, start-with-Windows), tray, quick-capture hotkeys + capture window, "Needs your attention" list, offline pages.

---

## 8. Data model and sync design

### 8.1 Mirror schema v5 (SQLite, local)
- Keep every existing mirror table (schema v4). **Add** — copying columns, types, defaults and CHECK constraints **verbatim from the current server migrations** (as `mirrorSchemaV1` did; the spec does not restate them because later migrations changed columns): `sadhana_tasks`, `sadhana_tags`, `sadhana_updates`, `sadhana_recur_history`, `sadhana_quadrant_names` (with its later style/subtitle/order columns and wherever the user's quadrant order is stored **[verify in Phase 0]**), `quick_notes`, `note_folders`, `vault_notes`, `spark_folders`. (`sadhana_reminder_logs` is server-only; do not mirror.)
- **Local-only tables:** `outbox` v2 (columns: `seq`, `entity`, `op`, `entity_id`, `client_id`, `payload`, `base_updated_at`, `attempts`, `last_error`, `created_at`, `state`), `conflicts` ("Needs your attention"), `media_cache`, `sync_state` (per-collection cursor, last server time, last ETag, last success), `desktop_meta_migrations` (existing mechanism: numbered, idempotent, tracked).
- Migrations are forward-only and tested from an empty DB and from a real v4 database snapshot; never break an existing Kanban mirror.

### 8.2 Server changes (Phase 1, in `hibana-source`) — approved by Ali (D4)
All additive, behind no flag, harmless to the web UI and to MCP.

1. **One new table `sync_tombstones`** (next free migration number): `id`, `user_id`, `entity` (e.g. `dev_task`, `sprint`, `strategy`, `tag`, `category`, `spark_folder`, `note_folder`, `vault_note`, `quick_note`, `sadhana_task`, `sadhana_update`, `project`, `project_archive`…), `entity_id`, `deleted_at`; index on `(user_id, deleted_at)`. **Every delete path** listed in Section 5.3 (and any more Phase 0 finds by grepping `DELETE FROM` and `deleted_at`) writes a row in the same transaction as the delete. Soft deletes that already carry `deleted_at` also write one so the client has a single mechanism. Rows older than 30 days are purged by the existing scheduled maintenance (add to it, do not create a new scheduler).
2. **Client-supplied IDs on creates.** Every create used by an offline area accepts an optional `id` (UUID v4 validated by the existing validators). **Idempotent:** the same `id` from the same user returns the existing row with `200` and the same body shape; an `id` that belongs to **another user** returns the same "not found/forbidden" result the server uses for ownership failures (never confirm existence). Creates that do not take an ID today get it **without changing behavior when `id` is absent.**
3. **`updated_at` stamping fixes:** adding/removing a Kanban label stamps the task; adding/editing/deleting a To-do journal entry stamps its task; changing quadrant names/styles/order stamps a per-user marker the delta can read; anything else Phase 0 finds that changes visible state without moving `updated_at`.
4. **One read-only endpoint `GET /api/sync/changes?since=<server_time>&cursor=<opaque>&scope=<csv>`** returns, for the signed-in user only: `{ server_time, upserts: { <table>: [rows…] }, tombstones: [{entity, entity_id, deleted_at}], next_cursor | null }`, paged (cap rows per page), stable ordering, `ETag`/`304` support, rate-limited like other reads, and explicit field allow-lists (no secrets, no password hashes, no invite codes). **Tables with no trustworthy `updated_at` (small ones such as tags, categories, links) are returned whole on every call** — correctness over cleverness; Phase 0 classifies each table in `RECON.md`. `since=` is applied with a 5-second overlap on the client side to survive clock/commit skew; the client applies rows idempotently.
5. **Back-compat:** the desktop falls back to today's full pulls if the endpoint answers 404 (older deploy). Old clients (web, MCP) are unaffected.
6. **Server tests (vitest)** for every tombstone path, the idempotent-create contract, user scoping of the delta, paging, and migration backward-compatibility; run on D1-style and Node/SQLite adapters. Deploy to dev, verify, back up, deploy to production.

### 8.3 Local write path (Lane B) and the outbox
- A local-API mutation, in **one SQLite transaction**: validates (same rules as the server), applies to the mirror, stamps the local `updated_at`, writes an outbox row with the **client-generated ID** for creates and the **base `updated_at`** for patches/deletes, and returns the web-shaped response.
- **Drain** (extends today's rules): FIFO, one in-flight request, exponential backoff 1s→60s with jitter, the status handling of `API-AND-SYNC-CONTRACT.md` §10 (401 → re-auth then retry once, never drop; 403 → stop and surface; 404 on patch/delete → drop and re-pull that entity; 409 → drop + surface; 429 → wait for the next window; 5xx → retry, dead-letter after 5; transport failure with unknown outcome → **safe to replay now because creates are idempotent**). Drain through the **real server endpoints**, so server business rules stay the single truth.
- **Coalescing:** several reorders of one list collapse to the last; create → edit → delete of a never-synced item cancels out; consecutive patches to one entity merge into one patch (later field wins).
- **Parent before child** is guaranteed by FIFO (project before its tasks, task before its journal entry, folder before its notes).
- **Uploads:** an image added offline is stored as a file in the data folder and queued; on drain: upload, then pin/attach.

### 8.4 Pull path and merge
- The engine calls `GET /api/sync/changes` per cadence (S7), stores `server_time` as the next cursor only after the whole page set is applied in one transaction, applies upserts and tombstones idempotently, and **never overwrites a row that has an unsynced outbox entry** without the conflict rules below.
- **Same-field race:** last-writer-wins; if a pull moves a locally-dirty item's server `updated_at` past its `base_updated_at`, show "changed on server" on that item and re-apply the local patch on top of the fresh row (S5).
- **Delete vs edit:** S6 — create a `conflicts` row; the item leaves the normal views; the Sync sheet lists it under "Needs your attention" with **Restore as new** (re-creates with a new ID from the local copy) and **Discard**.
- **Archived vs deleted:** a Kanban task missing from the board but present in the project's archives is archived, not deleted (keep the existing rule).
- Local-first reads never block on the network; a failed pull only changes the status line.

### 8.5 Sync status UI (extends `docs/hibana-sync-status-spec.md`)
- **Per item** (cards, to-dos, notes, ideas): the same four states — waiting to send, sending, saved, failed (Retry) — at the inline-end, RTL-native, reduced-motion safe, EN/FA labels and aria names, no layout shift.
- **Toolbar** on every offline page: the labeled Sync button with a count badge (pending + failed), and a quiet "Everything is saved" / "N changes waiting to send" / "Offline — changes are saved on this computer" line.
- **Sync sheet** (the existing modal, extended): last successful sync time, per-area counts, the **named** held operations, the "Needs your attention" list, and the live proof of a manual round (connecting → sending → receiving → "Everything synced").
- Keep today's honest-deviation rule: never claim "syncing" for something the round does not actually send.

### 8.6 Offline behavior per area (what Ali can do with no internet)
| Area | Works offline |
|---|---|
| Kanban + sprints + strategies + labels | view, create, edit, move, reorder, complete, delete, archive-done, add labels, attach images (queued) |
| To-do list | everything in row 6, including recurrence resets, focus view, archive/restore |
| Notes (sticky + notebook) | everything in rows 13–14 |
| Ideas | everything in rows 11–12, images queued; thumbnails visible, originals only if cached |
| Everything else | shows "This page needs the internet" with buttons to the four offline areas |
| Both hotkeys + capture window | always work, offline included |

---

## 9. Offline areas — implementation notes

### 9.1 Bundling the pages (Lane A)
- Extend `scripts/sync-island.mjs` with a **page manifest**: kanban (`board.html`/`/kanban`), sprint, To-do (`sadhana.html`), notes, sparks, spark — plus every shared asset those pages load (`nav.js`, the CSS bundles, i18n, chip/render libraries, icons, fonts, illustrations), found by walking each page's `<script>/<link>/<img>` graph from the pinned `hibana-source` commit. Keep the checksum gate and pinned-ref gate; add drift gates that fail CI if a page references an asset the manifest does not carry.
- The rail's links to non-bundled pages resolve through Lane D automatically.
- **The Kanban island keeps working during the whole port.** It is migrated onto the router only after G1, in its own commit, with all its existing probes still green.

### 9.2 Local API coverage (Lane B) — endpoints to emulate
Phase 0 produces the **exact endpoint list with request/response samples captured from the real server** (`docs/desktop/RECON.md`, "Lane B coverage"). The known families:
- **Kanban:** `/api/projects/:id/devboard`, dev task CRUD/move/reorder/complete/archive-done/clear-done, labels (`/api/tags`, task labels, merge), sprints, strategies, categories, archives, screenshots, the project switcher list, project create/patch.
- **To-do:** `GET /api/sadhana` (JSON branch), tasks create/patch/complete/uncomplete/move/reorder/delete/hard-delete/restore, journal notes and updates, quadrant rename/style/reorder, focus data, archive list/purge, recurrence history delete.
- **Notes:** `/api/notes` (list, archive, create, patch, delete, move, restore, reorder, checklist items), `/api/vault/bootstrap`, folders, notes (list, get, create, patch, duplicate, reorder, delete, restore, purge, `export.md`), imports from sparks/quick notes.
- **Ideas:** project list filtered to ideas, project create/patch/delete for sparks, `/api/projects/sparks/folders` (CRUD, banner), `duplicate-check`, project screenshots.
- **Chrome served from cache:** `/api/nav`, `/api/auth/me`, `/api/notifications` (last known), settings the pages read (language, theme, calendar, timezone).
Anything the bundled pages call that is **not** in Lane B and not safe offline falls through to Lane C (online) and fails gracefully when offline (the page's own error state).

### 9.3 Images and files
Use today's upload bridge (`internal/ui/upload.go`) for bundled pages; store queued images under the data folder with a size/mime check identical to the server's (5 MB, the server's allowed mime list); show a local thumbnail instantly; replace with the server record after drain.

### 9.4 To-do recurrence — port the server logic exactly
Port `resetDueRecurring` (`src/services/sadhana.ts`) and the helpers it uses to Go, with the user's timezone and "today" computed the way the server does. Run it on To-do load and after every pull. **Parity test:** a table-driven test feeds identical task sets and dates to the TypeScript function (via the local Node server) and to the Go port; results must match for daily, weekly (Mon=0), every-N-days and monthly, including month ends and timezone edges. A reset that Go performs offline must not duplicate when the server later performs it: resets are idempotent (they set the same `done=0` and `recur_last`), and the pull merges by `updated_at`.

---

## 10. Desktop-only extras (D5)

### 10.1 Global hotkeys
- Two system-wide hotkeys registered with the Windows `RegisterHotKey` API (`golang.org/x/sys/windows`), active while the app is running (including when only the tray icon is visible; close-to-tray stays on by default):
  - **Quick capture** (`Ctrl+Alt+H`): opens the **capture window** on the **Idea** target by default; a one-key toggle switches the target between **Idea** and **Sticky note**.
  - **New sticky note** (`Ctrl+Alt+N`): opens the capture window already on **Sticky note** (note or checklist toggle).
- **Capture window:** small, centered, always-on-top, frameless, remembers nothing but its size; one text box (title optional), `Enter` saves, `Shift+Enter` newline, `Esc` cancels, focus is in the box on open and returns to the previous app on close. It writes **through the local API** (an Idea = a project with `status='spark'` created with a client ID; a sticky note = a quick note with a client ID) so it works offline and syncs later. A brief "Saved" confirmation shows. It follows theme, language, RTL, and Farsi input.
- **Settings:** the Desktop settings sheet gets a **Hotkeys** section: both combos editable (press the keys), a Test button, reset to defaults, and a plain message if Windows or another app already owns a combo (registration failure is never silent). Changing a hotkey applies immediately.
- No hotkey ever captures keystrokes outside its own combo (no keyboard hooks).

### 10.2 Kept as they are today
Tray + close-to-tray, start-with-Windows, auto-update every 2 hours with the optional GitHub token, dark/light/system, language, sign-out with account-scoped wipe, manual update check, release-page fallback.

---

## 11. Language, RTL, Shamsi, theme (D9)

- All bundled and proxied pages already carry the web's i18n, RTL and calendar logic; the router must **not break** them: serve-time stamping of `<html lang dir>` and theme for **every** HTML response (existing `InjectShellState` extended to gateway HTML), so there is no EN/LTR flash on Farsi boots.
- **Every new desktop-only screen** (sign-in additions, Sync sheet additions, "Needs your attention", offline page, blocked page, capture window, hotkeys section, banners) must: have EN and FA strings through the existing i18n; use logical CSS properties; flip correctly in RTL; show dates in the user's calendar (Gregorian or Shamsi) and Latin or Persian digits as the web does; follow dark/light/system with the existing dark variants; meet WCAG AA contrast; respect reduced motion.
- Farsi text must render correctly in the capture window and in notes entered offline; test with mixed RTL/LTR strings, ZWNJ, and Persian digits.

---

## 12. The repo split (D7) — exact procedure (Phase 0)

**Goal:** `assadigit/hibana-kanban` = the current Kanban-only app with all its history, releases and tags; `assadigit/hibana-desktop` = the full port, starting from a copy of the final Kanban source.

1. **Freeze.** Confirm `main` of the current `hibana-desktop` is green. Note the current commit and version.
2. **Final Kanban release from the current repo (still named `hibana-desktop`):** change the updater's repository constant to `assadigit/hibana-kanban`, bump the version in lockstep, push to `main` (the autorelease lane publishes it). Installed Kanban apps update to it within two hours and from then on watch `hibana-kanban`.
3. **Rename** the repo to `hibana-kanban` with the GitHub API (`PATCH /repos/assadigit/hibana-desktop` with `{"name":"hibana-kanban"}`). This keeps history, issues, releases and tags. Update workflow files that hard-code the repo name (for example `GH_REPO` in `desktop.yml`), README, and add a banner: "Archived: the full app lives in `hibana-desktop`." Remove `HIBANA-DESKTOP-SPEC.md`, `HIBANA-DESKTOP-START-PROMPT.md` and `HIBANA-DESKTOP-END-SESSION-PROMPT.md` from this repo.
4. **Create** `assadigit/hibana-desktop` (same visibility as before), seed it with a copy of the final Kanban source (single commit: "seed from hibana-kanban@<sha>"), keep `AGENTS.md`, reset `worklog.md` with a header pointing to the origin, copy this spec, `HIBANA-DESKTOP-START-PROMPT.md` and `HIBANA-DESKTOP-END-SESSION-PROMPT.md` to the new repo root, and the spec also to `hibana-source/docs/desktop/`.
5. **Workflows and secrets in the new repo:** point `GH_REPO`, updater constant and docs at `assadigit/hibana-desktop`; set the repo secrets the lanes need (`RELEASE_PAT`, and `HIBANA_SOURCE_TOKEN` if it is still needed). **Secret values cannot be read back from the old repo.** If the agent's environment already provides the token value in an environment variable, set the secret with `gh secret set`; otherwise write the two exact copy-paste steps for Ali in `docs/desktop/OWNER-STEPS.md`. This is the only step Ali may have to do.
6. **Updater continuity:** after step 4, any very old Kanban install that still watches `hibana-desktop` will be offered the full app. This is intended (S2): same app identity, same data folder, schema migrates forward. **Test it** with a fake release server (Section 14.5).
7. **Verify:** both repos green in CI; the Kanban repo builds and releases on its own; the new repo builds a Windows exe, installer and portable zip from the seed.
8. Create branch `full-port` in the new repo and do all further work there (S10).

---

## 13. Security (tokens, storage)

- **Session:** `__Host-hibana_session` held only in Go; stored at rest with **Windows DPAPI** (`CryptProtectData`) in `session.bin` (confirm in Phase 0 whether DPAPI is already used; if not, add it with a migration that re-wraps the existing file); never exposed to JS; sign-out kills the server session best-effort and wipes the cookie, ETag cache, session file and account-scoped mirror rows.
- **GitHub token** (private update repo): stored in the data folder with owner-only permissions and DPAPI-wrapped; only a masked hint crosses to the UI; verified on save; never logged.
- **Gateway:** Section 4 rules; plus tests for: foreign host refusal, `Host`/`Cookie`/`Authorization` stripping from the web view, `Set-Cookie` never reaching the web view, header-injection and path-traversal attempts, request size caps, redirect loops, blocklist (`/admin*`, `/api/admin/*`, clipper) including URL-encoded and case variants.
- **Router:** same-origin only; no CORS opened; Lane B validates input exactly like the server; no endpoint is exposed on any network interface (Wails in-process; Fallback F1 binds `127.0.0.1` only with a per-launch token).
- **Local data:** SQLite mirror in `%APPDATA%\hibana\` (not encrypted, S17), the outbox never stores credentials, logs are redacted (no cookies, tokens, note bodies; IDs and counts only).
- **Updates:** keep checksum verification of downloaded assets; refuse to apply on mismatch; keep the release-page fallback.
- **Dependencies:** `govulncheck` and `npm audit` (in the island scripts) in CI; pin versions; no new network destinations besides the Hibana base URL and the GitHub release endpoints already used.
- **Hotkeys:** `RegisterHotKey` only; no global hooks; the capture window never reads the clipboard unless Ali pastes.
- Write `docs/desktop/SECURITY.md` (threat list, what is and is not protected, how to rotate the GitHub token).

---

## 14. Testing plan

All suites run in CI; none may be weakened to pass. Record exact commands and results in the final report.

### 14.1 Unit and integration (Go and server)
- Go: `go vet` (linux and `GOOS=windows`), `go test -race ./...` for router, gateway, localapi, store, sync, hotkeys (with a fake Windows API), capture.
- Server (`hibana-source`): `npm test` (vitest) for Phase 1: tombstone on every delete path, idempotent creates, delta scoping, paging, ETag, migration back-compat; the existing suite stays green.

### 14.2 Differential contract tests (response parity)
Start a **local Node `hibana-source`** (`npm run migrate:node`, `npm run seed:admin:node`, `npm run start:node`, on a temp SQLite file and a free port), load identical fixtures into it and into the Go mirror, then for **every Lane B endpoint** send the same request to both and compare the normalized JSON (ids, timestamps and unordered sets normalized by documented rules). Add error-path cases (validation errors, not-found, wrong user). One test file per area; a failing diff blocks the merge.

### 14.3 Sync end-to-end (headless Go harness against the local Node server)
Scenarios, each asserting the **server state read back through the real API**:
1. First sign-in → full pull of Kanban, To-do, Notes, Ideas.
2. Offline (server unreachable): create, edit, reorder, complete and delete in each of the four areas; restart the app mid-way; nothing lost.
3. Reconnect → outbox drains in order; counts and badges reach zero; server equals local.
4. **Duplicate-safety:** kill the connection after the server committed a create but before the reply; replay → exactly one row.
5. **Same-field conflict:** edit the same field on "another client" (a second API client in the test) and locally → LWW + "changed on server" notice + rebase.
6. **Delete vs edit** in both directions → "Needs your attention" with Restore-as-new and Discard both working.
7. **Tombstone propagation** from another client for every delete path.
8. **Recurrence parity** (Section 9.4) offline over several simulated days.
9. **Images:** attach offline → drain → server record; thumbnail cache; the 500 MB cap eviction.
10. **401 mid-drain** → sign-in card → re-login → drain resumes, nothing dropped.
11. **429/5xx** handling and dead-letter after 5.
12. **Scale:** 5,000 notes + 2,000 to-dos + 500 tasks: cold start, pull, search/filter latency stay within documented budgets.
13. **Schema upgrade:** start from a saved v4 Kanban mirror and an older full-pull server → migrates, falls back, no data loss.

### 14.4 UI probes (Playwright Chromium on Linux, against the router in loopback test mode with the local Node server)
- Each offline page: loads with the **server killed**; create/edit/delete works; badges and the Sync sheet show the right states; EN and FA/RTL screenshots (first-lane-on-the-right style checks as `probe-uiredesign.mjs` does); dark mode; keyboard use; Persian text.
- Each gateway page (every online row of Section 7): loads, shows the offline banner when the server is killed, and performs its **primary action** (a write for each page that has one).
- Settings: every included section loads; **Owner tools** and **Web clipper** are hidden; `/admin.html` shows the blocked page.
- All existing probes (`scripts/probe-*.mjs`) stay green on the migrated Kanban.

### 14.5 Windows lane (`windows-latest`)
- Build exe, NSIS installer, portable zip, checksums (existing); **silent install, launch, uninstall** test.
- **Windowed smoke through WebView2 + CDP** (Gate G1 and every release gate): launch the real exe, sign in against the local Node server (`HIBANA_BASE` override, test builds only), open three gateway pages, one offline page offline, trigger a hotkey with a synthetic key event, take screenshots as artifacts. If the runner cannot run WebView2 interactively, record exactly what could not be verified; **never claim it passed.**
- **Update path test** with a local fake release server: previous Kanban-only build → full app (S2), and full app → next patch; data and session survive.

### 14.6 Security tests — Section 13 list, as automated tests.

### 14.7 Owner acceptance (optional, 5 minutes, not blocking)
`docs/desktop/ACCEPTANCE.md`: ten numbered steps Ali can do on his own Windows PC (open each of the four offline areas with Wi-Fi off, add something in each, turn Wi-Fi on, watch it sync; press both hotkeys; open Settings; open Dashboard). Everything else must already be proven by the suites above.

### 14.8 Definition of done
All 30 session packages of Section 15A are marked Done in `docs/desktop/PROGRESS.md`, and:
Every row of `PARITY.md` is Done with a passing test or an explicit, recorded exception approved in this spec; all suites green in CI; the Windows lane produces installer + portable zip; docs written; the final report delivered; both repos pushed; releases R1–R4 published; the Kanban-only app updates into the full app in the update-path test.

---

## 15. Phases (the logical roadmap; each ends with a milestone; Section 15A cuts it into sessions)

**Phase 0 — Recon, split, baseline. [P0 · sessions S01–S03]** Read everything in Section 0. Produce `docs/desktop/RECON.md` (verify every **[verify in Phase 0]**: current read/write path of the Kanban island; per-table delta classification; full Lane B endpoint list with captured samples; settings-page selectors for hiding sections; what `tasks.html` is; DPAPI status; hard-delete inventory; Wails file-drop/download options in the pinned version) and the full `PARITY.md` (every page, feature, endpoint). Execute the **repo split** (Section 12). Baseline: all existing tests and the existing probes green in both repos. *Milestone:* both repos exist and are green; RECON and PARITY committed on `full-port`.

**Phase 1 — Server additions (`hibana-source`). [P0 · S04–S06]** Section 8.2 with tests. Dev deploy → verify → backup bookmark → production deploy. *Milestone:* server tests green; dev and prod verified with a real delta call and an idempotent create; the web app unchanged (existing suite and smoke green).

**Phase 2 — Router + gateway + all online pages (Gate G1, then R1). [P0 · S07–S11]** G1 spike first (Section 6.5); then router lanes C/D, offline page, blocked page, injection, downloads, uploads, external links, hidden Owner tools/Clipper, sign-in links, language/theme stamping for gateway HTML. Every online row of Section 7 works. *Milestone:* G1 proven (or F1 adopted and proven); gateway probes + security tests green; **Release gate R1:** merge to `main` — the app is now a strict superset of the Kanban app.

**Phase 3 — Mirror v5 and the unified sync engine. [P0 · S12–S14]** Schema v5, outbox v2, `sync/changes` pull with fallback, tombstones, conflicts table, status model and generalized per-item badge component, Sync sheet extensions. Kanban data flows through the new pull. *Milestone:* sync scenarios 1, 3, 7, 13 green for the Kanban.

**Phase 4 — Kanban offline writes (R2). [P0 · S15–S18]** Local API for the Kanban family (project switcher, board, tasks, labels, sprints, strategies, archives, screenshots), differential tests, migrate the island onto the router, scenarios 2–6, 9–11. *Milestone:* airplane-mode end-to-end for the Kanban; **Release gate R2.**

**Phase 5 — To-do offline. [P1 · S19–S21]** Bundle `sadhana.html`, Lane B for To-do, recurrence port + parity test, scenarios 2–8 for the To-do. *Milestone:* To-do passes UI probes and sync scenarios.

**Phase 6 — Notes and Ideas offline (R3). [P1 · S22–S26]** Bundle notes, sparks, spark; Lane B for quick notes, vault, ideas, spark folders; images; import-from-sparks/quick-notes locally; scenarios 2–12 for these areas. *Milestone:* all four areas offline end to end; **Release gate R3.**

**Phase 7 — Hotkeys and capture window. [P2 · S27–S28]** Section 10, with the Hotkeys section in Desktop settings and the Windows CI synthetic-key test. *Milestone:* both hotkeys capture an Idea and a sticky note offline and they sync.

**Phase 8 — Hardening, parity audit, docs, final release (R4). [P2 · S29–S30]** Re-run every suite; walk `PARITY.md` row by row; security review of the whole diff against Sections 4 and 13; performance check (scenario 12); RTL/Farsi/dark pass on all new screens; finish docs; update `README.md`; write `OWNER-STEPS.md` and `ACCEPTANCE.md`; final report. *Milestone:* Definition of done (14.8); **Release gate R4.**

---

## 15A. The 30-session plan (chunked, prioritized, with checkpoints)

**Why sessions.** The whole port is far larger than one agent session can hold. It is therefore cut into 30 work packages, each small enough to finish **and verify** in one session, each leaving both repos green and pushed, so that a fresh session can continue with nothing but `docs/desktop/PROGRESS.md` and this spec. A session that cannot finish its package continues it in the next session before anything else (that adds a session; never shrink scope to fit).

**Priority tiers (what is usable when):**
- **P0 (S01–S18)** — the full app exists and the Kanban works offline. After **R1** (S11) the app is already a strict superset of today's Kanban-only app (every online page works); after **R2** (S18) the Kanban also works offline with sync.
- **P1 (S19–S26)** — To-do, Notes and Ideas work offline (**R3**, S26).
- **P2 (S27–S30)** — hotkeys, hardening, parity audit, final release (**R4**, S30).
Re-ordering is allowed only **inside** a tier and must be recorded in `PROGRESS.md`. Nothing in the spec may be dropped; if work slips, extra sessions are added at the end of the affected tier and the slip is reported to Ali.

**Checkpoint types** (defined fully in Section 16A): **C1** commit + push (every logical step); **C2** session checkpoint (CI green on the pushed head + `PROGRESS.md` updated); **C3** server deploy (dev → verify → backup → production → verify); **C4** release gate (merge to `main`, confirm the GitHub Release).

| Session | Phase | Tier | Work package | Exit checks (all must pass) | Checkpoints |
|---|---|---|---|---|---|
| **S01** | 0 | P0 | **Baseline + repo split.** Run all existing tests and probes in both repos and record results. Execute Section 12 steps 1–8: final Kanban release that points the updater at `hibana-kanban`, rename, create the new `hibana-desktop`, seed it, workflows/secrets (step 5), branch `full-port`; add `full-port` to the `desktop.yml` build+test push trigger (no release on that branch). Create `docs/desktop/PROGRESS.md` with the 30-row ledger. | Both repos CI green; the new repo builds exe + installer + portable zip; a Kanban build finds the final release in `hibana-kanban` | C1, C2 |
| **S02** | 0 | P0 | **Recon A** → `RECON.md` §1–6: today's exact Kanban read/write path (mirror vs live); DPAPI status; Wails file-drop and download options at the pinned version; settings-page selectors for Owner tools and Web clipper; what `tasks.html` is; the full hard-delete and `updated_at` inventory (every `DELETE FROM` and `deleted_at`). | Every **[verify in Phase 0]** item resolved with file references | C1, C2 |
| **S03** | 0 | P0 | **Recon B + test infrastructure.** Build `scripts/localnode` (boots `hibana-source` on Node with a temp SQLite file, a free port, a seeded user and fixtures for the four areas; used by every later test); capture request/response samples for every Lane B endpoint into `docs/desktop/samples/`; classify each table delta-able vs full-snapshot; finish `PARITY.md` (every page, feature and about 237 endpoints). | `localnode` boots and tears down cleanly in CI on Linux; `PARITY.md` has a row for every endpoint under `src/routes/`; samples committed | C1, C2 |
| **S04** | 1 | P0 | **Server: tombstones, Kanban family.** Migration for `sync_tombstones` + one helper; wire it into every Kanban-family delete (dev tasks incl. bulk, sprints, strategies, task labels, tags, categories, project archives, backlog docs, project delete). | `npm test` green; one test per path proves the tombstone row is written in the same transaction | C1, C2 (branch in `hibana-source`, no deploy) |
| **S05** | 1 | P0 | **Server: tombstones for To-do/Notes/Ideas + client IDs + stamps.** Tombstones for the remaining delete paths; optional `id` with idempotent create on every create used by the four areas and the Kanban; the `updated_at` stamping fixes (Section 8.2 items 2–3). | Tests: same user + same id → `200` same body; other user's id → the ownership-failure result; absent id → unchanged behavior; whole existing suite green | C1, C2 |
| **S06** | 1 | P0 | **Server: `GET /api/sync/changes` + deploy.** The endpoint, paging, ETag, scoping; tests on the Node/SQLite and D1-style adapters; deploy: dev → verify → `npm run bookmark:prod` → production → verify with real calls; first draft of `docs/desktop/SYNC.md`. | Tests green; dev and production verified with a real delta call, an idempotent create and a tombstone; web smoke green | C1, C2, **C3** |
| **S07** | 2 | P0 | **Gate G1.** Router skeleton (lane order), loopback test server, Lane C passthrough; Windows CDP smoke on `windows-latest` proving request bodies, multipart, streaming, redirects and `Set-Cookie` handling; decide pass or Fallback F1. | G1 decision recorded with evidence; if F1, F1 proven the same way | C1, C2 |
| **S08** | 2 | P0 | **Gateway core.** Go-side fetch, cookie capture and removal of upstream `Set-Cookie`, redirect rewrite, 401/login-redirect → sign-in card → reload, hop-by-hop stripping, streaming, `sw.js` stub, offline page, blocklist (admin, clipper), serve-time lang/dir/theme stamping for gateway HTML. | Go tests + security tests (host allow-list, header stripping, Set-Cookie, blocklist incl. encoded variants) green; five representative pages load through the loopback server | C1, C2 |
| **S09** | 2 | P0 | **Gateway completeness.** Downloads (Save-as), uploads, file drop and paste, external links to the system browser, hide Owner tools and Web clipper, Desktop settings card injection, offline banner, sign-in card links to signup/reset, rail navigation between lanes. | Probes for each pass; Windows CDP smoke covers a download and an upload | C1, C2 |
| **S10** | 2 | P0 | **Online-page probes.** For every online row of Section 7: loads, shows the offline banner when the server is killed, performs its primary action; every included Settings section; the full gateway security list (14.6). | All online probes green on Linux; Windows smoke green or recorded honestly as not verified | C1, C2 |
| **S11** | 2 | P0 | **Release gate R1.** Walk every online row of `PARITY.md`; version lockstep check; update-path test (Kanban-only build → full app); write `INSTALL.md`; merge `full-port` → `main`; confirm the GitHub Release. | R1 checklist in `PROGRESS.md` fully ticked; Release exists with installer, portable zip, checksums | C1, C2, **C4 (R1)** |
| **S12** | 3 | P0 | **Mirror schema v5.** All new tables (verbatim DDL from the server migrations), local-only tables, migration runner additions, DAOs, upgrade test from a real v4 snapshot. | Store tests green; v4→v5 keeps all Kanban data | C1, C2 |
| **S13** | 3 | P0 | **Outbox v2.** Client IDs, `base_updated_at`, coalescing, drain rules incl. idempotent replay, dead-letter, named held ops; `pathFor` for every entity. | Sync scenarios 4, 10, 11 green on Kanban entities | C1, C2 |
| **S14** | 3 | P0 | **Delta pull + conflicts + sync UI.** Pull engine with fallback to full pull; tombstone apply; `conflicts` table; merge rules (LWW, "changed on server", "Needs your attention"); generalized per-item sync badge and Sync sheet extensions (EN/FA/RTL). | Scenarios 1, 3, 5, 6, 7, 13 green for the Kanban; sheet probe green | C1, C2 |
| **S15** | 4 | P0 | **Lane B framework + Kanban reads.** Handler registry, validators, error codes, chrome endpoints from cache (`/api/nav`, `/api/auth/me`, `/api/notifications`), the differential-test harness and normalizer; Kanban read endpoints. | Differential tests green for all Kanban reads | C1, C2 |
| **S16** | 4 | P0 | **Kanban writes.** Task create/patch/move/reorder/complete/delete/archive-done/clear-done; labels (create, edit, merge, delete) and task labels. | Differential tests green; outbox rows verified | C1, C2 |
| **S17** | 4 | P0 | **Kanban rest + island migration.** Sprints, strategies, archives, screenshots (offline queue + thumbnail), project switcher/create/patch; move the island onto the router and retire the `hibanaFetch` seam in its own commit. | Differential tests green; all existing probes green | C1, C2 |
| **S18** | 4 | P0 | **Release gate R2.** Kanban airplane-mode end-to-end (scenarios 2–6, 9–11), badges, Sync sheet; fix findings; mark Kanban rows Done in `PARITY.md`; merge → `main`. | E2E green; Release R2 published | C1, C2, **C4 (R2)** |
| **S19** | 5 | P1 | **To-do part 1.** Bundle `sadhana.html` (manifest + drift gates); Lane B reads (`GET /api/sadhana` JSON branch, focus, archive list, quadrant metadata). | Differential tests green; page loads offline in a probe | C1, C2 |
| **S20** | 5 | P1 | **To-do part 2.** Writes: tasks create/patch/complete/move/reorder/delete/hard-delete/restore, journal notes and updates, quadrant rename/style/reorder, archive clear, recurrence-history delete; outbox entities. | Differential tests + scenarios 2, 3 for To-do green | C1, C2 |
| **S21** | 5 | P1 | **To-do part 3.** Recurrence port and its parity test against Node (Section 9.4); conflict/tombstone scenarios; UI probes (EN/FA/dark); offline end-to-end. | Parity test green; scenarios 2–8 for To-do green | C1, C2 |
| **S22** | 6 | P1 | **Notes part 1.** Bundle `notes.html`; Lane B for quick/sticky notes (all `/api/notes`); outbox entities. | Differential tests green; offline probe green | C1, C2 |
| **S23** | 6 | P1 | **Notes part 2.** Notebook/vault Lane B (bootstrap, folders, notes, duplicate, reorder, trash/restore/purge, `export.md`, imports from sparks/quick notes). | Differential tests green; scenarios 2–8 for notes green | C1, C2 |
| **S24** | 6 | P1 | **Ideas part 1.** Bundle `sparks.html` and `spark.html`; Lane B for ideas (project list filtered to ideas, create/patch/delete sparks, spark folders CRUD and banner, `duplicate-check`). | Differential tests green; offline probe green | C1, C2 |
| **S25** | 6 | P1 | **Ideas part 2 + media.** Offline image queue, thumbnail cache, originals on demand, 500 MB LRU cap; Notes and Ideas FA/RTL/dark probes. | Scenario 9 green; probes green | C1, C2 |
| **S26** | 6 | P1 | **Release gate R3.** All four areas airplane-mode end-to-end (scenarios 2–12 for the new areas); mark rows Done; merge → `main`. | E2E green; Release R3 published | C1, C2, **C4 (R3)** |
| **S27** | 7 | P2 | **Hotkeys part 1.** `internal/hotkeys` (`RegisterHotKey`, with a fake for tests), `internal/capture` window, write-through local API for Idea and Sticky note (note/checklist), always-on-top, EN/FA/RTL, Persian input. | Unit tests green; Windows synthetic-key test green or recorded as not verified | C1, C2 |
| **S28** | 7 | P2 | **Hotkeys part 2.** Hotkeys section in Desktop settings (edit combos, test, reset, plain conflict message), behavior while the window is hidden to the tray, offline capture end-to-end. | Probes and end-to-end green | C1, C2 |
| **S29** | 8 | P2 | **Hardening.** Scenario 12 (scale) and performance fixes; security review of the whole diff against Sections 4 and 13; `govulncheck`, `npm audit`, secrets scan; log-redaction audit; DPAPI re-wrap migration verified. | All security tests green; performance budgets recorded in `TESTING.md` | C1, C2 |
| **S30** | 8 | P2 | **Parity audit + final release (R4).** Walk every `PARITY.md` row; RTL/Farsi/dark pass on all new screens; finish all docs; `ACCEPTANCE.md`, `OWNER-STEPS.md` if needed, `FINAL-REPORT.md`; merge → `main`. | Definition of done (14.8) met | C1, C2, **C4 (R4)** |

**Sizing rules for every session**
- One package per session, started only if it can be finished and verified in that session.
- Leave the tree **green and pushed** at the end: no uncommitted work, no failing test left unreported, no half-applied migration, no half-done deploy.
- If a package turns out larger than planned, split it, finish the first half cleanly, record the split in `PROGRESS.md`, and let the next session continue (the ledger then gets an extra row, e.g. `S16b`).

---

## 16. Working rules for the agent

- **Small verified steps.** Run tests, build and lint before each commit; report exactly what you ran and what it printed.
- **Commit and push** at every milestone (and at the end of every working session), to branch `full-port`, with clear messages, one concern per commit. Update `worklog.md` in each repo per `AGENTS.md`.
- **Release gates:** merge `full-port` to `main` **only** at R1–R4, after the Windows lane is green. Never push half-built work to `main`. After a gate, confirm the Release exists with installer, portable zip and checksums, and that the version lockstep holds.
- **Server work:** follow `hibana-source/AGENTS.md`: dev first; `npm run bookmark:prod` before any production migration; additive migrations only; run its existing deploy checks; never edit the production database by hand.
- **Never** weaken a test, ignore an error, put a secret in code/logs/commits/replies, or add a paid service. Do not fix unrelated problems; list them in the report.
- If something is ambiguous and cheap to reverse, decide, record the assumption in `RECON.md` and the final report, and continue. Stop and ask only for something expensive or irreversible.
- Use the `software-engineering-principles` skill if available.
- **Checkpoints and autonomy:** the four checkpoint types C1–C4 and what the agent may do without asking are defined in Section 16A. Follow them literally.
- **Honesty about verification:** anything that could not run (for example, WebView2 on a runner) goes in the final report as **not verified**, with why.

---

## 16A. Session protocol (start, checkpoints, end) and handoff

### A. Starting a session (always the same, automatic)
1. Check access to both repos (Section 0, item 6). Pull both; check out `full-port` in `hibana-desktop` (and the working branch in `hibana-source`).
2. Read `docs/desktop/PROGRESS.md` (the ledger and the last handoff) and, if present, `docs/desktop/NEXT-SESSION-PROMPT.md`. Find the first row of the ledger that is not Done: that is this session's package (Section 15A).
3. **Health check before new work:** `git status` clean; CI state of the last pushed head on `full-port`; run the fast test subset. If anything is red, **fixing it is step one** and is recorded.
4. State in one line: "Session Sxx: <package>".

### B. Checkpoints (what the agent may do without asking)
- **C1 — commit + push:** after every logical step, commit with a clear message and push to `full-port` (work-in-progress commits are fine on `full-port`, **never on `main`**). Never leave more than one logical step unpushed.
- **C2 — session checkpoint:** CI is green on the pushed head; `PROGRESS.md` and `worklog.md` are updated with the session entry (Section D).
- **C3 — server deploy (S06, and any later additive server fix):** deploy to **dev**, verify with real calls; run `npm run bookmark:prod` (backup) and confirm it succeeded; deploy to **production**; verify with real calls; record commands, outputs and the migration number in `PROGRESS.md`. Only additive changes; if a production check fails, stop, roll the code back with the project's existing mechanism, report. Never edit the production database by hand.
- **C4 — release gate (S11 = R1, S18 = R2, S26 = R3, S30 = R4 only):** all gate checks green, Windows lane green, version lockstep verified, **then** merge `full-port` → `main`, wait for the auto-release, and confirm the GitHub Release has the installer, the portable zip and the checksums. The agent performs this autonomously when, and only when, the gate checklist in `PROGRESS.md` is fully ticked.
- Secrets: only as Section 12, step 5 allows.

### C. Ending a session
A session ends when **(a)** its package is done and verified, **(b)** about 80% of the working budget is used (stop starting new steps; finish or cleanly revert the current atomic step), or **(c)** a stop condition applies. Never stop in the middle of a migration, a deploy or a merge. Then run the end-of-session protocol (the file `HIBANA-DESKTOP-END-SESSION-PROMPT.md` contains the exact steps; the agent runs it by itself, and Ali may also paste it).

### D. The end-of-session protocol (what it produces)
1. Tree green, committed, pushed; CI green on the head (or the red item listed as the first task of the next session).
2. `docs/desktop/PROGRESS.md` updated: the ledger row for this session set to Done / Partly done / Blocked with date, commits, and a verification record (exact commands and results; **what was not verified and why**); decisions and assumptions taken; risks; deviations from the spec; unrelated issues noticed.
3. `worklog.md` entry per `AGENTS.md`.
4. `docs/desktop/NEXT-SESSION-PROMPT.md` written (template in Section E), committed and pushed.
5. A five-line plain-language note for Ali: what got done, what is next, whether anything needs him (almost always: nothing), and the next-session prompt printed as the final message.

### E. `PROGRESS.md` format
~~~
# Hibana desktop port — progress
Last updated: <date> · Session: <Sxx> · Branch heads: desktop <sha> / source <sha>
## Ledger
| Session | Package | Status | Date | Commits | Verified | Not verified |
(S01 … S30, plus any split rows such as S16b)
## Gate checklists   (R1, R2, R3, R4 — each a list of tick boxes)
## Decisions and assumptions (numbered, newest last)
## Risks and open questions
## Spec deviations
## Unrelated issues noticed (not touched)
## Last handoff (copied from NEXT-SESSION-PROMPT.md)
~~~

### F. `NEXT-SESSION-PROMPT.md` template (the agent fills every field with real values; no placeholders)
~~~
Continue the Hibana desktop port as session <next id>: <package title>.
Repos: assadigit/hibana-desktop (branch full-port, head <sha>) and assadigit/hibana-source (branch <name>, head <sha>).
First read HIBANA-DESKTOP-SPEC.md Section 15A row <next id> and Section 16A, then docs/desktop/PROGRESS.md.
State of the work: <3–6 plain sentences on what is done and what is half-done>.
Start with: <red CI item or leftover step, if any>; then <the first three concrete tasks of the package, with file paths>.
Watch out for: <real risks and traps found so far>.
Exit checks for this session: <copied from the spec row>.
Checkpoints: <C1/C2/…>. Do the end-of-session protocol when the package is done or the budget is about 80% used.
~~~

---

## 17. Not in this version (possible later work)
Native Windows notifications for client-work reminders; "open in app" deep links from Telegram (would need a custom URL scheme plus a web redirect page); offline mode for Dashboard, Projects, Calendar, Canvas and the rest; code signing; optional database encryption; a merge UI for conflicts.

---

## 18. Final report (end of Phase 8)

Short, plain language. Include: what was built; what was verified and how (commands and results); what could **not** be verified and why; assumptions and decisions (S-list and any new ones); spec deviations; risks (including the G1 outcome and whether Fallback F1 is in use); unrelated issues noticed but not touched; new dependencies and why; the exact remaining steps for Ali (only things needing his own accounts, copy-paste text); where each doc lives; links to releases R1–R4.
