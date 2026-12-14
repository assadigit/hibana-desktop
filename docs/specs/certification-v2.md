> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — Certification v2 (the post-ladder owner-facing record set)

**Status: DRAFT v1 — awaiting the owner's finalize pass.** One decision register
entry needs the owner's call (§6); the recommendation is marked. Nothing below
starts building until the next session opens it (per AGENTS.md §3).

**Written:** 2026-12-15, session M19 (the final mandate audit). **Evidence
base:** `docs/audits/2026-12-15-final-mandate-audit.md` — the fresh-sandbox
re-verification at full-port `0e67bab` / v0.1.95-desktop / island
`9a99e187`, where the mandate ("a 1:1 full offline supported pc client for
hibana, except those things that are ruled out") was audited bar by bar and
**holds**, with every not-OFFLINE row mapped to its recorded rule-out.

---

## 1. Goal

Turn the audit's verdict into the owner-facing certification record set, so
that the "1:1 + full offline + ruled-out register" claim lives in the records
Ali reads (not only in the agent ledgers), carried by a release on main — and
close the six records-tier finds the audit surfaced (F-1 … F-7). One session.
No product code changes.

The mandate, restated as the three certified bars (all re-proven by the audit):

1. **1:1** — 255/255 endpoint rows set-equal with the live route walk at the
   pin; 40/40 feature rows Done; the shell chrome, tour, #notebook in; the
   desktop extras green; the D-08 exclusions recorded.
2. **Full offline** — OFFLINE 145 · ONLINE 72 (strict counts, script-verified);
   every offline family's own probe green (gallery 22 · canvas 19 ·
   whiteboard 17 · S10 61 · S18 73 — 0 SKIP); the airplane E2E convergence.
3. **The ruled-out register** — the audit's §3 table: every ONLINE/EXCLUDED/
   AUTH/n/a row maps to a recorded rule-out (D-06, D-08, decisions 66/107/
   133/154c, §38.1, the inherent-online list). Zero rows online by accident.

## 2. Scope / out of scope

**In scope (five items, one session):**

- **W1 — the CI amendment (F-7, the one non-docs change).** The M18
  differential battery `TestM18DifferentialMediaGallery` is gate-enabled but
  was never added to the sync-scenarios lane's localapi `-run` list — it ran
  green locally at M18 and never re-runs on pushes. The fix is one pattern in
  `desktop.yml` (the b9f7ebf class): append `|^TestM18DifferentialMediaGallery$`
  to the lane's second `go test` command. The lane's timeout budget absorbs it
  (the battery is seconds-scale; the 25 m budget is unchanged).
- **W2 — the FINAL-REPORT certification addendum v2.** Rewrite the M10-era
  addendum at the post-ladder truth: the counts 145/72; the closed exceptions
  (the Tier-3/4 ladder M14–M18, the tour + #notebook M11, the M9b deferral
  M11, the Coming-up degradation M14); the precise by-design register copied
  from the audit §3 table (replacing the stale enumerations — find F-1/F-2);
  decision 66's refreshed reason (find F-4: at mirror v11, hurdles +
  quick_notes + canvas_elements ARE mirrored; links, screenshots and
  project_history_log remain the unmirrored fold — the revisit named as its
  own round under the ladder law); the measured probe counts (find F-5).
- **W3 — ACCEPTANCE.md v3.** Keep the twelve v2 steps; add the post-ladder
  owner arms, still plain-language, still optional/non-blocking, target
  ~15 steps / ~15 minutes: the boards offline (canvas + whiteboard: open,
  place a sticky with Wi-Fi off, watch it converge after), reports + client
  work offline reads, the gallery offline story (the cached tiles render, the
  uncached tile shows the bilingual connect-to-sync card, the delete works,
  the fill happens on reconnect).
