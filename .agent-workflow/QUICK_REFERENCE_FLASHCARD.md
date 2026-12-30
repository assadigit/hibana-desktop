# Quick Reference Flashcard — Multi-Agent Git Workflow

**Use this card to orient fast.** Full detail lives in the kit files it references.
First time in this repository? Read `.agent-workflow/README.md` first.

---

### Card 1 — Identity & isolation

- **One agent = one assignment = one isolated writable workspace = one dedicated branch.**
- Separate browser sessions **do not** mean separate workspaces. Verify your workspace
  before trusting isolation.
- Register your assignment in the program's tracker in `coordination/trackers/` before
  starting. **Update only your own entries.**

### Card 2 — Persistence

- Sandboxes and local changes are **disposable**. Never assume they persist.
- Un-preserved work is already lost. Preserve early, not at the end.
- "Preserved" = **committed + pushed + remotely verified** (fetch the remote and
  confirm the SHA is there).

### Card 3 — Session finalization checklist (before you end ANY session)

- [ ] `git status` reviewed — staged, unstaged, untracked
- [ ] Relevant **ignored** files checked (build outputs, logs, deliverables)
- [ ] **Local commits** on your branch: all pushed?
- [ ] **Stashes** listed (`git stash list`) — resolved or documented?
- [ ] **Worktrees** listed (`git worktree list`) — resolved or documented?
- [ ] **Subagent outputs** collected (they vanish when the session ends)
- [ ] **Deliverables outside the repo** (cloud drives, artifacts, exports) inventoried
- [ ] Important work committed, pushed, **and remotely verified**
- [ ] Finalization report written with **full commit SHAs + remote verification status**

### Card 4 — The four statuses (do not conflate them)

1. **Session complete** — your assignment's work is done.
2. **Preservation complete** — work committed, pushed, remotely verified, reported.
3. **Integration complete** — work merged into the target branch per repo conventions.
4. **Program complete** — *every* requirement of the original specification verified
   against the overall tracker.

A clean `git status` proves **none** of these by itself.

### Card 5 — Ending a program

- Before declaring a program complete: re-read the **original full specification** and
  the **overall tracker**. Check every requirement, not a summary.
- **Never invent a continuation prompt when all requirements are genuinely complete.**
- When concrete unfinished work remains, use
  `prompts/SESSION_CONTINUATION_PROMPT.md` — and only then.

### Card 6 — Hard prohibitions

- ❌ Destructive Git cleanup (force-push, history rewrite, branch deletion, resets)
  without the safeguards in `prompts/REPOSITORY_TIDY_UP_PROMPT.md`.
- ❌ Merging unfinished work just to reduce the number of branches or PRs.
- ❌ Overwriting another agent's tracker entries.
- ❌ Modifying generated/synchronized files directly when this repository documents a
  canonical process for them (see repository instructions).

### Card 7 — Who to ask, where to look

- Startup docs & conventions → the repository's main agent instructions (see
  `.agent-workflow/README.md` → *Integration in this repository*).
- Parallel work rules → `prompts/PARALLEL_AGENT_PROTOCOL.md`.
- Assigning a task → `prompts/SESSION_TASK_PROMPT.md`.
- Ending a session → `prompts/SESSION_FINALIZATION_PROTOCOL.md`.
- Combining work → `prompts/INTEGRATION_PROMPT.md`.
- Repo maintenance → `prompts/REPOSITORY_TIDY_UP_PROMPT.md`.
- Improving this kit → `prompts/PROMPT_LIBRARY_MAINTENANCE.md`.
- Trackers & reports → [`coordination/`](../coordination/README.md).
