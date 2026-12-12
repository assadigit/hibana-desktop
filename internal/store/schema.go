// Package store is the Hibana desktop client's local SQLite mirror: the
// cloud-subset cache + offline workspace specified by DATA-MODEL.md §6, plus the
// local-only machinery that lives beside it (outbox, meta, migration bookkeeping,
// and the 7-day deletion-shadow grace table).
//
// Hard rules baked into this package (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §5.2):
//   - The mirror is a CACHE + offline workspace; the CLOUD is the source of truth
//     (GO-DESKTOP-PORT-PLAN.md §4). Nothing in this package talks to the network
//     and nothing here is ever pushed to the cloud.
//   - Pure Go, zero cgo (modernc.org/sqlite), zero Wails imports — the package
//     must build for linux tests AND the Windows cross-build.
//   - Timestamps are TEXT ISO-8601 everywhere and are compared as strings —
//     lexicographic order == chronological order for this format (DATA-MODEL.md
//     §6, mapping notes; the same rule underpins the server's ?since= delta plan,
//     API-AND-SYNC-CONTRACT.md §7d). Write them with nowISO() so every writer in
//     the process produces the same fixed-width shape.
//   - CHECK constraints are reproduced verbatim so local writes fail loudly
//     instead of drifting (DATA-MODEL.md §6, mapping notes).
package store

// mirrorSchemaV1 is the "Cloud-subset mirror" block of DATA-MODEL.md §6, VERBATIM
// (column names, types, defaults and CHECK constraints; whitespace reformatted
// only). It mirrors the verified cloud shapes §2.1-2.8 — the exact SQL the Node
// self-host already runs ("Same SQL as the D1 adapter; only the driver differs",
// src/db/sqlite.ts:6-9), which is the feasibility proof for this driver swap
// (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §5.2).
const mirrorSchemaV1 = `
CREATE TABLE projects (
  id TEXT PRIMARY KEY, user_id TEXT NOT NULL, title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  type TEXT NOT NULL DEFAULT 'personal' CHECK (type IN ('personal','client')),
  status TEXT NOT NULL DEFAULT 'spark' CHECK (status IN
      ('spark','planning','queued','developing','awaiting_dev','operational')),
  sort_order INTEGER NOT NULL DEFAULT 0, latest_note TEXT NOT NULL DEFAULT '',
  progress_percent INTEGER, archived_state TEXT CHECK (archived_state IN ('online','offline')),
  client_name TEXT, due_date TEXT, reminders_enabled INTEGER NOT NULL DEFAULT 0,
  folder_id TEXT, logo_path TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  deleted_at TEXT, pinned_at TEXT, cover_shot_id TEXT
);
CREATE TABLE dev_tasks (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL, title TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'idea' CHECK (status IN ('idea','bug','planned','in_progress','done')),
  priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high','urgent')),
  category_id TEXT, sprint_id TEXT, sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL, done_at TEXT, start_at TEXT, end_at TEXT,
  search_tags TEXT NOT NULL DEFAULT '', updated_at TEXT
);
CREATE TABLE sprints (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL, name TEXT NOT NULL,
  started_at TEXT NOT NULL, ended_at TEXT, created_at TEXT NOT NULL,
  is_draft INTEGER NOT NULL DEFAULT 0, version TEXT, description TEXT
);
CREATE TABLE categories (
  id TEXT PRIMARY KEY, user_id TEXT NOT NULL, name TEXT NOT NULL,
  color_fill TEXT NOT NULL, color_text TEXT NOT NULL,
  is_archived INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL
);
CREATE TABLE tags (
  id TEXT PRIMARY KEY, user_id TEXT NOT NULL, name TEXT NOT NULL,
  color TEXT NOT NULL DEFAULT '#f6d365', usage_count INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL, UNIQUE (user_id, name)
);
CREATE TABLE dev_task_tags (
  task_id TEXT NOT NULL, tag_id TEXT NOT NULL, PRIMARY KEY (task_id, tag_id)
);
CREATE TABLE project_categories (
  project_id TEXT NOT NULL, category_id TEXT NOT NULL, PRIMARY KEY (project_id, category_id)
);
CREATE TABLE project_archives (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL, title TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'done', priority TEXT NOT NULL DEFAULT 'medium',
  category_id TEXT, sprint_id TEXT, done_at TEXT, original_created_at TEXT NOT NULL,
  archived_at TEXT NOT NULL, tags TEXT NOT NULL DEFAULT '[]'
);
CREATE TABLE screenshots (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL, github_path TEXT NOT NULL,
  mime_type TEXT NOT NULL DEFAULT 'image/png', caption TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL, resolved INTEGER NOT NULL DEFAULT 0,
  task_id TEXT, bytes INTEGER NOT NULL DEFAULT 0, filename TEXT
);
`

