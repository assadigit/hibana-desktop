package store

// schema_v10.go — M16 (the reports/hurdles round, the desktop half of the M16
// source contract): the reports family's MIRROR TABLES — hurdles + backlog_docs,
// the `reports` scope's two delta collections (RECON §48 the round's record;
// the S12+S14 law: the Registry + the pull scope + the drift gates move
// TOGETHER).
//
// THE SERVED SHAPE IS THE CONTRACT: the mirror tables carry EXACTLY the columns
// the server's delta-collections.ts allow-lists serve — never SELECT *'s
// superset:
//
//	hurdles       id, project_id, text, status, sort_order, created_at,
//	              solved_at, updated_at
//	backlog_docs  id, project_id, title, content, created_at, updated_at
//
// Column types/defaults/CHECKs are the server's own DDL verbatim — 0003 (the
// hurdles birth: the per-project blocker checklist) + 0077 (M16's updated_at
// stamp, additive + nullable, appended last exactly as the live D1s carry it
// after their ALTER) / 0033 (the backlog_docs birth: the plan-doc table, born
// stamped):
//
//   - hurdles.status carries 0003's CHECK (status IN ('open','solved')).
//   - hurdles.updated_at is NULLABLE (0077's honest window: rows created
//     between the migration and the code deploy keep NULL until their first
//     post-deploy mutation re-stamps them — the same semantics the v9 mirror
//     already handles for tasks/payments).
//   - backlog_docs.updated_at is NOT NULL (0033 — the family was BORN
//     stamped; its S04 tombstone already rode the delete before this round:
//     the registry entry alone was the family's whole gap).
//
// FK DROPPED, deliberately (the mirrorSchemaV5/V9 doctrine): 0003/0033's
// `REFERENCES projects(id) ON DELETE CASCADE` cannot ride — the mirror is a
// pull-applied cache; integrity is the pull's page semantics (SYNC.md §3) and
// the tombstone phase's own cascade (delta_tombstones' project case sweeps
// the family — the S04 cascade law), not SQLite's insert-time FKs.
//
// No user_id column, by the wire's own design: the rows ride the projects
// JOIN for user scoping SERVER-side (delta-collections.ts, the clients
// precedent) — the served set IS the user's set.
//
// No deleted_at column: both families are hard-DELETE-only (the hurdle
// DELETE + the plan-doc DELETE write their tombstones same-tx — the M16
// seams + 0033's S04 seam).
//
// backlog_doc_revisions is NOT mirrored: the delta collection does not
// serve it (the revisions feed the web's history list — a server-side
// render surface), and the mirror carries only what the wire serves.
//
// The idx_mirror_* indexes are LOCAL-ONLY query-performance additions (the
// localSchemaV2 pattern) — the project_id lookups this round's Lane B reads
// (the reports page's summary/activity/heatmap arms + the projects page's
// signals/progress arms) will query. The server's own idx_hurdles_updated is
// NOT mirrored (mirrorSchemaV1's doctrine: the server's index set is not
// the mirror's).
//
// Additive only (the §14.3 recipe): two fresh tables, nothing else — a warm
// v1–v9 mirror upgrades in place and keeps every existing row.
const reportsMirrorSchemaV10 = `
CREATE TABLE hurdles (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  text TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'solved')),
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  solved_at TEXT,
  updated_at TEXT
);
CREATE INDEX idx_mirror_hurdles_project ON hurdles(project_id);

CREATE TABLE backlog_docs (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  title TEXT NOT NULL,
  content TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_mirror_backlog_docs_project ON backlog_docs(project_id);
`
