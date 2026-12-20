> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Spec M38 — THE M15 DELETE-VS-EDIT STAMP-RACE DIG (the same-clock fix, all patch families)

The owner's call at the M37 close (their own pick from the recorded
candidates): **the timestamp-resolution race class's own dig — hit twice
(5523122 + run 50617191172) — built in this session** (the M36/M37
precedent: the ritual + the build + the records in one session). The audit
(docs/audits/2026-12-20-stamp-race-dig-audit.md) carries the facts; this
spec carries the plan. The owner's clarification answers landed in-session:
**D-186 = A (the same-clock fix)** and **D-187 = A (all patch families)**.

## The mechanism (the audit §1, one paragraph)

`applyTombstonesTx`'s freshness skip (`delta_tombstones.go:194`,
`stamp >= t.DeletedAt`) compares the LOCAL row's `updated_at` — after a
queued local edit, the LOCAL clock's millisecond (PatchClientTask's
`store.NowISO()`) — against the SERVER's tombstone `deleted_at` (the
localnode's `new Date().toISOString()`). When the two stamps land in the
same millisecond the skip eats the delete-vs-edit verdict: no conflicts row,
the moot op unswept, the row a local zombie with the §8.4 surface
(Restore-as-new / Discard) never rendered — in the test the "got 0" flake,
in the real product a permanent suppression under any positive user-clock
skew (the audit §2).

## SCOPE — three arms

1. **A1 — THE DETERMINISTIC REPRO (store-level, literal stamps)**: a new
   battery `internal/store/delta_stamp_seam_test.go` manufacturing the
   collision verbatim: seed a clients-family task at T0, enqueue
   `task.patch` with `BaseUpdatedAt = T0`, bump the row's `updated_at` to
   T1, apply a tombstone `DeletedAt = T1` (the same-millisecond collision).
   On the CURRENT tree this test FAILS (no conflict) — run FIRST as the
   mechanism's local proof, recorded in the round's record; with A2 it
   greens. The belt's companion pins:
   - the STALE-TOMBSTONE restore: `base > DeletedAt` → the row + its queued
     patch stand, NO conflict, the op survives for the drain onto the
     restored row;
   - the TRASH-ECHO-with-patch: a soft-delete family row (deleted_at set,
     equal to the tombstone's stamp) with a queued patch → the trash view
     keeps the row, NO conflict (the fix must not leak the patch decision
     into the trash echo — TestApplyDeltaTombstoneSequencing (3) stays
     green untouched).
2. **A2 — THE SAME-CLOCK FIX (`internal/store/delta_tombstones.go`,
   `applyTombstonesTx` only)**: for a row with a QUEUED PATCH, the
   delete-vs-edit verdict is decided by the TOMBSTONE vs THE EDIT'S BASE —
   both SERVER moments, no local clock in the decision:
   - the trash guard FIRST: for a locally soft-deleted row (`deleted_at`
     set, `deleted_at >= DeletedAt`) the trash view keeps the row — the
     current echo semantics unchanged;
   - the standing-conflict dedupe stays before any conflict insert;
   - `base == nil || t.DeletedAt >= base` → the delete-vs-edit CONFLICT
     renders (the row kept for Restore-as-new, the moot patch ops swept) —
     the harness (D) assertion becomes deterministic (any same-ms collision
     still renders);
   - `base > t.DeletedAt` → the tombstone is stale (a restore re-served the
     row after that delete) → the row and its queued patch stand;
   - every OTHER row (no queued patch — plain mirrored rows, soft-deleted
     trash rows, queued-delete rows) keeps the current local-stamp skip
     semantics untouched.
3. **A3 — THE LOCAL PROOFS + THE PUSH (the round's own battery)**:
   - the web worktree at the pin 6741cc05 + bun install (the harness
     battery needs the real localnode — the §68 ritual);
   - `TestM15DifferentialClientWrites` GREEN ×2 through the real localnode
     at the pin (the (D) seam — now deterministic);
   - the standing teeth ×2: gofmt = the 34 legacy files exactly ·
     `go vet` linux + `GOOS=windows` EXIT=0 · `go test -race ./...` EXIT=0
     with 0 `--- SKIP:` lines (decision 108) · the island gate `--check`
     OK (126 files @ 6741cc05/v0.4.1.82, the pin UNMOVED) · the staged-diff
     secrets scan zero hits;
   - push full-port → CI green ×2 at the pushed head (the M37b shape:
     two ALL-GREEN full attempts, any marginal-pair flake honestly told) →
     both workers re-probed {ok, schema 78} at the close.

## OUT OF SCOPE

- Any merge to main / any release: per the owner's session-shape call (push
  + CI ×2 + records) and the M37-recorded law, the bytes land on full-port
  and ride the NEXT release merge — no v0.1.105 tag this round; the
  autorelease stays untouched (firing only when main next advances).
- Any web bytes, any island pin movement, any workflow bytes (the fix is
  desktop Go + test code only; the web repo stays read-only at 12c76377).
- The canvas LWW arm's client-clock base (dao_delta.go:523) — cross-clock
  BY CONTRACT (the web's own LWW semantics, the M17 decision); unchanged.
- The desktop.yml branches-mangling cleanup (the S04 risk note — its own
  future round); the real-WebView2 class (D-183 stands); the whiteboard-
  drain class's armed evidence channel + re-nudge + print (M37's arms stay
  exactly as they are).

## DECISIONS

- **D-186 (the owner, in-session) — the fix arm: the same-clock fix.**
  Options considered: (A) the same-clock base-vs-tombstone verdict —
  deterministic in both directions, closes the CI flake AND the real-user
  clock-skew suppression; (B) a 2ms test sleep — the flake dies, the
  product seam stays; (C) evidence-only — the class has hit twice and the
  mechanism is locally provable; waiting adds risk without new information.
  **A — the owner's pick.**
- **D-187 (the owner, in-session) — the fix's scope: all patch families.**
  The one seam serves every family (tasks, payments, dev tasks, notes,
  vault, sadhana…); no per-family special cases; the regression belt covers
  the trash families + the restore case. Options considered: (A) all patch
  families — one mechanism, no special cases; (B) the clients family only —
  smaller behavioral delta but a special case in the seam. **A — the
  owner's pick.**
- **D-188 (agent, per the recorded laws) — no merge, no release this
  round.** The owner's session-shape answer lists push + CI ×2 + records
  only; the M37-recorded law has the bytes ride the next release merge.
  Explicitly reversible: the next release round merges full-port → main and
  the autorelease cuts the rung (the ladder logic unchanged).

## STEP-BY-STEP PLAN

1. The web worktree at the pin: `git -C ../hibana-source worktree add
   <path> 6741cc05` (detached) + `bun install --frozen-lockfile` (the
   harness battery's localnode source).
2. A1's repro battery: `internal/store/delta_stamp_seam_test.go` (the
   same-ms collision + the stale-tombstone restore + the trash-echo-with-
   patch; literal stamps, no clocks).
3. THE MECHANISM PROOF: run A1's collision arm on the CURRENT tree — it
   must FAIL with "no conflict" (the deterministic local reproduction the
   candidate demanded); the failure output is recorded in the round's
   record.
4. A2's fix: `applyTombstonesTx` (the trash guard + the standing dedupe
   position + the base-vs-tombstone patch decision + the unchanged
   local-stamp skip for the rest), gofmt-clean.
