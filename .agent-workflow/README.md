# Multi-Agent Git Workflow Kit

**Version:** 1.0 (2026-12-30)

This kit defines how AI coding agents work **in parallel**, **preserve their work**, and
**finalize, continue, and integrate sessions** in this repository. It exists so that
correct behavior is the default: any new agent that enters this repository, reads the
normal startup instructions, and discovers this kit will follow the same procedures
from assignment through finalization — without anyone re-explaining the rules.

## How you got here

This repository's main agent-instruction entry point (see
*[Integration](#integration-in-this-repository)* below) directs every coding agent to
read this file during startup. If you are an AI coding agent working in this repository
and you are reading this for the first time: **this kit is mandatory.** Follow
`prompts/PARALLEL_AGENT_PROTOCOL.md` throughout your work, and follow
`prompts/SESSION_FINALIZATION_PROTOCOL.md` before you end any session.

## File map

```text
.agent-workflow/
├── README.md                          ← You are here. Kit overview + the 12 critical rules.
├── QUICK_REFERENCE_FLASHCARD.md       ← Compressed rules for rapid (re)orientation.
├── prompts/
│   ├── PARALLEL_AGENT_PROTOCOL.md     ← ALWAYS ACTIVE. Isolation, branches, coordination.
│   ├── SESSION_TASK_PROMPT.md         ← Use when assigning a new task to a new agent/session.
│   ├── SESSION_FINALIZATION_PROTOCOL.md ← Follow BEFORE ending any session. Non-negotiable.
│   ├── SESSION_CONTINUATION_PROMPT.md ← Use ONLY when concrete unfinished work remains.
│   ├── INTEGRATION_PROMPT.md          ← Follow when combining completed work.
│   ├── REPOSITORY_TIDY_UP_PROMPT.md   ← Follow for repository maintenance/cleanup.
│   └── PROMPT_LIBRARY_MAINTENANCE.md  ← Use when reviewing or improving this kit itself.
└── templates/
    ├── SESSION_TRACKER.md             ← Per-program coordination tracker template.
    └── AGENT_HANDOFF_REPORT.md        ← Structured handoff between agents/sessions.
```

Live coordination artifacts live outside this kit, in [`coordination/`](../coordination/README.md):
`coordination/trackers/` (one tracker per development program) and
`coordination/reports/` (finalization and handoff reports).

## The 12 critical preservation rules

These rules override convenience, momentum, and assumptions. When in doubt, preserve.

1. **One agent, one assignment, one workspace, one branch.** A session has one clearly
   defined assignment, one isolated writable workspace, and one dedicated branch.
2. **Separate browser sessions ≠ separate workspaces.** Two browser sessions of the same
   agent tool usually share one workspace. Never assume isolation you did not create.
3. **Never assume your sandbox or local changes persist.** Sandboxes are disposable.
   Anything not committed, pushed, and remotely verified is already lost.
4. **Before closing a session, inspect everything:** tracked changes, staged and
   unstaged changes, untracked files, relevant ignored files, local commits, stashes,
   worktrees, subagent outputs, and deliverables outside the repository.
5. **Important work must be committed, pushed, and remotely verified** — pushed is not
   enough; verify the remote actually contains the commit.
6. **Every finalization report must include the full commit SHA and the remote
   verification status.**
7. **A clean `git status` does not prove that all work has been preserved.** Work can
   sit in stashes, worktrees, other branches, ignored files, or outside the repo.
8. **Four separate statuses:** session completion ≠ preservation completion ≠
   integration completion ≠ overall program completion. Each must be established
   independently.
9. **Before declaring a multi-session program complete**, inspect the original full
   specification and the overall tracker. Done means *every requirement* is done.
10. **Never invent continuation prompts when all requirements are genuinely complete.**
    A fabricated "continuation" re-opens finished work and causes drift.
11. **Never perform destructive Git cleanup operations** (force-push, history rewrite,
    branch deletion, aggressive resets) without the safeguards in
    `prompts/REPOSITORY_TIDY_UP_PROMPT.md`.
12. **Never merge unfinished work merely to reduce the number of branches or PRs.**

## Reading order for a new agent

1. This `README.md`.
2. `QUICK_REFERENCE_FLASHCARD.md`.
3. `prompts/PARALLEL_AGENT_PROTOCOL.md` — active for the whole session.
4. `prompts/SESSION_FINALIZATION_PROTOCOL.md` — required before the session ends.
5. The other prompts on demand, per their triggers above.

## Integration in this repository

<!-- KIT-INTEGRATION-START -->
**Entry point:** `AGENTS.md` (repo root). Mandatory startup per the port's own protocol:
`HIBANA-DESKTOP-START-PROMPT.md` (the owner pastes it to start every session) →
`HIBANA-DESKTOP-SPEC.md` (§16A) → `docs/desktop/PROGRESS.md` (the ledger; first row not
Done is the session package) → `docs/desktop/NEXT-SESSION-PROMPT.md` + root
`NEXT-SESSION-PROMPT.md` → `worklog.md`.
**Startup rule:** this repository's own mandatory startup sequence comes FIRST, exactly as
its entry-point file defines it — the kit is read after it, never instead of it.
**Platform note:** this repository deliberately keeps a single agent-instruction entry
point (AGENTS.md; see above). Platforms that auto-load a
different file (e.g. `CLAUDE.md`) must be pointed manually at the entry point at
session start — the repository's rules forbid creating duplicate rule files.
<!-- KIT-INTEGRATION-END -->

**Priority rule:** this repository's own project instructions (architecture constraints,
development conventions, contribution rules, ownership boundaries) take priority over
this kit wherever both speak to the same subject. This kit governs *coordination and
preservation*; the repository governs *what to build and how*.

## Maintenance

Improvements to this kit follow `prompts/PROMPT_LIBRARY_MAINTENANCE.md`. Keep this kit
consistent with its siblings in the other repositories of this account unless a
repository-specific need genuinely requires a difference (documented in the
*Integration* section above).
