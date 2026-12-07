Desktop 0.1.72 — auto-release: every update to main ships a release.

Changes since v0.1.71-desktop:

- gateway: the stale keep-alive belt widens — PURGE THE POOL before the retry (the one-plain-retry was too narrow, proven by the fix's own first CI run): each retry burns only the stale connection it lands on, and the offline stage's seventeen page loads strand SEVERAL — the belt now closes the idle pool first (CloseIdleConnections) so the retry rides a FRESH connection to the revived server whatever the stranded count; the regression test strands TWO keep-alives in the proxy's own pool before the kill+same-port-revive and still expects the revived 200 (a plain retry-once would burn one and fail)

Embedded web island: hibana-source 53315f85 (v0.4.1.65). Sign in with your hibana.ir account; once you sign in, the kanban loads, and a live session boots straight to the board. See checksums.txt.
