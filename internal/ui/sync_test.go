package ui

import (
	"context"
	"sync"
	"testing"
	"time"

	hibanasync "hibana/desktop/internal/sync"
)

// The S217 SyncNow binding — the busy guard, the emit relay, the deadline,
// the not-wired verdict, and the re-arm contract on every exit path.

func TestSyncNowNotWired(t *testing.T) {
	a, _ := newBridge(t)
	// No SetSyncRun: the promise must reject so the modal shows its own
	// "The desktop bridge is not wired — restart the app." panel.
	if _, err := a.SyncNow(); err == nil {
		t.Fatal("SyncNow without a runner must reject the JS promise")
	}
}

func TestSyncNowRelaysTheTransitions(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	var saw []string
	a.SetSyncEmit(func(step, state, detail string) {
		mu.Lock()
		saw = append(saw, step+":"+state+":"+detail)
		mu.Unlock()
	})
	a.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		emit(hibanasync.StepConnect, hibanasync.StateActive, "hibana.ir")
		emit(hibanasync.StepConnect, hibanasync.StateDone, "signed in as user@example.com")
		return hibanasync.RoundOutcome{OK: true, Code: hibanasync.OutcomeOK}, nil
	})
	out, err := a.SyncNow()
	if err != nil || !out.OK {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(saw) != 2 || saw[0] != "connect:active:hibana.ir" || saw[1] != "connect:done:signed in as user@example.com" {
		t.Fatalf("the relay must carry every transition verbatim: %v", saw)
	}
}

func TestSyncNowBusyGuardAndRearm(t *testing.T) {
	a, _ := newBridge(t)
	release := make(chan struct{})
	started := make(chan struct{})
	var once sync.Once
	a.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		once.Do(func() { close(started) })
		<-release // hold the round open so the busy path is provable (later rounds read it closed: instant)
		return hibanasync.RoundOutcome{OK: true, Code: hibanasync.OutcomeOK}, nil
	})
	go a.SyncNow()
	<-started

	// Second click while the round runs → the honest busy verdict, no panic.
	out, err := a.SyncNow()
	if err != nil || out.OK || out.Code != "busy" {
		t.Fatalf("second click: out=%+v err=%v, want {code:busy}", out, err)
	}
	close(release)
	time.Sleep(50 * time.Millisecond) // let the first round finish + re-arm

	// The guard RE-ARMS: a finished round can always start a new one.
	out, err = a.SyncNow()
	if err != nil || !out.OK || out.Code != hibanasync.OutcomeOK {
		t.Fatalf("after completion: out=%+v err=%v, want a fresh ok round", out, err)
	}
}

func TestSyncNowTimeoutIsHonestAndRearms(t *testing.T) {
	a, _ := newBridge(t)
	// syncDeadline is a VAR precisely so this branch is testable fast.
	old := syncDeadline
	syncDeadline = 40 * time.Millisecond
	defer func() { syncDeadline = old }()

	a.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		<-ctx.Done() // a round that outlives its window (a relogin that never came)
		return hibanasync.RoundOutcome{}, ctx.Err()
	})
	out, err := a.SyncNow()
	if err != nil {
		t.Fatalf("a timeout must resolve as an outcome, not a rejection: %v", err)
	}
	if out.OK || out.Code != hibanasync.OutcomeError {
		t.Fatalf("out=%+v, want the honest timeout error verdict", out)
	}
	if out.Message == "" {
		t.Fatal("the timeout message must be user-readable (the modal's red panel)")
	}

	// Re-armed: the next call runs.
	a.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		return hibanasync.RoundOutcome{OK: true, Code: hibanasync.OutcomeOK}, nil
	})
	out, err = a.SyncNow()
	if err != nil || !out.OK {
		t.Fatalf("after a timeout the guard must re-arm: out=%+v err=%v", out, err)
	}
}