// mirrorSchemaV3 is the S248 (Phase 9) mirror of the web's migration
// 0065_sprint_deadline_deps.sql — the Sprint/Deadline/Dependency feature pack
// (API-AND-SYNC-CONTRACT.md §12, the contract this mirror consumes). Semantics
// are IDENTICAL to 0065 where the columns exist cloud-side:
//
//   - sprints gain the explicit lifecycle (status TEXT — the service layer +
//     the partial unique index idx_sprints_one_active enforce one-active, never
//     a NOT NULL column: SQLite cannot ADD COLUMN with a non-constant default),
//     emoji, due_at + due_origin_at (the §12.2 origin rules live SERVER-side),
//     and updated_at (the D8 sync field, stamped on every cloud write).
//   - dev_tasks gain the personal deadline pair due_at + due_origin_at.
//   - dev_task_deps links blocker→blocked with both FKs ON DELETE CASCADE, the
//     table-level CHECK blocker<>blocked, and both FK indexes (cycles are a
//     service-layer CTE cloud-side; the mirror only ever full-replaces from the
//     payload, so it inherits the cloud's already-clean edge set).
//   - project_archives gains sprint_name_snapshot (D3: a deleted sprint's
//     history survives as "Sprint: <name> (deleted)").
//
// NO backfill runs here — unlike the cloud's 0065 (which normalized legacy
// is_draft/ended_at data), the mirror never migrates legacy sprint rows: it is
// offline-local and every ReplaceBoard full-replaces the project's rows from
// the live payload, so a fresh column set + the server-computed values simply
// arrive on the next pull (D8: no deltas needed).
//
// MIRROR-ONLY additions beyond 0065 (documented divergence, NOT schema drift —
// the cloud computes these at read time and never stores them): dev_tasks also
// carries the payload's server-computed effective-deadline triple
// effective_due_at / effective_due_source / effective_due_origin_at VERBATIM
// (contract §12.2: spec §18 forbids forking deadline resolution between
// platforms — the desktop stores the computed values and ships ZERO
// deadline-resolution logic of its own).
const mirrorSchemaV3 = `
-- ---- sprints: the explicit lifecycle (0065 / D1) ---------------------------
ALTER TABLE sprints ADD COLUMN status TEXT;
ALTER TABLE sprints ADD COLUMN emoji TEXT;
ALTER TABLE sprints ADD COLUMN due_at TEXT;
ALTER TABLE sprints ADD COLUMN due_origin_at TEXT;
ALTER TABLE sprints ADD COLUMN updated_at TEXT;
-- The one-active invariant at the persistence layer, verbatim from 0065: the
-- payload can never carry two active sprints (the cloud enforces the same
-- index), so this is the fail-loudly belt against a drifted payload.
CREATE UNIQUE INDEX idx_sprints_one_active ON sprints(project_id) WHERE status = 'active';

-- ---- dev_tasks: personal deadlines (0065 / D7) + the payload's computed triple
ALTER TABLE dev_tasks ADD COLUMN due_at TEXT;
ALTER TABLE dev_tasks ADD COLUMN due_origin_at TEXT;
ALTER TABLE dev_tasks ADD COLUMN effective_due_at TEXT;
ALTER TABLE dev_tasks ADD COLUMN effective_due_source TEXT CHECK (effective_due_source IS NULL OR effective_due_source IN ('task','sprint'));
ALTER TABLE dev_tasks ADD COLUMN effective_due_origin_at TEXT;

-- ---- dev_task_deps: task dependencies (0065 / D7) ---------------------------
CREATE TABLE dev_task_deps (
  blocker_task_id TEXT NOT NULL REFERENCES dev_tasks(id) ON DELETE CASCADE,
  blocked_task_id TEXT NOT NULL REFERENCES dev_tasks(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  PRIMARY KEY (blocker_task_id, blocked_task_id),
  CHECK (blocker_task_id <> blocked_task_id)
);
CREATE INDEX idx_dev_task_deps_blocker ON dev_task_deps(blocker_task_id);
CREATE INDEX idx_dev_task_deps_blocked ON dev_task_deps(blocked_task_id);

-- ---- project_archives: the historical sprint label (0065 / D3) ---------------
ALTER TABLE project_archives ADD COLUMN sprint_name_snapshot TEXT;
`

