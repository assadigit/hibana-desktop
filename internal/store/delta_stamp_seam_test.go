package store

// delta_stamp_seam_test.go — THE M38 STAMP-RACE BATTERY (the delete-vs-edit
// seam's timestamp-resolution class, RECON §71; the audit
// docs/audits/2026-12-20-stamp-race-dig-audit.md): the same-millisecond
// collision manufactured with LITERAL stamps — no clocks, no timing, no
// harness — plus the fix's regression pins (the stale-tombstone restore +
// the trash echo with a queued patch).
//
// The class's two CI hits (the 5523122 head + run 50617191172 attempt 2,
// "must render ONE conflict … got 0", difftest_clients_write_test.go:744)
// both answered applyTombstonesTx's freshness skip on a stamp pair that
// landed in the SAME MILLISECOND: the LOCAL EDIT's NowISO (the mirror
// row's updated_at after a queued patch) vs the LIVE DELETE's tombstone
// moment — a cross-clock comparison the seam was never meant to carry.
// The fix (D-186/D-187): a queued PATCH's verdict is decided by the
// TOMBSTONE vs THE EDIT'S BASE — both SERVER moments — and the local
// clock never enters the decision.

import (
	"context"
	"testing"
	"time"
)

// stampSeamPage builds one tombstones-only delta page.
func stampSeamPage(tombs ...DeltaTombstone) DeltaPage {
	return DeltaPage{Tombstones: tombs}
}

// stampSeamQuickNote builds one served quick_notes row (the S22 wire shape).
func stampSeamQuickNote(id, updatedAt string) map[string]any {
	return map[string]any{
		"id": id, "user_id": "u1", "kind": "note", "title": "note", "content": "text",
		"deleted_at": nil, "created_at": updatedAt, "updated_at": updatedAt,
		"project_id": nil, "sort_order": float64(0), "color": "yellow", "note_date": nil,
		"sticky": float64(0), "done": float64(0),
	}
}

func TestStampSeamSameMillisecondCollision(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	// The served world: one client project + its task, served at T0 (the
	// stamp the queued edit's base will carry).
	const t0 = "2026-03-01T00:00:01.000Z"
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("pc1", t0)},
		"tasks":    {clientTaskRow("ct1", "pc1", "seam target", t0)},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "clients", t0, seed, true); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// The queued local edit — exactly what PatchClientTask leaves behind:
	// the outbox patch op carrying the SERVED stamp T0 as its base, and the
	// mirror row's updated_at bumped to the LOCAL clock's moment T1.
	const t1 = "2026-03-01T00:00:02.000Z" // == the tombstone's DeletedAt below: the collision
	if err := s.EnqueueOutbox(ctx, OutboxOp{
		Op: "PATCH", Entity: "task.patch", EntityID: "ct1",
		Payload: `{"title":"seam edit"}`, BaseUpdatedAt: t0,
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE tasks SET title = ?, updated_at = ? WHERE id = ?`, "seam edit", t1, "ct1"); err != nil {
		t.Fatalf("the local edit's row stamp: %v", err)
	}

	// The live DELETE's tombstone: DeletedAt == the local edit's stamp —
	// the same-millisecond collision, the pre-fix freshness skip's exact
	// firing shape ("a fresher local state survives the tombstone").
	res, err := s.ApplyDeltaPage(ctx, "clients", "2026-03-01T00:00:03.000Z", stampSeamPage(
		DeltaTombstone{Entity: "task", EntityID: "ct1", DeletedAt: t1},
	), true)
	if err != nil {
		t.Fatalf("collision apply: %v", err)
	}

	// THE FIXED LAW (D-186): the verdict is the TOMBSTONE vs THE EDIT'S
	// BASE (T1-tombstone >= T0-base → the delete postdates the edit's
	// foundation) — the collision renders the conflict exactly like every
	// other delete-after-edit, the local clock out of the decision.
	if res.Deleted != 0 || len(res.Conflicts) != 1 || res.Conflicts[0] != "task ct1" {
		t.Fatalf("the same-millisecond collision must render the conflict: %+v", res)
	}
	// The row is KEPT for Restore-as-new, carrying the LOCAL EDIT; the
	// moot patch op is swept.
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM tasks WHERE id = 'ct1'`).Scan(&title); err != nil || title != "seam edit" {
		t.Fatalf("the kept row must carry the local edit: %q (%v)", title, err)
	}
	if rows, _ := s.ListOutbox(ctx, OutboxStatePending); len(rows) != 0 {
		t.Fatalf("the moot patch op must be swept: %+v", rows)
	}

	// The dedupe: the overlap window's re-serve of the same tombstone must
	// not stack a second conflicts row (the standing-conflict arm).
	if _, err := s.ApplyDeltaPage(ctx, "clients", "2026-03-01T00:00:04.000Z", stampSeamPage(
		DeltaTombstone{Entity: "task", EntityID: "ct1", DeletedAt: t1},
	), true); err != nil {
		t.Fatalf("re-serve apply: %v", err)
	}
	if conflicts, _ := s.ListConflicts(ctx); len(conflicts) != 1 {
		t.Fatalf("conflicts = %d, want 1 (the re-serve deduped)", len(conflicts))
	}
}

