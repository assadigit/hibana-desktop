package store

// write_seam_test.go — the S16 whole-set seam battery (the §8.4 rules the
// write path must not fight): the verb-aware keep/exclude rules, the dep FK
// guard, the orphan sweeps, the reorder overlay, and the archive-done
// project keep. Every case: one local write enqueues an op, then a delta
// page (the server's PRE-drain truth) lands — the local truth must stand
// until the op drains.

import (
	"context"
	"strings"
	"testing"
)

func seamPage(sets map[string][]map[string]any) DeltaPage {
	return DeltaPage{Upserts: sets}
}

func TestSeamTagRemoveCancelsServedPair(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Seam")
	_, code, err := s.AddTaskTag(ctx, "u1", id, "gone", "#84fab0", func() string { return "11111111-4111-4111-8111-111111111171" }, "2026-02-20T00:00:00.000Z")
	if err != nil || code != WriteOK {
		t.Fatalf("link: %s %v", code, err)
	}
	var tagID string
	if err := s.db.QueryRowContext(ctx, `SELECT tag_id FROM dev_task_tags WHERE task_id = ?`, id).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	// Remove the link locally (the op queues)…
	if code, err := s.RemoveTaskTag(ctx, "u1", id, tagID, "2026-02-21T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("unlink: %s %v", code, err)
	}
	// …then a pull lands the server's PRE-drain set (the link still there).
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-02-22T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"tags":          {{"id": tagID, "user_id": "u1", "name": "gone", "color": "#84fab0", "usage_count": float64(0), "created_at": "2026-02-20T00:00:00.000Z"}},
		"dev_task_tags": {{"task_id": id, "tag_id": tagID}},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_tags WHERE task_id = ? AND tag_id = ?`, id, tagID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the queued remove must CANCEL the served pair (n=%d) — the pull may not resurrect the unlink", n)
	}
}

func TestSeamTaskDeleteFKGuard(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	a := mustCreateTask(t, s, "p1", "A")
	b := mustCreateTask(t, s, "p1", "B")
	// A blocked-by B, both linked to a tag; then delete A locally.
	if _, code, err := s.AddTaskDep(ctx, "u1", a, b, "2026-02-23T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("dep: %s %v", code, err)
	}
	if code, err := s.DeleteDevTask(ctx, "u1", a, "2026-02-24T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("delete: %s %v", code, err)
	}
	// The pull's pre-drain set serves A's dep edge + A's link — A is absent
	// locally: the dep insert must be FK-GUARDED (not crash the apply) and
	// the link swept as an orphan.
	var tagID string
	if err := s.db.QueryRowContext(ctx, `SELECT tag_id FROM dev_task_tags LIMIT 1`).Scan(&tagID); err != nil {
		tagID = "g1" // no links in this fixture — the served one below is synthetic
		_ = err
	}
	if tagID == "" {
		tagID = "g1"
	}
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-02-25T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"tags":          {{"id": tagID, "user_id": "u1", "name": "g", "color": "#84fab0", "usage_count": float64(1), "created_at": "2026-02-23T00:00:00.000Z"}},
		"dev_task_tags": {{"task_id": a, "tag_id": tagID}},
		"dev_task_deps": {{"blocker_task_id": b, "blocked_task_id": a, "created_at": "2026-02-23T00:00:00.000Z"}},
	}), true); err != nil {
		t.Fatalf("the served dep edge for the locally-absent task must not fail the apply (the FK guard): %v", err)
	}
	var deps int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_deps`).Scan(&deps); err != nil || deps != 0 {
		t.Fatalf("the guarded dep row must not land: %d", deps)
	}
	var links int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_tags`).Scan(&links); err != nil || links != 0 {
		t.Fatalf("the orphan link must be swept: %d", links)
	}
}

func TestSeamTaskScopedKeepForLinkAdd(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Kept")
	// Link a NEW label locally (the find-or-create minted a local row).
	_, code, err := s.AddTaskTag(ctx, "u1", id, "fresh", "#84fab0", func() string { return "12121212-4111-4111-8111-121212121212" }, "2026-02-26T00:00:00.000Z")
	if err != nil || code != WriteOK {
		t.Fatalf("link: %s %v", code, err)
	}
	// The pull's sets know nothing of the local tag or its link — the
	// task-scoped keep must preserve BOTH the new tag row and the link.
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-02-27T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"tags":          {},
		"dev_task_tags": {},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var links int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_tags WHERE task_id = ?`, id).Scan(&links); err != nil || links != 1 {
		t.Fatalf("the queued tag.add's link must survive the set replace: %d", links)
	}
	// The placeholder TAG ROW itself is NOT owned by any tag.create op (the
	// link core never enqueues one — the op drains find-or-create BY NAME),
	// so the served set may replace it away: the server's own row lands on
	// the next pull after the drain, and the sweep's exception keeps the
	// LINK until then (the user's label never disappears from the board).
	var tags int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags WHERE name = 'fresh'`).Scan(&tags); err != nil || tags != 0 {
		t.Fatalf("the placeholder row is replaced by the served set (the server's row lands post-drain): %d", tags)
	}
}

func TestSeamReorderOverlay(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	a := mustCreateTask(t, s, "p1", "A")
	b := mustCreateTask(t, s, "p1", "B")
	if code, err := s.ReorderDevTasks(ctx, "u1", "p1", []string{b, a}, "2026-02-28T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("reorder: %s %v", code, err)
	}
	// The creates have SHIPPED (drop their ops, simulating the drain) — the
	// server now holds the rows, so a later server edit moves updated_at
	// past the watermark and the delta serves the fresh row.
	for _, op := range func() []OutboxEntry {
		rows, _ := s.ListOutbox(ctx)
		var out []OutboxEntry
		for _, o := range rows {
			if o.Entity == "devtask.create" {
				out = append(out, o)
			}
		}
		return out
	}() {
		if err := s.DropOutbox(ctx, op.Seq); err != nil {
			t.Fatal(err)
		}
	}
	// The server moves b's row (another client's edit) — the fresh row
	// lands but the LOCAL order stands (the queued reorder owns it).
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-03-01T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"dev_tasks": {taskRow(b, "p1", "B edited", "2026-02-28T12:00:00.000Z")},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var title string
	var sortB int64
	if err := s.db.QueryRowContext(ctx, `SELECT title, sort_order FROM dev_tasks WHERE id = ?`, b).Scan(&title, &sortB); err != nil {
		t.Fatal(err)
	}
	if title != "B edited" {
		t.Fatalf("the fresh row's OTHER fields must land: %q", title)
	}
	if sortB != 0 {
		t.Fatalf("the local sort_order must stand under a queued reorder: b=%d (want 0)", sortB)
	}
}

func TestSeamArchiveDoneKeep(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Archiving")
	if _, err := s.PatchDevTask(ctx, "u1", id, DevTaskPatchBody{Status: "done"}, func() string { return "x" }, "2026-03-02T00:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
	n, code, err := s.ArchiveDoneDevTasks(ctx, "u1", "p1", "2026-03-03T00:00:00.000Z")
	if err != nil || code != WriteOK || n != 1 {
		t.Fatalf("archive-done: %d %s %v", n, code, err)
	}
	// The pull's pre-drain archive set does NOT know the new row — the
	// project keep must preserve it.
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-03-04T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"project_archives": {},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_archives`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("the queued archive-done's rows must survive the set replace: %d", rows)
	}
}

