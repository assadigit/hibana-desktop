package sync

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"hibana/desktop/internal/api"
)

// THE SYNC LOOP — the §10 cadence, M4-complete (offline-1to1 Phase 1):
// the six trigger sources of the original contract, all live —
//
//	on app start          the boot round below (round() before the loop)
//	every N minutes       the pull ticker (N = the settings row, default 5)
//	after the last write  Wake(WakeWrite) → the 2s debounce → drainOnly
//	window focus          Wake(WakeFocus) → a full round, throttled ≥30s
//	internet returns      Wake(WakeOnline) → a full round, now
//	manual                the Sync button (SyncRound) + the tray's Sync now
//	                    (Wake(WakeManual)) + the sheet's actions
//
// G9 (the after-write debounce): every Lane B write fires the registry's
// SetOnWrite hook, which WAKES the loop; the loop RESETS the 2-second
// writeTimer — the drain fires ~2s after the LAST write, never per write
// (the debounce is the whole point: a burst of edits is ONE drain). A
// stale-receive on the reset (the timer fired while a round was running and
// its value still sits in the channel) costs ONE extra drainOnly on a
// likely-empty queue — harmless by the same argument the backoff timer's
// Reset carries (the serializer prevents overlap; the queue read is cheap).
//
// G10 (reconnect) + G11 (focus): desktop-wake.js (all six island pages)
// binds the WebView's `online` and `focus` events to the SyncWake bridge
// binding, which wakes the loop — online unconditionally (a reconnect
// should converge immediately; the WebView fires it once per transition,
// and a flapping link only costs cheap 304 rounds behind the serializer),
// focus through the ≥30s throttle (a focus-happy user must not turn the
// loop into a poller). The 5-min cadence stays as the belt under both.
//
// G13 (the backoff tick drains media too): drainOnly — the shared body of
// the backoff tick AND the write-debounce — runs BOTH drains (the JSON
// outbox then the media queue, the SyncRound order), arms BOTH retry
// ladders (NextDrainDelay + NextMediaDrainDelay, the longer one wins), and
// emits the outbox event whenever either queue moved.
//
// THE ROUND SERIALIZER (S18) is unchanged: PullAll / Drain / DrainMedia each
// take roundMu themselves, so a wake-triggered round interleaves with a
// manual SyncRound or a cadence round exactly like the old loop's did —
// converging, never overlapping.
type WakeKind string

const (
	// WakeWrite is the after-write debounce trigger (SetOnWrite): the loop
	// resets the 2s drain timer; the LAST write in a burst owns the fire.
	WakeWrite WakeKind = "write"
	// WakeOnline is the reconnect trigger (the WebView's `online` event): a
	// full round now — held outbox work ships the moment the network is back.
	WakeOnline WakeKind = "online"
	// WakeFocus is the window-focus trigger: a full round, throttled to at
	// most one per FocusThrottle (≥30s) since the last completed round.
	WakeFocus WakeKind = "focus"
	// WakeManual is the tray's "Sync now" (D-02): a full round, unthrottled
	// — a menu click is a deliberate ask, exactly like the Sync button.
	WakeManual WakeKind = "manual"
	// WakeCadence re-reads the configured pull cadence (the settings row's
	// SetSyncCadence fired it): the ticker re-arms when the value moved.
	WakeCadence WakeKind = "cadence"
)

// The cadence preference — the settings row's meta row (the theme's
// SetThemePersist precedent; the store's SetMeta carries busy_timeout from
// Open, decision 122's law).
const (
	// CadenceMetaKey is the mirror meta row holding the pull cadence in
	// whole minutes ("5" = every 5 minutes).
	CadenceMetaKey = "sync.pull_every_minutes"
	// DefaultCadenceMinutes is the contract's own default (§7 S7: "every 5
	// minutes") — a missing/garbage row must never change it silently.
	DefaultCadenceMinutes = 5
	// MinCadenceMinutes / MaxCadenceMinutes are D-02's configured range.
	MinCadenceMinutes = 1
	MaxCadenceMinutes = 60
)

// NormalizeCadenceMinutes is the boot-read resolution: a usable value inside
// D-02's 1–60 range stands (61 clamps to 60 — a typo must not kill the
// cadence), everything unreadable falls back to the 5-minute default (the
// startupPreference discipline: never a dead loop from a bad row).
func NormalizeCadenceMinutes(n int) int {
	switch {
	case n >= MinCadenceMinutes && n <= MaxCadenceMinutes:
		return n
	case n > MaxCadenceMinutes:
		return MaxCadenceMinutes
	default:
		return DefaultCadenceMinutes
	}
}

