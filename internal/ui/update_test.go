package ui

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"hibana/desktop/internal/update"
)

// The v0.1.14 auto-update bindings: the not-wired verdicts, the cached
// verdict contract, the busy guard shared by the check and the apply, the
// progress relay, the honest timeout, and the re-arm on every exit path.

func TestUpdateCheckNotWired(t *testing.T) {
	a, _ := newBridge(t)
	if _, err := a.CheckForUpdates(); err == nil {
		t.Fatal("CheckForUpdates without a checker must reject")
	}
}

func TestUpdateApplyNotWiredAndNeedsACachedVerdict(t *testing.T) {
	a, _ := newBridge(t)
	// No SetUpdateApply: the promise must reject.
	if _, err := a.ApplyUpdate(); err == nil {
		t.Fatal("ApplyUpdate without an applier must reject")
	}
	// Wired applier but NO cached available verdict: the honest no-op.
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		t.Fatal("the applier must never run without a cached available verdict")
		return update.ApplyResult{}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil {
		t.Fatalf("a missing verdict resolves, never rejects: %v", err)
	}
	if out.OK || out.Message == "" {
		t.Fatalf("out=%+v — the message must name the no-update fact", out)
	}
}

func TestUpdateCheckEmitsOnlyOnAvailable(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	var events []string
	a.SetUpdateEmit(func(name string, payload map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, name)
		if name != "hibana:update-available" {
			return
		}
		if payload["latest"] != "0.1.14" || payload["kind"] != "portable" || payload["available"] != true {
			t.Errorf("the available payload must carry the verdict: %v", payload)
		}
	})
	// A no-update verdict resolves quietly — no event, no claim.
	a.SetUpdateCheck(func(context.Context) (update.CheckResult, error) {
		return update.CheckResult{Available: false, Current: "0.1.14", Latest: "0.1.14"}, nil
	})
	res, err := a.CheckForUpdates()
	if err != nil || res.Available {
		t.Fatalf("res=%+v err=%v — the no-update verdict must resolve quiet", res, err)
	}
	// An available verdict fires the event exactly once with the facts.
	a.SetUpdateCheck(func(context.Context) (update.CheckResult, error) {
		return update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14", Kind: "portable", Size: 7560000, URL: "https://github.com/x/releases/latest"}, nil
	})
	res, err = a.CheckForUpdates()
	if err != nil || !res.Available {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 1 || events[0] != "hibana:update-available" {
		t.Fatalf("events = %v, want exactly the one available event", events)
	}
}

