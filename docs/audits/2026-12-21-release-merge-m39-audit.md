# The release-merge audit — M39: the v0.1.105-desktop rung through the merge law (the M38 fix + the M37 arms ride it)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-21 · Branch: full-port (post-M38b, the records head 259c406; CI run 50656611811 attempt 1 ALL GREEN at that head, re-verified at this open) · The owner's own pick at the M38b close: the §72-promoted candidate 1 + the in-session answer on the whiteboard-drain class's disposition.

## 0. The round's own shape (the owner's two answers, recorded as decisions)

- **D-189 (the owner, at the open)**: this session's round = **THE NEXT RELEASE MERGE** — the promoted candidate. A product round that merges full-port → main per the merge law; the M38 fix (the delete-vs-edit same-clock verdict) + the M37 evidence arms ship together on the v0.1.105-desktop rung.
- **D-190 (the owner, in-session)**: the whiteboard-drain class's disposition — **CLOSE IT at this round's close if every release lane stays green** (the recorded rule at §72: "if CI stays green across the coming rounds, the class closes as the recorded harness artifact"). The close ends the WATCH, not the arms: the re-nudge + the health print + the failure print all stay standing in the code.
- **ZERO product bytes this round.** The merge ships already-built, already-CI-green bytes; the round's own commits are ceremony + records only. No workflow bytes, no web bytes, the pin rides UNMOVED (D-170).

## 1. What ships (the 10 commits origin/main..origin/full-port, pinned at this open)

The merge-base is **21b08f9** (the S4-ter fix — the M36/S4-ter repair merge's own second parent). What full-port carries past it:

| commit | what it is |
| --- | --- |
| 5181a61 | the M36 records tail (records-only; never merged — rides this release) |
| 57e4585 | the M37 ritual (the outbox-read-dig audit + spec; docs-only) |
| 6b7959c | the M37 build — the OutboxRows evidence channel + probe-whiteboard's every-run health arm + the failure print carrying the ACTUAL standing rows + the bounded half-window re-nudge (test + probe code only) |
| c4143c3 | the M37 tier2 rider — desktop.yml's `probe-tier2-a${{ github.run_attempt }}` evidence name (the S4-ter exception recorded at the site: evidence artifacts are suffixed, the release-ASSET bundle never) |
| 7c6d630 | the M37 records tail |
| d40579c | the M37b records tail (the push-close, §70) |
| 65df5de | the M38 ritual (the stamp-race-dig audit + spec; docs-only) |
| **7b71526** | **the M38 product fix** — applyTombstonesTx's same-clock verdict (localRowPartsTx + the trash guard + the tombstone-vs-base decision for queued patches) + the delta_stamp_seam_test.go battery |
| db424f7 | the M38 records tail |
| 259c406 | the M38b records tail (the push-close, §72) |

The CI evidence at those heads (re-verified at this open through the authenticated API): run 50617191172 — attempt 1 ALL GREEN + the failed-job re-run + the FULL re-run ALL GREEN at 7c6d630 (the M37b close; the recorded stamp-window flake told honestly between); run 50653301880 — attempt 1 + the FULL re-run BOTH ALL GREEN, ZERO flakes, at db424f7 (the fixed M15 seam green both times); run 50656611811 — attempt 1 ALL GREEN at 259c406 (the newest run on the branch; nothing newer has landed).

The pin rides at **6741cc05 / v0.4.1.82** — the island gate `--check` OK 126 files at this open; the DT-1 twins (WEB_REF + WEB_VERSION + SYNC_REF) all at 6741cc05/"0.4.1.82"; both workers probed {ok:true, db:"up", schema_version:"78"} (prod hibana.ir + dev hibana.aliassadi.workers.dev). Zero web bytes this round → nothing to deploy; the workers already ride the v0.4.1.82 generation and are re-probed at the close.

## 2. The merge mechanics audited (the base, the sides, the clean dry-run)

- **The sides since the base**: main advanced only through the autorelease's own bump lineage (a0b74c7 → the S4-ter repair merge 69916b9 → f3dd7e1) — the version files on main read **0.1.104** (wails.json productVersion, versioninfo 0.1.104.0, main.go 0.1.104-dev, desktop.yml's dev placeholder `$v = '0.1.104-dev'`, make-portable's default). full-port's 10 commits touch **none** of the version files (full-port's placeholders still sit at the 0.1.76 era — the release ladder owns the numbers on main, by design).
- **The dry-run at this open**: `git merge-tree --write-tree origin/main origin/full-port` → **EXIT=0, tree d386ff2, ZERO conflicts** — the merge takes main's 0.1.104 numbers and full-port's 10 commits' bytes. No hand-resolution, no merge-commit content beyond the law's own shape.
- **The merge law** (the §16A-B C4 gate + the M36 execution): the `--no-ff` merge is the full-port law's ONLY merge (full-port → main); **the message carries BOTH versions** — desktop 0.1.105 + island @ 6741cc05 / web v0.4.1.82 (the M36 merges' own message shape: "Hibana 0.1.105 (island @ 6741cc05 / web v0.4.1.82) — M39: …"); the author = the session's assadigit identity (the M36 merges 2dc2782/69916b9' own shape; the bump commits stay the bot's).
- **The gate before the merge**: CI ×2 CONSECUTIVE at the round's own head (the ritual commit's head) — attempt 1 + the FULL re-run, both ALL GREEN, exactly the M36/S4 shape (at f82be81: attempts 1+2 ALL GREEN → the merge).