- **W4 — the records tail.** PARITY's certification-v2 note (the re-walk +
  the strict counts + the register); RECON §52 (the audit record — the fresh
  sandbox runs, the walk set-equality, the finds); PROGRESS rows for M19
  (the audit session — this session's row) and M20 (the certification round);
  the worklog blocks; SYNC.md untouched (no wire change); the corrected
  NEXT-SESSION-PROMPT (the by-design enumeration fixed per find F-1).
- **W5 — the release gate (C4, pending §6).** Merge full-port → main at the
  fully-green checklist → the autorelease cuts v0.1.96 → the tag lane green →
  the release confirmed (installer + portable + checksums, every digest
  re-checked). The certified state rides a release, the M10 precedent (the
  v1 certification addendum rode v0.1.87).

**Out of scope (recorded, never silent):**

- Any new offline surface. The one named revisit — the project-detail page
  (row 8 / decision 66) — needs a mirror v12 (links + screenshots +
  project_history_log) and is its own round under the ladder law; the mandate
  does not owe it (the rule-out register covers it).
- Any web change: the pin stays `9a99e187` (SYNC_REF == the island pin; the
  re-pin law holds — source main is docs-only above the pin, verified by the
  audit).
- The interactive human round itself (Ali's ACCEPTANCE v3 pass — offered,
  never blocking).
- Native notifications, Telegram deep links, code signing, DB encryption, the
  merge UI (the standing D-09 later-work list).

## 3. The session plan (M20 — one session, ~5 milestones)

The full ritual applies (§16A-A health check, gofmt tabs / never the 34
legacy files, vet linux+windows, `go test -race ./...`, the island gate, the
probe SKIP grep, root-cause only, the merge law).

1. **The health check + the evidence read.** §16A-A; then the audit
   (`docs/audits/2026-12-15-final-mandate-audit.md`) and this spec, whole.
2. **W1 — the CI amendment.** The one-pattern edit to `desktop.yml` (yaml,
   not Go — but still a byte-level patch habit); commit; push; watch the
   sync-scenarios lane run the M18 differential green (the lane log's own
   `TestM18DifferentialMediaGallery` line is the proof).
3. **W2 + W3 — the two owner-facing docs.** The FINAL-REPORT addendum v2 and
   ACCEPTANCE v3, per §2. Commit together (one records commit).
4. **W4 — the records tail.** PARITY note, RECON §52, PROGRESS rows, worklog,
   NEXT-SESSION-PROMPT. Commit.
5. **W5 — the gate.** The green checklist (all six jobs at the pushed head)
   → the `--no-ff` merge (the message carrying both versions: island
   `9a99e187` / web v0.4.1.74) → the autorelease lockstep → the tag lane →
   the release artifacts digest-verified → `/releases/latest` answers
   v0.1.96-desktop. Then the end-of-session protocol.

**Exit checks:** the five CI lanes green at the merged tag; the M18
differential visible in the lane log; FINAL-REPORT v2 + ACCEPTANCE v3
committed; the records tail complete; the release confirmed with every digest
re-checked; PROGRESS's M20 row closed with nothing in its not-verified cell
except the standing Windows-arms note (the tag lane owns them).

## 4. The done-criteria checklist

- [ ] The sync-scenarios lane's log shows `TestM18DifferentialMediaGallery`
      PASS (W1 proven in CI, not only locally).
- [ ] FINAL-REPORT's certification addendum v2 states the three bars at
      OFFLINE 145 · ONLINE 72 and carries the audit §3 register verbatim.
- [ ] ACCEPTANCE.md v3 exists (~15 steps), keeps v2's twelve, adds the
      post-ladder arms, stays plain-language + optional.
- [ ] PARITY carries the certification-v2 note; the strict counts re-tallied.
- [ ] RECON §52 records the audit; PROGRESS carries M19 + M20 rows; worklog
      carries both blocks; the NEXT-SESSION-PROMPT enumeration is the precise
      set (2/3/3b/4 · 8 · 21-page · 24).
- [ ] The release v0.1.96-desktop (if §6's recommendation is taken): merged
      at the green checklist, autorelease lockstep verified, tag lane green,
      every asset digest re-checked against the release API's own,
      `/releases/latest` answers it.
- [ ] Zero `--- SKIP:` lines on every green log (decision 108's grep);
      gofmt = the 34 legacy files exactly; vet linux+windows PASS; the race
      suite 16 packages green; the island gate `--check` OK at `9a99e187`.

## 5. Risks / traps

- The `desktop.yml` edit is yaml: match the lane's existing pattern style
  exactly; the b9f7ebf lesson (an env/pattern name that does not match the
  harness's resolver) is the class to avoid — the pattern here is a plain
  `-run` alternation, copy the neighbors.
- The merge only at the fully-green checklist (§16A-B C4); every main push
  fires the autorelease — do not push main to "test" anything.
- No Go edits are planned; if one becomes necessary, byte-level python
  patches only (the Edit-tool tab-rewrite trap bit four times at M18), and
  never `gofmt -w` a legacy-list file (RECON §50.5).
- The release notes carry BOTH versions (desktop semver + the island pin),
  the standing law.

## 6. The decision register (one entry, the owner's call)

| # | Decision | Options | Recommendation |
|---|---|---|---|
| D-157 | How the certification v2 ships | A: records + the CI amendment, merged to main → autorelease v0.1.96 (the certified state IS the released state — the M10 precedent). B: records only on full-port, no release (docs-only; main stays at v0.1.95 until the next code round) | **A** — the certification statement is owner-facing; a release named "the certified build" is the artifact Ali can point at, and the merge law already owns the ritual |

## 7. After M20

The port program is closed: decision 138's ladder complete, the mandate
audited and certified, the shared-feature law (offline-1to1 §7) standing.
The next sessions are the owner's asks — the natural backlog the records
name: the project-detail revisit (mirror v12, its own round), the
"unrelated issues noticed" lists, the probe finds' candidate-class lines,
and whatever feature Ali wants built web-first + desktop-same-round.
