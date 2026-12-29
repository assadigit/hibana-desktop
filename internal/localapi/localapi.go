// Package localapi is Lane B — the local API (spec §6.2 lane 3, §6.3): the
// offline areas' endpoints answered by Go from the SQLite mirror, with the
// server's EXACT request/response shapes (the samples in docs/desktop/samples
// are the contract; the differential harness in difftest_kanban_test.go
// proves the parity against a real localnode on every CI run).
//
// S15's surface: the Kanban READS (the project switcher list
// GET /api/projects and the board GET /api/projects/:id/devboard[?lean=1])
// and the chrome trio (/api/nav, /api/auth/me, /api/notifications — served
// from the mirror's cached copies, spec §9.2). The Kanban writes are S16;
// sprints/strategies/categories/archives/screenshots reads are S17.
//
// ONE REGISTRY, TWO DISPATCHERS: the router consults it for HTTP requests
// (Lane B before Lane C), and the bridge's own Request binding (the pre-S17b
// hibanaFetch seam) consults the SAME Lookup in-process — since the S17b
// island migration the island's hibanaFetch rides the router's HTTP path,
// and the in-process dispatch stays for the binding's own callers (one code
// path for the handler logic either way).
//
// OWNERSHIP RULES (what Lookup answers "owned" for):
//   - the method must match exactly (an unregistered method falls through to
//     the live server — the server's own 404/405 is correct by construction);
//   - the kanban reads are owned only when the mirror is WARM (the account
//     known + a pull landed — the cold-start passthrough keeps first-run
//     behavior identical to today's live reads); since M5 the list's VALID-q
//     search arm rides the SAME warm gate (G3/D-03): a warm mirror answers
//     the search over its own rows with the web's semantics (the mirrored
//     projects_fts + the spark LIKE arms), a cold one keeps the passthrough
//     (G8 — offline the request degrades to the honest 503, never a
//     fabricated empty); an INVALID q still fails the server's whole-query
//     parse → the DEFAULT arm, which serveProjectsList owns the same as
//     before;
//   - the list's htmx arm (HX-Request) is NOT owned: fragments are
//     web-page surfaces, not bundled page surfaces — they ride Lane C and
//     degrade to the page's own offline state (spec §9.2's fall-through
//     rule; the SPARK fragment is the S24 exception, owned by sparks.go);
//   - the chrome trio is owned exactly when a cached copy exists (the
//     sync round's refresh keeps it current; offline it serves the last
//     known — never failing, spec §6.3).
package localapi

