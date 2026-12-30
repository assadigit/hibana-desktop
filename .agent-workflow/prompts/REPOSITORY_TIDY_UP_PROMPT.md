# Repository Tidy-Up Prompt

**Trigger: follow this protocol when performing repository maintenance** — cleaning up
branches, squashing history, pruning stale worktrees, consolidating files, or any
cleanup that deletes or rewrites anything.

**Governing principle: destructive operations are the failure mode of tidy-ups.**
A tidy-up is supposed to make the repository *safer*, never riskier. Anything that
removes or rewrites work must pass the safeguards below — no exceptions for
convenience, momentum, or "it's obviously fine."

## 1. Never start a tidy-up on top of unfinalized work

- Check that no agent has an active session: scan the program trackers in
  `coordination/trackers/` for entries not in a final state, and check for very recent
  remote branches (`git for-each-ref --sort=-committerdate refs/remotes`).
- If any session might be active, stop. Tidy-ups run on quiesced repositories.
- Check `git worktree list`, `git stash list` in every worktree, and untracked files
  before touching anything.

## 2. Inventory before deleting — write it down

Produce a written inventory **before** removing anything:

| Item | Path / Branch / SHA | State | Evidence of completion | Decision |
|---|---|---|---|---|
| e.g. branch `agent/a-detail` | `refs/heads/agent/a-detail` | merged | finalization report `reports/...` with SHA | delete (post-safeguard) |
| e.g. branch `feat/wip` | ... | unfinished, parked | tracker entry: parked deliberately | keep |

- For every candidate branch: find its finalization report in `coordination/reports/`,
  its tracker entry, or other evidence of completion. **No evidence = keep.**
- **Never merge unfinished work merely to reduce the number of branches or PRs.**
  Unfinished-but-merged is worse than unfinished-but-visible.
- Generated/synchronized files and directories documented as such are out of scope:
  tidy them through their canonical process, never by hand.

## 3. Safeguards for destructive operations

Apply all of these, in order, for each destructive action:

1. **Backup first.** Before deleting/rewriting anything: create a remote backup ref,
   e.g. `git push origin <sha>:refs/heads/backup/<name>` (branches) or a tag
   (`refs/tags/backup/...`). The backup must exist **on the remote**, not only
   locally — local backups die with sandboxes.
2. **Dry-run.** Preview with non-destructive equivalents:
   `git branch --merged`, `git clean -nd`, `git stash list`, `git rebase --onto
   ... --dry-run`-style planning, `git log --oneline <range>`, etc. Read the output.
3. **Explicitly enumerate** what will be destroyed in the tidy-up report (see §5)
   BEFORE running the destructive command.
4. **One action at a time.** Never chain destructive commands in a loop or a script
   without per-item review.
5. **No force-push, no history rewrite** of shared branches. If history rewriting is
   genuinely required, it needs an explicit human decision recorded in writing —
   not an agent's judgment call.
6. **After each action, verify** the repository is still healthy: `git status`,
   `git fsck` when in doubt, plus the repository's build/test gate when the tidy-up
   touches anything beyond refs.

## 4. Tidy-up scope examples

- **Branches:** delete only merged-and-reported branches, post-safeguard.
- **Stale worktrees:** `git worktree remove` only after its uncommitted state is
  inventoried (§1) and its content is preserved or explicitly discarded in writing.
- **Stashes:** apply or drop individually, each with its safeguard decision recorded.
- **Files at repo root:** move into documented locations only per repository
  conventions; never delete undocumented files — ask first.
- **Never** run `git gc --aggressive --prune=now`, `git reflog expire --all`, or
  similar scorched-earth commands as part of a routine tidy-up.

## 5. Record the tidy-up

Write `coordination/reports/{{date}}-tidy-up.md`:

- The pre-inventory table from §2.
- Each destructive action taken: item, backup ref created, command, result.
- Verification results after completion.
- Anything deliberately kept that "looked stale," and why.

## 6. After the tidy-up

- Push the removals/backup refs (they must be remotely verified like any work).
- Update tracker entries affected by deletions — only the structural fields, never
  other agents' session notes.
- If the tidy-up uncovered unfinalized or ambiguous work, the correct outcome is to
  **stop and report it**, not to resolve ambiguity with a deletion.