func TestUpdateApplyRelaysProgressAndCachesTheVerdict(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	var saw []map[string]any
	a.SetUpdateEmit(func(name string, payload map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		if name == "hibana:update-progress" {
			saw = append(saw, payload)
		}
	})
	a.SetUpdateCheck(func(context.Context) (update.CheckResult, error) {
		return update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14", Kind: "portable", Size: 100}, nil
	})
	if _, err := a.CheckForUpdates(); err != nil {
		t.Fatalf("check: %v", err)
	}
	a.SetUpdateApply(func(ctx context.Context, progress func(update.Progress)) (update.ApplyResult, error) {
		progress(update.Progress{Stage: "download", Received: 25, Total: 100, Pct: 25})
		progress(update.Progress{Stage: "download", Received: 100, Total: 100, Pct: 100})
		progress(update.Progress{Stage: "verify", Received: 100, Total: 100, Pct: 100})
		return update.ApplyResult{OK: true}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil || !out.OK {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(saw) != 3 {
		t.Fatalf("the progress relay must carry every tick: saw %v", saw)
	}
	if saw[0]["stage"] != "download" || saw[0]["pct"] != 25.0 || saw[2]["stage"] != "verify" {
		t.Fatalf("the ticks must carry stage+pct verbatim: %v", saw)
	}
}

func TestUpdateSharedBusyGuardAndRearm(t *testing.T) {
	a, _ := newBridge(t)
	release := make(chan struct{})
	started := make(chan struct{})
	var once sync.Once
	a.SetUpdateCheck(func(context.Context) (update.CheckResult, error) {
		once.Do(func() { close(started) })
		<-release // hold the check open so the busy path is provable
		return update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14"}, nil
	})
	go a.CheckForUpdates()
	<-started

	// A second check while one runs → the honest busy refusal; an APPLY while
	// one runs must refuse too (the one guard serves both — two live GitHub
	// round-trips at once buy nothing).
	if _, err := a.CheckForUpdates(); err == nil {
		t.Fatal("the second check must refuse while the first runs")
	}
	// Wire an applier and arm the cached verdict via the emitter so ApplyUpdate
	// reaches its own not-busy path… it must STILL refuse: the shared guard is
	// held by the in-flight check.
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14"})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{OK: true}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil || out.OK || out.Message != "busy" {
		t.Fatalf("out=%+v err=%v — the apply must refuse {busy} under the shared guard", out, err)
	}
	close(release)
	time.Sleep(50 * time.Millisecond) // let the check finish + re-arm

	// Re-armed: both surfaces run fresh rounds again.
	out, err = a.ApplyUpdate()
	if err != nil || !out.OK {
		t.Fatalf("after the check finished the apply must run: out=%+v err=%v", out, err)
	}
}

func TestUpdateApplyErrorAndTimeoutAreVerdictsNeverRejections(t *testing.T) {
	a, _ := newBridge(t)
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14"})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{}, errors.New("github answered 502")
	})
	out, err := a.ApplyUpdate()
	if err != nil {
		t.Fatalf("a failing apply must resolve as a verdict (the modal's red panel), not a rejection: %v", err)
	}
	if out.OK || out.Message == "" {
		t.Fatalf("out=%+v — the message must carry the error for the modal", out)
	}

	// The honest timeout branch (updateDeadline is a VAR for exactly this).
	old := updateDeadline
	updateDeadline = 40 * time.Millisecond
	defer func() { updateDeadline = old }()
	a.SetUpdateApply(func(ctx context.Context, _ func(update.Progress)) (update.ApplyResult, error) {
		<-ctx.Done() // a download that outlives its window
		return update.ApplyResult{}, ctx.Err()
	})
	out, err = a.ApplyUpdate()
	if err != nil {
		t.Fatalf("the timeout must resolve as a verdict: %v", err)
	}
	if out.OK || out.Message == "" {
		t.Fatalf("out=%+v — the timeout message must be user-readable", out)
	}
	// Re-armed after the timeout.
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{OK: true}, nil
	})
	if out, err = a.ApplyUpdate(); err != nil || !out.OK {
		t.Fatalf("after a timeout the guard must re-arm: out=%+v err=%v", out, err)
	}
}

func TestNotifyUpdateAvailableRefusesSilence(t *testing.T) {
	// The emitter must NOT fire for a not-available verdict — a boot-time
	// "no update" event would flash a pill that does not exist.
	a, _ := newBridge(t)
	var mu sync.Mutex
	fired := 0
	a.SetUpdateEmit(func(name string, _ map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		fired++
	})
	a.NotifyUpdateAvailable(update.CheckResult{Available: false, Current: "0.1.14", Latest: "0.1.14"})
	mu.Lock()
	defer mu.Unlock()
	if fired != 0 {
		t.Fatalf("a not-available verdict must never fire the event (fired %d)", fired)
	}
}

// ---------------------------------------------------------------------------
// The v0.1.19 manual-fallback reflex (the owner ask: "auto-open release page
// when an apply fails"): every FAILED apply verdict opens the cached check's
// release page through the wired browser hook and flags PageOpened so the
// island can say so honestly; busy / no-update / the ok verdict never open
// anything; an unwired hook degrades to PageOpened:false with the verdict
// still the truth.
// ---------------------------------------------------------------------------

