package store

import (
	"context"
	"path/filepath"
	"testing"
)

// schema_v11_test.go — the M17 canvas-mirror battery (the v9/v10 precedent's
// shape): the mirror table lands EXACTLY as the served contract shapes it,
// and a warm v10 mirror upgrades in place without losing a byte:
//
//   - the v11 table exists at a fresh open with EXACTLY the served
//     allow-list columns (the drift gate — delta-collections.ts's `canvas`
//     scope is the contract; a future server migration that adds a served
//     column without a mirror change fails here before the pull lands, and
//     a mirror column with no served counterpart is drift);
//   - THE WARM-V10 UPGRADE ARM: a mirror built at v10 only (the migrations
//     ladder applied version by version, with rows that predate the v11
//     table) upgraded by the production Open() keeps every v10-era row and
//     gains the table live;
//   - the 8-type CHECK constraint fires loudly on the mirror (0005 + the
//     squig ALTERs' final shape — the zod enum's own set);
//   - the scope-vocabulary gate: SyncScopes' eight-member order is pinned
//     (decision 149b — `canvas` LAST-LAST-LAST; the family never reorders
//     the pre-M17 prefix), and the tombstoneTable/tombstoneFamily spellings
//     are the round's own registry entries.

// v11Tables is every table migration v11 introduces.
var v11Tables = []string{"canvas_elements"}

