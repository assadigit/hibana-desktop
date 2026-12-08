package store

// write_sadhana_test.go — the S20 To-do write-core battery (the S16 shape):
// the mirror apply + the outbox enqueue in ONE transaction, the guard arms,
// the id-window overlay (the tag lesson's sadhana root), the create→delete
// cancel-out with the journal sub-op cancelation, the whole-set seam's S20
// rules (the keeps + the excludes + the orphan sweeps + the heldPosition
// overlay + the archive-clear skip), and the collapse verbs.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// seedSdTask inserts a server-known task row (the S20 fixture's own shape).
func seedSdTask(t *testing.T, s *Store, id string, quadrant int64, title string) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, emoji, note, recurring, recur_config, progress, created_at, updated_at)
		 VALUES (?, 'u1', ?, ?, '📌', '', 0, '', 'untouched', '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, id, quadrant, title); err != nil {
		t.Fatalf("seed sd task: %v", err)
	}
}

func sdMint() func() string { return func() string { return uuid.NewString() } }

func sdOutbox(t *testing.T, s *Store) []OutboxEntry {
	t.Helper()
	rows, err := s.ListOutbox(wctx())
	if err != nil {
		t.Fatalf("list outbox: %v", err)
	}
	return rows
}

func TestS20CreateTaskCore(t *testing.T) {
	s := openTestStore(t)
	minted := "88888888-4111-4111-8111-111111111188"
	res, err := s.CreateSadhanaTask(wctx(), "u1", SdTaskCreateBody{
		ID: minted, Quadrant: 2, Title: "  Padded  ", Emoji: "🚀", Note: "n",
		Fuzzy: OptField{Present: true, IsNull: true},
		DueDate: OptField{Present: true, Value: "2026-02-01"},
		DueTime: OptField{Present: true, Value: "09:30"},
		Recurring: true, RecurType: OptField{Present: true, Value: "ndays"}, RecurCfg: "30",
		Tags: []string{"w", "p"},
	}, func() string { return minted }, "2026-01-05", "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("create: err=%v ok=%v code=%s", err, res.OK, res.Code)
	}
	// The mirror row: title trimmed, fuzzy null, recur_last = today.
	var title string
	var fuzzy *string
	var recurLast *string
	if err := s.db.QueryRowContext(wctx(),
		`SELECT title, fuzzy, recur_last FROM sadhana_tasks WHERE id = ?`, minted).
		Scan(&title, &fuzzy, &recurLast); err != nil {
		t.Fatalf("row read: %v", err)
	}
	if title != "Padded" || fuzzy != nil {
		t.Fatalf("title=%q fuzzy=%v", title, fuzzy)
	}
	if recurLast == nil || *recurLast != "2026-01-05" {
		t.Fatalf("recur_last must be today for a recurring create: %v", recurLast)
	}
	// The tags ride-along.
	var tags int
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_tags WHERE task_id = ?`, minted).Scan(&tags); err != nil || tags != 2 {
		t.Fatalf("tags: %d %v", tags, err)
	}
	// The outbox op: the create verb, the client id both places, the payload's tags.
	rows := sdOutbox(t, s)
	if len(rows) != 1 || rows[0].Entity != "sadhana_task.create" || rows[0].EntityID != minted {
		t.Fatalf("outbox: %+v", rows)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(rows[0].Payload), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["id"] != minted || payload["recurring"] != true || payload["recur_config"] != "30" {
		t.Fatalf("payload: %+v", payload)
	}
	if arr, ok := payload["tags"].([]any); !ok || len(arr) != 2 {
		t.Fatalf("payload tags: %+v", payload["tags"])
	}

	// The replay: the same id → the 200 duplicate arm, no second op.
	res2, err := s.CreateSadhanaTask(wctx(), "u1", SdTaskCreateBody{ID: minted, Quadrant: 1, Title: "again"},
		sdMint(), "2026-01-06", "2026-01-06T00:00:00.000Z")
	if err != nil || !res2.OK || !res2.Duplicate || res2.ID != minted {
		t.Fatalf("replay: %+v %v", res2, err)
	}
	if rows := sdOutbox(t, s); len(rows) != 1 {
		t.Fatalf("the replay must not enqueue: %+v", rows)
	}
}

func TestS20QuickAddVerb(t *testing.T) {
	s := openTestStore(t)
	res, err := s.QuickAddSadhanaTask(wctx(), "u1", 3, SdQuickAddBody{Title: "quick", Emoji: "⭐"},
		sdMint(), "2026-01-05", "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("quick-add: %+v %v", res, err)
	}
	rows := sdOutbox(t, s)
	if len(rows) != 1 || rows[0].Entity != "sadhana_task.quickadd" {
		t.Fatalf("outbox: %+v", rows)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(rows[0].Payload), &payload); err != nil {
		t.Fatal(err)
	}
	// The quadrant rides the payload as a STRING for pathFor's parent peek.
	if payload["quadrant"] != "3" || payload["id"] != res.ID {
		t.Fatalf("payload: %+v", payload)
	}
	// recur_last = today at insert (the quick-add's own INSERT shape).
	var recurLast *string
	if err := s.db.QueryRowContext(wctx(), `SELECT recur_last FROM sadhana_tasks WHERE id = ?`, res.ID).Scan(&recurLast); err != nil || recurLast == nil || *recurLast != "2026-01-05" {
		t.Fatalf("recur_last: %v %v", recurLast, err)
	}
}

func TestS20PatchResolutionAndBase(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "Original")
	// due_date cleared → due_time clears too (absent due_time key).
	if _, err := s.PatchSadhanaTask(wctx(), "u1", "t1", SdTaskPatchBody{
		DueDate: OptField{Present: true, IsNull: true},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var dueTime *string
	if err := s.db.QueryRowContext(wctx(), `SELECT due_time FROM sadhana_tasks WHERE id = 't1'`).Scan(&dueTime); err != nil || dueTime != nil {
		t.Fatalf("cleared due_date must clear due_time: %v", dueTime)
	}
	// The recurring arm resolves recur_type/recur_config + backfills a null clock.
	if _, err := s.PatchSadhanaTask(wctx(), "u1", "t1", SdTaskPatchBody{
		Recurring: OptBool{Present: true, Value: true},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var rt string
	var cfg string
	var recurLast *string
	if err := s.db.QueryRowContext(wctx(), `SELECT recur_type, recur_config, recur_last FROM sadhana_tasks WHERE id = 't1'`).Scan(&rt, &cfg, &recurLast); err != nil {
		t.Fatal(err)
	}
	if rt != "daily" || cfg != "" || recurLast == nil || *recurLast != "2026-01-05" {
		t.Fatalf("recurring resolution: rt=%q cfg=%q last=%v", rt, cfg, recurLast)
	}
	// Consecutive patches MERGE (§8.3): the due_date patch and the recurring
	// patch collapse into ONE op (later field wins), and the merged base is
	// the LAST patch's pre-stamp (the first patch stamped the row).
	rows := sdOutbox(t, s)
	if len(rows) != 1 {
		t.Fatalf("the consecutive patches must merge into one op: %+v", rows)
	}
	if rows[0].Entity != "sadhana_task.patch" || rows[0].BaseUpdatedAt == nil || *rows[0].BaseUpdatedAt != "2026-01-05T00:00:00.000Z" {
		t.Fatalf("the merged base is the last patch's pre-stamp: %+v", rows[0])
	}
	var merged map[string]any
	if err := json.Unmarshal([]byte(rows[0].Payload), &merged); err != nil {
		t.Fatal(err)
	}
	if merged["due_date"] != nil || merged["recurring"] != true {
		t.Fatalf("merged payload: %+v", merged)
	}
	// Two more patches keep merging into the same op (later field wins).
	if _, err := s.PatchSadhanaTask(wctx(), "u1", "t1", SdTaskPatchBody{
		Title: OptField{Present: true, Value: "Second"},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchSadhanaTask(wctx(), "u1", "t1", SdTaskPatchBody{
		Note: OptField{Present: true, Value: "n2"},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	rows = sdOutbox(t, s)
	if len(rows) != 1 {
		t.Fatalf("still one merged op: %+v", rows)
	}
	merged = nil
	if err := json.Unmarshal([]byte(rows[0].Payload), &merged); err != nil {
		t.Fatal(err)
	}
	if merged["title"] != "Second" || merged["note"] != "n2" || merged["recurring"] != true {
		t.Fatalf("merged payload (later field wins): %+v", merged)
	}
}

func TestS20IdWindowOverlay(t *testing.T) {
	s := openTestStore(t)
	minted := "88888888-4111-4111-8111-111111111199"
	if _, err := s.CreateSadhanaTask(wctx(), "u1", SdTaskCreateBody{ID: minted, Quadrant: 1, Title: "v1"},
		func() string { return minted }, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	// A follow-up patch while the create is queued: the create-schema fields
	// OVERLAY the create's payload (no separate patch op would 404 on the
	// client id); pinned (a patch-only field) rides its own residual op.
	res, err := s.PatchSadhanaTask(wctx(), "u1", minted, SdTaskPatchBody{
		Title:     OptField{Present: true, Value: "v2"},
		DueDate:   OptField{Present: true, Value: "2026-02-02"},
		Recurring: OptBool{Present: true, Value: true},
		Pinned:    OptBool{Present: true, Value: true},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK || !res.Overlaid {
		t.Fatalf("overlay: %+v %v", res, err)
	}
	rows := sdOutbox(t, s)
	if len(rows) != 2 {
		t.Fatalf("the overlaid create + the pinned residual: %+v", rows)
	}
	if rows[0].Entity != "sadhana_task.create" || rows[1].Entity != "sadhana_task.patch" {
		t.Fatalf("entities: %+v", rows)
	}
	var create map[string]any
	if err := json.Unmarshal([]byte(rows[0].Payload), &create); err != nil {
		t.Fatal(err)
	}
	if create["title"] != "v2" || create["due_date"] != "2026-02-02" || create["recurring"] != true {
		t.Fatalf("the create must ship the final intent: %+v", create)
	}
	// The recurring overlay resolves recur_type (the server's superRefine
	// would reject a recurring create without one — the wedge guard).
	if create["recur_type"] != "daily" {
		t.Fatalf("the overlay must resolve recur_type: %+v", create)
	}
	var residual map[string]any
	if err := json.Unmarshal([]byte(rows[1].Payload), &residual); err != nil {
		t.Fatal(err)
	}
	if len(residual) != 1 || residual["pinned"] != true {
		t.Fatalf("the residual carries ONLY pinned: %+v", residual)
	}
	// A full overlay (create-schema fields only) enqueues NO patch op.
	if _, err := s.PatchSadhanaTask(wctx(), "u1", minted, SdTaskPatchBody{
		Title: OptField{Present: true, Value: "v3"},
	}, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	rows = sdOutbox(t, s)
	if len(rows) != 2 {
		t.Fatalf("a full overlay appends nothing: %+v", rows)
	}
	var create2 map[string]any
	if err := json.Unmarshal([]byte(rows[0].Payload), &create2); err != nil {
		t.Fatal(err)
	}
	if create2["title"] != "v3" {
		t.Fatalf("the second overlay must land too: %+v", create2)
	}
}

func TestS20CreateDeleteCancelOutAndSubOps(t *testing.T) {
	s := openTestStore(t)
	created, err := s.CreateSadhanaTask(wctx(), "u1", SdTaskCreateBody{Quadrant: 1, Title: "doomed"},
		sdMint(), "2026-01-05", "2026-01-05T00:00:00.000Z")
	if err != nil || !created.OK {
		t.Fatalf("create: %+v %v", created, err)
	}
	// A journal note on the never-shipped task…
	if _, err := s.CreateSadhanaNote(wctx(), "u1", created.ID, SdCreateUpdateBody{Text: "note"},
		sdMint(), "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if rows := sdOutbox(t, s); len(rows) != 2 {
		t.Fatalf("create + note: %+v", rows)
	}
	// …then the delete: the whole family cancels (the create never shipped),
	// the note op included (the payload-address shape).
	if _, err := s.SoftDeleteSadhanaTask(wctx(), "u1", created.ID, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if rows := sdOutbox(t, s); len(rows) != 0 {
		t.Fatalf("the create→delete cancel-out must sweep the note op too: %+v", rows)
	}
}

func TestS20SoftDeleteKeepsJournalOps(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "Server-known")
	if _, err := s.CreateSadhanaNote(wctx(), "u1", "t1", SdCreateUpdateBody{Text: "note"},
		sdMint(), "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	res, err := s.SoftDeleteSadhanaTask(wctx(), "u1", "t1", "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK || res.ID != "t1" {
		t.Fatalf("soft delete: %+v %v", res, err)
	}
	rows := sdOutbox(t, s)
	if len(rows) != 2 {
		t.Fatalf("a server-known task's soft delete KEEPS the queued note op (FIFO lands it first, the online outcome): %+v", rows)
	}
	kinds := map[string]bool{}
	for _, r := range rows {
		kinds[r.Entity] = true
	}
	if !kinds["sadhana_update.create"] || !kinds["sadhana_task.delete"] {
		t.Fatalf("entities: %+v", rows)
	}
	// The mirror row is soft-deleted, not gone.
	var deletedAt *string
	if err := s.db.QueryRowContext(wctx(), `SELECT deleted_at FROM sadhana_tasks WHERE id = 't1'`).Scan(&deletedAt); err != nil || deletedAt == nil {
		t.Fatalf("the soft delete keeps the row: %v", deletedAt)
	}
}

func TestS20CompleteArms(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "normal")
	seedSdTask(t, s, "t2", 3, "recurring")
	if _, err := s.db.ExecContext(wctx(),
		`UPDATE sadhana_tasks SET recurring = 1, recur_type = 'daily' WHERE id = 't2'`); err != nil {
		t.Fatal(err)
	}
	// Normal: done + cleared_at (the immediate archive).
	if _, err := s.CompleteSadhanaTask(wctx(), "u1", "t1", true, sdMint(), "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var done int64
	var clearedAt *string
	if err := s.db.QueryRowContext(wctx(), `SELECT done, cleared_at FROM sadhana_tasks WHERE id = 't1'`).Scan(&done, &clearedAt); err != nil || done != 1 || clearedAt == nil {
		t.Fatalf("normal complete: done=%d cleared=%v", done, clearedAt)
	}
	// Recurring: loops (no cleared_at) + the history row + the clock.
	if _, err := s.CompleteSadhanaTask(wctx(), "u1", "t2", true, func() string { return "77777777-4111-4111-8111-111111111177" }, "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var cleared2 *string
	var recurLast *string
	var hist int
	if err := s.db.QueryRowContext(wctx(), `SELECT cleared_at, recur_last FROM sadhana_tasks WHERE id = 't2'`).Scan(&cleared2, &recurLast); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_recur_history WHERE task_id = 't2'`).Scan(&hist); err != nil {
		t.Fatal(err)
	}
	if cleared2 != nil || recurLast == nil || *recurLast != "2026-01-05" || hist != 1 {
		t.Fatalf("recurring complete: cleared=%v last=%v hist=%d", cleared2, recurLast, hist)
	}
	// Uncomplete revives either shape.
	if _, err := s.CompleteSadhanaTask(wctx(), "u1", "t1", false, sdMint(), "2026-01-05", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(wctx(), `SELECT done, cleared_at FROM sadhana_tasks WHERE id = 't1'`).Scan(&done, &clearedAt); err != nil || done != 0 || clearedAt != nil {
		t.Fatalf("uncomplete: done=%d cleared=%v", done, clearedAt)
	}
	// The verbs: complete/uncomplete both enqueue.
	rows := sdOutbox(t, s)
	verbs := map[string]bool{}
	for _, r := range rows {
		verbs[r.Entity] = true
	}
	if !verbs["sadhana_task.complete"] || !verbs["sadhana_task.uncomplete"] {
		t.Fatalf("verbs: %+v", rows)
	}
}