func TestUpdateApplyFailureOpensTheReleasePage(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	var opened []string
	a.SetUpdateOpenURL(func(url string) {
		mu.Lock()
		defer mu.Unlock()
		opened = append(opened, url)
	})
	a.NotifyUpdateAvailable(update.CheckResult{
		Available: true, Current: "0.1.13", Latest: "0.1.14",
		URL: "https://github.com/assadigit/hibana-desktop/releases/latest",
	})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{Message: "update: apply: spawning the helper: exec: \"powershell.exe\": executable file not found in %PATH%"}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil {
		t.Fatalf("a failing apply resolves as a verdict: %v", err)
	}
	if out.OK || out.Message == "" {
		t.Fatalf("out=%+v — the message must carry the error for the modal", out)
	}
	if !out.PageOpened {
		t.Fatalf("out=%+v — a failed apply must flag PageOpened", out)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(opened) != 1 || opened[0] != "https://github.com/assadigit/hibana-desktop/releases/latest" {
		t.Fatalf("the failure must open the cached check's release page exactly once, opened=%v", opened)
	}
}

func TestUpdateApplyTimeoutOpensTheReleasePage(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	opened := 0
	a.SetUpdateOpenURL(func(string) {
		mu.Lock()
		defer mu.Unlock()
		opened++
	})
	a.NotifyUpdateAvailable(update.CheckResult{
		Available: true, Current: "0.1.13", Latest: "0.1.14",
		URL: "https://github.com/assadigit/hibana-desktop/releases/latest",
	})
	old := updateDeadline
	updateDeadline = 40 * time.Millisecond
	defer func() { updateDeadline = old }()
	a.SetUpdateApply(func(ctx context.Context, _ func(update.Progress)) (update.ApplyResult, error) {
		<-ctx.Done() // a download that outlives its window
		return update.ApplyResult{}, ctx.Err()
	})
	out, err := a.ApplyUpdate()
	if err != nil {
		t.Fatalf("the timeout resolves as a verdict: %v", err)
	}
	if out.OK || !out.PageOpened {
		t.Fatalf("out=%+v — the timeout is a failure: the page must open", out)
	}
	mu.Lock()
	defer mu.Unlock()
	if opened != 1 {
		t.Fatalf("the timeout must open the release page once (opened %d)", opened)
	}
}

func TestUpdateApplyBusyNoUpdateAndOkNeverOpenThePage(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	opened := 0
	a.SetUpdateOpenURL(func(string) {
		mu.Lock()
		defer mu.Unlock()
		opened++
	})
	a.NotifyUpdateAvailable(update.CheckResult{
		Available: true, Current: "0.1.13", Latest: "0.1.14",
		URL: "https://github.com/assadigit/hibana-desktop/releases/latest",
	})
	// Wire the hook up front: the busy and no-update legs never REACH it
	// (the guard and the cached-verdict gate both return first), and the
	// not-wired check would otherwise mask the no-update verdict under
	// test.
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{OK: true}, nil
	})

	// busy: hold the guard, call in, verdict "busy" — nothing opens.
	if !a.updateBusy.CompareAndSwap(false, true) {
		t.Fatal("the guard must be free at boot")
	}
	out, err := a.ApplyUpdate()
	a.updateBusy.Store(false)
	if err != nil || out.OK || out.Message != "busy" || out.PageOpened {
		t.Fatalf("busy verdict = %+v, %v — no page on busy", out, err)
	}

	// no-update: clear the cached verdict, verdict "no update" — nothing opens.
	a.updateMu.Lock()
	a.updateHasLast = false
	a.updateMu.Unlock()
	out, err = a.ApplyUpdate()
	if err != nil || out.OK || out.PageOpened {
		t.Fatalf("no-update verdict = %+v, %v — no page on no-update", out, err)
	}

	// ok: the round SUCCEEDED — a page would be noise.
	a.NotifyUpdateAvailable(update.CheckResult{
		Available: true, Current: "0.1.13", Latest: "0.1.14",
		URL: "https://github.com/assadigit/hibana-desktop/releases/latest",
	})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{OK: true}, nil
	})
	out, err = a.ApplyUpdate()
	if err != nil || !out.OK || out.PageOpened {
		t.Fatalf("ok verdict = %+v, %v — no page on success", out, err)
	}

	mu.Lock()
	defer mu.Unlock()
	if opened != 0 {
		t.Fatalf("busy/no-update/ok must never open the page (opened %d)", opened)
	}
}

