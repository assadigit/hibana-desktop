package store

// schema_v16.go — P&T D1 (the Projects & Tasks dashboard redesign's desktop
// half, the pack's check-in reminder): the projects table gains the server's
// 0079 column, mirrored VERBATIM —
//
//	ALTER TABLE projects ADD COLUMN last_checked_at TEXT;
//
// The column is the check-in stamp's local home: the desktop's project-page
// entry (the localapi POST /api/projects/:id/check-in twin) stamps the LOCAL
// row + queues the project.checkin outbox op; the pull side converges the
// server's truth through TWO channels (the web's 69a6fcd0 contract):
//
//   - the projects DELTA field list now carries last_checked_at (the row
//     rides whenever its updated_at moves — a content edit); the mirror's
//     deltaColumns["projects"] gains it in the same step, and the §8.4
//     dirty-map guard already keeps a row with a queued project.* op LOCAL
//     (the whole-row truth until the op drains — the project.note class);
//   - the NEW project_checkins whole set (projects scope, one two-key row
//     per live project on every pull's first page) converges check-in-only
//     moves that deliberately never touch updated_at — the desktop applier
//     takes the NEWEST stamp monotonically (dao_delta.go's
//     applyProjectCheckinsTx), so a queued local check-in's newer truth
//     stands until its own op drains.
//
// Nullable, no default, no backfill — the server's 0079 policy is the mirror's
// policy: NULL = never opened since the feature shipped, and the due check
// falls back to created_at ON READ (the web's one rule, mirrored in the
// dashboard twin's due query — never a data change). Additive only: one ALTER
// on the existing projects table; a warm v15 mirror upgrades in place and
// keeps every row (the §14.3 recipe, the v12 screenshots.updated_at precedent).
const checkinSchemaV16 = `
ALTER TABLE projects ADD COLUMN last_checked_at TEXT;
`
