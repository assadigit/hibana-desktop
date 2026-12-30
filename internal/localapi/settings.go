package localapi

// settings.go — THE D-06 SETTINGS FAMILY'S LANE B SURFACE (M25b, the
// desktop data half; the owner's four-part order part C's first build
// slice — docs/specs/d06-settings-family.md §2): the page's nine flippable
// endpoint rows, owned over the mirror + the chrome cache + the seats,
// never a fake:
//
//	GET    /api/settings              (the composing arm — the cached
//	        overview's prefs slice + the pending seats, the S75 shape
//	        byte-for-byte)
//	PATCH  /api/settings              (the queued arm, the D-04=A local-first
//	        law generalized: validate prefsSchema verbatim → apply locally
//	        through the seats → queue kind settings.patch → answer the
//	        wire's shapes — JSON {ok:true} / the htmx toast)
//	GET    /api/settings/trash        (the composing arm — collectTrashItems'
//	        EXACT shape from the mirror, served FRESH — never the stale
//	        cache slice — + THE AGE-OUT VIEW FILTER)
//	POST   /api/settings/trash/purge  (the queued arm — the local truth
//	        drops the row + sweeps the AP-32 attach locally WITH the local
//	        stamps, byte-parity with the seamed web behavior)
//	POST   /api/settings/trash/empty  (the same, every trashed row at once)
//	PUT    /api/settings/avatar       (the media queue's avatar kind + the
//	        instant cache write + the pending seat → the queued {"ok":true}
//	        shape — the GITHUB-ONLY class, the M22b logo arm's own law: the
//	        wire answers {ok:true,path} where path is the server's mint; a
//	        queued upload cannot know it, and the page's own handler is
//	        verified body-agnostic — if (!r.ok) throw + the overview
//	        re-read, settings-page.js:648)
//	DELETE /api/settings/avatar       (the seat's cleared verdict + the
//	        queued op → {ok:true})
//	GET    /api/settings/avatar/file  (the cache lane: a QUEUED upload
//	        serves its own bytes; else the cached bytes — filled online
//	        through the wire seam, one wire touch per avatar generation;
//	        no avatar → the honest 404, never a placeholder fake — the
//	        page's own broken-img state is the honest render)
//
// THE 4TH CHROME ENTRY: /api/settings/overview joins the chrome class
// (localapi/chrome.go's chromeNames + sync/chrome.go's chromeRefreshPaths —
// both pinned contracts extended additively). Offline the chrome lane
// serves the cached body VERBATIM (the chrome law); THIS file's composition
// arms own /api/auth/me + /api/settings/overview BEFORE the chrome lane
// exactly when a seat is owed (the M14 notifications-fragment precedent):
// the cached me + the cached overview are re-served with the pending seats
// patched in (the avatar marker / null, the language + prefs seats on the
// prefs slices) — when NOTHING is owed the arms DECLINE and the chrome
// lane serves the cached bytes untouched, so the verbatim law holds by
// construction.
//
// THE AGE-OUT VIEW FILTER (SYNC.md §4's doctrine arm): the mirror's trash
// view drops rows whose deleted_at is older than the 7-day window — the
// server's own cron already purged them (the no-tombstone residue law);
// the ghosts never surface. A VIEW filter only: live rows are never
// touched, and the boundary is the same math the server's listing uses
// (day-7 rows still show at days_left 0 — "purges today" — until the cron
// runs; the filter cuts at strictly-past the window).
//
// THE WARM GATE + the fall-through law: every arm here is owned only on a
// WARM mirror — a cold mirror falls to Lane C exactly as every family
// before it (the first-run behavior is byte-identical to the pre-M25b
// app). The one honest local divergence, recorded: the wire's avatar PUT
// carries the M8 upload rate limiter (30/60s per IP → 429) — a single-user
// local queue never needs it (the drain's replays ride the REAL limiter
// and hold honestly), the same class the S25 media battery recorded for
// the screenshot POST.
//
// The parity sources (hibana-source at the M25b pin, v0.4.1.78):
//
//	src/routes/settings.ts:116   GET /          (the prefs answer)
//	src/routes/settings.ts:188   PATCH /        (prefsSchema + the seats)
//	src/routes/settings.ts:258   GET /trash     (collectTrashItems)
//	src/routes/settings.ts:274   POST /trash/purge
//	src/routes/settings.ts:298   POST /trash/empty
//	src/routes/settings.ts:211   PUT /avatar    (+ the M8 rate note)
//	src/routes/settings.ts:233   GET /avatar/file
//	src/routes/settings.ts:242   DELETE /avatar
//	src/lib/jalali.ts:101        calendarFor (fa → shamsi, en → gregorian)

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"hibana/desktop/internal/store"
)

// trashDay is the 7-day window's unit (collectTrashItems' own DAY).
const trashDay = 24 * time.Hour

// trashWindow is the soft-delete retention window (the cron's own cutoff,
// admin.ts scheduledPurge — the same law SYNC.md §4 records).
const trashWindow = 7 * trashDay

// dashOrderRe is prefsSchema's dash_order regex (settings.ts:35): a
// comma-separated lowercase word list, ≤120 chars.
var dashOrderRe = regexp.MustCompile(`^[a-z]+(,[a-z]+)*$`)