// localSchemaV2 holds the LOCAL-ONLY additions. None of it is ever pushed to the
// cloud; none of it diverges from the §6 column shapes.
const localSchemaV2 = `
-- Local-only sync machinery (never pushed) — DATA-MODEL.md §6.
CREATE TABLE outbox (
  seq INTEGER PRIMARY KEY AUTOINCREMENT, op TEXT NOT NULL, entity TEXT NOT NULL, id TEXT NOT NULL,
  payload TEXT NOT NULL, idempotency_key TEXT, created_at TEXT NOT NULL,
  attempts INTEGER NOT NULL DEFAULT 0, last_error TEXT
);
CREATE TABLE meta (
  key TEXT PRIMARY KEY, value TEXT NOT NULL
);
-- Deletion shadow (pre-tombstone), DATA-MODEL.md §6: tasks that vanished from a
-- pull are treated as deleted but kept as a local grace copy for 7 days
-- (GO-DESKTOP-PORT-PLAN.md §5, "disappeared from pull = deleted"). The cloud
-- schema has no dev_tasks tombstone to mirror yet (API-AND-SYNC-CONTRACT.md §7b,
-- pending M0), so this local table is the bridge. ReplaceBoard purges rows once
-- seen_missing_at is older than 7 days (string compare on ISO-8601 TEXT).
CREATE TABLE local_grace_tasks (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL, title TEXT NOT NULL,
  seen_missing_at TEXT NOT NULL
);
-- Local-only query-performance indexes: plain additions over existing §6
-- columns, never schema drift.
CREATE INDEX idx_mirror_dev_tasks_project ON dev_tasks(project_id);
CREATE INDEX idx_mirror_tags_user ON tags(user_id);
`

// mirrorSchemaV4 is the S250 mirror of the web's migration
// 0066_strategies.sql — the Strategies layer (STRATEGIES-SPEC.md §3, the
// owner's Strategy → Sprint → Task hierarchy). Semantics are IDENTICAL to 0066
// where the columns exist cloud-side:
//
//   - the per-project `strategies` registry: name + description + the REUSED
//     task priority vocabulary + the explicit active|paused|completed lifecycle
//     (NOT NULL here — a fresh table pins its CHECKs, unlike 0065's backfilled
//     sprints.status) + the optional emoji identity + sort_order (future drag).
//   - sprints gains the nullable strategy_id FK (ON DELETE SET NULL — a deleted
//     strategy's sprints survive unassigned, exactly the cloud grammar).
//
// NO backfill runs here (the v3 doctrine): the mirror never migrates legacy
// rows — every ReplaceBoard full-replaces the project's rows from the live
// payload, so the new columns + the registry simply arrive on the next pull.
const mirrorSchemaV4 = `
-- ---- strategies: the tier above sprints (0066 / STRATEGIES-SPEC §3) ---------
CREATE TABLE strategies (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high','urgent')),
  status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','completed')),
  emoji TEXT,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT
);
CREATE INDEX idx_strategies_project ON strategies(project_id);

-- ---- sprints: the optional strategy this sprint serves (0066) ----------------
ALTER TABLE sprints ADD COLUMN strategy_id TEXT REFERENCES strategies(id) ON DELETE SET NULL;
CREATE INDEX idx_sprints_strategy ON sprints(strategy_id);
`

