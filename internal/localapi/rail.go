package localapi

// rail.go — M9 (offline-1to1 Phase 4, the CHROME RESTORATION): the rail's
// data read owned at Lane B on a warm mirror — nav.js's rail panel (the
// restored chrome's own consumer) reads GET /api/rail, and the desktop's
// local arm answers from the MIRROR so the panels work offline.
//
// Parity source (the repo's own files @ the pin 102b6c66):
// src/routes/rail.ts:72-169 (the route's nine queries + the todoOrder). THE
// ARMS: the response carries NINE list families —
//
//   projects     — live (non-spark, non-parked) rows: id/title/status/due_date
//   sparks       — the Ideas shelf: id/title/folder_id
//   sparkFolders — the ideas folders: id/name/icon
//   folders      — the note folders + live note counts
//   notes        — the vault note cards (40 newest)
//   todos        — the sadhana tasks (60, open first, dated first)
//   todoNames    — the quadrant names + accent colors
//   tasks        — M14 (decision 135's close): the Coming-up list reads
//                  the mirror v9's tasks table now (rail.ts:126-133 — the
//                  CLIENT-scoped JOIN, the [today, today+14] window in the
//                  USER's timezone, 15 rows, due_date ASC). The M7-era
//                  degraded empty (the solvedThisWeek/hurdles class, RECON
//                  §38.1) is closed; the battery's arm flipped with it.
//   projectTasks — each live project's progress-BOX dev tasks
//   todoOrder    — the user's quadrant order, parsed (the ONE users-row
//                  value the mirror carries — the sync_state_markers row,
//                  GetSadhanaQuadrantOrder + parseQuadrantOrder).
//
// The header law: the route is a bare c.json with no-store (rail.ts:167 —
// 'Cache-Control': 'no-store', no etag wrapper), so the local arm serves
// the same set.
//
// The route has NO isHtmx branch (always JSON) — the arm owns regardless of
// the HX header.

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

// railJSON writes the rail route's own header set: no-store, no validator.
func railJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// lookupRail owns the rail family's read on a warm mirror (the M7 tier's
// lookupCalendar shape — the route has no htmx arm). M14: the Coming-up
// window needs the me-cache's tz (todayIn) — the gate matches the fragment
// arms' (a warm mirror without the me-cache declines to Lane C; the real
// app's login round captures the trio, so warm-in-practice implies it).
func (reg *Registry) lookupRail(r *http.Request, path string) (http.Handler, bool) {
	if path == "/api/rail" && r.Method == http.MethodGet {
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
			return nil, false // the tz window needs the me cache — Lane C answers
		}
		return http.HandlerFunc(reg.serveRailJSON), true
	}
	return nil, false
}

