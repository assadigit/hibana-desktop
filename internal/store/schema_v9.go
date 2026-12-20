package store

// schema_v9.go — M13 (the Tier-3 clients round, part 2): the client-work family's
// MIRROR TABLES — tasks + payments, the `clients` scope's two delta collections
// (RECON §39.2's measured facts + §44 the round-1 record; decision 149c's
// deferred consumption, landing here per the S12+S14 law).
//
// THE SERVED SHAPE IS THE CONTRACT: the mirror tables carry EXACTLY the columns
// the server's delta-collections.ts allow-lists serve — never SELECT *'s
// superset:
//
//	tasks     id, project_id, title, done, due_date, created_at,
//	          completed_at, updated_at
//	payments  id, project_id, label, amount, currency, status, paid_at,
//	          created_at, updated_at
//
// Column types/defaults/CHECKs are the server's own DDL verbatim — 0006 (the
// family's creation migration) + 0007 (M12's updated_at stamp, additive +
// nullable, appended last exactly as the live D1s carry it after their ALTER):
//
//   - tasks.done is a 0/1 SQLite boolean (0006); tasks has no CHECKs.
//   - payments.status carries 0006's CHECK (status IN ('pending','paid')).
//   - payments.created_at KEEPS its 0006 SQL-default clock
//     (strftime('%Y-%m-%dT%H:%M:%fZ','now')) — RECON §44.2: store what is
//     served, never fabricate. The pull always supplies the column explicitly
//     so the default never fires locally; it rides verbatim anyway (the v5
//     "columns, types, defaults and CHECK constraints" doctrine).
//   - updated_at is NULLABLE (0007's honest window: rows created between the
//     migration and the code deploy keep NULL until their first post-deploy
//     mutation re-stamps them — the localRowPartsTx COALESCE reads "" and a
//     tombstone wins, exactly the 0061-era semantics the sequencer already
//     handles for dev_tasks).
//
// FK DROPPED, deliberately (the mirrorSchemaV1/V5 doctrine): 0006's
// `REFERENCES projects(id) ON DELETE CASCADE` cannot ride — the mirror is a
// pull-applied cache; integrity is the pull's page semantics (SYNC.md §3) and
// the tombstone phase's own cascade (delta_tombstones' project case sweeps
// the family — the S04 cascade law), not SQLite's insert-time FKs. A page
// whose tasks arrive before their project row (the upsert walk is parent-first
// TODAY, but the served page order is the server's, not ours) must never
// bounce on a FK.
//
// No user_id column, by the wire's own design: the client rows ride the
// projects JOIN for user scoping SERVER-side (delta-collections.ts, the
// dev_tasks precedent) — the desktop's pull never re-implements scoping; the
// served set IS the user's set (the M13 brief's watch-out (f)).
//
// No deleted_at column: the family is hard-DELETE-only (module.ts's two
// DELETE routes write their tombstones same-tx — RECON §44.2); soft-deleted
// rows do not exist in this family, so the mirror's trash machinery
// (softDeleteTables / ageTrashTx) correctly does not include these tables.
//
// The idx_mirror_* indexes are LOCAL-ONLY query-performance additions (the
// localSchemaV2 pattern: "plain additions over existing columns, never schema
// drift") — the project_id lookups rung 3's Lane B reads (the clients page
// fragment) will query. The server's own idx_tasks_updated / idx_payments_updated
// are NOT mirrored (mirrorSchemaV1's doctrine: the server's index set is not
// the mirror's).
//
// Additive only (the §14.3 recipe): two fresh tables, nothing else — a warm
// v1–v8 mirror upgrades in place and keeps every existing row.
const clientsMirrorSchemaV9 = `
CREATE TABLE tasks (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  title TEXT NOT NULL,
  done INTEGER NOT NULL DEFAULT 0,
  due_date TEXT,
  created_at TEXT NOT NULL,
  completed_at TEXT,
  updated_at TEXT
);
CREATE INDEX idx_mirror_tasks_project ON tasks(project_id);

CREATE TABLE payments (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  label TEXT NOT NULL,
  amount REAL NOT NULL DEFAULT 0,
  currency TEXT NOT NULL DEFAULT 'USD',
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid')),
  paid_at TEXT,
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  updated_at TEXT
);
CREATE INDEX idx_mirror_payments_project ON payments(project_id);
`
