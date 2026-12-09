> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — Full offline & 100% 1:1 (the post-port program)

**Status: DRAFT v1 — awaiting the owner's finalize pass.** The decision register
(§8) is the ask: ten decisions, each with options and a recommendation. Nothing
below starts building until the owner finalizes (per AGENTS.md §3).

**Written:** 2026-12-10, session M2. **Evidence base:** `docs/audits/2026-12-10-offline-1to1-audit.md`
(full file:line audit at full-port `3b23485` / v0.1.79-desktop / island `e0cbfc15`/v0.4.1.67).

---

## 1. Goal

The owner's directive (2026-12-10):

> "we wanna make sure we have a 1:1 version for desktop, then all options available
> offline, with sync button and automatic sync, when they're 100% 1:1 and offline is
> full, we go to have modifications and possible new features for both. because they
> will be technically the same, the new features will be both applied on them
> afterwards. first we need to make sure desktop port is full 1:1 version of web and
> full offline access." — plus the standing rule: "every change we do in hibana web,
> must be applied to hibana desktop for a consistent experience."

Three certification bars, in order:

1. **1:1** — every user-visible capability of the web app exists and works inside
   the desktop app (same UI, same features, same options), minus only the recorded
   platform exclusions (§8 D-08) and plus the desktop-native extras (tray, hotkeys,
   capture window, quick access, mirror, auto-update).
2. **Full offline** — with the network completely absent, a signed-in user with a
   warm mirror can boot into the app without a login wall, use every area's full
   read/write surface, change the local options, and have every write queued and
   converged automatically when the network returns. The inherent-online list is
   §5 of the audit (first sign-in, signup, OTP recovery, invites, server-side
   integrations, updates, admin — honestly online, recorded, never silently broken).
3. **Sync button + automatic sync** — the button already exists; this program
   completes the original §10 contract: start ✓ · every 5 min ✓ · **2 s after the
   last local write ✗** · **window focus ✗** · **internet returns ✗** · manual ✓.

After certification: **shared feature development** (§7) — one feature, both apps,
in one round, from a single 1:1 codebase.

## 2. Scope / out of scope

**In scope:** every item in the audit's gap register (G1–G19), the auto-sync
triggers, the gateway-page offline ladder, the shell-chrome restoration, the
certification walk, and the codified shared-feature law.

**Out of scope (unchanged, decided at D-09):** native Windows notifications for
reminders; Telegram "open in app" deep links; code signing; optional database
encryption; the full merge-UI (the Restore-as-new/Discard sheet already covers the
real conflict class). These stay on the spec §17 later-work list. The
unsigned-build SmartScreen note stays in INSTALL.md.

## 3. The phases

Each phase is one-to-three maintenance sessions (M-numbers continue from M1), each
with the full ritual: the §16A-A health check, gofmt (tabs; never the 34 legacy
files), go vet linux+windows, `go test -race ./...`, the island checksum gate, the
probe env-gate law (grep `'--- SKIP:'`), never weaken a test, root-cause only, and
the merge law (full-port → main only at a gate; every main push = autorelease).

### Phase 0 — Offline boot + hygiene (M3 → release v0.1.80)

