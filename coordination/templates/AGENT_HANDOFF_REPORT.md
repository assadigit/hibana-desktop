# Agent Handoff Report — {{Agent / Assignment Name}}

> Use this template for both:
>
> - **Finalization reports** (end of a session, nothing remains): save as
>   `coordination/reports/{{YYYY-MM-DD}}-{{agent-or-assignment}}-finalization.md`
> - **Handoff reports** (concrete unfinished work remains, a successor will
>   continue): save as `coordination/reports/{{YYYY-MM-DD}}-{{agent-or-assignment}}-handoff.md`
>
> A finalization report is the same structure with the unfinished-work section
> stating "none". Every report must include full commit SHAs and remote verification
> status — a report without SHAs is not a report.

**Date:** {{YYYY-MM-DD}}
**Agent:** {{name of this session/agent}}
**Assignment:** {{one sentence}}
**Program tracker:** `coordination/trackers/{{file}}` (or "none")

## 1. What was done

- {{Concrete changes, tied to the acceptance criteria of the assignment.}}

## 2. Preservation record (required)

| Branch | Full commit SHA(s) | Pushed | Remote verification | How verified |
|---|---|---|---|---|
| `{{branch}}` | `{{40-char sha}}` | ✔ | ✔ | {{e.g. `git fetch` + `git branch -r --contains <sha>` / GitHub web / API}} |

## 3. Inspection results (from SESSION_FINALIZATION_PROTOCOL Step 2)

- Tracked changes: {{none / committed as …}}
- Staged vs unstaged: {{…}}
- Untracked files: {{none / committed / deliberately discarded — reason}}
- Relevant ignored files: {{checked: yes/no — findings}}
- Local commits: {{all pushed / list}}
- Stashes: {{none / applied & committed / documented deliberately with reason}}
- Worktrees: {{none / resolved / documented}}
- Subagent outputs: {{collected / none}}
- Deliverables outside the repository: {{inventory: what, where, durable? / none}}

## 4. Status declaration (the four statuses are separate)

- **Session complete:** {{✔/✘ + evidence against the assignment's acceptance criteria}}
- **Preservation complete:** {{✔/✘ + SHAs above}}
- **Integration complete:** {{✔/✘/N-A + PR or merge reference}}
- **Program complete:** {{✔/✘/N-A + who verified the original specification against
  the overall tracker, and how}}

## 5. Unfinished work (finalization: "none")

- {{Item — what exists, where (branch/SHA), what remains, acceptance criterion,
  suggested next agent assignment}}

## 6. Notes for the next agent

- {{Traps, conventions discovered, commands that matter, anything the next session
  would otherwise rediscover the hard way.}}

## 7. Explicit non-preserved items (if any)

- {{Anything deliberately NOT preserved, with the reason. "None" is the ideal answer;
  anything else must be justified.}}
