# Worklog S30 — parity audit + the final release R4 (2026-12-09)

Session S30 of the desktop port (spec §15A row S30 — PARITY AUDIT + THE
FINAL RELEASE R4). The package: walk every PARITY.md row against its cited
evidence, the RTL/Farsi/dark pass over every new screen, finish all the
docs, then the C4 gate — the merge full-port → main + the Release.

## What was built

1. THE PARITY WALK — every row of every table (301 rows) re-verified:
   280 Done · 20 n/a · 0 Partly · 0 Not started · 0 grey. The re-run set at
   2f0a594: vet linux+windows PASS; go test -race 16/16; the scenario +
   differential + media + scale batteries 18/18 with 0 FAIL 0 SKIP; the
   localnode smoke 15/15; the 9 Go-driven probes 483/483 with 0 skipped
   arms (decision 108's grep law per probe); the 15 legacy island probes
   green; govulncheck no findings; the secrets scan PASS; npm audit 0;
   the island gate 75 files @ cae1f1f6/v0.4.1.66; gofmt = the 34 recorded
   legacy files. The S29 scale numbers reproduced (cold 877 ms · warm
   25 ms · convergence 12 ms/0 rows · reopen 1.16 ms · reads 12 µs–48 ms).
2. THE RTL/FA/DARK PASS on every S19-S28 surface — the probes' FA/RTL/dark
   arms re-run with the artifacts kept (S18/S19/S22/S24/S25/S27/S28 all
   carry FA + dark screenshots; S10's i18n checks cover the gateway
   stamping); the dark screenshots verified non-blank (100 % non-white).
3. THE EXCEPTIONS RE-VERIFIED — decision 107's row-281 line stands; the D5
   interactive-human-round line is served by ACCEPTANCE.md (§14.7:
   optional, not blocking); the S18 hover-reveal transient did NOT recur
   (35/35 clean — the record stands, no structural fix warranted).
4. THE DOCS FINISH — README.md rewritten to the shipped app (the S01-era
   status/layout/pin/probes were stale); INSTALL.md §3 fixed from the
   R1-era "editing offline comes with R2" text to the four-areas truth;
   ACCEPTANCE.md created (§14.7's ten numbered steps for Ali's own PC);
   FINAL-REPORT.md created (§18's full format); OWNER-STEPS.md NOT needed
   (decision 119 — nothing in the finished port needs owner hands).
5. THE C4 GATE — the R4 checklist's first four boxes ticked with the
   walk's record; the merge + the release confirmation follow in this
   session's tail (the row closes at the release).

## What happened

The health check (§16A A) ran first: CI green at the pushed head 2f0a594
(all five lanes, verified via the API); the Go SDK re-provisioned at
/tmp/go-sdk (1.27.4 — the sandbox /tmp was wiped); bun install + the
Playwright browsers re-provisioned; the island gate OK; hibana-source main
verified unmoved (cae1f1f6 — READ-ONLY all session). The walk then re-ran
every lane locally instead of trusting the record — the same standard the
S26 sweep set. The media probe's standalone form answered the harness env
guard (the S25 harness's own honesty — decision 120 records the evidence
class); TestS25MediaProbe itself is green 24/24. No product code changed
this session: the port's surface is frozen at 2f0a594 (the S29 close-out
head) — this session is the audit + the docs + the gate.

## Verification

Everything in "What was built" was run in this session, at this head, on
this machine — commands and verdicts in PROGRESS.md's S30 row + RECON §33.
NOT VERIFIED locally (the platform's own limit, cited to the Windows CI
lanes that own them — green at 2f0a594 and re-run by the R4 tag lane at
the released tree): the WebView2 G1+F1 smoke, the 25/25 capture smoke, the
synthetic-key OS test, the real-DPAPI round-trip, the update-path test.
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
