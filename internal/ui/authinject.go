package ui

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"
)

// htmlOpenTag is the generated island's exact <html> open tag (sync-island.mjs
// emits it verbatim from board.html @ pin). The auth state AND the theme
// preference AND the language ride on it as data- attributes so the login
// card's visibility AND the look AND the direction resolve from CSS/at the
// document itself at FIRST PAINT — no JS round-trip, no flash in either
// direction:
//
//   - a live restored session → data-desktop-authed="true" → the card never
//     appears, the board boots straight in;
//   - a fresh/dead session → "false" (or the attribute missing entirely) →
//     the card is up before the island's first paint, and the unauthenticated
//     board underneath never flashes its 401 error state at the user;
//   - the theme (S216): data-desktop-theme carries the stored preference for
//     js/desktop-theme.js, and an EXPLICIT pref (light | claude-dark) also
//     carries data-theme directly — the token swap paints before any script
//     runs. 'system' deliberately carries NO data-theme: the OS scheme must
//     resolve pre-paint exactly the way boot.js does it for the web (S87
//     parity — a stale hardcoded look would flash on every dark-mode OS).
//   - the language (the settings round, §2.4 of the plan): lang + dir +
//     data-desktop-lang stamped from the LIVE session's language_pref. The
//     web solved the FA first-paint flash with boot.js's hibana-lang
//     localStorage read, but boot.js is STRIPPED from the island — FA users
//     got an EN/LTR flash on every boot until the async i18n.apply()
//     resolved. Stamping the tag serve-time kills the flash the same way
//     theme got its zero-JS first paint, and makes the settings round's
//     reload reflex seamless: the post-flip reload paints FA/RTL at the
//     FIRST frame. data-desktop-lang also hands the settings controller its
//     boot-time active state for the segmented control.
const htmlOpenTag = `<html lang="en">`

// wailsRuntimeScripts is byte-equivalent to what the Wails asset server itself
// injects into every "/"-suffix HTML document (pkg/assetserver/assetserver.go
// processIndexHTML: insertScriptInHead(runtimeJSPath) then
// insertScriptInHead(ipcJSPath) — the second insert lands FIRST, so the served
// order is ipc.js → runtime.js as <head>'s first children, i.e. before every
// island script tag).
//
// WHY WE MUST REPLICATE IT BY HAND: the asset server's top-level
// isRuntimeInjectionMatch() only fires for paths ending in "/" or
// "/index.html". The island's own entry guard (board-page.js:29
// `location.replace('/kanban')` when neither ?project= nor the /kanban entry
// is present) boots the WebView at a bare board document ("/", pre-M31/S3,
// or /board.html + /index.html direct hits today) for a flash and then
// NAVIGATES it to /kanban — the document the user actually lands on. THE
// M31/S3 HOME FLIP moved the app's own boot to the dashboard: laneA.go's
// dispatch rewrites "/" to /dashboard.html BEFORE the asset chain, so the
// boot lands on the web's own home document (no flash, no navigate); the
// board document's guard now guards only the alias boots. For /kanban the
// Wails matcher never runs, so without this injection window.go is never
// defined on the live page: the bridge bindings (login, theme, sync — and,
// before the S17b island migration, the fetch seam's HibanaBridgeNotWired)
// die and the login card fails with "The desktop bridge is not wired —
// restart the app." (the v0.1.0 white board + the v0.1.1 dogfood report — ONE
// root cause, fixed here; since S17b the island's hibanaFetch rides the
// router's HTTP path, and the login/theme/sync bindings own this failure
// mode). laneA.go aliases /kanban (+ /kanban.html, /board.html) to the
// /index.html document and serves them through KanbanIndexMiddleware, which
// adds these tags; the true "/" rides the DashboardMiddleware lane's own
// injection (never duplicated — the Contains guard below skips an
// already-injected document). The S235 sprint page (/sprint.html — a SECOND
// island document, NOT a /"-suffix path) rides the same rule through
// SprintMiddleware: without the tags every bridge call on the sprint timeline
// dies the same v0.1.1 death.
const wailsRuntimeScripts = `<script src="/wails/ipc.js"></script><script src="/wails/runtime.js"></script>`