func TestSyncNowMapsRunnerVerdictsVerbatim(t *testing.T) {
	a, _ := newBridge(t)
	// Every honest outcome the engine can produce resolves to the modal's
	// panel contract verbatim — busy lives in the same namespace too.
	for _, tc := range []struct {
		run  hibanasync.RoundOutcome
		want hibanasync.RoundOutcome
	}{
		{hibanasync.RoundOutcome{OK: true, Code: hibanasync.OutcomeOK, Uploaded: 3, Projects: 2, Boards: 2},
			hibanasync.RoundOutcome{OK: true, Code: hibanasync.OutcomeOK, Uploaded: 3, Projects: 2, Boards: 2}},
		{hibanasync.RoundOutcome{Code: hibanasync.OutcomeSession}, hibanasync.RoundOutcome{Code: hibanasync.OutcomeSession}},
		{hibanasync.RoundOutcome{Code: hibanasync.OutcomePending, Message: "still uploading"},
			hibanasync.RoundOutcome{Code: hibanasync.OutcomePending, Message: "still uploading"}},
	} {
		out := tc.run // capture
		a.SetSyncRun(func(context.Context, hibanasync.Emit) (hibanasync.RoundOutcome, error) { return out, nil })
		got, err := a.SyncNow()
		if err != nil {
			t.Fatalf("verdict %s: %v", out.Code, err)
		}
		if got.OK != tc.want.OK || got.Code != tc.want.Code || got.Uploaded != tc.want.Uploaded ||
			got.Projects != tc.want.Projects || got.Boards != tc.want.Boards || got.Message != tc.want.Message {
			t.Fatalf("verdict %s: got %+v, want %+v", out.Code, got, tc.want)
		}
	}
}

// --- THE M4 WAKE + CADENCE BINDINGS (offline-1to1 Phase 1) ------------------

// TestSyncWakeAllowList — the hostile-input law: only 'online' and 'focus'
// cross; anything else is a rejected promise (the wake file's own catch
// swallows it), and the not-wired verdict is honest.
func TestSyncWakeAllowList(t *testing.T) {
	a, _ := newBridge(t)
	// Not wired: every kind resolves the honest not-wired error.
	if err := a.SyncWake("online"); err == nil {
		t.Fatal("SyncWake without the loop relay must reject")
	}
	var got []string
	a.SetSyncWake(func(kind string) { got = append(got, kind) })
	if err := a.SyncWake("online"); err != nil {
		t.Fatalf("SyncWake(online): %v", err)
	}
	if err := a.SyncWake("focus"); err != nil {
		t.Fatalf("SyncWake(focus): %v", err)
	}
	for _, hostile := range []string{"write", "manual", "cadence", "", "ONLINE", "focus ", "sync"} {
		if err := a.SyncWake(hostile); err == nil {
			t.Fatalf("SyncWake(%q) crossed the bridge — only online|focus are allowed", hostile)
		}
	}
	if len(got) != 2 || got[0] != "online" || got[1] != "focus" {
		t.Fatalf("the relay saw %v, want [online focus]", got)
	}
}

// TestSyncCadenceRoundTrip — the settings row's three seats: the read paints
// the input, the write persists the 1–60 gate's verdict, and the wake fires
// only on a landed persist (a refused value never re-arms anything).
func TestSyncCadenceRoundTrip(t *testing.T) {
	a, _ := newBridge(t)
	// Not wired: the honest default read + the not-wired write.
	res, err := a.SyncCadence()
	if err != nil || res.Minutes != hibanasync.DefaultCadenceMinutes || res.Message == "" {
		t.Fatalf("SyncCadence not wired: %v %+v — want the default minutes + the honest note", err, res)
	}
	if got, _ := a.SetSyncCadence(7); got.OK || got.Message == "" {
		t.Fatalf("SetSyncCadence without the persist hook resolved %+v — want the not-wired verdict", got)
	}

	var persisted []int
	wakes := 0
	a.SetCadenceAccess(
		func() int {
			if len(persisted) == 0 {
				return hibanasync.DefaultCadenceMinutes
			}
			return persisted[len(persisted)-1]
		},
		func(minutes int) error { persisted = append(persisted, minutes); return nil },
		func() { wakes++ },
	)
	// The 1–60 gate: every refusal resolves {ok:false} with the message,
	// persists nothing, wakes nothing.
	for _, bad := range []int{0, -1, 61, 600} {
		got, _ := a.SetSyncCadence(bad)
		if got.OK || got.Message == "" {
			t.Fatalf("SetSyncCadence(%d) resolved %+v — want the 1–60 refusal", bad, got)
		}
	}
	if len(persisted) != 0 || wakes != 0 {
		t.Fatalf("a refused value persisted %v / woke %d time(s) — a refusal must touch nothing", persisted, wakes)
	}
	// A good write persists + wakes, and the read answers it back.
	if got, _ := a.SetSyncCadence(15); !got.OK || got.Minutes != 15 {
		t.Fatalf("SetSyncCadence(15) resolved %+v — want {ok, 15}", got)
	}
	if len(persisted) != 1 || persisted[0] != 15 || wakes != 1 {
		t.Fatalf("the good write persisted %v and woke %d — want [15] + 1", persisted, wakes)
	}
	after, _ := a.SyncCadence()
	if after.Minutes != 15 || after.Message != "" {
		t.Fatalf("SyncCadence after the write: %+v — want the persisted 15, no note", after)
	}
}