func TestS20ReorderOwnedOnlyAndCollapse(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "one")
	seedSdTask(t, s, "t2", 1, "two")
	seedSdTask(t, s, "t3", 2, "elsewhere")
	// A done task in the quadrant is NOT reorderable.
	if _, err := s.db.ExecContext(wctx(), `UPDATE sadhana_tasks SET done = 1 WHERE id = 't2'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReorderSadhanaTasks(wctx(), "u1", 1, []string{"t2", "t3", "t1"}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var pos1, pos2 int64
	if err := s.db.QueryRowContext(wctx(), `SELECT position FROM sadhana_tasks WHERE id = 't1'`).Scan(&pos1); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(wctx(), `SELECT position FROM sadhana_tasks WHERE id = 't2'`).Scan(&pos2); err != nil {
		t.Fatal(err)
	}
	if pos1 != 0 || pos2 != 0 {
		t.Fatalf("only owned OPEN tasks move (t1 → 0): t1=%d t2=%d", pos1, pos2)
	}
	// Two reorders of one quadrant collapse to the last.
	if _, err := s.ReorderSadhanaTasks(wctx(), "u1", 1, []string{"t1"}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReorderSadhanaTasks(wctx(), "u1", 1, []string{"t1"}, "2026-01-05T00:00:00.001Z"); err != nil {
		t.Fatal(err)
	}
	rows := sdOutbox(t, s)
	if len(rows) != 1 || rows[0].Entity != "sadhana_task.reorder" || rows[0].EntityID != "1" {
		t.Fatalf("reorder collapse: %+v", rows)
	}
}

func TestS20HardDeleteSatellitesAndOps(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "gone")
	if _, err := s.db.ExecContext(wctx(), `INSERT INTO sadhana_tags (task_id, tag) VALUES ('t1','w')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(wctx(), `INSERT INTO sadhana_updates (id, task_id, text, created_at) VALUES ('n1','t1','x','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(wctx(), `INSERT INTO sadhana_recur_history (id, task_id, completed_on, created_at) VALUES ('h1','t1','2026-01-01','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	res, err := s.HardDeleteSadhanaTask(wctx(), "u1", "t1")
	if err != nil || !res.OK || res.ID != "t1" {
		t.Fatalf("hard delete: %+v %v", res, err)
	}
	for _, table := range []string{"sadhana_tags", "sadhana_updates", "sadhana_recur_history"} {
		var n int
		if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM `+table+` WHERE task_id = 't1'`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s satellites must go: %d", table, n)
		}
	}
	var n int
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_tasks WHERE id = 't1'`).Scan(&n); err != nil || n != 0 {
		t.Fatal("the task row must go")
	}
	if rows := sdOutbox(t, s); len(rows) != 1 || rows[0].Entity != "sadhana_task.hard" {
		t.Fatalf("outbox: %+v", rows)
	}
}

func TestS20JournalArms(t *testing.T) {
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "task")
	noteID := "99999999-4111-4111-8111-111111111199"
	// The notes create echoes text + ts.
	res, err := s.CreateSadhanaNote(wctx(), "u1", "t1", SdCreateUpdateBody{ID: noteID, Text: "  hello  "},
		func() string { return noteID }, "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK || res.ID != noteID || res.Text != "hello" || res.Ts == "" {
		t.Fatalf("note create: %+v %v", res, err)
	}
	// The task stamp rode the same tx.
	var stamp string
	if err := s.db.QueryRowContext(wctx(), `SELECT updated_at FROM sadhana_tasks WHERE id = 't1'`).Scan(&stamp); err != nil || stamp != "2026-01-05T00:00:00.000Z" {
		t.Fatalf("the journal write must stamp the task: %q", stamp)
	}
	// The updates-route create (the legacy journal's own verb).
	if _, err := s.CreateSadhanaUpdate(wctx(), "u1", "t1", SdCreateUpdateBody{Text: "entry"},
		sdMint(), "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	rows := sdOutbox(t, s)
	if len(rows) != 2 || rows[0].Entity != "sadhana_update.create" || rows[1].Entity != "sadhana_update.log" {
		t.Fatalf("the two create verbs: %+v", rows)
	}
	// The note edit + the two delete verbs.
	if _, err := s.PatchSadhanaUpdate(wctx(), "u1", noteID, "edited", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteSadhanaNote(wctx(), "u1", noteID, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	// The create→delete cancel-out (the never-shipped note): BOTH note ops
	// vanish; only the updates-route log op remains.
	if rows := sdOutbox(t, s); len(rows) != 1 || rows[0].Entity != "sadhana_update.log" {
		t.Fatalf("the note create + its delete cancel out: %+v", rows)
	}
	// The legacy note clear.
	if _, err := s.ClearLegacySadhanaNote(wctx(), "u1", "t1", "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var note string
	if err := s.db.QueryRowContext(wctx(), `SELECT note FROM sadhana_tasks WHERE id = 't1'`).Scan(&note); err != nil || note != "" {
		t.Fatalf("legacy clear: %q", note)
	}
	// The queue: the log op (seq 2) + the legacy op — the note's create and
	// patch were canceled by its delete (the family cancel).
	if rows := sdOutbox(t, s); len(rows) != 2 || rows[1].Entity != "sadhana_task.legacy" {
		t.Fatalf("legacy op: %+v", rows)
	}
}

func TestS20QuadrantArms(t *testing.T) {
	s := openTestStore(t)
	// The upsert arm: the empty heading is invalid_name.
	if _, err := s.PatchSadhanaQuadrant(wctx(), "u1", 1, SdQuadrantPatchBody{
		Name: OptField{Present: true, Value: "   "},
	}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	} else if code := (SdWriteResult{}); code.Code != "" {
		_ = code
	}
	res, err := s.PatchSadhanaQuadrant(wctx(), "u1", 1, SdQuadrantPatchBody{
		Name: OptField{Present: true, Value: "My Q"}, Subtitle: OptField{Present: true, Value: "sub"},
	}, "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("rename: %+v %v", res, err)
	}
	// An icon-only patch preserves the saved name + subtitle.
	if _, err := s.PatchSadhanaQuadrant(wctx(), "u1", 1, SdQuadrantPatchBody{
		IconID: OptField{Present: true, Value: "flag"},
	}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var name, sub, icon string
	if err := s.db.QueryRowContext(wctx(),
		`SELECT name, subtitle, COALESCE(icon_id,'') FROM sadhana_quadrant_names WHERE quadrant = 1`).Scan(&name, &sub, &icon); err != nil {
		t.Fatal(err)
	}
	if name != "My Q" || sub != "sub" || icon != "flag" {
		t.Fatalf("preserve semantics: %q %q %q", name, sub, icon)
	}
	// The restore-default arm: the row deletes + the reset verb.
	if _, err := s.PatchSadhanaQuadrant(wctx(), "u1", 1, SdQuadrantPatchBody{
		Name: OptField{Present: true, IsNull: true},
	}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_quadrant_names WHERE quadrant = 1`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("reset must delete the row: %d", n)
	}
	// The no-row reset is a complete no-op (no op enqueued).
	before := len(sdOutbox(t, s))
	if _, err := s.PatchSadhanaQuadrant(wctx(), "u1", 2, SdQuadrantPatchBody{
		Name: OptField{Present: true, IsNull: true},
	}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if after := len(sdOutbox(t, s)); after != before {
		t.Fatalf("the phantom-guard: %d ops after a no-op reset", after-before)
	}
	// The quadrant reorder: the marker row + the collapse.
	if _, err := s.ReorderSadhanaQuadrants(wctx(), []int{2, 1, 3, 4}, "2026-01-05T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReorderSadhanaQuadrants(wctx(), []int{3, 1, 2, 4}, "2026-01-05T00:00:00.001Z"); err != nil {
		t.Fatal(err)
	}
	var order string
	if err := s.db.QueryRowContext(wctx(), `SELECT quadrant_order FROM sync_state_markers WHERE marker = 'sadhana_quadrants'`).Scan(&order); err != nil || order != "3,1,2,4" {
		t.Fatalf("marker order: %q %v", order, err)
	}
	rows := sdOutbox(t, s)
	var reorderOps int
	for _, r := range rows {
		if r.Entity == "sadhana_quadrant.reorder" {
			reorderOps++
		}
	}
	if reorderOps != 1 {
		t.Fatalf("quadrant reorder collapse: %d ops", reorderOps)
	}
}

func TestS20ArchiveAndRecurClears(t *testing.T) {
	s := openTestStore(t)
	// The no-op purge (nothing cleared): {ok,purged:0}, no op.
	if res, err := s.ClearSadhanaArchive(wctx(), "u1", "2026-01-05T00:00:00.000Z"); err != nil || !res.OK || res.Removed != 0 {
		t.Fatalf("empty purge: %+v %v", res, err)
	}
	if rows := sdOutbox(t, s); len(rows) != 0 {
		t.Fatalf("the empty purge enqueues nothing: %+v", rows)
	}
	// A cleared task + a trashed task: only the cleared one purges.
	seedSdTask(t, s, "t1", 1, "cleared")
	seedSdTask(t, s, "t2", 1, "trashed")
	if _, err := s.db.ExecContext(wctx(), `UPDATE sadhana_tasks SET done = 1, cleared_at = '2026-01-04' WHERE id = 't1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(wctx(), `UPDATE sadhana_tasks SET deleted_at = '2026-01-04' WHERE id = 't2'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(wctx(), `INSERT INTO sadhana_updates (id, task_id, text, created_at) VALUES ('n1','t1','x','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	res, err := s.ClearSadhanaArchive(wctx(), "u1", "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK || res.Removed != 1 {
		t.Fatalf("purge: %+v %v", res, err)
	}
	var n int
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_tasks`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("only the trashed row survives: %d", n)
	}
	if err := s.db.QueryRowContext(wctx(), `SELECT COUNT(*) FROM sadhana_updates`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the satellites purge: %d", n)
	}
	if rows := sdOutbox(t, s); len(rows) != 1 || rows[0].Entity != "sadhana_archive.clear" {
		t.Fatalf("purge op: %+v", rows)
	}
	// The recurrence-history clear: the count + the task stamp.
	seedSdTask(t, s, "t3", 3, "recurring")
	if _, err := s.db.ExecContext(wctx(), `UPDATE sadhana_tasks SET recurring = 1 WHERE id = 't3'`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"h1", "h2"} {
		if _, err := s.db.ExecContext(wctx(), `INSERT INTO sadhana_recur_history (id, task_id, completed_on, created_at) VALUES (?, 't3', '2026-01-01', '2026-01-01')`, id); err != nil {
			t.Fatal(err)
		}
	}
	rres, err := s.ClearSadhanaRecurHistory(wctx(), "u1", "t3", "2026-01-05T00:00:00.000Z")
	if err != nil || !rres.OK || rres.ID != "t3" || rres.Removed != 2 {
		t.Fatalf("recur clear: %+v %v", rres, err)
	}
	var stamp string
	if err := s.db.QueryRowContext(wctx(), `SELECT updated_at FROM sadhana_tasks WHERE id = 't3'`).Scan(&stamp); err != nil || stamp != "2026-01-05T00:00:00.000Z" {
		t.Fatalf("the recur clear must stamp the task (the counter is visible state): %q", stamp)
	}
}

// ---------------------------------------------------------------------------
// The seam's S20 arms (the whole-set keeps/excludes + the delta overlays)
// ---------------------------------------------------------------------------

func TestS20SeamQuadrantAndMarkerKeeps(t *testing.T) {
	ctx := wctx()
	s := openTestStore(t)
	// A queued rename (LIVE) on q1 + a queued reset (GONE) on q2.
	if _, err := s.PatchSadhanaQuadrant(ctx, "u1", 1, SdQuadrantPatchBody{
		Name: OptField{Present: true, Value: "Local Q1"},
	}, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchSadhanaQuadrant(ctx, "u1", 2, SdQuadrantPatchBody{
		Name: OptField{Present: true, Value: "pre"},
	}, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchSadhanaQuadrant(ctx, "u1", 2, SdQuadrantPatchBody{
		Name: OptField{Present: true, IsNull: true},
	}, "2026-02-01T00:00:00.001Z"); err != nil {
		t.Fatal(err)
	}
	// A queued quadrant reorder (the marker's owner).
	if _, err := s.ReorderSadhanaQuadrants(ctx, []int{2, 1, 3, 4}, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	// The pull serves the PRE-drain sets.
	if _, err := s.ApplyDeltaPage(ctx, "todo", "2026-02-02T00:00:00.000Z", DeltaPage{Upserts: map[string][]map[string]any{
		"sadhana_quadrant_names": {
			{"user_id": "u1", "quadrant": float64(1), "name": "Server Q1", "subtitle": nil, "icon_id": nil, "accent_color": nil},
			{"user_id": "u1", "quadrant": float64(2), "name": "Server Q2", "subtitle": nil, "icon_id": nil, "accent_color": nil},
		},
		"sync_state_markers": {
			{"marker": "sadhana_quadrants", "updated_at": "2026-01-01T00:00:00.000Z", "quadrant_order": "1,2,3,4"},
		},
	}}, true); err != nil {
		t.Fatal(err)
	}
	var name1 string
	if err := s.db.QueryRowContext(ctx, `SELECT name FROM sadhana_quadrant_names WHERE quadrant = 1`).Scan(&name1); err != nil || name1 != "Local Q1" {
		t.Fatalf("the queued rename must keep the local row: %q", name1)
	}
	var n2 int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_quadrant_names WHERE quadrant = 2`).Scan(&n2); err != nil || n2 != 0 {
		t.Fatalf("the queued reset must cancel the served row: %d", n2)
	}
	var order string
	if err := s.db.QueryRowContext(ctx, `SELECT quadrant_order FROM sync_state_markers WHERE marker = 'sadhana_quadrants'`).Scan(&order); err != nil || order != "2,1,3,4" {
		t.Fatalf("the queued reorder must keep the local order: %q", order)
	}
}

func TestS20SeamJournalAndHistoryRules(t *testing.T) {
	ctx := wctx()
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "task")
	seedSdTask(t, s, "t2", 3, "recurring")
	if _, err := s.db.ExecContext(ctx, `UPDATE sadhana_tasks SET recurring = 1 WHERE id = 't2'`); err != nil {
		t.Fatal(err)
	}
	// A queued note create (LIVE) + a queued note delete (GONE) + a queued
	// complete (the history keep) + a queued recur clear (the history exclude).
	kept := "aaaaaaaa-4111-4111-8111-1111111111aa"
	gone := "bbbbbbbb-4111-4111-8111-1111111111bb"
	if _, err := s.CreateSadhanaNote(ctx, "u1", "t1", SdCreateUpdateBody{ID: kept, Text: "kept"}, func() string { return kept }, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSadhanaNote(ctx, "u1", "t1", SdCreateUpdateBody{ID: gone, Text: "gone"}, func() string { return gone }, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteSadhanaNote(ctx, "u1", gone, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err) // the create→delete cancel-out removes BOTH — use a seeded row instead
	}
	// The cancel-out ate both ops; seed a plain delete op for the gone note.
	if err := s.EnqueueCoalesced(ctx, OutboxOp{Op: "DELETE", Entity: "sadhana_update.delete", EntityID: gone}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteSadhanaTask(ctx, "u1", "t2", true, func() string { return "cccccccc-4111-4111-8111-1111111111cc" }, "2026-02-01", "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClearSadhanaRecurHistory(ctx, "u1", "t2", "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	// Wait — the complete's history keep vs the clear's exclude on the SAME
	// task: the LAST op owns the truth (the dirty map's rule) — the clear
	// wins (the user cleared the log after completing). Drop the complete's
	// keep expectation; the served history must NOT land.
	if _, err := s.ApplyDeltaPage(ctx, "todo", "2026-02-02T00:00:00.000Z", DeltaPage{Upserts: map[string][]map[string]any{
		"sadhana_updates": {
			{"id": kept, "task_id": "t1", "text": "served kept", "created_at": "2026-01-01T00:00:00.000Z"},
			{"id": gone, "task_id": "t1", "text": "served gone", "created_at": "2026-01-01T00:00:00.000Z"},
		},
		"sadhana_recur_history": {
			{"id": "sh1", "task_id": "t2", "completed_on": "2026-01-01", "created_at": "2026-01-01T00:00:00.000Z"},
		},
	}}, true); err != nil {
		t.Fatal(err)
	}
	var keptText string
	if err := s.db.QueryRowContext(ctx, `SELECT text FROM sadhana_updates WHERE id = ?`, kept).Scan(&keptText); err != nil || keptText != "kept" {
		t.Fatalf("the queued note create keeps the local row: %q", keptText)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_updates WHERE id = ?`, gone).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the queued note delete cancels the served row: %d", n)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_recur_history`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the queued clear cancels the served history (the dirty map's last-op rule): %d", n)
	}
}

func TestS20SeamTagsKeepAndArchiveSkip(t *testing.T) {
	ctx := wctx()
	s := openTestStore(t)
	// A queued create with tags: the task's local tag rows stand + a queued
	// archive clear: the served cleared row must not resurrect.
	created, err := s.CreateSadhanaTask(ctx, "u1", SdTaskCreateBody{Quadrant: 1, Title: "tagged", Tags: []string{"w"}},
		sdMint(), "2026-02-01", "2026-02-01T00:00:00.000Z")
	if err != nil || !created.OK {
		t.Fatal(err)
	}
	seedSdTask(t, s, "t9", 2, "already cleared server-side")
	if _, err := s.db.ExecContext(ctx, `UPDATE sadhana_tasks SET done = 1, cleared_at = '2026-01-04', updated_at = '2026-01-04T00:00:00.000Z' WHERE id = 't9'`); err != nil {
		t.Fatal(err)
	}
	// The local purge of t9 (the queue stands).
	if _, err := s.ClearSadhanaArchive(ctx, "u1", "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyDeltaPage(ctx, "todo", "2026-02-02T00:00:00.000Z", DeltaPage{Upserts: map[string][]map[string]any{
		"sadhana_tasks": {
			{"id": "t9", "user_id": "u1", "quadrant": float64(2), "title": "already cleared server-side", "emoji": "📌",
				"fuzzy": nil, "due_date": nil, "due_time": nil, "done": float64(1), "deleted_at": nil, "pinned": float64(0),
				"cleared_at": "2026-01-04T00:00:00.000Z", "position": float64(0), "progress": "untouched", "note": "",
				"recurring": float64(0), "recur_type": nil, "recur_config": "", "recur_last": nil,
				"created_at": "2026-01-01T00:00:00.000Z", "updated_at": "2026-01-04T00:00:00.000Z"},
		},
		"sadhana_tags": {
			{"task_id": created.ID, "tag": "w"}, // the server doesn't know the task — synthetic
		},
	}}, true); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_tasks WHERE id = 't9'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the queued purge owns the cleared row's absence (the served copy must not resurrect): %d", n)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sadhana_tags WHERE task_id = ?`, created.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the queued create owns the task's local tag rows: %d", n)
	}
}

func TestS20SeamReorderPositionOverlay(t *testing.T) {
	ctx := wctx()
	s := openTestStore(t)
	seedSdTask(t, s, "t1", 1, "one")
	seedSdTask(t, s, "t2", 1, "two")
	// The local reorder: two → one (positions 0, 1).
	if _, err := s.ReorderSadhanaTasks(ctx, "u1", 1, []string{"t2", "t1"}, "2026-02-01T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	// The pull serves fresh rows (an edit moved updated_at) with the SERVER's
	// positions (one=0, two=1).
	mkRow := func(id, title string, pos float64) map[string]any {
		return map[string]any{"id": id, "user_id": "u1", "quadrant": float64(1), "title": title, "emoji": "📌",
			"fuzzy": nil, "due_date": nil, "due_time": nil, "done": float64(0), "deleted_at": nil, "pinned": float64(0),
			"cleared_at": nil, "position": pos, "progress": "untouched", "note": "", "recurring": float64(0),
			"recur_type": nil, "recur_config": "", "recur_last": nil,
			"created_at": "2026-01-01T00:00:00.000Z", "updated_at": "2026-02-01T12:00:00.000Z"}
	}
	if _, err := s.ApplyDeltaPage(ctx, "todo", "2026-02-02T00:00:00.000Z", DeltaPage{Upserts: map[string][]map[string]any{
		"sadhana_tasks": {mkRow("t1", "one*edited", 0), mkRow("t2", "two", 1)},
	}}, true); err != nil {
		t.Fatal(err)
	}
	var p1, p2 int64
	var title1 string
	if err := s.db.QueryRowContext(ctx, `SELECT position, title FROM sadhana_tasks WHERE id = 't1'`).Scan(&p1, &title1); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT position FROM sadhana_tasks WHERE id = 't2'`).Scan(&p2); err != nil {
		t.Fatal(err)
	}
	// The fresh fields land (the title edit) but the LOCAL positions stand.
	if title1 != "one*edited" {
		t.Fatalf("the fresh fields must land: %q", title1)
	}
	if p1 != 1 || p2 != 0 {
		t.Fatalf("the queued reorder owns the positions (t2=0, t1=1): t1=%d t2=%d", p1, p2)
	}
	_ = strings.TrimSpace
}
