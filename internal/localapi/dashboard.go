package localapi

// dashboard.go — M7 (offline-1to1 Phase 3 Tier 2, spec §3.3 + the audit's
// G5 row 5 + PARITY rows 205/206): the dashboard's aggregate READ MODEL
// owned at Lane B on a warm mirror — the tier's thin-read contract for the
// app's second-biggest aggregate surface.
//
// Parity source (the repo's own files @ the pin b6e32f80):
// src/routes/dashboard.ts:61-172 (the JSON arm's queries) + :757-792 (the
// resume seed). THE ARMS:
//
//   - GET /api/dashboard, the JSON arm (`return await etag(c, c.json(data))`,
//     dashboard.ts:744): {counts, recent, recents, solvedThisWeek, notes,
//     urgent, urgentTotal} over projects + dev_tasks + quick_notes — every
//     source table mirrored. solvedThisWeek — THE M16 FLIP (the honest
//     re-write of this block's M7-era record, 2026-12-17): the hurdles
//     table IS mirrored since v10, so the local arm answers the REAL count
//     of hurdles solved in the last 7 days (dashboard.ts:85-88 — decision
//     145's recorded revisit, "the zeros then close"; the number feeds
//     exactly one chip and one JSON field; the battery's fixture pins the
//     parity). RECON §38.1, decision 134.
//   - GET /api/dashboard's htmx FRAGMENT arm (HX-Request) is NOT owned:
//     the S15/S19/S20 htmx-arm law — fragments are web-page surfaces,
//     owned only when a BUNDLED page drives them (the S24 spark shelf +
//     the M6 twins). The dashboard page is a gateway page this tier
//     (decision 134 — its interaction layer lives in the web shell), so
//     its fragment rides Lane C exactly as before.
//   - GET /api/dashboard/resume-seed (dashboard.ts:757-792 — bare c.json,
//     no validator): {entries, progress} over projects + vault_notes +
//     dev_tasks — every table mirrored; the arm owns cleanly, no
//     degradation.
//
// The P-signal queries (sigBlRows/sigHRows over backlog_docs + hurdles)
// are NEVER the local arm's to run: their results do not render anywhere
// (S115 retired the meta line; only the bug bubble renders, and it reads
// dev_tasks) — this is WEB PARITY, not an unmirrored gap (the tables ARE
// in the mirror since v10; the web's own sigBl/sigH rows are
// fetched-then-unrendered, so the local arm's omission is the same shape
// the web itself takes).
// Recorded so a future re-port does not "helpfully" add them (the §37.2
// ov-tasks precedent).

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// dashProjectRow is one recent/recents row: the FULL projects row the
// server's SELECT * emits — the 20 columns in the table's own order, NO
// tags array (only GET /api/projects appends tags; the dashboard's rows
// are the raw rows, dashboard.ts:73-83).
type dashProjectRow struct {
	ID               string
	UserID           string
	Title            string
	Description      string
	Type             string
	Status           string
	SortOrder        int64
	LatestNote       string
	ProgressPercent  sql.NullInt64
	ArchivedState    sql.NullString
	ClientName       sql.NullString
	DueDate          sql.NullString
	RemindersEnabled int64
	FolderID         sql.NullString
	LogoPath         sql.NullString
	CreatedAt        string
	UpdatedAt        string
	DeletedAt        sql.NullString
	PinnedAt         sql.NullString
	CoverShotID      sql.NullString
	// P&T D1: the 0079 column rides the SELECT * order LAST (the ALTER's own
	// position — the JSON key order is part of the contract).
	LastCheckedAt sql.NullString
}

