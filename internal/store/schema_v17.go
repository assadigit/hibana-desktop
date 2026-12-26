package store

// schema_v17.go — S08 Session A' (the owner's five orders, the desktop half
// of the round): migration 17 — the projects status CHECK gains the Archived
// stage. The web's migration 0080 (e6ca8eed, v0.4.1.95) rebuilt the projects
// table's CHECK to ('spark','planning','queued','developing','awaiting_dev',
// 'operational','archived') via the 0031/0060 rebuild recipe; this is the
// mirror's own execution of the SAME recipe (the mediaQueueSchemaV13
// precedent's 12-step shape: new table + copy + drop + rename, inside the
// migration's own transaction):
//
//   - the CHECK is the ONLY projects change — every column, default, and the
//     mirror's own 21-column shape (incl. the v16 last_checked_at tail) is
//     v16's own verbatim;
//   - the copy-back is ZERO-row-mapping: every existing row keeps its exact
//     stage (the stage is born EMPTY at ship — 0 archived rows exist
//     anywhere; moving a project to Archived later is a normal stage set
//     through the same dropdown);
//   - THE CASCADE GUARD (the one place the mirror's recipe MUST out-do the
//     web's): the web's 0080 wraps its DROP in PRAGMA foreign_keys=OFF — a
//     no-op inside this runner's transaction ("foreign key constraint
//     enforcement may only be toggled outside a transaction"), and the
//     mirror's strategies table carries a REAL FK (project_id REFERENCES
//     projects ON DELETE CASCADE) + sprints' strategy_id SET-NULL — so the
//     DROP's implicit DELETE FROM projects would CASCADE-delete every
//     strategies row and NULL every sprints.strategy_id the stash would
//     never restore. The mirror's guard: BOTH affected tables are stashed
//     aside BEFORE the drop and copied back AFTER the rebuild (the same
//     stash-and-restore the projects rows themselves ride) — the whole
//     affected chain survives verbatim inside the one transaction.
//   - the projects indexes + the projects_fts triggers are recreated
//     exactly as the v1/v5/v8 DDL declared them (DROP TABLE drops a
//     table's own triggers — the three FTS guards re-land verbatim), and
//     the external-content FTS index is REBUILT from the content table
//     afterwards so search parity survives the rowid remap.
//
// The two-tier model is UNTOUCHED: the Archived STAGE (this CHECK's new
// value — the visible clue: the dashboard's 6th box + the projects-page
// group) is a SEPARATE tier from the archived_state cold storage
// ('online'/'offline', the Archive page, MCP archive/unarchive/revive —
// never touched by stage moves).
//
// users.dash_show_checkin (the web 0080's F5 half) has NO mirror twin: the
// users table itself is never served (the scope registry's law) — the
// toggle's desktop truth is the settings_overview chrome cache + the
// settings.prefs_pending seat (localapi/settings.go's cachedPrefs — the
// same composed truth serveSettingsGet serves).
const archivedStageSchemaV17 = `
CREATE TABLE projects_v17 (
  id TEXT PRIMARY KEY, user_id TEXT NOT NULL, title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  type TEXT NOT NULL DEFAULT 'personal' CHECK (type IN ('personal','client')),
  status TEXT NOT NULL DEFAULT 'spark' CHECK (status IN ('spark','planning','queued','developing','awaiting_dev','operational','archived')),
  sort_order INTEGER NOT NULL DEFAULT 0, latest_note TEXT NOT NULL DEFAULT '',
  progress_percent INTEGER, archived_state TEXT CHECK (archived_state IN ('online','offline')),
  client_name TEXT, due_date TEXT, reminders_enabled INTEGER NOT NULL DEFAULT 0,
  folder_id TEXT, logo_path TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  deleted_at TEXT, pinned_at TEXT, cover_shot_id TEXT, last_checked_at TEXT
);
CREATE TABLE strategies_mig AS SELECT * FROM strategies;
CREATE TABLE sprints_mig AS SELECT * FROM sprints;
INSERT INTO projects_v17 (id, user_id, title, description, type, status, sort_order, latest_note,
    progress_percent, archived_state, client_name, due_date, reminders_enabled,
    folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id, last_checked_at)
  SELECT id, user_id, title, description, type, status, sort_order, latest_note,
    progress_percent, archived_state, client_name, due_date, reminders_enabled,
    folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id, last_checked_at
  FROM projects;
DROP TABLE projects;
ALTER TABLE projects_v17 RENAME TO projects;
DELETE FROM strategies;
INSERT INTO strategies SELECT * FROM strategies_mig;
DELETE FROM sprints;
INSERT INTO sprints SELECT * FROM sprints_mig;
DROP TABLE strategies_mig;
DROP TABLE sprints_mig;
CREATE INDEX idx_mirror_projects_folder ON projects(folder_id);
CREATE TRIGGER projects_fts_ai AFTER INSERT ON projects BEGIN
  INSERT INTO projects_fts(rowid, title, description, latest_note)
  VALUES (NEW.rowid, NEW.title, NEW.description, NEW.latest_note);
END;
CREATE TRIGGER projects_fts_ad AFTER DELETE ON projects BEGIN
  INSERT INTO projects_fts(projects_fts, rowid, title, description, latest_note)
  VALUES ('delete', OLD.rowid, OLD.title, OLD.description, OLD.latest_note);
END;
CREATE TRIGGER projects_fts_au AFTER UPDATE ON projects BEGIN
  INSERT INTO projects_fts(projects_fts, rowid, title, description, latest_note)
  VALUES ('delete', OLD.rowid, OLD.title, OLD.description, OLD.latest_note);
  INSERT INTO projects_fts(rowid, title, description, latest_note)
  VALUES (NEW.rowid, NEW.title, NEW.description, NEW.latest_note);
END;
INSERT INTO projects_fts(projects_fts) VALUES ('rebuild');
`
