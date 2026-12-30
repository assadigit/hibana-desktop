# Prompt Library Maintenance Protocol

**Trigger: use this protocol whenever you are reviewing or improving this workflow kit
itself** — the files under `.agent-workflow/` and `coordination/`.

The kit is infrastructure for every future agent; changes to it propagate into every
future session's defaults. Treat kit changes with the same care as code changes.

## When to change the kit

Legitimate reasons:

- A real workflow failure occurred (lost work, collided agents, unfinished work
  merged) and a protocol change would have prevented it.
- A new recurring pattern of work is not covered (new platform, new repo relationship).
- A rule is provably wrong or actively harmful for this repository — documented
  with the incident that showed it.

Not legitimate reasons:

- "Shortening" a checklist because it is long. The length is the safeguard.
- Removing a rule that felt inconvenient during a session. Inconvenient rules are
  usually the ones that exist because of a past failure.
- Renaming files/paths casually — every entry point in every repo references these
  paths, and future agents' context contains them.

## How to change the kit

1. **Diagnose before editing.** Write down the concrete failure or gap — what
   happened, in which repo, on what date. No incident, no change.
2. **Propose the minimal change.** Smallest diff that addresses the diagnosed issue.
3. **Check cross-repo consistency.** This kit is installed consistently across the
   repositories of this account. If a change is universal, plan it for **all** repos;
   if it is genuinely repo-specific, it belongs in the repo's own instructions or in
   the *Integration in this repository* section of `.agent-workflow/README.md`, **not**
   in the shared prompts.
4. **Never silently remove safeguards or important requirements.** If a rule must
   change, record: the old rule, the new rule, the incident that justified it.
5. **Follow the repo's normal contribution flow** — branch, commit, PR — and list the
   concrete before/after wording in the PR description so a human can review it.
6. **Apply the same discipline to `coordination/` templates**: template changes affect
   how future sessions record their work; keep templates backward-compatible (old
   reports must remain valid references).
7. After merging a kit change, check the entry points that reference the kit
   (`AGENTS.md` / platform instruction files) still match the new reality.

## Invariants — do not weaken these

Whatever else changes, these stay:

1. One agent = one assignment = one isolated workspace = one dedicated branch.
2. Separate browser sessions are not automatically separate workspaces.
3. Sandboxes and local changes must be assumed non-persistent.
4. The full pre-close inspection list (staged/unstaged/untracked/ignored/local
   commits/stashes/worktrees/subagent outputs/external deliverables).
5. Commit + push + **remote verification** with **full SHAs** in every report.
6. Clean `git status` is not proof of preservation.
7. The four separate statuses (session / preservation / integration / program).
8. Original specification + overall tracker checked before declaring a program done.
9. No invented continuation prompts for genuinely complete work.
10. No destructive Git cleanup without the tidy-up safeguards.
11. No merging unfinished work just to reduce branch/PR count.
12. Repository-specific instructions and ownership/synchronization boundaries take
    priority over this kit.

## Versioning

- Bump the version line in `.agent-workflow/README.md` on any semantic change, with a
  one-line summary of what changed and why (incident-linked).
- Keep `QUICK_REFERENCE_FLASHCARD.md` in sync with any rule change — the flashcard is
  what future agents will actually re-read under time pressure.
