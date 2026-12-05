package router

// extopen_test.go — the S09 external-links route battery (§6.4: "any host
// other than the base URL opens in the system browser, never inside the
// app"): the wired OpenURL takes validated cross-host URLs; the route's
// own security rules (same-host, wails.localhost, non-http schemes, the
// method, the missing wiring) all refuse.

import (
        "context"
        "net/http"
        "net/http/httptest"
        "testing"
)

// extRecorder captures the URLs the route would hand main.go.
type extRecorder struct {
        calls int
        urls  []string
}

func (e *extRecorder) fn() OpenURLFunc {
        return func(_ context.Context, rawURL string) error {
                e.calls++
                e.urls = append(e.urls, rawURL)
                return nil
        }
}

// 1. THE HAPPY PATH: a cross-host URL reaches the wired OpenURL, the fetch
// answers JSON.
func TestExtOpenHappyPath(t *testing.T) {
        rec := &extRecorder{}
        rt := newTestRouter(t, plainUpstream(t), Options{OpenURL: rec.fn()})

        req := httptest.NewRequest(http.MethodPost, "/__extopen?url=https%3A%2F%2Fgithub.com%2Fassadigit%2Fhibana-source", nil)
        recorder := httptest.NewRecorder()
        rt.ServeHTTP(recorder, req)
        if recorder.Code != http.StatusOK {
                t.Fatalf("status = %d, want 200", recorder.Code)
        }
        if rec.calls != 1 || rec.urls[0] != "https://github.com/assadigit/hibana-source" {
                t.Fatalf("OpenURL calls = %d urls = %v, want the github URL once", rec.calls, rec.urls)
        }
        if b := recorder.Body.String(); b != `{"ok":true}` {
                t.Fatalf("body = %q, want the ok JSON", b)
        }
}

// 2. THE ROUTE'S SECURITY RULES — every one of these must NOT reach the
// system browser.
func TestExtOpenRefusals(t *testing.T) {
        refusals := []string{
                // javascript:/file:/data: must never reach the system browser.
                "/__extopen?url=" + "javascript:alert(1)",
                "/__extopen?url=file:///C:/Windows/System32",
                "/__extopen?url=data:text/html,hi",
                // relative URLs are not browser opens either.
                "/__extopen?url=/dashboard.html",
        }
        for _, target := range refusals {
                rec := &extRecorder{}
                rt := newTestRouter(t, plainUpstream(t), Options{OpenURL: rec.fn()})
                req := httptest.NewRequest(http.MethodPost, target, nil)
                recorder := httptest.NewRecorder()
                rt.ServeHTTP(recorder, req)
                if recorder.Code != http.StatusBadRequest {
                        t.Errorf("target %q: status = %d, want 400 (refused)", target, recorder.Code)
                }
                if rec.calls != 0 {
                        t.Errorf("target %q: OpenURL was called %d times — refused URLs must never open", target, rec.calls)
                }
        }
}

// 3. SAME-HOST URLs never open the system browser: the app serves the base
// host itself (the gateway) and the island origin (wails.localhost).
func TestExtOpenSameHostRefused(t *testing.T) {
        up := plainUpstream(t) // its own host IS the base host
        base := up.URL         // e.g. http://127.0.0.1:PORT
        for _, target := range []string{
                "/__extopen?url=" + base + "/dashboard.html",
                "/__extopen?url=" + base,
                "/__extopen?url=http://wails.localhost/kanban",
                "/__extopen?url=http://WAils.LOCALHOST/anything", // case-insensitive host
        } {
                rec := &extRecorder{}
                rt := newTestRouter(t, up, Options{OpenURL: rec.fn()})
                req := httptest.NewRequest(http.MethodPost, target, nil)
                recorder := httptest.NewRecorder()
                rt.ServeHTTP(recorder, req)
                if recorder.Code != http.StatusBadRequest {
                        t.Errorf("target %q: status = %d, want 400 (same-host must ride the app)", target, recorder.Code)
                }
                if rec.calls != 0 {
                        t.Errorf("target %q: same-host URL reached the system browser — forbidden", target)
                }
        }
}

// 4. The method contract: GET (a link-shaped probe) is not a browser open;
// an unwired route answers 503.
func TestExtOpenMethodAndWiring(t *testing.T) {
        rec := &extRecorder{}
        rt := newTestRouter(t, plainUpstream(t), Options{OpenURL: rec.fn()})
        get := httptest.NewRequest(http.MethodGet, "/__extopen?url=https://example.com/x", nil)
        recorder := httptest.NewRecorder()
        rt.ServeHTTP(recorder, get)
        if recorder.Code != http.StatusMethodNotAllowed {
                t.Fatalf("GET status = %d, want 405", recorder.Code)
        }

        unwired := newTestRouter(t, plainUpstream(t), Options{})
        post := httptest.NewRequest(http.MethodPost, "/__extopen?url=https://example.com/x", nil)
        recorder2 := httptest.NewRecorder()
        unwired.ServeHTTP(recorder2, post)
        if recorder2.Code != http.StatusServiceUnavailable {
                t.Fatalf("unwired status = %d, want 503", recorder2.Code)
        }
}
