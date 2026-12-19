// Package loopback is Fallback F1's server (spec §6.5, adopted by G1's
// decision 30): a REAL Go HTTP server bound to 127.0.0.1:<random free
// port> at launch, serving the SAME router instance production mounts in
// the Wails asset-server chain, requiring a per-launch random PATH TOKEN
// on every request (404 without it — the spec's own F1 wording).
//
// THE MOUNT DECISION (S08 decision D32 — see PROGRESS.md): the Wails
// window KEEPS booting on the island exactly as today (http://wails.localhost,
// the bridge bindings — §9.1: the island keeps working through
// the asset chain untouched; since the S17b migration its hibanaFetch rides
// the router's same-origin HTTP path, still at the wails.localhost origin);
// when the asset-chain router would serve a
// LANE D (gateway) request it hands the WebView off HERE with a 302 to
// http://127.0.0.1:<port>/<token>/<path>. From that hop every gateway page,
// subresource and fetch rides the REAL HTTP server — the streamed download
// that the pinned wails v2.17.0 Windows responseWriter could never deliver
// (RECON §9.2: bytes.Buffer, no Flusher, built at Finish) is delivered by
// construction here, and the 304/cache translation (decision 31) stamps
// every response the WebView sees.
//
// The handoff is symmetric: island paths arriving HERE (the Lane A document
// lanes and any path the island FS answers) redirect BACK to
// http://wails.localhost/<path> — the S249 lesson ("whatever document the
// user actually sees must carry the Wails runtime bridge"): the island's
// documents carry the bridge on the asset-server origin, where the Wails
// runtime blobs (/wails/ipc.js + /wails/runtime.js) are answered by the
// asset server itself. Those blobs live in wails' internal/frontend/runtime
// package — un-importable from app code — and vendoring them would drift
// from the pinned v2.17.0's generated bindings, so the island NEVER renders
// at the loopback origin. Gateway pages never call the bridge: they are
// the web app's own pages and talk to /api/* through Lane C like the web.
// The one app surface the gateway needs that is NOT an upstream route —
// the sign-in card's POST — is answered by the ROUTER (router.LoginFunc,
// /__signin), which serves it on both mounts.
//
// THE TOKEN (the security model): 32 crypto/rand bytes, base64url —
// un-guessable per launch. Every request must carry it either as a PATH
// PREFIX (the 302 target /<token>/<path> — the spec's "path token") or in
// the per-launch cookie the 302 sets (HttpOnly, SameSite=Lax — covers the
// gateway pages' ROOT-RELATIVE subresources and fetches, which cannot carry
// a path prefix). Anything else — a drive-by from another local process, a
// page in another browser, a DNS-rebinding probe — gets the standard 404
// with no hints (no app name, no token shape).
package loopback

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"

	"hibana/desktop/internal/router"
)

// CookieName is the per-launch token cookie set by the router's Lane D
// handoff. HttpOnly + SameSite=Lax + session-scoped: it dies with the
// WebView session and the token dies with the process.
const CookieName = "hibana_lb"

