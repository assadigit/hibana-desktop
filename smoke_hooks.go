package main

// smoke_hooks.go — THE S28 WINDOWS REAL-WINDOW ARM'S CI-ONLY HOOKS (spec
// §15A row S28: "the offline capture end-to-end" — the runtime surface S27
// recorded as not verified). The HIBANA_SMOKE family's own law: every hook
// is env-gated and NEVER set in a normal boot (HIBANA_SMOKE_NAV's contract,
// main.go); the windows build lane sets them for the capture smoke.
//
//   HIBANA_SMOKE_HOTKEYS=1
//     mounts TWO app-owned test routes on the loopback (before the router):
//       POST /__smoke/fire-hotkey {"action":"quick_capture"} → the Go side
//         synthesizes the REAL keybd_event sequence for that action's
//         CURRENT registration (the Manager's live combo → the VK codes →
//         down/up in scan order — the synthetic-key test's own recipe), so
//         the OS itself routes the press through RegisterHotKey → WM_HOTKEY
//         → the Manager → the capture shell. This is the ONE way the lane
//         can press a real hotkey inside the real app.
//       GET /__smoke/window-state → {"mainVisible":…,"captureVisible":…,
//         "mirrorWarm":…} — the tray-hidden truth (FindWindow by the app's
//         own title + IsWindowVisible) + the capture window's own fact
//         (capture.IsOpen) + the mirror's OWN warm gate (store.MirrorWarm
//         through the seam main.go passes — the S29 warm-gate law: the
//         smoke's driver never fires until the app itself says Lane B owns
//         the writes, so the offline arms are deterministic by construction
//         instead of by the login's timing luck): the never-restore law's
//         assertion surface (the capture window must never force the hidden
//         main window back up).
//
//   HIBANA_SMOKE_CAPTURE_DRIVER=<url>
//     appends ONE <script src> to the router's /__capture page (before
//     </body>) — the same injection grammar the update-path driver rides
//     (HIBANA_SMOKE_UPDATE_DRIVER), for the CAPTURE window's own WebView:
//     its driver types + saves + beacons from inside the real native window.
//
// The Win32 halves (keybd_event + the window probes) live in the
// build-tagged pair (smoke_hooks_windows.go / smoke_hooks_other.go); this
// file owns the portable routing + the injection so the Linux ladder can
// test the wrapper's grammar itself (smoke_hooks_test.go).
import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"

	"hibana/desktop/internal/capture"
	"hibana/desktop/internal/hotkeys"
)

// smokeEnabled reports whether the smoke routes are mounted (CI-only).
func smokeEnabled() bool { return os.Getenv("HIBANA_SMOKE_HOTKEYS") == "1" }

// smokeRoutes wraps the router with the two test routes. The manager is
// read through the getter at REQUEST time (main.go wires the hotkeys after
// the loopback mounts; a nil manager answers the honest not-armed verdict).
// mirrorWarm reads the mirror's own warm gate the same way (nil answers
// false — never a claim).
func smokeRoutes(next http.Handler, hotMgr func() *hotkeys.Manager, mirrorWarm func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/__smoke/fire-hotkey":
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			var body struct {
				Action string `json:"action"`
			}
			raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<10))
			if err := json.Unmarshal(raw, &body); err != nil {
				http.Error(w, "bad body", http.StatusBadRequest)
				return
			}
			mgr := hotMgr()
			if mgr == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{
					"ok": false, "error": "the hotkeys are not armed (the loopback gate) — the smoke cannot fire"})
				return
			}
			combo, ok := liveComboFor(mgr, body.Action)
			if !ok {
				http.Error(w, "unknown action", http.StatusBadRequest)
				return
			}
			if !fireCombo(combo.Mod, combo.Key) {
				writeJSON(w, http.StatusNotImplemented, map[string]any{
					"ok": false, "error": "keybd_event is unavailable on this build — the real-window arm is Windows-only"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "combo": combo.String()})
		case r.URL.Path == "/__smoke/window-state":
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			warm := mirrorWarm != nil && mirrorWarm()
			writeJSON(w, http.StatusOK, map[string]any{
				"mainVisible":    mainWindowVisible(),
				"captureVisible": capture.IsOpen(),
				"mirrorWarm":     warm,
			})
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// liveComboFor answers the action's CURRENT registered combo (the fire must
// synthesize the live registration — what the OS will route).
func liveComboFor(mgr *hotkeys.Manager, action string) (hotkeys.Combo, bool) {
	act, ok := func() (hotkeys.Action, bool) {
		switch action {
		case hotkeys.ActionQuickCapture.String():
			return hotkeys.ActionQuickCapture, true
		case hotkeys.ActionStickyNote.String():
			return hotkeys.ActionStickyNote, true
		}
		return 0, false
	}()
	if !ok {
		return hotkeys.Combo{}, false
	}
	for _, reg := range mgr.Registrations() {
		if reg.Action == act {
			return reg.Combo, true
		}
	}
	return hotkeys.Combo{}, false
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// smokeCaptureInject appends the smoke driver to the capture page when
// HIBANA_SMOKE_CAPTURE_DRIVER names its URL (CI-only; the page const
// itself never changes). The response is buffered (the page is a few KB),
// then re-served with the ORIGINAL status + headers and the injected body —
// the injection grammar HIBANA_SMOKE_UPDATE_DRIVER rides, adapted to the
// serve-time page.
func smokeCaptureInject(next http.Handler) http.Handler {
	driver := os.Getenv("HIBANA_SMOKE_CAPTURE_DRIVER")
	if driver == "" || !strings.HasPrefix(driver, "http://127.0.0.1:") {
		return next // never set in a normal boot; only the loopback host is trusted
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != capture.PagePath || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			next.ServeHTTP(w, r)
			return
		}
		buf := &injectWriter{ResponseWriter: w, body: &bytes.Buffer{}}
		next.ServeHTTP(buf, r)
		buf.finish(driver)
	})
}

// injectWriter defers the real write until finish (the headers + status
// are replayed verbatim; the body gains the driver tag before </body>).
type injectWriter struct {
	http.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (w *injectWriter) WriteHeader(status int) { w.status = status }

func (w *injectWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func (w *injectWriter) finish(driver string) {
	body := w.body.Bytes()
	if i := bytes.LastIndex(body, []byte("</body>")); i >= 0 {
		tag := []byte(`<script src="` + driver + `"></script>`)
		out := make([]byte, 0, len(body)+len(tag))
		out = append(out, body[:i]...)
		out = append(out, tag...)
		out = append(out, body[i:]...)
		body = out
	}
	if w.status != 0 {
		w.ResponseWriter.WriteHeader(w.status)
	}
	if len(body) > 0 {
		_, _ = w.ResponseWriter.Write(body)
	}
}