// dashProjectJSON renders one row exactly as the server's JSON.stringify
// does: the SELECT * column order, nulls as nulls (jsonStr for text,
// plain digits for integers).
func dashProjectJSON(p *dashProjectRow) string {
	var b strings.Builder
	b.WriteString(`{"id":`)
	b.WriteString(jsonStr(p.ID))
	b.WriteString(`,"user_id":`)
	b.WriteString(jsonStr(p.UserID))
	b.WriteString(`,"title":`)
	b.WriteString(jsonStr(p.Title))
	b.WriteString(`,"description":`)
	b.WriteString(jsonStr(p.Description))
	b.WriteString(`,"type":`)
	b.WriteString(jsonStr(p.Type))
	b.WriteString(`,"status":`)
	b.WriteString(jsonStr(p.Status))
	b.WriteString(`,"sort_order":`)
	b.WriteString(strconv.FormatInt(p.SortOrder, 10))
	b.WriteString(`,"latest_note":`)
	b.WriteString(jsonStr(p.LatestNote))
	b.WriteString(`,"progress_percent":`)
	b.WriteString(nullIntJSON(p.ProgressPercent))
	b.WriteString(`,"archived_state":`)
	b.WriteString(nullStrJSON(p.ArchivedState))
	b.WriteString(`,"client_name":`)
	b.WriteString(nullStrJSON(p.ClientName))
	b.WriteString(`,"due_date":`)
	b.WriteString(nullStrJSON(p.DueDate))
	b.WriteString(`,"reminders_enabled":`)
	b.WriteString(strconv.FormatInt(p.RemindersEnabled, 10))
	b.WriteString(`,"folder_id":`)
	b.WriteString(nullStrJSON(p.FolderID))
	b.WriteString(`,"logo_path":`)
	b.WriteString(nullStrJSON(p.LogoPath))
	b.WriteString(`,"created_at":`)
	b.WriteString(jsonStr(p.CreatedAt))
	b.WriteString(`,"updated_at":`)
	b.WriteString(jsonStr(p.UpdatedAt))
	b.WriteString(`,"deleted_at":`)
	b.WriteString(nullStrJSON(p.DeletedAt))
	b.WriteString(`,"pinned_at":`)
	b.WriteString(nullStrJSON(p.PinnedAt))
	b.WriteString(`,"cover_shot_id":`)
	b.WriteString(nullStrJSON(p.CoverShotID))
	b.WriteString(`,"last_checked_at":`)
	b.WriteString(nullStrJSON(p.LastCheckedAt))
	b.WriteString(`}`)
	return b.String()
}

// nullIntJSON renders a nullable integer column.
func nullIntJSON(v sql.NullInt64) string {
	if v.Valid {
		return strconv.FormatInt(v.Int64, 10)
	}
	return `null`
}

// nullStrJSON renders a nullable text column (jsonStr for the value, null
// for NULL).
func nullStrJSON(v sql.NullString) string {
	if v.Valid {
		return jsonStr(v.String)
	}
	return `null`
}

// dashNoteRow is one notes row (dashboard.ts:98-101's SELECT * over
// quick_notes — the 14-column row the S22 battery already pinned).
type dashNoteRow struct {
	ID        string
	UserID    string
	Kind      string
	Title     string
	Content   string
	DeletedAt sql.NullString
	CreatedAt string
	UpdatedAt string
	ProjectID sql.NullString
	SortOrder int64
	Color     string
	NoteDate  sql.NullString
	Sticky    int64
	Done      int64
}