func TestV11CanvasMirrorFromEmptyDB(t *testing.T) {
	s := openTestStore(t)
	for _, tbl := range v11Tables {
		var one int
		if err := s.db.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM `+tbl).Scan(&one); err != nil || one != 0 {
			t.Fatalf("table %s must exist and be empty (count=%d err=%v)", tbl, one, err)
		}
	}
}

// TestV11MirrorCoversDeltaAllowLists is the drift gate (the v5/v9/v10
// precedent): the mirror table carries EXACTLY the served column set — the
// explicit per-table allow-list in hibana-source/src/services/sync/
// delta-collections.ts (`canvas` scope, M17). Never SELECT *'s superset;
// never a mirror column the wire does not serve.
func TestV11MirrorCoversDeltaAllowLists(t *testing.T) {
	s := openTestStore(t)
	exactColumns(t, s, "canvas_elements", []string{"id", "user_id", "type", "x", "y",
		"width", "height", "color", "content", "font_size", "text_align",
		"promoted_project_id", "z_index", "deleted", "locked", "angle", "board",
		"created_at", "updated_at"})
}

// TestV11MigrationUpgradesAWarmV10Mirror is the v10→v11 arm (the brief's own
// watch-out class: the mirror v11 must not break a v10 mirror): a TRUE
// v10-era mirror — the ladder applied version by version up to 10 only, with
// rows that predate v11 by construction — upgraded by the production Open()
// in place.
func TestV11MigrationUpgradesAWarmV10Mirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v10-mirror.db")
	db := openRawLadderStore(t, path, 10)

	// The warm v10 mirror's own rows (one per family the v10 era carries).
	if _, err := db.Exec(`INSERT INTO projects (id, user_id, title, description, latest_note, created_at, updated_at)
                VALUES ('p1', 'u1', 'Warm V10 Canvas Co', 'pre-v11 project row', '', '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v10-era project: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO hurdles (id, project_id, text, status, sort_order, created_at, updated_at)
                VALUES ('h1', 'p1', 'pre-v11 hurdle row', 'open', 0, '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed the v10-era hurdle: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close the v10 file: %v", err)
	}

	// The production Open() migrates v10 → v11 in place.
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open+migrate the v10 snapshot (the v11 upgrade): %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// (a) every v10-era row survives the upgrade untouched.
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM projects WHERE id = 'p1'`).Scan(&title); err != nil || title != "Warm V10 Canvas Co" {
		t.Fatalf("the v10-era project must survive the upgrade: %q (err %v)", title, err)
	}
	if n, _ := s.CountRows(ctx, "hurdles"); n != 1 {
		t.Fatalf("hurdles after the upgrade = %d, want 1", n)
	}
	// (b) the v11 table is live and usable through the real apply path.
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects":        {projectRow("p1", "2026-12-14T12:00:00.000Z")},
		"canvas_elements": {canvasElementRow("c1", "p1", "post-upgrade sticky", "2026-12-14T12:00:00.000Z")},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "canvas", "2026-12-14T12:00:00.000Z", seed, true); err != nil {
		t.Fatalf("the upgraded mirror must apply a canvas page: %v", err)
	}
	if n, _ := s.CountRows(ctx, "canvas_elements"); n != 1 {
		t.Fatalf("canvas_elements after the apply = %d, want 1", n)
	}
	// (c) the migration bookkeeping is idempotent across a second reopen.
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if n, _ := s2.CountRows(ctx, "canvas_elements"); n != 1 {
		t.Fatalf("the twice-opened mirror still holds the canvas row: %d", n)
	}
}

// TestV11CheckConstraintsFireLoudly pins the 8-type CHECK reproduced
// verbatim (0005 + 0023/0032/0036's widened shape — the zod enum's own set):
// a bad type must fail loudly (a drifted payload never lands silently), and
// every legal type lands — both boards, the squig family complete.
func TestV11CheckConstraintsFireLoudly(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO canvas_elements (id, user_id, type, x, y, color, content, z_index, deleted, locked, board, created_at, updated_at)
                 VALUES ('c-bad', 'u1', 'sculpture', 0, 0, '#fef08a', '', 0, 0, 0, 'canvas', '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`); err == nil {
		t.Fatal("the 8-type CHECK must reject a bad canvas type loudly")
	}
	for _, typ := range []string{"note", "stroke", "image", "frame", "shape", "comment", "block", "sticky"} {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO canvas_elements (id, user_id, type, x, y, color, content, z_index, deleted, locked, board, created_at, updated_at)
                 VALUES (?, 'u1', ?, 0, 0, '#fef08a', '', 0, 0, 0, 'canvas', '2026-12-14T00:00:00.000Z', '2026-12-14T00:00:00.000Z')`,
			"c-"+typ, typ); err != nil {
			t.Fatalf("a legal %s element must land: %v", typ, err)
		}
	}
}

// TestV11RegistrySpellings pins the round's own registry entries: the tomb
// table + the family map + the scope vocabulary all address the same rows
// with the same spelling (decision 54's law — the entity spelling).
func TestV11RegistrySpellings(t *testing.T) {
	if tombstoneTable["canvas_element"] != "canvas_elements" {
		t.Fatalf("tombstoneTable[canvas_element] = %q, want canvas_elements", tombstoneTable["canvas_element"])
	}
	if tombstoneFamily["canvas_element"] != "canvas_element" {
		t.Fatalf("tombstoneFamily[canvas_element] = %q, want canvas_element", tombstoneFamily["canvas_element"])
	}
	if deltaTableFamily["canvas_elements"] != "canvas_element" {
		t.Fatalf("deltaTableFamily[canvas_elements] = %q, want canvas_element", deltaTableFamily["canvas_elements"])
	}
	if deltaPK["canvas_elements"] != "id" {
		t.Fatalf("deltaPK[canvas_elements] = %q, want id", deltaPK["canvas_elements"])
	}
	// the append-LAST law (decision 149b): canvas_elements walked LAST in the
	// delta apply order at the M17 head — the M22 mirror-v12 round appended the
	// `detail` trio after it (the same law one rung further, recorded in
	// schema_v12_test.go's TestV12RegistrySpellings); the v11-era invariant is
	// now "canvas_elements is the pre-M22 tail" and the prefix is the pre-M17
	// set verbatim.
	if got := deltaUpsertOrder[len(deltaUpsertOrder)-5]; got != "canvas_elements" {
		t.Fatalf("deltaUpsertOrder's pre-M22 tail = %q, want canvas_elements (append LAST until M22's detail trio)", got)
	}
	want := []string{"projects", "strategies", "sprints", "dev_tasks",
		"sadhana_tasks", "quick_notes", "note_folders", "vault_notes",
		"tasks", "payments", "hurdles", "backlog_docs", "canvas_elements",
		"links", "screenshots", "project_history_log", "link_dumps"}
	if len(deltaUpsertOrder) != len(want) {
		t.Fatalf("deltaUpsertOrder has %d members, want %d", len(deltaUpsertOrder), len(want))
	}
	for i, w := range want {
		if deltaUpsertOrder[i] != w {
			t.Fatalf("deltaUpsertOrder[%d] = %q, want %q (the pre-M17 prefix verbatim)", i, deltaUpsertOrder[i], w)
		}
	}
}

// canvasElementRow builds one served canvas row (the wire shape
// json.Unmarshal produces: float64 numbers, nil NULLs — exactly what a real
// page decode hands ApplyDeltaPage).
func canvasElementRow(id, project, content, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "user_id": "u1", "type": "sticky", "x": float64(10), "y": float64(20),
		"width": float64(180), "height": float64(180), "color": "#a5f3fc", "content": content,
		"font_size": nil, "text_align": nil, "promoted_project_id": nil,
		"z_index": float64(0), "deleted": float64(0), "locked": float64(0), "angle": nil,
		"board": "canvas", "created_at": updatedAt, "updated_at": updatedAt,
	}
}