## 3. The autorelease ladder audited (what happens on the main push)

1. **The guards pass**: the merge commit is not a bump commit (the loop guard), carries no release tag, and is the tip — the run proceeds.
2. **The version math**: the latest `vX.Y.Z-desktop` tag = v0.1.104-desktop → the next rung = **v0.1.105-desktop**.
3. **The lockstep bump** (hard rule 9): wails.json + versioninfo.json + the desktop.yml dev placeholder + make-portable's default + main.go's stamp, all at 0.1.105, on the bump commit `chore(release): bump to 0.1.105 (auto-release)`.
4. **The annotated tag** v0.1.105-desktop, its message = the commit-range log since v0.1.104-desktop (the 10 commits + the merge), both versions carried.
5. The bump push (main + tag) rides RELEASE_PAT — the bot's own secret, not ours.
6. **The tag lane** (desktop.yml, `tags: ['v*-desktop']`): **ALL SIX** — build · probe · security · localnode · sync-scenarios · release. The release job downloads the **NAME-STABLE `hibana-windows`** artifact (the S4-ter law: the release-ASSET bundle is never suffixed; the suffix law covers evidence only) and publishes with the BOTH-versions notes; its idempotent re-run design (fill the MISSING assets only, exit 0) rides the stable name.

## 4. The whiteboard-drain class's disposition (D-190 — the close's evidence set)

Every lane this round prints the census (the standing rows + `uploaded=` + `nudged=`): the pre-merge CI ×2 at the ritual head + the tag lane's probe job + the records-head run. If **every** lane stays green, the class records **CLOSED as the predicted harness no-loop artifact** (the M37 audit's own mechanism: the late writer lands post-round; the M38b census's first CI firing — seq 5, waiting=0, polls=76, nudged=true — is the arm's design fulfilled in CI). If any lane reds, the recorded rules run BEFORE any re-run: `created_at` post-round = the artifact (the class closes); a row the round shipped but the queue still holds = the read's own lie (the print IS the repro); `attempts>0 + last_error` = a real drain-class find (a new dig opens before the release proceeds).

## 5. The risks + the honest boundaries

- **(a) NO workflow bytes this round — and THE S04 BRANCHES-MANGLING CLASS CLOSES as a recorded display artifact, never a repo fact**: the byte-level ground truth (ord() character codes — immune to the terminal echo) proves desktop.yml's trigger line reads `branches: [main, full-port]` and autorelease.yml's reads `branches: [main]` at EVERY historical head checked (9686ee3, 0023007, 2dc2782, 16aca72, a0b74c7, 21b08f9, f3dd7e1, origin/main, 259c406 — the whole recorded life of the class). The mangling existed only in the terminal echo, which eats bracket-escape-shaped byte sequences (`[m` out of `[main`, `[ha` out of `[hard`); it bit THIS session twice before the codes caught it — first as the apparent "second instance" in autorelease.yml, then as the apparent corruption of this round's own commit echo (both disproven by the codes: the commit message is byte-intact). The recorded candidate 4 (the cleanup) retires: there are no bytes to clean. THE LESSON for every future session: a bracket-shaped "mangling" claim is re-proven with character codes (python ord / spaced hex), never with the echo — the echo is not evidence.
- **(b) The M38 local-shape laws stand** (§71): the scale scenario's 30s cold-pull budget is the CI's own NON-race step's budget; the all-probe-gates-open full-suite shape is a shape no lane runs — the lanes own their batteries. This round runs no local Go batteries at all (zero product bytes; the four teeth run on the round's own docs-only diffs).
- **(c) The known flake classes**: the stamp-race class is FIXED by the very bytes this merge ships (CI-green ×2 at db424f7, green again at 259c406); the whiteboard class per §4; the M7 calendar date-window law (§68): TODAY+10/+11/+12 — on 2026-12-21 the +12 horizon sits at 2027-01-02, inside the window's crossing zone; the walk-home belt handles it (check the window FIRST if a calendar-probe failure reappears).
- **(d) The push mechanics** (§70, held three sessions running): the classic ghp_* answers 401 (dead/rotated — the M25d class; mint a fresh one only if the classic form is wanted); the fine-grained PAT pushes ONLY through the login-username form `https://assadigit:<PAT>@github…`; **the dry-run push is the ONLY proof of write scope** — run it before each real push (the ritual commit's, the merge's). The CI re-runs ride the same PAT's actions write scope (the M37b/M38b precedent); a 403 there stops the round for the owner, never a workaround.
- **(e) The digests**: every asset downloaded + sha256 re-checked against checksums.txt (the installer + the portable zip + the zip's inner hibana.exe — the M36 close's own shape).
- **(f) NOT VERIFIED from Linux** (the honest class): the real Windows desktop UI (D-183's real-WebView2 class — the CI arms keep pinning the pair in the lane); the owner's machine takes the release through the auto-updater within two hours (the §16A-B C4 record).
- **(g) Rollback shape**: the merge is reversible on main (the pre-merge sha recorded); the tag + the release are deletable-but-recorded — a PUBLISHED rung's rollback needs the owner's call (the S4-ter precedent only freed a never-published rung).

## 6. What this audit did NOT do

- No local Go batteries (zero product bytes — the CI lanes own the batteries per the M38 local-shape law; the four teeth run on the docs-only diffs).
- No live desktop run (Linux; D-183's class — the tag lane's Windows build + smoke arms are the honest check).
- No web-side work (the pin rides unmoved; nothing to deploy; the workers re-probed at the close).

credentials used, not stored
