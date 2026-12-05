package gateway

// pages_test.go — the S08 gateway core battery (spec §15A S08 + decision
// 31), all headless against the fake upstream:
//
//   - the REDIRECT REWRITE: same-host absolute Locations become paths
//     (the hop stays inside the app — at the loopback origin the WebView
//     re-enters through the real server; §6.4), cross-host passes;
//   - the 304/CACHE TRANSLATION: the WebView's conditionals never cross,
//     the validators never return, and every response without an explicit
//     upstream Cache-Control gains one (no-store on /api/*, no-cache on
//     pages) — the WebView2 cache is never left to its own heuristics;
//   - SERVE-TIME STAMPING: HTML responses gain the <html lang dir> pair,
//     the boot seeds (theme + lang localStorage), the offline banner and
//     the settings-hiding stylesheet (RECON §4's selectors); non-HTML
//     still streams (the G1 streaming proof carries over).

import (
        "net/http"
        "net/http/httptest"
        "strings"
        "testing"
)

// 1. THE REDIRECT REWRITE (§6.4): absolute same-host Locations → paths.
func TestLocationRewriteSameHostAbsolute(t *testing.T) {
        var up *httptest.Server
        up, _ = newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Location", up.URL+"/reports.html")
                w.WriteHeader(http.StatusMovedPermanently)
        })
        p, _ := newTestProxy(t, up)
        rec := do(t, p, http.MethodGet, "/timeline", nil, nil, 0)
        if rec.Code != http.StatusMovedPermanently {
                t.Fatalf("status = %d, want 301", rec.Code)
        }
        if got := rec.Header().Get("Location"); got != "/reports.html" {
                t.Fatalf("Location = %q, want /reports.html (rewritten to stay inside the app)", got)
        }
}

// 1b. Protocol-relative same-host Locations rewrite too.
func TestLocationRewriteProtocolRelative(t *testing.T) {
        var up *httptest.Server
        up, _ = newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                host := strings.TrimPrefix(up.URL, "http://")
                w.Header().Set("Location", "//"+host+"/login.html")
                w.WriteHeader(http.StatusFound)
        })
        p, _ := newTestProxy(t, up)
        rec := do(t, p, http.MethodGet, "/expired", nil, nil, 0)
        if got := rec.Header().Get("Location"); got != "/login.html" {
                t.Fatalf("Location = %q, want /login.html", got)
        }
}

// 1c. Cross-host Locations pass through untouched (S09's package owns them).
func TestLocationCrossHostPasses(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Location", "https://elsewhere.example/x")
                w.WriteHeader(http.StatusFound)
        })
        p, _ := newTestProxy(t, up)
        rec := do(t, p, http.MethodGet, "/off", nil, nil, 0)
        if got := rec.Header().Get("Location"); got != "https://elsewhere.example/x" {
                t.Fatalf("Location = %q, want the cross-host value untouched", got)
        }
}

