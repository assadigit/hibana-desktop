package store

// schema_v14.go — M25b (the D-06 settings family's desktop data half): migration
// 14 — the media queue's AVATAR kind. The profile picture's offline PUT
// (settings.ts:211, the logo/banner-PUT class) rides the S25 media queue, but
// v13's media_queue carries a CHECK (kind IN ('screenshot','banner','logo')) —
// SQLite cannot ALTER a CHECK, so the table is REBUILT with the one-kind-wider
// list (the same 12-step recipe v13 used, the platform's own standard: new
// table + copy + drop + rename, inside the migration's own transaction).
// Every column, index, and default is v13's own verbatim — the ONLY change is
// the CHECK's list ('avatar' appended).

// mediaQueueSchemaV14 is migration 14 (the avatar kind — additive to the
// CHECK list alone; every queue row survives the rebuild verbatim).
const mediaQueueSchemaV14 = `
CREATE TABLE media_queue_v14 (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,     -- FIFO key (the outbox's own grammar)
  kind TEXT NOT NULL CHECK (kind IN ('screenshot','banner','logo','avatar')), -- the route family: POST /api/projects/:id/screenshots | PUT /api/projects/sparks/folders/:id/banner | PUT /api/projects/:id/logo (M22b) | PUT /api/settings/avatar (M25b — the D-06 trio's queued lane, user-scoped: target_id = the mirror's user)
  target_id TEXT NOT NULL,                  -- the project (screenshot|logo), folder (banner), or USER (avatar) id
  body TEXT NOT NULL,                       -- the validated request body JSON (the server's own grammar, checked at enqueue)
  file_path TEXT NOT NULL,                  -- the bytes' path under the data folder's media dir (queue/… — the drain's payload)
  file_bytes INTEGER NOT NULL DEFAULT 0,    -- the accounted size (the 500 MB cap counts queue bytes too)
  attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending'     -- pending | inflight | dead (the outbox's vocabulary)
);
INSERT INTO media_queue_v14 (seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state)
  SELECT seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state FROM media_queue;
DROP TABLE media_queue;
ALTER TABLE media_queue_v14 RENAME TO media_queue;
CREATE INDEX idx_media_queue_state ON media_queue(state);
`
