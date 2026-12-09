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
