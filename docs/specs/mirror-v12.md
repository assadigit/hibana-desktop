> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — Mirror v12 (the project-detail revisit: links + screenshots + project_history_log join the island)

**Status: OPEN — the owner's own ask, answered in-session at the ask-clarify
ritual (2026-12-15): the full round, migration 0078 approved in writing (the
source repo's non-negotiable rule 4, the 0007/0077 class), sliced per the M16
precedent — M21 the web stamping half, M22 the desktop mirror half.** The
owner's three answers are the decision rows D-158/D-159 in PROGRESS; the
evidence base is `docs/audits/2026-12-15-mirror-v12-audit.md`.

---

## 1. Goal

Close the one named revisit of the certified mandate: **the project-detail
page offline**. At mirror v11 the page stays the recorded by-design ONLINE
surface (decision 66's refreshed reason — links + screenshots +
project_history_log remain the unmirrored fold). This round mirrors that
fold: the web half stamps the two tables with update arms (the S05 class,
migration 0078 under the owner's written approval) and serves the family
through a ninth sync scope; the desktop half (M22) re-pins, extends the
mirror to v12, owns the page + the offline writes, and flips PARITY row 8 +
the family's still-ONLINE endpoint rows (the register's 18) — the strict
counts move **OFFLINE 145 → 163 · ONLINE 72 → 54** — carried by release
v0.1.97 under the merge law. The rule-out class retires from the register:
decision 66 closes as the last fold's owner.

## 2. Scope / out of scope

**In scope, M21 (the web stamping half — this session, hibana-source main,
web-first per the shared-feature law):**

- Migration **0078** (`links` + `screenshots` updated_at: additive, nullable,
  COALESCE(created_at) backfill, rule-9 indexes — the 0077 shape verbatim).
- The S05 seams at every mutation site the audit mapped (links' INSERT +
  PATCH; screenshots' INSERT + four UPDATE arms; the touchProject calls stay
  untouched — the page's own semantics).
- The one tombstone seam: links' DELETE (the hurdles pattern — one
  transaction, pre-read-gated). Screenshots' deletes already seam
  (S25-era); history needs none (append-only, cascade rides the project
  tombstone).
- The ninth sync scope `'detail'` (appended LAST, the decision-149b law):
  three delta collections with explicit allow-lists, projects-JOIN scoping,
  history's watermark aliased from created_at; the `SyncScope` type + the
  sync route's own doc comment updated together.
- The M21 battery (the M16 shape): absent-scope verbatim (the pre-M21
  eight-scope pull unchanged), the new scope's pulls, the stamps
  round-trip, the tombstone rides, the strict-since cut — both adapters.
- The full local ladder (`npm run verify` + every gate), the 0074 deploy
  ritual (bookmarks dev+prod → 0078 to both D1s ahead of the code →
  schema 78 read-only verify incl. the fold's row counts → deploy dev +
  prod → live probes), and the web release **v0.4.1.75** (the package.json
  version ritual; the release lane fires on the main push).

**In scope, M22 (the desktop half — its own session behind a start prompt,
this spec's §5):** the re-pin (island + SYNC_REF together), mirror v12, the
ninth pull scope, the detail reads' Lane B arm, project.html through the
island pipeline, the offline write family, the probes, the PARITY flips, the
differential battery + its lane line in the same commit, and the v0.1.97
release at the fully-green checklist.

**Out of scope:** any UI change on the web pages themselves (zero public
JS/CSS/HTML bytes — the wire deltas are additive JSON keys, the `link`
tombstone kind, and the scope name, all invisible to pre-M21 desktops); the
canvas/gallery families (closed); any settings/admin surface (D-06/D-08
stand); the D2 human round (still the owner's own fifteen steps).

## 3. Decisions

- **D-158 (the owner's written approval, the ask-clarify answer):**
  migration 0078 approved — "Approve 0078: additive updated_at +
  COALESCE(created_at) backfills + rule-9 indexes on links and screenshots —
  the 0007/0077 class; recorded in DECISIONS as your written approval, then
  the 0074 deploy ritual to both D1s." The M12/M16 class recorded verbatim.
- **D-159 (the round's slicing, the owner's answer):** M21 = the web
  stamping half only; the desktop mirror half rides M22 behind a start
  prompt — the M16 precedent ("one source half + one desktop pair of
  continuations"). The ninth scope is named `'detail'`, appended LAST.
- Standing laws carried: the re-pin law (island + SYNC_REF move together,
  only at M22); the tombstone-sweep discipline (no sweep seam needed — the
  family's only sweep-less deletes are cascade, covered by the project
  tombstone); append-last scope order; the release-notes carry BOTH
  versions.

## 4. Work items — M21 (one session, five items)

1. **W1 — the audit + this spec** (this doc set; committed to full-port).
2. **W2 — migration 0078** in hibana-source (the file + the battery's
   0006-era-DB upgrade arm if the class needs it — 0077 did not need one;
   the backfill is one statement per table).
3. **W3 — the seams + the ninth scope**: the stamp seams, the links delete
   tombstone seam, `delta.ts`'s SyncScope + `delta-collections.ts`'s three
   collections + `sync.ts`'s doc comment, tombstones.ts needs NO new entity
   (`link` — wait, it does: the links DELETE writes a `'link'` tombstone;
   the entity union gains `'link'`; `screenshot` already exists).
4. **W4 — the M21 battery + the full ladder green** (local).
5. **W5 — the deploy ritual + the release**: bookmark dev + prod → apply
   0078 to both D1s → the read-only verify (columns live, backfill zero
   NULLs, indexes present, tables count, the fold's row counts) → CI green
   on the push → deploy dev + prod → live probes (health {ok, schema 78}
   on both workers; the login arm: ONE attempt, the recorded rotation class
   if 401) → the version bump 0.4.1.75 + the main push → the release lane
   green → the records tail (source: Changelogs row + §1 chain + worklog
   M21; desktop: RECON §54 + the PROGRESS M21 row + the worklog block +
   the M22 NEXT-SESSION-PROMPT).

## 5. M22's checklist (the desktop half — recorded here so the next
session's prompt can point at it)

- [x] The re-pin: `scripts/sync-island.mjs` pin consts + `desktop.yml`
      WEB_REF/WEB_VERSION/SYNC_REF → the M21 source head; the island
      re-synced; the island gate `--check` green at the new pin. (M22,
      2026-12-15: the pin 9a99e187 → 9b12b7e0 / v0.4.1.75, the twins moved
      together, the gate OK over 117 files — the sealed-pin metadata alone
      moved in git.)
- [x] Mirror v12: `schema_v12.go` — `links` + `project_history_log` NEW
      (FK-dropped doctrine), `screenshots` gains the updated_at column (the
      existing kanban whole-set table — the dual-serve finding in the audit's
      §3.5), the wholeSet registry's pinned cols gain the key, the `link`
      tombstone kind wired, the ninth pull scope in pull.go, the drift
      gates, the M21 scenario battery wired. (M22: all landed — the v12
      battery + TestApplyDeltaDetailTombstones + the nine-member scope pin +
      the ladder-growth amendments to the M13/M16/M17 scenario batteries,
      which now prove the nine-scope pull live at the new pin.)
- [x] The reads: the detail payload's Lane B arm (the audit's §2 fold now
      mirror-carried); the degraded consumers flipped. (M22: the JSON arm
      owned + the decision-66 ownership pin flipped in localapi_test.go; the
      PARITY rows themselves move at the embed round, the M17b precedent —
      the htmx fragment arm + the PARITY flips are M22b's.)
- [x] The page: project.html through the island pipeline (the
      reports/gallery shape); the offline writes (links create/patch/delete,
      screenshot caption/resolved/pin/delete; upload rides the media queue).
      (SPLIT, decision 160: the offline writes are DONE in M22 — the links
      family under the 'link' spelling + the screenshot arms standing since
      S17/M18; the PAGE EMBED landed in M22b — c097fc5 the fragment family
      + 9369671 the island embed [119 files @ 9b12b7e0] + THE LANE A LANE
      [the round's own find: the doc had landed WITHOUT the dispatch —
      ProjectDetailMiddleware + laneA.go's /project + /project.html +
      islandDocPaths landed with the probe, RECON §55.5.3]; probe-projectdetail
      13 checks ALL GREEN ×2 — the doc shape + the login + the ONLINE
      fragment + the OFFLINE reload from the mirror + the OFFLINE link write
      + the outbox + the convergence + the FA pass.)
- [x] The probe + the differential battery; the battery joins the
      sync-scenarios lane's localapi -run list in the SAME commit (the
      b9f7ebf/F-7 lesson). (M22: TestM22DifferentialDetail — five arms, green
      ×2, the lane line in the same commit; probe-projectdetail rides M22b
      WITH the page, the M17b precedent.)
- [x] The PARITY flips: row 8 + the family's ONLINE rows (the register's
      18 — exact set re-walked); counts 145/72 → 163/54; the register's
      decision-66 row closes. (M22b: row 8 + the eighteen rows flipped;
      the counts re-tallied by script over the table — OFFLINE 163 · ONLINE
      54, the flip set exactly 18; decision 66's family left the ruled-out
      register — 54 = 10+3+38+1+1+1, zero rows online by accident.)
- [ ] The standing teeth at the change (gofmt = the 34 · vet linux+windows ·
      `go test -race ./...` · the island gate · the secrets scan).
- [ ] The release v0.1.97 through the merge law at the fully-green
      checklist (the notes carry BOTH versions).

## 6. Done-criteria — M21

- [ ] 0078 applied to both D1s ahead of the code; schema 78; the
      read-only verify green (columns live + nullable, backfill zero NULLs,
      indexes present, no other table changed, the fold's row counts
      recorded).
- [ ] The stamps: every links/screenshots mutation site stamps the row;
      the battery proves the round-trip (birth stamp = the moment; PATCH
      moves the stamp past a pre-patch watermark).
- [ ] The tombstone: the links delete writes a `link` tombstone same-tx
      (pre-read-gated); it rides the delta NOT scope-filtered (an
      eight-scope pull sees it too).
- [ ] The scope: `'detail'` serves the three families (allow-listed
      columns, JOIN-scoped, history's created_at watermark); the pre-M21
      eight-scope pull + cursor stays valid verbatim (the battery's
      absent-scope arm).
- [ ] `npm run verify` green (the file/test counts recorded in the
      Changelogs row); every gate green.
- [ ] CI + CD green on the main push; both workers health {ok, schema 78}.
- [ ] The release v0.4.1.75 cut by the release lane; the tag + the GitHub
      Release confirmed.
- [ ] The records tail (source + desktop) + the M22 NEXT-SESSION-PROMPT.

**Exit checks (this session):** the standing teeth re-run at the change
(gofmt = the 34 legacy files exactly · vet linux+windows · `go test -race
./...` on the desktop tree at its unmoved pin — the desktop tree changes
only docs this session · the island gate `--check` · the secrets scan on
every staged diff); C1 after every logical step; C2 at session end; NO
desktop release (zero product bytes on full-port — the release gate is
M22's, only the web v0.4.1.75 fires this round).
