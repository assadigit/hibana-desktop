package loopback

// s18_test.go — THE S18 AIRPLANE-MODE E2E HARNESS (spec §15A row S18's own
// build + §14.4 at a release gate): the R2 checklist's first box — the
// Kanban airplane-mode end-to-end as ONE CONTINUOUS STORY through the REAL
// chain, with the server killed mid-flight.
//
// THE STACK (the production wiring, mirrored from main.go piece for piece):
// the real localnode (the s10 harness's own upstream), a fault-fronted client
// (the E2E's own compact proxy — the scenario-10/11 arms need a drivable
// transport), the real mirror store, the real engine, the real bridge, the
// real Lane B registry, the real router (Lane A docs + Lane B/C/D — Loopback
// nil, the one-origin shape: this harness IS the asset server, exactly the
// production mount the router was built as the fallback of), and the real
// syncLoop cadence (the §10 pull round + the §8.3 backoff drain timer).
//
// THE ONE SYNTHESIZED PIECE (the Wails boundary): the harness serves the
// /wails/ipc.js + /wails/runtime.js blobs the Wails asset server serves in
// production — the runtime blob is a GENERIC dispatcher (every bound method
// POSTs /__probe/go/<Method>, answered by the REAL bridge call) plus the
// event relay (a /__probe/events poll that fans the hub's emissions out to
// the EventsOn registry). The RETIRED Request binding is deliberately
// absent — the S17b seam's own contract (a stale in-process dispatch must
// fail loudly; the island's traffic rides the router's HTTP path).
//
// THE CONTROL ROUTE (test-only, its own listener — the s10 pattern):
// /kill /revive (the localnode's death and return), /offline /inject
// /release (the fault proxy's arms), /kill-sessions (the 401 mid-drain
// driver — the s10/probe-online ritual: direct SQLite on the localnode DB).
//
// THE BROWSER SIDE: scripts/probe-airplane.mjs (Playwright Chromium) — the
// continuous story: the real login card round-trip, the board through the
// real chain, the OFFLINE writes (create/edit/complete/delete) through the
// real Lane B with the server DEAD, the per-card badges + the count badge +
// the quiet line + the Sync sheet's states, the offline banner on a gateway
// page, the reconnect drain (badges reach zero), the 401-mid-drain card +
// re-login resume, the 5xx dead-letter + the sheet's Retry, and the FA/RTL
// pass (the real SetLanguage binding, the serve-time re-stamping).
//
// OPT-IN: boots Node + hibana-source + Chromium and takes minutes — skipped
// unless HIBANA_S18_PROBE=1 (the desktop.yml probe lane sets it).
// HIBANA_S10_SRC names the hibana-source checkout (default: a sibling of
// this repo); PLAYWRIGHT_BROWSERS_PATH is passed through to the browser.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
	"hibana/desktop/internal/ui"
)

// ---------------------------------------------------------------- the fault proxy

// s18Fault is the E2E's own compact fault injector in front of the real
// server (the s13Fault shape, the two arms the browser story needs): a
// faithful forward + per "METHOD PATH" offline (hijack-close before any
// forwarding — a real transport failure) and injectStatus (the server's own
// error body shape, n times). The scenario-2 hang arm stays in the Go
// battery's harness (scenarios_test.go) — the browser story needs only
// these two.
type s18Fault struct {
	upstream string

	mu      sync.Mutex
	offline map[string]int
	inject  map[string]int
}

func newS18Fault(upstream string) *s18Fault {
	return &s18Fault{
		upstream: upstream,
		offline:  map[string]int{},
		inject:   map[string]int{},
	}
}

func (f *s18Fault) scriptOffline(method, path string, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.offline[method+" "+path] = n
}

func (f *s18Fault) scriptInject(method, path string, status, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inject[method+" "+path] = status<<8 | n
}

func (f *s18Fault) release() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.offline = map[string]int{}
	f.inject = map[string]int{}
}