// calendarForLang is calendarFor (jalali.ts:101): fa → shamsi, en →
// gregorian — the language DERIVES the calendar everywhere the wire
// serves one (a submitted calendar_pref is accepted + ignored; the wire
// stores the derived value).
func calendarForLang(lang string) string {
	if lang == "fa" {
		return "shamsi"
	}
	return "gregorian"
}

// settingsPrefs is the prefs slice the wire serves at GET /api/settings and
// inside the overview (settings.ts:118/:151 — the SAME field order the
// response literals carry, so the composed bytes match the wire's). THE
// TWIN PORT (WEB-8..WEB-12): the eleven notebook-pref columns join in the
// wire's own order (0082–0088's users columns — link_dump_visible through
// sp_height, between the check-in toggle and dash_order; the RAW values
// ride the wire — nb_font_latin/nb_font_fa serve the COLUMN (” = never
// written; the render's notebookPrefsOf twin owns the effective-slug law).
type settingsPrefs struct {
	LanguagePref    string `json:"language_pref"`
	CalendarPref    string `json:"calendar_pref"`
	Timezone        string `json:"timezone"`
	DashShowHeader  int64  `json:"dash_show_header"`
	DashShowProject int64  `json:"dash_show_projects"`
	DashShowTodo    int64  `json:"dash_show_todo"`
	DashShowNotebk  int64  `json:"dash_show_notebook"`
	DashShowActivty int64  `json:"dash_show_activity"`
	DashShowCheckin int64  `json:"dash_show_checkin"`    // S08/F5: the check-in strip's toggle (migration 0080's users column, default 1 = ON)
	DashShowVault   int64  `json:"dash_show_vault"`      // WEB-13/0089 (the owner's #12): the vault banner's row (default 1) — the wire's own slot, right after the check-in toggle
	LinkDumpVisible int64  `json:"link_dump_visible"`    // WEB-3/0082: the Read later module's visibility
	ScratchVisible  int64  `json:"scratch_visible"`      // WEB-6/0083: the Scratch paper module's visibility
	NotesVisible    int64  `json:"notes_visible"`        // WEB-6/0083: the Sticky notes module's visibility
	StickyColor     string `json:"sticky_default_color"` // WEB-6/0083: the palette name for NEW notes
	NbFont          string `json:"nb_font"`              // WEB-8/0084: the legacy latin slug (READ-ONLY since WEB-13 — the raw echo column)
	NbFontLatin     string `json:"nb_font_latin"`        // WEB-12/0088: the RAW column ('' = never written)
	NbFontFa        string `json:"nb_font_fa"`           // WEB-12/0088: the RAW column ('' = never written)
	StickyFontSize  string `json:"sticky_font_size"`     // WEB-13/0089: m|l|xl|xxl ('s' retired — a stored 's' renders 'm')
	SpFontSize      string `json:"sp_font_size"`         // WEB-13/0089 (the owner's #1): the paper's OWN rung — m|l|xl|xxl
	SpToolbar       string `json:"sp_toolbar"`           // WEB-9/0085: auto|always
	NbWeight        string `json:"nb_weight"`            // WEB-10/0086: regular|bold
	SpHeight        string `json:"sp_height"`            // WEB-11/0087: s|m|l
	NbOrder         string `json:"nb_order"`             // WEB-13/0089 (the owner's #12): the notebook children's CSV order ('' = scratch,notes,ld) — the wire's own slot, right before dash_order
	DashOrder       string `json:"dash_order"`
}

// lookupSettings owns the D-06 family's arms. Called from Lookup's chain
// BEFORE the chrome lane (the M14 notifications-fragment precedent: the
// composition arms must own /api/auth/me + /api/settings/overview ahead of
// the verbatim cache when a seat is owed; every other arm declines cold
// mirrors + foreign paths so the chain below keeps its turn — the
// fall-through law).
func (reg *Registry) lookupSettings(r *http.Request, path string) (http.Handler, bool) {
	// THE COMPOSITION ARMS first (no warm gate — they patch CACHED bytes;
	// a never-captured cache declines to the chrome lane's honest 503):
	if r.Method == http.MethodGet && (path == "/api/auth/me" || path == "/api/settings/overview") {
		if reg.seatsOwed(r.Context()) {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveComposedChrome(w, r, path)
			}), true
		}
		return nil, false // nothing owed — the chrome lane serves verbatim
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — Lane C owns (the first-run law)
	}
	switch {
	case path == "/api/settings" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveSettingsGet), true
	case path == "/api/settings" && r.Method == http.MethodPatch:
		return http.HandlerFunc(reg.serveSettingsPatch), true
	case path == "/api/settings/trash" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveTrashList), true
	case path == "/api/settings/trash/purge" && r.Method == http.MethodPost:
		return http.HandlerFunc(reg.serveTrashPurge), true
	case path == "/api/settings/trash/empty" && r.Method == http.MethodPost:
		return http.HandlerFunc(reg.serveTrashEmpty), true
	case path == "/api/settings/avatar" && r.Method == http.MethodPut:
		return http.HandlerFunc(reg.serveAvatarPut), true
	case path == "/api/settings/avatar" && r.Method == http.MethodDelete:
		return http.HandlerFunc(reg.serveAvatarDelete), true
	case path == "/api/settings/avatar/file" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveAvatarFile), true
	}
	return nil, false
}

// ---- the seats -----------------------------------------------------------------------------

