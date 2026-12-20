> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Spec M37 — THE WHITEBOARD-DRAIN OUTBOX-READ DIG (the recorded candidate 1 + the tier2 evidence-name rider)

The owner's call at the M36 close (their own pick from the recorded
candidates): **the whiteboard-drain outbox-read race's next dig, with the
tier2 evidence artifact's name riding, built in this session** (the M36
precedent — the ritual + the build + the records in one session). The audit
(docs/audits/2026-12-20-outbox-read-dig-audit.md) carries the facts; this
spec carries the plan.

## The failure's own shape (the audit §0, one paragraph)

probe-whiteboard.mjs's step 7 — after the reconnect, ONE manual `SyncNow`
then a 30 s `OutboxStatus` poll for `waiting === 0` — sometimes never sees 0
while the round itself answered `code=ok uploaded=3`, the CONVERGENCE
check PASSES (the server's board equals the local truth), and (since
M36/S4) the failure detail prints the last snapshot `waiting:1 @
polls=148`. The audit's leading theory (§4's count arithmetic): the story
enqueues exactly three rows, the round shipped exactly those three, so a
`waiting:1` poll-seconds later is a row **born after the round** — and the
m17b harness runs **no sync loop** (§2: the write hook only emits the
event), so nothing ever drains it while the product would ship it ~2 s
later via the loop's WakeWrite debounce. The remaining recorded suspect is
the outbox READ's own consistency (§1) — closable only by printing the
actual rows.

## SCOPE — three arms

