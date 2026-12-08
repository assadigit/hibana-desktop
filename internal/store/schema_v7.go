// schema_v7.go — the S25 media lane's local-only table (spec §15A row S25 +
// §9.3): media_queue, the OFFLINE UPLOAD QUEUE. Deliberately NOT an outbox
// table: the outbox drains JSON request bodies (pathFor + outboxBody ride
// the JSON Request seam), while an upload's payload is base64 image bytes
// that must ship as the SAME JSON the server's route parses — but the bytes
// themselves are far too large to inline in the outbox's payload column and
// must survive on disk (the drain's payload is the FILE, not a row). The
// queue therefore has its own table + its own drain pass (internal/sync's
// media round, inside the round serializer so it never interleaves with a
// JSON drain), exactly the S17 PARITY note's carve-out ("the screenshot
// UPLOAD entity is deliberately unmapped in pathFor — its multipart
// choreography cannot ride the JSON path").
//
// The row records everything the drain needs to rebuild the server's exact
// request: the route kind (banner PUT vs screenshot POST — the two S25
// lanes), the target id (folder or project), the JSON body ALREADY
// VALIDATED against the server's own grammar at enqueue time (the 5 MB
// base64 cap + the mime allow-list + the magic-byte sniff — the server's
// own checks, identical, so the drain can never 400 on the bytes), the
// bytes' file path under the data folder's media dir, and the accounting
// columns (bytes/attempts/last_error/state/created_at) mirroring the
// outbox's own vocabulary (pending/inflight/dead + RetryOutbox's revive —
// one grammar, two tables).
//
// The pull REPLACES the whole served screenshots set (a whole-table family
// — SYNC.md §2), and spark_folders.banner_path arrives the same way, so
// the queue's own rows are the ONLY local truth for an un-drained upload;
// the instant local thumbnail + the queued state render from the queue
// row + the bytes file, and the drain's completion swaps them for the
// server's own record (the next pull re-serves the row; a completed
// screenshot's bytes land in media_cache through the file GET's fetch).
package store

// mediaQueueSchemaV7 is migration 7 (additive only — one table + its
// indexes; every existing table untouched, the §14.3 recipe).
const mediaQueueSchemaV7 = `
CREATE TABLE media_queue (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,     -- FIFO key (the outbox's own grammar)
  kind TEXT NOT NULL CHECK (kind IN ('screenshot','banner')), -- the route family: POST /api/projects/:id/screenshots | PUT /api/projects/sparks/folders/:id/banner
  target_id TEXT NOT NULL,                  -- the project (screenshot) or folder (banner) id
  body TEXT NOT NULL,                       -- the validated request body JSON (the server's own grammar, checked at enqueue)
  file_path TEXT NOT NULL,                  -- the bytes' path under the data folder's media dir (queue/… — the drain's payload)
  file_bytes INTEGER NOT NULL DEFAULT 0,    -- the accounted size (the 500 MB cap counts queue bytes too)
  attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending'     -- pending | inflight | dead (the outbox's vocabulary)
);
CREATE INDEX idx_media_queue_state ON media_queue(state);
`
