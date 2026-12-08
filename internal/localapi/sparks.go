package localapi

// sparks.go — the S24 IDEAS READ endpoints (spec §15A row S24, §9.2): the
// ideas family's Lane B. Parity sources (the repo's own files @ the pin):
//
//   - GET /api/projects (the SPARK htmx arm)   src/routes/projects/index.ts:102
//     — the shelf's fragment (the bar + the folder head + the
//     cards/list/sticky/kanban bodies + the search's match badges); the
//     JSON arm stays serveProjectsList's (S15 — unchanged).
//   - GET /api/projects/sparks/folders         index.ts:550 (the folders
//     list JSON — {folders:[…]} with the per-folder n counts)
//   - GET /api/projects/duplicate-check        index.ts:746 (the soft
//     warning: lower(title) equality over live rows; {duplicate, existing})
//   - GET /api/projects/:id (the SPARK detail) index.ts:758 — RECLASSIFIED
//     for sparks only: the web page's own controller drives it (a plain
//     fetch, no isHtmx branch on this arm); the payload is the SPARK-shaped
//     detail (the row + tags) — the hurdles/links/history/quick_notes/
//     canvas folding that kept the PROJECT detail ONLINE (decision 66) does
//     not apply to the spark page's own read: spark-page.js's boot reads
//     {project}, the LEAN page carries no hurdles/canvas, and its LINKS list
//     + gallery ride Lane C (S25's media lane; the images row is honest).
//
// OWNERSHIP (decision 80's frame, the S23 vault law): every arm here is
// pure JSON/fragment — warm-mirror gated; the fragment renders need the
// me-cache's lang (the sadhana fragment gates). The htmx arm of the LIST
// (this page's OWN surface, unlike the dashboard widgets) IS OWNED — the
// S22/S23 htmx-arm law's exception: the bundled page itself drives it.
// The LIST's OTHER htmx arms (the projects page's surfaces) stay Lane C.
// The JSON arm's VALID-q search (the FTS/non-spark arms) stays Lane C —
// only the spark LIKE+EXISTS family is owned, matching lookupList's gate.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// ---------------------------------------------------------------- the Lookup arm

// lookupSparks owns the S24 reads. The path grammar mirrors the server's
// registration order (/sparks/folders + /duplicate-check BEFORE the bare
// /:id — the registration-order law, decision 72's suffix-arms-first frame).
func (reg *Registry) lookupSparks(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	htmx := r.Header.Get("HX-Request") != ""
	switch {
	case path == "/api/projects/sparks/folders" && r.Method == http.MethodGet:
		if !warm || htmx {
			return nil, false // the JSON arm only; the page's controller speaks plain fetch
		}
		return http.HandlerFunc(reg.serveSparkFoldersList), true
	case path == "/api/projects/duplicate-check" && r.Method == http.MethodGet:
		if !warm || htmx {
			return nil, false
		}
		return http.HandlerFunc(reg.serveDuplicateCheck), true
	case path == "/api/projects" && r.Method == http.MethodGet && htmx:
		// The SPARK SHELF fragment — the bundled page's OWN surface (the
		// ONLY htmx arm S24 owns; every other list fragment stays Lane C).
		// The claim is GATED ON status=spark: the server's sparkMode — the
		// dashboard's other fragments (grid/list/kanban on non-spark
		// statuses) keep the S15 law and ride Lane C. Owned warm + me-cache
		// (the render ctx's lang).
		if !warm {
			return nil, false
		}
		if p := parseListParams(r.URL.Query()); !p.ok || p.status != "spark" {
			return nil, false
		}
		if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
			return nil, false
		}
		return http.HandlerFunc(reg.serveSparkShelf), true
	}
	// The spark DETAIL row: /api/projects/:id with no further slash (the
	// project detail stays Lane C — decision 66; a spark's own page reads it).
	if strings.HasPrefix(path, "/api/projects/") && r.Method == http.MethodGet && !strings.Contains(strings.TrimPrefix(path, "/api/projects/"), "/") {
		id := strings.TrimPrefix(path, "/api/projects/")
		if id == "" || htmx {
			return nil, false // the htmx arm hands off to /spark.html on the server — a Lane C redirect, not ours
		}
		if !warm {
			return nil, false
		}
		// ONLY a live SPARK's detail is owned (the LEAN page's own boot read —
		// PARITY row 12's S24 reclassification); a project row's detail keeps
		// decision 66's ONLINE class (the hurdles/links/history/quick_notes/
		// canvas folding — Lane C, never a local 404).
		if !reg.isLiveSpark(r.Context(), id) {
			return nil, false
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveSparkDetail(w, r, id) }), true
	}
	return nil, false
}