// InjectShellState rewrites the island's index.html bytes with the live
// auth state, the theme preference AND the session language (the v0.1.5
// evolution of the v0.1.1 InjectAuthAttr; the settings round grew the
// language stamp — one <html> tag, one rewrite, zero JS either way):
//
//	<html lang="en|fa" dir="ltr|rtl" data-desktop-lang="en|fa"
//	      data-desktop-authed="true|false"
//	      data-desktop-theme="light|claude-dark|system"
//	      data-theme="light|claude-dark">   <- explicit prefs ONLY
//
// The language is stamped from the LIVE session (a.me.language_pref,
// normalized): an FA session paints lang="fa" dir="rtl" at the FIRST frame —
// no EN/LTR flash while the async i18n.apply() resolves (the FA FOUC the
// desktop lived with since v0.1.0, killed the same way theme got its
// zero-JS first paint).
//
// Fail-open by design: if the marker drifted (an island re-pin), the bytes
// pass through untouched — the login JS then resolves visibility via the
// AuthState bridge call, js/desktop-theme.js reads a missing
// data-desktop-theme as 'system', and i18n.js's own async apply() resolves
// the language (a one-frame flash at worst, never a lockout, never a
// wrong-look lock, never a wrong-direction lock).
func InjectShellState(body []byte, authed bool, themePref, lang string) []byte {
	attr := "false"
	if authed {
		attr = "true"
	}
	if !bytes.Contains(body, []byte(htmlOpenTag)) {
		return body
	}
	pref := NormalizeTheme(themePref)
	l := NormalizeLanguage(lang)
	dir := "ltr"
	if l == LangFa {
		dir = "rtl"
	}
	replacement := `<html lang="` + l + `" dir="` + dir + `" data-desktop-lang="` + l + `" data-desktop-authed="` + attr + `" data-desktop-theme="` + pref + `">`
	if pref == ThemeLight || pref == ThemeDark {
		// Explicit look: paint it with ZERO JS (the token swap is a
		// data-theme attribute the CSS already branches on).
		replacement = `<html lang="` + l + `" dir="` + dir + `" data-desktop-lang="` + l + `" data-desktop-authed="` + attr + `" data-desktop-theme="` + pref + `" data-theme="` + pref + `">`
	}
	return bytes.Replace(body, []byte(htmlOpenTag), []byte(replacement), 1)
}

// InjectWailsRuntime splices the Wails runtime script tags in right after
// <head> — the same position (head's first children) the asset server puts
// them for "/" documents, so the aliased /kanban document parses in exactly
// the order Wails guarantees: ipc.js → runtime.js → the island's own tags.
// Fail-open by design; idempotent: an already-injected document (a future
// Wails release matching /kanban itself, or a double hop) passes through.
func InjectWailsRuntime(body []byte) []byte {
	if bytes.Contains(body, []byte("/wails/ipc.js")) {
		return body
	}
	i := bytes.Index(body, []byte("<head>"))
	if i < 0 {
		return body
	}
	at := i + len("<head>")
	out := make([]byte, 0, len(body)+len(wailsRuntimeScripts))
	out = append(out, body[:at]...)
	out = append(out, wailsRuntimeScripts...)
	out = append(out, body[at:]...)
	return out
}

// IndexMiddleware wraps the asset handler for the HTML root document
// (/index.html — the board document's own path; since the M31/S3 home flip
// the "/" boot itself goes to the DashboardMiddleware lane instead): every
// GET of the doc paths is served with the CURRENT auth state injected into
// the <html> tag. Conditional-request headers (If-Modified-Since /
// If-None-Match / Range) are stripped for the root document so the WebView
// can never revalidate into a 304 whose cached copy would bypass the
// injection (the gate state would go stale across a sign-in); the rewritten
// response is explicitly no-store. The Wails runtime scripts are NOT
// injected here — the asset server's own top-level recorder handles
// "/"-suffix documents.
func (a *API) IndexMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, false, "/", "/index.html")
}

// KanbanIndexMiddleware serves the BOARD document for the /kanban entry
// aliases (laneA.go's dispatch rewrites /kanban, /kanban.html and /board.html
// to /index.html — the M31/S3 home flip: the rewrite used to point at the
// root, but "/" is the dashboard lane's own now): the same live-auth injection
// as IndexMiddleware PLUS the Wails runtime scripts, because the asset
// server's isRuntimeInjectionMatch() never fires for the aliased paths (see
// wailsRuntimeScripts) — without them the page the WebView actually boots on
// carries no window.go and every bridge call dies with "bridge not wired".
func (a *API) KanbanIndexMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/", "/index.html")
}

