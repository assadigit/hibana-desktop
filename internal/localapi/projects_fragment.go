package localapi

// projects_fragment.go — M9b (the M11 round's projects half): the projects
// page's own FRAGMENT ARM — GET /api/projects's htmx surface for the five
// view renderers + the glance rail + the stale view, owned at Lane B now
// that the projects PAGE is a bundled island document (decision 137's
// page-tier blocker lifted by the M9 chrome; the honest degraded embed the
// session's own gate decided: the two unmirrored fragment families — the
// signals' backlog/hurdles arms + the progress' hurdles arm — honestly
// declined to the same zeros the web itself degrades to on a store
// without the tables; never fabricated).
//
// The arm claims the NON-SPARK, NON-ARCHIVED htmx shapes (the S24 spark
// shelf + the M6 archive shelf own their own arms — the fall-through law
// keeps them reachable). The JSON arms stay S15's serveProjectsList.
//
// Parity source: src/routes/projects/index.ts's GET / handler (215-395)
// + helpers.ts's renderers (projects_render.go).

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// lookupProjectsFragment owns the projects page's htmx arm: HX-Request +
// the non-spark, non-archived shapes on a warm mirror + the me-cache.
func (reg *Registry) lookupProjectsFragment(r *http.Request) (http.Handler, bool) {
	if r.URL.Path != "/api/projects" || r.Method != http.MethodGet {
		return nil, false
	}
	if r.Header.Get("HX-Request") == "" {
		return nil, false // the JSON arms stay S15's
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 cold passthrough
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false // the fragment render needs the me cache's lang
	}
	p := parseListParams(r.URL.Query())
	if p.ok && p.archived == "1" {
		return nil, false // the M6 archive shelf owns the archived arm
	}
	if p.ok && p.status == "spark" {
		return nil, false // the S24 spark shelf owns the spark arm
	}
	return http.HandlerFunc(reg.serveProjectsFragment), true
}

