// Package gateway is Lane D of the desktop router (spec §6.4): the online
// pages fetched from the hibana server, plus — for S07 (Gate G1) — the
// SHARED proxy core Lane C rides too. The full gateway feature set
// (redirect rewriting, the sign-in card on 401/login-redirect, HTML
// stamping, the blocklist, the offline banner) is S08's package; S07
// builds the mechanics both lanes need to pass Gate G1:
//
//   - the trusted Origin stamped on every write (the T6 gate, app.ts:189-192,
//     answers 403 to the WebView's real origin http://wails.localhost);
//   - the Go-held session cookie (the jar is SHARED with the api.Client —
//     one login, two transports; the web view never holds the session);
//   - upstream Set-Cookie CAPTURED into that jar and REMOVED from the
//     response (the login round-trip through the HTTP path must land in
//     the same session the bridge reads);
//   - hop-by-hop header hygiene both directions; the WebView's Host,
//     Cookie, Authorization and Referer never cross to the server;
//   - request bodies forwarded byte-exact (JSON writes AND multipart with
//     the boundary preserved), responses STREAMED (no whole-body
//     buffering);
//   - redirects PASSED THROUGH (status + Location reach the WebView, which
//     re-requests the target through the asset server → router — the hop
//     stays inside the app; S08 owns the absolute-Location rewriting).
//
// G1's whole question is whether the pinned Wails v2.17.0 asset-server
// handler delivers bodies, multipart, streaming and redirects — this
// package is what stands behind that handler.
package gateway

import (
        "errors"
        "fmt"
        "io"
        "net/http"
        "net/url"
        "strings"
)

// dropRequestHeaders are the request headers that never cross the proxy:
// the hop-by-hop set (RFC 7230 §6.1), the length (Go recomputes it), and
// the WebView's own session/identity headers — the GO side owns cookies,
// credentials and the origin (§6.4: the web view never holds the session).
var dropRequestHeaders = map[string]bool{
        "connection":          true,
        "keep-alive":          true,
        "proxy-authenticate":  true,
        "proxy-authorization": true,
        "te":                  true,
        "trailer":             true,
        "transfer-encoding":   true,
        "upgrade":             true,
        "host":                true,
        "content-length":      true,
        "cookie":              true,
        "authorization":       true,
        "referer":             true,
        "origin":              true,
        "accept-encoding":     true, // Go's transport negotiates + decompresses
        "user-agent":          true,
}

// dropResponseHeaders are the response headers stripped on the way back.
var dropResponseHeaders = map[string]bool{
        "connection":          true,
        "keep-alive":          true,
        "proxy-authenticate":  true,
        "proxy-authorization": true,
        "te":                  true,
        "trailer":             true,
        "transfer-encoding":   true,
        "upgrade":             true,
}

// maxForwardedBody caps a forwarded request body (uploads included) at the
// same 100MB the server's own import route allows (import.ts:28 — the
// largest legit body the app sends; a hostile page streaming forever dies
// here instead of pinning the upstream connection). The response direction
// streams unbounded, exactly like the web.
const maxForwardedBody = 100 << 20

// Proxy is the shared upstream passthrough. Lane C (/api/*) and Lane D
// (pages/files) both ride one Proxy: the lane decision (which paths go
// where) lives in internal/router; the wire mechanics live here.
type Proxy struct {
        base   *url.URL
        origin string
        jar    http.CookieJar
        client *http.Client

        // prefs supplies the live serve-time stamping inputs (lang/dir/theme
        // for gateway HTML — §6.4). nil → HTML streams unstamped (the S07
        // behavior; tests use it).
        prefs Prefs

        // Offline is served when the upstream is UNREACHABLE (§6.2 point 6 —
        // never a browser error page). nil → 503 with a JSON error body.
        Offline http.Handler

        // Save is the S09 Save-as flow (download.go): a download-triggered
        // document request the upstream answered with an attachment never
        // reaches the WebView — Save streams the body into the file chosen in
        // the wails SaveFileDialog and the request answers 204. nil → the
        // response passes through exactly as S08 built it.
        Save SaveFunc
}

// SetSave wires the S09 Save-as implementation (the router passes its
// Options.Save through). nil disables the interception (pass-through).
func (p *Proxy) SetSave(fn SaveFunc) { p.Save = fn }

// NewProxy builds the proxy. The jar MUST be the api.Client's jar when
// mounted in the app (one session, two transports); tests may pass any jar.
func NewProxy(baseURL string, jar http.CookieJar, trustedOrigin string) (*Proxy, error) {
        base, err := url.Parse(strings.TrimRight(baseURL, "/"))
        if err != nil || base.Scheme == "" || base.Host == "" {
                return nil, fmt.Errorf("gateway: invalid base URL %q", baseURL)
        }
        if jar == nil {
                return nil, fmt.Errorf("gateway: a cookie jar is required (the Go-held session)")
        }
        return &Proxy{
                base:   base,
                origin: trustedOrigin,
                jar:    jar,
                // ErrUseLastResponse: redirects are NOT followed Go-side — the 3xx +
                // its Location pass through to the WebView, which re-requests the
                // target through the asset server (the hop stays inside the app and
                // G1 proves the redirect delivery itself). The client still stores
                // any Set-Cookie the 3xx carries.
                client: &http.Client{
                        Jar: jar,
                        CheckRedirect: func(req *http.Request, via []*http.Request) error {
                                return http.ErrUseLastResponse
                        },
                },
        }, nil
}

