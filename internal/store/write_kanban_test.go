package store

// write_kanban_test.go — the S16 write-core battery: the mirror apply + the
// outbox enqueue riding ONE transaction, the server's own guard arms (the
// codes the handlers map), the sub-op cancelation (the S13 note the write
// path owns), and the coalescing interplay (base_updated_at = the PRE-patch
// stamp; consecutive patches merge through EnqueueCoalesced's own rules).

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func wctx() context.Context { return context.Background() }

// seedWriteProject inserts an owned, live project row for the write cores.
func seedWriteProject(t *testing.T, s *Store, id string) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO projects (id, user_id, title, status, sort_order, latest_note, reminders_enabled, created_at, updated_at)
		 VALUES (?, 'u1', 'Write P', 'developing', 0, '', 0, '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, id); err != nil {
		t.Fatalf("seed project: %v", err)
	}
}

func mustCreateTask(t *testing.T, s *Store, project, title string) string {
	t.Helper()
	mint := func() string { return uuid.NewString() }
	res, err := s.CreateDevTask(wctx(), "u1", project, DevTaskCreateBody{Title: title}, mint, mint, "2026-01-05T00:00:00.000Z")
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if !res.OK {
		t.Fatalf("create task not ok: %s", res.Code)
	}
	return res.ID
}

func outboxEntities(t *testing.T, s *Store) []OutboxEntry {
	t.Helper()
	rows, err := s.ListOutbox(wctx())
	if err != nil {
		t.Fatalf("list outbox: %v", err)
	}
	return rows
}

