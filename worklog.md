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
