package localapi

// ovtasks.go — M6 (offline-1to1 Phase 3 Tier 1, spec §3.3 + the audit's G5
// row 23 + PARITY row 268): GET /api/ov-tasks owned at Lane B on a warm
// mirror — the All-tasks view's thin read over ALREADY-MIRRORED families
// (dev_tasks + projects + categories — the board read's own tables).
//
// Parity source (the repo's own file @ the pin b6e32f80):
// src/routes/tasks.ts — the S126 "View all" destination for the overview
// status cards: EVERY open item of one dev-task status across ALL the
// user's active projects, most recently updated first.
//
// THE ARMS (the route's own grammar, tasks.ts:100-121):
//   - the status query is the ONLY input — allowlist OV_STATUSES
//     ('idea','planned','in_progress','bug') or 400 invalid_status
//     (rule 10; absent → 'planned');
//   - the htmx arm (HX-Request) → the localized fragment (ovTasksHtml —
//     the bundled tasks page's OWN surface, the page keeps htmx like
//     sparks.html does), etag-wrapped (W/"<base36 FNV-1a>" + private,
//     no-cache — lib/http.ts etag());
//   - the plain arm → the JSON {status, tasks:[…]} — BARE c.json (no
//     validator; the /api/* GET default's private, no-cache — app.ts:146).
//
// THE CONDS (tasks.ts:88-98, verbatim): the primary query is the only arm
// the mirror needs — the route's two .catch fallbacks are D1-migration-era
// degradations (a D1 without dev_tasks.updated_at, then one without the
// categories table); the mirror's schema (v5+) has ALWAYS carried both, so
// the local arm is the primary query alone (recorded: the belts degrade
// only on a server whose migrations have not caught up — never the mirror).
//
// OWNERSHIP (the M5 shape-blind gate): warm owns both the valid and the
// invalid-status arms; a cold mirror keeps the G8 passthrough (the
// first-run behavior stays the live server's own). The fragment render
// needs the me-cache's lang (the sadhana fragment gates) — a warm mirror
// without a me cache passes through (the honest answer is the server's).

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"
)

// ovStatuses — OV_STATUSES (src/routes/projects/helpers.ts:401): the four
// overview buckets, in the rail's own order (the switcher's chip order).
var ovStatuses = [4]string{"idea", "planned", "in_progress", "bug"}

// ovStatusOK is the route's allowlist ((OV_STATUSES as readonly string[]).includes).
func ovStatusOK(s string) bool {
	for _, v := range ovStatuses {
		if v == s {
			return true
		}
	}
	return false
}

// ovTaskRow is one row of the route's SELECT (OvTaskListRow — the JSON arm's
// exact key order IS the SELECT order: id, title, project_id, project_title,
// project_status, created_at, updated_at, cat_name, cat_fill, cat_ink).
type ovTaskRow struct {
	ID            string
	Title         string
	ProjectID     string
	ProjectTitle  string
	ProjectStatus string
	CreatedAt     string
	UpdatedAt     sql.NullString
	CatName       sql.NullString
	CatFill       sql.NullString
	CatInk        sql.NullString
}