func TestStampSeamStaleTombstoneRestoreKeepsRow(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	// The delete-then-restore world: the task was served at T0, deleted at
	// T_del, then a RESTORE re-served it at T_base (T_del < T_base) — and
	// the local edit was built on that restore (base = T_base). The tombstone
	// riding this page is the STALE one from the original delete (the 5s
	// overlap re-serving it): it must not eat the row or its queued patch.
	const (
		t0    = "2026-03-02T00:00:01.000Z"
		tDel  = "2026-03-02T00:00:02.000Z"
		tBase = "2026-03-02T00:00:05.000Z"
	)
	seed := DeltaPage{Upserts: map[string][]map[string]any{
		"projects": {projectRow("pc1", t0)},
		"tasks":    {clientTaskRow("ct1", "pc1", "restored", t0)},
	}}
	if _, err := s.ApplyDeltaPage(ctx, "clients", t0, seed, true); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// The restore's re-serve at T_base (the row's updated_at moves there).
	if _, err := s.ApplyDeltaPage(ctx, "clients", tBase, upsertPage("tasks",
		clientTaskRow("ct1", "pc1", "restored", tBase)), false); err != nil {
		t.Fatalf("restore re-serve: %v", err)
	}
	// The local edit on the restored row (base = the restore's stamp).
	if err := s.EnqueueOutbox(ctx, OutboxOp{
		Op: "PATCH", Entity: "task.patch", EntityID: "ct1",
		Payload: `{"title":"edit on the restore"}`, BaseUpdatedAt: tBase,
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	// The STALE tombstone (older than the edit's base) arrives.
	res, err := s.ApplyDeltaPage(ctx, "clients", "2026-03-02T00:00:06.000Z", stampSeamPage(
		DeltaTombstone{Entity: "task", EntityID: "ct1", DeletedAt: tDel},
	), true)
	if err != nil {
		t.Fatalf("stale apply: %v", err)
	}

	// The row + its queued patch STAND (the patch drains onto the restored
	// row); no conflict, no delete.
	if res.Deleted != 0 || len(res.Conflicts) != 0 {
		t.Fatalf("the stale tombstone must be a no-op: %+v", res)
	}
	var title string
	if err := s.db.QueryRowContext(ctx, `SELECT title FROM tasks WHERE id = 'ct1'`).Scan(&title); err != nil || title != "restored" {
		t.Fatalf("the restored row must stand: %q (%v)", title, err)
	}
	if rows, _ := s.ListOutbox(ctx, OutboxStatePending); len(rows) != 1 {
		t.Fatalf("the queued patch must stand for the drain: %+v", rows)
	}
}

func TestStampSeamTrashEchoWithQueuedPatch(t *testing.T) {
	ctx := context.Background()
	s := openDeltaTestStore(t)

	// A locally soft-deleted row (the served trash carries deleted_at) with
	// a QUEUED PATCH: the tombstone riding this page is the soft delete's
	// own echo (DeletedAt == the row's deleted_at — the same write). The
	// trash view keeps the row — the patch decision must never leak into
	// the echo (the fix's trash guard). The trash moment is RUNTIME-relative
	// (now − 1h): the 7-day trash aging sweeps quick_notes rows whose
	// deleted_at predates the wall clock's cutoff, and a fixed literal would
	// age out the fixture the moment the calendar passes it.
	tTrash := time.Now().UTC().Add(-time.Hour).Format("2006-01-02T15:04:05.000Z")
	trashed := stampSeamQuickNote("qn1", "2026-03-03T00:00:01.000Z")
	trashed["deleted_at"] = tTrash
	if _, err := s.ApplyDeltaPage(ctx, "notes", "2026-03-03T00:00:01.000Z",
		upsertPage("quick_notes", trashed), false); err != nil {
		t.Fatalf("trash seed: %v", err)
	}
	// The queued patch (the notes family's op carries no base — nil).
	if err := s.EnqueueOutbox(ctx, OutboxOp{
		Op: "PATCH", Entity: "quick_note.patch", EntityID: "qn1",
		Payload: `{"content":"edited before the trash arrived"}`,
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	res, err := s.ApplyDeltaPage(ctx, "notes", "2026-03-03T00:00:06.000Z", stampSeamPage(
		DeltaTombstone{Entity: "quick_note", EntityID: "qn1", DeletedAt: tTrash},
	), true)
	if err != nil {
		t.Fatalf("echo apply: %v", err)
	}

	// NO conflict, NO delete: the trash view owns the row, and the queued
	// op's fate is the drain's own (the pre-M38 echo semantics, unchanged).
	if res.Deleted != 0 || len(res.Conflicts) != 0 {
		t.Fatalf("the trash echo must keep the row without a conflict: %+v", res)
	}
	var deletedAt *string
	if err := s.db.QueryRowContext(ctx, `SELECT deleted_at FROM quick_notes WHERE id = 'qn1'`).Scan(&deletedAt); err != nil || deletedAt == nil {
		t.Fatalf("the trashed row must stay in the trash view: %v (%v)", deletedAt, err)
	}
	if rows, _ := s.ListOutbox(ctx, OutboxStatePending); len(rows) != 1 {
		t.Fatalf("the queued op's fate stays the drain's own: %+v", rows)
	}
}
