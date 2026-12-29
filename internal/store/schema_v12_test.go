package store

import (
	"context"
	"path/filepath"
	"testing"
)

// schema_v12_test.go — the M22 mirror-v12 battery (the v9/v10/v11 precedent's
// shape): the detail family's tables land EXACTLY as the served contract
// shapes them, and a warm v11 mirror upgrades in place without losing a byte:
//
//   - the v12 tables exist at a fresh open with EXACTLY the served
//     allow-list columns (the drift gate — delta-collections.ts's `detail`
//     scope is the contract; a future server migration that adds a served
//     column without a mirror change fails here before the pull lands, and
//     a mirror column with no served counterpart is drift);
//   - THE DUAL-SERVE GATE: the wholeSet registry's screenshots cols carry
//     the updated_at key (the finding's LWW agreement — the kanban whole
//     refresh and the detail delta serve the same stamp) and the existing
//     screenshots table gains the column via the ALTER (the whole-set
//     replace re-lands rows WITH their stamps);
//   - THE WARM-V11 UPGRADE ARM: a mirror built at v11 only (the migrations
//     ladder applied version by version, with rows that predate the v12
//     tables — including a screenshots row) upgraded by the production
//     Open() keeps every v11-era row; the screenshots row's updated_at
//     reads NULL until the next whole-set replace re-lands it with its
//     stamp (the M16 class' honest window), and the detail apply lands the
//     three families live;
//   - THE REGISTRY GATE: the 'link' tombstone kind's table + family
//     spellings, the delta columns/PK entries, the append-LAST law
//     (decision 149b — `detail`'s three collections ride the tail; the
//     pre-M22 prefix verbatim);
//   - THE TOMBSTONE FLIP: a `link` tombstone APPLIES (pre-M22 the kind
//     fell to the ignored default arm; the M21 source round wrote the
//     same-tx seam), rides a page NOT scope-filtered, and the project
//     cascade sweeps links + history with the project row (the S04
//     cascade law — history never deletes on its own).

// v12Tables is every table migration v12 introduces.
var v12Tables = []string{"links", "project_history_log"}

