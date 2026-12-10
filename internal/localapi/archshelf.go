package localapi

// archshelf.go — M6 (offline-1to1 Phase 3 Tier 1, the audit's G5 row 19 +
// PARITY row 271's amendment): the ARCHIVE SHELF family owned at Lane B.
// The shelf's READ is the list route's archived=1 arm (owned as JSON since
// S15 — the differential's own "archive shelf" case); this round owns the
// two FRAGMENT arms the bundled archive page's own surface drives:
//
//   - GET  /api/projects?archived=1 (HX-Request) — index.ts:229-230: the
//     etag-wrapped archiveShelfHtml fragment (helpers.ts:37). The S24
//     spark-shelf exception's twin: the LIST's OTHER htmx arms (the
//     projects page's own surfaces) stay Lane C — only archived=1 is
//     claimed, the fall-through law.
//   - POST /api/projects/:id/unarchive?shelf=1 (HX-Request) — index.ts:977:
//     the shelf's Restore button. The WRITE itself is S17's owned
//     ProjectUnarchive (the local row + the outbox op — unchanged); this
//     round owns the RESPONSE: the re-rendered shelf over the remaining
//     parked rows (index.ts:990-996, its own ORDER BY updated_at DESC —
//     NOT the list grammar), a bare c.html (no etag, and the /api/*
//     default skips POSTs — no Cache-Control).
//     The web's OTHER unarchive htmx arm (the toast, index.ts:998) stays
//     Lane C: the project page's surface, not ours.
//
// Parity sources (the repo's own files @ the pin b6e32f80):
//   - archiveShelfHtml + loadTags   src/routes/projects/helpers.ts:37,74
//   - STATUS_BADGE + statusLabel +
//     STATUS_ICON + icon()           src/lib/html.ts:26,34,42,55
//   - the list conds (archivedOnly)  src/routes/projects/index.ts:118-121
//     — already ported verbatim in serveProjectsList (S15); the shelf arm
//     rides the same conds + the same rows.

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"hibana/desktop/internal/store"
)

// lookupArchiveShelf owns the archive page's two htmx arms. Grammar-precise:
// the shelf GET claims ONLY archived=1 (every other list fragment keeps the
// S15 law and rides Lane C); the unarchive POST claims ONLY HX-Request +
// shelf=1 (the toast arm stays Lane C).
func (reg *Registry) lookupArchiveShelf(r *http.Request, path string) (http.Handler, bool) {
	if path == "/api/projects" && r.Method == http.MethodGet && r.Header.Get("HX-Request") != "" {
		if r.URL.Query().Get("archived") != "1" {
			return nil, false // the S15 law: the list's other fragments are web-page surfaces
		}
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
			return nil, false // the fragment render needs the me cache's lang
		}
		return http.HandlerFunc(reg.serveArchiveShelf), true
	}
	// POST /api/projects/:id/unarchive — the shelf arm only (shelf=1 + HX-Request).
	if r.Method == http.MethodPost && r.Header.Get("HX-Request") != "" && r.URL.Query().Get("shelf") == "1" {
		const pfx = "/api/projects/"
		const sfx = "/unarchive"
		if strings.HasPrefix(path, pfx) && strings.HasSuffix(path, sfx) {
			id := strings.TrimSuffix(strings.TrimPrefix(path, pfx), sfx)
			if id == "" || strings.Contains(id, "/") {
				return nil, false
			}
			if !reg.store.MirrorWarm(r.Context()) {
				return nil, false
			}
			if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
				return nil, false
			}
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveUnarchiveShelf(w, r, id)
			}), true
		}
	}
	return nil, false
}

// archivedShelfProject is one shelf row's render payload (ProjectRow's own
// fields the fragment touches).
type archivedShelfProject struct {
	ID          string
	Title       string
	Description string
	Status      string
	UpdatedAt   string
}

