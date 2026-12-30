package localapi

// dashboard_fragment.go — M9b (the M9 re-evaluation's honest split, executed):
// THE DASHBOARD FRAGMENT ARM — GET /api/dashboard's htmx surface, owned at
// Lane B now that the dashboard PAGE is a bundled island document (decision
// 134's page-tier blocker lifted by the M9 chrome; the S15 law flips with
// the bundled page). The parity source is dashboard.ts's isHtmx branch
// (61-743) @ the pin dae2fc6 — the M7 JSON arm's own file gained the
// fragment half.
//
// THE HONEST RECORDS (re-written to the M16 truth by the M26 audit's
// four-way truth split, 2026-12-17 — the M7-era zeros below closed at
// M16; the one real degrade stays honestly named):
//   - solvedThisWeek answers the REAL 7-day count since the M16 flip (the
//     v10 hurdles mirror — decision 145's recorded revisit, "the zeros
//     then close"; the render keeps its own > 0 gate);
//   - the P-signal backlog/hurdles arms are WEB PARITY, not a degrade (the
//     S115 retirement — the web's own fragment renders only the bug
//     bubble; the sigBl/sigH rows are fetched-then-unrendered, the
//     §38.1 shape — never "unmirrored": both tables ARE in the
//     mirror since v10);
//   - WEB-13 (the owner's #12): the section order/visibility reads the
//     COMPOSED prefs (the cached settings_overview + the seats — the same
//     truth serveSettingsGet serves) — the D-172=A default-only degrade
//     RETIRES with the Settings → Dashboard tab's honest drag list; the
//     0022 stale column default renders the canonical order (the guard).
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

