package localapi

// calendar.go — M7 (offline-1to1 Phase 3 Tier 2, spec §3.3 + the audit's
// G5 row 15 + PARITY rows 194/219): the calendar family's READS owned at
// Lane B on a warm mirror — the month-grid read model + the ICS export,
// the tier's "due dates over mirrored tables" contract.
//
// Parity source (the repo's own files @ the pin b6e32f80):
//   - src/routes/calendar.ts:41-112 (GET /api/calendar — the range read)
//   - src/routes/export.ts:148-165 (GET /api/export/calendar.ics)
//   - src/services/ics-export.ts (loadIcsEvents + buildIcs — the RFC 5545
//     emitter, VERBATIM: the folding, the escaping, the UID scheme, the
//     month arithmetic)
//
// M14 (decision 136's close): the CLIENT tasks family (kind 'task' — the
// /clients.html checklist rows, tasks.due_date) READS the mirror v9 now —
// BOTH the month-grid arm and the ICS feed (the recorded degradation is
// CLOSED; the historical M7-era note: the local arm answered the three
// mirrored families and had no tasks source — the honest M5 links-
// degradation class, never fabricated — RECON §38.2, decision 136).
//
// The ICS export's rate limiter (RATE_RULES.export — 10/min per IP) is
// the SERVER's own shared-origin protection; the local arm serves the
// feed without it (a single-user local process has no multi-tenant
// surface) — recorded in RECON §38.2, not a grammar fork.
//
// The ICS's appUrl: loadIcsEvents derives UIDs + deep links from
// appUrlOf(cfg) — the CANONICAL public origin. The Registry learns it
// through SetBaseURL (the SetOnWrite setter pattern; main.go wires
// defaultBaseURL). Production: https://hibana.ir; the battery: the
// localnode's own base — the same origin the server's cfg.appUrl answers
// there, so the UIDs + URLs are byte-equal. A Registry without the base
// (an unwired test) declines the ICS arm — the honest pass-through.

import (
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// calDateRe is isoDateSchema (src/validation/schemas.ts:32): a plain
// YYYY-MM-DD shape, no calendar validity.
var calDateRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)

// lookupCalendar owns the calendar family's reads on a warm mirror. The
// route has no isHtmx branch (always JSON) — the arm owns regardless of
// the HX header, the resume-seed precedent.
func (reg *Registry) lookupCalendar(r *http.Request, path string) (http.Handler, bool) {
	switch {
	case path == "/api/calendar" && r.Method == http.MethodGet:
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		return http.HandlerFunc(reg.serveCalendarJSON), true
	case path == "/api/export/calendar.ics" && r.Method == http.MethodGet:
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		if reg.baseURL == "" {
			return nil, false // no canonical origin wired — the server's own appUrl is the only honest source
		}
		return http.HandlerFunc(reg.serveCalendarICS), true
	}
	return nil, false
}

// SetBaseURL wires the canonical public origin (main.go's defaultBaseURL
// — the server the app syncs with; the battery sets the localnode's own
// base). The ICS export's UIDs + deep links derive from it exactly as
// loadIcsEvents derives them from appUrlOf(cfg): stable across
// web/desktop so calendar apps dedupe re-imports. The SetOnWrite
// precedent — a post-New setter the shell owns.
func (reg *Registry) SetBaseURL(base string) {
	reg.baseURL = strings.TrimRight(strings.TrimSpace(base), "/")
}

// calItem is one byDay item (calendar.ts:87-107): the four kinds' own key
// orders, rendered as ready JSON strings.
type calItem struct {
	date string
	json string
}

