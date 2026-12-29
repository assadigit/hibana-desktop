package store

// schema_v18.go — THE TWIN PORT (WEB-8..WEB-12): migration 18 — the Quick
// Notebook Expansion family's two mirror tables, landed column-for-column
// with the web's migrations at the pin (00729f56 / v0.4.1.101):
//
//   - scratch_papers (the web's 0081 birth + 0083's pattern tail + 0085's
//     five-name CHECK rebuild, folded to the final shape): the Scratch
//     Paper's ONE-row-per-account store. The PK is the user_id itself (the
//     ownership filter by construction — rule 1's mirror twin); the LWW key
//     is updated_at (the client's edit moment, stored as-is) with revision
//     as the monotonic second key that breaks the same-moment tie — the
//     exact pair the web's 0081 designed for the DESKTOP applier (the
//     `scratch` delta scope's whole-set serve carries both; the local
//     writes ride the outbox's PUT /api/scratchpaper). The row NEVER
//     deletes — Clear writes '' — so no tombstone entity exists and the
//     whole-set serve can never confuse "absent" (never wrote → []) with
//     "cleared".
//   - link_dumps (the web's 0082 + 0084's note column): the Link Dump's
//     one-row-per-captured-link store — id (the client-generated uuid, the
//     idempotent-replay identity), url/domain verbatim after the scheme
//     wall, the WEB-4 metadata columns (title/favicon_url/thumb_url/
//     meta_status) the delta serve carries so the mirror sees enriched
//     rows, note (WEB-8's optional "why I saved this" line), and the
//     created_at/updated_at pair (the newest-first order + the delta
//     keyset). The web's three indexes ride verbatim (user_id; the
//     user+created_at DESC walk; the delta's updated_at keyset).
//
// Both are additive CREATEs — no rebuild, no cascade guards, zero backfill
// (born empty; the applier + the local writes fill them). The web's
// REFERENCES users(id) clauses drop per the mirror's own flat-DDL law (the
// users table is never served — the scope registry's law; the pull owns
// consistency, no FK cascades anywhere in the mirror family).

const notebookMirrorSchemaV18 = `
CREATE TABLE scratch_papers (
  user_id TEXT PRIMARY KEY,
  content TEXT NOT NULL DEFAULT '',
  color TEXT NOT NULL DEFAULT 'yellow' CHECK (color IN ('paper','yellow','green','pink','blue')),
  updated_at TEXT NOT NULL,
  revision INTEGER NOT NULL DEFAULT 1,
  pattern TEXT NOT NULL DEFAULT 'lines'
);
CREATE TABLE link_dumps (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  url TEXT NOT NULL,
  domain TEXT NOT NULL,
  title TEXT,
  favicon_url TEXT,
  thumb_url TEXT,
  meta_status TEXT NOT NULL DEFAULT 'pending' CHECK (meta_status IN ('pending','fetched','failed')),
  note TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_link_dumps_user ON link_dumps (user_id);
CREATE INDEX idx_link_dumps_user_created ON link_dumps (user_id, created_at DESC);
CREATE INDEX idx_link_dumps_updated ON link_dumps (updated_at);
`
