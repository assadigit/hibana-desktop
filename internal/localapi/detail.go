package localapi

// detail.go — M22 (the mirror-v12 round's desktop half): the project-detail
// family's Lane B arms — the detail payload's JSON read (loadDetail's fold,
// now mirror-carried end to end) + the links family's JSON reads and writes
// (core/links.ts @ the island pin 9b12b7e0, route-for-route).
//
// THE READ (GET /api/projects/:id, the JSON arm — the repaint read the
// page's own controller drives): the full projects row PLUS the loadDetail
// fold, every family now mirror-carried — hurdles (v10) + links (v12) +
// screenshots (v1 + 0078's stamp) + history (v12) + tags (the kanban whole
// set) + notes = quick_notes (v5) + canvasPromos (v11) + devTasks + the
// server-computed effective-deadline triple (the board's own fold) +
// devTaskTags + categories + sprints + backlog + taskDeps. THE ONE HONEST
// DEGRADATION (recorded at v10 + the audit): backlog_doc_revisions is NOT
// mirrored (the delta collection does not serve it — the v10 doctrine), so
// the backlog history feed carries the PLANNED-ITEM events only — the local
// tab's feed degrades exactly as the web's own store without the revisions
// table would; docs + plans + latestAt serve fully.
//
// The htmx arm of the detail GET (the server-side detailHtml fragment the
// page's own body rides) is NOT owned this round — the fragment render is
// the page-embed package's own surface (the S10 law: fragments are
// web-page surfaces until the page embeds).
//
// THE LINKS FAMILY (core/links.ts):
//
//      31  GET    /api/projects/:projectId/links   the JSON arm {links}
//      40  POST   /api/projects/:projectId/links   the JSON arm 201 {ok,id}
//      63  PATCH  /api/links/:id                   the JSON arm {ok:true}
//      89  DELETE /api/links/:id                   the JSON arm {ok:true}
//
// The JSON arms own; the htmx arms (the fragment re-renders + the toasts)
// ride Lane C until the embed round — the same cold law as the read: a COLD
// mirror falls through to the live server on every arm.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"hibana/desktop/internal/store"
)

// linkWire is one links row (SELECT * at the pin — post-0078 the row carries
// the stamp column; the JSON keeps the column order the driver emits).
type linkWire struct {
	ID        string  `json:"id"`
	ProjectID string  `json:"project_id"`
	Label     string  `json:"label"`
	URL       string  `json:"url"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
}

// screenshotWire is one screenshots row (SELECT * at the pin — the 0053/
// 0054/0059 columns + 0078's stamp, the driver's column order).
type screenshotWire struct {
	ID         string  `json:"id"`
	ProjectID  string  `json:"project_id"`
	GithubPath string  `json:"github_path"`
	MimeType   string  `json:"mime_type"`
	Caption    string  `json:"caption"`
	CreatedAt  string  `json:"created_at"`
	Resolved   int64   `json:"resolved"`
	TaskID     *string `json:"task_id"`
	Bytes      int64   `json:"bytes"`
	Filename   *string `json:"filename"`
	UpdatedAt  *string `json:"updated_at"`
}

// historyWire is one project_history_log row (SELECT * at the pin — 0002 +
// 0071's actor; the detail payload's feed rows).
type historyWire struct {
	ID        string  `json:"id"`
	ProjectID string  `json:"project_id"`
	Note      string  `json:"note"`
	CreatedAt string  `json:"created_at"`
	Actor     *string `json:"actor"`
}

// hurdleWire is one hurdles row (SELECT * at the pin — 0003 + 0077's stamp).
type hurdleWire struct {
	ID        string  `json:"id"`
	ProjectID string  `json:"project_id"`
	Text      string  `json:"text"`
	Status    string  `json:"status"`
	SortOrder int64   `json:"sort_order"`
	CreatedAt string  `json:"created_at"`
	SolvedAt  *string `json:"solved_at"`
	UpdatedAt *string `json:"updated_at"`
}

// backlogDocWire is one backlog_docs row (SELECT * at the pin — 0033).
type backlogDocWire struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// backlogEventWire is one feed event (devboard-helpers' BacklogEvent —
// {at, kind, label}).
type backlogEventWire struct {
	At    string `json:"at"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// backlogPlanWire is one planned dev-task item (the Plans tab's live list).
type backlogPlanWire struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Priority  *string `json:"priority"`
	CreatedAt string  `json:"created_at"`
}