// serveProjectsFragment answers the page's htmx arm (index.ts:215-395):
// the stale view → the grid family → the general views with the glance
// prepend + the pure-home overview.
func (reg *Registry) serveProjectsFragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	p := parseListParams(r.URL.Query())
	bctx, okCtx := reg.loadSadhanaCtx(ctx)
	if !okCtx {
		notFound(w)
		return
	}
	lang := bctx.lang
	now := sdNowTime()

	// The rows + the tags map (the shared conds grammar — the same shape
	// serveProjectsList owns, the S257 one-home law).
	rows, tagsByProject, p2 := reg.projectsFragmentRows(ctx, user, p)
	_ = p2

	// The parse failure rides the DEFAULT arm (index.ts:87: view 'cards',
	// no filters — the zod safeParse failure's own fallback).
	view := "cards"
	viewParamPresent := r.URL.Query().Get("view") != ""
	activeStatus := ""
	var emptyQ, emptyTagName string
	if p.ok {
		view = p.view
		if view == "" {
			view = "cards"
		}
		activeStatus = p.status
	}
	staleMode := p.ok && p.stale == "1"

	// The stale view renders FIRST (index.ts:216-224) — a dedicated landing
	// surface: the banner + the list, view=grid degrades to cards.
	if staleMode {
		effView := view
		if view == "grid" {
			effView = "cards"
		}
		if len(rows) == 0 {
			serveHTML(w, projStaleEmpty(lang))
			return
		}
		sig := reg.loadProjectSignalsLocal(user, projectsIDs(rows))
		progress := reg.loadProjectProgressLocal(rows)
		serveHTML(w, projStaleBanner(len(rows), lang)+projListFragment(rows, tagsByProject, effView, lang, sig, "", progress, "", "", now))
		return
	}

	// The grid family (index.ts:252-283): the glance rail + the overview.
	if view == "grid" {
		counts := reg.glanceCountRowsLocal(user)
		if activeStatus != "" && activeStatus != "spark" {
			// grid+status: the rail with its active box + that stage's cards.
			sig := reg.loadProjectSignalsLocal(user, projectsIDs(rows))
			progress := reg.loadProjectProgressLocal(rows)
			serveHTML(w, projGlanceStrip(counts, activeStatus, lang, true)+projListFragment(rows, tagsByProject, "cards", lang, sig, activeStatus, progress, "", "", now))
			return
		}
		if p.ok && (p.q != "" || p.tag != "") {
			// a q/tag-filtered grid keeps the rail alone (the filters own the view).
			serveHTML(w, projGlanceStrip(counts, activeStatus, lang, true))
			return
		}
		if len(rows) == 0 {
			serveHTML(w, projGlanceStrip(counts, activeStatus, lang, true)+projListFragment(nil, tagsByProject, "cards", lang, nil, "", nil, "", "", now))
			return
		}
		// the pure grid home: the rail + the overview (S121/S123).
		ov, ovRecent := reg.loadOverviewData(ctx, user, 3)
		serveHTML(w, projGlanceStrip(counts, activeStatus, lang, true)+overallTasksHTML(ov, ovRecent, lang))
		return
	}

	// The general path (index.ts:282-395): the view's own fragment + the
	// glance prepend + the pure-home overview.
	sig := reg.loadProjectSignalsLocal(user, projectsIDs(rows))
	progress := reg.loadProjectProgressLocal(rows)

	// The honest filtered-miss empty state (S76): the q/tag NAME lookup
	// rides the cold path only.
	if len(rows) == 0 && p.ok && (p.q != "" || p.tag != "") {
		emptyQ = p.q
		if emptyQ == "" && p.tag != "" {
			var name string
			if err := reg.store.DB().QueryRowContext(ctx,
				`SELECT name FROM tags WHERE id = ? AND user_id = ?`, p.tag, user).Scan(&name); err == nil {
				emptyTagName = name
			}
		}
	}

	fragment := projListFragment(rows, tagsByProject, view, lang, sig, activeStatus, progress, emptyQ, emptyTagName, now)

	// The glance prepend (index.ts:361-368): the remembered non-kanban views
	// keep the counts visible; kanban encodes them in its own columns (S94).
	if viewParamPresent && view != "kanban" && activeStatus != "spark" {
		counts := reg.glanceCountRowsLocal(user)
		anyNonEmpty := false
		for _, n := range counts {
			if n > 0 {
				anyNonEmpty = true
				break
			}
		}
		if anyNonEmpty {
			fragment = projGlanceStrip(counts, activeStatus, lang, false) + fragment
		}
	}

	// The pure home's overview (index.ts:370-382): every non-filtered home
	// OPENS with it; the kanban home leads with the board instead.
	pureHome := !staleMode && activeStatus == "" && p.ok && p.q == "" && p.tag == ""
	if pureHome && len(rows) > 0 {
		ov, ovRecent := reg.loadOverviewData(ctx, user, 3)
		if view == "kanban" {
			fragment = fragment + overallTasksHTML(ov, ovRecent, lang)
		} else {
			fragment = overallTasksHTML(ov, ovRecent, lang) + fragment
		}
	}
	serveHTML(w, fragment)
}

