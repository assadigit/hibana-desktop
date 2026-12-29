package localapi

// quicknotes_widget.go — M9b (decision 141's own round: the dashboard page
// is NOW a bundled page, so the S15 law flips — the #notebook widget's
// dashboard-flagged htmx arms become the BUNDLED page's own surface and
// own at Lane B).
//
// The discriminator (the web's own app.js design, public/js/app.js:1347-1354
// notesWidgetUrl): every client-side re-GET of the widget asks for the face
// it is inside — the dashboard's #notebook.notebook-dash-wrap sets
// ?dashboard=1, the whiteboard's full card never does. The composer's
// hx-post carries the flag from the dashboard's own markup
// (hx-post="/api/notes?dashboard=1"). So the FLAGGED htmx arms are the
// bundled page's own surface:
//
//   - GET  /api/notes?dashboard=1 + HX-Request   quicknotes.ts:87-94
//   - POST /api/notes?dashboard=1 + HX-Request     quicknotes.ts:171-208
//     (the composer create — the widget re-render, 201/200 on replay)
//   - PATCH /api/notes/:id?dashboard=1 + HX-Request quicknotes.ts:210-226
//     (the route's own flagged arm)
//   - POST /api/notes/list/:id?dashboard=1 + HX-Request quicknotes.ts:282-307
//     (M36/S2 — the append's Lane B arm: the web's notesComposeUrl() carry;
//     the composer's + in list mode APPENDS to the last existing list
//     through the FLAGGED URL now, so the arm owns here — the S16 core write
//     + the compact re-render with the ?mode= preference)
//
// THE 0040 CLOSE (M35/S2 — the web's M34 round consumed through the
// re-pin): the widget's DETACH + the attach picker's option buttons now
// render FLAGGED calls on the compact face (the web's face-aware URLs at
// the pin — quicknotes-helpers.ts:396 + quicknotes.ts:239-258, the
// register's row-13 declined arms CLOSED), so the flagged arms own here at
// Lane B: PATCH /api/notes/:id?dashboard=1 + HX-Request answers OFFLINE
// (the detach's htmx form body 'project_id=null' bridges through
// parseQnPatch's null-string arm — the web's schema preprocess twin,
// quicknotes_write.go). The UNFLAGGED shape stays the WHITEBOARD's whole
// surface (a gateway page — its calls keep riding Lane C; a request shape
// cannot tell the two faces apart, and the unflagged renders keep the
// historical bytes exactly).
//
// OWNERSHIP GATE: HX-Request + dashboard=1 + warm mirror + the me-cache
// (the lang source). The JSON arms (no HX-Request) stay S22's owned reads
// and writes (quicknotes.go + quicknotes_write.go).

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"hibana/desktop/internal/store"
)

// lookupNotebookWidget owns the #notebook widget's dashboard-flagged htmx
// arms — the bundled page's own composer + re-render family.
func (reg *Registry) lookupNotebookWidget(r *http.Request, path string) (http.Handler, bool) {
	if r.Header.Get("HX-Request") == "" || r.URL.Query().Get("dashboard") != "1" {
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 cold passthrough
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false // the widget render needs the me cache's lang
	}
	switch {
	case path == "/api/notes" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveNotebookWidgetGet), true
	case path == "/api/notes" && r.Method == http.MethodPost:
		return http.HandlerFunc(reg.serveNotebookWidgetCreate), true
	case strings.HasPrefix(path, "/api/notes/list/") && r.Method == http.MethodPost:
		// M36/S2: the flagged append (quicknotes.ts:282-307's isHtmx arm) — the
		// list-add's Lane B flip. The registration order owns the precedence:
		// this lookup answers BEFORE lookupQuickNotesWrites' bare POST arm, and
		// the flagged gate above filters everything unflagged away (the whiteboard
		// pane's unflagged family keeps Lane C).
		id := strings.TrimPrefix(path, "/api/notes/list/")
		if id == "" || strings.Contains(id, "/") {
			return nil, false
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveNotebookWidgetItemAdd(w, r, id)
		}), true
	case strings.HasPrefix(path, "/api/notes/") && r.Method == http.MethodPatch:
		id := strings.TrimPrefix(path, "/api/notes/")
		if id == "" || strings.Contains(id, "/") {
			return nil, false // the /list/:itemId arms carry a second slash (Lane C)
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveNotebookWidgetPatch(w, r, id)
		}), true
	}
	return nil, false
}