// islandDocPaths are the Lane A document lanes (router/laneA.go): a request
// for one of these at the loopback origin redirects back to the asset
// server where the island document + the Wails runtime bridge live.
//
// G2 (offline-1to1 Phase 0): the table now carries ALL EIGHT island
// documents' routes (the kanban root + the sprint + the sadhana/to-do
// family + notes + the sparks pair) — the S19/S22/S24 lanes were never
// recorded here, so a rail link to those areas from a loopback-origin
// gateway page landed on the loopback router's Lane D (the WEB page, or
// offline the offline page) instead of the bundled island area. The table
// mirrors laneA.go's dispatch exactly: every route the router serves as an
// island document must hand back to wails.localhost here.
var islandDocPaths = map[string]bool{
	"/":                true, // the M31/S3 home flip: the root boots the DASHBOARD doc now (laneA.go's dispatch) — still an island document, still the wails.localhost handoff
	"/index.html":      true,
	"/kanban":          true,
	"/kanban.html":     true,
	"/board.html":      true,
	"/sprint.html":     true,
	"/to-do-list":      true, // the S19 sadhana lane + its aliases
	"/to-do-list.html": true,
	"/sadhana.html":    true,
	"/notes":           true, // the S22 notes lane + its raw twin
	"/notes.html":      true,
	"/sparks":          true, // the S24 sparks lanes + the detail page
	"/sparks.html":     true,
	"/spark":           true,
	"/spark.html":      true,
	"/tasks":           true, // the M6 All-tasks lane + its raw twin
	"/tasks.html":      true,
	"/archive":         true, // the M6 archive shelf lane + its raw twin
	"/archive.html":    true,
	"/calendar":        true, // the M7 calendar lane + its raw twin
	"/calendar.html":   true,
	"/dashboard":       true, // the M11 dashboard lane + its raw twin + the web's own /app shell route
	"/dashboard.html":  true,
	"/app":             true,
	"/projects":        true, // the M11 projects lane + its raw twin
	"/projects.html":   true,
	"/clients":         true, // the M14 clients lane + its raw twin
	"/clients.html":    true,
	"/reports":         true, // the M16 reports lane + its raw twin
	"/reports.html":    true,
	"/timeline":        true, // the web's own legacy 301 pair lands on the
	"/timeline.html":   true, // reports doc (app.ts:373-374)
	"/canvas":          true, // the M17b canvas lane + its raw twin (nav.js's
	"/canvas.html":     true, // HARD_PAGES grammar carries both spellings)
	"/whiteboard":      true, // the M17b whiteboard lane + its raw twin (the
	"/whiteboard.html": true, // account menu links /whiteboard.html)
	"/gallery":         true, // the M18 gallery lane + its raw twin (the
	"/gallery.html":    true, // decision-138 ladder's LAST island doc)
	"/project":         true, // the M22b project-detail lane + its raw twin
	"/project.html":    true, // (the mirror-v12 round's page half)
	"/settings":        true, // the M25c settings lane + its raw twin
	"/settings.html":   true, // (the D-06 settings family's page half)

	// M25d (decision 133's page — the owner's four-part order part D): the
	// blank line above is the gofmt alignment-group break — the longer
	// /notifications.html key must not realign the whole map (the diff-bomb
	// class the recorded lesson warns about; the group break keeps the
	// realignment local to the two new entries).
	"/notifications":      true, // the M25d notifications lane + its raw
	"/notifications.html": true, // twin (the LAST section-A gateway page)
}

// Server is the F1 loopback server.
type Server struct {
	ln    net.Listener
	token string

	// assets holds the island FS from Mount (the S08 shape). The S10
	// real-page fix retired the FS-hit arm of the island handoff (see
	// isIslandPath) — the island's own documents hand off via the
	// islandDocPaths table, and gateway pages' assets proxy from the
	// upstream — but the FS stays wired so a future island-lane need
	// (e.g. serving island bytes at this origin for an offline fallback
	// page) can adopt it without re-threading Mount's callers.
	assets fs.FS        // reserved (the S08 shape; see isIslandPath's S10 note)
	router http.Handler // the shared router (Lanes B/C/D + /__signin)
	wails  string       // where island paths redirect back to
}

// Listen binds 127.0.0.1:0 (a random free port — loopback ONLY; a security
// test pins the address) and generates the per-launch token. The handler is
// attached later with Mount (the router needs this server's URL for the
// Lane D handoff, so the two are built in dependency order).
func Listen() (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("loopback: listen: %w", err)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		ln.Close()
		return nil, fmt.Errorf("loopback: token: %w", err)
	}
	return &Server{
		ln:    ln,
		token: base64.RawURLEncoding.EncodeToString(raw),
		wails: "http://wails.localhost",
	}, nil
}

// Token returns the per-launch path token. The router uses it to build the
// Lane D handoff target and its Set-Cookie; it is never logged.
func (s *Server) Token() string { return s.token }

// Addr returns the bound loopback address (host:port — no token).
func (s *Server) Addr() string { return s.ln.Addr().String() }

// BaseURL returns the token-prefixed origin every Lane D handoff targets:
// http://127.0.0.1:<port>/<token>.
func (s *Server) BaseURL() string { return "http://" + s.ln.Addr().String() + "/" + s.token }

// Close shuts the server down.
func (s *Server) Close() error { return s.ln.Close() }

// Mount attaches the serving chain: the island FS (for the redirect-back
// check) and the shared router. After Mount the server is live via Start.
func (s *Server) Mount(assets fs.FS, rt http.Handler) {
	s.assets = assets
	s.router = rt
}

// Start serves in the background until Close.
func (s *Server) Start() error {
	if s.router == nil {
		return fmt.Errorf("loopback: Mount was not called before Start")
	}
	go func() {
		_ = http.Serve(s.ln, s)
	}()
	return nil
}