// isLiveSpark answers whether id is one of the user's own live (not deleted)
// spark rows — the Lookup-side gate for the detail arm.
func (reg *Registry) isLiveSpark(ctx context.Context, id string) bool {
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		return false
	}
	var one int
	err = reg.store.DB().QueryRowContext(ctx,
		"SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL AND status = 'spark'", id, user).Scan(&one)
	return err == nil
}

// ---------------------------------------------------------------- the wire types

// sparkProjectWire is the render-side project row (the wire tags the
// fragments read: title/description/pinned_at/folder_id/updated_at).
type sparkProjectWire struct {
	ID          string
	Title       string
	Description string
	FolderID    *string
	PinnedAt    *string
	UpdatedAt   *string
}

// sparkFolderWire is one spark_folders row + the live n count (the bar's
// and the grid's own shape: SELECT f.*, (SELECT COUNT(*)) AS n).
type sparkFolderWire struct {
	ID         string
	Name       string
	Icon       *string
	ColorFill  *string
	ColorText  *string
	BannerPath *string
	SortOrder  int64
	CreatedAt  string
	N          int
}

// sparkNow is the render clock (the battery pins it via sparkNowFn).
var sparkNowFn = func() time.Time { return time.Now().UTC() }

func sparkNow() time.Time { return sparkNowFn() }

// ---------------------------------------------------------------- the reads