// backlogPayload is loadBacklog's answer (docs + history + latestAt + plans).
type backlogPayload struct {
	Docs     []backlogDocWire   `json:"docs"`
	History  []backlogEventWire `json:"history"`
	LatestAt *string            `json:"latestAt"`
	Plans    []backlogPlanWire  `json:"plans"`
}

// canvasPromoWire is one backlink promo row (loadDetail's three-column
// projection over canvas_elements — B4.4).
type canvasPromoWire struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Board   string `json:"board"`
}

// detailTaskWire is one detail-pool dev task row: the dev_tasks columns plus
// the SERVER-computed effective-deadline triple (devTasksWithDue — the same
// fold the board payload rides) — WITHOUT the board's own computed joins
// (tags array + shot count): the detail payload's rows are the plain SELECT *
// columns the route's spread serves.
type detailTaskWire struct {
	ID         string  `json:"id"`
	ProjectID  string  `json:"project_id"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	Priority   string  `json:"priority"`
	CategoryID *string `json:"category_id"`
	SprintID   *string `json:"sprint_id"`
	SortOrder  int64   `json:"sort_order"`
	CreatedAt  string  `json:"created_at"`
	DoneAt     *string `json:"done_at"`
	StartAt    *string `json:"start_at"`
	EndAt      *string `json:"end_at"`
	SearchTags string  `json:"search_tags"`
	UpdatedAt  *string `json:"updated_at"`
	DueAt      *string `json:"due_at"`
	DueOrigin  *string `json:"due_origin_at"`

	EffectiveDueAt     *string `json:"effective_due_at"`
	EffectiveDueSource *string `json:"effective_due_source"`
	EffectiveDueOrigin *string `json:"effective_due_origin_at"`
}

// detailProject is the detail payload's project object: the FULL row (the
// same columns the list serves, tags included — loadDetail's own tags join)
// plus the thirteen family keys loadDetail folds in (the wire key order the
// route's spread produces: the row first, then the families).
type detailProject struct {
	projectWire

	Hurdles      []hurdleWire      `json:"hurdles"`
	Links        []linkWire        `json:"links"`
	Screenshots  []screenshotWire  `json:"screenshots"`
	History      []historyWire     `json:"history"`
	Notes        []qnWire          `json:"notes"`
	CanvasPromos []canvasPromoWire `json:"canvasPromos"`
	DevTasks     []detailTaskWire  `json:"devTasks"`
	DevTaskTags  []taskTagWire     `json:"devTaskTags"`
	Categories   []categoryWire    `json:"categories"`
	Sprints      []sprintWire      `json:"sprints"`
	Backlog      backlogPayload    `json:"backlog"`
	TaskDeps     []taskDepWire     `json:"taskDeps"`
}

// detailResponse is the route's JSON answer: { project: { ...row, ...fold } }.
type detailResponse struct {
	Project detailProject `json:"project"`
}

// linksListResponse is the links GET's JSON answer.
type linksListResponse struct {
	Links []linkWire `json:"links"`
}

// lookupDetail owns the round's surface (the M22 chain seat, after the
// canvas family): the detail JSON read, the links JSON reads + writes. The
// htmx arms of every route here are web-page surfaces — they decline (the
// S10 law) until the page-embed round owns their fragment renders.
func (reg *Registry) lookupDetail(r *http.Request, path string) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — the live server is the only honest source
	}
	rest, ok := strings.CutPrefix(path, "/api/projects/")
	if !ok || rest == "" || strings.Contains(rest, "/") {
		return nil, false // not the detail GET's exact shape
	}
	if r.Method == http.MethodGet {
		id := rest
		if r.Header.Get("HX-Request") != "" {
			// M22b: the fragment arm — the page's own #project-body transport
			// (the me-cache's lang renders it; the S10 law lifted with the embed).
			if _, okc, errc := reg.store.GetChrome(r.Context(), "me"); errc != nil || !okc {
				return nil, false // the fragment render needs the me cache's lang
			}
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveDetailFragment(w, r, id)
			}), true
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveDetailJSON(w, r, id)
		}), true
	}
	return nil, false
}

// lookupLinks owns the links family's item-scoped routes (the /api/links/*
// prefix — PATCH + DELETE + the project-scoped GET list).
func (reg *Registry) lookupLinks(r *http.Request, path string) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false
	}
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/links") {
		pid := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/links")
		if pid != "" && !strings.Contains(pid, "/") {
			if r.Method == http.MethodGet {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					reg.serveLinksListJSON(w, r, pid)
				}), true
			}
			if r.Method == http.MethodPost {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					reg.serveLinkCreate(w, r, pid)
				}), true
			}
		}
	}
	if strings.HasPrefix(path, "/api/links/") {
		id := strings.TrimPrefix(path, "/api/links/")
		if id == "" || strings.Contains(id, "/") {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveLinkPatch(w, r, id)
			}), true
		case http.MethodDelete:
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveLinkDelete(w, r, id)
			}), true
		}
	}
	return nil, false
}

// ---- the reads --------------------------------------------------------------

// serveDetailJSON is the detail payload's JSON arm: the full projects row +
// the loadDetail fold, served from the mirror on a warm account.
func (reg *Registry) serveDetailJSON(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()

	// getOwnedProject (index.ts:758 → helpers): user-scoped + live; unknown,
	// foreign and trashed are all simply not found.
	var p detailProject
	err = db.QueryRowContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                        progress_percent, archived_state, client_name, due_date, reminders_enabled,
                        folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id,
                        last_checked_at
                 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, user).
		Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status, &p.SortOrder, &p.LatestNote,
			&p.ProgressPercent, &p.ArchivedState, &p.ClientName, &p.DueDate, &p.RemindersEnabled,
			&p.FolderID, &p.LogoPath, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt, &p.PinnedAt, &p.CoverShotID,
			&p.LastCheckedAt)
	if err == sql.ErrNoRows {
		notFound(w)
		return
	}
	if err != nil {
		http.Error(w, "localapi: detail project", http.StatusInternalServerError)
		return
	}
	p.Tags = []tagWire{} // loadDetail's own tags join fills it below (never null)

	if err := loadDetailFold(ctx, db, user, projectID, &p); err != nil {
		http.Error(w, "localapi: detail fold", http.StatusInternalServerError)
		return
	}
	body, merr := marshalJSON(detailResponse{Project: p})
	if merr != nil {
		http.Error(w, "localapi: detail marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// loadDetailFold fills the thirteen family keys (detail-helpers.ts:57, the
// same query shapes over the mirror's tables).
func loadDetailFold(ctx context.Context, db *sql.DB, user, projectID string, p *detailProject) error {
	// hurdles — ORDER BY sort_order, created_at (the blocker checklist).
	hrows, err := db.QueryContext(ctx,
		`SELECT id, project_id, text, status, sort_order, created_at, solved_at, updated_at
                 FROM hurdles WHERE project_id = ? ORDER BY sort_order, created_at`, projectID)
	if err != nil {
		return err
	}
	defer hrows.Close()
	p.Hurdles = []hurdleWire{}
	for hrows.Next() {
		var h hurdleWire
		if err := hrows.Scan(&h.ID, &h.ProjectID, &h.Text, &h.Status, &h.SortOrder, &h.CreatedAt, &h.SolvedAt, &h.UpdatedAt); err != nil {
			return err
		}
		p.Hurdles = append(p.Hurdles, h)
	}
	if err := hrows.Err(); err != nil {
		return err
	}

	// links — ORDER BY created_at (the project link list).
	lrows, err := db.QueryContext(ctx,
		`SELECT id, project_id, label, url, created_at, updated_at
                 FROM links WHERE project_id = ? ORDER BY created_at`, projectID)
	if err != nil {
		return err
	}
	defer lrows.Close()
	p.Links = []linkWire{}
	for lrows.Next() {
		var l linkWire
		if err := lrows.Scan(&l.ID, &l.ProjectID, &l.Label, &l.URL, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return err
		}
		p.Links = append(p.Links, l)
	}
	if err := lrows.Err(); err != nil {
		return err
	}

	// screenshots — ORDER BY created_at DESC (the problem-report rows).
	srows, err := db.QueryContext(ctx,
		`SELECT id, project_id, github_path, mime_type, caption, created_at, resolved, task_id, bytes, filename, updated_at
                 FROM screenshots WHERE project_id = ? ORDER BY created_at DESC`, projectID)
	if err != nil {
		return err
	}
	defer srows.Close()
	p.Screenshots = []screenshotWire{}
	for srows.Next() {
		var s screenshotWire
		if err := srows.Scan(&s.ID, &s.ProjectID, &s.GithubPath, &s.MimeType, &s.Caption, &s.CreatedAt,
			&s.Resolved, &s.TaskID, &s.Bytes, &s.Filename, &s.UpdatedAt); err != nil {
			return err
		}
		p.Screenshots = append(p.Screenshots, s)
	}
	if err := srows.Err(); err != nil {
		return err
	}

	// history — ORDER BY created_at DESC LIMIT 20 (the feed's own cap).
	hist, err := db.QueryContext(ctx,
		`SELECT id, project_id, note, created_at, actor
                 FROM project_history_log WHERE project_id = ? ORDER BY created_at DESC LIMIT 20`, projectID)
	if err != nil {
		return err
	}
	defer hist.Close()
	p.History = []historyWire{}
	for hist.Next() {
		var h historyWire
		if err := hist.Scan(&h.ID, &h.ProjectID, &h.Note, &h.CreatedAt, &h.Actor); err != nil {
			return err
		}
		p.History = append(p.History, h)
	}
	if err := hist.Err(); err != nil {
		return err
	}

	// tags — the project's own set, ORDER BY name.
	trows, err := db.QueryContext(ctx,
		`SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at
                 FROM tags t JOIN project_tags pt ON pt.tag_id = t.id WHERE pt.project_id = ?
                 ORDER BY t.name`, projectID)
	if err != nil {
		return err
	}
	defer trows.Close()
	for trows.Next() {
		var t tagWire
		if err := trows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.UsageCount, &t.CreatedAt); err != nil {
			return err
		}
		p.Tags = append(p.Tags, t)
	}
	if err := trows.Err(); err != nil {
		return err
	}

	// notes — the project's attached quick notes, live only, newest first.
	nrows, err := db.QueryContext(ctx,
		`SELECT id, user_id, kind, title, content, deleted_at, created_at, updated_at, project_id,
                        sort_order, color, note_date, sticky, done
                 FROM quick_notes WHERE project_id = ? AND deleted_at IS NULL ORDER BY updated_at DESC`, projectID)
	if err != nil {
		return err
	}
	defer nrows.Close()
	p.Notes = []qnWire{}
	for nrows.Next() {
		var n qnWire
		if err := nrows.Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Content, &n.DeletedAt, &n.CreatedAt,
			&n.UpdatedAt, &n.ProjectID, &n.SortOrder, &n.Color, &n.NoteDate, &n.Sticky, &n.Done); err != nil {
			return err
		}
		p.Notes = append(p.Notes, n)
	}
	if err := nrows.Err(); err != nil {
		return err
	}

	// canvasPromos — the backlinks (B4.4): the promoted rows, three columns.
	crows, err := db.QueryContext(ctx,
		`SELECT id, content, board FROM canvas_elements
                 WHERE promoted_project_id = ? AND deleted = 0 AND user_id = ?`, projectID, user)
	if err != nil {
		return err
	}
	defer crows.Close()
	p.CanvasPromos = []canvasPromoWire{}
	for crows.Next() {
		var c canvasPromoWire
		if err := crows.Scan(&c.ID, &c.Content, &c.Board); err != nil {
			return err
		}
		p.CanvasPromos = append(p.CanvasPromos, c)
	}
	if err := crows.Err(); err != nil {
		return err
	}

	// devTasks — the priority-first pool + the effective-deadline fold
	// (devTasksWithDue over the project's own sprints).
	tasks, sprints, err := detailDevTasks(ctx, db, projectID)
	if err != nil {
		return err
	}
	if tasks == nil {
		tasks = []detailTaskWire{}
	}
	if sprints == nil {
		sprints = []sprintWire{}
	}
	p.DevTasks = tasks
	p.Sprints = sprints

	// devTaskTags — the per-project label join (taskTagsForProject).
	ttrows, err := db.QueryContext(ctx,
		`SELECT tt.task_id, tg.id, tg.name, tg.color FROM dev_task_tags tt
                 JOIN dev_tasks t ON t.id = tt.task_id JOIN tags tg ON tg.id = tt.tag_id
                 WHERE t.project_id = ? ORDER BY tg.name`, projectID)
	if err != nil {
		return err
	}
	defer ttrows.Close()
	p.DevTaskTags = []taskTagWire{}
	for ttrows.Next() {
		var tt taskTagWire
		if err := ttrows.Scan(&tt.TaskID, &tt.ID, &tt.Name, &tt.Color); err != nil {
			return err
		}
		p.DevTaskTags = append(p.DevTaskTags, tt)
	}
	if err := ttrows.Err(); err != nil {
		return err
	}

	// categories — the project's category pool (categoriesForProject).
	cats, err := queryCategories(ctx, db, projectID)
	if err != nil {
		return err
	}
	if cats == nil {
		cats = []categoryWire{}
	}
	p.Categories = cats

	// backlog — docs + the planned events + the plans (THE ONE HONEST
	// DEGRADATION: the revisions feed is not mirrored — the v10 doctrine).
	if err := loadDetailBacklog(ctx, db, projectID, &p.Backlog); err != nil {
		return err
	}

	// taskDeps — the project's flat edge set (taskDepsForProject).
	deps, err := queryTaskDeps(ctx, db, projectID)
	if err != nil {
		return err
	}
	if deps == nil {
		deps = []taskDepWire{}
	}
	p.TaskDeps = deps
	return nil
}

// detailDevTasks is the dev-task pool with the deadline fold: the plain
// SELECT * columns (no tags/shot-count joins — the detail rows are the
// route's own spread) ordered priority-first, plus the project's sprints
// (ORDER BY started_at) the fold consumes.
func detailDevTasks(ctx context.Context, db *sql.DB, projectID string) ([]detailTaskWire, []sprintWire, error) {
	trows, err := db.QueryContext(ctx,
		`SELECT t.id, t.project_id, t.title, t.status, t.priority, t.category_id, t.sprint_id, t.sort_order,
                        t.created_at, t.done_at, t.start_at, t.end_at, t.search_tags, t.updated_at, t.due_at, t.due_origin_at
                 FROM dev_tasks t WHERE t.project_id = ?
                 ORDER BY `+prioOrderSQL+`, t.sort_order, t.created_at`, projectID)
	if err != nil {
		return nil, nil, err
	}
	defer trows.Close()
	var tasks []detailTaskWire
	for trows.Next() {
		var t detailTaskWire
		if err := trows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.Priority, &t.CategoryID,
			&t.SprintID, &t.SortOrder, &t.CreatedAt, &t.DoneAt, &t.StartAt, &t.EndAt, &t.SearchTags,
			&t.UpdatedAt, &t.DueAt, &t.DueOrigin); err != nil {
			return nil, nil, err
		}
		tasks = append(tasks, t)
	}
	if err := trows.Err(); err != nil {
		return nil, nil, err
	}

	sprints, err := querySprints(ctx, db, projectID)
	if err != nil {
		return nil, nil, err
	}
	sprintByID := map[string]*sprintWire{}
	for i := range sprints {
		sprintByID[sprints[i].ID] = &sprints[i]
	}
	for i := range tasks {
		t := &tasks[i]
		var sp *sprintWire
		if t.SprintID != nil {
			sp = sprintByID[*t.SprintID]
		}
		// The fold consumes the taskWire reader the board's own fold takes —
		// the same precedence the server runs (devTasksWithDue).
		ed := effectiveDeadlineOf(taskWireDeadlineView(t), sp)
		t.EffectiveDueAt, t.EffectiveDueSource, t.EffectiveDueOrigin = ed.at, ed.source, ed.origin
	}
	return tasks, sprints, nil
}

// loadDetailBacklog is loadBacklog's mirror twin: the docs (ORDER BY
// updated_at DESC) + the PLANNED events + the full plans list. The
// revisions feed (doc_created/doc_updated events) is NOT mirrored — the
// honest degradation the v10 doctrine records (the delta does not serve
// backlog_doc_revisions); latestAt rides the events the mirror does hold.
func loadDetailBacklog(ctx context.Context, db *sql.DB, projectID string, out *backlogPayload) error {
	out.Docs = []backlogDocWire{}
	out.History = []backlogEventWire{}
	out.Plans = []backlogPlanWire{}
	out.LatestAt = nil

	// docs — ORDER BY updated_at DESC (0033's own feed order).
	drows, err := db.QueryContext(ctx,
		`SELECT id, project_id, title, content, created_at, updated_at
                 FROM backlog_docs WHERE project_id = ? ORDER BY updated_at DESC`, projectID)
	if err != nil {
		return err
	}
	defer drows.Close()
	for drows.Next() {
		var d backlogDocWire
		if err := drows.Scan(&d.ID, &d.ProjectID, &d.Title, &d.Content, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return err
		}
		out.Docs = append(out.Docs, d)
	}
	if err := drows.Err(); err != nil {
		return err
	}

	// The events the mirror DOES hold: the planned-item feed (mode A — a
	// planned task's creation is a backlog change). The revisions feed is
	// NOT mirrored (the v10 doctrine: the delta does not serve
	// backlog_doc_revisions) — the honest degradation this file records.
	prows, err := db.QueryContext(ctx,
		`SELECT title, created_at FROM dev_tasks WHERE project_id = ? AND status = 'planned'
                 ORDER BY created_at DESC LIMIT 10`, projectID)
	if err != nil {
		return err
	}
	defer prows.Close()
	var events []backlogEventWire
	for prows.Next() {
		var e backlogEventWire
		if err := prows.Scan(&e.Label, &e.At); err != nil {
			return err
		}
		e.Kind = "item_added"
		events = append(events, e)
	}
	if err := prows.Err(); err != nil {
		return err
	}
	if len(events) > 0 {
		out.LatestAt = &events[0].At
	}
	out.History = events

	// plans — the full planned list (S105: the Plans tab's live re-render).
	lrows, err := db.QueryContext(ctx,
		`SELECT id, title, priority, created_at FROM dev_tasks WHERE project_id = ? AND status = 'planned'
                 ORDER BY created_at DESC`, projectID)
	if err != nil {
		return err
	}
	defer lrows.Close()
	for lrows.Next() {
		var p backlogPlanWire
		if err := lrows.Scan(&p.ID, &p.Title, &p.Priority, &p.CreatedAt); err != nil {
			return err
		}
		out.Plans = append(out.Plans, p)
	}
	return lrows.Err()
}

// ---- the links reads ---------------------------------------------------------

// linksListHTML is core/links.ts:21 linksHtml — the #links fragment (the
// LIST's own empty state, the li.muted twin — NOT the detail page's own
// div.empty-state).
func linksListHTML(links []linkWire, lang string) string {
	if len(links) == 0 {
		return `<li class="muted">` + t(lang, "No links yet.", "هنوز پیوندی نیست.") + `</li>`
	}
	var b strings.Builder
	for _, l := range links {
		b.WriteString(`<li class="row spread">
        <a href="` + esc(l.URL) + `" target="_blank" rel="noopener">` + esc(l.Label) + `</a>
        <button class="ghost danger" hx-delete="/api/links/` + l.ID + `" hx-target="#links" hx-swap="innerHTML">` + icon("x") + `</button>
      </li>`)
	}
	return b.String()
}

// queryLinksRows is the family's own read (ORDER BY created_at).
func (reg *Registry) queryLinksRows(r *http.Request, projectID string) ([]linkWire, error) {
	rows, err := reg.store.DB().QueryContext(r.Context(),
		`SELECT id, project_id, label, url, created_at, updated_at
                 FROM links WHERE project_id = ? ORDER BY created_at`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []linkWire{}
	for rows.Next() {
		var l linkWire
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.Label, &l.URL, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// serveLinksListJSON is the links GET's JSON arm: the project's links,
// ORDER BY created_at (the fragment arm is the embed round's surface).
func (reg *Registry) serveLinksListJSON(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	var one int
	if err := db.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, user).Scan(&one); err == sql.ErrNoRows {
		notFound(w) // getOwnedProject: unknown, foreign and trashed are not found
		return
	} else if err != nil {
		http.Error(w, "localapi: links list project", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") != "" {
		links, qerr := reg.queryLinksRows(r, projectID)
		if qerr != nil {
			http.Error(w, "localapi: links list", http.StatusInternalServerError)
			return
		}
		serveHTML(w, linksListHTML(links, reg.meLang(ctx)))
		return
	}
	rows, err := db.QueryContext(ctx,
		`SELECT id, project_id, label, url, created_at, updated_at
                 FROM links WHERE project_id = ? ORDER BY created_at`, projectID)
	if err != nil {
		http.Error(w, "localapi: links list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := linksListResponse{Links: []linkWire{}}
	for rows.Next() {
		var l linkWire
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.Label, &l.URL, &l.CreatedAt, &l.UpdatedAt); err != nil {
			http.Error(w, "localapi: links list scan", http.StatusInternalServerError)
			return
		}
		out.Links = append(out.Links, l)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: links list walk", http.StatusInternalServerError)
		return
	}
	body, merr := marshalJSON(out)
	if merr != nil {
		http.Error(w, "localapi: links list marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body)
}

// taskWireDeadlineView is the board-fold reader over a detail row: the
// effectiveDeadlineOf consumer fields (DueAt/DueOrigin), shared with the
// board's own taskWire.
func taskWireDeadlineView(t *detailTaskWire) *taskWire {
	return &taskWire{DueAt: t.DueAt, DueOrigin: t.DueOrigin}
}

// ---- the links writes --------------------------------------------------------

// serveLinkCreate is POST /api/projects/:projectId/links (the JSON arm —
// the htmx arm's fragment render rides Lane C until the embed).
func (reg *Registry) serveLinkCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseLinkCreate(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateLink(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create link", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	// M24 (the S05 §8.2.2 replay arm — D-161's guard, byte-parity with the
	// v0.4.1.76 wire): a landed client id answers the fresh create's own
	// shapes at 200 — the links list fragment for htmx, {ok,id,duplicate}
	// for JSON. The pre-M24 wire answered 500 on the PK here (the
	// dead-letter + the never-clearing unsynced badge — the stuck-badge
	// form this round closes).
	if res.Duplicate {
		if r.Header.Get("HX-Request") != "" {
			links, qerr := reg.queryLinksRows(r, projectID)
			if qerr != nil {
				http.Error(w, "localapi: links re-read", http.StatusInternalServerError)
				return
			}
			serveHTML(w, linksListHTML(links, reg.meLang(r.Context())))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true,"id":`+quoteJSON(res.ID)+`,"duplicate":true}`))
		return
	}
	if r.Header.Get("HX-Request") != "" {
		links, qerr := reg.queryLinksRows(r, projectID)
		if qerr != nil {
			http.Error(w, "localapi: links re-read", http.StatusInternalServerError)
			return
		}
		serveHTMLStatus(w, linksListHTML(links, reg.meLang(r.Context())), http.StatusCreated)
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + quoteJSON(res.ID) + `}`})
}