func TestV12DetailMirrorFromEmptyDB(t *testing.T) {
	s := openTestStore(t)
	for _, tbl := range v12Tables {
		var one int
		if err := s.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM `+tbl).Scan(&one); err != nil || one != 0 {
			t.Fatalf("table %s must exist and be empty (count=%d err=%v)", tbl, one, err)
		}
	}
}

// TestV12MirrorCoversDeltaAllowLists is the drift gate (the v5/v9/v10/v11
// precedent): the mirror tables carry EXACTLY the served column set — the
// explicit per-table allow-list in hibana-source/src/services/sync/
// delta-collections.ts (`detail` scope, M22). Never SELECT *'s superset;
// never a mirror column the wire does not serve.
func TestV12MirrorCoversDeltaAllowLists(t *testing.T) {
	s := openTestStore(t)
	exactColumns(t, s, "links", []string{"id", "project_id", "label", "url",
		"created_at", "updated_at"})
	exactColumns(t, s, "screenshots", []string{"id", "project_id", "github_path", "mime_type",
		"caption", "created_at", "resolved", "task_id", "bytes", "filename", "updated_at"})
	exactColumns(t, s, "project_history_log", []string{"id", "project_id", "note",
		"created_at", "actor", "updated_at"})
}

// TestV12MigrationUpgradesAWarmV11Mirror is the v11→v12 arm (the brief's own
// watch-out class: the mirror v12 must not break a v11 mirror): a TRUE
// v11-era mirror — the ladder applied version by version up to 11 only, with
// rows that predate v12 by construction — upgraded by the production Open()
// in place.
func TestV12MigrationUpgradesAWarmV11Mirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v11-mirror.db")
	db := openRawLadderStore(t, path, 11)

	// The warm v11 mirror's own rows (one per family the v11 era carries —
	// including a screenshots row, the dual-serve table this round ALTERs).
	if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                VALUES ('p1', 'u1', 'Warm V11 Detail Co', 'pre-v12 project row', '', '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v11-era project: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO canvas_elements (id, user_id, type, x, y, color, content, z_index, deleted, locked, board, created_at, updated_at)
                VALUES ('ce1', 'u1', 'sticky', 10, 20, '#fef08a', 'pre-v12 element', 0, 0, 0, 'canvas', '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v11-era element: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO screenshots (id, project_id, github_path, mime_type, caption, created_at, resolved, bytes)
                VALUES ('sc1', 'p1', 'u1/p1/screenshots/sc1.png', 'image/png', 'the pre-v12 shot', '2026-12-14T00:00:00.000Z', 0, 1024)`); err != nil {
		t.Fatalf("seed the v11-era screenshot: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the v11 file: %v", err)
	}

	// The production Open() migrates v11 → v12 in place.
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open+migrate the v11 snapshot (the v12 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// (a) every v11-era row survives the upgrade untouched.
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM projects WHERE id = 'p1'`).Scan(&title); err != nil || title != "Warm V11 Detail Co" {
		t.Fatalf("the v11-era project must survive the upgrade: %q (err %v)", title, err)
	}
	if n, _ := s.CountRows(ctx, "canvas_elements"); n != 1 {
		t.Fatalf("canvas_elements after the upgrade = %d, want 1", n)
	}
	var caption string
	if err := s.db.QueryRowContext(ctx, `SELECT caption FROM screenshots WHERE id = 'sc1'`).Scan(&caption); err != nil || caption != "the pre-v12 shot" {
		t.Fatalf("the v11-era screenshot must survive the upgrade: %q (err %v)", caption, err)
	}
	// (b) the honest window: the pre-v12 screenshots row's updated_at reads
	// NULL until the next whole-set replace re-lands it with its stamp (the
	// M16 class — the ALTER adds the column; the serve fills the value).
	var nullStamp any
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM screenshots WHERE id = 'sc1'`).Scan(&nullStamp); err != nil || nullStamp != nil {
		t.Fatalf("the pre-v12 screenshot's updated_at must read NULL (the honest window), got %v (err %v)", nullStamp, err)
	}
	// (c) the v12 families are live and usable through the real apply path —
	// including a whole-set re-serve of the SAME screenshots row WITH its
	// stamp (the dual-serve convergence on one row).
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects":    {projectRow("p1", "2026-12-15T12:00:00.000Z")},
		"screenshots": {screenshotRow("sc1", "p1", "the re-served shot", "2026-12-15T12:00:00.000Z")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-12-15T12:00:00.000Z", seed, true); err != nil {
		t.Fatalf("the upgraded mirror must apply a kanban page: %v", err)
	}
	var stamp string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM screenshots WHERE id = 'sc1'`).Scan(&stamp); err != nil || stamp != "2026-12-15T12:00:00.000Z" {
		t.Fatalf("the whole-set re-serve must land the row's stamp (the LWW key): %q (err %v)", stamp, err)
	}
	detail := DeltaPage{Upserts: map[string][]map[string]any{
		"links":               {linkRow("l1", "p1", "Repo", "2026-12-15T12:30:00.000Z")},
		"screenshots":         {screenshotRow("sc1", "p1", "the re-served shot", "2026-12-15T12:45:00.000Z")},
		"project_history_log": {historyRow("h1", "p1", "Status → queued", "2026-12-15T13:00:00.000Z")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "detail", "2026-12-15T13:00:00.000Z", detail, true); err != nil {
		t.Fatalf("the upgraded mirror must apply a detail page: %v", err)
	}
	for _, q := range []struct {
		want string
		sql  string
		n    int
	}{
		{"links", `SELECT COUNT(*) FROM links`, 1},
		{"history", `SELECT COUNT(*) FROM project_history_log`, 1},
		{"screenshots (one row, both serves converged)", `SELECT COUNT(*) FROM screenshots`, 1},
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, q.sql).Scan(&n); err != nil || n != q.n {
			t.Fatalf("%s = %d, want %d (err %v)", q.want, n, q.n, err)
		}
	}
	// (d) the migration bookkeeping is idempotent across a second reopen.
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if n, _ := s2.CountRows(ctx, "links"); n != 1 {
		t.Fatalf("the twice-opened mirror still holds the link row: %d", n)
	}
}

// TestV12RegistrySpellings pins the round's own registry entries: the tomb
// table + the family map + the scope vocabulary all address the same rows
// with the same spelling (decision 54's law — the entity spelling), and the
// wholeSet registry's screenshots cols carry the stamp key (the dual-serve
// finding).
func TestV12RegistrySpellings(t *testing.T) {
	if tombstoneTable["link"] != "links" {
		t.Fatalf("tombstoneTable[link] = %q, want links", tombstoneTable["link"])
	}
	if tombstoneFamily["link"] != "link" {
		t.Fatalf("tombstoneFamily[link] = %q, want link", tombstoneFamily["link"])
	}
	if deltaTableFamily["links"] != "link" {
		t.Fatalf("deltaTableFamily[links] = %q, want link", deltaTableFamily["links"])
	}
	if deltaTableFamily["screenshots"] != "screenshot" {
		t.Fatalf("deltaTableFamily[screenshots] = %q, want screenshot", deltaTableFamily["screenshots"])
	}
	if deltaTableFamily["project_history_log"] != "project_history" {
		t.Fatalf("deltaTableFamily[project_history_log] = %q, want project_history", deltaTableFamily["project_history_log"])
	}
	for _, tbl := range []string{"links", "screenshots", "project_history_log"} {
		if deltaPK[tbl] != "id" {
			t.Fatalf("deltaPK[%s] = %q, want id", tbl, deltaPK[tbl])
		}
	}
	// The append-LAST law (decision 149b): the detail collections walk the
	// deltaUpsertOrder tail, and the prefix is the pre-M22 set verbatim.
	// THE TWIN PORT: the linkdump family's link_dumps collection appends
	// AFTER the detail trio (the same law one more rung — the server's own
	// scope append order).
	tail := deltaUpsertOrder[len(deltaUpsertOrder)-4:]
	if len(tail) != 4 || tail[0] != "links" || tail[1] != "screenshots" || tail[2] != "project_history_log" || tail[3] != "link_dumps" {
		t.Fatalf("deltaUpsertOrder's post-M22 tail = %v, want [links screenshots project_history_log link_dumps] (append LAST)", tail)
	}
	want := []string{"projects", "strategies", "sprints", "dev_tasks",
		"sadhana_tasks", "quick_notes", "note_folders", "vault_notes",
		"tasks", "payments", "hurdles", "backlog_docs", "canvas_elements"}
	if len(deltaUpsertOrder) != len(want)+4 {
		t.Fatalf("deltaUpsertOrder has %d members, want %d", len(deltaUpsertOrder), len(want)+4)
	}
	for i, w := range want {
		if deltaUpsertOrder[i] != w {
			t.Fatalf("deltaUpsertOrder[%d] = %q, want %q (the pre-M22 prefix verbatim)", i, deltaUpsertOrder[i], w)
		}
	}
	// THE DUAL-SERVE GATE: the wholeSet registry's screenshots cols gain the
	// updated_at key — the kanban whole refresh and the detail delta agree
	// on the row's LWW key (the audit §3.5 finding's desktop half).
	for _, set := range wholeSets {
		if set.table != "screenshots" {
			continue
		}
		if set.cols[len(set.cols)-1] != "updated_at" {
			t.Fatalf("the wholeSet screenshots cols must carry the updated_at key at the tail (the dual-serve LWW agreement): %v", set.cols)
		}
		wantCols := []string{"id", "project_id", "github_path", "mime_type", "caption", "created_at", "resolved", "task_id", "bytes", "filename", "updated_at"}
		if len(set.cols) != len(wantCols) {
			t.Fatalf("the wholeSet screenshots cols = %v, want exactly %v", set.cols, wantCols)
		}
		for i, w := range wantCols {
			if set.cols[i] != w {
				t.Fatalf("the wholeSet screenshots cols[%d] = %q, want %q", i, set.cols[i], w)
			}
		}
	}
}

// TestApplyDeltaDetailTombstones — the M22 flip (the mirror-v12 round's
// desktop half): the links-delete 'link' tombstone APPLIES against the v12
// mirror. Four arms:
//
//	(1) THE FLIP: a 'link' tombstone deletes the mirrored link row (pre-M22
//	    the kind fell to the ignored default arm; the M21 source round wrote
//	    the same-tx seam, the hurdles pattern);
//	(2) NOT scope-filtered: the tombstone rides a KANBAN-scope page and
//	    still applies (SYNC.md §4's law — an eight-scope-era pull receives
//	    it too);
//	(3) the delete-vs-edit verdict: a queued link.patch op on a tombstoned
//	    row records the conflict + keeps the row (Restore-as-new), the
//	    moot op drops;
//	(4) the project cascade sweeps the family (the S04 cascade law): the
//	    project tombstone removes links + history with the project row —
//	    the server writes no per-child tombstones in the cascade, and
//	    history never deletes on its own.
func TestApplyDeltaDetailTombstones(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	// The fixture: one project, two links, one screenshot, two history rows.
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("pd1", "2026-12-15T00:00:00.000Z")},
		"links": {
			linkRow("dl1", "pd1", "Repo", "2026-12-15T01:00:00.000Z"),
			linkRow("dl2", "pd1", "Live Site", "2026-12-15T01:00:00.000Z"),
		},
		"project_history_log": {
			historyRow("dh1", "pd1", "Status → queued", "2026-12-15T02:00:00.000Z"),
			historyRow("dh2", "pd1", "Idea captured", "2026-12-15T02:30:00.000Z"),
		},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "detail", "2026-12-15T02:30:00.000Z", seed, true); err != nil {
		t.Fatalf("detail seed: %v", err)
	}
	if n, _ := s.CountRows(ctx, "links"); n != 2 {
		t.Fatalf("links seeded = %d, want 2", n)
	}
	if n, _ := s.CountRows(ctx, "project_history_log"); n != 2 {
		t.Fatalf("project_history_log seeded = %d, want 2", n)
	}

	// (1) THE FLIP: a `link` tombstone APPLIES — the mirrored link row goes.
	// The page claims the KANBAN scope: the tombstone rides it anyway (2).
	kanbanPage := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "link", EntityID: "dl1", DeletedAt: "2026-12-15T05:00:00.000Z"},
	}}
	res, err := s.ApplyDeltaPage(ctx, "kanban", "2026-12-15T05:00:00.000Z", kanbanPage, true)
	if err != nil {
		t.Fatalf("link tombstone apply: %v", err)
	}
	if res.Deleted != 1 {
		t.Fatalf("the link tombstone must APPLY (the M22 flip, NOT scope-filtered): %+v", res)
	}
	if n, _ := s.CountRows(ctx, "links"); n != 1 {
		t.Fatalf("links after the link tombstone = %d, want 1", n)
	}

	// (3) The delete-vs-edit verdict: a queued link.patch op on the
	// tombstoned row records the conflict + keeps the row (Restore-as-new),
	// the moot patch op drops.
	if err := s.EnqueueCoalesced(ctx, OutboxOp{
		Op: "PATCH", Entity: "link.patch", EntityID: "dl2",
		Payload: `{"label":"Live Site (edited)"}`,
	}); err != nil {
		t.Fatalf("queue the link patch: %v", err)
	}
	tomb := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "link", EntityID: "dl2", DeletedAt: "2026-12-15T06:00:00.000Z"},
	}}
	res, err = s.ApplyDeltaPage(ctx, "detail", "2026-12-15T06:00:00.000Z", tomb, true)
	if err != nil {
		t.Fatalf("delete-vs-edit apply: %v", err)
	}
	if len(res.Conflicts) != 1 || res.Deleted != 0 {
		t.Fatalf("the queued patch must conflict, not lose the row: %+v", res)
	}
	if n, _ := s.CountRows(ctx, "links"); n != 1 {
		t.Fatalf("the conflicted link must stay for Restore-as-new: %d", n)
	}
	var n64 int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM outbox WHERE entity LIKE 'link.%' AND entity_id = 'dl2'`).Scan(&n64); err != nil || n64 != 0 {
		t.Fatalf("the moot patch op must drop (a 404-at-drain wedge), got %d (err %v)", n64, err)
	}

	// (4) The project cascade sweeps the family (the S04 cascade law): the
	// project tombstone removes links + history with the project row —
	// history never deletes on its own; the cascade alone removes it.
	sweep := DeltaPage{Tombstones: []DeltaTombstone{
		{Entity: "project", EntityID: "pd1", DeletedAt: "2026-12-15T07:00:00.000Z"},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "detail", "2026-12-15T07:00:00.000Z", sweep, true); err != nil {
		t.Fatalf("project sweep: %v", err)
	}
	for _, q := range []struct{ want, sql string }{
		{"the project gone", `SELECT COUNT(*) FROM projects WHERE id = 'pd1'`},
		{"the project's links gone", `SELECT COUNT(*) FROM links WHERE project_id = 'pd1'`},
		{"the project's history gone", `SELECT COUNT(*) FROM project_history_log WHERE project_id = 'pd1'`},
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, q.sql).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d (err %v)", q.want, n, err)
		}
	}
}

// linkRow builds one served link row (the wire shape json.Unmarshal
// produces: float64 numbers, nil NULLs — exactly what a real page decode
// hands ApplyDeltaPage).
func linkRow(id, project, label, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "label": label,
		"url":        "https://example.com/" + id,
		"created_at": updatedAt, "updated_at": updatedAt,
	}
}

// screenshotRow builds one served screenshot row (the wire shape — the
// detail delta's serve; the whole set serves the same values, its own
// column order).
func screenshotRow(id, project, caption, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project,
		"github_path": "u1/p1/screenshots/" + id + ".png",
		"mime_type":   "image/png", "caption": caption,
		"resolved": float64(0), "task_id": nil, "bytes": float64(2048),
		"filename":   nil,
		"created_at": updatedAt, "updated_at": updatedAt,
	}
}

// historyRow builds one served history row (the wire shape — updated_at is
// the created_at alias the server's allow-list serves).
func historyRow(id, project, note, createdAt string) map[string]any {
	return map[string]any{
		"id": id, "project_id": project, "note": note, "actor": nil,
		"created_at": createdAt, "updated_at": createdAt,
	}
}
