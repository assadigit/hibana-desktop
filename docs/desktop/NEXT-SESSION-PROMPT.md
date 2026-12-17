Continue the Hibana web work — session M29 = S1 of the M28 POLISH ROUND (THE WEB BOARD ROUND: the owner's eleven named frictions, this session the board family's web half). The M28 ritual landed the audit + the spec + the four-session slicing (RECON §63 is the round's record; the register's endpoint walk still stands at OFFLINE 173 · ONLINE 44 — this round touches no register rows).

**Read AGENTS.md in the repo root first and follow it for the whole session.**

Repos: assadigit/hibana-source (main 6fede563 = the docs tail on the code 7f6e8fe3 = the island pin = v0.4.1.78 — THIS session works here) and assadigit/hibana-desktop (full-port carries the M28 ritual's audit + spec at its head; the desktop build is M31/M32's).

FIRST — read AGENTS.md completely (the web repo's own), then the desktop repo's docs/audits/2026-12-18-polish-round-audit.md + docs/specs/polish-round-m28.md (the whole round's plan; S1's slice is yours), then the web repo's worklog head + the pin-vs-main diff (re-verify EMPTY at the open).

THE S1 SLICE (the spec's own done-criteria, one by one):
1. Item 7 — the column-head "+": board-page.js's columnHtml grows a ghost "+" icon-button in every lane head (data-add on the lane's status — the SAME openEditor path, zero new seams), devboard.css the shape, i18n-en/i18n-fa the aria/title keys. Renders with focus mode on AND off.
2. Item 4 — the lane fold: the standalone board grows the project board's fold law (a per-lane-head chevron, the fold hides the cards + the bottom add row, persistence in a board-scoped localStorage store — the hibana-pd-cols-collapsed pattern), devboard.css the folded shape, the fold survives re-renders (the render-tail re-apply).
3. Item 3's web half — REPRODUCE FIRST (AGENTS.md's debugging law): run the add-task paths on the real web board (data-add + the enlarge sheet's quick-add) and answer whether ANY path auto-enters focus. Fix only what the reproduce shows; if island bytes change, src/tests/focus-mode-s237.test.ts (which byte-evaluates focus-core.js) + task-view-s238.test.ts must stay green. Carry D-174's fork to the owner at the session's open IF the reproduce shows the sheet-stays-open grammar is the story: (A) keep the sheet open after an Enter-create [recommended — it is a batch-capture tool] · (B) close per create.
4. Item 5's web check — force the project-switcher popover + the edge-auto rail collision on the web board (narrow widths, hover the rail); if the web collides, the offset lands HERE in devboard.css (D-176 = web); if not, record "no web collision — the desktop amendment is M32's" and leave the bytes untouched.
5. Item 6's web half (optional one-liner, the spec's word): chip-render.js's syncing glyph swaps to the exchange shape for cross-surface consistency (the desktop's Sync CTA swaps in M32).

Watch out for: the web repo's own teeth (tsc · eslint · vitest · prod build · portability · fn-shape · boundaries — every gate green ×2 before the release); the secrets scan before every commit; the version bump per the web repo's own law; ZERO desktop bytes this session (the desktop consumption is M31's — do NOT touch the desktop repo except, if needed, the docs tail). The cache-bust versions (?v=) on every changed public asset per the house pattern. NO migration, NO wire changes, NO schema bytes this round — if an item seems to need one, stop and ask.

PUSH MECHANICS (unchanged): origin's URL is TOKEN-LESS (every write rides the one-shot https://x-access-token:<PAT>@github.com/… form) — ask the owner for a fresh token if one is needed, hold the dry-run proof law before every real push, poll CI WITH the PAT.

Exit checks: S1's done-criteria one by one (the spec's S1 list); every gate green ×2; CI green ×2 at the pushed head; the web worklog entry + the docs tail complete. Do the end-of-session protocol when the package is done or the budget is about 80% used.

Checkpoints: C1 (commit/push after every logical step), C2 (CI green ×2 + records at session end). After S1: the next session is M30 (S2 — the web shared-chrome round: the DELETE-button sweep + the activity log), then M31 (the desktop home round), then M32 (the desktop polish + the v0.1.102-desktop release).

OWNER'S OPEN QUESTIONS riding this session (answer in your reply, AGENTS.md §1 format — they are D-175/D-176's inputs, needed by M32, not blocking S1):
- WHICH STICKY SURFACE do you mean by "sticky note" (item 9): (A) the Canvas board's sticky notes · (B) the Notebook (whiteboard) sticky notes · (C) the dashboard's yellow quick-notes? [A or B recommended — the fabric stickies are where "sticky note" lives; the audit found edit + 7-color palette already exist on ALL of them on web, so your desktop experience points at a desktop-side break the build session will reproduce + fix.]
- THE PALETTE: keep the existing seven pastels (your four named colors — yellow, green, pink, blue — are all present) [recommended] · curate to exactly your four?
