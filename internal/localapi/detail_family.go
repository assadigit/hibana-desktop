package localapi

// detail_family.go — M22b (the mirror-v12 round's desktop half, part 2):
// the project-detail family's remaining Lane B routes — the LINKS family's
// htmx arms (linksHtml + the POST's 201 fragment + the DELETE's re-render +
// the PATCH's toast), the HURDLES family (core/hurdles.ts route-for-route),
// the BACKLOG plan-doc family (devboard/misc.ts:85-140), the NOTE POST
// (index.ts:1030 — the projects PATCH family's own arm, the ProjectNote
// core), and the LOGO family (index.ts:1043-1120 — the PUT through the
// media queue [the banner-PUT class], the DELETE row write, the file GET
// through the cache lane).
//
// THE HTMX LAW (the S10 law lifted with the embed): every route here owns
// BOTH arms — the JSON arm and the htmx fragment/toast arm — exactly the
// server's own branching (isHtmx); a warm mirror is the gate, the me-cache
// renders the fragments.
//
// THE NON-IDEMPOTENT CREATES (hurdles + backlog docs — the S13 doctrine
// adapted for delta families): the server mints its own ids on these two
// routes (the payload's id is accepted by the schema but ignored), so the
// offline create keeps the CLIENT id in the mirror + the op; the drain's
// 2xx SWEEPS the client-born row (sync/outbox.go's sweepClientBorn) and the
// pull lands the server's canonical row — the sub-second window inside the
// same sync round. The kill-after-commit replay risk (a transport-unknown
// first attempt that actually landed) is the recorded honest window of the
// class WITHOUT the server's 409 guard: a duplicate row can land server-side
// (visible + user-deletable, never silent data loss).

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"hibana/desktop/internal/store"
)

// lookupDetailFamily owns the family's routes after the detail/links
// lookups' JSON arms: the hurdles family, the backlog family, the note POST,
// and the logo family. Called from Lookup's chain after lookupLinks.
func (reg *Registry) lookupDetailFamily(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if !warm {
		return nil, false
	}
	isHtmx := r.Header.Get("HX-Request") != ""

	// ---- the hurdles family (core/hurdles.ts) ----
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/hurdles") {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/hurdles")
		if pid != "" && !strings.Contains(pid, "/") {
			if r.Method == http.MethodGet {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveHurdlesList(w, r, pid) }), true
			}
			if r.Method == http.MethodPost {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveHurdlesCreate(w, r, pid) }), true
			}
		}
	}
	if strings.HasSuffix(path, "/hurdles/reorder") && r.Method == http.MethodPost {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/hurdles/reorder")
		if strings.HasPrefix(path, "/api/projects/") && pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveHurdlesReorder(w, r, pid) }), true
		}
	}
	if strings.HasPrefix(path, "/api/hurdles/") {
		id := strings.TrimPrefix(path, "/api/hurdles/")
		if id != "" && !strings.Contains(id, "/") {
			switch r.Method {
			case http.MethodPatch:
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveHurdlePatch(w, r, id) }), true
			case http.MethodDelete:
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveHurdleDelete(w, r, id) }), true
			}
		}
	}

	// ---- the backlog plan-doc family (devboard/misc.ts) ----
	if path == "/api/backlog/docs" || strings.HasPrefix(path, "/api/backlog/docs/") {
		if !isHtmx { // the routes are JSON-only on the server
			if path == "/api/backlog/docs" && r.Method == http.MethodPatch {
				return nil, false
			}
			if strings.HasPrefix(path, "/api/backlog/docs/") {
				id := strings.TrimPrefix(path, "/api/backlog/docs/")
				if id != "" && !strings.Contains(id, "/") {
					switch r.Method {
					case http.MethodPatch:
						return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBacklogDocPatch(w, r, id) }), true
					case http.MethodDelete:
						return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBacklogDocDelete(w, r, id) }), true
					}
				}
			}
		}
	}
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/backlog") && r.Method == http.MethodGet {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/backlog")
		if pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBacklogGet(w, r, pid) }), true
		}
	}
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/backlog/docs") && r.Method == http.MethodPost {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/backlog/docs")
		if pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBacklogDocCreate(w, r, pid) }), true
		}
	}

	// ---- the note POST (index.ts:1030) ----
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/note") && r.Method == http.MethodPost {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/note")
		if pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectNotePost(w, r, pid) }), true
		}
	}

	// ---- the check-in POST (index.ts:1047, the P&T pack's Session 3 twin) ----
	// The dedicated project page's own ENTRY fires this exactly once per page
	// load (the island project-page.js's afterSwap once-guard) — the fetch is
	// a NATIVE same-origin POST through the router (the S17b law; project-page.js
	// carries ZERO seam patches), so on a WARM mirror this arm owns it: the local
	// stamp + the outbox op; a cold mirror falls through to the live server
	// exactly like every other write family.
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/check-in") && r.Method == http.MethodPost {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/check-in")
		if pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectCheckInPost(w, r, pid) }), true
		}
	}

	// ---- the logo family (index.ts:1043-1120) ----
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/logo") {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/logo")
		if pid != "" && !strings.Contains(pid, "/") {
			switch r.Method {
			case http.MethodPut:
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveLogoPut(w, r, pid) }), true
			case http.MethodDelete:
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveLogoDelete(w, r, pid) }), true
			}
		}
	}
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/logo/file") && r.Method == http.MethodGet {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/logo/file")
		if pid != "" && !strings.Contains(pid, "/") {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveLogoFile(w, r, pid) }), true
		}
	}
	return nil, false
}

