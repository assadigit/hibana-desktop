package store

import (
	"context"
	"path/filepath"
	"testing"
)

// The S13 outbox v2 battery: the state vocabulary, the boot sweep, the
// retry, and the three §8.3 coalescing rules — every one through the real
// production Open() path (the v5 migration included).

func mustCoalesce(t *testing.T, s *Store, op OutboxOp) {
	t.Helper()
	if err := s.EnqueueCoalesced(context.Background(), op); err != nil {
		t.Fatalf("EnqueueCoalesced %s: %v", op.Entity, err)
	}
}

// TestEnqueueCoalescedPlainCaseMatchesRawAppend proves the no-op case: with
// nothing to coalesce against, EnqueueCoalesced writes the byte-identical
// row EnqueueOutbox would (the S12 shape: state 'pending', client id and
// base_updated_at stored, FIFO by seq).
func TestEnqueueCoalescedPlainCaseMatchesRawAppend(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	mustCoalesce(t, s, OutboxOp{
		Op: "PATCH", Entity: "devtask.patch", EntityID: "t1",
		Payload: `{"title":"x"}`, BaseUpdatedAt: "2026-01-01T00:00:00.000Z",
	})
	e, ok, err := s.NextOutbox(ctx)
	if err != nil || !ok {
		t.Fatalf("NextOutbox = (%v, %v, %v)", e, ok, err)
	}
	if e.Entity != "devtask.patch" || e.EntityID != "t1" || e.State != OutboxStatePending {
		t.Fatalf("plain row = %+v", e)
	}
	if e.BaseUpdatedAt == nil || *e.BaseUpdatedAt != "2026-01-01T00:00:00.000Z" {
		t.Fatalf("base_updated_at must store: %+v", e.BaseUpdatedAt)
	}
	if e.ClientID != nil {
		t.Fatalf("a patch carries no client id: %+v", e.ClientID)
	}
}

// TestEnqueueCoalescedCreateContract enforces the v2 enqueue belt: a create
// without a client id — or whose payload does not carry the same id — is
// refused loudly at the write path (a create that cannot replay safely
// after an unknown transport outcome must never reach the queue).
func TestEnqueueCoalescedCreateContract(t *testing.T) {
	s := openTestStore(t)
	if err := s.EnqueueCoalesced(context.Background(), OutboxOp{
		Op: "POST", Entity: "devtask.create", Payload: `{"id":"t1","project_id":"p1","title":"x"}`,
	}); err == nil {
		t.Fatalf("a create without ClientID must be refused")
	}
	if err := s.EnqueueCoalesced(context.Background(), OutboxOp{
		Op: "POST", Entity: "devtask.create", ClientID: "t1",
		Payload: `{"project_id":"p1","title":"x"}`, // no id inside the body
	}); err == nil {
		t.Fatalf("a create whose payload lacks the id must be refused")
	}
	if err := s.EnqueueCoalesced(context.Background(), OutboxOp{
		Op: "POST", Entity: "devtask.create", ClientID: "t1", Payload: `{"id":"OTHER","project_id":"p1","title":"x"}`,
	}); err == nil {
		t.Fatalf("a payload id that disagrees with ClientID must be refused")
	}
	if n, _ := s.OutboxLen(context.Background()); n != 0 {
		t.Fatalf("refused creates must leave the queue empty, has %d", n)
	}
	// The happy shape: EntityID defaults to the client id (the item's
	// canonical address) when omitted.
	mustCoalesce(t, s, OutboxOp{
		Op: "POST", Entity: "devtask.create", ClientID: "t1",
		Payload: `{"id":"t1","project_id":"p1","title":"x"}`,
	})
	e, ok, _ := s.NextOutbox(context.Background())
	if !ok || e.EntityID != "t1" || e.ClientID == nil || *e.ClientID != "t1" {
		t.Fatalf("create row = %+v", e)
	}
}