// SprintMiddleware serves the S235-embedded sprint timeline document
// (/sprint.html — board-page.js's db-sprint-link target, its OWN island
// document with its own login-gate markup and the full desktop chain) with
// the same live-auth + Wails-runtime injections as the kanban lane. The path
// is NOT rewritten — the file server serves sprint.html itself; only the
// shell state and the runtime tags are stamped onto its bytes.
//
// The S249 dogfood lesson ("clicking Sprints sends me back to login even
// though I'm signed in"): the sprint page carries the identical fail-visible
// login gate as the board, and the S235 embed wired its LINK + its probe but
// never its SERVING lane — /sprint.html fell through to the raw file server,
// which serves it verbatim: no data-desktop-authed (the gate paints over a
// LIVE session — to the user, a redirect to login) and no /wails/ipc.js +
// runtime.js (window.go missing — every sprint-page bridge call, including
// the login form itself, dies with "bridge not wired"). One lane, same
// recipe as /kanban: the auth state on the <html> tag at first paint, the
// runtime tags as <head>'s first children, and no-store so the WebView can
// never cache a stale gate state across a sign-in.
func (a *API) SprintMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/sprint.html")
}

// SadhanaMiddleware serves the S19-embedded To-do board document
// (/sadhana.html — the /to-do-list page, the To-do area's own island surface)
// with the same live-auth + Wails-runtime injections as the kanban and sprint
// lanes. Same recipe, same fail-visible login gate (the S249 lesson applies
// word for word: without the lane the gate paints over a live session and
// every bridge call dies unwired). The router's Lane A dispatch points the
// canonical /to-do-list route and its /to-do-list.html + /sadhana.html
// aliases at this lane (the sadhana twin of the /kanban alias set).
func (a *API) SadhanaMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/sadhana.html")
}

// NotesMiddleware serves the S22-embedded Notes document (/notes.html — the
// vault 3-pane page, the Notes area's own island surface) with the same
// live-auth + Wails-runtime injections as the kanban/sprint/sadhana lanes
// (the S249 lesson: without the lane the embedded login gate paints over a
// LIVE session and every bridge call dies "not wired" — the S22 embed strips
// the reveal-gated <html> tag down to the plain `<html lang="en">` anchor
// precisely so InjectShellState's rewrite takes). The router's Lane A
// dispatch points the web's own extensionless /notes route and the raw
// /notes.html at this lane.
func (a *API) NotesMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/notes.html")
}

// SparksMiddleware serves the S24-embedded Ideas shelf document (sparks.html)
// with the same live-auth + Wails-runtime injections as the kanban/sprint/
// sadhana/notes lanes (the S249 lesson applies word for word: without the lane
// the embedded login gate paints over a LIVE session and every bridge call
// dies unwired). The router's Lane A dispatch points the web's own
// extensionless /sparks route and the raw /sparks.html at this lane; the
// ?folder=/?q= deep-links ride through untouched (sparks-page.js reads them
// during parse).
func (a *API) SparksMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/sparks.html")
}

// SparkDetailMiddleware serves the S24-embedded LEAN idea detail document
// (spark.html — project-scoped via ?id=<uuid>) with the same live-auth +
// Wails-runtime injections; the unknown-id honest empty state is the page's
// own #spark-notfound (never a fake offline boot).
func (a *API) SparkDetailMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/spark.html")
}

// TasksMiddleware serves the M6-embedded ALL-TASKS document (tasks.html —
// the S126 static htmx shell whose whole surface is GET /api/ov-tasks,
// owned at Lane B since M6) with the same live-auth + Wails-runtime
// injections as the kanban/sprint/sadhana/notes/sparks lanes (the S249
// lesson applies word for word: without the lane the embedded login gate
// paints over a LIVE session and every bridge call dies unwired). The
// router's Lane A dispatch points the web's own /tasks route and the raw
// /tasks.html at this lane.
func (a *API) TasksMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/tasks.html")
}

// ArchiveMiddleware serves the M6-embedded ARCHIVE shelf document
// (archive.html — the S35 parked shelf over GET /api/projects?archived=1,
// owned at Lane B since M6 with the Restore button's own ?shelf=1
// re-render arm) with the same live-auth + Wails-runtime injections.
func (a *API) ArchiveMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/archive.html")
}

// CalendarMiddleware serves the M7-embedded CALENDAR document
// (calendar.html — the day-grid aggregate over GET /api/calendar + the
// ICS export, both owned at Lane B since M7) with the same live-auth +
// Wails-runtime injections as the kanban/sprint/sadhana/notes/sparks
// lanes. The router's Lane A dispatch points the web's own
// /calendar.html route and the desktop's /calendar alias at this lane.
func (a *API) CalendarMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/calendar.html")
}