// ---- the hurdles -----------------------------------------------------------

// hurdleRow is one hurdles row (the fragment + the JSON arm's shape).
type hurdleRow struct {
	ID        string  `json:"id"`
	ProjectID string  `json:"project_id"`
	Text      string  `json:"text"`
	Status    string  `json:"status"`
	SortOrder int64   `json:"sort_order"`
	CreatedAt string  `json:"created_at"`
	SolvedAt  *string `json:"solved_at"`
	UpdatedAt *string `json:"updated_at"`
}

// hurdlesHTML is core/hurdles.ts:21 linksHtml's hurdle twin — the list
// fragment (the toggle button's hx-patch + the edit + the delete).
func hurdlesHTML(hurdles []hurdleRow, lang string) string {
	if len(hurdles) == 0 {
		return `<li class="muted">` + t(lang, "No hurdles — add the first one below.", "هنوز هیچ مانعی نیست — اولین مورد را از پایین اضافه کن.") + `</li>`
	}
	var b strings.Builder
	for _, h := range hurdles {
		doneCls := ""
		toggleIcon := icon("unchecked")
		next := "solved"
		if h.Status == "solved" {
			doneCls = " done"
			toggleIcon = icon("check")
			next = "open"
		}
		b.WriteString(`<li class="hurdle ` + doneCls + `" id="hurdle-` + h.ID + `" draggable="true" data-hurdle-id="` + h.ID + `">
        <button class="ghost toggle" hx-patch="/api/hurdles/` + h.ID + `" hx-vals='{"status":"` + next + `"}' hx-target="#hurdles" hx-swap="innerHTML" aria-label="` + t(lang, "toggle", "تغییر وضعیت") + `">` + toggleIcon + `</button>
        <span class="hurdle-text">` + esc(h.Text) + `</span>
        <button type="button" class="ghost hurdle-edit" data-hurdle-edit="` + h.ID + `" aria-label="` + t(lang, "Edit hurdle", "ویرایش مانع") + `" title="` + t(lang, "Edit hurdle", "ویرایش مانع") + `">` + icon("pencil") + `</button>
        <button class="ghost danger" hx-delete="/api/hurdles/` + h.ID + `" hx-target="#hurdles" hx-swap="innerHTML" aria-label="` + t(lang, "delete", "حذف") + `">` + icon("x") + `</button>
      </li>`)
	}
	return b.String()
}

