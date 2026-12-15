> Agents: read AGENTS.md in the repo root first, and follow it for this whole task.

# AUDIT — The non-idempotent create dedupe (the 409-on-client-id round, the M22b note's named "future shared-feature round")

**Written:** 2026-12-15, session M23 (the owner's own four-part order: A the dedupe
→ B the canvasPromos fix → C the settings family → D the notifications page —
run one by one, split across sessions per the session-size law). **Read at:**
hibana-desktop full-port `95b1482` (the M22b records tail) + hibana-source main
`9b12b7e0` (the island pin = v0.4.1.75). **Question:** what does closing the
recorded transport-unknown duplicate risk of the detail family's creates
actually require on the web, and what does the desktop then consume?

The answer in one line: **the S05 idempotent-create contract (spec §8.2.2, the
`idempotencyVerdict` service) simply extends to the three detail-family
creates — the two server-minted routes (hurdles, backlog docs) gain the
optional client id + the guard, and the one route that already accepts a
client id but rides unguarded (links) gains the guard alone; code-only, zero
public bytes, no migration.**

## §1 The three routes at the pin 9b12b7e0

All facts read from the source tree at the pin:

| Route | Site | Id grammar today | Replay of a client id today |
|---|---|---|---|
| POST `/api/projects/:projectId/hurdles` | `src/routes/core/hurdles.ts:43` | `createHurdleSchema` already declares `id: uuidSchema.optional()` — **the route IGNORES it** and mints `uuid()` per line (up to 50) | the id is schema-legal but dead weight: the server mints a SECOND row (the visible duplicate) |
| POST `/api/projects/:projectId/backlog/docs` | `src/routes/devboard/misc.ts:92` | `createBacklogDocSchema` has NO id at all (`title` + `content`) — the route mints `uuid()` | same: a replayed create mints a second doc |
| POST `/api/projects/:projectId/links` | `src/routes/core/links.ts:40` | `createLinkSchema` HAS `id: uuidSchema.optional()` and the route uses `body.id ?? uuid()` — **but no guard** | the PK constraint rejects the second row → **500**, not a duplicate: the outbox retries into the same wall and dead-letters after 5 (the badge never clears) |

The note POST (`projects/index.ts:1008`) is an idempotent UPDATE (`latest_note`
on the projects row) — not in the class. The logo PUT rides the media queue's
own id-window ordering law — out of scope by design.

## §2 The S05 guard already exists (§8.2.2, session S05)

`src/services/sync/idempotency.ts` — `idempotencyVerdict(db, table, id, userId, scope)`:
**'mine'** → the create answers 200 with the SAME body shape the fresh create
returned (the offline outbox replay); **'foreign'** → 409 `id_conflict` (the
ownership-failure class — never confirms existence); **'absent'** → the create
proceeds exactly as before, the client id canonical. Project-scoped tables use
the `'project'` scope (the projects JOIN) — `hurdles`, `backlog_docs` and
`links` are all `project_id` tables, the `dev_tasks`/`sprints` shape verbatim.
Twelve create routes already carry the guard; the detail family's three are
the record's own gap.

## §3 The desktop at v0.1.97 (what consumes this)

- `CreateHurdles` (`write_detail_family.go:71`): mints per line (or takes the
  caller's), queues ONE `hurdle.create` op PER LINE — **the payload already
  carries `{id, project_id, text}`**; the drained body is already what the
  fixed route wants.
- `CreateBacklogDoc` (`:360`): mints + queues `backlog_doc.create` with
  `{title, content, project_id}` — **no id in the payload**: the one
  desktop-side seam the consumption round adds.
- The drain (`internal/sync/outbox.go`): 2xx → drop + `retargetClientBorn`
  (a no-op when the body's id == the op's `EntityID` — which the client-id
  contract makes the norm); 409 → drop + surface (already the recorded
  shape); transport-unknown → hold + replay (the risk's own window).
- `retargetClientBorn` stays as belt-and-braces: with the server honoring
  the payload id, the 2xx body's id equals the client's and the rename is a
  no-op; the server-minted path (a payload without an id) still reconciles.

## §4 The risk being closed (both forms)

A transport-unknown first attempt (the request landed, the response was
lost) replays after the backoff. Hurdles/backlog docs: the server mints a
second row — a visible, user-deletable duplicate, never silent data loss
(the M22b note's own words). Links: the PK rejects the replay with a 500 —
no duplicate, but the op dead-letters after 5 attempts and the "unsynced"
badge never clears. The guard closes both: 'mine' → 200 same-body (the
replay is a success), 'foreign' → 409 (the named conflict).

## §5 Verdict

The M21 shape verbatim, minus the migration: code-only server change, zero
public JS/CSS/HTML bytes, the wire deltas are the additive optional `id`
keys and the new 200-duplicate/409 arms — invisible to every pre-round
client (the web UI never sends ids on these routes; absent id → behavior
byte-identical). Web-first this session; the desktop consumption (the
backlog-doc payload id + the localapi guard arms for byte-parity + the
differential arm + the probe arm) is the next session's own package behind
a start prompt.
