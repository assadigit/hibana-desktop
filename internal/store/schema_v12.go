package store

// schema_v12.go — M22 (the mirror-v12 round's desktop half, the recorded
// continuation of M21's web contract): the project-detail family's fold
// joins the mirror — links + project_history_log as NEW tables, and the
// existing kanban whole-set screenshots table gains the 0078 stamp column
// (docs/audits/2026-12-15-mirror-v12-audit.md §1 + the dual-serve finding
// §3.5; the S12+S14 law: the Registry + the pull scope + the drift gates
// move TOGETHER).
//
// THE SERVED SHAPE IS THE CONTRACT: the mirror tables carry EXACTLY the
// columns the server's delta-collections.ts allow-lists serve — never
// SELECT *'s superset:
//
//	links                id, project_id, label, url, created_at,
//	                     updated_at
//	screenshots (delta)  id, project_id, github_path, mime_type,
//	                     caption, resolved, task_id, bytes, filename,
//	                     created_at, updated_at
//	project_history_log  id, project_id, note, actor, created_at,
//	                     updated_at (created_at aliased on the wire —
//	                     the born-stamped family's watermark)
//
// Column types/defaults/CHECKs are the server's own DDL verbatim — 0003
// (the links birth: the project link list) + 0002 (the history birth:
// the append-only journal) + 0071 (the actor column) + 0078 (M21's
// updated_at stamps on links + screenshots — additive + nullable,
// appended last exactly as the live D1s carry it after their ALTER):
//
//   - links.updated_at is NULLABLE (0078's honest window — the same
//     semantics the v9/v10 mirrors already handle for tasks/payments/
//     hurdles).
//   - screenshots.updated_at is NULLABLE and lands as an ALTER TABLE on
//     the EXISTING v1-era table (the dual-serve finding: the table has
//     ridden the kanban whole set since S15 — this round's column add is
//     the only table change it needs; the wholeSet registry's pinned cols
//     gain the key in dao_delta.go so the kanban whole refresh and the
//     detail delta agree on the row's LWW key).
//   - project_history_log.updated_at stores the wire's ALIASED stamp
//     (h.created_at AS updated_at — the family is born-stamped append-
//     only [INSERT-only at every site, the M17 canvas class, code-only]:
//     created_at IS the delta watermark, and the mirror keeps its own
//     column so localRowStamp's default arm reads the row's moment
//     exactly as the wire serves it).
//
// FK DROPPED, deliberately (the mirrorSchemaV5/V9/V10 doctrine): 0002/
// 0003's `REFERENCES projects(id) ON DELETE CASCADE` cannot ride — the
// mirror is a pull-applied cache; integrity is the pull's page semantics
// (SYNC.md §3) and the tombstone phase's own cascade (delta_tombstones'
// project case sweeps the family — the S04 cascade law), not SQLite's
// insert-time FKs.
//
// No user_id column, by the wire's own design: the rows ride the projects
// JOIN for user scoping SERVER-side (delta-collections.ts, the hurdles/
// backlog_docs precedent) — the served set IS the user's set.
//
// No deleted_at column: the family is hard-DELETE-only (links' one
// explicit DELETE writes its 'link' tombstone same-tx — M21's seam; the
// two screenshot delete arms already write the S25-era 'screenshot'
// entity; history has no explicit delete at all — the cascade rides the
// project tombstone).
//
// The idx_mirror_* indexes are LOCAL-ONLY query-performance additions
// (the localSchemaV2 pattern) — the project_id lookups this round's Lane
// B read (the detail payload's links/history arms) will query. The
// server's own idx_links_updated / idx_screenshots_updated are NOT
// mirrored (mirrorSchemaV1's doctrine: the server's index set is not the
// mirror's; the mirror never filters by the stamp column — the delta
// pages arrive pre-filtered).
//
// Additive only (the §14.3 recipe): two fresh tables + one column add on
// an existing table, nothing else — a warm v1–v11 mirror upgrades in
// place and keeps every existing row (the screenshots rows' updated_at
// reads NULL until the next kanban whole-set replace re-lands them with
// their stamps — the M16 class' honest window).
const detailMirrorSchemaV12 = `
CREATE TABLE links (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  label TEXT NOT NULL,
  url TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT
);
CREATE INDEX idx_mirror_links_project ON links(project_id);

-- The screenshots column ADD (0078, the dual-serve finding's desktop half):
-- the existing kanban whole-set table gains the stamp column so BOTH serves
-- (the kanban whole refresh + the detail delta) agree on the row's LWW key.
ALTER TABLE screenshots ADD COLUMN updated_at TEXT;

CREATE TABLE project_history_log (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  note TEXT NOT NULL,
  created_at TEXT NOT NULL,
  actor TEXT,
  updated_at TEXT
);
CREATE INDEX idx_mirror_history_project ON project_history_log(project_id);
`
