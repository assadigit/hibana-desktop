package store

// schema_v11.go — M17 (the canvas/whiteboard round, the desktop half of the
// M17 source contract): the canvas family's MIRROR TABLE — canvas_elements,
// the `canvas` scope's one delta collection (RECON §49 the round's record;
// the S12+S14 law: the Registry + the pull scope + the drift gates move
// TOGETHER).
//
// THE SERVED SHAPE IS THE CONTRACT: the mirror table carries EXACTLY the
// columns the server's delta-collections.ts allow-list serves — never
// SELECT *'s superset:
//
//	canvas_elements  id, user_id, type, x, y, width, height, color,
//	                 content, font_size, text_align, promoted_project_id,
//	                 z_index, deleted, locked, angle, board, created_at,
//	                 updated_at
//
// Column types/defaults/CHECK are the server's own DDL verbatim — 0005 (the
// birth: the LWW canvas protocol, updated_at NOT NULL from day one) + the
// squig ALTERs the pin carries (0009 board, 0013 font_size, 0024 locked,
// 0032 the shape/comment/block types, 0036 sticky, 0049 angle, 0055
// text_align) folded into the 0036-era rebuild shape the live D1s carry:
//
//   - the 8-type CHECK rides verbatim (note/stroke/image/frame/shape/
//     comment/block/sticky — the zod enum's own set).
//   - updated_at NOT NULL: the family was BORN STAMPED (RECON §49's
//     evaluation verdict — 0005's own LWW key; no migration, no backfill,
//     no honest window).
//   - user_id KEPT (unlike the hurdles/backlog JOIN-scoped class): the
//     served rows carry it — the direct user_id scoping precedent
//     (quick_notes).
//   - deleted is the 0/1 SOFT-DELETE FLAG (not deleted_at): a soft delete
//     is visible row state the delta serves; the 7-day sweep's hard DELETE
//     rides the canvas_element tombstone (the M17 source seam), and the
//     tombstone apply's default arm reads the row's updated_at as its
//     moment — a newer local edit survives the tombstone (the resurrect
//     semantic the web's own long-offline queue flush already has).
//   - FK dropped, deliberately (the mirrorSchemaV5/V9/V10 doctrine): the
//     user_id/projects references cannot ride — integrity is the pull's
//     page semantics + the account-scope of the single-user mirror.
//
// The idx_mirror_* index is a LOCAL-ONLY query-performance addition (the
// localSchemaV2 pattern) — both Lane B board reads (GET /api/canvas/full +
// the viewport GET) filter user_id + board. The server's own idx_canvas_x/y
// viewport indexes are NOT mirrored (mirrorSchemaV1's doctrine: the
// server's index set is not the mirror's; boards hold hundreds of elements,
// not millions).
//
// Additive only (the §14.3 recipe): one fresh table, nothing else — a warm
// v1–v10 mirror upgrades in place and keeps every existing row.
const canvasMirrorSchemaV11 = `
CREATE TABLE canvas_elements (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('note', 'stroke', 'image', 'frame', 'shape', 'comment', 'block', 'sticky')),
  x REAL NOT NULL,
  y REAL NOT NULL,
  width REAL,
  height REAL,
  color TEXT NOT NULL DEFAULT '#fef08a',
  content TEXT NOT NULL DEFAULT '',
  font_size INTEGER,
  text_align TEXT,
  promoted_project_id TEXT,
  z_index INTEGER NOT NULL DEFAULT 0,
  deleted INTEGER NOT NULL DEFAULT 0,
  locked INTEGER NOT NULL DEFAULT 0,
  angle REAL,
  board TEXT NOT NULL DEFAULT 'canvas',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_mirror_canvas_board ON canvas_elements(user_id, board);
`