func TestWriteCreateDevTaskCore(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")

	// The happy create: the mirror row + the outbox op (client id + payload
	// carrying id + project_id) in one write.
	res, err := s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{
		Title:  "First",
		Status: "done", Priority: "high",
		DueAt: OptField{Present: true, Value: "2026-02-01T00:00:00.000Z"},
		Tags:  []string{"UI", "Security"},
	}, func() string { return "88888888-4111-4111-8111-111111111188" }, func() string { return uuid.NewString() }, "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("create: err=%v ok=%v code=%s", err, res.OK, res.Code)
	}
	if res.Duplicate {
		t.Fatal("a fresh create is not a duplicate")
	}
	var title, status, priority, doneAt, dueOrigin, searchTags string
	if err := s.db.QueryRowContext(context.Background(),
		`SELECT title, status, priority, COALESCE(done_at,''), COALESCE(due_origin_at,''), search_tags FROM dev_tasks WHERE id = ?`, res.ID).
		Scan(&title, &status, &priority, &doneAt, &dueOrigin, &searchTags); err != nil {
		t.Fatalf("row read: %v", err)
	}
	if title != "First" || status != "done" || priority != "high" || doneAt != "2026-01-05T00:00:00.000Z" {
		t.Fatalf("row = %s/%s/%s/%s", title, status, priority, doneAt)
	}
	if dueOrigin != "2026-01-05T00:00:00.000Z" {
		t.Fatalf("due_at stamps the origin at first assignment: %s", dueOrigin)
	}
	if searchTags != "Security UI" && searchTags != "UI Security" {
		t.Fatalf("search_tags = %q", searchTags)
	}
	// The tags resolved through find-or-create + linked; the usage counts.
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_task_tags WHERE task_id = ?`, res.ID).Scan(&n); err != nil || n != 2 {
		t.Fatalf("links = %d err=%v", n, err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT usage_count FROM tags WHERE name = 'UI'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("usage = %d err=%v", n, err)
	}
	if len(res.Tags) != 2 {
		t.Fatalf("response tags = %+v", res.Tags)
	}
	// The outbox op: the create shape (id + project_id in the payload).
	ops := outboxEntities(t, s)
	if len(ops) != 1 || ops[0].Entity != "devtask.create" || ops[0].EntityID != res.ID {
		t.Fatalf("outbox = %+v", ops)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(ops[0].Payload), &payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if payload["id"] != res.ID || payload["project_id"] != "p1" || payload["title"] != "First" {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestWriteCreateGuards(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	// A completed sprint + an enabled + a disabled category.
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO sprints (id, project_id, name, started_at, created_at, is_draft, status) VALUES
		 ('sdone','p1','Done','2025-01-01T00:00:00.000Z','2025-01-01T00:00:00.000Z',0,'completed'),
		 ('sopen','p1','Open','2026-01-05T00:00:00.000Z','2026-01-05T00:00:00.000Z',0,'active'),
		 ('sdraft','p1','Draft','2026-01-05T00:00:00.000Z','2026-01-05T00:00:00.000Z',1,NULL)`); err != nil {
		t.Fatalf("seed sprints: %v", err)
	}
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO categories (id, user_id, name, color_fill, color_text, created_at) VALUES
		 ('con','u1','On','#fff','#000','2026-01-01T00:00:00.000Z'),
		 ('coff','u1','Off','#fff','#000','2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed categories: %v", err)
	}
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO project_categories (project_id, category_id) VALUES ('p1','con'), ('p1','coff')`); err != nil {
		t.Fatalf("seed project_categories: %v", err)
	}
	if _, err := s.db.ExecContext(context.Background(), `UPDATE categories SET is_archived = 1 WHERE id = 'coff'`); err != nil {
		t.Fatalf("archive category: %v", err)
	}

	// sprint completed → sprint_completed (a 400 at the route).
	res, err := s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "x", SprintID: OptField{Present: true, Value: "sdone"}},
		func() string { return "88888888-4111-4111-8111-111111111181" }, func() string { return "99999999-4111-4111-8111-111111111191" }, "2026-01-05T00:00:00.000Z")
	if err != nil || res.OK || res.Code != WriteSprintCompleted {
		t.Fatalf("completed sprint: %+v err=%v", res, err)
	}
	// a foreign sprint → invalid_input.
	res, _ = s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "x", SprintID: OptField{Present: true, Value: "nope"}},
		func() string { return "88888888-4111-4111-8111-111111111182" }, func() string { return "99999999-4111-4111-8111-111111111192" }, "2026-01-05T00:00:00.000Z")
	if res.OK || res.Code != WriteInvalidInput {
		t.Fatalf("foreign sprint: %+v", res)
	}
	// an archived-elsewhere category → invalid_input.
	res, _ = s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "x", CategoryID: OptField{Present: true, Value: "coff"}},
		func() string { return "88888888-4111-4111-8111-111111111183" }, func() string { return "99999999-4111-4111-8111-111111111193" }, "2026-01-05T00:00:00.000Z")
	if res.OK || res.Code != WriteInvalidInput {
		t.Fatalf("disabled category: %+v", res)
	}
	// the DEFAULTING arm: no sprint key → the draft sprint wins.
	res, err = s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "d"},
		func() string { return "88888888-4111-4111-8111-111111111184" }, func() string { return "99999999-4111-4111-8111-111111111194" }, "2026-01-05T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("defaulting create: %+v err=%v", res, err)
	}
	var sprint string
	if err := s.db.QueryRowContext(context.Background(), `SELECT COALESCE(sprint_id,'') FROM dev_tasks WHERE id = ?`, res.ID).Scan(&sprint); err != nil || sprint != "sdraft" {
		t.Fatalf("default = %q err=%v (want sdraft)", sprint, err)
	}
	// the empty-draft → open-sprint arm.
	if _, err := s.db.ExecContext(context.Background(), `UPDATE sprints SET is_draft = 0 WHERE id = 'sdraft'`); err != nil {
		t.Fatalf("undraft: %v", err)
	}
	res, _ = s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "d2"},
		func() string { return "88888888-4111-4111-8111-111111111185" }, func() string { return "99999999-4111-4111-8111-111111111195" }, "2026-01-05T00:00:00.000Z")
	if !res.OK {
		t.Fatalf("open create: %+v", res)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COALESCE(sprint_id,'') FROM dev_tasks WHERE id = ?`, res.ID).Scan(&sprint); err != nil || sprint != "sopen" {
		t.Fatalf("open default = %q err=%v (want sopen)", sprint, err)
	}
	// an explicit null sprint stays null.
	res, _ = s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "d3", SprintID: OptField{Present: true, IsNull: true}},
		func() string { return "88888888-4111-4111-8111-111111111186" }, func() string { return "99999999-4111-4111-8111-111111111196" }, "2026-01-05T00:00:00.000Z")
	if !res.OK {
		t.Fatalf("null create: %+v", res)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COALESCE(sprint_id,'') FROM dev_tasks WHERE id = ?`, res.ID).Scan(&sprint); err != nil || sprint != "" {
		t.Fatalf("null sprint = %q err=%v", sprint, err)
	}

	// The replay: the same user + same id → the duplicate shape; a FOREIGN
	// id (another user's row) → id_conflict.
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO projects (id, user_id, title, status, sort_order, latest_note, reminders_enabled, created_at, updated_at)
		 VALUES ('p2','u2','Other','developing',0,'',0,'2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(context.Background(),
		`INSERT INTO dev_tasks (id, project_id, title, status, priority, sort_order, created_at, updated_at)
		 VALUES ('t777','p2','theirs','idea','medium',0,'2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	res, _ = s.CreateDevTask(wctx(), "u2", "p2", DevTaskCreateBody{ID: res.ID, Title: "steal"},
		func() string { return "88888888-4111-4111-8111-111111111187" }, func() string { return "99999999-4111-4111-8111-111111111197" }, "2026-01-05T00:00:00.000Z")
	if res.OK || res.Code != WriteIDConflict {
		t.Fatalf("foreign id: %+v", res)
	}
	res2, _ := s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{ID: res.ID, Title: "replay"},
		func() string { return "88888888-4111-4111-8111-111111111188" }, func() string { return "99999999-4111-4111-8111-111111111198" }, "2026-01-05T00:00:00.000Z")
	_ = res2
	// NOTE: res.ID was consumed by the foreign attempt above; the real replay
	// check rides its own id:
	first, _ := s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{Title: "replayable"},
		func() string { return "88888888-4111-4111-8111-111111111189" }, func() string { return "99999999-4111-4111-8111-111111111199" }, "2026-01-05T00:00:00.000Z")
	if !first.OK {
		t.Fatalf("pre-replay create: %+v", first)
	}
	rep, err := s.CreateDevTask(wctx(), "u1", "p1", DevTaskCreateBody{ID: first.ID, Title: "replay"},
		func() string { return "88888888-4111-4111-8111-111111111190" }, func() string { return "99999999-4111-4111-8111-111111111190" }, "2026-01-05T00:00:00.000Z")
	if err != nil || !rep.OK || !rep.Duplicate || rep.ID != first.ID {
		t.Fatalf("replay = %+v err=%v (want duplicate)", rep, err)
	}
}