// serveCalendarJSON answers GET /api/calendar (calendar.ts:41-112): the
// range read over the mirrored due-date families, keyed by Gregorian day.
func (reg *Registry) serveCalendarJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	q := r.URL.Query()
	start := q.Get("start")
	end := q.Get("end")
	// rangeSchema.safeParse (calendar.ts:42-43) + the two sanity arms
	// (:51-53): start<=end and a <=400-day span.
	if !calDateRe.MatchString(start) || !calDateRe.MatchString(end) || start > end {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	spanDays := (isoDayMillis(end) - isoDayMillis(start)) / 86400000
	if spanDays > 400 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	db := reg.store.DB()

	// The four families (calendar.ts:56-84, verbatim conds). The CLIENT
	// tasks query (calendar.ts:61-70) reads the mirror v9's tasks table —
	// decision 136's close; the item order within a day is the source
	// order (projects, TASKS, sadhana, notes — calendar.ts:87-107).
	var items []calItem
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, title, status, due_date FROM projects
			 WHERE user_id = ? AND deleted_at IS NULL AND due_date IS NOT NULL AND due_date >= ? AND due_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: calendar projects", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, title, status, due string
			if err := rows.Scan(&id, &title, &status, &due); err != nil {
				rows.Close()
				http.Error(w, "localapi: calendar projects scan", http.StatusInternalServerError)
				return
			}
			items = append(items, calItem{due, `{"date":` + jsonStr(due) + `,"kind":"project","id":` + jsonStr(id) +
				`,"title":` + jsonStr(title) + `,"status":` + jsonStr(status) + `,"href":"/project.html?id=` + id + `"}`})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: calendar projects walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		rows, qerr := db.QueryContext(ctx,
			// No ORDER BY in the source (calendar.ts:66-68) — the live
			// localnode's plan walks the tasks table in rowid (creation)
			// order, so the local twin pins created_at ASC (the observed
			// order; a same-ms tie pair could still differ — the M7
			// ms-apart-stamps fixture law, never weakened).
			`SELECT t.id, t.project_id, t.title, t.done, t.due_date FROM tasks t
			 JOIN projects p ON p.id = t.project_id
			 WHERE p.user_id = ? AND p.deleted_at IS NULL AND p.type = 'client' AND t.due_date IS NOT NULL AND t.due_date >= ? AND t.due_date <= ?
			 ORDER BY t.created_at ASC`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: calendar tasks", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, pid, title, due string
			var done int64
			if err := rows.Scan(&id, &pid, &title, &done, &due); err != nil {
				rows.Close()
				http.Error(w, "localapi: calendar tasks scan", http.StatusInternalServerError)
				return
			}
			items = append(items, calItem{due, `{"date":` + jsonStr(due) + `,"kind":"task","id":` + jsonStr(id) +
				`,"title":` + jsonStr(title) + `,"done":` + boolJSON(done == 1) + `,"href":"/clients.html#task-` + id + `"}`})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: calendar tasks walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, title, done, due_date, quadrant FROM sadhana_tasks
			 WHERE user_id = ? AND deleted_at IS NULL AND due_date IS NOT NULL AND due_date >= ? AND due_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: calendar sadhana", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, title, due string
			var done, quadrant int64
			if err := rows.Scan(&id, &title, &done, &due, &quadrant); err != nil {
				rows.Close()
				http.Error(w, "localapi: calendar sadhana scan", http.StatusInternalServerError)
				return
			}
			items = append(items, calItem{due, `{"date":` + jsonStr(due) + `,"kind":"sadhana","id":` + jsonStr(id) +
				`,"title":` + jsonStr(title) + `,"done":` + boolJSON(done == 1) + `,"href":"/to-do-list#Q` + strconv.FormatInt(quadrant, 10) + `"}`})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: calendar sadhana walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, kind, title, content, color, sticky, note_date FROM quick_notes
			 WHERE user_id = ? AND deleted_at IS NULL AND note_date IS NOT NULL AND note_date >= ? AND note_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: calendar notes", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, kind, title, content, color, noteDate string
			var sticky int64
			if err := rows.Scan(&id, &kind, &title, &content, &color, &sticky, &noteDate); err != nil {
				rows.Close()
				http.Error(w, "localapi: calendar notes scan", http.StatusInternalServerError)
				return
			}
			noteTitle := squashedNoteTitle(content, title, 80)
			items = append(items, calItem{noteDate, `{"date":` + jsonStr(noteDate) + `,"kind":"note","id":` + jsonStr(id) +
				`,"title":` + jsonStr(noteTitle) + `,"sticky":` + boolJSON(sticky == 1) + `,"color":` + jsonStr(color) + `,"href":"/app"}`})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: calendar notes walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// byDay (calendar.ts:109-111): day keys in first-appearance order, the
	// item order within a day the source order (projects, tasks, sadhana,
	// notes — the full four-family set since M14).
	var dayOrder []string
	byDay := map[string][]string{}
	for _, it := range items {
		if _, seen := byDay[it.date]; !seen {
			dayOrder = append(dayOrder, it.date)
		}
		byDay[it.date] = append(byDay[it.date], it.json)
	}
	var b strings.Builder
	b.WriteString(`{"start":`)
	b.WriteString(jsonStr(start))
	b.WriteString(`,"end":`)
	b.WriteString(jsonStr(end))
	b.WriteString(`,"byDay":{`)
	for i, day := range dayOrder {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(jsonStr(day))
		b.WriteString(`:[`)
		for j, item := range byDay[day] {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString(item)
		}
		b.WriteString(`]`)
	}
	b.WriteString(`}}`)
	// calendar.ts:111: `return await etag(c, c.json({ start, end, byDay }))`.
	serveJSON(w, b.String())
}

// icsEvent is one VEVENT source row (ics-export.ts:23-30).
type icsEvent struct {
	uid         string
	summary     string
	description string
	date        string
	url         string
	categories  string
}

// serveCalendarICS answers GET /api/export/calendar.ics (export.ts:148-165
// + ics-export.ts): the RFC 5545 feed over the mirrored families.
func (reg *Registry) serveCalendarICS(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	// months (export.ts:153-154 + ics-export.ts:114): Number(months ?? 6),
	// NaN/Inf → 6, then |0 + the [1,24] clamp inside the loader.
	monthsQ := 6.0
	if q := r.URL.Query().Get("months"); q != "" {
		if f, perr := strconv.ParseFloat(q, 64); perr == nil {
			monthsQ = f
		} else {
			monthsQ = math.NaN()
		}
	}
	months := int64(6)
	if !math.IsInf(monthsQ, 0) && !math.IsNaN(monthsQ) {
		months = int64(monthsQ) // |0 truncates toward zero
	}
	if months < 1 {
		months = 1
	}
	if months > 24 {
		months = 24
	}

	// The window (ics-export.ts:117-123): today UTC → the month-add with
	// overflow rolling forward (Date.UTC normalizes; Go's time.Date does).
	now := time.Now().UTC()
	start := now.Format("2006-01-02")
	endD := time.Date(now.Year(), now.Month()+time.Month(months), now.Day(), 0, 0, 0, 0, time.UTC)
	end := endD.Format("2006-01-02")

	db := reg.store.DB()
	appURL := reg.baseURL
	uidHost := ""
	if u, uerr := url.Parse(appURL); uerr == nil && u.Host != "" {
		uidHost = u.Host
	}

	var events []icsEvent
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, title, status, due_date FROM projects
			 WHERE user_id = ? AND deleted_at IS NULL AND due_date IS NOT NULL AND due_date >= ? AND due_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: ics projects", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, title, status, due string
			if err := rows.Scan(&id, &title, &status, &due); err != nil {
				rows.Close()
				http.Error(w, "localapi: ics projects scan", http.StatusInternalServerError)
				return
			}
			events = append(events, icsEvent{
				uid:         "hibana-project-" + id + "@" + uidHost,
				summary:     title,
				description: "Project — " + status,
				date:        due,
				url:         appURL + "/project.html?id=" + id,
			})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: ics projects walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		// M14: the client tasks (ics-export.ts:128-137) — the ▢/✓ summary
		// glyphs, the "Task in: {project}" description + categories, the
		// PROJECT-page URL (the ICS's own deep-link, not the calendar's).
		// The source query carries NO type filter (ics-export.ts's own
		// shape — the table's only writer is the clients UI, the S100
		// fact); ported verbatim anyway.
		rows, qerr := db.QueryContext(ctx,
			`SELECT t.id, t.project_id, t.title, t.done, t.due_date, p.title AS project_title
			 FROM tasks t JOIN projects p ON p.id = t.project_id
			 WHERE p.user_id = ? AND p.deleted_at IS NULL AND t.due_date IS NOT NULL AND t.due_date >= ? AND t.due_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: ics tasks", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, pid, title, due, projectTitle string
			var done int64
			if err := rows.Scan(&id, &pid, &title, &done, &due, &projectTitle); err != nil {
				rows.Close()
				http.Error(w, "localapi: ics tasks scan", http.StatusInternalServerError)
				return
			}
			glyph := "▢ "
			desc := "Task in: " + projectTitle
			if done == 1 {
				glyph = "✓ "
				desc += " (done)"
			}
			events = append(events, icsEvent{
				uid:         "hibana-task-" + id + "@" + uidHost,
				summary:     glyph + title,
				description: desc,
				categories:  projectTitle,
				date:        due,
				url:         appURL + "/project.html?id=" + pid,
			})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: ics tasks walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, title, done, due_date FROM sadhana_tasks
			 WHERE user_id = ? AND deleted_at IS NULL AND due_date IS NOT NULL AND due_date >= ? AND due_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: ics sadhana", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, title, due string
			var done int64
			if err := rows.Scan(&id, &title, &done, &due); err != nil {
				rows.Close()
				http.Error(w, "localapi: ics sadhana scan", http.StatusInternalServerError)
				return
			}
			summary := title
			if done == 1 {
				summary = "✓ " + title
			}
			events = append(events, icsEvent{
				uid:         "hibana-sadhana-" + id + "@" + uidHost,
				summary:     summary,
				description: "To-do (Sadhana)",
				date:        due,
				url:         appURL + "/to-do-list",
			})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: ics sadhana walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	{
		rows, qerr := db.QueryContext(ctx,
			`SELECT id, kind, title, content, color, sticky, note_date FROM quick_notes
			 WHERE user_id = ? AND deleted_at IS NULL AND note_date IS NOT NULL AND note_date >= ? AND note_date <= ?`,
			user, start, end)
		if qerr != nil {
			http.Error(w, "localapi: ics notes", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var id, kind, title, content, color, noteDate string
			var sticky int64
			if err := rows.Scan(&id, &kind, &title, &content, &color, &sticky, &noteDate); err != nil {
				rows.Close()
				http.Error(w, "localapi: ics notes scan", http.StatusInternalServerError)
				return
			}
			text := squashedNoteTitle(content, title, -1)
			summary := text
			desc := "Day note"
			if sticky == 1 {
				summary = "📌 " + text
				desc = "Sticky note"
			}
			events = append(events, icsEvent{
				uid:         "hibana-note-" + id + "@" + uidHost,
				summary:     summary,
				description: desc,
				date:        noteDate,
				url:         appURL + "/app",
			})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: ics notes walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// The stable order (ics-export.ts:189): date, then summary. The
	// summary tie-break: JS localeCompare (the runtime's default
	// collation) vs the local two-level case-fold twin — equal for the
	// ASCII + Persian families; exotic mixed-case/mixed-script pairs may
	// order differently (the same events, a different byte order —
	// RECON §38.2's recorded boundary).
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].date != events[j].date {
			return events[i].date < events[j].date
		}
		return icsSummaryLess(events[i].summary, events[j].summary)
	})

	body := buildIcsBody(events, time.Now())
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hibana-calendar-`+time.Now().UTC().Format("2006-01-02")+`.ics"`)
	w.Header().Set("X-Hibana-Events", strconv.Itoa(len(events)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// icsSummaryLess is the localeCompare twin: the primary pass compares the
// case-folded strings (ICU's primary weights — 'a' < 'B' folded), the
// tie-break puts uppercase first (ICU's tertiary). Same-script ASCII and
// Persian compare equal to the runtime's default collation; the boundary
// is recorded in the file comment.
func icsSummaryLess(a, b string) bool {
	// M14: the client-task summaries carry the route's own ▢/✓ glyphs
	// (ics-export.ts:132) and the notes' 📌 (:152) — the ICU default
	// collation sorts these SYMBOLS before every letter/digit, so the
	// local twin gains the glyph tier FIRST (the recorded §38.2 boundary
	// was exactly this class: byte-order-only divergence on exotic pairs;
	// with the tier pinned, the glyph-led summaries order identically).
	ka, kb := icsGlyphTier(a), icsGlyphTier(b)
	if ka != kb {
		return ka < kb
	}
	fa, fb := strings.ToLower(a), strings.ToLower(b)
	if fa != fb {
		return fa < fb
	}
	return a < b
}

// icsGlyphTier classifies a summary by its leading glyph: 0 = a symbol-led
// summary (▢ ✓ 📌 — the route's own prefixes), 1 = everything else. Within
// the symbol tier the fold below orders by code point (▢ U+25A2 < ✓ U+2713
// < 📌 U+1F4CC — the ICU default's own order for these three).
func icsGlyphTier(s string) int {
	switch {
	case strings.HasPrefix(s, "▢ "), strings.HasPrefix(s, "✓ "), strings.HasPrefix(s, "📌 "):
		return 0
	}
	return 1
}

// buildIcsBody is buildIcs (ics-export.ts:74-101), VERBATIM: the header
// lines, per-event blocks (skipping an unusable date), the folding, the
// CRLF join + trailing CRLF.
func buildIcsBody(events []icsEvent, now time.Time) string {
	const prodID = "-//Hibana//Personal project manager//EN"
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:" + prodID,
		"CALSCALE:GREGORIAN",
		"X-WR-CALNAME:Hibana",
		"X-WR-TIMEZONE:UTC",
		"METHOD:PUBLISH",
	}
	stamp := now.UTC().Format("20060102T150405Z")
	for _, e := range events {
		dt := icsDateValue(e.date)
		if dt == "" {
			continue
		}
		lines = append(lines, "BEGIN:VEVENT")
		lines = append(lines, "UID:"+e.uid)
		lines = append(lines, "DTSTAMP:"+stamp)
		lines = append(lines, "DTSTART;VALUE=DATE:"+dt)
		lines = append(lines, "SUMMARY:"+icsEscapeText(e.summary))
		if e.description != "" {
			lines = append(lines, "DESCRIPTION:"+icsEscapeText(e.description))
		}
		if e.categories != "" {
			lines = append(lines, "CATEGORIES:"+icsEscapeText(e.categories))
		}
		if e.url != "" {
			lines = append(lines, "URL:"+icsEscapeText(e.url))
		}
		lines = append(lines, "END:VEVENT")
	}
	lines = append(lines, "END:VCALENDAR")
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(icsFoldLine(line))
	}
	b.WriteString("\r\n")
	return b.String()
}

// icsEscapeText is escapeText (ics-export.ts:35-41): backslash, semicolon,
// comma, then CRLF/LF → literal \n.
func icsEscapeText(s string) string {
	r := strings.ReplaceAll(s, "\\", "\\\\")
	r = strings.ReplaceAll(r, ";", "\\;")
	r = strings.ReplaceAll(r, ",", "\\,")
	r = strings.ReplaceAll(r, "\r\n", "\\n")
	r = strings.ReplaceAll(r, "\n", "\\n")
	return r
}

// icsFoldLine is foldLine (ics-export.ts:43-59): UTF-16 code-unit slicing
// at 75 / 74 per continuation — the JS's own units-as-octets
// approximation, byte-for-byte.
func icsFoldLine(line string) string {
	const max = 75
	units := utf16.Encode([]rune(line))
	if len(units) <= max {
		return line
	}
	var b strings.Builder
	b.WriteString(string(utf16.Decode(units[:max])))
	rest := units[max:]
	for len(rest) > 0 {
		n := max - 1
		if n > len(rest) {
			n = len(rest)
		}
		b.WriteString("\r\n ")
		b.WriteString(string(utf16.Decode(rest[:n])))
		rest = rest[n:]
	}
	return b.String()
}

// icsDateValue is toDateValue (ics-export.ts:62-66): 'YYYY-MM-DD' →
// 'YYYYMMDD', ” on a shape miss.
func icsDateValue(iso string) string {
	if m := calDateRe.FindStringSubmatch(iso); m != nil {
		return m[1] + m[2] + m[3]
	}
	return ""
}

// squashedNoteTitle is the notes' title derivation (calendar.ts:102 +
// ics-export.ts:179): (content || title || 'Note'), whitespace squashed,
// capped at cap UTF-16 units (cap < 0 = no cap — the ICS text TRIMs
// instead). The rune-cap follows the qnRunesCapLocal precedent for the
// JS slice's unit boundary.
func squashedNoteTitle(content, title string, cap int) string {
	src := content
	if src == "" {
		src = title
	}
	if src == "" {
		src = "Note"
	}
	squashed := strings.Join(strings.Fields(src), " ")
	if cap >= 0 {
		if runes := []rune(squashed); len(runes) > cap {
			squashed = string(runes[:cap])
		}
	}
	return squashed
}

// isoDayMillis is Date.parse('YYYY-MM-DD') — UTC midnight of the day.
func isoDayMillis(day string) int64 {
	if t, err := time.Parse("2006-01-02", day); err == nil {
		return t.UnixMilli()
	}
	return 0
}