// mirrorSchemaV5 is the S12 mirror of HIBANA-DESKTOP-SPEC.md §8.1 — the four
// offline areas' tables, copied VERBATIM from hibana-source's current
// migrations (columns, types, defaults and CHECK constraints; the spec does
// not restate them because later migrations changed columns — every later
// column-adding migration is folded in at its natural position). The nine
// mirrored tables and their provenance:
//
//	sadhana_tasks            0018 (complete — no later adds)
//	sadhana_tags             0018 (complete)
//	sadhana_updates          0018 (complete)
//	sadhana_recur_history    0018 (complete)
//	sadhana_quadrant_names   0018 + 0025 (subtitle) + 0027 (icon_id, accent_color)
//	quick_notes              0010 + 0017 (project_id) + 0020 (sort_order)
//	                         + 0021 (color) + 0028 (note_date, sticky) + 0038 (done)
//	note_folders             0057 + 0059 (icon)
//	vault_notes              0057 + 0059 (icon, sort_order)
//	spark_folders            0037 + 0056 (icon) + 0063 (color_fill, color_text,
//	                         banner_path)
//
// (sadhana_reminder_logs is server-only — spec §8.1 forbids mirroring it.)
//
// FK DROPPED, deliberately (the mirrorSchemaV1 doctrine): §8.1's verbatim
// mandate covers "columns, types, defaults and CHECK constraints" — not FK
// clauses. The server DDL's REFERENCES users(id) cannot exist (users is never
// mirrored), and the remaining parent FKs (sadhana_tags/updates/recur_history
// → sadhana_tasks, note_folders.parent_id self-FK, vault_notes.folder_id →
// note_folders) would make the delta's set-application order-sensitive (a
// child whose parent lands later in the same page — e.g. a note_folders tree
// ordered by id, not by depth — would violate the FK on insert). The mirror
// is a pull-applied cache: integrity is the pull's whole-set semantics
// (SYNC.md §3), not SQLite's insert-time FKs. sadhana_reminder_logs is
// server-only (spec §8.1) and is not mirrored.
//
// The QUADRANT ORDER'S MIRROR HOME: the user's quadrant order lives on the
// users row (users.sadhana_quadrant_order, migration 0026) and travels
// through the delta's sync_state_markers pseudo-collection (SYNC.md §5:
// {marker: 'sadhana_quadrants', updated_at | null, quadrant_order} — the one
// users-row VALUE the desktop needs; the users table itself is never served).
// The local table sync_state_markers mirrors that served shape exactly
// (marker PK + the order, with migration 0026's DEFAULT '1,3,2,4' verbatim),
// so the S14 pull engine whole-set-replaces the served pseudo-row into it
// and the To-do lane reads the order from it.
//
// OUTBOX V2 (spec §8.1's exact column set: seq, entity, op, entity_id,
// client_id, payload, base_updated_at, attempts, last_error, created_at,
// state) replaces the v1 shape by an in-place rebuild that carries every
// queued v1 row over: id → entity_id, idempotency_key → client_id (the replay
// belt became the client-id mechanism — server idempotent creates), and the
// new base_updated_at (NULL — v1 rows never recorded one) and state
// ('pending' — every v1 row is pending by definition; the state vocabulary's
// drain rules are S13's). Real users hold v4 mirror.db files whose outbox is
// empty (RECON §1.4: "built, drained, never filled"), but the migration
// preserves whatever rows exist — never break a queued mutation.
//
// CONFLICTS ("Needs your attention", spec §5 S6 + §8.4): one row per item
// deleted on the server while edited locally — the local copy lives in
// local_payload so Restore-as-new can re-create it with a fresh id, and the
// resolution columns record the verdict. Unresolved rows (resolved_at NULL)
// are the Sync sheet's list.
//
// MEDIA_CACHE: metadata for cached media bytes (thumbnails + on-demand
// originals; the bytes live as files in the data folder — §9.3), with the
// LRU accounting (bytes + last_used_at) the S25 lane's 500 MB cap evicts on.
//
// SYNC_STATE: the per-scope pull bookkeeping (spec §8.1: "per-collection
// cursor, last server time, last ETag, last success"). "Per-collection" in
// the spec's wording is per-SCOPE in the endpoint's vocabulary (SYNC.md §2:
// the scopes projects, kanban, todo, notes, ideas, clients [M13's sixth]) —
// the cursor is the
// watermark (server_time of the last fully-applied pull; NULL = never
// pulled), kept separate from the last observed server_time so an incomplete
// pull can record what it saw without advancing the applied cursor.
//
// The idx_mirror_* indexes are LOCAL-ONLY query-performance additions (the
// localSchemaV2 pattern: "plain additions over existing columns, never schema
// drift") — the server's own index set is not mirrored (mirrorSchemaV1's
// doctrine).
const mirrorSchemaV5 = `
-- ---- sadhana_tasks (0018) --------------------------------------------------
CREATE TABLE sadhana_tasks (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  quadrant INTEGER NOT NULL CHECK (quadrant IN (1, 2, 3, 4)),
  title TEXT NOT NULL,
  emoji TEXT NOT NULL DEFAULT '📌',
  fuzzy TEXT CHECK (fuzzy IN ('tom', '48h', 'week', 'mon', '3mo', '6mo', 'ny') OR fuzzy IS NULL),
  due_date TEXT,
  due_time TEXT,
  done INTEGER NOT NULL DEFAULT 0,
  deleted_at TEXT,
  pinned INTEGER NOT NULL DEFAULT 0,
  cleared_at TEXT,
  position INTEGER NOT NULL DEFAULT 0,
  progress TEXT NOT NULL DEFAULT 'untouched' CHECK (progress IN ('untouched', 'in_progress', 'on_hold')),
  note TEXT NOT NULL DEFAULT '',
  recurring INTEGER NOT NULL DEFAULT 0,
  recur_type TEXT CHECK (recur_type IN ('daily', 'weekly', 'ndays', 'monthly') OR recur_type IS NULL),
  recur_config TEXT NOT NULL DEFAULT '',
  recur_last TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_mirror_sadhana_quad ON sadhana_tasks(user_id, quadrant, position);
CREATE INDEX idx_mirror_sadhana_board ON sadhana_tasks(user_id, done, deleted_at);

-- ---- sadhana_tags (0018) ---------------------------------------------------
CREATE TABLE sadhana_tags (
  task_id TEXT NOT NULL,
  tag TEXT NOT NULL CHECK (tag IN ('w', 'p', 'sg', 'so', 'h')),
  PRIMARY KEY (task_id, tag)
);

-- ---- sadhana_updates (0018) -------------------------------------------------
CREATE TABLE sadhana_updates (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  text TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX idx_mirror_sadhana_updates_task ON sadhana_updates(task_id);

-- ---- sadhana_recur_history (0018) -------------------------------------------
CREATE TABLE sadhana_recur_history (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  completed_on TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX idx_mirror_sadhana_recur_task ON sadhana_recur_history(task_id);

-- ---- sadhana_quadrant_names (0018 + 0025 + 0027) ---------------------------
CREATE TABLE sadhana_quadrant_names (
  user_id TEXT NOT NULL,
  quadrant INTEGER NOT NULL CHECK (quadrant IN (1, 2, 3, 4)),
  name TEXT NOT NULL,
  subtitle TEXT,
  icon_id TEXT,
  accent_color TEXT,
  PRIMARY KEY (user_id, quadrant)
);

-- ---- the quadrant order's mirror home (SYNC.md §5's pseudo-row) ------------
CREATE TABLE sync_state_markers (
  marker TEXT PRIMARY KEY,
  updated_at TEXT,
  quadrant_order TEXT NOT NULL DEFAULT '1,3,2,4'
);

-- ---- quick_notes (0010 + 0017 + 0020 + 0021 + 0028 + 0038) ------------------
CREATE TABLE quick_notes (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('note', 'list')),
  title TEXT NOT NULL DEFAULT '',
  content TEXT NOT NULL DEFAULT '',
  deleted_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  project_id TEXT,
  sort_order INTEGER NOT NULL DEFAULT 0,
  color TEXT NOT NULL DEFAULT 'yellow',
  note_date TEXT,
  sticky INTEGER NOT NULL DEFAULT 0,
  done INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_mirror_quick_notes_user ON quick_notes(user_id, updated_at);
CREATE INDEX idx_mirror_quick_notes_date ON quick_notes(user_id, note_date);

-- ---- note_folders (0057 + 0059) ---------------------------------------------
CREATE TABLE note_folders (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  parent_id TEXT,
  name TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  icon TEXT
);
CREATE INDEX idx_mirror_note_folders_user ON note_folders(user_id, parent_id);

-- ---- vault_notes (0057 + 0059) ----------------------------------------------
CREATE TABLE vault_notes (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  folder_id TEXT,
  title TEXT NOT NULL DEFAULT '',
  content TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '',
  starred INTEGER NOT NULL DEFAULT 0,
  deleted_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  icon TEXT,
  sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_mirror_vault_notes_user ON vault_notes(user_id, deleted_at, updated_at);

-- ---- spark_folders (0037 + 0056 + 0063) --------------------------------------
CREATE TABLE spark_folders (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  name TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  icon TEXT DEFAULT NULL,
  color_fill TEXT,
  color_text TEXT,
  banner_path TEXT
);
CREATE INDEX idx_mirror_spark_folders_user ON spark_folders(user_id);
CREATE INDEX idx_mirror_projects_folder ON projects(folder_id);

-- ---- outbox v2 (spec §8.1's column set) — in-place, data-preserving ---------
ALTER TABLE outbox RENAME TO outbox_v1;
CREATE TABLE outbox (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL,
  op TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  client_id TEXT,
  payload TEXT NOT NULL,
  base_updated_at TEXT,
  attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending'
);
INSERT INTO outbox (seq, entity, op, entity_id, client_id, payload, base_updated_at, attempts, last_error, created_at, state)
  SELECT seq, entity, op, id, idempotency_key, payload, NULL, attempts, last_error, created_at, 'pending'
  FROM outbox_v1;
DROP TABLE outbox_v1;

-- ---- conflicts — "Needs your attention" (spec §5 S6 + §8.4) -----------------
CREATE TABLE conflicts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  reason TEXT NOT NULL,
  local_payload TEXT NOT NULL,
  base_updated_at TEXT,
  detected_at TEXT NOT NULL,
  resolved_at TEXT,
  resolution TEXT
);

-- ---- media_cache — thumbnails + on-demand originals (S25's LRU cap) ---------
CREATE TABLE media_cache (
  key TEXT PRIMARY KEY,
  path TEXT NOT NULL,
  bytes INTEGER NOT NULL,
  mime_type TEXT NOT NULL DEFAULT '',
  last_used_at TEXT NOT NULL
);

-- ---- sync_state — per-scope pull bookkeeping (SYNC.md §3) --------------------
CREATE TABLE sync_state (
  scope TEXT PRIMARY KEY,
  cursor TEXT,
  last_server_time TEXT,
  last_etag TEXT,
  last_success_at TEXT
);
`

