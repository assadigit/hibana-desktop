package store

// schema_v15.go — M26/M27 (the dashboard/projects search round, the audit's
// buildable core): the FIVE remaining search virtual tables, MIRRORED. The
// server's own global search (GET /api/search, src/routes/search.ts:34 — the
// command palette's 7-group data arm) spans six FTS5 virtual tables; the
// mirror has carried projects_fts since v8 (the M5 round) and every base
// table since the Tier-3/4 ladder closed (quick_notes S22, backlog_docs v10,
// sadhana_tasks S19, canvas_elements v11, dev_tasks S15). What was missing is
// exactly the five remaining vtables + their trigger trios — added here by
// the M5/v8 recipe VERBATIM:
//
//   - the external-content vtable DDL from the server's own migrations
//     (0040_search_depth.sql for quick_notes_fts / backlog_docs_fts /
//     sadhana_tasks_fts / canvas_elements_fts; 0051 + 0062 for dev_tasks_fts
//     — the same shape both migrations declare);
//   - the ai/ad/au trigger trios from those migrations, verbatim;
//   - the migration-final 'rebuild' command (0051's own canonical form, the
//     v8 projects_fts precedent) so a warm v14 mirror backfills every
//     existing row's index inside the same transaction — the delete-then-
//     insert dance 0040 used cannot run against a populated content table
//     on modern SQLite ('delete' against an index that holds no row errors
//     with SQLITE_CORRUPT_VTAB), and 'rebuild' exists precisely for this
//     first-indexing case.
//
// The same engine on both sides (modernc.org/sqlite — the M5 record's own
// point: never a looser local re-invention), so the local twin reproduces
// the server's own MATCH grammar byte-exact. Every writer path keeps the
// indexes current for free once the vtables exist:
//
//   - the delta pull's row upserts (upsertRowTx's ON CONFLICT DO UPDATE →
//     the au triggers) and tombstone deletes (delta_tombstones.go → the ad
//     triggers);
//   - the local write cores' create/patch/delete (write_quicknotes.go,
//     write_detail_family.go, write_sadhana.go, write_canvas.go,
//     write_devtask.go — the ai/au/ad trios);
//   - the whole-set seams' insertSetRowTx (ON CONFLICT DO NOTHING → ai on
//     fresh rows only, the preserve/replace semantics unchanged).
//
// Soft-deleted rows: 'rebuild' indexes every content row (deleted_at set or
// not), exactly like the v8 projects_fts precedent — the query-time filters
// (n.deleted_at IS NULL, e.deleted = 0, the joins' rule-1 filters) are the
// route's own law and stay in the localapi arm, never the index.
//
// Additive only: five virtual tables + fifteen triggers + five rebuild
// commands, nothing else (the §14.3 recipe; changelogs_fts stays un-mirrored
// — dead server-side, the P2.5 removal).
const searchFtsSchemaV15 = `
CREATE VIRTUAL TABLE quick_notes_fts USING fts5(
  title, content,
  content='quick_notes', content_rowid='rowid'
);
CREATE TRIGGER quick_notes_fts_ai AFTER INSERT ON quick_notes BEGIN
  INSERT INTO quick_notes_fts(rowid, title, content) VALUES (NEW.rowid, NEW.title, NEW.content);
END;
CREATE TRIGGER quick_notes_fts_ad AFTER DELETE ON quick_notes BEGIN
  INSERT INTO quick_notes_fts(quick_notes_fts, rowid, title, content) VALUES ('delete', OLD.rowid, OLD.title, OLD.content);
END;
CREATE TRIGGER quick_notes_fts_au AFTER UPDATE ON quick_notes BEGIN
  INSERT INTO quick_notes_fts(quick_notes_fts, rowid, title, content) VALUES ('delete', OLD.rowid, OLD.title, OLD.content);
  INSERT INTO quick_notes_fts(rowid, title, content) VALUES (NEW.rowid, NEW.title, NEW.content);
END;

CREATE VIRTUAL TABLE backlog_docs_fts USING fts5(
  title, content,
  content='backlog_docs', content_rowid='rowid'
);
CREATE TRIGGER backlog_docs_fts_ai AFTER INSERT ON backlog_docs BEGIN
  INSERT INTO backlog_docs_fts(rowid, title, content) VALUES (NEW.rowid, NEW.title, NEW.content);
END;
CREATE TRIGGER backlog_docs_fts_ad AFTER DELETE ON backlog_docs BEGIN
  INSERT INTO backlog_docs_fts(backlog_docs_fts, rowid, title, content) VALUES ('delete', OLD.rowid, OLD.title, OLD.content);
END;
CREATE TRIGGER backlog_docs_fts_au AFTER UPDATE ON backlog_docs BEGIN
  INSERT INTO backlog_docs_fts(backlog_docs_fts, rowid, title, content) VALUES ('delete', OLD.rowid, OLD.title, OLD.content);
  INSERT INTO backlog_docs_fts(rowid, title, content) VALUES (NEW.rowid, NEW.title, NEW.content);
END;

CREATE VIRTUAL TABLE sadhana_tasks_fts USING fts5(
  title, note,
  content='sadhana_tasks', content_rowid='rowid'
);
CREATE TRIGGER sadhana_tasks_fts_ai AFTER INSERT ON sadhana_tasks BEGIN
  INSERT INTO sadhana_tasks_fts(rowid, title, note) VALUES (NEW.rowid, NEW.title, NEW.note);
END;
CREATE TRIGGER sadhana_tasks_fts_ad AFTER DELETE ON sadhana_tasks BEGIN
  INSERT INTO sadhana_tasks_fts(sadhana_tasks_fts, rowid, title, note) VALUES ('delete', OLD.rowid, OLD.title, OLD.note);
END;
CREATE TRIGGER sadhana_tasks_fts_au AFTER UPDATE ON sadhana_tasks BEGIN
  INSERT INTO sadhana_tasks_fts(sadhana_tasks_fts, rowid, title, note) VALUES ('delete', OLD.rowid, OLD.title, OLD.note);
  INSERT INTO sadhana_tasks_fts(rowid, title, note) VALUES (NEW.rowid, NEW.title, NEW.note);
END;

CREATE VIRTUAL TABLE canvas_elements_fts USING fts5(
  content,
  content='canvas_elements', content_rowid='rowid'
);
CREATE TRIGGER canvas_elements_fts_ai AFTER INSERT ON canvas_elements BEGIN
  INSERT INTO canvas_elements_fts(rowid, content) VALUES (NEW.rowid, NEW.content);
END;
CREATE TRIGGER canvas_elements_fts_ad AFTER DELETE ON canvas_elements BEGIN
  INSERT INTO canvas_elements_fts(canvas_elements_fts, rowid, content) VALUES ('delete', OLD.rowid, OLD.content);
END;
CREATE TRIGGER canvas_elements_fts_au AFTER UPDATE ON canvas_elements BEGIN
  INSERT INTO canvas_elements_fts(canvas_elements_fts, rowid, content) VALUES ('delete', OLD.rowid, OLD.content);
  INSERT INTO canvas_elements_fts(rowid, content) VALUES (NEW.rowid, NEW.content);
END;

CREATE VIRTUAL TABLE dev_tasks_fts USING fts5(
  title, search_tags,
  content='dev_tasks', content_rowid='rowid'
);
CREATE TRIGGER dev_tasks_fts_ai AFTER INSERT ON dev_tasks BEGIN
  INSERT INTO dev_tasks_fts(rowid, title, search_tags) VALUES (NEW.rowid, NEW.title, NEW.search_tags);
END;
CREATE TRIGGER dev_tasks_fts_ad AFTER DELETE ON dev_tasks BEGIN
  INSERT INTO dev_tasks_fts(dev_tasks_fts, rowid, title, search_tags) VALUES ('delete', OLD.rowid, OLD.title, OLD.search_tags);
END;
CREATE TRIGGER dev_tasks_fts_au AFTER UPDATE ON dev_tasks BEGIN
  INSERT INTO dev_tasks_fts(dev_tasks_fts, rowid, title, search_tags) VALUES ('delete', OLD.rowid, OLD.title, OLD.search_tags);
  INSERT INTO dev_tasks_fts(rowid, title, search_tags) VALUES (NEW.rowid, NEW.title, NEW.search_tags);
END;

INSERT INTO quick_notes_fts(quick_notes_fts) VALUES('rebuild');
INSERT INTO backlog_docs_fts(backlog_docs_fts) VALUES('rebuild');
INSERT INTO sadhana_tasks_fts(sadhana_tasks_fts) VALUES('rebuild');
INSERT INTO canvas_elements_fts(canvas_elements_fts) VALUES('rebuild');
INSERT INTO dev_tasks_fts(dev_tasks_fts) VALUES('rebuild');
`
