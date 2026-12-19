> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# Spec — THE QUICK-NOTES' EDIT + RECOLOR ROUND (the dashboard compact card's affordances, sliced into sessions)

Goal: give the dashboard quick-notes' compact card the two affordances the
owner's M28 item-9 friction named — EDIT and RECOLOR — plus the honest closes
the audit found on the way (the reader's dead Edit button + empty
Copy-as-Markdown, the list-kind modal data-loss guard, the 0040 flag gap).
The audit: docs/audits/2026-12-19-quicknotes-edit-recolor-audit.md — every
file/line fact this spec builds on. The round is SLICED into two build
sessions behind this ritual (the web-first law: every change in a file the
desktop island carries lands on the WEB repo first, in its own session, then
the desktop consumes it through the re-pin).

Scope: the compact card's affordances + their honest closes. Out of scope:
reviving the dormant full-card face on any page (the whiteboard is the
fabric sheet — a recorded option, the owner can name it later); the compact
list card's inline item toggles (the modal owns list editing in this round;
inline toggles are the dormant family's shape); any pin movement before S1
lands; any migration/schema/wire change (none owed — every PATCH shape
exists).

## THE SESSION SLICING (two build sessions; each with its own done-criteria)

### S1 = M34 — THE WEB QUICK-NOTES ROUND (hibana-source, the notebook family)

1. **The recolor dots on the compact card (D-178=A)**: dashNoteCard's hover
   acts cluster (.dash-note-acts) gains the four-dot picker (the
   NOTE_COLORS family, the colorPickerHtml pattern) in the DELEGATED fetch
   shape — `data-note-color` + `data-note-id` attrs, one delegated click
   handler: `fetch PATCH /api/notes/:id {color}` → the `notesWidgetUrl()`
   re-GET (the two-faces law: the flag + the mode echo are live client
   state; the baked htmx attrs of the dormant full-card dots are NOT
   mounted on the compact face). The active dot paints the note's own
   color; the recolor re-renders the compact widget with the face + the
   composer mode preserved. quicknotes.css v51→v52 the dot shapes in the
   acts cluster (the hover-reveal + always-on-touch law the cluster
   already carries; the ≥3:1 focus ring, the S179 block-15 recipe).