func TestUpdateApplyFailureWithoutTheOpenHookStaysHonest(t *testing.T) {
	// No SetUpdateOpenURL wiring: the verdict still resolves, and the
	// PageOpened flag stays FALSE — the island must never claim a browser
	// page the machine never saw.
	a, _ := newBridge(t)
	a.NotifyUpdateAvailable(update.CheckResult{
		Available: true, Current: "0.1.13", Latest: "0.1.14",
		URL: "https://github.com/assadigit/hibana-desktop/releases/latest",
	})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{Message: "update: download: github answered 502"}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil {
		t.Fatalf("a failing apply resolves as a verdict: %v", err)
	}
	if out.OK || out.Message == "" || out.PageOpened {
		t.Fatalf("out=%+v — no hook means no page claim", out)
	}
}

func TestUpdateApplyFailureWithoutACachedURLOpensNothing(t *testing.T) {
	// A cached verdict without a URL (a hostile/edge shape) degrades
	// quietly — never a panic, never a false page claim.
	a, _ := newBridge(t)
	var opened int
	a.SetUpdateOpenURL(func(string) { opened++ })
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.13", Latest: "0.1.14"})
	a.SetUpdateApply(func(context.Context, func(update.Progress)) (update.ApplyResult, error) {
		return update.ApplyResult{Message: "update: download: github answered 502"}, nil
	})
	out, err := a.ApplyUpdate()
	if err != nil || out.OK || out.PageOpened {
		t.Fatalf("out=%+v, %v — a missing URL must not open or claim a page", out, err)
	}
	if opened != 0 {
		t.Fatalf("a missing URL must never call the opener (called %d)", opened)
	}
}

// TestUpdatePopOncePerVersion — THE PROACTIVE POP'S GATE (WEB-13 item 10):
// the event payload's pop flag is true exactly ONCE per version (the mirror
// row is the memory — the island never touches storage); unwired hooks never
// pop; a NEW version pops again; a read error degrades to
// pop-once-per-process while the write self-heals the row.
func TestUpdatePopOncePerVersion(t *testing.T) {
	a, _ := newBridge(t)

	// Unwired hooks: the flag stays false (the tests' shape — the pill path
	// is unaffected).
	var mu sync.Mutex
	var pops []bool
	a.SetUpdateEmit(func(name string, payload map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		pops = append(pops, payload["pop"] == true)
	})
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.120", Latest: "0.1.121"})
	if len(pops) != 1 || pops[0] {
		t.Fatalf("pops=%v — unwired hooks must never pop", pops)
	}

	// The wired gate: the first event for a version pops, the repeat (the
	// 2h loop's re-check) does not, a NEW version pops again.
	row := ""
	a.SetUpdatePopState(
		func() (string, bool, error) { return row, row != "", nil },
		func(v string) error { row = v; return nil },
	)
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.120", Latest: "0.1.121"})
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.120", Latest: "0.1.121"})
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.121", Latest: "0.1.122"})
	mu.Lock()
	defer mu.Unlock()
	if len(pops) != 4 || !pops[1] || pops[2] || !pops[3] {
		t.Fatalf("pops=%v — the once-per-version law (pop, no-pop, new-version pop)", pops)
	}
	if row != "0.1.122" {
		t.Fatalf("the mirror row must record the last popped version (got %q)", row)
	}
}

// TestUpdatePopReadErrorStillWrites — a read error (a cold mirror) pops
// anyway (once per process at worst) and the write still lands, so a healthy
// row self-heals on the very first event.
func TestUpdatePopReadErrorStillWrites(t *testing.T) {
	a, _ := newBridge(t)
	var mu sync.Mutex
	var popFlags []bool
	a.SetUpdateEmit(func(name string, payload map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		popFlags = append(popFlags, payload["pop"] == true)
	})
	var written string
	a.SetUpdatePopState(
		func() (string, bool, error) { return "", false, fmt.Errorf("meta: cold") },
		func(v string) error { written = v; return nil },
	)
	a.NotifyUpdateAvailable(update.CheckResult{Available: true, Current: "0.1.120", Latest: "0.1.121"})
	mu.Lock()
	defer mu.Unlock()
	if len(popFlags) != 1 || !popFlags[0] {
		t.Fatalf("popFlags=%v — a read error must still pop (the self-healing write lands)", popFlags)
	}
	if written != "0.1.121" {
		t.Fatalf("the write must land even when the read failed (got %q)", written)
	}
}