// Base returns a copy of the upstream base URL.
func (p *Proxy) Base() url.URL { return *p.base }

// SetPrefs wires the serve-time stamping inputs (the router passes its
// Options.Prefs through). nil or never-called disables HTML stamping —
// responses stream exactly as S07 built them.
func (p *Proxy) SetPrefs(fn Prefs) { p.prefs = fn }

// isConditionalHeader matches the revalidation conditional names the
// WebView might send (canonical Go header keys: If-None-Match,
// If-Modified-Since).
func isConditionalHeader(k string) bool {
        for _, c := range dropConditionalRequestHeaders {
                if strings.EqualFold(k, c) {
                        return true
                }
        }
        return false
}

// Origin returns the trusted origin stamped on writes.
func (p *Proxy) Origin() string { return p.origin }

// ServeHTTP forwards one request to the upstream, streaming the response
// back. Nothing is written to w until the upstream answers (or fails), so
// the offline path can still take over cleanly.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
        // Path safety — the same rejections the bridge uses (bindings.go:481-526);
        // root-relative paths joined onto the base below cannot escape its host.
        if strings.Contains(r.URL.Path, "..") || strings.Contains(r.URL.Path, "://") ||
                strings.ContainsAny(r.URL.Path, "\x00\r\n") {
                http.Error(w, "malformed path", http.StatusBadRequest)
                return
        }

        outURL := *p.base
        outURL.Path = strings.TrimSuffix(outURL.Path, "/") + r.URL.Path
        outURL.RawQuery = r.URL.RawQuery

        // The forwarded body: streamed, not buffered. ContentLength carries the
        // WebView's own multipart/JSON lengths; an oversized body is refused
        // before anything reaches the upstream.
        if r.ContentLength > maxForwardedBody {
                http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
                return
        }
        var body io.Reader
        if r.Body != nil {
                if r.ContentLength == 0 {
                        body = nil // zero-length body with a non-nil Body: nothing to send
                } else {
                        body = r.Body
                }
        }
        req, err := http.NewRequestWithContext(r.Context(), r.Method, outURL.String(), body)
        if err != nil {
                p.serveOffline(w, r, err)
                return
        }
        if body != nil {
                req.Body = http.MaxBytesReader(w, r.Body, maxForwardedBody)
                if r.ContentLength > 0 {
                        req.ContentLength = r.ContentLength
                } else {
                        req.ContentLength = -1
                }
        }

        // Header hygiene: forward the page's own headers (Accept, Content-Type
        // with any multipart boundary, the htmx HX-* set, Accept-Language…)
        // minus the drop list — and the WebView's revalidation conditionals
        // (decision 31: the browser can never trigger an upstream 304 through
        // the proxy, so the pinned wails 304→500 rewrite stays unreachable).
        for k, vs := range r.Header {
                if dropRequestHeaders[strings.ToLower(k)] {
                        continue
                }
                if isConditionalHeader(k) {
                        continue
                }
                for _, v := range vs {
                        req.Header.Add(k, v)
                }
        }
        // The trusted Origin on every write — the T6 gate. Replaces whatever
        // the WebView sent (http://wails.localhost would be 403'd upstream).
        switch r.Method {
        case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
                req.Header.Set("Origin", p.origin)
        }

        resp, err := p.client.Do(req)
        if err != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) && req.Body == nil {
                // THE STALE KEEP-ALIVE BELT (S18, the stageDeadSession root cause): a
                // server outage+recovery leaves the pool's keep-alive connections
                // pointing at the DEAD process — the next idempotent GET lands on one,
                // the write goes into the kernel buffer, the read answers RST/EOF, and
                // Go's transport will NOT replay a request whose bytes were already
                // sent. One plain retry is NOT enough when the outage stranded several
                // connections (the offline stretch pooled many): each retry would burn
                // only the one it landed on. THE BELT: purge the pool's idle
                // connections FIRST, then retry once — the retry rides a FRESH
                // connection to the revived server (the api.Client's own GET doctrine
                // — the 3s deadline + ONE retry — applied at the gateway). A GENUINELY
                // dead upstream purges, retries, and still answers the offline verdict.
                p.client.CloseIdleConnections()
                resp2, err2 := p.client.Do(req)
                if err2 == nil {
                        resp, err = resp2, nil
                }
        }
        if err != nil {
                // A body refused by the size cap is a 413, not an offline condition.
                var mbe *http.MaxBytesError
                if errors.As(err, &mbe) {
                        http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
                        return
                }
                p.serveOffline(w, r, err)
                return
        }
        defer resp.Body.Close()

        // The S08 response path (pages.go): header hygiene + the Location
        // rewrite + the validator strip + the cache stamp + the HTML stamping,
        // with non-HTML bodies streaming exactly as S07 built them.
        p.copyResponse(w, r, resp)
}

// serveOffline takes over when the upstream is unreachable. Lane D callers
// install the offline page; the default answers 503 with a JSON body (the
// app's fetch layer expects JSON errors on /api/*).
func (p *Proxy) serveOffline(w http.ResponseWriter, r *http.Request, cause error) {
        if p.Offline != nil {
                p.Offline.ServeHTTP(w, r)
                return
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusServiceUnavailable)
        _, _ = io.WriteString(w, `{"error":"desktop_offline","message":"The Hibana server is unreachable."}`)
        _ = cause
}
