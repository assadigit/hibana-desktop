Desktop 0.1.77 — auto-release: every update to main ships a release.

Changes since v0.1.76-desktop:

- Merge branch 'main' of https://github.com/assadigit/hibana-desktop
- fix(probe): the S18 airplane probe's badge checks read the CAPTURED poll value — the v0.1.76 tag run's one red, root-caused (the until() poll saw badge==3 but the check's fresh re-reads hit a stale repaint on a loaded runner — the hibana:outbox repaint raced the read; badge=4 read 4.4s later in the same log, 3/3 green locally on the same bytes). THE FIX (RECON §29.5, the captured-value pattern): until() returns the OBSERVED value and every badge check asserts that captured value — with the two traps recorded for every future probe: (a) the predicate returns the VALUE never a bare boolean (true === 3 is always false in strict JS — the first draft's own bug, caught by the 4/5 re-verification); (b) the guard is v !== false, never truthiness (badge==0 is a legitimate observed value — the zero-sites failed 5/5 before the guard flip). VERIFIED: runs 6+7 = 35 checks ok / 0 failed each, 64s a round

Embedded web island: hibana-source cae1f1f6 (v0.4.1.66). Sign in with your hibana.ir account; once you sign in, the kanban loads, and a live session boots straight to the board. See checksums.txt.
