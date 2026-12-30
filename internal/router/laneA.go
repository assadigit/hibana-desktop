package router

// laneA.go — the island's document lanes + the media proxy, the §6.2 lanes
// 0–2 that answer BEFORE the router. Extracted VERBATIM from main.go's
// inline asset-server middleware (the S07 router wiring) so production and
// the loopback test server build the IDENTICAL chain — no drift between
// what ships and what the tests exercise. The Wails runtime paths are
// answered by the asset server itself, above this middleware; the island
// assets are answered by the default asset handler this middleware wraps.

import (
	"net/http"

	"hibana/desktop/internal/ui"
)

// LaneA builds the document-lane middleware exactly as main.go wires it in
// production (assetserver.Options.Middleware): the media proxy wraps the
// default asset chain, the document lanes (root, kanban alias, sprint + the
// per-page family) wrap the media, and the dispatch follows the island's own
// entry contract. The M31/S3 HOME FLIP: the dispatch's first arm points "/"
// at the dashboard lane (the web app's own home — the desktop's "/" was the
// board); the kanban family keeps the board document at its own path.
//
// The next handler is the Wails asset chain — in production
// assetHandler{Assets, Handler: router}; in the loopback replica the same
// shape over an fs.FS.
func LaneA(bridge *ui.API, next http.Handler) http.Handler {
	// THE FONT HEARTATTACK BELT (WEB-13 item 4): the innermost wrap — the
	// font/vendor bytes get the web's own cache policy stamped before the
	// asset handler answers (the wails lane never sets one: embed's zero
	// ModTime means no validators, so the WebView re-fetched every woff2 on
	// every navigation — the burst that feeds the documented WebView2 hang).
	// See internal/ui/fontcache.go for the full diagnosis.
	cached := bridge.FontCacheMiddleware(next)
	// THE MEDIA PROXY (the upload round's thumbnail half): the island loads
	// shot tiles as /api/media/… <img> srcs — on the web those go to the
	// Worker; in the desktop they land HERE on the embedded asset server.
	// Route them through the Go cookie jar first (the media routes are
	// authed), then the document lanes.
	media := bridge.MediaMiddleware(cached)
	root := bridge.IndexMiddleware(media)
	kanban := bridge.KanbanIndexMiddleware(media)
	// (The M31/S3 home flip: "/" is the DASHBOARD lane's own now — the
	// dispatch below sends the root request to the dashboard middleware
	// directly; this kanban lane serves the BOARD document at /kanban +
	// its aliases through the /index.html rewrite.)
	// THE S249 SPRINT LANE ("clicking Sprints sends me back to login"): the
	// S235 sprint page is a SECOND island document; SprintMiddleware stamps
	// the live auth state + the runtime tags onto the sprint document's own
	// bytes — same recipe as /kanban, minus the rewrite.
	sprint := bridge.SprintMiddleware(media)
	// THE S19 SADHANA LANE (spec §15A row S19): the To-do board is the THIRD
	// island document — the /to-do-list canonical route + its aliases
	// (the server's own /to-do-list.html 301 + the raw /sadhana.html)
	// rewrite onto the island doc, exactly the /kanban alias grammar.
	sadhana := bridge.SadhanaMiddleware(media)
	// THE S22 NOTES LANE (spec §15A row S22): the Notes page is the FOURTH
	// island document — the web's own extensionless /notes route (the live
	// server 307s it to /notes.html) + the raw /notes.html both serve the
	// island doc (the query — e.g. ?new=1, #n=<id> deep links — rides
	// through untouched; the vault controller reads it).
	notes := bridge.NotesMiddleware(media)
	// THE S24 SPARKS LANES (spec §15A row S24): the Ideas area joins the
	// island — the shelf page (sparks.html — the web's own extensionless
	// /sparks route 307s to sparks.html on the live server; both serve the
	// island doc; the ?folder=/?q= deep-links ride through untouched —
	// sparks-page.js reads them) and the LEAN detail page (spark.html —
	// project-scoped via ?id=<uuid>; the unknown-id honest empty state is
	// the page's own #spark-notfound).
	sparksshelf := bridge.SparksMiddleware(media)
	sparkdetail := bridge.SparkDetailMiddleware(media)
	// THE M6 GATEWAY LANES (offline-1to1 Phase 3 Tier 1, spec §3.3): the
	// two THIN gateway pages join the island — the All-tasks view
	// (tasks.html — the /tasks canonical route + the raw /tasks.html, the
	// web's own extensionless grammar) and the Archive shelf (archive.html
	// — /archive + the raw twin). Both are static htmx shells whose
	// fragment reads are owned at Lane B this round; the ?status=
	// deep-link rides through untouched (the page's own inline script
	// reads it before htmx boots).
	tasksshelf := bridge.TasksMiddleware(media)
	archiveshelf := bridge.ArchiveMiddleware(media)
	// THE M7 CALENDAR LANE (offline-1to1 Phase 3 Tier 2): the day-grid
	// aggregate joins the island — its whole surface is its OWN page JS
	// (calendar-page.js, native fetch through the router) over the
	// Lane B reads owned that round (GET /api/calendar + the ICS
	// export). The web's own route is /calendar.html (the nav rail's
	// link); /calendar is the desktop's extensionless twin (the M6
	// /tasks pattern).
	calendar := bridge.CalendarMiddleware(media)
	// THE M11 DASHBOARD LANE (offline-1to1's M9b embeds round — the
	// post-certification ladder's first rung): the web app's own HOME
	// page joins the island. Three routes point at the one doc: the
	// web's own /dashboard.html, the desktop's extensionless /dashboard
	// twin (the M6 pattern), and the web's own AUTHENTICATED SHELL
	// route /app (app.ts:451 — requireAuth + dashboard.html's bytes;
	// the board toolbar's v0.1.69 Dashboard anchor href /app lands on
	// the island doc now, not on the gateway). The page's own
	// transport is htmx (the main's hx-get — the S24 sparks keep
	// shape); the fragment arm + the #notebook widget arms + the
	// resume seed are owned at Lane B (M9b-1); the tour's desktop
	// variant (js/desktop-tour.js — decision 140) rides the doc.
	dashboard := bridge.DashboardMiddleware(media)
	// THE M11 PROJECTS LANE (the M9b round's second page): the projects
	// home joins the island — /projects.html (the web's own route) +
	// the desktop's extensionless /projects twin. The page keeps BOTH
	// its vendors (htmx for the filters form + the list mount; alpine
	// for the ONE x-data surface — the tags chips); the five views'
	// fragment family is owned at Lane B (M9b-2, the honest degraded
	// embed — decision 137's session-gate answer).
	projects := bridge.ProjectsMiddleware(media)
	// THE M14 CLIENTS LANE (the Tier-3 clients round, part 3 — decision
	// 138's rung 3): the client-work home joins the island. The web's
	// own /clients.html route + the desktop's extensionless /clients
	// twin (the M6 pattern) both serve the one doc; the page's own
	// transport is htmx (#client-body's hx-get — the S24 sparks keep
	// shape) and the fragment family over GET /api/clients is owned at
	// Lane B this round.
	clients := bridge.ClientsMiddleware(media)
	// THE M16 REPORTS LANE (the reports/hurdles families, rung 4 — decision
	// 138's final Tier-3 read rung): the reports home joins the island.
	// The web's own /reports.html route + the desktop's extensionless
	// /reports twin (the M6 pattern) + the web's own legacy /timeline +
	// /timeline.html redirects (app.ts:373-374 — the activity page the
	// reports page absorbed; the desktop serves the SAME destination
	// doc the web's 301 lands on, the alias grammar instead of a hop)
	// all serve the one doc; the page's five data arms are owned at
	// Lane B since the round's reads half (reports.go).
	reports := bridge.ReportsMiddleware(media)
	// THE M17b CANVAS LANE (decision 138's ladder rung 3's second half):
	// the BOARD joins the island — the data arms are owned at Lane B
	// since M17 (GET /api/canvas + GET /api/canvas/full + POST
	// /api/canvas/sync — the page's own queue.js keeps its verbatim
	// contract); this lane closes the loopback gap the M17 record
	// named. The web's own /canvas.html route + the desktop's
	// extensionless twin (the M6 pattern — nav.js's HARD_PAGES grammar
	// carries both spellings) serve the one doc; the promote arm rides
	// Lane C direct by the web's own design (decision 154c).
	// WEB-11 (#11): the WHITEBOARD lane is RETIRED — the owner obsoleted
	// the page ("since we have canvas"); whiteboard.html left the island,
	// and the dead path (/whiteboard + /whiteboard.html) falls through to
	// the asset 404 like any missing file. The WEB-11 web redirect lives
	// on the WEB's server only (the desktop has no dashboard-route pair).
	canvas := bridge.CanvasMiddleware(media)
	// THE M18 GALLERY LANE (decision 138's ladder's LAST rung — the
	// owner's call, decision 156): the media library joins the island.
	// The web's own /gallery.html route + the desktop's /gallery
	// extensionless twin (the M6 pattern — nav.js's HARD_PAGES grammar
	// carries both spellings) serve the one doc; the page's data arms
	// are owned at Lane B this round (GET /api/media over the mirror's
	// three-table JOIN + the file GET through the cache lane); the
	// writes are the S17-owned arms (PATCH + per-shot DELETE + the
	// Delete All).
	gallery := bridge.GalleryMiddleware(media)
	// THE M22b PROJECT DETAIL LANE (the mirror-v12 round's page half,
	// decision 160's split): the project detail page joins the island —
	// the page's whole #project-body rides the server-rendered detailHtml
	// htmx fragment (hx-get=/api/projects/__ID__ + hx-trigger=load), the
	// fragment arm owned at Lane B since the round's fragment commit. The
	// web's own /project.html route (the rail rows' + the boards' own href
	// spelling) + the desktop's /project extensionless twin (the M6
	// pattern — the rail icon's railNorm grammar carries the spelling)
	// serve the one doc; the ?id= deep-link rides through untouched (the
	// page's own boot substitutes it into the fragment URL).
	projectdetail := bridge.ProjectDetailMiddleware(media)
	// THE M25c SETTINGS LANE (the D-06 settings family's page half): the
	// Settings page joins the island — the register's biggest remaining
	// gateway block. The page's data arms are the M25b-owned localapi
	// family (the chrome QUARTET's cached overview + the composed me/prefs
	// + the mirror's trash listing with the age-out filter + the queued
	// PATCH/purge/empty/avatar family through the real outbox/media
	// lanes) + the round's own chips fragment arm (the S16 round's
	// NOT-owned gap closes: GET /api/tags' HX arm + the chips' hx-delete
	// re-render; the create form's flow PINS the wire's observed 201-JSON
	// swap into #taglist — D-169, never a web fix). The web's own
	// /settings.html route + the desktop's /settings extensionless twin
	// (the M6 pattern) serve the one doc.
	settings := bridge.SettingsMiddleware(media)
	// THE M25d NOTIFICATIONS LANE (decision 133's page — the owner's
	// four-part order part D): the derived-feed page joins the island —
	// the register's LAST section-A gateway page (row 21, "the thin
	// still-gateway page"). The page's data arms are the ALREADY-OWNED
	// family (M14's fragment arm over the mirror + S15's chrome-cache
	// JSON/counts arms — the badge's own surface); the route is
	// read-only at the pin, so no localapi code landed with this lane.
	// The web's own /notifications.html route + the desktop's
	// /notifications extensionless twin (the M6 pattern) serve the one
	// doc.
	notifications := bridge.NotificationsMiddleware(media)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// THE M31/S3 HOME FLIP (the M28 polish round's item 1, spec §S3):
		// "/" boots the DASHBOARD — the web app's own home ("/" → /app →
		// dashboard.html, app.ts:451; the desktop's "/" WAS the board — the
		// owner's named friction). The board keeps its own entry below:
		// /kanban + its aliases serve the island's board document (their
		// rewrite keeps pointing at the root doc — the kanban middleware
		// owns it). Every login/logout reload is same-URL → lands
		// on the dashboard; the tray + quickaccess launch boots "/" with
		// no URL knowledge; go-to's g k + every /kanban link unchanged. The
		// kanban arm below keeps its "/" rewrite: kanban.ServeHTTP calls the
		// MIDDLEWARE directly (never this dispatch again), so the flip's
		// first arm cannot steal the board doc out from under it.
		if r.URL.Path == "/" {
			r.URL.Path = "/dashboard.html"
			dashboard.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/kanban" || p == "/kanban.html" || p == "/board.html" {
			// The rewrite stays "/" (NOT /index.html — http.FileServer answers
			// /index.html itself with a 301 to "./", the index-redirect class;
			// the kanban middleware's docPaths own the root doc directly, and
			// ServeHTTP here never re-enters this dispatch, so the flip's first
			// arm above cannot steal it back).
			r.URL.Path = "/"
			kanban.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/sprint.html" {
			sprint.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/to-do-list" || p == "/to-do-list.html" || p == "/sadhana.html" {
			r.URL.Path = "/sadhana.html"
			sadhana.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/notes" || p == "/notes.html" {
			r.URL.Path = "/notes.html"
			notes.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/sparks" || p == "/sparks.html" {
			r.URL.Path = "/sparks.html"
			sparksshelf.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/spark" || p == "/spark.html" {
			r.URL.Path = "/spark.html"
			sparkdetail.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/tasks" || p == "/tasks.html" {
			r.URL.Path = "/tasks.html"
			tasksshelf.ServeHTTP(w, r)
			return
		}
		if p := r.URL.Path; p == "/archive" || p == "/archive.html" {
			r.URL.Path = "/archive.html"
			archiveshelf.ServeHTTP(w, r)
			return
		}
		// THE M7 CALENDAR LANE (offline-1to1 Phase 3 Tier 2): the day-grid
		// aggregate joins the island — its whole surface is its OWN page JS
		// (calendar-page.js, native fetch through the router) over the
		// Lane B reads owned this round (GET /api/calendar + the ICS
		// export). The web's own route is /calendar.html (the nav rail's
		// link); /calendar is the desktop's extensionless twin (the M6
		// /tasks pattern).
		if p := r.URL.Path; p == "/calendar" || p == "/calendar.html" {
			r.URL.Path = "/calendar.html"
			calendar.ServeHTTP(w, r)
			return
		}
		// THE M11 DASHBOARD LANE: /dashboard.html + /dashboard +
		// the web's own authenticated shell route /app all rewrite
		// onto the one island doc (the /app requireAuth-gated bytes
		// are the login gate's own subject here — the island doc
		// stamps the live auth state and the login gate owns the
		// unauthed boot, every island page's law).
		if p := r.URL.Path; p == "/dashboard" || p == "/dashboard.html" || p == "/app" {
			r.URL.Path = "/dashboard.html"
			dashboard.ServeHTTP(w, r)
			return
		}
		// THE M11 PROJECTS LANE: the projects home's own routes.
		if p := r.URL.Path; p == "/projects" || p == "/projects.html" {
			r.URL.Path = "/projects.html"
			projects.ServeHTTP(w, r)
			return
		}
		// THE M14 CLIENTS LANE: the client-work home's own routes (the
		// #task-<id> deep-link rides through untouched — the rail's
		// Coming-up rows + the calendar's task rows land here).
		if p := r.URL.Path; p == "/clients" || p == "/clients.html" {
			r.URL.Path = "/clients.html"
			clients.ServeHTTP(w, r)
			return
		}
		// THE M16 REPORTS LANE: the reports home's own routes + the
		// legacy timeline pair (the web's 301s land on the same doc —
		// the deep-link ?granularity= rides through untouched, the
		// page's own controller reads it).
		if p := r.URL.Path; p == "/reports" || p == "/reports.html" || p == "/timeline" || p == "/timeline.html" {
			r.URL.Path = "/reports.html"
			reports.ServeHTTP(w, r)
			return
		}
		// THE M17b CANVAS LANE: the board's own routes.
		if p := r.URL.Path; p == "/canvas" || p == "/canvas.html" {
			r.URL.Path = "/canvas.html"
			canvas.ServeHTTP(w, r)
			return
		}
		// THE M18 GALLERY LANE: the media library's own routes.
		if p := r.URL.Path; p == "/gallery" || p == "/gallery.html" {
			r.URL.Path = "/gallery.html"
			gallery.ServeHTTP(w, r)
			return
		}
		// THE M22b PROJECT DETAIL LANE: the project detail page's own
		// routes (the web's own .html spelling + the desktop's
		// extensionless twin — the M6 pattern).
		if p := r.URL.Path; p == "/project" || p == "/project.html" {
			r.URL.Path = "/project.html"
			projectdetail.ServeHTTP(w, r)
			return
		}
		// THE M25c SETTINGS LANE: the settings page's own routes (the web's
		// own .html spelling + the desktop's extensionless twin — the M6
		// pattern).
		if p := r.URL.Path; p == "/settings" || p == "/settings.html" {
			r.URL.Path = "/settings.html"
			settings.ServeHTTP(w, r)
			return
		}
		// THE M25d NOTIFICATIONS LANE: the notifications page's own
		// routes (the web's own .html spelling + the desktop's
		// extensionless twin — the M6 pattern).
		if p := r.URL.Path; p == "/notifications" || p == "/notifications.html" {
			r.URL.Path = "/notifications.html"
			notifications.ServeHTTP(w, r)
			return
		}
		root.ServeHTTP(w, r)
	})
}