func (f *s18Fault) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		f.mu.Lock()
		off := 0
		if v := f.offline[key]; v > 0 {
			off = 1
			if v <= 1 {
				delete(f.offline, key)
			} else {
				f.offline[key] = v - 1
			}
		}
		inj := 0
		if v, ok := f.inject[key]; ok {
			inj = v
			if v&0xff <= 1 {
				delete(f.inject, key)
			} else {
				f.inject[key] = v - 1
			}
		}
		f.mu.Unlock()

		if off > 0 {
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, herr := hj.Hijack()
				if herr == nil {
					_ = conn.Close()
					return
				}
			}
			return
		}
		if inj > 0 {
			status := inj >> 8
			body := fmt.Sprintf(`{"error":"code%d"}`, status)
			if status == http.StatusTooManyRequests {
				body = `{"error":"rate_limited"}`
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}

		// Faithful forward (the s13 shape): the trusted Origin normalized to
		// the upstream, the body buffered, the hop-by-hop set stripped.
		reqBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "e2e proxy: read body: "+err.Error(), http.StatusBadGateway)
			return
		}
		var rdr io.Reader
		if len(reqBody) > 0 {
			rdr = strings.NewReader(string(reqBody))
		}
		req, err := http.NewRequest(r.Method, f.upstream+r.URL.RequestURI(), rdr)
		if err != nil {
			http.Error(w, "e2e proxy: "+err.Error(), http.StatusBadGateway)
			return
		}
		req.Header = r.Header.Clone()
		for _, h := range []string{"Content-Length", "Host", "Connection", "Transfer-Encoding", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Upgrade"} {
			req.Header.Del(h)
		}
		if o := req.Header.Get("Origin"); o != "" {
			req.Header.Set("Origin", f.upstream)
		}
		if rf := req.Header.Get("Referer"); rf != "" {
			req.Header.Set("Referer", f.upstream+"/")
		}
		resp, err := http.DefaultTransport.RoundTrip(req)
		if s18WireLog != nil {
			if err != nil {
				s18WireLog("%s %s -> transport error %v", r.Method, r.URL.Path, err)
			} else {
				s18WireLog("%s %s -> %d", r.Method, r.URL.Path, resp.StatusCode)
			}
		}
		if err != nil {
			// THE OFFLINE SHAPE: the upstream being unreachable (killed
			// localnode) must read as a TRANSPORT failure at the client,
			// never a 502 status — a 502 would ride the drain's 5xx ladder
			// (dead-letter, not hold) and the gateway would miss the
			// offline-banner contract. Kill the connection like the offline
			// arm does.
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, herr := hj.Hijack()
				if herr == nil {
					_ = conn.Close()
					return
				}
			}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, herr := hj.Hijack()
				if herr == nil {
					_ = conn.Close()
					return
				}
			}
			return
		}
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	})
}

// ---------------------------------------------------------------- the event hub

// s18Hub is the Wails-events stand-in: the shell's emitters append, the
// runtime blob's poll drains. Exactly the events production emits at the
// same call sites (main.go's wiring).
type s18Hub struct {
	mu     sync.Mutex
	next   int64
	events []s18Event
}

type s18Event struct {
	Seq     int64           `json:"seq"`
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}

func (h *s18Hub) emit(name string, payload any) {
	var raw json.RawMessage
	if payload == nil {
		raw = json.RawMessage("null")
	} else if b, err := json.Marshal(payload); err == nil {
		raw = b
	}
	h.mu.Lock()
	h.next++
	h.events = append(h.events, s18Event{Seq: h.next, Name: name, Payload: raw})
	h.mu.Unlock()
}

func (h *s18Hub) cursor() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.next
}

func (h *s18Hub) since(seq int64) (int64, []s18Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []s18Event
	for _, ev := range h.events {
		if ev.Seq > seq {
			out = append(out, ev)
		}
	}
	return h.next, out
}

// ---------------------------------------------------------------- the blobs

// s18WireLog carries the test's wire logger (the fault proxy's forwarded
// requests — the CI flake's decisive trace: every method+path+status the
// engine's rounds actually sent).
var s18WireLog = func(string, ...any) {}

// s18BlobIPC is the /wails/ipc.js blob (the probe fleet's own stub shape).
const s18BlobIPC = "window.WailsInvoke = function (m) { /* s18 e2e: no ipc calls the probe makes */ }\n"

