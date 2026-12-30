# Session Finalization Protocol

**Trigger: before ending ANY session — every time, no exceptions.** Ending a session
includes: declaring the task done, handing off to a human, closing the browser tab,
running out of context, or "just pausing for now."

**Why this is mandatory:** sandboxes are disposable, local changes vanish, and a clean
`git status` proves nothing. The only durable record of your work is a commit that
exists **on the remote** and is written into a **report with its full SHA**.

## Step 0 — The repository's own close-out procedure comes too

This protocol **wraps** the repository's own session-end requirements — it never
replaces them. If the repository's agent instructions define an ending procedure
(e.g. updating its HANDOFF/CHANGELOG/DECISIONS documents, a TLDR report, or a
next-session prompt in a mandated format), complete that procedure *and* the steps
below. Where both list steps, do both; the repo's mandated prompt formats (such as a
required opening sentence for next-session prompts) stay in force.

## Step 1 — Stop new work

Freeze the workspace. Finalization is not the time to fix "one more thing" except
defects that block commit/push.

## Step 2 — Inspect EVERYTHING (a clean status is not proof of preservation)

Run through this full inventory. Each line is a place work hides and dies:

- [ ] **Tracked changes** — `git status` + `git diff`: any modified tracked files?
- [ ] **Staged vs. unstaged** — `git diff --cached` and `git diff` separately: staged
      work and unstaged work are different things; catch both.
- [ ] **Untracked files** — `git status --porcelain | grep '^??'`: new files not yet
      added. Decide per file: commit, or deliberately discard (and say so in the
      report).
- [ ] **Relevant ignored files** — `git status --ignored`, `git ls-files --others
      --ignored --exclude-standard`, and review `.gitignore`: work products, logs,
      generated deliverables, `.env`-adjacent files. If an ignored file contains work
      that matters, extract that work into the repo (committed) or into a documented
      deliverable location. Never commit secrets; if you found secrets, report them.
- [ ] **Local commits** — `git log @{u}..` (or `git log origin/<branch>..<branch>`):
      commits you made but never pushed. Push them.
- [ ] **Stashes** — `git stash list`: every stash is unpreserved work or a trap for the
      next agent. Apply and commit it, or document it explicitly in the report.
- [ ] **Worktrees** — `git worktree list`: any worktree with its own uncommitted state?
      Check its `git status` too, then commit or document.
- [ ] **Subagent outputs** — anything produced by subagents, background sessions, or
      delegated tasks: their outputs live in *their* sandboxes and disappear with them.
      Copy anything valuable into this repository before ending.
- [ ] **Deliverables outside the repository** — files you created outside the repo
      (`/tmp`, cloud drives, exports, uploads, generated documents). Inventory them in
      the report: what, where, whether durable. If the work matters, move it into the
      repository (or the repo's documented artifact location) and commit it.

**Rule:** a clean Git status does not prove that all work has been preserved — it may
all be sitting in a stash, a worktree, an ignored folder, another branch, or outside
the repository entirely. That is why this checklist exists.

## Step 3 — Commit

- Stage exactly what belongs to your assignment; nothing else.
- Follow this repository's commit message conventions (see the repo's main agent
  instructions).
- Split unrelated changes into separate commits rather than mixing them.

## Step 4 — Push

- Push your dedicated branch to the remote: `git push origin <your-branch>`.
- If your branch already exists remotely and was rebased locally, **do not force-push
  without the safeguards in `REPOSITORY_TIDY_UP_PROMPT.md`.**

## Step 5 — Remotely verify (pushed ≠ verified)

- Fetch and confirm the remote actually contains your commit:
  `git fetch origin && git rev-parse HEAD` then
  `git branch -r --contains <full-sha>` (or query the remote API / web UI).
- Verify every local commit from Step 2, not just the tip.
- Record the **full commit SHA** (40 characters, not the short form) and the
  verification result. "Push succeeded" is not verification — a rejected hook, a
  partial push, or a stale remote view can all lie to you.

## Step 6 — Write the finalization report

Write `coordination/reports/{{date}}-{{agent-or-assignment}}-finalization.md` using the
structure of `templates/AGENT_HANDOFF_REPORT.md` (finalization is the special case
where nothing remains). It must include:

- What the assignment was and what was done.
- **Every full commit SHA** and its branch.
- **Remote verification status** for each SHA (how verified, when).
- Anything intentionally NOT preserved (discarded files, documented stashes, external
  deliverables) and why.
- Session completion status, stated as the four independent statuses:

| Status | Meaning | Your claim must say |
|---|---|---|
| **Session complete** | The assignment's work is done | ✔/✘ + evidence |
| **Preservation complete** | Committed, pushed, remotely verified, reported | ✔/✘ + SHAs + verification method |
| **Integration complete** | Merged into target branch per repo conventions | ✔/✘/N-A + PR/merge reference |
| **Program complete** | Whole multi-session program verified against its spec and tracker | ✔/✘/N-A — do not claim this from inside one session without checking the original specification and overall tracker |

These four are **separate statuses**. Completing one never implies the others.

## Step 7 — Update the tracker (if one exists)

- Update **only your own entry** in the program's tracker: final status, full SHAs,
  report path.
- If your assignment was part of a multi-session program: before declaring the
  *program* complete, someone must inspect the **original full specification** and the
  **overall tracker** and verify every requirement. A single session finishing its own
  assignment does not complete the program.

## Step 8 — Continuation, only when genuinely unfinished work remains

- If concrete unfinished work remains (and the assigning human wants a follow-up
  session), produce a handoff per `templates/AGENT_HANDOFF_REPORT.md` and a
  continuation prompt per `SESSION_CONTINUATION_PROMPT.md`.
- **Never invent a continuation prompt when all requirements are genuinely complete.**
  Fabricated continuations re-open finished work, create drift, and waste sessions.
  If you believe work is done but are not sure, say exactly that in your report — do
  not paper over uncertainty with a continuation prompt.

## Quick checklist (compressed)

```text
1. Freeze work            5. Verify remotely (fetch, check SHA)
2. Inspect: tracked,      6. Report: full SHAs + verification status
   staged/unstaged,          → coordination/reports/
   untracked, ignored,    7. Update ONLY your tracker entry
   local commits, stashes,8. Continuation prompt ONLY if real
   worktrees, subagent       unfinished work remains
   outputs, external
   deliverables
3. Commit (repo conventions)  The four statuses are separate:
4. Push your branch            session / preservation / integration / program
```