2. **The edit twin — the modal editor (D-177=A)**: the compact card carries
   a raw-text carrier (`data-raw`, the archive rows' own pattern — notes:
   the raw markdown; lists: the title + `- [x] item` lines, the reader's
   own copy grammar). app.js v224 wires it:
   - `openNoteReader` prefers the carrier for the copy source (the
     Copy-as-Markdown fix) — `.note-text` stays the source on faces that
     have one;
   - the reader's Edit button opens `openNoteEditor` with the carrier's
     content (NOT `enterNoteEdit` — the compact card has no inline editor
     and keeps none; the S179 "no inline editors" design STANDS);
   - the compact card's acts cluster gains the pencil (the modal's own
     trigger, so a short note — no reader hop — is editable too);
   - the modal's save: notes → `PATCH {content}`; lists → title +
     `PATCH {title, content}` with the items rebuilt from the
     checkbox-line grammar (the create path's line-splitting law, the done
     state preserved from the `[x]` markers, fresh ids for new lines);
   - **the data-loss guard (in scope, the twin's own safety)**: the save
     NEVER patches `content` unless a real content source existed (the
     carrier or `.note-text`) — the modal can no longer wipe a list by
     opening empty (the audit's §3 latent class, closed everywhere).
   - After save: the `notesWidgetUrl()` re-GET (the compact face preserved)
     + the existing toast.
3. **The 0040 flag close (D-178=A)**: the widget's detach
   (quicknotes-helpers.ts:354) + the attach-picker's option buttons
   (quicknotes.ts:248) grow the dashboard echo — the call sites render
   face-aware URLs so the compact face's detach/attach re-renders the
   compact widget (the register's named future web fix, closed).
4. **The battery**: quicknotes.test.ts grows the arms — the compact card
   renders the four dots + the pencil + the data-raw carrier (EN + FA);
   the detach/attach call sites carry the flag on the dashboard face (and
   stay unflagged on the whiteboard's full-face render); the list grammar
   round-trip (lines → items with done preserved); the server's PATCH
   answer keeps the compact face under `?dashboard=1`. The e2e family
   (notebook/qn-archive/palette-quicknotes) re-pins only where anchors
   moved.
5. **The web teeth + the release**: tsc · eslint · vitest · prod build ·
   portability · fn-shape · boundaries · i18n parity (the trL pairs are
   server-side; any new i18n.js key rides EN+FA together) ·
   check-cache-bust/dist-wiring · the sw precache budget (the
   written-reason raise only if measured over). The release 0.4.1.81 per
   the web repo's own law (version bump riding the feature commit · the
   worklog · CI ×2 · the CD lane dev→prod · both workers re-probed · the
   new carrier bytes verified live).

Done-criteria S1: the four dots paint on every compact card (EN + FA,
hover + touch) and a click recolors + persists + keeps the compact face +
the composer mode (probed ×2) · the pencil + the reader's Edit open the
modal FILLED (notes + lists) and a save edits the note/list with the
re-render (probed ×2) · the reader's Copy-as-Markdown copies the real raw
on the dashboard · the data-loss guard pinned (a list can never be wiped
by the modal) · the detach/attach arms echo the face (battery-pinned) ·
every gate green ×2 · released + verified live · the web worklog records
the round · ZERO desktop bytes.

### S2 = M35 — THE DESKTOP CONSUMPTION ROUND + THE RELEASE (hibana-desktop, full-port)

1. **The re-pin FIRST (the M25b consumption shape, ATOMIC with the Go twin
   per D-170)**: PIN_REF 49e8a366 → the S1 release ref; PIN_PACKAGE_VERSION
   0.4.1.80 → 0.4.1.81; the desktop.yml DT-1 twins (WEB_REF/WEB_VERSION +
   SYNC_REF) move together; sync-island.mjs re-runs — every seam op whose
   find-string anchors inside the changed regions re-recorded (the sync's
   loud failure is the catcher; the M31 missed-carrier lesson); the island
   gate `--check` at the NEW pin (the file count moves only if the web
   round adds a file).
2. **The Go twin (the same commit)**: quicknotes_widget_render.go's
   `qnDashNoteCard` + `notebookDashHTML` adopt the new markup VERBATIM (the
   pencil + the dots + the data-raw carrier + the acts-cluster shapes);
   TestM11DifferentialDashboardFragment re-points (the byte-exact contract
   vs the real localnode at the NEW SYNC_REF).
3. **The probe arms (F-7: the same commit as the re-pin)**:
   probe-dashboard's 3b arms re-point to the new truth + grow: the dots
   paint + the delegated PATCH recolors + the compact face + the composer
   mode preserved (the offline round too — the server dead, the outbox
   queued, the reconnect drain); the pencil + the reader's Edit open the
   modal filled + the save re-renders (offline + online); Copy-as-Markdown
   copies the raw; the 0040 arms (detach/attach on the compact face) now
   answer OFFLINE (the Lane B flip — the register's row 13 cell amends).
4. **The PARITY register**: row 13's declined-arms cell amends to the
   closed shape (the 0040 fix consumed); row 5's widget cell grows the
   edit/recolor arms. (Rows move in the SAME commit as the flip — the
   register's own law.)
5. **The standing teeth at every commit**: gofmt = the 34 exactly · vet
   linux + windows · `go test -race ./...` (0 SKIP) · the island gate
   `--check` ×2 at the new pin · node --check on touched .mjs · the
   secrets scan · the D-165 yaml parse-check on the touched desktop.yml.
6. **The release v0.1.103-desktop through the merge law**: CI green ×2 at
   the pushed heads → the --no-ff merge to main carrying BOTH versions
   (the new island pin + the web v0.4.1.81) → the autorelease → the tag
   lane ALL SIX green → every asset digest re-checked → /releases/latest
   answers → both workers re-probed {ok, schema 78}.
7. **The records tail**: RECON §67 + the PROGRESS rows + the worklog + the
   next NEXT-SESSION-PROMPT.

Done-criteria S2: the re-pin consumed S1 (the dots + the pencil + the
modal + the copy fix visible on the desktop, online AND offline) · the Go
twin byte-exact (the difftest green ×2) · the probe arms green ×2 · the
register rows amended · the release published + verified live · the
records tail complete.

## DECISIONS (the forks this round carried; all three ANSWERED at the M33 ritual's ask)

- **D-177 — the edit shape: (A) the modal editor.** The reader's dead Edit
  button + a hover pencil open the EXISTING modal editor filled from a
  raw-text carrier; the compact card's layout keeps the S179 "no inline
  editors" design; the modal grows list-awareness (the checkbox-line
  grammar) + the data-loss guard. Options were: (A) modal editor
  [recommended — the smallest change that fully solves it; consistent with
  the compact design; works for notes AND lists; offline-capable through
  the flagged PATCH] · (B) the inline twin (the S179 law reversed — the
  compact card becomes a live editor; more layout risk in the 5-card wrap
  row) · (C) the whiteboard hop (the lightest build — but the audit showed
  the whiteboard is the FABRIC sheet: the hop cannot edit quick notes at
  all, so C would be a dead end; the option died on the audit's facts).
- **D-178 — the recolor scope: (A) the dots + the 0040 close.** The four
  dots mount in the compact card's hover acts cluster (the delegated fetch
  shape) AND the two recorded unflagged call sites (detach +
  attach-picker) grow the dashboard echo — the register's named future web
  fix closed in the same round, the desktop's Lane C arms flip to Lane B
  at the re-pin. Options were: (A) dots + close the gap [recommended] ·
  (B) dots only (the gap stays recorded) · (C) the dots inside the reader
  modal only.
- **D-179 — the session shape: (A) the ritual closes, the next session
  builds.** This session (M33) ships the audit + this spec + the records
  tail + the opener; S1/M34 builds the web round; S2/M35 builds the
  desktop consumption + the release. (The owner's answer is the AGENTS.md
  §3 stop honored.)

## THE STANDING TEETH (every session, every commit)

gofmt = the 34 legacy files exactly (never `-w` a legacy file; new files
are the lawful target) · the tab-vs-space law: patch Go files through
byte-exact scripts, never the Edit tool's space drift · vet linux +
windows EXIT=0 · `go test -race ./...` EXIT=0 with the '--- SKIP:' grep
(decision 108) · the island gate `--check` at the pin (the pin moves ONLY
with the S2 re-pin, atomic with the Go twin) · the staged-diff secrets
scan before every commit · the D-165 yaml parse-check before any workflow
push · the F-7 atomicity + the D-170 lane law at every lane flip · the ×2
consecutive law for every battery/probe against the real localnode at the
pin · NO migration / NO schema bytes / NO wire changes without the owner's
named order (this round owes none) · the merge law for the release · the
classic ghp_ token stays DEAD (the fine-grained PAT; the one-shot
x-access-token form + the dry-run proof law before every push).

## WHAT THIS RITUAL SESSION (M33) DELIVERS

The audit (docs/audits/2026-12-19-quicknotes-edit-recolor-audit.md) + this
spec + the records tail (RECON §66 + the PROGRESS M33 header/row + the
worklog + the M34 NEXT-SESSION-PROMPT), committed + pushed to full-port,
CI green at the head. ZERO product bytes, ZERO Go bytes, ZERO pin movement
(the island gate `--check` OK at 49e8a366 — 126 files, the pin unmoved) —
the build is the two sessions above.

credentials used, not stored