// shelfTagsMap is loadTags (helpers.ts:74): every project's tags, in the
// query's own t.name order — the chips render in exactly that order.
func shelfTagsMap(ctx context.Context, db *sql.DB, user string) (map[string][]string, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT t.name, pt.project_id FROM tags t
         JOIN project_tags pt ON pt.tag_id = t.id
         WHERE t.user_id = ? ORDER BY t.name`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string][]string{}
	for rows.Next() {
		var name, pid string
		if err := rows.Scan(&name, &pid); err != nil {
			return nil, err
		}
		m[pid] = append(m[pid], name)
	}
	return m, rows.Err()
}

// serveArchiveShelf — the GET fragment: the list route's archived=1 conds
// (the same grammar serveProjectsList owns — status/sort_order/updated_at
// DESC, the default arm's order) + the etag-wrapped shelf render.
func (reg *Registry) serveArchiveShelf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, okCtx := reg.loadSadhanaCtx(ctx)
	if !okCtx {
		notFound(w)
		return
	}
	// The archivedOnly conds (index.ts:118-121) + the default arm's ORDER BY
	// ('status, sort_order, updated_at DESC' — the shelf GET carries no sort
	// param; a sort-referencing shelf arm rides Lane C like every other
	// non-owned fragment shape).
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, description, status, updated_at FROM projects
		 WHERE deleted_at IS NULL AND user_id = ? AND archived_state = 'offline'
		 ORDER BY status, sort_order, updated_at DESC`, user)
	if err != nil {
		http.Error(w, "localapi: archive shelf query", http.StatusInternalServerError)
		return
	}
	var shelf []archivedShelfProject
	for rows.Next() {
		var p archivedShelfProject
		var desc sql.NullString
		if err := rows.Scan(&p.ID, &p.Title, &desc, &p.Status, &p.UpdatedAt); err != nil {
			rows.Close()
			http.Error(w, "localapi: archive shelf scan", http.StatusInternalServerError)
			return
		}
		p.Description = nullStr(desc)
		shelf = append(shelf, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		http.Error(w, "localapi: archive shelf walk", http.StatusInternalServerError)
		return
	}
	rows.Close()
	tags, err := shelfTagsMap(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: archive shelf tags", http.StatusInternalServerError)
		return
	}
	body := archiveShelfHTML(shelf, tags, bctx.lang, time.Now())
	// index.ts:229: `return await etag(c, c.html(archiveShelfHtml(...)))` —
	// the weak body hash + the /api/* GET default.
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("ETag", weakETag(body))
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// serveUnarchiveShelf — the Restore button's arm: S17's owned write (the
// local row + the outbox op) + the shelf re-render over the remaining parked
// rows (index.ts:990-996's own conds + ORDER BY updated_at DESC — NOT the
// list grammar), a bare c.html: no validator, no Cache-Control (the /api/*
// default skips non-GETs).
func (reg *Registry) serveUnarchiveShelf(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, okCtx := reg.loadSadhanaCtx(ctx)
	if !okCtx {
		notFound(w)
		return
	}
	res, err := reg.store.ProjectUnarchive(ctx, user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: project unarchive", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	// The shelf re-render: the row has left the shelf locally — the
	// remaining parked rows, in the web's own order for this arm.
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, description, status, updated_at FROM projects
		 WHERE archived_state = 'offline' AND deleted_at IS NULL AND user_id = ?
		 ORDER BY updated_at DESC`, user)
	if err != nil {
		http.Error(w, "localapi: shelf re-render query", http.StatusInternalServerError)
		return
	}
	var shelf []archivedShelfProject
	for rows.Next() {
		var p archivedShelfProject
		var desc sql.NullString
		if err := rows.Scan(&p.ID, &p.Title, &desc, &p.Status, &p.UpdatedAt); err != nil {
			rows.Close()
			http.Error(w, "localapi: shelf re-render scan", http.StatusInternalServerError)
			return
		}
		p.Description = nullStr(desc)
		shelf = append(shelf, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		http.Error(w, "localapi: shelf re-render walk", http.StatusInternalServerError)
		return
	}
	rows.Close()
	tags, err := shelfTagsMap(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: shelf re-render tags", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(archiveShelfHTML(shelf, tags, bctx.lang, time.Now())))
}
