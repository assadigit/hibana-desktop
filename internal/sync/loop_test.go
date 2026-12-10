package sync

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// The M4 wake-path units (offline-1to1 Phase 1, spec §3.2.5's teeth): the
// loop's own mechanics pinned without a server — the cadence resolution
// (pure), and the four wake seats (write debounce, focus throttle, online,
// cadence re-arm) through a nil-engine loop whose Logf lines are the
// observable (every wake decision and every round/drain fires exactly one
// pinned line). The REAL-chain arms — a write shipping within seconds, a
// reconnect round landing the held queue — ride the env-gated battery in
// scenarios_m4_test.go against the real localnode.

// loopLog captures the loop's lines (the Logf seam).
type loopLog struct {
	mu     sync.Mutex
	lines  []string
	lastAt time.Time
}

func (l *loopLog) logf(format string, args ...any) {
	l.mu.Lock()
	l.lines = append(l.lines, strings.TrimSpace(sprintf(format, args...)))
	l.lastAt = time.Now()
	l.mu.Unlock()
}

// lastAt remembers when the last line landed (the idle guard's quiet check).
func (l *loopLog) quietFor(d time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return !l.lastAt.IsZero() && time.Since(l.lastAt) >= d
}

// count answers how many lines carry the marker.
func (l *loopLog) count(marker string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, s := range l.lines {
		if strings.Contains(s, marker) {
			n++
		}
	}
	return n
}

