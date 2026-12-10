package sync

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/store"
)

// TestM4WakePathScenarios — offline-1to1 Phase 1's teeth (spec §3.2.5) over
// the REAL chain: the localnode at the pin behind the fault proxy, the real
// engine + mirror + Lane B registry, and the REAL Loop wired exactly like
// main.go (SetOnWrite → Wake(WakeWrite); the loop's own full rounds). The
// cadence is an HOUR inside the test so no tick can confound a wake arm —
// every round that fires below was fired by a WAKE, never the ticker:
//
//  1. the write wake ships a fresh op within seconds (the G9 debounce);
//  2. the OFFLINE write's drain fires within seconds too (the queued
//     op's attempts climb — the debounce ran, failed, and the ladder
//     re-armed), then the ONLINE wake lands it (G10);
//  3. the focus wake runs a full round, throttled inside the window (G11);
//  4. the cadence wake re-arms the ticker at the new value (D-02);
//  5. the sheet's Retry/Restore round is a FULL round — the pull moves
//     (G12), the revived op ships;
//  6. the backoff tick drains MEDIA too (G13): an offline queued banner's
//     ladder is the media queue's own, and the tick that ships it needs
//     no cadence round at all.
func TestM4WakePathScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M4 wake-path scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- the real server + the fault proxy (the S13 harness's own) ---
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
	t.Logf("localnode up: %s (db %s, fixture project %s)", st.Base, st.DbPath, st.Ids.KanbanProjectID)

	fault := newS13Fault(st.Base)
	proxy := httptest.NewUnstartedServer(fault.handler())
	proxy.Listener = mustListen(t, 0)
	proxy.Start()
	t.Cleanup(proxy.Close)

	// The engine + mirror + registry + THE LOOP (main.go's wiring, verbatim
	// in shape — only the timings shrink so the arms run in seconds).
	mirrorPath := filepath.Join(t.TempDir(), "mirror.db")
	mediaDir := filepath.Join(t.TempDir(), "media")
	newEngine := func() (*Engine, *store.Store, *api.Client) {
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		mirror, err := store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		if err := mirror.SetMediaDir(mediaDir); err != nil {
			t.Fatalf("media dir: %v", err)
		}
		e := New(c, mirror)
		e.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		return e, mirror, c
	}
	e, mirror, client := newEngine()
	t.Cleanup(func() { mirror.Close() })

	// The spark-folder + banner fixtures (the G13 arm's media lane), live.
	resp, err := client.Request(ctx, "POST", "/api/projects/sparks/folders", []byte(`{"name":"M4 scenario folder","icon":"📁"}`))
	if err != nil || resp.Status != 201 {
		t.Fatalf("folder create: %v %d", err, resp.Status)
	}
	var fr struct {
		Folder struct{ ID string }
	}
	if err := json.Unmarshal(resp.Body, &fr); err != nil || fr.Folder.ID == "" {
		t.Fatalf("folder id: %v %s", err, resp.Body)
	}

	// The warm mirror + the loop.
	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := e.RefreshChrome(ctx); err != nil {
		t.Fatalf("chrome refresh: %v", err)
	}
	outboxEvents := 0
	logMu := &loopLog{}
	loopLogf := func(f string, args ...any) {
		logMu.logf(f, args...)
		t.Logf(f, args...)
	}
	loop := NewLoop(LoopConfig{
		Engine:        e,
		Cadence:       time.Hour, // no tick inside the battery — every round below is a WAKE's
		WriteDebounce: 150 * time.Millisecond,
		FocusThrottle: 300 * time.Millisecond,
		OnAuthLost: func(reason string) {
			t.Errorf("a wake-path round hit a session loss (%s) — not this battery's arm", reason)
		},
		OnOutboxChange: func() { outboxEvents++ },
		Logf:           loopLogf,
	})
	reg := localapi.New(mirror)
	reg.SetOnWrite(func() { loop.Wake(WakeWrite) }) // main.go's G9 wiring
	loopCtx, loopCancel := context.WithCancel(ctx)
	t.Cleanup(loopCancel)
	go loop.Run(loopCtx)

	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the Kanban writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	// The server truth (never the mirror — §14.3's assertion rule).
	boardTaskTitles := func() map[string]bool {
		t.Helper()
		resp, err := client.RequestFresh(ctx, "GET", api.BoardPath(st.Ids.KanbanProjectID), nil)
		if err != nil {
			t.Fatalf("board read: %v", err)
		}
		var board struct {
			Tasks []map[string]any `json:"tasks"`
		}
		if err := json.Unmarshal(resp.Body, &board); err != nil {
			t.Fatalf("board decode: %v", err)
		}
		titles := map[string]bool{}
		for _, row := range board.Tasks {
			if s, ok := row["title"].(string); ok {
				titles[s] = true
			}
		}
		return titles
	}
	// roundsDone counts the loop's COMPLETED full rounds (the log seam — the
	// round's "round done" line prints after the round finished and before
	// the loop re-arms its clocks; the count is the arms' idle guard).
	roundsDone := func() int { return logMu.count("round done") }
	throttled := func() int { return logMu.count("focus wake throttled") }
	waitIdle := func() {
		t.Helper()
		// Wait for the loop to go quiet: rounds already in flight may still
		// COMPLETE (a previous arm's wake whose round is mid-pull) — the
		// guard is STABILITY (no round completed for a beat), never "the
		// count equals the entry sample". Once stable for 500ms the loop's
		// lastRound is ≥500ms old — past the arm's throttle window — so the
		// next wake is guaranteed to fire, not throttle against a tail.
		last, lastChange := -1, time.Now()
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if n := roundsDone(); n != last {
				last, lastChange = n, time.Now()
			}
			if last >= 0 && time.Since(lastChange) >= 500*time.Millisecond {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("the loop never went idle (rounds done: %d)", last)
	}
	// serverWrite mints a task SERVER-SIDE (through the client, never Lane B)
	// so the next pull is a live 200 — the mirror-count observable the focus
	// + cadence arms read (a 304 pull honestly moves NOTHING: nothing
	// changed server-side, so nothing lands — a forced change is the only
	// honest way to SEE a round).
	serverWrite := func(title string) {
		t.Helper()
		resp, err := client.Request(ctx, "POST", "/api/projects/"+st.Ids.KanbanProjectID+"/devtasks",
			[]byte(mustJSON(t, map[string]any{"title": title, "status": "planned", "priority": "medium"})))
		if err != nil || resp.Status != http.StatusCreated {
			t.Fatalf("the server-side write (%s): %v %d", title, err, resp.Status)
		}
	}
	mirrorTaskCount := func() int64 {
		t.Helper()
		n, err := mirror.CountRows(ctx, "dev_tasks")
		if err != nil {
			t.Fatalf("mirror count: %v", err)
		}
		return n
	}
	waitFor := func(what string, fn func() bool, within time.Duration) {
		t.Helper()
		deadline := time.Now().Add(within)
		for !fn() {
			if time.Now().After(deadline) {
				t.Fatalf("%s: never happened within %s", what, within)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	_ = outboxEvents // the arms read the queues' own truth; the event is the UI's

	fault.release()

	// =========================================================================
	// ARM 1 — THE WRITE WAKE SHIPS A FRESH OP IN SECONDS (G9, online): the
	// create lands locally, the SetOnWrite wake fires, the debounce drains,
	// and the server holds the row — with the ticker at an hour, ONLY the
	// debounce could have shipped it.
	// =========================================================================
	t.Run("write_wake_ships_in_seconds", func(t *testing.T) {
		rec := localWrite("POST", "/api/projects/"+st.Ids.KanbanProjectID+"/devtasks",
			mustJSON(t, map[string]any{"title": "M4 write-wake task", "status": "planned", "priority": "medium"}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the local create: %d %s", rec.Code, rec.Body.String())
		}
		waitFor("the write-wake drain to ship the create", func() bool {
			rows, _ := mirror.ListOutbox(ctx)
			return len(rows) == 0
		}, 5*time.Second)
		waitFor("the server to hold the row", func() bool {
			return boardTaskTitles()["M4 write-wake task"]
		}, 3*time.Second)
	})

	// =========================================================================
	// ARM 2 — THE OFFLINE WRITE'S DRAIN FIRES WITHIN SECONDS (the queued
	// op's attempts climb: the debounce ran and failed and the ladder
	// re-armed), THEN THE ONLINE WAKE LANDS IT (G10).
	// =========================================================================
	t.Run("offline_write_then_online_wake", func(t *testing.T) {
		createPath := "/api/projects/" + st.Ids.KanbanProjectID + "/devtasks"
		fault.scriptOffline("POST", createPath, 50)
		rec := localWrite("POST", createPath,
			mustJSON(t, map[string]any{"title": "M4 offline-wake task", "status": "planned", "priority": "medium"}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline create: %d %s", rec.Code, rec.Body.String())
		}
		// The drain FIRED: the row's attempts climb past 1 (the debounce's
		// one attempt) inside the window — nothing but the wake path ran.
		waitFor("the offline drain to fire (attempts ≥ 2)", func() bool {
			rows, _ := mirror.ListOutbox(ctx)
			for _, r := range rows {
				if r.Entity == "devtask.create" && r.Attempts >= 2 {
					return true
				}
			}
			return false
		}, 10*time.Second)
		// The reconnect wake: a full round, the op lands server-side.
		fault.release()
		loop.Wake(WakeOnline)
		waitFor("the online wake to land the held op", func() bool {
			rows, _ := mirror.ListOutbox(ctx)
			return len(rows) == 0
		}, 8*time.Second)
		waitFor("the server to hold the offline-created row", func() bool {
			return boardTaskTitles()["M4 offline-wake task"]
		}, 3*time.Second)
	})

	// =========================================================================
	// ARM 3 — THE FOCUS WAKE RUNS A FULL ROUND, THROTTLED INSIDE THE WINDOW
	// (G11): the first wake moves the pull watermark; the immediate second is
	// refused; one window later it fires again.
	// =========================================================================
	t.Run("focus_wake_round_and_throttle", func(t *testing.T) {
		waitIdle() // arm 2's online round's tail must never race this arm
		roundsBase := roundsDone()
		serverWrite("M4 focus-round row (first)")
		before := mirrorTaskCount()
		loop.Wake(WakeFocus)
		waitFor("the focus wake's round to pull the server row", func() bool {
			return mirrorTaskCount() == before+1
		}, 8*time.Second)
		// The mirror moves MID-ROUND (the pull phase); wait for the round to
		// COMPLETE before the throttle check — its own "round done" line is
		// the loop's clock re-arm moment, and the in-window wake must be
		// evaluated against THAT.
		waitFor("the focus round to complete", func() bool {
			return roundsDone() == roundsBase+1
		}, 8*time.Second)
		// The in-window second wake: THROTTLED — no second round lands.
		beforeThrottle := throttled()
		loop.Wake(WakeFocus)
		time.Sleep(150 * time.Millisecond)
		if got := throttled(); got == beforeThrottle {
			t.Fatal("the in-window focus wake was never evaluated against the throttle")
		}
		if got := roundsDone(); got != roundsBase+1 {
			t.Fatalf("the in-window focus wake ran a round anyway (rounds %d -> %d)", roundsBase+1, got)
		}
		// Past the throttle window: it fires again and lands its own row.
		time.Sleep(350 * time.Millisecond)
		serverWrite("M4 focus-round row (second)")
		before = mirrorTaskCount()
		loop.Wake(WakeFocus)
		waitFor("the post-window focus wake's round to pull the second row", func() bool {
			return mirrorTaskCount() == before+1
		}, 8*time.Second)
	})

	// =========================================================================
	// ARM 4 — THE CADENCE WAKE RE-ARMS THE TICKER (D-02): the read hook
	// returns the new value, the wake lands, and the FIRST tick at the new
	// cadence fires a round all by itself (no wake, no manual round).
	// =========================================================================
	t.Run("cadence_wake_rearms_the_ticker", func(t *testing.T) {
		waitIdle()
		newCadence := time.Duration(0)
		loop.cfg.CadenceRead = func() (time.Duration, bool) {
			if newCadence == 0 {
				return 0, false
			}
			return newCadence, true
		}
		newCadence = 250 * time.Millisecond
		serverWrite("M4 cadence-tick row")
		before := mirrorTaskCount()
		loop.Wake(WakeCadence)
		// The ticker's OWN tick (no further wakes) pulls the row in.
		waitFor("the re-armed ticker's own round to pull the row", func() bool {
			return mirrorTaskCount() == before+1
		}, 6*time.Second)
		if got := logMu.count("cadence re-armed"); got != 1 {
			t.Fatalf("the cadence wake re-armed %d time(s), want 1", got)
		}
		// Put the ticker BACK to the battery's hour cadence (the re-arm is
		// the same wake the settings row rides — the later arms' "only a wake
		// fired this" guarantee depends on it; leaving a 250ms tick running
		// would turn every later arm into the ticker's own story).
		newCadence = time.Hour
		loop.Wake(WakeCadence)
		waitFor("the ticker to re-arm back to the hour cadence", func() bool {
			return logMu.count("cadence re-armed") == 2
		}, 4*time.Second)
		newCadence = 0
		loop.cfg.CadenceRead = func() (time.Duration, bool) { return 0, false }
	})

	// =========================================================================
	// ARM 5 — THE SHEET'S RETRY RUNS A FULL ROUND (G12): a dead op (five
	// 500s — the ladder drove the attempts), then RetryOp + SyncSheetNow —
	// the revived op SHIPS and the pull's watermark moves in the same nudge.
	// =========================================================================
	t.Run("sheet_retry_is_a_full_round", func(t *testing.T) {
		target := "/api/devtasks/" + mustFirstFixtureTaskID(t, ctx, client, st)
		fault.scriptInject("PATCH", target, 500, 50)
		if rec := localWrite("PATCH", target, mustJSON(t, map[string]any{"title": "M4 sheet-retry task (dead-lettered)"})); rec.Code != http.StatusOK {
			t.Fatalf("the patch write: %d %s", rec.Code, rec.Body.String())
		}
		// Five 500s → dead (the write wake's ladder drives the attempts).
		waitFor("the op to dead-letter", func() bool {
			rows, _ := mirror.ListOutbox(ctx, store.OutboxStateDead)
			return len(rows) == 1
		}, 40*time.Second)
		fault.release()
		seq := func() int64 {
			rows, _ := mirror.ListOutbox(ctx, store.OutboxStateDead)
			if len(rows) != 1 {
				return -1
			}
			return rows[0].Seq
		}()
		if seq < 0 {
			t.Fatal("the dead row vanished before the Retry")
		}
		// A server-side row is pending so the sheet round's PULL is a live
		// 200 — G12's own production scenario (a dead op means the server
		// moved; the sheet's action must catch the drift, not just ship).
		serverWrite("M4 sheet-round pull row")
		if err := e.RetryOp(ctx, seq); err != nil {
			t.Fatalf("RetryOp: %v", err)
		}
		res, err := e.SyncSheetNow(ctx) // the sheet's nudge — the G12 full round
		if err != nil {
			t.Fatalf("SyncSheetNow: %v", err)
		}
		if len(res.PullErrs) != 0 {
			t.Fatalf("the sheet round's pull failed: %v", res.PullErrs)
		}
		if res.Pulled < 1 {
			t.Fatal("the sheet round never PULLED — SyncSheetNow is still drain-only (G12 regressed)")
		}
		waitFor("the revived op to ship", func() bool {
			rows, _ := mirror.ListOutbox(ctx, store.OutboxStateDead)
			return len(rows) == 0
		}, 8*time.Second)
		if res.Drain.Done == 0 {
			t.Fatalf("the sheet round's drain shipped nothing (done=%d) — the revived op never landed", res.Drain.Done)
		}
		waitFor("the server to hold the retried title", func() bool {
			return boardTaskTitles()["M4 sheet-retry task (dead-lettered)"]
		}, 3*time.Second)
	})

	// =========================================================================
	// ARM 6 — THE BACKOFF TICK DRAINS MEDIA TOO (G13): an offline queued
	// banner's ladder is the media queue's OWN (the attempts climb with the
	// JSON queue empty), and the tick that ships it needs no cadence round —
	// then the server's own row carries the banner.
	// =========================================================================
	t.Run("backoff_tick_drains_media", func(t *testing.T) {
		png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48})
		bannerPath := "/api/projects/sparks/folders/" + fr.Folder.ID + "/banner"
		fault.scriptOffline("PUT", bannerPath, 50)
		rec := localWrite("PUT", bannerPath, mustJSON(t, map[string]any{"dataBase64": png64, "mimeType": "image/png"}))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline banner PUT: %d %s", rec.Code, rec.Body.String())
		}
		// The media ladder fired on its own verdict: the row's attempts
		// climb (the write wake ran the media drain, held, and the MEDIA
		// half of the ladder re-armed — the JSON queue is empty the whole
		// time, so NextDrainDelay alone would have armed nothing).
		waitFor("the media ladder to fire (attempts ≥ 2)", func() bool {
			rows, err := mirror.ListMediaQueue(ctx, store.MediaQueueStatePending, store.MediaQueueStateInflight)
			if err != nil || len(rows) == 0 {
				return false
			}
			return rows[0].Attempts >= 2
		}, 10*time.Second)
		// The tick ships it: the media row drains through the backoff tick
		// (no wake, no cadence — the armed timer itself), and the server's
		// folder row carries the banner.
		fault.release()
		waitFor("the backoff tick to ship the banner", func() bool {
			rows, _ := mirror.ListMediaQueue(ctx)
			return len(rows) == 0
		}, 10*time.Second)
		// The server truth: the banner FILE route (the folders list JSON
		// does not select banner_path at the pin — index.ts:553's column
		// list — so the file GET is the honest read of what the server
		// holds; 200 + the queued bytes = the landed upload).
		waitFor("the server to serve the uploaded banner bytes", func() bool {
			resp, err := client.RequestFresh(ctx, "GET", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner/file", nil)
			return err == nil && resp.Status == http.StatusOK && len(resp.Body) == 16
		}, 6*time.Second)
	})
}

// mustFirstFixtureTaskID answers the fixture board's first task id (the G12
// arm's PATCH target — a server-known row).
func mustFirstFixtureTaskID(t *testing.T, ctx context.Context, c *api.Client, st *s13State) string {
	t.Helper()
	resp, err := c.RequestFresh(ctx, "GET", api.BoardPath(st.Ids.KanbanProjectID), nil)
	if err != nil {
		t.Fatalf("board read: %v", err)
	}
	var board struct {
		Tasks []map[string]any `json:"tasks"`
	}
	if err := json.Unmarshal(resp.Body, &board); err != nil || len(board.Tasks) == 0 {
		t.Fatalf("board decode: %v %s", err, resp.Body)
	}
	id, _ := board.Tasks[0]["id"].(string)
	if id == "" {
		t.Fatal("the fixture board's first task carries no id")
	}
	return id
}