// dashNoteJSON renders one quick_notes row in the qnWire order (the S22
// list arm's own shape).
func dashNoteJSON(n *dashNoteRow) string {
	var b strings.Builder
	b.WriteString(`{"id":`)
	b.WriteString(jsonStr(n.ID))
	b.WriteString(`,"user_id":`)
	b.WriteString(jsonStr(n.UserID))
	b.WriteString(`,"kind":`)
	b.WriteString(jsonStr(n.Kind))
	b.WriteString(`,"title":`)
	b.WriteString(jsonStr(n.Title))
	b.WriteString(`,"content":`)
	b.WriteString(jsonStr(n.Content))
	b.WriteString(`,"deleted_at":`)
	b.WriteString(nullStrJSON(n.DeletedAt))
	b.WriteString(`,"created_at":`)
	b.WriteString(jsonStr(n.CreatedAt))
	b.WriteString(`,"updated_at":`)
	b.WriteString(jsonStr(n.UpdatedAt))
	b.WriteString(`,"project_id":`)
	b.WriteString(nullStrJSON(n.ProjectID))
	b.WriteString(`,"sort_order":`)
	b.WriteString(strconv.FormatInt(n.SortOrder, 10))
	b.WriteString(`,"color":`)
	b.WriteString(jsonStr(n.Color))
	b.WriteString(`,"note_date":`)
	b.WriteString(nullStrJSON(n.NoteDate))
	b.WriteString(`,"sticky":`)
	b.WriteString(strconv.FormatInt(n.Sticky, 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(n.Done, 10))
	b.WriteString(`}`)
	return b.String()
}

// dashUrgentRow is one urgent arm row (dashboard.ts:143-148: id, title,
// priority, status, project_id, project_title — the JSON literal's own
// key order).
type dashUrgentRow struct {
	ID           string
	Title        string
	Priority     string
	Status       string
	ProjectID    string
	ProjectTitle string
}

// lookupDashboard owns the dashboard family's JSON reads on a warm mirror.
// The htmx fragment arm is a web-page surface (the S15 law — the gateway
// dashboard page's own htmx): HX-Request declines to Lane C.
func (reg *Registry) lookupDashboard(r *http.Request, path string) (http.Handler, bool) {
	if path == "/api/dashboard" && r.Method == http.MethodGet {
		if r.Header.Get("HX-Request") != "" {
			return nil, false // the fragment arm is the web dashboard's own surface (Lane C)
		}
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		return http.HandlerFunc(reg.serveDashboardJSON), true
	}
	if path == "/api/dashboard/resume-seed" && r.Method == http.MethodGet {
		if !reg.store.MirrorWarm(r.Context()) {
			return nil, false // G8 cold passthrough
		}
		return http.HandlerFunc(reg.serveResumeSeed), true
	}
	return nil, false
}

// serveDashboardJSON answers the route's JSON arm (dashboard.ts:61-220,
// 744): the aggregate read model over the mirrored tables.
func (reg *Registry) serveDashboardJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	live := `(archived_state IS NULL OR archived_state != 'offline')`

	// byStatus (dashboard.ts:69-72).
	// S08/F4: counts gains the archived stage — the JSON payload's
	// per-status counts (the web's dashboard.ts counts map covers all 7).
	counts := map[string]int64{"spark": 0, "planning": 0, "queued": 0, "developing": 0, "awaiting_dev": 0, "operational": 0, "archived": 0}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT status, COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+` GROUP BY status`, user)
		if err != nil {
			http.Error(w, "localapi: dashboard byStatus", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var st string
			var n int64
			if err := rows.Scan(&st, &n); err != nil {
				rows.Close()
				http.Error(w, "localapi: dashboard byStatus scan", http.StatusInternalServerError)
				return
			}
			if _, known := counts[st]; known {
				counts[st] = n
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			http.Error(w, "localapi: dashboard byStatus walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// recent (dashboard.ts:73-76) + recents (dashboard.ts:80-83, the
	// PROJECT_STAGES-capped over-fetch) — the full rows.
	const projCols = `id, user_id, title, description, type, status, sort_order, latest_note,
                progress_percent, archived_state, client_name, due_date, reminders_enabled,
                folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id,
                last_checked_at`
	scanProject := func(rows *sql.Rows) ([]dashProjectRow, error) {
		var out []dashProjectRow
		for rows.Next() {
			var p dashProjectRow
			if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status,
				&p.SortOrder, &p.LatestNote, &p.ProgressPercent, &p.ArchivedState, &p.ClientName,
				&p.DueDate, &p.RemindersEnabled, &p.FolderID, &p.LogoPath, &p.CreatedAt,
				&p.UpdatedAt, &p.DeletedAt, &p.PinnedAt, &p.CoverShotID, &p.LastCheckedAt); err != nil {
				return nil, err
			}
			out = append(out, p)
		}
		return out, rows.Err()
	}
	recent, err := func() ([]dashProjectRow, error) {
		rows, err := db.QueryContext(ctx,
			`SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+` ORDER BY updated_at DESC LIMIT 10`, user)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanProject(rows)
	}()
	if err != nil {
		http.Error(w, "localapi: dashboard recent", http.StatusInternalServerError)
		return
	}
	recents, err := func() ([]dashProjectRow, error) {
		rows, err := db.QueryContext(ctx,
			`SELECT `+projCols+` FROM projects WHERE user_id = ? AND deleted_at IS NULL AND `+live+
				` AND status IN ('planning','queued','developing','awaiting_dev','operational')
                                 ORDER BY updated_at DESC LIMIT 48`, user)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanProject(rows)
	}()
	if err != nil {
		http.Error(w, "localapi: dashboard recents", http.StatusInternalServerError)
		return
	}

	// notes (dashboard.ts:98-101) — the 20-row widget feed.
	notes, err := func() ([]dashNoteRow, error) {
		rows, err := db.QueryContext(ctx,
			`SELECT id, user_id, kind, title, content, deleted_at, created_at, updated_at, project_id, sort_order, color, note_date, sticky, done
                         FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL ORDER BY sort_order DESC, updated_at DESC LIMIT 20`, user)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []dashNoteRow
		for rows.Next() {
			var n dashNoteRow
			if err := rows.Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Content, &n.DeletedAt,
				&n.CreatedAt, &n.UpdatedAt, &n.ProjectID, &n.SortOrder, &n.Color, &n.NoteDate, &n.Sticky, &n.Done); err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, rows.Err()
	}()
	if err != nil {
		http.Error(w, "localapi: dashboard notes", http.StatusInternalServerError)
		return
	}

	// urgent + urgentTotal (dashboard.ts:143-154) — the JSON-only fields
	// (the S124 fire-strip retirement; the wire contract survives).
	urgent, urgentTotal, err := func() ([]dashUrgentRow, int64, error) {
		rows, qerr := db.QueryContext(ctx,
			`SELECT t.id, t.title, t.priority, t.status, t.project_id, p.title AS project_title
                         FROM dev_tasks t JOIN projects p ON p.id = t.project_id
                         WHERE p.user_id = ? AND p.deleted_at IS NULL AND t.status != 'done' AND t.priority IN ('urgent', 'high')
                         ORDER BY CASE t.priority WHEN 'urgent' THEN 0 ELSE 1 END, t.created_at DESC LIMIT 12`, user)
		if qerr != nil {
			return nil, 0, qerr
		}
		defer rows.Close()
		var out []dashUrgentRow
		for rows.Next() {
			var u dashUrgentRow
			if err := rows.Scan(&u.ID, &u.Title, &u.Priority, &u.Status, &u.ProjectID, &u.ProjectTitle); err != nil {
				return nil, 0, err
			}
			out = append(out, u)
		}
		if err := rows.Err(); err != nil {
			return nil, 0, err
		}
		var total int64
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) AS n FROM dev_tasks t JOIN projects p ON p.id = t.project_id
                         WHERE p.user_id = ? AND p.deleted_at IS NULL AND t.status != 'done' AND t.priority IN ('urgent', 'high')`, user).Scan(&total); err != nil {
			return nil, 0, err
		}
		if total == 0 {
			total = int64(len(out))
		}
		return out, total, nil
	}()
	if err != nil {
		http.Error(w, "localapi: dashboard urgent", http.StatusInternalServerError)
		return
	}

	// solvedThisWeek (dashboard.ts:85-88) — the M16 FLIP of RECON §38.1's one
	// degraded field: hurdles is mirrored since the v10 table, so the local
	// arm now answers the REAL count of hurdles solved in the last 7 days
	// (the chip renders only when > 0; the honest-degradation era — an account
	// with freshly-solved hurdles reading 0 — closes here, decision 134's
	// recorded revisit: "the zeros then close").
	solvedThisWeek, err := reg.solvedHurdlesThisWeek(ctx, user)
	if err != nil {
		http.Error(w, "localapi: dashboard solvedThisWeek", http.StatusInternalServerError)
		return
	}

	var b strings.Builder
	b.WriteString(`{"counts":{"spark":`)
	b.WriteString(strconv.FormatInt(counts["spark"], 10))
	b.WriteString(`,"planning":`)
	b.WriteString(strconv.FormatInt(counts["planning"], 10))
	b.WriteString(`,"queued":`)
	b.WriteString(strconv.FormatInt(counts["queued"], 10))
	b.WriteString(`,"developing":`)
	b.WriteString(strconv.FormatInt(counts["developing"], 10))
	b.WriteString(`,"awaiting_dev":`)
	b.WriteString(strconv.FormatInt(counts["awaiting_dev"], 10))
	b.WriteString(`,"operational":`)
	b.WriteString(strconv.FormatInt(counts["operational"], 10))
	b.WriteString(`,"archived":`)
	b.WriteString(strconv.FormatInt(counts["archived"], 10))
	b.WriteString(`},"recent":`)
	b.WriteString(dashProjectsJSON(recent))
	b.WriteString(`,"recents":`)
	b.WriteString(dashProjectsJSON(recents))
	b.WriteString(`,"solvedThisWeek":`)
	b.WriteString(strconv.FormatInt(solvedThisWeek, 10))
	b.WriteString(`,"notes":`)
	b.WriteString(dashNotesJSON(notes))
	b.WriteString(`,"urgent":`)
	b.WriteString(dashUrgentsJSON(urgent))
	b.WriteString(`,"urgentTotal":`)
	b.WriteString(strconv.FormatInt(urgentTotal, 10))
	b.WriteString(`}`)
	// dashboard.ts:744: `return await etag(c, c.json(data))` — the weak
	// body hash + the /api/* GET default.
	serveJSON(w, b.String())
}

func dashProjectsJSON(rows []dashProjectRow) string {
	if len(rows) == 0 {
		return `[]`
	}
	var b strings.Builder
	b.WriteString(`[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(dashProjectJSON(&rows[i]))
	}
	b.WriteString(`]`)
	return b.String()
}

func dashNotesJSON(rows []dashNoteRow) string {
	if len(rows) == 0 {
		return `[]`
	}
	var b strings.Builder
	b.WriteString(`[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(dashNoteJSON(&rows[i]))
	}
	b.WriteString(`]`)
	return b.String()
}

func dashUrgentsJSON(rows []dashUrgentRow) string {
	if len(rows) == 0 {
		return `[]`
	}
	var b strings.Builder
	b.WriteString(`[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		u := &rows[i]
		b.WriteString(`{"id":`)
		b.WriteString(jsonStr(u.ID))
		b.WriteString(`,"title":`)
		b.WriteString(jsonStr(u.Title))
		b.WriteString(`,"priority":`)
		b.WriteString(jsonStr(u.Priority))
		b.WriteString(`,"status":`)
		b.WriteString(jsonStr(u.Status))
		b.WriteString(`,"project_id":`)
		b.WriteString(jsonStr(u.ProjectID))
		b.WriteString(`,"project_title":`)
		b.WriteString(jsonStr(u.ProjectTitle))
		b.WriteString(`}`)
	}
	b.WriteString(`]`)
	return b.String()
}

// resumeSeedEntry is one entries row (dashboard.ts:766-772): the object
// literal's own key order — k, id, t, ts, b — with b OMITTED for notes
// (JS undefined) and carried for projects (spark projects remap k).
type resumeSeedEntry struct {
	Kind string
	ID   string
	T    string
	Ts   int64
	B    string
	HasB bool
}

// serveResumeSeed answers GET /api/dashboard/resume-seed (dashboard.ts:
// 757-792): the 4 most recently edited projects + vault notes, each
// project-kind entry carrying its dev-task progress. Bare c.json — no
// validator (dashboard.ts:791 `return c.json({ entries, progress })`).
func (reg *Registry) serveResumeSeed(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	rows, err := db.QueryContext(ctx,
		`SELECT 'project' AS k, id, title AS t, status AS b, updated_at AS ts FROM projects WHERE user_id = ? AND deleted_at IS NULL AND (archived_state IS NULL OR archived_state != 'offline')
                 UNION ALL
                 SELECT 'note' AS k, id, title, NULL, updated_at FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL
                 ORDER BY ts DESC LIMIT 4`, user, user)
	if err != nil {
		http.Error(w, "localapi: resume-seed rows", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var entries []resumeSeedEntry
	var projectIDs []string
	for rows.Next() {
		var k, id, t, ts string
		var b sql.NullString
		if err := rows.Scan(&k, &id, &t, &b, &ts); err != nil {
			http.Error(w, "localapi: resume-seed scan", http.StatusInternalServerError)
			return
		}
		e := resumeSeedEntry{Kind: k, ID: id, T: t, Ts: isoMillis(ts)}
		if k == "project" {
			if b.Valid {
				e.B = b.String
				e.HasB = true
			}
			if e.B == "spark" {
				e.Kind = "spark"
			}
			projectIDs = append(projectIDs, id)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: resume-seed walk", http.StatusInternalServerError)
		return
	}

	// progress (dashboard.ts:778-790): the grouped done/total per project —
	// the .catch fallback arm (a query failure answering []) is a server
	// without the table; the mirror always carries dev_tasks, so the local
	// arm is the primary query alone (the §37.2 belt law).
	progress := map[string][2]int64{}
	if len(projectIDs) > 0 {
		ph := strings.Repeat("?,", len(projectIDs))
		args := make([]any, len(projectIDs))
		for i, id := range projectIDs {
			args[i] = id
		}
		prows, err := db.QueryContext(ctx,
			`SELECT project_id, SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END) AS done, COUNT(*) AS total
                         FROM dev_tasks WHERE project_id IN (`+strings.TrimSuffix(ph, ",")+`)
                         GROUP BY project_id`, args...)
		if err != nil {
			http.Error(w, "localapi: resume-seed progress", http.StatusInternalServerError)
			return
		}
		for prows.Next() {
			var pid string
			var done, total int64
			if err := prows.Scan(&pid, &done, &total); err != nil {
				prows.Close()
				http.Error(w, "localapi: resume-seed progress scan", http.StatusInternalServerError)
				return
			}
			progress[pid] = [2]int64{done, total}
		}
		if err := prows.Err(); err != nil {
			prows.Close()
			http.Error(w, "localapi: resume-seed progress walk", http.StatusInternalServerError)
			return
		}
		prows.Close()
	}

	var b strings.Builder
	b.WriteString(`{"entries":`)
	if len(entries) == 0 {
		b.WriteString(`[]`)
	} else {
		b.WriteString(`[`)
		for i := range entries {
			if i > 0 {
				b.WriteString(",")
			}
			e := &entries[i]
			b.WriteString(`{"k":`)
			b.WriteString(jsonStr(e.Kind))
			b.WriteString(`,"id":`)
			b.WriteString(jsonStr(e.ID))
			b.WriteString(`,"t":`)
			b.WriteString(jsonStr(e.T))
			b.WriteString(`,"ts":`)
			b.WriteString(strconv.FormatInt(e.Ts, 10))
			if e.HasB {
				b.WriteString(`,"b":`)
				b.WriteString(jsonStr(e.B))
			}
			b.WriteString(`}`)
		}
		b.WriteString(`]`)
	}
	b.WriteString(`,"progress":{`)
	first := true
	// Deterministic order (the map walk): the entries' project order.
	for i := range entries {
		if entries[i].Kind != "project" && entries[i].Kind != "spark" {
			continue
		}
		v, has := progress[entries[i].ID]
		if !has {
			continue
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(jsonStr(entries[i].ID))
		b.WriteString(`:{"done":`)
		b.WriteString(strconv.FormatInt(v[0], 10))
		b.WriteString(`,"total":`)
		b.WriteString(strconv.FormatInt(v[1], 10))
		b.WriteString(`}`)
	}
	b.WriteString(`}}`)
	serveJSONNoETag(w, b.String())
}

// isoMillis is `new Date(ts).getTime() || 0`: the ISO-8601 stamp to Unix
// milliseconds, an unparseable stamp to 0 (JS NaN || 0).
func isoMillis(ts string) int64 {
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t.UnixMilli()
	}
	return 0
}