// dashFragData is the fragment's whole read set (the dashboard's
// queries — the arms the fragment renders; the JSON-only urgent queries
// stay the JSON arm's).
type dashFragData struct {
	user        string
	byStatus    map[string]int64 // the counts per stage (CAROUSEL keys — archived included, the S08 sixth)
	recent      []*dashProjectRow
	active      []*dashProjectRow // the stage-box feed (P5.1: capped 48; the ACTIVE stages — archived rides its own fetch)
	archived    []*dashProjectRow // S08/F4: the Archived box's OWN fetch (status='archived', updated_at DESC LIMIT 8)
	showCheckin bool              // S08/F5: users.dash_show_checkin (default ON; the overview cache + seats' composed truth — 0 = strip + due query both dark)
	vaultZero   bool              // zero active vault notes → the banner
	notes       []qnRow           // the notebook widget's feed (capped 20)
	noteTotal   int
	todoTasks   []*dashTodoTask
	todoNames   map[int]dashTodoQuadrant
	checkin     []*dashCheckinRow // the P&T S3 due list (oldest first — the reminder panel's feed)
	ov          ovCounts
	ovRecent    [4][]ovTask
	order       []int // the stored quadrant order (the sync_state marker)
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
	now := time.Now()
	d := reg.dashFragRead(ctx, user, bctx, now)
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
	projectsSection := dashProjectsSectionHTML(d, sig, lang, now)
	notebookSection := reg.dashNotebookSectionHTML(ctx, user, lang)
	activitySection := dashActivitySectionHTML(d, lang, now)
	sections := map[string]string{
		"todo": todoSection, "projects": projectsSection,
		"notebook": notebookSection, "activity": activitySection,
	}

	// WEB-13 (the owner's #12): the section order/visibility reads the
	// COMPOSED prefs now — the cached overview + the seats (the same truth
	// serveSettingsGet serves); the D-172=A default-only degrade retires
	// with the Settings → Dashboard tab's honest drag list. The forced
	// todo-before-projects splice RETIRES; ONE guard keeps the DEFAULT look
	// stable: the 0022 column DEFAULT ('header,projects,notebook,activity')
	// predates the To-Do section — it carries no 'todo', so honoring it
	// verbatim would append To-Do LAST for every fresh account. The stale
	// default is treated as UNSET (the canonical order renders); any OTHER
	// stored order is the owner's own truth.
	prefs, prefsOK := reg.cachedPrefs(ctx)
	if !prefsOK {
		// the born defaults (the migrations' own DEFAULTs — every section
		// visible, the canonical order, the header + the banner allowed).
		prefs = settingsPrefs{
			DashShowHeader: 1, DashShowProject: 1, DashShowTodo: 1,
			DashShowNotebk: 1, DashShowActivty: 1, DashShowCheckin: 1,
			DashShowVault: 1,
		}
	}
	all := []string{"todo", "projects", "notebook", "activity"}
	showFor := map[string]int64{
		"todo": prefs.DashShowTodo, "projects": prefs.DashShowProject,
		"notebook": prefs.DashShowNotebk, "activity": prefs.DashShowActivty,
	}
	visible := map[string]bool{}
	for _, id := range all {
		visible[id] = showFor[id] != 0
	}
	const staleDefaultOrder = "header,projects,notebook,activity"
	orderedSource := strings.Join(all, ",")
	if stored := strings.TrimSpace(prefs.DashOrder); stored != "" && stored != staleDefaultOrder {
		orderedSource = stored
	}
	ordered := map[string]bool{}
	var orderedList []string
	for _, part := range strings.Split(orderedSource, ",") {
		s := strings.TrimSpace(part)
		if _, known := sections[s]; !known || ordered[s] {
			continue // the allowlist + the dedupe (dashboard.ts's own filter)
		}
		ordered[s] = true
		orderedList = append(orderedList, s)
	}
	// renderOrder = ordered∩visible, then the visible members the order
	// never named (ALL's own order) — dashboard.ts's renderOrder law.
	var renderOrder []string
	for _, id := range orderedList {
		if visible[id] {
			renderOrder = append(renderOrder, id)
		}
	}
	for _, id := range all {
		if visible[id] && !ordered[id] {
			renderOrder = append(renderOrder, id)
		}
	}

	out := ""
	for _, id := range renderOrder {
		out += sections[id]
	}
	if len(renderOrder) == 0 {
		// the S181 zero page — the same quiet register.
		out = `<section class="dash-empty" role="status">
            <p class="dash-empty-text">` + t(lang, "Nothing on your dashboard — enable a section in Settings → View options.", "پیشخوان خالی است — یک بخش را در تنظیمات ← گزینه‌های نمایش روشن کن.") + `</p>
            <a class="dash-empty-action" href="/settings.html">` + t(lang, "Open settings", "باز کردن تنظیمات") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
          </section>`
	}

	// The vault banner rides FIRST (S59 → WEB-13 the owner's #12): the
	// banner keys off the account-level row (dash_show_vault, migration
	// 0089) INSTEAD of vaultCount-only — the Settings → Dashboard tab owns
	// the truth now; the per-browser localStorage "not now" dismissal stays
	// browser-local (the inline script).
	vaultBanner := ""
	if d.vaultZero && prefs.DashShowVault != 0 {
		vaultBanner = dashVaultBannerHTML(lang)
	}

	// The page h1 (S181 → WEB-13 the drift fix): dash_show_header gates the
	// h1 again — the toggle was dead since S181 made the h1 unconditional
	// (nothing consumed the column; the Settings row PATCHed a no-op). The
	// Dashboard tab's "Dashboard header" row is honest once more: off = the
	// h1 hidden. The h1 keeps its own law (the first node of every swap).
	// M31/S3 (item 2, D-173=A named-only): the DESKTOP-OWNED Kanban back link
	// is REMOVED from the fragment too — the home flip (item 1, the same
	// session) made the dashboard the app's own home, so the "← Kanban"
	// affordance atop it is redundant (the rail carries the Kanban entry;
	// /kanban keeps its own path).
	pageH1 := ""
	if prefs.DashShowHeader != 0 {
		pageH1 = `<h1>` + t(lang, "Dashboard", "پیشخوان") + `</h1>`
	}
	serveHTML(w, pageHost1(pageH1)+vaultBanner+out)
}

// dashFragRead runs the fragment's read set (dashboard.ts:66-150's queries
// + the S06 quadrant marker + the P&T S3 check-in due list).
func (reg *Registry) dashFragRead(ctx context.Context, user string, bctx sadhanaCtx, now time.Time) *dashFragData {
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
	// The column list mirrors SELECT *'s own order INCLUDING the 0079 column
	// (last_checked_at LAST — the P&T corrective round's stage rows read it:
	// "Checked {x}" for stamped projects, "Updated {x}" for never-checked ones).
	const projCols = `id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id, last_checked_at`
	if rows, err := db.QueryContext(ctx,
		`SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+` ORDER BY updated_at DESC LIMIT 10`, user); err == nil {
		d.recent = scanDashProjects(rows)
	}
	if rows, err := db.QueryContext(ctx,
		`SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
                 AND status IN ('spark','planning','queued','developing','awaiting_dev','operational') ORDER BY updated_at DESC LIMIT 48`, user); err == nil {
		d.active = scanDashProjects(rows)
	}
	// S08 (the owner's order F4): the Archived box's OWN fetch — status='archived'
	// rows, latest first, capped at the stage-box window (8) exactly like the
	// active stages' recentBox slice; the archived_state guard stays
	// (cold-storage-offline rows never surface anywhere — the two-tier
	// model). No row data changes at ship: the stage is born empty.
	if rows, err := db.QueryContext(ctx,
		`SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND status = 'archived' AND `+live+` ORDER BY updated_at DESC LIMIT 8`, user); err == nil {
		d.archived = scanDashProjects(rows)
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

	// the overview (S124): the donut + boxes feed — P&T pack (Session 4): the
	// dashboard asks for FIVE previews per category (the pack's ceiling; the
	// projects home + the ov-tasks page keep S126's own 3 — one loader, one
	// ordering, one scope, only the cap differs).
	d.ov, d.ovRecent = reg.loadOverviewData(ctx, user, 5)

	// the check-in due list (P&T S3): oldest first, the five lifecycle
	// stages only (the corrective round's recorded scope — sparks AND
	// the S08 archived stage stay out BY CONSTRUCTION: archived projects
	// never nag), the 14-day rule — the reminder panel's own feed
	// (checkin_render.go).
	// S08 (the owner's order F5 — dash_show_checkin, default ON): when the
	// pref is 0 the whole feature is DARK on the dashboard — no strip (not
	// even the quiet caught-up line) and NO due query. The TIMER model is
	// untouched: project-page visits still stamp last_checked_at and the
	// 14-day rule keeps running silently, so re-enabling shows the TRUE
	// accumulated due list.
	d.showCheckin = reg.dashShowCheckin(ctx)
	if d.showCheckin {
		d.checkin = reg.loadCheckinRows(ctx, user, now)
	}

	// the quadrant order (the S06 marker — the sync_state family).
	d.order = defaultQuadrantOrder
	if raw, err := reg.store.GetSadhanaQuadrantOrder(ctx); err == nil && raw != "" {
		d.order = parseQuadrantOrder(raw)
	}
	return d
}

// scanDashProjects drains a full projects SELECT (the 21-column SELECT *
// order, last_checked_at LAST — the 0079 ALTER's own position) into rows.
func scanDashProjects(rows *sql.Rows) []*dashProjectRow {
	if rows == nil {
		return nil
	}
	defer rows.Close()
	var out []*dashProjectRow
	for rows.Next() {
		var p dashProjectRow
		var progress sql.NullInt64
		var archivedState, clientName, dueDate, folderID, logoPath, deletedAt, pinnedAt, coverShot, lastChecked sql.NullString
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status, &p.SortOrder, &p.LatestNote,
			&progress, &archivedState, &clientName, &dueDate, &p.RemindersEnabled, &folderID, &logoPath,
			&p.CreatedAt, &p.UpdatedAt, &deletedAt, &pinnedAt, &coverShot, &lastChecked); err != nil {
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
		p.LastCheckedAt = lastChecked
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
