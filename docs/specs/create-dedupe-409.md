> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# SPEC — The create-dedupe 409 round (the non-idempotent create class closes; the owner's four-part order, part A)

**Status: OPEN — the owner's own order at the standing-state prompt (2026-12-15):
"Do all of them one by one" — A first, split across sessions per the session-size
law. The evidence base is `docs/audits/2026-12-15-create-dedupe-audit.md`; the
design decisions are D-161/D-162 in PROGRESS.**

---

## 1. Goal

Close the recorded transport-unknown duplicate risk of the detail family's
creates (SYNC.md's M22b note: "the web's own dedupe surface — a 409 on a
client-known id — is the future shared-feature round") by extending the S05
idempotent-create contract (spec §8.2.2) to the three routes the audit maps:
the two server-minted creates gain the optional client id + the guard, and
the unguarded client-id create (links) gains the guard alone. The web half
lands this session (M23); the desktop consumption half (M24) re-pins, adds the
backlog-doc payload id, mirrors the guard arms at the localapi, and proves
byte-parity through the differential battery — the shared-feature law's
own order.

## 2. The contract (per route, the S05 law verbatim)

For each of the three creates, with `id` a valid UUID in the body:

- **'mine'** (the id already exists, the caller's own row): **200** with the
  SAME body shape the fresh create returned, plus `duplicate: true`.
- **'foreign'** (the id exists, another user's row): **409 `id_conflict`**
  — the ownership-failure class; never confirms existence.
- **'absent'**: the create proceeds with the client id CANONICAL (the row's
  own id — the AGENTS rule-2 class); **absent id → behavior byte-identical**
  to today (the web UI sends none).

Route specifics:

1. **POST `/api/projects/:projectId/hurdles`** — the multi-line composer
   keeps its no-id grammar verbatim (up to 50 lines, server-minted). An
   id-bearing create must be SINGLE-LINE (one op, one row, one id — the
   desktop queues per-line ops so it always is); `id` + multi-line text →
   400 `invalid_input` (D-162). 'mine' → 200 `{ok, id, ids:[id],
   duplicate:true}` (the fresh 201's body shape + the flag).
2. **POST `/api/projects/:projectId/backlog/docs`** — `createBacklogDocSchema`
   gains `id: uuidSchema.optional()`; the guard; 'mine' → 200 `{ok, id,
   duplicate:true}`.
3. **POST `/api/projects/:projectId/links`** — the grammar already carries
   `id` + `body.id ?? uuid()`; the guard alone is added: 'mine' → 200
   `{ok, id, duplicate:true}`, 'foreign' → 409 (D-161: the links replay-500
   is the same class in its stuck-badge form — closed in the same beat).

The htmx arms: a 'mine' replay answers the fresh create's own htmx shape
(the re-render/fragment/toast, 200 not 201) — the desktop drains JSON, and
no web form sends ids, so the arm is the honest belt-and-braces.

## 3. In scope (M23 — the web half, this session)

- The three routes above in `hibana-source` (Zod schemas + guards + tests).
- The battery: a new vitest file in the `client-ids-stamps-s05.test.ts`
  harness shape (both adapters; replay 200 same body; foreign 409; absent
  id unchanged; the hurdles single-line grammar; the replay creates NO
  second row, NO second project stamp).
- Version `0.4.1.76` riding the code commit (the M17/M21 shape), tag +
  release; the full verify ladder; deploy + live probes (C3).
- The records tails (source Changelogs §1 + worklog; the desktop PROGRESS
  row + RECON + SYNC note + NEXT-SESSION-PROMPT for M24).

## 4. Out of scope

- The desktop consumption (M24): the re-pin to this round's ref, the
  backlog-doc create payload's `id` key, the localapi guard arms (the
  byte-parity 'mine'/'foreign' answers), the differential + probe arms, the
  desktop release. No desktop product bytes this session.
- Any UI change, any migration, any sync-protocol change (the row simply
  carries the client's id as canonical — the Canvas/quick-add class).
- The MCP tool surfaces (they never send ids — the audit's own note).

## 5. Done criteria

- [ ] The battery green both adapters, run in the `npm run verify` ladder
      (tsc · eslint · vitest · prod build · portability · fn-shape ·
      boundaries) — zero public bytes.
- [ ] CI + CD + the release lane green at the pushed head; `v0.4.1.76`
      tagged + published; both workers health green; the live unauth probe
      answers 401 on the routes (route-live proof); the login arm's 401
      recorded as the rotation class if it still holds (ONE attempt).
- [ ] The M23 records tails in both repos; the M24 start prompt written.