// projectsFragmentRows runs the shared conds (the S257 one-home law: the
// same grammar serveProjectsList owns) + the tags map.
func (reg *Registry) projectsFragmentRows(ctx context.Context, user string, p listParams) ([]projectWire, map[string][]tagWire, bool) {
	var conds []string
	var args []any
	conds = append(conds, "deleted_at IS NULL", "user_id = ?")
	args = append(args, user)
	archivedOnly := p.ok && p.archived == "1"
	if archivedOnly {
		conds = append(conds, "archived_state = 'offline'")
	} else {
		conds = append(conds, "(archived_state IS NULL OR archived_state != 'offline')")
	}
	staleMode := p.ok && p.stale == "1"
	if staleMode {
		conds = append(conds, "status IN ('planning','queued','developing')", "updated_at < ?")
		args = append(args, staleCutoffIso())
	}
	if p.ok && p.status != "" {
		conds = append(conds, "status = ?")
		args = append(args, p.status)
	} else if !archivedOnly {
		conds = append(conds, "status != 'spark'")
	}
	if p.ok && p.tag != "" {
		conds = append(conds, "id IN (SELECT pt.project_id FROM project_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.id = ? AND t.user_id = ?)")
		args = append(args, p.tag, user)
	}
	searching := p.ok && p.q != ""
	searchingSpark := searching && p.status == "spark"
	if searching && !searchingSpark {
		// The FTS phrase arm (index.ts:163-164) over the mirrored index.
		match := `"` + strings.ReplaceAll(p.q, `"`, `""`) + `"`
		conds = append(conds, "rowid IN (SELECT rowid FROM projects_fts WHERE projects_fts MATCH ?)")
		args = append(args, match)
	}
	folderParam := p.folder
	if p.ok && !searchingSpark && folderParam != "" && folderParam != "all" && p.status == "spark" {
		if folderParam == "none" {
			conds = append(conds, "folder_id IS NULL")
		} else {
			conds = append(conds, "folder_id = ?")
			args = append(args, folderParam)
		}
	}
	sparkMode := p.ok && p.status == "spark" && !archivedOnly && !staleMode
	orderBy := "status, sort_order, updated_at DESC"
	switch {
	case staleMode:
		orderBy = "updated_at ASC"
	case sparkMode:
		orderBy = "(pinned_at IS NULL), pinned_at DESC, updated_at DESC"
	case p.ok && p.sort == "recent":
		orderBy = "updated_at DESC"
	case p.ok && p.sort == "title":
		orderBy = "title COLLATE NOCASE ASC, updated_at DESC"
	}

	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id,
                last_checked_at
         FROM projects WHERE `+strings.Join(conds, " AND ")+` ORDER BY `+orderBy, args...)
	if err != nil {
		return nil, nil, false
	}
	defer rows.Close()
	var out []projectWire
	for rows.Next() {
		var pw projectWire
		if err := scanProjectWire(rows, &pw); err == nil {
			out = append(out, pw)
		}
	}

	// loadTags (helpers.ts:74): the full TagRow list per project.
	tagsByProject := map[string][]tagWire{}
	if tagRows, err := reg.store.DB().QueryContext(ctx,
		`SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at, pt.project_id
         FROM tags t JOIN project_tags pt ON pt.tag_id = t.id
         WHERE t.user_id = ? ORDER BY t.name`, user); err == nil {
		for tagRows.Next() {
			var tg tagWire
			var pid string
			if err := tagRows.Scan(&tg.ID, &tg.UserID, &tg.Name, &tg.Color, &tg.UsageCount, &tg.CreatedAt, &pid); err == nil {
				tagsByProject[pid] = append(tagsByProject[pid], tg)
			}
		}
		tagRows.Close()
	}
	return out, tagsByProject, true
}

// glanceCountRowsLocal is glanceCountRows (index.ts:41-45, S257 BE-16's
// one-home shape): the status counts with sparks + parked rows excluded.
func (reg *Registry) glanceCountRowsLocal(user string) map[string]int64 {
	counts := map[string]int64{}
	rows, err := reg.store.DB().Query(
		`SELECT status, COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL AND status != 'spark' AND (archived_state IS NULL OR archived_state != 'offline') GROUP BY status`, user)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st string
			var n int64
			if err := rows.Scan(&st, &n); err == nil {
				counts[st] = n
			}
		}
	}
	return counts
}

// projectsIDs extracts the rows' ids (the signals loader's feed).
func projectsIDs(rows []projectWire) []string {
	ids := make([]string, 0, len(rows))
	for _, p := range rows {
		ids = append(ids, p.ID)
	}
	return ids
}

// sdNowTime is the render family's now (the live caller's clock).
func sdNowTime() timeNow { return time.Now }