// 2. THE 304/CACHE TRANSLATION (decision 31): the request conditionals
// never cross; the response validators never return; the absent cache
// contract is stamped.
func TestConditionalStrippedAndCacheStamped(t *testing.T) {
        up, snoop := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                if r.Header.Get("If-None-Match") != "" || r.Header.Get("If-Modified-Since") != "" {
                        t.Errorf("the upstream saw a conditional: INM=%q IMS=%q",
                                r.Header.Get("If-None-Match"), r.Header.Get("If-Modified-Since"))
                }
                w.Header().Set("ETag", `"v1"`)
                w.Header().Set("Last-Modified", "Wed, 21 Oct 2015 07:28:00 GMT")
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"etag":true}`))
        })
        p, _ := newTestProxy(t, up)

        hdr := http.Header{}
        hdr.Set("If-None-Match", `"v1"`)
        hdr.Set("If-Modified-Since", "Wed, 21 Oct 2015 07:28:00 GMT")
        rec := do(t, p, http.MethodGet, "/api/data", hdr, nil, 0)

        if rec.Header().Get("ETag") != "" {
                t.Fatal("ETag reached the WebView — the revalidation seed must never cross (RECON §9.3)")
        }
        if rec.Header().Get("Last-Modified") != "" {
                t.Fatal("Last-Modified reached the WebView")
        }
        if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
                t.Fatalf("/api/* Cache-Control = %q, want no-store (stamped)", cc)
        }
        _ = snoop
}

// 2b. Page traffic stamps no-cache; an explicit upstream Cache-Control
// wins (immutable hashed assets keep their max-age).
func TestCacheStampRules(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/dist/app.abc.css" {
                        w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
                }
                w.Header().Set("Content-Type", "text/css")
                _, _ = w.Write([]byte("body{}"))
        })
        p, _ := newTestProxy(t, up)

        rec := do(t, p, http.MethodGet, "/plain.css", nil, nil, 0)
        if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
                t.Fatalf("page Cache-Control = %q, want no-cache", cc)
        }
        rec = do(t, p, http.MethodGet, "/dist/app.abc.css", nil, nil, 0)
        if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
                t.Fatalf("explicit upstream Cache-Control was clobbered: %q", cc)
        }
}

// 3. SERVE-TIME STAMPING (§6.4): the html tag, the boot seeds, the
// offline banner and the settings hiding all ride one HTML response.
func TestHTMLStamping(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head><title>p</title></head><body>page</body></html>"))
        })
        p, _ := newTestProxy(t, up)
        p.SetPrefs(func() (string, string) { return "claude-dark", "fa" })

        rec := do(t, p, http.MethodGet, "/dashboard.html", nil, nil, 0)
        body := rec.Body.String()

        if !strings.Contains(body, `<html lang="fa" dir="rtl">`) {
                t.Fatalf("the <html lang dir> pair was not stamped: %.120s", body)
        }
        if !strings.Contains(body, `localStorage.setItem('hibana-lang',"fa")`) {
                t.Fatal("the language boot seed is missing")
        }
        if !strings.Contains(body, `localStorage.setItem('hibana-theme',"claude-dark")`) {
                t.Fatal("the theme boot seed is missing")
        }
        if !strings.Contains(body, "#hibana-offline-banner") {
                t.Fatal("the offline banner was not injected")
        }
        if !strings.Contains(body, "#owner-tools,#settings-clipper,[data-admin-link]") {
                t.Fatal("the settings-hiding stylesheet was not injected")
        }
        if !strings.Contains(body, "desktop_offline") {
                t.Fatal("the banner's offline detector was not injected")
        }
        if cl := rec.Header().Get("Content-Length"); cl != "" && cl != "0" && rec.Body.Len() != parseLen(t, cl) {
                t.Fatalf("Content-Length %s disagrees with the stamped body %d", cl, rec.Body.Len())
        }
}

// 3b. 'system' seeds no theme (the OS-scheme resolution IS 'system').
func TestHTMLStampingSystemTheme(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<!doctype html><html><head></head><body>page</body></html>"))
        })
        p, _ := newTestProxy(t, up)
        p.SetPrefs(func() (string, string) { return "system", "en" })
        rec := do(t, p, http.MethodGet, "/x.html", nil, nil, 0)
        if strings.Contains(rec.Body.String(), "hibana-theme") {
                t.Fatal("the 'system' pref must not seed hibana-theme (the OS scheme resolves it)")
        }
        if !strings.Contains(rec.Body.String(), `<html lang="en" dir="ltr">`) {
                t.Fatal("the lang/dir pair must still stamp")
        }
}

// 3c. Non-HTML streams unstamped (the G1 streaming proof carries over —
// the stamping pass must never buffer the download).
func TestNonHTMLStreamsUnstamped(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                w.WriteHeader(http.StatusOK)
                chunk := bytesOf(64)
                _, _ = w.Write(chunk)
                if f, ok := w.(http.Flusher); ok {
                        f.Flush()
                }
                _, _ = w.Write(bytesOf(64))
        })
        p, _ := newTestProxy(t, up)
        p.SetPrefs(func() (string, string) { return "light", "en" })
        rec := do(t, p, http.MethodGet, "/api/export/calendar.ics", nil, nil, 0)
        if rec.Body.Len() != 128*1024 {
                t.Fatalf("streamed body len = %d, want %d", rec.Body.Len(), 128*1024)
        }
}

// 3d. prefs == nil → HTML streams unstamped (the S07 behavior preserved
// for every proxy built without the stamping inputs).
func TestHTMLUnstampedWithoutPrefs(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>page</body></html>"))
        })
        p, _ := newTestProxy(t, up)
        rec := do(t, p, http.MethodGet, "/dashboard.html", nil, nil, 0)
        if strings.Contains(rec.Body.String(), "hibana-offline-banner") {
                t.Fatal("unstamped HTML must pass through byte-exact (S07 behavior)")
        }
}

// 4. A Set-Cookie on the handoff-shaped redirect is still captured (the
// jar round-trip proof of S07 covers the mechanism; this pins that the
// S08 response path did not regress it).
func TestSetCookieStillCapturedUnderS08(t *testing.T) {
        up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                if r.URL.Path == "/login" {
                        w.Header().Add("Set-Cookie", "__Host-hibana_session=s08; Path=/; Secure; HttpOnly")
                        w.Header().Set("Location", "/reports.html")
                        w.WriteHeader(http.StatusFound)
                        return
                }
                cookie := r.Header.Get("Cookie")
                w.Header().Set("Content-Type", "application/json")
                _, _ = w.Write([]byte(`{"cookie":"` + cookie + `"}`))
        })
        p, jar := newTestProxy(t, up)

        rec := do(t, p, http.MethodGet, "/login", nil, nil, 0)
        if rec.Header().Get("Set-Cookie") != "" {
                t.Fatal("Set-Cookie reached the WebView — the session must stay Go-side")
        }
        rec = do(t, p, http.MethodGet, "/api/auth/me", nil, nil, 0)
        if !strings.Contains(rec.Body.String(), "s08") {
                t.Fatalf("the jar did not replay the session cookie: %s", rec.Body.String())
        }
        _ = jar
}

// --- helpers -------------------------------------------------------------

func bytesOf(kb int) []byte {
        b := make([]byte, kb*1024)
        for i := range b {
                b[i] = 'X'
        }
        return b
}

func parseLen(t *testing.T, s string) int {
        t.Helper()
        n := 0
        for _, c := range s {
                if c < '0' || c > '9' {
                        t.Fatalf("bad Content-Length %q", s)
                }
                n = n*10 + int(c-'0')
        }
        return n
}

// 4a. THE S09 INJECTIONS: every gateway page carries the external-links
// interceptor + the drop guard (the s09Script); /settings.html alone gains
// the Desktop settings card (§15A S09's row).
func TestS09ScriptInjectedEverywhere(t *testing.T) {
	up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>page</body></html>"))
	})
	p, _ := newTestProxy(t, up)
	p.SetPrefs(func() (string, string) { return "light", "en" })
	for _, path := range []string{"/dashboard.html", "/projects.html", "/reports.html"} {
		rec := do(t, p, http.MethodGet, path, nil, nil, 0)
		body := rec.Body.String()
		if !strings.Contains(body, "__hibanaExtLinks") {
			t.Fatalf("%s: the external-links script is missing", path)
		}
		if !strings.Contains(body, "/__extopen") {
			t.Fatalf("%s: the script must post to the router's /__extopen route", path)
		}
		if !strings.Contains(body, "__hibanaDropGuard") {
			t.Fatalf("%s: the drop guard is missing", path)
		}
	}
}

// 4b. THE DESKTOP SETTINGS CARD: injected on /settings.html ONLY, in the
// page's own card vocabulary, in the live language.
func TestS09SettingsCardInjected(t *testing.T) {
	up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>page</body></html>"))
	})
	p, _ := newTestProxy(t, up)
	p.SetPrefs(func() (string, string) { return "light", "en" })
	rec := do(t, p, http.MethodGet, "/settings.html", nil, nil, 0)
	body := rec.Body.String()
	if !strings.Contains(body, `id="hibana-desktop-card"`) {
		t.Fatal("/settings.html: the Desktop settings card is missing")
	}
	if !strings.Contains(body, `class="card settings-section"`) {
		t.Fatal("the card must use the settings page's own section vocabulary")
	}
	if !strings.Contains(body, `href="/kanban"`) {
		t.Fatal("the card must carry the /kanban rail link (the island handoff)")
	}

	// Only /settings.html: the card never lands on another page.
	rec2 := do(t, p, http.MethodGet, "/dashboard.html", nil, nil, 0)
	if strings.Contains(rec2.Body.String(), "hibana-desktop-card") {
		t.Fatal("the Desktop settings card leaked onto a non-settings page")
	}

	// The FA card text rides the live language pref.
	p.SetPrefs(func() (string, string) { return "light", "fa" })
	rec3 := do(t, p, http.MethodGet, "/settings.html", nil, nil, 0)
	if !strings.Contains(rec3.Body.String(), "هیبانا دسکتاپ") {
		t.Fatal("the FA account must see the FA card")
	}
}

// 4c. The drop guard mirrors wails' own behavior: an HTML page without a
// body close tag still gets the script (fail-open injection, guard intact).
func TestS09InjectionFailOpen(t *testing.T) {
	up, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html><head></head><body>no-close"))
	})
	p, _ := newTestProxy(t, up)
	p.SetPrefs(func() (string, string) { return "light", "en" })
	rec := do(t, p, http.MethodGet, "/settings.html", nil, nil, 0)
	if !strings.Contains(rec.Body.String(), "__hibanaExtLinks") {
		t.Fatal("a bodyless-close page must still carry the s09 script")
	}
}