// queryHurdles is the family's own read (ORDER BY sort_order, created_at).
func (reg *Registry) queryHurdles(ctx contextContext, projectID string) ([]hurdleRow, error) {
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, project_id, text, status, sort_order, created_at, solved_at, updated_at
                 FROM hurdles WHERE project_id = ? ORDER BY sort_order, created_at`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []hurdleRow{}
	for rows.Next() {
		var h hurdleRow
		if err := rows.Scan(&h.ID, &h.ProjectID, &h.Text, &h.Status, &h.SortOrder, &h.CreatedAt, &h.SolvedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// contextContext is a doc-alias (the file's own typo guard) — context.Context.
type contextContext = context.Context

// ownedProjectLive is getOwnedProject (index.ts:758): user-scoped + live.
func (reg *Registry) ownedProjectLive(ctx contextContext, user, projectID string) bool {
	var one int
	return reg.store.DB().QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, user).Scan(&one) == nil
}

// serveHurdlesList is GET /api/projects/:projectId/hurdles (hurdles.ts:31):
// {hurdles} or the list fragment.
func (reg *Registry) serveHurdlesList(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	if !reg.ownedProjectLive(r.Context(), user, projectID) {
		notFound(w)
		return
	}
	hurdles, qerr := reg.queryHurdles(r.Context(), projectID)
	if qerr != nil {
		http.Error(w, "localapi: hurdles list", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") != "" {
		serveHTML(w, hurdlesHTML(hurdles, reg.meLang(r.Context())))
		return
	}
	body, merr := marshalJSON(struct {
		Hurdles []hurdleRow `json:"hurdles"`
	}{Hurdles: hurdles})
	if merr != nil {
		http.Error(w, "localapi: hurdles marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// serveHurdlesCreate is POST /api/projects/:projectId/hurdles (hurdles.ts:42).
func (reg *Registry) serveHurdlesCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var body store.HurdleCreateBody
	if raw, present := fields["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.ID = *s
	}
	raw, present := fields["text"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var txt *string
	if err := json.Unmarshal(raw, &txt); err != nil || txt == nil || len(*txt) < 1 || len(*txt) > 5000 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body.Text = *txt

	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	res, err := reg.store.CreateHurdles(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create hurdles", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	// M24 (the S05 §8.2.2 replay arm — the web's hurdleReplayArm, byte-parity
	// with the v0.4.1.76 wire): a landed client id answers the fresh create's
	// own shapes at 200 — the list fragment for htmx, {ok,id,ids,duplicate}
	// for JSON — never a second row, never a 500 on the PK.
	if res.Duplicate {
		if r.Header.Get("HX-Request") != "" {
			hurdles, qerr := reg.queryHurdles(r.Context(), projectID)
			if qerr != nil {
				http.Error(w, "localapi: hurdles re-read", http.StatusInternalServerError)
				return
			}
			serveHTML(w, hurdlesHTML(hurdles, reg.meLang(r.Context())))
			return
		}
		ids, _ := marshalJSON(res.IDs)
		serveWriteJSON(w, writeOK(`{"ok":true,"id":`+quoteJSON(firstID(res.IDs))+`,"ids":`+ids+`,"duplicate":true}`))
		return
	}
	if r.Header.Get("HX-Request") != "" {
		hurdles, qerr := reg.queryHurdles(r.Context(), projectID)
		if qerr != nil {
			http.Error(w, "localapi: hurdles re-read", http.StatusInternalServerError)
			return
		}
		serveHTMLStatus(w, hurdlesHTML(hurdles, reg.meLang(r.Context())), http.StatusCreated)
		return
	}
	ids, _ := marshalJSON(res.IDs)
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + quoteJSON(firstID(res.IDs)) + `,"ids":` + ids + `}`})
}

func firstID(ids []string) string {
	if len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// serveHurdlesReorder is POST /api/projects/:projectId/hurdles/reorder
// (hurdles.ts:83) — {ids: uuid[]} (min 1).
func (reg *Registry) serveHurdlesReorder(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := fields["ids"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var ids []string
	if err := json.Unmarshal(raw, &ids); err != nil || len(ids) < 1 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	for _, id := range ids {
		if !uuidOK(id) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.ReorderHurdles(r.Context(), user, projectID, ids, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: reorder hurdles", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
}

// serveHurdlePatch is PATCH /api/hurdles/:id (hurdles.ts:99).
func (reg *Registry) serveHurdlePatch(w http.ResponseWriter, r *http.Request, hurdleID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var body store.HurdlePatchBody
	if raw, present := fields["text"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || len(*s) < 1 || len(*s) > 500 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Text, body.TextSet = *s, true
	}
	if raw, present := fields["status"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || (*s != "open" && *s != "solved") {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Status, body.StatusSet = *s, true
	}
	// sort_order is accepted by the schema and ignored by the route (its own
	// arms read only status + text); an int-typed value parses and drops.
	if raw, present := fields["sort_order"]; present {
		var n json.Number
		if err := json.Unmarshal(raw, &n); err != nil {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.PatchHurdle(r.Context(), user, hurdleID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch hurdle", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		pid := reg.hurdleProjectID(r.Context(), user, hurdleID)
		if pid == "" {
			notFound(w)
			return
		}
		hurdles, qerr := reg.queryHurdles(r.Context(), pid)
		if qerr != nil {
			http.Error(w, "localapi: hurdles re-read", http.StatusInternalServerError)
			return
		}
		serveHTML(w, hurdlesHTML(hurdles, reg.meLang(r.Context())))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// hurdleProjectID reads the row's owning project (post-patch).
func (reg *Registry) hurdleProjectID(ctx contextContext, user, hurdleID string) string {
	var pid string
	if err := reg.store.DB().QueryRowContext(ctx,
		`SELECT project_id FROM hurdles WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		hurdleID, user).Scan(&pid); err != nil {
		return ""
	}
	return pid
}

