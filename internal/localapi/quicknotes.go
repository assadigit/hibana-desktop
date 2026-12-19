package localapi

// quicknotes.go — the S22 quick-notes READ endpoints, ported query-for-query
// from the server (the parity source; the samples in docs/desktop/samples/
// notes.json pin the shapes):
//
//   - GET /api/notes               src/routes/quicknotes.ts:87 (the JSON arm —
//     {notes, total}; the htmx widget arm is NOT owned: the #notebook card is
//     the ONLINE dashboard/whiteboard's surface, the S15/S19/S20 htmx-arm law)
//   - GET /api/notes/archive       src/routes/quicknotes.ts:102 (the HTML
//     fragment — its ONLY arm; the fetch-driven archive dialog on the web
//     sends Accept: text/html, no HX-Request; the focus/rename fragment
//     precedent)
//   - GET /api/notes/attach        src/routes/quicknotes.ts:256 (the attach
//     widget fragment — its only arm)
//   - GET /api/notes/attach-picker src/routes/quicknotes.ts:230 (the projects
//     picker fragment — its only arm)
//
// OWNERSHIP (decision 80's frame): the list's JSON arm is owned on a WARM
// mirror (no me-cache needed — the JSON arm carries no ctx fields); the three
// fragments render through the ctx's lang (localeOf) and are owned warm +
// me-cache, exactly the sadhana fragment gates. The archive's zod query
// grammar (offset/limit/anchor/before) is the owned 400 arm on a bad query.

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------- the Lookup arm

// lookupQuickNotes owns the four S22 reads. The path grammar mirrors the
// server's registration set (/archive + /attach + /attach-picker before the
// bare / — the registration-order law).
func (reg *Registry) lookupQuickNotes(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	switch {
	case path == "/api/notes" && r.Method == http.MethodGet:
		if !warm || r.Header.Get("HX-Request") != "" {
			return nil, false // the htmx widget arm is the online dashboard's surface (Lane C)
		}
		return http.HandlerFunc(reg.serveQuickNotesList), true
	case path == "/api/notes/archive" && r.Method == http.MethodGet:
		if r.Header.Get("HX-Request") != "" {
			// The route itself has no isHtmx branch (always the fragment),
			// but the htmx-headed variant is a web-surface call — the
			// sadhana fragment law keeps the gate uniform.
			return nil, false
		}
		return reg.lookupQnFragment(r, reg.serveQuickNotesArchive)
	case path == "/api/notes/attach" && r.Method == http.MethodGet:
		return reg.lookupQnFragment(r, reg.serveQuickNotesAttach)
	case path == "/api/notes/attach-picker" && r.Method == http.MethodGet:
		return reg.lookupQnFragment(r, reg.serveQuickNotesAttachPicker)
	}
	return nil, false
}

// lookupQnFragment gates a ctx-rendering fragment: warm + the me-cache (the
// lang source), the sadhana lookupSdFragment precedent.
func (reg *Registry) lookupQnFragment(r *http.Request, fn http.HandlerFunc) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false
	}
	return http.HandlerFunc(fn), true
}

// ---------------------------------------------------------------- the data layer