// CadenceFromMeta resolves the persisted row (the GetMeta pair). An absent
// row reads the default; a stored value normalizes through the boot law.
func CadenceFromMeta(v string, ok bool) int {
	if !ok || v == "" {
		return DefaultCadenceMinutes
	}
	minutes := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			return DefaultCadenceMinutes // garbage never reaches atoi
		}
		minutes = minutes*10 + int(c-'0')
		if minutes > MaxCadenceMinutes {
			break // clamp below, without the overflow walk
		}
	}
	return NormalizeCadenceMinutes(minutes)
}

// The loop's own timing defaults (the contract's numbers; the tests shrink
// them through the config).
const (
	// DefaultWriteDebounce is G9's "~2 s after the LAST local write".
	DefaultWriteDebounce = 2 * time.Second
	// DefaultFocusThrottle is G11's "throttled ≥30 s since the last round".
	DefaultFocusThrottle = 30 * time.Second
)

// LoopConfig wires the loop to the shell. Every hook is optional except the
// engine: nil callbacks are logged misses, never panics (the harness wires
// its own seats — the hub emit, the t.Logf logger — and main.go wires the
// bridge's NotifyAuthLost + the hibana:outbox EventsEmit).
type LoopConfig struct {
	Engine *Engine
	// Cadence is the boot pull tick (main.go reads the meta row; the harness
	// passes its 20s E2E cadence — the one recorded deviation, now a value).
	Cadence time.Duration
	// WriteDebounce / FocusThrottle default to the contract constants; the
	// wake-path unit tests shrink them so the arms run in milliseconds.
	WriteDebounce time.Duration
	FocusThrottle time.Duration
	// CadenceRead re-resolves the configured cadence on every
	// Wake(WakeCadence); ok=false keeps the current ticker (an unreadable
	// row must never re-arm a wrong cadence). Nil = the cadence is fixed.
	CadenceRead func() (time.Duration, bool)
	// OnAuthLost relays a pull-401 (the login card reopens above whatever
	// the user is looking at — the same relay the manual round carries).
	OnAuthLost func(reason string)
	// OnOutboxChange relays the hibana:outbox event (queued work moved —
	// the badges, the count and the quiet line repaint from the queue).
	OnOutboxChange func()
	// OnServerReachable fires at the round's tail when the pull phase landed
	// CLEAN (M5/G4: the server answered every scope — reachable AND the
	// session live). main.go wires it to the bridge's deferred-preference
	// flush (FlushPendingLanguage — decision 130): one PATCH through the
	// same write path, bounded by its own deadline, a no-op when nothing is
	// owed. It runs INSIDE the round, before RefreshChrome, so the same
	// round's me-capture carries the flushed value; the round serializer
	// makes it single-flight by construction. Nil = nothing is wired (the
	// loop_test arms pin both directions).
	OnServerReachable func()
	// Logf is the loop's logger (nil = the stdlib log — the loop's rounds
	// are the sync engine's own log lines' shape).
	Logf func(format string, args ...any)
	// Now is the clock seam (the wake-path unit tests' fake time is not
	// needed — the arms wait real milliseconds; kept for honest throttling).
	Now func() time.Time
}

// Loop is the shell's one cadence owner. Wake is safe from any goroutine
// (the write hook fires on Lane B's handler threads); Run owns the loop.
type Loop struct {
	cfg     LoopConfig
	wakeCh  chan WakeKind
	started bool
}

// wakeQueue is deep enough that a burst of writes (each firing SetOnWrite)
// can never block a Lane B handler thread on the loop — the write wakes
// coalesce into the debounce anyway, and a dropped wake only ever delays
// (the cadence belt always fires next).
const wakeQueue = 16

