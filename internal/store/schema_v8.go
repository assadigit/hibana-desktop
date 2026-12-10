package store

// schema_v8.go — M5 (offline-1to1 Phase 2, G3/D-03): the projects search index,
// MIRRORED. The server's own search runs through an FTS5 virtual table
// (hibana-source migrations/0004_media_fts.sql):
//
//	CREATE VIRTUAL TABLE projects_fts USING fts5(title, description,
//	  latest_note, content='projects', content_rowid='rowid');
//
// …kept current by three triggers (ai/ad/au — 0004's own SQL, verbatim below).
// GET /api/projects?q=… (the VALID-q JSON arm) rode Lane C until M5 — offline
// it answered the honest 503 while the mirror already held every column the
// index spans. The local twin reproduces the server's index EXACTLY so the
// offline fallback answers with the web's OWN search semantics (the FTS5
// phrase match, the unicode61 tokenizer — the same engine, the same DDL,
// never a looser local re-invention; the differential battery proves the
// parity against the real server on every CI run).
//
// Why a schema mirror and not a per-query Go re-implementation: the arm's
// contract is the server's own MATCH grammar ('"q"' with the inner quotes
// doubled — a PHRASE query over the three indexed columns). Re-implementing
// FTS5 tokenization in Go would be exactly the "looser local re-invention"
// the M5 handoff forbids; SQLite's FTS5 is already in the driver
// (modernc.org/sqlite v1.34.5 — the same engine the server's D1/localnode
// runs), so the DDL + triggers ride verbatim and every writer path keeps the
// index current for free:
//
//   - the delta pull's row upserts (ON CONFLICT DO UPDATE → the au trigger)
//     and the tombstone deletes (the ad trigger);
//   - the local write cores' project create/patch/delete (ai/au/ad);
//   - the whole-set seam's preserve/replace paths (the same row shapes).
//
// The migration ends with the 'rebuild' command — the external-content
// table's own canonical (re)build from the content table — so an existing
// v1–v7 warm mirror is backfilled in the same transaction that creates the
// vtable; a fresh mirror rebuilds from an empty projects table (a no-op).
// Additive only: one virtual table + three triggers, nothing else (the
// §14.3 recipe; changelogs_fts is NOT mirrored — the changelogs table is not
// in the mirror's scope and no local arm reads it).
const projectsFtsSchemaV8 = `
CREATE VIRTUAL TABLE projects_fts USING fts5(title, description, latest_note, content='projects', content_rowid='rowid');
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