// ServeHTTP is the token gate + the island handoff + the router mount.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The token check — every request, either arm:
	//   1. path prefix /<token>[/...]
	//   2. the per-launch cookie (set by the router's handoff 302)
	if !s.authorized(r) {
		// The plain standard 404: no app name, no token shape, no hints.
		http.NotFound(w, r)
		return
	}

	// Strip the path-prefix token when present (the cookie arm serves the
	// root-relative path as-is). The token prefix is built by the router's
	// own redirect, so the stripped remainder is a plain router path.
	if p := r.URL.Path; p == "/"+s.token || strings.HasPrefix(p, "/"+s.token+"/") {
		rest := strings.TrimPrefix(p, "/"+s.token)
		if rest == "" {
			rest = "/"
		}
		r.URL.Path = rest
		r.URL.RawPath = ""
	} else if s.isNavigation(r) {
		// NAVIGATION NORMALIZATION (the S08 CI lesson, live-proven twice:
		// the Set-Cookie from the handoff 302 never lands in the WebView —
		// the WebResourceRequested plumbing does not process it, so a
		// root-relative navigation's document loads (its Referer still
		// carries the token'd prior URL) but the page's OWN subresources
		// then carry a tokenless Referer and 404). A document request that
		// arrived WITHOUT the token in its path is redirected to its
		// token'd twin: every document the WebView shows lives under the
		// token, so its subresources authorize through the Referer arm and
		// the next navigation repeats the same normalization. The cookie
		// stays a belt; the chain no longer depends on it.
		target := "/" + s.token + r.URL.Path
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	// The island handoff: Lane A document lanes and any path the island FS
	// answers redirect BACK to the asset server — the island never renders
	// at the loopback origin (the S249 bridge lesson; see the package
	// comment).
	if s.isIslandPath(r) {
		target := s.wails + r.URL.Path
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	// The router mount (Lanes B/C/D + /__signin) with the loopback marker
	// (router.MarkLoopback — Lane D serves instead of handing back).
	s.router.ServeHTTP(w, router.MarkLoopback(r))
}

// isNavigation: a document request (the page navigations the WebView
// makes — Accept carries text/html; subresource and API requests do not).
func (s *Server) isNavigation(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		strings.Contains(r.Header.Get("Accept"), "text/html")
}

// authorized is the token gate.
func (s *Server) authorized(r *http.Request) bool {
	if p := r.URL.Path; p == "/"+s.token || strings.HasPrefix(p, "/"+s.token+"/") {
		return true
	}
	c, err := r.Cookie(CookieName)
	if err == nil && c.Value == s.token {
		return true
	}
	// The REFERER arm — the belt for subresources when the cookie plumbing
	// cannot be trusted: a document served at /<token>/… requests its
	// root-relative assets with Referer http://127.0.0.1:<port>/<token>/…
	// (Chromium sends the full same-origin URL), so the token the page
	// itself lives under authorizes its own subresources. The wails
	// WebResourceRequested plumbing had never delivered a Set-Cookie to the
	// WebView before S08 (S07's login cookie was captured Go-side and
	// stripped) — if it drops ours too, this arm keeps the gateway pages
	// loading. Same secret, same per-launch unguessability.
	if ref := r.Header.Get("Referer"); ref != "" {
		if u, err := url.Parse(ref); err == nil {
			if p := u.Path; p == "/"+s.token || strings.HasPrefix(p, "/"+s.token+"/") {
				return true
			}
		}
	}
	return false
}

// isIslandPath: the Lane A document lanes — the island's own pages, which
// carry the Wails runtime bridge and must render at wails.localhost.
//
// S10 (the real-page fix): the FS-hit arm ("any path the island FS
// answers") is GONE. The real web pages reference their shared unhashed
// assets (/js/app.js, /css/*.css, /vendor/*) with root-relative URLs that
// resolve at the LOOPBACK origin when a gateway page loads them — the
// FS-hit arm hijacked those to wails.localhost, where the upstream's own
// CSP ('self') blocks the cross-origin load and the pages' scripts never
// run (live-proven by the S10 online-page probes; the S08 fake-upstream
// tests never carried real asset references, so nothing caught it). Gateway
// pages' assets now proxy from the upstream like every other Lane D byte
// — the page and its assets stay same-origin. The island's OWN tabs load
// their subresources from wails.localhost (their own origin), so the
// stale-tab rationale never actually crosses origins here.
func (s *Server) isIslandPath(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return islandDocPaths[r.URL.Path]
}