// s18BlobRuntime is the /wails/runtime.js blob: the generic binding
// dispatcher + the event relay. The bound surface is the REAL bridge's own
// method list (the island's resolvers read window.go.desktop.API.<Method>
// first); the RETIRED Request binding is deliberately absent (the S17b
// seam's own contract).
const s18BlobRuntime = `window.go = { desktop: { API: {} } };
(function () {
  var METHODS = ['Login', 'Logout', 'AuthState', 'AppInfo', 'SetTheme', 'SetLanguage',
    'SyncNow', 'SyncStatus', 'OutboxStatus', 'RetryOutboxOp', 'ResolveConflictAction',
    'SyncWake', 'SyncCadence', 'SetSyncCadence']; // M4: the wake + cadence bindings (desktop-wake.js + the settings row)
  for (var i = 0; i < METHODS.length; i++) {
    (function (m) {
      window.go.desktop.API[m] = function () {
        var args = Array.prototype.slice.call(arguments);
        return fetch('/__probe/go/' + m, {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(args)
        }).then(function (r) {
          return r.json().then(function (v) {
            if (v && typeof v === 'object' && v.__error) return Promise.reject(new Error(v.__error));
            return v;
          });
        });
      };
    })(METHODS[i]);
  }
  window.runtime = {
    EventsOn: function (name, cb) {
      (window.__probeEvents = window.__probeEvents || {});
      (window.__probeEvents[name] = window.__probeEvents[name] || []).push(cb);
    },
    EventsOff: function (name, cb) {
      var list = (window.__probeEvents || {})[name] || [];
      if (!cb) { delete (window.__probeEvents || {})[name]; return; }
      window.__probeEvents[name] = list.filter(function (f) { return f !== cb; });
    }
  };
  (function poll() {
    var since = -1; // the live-subscription handshake (never a replay of history)
    function tick() {
      fetch('/__probe/events?since=' + since).then(function (r) { return r.json(); }).then(function (batch) {
        if (typeof batch.next === 'number') since = batch.next;
        var list = batch.events || [];
        for (var i = 0; i < list.length; i++) {
          var cbs = (window.__probeEvents || {})[list[i].name] || [];
          for (var j = 0; j < cbs.length; j++) { try { cbs[j](list[i].payload); } catch (e) {} }
        }
      }).catch(function () {}).then(function () { setTimeout(tick, 250); });
    }
    tick();
  })();
})();
`

// s18CallBridge binds the REAL ui.API's method list to the generic blob's
// POST /__probe/go/<Method> shape — one builder so every app instance (the
// first stack AND the offline-reboot stack) serves the same bridge surface.
func s18CallBridge(bridge *ui.API) func(w http.ResponseWriter, method string, body []byte) {
	return func(w http.ResponseWriter, method string, body []byte) {
		var args []json.RawMessage
		if len(body) > 0 {
			if err := json.Unmarshal(body, &args); err != nil {
				http.Error(w, "bad args json: "+err.Error(), http.StatusBadRequest)
				return
			}
		}
		argStr := func(i int) string {
			var s string
			if i < len(args) {
				_ = json.Unmarshal(args[i], &s)
			}
			return s
		}
		argInt := func(i int) int64 {
			var n int64
			if i < len(args) {
				_ = json.Unmarshal(args[i], &n)
			}
			return n
		}
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		fail := func(err error) { _ = enc.Encode(map[string]string{"__error": err.Error()}) }
		switch method {
		case "Login":
			res, lerr := bridge.Login(argStr(0), argStr(1))
			if lerr != nil {
				fail(lerr)
				return
			}
			_ = enc.Encode(res)
		case "Logout":
			res, lerr := bridge.Logout()
			if lerr != nil {
				fail(lerr)
				return
			}
			_ = enc.Encode(res)
		case "AuthState":
			_ = enc.Encode(bridge.AuthState())
		case "AppInfo":
			_ = enc.Encode(bridge.AppInfo())
		case "SetTheme":
			res, terr := bridge.SetTheme(argStr(0))
			if terr != nil {
				fail(terr)
				return
			}
			_ = enc.Encode(res)
		case "SetLanguage":
			res, lerr := bridge.SetLanguage(argStr(0))
			if lerr != nil {
				fail(lerr)
				return
			}
			_ = enc.Encode(res)
		case "SyncNow":
			out, serr := bridge.SyncNow()
			if serr != nil {
				fail(serr)
				return
			}
			_ = enc.Encode(out)
		case "SyncStatus":
			st, serr := bridge.SyncStatus()
			if serr != nil {
				fail(serr)
				return
			}
			_ = enc.Encode(st)
		case "OutboxStatus":
			snap, serr := bridge.OutboxStatus()
			if serr != nil {
				fail(serr)
				return
			}
			_ = enc.Encode(snap)
		case "RetryOutboxOp":
			if err := bridge.RetryOutboxOp(argInt(0)); err != nil {
				fail(err)
				return
			}
			_ = enc.Encode(nil)
		case "ResolveConflictAction":
			res, cerr := bridge.ResolveConflictAction(argInt(0), argStr(1))
			if cerr != nil {
				fail(cerr)
				return
			}
			_ = enc.Encode(res)
		case "SyncWake":
			// M4/G10+G11: desktop-wake.js's online/focus events — the REAL
			// binding's kind allow-list applies (an unknown kind rejects).
			if werr := bridge.SyncWake(argStr(0)); werr != nil {
				fail(werr)
				return
			}
			_ = enc.Encode(map[string]bool{"ok": true})
		case "SyncCadence":
			// The read binding's {minutes, message} — the honest pair.
			cad, cerr := bridge.SyncCadence()
			if cerr != nil {
				fail(cerr)
				return
			}
			_ = enc.Encode(cad)
		case "SetSyncCadence":
			res, serr := bridge.SetSyncCadence(int(argInt(0)))
			if serr != nil {
				fail(serr)
				return
			}
			_ = enc.Encode(res)
		default:
			http.Error(w, "unknown bridge method "+method, http.StatusNotFound)
		}
	}
}

