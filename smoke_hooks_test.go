package main

// smoke_hooks_test.go — the S28 smoke wrapper's grammar on the Linux
// ladder (the Win32 halves — keybd_event + the window probes — are
// Windows-only; the real-window arm itself rides the windows build lane).
// What IS testable here: the routes' verdicts (the not-armed honesty, the
// unknown action's refusal, the method guards, the passthrough), the
// window-state route's shape (the honest stubs answer false — never a
// claim), and the capture-driver injection (the env-gated append before
// </body>, the untouched non-capture paths, the off-state passthrough).
import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/hotkeys"
)

func TestSmokeRoutesGrammar(t *testing.T) {
	var hitNext bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitNext = true
		w.WriteHeader(http.StatusOK)
	})
	h := smokeRoutes(next, func() *hotkeys.Manager { return nil }, nil)

	// The fire without a manager (the loopback gate never passed): the
	// honest not-armed verdict, never a claim.
	req := httptest.NewRequest(http.MethodPost, "/__smoke/fire-hotkey", strings.NewReader(`{"action":"quick_capture"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unarmed fire = %d, want 503", rec.Code)
	}

	// The method guards.
	req = httptest.NewRequest(http.MethodGet, "/__smoke/fire-hotkey", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET fire-hotkey = %d, want 405", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/__smoke/window-state", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST window-state = %d, want 405", rec.Code)
	}

	// The window-state route answers the honest stub shape off Windows.
	req = httptest.NewRequest(http.MethodGet, "/__smoke/window-state", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("window-state = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"mainVisible":false`) || !strings.Contains(body, `"captureVisible":false`) {
		t.Fatalf("window-state off Windows must answer the honest stubs: %s", body)
	}
	// The S29 warm-gate fact: a nil seam answers false (never a claim), a
	// wired seam answers its own truth.
	if !strings.Contains(body, `"mirrorWarm":false`) {
		t.Fatalf("window-state must carry the mirrorWarm fact (nil seam = false): %s", body)
	}
	hw := smokeRoutes(next, func() *hotkeys.Manager { return nil }, func() bool { return true })
	rec = httptest.NewRecorder()
	hw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__smoke/window-state", nil))
	if !strings.Contains(rec.Body.String(), `"mirrorWarm":true`) {
		t.Fatalf("a wired warm seam must answer its own truth: %s", rec.Body.String())
	}

	// Everything else passes through to the router untouched.
	req = httptest.NewRequest(http.MethodGet, "/kanban", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !hitNext || rec.Code != http.StatusOK {
		t.Fatalf("the passthrough broke (next=%v code=%d)", hitNext, rec.Code)
	}

	// A wired manager + an unknown action refuses; a real action off
	// Windows answers the honest 501 (fireCombo's stub).
	be := &fakeHotkeysBackendForSmoke{}
	mgr := hotkeys.New(be, func(hotkeys.Action) {}, func(*hotkeys.RegistrationError) {})
	if err := mgr.Start(hotkeys.DefaultSet()); err != nil {
		t.Fatal(err)
	}
	h2 := smokeRoutes(next, func() *hotkeys.Manager { return mgr }, nil)
	req = httptest.NewRequest(http.MethodPost, "/__smoke/fire-hotkey", strings.NewReader(`{"action":"nope"}`))
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown action = %d, want 400", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/__smoke/fire-hotkey", strings.NewReader(`{"action":"sticky_note"}`))
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("off-Windows fire = %d, want the honest 501", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Windows-only") {
		t.Fatalf("the 501 must carry the reason: %s", rec.Body.String())
	}
}

// fakeHotkeysBackendForSmoke — the in-memory backend (the ui tests' own
// recipe; register only, never conflicts in this arm).
type fakeHotkeysBackendForSmoke struct{}

func (b *fakeHotkeysBackendForSmoke) Register(id int, mods uint32, vk uint32) error { return nil }
func (b *fakeHotkeysBackendForSmoke) Unregister(id int)                             {}

func TestSmokeCaptureInject(t *testing.T) {
	page := []byte("<html><body>capture</body></html>")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(page)
	})

	// OFF (the env unset): the plain passthrough, byte-identical.
	h := smokeCaptureInject(next)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__capture", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != string(page) {
		t.Fatalf("the off-state passthrough changed the page: %d %q", rec.Code, rec.Body.String())
	}

	// ON: the capture page gains the driver tag before </body>, the status
	// and headers replay verbatim; other paths stay untouched.
	t.Setenv("HIBANA_SMOKE_CAPTURE_DRIVER", "http://127.0.0.1:9/_smoke/capture-driver.js")
	h = smokeCaptureInject(next)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__capture", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("injected capture = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("the header must replay verbatim: %q", ct)
	}
	got := rec.Body.String()
	want := `<script src="http://127.0.0.1:9/_smoke/capture-driver.js"></script></body>`
	if !strings.Contains(got, want) {
		t.Fatalf("the driver tag must land before </body>: %q", got)
	}
	if !strings.HasPrefix(got, "<html><body>capture") {
		t.Fatalf("the page bytes must survive: %q", got)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
	if rec.Body.String() != string(page) {
		t.Fatalf("non-capture paths must stay untouched: %q", rec.Body.String())
	}

	// A NON-loopback driver URL is refused (only the 127.0.0.1 host is
	// trusted — the injection can never pull an outside script).
	t.Setenv("HIBANA_SMOKE_CAPTURE_DRIVER", "http://10.0.0.5/evil.js")
	h = smokeCaptureInject(next)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__capture", nil))
	if rec.Body.String() != string(page) {
		t.Fatalf("a non-loopback driver URL must not inject: %q", rec.Body.String())
	}
}