// NewLoop fills the config's defaults (the contract's timing constants) and
// builds the wake channel. Call Wake from any goroutine, Run once.
func NewLoop(cfg LoopConfig) *Loop {
	if cfg.WriteDebounce <= 0 {
		cfg.WriteDebounce = DefaultWriteDebounce
	}
	if cfg.FocusThrottle <= 0 {
		cfg.FocusThrottle = DefaultFocusThrottle
	}
	if cfg.Logf == nil {
		cfg.Logf = log.Printf
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Loop{cfg: cfg, wakeCh: make(chan WakeKind, wakeQueue)}
}

// Wake nudges the loop (non-blocking by design: a full queue drops the nudge
// — the write wakes coalesce, and online/focus wakes are user-driven one-offs
// the cadence belt covers).
func (l *Loop) Wake(kind WakeKind) {
	select {
	case l.wakeCh <- kind:
	default:
	}
}

// logf is the nil-safe logger with the loop's own prefix.
func (l *Loop) logf(format string, args ...any) {
	l.cfg.Logf("hibana sync loop: "+format, args...)
}

// round runs one FULL round — the loop-round shape main.go's syncLoop always
// owned: the delta pull (all scopes), the chrome refresh (the me cache the
// Lane B render reads), then BOTH drains in the SyncRound order, the
// outbox event when either queue moved, and BOTH backoff ladders armed from
// their own verdicts (the longer delay wins — the queues retry at their own
// pace, never the slower one's). The arming is the round's own tail — a
// full round that leaves work held retries on the §8.3 ladder, never by
// waiting out the whole pull cadence (the law the old syncLoop's round
// carried; losing it would turn every wake/tick round into a
// cadence-paced retry).
func (l *Loop) round(ctx context.Context, drainTimer *time.Timer) {
	e := l.cfg.Engine
	if e == nil {
		l.logf("round skipped (no engine)")
		return
	}
	pulls, errs := e.PullAll(ctx)
	// M5 (G4/D-04): a clean pull phase proves the server reachable AND the
	// session live — the deferred-preference flush ships here, before
	// the chrome refresh so the same round's me capture carries the new
	// value (the hook is a no-op when nothing is owed; the 10s language
	// deadline bounds the worst case, and the server was just proven up).
	if len(errs) == 0 && l.cfg.OnServerReachable != nil {
		l.cfg.OnServerReachable()
	}
	_ = e.RefreshChrome(ctx)
	rows := 0
	for _, p := range pulls {
		rows += p.Upserted + p.Deleted
		if p.Fallback {
			rows += p.FallbackBoards
		}
	}
	for _, err := range errs {
		var se *api.StatusError
		if errors.As(err, &se) && se.Status == http.StatusUnauthorized && l.cfg.OnAuthLost != nil {
			l.cfg.OnAuthLost("pull-401")
		}
		l.cfg.Logf("hibana sync: %v", err)
	}
	res, err := e.Drain(ctx)
	if err != nil {
		l.cfg.Logf("hibana sync: drain: %v", err)
	}
	mres, merr := e.DrainMedia(ctx)
	if merr != nil {
		l.cfg.Logf("hibana sync: media drain: %v", merr)
	}
	if mres.Done > 0 || len(mres.Dropped) > 0 || len(mres.Dead) > 0 {
		l.cfg.Logf("hibana sync: media round (done/dropped/dead: %d/%d/%d)", mres.Done, len(mres.Dropped), len(mres.Dead))
	}
	if rows > 0 || res.Done > 0 || res.Dropped > 0 || res.Held > 0 || res.Dead > 0 {
		l.cfg.Logf("hibana sync: round done (rows pulled: %d, outbox done/dropped/held/dead: %d/%d/%d/%d)", rows, res.Done, res.Dropped, res.Held, res.Dead)
	}
	if res.Done > 0 || res.Dropped > 0 || res.Dead > 0 || mres.Done > 0 || len(mres.Dropped) > 0 || len(mres.Dead) > 0 {
		if l.cfg.OnOutboxChange != nil {
			l.cfg.OnOutboxChange()
		}
	}
	l.armBackoff(ctx, drainTimer, res, mres)
}

// drainOnly is the push half — the backoff tick's and the write-debounce's
// shared body (G13): the JSON outbox, then the media queue, the outbox event
// when either moved, and BOTH ladders armed from the verdicts (the longer
// delay wins — the queues retry at their own pace, never the slower one's).
// No pull, no chrome — a fresh local op ships in seconds without paying a
// pull's round-trips.
func (l *Loop) drainOnly(ctx context.Context, from string, drainTimer *time.Timer) {
	e := l.cfg.Engine
	if e == nil {
		l.logf("%s drain skipped (no engine)", from)
		return
	}
	res, err := e.Drain(ctx)
	if err != nil {
		l.cfg.Logf("hibana sync: %s drain: %v", from, err)
	}
	mres, merr := e.DrainMedia(ctx)
	if merr != nil {
		l.cfg.Logf("hibana sync: %s media drain: %v", from, merr)
	}
	if res.Done > 0 || res.Held > 0 || res.Dead > 0 || mres.Done > 0 || mres.Held > 0 || len(mres.Dead) > 0 {
		l.logf("%s drain (outbox done/held/dead: %d/%d/%d, media done/held/dead: %d/%d/%d)",
			from, res.Done, res.Held, res.Dead, mres.Done, mres.Held, len(mres.Dead))
	}
	if res.Done > 0 || res.Dropped > 0 || res.Dead > 0 || mres.Done > 0 || len(mres.Dropped) > 0 || len(mres.Dead) > 0 {
		if l.cfg.OnOutboxChange != nil {
			l.cfg.OnOutboxChange()
		}
	}
	l.armBackoff(ctx, drainTimer, res, mres)
}

// armBackoff arms the drain timer from BOTH verdicts — the JSON ladder and
// the media ladder (the M4 media half: an offline queued upload retries on
// its own backoff, exactly like a held JSON op, instead of waiting out the
// whole pull cadence).
func (l *Loop) armBackoff(ctx context.Context, drainTimer *time.Timer, res DrainResult, mres MediaDrainResult) {
	e := l.cfg.Engine
	d := e.NextDrainDelay(ctx, res)
	if m := e.NextMediaDrainDelay(ctx, mres); m > d {
		d = m
	}
	if d > 0 {
		drainTimer.Reset(d)
	}
}

// Run is the loop body — the boot round, then the four select seats (the
// tick, the backoff, the write debounce, the wakes). Cancel ctx to stop.
func (l *Loop) Run(ctx context.Context) {
	// The adaptive drain timer — armed by the round/drain bodies from the
	// verdicts; a plain Reset on an unfired timer is safe (the docs'
	// stale-receive hazard only exists when the channel already holds a
	// value, which only this loop drains — and a stale fire costs one
	// drainOnly on an empty queue).
	drainTimer := time.NewTimer(time.Hour)
	drainTimer.Stop()
	// G9's debounce seat: reset by every WakeWrite, fired ~2s after the
	// last local write into drainOnly. Same stale-receive argument.
	writeTimer := time.NewTimer(time.Hour)
	writeTimer.Stop()
	// The focus throttle's anchor: the last COMPLETED round. Seeded so the
	// first focus wake after boot always fires (the boot round itself
	// refreshes it, so a wake racing the boot round throttles honestly).
	lastRound := l.cfg.Now()
	if bs := l.cfg.FocusThrottle; bs > 0 {
		lastRound = lastRound.Add(-bs)
	}
	if l.cfg.Cadence <= 0 {
		l.cfg.Cadence = DefaultCadenceMinutes * time.Minute
	}
	cadence := l.cfg.Cadence

	l.round(ctx, drainTimer) // the boot round (on app start — §10's first trigger)

	pullTicker := time.NewTicker(cadence)
	defer pullTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-pullTicker.C:
			l.round(ctx, drainTimer)
			lastRound = l.cfg.Now()
		case <-drainTimer.C:
			// G13: the backoff tick drains BOTH queues now — the
			// same shared body the write-debounce rides, ladder
			// arming included.
			l.drainOnly(ctx, "backoff", drainTimer)
		case <-writeTimer.C:
			// G9: ~2s after the LAST local write — the op ships
			// without waiting out the cadence.
			l.drainOnly(ctx, "write-debounce", drainTimer)
		case kind := <-l.wakeCh:
			switch kind {
			case WakeWrite:
				writeTimer.Reset(l.cfg.WriteDebounce)
			case WakeOnline, WakeManual:
				l.logf("%s wake → a full round", kind)
				l.round(ctx, drainTimer)
				lastRound = l.cfg.Now()
			case WakeFocus:
				if since := l.cfg.Now().Sub(lastRound); since < l.cfg.FocusThrottle {
					l.logf("focus wake throttled (last round %s ago < %s)", since.Truncate(time.Millisecond), l.cfg.FocusThrottle)
				} else {
					l.logf("focus wake → a full round")
					l.round(ctx, drainTimer)
					lastRound = l.cfg.Now()
				}
			case WakeCadence:
				if l.cfg.CadenceRead == nil {
					continue
				}
				if d, ok := l.cfg.CadenceRead(); ok && d > 0 && d != cadence {
					cadence = d
					pullTicker.Reset(cadence)
					l.logf("cadence re-armed → every %s", cadence)
				}
			}
		}
	}
}