// qnWidgetNotes is activeNotes (quicknotes-cores.ts:1): the live rows,
// newest first (sort_order DESC, updated_at DESC — the P1.2 order). The
// dashboard render caps at 20 (P5.1 F-M1) — the cap rides the renderer.
func (reg *Registry) qnWidgetNotes(ctx context.Context, user string) []qnRow {
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, kind, title, content, project_id, note_date, color, done, created_at, updated_at
         FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL
         ORDER BY sort_order DESC, updated_at DESC LIMIT 20`, user)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []qnRow
	for rows.Next() {
		var n qnRow
		var projectID, noteDate *string
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &projectID, &noteDate, &n.Color, &n.Done, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil
		}
		if projectID != nil {
			n.ProjectID = *projectID
		}
		if noteDate != nil {
			n.NoteDate = *noteDate
		}
		out = append(out, n)
	}
	return out
}

// qnCountNotes is countNotes (quicknotes.ts:64): the true total — the
// "View all (N)" affordance's own feed.
func (reg *Registry) qnCountNotes(ctx context.Context, user string) int {
	var n int
	if err := reg.store.DB().QueryRowContext(ctx,
		`SELECT COUNT(*) AS n FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL`, user).Scan(&n); err != nil {
		return 0
	}
	return n
}

// qnAttachedTitles is attachedTitles (quicknotes-helpers.ts:361): the
// project titles the attached chips read — orphans render unattached.
func (reg *Registry) qnAttachedTitles(ctx context.Context, user string, notes []qnRow) map[string]string {
	seen := map[string]bool{}
	var ids []string
	for _, n := range notes {
		if n.ProjectID != "" && !seen[n.ProjectID] {
			seen[n.ProjectID] = true
			ids = append(ids, n.ProjectID)
		}
	}
	titles := map[string]string{}
	if len(ids) == 0 {
		return titles
	}
	ph := placeholders(len(ids))
	args := make([]any, 0, len(ids)+1)
	args = append(args, user)
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title FROM projects WHERE user_id = ? AND deleted_at IS NULL AND id IN (`+ph+`)`, args...)
	if err != nil {
		return titles
	}
	defer rows.Close()
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			break
		}
		titles[id] = title
	}
	return titles
}

// serveNotebookWidgetGet answers GET /api/notes?dashboard=1 with the
// compact widget fragment (quicknotes.ts:87-94's isHtmx arm; the ?mode=
// composer preference rides the query — app.js's notesWidgetUrl sends it).
func (reg *Registry) serveNotebookWidgetGet(w http.ResponseWriter, r *http.Request) {
	reg.qnWidgetRender(w, r, qnComposerMode(r), http.StatusOK)
}