1. **A1 — THE EVIDENCE ARM (RECON §68's recorded plan)**: the outbox's
   actual row list, visible through the probe channel. A new case in the
   m17b harness's bridge dispatcher (`/__probe/go/OutboxRows`) reading the
   store's own `ListOutbox` over the same three states `OutboxStatus`
   counts, projected to `{seq, entity, entity_id, state, attempts,
   created_at, last_error}` — **payload deliberately excluded** (no
   request-body bytes into evidence logs). TEST CODE ONLY: the dispatcher
   is `m17b_test.go` — zero product bytes, zero dist bytes, the sheet's own
   `OutboxStatus` surface untouched.
   - probe-whiteboard.mjs **step 6** gains the route's own health arm
     (every run proves the evidence channel: the standing rows are
     visible, all `canvas_element.sync`, all `pending`, `created_at`
     present).
   - probe-whiteboard.mjs **step 7** prints the standing rows at the
     half-window nudge (the diag) AND in the failure detail — the next hit
     names its mechanism verbatim: `created_at` discriminates
     born-after-the-round from a row the round shipped but the queue still
     holds.
2. **A2 — THE BOUNDED RE-NUDGE (the de-margin arm, D-184)**: ONE extra
   `SyncNow` at the half-window (~15 s into the 30 s poll), fired only
   while `waiting > 0`. It models the product's own reconnect wake
   (WakeOnline — a full round), which the harness cannot run for itself
   (no loop). **A WEDGED queue still reds**: the extra round makes no
   progress on a held row, so the poll still fails — the check's teeth
   stay. A legitimate late row drains and the check greens WITH its own
   diag (the pre-nudge snapshot + the standing rows printed — a
   manifested class stays visible in the log even when the nudge saves
   the check).
3. **A3 — THE TIER2 RIDER (the recorded one-line CI amend)**:
   desktop.yml's M7 tier probe evidence upload keeps the plain name
   `probe-tier2` while all 23 other evidence uploads carry
   `-a${{ github.run_attempt }}` (the S4 per-attempt evidence law: a
   failed attempt's evidence must survive the re-run — the M7 attempt-2
   evidence zip had to be pulled locally before the re-run to survive
   it). The tier2 upload has NO consumer (the workflow's only
   download-artifact consumer is the release job's NAME-STABLE
   `hibana-windows` — the S4-ter law), so the suffix is lawful:
   `name: probe-tier2-a${{ github.run_attempt }}`.

## OUT OF SCOPE

- Wiring the real sync loop into the m17b harness (the rejected D-184
  option: it changes the harness's shape for every check — its rounds
  would fire during the offline phases).
- Arming the OutboxRows route in other harnesses (canvas/tier2/etc.) —
  their own classes have never recorded the whiteboard-drain shape (the
  rejected D-185 option).
- Any product Go bytes, any dist bytes, any island pin movement (the pin
  stays 6741cc05/0.4.1.82; the island gate --check must stay OK at 126
  files).
- The desktop.yml `branches:`-mangling cleanup (the S04 risk note — its
  own future round) and the real-WebView2 class (needs a Windows host;
  D-183 stands).
- Any release: this round ships ZERO product bytes — no v0.1.105 tag, no
  release lane; the bytes land on full-port and ride the next release
  merge.

## DECISIONS

- **D-184 (owner-proxy) — the de-margin shape: the bounded re-nudge.** The
  owner's clarification answer was lost to the session's context
  compression; the continuation directive says proceed without re-asking,
  so the recommended option is adopted and is explicitly reversible (a
  probe-script change confined to step 7 — flipping to evidence-only or
  loop-wiring later touches the same file). Options considered: (A) the
  bounded re-nudge — models the product's reconnect wake, a wedged queue
  still reds; (B) wiring the real loop — faithful but changes every
  harness check's timing semantics; (C) evidence only — leaves the
  recorded class free to keep flaking CI. A wins on smallest-change +
  teeth-kept.
- **D-185 (owner-proxy) — the print scope: whiteboard only.** The m17b
  dispatcher + probe-whiteboard.mjs; other harnesses adopt the route when
  their own classes record the shape. Options considered: (A) whiteboard
  only — the recorded class's home; (B) +canvas +tier2 — wider arming,
  bigger diff; (C) all ~15 harness files — out of the round's scope. A
  wins on scope discipline.

## The decision tree the evidence rides (the audit §6, verbatim)

- Row born AFTER the round (`created_at` post-round) → the harness
  no-loop gap confirmed → the re-nudge is the honest fix; the class
  closes as a harness artifact, not a product bug.
- Row list EMPTY while `waiting:1` → the read itself is broken → the
  print IS the repro; the next round fixes the read.
- Row born BEFORE the round + `attempts > 0` → a real drain-class find →
  `last_error` names it; the re-nudge does not mask it (the round already
  answered code=ok with the row standing — the print catches the lie).

## STEP-BY-STEP PLAN

1. `internal/loopback/m17b_test.go`: the `OutboxRows` dispatcher case (the
   store read, 5 s budget, the projection without payload; gofmt-clean).
2. `scripts/probe-whiteboard.mjs` step 6: the rows-visible health arm.
3. `scripts/probe-whiteboard.mjs` step 7: the half-window re-nudge + the
   nudge diag + the failure rows print (node --check clean).
4. `.github/workflows/desktop.yml`: the tier2 suffix (A3; the D-165 yaml
   parse check: parsed, 6 jobs).
5. The local runs: `TestM17bWhiteboardProbe` GREEN ×2 (the honest local
   repro attempt — the class is marginal and may not manifest locally;
   the arm stands for the next CI hit either way).
6. The standing teeth ×2 + the records tail (RECON §69, the PROGRESS M37
   header/row, the worklog M37 entry, the next NEXT-SESSION-PROMPT).

## DONE CRITERIA

- [ ] The OutboxRows route answers through the real harness chain (pinned
      by step 6's new arm — GREEN ×2 locally).
- [ ] Step 7 carries the bounded re-nudge + the nudge diag + the failure
      rows print; `node --check` clean on the touched .mjs.
- [ ] `probe-tier2-a${{ github.run_attempt }}` in desktop.yml; the D-165
      yaml parse check passes (6 jobs).
- [ ] The standing teeth green ×2: gofmt = the 34 legacy files exactly ·
      `go vet` linux + `GOOS=windows` EXIT=0 · `go test -race ./...`
      EXIT=0 with 0 `--- SKIP:` lines (decision 108) · the island gate
      `--check` OK (126 files @ 6741cc05/0.4.1.82) · the staged-diff
      secrets scan zero hits.
- [ ] The commits pushed (or **ready-to-push with the credential gap
      recorded honestly** — this session's continuation carries no
      credentials, so push + CI ×2 + the workers re-probe may ride the
      next prompt; the records must say exactly which arms are done and
      which await).
- [ ] The records tail: RECON §69 + the PROGRESS M37 row + the worklog
      M37 entry + the next prompt.

credentials used, not stored