// serveHurdleDelete is DELETE /api/hurdles/:id (hurdles.ts:120).
func (reg *Registry) serveHurdleDelete(w http.ResponseWriter, r *http.Request, hurdleID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	pid := reg.hurdleProjectID(r.Context(), user, hurdleID)
	code, err := reg.store.DeleteHurdle(r.Context(), user, hurdleID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete hurdle", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		hurdles := []hurdleRow{}
		if pid != "" {
			var qerr error
			hurdles, qerr = reg.queryHurdles(r.Context(), pid)
			if qerr != nil {
				http.Error(w, "localapi: hurdles re-read", http.StatusInternalServerError)
				return
			}
		}
		serveHTML(w, hurdlesHTML(hurdles, reg.meLang(r.Context())))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// ---- the backlog plan docs ---------------------------------------------------

// serveBacklogGet is GET /api/projects/:projectId/backlog (misc.ts:85):
// loadBacklog's payload over the mirror (the docs + the planned events +
// latestAt + the plans — the revisions feed is the recorded honest
// degradation, the v10 doctrine).
func (reg *Registry) serveBacklogGet(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	if !reg.ownedProjectLive(r.Context(), user, projectID) {
		notFound(w)
		return
	}
	var out backlogPayload
	if err := loadDetailBacklog(r.Context(), reg.store.DB(), projectID, &out); err != nil {
		http.Error(w, "localapi: backlog get", http.StatusInternalServerError)
		return
	}
	body, merr := marshalJSON(out)
	if merr != nil {
		http.Error(w, "localapi: backlog marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// trimTitle is the backlog schemas' own .trim().
func trimTitle(s string) string { return strings.TrimSpace(s) }

// serveBacklogDocCreate is POST /api/projects/:projectId/backlog/docs
// (misc.ts:92) — title 1..200 trimmed, content 0..50000, 201 {ok,id}.
func (reg *Registry) serveBacklogDocCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var body store.BacklogDocBody
	// M24 (the web half v0.4.1.76): the optional uuid id — createBacklogDocSchema
	// gained it; the client id is canonical on the row + the drained payload.
	if raw, present := fields["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.ID = *s
	}
	raw, present := fields["title"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var title *string
	if err := json.Unmarshal(raw, &title); err != nil || title == nil {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	titleStr := trimTitle(*title)
	if len(titleStr) < 1 || len(titleStr) > 200 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body.Title = titleStr
	body.TitleSet = true
	if raw, present := fields["content"]; present {
		var content *string
		if err := json.Unmarshal(raw, &content); err != nil || content == nil || len(*content) > 50000 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Content = *content
		body.ContentSet = true
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	res, err := reg.store.CreateBacklogDoc(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create backlog doc", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	// M24 (the S05 §8.2.2 replay arm, byte-parity with the v0.4.1.76 wire):
	// a landed client id answers the create's SAME body shape at 200 with
	// duplicate:true — never a second doc.
	if res.Duplicate {
		serveWriteJSON(w, writeOK(`{"ok":true,"id":`+quoteJSON(firstID(res.IDs))+`,"duplicate":true}`))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + quoteJSON(firstID(res.IDs)) + `}`})
}

// serveBacklogDocPatch is PATCH /api/backlog/docs/:id (misc.ts:114).
func (reg *Registry) serveBacklogDocPatch(w http.ResponseWriter, r *http.Request, docID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var body store.BacklogDocBody
	if raw, present := fields["title"]; present {
		var title *string
		if err := json.Unmarshal(raw, &title); err != nil || title == nil {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		titleStr := trimTitle(*title)
		if len(titleStr) < 1 || len(titleStr) > 200 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Title = titleStr
		body.TitleSet = true
	}
	if raw, present := fields["content"]; present {
		var content *string
		if err := json.Unmarshal(raw, &content); err != nil || content == nil || len(*content) > 50000 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Content = *content
		body.ContentSet = true
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.PatchBacklogDoc(r.Context(), user, docID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch backlog doc", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
}

// serveBacklogDocDelete is DELETE /api/backlog/docs/:id (misc.ts:135).
func (reg *Registry) serveBacklogDocDelete(w http.ResponseWriter, r *http.Request, docID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteBacklogDoc(r.Context(), user, docID)
	if err != nil {
		http.Error(w, "localapi: delete backlog doc", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
}

// ---- the note POST (index.ts:1030) -------------------------------------------

// serveProjectNotePost is POST /api/projects/:id/note: the ProjectNote core
// (the project.note op exists since S13) + the htmx arm's toast. The
// history-log row is the SERVER's own (the drain ships the POST; the pull
// brings the event — the honest degradation class; the note textarea itself
// reads latest_note, which the core updates locally).
func (reg *Registry) serveProjectNotePost(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := fields["note"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var note *string
	if err := json.Unmarshal(raw, &note); err != nil || note == nil || len(*note) > 5000 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.ProjectNote(r.Context(), user, projectID, *note, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: project note", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		serveHTML(w, toastHTML(t(reg.meLang(r.Context()), "Note saved", "یادداشت ذخیره شد"), reg.meLang(r.Context()), "", "ok"))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// ---- the check-in POST (index.ts:1047, the P&T pack's Session 3 twin) --------

// serveProjectCheckInPost is POST /api/projects/:id/check-in: the ProjectCheckIn
// core (the local stamp + the project.checkin outbox op) + the server's own JSON
// shape byte-exact ({"ok":true,"lastCheckedAt":"…"}). A check-in is NOT a content
// change: updated_at stays untouched (the recents/activity ordering + the sync
// content delta never move), so a project opened offline stays out of the feeds
// exactly like the web's own law. The outbox op drains to the server's own route
// (it re-stamps with its drain-time now — the cloud stays the source of truth;
// the project_checkins whole set converges it back on the next pull).
func (reg *Registry) serveProjectCheckInPost(w http.ResponseWriter, r *http.Request, projectID string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, stamp, err := reg.store.ProjectCheckIn(r.Context(), user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: project check-in", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	reg.notifyWrite()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, `{"ok":true,"lastCheckedAt":`+quoteJSON(stamp)+`}`)
}

// ---- the logo family (index.ts:1043-1120) -------------------------------------

// serveLogoPut is PUT /api/projects/:id/logo — the banner-PUT class: the
// bytes ride the MEDIA QUEUE (the drain PUTs the same base64 body; the
// server pushes to the assets repo + lands logo_path after the pull), the
// instant cache write under logo:<id> paints the very next render.
func (reg *Registry) serveLogoPut(w http.ResponseWriter, r *http.Request, projectID string) {
	body, ok := readJSONObject(r)
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	if !reg.ownedProjectLive(r.Context(), user, projectID) {
		notFound(w)
		return
	}
	dataB64, hasData := rawStringField(body, "dataBase64")
	mimeType, hasMime := rawStringField(body, "mimeType")
	if !hasData || !hasMime {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	_, qerr := reg.store.EnqueueMediaUpload(r.Context(), "logo", projectID,
		`{"dataBase64":`+quoteJSON(dataB64)+`,"mimeType":`+quoteJSON(mimeType)+`}`,
		dataB64, "", store.NowISO())
	if qerr != nil {
		if strings.Contains(qerr.Error(), "invalid_image") || strings.Contains(qerr.Error(), "mime_mismatch") {
			errJSON(w, http.StatusBadRequest, "invalid_image")
			return
		}
		if strings.Contains(qerr.Error(), "media dir not wired") {
			http.Error(w, "localapi: media queue unavailable", http.StatusServiceUnavailable)
			return
		}
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// THE INSTANT CACHE WRITE — the logo's bytes serve from the cache the
	// moment the queue holds them (the placeholder row re-renders from the
	// NULL logo_path until the pull lands the server's own).
	if raw, derr := base64.StdEncoding.DecodeString(dataB64); derr == nil {
		_ = reg.store.PutMediaFile(r.Context(), "logo:"+projectID, mimeType, raw)
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
}

// serveLogoDelete is DELETE /api/projects/:id/logo — the row write +
// project.logo.delete op (the server deletes the GitHub bytes when the op
// drains).
func (reg *Registry) serveLogoDelete(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteProjectLogo(r.Context(), user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete project logo", http.StatusInternalServerError)
		return
	}
	if code == store.WriteNotFound {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
}

// serveLogoFile is GET /api/projects/:id/logo/file (index.ts:1086) — the
// cache lane: the queued bytes when one is pending (the instant render),
// the cached copy otherwise; a miss falls through to the live lane (the
// honest 404 the page's own <img> absorbs).
func (reg *Registry) serveLogoFile(w http.ResponseWriter, r *http.Request, projectID string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	var logoPath *string
	if err := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT logo_path FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, user).Scan(&logoPath); err != nil {
		notFound(w)
		return
	}
	if logoPath == nil || *logoPath == "" {
		if !reg.store.MediaQueueHas(r.Context(), "logo", projectID) {
			notFound(w)
			return
		}
	}
	// M40/S2 (the identity caching law, B3): the WIRE ARM — a logo set on
	// the web (or another device) is no longer a permanent 404 on this
	// desktop (the owner's broken-glyph root cause: this route had NO
	// wire-fill while the avatar + the screenshots already had theirs).
	// The row's CURRENT stored-path basename is the freshness truth — the
	// four-way serve law: a request whose ?v matches serves immutable (the
	// bytes at that path are immutable by construction); a MISMATCH online
	// refetches the current generation (the wire URL carries NO ?v — a
	// fill wants the fresh bytes) and serves it under the NEW version's
	// immutable law; a mismatch OFFLINE serves the cached bytes under the
	// 1h law WITHOUT the immutable claim (never stale-pinned — the old
	// logo beats the broken glyph); a cache miss OFFLINE answers the
	// honest 404.
	currentPath := ""
	if logoPath != nil {
		currentPath = *logoPath
	}
	requested := r.URL.Query().Get("v")
	bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), "logo:"+projectID)
	if err != nil {
		http.Error(w, "localapi: logo file", http.StatusInternalServerError)
		return
	}
	if ok {
		if identityVersionMatch(requested, currentPath) {
			serveMediaBytesImmutable(w, r, bytes, mime)
			return
		}
		// mismatch + online: wire refetch + cache overwrite + the new
		// generation under its own immutable law.
		if reg.mediaFetch != nil {
			if res, ferr := reg.mediaFetch(r.Context(), "/api/projects/"+projectID+"/logo/file"); ferr == nil && res.Status == http.StatusOK {
				_ = reg.store.PutMediaFile(r.Context(), "logo:"+projectID, res.ContentType, res.Body)
				serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
				return
			}
		}
		// mismatch + offline (or the wire's own failure): the cached
		// bytes under today's 1h law.
		serveMediaBytes(w, r, bytes, mime)
		return
	}
	if reg.mediaFetch == nil {
		notFound(w) // miss + offline: the honest 404
		return
	}
	res, ferr := reg.mediaFetch(r.Context(), "/api/projects/"+projectID+"/logo/file")
	if ferr != nil || res.Status != http.StatusOK {
		notFound(w)
		return
	}
	_ = reg.store.PutMediaFile(r.Context(), "logo:"+projectID, res.ContentType, res.Body)
	if identityVersionMatch(requested, currentPath) {
		serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
		return
	}
	serveMediaBytes(w, r, res.Body, res.ContentType)
}

// ---- the small serve helpers ---------------------------------------------------

// serveHTMLStatus is serveHTML with the route's own status (the 201 arm —
// the shared serveHTML lives in sadhana_render.go).
func serveHTMLStatus(w http.ResponseWriter, body string, status int) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
