package store

// schema_v13.go — M22b (the mirror-v12 round's desktop half, part 2: the
// page embed): migration 13 — the media queue's LOGO kind. The project
// logo's offline PUT (index.ts:1043, the banner-PUT class) rides the S25
// media queue, but v7's media_queue carries a CHECK (kind IN
// ('screenshot','banner')) — SQLite cannot ALTER a CHECK, so the table is
// REBUILT with the one-kind-wider list (the standard 12-step recipe the
// platform itself prescribes: new table + copy + drop + rename, inside the
// migration's own transaction). Every column, index, and default is v7's
// own verbatim — the ONLY change is the CHECK's list ('logo' appended).

// mediaQueueSchemaV13 is migration 13 (the logo kind — additive to the
// CHECK list alone; every queue row survives the rebuild verbatim).
const mediaQueueSchemaV13 = `
CREATE TABLE media_queue_v13 (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,     -- FIFO key (the outbox's own grammar)
  kind TEXT NOT NULL CHECK (kind IN ('screenshot','banner','logo')), -- the route family: POST /api/projects/:id/screenshots | PUT /api/projects/sparks/folders/:id/banner | PUT /api/projects/:id/logo (M22b — the logo's own queue lane)
  target_id TEXT NOT NULL,                  -- the project (screenshot|logo) or folder (banner) id
  body TEXT NOT NULL,                       -- the validated request body JSON (the server's own grammar, checked at enqueue)
  file_path TEXT NOT NULL,                  -- the bytes' path under the data folder's media dir (queue/… — the drain's payload)
  file_bytes INTEGER NOT NULL DEFAULT 0,    -- the accounted size (the 500 MB cap counts queue bytes too)
  attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending'     -- pending | inflight | dead (the outbox's vocabulary)
);
INSERT INTO media_queue_v13 (seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state)
  SELECT seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state FROM media_queue;
DROP TABLE media_queue;
ALTER TABLE media_queue_v13 RENAME TO media_queue;
CREATE INDEX idx_media_queue_state ON media_queue(state);
`