// qnWire is one GET /api/notes row: the SELECT * column order (the 0010 DDL
// + the ALTER adds), the samples' pinned shape.
type qnWire struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Content   string  `json:"content"`
	DeletedAt *string `json:"deleted_at"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	ProjectID *string `json:"project_id"`
	SortOrder int64   `json:"sort_order"`
	Color     string  `json:"color"`
	NoteDate  *string `json:"note_date"`
	Sticky    int64   `json:"sticky"`
	Done      int64   `json:"done"`
}

// qnActiveNotes is activeNotes (quicknotes.ts:44): the live notes, newest
// first (sort_order DESC so the highest renders first), capped at 100.
func qnActiveNotes(ctx context.Context, db *sql.DB, user string) ([]qnWire, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, user_id, kind, title, content, deleted_at, created_at, updated_at, project_id, sort_order, color, note_date, sticky, done
		 FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY sort_order DESC, updated_at DESC LIMIT 100`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []qnWire{}
	for rows.Next() {
		var w qnWire
		if err := rows.Scan(&w.ID, &w.UserID, &w.Kind, &w.Title, &w.Content, &w.DeletedAt,
			&w.CreatedAt, &w.UpdatedAt, &w.ProjectID, &w.SortOrder, &w.Color, &w.NoteDate, &w.Sticky, &w.Done); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// qnCountNotes is countNotes (quicknotes.ts:71): the true live total.
func qnCountNotes(ctx context.Context, db *sql.DB, user string) (int, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL`, user).Scan(&n)
	return n, err
}

// qnScanRow fills a fragment row (the archive's SELECT list). The NULLable
// columns (project_id, note_date) scan into NullStrings — a NULL note_date
// must never 500 the archive (the first battery run's find).
func qnScanRow(sc interface{ Scan(...any) error }) (qnRow, error) {
	var n qnRow
	var projectID, noteDate sql.NullString
	if err := sc.Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &projectID, &n.Color, &n.Done, &noteDate, &n.UpdatedAt); err != nil {
		return n, err
	}
	if projectID.Valid {
		n.ProjectID = projectID.String
	}
	if noteDate.Valid {
		n.NoteDate = noteDate.String
	}
	return n, nil
}

// qnAttachedTitles is attachedTitles (quicknotes-helpers.ts:361): the
// user's live project titles for the attached chips — chunked (the 99-param
// cap, AP-20); orphans render as unattached.
func qnAttachedTitles(ctx context.Context, db *sql.DB, user string, notes []qnRow) (map[string]string, error) {
	seen := map[string]bool{}
	var ids []string
	for i := range notes {
		if notes[i].ProjectID != "" && !seen[notes[i].ProjectID] {
			seen[notes[i].ProjectID] = true
			ids = append(ids, notes[i].ProjectID)
		}
	}
	out := map[string]string{}
	for len(ids) > 0 {
		chunk := ids
		if len(chunk) > 99 {
			chunk = ids[:99]
		}
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")
		args := make([]any, 0, len(chunk)+1)
		args = append(args, user)
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := db.QueryContext(ctx,
			`SELECT id, title FROM projects WHERE user_id = ? AND deleted_at IS NULL AND id IN (`+placeholders+`)`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id, title string
			if err := rows.Scan(&id, &title); err != nil {
				rows.Close()
				return nil, err
			}
			out[id] = title
		}
		rows.Close()
		ids = ids[len(chunk):]
	}
	return out, nil
}

// ---------------------------------------------------------------- the list JSON

// serveQuickNotesList is the JSON arm of GET /api/notes (quicknotes.ts:87-95):
// the capped list + the true total, the etag-wrapped 200.
func (reg *Registry) serveQuickNotesList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	notes, err := qnActiveNotes(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: quick notes list", http.StatusInternalServerError)
		return
	}
	total, err := qnCountNotes(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: quick notes count", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	b.WriteString(`{"notes":`)
	if len(notes) == 0 {
		b.WriteString("[]")
	} else {
		b.WriteString("[")
		for i := range notes {
			if i > 0 {
				b.WriteString(",")
			}
			n := notes[i]
			b.WriteString(`{"id":` + jsonStr(n.ID) +
				`,"user_id":` + jsonStr(n.UserID) +
				`,"kind":` + jsonStr(n.Kind) +
				`,"title":` + jsonStr(n.Title) +
				`,"content":` + jsonStr(n.Content) +
				`,"deleted_at":` + qnJSONPtr(n.DeletedAt) +
				`,"created_at":` + jsonStr(n.CreatedAt) +
				`,"updated_at":` + jsonStr(n.UpdatedAt) +
				`,"project_id":` + qnJSONPtr(n.ProjectID) +
				`,"sort_order":` + strconv.FormatInt(n.SortOrder, 10) +
				`,"color":` + jsonStr(n.Color) +
				`,"note_date":` + qnJSONPtr(n.NoteDate) +
				`,"sticky":` + strconv.FormatInt(n.Sticky, 10) +
				`,"done":` + strconv.FormatInt(n.Done, 10) +
				`}`)
		}
		b.WriteString("]")
	}
	b.WriteString(`,"total":` + strconv.Itoa(total) + `}`)
	serveJSON(w, b.String())
}

// qnJSONPtr renders a nullable column as JSON null or the quoted value.
func qnJSONPtr(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case *string:
		if t == nil {
			return "null"
		}
		return jsonStr(*t)
	}
	return "null"
}

// ---------------------------------------------------------------- the archive

// qnArchiveQuery is archiveQuerySchema's parsed form.
type qnArchiveQuery struct {
	offset int
	limit  int
	anchor string
	before string
}

// parseQnArchiveQuery is archiveQuerySchema (quicknotes-helpers.ts:80):
// coerced ints with hard bounds, an optional uuid anchor, an optional ISO
// datetime (offset allowed) for the jump-to-date.
func parseQnArchiveQuery(q url.Values) (qnArchiveQuery, bool) {
	var out qnArchiveQuery
	// offset: coerce, int, 0..100000, default 0.
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 100000 {
			return out, false
		}
		out.offset = n
	}
	// limit: coerce, int, 1..100, default 60.
	out.limit = 60
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return out, false
		}
		out.limit = n
	}
	if v := q.Get("anchor"); v != "" {
		if !uuidOK(v) {
			return out, false
		}
		out.anchor = v
	}
	if v := q.Get("before"); v != "" {
		if !qnISODateTime(v) {
			return out, false
		}
		out.before = v
	}
	return out, true
}

// qnISODateTime is zod's .datetime({ offset: true }) shape: an ISO 8601
// timestamp with an optional ±HH:MM offset or Z, seconds optional, fractional
// seconds allowed. The subsequent new Date() parse + the year bounds run in
// the handler.
func qnISODateTime(s string) bool {
	// date part: YYYY-MM-DD
	if len(s) < 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i := 0; i < 10; i++ {
		if i == 4 || i == 7 {
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	if len(s) == 10 {
		return false // a bare date is not a datetime for zod
	}
	if s[10] != 'T' && s[10] != 't' {
		return false
	}
	rest := s[11:]
	// time: HH:mm[:ss[.fff]] — accept the zod grammar loosely, the Date()
	// twin below rejects the rest.
	if len(rest) < 5 {
		return false
	}
	// the offset: Z or ±HH:MM at the tail (mandatory for .datetime()? zod
	// REQUIRES an offset when offset:true — a bare local time is rejected).
	if !strings.HasSuffix(rest, "Z") && !strings.HasSuffix(rest, "z") {
		if len(rest) < 6 {
			return false
		}
		tail := rest[len(rest)-6:]
		if !strings.HasPrefix(tail, "+") && !strings.HasPrefix(tail, "-") {
			return false
		}
		if tail[3] != ':' {
			return false
		}
		for i, c := range []byte(tail) {
			if i == 0 || i == 3 {
				continue
			}
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

// qnJSDateParse is the new Date(before) twin: the same parse the route runs
// after the zod pass (an ISO timestamp with a Z or ±HH:MM offset).
func qnJSDateParse(s string) (time.Time, bool) {
	v := strings.Replace(s, "z", "Z", 1)
	v = strings.Replace(v, "t", "T", 1)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05.999999999Z07:00", "2006-01-02T15:04Z07:00", "2006-01-02T15:04:05Z07:00"} {
		if parsed, err := time.Parse(layout, v); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// serveQuickNotesArchive is GET /api/notes/archive (quicknotes.ts:102-166):
// the paginated archive fragment — every quick note ever captured — with the
// anchored-window + jump-to-date arms.
func (reg *Registry) serveQuickNotesArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q, ok := parseQnArchiveQuery(r.URL.Query())
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, uok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !uok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	total, err := qnCountNotes(ctx, db, user)
	if err != nil {
		http.Error(w, "localapi: quick notes archive count", http.StatusInternalServerError)
		return
	}

	offset := q.offset
	anchoredID := ""
	land := ""
	if q.anchor != "" {
		// The anchor's position (0 = newest) → a window starting
		// max(0, p - limit/2) so the anchor lands mid-list; a deleted or
		// foreign anchor falls back to offset 0.
		pos, err := qnNotePos(ctx, db, user, q.anchor)
		if err != nil {
			http.Error(w, "localapi: quick notes archive anchor", http.StatusInternalServerError)
			return
		}
		if pos >= 0 {
			anchoredID = q.anchor
			offset = pos - q.limit/2
			if offset < 0 {
				offset = 0
			}
		} else {
			offset = 0
		}
	} else if q.before != "" {
		// Jump-to-date: the newest note at-or-before the timestamp; no note
		// that old → the OLDEST note + the before-fallback land marker.
		pt, pok := qnJSDateParse(q.before)
		if !pok {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		year := pt.Year()
		if year < 2000 || year > 2100 {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		at := pt.UTC().Format("2006-01-02T15:04:05.000Z")
		hitID, err := qnNoteAtOrBefore(ctx, db, user, at)
		if err != nil {
			http.Error(w, "localapi: quick notes archive before", http.StatusInternalServerError)
			return
		}
		if hitID == "" {
			hitID, err = qnOldestNote(ctx, db, user)
			if err != nil {
				http.Error(w, "localapi: quick notes archive oldest", http.StatusInternalServerError)
				return
			}
			land = "before-fallback"
		} else {
			land = "before"
		}
		if hitID != "" {
			anchoredID = hitID
			pos, err := qnNotePos(ctx, db, user, anchoredID)
			if err != nil {
				http.Error(w, "localapi: quick notes archive before pos", http.StatusInternalServerError)
				return
			}
			offset = 0
			if pos >= 0 {
				offset = pos - q.limit/2
				if offset < 0 {
					offset = 0
				}
			}
		}
	}

	rows, err := db.QueryContext(ctx,
		`SELECT id, kind, title, content, project_id, color, done, note_date, updated_at
		 FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY sort_order DESC, updated_at DESC LIMIT ? OFFSET ?`, user, q.limit, offset)
	if err != nil {
		http.Error(w, "localapi: quick notes archive", http.StatusInternalServerError)
		return
	}
	var notes []qnRow
	for rows.Next() {
		n, serr := qnScanRow(rows)
		if serr != nil {
			rows.Close()
			http.Error(w, "localapi: quick notes archive scan: "+serr.Error(), http.StatusInternalServerError)
			return
		}
		notes = append(notes, n)
	}
	rows.Close()
	titles, err := qnAttachedTitles(ctx, db, user, notes)
	if err != nil {
		http.Error(w, "localapi: quick notes archive titles", http.StatusInternalServerError)
		return
	}
	serveHTML(w, qnArchiveHTML(notes, bctx.lang, titles, total, offset, q.limit, anchoredID, land))
}

// qnNotePos is the anchored-window position query (quicknotes.ts:122): the
// note's 0-based position in the DESC order, -1 when absent.
func qnNotePos(ctx context.Context, db *sql.DB, user, id string) (int, error) {
	var pos int
	err := db.QueryRowContext(ctx,
		`SELECT pos FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY sort_order DESC, updated_at DESC) AS pos
		 FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL) WHERE id = ?`, user, id).Scan(&pos)
	if err == sql.ErrNoRows {
		return -1, nil
	}
	if err != nil {
		return -1, err
	}
	return pos, nil
}

// qnNoteAtOrBefore is the jump-to-date hit (quicknotes.ts:138): the newest
// note at-or-before the timestamp.
func qnNoteAtOrBefore(ctx context.Context, db *sql.DB, user, at string) (string, error) {
	var id string
	err := db.QueryRowContext(ctx,
		`SELECT id FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL AND updated_at <= ?
		 ORDER BY sort_order DESC, updated_at DESC LIMIT 1`, user, at).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

// qnOldestNote is the before-fallback's target (quicknotes.ts:143).
func qnOldestNote(ctx context.Context, db *sql.DB, user string) (string, error) {
	var id string
	err := db.QueryRowContext(ctx,
		`SELECT id FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY sort_order ASC, updated_at ASC LIMIT 1`, user).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

// ---------------------------------------------------------------- the attach pair

// serveQuickNotesAttach is GET /api/notes/attach (quicknotes.ts:256): the
// attach widget fragment alone (the chip or the paperclip button) — used to
// cancel out of the picker.
func (reg *Registry) serveQuickNotesAttach(w http.ResponseWriter, r *http.Request) {
	reg.serveQuickNotesAttachArm(w, r, false)
}

// serveQuickNotesAttachPicker is GET /api/notes/attach-picker
// (quicknotes.ts:230): the user's live projects as one-tap attach buttons.
func (reg *Registry) serveQuickNotesAttachPicker(w http.ResponseWriter, r *http.Request) {
	reg.serveQuickNotesAttachArm(w, r, true)
}

func (reg *Registry) serveQuickNotesAttachArm(w http.ResponseWriter, r *http.Request, picker bool) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	noteID := r.URL.Query().Get("note_id")
	var n qnRow
	var attachProject, attachNoteDate sql.NullString
	err = db.QueryRowContext(ctx,
		`SELECT id, kind, title, content, project_id, color, done, note_date, updated_at
		 FROM quick_notes WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, noteID, user).
		Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &attachProject, &n.Color, &n.Done, &attachNoteDate, &n.UpdatedAt)
	if attachProject.Valid {
		n.ProjectID = attachProject.String
	}
	if attachNoteDate.Valid {
		n.NoteDate = attachNoteDate.String
	}
	if err == sql.ErrNoRows {
		errJSON(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		http.Error(w, "localapi: quick notes attach", http.StatusInternalServerError)
		return
	}
	// M35 (the 0040 close, the M34 consumption): both fragments are
	// FACE-AWARE — a flagged request (?dashboard=1 + the optional mode echo,
	// exactly the web's own query reads at quicknotes.ts:245-250) renders the
	// picker's option buttons' hx-patch + the cancel's hx-get with the echo,
	// and the attach widget's own detach/paperclip URLs with the flag, so the
	// compact face's attach + cancel + detach arms re-render the COMPACT
	// widget (the two-faces law; the unflagged renders keep the historical
	// bytes).
	echoParts := []string{}
	if r.URL.Query().Get("dashboard") == "1" {
		echoParts = append(echoParts, "dashboard=1")
	}
	if m := r.URL.Query().Get("mode"); m == "list" || m == "note" {
		echoParts = append(echoParts, "mode="+m)
	}
	echo := ""
	echoAmp := ""
	if len(echoParts) > 0 {
		echo = "?" + strings.Join(echoParts, "&")
		echoAmp = "&" + strings.Join(echoParts, "&")
	}
	if !picker {
		titles, err := qnAttachedTitles(ctx, db, user, []qnRow{n})
		if err != nil {
			http.Error(w, "localapi: quick notes attach titles", http.StatusInternalServerError)
			return
		}
		serveHTML(w, qnAttachWidgetHTML(&n, titles, bctx.lang, r.URL.Query().Get("dashboard") == "1"))
		return
	}
	projects, err := qnPickerProjects(ctx, db, user)
	if err != nil {
		http.Error(w, "localapi: quick notes attach picker", http.StatusInternalServerError)
		return
	}
	serveHTML(w, qnAttachPickerHTML(n.ID, projects, bctx.lang, echo, echoAmp))
}

// qnPickerProjects is the picker's project list (quicknotes.ts:234): the 40
// most recently touched live projects.
func qnPickerProjects(ctx context.Context, db *sql.DB, user string) ([]qnProjectRef, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, title FROM projects WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY updated_at DESC LIMIT 40`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []qnProjectRef
	for rows.Next() {
		var p qnProjectRef
		if err := rows.Scan(&p.ID, &p.Title); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
