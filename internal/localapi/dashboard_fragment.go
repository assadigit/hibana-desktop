package localapi

// dashboard_fragment.go — M9b (the M9 re-evaluation's honest split, executed):
// THE DASHBOARD FRAGMENT ARM — GET /api/dashboard's htmx surface, owned at
// Lane B now that the dashboard PAGE is a bundled island document (decision
// 134's page-tier blocker lifted by the M9 chrome; the S15 law flips with
// the bundled page). The parity source is dashboard.ts's isHtmx branch
// (61-743) @ the pin dae2fc6 — the M7 JSON arm's own file gained the
// fragment half.
//
// THE HONEST DEGRADATIONS (the M7 JSON arm's own, carried into the
// fragment; RECON §38.1 + the M9b record — never fabricated, never an
// error):
//   - solvedThisWeek answers 0 (hurdles unmirrored — the chip renders
//     only when > 0);
//   - the P-signal backlog/hurdles arms answer 0 (backlog_docs unmirrored
//     — the web's own .catch(() => []) shape);
//   - the section order/visibility reads the DEFAULT (todo, projects,
//     notebook, activity — the users-row dash_show_*/dash_order prefs do
//     not travel through the sync scopes; the web's own Settings page is
//     the online surface that owns them).
//
// The JSON arm + the resume seed stay dashboard.go's (M7).

import (
        "context"
        "database/sql"
        "net/http"
        "strings"
        "time"
)

// lookupDashboardFragment owns the fragment arm (GET /api/dashboard with
// HX-Request): warm mirror + the me-cache (the render ctx's lang).
func (reg *Registry) lookupDashboardFragment(r *http.Request) (http.Handler, bool) {
        if r.URL.Path != "/api/dashboard" || r.Method != http.MethodGet {
                return nil, false
        }
        if r.Header.Get("HX-Request") == "" {
                return nil, false
        }
        if !reg.store.MirrorWarm(r.Context()) {
                return nil, false // G8 cold passthrough
        }
        if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
                return nil, false // the fragment render needs the me cache's lang
        }
        return http.HandlerFunc(reg.serveDashboardFragment), true
}

// dashFragData is the fragment's whole read set (dashboard.ts:66-150's
// queries — the arms the fragment renders; the JSON-only urgent queries
// stay the JSON arm's).
type dashFragData struct {
        user      string
        byStatus  map[string]int64 // the counts per stage (CAROUSEL keys)
        recent    []*dashProjectRow
        active    []*dashProjectRow // the stage-box feed (P5.1: capped 48)
        vaultZero bool              // zero active vault notes → the banner
        notes     []qnRow           // the notebook widget's feed (capped 20)
        noteTotal int
        todoTasks []*dashTodoTask
        todoNames map[int]dashTodoQuadrant
        stale     []*dashProjectRow // the S72 nudge (capped 3)
        ov        ovCounts
        ovRecent  [4][]ovTask
        order     []int // the stored quadrant order (the sync_state marker)
}

