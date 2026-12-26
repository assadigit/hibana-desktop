Continue the Hibana work. **S08 — the owner's five orders — Session A′ (the
desktop twin half) is LANDED on `full-port`: implemented + verified +
recorded + pushed; the release ladder (v0.1.117-desktop) WAITS FOR THE
OWNER'S CALL — A′ implements + verifies + records, the owner decides the
release.** The round's three-session split stands: Session A (web,
desktop-viewport) is CD-live at v0.4.1.95; Session A′ (this repo's twin
half) is this landed state; **the NEXT session to run is Session B — the
MOBILE pass (a SEPARATE session per the owner's order: mobile and web are
NEVER in the same session; never in the same session as A′ either).**

**Read AGENTS.md in the repo root first and follow it for the whole
session.**

Repos: assadigit/hibana-desktop (full-port — the S08 A′ head; main stays at
the v0.1.116-desktop release lane until the next release merge) and
assadigit/hibana-source (main @ the Session-A docs tail; the feature commit
`e6ca8eed` = v0.4.1.95 is the round's web half — CD-live on hibana.ir).

FIRST — read AGENTS.md (both repos), then `docs/S08-SPEC.md` (the round's
brief — the five orders F1–F5 + the locked decisions) +
`hibana-source/docs/S08-SESSION-A2-PROMPT.md` (the A′ brief this session
executed) + RECON §87 (the S08 A′ close: the Go twins + the store v17 +
the D-170 re-pin @ e6ca8eed/v0.4.1.95 + the battery + the honest limits) +
§70 (the push-mechanics law) + §73 (the echo law). THE STATE AT THE OPEN
(verify, never assume): full-port = the S08 A′ head (the Go twins + the
store v17 + the re-pin + the records tail); the island @ e6ca8eed /
v0.4.1.95 (129 files); both live D1s at schema 80 (migration 0080 applied
by Session A); 0 archived rows anywhere (the stage is born empty); Go
1.27.5 at $HOME/.local/go (reinstall from the go.dev tarball if the
sandbox recycled it; PATH=$PATH:/home/z/.local/go/bin; Playwright's
browsers ride the WEB repo's npm — `cd hibana-source && npx playwright
install chromium`; the desktop probes want chromium_headless_shell-1260+).
THE §69 FILE-MODE LAW: `git config core.fileMode false` on a recycle (THIS
repo's canonical mode is 755 for its scripts/yaml/json — check
`git diff --cached --summary` before every commit). THE §70 PUSH-MECHANICS
LAW: the classic ghp_ tokens answer 401; the fine-grained PAT is the live
form. THE §73 ECHO LAW: any mojibake claim is re-proven with character
codes (the S08 FA bytes — status.archived = بایگانی — rode this).

WHAT STANDS (the owner's witnesses): the S08 round's OWN acceptance (the
web half live on hibana.ir at v0.4.1.95 now + the desktop half after the
eventual v0.1.117-desktop release's ~2h auto-updater: the six-box carousel
with the Archived drawer, the bordered stage boxes, the barless rows, the
bold to-do titles, the Settings check-in toggle) · the live QA credential
(invalid_credentials, fourteen honest records — do not burn attempts) ·
the token rotation (genuinely due). The maintenance seeds stay recorded,
untouched: the jalali.js ?v=1/v=2 pair, the To-Do mid-word wrap at 980px,
the mobile-nav overlap at the tablet breakpoint.

SESSION B — THE MOBILE PASS (a SEPARATE session, the owner's order): the
five orders verified + refined where the small viewport needs it (the 6th
box on the phone carousel at 390px, the check-in strip hidden/off on
mobile, the bold to-do rows at small widths, the border parity at the
phone widths) + the mobile screenshot families (EN/FA × light/dark at
390px/980px, the S07 evidence pattern) + its own island bump + its own
records tail. NO mobile-view work rode A′ — the scope law held.

THE RELEASE LADDER (v0.1.117-desktop) when the owner calls it (the
standing law — the merge + the ×2 CI + the autorelease + the tag lane +
the digest re-checks; the RECON §86 record is the recipe). Until then the
desktop battery (the m11/m22b differential family + the probes + the
island gate) is the honest check.

credentials used, not stored