func TestWritePatchDevTaskCore(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Patch me")

	// done_at enter; the deadline origin rules; the base = the PRE-patch stamp.
	res, err := s.PatchDevTask(wctx(), "u1", id, DevTaskPatchBody{
		Title: "Patched", Status: "done",
		DueAt: OptField{Present: true, Value: "2026-03-01T00:00:00.000Z"},
	}, func() string { return "99999999-4111-4111-8111-333333333301" }, "2026-01-06T00:00:00.000Z")
	if err != nil || !res.OK {
		t.Fatalf("patch: err=%v res=%+v", err, res)
	}
	if res.TagsSet {
		t.Fatal("a body without a tags array must not set the tags key")
	}
	var doneAt, dueAt, dueOrigin string
	if err := s.db.QueryRowContext(context.Background(),
		`SELECT COALESCE(done_at,''), COALESCE(due_at,''), COALESCE(due_origin_at,'') FROM dev_tasks WHERE id = ?`, id).
		Scan(&doneAt, &dueAt, &dueOrigin); err != nil {
		t.Fatal(err)
	}
	if doneAt != "2026-01-06T00:00:00.000Z" || dueAt != "2026-03-01T00:00:00.000Z" || dueOrigin != "2026-01-06T00:00:00.000Z" {
		t.Fatalf("done=%s due=%s origin=%s", doneAt, dueAt, dueOrigin)
	}
	// value→different value PRESERVES the origin.
	if _, err := s.PatchDevTask(wctx(), "u1", id, DevTaskPatchBody{DueAt: OptField{Present: true, Value: "2026-04-01T00:00:00.000Z"}},
		func() string { return "x" }, "2026-01-07T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COALESCE(due_origin_at,'') FROM dev_tasks WHERE id = ?`, id).Scan(&dueOrigin); err != nil || dueOrigin != "2026-01-06T00:00:00.000Z" {
		t.Fatalf("origin preserved = %q", dueOrigin)
	}
	// value→null CLEARS both.
	if _, err := s.PatchDevTask(wctx(), "u1", id, DevTaskPatchBody{DueAt: OptField{Present: true, IsNull: true}},
		func() string { return "x" }, "2026-01-08T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	var dueNull, originNull *string
	if err := s.db.QueryRowContext(context.Background(), `SELECT due_at, due_origin_at FROM dev_tasks WHERE id = ?`, id).Scan(&dueNull, &originNull); err != nil || dueNull != nil || originNull != nil {
		t.Fatalf("cleared: %v %v err=%v", dueNull, originNull, err)
	}

	// The tags replace-set rides the PATCH; the response carries the FINAL set.
	res, err = s.PatchDevTask(wctx(), "u1", id, DevTaskPatchBody{Title: "Retagged", Tags: []string{"alpha"}},
		func() string { return "77777777-4111-4111-8111-444444444401" }, "2026-01-09T00:00:00.000Z")
	if err != nil || !res.OK || !res.TagsSet || len(res.Tags) != 1 || res.Tags[0].Name != "alpha" {
		t.Fatalf("tag patch: err=%v res=%+v", err, res)
	}

	// Consecutive patches merge into the task's LAST queued patch op (the
	// coalescing rule the write path rides): patch 1 (title) + patch 2
	// (status) overlay onto it — no new rows, later field wins.
	before := len(outboxEntities(t, s))
	for _, b := range []DevTaskPatchBody{
		{Title: "merge-a"},
		{Status: "in_progress"},
	} {
		if _, err := s.PatchDevTask(wctx(), "u1", id, b, func() string { return "x" }, "2026-01-10T00:00:00.000Z"); err != nil {
			t.Fatal(err)
		}
	}
	ops := outboxEntities(t, s)
	if len(ops) != before {
		t.Fatalf("consecutive patches must merge into the standing patch op (no new rows), %d → %d", before, len(ops))
	}
	var merged map[string]any
	_ = json.Unmarshal([]byte(ops[len(ops)-1].Payload), &merged)
	if merged["title"] != "merge-a" || merged["status"] != "in_progress" || merged["tags"] == nil {
		t.Fatalf("merged payload = %+v (the earlier fields must survive, later wins)", merged)
	}

	// The empty patch: {ok:true} with no tags key — no op, no apply.
	nops := len(outboxEntities(t, s))
	if res, err := s.PatchDevTask(wctx(), "u1", id, DevTaskPatchBody{}, func() string { return "x" }, "2026-01-11T00:00:00.000Z"); err != nil || !res.OK || res.TagsSet {
		t.Fatalf("empty patch: err=%v res=%+v", err, res)
	}
	if len(outboxEntities(t, s)) != nops {
		t.Fatal("the empty patch must not enqueue")
	}
}

func TestWriteDeleteCancelsSubOps(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Doomed")
	other := mustCreateTask(t, s, "p1", "Survivor")

	// Queued sub-ops: a tag.remove composite + a blocker-side dep.add.
	if err := s.EnqueueCoalesced(wctx(), OutboxOp{Op: "DELETE", Entity: "devtask.tag.remove", EntityID: id + ":g1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.EnqueueCoalesced(wctx(), OutboxOp{Op: "POST", Entity: "devtask.dep.add", EntityID: other, Payload: `{"blocker_id":"` + id + `"}`}); err != nil {
		t.Fatal(err)
	}
	if code, err := s.DeleteDevTask(wctx(), "u1", id, "2026-01-12T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("delete: code=%s err=%v", code, err)
	}
	for _, op := range outboxEntities(t, s) {
		if op.Entity == "devtask.delete" && op.EntityID == id {
			continue // the delete itself (the real op we wanted)
		}
		if strings.Contains(op.EntityID, id) {
			t.Fatalf("a queued op referencing the deleted task survived: %+v", op)
		}
		if strings.Contains(op.Payload, id) {
			t.Fatalf("a queued op PAYLOAD-referencing the deleted task survived (the blocker-side wedge): %+v", op)
		}
	}
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_tasks WHERE id = ?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the task must be gone: %d err=%v", n, err)
	}

	// create → delete of a never-synced item cancels to nothing.
	fresh := mustCreateTask(t, s, "p1", "Never synced")
	before := len(outboxEntities(t, s))
	if code, err := s.DeleteDevTask(wctx(), "u1", fresh, "2026-01-13T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("cancel delete: %s %v", code, err)
	}
	if ops := outboxEntities(t, s); len(ops) != before-1 {
		t.Fatalf("create→delete must cancel the create (and enqueue nothing), %d → %d", before, len(ops))
	}
}

func TestWriteReorderArchiveClear(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	a := mustCreateTask(t, s, "p1", "A")
	b := mustCreateTask(t, s, "p1", "B")
	// Make both done + linked to a tag, then archive-done.
	if _, err := s.PatchDevTask(wctx(), "u1", a, DevTaskPatchBody{Status: "done", Tags: []string{"keep"}},
		func() string { return "55555555-4111-4111-8111-555555555501" }, "2026-01-14T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchDevTask(wctx(), "u1", b, DevTaskPatchBody{Status: "done", Tags: []string{"keep"}},
		func() string { return "55555555-4111-4111-8111-555555555502" }, "2026-01-14T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}

	// reorder: sort_order = the array index + the stamp on every moved row.
	if code, err := s.ReorderDevTasks(wctx(), "u1", "p1", []string{b, a}, "2026-01-15T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("reorder: %s %v", code, err)
	}
	var sb, sa int64
	if err := s.db.QueryRowContext(context.Background(), `SELECT sort_order FROM dev_tasks WHERE id = ?`, b).Scan(&sb); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT sort_order FROM dev_tasks WHERE id = ?`, a).Scan(&sa); err != nil {
		t.Fatal(err)
	}
	if sb != 0 || sa != 1 {
		t.Fatalf("order: b=%d a=%d", sb, sa)
	}
	// a second reorder collapses to the last (one standing op).
	if code, err := s.ReorderDevTasks(wctx(), "u1", "p1", []string{a, b}, "2026-01-16T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatal(err)
	}
	var reorderOps int
	for _, op := range outboxEntities(t, s) {
		if op.Entity == "devtask.reorder" {
			reorderOps++
		}
	}
	if reorderOps != 1 {
		t.Fatalf("reorders must collapse to one op, has %d", reorderOps)
	}

	// archive-done: the done tasks move with their label snapshots.
	n, code, err := s.ArchiveDoneDevTasks(wctx(), "u1", "p1", "2026-01-17T00:00:00.000Z")
	if err != nil || code != WriteOK || n != 2 {
		t.Fatalf("archive-done: n=%d code=%s err=%v", n, code, err)
	}
	var tags string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tags FROM project_archives WHERE id = ?`, a).Scan(&tags); err != nil || !strings.Contains(tags, `"name":"keep"`) {
		t.Fatalf("archive tags = %q err=%v", tags, err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_tasks WHERE project_id = 'p1'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the board must be empty: %d", n)
	}
	// the empty arm: nothing to do, no op.
	if n, code, err := s.ArchiveDoneDevTasks(wctx(), "u1", "p1", "2026-01-18T00:00:00.000Z"); err != nil || code != WriteOK || n != 0 {
		t.Fatalf("empty archive-done: %d %s %v", n, code, err)
	}

	// clear-done on a fresh done task: hard delete + the sub-op cancel.
	c := mustCreateTask(t, s, "p1", "C done")
	if _, err := s.PatchDevTask(wctx(), "u1", c, DevTaskPatchBody{Status: "done"}, func() string { return "x" }, "2026-01-19T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	if err := s.EnqueueCoalesced(wctx(), OutboxOp{Op: "DELETE", Entity: "devtask.tag.remove", EntityID: c + ":g9"}); err != nil {
		t.Fatal(err)
	}
	if n, code, err := s.ClearDoneDevTasks(wctx(), "u1", "p1", "2026-01-20T00:00:00.000Z"); err != nil || code != WriteOK || n != 1 {
		t.Fatalf("clear-done: %d %s %v", n, code, err)
	}
	// clear-done cancels the SUB-RESOURCE ops (the tag.remove composite) but
	// NOT the item's own family ops — FIFO ships the create + the done-patch
	// first, the server's clear then hard-deletes the done rows (the item
	// briefly exists server-side, exactly like the live flow).
	for _, op := range outboxEntities(t, s) {
		if !strings.HasPrefix(op.Entity, "devtask.") || strings.Count(op.Entity, ".") < 2 {
			continue // only the sub-resource families must be gone
		}
		if strings.Contains(op.EntityID, c) {
			t.Fatalf("clear-done must cancel %s's sub-ops: %+v", c, op)
		}
	}
}

func TestWriteLinkCores(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Linked")
	other := mustCreateTask(t, s, "p1", "Other")

	// tag add: find-or-create by name + link + the op's payload shape.
	_, code, err := s.AddTaskTag(wctx(), "u1", id, "uiux", "#84fab0", func() string { return "33333333-4111-4111-8111-666666666601" }, "2026-01-21T00:00:00.000Z")
	if err != nil || code != WriteOK {
		t.Fatalf("add tag: %s %v", code, err)
	}
	var payload map[string]any
	for _, op := range outboxEntities(t, s) {
		if op.Entity == "devtask.tag.add" {
			_ = json.Unmarshal([]byte(op.Payload), &payload)
			if op.EntityID != id {
				t.Fatalf("tag.add's entity_id = %q (want the task)", op.EntityID)
			}
		}
	}
	if payload["name"] != "uiux" || payload["color"] != "#84fab0" {
		t.Fatalf("tag.add payload = %+v", payload)
	}
	// the same name again: NOCASE find, the same tag, no duplicate row.
	_, _, err = s.AddTaskTag(wctx(), "u1", id, "UIUX", "", func() string { return "should-not-matter" }, "2026-01-22T00:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}
	var links int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_task_tags WHERE task_id = ?`, id).Scan(&links); err != nil || links != 1 {
		t.Fatalf("links after re-add = %d", links)
	}

	// tag remove: the idempotent no-op writes nothing.
	before := len(outboxEntities(t, s))
	if code, err := s.RemoveTaskTag(wctx(), "u1", id, "absent-tag", "2026-01-23T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("no-op remove: %s %v", code, err)
	}
	if len(outboxEntities(t, s)) != before {
		t.Fatal("the no-op unlink must not enqueue")
	}

	// deps: self → invalid; cross-project → invalid; cycle → cycle; the
	// idempotent re-add → existing.
	if _, code, err := s.AddTaskDep(wctx(), "u1", id, id, "2026-01-24T00:00:00.000Z"); err != nil || code != WriteInvalidInput {
		t.Fatalf("self dep: %s %v", code, err)
	}
	if _, code, err := s.AddTaskDep(wctx(), "u1", id, "foreign", "2026-01-24T00:00:00.000Z"); err != nil || code != WriteInvalidInput {
		t.Fatalf("foreign dep: %s %v", code, err)
	}
	if existing, code, err := s.AddTaskDep(wctx(), "u1", id, other, "2026-01-25T00:00:00.000Z"); err != nil || code != WriteOK || existing {
		t.Fatalf("dep add: existing=%v code=%s err=%v", existing, code, err)
	}
	// other→id, then closing the loop id→other must 409 cycle.
	if _, code, err := s.AddTaskDep(wctx(), "u1", other, id, "2026-01-26T00:00:00.000Z"); err != nil || code != WriteCycle {
		t.Fatalf("cycle: %s %v", code, err)
	}
	// the re-add of the same edge → existing:true, nothing written.
	if existing, code, err := s.AddTaskDep(wctx(), "u1", id, other, "2026-01-27T00:00:00.000Z"); err != nil || code != WriteOK || !existing {
		t.Fatalf("re-add: existing=%v code=%s err=%v", existing, code, err)
	}
	// the remove: the no-op gate, then the real one.
	before = len(outboxEntities(t, s))
	if code, err := s.RemoveTaskDep(wctx(), "u1", id, "absent", "2026-01-28T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("no-op dep remove: %s %v", code, err)
	}
	if len(outboxEntities(t, s)) != before {
		t.Fatal("the no-op dep remove must not enqueue")
	}
	if code, err := s.RemoveTaskDep(wctx(), "u1", id, other, "2026-01-29T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("dep remove: %s %v", code, err)
	}
	var deps int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_task_deps`).Scan(&deps); err != nil || deps != 0 {
		t.Fatalf("deps after remove = %d (the cycle was rejected — the one edge is gone)", deps)
	}
}

func TestWriteLabelCores(t *testing.T) {
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Labeled")

	// create: the default color; the exact duplicate refuses.
	t1, code, err := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "red"}, func() string { return "22222222-4111-4111-8111-777777777701" }, "2026-01-30T00:00:00.000Z")
	if err != nil || code != WriteOK {
		t.Fatalf("create tag: %s %v", code, err)
	}
	var color string
	if err := s.db.QueryRowContext(context.Background(), `SELECT color FROM tags WHERE id = ?`, t1).Scan(&color); err != nil || color != "#f6d365" {
		t.Fatalf("default color = %q", color)
	}
	if _, code, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "red"}, func() string { return "x" }, "2026-01-31T00:00:00.000Z"); code != WriteDuplicateTag {
		t.Fatalf("duplicate tag: %s", code)
	}
	// The case-SENSITIVE unique (the server's own constraint): RED differs
	// from red — it lands as its own row (the case twins coexist, exactly
	// like the server's BINARY UNIQUE).
	redCase, code, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "RED"}, func() string { return "22222222-4111-4111-8111-777777777702" }, "2026-02-01T00:00:00.000Z")
	if code != WriteOK {
		t.Fatalf("case-differing tag: %s", code)
	}

	// link a task to red; then a rename onto RED (NOCASE collision) merges.
	if _, code, err := s.AddTaskTag(wctx(), "u1", id, "red", "", func() string { return "x" }, "2026-02-02T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("link red: %s %v", code, err)
	}
	var redID string
	if err := s.db.QueryRowContext(context.Background(), `SELECT id FROM tags WHERE name = 'red'`).Scan(&redID); err != nil {
		t.Fatal(err)
	}
	// the rename-collision target is the case-twin RED (NOCASE collision).
	red2 := redCase
	patch, err := s.PatchTag(wctx(), "u1", redID, TagPatchBody{Name: "RED"}, func() string { return "x" }, "2026-02-03T00:00:00.000Z")
	if err != nil || !patch.OK || patch.MergedInto != red2 {
		t.Fatalf("rename-collision merge = %+v err=%v (want merged into RED)", patch, err)
	}
	// the merge retargeted the link + removed the source.
	var links int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_task_tags WHERE tag_id = ?`, red2).Scan(&links); err != nil || links != 1 {
		t.Fatalf("the merge must retarget the link to RED: %d", links)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM tags WHERE id = ?`, redID).Scan(&links); err != nil || links != 0 {
		t.Fatalf("the merge must delete the source: %d", links)
	}

	// the used-delete refuses without force; cascades with it.
	if _, code, _ := s.DeleteTag(wctx(), "u1", red2, false, func() string { return "x" }, "2026-02-04T00:00:00.000Z"); code != WriteTagInUse {
		t.Fatalf("in-use delete: %s", code)
	}
	n, code, err := s.DeleteTag(wctx(), "u1", red2, true, func() string { return "x" }, "2026-02-05T00:00:00.000Z")
	if err != nil || code != WriteOK || n != 1 {
		t.Fatalf("force delete: n=%d code=%s err=%v", n, code, err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_task_tags`).Scan(&links); err != nil || links != 0 {
		t.Fatalf("the cascade dropped the link: %d", links)
	}

	// the create→delete cancelation for a never-synced tag.
	t3, code, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "gone-soon"}, func() string { return "22222222-4111-4111-8111-777777777704" }, "2026-02-06T00:00:00.000Z")
	if code != WriteOK {
		t.Fatalf("create gone-soon: %s", code)
	}
	before := len(outboxEntities(t, s))
	if _, code, _ := s.DeleteTag(wctx(), "u1", t3, false, func() string { return "x" }, "2026-02-07T00:00:00.000Z"); code != WriteOK {
		t.Fatalf("delete fresh tag: %s", code)
	}
	if ops := outboxEntities(t, s); len(ops) != before-1 {
		t.Fatalf("the never-synced tag's delete must cancel its create: %d → %d", before, len(ops))
	}

	// The explicit merge with a SERVER-KNOWN source (its create shipped —
	// dropped from the queue) enqueues the {into} op; a NEVER-SHIPPED
	// source (its create queued) cancels the create instead and ships
	// nothing (the id-window contract).
	keep, _, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "keep", Color: "#84fab0"}, func() string { return "22222222-4111-4111-8111-777777777705" }, "2026-02-08T00:00:00.000Z")
	if err := s.DropOutbox(wctx(), func() int64 {
		for _, op := range outboxEntities(t, s) {
			if op.Entity == "tag.create" && op.EntityID == keep {
				return op.Seq
			}
		}
		t.Fatal("the keep create must be queued")
		return 0
	}()); err != nil {
		t.Fatal(err)
	}
	dst, _, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "dst", Color: "#84fab0"}, func() string { return "22222222-4111-4111-8111-777777777706" }, "2026-02-08T00:00:00.000Z")
	if code, err := s.MergeTag(wctx(), "u1", keep, dst, func() string { return "x" }, "2026-02-09T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("merge: %s %v", code, err)
	}
	var mergeOp *OutboxEntry
	for i, op := range outboxEntities(t, s) {
		if op.Entity == "tag.merge" && op.EntityID == keep {
			mergeOp = &outboxEntities(t, s)[i]
		}
	}
	if mergeOp == nil || !strings.Contains(mergeOp.Payload, `"into":"`+dst+`"`) {
		t.Fatalf("the server-known merge op must carry {into}: %+v", mergeOp)
	}

	// The never-shipped source: the create cancels, no merge op, the
	// queued link ops that named it follow the target's name.
	taskX := mustCreateTask(t, s, "p1", "Link follow")
	src2, _, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "src2", Color: "#8AB8F0"}, func() string { return "22222222-4111-4111-8111-777777777707" }, "2026-02-09T00:00:00.000Z")
	target2, _, _ := s.CreateTag(wctx(), "u1", TagCreateBody{Name: "target2", Color: "#8AB8F0"}, func() string { return "22222222-4111-4111-8111-777777777708" }, "2026-02-09T00:00:00.000Z")
	if _, code, err := s.AddTaskTag(wctx(), "u1", taskX, "src2", "", func() string { return "x" }, "2026-02-09T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("link src2: %s %v", code, err)
	}
	before2 := len(outboxEntities(t, s))
	if mcode, err := s.MergeTag(wctx(), "u1", src2, target2, func() string { return "x" }, "2026-02-10T00:00:00.000Z"); err != nil || mcode != WriteOK {
		t.Fatalf("never-shipped merge: %s %v", mcode, err)
	}
	ops := outboxEntities(t, s)
	if len(ops) != before2-1 {
		t.Fatalf("the never-shipped merge must cancel the create and enqueue nothing: %d → %d", before2, len(ops))
	}
	for _, op := range ops {
		if op.EntityID == src2 {
			t.Fatalf("no op may reference the never-shipped source: %+v", op)
		}
		if op.Entity == "devtask.tag.add" && !strings.Contains(op.Payload, `"name":"target2"`) {
			t.Fatalf("the link op must follow the merge target's name: %s", op.Payload)
		}
	}
	if res, err := s.PatchTag(wctx(), "u1", dst, TagPatchBody{Color: "#E8B27D"}, func() string { return "x" }, "2026-02-10T00:00:00.000Z"); err != nil || !res.OK || res.MergedInto != "" {
		t.Fatalf("recolor: %+v err=%v", res, err)
	}
}