// seatsSnapshot is one read of every pending seat the composition arms
// patch in (the avatar verdict, the language row, the pending-prefs map).
type seatsSnapshot struct {
	avatar string // "" | store.AvatarSeatPending | store.AvatarSeatCleared
	lang   string // "" | "en" | "fa"  (the sheet's own pending row)
	prefs  map[string]json.RawMessage
}

// readSeats collects the seats (best-effort: an unreadable row is no row —
// the cached truth serves).
func (reg *Registry) readSeats(ctx context.Context) seatsSnapshot {
	var s seatsSnapshot
	s.avatar, _ = reg.store.AvatarSeat(ctx)
	if v, ok, err := reg.store.GetMeta(ctx, store.LangPendingMetaKey); err == nil && ok && v != "" {
		s.lang = v
	}
	s.prefs, _, _ = reg.store.SettingsPrefsSeat(ctx)
	return s
}

// seatsOwed answers whether any seat exists (the composition arms' own
// gate — the chrome lane serves verbatim when nothing is owed).
func (reg *Registry) seatsOwed(ctx context.Context) bool {
	s := reg.readSeats(ctx)
	return s.avatar != "" || s.lang != "" || len(s.prefs) > 0
}

// applyPrefsSeats patches one prefs slice with the seats (the local truth
// wins until the round refresh confirms). The pending-prefs row may carry
// timezone / dash_show_* / dash_order — never language or calendar (the
// core skips those; the language rides its own seat).
func (s seatsSnapshot) applyPrefsSeats(p *settingsPrefs) {
	if s.lang != "" {
		p.LanguagePref = s.lang
		p.CalendarPref = calendarForLang(s.lang)
	}
	for k, raw := range s.prefs {
		switch k {
		case "timezone":
			_ = json.Unmarshal(raw, &p.Timezone)
		case "dash_show_header":
			_ = json.Unmarshal(raw, &p.DashShowHeader)
		case "dash_show_projects":
			_ = json.Unmarshal(raw, &p.DashShowProject)
		case "dash_show_todo":
			_ = json.Unmarshal(raw, &p.DashShowTodo)
		case "dash_show_notebook":
			_ = json.Unmarshal(raw, &p.DashShowNotebk)
		case "dash_show_activity":
			_ = json.Unmarshal(raw, &p.DashShowActivty)
		case "dash_show_checkin":
			// S08/F5: the check-in toggle joins the seat family — the pending
			// row's local truth wins until the queued settings.patch drains +
			// the round's RefreshChrome re-caches the confirmed value.
			_ = json.Unmarshal(raw, &p.DashShowCheckin)
		case "dash_order":
			_ = json.Unmarshal(raw, &p.DashOrder)
		// THE TWIN PORT (WEB-8..WEB-12): the eleven notebook prefs join the
		// seat family (the pending row's local truth wins until the queued
		// settings.patch drains + the round's RefreshChrome re-caches the
		// confirmed values).
		case "link_dump_visible":
			_ = json.Unmarshal(raw, &p.LinkDumpVisible)
		case "scratch_visible":
			_ = json.Unmarshal(raw, &p.ScratchVisible)
		case "notes_visible":
			_ = json.Unmarshal(raw, &p.NotesVisible)
		case "sticky_default_color":
			_ = json.Unmarshal(raw, &p.StickyColor)
		// WEB-13: nb_font RETIRES from the PATCH vocabulary — a seat can
		// never carry it (the wall 400s before the seat lands); the raw
		// column stays the cache's own read-only echo.
		case "nb_font_latin":
			_ = json.Unmarshal(raw, &p.NbFontLatin)
		case "nb_font_fa":
			_ = json.Unmarshal(raw, &p.NbFontFa)
		case "sticky_font_size":
			_ = json.Unmarshal(raw, &p.StickyFontSize)
		case "sp_font_size":
			// WEB-13 (the owner's #1): the paper's own size rung.
			_ = json.Unmarshal(raw, &p.SpFontSize)
		case "sp_toolbar":
			_ = json.Unmarshal(raw, &p.SpToolbar)
		case "nb_weight":
			_ = json.Unmarshal(raw, &p.NbWeight)
		case "sp_height":
			_ = json.Unmarshal(raw, &p.SpHeight)
		case "dash_show_vault":
			// WEB-13 (the owner's #12): the vault banner's row.
			_ = json.Unmarshal(raw, &p.DashShowVault)
		case "nb_order":
			// WEB-13 (the owner's #12): the notebook children's order.
			_ = json.Unmarshal(raw, &p.NbOrder)
		}
	}
}

// composedUser is the me slice's user object (auth.ts:179's USER_FIELDS +
// the three prefs — the wire's own literal order, the composed bytes'
// parity target).
type composedUser struct {
	ID           string `json:"id"`
	Username     any    `json:"username"`
	Email        any    `json:"email"`
	Role         string `json:"role"`
	AvatarPath   any    `json:"avatar_path"`
	LanguagePref string `json:"language_pref"`
	CalendarPref string `json:"calendar_pref"`
	Timezone     any    `json:"timezone"`
	CreatedAt    any    `json:"created_at"`
}

// applyUserSeats patches one me-slice user with the seats (the avatar
// marker / null + the language + prefs seats on the user's own fields).
func (s seatsSnapshot) applyUserSeats(u *composedUser) {
	if s.avatar == store.AvatarSeatPending {
		u.AvatarPath = store.AvatarPendingPath // the honestly-named marker — never a fake server path
	} else if s.avatar == store.AvatarSeatCleared {
		u.AvatarPath = nil
	}
	if s.lang != "" {
		u.LanguagePref = s.lang
		u.CalendarPref = calendarForLang(s.lang)
	}
	if raw, ok := s.prefs["timezone"]; ok {
		_ = json.Unmarshal(raw, &u.Timezone)
	}
}