// TestCoalesceReordersCollapseToLast — "several reorders of one list
// collapse to the last". A later reorder of the same list (same entity +
// list id) removes every earlier one, wherever they sit; a reorder of a
// DIFFERENT list is untouched; the collapse also sweeps dead reorders (a
// dead reorder of this list is superseded, not retried).
func TestCoalesceReordersCollapseToLast(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "devtask.reorder", EntityID: "p1", Payload: `{"ids":["a","b"]}`})
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "devtask.reorder", EntityID: "p2", Payload: `{"ids":["c"]}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "a", Payload: `{"title":"mid"}}`})
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "devtask.reorder", EntityID: "p1", Payload: `{"ids":["b","a"]}`})

	rows, err := s.ListOutbox(ctx)
	if err != nil {
		t.Fatalf("ListOutbox: %v", err)
	}
	var p1reorders, p2reorders int
	for _, r := range rows {
		if r.Entity == "devtask.reorder" && r.EntityID == "p1" {
			p1reorders++
			if r.Payload != `{"ids":["b","a"]}` {
				t.Fatalf("the surviving reorder must be the LAST: %s", r.Payload)
			}
		}
		if r.Entity == "devtask.reorder" && r.EntityID == "p2" {
			p2reorders++
		}
	}
	if p1reorders != 1 {
		t.Fatalf("p1 reorders must collapse to 1, has %d", p1reorders)
	}
	if p2reorders != 1 {
		t.Fatalf("p2's reorder is a different list — must survive, has %d", p2reorders)
	}
	if len(rows) != 3 { // reorder p1 (last) + reorder p2 + the patch
		t.Fatalf("queue = %d rows: %+v", len(rows), rows)
	}
	// The same collapse carries the whole-set verbs (project.categories.set
	// restates the project's whole category set — the reorder argument).
	mustCoalesce(t, s, OutboxOp{Op: "PUT", Entity: "project.categories.set", EntityID: "p1", Payload: `{"ids":["c1"]}`})
	mustCoalesce(t, s, OutboxOp{Op: "PUT", Entity: "project.categories.set", EntityID: "p1", Payload: `{"ids":["c1","c2"]}`})
	rows, _ = s.ListOutbox(ctx)
	var sets int
	for _, r := range rows {
		if r.Entity == "project.categories.set" {
			sets++
			if r.Payload != `{"ids":["c1","c2"]}` {
				t.Fatalf("the surviving set must be the LAST: %s", r.Payload)
			}
		}
	}
	if sets != 1 {
		t.Fatalf("category sets must collapse to 1, has %d", sets)
	}
}

// TestCoalesceCreateEditDeleteCancelsOut — "create → edit → delete of a
// never-synced item cancels out": the create still queued means the item
// never reached the server; the delete enqueue removes the whole family
// (create + the edits between) and enqueues NOTHING. A delete for an item
// whose create already drained (not queued) is a real delete.
func TestCoalesceCreateEditDeleteCancelsOut(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "devtask.create", EntityID: "t1", ClientID: "t1",
		Payload: `{"id":"t1","project_id":"p1","title":"new"}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"edited"}`})
	mustCoalesce(t, s, OutboxOp{Op: "DELETE", Entity: "devtask.delete", EntityID: "t1"})

	if n, _ := s.OutboxLen(ctx); n != 0 {
		rows, _ := s.ListOutbox(ctx)
		t.Fatalf("create→edit→delete of a never-synced item must cancel to NOTHING, has %d: %+v", n, rows)
	}
	// A real delete (no queued create — the item is already synced) enqueues.
	mustCoalesce(t, s, OutboxOp{Op: "DELETE", Entity: "devtask.delete", EntityID: "t2", BaseUpdatedAt: "2026-01-01T00:00:00.000Z"})
	e, ok, _ := s.NextOutbox(ctx)
	if !ok || e.Entity != "devtask.delete" || e.EntityID != "t2" {
		t.Fatalf("the synced-item delete must enqueue: %+v", e)
	}
	// Sub-resource ops carry composite ids and never match the cancel (the
	// S16 write path owns canceling them; a stray one drains to a 404 drop).
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "devtask.create", EntityID: "t3", ClientID: "t3",
		Payload: `{"id":"t3","project_id":"p1","title":"x"}`})
	mustCoalesce(t, s, OutboxOp{Op: "DELETE", Entity: "devtask.tag.remove", EntityID: "t3:g1"})
	mustCoalesce(t, s, OutboxOp{Op: "DELETE", Entity: "devtask.delete", EntityID: "t3"})
	rows, _ := s.ListOutbox(ctx)
	var tagRemove int
	for _, r := range rows {
		if r.Entity == "devtask.tag.remove" {
			tagRemove++
		}
		if r.EntityID == "t3" {
			t.Fatalf("t3's create must be canceled by its delete: %+v", r)
		}
	}
	if tagRemove != 1 || len(rows) != 2 { // the t2 delete (already synced item) + the tag removal
		t.Fatalf("the composite-id tag removal must survive the cancel: %+v", rows)
	}
}

// TestCoalesceConsecutivePatchesMerge — "consecutive patches to one entity
// merge into one patch (later field wins)": the last queued op for the item
// being a patch of the same family makes the new payload merge INTO it
// (top-level, later wins, an explicit null clears), keeping the row's FIFO
// position. A non-patch op for the same item in between (the create, a
// status verb) breaks consecutiveness — the new patch appends. Ops for
// OTHER entities in between never break the merge. Dead rows are never
// merge targets.
func TestCoalesceConsecutivePatchesMerge(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	// Merge with an unrelated op between (FIFO of others preserved).
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"a","priority":"low"}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t9", Payload: `{"title":"other"}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"b","status":"done"}`})

	rows, _ := s.ListOutbox(ctx)
	if len(rows) != 2 {
		t.Fatalf("two patches to one entity + one to another must leave 2 rows, has %d: %+v", len(rows), rows)
	}
	if rows[0].EntityID != "t1" || rows[0].Payload != `{"priority":"low","status":"done","title":"b"}` {
		t.Fatalf("the merged patch must be later-field-wins at the FIRST position: %+v", rows[0])
	}
	if rows[0].BaseUpdatedAt != nil {
		t.Fatalf("a merge without a new base keeps the old base: %+v", rows[0].BaseUpdatedAt)
	}
	// A merge WITH a new base carries it (the item's fresher local version).
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1",
		Payload: `{"sprint_id":null}`, BaseUpdatedAt: "2026-02-02T00:00:00.000Z"})
	rows, _ = s.ListOutbox(ctx)
	if rows[0].Payload != `{"priority":"low","sprint_id":null,"status":"done","title":"b"}` {
		t.Fatalf("null must override (an explicit clear): %s", rows[0].Payload)
	}
	if rows[0].BaseUpdatedAt == nil || *rows[0].BaseUpdatedAt != "2026-02-02T00:00:00.000Z" {
		t.Fatalf("the merged base must be the newer one: %+v", rows[0].BaseUpdatedAt)
	}

	// A status verb for the same item breaks consecutiveness → append.
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "sprint.start", EntityID: "s1"})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "sprint.patch", EntityID: "s1", Payload: `{"name":"v2"}`})
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "sprint.pause", EntityID: "s1"})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "sprint.patch", EntityID: "s1", Payload: `{"name":"v3"}`})
	rows, _ = s.ListOutbox(ctx)
	var sprintRows int
	for _, r := range rows {
		if r.EntityID == "s1" {
			sprintRows++
		}
	}
	if sprintRows != 4 { // patch(v2) start patch(v3) pause — no merge across the verb
		t.Fatalf("a verb between patches must break the merge (4 rows for s1), has %d: %+v", sprintRows, rows)
	}
	// The create also breaks it: create → patch appends (the patch drains
	// after the create lands; merging into a create's body is NOT done).
	mustCoalesce(t, s, OutboxOp{Op: "POST", Entity: "strategy.create", EntityID: "z1", ClientID: "z1",
		Payload: `{"id":"z1","project_id":"p1","name":"s"}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "strategy.patch", EntityID: "z1", Payload: `{"name":"t"}`})
	rows, _ = s.ListOutbox(ctx)
	var zRows []OutboxEntry
	for _, r := range rows {
		if r.EntityID == "z1" {
			zRows = append(zRows, r)
		}
	}
	if len(zRows) != 2 || zRows[0].Entity != "strategy.create" || zRows[1].Entity != "strategy.patch" {
		t.Fatalf("create→patch must stay two rows: %+v", zRows)
	}
}

