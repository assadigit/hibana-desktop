Desktop 0.1.66 — auto-release: every update to main ships a release.

Changes since v0.1.65-desktop:

- fix(split): revert the sync-island.mjs comment repoint — that line lives inside the DESKTOP_UPDATE_JS template literal (emitted island bytes), so the edit changed the fresh-sync output and red the CI pinned-ref gate (the v0.1.65-desktop build failure); the island stays FROZEN at pin 53315f85 for the whole maintenance line and the functional repo constant lives in main.go (the v0.1.64 change stands)

Embedded web island: hibana-source 53315f85 (v0.4.1.65). Sign in with your hibana.ir account; once you sign in, the kanban loads, and a live session boots straight to the board. See checksums.txt.