// ovTasksRows is the route's primary query, verbatim conds (tasks.ts:90-97):
// the user scope joins the project (deleted rows and the parked shelf are
// out — the same scope every overview feed wears), the status filters, and
// the order is COALESCE(updated_at, created_at) DESC capped at 200.
func ovTasksRows(ctx context.Context, db *sql.DB, user, status string) ([]ovTaskRow, error) {
	const q = `SELECT t.id, t.title, t.project_id, p.title AS project_title, p.status AS project_status,
                          t.created_at, t.updated_at, cat.name AS cat_name, cat.color_fill AS cat_fill, cat.color_text AS cat_ink
                   FROM dev_tasks t JOIN projects p ON p.id = t.project_id
                   LEFT JOIN categories cat ON cat.id = t.category_id
                   WHERE p.user_id = ? AND p.deleted_at IS NULL AND (p.archived_state IS NULL OR p.archived_state != 'offline')
                     AND t.status = ?
                   ORDER BY COALESCE(t.updated_at, t.created_at) DESC LIMIT 200`
	rows, err := db.QueryContext(ctx, q, user, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ovTaskRow
	for rows.Next() {
		var r ovTaskRow
		if err := rows.Scan(&r.ID, &r.Title, &r.ProjectID, &r.ProjectTitle, &r.ProjectStatus,
			&r.CreatedAt, &r.UpdatedAt, &r.CatName, &r.CatFill, &r.CatInk); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ovTaskJSON renders one row exactly as the server's JSON.stringify does:
// the object-literal key order (the SELECT's own), nulls as nulls.
func ovTaskJSON(r ovTaskRow) string {
	var b strings.Builder
	b.WriteString(`{"id":`)
	b.WriteString(jsonStr(r.ID))
	b.WriteString(`,"title":`)
	b.WriteString(jsonStr(r.Title))
	b.WriteString(`,"project_id":`)
	b.WriteString(jsonStr(r.ProjectID))
	b.WriteString(`,"project_title":`)
	b.WriteString(jsonStr(r.ProjectTitle))
	b.WriteString(`,"project_status":`)
	b.WriteString(jsonStr(r.ProjectStatus))
	b.WriteString(`,"created_at":`)
	b.WriteString(jsonStr(r.CreatedAt))
	b.WriteString(`,"updated_at":`)
	if r.UpdatedAt.Valid {
		b.WriteString(jsonStr(r.UpdatedAt.String))
	} else {
		b.WriteString(`null`)
	}
	b.WriteString(`,"cat_name":`)
	if r.CatName.Valid {
		b.WriteString(jsonStr(r.CatName.String))
	} else {
		b.WriteString(`null`)
	}
	b.WriteString(`,"cat_fill":`)
	if r.CatFill.Valid {
		b.WriteString(jsonStr(r.CatFill.String))
	} else {
		b.WriteString(`null`)
	}
	b.WriteString(`,"cat_ink":`)
	if r.CatInk.Valid {
		b.WriteString(jsonStr(r.CatInk.String))
	} else {
		b.WriteString(`null`)
	}
	b.WriteString(`}`)
	return b.String()
}

// lookupOvTasks owns GET /api/ov-tasks on a warm mirror: both the JSON arm
// and the bundled tasks page's own htmx fragment. The htmx arm of an
// UNOWNED caller can not exist — the fragment is only ever the All-tasks
// page's surface (the web's dashboard links there; the web page itself is a
// Lane D document and its own htmx keeps riding Lane C).
func (reg *Registry) lookupOvTasks(r *http.Request, path string) (http.Handler, bool) {
	if path != "/api/ov-tasks" || r.Method != http.MethodGet {
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 — the cold mirror keeps the live server's own answer
	}
	if r.Header.Get("HX-Request") != "" {
		// The fragment render needs the me cache's lang (the sadhana gates).
		if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
			return nil, false
		}
	}
	return http.HandlerFunc(reg.serveOvTasks), true
}

// serveOvTasks answers the route's two arms with the route's own grammar.
func (reg *Registry) serveOvTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	// The status: absent → 'planned'; the allowlist or 400 invalid_status.
	qs := r.URL.Query().Get("status")
	if qs == "" {
		qs = "planned"
	}
	if !ovStatusOK(qs) {
		errJSON(w, http.StatusBadRequest, "invalid_status")
		return
	}
	rows, err := ovTasksRows(ctx, reg.store.DB(), user, qs)
	if err != nil {
		http.Error(w, "localapi: ov-tasks query", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") != "" {
		bctx, okCtx := reg.loadSadhanaCtx(ctx)
		if !okCtx {
			notFound(w) // the gate in lookupOvTasks makes this unreachable; the belt stands
			return
		}
		body := ovTasksHTML(rows, qs, bctx.lang, time.Now())
		// The etag-wrapped fragment (lib/http.ts): the weak body hash + the
		// /api/* GET default. c.html's own content type rides the header.
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		w.Header().Set("ETag", weakETag(body))
		w.Header().Set("Cache-Control", "private, no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
		return
	}
	// The JSON arm — bare c.json shape: {status, tasks:[…]}, no validator.
	var b strings.Builder
	b.WriteString(`{"status":`)
	b.WriteString(jsonStr(qs))
	b.WriteString(`,"tasks":[`)
	for i, row := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(ovTaskJSON(row))
	}
	b.WriteString(`]}`)
	serveJSONNoETag(w, b.String())
}