import (
	"context"
	"net/http"
	"strings"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// MediaFetcher is the WIRE SEAM the media file GET's miss arm rides (M18 —
// decision 156c: the cache's on-demand FILL source). main.go wires the api
// client's own Media call (the SAME GET the proxy arm would make); the
// harnesses wire their client; nil = the pre-M18 shape (the miss arm's honest
// 404 — no wire touch). ONE dispatch point either way: the registry's handler
// owns the whole file-GET story (cache → wire+fill → placeholder), so the
// middleware consult and the router's Lane B answer identically.
type MediaFetcher func(ctx context.Context, path string) (*api.MediaResult, error)

// Registry implements router.LocalAPI — the one Lane B lookup both dispatch
// points consult.
type Registry struct {
	store      *store.Store
	onWrite    func()            // the outbox-changed hook (SetOnWrite — the shell wires the hibana:outbox event)
	baseURL    string            // the canonical public origin (SetBaseURL — the ICS export's UID/URL source, the SetOnWrite pattern)
	mediaFetch MediaFetcher      // the file GET's wire seam (SetMediaFetcher — M18, decision 156c)
	langApply  func(lang string) // the language seat's in-memory half (SetLangApply — M25b; the row itself is the store's own write)
}

// New builds the Lane B registry over the mirror.
func New(s *store.Store) *Registry { return &Registry{store: s} }

// SetMediaFetcher wires the media file GET's wire seam (M18 — the cache's
// FILL + the offline placeholder ride it; see MediaFetcher).
func (reg *Registry) SetMediaFetcher(f MediaFetcher) { reg.mediaFetch = f }

// SetLangApply wires the D-06 PATCH arm's language seat's UI half (M25b —
// the D-04=A local-first law's seat harmony): the store writes the
// ui.language_pending row (the seat the sheet's own SetLangPersist persist
// hook writes — the flush's 2xx owns the clear), and THIS hook carries the
// in-memory override + the live-surface event the store cannot reach —
// main.go wires bridge.SetLangSeed + EventsEmit("hibana:lang", …) so the
// sheet's segmented control, the tray and the page's own flip never
// disagree. Nil (a harness) = the row alone (the flip lands at the next
// boot's seed; the queued op still ships it). The hook must never block.
func (reg *Registry) SetLangApply(f func(lang string)) { reg.langApply = f }

// Lookup answers whether THIS request is a Lane B one, and with what handler.
// It receives the whole request (not just method+path) because ownership is
// request-shaped: the list's htmx/search arms and the mirror's warm state
// decide it (see the package comment).
func (reg *Registry) Lookup(r *http.Request) (http.Handler, bool) {
	if reg == nil || reg.store == nil || r.URL == nil {
		return nil, false
	}
	path := r.URL.Path
	// THE FALL-THROUGH LAW (S24's find): a declining arm (nil,false) is NOT
	// a final answer — the chain below gets its turn. The old switch
	// returned lookupList's decline directly, so GET /api/projects's htmx
	// arm could never reach the later families (the S24 spark shelf was
	// unreachable and rode Lane C — the live server answered with its own
	// lagged state). Every case now returns only when it OWNS.
	if path == "/api/projects" && r.Method == http.MethodGet {
		if h, ok := reg.lookupList(r); ok {
			return h, true
		}
	}
	// M14 (decision 133): the notifications FRAGMENT arm owns BEFORE the
	// chrome lane — the page's own body renders from the mirror (the
	// overdue-tasks arm's family is mirrored since rung 2); a decline falls
	// through to the chrome cache's last-known JSON exactly as before.
	if h, ok := reg.lookupNotifFragment(r); ok {
		return h, true
	}
	// M25b (the D-06 settings family): the family's arms own BEFORE the
	// chrome lane — the composition arms (the me/overview seats) must
	// precede the verbatim cache; every other arm declines cold mirrors +
	// foreign paths so the chain below keeps its turn (the fall-through
	// law).
	if h, ok := reg.lookupSettings(r, path); ok {
		return h, true
	}
	if h, ok := reg.lookupChrome(r, chromeNames[path]); ok && isChromePath(path) && r.Method == http.MethodGet {
		return h, true
	}
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/devboard") && r.Method == http.MethodGet {
		id := strings.TrimPrefix(strings.TrimSuffix(path, "/devboard"), "/api/projects/")
		if id != "" && !strings.Contains(id, "/") {
			if h, ok := reg.lookupBoard(r, id); ok {
				return h, true
			}
		}
	}
	if h, ok := reg.lookupWrites(r, path); ok {
		return h, true
	}
	if h, ok := reg.lookupSadhana(r, path); ok {
		return h, true // the S19 To-do reads (board JSON, archive JSON, focus, rename)
	}
	if h, ok := reg.lookupSadhanaWrites(r, path); ok {
		return h, true // the S20 To-do writes + the edit/updates fragments
	}
	if h, ok := reg.lookupQuickNotes(r, path); ok {
		return h, true // the S22 quick-notes reads (list JSON, archive/attach fragments)
	}
	if h, ok := reg.lookupNotebookWidget(r, path); ok {
		return h, true // M9b: the #notebook widget's dashboard-flagged htmx arms (decision 141 — the bundled page drives them)
	}
	if h, ok := reg.lookupQuickNotesWrites(r, path); ok {
		return h, true // the S22 quick-notes writes (the note/list lifecycle + items)
	}
	// THE TWIN PORT (WEB-8..WEB-12): the Quick Notebook Expansion family's
	// two write families — the Scratch Paper's row + the Link Dump's
	// collection (the mirror v18's own Lane B surfaces).
	if h, ok := reg.lookupScratchPaper(r, path); ok {
		return h, true // the paper's GET/PUT/PATCH (the LWW + revision row)
	}
	if h, ok := reg.lookupLinkDump(r, path); ok {
		return h, true // the link rows' GET/capture/delete/clear family
	}
	if h, ok := reg.lookupVault(r, path); ok {
		return h, true // the S23 vault reads (bootstrap, cards, the note, export.md)
	}
	if h, ok := reg.lookupVaultWrites(r, path); ok {
		return h, true // the S23 vault writes (the note/folder lifecycle + the imports)
	}
	if h, ok := reg.lookupProjectsFragment(r); ok {
		return h, true // M9b: the projects page's own fragment arm (the five views + the glance rail + the stale view)
	}
	if h, ok := reg.lookupSparks(r, path); ok {
		return h, true // the S24 ideas reads (the spark shelf fragment + folders + dup-check + the spark detail)
	}
	if h, ok := reg.lookupSparksWrites(r, path); ok {
		return h, true // the S24 spark-folder writes (the folder lifecycle + the banner row)
	}
	if h, ok := reg.lookupMediaLane(r, path); ok {
		return h, true // the S25 media lane (the banner PUT + the screenshot POST + the two file GETs)
	}
	if h, ok := reg.lookupOvTasks(r, path); ok {
		return h, true // M6: the All-tasks view's thin read (JSON + the bundled page's fragment)
	}
	if h, ok := reg.lookupArchiveShelf(r, path); ok {
		return h, true // M6: the archive shelf fragment (the bundled archive page's own htmx arm)
	}
	if h, ok := reg.lookupDashboard(r, path); ok {
		return h, true // M7: the dashboard's aggregate read model (the JSON arm + the resume seed)
	}
	if h, ok := reg.lookupDashboardFragment(r); ok {
		return h, true // M9b: the dashboard's htmx fragment arm (the bundled page's own surface — decision 134's lift)
	}
	if h, ok := reg.lookupCalendar(r, path); ok {
		return h, true // M7: the calendar range read + the ICS export
	}
	if h, ok := reg.lookupRail(r, path); ok {
		return h, true // M9: the rail read model (the chrome restoration's nav.js consumer)
	}
	if h, ok := reg.lookupClients(r, path); ok {
		return h, true // M14: the client-work family's read (the JSON arm + the bundled page's fragment)
	}
	if h, ok := reg.lookupClientsWrites(r, path); ok {
		return h, true // M15: the clients family's writes (task/payment create/patch/delete + the reminders toggle — the pinned 'task'/'payment' spellings)
	}
	if h, ok := reg.lookupReports(r, path); ok {
		return h, true // M16: the reports page's five data arms (summary/activity/heatmap + the timeline JSON/fragment + on-this-day — the bundled page's own reads)
	}
	if h, ok := reg.lookupCanvas(r, path); ok {
		return h, true // M17: the canvas family's arms (the viewport + full reads + the LWW sync write over the v11 mirror; the promote stays Lane C — the web's own page never queues it)
	}
	if h, ok := reg.lookupDetail(r, path); ok {
		return h, true // M22: the detail payload's JSON read + the links family's JSON writes (the page's own repaint read, the fold mirror-carried end to end)
	}
	if h, ok := reg.lookupLinks(r, path); ok {
		return h, true // M22: the links family's item routes + the project-scoped list read (the JSON arms; the fragment arms ride Lane C until the embed round)
	}
	if h, ok := reg.lookupDetailFamily(r, path); ok {
		return h, true // M22b: the hurdles/backlog/note/logo families (the page's own htmx + JSON arms)
	}
	if h, ok := reg.lookupSearch(r, path); ok {
		return h, true // M26: the palette's 7-group search arm (the dashboard family's last gateway data lane — Lane B over the mirror v15 FTS family)
	}
	return reg.lookupRest(r, path)
}

