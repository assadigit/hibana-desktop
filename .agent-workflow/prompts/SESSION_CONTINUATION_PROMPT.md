# Session Continuation Prompt

**Trigger: ONLY when concrete unfinished work remains** — verified by the departing
agent's finalization report or handoff report, and intended by the assigning human.

**Do not use this prompt when all requirements are genuinely complete.** Inventing a
continuation for finished work re-opens it, causes drift, and burns sessions. If you
are unsure whether work remains, the correct output is an explicit uncertainty note in
the finalization report — not a continuation.

## When a continuation is justified

At least one of these must be true and stated concretely:

- A requirement from the original specification is not yet implemented or not verified.
- Work is committed locally but not pushed/verified remotely (preservation incomplete).
- Integration of finished branches is pending.
- A known defect, blocker, or failed test remains from the previous session.

If none are true — the program is complete; write that instead.

## Template

Copy, fill every placeholder, and send as the first prompt of the new session.

```markdown
# Continuation: {{program name}}

## Context for the incoming agent
- You are continuing concrete unfinished work. Read first:
  1. The original specification: {{path to the authoritative spec, e.g.
     docs/SPEC.md or the program's task pack}} — the full text, not a summary.
  2. The program tracker: `coordination/trackers/{{program-tracker.md}}`
  3. The previous agent's report: `coordination/reports/{{report file}}`
  4. This repository's startup instructions: {{startup sequence}}
- Then follow `.agent-workflow/prompts/PARALLEL_AGENT_PROTOCOL.md` as usual.

## Unfinished work (concrete, not vague)
- {{Item 1 — what exists, where, what remains, acceptance criterion}}
- {{Item 2 — ...}}

## State of record
- Branch from previous session: {{branch name}}
- Last verified commit: {{full 40-char SHA}} — verified on remote: yes/no, how
- Stashes/worktrees/external deliverables left behind: {{inventory or "none"}}

## Your assignment
- One session = one assignment. Yours is: {{the single next coherent chunk}}
- Workspace: {{isolated workspace for this session}}
- Branch: continue on `{{branch name}}` {{or: new branch `{{name}}` based on
  {{base}}}}
- Register/continue your entry in `coordination/trackers/{{program-tracker.md}}`.

## Definition of done
- {{Checklist from the original spec, so "done" is verifiable, not felt.}}

## Before you finish
- Follow `.agent-workflow/prompts/SESSION_FINALIZATION_PROTOCOL.md` in full:
  inspect everything, commit, push, remotely verify, report full SHAs.
- Before declaring the PROGRAM complete, verify every requirement of the original
  specification against the overall tracker — and do not invent yet another
  continuation if everything is genuinely done.
```

## Continuation hygiene

- One continuation prompt hands over **one program's** remaining work — resist
  bundling unrelated programs together.
- The incoming agent must first verify the recorded state (branch exists, SHA present
  on remote) before building on it; if the record is wrong, fix the tracker first.
- Every continuation ends the same way: full finalization protocol. A continuation
  session is still a session.
- The continuation prompt is still a session prompt: it must comply with the
  repository's mandated prompt formats (e.g. its required opening sentence and
  handoff-file conventions). Complement, never override.