// TestOutboxStateVocabularyAndBootSweep — inflight rows are requeued at
// boot (the crash sweep — safe to replay, idempotent creates); dead rows
// survive a reopen as dead (the sheet's Retry list) and never drain;
// RetryOutbox revives.
func TestOutboxStateVocabularyAndBootSweep(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mirror.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"x"}`})
	mustCoalesce(t, s, OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t2", Payload: `{"title":"y"}`})
	// Simulate the crash: t1 left inflight, t2 dead-lettered.
	e1, _, _ := s.NextOutbox(ctx)
	if err := s.SetOutboxState(ctx, e1.Seq, OutboxStateInflight); err != nil {
		t.Fatalf("SetOutboxState inflight: %v", err)
	}
	if err := s.MarkOutboxAttempt(ctx, e1.Seq, "transport: killed mid-send"); err != nil {
		t.Fatalf("MarkOutboxAttempt: %v", err)
	}
	rows, _ := s.ListOutbox(ctx)
	var e2 OutboxEntry
	for _, r := range rows {
		if r.EntityID == "t2" {
			e2 = r
		}
	}
	for i := 0; i < OutboxMaxAttempts; i++ {
		_ = s.MarkOutboxAttempt(ctx, e2.Seq, "server error 500")
	}
	if err := s.SetOutboxState(ctx, e2.Seq, OutboxStateDead); err != nil {
		t.Fatalf("SetOutboxState dead: %v", err)
	}
	s.Close()

	// Boot: the sweep requeues the inflight row; the dead row stays dead.
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	rows, _ = s2.ListOutbox(ctx)
	if len(rows) != 2 {
		t.Fatalf("both rows must survive the reopen: %+v", rows)
	}
	for _, r := range rows {
		if r.EntityID == "t1" && r.State != OutboxStatePending {
			t.Fatalf("the inflight row must be requeued at boot: %+v", r)
		}
		if r.EntityID == "t2" && r.State != OutboxStateDead {
			t.Fatalf("the dead row must stay dead across boots: %+v", r)
		}
	}
	// The dead row never drains; Retry revives it with clean scars.
	if e, ok, _ := s2.NextOutbox(ctx); !ok || e.EntityID != "t1" {
		t.Fatalf("NextOutbox must skip the dead row and serve the requeued one: %+v ok=%v", e, ok)
	}
	if err := s2.RetryOutbox(ctx, e2.Seq); err != nil {
		t.Fatalf("RetryOutbox: %v", err)
	}
	revived, _ := s2.ListOutbox(ctx)
	for _, r := range revived {
		if r.EntityID == "t2" {
			if r.State != OutboxStatePending || r.Attempts != 0 || r.LastError != nil {
				t.Fatalf("the revived row must be clean: %+v", r)
			}
		}
	}
}