// serveSparkShelf is the SPARK htmx fragment: the same conds/order/render
// walk as the server's isHtmx arm under activeStatus='spark' (index.ts:207-
// 443), byte-exact through the sparks_render.go ports.
func (reg *Registry) serveSparkShelf(w http.ResponseWriter, r *http.Request) {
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
	lang := bctx.lang
	p := parseListParams(r.URL.Query())
	// The SHELF grammar: the page always sends status=spark; a parse failure
	// (a bad view/folder/q shape) falls back to the server's defaults arm —
	// here that lands as the folder-grid home (the no-param arm).
	if !p.ok {
		p = listParams{ok: true, view: "cards"}
	}
	view := p.view
	if view == "" {
		view = "cards"
	}
	if p.status != "spark" {
		p.status = "spark" // the shelf IS the spark arm; a stray status rides the fragment
	}

	// The CONDS (the server's exact grammar, spark mode).
	var conds []string
	var args []any
	conds = append(conds, "deleted_at IS NULL", "user_id = ?")
	args = append(args, user)
	conds = append(conds, "(archived_state IS NULL OR archived_state != 'offline')")
	conds = append(conds, "status = ?")
	args = append(args, "spark")
	searching := p.q != ""
	if searching {
		// THE LINKS DEGRADATION (S24's find): the mirror carries NO links
		// table (links are a Lane C row — the lean page's links list rides
		// the gateway). The server's search spans links (label/url LIKE); the
		// local twin degrades to the mirrored families (title/desc/tags/
		// folder-name) — the link fragment of a query matches offline only
		// if a mirrored field carries it. The links subquery becomes the
		// no-op (1=0) arm so the OR chain keeps its shape.
		like := "%" + sparkEscapeLike(p.q) + "%"
		conds = append(conds, `(title LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\' OR (1=0) OR id IN (
             SELECT pt.project_id FROM project_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.name LIKE ? ESCAPE '\' AND t.user_id = ?
           ) OR folder_id IN (
             SELECT sf.id FROM spark_folders sf WHERE sf.user_id = ? AND sf.name LIKE ? ESCAPE '\'
           ))`)
		args = append(args, like, like, like, user, user, like)
	} else if p.folder != "" && p.folder != "all" {
		if p.folder == "none" {
			conds = append(conds, "folder_id IS NULL")
		} else {
			conds = append(conds, "folder_id = ?")
			args = append(args, p.folder)
		}
	}
	orderBy := "(pinned_at IS NULL), pinned_at DESC, updated_at DESC"

	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                        progress_percent, archived_state, client_name, due_date, reminders_enabled,
                        folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id
                 FROM projects WHERE `+strings.Join(conds, " AND ")+` ORDER BY `+orderBy, args...)
	if err != nil {
		http.Error(w, "localapi: spark shelf query", http.StatusInternalServerError)
		return
	}
	var projects []sparkProjectWire
	for rows.Next() {
		var pw projectWire
		if err := scanProjectRows(rows, &pw); err != nil {
			http.Error(w, "localapi: spark shelf scan", http.StatusInternalServerError)
			return
		}
		projects = append(projects, sparkProjectWire{
			ID: pw.ID, Title: pw.Title, Description: pw.Description,
			FolderID: pw.FolderID, PinnedAt: pw.PinnedAt, UpdatedAt: strPtr(pw.UpdatedAt),
		})
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: spark shelf walk", http.StatusInternalServerError)
		return
	}

	// The search's per-row HITS (the server's in-process title/desc indexOf +
	// the matched-name subqueries over the mirror's own tables).
	var hits map[string]*sparkHit
	var q string
	if searching && len(projects) > 0 {
		q = p.q
		hits = map[string]*sparkHit{}
		lowerQ := strings.ToLower(q)
		for _, pr := range projects {
			h := &sparkHit{}
			if pr.Title != "" && strings.Contains(strings.ToLower(pr.Title), lowerQ) {
				h.Title = true
			}
			if pr.Description != "" && strings.Contains(strings.ToLower(pr.Description), lowerQ) {
				h.Desc = true
			}
			hits[pr.ID] = h
		}
		likeS := "%" + sparkEscapeLike(q) + "%"
		tagRows, err := reg.store.DB().QueryContext(ctx,
			`SELECT pt.project_id, t.name FROM project_tags pt JOIN tags t ON t.id = pt.tag_id WHERE pt.project_id IN (SELECT id FROM projects WHERE user_id = ? AND deleted_at IS NULL AND status = 'spark') AND t.user_id = ? AND t.name LIKE ? ESCAPE '\' ORDER BY t.name COLLATE NOCASE LIMIT 48`, user, user, likeS)
		if err == nil {
			for tagRows.Next() {
				var pid, name string
				if tagRows.Scan(&pid, &name) == nil {
					if h := hits[pid]; h != nil {
						h.Tags = append(h.Tags, name)
					}
				}
			}
			tagRows.Close()
		}
		// (the link-name hits ride the links degradation above — no
		// mirrored links table, so no link badges offline; the mirrored
		// families (title/desc/tags/folder) carry the match reasons.)
		folderRows, err := reg.store.DB().QueryContext(ctx,
			`SELECT id, name FROM spark_folders WHERE user_id = ? AND name LIKE ? ESCAPE '\'`, user, likeS)
		if err == nil {
			folderNames := map[string]string{}
			for folderRows.Next() {
				var fid, fname string
				if folderRows.Scan(&fid, &fname) == nil {
					folderNames[fid] = fname
				}
			}
			folderRows.Close()
			for _, pr := range projects {
				if pr.FolderID != nil {
					if name, found := folderNames[*pr.FolderID]; found {
						if h := hits[pr.ID]; h != nil {
							h.Folder = name
						}
					}
				}
			}
		}
	}

	// The THUMBS + the PRESENCE (the server's loadSparkThumbs +
	// loadSparkLinkPresence over the mirror's own tables).
	thumbs := map[string]*sparkThumbMeta{}
	presence := map[string]*sparkPresence{}
	if len(projects) > 0 {
		ids := make([]string, len(projects))
		for i, pr := range projects {
			ids[i] = pr.ID
			thumbs[pr.ID] = &sparkThumbMeta{}
			presence[pr.ID] = &sparkPresence{}
		}
		shotRows, err := reg.store.DB().QueryContext(ctx,
			`SELECT id, project_id FROM screenshots WHERE project_id IN (`+placeholders(len(ids))+`) AND mime_type LIKE 'image/%' ORDER BY created_at DESC, id DESC`, anySlice(ids)...)
		if err == nil {
			latest := map[string]string{}
			for shotRows.Next() {
				var sid, pid string
				if shotRows.Scan(&sid, &pid) == nil {
					if _, has := latest[pid]; !has {
						latest[pid] = sid
					}
				}
			}
			shotRows.Close()
			var coverIDs []string
			liveCovers := map[string]bool{}
			for _, pr := range projects {
				_ = pr
			}
			for _, pw := range projects {
				if pw.ID != "" {
					coverIDs = append(coverIDs, pw.ID)
				}
			}
			_ = liveCovers
			// The manual covers: the screenshots table's own rows.
			coverRows, err := reg.store.DB().QueryContext(ctx,
				`SELECT p.id, p.cover_shot_id, s.id FROM projects p LEFT JOIN screenshots s ON s.id = p.cover_shot_id WHERE p.id IN (`+placeholders(len(coverIDs))+`)`, anySlice(coverIDs)...)
			if err == nil {
				for coverRows.Next() {
					var pid string
					var cover, live sql.NullString
					if coverRows.Scan(&pid, &cover, &live) == nil {
						if cover.Valid && live.Valid {
							if tm := thumbs[pid]; tm != nil {
								tm.ShotID = strPtr(cover.String)
								tm.IsManual = true
							}
						}
					}
				}
				coverRows.Close()
			}
			for _, pr := range projects {
				if tm := thumbs[pr.ID]; tm != nil && tm.ShotID == nil {
					if sid, has := latest[pr.ID]; has {
						tm.ShotID = strPtr(sid)
					}
				}
			}
		}
		// (the LINKS presence is the links degradation's other half — no
		// mirrored links table, so the glyphs render from the images count
		// alone offline; the links row catches up on the next online render.)
		imgCountRows, err := reg.store.DB().QueryContext(ctx,
			`SELECT project_id, COUNT(*) AS n FROM screenshots WHERE project_id IN (`+placeholders(len(ids))+`) AND mime_type LIKE 'image/%' GROUP BY project_id`, anySlice(ids)...)
		if err == nil {
			for imgCountRows.Next() {
				var pid string
				var n int
				if imgCountRows.Scan(&pid, &n) == nil {
					if e := presence[pid]; e != nil {
						e.Images = n
					}
				}
			}
			imgCountRows.Close()
		}
	}

	// The FOLDERS (the bar + the grid + the head's own source: the same
	// query the folders list route runs, plus the unfiled count).
	folders, unfiled, err := reg.sparkFoldersWithCounts(ctx, user)
	if err != nil {
		http.Error(w, "localapi: spark folders query", http.StatusInternalServerError)
		return
	}

	// THE FRAGMENT WALK (the server's spark branch, index.ts:375-443):
	fragment := sparkListFragment(projects, view, lang, thumbs, presence, hits, q)
	var head string
	folderParam := p.folder
	if !searching && folderParam != "" && folderParam != "all" && folderParam != "none" {
		for _, f := range folders {
			if f.ID == folderParam {
				// sparkFolderHead: MAX(updated_at) over the folder's live sparks.
				var maxRow sql.NullString
				err := reg.store.DB().QueryRowContext(ctx,
					"SELECT MAX(updated_at) AS m FROM projects WHERE user_id = ? AND folder_id = ? AND deleted_at IS NULL AND status = 'spark' AND (archived_state IS NULL OR archived_state != 'offline')",
					user, f.ID).Scan(&maxRow)
				if err == nil {
					var lastUpdated *string
					if maxRow.Valid {
						lastUpdated = strPtr(maxRow.String)
					}
					head = sparkFolderHeaderHTML(f, len(projects), lastUpdated, lang)
				}
				break
			}
		}
	}
	var body string
	switch {
	case view == "kanban":
		fragment = sparkFolderBarHTML(folders, unfiled, nil, lang) + sparkKanbanHTML(projects, folders, lang, hits, q)
	case folderParam == "" && !searching:
		fragment = sparkFolderGridHTML(folders, unfiled, lang)
	default:
		bar := sparkFolderBarHTML(folders, unfiled, nil, lang)
		if !searching {
			bar = sparkFolderBarHTML(folders, unfiled, &folderParam, lang)
		}
		if len(projects) == 0 {
			if searching {
				body = sparkSearchEmptyHTML(lang)
			} else if folderParam == "none" {
				body = sparkFolderEmptyHTML("none", nil, folders, lang)
			} else if folderParam == "all" {
				body = sparkFolderEmptyHTML("all", nil, folders, lang)
			} else {
				var icon *string
				for _, f := range folders {
					if f.ID == folderParam {
						icon = f.Icon
					}
				}
				body = sparkFolderEmptyHTML("folder", icon, folders, lang)
			}
		} else {
			body = fragment
		}
		fragment = bar + head + body
	}
	serveHTML(w, fragment)
}