// serveNotebookWidgetCreate answers POST /api/notes?dashboard=1 with the
// widget re-render (quicknotes.ts:171-208's isHtmx arm): the create rides
// the S22 core (the same validation + the same error shapes) then
// re-renders; a replay answers 200 (the fresh create's 201). The composer
// posts FORM-ENCODED (the web's jsonBody accepts both shapes — the form
// parser below mirrors that contract).
func (reg *Registry) serveNotebookWidgetCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	m, ok := qnReadBody(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	in, ok := parseQnCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, uok := reg.sdUser(r)
	if !uok {
		notFound(w)
		return
	}
	now := sdNow()
	res, err := reg.store.CreateQuickNote(ctx, user, in, mintClientID, now)
	if err != nil {
		http.Error(w, "localapi: notebook widget create", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	// the composer keeps the mode that just created the note (body.kind).
	mode := in.Kind
	reg.qnWidgetRender(w, r, mode, http.StatusCreated)
}

// serveNotebookWidgetPatch answers PATCH /api/notes/:id?dashboard=1 with
// the widget re-render (quicknotes.ts:210-226's isHtmx arm): the write
// rides the S22 core then re-renders with the ?mode= preference.
func (reg *Registry) serveNotebookWidgetPatch(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	m, ok := qnReadBody(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	in, ok := parseQnPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, uok := reg.sdUser(r)
	if !uok {
		notFound(w)
		return
	}
	now := sdNow()
	res, err := reg.store.PatchQuickNote(ctx, user, id, in, now)
	if err != nil {
		http.Error(w, "localapi: notebook widget patch", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	reg.qnWidgetRender(w, r, qnComposerMode(r), http.StatusOK)
}

// serveNotebookWidgetItemAdd answers POST /api/notes/list/:id?dashboard=1
// with the widget re-render (quicknotes.ts:282-307's isHtmx arm — M36/S2:
// the web's notesComposeUrl() carry, the append's Lane C->B flip): the append
// rides the S16 core (the item split + the content restatement + the
// overlay-aware enqueue — the queued-create window folds the whole content
// patch) then re-renders with the ?mode= preference (the composer keeps its
// list mode through the swap). The composer posts form-encoded
// (qnReadBody's string-map arm — the web's jsonBody twin).
func (reg *Registry) serveNotebookWidgetItemAdd(w http.ResponseWriter, r *http.Request, noteID string) {
	ctx := r.Context()
	m, ok := qnReadBody(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var text string
	if raw, present := m["text"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || len(*s) < 1 || store.JSUtf16Len(*s) > 20000 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		text = *s
	} else {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, uok := reg.sdUser(r)
	if !uok {
		notFound(w)
		return
	}
	now := sdNow()
	res, err := reg.store.AddQuickNoteItem(ctx, user, noteID, text, mintClientID, now)
	if err != nil {
		http.Error(w, "localapi: notebook widget item add", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	reg.qnWidgetRender(w, r, qnComposerMode(r), http.StatusOK)
}

// qnWidgetRender is the widget() helper (quicknotes.ts:69-73): the notes +
// the titles + the count, rendered in the dashboard variant with the given
// composer mode + status.
func (reg *Registry) qnWidgetRender(w http.ResponseWriter, r *http.Request, mode string, status int) {
	ctx := r.Context()
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	bctx, okCtx := reg.loadSadhanaCtx(ctx)
	if !okCtx {
		notFound(w)
		return
	}
	notes := reg.qnWidgetNotes(ctx, user)
	titles := reg.qnAttachedTitles(ctx, user, notes)
	total := reg.qnCountNotes(ctx, user)
	fam := reg.notebookFamily(ctx, user)
	body := notebookDashHTML(notes, bctx.lang, mode, titles, total, fam.prefs, fam.links, fam.visible)
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// qnReadBody is the web's jsonBody contract for the widget arms: JSON when
// the content type says so, else the form-encoded body as a string map
// (the composer posts form fields — kind/dashboard/content).
func qnReadBody(r *http.Request) (map[string]json.RawMessage, bool) {
	ct := r.Header.Get("Content-Type")
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(body) > maxWriteBody || len(body) == 0 {
		return nil, false
	}
	if strings.Contains(ct, "application/json") {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
			return nil, false
		}
		return obj, true
	}
	// form-encoded → the string map (jsonBody's Object.entries(form) arm).
	vals, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, false
	}
	obj := map[string]json.RawMessage{}
	for k, v := range vals {
		if len(v) == 0 {
			continue
		}
		b, err := json.Marshal(v[0])
		if err != nil {
			return nil, false
		}
		obj[k] = b
	}
	if len(obj) == 0 {
		return nil, false
	}
	return obj, true
}

// qnComposerMode is composerMode (quicknotes.ts:78-81): the ?mode= query's
// note/list preference ("" when absent).
func qnComposerMode(r *http.Request) string {
	m := r.URL.Query().Get("mode")
	if m == "list" || m == "note" {
		return m
	}
	return ""
}
