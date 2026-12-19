package sync

// TestDrainDropFailureSurfaces — M36/S4: THE DROPOUTBOX SILENT-ERROR CLASS
// CLOSED (the M32 records' next dig's suspect, pinned by the dig itself).
//
// A shipped-verdict op whose outbox row fails to drop must SURFACE
// (DropErrs + LastErr + the round holds) instead of counting Done with the
// row left behind — the exact whiteboard-drain flake's recorded symptom (the
// outbox reading waiting>0 forever while the server already holds the truth,
// the M31/M32/M35 CI marginal class). The forcing shape: an open write
// transaction on the store's own pool holds SQLite's write lock, so the
// drop's DELETE exhausts its busy_timeout and fails. The release round then
// replays the op (the idempotent 200) and the drop converges — the class's
// full lifecycle, from the silent shape to the surfaced one.
import (
	"context"
	"strings"
	"testing"
)

func TestDrainDropFailureSurfaces(t *testing.T) {
	f := newSyncFake()
	eng, st, done := newEngine(t, f)
	defer done()
	ctx := context.Background()

	enqueue(t, st, "PATCH", "devtask.patch", "t1", `{"title":"x"}`)

	// Hold the SQLite write lock: an open write transaction on the store's
	// own pool (a write to the outbox table grabs the database write lock and
	// the transaction holds it until rolled back).
	lock, err := st.DB().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("lock tx: %v", err)
	}
	if _, err := lock.ExecContext(ctx, `UPDATE outbox SET attempts = attempts WHERE seq = seq`); err != nil {
		t.Fatalf("lock write: %v", err)
	}

	// THE ROUND: the request ships (the fake answers the 200 — the server
	// HOLDS the truth) but the drop fails — the verdict must surface, never
	// count Done with the row still queued.
	res, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("drain: %v", err)
	}
	if res.Done != 0 {
		t.Fatalf("a failed drop must never count Done: %+v", res)
	}
	if res.DropErrs != 1 {
		t.Fatalf("the drop failure must surface as DropErrs=1: %+v", res)
	}
	if res.LastErr == nil || !strings.Contains(res.LastErr.Error(), "drop failed after the 2xx verdict") {
		t.Fatalf("the drop failure must carry LastErr: %+v (%v)", res, res.LastErr)
	}
	if !res.Stopped || res.Held != 1 {
		t.Fatalf("the failed-drop row must be held + the round stopped: %+v", res)
	}
	if n, _ := st.OutboxLen(ctx); n != 1 {
		t.Fatalf("the row survives for the replay (the truth landed, the row reads waiting>0 — the recorded symptom), queue=%d", n)
	}

	// THE CONVERGENCE: release the lock; the next round replays the op (the
	// idempotent 200 — the S05 contract) and the drop lands — the queue
	// reaches zero and the verdict counts Done.
	if err := lock.Rollback(); err != nil {
		t.Fatalf("lock rollback: %v", err)
	}
	res2, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("replay drain: %v", err)
	}
	if res2.Done != 1 || res2.DropErrs != 0 || res2.LastErr != nil {
		t.Fatalf("the replay round must converge: %+v", res2)
	}
	if n, _ := st.OutboxLen(ctx); n != 0 {
		t.Fatalf("the queue must reach zero after the replay, has %d", n)
	}
}

// TestDrainDropFailure404Verdicts — the 404/409 arms carry the same belt:
// a permanent-verdict op whose row fails to drop surfaces instead of
// vanishing (Dropped is only counted when the row actually left).
func TestDrainDropFailure404Verdicts(t *testing.T) {
	f := newSyncFake()
	f.statuses["/api/devtasks/t1"] = 404
	eng, st, done := newEngine(t, f)
	defer done()
	ctx := context.Background()

	enqueue(t, st, "PATCH", "devtask.patch", "t1", `{"title":"x"}`)

	lock, err := st.DB().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("lock tx: %v", err)
	}
	if _, err := lock.ExecContext(ctx, `UPDATE outbox SET attempts = attempts WHERE seq = seq`); err != nil {
		t.Fatalf("lock write: %v", err)
	}
	res, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("drain: %v", err)
	}
	// the 404 verdict resolved permanently, but the ROW lives on: Dropped is
	// NOT counted (the row never left) — DropErrs surfaces instead.
	if res.Dropped != 0 {
		t.Fatalf("a failed drop must never count Dropped: %+v", res)
	}
	if res.DropErrs != 1 || res.LastErr == nil {
		t.Fatalf("the 404 drop failure must surface: %+v (%v)", res, res.LastErr)
	}
	if !res.Stopped || res.Held != 1 {
		t.Fatalf("the failed-drop row must be held: %+v", res)
	}
	if err := lock.Rollback(); err != nil {
		t.Fatalf("lock rollback: %v", err)
	}
	res2, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("replay drain: %v", err)
	}
	// the replay: the 404 verdict re-answers (the fake is deterministic) +
	// the drop lands this time — Dropped counts + the queue empties.
	if res2.Dropped != 1 || res2.DropErrs != 0 {
		t.Fatalf("the replay round must converge: %+v", res2)
	}
	if n, _ := st.OutboxLen(ctx); n != 0 {
		t.Fatalf("the queue must reach zero after the replay, has %d", n)
	}
}