// serveComposedChrome owns GET /api/auth/me + GET /api/settings/overview
// while a seat is owed: the cached body is patched with the seats and
// re-served (the chrome lane's own headers). A missing cache declines
// honestly — the chrome law's 503 shape (the composition never invents a
// body the cache does not hold).
func (reg *Registry) serveComposedChrome(w http.ResponseWriter, r *http.Request, path string) {
	name := "me"
	if path == "/api/settings/overview" {
		name = "settings_overview"
	}
	e, ok, err := reg.store.GetChrome(r.Context(), name)
	if err != nil || !ok {
		// The never-captured arm — the chrome law's honest shape.
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"desktop_offline","message":"The Hibana server is unreachable."}`))
		return
	}
	seats := reg.readSeats(r.Context())
	var out string
	if name == "me" {
		var body struct {
			User composedUser `json:"user"`
		}
		if err := json.Unmarshal([]byte(e.Body), &body); err != nil {
			// An unparseable cache serves verbatim — never a guess.
			reg.serveChromeRaw(w, e)
			return
		}
		seats.applyUserSeats(&body.User)
		out, _ = marshalJSON(body) // escape-free — the wire's c.json
	} else {
		top, perr := patchOverviewSeats(e.Body, seats)
		if perr != nil {
			reg.serveChromeRaw(w, e)
			return
		}
		out = top
	}
	// NO ETag on a composed body: the cached ETag is the VERBATIM body's
	// validator — serving it over seats-patched bytes would 304 a body it
	// never hashed (the no-seats arm keeps the chrome lane's true verbatim
	// ETag; a pending-seats answer is a fresh composition, honestly
	// unvalidated). The /api/* default Cache-Control rides either way.
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(out))
}

// serveChromeRaw re-serves a chrome entry's own bytes (the composition's
// unparseable-cache degradation — the verbatim law's floor).
func (reg *Registry) serveChromeRaw(w http.ResponseWriter, e store.ChromeEntry) {
	if e.ContentType != "" {
		w.Header().Set("Content-Type", e.ContentType)
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(e.Body))
}

// overviewComposed is the overview body's fixed slice set in the wire's own
// literal order (settings.ts:142's composition: prefs, me, invites, ai,
// telegram, trash) — the untouched slices ride as raw bytes (verbatim), the
// two seat-carrying slices re-marshal, and the top-level order byte-matches
// the wire's literal (a map marshal would alphabetize — never the wire).
// The set is the M25c page's pinned six; a future generation adding a
// slice re-opens this arm (the struct-pinned port's own recorded class).
type overviewComposed struct {
	Prefs    json.RawMessage `json:"prefs"`
	Me       json.RawMessage `json:"me"`
	Invites  json.RawMessage `json:"invites"`
	AI       json.RawMessage `json:"ai"`
	Telegram json.RawMessage `json:"telegram"`
	Trash    json.RawMessage `json:"trash"`
}

// patchOverviewSeats patches the overview body's TWO prefs-carrying slices
// (the top prefs + the me user) with the seats, preserving every other
// slice's raw bytes (invites / ai / telegram / trash ride untouched) and
// the wire's own top-level key order.
func patchOverviewSeats(body string, seats seatsSnapshot) (string, error) {
	var top overviewComposed
	if err := json.Unmarshal([]byte(body), &top); err != nil || len(top.Prefs) == 0 {
		return "", fmt.Errorf("unparseable overview cache")
	}
	if len(top.Prefs) > 0 {
		var p settingsPrefs
		if err := json.Unmarshal(top.Prefs, &p); err == nil {
			seats.applyPrefsSeats(&p)
			pb, perr := marshalJSON(p) // escape-free — c.json never escapes
			if perr == nil {
				top.Prefs = json.RawMessage(pb)
			}
		}
	}
	if len(top.Me) > 0 {
		var me struct {
			User composedUser `json:"user"`
		}
		if err := json.Unmarshal(top.Me, &me); err == nil {
			seats.applyUserSeats(&me.User)
			mb, merr := marshalJSON(me)
			if merr == nil {
				top.Me = json.RawMessage(mb)
			}
		}
	}
	return marshalJSON(top)
}

// ---- GET /api/settings (the composing arm) ---------------------------------------------------

// serveSettingsGet answers the prefs slice from the cached overview + the
// seats (the S75 shape byte-for-byte). A never-captured cache answers the
// chrome law's honest 503 — never a fabricated prefs object.
func (reg *Registry) serveSettingsGet(w http.ResponseWriter, r *http.Request) {
	e, ok, err := reg.store.GetChrome(r.Context(), "settings_overview")
	if err != nil || !ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"desktop_offline","message":"The Hibana server is unreachable."}`))
		return
	}
	var top struct {
		Prefs settingsPrefs `json:"prefs"`
	}
	if err := json.Unmarshal([]byte(e.Body), &top); err != nil {
		http.Error(w, "localapi: settings overview cache", http.StatusInternalServerError)
		return
	}
	seats := reg.readSeats(r.Context())
	seats.applyPrefsSeats(&top.Prefs)
	// marshalJSON: escape-free — the wire's c.json never escapes < > &.
	body, merr := marshalJSON(struct {
		Prefs settingsPrefs `json:"prefs"`
	}{top.Prefs})
	if merr != nil {
		http.Error(w, "localapi: settings prefs", http.StatusInternalServerError)
		return
	}
	// serveJSONNoETag: the wire's GET / is a bare c.json (the etag()
	// wrapper never wrapped this route — no ETag, the /api/* default CC).
	serveJSONNoETag(w, body)
}

