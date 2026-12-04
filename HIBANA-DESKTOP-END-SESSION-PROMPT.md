END-OF-SESSION PROTOCOL for the Hibana desktop port. Run this when your session's package is done and verified, or when about 80% of your working budget is used, or when a stop condition applies. You normally run it yourself; Ali may also paste it. Do every step in order. Do not start any new work package.

1. FINISH CLEANLY
   - Stop starting new steps. Finish the current atomic step or revert it cleanly. Never stop in the middle of a migration, a deploy or a merge; if one is running, finish it or roll it back first.
   - Run the tests relevant to this session and the fast suite. Do not weaken or skip any.

2. COMMIT AND PUSH
   - Commit everything in both repos (if you touched both) with clear messages and push: hibana-desktop to branch `full-port`, hibana-source to its working branch. Never push unfinished work to `main`.
   - Check CI on the pushed head. If it is red and you can fix it quickly, fix it and push again. If you cannot, record the exact red item; it becomes the first task of the next session.
   - `git status` must be clean in both repos.

3. UPDATE docs/desktop/PROGRESS.md (in hibana-desktop, on full-port)
   - Ledger row for this session: set Done, Partly done, or Blocked; add the date, the commit hashes, the verification record (exact commands and what they printed), and the NOT VERIFIED list with reasons.
   - If the package was split, add the extra ledger row (for example S16b) and say what remains.
   - Update: gate checklists (if a release gate is near), decisions and assumptions (numbered, newest last), risks and open questions, spec deviations, unrelated issues noticed but not touched.
   - Update the header line: date, session id, and the head commit of each repo.

4. UPDATE worklog.md in each repo you touched, in the format AGENTS.md requires.

5. WRITE docs/desktop/NEXT-SESSION-PROMPT.md using the template in Section 16A, part F of HIBANA-DESKTOP-SPEC.md. Fill EVERY field with real values (session id and title of the next ledger row, repo branches and head commits, the true state of the work in plain sentences, the red CI item or leftover step if any, the first three concrete tasks with file paths, real risks and traps found so far, the exit checks copied from the spec row, the checkpoints). No placeholders, no "TBD". Also paste it into the "Last handoff" section of PROGRESS.md. Commit and push both.

6. SAY IT TO ALI in plain language, five lines at most:
   - What got done in this session.
   - What is verified, and anything NOT verified.
   - What the next session will do.
   - Whether anything needs Ali (almost always: nothing; if yes, the exact copy-paste steps).
   - Whether a release was published (only at the gates S11, S18, S26, S30).

7. FINAL MESSAGE: print the full text of docs/desktop/NEXT-SESSION-PROMPT.md, and under it one line: "To continue, start a new session and paste HIBANA-DESKTOP-START-PROMPT.md (it picks up from PROGRESS.md by itself)."
