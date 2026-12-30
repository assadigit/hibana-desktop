# Session Task Prompt

**Trigger: use this template when assigning a new task to a new AI agent/session.**
The point of the template is to give every new session exactly one defined assignment,
one isolated workspace, one dedicated branch, and full context — so that parallel work
does not collide and nothing is lost between sessions.

## How to use

1. Copy the template below into the new session's opening prompt.
2. Fill every `{{placeholder}}`. Replace or delete any section the assignment makes
   irrelevant — but never delete the *Preservation rules* or *Coordination* sections.
3. Send it as the session's first prompt. The new agent must follow
   `.agent-workflow/` protocols for its whole session.

## Template

```markdown
# Assignment: {{short, unambiguous title}}

## Your identity
- You are Agent {{NAME}}. Your one assignment is the work described below — nothing else.
- Read this repository's startup instructions first: {{repository startup sequence,
  e.g. AGENTS.md → Changelogs.md §1 → README.md, or as documented in the repo}}.
- Then read `.agent-workflow/README.md` and follow
  `.agent-workflow/prompts/PARALLEL_AGENT_PROTOCOL.md` throughout this session.

## Assignment (one session = one assignment)
{{What to build/fix/investigate. Scope boundaries: what is explicitly IN and OUT.
  Acceptance criteria as a checklist. Reference the authoritative spec documents by
  path, and quote the section the criteria come from.}}

## Workspace (isolated, writable, yours alone)
- Work in: {{path/clone/worktree reserved for this session}}
- Do not modify other agents' workspaces. Separate browser sessions do NOT give you a
  separate workspace — verify isolation before trusting it.

## Branch (yours, dedicated)
- Create and work on branch: {{branch name per repo convention, e.g. agent/{{name}} }}
- Base it on: {{base branch, usually main}}
- Do not push to the base branch directly.

## Coordination
{{If a program tracker exists:}}
- Register your assignment in `coordination/trackers/{{program-tracker.md}}`
  (agent name, assignment, workspace, branch, status). Update only your own entry.
- Record your full commit SHAs there as you reach milestones.
{{If no tracker exists, keep this line:}}
- No program tracker exists for this assignment; still follow all branch/workspace
  isolation rules.

## Constraints
- Follow the repository's documented conventions: {{build/test/lint commands,
  commit conventions, PR conventions, protected paths}}.
- Do not modify generated or synchronized files directly; follow the documented
  canonical process for them.
- Keep your diff limited to this assignment.

## Before you finish
- Follow `.agent-workflow/prompts/SESSION_FINALIZATION_PROTOCOL.md` completely:
  inspect everything, commit, push, remotely verify your commit SHA, and write your
  finalization report in `coordination/reports/` with the full SHA and verification
  status.
- If work genuinely remains unfinished, produce a handoff report using
  `.agent-workflow/templates/AGENT_HANDOFF_REPORT.md` and, only if the assigning
  human agrees a continuation is warranted, a continuation prompt per
  `.agent-workflow/prompts/SESSION_CONTINUATION_PROMPT.md`.
```

## Assignment hygiene

- **One session, one assignment.** If scope grows, split the extra work into a new
  assignment (new session), rather than stretching one.
- The template deliberately repeats the non-negotiables (isolation, branch, tracker,
  finalization) — repetition is how the defaults survive session boundaries.
- After assigning, check that the new agent **actually registered** in the tracker;
  an unregistered parallel agent is a coordination failure.

## Repository prompt-format compliance

Many repositories mandate a specific opening sentence for any session prompt (for
example: *"Read AGENTS.md in the repo root first and follow it for the whole
session."*). Whatever the repository's agent instructions mandate, put it as the
**first line** of the prompt you build from this template, and keep any other
mandated formats (TLDR blocks, checkpoint formats, worklog entries) in force — this
template complements the repository's prompt conventions, never overrides them.
