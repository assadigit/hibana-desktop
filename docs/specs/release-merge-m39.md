# Spec M39 — THE NEXT RELEASE MERGE (the v0.1.105-desktop rung: the M38 fix + the M37 arms ride it)

> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

Date: 2026-12-21 · Branch: full-port → main · The audit: docs/audits/2026-12-21-release-merge-m39-audit.md (read it first) · The owner's answers: D-189 (the round pick) + D-190 (the whiteboard class's close-on-green disposition), both recorded in the audit §0.

## The goal

Ship the M38 same-clock fix + the M37 evidence arms (+ the M36/M37/M38 records commits) to users through the ONE lawful merge — full-port → main, --no-ff, both versions carried — and let the release ladder (the autorelease's bump + annotated tag → the tag lane ALL SIX → the digests → /releases/latest) publish **v0.1.105-desktop**, watched end to end, with every gate green ×2 and the records tail closing the round.

## SCOPE — five arms

- **A1 THE RITUAL**: this spec + the audit, one docs-only commit on full-port; the four standing teeth on the diff (gofmt = the 34 legacy files exactly · vet linux + GOOS=windows EXIT=0 · the island gate `--check` OK 126 files @ 6741cc05/v0.4.1.82 · the S29 secrets scan zero hits, both scopes, run after staging).
- **A2 THE PUSH + CI ×2 AT THE RITUAL HEAD**: the dry-run proof (the §70 login-username form; the only write-scope proof) → push full-port → CI attempt 1 → the FULL re-run (attempt 2) → BOTH ALL GREEN, zero flakes honestly told → the whiteboard census prints collected from both attempts (the standing rows + uploaded= + nudged=).
- **A3 THE MERGE**: `--no-ff` full-port → main, the message carrying BOTH versions (desktop 0.1.105 + island @ 6741cc05 / web v0.4.1.82), the assadigit identity, the pre-merge dry-run re-check → push main (the login-username form, dry-run proof first) → watch the autorelease: the lockstep bump `chore(release): bump to 0.1.105 (auto-release)` + the annotated tag **v0.1.105-desktop**.
- **A4 THE TAG LANE + THE RELEASE ANSWERS**: the tag lane ALL SIX (build · probe · security · localnode · sync-scenarios · release) watched to completion → every asset digest re-checked against checksums.txt (the installer + the portable zip + the zip's inner hibana.exe) → /releases/latest answers **v0.1.105-desktop** (3 assets) → both workers re-probed {ok, db:up, schema_version:78} (prod hibana.ir + dev hibana.aliassadi.workers.dev; probed twice per the consecutive law).
- **A5 THE RECORDS TAIL**: RECON §73 (the round's record) + the PROGRESS M39 header + the M39 row + the worklog M39 entry + the whiteboard-drain class's disposition per D-190 (close-on-green with the census evidence collected across A2 + A4; any red reads the failure print BEFORE re-running, per the class's recorded rules) + the next NEXT-SESSION-PROMPT (the S04 cleanup candidate RETIRED as the display artifact, the ord() lesson recorded). The four teeth on the diff → the dry-run proof → push → CI at the records head watched green.

## OUT OF SCOPE

- The S04 branches-mangling cleanup — the candidate RETIRES this round: the class closes as the recorded display artifact (the audit §5a's ord() ground truth: the lines were never mangled at any historical head; the echo ate `[m`/`[ha`-shaped sequences and faithful records carried the phantom). **Zero workflow bytes this round.**
- Any web round / re-pin (D-170: the pin moves ONLY with an atomic re-pin; none ordered — the pin rides 6741cc05/v0.4.1.82).
- Any product Go bytes (the round ships the already-built M37/M38 bytes; the CI lanes own their batteries).
- The real-WebView2 class (D-183 — stays honestly NOT VERIFIED from Linux; the CI arms keep pinning the pair in the lane).

## DECISIONS

- **D-189 (the owner, at the open)**: the round = THE NEXT RELEASE MERGE (the §72-promoted candidate 1). Reversible by: not pushing the merge (the ritual commit alone is a lawful stop).
- **D-190 (the owner, in-session)**: the whiteboard-drain class CLOSES at this round's close if every release lane stays green — recorded as the harness no-loop artifact the M37 audit predicted; the arms (the re-nudge + the prints) stay standing in the code. If any lane reds: the print is read first; the disposition then follows the class's recorded rules, and the owner is told.

## STEP-BY-STEP PLAN

1. Commit A1 (the audit + this spec) on full-port; run the four teeth on the staged diff; verify zero product/workflow bytes in `git show --stat`.
2. The dry-run push (the login-username form) → the real push of full-port → note the new head sha.
3. Watch CI at the pushed head to completion (attempt 1) → the FULL re-run via the API → watch attempt 2 to completion → the ×2 pair ALL GREEN. Collect the census prints (the probe lane's standing-rows print + uploaded= + nudged= from each attempt).
4. Re-verify no drift (origin/full-port still the pushed head; origin/main still f3dd7e1) → re-run the merge dry-run (`git merge-tree --write-tree`) → the `--no-ff` merge on a local main with the BOTH-versions message → the dry-run push of main → the real push of main.
5. Watch the autorelease run to completion: the bump commit on main + the annotated tag v0.1.105-desktop pushed.
6. Watch the tag lane to completion: ALL SIX jobs green (any red: read the failure detail first; the recorded flake laws — failed-job re-run, the full re-run — apply; the whiteboard red follows D-190's print-first rule).
7. The digests: download every asset, sha256 against checksums.txt.
8. /releases/latest must answer v0.1.105-desktop with 3 assets (the name-stable law: `hibana-amd64-installer.exe` + `hibana-portable-0.1.105.zip` + `checksums.txt`).
9. Both workers re-probed ×2 (prod + dev) — {ok:true, db:"up", schema_version:"78"}.
10. Write A5 (the records tail: RECON §73 + PROGRESS + the worklog + the next prompt; the whiteboard disposition per the actual evidence) → the four teeth → the dry-run proof → push full-port → CI at the records head watched green.
11. The next NEXT-SESSION-PROMPT saved credentials-free for the owner's next open.

## DONE CRITERIA

- [ ] A1 landed: the ritual commit pushed; the four teeth green on the docs-only diff; zero product/workflow bytes.
- [ ] CI ×2 CONSECUTIVE at the ritual head: attempt 1 + the FULL re-run, both ALL GREEN (any flake honestly told with its class name before the re-run).
- [ ] The census prints collected from both attempts (the standing-rows print + uploaded= + nudged=).
- [ ] The --no-ff merge pushed to main carrying BOTH versions; the pre-merge dry-run clean; the identity = assadigit.
- [ ] The autorelease watched: the lockstep bump commit + the annotated tag v0.1.105-desktop.
- [ ] The tag lane ALL SIX GREEN, watched to completion.
- [ ] Every asset digest re-checked against checksums.txt (the installer + the zip + the inner exe) — MATCH.
- [ ] /releases/latest answers v0.1.105-desktop (3 assets, the unsuffixed release-asset names per the S4-ter law).
- [ ] Both workers re-probed {ok, schema 78} ×2 (prod + dev).
- [ ] The whiteboard-drain class's disposition recorded per D-190 with the evidence (closed on all-green; or the print read first and the class's recorded rules followed).
- [ ] The records tail complete (RECON §73 + the PROGRESS M39 header + row + the worklog M39 entry + the next prompt), pushed, CI green at the records head.
- [ ] The pin UNMOVED at the close (the island gate --check OK 126 files @ 6741cc05/v0.4.1.82) · zero workflow bytes · zero web bytes.

credentials used, not stored
