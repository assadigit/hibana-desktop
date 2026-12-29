# THE UNIFIED ROUND — WEB-13 + the desktop twin — the next session's one objective

> Agents: read AGENTS.md in the repo root first, and follow it for the whole session (BOTH repos).

**THE SPEC IS WRITTEN: `docs/specs/web13-unified-round.md`. Read it FIRST — it is
this file's authority** (the state at open, the thirteen items each grounded with
file:line, the milestones M1–M5, the done-criteria checklist, the read-first
list). This file is the summary.

**The owner's order (2026-12-30, verbatim):** "I want this changes in both, I
dont mind you do desktop or web first, but they must be identically done. whether
in single session ( next session) or this one." — the THIRTEEN items (each quoted
in full in the spec §1–§5): the paper's font sizing + the four-rung size ladder
on BOTH paper and sticky (Medium=new small, Large=regular, XL=Large, XXL) · the
font cull (the five legacy Latin + "Handwriting" + Digi Ein-ghaf) · the desktop
font "heartattack" bug (fonts reset to tahoma/arial until restart — REPRODUCE
FIRST, the spec §2.5 carries the grounded candidates) · the compose field must
NOT take the chosen font (paper only) · the paper is BOUNDED (no scroll, max
text = the max area) · the optgroup headings die · the paper border thinner +
stronger · the projects tasks bottom breathing ("borders need breathing space")
· the update modal (older versions get notified + one-click download + replace)
· the sticky drag-reorder on the dashboard · the DASHBOARD SETTINGS TAB (every
module + submodule toggleable + drag-orderable) · the paper editor's left/right
padding. **The three owner screenshots ride the repo at
`docs/assets/web13-owner-shots/` — read them before any CSS item.**

**The state:** the desktop is at v0.1.120-desktop (the twin port complete —
byte-parity with the web's v0.4.1.101 on the whole Quick Notebook family, the
island 154 files @ `00729f56`); the web is at `00729f56` = v0.4.1.101 live on
hibana.ir (schema 88; the next migration is 0089; the next version
v0.4.1.102). From here: **desktop and web change TOGETHER** (the owner's
standing law: "every change we do in hibana web, must be applied to hibana
desktop for a consistent experience") — this is the FIRST round under that law.

- **M1 — the WEB round (WEB-13 → v0.4.1.102):** migration 0089 (sp_font_size +
  the ladder normalization + the cull UPDATEs + dash_show_vault) · the modal
  re-shape (the four-rung ladders ×2 groups + the flat font lists) · the CSS
  re-scale (the sticky ladder, the compose-field fix, the border/padding,
  the projects breathing) · the font cull (the dicts + the PATCH vocab + the
  @font-faces + the woff2 files) · scratchpaper.js's area gate · the dashboard
  DnD JS · the settings Dashboard tab · the web battery + the release.
- **M2 — the island re-pin** to the web round's head (the DT-1 twins move
  together; expect the count to SHRINK ~154→~147 with the culled woff2).
- **M3 — the desktop twins in lockstep** (the prefs carriage + the PATCH walls +
  the modal twin + the reorder route + the dashboard render's order) + the m11
  differential arms (re-shaped + the NEW arms: the paper-full gate, the
  reorder, the module order) + the full battery.
- **M4 — the desktop-only items:** the heartattack fix (the confirmed root) +
  the update modal's proactive pop (`main.go`'s updateLoop →
  `NotifyUpdateAvailable` + the `DESKTOP_UPDATE_JS` template in
  `scripts/sync-island.mjs` — the generated-file law) + the live verification.
- **M5 — the release ladder:** CI ×2 · the --no-ff merge carrying BOTH
  versions (desktop 0.1.121 + the new island pin / web v0.4.1.102) · the
  autorelease + the tag lane · the release published + the digests re-checked ·
  the records (RECON §96+ · PROGRESS · worklog) · the TLDR.

One session or two (the owner allows both; if two: M1+M2 then M3–M5). The laws
ride as ever: the ×2 consecutive battery law · a red is read LIVE from the logs
before any re-run · §73 every Farsi byte re-proven with character codes · the
merge law (the message in a FILE, byte-verified) · the secrets scan on every
staged diff · the island is EMITTED (never hand-edited) · the QA credential
stays unburned · the web repo's AGENTS.md governs its own half.