// serveRailJSON answers GET /api/rail (rail.ts:72-169) over the mirror.
func (reg *Registry) serveRailJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, okCtx := reg.loadSadhanaCtx(ctx)
	if !okCtx {
		notFound(w) // the gated path always carries the me-cache — the belt
		return
	}
	db := reg.store.DB()

	var b strings.Builder
	b.WriteString(`{"projects":[`)

	// projects (rail.ts:78-84): live non-spark rows, updated_at DESC, LIMIT 400.
	// S08 (the owner's order F4): the rail is planned ACTIVE work — the
	// archived STAGE joins spark in the exclusion (an out-of-production
	// clue lives on the dashboard's 6th box + the projects page's Archived
	// group, not the rail).
	rows, err := db.QueryContext(ctx,
		`SELECT id, title, status, due_date FROM projects
		 WHERE user_id = ? AND deleted_at IS NULL AND status NOT IN ('spark','archived')
		   AND (archived_state IS NULL OR archived_state != 'offline')
		 ORDER BY updated_at DESC LIMIT 400`, user)
	if err != nil {
		http.Error(w, "localapi: rail projects", http.StatusInternalServerError)
		return
	}
	first := true
	for rows.Next() {
		var id, title, status string
		var due sql.NullString
		if err := rows.Scan(&id, &title, &status, &due); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail projects scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(title))
		b.WriteString(`,"status":`)
		b.WriteString(jsonStr(status))
		b.WriteString(`,"due_date":`)
		b.WriteString(nullStrJSON(due))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"sparks":[`)

	// sparks (rail.ts:85-93): the Ideas shelf window, LIMIT 400.
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, folder_id FROM projects
		 WHERE user_id = ? AND deleted_at IS NULL AND status = 'spark'
		   AND (archived_state IS NULL OR archived_state != 'offline')
		 ORDER BY updated_at DESC LIMIT 400`, user)
	if err != nil {
		http.Error(w, "localapi: rail sparks", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var id, title string
		var folder sql.NullString
		if err := rows.Scan(&id, &title, &folder); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail sparks scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(title))
		b.WriteString(`,"folder_id":`)
		b.WriteString(nullStrJSON(folder))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"sparkFolders":[`)

	// sparkFolders (rail.ts:94-98).
	rows, err = db.QueryContext(ctx,
		`SELECT id, name, icon FROM spark_folders WHERE user_id = ?
		 ORDER BY sort_order, name COLLATE NOCASE`, user)
	if err != nil {
		http.Error(w, "localapi: rail sparkFolders", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var id, name string
		var icon sql.NullString
		if err := rows.Scan(&id, &name, &icon); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail sparkFolders scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"name":`)
		b.WriteString(jsonStr(name))
		b.WriteString(`,"icon":`)
		b.WriteString(nullStrJSON(icon))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"folders":[`)

	// folders (rail.ts:99-106): the note folders + the live note counts.
	rows, err = db.QueryContext(ctx,
		`SELECT f.id, f.name, f.icon,
		        (SELECT COUNT(*) FROM vault_notes n WHERE n.folder_id = f.id AND n.deleted_at IS NULL) AS note_count
		 FROM note_folders f WHERE f.user_id = ?
		 ORDER BY f.sort_order, f.name COLLATE NOCASE`, user)
	if err != nil {
		http.Error(w, "localapi: rail folders", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var id, name string
		var icon sql.NullString
		var noteCount int64
		if err := rows.Scan(&id, &name, &icon, &noteCount); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail folders scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"name":`)
		b.WriteString(jsonStr(name))
		b.WriteString(`,"icon":`)
		b.WriteString(nullStrJSON(icon))
		b.WriteString(`,"note_count":`)
		b.WriteString(strconv.FormatInt(noteCount, 10))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"notes":[`)

	// notes (rail.ts:107-112): the vault cards, 40 newest.
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, icon, folder_id, starred, updated_at FROM vault_notes
		 WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY updated_at DESC LIMIT 40`, user)
	if err != nil {
		http.Error(w, "localapi: rail notes", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var id, title, updated string
		var icon, folder sql.NullString
		var starred int64
		if err := rows.Scan(&id, &title, &icon, &folder, &starred, &updated); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail notes scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(title))
		b.WriteString(`,"icon":`)
		b.WriteString(nullStrJSON(icon))
		b.WriteString(`,"folder_id":`)
		b.WriteString(nullStrJSON(folder))
		b.WriteString(`,"starred":`)
		b.WriteString(strconv.FormatInt(starred, 10))
		b.WriteString(`,"updated_at":`)
		b.WriteString(jsonStr(updated))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"todos":[`)

	// todos (rail.ts:113-120): the sadhana window, 60 rows.
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, done, due_date, quadrant FROM sadhana_tasks
		 WHERE user_id = ? AND deleted_at IS NULL
		 ORDER BY done ASC, (due_date IS NULL), due_date ASC, position ASC LIMIT 60`, user)
	if err != nil {
		http.Error(w, "localapi: rail todos", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var id, title string
		var due sql.NullString
		var done, quadrant int64
		if err := rows.Scan(&id, &title, &done, &due, &quadrant); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail todos scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(title))
		b.WriteString(`,"done":`)
		b.WriteString(strconv.FormatInt(done, 10))
		b.WriteString(`,"due_date":`)
		b.WriteString(nullStrJSON(due))
		b.WriteString(`,"quadrant":`)
		b.WriteString(strconv.FormatInt(quadrant, 10))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"todoNames":[`)

	// todoNames (rail.ts:121-123): the quadrant names + accents.
	rows, err = db.QueryContext(ctx,
		`SELECT quadrant, name, accent_color FROM sadhana_quadrant_names WHERE user_id = ?`, user)
	if err != nil {
		http.Error(w, "localapi: rail todoNames", http.StatusInternalServerError)
		return
	}
	first = true
	for rows.Next() {
		var name string
		var quadrant int64
		var accent sql.NullString
		if err := rows.Scan(&quadrant, &name, &accent); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail todoNames scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"quadrant":`)
		b.WriteString(strconv.FormatInt(quadrant, 10))
		b.WriteString(`,"name":`)
		b.WriteString(jsonStr(name))
		b.WriteString(`,"accent_color":`)
		b.WriteString(nullStrJSON(accent))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`],"todoOrder":`)

	// todoOrder (rail.ts:165): parseQuadrantOrder(user.sadhana_quadrant_order)
	// — the ONE users-row value the mirror carries (the sync_state_markers
	// pseudo-collection, store.GetSadhanaQuadrantOrder + the sadhana lane's
	// own parser).
	orderRaw, _ := reg.store.GetSadhanaQuadrantOrder(ctx)
	order := parseQuadrantOrder(orderRaw)
	b.WriteString(`[`)
	for i, q := range order {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(strconv.Itoa(q))
	}
	b.WriteString(`]`)

	// tasks (rail.ts:126-133) — the Coming-up list over the mirror v9's
	// tasks table (decision 135's close). The window's day bounds are the
	// USER's timezone (todayIn — the me-cache's tz, the sadhanaCtx pattern;
	// the M7-era arm had no rows to bound, so the ctx never loaded).
	b.WriteString(`,"tasks":[`)
	{
		rows, terr := db.QueryContext(ctx,
			`SELECT t.id, t.title, t.due_date, t.project_id FROM tasks t
			 JOIN projects p ON p.id = t.project_id
			 WHERE p.user_id = ? AND p.deleted_at IS NULL AND p.type = 'client'
			   AND t.due_date IS NOT NULL AND t.due_date >= ? AND t.due_date <= ?
			 ORDER BY t.due_date ASC LIMIT 15`, user, bctx.today, addIsoDays(bctx.today, 14))
		if terr != nil {
			http.Error(w, "localapi: rail tasks", http.StatusInternalServerError)
			return
		}
		firstTask := true
		for rows.Next() {
			var id, title, due, projectID string
			if err := rows.Scan(&id, &title, &due, &projectID); err != nil {
				rows.Close()
				http.Error(w, "localapi: rail tasks scan", http.StatusInternalServerError)
				return
			}
			if !firstTask {
				b.WriteString(",")
			}
			firstTask = false
			b.WriteString(`{"id":`)
			b.WriteString(jsonStr(id))
			b.WriteString(`,"title":`)
			b.WriteString(jsonStr(title))
			b.WriteString(`,"due_date":`)
			b.WriteString(jsonStr(due))
			b.WriteString(`,"project_id":`)
			b.WriteString(jsonStr(projectID))
			b.WriteString(`}`)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail tasks walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}
	b.WriteString(`]`)

	// projectTasks (rail.ts:143-159): each live project's progress-BOX dev
	// tasks, priority-first like the board. NO LIMIT (the S188 uncap).
	rows, err = db.QueryContext(ctx,
		`SELECT t.id, t.title, t.status, t.project_id FROM dev_tasks t
		 JOIN projects p ON p.id = t.project_id
		 WHERE p.user_id = ? AND p.deleted_at IS NULL
		   AND p.status NOT IN ('spark','archived') AND (p.archived_state IS NULL OR p.archived_state != 'offline')
		   AND t.status IN ('idea','bug','planned','in_progress','done')
		 ORDER BY CASE t.priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END,
		          t.sort_order, t.created_at DESC`, user)
	if err != nil {
		http.Error(w, "localapi: rail projectTasks", http.StatusInternalServerError)
		return
	}
	first = true
	b.WriteString(`,"projectTasks":[`)
	for rows.Next() {
		var id, title, status, projectID string
		if err := rows.Scan(&id, &title, &status, &projectID); err != nil {
			rows.Close()
			http.Error(w, "localapi: rail projectTasks scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(id))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(title))
		b.WriteString(`,"status":`)
		b.WriteString(jsonStr(status))
		b.WriteString(`,"project_id":`)
		b.WriteString(jsonStr(projectID))
		b.WriteString(`}`)
	}
	rows.Close()
	b.WriteString(`]}`)

	railJSON(w, b.String())
}
