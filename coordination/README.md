# Coordination

This directory is the persistent coordination infrastructure for AI coding agents
working in this repository. The rules the agents follow live in
[`.agent-workflow/`](../.agent-workflow/README.md); this directory holds the *live
state* — trackers, reports, and handoffs — that survives between sessions.

```text
coordination/
├── README.md                    ← You are here.
├── templates/
│   ├── SESSION_TRACKER.md       ← Copy into trackers/ when starting a program.
│   └── AGENT_HANDOFF_REPORT.md  ← Copy into reports/ at finalization/handoff.
├── trackers/                    ← One tracker per development program.
└── reports/                     ← Finalization, handoff, integration, tidy-up reports.
```

## When a session tracker should be created

Create a tracker — by copying `templates/SESSION_TRACKER.md` into `trackers/` — when a
**substantial, multi-session development program** starts: several agents working in
parallel, or one program that will span several sessions. Name it after the program
(e.g. `trackers/match-centre.md`).

Do **not** create a tracker for:

- a single-session task (no tracker needed — finalization reports still apply);
- programs that don't exist yet ("just in case") — empty trackers mislead future
  agents into thinking work is in progress;
- one shared mega-tracker that unrelated programs continually overwrite — **one
  tracker per program**, always.

**Repositories with established program trackers keep them.** If this repository
already tracks a program through its own documents (progress ledgers, session logs,
status files — see the *Integration* section of `.agent-workflow/README.md` for the
list for this repo), those documents remain authoritative for their program. This
directory serves new programs that do not already have a tracker home; do not fork an
existing program's tracking into a second location.

## How agents register their assignments

1. Before starting work, the agent adds a row to the program's tracker: agent name,
   assignment, workspace, branch, status `starting`.
2. Each agent **updates only its own row** — never edit, reword, or overwrite another
   agent's entries or progress. React to other agents' entries in the tracker's
   *Dependencies & coordination* section, not in their rows.
3. One agent per assignment; one assignment per agent. New assignment ⇒ new tracker
   row (and normally a new session — see
   `.agent-workflow/prompts/SESSION_TASK_PROMPT.md`).

## How agents record progress and dependencies

- As milestones are reached, update your own row's status and record the milestone in
  the tracker's *Milestones & full SHAs* section.
- Branch dependencies ("B builds on A's branch") go in *Dependencies & coordination*,
  so the integrating agent knows the merge order.
- Status vocabulary and its meaning are defined inside the tracker template; keep the
  four separate completion statuses (session / preservation / integration / program)
  separate when reporting.

## How to record branch names and full commit SHAs

- **Full 40-character SHAs only.** Short SHAs are not acceptable records.
- A SHA enters the tracker only after **remote verification** — fetch the remote and
  confirm it contains the commit (`git branch -r --contains <sha>`, or the remote
  web/API). Record the verification method next to the SHA.
- Record the branch name with every SHA; SHAs without branches are hard to find later.

## Where finalization reports and handoff reports belong

In `coordination/reports/`, one file per report, named:
`YYYY-MM-DD-{{agent-or-assignment}}-{{finalization|handoff|integration|tidy-up}}.md`,
created from `templates/AGENT_HANDOFF_REPORT.md`. Every finalization report includes
the full commit SHA(s) and the remote verification status — no SHAs, no report.
Integration and tidy-up reports follow their respective protocols in
`.agent-workflow/prompts/`.

## How overall program completion is determined

A program is complete only when **all** of the following hold, verified by an agent
that has re-read the **original full specification** and the **overall tracker**
(not from memory, and not from a single session's local view):

1. Every requirement in the authoritative specification is checked off in the
   tracker's *Completion ledger*, with evidence (report/PR/commit) per requirement.
2. Every participating session's finalization report shows full SHAs that were
   remotely verified.
3. Integration is complete: all intended branches are merged per this repository's
   conventions, and the verification gate (build/tests) passed on the integrated
   result.
4. Nothing in the tracker is left in a `working`/`blocked`/`parked` state without an
   explicit decision.

Session completion, preservation completion, integration completion, and overall
program completion are separate statuses — completing one never implies the others.

## Relationship to the workflow kit

The procedures that govern all of the above are defined in
[`.agent-workflow/`](../.agent-workflow/README.md). This directory holds state; the kit
holds rules. If the two ever disagree, the kit (and this README) are fixed together
via `.agent-workflow/prompts/PROMPT_LIBRARY_MAINTENANCE.md`.