// isChromePath answers whether path is one of the chrome QUARTET (M25b:
// the settings overview joined nav/me/notifications — both pinned
// contracts, sync/chrome.go's chromeRefreshPaths + this table, extended
// additively together).
func isChromePath(path string) bool {
	return path == "/api/nav" || path == "/api/auth/me" || path == "/api/notifications" || path == "/api/settings/overview"
}

// lookupList owns GET /api/projects for the JSON arms of a warm mirror —
// the DEFAULT arm, the whole-parse-failure (INVALID q) arm, and (since M5,
// G3/D-03) the VALID-q search arm. The search conds live inside
// serveProjectsList beside the rest of the route's grammar; the parse rides
// there too, so this gate stays shape-blind: warm owns, cold passes through
// (G8 — the first-run behavior stays the live server's own).
func (reg *Registry) lookupList(r *http.Request) (http.Handler, bool) {
	if r.Header.Get("HX-Request") != "" {
		return nil, false // the htmx fragment arm is a web-page surface (Lane C)
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — the live server is the only honest source
	}
	return http.HandlerFunc(reg.serveProjectsList), true
}

// lookupBoard owns GET /api/projects/:id/devboard on a warm mirror.
func (reg *Registry) lookupBoard(r *http.Request, projectID string) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reg.serveDevboard(w, r, projectID)
	}), true
}

// lookupChrome owns a chrome endpoint exactly when a cached copy exists.
func (reg *Registry) lookupChrome(r *http.Request, name string) (http.Handler, bool) {
	if _, ok, err := reg.store.GetChrome(r.Context(), name); err != nil || !ok {
		return nil, false
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reg.serveChrome(w, r, name)
	}), true
}
