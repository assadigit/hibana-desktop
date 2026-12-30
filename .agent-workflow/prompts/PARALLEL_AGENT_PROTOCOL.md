# Parallel Agent Protocol

**Status: ALWAYS ACTIVE.** This protocol applies to every AI coding agent working in
this repository, for the entire duration of every session, from first action to
finalization. It runs *in addition to* (never instead of) this repository's own project
instructions and conventions.

## 1. Core principle

One agent, one assignment, one workspace, one branch:

| Dimension | Rule |
|---|---|
| Assignment | Each session works on **exactly one clearly defined assignment**. If a second task appears, it belongs to a new session (see `SESSION_TASK_PROMPT.md`) or a renegotiated assignment — never silent scope creep. |
| Workspace | Each session has **one isolated writable workspace** (its own clone/worktree). Sharing a working directory with another agent corrupts both sessions' states. |
| Branch | Each session works on **one dedicated branch** created from the base branch. Never commit work for two assignments onto one branch. |

## 2. Isolation facts

- **Separate browser sessions do not automatically mean separate workspaces.** Two
  browser windows of the same agent tool typically share one sandbox, one filesystem,
  and one Git state. If you did not explicitly create an isolated workspace, assume you
  do not have one.
- Before starting, verify what workspace you are actually in: check the working
  directory, the repository, the current branch, and whether any other session is
  mid-task there. If in doubt, create a fresh clone or `git worktree` and work there.
- Never write into another session's workspace, and never rebase, reset, or check out
  inside a workspace another agent is using.

## 3. Persistence facts

- **Agents must never assume their sandbox or local changes will persist.** Sandboxes
  can be recycled, terminated, or lose state at any time, without warning.
- Anything not **committed, pushed, and remotely verified** is already lost, whatever
  your local `git status` currently shows.
- Preserve incrementally: commit meaningful checkpoints during the session instead of
  deferring all preservation to the end.

## 4. Coordination

- Determine whether your assignment belongs to a development program with a tracker in
  [`coordination/trackers/`](../../coordination/trackers/). If it does:
  1. **Register your assignment** in that tracker before starting work: agent name,
     assignment, workspace location, branch name, status (`starting`).
  2. **Update only your own entry.** Never edit, reword, or overwrite another agent's
     entries or progress.
  3. Record your **branch name and full commit SHAs** as you reach milestones — the
     SHA is the only durable proof of your work.
  4. Mark dependencies: if your work depends on another agent's unmerged branch, say
     so in your entry.
- If your assignment has no tracker and no program, that is fine — parallel-agent rules
  still apply to your branch and workspace.
- Do not create a tracker for a new program unless one is genuinely warranted (a
  multi-session program with multiple agents). Never create misleading empty trackers.

## 5. Branch discipline

- Name branches per this repository's documented conventions (see the repository's
  main agent instructions).
- Create your branch from the current base branch (`main` unless the repository says
  otherwise) and keep it dedicated to your assignment.
- Do not push directly to the base branch unless the repository explicitly documents
  that as its workflow.
- Never delete, force-push, or rewrite another agent's branch.

## 6. Respect for repository-specific rules

- This repository's own instructions (startup sequence, architecture constraints,
  build/test/release process, contribution conventions, ownership and source-of-truth
  boundaries) take priority over this protocol wherever they overlap.
- If this repository documents files as **generated or synchronized**, never modify
  them directly; follow the documented canonical process instead.
- When your work crosses repositories (shared components, source-of-truth repos), follow
  the documented ownership and synchronization rules. When they are unclear, stop and
  ask — do not guess across repository boundaries.

## 7. During the session

- Follow the repository's mandatory startup documentation before writing any code.
- Keep your diff limited to your assignment. Do not "improve" unrelated files.
- If you discover another agent's uncommitted work in a shared location, do not touch
  it — coordinate via the tracker instead.
- Run the repository's tests/builds before finalization when your assignment touches
  code.

## 8. Before ending

`SESSION_FINALIZATION_PROTOCOL.md` is mandatory — no session ends without it. The other
prompts in this kit trigger on demand:

| Prompt | Trigger |
|---|---|
| `SESSION_TASK_PROMPT.md` | Assigning a new task to a new agent/session |
| `SESSION_FINALIZATION_PROTOCOL.md` | Before ending **any** session (always) |
| `SESSION_CONTINUATION_PROMPT.md` | Only when concrete unfinished work remains |
| `INTEGRATION_PROMPT.md` | Combining completed work from several agents |
| `REPOSITORY_TIDY_UP_PROMPT.md` | Repository maintenance and cleanup |
| `PROMPT_LIBRARY_MAINTENANCE.md` | Reviewing/improving this kit itself |