// ---- the F5 composed-truth readers (the dashboard render's own gate) --------------------

// cachedPrefs reads the settings_overview chrome cache's prefs slice and
// applies the seats (the SAME composed truth serveSettingsGet serves —
// the cache's server truth overlaid by any pending local PATCH). Cold
// cache or an unparseable body → false: the caller answers the column's
// own default, never a fabricated zero.
func (reg *Registry) cachedPrefs(ctx context.Context) (settingsPrefs, bool) {
	e, ok, err := reg.store.GetChrome(ctx, "settings_overview")
	if err != nil || !ok {
		return settingsPrefs{}, false
	}
	var top struct {
		Prefs settingsPrefs `json:"prefs"`
	}
	if err := json.Unmarshal([]byte(e.Body), &top); err != nil {
		return settingsPrefs{}, false
	}
	seats := reg.readSeats(ctx)
	seats.applyPrefsSeats(&top.Prefs)
	return top.Prefs, true
}

// dashShowCheckin answers users.dash_show_checkin's composed truth (the
// F5 toggle, S08): ON by default — the migration's own DEFAULT 1 answers
// whenever the cache is cold or predates the field (a stale pre-S08
// capture's absent key decodes to the zero value the same way; the
// explicit default-ON keeps the strip present, matching the web's
// users-row default).
func (reg *Registry) dashShowCheckin(ctx context.Context) bool {
	prefs, ok := reg.cachedPrefs(ctx)
	if !ok {
		return true
	}
	return prefs.DashShowCheckin != 0
}

// ---- PATCH /api/settings (the queued arm) ----------------------------------------------------

