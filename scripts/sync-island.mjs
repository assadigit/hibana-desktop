#!/usr/bin/env node
// ============================================================================
// sync-island.mjs — the island sync ritual (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §3 + §4)
//
// The island is a PINNED SNAPSHOT of the web app's /kanban board surface, synced by
// checksum — never a live subtree (guide §3). This script is its ONLY mutator:
// everything under frontend/dist is generated here, byte-for-byte reproducible, and
// NEVER hand-edited (guide §3.3.4: "Never hand-edit frontend/dist — change the patch
// script, so the patch is itself version-controlled and drift-detectable").
//
// WHAT IT DOES (per run):
//   1. Reads every island file CONTENT-ADDRESSED from the pinned git ref:
//      `git -C <src> show <ref>:public/<path>` — NOT the working tree, so the pin is
//      exact regardless of hibana-source's checkout state (guide §3.3.1).
//   2. Copies the verified manifest VERBATIM (guide §3.1 / UI-UX-REPLICATION-SPEC §7.3):
//      the 19 CSS sheets in board.html's EXACT <link> load order (rtl.css LAST — the
//      load order is a contract, guide §3.1), the font CSS graph (manrope linked by
//      board.html:29; general-sans + vazir @imported by variables.css:38/:45; vazir is
//      also injected at runtime by i18n.js:41 for FA) + every woff2 they reference, and
//      the JS set (devboard, chip-render, board-page, the i18n trio incl. LAZY
//      i18n-fa.js — the embedded asset server must serve the lazy paths, guide §3.1 —
//      vendor/jalaali.min.js, LAZY image-resize.js loaded by devboard.js:307-319).
//   3. Generates index.html from board.html@ref by the RECORDED strip/insert ops
//      (guide §3.2 — the web-chrome strip list; every op below is a named, exact
//      string match that FAILS LOUDLY if the pinned bytes drift).
//   4. Applies the transport-seam patches to the COPIES ONLY (guide §4.1/§4.2 — the
//      11 recorded call sites: 7 fetch + 2 XHR in devboard.js, 3 fetch in
//      board-page.js). hibana-source is never touched.
//   5. Generates the desktop-owned island files: js/desktop-shim.js (guide §4.3),
//      js/desktop-login.js + css/desktop-login.css (guide §5.5 — the login gate),
//      js/desktop-theme.js (v0.1.5 — the S216 dark-mode round: the FIRST blocking
//      head script + the two toggle surfaces), js/desktop-sync.js +
//      css/desktop-sync.css (v0.1.6 — the S217 sync round: the toolbar button +
//      its proof modal), js/desktop-logout.js + css/desktop-logout.css (v0.1.9 —
//      the sign-out round: the toolbar's account zone + the confirm dialog),
//      js/desktop-newproject.js + css/desktop-newproject.css (v0.1.11 — the
//      new-project round: the switcher's New project row + the live cloud-create
//      dialog), and icon.svg.
//   6. Writes web-ref.json (the sealed pin) + island.checksums.json OUTSIDE dist
//      (frontend/island.checksums.json — dist stays purely servable; guide §3.3.2,
//      WINDOWS-PACKAGING-PLAN §7.4: CI re-runs --check to fail on web-island drift).
//
// CLI:
//   node scripts/sync-island.mjs --ref e6661c8 [--src /home/z/hibana-source]
//                                [--out frontend/dist] [--check]
//
//   --ref   must equal PIN_REF below (the sealed pin). To move the island to a new web
//           ref: bump PIN_REF/PIN_PACKAGE_VERSION + re-record any drifted op/patch
//           strings HERE, then re-run (guide §3.3.4). Syncing an unpinned ref is
//           refused by design.
//   --src   the hibana-source clone to read from (read-only; default /home/z/hibana-source).
//   --out   the dist dir (default frontend/dist, resolved against this repo's root).
//   --check recompute checksums over the EXISTING out dir and diff against
//           island.checksums.json. Exit 0 if identical; exit 1 + the differing file
//           list otherwise. NEVER re-copies (guide §3.3.2).
//
// Runtime: Node ≥ 20, stdlib only (node:fs, node:crypto, node:path, node:child_process).
// Deterministic + idempotent: the out dir is wiped and regenerated; running twice
// produces byte-identical output (checksums are content-addressed, sorted, stable).
// ============================================================================

import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

// ---------------------------------------------------------------------------
// The sealed pin (guide §3.3.1: "records the ref into frontend/dist/web-ref.json
// ({ref, packageVersion} — e.g. e6661c8, 0.4.1.35)"). S211 session: the S209 seal.
// ---------------------------------------------------------------------------
// UI-redesign: the pin moved to aee9acf (web v0.4.1.38) — the five-lane board
// redesign (empty states, ellipsis menus, the bottom helper hint, the Project
// Progress summary removed + the S230 completion: the neutral canvas, the lane-only
// horizontal scroll, the full-height flex chain, the hint's legible ink, the dark
// art lift). board.html's devboard.css?v=36 / board-page.js?v=24 /
// i18n-en.js?v=102 / i18n-fa.js?v=96 are the cache-busted surfaces; the seam
// patches + strip/insert anchors below were re-verified against the new bytes.
// S231 (the refinement & polish pass): the pin moved to 6037d8f (web v0.4.1.39) — the
// populated lanes' Add-task row never stretches (grid align-content root cause — was a
// 283px outlined rectangle), the filter toolbar's dashed container retires (clean 32px
// row), 56px lane headers, 14px board titles, one lane-tinted 40px Add-task recipe,
// 120px @ 0.70/0.78 empty-state art. Only devboard.css changed (v37) in the manifest —
// board-page.js and every seam/anchor string are byte-identical to the S230 pin.
// S232 (delete any label): the pin moved to 2157a33 (web v0.4.1.40) — the labels
// dialog's ✕ rides every row now (a used label confirms + DELETE ?force=1 cascades
// the unlink server-side); devboard.js v30 / i18n-en v103 / i18n-fa v97 / board-page
// v25 / sprint-page v22 / project-page v78 / i18n v156 are the cache-busted surfaces.
// The label-DELETE seam patch was RE-RECORDED (the find-string grew the force
// expression), the shim-insert anchor moved to devboard.js?v=30, and — the round's
// desktop-owned addition — the shim now owns window.hibana.confirm (app.js is stripped
// by §3.2, so the island's four S210 confirm call sites — task-editor delete, label
// merge, label delete, archive/clear-done — had NO implementation on the desktop and
// threw silently; the markup rides the island's own components.css .hib-confirm-*
// styles, byte-identical to the web modal).
// S233 (every modal carries a top-right close — the owner's settings-sheet screenshot
// ask): the pin moved to 8fbc8fa (web v0.4.1.41) — the S210 confirm card grows a head
// row with the corner ✕ (close(false), never the confirm), and the board's shot-note
// editor + delete-task confirm join the row-spread ✕ grammar; app.js v221 /
// devboard.js v31 / board-page v26 / components.css v10 are the cache-busted surfaces.
// Two anchors were RE-RECORDED (the app.js strip line v220 → v221; the shim-insert
// anchor devboard.js v30 → v31); the seam patch find-strings are byte-identical (the
// fetch sites did not move). The round's desktop-owned half: the FIVE native dialogs
// (sync / logout / new-project / update / settings — the screenshot's own) grow the
// same top-right ✕ (the bottom button's twin — logout/newproject delegate to the
// cancel button so the busy guards hold), and the shim's confirm port keeps its 1:1
// app.js contract (head row + ✕).
// S237 (Focus Mode): the pin moved to dac869f (web v0.4.1.42) — the board's per-lane
// focus layer: a settings-gated toggle (localStorage hibana-focus-mode, default off,
// live via the hibana:focus-mode event) grows two head buttons per lane (blur-focus +
// enlarge sheet) + the F/[/]/Esc keyboard layer. The NEW js/focus-core.js (the pure
// decision core) JOINS the manifest — board.html @ the pin carries its own
// <script src="/js/focus-core.js?v=2" defer> tag between sync-state.js and
// devboard.js (kept verbatim — nothing strips or anchors it). The cache-busted
// surfaces: board-page.js v27 / devboard.css v38 / i18n-en.js v104 / i18n.js v157
// (its lazy i18n-fa.js?v=98 injector literal) / i18n-fa.js v98 / focus-core.js v1.
// ZERO strip/insert anchors moved (no op anchors on any bumped line — the strip list
// is app.js/boot/nav/…, untouched) and the seam patch find-strings are byte-identical
// (the focus block adds no fetch — the quick-add rides devboard's createTask through
// the existing api() choke point; the exactly-4 hibanaFetch count gate still holds).
// The round's desktop-owned half: the settings panel's Appearance section gains the
// Focus-mode row (writes the SAME key + dispatches hibana:focus-mode — the board
// controller's own listener re-renders live; no Go binding), and probe-focus.mjs
// becomes the 11th probe. NOTE: S236 (sprint-page optimistic mutations) was lost with
// its sandbox (never pushed, never deployed) — the desktop ladder RESERVES its 0.1.33
// slot (this round ships 0.1.34) so the documented ladder stays truthful.
// S238 (the task view modal + the sheet polish — the owner's five-ask round): the pin
// moved to the S238 web commit (web v0.4.1.43) — the board's card click opens the
// READ-ONLY task view (blurred+greyscale backdrop, full definition, Copy/Edit foot;
// the editor stays behind the ⋯ menu's Edit / the view's Edit), the enlarge sheet
// reads the fixed ~800×600 over the SAME blurred+grey backdrop, every sheet row gains
// a one-tap copy button + its cloned ⋯ menus come ALIVE (the data-ok strip), and the
// priority banner + detail pill read font-weight 400. focus-core.js grows escPeel
// (view → sheet → focus). The cache-bumped surfaces: board-page.js v28 /
// focus-core.js v2 (its tag + the ensureLib self-heal literal) / devboard.css v39 /
// polish-batch.css v30 / quicknotes.css v51 / i18n-en.js v105 / i18n.js v158 (its
// lazy i18n-fa.js?v=99 injector literal) / i18n-fa.js v99. ZERO strip/insert anchors
// moved (the strip list is untouched) and the seam patch find-strings are byte-
// identical (the view block reads from the LOADED state — zero new fetch; the
// exactly-4 hibanaFetch count gate still holds). ZERO desktop-owned changes this
// round (no new settings row, no Go binding — the island is a pure re-pin) and
// probe-view.mjs becomes the 12th probe. The version ladder: 0.1.34 → 0.1.35.
// S248 (Phase 9 — the Sprint/Deadline/Dependency feature pack lands on the desktop,
// Hibana-Sprint-Deadline-Implementation-Pack): the pin moved to 7f314e9 (web
// v0.4.1.43, the S247b reconciliation on top of the S247 full-spec acceptance
// sweep — the branch every one of the 969 vitest + 509 e2e verified). The island
// picks up the whole feature surface: devboard.js v36 (the sprint dropdown +
// quick-create + explicit sprint_id; the deadline engine mounts the due control;
// the J1/J2/J3 extension flows; the K-section deps multi-select + the
// addTaskDep/removeTaskDep wrappers riding the SAME api() choke point) /
// board-page.js v33 (the sprint view filter + card sprint row + deadline row +
// bar + thresholds + dep badges on BOTH renderers) / sprint-page.js v27 (the S243
// lifecycle-grouped overview + settings + conflict/finish modals) / due-control.js
// v1 + emoji-picker.js v4 (NEW manifest entries — board.html + sprint.html @ the
// pin carry their tags verbatim) / devboard.css v45 (the feature's styles + the
// S247 WCAG-AA state colors) / claude-dark-theme.css v32 (the S247b dark-theme
// contrast block) / i18n-en v110 + i18n.js v163 + i18n-fa v104 (the feature keys,
// EN+FA parity 1678=1678). ZERO new fetch call sites — the whole feature rode
// the existing api() choke point web-side, so the SEAM_PATCHES find-strings are
// byte-identical and the 7+2/4/0 tripwire counts HELD (the D9 seam gates). The
// strip list is untouched (identical ?v= on every stripped chrome line). The
// desktop-owned Go half of this round: mirror schema v3 (the 0065 mirror —
// internal/store/schema.go) + the payload's additive fields decoded verbatim
// (internal/api/types.go + internal/sync/convert.go). probe-sprintdeadline.mjs
// becomes the 14th probe. The version ladder: 0.1.35 → 0.1.36.
// S250 (the strategies tier): the pin moved to 6dd40c0 (web v0.4.1.44) — the
// Strategy → Sprint → Task hierarchy goes island-live: the sprint page's
// strategies section on top (cards + focus filter + editor + ⋯ popover), the
// together-assignment selects (define dialog + detail Settings), the strategy
// chips (All-sprints rows + the draft panel), devboard.js's strategy wrappers
// (createStrategy/patchStrategy/deleteStrategy riding the SAME api() choke
// point — the seam counts HOLD), and the st.* EN/FA ×29. The drifted anchors
// re-recorded: devboard.js v36 → v37 (board + sprint insert ops). The
// desktop-owned Go half of this round: mirror schema v4 (the 0066 mirror —
// internal/store/schema.go) + the payload's 8th key decoded verbatim
// (internal/api/types.go + internal/sync/convert.go). The version ladder:
// 0.1.37 → 0.1.38.
// S256 (audit remediation Phase 5 — the CSS/asset diet): the pin moved to 6db3ae94
// (web v0.4.1.49) — THE HEAVIEST RE-PIN of the plan: board.html@pin carries ONE
// stylesheet link now (/css/board-bundle.css?v=1 — FE-5's per-page bundle, the
// deterministic concatenation of the exact 19-sheet set in the exact order), so the
// island's CSS manifest collapses 19 files → 1 (the island mirrors board.html's
// head; the rtl-last contract moves INSIDE the bundle — rtl.css is its LAST part,
// asserted by the new verifyDist tail-check). FE-13's twin consolidation touched
// board-page.js (v36→v37), due-control.js (v2→v3) and project-page.js (web-only,
// not in the island); devboard.js + chip-render.js + sprint-page.js are
// byte-untouched, so every strip/seam anchor held. DT-5 closed in the same edit:
// the stale KNOWN-REMAINS items pruned + the v104/v105 comment drift fixed.
// S258 (audit remediation Phase 7 — the UI/UX polish round): the pin moved to
// 2f3aac14 (web v0.4.1.51) — FE-6 the ONE shared focus-trap + focus-restore
// helper (web app.js hibana.focusTrap) lands in the island as the shim's 1:1
// port (app.js is stripped by §3.2 — the established toast/confirm pattern):
// the shim owns focusTrap, wires it into its own confirm (the supersede path
// releases too; close restores to the opener — the body-park retired web-side
// in the same round), and exports it so devboard.js's editor (buildModal's
// modalTrap), board-page.js's task view + enlarge sheet, and sprint-page.js's
// strategy modal all trap on the desktop exactly as on the web (every call
// site guards `if (window.hibana && window.hibana.focusTrap)` — degrade-safe).
// FE-9 the strategy focus-filter explainer strip + FE-17 the sidebar state
// survival + FE-18 the ⋯ menu's Move-to submenu ride sprint-page.js (v28→v31)
// + board-page.js (v34-sha → v38) + the regenerated board-bundle.css (?v=1→v2,
// devboard.css v47 inside). FE-11 scoped: the board's "Clear done" now rides
// ONE bulk POST /api/projects/:id/devtasks/clear-done through B().api() — the
// per-task DELETE fan-out is RETIRED web-side, so board-page.js loses one of
// its four direct fetch sites: SEAM_PATCHES drops site 12 (the fan-out) and
// the seam count goes 7+2/4/0 → 7+2/3/0 (verifyDist re-pinned). The bridge
// needs ZERO Go changes (Request allow-lists any /api/ POST; the call rides
// the api() choke point = the seam). The drifted anchors re-recorded:
// app.js v221→v222 (the strip line — FE-6 bumped the carrier), devboard.js
// v39→v40 (board + sprint insert anchors), the JS manifest notes (i18n trio
// v112/v165/v106 — i18n.js's lazy injector literal now ?v=106). The FE-11
// desktop-outbox verdict (spec §10.3): NO pathFor case — the island call
// rides the live hibanaFetch transport seam, never the offline outbox (zero
// production enqueue sites; .Enqueue( is test-only), documented in the web
// repo's API-AND-SYNC-CONTRACT.md §3.2. The version ladder: 0.1.51 → 0.1.52.
// S260 (the S259 finding's tag-merge micro-fix): the pin moved to ea549418 (web
// v0.4.1.52) — the editor's immediate tag add/remove on an EXISTING task now
// merges into state.tasks[].tags (push the returned id / splice on remove)
// beside the editor draft, so Phase 3's post-save repaint paints the card chip
// in the same beat (pre-fix: chipless until the next reload; the ✕ path left a
// stale chip). The drifted anchors re-recorded: devboard.js v40 → v41 (the
// board + sprint insert anchors + the index.html tag pin; board-page.js +
// sprint-page.js only carry the ?v=41 injector literal in their verbatim
// copies). sw.js v465 is NOT part of the island copy. ZERO seam drift — the
// tag handlers ride the api() choke point, so SEAM_PATCHES is untouched and
// the counts hold at 7+2/3/0; a new verifyDist needle pins the fix (exactly 2
// stTask = findTask merges). The version ladder: 0.1.53 → 0.1.54.
// S265 (the empty group's viewport stability, the owner's board report): the
// pin moved to b930b8c7 (web v0.4.1.53) — the board-shell lanes now PIN the
// per-lane empty-state group (devboard.css §5.1: position absolute at a fixed
// viewport-scaled offset under the lane head, a :has(> .pd-empty) 22rem floor
// on the all-empty lane body) so "No plans yet" + the lane-accent Add task
// never sink below the fold when ONE sibling lane holds many items (the
// centered placement rode the stretched lane height and drifted with the
// item count). The ONLY drifted bytes are CSS: board-bundle.css regenerated at
// ?v=3 (devboard.css v48 inside, part 16 of 19) — every marker gate held, the
// rtl-LAST tail-check held, ZERO seam drift (no JS touched, the counts hold
// at 7+2/3/0). The version ladder rides the autorelease to the next step.
// S276 (the MCP v2 Phase-4 trio re-pin): the pin moved to 47e70cf2 (web
// v0.4.1.63) — the trio carried the v2 Phase-4 keys wholesale (the verb-matrix
// editor + the Activity timeline + the undo sheet families, EN 1904 = FA 1904)
// on the re-bumped carriers i18n-en v118 / i18n v171 (the lazy i18n-fa v112
// injector); every JS seam byte held.
// S278 (the MCP v2 Phase-6 CLOSE ritual): the pin moved to 53315f85 (web
// v0.4.1.65 — the Phase-5 close: the mcp-settings actSeq guard + sw v472 +
// the zip ritual). A KEY-ADDITIVE-ZERO re-pin by the mechanical proof: the
// web commits since 47e70cf2 touched public/js/mcp-settings.js,
// public/settings.html and public/sw.js ONLY — none of them island-pinned
// bytes (RECON §12.3: AI Access lives in the web's unpinned settings page),
// so the sync at the tip must regenerate the island BYTE-IDENTICAL — the
// checksums stay the 58-file S276 set, the carriers stay v118/v171/v112, and
// the formal proof is the ritual itself (the sync round + --check +
// island.checksums.json unchanged in git). The twins move together: PIN_REF/
// PIN_PACKAGE_VERSION here, WEB_REF/WEB_VERSION in desktop.yml (DT-1),
// web-ref.json + the settings sheet's PIN_PACKAGE_VERSION (both generated).
// The round's desktop-owned half: the X-Hibana-Client: desktop header lands
// in internal/api/client.go's do() builder (the §12.2 explicit attribution —
// the UA fallback stays as the belt) + TestXHibanaClientHeader; the
// hard-delete-never-arrives probe pair lands (TestPullAgentHardDeleteLosesRow
// + scripts/probe-harddelete.mjs — REPORT.md's Ali's steps (v2) step 2).
// S17b (the island migration, decision 73's split remainder): the pin DOES NOT
// MOVE (53315f85 stays; ZERO web-owned bytes change) — the round is the
// desktop-owned transport retirement: DESKTOP_SHIM_JS's hibanaFetch becomes a
// REAL same-origin fetch() through the asset chain (the router is the Handler
// fallback — Lane B/C answer /api/* on the same origin; the bridge's Request
// dispatch retires, the toast/confirm/XHR surfaces stay). Only desktop-owned
// files change under dist (js/desktop-shim.js); the checksums roll.
// S19 (the To-do part-1 bundling round): the pin moved to cae1f1f6 (web
// v0.4.1.66 — the S285 OTP password-recovery release) TOGETHER WITH the
// sadhana.html embed. The web bytes that moved under the pin: the i18n trio
// (i18n-en v119 + the 5 auth.recover* keys, i18n v172 with the lazy
// i18n-fa v113 injector literal, i18n-fa v113) + the page <script> tags that
// reference them (board/sprint/sadhana — 2 lines each) + /recover.html + sw.js
// (neither island-pinned). The S267 dict patch (settings.copyCode) drops out
// naturally — the v119 dictionary carries the key verbatim (the idempotent
// branch). The sadhana bundling adds the page's own four files
// (css/sadhana-board.css, js/jalali.js, js/sadhana-data.js, js/sadhana-page.js
// — all carried at the SAME pin, same ?v= grammar) + the S19 strip/insert ops
// below. The twins move together: PIN_REF/PIN_PACKAGE_VERSION here,
// WEB_REF/WEB_VERSION in desktop.yml (DT-1), web-ref.json + the settings
// sheet's PIN_PACKAGE_VERSION (both generated), the release notes carry BOTH.
// S287/M3 (the warts round re-pin, offline-1to1 Phase 0): the pin moved to
// b6e32f80 (web v0.4.1.68 — the M3 warts round: `let undoTimer` declared in
// sadhana-page.js, the vault-boot preload's no-op catch tap in notes.html,
// the 'folder' icon case in src/lib/html.ts — server-side render only, no
// island bytes). The island byte changes: js/sadhana-page.js (the undoTimer
// declaration), notes.html (the catch tap), sadhana.html (the sadhana-page
// v16 ref — the kept marks re-recorded per decision 123's drift ritual).
// The desktop-owned half riding the same round: the G10 stale-comment
// correction in this generator's newproject comments (the create has been
// Lane B's own since S17 — the write core + the outbox's project.create
// entity own the offline path), the G17 PARITY rows (the two 0076 recovery
// endpoints + the recover.html note), and the RECON wart retirements.
// S288/M8 (the belt re-pin, the gate round's forced web half): the pin
// moved to 102b6c66 (web v0.4.1.69 — the third side of the SQLite belt:
// busy_timeout on the Node adapter's own connection, src/db only). A
// SRC-ONLY round: ZERO island bytes change — every checksum below stays
// byte-identical; only the sealed pin moves (the CI lanes boot the source
// AT THE PIN, which is why the pin must move for the belt to reach the
// localnode boots of the probe lanes). The root cause it closes: the
// S10 probe lane's stageDeadSession flake (2-for-2 at the M8 gate's pushed
// heads — the revived server's boot-login INSERT bouncing off the probe's
// DELETE on the unbelted adapter connection, the CLI's boot catch SIGKILL,
// the gateway's offline 503s). RECON §39.6/§39.7 carry the record.
// S289 (the go-to.js rAF-race fix's re-pin, the M9 chrome round's recorded web
// twin — RECON §41): the pin moved to 95c20fbb (web v0.4.1.70 — public/js/go-to.js
// captures the hint-pill element in the closure so the rAF callback can never fire
// on a nulled hintPill; the fix adopted the desktop seam's EXACT recorded shape,
// so the seam rule below DELETED and the island's go-to.js is now WEB-IDENTICAL —
// the desktop-owned byte delta closes). THE ISLAND BYTE ACCOUNTING (unlike the
// S288 src-only belt re-pin): js/go-to.js itself is ZERO-delta (the web's fixed
// bytes are byte-identical to what the seam produced — its checksum does NOT
// move); the bytes that move are the nine island pages' go-to <script> tags
// (?v=3 → ?v=4, the web's cache-bust riding the pin) + the sealed-pin metadata
// (web-ref.json + desktop-settings.js's version line). Everything else stays
// byte-identical. The seam close + the race's record: RECON §40.5 + §41.
// S290 (the command palette's Alt guard's re-pin, the M10 certification
// round's CI-red web half — RECON §42): the pin moved to dae2fc6 (web v0.4.1.71 —
// command-palette.js:742 gains !e.altKey: the palette's Ctrl+K arm no longer fires
// on Alt-held combos; the S28 settings probe's conflict arm caught the interception
// through the restored chrome). The island byte-delta: js/command-palette.js (the
// one-token guard, copied verbatim from the now-fixed web) + the nine island pages'
// palette <script> tags (?v=19 → ?v=20) + the sealed-pin metadata. Everything else
// byte-identical. NO seam involved (the palette rides verbatim; the guard is the
// web's own fix, the shared-feature law's second closed cycle).
// M12 (the Tier-3 clients round's S05-class stamping re-pin — the shared-feature
// law's third closed cycle, RECON §44): the pin moved to ec1df37d (web v0.4.1.72 —
// the clients family's stamping half, the schema change under Ali's written
// approval: migration 0007 [tasks+payments updated_at, additive + nullable, the
// 0061 COALESCE backfills, the rule-9 indexes — the ORIGINAL 0007 gap filled
// deliberately, re-uniting the family with its 0006 birth migration in the
// file-order walk] + module.ts's S05 seams [every visible mutation stamps; the
// two hard-DELETEs write their tombstones same-tx, pre-read-gated, the {ok:true}
// contract kept] + the sixth sync scope 'clients' appended LAST [two delta
// collections with explicit allow-lists; every pre-M12 desktop's explicit
// five-scope pulls + cursors stay valid verbatim]). A SRC-ONLY round — the
// S288 belt class: ZERO public JS/CSS/HTML bytes changed, so every one of the
// 100 island product files stays byte-identical; the island byte-delta is the
// sealed-pin metadata ALONE (web-ref.json + desktop-settings.js's version
// line). The pin moves so the CI lanes boot the source AT THE PIN (the belt's
// own reason). THE DESKTOP CONSUMES NOTHING YET: the mirror v9 + the
// pull-scope extension is the next session (decision 138's ladder, RECON
// §39.2); the engine's forward-compat re-verified this round
// (delta_tombstones.go's default arm ignores the new task/payment entities —
// the backlog_doc test pin's class; the five SyncScopes never request
// 'clients'; dao_delta's unknown-keys law).
// M16 (the reports/hurdles family's stamping half, 2026-12-13): the pin
// moved to 3a99f7dd (web v0.4.1.73) — migration 0077 (hurdles updated_at,
// additive + nullable, the COALESCE(solved_at, created_at) backfill, the
// rule-9 index) + the S05 seams at every hurdle mutation site (the create/
// reorder/both PATCH arms stamp the row; the DELETE gains the tombstone
// seam; the MCP twins + journal's undo-RESTORE stamp too) + the seventh
// sync scope 'reports' appended LAST [two DELTA collections — hurdles +
// backlog_docs, the latter born stamped in 0033; every pre-M16 desktop's
// explicit six-scope pulls + cursors stay valid verbatim]. Another SRC-ONLY
// round — the S288 belt class: ZERO public JS/CSS/HTML bytes changed, so
// every island product file stays byte-identical; the island byte-delta is
// the sealed-pin metadata ALONE. The pin moves so the CI lanes boot the
// source AT THE PIN (the genuinely-changed wire generation: the reports
// scope + the hurdle tombstone kind). The desktop consumes the contract in
// THAT round's mirror half (the v10 mirror + the 'reports' pull scope, the
// M13 shape); the pre-M16 engine's forward-compat was proven live on both
// workers (the six-scope pull verbatim — append-last).
// M17 (the canvas/whiteboard family's round, 2026-12-14): the pin moved to
// 9a99e187 (web v0.4.1.74) — the family's CODE-ONLY stamping round (RECON
// §49's evaluation verdict: canvas_elements is BORN STAMPED — 0005's own
// updated_at NOT NULL is the LWW protocol's key, the promote arm stamps,
// the pages' soft-delete always sends a fresh stamp; NO migration, NO DDL,
// NO approval ritual): the eighth sync scope 'canvas' appended LAST [ONE
// delta collection over canvas_elements — the 19-field allow-list, DIRECT
// user_id scoping, both boards riding the one table; every pre-M17 desktop's
// explicit seven-scope pulls + cursors stay valid verbatim] + the 7-day
// sweep's S04-class tombstone seam [tombstones.ts's 'canvas_element' entity
// + sweepDeletedElements: pre-read-gated, same-tx, deletedAt = the row's
// own updated_at]. Another SRC-ONLY round — the S288 belt class: ZERO
// public JS/CSS/HTML bytes changed, the island byte-delta is the sealed-pin
// metadata ALONE. The pin moves so the CI lanes boot the source AT THE PIN
// (the genuinely-changed wire generation: the canvas scope + the
// canvas_element tombstone kind). The desktop consumes the contract in THIS
// round's mirror half (the v11 mirror + the 'canvas' pull scope + the LWW
// document-table conflict model, the M13 shape with the keep-local-until-
// drain seam).
// M21→M22 (the mirror-v12 round's re-pin, 2026-12-15): the pin moved to
// 9b12b7e0 (web v0.4.1.75 — the project-detail family's stamping half, the
// named revisit of decision 66's fold under the owner's written approval
// D-158: migration 0078 [links + screenshots updated_at — additive +
// nullable, the direct created_at copy backfills, the rule-9 indexes] + the
// S05 seams at every mutation site [links create/PATCH; screenshots upload +
// the caption/resolved/task-pin PATCH arms + the bytes self-heal through its
// own fn-shape-bar helper] + the ONE links-delete tombstone seam [the
// hurdles pattern, same-tx] + the NINTH sync scope 'detail' appended LAST
// [three delta collections — links + screenshots + project_history_log,
// history's watermark = created_at; every pre-M21 desktop's explicit
// eight-scope pulls + cursors stay valid verbatim] + THE DUAL-SERVE
// FINDING [the kanban whole set's screenshots allow-list gained the
// additive updated_at key so the whole refresh and the detail delta agree
// on the row's LWW key]). Another SRC-ONLY round — the S288 belt class:
// ZERO public JS/CSS/HTML bytes changed, so every island product file
// stays byte-identical; the island byte-delta is the sealed-pin metadata
// ALONE (web-ref.json + desktop-settings.js's version line). The pin
// moves so the CI lanes boot the source AT THE PIN (the genuinely-changed
// wire generation: the detail scope + the link tombstone kind + the
// whole-set stamp key). The desktop consumes the contract in THIS round's
// mirror half (the v12 mirror + the 'detail' pull scope + the Lane B
// detail arm + project.html through the pipeline — the M13/M16 shape).
// M22→M24 (the create-dedupe round's consumption re-pin, 2026-12-15): the
// pin moved to 77dc7084 (web v0.4.1.77 — the owner's four-part order, part
// A's desktop consumption + part B riding the same re-pin per the owner's
// call at the M24 open: v0.4.1.76 [the M23 web half] put the S05 §8.2.2
// idempotent-create contract on the wire for the detail family's three
// creates — hurdles' carried id [one op → one row → one id, D-162; the
// replay answers 200 {ok,id,ids,duplicate:true}, never a second row, never
// a 500 on the PK] + the backlog-doc create's optional uuid id + the links
// create's guard [D-161 — 'mine' → 200 {ok,id,duplicate:true}, 'foreign' →
// 409 id_conflict, the stuck-badge close]; v0.4.1.77 [part B] fixed the
// detail fragment's canvasPromos block — the htmlx SafeHtml OBJECT
// interpolated into a plain template literal rendered '[object Object]';
// the block now renders the REAL backlinks rows, so the served
// GET /api/projects/:id fragment bytes CHANGE for projects with promoted
// canvas notes). Another SRC-ONLY round — the S288 belt class: ZERO public
// JS/CSS/HTML bytes changed across 9b12b7e0→77dc7084, so every island
// product file stays byte-identical; the island byte-delta is the
// sealed-pin metadata ALONE (web-ref.json + desktop-settings.js's version
// line). The pin moves so the CI lanes boot the source AT THE PIN (the
// genuinely-changed wire generation: the three creates' 200-duplicate/409
// arms + the fixed fragment bytes). The desktop consumes the contract in
// THIS round: the backlog-doc payload id [the one seam] + the localapi
// guard arms for byte-parity + the canvasPromosBlock Go mirror + the
// differential/prove arms (the M13/M16/M22 shape).
// M25b (the D-06 settings family, the owner's four-part order part C's first
// build slice): the pin moved to 7f6e8fe3 (web v0.4.1.78) — the two AP-32
// trash-sweep stamps (settings.ts:291/:316, the S05 seam class: the purge +
// empty arms' quick_notes null-out sweeps gain updated_at = ?, so a swept
// note's attach dies in every desktop's mirror through the strict-since
// delta re-serve). Another SRC-ONLY round — the S288 belt class: ZERO
// public JS/CSS/HTML bytes changed across 77dc7084→7f6e8fe3 (the diff is
// src/routes/settings.ts + src/tests + package.json's version line), so
// every island product file stays byte-identical; the island byte-delta is
// the sealed-pin metadata ALONE (web-ref.json + desktop-settings.js's
// version line). The pin moves so the CI lanes boot the source AT THE PIN
// (the genuinely-changed wire generation: the trash purge/empty arms now
// STAMP the swept notes' updated_at). The desktop consumes the round in
// THIS session: the 4th chrome entry + the composing trash arm with the
// age-out view filter + the queued PATCH/purge/empty/avatar arms + the
// M25b differential battery + the F-7 lane line (the M13/M16/M22 shape).
// M31/S3 (the M28 polish round's third build slice — THE DESKTOP HOME
// ROUND): the pin moved to 49e8a366 (web v0.4.1.80 — the round's first two
// build slices consumed together: S1/M29's lane fold + the head "+" + the
// syncing badge's exchange glyph + S2/M30's DELETE-button sweep [the .small
// exclusions on the confirm OK + the smFoot pair + the settings pair; the
// base.css :not([data-hib-confirm="ok"]) belt on the square-shape + hit-ring
// rules; the devboard.css .db-modal-foot auto-width pin] + the activity-log
// de-chip [dashboard.ts's activityItemHtml drops STATUS_BADGE — the quiet
// log line; the Go twin rides the same desktop round]). The island
// byte-delta across 7f6e8fe3->49e8a366: the changed carriers' families —
// base.css v15 + layout.css v68 + devboard.css v50 + board-bundle.css v6
// (the regenerated bundle carries the fold shape + the folded 2.6rem rail +
// the [data-any-folded] flex switch + the db-col-add ghost + the DELETE
// belt + the .db-modal-foot pin + the activity row's shed gap) +
// projects-bundle.css v6 + app.js v223 (the confirm OK's .small class) +
// board-page.js v40 (the fold grammar + the head "+") + chip-render.js v15
// (the exchange glyph) + devboard.js v42 (the smFoot .small) +
// sprint-page.js v32 (the ride-along) + the i18n trio (i18n-en v120 with
// the db.addTaskHead/db.foldLane keys + i18n v173 + the lazy i18n-fa v114
// injector literal) + sw.js's hibana-v477 SW ladder (not island-carried) +
// every island page's re-bumped <script>/<link> tags. The drift-gate
// asserts + the manifest comments re-pointed in the same edit; the
// desktop.yml DT-1 twins (WEB_REF + WEB_VERSION + SYNC_REF) move together
// with the pin (the S19 law: the island pin rides SYNC_REF's generation).
// M35/S2 (the quick-notes' edit + recolor round's desktop consumption — the M33
// ritual's second build slice, ATOMIC with the Go twin per D-170): the pin moved
// to 47706ad (web v0.4.1.81 — the S1/M34 release ref, published
// 2026-12-19T16:25:54Z; main's 60d5bd4+72685e19 on top are e2e/docs only — the
// src/+public/ diff vs the pin verified EMPTY). The round's web half: the compact
// card's hover acts cluster gains the PENCIL (the modal editor's own trigger — a
// short note has no reader hop; lists have no other edit path on this face) + the
// four-dot recolor picker in the DELEGATED fetch shape (data-note-color +
// data-note-id -> app.js's one handler: fetch PATCH {color} -> the
// notesWidgetUrl() re-GET, the two-faces law) + the data-raw carrier (notes: the
// raw markdown; lists: the optional H1 title + the `- [x]` item lines — the
// reader's copy grammar; one carrier serves the reader's Copy-the-markdown AND the
// modal's content field) + the 0040 flag close (the detach + the attach-picker +
// the picker cancel + the move-pop's picker trigger all render face-aware URLs —
// PARITY row 13's declined arms, closed; the unflagged renders byte-identical) +
// the detach's null-string preprocess (the htmx form bridge's 'null' literal
// bridged at the schema level). The island byte-delta across 49e8a366->47706ad:
// app.js v223->v224 (25 pages) + quicknotes.css v51->v52 (22 pages — the dot
// shapes + the one-line cluster's retired coarse bump) + board-bundle.css +
// projects-bundle.css (the regenerated bundles carrying the v52 quicknotes part;
// their own ?v=6 tags UNMOVED — the web round's own cache-bust state, consumed
// as-is, content-addressed here) + every island page's re-bumped
// app.js/quicknotes.css tags + sw.js's hibana-v479 ladder (not island-carried).
// The file count stays 126 (the web round adds no file). The desktop's Go twin
// rides the SAME commit (the D-170 lane law): quicknotes_widget_render.go's
// qnDashNoteCard + notebookDashHTML adopt the new compact markup VERBATIM (the
// pencil + the dots + the data-raw carrier + the face-aware URLs) +
// quicknotes_write.go's parseQnPatch gains the null-string bridge (the web's
// preprocess twin) + the face-aware attach fragments (quicknotes_render.go +
// quicknotes.go). The desktop.yml DT-1 twins (WEB_REF + WEB_VERSION + SYNC_REF)
// move together with the pin (the S19 law: the island pin rides SYNC_REF's
// generation).
// M40/S2 (the identity caching + page-width round's desktop consumption — the
// owner's "Release it" order, ATOMIC with the Go twins per D-170): the pin
// moved to 1290937b (web v0.4.1.83 — the S1/M40 feature release ref, published
// 2026-12-21T20:21:44Z; main's acc60be5 on top is the worklog records tail —
// docs-only, zero src/+public/ bytes vs the pin). The round's web half
// (D-191/D-192/D-193): THE IDENTITY CACHING LAW — the version = the stored
// path's BASENAME (guard [A-Za-z0-9._-]+ else no param; the upload grammar
// logo-/avatar-/banner-<ms>-<uuid8><ext> writes a unique path per generation,
// so the version changes exactly when the bytes change) in ONE home
// lib/http.ts (identityVersion / identityFileUrl / identityCacheControl) +
// the three byte routes' two-way Cache-Control (?v matching the row's current
// basename → private, max-age=31536000, immutable; absent/mismatch → the 1h
// law — never public-cacheable, the P1-a-2/S69 law) + every identity img site
// version-stamped (the logo detail-helpers.ts:707 + the banner
// projects/helpers.ts:718 + the avatar hib-init.js:471 + settings-page.js
// 614/627 — the Date.now() cache-busters RETIRED) + THE PROJECT-PAGE
// RESPONSIVE WIDTH (D-191, the owner's 27-inch order): project.html's main
// goes shell-flush + the pd-shell marker (misc.css v25's M40/S1 exemption
// lifts the html[data-page-width="standard"] 1366px cap — the build's own e2e
// find; the page KEEPS its clamp gutters). The island byte-delta across
// 6741cc05->1290937b: js/settings-page.js v21->v22 (the versioned avatar
// grammar) + css/board-bundle.css (the regenerated bundle carries misc.css
// v25's pd-shell exemption inside) + project.html (the flush main + the M40
// comment block) + settings.html (the kept settings-page.js ?v=22 tag) +
// desktop-nav.js's own avatar site (the Date.now() retire — the desktop-owned
// grammar, the hib-init twin's semantics). The strip/kept/banned anchors
// re-recorded in the same edit: hib-init.js v13->v14 (the 14 island strip
// lines) + misc.css v24->v25 (the 11 strip lines + the 2 banned arrays) +
// settings-page.js v21->v22 (the kept mark + the order assert) + the project
// main anchor (the shell-flush pd-shell bytes). sw.js's hibana-v481 ladder is
// NOT island-carried. The file count stays 126 (the web round adds no island
// file). The desktop's Go twins + the wire arms ride the SAME commit (the
// D-170 lane law). The desktop.yml DT-1 twins (WEB_REF + WEB_VERSION +
// SYNC_REF) move together with the pin (the S19 law).
// M40/S2b (the re-pin re-target, riding the S1b audit-drift hotfix): the pin
// moved 1290937b -> 14ebf03b (web v0.4.1.83 -> v0.4.1.84) — the advisory-DB
// flip answer (GHSA-wp8c-jm64-5g84: the desktop security lane's npm audit
// found the SAME package.json red four hours after the web CI passed it;
// the house's own overrides pattern: parse5 ^8.1.1 — the fixed line; the
// vulnerable path executes nowhere in the shipped artifacts). The web
// delta vs 1290937b is package.json + bun.lock + docs ONLY — the
// public/+src/ delta verified EMPTY — so the island byte-delta is the
// pin's own interpolations alone (web-ref.json + desktop-settings.js's
// PIN_PACKAGE_VERSION); every other island file byte-identical; the file
// count stays 126.
// S08b (the owner's first test pass, 2026-12-27 — the row-chips round's desktop
// consumption, ATOMIC with the Go twins per the D-170 lane law): the pin moved
// to 8f31cb88 (web v0.4.1.96 — the S08b feature ref; main's 1f48c275 on top is
// the records tail — docs-only, zero src/+public/ bytes vs the pin). The round's
// web half is CSS-ONLY: the carousel's .stat-proj-row gains the very-low-opacity
// hairline chip (color-mix(in srgb, var(--line) 45%, transparent) — the .ov-item
// separators' own ink) + the tap-law-floor rhythm (2.75rem→2.5rem) + the kanban
// beat 0.15rem→0.25rem — carried here by board-bundle.css (the regenerated
// bundle: dashboard.css v54→v55 rides inside) + the ?v=12→v13 bundle links
// (board-bundle on board/sprint + projects-bundle on projects/project) + the
// 25 pages' dashboard.css?v=56 anchors. NO new island file — the count stays
// 129. The desktop's OWN half of the round (the badge-alignment fix the web
// never owed): sadhana_render.go's iconBody switch gains the TWELVE missing
// web cases (the worst: 'bug' — the dashboard carousel's bug bubble rendered a
// lone "1" hanging off-center because the EMPTY svg still ate its 0.9em of
// flex space; 'folder'/'search'/'star' rode the same class) + the default
// branch mirrors html.ts's own circle fallback — pinned by the new
// iconbody_s08b_test.go (byte-exact 'bug' + the every-called-name-renders sweep
// + the default law). The desktop.yml DT-1 twins (WEB_REF + WEB_VERSION +
// SYNC_REF) move together with the pin (the S19 law).
// WEB-13 (the owner's unified round re-pin): the pin moves 00729f56 → c9fdcc14
// (web v0.4.1.102 — the thirteen-item unified round). The round's island
// delta: THE FONT CULL (the five legacy Latin faces + the pack's 'Handwriting'
// [pen-script] + the Persian 'Digi Ein-Ghaf' leave every menu; the @font-face
// registry shrinks to 8 Latin + 5 Persian; THIRTEEN files retire from
// /fonts/ — 8 woff2 + 5 OFL — so the island shrinks 154 → 141 files; the
// dropdowns + the canvas menu render FLAT, no optgroups); THE SIZE LADDER
// RE-SCALE (sticky_font_size m|l|xl|xxl — 's' retired; the whiteboard radios
// re-map ns-m/l/xl/xxl; the account ladder gains xl 1.38em + xxl 1.6em); THE
// PAPER'S OWN SIZE (users.sp_font_size + #notebook[data-nb-paper-size] —
// scratchpaper.css scales the whole geometric system by one --sp-fs-scale
// factor; SP_TOKENS.fsScale); THE BOUNDED PAPER (overflow hidden + the
// beforeinput area gate + the paste/drop trim + the quiet full hint — the
// engine's trailing-space nbsp law mirrored in the probe); THE COMPOSER KEEPS
// THE APP FACE (.note-compose-text leaves the composed stack); THE PAPER'S
// BORDER 1px + --sp-line + the side air 2rem on --sp-side-air; THE DASHBOARD
// ROUND (the dashboard sticky cards join the drag-reorder grammar + the
// Settings DASHBOARD TAB [the four flow sections — the forced
// todo-before-projects splice retires with the 0022 stale-default guard —
// + the header/vault/checkin chrome rows + the notebook's three children
// with their own nested drag order, users.nb_order; dash_show_header gates
// the h1 again]); THE P&T TASKS BREATHING. The island delta in anchors:
// quicknotes v66→v67, scratchpaper v13→v14, dashboard v55→v56, layout
// v71→v72, app v239→v240, canvas v36→v37, notebook-settings v6→v7,
// scratchpaper.js v11→v12, settings-page v26→v27, i18n-en v138→v139 +
// i18n-fa v129→v130, the regenerated board-bundle.css + projects-bundle.css,
// + the sw.js hibana-v506 ladder (not island-carried). The desktop's Go
// twins ride M3 of the unified round (the settings carriage + the PATCH
// walls + the modal twin + the notes reorder route + the dashboard render's
// order/visibility + the m11 differential arms). The desktop.yml DT-1 twins
// (WEB_REF + WEB_VERSION + SYNC_REF) move together with the pin (the S19
// law).
// WEB-14 (the typing-sounds round's desktop twin): the pin moves cd8bfb00 →
// 6200fa63 (web v0.4.1.102 → v0.4.1.103 — the mechanical-keyboard round,
// the web half live-verified 20/20 on both workers). A PURE CLIENT round:
// zero schema, zero server-pref, zero API bytes — the island delta is the
// app.js lazy loader (v240 → v242 — the ONLY anchor moves; window.
// hibanaTypingSoundEnsure at the file's very END, clear of every seam — all
// SEVEN app.js seam find-strings re-verified byte-identical @ the new pin)
// + the six settings.typingSound* keys in BOTH dictionaries (i18n-en v139 →
// v140 + i18n-fa v130 → v131 + i18n.js v191 → v192 with its lazy
// i18n-fa.js?v=131 injector literal) + the settings-page.js wiring (v27 →
// v28) + the NEW js/typing-sound.js + the FOUR Scribo MP3s under /audio/
// (SHA-256-pinned, byte-identical to the web's). The island's carriage
// decision (the desktop twin of D-W14-4's "ships dark"): typing-sound.js +
// the four MP3s RIDE the island (the i18n-fa.js/emoji-data.js lazy
// doctrine — the runtime-injected module's path must resolve on the
// embedded asset server or the loader 404s and the sound silently dies)
// but NOTHING fetches them until the pref is on: no <script> tag on any
// page, the loader injects at runtime only, ZERO bytes for a device that
// never opts in — and the /audio/* family gets the web's own 1d+SWR cache
// stamp through the font-lane belt (ui/fontcache.go — the burst class the
// heartattack diagnosed; the MP3 pool re-fetches on every page load once
// the pref is on). The desktop-owned half of the round: the settings
// panel's Appearance section grows the TWIN row (the S237 focus-row
// precedent — Off / In notes only / Everywhere I type as a three-state
// segment + the Play-a-sample ghost button, riding the PIN'S OWN
// settings.typingSound* dictionary keys — the S267 invite-row law) writing
// the SAME localStorage key 'hibana-typing-sound' the web settings page
// writes, calling app.js's own hibanaTypingSoundEnsure on a turn-on (no
// reload). The web's own settings.html row + wiring ride the pin VERBATIM
// (the island page needs zero ops). The desktop.yml DT-1 twins (WEB_REF +
// WEB_VERSION + SYNC_REF) move together with the pin (the S19 law).
const PIN_REF = '6200fa63'
const PIN_PACKAGE_VERSION = '0.4.1.103'

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

// ---------------------------------------------------------------------------
// The verified copy manifest (guide §3.1 table / UI-UX-REPLICATION-SPEC §7.3).
// All paths are relative to hibana-source's public/.
// ---------------------------------------------------------------------------

// The 19 CSS sheets in board.html's EXACT <link> load order (board.html:10-28 at the
// pin). Load order is a contract: rtl.css LAST so the RTL overrides win (guide §3.1,
// rtl.css:6). The ?v= cache-bust query strings live in index.html (kept verbatim); the
// asset server ignores them.
const CSS_SHEETS = [
  // S256 (FE-5): the island's CSS manifest is the ONE per-page bundle — the exact
  // concatenation of board.html's previous 19-sheet <link> set, in the exact
  // order, GENERATED + committed on the web side (scripts/build.mjs; freshness
  // gated by the web's check-css-bundles.mjs). The LOAD ORDER contract (guide
  // §3.1) is unchanged in meaning: rtl.css is still LAST — now as the bundle's
  // last PART (verifyDist asserts the bundle's tail IS rtl.css's content).
  // S258: regenerated at ?v=2 — devboard.css v47 inside carries FE-9's
  // .sp-filter-strip + FE-18's .db-move-submenu additions.
  // S265: regenerated at ?v=3 — devboard.css v48 inside carries §5.1's
  // empty-group viewport pin (the owner's board report fix).
  'css/board-bundle.css',   // ?v=3 — contains variables→base→layout→dashboard→dashboard-todo→components→canvas→quicknotes→to-do-list→polish-ui→calendar→notifications→polish-batch→project-header→devboard(v48)→misc→themes→claude-dark-theme(v32)→rtl LAST
]

// Font CSS + every woff2 those files reference, so @font-face URLs resolve inside the
// embedded asset server (guide §3.1 Fonts row: board.html:7-9 preloads GeneralSans
// 400/500/600; variables.css @imports general-sans + vazir; manrope/font-face.css is
// <link>ed by board.html:29; vazir/font-face.css is ALSO injected at runtime by
// i18n.js:36-43 when the UI language is fa — so it must ship even for EN-first runs).
const FONT_CSS = [
  'vendor/manrope/font-face.css',      // board.html:29 — Manrope 400/500/600/700
  'vendor/general-sans/font-face.css', // variables.css:45 — General Sans 400/500/600
  'vendor/vazir/font-face.css',        // variables.css:38 + i18n.js:41 — Vazir ×6 weights
  // M17b (the canvas/whiteboard page embeds): BOTH boards' own handwriting font —
  // canvas.html:30 + whiteboard.html:30 link its sheet, and the boards' default
  // font pick (the toolbar's bebas option + canvas.js/whiteboard.js's bebas
  // default) renders every text element through it. Without the ship the two
  // pages' text arms silently fall back to the classic font — a visual 1:1
  // break the drift gate (every local href resolves under dist) would never
  // catch as a 404 (the CSS link loads but its woff2s miss).
  'vendor/bebas-note/font-face.css',   // canvas.html:30 — Bebas Notes 300/400/700 (the boards' own)
]
const FONT_FILES = [
  'vendor/manrope/Manrope-400.woff2',
  'vendor/manrope/Manrope-500.woff2',
  'vendor/manrope/Manrope-600.woff2',
  'vendor/manrope/Manrope-700.woff2',
  'vendor/general-sans/GeneralSans-400.woff2',
  'vendor/general-sans/GeneralSans-500.woff2',
  'vendor/general-sans/GeneralSans-600.woff2',
  'vendor/vazir/Vazir-Regular.woff2',
  'vendor/vazir/Vazir-Bold.woff2',
  'vendor/vazir/Vazir-Thin.woff2',
  'vendor/vazir/Vazir-Light.woff2',
  'vendor/vazir/Vazir-Medium.woff2',
  'vendor/vazir/Vazir-Black.woff2',
  // M17b: the Bebas Notes trio the boards' font-face.css references (the
  // GeneralSans preloads both pages carry at lines 6-8 are already shipped
  // above — the same three woff2).
  'vendor/bebas-note/BebasNotes-Regular.woff2',
  'vendor/bebas-note/BebasNotes-Light.woff2',
  'vendor/bebas-note/BebasNotes-Bold.woff2',
]

// The JS set (guide §3.1). devboard.js/board-page.js get the §4 seam patches; the rest
// are verbatim. i18n-fa.js + image-resize.js are LAZY (i18n.js:49-60 injects
// /js/i18n-fa.js?v=95 on FA; devboard.js:307-319 injects /js/image-resize.js?v=1 on
// first editor open) — the embedded asset server serves those exact paths.
const JS_FILES = [
  'js/sync-state.js',      // v2 (v0.4.1.37) — the per-card sync tracker (hibana-sync-status-spec §14: ONE source; devboard.js's task mutations report in, the badges + the Sync button count derive from it)
  'js/devboard.js',        // v41 (S260 re-pin @ ea549418) — the data + editor modal; PATCHED (§4.2: 1 choke point + 5 labels + 2 XHR) — the sync-badge round wraps the task mutations with tracked(); the S242-S247 feature stack rides the SAME api() choke point (the sprint dropdown/quick-create, the deadline engine + due-control mount, the extension flows, the deps multi-select + write wrappers — ZERO new fetch sites, the 7+2 counts HELD through the whole feature); S258 (FE-6): buildModal wires the shared focus-trap (modalTrap — the shim's focusTrap port), openEditor takes restoreEl, closeModal releases + restores to the opener; S260: the editor's immediate tag add/remove on an EXISTING task merges into state.tasks (the stTask = findTask twins — the S259 finding's fix, rides the SAME choke point)
  'js/chip-render.js',     // v13 (v0.4.1.37) — the markdown-lite title renderer (byte-parity target, UI-UX §3.3) + syncBadgeHtml/syncBadgeDetailHtml (the badge component, §4-§6)
  'js/board-page.js',      // v38 (S258 re-pin @ 2f3aac14) — the /kanban page; PATCHED (§4.2: 3 direct fetches — FE-11 retired the clear-done DELETE fan-out: "Clear done" rides ONE bulk POST …/devtasks/clear-done through B().api(), so the seam count goes 4→3) — renders the badge as the meta row's LAST child + the UI-redesign empty states / ellipsis menus / helper hint + the S230 completion + the S237 focus block + the S238 view + the S242-S246 feature renders (the sprint view filter + card sprint row, the deadline row + bar + thresholds, the dep badges — still ZERO new fetch: everything folds from the loaded payload); S258: FE-6 the task-view + enlarge-sheet traps (taskViewTrap/sheetTrap — the shim's focusTrap), FE-18 the ⋯ menu's Move-to submenu (the keyboard lane change, renderColumn re-arms the menus on repaint)
  'js/focus-core.js',      // v2 (v0.4.1.43, S237 NEW + S238 escPeel) — the focus + view decision core. board.html @ the pin carries its own <script> tag between sync-state.js and devboard.js (kept verbatim); board-page.js's ensureLib self-heals it at the same ?v=2.
  'js/due-control.js',     // v1 (S248 re-pin @ 7f314e9, S244 NEW) — the shared Gregorian/Jalali date control (window.HibanaDueControl.create: the segmented calendar selector, the six §11.3 presets, the Add time toggle, ISO-8601 UTC value). NEW to the island manifest this round — board.html + sprint.html @ the pin carry its own <script> tag (kept verbatim). ZERO fetch: pure UI, mounted by devboard.js's modal + the sprint panels.
  'js/emoji-picker.js',    // v4 (S248 re-pin @ 7f314e9, S243 NEW) — the sprint emoji picker (the §4.2 identity token). NEW to the island manifest this round — board.html + sprint.html @ the pin carry its own <script> tag (kept verbatim). ZERO fetch.
  'js/sprint-page.js',     // v32 (the M29/S1 re-pin @ 49e8a366) — the /sprint.html page; the S235 embed + the S243 sprint management surface (the lifecycle-grouped overview, the settings panel, the conflict/finish modals — all through window.HibanaBoard, ZERO direct fetch). NO seam patches needed: sprint-page.js uses window.HibanaBoard (devboard.js) for ALL data access — ZERO direct fetch() calls (verified: grep "fetch(" public/js/sprint-page.js returns nothing). S258: FE-9 the strategy focus-filter explainer strip (renderFilterStrip + the #sp-filter-strip Clear), FE-17 the sidebar fold/draft/focus survival across re-renders, FE-6 the strategy modal's trap
  // S19 (the To-do part-1 embed — spec §15A row S19): the sadhana page's own
  // files. sadhana-page.js speaks NATIVE fetch() everywhere (its api() helper
  // + 9 direct sites — a native Response contract: r.ok/r.json()/r.status),
  // so unlike devboard.js/board-page.js it needs ZERO seam patches: since S17b
  // a same-origin fetch('/api/…') from an island page reaches the ROUTER (Lane
  // B consult → the mirror; Lane C → the server) on the same origin — the
  // native contract IS the transport. The verifyDist gate below pins the
  // count (10 native sites) as the tripwire.
  'js/jalali.js',          // v2 — the Jalali date helpers sadhana-page.js's date pill + the FA rendering use (sadhana-data.js's g2j — a thin require-free twin of vendor/jalaali.min.js)
  'js/sadhana-data.js',    // v1 — the page's constants (QUADS/TAGS/FUZZY text + the FA labels + g2j) — ZERO fetch, pure data
  'js/sadhana-page.js',    // v15 — the /to-do-list page (the four-quadrant board, the zen overlay, the quick-add modal, the archive overlay, the quadrant editor popover — all client-rendered from GET /api/sadhana's JSON). TWO seam patches below: the unauthed-boot login REDIRECT neutralized (the island's own login gate owns it — the page behind stays put) + the init-time applyTheme call neutralized (desktop-theme.js owns the pre-paint theme from the Go meta row — the page must not clobber data-theme via the web's localStorage/OS fallback)
  'js/i18n-en.js',         // v120 (the M29/S1 re-pin @ 49e8a366 — the db.addTaskHead + db.foldLane keys ride; before that the S19 re-pin @ cae1f1f6 — the S285 OTP password-recovery keys: the 5 auth.recover* entries on top of the MCP v2 Phase-4 family) — the EN dictionary (loaded before i18n.js; defer order) + the sync.* labels + the UI-redesign keys + db.view.* (S238) + the S242-S247 feature keys + S258's st.filteredBy/st.filterReset + db.moveTo/db.movedTo (FE-9 + FE-18) + the evergreen ai.* registry keys + the invites copyCode + the v1 MCP approval-inbox mcp.* keys + the MCP v2 Phase-4 keys (the verb-matrix editor + Activity timeline + undo sheet families) + the auth.recover* pair
  'js/i18n.js',            // v173 (the M29/S1 re-pin @ 49e8a366) — the i18n layer; kept VERBATIM; its lazy injector literal now reads /js/i18n-fa.js?v=119 (the M29/S1 carrier bump)
  'js/i18n-fa.js',         // v114 (the M29/S1 re-pin @ 49e8a366 — the db.addTaskHead + db.foldLane FA twins ride; before that the S19 re-pin @ cae1f1f6 — the FA twin of the auth.recover* family) — the LAZY FA dictionary (i18n.js's injector) + the sync.* FA labels + the UI-redesign FA keys + db.view.* FA (S238) + the S242-S247 feature keys + the st.* strategies keys + S258's st.filteredBy/st.filterReset + db.moveTo/db.movedTo + the evergreen/invites/v1-MCP FA keys + the MCP v2 Phase-4 FA keys (the verb-matrix + Activity + undo families, written Persian, parity) + the auth.recover* FA pair
  'js/image-resize.js',    // v1 — the LAZY ≤1600px WebP prepare pass (devboard.js:307-319)
  'vendor/jalaali.min.js', // Jalali dates for FA (devboard.js calOf)
  // S22 (the Notes part-1 embed — spec §15A row S22): the notes page's own
  // files. notes-page.js is the vault controller — a fetch()-driven rich
  // client (its own api() helper at notes-page.js:231 — a native Response
  // contract, the sadhana-page.js class), so it needs ZERO seam patches:
  // a same-origin fetch reaches the ROUTER since S17b. It MOUNTS through
  // window.__hibanaPage (the shim's consumer) + self-reveals its veil
  // (revealPage hides #hibana-page-loader directly — no app.js needed) +
  // stamps data-hibana-booted itself (the S83 watchdog signal). Its
  // /api/vault/* reads ride Lane C until S23 (the vault data lane — the
  // page's own honest load-failed Retry panels offline).
  'js/magic-wand.js',      // v17 — the hover wand (Polish/Translate popover over [data-magic] surfaces; the vault editor's Ask-AI button opens it — notes-page.js:2042 window.hibanaMagicWand.openFor). Self-contained; its POST /api/ai/text rides Lane C (online) and fails honestly offline (the wand's own error toast). KEPT: a real page feature, unlike the stripped shell chrome.
  'js/notes-page.js',      // v24 — the Notes Vault controller (the 3-pane: the tree from /api/vault/bootstrap, the cards from /api/vault/notes, the editor with autosave; S23's lane). ZERO seam patches (native fetch).
  'js/emoji-data.js',      // v1 — the LAZY 49KB emoji library emoji-picker.js injects on first open (emoji-picker.js:29 '/js/emoji-data.js?v=1' → window.hibanaEmojiData). NEW to the manifest with S22: the notes walk's lazy edge (the i18n-fa precedent — the embedded asset server must serve the lazy paths); this also closes the PRE-EXISTING gap where the board/sprint/sadhana pickers' first open 404'd the data file on the island.
  // S24 (the Ideas part-1 embed — spec §15A row S24): the sparks/spark pages'
  // own files. sparks-page.js + spark-page.js are both __hibanaPage-mounted
  // rich clients speaking native fetch (the sadhana class — ZERO seam
  // patches; the same-origin fetch reaches the ROUTER since S17b). The shelf
  // itself rides HTMX (the ONE bundled page that keeps the web's htmx — see
  // the SPARKS_KEEP_HTMX note below); spark-page.js's banner/img flows ride
  // Lane C online (S25's media lane owns the offline queue).
  'js/sparks-page.js',     // v13 — the Ideas shelf page (the 30s htmx poll + the view/folder/search state, the drag-to-file, the pin toggle, the ⋯ menus, the folder dialog with the emoji picker + the 16 swatches, the banner flow, the promote dialog). The htmx.ajax shelf reloads + the native-fetch writes ride the router.
  'js/spark-page.js',      // v6 — the LEAN idea detail page (the title/desc/tags/folder/links/images fields, the S120 draft store, the meta line, the review queue, the pin + promote + delete, the gallery lightbox). Native fetch everywhere.
  'js/image-crop.js',      // v3 — the fixed-aspect crop dialog (the banner flow's 2.5:1 crop + the gallery's image tools). Pure client-side canvas; the UPLOAD rides Lane C online (S25's media lane).
  // M7 (the Calendar embed — offline-1to1 Phase 3 Tier 2): the calendar
  // page's own files. calendar-page.js is __hibanaPage-mounted (the shim's
  // consumer) and speaks NATIVE fetch() through the router everywhere
  // (Lane B answers /api/calendar + the owned families offline); its own
  // Jalali math is inlined (the R9 fix) — jalaali-holidays.js carries the
  // holiday tables flagsMap reads.
  'js/jalali-holidays.js',  // v1 — the Jalali holiday tables (window.hibanaJalaliHolidays)
  'js/gregorian-holidays.js',  // v1 (M46/J3, D-234) — the Gregorian register (window.hibanaGregorianHolidays): the global general observances + the six national rules (AU/CA/FR/DE/GB/US — the Anonymous Gregorian Easter + nth-weekday + weekend-substitute math); the jalali twin's contract
  'js/calendar-page.js',    // v6 — the /calendar.html page (the month grid + the day panel + the composers)
  // M9 (offline-1to1 Phase 4 — THE CHROME RESTORATION, G18/D-07, spec §3.4):
  // the web shell chrome returns to the island pages. The chain measured at
  // RECON §39.2 — app.js (4417 lines) + queue.js (284) + nav.js (1633) +
  // command-palette.js (781) + zen-mode.js + micro-interactions.js (32) +
  // go-to.js (87) + touch-drag.js — the identical chain every gateway page
  // carries. app.js rides FOUR seam patches (SEAM_PATCHES below: the theme
  // reads resolve dataset-first — desktop-theme.js owns the pre-paint; the
  // __hibanaMe redefinition is guarded — desktop-login.js owns the identity
  // hook; handle401's /login.html bounce is neutralized — the island's own
  // login gate owns the 401 recovery; the final window.hibana assignment
  // MERGES into the seam-shim's object keeping the shim's toast/confirm/
  // focusTrap — the M9 watch-out (a) law: never double-own them). queue.js
  // rides VERBATIM — its IndexedDB flush POSTs through the router to the
  // ALREADY-OWNED Lane B write families (S17/S22/S24) which queue offline
  // through the real outbox binding (the S24 kept-htmx shape); its UI arms
  // (the [data-syncbadge] badge) ride the web's own semantics. nav.js rides
  // VERBATIM — the soft-nav fetches the island docs through the router (Lane
  // A) and its __hibanaPage consumer supersedes the shim's inert port (the
  // identical nav.js:24-54 semantics — single live ownership). The palette's
  // /api/search arm stays ONLINE (Lane D — the §38.1 coupling: the route
  // spans backlog_docs_fts + canvas + the vault FTS; offline it answers the
  // honest failure, never fabricated). hib-init.js stays STRIPPED: its rail
  // wiring (the /api/nav partial mount + the theme/logout/user wiring) is
  // re-owned by the generated js/desktop-nav.js through the GO bindings (the
  // desktop-logout.js/desktop-theme.js precedent — the one desktop-owned
  // addition of the round). mobile-nav.js + install-prompt.js + boot.js +
  // alpine + idiomorph stay STRIPPED (N/A by platform / PWA chrome / the
  // desktop owns the pre-paint / zero x-data / zero morph on the island).
  'js/app.js',              // v242 (the WEB-14 re-pin — the typing-sound lazy loader joins the file's END) — the web shell (the FAB handlers, the quick-add/project/task modals, the queue wiring, the 401 guard, the toast/confirm/focusTrap ports, the md-copy + share-target arms) — PATCHED (4 seams, above). The loader (window.hibanaTypingSoundEnsure @ the file's very END) reads localStorage['hibana-typing-sound'] and injects the module below ONLY when it is not 'off' — default OFF, zero audio bytes for every device that never opts in (D-W14-4's desktop twin: the island carries the file but nothing fetches it until the pref is on)
  'js/typing-sound.js',     // v2 (WEB-14, NEW manifest entry — the i18n-fa.js/emoji-data.js LAZY doctrine: runtime-injected by app.js's loader, NO <script> tag on any page) — the mechanical-keyboard engine: ONE document keydown listener in the CAPTURE phase reading the pref on EVERY keydown, Enter→enter / Backspace+Delete→delete / Space→space / other key.length===1→click, Ctrl/Meta/Alt chords + IME composition silent, auto-repeat throttled to one sound per 50ms, the 4/4/2/4 round-robin Audio pools over the FILE urls below (preload=auto, playbackRate 1±0.035), Scribo's verbatim synth as the fallback when play() rejects. The scopes: 'notes' → #notebook/[data-sp-paper]/[data-vault-editor]/#quicknote-text/#ne-title/#ne-content; 'everywhere' → any editable target, NEVER input[type=password]; [data-typing-sound="off"] silences both. ZERO seam patches: pure client audio, no fetch — the only network it ever makes is the four same-origin MP3 GETs the pools issue once the module loads.
  'js/queue.js',            // v3 — the web offline queue (IndexedDB; canvas + project creates) — its flush POSTs ride the router to the owned Lane B families; the badge paints [data-syncbadge]
  'js/nav.js',              // v45 — the soft navigation + the rail panel (the /api/rail consumer; the eight mirrored lists render, the Coming-up client-tasks list degrades until the Tier-3 clients round — decision 135's other half)
  'js/command-palette.js',  // v20 (the S290 re-pin @ dae2fc6 — the Alt guard: the Ctrl+K arm never fires on Alt-held combos; the S28 probe's find, fixed web-first) — the Ctrl+K palette (the search arm rides Lane D online; the honest failure offline)
  'js/zen-mode.js',         // v1 — the Ctrl+. focus mode (body.zen-mode + the exit pill)
  'js/micro-interactions.js', // v1 — the task-pop animation (delegated on document; zero deps)
  'js/go-to.js',            // v4 (the S289 re-pin @ 95c20fbb — WEB-IDENTICAL since the round: the hint-pill rAF race's one-line closure fix adopted the old seam's exact shape, the seam rule deleted, zero desktop-owned bytes) — the Vim g-keys (g d/g p/g s/g o/g t/g c/g n/g r/g a/g e/g l/g f/g k)
  'js/touch-drag.js',       // v2 — the touch/pen drag fallback (a no-op on a mouse-only surface, kept for 1:1 byte parity with the web chain)
  // S24: the ONE htmx member — sparks.html keeps the web's own htmx (the
  // shelf's transport: hx-get/hx-trigger/hx-include on #spark-shelf +
  // sparks-page.js's window.htmx.ajax reloads). Every other island page
  // strips the vendor tags; this file ships so the drift gate resolves
  // (sparks.html references it as a plain <script src>).
  'vendor/htmx.min.js',    // 2.0.4 (the pin's own bytes, verbatim — copied, never patched)
  // M11 (offline-1to1's M9b EMBEDS round — the post-certification ladder's first
  // rung): the DASHBOARD + PROJECTS pages' own families. Both pages KEEP the
  // web's own htmx (the S24 sparks precedent — the pages' transports are htmx
  // fragments: the dashboard's main hx-get + the projects filters/list forms)
  // and the projects page KEEPS alpine (the ONE page with real x-data — the
  // filters form's tags chips), so alpine joins the manifest as the SECOND
  // kept vendor file. The pages' JS families speak native fetch + htmx.ajax
  // through the router (the S17b law) — ZERO seam patches.
  'js/resume.js',          // v15 — the dashboard's own "continue where you left off" strip (GET /api/dashboard/resume-seed — owned since M7's read model). Stripped from sparks (a dashboard surface); KEPT on its own page this round.
  'js/ai-autopolish.js',   // v1 — the quick-note composer's polish pass (POST /api/ai/text rides Lane C online — the honest failure offline; PATCH /api/notes/:id rides the owned S22 family; the htmx.ajax note reload rides the owned arms).
  'js/projects-page.js',   // v8 — the /projects.html page controller (the five views' state, the saved-filter chips, the context menus: edit dialog [GET/PATCH /api/projects/:id — the owned S17 arms], soft-delete + the Undo toast [the owned arms], the drag reorder [POST /api/projects/reorder — Lane C until the clients round, the row's own record], the drag status move [the owned patch]).
  'js/clients-page.js',    // v4 — the /clients.html page controller (M14, the Tier-3 clients round's rung 3: the client quick-add dialog [POST /api/projects type=client — the owned S17 family], the debounced duplicate-check [the owned S24 read], the #task-<id> deep-link consumption over the htmx-swapped checklist, the rail refresh). NATIVE fetch through the router — ZERO seam patches, the S17b law.
  'js/reports-page.js',    // v11 — the /reports.html page controller (M16, the reports/hurdles families' rung 4: the Alpine `report` component — the snapshot/activity/heatmap loads over GET /api/reports/* [owned at Lane B since this round's reads], the CSV/Markdown digest exporters, the heatmap focus/touch arms, the timeline feed's Load-more over the OWNED fragment arm). NATIVE fetch through the router — ZERO seam patches, the S17b law; the feed's initial mount rides the page's ONE kept htmx element (#feed's hx-get=/api/timeline, the S24 keep class).
  'vendor/alpine.min.js',  // 3.x (the pin's own bytes, verbatim) — projects.html's filters form carries the ONE x-data surface in the family (x-init fetch('/api/tags') → the owned S16 tags read); every other island page strips alpine (zero x-data).
  // M17b (the canvas/whiteboard page embeds — decision 138's ladder rung 3's
  // second half): the two boards' OWN family. Both pages are ALPINE-FREE
  // (decision 153a's queue-drain law never fires — both boot via their own
  // DOMContentLoaded window events, hibana-canvas-init / hibana-nb-init) and
  // HTMX-FREE (zero hx- attributes on either page — the vendors strip; the
  // pages' own transport is queue.js + native fetch). The boards' writes
  // enqueue through the page's own queue.js (kind:'canvas') whose flush POSTs
  // /api/canvas/sync — owned at Lane B since M17 (the verbatim contract: the
  // flush 200s offline, the IndexedDB queue clears, the badge shows Saved;
  // the server round-trip rides the desktop's own outbox drain). The
  // promote arm stays Lane C (canvas.js sends it direct — the web's own
  // design, decision 154c). NATIVE fetch through the router — ZERO seam
  // patches, the S17b law (canvas.js's MutationObservers REACT to
  // data-theme; they never clobber the desktop pre-paint).
  'vendor/fabric.min.js',  // v2 (the pin's own bytes, verbatim) — the canvas engine BOTH boards render through (the FIRST KEPT script on each page: the desktop chain anchors before it).
  'js/history.js',        // v1 — the two-stack undo/redo engine shared by both boards (window.hibanaHistory; canvas.js returns kind-inverted records, whiteboard.js the same entry — both conventions documented in its head).
  'js/sticky.js',         // v1 — the ONE StickyNote factory both boards share (the wrap-width pinning + the binary-search sizing + the dark-mode theming; each board injects its own hasControls/requestRender/wireTextDir wrapper).
  'js/canvas.js',         // v35 — the /canvas.html page controller (the 8-type board: note/stroke/image/frame/shape/comment/block/sticky; the viewport chunk reads over GET /api/canvas, the saves through queue.js, the promote DIRECT [Lane C], the paper/dots/snap/export/image-from-link/comment-pin surfaces).
  'js/gallery-page.js',   // v15 — the /gallery.html page controller (M18, decision 138's LAST rung — the S39 media library: the boot listing over GET /api/media [the M18-owned Lane B read over the mirror's three-table JOIN], the lazy ?variant=thumb tiles over the file GET [the M18 cache lane: the on-demand fill online, the placeholder offline], the note editor's PATCH + the per-shot DELETE + the typed-confirm Delete All [the S17-owned write arms], the select-mode bulk deletes, the FA/RTL + Persian-digit grammar). NATIVE fetch through the router — ZERO seam patches, the S17b law.
  // M22b (the mirror-v12 round's page half — decision 160's split): the
  // project DETAIL page's own controller. project-page.js rides htmx for
  // its whole #project-body transport (the __ID__ boot substitution + the
  // htmx.ajax reloads) + native fetch for its writes (the devtask/sprint/
  // screenshot/archives/categories/tags families — ALL owned at Lane B;
  // the links/note/hurdles/backlog/logo arms are THIS round's own). The
  // page is ALPINE-FREE (zero x-data — the M17b boards' class) and
  // morph-free (zero hx-morph): both vendors strip; htmx KEPT (the S24
  // sparks class — the page's own transport).
  'js/project-page.js',   // v90 (the M30/S2 re-pin @ 49e8a366 — comment-only bytes: the chip-render v15 + devboard v42 references inside) — the /project.html page controller (the deepest gateway surface's own brain: the ?id= boot substitution over #project-body's hx-get, the title/desc/tag/logo/stage flows, the problems tab's bug-task lifecycle, the Plans tab's doc editor + the item composer, the links tab's htmx forms, the shots grid's upload/pin/note/resolve/delete, the five-column board's inline composers + drag + the priority cycle + the filter bar, the sprint create/enter flows, the archives section, the fullscreen editors). NATIVE fetch + htmx through the router — ZERO seam patches, the S17b law.
  'js/settings-page.js',   // v22 — the /settings.html page controller (M25c, the D-06 settings family's page embed): the eight Settings Alpine components (prefs, views, account, avatar, theme, telegram, invites + the account/telegram wiring) register via __hibanaPage; the prefs GET/PATCH + the trash panel's listing/purge/empty + the avatar trio + the account saves all ride the M25b-owned localapi arms through native fetch — ZERO seam patches, the S17b law. The file's own P0 contract holds verbatim: it loads BEFORE alpine.min.js (the page's own head order, kept).
  'js/mcp-settings.js',    // v10 — the MCP section's own controller (x-data mcpSettings): the verb-matrix editor + the Activity timeline + the undo sheet over the /api/mcp-settings family — the 22 server-only rows keep their recorded rule-outs (D-168), so its fetches ride Lane C online and answer the honest dead-wire states offline; the controller stays VERBATIM (the page's own x-data contract).
  'js/notifications-page.js',  // v2 — the /notifications.html page controller (M25d, decision 133's page embed — the LAST section-A gateway page): the S191 severity-group FILTER CHIPS (counts read from the landed fragment's own DOM — one source of truth, no second fetch) + the hash deep-links (#urgent|#warning|#info, hashchange included) + the htmx:afterSwap rebuild + the no-htmx fallback poll + the hibana:i18n re-localize. Registers via __hibanaPage; the feed itself rides #notif-body's hx-get → the M14-OWNED fragment arm over the mirror — ZERO seam patches, the S17b law.
]

// The login gate's photo panel + corner brand (v0.1.2 — the owner ask: "Use the same
// login background of the hibana login in the app"): the gate replicates the web
// login page's own SPLIT layout (login.html @ pin), so the photo (Login.webp —
// quicknotes.css's .auth-visual background) and the corner wordmark (logo-dark.png —
// login.html's .auth-brand img) ship in the island too, copied from the PIN verbatim.
// The favicon (icon.svg) is NOT copied from the pin: the pin's icon.svg is the old
// H-tile art — the island's favicon is the traced Hibana logo mark, GENERATED below
// (ICON_SVG), matching the new web favicon byte-for-byte (hibana-source/public/icon.svg
// is regenerated by scripts/make-icons.py in this same change).
const LOGIN_ASSETS = ['Login.webp', 'logo-dark.png']

// M9 (the chrome restoration): the rail brand's own square marks — the nav partial
// (partials/nav.html:23-26, served through the /api/nav chrome cache) mounts
// <img class="rail-logo themed-logo themed-logo--light" src="/logo-square-light.png">
// + the --dark twin (one visible per theme, html[data-theme] keyed). They MUST ship
// in the island or the restored rail's brand corner would show two broken images on
// every page. Copied from the PIN verbatim like every manifest member.
const RAIL_LOGOS = ['logo-square-light.png', 'logo-square-dark.png']

// UI-redesign (hibana-kanban-ui-redesign-handoff): the five monochrome empty-state
// illustrations board-page.js renders into empty lanes (<img src="/icons/empty-state/
// <name>.png">). 320×320 RGBA transparent; served same-origin by the embedded asset
// server like every other manifest file. The board-page.js <img> markup stays verbatim
// (guide §4.2 leaves <img> src untouched); these files MUST ship in the island or the
// empty lanes would show broken images.
const EMPTY_STATE_ICONS = [
  'icons/empty-state/new-ideas-lamp.png',
  'icons/empty-state/problems-warning.png',
  'icons/empty-state/plans-checklist.png',
  'icons/empty-state/in-progress-play.png',
  'icons/empty-state/implemented-check.png',
]

// S19 (the To-do part-1 embed): the sadhana page's OWN stylesheet — the page
// @ pin links its 19 SHARED sheets individually (the web's per-page bundle
// covers board/sprint/projects only — S256's CSS_BUNDLES never grew a
// sadhana-bundle). The island's answer: the 19 shared sheets already ride
// css/board-bundle.css (the exact same 19 parts, same order, rtl LAST —
// board.html's own set is byte-identical to sadhana.html's, verified @ pin);
// the page's embed op strips the 19 individual <link> lines and links the
// ONE bundle instead (same cascade semantics: sadhana-board.css stays LAST,
// exactly where the web page carries it — after the font sheets).
const SADHANA_OWN_CSS = [
  'css/sadhana-board.css',  // v27 — the To-do board's own sheet (the quadrant grid, the cards, the zen overlay, the modals, the archive overlay) — kept as the page's own LAST stylesheet
]

// S22 (the Notes part-1 embed): the notes page's OWN sheets + scripts. The
// page links the SAME 19 shared sheets as board/sprint/sadhana (verified @
// pin — same ?v= numbers) PLUS its two feature sheets, and its own two
// scripts beside the shared i18n trio. The CASCADE NOTE: on the web page,
// notes.css?v=23 sits at position 9 of 21 (between quicknotes.css and
// to-do-list.css), NOT last — the island replaces the 19 shared links with
// the ONE board-bundle and links notes.css + magic-wand.css AFTER it, which
// moves notes.css past the 10 sheets that follow it on the web. Verified
// collision-free (the S22 selector audit): notes.css's selectors are the
// .vault-*/.qa-ro-check/.empty-state-icon namespaces; the sheets it moves
// past carry .qa-/.note-card/.vault rules either under HIGHER-specificity
// prefixes (claude-dark-theme.css's html[data-theme=…] vault/note rules —
// position-independent) or as selectors notes.css itself never defines
// (.qa-addrow/.qa-title-row/.modal .qa-sketch/.note-card.is-note-done in
// to-do-list/polish-batch/misc) — no equal-specificity selector+property
// pair exists. The web's own build comment (scripts/build.mjs:90) blesses
// the reading: "notes.css … a feature sheet like the rest; specificity is
// selector-based, not order-based".
const NOTES_OWN_CSS = [
  'css/notes.css',        // v22 — the Notes Vault 3-pane (tree | cards | editor) — the page's own feature sheet
  'css/magic-wand.css',   // v7 — the hover wand popover (the vault editor's Ask-AI twin rides it) — the web page's LAST sheet, kept last here too
]

// M11 (the M9b EMBEDS round): the DASHBOARD page's own sheet — task-controls.css
// is carried ONLY by dashboard.html @ the pin (the todo quadrants' card controls:
// the checkbox/composer/pin/progress widgets the fragment renders). The web
// cascade order: the 19 shared sheets → task-controls.css → manrope — the
// island's answer is the notes/sparks own-sheet shape (re-linked AFTER
// desktop-login.css; its .tcon-* namespace never collides with the login
// gate's .auth-* namespace).
const M11_OWN_CSS = [
  'css/task-controls.css', // v6 — the dashboard's todo-quadrant card controls
]

// M25c (the D-06 settings family's page embed): the Settings page's OWN
// sheet — mcp.css is carried ONLY by settings.html @ the pin (the MCP v2
// verb-matrix editor + the Activity timeline + the undo sheet). The web
// cascade order: the 19 shared sheets (10-27 + rtl at 29) → mcp.css (28) →
// manrope (30); the island's answer: the shared links replaced by the ONE
// board-bundle and mcp.css rides VERBATIM at its original position (before
// manrope) — the S22-class cascade audit: mcp.css is 100% .mcp-* namespaced
// (one [dir=rtl] .mcp-switch override, still mcp-scoped; logical properties
// throughout for RTL per its own header comment), NO shared sheet carries
// .mcp-* rules, and the web order's only follower (rtl.css) has zero
// .mcp-* rules — the move is order-independent, verified collision-free.
const M25C_OWN_CSS = [
  'css/mcp.css',          // v2 — the MCP section's surfaces (the verb matrix, the token list, the approval inbox, the activity timeline, the undo sheet)
]

// M41/F08 (D-203): the gallery's failed-image placeholder tile — the island's
// file #127. Language-neutral SVG (the localized state rides the img's alt);
// gallery-page.js's onerror swap paints it on the failed-image path.
const M41_GALLERY_PLACEHOLDER = [
  'icons/gallery-placeholder.svg',
]

// WEB-8 (the editor polish re-pin @ 91cb9a42, v0.4.1.97): the NOTEBOOK MODULE's
// own files — born WEB-3..WEB-6 on the dashboard + whiteboard ladders (the old
// pin 8f31cb88 predates them: its dashboard carried zero notebook refs). The
// sheets sit at their ORIGINAL ladder positions (kept verbatim — the
// .scratch-*/.sp-*/.ld-* namespaces are collision-free with every shared
// sheet, the S22-class cascade audit: no shared sheet carries those rules);
// the scripts sit at their original positions too. The controllers bind ONLY
// when the htmx swap lands the #notebook fragment (online through the
// gateway); offline they no-op safely — scratchpaper.js binds [data-sp-paper],
// linkdump.js binds [data-ld-compose], notebook-settings.js binds
// [data-nb-modal], none of which exist in the offline shell. The FONT (WEB-13,
// the cull): quicknotes.css v67's @font-face registry carries ONLY the pack's
// EIGHT surviving Latin + FIVE Persian faces (the legacy five + the pack's
// 'Handwriting' [pen-script] + the Persian 'Digi Ein-Ghaf' retired with the
// round; the OFL txt files leave with the legacy five).
const WEB8_NOTEBOOK_FILES = [
  'css/scratchpaper.css',       // v14 — WEB-13: the paper's OWN size ladder (--sp-fs-scale × the whole geometric system) + the bounded paper (overflow hidden) + the border 1px/--sp-line + the side air 2rem/--sp-side-air + the full hint; WEB-12: the two-slot font stack + the softened lines
  'css/linkdump.css',           // v10 — WEB-12: the head's view-segment styles retired (the List|Grid|Carousel setting moved into the unified settings modal)
  'js/scratchpaper.js',         // v12 — WEB-13: THE BOUNDED PAPER (the beforeinput area gate + the paste/drop trim + the full hint — the engine's trailing-space nbsp law mirrored in the probe); WEB-11: the anchored emoji picker + the flat-face clearfmt
  'js/linkdump.js',             // v7 — WEB-12: the view segment left this section (window.hibanaLD exposes the pref's one truth); the fold stays list-only
  'js/notebook-settings.js',    // v8 — WEB-13.1: THE FONT HEARTATTACK'S KICK (applyFontPref fetches the chosen face ahead of the attr flip — the both-scripts sample 'Ag ی'); WEB-13: the paper's OWN size segment (applyPaperSize + the data-nb-paper-size attr law); WEB-12: the font PAIR dropdowns + the read-later VIEW segment
  'js/nb-dates.js',             // v1 (WEB-9 NEW) — the calendar-aware date pass ([data-nb-stamp/long/short/ymd] → i18n's fmt* formatters)
  // WEB-12 (the owner's font pack) CULLED BY WEB-13 (the owner's unified
  // round): the legacy five + the pack's 'Handwriting' (pen-script) + the
  // Persian 'Digi Ein-Ghaf' leave every menu AND the tree — THIRTEEN files
  // retire from /fonts/ (8 woff2 + 5 OFL) and the island shrinks 154 → 141
  // files. The surviving THIRTEEN woff2 (8 Latin + 5 Persian), every one
  // referenced by quicknotes v67's @font-face declarations (inside the
  // regenerated board-bundle — unicode-range gated, so each face downloads
  // only when its slug is chosen).
  'fonts/AdabelleHandwriting-Regular.woff2',
  'fonts/April-Medium.woff2',
  'fonts/BabyDoll-Regular.woff2',
  'fonts/DailyDiary-Regular.woff2',
  'fonts/MoreSugar-Thin.woff2',
  'fonts/OrangeSquishy-Regular.woff2',
  'fonts/StanlyBread-Regular.woff2',
  'fonts/TentangNanti-Regular.woff2',
  'fonts/DigiAnil-Bold.woff2',            // the Persian five — Arabic-range gated (Latin glyphs pass through to General Sans)
  'fonts/DigiAsra-Bold.woff2',
  'fonts/DigiGhasedak-Bold.woff2',
  'fonts/DigiRavi-Regular.woff2',
  'fonts/DigiPaeez-Regular.woff2',
]

// WEB-14 (the typing-sounds round): the mechanical keyboard's FOUR Scribo
// MP3s — the island's FIRST binary-media family (every other sound on the
// desktop is desktop-audio.js's synthesized cues; these are the web's own
// FILE bytes). Carriage = the lazy doctrine's binary arm: the files ride
// dist so the runtime-injected module's pools resolve same-origin on the
// embedded asset server (a 404 here would silently kill every sound and
// the engine would fall back to the synth with no signal), but NO page
// references them and nothing fetches them until a device turns the pref
// on — D-W14-4's "never precached, never a page tag" translated to the
// island's one transport. Byte-identical to the web's public/audio/ @ the
// pin; SHA-256-pinned in verifyDist (the web's own test's digests); served
// audio/mpeg by wails' content-sniffing asset lane (the mimetype library
// detects all four — proven) and stamped with the web's own /audio/*
// 1d+SWR policy through the font-lane belt (ui/fontcache.go).
const AUDIO_FILES = [
  'audio/click.mp3',   // 6,785 B — the per-key click (the round-robin pool's workhorse)
  'audio/delete.mp3',  // 7,621 B — Backspace/Delete
  'audio/enter.mp3',   // 45,231 B — Enter (the return bell)
  'audio/space.mp3',   // 4,785 B — Space
]

const COPY_MANIFEST = [...CSS_SHEETS, ...FONT_CSS, ...FONT_FILES, ...JS_FILES, ...LOGIN_ASSETS, ...RAIL_LOGOS, ...EMPTY_STATE_ICONS, ...SADHANA_OWN_CSS, ...NOTES_OWN_CSS, ...M11_OWN_CSS, ...M25C_OWN_CSS, ...M41_GALLERY_PLACEHOLDER, ...WEB8_NOTEBOOK_FILES, ...AUDIO_FILES]

// ---------------------------------------------------------------------------
// KNOWN-REMAINS (documented, deliberate). S256/DT-5 PRUNE: items 1, 3 and 4 of the
// old list are CLOSED and were removed — (1) i18n.js's /api/auth/me bootstrap: the
// shim has defined window.__hibanaMe since the M3 login round (i18n.js:69-77 prefers
// the hook; the direct fetch never fires on the island anymore); (3) the
// /api/media/screenshots content URLs: bridge.MediaMiddleware serves them since
// v0.1.15 (M4 — thumbnails load like the web's); (4) the /kanban entry routing:
// KanbanIndexMiddleware aliases the entry since v0.1.2 (M2). The one remaining note:
//
//  1. i18n.js:49-60 (dynamic <script> /js/i18n-fa.js?v=106) and devboard.js:307-319
//     (dynamic <script> /js/image-resize.js?v=1) — STATIC-ASSET loaders over HTTP to
//     same-origin paths. The Wails asset server serves them same-origin; left
//     untouched by design (they are not /api traffic).
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// git-show reader (content-addressed source — guide §3.3.1)
// ---------------------------------------------------------------------------
function fail(msg) {
  process.stderr.write('[sync-island] FAIL: ' + msg + '\n')
  process.exit(1)
}

function gitShow(src, ref, relPath) {
  // Read public/<relPath> as a raw blob at <ref>. Byte-for-byte, no working-tree
  // dependence, no CRLF smudge (git show emits the blob verbatim).
  try {
    return execFileSync('git', ['-C', src, 'show', ref + ':public/' + relPath], {
      maxBuffer: 64 * 1024 * 1024,
    })
  } catch (err) {
    const stderr = err && err.stderr ? String(err.stderr) : ''
    if (/does not exist|exists on disk, but not in|fatal: path/i.test(stderr)) {
      fail('manifest path public/' + relPath + ' does not exist at ref ' + ref +
        ' — the pinned manifest drifted from the tree; re-record the manifest in sync-island.mjs (guide §3.3.4).')
    }
    fail('git show failed for public/' + relPath + ' @ ' + ref + ': ' + (stderr || String(err && err.message)))
  }
}

function verifyRef(src, ref) {
  try {
    execFileSync('git', ['-C', src, 'rev-parse', '--verify', '--quiet', ref + '^{commit}'], { stdio: 'pipe' })
  } catch {
    fail('pinned ref ' + ref + ' is not a commit in ' + src + ' — fetch/clone hibana-source first.')
  }
}

// ---------------------------------------------------------------------------
// The HTML adaptation ops (guide §3.2 — each is RECORDED + fail-loudly; the output is
// never hand-edited). board.html@e6661c8 has NO inline scripts at all (verified: the
// theme/lang bootstrap lives in the STRIPPED boot.js/app.js — html[data-theme] is set
// by boot.js before first paint on the web). The "desktop shell owns theme natively"
// deferral (UI-UX-REPLICATION-SPEC §7.2 + guide §5.6) ended in v0.1.5: the generated
// js/desktop-theme.js (HTML_THEME_OPS below) runs as the FIRST blocking head script
// so the resolution beats the first render — a generated FILE, still no inline script.
// ---------------------------------------------------------------------------
// M9 (offline-1to1 Phase 4 — the chrome restoration, G18/D-07): the chrome chain is
// KEPT on the island pages — app.js, touch-drag.js, nav.js, command-palette.js,
// zen-mode.js, micro-interactions.js, go-to.js + the page-loader div + the [data-nav]
// rail mount + the FAB stack (the pages that carry it). Still STRIPPED: htmx +
// idiomorph (no hx-/morph surface on the board; sparks keeps its own), boot.js (the
// SW registration + the web pre-paint — the desktop owns both), alpine (zero x-data),
// hib-init.js (the web chrome wiring — js/desktop-nav.js re-owns its rail role through
// the Go bindings), mobile-nav.js (N/A by platform, D-07), install-prompt.js (PWA
// chrome — the desktop is not a PWA; the pages that carry it strip it below).
const HTML_STRIP_LINES = [
  // The web-chrome <script> tags still stripped post-M9 (board.html:30-42 at the pin) —
  // exact strings incl. the ?v= cache-bust tokens; a web-side bump makes these MISS and
  // the sync fails loudly (the drift tripwire — re-record here, then re-run).
  { name: 'strip vendor/htmx.min.js (no hx- surface on the board; sparks keeps its own)', cite: 'guide §3.2 (board.html:30; UI-UX §7.3); M9: only the sparks shelf keeps htmx', line: '<script src="/vendor/htmx.min.js" defer></script>' },
  { name: 'strip vendor/idiomorph-ext.min.js', cite: 'guide §3.2 (board.html:31); M9: the fragments swap innerHTML, never morph', line: '<script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (SW registration + the web pre-paint — desktop-theme.js + the shim own it here)', cite: 'guide §3.2 (board.html:32; UI-UX §7.3); M9', line: '<script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the board page carries no x-data attribute)', cite: 'guide §3.2 (board.html:33); M9', line: '<script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role through the Go bindings)', cite: 'guide §3.2 (board.html:35); M9: the generated mounter owns the /api/nav partial + the theme/logout/lang/user wiring', line: '<script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'guide §3.2 (board.html:39; UI-UX §7.2); M9', line: '<script src="/js/mobile-nav.js?v=17" defer></script>' },
]

// The one BEFORE-anchor INSERT: the seam shim loads BEFORE devboard.js/board-page.js (guide §3.2
// "Add: the seam shim <script src=\"/js/desktop-shim.js\"> BEFORE devboard.js/
// board-page.js"). Emitted WITHOUT defer: a blocking head script is guaranteed to
// evaluate before every deferred island script, and it owns the contracts (bridge,
// toast, page lifecycle) those scripts consume at evaluation time. No ?v= — it is a
// desktop-owned file outside the web cache-bust graph.
// M9 note: the anchor is devboard.js's tag, which sits AFTER the kept chrome tags in
// the head TEXT — the blocking/deferred distinction is the real contract (a blocking
// script runs at parse; deferred scripts run after parse), so the shim still
// evaluates BEFORE app.js/nav.js/devboard.js regardless of textual position.
const HTML_INSERT = {
  name: 'insert /js/desktop-shim.js before devboard.js',
  cite: 'guide §3.2 + §4.3',
  anchor: '<script src="/js/devboard.js?v=43" defer></script>',
  insert: '<script src="/js/desktop-shim.js"></script>',
}

// The login-first additions (guide §5.5 — the M2 pick LANDED: the island-rendered
// login card; the owner's dogfooding ask: "firstly a login modal opens, when user
// auths and connect to cloudflare kanban loads"). All AFTER-anchor inserts, all
// desktop-owned files generated by this script — the island's own 19-CSS order
// (rtl.css LAST) and script order (shim → devboard → board-page) are preserved
// verbatim around them.
const HTML_INSERTS_AFTER = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (v0.1.2 — the Hibana logo as favicon)',
    cite: 'the owner ask; login.html:6 carries the same link at the pin',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
  },
  {
    name: 'insert /js/desktop-login.js after desktop-shim.js (the login gate controller)',
    cite: 'guide §5.5 (the island-rendered login card)',
    anchor: '<script src="/js/desktop-shim.js"></script>',
    insert: '<script src="/js/desktop-login.js"></script>',
  },
  {
    // M9 (the chrome restoration): the desktop's own rail mounter — hib-init.js's
    // rail role re-owned through the GO bindings (the desktop-logout.js precedent).
    // It fetches the /api/nav partial (the chrome cache serves the last-known bytes
    // offline — the S15 trio), fills the [data-nav] hosts, wires the rail's
    // [data-theme-toggle] (via the delegated desktop-theme law), [data-logout] (the
    // Go Logout binding + the account wipe), [data-lang-toggle] (the Go SetLanguage —
    // the M5 local-first law), [data-user] (the AuthState identity), the notif
    // badge (the /api/notifications chrome cache), and marks the rail's current page.
    name: 'insert /js/desktop-nav.js after desktop-login.js (the rail mounter — M9)',
    cite: 'M9 (G18/D-07): hib-init.js stays stripped; the generated mounter owns its rail role',
    anchor: '<script src="/js/desktop-login.js"></script>',
    insert: '<script src="/js/desktop-nav.js"></script>',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'guide §5.5 + §3.1 (the island CSS order is untouched; the gate sheet is desktop-owned)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
  },
]

// The login card markup: the WEB LOGIN PAGE'S OWN CLASSES (.auth-page /
// .auth-card / .error — base.css + components.css, theme-aware via vars) and the
// shared i18n keys (auth.welcomeBack / auth.emailOrUsername / auth.password /
// auth.signIn — present in BOTH island dictionaries), so the card is Hibana-native
// in light+dark and self-localizes (FA systems get the FA card + RTL via the
// navigator.language fallback; post-login the __hibanaMe hook carries
// language_pref). No /reset / signup links: those are web pages the island does
// not serve (the no-404 gate would fail them). The visibility rule lives in
// desktop-login.css: the Go shell injects data-desktop-authed on <html> at serve
// time (ui.IndexMiddleware) so first paint is correct with zero JS flash.
const HTML_LOGIN_GATE = [
  '  <!-- The desktop login gate (guide §5.5 — the M2 pick LANDED; v0.1.2: the WEB LOGIN',
  '       PAGE\'S OWN SPLIT LAYOUT — the owner ask: the same login background as the web login).',
  '       Generated by sync-island.mjs — never hand-edit. Hidden at first paint when the Go',
  '       shell serves this document with data-desktop-authed="true" (internal/ui.IndexMiddleware);',
  '       js/desktop-login.js wires the form to the Go Login binding (the cookie never crosses',
  '       back into JS — internal/ui/bindings.go §5.5). The gate replicates login.html @ pin',
  '       structurally: the 60/40 .auth-split (quicknotes.css\'s own rules — the same sheet',
  '       ships in the island), the Login.webp photo panel with the .auth-brand corner',
  '       wordmark (logo-dark.png — the photo panel\'s own img), and the .auth-form panel with',
  '       the shared i18n keys — theme-aware, RTL-native (FA flips the split), no island',
  '       network. No /reset / signup links: those are web pages the island does not serve',
  '       (the no-404 gate would fail them). The visibility rule lives in desktop-login.css. -->',
  '  <div class="login-gate auth-page auth-split-page" id="login-gate" role="dialog" aria-modal="true" aria-labelledby="login-gate-title">',
  '    <div class="auth-split">',
  '      <section class="auth-visual" aria-hidden="true">',
  '        <span class="auth-brand"><img class="auth-logo" src="/logo-dark.png" alt="Hibana"></span>',
  '      </section>',
  '      <section class="auth-form">',
  '        <div id="login-gate-head">',
  '          <h1 id="login-gate-title" data-i18n="auth.welcomeBack">Welcome back</h1>',
  '          <p class="small muted" id="login-gate-sub">Sign in to your Hibana account to load your boards.</p>',
  '        </div>',
  '        <form id="login-gate-form" novalidate>',
  '          <label><span data-i18n="auth.emailOrUsername">Email or username</span>',
  '            <input type="text" id="login-gate-login" name="login" autocomplete="username"></label>',
  '          <label><span data-i18n="auth.password">Password</span>',
  '            <input type="password" id="login-gate-password" name="password" autocomplete="current-password"></label>',
  '          <div class="row">',
  '            <button type="submit" id="login-gate-submit" data-i18n="auth.signIn">Sign in</button>',
  '            <span id="login-spinner" class="spinner" aria-hidden="true"></span>',
  '          </div>',
  '          <p id="login-error" class="error" role="alert" hidden></p>',
  '        </form>',
  '        <!-- 0076 (password recovery — the OTP channel\'s desktop half, the house-rule',
  '             twin of the web feature): the forgot link swaps the login card to a recovery',
  '             card (email → the ONE-STEP code + new-password form, Q3); the Go bindings',
  '             RecoverRequest/RecoverConfirm (internal/ui/bindings.go) perform both POSTs',
  '             Go-side (hibana.ir — never JS, credentials never in the renderer), and on',
  '             success the server\'s fresh session is adopted exactly like Login →',
  '             location.reload() boots the boards (auto-login, Q5). The card\'s own',
  '             strings are EN/FA pairs in desktop-login.js (the desktop-logout',
  '             precedent — the pinned dictionaries predate the auth.recover* keys); the',
  '             labels that DO exist at the pin ride data-i18n (auth.forgotPassword /',
  '             auth.email / auth.newPassword / auth.backToSignin). -->',
  '        <p class="small gate-links-row" id="login-gate-links"><a href="#" id="login-gate-recover" data-i18n="auth.forgotPassword">Forgot your password?</a></p>',
  '        <div id="recover-gate" hidden>',
  '          <h2 id="recover-gate-title">Recover your password</h2>',
  '          <p class="small muted" id="recover-gate-sub">Enter your account email — a 6-digit code arrives within a minute.</p>',
  '          <form id="recover-request-form" novalidate>',
  '            <label><span data-i18n="auth.email">Email</span>',
  '              <input type="email" id="recover-gate-email" name="email" autocomplete="email"></label>',
  '            <div class="row">',
  '              <button type="submit" id="recover-request-btn">Email me a code</button>',
  '              <span id="recover-request-spinner" class="spinner" aria-hidden="true"></span>',
  '            </div>',
  '          </form>',
  '          <form id="recover-confirm-form" novalidate hidden>',
  '            <p class="small muted" id="recover-gate-sent">Check your inbox — the code expires in 15 minutes.</p>',
  '            <label><span id="recover-gate-code-label">6-digit code</span>',
  '              <input type="text" id="recover-gate-code" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6"></label>',
  '            <label><span data-i18n="auth.newPassword">New password</span>',
  '              <input type="password" id="recover-gate-pass" name="password" autocomplete="new-password"></label>',
  '            <div class="row">',
  '              <button type="submit" id="recover-confirm-btn">Set new password</button>',
  '              <span id="recover-spinner" class="spinner" aria-hidden="true"></span>',
  '            </div>',
  '          </form>',
  '          <p id="recover-gate-error" class="error" role="alert" hidden></p>',
  '          <p class="small gate-links-row"><a href="#" id="recover-back" data-i18n="auth.backToSignin">← Back to sign in</a></p>',
  '        </div>',
  '      </section>',
  '    </div>',
  '  </div>',
].join('\n')

const HTML_GATE_INSERT = {
  name: 'insert the login gate markup after <body>',
  cite: 'guide §5.5 (the card overlays the board; a live session never sees it)',
  anchor: '<body>',
  insert: HTML_LOGIN_GATE,
}

// ---------------------------------------------------------------------------
// The v0.1.5 additions — S216, the dark-mode round (the owner ask: "The app
// doesnt have darkmode, add dark mode and it's toggle"). Desktop-owned inserts
// around the PINNED bytes (the pin does not move), recorded per-round and in the
// order the head/body chain requires. The generated controller (DESKTOP_THEME_JS
// below) is the FIRST blocking head script: the pre-paint theme resolution must
// beat the first render. The floater is the WEB LOGIN PAGE'S OWN affordance
// (login.html:30 @ pin — present pre-login); the toolbar toggle rides the pin's
// own nav.themeHint key (FA-native).
//
// RECOVERY NOTE: the op bytes below are re-recorded from the byte-exact v0.1.6
// binary carve (go:embed) — the sync must reproduce that carve bit-for-bit.
// ---------------------------------------------------------------------------
const HTML_THEME_OPS = [
  {
    name: 'insert /js/desktop-theme.js after the chip-render.js tag — the FIRST blocking head script (immediately before desktop-shim.js)',
    cite: 'v0.1.5 (S216); desktop-theme.js: the pre-paint resolution must beat the first render',
    anchor: `    <script src="/js/chip-render.js?v=15" defer></script>`,
    insert: `<script src="/js/desktop-theme.js"></script>`,
  },
  {
    // An exact-string find→replace (the SEAM_PATCHES discipline) rather than a
    // line-anchored insert: HTML_GATE_INSERT splices the whole gate in as ONE
    // element, so no line anchor can reach inside it — and around the gate's
    // close a single line is ambiguous anyway ('    </div>' also closes the
    // board toolbar + .db-frame). The find pins the gate's last three lines
    // exactly; the replace splices the floater between the split close and the
    // gate close (the web login page's own corner affordance).
    name: 'insert the .theme-floater button into the login gate (the corner toggle, pre-login)',
    cite: "v0.1.5 (S216); login.html:30 @ pin — the web login page's own affordance",
    find: `      </section>
    </div>
  </div>`,
    replace: `      </section>
    </div>
    <button type="button" class="theme-floater" aria-label="Toggle theme" data-i18n-aria-label="auth.toggleTheme"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg></button>
  </div>`,
  },
  {
    name: 'insert the #db-theme-toggle toolbar button after the labels button',
    cite: "v0.1.5 (S216); the web rail's own affordance — the pin's nav.themeHint key, FA-native",
    anchor: `      <button type="button" class="btn ghost small" id="db-labels-btn"><span data-i18n="db.labelsTitle">Labels</span></button>`,
    insert: `      <!-- v0.1.5 (the owner ask: dark mode + its toggle): the board toolbar's theme toggle —
           the web rail's own affordance (the S87/S93 round) on the desktop's chrome-less board:
           a ghost icon button flipping light <-> claude-dark through the Go SetTheme binding
           (js/desktop-theme.js — the persisted mirror-meta pref is the one source of truth). -->
      <button type="button" class="btn ghost small" id="db-theme-toggle" data-theme-toggle aria-label="Toggle theme" data-i18n-aria-label="nav.themeHint"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg></button>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.6 additions — S217, the sync-button round (the owner ask: the
// physical, visible sync button whose modal proves the round live: connecting to
// the Cloudflare server > upload > sync, then the success panel — the user is
// 100% sure the boards are synced and will not vanish). The dialog rides the
// WEB'S OWN native dialog system (dialog.dialog + .modal — components.css:
// theme-aware + RTL-native for free); js/desktop-sync.js (DESKTOP_SYNC_JS below)
// owns the flow through the Go SyncNow binding; the toolbar button's aria-label
// is desktop-localized (the pin dictionaries carry no sync key — verified @ pin).
//
// v0.1.8 — the owner's follow-up: "There is still No Sync button" — the ghost
// ICON at the toolbar's edge did not read as a sync button. The button is now a
// LABELED, FILL-COLORED pill right after Labels ("next to sprints and labels,
// but colored. (fill colored)"), and Sprints + Labels are twin-sized ("sprints
// and labels need to be same size" — the <a> vs <button> box divergence, below
// in DESKTOP_SYNC_CSS).
// ---------------------------------------------------------------------------
const HTML_SYNC_OPS = [
  {
    name: 'insert /css/desktop-sync.css after the gate sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.6 (S217); the modal\'s desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-login.css?v=3">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-sync.css?v=2">`,
  },
  {
    name: 'insert /js/desktop-sync.js after desktop-login.js',
    cite: 'v0.1.6 (S217); the modal controller — blocking, after the login controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-login.js"></script>`,
    insert: `<script src="/js/desktop-sync.js"></script>`,
  },
  {
    name: 'insert the #db-sync-dialog markup after the skip-link',
    cite: "v0.1.6 (S217); the WEB'S OWN native dialog system (dialog.dialog + .modal — components.css)",
    anchor: `  <a class="skip-link" href="#main" data-i18n="a11y.skipToMain">Skip to content</a>`,
    insert: `  <!-- The manual sync modal (v0.1.6 — the owner ask: the physical, visible sync button's
       proof modal: connecting to the Cloudflare server > upload > sync, then the success
       panel — the user is 100% sure the boards are synced and will not vanish).
       GENERATED by sync-island.mjs — never hand-edit. The WEB'S OWN native dialog
       (dialog.dialog + .modal, components.css — theme-aware + RTL-native for free);
       js/desktop-sync.js wires the toolbar's #db-sync-button → the Go SyncNow binding
       (internal/sync round.go: connect /api/auth/me → outbox drain → full pull) and the
       hibana:sync-progress events light the step rows live. -->
  <dialog class="dialog" id="db-sync-dialog" aria-labelledby="db-sync-title">
    <form class="modal db-sync-modal" method="dialog">
      <!-- S233 (the owner's ask — every modal carries a close on its top right):
           the corner ✕, a slim row ABOVE the hero so the v0.1.13 emblem
           choreography stays untouched. It is the Close/Done buttons' twin
           (a plain dlg.close()); a mid-round close leaves the Go round
           finishing unseen, exactly like the bottom Close always did. -->
      <div class="row"><button type="button" class="ghost" id="db-sync-x" data-i18n-aria-label="common.close" aria-label="Close" style="margin-inline-start:auto">✕</button></div>
      <!-- v0.1.13 (the owner ask: "also in modal i want syncing animation with
           icons and animation") — the HERO: the round's living emblem, an
           aria-hidden stage above the factual step rows. One 4.6rem emblem
           carries the whole choreography: the pulse ring reaches out on
           connect, three packets rise through upload, the h-spark orbits
           while the round is in flight, and the central glyph MORPHS per
           stage (cloud -> upload arrow -> orbit -> check/cross) with the
           ok pop settling the emblem into the green verdict. js/
           desktop-sync.js flips data-stage from the hibana:sync-progress
           events + data-kind from the outcome; desktop-sync.css owns every
           keyframe (prefers-reduced-motion respected). -->
      <div class="db-sync-hero" id="db-sync-hero" data-stage="connect" data-kind="" aria-hidden="true">
        <div class="db-sync-emblem" id="db-sync-emblem">
          <span class="db-sync-ring"></span>
          <span class="db-sync-orbit"><span class="db-sync-spark"></span></span>
          <span class="db-sync-packets" aria-hidden="true"><span></span><span></span><span></span></span>
          <svg class="icon db-sync-glyph db-sync-glyph-connect" viewBox="0 0 24 24"><path d="M17.5 18a4.5 4.5 0 0 0 .38-8.98A6 6 0 0 0 6.48 7.62 5 5 0 0 0 6.5 17.5"/></svg>
          <svg class="icon db-sync-glyph db-sync-glyph-upload" viewBox="0 0 24 24"><path d="M12 16V4M7 9l5-5 5 5M4 21h16"/></svg>
          <svg class="icon db-sync-glyph db-sync-glyph-orbit" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-2.64-6.36M21 3v6h-6"/></svg>
          <svg class="icon db-sync-glyph db-sync-glyph-ok" viewBox="0 0 24 24"><path d="M20 6L9 17l-5-5"/></svg>
          <svg class="icon db-sync-glyph db-sync-glyph-err" viewBox="0 0 24 24"><path d="M18 6L6 18M6 6l12 12"/></svg>
        </div>
      </div>
      <h2 id="db-sync-title">Sync with Hibana cloud</h2>
      <ol class="db-sync-steps" id="db-sync-steps">
        <li data-step="connect" data-state="pending"><span class="db-sync-mark" aria-hidden="true"></span><span class="db-sync-label">Connecting to Cloudflare server</span></li>
        <li data-step="upload" data-state="pending"><span class="db-sync-mark" aria-hidden="true"></span><span class="db-sync-label">Uploading changes</span></li>
        <li data-step="sync" data-state="pending"><span class="db-sync-mark" aria-hidden="true"></span><span class="db-sync-label">Syncing boards</span></li>
      </ol>
      <div class="db-sync-panel" id="db-sync-panel" data-kind="ok" hidden>
        <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6L9 17l-5-5"/></svg>
        <div><strong id="db-sync-panel-title">Everything synced</strong><p class="small muted" id="db-sync-panel-body"></p></div>
      </div>
      <!-- S14 (spec §8.5) — THE SYNC DETAILS: the sheet's data sections.
           js/desktop-sync.js paints them from the Go SyncStatus binding on
           open, after every round, and after every action: the last sync
           time, the per-area counts, the NAMED held operations (they are
           queued and will not vanish), the dead operations with their
           Retry, and the "Needs your attention" conflicts — items deleted
           on the server while edited here — with Restore as new (a fresh
           copy re-created from the local edit) and Discard. -->
      <section class="db-sync-details" id="db-sync-details" hidden>
        <h3 class="db-sync-details-title" id="db-sync-details-title">Sync details</h3>
        <p class="small muted db-sync-last" id="db-sync-last"></p>
        <div class="db-sync-areas" id="db-sync-areas"></div>
        <!-- M4 (offline-1to1 Phase 1, G11 — the media-lane polish): the
             pending-upload line. The S25 upload queue rides its own table;
             pending uploads now count in the button badge + the quiet line,
             and the sheet names them here — the one honest "queued work"
             truth, visible on every surface. Dead media rows stay in the
             badge's failed count (the sheet's Retry list is the JSON
             outbox's own — a seq collision between the tables must never
             route a revive at the wrong row). -->
        <p class="small muted db-sync-media" id="db-sync-media" hidden></p>
        <div class="db-sync-section" id="db-sync-held" hidden>
          <h4 class="db-sync-section-title" id="db-sync-held-title">Waiting to send</h4>
          <p class="small muted" id="db-sync-held-note"></p>
          <ul class="db-sync-ops" id="db-sync-held-list"></ul>
        </div>
        <div class="db-sync-section" id="db-sync-dead" hidden>
          <h4 class="db-sync-section-title" id="db-sync-dead-title">Couldn't sync</h4>
          <ul class="db-sync-ops" id="db-sync-dead-list"></ul>
        </div>
        <div class="db-sync-section" id="db-sync-conflicts" hidden>
          <h4 class="db-sync-section-title" id="db-sync-conflicts-title">Needs your attention</h4>
          <ul class="db-sync-ops" id="db-sync-conflicts-list"></ul>
        </div>
      </section>
      <div class="db-sync-actions">
        <button type="button" class="btn ghost small" id="db-sync-close">Close</button>
        <button type="button" class="btn small" id="db-sync-retry" hidden>Try again</button>
        <button type="button" class="btn small" id="db-sync-done" hidden>Done</button>
      </div>
    </form>
  </dialog>`,
  },
  {
    // v0.1.8: the anchor moved from the theme-toggle line (v0.1.6 put the ghost
    // icon at the toolbar's EDGE) to the PINNED Labels line — the owner ask:
    // "next to sprints and labels". The theme round runs FIRST (its own anchor
    // is this same Labels line), so the theme toggle already sits right after
    // Labels when this op runs; inserting at the same anchor lands the sync
    // button BETWEEN them: Sprints | Labels | Sync | theme.
    name: 'insert the #db-sync-button toolbar button right after the Labels button (v0.1.8: next to Sprints and Labels)',
    cite: "v0.1.8 (the owner ask: 'a sync button on the header of app, next to sprints and labels, but colored. (fill colored)'); the v0.1.6 ghost icon read as NO sync button — now the bare-button CTA grammar (base.css S186: a plain <button> IS the app's solid primary) with the refresh glyph + the Sync label",
    anchor: `      <button type="button" class="btn ghost small" id="db-labels-btn"><span data-i18n="db.labelsTitle">Labels</span></button>`,
    insert: `      <!-- v0.1.8 (the owner ask: "a sync button on the header of app, next to
           sprints and labels, but colored. (fill colored)" — the v0.1.6 ghost
           icon at the toolbar's edge read as NO sync button): the manual sync
           trigger is now a LABELED, FILL-COLORED pill right after Labels — the
           bare-button CTA grammar (base.css S186: a plain <button> IS the
           app's solid primary — the --cta fill + the white --btn-text label,
           --cta-hover on hover, theme-native in light AND claude-dark), the
           refresh glyph + the Sync label at the same twin metrics as Sprints
           and Labels (desktop-sync.css sizes all three identically). Clicking
           it opens the sync modal, which proves the round live (connecting to
           the Cloudflare server > upload > sync, then the success panel) so
           the user is 100% sure the boards are synced and will not vanish.
           js/desktop-sync.js owns the flow through the Go SyncNow binding;
           the label + aria are desktop-localized (no pin i18n key exists).
           M32/S4 (the M28 polish round's item 6): the glyph swaps to the
           EXCHANGE shape — the up/down arrow pair (M8 3v14 / M16 21V7), the
           same push+pull metaphor the web's chip-render syncing badge
           carries since M29/S1 — the owner's friction was Sync + Refresh
           carrying the BYTE-IDENTICAL circular arrows (the audit's
           :1191/:1497 pair); Refresh keeps them, Sync reads as sync now. -->
      <button type="button" class="small db-sync-cta" id="db-sync-button" aria-label="Sync now" title="Sync now"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 3v14"/><path d="M4.5 6.5 8 3l3.5 3.5"/><path d="M16 21V7"/><path d="M12.5 17.5 16 21l3.5-3.5"/></svg><span id="db-sync-btn-label">Sync</span></button>`,
  },
  {
    // S14 (spec §8.5): the quiet status line beside the Sync button —
    // "Everything is saved" / "N change(s) waiting to send" / "Offline —
    // changes are saved on this computer". Fixed-height (no layout shift),
    // muted, aria-live=off (a quiet line, not an announcer — the badge
    // round owns announcements). The REFRESH pill's op anchors the sync CTA
    // line and runs LATER, so the row ends Sync | Refresh | the quiet line.
    name: 'insert the #db-sync-line quiet status line after the sync CTA (S14: spec §8.5)',
    cite: 'S14 (spec §8.5 — the quiet line); js/desktop-sync.js paints it from the SAME tracker the Sync button count reads (one source) + navigator.onLine',
    anchor: `Sync</span></button>`,
    insert: `      <span class="db-sync-line" id="db-sync-line" role="status"></span>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.9 additions — the sign-out round (the owner ask: "It must also have
// option of logout and enter with a new account"). The toolbar gains a LABELED
// ghost Log out button at the row's END (after the theme toggle — the account
// zone; the S220 lesson: an icon at the row's edge reads as nothing, so the
// button carries the pin's own nav.signout label), and the confirm dialog rides
// the WEB'S OWN native dialog system (dialog.dialog + .modal — components.css:
// theme-aware + RTL-native for free) exactly like the sync modal. The labels
// ride the PIN'S OWN dictionaries (nav.signout EN 'Sign out' / FA 'خروج' +
// common.cancel — i18n-en.js:11,92 / i18n-fa.js:11,92 @ pin), self-flipped by
// i18n.js; only the body copy + the failure lines are the controller's own
// EN/FA pair (desktop-logout.js below).
//
// The Go side (internal/ui.API.Logout — the §5.5 login surface's counterpart):
// POST /api/auth/logout best-effort → the cookie + the ETag cache together
// (api.ClearSession) → the persisted session file → the mirror's
// account-scoped rows + pull cursors (the shell's ResetAccount hook; the
// theme + close-to-tray device prefs survive) → the silent state flip. On the
// {ok:true} resolve desktop-logout.js location.reload()s: the shell serves
// the document with data-desktop-authed="false", the login card opens at
// first paint, and signing in with the new account boots its kanban.
// ---------------------------------------------------------------------------
const HTML_LOGOUT_OPS = [
  {
    name: 'insert /css/desktop-logout.css after the sync sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.9 (the sign-out round); the confirm dialog + the toolbar button\'s desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-sync.css?v=2">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-logout.css?v=1">`,
  },
  {
    name: 'insert /js/desktop-logout.js after desktop-sync.js',
    cite: 'v0.1.9; the sign-out controller — blocking, after the sync controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-sync.js"></script>`,
    insert: `<script src="/js/desktop-logout.js"></script>`,
  },
  {
    // Generated-line anchor (the S217 pattern): the sync round's dialog op
    // emits this line above; at this op's turn in the chain exactly ONE
    // </dialog> line exists (the island ships no other dialog markup from
    // the pin), so the logout dialog lands right after the sync modal.
    name: 'insert the #db-logout-dialog markup after the sync dialog',
    cite: "v0.1.9; the WEB'S OWN native dialog system (dialog.dialog + .modal — components.css), the sync modal's own grammar",
    anchor: `  </dialog>`,
    insert: `  <!-- The sign-out confirm modal (v0.1.9 — the owner ask: "It must also
       have option of logout and enter with a new account"). GENERATED by
       sync-island.mjs — never hand-edit. The WEB'S OWN native dialog
       (dialog.dialog + .modal, components.css — theme-aware + RTL-native
       for free); js/desktop-logout.js wires the confirm → the Go Logout
       binding (internal/ui bindings.go: POST /api/auth/logout best-effort,
       then the cookie + the session file + the ETag cache + the mirror's
       account rows all die Go-side) → on ok a location.reload() so the
       shell serves the document with data-desktop-authed="false" — the
       login card opens, and signing in with the new account boots its
       kanban. The title/confirm/cancel labels ride the pin's own
       dictionaries (nav.signout / common.cancel); the body line is the
       controller's own EN/FA pair. The confirm is the BARE <button> — the
       S186 CTA grammar (base.css: the bare button IS the view's one solid
       primary, the login gate's own "Sign in" shape; Cancel is the neutral
       secondary ahead of it, trailing primary under RTL too). -->
  <dialog class="dialog" id="db-logout-dialog" aria-labelledby="db-logout-title">
    <form class="modal db-logout-modal" method="dialog">
      <!-- S233 (the owner's ask — every modal carries a close on its top right):
           the title rides a row spread with the corner ✕ on the inline end —
           the Cancel button's twin (the controller's busy guard holds: an
           in-flight sign-out cannot be dropped from the corner either). -->
      <div class="row spread"><h2 id="db-logout-title" data-i18n="nav.signout">Sign out</h2>
      <button type="button" class="ghost" id="db-logout-x" data-i18n-aria-label="common.close" aria-label="Close">✕</button></div>
      <p class="small muted" id="db-logout-body">Your boards live safe on the Hibana cloud — sign in again any time to load them back.</p>
      <p id="db-logout-error" class="error" role="alert" hidden></p>
      <div class="db-logout-actions">
        <button type="button" class="btn ghost small" id="db-logout-cancel" data-i18n="common.cancel">Cancel</button>
        <button type="button" id="db-logout-confirm" data-i18n="nav.signout">Sign out</button>
      </div>
    </form>
  </dialog>`,
  },
  {
    // Generated-line anchor: the theme round emitted the toggle line above;
    // the sync round then inserted its CTA at the Labels line, so at this
    // op's turn the row reads Sprints | Labels | Sync | theme and this insert
    // appends the account zone at the END: Sprints | Labels | Sync | theme |
    // Log out (FA/RTL mirrors the whole row — Log out lands leftmost).
    name: 'insert the #db-logout-button toolbar button after the theme toggle (the row-end account zone)',
    cite: "v0.1.9 (the owner ask: 'option of logout and enter with a new account'); the pin's own nav.signout key — a VISIBLE LABELED ghost (the S220 lesson: a bare icon at the row's edge reads as nothing), twin metrics with Sprints/Labels/Sync",
    anchor: `<button type="button" class="btn ghost small" id="db-theme-toggle" data-theme-toggle aria-label="Toggle theme" data-i18n-aria-label="nav.themeHint"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg></button>`,
    insert: `      <!-- v0.1.9 (the owner ask: "It must also have option of logout and enter
           with a new account"): the toolbar's account zone — a LABELED ghost
           Log out button at the row's end (after the theme toggle), the
           pin's own nav.signout key (EN 'Sign out' / FA 'خروج'), the
           log-out glyph + the label at the same twin metrics as Sprints and
           Labels (desktop-logout.css). Ghost on purpose: account actions are
           not CTAs — Sync stays the ONE colored action in the row. Clicking
           opens the confirm dialog (#db-logout-dialog — a sign-out is never
           accidental); js/desktop-logout.js owns the flow through the Go
           Logout binding, and the reload lands the user on the login card,
           where entering a new account boots its kanban. -->
      <button type="button" class="btn ghost small" id="db-logout-button" aria-label="Sign out" data-i18n-aria-label="nav.signout" title="Sign out" data-i18n-title="nav.signout"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/></svg><span id="db-logout-btn-label" data-i18n="nav.signout">Sign out</span></button>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.11 additions — the new-project round (the owner ask: "Add ability to
// define a new project, and get a kanban for it as well. this project then will
// be updated in hibana's cloudflare as a new project."). The desktop could OPEN
// boards but never CREATE their projects — every project came from the web app.
// The round closes the gap with a LIVE cloud create, the web API's own
// idempotent POST /api/projects (routes/projects/index.ts:389 @ pin): the
// controller (DESKTOP_NEWPROJECT_JS below) mints a client UUID v4, POSTs
// {id, title, description?, status:'planning'} through window.hibanaFetch —
// the shim's fetch seam into the bridge's ONE Request transport (the Go
// client stamps the Origin + the session cookie; the T6 write gate passes) —
// and on the 201 {ok,id} / 200 {ok,duplicate} resolve deep-links the island's
// OWN /kanban?project=<id> boot, which loads the fresh board (B().load → GET
// /api/projects/:id/devboard → the empty columns render — the kanban for the
// new project) and records it as the last-used board (the island's OWN
// recordBoard; this round touches NO storage).
//
// status:'planning' — the FIRST ACTIVE stage, NOT the createProjectSchema's
// 'spark' default: the switcher's list (GET /api/projects?sort=recent, the
// seam's site 9) EXCLUDES sparks (routes/projects/index.ts:66), so a spark
// would never appear in the very switcher it was created from; 'planning'
// lands in the list AND owns its kanban. The stage stays editable on the web.
//
// THREE entry points, all in the controller: (1) the switcher popup's
// "New project" row — board-page.js builds the popup lazily at RUNTIME
// (openSwitch), so the row is injected via MutationObserver the moment the
// popup is born, riding the pin's own .db-switch-row grammar (devboard.css)
// + the pin's own cmdk.newProject label (EN 'New project' / FA 'پروژهٔ جدید');
// (2) the popup's dead "All projects →" link (/projects.html — board-page.js
// :371, a web page the embedded server does not serve) is HIDDEN by
// css/desktop-newproject.css — on the desktop the switcher list IS the
// projects page, and the New project row replaces the dead link; (3) the
// remaining /projects.html links (the no-projects empty state's "Go to
// projects" CTA, board-page.js:466; the fail state, :920) are click-
// intercepted into the dialog by the controller's document delegation.
//
// OFFLINE HONESTY (G10's stale-claim correction, the M3 warts round — false
// since S17): the create rides Lane B through the router (the island's own
// hibanaFetch seam) — offline it lands in the local write core + the outbox's
// project.create entity (internal/store/write_kanban2.go — the same-tx queue),
// and the Sync engine ships it; the dialog's unreachable line is the belt for
// the non-Lane-B failure shapes only. A 401 opens the login card (the bridge's
// own NotifyAuthLost fires Go-side) plus the session line here; the user
// re-signs in and retries.
//
// The dialog rides the WEB'S OWN native dialog system (dialog.dialog + .modal
// — components.css: theme-aware + RTL-native for free), the sync/logout
// modals' own grammar; every label rides the PIN'S OWN dictionaries
// (cmdk.newProject / sparks.title / sparks.description / cat.quickAdd /
// common.cancel — EN+FA @ pin) via data-i18n; only the body copy + the failure
// lines are the controller's own EN/FA pair.
// ---------------------------------------------------------------------------
const HTML_NEWPROJECT_OPS = [
  {
    name: 'insert /css/desktop-newproject.css after the logout sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.11 (the new-project round); the dialog + the switcher row + the dead-link hide — desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-logout.css?v=1">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-newproject.css?v=1">`,
  },
  {
    name: 'insert /js/desktop-newproject.js after desktop-logout.js',
    cite: 'v0.1.11; the new-project controller — blocking, after the sign-out controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-logout.js"></script>`,
    insert: `<script src="/js/desktop-newproject.js"></script>`,
  },
  {
    // Generated-element anchor (the S217/S219 pattern): BOTH prior dialogs were
    // spliced in as SINGLE multi-line elements, so a bare '</dialog>' anchor now
    // matches TWO elements and must fail — the logout dialog's OWN confirm id
    // is unique, and inserting after ITS element lands the create dialog right
    // after the sign-out modal in the body chain.
    name: 'insert the #db-newproject-dialog markup after the logout dialog',
    cite: "v0.1.11; the WEB'S OWN native dialog system (dialog.dialog + .modal — components.css), the sync/logout modals' own grammar",
    anchor: `id="db-logout-confirm"`,
    insert: `  <!-- The new-project modal (v0.1.11 — the owner ask: "Add ability to
       define a new project, and get a kanban for it as well. this project then
       will be updated in hibana's cloudflare as a new project."). GENERATED by
       sync-island.mjs — never hand-edit. The WEB'S OWN native dialog
       (dialog.dialog + .modal, components.css — theme-aware + RTL-native for
       free); js/desktop-newproject.js wires the form to a LIVE cloud create:
       POST /api/projects {id: client UUID, title, description?, status:
       'planning'} through window.hibanaFetch — the shim's fetch seam into the
       bridge's ONE Request transport (the Go client stamps the Origin + the
       session cookie) — the web API's own idempotent-by-client-id contract
       (201 {ok,id} / 200 {ok,duplicate}), so the project EXISTS on the Hibana
       cloud the moment the dialog resolves; then the island's own
       /kanban?project=<id> deep-link boot loads the fresh board — the kanban
       for the new project, recorded as the last-used board by the island's own
       recordBoard. Every label rides the pin's own i18n keys (cmdk.newProject
       / sparks.title / sparks.description / cat.quickAdd / common.cancel); the
       body copy + the failure lines are the controller's own EN/FA pair.
       Create is the BARE <button> (the S186 CTA grammar); status:'planning'
       because the switcher's list excludes sparks (a spark would vanish from
       the very switcher it was created from). -->
  <dialog class="dialog" id="db-newproject-dialog" aria-labelledby="db-newproject-title">
    <form class="modal db-newproject-modal" id="db-newproject-form" method="dialog" novalidate>
      <!-- S233 (the owner's ask — every modal carries a close on its top right):
           the title rides a row spread with the corner ✕ on the inline end —
           the Cancel button's twin through delegation (the controller's busy
           guard holds: an in-flight create is never dropped from the corner). -->
      <div class="row spread"><h2 id="db-newproject-title" data-i18n="cmdk.newProject">New project</h2>
      <button type="button" class="ghost" id="db-newproject-x" data-i18n-aria-label="common.close" aria-label="Close">✕</button></div>
      <p class="small muted" id="db-newproject-body">Name the project — it is created on the Hibana cloud (hibana.ir) and its Kanban board opens right here.</p>
      <label><span data-i18n="sparks.title">Title</span>
        <input type="text" id="db-newproject-title-input" maxlength="200" autocomplete="off" spellcheck="false" dir="auto" required></label>
      <label><span data-i18n="sparks.description">Description</span>
        <textarea id="db-newproject-description" maxlength="2000" rows="3" dir="auto"></textarea></label>
      <p id="db-newproject-error" class="error" role="alert" hidden></p>
      <div class="db-newproject-actions">
        <button type="button" class="btn ghost small" id="db-newproject-cancel" data-i18n="common.cancel">Cancel</button>
        <button type="button" id="db-newproject-create" data-i18n="cat.quickAdd">Create</button>
      </div>
    </form>
  </dialog>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.12 additions — the refresh round (the owner ask: "I tried
// something, deleted something from hibana, clicked sync on the app, but it
// didn't got deleted. it seems we need a refresh button"). The ROOT CAUSE the
// owner hit: the sync round DOES pull the boards (deletions included) into
// the Go MIRROR — but the island's own DOM kept the boot-time render, so the
// kanban on screen never re-fetched after a green sync: a task deleted on
// hibana.ir stayed visible until a manual restart. The round closes it on
// BOTH surfaces:
//
//   1. THE REFRESH BUTTON — a LABELED ghost pill right after the Sync CTA
//      (Sprints | Labels | Sync | Refresh | theme | Log out): clicking it
//      re-boots the island (location.reload — board-page.js pushState'd
//      ?project=, so a refresh re-enters the SAME board) and the boot
//      fetches ride the bridge's ALWAYS-FRESH interactive transport
//      (bindings.go RequestFresh — never the conditional poll), so the
//      cloud's truth — the deletion included — paints. The
//      always-there affordance the owner asked for.
//
//   2. THE SYNC ROUND'S OWN REFLEX — the round outcome now carries `pulled`
//      (the boards whose pull was a live 200 — the mirror rows that MOVED),
//      desktop-sync.js paints it in the ok panel ("2 board(s) updated from
//      the cloud — the board shows them when you close this."), and when
//      the modal closes (Done or Esc — both fire the native close event)
//      the island reloads, so the pulled deletions reach the VISIBLE board
//      — the exact gap "clicked sync, but it didn't got deleted". pulled=0
//      (all 304s — nothing changed server-side) reloads NOTHING: the screen
//      was already the truth.
//
// Go-side companions (this round's other half, main repo): SyncOnce now
// TOMBSTONES a mirror row whose board answered the web's gone state (404 —
// store.MarkProjectGone), so a project deleted on hibana.ir stops counting
// as live in the modal's own success line and stops being re-polled every
// round; the list pull owns resurrection (a fresh list row clears the
// tombstone via the upsert's excluded.deleted_at overwrite).
// ---------------------------------------------------------------------------
const HTML_REFRESH_OPS = [
  {
    name: 'insert /css/desktop-refresh.css after the newproject sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.12 (the refresh round); the toolbar Refresh button + the busy spin — desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-newproject.css?v=1">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-refresh.css?v=1">`,
  },
  {
    name: 'insert /js/desktop-refresh.js after desktop-newproject.js',
    cite: 'v0.1.12; the refresh controller — blocking, after the new-project controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-newproject.js"></script>`,
    insert: `<script src="/js/desktop-refresh.js"></script>`,
  },
  {
    // Generated-line anchor: the sync round emitted the CTA line above; at
    // this op's turn exactly ONE line carries the sync button's own class+id
    // pair, so the Refresh pill lands right after it:
    // Sprints | Labels | Sync | Refresh | theme | Log out (FA/RTL mirrors
    // the whole row — Refresh lands between Sync and theme under RTL too).
    name: 'insert the #db-refresh-button toolbar button right after the Sync CTA (v0.1.12: the pull-to-screen affordance)',
    cite: "v0.1.12 (the owner ask: 'I tried something, deleted something from hibana, clicked sync on the app, but it didn't got deleted. it seems we need a refresh button'); a VISIBLE, LABELED ghost (the S220 lesson + the row's grammar: Sync stays the ONE colored action), twin metrics with Sprints/Labels/Sync/Log out",
    anchor: `class="small db-sync-cta" id="db-sync-button"`,
    insert: `      <!-- v0.1.12 (the owner ask: "I tried something, deleted something
           from hibana, clicked sync on the app, but it didn't got deleted.
           it seems we need a refresh button"): the toolbar's Refresh button —
           the pull-to-screen affordance right after the Sync CTA. The sync
           round pulls the boards into the Go MIRROR, but the island's own
           DOM kept the boot-time render, so a deletion made on hibana.ir
           stayed on screen even after a green sync; clicking Refresh
           re-boots the island (board-page.js pushState'd ?project= — the
           refresh re-enters the SAME board) and the boot fetches ride the
           bridge's always-fresh interactive transport, so the cloud's truth
           — the deletion included — paints. Ghost on purpose (Sync stays
           the ONE colored action in the row); js/desktop-refresh.js owns
           the click + the EN/FA label; desktop-sync.js grew the same reflex
           for the sync round itself (an ok round that pulled boards
           reloads the board when the modal closes). -->
      <button type="button" class="btn ghost small" id="db-refresh-button" aria-label="Refresh board" title="Refresh board"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M23 4v6h-6"/><path d="M1 20v-6h6"/><path d="M3.5 9a9 9 0 0 1 14.9-3.4L23 10M1 14l4.6 4.4A9 9 0 0 0 20.5 15"/></svg><span id="db-refresh-btn-label">Refresh</span></button>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.14 additions — THE AUTO-UPDATE ROUND (the owner ask: "Add an auto
// update for the app. when the new version releases in the github, app syncs
// with the internet and github, and if new version, whether portable or
// installer released, show a button for update. it must update from github
// and replace without losing data or needing user to re login."). The Go
// half (internal/update + internal/ui/update.go + main.go's updateLoop)
// checks github.com/assadigit/hibana-desktop/releases/latest every boot +
// every 2 hours against the -X stamped main.Version, downloads the release's
// own asset (the portable zip preferred — the self-replace; the NSIS
// installer the fallback — "whether portable or installer released"),
// verifies BOTH the asset hash AND (for the zip) the embedded hibana.exe
// hash against the release's own checksums.txt, and swaps the exe via a
// DETACHED PowerShell helper that waits for the app to exit — the data dir
// (session.bin + mirror.db — the never-mix rule) is never on the replace
// path, so the relaunched exe boots straight back into the board: no
// re-login, nothing lost.
//
// THE ISLAND HALF here: a LABELED Update pill that is HIDDEN until the
// hibana:update-available event says a newer release exists (right after
// Refresh — the row: Sprints | Labels | Sync | Refresh | Update | theme |
// Log out), the web's own native dialog grammar for the update modal
// (version line + kind/size + the progress bar + the restarting panel),
// js/desktop-update.js as the controller (EventsOn the two update events +
// the ApplyUpdate binding at click time), and css/desktop-update.css for
// the pill's solid --ok green (the ONE colored grammar distinct from Sync's
// teal CTA — an update is the row's "good news" action) + the bar + the
// reduced-motion discipline.
// ---------------------------------------------------------------------------
const HTML_UPDATE_OPS = [
  {
    name: 'insert /css/desktop-update.css after the refresh sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.14 (the auto-update round); the toolbar Update pill + the modal progress bar — desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-refresh.css?v=1">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-update.css?v=1">`,
  },
  {
    name: 'insert /js/desktop-update.js after desktop-refresh.js',
    cite: 'v0.1.14; the update controller — blocking, after the refresh controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-refresh.js"></script>`,
    insert: `<script src="/js/desktop-update.js"></script>`,
  },
  {
    // Generated-element anchor (the S217/S219/S223 pattern): the newproject
    // dialog was spliced in as ONE multi-line element carrying its own
    // create-button id — unique, so inserting after that ELEMENT lands the
    // update dialog right after the newproject modal in the body chain.
    name: 'insert the #db-update-dialog markup after the newproject dialog',
    cite: "v0.1.14; the WEB'S OWN native dialog system (dialog.dialog + .modal — components.css) + the sync panel's own .db-sync-panel grammar (class-reused, kind-styled)",
    anchor: `id="db-newproject-create"`,
    insert: `  <!-- The auto-update modal (v0.1.14 — the owner ask: "Add an auto update
       for the app. when the new version releases in the github, app syncs
       with the internet and github, and if new version, whether portable or
       installer released, show a button for update. it must update from
       github and replace without losing data or needing user to re login.").
       GENERATED by sync-island.mjs — never hand-edit. The WEB'S OWN native
       dialog (dialog.dialog + .modal, components.css — theme-aware +
       RTL-native for free); js/desktop-update.js wires the toolbar's
       #db-update-button (HIDDEN until the Go shell's updateLoop finds a
       newer github release — hibana:update-available) and the modal's
       "Update now" to the Go ApplyUpdate binding (internal/ui update.go:
       updater.Prepare downloads + verifies the asset against the release's
       own checksums.txt — the zip's embedded hibana.exe too — then
       updater.Apply spawns the DETACHED helper that waits for this process
       to exit, swaps the exe, relaunches it; the app quits ~1.5s after the
       {ok:true} resolve so this restarting panel is on screen when the
       window goes). The DATA dir (session.bin + mirror.db) is never on the
       replace path — the relaunched exe boots straight back into the board,
       no re-login. The progress bar rides the live hibana:update-progress
       events {stage,received,total,pct}; the panel reuses the sync modal's
       own .db-sync-panel grammar. -->
  <dialog class="dialog" id="db-update-dialog" aria-labelledby="db-update-title">
    <form class="modal db-update-modal" method="dialog">
      <!-- S233 (the owner's ask — every modal carries a close on its top right):
           the title rides a row spread with the corner ✕ on the inline end —
           the Later button's twin (a plain dlg.close(); the apply, once
           started, runs Go-side to the swap regardless). -->
      <div class="row spread"><h2 id="db-update-title">A new version is available</h2>
      <button type="button" class="ghost" id="db-update-x" data-i18n-aria-label="common.close" aria-label="Close">✕</button></div>
      <p id="db-update-version">Hibana 0.1.13 → 0.1.14</p>
      <p class="small muted" id="db-update-kind">Portable update — 7.6 MB from GitHub</p>
      <p class="small muted" id="db-update-body">Your boards and your sign-in stay exactly as they are — Hibana just restarts into the new version.</p>
      <div class="db-update-progress" id="db-update-progress" data-stage="download" hidden>
        <div class="db-update-bar"><span class="db-update-fill" id="db-update-fill"></span></div>
        <span class="db-update-note" id="db-update-note">Downloading — 0%</span>
      </div>
      <div class="db-sync-panel" id="db-update-panel" data-kind="ok" hidden>
        <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6L9 17l-5-5"/></svg>
        <div><strong id="db-update-panel-title">Update ready — restarting…</strong><p class="small muted" id="db-update-panel-body"></p></div>
      </div>
      <p id="db-update-error" class="error" role="alert" hidden></p>
      <!-- v0.1.19 (the owner ask: "auto-open release page when an apply
           fails"): the Go bridge opens the release's human page in the
           system browser on EVERY failed apply verdict and flags the
           resolve {pageOpened:true}; this line says so — and only shows
           when the flag is true, so a machine where the open could not
           happen never claims a page nobody saw. -->
      <p class="small muted" id="db-update-fallback" hidden></p>
      <div class="db-sync-actions">
        <button type="button" class="btn ghost small" id="db-update-later">Later</button>
        <button type="button" id="db-update-go">Update now</button>
      </div>
    </form>
  </dialog>`,
  },
  {
    // Generated-line anchor: the refresh round emitted the Refresh pill as
    // its own element carrying the unique class+id pair, so the Update pill
    // lands right after it: Sprints | Labels | Sync | Refresh | Update |
    // theme | Log out (FA/RTL mirrors the whole row — Update sits between
    // Refresh and theme under RTL too).
    name: 'insert the #db-update-button toolbar button right after the Refresh pill (v0.1.14: the auto-update affordance)',
    cite: "v0.1.14 (the owner ask: 'if new version, whether portable or installer released, show a button for update'); a VISIBLE, LABELED solid-green pill that is HIDDEN until a newer GitHub release exists (the hibana:update-available event removes the hidden attr), twin metrics with Sprints/Labels/Sync/Refresh",
    anchor: `class="btn ghost small" id="db-refresh-button"`,
    insert: `      <!-- v0.1.14 (the owner ask: "Add an auto update for the app. when
           the new version releases in the github, app syncs with the
           internet and github, and if new version, whether portable or
           installer released, show a button for update"): the toolbar's
           Update pill — HIDDEN at boot (no update = no button, the honest
           default), revealed by js/desktop-update.js the moment the Go
           shell's updateLoop finds a newer release (the hibana:update-
           available event). Solid GREEN (--ok — the island's own success
           grammar; light theme #1f7a34 with white ink, claude-dark olive
           #9BA77A with dark ink) so it reads as the row's good news, at the
           same twin metrics as Sprints/Labels/Sync/Refresh; the up-arrow
           glyph + the desktop-owned EN 'Update' / FA 'نسخهٔ جدید' label.
           Clicking opens #db-update-dialog, whose "Update now" rides the Go
           ApplyUpdate binding — the download is verified against the
           release's own checksums.txt, the exe swap waits for the app to
           quit (a detached helper), and the relaunched exe boots straight
           back into the board: the data dir (session + mirror) is never on
           the replace path — no re-login, nothing lost. -->
      <button type="button" class="small db-update-cta" id="db-update-button" hidden aria-label="Update Hibana now" title="Update Hibana now"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 19V5M5 12l7-7 7 7"/></svg><span id="db-update-btn-label">Update</span></button>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.17 additions — THE SETTINGS PAGE (the owner ask 2026-10-26: "Plan
// for a settings page for hibana's desktop" with exactly four sections, in
// the owner's order: 1. Sync 2. Update app — "check the latest release of
// github, if there were newer version. update." 3. Login/logout 4. fa/en and
// dark mode/light mode; docs/SETTINGS-PAGE-PLAN.md). A COMPOSITION round:
// three of the four sections are surface work over LIVE, proven rounds (the
// sync modal, the auto-update modal, the logout confirm, SetTheme), and only
// language (fa/en) is a genuinely new capability — the Go SetLanguage
// binding (internal/ui/settings.go), which PATCHes /api/settings through
// the same session/Origin machinery, un-stales the a.me snapshot under the
// same mutex AuthState reads, and emits hibana:lang; the serve-time
// <html lang dir> stamping (InjectShellState's new lang param) kills the FA
// first-paint flash every FA boot had since v0.1.0.
//
// THE SURFACE: one native <dialog> (#db-settings-dialog, the dialog-wide
// grammar — the web's own settings page compressed into the app's modal
// vocabulary) opened from the toolbar's gear (#db-settings-button, a ghost
// icon button in the account zone after the theme toggle and before Sign
// out: Sprints | Labels | Sync | Refresh | Update | theme | ⚙ | Log out).
// The title rides the pin's own nav.settings key; Sign out rides
// nav.signout; everything else is the controller's own EN/FA pair (the
// desktop-update.js STR pattern). Sections delegate: Sync now / Update now /
// Sign out are programmatic clicks on the PROVEN toolbar buttons (zero new
// flows — the settings sheet closes itself first so the modals never
// stack); Check for updates is the bound CheckForUpdates verdict; the theme
// segmented control rides SetTheme (the tray's full 3-state vocabulary);
// the language segmented control rides SetLanguage → the live chrome flip →
// the ~700ms reload reflex (i18n.js's dynamic-markup law makes a live-only
// flip dishonest — the board would stay in the old language).
// ---------------------------------------------------------------------------
const HTML_SETTINGS_OPS = [
  {
    name: 'insert /css/desktop-settings.css after the update sheet (rtl.css stays the last ISLAND /css/ sheet)',
    cite: 'v0.1.17 (the settings round); the gear button + the four-section sheet — desktop-owned styles',
    anchor: `  <link rel="stylesheet" href="/css/desktop-update.css?v=1">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-settings.css?v=2">`,
  },
  {
    name: 'insert /js/desktop-settings.js after desktop-update.js',
    cite: 'v0.1.17; the settings controller — blocking, after the update controller, before the deferred board scripts',
    anchor: `<script src="/js/desktop-update.js"></script>`,
    insert: `<script src="/js/desktop-settings.js"></script>`,
  },
  {
    // Generated-element anchor (the S217/S219/S223/S225 pattern): the update
    // dialog was spliced in as ONE multi-line element carrying its own
    // action-button id — unique, so inserting after that ELEMENT lands the
    // settings dialog right after the update modal in the body chain.
    name: 'insert the #db-settings-dialog markup after the update dialog',
    cite: "v0.1.17; the WEB'S OWN wide-dialog grammar (dialog.dialog dialog-wide + .modal — components.css), the owner's four sections in order",
    anchor: `id="db-update-go"`,
    insert: `  <!-- The settings page (v0.1.17 — the owner ask: "Plan for a settings
       page for hibana's desktop" with four sections: 1. Sync 2. Update app
       3. Login/logout 4. fa/en + dark mode/light mode). GENERATED by
       sync-island.mjs — never hand-edit. A COMPOSITION round: one WIDE
       native dialog (dialog.dialog dialog-wide + .modal, components.css —
       theme-aware + RTL-native for free) opened from the toolbar's gear
       (#db-settings-button — the account zone between the theme toggle and
       Sign out). Sync now / Update now / Sign out DELEGATE to the proven
       toolbar buttons' flows (js/desktop-settings.js closes this sheet
       first, then clicks #db-sync-button / #db-update-button /
       #db-logout-button — the modals never stack, zero new rounds);
       Check for updates rides the bound CheckForUpdates verdict (the
       auto-update loop keeps checking boot + 2h untouched — this row is
       the manual trigger + the idle-time surface the owner asked for);
       v0.1.18 adds the GitHub-access row (SetGithubToken /
       GithubTokenState — an optional PAT stored Go-side in the DATA dir
       riding every release request as a Bearer header: anonymous stays the
       default, a private flip keeps updating, and the shared-IP 60/hr
       budget lifts to 5000/hr);
       the theme segmented control rides SetTheme (the tray's full
       light | claude-dark | system vocabulary — an upgrade over the
       toolbar's binary flip, which stays as the quick flip); the language
       segmented control rides the ONE new Go binding, SetLanguage
       (internal/ui settings.go: PATCH /api/settings {language_pref} →
       the a.me snapshot un-stales → hibana:lang), then flips the chrome
       live (html[lang]/dir + hibanaI18n.apply()) and reloads after ~700ms
       so the BOARD re-renders in the new language. The title rides the
       pin's own nav.settings key; Sign out + the gear's aria ride
       nav.signout / nav.settings; the rest is the controller's own
       EN/FA pair. The Go shell serves this document with lang/dir/
       data-desktop-lang stamped from the live session (InjectShellState)
       — an FA account paints FA/RTL at the FIRST frame, and the
       post-flip reload is seamless. -->
  <dialog class="dialog dialog-wide" id="db-settings-dialog" aria-labelledby="db-settings-title">
    <form class="modal db-settings-modal" method="dialog">
      <!-- S233 (the owner's ask, with THIS sheet's screenshot: "Make sure all
           modals, like the screenshot, which is settings, have close button on
           top right."): the title rides a row spread with the corner ✕ on the
           inline end — the Done button's twin (a plain dlg.close(); the gear
           re-opens it any time). -->
      <div class="row spread"><h2 id="db-settings-title" data-i18n="nav.settings">Settings</h2>
      <button type="button" class="ghost" id="db-settings-x" data-i18n-aria-label="common.close" aria-label="Close">✕</button></div>

      <!-- 1. SYNC (the owner's first section): the copy names the cadence,
           the CTA delegates to the proven round. -->
      <section class="db-settings-section">
        <h3 class="db-settings-heading" id="db-settings-sync-heading">Sync</h3>
        <p class="small muted" id="db-settings-sync-body">Boards sync on launch and every 5 minutes. A manual round uploads local changes first, then pulls the cloud's truth.</p>
        <div class="db-settings-actions">
          <button type="button" class="btn small" id="db-settings-sync-now"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 3v14"/><path d="M4.5 6.5 8 3l3.5 3.5"/><path d="M16 21V7"/><path d="M12.5 17.5 16 21l3.5-3.5"/></svg><span id="db-settings-sync-now-label">Sync now</span></button>
        </div>
        <!-- M4 (offline-1to1 Phase 1, D-02): the cadence row — "Auto-sync every
             N minutes", 1-60, default 5 (§7 S7's own number). The input seeds
             from the persisted meta row through SyncCadence; a change saves
             through SetSyncCadence (the Go side re-validates the range,
             persists the sync.pull_every_minutes row, and WAKES the sync
             loop — the new cadence takes effect without a restart). No sync
             hotkey (D-02: the capture hotkeys own the global combos). -->
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-cadence-label">Auto-sync every</span>
          <div class="db-settings-cadence">
            <input type="number" id="db-settings-cadence-input" min="1" max="60" step="1" value="5" inputmode="numeric" autocomplete="off" aria-label="Auto-sync every N minutes" dir="ltr" />
            <span class="small muted" id="db-settings-cadence-unit">minutes</span>
          </div>
        </div>
        <p class="small muted" id="db-settings-cadence-status" role="status"></p>
        <p id="db-settings-cadence-error" class="error" role="alert" hidden></p>
      </section>

      <!-- 2. UPDATE APP (the owner's second section — "check the latest
           release of github, if there were newer version. update."): the
           version line from AppInfo, the manual check verdict, the
           Update-now delegation to the proven update modal, and (v0.1.18)
           the GitHub-access row — the owner ask: "hibana desktop might be
           a private repo so in setting, add a github credentials so it can
           connect to the private repo". -->
      <section class="db-settings-section">
        <h3 class="db-settings-heading" id="db-settings-update-heading">Update app</h3>
        <p class="db-settings-version" id="db-settings-version">Hibana — island unpinned</p>
        <p class="small muted" id="db-settings-update-status"></p>
        <p id="db-settings-update-error" class="error" role="alert" hidden></p>
        <div class="db-settings-actions">
          <button type="button" class="btn ghost small" id="db-settings-check"><span id="db-settings-check-label">Check for updates</span></button>
          <button type="button" class="small db-update-cta" id="db-settings-update-now" hidden><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 19V5M5 12l7-7 7 7"/></svg><span id="db-settings-update-now-label">Update now</span></button>
        </div>
        <!-- v0.1.18: the GitHub-access row — a PAT the Go shell stores in
             the DATA dir (github-token, 0600) and attaches to every
             release check + asset download + checksums fetch as a Bearer
             header. Anonymous stays the DEFAULT (the repo is public); the
             token covers the private flip + the 60/hr → 5000/hr rate
             budget. The value crosses the bridge ONCE (SetGithubToken —
             the login password's discipline; Enter in the field saves,
             never submits the dialog form); only the ghp_…ABCD hint ever
             crosses back (GithubTokenState). A saved token immediately
             re-checks (js/desktop-settings.js clicks #db-settings-check)
             — the owner's connect-now ask. v0.1.19 adds the TEST button
             (the owner ask: "Yes add a test connection"): one cheap
             GET /repos/<repo> through the Go TestGithubConnection binding —
             with the field's value when one is typed, else the stored
             token, else the honest anonymous round — and NOTHING is
             written: the verdict tells the row whether the next check
             will see the repository before anything is saved or spent. -->
        <div class="db-settings-row db-settings-token-row">
          <span class="db-settings-row-label" id="db-settings-token-label">GitHub access</span>
          <div class="db-settings-token">
            <input type="password" id="db-settings-token-input" autocomplete="off" spellcheck="false" placeholder="ghp_… (optional)" aria-label="GitHub personal access token" />
            <button type="button" class="btn ghost small" id="db-settings-token-test"><span id="db-settings-token-test-label">Test</span></button>
            <button type="button" class="btn ghost small" id="db-settings-token-save"><span id="db-settings-token-save-label">Save</span></button>
            <button type="button" class="btn ghost small" id="db-settings-token-clear" hidden><span id="db-settings-token-clear-label">Remove</span></button>
          </div>
        </div>
        <p class="small muted" id="db-settings-token-status"></p>
        <p id="db-settings-token-error" class="error" role="alert" hidden></p>
      </section>

      <!-- 3. ACCOUNT (the owner's third section): the identity from
           AuthState, the sign-out delegation to the proven confirm.
           S267 M3 — the INVITE block (web parity, the owner's standing
           rule): an email input + Send invite, and Generate invite code
           with a copy button. Rides hibanaFetch through the existing
           bridge (any /api/ path passes — bindings.go:488-490, NO Go
           change); every label rides the PIN'S OWN dictionary keys (they
           shipped with the web dicts wholesale: settings.invites /
           settings.sendInvite / settings.generateInvite /
           settings.inviteSent / settings.inviteFailed /
           settings.inviteEmailRequired / settings.inviteCopied +
           auth.inviteCode); the one key the pin predates —
           settings.copyCode — is inserted into BOTH dict copies by the
           patch step below (drops out naturally at the next re-pin). -->
      <section class="db-settings-section">
        <h3 class="db-settings-heading" id="db-settings-account-heading">Account</h3>
        <p class="db-settings-account" id="db-settings-account"></p>
        <p class="small muted" id="db-settings-account-body">Your boards live safe on the Hibana cloud — sign in again any time.</p>
        <div class="db-settings-invite">
          <h4 class="db-settings-invite-heading" id="db-settings-invite-heading" data-i18n="settings.invites">Invites</h4>
          <div class="db-settings-invite-email">
            <input type="email" id="db-settings-invite-email" placeholder="friend@example.com" aria-label="Invite email" autocomplete="off" spellcheck="false" />
            <button type="button" class="btn ghost small" id="db-settings-invite-send" data-i18n="settings.sendInvite">Send invite</button>
          </div>
          <div class="db-settings-invite-code-row" id="db-settings-invite-code-row" hidden>
            <code id="db-settings-invite-code"></code>
            <button type="button" class="btn ghost small" id="db-settings-invite-copy" data-i18n="settings.copyCode">Copy code</button>
          </div>
          <button type="button" class="btn ghost small" id="db-settings-invite-generate" data-i18n="settings.generateInvite">Generate invite code</button>
          <p class="small muted" id="db-settings-invite-status"></p>
          <p id="db-settings-invite-error" class="error" role="alert" hidden></p>
        </div>
        <div class="db-settings-actions">
          <button type="button" class="btn ghost small" id="db-settings-signout" data-i18n="nav.signout">Sign out</button>
        </div>
      </section>

      <!-- 4. APPEARANCE (the owner's fourth section — "fa/en and dark mode/
           light mode"): the two segmented controls, label column + control
           column. Language = the round's one NEW capability (SetLanguage);
           Theme = the tray's full 3-state vocabulary through SetTheme. -->
      <section class="db-settings-section">
        <h3 class="db-settings-heading" id="db-settings-appearance-heading">Appearance</h3>
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-lang-label">Language</span>
          <div class="db-settings-seg" id="db-settings-lang-seg" role="group" aria-labelledby="db-settings-lang-label">
            <button type="button" class="db-settings-seg-btn" id="db-settings-lang-en" data-seg-lang="en" aria-pressed="false">English</button>
            <button type="button" class="db-settings-seg-btn" id="db-settings-lang-fa" data-seg-lang="fa" aria-pressed="false">فارسی</button>
          </div>
        </div>
        <!-- M5 (G4/D-04): the standing "will sync" note — painted at sheet
             open from the Go LanguagePending read (the meta row's own truth)
             and cleared live by the flush's hibana:lang {synced:true} emit. -->
        <p class="small muted" id="db-settings-lang-pending" hidden></p>
        <p id="db-settings-lang-error" class="error" role="alert" hidden></p>
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-theme-label">Theme</span>
          <div class="db-settings-seg" id="db-settings-theme-seg" role="group" aria-labelledby="db-settings-theme-label">
            <button type="button" class="db-settings-seg-btn" id="db-settings-theme-light" data-seg-theme="light" aria-pressed="false">Light</button>
            <button type="button" class="db-settings-seg-btn" id="db-settings-theme-claude-dark" data-seg-theme="claude-dark" aria-pressed="false">Dark</button>
            <button type="button" class="db-settings-seg-btn" id="db-settings-theme-system" data-seg-theme="system" aria-pressed="false">System</button>
          </div>
        </div>
        <!-- S237 (Focus Mode): the board's focus toggle — the SAME localStorage key the
             web settings page writes (hibana-focus-mode = 'on'|'off', default off — two
             codebases, one switch). PURE client pref, no Go binding: the controller
             writes the key + dispatches hibana:focus-mode, and the board controller's
             own listener re-renders the five lane heads LIVE (the head buttons appear/
             disappear without a reload). On: each lane header grows a focus button
             (blur the other four lanes) + an enlarge button (the lane as a centered
             sheet with a quick-add); F/[/]/Esc join the keyboard layer. -->
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-focus-label">Focus mode</span>
          <div class="db-settings-seg" id="db-settings-focus-seg" role="group" aria-labelledby="db-settings-focus-label">
            <button type="button" class="db-settings-seg-btn" id="db-settings-focus-on" data-seg-focus="on" aria-pressed="false">On</button>
            <button type="button" class="db-settings-seg-btn" id="db-settings-focus-off" data-seg-focus="off" aria-pressed="true">Off</button>
          </div>
        </div>
        <p class="small muted" id="db-settings-focus-hint">Adds focus and enlarge controls to each board column.</p>
        <!-- WEB-14 (the typing-sounds round's twin): the mechanical-keyboard
             pref — the SAME localStorage key the web settings row writes
             ('hibana-typing-sound' = 'off'|'notes'|'everywhere', default off —
             two codebases, one switch). PURE client pref, no Go binding: the
             segment writes the key and calls app.js's own lazy loader
             (window.hibanaTypingSoundEnsure) so the module loads WITHOUT a
             reload; the engine re-reads the key on every keydown, so Off
             silences a loaded module on the very next keystroke. The sample
             button (hidden while Off) plays click → space → enter — the web
             row's own script. Every label rides the PIN'S OWN dictionary keys
             (the S267 invite-row law — the six settings.typingSound* keys
             shipped with the web dictionaries @ 6200fa63), so EN + FA + RTL
             localize for free. -->
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-typing-label" data-i18n="settings.typingSound">Typing sounds</span>
          <div class="db-settings-typing">
            <div class="db-settings-seg" id="db-settings-typing-seg" role="group" aria-labelledby="db-settings-typing-label">
              <button type="button" class="db-settings-seg-btn" id="db-settings-typing-off" data-seg-typing="off" aria-pressed="true" data-i18n="settings.typingSoundOff">Off</button>
              <button type="button" class="db-settings-seg-btn" id="db-settings-typing-notes" data-seg-typing="notes" aria-pressed="false" data-i18n="settings.typingSoundNotes">In notes only</button>
              <button type="button" class="db-settings-seg-btn" id="db-settings-typing-everywhere" data-seg-typing="everywhere" aria-pressed="false" data-i18n="settings.typingSoundEverywhere">Everywhere I type</button>
            </div>
            <button type="button" class="btn ghost small" id="db-settings-typing-test" data-i18n="settings.typingSoundTest" hidden>Play a sample</button>
          </div>
        </div>
        <p class="small muted" id="db-settings-typing-hint" data-i18n="settings.typingSoundHint">Mechanical-keyboard feedback while you type. Off by default; the choice is remembered per device.</p>
      </section>

      <!-- 5. HOTKEYS (S28 — spec §10.1's settings paragraph: "both combos
           editable (press the keys), a Test button, reset to defaults, and
           a plain message if Windows or another app already owns a combo
           (registration failure is never silent). Changing a hotkey
           applies immediately"): one row per combo — the chip IS the
           editor (click → "Press the keys…" → the next modifier+key press
           applies instantly through the SetHotkey binding), Test opens
           the capture window exactly as the hotkey would (the same
           dispatch the OS chain rides), Reset restores the S13 default.
           The chip is dir="ltr" so a Latin combo inside an FA/RTL sheet
           never bidi-scrambles; the never-blank law: a FAILED
           registration keeps the attempted combo in the row beside its
           plain conflict line. -->
      <section class="db-settings-section">
        <h3 class="db-settings-heading" id="db-settings-hotkeys-heading">Hotkeys</h3>
        <p class="small muted" id="db-settings-hotkeys-body">Two global shortcuts — they work while the app runs, including when only the tray icon is visible.</p>
        <p id="db-settings-hotkeys-offline" class="error" role="alert" hidden></p>
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-hotkey-label-quick_capture">Quick capture</span>
          <div class="db-settings-hotkey">
            <button type="button" class="btn ghost small db-settings-hotkey-combo" id="db-settings-hotkey-combo-quick_capture" data-hotkey-action="quick_capture" dir="ltr">Ctrl+Alt+H</button>
            <button type="button" class="btn ghost small" id="db-settings-hotkey-test-quick_capture"><span id="db-settings-hotkey-test-label-quick_capture">Test</span></button>
            <button type="button" class="btn ghost small" id="db-settings-hotkey-reset-quick_capture"><span id="db-settings-hotkey-reset-label-quick_capture">Reset</span></button>
          </div>
        </div>
        <div class="db-settings-row">
          <span class="db-settings-row-label" id="db-settings-hotkey-label-sticky_note">New sticky note</span>
          <div class="db-settings-hotkey">
            <button type="button" class="btn ghost small db-settings-hotkey-combo" id="db-settings-hotkey-combo-sticky_note" data-hotkey-action="sticky_note" dir="ltr">Ctrl+Alt+N</button>
            <button type="button" class="btn ghost small" id="db-settings-hotkey-test-sticky_note"><span id="db-settings-hotkey-test-label-sticky_note">Test</span></button>
            <button type="button" class="btn ghost small" id="db-settings-hotkey-reset-sticky_note"><span id="db-settings-hotkey-reset-label-sticky_note">Reset</span></button>
          </div>
        </div>
        <p class="small muted" id="db-settings-hotkeys-status" role="status"></p>
        <p id="db-settings-hotkeys-error" class="error" role="alert" hidden></p>
      </section>

      <div class="db-settings-actions db-settings-footer">
        <button type="button" class="btn small" id="db-settings-done"><span id="db-settings-done-label">Done</span></button>
      </div>
    </form>
  </dialog>`,
  },
  {
    // Generated-element anchor: the theme round emitted the toggle as its
    // own comment+button element (the logout round's own anchor pattern),
    // and the logout button landed right after it. Anchoring at the theme
    // element's unique id inserts the gear AFTER the whole theme element and
    // BEFORE the logout element — the account zone the plan pins:
    // Sprints | Labels | Sync | Refresh | Update | theme | ⚙ Settings | Log out.
    name: 'insert the #db-settings-button toolbar button after the theme toggle (the account zone, before Sign out)',
    cite: "v0.1.17 (the settings page plan §1.2); the pin's own nav.settings key on aria+title — a ghost icon button (chrome, not a CTA: Sync stays the row's one colored action)",
    anchor: `id="db-theme-toggle"`,
    insert: `      <!-- v0.1.17 (the owner ask: "Plan for a settings page for hibana's
           desktop"): the toolbar's settings gear — a ghost icon button in
           the account zone (after the theme toggle, before Sign out). The
           feather settings glyph; the pin's own nav.settings key on
           aria-label + title (EN 'Settings' / FA 'تنظیمات'). Ghost on
           purpose: Settings is chrome, not a CTA — Sync stays the row's ONE
           colored action. Clicking opens #db-settings-dialog, the wide
           native sheet with the owner's four sections (Sync · Update app ·
           Account · Appearance); js/desktop-settings.js owns the flow. -->
      <button type="button" class="btn ghost small" id="db-settings-button" aria-label="Settings" data-i18n-aria-label="nav.settings" title="Settings" data-i18n-title="nav.settings"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg></button>`,
  },
]

// ---------------------------------------------------------------------------
// The v0.1.69 additions — THE HOME-ENTRY ROUND (the owner's report, the day
// after R1: "I tried even Hibana V1.68 only opens Kanban ... I can't access
// the full hibana in windows"). The R1 island is deliberately chrome-less
// (§3.2 strips nav.js — the board never had a rail), and every organic exit
// the board did carry was deliberately intercepted (the /projects.html links
// → the create dialog), so a signed-in user landed on the board with ZERO
// working links to the rest of the app — the full web was embedded and
// proven (the S10 87/87 online battery) but unreachable by mouse. This round
// closes the gap with the smallest honest affordance: a LABELED Dashboard
// link as the toolbar row's FIRST action (the web rail's own first item is
// Dashboard), pointing at /app — the web's own authed dashboard entry
// (app.ts:449 @ the pin), reached through machinery the probes already
// proved end-to-end: the click is a plain <a> navigation, the asset-chain
// router answers it with the F1 handoff (the 302 to the loopback carrying
// the token), the loopback's gateway proxies the real /app, the web's own
// nav.js renders the rail ON the dashboard, and every page is one click from
// there; an expired session meets the sign-in card (the card's ?next restore
// brings the user back), a dead internet meets the bundled offline page.
// The label + aria + title ride the PIN'S OWN nav.dashboard key (EN
// 'Dashboard' / FA 'پیشخوان') via data-i18n — the island's i18n swaps it with
// zero desktop-owned strings. NO new JS, NO new CSS, NO new file: one HTML op
// on a PINNED line (the flex-gap span) — the anchor is the row's own grammar
// (Log out's ghost twin), the row's FIRST action before Sprints.
// ---------------------------------------------------------------------------
const HTML_HOME_OPS = [
  {
    name: "insert the #db-home-button toolbar link after the flex-gap (the row's FIRST action — before Sprints)",
    cite: "v0.1.69 (the owner's Kanban-only report); the pin's own nav.dashboard key — a VISIBLE LABELED ghost anchor to /app (the S220 lesson rides anchors too: an icon at the row's edge reads as nothing)",
    anchor: `<span class="db-flex-gap"></span>`,
    insert: `      <!-- v0.1.69 (the owner's report: "only opens Kanban ... I can't
           access the full hibana in windows"): the toolbar's HOME ENTRY — a
           labeled ghost link to /app (the web's own authed dashboard entry,
           app.ts:449 @ the pin), the row's FIRST action before Sprints —
           the web rail's own first item is Dashboard. A plain <a>: the
           browser's own navigation rides the F1 handoff (the asset-chain
           Lane D 302 to the loopback → the real gateway page); the web's
           own rail script renders the rail ON the dashboard and every page is a
           click from there; an expired session meets the sign-in card (the
           ?next restore), a dead internet meets the bundled offline page —
           every shape the S10 87/87 online battery proved. The pin's own
           nav.dashboard key (EN 'Dashboard' / FA 'پیشخوان') rides label +
           aria + title; ghost on purpose — the entry is chrome, Sync stays
           the row's one colored action. -->
      <a class="btn ghost small" id="db-home-button" href="/app" aria-label="Dashboard" data-i18n-aria-label="nav.dashboard" title="Dashboard" data-i18n-title="nav.dashboard"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg><span id="db-home-btn-label" data-i18n="nav.dashboard">Dashboard</span></a>`,
  },
]

// ---------------------------------------------------------------------------
// THE M28 POLISH ROUND'S DESKTOP BOARD-CHROME OPS (M32/S4, item 5d): the
// switch popover's left offset rides its own desktop-owned sheet —
// css/desktop-board.css — linked after the settings sheet on the board
// document (the LAST desktop sheet before the deferred board scripts; the
// island's own /css/ sheets stay untouched — the offset is desktop-owned,
// S1's web check recorded NO web collision at the pin).
// ---------------------------------------------------------------------------
const HTML_BOARD_OPS = [
  {
    name: 'insert /css/desktop-board.css after the settings sheet (the M28 polish round item-5d offset — the last desktop sheet on the board document)',
    cite: 'M32/S4 (the M28 polish round, item 5d); the switch popover clears the revealed edge-auto rail — desktop-owned board chrome',
    anchor: `  <link rel="stylesheet" href="/css/desktop-settings.css?v=2">`,
    insert: `  <link rel="stylesheet" href="/css/desktop-board.css?v=1">`,
  },
]

function adaptBoardHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of HTML_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line)
    if (hits.length !== 1) {
      fail('HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — board.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line)
    lines.splice(idx, 1)
    log.push('stripped : ' + op.name)
  }
  {
    const anchorIdx = lines.findIndex((l) => l.includes(HTML_INSERT.anchor))
    if (anchorIdx === -1 || lines.filter((l) => l.includes(HTML_INSERT.anchor)).length !== 1) {
      fail('HTML op "' + HTML_INSERT.name + '" (' + HTML_INSERT.cite + '): anchor tag not found (or not unique) at ref ' +
        PIN_REF + ' — devboard.js\'s <script> tag drifted; re-record the anchor in sync-island.mjs.')
    }
    lines.splice(anchorIdx, 0, HTML_INSERT.insert)
    log.push('inserted: ' + HTML_INSERT.name)
  }
  for (const op of HTML_INSERTS_AFTER) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('HTML op "' + op.name + '" (' + op.cite + '): anchor found ' + hits.length +
        ' times (expected exactly 1) — board.html or a prior insert drifted; re-record the op in sync-island.mjs.')
    }
    lines.splice(hits[0] + 1, 0, op.insert)
    log.push('inserted: ' + op.name)
  }
  {
    const gateIdx = lines.findIndex((l) => l.trim() === HTML_GATE_INSERT.anchor)
    const gateHits = lines.filter((l) => l.trim() === HTML_GATE_INSERT.anchor).length
    if (gateIdx === -1 || gateHits !== 1) {
      fail('HTML op "' + HTML_GATE_INSERT.name + '" (' + HTML_GATE_INSERT.cite + '): <body> tag found ' +
        gateHits + ' times (expected exactly 1) at ref ' + PIN_REF + ' — board.html drifted; re-record the anchor.')
    }
    lines.splice(gateIdx + 1, 0, HTML_GATE_INSERT.insert)
    log.push('inserted: ' + HTML_GATE_INSERT.name)
  }
  // The v0.1.5 theme round + the v0.1.6 sync round + the v0.1.9 sign-out round
  // + the v0.1.11 new-project round + the v0.1.12 refresh round + the v0.1.13
  // sound round + the v0.1.14 update round + the v0.1.17 settings round
  // (recorded above, per-round, in the order the head/body chain requires —
  // each op's anchor must already exist when the op runs: the theme script
  // rides the PINNED chip-render line, the floater rides the gate block
  // HTML_GATE_INSERT just emitted, the toolbar toggle rides the PINNED labels
  // line, the sync sheet/script ride the desktop login lines emitted above,
  // the dialog rides the PINNED skip-link, the sync button rides the toggle
  // line the theme round just inserted; the logout sheet/script ride the sync
  // round's own emitted lines, the logout dialog rides the sync dialog's
  // closing line, and the logout button rides the theme toggle line — the row
  // ends Sprints | Labels | Sync | theme | Log out; the newproject sheet/script
  // ride the logout round's own emitted lines, and the create dialog rides
  // the logout dialog's OWN confirm id — a bare '</dialog>' anchor now
  // matches BOTH spliced dialog elements and must never be used again; the
  // refresh sheet/script ride the newproject round's own emitted lines, and
  // the Refresh pill rides the sync CTA's own class+id pair — the row ends
  // Sprints | Labels | Sync | Refresh | theme | Log out; the audio script
  // rides the SHIM'S OWN tag — whichever order the rounds apply in, it lands
  // between the shim and the login controller (the login insert rides the
  // same anchor but emits a DIFFERENT line, so both stay unambiguous); the
  // update sheet/script ride the refresh round's own emitted lines, the
  // update dialog rides the newproject dialog's OWN create-button id, and
  // the Update pill rides the Refresh pill's own class+id pair; the settings
  // sheet/script ride the update round's own emitted lines, the settings
  // dialog rides the update dialog's OWN go-button id, and the gear button
  // rides the theme toggle's OWN id — inserting after the whole theme element
  // lands the gear BEFORE the logout element (the account zone: Sprints |
  // Labels | Sync | Refresh | Update | theme | ⚙ | Log out); the v0.1.69
  // home-entry round rides the PINNED flex-gap line — the Dashboard anchor
  // lands as the row's FIRST action (Dashboard | Sprints | Labels | …).
  for (const op of [...HTML_THEME_OPS, ...HTML_SYNC_OPS, ...HTML_LOGOUT_OPS, ...HTML_NEWPROJECT_OPS, ...HTML_REFRESH_OPS, ...HTML_AUDIO_OPS, ...HTML_WAKE_OPS, ...HTML_UPDATE_OPS, ...HTML_SETTINGS_OPS, ...HTML_HOME_OPS, ...HTML_BOARD_OPS]) {
    if (op.anchor !== undefined) {
      const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
      if (hits.length !== 1) {
        fail('HTML op "' + op.name + '" (' + op.cite + '): anchor found ' + hits.length +
          ' times (expected exactly 1) — board.html or a prior insert drifted; re-record the op in sync-island.mjs.')
      }
      lines.splice(hits[0] + 1, 0, op.insert)
      log.push('inserted: ' + op.name)
    } else {
      // op.find/op.replace — the SEAM_PATCHES discipline applied to the html: an
      // exact-string find→replace that must match EXACTLY ONCE or the sync fails
      // loudly (used where the anchor sits INSIDE a multi-line element this script
      // already spliced in — a line anchor cannot reach there).
      const occurrences = lines.reduce((n, l) => n + l.split(op.find).length - 1, 0)
      if (occurrences !== 1) {
        fail('HTML op "' + op.name + '" (' + op.cite + '): find string matched ' + occurrences +
          ' times (expected exactly 1) — board.html or a prior insert drifted; re-record the op in sync-island.mjs.')
      }
      const idx = lines.findIndex((l) => l.includes(op.find))
      lines[idx] = lines[idx].replace(op.find, op.replace)
      log.push('inserted: ' + op.name)
    }
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// S235 (the owner ask: "When clicking on sprints, the app becomes problematic.
// fix it please." — the screenshot: wails.localhost/sprint.html?project=... returns
// HTTP 404). The desktop island embedded ONLY board.html; the sprint timeline page
// (sprint.html) was never in the island, so the board's "Sprints" link (board-page.js:
// `#db-sprint-link`.href = '/sprint.html?project=' + projectId) 404'd on every click.
//
// THE FIX: embed sprint.html in the island alongside index.html. sprint-page.js (the
// page logic) uses window.HibanaBoard (devboard.js — already in the island) for ALL
// data access — ZERO direct fetch() calls (verified: grep returns nothing). So the
// page works with a MINIMAL desktop-owned chain: the shim (for hibanaFetch), audio
// (for sound cues), theme (for light/dark), and the login gate (for unauthed boot).
// The board-specific desktop UI (sync button, logout, newproject, refresh, update,
// settings — all anchor on board toolbar markup that sprint.html does not have) is
// NOT injected; the sprint page has its OWN toolbar (back-link, title, time-nav,
// zoom, board-link, define-sprint, finish-sprint).
//
// The strip ops are IDENTICAL to board.html's HTML_STRIP_LINES — sprint.html@pin
// carries the SAME web-chrome scripts (htmx, idiomorph, boot, alpine, app, hib-init,
// touch-drag, nav, command-palette, mobile-nav, zen-mode, micro-interactions, go-to)
// AND the same page-loader div + nav div. The insert ops anchor on elements sprint.html
// ALSO carries (the devboard.js tag, the manrope link, the viewport meta, <body>).
// ---------------------------------------------------------------------------
const SPRINT_INSERTS = [
  // The favicon (sprint.html has no favicon link — same as board.html pre-op).
  {
    name: 'insert /icon.svg favicon link after the viewport meta (sprint page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  // desktop-login.css — the login gate's styles (rides the manrope sheet, same as board).
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (sprint page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  // The desktop-owned script block — inserted BEFORE devboard.js (the same contract
  // as board.html: the shim MUST evaluate before the deferred island scripts). The
  // theme script is FIRST (pre-paint theme resolution), then the shim (hibanaFetch +
  // __hibanaPage + hibana toast/confirm), then audio (wraps hibanaFetch for cues),
  // then login (the auth gate controller), then desktop-nav.js (M9 — the rail
  // mounter; the [data-nav] mount is kept and the chrome-cache partial fills it).
  // board-page.js is NOT here — sprint.html loads sprint-page.js instead (from its
  // own body <script> tag, kept verbatim).
  {
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before devboard.js (sprint page)',
    anchor: '<script src="/js/devboard.js?v=43" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  // The login gate markup — same as board.html (anchors on <body>).
  {
    name: 'insert the login gate markup after <body> (sprint page)',
    anchor: '<body>',
    insert: HTML_LOGIN_GATE,
    position: 'after',
  },
]

// The cross-page link interceptor: sprint.html's "Back to project" link points to
// /project.html?id=... and the "Plan" buttons point to /project.html?id=...&sprint=...
// — neither page is in the island (project.html has its own huge JS/CSS/vendor graph).
// On the desktop, these links would 404. This inline script catches clicks on ANY
// link whose href starts with /project.html, /projects.html, /login.html, /reset.html,
// /signup.html — prevents the navigation, and redirects to /kanban (the board, which
// IS in the island). A toast explains the redirect so the user understands why they
// didn't land on the project page. This keeps the sprint page self-contained without
// expanding the island's surface area to project.html.
const SPRINT_LINK_INTERCEPTOR = [
  '<script>',
  '(function(){',
  '  document.addEventListener("click",function(e){',
  '    var a=e.target.closest("a[href]");if(!a)return;',
  '    var h=a.getAttribute("href")||"";',
  '    if(h.indexOf("/project.html")===0||h.indexOf("/projects.html")===0||h.indexOf("/login.html")===0||h.indexOf("/reset.html")===0||h.indexOf("/signup.html")===0){',
  '      e.preventDefault();e.stopPropagation();',
  '      if(window.hibana&&window.hibana.toast){window.hibana.toast("The project detail page is on hibana.ir — returning to the board.","info",4000)}',
  '      setTimeout(function(){window.location.href="/kanban"+(window.location.search||"")},300)',
  '    }',
  '  })',
  '})();',
  '</script>',
].join('\n')

function generateSprintHtml(html) {
  const lines = html.split('\n')
  const log = []
  // Strip: the SAME web-chrome lines as board.html (verified identical between
  // board.html@pin and sprint.html@pin — same ?v= numbers, same line text).
  for (const op of HTML_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line)
    if (hits.length !== 1) {
      fail('SPRINT HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — sprint.html drifted; re-record the op in sync-island.mjs.')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line)
    lines.splice(idx, 1)
    log.push('stripped : [sprint] ' + op.name)
  }
  // Insert: the sprint-specific ops (favicon, login css, desktop script block, gate).
  for (const op of SPRINT_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('SPRINT HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — sprint.html drifted; re-record the op in sync-island.mjs.')
    }
    // position: 'before' (default) inserts AT the anchor index (pushing it down —
    // used for the desktop script block, which must load BEFORE devboard.js);
    // position: 'after' inserts at anchor+1 (used for the favicon, the login css,
    // and the login gate markup).
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, op.insert)
    log.push('inserted: [sprint] ' + op.name)
  }
  // Insert: the cross-page link interceptor — right before </body> (the last thing
  // the page loads, so it catches all link clicks after the DOM is ready). sprint.html
  // has a single </body> tag at the end.
  const bodyCloseIdx = lines.findIndex((l) => l.trim() === '</body>')
  if (bodyCloseIdx === -1 || lines.filter((l) => l.trim() === '</body>').length !== 1) {
    fail('SPRINT HTML op "insert the cross-page link interceptor before </body>": </body> tag not found (or not unique) at ref ' + PIN_REF + ' — sprint.html drifted.')
  }
  lines.splice(bodyCloseIdx, 0, SPRINT_LINK_INTERCEPTOR)
  log.push('inserted: [sprint] the cross-page link interceptor (catches /project.html + /projects.html + /login.html etc. → /kanban)')
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// S19 (spec §15A row S19): the SADHANA embed — the /to-do-list page joins the
// island alongside index.html (board) + sprint.html. The page is the To-do
// area's OWN surface: sadhana-page.js + sadhana-data.js + jalali.js are kept
// VERBATIM (the page speaks native fetch() — since S17b a same-origin fetch
// reaches the ROUTER, so Lane B/C answer /api/sadhana on the same origin; NO
// seam patches, unlike devboard.js/board-page.js). The strip discipline is the
// board/sprint one: the WEB CHROME goes (the shell scripts, the page-loader,
// the [data-nav] topbar mount, the PWA chrome, the FAB capture stack), the
// desktop-owned chain lands (theme → shim → audio → login + the gate + the
// Kanban back link).
//
// WHAT IS STRIPPED (with the reasons):
//   - queue.js (the WEB's offline queue widget — the desktop's own sync owns
//     the offline semantics; the widget would lie about them);
//   - app.js/hib-init.js/nav.js/command-palette.js/mobile-nav.js/touch-drag.js/
//     go-to.js (the board's own strip set — the shell the desktop replaces);
//   - install-prompt.js (the PWA install banner — the desktop is not a PWA);
//   - the manifest.webmanifest + theme-color + favicon.ico links (PWA chrome;
//     the island's favicon is the generated icon.svg);
//   - the inline pre-paint theme script (localStorage('hibana-theme') — the
//     web's key; desktop-theme.js is the pre-paint authority, NO localStorage);
//   - the page-loader div + [data-nav] (app.js/boot.js-painted chrome);
//   - the fab-stack (the unified capture FAB — data-fab-toggle's handler lives
//     in the STRIPPED app.js, so the whole stack is dead chrome on the island;
//     the desktop's own capture affordances land at S27/S28, notes at S22);
//   - the 19 individual shared-sheet <link> lines → the ONE board-bundle.css
//     (the island's existing bundle — same 19 parts, same order, rtl LAST;
//     sadhana-board.css stays the page's own LAST sheet, exactly the web
//     cascade).
// WHAT IS INSERTED (desktop-owned, generation-time):
//   - the icon.svg favicon, the board-bundle link, desktop-login.css, the
//     theme→shim→audio→login script block (before emoji-picker.js — the head's
//     first KEPT script), the login gate (with the theme floater pre-embedded),
//     and the subbar's Kanban back link (the page's own rail is stripped — the
//     board is the app's home surface; nav.kanban is the pin's own key).
// ---------------------------------------------------------------------------
const SADHANA_STRIP_LINES = [
  // The PWA chrome (sadhana.html:12-14 @ the S19 pin).
  { name: 'strip /favicon.ico link', cite: 'sadhana.html:12 — the island favicon is the generated icon.svg', line: '  <link rel="icon" href="/favicon.ico">' },
  { name: 'strip /manifest.webmanifest link', cite: 'sadhana.html:13 — PWA chrome, the desktop app is not a PWA', line: '  <link rel="manifest" href="/manifest.webmanifest">' },
  { name: 'strip the theme-color meta', cite: 'sadhana.html:14 — PWA chrome', line: '  <meta name="theme-color" content="#EDE8DF">' },
  // The 19 SHARED stylesheet links (sadhana.html:18-36 @ the S19 pin — the
  // exact same set board.html carries, in the same order) — replaced by the
  // ONE /css/board-bundle.css?v=15 insert (the island's own bundle: the same 19
  // parts, rtl LAST). A web-side sheet bump makes these MISS and the sync
  // fails loudly (re-record here, then re-run).
  { name: 'strip css/variables.css', cite: 'sadhana.html:18 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'sadhana.html:19 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'sadhana.html:20 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'sadhana.html:21 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'sadhana.html:22 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'sadhana.html:23 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'sadhana.html:24 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'sadhana.html:25 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'sadhana.html:26 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'sadhana.html:27 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'sadhana.html:28 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'sadhana.html:29 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'sadhana.html:30 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'sadhana.html:31 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'sadhana.html:32 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'sadhana.html:33 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'sadhana.html:34 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'sadhana.html:35 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'sadhana.html:36 (sheet 19 of 19 — rtl LAST in the web cascade too)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  // M9 (the chrome restoration): the chrome chain is KEPT — queue.js, app.js,
  // touch-drag.js, nav.js, command-palette.js, go-to.js + the page-loader div +
  // the [data-nav] rail mount + the FAB stack (the strip ops for each retired — the
  // S24 sparks-kept-htmx precedent, the keep-set extension). STILL STRIPPED:
  // hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by
  // platform), install-prompt.js (PWA chrome — the desktop is not a PWA).
  // The desktop-owned chain's anchor moves to queue.js — the head's first KEPT
  // script after the strips (the desktop chain stays BEFORE the chrome chain).
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'sadhana.html:51; M9', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'sadhana.html:57; M9', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner — the desktop is not a PWA)', cite: 'sadhana.html:59; the S19 strip stays', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
  // The nav rail mount point (sadhana.html:69) — KEPT post-M9: nav.js is restored
  // (the soft-nav + the rail panel consumer) and desktop-nav.js fills the mount
  // with the /api/nav chrome-cache partial.
]

// Multi-line blocks removed by exact-string find (each must match EXACTLY
// once — the HTML_THEME_OPS floater discipline, applied to whole blocks the
// one-line strip list cannot reach).
const SADHANA_STRIP_BLOCKS = [
  {
    // The inline pre-paint theme script (sadhana.html:39-42 @ the S19 pin) —
    // reads the WEB's localStorage('hibana-theme') key. desktop-theme.js is
    // the pre-paint authority on the island (NO localStorage — the Go meta
    // row is the one source of truth), so the web's inline script goes.
    name: 'strip the inline pre-paint theme script (the localStorage web key)',
    cite: 'sadhana.html:39-42; desktop-theme.js owns the pre-paint',
    find: `  <script>
  /* Pre-paint the saved theme (Hibana's app-wide key) before first render. */
  try{const t=localStorage.getItem('hibana-theme');if(t&&t!=='system')document.documentElement.dataset.theme=t}catch(e){}
  </script>`,
  },
  // M9: the fab-stack capture chooser is KEPT — app.js (restored) owns the
  // toggle + the three capture buttons; the writes ride the already-owned
  // Lane B families (S22's quick-note POST /api/notes, S17's project create)
  // and queue offline through the real outbox binding (the queue.js flush
  // POSTs through the router). The S19 strip op is retired.
]

// The desktop-owned inserts (anchor-based, the S235 sprint discipline).
const SADHANA_INSERTS = [
  {
    // The favicon (sadhana.html's own favicon.ico link was stripped).
    name: 'insert the /icon.svg favicon link after the viewport meta (sadhana page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    // The ONE shared-sheet bundle link, where the 19 sheets sat (right before
    // the manrope font sheet — the first <link> that survives the strip).
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (sadhana page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    // The login gate's styles (the board/sprint pattern: after the manrope
    // sheet; sadhana-board.css stays the page's own LAST sheet).
    name: 'insert /css/desktop-login.css after the manrope font sheet (sadhana page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The desktop-owned script block BEFORE the head's first KEPT script — M9
    // moved the anchor from emoji-picker.js to queue.js (the first kept script
    // post-restoration; the chrome chain follows it: app.js, touch-drag, nav,
    // command-palette, go-to). The theme script must be FIRST (pre-paint), then
    // the shim (transport + page lifecycle + toast), then audio, then wake,
    // then the login gate controller, then desktop-nav.js (M9 — the rail
    // mounter) — all blocking, ahead of every deferred island script.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before queue.js (sadhana page)',
    anchor: '<script src="/js/queue.js?v=5" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The login gate markup — the BOARD's own gate (with the theme floater
    // pre-embedded — SADHANA_LOGIN_GATE below), after the body tag.
    name: 'insert the login gate markup after <body class="sadhana-body">',
    anchor: '<body class="sadhana-body">',
    insert: '__SADHANA_GATE__',
    position: 'after',
  }
]

// SADHANA_LOGIN_GATE — the board's own gate (HTML_LOGIN_GATE) with the theme
// floater pre-embedded (HTML_THEME_OPS's second op applied to the CONSTANT
// itself, not the page: the floater's find/replace anchors on the gate's own
// closing lines, and the sadhana page's own markup must never be scanned for
// them — the whole gate lands as ONE splice).
const SADHANA_LOGIN_GATE = (() => {
  const find = `      </section>
    </div>
  </div>`
  const replace = `      </section>
    </div>
    <button type="button" class="theme-floater" aria-label="Toggle theme" data-i18n-aria-label="auth.toggleTheme"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg></button>
  </div>`
  const gate = HTML_LOGIN_GATE
  const n = gate.split(find).length - 1
  if (n !== 1) {
    fail('SADHANA_LOGIN_GATE: the theme floater anchor matched ' + n + ' times in HTML_LOGIN_GATE (expected exactly 1) — the gate constant drifted; re-record in sync-island.mjs.')
  }
  return gate.replace(find, replace)
})()

function generateSadhanaHtml(html) {
  const lines = html.split('\n')
  const log = []
  // Strip: the one-line ops (exact trimmed-line matches).
  for (const op of SADHANA_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('SADHANA HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — sadhana.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [sadhana] ' + op.name)
  }
  // Strip: the multi-line blocks (exact-string find, exactly once).
  for (const op of SADHANA_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('SADHANA HTML op "' + op.name + '" (' + op.cite + ') matched ' + n +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — sadhana.html drifted; re-record the block op in sync-island.mjs.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [sadhana] ' + op.name)
  }
  // Insert: the anchor-based ops (after the strips, so the anchors are the
  // post-strip lines; each anchor must be unique).
  for (const op of SADHANA_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('SADHANA HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — sadhana.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__SADHANA_GATE__' ? SADHANA_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [sadhana] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}


// ---------------------------------------------------------------------------
// S22 (spec §15A row S22): the NOTES embed — the /notes page joins the
// island alongside index.html (board) + sprint.html + sadhana.html. The page
// is the NOTES area's own surface: the S22 package owns the quick/sticky
// notes Lane B (/api/notes — the family the notes-quick parity rows name);
// the page's OWN controller (notes-page.js — the vault 3-pane) drives
// /api/vault/* which rides Lane C until S23 (the vault data lane), so
// offline the vault panes answer the page's own honest load-failed Retry
// state (the S82/S84 design — never a fake empty vault).
//
// THE STRIP DISCIPLINE (the sadhana pattern, adapted to this page's own
// head — verified @ the S22 pin cae1f1f6):
//   - the page carries NO PWA chrome (no favicon/manifest/theme-color links
//     to strip — unlike sadhana.html); the icon.svg favicon is still INSERTED;
//   - the 21 SHARED sheet links (the board's 19 + notes.css + magic-wand.css
//     — notes.css sits at web position 9 of 21) → the ONE board-bundle link
//     + the page's own two sheets AFTER it (the cascade audit: NOTES_OWN_CSS
//     above);
//   - the WEB SHELL scripts (16 tags): htmx + idiomorph + alpine (the vault
//     page has ZERO hx-/x-data attributes of its own — the widget fragments
//     they serve live on the online dashboard/whiteboard), boot.js (the
//     web's pre-paint theme/width/lang boot — desktop-theme.js + the shim
//     own it here), queue.js (the web offline queue), app.js (the shell —
//     the FAB, the toast chrome, the 401 guard), hib-init.js, touch-drag.js,
//     nav.js (the shim re-owns __hibanaPage), command-palette.js,
//     mobile-nav.js, zen-mode.js, micro-interactions.js, go-to.js,
//     install-prompt.js, resume.js;
//   - the [data-nav] rail mount (nav.js is stripped);
//   - the FAB capture stack (dead chrome — data-fab-toggle's handler lives
//     in the stripped app.js; the desktop's own capture affordances land at
//     S27/S28 per the S19 note);
//   - the reveal-gate attribute on the <html> tag (its ONLY reader is the
//     stripped app.js — notes-page.js reveals unconditionally) so the Go
//     shell's InjectShellState anchor (<html lang="en"> — internal/ui's
//     authinject.go) matches: without the swap the gate would paint over a
//     LIVE session (the S249 lesson).
// WHAT IS KEPT (page-owned, deliberately):
//   - the S105 ASSET GUARDIAN (the inline first-head script): the
//     __hibanaVaultBoot preload (a real perf feature the page consumes), the
//     stylesheet heal + the bounded script-error reload (a corrupt-install
//     belt), and the veil hold/release handshake — all degrade-safe on the
//     island (the embedded assets never 404);
//   - the page-loader div + the skip link: notes-page.js SELF-REVEALS
//     (revealPage hides the veil directly + fires hibana:page-ready — the
//     S84 belt), so the loader never traps;
//   - magic-wand.js + notes-page.js + emoji-picker.js + the i18n trio.
// WHAT IS INSERTED (desktop-owned): the icon.svg favicon, the board-bundle
// link, desktop-login.css, the theme→shim→audio→login block (before
// magic-wand.js — the head's first KEPT script), the login gate (the board's
// own gate with the theme floater — SADHANA_LOGIN_GATE), and the Kanban back
// link (the page's own rail is stripped; the vault's title row is a flex row
// — a ghost button rides it cleanly).
// ---------------------------------------------------------------------------
const NOTES_STRIP_LINES = [
  // The reveal-gated <html> tag (notes.html:12 @ the S22 pin) — swapped for
  // the plain tag (the doctype-anchored insert below) so the Go shell's
  // auth/theme/lang injection anchor matches.
  { name: 'strip the reveal-gated <html> tag (the plain tag is re-inserted at the doctype)', cite: 'notes.html:12 — data-hibana-reveal is app.js-only (stripped); InjectShellState anchors on the plain tag', line: '<html lang="en" data-hibana-reveal="gated">' },
  // The 21 SHARED stylesheet links (notes.html:160-181 @ the S22 pin — the
  // board's 19 in the same order, with notes.css at position 9 and
  // magic-wand.css at 21) → the ONE /css/board-bundle.css?v=15 insert + the
  // page's own two sheets. A web-side sheet bump makes these MISS and the
  // sync fails loudly (re-record here, then re-run).
  { name: 'strip css/variables.css', cite: 'notes.html:160 (sheet 1 of 21)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'notes.html:161 (sheet 2 of 21)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'notes.html:162 (sheet 3 of 21)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'notes.html:163 (sheet 4 of 21)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'notes.html:164 (sheet 5 of 21)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'notes.html:165 (sheet 6 of 21)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'notes.html:166 (sheet 7 of 21)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'notes.html:167 (sheet 8 of 21)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/notes.css (re-linked after the bundle)', cite: 'notes.html:169 (sheet 9 of 21 — the page\'s own feature sheet)', line: '  <link rel="stylesheet" href="/css/notes.css?v=23">' },
  { name: 'strip css/to-do-list.css', cite: 'notes.html:170 (sheet 10 of 21)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'notes.html:171 (sheet 11 of 21)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'notes.html:172 (sheet 12 of 21)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'notes.html:173 (sheet 13 of 21)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'notes.html:174 (sheet 14 of 21)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'notes.html:175 (sheet 15 of 21)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'notes.html:176 (sheet 16 of 21)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'notes.html:177 (sheet 17 of 21)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'notes.html:178 (sheet 18 of 21)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'notes.html:179 (sheet 19 of 21)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'notes.html:180 (sheet 20 of 21 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  { name: 'strip css/magic-wand.css (re-linked after the bundle)', cite: 'notes.html:181 (sheet 21 of 21 — the page\'s own last sheet)', line: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">' },
  // The WEB SHELL scripts (notes.html:183-201 @ the S22 pin). KEPT between
  // them: magic-wand.js (189), i18n-en.js (199), i18n.js (200) — the head's
  // first kept script is magic-wand.js, the desktop chain's anchor.
  { name: 'strip vendor/htmx.min.js (the vault page has zero hx- attributes — the widget fragments are the online dashboard\'s)', cite: 'notes.html:183', line: '  <script src="/vendor/htmx.min.js" defer></script>' },
  { name: 'strip vendor/idiomorph-ext.min.js (htmx morph swap — the widget arms ride Lane C)', cite: 'notes.html:184', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'notes.html:185', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the vault page has zero x-data attributes)', cite: 'notes.html:186', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  // M9 (the chrome restoration): the chrome chain is KEPT — queue.js, app.js,
  // touch-drag.js, nav.js, command-palette.js, zen-mode.js, micro-interactions.js,
  // go-to.js + the [data-nav] rail mount + the FAB stack (NOTES_STRIP_BLOCKS
  // below). STILL STRIPPED: hib-init.js (desktop-nav.js re-owns its rail role),
  // mobile-nav.js (N/A by platform), install-prompt.js (PWA chrome), resume.js
  // (the dashboard surface). The desktop chain's anchor moves from magic-wand.js
  // to queue.js — the head's first KEPT script after the strips.
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'notes.html:190; M9', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'notes.html:194; M9', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'notes.html:198; M9', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
  { name: 'strip js/resume.js (the dashboard "continue where you left off" strip — a dashboard surface)', cite: 'notes.html:201', line: '  <script src="/js/resume.js?v=15" defer></script>' },
  // The nav rail mount point (notes.html:207) — KEPT post-M9: nav.js is restored
  // (the soft-nav + the rail panel consumer) and desktop-nav.js fills the mount
  // with the /api/nav chrome-cache partial.
]

// Multi-line blocks removed by exact-string find (each must match EXACTLY once).
// M9 (the chrome restoration): the fab-stack capture chooser is KEPT — app.js
// (restored) owns the toggle + the capture buttons; the writes ride the
// already-owned Lane B families (S22's quick-note POST /api/notes, S17's
// project create) and queue offline through the real outbox binding (the
// queue.js flush POSTs through the router). The S22 strip op is retired.
const NOTES_STRIP_BLOCKS = []

// The desktop-owned inserts (anchor-based, the sadhana discipline).
const NOTES_INSERTS = [
  {
    // The plain <html> tag (the reveal-gated original was stripped) — the Go
    // shell's InjectShellState anchor (authinject.go's htmlOpenTag).
    name: 'insert the plain <html lang="en"> tag after the doctype (the injection anchor)',
    anchor: '<!doctype html>',
    insert: '<html lang="en">',
    position: 'after',
  },
  {
    // The favicon (notes.html carries none of its own — the island favicon
    // is the generated icon.svg).
    name: 'insert the /icon.svg favicon link after the viewport meta (notes page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    // The ONE shared-sheet bundle link, where the 21 sheets sat (right before
    // the manrope font sheet — the first <link> that survives the strip).
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (notes page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    // The login gate's styles (the board/sprint/sadhana pattern).
    name: 'insert /css/desktop-login.css after the manrope font sheet (notes page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The page's OWN two sheets, after the login css (the cascade: the
    // bundle's 19 parts, then the desktop sheets, then notes.css, then
    // magic-wand.css LAST — the web page's own last-sheet shape).
    name: 'insert the page\'s own sheets (notes.css + magic-wand.css) after desktop-login.css',
    anchor: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/notes.css?v=23">\n  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    // The desktop-owned script block BEFORE the head's first KEPT script — M9
    // moved the anchor from magic-wand.js to queue.js (the first kept script
    // post-restoration). The theme script must be FIRST (pre-paint), then
    // the shim (transport + page lifecycle + toast), then audio, then wake,
    // then the login gate controller, then desktop-nav.js (M9 — the rail
    // mounter) — all blocking, ahead of every deferred script.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before queue.js (notes page)',
    anchor: '<script src="/js/queue.js?v=5" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The login gate markup — the board's own gate (with the theme floater
    // pre-embedded — SADHANA_LOGIN_GATE), after the body tag.
    name: 'insert the login gate markup after <body> (notes page)',
    anchor: '<body>',
    insert: '__NOTES_GATE__',
    position: 'after',
  }
]

// The notes gate is the board's own gate with the theme floater — the SAME
// constant the sadhana page rides (one gate, one floater discipline).
const NOTES_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateNotesHtml(html) {
  const lines = html.split('\n')
  const log = []
  // Strip: the one-line ops (exact trimmed-line matches).
  for (const op of NOTES_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('NOTES HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — notes.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [notes] ' + op.name)
  }
  // Strip: the multi-line blocks (exact-string find, exactly once).
  for (const op of NOTES_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('NOTES HTML op "' + op.name + '" (' + op.cite + ') matched ' + n +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — notes.html drifted; re-record the block op in sync-island.mjs.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [notes] ' + op.name)
  }
  // Insert: the anchor-based ops (after the strips, so the anchors are the
  // post-strip lines; each anchor must be unique).
  for (const op of NOTES_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('NOTES HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — notes.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__NOTES_GATE__' ? NOTES_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [notes] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// S24 (spec §15A row S24): THE SPARKS PAGE (sparks.html) — the Ideas shelf.
//
// THE ONE STRUCTURAL DIFFERENCE from every prior embed: the shelf RIDES
// HTMX. The page's #spark-shelf div carries hx-get/hx-trigger/hx-include
// (the 30s poll + the load trigger), and sparks-page.js's reloadShelf() is
// window.htmx.ajax — the web's own htmx is a REAL PAGE DEPENDENCY here, so
// the strip set KEEPS /vendor/htmx.min.js (the ONLY bundled page that keeps
// it; the strip still drops idiomorph — the morph-swap extension is the
// dashboard widget arms' chrome, and sparks.html carries zero hx-morph
// attributes). htmx's issueAjax runs same-origin through the WebView fetch
// stack → the ROUTER → Lane B (the S17b transport law), so the poll itself
// serves from the MIRROR offline. S24's Lane B owns the spark shelf
// fragment arms (sparks.go) — without the lane the poll would 503 offline
// and the shelf would paint the honest load-failed state (the S22-era
// notes precedent, retired by this session).
const SPARKS_STRIP_LINES = [
  // The 20 SHARED stylesheet links (sparks.html:14-33 @ the S24 pin — the
  // board's 19 shared sheets + magic-wand.css last, with NO notes.css; the
  // same set as notes.html minus notes.css) → the ONE /css/board-bundle.css
  // insert + the page's own sheet. A web-side sheet bump makes these MISS
  // and the sync fails loudly.
  { name: 'strip css/variables.css', cite: 'sparks.html:14 (sheet 1 of 20)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'sparks.html:15 (sheet 2 of 20)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'sparks.html:16 (sheet 3 of 20)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'sparks.html:17 (sheet 4 of 20)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'sparks.html:18 (sheet 5 of 20)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'sparks.html:19 (sheet 6 of 20)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'sparks.html:20 (sheet 7 of 20)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'sparks.html:21 (sheet 8 of 20)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'sparks.html:22 (sheet 9 of 20)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'sparks.html:23 (sheet 10 of 20)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'sparks.html:24 (sheet 11 of 20)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'sparks.html:25 (sheet 12 of 20)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'sparks.html:26 (sheet 13 of 20)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'sparks.html:27 (sheet 14 of 20)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'sparks.html:28 (sheet 15 of 20)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'sparks.html:29 (sheet 16 of 20)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'sparks.html:30 (sheet 17 of 20)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'sparks.html:31 (sheet 18 of 20)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'sparks.html:32 (sheet 19 of 20 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  { name: 'strip css/magic-wand.css (re-linked after the bundle)', cite: 'sparks.html:33 (sheet 20 of 20 — the page\'s own last sheet)', line: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">' },
  // The WEB SHELL scripts (sparks.html:35-52 @ the S24 pin). KEPT between
  // them: /vendor/htmx.min.js (35 — the shelf's OWN transport, the S24
  // keep) + M9's restored chrome chain (queue.js 39, app.js 40, touch-drag 42,
  // nav 43, command-palette 44, zen 46, micro 48, go-to 49) + emoji-picker.js
  // (47), i18n-en.js (50), i18n.js (51), magic-wand.js (52) — the head's first
  // kept script is htmx itself, the desktop chain anchors BEFORE it.
  // M9: the chrome strips are RETIRED (queue/app/touch-drag/nav/palette/zen/
  // micro/go-to + the FAB + the data-nav mount); STILL STRIPPED: idiomorph,
  // boot.js, alpine, hib-init.js (desktop-nav.js re-owns its rail role),
  // mobile-nav.js (N/A by platform), install-prompt.js (PWA chrome),
  // resume.js (the dashboard surface).
  { name: 'strip vendor/idiomorph-ext.min.js (htmx morph swap — the widget arms ride Lane C; sparks.html carries zero hx-morph attributes)', cite: 'sparks.html:36', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'sparks.html:37', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the sparks page has zero x-data attributes)', cite: 'sparks.html:38', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'sparks.html:41; M9', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'sparks.html:45; M9', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'sparks.html:51', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
  { name: 'strip js/resume.js (the dashboard "continue where you left off" strip — a dashboard surface)', cite: 'sparks.html:190', line: '  <script src="/js/resume.js?v=15" defer></script>' },
  // The nav rail mount point (sparks.html:57) — KEPT post-M9: nav.js is
  // restored and desktop-nav.js fills the mount with the chrome-cache partial.
]

// M9 (the chrome restoration): the fab-stack capture chooser is KEPT — app.js
// (restored) owns the toggle + the capture buttons (and the page's own header
// CTA data-quickadd-open comes alive with it — the S24 inert-markup note
// retires); the writes ride the already-owned Lane B families and queue offline
// through the real outbox binding. The S24 strip op is retired.
const SPARKS_STRIP_BLOCKS = []

// The desktop-owned inserts (anchor-based, the sadhana/notes discipline).
const SPARKS_INSERTS = [
  {
    // The favicon (sparks.html carries none of its own — the island favicon
    // is the generated icon.svg).
    name: 'insert the /icon.svg favicon link after the viewport meta (sparks page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    // The ONE shared-sheet bundle link, where the 20 sheets sat (right before
    // the manrope font sheet — the first <link> that survives the strip).
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (sparks page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    // The login gate's styles (the board/sprint/sadhana/notes pattern).
    name: 'insert /css/desktop-login.css after the manrope font sheet (sparks page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The page's OWN sheet, after the login css (the cascade: the bundle's
    // 19 parts, then the desktop sheets, then magic-wand.css LAST — the web
    // page's own last-sheet shape, the notes page's set minus notes.css).
    name: 'insert the page\'s own sheet (magic-wand.css) after desktop-login.css',
    anchor: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    // The desktop-owned script block BEFORE the head's first KEPT script —
    // which for THIS page is /vendor/htmx.min.js itself (the shelf's own
    // transport; every other page anchors at a /js page script — here htmx
    // sits first in the web head, and the desktop chain must precede it).
    // M9: desktop-nav.js joins the block (the rail mounter).
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (sparks page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The login gate markup — the board's own gate (SADHANA_LOGIN_GATE with
    // the theme floater), after the body tag.
    name: 'insert the login gate markup after <body> (sparks page)',
    anchor: '<body>',
    insert: '__SPARKS_GATE__',
    position: 'after',
  }
]

// The sparks gate is the board's own gate with the theme floater — the SAME
// constant the sadhana/notes pages ride (one gate, one floater discipline).
const SPARKS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateSparksHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of SPARKS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('SPARKS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — sparks.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [sparks] ' + op.name)
  }
  for (const op of SPARKS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('SPARKS HTML op "' + op.name + '" (' + op.cite + ') matched ' + n +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — sparks.html drifted; re-record the block op in sync-island.mjs.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [sparks] ' + op.name)
  }
  for (const op of SPARKS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('SPARKS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — sparks.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__SPARKS_GATE__' ? SPARKS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [sparks] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// S24 (spec §15A row S24): THE SPARK DETAIL PAGE (spark.html) — the LEAN
// idea page. The same strip discipline; its own script tail (image-resize
// v1 + image-crop v3 + spark-page v6) is KEPT verbatim (the S25 media lane
// owns the offline uploads; the tags/folder/pin/promote/delete writes ride
// S24's Lane B). The page's unknown-id honest empty state (#spark-notfound)
// is the page's own — the offline boot with a dead id renders it, never a
// fake. NO htmx here: the lean page carries zero hx- attributes of its own
// (the links list is an htmx surface — a Lane C online row), so the vendor
// tag is STRIPPED like every other page.
const SPARK_STRIP_LINES = [
  // The 20 SHARED stylesheet links (spark.html:14-33 @ the S24 pin — the
  // same set as sparks.html: the board's 19 shared + magic-wand.css last,
  // NO notes.css) → the ONE /css/board-bundle.css insert + the page's own
  // sheet.
  { name: 'strip css/variables.css', cite: 'spark.html:14 (sheet 1 of 20)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'spark.html:15 (sheet 2 of 20)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'spark.html:16 (sheet 3 of 20)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'spark.html:17 (sheet 4 of 20)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'spark.html:18 (sheet 5 of 20)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'spark.html:19 (sheet 6 of 20)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'spark.html:20 (sheet 7 of 20)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'spark.html:21 (sheet 8 of 20)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'spark.html:22 (sheet 9 of 20)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'spark.html:23 (sheet 10 of 20)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'spark.html:24 (sheet 11 of 20)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'spark.html:25 (sheet 12 of 20)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'spark.html:26 (sheet 13 of 20)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'spark.html:27 (sheet 14 of 20)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'spark.html:28 (sheet 15 of 20)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'spark.html:29 (sheet 16 of 20)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'spark.html:30 (sheet 17 of 20)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'spark.html:31 (sheet 18 of 20)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'spark.html:32 (sheet 19 of 20 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  { name: 'strip css/magic-wand.css (re-linked after the bundle)', cite: 'spark.html:33 (sheet 20 of 20 — the page\'s own last sheet)', line: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">' },
  // The WEB SHELL scripts (spark.html:35-52 @ the S24 pin). KEPT between
  // them: magic-wand.js (49 — the S169 wand slot), i18n-en.js (50),
  // i18n.js (51) — the head's first kept script is magic-wand.js (the
  // notes page's own anchor shape).
  { name: 'strip vendor/htmx.min.js (the lean page has zero own hx- attributes — the links list is a Lane C surface)', cite: 'spark.html:35', line: '  <script src="/vendor/htmx.min.js" defer></script>' },
  { name: 'strip vendor/idiomorph-ext.min.js (htmx morph swap — the widget arms ride Lane C)', cite: 'spark.html:36', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'spark.html:37', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the lean page has zero x-data attributes)', cite: 'spark.html:38', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  // M9 (the chrome restoration): the chrome chain is KEPT — queue.js, app.js,
  // touch-drag.js, nav.js, command-palette.js, zen-mode.js, micro-interactions.js,
  // go-to.js + the [data-nav] rail mount. STILL STRIPPED: hib-init.js
  // (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by platform),
  // install-prompt.js (PWA chrome), resume.js (the dashboard surface). The
  // desktop chain's anchor moves from magic-wand.js to queue.js (the head's
  // first KEPT script after the strips).
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'spark.html:41; M9', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'spark.html:45; M9', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'spark.html:51', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
  { name: 'strip js/resume.js (the dashboard "continue where you left off" strip — a dashboard surface)', cite: 'spark.html:149', line: '  <script src="/js/resume.js?v=15" defer></script>' },
  // The nav rail mount point (spark.html:57 — nav.js is stripped).
  // The nav rail mount point (spark.html:57) — KEPT post-M9: nav.js is restored
  // and desktop-nav.js fills the mount with the chrome-cache partial.
]

// No multi-line blocks for the spark page: it carries no FAB of its own
// (the lean page's chrome is minimal — the not-found/loading/detail trio
// + the lightbox, all KEPT verbatim).
const SPARK_STRIP_BLOCKS = []

const SPARK_INSERTS = [
  {
    // The favicon (spark.html carries none of its own — the island favicon
    // is the generated icon.svg).
    name: 'insert the /icon.svg favicon link after the viewport meta (spark page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    // The ONE shared-sheet bundle link, where the 20 sheets sat (right before
    // the manrope font sheet — the first <link> that survives the strip).
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (spark page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    // The login gate's styles (the board/sprint/sadhana/notes pattern).
    name: 'insert /css/desktop-login.css after the manrope font sheet (spark page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The page's OWN sheet, after the login css (the cascade: the bundle's
    // 19 parts, then the desktop sheets, then magic-wand.css LAST — the web
    // page's own last-sheet shape, the notes page's set minus notes.css).
    name: 'insert the page\'s own sheet (magic-wand.css) after desktop-login.css',
    anchor: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    // The desktop-owned script block BEFORE the head's first KEPT script
    // (magic-wand.js?v=17 — the notes page's own anchor shape).
    // M9: the anchor moved from magic-wand.js to queue.js (the head's first
    // KEPT script post-restoration) and desktop-nav.js joins the block.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before queue.js (spark page)',
    anchor: '<script src="/js/queue.js?v=5" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The login gate markup — the board's own gate (SADHANA_LOGIN_GATE with
    // the theme floater), after the body tag.
    name: 'insert the login gate markup after <body> (spark page)',
    anchor: '<body>',
    insert: '__SPARK_GATE__',
    position: 'after',
  }
]

// The spark gate is the board's own gate with the theme floater — the SAME
// constant the sadhana/notes/sparks pages ride (one gate, one floater
// discipline).
const SPARK_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateSparkHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of SPARK_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('SPARK HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — spark.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [spark] ' + op.name)
  }
  for (const op of SPARK_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('SPARK HTML op "' + op.name + '" (' + op.cite + ') matched ' + n +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — spark.html drifted; re-record the block op in sync-island.mjs.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [spark] ' + op.name)
  }
  for (const op of SPARK_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('SPARK HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — spark.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__SPARK_GATE__' ? SPARK_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [spark] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// M6 (offline-1to1 Phase 3 Tier 1, spec §3.3 + the audit's G5 rows 19+23):
// THE ALL-TASKS VIEW (tasks.html) + THE ARCHIVE SHELF (archive.html) join
// the island — the two THIN gateway pages, static htmx shells whose ENTIRE
// data surface is one fragment each (GET /api/ov-tasks?status=… +
// GET /api/projects?archived=1 — both OWNED at Lane B this round). The S24
// sparks shape exactly: htmx KEPT (the page's own transport — the ONE bundled
// family trait it shares with sparks.html), idiomorph STRIPPED (the morph
// swap is a web-page arm), no own-JS, no own-CSS — the shared 19-sheet set
// collapses into the ONE bundle link, and the desktop-owned chain (theme →
// shim → audio → wake → login) lands before the first kept script.
// ---------------------------------------------------------------------------

// The 19 SHARED stylesheet links both pages strip (tasks.html:10-28 /
// archive.html:10-28 @ the M6 pin — the same set spark.html strips, minus
// magic-wand.css, which neither page carries) → the ONE bundle link.
const M6_SHARED_CSS_STRIP = [
  { name: 'css/variables.css', cite: 'sheet 1 of 19', line: '<link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'css/base.css', cite: 'sheet 2 of 19', line: '<link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'css/layout.css', cite: 'sheet 3 of 19', line: '<link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'css/dashboard.css', cite: 'sheet 4 of 19', line: '<link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'css/dashboard-todo.css', cite: 'sheet 5 of 19', line: '<link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'css/components.css', cite: 'sheet 6 of 19', line: '<link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'css/canvas.css', cite: 'sheet 7 of 19', line: '<link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'css/quicknotes.css', cite: 'sheet 8 of 19', line: '<link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'css/to-do-list.css', cite: 'sheet 9 of 19', line: '<link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'css/polish-ui.css', cite: 'sheet 10 of 19', line: '<link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'css/calendar.css', cite: 'sheet 11 of 19', line: '<link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'css/notifications.css', cite: 'sheet 12 of 19', line: '<link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'css/polish-batch.css', cite: 'sheet 13 of 19', line: '<link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'css/project-header.css', cite: 'sheet 14 of 19', line: '<link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'css/devboard.css', cite: 'sheet 15 of 19', line: '<link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'css/misc.css', cite: 'sheet 16 of 19', line: '<link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'css/themes.css', cite: 'sheet 17 of 19', line: '<link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'css/claude-dark-theme.css', cite: 'sheet 18 of 19', line: '<link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'css/rtl.css', cite: 'sheet 19 of 19 — rtl LAST inside the bundle', line: '<link rel="stylesheet" href="/css/rtl.css?v=5">' },
]

// The WEB SHELL scripts the M6/M7 pages strip. KEPT between them: htmx (the
// page's own transport — the S24 keep; calendar strips its own), i18n-en.js,
// i18n.js + M9's restored chrome chain (app.js, touch-drag.js, nav.js,
// command-palette.js, micro-interactions.js, go-to.js — the chrome
// restoration round). STILL STRIPPED: idiomorph (no morph surface), boot.js
// (the desktop owns the pre-paint), alpine (zero x-data), hib-init.js
// (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by platform),
// install-prompt.js (PWA chrome).
const M6_SHARED_SCRIPT_STRIP = [
  { name: 'vendor/idiomorph-ext.min.js', cite: 'htmx morph swap — the fragments swap innerHTML, never morph', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'js/boot.js', cite: 'the web pre-paint boot — desktop-theme.js + the shim own it here', line: '<script src="/js/boot.js?v=7"></script>' },
  { name: 'vendor/alpine.min.js', cite: 'neither page carries an x-data attribute', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'js/hib-init.js', cite: 'the web chrome wiring — desktop-nav.js re-owns its rail role (M9)', line: '<script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'js/mobile-nav.js', cite: 'shell chrome (N/A by platform)', line: '<script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'js/install-prompt.js', cite: 'the PWA install banner', line: '<script src="/js/install-prompt.js?v=1" defer></script>' },
]

// The shared strip list (CSS + scripts + the per-page extras), with the
// per-page name for the failure messages.
function m6StripOps(page, extra) {
  const ops = []
  for (const c of M6_SHARED_CSS_STRIP) ops.push({ name: 'strip ' + c.name + ' (' + page + ')', cite: page + '.html — ' + c.cite, line: c.line })
  for (const s of M6_SHARED_SCRIPT_STRIP) ops.push({ name: 'strip ' + s.name + ' (' + page + ')', cite: page + '.html — ' + s.cite, line: s.line })
  for (const e of extra || []) ops.push(e)
  return ops
}

// ---- tasks.html (the All-tasks view — the S126 static htmx shell) ----
// M9: the [data-nav] strip is retired — nav.js is restored and desktop-nav.js
// fills the mount with the chrome-cache partial.
const TASKS_STRIP_LINES = m6StripOps('tasks', [])
const TASKS_STRIP_BLOCKS = []
const TASKS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (tasks page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (tasks page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (tasks page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (tasks page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (tasks page)',
    anchor: '<body>',
    insert: '__TASKS_GATE__',
    position: 'after',
  }
]
const TASKS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateTasksHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of TASKS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('TASKS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — tasks.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [tasks] ' + op.name)
  }
  for (const op of TASKS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('TASKS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [tasks] ' + op.name)
  }
  for (const op of TASKS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('TASKS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — tasks.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__TASKS_GATE__' ? TASKS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [tasks] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- archive.html (the S35 parked shelf — the static htmx shell) ----
// M9: the zen-mode + [data-nav] strips are retired — the chrome restoration
// (zen rides the kept chain; nav.js + desktop-nav.js own the rail).
const ARCHIVE_STRIP_LINES = m6StripOps('archive', [])
const ARCHIVE_STRIP_BLOCKS = []
const ARCHIVE_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (archive page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (archive page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (archive page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (archive page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (archive page)',
    anchor: '<body>',
    insert: '__ARCHIVE_GATE__',
    position: 'after',
  }
]
const ARCHIVE_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateArchiveHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of ARCHIVE_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('ARCHIVE HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — archive.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [archive] ' + op.name)
  }
  for (const op of ARCHIVE_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('ARCHIVE HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [archive] ' + op.name)
  }
  for (const op of ARCHIVE_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('ARCHIVE HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — archive.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__ARCHIVE_GATE__' ? ARCHIVE_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [archive] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}


// ---------------------------------------------------------------------------
// THE CALENDAR PAGE (calendar.html) joins the island — M7 (offline-1to1
// Phase 3 Tier 2): the day-grid aggregate whose read model is owned at
// Lane B this round (calendar.go — GET /api/calendar + the ICS export).
// The S19 sadhana shape, NOT the M6 static-shell shape: this page's whole
// surface is its OWN controller (calendar-page.js, 911 lines — the month
// grid, the Jalali⇄Gregorian switch, the day panel, the day-note/sticky/
// task composers, native fetch through the router for every read + the
// owned write families), so the controller + its holiday tables (jalali + the M46 gregorian twin) + the
// i18n trio stay VERBATIM; htmx is STRIPPED (the page carries no hx-*
// attributes — its transport is fetch), the web shell scripts + the 19
// shared sheets collapse into the ONE bundle link, and the desktop-owned
// chain (theme→shim→audio→wake→login) lands before the first kept script.
// ---------------------------------------------------------------------------

// The calendar-page extras beyond the M6 shared strip set: htmx (the page
// has no hx- surface — the sadhana precedent: the strip when the page never
// uses it), queue.js (the web offline queue), zen-mode (Ctrl+. — G18), the
// page-loader splash, the nav rail mount.
// M9: the queue.js/zen-mode/page-loader/[data-nav] strips are retired — the
// chrome restoration (queue.js + zen-mode ride the kept chain; app.js owns the
// loader veil; nav.js + desktop-nav.js own the rail). The htmx strip stays
// (no hx-* surface on the page; the sadhana law).
const CALENDAR_STRIP_LINES = m6StripOps('calendar', [
  { name: 'strip vendor/htmx.min.js (calendar)', cite: 'calendar.html — no hx-* attributes anywhere on the page; fetch is the transport (the sadhana law)', line: '  <script src="/vendor/htmx.min.js" defer></script>' },
])
const CALENDAR_STRIP_BLOCKS = []
const CALENDAR_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (calendar page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (calendar page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (calendar page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // M9: the anchor moved from jalaali to queue.js (the head's first KEPT
    // script post-restoration) and desktop-nav.js joins the block.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before queue.js (calendar page)',
    anchor: '<script src="/js/queue.js?v=5" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (calendar page)',
    anchor: '<body>',
    insert: '__CALENDAR_GATE__',
    position: 'after',
  }
]
const CALENDAR_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateCalendarHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of CALENDAR_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('CALENDAR HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — calendar.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [calendar] ' + op.name)
  }
  for (const op of CALENDAR_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('CALENDAR HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [calendar] ' + op.name)
  }
  for (const op of CALENDAR_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('CALENDAR HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — calendar.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__CALENDAR_GATE__' ? CALENDAR_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [calendar] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// M11 (offline-1to1's M9b EMBEDS round — the post-certification ladder's first
// rung): the DASHBOARD + PROJECTS pages join the island. The page-tier blocker
// is lifted (M9's chrome restoration — decisions 134/137's interaction-layer
// half); the Lane B read models landed as M9b-1/M9b-2 (the dashboard fragment
// arm + the #notebook widget arms + the projects fragment family, all with the
// honest degradations recorded). These embeds are the ISLAND half: the same
// strip/insert discipline (the S24 sparks + M6/M7 shapes), at the SAME pin
// dae2fc6 — no re-pin, both pages were already on the web as-is.
// ---------------------------------------------------------------------------

const DASHBOARD_STRIP_LINES = [
  // The 19 SHARED stylesheet links (dashboard.html:7-25 @ the pin — the same
  // set + the same ?v= numbers as sparks.html's, verified) → the ONE
  // /css/board-bundle.css insert. A web-side sheet bump makes these MISS and
  // the sync fails loudly (the drift gate).
  { name: 'strip css/variables.css', cite: 'dashboard.html:7 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'dashboard.html:8 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'dashboard.html:9 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'dashboard.html:10 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'dashboard.html:11 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'dashboard.html:12 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'dashboard.html:13 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'dashboard.html:14 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'dashboard.html:15 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'dashboard.html:16 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'dashboard.html:17 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'dashboard.html:18 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'dashboard.html:19 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'dashboard.html:20 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'dashboard.html:21 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'dashboard.html:22 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'dashboard.html:23 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'dashboard.html:24 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css (rtl LAST inside the bundle)', cite: 'dashboard.html:25 (sheet 19 of 19 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  { name: 'strip css/task-controls.css (the page\'s OWN sheet — re-linked after the login css, the notes/sparks own-sheet shape)', cite: 'dashboard.html:29 (the page\'s own; carried ONLY by dashboard.html @ the pin)', line: '  <link rel="stylesheet" href="/css/task-controls.css?v=6">' },
  { name: 'strip css/magic-wand.css (the page\'s SECOND own sheet — re-linked after task-controls, the web\'s own trailing order)', cite: 'dashboard.html:30 (the second own sheet — after task-controls in the web cascade)', line: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">' },
  // The WEB SHELL scripts (dashboard.html:32-55 @ the pin). KEPT between them:
  // /vendor/htmx.min.js (32 — the page's OWN transport, the S24 keep: the main's
  // hx-get + the fragment's own hx- arms) + the restored chrome chain (queue.js 36,
  // app.js 38, touch-drag 40, nav 46, command-palette 47, zen 49, micro 50, go-to
  // 51) + emoji-picker.js (37) + the i18n trio (41/42) + the page's OWN family
  // (resume.js 43 — GET /api/dashboard/resume-seed, the owned M7 read; magic-wand
  // 44; ai-autopolish 45). STILL STRIPPED: idiomorph (zero hx-morph), boot.js (the
  // desktop owns the pre-paint), alpine (ZERO x-data on the page — verified), 
  // hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by
  // platform), install-prompt.js (PWA chrome), tour.js (RETIRED this round — the
  // desktop VARIANT rides its slot: js/desktop-tour.js, decision 140).
  { name: 'strip vendor/idiomorph-ext.min.js (the dashboard page carries zero hx-morph attributes)', cite: 'dashboard.html:33', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'dashboard.html:34', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the dashboard page has zero x-data attributes)', cite: 'dashboard.html:35', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'dashboard.html:41', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'dashboard.html:50', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'dashboard.html:54', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
  { name: 'strip js/tour.js (the web tour RETIRES on the island — the DESKTOP VARIANT rides its slot: js/desktop-tour.js, decision 140)', cite: 'dashboard.html:55', line: '  <script src="/js/tour.js?v=9" defer></script>' },
]
const DASHBOARD_STRIP_BLOCKS = []
const DASHBOARD_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (dashboard page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (dashboard page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (dashboard page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    name: 'insert /css/task-controls.css after the login css (the page\'s own sheet, re-linked — the notes/sparks own-sheet shape)',
    anchor: '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/task-controls.css?v=6">',
    position: 'after',
  },
  {
    name: 'insert /css/magic-wand.css after task-controls.css (the web\'s own trailing order — wand AFTER task-controls, both after the login css)',
    anchor: '<link rel="stylesheet" href="/css/task-controls.css?v=6">',
    insert: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    // The same anchor law as sparks: the head's first KEPT script is htmx
    // itself (the page's own transport), the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (dashboard page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (dashboard page)',
    anchor: '<body>',
    insert: '__DASHBOARD_GATE__',
    position: 'after',
  },
  // M31/S3 (item 2, D-173=A named-only): the #dsh-back-board insert op is
  // REMOVED — the home flip (item 1, the same session) made the dashboard
  // the app's own home, so the "← Kanban" affordance atop it is redundant
  // (the rail carries the Kanban entry; /kanban keeps its own path).
  // M41/F20 (the owner's "remove all eight «کانبان» back rows" order): the
  // WHOLE back-board family is now REMOVED — the audit named eight pages,
  // the build's own census found SIXTEEN island pages carrying the row (the
  // named-only scope's "keeps every other member" is superseded); every
  // insert op + assertion above/below is retired in this same source edit.
  {
    // Decision 140's execution: the desktop tour VARIANT rides the web
    // tour's exact slot (the last deferred script — after go-to.js).
    name: 'insert js/desktop-tour.js after go-to.js (the web tour\'s slot — the desktop variant, decision 140)',
    anchor: '<script src="/js/go-to.js?v=4" defer></script>',
    insert: '  <script src="/js/desktop-tour.js?v=1" defer></script>',
    position: 'after',
  },
]
const DASHBOARD_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateDashboardHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of DASHBOARD_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('DASHBOARD HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — dashboard.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [dashboard] ' + op.name)
  }
  for (const op of DASHBOARD_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('DASHBOARD HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [dashboard] ' + op.name)
  }
  for (const op of DASHBOARD_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('DASHBOARD HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — dashboard.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__DASHBOARD_GATE__' ? DASHBOARD_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [dashboard] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

const PROJECTS_STRIP_LINES = [
  // The web page's OWN ONE-BUNDLE link (projects.html:10 @ the pin — the S256
  // per-page bundle: the 19 shared sheets + magic-wand.css, rtl then wand
  // inside). The island's answer: the 19 shared sheets already ride
  // css/board-bundle.css; magic-wand.css re-links as its own sheet after the
  // login css (the sparks cascade shape — wand's .wand-* namespace never
  // collides with desktop-login.css's .auth-* namespace).
  { name: 'strip css/projects-bundle.css (the web\'s own per-page bundle — the island\'s board-bundle + the re-linked wand sheet replace it)', cite: 'projects.html:10 (the ONE bundle link)', line: '  <link rel="stylesheet" href="/css/projects-bundle.css?v=15">' },
  // The WEB SHELL scripts (projects.html:12-29 @ the pin). KEPT between them:
  // /vendor/htmx.min.js (12 — the page's OWN transport, the S24 keep: the
  // filters form + the #project-list both ride hx-get) + /vendor/alpine.min.js
  // (16 — the ONE x-data surface in the family: the filters form's tags
  // chips, x-init fetch('/api/tags') → the owned S16 read) + the restored
  // chrome chain (queue 17, app 18, touch-drag 20, nav 23, palette 24, zen
  // 26, micro 27, go-to 28) + magic-wand.js (19) + the i18n trio (21/22).
  // STILL STRIPPED: idiomorph (zero hx-morph), boot.js, hib-init.js
  // (desktop-nav.js re-owns its rail role), mobile-nav.js (N/A by platform),
  // install-prompt.js (PWA chrome).
  { name: 'strip vendor/idiomorph-ext.min.js (the projects page carries zero hx-morph attributes)', cite: 'projects.html:13', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'projects.html:14', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'projects.html:19', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'projects.html:25', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'projects.html:29', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const PROJECTS_STRIP_BLOCKS = []
const PROJECTS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (projects page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (projects page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (projects page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    name: 'insert /css/magic-wand.css after the login css (the projects-bundle\'s 20th part, re-linked as its own sheet — the sparks cascade shape)',
    anchor: '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (projects page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (projects page)',
    anchor: '<body>',
    insert: '__PROJECTS_GATE__',
    position: 'after',
  }
]
const PROJECTS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateProjectsHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of PROJECTS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('PROJECTS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — projects.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [projects] ' + op.name)
  }
  for (const op of PROJECTS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('PROJECTS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [projects] ' + op.name)
  }
  for (const op of PROJECTS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('PROJECTS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — projects.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__PROJECTS_GATE__' ? PROJECTS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [projects] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- reports.html (the reports home — M16, the reports/hurdles families'
// rung 4) ---------------------------------------------------------------
// M16 (decision 138's rung 4, the M14 embed shape): the reports page joins
// the island at the SAME pin (no re-pin — the page was already on the web
// as-is; the re-pin to 3a99f7dd was the stamping round's own metadata
// move). The strip/insert discipline is the PROJECTS shape verbatim: the 19
// shared sheets → the ONE bundle link; the web shell scripts out EXCEPT the
// page's own two vendors — htmx KEPT (the ONE htmx element: #feed's
// hx-get=/api/timeline, the S24 keep class) + alpine KEPT (the page's ONE
// x-data surface: the `report` component on #report-body, registered via
// __hibanaPage → the shim's queue drain at alpine:init) + the page's own
// jalali.js + reports-page.js verbatim. The five data arms the page loads
// are owned at Lane B since this round's reads half (reports.go).
const REPORTS_STRIP_LINES = [
  // The web page's OWN 19 shared sheets (reports.html:10-28 @ the pin — the
  // same versioned set as M6_SHARED_CSS_STRIP; the island's one-bundle
  // answer replaces them).
  { name: 'strip css/variables.css', cite: 'reports.html:10 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'reports.html:11 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'reports.html:12 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'reports.html:13 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'reports.html:14 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'reports.html:15 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'reports.html:16 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'reports.html:17 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'reports.html:18 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'reports.html:19 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'reports.html:20 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'reports.html:21 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'reports.html:22 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'reports.html:23 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'reports.html:24 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'reports.html:25 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'reports.html:26 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'reports.html:27 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'reports.html:28 (sheet 19 of 19 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  // The WEB SHELL scripts (reports.html:30-55 @ the pin). KEPT between them:
  // /vendor/htmx.min.js (30 — the page's ONE htmx element: #feed's
  // hx-get=/api/timeline + the owned fragment arm) + /vendor/alpine.min.js
  // (45 — the page's ONE x-data surface: the `report` component) +
  // /js/jalali.js (41 — the page's own date helper) + /js/reports-page.js
  // (42 — the page's own controller) + the restored chrome chain (app 46,
  // touch-drag 48, nav 49, palette 50, zen 52, micro 53, go-to 54) + the
  // i18n trio (54/55). STILL STRIPPED: idiomorph (zero hx-morph), boot.js
  // (the desktop owns the pre-paint + the shim owns the __hibanaPage queue
  // drain), hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js
  // (N/A by platform), install-prompt.js (PWA chrome).
  { name: 'strip vendor/idiomorph-ext.min.js (the reports page carries zero hx-morph attributes)', cite: 'reports.html:31', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'reports.html:32', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'reports.html:47', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'reports.html:51', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'reports.html:55', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const REPORTS_STRIP_BLOCKS = []
const REPORTS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (reports page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (reports page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (reports page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The same anchor law as every kept-vendor page: the head's first KEPT
    // script is htmx itself, the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (reports page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // reports.html's own <body> anchor is AMBIGUOUS (the P0-fix comment above
    // alpine names "the end of <body>" verbatim) — the gate anchors on the
    // data-nav div line instead: the same first-in-body position, unambiguous.
    name: 'insert the login gate markup at the body head, before the nav mount (reports page)',
    anchor: '<div data-nav></div>',
    insert: '__REPORTS_GATE__',
    position: 'before',
  }
]
const REPORTS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateReportsHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of REPORTS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('REPORTS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — reports.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [reports] ' + op.name)
  }
  for (const op of REPORTS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('REPORTS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [reports] ' + op.name)
  }
  for (const op of REPORTS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('REPORTS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — reports.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__REPORTS_GATE__' ? REPORTS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [reports] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- clients.html (the client-work home — M14, the Tier-3 clients round
// part 3) -----------------------------------------------
// M14 (decision 138's rung 3, the M6/M7 embed shape): the client-work page
// joins the island at the SAME pin (no re-pin — the page was already on
// the web as-is). The strip/insert discipline is the M6 shared shape (the
// 19 shared sheets → the ONE bundle link; the web shell scripts out; htmx
// KEPT — the page's own transport, the S24 keep: #client-body's hx-get +
// the fragment's own hx- arms) + the page's own controller verbatim.
const CLIENTS_STRIP_LINES = m6StripOps('clients', [])
const CLIENTS_STRIP_BLOCKS = []
const CLIENTS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (clients page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (clients page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (clients page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The same anchor law as every kept-htmx page: the head's first KEPT
    // script is htmx itself, the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (clients page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup after <body> (clients page)',
    anchor: '<body>',
    insert: '__CLIENTS_GATE__',
    position: 'after',
  }
]
const CLIENTS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateClientsHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of CLIENTS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('CLIENTS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — clients.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [clients] ' + op.name)
  }
  for (const op of CLIENTS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('CLIENTS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [clients] ' + op.name)
  }
  for (const op of CLIENTS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('CLIENTS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — clients.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__CLIENTS_GATE__' ? CLIENTS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [clients] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- canvas.html (the Canvas board — M17b, decision 138's ladder rung 3's
// second half) ------------------------------------------------------------
// M17b (the M16 reports recipe): the Canvas board joins the island at the
// SAME pin 9a99e187 (no re-pin — the M17 data round's own metadata move was
// the pin, and ZERO public/ bytes changed between the pages' state and it).
// The strip/insert discipline is the PROJECTS shape SANS ITS TWO VENDORS: the
// page is ALPINE-FREE (decision 153a's check passes by absence — it boots on
// its own DOMContentLoaded window event, hibana-canvas-init) AND HTMX-FREE
// (zero hx- attributes — the whole surface is queue.js + canvas.js's native
// fetch), so BOTH vendors strip (the first embed with ZERO kept vendors: the
// head's first KEPT script is fabric.min.js itself and the desktop chain
// anchors before IT). The page's own controller chain (history.js +
// sticky.js + canvas.js) rides VERBATIM beside the restored chrome.
const CANVAS_STRIP_LINES = [
  // The web page's OWN 19 shared sheets (canvas.html:10-28 @ the pin — the
  // same versioned set as M6_SHARED_CSS_STRIP; the island's one-bundle
  // answer replaces them).
  { name: 'strip css/variables.css', cite: 'canvas.html:10 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'canvas.html:11 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'canvas.html:12 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'canvas.html:13 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'canvas.html:14 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'canvas.html:15 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'canvas.html:16 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'canvas.html:17 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'canvas.html:18 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'canvas.html:19 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'canvas.html:20 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'canvas.html:21 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'canvas.html:22 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'canvas.html:23 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'canvas.html:24 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'canvas.html:25 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'canvas.html:26 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'canvas.html:27 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'canvas.html:28 (sheet 19 of 19 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  // The WEB SHELL scripts (canvas.html:31-44 @ the pin). KEPT between them:
  // /vendor/fabric.min.js?v=2 (34 — the canvas engine, the FIRST KEPT script)
  // + /js/queue.js (35 — the page's own offline queue, the M9-restored
  // chrome) + app.js (36) + touch-drag (38) + command-palette (39) +
  // zen-mode (41) + micro-interactions (42) + go-to (43) + the i18n duo
  // (45/46) + the page's own trio (47 history.js + 48 sticky.js + 49
  // canvas.js). STILL STRIPPED: htmx (31 — ZERO hx- attributes on the page:
  // the first embed that strips it, the S24 sparks-keep class does not apply)
  // + idiomorph (32 — zero hx-morph) + alpine (33 — decision 153a's
  // Alpine-free verdict) + hib-init.js (37 — desktop-nav.js re-owns its rail
  // role) + mobile-nav.js (40 — N/A by platform) + install-prompt.js (44 —
  // PWA chrome). NOTE: canvas.html never carried boot.js (unlike the
  // M6/M16 pages) — there is nothing to strip for it.
  { name: 'strip vendor/htmx.min.js (the Canvas board carries ZERO hx- attributes — its own transport is queue.js + canvas.js native fetch)', cite: 'canvas.html:31', line: '  <script src="/vendor/htmx.min.js" defer></script>' },
  { name: 'strip vendor/idiomorph-ext.min.js (zero hx-morph on the board)', cite: 'canvas.html:32', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip vendor/alpine.min.js (the page is Alpine-free — decision 153a; it boots on its own hibana-canvas-init window event)', cite: 'canvas.html:33', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'canvas.html:37', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'canvas.html:40', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'canvas.html:44', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const CANVAS_STRIP_BLOCKS = []
const CANVAS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (canvas page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (canvas page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (canvas page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The anchor law, page-shaped: the head's first KEPT script is
    // fabric.min.js itself (the ZERO-kept-vendors page) — the desktop chain
    // anchors BEFORE it, exactly where htmx sat on the clients page.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before fabric (canvas page)',
    anchor: '<script src="/vendor/fabric.min.js?v=2" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The same anchor as the reports page: the plain <body> tag is ambiguous
    // (the P0-fix comment law), so the gate anchors on the data-nav mount —
    // the same first-in-body position, unambiguous.
    name: 'insert the login gate markup at the body head, before the nav mount (canvas page)',
    anchor: '<div data-nav></div>',
    insert: '__CANVAS_GATE__',
    position: 'before',
  }
]
const CANVAS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateCanvasHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of CANVAS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('CANVAS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — canvas.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [canvas] ' + op.name)
  }
  for (const op of CANVAS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('CANVAS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [canvas] ' + op.name)
  }
  for (const op of CANVAS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('CANVAS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — canvas.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__CANVAS_GATE__' ? CANVAS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [canvas] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- gallery.html (the media library — M18, decision 138's LAST rung) -----
// The M17b recipe verbatim, page-shaped: the S39 media library joins the
// island at the SAME pin 9a99e187 (no re-pin — ZERO public/ bytes changed
// between the pages' state and the M17 pin; the byte-delta = the keep-set
// alone). The page is the SECOND zero-kept-vendor family member: ZERO hx-
// attributes (gallery-page.js owns the whole grid — "JSON API, no htmx",
// gallery.html:57) and ZERO x-data, so BOTH vendors strip and the head's
// first KEPT script is app.js — the desktop chain anchors before it. The
// page's data arms are the round's own Lane B law (decision 156): the
// listing over the mirror's three-table JOIN (GET /api/media) + the file
// GET through the cache lane (the fill online, the placeholder offline);
// the writes (PATCH + per-shot DELETE + Delete All) are the S17-owned arms.
const GALLERY_STRIP_LINES = [
  // The web page's OWN 19 shared sheets (gallery.html:10-28 @ the pin — the
  // same versioned set as every M6+ embed; the island's one-bundle answer
  // replaces them).
  { name: 'strip css/variables.css', cite: 'gallery.html:10 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'gallery.html:11 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'gallery.html:12 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'gallery.html:13 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'gallery.html:14 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'gallery.html:15 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'gallery.html:16 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'gallery.html:17 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'gallery.html:18 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'gallery.html:19 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'gallery.html:20 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'gallery.html:21 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'gallery.html:22 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'gallery.html:23 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'gallery.html:24 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'gallery.html:25 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'gallery.html:26 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'gallery.html:27 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'gallery.html:28 (sheet 19 of 19 — rtl LAST inside the bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  // The WEB SHELL scripts (gallery.html:31-47 @ the pin). KEPT between them:
  // /js/app.js?v=234 (35 — the FIRST KEPT script; the restored chrome) +
  // touch-drag (37) + the i18n duo (38/39) + nav.js (40 — the rail's own
  // chrome file) + command-palette (41) + zen-mode (43) + micro-interactions
  // (44) + go-to (45) + magic-wand (47 — a REAL page feature: the note
  // editor's [data-magic] textarea) + the page's own controller (101,
  // gallery-page.js?v=15). STILL STRIPPED: htmx (31) + idiomorph (32) +
  // boot.js (33) + alpine (34) + hib-init.js (36) + mobile-nav.js (42) +
  // install-prompt.js (46).
  { name: 'strip vendor/htmx.min.js (the gallery carries ZERO hx- attributes — gallery-page.js owns the whole grid, JSON API)', cite: 'gallery.html:31', line: '  <script src="/vendor/htmx.min.js" defer></script>' },
  { name: 'strip vendor/idiomorph-ext.min.js (zero hx-morph on the page)', cite: 'gallery.html:32', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'gallery.html:33', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip vendor/alpine.min.js (the page is Alpine-free — zero x-data)', cite: 'gallery.html:34', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'gallery.html:36', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'gallery.html:42', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'gallery.html:46', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const GALLERY_STRIP_BLOCKS = []
const GALLERY_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (gallery page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (gallery page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (gallery page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The zero-kept-vendor anchor law: the head's first KEPT script is
    // app.js itself; the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before app.js (gallery page)',
    anchor: '<script src="/js/app.js?v=242" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup at the body head, before the nav mount (gallery page)',
    anchor: '<div data-nav></div>',
    insert: '__GALLERY_GATE__',
    position: 'before',
  }
]
const GALLERY_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateGalleryHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of GALLERY_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('GALLERY HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — gallery.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [gallery] ' + op.name)
  }
  for (const op of GALLERY_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('GALLERY HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [gallery] ' + op.name)
  }
  for (const op of GALLERY_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('GALLERY HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — gallery.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__GALLERY_GATE__' ? GALLERY_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [gallery] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- project.html (the project DETAIL page — M22b, decision 160's split) -
// M22b (the mirror-v12 round's desktop half, part 2: THE PAGE EMBED): the
// project detail page joins the island — the DEEPEST gateway surface left
// (its whole #project-body rides the server-rendered detailHtml htmx
// fragment, now OWNED at Lane B this round). The SAME pin 9b12b7e0 (no
// re-pin; the M22 data half's own metadata move was the pin, and ZERO
// public/ bytes changed between the page's state and it). The strip/insert
// discipline is the PROJECTS shape verbatim (the ONE bundle link + the web
// shell scripts out EXCEPT the page's own transport): htmx KEPT (the S24
// sparks class — #project-body's hx-get + the links/note/delete forms +
// project-page.js's htmx.ajax reloads), alpine + idiomorph STRIPPED (zero
// x-data, zero hx-morph — verified at the pin), the body-tail controller
// family verbatim (image-resize + chip-render + sync-state + jalaali +
// devboard + project-page.js).
const PROJECT_STRIP_LINES = [
  // The web page's OWN ONE-BUNDLE link (project.html:9 @ the pin — the S256
  // per-page bundle: the 19 shared sheets + magic-wand.css, rtl then wand
  // inside; the SAME bundle projects.html rides). The island's answer: the
  // 19 shared sheets already ride css/board-bundle.css; magic-wand.css
  // re-links as its own sheet after the login css (the projects cascade
  // shape — the wand's .wand-* namespace never collides).
  { name: "strip css/projects-bundle.css (the web's own per-page bundle — the island's board-bundle + the re-linked wand sheet replace it)", cite: 'project.html:9 (the ONE bundle link)', line: '  <link rel="stylesheet" href="/css/projects-bundle.css?v=15">' },
  // The WEB SHELL scripts (project.html:11-29 @ the pin). KEPT between them:
  // /vendor/htmx.min.js (11 — the page's OWN transport, the S24 keep class:
  // #project-body's hx-get=/api/projects/__ID__ + the links form + the note
  // form + the project delete + project-page.js's htmx.ajax reloads) + the
  // restored chrome chain (app 16, touch-drag 18, nav 19, palette 20, zen
  // 22, micro 23, go-to 24) + the i18n trio (26/27) + resume (28 — the
  // interaction-based recorder) + magic-wand (29 — a REAL page feature: the
  // task composer's [data-magic] fields). STILL STRIPPED: idiomorph (zero
  // hx-morph), alpine (zero x-data), boot.js, hib-init.js (desktop-nav.js
  // re-owns its rail role), mobile-nav.js (N/A by platform), install-prompt
  // (PWA chrome).
  { name: 'strip vendor/idiomorph-ext.min.js (the page carries zero hx-morph attributes)', cite: 'project.html:12', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip vendor/alpine.min.js (the page + the rendered fragment carry zero x-data attributes)', cite: 'project.html:15', line: '  <script src="/vendor/alpine.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'project.html:13', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'project.html:17', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'project.html:21', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner)', cite: 'project.html:25', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const PROJECT_STRIP_BLOCKS = []
const PROJECT_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (project page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (project page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (project page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    name: "insert /css/magic-wand.css after the login css (the projects-bundle's 20th part, re-linked as its own sheet — the projects cascade shape)",
    anchor: '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <link rel="stylesheet" href="/css/magic-wand.css?v=7">',
    position: 'after',
  },
  {
    // The S24 keep-class anchor law: the head's first KEPT script is the
    // page's own transport (htmx); the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (project page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    name: 'insert the login gate markup at the body head, before the page loader (project page)',
    anchor: '<div id="hibana-page-loader"',
    insert: '__PROJECT_GATE__',
    position: 'before',
  }
]
const PROJECT_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateProjectHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of PROJECT_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('PROJECT HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — project.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [project] ' + op.name)
  }
  for (const op of PROJECT_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('PROJECT HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [project] ' + op.name)
  }
  for (const op of PROJECT_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('PROJECT HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — project.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__PROJECT_GATE__' ? PROJECT_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [project] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- settings.html (the Settings page — M25c, the D-06 settings family's
// page half, the owner's four-part order part C's closing slice) -----------
// M25c (the D-06 round's page embed): the app's Settings page joins the
// island — the register's biggest remaining gateway block (section A page
// row 24, the heaviest still-gateway surface). The SAME pin 7f6e8fe3 (no
// re-pin; the M25b data half landed the localapi arms + migration 14 + the
// battery at this pin, and ZERO public/ bytes changed between). The strip
// discipline is the SADHANA shape (the 19 individual shared-sheet links
// replaced by the ONE board-bundle insert; a web-side sheet bump makes the
// strips MISS and the sync fails loudly) + the M22b script law: htmx KEPT
// (the S24 sparks class — #taglist's hx-get + the chips' hx-delete + the
// create form's hx-post + the obsidian/admin dead-wire forms), ALPINE KEPT
// (the page's OWN x-data contract — the eight Settings components: prefs,
// views, account, avatar, theme, telegram, invites, mcpSettings — the spec's
// KEPT law, NEVER rewritten), the page's two controllers KEPT in the wire's
// own order (settings-page.js BEFORE alpine — the P0 contract the head
// comment itself records), jalaali KEPT (the FA calendar derivation), the
// restored chrome chain (app + touch-drag + nav + palette + zen + micro +
// go-to + the i18n trio) + the body-tail image-resize.js KEPT (the avatar's
// client-side square-crop). STRIPPED: idiomorph (zero hx-morph verified at
// the pin), boot.js (desktop-theme.js + the shim own the pre-paint),
// hib-init.js (desktop-nav.js re-owns the rail role), mobile-nav.js (N/A by
// platform — D-07), install-prompt.js (the desktop is not a PWA). The page's
// OWN mcp.css rides VERBATIM at its original position (before manrope) —
// the S22-class cascade audit: mcp.css is 100% .mcp-* namespaced (one
// [dir=rtl] .mcp-switch override, still mcp-scoped; logical properties
// throughout for RTL), no shared sheet carries .mcp-* rules, so the island
// bundle landing AFTER it is order-independent (the web order's only
// follower is rtl.css, which has zero .mcp-* rules).
const SETTINGS_STRIP_LINES = [
  // The 19 SHARED stylesheet links (settings.html:10-27 + 29 @ the pin — the
  // same set board.html carries, the same ?v= numbers as the S19 sadhana
  // list) — replaced by the ONE /css/board-bundle.css?v=15 insert. mcp.css
  // (line 28) is NOT here: it is the page's OWN sheet and rides verbatim.
  { name: 'strip css/variables.css', cite: 'settings.html:10 (sheet 1 of 19)', line: '  <link rel="stylesheet" href="/css/variables.css?v=28">' },
  { name: 'strip css/base.css', cite: 'settings.html:11 (sheet 2 of 19)', line: '  <link rel="stylesheet" href="/css/base.css?v=15">' },
  { name: 'strip css/layout.css', cite: 'settings.html:12 (sheet 3 of 19)', line: '  <link rel="stylesheet" href="/css/layout.css?v=72">' },
  { name: 'strip css/dashboard.css', cite: 'settings.html:13 (sheet 4 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard.css?v=56">' },
  { name: 'strip css/dashboard-todo.css', cite: 'settings.html:14 (sheet 5 of 19)', line: '  <link rel="stylesheet" href="/css/dashboard-todo.css?v=32">' },
  { name: 'strip css/components.css', cite: 'settings.html:15 (sheet 6 of 19)', line: '  <link rel="stylesheet" href="/css/components.css?v=12">' },
  { name: 'strip css/canvas.css', cite: 'settings.html:16 (sheet 7 of 19)', line: '  <link rel="stylesheet" href="/css/canvas.css?v=13">' },
  { name: 'strip css/quicknotes.css', cite: 'settings.html:17 (sheet 8 of 19)', line: '  <link rel="stylesheet" href="/css/quicknotes.css?v=67">' },
  { name: 'strip css/to-do-list.css', cite: 'settings.html:18 (sheet 9 of 19)', line: '  <link rel="stylesheet" href="/css/to-do-list.css?v=13">' },
  { name: 'strip css/polish-ui.css', cite: 'settings.html:19 (sheet 10 of 19)', line: '  <link rel="stylesheet" href="/css/polish-ui.css?v=41">' },
  { name: 'strip css/calendar.css', cite: 'settings.html:20 (sheet 11 of 19)', line: '  <link rel="stylesheet" href="/css/calendar.css?v=13">' },
  { name: 'strip css/notifications.css', cite: 'settings.html:21 (sheet 12 of 19)', line: '  <link rel="stylesheet" href="/css/notifications.css?v=13">' },
  { name: 'strip css/polish-batch.css', cite: 'settings.html:22 (sheet 13 of 19)', line: '  <link rel="stylesheet" href="/css/polish-batch.css?v=34">' },
  { name: 'strip css/project-header.css', cite: 'settings.html:23 (sheet 14 of 19)', line: '  <link rel="stylesheet" href="/css/project-header.css?v=54">' },
  { name: 'strip css/devboard.css', cite: 'settings.html:24 (sheet 15 of 19)', line: '  <link rel="stylesheet" href="/css/devboard.css?v=52">' },
  { name: 'strip css/misc.css', cite: 'settings.html:25 (sheet 16 of 19)', line: '  <link rel="stylesheet" href="/css/misc.css?v=29">' },
  { name: 'strip css/themes.css', cite: 'settings.html:26 (sheet 17 of 19)', line: '  <link rel="stylesheet" href="/css/themes.css?v=10">' },
  { name: 'strip css/claude-dark-theme.css', cite: 'settings.html:27 (sheet 18 of 19)', line: '  <link rel="stylesheet" href="/css/claude-dark-theme.css?v=35">' },
  { name: 'strip css/rtl.css', cite: 'settings.html:29 (sheet 19 of 19 — rtl LAST in the web cascade; it rides inside the island bundle)', line: '  <link rel="stylesheet" href="/css/rtl.css?v=5">' },
  // The web shell scripts (settings.html:31-58 @ the pin). KEPT between them:
  // /vendor/htmx.min.js (31 — the page's OWN transport, the S24 keep class:
  // #taglist's hx-get + the chips' hx-delete + the create form's hx-post)
  // + settings-page.js (45) + mcp-settings.js (46) + alpine.min.js (47 —
  // the page's OWN x-data contract, the spec's KEPT law) + jalaali (48)
  // + the restored chrome chain (app 49, touch-drag 51, nav 52, palette 53,
  // zen 55, micro 56, go-to 57) + the i18n trio (59/60) + the body-tail
  // image-resize.js (836 — the avatar's client-side square-crop).
  // STILL STRIPPED: idiomorph (zero hx-morph on the page — verified at the
  // pin), boot.js (desktop-theme.js + the shim own the pre-paint), hib-init
  // (desktop-nav.js re-owns its rail role), mobile-nav (N/A by platform),
  // install-prompt (the desktop is not a PWA).
  { name: 'strip vendor/idiomorph-ext.min.js (the page carries zero hx-morph attributes — verified at the pin)', cite: 'settings.html:32', line: '  <script src="/vendor/idiomorph-ext.min.js" defer></script>' },
  { name: 'strip js/boot.js (the web pre-paint boot — desktop-theme.js + the shim own it here)', cite: 'settings.html:33', line: '  <script src="/js/boot.js?v=7"></script>' },
  { name: 'strip js/hib-init.js (the web chrome wiring — desktop-nav.js re-owns its rail role)', cite: 'settings.html:50', line: '  <script src="/js/hib-init.js?v=15" defer></script>' },
  { name: 'strip js/mobile-nav.js (N/A by platform — D-07)', cite: 'settings.html:54', line: '  <script src="/js/mobile-nav.js?v=17" defer></script>' },
  { name: 'strip js/install-prompt.js (the PWA install banner — the desktop is not a PWA)', cite: 'settings.html:58', line: '  <script src="/js/install-prompt.js?v=1" defer></script>' },
]
const SETTINGS_STRIP_BLOCKS = []
const SETTINGS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (settings page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (settings page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (settings page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // THE D-08 HIDING STYLE (the audit's rows 25/26 + the admin link): the
    // gateway page hid these three selectors through the loopback's own
    // injected stylesheet (gateway/pages.go's hidingCSS); the island doc
    // owns the same hiding through a desktop-owned insert — the EXCLUDED
    // rows stay excluded (the owner tools are the markup's own hidden attr
    // too, but the clipper + the admin link need the style).
    name: 'insert the D-08 hiding style after the login css (the clipper + the owner tools + the admin link — the EXCLUDED rows stay excluded)',
    anchor: '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    insert: '  <style id="hibana-desktop-inject">#owner-tools,#settings-clipper,[data-admin-link]{display:none !important}</style>',
    position: 'after',
  },
  {
    // The S24 keep-class anchor law: the head's first KEPT script is the
    // page's own transport (htmx); the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (settings page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // M42/G03 (D-206, the theme bridge): the bridge tag lands right AFTER the
    // kept web controller + BEFORE alpine.min.js — the listener-order law:
    // the shim's alpine:init drain registers the WEB 'theme' first, then this
    // deferred tag's own alpine:init listener re-registers the bridged
    // component — the LAST registration before Alpine's tree walk wins.
    name: 'insert the desktop theme-settings bridge after the settings controller (M42/G03, D-206)',
    cite: 'settings.html — the island theme row bridges to the Go SetTheme binding (the generated js/desktop-theme-settings.js)',
    anchor: '<script src="/js/settings-page.js?v=28" defer></script>',
    insert: '  <script src="/js/desktop-theme-settings.js?v=1" defer></script>',
    position: 'after',
  },
  {
    // THE GATE ANCHOR IS THE MAIN MOUNT, not the page-loader: the pin's own
    // bytes carry the skip-link + the page-loader div INSIDE the P0 comment
    // block (settings.html:34-44 — the web's own markup bug, mirrored
    // verbatim under the byte-parity law; the loader never renders on the
    // live web page either), so the project page's loader anchor is DEAD
    // here and <body> appears twice (the comment's own text says
    // "<body>"). The main mount is the body's first rendered element.
    name: "insert the login gate markup before the page's main mount (settings page)",
    anchor: '<main class="shell narrow" id="main" tabindex="-1">',
    insert: '__SETTINGS_GATE__',
    position: 'before',
  }
]
const SETTINGS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateSettingsHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of SETTINGS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('SETTINGS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — settings.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [settings] ' + op.name)
  }
  for (const op of SETTINGS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('SETTINGS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [settings] ' + op.name)
  }
  for (const op of SETTINGS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('SETTINGS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — settings.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__SETTINGS_GATE__' ? SETTINGS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [settings] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---- notifications.html (the Notifications page — M25d, decision 133's
// page embed: the owner's four-part order part D — the LAST section-A
// gateway page, the register's "the thin still-gateway page") -------------
// M25d: the derived-feed page joins the island — the SAME pin 7f6e8fe3 (no
// re-pin; the pin-vs-main diff is empty, verified at the audit — no web half
// is in scope). The strip discipline is the M6 tasks/archive shape VERBATIM
// (the thinnest page class): the 19 shared-sheet links (notifications.html:10-28
// @ the pin — the same set + the same ?v= numbers as the M6 list, contiguously
// placed; manrope at 29) replaced by the ONE board-bundle insert; htmx KEPT
// (the page's OWN transport — #notif-body's hx-get=/api/notifications, the
// S24 sparks class: the M14-owned fragment arm answers it through the router);
// ALPINE STRIPPED (the page carries ZERO x-data attributes — verified at the
// pin, the M17b boards' class); idiomorph STRIPPED (zero hx-morph — the swap
// is innerHTML); boot.js (desktop-theme.js + the shim own the pre-paint),
// hib-init.js (desktop-nav.js re-owns the rail role), mobile-nav.js (D-07) +
// install-prompt.js (the desktop is not a PWA) STRIPPED; the restored chrome
// chain KEPT (queue + app + touch-drag + the i18n trio + nav + palette + zen
// + micro + go-to — the M9 keep-set) + the page's OWN controller
// notifications-page.js (the body-tail, v2). The page has NO D-08 subject
// (no owner-tools/clipper/admin-link in its own markup — verified at the pin;
// the rail's own admin row is desktop-nav.js's role-gated branch, the M9 law
// on every island page). <body> appears exactly ONCE (line 48 — no
// comment-swallow bug here, unlike settings.html's own P0 find) and the main
// mount is the tasks.html twin (<main class="shell" id="main">).
const NOTIFICATIONS_STRIP_LINES = m6StripOps('notifications', [])
const NOTIFICATIONS_STRIP_BLOCKS = []
const NOTIFICATIONS_INSERTS = [
  {
    name: 'insert the /icon.svg favicon link after the viewport meta (notifications page)',
    anchor: '<meta name="viewport" content="width=device-width, initial-scale=1">',
    insert: '  <link rel="icon" type="image/svg+xml" href="/icon.svg">',
    position: 'after',
  },
  {
    name: 'insert the /css/board-bundle.css link before the manrope font sheet (notifications page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/board-bundle.css?v=15">',
    position: 'before',
  },
  {
    name: 'insert /css/desktop-login.css after the manrope font sheet (notifications page)',
    anchor: '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
    insert: '  <link rel="stylesheet" href="/css/desktop-login.css?v=3">',
    position: 'after',
  },
  {
    // The S24 keep-class anchor law: the head's first KEPT script is the
    // page's own transport (htmx); the desktop chain anchors BEFORE it.
    name: 'insert the desktop-owned script block (theme + shim + audio + wake + login + nav) before htmx (notifications page)',
    anchor: '<script src="/vendor/htmx.min.js" defer></script>',
    insert: '<script src="/js/desktop-theme.js"></script>\n<script src="/js/desktop-shim.js"></script>\n<script src="/js/desktop-audio.js"></script>\n<script src="/js/desktop-wake.js"></script>\n<script src="/js/desktop-login.js"></script>\n<script src="/js/desktop-nav.js"></script>',
    position: 'before',
  },
  {
    // The gate anchors after <body> — the tasks.html shape (the pin's own
    // bytes carry the skip-link + the page-loader + [data-nav] as REAL
    // elements after <body>, so the anchor is live here).
    name: 'insert the login gate markup after <body> (notifications page)',
    anchor: '<body>',
    insert: '__NOTIFICATIONS_GATE__',
    position: 'after',
  }
]
const NOTIFICATIONS_LOGIN_GATE = SADHANA_LOGIN_GATE

function generateNotificationsHtml(html) {
  const lines = html.split('\n')
  const log = []
  for (const op of NOTIFICATIONS_STRIP_LINES) {
    const hits = lines.filter((l) => l.trim() === op.line.trim())
    if (hits.length !== 1) {
      fail('NOTIFICATIONS HTML op "' + op.name + '" (' + op.cite + ') matched ' + hits.length +
        ' lines (expected exactly 1) at ref ' + PIN_REF + ' — notifications.html drifted; re-record the op in sync-island.mjs (guide §3.3.4).')
    }
    const idx = lines.findIndex((l) => l.trim() === op.line.trim())
    lines.splice(idx, 1)
    log.push('stripped : [notifications] ' + op.name)
  }
  for (const op of NOTIFICATIONS_STRIP_BLOCKS) {
    const n = lines.join('\n').split(op.find).length - 1
    if (n !== 1) {
      fail('NOTIFICATIONS HTML op "' + op.name + '" matched ' + n + ' times (expected exactly 1) at ref ' + PIN_REF + '.')
    }
    const joined = lines.join('\n').replace(op.find, '')
    lines.length = 0
    lines.push(...joined.split('\n'))
    log.push('stripped : [notifications] ' + op.name)
  }
  for (const op of NOTIFICATIONS_INSERTS) {
    const hits = lines.map((l, i) => (l.includes(op.anchor) ? i : -1)).filter((i) => i !== -1)
    if (hits.length !== 1) {
      fail('NOTIFICATIONS HTML op "' + op.name + '": anchor found ' + hits.length +
        ' times (expected exactly 1) at ref ' + PIN_REF + ' — notifications.html drifted; re-record the anchor in sync-island.mjs.')
    }
    const insert = op.insert === '__NOTIFICATIONS_GATE__' ? NOTIFICATIONS_LOGIN_GATE : op.insert
    const insertAt = op.position === 'after' ? hits[0] + 1 : hits[0]
    lines.splice(insertAt, 0, insert)
    log.push('inserted: [notifications] ' + op.name)
  }
  return { html: lines.join('\n'), log }
}

// ---------------------------------------------------------------------------
// The seam patches (guide §4.1 the verified sites / §4.2 the patch strategy).
// Each is an EXACT recorded string replace applied to the COPY in dist — hibana-source
// is never touched. A miss = web drift = the sync FAILS LOUDLY (the tripwire).
// The callers' opts objects (cache:'no-store', headers, signal) are kept INTACT in the
// copies — since S17b hibanaFetch FORWARDS them to the real same-origin fetch (the
// web's own semantics are the desktop's contract); before S17b the bridge swallowed
// them and the Go client owned caching, the cookie jar, the Origin header on writes,
// the ETag store and the 3s+retry contract Go-side (guide §4.2.1/§5.1).
// S258 (FE-11): the old site 12 — the clear-done per-task DELETE fan-out — is
// RETIRED web-side (the board's "Clear done" rides ONE bulk POST
// …/devtasks/clear-done through B().api(), the devboard choke point = site 1), so
// its patch is DELETED here and board-page.js's seam count goes 4 → 3 (verifyDist
// re-pinned). 11 recorded sites now: 7 fetch + 2 XHR in devboard.js, 3 in
// board-page.js.
// ---------------------------------------------------------------------------
const SEAM_PATCHES = [
  // ---- devboard.js ----
  {
    file: 'js/devboard.js',
    name: 'api() choke point — devboard.js:33 (guide §4.1 site 1, §4.2.1)',
    find: "    const send = (signal) => fetch(path, { ...opts, cache: 'no-store', signal })",
    replace: "    const send = (signal) => window.hibanaFetch(path, { ...opts, cache: 'no-store', signal })",
  },
  {
    file: 'js/devboard.js',
    name: 'label manager: GET /api/tags — devboard.js:1288 (guide §4.1 site 2)',
    find: "const res = await fetch('/api/tags', { cache: 'no-store' })",
    replace: "const res = await window.hibanaFetch('/api/tags', { cache: 'no-store' })",
  },
  {
    // S211 (owner: "create new label") — the create-label POST /api/tags {name,color}.
    // This fetch site is NEW since the 7a3198b pin; re-recorded here so the island's
    // hibanaFetch seam covers it (the bare-fetch tripwire would otherwise fail).
    file: 'js/devboard.js',
    name: 'label manager: POST create /api/tags — devboard.js:1404 (S211; guide §4.1 site 2b)',
    find: "var res = await fetch('/api/tags', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: name, color: createColor }) })",
    replace: "var res = await window.hibanaFetch('/api/tags', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: name, color: createColor }) })",
  },
  {
    file: 'js/devboard.js',
    name: 'label manager: PATCH rename (merge-on-collide) — devboard.js:1344 (guide §4.1 site 3)',
    find: "const res = await fetch('/api/tags/' + id, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: name }) })",
    replace: "const res = await window.hibanaFetch('/api/tags/' + id, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: name }) })",
  },
  {
    file: 'js/devboard.js',
    name: 'label manager: PATCH recolor — devboard.js:1360 (guide §4.1 site 4)',
    find: "const res = await fetch('/api/tags/' + id, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ color: sw.dataset.color }) })",
    replace: "const res = await window.hibanaFetch('/api/tags/' + id, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ color: sw.dataset.color }) })",
  },
  {
    file: 'js/devboard.js',
    name: 'label manager: POST merge — devboard.js:1380 (guide §4.1 site 5)',
    find: "const res = await fetch('/api/tags/' + id + '/merge', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ into: into }) })",
    replace: "const res = await window.hibanaFetch('/api/tags/' + id + '/merge', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ into: into }) })",
  },
  {
    // S232 (delete any label): the DELETE grew the force expression — a USED label
    // rides ?force=1 (the confirm dialog's cascade request); unused stays bare.
    file: 'js/devboard.js',
    name: 'label manager: DELETE tag (+?force=1 when used) — devboard.js:1488 (S232; guide §4.1 site 6)',
    find: "const res = await fetch('/api/tags/' + id + (used ? '?force=1' : ''), { method: 'DELETE' })",
    replace: "const res = await window.hibanaFetch('/api/tags/' + id + (used ? '?force=1' : ''), { method: 'DELETE' })",
  },
  {
    // XHR site 1 of 2 — the raw-bytes upload path (S208 uploader). Unique context: the
    // FileReader onload that stages base64 bytes.
    file: 'js/devboard.js',
    name: 'uploader XHR (raw path) — devboard.js:337 (guide §4.1 site 7, §4.2.3)',
    find: "      reader.onload = () => {\n        const b64 = String(reader.result).split(',')[1]\n        const xhr = new XMLHttpRequest()",
    replace: "      reader.onload = () => {\n        const b64 = String(reader.result).split(',')[1]\n        const xhr = new window.hibanaXHR()",
  },
  {
    // XHR site 2 of 2 — the ≤1600px WebP-resized upload path. Unique context: the
    // small-file raw-continue branch above it.
    file: 'js/devboard.js',
    name: 'uploader XHR (resized path) — devboard.js:367 (guide §4.1 site 8, §4.2.3)',
    find: "          if (!main) { pendingThumb = thumb; reader.readAsDataURL(file); return } // small file — raw bytes + tile\n          if (prepareAborted) return reject(new Error('aborted'))\n          const xhr = new XMLHttpRequest()",
    replace: "          if (!main) { pendingThumb = thumb; reader.readAsDataURL(file); return } // small file — raw bytes + tile\n          if (prepareAborted) return reject(new Error('aborted'))\n          const xhr = new window.hibanaXHR()",
  },
  // ---- board-page.js ----
  {
    file: 'js/board-page.js',
    name: 'project switcher: GET /api/projects?sort=recent — board-page.js:287 (guide §4.1 site 9)',
    find: "const r = await fetch('/api/projects?sort=recent')",
    replace: "const r = await window.hibanaFetch('/api/projects?sort=recent')",
  },
  {
    file: 'js/board-page.js',
    name: 'delete confirm: DELETE /api/devtasks/:id — board-page.js:579 (guide §4.1 site 10)',
    find: "const r = await fetch('/api/devtasks/' + id, { method: 'DELETE' })",
    replace: "const r = await window.hibanaFetch('/api/devtasks/' + id, { method: 'DELETE' })",
  },
  {
    file: 'js/board-page.js',
    name: 'archive-done: POST /api/projects/:id/devtasks/archive-done — board-page.js:741 (guide §4.1 site 11)',
    find: "fetch('/api/projects/' + projectId + '/devtasks/archive-done', { method: 'POST' })",
    replace: "window.hibanaFetch('/api/projects/' + projectId + '/devtasks/archive-done', { method: 'POST' })",
  },
  // S258 (FE-11): the OLD site 12 lived here — the clear-done per-task DELETE
  // fan-out (Promise.all(ids.map((id) => fetch('/api/devtasks/' + id, …)))) —
  // RETIRED web-side in the same round: the board's "Clear done" now rides ONE
  // bulk POST /api/projects/:id/devtasks/clear-done through B().api() (the
  // devboard.js choke point = site 1 above), so the patch is deleted and the
  // board-page.js seam count goes 4 → 3. Zero Go changes: the bridge's Request
  // allow-lists any /api/ POST (internal/ui/bindings.go:481).

  // ---- sadhana-page.js (S19 — the To-do embed's TWO transport-adjacent seams) ----
  // The page's 10 fetch() sites stay NATIVE (the router's same-origin path is
  // the transport since S17b — no hibanaFetch rewrites); these two seams are
  // the BOOT-CONTRACT ones (the behaviors that would fight the desktop's own
  // chrome if left verbatim):
  {
    // The unauthed boot: the web page redirects to /login.html (the web's own
    // login page). On the island, the desktop's login GATE (HTML_LOGIN_GATE +
    // js/desktop-login.js — the M2 pick) already overlays the page when the
    // shell serves data-desktop-authed=false; a navigation to /login.html
    // would hand the login to the GATEWAY page (online-only — the gate would
    // be bypassed entirely, and offline the user would land on the offline
    // page with no way to reach the app). Neutralized: the page quietly stops
    // booting; the gate owns the login; its success reload re-boots the page
    // with a live session.
    file: 'js/sadhana-page.js',
    name: "unauthed boot: the /login.html redirect neutralized — the island's own login gate owns it (sadhana-page.js:1912)",
    find: "  if(!me||!me.user){location.href='/login.html';return;}",
    replace: "  if(!me||!me.user){return; /* S19 island seam: the desktop login gate owns the unauthed boot */}",
  },
  {
    // The init-time theme call: applyTheme(PREFS.theme==='claude-dark') reads
    // the WEB's localStorage('hibana-theme') + the OS scheme fallback and then
    // SETS data-theme — it would CLOBBER desktop-theme.js's pre-paint (the Go
    // meta row is the one source of truth; a claude-dark account on a light-OS
    // machine with no WebView localStorage would flash to light here).
    // desktop-theme.js + the serve-time stamping own the theme; the page keeps
    // its own updateThemeLabel() (which READS data-theme — the authority) and
    // toggleTheme() (dead code on the current page — the toggle lives in the
    // stripped chrome).
    file: 'js/sadhana-page.js',
    name: "init theme call neutralized — desktop-theme.js owns the pre-paint (sadhana-page.js:1929)",
    find: "  applyTheme(PREFS.theme==='claude-dark');",
    replace: "  /* S19 island seam: desktop-theme.js owns the pre-paint theme (the Go meta row); the page must not clobber data-theme */",
  },
  // S289: the go-to.js seam is DELETED — the web-side twin (hibana-source 95c20fbb,
  // v0.4.1.70) adopted this seam's EXACT recorded shape byte-for-byte
  // (`const __pill = hintPill; requestAnimationFrame(() => __pill.classList.add('visible'))`),
  // so the island's go-to.js is now copied VERBATIM from the web (web-identical —
  // the desktop-owned byte delta closes; the race's record: RECON §40.5, the
  // close: RECON §41). The patch rule is retired the same way the S258 board-page
  // clear-done rule was when the web retired its subject matter.
  // ---- app.js (M9 — the chrome restoration's FOUR seams; the S19/S24 discipline
  // applied to the restored web shell: each is an exact recorded replace, and each
  // exists because the desktop-owned chain owns the contract the web shell would
  // otherwise fight for) ----
  {
    // Seam 1 — the pre-paint theme: app.js's top-level block re-resolves the theme
    // from localStorage + the OS scheme and SETS data-theme at evaluation time,
    // clobbering desktop-theme.js's Go-meta resolution (the sadhana-page.js:1929
    // twin). The patch resolves dataset-first: the Go-stamped attribute IS the
    // authority, so the block re-asserts the same value (a no-op) instead of
    // flipping it. On the pure web the behavior is identical (dataset.theme is
    // always set there by boot.js/app.js itself).
    file: 'js/app.js',
    name: "the top-level theme block resolves dataset-first — desktop-theme.js owns the pre-paint (app.js:68)",
    find: "try {\n  let savedTheme = localStorage.getItem('hibana-theme')",
    replace: "try {\n  /* M9 island seam: desktop-theme.js (the Go meta row) owns the pre-paint; read the live attribute — never localStorage/OS */\n  let savedTheme = document.documentElement.dataset.theme || localStorage.getItem('hibana-theme')",
  },
  {
    // Seam 1b — currentTheme() reads localStorage + OS; the rail's paint + the
    // toggle's next-flip must derive from the live attribute (the Go authority),
    // or the rail's icon can disagree with the rendered page (a claude-dark
    // account on a light-OS machine would paint SUN on a dark page).
    file: 'js/app.js',
    name: "currentTheme() reads the live data-theme first (app.js:188)",
    find: "    const saved = localStorage.getItem('hibana-theme') || 'system'",
    replace: "    const saved = document.documentElement.dataset.theme || localStorage.getItem('hibana-theme') || 'system'",
  },
  {
    // Seam 1c — the OS-scheme live listener: desktop-theme.js carries its own
    // matchMedia listener (the data-desktop-theme pref drives it); app.js's
    // twin would double-flip off the WEB's localStorage key. Neutralized.
    file: 'js/app.js',
    name: "the OS-scheme live listener neutralized — desktop-theme.js owns the live system resolution (app.js:235-242)",
    find: "  try {\n    matchMedia('(prefers-color-scheme: dark)').addEventListener?.('change', () => {\n      if ((localStorage.getItem('hibana-theme') || 'system') === 'system') {\n        setTheme('system')\n        paintThemeButton()\n      }\n    })\n  } catch { /* older browsers without matchMedia listeners resolve per-load instead */ }",
    replace: "  try {\n    /* M9 island seam: desktop-theme.js owns the live OS-scheme resolution (its own listener + the Go pref) — this twin would double-flip */\n  } catch { /* older browsers without matchMedia listeners resolve per-load instead */ }",
  },
  {
    // Seam 2 — the identity hook: app.js defines window.__hibanaMe as a
    // /api/auth/me FETCH; desktop-login.js (blocking, earlier) owns the hook as
    // the Go AuthState bridge (the M3 round: the direct fetch never fires on
    // the island). The guard keeps the desktop's definition.
    file: 'js/app.js',
    name: "window.__hibanaMe definition guarded — desktop-login.js owns the identity hook (app.js:151)",
    find: "window.__hibanaMe = (force) => {",
    replace: "if (!window.__hibanaMe) window.__hibanaMe = (force) => { /* M9 island seam: the Go AuthState hook (desktop-login.js) owns the identity */",
  },
  {
    // Seam 3 — the 401 bounce: app.js's handle401 redirects to /login.html (the
    // WEB login page — a gateway surface). On the island the desktop's own login
    // GATE owns the 401 recovery (desktop-login.js's hibana:auth-required flow:
    // the gate reopens with the expiry note; a successful sign-in reloads). The
    // sadhana-page.js:1912 twin: the redirect is neutralized, the truth value
    // (true — the 401 WAS handled) survives for the callers' guards.
    file: 'js/app.js',
    name: "handle401's /login.html bounce neutralized — the island's login gate owns the 401 recovery (app.js:499-506)",
    find: "      if (!window.__hibanaLoginBounce) {\n        window.__hibanaLoginBounce = true\n        window.location.href = '/login.html?next=' + encodeURIComponent(location.pathname + location.search)\n      }\n      return true",
    replace: "      /* M9 island seam: the desktop's login gate (desktop-login.js, the hibana:auth-required flow) owns the 401 recovery — the web's /login.html bounce would bypass it */\n      return true",
  },
  {
    // Seam 4 — the window.hibana ownership: app.js REPLACES window.hibana with
    // its IIFE's object; the seam-shim's toast/confirm/focusTrap (1:1 ports of
    // app.js's own) must stay the owners (the M9 watch-out (a) law — never
    // double-own). The IIFE is renamed to a local, its object merged OVER the
    // shim's three, and the merged object becomes window.hibana (app.js's full
    // surface + the shim's implementations of the three).
    file: 'js/app.js',
    name: "window.hibana = the web shell's object MERGED onto the seam-shim's — the shim's toast/confirm/focusTrap stay the owners (app.js:173)",
    find: "window.hibana = (() => {",
    replace: "const __hibanaWebShell = (() => { /* M9 island seam: assigned to window.hibana below, merged onto the shim's object */",
  },
  {
    // Seam 4b — the closing half: after the IIFE returns, merge + assign.
    file: 'js/app.js',
    name: "the merge tail: window.hibana = __hibanaWebShell with the shim's toast/confirm/focusTrap kept (app.js:4416-4417)",
    find: "  return { toast, confirm, focusTrap, handle401, openQuickAdd, openProjectAdd, openTaskAdd, setTheme, toggleTheme, paintThemeButton, currentTheme, esc }\n})()",
    replace: "  return { toast, confirm, focusTrap, handle401, openQuickAdd, openProjectAdd, openTaskAdd, setTheme, toggleTheme, paintThemeButton, currentTheme, esc }\n})()\n;(function () { /* M9 island seam: the seam-shim stays the owner of toast/confirm/focusTrap (identical 1:1 ports — single ownership) */\n  var shim = window.hibana || {}\n  if (shim.toast) __hibanaWebShell.toast = shim.toast\n  if (shim.confirm) __hibanaWebShell.confirm = shim.confirm\n  if (shim.focusTrap) __hibanaWebShell.focusTrap = shim.focusTrap\n  window.hibana = __hibanaWebShell\n})()",
  },
]

function applySeamPatches(fileMap) {
  const log = []
  for (const patch of SEAM_PATCHES) {
    const content = fileMap[patch.file]
    if (content == null) fail('seam patch "' + patch.name + '": file ' + patch.file + ' not in the copy map.')
    const occurrences = content.split(patch.find).length - 1
    if (occurrences === 0) {
      fail('seam patch "' + patch.name + '" — search string NOT FOUND at ref ' + PIN_REF +
        ' (web drift; guide §4.1 site list). Locate the moved site, re-record the exact find/replace in sync-island.mjs, re-run. Never hand-edit dist.')
    }
    if (occurrences > 1) {
      fail('seam patch "' + patch.name + '" — search string matched ' + occurrences +
        ' sites (expected 1); the recorded context is no longer unique at ' + PIN_REF + '. Re-record with more context.')
    }
    fileMap[patch.file] = content.replace(patch.find, patch.replace)
    log.push('patched : ' + patch.name)
  }
  return log
}

// ---------------------------------------------------------------------------
// desktop-shim.js — generated below into dist/js/ (guide §4.3: the M2-era NEW island
// file — v0.1.5/v0.1.6 added desktop-theme.js + desktop-sync.js + desktop-sync.css
// below). Written without template literals/backticks so it can nest in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_SHIM_JS = `// desktop-shim.js — the transport + toast + page-lifecycle shim for the embedded island.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
//
// WHAT THIS FILE OWNS (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §4.3 — the only NEW island
// file; loads BEFORE devboard.js/board-page.js):
//   1. window.hibanaFetch  — the fetch-compatible transport. SINCE S17b (the island
//      migration, spec §6.2's own retirement) a REAL same-origin fetch() through
//      the asset chain — the router is the asset-server's Handler fallback, so a
//      fetch('/api/…') from the island reaches Lane B/C on the same origin and the
//      in-process bridge dispatch is RETIRED. The sync rebinds the 11 recorded
//      call sites to it (guide §4.1/§4.2: 7 fetch + 2 XHR in devboard.js + 3 in
//      board-page.js — the SEAM_PATCHES list). Response shape mirrors fetch so
//      callers that check err.status keep working (devboard.js:54-63).
//   2. window.hibanaXHR    — the XMLHttpRequest-compatible upload proxy for the S208
//      uploader (devboard.js:337/:367). The Go streaming upload is spec'd in guide
//      §5.4; v0.1.15 wires it LIVE — the bound Upload call rides the same session/
//      Origin machinery as the fetch seam, and real byte progress flows back through
//      the hibana:upload-progress events (a dev island without the binding still
//      fails fast and LOUD with a named not-wired error).
//   3. window.hibana.toast — the app.js toast component contract (app.js:243-323 @
//      e6661c8), reimplemented 1:1 as WEB TOASTS (identical in WebView2 —
//      UI-UX-REPLICATION-SPEC.md §7.2). ZERO network use.
//   4. window.hibana.confirm — the S210 design-system confirm modal (app.js:339-400),
//      ported 1:1. v0.1.29 (S232): the island's five S210 confirm call sites — devboard.js's
//      task-editor delete (:1236) + label merge (:1465) + label delete (S232, :1485)
//      and board-page.js's archive-done/clear-done (:834/:853) — had NO
//      implementation here since the S210 round (app.js is stripped by §3.2, the
//      shim only carried toast), so every 'await window.hibana.confirm(...)' threw
//      "not a function" and the action died silently. The markup/classes are the
//      web modal's own (.hib-confirm-overlay/-card/is-danger/[data-hib-confirm]) —
//      components.css ships those styles in the island already, so it renders
//      identically; labels resolve through the island's i18n dict (EN fallbacks).
//   5. window.__hibanaPage — the minimal page-lifecycle consumer (mount + ctx.on),
//      ported verbatim from nav.js:24-54 + boot.js:185-208, BECAUSE guide §3.2 strips
//      nav.js, boot.js AND vendor/alpine.min.js — the only three owners of that
//      contract in the web app. board-page.js registers its page def through
//      window.__hibanaPage (board-page.js:1-2 self-stubs a queue); without a consumer
//      here the def stays queued forever and the island NEVER BOOTS. This is the one
//      addition beyond the guide's §4.3 skeleton trio, forced by the §3.2 strip list.
//   6. window.hibana.focusTrap — the S258 (FE-6, audit remediation Phase 7) shared
//      focus-trap + focus-restore helper, ported 1:1 from web app.js (hibana.focusTrap
//      @ 2f3aac14): Tab wraps past the last focusable back to the first (Shift+Tab the
//      mirror), a Tab issued while focus sits OUTSIDE the overlay is pulled back in,
//      and release() unbinds + restores focus to the remembered opener (best-effort —
//      document.contains guards a re-rendered opener; opts.restoreTo pins a more
//      precise opener; opts.restore === false skips the restore on purpose). The
//      shim's own confirm wires it (the superseded opener gets its focus back too);
//      the island's modal family calls it through the same guards the web uses
//      (devboard.js's editor modalTrap, board-page.js's task view + enlarge sheet,
//      sprint-page.js's strategy modal — every one degrade-safe if absent).
//
// WHAT IT MUST NEVER OWN (guide §4.3: "Owns NOTHING else"):
//   - No theme bootstrap (boot.js's job on the web — the desktop shell owns theme
//     natively, UI-UX §7.2 + guide §5.6). No service worker, no i18n (the i18n trio
//     carries it unchanged).
//   - M9 (the chrome restoration): the SOFT NAVIGATION + the COMMAND PALETTE + the
//     quick-add family are no longer the shim's "never-own" list — they are the KEPT
//     web shell's own (app.js + nav.js + command-palette.js ride the island pages,
//     seam-patched where they fight the desktop chain: app.js's window.hibana merge
//     keeps the shim's toast/confirm/focusTrap as the owners, its __hibanaMe
//     redefinition is guarded, its theme resolution reads the live attribute, and
//     handle401's login bounce is neutralized). The shim itself still owns none of
//     them.
//   - The __hibanaPage port below is SUPERSEDED on every island page by nav.js's own
//     consumer (identical semantics — the port was verbatim from nav.js:24-54; the
//     kept file re-owns the live registration; the port stays as an inert,
//     order-safe belt for a page that ever shipped without nav.js).
//   - No credentials, no cookie jar, no Origin forging (guide §4.4: since S17b the
//     fetch path IS the HTTP path — the router's proxy owns the cookie + the trusted
//     Origin on Lane C, and a same-origin fetch never needs them client-side; the
//     bound surface that remains is the XHR upload stream below, whose Request-
//     method sibling stays bound Go-side for its own callers).
//   - window.hibana.handle401 is deliberately NOT provided by the SHIM: app.js
//     (kept, seam-patched to never bounce) carries its own; M3's login gate owns
//     401 recovery (guide §5.5).
(function () {
  'use strict'

  // ------------------------------------------------------------------ bridge
  // Wails v2 generates window.go.<pkg>.<Struct>.<Method> for every bound Go method;
  // the pkg/Struct names belong to internal/ui/bindings.go (M2), so resolve
  // defensively, in this order (S17b: the fetch seam's own Request use is RETIRED —
  // the XHR upload proxy's Upload call is the resolver's one remaining consumer):
  //   1. window.go.desktop.API.<Method>  (the primary candidate)
  //   2. window.gohibana.api.<Method>    (the guide §4.3 fallback name)
  //   3. any window.go.<pkg>.API/api.<Method> (scan — survives the real package name)
  //   4. else null → callers throw a clear "bridge not wired" error.
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  // ------------------------------------------------------- window.hibanaFetch
  // fetch-compatible async fn — SINCE S17b A REAL HTTP DISPATCH (the island
  // migration, spec §6.2's own retirement): the transport is a same-origin
  // fetch() through the asset chain, where the ROUTER is already the
  // asset-server's Handler fallback — a fetch('/api/…') from the island
  // reaches Lane B (the local registry over the mirror) or Lane C (the
  // passthrough with the Go cookie jar + the trusted Origin) on the SAME
  // origin: no CORS, no cookie games, the in-process bridge dispatch retired
  // (the G1 proof + the online pages' own years on this chain are the
  // evidence the HTTP path carries bodies, streams and redirects). The
  // contract the island's call sites were written against is kept
  // byte-for-byte:
  //   - opts.method defaults to GET, uppercased;
  //   - opts.body: strings pass through (every island call site pre-stringifies via
  //     JSON.stringify); non-strings are stringified — never String()'d into
  //     '[object Object]';
  //   - opts.headers and opts.cache ('no-store') are FORWARDED to the real fetch
  //     (the callers' own always-fresh contract + the label posts' explicit
  //     Content-Type; both receivers parse raw JSON bodies regardless, so a
  //     headerless string body — the newproject create — is equally fine);
  //   - opts.signal is forwarded too — the web's abort semantics (devboard.js's
  //     8s GET deadline + its one AbortError retry) are the desktop's REAL
  //     semantics now, and the ALREADY-aborted pre-check below still rejects
  //     with the exact AbortError shape BEFORE any dispatch (a native fetch
  //     supplies its own mid-flight one);
  //   - the response body is buffered ONCE (a native Response body is
  //     single-consumption; the bridge's string body was not) so json() and
  //     text() stay callable as often as the bridge shape allowed;
  //   - returns { ok, status, headers.get('etag'), json(), text() } — the guide's
  //     exact shape, so err.status propagation survives the round-trip. THE
  //     ETAG DIVERGENCE, documented: Lane C strips validators from responses
  //     (decision 31) and the island's own call sites never read etags (only
  //     this headers.get shape mentions one) — the header returns null on the
  //     HTTP path (a Lane B arm that carries one flows through unchanged); the
  //     SHAPE stays, the VALUE is the documented divergence.
  window.hibanaFetch = async function (path, opts) {
    opts = opts || {}
    if (opts.signal && opts.signal.aborted) {
      const ab = new Error('The operation was aborted.')
      ab.name = 'AbortError'
      throw ab
    }
    const method = (opts.method || 'GET').toUpperCase()
    let body = null
    if (opts.body != null) body = typeof opts.body === 'string' ? opts.body : JSON.stringify(opts.body)
    const init = { method: method, body: body }
    if (opts.headers) init.headers = opts.headers
    if (opts.cache) init.cache = opts.cache
    if (opts.signal) init.signal = opts.signal
    const res = await fetch(path, init)
    const text = await res.text()
    return {
      ok: res.ok,
      status: res.status,
      headers: { get: (h) => (String(h).toLowerCase() === 'etag' ? res.headers.get('etag') : null) },
      json: async () => JSON.parse(text),
      text: async () => text,
    }
  }

  // --------------------------------------------------------- window.hibanaXHR
  // XMLHttpRequest-compatible upload proxy for devboard.js's uploader (the 2
  // 'new XMLHttpRequest()' sites, devboard.js:337/:367 at the pin). Implements
  // exactly the surface the uploader touches: open/send/setRequestHeader/abort,
  // upload.onprogress, onload/onerror/onabort/onreadystatechange, status,
  // responseText, readyState.
  //
  // v0.1.15 — THE M4 BRIDGE IS LIVE (guide §5.4; the owner's dogfood: "upload
  // file button exists and it shows a loading as well, but after the loading
  // ends, it doesn't show whether it was successful or not, because it doesn't
  // show the thumbnail of the uploaded picture"). send() calls the bound Go
  // Upload(callID, method, path, body, headers) → {status, body} — the SAME
  // session/Origin machinery the fetch seam rides — and the Go side STREAMS the
  // body with real byte progress: every 'hibana:upload-progress' Wails event
  // {id, loaded, total} is routed to the matching instance's upload.onprogress
  // (the per-request callID keys the registry — the uploader can run several
  // files in parallel against the SAME path, so the events cannot be addressed
  // by path). Without the bound method (a dev island, a stubbed runtime) send()
  // still fails fast and LOUD with the named not-wired error.
  var hibanaXHRSeq = 0
  var hibanaXHRLive = {} // callID → the in-flight instance (progress routing)
  if (window.runtime && typeof window.runtime.EventsOn === 'function') {
    window.runtime.EventsOn('hibana:upload-progress', function (p) {
      if (!p || typeof p !== 'object') return
      const x = hibanaXHRLive[p.id]
      if (!x || x._aborted) return
      if (typeof x.upload.onprogress === 'function') {
        try { x.upload.onprogress({ lengthComputable: true, loaded: p.loaded || 0, total: p.total || 0, type: 'progress' }) } catch (e) { /* a handler must never throw back into the uploader */ }
      }
    })
  }
  function HibanaXHR() {
    this.readyState = 0
    this.status = 0
    this.responseText = ''
    this.onreadystatechange = null
    this.onload = null
    this.onerror = null
    this.onabort = null
    this._id = 'up' + (++hibanaXHRSeq) + '-' + Date.now() // the progress event's correlation key
    this._method = null
    this._url = null
    this._headers = {}
    this._sent = false
    this._aborted = false
    this.upload = { onprogress: null } // devboard.js sets xhr.upload.onprogress
  }
  HibanaXHR.prototype.open = function (method, url) {
    this._method = method
    this._url = url
    this.readyState = 1
  }
  HibanaXHR.prototype.setRequestHeader = function (k, v) { this._headers[k] = v }
  HibanaXHR.prototype._drop = function () { delete hibanaXHRLive[this._id] }
  HibanaXHR.prototype.abort = function () {
    if (this._aborted) return
    this._aborted = true
    this._drop()
    this.readyState = 0
    if (typeof this.onabort === 'function') { try { this.onabort({ type: 'abort' }) } catch (e) { /* a handler must never throw back into the uploader */ } }
  }
  HibanaXHR.prototype.send = function (body) {
    if (this._sent) return
    this._sent = true
    const self = this
    if (this._aborted) return
    const bridge = resolveBoundMethod('Upload')
    if (!bridge) {
      // The bridge is not wired (a dev island outside the shell). Fire onerror
      // asynchronously, like a real XHR — devboard.js assigns its handlers BEFORE
      // send() but real XHR events are tasks.
      queueMicrotask(function () {
        self.readyState = 4
        self.status = 0
        const err = new Error('hibanaXHR: the streaming upload bridge (window.gohibana.api.Upload — guide §5.4) is not wired in this runtime; the desktop board cannot upload attachments here.')
        err.name = 'HibanaUploadBridgeNotWired'
        self._error = err
        if (typeof self.onerror === 'function') { try { self.onerror({ type: 'error', error: err }) } catch (e) { /* ditto */ } }
        if (typeof self.onreadystatechange === 'function') { try { self.onreadystatechange() } catch (e) { /* ditto */ } }
      })
      return
    }
    // The M4 contract (guide §5.4): Upload(callID, method, path, body, headers)
    // → { status, body } — the callID routes the Go-side progress events back
    // to THIS instance through the registry above.
    hibanaXHRLive[self._id] = self
    Promise.resolve()
      .then(function () { return bridge(self._id, self._method || 'POST', self._url, body, self._headers) })
      .then(function (res) {
        if (self._aborted) return
        self._drop()
        self.readyState = 4
        self.status = res && typeof res.status === 'number' ? res.status : 0
        self.responseText = res && res.body != null ? String(res.body) : ''
        const good = self.status >= 200 && self.status < 300
        if (good && typeof self.onload === 'function') { try { self.onload({ type: 'load' }) } catch (e) { /* ditto */ } }
        if (!good && typeof self.onerror === 'function') { try { self.onerror({ type: 'error' }) } catch (e) { /* ditto */ } }
        if (typeof self.onreadystatechange === 'function') { try { self.onreadystatechange() } catch (e) { /* ditto */ } }
      })
      .catch(function () {
        if (self._aborted) return
        self._drop()
        self.readyState = 4
        self.status = 0
        if (typeof self.onerror === 'function') { try { self.onerror({ type: 'error' }) } catch (e) { /* ditto */ } }
      })
  }
  window.hibanaXHR = HibanaXHR

  // -------------------------------------------------------- window.hibana.toast
  // The app.js toast recipe, ported 1:1 (app.js:243-323 @ e6661c8; guide §4.3 cites
  // app.js:253-317 + app.js:247 for the Undo-must-stay-a-button rule). Contract:
  //   toast(message, kind = 'info', ms, actions = null)
  //   - kind 'ok'   → the S105 pastel-green variant: .toast-msg-row (check glyph +
  //     message + action buttons) + a .toast-x dismiss anchored TOP-RIGHT;
  //   - kind 'err'  → PERSISTENT by default (ms = 0 — stays until dismissed);
  //     other kinds auto-dismiss at 4000ms;
  //   - actions: [{ label, onClick, kind }] — kind 'primary' keeps the solid button,
  //     else .ghost; an Undo stays a REAL BUTTON (UI-UX §7.2), and clicking an action
  //     dismisses the toast after invoking it;
  //   - message renders via innerHTML (app.js's H2 contract — links allowed), so
  //     callers own escaping; the island's call sites esc()/B().esc() their
  //     interpolations (devboard.js:67, board-page.js:581);
  //   - exactly ONE toast at a time (the previous #toast is removed first).
  // Styling ships in the island's CSS manifest (components.css:252-319, polish-ui.css,
  // polish-batch.css) — identical in WebView2. ZERO network use.
  function toast(message, kind, ms, actions) {
    if (kind === undefined || kind === null) kind = 'info'
    if (ms === undefined) ms = kind === 'err' ? 0 : 4000 // errors persist by default
    const old = document.getElementById('toast')
    if (old) old.remove()
    const el = document.createElement('div')
    el.id = 'toast'
    el.className = 'toast ' + kind
    el.setAttribute('role', 'status')
    const makeAction = function (a) {
      const btn = document.createElement('button')
      btn.className = a.kind === 'primary' ? '' : 'ghost'
      btn.textContent = a.label
      btn.addEventListener('click', () => { try { a.onClick?.() } catch (e) { /* the app.js contract: a broken action never blocks dismissal */ } el.remove() })
      return btn
    }
    const makeDismiss = function (className) {
      const d = document.createElement('button')
      d.className = className
      d.setAttribute('aria-label', 'Dismiss')
      d.innerHTML = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg>'
      d.addEventListener('click', () => el.remove())
      return d
    }
    if (kind === 'ok') {
      const row = document.createElement('div')
      row.className = 'toast-msg-row'
      const check = document.createElement('span')
      check.className = 'toast-check'
      check.setAttribute('aria-hidden', 'true')
      check.innerHTML = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4.5 12.5l5 5L19.5 7"/></svg>'
      row.appendChild(check)
      const msg = document.createElement('span')
      msg.className = 'toast-msg'
      msg.innerHTML = message
      row.appendChild(msg)
      if (Array.isArray(actions)) for (const a of actions) row.appendChild(makeAction(a))
      el.appendChild(row)
      el.appendChild(makeDismiss('toast-x'))
    } else {
      const msg = document.createElement('span')
      msg.className = 'toast-msg'
      msg.innerHTML = message
      el.appendChild(msg)
      if (Array.isArray(actions)) for (const a of actions) el.appendChild(makeAction(a))
      el.appendChild(makeDismiss('ghost danger'))
    }
    document.body.appendChild(el)
    if (ms > 0) setTimeout(() => { if (el.parentNode) el.remove() }, ms)
  }
  // ------------------------------------------------ window.hibana.confirm
  // The S210 design-system confirm modal, ported 1:1 from app.js:339-400 (see the
  // header's item 4 for WHY the island needs it here). Contract (identical):
  //   confirm(message, { title?, danger?, confirmLabel?, cancelLabel? }) -> Promise<boolean>
  // One overlay at a time (a second call supersedes — the first resolves false);
  // Escape cancels, Enter confirms, backdrop click cancels; message + labels are
  // escaped (they render as text, never HTML); the danger grammar paints the OK
  // button in the danger palette. The styles are the island's OWN components.css
  // (.hib-confirm-* — byte-identical to the web modal, WebView2 renders it as-is).
  var escText = function (s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (ch) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]
    })
  }
  var hibLabel = function (key, fb) {
    try {
      var v = window.hibanaI18n && typeof window.hibanaI18n.t === 'function' ? window.hibanaI18n.t(key) : null
      return v && v !== key ? v : fb
    } catch (e) { return fb }
  }
  var confirmOverlay = null
  // --------------------------------------- window.hibana.focusTrap (S258/FE-6)
  // The ONE shared focus-trap + focus-restore helper, ported 1:1 from web app.js
  // (@ 2f3aac14 — the S258 UI/UX-polish round). The web's app.js is stripped from
  // the island (§3.2), so the shim owns the contract — the established toast/
  // confirm pattern. Callers: the shim's own confirm below + the island's modal
  // family (devboard.js's editor, board-page.js's task view + enlarge sheet,
  // sprint-page.js's strategy modal — all through the same
  // 'if (window.hibana && window.hibana.focusTrap)' guards the web uses, degrade-safe).
  //   focusTrap(overlay, { restoreTo?, restore? }) -> release()
  var FOCUSABLE_SEL = 'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
  function focusTrap(overlay, opts) {
    if (!(overlay instanceof Element)) return function () {}
    var o = opts || {}
    var prev = o.restoreTo instanceof Element ? o.restoreTo : (document.activeElement instanceof Element ? document.activeElement : null)
    var focusables = function () {
      return Array.prototype.filter.call(overlay.querySelectorAll(FOCUSABLE_SEL), function (el) {
        // visible = has layout (the hidden overlay's own display:none makes every
        // child answer false — the trap is only consulted while open anyway)
        return el.offsetWidth > 0 || el.offsetHeight > 0 || el.getClientRects().length > 0
      })
    }
    var onKeydown = function (e) {
      if (e.key !== 'Tab' || e.ctrlKey || e.metaKey || e.altKey) return
      var list = focusables()
      if (!list.length) { e.preventDefault(); return }
      var first = list[0]
      var last = list[list.length - 1]
      var active = document.activeElement
      if (!overlay.contains(active)) { e.preventDefault(); first.focus(); return } // escaped → pull back in
      if (e.shiftKey && (active === first || !overlay.contains(active))) { e.preventDefault(); last.focus() }
      else if (!e.shiftKey && active === last) { e.preventDefault(); first.focus() }
    }
    overlay.addEventListener('keydown', onKeydown)
    var released = false
    return function release() {
      if (released) return
      released = true
      overlay.removeEventListener('keydown', onKeydown)
      if (o.restore === false) return
      if (prev && document.contains(prev)) { try { prev.focus() } catch (e) { /* detached/unfocusable — leave focus where the browser has it */ } }
    }
  }
  function confirm(message, opts) {
    var o = opts || {}
    var title = o.title ? escText(o.title) : ''
    var confirmLabel = o.confirmLabel ? escText(o.confirmLabel) : (o.danger ? hibLabel('common.delete', 'Delete') : hibLabel('common.ok', 'OK'))
    var cancelLabel = o.cancelLabel ? escText(o.cancelLabel) : hibLabel('common.cancel', 'Cancel')
    if (confirmOverlay) {
      if (confirmOverlay._resolve) confirmOverlay._resolve(false)
      if (confirmOverlay._releaseTrap) confirmOverlay._releaseTrap() // S258 (FE-6): the superseded opener gets its focus back too
      confirmOverlay.remove()
      confirmOverlay = null
    }
    return new Promise(function (resolve) {
      var overlay = document.createElement('div')
      overlay.className = 'hib-confirm-overlay'
      overlay.setAttribute('role', 'dialog')
      overlay.setAttribute('aria-modal', 'true')
      overlay.setAttribute('aria-labelledby', title ? 'hib-confirm-title' : 'hib-confirm-msg')
      var card = document.createElement('div')
      card.className = 'hib-confirm-card' + (o.danger ? ' is-danger' : '')
      var iconSvg = o.danger
        ? '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0Z"/></svg>'
        : '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 9v4M12 17h.01"/><circle cx="12" cy="12" r="9"/></svg>'
      card.innerHTML =
        // S233 (the owner ask: every modal carries a close on its top right):
        // the head row — title (when present) on the inline start, the ✕ on
        // the inline end. The ✕ is the cancel path's corner twin (close(false))
        // with its OWN data value (the e2e cancel locators stay single-match);
        // kept 1:1 with app.js's confirm (the drift gate pins the twins).
        '<div class="hib-confirm-head">' +
          (title ? '<h2 class="hib-confirm-title" id="hib-confirm-title">' + iconSvg + title + '</h2>' : '') +
          '<button type="button" class="ghost hib-confirm-x" data-hib-confirm="x" aria-label="' + hibLabel('common.close', 'Close') + '">✕</button>' +
        '</div>' +
        '<p class="hib-confirm-message" id="hib-confirm-msg">' + escText(message) + '</p>' +
        '<div class="hib-confirm-actions">' +
          '<button type="button" class="ghost" data-hib-confirm="cancel">' + cancelLabel + '</button>' +
          '<button type="button" data-hib-confirm="ok">' + confirmLabel + '</button>' +
        '</div>'
      // M30 (item 8, the owner's DELETE-button find — the shim's 1:1 twin of the
      // web app.js:436-443 fix this re-pin consumes): the plain 'ghost danger'
      // class set hit base.css's 1.75rem icon-square rule (28px) and clipped the
      // DELETE/حذف label. .small joins the class set so the confirm OK keeps the
      // auto-width padded shape; base.css's [data-hib-confirm="ok"] belt (the web's
      // same-round :not() exclusion) covers the shim's twin too — the selector reads
      // the data attribute, not the class list.
      if (o.danger) {
        var okBtn = card.querySelector('[data-hib-confirm="ok"]')
        if (okBtn) { okBtn.className = 'ghost small danger'; okBtn.style.background = ''; okBtn.style.color = '' }
      }
      overlay.appendChild(card)
      document.body.appendChild(overlay)
      confirmOverlay = overlay
      // S258 (FE-6): the trap wraps Tab inside the card + remembers the opener —
      // release() (close) restores focus there, mirroring the web app.js confirm.
      var releaseTrap = focusTrap(overlay)
      overlay._releaseTrap = releaseTrap
      overlay._resolve = function (val) { resolve(val); confirmOverlay = null }
      var close = function (val) {
        if (!overlay.parentNode) return
        overlay._resolve(val)
        overlay.remove()
        // S258 (FE-6): unbind the wrap + restore focus to the opener
        if (overlay._releaseTrap) overlay._releaseTrap()
      }
      card.querySelector('[data-hib-confirm="cancel"]').addEventListener('click', function () { close(false) })
      card.querySelector('[data-hib-confirm="ok"]').addEventListener('click', function () { close(true) })
      // S233: the corner ✕ — the cancel path's top-right twin (never the confirm)
      card.querySelector('[data-hib-confirm="x"]').addEventListener('click', function () { close(false) })
      overlay.addEventListener('click', function (e) { if (e.target === overlay) close(false) })
      overlay.addEventListener('keydown', function (e) {
        if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(false) }
        else if (e.key === 'Enter') { e.preventDefault(); e.stopPropagation(); close(true) }
      })
      requestAnimationFrame(function () {
        var focusTarget = card.querySelector('[data-hib-confirm="ok"]')
        if (focusTarget) focusTarget.focus()
      })
    })
  }
  window.hibana = { toast: toast, confirm: confirm, focusTrap: focusTrap }

  // ----------------------------------------------------- window.__hibanaPage
  // The minimal mount consumer (see the header WHY). The contract below is nav.js's
  // applyDef/ctx shape VERBATIM (nav.js:24-54) + boot.js's queue drain
  // (boot.js:185-208): ctx.on(type, fn, opts) is a document-level listener tracked
  // for unmount; a second applyDef unmounts the previous page first. It owns NOTHING
  // else — no link interception, no soft navigation (the desktop is single-surface).
  // M16 (the reports embed's own find, the web's P0 fix ported): a page that
  // KEEPS alpine (reports.html — the 'report' x-data component; the projects
  // filters' inline x-data needs no registration) registers its named
  // component via Alpine.data INSIDE mount — on the web boot.js drains the
  // queue at alpine:init so the registration lands before the tree walk; on
  // the island the shim owns __hibanaPage, so the ALPINE-PENDING defs queue
  // for the SAME alpine:init drain (a def arriving with Alpine already live —
  // nav.js's own re-mounts, or an alpine-less page — applies immediately,
  // the pre-M16 behavior).
  const pageQueue = Array.isArray(window.__hibanaPageQueue) ? window.__hibanaPageQueue : []
  let activePage = null
  const applyDef = function (def) {
    if (!def || typeof def.mount !== 'function') return
    if (window.__hibanaBoot && typeof window.__hibanaBoot.unmount === 'function') {
      window.__hibanaBoot.unmount()
      window.__hibanaBoot = null
    }
    if (activePage) activePage.unmount()
    const listeners = []
    const ctx = {
      on(type, fn, opts) {
        document.addEventListener(type, fn, opts)
        listeners.push([type, fn, opts])
      },
    }
    const customUnmount = def.mount(ctx)
    activePage = {
      name: def.name,
      unmount() {
        for (const item of listeners) document.removeEventListener(item[0], item[1], item[2])
        listeners.length = 0
        if (typeof customUnmount === 'function') customUnmount()
        if (typeof def.unmount === 'function') def.unmount()
      },
    }
  }
  const alpinePending = () =>
    !window.Alpine && !!document.querySelector('script[src="/vendor/alpine.min.js"]')
  const alpineDrainQueue = []
  window.addEventListener('alpine:init', () => {
    const q = alpineDrainQueue.splice(0)
    for (const def of q) applyDef(def)
  })
  window.__hibanaPage = function (def) {
    if (alpinePending()) alpineDrainQueue.push(def)
    else applyDef(def)
  }
  for (const def of pageQueue) window.__hibanaPage(def)
  window.__hibanaPageQueue = []
})()
`

// ---------------------------------------------------------------------------
// desktop-login.js — generated below into dist/js/ (guide §5.5 — the M2 pick
// LANDED: the island-rendered login card; the owner's dogfooding ask). Written
// without template literals/backticks so it can nest in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_LOGIN_JS = `// desktop-login.js — the login gate controller (GO-DESKTOP-IMPLEMENTATION-GUIDE.md
// §5.5 — the M2 pick: the island-rendered login card).
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-shim.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS:
//   1. The gate's form flow: submit → the Go Login binding (internal/ui.API.Login —
//      POST /api/auth/login happens Go-SIDE; the session cookie NEVER crosses back
//      into JS, it lands in the Go cookie jar + the DPAPI-at-M5 store) → on ok a
//      location.reload() so the island boots with a live session and the kanban
//      loads. Auth failures resolve {ok:false, code, message} so the card branches
//      wrong-password vs suspended vs rate-limited; transport trouble rejects and
//      the card reports it cannot reach hibana.ir.
//   2. window.__hibanaMe — the async identity hook i18n.js:69-77 ALREADY prefers:
//      the island's language resolution goes through the Go bridge (AuthState) —
//      FA users get the FA dictionary + RTL with ZERO island network (the M3 note
//      in desktop-shim.js's header, pulled forward because login now exists).
//   3. Session-expiry recovery (guide §5.5: "401 mid-session → the session-expiry
//      dialog → re-POST → the failing op retries once"): the Go side emits
//      hibana:auth-required (a 401 crossing the bridge, the pull loop, or the
//      outbox drain); the gate reopens with the expiry note; a successful sign-in
//      reloads, and Go wakes the outbox's retry-once.
//
// WHAT IT MUST NEVER OWN: no cookie/token handling, no storage of credentials, no
// Origin forging, no theme bootstrap, no caching — all Go-side or island-owned.
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain desktop-shim.js uses (both files
  // are generated + drift-controlled; the duplication is by design so the login
  // gate keeps working even if the shim's internal shape ever evolves).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  // ---- bridge resolution: LAZY, at USE time — never a parse-time snapshot (the
  // v0.1.1 dogfood lesson: "The desktop bridge is not wired — restart the app." fired
  // with a live bridge one script tag away, because the snapshot ran on a document
  // whose Wails runtime tags were missing; v0.1.2 both injects them on every lane
  // AND makes the gate resolve at submit time like the shim resolves per call). ----

  // ---- language resolution (i18n.js:69-77): the hook wins, no island network ----
  window.__hibanaMe = async function () {
    const authState = resolveBoundMethod('AuthState')
    if (!authState) return { ok: false, body: null }
    try {
      const st = await authState()
      if (st && st.authenticated && st.user) return { ok: true, body: { user: st.user } }
      return { ok: false, body: null }
    } catch (e) {
      return { ok: false, body: null }
    }
  }

  // ---- the recovery card's OWN strings (0076): EN/FA pairs — the desktop-logout.js
  // precedent. The pinned island dictionaries predate the web feature's
  // auth.recover* keys, so the card's new copy cannot ride data-i18n; the labels
  // that DO exist at the pin (auth.email / auth.newPassword / the link rows) ride
  // data-i18n and are flipped by i18n.js, while these pairs are flipped here off
  // html[lang]. ----
  var RECOVER_STR = {
    en: {
      title: 'Recover your password',
      sub: 'Enter your account email — a 6-digit code arrives within a minute.',
      emailMe: 'Email me a code',
      sent: 'Check your inbox — the code expires in 15 minutes.',
      codeLabel: '6-digit code',
      setNew: 'Set new password',
      needEmail: 'Enter your email address.',
      invalidCode: 'That code is invalid or expired — request a new one.',
      shortPass: 'Enter a password of at least 8 characters.',
      tooMany: 'Too many attempts — wait a minute and try again.',
      emailFailed: 'The recovery email could not be sent — try again in a minute.',
      notWired: 'The desktop bridge is not wired — restart the app.',
      unreachable: 'Cannot reach hibana.ir — check your connection and try again.'
    },
    fa: {
      title: 'بازیابی رمز عبور',
      sub: 'نشانی ایمیل حساب را وارد کنید — کد شش‌رقمی ظرف یک دقیقه ارسال می‌شود.',
      emailMe: 'کد بازیابی را ایمیل کنید',
      sent: 'ایمیل خود را بررسی کنید — کد تا ۱۵ دقیقه اعتبار دارد.',
      codeLabel: 'کد شش‌رقمی',
      setNew: 'تنظیم رمز عبور جدید',
      needEmail: 'نشانی ایمیل را وارد کنید.',
      invalidCode: 'این کد نامعتبر است یا منقضی شده — کد جدید بگیرید.',
      shortPass: 'رمز عبور دست‌کم ۸ نویسه وارد کنید.',
      tooMany: 'تلاش‌های بسیار — یک دقیقه صبر کنید و دوباره امتحان کنید.',
      emailFailed: 'ایمیل بازیابی ارسال نشد — کمی بعد دوباره امتحان کنید.',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      unreachable: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.'
    }
  }
  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (RECOVER_STR[lang()] && RECOVER_STR[lang()][key]) || RECOVER_STR.en[key] || key }
  // Persian digits → ASCII (the web schema's F-M20 contract at 6 digits — an FA
  // keyboard renders inputmode='numeric' as ۰-۹).
  function normalizeDigits(str) {
    var fa = '۰۱۲۳۴۵۶۷۸۹'
    var out = ''
    for (var i = 0; i < str.length; i++) {
      var idx = fa.indexOf(str.charAt(i))
      out += idx >= 0 ? String(idx) : str.charAt(i)
    }
    return out
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var gate = document.getElementById('login-gate')
    var form = document.getElementById('login-gate-form')
    var loginInput = document.getElementById('login-gate-login')
    var passInput = document.getElementById('login-gate-password')
    var submit = document.getElementById('login-gate-submit')
    var spinner = document.getElementById('login-spinner')
    var errEl = document.getElementById('login-error')
    var sub = document.getElementById('login-gate-sub')
    var head = document.getElementById('login-gate-head')
    var loginLinks = document.getElementById('login-gate-links')
    var recoverGate = document.getElementById('recover-gate')
    var recoverLink = document.getElementById('login-gate-recover')
    var recoverBack = document.getElementById('recover-back')
    var reqForm = document.getElementById('recover-request-form')
    var confForm = document.getElementById('recover-confirm-form')
    var reqBtn = document.getElementById('recover-request-btn')
    var confBtn = document.getElementById('recover-confirm-btn')
    var reqSpinner = document.getElementById('recover-request-spinner')
    var recSpinner = document.getElementById('recover-spinner')
    var recEmail = document.getElementById('recover-gate-email')
    var recCode = document.getElementById('recover-gate-code')
    var recPass = document.getElementById('recover-gate-pass')
    var recErr = document.getElementById('recover-gate-error')
    var recSent = document.getElementById('recover-gate-sent')
    var recSub = document.getElementById('recover-gate-sub')
    var recTitle = document.getElementById('recover-gate-title')
    var recCodeLabel = document.getElementById('recover-gate-code-label')
    if (!gate || !form) return

    // ---- the card swap (0076): the forgot link trades the login card for the
    // recovery card; the back link restores it. The .auth-split photo panel
    // stays — only the .auth-form panel's contents swap. ----
    function showLoginCard() {
      if (head) head.hidden = false
      form.hidden = false
      if (loginLinks) loginLinks.hidden = false
      if (recoverGate) recoverGate.hidden = true
      if (errEl) errEl.hidden = true
      if (recErr) recErr.hidden = true
    }
    function showRecoverCard() {
      if (head) head.hidden = true
      form.hidden = true
      if (loginLinks) loginLinks.hidden = true
      if (recoverGate) recoverGate.hidden = false
      if (reqForm) reqForm.hidden = false
      if (confForm) confForm.hidden = true
      if (errEl) errEl.hidden = true
      if (recErr) recErr.hidden = true
      if (recEmail) recEmail.focus()
    }

    var authedAtBoot = document.documentElement.getAttribute('data-desktop-authed') === 'true'

    function busy(on) {
      if (submit) submit.disabled = on
      if (spinner) spinner.classList.toggle('busy', on)
    }
    function fail(msg) {
      if (!errEl) return
      errEl.textContent = msg
      errEl.hidden = false
    }
    function openGate(reason) {
      document.documentElement.setAttribute('data-desktop-authed', 'false')
      if (reason === 'expired' && sub) sub.textContent = 'Your session expired — sign in again to reconnect and load your boards.'
      if (errEl) errEl.hidden = true
      if (loginInput) loginInput.value = ''
      if (passInput) passInput.value = ''
      if (loginInput) loginInput.focus()
      showLoginCard()
    }

    // The form is wired even while the gate is hidden — the expiry event can
    // reopen it long after boot.
    form.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (errEl) errEl.hidden = true
      var login = loginInput ? String(loginInput.value || '').trim() : ''
      var password = passInput ? String(passInput.value || '') : ''
      if (!login || !password) {
        fail('Enter your email and password.')
        return
      }
      var bridgeLogin = resolveBoundMethod('Login')
      if (!bridgeLogin) {
        fail('The desktop bridge is not wired — restart the app.')
        return
      }
      busy(true)
      bridgeLogin(login, password).then(
        function (res) {
          if (res && res.ok) {
            // v0.1.13 — the login chime (the sound round's cue #1): the
            // welcome fifth plays on the ok resolve, and the reload WAITS
            // ~700ms so the chime lands before the document unloads (a
            // reload kills the AudioContext — an immediate one clips the
            // cue to silence). The submit stays busy through the chime so
            // a second click can never double-schedule; with no engine the
            // reload is immediate, exactly as before.
            if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
              window.hibanaAudio.play('login')
              setTimeout(function () { location.reload() }, 700)
            } else {
              // Reload with the live session: the Go shell now serves this
              // document with data-desktop-authed="true", the card never
              // appears, and the island boots straight into the boards.
              location.reload()
            }
            return
          }
          busy(false)
          fail((res && res.message) || 'Sign-in failed — try again.')
        },
        function () {
          busy(false)
          fail('Cannot reach hibana.ir — check your connection and try again.')
        }
      )
    })

    if (!authedAtBoot && loginInput) loginInput.focus()

    // Session expiry mid-session (guide §5.5) — emitted by the Go shell when a
    // 401 crosses the bridge, the pull loop, or the outbox drain.
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:auth-required', function () {
        openGate('expired')
      })
    }

    // ---- the recovery card's wiring (0076 — the OTP channel's desktop half).
    // The bridge resolves at SUBMIT time (the v0.1.1 parse-time lesson — the
    // same chain the login form uses); server-shaped failures resolve with a
    // message the card branches (wrong code vs rate-limited vs provider down),
    // transport trouble reports the can't-reach line. ----
    function recBusy(on) {
      if (reqBtn) reqBtn.disabled = on
      if (confBtn) confBtn.disabled = on
      if (reqSpinner) reqSpinner.classList.toggle('busy', on)
      if (recSpinner) recSpinner.classList.toggle('busy', on)
    }
    function recFail(msg) {
      if (!recErr) return
      recErr.textContent = msg
      recErr.hidden = false
    }
    function recoverMessage(res) {
      var code = res && res.code ? String(res.code) : ''
      if (code === 'invalid_code' || code === 'invalid_input') return t('invalidCode')
      if (code === 'rate_limited') return t('tooMany')
      if (code === 'email_failed') return t('emailFailed')
      return (res && res.message) || t('invalidCode')
    }

    if (recoverLink) recoverLink.addEventListener('click', function (ev) {
      ev.preventDefault()
      showRecoverCard()
    })
    if (recoverBack) recoverBack.addEventListener('click', function (ev) {
      ev.preventDefault()
      showLoginCard()
      if (loginInput) loginInput.focus()
    })

    // Step 1 — request the code (the server's answer is generic either way).
    if (reqForm) reqForm.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (recErr) recErr.hidden = true
      var email = recEmail ? String(recEmail.value || '').trim() : ''
      if (!email) { recFail(t('needEmail')); return }
      var bridgeRequest = resolveBoundMethod('RecoverRequest')
      if (!bridgeRequest) { recFail(t('notWired')); return }
      recBusy(true)
      bridgeRequest(email).then(function (res) {
        recBusy(false)
        if (res && res.ok) {
          // ONE-STEP confirm (Q3): the request form swaps to the code +
          // new-password form — code and password submit TOGETHER.
          if (reqForm) reqForm.hidden = true
          if (confForm) confForm.hidden = false
          if (recSent) recSent.textContent = t('sent')
          if (recCode) recCode.focus()
          return
        }
        recFail(recoverMessage(res))
      }, function () {
        recBusy(false)
        recFail(t('unreachable'))
      })
    })

    // Step 2 — the ONE-STEP confirm: code + new password together.
    if (confForm) confForm.addEventListener('submit', function (ev) {
      ev.preventDefault()
      if (recErr) recErr.hidden = true
      var email = recEmail ? String(recEmail.value || '').trim() : ''
      var code = normalizeDigits(recCode ? String(recCode.value || '').trim() : '')
      var password = recPass ? String(recPass.value || '') : ''
      if (code.length !== 6) { recFail(t('invalidCode')); return }
      if (password.length < 8) { recFail(t('shortPass')); return }
      var bridgeConfirm = resolveBoundMethod('RecoverConfirm')
      if (!bridgeConfirm) { recFail(t('notWired')); return }
      recBusy(true)
      bridgeConfirm(email, code, password).then(function (res) {
        if (res && res.ok) {
          // Auto-login (Q5): the fresh session is already in the Go jar — the
          // same chime + reload a sign-in gets (the chime first: the reload
          // kills the AudioContext).
          if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
            window.hibanaAudio.play('login')
            setTimeout(function () { location.reload() }, 700)
          } else {
            location.reload()
          }
          return
        }
        recBusy(false)
        recFail(recoverMessage(res))
      }, function () {
        recBusy(false)
        recFail(t('unreachable'))
      })
    })

    // EN/FA live localization of the recovery card's own strings (the
    // desktop-logout.js precedent: html[lang] is owned by i18n.js — relabel on
    // every flip, at boot and live).
    function recoverLocalize() {
      if (recTitle) recTitle.textContent = t('title')
      if (recSub) recSub.textContent = t('sub')
      if (reqBtn) reqBtn.textContent = t('emailMe')
      if (recCodeLabel) recCodeLabel.textContent = t('codeLabel')
      if (confBtn) confBtn.textContent = t('setNew')
      if (recSent) recSent.textContent = t('sent')
    }
    recoverLocalize()
    try {
      new MutationObserver(recoverLocalize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the boot language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-login.css — generated below into dist/css/ (the gate's desktop-owned
// styles; everything else the card wears comes from the island's own sheets).
// ---------------------------------------------------------------------------
const DESKTOP_LOGIN_CSS = `/* desktop-login.css — the login gate's desktop-owned styles.
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json.

   v0.1.2: the gate is the WEB LOGIN PAGE'S OWN SPLIT LAYOUT now (login.html @ pin —
   the owner ask: the same login background as the web login): .auth-page +
   .auth-split-page (base.css + quicknotes.css), .auth-split / .auth-visual (the
   Login.webp photo panel) / .auth-form / .auth-brand / .auth-logo — ALL quicknotes.css
   + base.css rules, and both sheets ship in the island VERBATIM, so the gate is
   theme-aware (light/claude-dark) and RTL-correct for free. This sheet only owns the
   gate wrapper, the first-paint visibility rule, and the busy spinner state. */

/* The gate: a full-viewport overlay above every island surface (the toast in
   components.css sits far below this z-index; the board beneath never shows
   its unauthenticated error state through the gate). var(--bg) backdrop so a
   sub-pixel split seam can never flash the board behind. */
.login-gate {
  position: fixed;
  inset: 0;
  z-index: 2147483646;
  overflow: auto;
  background: var(--bg);
}

/* First-paint visibility is a CSS-ONLY decision (never a JS flash): the Go shell
   serves index.html with the live auth state on the <html> tag
   (internal/ui.IndexMiddleware) — a live restored session hides the gate before
   the first paint; a fresh session shows it before the island's first fetch can
   401. A missing attribute (a drifted island) shows the gate: fail-visible. */
html[data-desktop-authed='true'] .login-gate {
  display: none;
}

.login-gate #login-error {
  margin: 0;
  white-space: pre-line;
}

#login-gate-sub {
  margin: 0.1rem 0 1.4rem;
}

/* components.css's .spinner is display:none until the STRIPPED htmx chrome tags it;
   the gate uses its own busy state instead (never the stripped-web class names). */
.login-gate .spinner.busy {
  display: inline-block;
}

/* 0076 — the recovery card: the nested .auth-form div inherits quicknotes.css's
   .auth-form descendants (form grid + label rows) for free; these rules pin the
   rows the nested depth loses (direct-child margins) + the card's own rhythm. */
.login-gate #recover-gate {
  margin-top: 1.25rem;
}
.login-gate #recover-gate > p {
  margin: 0;
}
.login-gate #recover-gate .error {
  margin: 0;
  white-space: pre-line;
}
.login-gate .gate-links-row {
  margin: 0;
}
.login-gate #recover-gate + .gate-links-row,
.login-gate #login-gate-links {
  margin-top: 0.5rem;
}
`

// ---------------------------------------------------------------------------
// desktop-theme.js — generated below into dist/js/ (v0.1.5 — the S216 dark-mode
// round; the owner ask: "The app doesnt have darkmode, add dark mode and it's
// toggle"). The FIRST blocking head script (before desktop-shim.js): the pre-paint
// 'system' resolution (boot.js S87 byte-parity), live OS flips, the TWO toggle
// surfaces (the login gate's .theme-floater + the board toolbar's
// #db-theme-toggle), click-time SetTheme resolution (the v0.1.1 parse-time
// lesson), optimistic apply, the web's own SUN/MOON icons. NO storage: the Go
// mirror-meta pref is the one source of truth.
//
// desktop-sync.js + desktop-sync.css — generated below into dist/js/ + dist/css/
// (v0.1.6 — the S217 sync round; the owner ask: the physical, visible sync button
// whose modal proves the round live). The controller: click-time SyncNow
// resolution, openSync resets + showModal, the hibana:sync-progress listener
// painting the step rows live (spinner → check/cross + the server-minted fact
// lines), the success belt with the "will not vanish" copy (EN + FA), honest
// outcome panels (ok / busy / session / unreachable / pending / error) — closing
// never cancels, reopening mid-round shows the live steps, EN/FA localized live
// off html[lang]. The sheet owns the step marks (the .db-sync-spin ring) + the
// ok/warn/err panels — every color a var(), riding the island's OWN native dialog
// + .modal card (components.css: theme-aware + RTL-native for free). NO storage.
//
// RECOVERY NOTE (S216 + S217): the v0.1.5 + v0.1.6 commits were LOCAL-only and
// lost to a sandbox reset. These three files were carved byte-exact out of the
// surviving v0.1.6 exe (go:embed stores island files verbatim) and are embedded
// here verbatim — the sync must regenerate them identically:
//   js/desktop-theme.js  bdfccdf77656cc1bf9dab3f3ea61d3ecac92dc8da625e4aba9c5f8e08ba62bb3
//   js/desktop-sync.js   dfd2805fc18ab454b64f87c9cc066b743efa9b6641d5dea73bda9cf304ccaab2
//   css/desktop-sync.css 416c5ef5152ea71d82971ca1e6867a5e9e53e5a7416f2fee5f4886b4570928a4
// Written without backticks/${/backslashes so each nests in its literal.
// ---------------------------------------------------------------------------
const DESKTOP_THEME_JS = `// desktop-theme.js — the desktop theme bootstrap + toggle wiring (v0.1.5 — the
// owner ask: "The app doesnt have darkmode, add dark mode and it's toggle").
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, FIRST in <head> (before desktop-shim.js), BEFORE every deferred island
// script — the pre-paint theme resolution must beat the first render.
//
// WHY THIS FILE EXISTS: the web sets html[data-theme] in boot.js + app.js (S87 —
// exactly two looks: light and claude-dark, a CSS TOKEN swap; claude-dark-theme.css
// + themes.css ship in the island VERBATIM). Both scripts are STRIPPED here (guide
// §3.2), so without this file the desktop rendered the light baseline forever —
// the root cause of "the app doesn't have dark mode". The desktop owns theme
// natively per UI-UX-REPLICATION-SPEC §7.2 + guide §5.6.
//
// THE ONE SOURCE OF TRUTH is Go-side: the mirror meta row ui.theme
// (internal/ui.ThemeMetaKey — 'light' | 'claude-dark' | 'system', default system —
// the web's own default, S87). The Go shell serves the document with
// data-desktop-theme="<pref>" on <html> (internal/ui.InjectShellState); explicit
// prefs ALSO carry data-theme directly (a zero-JS first paint). This file owns:
//   1. PRE-PAINT: resolve 'system' via the OS scheme (WebView2 follows the Windows
//      app mode) — exactly boot.js's S87 block, run synchronously before first render.
//   2. Live OS flips while the pref is 'system' (app.js:235-242 parity).
//   3. The TWO toggle surfaces: the login gate's .theme-floater (the web login
//      page's own affordance, login.html:30 — present pre-login) and the board
//      toolbar's #db-theme-toggle (post-login). Both flip light <-> claude-dark
//      through the Go SetTheme binding (resolved at CLICK time — the v0.1.1
//      parse-time lesson) and paint the web's own SUN/MOON icons (app.js:181-182).
//   4. The hibana:theme event — the Go shell emits it with the new pref (the tray
//      menu's Light / Dark / Follow system picker, internal/tray).
//
// NO localStorage: the desktop pref never forks from the Go meta row (the web's
// 'hibana-theme' key stays web-only; a dead bridge still flips the live document,
// the next boot re-reads the persisted pref).
(function () {
  'use strict'

  var html = document.documentElement
  var DARK = 'claude-dark'
  var LIGHT = 'light'
  // The web's own icons, byte-parity (app.js:181-182). The convention is
  // app.js:213's: the icon mirrors the CURRENT look — SUN in light, MOON in dark.
  var SUN = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>'
  var MOON = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z"/></svg>'

  function osDark() {
    try { return matchMedia('(prefers-color-scheme: dark)').matches } catch (e) { return false }
  }
  // pref(): the Go-served stored preference (data-desktop-theme on <html>);
  // anything else (a raw serve without the middleware) reads as 'system'.
  function pref() {
    var p = html.getAttribute('data-desktop-theme')
    return p === DARK || p === LIGHT || p === 'system' ? p : 'system'
  }
  function resolve(p) {
    if (p === DARK || p === LIGHT) return p
    return osDark() ? DARK : LIGHT
  }
  function apply(p) {
    html.dataset.theme = resolve(p)
  }
  // paintToggles(): app.js paintThemeButton parity (S93: no hover tooltip — the
  // icon is the label). Both desktop surfaces are icon-only, so only the .icon
  // child swaps; other children (if a future surface adds one) survive.
  function paintToggles() {
    var svg = html.dataset.theme === DARK ? MOON : SUN
    var els = document.querySelectorAll('[data-theme-toggle], .theme-floater')
    for (var i = 0; i < els.length; i++) {
      var b = els[i]
      b.removeAttribute('title')
      b.removeAttribute('data-tooltip')
      var old = b.querySelector('.icon')
      if (old) old.outerHTML = svg
      else b.insertAdjacentHTML('afterbegin', svg)
    }
  }

  // ---- 1. PRE-PAINT: synchronous in <head>, before first render (S87 parity). ----
  apply(pref())

  // ---- 2. live OS flips while 'system' (app.js:235-242 parity) ----
  try {
    matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () {
      if (pref() === 'system') {
        apply('system')
        paintToggles()
      }
    })
  } catch (e) { /* engines without the matchMedia listener resolve per-load only */ }

  // The bridge resolver — the same defensive chain desktop-login.js uses (both
  // files are generated + drift-controlled; the duplication is by design so the
  // theme keeps working even if the shim's internal shape ever evolves).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    // ---- 3. the toggle surfaces (the gate floater pre-login, the toolbar button
    //      post-login — the same flip lands on both). Optimistic apply FIRST: the
    //      Go persist can never make the toggle feel broken; a dead bridge keeps
    //      the live document in the chosen look until the next boot. ----
    function flip(ev) {
      if (ev) ev.preventDefault()
      var next = html.dataset.theme === DARK ? LIGHT : DARK
      html.setAttribute('data-desktop-theme', next) // an explicit flip leaves 'system'
      apply(next)
      paintToggles()
      var setTheme = resolveBoundMethod('SetTheme')
      if (setTheme) {
        try { setTheme(next).catch(function () {}) } catch (e) {}
      }
    }
    // M9 (the chrome restoration): the wiring is DELEGATED at the document level —
    // the restored rail's [data-theme-toggle] mounts ASYNC (desktop-nav.js fetches
    // the /api/nav partial after DOMContentLoaded), so a one-time querySelectorAll
    // at DCL would miss it. Delegation covers every late-mounted surface and every
    // page-swap survivor (the nav.js soft-nav law's own shape).
    document.addEventListener('click', function (ev) {
      var el = ev.target && ev.target.closest ? ev.target.closest('[data-theme-toggle], .theme-floater') : null
      if (el) flip(ev)
    })

    // ---- 4. tray-driven changes: Go emits hibana:theme with the new pref
    //      (Light / Dark / Follow system — internal/tray's submenu). ----
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:theme', function (payload) {
        var p = payload
        if (p && typeof p === 'object') p = p.pref || ''
        if (p !== DARK && p !== LIGHT && p !== 'system') p = 'system'
        html.setAttribute('data-desktop-theme', p)
        apply(p)
        paintToggles()
      })
    }

    paintToggles()
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-theme-settings.js — THE ISLAND'S SETTINGS THEME-ROW BRIDGE (M42/G03,
// D-206). The web's settings theme row (the Alpine 'theme' component in
// settings-page.js) writes the WEB-ONLY localStorage key 'hibana-theme' — a
// key the desktop's theme system ignores BY DESIGN (the Go meta row ui.theme
// is the one source of truth; desktop-theme.js's own law) — so on the desktop
// the row was a DEAD CONTROL (the M42 audit's honest root: dead by
// architecture). This bridge re-registers the component with the DESKTOP
// guts: 't' reads the LIVE pref (data-desktop-theme, never localStorage);
// set(t) calls the Go SetTheme binding (the same defensive chain
// desktop-theme.js uses — the duplication is by design) + flips the live
// document; the hibana:theme relay repaints the row's active state through
// the reactive 't'. Listener order is the whole design: the shim's
// alpine:init listener (registered first, head-blocking) drains the page
// queue — the settings def's mount() registers the WEB 'theme' — and THEN
// this file's alpine:init listener (this deferred tag parses after the shim)
// re-registers the bridged component: the LAST registration before Alpine's
// tree walk wins, so the row hydrates bridged on the FIRST paint; Alpine.data
// registers globally, so the bridge survives every soft-nav. Loaded ONLY on
// settings.html, right after the kept web controller + before alpine.min.js.
// Written without backticks/${/backslashes so it nests in the literal.
// ---------------------------------------------------------------------------
const DESKTOP_THEME_SETTINGS_JS = `// desktop-theme-settings.js — the island's settings theme-row bridge (M42/G03,
// D-206). GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by
// scripts/sync-island.mjs into frontend/dist/js/ + checksummed in
// frontend/island.checksums.json. Loaded ONLY on settings.html, right after
// the kept web controller (js/settings-page.js) + before vendor/alpine.min.js.
//
// WHY THIS FILE EXISTS: the web's theme row writes the WEB-ONLY localStorage
// key 'hibana-theme' — a key the desktop's theme system ignores BY DESIGN
// (the Go meta row ui.theme is the one source of truth, desktop-theme.js's
// own law) — so on the desktop the row was a DEAD CONTROL (M42/G03, the
// audit's honest root: dead by architecture).
//
// THE BRIDGE: the Alpine 'theme' component re-registered with the DESKTOP
// guts. 't' reads the LIVE desktop pref (the data-desktop-theme attribute);
// set(t) calls the Go SetTheme binding + flips the live document; the
// hibana:theme relay (the tray / the toolbar toggle / the Go sheet changes)
// repaints the row's active state through the reactive 't'. NO localStorage —
// the desktop pref never forks from the Go meta row.
(function () {
  'use strict'
  var html = document.documentElement
  var DARK = 'claude-dark'
  var LIGHT = 'light'

  // The bridge resolver — the same defensive chain desktop-theme.js +
  // desktop-login.js use (the duplication is by design so the bridge keeps
  // working even if the shim's internal shape ever evolves).
  function pick(root, keys) {
    var cur = root
    for (var i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    var fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    var go = window.go
    if (go && typeof go === 'object') {
      var pkgs = Object.keys(go)
      for (var p = 0; p < pkgs.length; p++) {
        fn = pick(go[pkgs[p]], ['API', name]) || pick(go[pkgs[p]], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }
  function osDark() {
    try { return matchMedia('(prefers-color-scheme: dark)').matches } catch (e) { return false }
  }
  function pref() {
    var p = html.getAttribute('data-desktop-theme')
    return p === DARK || p === LIGHT || p === 'system' ? p : 'system'
  }

  // The hydrated component instance (the relay repaints it; one listener per
  // page load — never re-registered per soft-nav hydration).
  var live = null

  window.addEventListener('alpine:init', function () {
    if (!window.Alpine || typeof window.Alpine.data !== 'function') return
    // THE BRIDGE REGISTRATION — the LAST Alpine.data('theme') before the tree
    // walk wins (the shim's drain registered the web component first; this
    // listener fires after it, before Alpine's tree walk hydrates the row).
    window.Alpine.data('theme', function () {
      return {
        t: pref(),
        resolve: function (v) {
          if (v === LIGHT) return LIGHT
          if (v === DARK || v === 'dark') return DARK
          return osDark() ? DARK : LIGHT
        },
        set: function (v) {
          if (v !== LIGHT && v !== DARK && v !== 'system') return
          this.t = v
          html.setAttribute('data-desktop-theme', v) // an explicit pick leaves 'system' only when 'system' is chosen
          html.dataset.theme = this.resolve(v)
          if (window.hibana && typeof window.hibana.paintThemeButton === 'function') window.hibana.paintThemeButton()
          // THE GO BRIDGE: persist through the meta row (the tray + the toolbar
          // toggle + the Go sheet + the next boot all read the SAME row).
          var setTheme = resolveBoundMethod('SetTheme')
          if (setTheme) {
            try { setTheme(v).catch(function () {}) } catch (e) {}
          }
        },
        init: function () {
          live = this
          html.dataset.theme = this.resolve(this.t)
        },
      }
    })
    // The relay arm: desktop-theme.js's own hibana:theme listener flips the
    // document; THIS one repaints the row's active state so the settings page
    // agrees with the tray / the toolbar / the Go sheet.
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:theme', function (payload) {
        var p = payload && typeof payload === 'object' ? (payload.pref || '') : String(payload || '')
        if (p !== DARK && p !== LIGHT && p !== 'system') p = 'system'
        if (live) live.t = p
      })
    }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-sync.js — see the recovery note above for what it owns.
// ---------------------------------------------------------------------------
const DESKTOP_SYNC_JS = `// desktop-sync.js — the manual sync button + its proof modal (v0.1.6 — the
// owner ask: the physical, visible sync button whose modal proves the round:
// connecting to the Cloudflare server > upload > sync > the success panel —
// the user is 100% sure the boards are synced and will not vanish).
// v0.1.8 — the owner ask: "next to sprints and labels, but colored (fill
// colored)": the button is now the LABELED fill-colored CTA pill after Labels
// (this file also paints its visible label per language, like the aria).
// v0.1.12 — the refresh-round reflex (the owner ask: "deleted something from
// hibana, clicked sync on the app, but it didn't got deleted"): the round
// outcome now carries \`pulled\` (the boards whose pull was a live 200 — the
// mirror rows that MOVED), the ok panel names it, and closing the modal
// reloads the island so the pulled cloud truth — the deletion included —
// reaches the VISIBLE board. pulled=0 reloads NOTHING (the screen was already
// the truth); the toolbar's own Refresh button (desktop-refresh.js) is the
// same reflex as an always-there affordance.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
(function () {
  'use strict'

  // The desktop-owned strings. The island's dictionaries are pin-verbatim copies
  // (they carry no sync keys — verified @ the pin), so this EN/FA pair is the
  // modal's own; i18n.js owns html[lang], and localize() reads it live.
  var STR = {
    en: {
      btn: 'Sync now',
      btnLabel: 'Sync',
      title: 'Sync with Hibana cloud',
      connect: 'Connecting to Cloudflare server',
      upload: 'Uploading changes',
      sync: 'Syncing boards',
      okTitle: 'Everything synced',
      okBody: 'Your boards are saved on the Hibana cloud — they will not vanish.',
      uploaded: '{u} change(s) uploaded',
      noneWaiting: 'no changes were waiting — every edit saves live',
      updated: '{n} change(s) received from the cloud — the board shows them when you close this.',
      projectsNote: '{p} project(s) · {b} board(s) checked',
      okTime: 'last synced {t}',
      warnTitle: 'Synced — some changes still uploading',
      busyTitle: 'A sync is already running.',
      sessionTitle: 'Your session expired — sign in again.',
      unreachableTitle: 'Cannot reach hibana.ir — check your connection.',
      errTitle: 'Sync failed',
      notWired: 'The desktop bridge is not wired — restart the app.',
      retry: 'Try again',
      done: 'Done',
      close: 'Close',
      // S14 (spec §8.5) — the sheet's data sections + the quiet line.
      detailsTitle: 'Sync details',
      lastSync: 'Last synced {t}',
      neverSynced: 'Never synced yet',
      areaKanban: 'Kanban',
      areaTodo: 'To-do',
      areaNotes: 'Notes',
      areaIdeas: 'Ideas',
      cards: 'cards',
      todoItems: 'tasks',
      noteItems: 'notes',
      ideaItems: 'ideas',
      waiting: '{n} waiting',
      heldTitle: 'Waiting to send',
      heldNote: 'These changes are saved on this computer and upload automatically — they will not vanish.',
      deadTitle: "Couldn't sync",
      conflictsTitle: 'Needs your attention',
      conflictDeleted: 'Deleted on the server while edited here.',
      restore: 'Restore as new',
      discard: 'Discard',
      lineSaved: 'Everything is saved',
      lineWaiting: '{n} change(s) waiting to send',
      lineOffline: 'Offline — changes are saved on this computer',
      // M4/G11 — the sheet's pending-upload line (the media queue's own count).
      mediaWaiting: '{n} image upload(s) waiting to send'
    },
    fa: {
      btn: 'همگام‌سازی',
      btnLabel: 'همگام‌سازی',
      title: 'همگام‌سازی با ابر هیبانا',
      connect: 'اتصال به سرور Cloudflare',
      upload: 'بارگذاری تغییرات',
      sync: 'همگام‌سازی تخته‌ها',
      okTitle: 'همه‌چیز همگام شد',
      okBody: 'تخته‌های شما در ابر هیبانا ذخیره شده‌اند — از بین نمی‌روند.',
      uploaded: '{u} تغییر بارگذاری شد',
      noneWaiting: 'تغییر منتظری نبود — هر ویرایش زنده ذخیره می‌شود',
      updated: '{n} تغییر از ابر هیبانا دریافت شد — با بستن این پنجره نمایش به‌روز می‌شود.',
      projectsNote: '{p} پروژه · {b} تخته بررسی شد',
      okTime: 'آخرین همگام‌سازی {t}',
      warnTitle: 'همگام شد — چند تغییر هنوز در حال بارگذاری است',
      busyTitle: 'یک همگام‌سازی دیگر در جریان است.',
      sessionTitle: 'نشست شما منقضی شد — دوباره وارد شوید.',
      unreachableTitle: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.',
      errTitle: 'همگام‌سازی ناموفق بود',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      retry: 'تلاش دوباره',
      done: 'انجام شد',
      close: 'بستن',
      // S14 (spec §8.5) — the sheet's data sections + the quiet line.
      detailsTitle: 'جزئیات همگام‌سازی',
      lastSync: 'آخرین همگام‌سازی {t}',
      neverSynced: 'هنوز همگام‌سازی نشده',
      areaKanban: 'کانبان',
      areaTodo: 'کارهای روزانه',
      areaNotes: 'یادداشت‌ها',
      areaIdeas: 'ایده‌ها',
      cards: 'کارت',
      todoItems: 'کار',
      noteItems: 'یادداشت',
      ideaItems: 'ایده',
      waiting: '{n} در انتظار',
      heldTitle: 'در انتظار ارسال',
      heldNote: 'این تغییرات روی این رایانه ذخیره شده‌اند و به‌طور خودکار بارگذاری می‌شوند — از بین نمی‌روند.',
      deadTitle: 'همگام‌سازی انجام نشد',
      conflictsTitle: 'نیاز به توجه شما',
      conflictDeleted: 'روی سرور حذف شده در حالی که اینجا ویرایش شده بود.',
      restore: 'بازگردانی به‌عنوان جدید',
      discard: 'دور انداختن',
      lineSaved: 'همه‌چیز ذخیره شده',
      lineWaiting: '{n} تغییر در انتظار ارسال',
      lineOffline: 'آفلاین — تغییرات روی این رایانه ذخیره شدند',
      // M4/G11 — the sheet's pending-upload line (the media queue's own count).
      mediaWaiting: '{n} بارگذاری تصویر در انتظار ارسال'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }
  function fmt(key, map) {
    var s = t(key)
    for (var k in map) s = s.split('{' + k + '}').join(String(map[k]))
    return s
  }

  // The step marks: the small ring while active, check/cross at the ends.
  // M32/S4 (item 6): EXCHANGE replaces the old REFRESH var — the sync modal's
  // warn/pending panel icon was the LAST desktop-sync.js use of the byte-
  // identical circular arrows (the toolbar Refresh pill's twin — the audit's
  // item-6 class); the panel's own metaphor is push+pull now, matching the
  // Sync CTA + the web's syncing badge. The hero step glyphs (connect cloud /
  // upload / orbit / ok / err) keep their own shapes, as they always did.
  var SPIN = '<span class="db-sync-spin" aria-hidden="true"></span>'
  var CHECK = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6L9 17l-5-5"/></svg>'
  var CROSS = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M18 6L6 18M6 6l12 12"/></svg>'
  var EXCHANGE = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 3v14"/><path d="M4.5 6.5 8 3l3.5 3.5"/><path d="M16 21V7"/><path d="M12.5 17.5 16 21l3.5-3.5"/></svg>'

  // The bridge resolver — the same defensive chain desktop-login.js/-theme.js
  // use (all generated + drift-controlled; the duplication is by design).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var btn = document.getElementById('db-sync-button')
    var dlg = document.getElementById('db-sync-dialog')
    if (!btn || !dlg || typeof dlg.showModal !== 'function') return

    var stepsEl = document.getElementById('db-sync-steps')
    var btnLabel = document.getElementById('db-sync-btn-label')
    var panel = document.getElementById('db-sync-panel')
    var panelIcon = panel ? panel.querySelector('.icon') : null
    var panelTitle = document.getElementById('db-sync-panel-title')
    var panelBody = document.getElementById('db-sync-panel-body')
    var closeBtn = document.getElementById('db-sync-close')
    var retryBtn = document.getElementById('db-sync-retry')
    var doneBtn = document.getElementById('db-sync-done')
    var syncing = false
    // v0.1.21 — THE COUNT BADGE (hibana-sync-status-spec §9): the toolbar Sync
    // button wears pending + failed cards, from the SAME tracker the cards'
    // badges paint from (the island's sync-state.js — ONE source: the button
    // and the cards can never disagree). Hidden at zero; the icon rotates while
    // the round runs OR any card is mid-sync.
    // M4 (offline-1to1 Phase 1, G14/D-05) — §9 IMPLEMENTED: pressing Sync now
    // moves every Pending and Failed card to Syncing TOGETHER, honestly. The
    // pending legs are already in flight (the mark only accelerates their
    // 500ms spin paint); the failed legs get their retry RE-RUN FIRST through
    // their own Retry pill — the tracker's own delegated click, exactly what
    // the pill's human click and the online-event resume drive — so every
    // card the mark paints "syncing" has a real write in flight and its own
    // settle coming: the ack the spinner promises is actually being sought
    // (spec §2's law kept). The v0.1.21 honest-deviation record is retired
    // by this implementation (markAllSyncingPerSpec9 below).
    var countEl = null
    var roundRunning = false
    var anyCardSyncing = false
    function paintCount(n) {
      if (!n && !countEl) return
      if (!countEl) {
        countEl = document.createElement('span')
        countEl.className = 'db-sync-count'
        countEl.setAttribute('aria-hidden', 'true')
        btn.appendChild(countEl)
      }
      countEl.textContent = String(n)
      countEl.hidden = !n
    }
    function paintSpin() {
      btn.classList.toggle('db-sync-running', roundRunning || anyCardSyncing)
    }
    var syncTracker = window.HibanaSyncState
    // v-S16 (decision 60 — THE TRACKER RE-BASE ONTO THE OUTBOX): with writes
    // flowing through the local API, the queued work lives in the outbox —
    // the count badge, the quiet line and the per-card badges read BOTH
    // sources (the tracker = the live legs; the outbox = the enqueued ops),
    // refreshed by the hibana:outbox event (every local write, every drain
    // round, every sheet action fires it).
    var outboxCounts = { waiting: 0, failed: 0, mediaWaiting: 0 }
    var outboxCards = {}
    function totalWaiting() {
      var n = syncTracker ? syncTracker.count() : 0
      // M4/G11 — the media lane's pending uploads count in the badge + the
      // quiet line (dead media already rides the failed count; the split
      // field keeps the whole-queue media count the S25 probe pins untouched).
      return n + outboxCounts.waiting + outboxCounts.failed + outboxCounts.mediaWaiting
    }
    function paintBadgeNodes(id, state) {
      var chips = window.HibanaChips
      if (!chips || !chips.syncBadgeHtml) return
      var sel = document.querySelectorAll('[data-sync-badge="' + id + '"]')
      for (var i = 0; i < sel.length; i++) sel[i].outerHTML = chips.syncBadgeHtml(id, state, false)
      var det = document.querySelectorAll('[data-sync-badge-detail="' + id + '"]')
      for (var j = 0; j < det.length; j++) det[j].outerHTML = chips.syncBadgeDetailHtml(id, state, false, null)
    }
    function applyOutbox(snap) {
      if (!snap) return
      outboxCounts.waiting = snap.waiting || 0
      outboxCounts.failed = snap.failed || 0
      outboxCounts.mediaWaiting = snap.mediaWaiting || 0
      outboxCards = {}
      var cards = snap.cards || []
      for (var i = 0; i < cards.length; i++) outboxCards[cards[i].id] = cards[i].state
      for (var id in outboxCards) paintBadgeNodes(id, outboxCards[id])
      paintCount(totalWaiting())
      updateLine()
    }
    var refreshOutbox = function () {
      var m = resolveBoundMethod('OutboxStatus')
      if (!m) return
      Promise.resolve(m()).then(applyOutbox, function () {})
    }
    if (syncTracker && typeof syncTracker.subscribe === 'function') {
      paintCount(totalWaiting())
      anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
      paintSpin()
      syncTracker.subscribe(function (n) {
        // A settle's own repaint may have overwritten an overlay badge —
        // the re-assert below repaints the outbox's cards after it.
        paintCount(totalWaiting())
        anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
        paintSpin()
        updateLine() // the S14 quiet line follows the SAME source (one truth)
        for (var id in outboxCards) paintBadgeNodes(id, outboxCards[id])
      })
    }
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:outbox', function () { refreshOutbox() })
    }
    refreshOutbox()
    // The overlay's failed pills have no tracker retry closure (the dead
    // rows live in the OUTBOX) — clicking one opens the sheet where the
    // Retry affordance actually lives. Delegated AFTER sync-state's own
    // handler (a no-op for cards it does not know), the closest safe arm.
    document.addEventListener('click', function (e) {
      var pill = e.target && e.target.closest ? e.target.closest('[data-sync-retry]') : null
      if (pill && outboxCards[pill.getAttribute('data-sync-retry')] === 'failed') {
        e.preventDefault()
        e.stopPropagation()
        if (btn) btn.click()
      }
    })
    // v0.1.13 — the sound round's hero (the owner ask: "also in modal i want
    // syncing animation with icons and animation"): the living emblem above
    // the step rows. data-stage follows the round's ACTIVE step (connect /
    // upload / sync — morphing the central glyph + the choreography), and
    // data-kind settles it on the outcome (ok / warn / err — the ok pop, the
    // danger tint). setStage/setKind below own every flip; the CSS owns every
    // keyframe (prefers-reduced-motion respected).
    var hero = document.getElementById('db-sync-hero')
    function setStage(name) { if (hero) hero.setAttribute('data-stage', name) }
    function setKind(kind) { if (hero) hero.setAttribute('data-kind', kind) }
    // v0.1.12 — the pulled-boards reflex: set when an ok round MOVED mirror
    // rows (out.pulled > 0 — the cloud changed under the island's boot-time
    // render), consumed by the modal's close listener (Done or Esc) so the
    // reload lands AFTER the user reads the success panel, never under it.
    var needsReload = false

    function setText(id, text) { var el = document.getElementById(id); if (el) el.textContent = text }

    function localize() {
      btn.setAttribute('aria-label', t('btn'))
      btn.setAttribute('title', t('btn'))
      if (btnLabel) btnLabel.textContent = t('btnLabel')
      setText('db-sync-title', t('title'))
      var rows = stepsEl ? stepsEl.querySelectorAll('li[data-step]') : []
      for (var i = 0; i < rows.length; i++) {
        var label = rows[i].querySelector('.db-sync-label')
        var key = rows[i].getAttribute('data-step')
        if (label && key) label.textContent = t(key)
      }
      if (closeBtn) closeBtn.textContent = t('close')
      if (retryBtn) retryBtn.textContent = t('retry')
      if (doneBtn) doneBtn.textContent = t('done')
      setText('db-sync-details-title', t('detailsTitle'))
      setText('db-sync-held-title', t('heldTitle'))
      setText('db-sync-held-note', t('heldNote'))
      setText('db-sync-dead-title', t('deadTitle'))
      setText('db-sync-conflicts-title', t('conflictsTitle'))
      updateLine()
    }

    function setStep(name, state, note) {
      if (!stepsEl) return
      var li = stepsEl.querySelector('li[data-step="' + name + '"]')
      if (!li) return
      li.setAttribute('data-state', state)
      var mark = li.querySelector('.db-sync-mark')
      if (mark) {
        if (state === 'active') mark.innerHTML = SPIN
        else if (state === 'done') mark.innerHTML = CHECK
        else if (state === 'failed') mark.innerHTML = CROSS
        else mark.innerHTML = ''
      }
      // The server-minted detail lines ride under the step row (English by
      // nature — they are live facts, not UI chrome). An UNDEFINED note keeps
      // the existing one (the success belt only refreshes the states — it must
      // never wipe the details the events painted); an EMPTY string hides it
      // (an active step carries no fact yet).
      var noteEl = li.querySelector('.db-sync-note')
      if (!noteEl) {
        noteEl = document.createElement('span')
        noteEl.className = 'db-sync-note'
        li.appendChild(noteEl)
      }
      if (typeof note === 'undefined') {
        // keep the painted note (state-only refresh)
      } else if (note) { noteEl.textContent = note; noteEl.hidden = false }
      else noteEl.hidden = true
    }

    function showPanel(kind, title, body, retryable) {
      if (!panel) return
      if (kind === 'ok' && panelIcon) panelIcon.outerHTML = CHECK
      else if (kind === 'warn' && panelIcon) panelIcon.outerHTML = EXCHANGE
      else if (kind === 'err' && panelIcon) panelIcon.outerHTML = CROSS
      panelIcon = panel ? panel.querySelector('.icon') : null
      panel.setAttribute('data-kind', kind)
      if (panelTitle) panelTitle.textContent = title
      if (panelBody) panelBody.textContent = body || ''
      panel.hidden = false
      if (retryBtn) retryBtn.hidden = !retryable
      if (doneBtn) doneBtn.hidden = kind !== 'ok'
      if (closeBtn) closeBtn.hidden = kind === 'ok'
    }

    function timeStr(iso) {
      var d = iso ? new Date(iso) : new Date()
      if (isNaN(d.getTime())) d = new Date()
      try { return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) } catch (e) { return d.toString() }
    }

    function onDone(out) {
      syncing = false
      roundRunning = false
      paintSpin()
      paintStatus()
      if (!out || typeof out !== 'object') out = {}
      if (out.ok) {
        // Belt: the events may lag the promise (the same IPC, different lanes) —
        // a success verdict paints ALL steps done.
        setStep('connect', 'done')
        setStep('upload', 'done')
        setStep('sync', 'done')
        var note = out.uploaded > 0 ? fmt('uploaded', { u: out.uploaded }) : t('noneWaiting')
        var counts = fmt('projectsNote', { p: out.projects, b: out.boards })
        var when = fmt('okTime', { t: timeStr(out.at) })
        // v0.1.12 — the boards the round PULLED (live 200s — the mirror rows
        // that moved, deletions included) are named in the ok body, and the
        // close listener re-renders the board so they reach the SCREEN
        // (pulled=0 means nothing changed server-side — no reload, no claim).
        var refreshed = out.pulled > 0 ? fmt('updated', { n: out.pulled }) : ''
        if (refreshed) refreshed = ' · ' + refreshed
        needsReload = out.pulled > 0
        // v0.1.13 — the hero settles into the green verdict (the ok pop) and
        // the all-clear chime plays (cue #5: "when syncing complete" — the
        // sonic twin of this very panel; desktop-audio.js owns the synth).
        setKind('ok')
        if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
          window.hibanaAudio.play('sync')
        }
        showPanel('ok', t('okTitle'), t('okBody') + ' ' + note + refreshed + ' · ' + counts + ' · ' + when, false)
        return
      }
      if (out.code === 'busy') { setKind('err'); showPanel('err', t('busyTitle'), '', false); return }
      if (out.code === 'session') { setKind('err'); showPanel('err', t('sessionTitle'), '', false); return }
      if (out.code === 'unreachable') { setKind('err'); showPanel('err', t('unreachableTitle'), '', true); return }
      if (out.code === 'pending') { setKind('warn'); showPanel('warn', t('warnTitle'), out.message || '', true); return }
      setKind('err')
      showPanel('err', t('errTitle'), out.message || '', true)
    }

    function onReject() {
      syncing = false
      roundRunning = false
      paintSpin()
      setKind('err')
      showPanel('err', t('errTitle'), t('notWired'), false)
    }

    // M4/G14 — sync-status spec §9, the honest implementation (see the badge
    // note above). Called at every fresh round's start (the Sync press + the
    // modal's Try again — both are "pressing Sync" in §9's vocabulary).
    function markAllSyncingPerSpec9() {
      if (!syncTracker || typeof syncTracker.markAllSyncing !== 'function') return
      // The failed legs re-run FIRST, through their own Retry pill: the
      // delegated click drives the tracker's own track(id, retry) — the
      // exact path a human click on the pill drives. Outbox-overlay failures
      // (the dead rows in the sheet's list) have no tracker closure and no
      // tracker state, so their pills fall through untouched — the sheet's
      // Retry stays their affordance.
      if (typeof syncTracker.stateOf === 'function') {
        var pills = document.querySelectorAll('[data-sync-retry]')
        for (var i = 0; i < pills.length; i++) {
          var id = pills[i].getAttribute('data-sync-retry')
          if (id && syncTracker.stateOf(id) === 'failed') pills[i].click()
        }
      }
      syncTracker.markAllSyncing()
      paintCount(totalWaiting())
      anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
      paintSpin()
    }

    function run() {
      syncing = true
      roundRunning = true
      paintSpin()
      markAllSyncingPerSpec9()
      var syncNow = resolveBoundMethod('SyncNow')
      if (!syncNow) { onReject(); return }
      try {
        Promise.resolve(syncNow()).then(onDone, onReject)
      } catch (e) { onReject() }
    }

    function openSync() {
      localize()
      if (syncing) { dlg.showModal(); return } // reopen mid-round: the steps are live
      syncing = true
      needsReload = false // every fresh round re-earns its own reload verdict
      // v0.1.13 — every fresh round re-boots the hero too: connect stage, no
      // verdict yet (the ok pop/err tint from the previous round must never
      // leak into a new one).
      setStage('connect')
      setKind('')
      if (panel) panel.hidden = true
      if (retryBtn) retryBtn.hidden = true
      if (doneBtn) doneBtn.hidden = true
      if (closeBtn) closeBtn.hidden = false
      setStep('connect', 'pending')
      setStep('upload', 'pending')
      setStep('sync', 'pending')
      dlg.showModal()
      paintStatus()
      run()
    }

    btn.addEventListener('click', openSync)
    if (closeBtn) closeBtn.addEventListener('click', function () { dlg.close() })
    if (doneBtn) doneBtn.addEventListener('click', function () { dlg.close() })
    // S233: the corner ✕ — the Close/Done buttons' twin (the round continues
    // Go-side if closed mid-flight; the close listener below still honors the
    // pulled-boards reload verdict).
    var xBtn = document.getElementById('db-sync-x')
    if (xBtn) xBtn.addEventListener('click', function () { dlg.close() })
    if (retryBtn) retryBtn.addEventListener('click', function () {
      if (panel) panel.hidden = true
      if (retryBtn) retryBtn.hidden = true
      if (doneBtn) doneBtn.hidden = true
      if (closeBtn) closeBtn.hidden = false
      setStage('connect')
      setKind('')
      setStep('connect', 'pending')
      setStep('upload', 'pending')
      setStep('sync', 'pending')
      run()
    })

    // The Go shell's live step relay (main.go SetSyncEmit → EventsEmit
    // hibana:sync-progress {step, state, detail} — round.go's choreography).
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:sync-progress', function (payload) {
        if (!payload || typeof payload !== 'object') return
        if (!dlg.open) return // a stale event after the modal closed — the round still finishes Go-side
        setStep(payload.step, payload.state, payload.detail || '')
        // v0.1.13 — the hero follows the round's ACTIVE step (the glyph morph
        // + the choreography); a done/failed step leaves the stage where the
        // round stands until the next active step or the outcome takes it.
        if (payload.state === 'active' && payload.step) setStage(payload.step)
      })
    }

    // v0.1.12 — the pulled-boards reflex's trigger: the native close event
    // fires on EVERY exit (the Done button, the Esc cancel) — exactly when
    // the user has finished reading the success panel. An ok round that
    // moved mirror rows (needsReload — the ok body said so) reloads the
    // island, so the cloud's truth — the deletion made on hibana.ir —
    // reaches the VISIBLE board. The same re-boot the toolbar's Refresh
    // button owns, earned by the round's own pulled count; nothing reloads
    // when nothing changed server-side.
    dlg.addEventListener('close', function () {
      if (!needsReload) return
      needsReload = false
      location.reload()
    })

    // v-S14 (spec §8.5) — THE QUIET STATUS LINE: "Everything is saved" /
    // "N change(s) waiting to send" / "Offline — changes are saved on this
    // computer", from the SAME tracker the Sync button's count badge reads
    // (one source: the button and the line can never disagree) +
    // navigator.onLine. A fixed-height span (the CSS reserves the row slot),
    // so no layout shift when the text changes.
    var lineEl = document.getElementById('db-sync-line')
    function lineText() {
      if (typeof navigator !== 'undefined' && navigator.onLine === false) return t('lineOffline')
      var n = totalWaiting() // v-S16: the tracker + the outbox (one truth)
      return n > 0 ? fmt('lineWaiting', { n: n }) : t('lineSaved')
    }
    function updateLine() {
      if (!lineEl) return
      lineEl.textContent = lineText()
    }
    if (lineEl) {
      updateLine()
      window.addEventListener('online', updateLine)
      window.addEventListener('offline', updateLine)
    }

    // v-S14 (spec §8.5) — THE SYNC DETAILS: the sheet's data sections,
    // painted from the Go SyncStatus binding (the last sync time, the
    // per-area counts, the NAMED held operations, the dead operations with
    // their Retry, and the "Needs your attention" conflicts with Restore as
    // new / Discard). Painted on modal open, after every round, and after
    // every action below. The three bindings resolve at CALL time like
    // SyncNow (the v0.1.1 parse-time snapshot lesson).
    var statusMethod = null
    function paintStatus() {
      if (refreshOutbox) refreshOutbox() // v-S16: sheet actions change the queue — the overlay follows
      if (!statusMethod) statusMethod = resolveBoundMethod('SyncStatus')
      if (!statusMethod) return
      Promise.resolve(statusMethod()).then(function (st) {
        if (!st || typeof st !== 'object') return
        var details = document.getElementById('db-sync-details')
        if (details) details.hidden = false
        var last = document.getElementById('db-sync-last')
        if (last) last.textContent = st.lastSyncAt ? fmt('lastSync', { t: timeStr(st.lastSyncAt) }) : t('neverSynced')
        var areasEl = document.getElementById('db-sync-areas')
        if (areasEl) {
          var labels = { kanban: 'areaKanban', todo: 'areaTodo', notes: 'areaNotes', ideas: 'areaIdeas' }
          var nouns = { kanban: 'cards', todo: 'todoItems', notes: 'noteItems', ideas: 'ideaItems' }
          var rows = ''
          var list = st.areas || []
          for (var i = 0; i < list.length; i++) {
            var a = list[i]
            var text = a.rows + ' ' + t(nouns[a.area])
            if (a.pending > 0) text += ' · ' + fmt('waiting', { n: a.pending })
            rows += '<div class="db-sync-area"><span class="db-sync-area-name">' + esc(t(labels[a.area])) + '</span><span class="muted">' + esc(text) + '</span></div>'
          }
          areasEl.innerHTML = rows
        }
        // M4/G11 — the pending-uploads line: the media queue's own count,
        // named beside the areas (the sheet's visible arm of the badge +
        // quiet-line truth).
        var mediaEl = document.getElementById('db-sync-media')
        if (mediaEl) {
          var mediaN = st.media || 0
          mediaEl.hidden = !mediaN
          if (mediaN) mediaEl.textContent = fmt('mediaWaiting', { n: mediaN })
        }
        var heldEl = document.getElementById('db-sync-held')
        if (heldEl) {
          var held = st.pendingOps || []
          heldEl.hidden = held.length === 0
          listOps('db-sync-held-list', held, false)
        }
        var deadEl = document.getElementById('db-sync-dead')
        if (deadEl) {
          var dead = st.deadOps || []
          deadEl.hidden = dead.length === 0
          listOps('db-sync-dead-list', dead, true)
        }
        var confEl = document.getElementById('db-sync-conflicts')
        if (confEl) {
          var conflicts = st.conflicts || []
          confEl.hidden = conflicts.length === 0
          var ul = document.getElementById('db-sync-conflicts-list')
          if (ul) {
            var html = ''
            for (var j = 0; j < conflicts.length; j++) {
              var c = conflicts[j]
              var label = (c.title ? c.title : c.entity + ' ' + c.entityId)
              html += '<li class="db-sync-op"><span class="db-sync-op-name">' + esc(label) + '</span>' +
                '<span class="muted small">' + esc(t('conflictDeleted')) + '</span>' +
                '<span class="db-sync-op-actions">' +
                '<button type="button" class="btn small" data-sync-conflict="restore" data-sync-conflict-id="' + c.id + '">' + esc(t('restore')) + '</button> ' +
                '<button type="button" class="btn ghost small" data-sync-conflict="discard" data-sync-conflict-id="' + c.id + '">' + esc(t('discard')) + '</button>' +
                '</span></li>'
            }
            ul.innerHTML = html
          }
        }
      }, function () { /* the binding rejected (not wired) — the sections stay hidden */ })
    }
    // listOps paints one op list; withRetry adds the Retry button (the dead
    // list's affordance — the row revives and ships immediately Go-side).
    function listOps(id, ops, withRetry) {
      var ul = document.getElementById(id)
      if (!ul) return
      var html = ''
      for (var i = 0; i < ops.length; i++) {
        var o = ops[i]
        var label = o.entity + ' ' + o.entityId
        var note = o.lastError ? o.lastError : ''
        html += '<li class="db-sync-op"><span class="db-sync-op-name">' + esc(label) + '</span>' +
          (note ? '<span class="muted small">' + esc(note) + '</span>' : '') +
          (withRetry ? '<span class="db-sync-op-actions"><button type="button" class="btn small" data-sync-retry-op="' + o.seq + '">' + esc(t('retry')) + '</button></span>' : '') +
          '</li>'
      }
      ul.innerHTML = html
    }
    // esc keeps server-shaped strings (titles, errors) out of the markup.
    function esc(v) {
      return String(v == null ? '' : v).replace(/[&<>"']/g, function (ch) {
        return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]
      })
    }
    // The sheet's actions (delegated): Retry revives a dead op (it ships
    // immediately Go-side — one drain round); Restore-as-new re-creates the
    // conflicted item from the local copy with a NEW id (the create enqueues
    // and ships — the visible round runs so the user sees it land); Discard
    // drops the local copy. Every action refreshes the sheet.
    document.addEventListener('click', function (e) {
      var btn = e.target && e.target.closest ? e.target.closest('[data-sync-retry-op], [data-sync-conflict]') : null
      if (!btn) return
      if (btn.hasAttribute('data-sync-retry-op')) {
        var seq = parseInt(btn.getAttribute('data-sync-retry-op'), 10)
        var m = resolveBoundMethod('RetryOutboxOp')
        if (m) Promise.resolve(m(seq)).then(paintStatus, paintStatus)
        return
      }
      var action = btn.getAttribute('data-sync-conflict')
      var cid = parseInt(btn.getAttribute('data-sync-conflict-id'), 10)
      var m2 = resolveBoundMethod('ResolveConflictAction')
      if (!m2) return
      btn.disabled = true
      Promise.resolve(m2(cid, action)).then(function () {
        paintStatus()
        if (action === 'restore') {
          // The restored item ships NOW: the visible round (the steps re-run
          // and the panel names the upload — the user sees the restore land).
          if (!syncing) {
            needsReload = true
            run()
          }
        }
      }, function () { btn.disabled = false; paintStatus() })
    })

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the open-time language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-sync.css — see the recovery note above for what it owns.
// ---------------------------------------------------------------------------
const DESKTOP_SYNC_CSS = `/* desktop-sync.css — the manual sync modal's step rows + result panels (v0.1.6;
   v0.1.8 grew it: the toolbar's fill-colored Sync pill + the Sprints/Labels
   twin sizing — the owner ask: "a sync button on the header of app, next to
   sprints and labels, but colored. (fill colored)" + "sprints and labels need
   to be same size").
   v0.1.15 grew it again — the COMPLETE-facts fix (the owner ask: "when you
   sync using Hibana Desktop, the modal is not complete and needs fix"): the
   step notes are the round's LIVE FACTS ("signed in as aliassadi@live.com",
   "every board already current · 7 project(s) · 7 board(s)") and the old
   side-by-side 60%-cap ellipsis cut them mid-word — the modal looked done
   but PROVED nothing readable. The rows are now a mark + (label, note)
   grid: the note owns its own full-width line UNDER the label and WRAPS.
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json.
   The dialog + .modal card are the island's own (components.css) — this sheet
   starts INSIDE the card. */

/* The three step rows: pending (muted ring) → active (the accent ring spins)
   → done (the green check) / failed (the red cross). v0.1.15: the row is a
   GRID — the mark in column one, the label + its live fact stacked in
   column two — so the note can take the FULL card width and wrap instead
   of ellipsizing at 60%. */
.db-sync-steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.8rem;
}
.db-sync-steps li {
  display: grid;
  grid-template-columns: auto 1fr;
  align-items: start;
  column-gap: 0.65rem;
  row-gap: 0.15rem;
  color: var(--muted);
  font-size: var(--fs-md);
  transition: color 0.18s ease;
}
.db-sync-steps li .db-sync-label { grid-column: 2; }
.db-sync-steps li[data-state='active'] { color: var(--fg); }
.db-sync-steps li[data-state='done'] { color: var(--fg); }
.db-sync-steps li[data-state='failed'] { color: var(--err); }

.db-sync-mark {
  grid-column: 1;
  margin-block-start: 0.05rem; /* optical: the ring centers on the label's cap height, not the taller note */
  inline-size: 1.4rem;
  block-size: 1.4rem;
  border-radius: 50%;
  border: 1.5px solid var(--line-strong);
  display: grid;
  place-items: center;
  color: inherit;
  background: transparent;
  transition: border-color 0.18s ease, background-color 0.18s ease;
}
.db-sync-mark .icon { width: 0.95rem; height: 0.95rem; stroke-width: 2.6; }
.db-sync-steps li[data-state='active'] .db-sync-mark { border-color: var(--accent); }
.db-sync-steps li[data-state='done'] .db-sync-mark {
  border-color: var(--ok);
  color: var(--ok);
  background: color-mix(in srgb, var(--ok) 10%, transparent);
}
.db-sync-steps li[data-state='failed'] .db-sync-mark {
  border-color: var(--err);
  color: var(--err);
  background: color-mix(in srgb, var(--err) 10%, transparent);
}

/* The small activity ring (NOT .hibana-spinner — that one is the big pulsing
   loading ring, layout.css:1143; the modal needs the mark-sized one). */
.db-sync-spin {
  display: block;
  inline-size: 0.85rem;
  block-size: 0.85rem;
  border-radius: 50%;
  border: 2px solid color-mix(in srgb, var(--accent) 25%, transparent);
  border-block-start-color: var(--accent);
  animation: db-sync-rotate 0.7s linear infinite;
}
@keyframes db-sync-rotate { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) {
  .db-sync-spin { animation-duration: 1.6s; }
}

/* The live fact under its step ("hibana.ir reached", "signed in as …", "7
   project(s) · 7 board(s)") — v0.1.15: the note is the REASON the modal
   exists (the round's proof), so it takes the row's full second column on
   its own line, wraps to as many lines as the truth needs, and never
   ellipsizes. overflow-wrap:anywhere keeps a long email or a no-break
   token inside the card instead of stretching it. */
.db-sync-note {
  grid-column: 2;
  font-size: 0.82em;
  color: var(--muted);
  white-space: normal;
  overflow-wrap: anywhere;
  min-inline-size: 0;
}

/* The result panel (one element, three kinds): ok = the green "Everything
   synced — will not vanish" verdict; warn = held outbox ops named honestly;
   err = the failure with the in-place retry. */
.db-sync-panel {
  display: flex;
  align-items: flex-start;
  gap: 0.7rem;
  padding: 0.85rem 0.95rem;
  border-radius: var(--radius-sm);
  border: 1px solid var(--line);
  background: var(--bg);
}
.db-sync-panel .icon { width: 1.5rem; height: 1.5rem; flex: none; margin-top: 0.1rem; stroke-width: 2.2; }
.db-sync-panel strong { display: block; font-size: var(--fs-md); color: var(--fg); }
.db-sync-panel p { margin: 0.15rem 0 0; white-space: pre-line; }
.db-sync-panel[data-kind='ok'] {
  border-color: color-mix(in srgb, var(--ok) 38%, transparent);
  background: color-mix(in srgb, var(--ok) 8%, transparent);
}
.db-sync-panel[data-kind='ok'] .icon { color: var(--ok); }
.db-sync-panel[data-kind='warn'] {
  border-color: color-mix(in srgb, var(--accent) 38%, transparent);
  background: color-mix(in srgb, var(--accent) 8%, transparent);
}
.db-sync-panel[data-kind='warn'] .icon { color: var(--accent); }
.db-sync-panel[data-kind='err'] {
  border-color: color-mix(in srgb, var(--err) 38%, transparent);
  background: color-mix(in srgb, var(--err) 7%, transparent);
}
.db-sync-panel[data-kind='err'] .icon { color: var(--err); }

.db-sync-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
[dir='rtl'] .db-sync-actions { justify-content: flex-start; }

/* The modal card is a compact result dialog — the base .modal padding breathes
   a little tighter. */
.db-sync-modal h2 { margin: 0; }

/* v0.1.8 — the board toolbar row (the owner ask: "sprints and labels need to
   be same size"): Sprints is an <a class="btn ghost small"> — a.ghost's own
   explicit box (base.css: padding 0.55rem 0.75rem, weight 400) diverges from
   its sibling Labels <button class="btn ghost small"> (the global button box:
   0.55rem 1rem + the 500 label weight) — one read visibly WIDER and BOLDER
   than the other. ONE #id rule pins BOTH to the button's own twin metrics:
   identical padding, font, weight, and height. */
#db-sprint-link,
#db-labels-btn {
  padding: 0.55rem 1rem;
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  white-space: nowrap;
}

/* v0.1.8 — the toolbar's Sync button (the owner ask: VISIBLE + FILL-COLORED,
   next to Sprints and Labels): the bare-<button> CTA grammar (base.css S186 —
   a plain <button> IS the app's solid primary: the --cta fill, the white
   --btn-text label, --cta-hover on hover/active — theme-native in light AND
   claude-dark), laid out as an icon + label pill at the SAME twin metrics as
   its neighbors. Sprints/Labels stay neutral ghosts so the ONE colored action
   in the toolbar row is Sync. */
#db-sync-button {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.55rem 1rem;
  border: 1px solid transparent; /* the ghost twins carry a 1px hairline — a transparent border keeps all three boxes the exact same height */
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  white-space: nowrap;
}
#db-sync-button .icon { flex: none; }
#db-sync-button { position: relative; } /* v0.1.21: the count badge's corner anchor */
/* v0.1.21 — THE COUNT BADGE (hibana-sync-status-spec §9): pending + failed cards,
   from the SAME tracker the cards' badges paint from (the island's sync-state.js);
   hidden at zero. Danger fill + the CTA's own --btn-text ink — no new hex; the
   --card ring separates it from the toolbar surface. The rotation reuses this
   sheet's own db-sync-rotate keyframes, reduced-motion guarded. */
.db-sync-count {
  position: absolute;
  top: -0.42rem;
  inset-inline-end: -0.42rem;
  min-inline-size: 1.02rem;
  block-size: 1.02rem;
  padding-inline: 0.28rem;
  border-radius: 999px;
  background: var(--danger);
  color: var(--btn-text);
  font-size: 0.66rem;
  font-weight: 700;
  line-height: 1.02rem;
  text-align: center;
  box-shadow: 0 0 0 2px var(--card);
}
.db-sync-count[hidden] { display: none; }
#db-sync-button.db-sync-running .icon { animation: db-sync-rotate 1.2s linear infinite; }
@media (prefers-reduced-motion: reduce) {
  #db-sync-button.db-sync-running .icon { animation: none; }
}

/* v0.1.13 — THE HERO (the owner ask: "also in modal i want syncing animation
   with icons and animation"): the round's living emblem, a compact stage
   above the factual step rows. One 4.6rem emblem carries the whole
   choreography — the pulse ring reaches out on connect, three packets rise
   through upload, the h-spark orbits while the round is in flight, and the
   central glyph MORPHS per stage (cloud -> upload arrow -> orbit ->
   check/cross) with the ok pop settling the emblem into the green verdict.
   js/desktop-sync.js flips data-stage (the live hibana:sync-progress
   events) + data-kind (the outcome); every keyframe lives here. */
.db-sync-hero {
  display: flex;
  justify-content: center;
  margin-block-end: -0.35rem; /* the emblem breathes tight under the title's grid gap */
}
.db-sync-emblem {
  position: relative;
  inline-size: 4.6rem;
  block-size: 4.6rem;
  border-radius: 50%;
  border: 1px solid var(--line-strong);
  background: color-mix(in srgb, var(--accent) 5%, var(--card));
  transition: border-color 0.25s ease, background-color 0.25s ease;
}

/* The glyphs: only the matching one shows; the rest rest at scale(0.6) +
   transparent, so every stage flip is a morph (a 280ms cubic pop), never
   a swap. The kind rules sit AFTER the stage rules — a settled verdict
   (ok/warn/err) overrides whatever stage the round last stood at. */
.db-sync-glyph {
  position: absolute;
  inset: 0;
  margin: auto;
  inline-size: 1.8rem;
  block-size: 1.8rem;
  stroke-width: 1.9;
  color: var(--accent);
  opacity: 0;
  transform: scale(0.6);
  transition: opacity 0.28s ease, transform 0.28s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.db-sync-hero[data-stage='connect'] .db-sync-glyph-connect,
.db-sync-hero[data-stage='upload'] .db-sync-glyph-upload,
.db-sync-hero[data-stage='sync'] .db-sync-glyph-orbit { opacity: 1; transform: scale(1); }
.db-sync-hero[data-kind='ok'] .db-sync-glyph-ok,
.db-sync-hero[data-kind='warn'] .db-sync-glyph-orbit,
.db-sync-hero[data-kind='err'] .db-sync-glyph-err { opacity: 1; transform: scale(1); }
.db-sync-hero[data-kind='ok'] .db-sync-glyph-ok { color: var(--ok); }
.db-sync-hero[data-kind='err'] .db-sync-glyph-err { color: var(--err); }

/* The verdict settle: the emblem itself tints with the outcome — the green
   ring for ok (the step marks' own --ok grammar), the danger ring for err. */
.db-sync-hero[data-kind='ok'] .db-sync-emblem {
  border-color: color-mix(in srgb, var(--ok) 45%, transparent);
  background: color-mix(in srgb, var(--ok) 9%, transparent);
}
.db-sync-hero[data-kind='err'] .db-sync-emblem {
  border-color: color-mix(in srgb, var(--err) 45%, transparent);
  background: color-mix(in srgb, var(--err) 8%, transparent);
}
.db-sync-hero[data-kind='warn'] .db-sync-emblem {
  border-color: color-mix(in srgb, var(--accent) 45%, transparent);
}

/* The connect pulse: the ring reaches OUT (scale + fade, an outgoing
   handshake) exactly while the connect step is ACTIVE and no verdict sits. */
.db-sync-ring {
  position: absolute;
  inset: -1px;
  border-radius: 50%;
  border: 1.5px solid color-mix(in srgb, var(--accent) 55%, transparent);
  opacity: 0;
  pointer-events: none;
}
.db-sync-hero[data-stage='connect'][data-kind=''] .db-sync-ring {
  animation: db-sync-pulse 1.15s ease-out infinite;
}
@keyframes db-sync-pulse {
  0% { opacity: 0.65; transform: scale(1); }
  100% { opacity: 0; transform: scale(1.45); }
}

/* The orbit: the h-spark circles the emblem while a round is in flight
   (kind='') — faster through the sync stage — and stops dead on every
   verdict. The spark is the accent dot with a soft glow, the loader-mark
   grammar's own tiny descendant. */
.db-sync-orbit {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
.db-sync-spark {
  position: absolute;
  top: -2.5px;
  left: 50%;
  margin-left: -2.5px;
  inline-size: 5px;
  block-size: 5px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 8px color-mix(in srgb, var(--accent) 60%, transparent);
}
.db-sync-hero[data-kind=''] .db-sync-orbit { animation: db-sync-orbit 1.6s linear infinite; }
.db-sync-hero[data-stage='sync'][data-kind=''] .db-sync-orbit { animation-duration: 1.1s; }
@keyframes db-sync-orbit { to { transform: rotate(360deg); } }

/* The upload packets: three dots rise through the emblem exactly while the
   upload step is ACTIVE — changes visibly ON THE WAY UP, staggered. */
.db-sync-packets {
  position: absolute;
  inset: 0;
  opacity: 0;
  pointer-events: none;
}
.db-sync-packets span {
  position: absolute;
  bottom: 0.55rem;
  left: 50%;
  inline-size: 3px;
  block-size: 3px;
  margin-left: -1.5px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--accent) 75%, transparent);
  opacity: 0;
}
.db-sync-hero[data-stage='upload'][data-kind=''] .db-sync-packets { opacity: 1; }
.db-sync-hero[data-stage='upload'][data-kind=''] .db-sync-packets span { animation: db-sync-rise 0.9s ease-in infinite; }
.db-sync-hero[data-stage='upload'][data-kind=''] .db-sync-packets span:nth-child(2) { animation-delay: 0.3s; margin-left: 0.35rem; }
.db-sync-hero[data-stage='upload'][data-kind=''] .db-sync-packets span:nth-child(3) { animation-delay: 0.6s; margin-left: -1rem; }
@keyframes db-sync-rise {
  0% { opacity: 0; transform: translateY(0); }
  25% { opacity: 0.9; }
  100% { opacity: 0; transform: translateY(-1.5rem); }
}

/* The ok pop: the check lands with the same overshoot the glyph morph uses
   — the settle IS the satisfaction beat, paired with the all-clear chime. */
.db-sync-hero[data-kind='ok'] .db-sync-glyph-ok {
  animation: db-sync-pop 0.45s cubic-bezier(0.34, 1.56, 0.64, 1);
}
@keyframes db-sync-pop {
  0% { transform: scale(0.35); }
  60% { transform: scale(1.18); }
  100% { transform: scale(1); }
}

/* The step rows' own life: a step turning done pops its check in (the same
   overshoot grammar), and the result panel slides up into place instead of
   snapping — the whole modal moves with the round now. */
.db-sync-steps li[data-state='done'] .db-sync-mark .icon {
  animation: db-sync-pop 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.db-sync-panel:not([hidden]) {
  animation: db-sync-panel-in 0.3s ease;
}
@keyframes db-sync-panel-in {
  from { opacity: 0; transform: translateY(6px); }
  to { opacity: 1; transform: translateY(0); }
}

/* The motion budget: reduced motion keeps the STATE legible (the glyph
   morph + the verdict tints are information, not ornament) but spends no
   loops — the pulse/orbit/packets/rise animations go still, the pops and
   the slide vanish (the glyph morph relaxes to a plain 180ms linear fade),
   and the activity ring spins at the modal's own reduced tempo. */
@media (prefers-reduced-motion: reduce) {
  .db-sync-hero[data-stage='connect'][data-kind=''] .db-sync-ring { animation: none; }
  .db-sync-hero[data-stage='upload'][data-kind=''] .db-sync-packets span { animation: none; }
  .db-sync-hero[data-kind=''] .db-sync-orbit { animation-duration: 1.6s; }
  .db-sync-glyph { transition-duration: 0.18s; transition-timing-function: linear; }
  .db-sync-hero[data-kind='ok'] .db-sync-glyph-ok,
  .db-sync-steps li[data-state='done'] .db-sync-mark .icon { animation: none; }
  .db-sync-panel:not([hidden]) { animation: none; }
}

/* ══ S211 (owner: "the sync modal, two success svg icons collide with each
   other") ════════════════════════════════════════════════════════════════
   ROOT CAUSE: the hero emblem carries 5 glyphs (connect/upload/orbit/ok/err),
   all position:absolute; inset:0; margin:auto — stacked in the SAME spot. The
   stage rules light the stage glyph (connect/upload/orbit) based on data-stage;
   the kind rules light the verdict glyph (ok/warn/err) based on data-kind. BUT
   when a verdict lands (setKind('ok')) the stage attribute is NEVER cleared —
   data-stage stays at 'sync' (or whichever step was last active), so BOTH the
   stage's orbit glyph AND the verdict's ok glyph sit at opacity:1, overlapping
   in the center of the emblem. The original comment claimed "a settled verdict
   overrides whatever stage the round last stood at" — but CSS doesn't override
   across DIFFERENT elements (orbit ≠ ok); both stayed visible.

   FIX: when a verdict (ok/warn/err) is set, explicitly hide the STAGE glyphs.
   (warn keeps the orbit glyph — it IS the warn verdict's own glyph, so only
   connect+upload are dimmed for warn; ok and err dim all three.) */
.db-sync-hero[data-kind='ok'] .db-sync-glyph-connect,
.db-sync-hero[data-kind='ok'] .db-sync-glyph-upload,
.db-sync-hero[data-kind='ok'] .db-sync-glyph-orbit,
.db-sync-hero[data-kind='warn'] .db-sync-glyph-connect,
.db-sync-hero[data-kind='warn'] .db-sync-glyph-upload,
.db-sync-hero[data-kind='err'] .db-sync-glyph-connect,
.db-sync-hero[data-kind='err'] .db-sync-glyph-upload,
.db-sync-hero[data-kind='err'] .db-sync-glyph-orbit {
  opacity: 0;
  transform: scale(0.6);
}

/* ══ S211 (owner: "the dark mode/light mode is not centered") ══════════════
   ROOT CAUSE: the toolbar's theme toggle (#db-theme-toggle) rides the global
   [data-theme-toggle] rule from base.css — a 1.75rem (28px) square with
   padding:0. The labeled toolbar buttons (Sync, Refresh, Sprints, Labels) sit
   at ~2.35rem tall (padding:0.55rem 1rem + font). The 28px theme toggle is
   SHORTER than every sibling, so in the flex row (align-items:center) it reads
   as misaligned/off — and its tight 28px width next to the settings gear's
   wider box made the two icon buttons look packed/colliding.

   FIX: the toolbar's icon-only buttons (theme toggle + settings gear) now
   share ONE square size that matches the labeled buttons' height, with the
   icon centered via inline-grid place-items. (Specificity .db-toolbar #id at
   (1,1,0) beats both [data-theme-toggle] (0,1,0) and button{} (0,0,1).) */
.db-toolbar #db-theme-toggle,
.db-toolbar #db-settings-button {
  inline-size: auto;
  block-size: auto;
  min-block-size: 2.35rem;
  min-inline-size: 2.35rem;
  padding: 0.55rem;
  display: inline-grid;
  place-items: center;
  line-height: 1;
}
.db-toolbar #db-theme-toggle .icon,
.db-toolbar #db-settings-button .icon {
  inline-size: 1.15rem;
  block-size: 1.15rem;
}

/* S14 (spec §8.5) — THE QUIET STATUS LINE: "Everything is saved" / "N
   change(s) waiting to send" / "Offline — changes are saved on this
   computer". A muted, fixed-height span beside the sync actions: the row
   slot is reserved (min-block-size matches the twin buttons) so text
   changes NEVER shift the toolbar layout. Logical properties only — RTL
   mirrors for free. */
.db-sync-line {
  display: inline-block;
  min-block-size: 2.35rem;
  display: inline-flex;
  align-items: center;
  color: var(--muted);
  font-size: 0.78rem;
  line-height: 1.25;
  padding-inline: 0.5rem;
  max-inline-size: 26ch;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* S14 (spec §8.5) — THE SYNC DETAILS (the sheet's data sections): the last
   sync line, the per-area counts, the NAMED held ops, the dead ops with
   their Retry, and the "Needs your attention" conflicts with Restore as
   new / Discard. Quiet, muted, stackable under the step rows — the sheet
   never competes with the round's choreography (it sits under the panel). */
.db-sync-details {
  display: grid;
  gap: 0.6rem;
  margin-block-start: 1rem;
  padding-block-start: 1rem;
  border-block-start: 1px solid var(--border);
  text-align: start;
}
.db-sync-details[hidden] { display: none; }
.db-sync-details-title {
  font-size: 0.92rem;
  margin: 0;
}
.db-sync-last {
  margin: 0;
}
.db-sync-areas {
  display: grid;
  gap: 0.25rem;
  margin: 0;
}
.db-sync-area {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  justify-content: space-between;
  font-size: 0.85rem;
}
.db-sync-area-name { font-weight: 600; }
.db-sync-section {
  display: grid;
  gap: 0.35rem;
}
.db-sync-section[hidden] { display: none; }
.db-sync-section-title {
  font-size: 0.85rem;
  margin: 0;
  margin-block-start: 0.35rem;
}
.db-sync-ops {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.35rem;
}
.db-sync-op {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.85rem;
}
.db-sync-op-name {
  font-weight: 600;
  overflow-wrap: anywhere;
}
.db-sync-op .muted {
  flex: 1 1 12ch;
  overflow-wrap: anywhere;
}
.db-sync-op-actions {
  margin-inline-start: auto;
  display: inline-flex;
  gap: 0.35rem;
  flex: 0 0 auto;
}
.db-sync-op-actions .btn { block-size: auto; }

/* The dead list's Retry + the conflict actions paint in the app's own
   button grammar (base.css) — nothing new, just placement. Dark follows
   the variables for free. */
@media (prefers-reduced-motion: reduce) {
  /* The sheet is static text — nothing moves; the guard is explicit for
     parity with the modal's own reduced-motion rules. */
  .db-sync-details * { animation: none !important; transition: none !important; }
}
`

// desktop-logout.js — the sign-out controller (v0.1.9 — the owner ask: "It
// must also have option of logout and enter with a new account"). The
// toolbar's #db-logout-button opens the #db-logout-dialog confirm; the
// confirm resolves the Go Logout binding at CLICK time (the v0.1.1 lesson) —
// the round-trip is Go-side and best-effort, and the {ok:true} resolve
// location.reload()s into the login card, where the user enters the new
// account (desktop-login.js → Go Login → reload → the kanban). The button /
// title / cancel / confirm labels ride the pin's own dictionaries via
// data-i18n (nav.signout + common.cancel — present in BOTH island
// dictionaries, verified @ the pin); only the body copy + the failure lines
// are this file's own EN/FA pair, live-flipped off html[lang].
const DESKTOP_LOGOUT_JS = `// desktop-logout.js — the sign-out option + its confirm dialog (v0.1.9 — the
// owner ask: "It must also have option of logout and enter with a new account").
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-sync.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS: the toolbar's #db-logout-button → the #db-logout-dialog
// confirm → the Go Logout binding (internal/ui.API.Logout — POST /api/auth/logout
// happens Go-SIDE, best-effort; then the cookie, the persisted session file, the
// ETag cache and the mirror's account-scoped rows all die Go-side) → on ok a
// location.reload(): the shell serves the document with data-desktop-authed="false",
// the login card opens at first paint, and signing in with the new account boots its
// kanban. The title/confirm/cancel labels ride the pin's own i18n keys
// (nav.signout / common.cancel — data-i18n on the markup, live-flipped by i18n.js);
// only the body copy + the failure lines are this file's own EN/FA pair.
//
// WHAT IT MUST NEVER OWN: no cookie/token handling, no credential storage, no
// storage of any kind — all Go-side.
(function () {
  'use strict'

  var STR = {
    en: {
      body: 'Your boards live safe on the Hibana cloud — sign in again any time to load them back.',
      notWired: 'The desktop bridge is not wired — restart the app.',
      unreachable: 'Cannot reach hibana.ir — check your connection and try again.'
    },
    fa: {
      body: 'تخته‌های شما در ابر هیبانا امن هستند — هر وقت خواستید دوباره وارد شوید و آن‌ها را بارگذاری کنید.',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      unreachable: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }

  // The bridge resolver — the same defensive chain desktop-login.js/-sync.js
  // use (all generated + drift-controlled; the duplication is by design so
  // the sign-out keeps working even if the shim's internal shape ever evolves).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var btn = document.getElementById('db-logout-button')
    var dlg = document.getElementById('db-logout-dialog')
    if (!btn || !dlg || typeof dlg.showModal !== 'function') return

    var body = document.getElementById('db-logout-body')
    var errEl = document.getElementById('db-logout-error')
    var confirmBtn = document.getElementById('db-logout-confirm')
    var cancelBtn = document.getElementById('db-logout-cancel')
    var busy = false

    function localize() {
      // The button/title/cancel/confirm labels ride data-i18n (i18n.js owns
      // them, live-flipped); only the body line is this file's pair.
      if (body) body.textContent = t('body')
    }

    function fail(msg) {
      if (!errEl) return
      errEl.textContent = msg
      errEl.hidden = false
    }

    function reset() {
      busy = false
      if (confirmBtn) confirmBtn.disabled = false
      if (cancelBtn) cancelBtn.disabled = false
      if (errEl) errEl.hidden = true
    }

    confirmBtn.addEventListener('click', function () {
      if (busy) return
      busy = true
      if (confirmBtn) confirmBtn.disabled = true
      if (cancelBtn) cancelBtn.disabled = true
      if (errEl) errEl.hidden = true
      var bridgeLogout = resolveBoundMethod('Logout')
      if (!bridgeLogout) { reset(); fail(t('notWired')); return }
      try {
        Promise.resolve(bridgeLogout()).then(function (res) {
          if (res && res.ok) {
            // The LOCAL account state is gone — reload: the shell serves the
            // document with data-desktop-authed="false", the login card
            // paints at the first frame, and the user signs in with the new
            // account (desktop-login.js → Go Login → reload → the kanban).
            location.reload()
            return
          }
          reset()
          fail(t('unreachable'))
        }, function () {
          reset()
          fail(t('unreachable'))
        })
      } catch (e) { reset(); fail(t('notWired')) }
    })

    if (cancelBtn) cancelBtn.addEventListener('click', function () { if (!busy) dlg.close() })
    // S233: the corner ✕ — the Cancel button's twin through delegation, so the
    // busy guard holds on BOTH paths (an in-flight sign-out is never dropped).
    var xBtn = document.getElementById('db-logout-x')
    if (xBtn) xBtn.addEventListener('click', function () { if (cancelBtn) cancelBtn.click(); else if (!busy) dlg.close() })
    btn.addEventListener('click', function () {
      if (busy) return
      localize()
      dlg.showModal()
    })

    // Live language flips (i18n.js owns html[lang]) — relabel the body line.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the label stays at the open-time language */ }
  })
})()
`

// desktop-logout.css — the sign-out round's desktop-owned styles (v0.1.9 — the
// owner ask: "It must also have option of logout and enter with a new account").
// The dialog + .modal card are the island's own (components.css — the .modal
// grid's 1rem gap already spaces the title/body/error/actions stack); this
// sheet only pins the toolbar button's icon+label box (the twin metrics) and
// the confirm row.
const DESKTOP_LOGOUT_CSS = `/* desktop-logout.css — the sign-out round (v0.1.9 — the owner ask: "It must
   also have option of logout and enter with a new account").
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json.
   The dialog + .modal card are the island's own (components.css) — this sheet
   starts INSIDE the card. */

/* The toolbar's Log out button — the account zone at the row's END (after the
   theme toggle). Ghost on purpose (account actions are not CTAs — Sync stays
   the ONE colored action in the row), the log-out glyph + the pin's own
   nav.signout label, laid out as an icon+label pill at the same twin metrics
   as Sprints/Labels/Sync (the S220 "same size" grammar). */
#db-logout-button {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  white-space: nowrap;
}
#db-logout-button .icon { flex: none; }

/* The confirm dialog's action row — the .db-sync-actions grammar (the pair
   right-aligned, start-aligned under RTL). The .modal grid's own gap spaces
   the title / body / error stack above it. */
.db-logout-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
[dir='rtl'] .db-logout-actions { justify-content: flex-start; }
.db-logout-modal h2 { margin: 0; }
`

// ---------------------------------------------------------------------------
// desktop-newproject.js — generated below into dist/js/ (the v0.1.11
// new-project round). Written without template literals/backticks so it can
// nest in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_NEWPROJECT_JS = `// desktop-newproject.js — the new-project round (v0.1.11 — the owner ask:
// "Add ability to define a new project, and get a kanban for it as well. this
// project then will be updated in hibana's cloudflare as a new project.").
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-logout.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS: the ability to DEFINE a project on the desktop and get
// its kanban — a LIVE cloud create, not a local stub:
//   1. THREE entry points: the switcher popup's "New project" row (injected by
//      the MutationObserver the moment board-page.js's openSwitch builds the
//      popup at runtime), and EVERY dead /projects.html link on the board
//      surface (the no-projects empty-state CTA, board-page.js:466; the fail
//      state, :920) — intercepted into the dialog because the embedded server
//      serves no projects page; the switcher list IS it. The popup's own
//      "All projects →" link (:371) is css-hidden (desktop-newproject.css).
//   2. THE CREATE: mint a client UUID v4 -> POST /api/projects {id, title,
//      description?, status:'planning'} through window.hibanaFetch — the
//      shim's fetch-compatible seam into the bridge's ONE Request transport
//      (the Go client stamps the Origin + the session cookie; the T6 write
//      gate passes) — the web API's own idempotent-by-client-id contract
//      (201 {ok,id} / 200 {ok,duplicate}: both mean the project EXISTS on
//      the Hibana cloud; routes/projects/index.ts:389).
//   3. THE KANBAN: on the ok resolve, location.assign the island's OWN
//      /kanban?project=<id> deep link — the boot loads the fresh board (GET
//      /api/projects/:id/devboard: the project + its empty columns), and the
//      island's own boot->recordBoard() writes hibana-kanban-last; THIS FILE
//      never touches storage (the island's code does, exactly as on the web).
//   4. status:'planning' — NOT the createProjectSchema's 'spark' default: the
//      switcher's list (GET /api/projects?sort=recent) EXCLUDES sparks
//      (routes/projects/index.ts:66), so a spark would never appear in the
//      very switcher it was created from; 'planning' is the first ACTIVE
//      stage — it lands in the list AND owns its kanban.
//
// WHAT IT MUST NEVER OWN: no cookie/token handling, no storage of any kind,
// no queue-less create posture (since S17 the create is Lane B's own —
// the write core + the outbox's project.create entity own the offline
// path; this file's unreachable line is the non-Lane-B failure belt).
(function () {
  'use strict'

  var STR = {
    en: {
      body: 'Name the project — it is created on the Hibana cloud (hibana.ir) and its Kanban board opens right here.',
      busy: 'Creating on hibana.ir…',
      notWired: 'The desktop bridge is not wired — restart the app.',
      unreachable: 'Cannot reach hibana.ir — check your connection and try again.',
      session: 'Your session expired — sign in again, then retry.',
      rate: 'Too many attempts — wait a minute and try again.',
      refused: 'hibana.ir refused the create — check the name and try again.',
      conflict: 'That project id already exists — try again.',
      emptyTitle: 'Give the project a name first.'
    },
    fa: {
      body: 'نام پروژه را وارد کنید — روی ابر هیبانا (hibana.ir) ساخته می‌شود و برد کانبانش همین‌جا باز می‌شود.',
      busy: 'در حال ساخت روی hibana.ir…',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      unreachable: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.',
      session: 'نشست شما منقضی شده — دوباره وارد شوید و تلاش کنید.',
      rate: 'تلاش‌های شما زیاد بوده — کمی صبر کنید و دوباره تلاش کنید.',
      refused: 'hibana.ir ساخت پروژه را نپذیرفت — نام را بررسی کنید و دوباره تلاش کنید.',
      conflict: 'پروژه‌ای با این شناسه موجود است — دوباره تلاش کنید.',
      emptyTitle: 'اول یک نام برای پروژه وارد کنید.'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }

  // The pin's own dictionaries carry every dialog label (cmdk.newProject /
  // sparks.title / sparks.description / cat.quickAdd / common.cancel — EN + FA
  // @ pin). Resolve at CALL time, never a parse-time snapshot (the v0.1.1
  // lesson) — the switcher row is runtime-injected, so data-i18n cannot own it.
  function pin(key, fallback) {
    var s = window.hibanaI18n ? window.hibanaI18n.t(key) : null
    return s && s !== key ? s : fallback
  }

  // The client-minted id — the create's idempotency key (the server re-validates
  // the uuid shape; a replay of the same id answers {ok,duplicate} 200 — the
  // offline-replay-safety contract the web quick-add itself rides).
  function uuid() {
    try {
      if (window.crypto && typeof window.crypto.randomUUID === 'function') return window.crypto.randomUUID()
    } catch (e) { /* fall through to the v4 shim */ }
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function (c) {
      var r = Math.random() * 16 | 0
      var v = c === 'x' ? r : (r & 0x3) | 0x8
      return v.toString(16)
    })
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var dlg = document.getElementById('db-newproject-dialog')
    if (!dlg || typeof dlg.showModal !== 'function') return

    var titleInput = document.getElementById('db-newproject-title-input')
    var descInput = document.getElementById('db-newproject-description')
    var body = document.getElementById('db-newproject-body')
    var errEl = document.getElementById('db-newproject-error')
    var createBtn = document.getElementById('db-newproject-create')
    var cancelBtn = document.getElementById('db-newproject-cancel')
    var busy = false

    function authed() {
      // The login gate owns an unauthenticated surface (the shell serves
      // data-desktop-authed on <html> at every paint — the first-paint rule).
      return document.documentElement.getAttribute('data-desktop-authed') !== 'false'
    }

    function fail(msg) {
      if (!errEl) return
      errEl.textContent = msg
      errEl.hidden = false
    }

    function reset() {
      busy = false
      if (createBtn) { createBtn.disabled = false; createBtn.textContent = pin('cat.quickAdd', 'Create') }
      if (cancelBtn) cancelBtn.disabled = false
    }

    function localize() {
      if (body) body.textContent = t('body')
      // The runtime-injected switcher row's label — the pin's own
      // cmdk.newProject (EN 'New project' / FA 'پروژهٔ جدید').
      var rowLabel = document.getElementById('db-switch-new-label')
      if (rowLabel) rowLabel.textContent = pin('cmdk.newProject', 'New project')
      var row = document.getElementById('db-switch-new')
      if (row) {
        var lbl = pin('cmdk.newProject', 'New project')
        row.setAttribute('title', lbl)
        row.setAttribute('aria-label', lbl)
      }
    }

    function open() {
      if (busy || !authed()) return
      if (titleInput) titleInput.value = ''
      if (descInput) descInput.value = ''
      if (errEl) errEl.hidden = true
      if (createBtn) { createBtn.disabled = false; createBtn.textContent = pin('cat.quickAdd', 'Create') }
      if (cancelBtn) cancelBtn.disabled = false
      localize()
      dlg.showModal()
      if (titleInput) titleInput.focus()
    }

    function create() {
      if (busy) return
      var title = titleInput ? String(titleInput.value || '').trim() : ''
      if (!title) { fail(t('emptyTitle')); if (titleInput) titleInput.focus(); return }
      if (typeof window.hibanaFetch !== 'function') { fail(t('notWired')); return }
      var id = uuid()
      var payload = { id: id, title: title, status: 'planning' }
      var desc = descInput ? String(descInput.value || '').trim() : ''
      if (desc) payload.description = desc
      busy = true
      if (createBtn) { createBtn.disabled = true; createBtn.textContent = t('busy') }
      if (cancelBtn) cancelBtn.disabled = true
      if (errEl) errEl.hidden = true
      // POST /api/projects — the LIVE Hibana-cloud create through the shim's
      // fetch seam (the bridge's ONE Request transport: Origin + cookie are
      // stamped Go-side). 201 {ok,id} / 200 {ok,duplicate} both mean the
      // project EXISTS on the cloud — navigate the island's own deep link.
      window.hibanaFetch('/api/projects', { method: 'POST', body: JSON.stringify(payload) })
        .then(function (r) {
          if (r.ok) {
            return r.json().catch(function () { return {} }).then(function (b) {
              var pid = (b && b.id) || id
              // The project is on the Hibana cloud — boot its kanban via the
              // island's own deep-link path (recordBoard runs island-side).
              location.assign('/kanban?project=' + encodeURIComponent(pid))
            })
          }
          reset()
          // 401: the bridge already reopened the login card Go-side
          // (NotifyAuthLost); the session line explains the retry.
          if (r.status === 401) { fail(t('session')); return }
          if (r.status === 429) { fail(t('rate')); return }
          if (r.status === 409) { fail(t('conflict')); return }
          fail(t('refused'))
        })
        .catch(function () { reset(); fail(t('unreachable')) })
    }

    if (createBtn) createBtn.addEventListener('click', function (e) { e.preventDefault(); create() })
    if (cancelBtn) cancelBtn.addEventListener('click', function () { if (!busy) dlg.close() })
    // S233: the corner ✕ — the Cancel button's twin through delegation, so the
    // busy guard holds on BOTH paths (an in-flight create is never dropped).
    var xBtn = document.getElementById('db-newproject-x')
    if (xBtn) xBtn.addEventListener('click', function () { if (cancelBtn) cancelBtn.click(); else if (!busy) dlg.close() })
    var form = document.getElementById('db-newproject-form')
    if (form) form.addEventListener('submit', function (e) { e.preventDefault(); create() })
    // Esc cannot drop an in-flight create — the POST's outcome is unknown until
    // it resolves (the honest-transport rule; the dialog re-opens on reset).
    dlg.addEventListener('cancel', function (e) { if (busy) e.preventDefault() })
    dlg.addEventListener('close', reset)

    // The dead /projects.html links — the embedded server serves no projects
    // page; the empty state's "Go to projects" CTA (board-page.js:466) and the
    // fail state's link (:920) both become the create dialog, the desktop's
    // honest affordance (the empty state's own copy says "Create your first
    // project" — now the desktop actually can).
    document.addEventListener('click', function (e) {
      if (!e.target || !e.target.closest) return
      var a = e.target.closest('a[href="/projects.html"]')
      if (!a) return
      e.preventDefault()
      open()
    })

    // The switcher popup's New project row — board-page.js builds the popup
    // lazily at RUNTIME (openSwitch appends it to <body>), so the row joins via
    // MutationObserver the moment the popup is born. Appended as a POPUP
    // SIBLING after the list div: renderSwitchRows rewrites #db-switch-list's
    // innerHTML on every list update, but this row survives every re-render —
    // and the popup stays OPEN under the modal's backdrop, so board-page.js's
    // own switchOpen state is never desynced (closeSwitch stays consistent).
    function injectRow() {
      var pop = document.getElementById('db-switch-pop')
      if (!pop || document.getElementById('db-switch-new')) return
      var row = document.createElement('button')
      row.type = 'button'
      row.id = 'db-switch-new'
      row.className = 'db-switch-row db-switch-new'
      row.innerHTML = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg><span class="db-switch-name" id="db-switch-new-label"></span>'
      row.addEventListener('click', function (e) { e.preventDefault(); open() })
      pop.appendChild(row)
      localize()
    }
    injectRow()
    try {
      new MutationObserver(injectRow).observe(document.body, { childList: true, subtree: true })
    } catch (e) { /* no observer — the row injects on the ready pass only */ }

    // Live language flips (i18n.js owns html[lang]) — relabel the body line +
    // the runtime-injected row.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the open-time language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-newproject.css — generated below into dist/css/. The dialog +
// .modal card + the .modal label grid + the .error line are the island's own
// (components.css / base.css) — this sheet starts INSIDE the card.
// ---------------------------------------------------------------------------
const DESKTOP_NEWPROJECT_CSS = `/* desktop-newproject.css — the new-project round (v0.1.11 — the owner ask:
   "Add ability to define a new project, and get a kanban for it as well. this
   project then will be updated in hibana's cloudflare as a new project.").
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json.
   The dialog + .modal card + the .modal label grid + the .error line are the
   island's own (components.css / base.css) — this sheet starts INSIDE the card. */

/* The switcher popup's New project row — injected at RUNTIME by
   js/desktop-newproject.js (board-page.js builds the popup lazily on first
   open), riding the pin's own .db-switch-row grammar (devboard.css) with the
   + glyph where a project row carries its status badge; accent-as-TEXT —
   the S204 doctrine (the 5.74:1 --accent-ink), never a filled accent. */
.db-switch-new { color: var(--accent-ink); }

/* The desktop serves NO projects page — the switcher list IS it — so the
   popup's dead "All projects →" link (/projects.html, board-page.js:371; a
   web page the embedded asset server does not carry) is hidden and the New
   project row replaces it at the popup's foot. The OTHER /projects.html
   links (the no-projects CTA :466, the fail state :920) are click-intercepted
   into the dialog by the controller instead. */
.db-switch-all { display: none; }

/* The dialog's description textarea — rows=3 renders it; the min-block-size
   belt keeps the box readable if the UA sheet ever disagrees. */
.db-newproject-modal textarea { min-block-size: 5rem; }

/* The actions row — the .db-logout-actions grammar (the pair right-aligned,
   start-aligned under RTL). The Create button is the BARE <button> (the S186
   CTA grammar — the view's one solid primary, the sign-out confirm's shape);
   Cancel the neutral secondary ahead of it. */
.db-newproject-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
[dir='rtl'] .db-newproject-actions { justify-content: flex-start; }
.db-newproject-modal h2 { margin: 0; }
`

// ---------------------------------------------------------------------------
// desktop-refresh.js — generated below into dist/js/ (the v0.1.12
// refresh round). Written without template literals/backticks so it can nest
// in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_REFRESH_JS = `// desktop-refresh.js — the refresh round (v0.1.12 — the owner ask: "I tried
// something, deleted something from hibana, clicked sync on the app, but it
// didn't got deleted. it seems we need a refresh button"). The sync round
// PULLS the boards into the Go mirror, but the island's own DOM keeps the
// boot-time render — a deletion made on hibana.ir stayed on screen even after
// a green sync. This button is the explicit pull-to-screen: one click re-boots
// the island (location.reload — board-page.js pushState'd ?project= so a
// refresh re-enters the SAME board), and the boot fetches ride the bridge's
// always-fresh interactive transport (never the conditional poll), so the
// cloud's truth — the deletion included — paints. The sync modal grew the
// same reflex for its own round (desktop-sync.js v0.1.12: an ok outcome with
// pulled boards reloads on close); this button is the always-there affordance.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-newproject.js, BEFORE every deferred island script.
(function () {
  'use strict'

  // The desktop-owned strings. The pin's dictionaries carry no refresh key
  // (verified @ the pin), so this EN/FA pair is the button's own; i18n.js
  // owns html[lang], and localize() reads it live.
  var STR = {
    en: { btn: 'Refresh board', label: 'Refresh' },
    fa: { btn: 'به‌روزرسانی تخته', label: 'به‌روزرسانی' }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var btn = document.getElementById('db-refresh-button')
    if (!btn) return
    var label = document.getElementById('db-refresh-btn-label')
    var busy = false

    function localize() {
      btn.setAttribute('aria-label', t('btn'))
      btn.setAttribute('title', t('btn'))
      if (label) label.textContent = t('label')
    }

    // One guard: a second click while the reload is pending must not
    // double-schedule — the first reload already owns the document. The
    // data-busy attribute spins the glyph (desktop-refresh.css) for the
    // frame(s) before the unload; a re-boot always follows on a live click.
    btn.addEventListener('click', function () {
      if (busy) return
      busy = true
      btn.setAttribute('data-busy', 'true')
      btn.setAttribute('aria-busy', 'true')
      location.reload()
    })

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the label stays at the boot language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-refresh.css — generated below into dist/css/. The toolbar row's own
// grammar owns the button; this sheet only pins the twin metrics + the spin.
// ---------------------------------------------------------------------------
const DESKTOP_REFRESH_CSS = `/* desktop-refresh.css — the refresh round (v0.1.12 — the owner ask: "I tried
   something, deleted something from hibana, clicked sync on the app, but it
   didn't got deleted. it seems we need a refresh button").
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json. */

/* The toolbar's Refresh button — the pull-to-screen affordance right after
   the Sync CTA (Sprints | Labels | Sync | Refresh | theme | Log out). Ghost
   on purpose (the row's grammar: Sync stays the ONE colored action), the
   refresh glyph + the desktop-owned label at the same twin metrics as
   Sprints/Labels/Sync/Log out (the S220 "same size" grammar — the icon +
   label pill inline-flex so the glyph centers against the text). */
#db-refresh-button {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  white-space: nowrap;
}
#db-refresh-button .icon { flex: none; }

/* The between-clicks frame: the glyph spins while the reload is pending (the
   unload usually beats the first turn — the spin is the belt for a slow one,
   never a fake progress bar). The prefers-reduced-motion respect mirrors the
   sync modal's own spin discipline. */
#db-refresh-button[data-busy] .icon {
  animation: db-refresh-rotate 0.7s linear infinite;
}
@keyframes db-refresh-rotate { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) {
  #db-refresh-button[data-busy] .icon { animation-duration: 1.6s; }
}
`

// ---------------------------------------------------------------------------
// desktop-update.js — generated below into dist/js/ (the v0.1.14 auto-update
// round — the owner ask: "Add an auto update for the app. when the new
// version releases in the github, app syncs with the internet and github,
// and if new version, whether portable or installer released, show a button
// for update. it must update from github and replace without losing data or
// needing user to re login."). The island's half of the round: the HIDDEN
// toolbar pill that the hibana:update-available event reveals (no update =
// no button, the honest default), and the modal whose "Update now" rides the
// Go ApplyUpdate binding (the download verifies against the release's own
// checksums.txt Go-side; the swap waits for the app to quit; the relaunched
// exe boots straight back into the board — the data dir is never on the
// replace path). Written without template literals/backticks so it can nest
// in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_UPDATE_JS = `// desktop-update.js — the auto-update round (v0.1.14 — the owner ask: "Add an
// auto update for the app. when the new version releases in the github, app
// syncs with the internet and github, and if new version, whether portable
// or installer released, show a button for update. it must update from
// github and replace without losing data or needing user to re login.").
// The Go shell checks github.com/assadigit/hibana-desktop/releases/latest at
// boot + every 2h (main.go updateLoop); THIS controller is the island half:
// the toolbar Update pill (HIDDEN until a newer release exists — the
// hibana:update-available event) + the update modal (version line, the
// asset kind + size, the live progress bar on hibana:update-progress, and
// the restarting panel on {ok:true} — the app quits ~1.5s after that resolve,
// so NO reload here: the Go process restarts the whole island instead).
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-refresh.js, BEFORE every deferred island script.
(function () {
  'use strict'

  // The desktop-owned strings. The pin's dictionaries carry no update key
  // (verified @ the pin), so this EN/FA pair is the round's own; i18n.js
  // owns html[lang], and localize() reads it live.
  var STR = {
    en: {
      btn: 'Update Hibana now',
      label: 'Update',
      title: 'A new version is available',
      version: 'Hibana {cur} → {new}',
      kindPortable: 'Portable update — {size} from GitHub',
      kindInstaller: 'Installer update — {size} from GitHub',
      dataNote: 'Your boards and your sign-in stay exactly as they are — Hibana just restarts into the new version.',
      download: 'Downloading — {pct}%',
      verify: 'Verifying the download…',
      restartingTitle: 'Update ready — restarting…',
      restartingBody: 'Hibana {v} is installed. The app restarts in a moment — your boards and your sign-in stay as they are.',
      later: 'Later',
      go: 'Update now',
      errTitle: 'Update failed',
      notWired: 'The desktop bridge is not wired — restart the app.',
      busy: 'An update is already in progress.',
      noUpdate: 'No update is available right now.',
      // v0.1.19 — the manual-fallback note (the owner ask: "auto-open
      // release page when an apply fails"): the Go bridge opened the
      // release's human page in the system browser and flagged the resolve
      // {pageOpened:true}; this line says so, and paints ONLY on that flag.
      pageOpened: 'The release page opened in your browser — you can download and install this version by hand.'
    },
    fa: {
      btn: 'بروزرسانی هیبانا',
      label: 'نسخهٔ جدید',
      title: 'نسخهٔ جدید در دسترس است',
      version: 'هیبانا {cur} → {new}',
      kindPortable: 'بروزرسانی پرتابل — {size} از گیت‌هاب',
      kindInstaller: 'بروزرسانی نصبی — {size} از گیت‌هاب',
      dataNote: 'تخته‌ها و نشست شما دقیقاً همان‌طور می‌مانند — هیبانا فقط به نسخهٔ جدید بازراه‌اندازی می‌شود.',
      download: 'در حال دانلود — {pct}٪',
      verify: 'در حال بررسی دانلود…',
      restartingTitle: 'بروزرسانی آماده است — در حال بازراه‌اندازی…',
      restartingBody: 'هیبانا {v} نصب شد. برنامه یک لحظه دیگر دوباره باز می‌شود — تخته‌ها و نشست شما همان‌طور می‌مانند.',
      later: 'بعداً',
      go: 'بروزرسانی کن',
      errTitle: 'بروزرسانی ناموفق بود',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      busy: 'یک بروزرسانی دیگر در جریان است.',
      noUpdate: 'در حال حاضر بروزرسانی‌ای در دسترس نیست.',
      // v0.1.19 — the manual-fallback note's FA twin.
      pageOpened: 'صفحهٔ انتشار در مرورگر شما باز شد — می‌توانید این نسخه را دستی دانلود و نصب کنید.'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }
  function fmt(key, map) {
    var s = t(key)
    for (var k in map) s = s.split('{' + k + '}').join(String(map[k]))
    return s
  }

  // The bridge resolver — the same defensive chain desktop-sync.js/-theme.js
  // use (all generated + drift-controlled; the duplication is by design).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  // fmtSize paints the release asset size the way the island paints counts —
  // honest MB with one decimal under 10.
  function fmtSize(bytes) {
    var n = Number(bytes)
    if (!(n > 0)) return ''
    var mb = n / (1024 * 1024)
    return (mb >= 10 ? Math.round(mb) : Math.round(mb * 10) / 10) + ' MB'
  }

  ready(function () {
    var btn = document.getElementById('db-update-button')
    var dlg = document.getElementById('db-update-dialog')
    if (!btn || !dlg || typeof dlg.showModal !== 'function') return

    var btnLabel = document.getElementById('db-update-btn-label')
    var versionEl = document.getElementById('db-update-version')
    var kindEl = document.getElementById('db-update-kind')
    var bodyEl = document.getElementById('db-update-body')
    var progress = document.getElementById('db-update-progress')
    var fill = document.getElementById('db-update-fill')
    var note = document.getElementById('db-update-note')
    var panel = document.getElementById('db-update-panel')
    var panelTitle = document.getElementById('db-update-panel-title')
    var panelBody = document.getElementById('db-update-panel-body')
    var errEl = document.getElementById('db-update-error')
    // v0.1.19 — the manual-fallback line under the error (the release page
    // the Go bridge opened in the browser on a failed apply).
    var fallEl = document.getElementById('db-update-fallback')
    var laterBtn = document.getElementById('db-update-later')
    var goBtn = document.getElementById('db-update-go')

    // The Go shell's last check verdict — set by hibana:update-available,
    // consumed by the modal intro. null = no update exists yet (the pill
    // stays hidden; the modal is unreachable — there is nothing to offer).
    var info = null
    var applying = false

    function localize() {
      btn.setAttribute('aria-label', t('btn'))
      btn.setAttribute('title', t('btn'))
      if (btnLabel) btnLabel.textContent = t('label')
      setText('db-update-title', t('title'))
      if (laterBtn) laterBtn.textContent = t('later')
      if (goBtn) goBtn.textContent = t('go')
      if (info) paintIntro()
    }

    function setText(id, text) { var el = document.getElementById(id); if (el) el.textContent = text }

    function paintIntro() {
      if (!info) return
      if (versionEl) versionEl.textContent = fmt('version', { cur: info.current, new: info.latest })
      if (kindEl) {
        var size = fmtSize(info.size)
        kindEl.textContent = info.kind === 'installer'
          ? fmt('kindInstaller', { size: size })
          : fmt('kindPortable', { size: size })
      }
      if (bodyEl) bodyEl.textContent = t('dataNote')
      if (progress) progress.hidden = true
      if (panel) panel.hidden = true
      if (errEl) errEl.hidden = true
      if (fallEl) fallEl.hidden = true // a fresh intro never carries a stale fallback note
      if (laterBtn) laterBtn.hidden = false
      if (goBtn) { goBtn.hidden = false; goBtn.disabled = false }
    }

    function showPill() { btn.hidden = false }

    function openModal() {
      localize() // the FA/RTL flip lands before the intro paints
      paintIntro()
      dlg.showModal()
    }

    // The live bar: stage download paints the fill + the honest percent;
    // verify pins 100% + the verifying note. The fill sizes via the PHYSICAL
    // width (the probe's own lesson: a Chromium fill driven through the
    // logical inline-size never renders — width does); the LOGICAL anchor
    // keeps the RTL mirror correct. An indeterminate server (no
    // Content-Length) sends pct 0 — the note stays honest at 0% while the
    // bytes count Go-side.
    function setStage(stage, pct) {
      if (!progress || !fill || !note) return
      progress.hidden = false
      progress.setAttribute('data-stage', stage)
      if (stage === 'verify') {
        fill.style.width = '100%'
        note.textContent = t('verify')
      } else {
        var p = Math.max(0, Math.min(100, pct))
        fill.style.width = p + '%'
        note.textContent = fmt('download', { pct: p })
      }
    }

    function showError(msg, pageOpened) {
      if (progress) progress.hidden = true
      if (errEl) { errEl.textContent = t('errTitle') + ' — ' + msg; errEl.hidden = false }
      // The fallback note paints ONLY on the resolve's own pageOpened flag —
      // a machine where the open could not happen never hears that it did.
      if (fallEl) {
        if (pageOpened) { fallEl.textContent = t('pageOpened'); fallEl.hidden = false }
        else fallEl.hidden = true
      }
      if (laterBtn) laterBtn.hidden = false
      if (goBtn) { goBtn.hidden = false; goBtn.disabled = false }
    }

    function onDone(out) {
      applying = false
      if (!out || typeof out !== 'object') out = {}
      if (out.ok) {
        // The helper is spawned Go-side; the app quits ~1.5s after this
        // resolve. The panel is the last thing on screen — and NO reload
        // here: the whole island restarts with the new exe, and the data
        // dir (session + mirror) rides through untouched.
        if (progress) progress.hidden = true
        if (errEl) errEl.hidden = true
        if (fallEl) fallEl.hidden = true
        if (laterBtn) laterBtn.hidden = true
        if (goBtn) goBtn.hidden = true
        if (panel) {
          panel.setAttribute('data-kind', 'ok')
          if (panelTitle) panelTitle.textContent = t('restartingTitle')
          if (panelBody) panelBody.textContent = fmt('restartingBody', { v: info ? info.latest : '' })
          panel.hidden = false
        }
        return
      }
      // The honest verdicts: busy / no-update / a real Go error message.
      // A FAILURE carries the Go resolve's own pageOpened flag (v0.1.19 —
      // the bridge opened the release page in the browser; the note says
      // so), while busy and no-update resolve Go-side without the flag and
      // never paint it.
      var msg = out.message || ''
      if (msg === 'busy') msg = t('busy')
      else if (msg.indexOf('no update') === 0) msg = t('noUpdate')
      else if (!msg) msg = t('notWired')
      showError(msg, !!(out && out.pageOpened))
    }

    function onReject() {
      applying = false
      showError(t('notWired'), false)
    }

    function run() {
      if (applying) return
      applying = true
      if (errEl) errEl.hidden = true
      if (fallEl) fallEl.hidden = true // every fresh round starts with a clean slate
      if (laterBtn) laterBtn.hidden = false
      if (goBtn) goBtn.disabled = true
      setStage('download', 0) // visible from the first frame of the round
      var apply = resolveBoundMethod('ApplyUpdate')
      if (!apply) { onReject(); return }
      try {
        Promise.resolve(apply()).then(onDone, onReject)
      } catch (e) { onReject() }
    }

    btn.addEventListener('click', openModal)
    if (goBtn) goBtn.addEventListener('click', run)
    if (laterBtn) laterBtn.addEventListener('click', function () { dlg.close() })
    // S233: the corner ✕ — the Later button's twin (a plain close; the apply,
    // once started, runs Go-side to the swap regardless).
    var xBtn = document.getElementById('db-update-x')
    if (xBtn) xBtn.addEventListener('click', function () { dlg.close() })

    // THE GO SHELL'S RELAYS (main.go SetUpdateEmit → EventsEmit):
    // hibana:update-available reveals the pill (and repaints an open modal's
    // intro with the fresh facts); hibana:update-progress paints the bar —
    // only while the modal is open (a stale tick after Later closes is a
    // no-op; the round finishes Go-side and the staged bytes clean
    // themselves on the next round).
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:update-available', function (payload) {
        if (!payload || typeof payload !== 'object') return
        info = {
          current: String(payload.current || ''),
          latest: String(payload.latest || ''),
          kind: String(payload.kind || 'portable'),
          size: Number(payload.size) || 0,
          notes: String(payload.notes || ''),
          url: String(payload.url || '')
        }
        showPill()
        if (dlg.open) paintIntro()
        // WEB-13 item 10 — THE PROACTIVE POP: the modal opens itself when
        // the Go shell says this version has not been offered yet (the
        // payload's pop flag — the once-per-version memory lives in the Go
        // mirror's meta row, never in island storage: the sync's own gate
        // enforces the law). A Later/✕ close is final for the version; the
        // pill stays for the manual path.
        else if (payload.pop) openModal()
      })
      window.runtime.EventsOn('hibana:update-progress', function (payload) {
        if (!payload || typeof payload !== 'object' || !dlg.open) return
        var stage = String(payload.stage || 'download')
        var pct = Math.max(0, Math.min(100, Number(payload.pct) || 0))
        setStage(stage, pct)
      })
    }

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the boot language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-update.css — generated below into dist/css/. The modal rides the
// island's own dialog + .modal + .db-sync-panel grammars (components.css +
// desktop-sync.css); this sheet owns ONLY the round's own surfaces: the
// toolbar pill's solid-green CTA + the progress bar + the intro line.
// ---------------------------------------------------------------------------
const DESKTOP_UPDATE_CSS = `/* desktop-update.css — the auto-update round (v0.1.14 — the owner ask: "Add
   an auto update for the app. when the new version releases in the github,
   app syncs with the internet and github, and if new version, whether
   portable or installer released, show a button for update. it must update
   from github and replace without losing data or needing user to re login.").
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json. */

/* The toolbar's Update pill — HIDDEN until a newer GitHub release exists
   (the hibana:update-available event removes the hidden attr), then a
   VISIBLE, LABELED, fill-colored pill right after Refresh: the solid --ok
   green (the island's own success grammar — distinct from Sync's teal CTA on
   purpose: an update is the row's "good news" action) at the SAME twin
   metrics as Sprints/Labels/Sync/Refresh (the S220 "same size" grammar).
   Light theme: #1f7a34 with white ink (the token's own AA pair). Dark
   theme: the olive --ok (#9BA77A) is too light for white ink, so the pill
   flips to dark ink over the same olive fill. */
#db-update-button {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.55rem 1rem;
  border: 1px solid transparent; /* the ghost twins carry a 1px hairline — a transparent border keeps every pill box the exact same height */
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  white-space: nowrap;
  background: var(--ok);
  color: #fff;
}
#db-update-button[hidden] { display: none; }
#db-update-button .icon { flex: none; }
#db-update-button:hover,
#db-update-button:focus-visible {
  background: color-mix(in srgb, var(--ok) 86%, #000);
  color: #fff;
}
#db-update-button:active { background: color-mix(in srgb, var(--ok) 76%, #000); }
html[data-theme='claude-dark'] #db-update-button { color: #141413; }
html[data-theme='claude-dark'] #db-update-button:hover,
html[data-theme='claude-dark'] #db-update-button:focus-visible {
  background: color-mix(in srgb, var(--ok) 88%, #fff);
  color: #141413;
}

/* The modal's version line — the one fact the round is about, so it carries
   the body weight, not the muted smalls under it. */
#db-update-version {
  margin: 0.1rem 0 0.15rem;
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  color: var(--fg);
}
.db-update-modal h2 { margin: 0; }

/* The live progress bar — a hairline track with the solid --ok fill, the
   note under it in the muted small. The fill anchors at the inline-start
   edge via the LOGICAL inset (RTL anchors it right automatically) but
   SIZES + TWEENS via the physical width — the probe's first lesson: a
   Chromium fill whose size rode the logical inline-size never left 0
   (the logical transition never renders), so the size is physical on
   purpose. Reduced-motion stills the tween (the bar still fills — the
   STATE stays, the tween goes). */
.db-update-progress {
  display: grid;
  gap: 0.45rem;
  margin: 0.55rem 0 0.35rem;
}
.db-update-bar {
  position: relative;
  block-size: 0.5rem;
  border-radius: 999px;
  background: color-mix(in srgb, var(--fg) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--fg) 12%, transparent);
  overflow: hidden;
}
.db-update-fill {
  position: absolute;
  inset-block: 0;
  inset-inline-start: 0;
  width: 0%;
  border-radius: inherit;
  background: var(--ok);
  transition: width 0.25s ease;
}
.db-update-note {
  font-size: 0.82rem;
  color: var(--muted);
}

@media (prefers-reduced-motion: reduce) {
  .db-update-fill { transition: none; }
}
`


// ---------------------------------------------------------------------------
// desktop-settings.js — generated below into dist/js/ (the v0.1.17 settings
// round — the owner ask: "Plan for a settings page for hibana's desktop"
// with four sections: 1. Sync 2. Update app 3. Login/logout 4. fa/en + dark
// mode/light mode; v0.1.18 grows section 2 with the GitHub-access row — the
// owner ask: "hibana desktop might be a private repo so in setting, add a
// github credentials so it can connect to the private repo"; v0.1.19 adds
// the row's TEST button — the owner ask: "Yes add a test connection"). A
// COMPOSITION controller: three of the four sections delegate to the PROVEN
// toolbar flows (Sync now / Update now / Sign out are programmatic clicks on
// the existing buttons — this sheet closes itself first so the modals never
// stack), the update row adds the manual CheckForUpdates trigger over the
// untouched boot+2h loop AND the credentials row (SetGithubToken /
// GithubTokenState — the token crosses the bridge once, the hint crosses
// back, a save immediately re-checks) AND the test-connection round
// (TestGithubConnection — verify the typed candidate / the stored token /
// the anonymous round WITHOUT writing anything), the theme segmented control
// rides SetTheme (the tray's full 3-state vocabulary), and the language
// segmented control rides the SetLanguage binding — whose 2xx resolve flips
// the chrome LIVE (html[lang]/dir + hibanaI18n.apply(), which re-reads the
// Go-side un-staled __hibanaMe) and schedules the ~700ms reload reflex
// (i18n.js's dynamic-markup law: a live-only flip would leave the BOARD's
// rendered titles in the old language). The PIN_PACKAGE_VERSION constant is
// the ONE interpolation in this template — the sync script knows the sealed
// pin's package version at emit time, so the version line never needs a
// fetch or a binding change.
// Written without template literals/backticks so it nests in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_SETTINGS_JS = `// desktop-settings.js — the settings page controller (v0.1.17 + the
// v0.1.18 GitHub-access row + the v0.1.19 test-connection round — the owner
// asks: "Plan for a settings page for hibana's desktop" with four sections:
// 1. Sync 2. Update app ("check the latest release of github, if there were
// newer version. update.") 3. Login/logout 4. fa/en + dark mode/light mode).
// The settings page is a COMPOSITION: one wide native dialog opened from the
// toolbar's gear, whose sections delegate to the live, proven rounds. This
// controller owns: the gear → showModal wiring, the live facts (AppInfo's
// version line, AuthState's account line, GithubTokenState's hint line), the
// manual Check-for-updates verdict paint, the GitHub-access row (v0.1.18 —
// Save/Remove over SetGithubToken, Enter-to-save, the connect-now re-check;
// v0.1.19 — the Test button over TestGithubConnection: verify the typed
// candidate / the stored token / the anonymous round, nothing written),
// the two segmented controls (Language through the Go SetLanguage binding;
// Theme through the existing SetTheme with the tray's full 3-state
// vocabulary), the delegation clicks (Sync now / Update now / Sign out → the
// toolbar buttons' own flows, this sheet closing FIRST so the modals never
// stack), and the hibana:lang / hibana:theme / hibana:update-available event
// listeners so the tray, the toolbar, and this sheet always agree.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
// Loads blocking, right after desktop-update.js, BEFORE every deferred island
// script.
(function () {
  'use strict'

  // The sealed pin's package version (the sync script interpolates it at emit
  // time — the AppInfo binding carries version + webRef, and the island's own
  // package version rides the web-ref.json the script already knows).
  var PIN_PACKAGE_VERSION = '${PIN_PACKAGE_VERSION}'

  // The desktop-owned strings. The title rides the pin's own nav.settings key
  // and Sign out rides nav.signout (both in the markup via data-i18n); every
  // other label is this round's own EN/FA pair (the desktop-update.js STR
  // pattern — the pin's dictionaries carry no desktop-settings keys beyond
  // nav.settings, verified @ the pin).
  var STR = {
    en: {
      btn: 'Settings',
      syncHeading: 'Sync',
      syncBody: "Boards sync on launch and every {n} minutes. A manual round uploads local changes first, then pulls the cloud's truth.",
      syncNow: 'Sync now',
      // M4 (offline-1to1 Phase 1, D-02) — the cadence row.
      cadenceLabel: 'Auto-sync every',
      cadenceUnit: 'minutes',
      cadenceSaved: 'Saved — boards sync every {n} minute(s).',
      cadenceInvalid: 'Enter a number between 1 and 60.',
      cadenceUnwired: 'The sync cadence is not wired — restart the app.',
      updateHeading: 'Update app',
      versionLine: 'Hibana {version} · island {ref} (v{pin})',
      statusLatest: "You're on the latest version.",
      statusAvailable: 'Hibana {cur} → {new} is available ({size}).',
      checkBtn: 'Check for updates',
      checkBusy: 'Checking…',
      updateNow: 'Update now',
      statusBusy: 'An update is already in progress.',
      statusUnreachable: "Couldn't reach GitHub — check your connection.",
      notWired: 'The desktop bridge is not wired — restart the app.',
      // v0.1.18 — the GitHub-access row (the owner ask: "hibana desktop
      // might be a private repo so in setting, add a github credentials
      // so it can connect to the private repo").
      tokenLabel: 'GitHub access',
      tokenPlaceholder: 'ghp_… (optional)',
      tokenSave: 'Save',
      tokenRemove: 'Remove',
      tokenSaving: 'Verifying…',
      tokenNone: 'No token — anonymous GitHub access (fine for public repos).',
      tokenSaved: 'Token saved ({hint}) — release checks use it.',
      tokenSavedUnverified: 'Saved ({hint}) — GitHub was unreachable to verify; the next check uses it.',
      tokenRejected: 'GitHub rejected the token — nothing was saved.',
      tokenNoAccess: 'The token cannot see this repository — nothing was saved.',
      tokenCleared: 'Token removed — release checks are anonymous again.',
      tokenInvalid: 'That does not look like a GitHub token (ghp_…).',
      tokenSaveFailed: "Couldn't save the token — try again.",
      // v0.1.19 — the TEST-CONNECTION row (the owner ask: "Yes add a test
      // connection"): one cheap GET /repos/<repo> through the Go
      // TestGithubConnection binding — the typed candidate, the stored
      // token, or the honest anonymous round — with NOTHING written. The
      // using field on the resolve picks the line.
      tokenTest: 'Test',
      tokenTesting: 'Testing…',
      testOkTyped: 'GitHub accepted the token — the repository is visible.',
      testOkSaved: 'The saved token works — GitHub sees the repository.',
      testOkAnon: 'GitHub is reachable and the repository is public — no token needed.',
      testInvalidTyped: 'GitHub rejected this token.',
      testInvalidSaved: 'GitHub rejected the saved token — remove it or paste a new one.',
      testNoAccessToken: 'The token cannot see this repository — check its repository access.',
      testNoAccessAnon: "GitHub can't see the repository without credentials — if it's private, save a token with access.",
      testUnreachable: "Couldn't reach GitHub — check your connection and try again.",
      accountHeading: 'Account',
      accountBody: 'Your boards live safe on the Hibana cloud — sign in again any time.',
      appearanceHeading: 'Appearance',
      langLabel: 'Language',
      langEn: 'English',
      langFa: 'فارسی',
      themeLabel: 'Theme',
      themeLight: 'Light',
      themeDark: 'Dark',
      themeSystem: 'System',
      // S237 (Focus Mode) — the Appearance section's focus row.
      focusLabel: 'Focus mode',
      focusOn: 'On',
      focusOff: 'Off',
      focusHint: 'Adds focus and enlarge controls to each board column. Off by default.',
      // S28 — the Hotkeys section (spec §10.1's settings paragraph): both
      // combos editable (press the keys), Test, Reset, the plain conflict
      // message. The combo string itself is language-neutral (Latin, dir=ltr).
      hotkeysHeading: 'Hotkeys',
      hotkeysBody: 'Two global shortcuts — they work while the app runs, including when only the tray icon is visible.',
      hotkeyQuick: 'Quick capture',
      hotkeySticky: 'New sticky note',
      hotkeyTest: 'Test',
      hotkeyReset: 'Reset',
      hotkeyPress: 'Press the keys… (Esc cancels)',
      hotkeySaved: 'Saved — {combo} is live now.',
      hotkeyResetDone: 'Back to the default: {combo}',
      hotkeyConflict: 'The shortcut {combo} is already used by Windows or another app — pick a different one.',
      hotkeyInvalid: 'That shortcut is not valid — use one or more modifiers (Ctrl, Alt, Shift, Win) plus a letter, a digit or F1–F12.',
      hotkeyBadKey: 'That key is not supported — use a letter, a digit, or F1–F12.',
      hotkeyNoMod: 'Add at least one modifier (Ctrl, Alt, Shift or Win) — a single plain key would fire everywhere.',
      hotkeyTested: 'The capture window opened — type, then press Enter to save.',
      hotkeysNotActive: 'Global hotkeys are not active — the app\u2019s local service did not start. A restart usually fixes it.',
      hotkeysReport: 'A shortcut could not be registered:',
      langUnreachable: "Couldn't reach hibana.ir — the language is unchanged.",
      langSession: 'Your session expired — sign in again.',
      langPending: 'Applied on this computer — it will sync to hibana.ir when the connection returns.',
      done: 'Done'
    },
    fa: {
      btn: 'تنظیمات',
      syncHeading: 'همگام‌سازی',
      syncBody: 'تخته‌ها هنگام اجرا و هر {n} دقیقه همگام می‌شوند. یک دور دستی ابتدا تغییرات محلی را بارگذاری می‌کند و سپس حقیقت ابر را می‌گیرد.',
      syncNow: 'همگام‌سازی کن',
      // M4 (offline-1to1 Phase 1, D-02) — the cadence row.
      cadenceLabel: 'همگام‌سازی خودکار هر',
      cadenceUnit: 'دقیقه',
      cadenceSaved: 'ذخیره شد — تخته‌ها هر {n} دقیقه همگام می‌شوند.',
      cadenceInvalid: 'عددی بین ۱ تا ۶۰ وارد کنید.',
      cadenceUnwired: 'بازه همگام‌سازی وصل نیست — برنامه را دوباره باز کنید.',
      updateHeading: 'بروزرسانی برنامه',
      versionLine: 'هیبانا {version} · جزیره {ref} (v{pin})',
      statusLatest: 'شما روی آخرین نسخه هستید.',
      statusAvailable: 'هیبانا {cur} → {new} در دسترس است ({size}).',
      checkBtn: 'بررسی بروزرسانی',
      checkBusy: 'در حال بررسی…',
      updateNow: 'بروزرسانی کن',
      statusBusy: 'یک بروزرسانی دیگر در جریان است.',
      statusUnreachable: 'اتصال به گیت‌هاب برقرار نشد — اینترنت خود را بررسی کنید.',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      // v0.1.18 — the GitHub-access row's FA twins.
      tokenLabel: 'دسترسی گیت‌هاب',
      tokenPlaceholder: 'ghp_… (اختیاری)',
      tokenSave: 'ذخیره',
      tokenRemove: 'حذف',
      tokenSaving: 'در حال بررسی…',
      tokenNone: 'توکنی ذخیره نشده — دسترسی ناشناس به گیت‌هاب (برای مخازن عمومی کافی است).',
      tokenSaved: 'توکن ذخیره شد ({hint}) — بررسی بروزرسانی از آن استفاده می‌کند.',
      tokenSavedUnverified: 'ذخیره شد ({hint}) — گیت‌هاب برای تأیید در دسترس نبود؛ بررسی بعدی از آن استفاده می‌کند.',
      tokenRejected: 'گیت‌هاب این توکن را نپذیرفت — چیزی ذخیره نشد.',
      tokenNoAccess: 'این توکن به این مخزن دسترسی ندارد — چیزی ذخیره نشد.',
      tokenCleared: 'توکن حذف شد — بررسی بروزرسانی دوباره ناشناس است.',
      tokenInvalid: 'این شبیه توکن گیت‌هاب نیست (ghp_…).',
      tokenSaveFailed: 'ذخیره توکن ممکن نشد — دوباره تلاش کنید.',
      // v0.1.19 — the TEST-CONNECTION row's FA twins.
      tokenTest: 'تست',
      tokenTesting: 'در حال تست…',
      testOkTyped: 'گیت‌هاب این توکن را پذیرفت — مخزن قابل مشاهده است.',
      testOkSaved: 'توکن ذخیره‌شده کار می‌کند — گیت‌هاب مخزن را می‌بیند.',
      testOkAnon: 'گیت‌هاب در دسترس است و مخزن عمومی است — نیازی به توکن نیست.',
      testInvalidTyped: 'گیت‌هاب این توکن را نپذیرفت.',
      testInvalidSaved: 'گیت‌هاب توکن ذخیره‌شده را نپذیرفت — حذفش کنید یا توکن جدیدی جای آن بگذارید.',
      testNoAccessToken: 'این توکن به این مخزن دسترسی ندارد — دسترسی مخزن آن را بررسی کنید.',
      testNoAccessAnon: 'گیت‌هاب بدون اعتبارنامه مخزن را نمی‌بیند — اگر خصوصی است، توکنی با دسترسی ذخیره کنید.',
      testUnreachable: 'اتصال به گیت‌هاب برقرار نشد — اینترنت خود را بررسی کنید و دوباره تلاش کنید.',
      accountHeading: 'حساب',
      accountBody: 'تخته‌های شما در ابر هیبانا امن هستند — هر وقت خواستید دوباره وارد شوید.',
      appearanceHeading: 'ظاهر',
      langLabel: 'زبان',
      langEn: 'English',
      langFa: 'فارسی',
      themeLabel: 'پوسته',
      themeLight: 'روشن',
      themeDark: 'تیره',
      themeSystem: 'سیستم',
      // S237 (حالت تمرکز) — ردیف تمرکش بخش ظاهر.
      focusLabel: 'حالت تمرکز',
      focusOn: 'روشن',
      focusOff: 'خاموش',
      focusHint: 'کنترل‌های تمرکز و بزرگ‌نمایی به هر ستون برد اضافه می‌کند. پیش‌فرض خاموش است.',
      // S28 — ردیف کلیدهای میانبر (نیمهٔ فارسی بخش Hotkeys).
      hotkeysHeading: 'کلیدهای میانبر',
      hotkeysBody: 'دو میانبر سراسری — تا زمانی که برنامه اجراست کار می‌کنند، حتی وقتی فقط نماد سینی دیده می‌شود.',
      hotkeyQuick: 'ثبت سریع',
      hotkeySticky: 'یادداشت چسبان جدید',
      hotkeyTest: 'تست',
      hotkeyReset: 'بازنشانی',
      hotkeyPress: 'کلیدها را فشار دهید… (Esc لغو می‌کند)',
      hotkeySaved: 'ذخیره شد — {combo} فعال است.',
      hotkeyResetDone: 'به پیش‌فرض برگشت: {combo}',
      hotkeyConflict: 'میانبر {combo} از قبل در ویندوز یا برنامه دیگری استفاده می‌شود — یکی دیگر انتخاب کنید.',
      hotkeyInvalid: 'این میانبر معتبر نیست — یک یا چند کلید تغییردهنده (Ctrl، Alt، Shift، Win) به‌همراه یک حرف، رقم یا F1–F12 به کار ببرید.',
      hotkeyBadKey: 'این کلید پشتیبانی نمی‌شود — حرف، رقم یا F1–F12 را به کار ببرید.',
      hotkeyNoMod: 'حداقل یک کلید تغییردهنده (Ctrl، Alt، Shift یا Win) اضافه کنید — یک کلید تنها همه‌جا فعال می‌شد.',
      hotkeyTested: 'پنجرهٔ ثبت باز شد — بنویسید و برای ذخیره Enter را بزنید.',
      hotkeysNotActive: 'کلیدهای میانبر سراسری فعال نیستند — سرویس محلی برنامه راه‌اندازی نشد. معمولاً اجرای دوباره برنامه درستش می‌کند.',
      hotkeysReport: 'یک میانبر ثبت نشد:',
      langUnreachable: 'اتصال به hibana.ir برقرار نشد — زبان تغییر نکرد.',
      langSession: 'نشست شما منقضی شده — دوباره وارد شوید.',
      langPending: 'این تغییر روی همین رایانه اعمال شد — با بازگشت اتصال، در hibana.ir همگام می‌شود.',
      done: 'انجام شد'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }
  function fmt(key, map) {
    var s = t(key)
    for (var k in map) s = s.split('{' + k + '}').join(String(map[k]))
    return s
  }

  // The bridge resolver — the same defensive chain desktop-update.js /
  // desktop-sync.js / desktop-theme.js use (all generated + drift-controlled;
  // the duplication is by design).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  // fmtSize — the update modal's own honest MB round (under 10: one decimal).
  function fmtSize(bytes) {
    var n = Number(bytes)
    if (!(n > 0)) return ''
    var mb = n / (1024 * 1024)
    return (mb >= 10 ? Math.round(mb) : Math.round(mb * 10) / 10) + ' MB'
  }

  ready(function () {
    var gear = document.getElementById('db-settings-button')
    var dlg = document.getElementById('db-settings-dialog')
    if (!gear || !dlg || typeof dlg.showModal !== 'function') return

    var els = {
      version: document.getElementById('db-settings-version'),
      updateStatus: document.getElementById('db-settings-update-status'),
      updateError: document.getElementById('db-settings-update-error'),
      updateNow: document.getElementById('db-settings-update-now'),
      check: document.getElementById('db-settings-check'),
      tokenInput: document.getElementById('db-settings-token-input'),
      tokenTest: document.getElementById('db-settings-token-test'),
      tokenSave: document.getElementById('db-settings-token-save'),
      tokenRemove: document.getElementById('db-settings-token-clear'),
      tokenStatus: document.getElementById('db-settings-token-status'),
      tokenError: document.getElementById('db-settings-token-error'),
      account: document.getElementById('db-settings-account'),
      // S267 M3 — the invite block (the web-parity rows in the Account section).
      inviteEmail: document.getElementById('db-settings-invite-email'),
      inviteSend: document.getElementById('db-settings-invite-send'),
      inviteGenerate: document.getElementById('db-settings-invite-generate'),
      inviteCodeRow: document.getElementById('db-settings-invite-code-row'),
      inviteCode: document.getElementById('db-settings-invite-code'),
      inviteCopy: document.getElementById('db-settings-invite-copy'),
      inviteStatus: document.getElementById('db-settings-invite-status'),
      inviteError: document.getElementById('db-settings-invite-error'),
      langError: document.getElementById('db-settings-lang-error'),
      langPending: document.getElementById('db-settings-lang-pending'),
      langEn: document.getElementById('db-settings-lang-en'),
      langFa: document.getElementById('db-settings-lang-fa'),
      themeLight: document.getElementById('db-settings-theme-light'),
      themeDark: document.getElementById('db-settings-theme-claude-dark'),
      themeSystem: document.getElementById('db-settings-theme-system'),
      focusOn: document.getElementById('db-settings-focus-on'),
      focusOff: document.getElementById('db-settings-focus-off'),
      // WEB-14 — the typing-sound twin row (the Appearance section, under
      // Focus mode — the web settings page's own placement).
      typingOff: document.getElementById('db-settings-typing-off'),
      typingNotes: document.getElementById('db-settings-typing-notes'),
      typingEverywhere: document.getElementById('db-settings-typing-everywhere'),
      typingTest: document.getElementById('db-settings-typing-test'),
      // S28 — the Hotkeys section's elements (one row per combo; the chips
      // carry the action on data-hotkey-action).
      hotOffline: document.getElementById('db-settings-hotkeys-offline'),
      hotStatus: document.getElementById('db-settings-hotkeys-status'),
      hotError: document.getElementById('db-settings-hotkeys-error'),
      hotCombos: document.querySelectorAll('.db-settings-hotkey-combo'),
      hotTestQuick: document.getElementById('db-settings-hotkey-test-quick_capture'),
      hotTestSticky: document.getElementById('db-settings-hotkey-test-sticky_note'),
      hotResetQuick: document.getElementById('db-settings-hotkey-reset-quick_capture'),
      hotResetSticky: document.getElementById('db-settings-hotkey-reset-sticky_note')
    }

    // The Go shell's last check verdict (display state — the Update-now
    // delegation re-earns everything in the proven modal). null = no check
    // has landed this boot: the status line claims NOTHING (an unchecked app
    // is not "latest" — the auto-update honesty rule).
    var updateVerdict = null
    var checking = false
    var langFlipping = false

    // v0.1.18 — the GitHub-access row's own state: null = the GithubTokenState
    // round has not landed (the same claim-nothing honesty); {set, hint}
    // after it does. The token VALUE never lives here — it crosses the
    // bridge inside the Save click and dies with it.
    var tokenState = null
    var tokenBusy = false

    function setText(id, text) { var el = document.getElementById(id); if (el) el.textContent = text }

    // ---- localization (every label this controller owns; the title, the
    //      gear's aria/title, and Sign out ride the pin's own keys) ----
    function localize() {
      gear.setAttribute('aria-label', t('btn'))
      gear.setAttribute('title', t('btn'))
      setText('db-settings-sync-heading', t('syncHeading'))
      paintSyncBody()
      setText('db-settings-sync-now-label', t('syncNow'))
      // M4/D-02 — the cadence row's labels (the input's VALUE is the live
      // persisted number, never a translated string; paintCadence seeds it).
      setText('db-settings-cadence-label', t('cadenceLabel'))
      setText('db-settings-cadence-unit', t('cadenceUnit'))
      hideCadenceError()
      setText('db-settings-update-heading', t('updateHeading'))
      setText('db-settings-check-label', t('checkBtn'))
      setText('db-settings-update-now-label', t('updateNow'))
      setText('db-settings-token-label', t('tokenLabel'))
      setText('db-settings-token-save-label', t('tokenSave'))
      setText('db-settings-token-test-label', t('tokenTest'))
      setText('db-settings-token-clear-label', t('tokenRemove'))
      if (els.tokenInput) {
        els.tokenInput.setAttribute('placeholder', t('tokenPlaceholder'))
        els.tokenInput.setAttribute('aria-label', t('tokenLabel'))
      }
      setText('db-settings-account-heading', t('accountHeading'))
      setText('db-settings-account-body', t('accountBody'))
      setText('db-settings-appearance-heading', t('appearanceHeading'))
      setText('db-settings-lang-label', t('langLabel'))
      setText('db-settings-theme-label', t('themeLabel'))
      if (els.langEn) els.langEn.textContent = t('langEn')
      if (els.langFa) els.langFa.textContent = t('langFa')
      if (els.themeLight) els.themeLight.textContent = t('themeLight')
      if (els.themeDark) els.themeDark.textContent = t('themeDark')
      if (els.themeSystem) els.themeSystem.textContent = t('themeSystem')
      setText('db-settings-focus-label', t('focusLabel'))
      setText('db-settings-focus-hint', t('focusHint'))
      if (els.focusOn) els.focusOn.textContent = t('focusOn')
      if (els.focusOff) els.focusOff.textContent = t('focusOff')
      // S28 — the Hotkeys section's labels (the combo chips paint from the
      // live state, never from the dictionary — the string is the canonical
      // form, language-neutral).
      setText('db-settings-hotkeys-heading', t('hotkeysHeading'))
      setText('db-settings-hotkeys-body', t('hotkeysBody'))
      setText('db-settings-hotkey-label-quick_capture', t('hotkeyQuick'))
      setText('db-settings-hotkey-label-sticky_note', t('hotkeySticky'))
      setText('db-settings-hotkey-test-label-quick_capture', t('hotkeyTest'))
      setText('db-settings-hotkey-test-label-sticky_note', t('hotkeyTest'))
      setText('db-settings-hotkey-reset-label-quick_capture', t('hotkeyReset'))
      setText('db-settings-hotkey-reset-label-sticky_note', t('hotkeyReset'))
      setText('db-settings-done-label', t('done'))
      if (versionInfo) paintVersion()
      if (accountInfo) paintAccount()
    }

    // ---- the live facts (resolved at OPEN time — the v0.1.1 parse-time
    //      snapshot lesson) ----
    var versionInfo = null
    var accountInfo = null

    function paintVersion() {
      if (!versionInfo || !els.version) return
      els.version.textContent = fmt('versionLine', {
        version: String(versionInfo.version || ''),
        ref: String(versionInfo.webRef || ''),
        pin: PIN_PACKAGE_VERSION
      })
    }

    function paintAccount() {
      if (!els.account || !accountInfo) return
      var name = String(accountInfo.username || '')
      var email = String(accountInfo.email || '')
      els.account.textContent = name && name !== email ? name + ' · ' + email : email
    }

    function resolveLive() {
      var appInfo = resolveBoundMethod('AppInfo')
      if (appInfo) {
        try {
          Promise.resolve(appInfo()).then(function (info) {
            versionInfo = info && typeof info === 'object' ? info : null
            paintVersion()
          }, function () {})
        } catch (e) {}
      }
      var authState = resolveBoundMethod('AuthState')
      if (authState) {
        try {
          Promise.resolve(authState()).then(function (st) {
            accountInfo = st && st.authenticated && st.user ? st.user : null
            paintAccount()
          }, function () {})
        } catch (e) {}
      }
      // v0.1.18 — the GitHub-access row's display state ({set, hint}); the
      // verdict's own copy rides the Save resolve.
      resolveTokenState()
      // S28 — the Hotkeys section's display state (the live combos + the
      // never-silent registration report); the edit rounds repaint after
      // their own resolves.
      resolveHotkeysState()
      // M4/D-02 — the cadence row's display state (the persisted minutes).
      resolveCadence()
    }

    // ---- SECTION 1's CADENCE ROW (M4/D-02 — the auto-sync interval): the
    //      persisted minutes seed the input, the live value paints the body
    //      copy, and a change validates 1-60 locally then saves through the
    //      Go SetSyncCadence binding (which re-validates the range, persists
    //      the sync.pull_every_minutes meta row, and WAKES the sync loop —
    //      the new cadence is live without a restart). The verdict lines
    //      ride the row's own status + error paragraphs (the token row's
    //      shape). ----
    var cadenceMinutes = 0 // 0 = not read yet; paintSyncBody falls back to the 5 default
    function paintSyncBody() {
      setText('db-settings-sync-body', fmt('syncBody', { n: cadenceMinutes || 5 }))
    }
    function paintCadence() {
      var el = document.getElementById('db-settings-cadence-input')
      if (el && cadenceMinutes >= 1 && cadenceMinutes <= 60) el.value = String(cadenceMinutes)
      paintSyncBody()
    }
    function showCadenceError(msg) {
      var el = document.getElementById('db-settings-cadence-error')
      if (el) { el.textContent = msg || ''; el.hidden = !msg }
    }
    function hideCadenceError() { showCadenceError('') }
    function resolveCadence() {
      var m = resolveBoundMethod('SyncCadence')
      if (!m) return
      Promise.resolve(m()).then(function (res) {
        if (!res || typeof res !== 'object') return
        if (typeof res.minutes === 'number' && res.minutes >= 1 && res.minutes <= 60) {
          cadenceMinutes = res.minutes
          paintCadence()
        }
        if (res.message) showCadenceError(t('cadenceUnwired')) // the read's honest not-wired note
      }, function () { /* the row stays at the default paint */ })
    }
    var cadenceInput = document.getElementById('db-settings-cadence-input')
    if (cadenceInput) {
      cadenceInput.addEventListener('change', function () {
        var v = parseInt(cadenceInput.value, 10)
        if (!Number.isFinite(v) || v < 1 || v > 60) {
          showCadenceError(t('cadenceInvalid'))
          paintCadence() // the refused value never sticks — the persisted number repaints
          return
        }
        hideCadenceError()
        var set = resolveBoundMethod('SetSyncCadence')
        if (!set) { showCadenceError(t('cadenceUnwired')); return }
        Promise.resolve(set(v)).then(function (res) {
          if (res && typeof res === 'object' && res.ok) {
            cadenceMinutes = v
            paintSyncBody()
            var st = document.getElementById('db-settings-cadence-status')
            if (st) st.textContent = fmt('cadenceSaved', { n: v })
          } else {
            showCadenceError((res && res.message) || t('cadenceInvalid'))
            paintCadence() // the refused write never sticks either
          }
        }, function () { showCadenceError(t('cadenceUnwired')) })
      })
    }

    // ---- SECTION 2's status line + the Update-now reveal ----
    function paintUpdateStatus() {
      if (els.updateStatus) {
        if (updateVerdict && updateVerdict.available) {
          els.updateStatus.textContent = fmt('statusAvailable', {
            cur: String(updateVerdict.current || ''),
            new: String(updateVerdict.latest || ''),
            size: fmtSize(updateVerdict.size)
          })
        } else if (updateVerdict) {
          els.updateStatus.textContent = t('statusLatest')
        } else {
          els.updateStatus.textContent = ''
        }
      }
      if (els.updateNow) els.updateNow.hidden = !(updateVerdict && updateVerdict.available)
    }

    function showUpdateError(msg) {
      if (els.updateError) { els.updateError.textContent = msg; els.updateError.hidden = false }
    }
    function hideUpdateError() { if (els.updateError) els.updateError.hidden = true }
    function showLangError(msg) {
      if (els.langError) { els.langError.textContent = msg; els.langError.hidden = false }
    }
    function hideLangError() { if (els.langError) els.langError.hidden = true }

    // M5 (G4/D-04) — the standing "will sync" note: an offline flip applied
    // locally and the server write is still owed. paintLangPendingState asks
    // the Go side (LanguagePending — the ui.language_pending meta row's own
    // truth) so the note is a FACT, never an inference from the live attrs.
    function showLangPending(msg) {
      if (!els.langPending) return
      els.langPending.textContent = msg || t('langPending')
      els.langPending.hidden = false
    }
    function hideLangPending() { if (els.langPending) els.langPending.hidden = true }
    function paintLangPendingState() {
      var pending = resolveBoundMethod('LanguagePending')
      if (!pending) { hideLangPending(); return }
      try {
        Promise.resolve(pending()).then(function (p) {
          if (p && p.pending && (p.lang === 'en' || p.lang === 'fa')) showLangPending()
          else hideLangPending()
        }, function () { hideLangPending() })
      } catch (e) { hideLangPending() }
    }

    // ---- THE DELEGATION (the plan §1.3): this sheet closes FIRST, then the
    //      proven toolbar button's own click handler opens its modal — the
    //      modals never stack, zero new flows. ----
    function delegate(id) {
      if (dlg.open) dlg.close()
      var el = document.getElementById(id)
      if (el) el.click()
    }

    var syncNowBtn = document.getElementById('db-settings-sync-now')
    if (syncNowBtn) syncNowBtn.addEventListener('click', function () { delegate('db-sync-button') })
    if (els.updateNow) els.updateNow.addEventListener('click', function () { delegate('db-update-button') })
    var signoutBtn = document.getElementById('db-settings-signout')
    if (signoutBtn) signoutBtn.addEventListener('click', function () { delegate('db-logout-button') })
    var doneBtn = document.getElementById('db-settings-done')
    if (doneBtn) doneBtn.addEventListener('click', function () { dlg.close() })
    // S233: the corner ✕ — the Done button's twin (a plain close; the sheet's
    // sections own no unsaved state — every control saves on its own click).
    var xBtn = document.getElementById('db-settings-x')
    if (xBtn) xBtn.addEventListener('click', function () { dlg.close() })

    // ---- SECTION 2's manual check (the auto-update loop keeps its boot+2h
    //      cadence untouched; this row is the manual trigger + the idle-time
    //      surface the owner asked for). The honest verdicts: available /
    //      latest / busy / unreachable — never a claim that was not earned. ----
    function onCheckDone(res) {
      checking = false
      if (els.check) els.check.disabled = false
      if (!res || typeof res !== 'object') res = {}
      updateVerdict = res
      hideUpdateError()
      paintUpdateStatus()
    }

    function onCheckFail(err) {
      checking = false
      if (els.check) els.check.disabled = false
      updateVerdict = null
      if (els.updateStatus) els.updateStatus.textContent = ''
      var msg = (err && (err.message || String(err))) || ''
      // The busy guard rejects with "already running" — the honest busy line,
      // never the can't-reach line (a check DID happen; it was refused).
      if (/already running|already in progress/i.test(msg)) showUpdateError(t('statusBusy'))
      else showUpdateError(t('statusUnreachable'))
    }

    if (els.check) els.check.addEventListener('click', function () {
      if (checking) return
      var check = resolveBoundMethod('CheckForUpdates')
      hideUpdateError()
      if (!check) { showUpdateError(t('notWired')); return }
      checking = true
      els.check.disabled = true
      if (els.updateStatus) els.updateStatus.textContent = t('checkBusy')
      try {
        Promise.resolve(check()).then(onCheckDone, onCheckFail)
      } catch (e) { onCheckFail(e) }
    })

    // ---- SECTION 2's GitHub-access row (v0.1.18 — the owner ask: "hibana
    //      desktop might be a private repo so in setting, add a github
    //      credentials so it can connect to the private repo"). The row is
    //      a PASSWORD input + Save/Remove over the Go SetGithubToken /
    //      GithubTokenState bindings: the token crosses the bridge ONCE
    //      (the login password's discipline — never stored JS-side, never
    //      in localStorage, the field cleared on every resolve); only the
    //      ghp_…ABCD hint ever crosses back. A SAVED token immediately
    //      re-checks (the row's whole point — connect now), riding the
    //      manual-check flow above through its own click handler. ----
    function showTokenError(msg) {
      if (els.tokenError) { els.tokenError.textContent = msg; els.tokenError.hidden = false }
    }
    function hideTokenError() { if (els.tokenError) els.tokenError.hidden = true }

    function paintToken() {
      if (els.tokenStatus) {
        if (tokenState == null) els.tokenStatus.textContent = ''
        else if (tokenState.set) els.tokenStatus.textContent = fmt('tokenSaved', { hint: String(tokenState.hint || '') })
        else els.tokenStatus.textContent = t('tokenNone')
      }
      if (els.tokenRemove) els.tokenRemove.hidden = !(tokenState && tokenState.set)
    }

    function resolveTokenState(after) {
      var state = resolveBoundMethod('GithubTokenState')
      if (!state) { if (after) after(); return }
      try {
        Promise.resolve(state()).then(function (s) {
          tokenState = s && typeof s === 'object' && s.set
            ? { set: true, hint: String(s.hint || '') }
            : { set: false, hint: '' }
          paintToken()
          if (after) after()
        }, function () { if (after) after() })
      } catch (e) { if (after) after() }
    }

    function setTokenBusy(on) {
      tokenBusy = on
      if (els.tokenTest) els.tokenTest.disabled = on
      if (els.tokenSave) els.tokenSave.disabled = on
      if (els.tokenRemove) els.tokenRemove.disabled = on
    }

    function onTokenSaveDone(res) {
      setTokenBusy(false)
      hideTokenError()
      if (!res || typeof res !== 'object') res = {}
      if (res.cleared) {
        if (els.tokenInput) els.tokenInput.value = ''
        tokenState = { set: false, hint: '' }
        paintToken()
        if (els.tokenStatus) els.tokenStatus.textContent = t('tokenCleared')
        return
      }
      if (res.ok && res.saved) {
        // The field never keeps the secret — the value lives Go-side only.
        if (els.tokenInput) els.tokenInput.value = ''
        var unverified = !res.verified
        resolveTokenState(function () {
          if (unverified && tokenState && tokenState.set && els.tokenStatus) {
            els.tokenStatus.textContent = fmt('tokenSavedUnverified', { hint: String(tokenState.hint || '') })
          } else {
            paintToken()
          }
        })
        // THE CONNECT-NOW REFLEX — the row's whole point: a saved token is
        // used by the very next check, so fire one immediately through the
        // manual-check flow's own handler (busy/disable/verdict paint all
        // reused; a check already in flight is simply left alone).
        if (els.check && !checking) { try { els.check.click() } catch (e) {} }
        return
      }
      var code = String(res.code || '')
      // The verdict's failure paths RESTORE the status line to the stored
      // state's truth (the probe caught the stuck "Verifying…" — a refused
      // save must never leave the busy line on screen).
      paintToken()
      if (code === 'invalid') showTokenError(t('tokenRejected'))
      else if (code === 'no_access') showTokenError(t('tokenNoAccess'))
      else if (code === 'not_wired') showTokenError(t('notWired'))
      else showTokenError(t('tokenSaveFailed'))
    }

    // The ONLY rejected promise this binding returns is the malformed-shape
    // refusal (errBadGithubToken) — the catch paints the shape line. The
    // status line restores the stored truth (nothing was saved).
    function onTokenSaveFail() {
      setTokenBusy(false)
      hideTokenError()
      paintToken()
      showTokenError(t('tokenInvalid'))
    }

    if (els.tokenSave) els.tokenSave.addEventListener('click', function () {
      if (tokenBusy) return
      var value = els.tokenInput ? String(els.tokenInput.value || '') : ''
      hideTokenError()
      if (!value) return // nothing to save — Remove is the clear path
      var save = resolveBoundMethod('SetGithubToken')
      if (!save) { showTokenError(t('notWired')); return }
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenSaving')
      try {
        Promise.resolve(save(value)).then(onTokenSaveDone, onTokenSaveFail)
      } catch (e) { onTokenSaveFail() }
    })

    if (els.tokenRemove) els.tokenRemove.addEventListener('click', function () {
      if (tokenBusy) return
      var save = resolveBoundMethod('SetGithubToken')
      if (!save) { showTokenError(t('notWired')); return }
      hideTokenError()
      if (els.tokenInput) els.tokenInput.value = ''
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenSaving')
      try {
        Promise.resolve(save('')).then(onTokenSaveDone, onTokenSaveFail) // "" = the Go clear contract
      } catch (e) { onTokenSaveFail() }
    })

    // ---- THE TEST-CONNECTION ROUND (v0.1.19 — the owner ask: "Yes add a
    //      test connection"). One cheap GET /repos/<repo> through the Go
    //      TestGithubConnection binding: the FIELD's value when one is
    //      typed (verify-before-save — nothing is written), else the
    //      STORED token, else the honest anonymous round — the exact
    //      credential mix the next release check would ride. The field is
    //      NEVER cleared by a test (only Save clears it — the value stays
    //      for the Save click the verdict invites); no connect-now re-check
    //      either (a test changes no state). The resolve's using field
    //      picks the line: typed / saved / anonymous. ----
    function onTestDone(res) {
      setTokenBusy(false)
      hideTokenError()
      if (!res || typeof res !== 'object') res = {}
      var using = String(res.using || (tokenState && tokenState.set ? 'saved' : 'anonymous'))
      if (res.ok) {
        if (els.tokenStatus) {
          els.tokenStatus.textContent = using === 'typed' ? t('testOkTyped')
            : using === 'saved' ? t('testOkSaved')
            : t('testOkAnon')
        }
        return
      }
      // The failure verdicts: the stored truth restores on the status line
      // (a test never changed it) and the error line carries the verdict.
      paintToken()
      var code = String(res.code || '')
      if (code === 'invalid') showTokenError(using === 'saved' ? t('testInvalidSaved') : t('testInvalidTyped'))
      else if (code === 'no_access') showTokenError(using === 'anonymous' ? t('testNoAccessAnon') : t('testNoAccessToken'))
      else if (code === 'not_wired') showTokenError(t('notWired'))
      else showTokenError(t('testUnreachable'))
    }

    // The only rejected promise is the malformed-shape refusal — the catch
    // paints the shape line (the SetGithubToken discipline).
    function onTestFail() {
      setTokenBusy(false)
      hideTokenError()
      paintToken()
      showTokenError(t('tokenInvalid'))
    }

    if (els.tokenTest) els.tokenTest.addEventListener('click', function () {
      if (tokenBusy) return
      var test = resolveBoundMethod('TestGithubConnection')
      if (!test) { showTokenError(t('notWired')); return }
      hideTokenError()
      var value = els.tokenInput ? String(els.tokenInput.value || '') : ''
      setTokenBusy(true)
      if (els.tokenStatus) els.tokenStatus.textContent = t('tokenTesting')
      try {
        Promise.resolve(test(value)).then(onTestDone, onTestFail)
      } catch (e) { onTestFail() }
    })

    // Enter in the field SAVES — a method="dialog" form would otherwise
    // swallow the keypress as a submit (closing the sheet mid-save).
    if (els.tokenInput) els.tokenInput.addEventListener('keydown', function (ev) {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        if (els.tokenSave && !tokenBusy) els.tokenSave.click()
      }
    })

    // ---- SECTION 3's INVITE BLOCK (S267 M3 — the web parity): the email
    //      sender + the code generator, both through hibanaFetch over the
    //      existing bridge (any /api/ path passes — NO Go change). Every
    //      label/status string rides the PIN'S OWN dictionaries (the keys
    //      shipped with the web dicts); only the API's own honest error
    //      text (body.detail/body.error) is painted raw. The clipboard
    //      uses the WebView2 navigator.clipboard; the toast is the shim's
    //      web toast (the app.js contract). ----
    var inviteBusy = false
    // Dictionary string with the EN fallback (the sheet's own STR pattern
    // does not apply — these keys exist in the pin's dicts; the fallback
    // covers a dictionary-load failure only).
    function dstr(key, fallback) {
      var v = window.hibanaI18n && typeof window.hibanaI18n.t === 'function' ? window.hibanaI18n.t(key) : ''
      return v || fallback
    }
    function inviteSetStatus(msg) {
      if (els.inviteStatus) { els.inviteStatus.textContent = msg || ''; els.inviteStatus.hidden = !msg }
      if (msg && els.inviteError) els.inviteError.hidden = true
    }
    function inviteShowError(msg) {
      if (els.inviteError) { els.inviteError.textContent = msg || ''; els.inviteError.hidden = !msg }
      if (msg && els.inviteStatus) els.inviteStatus.hidden = true
    }
    function invitePaintCode(code) {
      if (els.inviteCodeRow && els.inviteCode) {
        els.inviteCode.textContent = code
        els.inviteCodeRow.hidden = false
      }
    }
    if (els.inviteEmail) els.inviteEmail.addEventListener('keydown', function (ev) {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        if (els.inviteSend && !inviteBusy) els.inviteSend.click()
      }
    })
    if (els.inviteSend) els.inviteSend.addEventListener('click', function () {
      var email = (els.inviteEmail && els.inviteEmail.value || '').trim()
      if (!email) {
        inviteShowError(dstr('settings.inviteEmailRequired', 'Enter an email first'))
        return
      }
      if (inviteBusy) return
      inviteBusy = true
      inviteSetStatus('…')
      window.hibanaFetch('/api/auth/invites/email', {
        method: 'POST',
        body: JSON.stringify({ email: email })
      }).then(function (r) {
        return r.json().then(function (b) { return { ok: r.ok, status: r.status, b: b } })
      }).then(function (out) {
        inviteBusy = false
        if (out.ok && out.b && out.b.ok) {
          if (els.inviteEmail) els.inviteEmail.value = ''
          inviteSetStatus(dstr('settings.inviteSent', 'Invitation sent to') + ' ' + email)
        } else {
          var b = out.b || {}
          inviteShowError(String(b.detail || b.error || dstr('settings.inviteFailed', 'Invite failed')))
        }
      }).catch(function () {
        inviteBusy = false
        inviteShowError(dstr('settings.inviteFailed', 'Invite failed'))
      })
    })
    if (els.inviteGenerate) els.inviteGenerate.addEventListener('click', function () {
      if (inviteBusy) return
      inviteBusy = true
      window.hibanaFetch('/api/auth/invites', { method: 'POST' }).then(function (r) {
        return r.json().then(function (b) { return { ok: r.ok, b: b } })
      }).then(function (out) {
        inviteBusy = false
        if (out.ok && out.b && out.b.code) {
          invitePaintCode(out.b.code)
          inviteSetStatus(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + out.b.code)
          if (window.hibana && typeof window.hibana.toast === 'function') {
            window.hibana.toast(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + out.b.code)
          }
        } else {
          var b = out.b || {}
          inviteShowError(String(b.detail || b.error || dstr('settings.inviteFailed', 'Invite creation failed')))
        }
      }).catch(function () {
        inviteBusy = false
        inviteShowError(dstr('settings.inviteFailed', 'Invite creation failed'))
      })
    })
    if (els.inviteCopy) els.inviteCopy.addEventListener('click', function () {
      var code = els.inviteCode ? String(els.inviteCode.textContent || '') : ''
      if (!code) return
      var done = function () {
        inviteSetStatus(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + code)
        if (window.hibana && typeof window.hibana.toast === 'function') {
          window.hibana.toast(dstr('settings.inviteCopied', 'Copied invite code') + ': ' + code)
        }
      }
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(code).then(done, done)
      } else done()
    })

    // ---- SECTION 4's segmented controls ----
    function currentLang() {
      var l = document.documentElement.getAttribute('data-desktop-lang')
      if (l !== 'en' && l !== 'fa') l = document.documentElement.lang === 'fa' ? 'fa' : 'en'
      return l
    }

    function currentTheme() {
      var p = document.documentElement.getAttribute('data-desktop-theme')
      return p === 'light' || p === 'claude-dark' || p === 'system' ? p : 'system'
    }

    // The tray-radio grammar: the active state IS aria-pressed (css/
    // desktop-settings.css branches on it).
    function setSeg(btn, active) {
      if (!btn) return
      btn.setAttribute('aria-pressed', active ? 'true' : 'false')
    }

    function paintLangSeg() {
      var cur = currentLang()
      setSeg(els.langEn, cur === 'en')
      setSeg(els.langFa, cur === 'fa')
    }

    function paintThemeSeg() {
      var cur = currentTheme()
      setSeg(els.themeLight, cur === 'light')
      setSeg(els.themeDark, cur === 'claude-dark')
      setSeg(els.themeSystem, cur === 'system')
    }

    // THE LANGUAGE FLIP (the plan §2.3; M5/G4 made it local-first): on
    // {ok:true} the chrome flips LIVE for immediate feedback (html[lang]/
    // [dir], then hibanaI18n.apply() re-reads the Go-side un-staled
    // __hibanaMe, lazy-loads the FA dict, injects Vazir, and sweeps
    // [data-i18n]), the sheet closes, and the ~700ms reload re-renders the
    // BOARD in the new language (i18n.js's dynamic-markup law — a live-only
    // flip would leave the rendered board behind). M5: {ok:true,
    // applied:'local', pending:true} is the OFFLINE flip — the same live
    // flip + reload (the local override feeds the serve-time stamp, so the
    // re-booted document paints the new language at the FIRST frame), plus
    // the honest will-sync note. On a genuine failure the control STAYS PUT
    // (the server never moved, nothing applied) and the line says why.
    function onLangDone(res, next) {
      langFlipping = false
      if (res && res.ok) {
        document.documentElement.setAttribute('data-desktop-lang', next)
        document.documentElement.setAttribute('lang', next)
        document.documentElement.setAttribute('dir', next === 'fa' ? 'rtl' : 'ltr')
        if (window.hibanaI18n && typeof window.hibanaI18n.apply === 'function') {
          try { window.hibanaI18n.apply() } catch (e) {}
        }
        if (res.pending) showLangPending()
        else hideLangPending()
        paintLangSeg()
        if (dlg.open) dlg.close() // the reload lands on the board, not a modal
        setTimeout(function () { location.reload() }, 700)
        return
      }
      var msg = res && res.message ? String(res.message) : ''
      if (msg.indexOf('session expired') !== -1) showLangError(t('langSession'))
      else showLangError(t('langUnreachable'))
      paintLangSeg()
    }

    function onLangPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-lang')
      if (!next || (next !== 'en' && next !== 'fa') || next === currentLang() || langFlipping) return
      hideLangError()
      var setLanguage = resolveBoundMethod('SetLanguage')
      if (!setLanguage) { showLangError(t('notWired')); return }
      langFlipping = true
      try {
        Promise.resolve(setLanguage(next)).then(function (res) { onLangDone(res, next) }, function () { onLangDone(null, next) })
      } catch (e) { onLangDone(null, next) }
    }

    if (els.langEn) els.langEn.addEventListener('click', onLangPick)
    if (els.langFa) els.langFa.addEventListener('click', onLangPick)

    // The theme flip — desktop-theme.js's own optimistic discipline: the live
    // document flips FIRST (the Go persist can never make the toggle feel
    // broken), the segmented state follows, and the SetTheme resolve is
    // belt-only. 'system' resolves the OS scheme exactly the way the boot
    // bootstrap does.
    function resolveTheme(p) {
      if (p === 'light' || p === 'claude-dark') return p
      try { return matchMedia('(prefers-color-scheme: dark)').matches ? 'claude-dark' : 'light' } catch (e) { return 'light' }
    }

    function onThemePick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-theme')
      if (!next || (next !== 'light' && next !== 'claude-dark' && next !== 'system') || next === currentTheme()) return
      document.documentElement.setAttribute('data-desktop-theme', next)
      document.documentElement.dataset.theme = resolveTheme(next)
      paintThemeSeg()
      var setTheme = resolveBoundMethod('SetTheme')
      if (setTheme) {
        try { setTheme(next).catch(function () {}) } catch (e) {}
      }
    }

    if (els.themeLight) els.themeLight.addEventListener('click', onThemePick)
    if (els.themeDark) els.themeDark.addEventListener('click', onThemePick)
    if (els.themeSystem) els.themeSystem.addEventListener('click', onThemePick)

    // S237 (Focus Mode) — the board's focus toggle. PURE client pref (the SAME
    // hibana-focus-mode key the web settings page writes): click writes the key +
    // dispatches hibana:focus-mode on the document; the BOARD controller's own
    // listener re-reads the key and re-renders the five lane heads LIVE (no Go
    // binding, no reload). The segmented state mirrors localStorage at OPEN time
    // and after every pick (the tray-radio aria-pressed grammar).
    function currentFocusMode() {
      try { return localStorage.getItem('hibana-focus-mode') === 'on' ? 'on' : 'off' } catch (e) { return 'off' }
    }
    function paintFocusSeg() {
      var cur = currentFocusMode()
      setSeg(els.focusOn, cur === 'on')
      setSeg(els.focusOff, cur === 'off')
    }
    function onFocusPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-focus')
      if (next !== 'on' && next !== 'off') return
      if (next === currentFocusMode()) return
      try { localStorage.setItem('hibana-focus-mode', next) } catch (e) { /* private mode */ }
      document.dispatchEvent(new CustomEvent('hibana:focus-mode', { detail: { on: next === 'on' } }))
      paintFocusSeg()
    }
    if (els.focusOn) els.focusOn.addEventListener('click', onFocusPick)
    if (els.focusOff) els.focusOff.addEventListener('click', onFocusPick)

    // WEB-14 (the typing-sounds round's twin) — the mechanical-keyboard pref.
    // PURE client pref (the SAME 'hibana-typing-sound' localStorage key the
    // web settings page writes — off|notes|everywhere, default off): a pick
    // writes the key and calls app.js's OWN lazy loader
    // (window.hibanaTypingSoundEnsure) so the module + its four MP3s load
    // WITHOUT a reload; the engine re-reads the key on every keydown, so Off
    // silences a loaded module on the very next keystroke. The sample button
    // (hidden while Off — the web row's own law) plays click → space → enter
    // at the web row's own 0/140/300ms spacing through the loaded engine's
    // unthrottled play(). The ensure call is guarded: on a surface that
    // carries no app.js the row silently stays visual (never throws).
    function currentTypingSound() {
      try {
        var v = localStorage.getItem('hibana-typing-sound')
        return v === 'notes' || v === 'everywhere' ? v : 'off'
      } catch (e) { return 'off' }
    }
    function paintTypingSeg() {
      var cur = currentTypingSound()
      setSeg(els.typingOff, cur === 'off')
      setSeg(els.typingNotes, cur === 'notes')
      setSeg(els.typingEverywhere, cur === 'everywhere')
      if (els.typingTest) els.typingTest.hidden = cur === 'off'
    }
    function onTypingPick(ev) {
      var btn = ev.currentTarget
      var next = btn.getAttribute('data-seg-typing')
      if (next !== 'off' && next !== 'notes' && next !== 'everywhere') return
      if (next === currentTypingSound()) return
      try { localStorage.setItem('hibana-typing-sound', next) } catch (e) { /* private mode */ }
      paintTypingSeg()
      if (next !== 'off' && typeof window.hibanaTypingSoundEnsure === 'function') {
        try { window.hibanaTypingSoundEnsure() } catch (e) { /* the loader guards itself */ }
      }
    }
    if (els.typingOff) els.typingOff.addEventListener('click', onTypingPick)
    if (els.typingNotes) els.typingNotes.addEventListener('click', onTypingPick)
    if (els.typingEverywhere) els.typingEverywhere.addEventListener('click', onTypingPick)
    if (els.typingTest) els.typingTest.addEventListener('click', function () {
      var p = typeof window.hibanaTypingSoundEnsure === 'function' ? window.hibanaTypingSoundEnsure() : null
      Promise.resolve(p).then(function () {
        var mod = window.hibanaTypingSound
        if (!mod) return
        try {
          mod.play('click')
          setTimeout(function () { mod.play('space') }, 140)
          setTimeout(function () { mod.play('enter') }, 300)
        } catch (e) { /* a locked context stays silent, never broken */ }
      }, function () { /* a failed load is silent */ })
    })

    // ---- SECTION 5's HOTKEYS (S28 — spec §10.1's settings paragraph): the
    //      two global-shortcut rows. The chip IS the editor: click →
    //      "Press the keys…" → the next modifier+key press builds the
    //      CANONICAL string and applies instantly through SetHotkey (the
    //      bridge validates through hotkeys.ParseCombo — the canonical
    //      form is the ONE vocabulary, and the Go Manager rebinds live: a
    //      failed rebind leaves the OLD combo registered and the resolve
    //      repaints it + the plain conflict line — the never-silent law).
    //      Test opens the capture window exactly as the hotkey would;
    //      Reset restores the S13 default and clears the persisted row. ----
    var hotkeysState = null       // the HotkeysState truth (null = the round never landed)
    var hotkeyListening = null    // the action name while the chip captures the next press
    var hotkeyBusy = false

    function hotkeyChip(action) {
      for (var i = 0; i < (els.hotCombos ? els.hotCombos.length : 0); i++) {
        if (els.hotCombos[i].getAttribute('data-hotkey-action') === action) return els.hotCombos[i]
      }
      return null
    }

    function showHotkeyError(msg) {
      if (els.hotError) { els.hotError.textContent = msg; els.hotError.hidden = false }
      if (msg && els.hotStatus) els.hotStatus.hidden = true
    }
    function hideHotkeyError() { if (els.hotError) els.hotError.hidden = true }
    function setHotkeyStatus(msg) {
      hideHotkeyError()
      if (els.hotStatus) { els.hotStatus.textContent = msg || ''; els.hotStatus.hidden = !msg }
    }

    // The never-silent boot report: the localized prefix + the raw Plain()
    // lines (the record form — rare, exact, and the user needs the reason).
    function paintHotkeys() {
      if (!hotkeysState) return
      var quick = hotkeyChip('quick_capture')
      var sticky = hotkeyChip('sticky_note')
      if (quick && !hotkeyListening) quick.textContent = String(hotkeysState.quickCapture || '')
      if (sticky && hotkeyListening !== 'sticky_note') sticky.textContent = String(hotkeysState.stickyNote || '')
      if (!hotkeysState.registered) {
        if (els.hotOffline) {
          els.hotOffline.textContent = t('hotkeysNotActive')
          els.hotOffline.hidden = false
        }
        setHotkeyStatus('')
        return
      }
      if (els.hotOffline) els.hotOffline.hidden = true
      var msgs = (hotkeysState.messages || []).filter(function (m) { return !!m })
      setHotkeyStatus(msgs.length ? t('hotkeysReport') + ' ' + msgs.join(' ') : '')
    }

    function resolveHotkeysState() {
      var state = resolveBoundMethod('HotkeysState')
      if (!state) return
      try {
        Promise.resolve(state()).then(function (s) {
          hotkeysState = s && typeof s === 'object' ? s : null
          paintHotkeys()
        }, function () {})
      } catch (e) {}
    }

    // The key→canonical-name map over ParseCombo's whole vocabulary.
    function hotkeyKeyName(raw) {
      if (/^[a-z]$/i.test(raw)) return raw.toUpperCase()
      if (/^[0-9]$/.test(raw)) return raw
      if (/^F([1-9]|1[0-2])$/i.test(raw)) return raw.toUpperCase()
      return null
    }
    function isModifierKey(raw) {
      return raw === 'Control' || raw === 'Shift' || raw === 'Alt' || raw === 'Meta' || raw === 'OS' || raw === 'Dead'
    }

    function stopHotkeyListening() {
      if (!hotkeyListening) return
      var act = hotkeyListening
      hotkeyListening = null
      var chip = hotkeyChip(act)
      if (chip) {
        chip.setAttribute('aria-pressed', 'false')
        chip.removeAttribute('aria-keyshortcuts')
        if (hotkeysState) {
          if (act === 'quick_capture' && hotkeysState.quickCapture) chip.textContent = String(hotkeysState.quickCapture)
          if (act === 'sticky_note' && hotkeysState.stickyNote) chip.textContent = String(hotkeysState.stickyNote)
        }
      }
    }

    function onHotkeyChipClick(ev) {
      var chip = ev.currentTarget
      var act = chip.getAttribute('data-hotkey-action')
      if (!act || hotkeyBusy) return
      hideHotkeyError()
      if (hotkeyListening === act) { stopHotkeyListening(); return }
      stopHotkeyListening()
      hotkeyListening = act
      chip.setAttribute('aria-pressed', 'true')
      chip.textContent = t('hotkeyPress')
    }

    if (els.hotCombos) {
      for (var ci = 0; ci < els.hotCombos.length; ci++) {
        els.hotCombos[ci].addEventListener('click', onHotkeyChipClick)
      }
    }

    // The one-press capture: runs on the DOCUMENT while a chip listens
    // (the native dialog keeps keydown flowing). Esc cancels; a plain Tab
    // cancels and lets the dialog's focus navigation live; modifier-only
    // presses wait for the full combo; an unsupported key or a bare key
    // with no modifier paints its own honest line.
    document.addEventListener('keydown', function (ev) {
      if (!hotkeyListening) return
      if (ev.key === 'Escape') { ev.preventDefault(); stopHotkeyListening(); return }
      if (ev.key === 'Tab' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.shiftKey) { stopHotkeyListening(); return }
      if (isModifierKey(ev.key)) return // mid-combo: wait for the real key
      var name = hotkeyKeyName(ev.key)
      var hasMod = ev.ctrlKey || ev.altKey || ev.shiftKey || ev.metaKey
      ev.preventDefault()
      if (!hasMod) { showHotkeyError(t('hotkeyNoMod')); return }
      if (!name) { showHotkeyError(t('hotkeyBadKey')); return }
      var combo = (ev.ctrlKey ? 'Ctrl+' : '') + (ev.altKey ? 'Alt+' : '') + (ev.shiftKey ? 'Shift+' : '') + (ev.metaKey ? 'Win+' : '') + name
      applyHotkey(hotkeyListening, combo)
    })

    function applyHotkey(action, combo) {
      var set = resolveBoundMethod('SetHotkey')
      if (!set) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hotkeyBusy = true
      try {
        Promise.resolve(set(action, combo)).then(function (res) {
          hotkeyBusy = false
          if (!res || typeof res !== 'object') res = {}
          // The resolve's Combo is the LIVE truth (the new combo on success,
          // the OLD still-registered one on failure) — paint it either way.
          if (res.combo && hotkeysState) {
            if (action === 'quick_capture') hotkeysState.quickCapture = String(res.combo)
            else if (action === 'sticky_note') hotkeysState.stickyNote = String(res.combo)
          }
          // Paint order matters: paintHotkeys repaints the chips AND resets
          // the status to the boot-report state — so the round's own verdict
          // line paints AFTER it (never clobbered by the repaint).
          if (res.ok) { paintHotkeys(); setHotkeyStatus(fmt('hotkeySaved', { combo: String(res.combo || combo) })); return }
          if (res.combo) paintHotkeys()
          // The conflict line names the REFUSED combo (the one the user just
          // pressed) — Plain()'s own subject — while the chip repaints the
          // OLD still-registered combo from res.combo above.
          if (res.code === 'conflict') showHotkeyError(fmt('hotkeyConflict', { combo: combo }))
          else if (res.code === 'invalid') showHotkeyError(t('hotkeyInvalid'))
          else if (res.code === 'not_wired') showHotkeyError(t('hotkeysNotActive'))
          else showHotkeyError(String(res.message || t('hotkeyInvalid')))
        }, function () {
          hotkeyBusy = false
          showHotkeyError(t('notWired'))
        })
      } catch (e) {
        hotkeyBusy = false
        showHotkeyError(t('notWired'))
      }
    }

    function onHotkeyResetClick(ev) {
      var btn = ev.currentTarget
      var action = btn.id === 'db-settings-hotkey-reset-sticky_note' ? 'sticky_note' : 'quick_capture'
      if (hotkeyBusy) return
      var reset = resolveBoundMethod('ResetHotkey')
      if (!reset) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hideHotkeyError()
      hotkeyBusy = true
      try {
        Promise.resolve(reset(action)).then(function (res) {
          hotkeyBusy = false
          if (!res || typeof res !== 'object') res = {}
          if (res.combo && hotkeysState) {
            if (action === 'quick_capture') hotkeysState.quickCapture = String(res.combo)
            else hotkeysState.stickyNote = String(res.combo)
          }
          if (res.ok) { paintHotkeys(); setHotkeyStatus(fmt('hotkeyResetDone', { combo: String(res.combo || '') })); return }
          if (res.code === 'conflict') {
            // The reset's refused combo IS the S13 default (the markup's own
            // initial chip text — the same constants, no second source).
            var defCombo = action === 'quick_capture' ? 'Ctrl+Alt+H' : 'Ctrl+Alt+N'
            if (res.combo) paintHotkeys()
            showHotkeyError(fmt('hotkeyConflict', { combo: defCombo }))
          }
          else showHotkeyError(String(res.message || t('notWired')))
        }, function () {
          hotkeyBusy = false
          showHotkeyError(t('notWired'))
        })
      } catch (e) {
        hotkeyBusy = false
        showHotkeyError(t('notWired'))
      }
    }

    if (els.hotResetQuick) els.hotResetQuick.addEventListener('click', onHotkeyResetClick)
    if (els.hotResetSticky) els.hotResetSticky.addEventListener('click', onHotkeyResetClick)

    function onHotkeyTestClick(ev) {
      var action = ev.currentTarget.id === 'db-settings-hotkey-test-sticky_note' ? 'sticky_note' : 'quick_capture'
      if (hotkeyBusy) return
      var test = resolveBoundMethod('TestHotkey')
      if (!test) { showHotkeyError(t('notWired')); return }
      stopHotkeyListening()
      hideHotkeyError()
      try {
        Promise.resolve(test(action)).then(function (res) {
          if (res && res.ok) { setHotkeyStatus(t('hotkeyTested')); return }
          showHotkeyError(String((res && res.message) || t('hotkeysNotActive')))
        }, function () { showHotkeyError(t('notWired')) })
      } catch (e) { showHotkeyError(t('notWired')) }
    }

    if (els.hotTestQuick) els.hotTestQuick.addEventListener('click', onHotkeyTestClick)
    if (els.hotTestSticky) els.hotTestSticky.addEventListener('click', onHotkeyTestClick)

    // ---- THE GO SHELL'S RELAYS (main.go's emit wiring): the tray and this
    //      sheet must agree on both segmented controls, and the update loop's
    //      verdict reaches the status line the same way the pill does. ----
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:theme', function (payload) {
        var p = payload
        if (p && typeof p === 'object') p = p.pref || ''
        if (p !== 'light' && p !== 'claude-dark' && p !== 'system') p = 'system'
        document.documentElement.setAttribute('data-desktop-theme', p)
        paintThemeSeg()
      })
      window.runtime.EventsOn('hibana:lang', function (payload) {
        var l = payload
        var pend = false
        var synced = false
        if (l && typeof l === 'object') { pend = l.pending === true; synced = l.synced === true; l = l.lang || '' }
        if (l !== 'en' && l !== 'fa') return
        document.documentElement.setAttribute('data-desktop-lang', l)
        paintLangSeg()
        // M5: the local flip's own emit (pending) paints the standing note;
        // the deferred PATCH's flush emit (synced) clears it live — the
        // sheet (open or closed) agrees with the meta row either way.
        if (pend) showLangPending()
        else if (synced) hideLangPending()
      })
      window.runtime.EventsOn('hibana:update-available', function (payload) {
        if (!payload || typeof payload !== 'object') return
        updateVerdict = payload
        paintUpdateStatus()
      })
    }

    // ---- the gear ----
    // M31/S3 (item 11, the owner's real-PC "the gear does nothing" report —
    // the DEFENSIVE fix that rides regardless of the reproduce): every paint
    // step is wrapped so a throwing step can never block dlg.showModal() —
    // the sheet OPENS even if a paint stumbles (the fail-visible law's
    // cousin: a settings sheet must open). The harness round is green (the
    // s28 probe's gear->sheet arm); the exact real-app cause rides the
    // owner's reproduce on the real build — this wrap closes the whole
    // "one throw kills the click" class either way. The probe's new arm
    // sabotages gear.setAttribute to prove the wrap BITES.
    function openSheet() {
      var steps = [localize, paintUpdateStatus, paintLangSeg, paintLangPendingState, paintThemeSeg, paintFocusSeg, paintTypingSeg, paintHotkeys, resolveLive]
      for (var i = 0; i < steps.length; i++) {
        // M41/F12: the failure is LOGGED (never fatal — the sheet still opens;
        // a silent catch hid the real-WebView2 clue the dig needs).
        try { steps[i]() } catch (e) { try { console.warn('[hibana-settings] paint step failed (sheet still opens):', e && e.message) } catch (e2) {} }
      }
      dlg.showModal()
    }
    gear.addEventListener('click', openSheet)

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    paintLangSeg()
    paintThemeSeg()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the boot language */ }
  })
})()
`

// ---------------------------------------------------------------------------
// desktop-settings.css — generated below into dist/css/ (the v0.1.17
// settings round). The dialog + .modal card are the island's own
// (components.css — the wide variant's grammar); this sheet starts INSIDE
// the card: the four sections, the label/control rows, the segmented
// control, and the toolbar gear. RTL rides logical properties throughout.
// ---------------------------------------------------------------------------
const DESKTOP_SETTINGS_CSS = `/* desktop-settings.css — the settings page (v0.1.17 — the owner ask: "Plan
   for a settings page for hibana's desktop" with four sections: 1. Sync
   2. Update app 3. Login/logout 4. fa/en + dark mode/light mode).
   GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
   into frontend/dist/css/ and checksummed in frontend/island.checksums.json.
   The dialog + .modal card are the island's own (components.css — including
   the dialog-wide variant's roomier padding); this sheet starts INSIDE the
   card. */

/* The toolbar's gear — the theme toggle's OWN icon-only grammar (base.css's
   [data-theme-toggle] rule: the 1.75rem square, the centered glyph, and the
   ≥40px hit ring via the inset pseudo), replicated here because the pin's
   sheet is untouchable — the gear and the toggle read as one family of
   chrome controls. Ghost on purpose: Settings is chrome, not a CTA — Sync
   stays the row's ONE colored action. */
#db-settings-button {
  position: relative;
  display: inline-grid;
  place-items: center;
  inline-size: 1.75rem;
  block-size: 1.75rem;
  padding: 0;
  line-height: 1;
}
#db-settings-button::after {
  content: "";
  position: absolute;
  inset: -0.55rem;
}
#db-settings-button .icon { flex: none; }

/* The sheet — a touch narrower than the capture dialogs' 46rem: the four
   sections read best at a page-like measure, still comfortably wide. */
#db-settings-dialog {
  inline-size: min(36rem, 94vw);
  max-inline-size: min(36rem, 94vw);
}
.db-settings-modal h2 { margin: 0; }

/* The four sections: hairline-separated, each carrying its own heading +
   copy + action. The LAST section (Appearance) carries the label/control
   rows instead of a trailing action, so its padding-end is trimmed by the
   footer's own border. */
.db-settings-section {
  padding-block: 0.85rem 0.2rem;
  border-block-start: 1px solid var(--line);
  display: grid;
  gap: 0.45rem;
}
.db-settings-section:first-of-type { border-block-start: 0; padding-block-start: 0.35rem; }
.db-settings-heading {
  margin: 0;
  font-size: 0.78rem;
  font-weight: var(--text-label-weight, 600);
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--muted);
}

/* The version line + the account line — the section's ONE fact each, so they
   carry the body weight, not the muted smalls under them. */
.db-settings-version,
.db-settings-account {
  margin: 0;
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  color: var(--fg);
  overflow-wrap: anywhere;
}

/* S267 M3 — the INVITE block (the web parity): a compact group between the
   identity line and Sign out. The heading rides the sheet's h4 grammar; the
   email row mirrors the GitHub-access token row (input + inline ghost buttons);
   the generated code row is a <code> chip + its copy button. */
.db-settings-invite {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
  margin-block: 0.65rem 0.2rem;
  padding-block-start: 0.65rem;
  border-block-start: 1px solid var(--line);
}
.db-settings-invite-heading {
  margin: 0;
  font-size: var(--fs-sm);
  font-weight: var(--text-label-weight, 500);
  color: var(--muted);
}
.db-settings-invite-email {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  flex-wrap: wrap;
}
.db-settings-invite-email input {
  flex: 1 1 14rem;
  min-inline-size: 0;
}
.db-settings-invite-code-row {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  flex-wrap: wrap;
}
.db-settings-invite-code-row code {
  font-size: var(--fs-md);
  letter-spacing: 0.12em;
  padding: 0.25rem 0.6rem;
  border: 1px solid var(--line);
  border-radius: var(--radius, 8px);
  background: var(--statcard-bg, transparent);
  overflow-wrap: anywhere;
}

/* The action rows — the .db-sync-actions grammar (right-aligned, mirrored
   under RTL). */
.db-settings-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
[dir='rtl'] .db-settings-actions { justify-content: flex-start; }
.db-settings-actions .btn,
.db-settings-actions .db-update-cta { display: inline-flex; align-items: center; gap: 0.4rem; }
.db-settings-actions .icon { flex: none; }

/* The footer — the sheet's own exit, set off from the sections. */
.db-settings-footer {
  margin-block-start: 0.35rem;
  padding-block-start: 0.85rem;
  border-block-start: 1px solid var(--line);
}

/* The Appearance rows: label column + control column (the web's own
   settings-page grammar — a fixed label rail, the control at the inline
   end; RTL mirrors the whole row for free through the logical template). */
.db-settings-row {
  display: grid;
  grid-template-columns: minmax(6.5rem, auto) 1fr;
  align-items: center;
  column-gap: 1rem;
}
.db-settings-row-label {
  font-size: var(--fs-md);
  color: var(--muted);
}

/* The segmented control — the tray-radio grammar as a pill group: a
   hairline pill holding the options, the ACTIVE option painted with the
   soft accent fill (the active rail item's own recipe — a soft FILLED tint,
   one rung under the CTA). aria-pressed is the state (the controller keeps
   it truthful); hover/focus ride the ghost grammar's own affordances. */
.db-settings-seg {
  display: inline-flex;
  align-items: stretch;
  border: 1px solid var(--line-strong);
  border-radius: 999px;
  padding: 0.2rem;
  gap: 0.2rem;
  justify-self: start;
  background: color-mix(in srgb, var(--fg) 3%, transparent);
}
.db-settings-seg-btn {
  appearance: none;
  border: 0;
  border-radius: 999px;
  padding: 0.35rem 0.95rem;
  font: inherit;
  font-size: var(--fs-md);
  font-weight: var(--text-label-weight, 500);
  color: var(--muted);
  background: transparent;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.18s ease, color 0.18s ease;
}
.db-settings-seg-btn:hover { color: var(--fg); }
.db-settings-seg-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
.db-settings-seg-btn[aria-pressed='true'] {
  color: var(--fg);
  background: color-mix(in srgb, var(--accent) 16%, var(--card));
  font-weight: var(--text-label-weight, 600);
}

/* The update-now CTA in the sheet reuses the Update pill's own solid --ok
   grammar (class db-update-cta, desktop-update.css) — the twin fill so both
   surfaces of the same action read as one. */
#db-settings-update-now[hidden] { display: none; }

/* The GitHub-access row (v0.1.18 — the owner ask: "hibana desktop might be
   a private repo so in setting, add a github credentials so it can connect
   to the private repo"): the Appearance rows' own label-rail grammar with a
   PASSWORD input + Save/Remove at the control column. The input is
   type=password on purpose — the token never renders in clear; the
   controller clears the field on every resolve, so the value lives
   Go-side only. RTL mirrors through the logical properties, as everywhere
   in this sheet. */
/* M4 (offline-1to1 Phase 1, D-02) — the cadence row: the label column +
   the number input + its "minutes" unit, the token row's own shape (a
   wrapped flex; RTL mirrors through the logical properties). */
.db-settings-cadence {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-inline-size: 0;
}
#db-settings-cadence-input {
  inline-size: 5.5rem;
  font: inherit;
  font-size: var(--fs-md);
  color: var(--fg);
  background: color-mix(in srgb, var(--fg) 3%, transparent);
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  padding: 0.45rem 0.6rem;
}
#db-settings-cadence-input:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; }
.db-settings-token-row { align-items: center; }
.db-settings-token {
  display: flex;
  align-items: center;
  flex-wrap: wrap; /* v0.1.19: the row grew a third button (Test) — a narrow sheet wraps the buttons instead of crushing the field */
  gap: 0.5rem;
  min-inline-size: 0;
}
#db-settings-token-input {
  flex: 1 1 auto;
  min-inline-size: 0;
  font: inherit;
  font-size: var(--fs-md);
  color: var(--fg);
  background: color-mix(in srgb, var(--fg) 3%, transparent);
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  padding: 0.35rem 0.65rem;
}
#db-settings-token-input::placeholder { color: var(--muted); }
#db-settings-token-input:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
#db-settings-token-clear[hidden] { display: none; }
#db-settings-token-error { margin: 0; }

/* The Hotkeys section (S28 — spec §10.1's settings paragraph): the token
   row's own grammar — the label rail + a control cluster that wraps on a
   narrow sheet. The chip (the editable combo) is a ghost button carrying a
   LANGUAGE-NEUTRAL Latin string (dir=ltr on the element — a combo inside
   an FA/RTL sheet never bidi-scrambles); its listening state rides the
   segmented control's aria-pressed accent grammar so the chip reads as one
   of the same control family. A gentle pulse (reduced-motion respected)
   says "the next press is being captured" while listening. */
.db-settings-hotkey {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
  min-inline-size: 0;
}
.db-settings-hotkey-combo {
  font-variant-numeric: tabular-nums;
  min-inline-size: 7.5rem;
  text-align: center;
}
.db-settings-hotkey-combo[aria-pressed='true'] {
  border-color: var(--accent);
  color: var(--fg);
  animation: db-hotkey-listen 1.6s ease-in-out infinite;
}
@keyframes db-hotkey-listen {
  0%, 100% { box-shadow: 0 0 0 0 transparent; }
  50% { box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent); }
}
#db-settings-hotkeys-status[hidden] { display: none; }
#db-settings-hotkeys-error[hidden] { display: none; }
#db-settings-hotkeys-offline[hidden] { display: none; }
#db-settings-hotkeys-error { margin: 0; }

/* WEB-14 (the typing-sounds round's twin): the typing row's control cluster —
   the hotkey row's own wrap recipe holding the THREE-state segment (Off /
   In notes only / Everywhere I type) + the Play-a-sample ghost button (the
   web row's own law: hidden while Off, so the button never offers a sound
   the pref would silence). The .btn display beats the hidden attribute, so
   the row carries its own explicit rule — the update pill's own law. */
.db-settings-typing {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
  min-inline-size: 0;
}
#db-settings-typing-test[hidden] { display: none; }

@media (prefers-reduced-motion: reduce) {
  .db-settings-seg-btn { transition: none; }
  .db-settings-hotkey-combo[aria-pressed='true'] { animation: none; }
}
`

// ---------------------------------------------------------------------------
// desktop-board.css — THE M28 POLISH ROUND'S DESKTOP BOARD-CHROME AMENDMENTS
// (M32/S4, item 5d — the audit's item-5 record: "the project-switcher dropdown
// collides with the left rail" on the desktop /kanban). The island's CSS bytes
// are copied verbatim from the pin and NEVER hand-edited, so the round's
// desktop-owned board chrome rides its own sheet. THE COLLISION, reproduced +
// measured by probe-chrome's 8b arm through the real chain: the switch
// popover (.db-switch-pop — board-page.js's positionSwitch anchors it at the
// switch button's left edge, x≈12px on the full-bleed rail-edge board) painted
// ABOVE the edge-auto rail (z 80 over the rail's 38) and COVERED the revealed
// icon rail (0→64px) whenever the pointer's start-edge hover slid it back in —
// the popover's left rows sat on the rail. THE OFFSET (the owner's named fix):
// the popover keeps the revealed rail's 4rem width + an 8px gutter clear —
// margin-inline-start rides the rail's own inline-start side in LTR AND RTL
// (the logical property mirrors under [dir='rtl'], where the rail slides in
// from the inline-start edge too), scoped inside the ≥1025px rail-edge media
// block exactly like the rail's own geometry — below it the rail is
// display:none and the popover keeps its own viewport-clamp math untouched.
// The arm pins the law: the popover + the expanded rail BOTH visible, the
// popover's left edge ≥ the rail's right edge.
// ---------------------------------------------------------------------------
const DESKTOP_BOARD_CSS = `/* desktop-board.css — the M28 polish round's desktop board-chrome amendments
   (M32/S4, item 5d): the switch popover clears the revealed edge rail on
   /kanban — the popover keeps the revealed icon rail's 4rem + an 8px gutter
   clear, so the rail never sits under it (probe-chrome's 8b arm pins the
   law). Logical margin: under RTL the rail slides in from the inline-start
   edge too, and the offset mirrors with it. */
@media (min-width: 1025px) {
  body.rail-edge .db-switch-pop { margin-inline-start: calc(4rem + 8px); }
}
`

// ---------------------------------------------------------------------------
// desktop-audio.js — generated below into dist/js/ (the v0.1.13 sound round —
// the owner ask: "I want some sound engineering, some modern, futurist and
// low-key sounds. for this: 1. when you login. 2. when you delete a task
// 3. when you fulfill a tasks 4. when you move a task to another state
// 5. when syncing complete"). The engine is PROCEDURAL — Web Audio API
// oscillators synthesized in-page, ZERO audio files (no binary assets, no
// licensing, byte-countable, theme-free) — in a deliberately futurist
// grammar: pure sine/triangle partials, perfect-fifth intervals, exponential
// pluck envelopes, master-gain headroom at ~-20dBFS so every cue sits UNDER
// the work, never over it. Written without template literals/backticks so it
// can nest in this literal.
// ---------------------------------------------------------------------------
const DESKTOP_AUDIO_JS = `// desktop-audio.js — the sound round (v0.1.13 — the owner ask: "I want some
// sound engineering, some modern, futurist and low-key sounds. for this:
// 1. when you login. 2. when you delete a task 3. when you fulfill a tasks
// 4. when you move a task to another state 5. when syncing complete";
// S234 (the owner ask: "Make sure all important interactions in hibana desktop
// have sound. for example currently for archiving tasks (after done) there is
// no sound") extended the surface to seven cues + the collection-path
// mutations the v0.1.13 single-segment regex never saw — archive-done,
// create-task/sprint/category, restore-archived-task, delete-archived-task,
// delete-category, restore-project.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
// Loads blocking, right AFTER desktop-shim.js (it wraps the seam the shim
// just defined) and BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS (the desktop-owned sound layer):
//   1. window.hibanaAudio.play(name) — the seven cues, synthesized live via
//      the Web Audio API (WebView2 = Chromium; window.AudioContext always
//      exists there). NO audio files ship: every sound is a few oscillator
//      voices + envelopes, so the whole engine is ~5KB of text and nothing
//      binary ever enters dist. The palette is FUTURIST + LOW-KEY by design:
//      sine/triangle partials only (glassy, synthetic — no acoustic
//      emulations), perfect-fifth intervals (the open, weightless sonority),
//      short exponential pluck envelopes (attack 8-16ms so nothing clicks,
//      decay settles under the next paint), per-voice lowpass shaping, and a
//      master gain of 0.5 with per-voice peaks of 0.02-0.1 — every cue lands
//      around -20dBFS, audible as a whisper of confirmation, never an alarm.
//        login   — the welcome fifth: E5 rising to B5 over a soft E4 bed
//                  with a faint E6 shimmer (~0.75s; desktop-login.js plays
//                  it on the ok resolve and delays the reload so it lands).
//        delete  — the dissolve thock: a 320->165Hz triangle body + a 98Hz
//                  sub weight + a band-passed noise puff (~0.3s; the sound
//                  of something dissolving — never a trash-can crash).
//        fulfill — the completion ding: G5 + D6 plucks over a G3 bed with a
//                  high sparkle tail (~0.8s; the "task done" satisfaction).
//        move    — the micro tick: a 540->660Hz sine glide, 75ms — the
//                  quietest of the five, tactile like a precision switch.
//        sync    — the all-clear: a stacked-fifth arpeggio A4 -> E5 -> B5
//                  with a glassy E6 tail over an A3 bed (~1.1s; the sonic
//                  twin of the green "Everything synced" panel).
//        archive — the drawer settle (S234): a descending fifth E5 -> A4 over
//                  a soft A3 bed with a gentle band-passed puff tail (~0.55s;
//                  the sound of something being put away — never a delete's
//                  thock, never a fulfill's ding; the "Archive done tasks"
//                  POST /api/projects/:id/devtasks/archive-done fires it).
//        create  — the spark (S234): an ascending fifth A4 -> E5 with a high
//                  E6 sparkle over a soft A3 bed (~0.45s; bright but brief —
//                  distinct from fulfill's longer ding; a new task, sprint, or
//                  category POST /api/projects/:id/{devtasks,sprints,categories}
//                  fires it).
//   2. The task-action OBSERVER on the transport seam: it wraps
//      window.hibanaFetch (the shim's ONE seam — every task mutation the
//      island makes crosses it) and classifies BEFORE the call (the island
//      state still holds the PREVIOUS status while the request is in
//      flight — window.HibanaBoard.findTask reads it live), then plays the
//      matching cue ONLY on a 2xx resolve — a failed delete/move/fulfill is
//      silent, because nothing happened:
//        DELETE /api/devtasks/:id (exactly one path segment — the tag/
//        screenshot deleters never match)      -> 'delete'
//        PATCH  /api/devtasks/:id with a status the task did NOT already
//        carry:  -> 'done' = 'fulfill', any other change = 'move'
//        (a PATCH whose status equals the current status — the editor's
//        every-save resend — is a plain edit and stays silent; same-name
//        cues within 150ms coalesce, so "Clear done" sounds ONCE).
//        — S234: the collection-path mutations the v0.1.13 single-segment
//        regex never matched. The owner's example — "archiving tasks (after
//        done) there is no sound" — crosses the seam as POST
//        /api/projects/:id/devtasks/archive-done, which the original regex
//        never saw. The rest of the kanban's mutation surface is classified
//        by path shape + method, never inspecting the body (these calls are
//        idempotent by shape — a POST archive-done is always an archive):
//        POST   /api/projects/:id/devtasks/archive-done       -> 'archive'
//        POST   /api/projects/:id/devtasks                    -> 'create'  (new task)
//        POST   /api/projects/:id/sprints                     -> 'create'  (new sprint)
//        POST   /api/projects/:id/categories                  -> 'create'  (new category)
//        POST   /api/projects/:id/archives/:aid/restore       -> 'fulfill' (reuse — restore is a positive)
//        POST   /api/projects/:id/restore                     -> 'fulfill' (reuse — restore archived project)
//        DELETE /api/projects/:id/archives/:aid               -> 'delete'  (reuse — archived task delete)
//        DELETE /api/projects/:id/categories/:cid             -> 'delete'  (reuse — category delete)
//        (a query string is stripped before matching — the S232 label-delete
//        ?force=1 cascade stays classified; the 150ms coalesce still wins
//        when a bulk "Clear done" fires many DELETEs in a Promise.all loop.)
//   3. The gesture unlock: Chromium gates audio behind a user activation —
//      the first pointerdown/keydown warms the context (resume()), and
//      every play() re-checks it; all seven call sites inherently follow a
//      real gesture (submit, confirm, drag, the Sync click, the Archive/Clear
//      menu confirm, the Add-task save).
//
// WHAT IT MUST NEVER OWN: no island bytes (the wrapper touches nothing the
// island ships — it observes the seam the shim already owns), no storage
// (the Go mirror owns persistence), no network of its own, no volume UI
// (the ask is the seven cues; nothing else).
(function () {
  'use strict'

  var ctx = null
  var master = null
  var lastPlay = {}

  function ensureCtx() {
    if (ctx) return ctx
    var AC = window.AudioContext || window.webkitAudioContext
    if (!AC) return null
    try {
      ctx = new AC()
      master = ctx.createGain()
      master.gain.value = 0.5
      master.connect(ctx.destination)
    } catch (e) { ctx = null; master = null }
    return ctx
  }

  function unlock() {
    var c = ensureCtx()
    if (c && c.state === 'suspended') { try { c.resume() } catch (e) { /* a locked context stays silent, never broken */ } }
  }

  // The warm-up: the FIRST gesture unlocks the context for the document's
  // life, so a drag's drop (a gesture chain) and every click-driven cue
  // schedule against an already-running context.
  document.addEventListener('pointerdown', unlock, { once: true, capture: true })
  document.addEventListener('keydown', unlock, { once: true, capture: true })

  // One synth voice: osc -> (optional lowpass) -> envelope -> master.
  function tone(o) {
    var osc = ctx.createOscillator()
    osc.type = o.type || 'sine'
    osc.frequency.setValueAtTime(o.f0, o.t)
    if (o.f1 && o.f1 !== o.f0) osc.frequency.exponentialRampToValueAtTime(o.f1, o.t + o.dur * 0.85)
    var g = ctx.createGain()
    var atk = o.attack || 0.012
    g.gain.setValueAtTime(0.0001, o.t)
    g.gain.linearRampToValueAtTime(o.peak, o.t + atk)
    g.gain.exponentialRampToValueAtTime(0.0001, o.t + o.dur)
    var head = osc
    if (o.lp) {
      var f = ctx.createBiquadFilter()
      f.type = 'lowpass'
      f.frequency.value = o.lp
      f.Q.value = 0.7
      osc.connect(f)
      head = f
    }
    head.connect(g)
    g.connect(master)
    osc.start(o.t)
    osc.stop(o.t + o.dur + 0.05)
  }

  // The noise breath (the delete cue's puff): a decaying white-noise buffer
  // through a band-pass — the "dissolving" tail, barely there.
  function puff(o) {
    var len = Math.max(256, Math.floor(ctx.sampleRate * o.dur))
    var buf = ctx.createBuffer(1, len, ctx.sampleRate)
    var d = buf.getChannelData(0)
    for (var i = 0; i < len; i++) d[i] = (Math.random() * 2 - 1) * (1 - i / len)
    var src = ctx.createBufferSource()
    src.buffer = buf
    var bp = ctx.createBiquadFilter()
    bp.type = 'bandpass'
    bp.frequency.value = o.freq
    bp.Q.value = 0.9
    var g = ctx.createGain()
    g.gain.setValueAtTime(0.0001, o.t)
    g.gain.linearRampToValueAtTime(o.peak, o.t + 0.008)
    g.gain.exponentialRampToValueAtTime(0.0001, o.t + o.dur)
    src.connect(bp)
    bp.connect(g)
    g.connect(master)
    src.start(o.t)
    src.stop(o.t + o.dur + 0.02)
  }

  // The seven cues (frequencies in Hz, A4=440 — the intervals are perfect
  // fifths by design: the futurist, weightless sonority).
  var SOUNDS = {
    login: function (t) {
      tone({ f0: 329.63, type: 'triangle', t: t, dur: 0.55, peak: 0.03, lp: 1600 })
      tone({ f0: 659.25, type: 'sine', t: t, dur: 0.5, peak: 0.1, lp: 2800 })
      tone({ f0: 987.77, type: 'sine', t: t + 0.16, dur: 0.62, peak: 0.08, lp: 3200 })
      tone({ f0: 1318.51, type: 'sine', t: t + 0.34, dur: 0.4, peak: 0.022, lp: 6000 })
    },
    delete: function (t) {
      tone({ f0: 320, f1: 165, type: 'triangle', t: t, dur: 0.17, peak: 0.09, lp: 750 })
      tone({ f0: 98, type: 'sine', t: t, dur: 0.12, peak: 0.05 })
      puff({ t: t + 0.01, dur: 0.13, freq: 700, peak: 0.032 })
    },
    fulfill: function (t) {
      tone({ f0: 196, type: 'triangle', t: t, dur: 0.5, peak: 0.028, lp: 900 })
      tone({ f0: 783.99, type: 'sine', t: t, dur: 0.38, peak: 0.085, lp: 3400 })
      tone({ f0: 1174.66, type: 'sine', t: t + 0.09, dur: 0.5, peak: 0.07, lp: 4000 })
      tone({ f0: 2349.32, type: 'sine', t: t + 0.2, dur: 0.28, peak: 0.016, lp: 7000 })
    },
    move: function (t) {
      tone({ f0: 540, f1: 660, type: 'sine', t: t, dur: 0.075, peak: 0.05, lp: 1900 })
    },
    sync: function (t) {
      tone({ f0: 220, type: 'triangle', t: t, dur: 0.9, peak: 0.03, lp: 1000 })
      tone({ f0: 440, type: 'sine', t: t, dur: 0.5, peak: 0.085, lp: 2400 })
      tone({ f0: 659.25, type: 'sine', t: t + 0.13, dur: 0.6, peak: 0.075, lp: 2800 })
      tone({ f0: 987.77, type: 'sine', t: t + 0.26, dur: 0.8, peak: 0.065, lp: 3400 })
      tone({ f0: 1318.51, type: 'sine', t: t + 0.42, dur: 0.7, peak: 0.02, lp: 6000 })
    },
    // S234 (the owner ask: "Make sure all important interactions in hibana
    // desktop have sound. for example currently for archiving tasks (after
    // done) there is no sound"): the drawer settle — a descending fifth
    // E5 -> A4 over a soft A3 bed with a gentle band-passed puff tail. The
    // sound of something being PUT AWAY, not destroyed (that's the delete
    // thock) and not completed (that's the fulfill ding): the archive-after-
    // done is a tidy, deliberate action that deserves its own whisper. Same
    // grammar as the five original cues: sine + triangle partials, perfect
    // fifth (E5 -> A4 is the same interval as login's E5 -> B5 octave-fifth,
    // inverted downward), lowpass shaping, exponential envelope, peaks under
    // 0.07 so it lands around -20dBFS like its siblings.
    archive: function (t) {
      tone({ f0: 220, type: 'triangle', t: t, dur: 0.45, peak: 0.024, lp: 900 })
      tone({ f0: 659.25, f1: 440, type: 'sine', t: t, dur: 0.4, peak: 0.065, lp: 2400 })
      tone({ f0: 880, type: 'sine', t: t + 0.16, dur: 0.22, peak: 0.028, lp: 3800 })
      puff({ t: t + 0.06, dur: 0.18, freq: 520, peak: 0.022 })
    },
    // S234: the spark — an ascending fifth A4 -> E5 with a high E6 sparkle
    // over a soft A3 bed. Bright but brief: distinct from fulfill's longer
    // ding (which celebrates the completion of an EXISTING thing) — create
    // celebrates a NEW thing arriving. Same grammar, same headroom: peaks
    // under 0.07, the sine partials carry the fifth, the triangle bed anchors
    // the low end, the high sine sparkle is the futurist glint.
    create: function (t) {
      tone({ f0: 220, type: 'triangle', t: t, dur: 0.32, peak: 0.022, lp: 1000 })
      tone({ f0: 440, f1: 659.25, type: 'sine', t: t, dur: 0.32, peak: 0.07, lp: 2800 })
      tone({ f0: 1318.51, type: 'sine', t: t + 0.12, dur: 0.22, peak: 0.04, lp: 6000 })
    },
  }

  function play(name) {
    var fn = SOUNDS[name]
    if (!fn) return false
    if (!ensureCtx()) return false
    unlock()
    var now = Date.now()
    if (lastPlay[name] && now - lastPlay[name] < 150) return false // coalesce: "Clear done" sounds ONCE
    lastPlay[name] = now
    try { fn(ctx.currentTime + 0.02) } catch (e) { return false }
    return true
  }

  window.hibanaAudio = { play: play }

  // ------------------------------------------------------ the seam observer
  // Classify BEFORE the call (the island's live state still holds the
  // PREVIOUS status while the request is in flight) and play ONLY on a 2xx
  // resolve — a failed mutation is silent. The wrapper returns the ORIGINAL
  // promise untouched, so the callers' error/abort semantics are byte-ident.
  //
  // S234 (the owner ask: "Make sure all important interactions in hibana
  // desktop have sound. for example currently for archiving tasks (after done)
  // there is no sound"): the v0.1.13 single-segment regex never matched the
  // collection-path mutations (archive-done, create-task/sprint/category,
  // restore-archived-task, delete-archived-task, delete-category, restore-
  // project). This now classifies by PATH SHAPE + METHOD, never inspecting
  // the body (these calls are idempotent by shape — a POST archive-done is
  // always an archive, never anything else). The query string is stripped
  // before matching so the S232 ?force=1 cascade stays classified; the 150ms
  // coalesce still wins when a bulk "Clear done" fires many DELETEs in a
  // Promise.all loop.
  function classify(path, opts) {
    if (!path || typeof path !== 'string') return null
    var method = ((opts && opts.method) || 'GET').toUpperCase()
    // Strip the query string + hash (e.g., DELETE /api/labels/9?force=1) so
    // anchored path regexes match cleanly. The fragment is never sent to
    // the server, but the query IS — and the v0.1.13 single-segment regex
    // quietly relied on devtasks never carrying one.
    var q = path.indexOf('?')
    if (q >= 0) path = path.slice(0, q)
    var h = path.indexOf('#')
    if (h >= 0) path = path.slice(0, h)
    // (1) The single-segment devtask mutation — the v0.1.13 surface (DELETE +
    // PATCH status-change). The only branch that inspects the body, because
    // PATCH /api/devtasks/:id carries the new status field the classifier
    // must compare against the prior.
    var m = /^\\/api\\/devtasks\\/([^\\/?]+)$/.exec(path)
    if (m) {
      if (method === 'DELETE') return 'delete'
      if (method === 'PATCH') {
        var body = opts && opts.body
        var parsed = null
        if (typeof body === 'string') { try { parsed = JSON.parse(body) } catch (e) { return null } }
        else if (body && typeof body === 'object') parsed = body
        if (!parsed || typeof parsed.status !== 'string') return null
        var prior = null
        try {
          var HB = window.HibanaBoard
          var task = HB && typeof HB.findTask === 'function' ? HB.findTask(m[1]) : null
          if (task && typeof task.status === 'string') prior = task.status
        } catch (e) { /* a missing board never blocks the cue */ }
        if (parsed.status === prior) return null // the editor's same-status resend: a plain edit
        return parsed.status === 'done' ? 'fulfill' : 'move'
      }
      return null
    }
    // (2) The collection-path mutations (S234) — the kanban's mutation surface
    // the v0.1.13 regex never saw. The owner's example: POST
    // /api/projects/:id/devtasks/archive-done — never matched (the regex
    // anchored at /api/devtasks/:id). These are classified by shape alone.
    if (method === 'POST') {
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/devtasks\\/archive-done$/.test(path)) return 'archive'
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/devtasks$/.test(path)) return 'create'        // new task
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/sprints$/.test(path)) return 'create'          // new sprint
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/categories$/.test(path)) return 'create'       // new category
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/archives\\/([^\\/?]+)\\/restore$/.test(path)) return 'fulfill'  // restore archived task — reuse the completion ding
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/restore$/.test(path)) return 'fulfill'          // restore archived project
      return null
    }
    if (method === 'DELETE') {
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/archives\\/([^\\/?]+)$/.test(path)) return 'delete'    // delete archived task — reuse the thock
      if (/^\\/api\\/projects\\/([^\\/?]+)\\/categories\\/([^\\/?]+)$/.test(path)) return 'delete'  // delete category
      return null
    }
    return null
  }

  var seam = window.hibanaFetch
  if (typeof seam === 'function') {
    window.hibanaFetch = function (path, opts) {
      var verdict = classify(path, opts)
      var p = seam.call(window, path, opts)
      if (verdict) {
        p.then(function (res) { if (res && res.ok) play(verdict) }, function () { /* a rejected call is silent */ })
      }
      return p
    }
  }
})()
`

// ---------------------------------------------------------------------------
// The v0.1.13 HTML ops — the sound round's script tag. The engine wraps
// window.hibanaFetch, so it must load AFTER desktop-shim.js defines it and
// BEFORE every deferred island script consumes it. The anchor is the shim's
// OWN tag (unique in the head — the login insert rides the same anchor but
// emits a DIFFERENT line, so both ops stay unambiguous; whichever order the
// rounds apply in, this op lands between the shim and the login controller).
// ---------------------------------------------------------------------------
const HTML_AUDIO_OPS = [
  {
    name: 'insert /js/desktop-audio.js after desktop-shim.js (the sound engine wraps the seam the shim just defined)',
    cite: "v0.1.13 (the sound round — the owner ask: 'some modern, futurist and low-key sounds'); the observer must wrap the shim's seam and the login/sync controllers call window.hibanaAudio at runtime",
    anchor: `<script src="/js/desktop-shim.js"></script>`,
    insert: `<script src="/js/desktop-audio.js"></script>`,
  },
]

// ---------------------------------------------------------------------------
// The M4 wake ops — desktop-wake.js (offline-1to1 Phase 1: the auto-sync
// triggers' JS half). The file binds the WebView's OWN `online` + `focus`
// events to the Go SyncWake binding (online → a full round now; focus → a
// full round throttled Go-side ≥30s). It must load after the shim (the
// bridge resolver reads window.go, which the shim's world owns) and next to
// the audio controller — the anchor is the audio tag the op above just
// emitted, unique in the head.
// ---------------------------------------------------------------------------
const HTML_WAKE_OPS = [
  {
    name: 'insert /js/desktop-wake.js after desktop-audio.js (the auto-sync triggers: online + focus → the Go SyncWake binding)',
    cite: 'M4 (offline-1to1 Phase 1 — the audit G10+G11; spec §3.2 items 2-3; the file carries its own resolver, zero deps on any island script)',
    anchor: `<script src="/js/desktop-audio.js"></script>`,
    insert: `<script src="/js/desktop-wake.js"></script>`,
  },
]

// ---------------------------------------------------------------------------
// DESKTOP_WAKE_JS — the auto-sync triggers' JS half (M4 — offline-1to1 Phase
// 1: G10 the reconnect trigger + G11 the focus trigger; §10's six-trigger
// contract is complete with them). Rides ALL SIX island pages (the wake is an
// app-level concern — a user sitting in Notes converges exactly like one on
// the board). The write trigger NEVER crosses this bridge: every Lane B write
// fires the registry's own in-process SetOnWrite hook (main.go wires it to
// the loop's 2s debounce — a burst of edits coalesces there, never per
// keystroke here). Gateway pages carry no desktop JS by design (the F1 trust
// wall, decision 37) — the cadence belt + the wake from any island page
// cover them (RECON §35 records the limitation).
// ---------------------------------------------------------------------------
const DESKTOP_WAKE_JS = `// desktop-wake.js — the auto-sync triggers' JS half (M4 — offline-1to1 Phase
// 1: the reconnect + focus triggers, the two halves of §10's contract that
// were never built; the audit's G10+G11). The WebView's OWN events forward
// through the Go SyncWake binding into the sync loop's wake channel:
//   online → a FULL round the moment the network is back — held outbox and
//            media work converges without a Sync press (the 5-min cadence
//            stays the belt under it);
//   focus  → a full round, THROTTLED GO-SIDE to ≥30s since the last
//            completed round (this file stays stateless — the throttle's
//            clock lives beside the rounds it gates, in the loop, where every
//            round source already converges behind the serializer).
// sync-state.js's own online listener keeps its per-card live-leg resume; the
// two listeners never overlap (this one owns the QUEUE, that one the cards).
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain desktop-sync.js and
  // desktop-theme.js use (all generated + drift-controlled; the duplication
  // is by design: each controller stays independently load-order-proof).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function wake(kind) {
    var m = resolveBoundMethod('SyncWake')
    if (!m) return // not wired (tests / a shell without the loop) — the cadence belt always fires next
    try {
      Promise.resolve(m(kind)).catch(function () { /* best-effort by contract; never a page error */ })
    } catch (e) { /* the bridge's own rejection shapes never break the page */ }
  }

  // G10 — THE RECONNECT TRIGGER: the browser's own online event → a full
  // round now. The event fires once per offline→online transition; a
  // flapping link only costs cheap 304 rounds behind the loop's serializer.
  window.addEventListener('online', function () { wake('online') })

  // G11 — THE FOCUS TRIGGER: the window's own focus event (the native window
  // activating — WebView2 propagates it to the page) → a full round,
  // throttled Go-side.
  window.addEventListener('focus', function () { wake('focus') })
})()
`

// ---------------------------------------------------------------------------
// icon.svg — the ISLAND'S FAVICON (v0.1.2 — the owner ask: "use the Hibana logo as
// fav icon. and app icon"). GENERATED, not copied: the pin's own icon.svg is the old
// H-tile art; these bytes are the traced Hibana logo mark (the h-spark squircle,
// dark tile + white glyph) produced by scripts/make-icons.py — byte-identical to the
// regenerated hibana-source/public/icon.svg so the desktop tab icon and the web
// favicon are the same logo. index.html's <link rel="icon"> (a recorded insert)
// points at it.
// ---------------------------------------------------------------------------
const ICON_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
  <!-- Hibana — the h-spark logo mark (traced from logo-square-light.png by scripts/make-icons.py) -->
  <rect width="512" height="512" rx="101" fill="#191e22"/>
  <path fill-rule="evenodd" d="M391.2 97.9 L392.8 88.8 L387.4 94.1 L382.1 99.4 L372.2 109.3 L366.9 109.3 L366.1 110.1 L360.8 115.4 L355.4 120.8 L345.6 130.7 L340.2 130.7 L339.4 131.4 L329.6 141.3 L324.2 141.3 L323.4 142.1 L313.6 152.0 L308.2 152.0 L302.9 157.3 L304.0 157.3 L298.7 157.3 L286.9 157.3 L281.6 162.7 L282.7 162.7 L277.3 162.7 L272.0 162.7 L254.9 162.7 L264.0 171.8 L264.0 177.1 L269.3 182.4 L269.3 181.3 L269.3 186.7 L269.3 192.0 L269.3 197.3 L269.3 202.7 L269.3 212.2 L270.1 211.4 L264.8 216.8 L259.4 222.1 L249.6 232.0 L250.7 232.0 L245.3 232.0 L240.0 232.0 L234.7 232.0 L229.3 232.0 L217.6 232.0 L212.2 237.3 L213.3 237.3 L201.6 237.3 L200.8 238.1 L190.9 248.0 L187.8 248.0 L184.0 244.2 L184.0 245.3 L184.0 240.0 L184.0 234.7 L184.0 229.3 L184.0 224.0 L184.0 218.7 L184.0 213.3 L184.0 208.0 L184.0 202.7 L184.0 197.3 L184.0 192.0 L184.0 186.7 L184.0 181.3 L184.0 176.0 L184.0 170.7 L184.0 165.3 L184.0 160.0 L184.0 154.7 L184.0 149.3 L184.0 137.6 L177.1 130.7 L176.0 130.7 L170.7 130.7 L165.3 130.7 L160.0 130.7 L154.7 130.7 L149.3 130.7 L144.0 130.7 L138.7 130.7 L126.9 130.7 L120.0 137.6 L120.0 138.7 L120.0 144.0 L120.0 149.3 L120.0 154.7 L120.0 160.0 L120.0 165.3 L120.0 170.7 L120.0 176.0 L120.0 181.3 L120.0 186.7 L120.0 192.0 L120.0 197.3 L120.0 202.7 L120.0 208.0 L120.0 213.3 L120.0 218.7 L120.0 224.0 L120.0 229.3 L120.0 234.7 L120.0 240.0 L120.0 245.3 L120.0 250.7 L120.0 256.0 L120.0 261.3 L120.0 266.7 L120.0 272.0 L120.0 277.3 L120.0 282.7 L120.0 288.0 L120.0 293.3 L120.0 298.7 L120.0 304.0 L120.0 309.3 L120.0 314.7 L120.0 320.0 L120.0 325.3 L120.0 330.7 L120.0 342.4 L125.3 347.8 L125.3 346.7 L125.3 352.0 L125.3 363.8 L130.7 369.1 L130.7 368.0 L130.7 379.8 L131.4 380.6 L136.8 385.9 L142.1 391.2 L147.4 396.6 L158.9 408.0 L164.2 408.0 L169.6 413.3 L170.7 413.3 L184.0 413.3 L184.0 410.7 L184.0 405.3 L184.0 400.0 L184.0 394.7 L184.0 389.3 L184.0 384.0 L184.0 378.7 L184.0 373.3 L184.0 368.0 L184.0 362.7 L184.0 357.3 L184.0 352.0 L184.0 346.7 L184.0 341.3 L184.0 336.0 L184.0 330.7 L184.0 325.3 L184.0 315.8 L189.3 310.4 L189.3 305.1 L188.6 305.9 L198.4 296.0 L203.8 296.0 L204.6 295.2 L214.4 285.3 L213.3 285.3 L218.7 285.3 L224.0 285.3 L229.3 285.3 L234.7 285.3 L240.0 285.3 L245.3 285.3 L254.9 285.3 L260.2 290.7 L265.6 290.7 L264.8 289.9 L270.1 295.2 L275.4 300.6 L285.3 310.4 L285.3 315.8 L290.7 321.1 L290.7 320.0 L290.7 325.3 L290.7 330.7 L290.7 336.0 L290.7 341.3 L290.7 346.7 L290.7 352.0 L290.7 357.3 L290.7 362.7 L290.7 368.0 L290.7 373.3 L290.7 378.7 L290.7 384.0 L290.7 389.3 L290.7 394.7 L290.7 400.0 L290.7 405.3 L290.7 418.7 L293.3 418.7 L298.7 418.7 L304.0 418.7 L309.3 418.7 L314.7 418.7 L320.0 418.7 L325.3 418.7 L330.7 418.7 L336.0 418.7 L341.3 418.7 L353.1 418.7 L360.0 411.8 L360.0 410.7 L360.0 405.3 L360.0 400.0 L360.0 394.7 L360.0 389.3 L360.0 384.0 L360.0 378.7 L360.0 373.3 L360.0 368.0 L360.0 362.7 L360.0 357.3 L360.0 352.0 L360.0 346.7 L360.0 341.3 L360.0 329.6 L354.7 324.2 L354.7 325.3 L354.7 320.0 L354.7 314.7 L354.7 302.9 L349.3 297.6 L349.3 298.7 L349.3 286.9 L348.6 286.1 L338.7 276.2 L338.7 270.9 L337.9 270.1 L332.6 264.8 L327.2 259.4 L315.8 248.0 L310.4 248.0 L305.1 242.7 L299.8 242.7 L294.4 237.3 L289.1 237.3 L283.8 232.0 L278.4 232.0 L275.8 229.3 L278.4 226.7 L283.8 226.7 L289.1 221.3 L288.0 221.3 L293.3 221.3 L298.7 221.3 L304.0 221.3 L309.3 221.3 L318.9 221.3 L324.2 226.7 L325.3 226.7 L334.9 226.7 L340.2 232.0 L345.6 232.0 L344.8 231.2 L349.3 228.2 L349.3 222.9 L348.6 222.1 L338.7 212.2 L338.7 213.3 L338.7 208.0 L338.7 202.7 L338.7 197.3 L338.7 192.0 L338.7 186.7 L338.7 181.3 L338.7 171.8 L344.0 166.4 L344.0 161.1 L343.2 161.9 L354.7 150.4 L354.7 145.1 L353.9 145.9 L365.3 134.4 L365.3 129.1 L364.6 129.9 L369.9 124.6 L381.3 113.1 L381.3 107.8 L380.6 108.6 L385.9 103.2 Z" fill="#f1f2f4"/>
</svg>
`

// ---------------------------------------------------------------------------
// Checksums (guide §3.3.2; WINDOWS-PACKAGING-PLAN §7.4). sha256 of every file under
// dist, relative POSIX paths as keys, sorted, stable formatting — written OUTSIDE dist
// (frontend/island.checksums.json) so dist is purely servable.
// ---------------------------------------------------------------------------
function walkFiles(dir, baseDir) {
  const out = []
  const entries = fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))
  for (const e of entries) {
    const abs = path.join(dir, e.name)
    if (e.isDirectory()) out.push(...walkFiles(abs, baseDir))
    else if (e.isFile()) out.push(path.relative(baseDir, abs).split(path.sep).join('/'))
  }
  return out
}

function hashDist(outDir) {
  const hashes = {}
  for (const rel of walkFiles(outDir, outDir)) {
    hashes[rel] = createHash('sha256').update(fs.readFileSync(path.join(outDir, rel))).digest('hex')
  }
  const sorted = {}
  for (const key of Object.keys(hashes).sort()) sorted[key] = hashes[key]
  return sorted
}

// ---------------------------------------------------------------------------
// Post-sync self-verification (the sync gate — everything must pass or the run fails)
// ---------------------------------------------------------------------------
// M9 (the chrome restoration): the RAIL MOUNTER — hib-init.js's rail role,
// re-owned through the GO bindings (the desktop-logout.js/desktop-theme.js
// precedent; the one desktop-owned ADDITION of the round). Generated BELOW.
// ---------------------------------------------------------------------------
const DESKTOP_NAV_JS = `// desktop-nav.js — the rail mounter (M9, offline-1to1 Phase 4 — the chrome
// restoration, G18/D-07). hib-init.js is STRIPPED on the island (the web
// chrome wiring); this file re-owns its RAIL role through the Go bindings.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json. Loads
// blocking, right after desktop-login.js, BEFORE every deferred island script.
//
// WHAT THIS FILE OWNS:
//   1. The nav partial mount: fetch('/api/nav') — the chrome cache (S15's trio)
//      serves the LAST-KNOWN partial offline; a cold cache answers the honest 503
//      and the mount stays empty (the page's own state, never fabricated). Every
//      [data-nav] host's innerHTML + the aria-busy strip + the i18n re-apply.
//   2. The account chip [data-user]: fetch('/api/auth/me') (the chrome cache —
//      the same offline-serve law) → the avatar + the name; the avatar <img> is a
//      Lane C asset — onerror removes it so the letter tile stands (the web's
//      own fallback is a broken img; the tile is the honest desktop shape).
//      The owner row [data-admin-link] unhides for role === 'owner' (the S90
//      fidelity — the row's /admin.html stays the blocked page, D-08).
//   3. The attention badge: fetch('/api/notifications') (the chrome cache) →
//      {count, notifications} → the urgent/warning/info severities derived
//      client-side (the counts=1 twin) → the chip's corner pill + the menu
//      row's pill + the smart deep-link, hib-init's own paint carried over.
//   4. [data-logout]: the Go Logout binding → location.reload() (the
//      desktop-logout.js flow's twin, NO confirm — the web rail's own contract;
//      the reload re-serves with data-desktop-authed="false" → the login gate).
//   5. [data-cmdk-open]: window.hibanaCmdK.open() — command-palette.js's own
//      API (the search button's contract).
//   6. The rail's current-page marking (aria-current — hib-init's norm twin).
// [data-theme-toggle] is deliberately NOT wired here: desktop-theme.js's
// delegated law owns every [data-theme-toggle] + .theme-floater surface; the
// icon paints through app.js's own paintThemeButton (the kept web shell).
(function () {
  'use strict'

  // The bridge resolver — the same defensive chain every desktop-owned
  // controller uses (all generated + drift-controlled; the duplication is
  // by design: each controller stays independently load-order-proof).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  var t = function (key, fb) {
    try {
      var v = window.hibanaI18n && window.hibanaI18n.t ? window.hibanaI18n.t(key) : null
      return (v && v !== key) ? v : fb
    } catch (e) { return fb }
  }
  var isFA = function () {
    try {
      return (window.hibanaI18n && window.hibanaI18n.lang && window.hibanaI18n.lang()) === 'fa' || document.documentElement.lang === 'fa'
    } catch (e) { return false }
  }
  var faNum = function (v) { return String(v).replace(/[0-9]/g, function (d) { return '۰۱۲۳۴۵۶۷۸۹'[+d] }) }
  var pillText = function (n) { return n > 99 ? '99+' : (isFA() ? faNum(n) : String(n)) }

  function applyI18n() {
    try { if (window.hibanaI18n && typeof window.hibanaI18n.apply === 'function') window.hibanaI18n.apply() } catch (e) {}
  }
  function paintThemeIcons() {
    // app.js's paintThemeButton (the kept web shell) paints [data-theme-toggle]
    // with the live look; guarded for the pre-i18n moment.
    try { if (window.hibana && typeof window.hibana.paintThemeButton === 'function') window.hibana.paintThemeButton() } catch (e) {}
  }

  // ---- the badge (hib-init's wireNotifBadge paint, the counts derived from the
  //      full list the chrome cache serves — the ?counts=1 twin's shape) -------
  function paintBadge(count, urgent, warning) {
    var sev = urgent > 0 ? 'urgent' : warning > 0 ? 'warning' : 'info'
    var chip = document.querySelector('.rail-user-chip')
    if (chip) {
      var badge = chip.querySelector('.chip-notif-badge')
      if (count > 0) {
        if (!badge) {
          badge = document.createElement('span')
          badge.className = 'chip-notif-badge'
          badge.setAttribute('aria-hidden', 'true')
          chip.appendChild(badge)
        }
        badge.className = 'chip-notif-badge chip-notif-' + sev
        badge.textContent = pillText(count)
      } else if (badge) badge.remove()
      var base = t('nav.accountHint', 'Account menu')
      chip.setAttribute('aria-label', count > 0
        ? t('notif.needsAttention', '{n} needing attention').split('{n}').join(pillText(count)) + ' — ' + base
        : base)
    }
    var row = document.querySelector('.user-menu-item[data-notif-row]')
    if (row) {
      var pill = row.querySelector('.menu-count-pill')
      if (count > 0) {
        if (!pill) {
          pill = document.createElement('span')
          pill.className = 'menu-count-pill'
          pill.setAttribute('aria-hidden', 'true')
          row.appendChild(pill)
        }
        pill.className = 'menu-count-pill menu-count-' + sev
        pill.textContent = pillText(count)
      } else if (pill) pill.remove()
      row.setAttribute('href', count > 0 ? ('/notifications.html#' + sev) : '/notifications.html')
    }
  }

  function fetchNotifCounts() {
    fetch('/api/notifications', { credentials: 'same-origin' }).then(function (r) {
      return r.ok ? r.json() : null
    }).then(function (d) {
      if (!d || typeof d.count !== 'number') return
      var urgent = 0, warning = 0
      var list = Array.isArray(d.notifications) ? d.notifications : []
      for (var i = 0; i < list.length; i++) {
        if (list[i] && list[i].severity === 'urgent') urgent++
        else if (list[i] && list[i].severity === 'warning') warning++
      }
      paintBadge(d.count, urgent, warning)
    }).catch(function () { /* the chrome cache's own failure is the page's truth */ })
  }

  // ---- the account chip (the me chrome cache — the avatar + name + role) -------
  function fillUser() {
    fetch('/api/auth/me', { credentials: 'same-origin' }).then(function (r) {
      return r.ok ? r.json() : null
    }).then(function (body) {
      if (!body || !body.user) return
      var u = body.user
      if (u.role === 'owner') {
        document.querySelectorAll('[data-admin-link], [data-owner-tools]').forEach(function (el) { el.hidden = false })
      }
      var userEl = document.querySelector('[data-user]')
      if (!userEl) return
      var name = u.username || u.email || ''
      userEl.textContent = ''
      var avatar = document.createElement('span')
      avatar.className = 'avatar'
      if (u.avatar_path) {
        // M40/S2 (the identity caching law): version-stamped by the stored
        // path's basename — every upload writes a NEW path, so a fresh upload
        // still shows on the next render while the WebView2 cache holds each
        // generation (the Date.now() stamp retired: it forced a fresh
        // localnode→wire fetch on EVERY page load).
        var v = u.avatar_path.split('/').pop() || ''
        var img = document.createElement('img')
        img.src = /^[A-Za-z0-9._-]+$/.test(v) ? '/api/settings/avatar/file?v=' + v : '/api/settings/avatar/file'
        img.alt = ''
        img.decoding = 'async'
        img.onerror = function () { if (img.parentNode) img.parentNode.removeChild(img) }
        avatar.appendChild(img)
      } else {
        avatar.textContent = (name[0] || '?').toUpperCase()
      }
      var label = document.createElement('span')
      label.className = 'user-name'
      label.textContent = name
      userEl.appendChild(avatar)
      userEl.appendChild(label)
    }).catch(function () { /* offline + cold cache: the chip stays minimal */ })
  }

  // ---- the current-page marking (hib-init's norm twin) -------------------------
  function markCurrent() {
    var norm = function (p) {
      var b = p && p.indexOf('.html') === p.length - 5 ? p.slice(0, -5) : (p || '')
      if (b === '/app' || b === '/dashboard') return '/dashboard'
      if (b === '/project') return '/projects'
      if (b === '/sadhana') return '/to-do-list'
      return b
    }
    var here = norm(location.pathname)
    document.querySelectorAll('.rail .rail-primary a').forEach(function (a) {
      if (norm(a.getAttribute('href') || '') === here) a.setAttribute('aria-current', 'page')
    })
  }

  // ---- the rail wiring (the partial is in the DOM now) --------------------------
  function wireRail() {
    document.querySelectorAll('[data-logout]').forEach(function (b) {
      b.addEventListener('click', function (e) {
        e.preventDefault()
        var logout = resolveBoundMethod('Logout')
        if (!logout) return
        Promise.resolve(logout()).then(function () { window.location.reload() }).catch(function () {})
      })
    })
    document.querySelectorAll('[data-cmdk-open]').forEach(function (b) {
      b.addEventListener('click', function (e) {
        e.preventDefault()
        if (window.hibanaCmdK && typeof window.hibanaCmdK.open === 'function') window.hibanaCmdK.open()
      })
    })
    paintThemeIcons()
    markCurrent()
    fetchNotifCounts()
  }

  // ---- the mount ----------------------------------------------------------------
  function mount() {
    var hosts = document.querySelectorAll('[data-nav]')
    if (!hosts.length) return
    fetch('/api/nav', { credentials: 'same-origin' }).then(function (r) {
      if (!r.ok) return null
      return r.text()
    }).then(function (html) {
      if (!html) return
      hosts.forEach(function (m) {
        m.innerHTML = html
        m.removeAttribute('aria-busy')
      })
      applyI18n()
      wireRail()
      fillUser()
    }).catch(function () { /* the chrome cache's own failure is the page's truth */ })
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function () { mount(); paintThemeIcons() }, { once: true })
  } else {
    mount()
    paintThemeIcons()
  }
  // The rail can land after i18n.js's own apply (a slow cache read): re-apply
  // once more after the whole page settles — idempotent, cheap, drift-proof.
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', applyI18n, { once: true })
  } else {
    applyI18n()
  }
})()
`

// ---------------------------------------------------------------------------
// M11 (the M9b embeds round): DESKTOP_TOUR_JS — the first-run tour's DESKTOP
// VARIANT (decision 140's execution). The web's tour.js (v8) is a
// dashboard-page surface (carried only by dashboard.html); the M9 D-07 gate
// recorded: "a desktop variant can be authored against the real page — the
// web's coachmarks vs the desktop's own surfaces". THE VARIANT: the web's
// walk rides VERBATIM (the same 13 steps — the rail + every icon's panel +
// the FAB + the account + the theme: every anchor EXISTS on the island page
// now that the chrome + the rail mount are live), plus TWO desktop-only
// steps (the tray + the global capture hotkeys — surfaces the web never
// shows) with the desktop files' own inline EN/FA pair law. The counter
// animation rides verbatim. The account-age gate's /api/auth/me fetch goes
// through the router to the CHROME CACHE (offline-safe — the me row's
// created_at is the cached chrome's own). The path gate keeps the island's
// own /dashboard.html arm. The TOUR_KEY keeps the web's own key (one
// profile-first flag for both worlds — a web user who completed the tour is
// never re-coached by the desktop on the same profile).
const DESKTOP_TOUR_JS = `// desktop-tour.js — the first-run tour's DESKTOP VARIANT (M11 / M9b, decision 140).
// The web tour's walk (the rail + panels + FAB + account + theme — every anchor
// live on the island dashboard) + the desktop's own two steps (the tray + the
// global capture hotkeys). Zero deps, zero DB, progressive enhancement.

;(() => {
  const _t = (k, f) => window.hibanaI18n?.t(k) || f
  // The desktop steps' own pair helper (the desktop-owned files' law — the
  // web dictionaries never grew desktop keys; a web-side tour key bump rides
  // the shared-feature law + a re-pin, never a hand-edit here).
  const _lang = () => (window.hibanaI18n?.lang?.() || 'en')
  const _dt = (en, fa) => (_lang() === 'fa' ? fa : en)
  const TOUR_KEY = 'hibana-tour-done'

  // ---- Dashboard counter animation (the web round's own, verbatim) ------------
  function animateCounters() {
    const lang = _lang()
    const faDig = (s) => String(s).replace(/\\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[+d])
    document.querySelectorAll('.stat-count').forEach((el) => {
      const raw = el.textContent.trim()
      const target = parseInt(String(raw).replace(/[^\\d۰-۹]/g, ''), 10)
      if (isNaN(target) || target === 0) return
      const duration = 600
      const start = performance.now()
      const isFa = lang === 'fa'
      el.classList.add('counting')
      function tick(now) {
        const t = Math.min(1, (now - start) / duration)
        const eased = 1 - Math.pow(1 - t, 3)
        const val = Math.round(target * eased)
        el.textContent = isFa ? faDig(String(val)) : String(val)
        if (t < 1) requestAnimationFrame(tick)
        else el.classList.remove('counting')
      }
      requestAnimationFrame(tick)
    })
  }

  document.addEventListener('htmx:afterSwap', (e) => {
    if (e.target?.id === 'dash' || e.detail?.target?.id === 'dash') {
      setTimeout(animateCounters, 50)
    }
  })
  document.addEventListener('DOMContentLoaded', () => {
    setTimeout(() => { if (document.querySelector('.stat-count')) animateCounters() }, 800)
  })

  // ---- Onboarding tour: the desktop variant ---------------------------------
  function shouldShowTour() {
    try { return !localStorage.getItem(TOUR_KEY) } catch { return false }
  }
  function markTourDone() {
    try { localStorage.setItem(TOUR_KEY, '1') } catch {}
  }

  const railIcon = (panel) => () => {
    const el = document.querySelector('.rail .rail-btn[data-rail-panel="' + panel + '"]')
    return el && el.getBoundingClientRect().width > 0 ? el : null
  }
  const STEPS = [
    {
      target: () => null,
      title: () => _t('tour.welcome', 'Welcome to Hibana'),
      body: () => _t('tour.welcomeBody', 'A two-minute walk through the places you\\u2019ll live in \\u2014 the rail on the left, the panel each icon opens, and capture everywhere. Skip anytime.'),
    },
    {
      target: () => {
        const el = document.querySelector('nav.rail')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.rail', 'The navigation rail'),
      body: () => _t('tour.railBody', 'Every section sits on this rail \\u2014 one icon and label per destination. The filled square marks where you are; clicking an icon opens its list panel beside the rail.'),
    },
    {
      target: () => {
        const el = document.querySelector('.rail-search')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.search', 'Search & commands'),
      body: () => _t('tour.searchBody', 'Click here \\u2014 or press Ctrl+K (\\u2318K) anywhere \\u2014 to search every project, note and task, and jump straight to it.'),
    },
    {
      target: railIcon('dashboard'),
      title: () => _t('tour.dash', 'Dashboard'),
      body: () => _t('tour.dashBody', 'Your day at a glance: continue where you left off, today\\u2019s to-dos, and live stats for every active project.'),
    },
    {
      target: railIcon('todo'),
      title: () => _t('tour.todo', 'To-do list'),
      body: () => _t('tour.todoBody', 'A four-box board for your life areas \\u2014 rename the boxes (Personal Life, Finance\\u2026). The panel beside this icon lists every task under its box.'),
    },
    {
      target: railIcon('projects'),
      title: () => _t('tour.projects', 'Projects'),
      body: () => _t('tour.projectsBody', 'Each project carries a progress board, sprints, files and history. Open one from this icon\\u2019s panel.'),
    },
    {
      target: railIcon('sparks'),
      title: () => _t('tour.ideas', 'Ideas'),
      body: () => _t('tour.ideasBody', 'The spark shelf: capture first, file into folders later. The panel groups your ideas under their folders.'),
    },
    {
      target: railIcon('notes'),
      title: () => _t('tour.notes', 'Notes'),
      body: () => _t('tour.notesBody', 'The long-form vault \\u2014 folders, markdown, checklists, code blocks and the AI wand.'),
    },
    {
      target: railIcon('calendar'),
      title: () => _t('tour.calendar', 'Calendar'),
      body: () => _t('tour.calendarBody', 'Deadlines from projects and to-dos in one month view. Farsi users get the Jalali calendar throughout.'),
    },
    {
      target: () => document.querySelector('.fab[data-fab-toggle]') || document.querySelector('.fab-stack'),
      title: () => _t('tour.fab', 'Quick capture'),
      body: () => _t('tour.fabBody', 'The + button captures a new task, idea or note in seconds \\u2014 from any page. Ctrl+N works too.'),
    },
    // ---- THE DESKTOP'S OWN STEPS (decision 140's ask: the desktop's surfaces) --
    // No DOM anchor can exist for either (the tray + the OS-level hotkeys live
    // OUTSIDE the WebView) — both ride the centered-card branch.
    {
      target: () => null,
      title: () => _dt('Hibana lives in your tray', 'هیبانا در سینی ویندوز'),
      body: () => _dt('The tray icon keeps Hibana one click away: quick capture, Sync now, and quit \\u2014 even when the window is closed.',
                      'آیکن سینی، هیبانا را همیشه در دسترس نگه می‌دارد: ثبت سریع، همگام‌سازی و خروج \\u2014 حتی وقتی پنجره بسته است.'),
    },
    {
      target: () => null,
      title: () => _dt('Capture from anywhere', 'ثبت از هر جای ویندوز'),
      body: () => _dt('Ctrl+Alt+H captures a new idea and Ctrl+Alt+N a sticky note \\u2014 from ANY app in Windows, offline first. Both hotkeys are editable in Settings \\u2192 Hotkeys.',
                      'با Ctrl+Alt+H ایدهٔ جدید و با Ctrl+Alt+N یادداشت چسبان ثبت کنید \\u2014 از هر برنامه‌ای در ویندوز، اول آفلاین. هر دو کلید در تنظیمات \\u2192 کلیدهای میان‌بر قابل تغییرند.'),
    },
    {
      target: () => {
        const el = document.querySelector('.rail-user-chip') || document.querySelector('[data-user]')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.account', 'Your account'),
      body: () => _t('tour.accountBody', 'Hover your avatar for notifications, reports, the gallery, Notebook, and Settings \\u2014 language and theme live in Settings.'),
    },
    {
      target: () => {
        const t = document.querySelector('[data-theme-toggle]')
        return t && t.getBoundingClientRect().width > 0 ? t : null
      },
      title: () => _t('tour.theme', 'Light / dark'),
      body: () => _t('tour.themeBody', 'One click switches between light and Claude dark. On mobile the toggle lives in the More (\\u22EF) menu.'),
    },
    {
      target: () => null,
      title: () => _t('tour.done', 'You\\u2019re all set'),
      body: () => _t('tour.doneBody', 'Press ? anytime for every keyboard shortcut \\u2014 and replay this tour from the Help icon at the bottom of the rail.'),
    },
  ]

  let tourEl = null
  let stepIdx = 0
  let tourRaf = 0

  const placeCardBeside = (cardEl, target) => {
    const M = 12
    const vw = window.innerWidth
    const vh = window.innerHeight
    const r = target.getBoundingClientRect()
    cardEl.style.transform = ''
    cardEl.style.maxWidth = Math.min(340, vw - 2 * M) + 'px'
    cardEl.style.maxHeight = (vh - 2 * M) + 'px'
    cardEl.style.overflowY = 'auto'
    const cw = cardEl.offsetWidth
    const ch = cardEl.offsetHeight
    let left
    if (r.width <= 96 && r.right < vw * 0.35 && r.right + 14 + cw <= vw - M) {
      left = r.right + 14
    } else {
      left = Math.min(Math.max(r.left + r.width / 2 - cw / 2, M), Math.max(M, vw - cw - M))
    }
    let top
    if (r.bottom + 12 + ch <= vh - M) top = r.bottom + 12
    else if (r.top - 12 - ch >= M) top = r.top - 12 - ch
    else top = Math.max(M, Math.min(r.bottom + 12, vh - ch - M))
    cardEl.style.left = left + 'px'
    cardEl.style.top = top + 'px'
    cardEl.style.bottom = 'auto'
    cardEl.style.width = ''
  }

  const placeCardCentered = (cardEl) => {
    cardEl.style.left = '50%'
    cardEl.style.top = '50%'
    cardEl.style.bottom = 'auto'
    cardEl.style.transform = 'translate(-50%, -50%)'
    cardEl.style.width = Math.min(360, window.innerWidth - 24) + 'px'
    cardEl.style.maxWidth = Math.min(380, window.innerWidth - 24) + 'px'
    cardEl.style.maxHeight = (window.innerHeight - 24) + 'px'
    cardEl.style.overflowY = 'auto'
  }

  const scheduleTourRender = () => {
    if (tourRaf || !tourEl) return
    tourRaf = requestAnimationFrame(() => { tourRaf = 0; if (tourEl) renderStep() })
  }

  function startTour() {
    if (tourEl) return
    stepIdx = 0
    tourEl = document.createElement('div')
    tourEl.className = 'tour-overlay'
    tourEl.innerHTML =
      '<div class="tour-card" role="dialog" aria-labelledby="tour-title">' +
        '<h3 id="tour-title" class="tour-title"></h3>' +
        '<p class="tour-body"></p>' +
        '<div class="tour-progress"></div>' +
        '<div class="tour-actions">' +
          '<button type="button" class="ghost small tour-skip">' + _t('tour.skip', 'Skip') + '</button>' +
          '<span class="tour-spacer"></span>' +
          '<button type="button" class="ghost small tour-prev" hidden>' + _t('tour.prev', 'Back') + '</button>' +
          '<button type="button" class="tour-next"></button>' +
        '</div>' +
      '</div>'
    document.body.appendChild(tourEl)
    tourEl.querySelector('.tour-skip').addEventListener('click', endTour)
    tourEl.querySelector('.tour-prev').addEventListener('click', () => { if (stepIdx > 0) { stepIdx--; renderStep() } })
    tourEl.querySelector('.tour-next').addEventListener('click', nextStep)
    tourEl.addEventListener('click', (e) => { if (e.target === tourEl) endTour() })
    tourEl.querySelector('.tour-card').addEventListener('click', (e) => {
      const dot = e.target.closest('.tour-dot')
      if (!dot || !tourEl) return
      const i = Number(dot.dataset.step)
      if (Number.isInteger(i) && i >= 0 && i < STEPS.length && i !== stepIdx) { stepIdx = i; renderStep() }
    })
    document.addEventListener('keydown', tourKeyHandler)
    window.addEventListener('resize', scheduleTourRender)
    window.addEventListener('scroll', scheduleTourRender, { passive: true, capture: true })
    renderStep()
  }

  function tourKeyHandler(e) {
    if (e.key === 'Escape') { e.preventDefault(); endTour() }
    else if (e.key === 'ArrowRight') { e.preventDefault(); nextStep() }
    else if (e.key === 'ArrowLeft') { e.preventDefault(); if (stepIdx > 0) { stepIdx--; renderStep() } }
  }

  function nextStep() {
    if (stepIdx < STEPS.length - 1) { stepIdx++; renderStep() }
    else endTour()
  }

  function renderStep() {
    if (!tourEl) return
    const step = STEPS[stepIdx]
    const card = tourEl.querySelector('.tour-card')
    card.querySelector('.tour-title').textContent = step.title()
    card.querySelector('.tour-body').textContent = step.body()
    const next = card.querySelector('.tour-next')
    next.textContent = stepIdx < STEPS.length - 1 ? _t('tour.next', 'Next') : _t('tour.done', 'Done')
    card.querySelector('.tour-prev').hidden = stepIdx === 0
    card.querySelector('.tour-progress').innerHTML = STEPS.map((_, i) =>
      '<button type="button" class="tour-dot ' + (i === stepIdx ? 'active' : '') + '" data-step="' + i + '" ' +
      (i === stepIdx ? 'aria-current="step"' : '') + ' aria-label="' + _t('tour.step', 'Step') + ' ' + (i + 1) + '"></button>').join('')
    const target = step.target()
    if (target && target.getBoundingClientRect && target.getBoundingClientRect().width > 0 && target.getBoundingClientRect().height > 0) {
      const r = target.getBoundingClientRect()
      tourEl.style.setProperty('--tour-highlight', 'inset 0 0 0 9999px rgb(0 0 0 / 0.55)')
      const cardEl = tourEl.querySelector('.tour-card')
      placeCardBeside(cardEl, target)
      target.classList.add('tour-target')
      STEPS.forEach((s) => { const t = s.target(); if (t && t !== target) t.classList.remove('tour-target') })
      void r
    } else {
      const cardEl = tourEl.querySelector('.tour-card')
      placeCardCentered(cardEl)
      STEPS.forEach((s) => { const t = s.target(); if (t) t.classList.remove('tour-target') })
    }
  }

  function endTour() {
    if (!tourEl) return
    markTourDone()
    STEPS.forEach((s) => { const t = s.target(); if (t) t.classList.remove('tour-target') })
    document.removeEventListener('keydown', tourKeyHandler)
    window.removeEventListener('resize', scheduleTourRender)
    window.removeEventListener('scroll', scheduleTourRender, true)
    if (tourRaf) { cancelAnimationFrame(tourRaf); tourRaf = 0 }
    tourEl.remove()
    tourEl = null
  }

  // Trigger on dashboard load (first time only). The island serves the page at
  // /dashboard.html — one of the web gate's own arms. THE M31/S3 HOME FLIP:
  // the app's own boot is "/" now (laneA.go's dispatch points the root at the
  // dashboard doc), so the path gate gains it — the first-run walk fires at
  // the app's boot exactly like the web's own home fires it.
  document.addEventListener('DOMContentLoaded', () => {
    if (!shouldShowTour()) return
    const p = location.pathname
    if (p !== '/' && p !== '/app' && p !== '/dashboard.html' && p !== '/dashboard') return
    // The AUTHED gate (the M11 refinement): the tour is the AUTHED first-run
    // walk — an unauthed boot's subject is the login gate (the overlay would
    // paint over the card at +1200ms, the wrong first impression). The stamp
    // is the serve-time truth (InjectShellState — one frame, zero JS).
    if (document.documentElement.getAttribute('data-desktop-authed') !== 'true') return
    // The account-age gate rides the CHROME CACHE (the router's /api/auth/me
    // arm answers offline from the me row's cache — the desktop's own law).
    fetch('/api/auth/me', { credentials: 'same-origin' })
      .then((r) => (r.ok ? r.json() : null))
      .then((body) => {
        if (location.pathname !== p) return
        const created = body?.user?.created_at
        if (created && Date.now() - new Date(created).getTime() > 14 * 24 * 3600 * 1000) {
          markTourDone()
          return
        }
        armTour(p)
      })
      .catch(() => armTour(p))
  })

  function armTour(p) {
    setTimeout(() => {
      if (location.pathname !== p) return
      if (document.querySelector('[data-fab-toggle]') || document.querySelector('.fab-stack')) {
        startTour()
      }
    }, 1200)
  }

  window.hibanaTour = { start: startTour, reset: () => { try { localStorage.removeItem(TOUR_KEY) } catch {} } }
})()
`

// ---------------------------------------------------------------------------

// readDistText reads one verbatim-copied island file back off disk (the S248
// feature markers live in files that ride blobs, not the patchable fileMap).
function readDistText(outDir, rel) {
  try {
    return fs.readFileSync(path.join(outDir, rel), 'utf8')
  } catch {
    return ''
  }
}

function verifyDist(outDir, fileMap, src) {
  const problems = []
  const devboard = fileMap['js/devboard.js']
  const boardPage = fileMap['js/board-page.js']
  const indexHtml = fileMap['index.html']
  const sprintHtml = fileMap['sprint.html'] || ''
  // S256: devboard.css's bytes live INSIDE css/board-bundle.css now (the 16th of
  // 19 parts); every devboard marker check reads the bundle.
  const devboardCss = fileMap['css/board-bundle.css'] || ''

  // (1z) THE UI-REDESIGN ISLAND SET (hibana-kanban-ui-redesign-handoff @ 073bb95 —
  // the base round aee9acf + the S230 completion): the empty-state illustrations
  // MUST ship (a missing PNG = a broken image in every empty lane), the copied
  // board-page.js must carry the redesign's renderers (the per-lane empty states,
  // the ⋯ column menus, the helper hint, the emptied #db-counts), and the copied
  // devboard.css must carry the completion's additions (the neutral canvas, the
  // lane-only scroll scope, the full-height flex chain, the legible hint ink,
  // the dark-theme art lift) — a source-side drift on any of these fails here
  // before it can ship as a silent visual regression.
  for (const icon of EMPTY_STATE_ICONS) {
    if (!fs.existsSync(path.join(outDir, icon))) problems.push(icon + ': missing from dist (the empty lanes would show broken images)')
  }
  for (const marker of ['pd-empty', 'data-db-col-menu', 'db-hint', "countsEl.hidden = true"]) {
    if (!boardPage.includes(marker)) problems.push('js/board-page.js: the UI-redesign marker missing: "' + marker + '"')
  }
  for (const marker of ['main.board-shell .db-frame > .db-board', '.pd-empty-icon', '.db-col-menu', '.db-hint', 'data-theme="claude-dark"] .pd-empty-icon']) {
    if (!devboardCss.includes(marker)) problems.push('css/board-bundle.css: the UI-redesign marker missing (inside the devboard part): "' + marker + '"')
  }

  // (1) the seam took, exactly (guide §4.1: 7 fetch sites + 2 XHR in devboard; 3 in
  // board-page). UI-redesign: 7 fetch sites = the original 6 + S211's create-label
  // POST /api/tags (re-recorded in SEAM_PATCHES above). S258 (FE-11): board-page.js
  // DROPS one site — the clear-done DELETE fan-out retired ("Clear done" rides ONE
  // bulk POST …/devtasks/clear-done through B().api() = the devboard choke point),
  // so 4 → 3. The count is the tripwire: a new fetch() in devboard.js that isn't
  // covered by a seam patch fails BOTH this count AND the bare-fetch check below.
  const count = (s, needle) => s.split(needle).length - 1
  if (count(devboard, 'window.hibanaFetch(') !== 7) problems.push('devboard.js: expected 7 window.hibanaFetch( sites, found ' + count(devboard, 'window.hibanaFetch('))
  if (count(devboard, 'window.hibanaXHR(') !== 2) problems.push('devboard.js: expected 2 window.hibanaXHR( sites, found ' + count(devboard, 'window.hibanaXHR('))
  if (count(devboard, 'new XMLHttpRequest(') !== 0) problems.push('devboard.js: ' + count(devboard, 'new XMLHttpRequest(') + ' bare new XMLHttpRequest( remain')
  if (count(boardPage, 'window.hibanaFetch(') !== 3) problems.push('board-page.js: expected 3 window.hibanaFetch( sites (S258/FE-11 retired the fan-out), found ' + count(boardPage, 'window.hibanaFetch('))
  const bareFetchRe = /\bfetch\(/g
  if ((devboard.match(bareFetchRe) || []).length !== 0) problems.push('devboard.js: bare fetch( calls remain')
  if ((boardPage.match(bareFetchRe) || []).length !== 0) problems.push('board-page.js: bare fetch( calls remain')

  // (1e) THE S258 UI/UX-POLISH ROUND (audit remediation Phase 7 @ 2f3aac14): the
  // island must carry the round's five findings. FE-6: devboard.js's editor wires
  // the shared trap (modalTrap) + the shim owns + exports focusTrap and wires it
  // into its confirm (the supersede release + the close restore). FE-9: the sprint
  // page's renderFilterStrip + the #sp-filter-strip Clear. FE-11: the board's
  // "Clear done" rides the bulk endpoint through the choke point (NO per-task
  // fan-out remains). FE-17: the sprint sidebar harvest (openCats/quickVals).
  // FE-18: the ⋯ menu's Move-to submenu (data-db-move-menu + the lane rows) + the
  // renderColumn menu re-arm. The styles ride the bundle's devboard part.
  if (!devboard.includes('modalTrap')) problems.push('js/devboard.js: the FE-6 editor focus-trap wiring (modalTrap) is missing')
  if (!boardPage.includes('data-db-move-menu')) problems.push('js/board-page.js: the FE-18 Move-to submenu parent row is missing')
  if (!boardPage.includes('data-db-move-to')) problems.push('js/board-page.js: the FE-18 lane rows are missing')
  if (!boardPage.includes("'/api/projects/' + projectId + '/devtasks/clear-done'")) problems.push('js/board-page.js: the FE-11 bulk clear-done ride is missing')
  if (boardPage.includes('Promise.all(ids.map')) problems.push('js/board-page.js: the retired FE-11 per-task DELETE fan-out is still present')
  // (sprint-page.js is a VERBATIM blob copy — read it from dist like due-control.js)
  const sprintPage = readDistText(outDir, 'js/sprint-page.js')
  if (!sprintPage.includes('renderFilterStrip')) problems.push('js/sprint-page.js: the FE-9 filter strip renderer is missing')
  if (!sprintPage.includes('data-sp-filter-clear')) problems.push('js/sprint-page.js: the FE-9 Clear chip is missing')
  if (!sprintPage.includes('quickVals')) problems.push('js/sprint-page.js: the FE-17 quick-add draft harvest is missing')
  if (!devboardCss.includes('.sp-filter-strip')) problems.push('css/board-bundle.css: the FE-9 strip styles are missing (inside the devboard part)')
  if (!devboardCss.includes('.db-move-submenu')) problems.push('css/board-bundle.css: the FE-18 submenu styles are missing (inside the devboard part)')

  // (1f) THE S260 TAG-MERGE MICRO-FIX (the S259 finding @ ea549418): the editor's
  // immediate tag add/remove on an EXISTING task merges into state.tasks[].tags
  // beside the editor draft (push the returned id / splice-filter on remove), so
  // Phase 3's post-save repaint paints the card chip in the same beat. Exactly 2
  // stTask = findTask merges (the add + the remove twin) must ride the island.
  if (count(devboard, 'stTask = findTask') !== 2) problems.push('js/devboard.js: expected exactly 2 stTask = findTask merges (the S260 tag-merge fix — add + remove), found ' + count(devboard, 'stTask = findTask'))

  // (1b) THE v0.1.15 UPLOAD BRIDGE (the owner's dogfood: "it doesn't show
  // whether it was successful or not"): the XHR proxy must call the bound
  // Upload with the callID FIRST (the progress events are addressed by id —
  // parallel uploads share one path), register in the live map, and route the
  // hibana:upload-progress events to upload.onprogress with the standard
  // ProgressEvent shape (lengthComputable + loaded/total).
  const shimJs = fileMap['js/desktop-shim.js'] || ''
  if (!shimJs.includes("resolveBoundMethod('Upload')")) problems.push('js/desktop-shim.js: the XHR upload proxy must resolve the Go Upload binding at SEND time')
  if (!shimJs.includes('bridge(self._id, self._method')) problems.push('js/desktop-shim.js: the Upload call must carry the callID (progress correlation key) first')
  if (!shimJs.includes("EventsOn('hibana:upload-progress'")) problems.push('js/desktop-shim.js: the hibana:upload-progress listener is missing')
  if (!shimJs.includes('lengthComputable: true')) problems.push('js/desktop-shim.js: the synthetic progress event must be lengthComputable (the uploader gates on it)')

  // (1g) THE S17b ISLAND MIGRATION (spec §6.2's own retirement — the hibanaFetch
  // FETCH dispatch): the transport is a REAL same-origin fetch() through the asset
  // chain (the router is the asset-server's Handler fallback), the bridge's Request
  // dispatch RETIRED. The tripwires: the real dispatch + the buffered body + the
  // forwarded signal/cache, the RETIRED bridge call (resolveBoundMethod('Request')
  // must be gone — the XHR proxy's Upload use is the resolver's one remaining
  // consumer), and the kept pre-check + response shape (the documented etag
  // divergence: the header reads the REAL response, null when Lane C strips it).
  if (!shimJs.includes('const res = await fetch(path, init)')) problems.push('js/desktop-shim.js: hibanaFetch must ride a REAL same-origin fetch (the S17b island migration — spec §6.2)')
  if (!shimJs.includes('const text = await res.text()')) problems.push('js/desktop-shim.js: the response body must be buffered once (json()/text() stay multi-call — the bridge shape)')
  if (!shimJs.includes('init.signal = opts.signal')) problems.push('js/desktop-shim.js: opts.signal must forward to the real fetch (the web abort/retry semantics are the real contract since S17b)')
  if (!shimJs.includes("init.cache = opts.cache")) problems.push('js/desktop-shim.js: opts.cache must forward to the real fetch (the callers\' always-fresh contract)')
  if (shimJs.includes("resolveBoundMethod('Request')")) problems.push('js/desktop-shim.js: the bridge Request dispatch must be RETIRED (S17b — the island rides the router\'s HTTP path)')
  if (shimJs.includes('HibanaBridgeNotWired')) problems.push('js/desktop-shim.js: the fetch path has no bridge — the HibanaBridgeNotWired error class is gone (S17b)')
  if (!shimJs.includes("ab.name = 'AbortError'")) problems.push('js/desktop-shim.js: the already-aborted pre-check must keep the exact AbortError shape')
  if (!shimJs.includes('json: async () => JSON.parse(text)')) problems.push('js/desktop-shim.js: the fetch-shaped response contract must stay ({ok, status, headers.get(etag), json(), text()})')

  // (1c) THE S232 CONFIRM MODAL (the round's desktop-owned addition): the shim must
  // OWN window.hibana.confirm — the island's five S210 call sites (devboard.js's
  // task-editor delete + label merge + the new label delete, board-page.js's
  // archive-done/clear-done) depend on it, and the web's app.js that owns it on the
  // web is stripped by §3.2. Without it every confirm await threw "not a function"
  // and the action died silently.
  if (!shimJs.includes('window.hibana = { toast: toast, confirm: confirm, focusTrap: focusTrap }')) problems.push('js/desktop-shim.js: window.hibana must carry the confirm + focusTrap implementations (S232 + S258)')
  if (!shimJs.includes('function focusTrap(overlay, opts)')) problems.push('js/desktop-shim.js: the S258 focusTrap port is missing')
  if (!shimJs.includes('overlay._releaseTrap = releaseTrap')) problems.push('js/desktop-shim.js: the confirm modal must wire the focus trap (S258/FE-6)')
  if (!shimJs.includes('the superseded opener gets its focus back too')) problems.push('js/desktop-shim.js: the confirm supersede path must release the trap (S258/FE-6)')
  if (!shimJs.includes('data-hib-confirm="ok"') || !shimJs.includes('data-hib-confirm="cancel"')) problems.push('js/desktop-shim.js: the confirm modal actions are missing')
  if (!shimJs.includes('hib-confirm-overlay') || !shimJs.includes('is-danger')) problems.push('js/desktop-shim.js: the confirm modal must ride the web .hib-confirm-* grammar (components.css ships it)')
  if (!shimJs.includes("hibLabel('common.delete', 'Delete')")) problems.push('js/desktop-shim.js: the danger confirm label must resolve through the island i18n (EN fallback)')
  if (!shimJs.includes('data-hib-confirm="x"') || !shimJs.includes('hib-confirm-x') || !shimJs.includes('hib-confirm-head')) problems.push('js/desktop-shim.js: the S233 confirm corner ✕ is missing (the head row + data-hib-confirm="x" — kept 1:1 with app.js)')

  // (1d) THE S232 DELETE-ANY-LABEL round on the island side: the ✕ rides every row,
  // the used-delete confirm exists, and the DELETE carries the force expression
  // (the re-recorded seam patch above rewrote it to hibanaFetch — the count gate (1)
  // still expects exactly 7).
  if (!devboard.includes('db.labelsDelConfirm')) problems.push('js/devboard.js: the S232 used-label delete confirm is missing')
  if (!devboard.includes("(used ? '?force=1' : '')")) problems.push('js/devboard.js: the S232 force-delete expression is missing')
  if (count(devboard, 'data-lbl-del') < 2) problems.push('js/devboard.js: the delete affordance must render on the row template AND wire the handler')

  // (2) the HTML adaptation (guide §3.2)
  // M9 (the chrome restoration): the restored chain LEAVES the banned list —
  // app.js/touch-drag/nav.js/command-palette/zen-mode/micro-interactions/go-to +
  // the page-loader veil + the [data-nav] rail mount are KEPT now. Still banned:
  // htmx + idiomorph (no surface here), boot.js (SW + the web pre-paint),
  // alpine (zero x-data), hib-init.js (desktop-nav.js re-owns its rail role),
  // mobile-nav.js (N/A by platform).
  for (const banned of ['htmx', 'idiomorph', 'boot.js', 'hib-init', 'mobile-nav', 'alpine']) {
    if (indexHtml.includes(banned)) problems.push('index.html still references stripped chrome: "' + banned + '"')
  }
  // The KEPT chrome tags (the exact ?v= numbers @ the pin — the drift tripwire):
  for (const kept of [
    '<script src="/js/app.js?v=242" defer></script>',
    '<script src="/js/touch-drag.js?v=2" defer></script>',
    '<script src="/js/nav.js?v=50" defer></script>',
    '<script src="/js/command-palette.js?v=22" defer></script>',
    '<script src="/js/zen-mode.js?v=1" defer></script>',
    '<script src="/js/micro-interactions.js?v=1" defer></script>',
    '<script src="/js/go-to.js?v=4" defer></script>',
    '<script src="/js/desktop-nav.js"></script>',
    'id="hibana-page-loader"',
    '<div data-nav></div>',
  ]) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the restored chrome is missing "' + kept + '"')
  }
  const linkRe = /<link rel="stylesheet" href="([^"]+)"/g
  const links = []
  let m
  while ((m = linkRe.exec(indexHtml)) !== null) links.push(m[1].replace(/\?.*$/, ''))
  // The desktop-owned sheets ride AFTER the manrope font sheet at the END of the
  // head link block — the gate sheet (guide §5.5), then the sync modal's sheet
  // (v0.1.6), then the sign-out round's sheet (v0.1.9); the island's 19-sheet
  // order + rtl-last are untouched around them.
  const expectedLinks = [...CSS_SHEETS.map((p) => '/' + p), '/vendor/manrope/font-face.css', '/css/desktop-login.css', '/css/desktop-sync.css', '/css/desktop-logout.css', '/css/desktop-newproject.css', '/css/desktop-refresh.css', '/css/desktop-update.css', '/css/desktop-settings.css', '/css/desktop-board.css']
  if (JSON.stringify(links) !== JSON.stringify(expectedLinks)) {
    problems.push('index.html CSS manifest mismatch:\n    expected: ' + JSON.stringify(expectedLinks) + '\n    actual:   ' + JSON.stringify(links))
  }
  // S256: rtl-last moved INSIDE the bundle — assert the island's board-bundle.css
  // ENDS with the pinned rtl.css's own content (its bytes are the bundle's tail).
  {
    const bundleCss = (fileMap['css/board-bundle.css'] || '').trimEnd()
    const rtlCss = gitShow(src, PIN_REF, 'css/rtl.css').toString('utf8').trim()
    if (!rtlCss || !bundleCss.endsWith(rtlCss)) {
      problems.push('css/board-bundle.css: the bundle does not END with rtl.css\'s content — the rtl-LAST contract (guide §3.1) is broken')
    }
  }
  // The blocking head chain (v0.1.5 + v0.1.6 + v0.1.9 + v0.1.11 + v0.1.12 + v0.1.13 + v0.1.17 grew it): the pre-paint theme
  // bootstrap FIRST, then the transport shim, the sound engine (it wraps the
  // seam the shim just defined), the login controller, the sync
  // controller, the sign-out controller, the new-project controller, the
  // refresh controller, the update controller, the settings controller —
  // all blocking, so they own their contracts before every deferred island
  // script.
  const themeIdx = indexHtml.indexOf('/js/desktop-theme.js')
  const shimIdx = indexHtml.indexOf('/js/desktop-shim.js')
  const audioIdx = indexHtml.indexOf('/js/desktop-audio.js')
  const loginIdx = indexHtml.indexOf('/js/desktop-login.js')
  const syncIdx = indexHtml.indexOf('/js/desktop-sync.js')
  const logoutIdx = indexHtml.indexOf('/js/desktop-logout.js')
  const newProjIdx = indexHtml.indexOf('/js/desktop-newproject.js')
  const refreshIdx = indexHtml.indexOf('/js/desktop-refresh.js')
  const updateIdx = indexHtml.indexOf('/js/desktop-update.js')
  const settingsIdx = indexHtml.indexOf('/js/desktop-settings.js')
  const devIdx = indexHtml.indexOf('/js/devboard.js')
  const bpIdx = indexHtml.indexOf('/js/board-page.js')
  if (!(themeIdx !== -1 && shimIdx !== -1 && audioIdx !== -1 && loginIdx !== -1 && syncIdx !== -1 && logoutIdx !== -1 && newProjIdx !== -1 && refreshIdx !== -1 && updateIdx !== -1 && settingsIdx !== -1 && devIdx !== -1 && bpIdx !== -1 &&
      themeIdx < shimIdx && shimIdx < audioIdx && audioIdx < loginIdx && loginIdx < syncIdx && syncIdx < logoutIdx && logoutIdx < newProjIdx && newProjIdx < refreshIdx && refreshIdx < updateIdx && updateIdx < settingsIdx && settingsIdx < devIdx && devIdx < bpIdx)) {
    problems.push('index.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → desktop-sync.js → desktop-logout.js → desktop-newproject.js → desktop-refresh.js → desktop-update.js → desktop-settings.js → devboard.js → board-page.js order broken (got indices ' + themeIdx + '/' + shimIdx + '/' + audioIdx + '/' + loginIdx + '/' + syncIdx + '/' + logoutIdx + '/' + newProjIdx + '/' + refreshIdx + '/' + updateIdx + '/' + settingsIdx + '/' + devIdx + '/' + bpIdx + ')')
  }
  for (const kept of ['id="db-toolbar"', 'id="db-loading"', 'id="db-board"', 'data-i18n="db.board"', 'data-i18n="db.backToProject"',
    'js/i18n-en.js', 'js/i18n.js', 'vendor/jalaali.min.js', 'js/chip-render.js', 'vendor/general-sans/GeneralSans-400.woff2']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: kept markup/manifest missing "' + kept + '"')
  }

  // (2s) S235 — the sprint.html embed: the SAME strip discipline (no web-chrome) +
  // the MINIMAL desktop-owned chain (theme + shim + audio + login) + the login gate +
  // the cross-page link interceptor. sprint.html does NOT carry the board-specific
  // desktop UI (sync/logout/newproject/refresh/update/settings) — its own toolbar
  // (back-link, time-nav, zoom, board-link, define-sprint, finish-sprint) is kept
  // verbatim from the pin.
  if (!sprintHtml) {
    problems.push('sprint.html: missing from dist (the S235 sprint-page embed — the owner ask: "When clicking on sprints, the app becomes problematic")')
  } else {
    // M9: the restored chain leaves the banned list (the board list's own set).
    for (const banned of ['htmx', 'idiomorph', 'boot.js', 'hib-init', 'mobile-nav', 'alpine']) {
      if (sprintHtml.includes(banned)) problems.push('sprint.html still references stripped chrome: "' + banned + '"')
    }
    for (const kept of [
      '<script src="/js/app.js?v=242" defer></script>',
      '<script src="/js/nav.js?v=50" defer></script>',
      '<script src="/js/command-palette.js?v=22" defer></script>',
      '<script src="/js/zen-mode.js?v=1" defer></script>',
      '<script src="/js/micro-interactions.js?v=1" defer></script>',
      '<script src="/js/go-to.js?v=4" defer></script>',
      '<script src="/js/desktop-nav.js"></script>',
      'id="hibana-page-loader"',
      '<div data-nav></div>',
    ]) {
      if (!sprintHtml.includes(kept)) problems.push('sprint.html: the restored chrome is missing "' + kept + '"')
    }
    for (const kept of [
      'js/desktop-theme.js', 'js/desktop-shim.js', 'js/desktop-audio.js', 'js/desktop-login.js',
      'css/desktop-login.css', 'js/sprint-page.js', 'js/devboard.js',
      'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      'id="sp-wrap"', 'id="sp-timeline"', 'id="sp-new-sprint"',
      'rel="icon" type="image/svg+xml" href="/icon.svg"',
      'The project detail page is on hibana.ir', // the cross-page link interceptor's toast
    ]) {
      if (!sprintHtml.includes(kept)) problems.push('sprint.html: the S235 embed is missing "' + kept + '"')
    }
    // The blocking head chain for sprint: theme → shim → audio → login → devboard
    // (sprint-page.js is in the body, not the head — same as board-page.js in board.html).
    const spThemeIdx = sprintHtml.indexOf('/js/desktop-theme.js')
    const spShimIdx = sprintHtml.indexOf('/js/desktop-shim.js')
    const spAudioIdx = sprintHtml.indexOf('/js/desktop-audio.js')
    const spLoginIdx = sprintHtml.indexOf('/js/desktop-login.js')
    const spDevIdx = sprintHtml.indexOf('/js/devboard.js')
    if (!(spThemeIdx !== -1 && spShimIdx !== -1 && spAudioIdx !== -1 && spLoginIdx !== -1 && spDevIdx !== -1 &&
        spThemeIdx < spShimIdx && spShimIdx < spAudioIdx && spAudioIdx < spLoginIdx && spLoginIdx < spDevIdx)) {
      problems.push('sprint.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → devboard.js order broken (got indices ' + spThemeIdx + '/' + spShimIdx + '/' + spAudioIdx + '/' + spLoginIdx + '/' + spDevIdx + ')')
    }
  }

  // S19 — THE SADHANA EMBED'S OWN DRIFT GATES (spec §15A row S19: "Bundle
  // sadhana.html (manifest + drift gates)"). A pin drift that loses the
  // embed's discipline fails HERE, before any probe lane ever boots.
  {
    const sadhanaHtml = fileMap['sadhana.html'] || ''
    if (!sadhanaHtml) {
      problems.push('sadhana.html: missing from dist (the S19 To-do embed — spec §15A row S19)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts, the PWA
      // chrome, the page-loader, the nav mount, the FAB stack, the inline
      // web theme key, and the 19 individual shared-sheet links.
      // M9: the restored chain (queue/app/touch-drag/nav/palette/go-to + the
      // loader + the rail mount + the FAB stack) LEAVES the banned list. Still
      // banned: hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js
      // (N/A by platform), install-prompt.js (PWA chrome), the PWA links, the
      // inline localStorage theme script, the 19 shared-sheet links.
      const banned = [
        '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js',
        '/manifest.webmanifest', 'name="theme-color"', '/favicon.ico',
        "localStorage.getItem('hibana-theme')",
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (sadhanaHtml.includes(b)) problems.push('sadhana.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own chain + tags (the exact ?v=
      // numbers @ the S19 pin — a web-side bump fails here first, the
      // honest drift tripwire).
      const kept = [
        '<script src="/js/emoji-picker.js?v=6" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/jalali.js?v=2" defer></script>',
        '<script src="/js/sadhana-data.js?v=1" defer></script>',
        '<script src="/js/sadhana-page.js?v=18" defer></script>',
        '<link rel="stylesheet" href="/css/sadhana-board.css?v=30">',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<body class="sadhana-body">',
        'id="matGrid"', 'id="boardLoading"', 'id="archiveBtn"', 'id="addTaskBtn"',
        'id="qaModal"', 'id="archOv"', 'id="zenOv"', 'id="qePop"', 'id="dlPopup"',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        // M9: the restored chrome tags + the FAB stack + the rail mount
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        'id="hibana-page-loader"',
        '<div data-nav></div>',
        'class="fab-stack"', 'data-fab-toggle', 'data-notequickadd', 'data-projectquickadd', 'data-quickadd-open',
      ]
      for (const k of kept) {
        if (!sadhanaHtml.includes(k)) problems.push('sadhana.html: the S19 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order (M9: the anchor moved to
      // queue.js — the head's first KEPT script post-restoration; the chain
      // now carries the nav mounter too): theme → shim → audio → login → nav
      // BEFORE queue.js, and the restored chrome follows it (app.js before
      // emoji-picker.js, the head's own order).
      const sdThemeIdx = sadhanaHtml.indexOf('/js/desktop-theme.js')
      const sdShimIdx = sadhanaHtml.indexOf('/js/desktop-shim.js')
      const sdAudioIdx = sadhanaHtml.indexOf('/js/desktop-audio.js')
      const sdLoginIdx = sadhanaHtml.indexOf('/js/desktop-login.js')
      const sdNavIdx = sadhanaHtml.indexOf('/js/desktop-nav.js')
      const sdFirstKeptIdx = sadhanaHtml.indexOf('/js/queue.js?v=5')
      const sdAppIdx = sadhanaHtml.indexOf('/js/app.js?v=242')
      if (!(sdThemeIdx !== -1 && sdShimIdx !== -1 && sdAudioIdx !== -1 && sdLoginIdx !== -1 && sdNavIdx !== -1 && sdFirstKeptIdx !== -1 && sdAppIdx !== -1 &&
          sdThemeIdx < sdShimIdx && sdShimIdx < sdAudioIdx && sdAudioIdx < sdLoginIdx && sdLoginIdx < sdNavIdx && sdNavIdx < sdFirstKeptIdx && sdFirstKeptIdx < sdAppIdx)) {
        problems.push('sadhana.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → desktop-nav.js → queue.js → app.js order broken (got indices ' + sdThemeIdx + '/' + sdShimIdx + '/' + sdAudioIdx + '/' + sdLoginIdx + '/' + sdNavIdx + '/' + sdFirstKeptIdx + '/' + sdAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope
      // sheet; sadhana-board.css is the LAST stylesheet (the page's own web
      // cascade — after the font sheets, after rtl inside the bundle).
      const sdBundleIdx = sadhanaHtml.indexOf('/css/board-bundle.css?v=15')
      const sdManropeIdx = sadhanaHtml.indexOf('/vendor/manrope/font-face.css')
      const sdOwnSheetIdx = sadhanaHtml.indexOf('/css/sadhana-board.css?v=30')
      const sdVazirIdx = sadhanaHtml.indexOf('/vendor/vazir/font-face.css')
      if (!(sdBundleIdx !== -1 && sdManropeIdx !== -1 && sdOwnSheetIdx !== -1 && sdVazirIdx !== -1 &&
          sdBundleIdx < sdManropeIdx && sdVazirIdx < sdOwnSheetIdx)) {
        problems.push('sadhana.html: the CSS cascade shape broken — bundle → manrope → vazir → sadhana-board (got indices ' + sdBundleIdx + '/' + sdManropeIdx + '/' + sdVazirIdx + '/' + sdOwnSheetIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE (spec §9.1: "drift gates that fail CI if a
      // page references an asset the manifest does not carry"): every local
      // href/src in the generated page must resolve under dist. The exempted
      // ROUTE hrefs: /kanban (the island's own doc-lane alias — served by the
      // router's Lane A, not an FS file) — same class as index.html's /app.
      const refReSd = /(?:href|src)="([^"]+)"/g
      let mSd
      while ((mSd = refReSd.exec(sadhanaHtml)) !== null) {
        const ref = mSd[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue // the island's own doc lane (Lane A rewrite)
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('sadhana.html references missing dist file: ' + clean)
      }
      // (f) the page's own JS is parseable + the TWO seam patches took + the
      // native-fetch tripwire: the page speaks NATIVE fetch (10 sites @ the
      // pin: the api() helper + 9 direct calls) — the router's same-origin
      // path is the transport (no hibanaFetch rewrites, unlike devboard.js);
      // the TWO boot-contract seams (the login redirect + the theme clobber)
      // must be IN and the original find strings GONE. A new fetch() site in
      // a future sadhana-page.js that changes the count fails here FIRST
      // (re-record the count when the pin moves with a sadhana-page.js bump).
      // (The copied web file legitimately carries its own localStorage PREFS
      // store — the web's 's-lang'/'hibana-theme' keys — the no-storage rule
      // governs the DESKTOP-owned files; the seams keep the boot path off
      // every storage read that could fork the desktop's truth.)
      const sdPageJs = readDistText(outDir, 'js/sadhana-page.js')
      const sdFetchCount = (sdPageJs.match(/\bfetch\(/g) || []).length
      if (sdFetchCount !== 10) problems.push('js/sadhana-page.js: expected 10 native fetch( sites @ the pin (the api() helper + 9 direct — no hibanaFetch rewrites, the router is the transport), found ' + sdFetchCount + ' — re-record the count at the next sadhana-page.js bump')
      if (sdPageJs.includes("if(!me||!me.user){location.href='/login.html';return;}")) problems.push('js/sadhana-page.js: the unauthed-boot login redirect seam did NOT take (the island login gate owns the boot)')
      if (!sdPageJs.includes('S19 island seam: the desktop login gate owns the unauthed boot')) problems.push('js/sadhana-page.js: the login-gate seam marker missing')
      if (sdPageJs.includes("applyTheme(PREFS.theme==='claude-dark');")) problems.push('js/sadhana-page.js: the init theme-clobber seam did NOT take (desktop-theme.js owns the pre-paint)')
      if (!sdPageJs.includes('S19 island seam: desktop-theme.js owns the pre-paint theme')) problems.push('js/sadhana-page.js: the theme seam marker missing')
    }
  }

  // (2n) THE S22 NOTES EMBED (spec §15A row S22): the /notes page joins the
  // island — the same discipline as the sadhana gates, with the notes page's
  // own shape: the KEPT guardian + veil (the page self-reveals), the KEPT
  // wand + vault controller, the plain <html> tag (the reveal attr swapped
  // for the Go shell's injection anchor), and the vault's own two sheets
  // AFTER the bundle + the login css (the audited cascade move).
  {
    const notesHtml = fileMap['notes.html'] || ''
    if (!notesHtml) {
      problems.push('notes.html: missing from dist (the S22 Notes embed — spec §15A row S22)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts, the 21
      // individual shared-sheet links, the nav mount, the FAB stack, and
      // the reveal-gated html tag.
      // M9: the restored chain (queue/app/touch-drag/nav/palette/zen/micro/
      // go-to + the rail mount + the FAB stack) LEAVES the banned list. Still
      // banned: htmx/idiomorph/boot/alpine (no surface / the desktop owns the
      // pre-paint), hib-init.js (desktop-nav.js re-owns its rail role),
      // mobile-nav.js (N/A by platform), install-prompt.js (PWA chrome),
      // resume.js (the dashboard surface), the reveal-gated html tag.
      const banned = [
        '/vendor/htmx.min.js', '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js', '/js/resume.js',
        'data-hibana-reveal',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (notesHtml.includes(b)) problems.push('notes.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own chain + tags (the exact ?v=
      // numbers @ the S22 pin — a web-side bump fails here first, the
      // honest drift tripwire) + the KEPT page-owned boot (the S105
      // guardian incl. the vault preload, the veil div the page
      // self-reveals, the skip link) + the desktop-owned inserts.
      const kept = [
        '<html lang="en">',
        // S287/M3 drift re-record: the vault-boot preload now carries the
        // no-op catch tap (the warts round) — the promise rides __boot + the
        // parse-time tap + the window assignment.
        'window.__hibanaVaultBoot = __boot',
        '__boot.catch(function () {',
        "fetch('/api/vault/bootstrap', { credentials: 'same-origin' })",
        'id="hibana-page-loader"',
        'data-i18n="a11y.skipToMain"',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/emoji-picker.js?v=6" defer></script>',
        '<script src="/js/notes-page.js?v=26" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/css/notes.css?v=23">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        'data-vault-tree', 'data-vault-cards', 'data-vault-editor', 'data-vault-sort',
        'data-vault-new', 'data-vault-search', 'shell-flush vault-shell',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        // M9: the restored chrome tags + the FAB stack + the rail mount
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        '<div data-nav></div>',
        'class="fab-stack"', 'data-fab-toggle', 'data-notequickadd', 'data-projectquickadd', 'data-quickadd-open',
      ]
      for (const k of kept) {
        if (!notesHtml.includes(k)) problems.push('notes.html: the S22 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order (M9: the anchor moved to
      // queue.js — the head's first KEPT script post-restoration): theme →
      // shim → audio → login → nav BEFORE queue.js, and the restored chrome
      // follows it (app.js before magic-wand.js, the head's own order).
      const ntThemeIdx = notesHtml.indexOf('/js/desktop-theme.js')
      const ntShimIdx = notesHtml.indexOf('/js/desktop-shim.js')
      const ntAudioIdx = notesHtml.indexOf('/js/desktop-audio.js')
      const ntLoginIdx = notesHtml.indexOf('/js/desktop-login.js')
      const ntNavIdx = notesHtml.indexOf('/js/desktop-nav.js')
      const ntFirstKeptIdx = notesHtml.indexOf('/js/queue.js?v=5')
      const ntAppIdx = notesHtml.indexOf('/js/app.js?v=242')
      const ntWandIdx = notesHtml.indexOf('/js/magic-wand.js?v=17')
      if (!(ntThemeIdx !== -1 && ntShimIdx !== -1 && ntAudioIdx !== -1 && ntLoginIdx !== -1 && ntNavIdx !== -1 && ntFirstKeptIdx !== -1 && ntAppIdx !== -1 && ntWandIdx !== -1 &&
          ntThemeIdx < ntShimIdx && ntShimIdx < ntAudioIdx && ntAudioIdx < ntLoginIdx && ntLoginIdx < ntNavIdx && ntNavIdx < ntFirstKeptIdx && ntFirstKeptIdx < ntAppIdx && ntAppIdx < ntWandIdx)) {
        problems.push('notes.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → desktop-nav.js → queue.js → app.js order broken (got indices ' + ntThemeIdx + '/' + ntShimIdx + '/' + ntAudioIdx + '/' + ntLoginIdx + '/' + ntNavIdx + '/' + ntFirstKeptIdx + '/' + ntAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope
      // sheet; the login css after manrope; the page's own two sheets after
      // that (notes.css then magic-wand.css — the web page's own last-sheet
      // shape; the mid-cascade move is the audited NOTES_OWN_CSS note).
      const ntBundleIdx = notesHtml.indexOf('/css/board-bundle.css?v=15')
      const ntManropeIdx = notesHtml.indexOf('/vendor/manrope/font-face.css')
      const ntLoginCssIdx = notesHtml.indexOf('/css/desktop-login.css?v=3')
      const ntNotesCssIdx = notesHtml.indexOf('/css/notes.css?v=23')
      const ntWandCssIdx = notesHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(ntBundleIdx !== -1 && ntManropeIdx !== -1 && ntLoginCssIdx !== -1 && ntNotesCssIdx !== -1 && ntWandCssIdx !== -1 &&
          ntBundleIdx < ntManropeIdx && ntManropeIdx < ntLoginCssIdx && ntLoginCssIdx < ntNotesCssIdx && ntNotesCssIdx < ntWandCssIdx)) {
        problems.push('notes.html: the CSS cascade shape broken — bundle → manrope → desktop-login → notes.css → magic-wand.css (got indices ' + ntBundleIdx + '/' + ntManropeIdx + '/' + ntLoginCssIdx + '/' + ntNotesCssIdx + '/' + ntWandCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE (spec §9.1): every local href/src in the
      // generated page must resolve under dist. The exempted ROUTE hrefs:
      // /kanban (the island's own doc-lane alias — Lane A, not an FS file),
      // /calendar.html (the date chip's deep link — an ONLINE page through
      // Lane D by design), and /api/vault/bootstrap (the guardian's preload
      // — an API route, not an asset).
      const refReNt = /(?:href|src)="([^"]+)"/g
      let mNt
      while ((mNt = refReNt.exec(notesHtml)) !== null) {
        const ref = mNt[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban' || clean === '/calendar.html' || clean === '/api/vault/bootstrap') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('notes.html references missing dist file: ' + clean)
      }
      // (f) the page's own JS is parseable + carries NO boot-contract seam
      // (the S22 recon's own check: notes-page.js's boot is CLEAN of both
      // sadhana classes — no login redirect, no theme clobber; a future pin
      // bump that introduces either class fails HERE so the seam gets
      // recorded) + the native-fetch tripwire: the page speaks NATIVE fetch
      // (2 real sites @ the pin — the api() helper + the export fetch — plus
      // the header comment's "fetch()-driven" mention; the count includes
      // it, matching the sadhana gate's own pattern). The vault's own
      // localStorage stores (the draft + the view prefs) are the page's own
      // web stores — the no-storage rule governs the DESKTOP-owned files.
      const ntPageJs = readDistText(outDir, 'js/notes-page.js')
      const ntFetchCount = (ntPageJs.match(/\bfetch\(/g) || []).length
      if (ntFetchCount !== 3) problems.push('js/notes-page.js: expected 3 fetch( matches @ the pin (the api() helper + the export fetch + the header comment — no hibanaFetch rewrites, the router is the transport), found ' + ntFetchCount + ' — re-record the count at the next notes-page.js bump')
      if (ntPageJs.includes("location.href='/login.html'")) problems.push('js/notes-page.js: a login redirect appeared (the S22 pin was clean — record the seam or re-check; the island login gate owns the boot)')
      if (ntPageJs.includes('applyTheme')) problems.push('js/notes-page.js: a theme clobber appeared (the S22 pin was clean — record the seam or re-check; desktop-theme.js owns the pre-paint)')
      // (g) THE LAZY EDGE: emoji-picker.js's first-open data load must
      // resolve on the island (the i18n-fa precedent — the S22 manifest
      // addition that also closes the board/sprint/sadhana picker gap).
      if (!fs.existsSync(path.join(outDir, 'js/emoji-data.js'))) problems.push('js/emoji-data.js: missing from dist (emoji-picker.js lazy-loads it on first open — the notes walk\'s lazy edge)')
      const emojiData = readDistText(outDir, 'js/emoji-data.js')
      if (!emojiData.includes('window.hibanaEmojiData')) problems.push('js/emoji-data.js: the window.hibanaEmojiData global is missing (the picker\'s data contract)')
    }
  }

  // (2o) THE S24 SPARKS EMBED (spec §15A row S24): the Ideas shelf page
  // joins the island — the same discipline as the notes gates, with the
  // page's own shape: the KEPT htmx (the shelf's own transport, the ONE
  // bundled page that keeps it — idiomorph still stripped), the KEPT
  // picker + i18n trio + wand + the page's own controller, and the page's
  // own magic-wand.css AFTER the bundle + the login css.
  {
    const sparksHtml = fileMap['sparks.html'] || ''
    if (!sparksHtml) {
      problems.push('sparks.html: missing from dist (the S24 Ideas embed — spec §15A row S24)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts, the 20
      // individual shared-sheet links, the nav mount, the FAB stack.
      // M9: the restored chain (queue/app/touch-drag/nav/palette/zen/micro/
      // go-to + the rail mount + the FAB stack) LEAVES the banned list.
      // Still banned: idiomorph/alpine/boot/hib-init/mobile-nav/install-prompt/resume.
      // NOTE: htmx is NOT on the banned list (the S24 keep); idiomorph is.
      const banned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js', '/js/resume.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (sparksHtml.includes(b)) problems.push('sparks.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own chain + tags (the exact ?v=
      // numbers @ the S24 pin — a web-side bump fails here first, the
      // honest drift tripwire) + the KEPT page chrome (the shelf div with
      // its hx- attributes, the search row, the folder/view hidden inputs,
      // the inline folder-restore stamp, the skeleton loader, the skip
      // link, the veil) + the desktop-owned inserts.
      const kept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        'data-i18n="a11y.skipToMain"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/emoji-picker.js?v=6" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/sparks-page.js?v=14" defer></script>',
        '<script src="/js/image-crop.js?v=3" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        'id="spark-shelf"', 'hx-get="/api/projects?status=spark"', 'hx-trigger="load, every 30s"',
        'hx-include="#spark-folder,#spark-view,#sparks-q"', 'id="spark-folder"', 'id="spark-view"',
        'id="sparks-q"', 'id="sparks-q-clear"', 'id="sparks-q-count"', 'id="shelf-loading"',
        'class="row spread sparks-head"', 'data-i18n="sparks.heading"',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        // M9: the restored chrome tags + the FAB stack + the rail mount
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        '<div data-nav></div>',
        'class="fab-stack"', 'data-fab-toggle', 'data-notequickadd', 'data-projectquickadd', 'data-quickadd-open',
      ]
      for (const k of kept) {
        if (!sparksHtml.includes(k)) problems.push('sparks.html: the S24 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order (M9: desktop-nav.js joins
      // the block; the anchor stays htmx — the head's first KEPT script, the
      // S24 anchor difference): theme → shim → audio → login → nav BEFORE
      // htmx, and the restored chrome follows it (queue.js/app.js after htmx).
      const spThemeIdx = sparksHtml.indexOf('/js/desktop-theme.js')
      const spShimIdx = sparksHtml.indexOf('/js/desktop-shim.js')
      const spAudioIdx = sparksHtml.indexOf('/js/desktop-audio.js')
      const spLoginIdx = sparksHtml.indexOf('/js/desktop-login.js')
      const spNavIdx = sparksHtml.indexOf('/js/desktop-nav.js')
      const spFirstKeptIdx = sparksHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const spQueueIdx = sparksHtml.indexOf('/js/queue.js?v=5')
      const spAppIdx = sparksHtml.indexOf('/js/app.js?v=242')
      if (!(spThemeIdx !== -1 && spShimIdx !== -1 && spAudioIdx !== -1 && spLoginIdx !== -1 && spNavIdx !== -1 && spFirstKeptIdx !== -1 && spQueueIdx !== -1 && spAppIdx !== -1 &&
          spThemeIdx < spShimIdx && spShimIdx < spAudioIdx && spAudioIdx < spLoginIdx && spLoginIdx < spNavIdx && spNavIdx < spFirstKeptIdx && spFirstKeptIdx < spQueueIdx && spQueueIdx < spAppIdx)) {
        problems.push('sparks.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → desktop-nav.js → htmx → queue.js → app.js order broken (got indices ' + spThemeIdx + '/' + spShimIdx + '/' + spAudioIdx + '/' + spLoginIdx + '/' + spNavIdx + '/' + spFirstKeptIdx + '/' + spQueueIdx + '/' + spAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope
      // sheet; the login css after manrope; the page's own sheet after
      // that (magic-wand.css — the web page's own last-sheet shape).
      const spBundleIdx = sparksHtml.indexOf('/css/board-bundle.css?v=15')
      const spManropeIdx = sparksHtml.indexOf('/vendor/manrope/font-face.css')
      const spLoginCssIdx = sparksHtml.indexOf('/css/desktop-login.css?v=3')
      const spWandCssIdx = sparksHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(spBundleIdx !== -1 && spManropeIdx !== -1 && spLoginCssIdx !== -1 && spWandCssIdx !== -1 &&
          spBundleIdx < spManropeIdx && spManropeIdx < spLoginCssIdx && spLoginCssIdx < spWandCssIdx)) {
        problems.push('sparks.html: the CSS cascade shape broken — bundle → manrope → desktop-login → magic-wand.css (got indices ' + spBundleIdx + '/' + spManropeIdx + '/' + spLoginCssIdx + '/' + spWandCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE (spec §9.1): every local href/src in the
      // generated page must resolve under dist. The exempted ROUTE hrefs:
      // /kanban (the island's own doc-lane alias — Lane A), /notes.html
      // (the FAB's removed block carried it — a page route, not an asset;
      // the ban list above would have caught any survivor), and /spark
      // never appears (the shelf's fragment hrefs are server-rendered).
      const refReSp = /(?:href|src)="([^"]+)"/g
      let mSp
      while ((mSp = refReSp.exec(sparksHtml)) !== null) {
        const ref = mSp[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban' || clean === '/notes.html' || clean === '/notes') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('sparks.html references missing dist file: ' + clean)
      }
      // (f) the page's own JS is parseable + carries NO boot-contract seam
      // (the S24 recon's own check: sparks-page.js's boot is CLEAN of the
      // sadhana classes — no login redirect, no theme clobber; a future pin
      // bump that introduces either class fails HERE so the seam gets
      // recorded) + the native-fetch + htmx tripwires: the page speaks
      // native fetch AND window.htmx.ajax (the shelf's transport).
      const spPageJs = readDistText(outDir, 'js/sparks-page.js')
      if (!spPageJs.includes("window.htmx.ajax('GET', '/api/projects?'")) problems.push('js/sparks-page.js: the htmx.ajax shelf reload literal missing (the S24 keep — the shelf rides htmx through the router)')
      if (spPageJs.includes("location.href='/login.html'")) problems.push('js/sparks-page.js: a login redirect appeared (the S24 pin was clean — record the seam or re-check; the island login gate owns the boot)')
      if (spPageJs.includes('applyTheme')) problems.push('js/sparks-page.js: a theme clobber appeared (the S24 pin was clean — record the seam or re-check; desktop-theme.js owns the pre-paint)')
    }
  }

  // (2p) THE S24 SPARK DETAIL EMBED (spec §15A row S24): the LEAN idea
  // page joins the island — the notes-page anchor shape (magic-wand.js
  // first kept), NO htmx (the lean page carries zero own hx- attributes;
  // the links list is a Lane C surface), its own script tail kept
  // verbatim, and the unknown-id honest empty state kept (the page's own
  // #spark-notfound — never a fake offline).
  {
    const sparkHtml = fileMap['spark.html'] || ''
    if (!sparkHtml) {
      problems.push('spark.html: missing from dist (the S24 spark detail embed — spec §15A row S24)')
    } else {
      // M9: the restored chain (queue/app/touch-drag/nav/palette/zen/micro/
      // go-to + the rail mount) LEAVES the banned list. Still banned:
      // htmx/idiomorph/boot/alpine/hib-init/mobile-nav/install-prompt/resume.
      const banned = [
        '/vendor/htmx.min.js', '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js', '/js/resume.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (sparkHtml.includes(b)) problems.push('spark.html: still references stripped chrome: "' + b + '"')
      }
      const kept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        'data-i18n="a11y.skipToMain"',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/image-resize.js?v=1" defer></script>',
        '<script src="/js/image-crop.js?v=3" defer></script>',
        '<script src="/js/spark-page.js?v=7" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        'id="spark-notfound"', 'id="spark-loading"', 'id="spark-detail"',
        'id="spark-title"', 'id="spark-desc"', 'id="spark-tags"', 'id="spark-folder-sel"',
        'id="spark-save"', 'id="spark-pin"', 'id="spark-delete"', 'id="spark-promote"',
        'id="spark-gallery"', 'id="spark-lightbox"',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        // M9: the restored chrome tags + the rail mount
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        '<div data-nav></div>',
      ]
      for (const k of kept) {
        if (!sparkHtml.includes(k)) problems.push('spark.html: the S24 embed is missing "' + k + '"')
      }
      const skThemeIdx = sparkHtml.indexOf('/js/desktop-theme.js')
      const skShimIdx = sparkHtml.indexOf('/js/desktop-shim.js')
      const skAudioIdx = sparkHtml.indexOf('/js/desktop-audio.js')
      const skLoginIdx = sparkHtml.indexOf('/js/desktop-login.js')
      const skNavIdx = sparkHtml.indexOf('/js/desktop-nav.js')
      const skFirstKeptIdx = sparkHtml.indexOf('/js/queue.js?v=5')
      const skAppIdx = sparkHtml.indexOf('/js/app.js?v=242')
      const skWandIdx = sparkHtml.indexOf('/js/magic-wand.js?v=17')
      if (!(skThemeIdx !== -1 && skShimIdx !== -1 && skAudioIdx !== -1 && skLoginIdx !== -1 && skNavIdx !== -1 && skFirstKeptIdx !== -1 && skAppIdx !== -1 && skWandIdx !== -1 &&
          skThemeIdx < skShimIdx && skShimIdx < skAudioIdx && skAudioIdx < skLoginIdx && skLoginIdx < skNavIdx && skNavIdx < skFirstKeptIdx && skFirstKeptIdx < skAppIdx && skAppIdx < skWandIdx)) {
        problems.push('spark.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-login.js → desktop-nav.js → queue.js → app.js order broken (got indices ' + skThemeIdx + '/' + skShimIdx + '/' + skAudioIdx + '/' + skLoginIdx + '/' + skNavIdx + '/' + skFirstKeptIdx + '/' + skAppIdx + ')')
      }
      const skBundleIdx = sparkHtml.indexOf('/css/board-bundle.css?v=15')
      const skManropeIdx = sparkHtml.indexOf('/vendor/manrope/font-face.css')
      const skLoginCssIdx = sparkHtml.indexOf('/css/desktop-login.css?v=3')
      const skWandCssIdx = sparkHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(skBundleIdx !== -1 && skManropeIdx !== -1 && skLoginCssIdx !== -1 && skWandCssIdx !== -1 &&
          skBundleIdx < skManropeIdx && skManropeIdx < skLoginCssIdx && skLoginCssIdx < skWandCssIdx)) {
        problems.push('spark.html: the CSS cascade shape broken — bundle → manrope → desktop-login → magic-wand.css (got indices ' + skBundleIdx + '/' + skManropeIdx + '/' + skLoginCssIdx + '/' + skWandCssIdx + ')')
      }
      const refReSk = /(?:href|src)="([^"]+)"/g
      let mSk
      while ((mSk = refReSk.exec(sparkHtml)) !== null) {
        const ref = mSk[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban' || clean === '/sparks.html' || clean === '/sparks') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('spark.html references missing dist file: ' + clean)
      }
      const skPageJs = readDistText(outDir, 'js/spark-page.js')
      if (skPageJs.includes("location.href='/login.html'")) problems.push('js/spark-page.js: a login redirect appeared (the S24 pin was clean — record the seam or re-check; the island login gate owns the boot)')
      if (skPageJs.includes('applyTheme')) problems.push('js/spark-page.js: a theme clobber appeared (the S24 pin was clean — record the seam or re-check; desktop-theme.js owns the pre-paint)')
    }
  }
  // (2q) THE M6 TASKS EMBED (offline-1to1 Phase 3 Tier 1): the ALL-TASKS view
  // joins the island — the S126 static htmx shell (the whole surface is
  // GET /api/ov-tasks?status=…, OWNED at Lane B since this round); htmx KEPT
  // (the sparks-family transport keep), no own-JS, no own-CSS.
  {
    const tasksHtml = fileMap['tasks.html'] || ''
    if (!tasksHtml) {
      problems.push('tasks.html: missing from dist (the M6 All-tasks embed)')
    } else {
      // M9: the restored chain (app/touch-drag/nav/palette/micro/go-to + the
      // rail mount) LEAVES the banned list. Still banned: idiomorph/alpine/boot/
      // hib-init/mobile-nav/install-prompt (the tasks page carries no queue.js,
      // zen-mode, or FAB of its own — the web page's own shape).
      const banned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (tasksHtml.includes(b)) problems.push('tasks.html: still references stripped chrome: "' + b + '"')
      }
      const kept = [
        '<html lang="en">',
        'data-i18n="a11y.skipToMain"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'id="tasks-body"', 'hx-get="/api/ov-tasks?status=planned"', 'hx-trigger="load"', 'hx-swap="innerHTML"',
        "document.getElementById('tasks-body').setAttribute('hx-get', '/api/ov-tasks?status=' + s)",
        "['idea', 'planned', 'in_progress', 'bug'].indexOf(s) !== -1",
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
              // M9: the restored chrome tags + the rail mount
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        '<div data-nav></div>',
]
      for (const k of kept) {
        if (!tasksHtml.includes(k)) problems.push('tasks.html: the M6 embed is missing "' + k + '"')
      }
      // The desktop-owned chain order: theme → shim → audio → wake → login
      // BEFORE the head's first kept script (htmx — the S24 anchor shape).
      const tThemeIdx = tasksHtml.indexOf('/js/desktop-theme.js')
      const tShimIdx = tasksHtml.indexOf('/js/desktop-shim.js')
      const tAudioIdx = tasksHtml.indexOf('/js/desktop-audio.js')
      const tWakeIdx = tasksHtml.indexOf('/js/desktop-wake.js')
      const tLoginIdx = tasksHtml.indexOf('/js/desktop-login.js')
      const tNavIdx = tasksHtml.indexOf('/js/desktop-nav.js')
      const tFirstKeptIdx = tasksHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const tAppIdx = tasksHtml.indexOf('/js/app.js?v=242')
      if (!(tThemeIdx !== -1 && tShimIdx !== -1 && tAudioIdx !== -1 && tWakeIdx !== -1 && tLoginIdx !== -1 && tNavIdx !== -1 && tFirstKeptIdx !== -1 && tAppIdx !== -1 &&
          tThemeIdx < tShimIdx && tShimIdx < tAudioIdx && tAudioIdx < tWakeIdx && tWakeIdx < tLoginIdx && tLoginIdx < tNavIdx && tNavIdx < tFirstKeptIdx && tFirstKeptIdx < tAppIdx)) {
        problems.push('tasks.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-wake.js → desktop-login.js → desktop-nav.js → htmx → app.js order broken (got indices ' + tThemeIdx + '/' + tShimIdx + '/' + tAudioIdx + '/' + tWakeIdx + '/' + tLoginIdx + '/' + tNavIdx + '/' + tFirstKeptIdx + '/' + tAppIdx + ')')
      }
      // THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope sheet;
      // the login css after manrope (no page-own sheet — the cascade ends at
      // the login css, the page carries none of its own).
      const tBundleIdx = tasksHtml.indexOf('/css/board-bundle.css?v=15')
      const tManropeIdx = tasksHtml.indexOf('/vendor/manrope/font-face.css')
      const tLoginCssIdx = tasksHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(tBundleIdx !== -1 && tManropeIdx !== -1 && tLoginCssIdx !== -1 &&
          tBundleIdx < tManropeIdx && tManropeIdx < tLoginCssIdx)) {
        problems.push('tasks.html: the CSS cascade shape broken — bundle → manrope → desktop-login (got indices ' + tBundleIdx + '/' + tManropeIdx + '/' + tLoginCssIdx + ')')
      }
      // THE ASSET DRIFT GATE (spec §9.1): every local href/src resolves
      // under dist. The exempted ROUTE href: /kanban (the back link — a
      // Lane A doc-lane route, not an asset).
      const refReT = /(?:href|src)="([^"]+)"/g
      let mT
      while ((mT = refReT.exec(tasksHtml)) !== null) {
        const ref = mT[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('tasks.html references missing dist file: ' + clean)
      }
    }
  }

  // (2r) THE M6 ARCHIVE EMBED (offline-1to1 Phase 3 Tier 1): the S35 parked
  // shelf joins the island — the static htmx shell over
  // GET /api/projects?archived=1 (OWNED at Lane B since this round, with the
  // shelf Restore's own ?shelf=1 re-render arm); the page loader KEPT (the
  // sparks keep), zen-mode stripped (shell chrome).
  {
    const archiveHtml = fileMap['archive.html'] || ''
    if (!archiveHtml) {
      problems.push('archive.html: missing from dist (the M6 archive shelf embed)')
    } else {
      // M9: the restored chain (app/touch-drag/nav/palette/zen/micro/go-to +
      // the rail mount) LEAVES the banned list. Still banned: idiomorph/
      // alpine/boot/hib-init/mobile-nav/install-prompt (the archive page
      // carries no queue.js or FAB of its own — the web page's own shape).
      const banned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (archiveHtml.includes(b)) problems.push('archive.html: still references stripped chrome: "' + b + '"')
      }
      const kept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        'data-i18n="a11y.skipToMain"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'data-i18n="pages.archive"', 'data-i18n="archive.hint"',
        'id="archive-list"', 'hx-get="/api/projects?archived=1"', 'hx-trigger="load"', 'hx-swap="innerHTML"',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
              // M9: the restored chrome tags + the rail mount
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        '<div data-nav></div>',
]
      for (const k of kept) {
        if (!archiveHtml.includes(k)) problems.push('archive.html: the M6 embed is missing "' + k + '"')
      }
      const aThemeIdx = archiveHtml.indexOf('/js/desktop-theme.js')
      const aShimIdx = archiveHtml.indexOf('/js/desktop-shim.js')
      const aAudioIdx = archiveHtml.indexOf('/js/desktop-audio.js')
      const aWakeIdx = archiveHtml.indexOf('/js/desktop-wake.js')
      const aLoginIdx = archiveHtml.indexOf('/js/desktop-login.js')
      const aNavIdx = archiveHtml.indexOf('/js/desktop-nav.js')
      const aFirstKeptIdx = archiveHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const aAppIdx = archiveHtml.indexOf('/js/app.js?v=242')
      if (!(aThemeIdx !== -1 && aShimIdx !== -1 && aAudioIdx !== -1 && aWakeIdx !== -1 && aLoginIdx !== -1 && aNavIdx !== -1 && aFirstKeptIdx !== -1 && aAppIdx !== -1 &&
          aThemeIdx < aShimIdx && aShimIdx < aAudioIdx && aAudioIdx < aWakeIdx && aWakeIdx < aLoginIdx && aLoginIdx < aNavIdx && aNavIdx < aFirstKeptIdx && aFirstKeptIdx < aAppIdx)) {
        problems.push('archive.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-wake.js → desktop-login.js → desktop-nav.js → htmx → app.js order broken (got indices ' + aThemeIdx + '/' + aShimIdx + '/' + aAudioIdx + '/' + aWakeIdx + '/' + aLoginIdx + '/' + aNavIdx + '/' + aFirstKeptIdx + '/' + aAppIdx + ')')
      }
      const aBundleIdx = archiveHtml.indexOf('/css/board-bundle.css?v=15')
      const aManropeIdx = archiveHtml.indexOf('/vendor/manrope/font-face.css')
      const aLoginCssIdx = archiveHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(aBundleIdx !== -1 && aManropeIdx !== -1 && aLoginCssIdx !== -1 &&
          aBundleIdx < aManropeIdx && aManropeIdx < aLoginCssIdx)) {
        problems.push('archive.html: the CSS cascade shape broken — bundle → manrope → desktop-login (got indices ' + aBundleIdx + '/' + aManropeIdx + '/' + aLoginCssIdx + ')')
      }
      const refReA = /(?:href|src)="([^"]+)"/g
      let mA
      while ((mA = refReA.exec(archiveHtml)) !== null) {
        const ref = mA[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('archive.html references missing dist file: ' + clean)
      }
    }
  }

  // (2s) THE M7 CALENDAR EMBED (offline-1to1 Phase 3 Tier 2): the day-grid
  // aggregate joins the island — the S19 own-controller shape (calendar-
  // page.js stays verbatim; htmx stripped: the page has no hx- surface).
  {
    const calHtml = fileMap['calendar.html'] || ''
    if (!calHtml) {
      problems.push('calendar.html: missing from dist (the M7 Calendar embed)')
    } else {
      // M9: the restored chain (queue/app/touch-drag/nav/palette/zen/micro/
      // go-to + the loader veil + the rail mount) LEAVES the banned list.
      // Still banned: htmx (no hx- surface), idiomorph, alpine, boot.js,
      // hib-init.js (desktop-nav.js re-owns its rail role), mobile-nav.js
      // (N/A by platform), install-prompt.js (PWA chrome).
      const banned = [
        '/vendor/htmx.min.js', '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (calHtml.includes(b)) problems.push('calendar.html: still references stripped chrome: "' + b + '"')
      }
      const kept = [
        '<html lang="en">',
        'data-i18n="a11y.skipToMain"',
        '<script src="/vendor/jalaali.min.js" defer></script>',
        '<script src="/js/jalali-holidays.js?v=1" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/calendar-page.js?v=12" defer></script>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/vendor/manrope/font-face.css">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'id="cal-grid"', 'id="cal-day-detail"', 'id="cal-title"',
        // M41/F15: the .ics toolbar chip RETIRED at the pin (the owner's
        // order — the route + the Settings export family stay on the web).
        'data-cal-sys="jalali"', 'id="cal-today"', 'id="cal-add-sticky"',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        // M9: the restored chrome tags + the veil + the rail mount
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-nav.js"></script>',
        'id="hibana-page-loader"',
        '<div data-nav></div>',
      ]
      for (const k of kept) {
        if (!calHtml.includes(k)) problems.push('calendar.html: the M7 embed is missing "' + k + '"')
      }
      // The desktop-owned chain order (M9: the anchor moved from jalaali to
      // queue.js — the head's first KEPT script post-restoration): theme →
      // shim → audio → wake → login → nav BEFORE queue.js, and the restored
      // chrome follows it (app.js before jalaali, the head's own order).
      const cThemeIdx = calHtml.indexOf('/js/desktop-theme.js')
      const cShimIdx = calHtml.indexOf('/js/desktop-shim.js')
      const cAudioIdx = calHtml.indexOf('/js/desktop-audio.js')
      const cWakeIdx = calHtml.indexOf('/js/desktop-wake.js')
      const cLoginIdx = calHtml.indexOf('/js/desktop-login.js')
      const cNavIdx = calHtml.indexOf('/js/desktop-nav.js')
      const cFirstKeptIdx = calHtml.indexOf('/js/queue.js?v=5')
      const cAppIdx = calHtml.indexOf('/js/app.js?v=242')
      const cJalIdx = calHtml.indexOf('<script src="/vendor/jalaali.min.js" defer></script>')
      if (!(cThemeIdx !== -1 && cShimIdx !== -1 && cAudioIdx !== -1 && cWakeIdx !== -1 && cLoginIdx !== -1 && cNavIdx !== -1 && cFirstKeptIdx !== -1 && cAppIdx !== -1 && cJalIdx !== -1 &&
          cThemeIdx < cShimIdx && cShimIdx < cAudioIdx && cAudioIdx < cWakeIdx && cWakeIdx < cLoginIdx && cLoginIdx < cNavIdx && cNavIdx < cFirstKeptIdx && cFirstKeptIdx < cAppIdx && cAppIdx < cJalIdx)) {
        problems.push('calendar.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-wake.js → desktop-login.js → desktop-nav.js → queue.js → app.js order broken (got indices ' + cThemeIdx + '/' + cShimIdx + '/' + cAudioIdx + '/' + cWakeIdx + '/' + cLoginIdx + '/' + cNavIdx + '/' + cFirstKeptIdx + '/' + cAppIdx + ')')
      }
      // THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope sheet;
      // the login css after manrope (no page-own sheet — the cascade ends at
      // the login css).
      const cBundleIdx = calHtml.indexOf('/css/board-bundle.css?v=15')
      const cManropeIdx = calHtml.indexOf('/vendor/manrope/font-face.css')
      const cLoginCssIdx = calHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(cBundleIdx !== -1 && cManropeIdx !== -1 && cLoginCssIdx !== -1 &&
          cBundleIdx < cManropeIdx && cManropeIdx < cLoginCssIdx)) {
        problems.push('calendar.html: the CSS cascade shape broken — bundle → manrope → desktop-login (got indices ' + cBundleIdx + '/' + cManropeIdx + '/' + cLoginCssIdx + ')')
      }
      // THE ASSET DRIFT GATE (spec §9.1): every local href/src resolves
      // under dist. The exempted ROUTE hrefs: /kanban (the back link — a
      // Lane A doc-lane route) and /api/export/calendar.ics (the ICS
      // export anchor — an API route through Lane B, not an asset; the
      // tasks gate's own exemption class).
      const refReC = /(?:href|src)="([^"]+)"/g
      let mC
      while ((mC = refReC.exec(calHtml)) !== null) {
        const ref = mC[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban' || clean === '/api/export/calendar.ics') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('calendar.html references missing dist file: ' + clean)
      }
      // The page's own controller is syntactically valid + its boot is the
      // __hibanaPage registration (the shim's consumer — a page whose def
      // never registers never mounts).
      const calPageJs = readDistText(outDir, 'js/calendar-page.js')
      if (!calPageJs.includes("window.__hibanaPage({")) problems.push('js/calendar-page.js: the __hibanaPage registration literal missing (the shim consumer — the page would never mount)')
    }
  }

  // (2u) THE M11 DASHBOARD EMBED (offline-1to1's M9b round — the
  // post-certification ladder's first rung): the app's own home page joins
  // the island — the S24 sparks-kept-htmx shape (the page's OWN transport:
  // the main's hx-get + the #notebook widget's fragment arms), the page's
  // own family (resume.js + magic-wand + ai-autopolish + emoji-picker), the
  // tour's desktop VARIANT (decision 140), and the Lane B fragment arm that
  // M9b-1 owns.
  {
    const dshHtml = fileMap['dashboard.html'] || ''
    if (!dshHtml) {
      problems.push('dashboard.html: missing from dist (the M11 dashboard embed — the M9b round)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts + the 19
      // individual shared-sheet links. htmx is NOT banned (the page's own
      // transport); alpine IS (zero x-data on the page); tour.js is
      // banned BY NAME (retired for the desktop variant — the only page
      // whose web tour tag is present at the pin).
      const banned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js', '/js/tour.js?v=9',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of banned) {
        if (dshHtml.includes(b)) problems.push('dashboard.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the htmx keep + the page's own transport
      // surface (the main's hx-get + the h1's hx-preserve) + the page's
      // own family + the i18n trio + the restored chrome tags + the veil
      // + the rail mount + the FAB stack + the desktop-owned inserts +
      // the desktop tour VARIANT's tag (decision 140).
      const kept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/emoji-picker.js?v=6" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/resume.js?v=15" defer></script>',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/ai-autopolish.js?v=1" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/desktop-tour.js?v=1" defer></script>',
        'hx-get="/api/dashboard"', 'hx-trigger="load"', 'hx-swap="innerHTML"',
        'class="shell shell-dash"', 'id="main"', 'hx-preserve="true"',
        'data-i18n="nav.dashboard"', 'id="dash-skeleton"',
        '<div data-nav aria-busy="true">',
        '<link rel="stylesheet" href="/css/task-controls.css?v=6">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
        'class="fab-stack"', 'data-fab-toggle',
      ]
      for (const k of kept) {
        if (!dshHtml.includes(k)) problems.push('dashboard.html: the M11 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx (the head's first KEPT script),
      // and the restored chrome follows it (queue.js/app.js after htmx).
      const dThemeIdx = dshHtml.indexOf('/js/desktop-theme.js')
      const dShimIdx = dshHtml.indexOf('/js/desktop-shim.js')
      const dAudioIdx = dshHtml.indexOf('/js/desktop-audio.js')
      const dWakeIdx = dshHtml.indexOf('/js/desktop-wake.js')
      const dLoginIdx = dshHtml.indexOf('/js/desktop-login.js')
      const dNavIdx = dshHtml.indexOf('/js/desktop-nav.js')
      const dFirstKeptIdx = dshHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const dQueueIdx = dshHtml.indexOf('/js/queue.js?v=5')
      const dAppIdx = dshHtml.indexOf('/js/app.js?v=242')
      if (!(dThemeIdx !== -1 && dShimIdx !== -1 && dAudioIdx !== -1 && dWakeIdx !== -1 && dLoginIdx !== -1 && dNavIdx !== -1 && dFirstKeptIdx !== -1 && dQueueIdx !== -1 && dAppIdx !== -1 &&
          dThemeIdx < dShimIdx && dShimIdx < dAudioIdx && dAudioIdx < dWakeIdx && dWakeIdx < dLoginIdx && dLoginIdx < dNavIdx && dNavIdx < dFirstKeptIdx && dFirstKeptIdx < dQueueIdx && dQueueIdx < dAppIdx)) {
        problems.push('dashboard.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-wake.js → desktop-login.js → desktop-nav.js → htmx → queue.js → app.js order broken (got indices ' + dThemeIdx + '/' + dShimIdx + '/' + dAudioIdx + '/' + dWakeIdx + '/' + dLoginIdx + '/' + dNavIdx + '/' + dFirstKeptIdx + '/' + dQueueIdx + '/' + dAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope
      // sheet; the login css after manrope; the page's own two sheets after
      // that (task-controls → magic-wand, the web's own trailing order).
      const dBundleIdx = dshHtml.indexOf('/css/board-bundle.css?v=15')
      const dManropeIdx = dshHtml.indexOf('/vendor/manrope/font-face.css')
      const dLoginCssIdx = dshHtml.indexOf('/css/desktop-login.css?v=3')
      const dTconCssIdx = dshHtml.indexOf('/css/task-controls.css?v=6')
      const dWandCssIdx = dshHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(dBundleIdx !== -1 && dManropeIdx !== -1 && dLoginCssIdx !== -1 && dTconCssIdx !== -1 && dWandCssIdx !== -1 &&
          dBundleIdx < dManropeIdx && dManropeIdx < dLoginCssIdx && dLoginCssIdx < dTconCssIdx && dTconCssIdx < dWandCssIdx)) {
        problems.push('dashboard.html: the CSS cascade shape broken — bundle → manrope → desktop-login → task-controls.css → magic-wand.css (got indices ' + dBundleIdx + '/' + dManropeIdx + '/' + dLoginCssIdx + '/' + dTconCssIdx + '/' + dWandCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE (spec §9.1): every local href/src in the
      // generated page must resolve under dist. The exempted ROUTE hrefs:
      // /kanban (the back link — a Lane A doc-lane route). The page's own
      // static markup carries no other local hrefs (the skeleton is pure
      // divs; the fragment's hrefs are server-rendered bytes).
      const refReD = /(?:href|src)="([^"]+)"/g
      let mD
      while ((mD = refReD.exec(dshHtml)) !== null) {
        const ref = mD[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('dashboard.html references missing dist file: ' + clean)
      }
      // (f) the desktop tour VARIANT's own tripwires: the variant keeps
      // the web tour's walk (the rail/FAB/account/theme anchors) + gains
      // the two desktop steps (the tray + the capture hotkeys), keeps the
      // web's TOUR_KEY (one first-run flag), and exposes the replay API.
      const dTourJs = fileMap['js/desktop-tour.js'] || ''
      if (!dTourJs.includes("TOUR_KEY = 'hibana-tour-done'")) problems.push('js/desktop-tour.js: the web TOUR_KEY law broken (one profile-first flag)')
      if (!dTourJs.includes("tour.welcome")) problems.push("js/desktop-tour.js: the web tour's walk must ride verbatim (the i18n keys)")
      if (!dTourJs.includes('Hibana lives in your tray')) problems.push('js/desktop-tour.js: the desktop TRAY step is missing (decision 140)')
      if (!dTourJs.includes('Ctrl+Alt+H')) problems.push('js/desktop-tour.js: the desktop CAPTURE-HOTKEYS step is missing (decision 140)')
      if (!dTourJs.includes('window.hibanaTour')) problems.push('js/desktop-tour.js: the replay API is missing (window.hibanaTour)')
      if (!dTourJs.includes("/api/auth/me")) problems.push('js/desktop-tour.js: the account-age gate must keep the web semantics (the chrome-cache arm answers it)')
      // (g) the page's own families are parseable + seam-free (native
      // fetch through the router — the S17b law) + the resume strip's
      // endpoint is the OWNED read.
      const dResumeJs = readDistText(outDir, 'js/resume.js')
      if (!dResumeJs.includes('/api/dashboard/resume-seed')) problems.push('js/resume.js: the resume strip must read the owned M7 endpoint')
      if (dResumeJs.includes("location.href = '/login.html'") || dResumeJs.includes("location.href='/login.html'")) problems.push('js/resume.js: a login redirect appeared (record the seam or re-check; the island login gate owns the boot)')
      const dAutoJs = readDistText(outDir, 'js/ai-autopolish.js')
      if (!dAutoJs.includes("'/api/ai/text'")) problems.push("js/ai-autopolish.js: the polish POST literal missing (the Lane C online surface — the honest failure offline)")
    }
  }

  // (2v) THE M11 PROJECTS EMBED (the M9b round's second page): the projects
  // home joins the island — the S24 kept-htmx + kept-ALPINE shape (the ONE
  // x-data surface in the family: the filters form's tags chips), the
  // projects-page.js controller verbatim, and the Lane B fragment family
  // that M9b-2 owns (the honest degraded embed — decision 137's session-gate
  // answer: backlog/hurdles signals answer the same zeros the web itself
  // degrades to on a store without the tables).
  {
    const prjHtml = fileMap['projects.html'] || ''
    if (!prjHtml) {
      problems.push('projects.html: missing from dist (the M11 projects embed — the M9b round)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts + the web's
      // own projects-bundle link. htmx + alpine are NOT banned (the
      // page's own surfaces); idiomorph/boot/hib-init/mobile-nav/
      // install-prompt are.
      const banned = [
        '/vendor/idiomorph-ext.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js', '/css/projects-bundle.css',
      ]
      for (const b of banned) {
        if (prjHtml.includes(b)) problems.push('projects.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the two kept vendors + the filters form's
      // htmx + alpine surface (the ONE x-data) + the list mount + the
      // view/sort/filters controls + the saved-filter chips row + the
      // page's own controller + the i18n trio + the restored chrome tags
      // + the veil + the rail mount + the FAB stack + the desktop-owned
      // inserts.
      const kept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        'data-i18n="a11y.skipToMain"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/vendor/alpine.min.js" defer></script>',
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/projects-page.js?v=9" defer></script>',
        'class="row filters"', 'hx-get="/api/projects"', 'hx-target="#project-list"',
        'hx-include="form.filters"', 'x-data="{ tags: [] }"', 'x-init="fetch(\'/api/tags\')',
        'id="project-list"', 'id="list-loading"', 'id="view-select-sel"',
        'id="sort-select-sel"', 'id="saved-filters"', 'id="save-filter-btn"',
        'data-i18n="pages.projects"',
        '<div data-nav></div>', 'class="fab-stack"', 'data-fab-toggle', 'data-projectquickadd',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        // the desktop-owned inserts
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
      ]
      for (const k of kept) {
        if (!prjHtml.includes(k)) problems.push('projects.html: the M11 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx (the head's first KEPT script),
      // and the restored chrome follows it (queue.js/app.js after htmx).
      const pThemeIdx = prjHtml.indexOf('/js/desktop-theme.js')
      const pShimIdx = prjHtml.indexOf('/js/desktop-shim.js')
      const pAudioIdx = prjHtml.indexOf('/js/desktop-audio.js')
      const pWakeIdx = prjHtml.indexOf('/js/desktop-wake.js')
      const pLoginIdx = prjHtml.indexOf('/js/desktop-login.js')
      const pNavIdx = prjHtml.indexOf('/js/desktop-nav.js')
      const pFirstKeptIdx = prjHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const pQueueIdx = prjHtml.indexOf('/js/queue.js?v=5')
      const pAppIdx = prjHtml.indexOf('/js/app.js?v=242')
      if (!(pThemeIdx !== -1 && pShimIdx !== -1 && pAudioIdx !== -1 && pWakeIdx !== -1 && pLoginIdx !== -1 && pNavIdx !== -1 && pFirstKeptIdx !== -1 && pQueueIdx !== -1 && pAppIdx !== -1 &&
          pThemeIdx < pShimIdx && pShimIdx < pAudioIdx && pAudioIdx < pWakeIdx && pWakeIdx < pLoginIdx && pLoginIdx < pNavIdx && pNavIdx < pFirstKeptIdx && pFirstKeptIdx < pQueueIdx && pQueueIdx < pAppIdx)) {
        problems.push('projects.html: desktop-theme.js → desktop-shim.js → desktop-audio.js → desktop-wake.js → desktop-login.js → desktop-nav.js → htmx → queue.js → app.js order broken (got indices ' + pThemeIdx + '/' + pShimIdx + '/' + pAudioIdx + '/' + pWakeIdx + '/' + pLoginIdx + '/' + pNavIdx + '/' + pFirstKeptIdx + '/' + pQueueIdx + '/' + pAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the ONE bundle link BEFORE the manrope
      // sheet; the login css after manrope; the re-linked wand sheet after
      // that (the projects-bundle's own 20th part, the sparks cascade
      // shape).
      const pBundleIdx = prjHtml.indexOf('/css/board-bundle.css?v=15')
      const pManropeIdx = prjHtml.indexOf('/vendor/manrope/font-face.css')
      const pLoginCssIdx = prjHtml.indexOf('/css/desktop-login.css?v=3')
      const pWandCssIdx = prjHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(pBundleIdx !== -1 && pManropeIdx !== -1 && pLoginCssIdx !== -1 && pWandCssIdx !== -1 &&
          pBundleIdx < pManropeIdx && pManropeIdx < pLoginCssIdx && pLoginCssIdx < pWandCssIdx)) {
        problems.push('projects.html: the CSS cascade shape broken — bundle → manrope → desktop-login → magic-wand.css (got indices ' + pBundleIdx + '/' + pManropeIdx + '/' + pLoginCssIdx + '/' + pWandCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE (spec §9.1): every local href/src in the
      // generated page must resolve under dist. The exempted ROUTE hrefs:
      // /kanban (the back link — Lane A) + /notes.html (the FAB's New
      // note item — a Lane A doc-lane route, the sparks exemption's own
      // class).
      const refReP = /(?:href|src)="([^"]+)"/g
      let mP
      while ((mP = refReP.exec(prjHtml)) !== null) {
        const ref = mP[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban' || clean === '/notes.html' || clean === '/notes') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('projects.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller is parseable + carries its real
      // surface tripwires: the five views' grammar, the tags chips fetch,
      // the reorder + the edit/delete context-menu arms, and the
      // reloadList grammar — all through native fetch + htmx.ajax (the
      // S17b law, ZERO seam patches).
      const pPageJs = readDistText(outDir, 'js/projects-page.js')
      if (!pPageJs.includes("'/api/projects/reorder'")) problems.push("js/projects-page.js: the drag-reorder arm literal missing (the page's own surface — Lane C until the clients round)")
      if (!pPageJs.includes("'/api/projects/' + id + '/restore'")) problems.push('js/projects-page.js: the Undo-restore arm literal missing (the owned S17 write)')
      if (!pPageJs.includes("window.htmx.ajax('GET', '/api/projects'")) problems.push("js/projects-page.js: the htmx.ajax reload literal missing (the kept-htmx transport)")
      if (pPageJs.includes("location.href='/login.html'")) problems.push('js/projects-page.js: a login redirect appeared (record the seam or re-check; the island login gate owns the boot)')
      if (pPageJs.includes('applyTheme')) problems.push('js/projects-page.js: a theme clobber appeared (record the seam or re-check; desktop-theme.js owns the pre-paint)')
    }
  }

  // The login gate (guide §5.5): the markup + both desktop-owned files must be
  // exactly what this script generates — a hand-edit anywhere in the chain fails here.
  for (const kept of ['id="login-gate"', 'id="login-gate-form"', 'class="auth-split"', 'class="auth-visual"', 'class="auth-form"', 'src="/logo-dark.png"', 'data-i18n="auth.welcomeBack"', 'data-i18n="auth.signIn"', 'rel="icon" type="image/svg+xml" href="/icon.svg"', 'css/desktop-login.css',
    // 0076 (password recovery): the gate's recovery card rides the same drift control.
    'id="login-gate-recover"', 'id="recover-gate"', 'id="recover-request-form"', 'id="recover-confirm-form"', 'id="recover-gate-code"', 'id="recover-back"', 'data-i18n="auth.forgotPassword"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the login gate is missing "' + kept + '"')
  }
  const loginJs = fileMap['js/desktop-login.js'] || ''
  if (!loginJs.includes('window.__hibanaMe')) problems.push('js/desktop-login.js: the __hibanaMe language hook is missing')
  // 0076 (password recovery): the recovery card is wired to BOTH Go bindings,
  // at SUBMIT time (the v0.1.1 lesson), with the EN/FA pair the card localizes live.
  if (!loginJs.includes("resolveBoundMethod('RecoverRequest')")) problems.push('js/desktop-login.js: the recovery request step must resolve the Go RecoverRequest binding at submit time')
  if (!loginJs.includes("resolveBoundMethod('RecoverConfirm')")) problems.push('js/desktop-login.js: the recovery confirm step must resolve the Go RecoverConfirm binding at submit time')
  if (!loginJs.includes('RECOVER_STR')) problems.push('js/desktop-login.js: the recovery card EN/FA string pair is missing')
  if (!loginJs.includes('بازیابی رمز عبور')) problems.push('js/desktop-login.js: the recovery card FA title is missing')
  if (!loginJs.includes("EventsOn('hibana:auth-required'")) problems.push('js/desktop-login.js: the session-expiry listener is missing')
  if (!loginJs.includes('bridgeLogin(login, password)')) problems.push('js/desktop-login.js: the form is not wired to the Go Login binding')
  if (!loginJs.includes("var bridgeLogin = resolveBoundMethod('Login')")) problems.push('js/desktop-login.js: the bridge must resolve at SUBMIT time (the v0.1.1 parse-time snapshot lesson), not at parse time')
  const loginCss = fileMap['css/desktop-login.css'] || ''
  if (!loginCss.includes("html[data-desktop-authed='true'] .login-gate")) problems.push("css/desktop-login.css: the first-paint visibility rule is missing")

  // The v0.1.5 theme round (S216 — the dark-mode + toggle ask): BOTH toggle surfaces
  // must exist in the markup, and the generated controller must resolve the Go
  // SetTheme binding at CLICK time (the v0.1.1 parse-time lesson) + listen for the
  // tray-driven hibana:theme event.
  for (const kept of ['id="db-theme-toggle"', 'class="theme-floater"', 'data-i18n-aria-label="nav.themeHint"', 'data-i18n-aria-label="auth.toggleTheme"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the theme round is missing "' + kept + '"')
  }
  const themeJs = fileMap['js/desktop-theme.js'] || ''
  if (!themeJs.includes("resolveBoundMethod('SetTheme')")) problems.push('js/desktop-theme.js: the toggles must resolve the Go SetTheme binding at CLICK time, not at parse time')
  if (!themeJs.includes("EventsOn('hibana:theme'")) problems.push('js/desktop-theme.js: the tray-driven hibana:theme listener is missing')

  // The v0.1.6 sync round (S217 — the physical, visible sync button ask) + the
  // v0.1.8 follow-up (the owner: "There is still No Sync button" — the ghost icon
  // did not read as one): the button must now be the LABELED FILL-COLORED CTA
  // pill (class small db-sync-cta + the #db-sync-btn-label span) sitting right
  // AFTER Labels and BEFORE the theme toggle ("next to sprints and labels"); the
  // modal ids must exist, the controller must resolve the Go SyncNow binding at
  // CLICK time and relay the hibana:sync-progress events, and the "will not
  // vanish" success copy must ship in BOTH languages.
  // The v0.1.21 per-card sync badge round (hibana-sync-status-spec §9): the Sync
  // button's count must derive from the island's OWN tracker (ONE source with the
  // cards' badges) — never a second tally.
  {
    const dsJs = fileMap['js/desktop-sync.js'] || ''
    if (!dsJs.includes('window.HibanaSyncState')) problems.push('js/desktop-sync.js: the Sync button must subscribe to the island\'s HibanaSyncState (the per-card badge round, spec §9 one-source rule)')
    if (!dsJs.includes('db-sync-count')) problems.push('js/desktop-sync.js: the §9 count badge element is missing')
    if (!dsJs.includes('hasSyncing')) problems.push('js/desktop-sync.js: the rotation cue (hasSyncing) is missing')
    const dsCss = fileMap['css/desktop-sync.css'] || ''
    if (!dsCss.includes('.db-sync-count')) problems.push('css/desktop-sync.css: the §9 count badge styles are missing')
  }
  for (const kept of ['id="db-sync-button"', 'class="small db-sync-cta"', 'id="db-sync-btn-label"', 'id="db-sync-dialog"', 'id="db-sync-steps"', 'id="db-sync-panel"', 'aria-label="Sync now"', 'id="db-sync-x"', 'data-i18n-aria-label="common.close"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the sync round is missing "' + kept + '"')
  }
  {
    const labelsIdx = indexHtml.indexOf('id="db-labels-btn"')
    const syncIdx = indexHtml.indexOf('id="db-sync-button"')
    const themeIdx = indexHtml.indexOf('id="db-theme-toggle"')
    if (!(labelsIdx !== -1 && syncIdx > labelsIdx && themeIdx > syncIdx)) {
      problems.push('index.html: the Sync button must sit right after Labels and before the theme toggle (the owner ask: next to Sprints and Labels) — got labels@' + labelsIdx + ', sync@' + syncIdx + ', theme@' + themeIdx)
    }
  }
  const syncJs = fileMap['js/desktop-sync.js'] || ''
  if (!syncJs.includes("resolveBoundMethod('SyncNow')")) problems.push('js/desktop-sync.js: the button must resolve the Go SyncNow binding at CLICK time (the v0.1.1 parse-time snapshot lesson)')
  if (!syncJs.includes("EventsOn('hibana:sync-progress'")) problems.push('js/desktop-sync.js: the hibana:sync-progress step relay listener is missing')
  // M4 (offline-1to1 Phase 1): G11 — the media queue counts in the badge +
  // the quiet line + the sheet; G14 — sync-status §9's markAllSyncing has its
  // caller (the honest-deviation record is retired).
  if (!syncJs.includes('mediaWaiting')) problems.push('js/desktop-sync.js: the M4 media counts (G11) are missing — the badge + the quiet line + the sheet must count pending uploads')
  if (!syncJs.includes('markAllSyncingPerSpec9')) problems.push('js/desktop-sync.js: the §9 markAllSyncing caller (G14, D-05) is missing')
  if (syncJs.includes('HONEST DEVIATION, recorded')) problems.push('js/desktop-sync.js: the v0.1.21 honest-deviation record must be RETIRED (the M4 §9 implementation replaced it — G14)')

  // S14 (spec §8.5 — the Sync sheet's data surface + the quiet line): the
  // details section, the three bindings, the status line, and their styles
  // must survive every regeneration (the PW-H lesson: URL probes prove pages
  // work — element tripwires prove affordances EXIST).
  for (const kept of ['id="db-sync-details"', 'id="db-sync-last"', 'id="db-sync-areas"', 'id="db-sync-media"', 'id="db-sync-held-list"', 'id="db-sync-dead-list"', 'id="db-sync-conflicts-list"', 'id="db-sync-line"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the S14 sheet element is missing: ' + kept)
  }
  const s14Js = fileMap['js/desktop-sync.js'] || ''
  for (const needle of ["resolveBoundMethod('SyncStatus')", "resolveBoundMethod('RetryOutboxOp')", "resolveBoundMethod('ResolveConflictAction')", 'function paintStatus', 'updateLine', 'data-sync-retry-op', 'data-sync-conflict', "resolveBoundMethod('OutboxStatus')", 'hibana:outbox', 'function totalWaiting', 'function applyOutbox', 'function paintBadgeNodes']) {
    if (!s14Js.includes(needle)) problems.push('js/desktop-sync.js: the S14 sheet wiring is missing: ' + needle)
  }
  const s14Css = fileMap['css/desktop-sync.css'] || ''
  for (const needle of ['.db-sync-line', '.db-sync-details', '.db-sync-ops', 'prefers-reduced-motion']) {
    if (!s14Css.includes(needle)) problems.push('css/desktop-sync.css: the S14 sheet styles are missing: ' + needle)
  }
  if (!syncJs.includes('db-sync-btn-label')) problems.push('js/desktop-sync.js: the visible Sync label localization hook is missing (the v0.1.8 labeled-button ask)')
  if (!syncJs.includes('they will not vanish.')) problems.push('js/desktop-sync.js: the EN "will not vanish" success copy is missing')
  if (!syncJs.includes('از بین نمی')) problems.push('js/desktop-sync.js: the FA "will not vanish" success copy is missing')
  const syncCss = fileMap['css/desktop-sync.css'] || ''
  if (!syncCss.includes('#db-sprint-link')) problems.push('css/desktop-sync.css: the Sprints/Labels twin-sizing rule is missing (the v0.1.8 "same size" ask)')
  if (!syncCss.includes('#db-sync-button')) problems.push('css/desktop-sync.css: the toolbar Sync CTA pill rule is missing (the v0.1.8 fill-colored ask)')
  // THE v0.1.15 COMPLETE-FACTS FIX (the owner ask: "the modal is not complete
  // and needs fix"): the step notes are the round's LIVE PROOF ("signed in as
  // …", "7 project(s) · 7 board(s)") — they must OWN a full-width line under
  // the label and WRAP. The old 60%-cap ellipsis cut every fact mid-word.
  if (!syncCss.includes('grid-template-columns: auto 1fr')) problems.push('css/desktop-sync.css: the step row must be the mark + (label, note) grid (the v0.1.15 complete-facts fix)')
  if (!syncCss.includes('overflow-wrap: anywhere')) problems.push('css/desktop-sync.css: the step note must wrap anywhere (the v0.1.15 complete-facts fix — an email must never stretch or clip the card)')
  if (/\.db-sync-note[^}]*text-overflow: ellipsis/.test(syncCss.replace(/\s+/g, ' '))) problems.push('css/desktop-sync.css: the step note must NEVER ellipsize (the v0.1.15 complete-facts fix — the facts are the proof; the S14 quiet line is a capped chip and MAY)')
  if (!fs.existsSync(path.join(outDir, 'css/desktop-sync.css'))) problems.push('css/desktop-sync.css: missing from dist')

  // The v0.1.9 sign-out round (the owner ask: "It must also have option of logout
  // and enter with a new account"): the toolbar's account zone must exist — a
  // VISIBLE, LABELED ghost Log out button at the row's END (after the theme
  // toggle; the S220 lesson: an icon at the row's edge reads as nothing),
  // carrying the PIN'S OWN nav.signout label (EN 'Sign out' / FA 'خروج') via
  // data-i18n; the confirm dialog's ids must exist with the pin's own
  // common.cancel cancel; the controller must resolve the Go Logout binding
  // at CLICK time and reload into the login card on ok; and the body copy must
  // ship in BOTH languages.
  for (const kept of ['id="db-logout-button"', 'id="db-logout-btn-label"', 'data-i18n="nav.signout"', 'data-i18n-aria-label="nav.signout"', 'data-i18n="common.cancel"', 'id="db-logout-dialog"', 'id="db-logout-title"', 'id="db-logout-confirm"', 'id="db-logout-cancel"', 'id="db-logout-x"', 'id="db-logout-body"', 'id="db-logout-error"', 'css/desktop-logout.css',
    // The S186 CTA grammar: the confirm is the BARE <button> (the view's one
    // solid primary — the login gate's own "Sign in" shape), Cancel the
    // neutral secondary ahead of it.
    '<button type="button" id="db-logout-confirm" data-i18n="nav.signout">Sign out</button>']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the sign-out round is missing "' + kept + '"')
  }
  {
    const syncBtnIdx = indexHtml.indexOf('id="db-sync-button"')
    const themeBtnIdx = indexHtml.indexOf('id="db-theme-toggle"')
    const logoutBtnIdx = indexHtml.indexOf('id="db-logout-button"')
    if (!(syncBtnIdx !== -1 && themeBtnIdx > syncBtnIdx && logoutBtnIdx > themeBtnIdx)) {
      problems.push('index.html: the Log out button must sit at the row\'s END — after Sync and after the theme toggle (the account zone) — got sync@' + syncBtnIdx + ', theme@' + themeBtnIdx + ', logout@' + logoutBtnIdx)
    }
  }
  const logoutJs = fileMap['js/desktop-logout.js'] || ''
  if (!logoutJs.includes("resolveBoundMethod('Logout')")) problems.push('js/desktop-logout.js: the confirm must resolve the Go Logout binding at CLICK time (the v0.1.1 parse-time snapshot lesson)')
  if (!logoutJs.includes('location.reload()')) problems.push('js/desktop-logout.js: the ok-resolve must location.reload() into the login card (data-desktop-authed="false" at first paint)')
  if (!logoutJs.includes('sign in again any time to load them back.')) problems.push('js/desktop-logout.js: the EN sign-out body copy is missing')
  if (!logoutJs.includes('ابر هیبانا امن')) problems.push('js/desktop-logout.js: the FA sign-out body copy is missing')
  if (!logoutJs.includes("getElementById('db-logout-x')")) problems.push('js/desktop-logout.js: the S233 corner ✕ wiring is missing (the Cancel twin through delegation)')
  const logoutCss = fileMap['css/desktop-logout.css'] || ''
  if (!logoutCss.includes('#db-logout-button')) problems.push('css/desktop-logout.css: the toolbar Log out button rule is missing (the twin-metrics icon+label pill)')
  if (!fs.existsSync(path.join(outDir, 'css/desktop-logout.css'))) problems.push('css/desktop-logout.css: missing from dist')

  // The v0.1.11 new-project round (the owner ask: "Add ability to define a new
  // project, and get a kanban for it as well. this project then will be updated
  // in hibana's cloudflare as a new project."): the create dialog's ids must
  // exist with the PIN'S OWN i18n keys on every label (cmdk.newProject /
  // sparks.title / sparks.description / cat.quickAdd / common.cancel — the
  // logout round's data-i18n discipline); the controller must POST through the
  // shim seam with the client-minted idempotency id + the FIXED 'planning'
  // status (the switcher's list EXCLUDES sparks — a spark would vanish from
  // the very switcher it was created from), deep-link the fresh board on the
  // ok resolve, inject the switcher row via MutationObserver, intercept the
  // dead /projects.html links, and touch NO storage; the sheet must hide the
  // dead "All projects →" link + own the create-row accent.
  for (const kept of ['id="db-newproject-dialog"', 'id="db-newproject-title"', 'id="db-newproject-body"', 'id="db-newproject-title-input"', 'id="db-newproject-description"', 'id="db-newproject-error"', 'id="db-newproject-create"', 'id="db-newproject-cancel"', 'id="db-newproject-x"', 'id="db-newproject-form"',
    'data-i18n="cmdk.newProject"', 'data-i18n="sparks.title"', 'data-i18n="sparks.description"', 'data-i18n="cat.quickAdd"', 'data-i18n="common.cancel"', 'css/desktop-newproject.css',
    // The S186 CTA grammar: Create is the BARE <button> (the view's one solid
    // primary — the sign-out confirm's shape), Cancel the neutral secondary.
    '<button type="button" id="db-newproject-create" data-i18n="cat.quickAdd">Create</button>']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the new-project round is missing "' + kept + '"')
  }
  const newProjectJs = fileMap['js/desktop-newproject.js'] || ''
  if (!newProjectJs.includes("window.hibanaFetch('/api/projects'")) problems.push("js/desktop-newproject.js: the create must POST through the shim's fetch seam (window.hibanaFetch('/api/projects'))")
  if (!newProjectJs.includes("status: 'planning'")) problems.push("js/desktop-newproject.js: the fixed 'planning' status is missing (the switcher's list excludes sparks)")
  if (!newProjectJs.includes('crypto.randomUUID')) problems.push('js/desktop-newproject.js: the client-minted idempotency id is missing')
  if (!newProjectJs.includes('MutationObserver')) problems.push('js/desktop-newproject.js: the runtime switcher-row injection (MutationObserver) is missing')
  if (!newProjectJs.includes('a[href="/projects.html"]')) problems.push('js/desktop-newproject.js: the dead /projects.html link interception is missing')
  if (!newProjectJs.includes('location.assign(')) problems.push('js/desktop-newproject.js: the fresh-board deep-link boot (location.assign) is missing')
  if (!newProjectJs.includes('created on the Hibana cloud')) problems.push('js/desktop-newproject.js: the EN create body copy is missing')
  if (!newProjectJs.includes('ابر هیبانا')) problems.push('js/desktop-newproject.js: the FA create body copy is missing')
  if (!newProjectJs.includes("getElementById('db-newproject-x')")) problems.push('js/desktop-newproject.js: the S233 corner ✕ wiring is missing (the Cancel twin through delegation)')
  const newProjectCss = fileMap['css/desktop-newproject.css'] || ''
  if (!newProjectCss.includes('.db-switch-all { display: none; }')) problems.push('css/desktop-newproject.css: the dead All-projects link hide rule is missing (the desktop serves no projects page)')
  if (!newProjectCss.includes('.db-switch-new')) problems.push('css/desktop-newproject.css: the switcher New-project row accent rule is missing')
  if (!newProjectCss.includes('.db-newproject-actions')) problems.push('css/desktop-newproject.css: the dialog actions row rule is missing')
  if (!fs.existsSync(path.join(outDir, 'css/desktop-newproject.css'))) problems.push('css/desktop-newproject.css: missing from dist')

  // The v0.1.12 refresh round (the owner ask: "I tried something, deleted
  // something from hibana, clicked sync on the app, but it didn't got deleted.
  // it seems we need a refresh button"): the toolbar's Refresh button — the
  // pull-to-screen affordance — must sit right after the Sync CTA and before
  // the theme toggle (Sprints | Labels | Sync | Refresh | theme | Log out), a
  // VISIBLE, LABELED ghost (the S220 lesson + the row's grammar: Sync stays
  // the ONE colored action) carrying the desktop-owned EN/FA pair; the
  // controller must re-boot the island on click (location.reload); and the
  // sync modal grew the same reflex — the outcome's `pulled` count reaches
  // desktop-sync.js, the ok panel names the updated boards, and the native
  // close listener (Done/Esc) reloads the island so the deletions pulled by
  // the round reach the VISIBLE board.
  for (const kept of ['id="db-refresh-button"', 'id="db-refresh-btn-label"', 'aria-label="Refresh board"', 'css/desktop-refresh.css']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the refresh round is missing "' + kept + '"')
  }
  {
    const syncBtnIdx = indexHtml.indexOf('id="db-sync-button"')
    const refreshBtnIdx = indexHtml.indexOf('id="db-refresh-button"')
    const themeBtnIdx = indexHtml.indexOf('id="db-theme-toggle"')
    if (!(syncBtnIdx !== -1 && refreshBtnIdx > syncBtnIdx && themeBtnIdx > refreshBtnIdx)) {
      problems.push('index.html: the Refresh button must sit right after the Sync CTA and before the theme toggle — got sync@' + syncBtnIdx + ', refresh@' + refreshBtnIdx + ', theme@' + themeBtnIdx)
    }
  }
  const refreshJs = fileMap['js/desktop-refresh.js'] || ''
  if (!refreshJs.includes('location.reload()')) problems.push('js/desktop-refresh.js: the click must re-boot the island (location.reload — board-page.js\'s pushState\'d ?project= re-enters the same board)')
  if (!refreshJs.includes('db-refresh-btn-label')) problems.push('js/desktop-refresh.js: the visible Refresh label localization hook is missing')
  if (!refreshJs.includes("getAttribute('data-busy'") && !refreshJs.includes("setAttribute('data-busy'")) problems.push('js/desktop-refresh.js: the busy-state spin hook is missing')
  if (!refreshJs.includes('Refresh board')) problems.push('js/desktop-refresh.js: the EN label pair is missing')
  if (!refreshJs.includes('به‌روزرسانی')) problems.push('js/desktop-refresh.js: the FA label pair is missing')
  const refreshCss = fileMap['css/desktop-refresh.css'] || ''
  if (!refreshCss.includes('#db-refresh-button')) problems.push('css/desktop-refresh.css: the toolbar Refresh button rule is missing (the twin-metrics icon+label pill)')
  if (!fs.existsSync(path.join(outDir, 'css/desktop-refresh.css'))) problems.push('css/desktop-refresh.css: missing from dist')
  if (!syncJs.includes('out.pulled > 0')) problems.push('js/desktop-sync.js: the v0.1.12 pulled count must drive the ok panel\'s updated-boards fact + the close-time reload')
  if (!syncJs.includes("addEventListener('close'")) problems.push('js/desktop-sync.js: the native close listener (Done/Esc) must carry the pulled-boards reload')
  if (!syncJs.includes('received from the cloud')) problems.push('js/desktop-sync.js: the EN pulled-changes fact is missing (S14 re-record: the delta counts ROWS)')
  if (!syncJs.includes('از ابر هیبانا دریافت شد')) problems.push('js/desktop-sync.js: the FA pulled-changes fact is missing (S14 re-record: the delta counts ROWS)')

  // The v0.1.13 sound round (the owner ask: "I want some sound engineering,
  // some modern, futurist and low-key sounds. for this: 1. when you login.
  // 2. when you delete a task 3. when you fulfill a tasks 4. when you move
  // a task to another state 5. when syncing complete. also in modal i want
  // syncing animation with icons and animation"): the sound engine must
  // exist as a generated file carrying the five cues + the seam observer
  // (2w) THE M14 CLIENTS EMBED (the Tier-3 clients round part 3 — decision
  // 138's rung 3): the client-work home joins the island. The S24
  // kept-htmx shape (the page's OWN transport: #client-body's hx-get + the
  // fragment's own hx- arms), the page's own controller verbatim (native
  // fetch through the router — the S17b law), and the Lane B read family
  // owned earlier this round.
  {
    const cliHtml = fileMap['clients.html'] || ''
    if (!cliHtml) {
      problems.push('clients.html: missing from dist (the M14 clients embed)')
    } else {
      // (a) NO stripped chrome remains: the web shell scripts + the 19
      // individual shared-sheet links. htmx is NOT banned (the page's own
      // transport).
      const cliBanned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js',
        '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of cliBanned) {
        if (cliHtml.includes(b)) problems.push('clients.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the htmx keep + the page's own transport
      // surface (#client-body's hx-get) + the page's own controller + the
      // restored chrome chain + the i18n duo + the desktop-owned inserts.
      const cliKept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/clients-page.js?v=4" defer></script>',
        'id="client-body"', 'hx-get="/api/clients"', 'hx-trigger="load"', 'hx-swap="innerHTML"',
        'class="shell"', 'id="main"', 'data-clientquickadd',
        'data-i18n="pages.clients"',
        '<div data-nav></div>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
        'class="theme-floater"',
      ]
      for (const k of cliKept) {
        if (!cliHtml.includes(k)) problems.push('clients.html: the M14 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx; the restored chrome after it.
      const cThemeIdx = cliHtml.indexOf('/js/desktop-theme.js')
      const cShimIdx = cliHtml.indexOf('/js/desktop-shim.js')
      const cAudioIdx = cliHtml.indexOf('/js/desktop-audio.js')
      const cWakeIdx = cliHtml.indexOf('/js/desktop-wake.js')
      const cLoginIdx = cliHtml.indexOf('/js/desktop-login.js')
      const cNavIdx = cliHtml.indexOf('/js/desktop-nav.js')
      const cFirstKeptIdx = cliHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const cQueueIdx = cliHtml.indexOf('/js/queue.js?v=5')
      const cAppIdx = cliHtml.indexOf('/js/app.js?v=242')
      if (!(cThemeIdx !== -1 && cShimIdx !== -1 && cAudioIdx !== -1 && cWakeIdx !== -1 && cLoginIdx !== -1 && cNavIdx !== -1 && cFirstKeptIdx !== -1 && cQueueIdx !== -1 && cAppIdx !== -1 &&
          cThemeIdx < cShimIdx && cShimIdx < cAudioIdx && cAudioIdx < cWakeIdx && cWakeIdx < cLoginIdx && cLoginIdx < cNavIdx && cNavIdx < cFirstKeptIdx && cFirstKeptIdx < cQueueIdx && cQueueIdx < cAppIdx)) {
        problems.push('clients.html: the desktop chain order broken (got indices ' + cThemeIdx + '/' + cShimIdx + '/' + cAudioIdx + '/' + cWakeIdx + '/' + cLoginIdx + '/' + cNavIdx + '/' + cFirstKeptIdx + '/' + cQueueIdx + '/' + cAppIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the bundle before manrope; the login
      // css after it.
      const cBundleIdx = cliHtml.indexOf('/css/board-bundle.css?v=15')
      const cManropeIdx = cliHtml.indexOf('/vendor/manrope/font-face.css')
      const cLoginCssIdx = cliHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(cBundleIdx !== -1 && cManropeIdx !== -1 && cLoginCssIdx !== -1 &&
          cBundleIdx < cManropeIdx && cManropeIdx < cLoginCssIdx)) {
        problems.push('clients.html: the CSS cascade shape broken (got indices ' + cBundleIdx + '/' + cManropeIdx + '/' + cLoginCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route).
      const refReC = /(?:href|src)="([^"]+)"/g
      let mC
      while ((mC = refReC.exec(cliHtml)) !== null) {
        const ref = mC[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('clients.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller is parseable + seam-free (native
      // fetch through the router) + the quick-add's create rides the
      // owned S17 family + the dup-check the owned S24 read.
      const cliJs = readDistText(outDir, 'js/clients-page.js')
      if (!cliJs.includes('/api/projects/duplicate-check')) problems.push('js/clients-page.js: the duplicate-check read literal missing (the owned S24 read)')
      if (!cliJs.includes("'/api/projects'")) problems.push('js/clients-page.js: the client-project create must ride POST /api/projects (the owned S17 family)')
      if (!cliJs.includes('data-clientquickadd')) problems.push('js/clients-page.js: the quick-add delegation marker missing')
      if (!cliJs.includes('#task-')) problems.push('js/clients-page.js: the #task- deep-link consumption missing (the rail Coming-up + the calendar rows land here)')
    }
  }

  // (2wb) THE M17b CANVAS + WHITEBOARD EMBEDS (decision 138's ladder rung 3's
  // second half): the two boards join the island — the FIRST embeds with
  // ZERO kept vendors (both pages are Alpine-free AND htmx-free: the head's
  // first KEPT script is fabric.min.js and the desktop chain anchors before
  // it). The pages' own controller trios (history.js + sticky.js + the
  // board controller) ride verbatim beside the restored chrome; queue.js
  // keeps its verbatim contract (the flush POSTs the M17-owned Lane B sync
  // arm; the badge paints [data-syncbadge] inside the mounted rail).
  {
    const cvHtml = fileMap['canvas.html'] || ''
    if (!cvHtml) {
      problems.push('canvas.html: missing from dist (the M17b canvas embed)')
    } else {
      // (a) NO stripped chrome remains: BOTH vendors + the web shell + the
      // 19 individual shared-sheet links. htmx IS banned on this page (zero
      // hx- attributes — the first embed to ban it).
      const cvBanned = [
        '/vendor/htmx.min.js', '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/hib-init.js', '/js/mobile-nav.js', '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of cvBanned) {
        if (cvHtml.includes(b)) problems.push('canvas.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the fabric engine + the page's own controller
      // chain + the restored chrome + queue.js (the page's own offline queue)
      // + the i18n duo + the desktop-owned inserts + the page's own mounts.
      const cvKept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        '<script src="/vendor/fabric.min.js?v=2" defer></script>',
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/history.js?v=1" defer></script>',
        '<script src="/js/sticky.js?v=1" defer></script>',
        '<script src="/js/canvas.js?v=38" defer></script>',
        'class="canvas-page"', 'id="canvas-toolbar"', 'id="canvas-wrap"',
        'data-i18n="nav.canvas"',
        "new Event('hibana-canvas-init')",
        '<div data-nav></div>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/vendor/bebas-note/font-face.css">',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      ]
      for (const k of cvKept) {
        if (!cvHtml.includes(k)) problems.push('canvas.html: the M17b embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE fabric (the first KEPT script); the
      // restored chrome + the page's own trio after it.
      const cvThemeIdx = cvHtml.indexOf('/js/desktop-theme.js')
      const cvShimIdx = cvHtml.indexOf('/js/desktop-shim.js')
      const cvAudioIdx = cvHtml.indexOf('/js/desktop-audio.js')
      const cvWakeIdx = cvHtml.indexOf('/js/desktop-wake.js')
      const cvLoginIdx = cvHtml.indexOf('/js/desktop-login.js')
      const cvNavIdx = cvHtml.indexOf('/js/desktop-nav.js')
      const cvFabricIdx = cvHtml.indexOf('<script src="/vendor/fabric.min.js?v=2" defer></script>')
      const cvQueueIdx = cvHtml.indexOf('/js/queue.js?v=5')
      const cvAppIdx = cvHtml.indexOf('/js/app.js?v=242')
      const cvControllerIdx = cvHtml.indexOf('/js/canvas.js?v=38')
      if (!(cvThemeIdx !== -1 && cvShimIdx !== -1 && cvAudioIdx !== -1 && cvWakeIdx !== -1 && cvLoginIdx !== -1 && cvNavIdx !== -1 && cvFabricIdx !== -1 && cvQueueIdx !== -1 && cvAppIdx !== -1 && cvControllerIdx !== -1 &&
          cvThemeIdx < cvShimIdx && cvShimIdx < cvAudioIdx && cvAudioIdx < cvWakeIdx && cvWakeIdx < cvLoginIdx && cvLoginIdx < cvNavIdx && cvNavIdx < cvFabricIdx && cvFabricIdx < cvQueueIdx && cvQueueIdx < cvAppIdx && cvAppIdx < cvControllerIdx)) {
        problems.push('canvas.html: the desktop chain order broken (got indices ' + cvThemeIdx + '/' + cvShimIdx + '/' + cvAudioIdx + '/' + cvWakeIdx + '/' + cvLoginIdx + '/' + cvNavIdx + '/' + cvFabricIdx + '/' + cvQueueIdx + '/' + cvAppIdx + '/' + cvControllerIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the bundle before manrope; the login css
      // after it; the bebas sheet stays after manrope (the boards' own font).
      const cvBundleIdx = cvHtml.indexOf('/css/board-bundle.css?v=15')
      const cvManropeIdx = cvHtml.indexOf('/vendor/manrope/font-face.css')
      const cvLoginCssIdx = cvHtml.indexOf('/css/desktop-login.css?v=3')
      const cvBebasIdx = cvHtml.indexOf('/vendor/bebas-note/font-face.css')
      if (!(cvBundleIdx !== -1 && cvManropeIdx !== -1 && cvLoginCssIdx !== -1 && cvBebasIdx !== -1 &&
          cvBundleIdx < cvManropeIdx && cvManropeIdx < cvLoginCssIdx && cvManropeIdx < cvBebasIdx)) {
        problems.push('canvas.html: the CSS cascade shape broken (got indices ' + cvBundleIdx + '/' + cvManropeIdx + '/' + cvLoginCssIdx + '/' + cvBebasIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route).
      const refReV = /(?:href|src)="([^"]+)"/g
      let mV
      while ((mV = refReV.exec(cvHtml)) !== null) {
        const ref = mV[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('canvas.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller is parseable + seam-free (native
      // fetch through the router) + the family's arms are the M17-owned
      // reads/writes + the promote rides Lane C direct.
      const cvJs = readDistText(outDir, 'js/canvas.js')
      if (!cvJs.includes("send(`/api/canvas?${q}`)")) problems.push('js/canvas.js: the viewport read literal missing (the M17-owned GET /api/canvas family)')
      if (!cvJs.includes('/api/canvas/elements/')) problems.push('js/canvas.js: the promote arm literal missing (Lane C — decision 154c: the web sends it direct, never queued)')
      if (!cvJs.includes("window.hibanaQueue.enqueue({ kind: 'canvas', op, data })")) problems.push('js/canvas.js: the queue enqueue literal missing (the page\'s own verbatim contract)')
      if (!cvJs.includes("hibana-canvas-init")) problems.push('js/canvas.js: the page\'s own boot event listener missing (the Alpine-free boot — decision 153a)')
    }
  }
  // WEB-11 (#11): the whiteboard embed is RETIRED with the web's page —
  // whiteboard.html + js/whiteboard.js left the island at this pin.
  {
    const galHtml = fileMap['gallery.html'] || ''
    if (!galHtml) {
      problems.push('gallery.html: missing from dist (the M18 gallery embed)')
    } else {
      // (a) NO stripped chrome remains: BOTH vendors + the web shell +
      // boot.js + the 19 individual shared-sheet links.
      const galBanned = [
        '/vendor/htmx.min.js', '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js', '/js/install-prompt.js',
        '/css/variables.css', '/css/base.css', '/css/layout.css', '/css/dashboard.css',
        '/css/dashboard-todo.css', '/css/components.css', '/css/canvas.css',
        '/css/quicknotes.css', '/css/to-do-list.css', '/css/polish-ui.css',
        '/css/calendar.css', '/css/notifications.css', '/css/polish-batch.css',
        '/css/project-header.css', '/css/devboard.css', '/css/misc.css',
        '/css/themes.css', '/css/claude-dark-theme.css', '/css/rtl.css',
      ]
      for (const b of galBanned) {
        if (galHtml.includes(b)) problems.push('gallery.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the restored chrome chain (app + touch-drag +
      // nav + palette + zen + micro + go-to + the i18n duo + magic-wand — a
      // REAL page feature, the note editor's [data-magic] textarea) + the
      // page's own controller + the desktop-owned inserts + the page's own
      // mounts (the grid, the stats meter, the tools row, the Delete All).
      const galKept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/gallery-page.js?v=16" defer></script>',
        'id="gallery-grid"', 'id="gallery-stats"', 'class="row gallery-tools"',
        'id="gallery-delete-all-btn"', 'data-i18n="gallery.title"',
        '<div data-nav></div>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      ]
      for (const k of galKept) {
        if (!galHtml.includes(k)) problems.push('gallery.html: the M18 embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE app.js (the head's first KEPT script);
      // the restored chrome + the page's own controller after it.
      const gThemeIdx = galHtml.indexOf('/js/desktop-theme.js')
      const gShimIdx = galHtml.indexOf('/js/desktop-shim.js')
      const gAudioIdx = galHtml.indexOf('/js/desktop-audio.js')
      const gWakeIdx = galHtml.indexOf('/js/desktop-wake.js')
      const gLoginIdx = galHtml.indexOf('/js/desktop-login.js')
      const gNavIdx = galHtml.indexOf('/js/desktop-nav.js')
      const gAppIdx = galHtml.indexOf('<script src="/js/app.js?v=242" defer></script>')
      const gControllerIdx = galHtml.indexOf('/js/gallery-page.js?v=16')
      if (!(gThemeIdx !== -1 && gShimIdx !== -1 && gAudioIdx !== -1 && gWakeIdx !== -1 && gLoginIdx !== -1 && gNavIdx !== -1 && gAppIdx !== -1 && gControllerIdx !== -1 &&
          gThemeIdx < gShimIdx && gShimIdx < gAudioIdx && gAudioIdx < gWakeIdx && gWakeIdx < gLoginIdx && gLoginIdx < gNavIdx && gNavIdx < gAppIdx && gAppIdx < gControllerIdx)) {
        problems.push('gallery.html: the desktop chain order broken (got indices ' + gThemeIdx + '/' + gShimIdx + '/' + gAudioIdx + '/' + gWakeIdx + '/' + gLoginIdx + '/' + gNavIdx + '/' + gAppIdx + '/' + gControllerIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the bundle before manrope; the login css
      // after it.
      const gBundleIdx = galHtml.indexOf('/css/board-bundle.css?v=15')
      const gManropeIdx = galHtml.indexOf('/vendor/manrope/font-face.css')
      const gLoginCssIdx = galHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(gBundleIdx !== -1 && gManropeIdx !== -1 && gLoginCssIdx !== -1 &&
          gBundleIdx < gManropeIdx && gManropeIdx < gLoginCssIdx)) {
        problems.push('gallery.html: the CSS cascade shape broken (got indices ' + gBundleIdx + '/' + gManropeIdx + '/' + gLoginCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route).
      const refReG = /(?:href|src)="([^"]+)"/g
      let mG
      while ((mG = refReG.exec(galHtml)) !== null) {
        const ref = mG[1]
        if (/^(https?)?:\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('gallery.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller is parseable + seam-free (native
      // fetch through the router) + the family's arms are the round's own
      // reads/writes (the M18 listing + the tile lane + the S17 write arms).
      const galJs = readDistText(outDir, 'js/gallery-page.js')
      if (!galJs.includes("fetch('/api/media')")) problems.push('js/gallery-page.js: the listing read literal missing (the M18-owned GET /api/media over the mirror JOIN)')
      if (!galJs.includes("'/file?variant=thumb'")) problems.push('js/gallery-page.js: the lazy thumb tile literal missing (the cache lane\'s file GET family)')
      if (!galJs.includes("fetch('/api/screenshots/'")) problems.push('js/gallery-page.js: the per-shot write arms literal missing (the S17-owned PATCH/DELETE family)')
      if (!galJs.includes("fetch('/api/media/screenshots', { method: 'DELETE' })")) problems.push('js/gallery-page.js: the Delete All literal missing (the S17-owned purge arm)')
      if (!galJs.includes("grid.setAttribute('aria-busy'")) problems.push('js/gallery-page.js: the aria-busy contract literal missing (the v0.1.80 DECODE lesson\'s own surface)')
    }
  }


  // (M22b) THE PROJECT DETAIL EMBED (decision 160's split — the round's own
  // page): the project detail page joins the island as the DEEPEST gateway
  // surface's close (its whole body rides the Lane B fragment this round).
  // alpine + idiomorph STRIP (zero x-data, zero hx-morph — the M17b
  // boards' class); htmx KEPT (the S24 sparks class — the page's own
  // transport); the body-tail controller family rides verbatim.
  {
    const prjHtml = fileMap['project.html'] || ''
    if (!prjHtml) {
      problems.push('project.html: missing from dist (the M22b project detail embed)')
    } else {
      // (a) NO stripped chrome remains: alpine + idiomorph + the web shell +
      // boot.js + the ONE bundle link.
      const prjBanned = [
        '/vendor/idiomorph-ext.min.js', '/vendor/alpine.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js', '/js/install-prompt.js',
        '/css/projects-bundle.css',
      ]
      for (const b of prjBanned) {
        if (prjHtml.includes(b)) problems.push('project.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own transport + the restored chrome
      // chain + the body-tail controller family + the desktop-owned
      // inserts + the page's own mounts (#project-body's hx-get with the
      // __ID__ placeholder — the page's own boot substitutes it, S75).
      const prjKept = [
        '<html lang="en">',
        'id="hibana-page-loader"',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/resume.js?v=15" defer></script>',
        '<script src="/js/magic-wand.js?v=17" defer></script>',
        '<script src="/js/image-resize.js?v=1" defer></script>',
        '<script src="/js/chip-render.js?v=15" defer></script>',
        '<script src="/js/sync-state.js?v=2" defer></script>',
        '<script src="/vendor/jalaali.min.js" defer></script>',
        '<script src="/js/devboard.js?v=43" defer></script>',
        '<script src="/js/project-page.js?v=94" defer></script>',
        'id="project-body"', 'hx-get="/api/projects/__ID__"', 'hx-trigger="load"',
        'class="pd-page"',
        '<div data-nav></div>',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        '<link rel="stylesheet" href="/css/magic-wand.css?v=7">',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      ]
      for (const k of prjKept) {
        if (!prjHtml.includes(k)) problems.push('project.html: the M22b embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx (the head's first KEPT script —
      // the S24 keep-class anchor law); the body-tail controller family
      // after the chrome.
      const pThemeIdx = prjHtml.indexOf('/js/desktop-theme.js')
      const pShimIdx = prjHtml.indexOf('/js/desktop-shim.js')
      const pAudioIdx = prjHtml.indexOf('/js/desktop-audio.js')
      const pWakeIdx = prjHtml.indexOf('/js/desktop-wake.js')
      const pLoginIdx = prjHtml.indexOf('/js/desktop-login.js')
      const pNavIdx = prjHtml.indexOf('/js/desktop-nav.js')
      const pHtmxIdx = prjHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const pAppIdx = prjHtml.indexOf('<script src="/js/app.js?v=242" defer></script>')
      const pControllerIdx = prjHtml.indexOf('/js/project-page.js?v=94')
      if (!(pThemeIdx !== -1 && pShimIdx !== -1 && pAudioIdx !== -1 && pWakeIdx !== -1 && pLoginIdx !== -1 && pNavIdx !== -1 && pHtmxIdx !== -1 && pAppIdx !== -1 && pControllerIdx !== -1 &&
          pThemeIdx < pShimIdx && pShimIdx < pAudioIdx && pAudioIdx < pWakeIdx && pWakeIdx < pLoginIdx && pLoginIdx < pNavIdx && pNavIdx < pHtmxIdx && pHtmxIdx < pAppIdx && pAppIdx < pControllerIdx)) {
        problems.push('project.html: the desktop chain order broken (got indices ' + pThemeIdx + '/' + pShimIdx + '/' + pAudioIdx + '/' + pWakeIdx + '/' + pLoginIdx + '/' + pNavIdx + '/' + pHtmxIdx + '/' + pAppIdx + '/' + pControllerIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the bundle before manrope; the login css
      // after it; the wand sheet after the login css (the projects shape).
      const pBundleIdx = prjHtml.indexOf('/css/board-bundle.css?v=15')
      const pManropeIdx = prjHtml.indexOf('/vendor/manrope/font-face.css')
      const pLoginCssIdx = prjHtml.indexOf('/css/desktop-login.css?v=3')
      const pWandCssIdx = prjHtml.indexOf('/css/magic-wand.css?v=7')
      if (!(pBundleIdx !== -1 && pManropeIdx !== -1 && pLoginCssIdx !== -1 && pWandCssIdx !== -1 &&
          pBundleIdx < pManropeIdx && pManropeIdx < pLoginCssIdx && pLoginCssIdx < pWandCssIdx)) {
        problems.push('project.html: the CSS cascade shape broken (got indices ' + pBundleIdx + '/' + pManropeIdx + '/' + pLoginCssIdx + '/' + pWandCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route).
      const refReP = /(?:href|src)="([^"]+)"/g
      let mP
      while ((mP = refReP.exec(prjHtml)) !== null) {
        const ref = mP[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('project.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller is parseable + the family's arms are
      // the round's own (the __ID__ substitution + the fragment reloads +
      // the Lane B write families' own literals).
      const prjJs = readDistText(outDir, 'js/project-page.js')
      if (!prjJs.includes('hx-get', '`/api/projects/${id}`') && !prjJs.includes("body.setAttribute('hx-get', `/api/projects/${id}`)")) {
        problems.push("js/project-page.js: the __ID__ boot substitution literal missing (the S75 law)")
      }
      if (!prjJs.includes("htmx.ajax('GET', '/api/projects/' + id, { target: '#project-body'")) {
        problems.push("js/project-page.js: the body-refresh fragment reload literal missing (the owned detail fragment family)")
      }
      if (!prjJs.includes("`/api/projects/${id}/hurdles/reorder`")) {
        problems.push("js/project-page.js: the hurdles reorder literal missing (the round's own family)")
      }
      if (!prjJs.includes("`/api/projects/${id}/backlog/docs`")) {
        problems.push("js/project-page.js: the backlog doc family literal missing (the round's own)")
      }
      if (!prjJs.includes("'/logo',")) {
        problems.push("js/project-page.js: the logo family literal missing (the round's own)")
      }
      if (!prjJs.includes("'/note',")) {
        problems.push("js/project-page.js: the note POST literal missing (the round's own)")
      }
    }
  }

  // (M25c) THE SETTINGS EMBED (the D-06 settings family's page half — the
  // register's biggest remaining gateway block): the Settings page joins
  // the island. ALPINE IS KEPT HERE (the page's OWN x-data contract — the
  // spec's law; the M22b project page's alpine ban does NOT apply); htmx
  // KEPT (the page's own transport); idiomorph + boot.js + the web shell
  // STRIP; the 19 shared sheet links replaced by the ONE bundle; mcp.css
  // rides verbatim at its own position.
  {
    const stHtml = fileMap['settings.html'] || ''
    if (!stHtml) {
      problems.push('settings.html: missing from dist (the M25c settings embed)')
    } else {
      // (a) NO stripped chrome remains: idiomorph + boot + the web shell +
      // the 19 shared sheet links (mcp.css is KEPT — the .mcp-* namespace).
      const stBanned = [
        '/vendor/idiomorph-ext.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js', '/js/install-prompt.js',
        'href="/css/variables.css?v=28"', 'href="/css/base.css?v=15"', 'href="/css/layout.css?v=72"',
        'href="/css/dashboard.css?v=56"', 'href="/css/dashboard-todo.css?v=32"', 'href="/css/components.css?v=12"',
        'href="/css/canvas.css?v=13"', 'href="/css/quicknotes.css?v=67"', 'href="/css/to-do-list.css?v=13"',
        'href="/css/polish-ui.css?v=41"', 'href="/css/calendar.css?v=13"', 'href="/css/notifications.css?v=13"',
        'href="/css/polish-batch.css?v=34"', 'href="/css/project-header.css?v=54"', 'href="/css/devboard.css?v=52"',
        'href="/css/misc.css?v=29"', 'href="/css/themes.css?v=10"', 'href="/css/claude-dark-theme.css?v=35"',
        'href="/css/rtl.css?v=5"',
      ]
      for (const b of stBanned) {
        if (stHtml.includes(b)) problems.push('settings.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own transport + ALPINE (the x-data
      // contract) + the controller pair in the wire's own P0 order + the
      // restored chrome chain + the body-tail crop + the page's own mounts
      // (the fifteen cards' section ids + #taglist's own hx-get + the
      // create form's hx-post + the data-nav rail mount) + the desktop-owned
      // inserts.
      const stKept = [
        '<html lang="en">',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/settings-page.js?v=28" defer></script>',
        // M42/G03 (D-206): the theme bridge's tag — after the controller, before alpine
        '<script src="/js/desktop-theme-settings.js?v=1" defer></script>',
        '<script src="/js/mcp-settings.js?v=13" defer></script>',
        '<script src="/vendor/alpine.min.js" defer></script>',
        '<script src="/vendor/jalaali.min.js" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/image-resize.js?v=1" defer></script>',
        '<div data-nav></div>',
        'id="settings-prefs"', 'id="settings-dashboard"', 'id="settings-account"', 'id="settings-appearance"', // WEB-13: the views section is the DASHBOARD tab now
        'id="settings-categories"', 'id="settings-telegram"', 'id="settings-data"', 'id="settings-trash"',
        'id="settings-clipper"', 'id="owner-tools"', 'id="settings-mcp"', 'id="taglist"',
        'hx-get="/api/tags"', 'hx-trigger="load"', 'hx-post="/api/tags"', 'hx-target="#taglist"',
        'x-data="prefs"', 'x-data="views"', 'x-data="account"', 'x-data="invites"', 'x-data="mcpSettings"',
        '<link rel="stylesheet" href="/css/mcp.css?v=3">',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'id="hibana-desktop-inject"',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      ]
      for (const k of stKept) {
        if (!stHtml.includes(k)) problems.push('settings.html: the M25c embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx (the head's first KEPT script —
      // the S24 keep-class anchor law); then the P0 contract — htmx →
      // settings-page.js → mcp-settings.js → alpine (the page's own head
      // order kept verbatim: the controllers register at alpine:init).
      const sThemeIdx = stHtml.indexOf('/js/desktop-theme.js')
      const sShimIdx = stHtml.indexOf('/js/desktop-shim.js')
      const sAudioIdx = stHtml.indexOf('/js/desktop-audio.js')
      const sWakeIdx = stHtml.indexOf('/js/desktop-wake.js')
      const sLoginIdx = stHtml.indexOf('/js/desktop-login.js')
      const sNavIdx = stHtml.indexOf('/js/desktop-nav.js')
      const sHtmxIdx = stHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const sControllerIdx = stHtml.indexOf('/js/settings-page.js?v=28')
      // M42/G03 (D-206): the bridge's tag — strictly between the controller and mcp-settings
      const sBridgeIdx = stHtml.indexOf('/js/desktop-theme-settings.js?v=1')
      const sMcpIdx = stHtml.indexOf('/js/mcp-settings.js?v=13')
      const sAlpineIdx = stHtml.indexOf('<script src="/vendor/alpine.min.js" defer></script>')
      if (!(sThemeIdx !== -1 && sShimIdx !== -1 && sAudioIdx !== -1 && sWakeIdx !== -1 && sLoginIdx !== -1 && sNavIdx !== -1 && sHtmxIdx !== -1 && sControllerIdx !== -1 && sBridgeIdx !== -1 && sMcpIdx !== -1 && sAlpineIdx !== -1 &&
          sThemeIdx < sShimIdx && sShimIdx < sAudioIdx && sAudioIdx < sWakeIdx && sWakeIdx < sLoginIdx && sLoginIdx < sNavIdx && sNavIdx < sHtmxIdx && sHtmxIdx < sControllerIdx && sControllerIdx < sBridgeIdx && sBridgeIdx < sMcpIdx && sMcpIdx < sAlpineIdx)) {
        problems.push('settings.html: the desktop chain order broken (got indices ' + sThemeIdx + '/' + sShimIdx + '/' + sAudioIdx + '/' + sWakeIdx + '/' + sLoginIdx + '/' + sNavIdx + '/' + sHtmxIdx + '/' + sControllerIdx + '/' + sBridgeIdx + '/' + sMcpIdx + '/' + sAlpineIdx + ')')
      }
      // M42/G03 (D-206): THE BRIDGE'S OWN ARMS — the generated file carries the
      // Go SetTheme call + the live-pref state + the hibana:theme relay, and the
      // island's settings-page.js still carries the WEB component (the bridge
      // re-registers it at alpine:init — the last registration wins).
      const stBridge = readDistText(outDir, 'js/desktop-theme-settings.js')
      if (!stBridge.includes("Alpine.data('theme'")) problems.push('js/desktop-theme-settings.js: the bridge re-registration is missing')
      if (!stBridge.includes("resolveBoundMethod('SetTheme')")) problems.push('js/desktop-theme-settings.js: the Go SetTheme call is missing')
      if (!stBridge.includes("data-desktop-theme")) problems.push('js/desktop-theme-settings.js: the live-pref read is missing')
      if (!stBridge.includes("EventsOn('hibana:theme'")) problems.push('js/desktop-theme-settings.js: the hibana:theme relay is missing')
      if (stBridge.includes("localStorage.setItem('hibana-theme'")) problems.push('js/desktop-theme-settings.js: the bridge must NEVER write the web-only localStorage key')
      if (!readDistText(outDir, 'js/settings-page.js').includes("Alpine?.data('theme'")) problems.push('js/settings-page.js: the web theme component is missing (the bridge re-registers over it)')
      // (d) THE CSS CASCADE SHAPE: the page's own mcp.css at its ORIGINAL
      // position (before the bundle — the web order's own 20th sheet, kept
      // verbatim); the bundle before manrope; the login css after it.
      const sMcpCssIdx = stHtml.indexOf('/css/mcp.css?v=3')
      const sBundleIdx = stHtml.indexOf('/css/board-bundle.css?v=15')
      const sManropeIdx = stHtml.indexOf('/vendor/manrope/font-face.css')
      const sLoginCssIdx = stHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(sMcpCssIdx !== -1 && sBundleIdx !== -1 && sManropeIdx !== -1 && sLoginCssIdx !== -1 &&
          sMcpCssIdx < sBundleIdx && sBundleIdx < sManropeIdx && sManropeIdx < sLoginCssIdx)) {
        problems.push('settings.html: the CSS cascade shape broken (got indices ' + sMcpCssIdx + '/' + sBundleIdx + '/' + sManropeIdx + '/' + sLoginCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route).
      const refReS = /(?:href|src)="([^"]+)"/g
      let mS
      while ((mS = refReS.exec(stHtml)) !== null) {
        const ref = mS[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        // the clipper bookmarklet is a javascript: URL, never an asset
        if (ref.startsWith('javascript:')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        // the page's own ROUTE hrefs + the Alpine bindings (none are assets):
        // /kanban — a Lane A doc-lane route · the Data section's export
        // download hrefs (the server-only rows, D-168's recorded rule-outs —
        // the honest dead-wire cards: /api/export [the ?format=json/md pair
        // strips to it] + tasks.csv + obsidian.zip + calendar.ics) ·
        // /admin.html — the owner-tools' super-admin link (a Lane D gateway
        // route) · url + connectUrl — the Alpine :src/:href shorthand
        // bindings (the avatar preview + the Telegram connect link — runtime
        // expressions, never assets).
        if (clean === '/kanban' || clean === '/api/export' || clean === '/api/export/tasks.csv' ||
            clean === '/api/export/obsidian.zip' || clean === '/api/export/calendar.ics' ||
            clean === '/admin.html' || clean === 'url' || clean === 'connectUrl') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('settings.html references missing dist file: ' + clean)
      }
      // (f) the page's own controllers parse + carry the family's arms (the
      // M25b-owned read/write surfaces the page drives: the overview boot
      // fetch + the prefs PATCH + the trash purge/empty + the avatar PUT).
      const stJs = readDistText(outDir, 'js/settings-page.js')
      if (!stJs.includes("fetch('/api/settings/overview')")) {
        problems.push("js/settings-page.js: the overview boot fetch literal missing (the chrome QUARTET's 4th entry)")
      }
      if (!stJs.includes("fetch('/api/settings', { method: 'PATCH'")) {
        problems.push("js/settings-page.js: the prefs PATCH literal missing (the queued arm)")
      }
      if (!stJs.includes("'/api/settings/trash/purge'") && !stJs.includes('`/api/settings/trash/purge`')) {
        problems.push("js/settings-page.js: the trash purge literal missing (the queued arm)")
      }
      if (!stJs.includes("'/api/settings/trash/empty'") && !stJs.includes('`/api/settings/trash/empty`')) {
        problems.push("js/settings-page.js: the trash empty literal missing (the queued arm)")
      }
      if (!stJs.includes("'/api/settings/avatar'") && !stJs.includes('`/api/settings/avatar`')) {
        problems.push("js/settings-page.js: the avatar trio literal missing (the queued arm)")
      }
      const mcpJs = readDistText(outDir, 'js/mcp-settings.js')
      if (!mcpJs.includes("fetch('/api/mcp-settings'")) {
        problems.push("js/mcp-settings.js: the MCP family literal missing (the server-only rows' own controller)")
      }
    }
  }

  // (M25d) THE NOTIFICATIONS EMBED (decision 133's page — the owner's
  // four-part order part D, the LAST section-A gateway page): the derived-
  // feed page joins the island. ALPINE STRIPS HERE (the page carries ZERO
  // x-data — the M17b boards' class, unlike the settings page's own x-data
  // contract); htmx KEPT (the page's own transport — #notif-body's hx-get
  // over the M14-owned fragment arm); idiomorph + boot.js + hib-init +
  // mobile-nav + install-prompt strip; the 19 shared sheet links replaced by
  // the ONE bundle; the restored chrome chain + the page's own controller
  // kept.
  {
    const ntHtml = fileMap['notifications.html'] || ''
    if (!ntHtml) {
      problems.push('notifications.html: missing from dist (the M25d notifications embed)')
    } else {
      // (a) NO stripped chrome remains: idiomorph + boot + hib-init +
      // mobile-nav + install-prompt + ALPINE (zero x-data on this page —
      // the M17b class, unlike settings) + the 19 shared sheet links.
      const ntBanned = [
        '/vendor/idiomorph-ext.min.js',
        '/js/boot.js', '/js/hib-init.js', '/js/mobile-nav.js', '/js/install-prompt.js',
        '/vendor/alpine.min.js',
        'href="/css/variables.css?v=28"', 'href="/css/base.css?v=15"', 'href="/css/layout.css?v=72"',
        'href="/css/dashboard.css?v=56"', 'href="/css/dashboard-todo.css?v=32"', 'href="/css/components.css?v=12"',
        'href="/css/canvas.css?v=13"', 'href="/css/quicknotes.css?v=67"', 'href="/css/to-do-list.css?v=13"',
        'href="/css/polish-ui.css?v=41"', 'href="/css/calendar.css?v=13"', 'href="/css/notifications.css?v=13"',
        'href="/css/polish-batch.css?v=34"', 'href="/css/project-header.css?v=54"', 'href="/css/devboard.css?v=52"',
        'href="/css/misc.css?v=29"', 'href="/css/themes.css?v=10"', 'href="/css/claude-dark-theme.css?v=35"',
        'href="/css/rtl.css?v=5"',
      ]
      for (const b of ntBanned) {
        if (ntHtml.includes(b)) problems.push('notifications.html: still references stripped chrome: "' + b + '"')
      }
      // (b) THE KEPT MARKS: the page's own transport + the restored chrome
      // chain + the page's own controller + the page's own mounts (the feed
      // + the summary chips + the skeleton + the rail mount) + the
      // desktop-owned inserts.
      const ntKept = [
        '<html lang="en">',
        '<script src="/vendor/htmx.min.js" defer></script>',
        '<script src="/js/queue.js?v=5" defer></script>',
        '<script src="/js/app.js?v=242" defer></script>',
        '<script src="/js/touch-drag.js?v=2" defer></script>',
        '<script src="/js/i18n-en.js?v=140" defer></script>',
        '<script src="/js/i18n.js?v=192" defer></script>',
        '<script src="/js/nav.js?v=50" defer></script>',
        '<script src="/js/command-palette.js?v=22" defer></script>',
        '<script src="/js/zen-mode.js?v=1" defer></script>',
        '<script src="/js/micro-interactions.js?v=1" defer></script>',
        '<script src="/js/go-to.js?v=4" defer></script>',
        '<script src="/js/notifications-page.js?v=2" defer></script>',
        '<div data-nav></div>',
        'id="notif-summary"', 'id="notif-body"', 'id="notif-loading"',
        'hx-get="/api/notifications"', 'hx-trigger="load"', 'hx-swap="innerHTML"',
        'data-i18n="notif.title"', 'data-i18n="notif.subtitle"',
        '<link rel="stylesheet" href="/css/board-bundle.css?v=15">',
        '<link rel="stylesheet" href="/css/desktop-login.css?v=3">',
        'rel="icon" type="image/svg+xml" href="/icon.svg"',
        'id="login-gate"', 'id="login-gate-form"', 'class="auth-split"',
      ]
      for (const k of ntKept) {
        if (!ntHtml.includes(k)) problems.push('notifications.html: the M25d embed is missing "' + k + '"')
      }
      // (c) the desktop-owned blocking chain order: theme → shim → audio
      // → wake → login → nav BEFORE htmx (the head's first KEPT script —
      // the S24 keep-class anchor law); the page's own controller stays in
      // the wire's own body-tail position (after </main>).
      const nThemeIdx = ntHtml.indexOf('/js/desktop-theme.js')
      const nShimIdx = ntHtml.indexOf('/js/desktop-shim.js')
      const nAudioIdx = ntHtml.indexOf('/js/desktop-audio.js')
      const nWakeIdx = ntHtml.indexOf('/js/desktop-wake.js')
      const nLoginIdx = ntHtml.indexOf('/js/desktop-login.js')
      const nNavIdx = ntHtml.indexOf('/js/desktop-nav.js')
      const nHtmxIdx = ntHtml.indexOf('<script src="/vendor/htmx.min.js" defer></script>')
      const nControllerIdx = ntHtml.indexOf('/js/notifications-page.js?v=2')
      const nMainIdx = ntHtml.indexOf('<main class="shell" id="main" tabindex="-1">')
      if (!(nThemeIdx !== -1 && nShimIdx !== -1 && nAudioIdx !== -1 && nWakeIdx !== -1 && nLoginIdx !== -1 && nNavIdx !== -1 && nHtmxIdx !== -1 && nControllerIdx !== -1 && nMainIdx !== -1 &&
          nThemeIdx < nShimIdx && nShimIdx < nAudioIdx && nAudioIdx < nWakeIdx && nWakeIdx < nLoginIdx && nLoginIdx < nNavIdx && nNavIdx < nHtmxIdx && nMainIdx < nControllerIdx)) {
        problems.push('notifications.html: the desktop chain order broken (got indices ' + nThemeIdx + '/' + nShimIdx + '/' + nAudioIdx + '/' + nWakeIdx + '/' + nLoginIdx + '/' + nNavIdx + '/' + nHtmxIdx + '/' + nControllerIdx + '/' + nMainIdx + ')')
      }
      // (d) THE CSS CASCADE SHAPE: the bundle before manrope; the login css
      // after it (the page carries NO own sheet — notifications.css is
      // sheet 12 of the 19, inside the bundle).
      const nBundleIdx = ntHtml.indexOf('/css/board-bundle.css?v=15')
      const nManropeIdx = ntHtml.indexOf('/vendor/manrope/font-face.css')
      const nLoginCssIdx = ntHtml.indexOf('/css/desktop-login.css?v=3')
      if (!(nBundleIdx !== -1 && nManropeIdx !== -1 && nLoginCssIdx !== -1 &&
          nBundleIdx < nManropeIdx && nManropeIdx < nLoginCssIdx)) {
        problems.push('notifications.html: the CSS cascade shape broken (got indices ' + nBundleIdx + '/' + nManropeIdx + '/' + nLoginCssIdx + ')')
      }
      // (e) THE ASSET DRIFT GATE: every local href/src resolves under dist
      // (the exempted route hrefs: /kanban — a Lane A doc-lane route; #main
      // — the skip-link's own fragment).
      const refReN = /(?:href|src)="([^"]+)"/g
      let mN
      while ((mN = refReN.exec(ntHtml)) !== null) {
        const ref = mN[1]
        if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:') || ref.startsWith('#')) continue
        const clean = ref.replace(/[?#].*$/, '')
        if (clean === '' || clean === '/') continue
        // the page's own ROUTE hrefs (none are assets): /kanban — a Lane A
        // doc-lane route (the desktop-owned back link).
        if (clean === '/kanban') continue
        if (!fs.existsSync(path.join(outDir, clean))) problems.push('notifications.html references missing dist file: ' + clean)
      }
      // (f) the page's own controller parses + carries the family's arms
      // (the S191 chips + the deep-links + the afterSwap rebuild — the
      // feed itself rides the M14 fragment arm through #notif-body's own
      // hx-get, asserted above).
      const ntJs = readDistText(outDir, 'js/notifications-page.js')
      if (!ntJs.includes("getElementById('notif-summary')")) {
        problems.push("js/notifications-page.js: the summary chips mount literal missing (the S191 filter chips)")
      }
      if (!ntJs.includes("getElementById('notif-body')")) {
        problems.push("js/notifications-page.js: the feed mount literal missing")
      }
      if (!ntJs.includes('htmx:afterSwap')) {
        problems.push("js/notifications-page.js: the afterSwap rebuild literal missing")
      }
      if (!ntJs.includes('data-filter')) {
        problems.push("js/notifications-page.js: the chip filter literal missing")
      }
      if (!ntJs.includes('hashchange')) {
        problems.push("js/notifications-page.js: the hash deep-link literal missing")
      }
    }
  }
  // (the hibanaFetch wrapper with the devtasks classifier), the sync modal
  // must carry the HERO (the living emblem: the id pair + the orbit/ring/
  // packets anatomy + the five morphing glyphs) and its controller must
  // wire the stage flips + the all-clear chime, and the login gate must
  // play the welcome chime on the ok resolve with the DELAYED reload (an
  // immediate one clips the cue to silence — a reload kills the context).
  if (!fs.existsSync(path.join(outDir, 'js/desktop-audio.js'))) problems.push('js/desktop-audio.js: missing from dist')
  const audioJs = fileMap['js/desktop-audio.js'] || ''
  if (!audioJs.includes('window.hibanaAudio')) problems.push('js/desktop-audio.js: the window.hibanaAudio API is missing')
  for (const cue of ['login:', 'delete:', 'fulfill:', 'move:', 'sync:']) {
    if (!audioJs.includes(cue)) problems.push('js/desktop-audio.js: the ' + cue.slice(0, -1) + ' cue is missing (the owner ask names all five)')
  }
  if (!audioJs.includes('window.hibanaFetch = function')) problems.push('js/desktop-audio.js: the seam observer wrapper is missing')
  if (!audioJs.includes('/^\\/api\\/devtasks\\/([^\\/?]+)$/')) problems.push('js/desktop-audio.js: the devtasks classifier path regex is missing')
  if (!audioJs.includes("parsed.status === 'done' ? 'fulfill' : 'move'")) problems.push('js/desktop-audio.js: the fulfill-vs-move verdict is missing')
  if (!audioJs.includes('if (parsed.status === prior) return null')) problems.push('js/desktop-audio.js: the same-status plain-edit silence rule is missing (the editor resends status on every save)')
  for (const kept of ['id="db-sync-hero"', 'id="db-sync-emblem"', 'class="db-sync-ring"', 'class="db-sync-orbit"', 'class="db-sync-spark"', 'class="db-sync-packets"',
    'db-sync-glyph-connect', 'db-sync-glyph-upload', 'db-sync-glyph-orbit', 'db-sync-glyph-ok', 'db-sync-glyph-err']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the sync-modal hero is missing "' + kept + '" (the owner ask: syncing animation with icons)')
  }
  if (!syncJs.includes("getElementById('db-sync-hero')")) problems.push('js/desktop-sync.js: the hero element hook is missing')
  if (!syncJs.includes("setStage('connect')")) problems.push('js/desktop-sync.js: the hero stage reset on a fresh round is missing')
  if (!syncJs.includes("setKind('ok')")) problems.push('js/desktop-sync.js: the hero ok settle is missing')
  if (!syncJs.includes("window.hibanaAudio.play('sync')")) problems.push('js/desktop-sync.js: the sync-complete chime call is missing (cue #5)')
  if (!syncJs.includes("if (payload.state === 'active' && payload.step) setStage(payload.step)")) problems.push('js/desktop-sync.js: the hero live-stage relay is missing')
  if (!loginJs.includes("window.hibanaAudio.play('login')")) problems.push('js/desktop-login.js: the login chime call is missing (cue #1)')
  if (!loginJs.includes('setTimeout(function () { location.reload() }, 700)')) problems.push('js/desktop-login.js: the chime-landing delayed reload is missing (an immediate reload clips the cue to silence)')
  const syncCssFx = fileMap['css/desktop-sync.css'] || ''
  for (const kept of ['.db-sync-hero', '@keyframes db-sync-pulse', '@keyframes db-sync-orbit', '@keyframes db-sync-rise', '@keyframes db-sync-pop', '@keyframes db-sync-panel-in', 'prefers-reduced-motion: reduce']) {
    if (!syncCssFx.includes(kept)) problems.push('css/desktop-sync.css: the hero animation layer is missing "' + kept + '"')
  }

  // The v0.1.14 auto-update round (the owner ask: "Add an auto update for the
  // app. when the new version releases in the github, app syncs with the
  // internet and github, and if new version, whether portable or installer
  // released, show a button for update. it must update from github and
  // replace without losing data or needing user to re login."): the pill must
  // exist HIDDEN right after Refresh (no update = no button), the modal must
  // carry the full anatomy (version line, kind/size, the progress bar, the
  // restarting panel, the panel reuse of the sync grammar), and the
  // controller must subscribe to BOTH Go relays (available + progress),
  // resolve ApplyUpdate at CLICK time, and paint the restarting verdict on
  // ok with NO reload (the Go process restarts the island).
  for (const kept of ['id="db-update-button"', 'class="small db-update-cta"', 'id="db-update-btn-label"', 'id="db-update-dialog"', 'id="db-update-version"',
    'id="db-update-kind"', 'id="db-update-progress"', 'id="db-update-fill"', 'id="db-update-note"', 'id="db-update-panel"', 'id="db-update-later"', 'id="db-update-go"',
    'id="db-update-x"', 'aria-label="Update Hibana now"', 'id="db-update-fallback"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the auto-update round is missing "' + kept + '" (the owner ask: a button for update)')
  }
  if (!indexHtml.includes('id="db-update-button" hidden')) problems.push('index.html: the Update pill must be HIDDEN at boot — no update = no button (the honest default)')
  {
    const refreshIdx2 = indexHtml.indexOf('id="db-refresh-button"')
    const updateIdx2 = indexHtml.indexOf('id="db-update-button"')
    const themeIdx2 = indexHtml.indexOf('id="db-theme-toggle"')
    if (!(refreshIdx2 !== -1 && updateIdx2 > refreshIdx2 && themeIdx2 > updateIdx2)) {
      problems.push('index.html: the Update pill must sit right after Refresh and before the theme toggle — got refresh@' + refreshIdx2 + ', update@' + updateIdx2 + ', theme@' + themeIdx2)
    }
  }
  const updateJs = fileMap['js/desktop-update.js'] || ''
  if (!updateJs.includes("EventsOn('hibana:update-available'")) problems.push('js/desktop-update.js: the hibana:update-available listener is missing (the pill reveals on a newer release)')
  if (!updateJs.includes("EventsOn('hibana:update-progress'")) problems.push('js/desktop-update.js: the hibana:update-progress listener is missing (the live bar)')
  if (!updateJs.includes("resolveBoundMethod('ApplyUpdate')")) problems.push('js/desktop-update.js: the bridge must resolve ApplyUpdate at CLICK time, not at parse time')
  if (!updateJs.includes('btn.hidden = false')) problems.push('js/desktop-update.js: the pill reveal is missing')
  if (!updateJs.includes('if (dlg.open) paintIntro()')) problems.push('js/desktop-update.js: an open modal must repaint with the fresh available facts')
  if (!updateJs.includes("getElementById('db-update-x')")) problems.push('js/desktop-update.js: the S233 corner ✕ wiring is missing (the Later twin)')
  if (!updateJs.includes('panel.hidden = false')) problems.push('js/desktop-update.js: the restarting verdict panel is missing')
  if (updateJs.includes('location.reload')) problems.push('js/desktop-update.js: NO reload on ok — the Go process restarts the whole island (a reload would race the quit)')
  if (!updateJs.includes('Update now')) problems.push('js/desktop-update.js: the EN label pair is missing')
  if (!updateJs.includes('نسخهٔ جدید')) problems.push('js/desktop-update.js: the FA label pair is missing')
  // The v0.1.19 manual-fallback reflex (the owner ask: "auto-open release page
  // when an apply fails"): the failure branch must pass the resolve's own
  // pageOpened flag to the error paint (never a guess), the fallback line
  // must carry BOTH language pairs, and every fresh round must hide it.
  if (!updateJs.includes('showError(msg, !!(out && out.pageOpened))')) problems.push('js/desktop-update.js: a failed apply must forward the Go resolve\'s pageOpened flag to the error paint (v0.1.19 — the release-page reflex)')
  if (!updateJs.includes('The release page opened in your browser')) problems.push('js/desktop-update.js: the EN manual-fallback line is missing (v0.1.19)')
  if (!updateJs.includes('صفحهٔ انتشار در مرورگر شما باز شد')) problems.push('js/desktop-update.js: the FA manual-fallback line is missing (v0.1.19)')
  if (!updateJs.includes('if (fallEl) fallEl.hidden = true')) problems.push('js/desktop-update.js: every fresh round must hide the fallback note (a stale page-open claim is a lie)')
  const updateCss = fileMap['css/desktop-update.css'] || ''
  for (const kept of ['#db-update-button', '#db-update-button[hidden]', 'background: var(--ok)', 'html[data-theme=', '.db-update-fill', 'prefers-reduced-motion: reduce']) {
    if (!updateCss.includes(kept)) problems.push('css/desktop-update.css: the auto-update style layer is missing "' + kept + '"')
  }
  if (!fs.existsSync(path.join(outDir, 'css/desktop-update.css'))) problems.push('css/desktop-update.css: missing from dist')

  // The v0.1.17 settings round (the owner ask: "Plan for a settings page for
  // hibana's desktop" with four sections: 1. Sync 2. Update app 3.
  // Login/logout 4. fa/en + dark mode/light mode): the gear must exist in the
  // account zone (after the theme toggle, BEFORE Sign out), the wide dialog
  // must carry the owner's four sections in order with the pin's own
  // nav.settings title + nav.signout labels, the controller must resolve
  // SetLanguage / SetTheme / CheckForUpdates / AppInfo / AuthState at USE
  // time, delegate the three proven flows through the toolbar buttons' own
  // handlers (the sheet closing FIRST — the modals never stack), carry the
  // live flip + the delayed reload reflex, and listen for all three relays
  // (hibana:lang / hibana:theme / hibana:update-available); the stylesheet
  // must own the section/row/segment grammar with the aria-pressed state.
  for (const kept of ['id="db-settings-button"', 'data-i18n-aria-label="nav.settings"', 'data-i18n-title="nav.settings"',
    'id="db-settings-dialog"', 'class="dialog dialog-wide"', 'id="db-settings-title"', 'data-i18n="nav.settings"',
    'id="db-settings-sync-heading"', 'id="db-settings-sync-now"',
    // M4 (offline-1to1 Phase 1, D-02): the Sync section's cadence row.
    'id="db-settings-cadence-label"', 'id="db-settings-cadence-input"', 'type="number"', 'id="db-settings-cadence-unit"', 'id="db-settings-cadence-status"', 'id="db-settings-cadence-error"',
    'id="db-settings-update-heading"', 'id="db-settings-version"', 'id="db-settings-update-status"', 'id="db-settings-check"',
    'id="db-settings-account-heading"', 'id="db-settings-account"', 'id="db-settings-signout"', 'data-i18n="nav.signout"',
    'id="db-settings-appearance-heading"', 'id="db-settings-lang-seg"', 'data-seg-lang="en"', 'data-seg-lang="fa"',
    // M5 (offline-1to1 Phase 2, G4/D-04): the standing will-sync note element.
    'id="db-settings-lang-pending"',
    'id="db-settings-theme-seg"', 'data-seg-theme="light"', 'data-seg-theme="claude-dark"', 'data-seg-theme="system"',
    'id="db-settings-done"', 'id="db-settings-x"', 'css/desktop-settings.css',
    'id="db-settings-token-input"', 'type="password"', 'id="db-settings-token-save"', 'id="db-settings-token-clear"',
    'id="db-settings-token-test"', 'id="db-settings-token-status"', 'id="db-settings-token-error"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the settings round is missing "' + kept + '"')
  }
  {
    // The owner's section ORDER: Sync → Update app → Account → Appearance.
    const syncHeadIdx = indexHtml.indexOf('id="db-settings-sync-heading"')
    const updateHeadIdx = indexHtml.indexOf('id="db-settings-update-heading"')
    const accountHeadIdx = indexHtml.indexOf('id="db-settings-account-heading"')
    const appearanceHeadIdx = indexHtml.indexOf('id="db-settings-appearance-heading"')
    if (!(syncHeadIdx !== -1 && updateHeadIdx > syncHeadIdx && accountHeadIdx > updateHeadIdx && appearanceHeadIdx > accountHeadIdx)) {
      problems.push('index.html: the settings sections must follow the owner\'s order Sync → Update app → Account → Appearance — got sync@' + syncHeadIdx + ', update@' + updateHeadIdx + ', account@' + accountHeadIdx + ', appearance@' + appearanceHeadIdx)
    }
    // The gear sits in the account zone: AFTER the theme toggle, BEFORE Sign out.
    const themeIdx3 = indexHtml.indexOf('id="db-theme-toggle"')
    const gearIdx = indexHtml.indexOf('id="db-settings-button"')
    const logoutIdx3 = indexHtml.indexOf('id="db-logout-button"')
    if (!(themeIdx3 !== -1 && gearIdx > themeIdx3 && logoutIdx3 > gearIdx)) {
      problems.push('index.html: the settings gear must sit after the theme toggle and before Sign out (the account zone) — got theme@' + themeIdx3 + ', gear@' + gearIdx + ', logout@' + logoutIdx3)
    }
    // The settings dialog lands after the update dialog in the body chain.
    const updateDlgIdx = indexHtml.indexOf('id="db-update-dialog"')
    const settingsDlgIdx = indexHtml.indexOf('id="db-settings-dialog"')
    if (!(updateDlgIdx !== -1 && settingsDlgIdx > updateDlgIdx)) {
      problems.push('index.html: the settings dialog must land after the update dialog — got update@' + updateDlgIdx + ', settings@' + settingsDlgIdx)
    }
  }
  const settingsJs = fileMap['js/desktop-settings.js'] || ''
  if (!settingsJs.includes("resolveBoundMethod('SetLanguage')")) problems.push("js/desktop-settings.js: the language segmented control must resolve the Go SetLanguage binding at CLICK time (the round's one new capability)")
  // M5 (G4/D-04): the local-first round's sheet contract — the offline flip
  // applies + reloads (res.pending branches on the OK arm), the standing
  // note paints from the Go LanguagePending read (never an inference), and
  // the flush's synced emit clears it live.
  if (!settingsJs.includes("resolveBoundMethod('LanguagePending')")) problems.push("js/desktop-settings.js: the standing will-sync note must resolve the Go LanguagePending binding at OPEN time (M5/G4 — the meta row's own truth)")
  if (!settingsJs.includes('if (res.pending) showLangPending()')) problems.push("js/desktop-settings.js: the OK arm must branch on res.pending (the offline flip applies LOCALLY — M5/G4)")
  if (!settingsJs.includes("langPending: 'Applied on this computer")) problems.push('js/desktop-settings.js: the EN will-sync note pair is missing (M5/G4)')
  if (!settingsJs.includes('در hibana.ir همگام')) problems.push('js/desktop-settings.js: the FA will-sync note pair is missing (M5/G4)')
  if (!settingsJs.includes("resolveBoundMethod('SetTheme')")) problems.push('js/desktop-settings.js: the theme segmented control must resolve the Go SetTheme binding at CLICK time')
  if (!settingsJs.includes("resolveBoundMethod('CheckForUpdates')")) problems.push('js/desktop-settings.js: the manual check must resolve the Go CheckForUpdates binding at CLICK time')
  if (!settingsJs.includes("resolveBoundMethod('AppInfo')")) problems.push('js/desktop-settings.js: the version line must resolve the Go AppInfo binding at OPEN time')
  if (!settingsJs.includes("resolveBoundMethod('AuthState')")) problems.push('js/desktop-settings.js: the account line must resolve the Go AuthState binding at OPEN time')
  if (!settingsJs.includes("resolveBoundMethod('SetGithubToken')")) problems.push("js/desktop-settings.js: the GitHub-access row must resolve the Go SetGithubToken binding at CLICK time (v0.1.18 — the owner's credentials ask)")
  if (!settingsJs.includes("resolveBoundMethod('GithubTokenState')")) problems.push('js/desktop-settings.js: the GitHub-access row must resolve the Go GithubTokenState binding at OPEN time')
  if (!settingsJs.includes("resolveBoundMethod('TestGithubConnection')")) problems.push("js/desktop-settings.js: the GitHub-access row must resolve the Go TestGithubConnection binding at CLICK time (v0.1.19 — the owner's test-connection ask)")
  // M4 (offline-1to1 Phase 1, D-02): the cadence row's two bindings — the
  // read paints the input at OPEN time, the write saves + wakes at CHANGE
  // time; the body copy carries the LIVE minutes ({n}).
  if (!settingsJs.includes("resolveBoundMethod('SyncCadence')")) problems.push('js/desktop-settings.js: the cadence row must resolve the Go SyncCadence binding at OPEN time (M4/D-02)')
  if (!settingsJs.includes("resolveBoundMethod('SetSyncCadence')")) problems.push('js/desktop-settings.js: the cadence row must resolve the Go SetSyncCadence binding at CHANGE time (M4/D-02 — persist + wake the loop)')
  if (!settingsJs.includes('paintSyncBody')) problems.push('js/desktop-settings.js: the Sync body copy must paint the LIVE cadence (the {n} body — M4/D-02)')
  if (!settingsJs.includes('cadenceInvalid')) problems.push('js/desktop-settings.js: the 1-60 refusal line is missing (M4/D-02)')
  if (!settingsJs.includes("getElementById('db-settings-x')")) problems.push('js/desktop-settings.js: the S233 corner ✕ wiring is missing (the Done twin — the screenshot sheet carries the top-right close)')
  if (!settingsJs.includes("test(value)")) problems.push('js/desktop-settings.js: the Test round must send the FIELD\'s value (empty = the stored-or-anonymous round Go-side decides)')
  if (!settingsJs.includes('els.tokenTest.disabled = on')) problems.push('js/desktop-settings.js: the busy guard must cover the Test button (a round in flight refuses a second test)')
  if (!settingsJs.includes('the repository is public — no token needed')) problems.push("js/desktop-settings.js: the EN anonymous-test verdict line is missing (the row must say the tokenless round WORKS)")
  if (!settingsJs.includes('نیازی به توکن نیست')) problems.push('js/desktop-settings.js: the FA anonymous-test verdict line is missing')
  if (!settingsJs.includes("GitHub can't see the repository without credentials")) problems.push("js/desktop-settings.js: the EN private-repo signal line is missing (the anonymous 404 — the owner's exact scenario)")
  if (!settingsJs.includes('بدون اعتبارنامه مخزن را نمی‌بیند')) problems.push('js/desktop-settings.js: the FA private-repo signal line is missing')
  if (!settingsJs.includes("save('')")) problems.push("js/desktop-settings.js: Remove must ride SetGithubToken('') — the Go binding's explicit-clear contract")
  if (!settingsJs.includes('els.check.click()')) problems.push('js/desktop-settings.js: a SAVED token must immediately re-check (the connect-now reflex — the row\'s whole point)')
  if (!settingsJs.includes("ev.key === 'Enter'")) problems.push('js/desktop-settings.js: Enter in the token field must SAVE, never submit the method=dialog form (the sheet would close mid-save)')
  if (!settingsJs.includes("delegate('db-sync-button')")) problems.push("js/desktop-settings.js: the Sync-now row must delegate to the proven #db-sync-button flow")
  if (!settingsJs.includes("delegate('db-update-button')")) problems.push("js/desktop-settings.js: the Update-now row must delegate to the proven #db-update-button flow")
  if (!settingsJs.includes("delegate('db-logout-button')")) problems.push("js/desktop-settings.js: the Sign-out row must delegate to the proven #db-logout-button flow")
  if (!settingsJs.includes('if (dlg.open) dlg.close()')) problems.push('js/desktop-settings.js: the delegation must close the sheet FIRST so the modals never stack (the plan §7 answer)')
  if (!settingsJs.includes('window.hibanaI18n.apply()')) problems.push('js/desktop-settings.js: the live flip must call hibanaI18n.apply() (the plan §2.3 — the chrome flips before the reload)')
  if (!settingsJs.includes('setTimeout(function () { location.reload() }, 700)')) problems.push('js/desktop-settings.js: the ~700ms reload reflex is missing (i18n.js\'s dynamic-markup law — a live-only flip leaves the board behind)')
  if (!settingsJs.includes("EventsOn('hibana:lang'")) problems.push("js/desktop-settings.js: the hibana:lang listener is missing (the tray/sheet agreement)")
  if (!settingsJs.includes("EventsOn('hibana:theme'")) problems.push("js/desktop-settings.js: the hibana:theme listener is missing (the tray/sheet agreement)")
  if (!settingsJs.includes("EventsOn('hibana:update-available'")) problems.push('js/desktop-settings.js: the hibana:update-available listener is missing (the idle-time verdict surface)')
  if (!settingsJs.includes("getAttribute('data-desktop-lang')")) problems.push('js/desktop-settings.js: the language segmented control must read the serve-time data-desktop-lang stamp')
  if (!settingsJs.includes("getAttribute('data-desktop-theme')")) problems.push('js/desktop-settings.js: the theme segmented control must read the serve-time data-desktop-theme attr')
  if (!settingsJs.includes("PIN_PACKAGE_VERSION = '" + PIN_PACKAGE_VERSION + "'")) problems.push('js/desktop-settings.js: the version line must carry the sealed pin package version ' + PIN_PACKAGE_VERSION)
  if (!settingsJs.includes("Couldn't reach hibana.ir — the language is unchanged.")) problems.push("js/desktop-settings.js: the EN offline-language honesty line is missing")
  if (!settingsJs.includes('زبان تغییر نکرد')) problems.push('js/desktop-settings.js: the FA offline-language honesty line is missing')
  if (!settingsJs.includes("You're on the latest version.")) problems.push("js/desktop-settings.js: the EN latest-version line is missing")
  if (!settingsJs.includes('آخرین نسخه')) problems.push('js/desktop-settings.js: the FA latest-version line is missing')
  if (!settingsJs.includes('anonymous GitHub access (fine for public repos)')) problems.push("js/desktop-settings.js: the EN no-token honesty line is missing (the anonymous default is a FACT the row must state)")
  if (!settingsJs.includes('دسترسی ناشناس به گیت‌هاب')) problems.push('js/desktop-settings.js: the FA no-token honesty line is missing')
  if (!settingsJs.includes('GitHub rejected the token — nothing was saved.')) problems.push('js/desktop-settings.js: the EN token-rejected honesty line is missing')
  if (!settingsJs.includes('گیت‌هاب این توکن را نپذیرفت')) problems.push('js/desktop-settings.js: the FA token-rejected honesty line is missing')
  const settingsCss = fileMap['css/desktop-settings.css'] || ''
  for (const kept of ['#db-settings-button', '#db-settings-dialog', '.db-settings-section', '.db-settings-row', '.db-settings-seg', "[aria-pressed='true']", 'prefers-reduced-motion: reduce', '#db-settings-token-input', '.db-settings-token', '.db-settings-typing', '#db-settings-typing-test[hidden]']) {
    if (!settingsCss.includes(kept)) problems.push('css/desktop-settings.css: the settings style layer is missing "' + kept + '"')
  }
  if (!fs.existsSync(path.join(outDir, 'css/desktop-settings.css'))) problems.push('css/desktop-settings.css: missing from dist')

  // (1s9) THE v0.1.69 HOME-ENTRY ROUND (the owner's Kanban-only report the
  // day after R1): the toolbar must carry a VISIBLE link from the island
  // board into the online app — a labeled Dashboard anchor as the row's
  // FIRST action, href /app (the web's authed dashboard entry, app.ts:449 @
  // the pin), riding the pin's own nav.dashboard key. The round is ONE
  // pinned-line op; these checks are the re-pin tripwire: a future re-pin
  // that drops the op fails HERE before a Kanban-only build can ever ship
  // again (the URL-driven probe battery could never catch this class — it
  // proves every page works while no link to them exists).
  {
    for (const kept of ['id="db-home-button"', 'href="/app"', 'id="db-home-btn-label"', 'data-i18n="nav.dashboard"', 'data-i18n-aria-label="nav.dashboard"', 'data-i18n-title="nav.dashboard"']) {
      if (!indexHtml.includes(kept)) problems.push('index.html: the v0.1.69 home-entry round is missing "' + kept + '"')
    }
    // The link must sit at the row's HEAD: after the flex-gap, BEFORE Sprints.
    const gapIdx = indexHtml.indexOf('db-flex-gap')
    const homeIdx = indexHtml.indexOf('id="db-home-button"')
    const sprintIdx = indexHtml.indexOf('id="db-sprint-link"')
    if (!(gapIdx !== -1 && homeIdx > gapIdx && sprintIdx > homeIdx)) {
      problems.push('index.html: the Dashboard link must be the row\'s first action (after the flex-gap, before Sprints) — got gap@' + gapIdx + ', home@' + homeIdx + ', sprints@' + sprintIdx)
    }
    // href="/app" must appear exactly ONCE — the affordance is one link, not a
    // family (a second /app surface would be an unintended new exit).
    if (count(indexHtml, 'href="/app"') !== 1) problems.push('index.html: expected exactly 1 href="/app" (the home entry), found ' + count(indexHtml, 'href="/app"'))
  }

  // (M32) THE M28 POLISH ROUND'S DESKTOP AMENDMENTS (items 5d + 6d): the
  // board-chrome sheet + the sync-family glyph law. Item 6d's tripwire: the
  // toolbar's Sync CTA + Refresh pill must carry DISTINCT svg paths — the
  // byte-identical pair (the audit's :1191/:1497 find, the owner's named
  // friction) must never ship again; the Sync CTA + the settings sheet's
  // Sync-now + desktop-sync.js's warn panel icon carry the EXCHANGE shape
  // (the same push+pull metaphor as the web chip-render syncing badge since
  // M29/S1), Refresh keeps the circular arrows. Item 5d's tripwire:
  // css/desktop-board.css exists + carries the rail-edge popover offset +
  // the board document links it.
  {
    const sy = indexHtml.indexOf('id="db-sync-button"')
    const re = indexHtml.indexOf('id="db-refresh-button"')
    if (sy === -1 || re === -1) {
      problems.push('index.html: the toolbar sync pair is missing')
    } else {
      const seg = (idx) => indexHtml.slice(idx, indexHtml.indexOf('</button>', idx))
      const paths = (idx) => (seg(idx).match(/<path d="[^"]*"/g) || []).join('')
      if (paths(sy) === paths(re)) problems.push('index.html: the Sync CTA and Refresh carry the BYTE-IDENTICAL glyph pair again (the M28 item-6 law: Sync = the exchange shape, Refresh = the circular arrows)')
      if (!paths(sy).includes('M8 3v14')) problems.push('index.html: the Sync CTA must carry the EXCHANGE shape (M8 3v14 — the push+pull metaphor, the web badge family\'s syncing glyph)')
      if (!paths(re).includes('M23 4v6h-6')) problems.push('index.html: Refresh keeps the circular arrows (M23 4v6h-6)')
    }
    if (count(indexHtml, '<path d="M8 3v14"') !== 2) problems.push('index.html: expected the exchange glyph on exactly the 2 desktop sync CTAs (the toolbar Sync + the settings Sync-now), found ' + count(indexHtml, '<path d="M8 3v14"'))
    const boardCss = fileMap['css/desktop-board.css'] || ''
    for (const kept of ['body.rail-edge .db-switch-pop', 'margin-inline-start: calc(4rem + 8px)']) {
      if (!boardCss.includes(kept)) problems.push('css/desktop-board.css: the M32 item-5d offset law is missing "' + kept + '"')
    }
    if (!fs.existsSync(path.join(outDir, 'css/desktop-board.css'))) problems.push('css/desktop-board.css: missing from dist')
    if (!indexHtml.includes('/css/desktop-board.css?v=1')) problems.push('index.html: the desktop-board.css <link> is missing (the M32 item-5d offset)')
    const syncJs = fileMap['js/desktop-sync.js'] || ''
    if (syncJs.includes('M23 4v6h-6')) problems.push('js/desktop-sync.js: the old REFRESH glyph var still rides the circular arrows (the M32 swap: the byte-identical toolbar twin was the item-6 class)')
    if (!syncJs.includes('M8 3v14')) problems.push('js/desktop-sync.js: the EXCHANGE glyph is missing (the M32 item-6 swap)')
  }

  // (1s7) THE S237 FOCUS-MODE ROUND: the NEW pure decision core ships in the
  // island (board.html @ the pin carries its own <script> tag — kept verbatim,
  // loading BEFORE devboard.js), the copied board-page.js carries the focus
  // layer (the two head buttons + the enlarge sheet + the keyboard layer —
  // ZERO new fetch sites, the exactly-4 gate above still holds), the copied
  // devboard.css carries the dim recipe + the sheet, and the settings panel's
  // Appearance section grows the Focus-mode row — the SAME localStorage key +
  // hibana:focus-mode event the web settings page writes (two codebases, one
  // switch; no Go binding).
  if (!fs.existsSync(path.join(outDir, 'js/focus-core.js'))) problems.push('js/focus-core.js: missing from dist (the S237 decision core)')
  if (!indexHtml.includes('/js/focus-core.js?v=')) problems.push('index.html: the S237 focus-core.js <script> tag is missing')
  {
    const coreIdx = indexHtml.indexOf('/js/focus-core.js?v=')
    if (coreIdx === -1 || coreIdx > indexHtml.indexOf('/js/devboard.js?v=')) {
      problems.push('index.html: focus-core.js must load BEFORE devboard.js (board-page.js consumes window.HibanaFocusCore)')
    }
  }
  for (const kept of ['HibanaFocusCore', 'hibana:focus-mode', 'data-db-focus', 'data-db-focus-sheet', 'db-focus-overlay', 'db-focus-sheet', 'focusState', 'stopImmediatePropagation']) {
    if (!boardPage.includes(kept)) problems.push('js/board-page.js: the S237 focus layer is missing "' + kept + '"')
  }
  for (const kept of ['.db-cols[data-focus-active] .pd-col.db-dim', '.db-focus-overlay', '.db-focus-cards.db-cols', '@media (max-width: 799px)']) {
    if (!devboardCss.includes(kept)) problems.push('css/board-bundle.css: the S237 focus recipe is missing (inside the devboard part): "' + kept + '"')
  }
  for (const kept of ['id="db-settings-focus-seg"', 'data-seg-focus="on"', 'data-seg-focus="off"', 'id="db-settings-focus-hint"', 'id="db-settings-focus-label"']) {
    if (!indexHtml.includes(kept)) problems.push('index.html: the S237 focus-mode settings row is missing "' + kept + '"')
  }
  if (!settingsJs.includes("localStorage.setItem('hibana-focus-mode'")) problems.push("js/desktop-settings.js: the focus row must write the SAME hibana-focus-mode key the web settings page writes")
  if (!settingsJs.includes("dispatchEvent(new CustomEvent('hibana:focus-mode'")) problems.push('js/desktop-settings.js: the focus row must dispatch hibana:focus-mode (the board controller re-renders live on it)')
  if (!settingsJs.includes('focusLabel') || !settingsJs.includes('حالت تمرکز')) problems.push('js/desktop-settings.js: the focus row STR pair is missing (EN + FA labels)')
  if (!fs.existsSync(path.join(outDir, 'js/desktop-settings.js'))) problems.push('js/desktop-settings.js: missing from dist')

  // (1w14) THE WEB-14 TYPING-SOUNDS ROUND (the mechanical keyboard's desktop
  // twin): a pure client feature — the drift gates pin the island's carriage
  // + the engine's markers + the byte-identity of the four MP3s (the web's
  // own test pins the same digests; a drifted or re-encoded file fails here
  // before it can ship as a silent sound change). The loader + module ride
  // DARK by design (no <script> tag on any page — the loader injects at
  // runtime only), so the gates read the FILES, not the pages.
  {
    const appJsW14 = fileMap['js/app.js'] || ''
    if (!appJsW14.includes('window.hibanaTypingSoundEnsure')) problems.push('js/app.js: the WEB-14 lazy loader (window.hibanaTypingSoundEnsure) is missing from the pin')
    if (!appJsW14.includes("'/js/typing-sound.js?v=2'")) problems.push("js/app.js: the loader's injector literal must read '/js/typing-sound.js?v=2' (a plain quoted string — the pin's own cache-busted carrier)")
    if (!appJsW14.includes("localStorage.getItem('hibana-typing-sound')")) problems.push("js/app.js: the loader must read the 'hibana-typing-sound' key (default OFF — zero audio bytes until a device opts in)")
    const typingSound = readDistText(outDir, 'js/typing-sound.js')
    if (!typingSound) problems.push('js/typing-sound.js: missing from dist (the lazy loader would 404 and every sound silently dies)')
    for (const marker of ['window.hibanaTypingSound', 'resolveKey', 'inScope', 'isComposing', 'data-typing-sound="off"', 'hibana-typing-sound']) {
      if (!typingSound.includes(marker)) problems.push('js/typing-sound.js: the engine marker missing: "' + marker + '"')
    }
    // The four MP3s — byte-pinned (name, size, SHA-256; the web test's own values).
    const AUDIO_PINS = [
      ['click.mp3', 6785, '99f1a8cf3ba6408d0cbb25d4d8347ae2b527002e940fa4cdae0771d657157acf'],
      ['delete.mp3', 7621, '400a7a772ae741fc3677b7dd25fc3f4bc1ce8f58cad4a0b00d895741ef8e7081'],
      ['enter.mp3', 45231, '59f07c2b5076b615b3e4376aa58af45f79eccd7b40b15cd89f419d58cb1b9849'],
      ['space.mp3', 4785, '7ee0bb077ca6a203e67bcfda2b77b2bb8f3e453c345c4460360667808610c094'],
    ]
    for (const [name, size, sha] of AUDIO_PINS) {
      const buf = (() => { try { return fs.readFileSync(path.join(outDir, 'audio', name)) } catch { return null } })()
      if (!buf) { problems.push('audio/' + name + ': missing from dist (the engine\u2019s pools would 404 and fall to the synth with no signal)'); continue }
      if (buf.length !== size) problems.push('audio/' + name + ': expected ' + size + ' bytes, found ' + buf.length + ' (byte-identity with the web pin is the contract)')
      const digest = createHash('sha256').update(buf).digest('hex')
      if (digest !== sha) problems.push('audio/' + name + ': SHA-256 mismatch (expected the web pin\u2019s digest ' + sha + ', found ' + digest + ')')
    }
    // The pin's own settings.html row rides verbatim — assert it so a future
    // strip/insert op can never silently lose it.
    const settingsHtmlW14 = readDistText(outDir, 'settings.html')
    if (!settingsHtmlW14.includes('id="typing-sound-sel"')) problems.push('settings.html: the web\u2019s own typing-sound row (typing-sound-sel) is missing from the island page')
    if (!settingsHtmlW14.includes('id="typing-sound-test"')) problems.push('settings.html: the web\u2019s own typing-sound sample button (typing-sound-test) is missing from the island page')
    // The DESKTOP-OWNED twin row on the settings panel (the S237 focus-row
    // precedent): the three-state segment + the sample button on index.html,
    // riding the pin's own dictionary keys, writing the SAME localStorage
    // key the web writes, loading the module through app.js's own ensure().
    for (const kept of ['id="db-settings-typing-seg"', 'id="db-settings-typing-off"', 'data-seg-typing="notes"', 'data-seg-typing="everywhere"', 'id="db-settings-typing-test"', 'data-i18n="settings.typingSound"', 'data-i18n="settings.typingSoundOff"', 'data-i18n="settings.typingSoundNotes"', 'data-i18n="settings.typingSoundEverywhere"', 'data-i18n="settings.typingSoundTest"', 'data-i18n="settings.typingSoundHint"']) {
      if (!indexHtml.includes(kept)) problems.push('index.html: the WEB-14 typing-sound settings-panel twin row is missing "' + kept + '"')
    }
    if (!settingsJs.includes("localStorage.setItem('hibana-typing-sound'")) problems.push("js/desktop-settings.js: the typing twin row must write the SAME hibana-typing-sound key the web settings page writes")
    if (!settingsJs.includes('window.hibanaTypingSoundEnsure')) problems.push('js/desktop-settings.js: the typing twin row must load the engine through app.js\u2019s own hibanaTypingSoundEnsure (no reload)')
    if (!settingsJs.includes("mod.play('click')")) problems.push("js/desktop-settings.js: the sample button must play the engine's click → space → enter script (the web row's own law)")
  }

  // (1s8) THE S238 TASK-VIEW ROUND (the owner's five asks): the copied
  // board-page.js carries the view layer (openTaskView + the escPeel layer +
  // the sheet's one-tap copy rows + the data-ok strip that re-arms the cloned
  // ⋯ menus — ZERO new fetch sites, the exactly-4 gate above still holds), the
  // copied devboard.css carries the blurred+greyscale backdrops + the FIXED
  // 800×600 sheet + the .db-view-* family + the .db-sheet-copy button, and the
  // copied polish-batch.css / quicknotes.css read the priority labels at
  // font-weight 400 (the owner: "regular not bold"). focus-core.js carries the
  // escPeel export (view → sheet → focus). NO desktop-owned changes this
  // round — the island is a pure re-pin (probe-view.mjs is the round's probe).
  {
    // Read the verbatim copies from DISK (they ride `blobs`, not fileMap — only
    // the patched trio enters the map; the manifest files are all on disk by
    // the time verifyDist runs).
    const readDist = (rel) => fs.existsSync(path.join(outDir, rel)) ? fs.readFileSync(path.join(outDir, rel), 'utf8') : ''
    // S256 (FE-5): polish-batch + quicknotes ride INSIDE css/board-bundle.css (parts
    // 13 + 8); the S238 weight gates read them from the bundle's bytes.
    const bundleCssAll = readDist('css/board-bundle.css')
    const polishCss = bundleCssAll
    const quickCss = bundleCssAll
    const focusCore = readDist('js/focus-core.js')
    if (!bundleCssAll) problems.push('css/board-bundle.css: missing from dist (the S238 weight gate cannot run)')
    if (!focusCore) problems.push('js/focus-core.js: missing from dist (the S238 escPeel gate cannot run)')
    for (const kept of ['openTaskView', 'db-view-overlay', 'data-db-view-x', 'data-db-view-edit', 'data-db-view-copy', 'data-db-sheet-copy', 'escPeel', 'viewIsOpen', 'injectSheetCopyRows', "querySelectorAll('.db-card-menu[data-ok]')"]) {
      if (!boardPage.includes(kept)) problems.push('js/board-page.js: the S238 view layer is missing "' + kept + '"')
    }
    // the card click opens the VIEW, never the editor directly (the owner's split)
    if (boardPage.includes('B().openEditor(card.dataset.taskCard')) problems.push('js/board-page.js: the card click must open the VIEW, not the editor (S238)')
    if (!boardPage.includes('openTaskView(card.dataset.taskCard')) problems.push('js/board-page.js: the card click must route through openTaskView (S238)')
    for (const kept of ['.db-view-overlay', '.db-view-card', '.db-view-foot', '.db-sheet-copy', 'backdrop-filter: blur(4px) grayscale(1)', 'inline-size: min(50rem, 100%)', 'block-size: min(37.5rem, 100%)']) {
      if (!devboardCss.includes(kept)) problems.push('css/board-bundle.css: the S238 view/sheet recipe is missing (inside the devboard part): "' + kept + '"')
    }
    {
      const banner = polishCss.match(/\.prio-banner \{[^}]+\}/)
      if (!banner) problems.push('css/board-bundle.css: the .prio-banner rule is missing (inside the polish-batch part)')
      else if (!banner[0].includes('font-weight: 400')) problems.push('css/board-bundle.css: the .prio-banner must read font-weight: 400 (the S238 owner ask, inside the polish-batch part)')
      const pill = quickCss.match(/\.pd-detail-prio \{[^}]+\}/)
      if (!pill) problems.push('css/board-bundle.css: the .pd-detail-prio rule is missing (inside the quicknotes part)')
      else if (!pill[0].includes('font-weight: 400')) problems.push('css/board-bundle.css: the .pd-detail-prio must read font-weight: 400 (the S238 owner ask, inside the quicknotes part)')
    }
    if (!focusCore.includes('escPeel')) problems.push('js/focus-core.js: the S238 escPeel decision is missing')
    if (!indexHtml.includes('/js/focus-core.js?v=2')) problems.push('index.html: the focus-core.js tag must read ?v=2 (the S238 bump)')
    if (!indexHtml.includes('/js/board-page.js?v=42')) problems.push('index.html: the board-page.js tag must read ?v=40 (the M29/S1+M30/S2 re-pin — the lane fold + the head + and the both-tails re-apply ride)')
    if (!indexHtml.includes('/css/board-bundle.css?v=15')) problems.push('index.html: the ONE stylesheet link must read /css/board-bundle.css?v=15 (the M29/S1+M30/S2 regeneration — devboard.css v50 rides INSIDE it, part 16 of 19)')
    // S248 (the Sprint/Deadline/Dependency island round): the feature's own
    // carriers + the new manifest entries are pinned here — a drifted pin would
    // silently ship a pre-feature island, so every marker must be present.
    if (!indexHtml.includes('/js/devboard.js?v=43')) problems.push('index.html: the devboard.js tag must read ?v=42 (the M30/S2 sweep bump — the smFoot .small exclusion rides; before that the S260 tag-merge fix)')
    if (!indexHtml.includes('/js/due-control.js?v=3')) problems.push('index.html: the due-control.js tag must read ?v=3 (the S256/FE-13 esc-twin bump)')
    if (!indexHtml.includes('/js/emoji-picker.js?v=6')) problems.push('index.html: the emoji-picker.js tag must read ?v=4 (the S243 emoji identity — S248 manifest entry)')
    if (!indexHtml.includes('/js/i18n-en.js?v=140')) problems.push('index.html: the i18n-en.js tag must read ?v=140 (the WEB-14 re-pin — the six settings.typingSound* keys ride the re-bumped carrier)')
    if (!indexHtml.includes('/js/i18n.js?v=192')) problems.push('index.html: the i18n.js tag must read ?v=192 (the WEB-14 re-pin — the lazy i18n-fa.js?v=131 injector carrier)')
    // S256: claude-dark-theme.css?v=32 rides INSIDE board-bundle (part 18 of 19); the tag is gone — the S247b contrast block is pinned from the bundle's bytes below
    const dueCtl = readDistText(outDir, 'js/due-control.js')
    if (!dueCtl.includes('window.HibanaDueControl')) problems.push('js/due-control.js: the HibanaDueControl API is missing (the S244 shared date control)')
    // S250 (the strategies tier): the feature's own drift gates — a pre-S250
    // island must NEVER silently ship. The wrappers + the state key in
    // devboard.js, the section + the renders in the sprint page, the section
    // markup in both island documents (index.html never shows it — sprint.html
    // is the only strategies surface — but devboard.js's wrappers ride every
    // page), and the st.* keys in BOTH dictionaries.
    if (!devboard.includes('createStrategy')) problems.push('js/devboard.js: the strategy write wrappers are missing (the S250 strategies tier)')
    if (!devboard.includes('state.strategies = data.strategies || []')) problems.push('js/devboard.js: the payload 8th key (strategies) is not folded into state (the S250 strategies tier)')
    const sprintPageJs = readDistText(outDir, 'js/sprint-page.js')
    if (!sprintPageJs.includes('renderStrategies')) problems.push('js/sprint-page.js: the strategies section render is missing (the S250 strategies tier)')
    if (!sprintPageJs.includes('strategySelectHtml')) problems.push('js/sprint-page.js: the shared strategy select grammar is missing (the S250 together-assignment)')
    const sprintHtml = readDistText(outDir, 'sprint.html')
    if (!sprintHtml.includes('id="sp-strategies"')) problems.push('sprint.html: the strategies section markup is missing (the S250 strategies tier)')
    if (!sprintHtml.includes('id="sp-new-strategy"')) problems.push('sprint.html: the New strategy button is missing (the S250 strategies tier)')
    const i18nEn = readDistText(outDir, 'js/i18n-en.js')
    if (!i18nEn.includes("'st.section'")) problems.push('js/i18n-en.js: the st.* strategy keys are missing (the S250 strategies tier)')
    const i18nFa = readDistText(outDir, 'js/i18n-fa.js')
    if (!i18nFa.includes("'st.section'")) problems.push('js/i18n-fa.js: the st.* strategy keys are missing (the S250 strategies tier)')
    const devboardJsV36 = devboard
    if (!devboardJsV36.includes('HibanaDueControl')) problems.push('js/devboard.js: the due-control mount is missing (the S244 deadline engine integration)')
    if (!devboardJsV36.includes('deadlineStateOf')) problems.push('js/devboard.js: the deadline state fold (deadlineStateOf) is missing (the S244 card deadline row)')
    if (!devboardJsV36.includes('addTaskDep')) problems.push('js/devboard.js: the dep write wrappers (addTaskDep) are missing (the S246 deps UI)')
    if (!devboardJsV36.includes('task_deps')) problems.push('js/devboard.js: the payload 7th key (task_deps) fold is missing (the S241 read surface)')
    if (!boardPage.includes('data-db-filter-sprint')) problems.push('js/board-page.js: the sprint view filter is missing (the S242 kanban integration)')
    if (!boardPage.includes('deadlineSummary') && !devboardJsV36.includes('deadlineSummary')) problems.push('the deadline summary label (deadlineSummary) is missing (the S244/S245 deadline display)')
    if (!devboardJsV36.includes('depBadgeHtml')) problems.push('js/devboard.js: the dep badge grammar (depBadgeHtml) is missing (the S246 card dep row)')
    if (!devboardCss.includes('.st-')) problems.push('css/board-bundle.css: the deadline state classes (.st-*) are missing (inside the devboard part — the S244 threshold styles + the S247 AA fix)')
    if (!devboardCss.includes('#8a6428')) problems.push('css/board-bundle.css: the S247 WCAG-AA approaching color (#8a6428) is missing (inside the devboard part)')
    if (!devboardCss.includes('#4d6b4d')) problems.push('css/board-bundle.css: the S247 WCAG-AA ready color (#4d6b4d) is missing (inside the devboard part)')
    // S256: the S247b dark-theme contrast colors read from the bundle (the
    // claude-dark-theme part, 18th of 19)
    const claudeCss = (fileMap['css/board-bundle.css'] || '')
    if (!claudeCss.includes('#d9a45b')) problems.push('css/board-bundle.css: the S247b dark-theme approaching color (#d9a45b) is missing (inside the claude-dark-theme part)')
    if (!claudeCss.includes('#8fb58f')) problems.push('css/board-bundle.css: the S247b dark-theme ready color (#8fb58f) is missing (inside the claude-dark-theme part)')
  }

  // NO storage anywhere in the desktop-owned generated files (v0.1.5's rule: the
  // persisted mirror-meta pref is Go-side; the island never forks it). The bare WORD
  // may appear in comments (desktop-theme.js's header says "NO localStorage:"), so
  // the gate greps for USAGE — a member/index access on the store.
  // TWO documented exceptions, both the SAME class (S237 set it; WEB-14 joins it):
  // a settings-panel row that writes a PURE-CLIENT key — the SAME key the web
  // settings page writes and the COPIED island files read. S237: the Focus-mode
  // row writes 'hibana-focus-mode' (board-page.js reads it live). WEB-14: the
  // typing-sound twin row writes 'hibana-typing-sound' (the COPIED app.js loader
  // + the COPIED typing-sound.js engine read it on EVERY keydown — D-W14-1's
  // per-device law; a Go round-trip would ADD a divergence surface, not remove
  // one, and would break the web's own cross-surface contract). Both are UI
  // preferences, not mirror-meta state. The exception is LINE-PRECISE: every
  // other localStorage usage still fails.
  for (const rel of ['js/desktop-shim.js', 'js/desktop-audio.js', 'js/desktop-login.js', 'js/desktop-theme.js', 'js/desktop-sync.js', 'js/desktop-logout.js', 'js/desktop-newproject.js', 'js/desktop-refresh.js', 'js/desktop-update.js', 'js/desktop-settings.js', 'css/desktop-login.css', 'css/desktop-sync.css', 'css/desktop-logout.css', 'css/desktop-newproject.css', 'css/desktop-refresh.css', 'css/desktop-update.css', 'css/desktop-settings.css', 'index.html']) {
    let gated = fileMap[rel] || ''
    if (rel === 'js/desktop-settings.js' && gated) {
      gated = gated.split('\n').filter((l) => l.indexOf("'hibana-focus-mode'") === -1 && l.indexOf("'hibana-typing-sound'") === -1).join('\n')
    }
    if (/\blocalStorage\s*[.[]/.test(gated)) problems.push(rel + ': localStorage usage — the island must never touch storage (the Go mirror owns persistence; the ONLY line-precise exceptions are the S237 focus-mode row\'s hibana-focus-mode writes and the WEB-14 typing row\'s hibana-typing-sound writes — pure-client keys the web itself stores)')
  }

  // CSS url()/@import refs that are DEFINED in kept sheets but NEVER APPLIED on the
  // board surface at the pin (verified @ e6661c8): a browser only fetches a url()
  // when a RENDERED element applies it, so these cannot 404 in the embedded server.
  // They are NOT copied (the task rule: assets are copied only if referenced by the
  // kept MARKUP; guide §3.1's verified manifest excludes them). Anything missing that
  // is NOT in this documented map fails the sync below.
  const KNOWN_UNUSED_CSS_ASSETS = {
    '/logo-light.png':
      '--brand-logo/--inline-logo tokens (variables.css:494-495, themes.css:54-55, claude-dark-theme.css:206-207) are consumed only by .brand-logo (layout.css:33 — the STRIPPED topbar chrome) and .auth-logo-inline content property (the mobile inline brand the ≥1100px desktop window never shows); the gate photo panel brand resolves via the markup src (/logo-dark.png), never the url() tokens',
  }

  // (3) no 404s in the embedded server: every local href/src in index.html, every
  // @import (the CSS load graph) and every @font-face src (fonts ARE applied — the
  // text stack) must resolve to a file under dist. Lazy files (i18n-fa.js,
  // image-resize.js) are asserted present too.
  const refRe = /(?:href|src)="([^"]+)"/g
  while ((m = refRe.exec(indexHtml)) !== null) {
    const ref = m[1]
    if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:')) continue
    const clean = ref.replace(/[?#].*$/, '')
    if (clean === '' || clean === '/') continue
    // v0.1.69 (the home-entry round): /app is NOT a dist asset — it is the web's
    // own authed dashboard route (app.ts:449 @ the pin), deliberately navigated
    // through Lane D (the F1 handoff → the loopback → the real gateway page),
    // exactly like the sign-in card's /signup.html + /reset.html links ride Go
    // consts outside dist. The one exempted ROUTE href, recorded here so the
    // no-404 gate keeps catching every genuine missing asset.
    if (clean === '/app') continue
    if (!fs.existsSync(path.join(outDir, clean))) problems.push('index.html references missing dist file: ' + clean)
  }
  const extractUrl = (frag) => frag.replace(/^url\(\s*['"]?/, '').replace(/['"]?\s*\)$/, '')
  for (const cssRel of [...CSS_SHEETS, ...FONT_CSS]) {
    const cssPath = path.join(outDir, cssRel)
    const cssDir = path.dirname(cssPath)
    const css = fs.readFileSync(cssPath, 'utf8')
    // Strip data: URIs FIRST — their payloads can contain nested url(...) (base.css:211's
    // inline SVG feTurbulence filter carries filter='url(%23n)' inside the data string).
    const sansData = css
      .replace(/url\(\s*(['"])data:[\s\S]*?\1\s*\)/g, 'url()')
      .replace(/url\(\s*data:[^)]*\)/g, 'url()')
    // Strict set: @font-face srcs (applied — the board renders text in these faces) +
    // @imports (the CSS load graph itself).
    const strictRefs = new Set()
    for (const block of sansData.match(/@font-face\s*\{[^}]*\}/g) || []) {
      for (const u of block.match(/url\(\s*['"]?[^'")]+['"]?\s*\)/g) || []) strictRefs.add(extractUrl(u))
    }
    for (const imp of sansData.match(/@import[^;]*url\(\s*['"]?[^'")]+['"]?\s*\)/g) || []) {
      strictRefs.add(extractUrl(imp.slice(imp.indexOf('url('))))
    }
    const allRefs = new Set()
    for (const u of sansData.match(/url\(\s*['"]?[^'")]+['"]?\s*\)/g) || []) allRefs.add(extractUrl(u))
    for (const ref of allRefs) {
      if (/^(https?:)?\/\//.test(ref) || ref.startsWith('data:')) continue
      const abs = ref.startsWith('/') ? path.join(outDir, ref) : path.resolve(cssDir, ref)
      if (fs.existsSync(abs)) continue
      if (strictRefs.has(ref)) {
        problems.push(cssRel + ' references missing APPLIED asset (font/@import): ' + ref)
      } else if (!(ref in KNOWN_UNUSED_CSS_ASSETS)) {
        problems.push(cssRel + ' references missing dist file: ' + ref)
      }
    }
  }
  for (const lazy of ['js/i18n-fa.js', 'js/image-resize.js']) {
    if (!fs.existsSync(path.join(outDir, lazy))) problems.push('lazy island asset missing from dist: ' + lazy)
  }

  // M4 (offline-1to1 Phase 1): desktop-wake.js must ride EVERY island page
  // (the wake is an app-level concern — the reconnect + focus triggers must
  // fire from any area, not just the board), and the file must own its two
  // listeners + the binding name (the drift tripwire: a regeneration that
  // loses a page or mangles the listeners fails the gate).
  {
    const wakeJs = fileMap['js/desktop-wake.js'] || ''
    if (!wakeJs.includes("resolveBoundMethod('SyncWake')")) problems.push('js/desktop-wake.js: the SyncWake binding resolver is missing')
    if (!wakeJs.includes("addEventListener('online'")) problems.push('js/desktop-wake.js: the online listener (G10) is missing')
    if (!wakeJs.includes("addEventListener('focus'")) problems.push('js/desktop-wake.js: the focus listener (G11) is missing')
    if (wakeJs.includes("addEventListener('offline'")) problems.push('js/desktop-wake.js: no offline listener — the quiet-line offline paint is desktop-sync.js\'s own; a second listener here would double-fire')
    for (const page of ['index.html', 'sprint.html', 'sadhana.html', 'notes.html', 'sparks.html', 'spark.html']) {
      const html = fileMap[page] || ''
      if (!html.includes('/js/desktop-wake.js')) problems.push(page + ': the M4 wake script tag is missing (the reconnect + focus triggers ride every island page)')
      const wakeIdx = html.indexOf('<script src="/js/desktop-wake.js"></script>')
      const shimIdx = html.indexOf('<script src="/js/desktop-shim.js"></script>')
      const loginIdx = html.indexOf('<script src="/js/desktop-login.js"></script>')
      if (!(wakeIdx !== -1 && shimIdx !== -1 && loginIdx !== -1 && wakeIdx > shimIdx && wakeIdx < loginIdx)) {
        problems.push(page + ': desktop-wake.js must load after the shim and before the login controller — got shim@' + shimIdx + ', wake@' + wakeIdx + ', login@' + loginIdx)
      }
    }
  }

  // (4) the JS is parseable — node --check the shim + audio + login + theme + sync +
  // logout + newproject + refresh + update + settings controllers + every copied .js (belt +
  // braces over the patch step; a mangled patch must never ship). The CSS
  // sheets get the existence check above.
  for (const js of ['js/desktop-shim.js', 'js/desktop-audio.js', 'js/desktop-wake.js', 'js/desktop-login.js', 'js/desktop-nav.js', 'js/desktop-theme.js', 'js/desktop-sync.js', 'js/desktop-logout.js', 'js/desktop-newproject.js', 'js/desktop-refresh.js', 'js/desktop-update.js', 'js/desktop-settings.js', ...JS_FILES]) {
    try {
      execFileSync(process.execPath, ['--check', path.join(outDir, js)], { stdio: 'pipe' })
    } catch (err) {
      problems.push('node --check failed on ' + js + ': ' + String(err.stderr || err.message))
    }
  }

  if (problems.length) {
    fail('self-verification failed (' + problems.length + ' problem' + (problems.length === 1 ? '' : 's') + '):\n  - ' + problems.join('\n  - '))
  }
}

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------
function parseArgs(argv) {
  const args = { ref: PIN_REF, src: '/home/z/hibana-source', out: 'frontend/dist', check: false }
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i]
    if (a === '--ref') args.ref = argv[++i]
    else if (a === '--src') args.src = argv[++i]
    else if (a === '--out') args.out = argv[++i]
    else if (a === '--check') args.check = true
    else if (a === '--help' || a === '-h') {
      process.stdout.write('usage: node scripts/sync-island.mjs --ref ' + PIN_REF + ' [--src /home/z/hibana-source] [--out frontend/dist] [--check]\n')
      process.exit(0)
    } else fail('unknown argument: ' + a)
  }
  if (args.ref !== PIN_REF) {
    fail('--ref ' + args.ref + ' != the sealed pin ' + PIN_REF + '. The island is a PINNED SNAPSHOT (guide §3): bump PIN_REF + PIN_PACKAGE_VERSION in sync-island.mjs (and re-record any drifted ops/patches) to move the island — never sync an unpinned ref.')
  }
  return args
}

function main() {
  const args = parseArgs(process.argv.slice(2))
  const src = path.resolve(args.src)
  const outDir = path.isAbsolute(args.out) ? args.out : path.resolve(REPO_ROOT, args.out)
  const checksPath = path.resolve(outDir, '..', 'island.checksums.json')

  // ---- check mode: recompute + diff, never re-copy (guide §3.3.2) ----
  if (args.check) {
    if (!fs.existsSync(outDir)) fail('--check: out dir ' + outDir + ' does not exist — run the sync first.')
    if (!fs.existsSync(checksPath)) fail('--check: ' + checksPath + ' is missing — run the sync first.')
    let recorded
    try {
      recorded = JSON.parse(fs.readFileSync(checksPath, 'utf8'))
    } catch (err) {
      fail('--check: could not parse ' + checksPath + ': ' + err.message)
    }
    const current = hashDist(outDir)
    const diffs = []
    for (const key of Object.keys(recorded)) {
      if (!(key in current)) diffs.push('MISSING   ' + key)
      else if (recorded[key] !== current[key]) diffs.push('CHANGED   ' + key)
    }
    for (const key of Object.keys(current)) {
      if (!(key in recorded)) diffs.push('EXTRA     ' + key)
    }
    if (diffs.length) {
      process.stderr.write('[sync-island] DRIFT DETECTED — dist no longer matches island.checksums.json (' + diffs.length + ' entr' + (diffs.length === 1 ? 'y' : 'ies') + '):\n')
      for (const d of diffs.sort()) process.stderr.write('  ' + d + '\n')
      process.stderr.write('[sync-island] dist is generated output — never hand-fix it. Re-run the sync (and re-record drifted ops if the web ref moved).\n')
      process.exit(1)
    }
    process.stdout.write('[sync-island] --check OK: ' + Object.keys(current).length + ' files under ' + path.relative(REPO_ROOT, outDir) +
      ' are byte-identical to island.checksums.json (pin ' + PIN_REF + ' @ v' + PIN_PACKAGE_VERSION + ').\n')
    process.exit(0)
  }

  // ---- sync mode ----
  verifyRef(src, PIN_REF)
  process.stdout.write('[sync-island] syncing island from ' + src + ' @ ' + PIN_REF + ' (v' + PIN_PACKAGE_VERSION + ') -> ' + outDir + '\n')

  // Read every manifest file content-addressed from the pin.
  const blobs = {} // rel -> Buffer (verbatim copies)
  for (const rel of COPY_MANIFEST) blobs[rel] = gitShow(src, PIN_REF, rel)

  // S267 M3 — the ONE dict key the pin predates: settings.copyCode. The web's
  // invites-polish round (S267 M1) added it to the web dicts AFTER this island's
  // pin (b930b8c7); the desktop invite block's copy button needs it. Inserted
  // into BOTH dictionary COPIES here at generation time — the patch is part of
  // this script (version-controlled + drift-detectable per guide §3.3.4, never
  // a hand-edit of frontend/dist) and drops out naturally at the next island
  // re-pin (the newer web ref carries the key verbatim).
  const patchDictCopyCode = (buf, isFa) => {
    const anchor = isFa
      ? "'settings.inviteCopied': 'کد دعوت کپی شد',"
      : "'settings.inviteCopied': 'Copied invite code',"
    const key = isFa
      ? "\n      'settings.copyCode': 'کپی کد',"
      : "\n      'settings.copyCode': 'Copy code',"
    const text = buf.toString('utf8')
    if (text.includes("'settings.copyCode'")) return Buffer.from(text, 'utf8') // already at the pin (a future re-pin) — idempotent
    if (!text.includes(anchor)) fail('the i18n dict copy is missing the settings.inviteCopied anchor — the pin drifted; re-record the S267 M3 patch')
    return Buffer.from(text.replace(anchor, anchor + key), 'utf8')
  }
  blobs['js/i18n-en.js'] = patchDictCopyCode(blobs['js/i18n-en.js'], false)
  blobs['js/i18n-fa.js'] = patchDictCopyCode(blobs['js/i18n-fa.js'], true)
  const boardHtmlRaw = gitShow(src, PIN_REF, 'board.html')
  const sprintHtmlRaw = gitShow(src, PIN_REF, 'sprint.html') // S235: the sprint timeline page joins the island
  const sadhanaHtmlRaw = gitShow(src, PIN_REF, 'sadhana.html') // S19: the To-do page joins the island
  const notesHtmlRaw = gitShow(src, PIN_REF, 'notes.html') // S22: the Notes page joins the island
  const sparksHtmlRaw = gitShow(src, PIN_REF, 'sparks.html') // S24: the Ideas shelf page joins the island
  const sparkHtmlRaw = gitShow(src, PIN_REF, 'spark.html') // S24: the LEAN idea detail page joins the island

  // Patchable files as utf8 strings (the patches are exact recorded replaces).
  // css/board-bundle.css joins the utf8 map VERBATIM (no patches — S256: the
  // bundle replaced devboard.css as the CSS map member; the markers read the parts
  // inside it; writing it again is byte-identical). M9: js/app.js joins the
  // patchable set (the chrome restoration's four seams).
  const fileMap = {}
  for (const rel of ['js/devboard.js', 'js/board-page.js', 'css/board-bundle.css', 'js/sadhana-page.js', 'js/app.js', 'js/go-to.js']) fileMap[rel] = blobs[rel].toString('utf8')

  // The HTML adaptation (guide §3.2).
  const adapted = adaptBoardHtml(boardHtmlRaw.toString('utf8'))
  fileMap['index.html'] = adapted.html

  // S235: the sprint page adaptation (same strip discipline + a MINIMAL desktop-owned
  // chain — theme + shim + audio + login + the cross-page link interceptor).
  const sprintAdapted = generateSprintHtml(sprintHtmlRaw.toString('utf8'))
  fileMap['sprint.html'] = sprintAdapted.html

  // S19: the sadhana page adaptation (the strip discipline + the desktop-owned
  // chain + the Kanban back link; the page's own scripts stay VERBATIM —
  // native fetch is the transport since S17b).
  const sadhanaAdapted = generateSadhanaHtml(sadhanaHtmlRaw.toString('utf8'))
  fileMap['sadhana.html'] = sadhanaAdapted.html

  // S22: the notes page adaptation (the strip discipline + the desktop-owned
  // chain + the Kanban back link; the vault controller + the wand + the
  // guardian stay VERBATIM — native fetch is the transport since S17b).
  const notesAdapted = generateNotesHtml(notesHtmlRaw.toString('utf8'))
  fileMap['notes.html'] = notesAdapted.html

  // S24: the sparks page adaptation (the strip discipline + the KEPT htmx —
  // the shelf's own transport — + the desktop-owned chain + the Kanban back
  // link; the page's own controller + the picker + the wand stay VERBATIM).
  const sparksAdapted = generateSparksHtml(sparksHtmlRaw.toString('utf8'))
  fileMap['sparks.html'] = sparksAdapted.html

  // S24: the spark detail page adaptation (the same discipline; its own
  // script tail — image-resize + image-crop + spark-page — stays VERBATIM).
  const sparkAdapted = generateSparkHtml(sparkHtmlRaw.toString('utf8'))
  fileMap['spark.html'] = sparkAdapted.html

  // M6 (offline-1to1 Phase 3 Tier 1): the ALL-TASKS view + the ARCHIVE shelf
  // join the island — the two thin static htmx shells whose fragment reads
  // are owned at Lane B this round (ovtasks.go + archshelf.go). The SAME pin
  // (b6e32f80) — no re-pin, the pages were already on the web as-is.
  const tasksHtmlRaw = gitShow(src, PIN_REF, 'tasks.html')
  const archiveHtmlRaw = gitShow(src, PIN_REF, 'archive.html')
  const tasksAdapted = generateTasksHtml(tasksHtmlRaw.toString('utf8'))
  fileMap['tasks.html'] = tasksAdapted.html
  const archiveAdapted = generateArchiveHtml(archiveHtmlRaw.toString('utf8'))
  fileMap['archive.html'] = archiveAdapted.html

  // M7 (offline-1to1 Phase 3 Tier 2): the CALENDAR page joins the island —
  // the day-grid aggregate whose reads are owned at Lane B this round
  // (calendar.go). The SAME pin (b6e32f80) — no re-pin, the page was
  // already on the web as-is.
  const calendarHtmlRaw = gitShow(src, PIN_REF, 'calendar.html')
  const calendarAdapted = generateCalendarHtml(calendarHtmlRaw.toString('utf8'))
  fileMap['calendar.html'] = calendarAdapted.html

  // M11 (the M9b EMBEDS round): the DASHBOARD + PROJECTS pages join the
  // island — the SAME pin (dae2fc6, no re-pin; both pages were already on
  // the web as-is — the M6/M7 embed law). The Lane B halves landed as
  // M9b-1/M9b-2 (the dashboard fragment arm + the #notebook widget arms +
  // the projects fragment family with the honest degradations).
  const dashboardHtmlRaw = gitShow(src, PIN_REF, 'dashboard.html')
  const dashboardAdapted = generateDashboardHtml(dashboardHtmlRaw.toString('utf8'))
  fileMap['dashboard.html'] = dashboardAdapted.html
  const projectsHtmlRaw = gitShow(src, PIN_REF, 'projects.html')
  const projectsAdapted = generateProjectsHtml(projectsHtmlRaw.toString('utf8'))
  fileMap['projects.html'] = projectsAdapted.html

  // M14 (the Tier-3 clients round, part 3): the CLIENT-WORK home joins the
  // island — the SAME pin ec1df37d (no re-pin; the page was already on the
  // web as-is). The Lane B read family (GET /api/clients's JSON + fragment
  // arms) landed earlier this round; the three consumers (decisions
  // 133/135/136) ride the same mirror.
  const clientsHtmlRaw = gitShow(src, PIN_REF, 'clients.html')
  const clientsAdapted = generateClientsHtml(clientsHtmlRaw.toString('utf8'))
  fileMap['clients.html'] = clientsAdapted.html

  // M16 (the reports/hurdles families, rung 4): the REPORTS page joins the
  // island — the SAME pin 3a99f7dd (no re-pin; the stamping round's own
  // metadata move was the pin itself, and zero public/ bytes changed between
  // the pages' state and it). The five data arms are owned at Lane B since
  // this round's reads half (reports.go — reports.ts + timeline.ts ported);
  // this embed completes the S15 law (a bundled page's reads owned BEFORE
  // the page rides).
  const reportsHtmlRaw = gitShow(src, PIN_REF, 'reports.html')
  const reportsAdapted = generateReportsHtml(reportsHtmlRaw.toString('utf8'))
  fileMap['reports.html'] = reportsAdapted.html

  // M17b (the canvas/whiteboard page embeds — decision 138's ladder rung 3's
  // second half): the TWO BOARDS join the island — the SAME pin 9a99e187 (no
  // re-pin; the M17 data round's own metadata move was the pin, and ZERO
  // public/ bytes changed between the pages' state and it). The Lane B data
  // arms (GET /api/canvas + GET /api/canvas/full + POST /api/canvas/sync —
  // the M17 round) already serve; this embed closes the loopback gap the M17
  // record named (the pages' requests never reached the Lane B arms without
  // a doc lane). The promote arm stays Lane C (decision 154c — the web's own
  // page never queues it).
  const canvasHtmlRaw = gitShow(src, PIN_REF, 'canvas.html')
  const canvasAdapted = generateCanvasHtml(canvasHtmlRaw.toString('utf8'))
  fileMap['canvas.html'] = canvasAdapted.html

  // M18 (the gallery round — decision 138's LAST rung, the owner's call
  // decision 156): the MEDIA LIBRARY joins the island — the SAME pin
  // 9a99e187 (no re-pin; ZERO public/ bytes changed since the M17 pin). The
  // page's data arms are the round's own Lane B law: the listing over the
  // mirror's three-table JOIN + the file GET through the cache lane (the
  // on-demand fill online, the bilingual placeholder offline); the writes
  // are the S17-owned arms (PATCH + per-shot DELETE + Delete All).
  const galleryHtmlRaw = gitShow(src, PIN_REF, 'gallery.html')
  const galleryAdapted = generateGalleryHtml(galleryHtmlRaw.toString('utf8'))
  fileMap['gallery.html'] = galleryAdapted.html

  // M22b (the mirror-v12 round's page half — decision 160's split): the
  // PROJECT DETAIL page joins the island — the SAME pin 9b12b7e0 (no
  // re-pin; ZERO public/ bytes changed since the M22 pin). The page's data
  // arms are the round's own Lane B law: the detailHtml fragment render
  // (the whole #project-body rides it — htmx's hx-get fires through the
  // router to the owned arm) + the links/note/hurdles/backlog/logo
  // families; the page's native-fetch families (devtasks/sprints/
  // screenshots/archives/categories/tags) ride the arms the earlier rounds
  // own. The offline writes queue through the real outbox/media lanes.
  const projectHtmlRaw = gitShow(src, PIN_REF, 'project.html')
  const projectAdapted = generateProjectHtml(projectHtmlRaw.toString('utf8'))
  fileMap['project.html'] = projectAdapted.html

  // M25c (the D-06 settings family's page half): the SETTINGS page joins the
  // island — the SAME pin 7f6e8fe3 (no re-pin; the M25b data half landed the
  // localapi arms at this pin). The page's whole surface rides the M25b-owned
  // arms: the chrome QUARTET's cached overview + the composed me/prefs + the
  // mirror's trash listing (the age-out filter) + the queued PATCH/purge/
  // empty/avatar family through the real outbox/media lanes + the chips
  // fragment arm (the S16 round's own NOT-owned gap closes at Lane B this
  // round — GET /api/tags' HX arm + the chips' hx-delete re-render, while
  // the create form's 201-JSON swap stays the wire's PINNED observed
  // behavior, D-169). The server-only sections (the 22 MCP rows, the
  // Telegram link trio, the Obsidian import, the three file exports) answer
  // their own honest dead-wire states — the register's recorded rule-outs.
  const settingsHtmlRaw = gitShow(src, PIN_REF, 'settings.html')
  const settingsAdapted = generateSettingsHtml(settingsHtmlRaw.toString('utf8'))
  fileMap['settings.html'] = settingsAdapted.html

  // M25d (decision 133's page embed — the owner's four-part order part D):
  // the NOTIFICATIONS page joins the island — the SAME pin 7f6e8fe3 (no
  // re-pin; the pin-vs-main diff is empty — the audit's own verification, no
  // web half in scope). The page's whole data story is ALREADY OWNED: the
  // htmx fragment arm at M14 (the six aggregate queries verbatim over the
  // mirror, the S24 fall-through law) + the JSON + ?counts=1 arms at the
  // chrome cache since S15 (the badge's own surface); the route is
  // read-only at the pin — ZERO write arms, so the round owes no localapi
  // code, no migration, no battery. This embed closes the register's last
  // section-A gateway page (row 21).
  const notificationsHtmlRaw = gitShow(src, PIN_REF, 'notifications.html')
  const notificationsAdapted = generateNotificationsHtml(notificationsHtmlRaw.toString('utf8'))
  fileMap['notifications.html'] = notificationsAdapted.html

  // The seam patches (guide §4.1/§4.2) — copies only, never the source.
  const patchLog = applySeamPatches(fileMap)

  // The generated desktop-owned files: the transport shim (guide §4.3), the login
  // gate pair (guide §5.5), the theme controller (v0.1.5 — S216), the sync pair
  // (v0.1.6 — S217), and the sound engine (v0.1.13 — the owner's five-cue ask).
  fileMap['js/desktop-shim.js'] = DESKTOP_SHIM_JS
  fileMap['js/desktop-audio.js'] = DESKTOP_AUDIO_JS
  fileMap['js/desktop-wake.js'] = DESKTOP_WAKE_JS
  fileMap['js/desktop-login.js'] = DESKTOP_LOGIN_JS
  fileMap['js/desktop-nav.js'] = DESKTOP_NAV_JS
  // M11: the tour's desktop VARIANT (decision 140) — the generated file that
  // replaces the web's tour.js on the dashboard page (its exact slot).
  fileMap['js/desktop-tour.js'] = DESKTOP_TOUR_JS
  fileMap['css/desktop-login.css'] = DESKTOP_LOGIN_CSS
  fileMap['js/desktop-theme.js'] = DESKTOP_THEME_JS
  // M42/G03 (D-206): the island's settings theme-row bridge — the generated file
  // that re-registers the Alpine 'theme' component with the DESKTOP guts (the
  // Go SetTheme binding + the live-pref state + the hibana:theme relay). The
  // island count moves 127 -> 128 WITH THIS FILE (the B1 re-pin itself kept
  // 127; the bridge is D-206's own mandated member of the generated family).
  fileMap['js/desktop-theme-settings.js'] = DESKTOP_THEME_SETTINGS_JS
  fileMap['js/desktop-sync.js'] = DESKTOP_SYNC_JS
  fileMap['css/desktop-sync.css'] = DESKTOP_SYNC_CSS
  fileMap['js/desktop-logout.js'] = DESKTOP_LOGOUT_JS
  fileMap['css/desktop-logout.css'] = DESKTOP_LOGOUT_CSS
  fileMap['js/desktop-newproject.js'] = DESKTOP_NEWPROJECT_JS
  fileMap['css/desktop-newproject.css'] = DESKTOP_NEWPROJECT_CSS
  fileMap['js/desktop-refresh.js'] = DESKTOP_REFRESH_JS
  fileMap['css/desktop-refresh.css'] = DESKTOP_REFRESH_CSS
  fileMap['js/desktop-update.js'] = DESKTOP_UPDATE_JS
  fileMap['css/desktop-update.css'] = DESKTOP_UPDATE_CSS
  fileMap['js/desktop-settings.js'] = DESKTOP_SETTINGS_JS
  fileMap['css/desktop-settings.css'] = DESKTOP_SETTINGS_CSS
  fileMap['css/desktop-board.css'] = DESKTOP_BOARD_CSS
  fileMap['icon.svg'] = ICON_SVG

  // Wipe + regenerate dist (deterministic + idempotent: running twice is byte-identical;
  // stale files can never linger into the checksums).
  fs.rmSync(outDir, { recursive: true, force: true })
  for (const rel of COPY_MANIFEST) {
    const dest = path.join(outDir, rel)
    fs.mkdirSync(path.dirname(dest), { recursive: true })
    fs.writeFileSync(dest, blobs[rel])
  }
  for (const rel of Object.keys(fileMap)) {
    const dest = path.join(outDir, rel)
    fs.mkdirSync(path.dirname(dest), { recursive: true })
    fs.writeFileSync(dest, fileMap[rel], 'utf8')
  }
  // The sealed pin (guide §3.3.1).
  fs.writeFileSync(path.join(outDir, 'web-ref.json'),
    JSON.stringify({ ref: PIN_REF, packageVersion: PIN_PACKAGE_VERSION }, null, 2) + '\n', 'utf8')

  // Self-verify BEFORE writing checksums (a broken run must not stamp a green file).
  verifyDist(outDir, fileMap, src)

  // Checksums (guide §3.3.2) — outside dist, sorted, stable.
  const hashes = hashDist(outDir)
  fs.writeFileSync(checksPath, JSON.stringify(hashes, null, 2) + '\n', 'utf8')

  // Report.
  for (const line of adapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of sprintAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of sadhanaAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of notesAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of sparksAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of sparkAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of tasksAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of archiveAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of calendarAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of dashboardAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of projectsAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of clientsAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of reportsAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of canvasAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of galleryAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of projectAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of settingsAdapted.log) process.stdout.write('  ' + line + '\n')
  for (const line of patchLog) process.stdout.write('  ' + line + '\n')
  process.stdout.write('  copied   : ' + COPY_MANIFEST.length + ' manifest files (verbatim) + index.html + sprint.html (S235) + sadhana.html (S19) + notes.html (S22) + sparks.html (S24) + spark.html (S24) + tasks.html (M6) + archive.html (M6) + calendar.html (M7) + dashboard.html (M11) + projects.html (M11) + clients.html (M14) + reports.html (M16) + canvas.html (M17b) + gallery.html (M18) + project.html (M22b) + settings.html (M25c) + js/desktop-shim.js + js/desktop-audio.js + js/desktop-login.js + css/desktop-login.css + js/desktop-theme.js + js/desktop-theme-settings.js (M42/G03) + js/desktop-sync.js + css/desktop-sync.css + js/desktop-logout.js + css/desktop-logout.css + js/desktop-newproject.js + css/desktop-newproject.css + js/desktop-refresh.js + css/desktop-refresh.css + js/desktop-update.js + css/desktop-update.css + js/desktop-settings.js + css/desktop-settings.css + css/desktop-board.css (M32) + js/desktop-tour.js (M11) + icon.svg + web-ref.json\n')
  process.stdout.write('  verified : seam counts, CSS manifest order (rtl.css last), theme → shim → audio → login → sync → logout → newproject → refresh → update → settings → devboard → board-page, the login gate markup + hooks, the theme + sync + sign-out + new-project + refresh + sound + update + settings rounds (both toggle surfaces, the modal ids, click-time SetTheme/SyncNow/Logout/ApplyUpdate/SetLanguage/CheckForUpdates/SetGithubToken, the step relay, the will-not-vanish copy, the login-card reload, the planning-status create through the shim seam, the deep-link boot, the MutationObserver row, the dead-link interception, the Refresh pill + its reload, the pulled-boards reflex on the sync modal, the hero stage wiring + the seven synthesized cues + the seam observer (S234: archive + create cues + the collection-path classifier — archive-done, create-task/sprint/category, restore-archived-task, delete-archived-task, delete-category, restore-project), the hidden Update pill + its two event relays + the live bar + the restarting panel, the settings gear in the account zone + the owner\'s four-section order + the three delegation flows + the segmented controls + the live flip + the reload reflex + the three event relays + the v0.1.18 GitHub-access row (password field, Save/Remove/Enter-to-save, the connect-now re-check, both honesty lines) + the v0.1.19 test-connection button (TestGithubConnection, the typed/saved/anonymous verdict lines, the private-repo signal) + the apply-failure release-page note (#db-update-fallback, the pageOpened flag, both language pairs), no-storage (the S237 line-precise hibana-focus-mode exception)), the S237 focus-mode round (focus-core.js in the manifest + its tag + load order before devboard.js, the board-page focus layer markers, the devboard.css dim/sheet recipe, the settings panel Focus-mode row + the same-key write + the live hibana:focus-mode dispatch + the EN/FA STR pair), no-404 asset loop, S235 sprint.html embed (the strip ops + the desktop-owned chain + the cross-page link interceptor), the S238 task-view round (the board-page view layer + the card-click re-route + the sheet copy rows + the data-ok strip, the devboard.css blur+greyscale backdrops + the fixed 800×600 sheet + the .db-view family + .db-sheet-copy, the 400-weight priority labels in polish-batch/quicknotes, focus-core.js escPeel + the ?v=2/?v=28/?v=39 tag pins), the v0.1.69 home-entry round (the toolbar\'s Dashboard anchor href /app — the island→gateway affordance at the row\'s head, EN/FA via the pin\'s own nav.dashboard key), THE M32 BOARD-CHROME AMENDMENTS (the popover-offset sheet css/desktop-board.css + its <link> + the sync-family glyph law — the toolbar Sync CTA + the settings Sync-now + desktop-sync.js\'s warn icon carry the EXCHANGE shape, Refresh keeps the circular arrows, the pair never byte-identical), the S19 sadhana embed (the strip ops + the desktop-owned chain + the Kanban back link + the asset drift gate), the S22 notes embed (the strip ops + the kept guardian/wand/controller + the desktop-owned chain + the Kanban back link + the cascade shape + the asset drift gate + the lazy emoji-data edge), THE S24 SPARKS EMBED (the strip ops + the KEPT htmx — the shelf\'s own transport, the ONE bundled page that keeps it — + the desktop-owned chain before it + the Kanban back link + the cascade shape + the asset drift gate + the fetch tripwires), THE S24 SPARK DETAIL EMBED (the same discipline on the lean page — no htmx, the wand anchor, the not-found trio), THE M7 CALENDAR EMBED (the strip ops + the KEPT own-controller family [jalaali + jalali-holidays + the i18n trio + calendar-page.js] + the desktop-owned chain before jalaali + the Kanban back link + the cascade shape + the asset drift gate + the ICS route exemption), THE M17b CANVAS + WHITEBOARD EMBEDS (the strip ops with BOTH vendors banned — the first zero-kept-vendor pages — + the KEPT fabric/history/sticky/controller trio + the desktop-owned chain before fabric + the login gates + the Kanban back links + the cascade shapes incl. the bebas sheet + the asset drift gates + the queue/promote/boot tripwires), THE M18 GALLERY EMBED (the strip ops with BOTH vendors banned — the second zero-kept-vendor family — + the KEPT controller [gallery-page.js] + the restored chrome incl. nav.js + magic-wand + the desktop-owned chain before app.js + the login gate + the Kanban back link + the cascade shape + the asset drift gate + the listing/tile/delete-arms tripwires), THE M22b PROJECT DETAIL EMBED (the strip ops with alpine + idiomorph banned [zero x-data, zero hx-morph] + the KEPT htmx [the page\'s own transport] + the KEPT body-tail controller family [image-resize + chip-render + sync-state + jalaali + devboard + project-page.js] + the restored chrome incl. nav.js + resume + magic-wand + the desktop-owned chain before htmx + the login gate + the Kanban back link + the cascade shape incl. the wand sheet + the asset drift gate + the boot/fragment tripwires), THE M25c SETTINGS EMBED (the strip ops with idiomorph banned [zero hx-morph] + boot.js + the web shell out, the KEPT htmx [the page\'s own transport — #taglist\'s hx-get + the chips\' hx-delete + the create form\'s hx-post] + the KEPT ALPINE [the page\'s own x-data contract, the spec\'s law] + the kept controller pair in the wire\'s own P0 order [settings-page.js before alpine] + mcp.css verbatim at its own position [the S22-class cascade audit: 100% .mcp-* namespaced] + the desktop-owned chain before htmx + the login gate at the main mount [the page-loader anchor is dead — the web\'s own comment-swallowed markup bug, mirrored verbatim] + the Kanban back link + the asset drift gate + the P0 boot-order tripwire), THE M25d NOTIFICATIONS EMBED (the strip ops with BOTH vendors banned [zero x-data — the M17b boards\' class; zero hx-morph] + boot.js + the web shell out, the KEPT htmx [the page\'s own transport — #notif-body\'s hx-get over the M14-owned fragment arm] + the kept restored chrome chain + the body-tail controller [notifications-page.js] + the desktop-owned chain before htmx + the login gate after <body> [the page\'s own real-elements shape — no comment-swallow bug] + the Kanban back link + the cascade shape + the asset drift gate + the chips/deep-link/afterSwap tripwires), node --check\n')
  process.stdout.write('  checksums: ' + Object.keys(hashes).length + ' files -> ' + path.relative(REPO_ROOT, checksPath) + '\n')
  process.stdout.write('[sync-island] DONE. Island pinned at ' + PIN_REF + ' @ v' + PIN_PACKAGE_VERSION + '.\n')
}

main()
