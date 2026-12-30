# Session Tracker — {{Program Name}}

> Copy this file to `coordination/trackers/{{program-name}}.md` when starting a
> substantial multi-session development program. One tracker per program — do not
> share one tracker across unrelated programs, and do not create trackers for
> programs that do not exist yet.

**Program goal (one sentence):** {{what "done" means for the whole program}}

**Authoritative specification(s):** {{paths to the full original spec documents the
program must satisfy; every completion claim is verified against these, not against
this tracker}}

**Program status:** 🟡 active
<!-- one of: 🟡 active · 🟢 complete · ⚪ parked (with reason) —
     a program is 🟢 only after EVERY requirement of the authoritative specification
     has been verified, by an agent that re-read the full spec, and every session's
     work is integrated. -->

## Sessions

> Each agent updates **only its own row** (and only its own progress notes). Never
> edit, reword, or overwrite another agent's entry. To react to another agent's entry,
> add a note in *Dependencies & coordination* below.

| # | Agent | Assignment (one per agent) | Workspace | Branch | Status | Last verified commit (full SHA) | Report |
|---|---|---|---|---|---|---|---|
| 1 | {{Agent-A}} | {{assignment title}} | {{path}} | `{{branch}}` | {{🟡 working / 🟢 session-complete / 🟢 preserved / 🔴 blocked}} | `{{40-char sha}}` (remote: ✔/✘) | {{reports/…}} |
| 2 | {{Agent-B}} | … | … | … | … | … | … |

**Status vocabulary (per session):** `starting` → `working` → `session complete` →
`preserved` (commit + push + remote verification + report done) → `integrated`
(merged per repo conventions). Session, preservation, integration, and program
completion are **separate** statuses.

## Dependencies & coordination

- {{e.g. "Agent-B's UI branch depends on Agent-A's API branch — integrate A first."}}
- {{e.g. "Agent-C parked pending spec decision, see reports/….md"}}

## Milestones & full SHAs

> Record full (40-char) SHAs — short SHAs are not acceptable records. Always after
> remote verification.

- {{date}} — {{milestone}} — `{{full sha}}` on `{{branch}}` — remote ✔ via
  {{git branch -r --contains / API / web UI}}

## Completion ledger

> Before the program can be declared 🟢, every requirement below is checked against
> the **authoritative specification** (not against memory or summaries).

- [ ] {{Requirement 1 from the spec}} — evidence: {{report/PR/commit}}
- [ ] {{Requirement 2}} — evidence: …
- [ ] All sessions preserved (every report has full SHAs, remotely verified)
- [ ] Integration complete (all branches merged per repo conventions)
- [ ] Final verification: {{builds/tests}} pass on the integrated result
