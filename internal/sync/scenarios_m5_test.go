package sync

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// scenarios_m5_test.go — the M5 deferral-hook scenarios (offline-1to1
// Phase 2, G4/D-04): the loop's OnServerReachable seat, the one the
// deferred-preference flush rides. The M4 pattern verbatim — the REAL
// engine + the REAL loop against the real localnode, the timings only
// shrunk — and the two directions of the hook's own contract:
//
//   - a round whose pull phase lands CLEAN (the server answered every
//     scope) fires the hook exactly once, BEFORE the chrome refresh (the
//     flush's me-capture ordering);
//   - a round whose pulls ERROR (the server unreachable) never fires it —
//     a dead network must never mint a "the server is up" fact.
//
// The BRIDGE-level deferral story (the offline flip → the pending row → the
// flush → the server's own record) rides the S18 harness + probe instead —
// internal/sync's tests may not import internal/ui (the package cycle), and
// the loop's own arms belong here beside the loop's own seats.

func TestM5ServerReachableHookScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M5 deferral-hook scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- the real server (the S13 harness's own boot) ---------------------
	up := &s13Upstream{
		t:         t,
		src:       src,
		repoRoot:  s13RepoRoot(t),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
		port:      0,
	}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	t.Logf("localnode up: %s (db %s)", st.Base, st.DbPath)

	// (a) THE CLEAN ROUND fires the hook: a real engine over the live
	// server, the loop's boot round pulls clean → OnServerReachable once.
	liveClient, err := api.New(st.Base)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	if err := liveClient.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	liveMirror, err := store.Open(filepath.Join(t.TempDir(), "live-mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { liveMirror.Close() })
	liveEngine := New(liveClient, liveMirror)
	liveEngine.SetRelogin(func(ctx context.Context) error { return liveClient.Login(ctx, st.User, st.Password) })

	var liveFires int32
	liveLoop := NewLoop(LoopConfig{
		Engine:  liveEngine,
		Cadence: time.Hour, // no tick inside the battery — the boot round is the only round
		OnServerReachable: func() {
			atomic.AddInt32(&liveFires, 1)
		},
		Logf: func(f string, args ...any) { t.Logf(f, args...) },
	})
	liveCtx, liveCancel := context.WithCancel(ctx)
	t.Cleanup(liveCancel)
	go liveLoop.Run(liveCtx)

	deadline := time.Now().Add(30 * time.Second)
	for atomic.LoadInt32(&liveFires) == 0 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if n := atomic.LoadInt32(&liveFires); n == 0 {
		t.Fatal("the CLEAN boot round must fire OnServerReachable (the deferred-preference flush's seat)")
	} else if n != 1 {
		t.Fatalf("one round fired the hook %d times — the hook is once per round", n)
	}
	// The cadence is an hour and no wake fires: the count must HOLD (the
	// hook is the round's own tail, never a free-floating poller).
	time.Sleep(500 * time.Millisecond)
	if n := atomic.LoadInt32(&liveFires); n != 1 {
		t.Fatalf("the hook count must hold between rounds, saw %d", n)
	}

	// (b) THE ERRORED ROUND never fires the hook: a real engine over a DEAD
	// endpoint (its own fresh mirror — transport errors on every scope).
	deadClient, err := api.New("http://127.0.0.1:1")
	if err != nil {
		t.Fatalf("api.New (dead): %v", err)
	}
	deadMirror, err := store.Open(filepath.Join(t.TempDir(), "dead-mirror.db"))
	if err != nil {
		t.Fatalf("store.Open (dead): %v", err)
	}
	t.Cleanup(func() { deadMirror.Close() })
	deadEngine := New(deadClient, deadMirror)

	var deadFires int32
	deadLoop := NewLoop(LoopConfig{
		Engine:  deadEngine,
		Cadence: time.Hour,
		OnServerReachable: func() {
			atomic.AddInt32(&deadFires, 1)
		},
		Logf: func(f string, args ...any) { t.Logf("[dead] "+f, args...) },
	})
	deadCtx, deadCancel := context.WithCancel(ctx)
	t.Cleanup(deadCancel)
	go deadLoop.Run(deadCtx)

	// Give the dead boot round time to fail all five scopes (the transport
	// errors are near-instant; the 300ms belt covers a slow loopback refusal).
	time.Sleep(1500 * time.Millisecond)
	if n := atomic.LoadInt32(&deadFires); n != 0 {
		t.Fatalf("an ERRORED round must NEVER fire OnServerReachable — a dead network is not a reachability proof (fired %d)", n)
	}
}
