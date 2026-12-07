package sync

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// The S13 drain v2 battery: the §8.3 status table's new arms (the 409 drop
// SURFACED, the transport-unknown replay doctrine, the dead-letter verdict
// keeping its row), the backoff ladder, NextDrainDelay's verdict reading,
// and the full pathFor route table for the Kanban family.

func coalesce(t *testing.T, s *store.Store, op store.OutboxOp) {
	t.Helper()
	if err := s.EnqueueCoalesced(context.Background(), op); err != nil {
		t.Fatalf("EnqueueCoalesced %s: %v", op.Entity, err)
	}
}

// TestDrain409DropsAndSurfaces — "409 → drop + surface": the row is removed
// (retrying is futile), the round does NOT stop (other entries proceed),
// and the drop is NAMED with the server's code — never a silent loss.
func TestDrain409DropsAndSurfaces(t *testing.T) {
	f := newSyncFake()
	f.statuses["/api/devtasks/t1"] = http.StatusConflict
	// The fake's conflict body carries the server's error-code shape.
	f.bodies["/api/devtasks/t1"] = `{"error":"id_conflict"}`
	eng, st, done := newEngine(t, f)
	defer done()
	ctx := context.Background()
	coalesce(t, st, store.OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"x"}`})
	coalesce(t, st, store.OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t2", Payload: `{"title":"y"}`})

	res, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("drain: %v", err)
	}
	if res.Dropped != 1 || res.Done != 1 || res.Stopped {
		t.Fatalf("the 409 drops + the round continues (t2 lands), got %+v", res)
	}
	if len(res.Surfaced) != 1 || !strings.Contains(res.Surfaced[0], "devtask.patch t1") || !strings.Contains(res.Surfaced[0], "code409") {
		t.Fatalf("the drop must be named with the server's code: %v", res.Surfaced)
	}
	if n, _ := st.OutboxLen(ctx); n != 0 {
		t.Fatalf("the dropped row must leave the queue, has %d", n)
	}
}

// newEngineServered is newEngine plus the httptest server handle (the
// transport/observability tests need to close or stall the server itself).
func newEngineServered(t *testing.T, f *syncFake) (*Engine, *store.Store, *httptest.Server, func()) {
	t.Helper()
	srv := httptest.NewServer(f.handler())
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	if err := c.Login(context.Background(), "u", "p"); err != nil {
		t.Fatalf("login: %v", err)
	}
	f.session = true
	return New(c, s), s, srv, func() {
		s.Close()
		srv.Close()
	}
}

// TestDrainTransportUnknownIsReplayable — the v2 doctrine: a transport
// failure (unknown outcome) holds the entry and stops the round (FIFO), but
// the row stays 'pending' and the NEXT round replays it — safe now because
// creates are idempotent (the S05 server contract). An offline stretch
// racks attempts up WITHOUT dead-lettering (only 5xx counts toward the
// letter — the network being down must not kill queued work).
func TestDrainTransportUnknownIsReplayable(t *testing.T) {
	f := newSyncFake()
	eng, st, srv, done := newEngineServered(t, f)
	defer done()
	ctx := context.Background()
	coalesce(t, st, store.OutboxOp{Op: "POST", Entity: "devtask.create", EntityID: "t1", ClientID: "t1",
		Payload: `{"id":"t1","project_id":"p1","title":"x"}`})

	// Simulate the kill: the server is unreachable.
	srv.Close()
	res, err := eng.Drain(ctx)
	if err != nil {
		t.Fatalf("drain: %v", err)
	}
	if res.Held != 1 || !res.Stopped || res.Dead != 0 {
		t.Fatalf("transport-unknown must hold + stop, got %+v", res)
	}
	rows, _ := st.ListOutbox(ctx, store.OutboxStatePending)
	if len(rows) != 1 || rows[0].State != store.OutboxStatePending {
		t.Fatalf("the held row must stay pending (replayable), got %+v", rows)
	}

	// Many transport failures never dead-letter: the row survives with its
	// attempts climbing (offline mode is not op death).
	for i := 0; i < store.OutboxMaxAttempts*2; i++ {
		if res, err := eng.Drain(ctx); err != nil {
			t.Fatalf("drain %d: %v", i, err)
		} else if res.Dead != 0 {
			t.Fatalf("transport failures must NEVER dead-letter, round %d: %+v", i, res)
		}
	}
	head, ok, _ := st.NextOutbox(ctx)
	if !ok || head.Attempts < store.OutboxMaxAttempts {
		t.Fatalf("attempts must climb across transport failures: %+v", head)
	}
	if head.State != store.OutboxStatePending {
		t.Fatalf("still pending after many transport failures: %+v", head)
	}
}

// TestBackoffDelayLadder — 1s · 2s · 4s … capped at 60s, plus up to +1s of
// jitter (a fleet of clients must never re-align).
func TestBackoffDelayLadder(t *testing.T) {
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
		16 * time.Second, 32 * time.Second, 60 * time.Second, 60 * time.Second, 60 * time.Second}
	for i, base := range want {
		attempts := int64(i + 1)
		lo, hi := base, base+time.Second
		for try := 0; try < 200; try++ { // the jitter is random — sample it
			d := BackoffDelay(attempts)
			if d < lo || d > hi {
				t.Fatalf("BackoffDelay(%d) = %v, want [%v, %v]", attempts, d, lo, hi)
			}
		}
	}
	if d := BackoffDelay(0); d < time.Second || d > 2*time.Second {
		t.Fatalf("BackoffDelay(0) clamps to the first rung: %v", d)
	}
}

// TestNextDrainDelay — the loop's pacing read straight from the verdict:
// RateHit → the next 60s window (+jitter); Held → the ladder over the head
// entry's attempts; anything else → 0 (the pull cadence owns the next round).
func TestNextDrainDelay(t *testing.T) {
	f := newSyncFake()
	eng, st, done := newEngine(t, f)
	defer done()
	ctx := context.Background()

	if d := eng.NextDrainDelay(ctx, DrainResult{RateHit: true}); d < 60*time.Second || d > 61*time.Second {
		t.Fatalf("RateHit waits out the window: %v", d)
	}
	if d := eng.NextDrainDelay(ctx, DrainResult{Done: 3}); d != 0 {
		t.Fatalf("a clean round needs no early drain: %v", d)
	}
	if d := eng.NextDrainDelay(ctx, DrainResult{Dead: 1}); d != 0 {
		t.Fatalf("dead rows wait for the user's Retry (or the cadence), not the ladder: %v", d)
	}
	// Held: the delay derives from the HEAD entry's attempts.
	coalesce(t, st, store.OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"x"}`})
	if d := eng.NextDrainDelay(ctx, DrainResult{Held: 1}); d < time.Second || d > 2*time.Second {
		t.Fatalf("a fresh head backs off ~1s: %v", d)
	}
	for i := 0; i < 3; i++ {
		_ = st.MarkOutboxAttempt(ctx, mustHeadSeq(t, st), "server error 500: code500")
	}
	if d := eng.NextDrainDelay(ctx, DrainResult{Held: 1}); d < 4*time.Second || d > 5*time.Second {
		t.Fatalf("a head at attempts=3 backs off ~4s: %v", d)
	}
}