// s18AppServer is the app instance's HTTP shape (the asset-server form):
// the wails blobs, the /__probe/go bridge routes, the events relay, and the
// Lane A island dispatch — built per app instance so the offline-reboot
// stack (D-01's arm) serves the SAME surface on its own origin.
func s18AppServer(t *testing.T, bridge *ui.API, laneA http.Handler, hub *s18Hub) *httptest.Server {
	t.Helper()
	callBridge := s18CallBridge(bridge)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/wails/ipc.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(s18BlobIPC))
			return
		case r.URL.Path == "/wails/runtime.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(s18BlobRuntime))
			return
		case strings.HasPrefix(r.URL.Path, "/__probe/go/") && r.Method == http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "read: "+err.Error(), http.StatusBadRequest)
				return
			}
			callBridge(w, strings.TrimPrefix(r.URL.Path, "/__probe/go/"), body)
			return
		case r.URL.Path == "/__probe/events":
			sinceQ := r.URL.Query().Get("since")
			since, _ := strconv.ParseInt(sinceQ, 10, 64)
			// since<0 is a fresh page's LIVE HANDSHAKE, not a replay request
			// (see the inline note in the first stack — never a history
			// replay that would re-fire old auth-required events).
			if since < 0 {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"next": hub.cursor(), "events": []s18Event{}})
				return
			}
			next, events := hub.since(since)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"next": next, "events": events})
			return
		}
		laneA.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// ---------------------------------------------------------------- the battery