// DashboardMiddleware serves the M11-embedded DASHBOARD document
// (dashboard.html — the web app's own home page; the htmx fragment arm
// over GET /api/dashboard + the #notebook widget arms + the resume seed,
// all owned at Lane B since M9b-1) with the same live-auth +
// Wails-runtime injections. The router's Lane A dispatch points the
// web's own /dashboard.html route, the desktop's /dashboard alias, the
// web's own AUTHENTICATED SHELL route /app (the web's /app serves
// dashboard.html's bytes to a live session — app.ts:451 — the island doc
// is the 1:1 answer; the board toolbar's v0.1.69 Dashboard anchor href
// /app lands here now, not on the gateway), AND — since the M31/S3 HOME
// FLIP (the M28 polish round's item 1) — THE ROOT "/" ITSELF: laneA.go's
// dispatch arm sends every "/" boot here, so the app's first page is the
// dashboard exactly like the web's own home (the desktop's "/" was the
// board — the owner's named friction; /kanban keeps the board at its
// own path). The tour's desktop variant (js/desktop-tour.js — decision
// 140) rides the doc — and now it fires at the app's own boot.
func (a *API) DashboardMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/dashboard.html")
}

// ProjectsMiddleware serves the M11-embedded PROJECTS document
// (projects.html — the projects home; the htmx fragment family over
// GET /api/projects's five views + the filters + the alpine tags chips,
// owned at Lane B since M9b-2 as the honest degraded embed — decision
// 137's session-gate answer) with the same live-auth + Wails-runtime
// injections. The router's Lane A dispatch points the web's own
// /projects.html route and the desktop's /projects alias at this lane.
func (a *API) ProjectsMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/projects.html")
}

// ClientsMiddleware serves the M14-embedded CLIENTS document (clients.html
// — the client-work home; the htmx fragment arm over GET /api/clients +
// the page's own quick-add dialog riding the owned S17/S24 families, the
// reads owned at Lane B earlier this round — decision 138's rung 3) with
// the same live-auth + Wails-runtime injections. The router's Lane A
// dispatch points the web's own /clients.html route and the desktop's
// /clients alias at this lane.
func (a *API) ClientsMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/clients.html")
}

// ReportsMiddleware serves the M16-embedded REPORTS document (reports.html
// — the reports home; the Alpine `report` component's five data arms over
// GET /api/reports/* + the timeline feed, all owned at Lane B since the
// round's reads half — decision 138's rung 4) with the same live-auth +
// Wails-runtime injections. The router's Lane A dispatch points the web's
// own /reports.html route, the desktop's /reports alias, and the web's own
// legacy /timeline + /timeline.html redirects (app.ts:373-374 — the activity
// page the reports page absorbed) at this lane.
func (a *API) ReportsMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/reports.html")
}

// CanvasMiddleware serves the M17b-embedded CANVAS document (canvas.html —
// the Canvas board; the page's own queue.js + canvas.js family over the
// M17-owned Lane B arms: GET /api/canvas [the viewport chunks] + POST
// /api/canvas/sync [the LWW write]; the promote rides Lane C direct by the
// web's own design — decision 154c) with the same live-auth + Wails-runtime
// injections. The router's Lane A dispatch points the web's own
// /canvas.html route and the desktop's /canvas extensionless twin (the M6
// pattern — nav.js's HARD_PAGES grammar carries both spellings) at this
// lane.
func (a *API) CanvasMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/canvas.html")
}

// WhiteboardMiddleware serves the M17b-embedded WHITEBOARD document
// (whiteboard.html — the Notebook board, the second face of the one
// canvas_elements table: whiteboard.js over GET /api/canvas/full +
// the same queue.js sync contract) with the same live-auth +
// Wails-runtime injections. The router's Lane A dispatch points the web's
// own /whiteboard.html route (the account menu's own link — nav.html:155)
// and the desktop's /whiteboard extensionless twin at this lane.
func (a *API) WhiteboardMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/whiteboard.html")
}

// GalleryMiddleware serves the M18-embedded GALLERY document (gallery.html —
// the S39 media library; the boot listing over GET /api/media [the M18-owned
// read over the mirror's three-table JOIN] + the lazy ?variant=thumb tiles
// over the file GET [the cache lane: the on-demand fill online, the bilingual
// placeholder offline — decision 156] + the S17-owned write arms) with the
// same live-auth + Wails-runtime injections. The router's Lane A dispatch
// points the web's own /gallery.html route + the desktop's /gallery
// extensionless twin (the M6 pattern — nav.js's HARD_PAGES grammar carries
// both spellings) at this lane.
func (a *API) GalleryMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/gallery.html")
}