5. The local proofs: A1 GREEN · `go test ./internal/store ./internal/sync`
   GREEN · `TestM15DifferentialClientWrites` GREEN ×2 through the real
   localnode at the pin · the standing teeth ×2 (A3's list).
6. The commits (each leaves the tree green): the build commit (A1+A2 — one
   atomic fix+repro) · the records tail (RECON §71, the PROGRESS M38
   header/row, the worklog M38 entry, the next NEXT-SESSION-PROMPT).
7. The push (the fine-grained PAT through the login-username form only,
   the dry-run proof first, §70's law) → CI ×2 at the pushed head → both
   workers re-probed → the round closed.

## DONE CRITERIA

- [ ] The repro's collision arm FAILED on the pre-fix tree (the mechanism
      proof, recorded verbatim in the round's record).
- [ ] A1's three arms GREEN at the fixed tree (the collision renders the
      conflict; the stale tombstone keeps the row + op; the trash echo
      keeps the row, no conflict).
- [ ] `applyTombstonesTx` decides patch-dirty rows by the tombstone vs the
      base (both server moments); the trash echo + the standing dedupe +
      the non-patch rows' semantics unchanged
      (TestApplyDeltaTombstoneSequencing + TestApplyDeltaDeleteVsEditConflict
      + TestApplyDeltaClientsTombstones all green untouched).
- [ ] `TestM15DifferentialClientWrites` GREEN ×2 through the real localnode
      at the pin 6741cc05 (the (D) seam deterministic).
- [ ] The standing teeth green ×2: gofmt = the 34 legacy files exactly ·
      `go vet` linux + `GOOS=windows` EXIT=0 · `go test -race ./...`
      EXIT=0 with 0 `--- SKIP:` lines · the island gate `--check` OK (126
      files @ 6741cc05/v0.4.1.82) · the staged-diff secrets scan zero hits.
- [ ] Pushed full-port; CI at the pushed head green ×2 (two ALL-GREEN full
      attempts, any marginal-pair flake honestly told per the M37b shape);
      both workers re-probed {ok, schema 78}.
- [ ] NO v0.1.105 tag, no main push, no release (D-188); the records tail:
      RECON §71 + the PROGRESS M38 row + the worklog M38 entry + the next
      prompt.

credentials used, not stored
