// Package router is THE one http.Handler that decides where a request goes
// (spec §6.2). Lane order, verbatim:
//
//  1. Wails runtime paths → untouched (the asset server answers them above
//     the router; a stray one reaching here is an anomaly and 404s).
//  2. Lane A — the bundled island (offline areas) → answered upstream by
//     the Wails asset chain + the LaneA document middleware (kanban alias,
//     sprint lane, the media proxy) — the router NEVER sees island traffic
//     (§9.1: the Kanban island keeps working during the whole port; the
//     hibanaFetch seam is S17's retirement, not S07's).
//  3. Lane B — the local API: an endpoint that belongs to an offline area
//     is answered by Go from the mirror (S15+; today the registry is empty
//     and everything falls through).
//  4. Lane C — online API passthrough: every other /api/* request rides
//     the shared gateway.Proxy with the Go-held cookie + the trusted Origin.
//  5. Lane D — gateway: every other path is fetched from the server
//     (§6.4's full gateway core is S08; S07 rides the same proxy).
//  6. A lane C/D request that cannot reach the internet answers the
//     bundled offline page — never a browser error page (S07 ships the
//     minimal stand-in; S08's offline page + banner replace it).
//
// In production the router is mounted as the Wails asset-server HANDLER
// (assetserver.Options.Handler): called for every non-GET request and every
// GET asset miss — exactly the traffic lanes B/C/D need, with the island
// (lanes 0-2) answered above it. The loopback test server
// (LoopbackHandler) reproduces the same dispatch headless on Linux.
package router

import (
	"fmt"
	"net/http"
	"strings"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/gateway"
)

// LocalAPI is the Lane B seam (§6.2 lane 3): the per-area local handlers
// (internal/localapi, S15+) register themselves here. Lookup returns the
// handler that owns the method+path in the mirror, or false when the
// endpoint is not a local one (the request then falls through to Lane C).
// nil is valid until S15 — Phase 2 today.
type LocalAPI interface {
	Lookup(method, path string) (http.Handler, bool)
}

// Router is the lane dispatcher. It owns NO upstream state — the proxy it
// dispatches to does (one gateway.Proxy sharing the api.Client's jar).
type Router struct {
	local LocalAPI
	proxy *gateway.Proxy
}

// Options wires the router to the app's single session-bearing pieces.
type Options struct {
	// Client is the app's api.Client — the BASE url, the trusted Origin
	// stamp and, above all, the shared cookie jar (one session, two
	// transports: the bridge and the HTTP path must agree).
	Client *api.Client

	// Local is the Lane B registry (nil until S15).
	Local LocalAPI
}

// New builds the router around the shared proxy.
func New(o Options) (*Router, error) {
	if o.Client == nil {
		return nil, fmt.Errorf("router: an api.Client is required (the shared session)")
	}
	// The base copy must land in an addressable variable before the pointer
	// method String is callable on it.
	base := o.Client.Base()
	p, err := gateway.NewProxy(base.String(), o.Client.CookieJar(), o.Client.Origin())
	if err != nil {
		return nil, err
	}
	// The offline contract (§6.2 point 6) is the ROUTER's decision, made
	// per lane here and injected into the shared proxy.
	p.Offline = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"desktop_offline","message":"The Hibana server is unreachable."}`))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(offlinePage))
	})
	return &Router{local: o.Local, proxy: p}, nil
}

// Proxy exposes the shared proxy (the loopback mount wires its offline
// state the same way; tests may also drive it directly).
func (rt *Router) Proxy() *gateway.Proxy { return rt.proxy }

// ServeHTTP is the §6.2 lane order for every request that reaches it.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Lane 0 — Wails runtime paths: the asset server answers /wails/* above
	// the router; seeing one here means the runtime did not (dev/loopback
	// marker blobs, or an anomaly). Never proxy runtime internals.
	if strings.HasPrefix(path, "/wails/") {
		http.Error(w, "wails runtime path", http.StatusNotFound)
		return
	}

	// The service-worker stub (§6.4): the real sw.js must NEVER install in
	// the web view — the router owns the data path. S08 owns the full stub
	// surface; this minimal no-op keep the gateway pages from registering
	// the web app's cache layer over the router (G1's smoke measures the
	// router path, not a service worker's cache).
	if path == "/sw.js" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(swStub))
		return
	}

	// Lane B — the local API registry (S15+): consults before anything
	// else so a registered offline-area endpoint never leaves the machine.
	if rt.local != nil {
		if h, ok := rt.local.Lookup(r.Method, path); ok {
			h.ServeHTTP(w, r)
			return
		}
	}

	// Lane C — online API passthrough; Lane D — the gateway. One proxy,
	// both lanes: the lane decision is the path prefix.
	rt.proxy.ServeHTTP(w, r)
}

// swStub is the harmless service worker (§6.4): no fetch handler, no cache —
// registering it is a no-op that keeps the web app's own sw.js out.
const swStub = `// Hibana desktop service-worker stub (spec §6.4): the router owns the
// data path; this registration target intentionally does nothing.
self.addEventListener('install', () => self.skipWaiting());
`

// offlinePage is the S07 STAND-IN for §6.2 point 6 / §6.4's offline page:
// minimal EN/FA, a button back to the offline areas, never a browser error
// page. S08 replaces it with the real bundled offline page (+ banner).
const offlinePage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Hibana — offline</title>
<style>
body{font-family:system-ui,sans-serif;background:#141413;color:#EDEDEC;margin:0;
display:flex;min-height:100vh;align-items:center;justify-content:center}
main{max-width:32rem;padding:2rem;text-align:center}
a{display:inline-block;margin:1rem .5rem 0;padding:.6rem 1.2rem;border-radius:.5rem;
background:#3a3a38;color:#EDEDEC;text-decoration:none}
</style></head>
<body><main>
<h1>This page needs the internet</h1>
<p dir="rtl" lang="fa">این صفحه به اینترنت نیاز دارد</p>
<p>To-do, Notes, Ideas and Kanban still work offline.</p>
<p dir="rtl" lang="fa">کارها، یادداشت‌ها، ایده‌ها و کانبان آفلاین هم کار می‌کنند.</p>
<a href="/kanban">Open Kanban</a>
</main></body></html>`