func TestS18AirplaneE2E(t *testing.T) {
	if os.Getenv("HIBANA_S18_PROBE") != "1" {
		t.Skip("the S18 airplane-mode E2E: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_S18_PROBE=1)")
	}
	// THE SERVER PIN: SYNC_REF (the desktop-sync contract generation), NOT
	// the island pin the probe lane's s10 half boots. The island pin's server
	// PREDATES the entire S04-S06 sync contract — no GET /api/sync/changes
	// (the v1 fallback answers), no idempotent client-id creates — so an
	// offline create's outbox op drains to a server that mints its OWN uuid
	// and the follow-up patch on the client id 404s (the exact drop the
	// first CI runs hit; the local runs were green only because the sibling
	// checkout IS the SYNC_REF generation). The island BYTES still ride the
	// committed frontend/dist (the pin's pages) — the same pairing
	// production ships (the island pin's pages against the live, newer
	// server).
	src := os.Getenv("HIBANA_S18_SRC")
	if src == "" {
		if s := os.Getenv("HIBANA_S10_SRC"); s != "" {
			src = s
		}
	}
	if src == "" {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		src = filepath.Join(filepath.Dir(root), "hibana-source")
	}
	if _, err := os.Stat(filepath.Join(src, "src", "server.ts")); err != nil {
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_S18_SRC): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-airplane.mjs")
	if _, err := os.Stat(probeScript); err != nil {
		t.Fatalf("probe script missing: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	upPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	workDir := t.TempDir()
	stateFile := filepath.Join(workDir, "localnode-state.json")
	outDir := os.Getenv("HIBANA_S18_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-airplane")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// --- the real upstream -------------------------------------------------
	up := &s10Upstream{t: t, src: src, repoRoot: repoRoot, dir: filepath.Join(workDir, "localnode"), stateFile: stateFile, port: upPort}
	if err := up.boot(true); err != nil {
		t.Fatalf("localnode boot: %v", err)
	}
	t.Cleanup(up.kill)
	if err := up.waitForStateFile(180 * time.Second); err != nil {
		t.Fatalf("localnode first boot: %v", err)
	}
	stateRaw, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	var lnState s10LocalnodeState
	if err := json.Unmarshal(stateRaw, &lnState); err != nil {
		t.Fatal(err)
	}

	// --- the fault proxy in front of the real server -----------------------
	fault := newS18Fault(lnState.Base)
	fProxy := httptest.NewServer(fault.handler())
	t.Cleanup(fProxy.Close)

	// --- THE PRODUCTION STACK (main.go's wiring, piece for piece) ----------
	ctx0 := context.Background()
	client, err := api.New(fProxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	mirror, err := store.Open(filepath.Join(workDir, "mirror.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mirror.Close() })

	engine := hibanasync.New(client, mirror)
	syncCtx, syncCancel := context.WithCancel(ctx0)
	t.Cleanup(syncCancel)

	bridge := ui.New(client, "s18-e2e", "s18-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false)
	hub := &s18Hub{}
	s18WireLog = func(f string, args ...any) {
		t.Logf("[s18wire] "+f+" at %s", append(args, time.Now().Format("15:04:05.000"))...)
	}
	defer func() { s18WireLog = func(string, ...any) {} }()

	reg := localapi.New(mirror)
	// M4: the loop's log capture — the probe's throttle arms read the loop's
	// own decisions (which wake fired, which was refused) through the
	// control route below; the same lines still tee to t.Logf.
	loopLogMu := sync.Mutex{}
	loopLogLines := []string{}
	loopLogf := func(f string, args ...any) {
		line := fmt.Sprintf(f, args...)
		loopLogMu.Lock()
		loopLogLines = append(loopLogLines, line)
		loopLogMu.Unlock()
		t.Logf("[s18loop] %s", line)
	}
	// M4: the REAL loop wiring, piece for piece with main.go — every Lane B
	// write repaints the badge overlay AND wakes the loop's 2s after-write
	// debounce (the write trigger never crosses the bridge).
	loop := hibanasync.NewLoop(hibanasync.LoopConfig{
		Engine:  engine,
		Cadence: 20 * time.Second, // the E2E cadence — the one recorded harness value
		// M4/D-02: the LIVE re-arm seat (the production shape — the same meta
		// row the SetSyncCadence binding persists; the probe's M4 arms flip
		// the cadence to 60 minutes through the real binding so the tick can
		// never confound a wake arm).
		CadenceRead: func() (time.Duration, bool) {
			v, ok, err := mirror.GetMeta(ctx0, hibanasync.CadenceMetaKey)
			if err != nil || !ok {
				return 0, false
			}
			return time.Duration(hibanasync.CadenceFromMeta(v, true)) * time.Minute, true
		},
		OnAuthLost:     func(reason string) { hub.emit("hibana:auth-required", reason) },
		OnOutboxChange: func() { hub.emit("hibana:outbox", nil) },
		// M5: the clean-round hook — the deferred language PATCH ships after a
		// clean pull phase, before the chrome refresh (the same round's me
		// capture carries the new value).
		OnServerReachable: func() { bridge.FlushPendingLanguage() },
		Logf:              loopLogf,
	})
	go loop.Run(syncCtx)
	reg.SetOnWrite(func() {
		hub.emit("hibana:outbox", nil)
		loop.Wake(hibanasync.WakeWrite)
	})
	// M4/G10+G11: desktop-wake.js's online/focus events reach the loop
	// through the REAL SyncWake binding (the blob's method list + the
	// /__probe/go route below).
	bridge.SetSyncWake(func(kind string) { loop.Wake(hibanasync.WakeKind(kind)) })
	// M4/D-02: the cadence row's three seats over the SAME mirror meta row
	// main.go persists (the probe's M4 arms flip the cadence live through
	// the real binding).
	bridge.SetCadenceAccess(
		func() int {
			v, ok, err := mirror.GetMeta(ctx0, hibanasync.CadenceMetaKey)
			if err != nil || !ok {
				return hibanasync.DefaultCadenceMinutes
			}
			return hibanasync.CadenceFromMeta(v, true)
		},
		func(minutes int) error {
			return mirror.SetMeta(ctx0, hibanasync.CadenceMetaKey, strconv.Itoa(minutes))
		},
		func() { loop.Wake(hibanasync.WakeCadence) },
	)
	bridge.SetSyncEngine(engine)
	bridge.SetLocalAPI(reg)
	// M5 (G4/D-04): the language override's seats — main.go piece for piece
	// (the pending meta row + the clear; the loop's clean-round flush hook
	// rides the LoopConfig below).
	bridge.SetLangPersist(
		func(lang string) error { return mirror.SetMeta(ctx0, ui.LangPendingMetaKey, lang) },
		func() error { return mirror.DeleteMeta(ctx0, ui.LangPendingMetaKey) },
	)
	bridge.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
		out, err := engine.SyncRound(ctx, emit)
		t.Logf("[s18round] manual round at %s: code=%s uploaded=%d pulled=%d projects=%d boards=%d msg=%q", time.Now().Format("15:04:05.000"), out.Code, out.Uploaded, out.Pulled, out.Projects, out.Boards, out.Message)
		if out.Code == hibanasync.OutcomeSession {
			bridge.NotifyAuthLost("sync-session")
		}
		return out, err
	})
	bridge.SetSyncEmit(func(step, state, detail string) {
		hub.emit("hibana:sync-progress", map[string]string{"step": step, "state": state, "detail": detail})
	})
	bridge.SetLanguageEmit(func(name string, payload map[string]any) { hub.emit(name, payload) })
	bridge.SetOnLogin(func(u *api.MeUser) {
		if u != nil && u.ID != "" {
			if err := mirror.SetMirrorUserID(ctx0, u.ID); err != nil {
				t.Logf("mirror identity stamp: %v", err)
			}
		}
		go func() {
			if _, errs := engine.PullAll(syncCtx); len(errs) > 0 {
				t.Logf("post-login pull: %v", errs)
			}
		}()
	})
	bridge.SetOnAuthLost(func(reason string) { hub.emit("hibana:auth-required", reason) })
	engine.SetRelogin(func(ctx context.Context) error {
		bridge.NotifyAuthLost("outbox-401")
		return bridge.AwaitRelogin(ctx)
	})

	// (M4: the loop runs inside the wiring block above — its Wake seats are
	// wired there; the boot round is loop.Run's own first act.)

	// --- the router + the asset chain (the one-origin E2E shape) -----------
	rt, err := router.New(router.Options{
		Client: client,
		Local:  reg,
		Prefs:  func() (string, string) { return bridge.ThemePref(), bridge.LanguagePref() },
		Login: func(ctx context.Context, login, password string) (bool, string) {
			res, lerr := bridge.Login(login, password)
			if lerr != nil {
				return false, lerr.Error()
			}
			return res.OK, res.Message
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	islandRoot := filepath.Join(repoRoot, "frontend", "dist")
	islandFS := os.DirFS(islandRoot)
	files := http.FileServer(http.FS(islandFS))
	asset := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// "/" (the doc lane's rewrite target) serves the island's own
		// index.html through the FileServer's directory-index rule; every
		// other FS hit serves the island bytes; a miss falls to the router
		// (the production asset-server Handler shape).
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			files.ServeHTTP(w, r)
			return
		}
		if _, err := islandFS.Open(p); err == nil {
			files.ServeHTTP(w, r)
			return
		}
		rt.ServeHTTP(w, r)
	})
	laneA := router.LaneA(bridge, asset)

	// --- the app server (the asset-server shape: blobs above LaneA) --------
	srv := s18AppServer(t, bridge, laneA, hub)

	// --- the control route (test-only) -------------------------------------
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		readBody := func() map[string]any {
			var m map[string]any
			_ = json.NewDecoder(r.Body).Decode(&m)
			return m
		}
		switch r.URL.Path {
		case "/kill":
			up.kill()
			w.Write([]byte("killed"))
		case "/revive":
			if up.isRunning() {
				http.Error(w, "already running", http.StatusConflict)
				return
			}
			if err := up.boot(false); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			go func() { _ = up.waitHealthy(120 * time.Second) }()
			w.Write([]byte("reviving"))
		case "/release":
			fault.release()
			w.Write([]byte("released"))
		case "/offline":
			m := readBody()
			n := 1
			if v, ok := m["n"].(float64); ok {
				n = int(v)
			}
			fault.scriptOffline(str(m["method"]), str(m["path"]), n)
			w.Write([]byte("offline armed"))
		case "/inject":
			m := readBody()
			n := 1
			if v, ok := m["n"].(float64); ok {
				n = int(v)
			}
			fault.scriptInject(str(m["method"]), str(m["path"]), int(m["status"].(float64)), n)
			w.Write([]byte("inject armed"))
		case "/looplog":
			// M4: the loop's captured decision lines (the probe's throttle
			// arms read the REAL wiring's verdicts — which wake fired, which
			// was refused).
			loopLogMu.Lock()
			out, _ := json.Marshal(map[string]any{"lines": append([]string{}, loopLogLines...)})
			loopLogMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(out)
		case "/looplog-reset":
			loopLogMu.Lock()
			loopLogLines = nil
			loopLogMu.Unlock()
			w.Write([]byte("reset"))
		case "/lang-state":
			// M5: the language override's observable — the pending meta row
			// + the effective preference (the stamp's own input).
			v, ok, _ := mirror.GetMeta(r.Context(), ui.LangPendingMetaKey)
			out, _ := json.Marshal(map[string]any{
				"pending": ok && v != "",
				"lang":    v,
				"pref":    bridge.LanguagePref(),
			})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(out)
		case "/kill-sessions":
			db, err := sql.Open("sqlite", lnState.DbPath+"?_pragma=busy_timeout(5000)")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if _, err := db.Exec("DELETE FROM sessions"); err != nil {
				_ = db.Close()
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			_ = db.Close()
			time.Sleep(300 * time.Millisecond)
			w.Write([]byte("sessions killed"))
		case "/reboot":
			// THE D-01 OFFLINE-BOOT ARM (offline-1to1 Phase 0, G1):
			// a FRESH process's boot with the upstream dead — the
			// exact main.go sequence on the SAME warm mirror: a
			// fresh client against the (dead) fault proxy, the
			// persisted session restored, auth.Restore's transport
			// failure → PRESUMED-LIVE, the identity seeded from the
			// mirror's chrome.me capture, the fresh bridge + engine
			// + sync loop + router. The probe then opens the new
			// origin and pins BOTH directions: the login card never
			// blocks the warm mirror offline; a revoked token
			// (revive + kill-sessions + a round) reopens the card.
			syncCancel() // the old process is gone — its loop stops
			tok := client.SessionToken()
			if tok == "" {
				http.Error(w, "no stored session to reboot from", http.StatusPreconditionRequired)
				return
			}
			fs2 := &auth.FileStore{Path: filepath.Join(workDir, "reboot-session.bin")}
			if err := fs2.SaveSession(tok); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			client2, err := api.New(fProxy.URL)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			me, live, rerr := auth.Restore(r.Context(), client2, fs2)
			if rerr != nil {
				t.Logf("[reboot] session restore: %v", rerr)
			}
			if !live {
				http.Error(w, fmt.Sprintf("the offline reboot came back NOT presumed-live: me=%v live=%v", me, live), http.StatusInternalServerError)
				return
			}
			if e, ok, cerr := mirror.GetChrome(r.Context(), "me"); cerr == nil && ok {
				me = auth.MeFromChromeBody([]byte(e.Body))
			}
			t.Logf("[reboot] presumed-live boot (me=%+v) — opening into the mirror", me)

			engine2 := hibanasync.New(client2, mirror)
			bridge2 := ui.New(client2, "s18-e2e", "s18-test-ref")
			bridge2.SetSessionStore(fs2)
			bridge2.SetAuthed(me, live)
			// M5: the fresh process's boot reads the pending row exactly like
			// main.go (an offline flip that never shipped survives the reboot —
			// the stamp answers it before any network proves anything), then the
			// seats ride over the same mirror row.
			if v, ok, err := mirror.GetMeta(r.Context(), ui.LangPendingMetaKey); err == nil && ok && v != "" {
				bridge2.SetLangSeed(ui.NormalizeLanguage(v))
				t.Logf("[reboot] a language change is still waiting to sync (%s)", ui.NormalizeLanguage(v))
			}
			bridge2.SetLangPersist(
				func(lang string) error { return mirror.SetMeta(ctx0, ui.LangPendingMetaKey, lang) },
				func() error { return mirror.DeleteMeta(ctx0, ui.LangPendingMetaKey) },
			)
			bridge2.SetSyncEngine(engine2)
			bridge2.SetLocalAPI(reg)
			bridge2.SetSyncRun(func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error) {
				out, err := engine2.SyncRound(ctx, emit)
				t.Logf("[reboot-round] code=%s uploaded=%d pulled=%d msg=%q", out.Code, out.Uploaded, out.Pulled, out.Message)
				if out.Code == hibanasync.OutcomeSession {
					bridge2.NotifyAuthLost("sync-session")
				}
				return out, err
			})
			bridge2.SetSyncEmit(func(step, state, detail string) {
				hub.emit("hibana:sync-progress", map[string]string{"step": step, "state": state, "detail": detail})
			})
			bridge2.SetOnAuthLost(func(reason string) { hub.emit("hibana:auth-required", reason) })
			engine2.SetRelogin(func(ctx context.Context) error {
				bridge2.NotifyAuthLost("outbox-401")
				return bridge2.AwaitRelogin(ctx)
			})
			// M4: the fresh process's own loop (the presumed-live boot's
			// cadence + the wake seats). The shared registry's write hook is
			// RE-WIRED to the fresh loop — a real process's SetOnWrite wakes
			// ITS OWN loop; the dead first loop's wake seat is canceled with
			// its syncCtx above.
			loop2 := hibanasync.NewLoop(hibanasync.LoopConfig{
				Engine:  engine2,
				Cadence: 20 * time.Second, // the E2E cadence
				CadenceRead: func() (time.Duration, bool) {
					v, ok, err := mirror.GetMeta(ctx0, hibanasync.CadenceMetaKey)
					if err != nil || !ok {
						return 0, false
					}
					return time.Duration(hibanasync.CadenceFromMeta(v, true)) * time.Minute, true
				},
				OnAuthLost:     func(reason string) { hub.emit("hibana:auth-required", reason) },
				OnOutboxChange: func() { hub.emit("hibana:outbox", nil) },
				// M5: the fresh process's flush seat — the same main.go wiring.
				OnServerReachable: func() { bridge2.FlushPendingLanguage() },
				Logf:              func(f string, args ...any) { t.Logf("[reboot-loop] "+f, args...) },
			})
			syncCtx2, cancel2 := context.WithCancel(ctx0)
			t.Cleanup(cancel2)
			go loop2.Run(syncCtx2)
			bridge2.SetSyncWake(func(kind string) { loop2.Wake(hibanasync.WakeKind(kind)) })
			reg.SetOnWrite(func() {
				hub.emit("hibana:outbox", nil)
				loop2.Wake(hibanasync.WakeWrite)
			})

			rt2, err := router.New(router.Options{
				Client: client2,
				Local:  reg,
				Prefs:  func() (string, string) { return bridge2.ThemePref(), bridge2.LanguagePref() },
				Login: func(ctx context.Context, login, password string) (bool, string) {
					res, lerr := bridge2.Login(login, password)
					if lerr != nil {
						return false, lerr.Error()
					}
					return res.OK, res.Message
				},
			})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			files2 := http.FileServer(http.FS(islandFS))
			asset2 := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := strings.TrimPrefix(r.URL.Path, "/")
				if p == "" {
					files2.ServeHTTP(w, r)
					return
				}
				if _, err := islandFS.Open(p); err == nil {
					files2.ServeHTTP(w, r)
					return
				}
				rt2.ServeHTTP(w, r)
			})
			laneA2 := router.LaneA(bridge2, asset2)
			srv2 := s18AppServer(t, bridge2, laneA2, hub)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"base": srv2.URL})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ctl.Close)

	// --- the probe invocation ------------------------------------------------
	cmd := exec.Command(s10Node(), probeScript)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"HIBANA_PROBE_BASE="+srv.URL,
		"HIBANA_PROBE_SRC="+src,
		"HIBANA_PROBE_STATE_FILE="+stateFile,
		"HIBANA_PROBE_CONTROL="+ctl.URL,
		"HIBANA_PROBE_OUT="+outDir,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("s18 e2e probe: node %s (base %s, upstream %s, src %s)", probeScript, srv.URL, lnState.Base, src)

	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("probe start: %v", err)
	}
	go func() { done <- cmd.Wait() }()

	deadline := time.NewTimer(14 * time.Minute)
	defer deadline.Stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the S18 airplane-mode E2E FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the S18 airplane-mode E2E timed out after 14 minutes")
	}

	// The upstream must be back up at the end (the probe's last arms need it
	// alive; leaving it dead would poison later suites on a shared lane).
	if !up.isRunning() {
		t.Fatal("the probe ended with the upstream down")
	}
	if err := up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy at the end of the run: %v", err)
	}
	t.Logf("s18 e2e probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}

// s18SyncLoop runs the REAL sync loop (internal/sync.Loop — the M4 refactor
// retired the harness's copied-loop deviation: the production loop's own code
// now runs in every loopback E2E, wake channel + write debounce + focus
// throttle + cadence re-arm + the G13 media-draining backoff tick included).
// THE ONE RECORDED HARNESS VALUE: the pull tick is 20s here, not the 5-minute
// default — the E2E's 401/dead-letter arms ride the loop's own rounds (the
// pull-401 → card → the drain's AwaitRelogin resume; the ladder's retry
// attempts), which a 5-minute cadence would make undrivable inside a probe
// budget. The cadence is a LoopConfig value now, so a harness can flip it
// live through the real SetSyncCadence binding.
func s18SyncLoop(ctx context.Context, engine *hibanasync.Engine, hub *s18Hub, logf func(string, ...any)) {
	loop := hibanasync.NewLoop(hibanasync.LoopConfig{
		Engine:         engine,
		Cadence:        20 * time.Second, // the E2E cadence — the one recorded harness value
		OnAuthLost:     func(reason string) { hub.emit("hibana:auth-required", reason) },
		OnOutboxChange: func() { hub.emit("hibana:outbox", nil) },
		Logf:           logf,
	})
	loop.Run(ctx)
}

// str coerces an any from the control route's JSON into a string.
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