1. **The offline-boot fix (G1, D-01).** On `Restore`'s transport error, treat the
   stored session as presumed-live: stamp the island pages authed, open into the
   mirror; the offline quiet line and pending badges tell the truth; if the token
   is actually dead the existing 401 path reopens the login card (relogin resume —
   S18's battle-tested arm). Tests: a new `internal/auth` offline arm + probe arms
   (offline boot → the board loads from the mirror; the login card never blocks a
   warm mirror offline).
2. **The loopback lane table (G2).** Add the six missing island lanes to
   `internal/loopback/loopback.go:67-74`; extend `probe-online.mjs`'s rail arm to
   actually click the links (online: island origin; offline: the island page, not
   the offline page).
3. **The three one-line web warts (G16) + ledger hygiene (G17).** A hibana-source
   round under its own protocol (its AGENTS.md, worklog + Changelogs ritual, C3):
   `let undoTimer` (sadhana-page.js), the `.catch` on the vault-boot promise
   (notes.html), the `folder` icon case (html.ts) — each retiring a named probe
   allowance; the stale newproject comment rides the same commit (G10). Then the
   island re-pin at that ref (twins + SYNC_REF together, the M1 path) + the PARITY
   rows for the 0076 recovery endpoints + the recover.html note. Web deploy +
   desktop release in one round (§7).
4. Release v0.1.80 (user-facing: the offline boot + the warts).

### Phase 1 — Automatic sync, complete (M4 → release v0.1.81)

1. **After-write debounced drain (G9).** Wake the sync loop ~2 s after the last
   local write (the `SetOnWrite` hook → a wake channel / drainTimer reset), so a
   fresh op ships in seconds, not ≤5 min.
2. **Reconnect trigger (G10).** The JS `online` event (already listened) → a
   binding → wake a full round; the 5-min cadence stays as the belt. Optional
   Go-side reachability probe only if the WebView events prove unreliable.
3. **Focus trigger (G11).** Wails window-focus hook → wake (throttled ≥30 s since
   the last round).
4. **The polish set:** pending media visible in the badge/quiet line/sheet
   (G11); sheet Retry/Restore runs a full round (G12); the backoff tick drains
   media too (G13); `markAllSyncing` implements sync-status spec §9 (G14, D-05);
   tray "Sync now" + the configurable 1–60 min cadence in Settings (G15, D-02).
5. Tests: engine wake-path units + probe arms (offline write → the drain fires
   within seconds; offline→online → a round fires; focus → a round fires, throttled).

### Phase 2 — Offline core UX (M5 → release v0.1.82)

1. **Offline search (G3, D-03):** a mirror-warm local fallback for
   `GET /api/projects?q=…` (match over the mirrored projects; the honest empty
   result when cold).
2. **Language, local-first (G4, D-04):** apply the language immediately locally
   (the serve-time stamping consults a local override); the server PATCH defers
   and rides when reachable.
3. **Media polish (G6):** keep the honest 502 + self-heal; record the
   warm-media prefetch idea as out-of-scope unless the owner asks.
4. Record G7/G8/G9 as standing honest behaviors (no code).

### Phase 3 — Offline breadth: the gateway pages (M6–M8, tier by tier; D-06)

The §17 deferred item, now scheduled. Pattern per family (the S24 sparks
precedent): island-ize the page (through the sync pipeline), own its endpoints at
Lane B, mirror what is missing, move the PARITY rows ONLINE→OFFLINE, probes for
the offline arms.

- **Tier 1 (M6):** projects list · archive · all-tasks · notifications — thin
  reads over already-mirrored data or cheap additions. Release.
- **Tier 2 (M7):** dashboard · calendar — aggregate/read-model endpoints over
  mirrored data + due dates. Release.
- **Decision gate after Tier 2 (D-06):** Tier 3 (reports — needs activity data
  beyond the mirror; clients — client-work aggregation) and Tier 4 (canvas,
  whiteboard — new document tables + sync scopes + conflict models; gallery —
  media-cache completeness) are each a real sub-project. Recommended: decide with
  real usage after Tier 2 lands; M8 executes the green ones.
- The web settings page stays online (the desktop settings sheet is the offline
  surface — D-06); the auth pages (signup/reset/confirm/recover) stay online
  (inherent).

### Phase 4 — 1:1 chrome restoration (M9 → release)

Restore the stripped shell chrome onto the island pages (G18, D-07) — through the
web→island pipeline, never a hand-edit: command palette (Ctrl+K), zen mode, soft
navigation, Vim g-keys, micro-interactions, the FAB stack (writes flow through
Lane B and queue offline). Decide at the gate: the first-run tour (a desktop
variant vs skip) and the `#notebook` widget (rides with the dashboard's Tier-2
round). Mobile nav is N/A by platform.

### Phase 5 — Certification (M10 → final release)

1. PARITY re-walk: every row Done or a recorded platform exception; the moved
   ONLINE→OFFLINE rows; the new rows (recovery, any new web routes since).
2. ACCEPTANCE.md v2: the ten steps + the new arms (offline boot straight into
   the board; the automatic reconnect convergence without pressing Sync; the
   2-second after-write ship).
3. FINAL-REPORT addendum: the certification statement against the three bars.
4. The shared-feature law (§7) written into the standing records (README +
   the maintenance prompt).
5. The D2 interactive human round rides along whenever the owner takes it.

## 4. Session plan (estimate)

| Session | Package | Release |
|---|---|---|
| M2 (this) | The audit + this spec | docs only |
| M3 | Phase 0 — offline boot + lane table + the warts re-pin round | v0.1.80 |
| M4 | Phase 1 — the three auto-sync triggers + the polish set | v0.1.81 |
| M5 | Phase 2 — search + language offline | v0.1.82 |
| M6 | Phase 3 Tier 1 — projects/archive/tasks/notifications offline | v0.1.83 |
| M7 | Phase 3 Tier 2 — dashboard/calendar offline | v0.1.84 |
| M8 | Phase 3 decision gate + Tier 3/4 as decided | v0.1.85 |
| M9 | Phase 4 — the chrome restoration | v0.1.86 |
| M10 | Phase 5 — certification + the shared-feature law | final |

Sessions stay small (AGENTS.md §3); tiers split further if a session overruns.
Web-side items (Phase 0's warts, any Tier that needs server read-models) run as
hibana-source sessions under its own protocol first, then re-pin — never hand-edit
the island.

## 5. The standing bars (unchanged)

Island discipline (sync-island.mjs at the pin only) · never weaken a test ·
root-cause only · gofmt/vet/race ritual on every code push · the probe SKIP grep ·
the merge law (full-port → main at gates; every main push cuts a release — RELEASE_PAT) ·
version lockstep (the tag is the one source; the autorelease owns the bump) ·
secrets never in the tree · the harness SQLite belt (busy_timeout) · the
decision-108 probe law.

## 6. Certification checklist (the done-criteria)

- [ ] **1:1:** the PARITY re-walk shows every web page/endpoint/feature Done or a
      recorded platform exception; the shell chrome restored (or consciously
      waived per D-07); no unrecorded differences.
- [ ] **Full offline:** the offline acceptance v2 green — offline boot into the
      app; every area + search + language + settings working; writes queued and
      converged; the inherent-online list accurate and honest.
- [ ] **Automatic sync:** all six §10 triggers live (start, cadence, focus,
      after-write debounce, reconnect, manual) + the polish set; probe arms green.
- [ ] The decision register (§8) fully decided; the shared-feature law recorded.
- [ ] Five lanes green at every gate; releases R-ladder continuing; worklog +
      PROGRESS + RECON current.

## 7. The shared-feature law (the Goal-D process — one feature, both apps)

1. Every user-facing change starts **web-first** in hibana-source, under its own
   session protocol (its AGENTS.md, worklog + Changelogs ritual, its verify
   battery, C3 checkpoint).
2. The **same round** re-pins the island (`sync-island.mjs` PIN_REF +
   PIN_PACKAGE_VERSION, the desktop.yml WEB_REF/WEB_VERSION/SYNC_REF twins) and
   lands the desktop half — the M1 precedent (web fix + re-pin + both releases
   in one round).
3. PARITY gets or updates the row at pin time; PARITY never goes grey.
4. Web deploy + desktop release ship **together**; the owner's rule is the law:
   a web change without its desktop half is an unfinished round.
5. Desktop-native features (tray, hotkeys, capture, auto-update) land
   desktop-first; any web-visible half of them goes web-first per 1.
6. The five verification lanes always; the merge law unchanged.

## 8. Decision register (the owner's finalize list)

| # | Decision | Options | Recommendation |
|---|---|---|---|
| D-01 | Offline boot policy (G1) | A: presumed-live session — open straight into the mirror; a dead token is caught by the 401 relogin flow. B: a "Work offline" button on the login card (explicit extra click). C: both | **A** — matches "your data is on this computer"; the 401 path is battle-tested (S18) |
| D-02 | Sync surfaces (G15) | tray "Sync now"? sync hotkey? configurable 1–60 min cadence? | **tray yes · hotkey no** (the capture hotkeys own the global combos) · **cadence yes, default 5 min** |
| D-03 | Offline search (G3) | A: mirror-warm local fallback. B: keep online-only | **A** — search is core UX |
| D-04 | Language offline (G4) | A: local-first + deferred server patch. B: keep online-only | **A** — a preference should never need the network |
| D-05 | Sheet + badge polish (G11–G14) | implement all (full round on Retry/Restore; media in the badge; §9 markAllSyncing) | **implement all** — each closes a spec'd-but-unbuilt or dead-code item |
| D-06 | Gateway-page offline ladder (G5/G19) | T1 projects+archive+tasks+notifications → T2 dashboard+calendar → gate → T3 reports+clients → gate → T4 canvas+whiteboard+gallery; web settings page stays online | **confirm the ladder**; decide T3/T4 after Tier 2 with real usage |
| D-07 | Chrome restoration (G18) | restore: palette, zen, soft-nav, g-keys, micro-interactions, FAB; decide later: tour, #notebook; N/A: mobile nav | **restore the six; tour + #notebook decided at the Phase-4 gate** |
| D-08 | Recorded exclusions | keep blocking admin console, web clipper, owner tools (open-in-browser instead) | **keep** — browser/server surfaces by nature |
| D-09 | Spec §17 leftovers | native notifications, Telegram deep links, code signing, DB encryption, merge UI | **out of this program** — separate future rounds |
| D-10 | The shared-feature law (§7) | codify web-first + same-round re-pin + paired releases | **confirm** — it is the owner's own standing rule |

## 9. Risks / traps

- The offline-boot fix must keep the 401 semantics honest (a revoked session
  offline is presumed-live until a round can prove otherwise — the relogin flow
  owns it); the probe arms must pin both directions.
- The after-write wake must not spam the drain (the 2 s debounce is the whole
  point; the round serializer already prevents overlap).
- Tier-3/4 of Phase 3 are sub-projects, not sessions — the decision gate exists
  so scope never creeps silently.
- Every web-side change rides the re-pin discipline; an island hand-edit is the
  one irreversible sin in this repo.
