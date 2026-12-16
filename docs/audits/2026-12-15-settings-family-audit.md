> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — The D-06 settings family (the web Settings page offline, the owner's four-part order part C, the "multi-session mirror race")

**Written:** 2026-12-15, session M25 (the owner's own four-part order part C — the M21/M22/M22b
mirror-v12 pattern is the round's template: this ritual session owns the audit + the spec +
the owner's questions; the build halves ride their own start prompts after). **Read at:**
hibana-desktop full-port `4503964` (the M24 records tail) + hibana-source main `c5e49c74`
(the island pin `77dc7084` = v0.4.1.74→0.4.1.77 lineage; `c5e49c74` is docs-only above the
code `77dc7084`, verified). **Question:** what does taking the register's biggest remaining
gateway block — the D-06 settings family: section A page row 24 (/settings.html) + its 38
endpoint rows — offline actually require, in what order does the law build it, and which
sections honestly keep their recorded rule-outs?

The answer in one line: **the family splits three ways — (1) three sections whose data is
ALREADY mirrored and whose endpoint rows are ALREADY OFFLINE (Tags S16, Categories S17,
the three restores), so the round only owes the page embed + the trash listing arm + the two
chips-fragment arms; (2) the Preferences/View-options/Account-avatar block, which rides the
PROVEN chrome-cache class (a 4th cached read: the settings overview) + the queued-PATCH
class (the D-04=A local-first law) + the media-queue/cache-lane classes for the avatar —
NO new scope, NO new mirror table, NO migration anywhere; and (3) the honestly server-only
sections (Invites, password change, the Telegram link flow, Obsidian import, the four
file exports, the 22 MCP rows) whose recorded rule-outs this audit RE-VERIFIES and
recommends KEEPING — plus ONE honest web seam owed either way: the trash purge/empty arms'
two UNSTAMPED AP-32 null-outs (the S05 class — every sibling null-out stamps).**

## §1 The page's real section map at the pin 77dc7084

`public/settings.html` (838 lines) carries six tab buttons (the `data-settings-tab` bar:
Preferences · Appearance · Account · Telegram · Data · AI Access) over FIFTEEN cards. The
PARITY row-24 enumeration is exact against the file (verified line by line):

| # | Section (id) | The reads it makes at load | The writes it makes | Its endpoint rows in the register |
|---|---|---|---|---|
| 1 | Preferences `#settings-prefs` (x-data `prefs`) | GET /api/settings + GET /api/settings/overview (S75's one-boot-read) + GET /api/ai/models | PATCH /api/settings (language, calendar[derived], timezone) | GET/PATCH /api/settings + GET /api/settings/overview (3 of the 38) + /api/ai/models (another family's row) |
| 2 | View options `#settings-views` (x-data `views`) | the same overview's prefs slice (dash_show_header/projects/todo/notebook/activity + dash_order) | PATCH /api/settings (the same route) | — (rides row 1's rows) |
| 3 | — pure client prefs inside row 1: page width, ov-tasks visibility, Focus mode, AI model pick, auto-polish, custom AI instructions (boot.js/localStorage; magic-wand.js per-request) | none (localStorage) | none (localStorage) | — (no rows; the model LIST rides /api/ai/models) |
| 4 | Account `#settings-account` (x-data `account` + `avatar`) | GET /api/auth/me (the overview's me slice) | PUT/DELETE /api/settings/avatar + PATCH /api/auth/password | avatar ×3 (PUT/DELETE/file) + /api/auth/password (AUTH family's row) |
| 5 | Theme `#settings-appearance` | none (localStorage, settings.ts's own §14 comment) | none (localStorage) | — (no rows; the desktop sheet's SetTheme owns the desktop's theme) |
| 6 | Tags (the unnamed card at :264) | hx-get /api/tags → the HX chips FRAGMENT into #taglist | hx-post /api/tags (create) | the tags family's five rows — **ALREADY OFFLINE since S16** (not in the 38) |
| 7 | Categories `#settings-categories` | GET /api/categories (the JS composer) | POST /api/categories + PATCH/:id + POST/:id/archive + DELETE/:id | the categories family's five rows — **ALREADY OFFLINE since S17** (not in the 38) |
| 8 | Invites (x-data `invites`) | the overview's invites slice (GET /api/auth/invites standalone legacy) | POST /api/auth/invites (generate) + POST /api/auth/invites/email (Resend) | the AUTH family's rows (not in the 38 — the M19 register's line 1) |
| 9 | Telegram `#settings-telegram` (x-data `telegram`) | the overview's telegram slice (GET /api/telegram/status standalone legacy) | POST /api/telegram/link-code + DELETE /api/telegram/link | telegram ×3 (3 of the 38) |
| 10 | Obsidian import `#settings-data` | none | POST /api/import/obsidian (multipart .md/.zip) | 1 of the 38 |
| 11 | Export & backup | none | four `<a download>` GETs: /api/export?format=json · ?format=md · /tasks.csv · /obsidian.zip (+ /calendar.ics — already OFFLINE, M7) | 3 of the 38 (the .ics is another family's OFFLINE row) |
| 12 | Trash `#settings-trash` | GET /api/settings/trash (the overview's trash slice) + the restore POSTs (notes/projects/sadhana — **ALREADY OFFLINE rows**) | POST /api/settings/trash/empty + POST /api/settings/trash/purge | trash ×3 (3 of the 38) |
| 13 | Web clipper `#settings-clipper` | none | none (a bookmarklet href) | **EXCLUDED row 26** (D-08 — hidden, gateway-blocklist) |
| 14 | Owner tools `#owner-tools` | none | POST /api/admin/backup (owner-only) | **EXCLUDED row 25** (D-08 — hidden until role=owner) |
| 15 | AI Access `#settings-mcp` (x-data `mcpSettings`, mcp-settings.js) | 10 GET reads of /api/mcp-settings/* | 12 writes (grants/tokens/pending/enabled/test) | the 22 MCP rows (22 of the 38) |

The 38 decompose exactly: settings ×3 · avatar ×3 · telegram ×3 · import ×1 · export ×3 ·
trash ×3 · mcp ×22 = 38 ✓ (the register's count re-derived from the page map; GET
/api/dev/telegram-status — the 40th `probe-online:settings` grep hit — is the
server-side-integrations family's row, not D-06's).

## §2 The data model behind each section — mirrored, servable, or machinery

The scope registry (`src/services/sync/delta-collections.ts`, the nine scopes) is the
law: its own header excludes the machinery ("`users` (password hashes, emails, session
material), `invites`, `sessions`, `mcp_*`, `telegram_*` and every other machinery table
are not in any registry and can never be served by the delta"). The audit's table-by-table
verdict at the pin:

| Section's data | Table(s) | Mirrored today? | The honest offline vehicle |
|---|---|---|---|
| Preferences + View options | `users` (language_pref, calendar_pref[derived from language], timezone, dash_show_header/projects/todo/notebook/activity, dash_order — 0001/0022) | **NO** — users is never served (the registry law); `users` has **no updated_at at all** (0001's birth set) | the me CHROME CACHE already carries language_pref/calendar_pref/timezone/avatar_path (auth.ts:179 me = USER_FIELDS + the three prefs); dash_show_*/dash_order are carried by NO cache → the settings OVERVIEW joins the chrome-cache class (a 4th cached read — see §4) |
| Account/avatar | `users.avatar_path` (0012) + the bytes in the GitHub assets repo (`avatars/<uid>/avatar-<ts>…`) | path: NO (rides the me cache); bytes: NO (the Worker proxies reads — settings.ts:233) | path via the me cache; the file GET via the **media cache-lane law** (fill online, placeholder offline — the M18 decision-156 class); PUT/DELETE via the **media-queue class** (the logo family's shape — a queued avatar kind, drain → PUT/DELETE) |
| Theme | localStorage only (settings.ts:19 comment: "per-device, stays in localStorage — no schema change") | n/a | pure client — works offline by construction on an embedded page; the desktop's own SetTheme binding already owns it |
| Tags | `tags` (0001) | **YES — kanban WHOLE set** (delta-collections.ts:249); the four write arms tombstone (tags.ts:145/189/218); usage_count rides the set | the existing S16 localapi arms (list JSON + create/rename/merge/delete through the outbox); the page's HX chips FRAGMENT arm is the one un-owned piece (labels.go's own header: "the HX chips arm is a settings-page fragment — NOT owned") |
| Categories | `categories` (the 16-tile curated library) + `project_categories` | **YES — kanban WHOLE sets** (:254/:260); the delete arm tombstones + stamps its null-out sweep (categories.ts:192/202) | the existing S17 localapi arms (list + create/rename/recolor/archive/delete through the outbox) — zero new data work |
| Invites | `invites` (0001) + Resend email | NO — machinery by the registry law; the send arm EMAILS (server-only by nature) | **keep the rule-out** (the auth family's line 1 owns it — re-verified: the code flow + the email side effect are server-anchored) |
| Telegram | `users.telegram_chat_id` + `telegram_links` (the code mint) + the webhook surface (telegram-webhook.ts) | NO — machinery (telegram_* + users) | **keep the rule-out** (the linking FLOW is the webhook's: the bot must receive /start \<code\> server-side; a cached status alone buys nothing real) |
| Obsidian import | writes `tags` + `projects` (sparks) from server-side .md/.zip parsing (import.ts:65/:90) | the target tables ARE mirrored, but the lane is a multipart file upload + server-side parse | **keep the rule-out** (the one-time-import vocabulary; a client-side parser + queued spark-creates would be a whole new surface — a named round, never this one) |
| Export & backup | reads EVERYTHING: buildUserSnapshot (~20 queries) · tasks+projects JOIN (csv) · the vault builder (zip) · the ics loader | all the DATA is mirrored (the .ics is already generated from the mirror offline — M7's tier2 arm) | **keep the rule-out for the three file exports** (json/md/csv/obsidian.zip are rare "backup/leaving" actions; four new render surfaces over the mirror is a named later round — the .ics precedent proves the class when the owner wants it) |
| Trash | `projects` + `quick_notes` + `sadhana_tasks` rows with deleted_at set (settings.ts:55 collectTrashItems) | **YES — all three are DELTA collections and every one carries deleted_at** (delta-collections.ts:71/:103/:112) | a localapi /api/settings/trash arm computing collectTrashItems' EXACT shape from the mirror (the differential law); the restore POSTs are ALREADY-OFFLINE localapi arms (quicknotes_write.go:414, sadhana_write.go:1008, kanban_rest.go:1510); empty/purge queue as outbox ops (see §3) |
| AI Access (MCP) | `mcp_grants` · `mcp_tokens` · `mcp_actions` · `mcp_audit_log` · `mcp_pending_changes` · `mcp_oauth_tokens` (+ setMcpEnabled) | NO — machinery by the registry law, and BY NATURE: pending approvals arrive from agents VIA THE SERVER; the OAuth + test-token arms are server round-trips | **keep the rule-out** (22 rows — the server's own control plane; mirroring the grants would only ever be a stale display of a live consent surface) |

**No new sync scope, no new mirror table, no migration anywhere.** The three mirrored
families need nothing; the prefs ride an existing cache class; the avatar rides two proven
queues/lanes. The one server-code seam the audit found (§3's stamps) is code-only.

## §3 The mutation map — every write site, and the round's two honest finds

**The trash purge/empty arms (settings.ts:274/:298) are the family's only hard-DELETE
arms** — and under the recorded doctrine they owe NO tombstone: the soft-delete moment
already wrote one, same-tx (projects/index.ts:93, quicknotes-cores.ts:141,
sadhana/tasks.ts:225 — verified), and SYNC.md §4's law stands verbatim: "the server's cron
hard-deletes trashed rows WITHOUT a new tombstone… do NOT expect the server to re-announce
purges" — the user purge/empty joins exactly that class (only-soft-deleted rows, the
residue accepted, a restore-then-404 drops + re-pulls). The mirror-side treatment is the
recorded either/or: age local trash rows out at 7 days or accept the residue.

**THE FIND (the one honest web seam this round owes either way) — the two AP-32 null-outs
are UNSTAMPED.** settings.ts:291 (the purge arm): `UPDATE quick_notes SET project_id =
NULL WHERE project_id = ?` and settings.ts:316 (the empty arm): the same sweep under the
user's purged projects — both mutate `quick_notes` rows **without bumping
`updated_at`**, while EVERY sibling null-out in the tree stamps (verified: categories.ts:192
`dev_tasks SET category_id = NULL, updated_at = ?`; projects/index.ts:659 the spark-folder
sweep; vault/folders.ts:188; mcp/undo.ts:247/:264). `quick_notes` is a DELTA family —
a desktop holding an attached note never learns the attach is gone: the note's attach chip
points at a purged project forever (until the note's own next edit). The fix is the S05
seam class, code-only, no migration: both sweeps gain `updated_at = ?`. (The categories
null-out of `project_archives` — categories.ts:195 — is the same unstamped shape but rides
a WHOLE-table set, so the whole refresh carries it: correctly NOT a seam.)

**The second find (an observation, recorded — never silently fixed): the tags create form's
observed wire behavior.** settings.html:267: the create form is
`hx-post="/api/tags" hx-target="#taglist" hx-swap="innerHTML"`, but tags.ts:96's POST arm
answers **201 JSON `{ok,id}` unconditionally** (no isHtmx fragment arm, no HX-Trigger
refresh) — so the swap drops the raw JSON text into #taglist until the next full reload.
There is no JS intercept (verified: no taglist handling in any public/js file). The parity
battery must PIN the wire's truth if the page embeds (the differential law); a WEB fix
(a 201 fragment arm or an HX-Trigger re-get) is its own shared-feature round if the owner
asks for it — recorded here so it is a decision, not a surprise.

**The avatar PUT's other lane note (for the spec):** the web normalizes to a 256×256 PNG
client-side (avatarUploadSchema pins image/png|jpeg|webp, sniffed — settings.ts:223), so
the desktop's queued avatar bytes can carry the same normalized payload; the GitHub
not-configured arm (`github_not_configured`) and the 429 upload-rate arm must stay
byte-parity answers on the localapi side.

## §4 The verdict — the round's shape under the recorded laws

The D-06 rule-out's recorded reason ("the web settings page stays online; the desktop
Settings sheet (D3) is the offline surface") was TRUE when written (M8's gate) and is now
half-stale the same way decision 66's was: **three of the page's sections (Tags,
Categories, the trash restores) are already offline rows, and the mirror already carries
every row the Trash panel lists.** The honest split for the build halves:

1. **THE WEB HALF (a small source round, no migration):** the two AP-32 stamp seams at
   settings.ts:291/:316 (the S05 class, ~2 lines) — the only web bytes the offline story
   strictly needs. Optional riders if the owner picks them: the tags-create fragment fix
   (§3's find). Everything else on the web stays untouched — NO new scope, NO registry
   entry, NO wire delta the desktop depends on.
2. **THE DESKTOP DATA HALF:** the localapi's settings family — GET /api/settings +
   GET /api/settings/overview served from the 4th chrome-cache entry (the sync round's
   RefreshChrome gains one path; the localapi chromeNames gains one row — both pinned
   contracts extended additively, the M22 appendix law) · GET /api/settings/trash
   computed from the mirror (collectTrashItems' shape byte-parity) · the queued
   trash/empty + trash/purge ops (the outbox answers 200-drop; the local rows drop
   immediately — the local truth) · the queued PATCH /api/settings op (the D-04=A
   local-first law: apply locally, flush on reconnect — the SetLanguage precedent
   generalized to timezone/dash_*; NO 409 class — the route is LWW by nature, no ids) ·
   the avatar arms (PUT/DELETE through the media queue's avatar kind + the file GET
   through the cache lane — the logo family's shape) · the trash age-out sweep (the
   recorded §4 doctrine's honest arm: rows with deleted_at older than 7 days drop from
   the mirror's trash view — mirroring the server's own cron, never touching live rows) ·
   the differential battery + the lane line in the SAME commit (the F-7 law).
3. **THE PAGE HALF:** settings.html through the island pipeline (the M22b project.html
   precedent — the doc, the Lane A lane, islandDocPaths' pair) + the tags chips fragment
   arm + the create-form's pinned wire behavior + the honest degradation of the
   server-only sections (Invites/Telegram-link/Obsidian-import/the three file
   exports/MCP/the password form answer their honest offline cards — the
   placeholder/dead-wire classes, never a fake) + the probe (probe-settings grows the
   offline story; the S10 amendments per the decision-143 class) + the PARITY flips.
4. **THE FLIPS + THE RELEASE:** the rows that honestly move: GET/PATCH /api/settings,
   GET /api/settings/overview, GET /api/settings/trash, POST /api/settings/trash/empty,
   POST /api/settings/trash/purge, PUT/DELETE/GET /api/settings/avatar/file — up to
   NINE of the 38 flip OFFLINE (the exact set per the owner's picks below); page row 24
   flips with them (the register's heaviest still-gateway surface closes); the counts
   re-tallied by script; the release through the merge law at the fully-green checklist.
   The 29 honestly-server-only rows (mcp ×22, telegram ×3, import ×1, export ×3) KEEP
   their recorded rule-outs — re-verified by this audit, and the register's line refreshes
   the same way decision 66's did.

**What needs the owner's call (the questions at the open, A/B/C):** (1) the slice order —
web half + data half in one round vs the M21/M22 two-session shape (the recommended
default: the two-session shape — the data half is a battery-sized round, the page half
a probe-sized one); (2) the exports — keep the rule-out (recommended) or build the offline
arms as a named later round; (3) the Telegram/Invites/MCP sections — keep the rule-outs
(recommended) vs partial-offline treatments; (4) the tags-create fragment observation —
pin the wire as-is (recommended) or fix the web first. NO migration approvals are needed
this round — the audit found none (rule 4's ritual is not triggered).

## §5 What this audit checked, and how

Read-only walks at the pin `77dc7084` (no bytes changed, no credentials beyond the two
public clones): settings.html's full 838 lines (every section's ids, x-data, hx-arms,
and script tags — the section map in §1); the seven route files that own the 38 rows
(settings.ts, mcp/admin.ts, integrations/telegram.ts, integrations/import.ts, export.ts,
dev.ts's telegram-status arm, and the tags/categories/auth rows that bound the family);
the scope registry (delta-collections.ts read whole — the nine scopes' 18 delta + 12 whole
collections, the users/invites/mcp_*/telegram_* exclusion law, and the chrome-cache trio's
contract); the mutation map by grep walks (writeTombstone's 60+ call sites — the
soft-delete arms' same-tx stamps verified at projects/index.ts:93, quicknotes-cores.ts:141,
sadhana/tasks.ts:225; the four hard-delete arms' coverage; every null-out sweep in the
tree compared for stamping); the users table's full column history (0001's birth set +
0022's dash columns + 0012's avatar_path — no updated_at anywhere); the sync doctrine's
recorded stances (SYNC.md §4's purge-residue law, §5's quadrant-marker precedent — the
users-row VALUE pattern this round's prefs cache ride extends); the desktop side's owning
files (internal/sync/chrome.go's trio contract, internal/localapi/chrome.go's verbatim
law, labels.go's "HX chips arm NOT owned" record, the S17 categories arms, the three
restore arms' sites, media_lane.go's file-GET law, ui/settings.go's D-04=A local-first
SetLanguage precedent, the media queue's logo-kind shape); PARITY's current row states for
every named row (the 38 + the neighboring tags/categories/restore/.ics/invites/password/
ai-models/dev-telegram-status rows); and the M19 register's decomposition for the family.
**Nothing was executed against any live system; no live probes were needed — the audit is
a code-and-records walk.** The one behavior recorded from code-reading alone (§3's tags
create swap) is marked as an observation, and the build round's battery will pin it
against the real wire before any parity claim.