// serveSettingsPatch validates prefsSchema verbatim, applies the seats
// locally (the local-first D-04=A law — a preference flip never needs the
// network), queues kind settings.patch with the RAW body (the wire's own
// body verbatim), and answers the wire's two shapes. NO 409 class — the
// route is LWW by nature (no ids); the drain replays and drops on 2xx,
// then the round's RefreshChrome re-caches the confirmed truth.
func (reg *Registry) serveSettingsPatch(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(raw) > maxWriteBody || len(raw) == 0 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// prefsSchema (settings.ts:24), field for field. THE GRAMMAR'S OWN
	// LAW: zod STRIPS unknown keys (they vanish from the parsed object —
	// never a 400 of their own), and the refine counts the KNOWN
	// survivors, calendar_pref included (a schema key: accepted, gated,
	// stored value DERIVED server-side — a bare calendar_pref is a 200
	// on the wire, exactly like every other single-key PATCH).
	fields := map[string]json.RawMessage{}
	lang := ""
	hasLang := false
	known := 0
	for k, v := range body {
		switch k {
		case "language_pref":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || (s != "en" && s != "fa") {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			lang, hasLang = s, true
			fields[k] = v
			known++
		case "calendar_pref":
			// Accepted + ignored — the wire DERIVES the calendar from the
			// language (user decision 2026-08-25); the grammar still gates
			// it. No seat + no fields entry (the stored value is the wire's
			// own derivation), but the key COUNTS toward the refine — zod
			// keeps it in the parsed object, so the wire answers 200.
			var s string
			if err := json.Unmarshal(v, &s); err != nil || (s != "gregorian" && s != "shamsi") {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			known++
		case "timezone":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || len(s) > 64 {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "dash_show_header", "dash_show_projects", "dash_show_todo", "dash_show_notebook", "dash_show_activity", "dash_show_checkin":
			var n int64
			if err := json.Unmarshal(v, &n); err != nil || (n != 0 && n != 1) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		// THE TWIN PORT (WEB-8..WEB-12): the eleven notebook prefs join
		// prefsSchema's known set (settings.ts:39-72 at the pin) — the
		// three visibility toggles ride the 0022 family's 0|1 literal
		// union; every enum key dies on junk exactly as the wire's zod
		// wall does (junk NEVER normalizes at the PATCH — the render's
		// notebookPrefsOf twin owns the soft defaults, never the write).
		case "link_dump_visible", "scratch_visible", "notes_visible":
			var n int64
			if err := json.Unmarshal(v, &n); err != nil || (n != 0 && n != 1) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "sticky_default_color":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !nbStickyColorOK(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		// WEB-13: nb_font RETIRES from the PATCH vocabulary (its whole slug
		// family left the menus at the cull; the column stays a raw echo —
		// zod strips the key, and an nb_font-only body is the empty update's
		// own 400 below, exactly as the wire answers).
		case "nb_font_latin":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !nbFontLatinOK(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "nb_font_fa":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !nbFontFaOK(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		// WEB-13 (the re-scale + the owner's #1): sticky_font_size +
		// sp_font_size share the FOUR-rung ladder (m | l | xl | xxl — 's'
		// retired; junk dies exactly as the wire's zod enum does).
		case "sticky_font_size", "sp_font_size":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !nbSizeRungOK(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "sp_height":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || (s != "s" && s != "m" && s != "l") {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "sp_toolbar":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || (s != "auto" && s != "always") {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "nb_weight":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || (s != "regular" && s != "bold") {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		// WEB-13 (the owner's #12): the vault banner's row (the 0022 family
		// shape) + the notebook children's order (the dash_order grammar,
		// scoped to scratch|notes|ld).
		case "dash_show_vault":
			var n int64
			if err := json.Unmarshal(v, &n); err != nil || (n != 0 && n != 1) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "nb_order":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || len(s) > 20 || !nbOrderRe.MatchString(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		case "dash_order":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || len(s) > 120 || !dashOrderRe.MatchString(s) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			fields[k] = v
			known++
		default:
			// zod's strip: an unknown key vanishes from the parsed object —
			// the refine below speaks on the KNOWN survivors alone (an
			// all-unknown body is the empty update's own 400).
		}
	}
	if known == 0 {
		// The refine (settings.ts:41): Object.keys(parsed).length > 0 — the
		// KNOWN survivors, calendar_pref included; a stripped-unknown-only
		// body parses to {} and dies here exactly as the wire does.
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	if err := reg.store.PatchSettings(r.Context(), string(raw), fields, lang, hasLang); err != nil {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// The language seat's in-memory half: the sheet's own override + the
	// live-surface event ride the shell-wired hook (main.go wires
	// bridge.SetLangSeed + EventsEmit("hibana:lang") — SetLangPersist's
	// law, so the sheet's segmented control and the page never disagree).
	if hasLang && reg.langApply != nil {
		reg.langApply(lang)
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		// The wire's htmx arm (settings.ts:206): the toast, byte-exact.
		l := reg.meLang(r.Context())
		if seats := reg.readSeats(r.Context()); seats.lang != "" {
			l = seats.lang // the pending flip's own locale renders the toast
		}
		serveHTML(w, toastHTML(t(l, "Preferences saved", "ترجیحات ذخیره شد"), l, "", "ok"))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// ---- GET /api/settings/trash (the composing arm + the age-out filter) -----------------------

// trashItem is collectTrashItems' row (settings.ts:55 — the push literal's
// own field order).
type trashItem struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Snippet   *string `json:"snippet"`
	DeletedAt string  `json:"deleted_at"`
	DaysLeft  int     `json:"days_left"`
}

// collectTrashItems is settings.ts:55's port over the MIRROR, verbatim in
// shape (the per-family LIMIT 50, the list-wide 100, days_left, the note
// snippet rule incl. the list-kind JSON first-line parse) + THE AGE-OUT
// VIEW FILTER (the desktop's own doctrine arm — rows past the 7-day window
// are the server cron's purged ghosts; they never surface here, and the
// live rows are never touched).
func (reg *Registry) collectTrashItems(ctx context.Context, userID string, now time.Time) []trashItem {
	items := []trashItem{}
	// Math.floor parity incl. the negative edge (a future stamp under clock
	// skew): int() truncates toward zero, the wire rounds down — the exact
	// floor keeps the column honest in that window too.
	daysLeft := func(deletedAt string) int {
		d := 7 - int(math.Floor(float64(now.Sub(timeParse(deletedAt)))/float64(trashDay)))
		if d < 0 {
			d = 0
		}
		return d
	}
	inWindow := func(deletedAt string) bool {
		return now.Sub(timeParse(deletedAt)) <= trashWindow // day-7 rows still show (days_left 0) until the cron runs
	}
	// projects
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, deleted_at FROM projects WHERE user_id = ? AND deleted_at IS NOT NULL ORDER BY deleted_at DESC LIMIT 50`, userID)
	if err == nil {
		for rows.Next() {
			var it trashItem
			_ = rows.Scan(&it.ID, &it.Title, &it.DeletedAt)
			it.Kind = "project"
			if inWindow(it.DeletedAt) {
				it.DaysLeft = daysLeft(it.DeletedAt)
				items = append(items, it)
			}
		}
		rows.Close()
	}
	// quick notes (the snippet rule: the first line — a list note's first
	// JSON item's t when the content parses as a non-empty array)
	notes, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, content, kind, deleted_at FROM quick_notes WHERE user_id = ? AND deleted_at IS NOT NULL ORDER BY deleted_at DESC LIMIT 50`, userID)
	if err == nil {
		for notes.Next() {
			var it trashItem
			var title, content, kind string
			_ = notes.Scan(&it.ID, &title, &content, &kind, &it.DeletedAt)
			it.Kind = "note"
			first := content
			if kind == "list" {
				var arr []struct {
					T string `json:"t"`
				}
				if jerr := json.Unmarshal([]byte(content), &arr); jerr == nil && len(arr) > 0 {
					first = arr[0].T
				}
			}
			it.Title = title
			if it.Title == "" {
				it.Title = utf16ClampSlice(first, 0, 80) // s.slice(0, 80) — the CLAMP law, never the sparks helper's past-the-end "" verdict
			}
			if it.Title == "" {
				it.Title = "(untitled)"
			}
			sn := utf16ClampSlice(first, 0, 120)
			it.Snippet = &sn
			if inWindow(it.DeletedAt) {
				it.DaysLeft = daysLeft(it.DeletedAt)
				items = append(items, it)
			}
		}
		notes.Close()
	}
	// sadhana todos
	todos, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, deleted_at FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NOT NULL ORDER BY deleted_at DESC LIMIT 50`, userID)
	if err == nil {
		for todos.Next() {
			var it trashItem
			_ = todos.Scan(&it.ID, &it.Title, &it.DeletedAt)
			it.Kind = "todo"
			if inWindow(it.DeletedAt) {
				it.DaysLeft = daysLeft(it.DeletedAt)
				items = append(items, it)
			}
		}
		todos.Close()
	}
	// newest first, the list-wide 100 (the wire's own sort + slice).
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && timeParse(items[j].DeletedAt).After(timeParse(items[j-1].DeletedAt)); j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	if len(items) > 100 {
		items = items[:100]
	}
	return items
}

// serveTrashList answers the trash listing from the mirror (fresh, never
// the stale cache slice) in the wire's own {"items":[…]} shape.
func (reg *Registry) serveTrashList(w http.ResponseWriter, r *http.Request) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	items := reg.collectTrashItems(r.Context(), user, time.Now().UTC())
	// marshalJSON: escape-free — a title carrying < > & must byte-match
	// the wire's c.json, never Go's \u003c class.
	body, merr := marshalJSON(struct {
		Items []trashItem `json:"items"`
	}{items})
	if merr != nil {
		http.Error(w, "localapi: trash list", http.StatusInternalServerError)
		return
	}
	// serveJSONNoETag: the wire's GET /trash is a bare c.json (no ETag).
	serveJSONNoETag(w, body)
}

// ---- POST /api/settings/trash/purge + /trash/empty (the queued arms) -------------------------

// serveTrashPurge: the local truth applies immediately (the row drops +
// the AP-32 sweep WITH the local stamps — the store core's one
// transaction), the op queues (settings.trash_purge, the wire's own
// body), the answer is the wire's {ok,kind,id}.
func (reg *Registry) serveTrashPurge(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	kind, okK := rawStringField(m, "kind")
	id, okI := rawStringField(m, "id")
	if !okK || !okI || (kind != "project" && kind != "note" && kind != "todo") || !uuidOK(id) {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, okU, uerr := reg.store.MirrorUserID(r.Context())
	if uerr != nil || !okU {
		notFound(w)
		return
	}
	res, err := reg.store.PurgeTrashItem(r.Context(), user, kind, id, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: trash purge", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	serveWriteJSON(w, writeResult{http.StatusOK,
		fmt.Sprintf(`{"ok":true,"kind":%s,"id":%s}`, quoteJSON(kind), quoteJSON(id))})
}

// serveTrashEmpty: the same local truth for every trashed row at once;
// the answer is the wire's {ok,purgedProjects,purgedNotes,purgedTodos} —
// the counts the LOCAL drops produced.
func (reg *Registry) serveTrashEmpty(w http.ResponseWriter, r *http.Request) {
	user, okU, uerr := reg.store.MirrorUserID(r.Context())
	if uerr != nil || !okU {
		notFound(w)
		return
	}
	res, err := reg.store.EmptyTrash(r.Context(), user, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: trash empty", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	serveWriteJSON(w, writeResult{http.StatusOK, fmt.Sprintf(
		`{"ok":true,"purgedProjects":%d,"purgedNotes":%d,"purgedTodos":%d}`,
		res.PurgedProjects, res.PurgedNotes, res.PurgedTodos)})
}

// ---- the avatar trio -------------------------------------------------------------------------

// serveAvatarPut: the queued upload (the logo/banner family's shape
// verbatim) — the grammar + the SEC-9 sniff validate at the enqueue (the
// store's own media_validate port), the bytes land in the media cache
// under "avatar" the moment the queue holds them (the instant render),
// the seat marks the composed me/overview slices with the honest pending
// marker, and the answer is the queued {"ok":true} shape (the
// GITHUB-ONLY class — the wire's path key is the server's mint).
func (reg *Registry) serveAvatarPut(w http.ResponseWriter, r *http.Request) {
	body, ok := readJSONObject(r)
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU || user == "" {
		notFound(w)
		return
	}
	dataB64, hasData := rawStringField(body, "dataBase64")
	mimeType, hasMime := rawStringField(body, "mimeType")
	if !hasData || !hasMime {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	if _, err := reg.store.EnqueueMediaUpload(r.Context(), store.AvatarMediaKind, user,
		`{"dataBase64":`+quoteJSON(dataB64)+`,"mimeType":`+quoteJSON(mimeType)+`}`,
		dataB64, "", store.NowISO()); err != nil {
		if strings.Contains(err.Error(), "invalid_image") || strings.Contains(err.Error(), "mime_mismatch") {
			errJSON(w, http.StatusBadRequest, "invalid_image")
			return
		}
		if strings.Contains(err.Error(), "media dir not wired") {
			http.Error(w, "localapi: media queue unavailable", http.StatusServiceUnavailable)
			return
		}
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// THE INSTANT CACHE WRITE: the queued bytes serve through the file GET
	// the moment the queue holds them (the page's own re-read paints).
	if raw, derr := base64.StdEncoding.DecodeString(dataB64); derr == nil {
		_ = reg.store.PutMediaFile(r.Context(), store.AvatarCacheKey, mimeType, raw)
	}
	if err := reg.store.SetAvatarSeat(r.Context(), store.AvatarSeatPending); err != nil {
		http.Error(w, "localapi: avatar seat", http.StatusInternalServerError)
		return
	}
	reg.notifyWrite()
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// serveAvatarDelete: the seat's cleared verdict (the composed slices
// answer null — the local truth until the drain confirms) + the queued op
// (settings.avatar.delete); the answer is the wire's {ok:true}.
func (reg *Registry) serveAvatarDelete(w http.ResponseWriter, r *http.Request) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU || user == "" {
		notFound(w)
		return
	}
	if err := reg.store.DeleteAvatar(r.Context(), user); err != nil {
		http.Error(w, "localapi: avatar delete", http.StatusInternalServerError)
		return
	}
	reg.notifyWrite()
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// serveAvatarFile: the cache lane (the logo/banner family's file-GET law) —
// a QUEUED upload serves its own bytes; else the cached bytes (filled
// online through the wire seam, one wire touch per avatar generation); no
// avatar → the honest 404, never a placeholder fake (the page's own
// broken-img state is the honest render — decision 156's class law).
func (reg *Registry) serveAvatarFile(w http.ResponseWriter, r *http.Request) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	_ = user
	seat, _ := reg.store.AvatarSeat(r.Context())
	queuedUpload := reg.store.MediaQueueHas(r.Context(), store.AvatarMediaKind, user)
	if seat == store.AvatarSeatCleared && !queuedUpload {
		notFound(w) // a queued delete's local truth — null serves nothing
		return
	}
	if seat == store.AvatarSeatPending || queuedUpload {
		// A QUEUED upload serves its own bytes (the instant cache write at
		// enqueue; the seat may lag a drained delete — the queue is the
		// truth, the seat the marker).
		if bytes, mime, ok, gerr := reg.store.GetMediaFile(r.Context(), store.AvatarCacheKey); gerr == nil && ok {
			serveMediaBytes(w, r, bytes, mime)
			return
		}
		notFound(w) // the queue holds the row but the bytes vanished — the honest miss
		return
	}
	// No seat owed: the cached me's avatar_path decides (the wire's own
	// not_found arm — settings.ts:235).
	var cached any
	if e, cok, cerr := reg.store.GetChrome(r.Context(), "me"); cerr == nil && cok {
		var me struct {
			User struct {
				AvatarPath any `json:"avatar_path"`
			} `json:"user"`
		}
		if jerr := json.Unmarshal([]byte(e.Body), &me); jerr == nil {
			cached = me.User.AvatarPath
		}
	}
	if cached == nil || cached == "" {
		notFound(w)
		return
	}
	// M40/S2 (the identity caching law, B3): the cached me's avatar_path
	// basename is the freshness truth — the SAME four-way serve law the
	// logo route answers (match → the 1-year private immutable law; a
	// MISMATCH online → wire refetch + cache overwrite + serve under the
	// NEW version's immutable law; a mismatch offline → the cached bytes
	// under the 1h law, never stale-pinned). The on-demand wire seam
	// (SetMediaFetcher — the SAME authed GET the proxy arm would make):
	// ONLINE the fetched bytes serve AND fill the cache (one wire touch
	// per avatar generation — the on-demand law); OFFLINE the honest 404
	// (the banner file GET's own miss law).
	currentPath, _ := cached.(string)
	requested := r.URL.Query().Get("v")
	if bytes, mime, ok, gerr := reg.store.GetMediaFile(r.Context(), store.AvatarCacheKey); gerr == nil && ok {
		if identityVersionMatch(requested, currentPath) {
			serveMediaBytesImmutable(w, r, bytes, mime)
			return
		}
		if reg.mediaFetch != nil {
			if res, ferr := reg.mediaFetch(r.Context(), "/api/settings/avatar/file"); ferr == nil && res.Status == http.StatusOK {
				_ = reg.store.PutMediaFile(r.Context(), store.AvatarCacheKey, res.ContentType, res.Body)
				serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
				return
			}
		}
		serveMediaBytes(w, r, bytes, mime)
		return
	}
	if reg.mediaFetch == nil {
		notFound(w)
		return
	}
	res, ferr := reg.mediaFetch(r.Context(), "/api/settings/avatar/file")
	if ferr != nil || res.Status != http.StatusOK {
		notFound(w)
		return
	}
	_ = reg.store.PutMediaFile(r.Context(), store.AvatarCacheKey, res.ContentType, res.Body)
	if identityVersionMatch(requested, currentPath) {
		serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
		return
	}
	serveMediaBytes(w, r, res.Body, res.ContentType)
}

// utf16ClampSlice is s.slice(a, b) in UTF-16 units — the WIRE's clamped
// semantics: b past the end truncates to the whole string, exactly JS's
// String.prototype.slice (the trash listing's recognition-hint cuts). The
// sparks family's utf16Slice answers "" for out-of-range bounds — a
// DIFFERENT pinned contract over a corpus that never cuts past the end;
// never reuse it for a clamped arm. An astral rune straddling b is kept
// whole (a rune can never emit the lone half-surrogate a JS slice would —
// the honest Go floor for a recognition hint).
func utf16ClampSlice(s string, a, b int) string {
	if a < 0 {
		a = 0
	}
	if b < a {
		return ""
	}
	out := make([]rune, 0, len(s))
	u := 0
	for _, ch := range s {
		if u >= b {
			break
		}
		w := 1
		if ch > 0xFFFF {
			w = 2
		}
		if u >= a {
			out = append(out, ch)
		}
		u += w
	}
	return string(out)
}

// timeParse is the ISO-8601 TEXT column's parser (every stamp in the tree
// is time.RFC3339-shaped).
func timeParse(s string) time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}