// sprintf is log.Printf's formatting without the log import in the test.
func sprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// TestNormalizeCadenceMinutes — the boot law: usable values stand, 61+
// clamps to 60, everything unreadable falls to the 5-minute default.
func TestNormalizeCadenceMinutes(t *testing.T) {
	for _, tc := range []struct {
		in, want int
	}{
		{5, 5},   // the default, unchanged
		{1, 1},   // the floor
		{60, 60}, // the ceiling
		{61, 60}, // a typo clamps, never kills the cadence
		{600, 60},
		{0, 5},   // unreadable → the contract's default
		{-3, 5},  // never a negative tick
		{-60, 5}, // even a "big" negative is garbage, not a clamp
	} {
		if got := NormalizeCadenceMinutes(tc.in); got != tc.want {
			t.Fatalf("NormalizeCadenceMinutes(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// TestCadenceFromMeta — the persisted row's resolution: absent → the
// default; digits → normalized; anything else (letters, empty, overflow
// walked past the clamp) → the default, never a dead loop.
func TestCadenceFromMeta(t *testing.T) {
	for _, tc := range []struct {
		v    string
		ok   bool
		want int
	}{
		{"", false, 5},             // no row — the default
		{"", true, 5},              // an empty row — the default
		{"5", true, 5},             // the contract's own value
		{"1", true, 1},             // the floor
		{"60", true, 60},           // the ceiling
		{"75", true, 60},           // clamps
		{"999999999999", true, 60}, // clamps without the overflow walk
		{"five", true, 5},          // garbage → the default
		{"5x", true, 5},            // garbage → the default
		{"-4", true, 5},            // a sign is garbage at the row level
	} {
		if got := CadenceFromMeta(tc.v, tc.ok); got != tc.want {
			t.Fatalf("CadenceFromMeta(%q, %v) = %d, want %d", tc.v, tc.ok, got, tc.want)
		}
	}
}

// TestLoopWriteDebounce — G9's whole point: a burst of writes is ONE
// drain, ~one debounce after the LAST write (never per write, never while
// writes are still landing).
func TestLoopWriteDebounce(t *testing.T) {
	lg := &loopLog{}
	loop := NewLoop(LoopConfig{
		Cadence:       time.Hour, // no tick inside the test's window
		WriteDebounce: 150 * time.Millisecond,
		Logf:          lg.logf,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go loop.Run(ctx)

	// Three rapid writes — the debounce must coalesce them into ONE drain.
	for i := 0; i < 3; i++ {
		loop.Wake(WakeWrite)
		time.Sleep(20 * time.Millisecond)
	}
	// 120ms after the LAST write: nothing fired yet (the debounce holds).
	if n := lg.count("write-debounce drain"); n != 0 {
		t.Fatalf("the write debounce fired %d time(s) mid-burst, want 0", n)
	}
	// ~one debounce after the LAST write: exactly one drain.
	deadline := time.Now().Add(2 * time.Second)
	for lg.count("write-debounce drain") == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := lg.count("write-debounce drain"); n != 1 {
		t.Fatalf("the burst of three wakes fired %d drain(s), want 1 (the debounce coalesces)", n)
	}
	// A LATER write earns its own fire — the timer re-arms after firing.
	time.Sleep(50 * time.Millisecond)
	loop.Wake(WakeWrite)
	deadline = time.Now().Add(2 * time.Second)
	for lg.count("write-debounce drain") < 2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := lg.count("write-debounce drain"); n != 2 {
		t.Fatalf("a post-fire write fired %d more drain(s), want exactly 1 more", n-1)
	}
}

// TestLoopFocusThrottle — G11: the first focus wakes a round; a second
// inside the throttle window is refused; one after the window fires again.
func TestLoopFocusThrottle(t *testing.T) {
	lg := &loopLog{}
	loop := NewLoop(LoopConfig{
		Cadence:       time.Hour,
		FocusThrottle: 250 * time.Millisecond,
		Logf:          lg.logf,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go loop.Run(ctx)

	loop.Wake(WakeFocus)
	deadline := time.Now().Add(2 * time.Second)
	for lg.count("focus wake → a full round") == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := lg.count("focus wake → a full round"); n != 1 {
		t.Fatalf("the first focus wake fired %d round(s), want 1", n)
	}
	// Inside the window: throttled, never a second round.
	loop.Wake(WakeFocus)
	time.Sleep(100 * time.Millisecond)
	if n := lg.count("focus wake throttled"); n != 1 {
		t.Fatalf("the in-window focus wake throttled %d time(s), want 1", n)
	}
	if n := lg.count("focus wake → a full round"); n != 1 {
		t.Fatalf("the in-window focus wake fired a round anyway (%d total)", n)
	}
	// Past the window: the wake fires again.
	time.Sleep(300 * time.Millisecond)
	loop.Wake(WakeFocus)
	deadline = time.Now().Add(2 * time.Second)
	for lg.count("focus wake → a full round") < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := lg.count("focus wake → a full round"); n != 2 {
		t.Fatalf("the post-window focus wake fired %d round(s) total, want 2", n)
	}
}

// TestLoopOnlineAndManualWakes — G10 + D-02: reconnect and the tray's Sync
// now both run a FULL round, unthrottled (a deliberate ask never queues
// behind the focus window).
func TestLoopOnlineAndManualWakes(t *testing.T) {
	lg := &loopLog{}
	loop := NewLoop(LoopConfig{
		Cadence:       time.Hour,
		FocusThrottle: time.Hour, // everything would be throttled if the kinds shared a path
		Logf:          lg.logf,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go loop.Run(ctx)

	loop.Wake(WakeOnline)
	loop.Wake(WakeManual)
	deadline := time.Now().Add(2 * time.Second)
	for lg.count("wake → a full round") < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := lg.count("online wake → a full round"); n != 1 {
		t.Fatalf("the online wake fired %d round(s), want 1", n)
	}
	if n := lg.count("manual wake → a full round"); n != 1 {
		t.Fatalf("the manual wake fired %d round(s), want 1", n)
	}
	if n := lg.count("focus wake throttled"); n != 0 {
		t.Fatalf("the online/manual wakes hit the focus throttle %d time(s), want 0", n)
	}
}

// TestLoopCadenceRearm — D-02: the settings row's wake re-arms the ticker
// at the NEW cadence (the next tick fires at the new value, not the old
// one, and the re-arm is logged).
func TestLoopCadenceRearm(t *testing.T) {
	lg := &loopLog{}
	newCadence := int64(0) // the test flips it through the read hook
	loop := NewLoop(LoopConfig{
		Cadence: time.Hour, // the boot cadence — no tick inside the window
		CadenceRead: func() (time.Duration, bool) {
			if newCadence == 0 {
				return 0, false // unchanged
			}
			return time.Duration(newCadence), true
		},
		Logf: lg.logf,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go loop.Run(ctx)

	newCadence = 150 * int64(time.Millisecond)
	loop.Wake(WakeCadence)
	// The re-arm line lands, then the first tick at the NEW cadence fires a
	// round (the boot round already ran; the tick round is the second).
	deadline := time.Now().Add(2 * time.Second)
	for lg.count("cadence re-armed") == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := lg.count("cadence re-armed → every 150ms"); n != 1 {
		t.Fatalf("the cadence wake re-armed %d time(s), want 1 (line: %v)", n, lg.lines)
	}
	rounds := lg.count("round skipped (no engine)")
	deadline = time.Now().Add(2 * time.Second)
	for lg.count("round skipped (no engine)") < rounds+1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := lg.count("round skipped (no engine)"); got <= rounds {
		t.Fatalf("the re-armed ticker never fired a round within the window")
	}
}

// TestWakeNeverBlocks — the non-blocking law: the write hook fires on Lane B
// handler threads; a full queue drops (the coalescing makes that free), and
// Wake returns in bounded time even at queue capacity.
func TestWakeNeverBlocks(t *testing.T) {
	loop := NewLoop(LoopConfig{Logf: func(string, ...any) {}})
	done := make(chan struct{})
	go func() {
		for i := 0; i < wakeQueue*10; i++ {
			loop.Wake(WakeWrite) // 10× the queue depth, never a send-block
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Wake blocked on a full queue — the write path must never wait on the loop")
	}
}
