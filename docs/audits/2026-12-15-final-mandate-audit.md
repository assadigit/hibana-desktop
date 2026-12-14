> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# The final mandate audit (M19 — 2026-12-15)

The owner's directive this round: *"the final test, check, and audit according to
our mandate: a 1:1 full offline supported pc client for hibana, except those
things that are ruled out — then plan a spec for it, then give me a prompt to
start it in a next session."* This audit is that final test: the whole
verification battery re-run at the current head in a fresh sandbox, the PARITY
matrix re-walked against the real tree, and — the mandate's own question —
**every not-OFFLINE row mapped to its recorded rule-out**, so the "except those
things that are ruled out" clause is proven complete rather than assumed.

**Baseline (all verified this session):** full-port `0e67bab` (the M18 records
tail on `b9f7ebf`), main `bc80929` = the v0.1.95 lockstep bump, tag
`v0.1.95-desktop` (annotated, points at main), island pin `9a99e187` = web
v0.4.1.74 = SYNC_REF (117 files), hibana-source main `0f9e2978` = the pin +
one DOCS-ONLY commit (Changelogs + worklog; `git diff 9a99e187 0f9e2978 --
src/ public/` is EMPTY — the re-pin law holds, nothing web-side is waiting for
a desktop half). The GitHub release API answers `/releases/latest` =
v0.1.95-desktop with the installer 11,871,808 B + the portable zip
10,266,557 B + checksums.txt 266 B — the exact recorded assets.

**Verdict up front: the mandate is MET at v0.1.95.** 1:1 holds (255/255
endpoint rows set-equal with the live route walk at the pin; every feature row
Done), full offline holds (OFFLINE 145 · every offline family's own probe
re-run green in this sandbox), and the ruled-out register is accurate and
complete (all 72 ONLINE + 18 EXCLUDED + 5 AUTH + 15 n/a rows map to a recorded
rule-out — the table in §3). The audit's finds are records-tier plus one CI
scheduling line (F-7), not product code: the stale by-design enumeration in
the M18 hand-off prompt, the M10-era certification addendum, the v2
acceptance steps, one partially-stale recorded reason (decision 66), and the
M18 differential's missing lane line. The certification-v2 round that closes
them is spec'd in `docs/specs/certification-v2.md` (this session's other
deliverable).

---

## 1. What this audit ran itself (the fresh-sandbox re-verification)