func mustHeadSeq(t *testing.T, s *store.Store) int64 {
	t.Helper()
	e, ok, err := s.NextOutbox(context.Background())
	if err != nil || !ok {
		t.Fatalf("head: (%v, %v, %v)", e, ok, err)
	}
	return e.Seq
}

// TestPathForKanbanRouteTable — every Kanban-family entity kind maps to its
// real route (PARITY's offline-kanban write surface). Parent-scoped creates
// read the parent from the payload; composites split; list ops carry the
// list id.
func TestPathForKanbanRouteTable(t *testing.T) {
	mk := func(entity, id, payload string) *store.OutboxEntry {
		return &store.OutboxEntry{Entity: entity, EntityID: id, Payload: payload}
	}
	cases := []struct {
		name         string
		entry        *store.OutboxEntry
		wantPath     string
		wantRouteErr bool
	}{
		{"project.create", mk("project.create", "c1", `{"id":"c1","title":"T"}`), "/api/projects", false},
		{"project.patch", mk("project.patch", "p1", ""), "/api/projects/p1", false},
		{"project.delete", mk("project.delete", "p1", ""), "/api/projects/p1", false},
		{"project.archive", mk("project.archive", "p1", ""), "/api/projects/p1/archive", false},
		{"project.unarchive", mk("project.unarchive", "p1", ""), "/api/projects/p1/unarchive", false},
		{"project.revive", mk("project.revive", "p1", ""), "/api/projects/p1/revive", false},
		{"project.restore", mk("project.restore", "p1", ""), "/api/projects/p1/restore", false},
		{"project.reorder", mk("project.reorder", "operational", `{"ids":[],"status":"operational"}`), "/api/projects/reorder", false},
		{"devtask.create", mk("devtask.create", "t1", `{"id":"t1","project_id":"p1","title":"x"}`), "/api/projects/p1/devtasks", false},
		{"devtask.create without parent", mk("devtask.create", "t1", `{"id":"t1","title":"x"}`), "", true},
		{"devtask.patch", mk("devtask.patch", "t1", ""), "/api/devtasks/t1", false},
		{"devtask.delete", mk("devtask.delete", "t1", ""), "/api/devtasks/t1", false},
		{"devtask.reorder", mk("devtask.reorder", "p1", `{"ids":[]}`), "/api/projects/p1/devtasks/reorder", false},
		{"devtask.archive-done", mk("devtask.archive-done", "p1", ""), "/api/projects/p1/devtasks/archive-done", false},
		{"devtask.clear-done", mk("devtask.clear-done", "p1", ""), "/api/projects/p1/devtasks/clear-done", false},
		{"devtask.tag.add", mk("devtask.tag.add", "t1", `{"name":"g"}`), "/api/devtasks/t1/tags", false},
		{"devtask.tag.remove", mk("devtask.tag.remove", "t1:g1", ""), "/api/devtasks/t1/tags/g1", false},
		{"devtask.tag.remove malformed", mk("devtask.tag.remove", "t1", ""), "", true},
		{"devtask.dep.add", mk("devtask.dep.add", "t1", `{"blocker_id":"t2"}`), "/api/devtasks/t1/deps", false},
		{"devtask.dep.remove", mk("devtask.dep.remove", "t1:t2", ""), "/api/devtasks/t1/deps/t2", false},
		{"sprint.create", mk("sprint.create", "s1", `{"id":"s1","project_id":"p1","name":"v1"}`), "/api/projects/p1/sprints", false},
		{"sprint.patch", mk("sprint.patch", "s1", `{"name":"v2"}`), "/api/sprints/s1", false},
		{"sprint.delete", mk("sprint.delete", "s1", ""), "/api/sprints/s1", false},
		{"sprint.start", mk("sprint.start", "s1", ""), "/api/sprints/s1/start", false},
		{"sprint.pause", mk("sprint.pause", "s1", ""), "/api/sprints/s1/pause", false},
		{"sprint.resume", mk("sprint.resume", "s1", ""), "/api/sprints/s1/resume", false},
		{"sprint.finish", mk("sprint.finish", "s1", ""), "/api/sprints/s1/finish", false},
		{"sprint.reopen", mk("sprint.reopen", "s1", ""), "/api/sprints/s1/reopen", false},
		{"strategy.create", mk("strategy.create", "z1", `{"id":"z1","project_id":"p1","name":"s"}`), "/api/projects/p1/strategies", false},
		{"strategy.patch", mk("strategy.patch", "z1", ""), "/api/strategies/z1", false},
		{"strategy.delete", mk("strategy.delete", "z1", ""), "/api/strategies/z1", false},
		{"tag.create", mk("tag.create", "g1", `{"id":"g1","name":"g","color":"#f00"}`), "/api/tags", false},
		{"tag.patch", mk("tag.patch", "g1", `{"name":"h"}`), "/api/tags/g1", false},
		{"tag.delete (the web's confirmed shape)", mk("tag.delete", "g1", ""), "/api/tags/g1?force=1", false},
		{"tag.merge", mk("tag.merge", "g1", `{"into":"g2"}`), "/api/tags/g1/merge", false},
		{"category.create", mk("category.create", "c1", `{"id":"c1","name":"C","color_fill":"#111111","color_text":"#EEEEEE"}`), "/api/categories", false},
		{"category.patch", mk("category.patch", "c1", ""), "/api/categories/c1", false},
		{"category.archive", mk("category.archive", "c1", ""), "/api/categories/c1/archive", false},
		{"category.delete", mk("category.delete", "c1", ""), "/api/categories/c1", false},
		{"project.category.add", mk("project.category.add", "c1", `{"project_id":"p1","name":"C","color_fill":"#111111","color_text":"#EEEEEE"}`), "/api/projects/p1/categories", false},
		{"project.categories.set", mk("project.categories.set", "p1", `{"ids":["c1"]}`), "/api/projects/p1/categories", false},
		{"archive.restore", mk("archive.restore", "p1:a1", ""), "/api/projects/p1/archives/a1/restore", false},
		{"archive.delete", mk("archive.delete", "p1:a1", ""), "/api/projects/p1/archives/a1", false},
		{"screenshot.patch", mk("screenshot.patch", "sc1", `{"caption":"c"}`), "/api/screenshots/sc1", false},
		{"screenshot.delete", mk("screenshot.delete", "sc1", ""), "/api/screenshots/sc1", false},
		{"media.screenshots.purge", mk("media.screenshots.purge", "*", ""), "/api/media/screenshots", false},
		{"unknown", mk("bogus.thing", "x", ""), "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path, err := pathFor(tc.entry)
			if tc.wantRouteErr {
				if err == nil {
					t.Fatalf("want a route error, got %q", path)
				}
				return
			}
			if err != nil {
				t.Fatalf("pathFor: %v", err)
			}
			if path != tc.wantPath {
				t.Fatalf("path = %q, want %q", path, tc.wantPath)
			}
		})
	}
}