// serveDashboardFragment answers GET /api/dashboard's htmx arm: the h1 +
// the sections in the render order (dashboard.ts:663-740).
func (reg *Registry) serveDashboardFragment(w http.ResponseWriter, r *http.Request) {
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
        d := reg.dashFragRead(ctx, user, bctx)
        lang := bctx.lang

        // The P-signals (dashboard.ts:167-200): the dev_tasks arms over the
        // mirrored table; the backlog/hurdles arms the honest zeros.
        sig := map[string]*dashSignals{}
        for _, p := range d.active {
                sig[p.ID] = &dashSignals{}
        }
        if len(sig) > 0 {
                ids := make([]any, 0, len(d.active))
                for _, p := range d.active {
                        ids = append(ids, p.ID)
                }
                ph := placeholders(len(ids))
                rows, err := reg.store.DB().QueryContext(ctx,
                        `SELECT project_id, status, COUNT(*) AS n FROM dev_tasks
                     WHERE project_id IN (`+ph+`) AND status IN ('bug','idea') GROUP BY project_id, status`, ids...)
                if err == nil {
                        for rows.Next() {
                                var pid, st string
                                var n int
                                if err := rows.Scan(&pid, &st, &n); err == nil {
                                        if s := sig[pid]; s != nil {
                                                if st == "bug" {
                                                        s.Bugs = n
                                                } else if st == "idea" {
                                                        s.Ideas = n
                                                }
                                        }
                                }
                        }
                        rows.Close()
                }
        }

        // The section renderers (dashboard.ts:560-660's sections map).
        todoSection := reg.dashTodoSectionHTML(ctx, d, bctx, lang)
        projectsSection := dashProjectsSectionHTML(d, sig, lang, time.Now())
        notebookSection := reg.dashNotebookSectionHTML(ctx, user, lang)
        activitySection := dashActivitySectionHTML(d, lang, time.Now())

        // The render order (dashboard.ts:662-674): the DEFAULT set — the
        // users-row dash_order/dash_show_* prefs do not travel (the recorded
        // degradation); the todo-before-projects correction is a no-op on the
        // default order.
        sections := []string{todoSection, projectsSection, notebookSection, activitySection}

        out := strings.Join(sections, "")
        if out == "" {
                // the S181 zero page — the same quiet register (unreachable on the
                // default set; kept for the shape parity).
                out = `<section class="dash-empty" role="status">
            <p class="dash-empty-text">` + t(lang, "Nothing on your dashboard — enable a section in Settings → View options.", "پیشخوان خالی است — یک بخش را در تنظیمات ← گزینه‌های نمایش روشن کن.") + `</p>
            <a class="dash-empty-action" href="/settings.html">` + t(lang, "Open settings", "باز کردن تنظیمات") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
          </section>`
        }

        // The vault banner rides FIRST (S59): renders ONLY while the user has
        // zero active vault notes.
        vaultBanner := ""
        if d.vaultZero {
                vaultBanner = dashVaultBannerHTML(lang)
        }

        // The page h1 (S181): first node of every htmx response so the swap
        // can never orphan it.
        pageH1 := `<h1>` + t(lang, "Dashboard", "پیشخوان") + `</h1>`
        serveHTML(w, pageHost1(pageH1)+vaultBanner+out)
}

// dashFragRead runs the fragment's read set (dashboard.ts:66-150's queries
// + the S06 quadrant marker).
func (reg *Registry) dashFragRead(ctx context.Context, user string, bctx sadhanaCtx) *dashFragData {
        d := &dashFragData{user: user, byStatus: map[string]int64{}}
        db := reg.store.DB()
        live := `(archived_state IS NULL OR archived_state != 'offline')`

        // byStatus (dashboard.ts:69-72).
        rows, err := db.QueryContext(ctx,
                `SELECT status, COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+` GROUP BY status`, user)
        if err == nil {
                for rows.Next() {
                        var st string
                        var n int64
                        if err := rows.Scan(&st, &n); err == nil {
                                d.byStatus[st] = n
                        }
                }
                rows.Close()
        }

        // recent (dashboard.ts:73-76): the activity feed (10).
        // active (dashboard.ts:80-83): the stage-box feed (48 cap, stages only).
        const projCols = `id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id`
        if rows, err := db.QueryContext(ctx,
                `SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+` ORDER BY updated_at DESC LIMIT 10`, user); err == nil {
                d.recent = scanDashProjects(rows)
        }
        if rows, err := db.QueryContext(ctx,
                `SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
                 AND status IN ('spark','planning','queued','developing','awaiting_dev','operational') ORDER BY updated_at DESC LIMIT 48`, user); err == nil {
                d.active = scanDashProjects(rows)
        }

        // vaultNoteRows (dashboard.ts:95-98): zero active notes → the banner.
        var vaultN int
        if err := db.QueryRowContext(ctx,
                `SELECT COUNT(*) AS n FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL`, user).Scan(&vaultN); err == nil {
                d.vaultZero = vaultN == 0
        }

        // notes + noteTotal (dashboard.ts:99-108): the widget's feed + the count.
        d.notes = reg.qnWidgetNotes(ctx, user)
        d.noteTotal = reg.qnCountNotes(ctx, user)

        // todoTasks (dashboard.ts:103-111): the open tasks, pinned → newest.
        if rows, err := db.QueryContext(ctx,
                `SELECT id, quadrant, title, note, due_date, done, pinned, progress FROM sadhana_tasks
         WHERE user_id = ? AND done = 0 AND deleted_at IS NULL AND cleared_at IS NULL
         ORDER BY pinned DESC, created_at DESC, updated_at DESC`, user); err == nil {
                d.todoTasks = scanDashTodoTasks(rows)
        }

        // todoNames (dashboard.ts:112-114): the quadrant names row.
        d.todoNames = map[int]dashTodoQuadrant{}
        if nrows, err := db.QueryContext(ctx,
                `SELECT quadrant, name, subtitle, icon_id, accent_color FROM sadhana_quadrant_names WHERE user_id = ?`, user); err == nil {
                for nrows.Next() {
                        var q int
                        var name string
                        var subtitle, iconID, accent sql.NullString
                        if err := nrows.Scan(&q, &name, &subtitle, &iconID, &accent); err == nil {
                                dq := dashTodoQuadrant{Quadrant: q, Name: name}
                                if subtitle.Valid {
                                        dq.Subtitle = subtitle.String
                                }
                                if iconID.Valid {
                                        dq.IconID = iconID.String
                                }
                                if accent.Valid {
                                        dq.AccentColor = accent.String
                                }
                                d.todoNames[q] = dq
                        }
                }
                nrows.Close()
        }

        // stale (dashboard.ts:149-158): the S72 nudge, oldest 3.
        if rows, err := db.QueryContext(ctx,
                `SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id
         FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
           AND status IN ('planning','queued','developing')
           AND updated_at < ? ORDER BY updated_at ASC LIMIT 3`, user, staleCutoffIso()); err == nil {
                d.stale = scanDashProjects(rows)
        }

        // the overview (S124): the donut + boxes feed.
        d.ov, d.ovRecent = reg.loadOverviewData(ctx, user)

        // the quadrant order (the S06 marker — the sync_state family).
        d.order = defaultQuadrantOrder
        if raw, err := reg.store.GetSadhanaQuadrantOrder(ctx); err == nil && raw != "" {
                d.order = parseQuadrantOrder(raw)
        }
        return d
}

// scanDashProjects drains a full projects SELECT (the 20-column SELECT *
// order) into rows.
func scanDashProjects(rows *sql.Rows) []*dashProjectRow {
        if rows == nil {
                return nil
        }
        defer rows.Close()
        var out []*dashProjectRow
        for rows.Next() {
                var p dashProjectRow
                var progress sql.NullInt64
                var archivedState, clientName, dueDate, folderID, logoPath, deletedAt, pinnedAt, coverShot sql.NullString
                if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status, &p.SortOrder, &p.LatestNote,
                        &progress, &archivedState, &clientName, &dueDate, &p.RemindersEnabled, &folderID, &logoPath,
                        &p.CreatedAt, &p.UpdatedAt, &deletedAt, &pinnedAt, &coverShot); err != nil {
                        return out
                }
                p.ProgressPercent = progress
                p.ArchivedState = archivedState
                p.ClientName = clientName
                p.DueDate = dueDate
                p.FolderID = folderID
                p.LogoPath = logoPath
                p.DeletedAt = deletedAt
                p.PinnedAt = pinnedAt
                p.CoverShotID = coverShot
                out = append(out, &p)
        }
        return out
}

// scanDashTodoTasks drains the lean task feed.
func scanDashTodoTasks(rows *sql.Rows) []*dashTodoTask {
        if rows == nil {
                return nil
        }
        defer rows.Close()
        var out []*dashTodoTask
        for rows.Next() {
                var t dashTodoTask
                var due sql.NullString
                if err := rows.Scan(&t.ID, &t.Quadrant, &t.Title, &t.Note, &due, &t.Done, &t.Pinned, &t.Progress); err != nil {
                        return out
                }
                if due.Valid {
                        t.DueDate = due.String
                }
                out = append(out, &t)
        }
        return out
}

// pageHost1 is the h1 node's own helper (kept for the template's shape).
func pageHost1(h1 string) string { return h1 }
