# Integration Prompt

**Trigger: follow this protocol whenever combining completed work** — merging several
agents' branches, folding parallel sessions into one line of development, or
assembling a multi-session program into a release.

## 1. Preconditions — verify before touching anything

- Every contributing session has a finalization report in `coordination/reports/`.
- Every report shows **full commit SHAs** with **remote verification status**. No SHA,
  no merge.
- Each contributor's session is complete AND preservation complete (the four statuses
  are separate; integration operates only on preserved work).
- **Never merge unfinished work merely to reduce the number of branches or PRs.** An
  open branch that is honestly unfinished is correct; a merged branch that quietly
  carries unfinished work is damage.

## 2. Read the program's source of truth first

- Re-read the **original full specification** and the **overall tracker**
  (`coordination/trackers/{{program-tracker.md}}`) so you know what "integrated"
  means for this program — which branches belong, which are alternatives, which are
  dependent, and which are deliberately parked.
- If the repository is part of a multi-repo project (shared components, a
  source-of-truth repository), re-read its ownership/synchronization rules before
  merging anything that crosses repository boundaries.

## 3. Plan the integration

Write it down before executing:

- **Integration order** — dependencies first. If branch B depends on branch A, say so
  explicitly and integrate A first.
- **Conflicts expected** — call out which files will collide and how you will resolve
  each (which side wins, and why, tied back to the specification).
- **Integration vehicle** — per this repository's documented conventions: PR into the
  base branch, merge queue, manual merge, etc. When the repo's convention is a PR,
  open a PR rather than pushing to the base branch directly.
- **Verification gate** — the repository's build/test/lint commands that must pass
  after each merge step.

## 4. Execute carefully

- Integrate one branch at a time. After each step: run the verification gate.
- Resolve conflicts against the specification, not against whoever committed last.
- Preserve every contributor's attribution and their commit SHAs; do not squash
  sessions into anonymous blobs unless the repo's conventions explicitly say so.
- If a merge reveals that a contributor's "complete" work is actually incomplete or
  broken: **stop.** Do not merge it and do not "quickly finish it yourself" inside the
  integration session — record the finding in the tracker, mark the branch's entry as
  not-ready, and either re-open that assignment as a new session or drop the branch
  explicitly.

## 5. Verify the integrated result

- Run the full verification gate (builds, tests, e2e as documented).
- Confirm the final state on the remote: base branch (or PR) contains every expected
  commit SHA from the contributors' reports.
- Integration complete ≠ program complete. Re-check the original specification and
  the overall tracker before anyone claims the program is done.

## 6. Record the integration

- Write `coordination/reports/{{date}}-integration-{{program}}.md` containing:
  - What was integrated (branch list with SHAs) and in what order.
  - Conflicts encountered and how each was resolved.
  - Verification results (commands + outcomes).
  - Final integrated state: PR URL or merged branch + resulting commit SHA, remotely
    verified.
  - The program status after integration (usually: preservation ✔, integration ✔,
    program ✘ or ✔ with evidence from the spec checklist).
- Update the program tracker's status fields (only the integration-related fields —
  never overwrite other agents' per-session entries).