// sparkFoldersWithCounts is the folders query both the fragment and the
// list route run (index.ts:550 + the fragment's own copy): every folder
// with its live spark count, ORDER BY sort_order, created_at.
func (reg *Registry) sparkFoldersWithCounts(ctx context.Context, user string) ([]sparkFolderWire, int, error) {
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT f.id, f.name, f.icon, f.color_fill, f.color_text, f.banner_path, f.sort_order, f.created_at,
       (SELECT COUNT(*) FROM projects p WHERE p.folder_id = f.id AND p.user_id = ? AND p.deleted_at IS NULL AND p.status = 'spark' AND (p.archived_state IS NULL OR p.archived_state != 'offline')) AS n
   FROM spark_folders f WHERE f.user_id = ? ORDER BY f.sort_order, f.created_at`, user, user)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []sparkFolderWire
	for rows.Next() {
		var f sparkFolderWire
		if err := rows.Scan(&f.ID, &f.Name, &f.Icon, &f.ColorFill, &f.ColorText, &f.BannerPath, &f.SortOrder, &f.CreatedAt, &f.N); err != nil {
			return nil, 0, err
		}
		// THE S25 INSTANT-BANNER LAW: a folder whose banner swap is QUEUED
		// (the row's banner_path lands only after the drain + pull) still
		// renders its banner <img> — the queued bytes serve through the
		// banner/file GET lane (the media queue is a banner the moment the
		// user picks it; the shelf never repaints post-drain otherwise).
		if (f.BannerPath == nil || *f.BannerPath == "") && reg.store.MediaQueueHas(ctx, "banner", f.ID) {
			queued := "queued:" + f.ID
			f.BannerPath = &queued
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var unfiled int
	if err := reg.store.DB().QueryRowContext(ctx,
		"SELECT COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL AND status = 'spark' AND folder_id IS NULL AND (archived_state IS NULL OR archived_state != 'offline')",
		user).Scan(&unfiled); err != nil {
		return nil, 0, err
	}
	return out, unfiled, nil
}

// serveSparkFoldersList is GET /api/projects/sparks/folders (index.ts:550):
// {folders:[…]} — the list's own n counts (NO archived_state filter, the
// route's own shape).
func (reg *Registry) serveSparkFoldersList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT f.id, f.name, f.icon, f.color_fill, f.color_text, f.sort_order, f.created_at,
       (SELECT COUNT(*) FROM projects p WHERE p.folder_id = f.id AND p.user_id = ? AND p.deleted_at IS NULL AND p.status = 'spark') AS n
   FROM spark_folders f WHERE f.user_id = ? ORDER BY f.sort_order, f.created_at`, user, user)
	if err != nil {
		http.Error(w, "localapi: spark folders list query", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type folderJSON struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		Icon      *string `json:"icon"`
		ColorFill *string `json:"color_fill"`
		ColorText *string `json:"color_text"`
		SortOrder int64   `json:"sort_order"`
		CreatedAt string  `json:"created_at"`
		N         int     `json:"n"`
	}
	out := struct {
		Folders []folderJSON `json:"folders"`
	}{Folders: []folderJSON{}}
	for rows.Next() {
		var f folderJSON
		if err := rows.Scan(&f.ID, &f.Name, &f.Icon, &f.ColorFill, &f.ColorText, &f.SortOrder, &f.CreatedAt, &f.N); err != nil {
			http.Error(w, "localapi: spark folders list scan", http.StatusInternalServerError)
			return
		}
		out.Folders = append(out.Folders, f)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: spark folders list walk", http.StatusInternalServerError)
		return
	}
	body, err := marshalJSON(out)
	if err != nil {
		http.Error(w, "localapi: spark folders list marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// serveDuplicateCheck is GET /api/projects/duplicate-check (index.ts:746):
// lower(title) equality over live rows; {duplicate, existing}.
func (reg *Registry) serveDuplicateCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	// The route's own zod: z.string().min(1).max(200) over the title param —
	// an absent/empty/overlong title is invalid_input.
	title := r.URL.Query().Get("title")
	if len(title) < 1 || len(title) > 200 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		"SELECT id, title FROM projects WHERE user_id = ? AND deleted_at IS NULL AND lower(title) = lower(?)",
		user, title)
	if err != nil {
		http.Error(w, "localapi: duplicate-check query", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type existingJSON struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	var existing *existingJSON
	for rows.Next() {
		var e existingJSON
		if err := rows.Scan(&e.ID, &e.Title); err != nil {
			http.Error(w, "localapi: duplicate-check scan", http.StatusInternalServerError)
			return
		}
		if existing == nil {
			existing = &e
		}
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: duplicate-check walk", http.StatusInternalServerError)
		return
	}
	dup := existing != nil
	var existingBody string
	if existing != nil {
		existingBody = `,"existing":{"id":` + quoteJSON(existing.ID) + `,"title":` + quoteJSON(existing.Title) + `}`
	} else {
		existingBody = `,"existing":null`
	}
	serveJSON(w, `{"duplicate":`+boolJSON(dup)+existingBody+`}`)
}

// serveSparkDetail is the SPARK arm of GET /api/projects/:id (index.ts:758,
// the JSON arm): the row + the tags (the LEAN page's own boot read). A
// non-spark's detail stays Lane C (decision 66's folding); a spark answers
// here — the page's controller reads {project}.
func (reg *Registry) serveSparkDetail(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id
         FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, id, user)
	if err != nil {
		http.Error(w, "localapi: spark detail query", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	if !rows.Next() {
		notFound(w) // unknown, foreign, or trashed — all simply not found (getOwnedProject's null)
		return
	}
	var pw projectWire
	if err := scanProjectRows(rows, &pw); err != nil {
		http.Error(w, "localapi: spark detail scan", http.StatusInternalServerError)
		return
	}
	// Only SPARKS live on the lean page; a project row's detail is the
	// decision-66 folding — Lane C's own (never owned here).
	if pw.Status != "spark" {
		notFound(w)
		return
	}
	// loadDetail's spark slice: the tags (the LEAN page's fields; its LINKS
	// list + gallery ride Lane C — S25's media lane).
	tagRows, err := reg.store.DB().QueryContext(ctx,
		`SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at FROM tags t JOIN project_tags pt ON pt.tag_id = t.id WHERE pt.project_id = ? AND t.user_id = ? ORDER BY t.name`, id, user)
	if err != nil {
		http.Error(w, "localapi: spark detail tags query", http.StatusInternalServerError)
		return
	}
	defer tagRows.Close()
	var tags []tagWire
	for tagRows.Next() {
		var t tagWire
		if err := tagRows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.UsageCount, &t.CreatedAt); err != nil {
			http.Error(w, "localapi: spark detail tags scan", http.StatusInternalServerError)
			return
		}
		tags = append(tags, t)
	}
	if tags == nil {
		tags = []tagWire{}
	}
	pw.Tags = tags
	body, err := marshalJSON(struct {
		Project projectWire `json:"project"`
	}{Project: pw})
	if err != nil {
		http.Error(w, "localapi: spark detail marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// ---------------------------------------------------------------- the helpers

// sparkEscapeLike is the server's q escape (index.ts:150): % _ \ prefixed
// with a backslash for the LIKE ... ESCAPE '\' grammar.
func sparkEscapeLike(q string) string {
	r := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
	return r.Replace(q)
}

// scanProjectRows scans the SELECT * column order (the DDL's own order).
func scanProjectRows(rows *sql.Rows, pw *projectWire) error {
	return rows.Scan(&pw.ID, &pw.UserID, &pw.Title, &pw.Description, &pw.Type, &pw.Status,
		&pw.SortOrder, &pw.LatestNote, &pw.ProgressPercent, &pw.ArchivedState, &pw.ClientName,
		&pw.DueDate, &pw.RemindersEnabled, &pw.FolderID, &pw.LogoPath, &pw.CreatedAt,
		&pw.UpdatedAt, &pw.DeletedAt, &pw.PinnedAt, &pw.CoverShotID)
}

// placeholders builds "?,?,…" for IN clauses.
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// anySlice converts []string to []any for the variadic SQL args.
func anySlice(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// quoteJSON is JSON.stringify for a string body (json.Marshal's quoting is
// the same for the corpus: the server's JSON.stringify over the same chars).
func quoteJSON(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}