Toolchain rebuilt from scratch for this session (the standing §16A-A health
check): Go go1.27.5 (the toolchain pin; stdlib compiles), bun at the pin,
Playwright chromium **1248** (the source repo's playwright 1.64 pin), the
hibana-source checkout at `9a99e187` with `bun install --frozen-lockfile`.

| Arm | Result |
|---|---|
| `gofmt -l .` | **exactly the 34 legacy files** (the standing count; never `-w` them) |
| `go vet ./...` (linux) | PASS |
| `GOOS=windows go vet ./...` | PASS |
| `go test -race ./...` | **EXIT=0 — 16 packages ok** (root + 15 internal; winshell + edge carry no tests), the full suite incl. every store/sync/localapi battery |
| Island checksum gate `sync-island.mjs --check` | **OK ×2** — 117 files byte-identical at pin `9a99e187`/v0.4.1.74 |
| Secrets scan (`secrets-scan.mjs`) | PASS (no secrets in the diff vs main or the tracked worktree) |
| Version lockstep | main `bc80929` = wails.json 0.1.95 + `Version = "0.1.95-dev"` + tag `v0.1.95-desktop`; full-port's wails.json deliberately behind (the autorelease owns the bump) |
| probe-gallery (M18) | **22/22 ALL GREEN**, 0 SKIP (24 s) |
| probe-canvas (M17b) | **19/19 ALL GREEN**, 0 SKIP (25 s) |
| probe-whiteboard (M17b) | **17/17 ALL GREEN**, 0 SKIP (22 s) |
| S10 online battery | **61/61 ALL GREEN**, 0 SKIP (37 s) — the real pages through the real gateway chain |
| S18 airplane E2E | **73/73 ALL GREEN**, 0 SKIP (2 m 04 s) — the offline writes → outbox → reconnect convergence story |
| Differential + scenario batteries | see §1.1 |
| CI at the audited head | the desktop workflow at `0e67bab` = completed success (observed via the API this session) |
| Live workers | **both healthy at schema 77**: prod `hibana.ir` `{ok,prod,db:up,77}` + dev `hibana.<subdomain>.workers.dev` `{ok,dev,db:up,77}` |
| Live login (one attempt) | **401 invalid_credentials** — the recorded credential-rotation class (M12/M17/M18); one attempt only, the anti-brute-force law holds; the live real-account arms stay honestly absent |
| `/releases/latest` | v0.1.95-desktop (the auto-update path; the owner's machine has it) |

Every green log was grepped for `--- SKIP:` and `FAIL` — zero hits (decision
108's law). The S10 harness's vendor font-face console noise (vazir /
general-sans MIME refusals) is the recorded harness artifact, not a failure —
all 61 checks pass with it present.

### 1.1 The differential + scenario batteries

Run exactly as the CI sync-scenarios lane runs them (the
`HIBANA_S13_SCENARIOS=1` gate + the source checkout — the first full-lane
invocation outside CI, which is how find F-7 surfaced):

- **The sync-scenario set** (S13+S14+S18+S20+S21+S23 + M4WakePath +
  M13ClientsMirror + M16ReportsMirror + M17CanvasMirror):
  **10/10 PASS, 87 s** (the M17 record's own 88 s reproduced).
- **The localapi differential set** (S15 Kanban · S16 Writes · S17 REST ·
  S19/S20 To-do · S21 RecurrenceParity · S22 NotesQuick · S23 NotesVault ·
  S24 Ideas · S25 Media · M7 DashboardCalendar · M14 Clients +
  NotificationsFragment + CalendarTasks · M15 ClientWrites · M16 Reports ·
  M17 Canvas · **M18 MediaGallery**): **18/18 PASS** — every differential
  green at the audited head, including the M18 battery (which CI does not
  schedule — find F-7).
- **TestS25MediaScenarios + TestS29ScaleScenario** (the media scenarios +
  the performance budgets): green (the audit's PROGRESS row carries the
  tails).

## 2. The 1:1 bar — the endpoint surface is provably complete

The one question a parity matrix cannot answer about itself is **drift**: did
the web app grow a route the matrix never rowed? This audit answered it with
the walker itself — `parity-walk.mjs` against the hibana-source checkout at
the pin:

- **269 routes walked from 52 files** = 255 endpoint rows (253 src/routes +
  the two 0076 recovery rows) + the 14 app.ts root page routes (section B).
- **Set-equality: 255/255.** Routes in the walk but not in PARITY: **zero.**
  Rows in PARITY not in the walk: **zero.** The endpoint set at `9a99e187` is
  exactly the rowed set — no new web surface is missing its desktop answer,
  and no row is stale.
- The strict mode counts re-tallied by script over the table: **OFFLINE 145 ·
  ONLINE 72 · AUTH 5 · EXCLUDED 18 · n/a 15 = 255** — the header's claimed
  counts are exact (the two cache-lane rows count OFFLINE; decision 107's
  reclassified row counts ONLINE — the M10 strict-walk rule, re-applied).
- Section A's 40 feature rows + the D-table: every row Done with its citation
  (the M10 citation-resolution walk verified every citation maps to a real
  test; nothing has been weakened since — this audit re-ran five of the cited
  probes + the full race suite green).

## 3. The ruled-out register (the mandate's "except" clause, proven complete)

Every not-OFFLINE row of the 255, mapped to the recorded decision that rules
it out. **Nothing is ONLINE by accident.**

| Rule-out class | Rows | The recorded authority |
|---|---|---|
| **The auth/account lifecycle** (signup, reset, verify, invites, captcha, password change) | 10 endpoint rows + section A rows 2, 3, 3b, 4 | the audit's §5 inherent-online list (first sign-in, signup, recovery, invites — honestly online by nature) |
| **Server-side integrations** (the AI proxy, the dev Telegram status) | 3 endpoint rows | audit §5 (server-side integrations: AI/MCP, email, Telegram) |
| **The web Settings page family** (settings, avatar, trash, Telegram link, the 22 MCP-settings rows, Obsidian import, the three server-side exports) | 38 endpoint rows + section A row 24 | **D-06**: the web settings page stays online; the desktop Settings sheet (D3) is the offline surface — every one of these is a settings-page or server-side surface |
| **The project-detail page family** (projects/:id, logo×3, note, backlog×3, hurdles×5, links×4, the :id PATCH/DELETE arms) | 18 endpoint rows + section A row 8 | **decision 66** (§19.3/§17.6): the detail payload folds tables the mirror does not carry — *see find F-4 for the precision note* |
| **The projects drag reorder** | 1 endpoint row | **decision 107**: the projects page's own drag surface; the island's board never calls it |
| **The canvas promote** | 1 endpoint row | **decision 154c**: the web's own page sends it direct, never queued — an online action by the web's own design |
| **The palette search arm** | 1 endpoint row | **§38.1**: spans unmirrored FTS families; offline it answers its own honest best-effort empty groups |
| **The admin console** | 18 EXCLUDED endpoint rows + section A rows 25/26/27 | **D-08**: admin console, web clipper, owner tools — browser/server surfaces by nature, offered as "open in browser" |
| **Server-side/dev surfaces** (MCP OAuth, webhooks, health, dev ping) | 15 n/a rows + section A row 30 | never app surfaces (PARITY's own header class) |
| **The notifications PAGE** | section A row 21 (page half) | **decision 133**: the READ is offline since S15 (the chrome cache serves the last-known feed verbatim); the page itself stays a gateway surface — no web write arms exist to port |

72 = 10 + 3 + 38 + 18 + 1 + 1 + 1. The auth family's 5 AUTH rows (login,
logout, me, the two 0076 recovery endpoints) are the bridge's own card — the
relogin resume is the battle-tested S18 arm.

**The desktop extras** (the mandate's "plus" side): tray, global hotkeys +
capture window, quick access, the DPAPI wrap, the auto-updater — section D
rows D1–D8 all Done, and the packages (`internal/hotkeys`, `capture`,
`quickaccess`, `dpapi`, `update`, `tray`) all rode the race suite green above.

## 4. The finds (all records-tier; no code gap found)

- **F-1 — the stale by-design enumeration in the M18 hand-off prompt.** The
  M18 NEXT-SESSION-PROMPT says "rows 5/7/8/15/19/20/21/23/24 ride Lane D BY
  DESIGN" — that is the **M8-era** gateway-page list. At the M18 head rows 5
  (dashboard), 7 (projects), 15 (calendar), 19 (archive), 20 (reports), 21
  (read), 23 (all-tasks) are OFFLINE (M11/M6/M7/M16). The precise current
  by-design ONLINE page set: **2, 3, 3b, 4 (the auth family) · 8 (project
  detail, decision 66) · 21's page half (decision 133) · 24 (settings,
  D-06)**. Corrected in this session's records tail + the certification spec
  carries the register (§3 above) as the canonical table.
- **F-2 — the FINAL-REPORT certification addendum is M10-era.** Its exception
  list still names as open: the Tier-3/4 ladder (closed M14–M18), the tour +
  #notebook (closed M11), the M9b dashboard/projects deferral (closed M11),
  the client-tasks Coming-up degradation (closed M14), and the counts
  OFFLINE 128 · ONLINE 89 (now **145 · 72**). The three certification bars
  themselves still hold — the numbers and the exception list need the v2
  rewrite (the M20 spec's core deliverable).
- **F-3 — ACCEPTANCE.md is v2 (twelve steps, M10-era).** The post-ladder
  areas (canvas/whiteboard/reports/clients/gallery — all offline now) have
  no owner steps. A v3 (the human round for the closed ladder) is the M20
  spec's second deliverable.
- **F-4 — decision 66's recorded reason is partially stale.** §17.6 named the
  detail payload's unmirrored tables as "hurdles, links, screenshots,
  project_history_log, quick_notes and canvas_elements — four of those the
  mirror does not carry". At mirror v11, **hurdles (M16), quick_notes and
  canvas_elements (M17) are mirrored**; what remains unmirrored is **links,
  screenshots, project_history_log**. The rule-out still holds in substance
  (the payload still folds unmirrored tables) — but the certification should
  re-record the reason precisely and name the revisit honestly: a
  project-detail offline round would need a mirror v12 (links + screenshots +
  history) — its own round under the ladder law, never a gap in the mandate.
- **F-5 — two probe-count records drifted (observation, no action needed).**
  The M17b record says "18 checks each" for the two board probes; this audit
  measured canvas **19** / whiteboard **17** (all green, 0 SKIP). The checks
  themselves evolved with later amendments; the record's number is
  approximate. Noted here so the certification-v2 numbers are the measured
  ones.
- **F-6 — the standing open arm is unchanged: D2, the interactive human
  round.** Every machine-provable arm is green; the one arm the machines
  cannot close for Ali is his own ~10 minutes on ACCEPTANCE (v3 after M20).
- **F-7 — the M18 differential battery never rides CI.**
  `TestM18DifferentialMediaGallery` is gate-enabled
  (`HIBANA_S13_SCENARIOS=1`, the shared write-battery gate) but the
  sync-scenarios lane's localapi `-run` list in `desktop.yml` was never
  extended with it — it ran green locally at M18 (recorded) and never
  re-runs on pushes. Found by this audit's own full-lane invocation (the
  first outside CI). The battery itself is green (18/18 above, it included).
  The fix is one pattern in the lane's second `go test` command — the
  certification spec's W1 (the b9f7ebf env-name class: a harness that
  landed without its lane line).

## 5. The verdict against the mandate

> "a 1:1 full offline supported pc client for hibana, except those things
> that are ruled out"

- **1:1 — HOLDS at v0.1.95.** 255/255 endpoint rows set-equal with the live
  walk at the pin; 40/40 feature rows Done; the shell chrome, the tour, the
  #notebook all in; the desktop extras present and green; the admin/clipper/
  owner-tools exclusions recorded (D-08) with the blocklist tests.
- **Full offline — HOLDS.** OFFLINE 145 of 255 endpoint rows + every page
  family except the recorded by-design set; the five probes re-run green in
  a fresh sandbox (192 checks total, 0 SKIP); the airplane E2E proves the
  offline write → outbox → reconnect convergence end to end; the offline
  boot (D-01) and the six sync triggers are the S18/M4 arms, green.
- **"Except those things that are ruled out" — COMPLETE.** Every one of the
  110 not-OFFLINE rows maps to a recorded rule-out (§3); zero rows are
  online silently; zero web routes exist without a row. The ruled-out
  register is the certification's honest exception list.

The certification-v2 round (the spec this audit ships) turns this verdict
into the owner-facing record set: the FINAL-REPORT addendum v2, ACCEPTANCE
v3, the corrected enumeration, and — recommended — the release that carries
the certified state on main.

---

*Audit evidence gathered at full-port `0e67bab` / tag `v0.1.95-desktop` /
island `9a99e187` in a fresh sandbox; the only writes this session made were
the records/spec/prompt files themselves. Credentials used, not stored.*