// serveLinkPatch is PATCH /api/links/:id (the JSON arm).
func (reg *Registry) serveLinkPatch(w http.ResponseWriter, r *http.Request, linkID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseLinkPatch(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchLink(r.Context(), user, linkID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch link", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		lang := reg.meLang(r.Context())
		serveHTML(w, toastHTML(t(lang, "Link updated", "پیوند به‌روزرسانی شد"), lang, "", "ok"))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// serveLinkDelete is DELETE /api/links/:id (the JSON arm).
func (reg *Registry) serveLinkDelete(w http.ResponseWriter, r *http.Request, linkID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	// The pre-read's own project (the fragment re-render needs it).
	var pid string
	_ = reg.store.DB().QueryRowContext(r.Context(),
		`SELECT project_id FROM links WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		linkID, user).Scan(&pid)
	res, err := reg.store.DeleteLink(r.Context(), user, linkID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete link", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	if r.Header.Get("HX-Request") != "" {
		links := []linkWire{}
		if pid != "" {
			var qerr error
			links, qerr = reg.queryLinksRows(r, pid)
			if qerr != nil {
				http.Error(w, "localapi: links re-read", http.StatusInternalServerError)
				return
			}
		}
		serveHTML(w, linksListHTML(links, reg.meLang(r.Context())))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
}

// parseLinkCreate ports createLinkSchema (validation/schemas.ts:114): id?
// uuid, label? 1..100 (default 'Link' applied at the core), url REQUIRED —
// the zod .url() + the https?-only scheme rule, max 2000.
func parseLinkCreate(m map[string]json.RawMessage) (store.LinkCreateBody, bool) {
	var b store.LinkCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	if raw, present := m["label"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil {
			return b, false
		}
		if len(*s) < 1 || len(*s) > 100 {
			return b, false
		}
		b.Label = *s
	}
	raw, present := m["url"]
	if !present {
		return b, false
	}
	var u *string
	if err := json.Unmarshal(raw, &u); err != nil || u == nil {
		return b, false
	}
	if !httpURL(*u) {
		return b, false
	}
	b.URL = *u
	return b, true
}

// parseLinkPatch ports updateLinkSchema (validation/schemas.ts:124): label?
// 1..100 + url? (the https? rule), each independently optional.
func parseLinkPatch(m map[string]json.RawMessage) (store.LinkPatchBody, bool) {
	var b store.LinkPatchBody
	if raw, present := m["label"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil {
			return b, false
		}
		if len(*s) < 1 || len(*s) > 100 {
			return b, false
		}
		b.Label, b.LabelSet = *s, true
	}
	if raw, present := m["url"]; present {
		var u *string
		if err := json.Unmarshal(raw, &u); err != nil || u == nil {
			return b, false
		}
		if !httpURL(*u) {
			return b, false
		}
		b.URL, b.URLSet = *u, true
	}
	return b, true
}

// httpURL is the schema's rule (P1-b IO-1): a parseable URL, max 2000, with
// an http/https scheme (case-insensitive) — javascript:/data: never pass.
func httpURL(u string) bool {
	if len(u) > 2000 || u == "" {
		return false
	}
	scheme, rest, ok := strings.Cut(u, ":")
	if !ok {
		return false
	}
	if !strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https") {
		return false
	}
	return len(rest) > 0
}
