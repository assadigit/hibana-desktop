Continue the Hibana work. **S08 — the owner's five orders — is SPEC'D AND READY;
the round runs in three sessions (the owner's split: mobile and web NEVER in the
same session). The next session to run is the WEB half (Session A) — the desktop
half (Session A′, this repo) runs immediately after it.** The spec:
`docs/S08-SPEC.md` (a byte-identical copy in BOTH repos; the five orders F1–F5 +
the locked decisions: **Archived** as a TRUE 6th stage value `status='archived'`
— migration 0080 on the web + the store v16→v17 CHECK twin here / both surfaces
[the 6th dashboard box + the projects-page Archived group] / the identity-hue
`.spr-bar` REMOVED from the carousel rows / bold to-do items with the P&T token
set on BOTH surfaces / the check-in toggle `dash_show_checkin` default On joining
the migration-0022 prefs family). The web session prompt:
`hibana-source/docs/S08-SESSION-A-PROMPT.md` (also copied here at `docs/`).
Remember: every change in hibana web must be applied to hibana desktop for a
consistent experience (the DT-1 twins + the island pin law — the pin moves ONLY
with the atomic D-170 re-pin; the island count is **129**).

**Read AGENTS.md in the repo root first and follow it for the whole session.**

Repos: assadigit/hibana-desktop (full-port @ `3ff0e63` — the S07 release close;
main at the v0.1.116-desktop release lane) and assadigit/hibana-source (main @
`7dc4a485` at the open — **Session A must land + push its S08 web half before
this repo's A′ session starts**; the A′ prompt is
`hibana-source/docs/S08-SESSION-A2-PROMPT.md`, written by Session A from its
ACTUAL state — read THAT, not this file, when A′ opens; this file is the pointer
+ the standing context).

FIRST — read AGENTS.md (both repos), then the S08 spec (docs/S08-SPEC.md — the
impact maps are file:line-verified at the spec's filing; re-verify at the pin) +
RECON.md §86 (the v0.1.116 release close) + §70 (the push-mechanics law) + §73
(the echo law), and the Session-A prompt (docs/S08-SESSION-A-PROMPT.md). THE
STATE AT THE OPEN (verify, never assume): full-port = the S07 release close; the
web half CD-live at v0.4.1.94 until Session A bumps it to v0.4.1.95; both workers
{ok, schema 79} → **Session A adds migration 0080 → schema 80 on the web + the
store v17 here**; Go 1.27.5 at $HOME/.local/go (reinstall from the go.dev tarball
if the sandbox recycled it; PATH=$PATH:/home/z/.local/go/bin; Playwright's
browsers ride the WEB repo's npm — `cd hibana-source && npx playwright install
chromium`; the desktop probes want chromium_headless_shell-1260+). THE §69
FILE-MODE LAW: `git config core.fileMode false` on a recycle (THIS repo's canonical
mode is 755 for its scripts/yaml/json — check `git diff --cached --summary` before
every commit). THE §70 PUSH-MECHANICS LAW: the classic ghp_ tokens answer 401; the
fine-grained PAT is the live form. THE §73 ECHO LAW: any mojibake claim is re-proven
with character codes (the S08 FA bytes — status.archived = بایگانی — ride this).

THE A′ HALF (run ONLY after Session A is pushed — its head is the pin):
the byte-exact Go twins for every SSR/markup change Session A made
(dashboard_render.go [the .spr-bar removal], dashboard_fragment.go [the six-box
carousel + the archived fetch + the indicator], checkin_render.go [the due
query's active-five filter + the dash_show_checkin condition],
dashboard_render_todo.go + the to-do page's twin [the bold titles — CSS rides the
island; verify markup parity], projects_fragment.go [the Archived group],
settings.go [the DashShowCheckin struct field + the seats switch + the local
PATCH], the store v16→v17 [the projects CHECK twin gains 'archived' + the
users.dash_show_checkin column + the warm-upgrade arm + the S14 ladder rung
re-pin]) + the island re-pin at Session A's head (D-170 atomic: desktop.yml
WEB_REF/WEB_VERSION/SYNC_REF together; the island count 129 — verify) + the full
battery (go vet linux + GOOS=windows · go test ./... · race ×2 SKIP-grep empty ·
gofmt = the 33 legacy files exactly · the island gate --check · the D-165
parse-check · the m11 differential family vs the real localnode at the pin —
re-pinned for the six boxes + the due filter + the toggle arms + one seeded
archived project · m22b + m25c + s22 probes · the web battery re-run fresh at the
pin: npm run verify + the S08 e2e). The release ladder when the owner calls it
(the merge law + the ×2 CI law).

THE OWNER'S STANDING WITNESSES (unchanged): the S07 VISUAL ACCEPTANCE (the refined
card live on hibana.ir at v0.4.1.94 / the desktop's v0.1.116 auto-update) now
JOINED by the S08 round's own acceptance when it ships; the live QA credential
(invalid_credentials, fourteen honest records); the token rotation (genuinely due).
The maintenance seeds stay recorded, untouched: the jalali.js ?v=1/v=2 pair, the
To-Do mid-word wrap at 980px, the mobile-nav overlap at the tablet breakpoint.

THE KNOWN FLAKE CLASSES (recorded, never silently re-run): the M36/S4 lost-report
class · the M11 measurement races (belted in M42) · the probe load-flake class ·
the whiteboard-drain family (§71/§72) · the s182 fade-edge + the s120
recording-tile e2e arms. A red is read LIVE from the logs before any re-run; a
second consecutive red is a real regression. THE S07 ROUND'S OWN FIND: a
hand-drawn SVG in a fragment drifts from the icon set — render through the ONE
icon vocabulary (the m11 byte-compare catches it; the S08 archive icon rides this
law). THE D1 FIND: seed DISTINCT updated_at stamps on due-state fixtures.

credentials used, not stored