// TestDrainMarkedInflightAndCleared — the state machine's visible half: a
// row is 'inflight' while its request is being served (the fake stalls the
// response so the drain is observed mid-send), gone on success.
func TestDrainMarkedInflightAndCleared(t *testing.T) {
	f := newSyncFake()
	release := make(chan struct{})
	// A stalling wrapper around the fake: the first devtask write holds
	// until released, so the drain is observably mid-send.
	stalled := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/api/devtasks/") {
			<-release
		}
		f.handler().ServeHTTP(w, r)
	})
	srv := httptest.NewServer(stalled)
	defer srv.Close()
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	if err := c.Login(context.Background(), "u", "p"); err != nil {
		t.Fatalf("login: %v", err)
	}
	f.session = true
	eng := New(c, st)
	ctx := context.Background()
	coalesce(t, st, store.OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"x"}`})

	drained := make(chan struct{})
	go func() {
		_, _ = eng.Drain(ctx)
		close(drained)
	}()
	// While the request is in flight, the row says so.
	deadline := time.Now().Add(5 * time.Second)
	var sawInflight bool
	for time.Now().Before(deadline) {
		if rows, _ := st.ListOutbox(ctx, store.OutboxStateInflight); len(rows) == 1 {
			sawInflight = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(release)
	<-drained
	if !sawInflight {
		t.Fatalf("the row must be visibly 'inflight' while its request is served")
	}
	if n, _ := st.OutboxLen(ctx); n != 0 {
		t.Fatalf("the succeeded row must be deleted, has %d", n)
	}
}

// TestSyncRoundPendingNamesDeadOps — the round's pending honesty extended:
// dead-lettered ops do not fail the round (the sync step still ran) and are
// NAMED with the retry note.
func TestSyncRoundPendingNamesDeadOps(t *testing.T) {
	f := newSyncFake()
	f.bodies["/api/projects"] = `{"projects":[]}`
	eng, st, done := newEngine(t, f)
	defer done()
	ctx := context.Background()
	coalesce(t, st, store.OutboxOp{Op: "PATCH", Entity: "devtask.patch", EntityID: "t1", Payload: `{"title":"x"}`})
	// Drive the entry to dead directly (the drain ladder is proven above).
	for i := 0; i < store.OutboxMaxAttempts; i++ {
		_ = st.MarkOutboxAttempt(ctx, 1, "server error 500: code500")
	}
	if err := st.SetOutboxState(ctx, 1, store.OutboxStateDead); err != nil {
		t.Fatalf("SetOutboxState: %v", err)
	}
	out, err := eng.SyncRound(ctx, nil)
	if err != nil {
		t.Fatalf("SyncRound: %v", err)
	}
	if out.OK || out.Code != OutcomePending {
		t.Fatalf("a dead op must read as pending-with-retry-note, got %+v", out)
	}
	if !strings.Contains(out.Message, "failed after 5 attempts") || !strings.Contains(out.Message, "devtask.patch t1") {
		t.Fatalf("the message must name the dead op + the retry note: %q", out.Message)
	}
}