// ProjectDetailMiddleware serves the M22b-embedded PROJECT DETAIL document
// (project.html — the mirror-v12 round's page half, decision 160's split;
// the deepest gateway surface's close: the page's whole #project-body rides
// the server-rendered detailHtml htmx fragment [hx-get=/api/projects/__ID__
// hx-trigger=load], the fragment arm owned at Lane B since the round's
// fragment commit — the htmx transport is the page's OWN, the S24 sparks
// keep class) with the same live-auth + Wails-runtime injections. The
// router's Lane A dispatch points the web's own /project.html route (the
// rail rows' + the boards' own href spelling — nav.js:903) and the
// desktop's /project extensionless twin (the M6 pattern — the rail icon's
// railNorm grammar carries the spelling) at this lane.
func (a *API) ProjectDetailMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/project.html")
}

// SettingsMiddleware serves the M25c-embedded SETTINGS document (settings.html
// — the D-06 settings family's page half; the register's biggest remaining
// gateway block closes: the page's whole surface rides the M25b-owned localapi
// arms — the chrome QUARTET's cached overview + the composed me/prefs slices +
// the mirror's trash listing with the age-out view filter + the queued
// PATCH/purge/empty/avatar family through the real outbox/media lanes + the
// M25c chips fragment arm [GET /api/tags' HX arm + the chips' hx-delete
// re-render; the create form stays the wire's PINNED 201-JSON swap, D-169])
// with the same live-auth + Wails-runtime injections. The router's Lane A
// dispatch points the web's own /settings.html route and the desktop's
// /settings extensionless twin (the M6 pattern) at this lane.
func (a *API) SettingsMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/settings.html")
}

// NotificationsMiddleware serves the M25d-embedded NOTIFICATIONS document
// (notifications.html — decision 133's page, the owner's four-part order
// part D; the register's LAST section-A gateway page closes): the page's
// whole surface rides the ALREADY-OWNED arms — the htmx fragment arm over
// the mirror (M14's six aggregate queries, the S24 fall-through law) + the
// JSON + ?counts=1 arms at the chrome cache (S15, the badge's own surface)
// — the route is read-only at the pin, so no localapi code landed with this
// lane. The router's Lane A dispatch points the web's own
// /notifications.html route and the desktop's /notifications extensionless
// twin (the M6 pattern) at this lane.
func (a *API) NotificationsMiddleware(next http.Handler) http.Handler {
	return a.indexMiddleware(next, true, "/notifications.html")
}

func (a *API) indexMiddleware(next http.Handler, injectWailsRuntime bool, docPaths ...string) http.Handler {
	docs := make(map[string]struct{}, len(docPaths))
	for _, p := range docPaths {
		docs[p] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		if _, ok := docs[r.URL.Path]; !ok {
			next.ServeHTTP(w, r)
			return
		}
		r.Header.Del("If-Modified-Since")
		r.Header.Del("If-None-Match")
		r.Header.Del("Range")

		cw := &captureWriter{hdr: make(http.Header), status: http.StatusOK}
		next.ServeHTTP(cw, r)
		body := cw.buf.Bytes()

		h := w.Header()
		for k, v := range cw.hdr {
			h[k] = v
		}
		if strings.Contains(cw.hdr.Get("Content-Type"), "text/html") {
			// The language rides the same live rewrite (the settings round's
			// serve-time stamping): the injected <html lang dir> pair comes
			// from the session's language_pref, so an FA account paints
			// FA/RTL at first paint — the FOUC-free boot.
			body = InjectShellState(body, a.AuthState().Authenticated, a.ThemePref(), a.LanguagePref())
			if injectWailsRuntime {
				body = InjectWailsRuntime(body)
			}
			// The document is per-session dynamic: never let the WebView cache
			// a stale gate state or revalidate into a body-less 304.
			h.Del("Last-Modified")
			h.Del("ETag")
			h.Set("Cache-Control", "no-store")
		}
		h.Del("Content-Length")
		h.Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(cw.status)
		_, _ = w.Write(body)
	})
}

// captureWriter buffers one handler response so the root document can be
// rewritten before the first byte hits the wire.
type captureWriter struct {
	hdr    http.Header
	buf    bytes.Buffer
	status int
}

func (c *captureWriter) Header() http.Header         { return c.hdr }
func (c *captureWriter) Write(p []byte) (int, error) { return c.buf.Write(p) }
func (c *captureWriter) WriteHeader(code int)        { c.status = code }