func TestSeamTagDeleteExcludesServedRow(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	tag, code, err := s.CreateTag(ctx, "u1", TagCreateBody{Name: "server-tag", Color: "#84fab0"}, func() string { return "13131313-4111-4111-8111-131313131313" }, "2026-03-05T00:00:00.000Z")
	if err != nil || code != WriteOK {
		t.Fatalf("create: %s %v", code, err)
	}
	// Make the tag server-known locally (simulate the pull having landed it):
	// drop the create op (as if shipped), then delete the tag locally.
	if err := s.DropOutbox(ctx, func() int64 {
		ops, _ := s.ListOutbox(ctx)
		return ops[0].Seq
	}()); err != nil {
		t.Fatal(err)
	}
	if n, code, err := s.DeleteTag(ctx, "u1", tag, true, func() string { return "x" }, "2026-03-06T00:00:00.000Z"); err != nil || code != WriteOK || n != 0 {
		t.Fatalf("delete: n=%d code=%s err=%v", n, code, err)
	}
	// The pull's pre-drain tags set still carries the row — the delete's
	// cancelation must not let it re-land.
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-03-07T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"tags": {{"id": tag, "user_id": "u1", "name": "server-tag", "color": "#84fab0", "usage_count": float64(0), "created_at": "2026-03-05T00:00:00.000Z"}},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags WHERE id = ?`, tag).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("the queued delete must cancel the served tags row: %d", rows)
	}
}

func TestSeamMergeKeepTargetLinks(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	seedWriteProject(t, s, "p1")
	id := mustCreateTask(t, s, "p1", "Merging")

	// The CLIENT-BORN merge (the id-window contract): src's create is
	// queued, so the merge cancels it and rewrites the queued link op onto
	// the target's NAME — no merge op, no op referencing the source.
	src, _, _ := s.CreateTag(ctx, "u1", TagCreateBody{Name: "src", Color: "#84fab0"}, func() string { return "14141414-4111-4111-8111-141414141414" }, "2026-03-08T00:00:00.000Z")
	dst, _, _ := s.CreateTag(ctx, "u1", TagCreateBody{Name: "dst", Color: "#8AB8F0"}, func() string { return "15151515-4111-4111-8111-151515151515" }, "2026-03-08T00:00:00.000Z")
	if _, code, err := s.AddTaskTag(ctx, "u1", id, "src", "", func() string { return "x" }, "2026-03-09T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("link src: %s %v", code, err)
	}
	if code, err := s.MergeTag(ctx, "u1", src, dst, func() string { return "x" }, "2026-03-10T00:00:00.000Z"); err != nil || code != WriteOK {
		t.Fatalf("merge: %s %v", code, err)
	}
	// The pull's sets know NOTHING of either client tag or its link (the
	// server has none of them until the creates drain) — the realistic
	// pre-drain page. The retargeted local state must survive it.
	if _, err := s.ApplyDeltaPage(ctx, "kanban", "2026-03-11T00:00:00.000Z", seamPage(map[string][]map[string]any{
		"tags":          {},
		"dev_task_tags": {},
	}), true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	var srcRows, dstRows, dstLinks, srcLinks int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags WHERE id = ?`, src).Scan(&srcRows)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags WHERE id = ?`, dst).Scan(&dstRows)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_tags WHERE tag_id = ?`, dst).Scan(&dstLinks)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dev_task_tags WHERE tag_id = ?`, src).Scan(&srcLinks)
	if srcRows != 0 {
		t.Fatalf("the merged-away source must stay gone: %d", srcRows)
	}
	if dstRows != 1 {
		t.Fatalf("the queued create's target row must survive: %d", dstRows)
	}
	if dstLinks != 1 {
		t.Fatalf("the retargeted link must survive: %d", dstLinks)
	}
	if srcLinks != 0 {
		t.Fatalf("the source's link must be gone: %d", srcLinks)
	}
	// The queued link op now names the TARGET — it drains find-or-create
	// BY NAME onto the server's own row.
	for _, op := range outboxEntities(t, s) {
		if op.Entity == "devtask.tag.add" && !strings.Contains(op.Payload, `"name":"dst"`) {
			t.Fatalf("the link op must follow the merge target's name: %s", op.Payload)
		}
		if op.EntityID == src {
			t.Fatalf("no op may reference the never-shipped source: %+v", op)
		}
	}
}