// mirrorSchemaV6 is the S14 addition the delta pull needs: the project_tags
// mirror home. SYNC.md §2 serves project_tags as a KANBAN-scope whole-table
// family (decision 26: the port's local-first Lane B must rebuild GET
// /api/projects' inline tags:[...] shape OFFLINE — the attach/detach stamp
// says only WHEN a project's tags moved, this link set says WHAT they are),
// and the S12 mirror never had the table (the v4-era switcher re-read tags
// live through the bridge, so no local home existed). The pull engine applies
// the served whole set here; the shape follows the server's link table
// (project_id + tag_id, composite PK) with FKs dropped per the decision-48
// doctrine (link tables are whole-set replaced — integrity is the set's
// semantics, not insert-time FKs; a replace in one transaction with
// defer_foreign_keys ON would also be order-sensitive against projects rows
// arriving in the same page).
//
// This is the ONLY v6 change — additive, forward-only, no rebuild of any
// existing table (the §14.3 recipe: a real v5 file migrates by one CREATE).
const mirrorSchemaV6 = `
CREATE TABLE project_tags (
  project_id TEXT NOT NULL,
  tag_id TEXT NOT NULL,
  PRIMARY KEY (project_id, tag_id)
);
CREATE INDEX idx_mirror_project_tags_tag ON project_tags(tag_id);
`
