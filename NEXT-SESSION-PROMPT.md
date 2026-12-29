Continue the Hibana work. **THE DESKTOP TWIN PORT — WEB-8..WEB-12: bring the
desktop to the web's level (island @ `00729f56` / web v0.4.1.101) and release the
new desktop version carrying every web update and improvement through the font-pack
round.** The owner's order (2026-12-30): "we reach hibana desktop to web's level
then polish both" — this port closes the five-round gap; the web repo is READ-ONLY
this session (its checkout feeds the localnode differentials; zero web edits).

**Read AGENTS.md in the repo root first and follow it for the whole session (BOTH
repos).**

**THE SPEC IS THE AUTHORITY: `docs/specs/twin-port-web8-web12.md` in
assadigit/hibana-desktop — read it FIRST and follow it end to end** (the state at
the open, the verified gap table, the four milestones M1–M4, the done-criteria
checklist, the read-first list). The summary lives in `docs/desktop/NEXT-SESSION-PROMPT.md`.

Repos: **assadigit/hibana-desktop** (work branch `web8-island-repin` @ `eb035b0` —
pushed, parked; the island re-pins for ALL FIVE web rounds are DONE on it: 154
files @ `00729f56`/v0.4.1.101, `sync --check OK`; what remains is the twin port +
the mirror + the release) and **assadigit/hibana-source** (main @ `0713dcf0` =
the WEB-12 docs tail, pushed + CD-live: both workers `{ok, db:up, schema 88}`;
the web release v0.4.1.101 is published; the five rounds' session records
`session-records/WEB-8..WEB-12-*.md` are the requirements).

THE STATE AT THE OPEN (verify, never assume): the released desktop is v0.1.119
(island @ `8f31cb88` / web v0.4.1.96 — five web rounds behind); `origin/main` @
`0cd70f7` carries two commits outside the branch (`7d4f1fd` the Stremio-style
Download section on the release pages + `0cd70f7` the 0.1.119 bump);
`origin/full-port` @ `2222060` carries the S08b records tail (RECON §90) not yet
in main; the branch forked from main @ `d8d396a`. CI triggers ONLY on
`[main, full-port]` + `v*-desktop` tags — branch pushes run nothing (the
parked-branch law; merging before the twin port would red the sync-scenarios
lane's m11 #notebook arms at `SYNC_REF` — that red IS the gap you are closing).
The verified gap: `quicknotes_widget_render.go` is the PRE-WEB-6 shape; NO local
`/api/scratchpaper` + `/api/linkdump` routes; NO `scratch_papers`/`link_dumps`
store tables; NO `linkdump` sync scope client (the web's D-W3-3 delta scope is
live and waiting); NONE of the 11 notebook prefs on the settings carriage. The
DONE halves (do not redo): the five island re-pins, the whiteboard retirement's
desktop half, the sadhana quadrant-defaults twin (Today ☀️ / Urgent 🔥 / No
deadline ♾️ / Personal 👤), the Download section on main.

THE MILESTONES (the spec owns the detail): **M1** the mirror extension
(`schema_v18.go` + the 11 prefs on the settings carriage + the `linkdump` scope
client + the scratch row sync + the local routes) → **M2** the Go twin family
byte-exact at `00729f56` (`quicknotes_widget_render.go` rewritten + NEW
`scratchpaper_render.go` + `linkdump_render.go` + `notebook_settings_render.go`
— the TEN settings groups incl. the TWO font dropdowns + the ld-view segment +
the Save foot) → **M3** the differentials + the full battery (the m11 #notebook
arms EN + FA byte-exact against the real localnode; vet ×2 OS · tests · race ×2 ·
gofmt · the island gate 154 @ pin · the probes · the store v18 + sync arms) →
**M4** the records debt (the WEB-12 re-pin rows + the 0.1.119 interlude rows +
this round's) + the branch reconciliation (merge main + full-port into the branch
first) + CI ×2 all-five-green + the `--no-ff` merge carrying BOTH versions + the
autorelease + the tag lane + **the v0.1.120-desktop release** (digests re-checked,
`/releases/latest` answers, the notes carrying desktop 0.1.120 + island @
`00729f56` / web v0.4.1.101 + the five rounds' owner-visible changes).

THE LAWS: §69 `git config core.fileMode false` on a recycle (check
`git diff --cached --summary` before every commit; this repo's canonical mode is
755 for scripts/yaml/json) · §70 the classic `ghp_` tokens answer 401, the
fine-grained PAT is the live form (the origin remote embeds it; `git ls-remote`
is the probe) · §73 every Farsi byte claim re-proven with character codes · the
×2 consecutive law for every battery/probe · a red is read LIVE from the logs
before any re-run · the merge law (the message prepared in a FILE +
byte-verified) · the ×2-green law before the release merge · the secrets scan on
every staged diff · the generated-file law (the island is EMITTED by
`scripts/sync-island.mjs`, never hand-edited). Go 1.27.5 at `$HOME/.local/go`
(reinstall from the go.dev tarball if the sandbox recycled it;
`PATH=$PATH:/home/z/.local/go/bin`); Playwright's browsers ride the WEB repo's
npm (`cd hibana-source && npx playwright install chromium`; the desktop probes
want `chromium_headless_shell-1260+`).

OUT OF SCOPE (the honest boundaries): ANY new web work (the web repo is
read-only); Session B — the MOBILE pass (still un-run, its own session per the
owner's split law); the maintenance seeds (the jalali.js ?v= pair, the To-Do
mid-word wrap at 980px, the mobile-nav overlap at the tablet breakpoint); the
live QA credential stays unburned (invalid_credentials — do not burn attempts);
the token rotation is the owner's call.

WHAT STANDS AT THE END: the twin port released as v0.1.120-desktop — the desktop
at BYTE-PARITY with the web's v0.4.1.101 on the whole Quick Notebook family
(offline included), after which desktop and web polish TOGETHER (every future web
change syncs to desktop in the same round — the shared-feature law). The owner's
acceptance is the witness, not the release.

credentials used, not stored.
