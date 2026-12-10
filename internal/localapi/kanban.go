package localapi

// kanban.go — the S15 Kanban read endpoints, ported query-for-query from
// the server (the parity source):
//
//   - GET /api/projects           src/routes/projects/index.ts:102 (JSON arm)
//   - GET /api/projects/:id/devboard  src/routes/devboard/board.ts:30
//     (+ devboard-helpers.ts: boardTaskRows, effectiveDeadlineOf,
//     sprintStatusOf, leanSprintRows, PRIO/STRATEGY order SQL,
//     taskTagsForProject, taskDepsForProject; lib/categories.ts:
//     categoriesForProject)
//
// Every SQL statement below is the server's own, with ? placeholders — when
// the server's query changes, this file changes with it (the differential
// harness fails CI otherwise).

import (
        "context"
        "database/sql"
        "encoding/json"
        "hibana/desktop/internal/store"
        "net/http"
        "strings"
        "time"
)

// ---------------------------------------------------------- the list params

// listParams is the parsed listProjectsSchema (validation/schemas.ts:239):
// every field carries the server's tolerances — empty strings mean "no
// filter", legacy status vocab maps forward, and ANY field's failure fails
// the WHOLE parse (zod's object semantics), which the route answers by
// serving the DEFAULT arm (safeParse failure → all guards false).
type listParams struct {
        ok       bool
        status   string // '' = absent
        tag      string // '' = absent (uuid)
        q        string // '' = absent
        view     string // 'cards' default (parse-relevant only)
        folder   string // '' = absent; uuid | 'none' | 'all'
        archived string // '' | '0' | '1'
        sort     string // '' (=stage) | 'recent' | 'title'
        stale    string // '' or '1' (anything else degrades to '')
}

// legacyStatus is LEGACY_STATUS (schemas.ts:12): pre-0060 vocab mapped
// forward so old clients/bookmarks keep working.
var legacyStatus = map[string]string{
        "pending":       "planning",
        "unreviewed":    "planning",
        "investigating": "planning",
        "awaiting":      "queued",
        "building":      "developing",
        "doing":         "developing",
}

// projectStatuses is PROJECT_STATUS (STATUS_ORDER): the 0060 taxonomy.
var projectStatuses = map[string]bool{
        "spark": true, "planning": true, "queued": true,
        "developing": true, "awaiting_dev": true, "operational": true,
}

// uuidOK enforces zod's z.string().uuid() shape — INCLUDING the RFC 4122
// variant nibble (RECON §15.3: …-4111-4111-… is shape-valid but
// variant-INVALID and the server 400s it; a parity-faithful validator
// must agree).
func uuidOK(s string) bool {
        if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
                return false
        }
        for i, c := range s {
                if i == 8 || i == 13 || i == 18 || i == 23 {
                        continue
                }
                if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
                        return false
                }
        }
        // The variant nibble: the 4th group's first char must be 8/9/a/b.
        switch s[19] {
        case '8', '9', 'a', 'b':
                return true
        }
        return false
}

// parseListParams mirrors listProjectsSchema.safeParse over the raw query.
func parseListParams(q map[string][]string) listParams {
        get := func(k string) string {
                if vs := q[k]; len(vs) > 0 {
                        return vs[0]
                }
                return ""
        }
        p := listParams{ok: true}
        // status: '' → absent; legacy map; enum-validated.
        if s := strings.TrimSpace(get("status")); s != "" {
                if m, is := legacyStatus[s]; is {
                        s = m
                }
                if !projectStatuses[s] {
                        return listParams{}
                }
                p.status = s
        }
        // tag: '' → absent; uuid.
        if s := strings.TrimSpace(get("tag")); s != "" {
                if !uuidOK(s) {
                        return listParams{}
                }
                p.tag = s
        }
        // q: '' → absent; ≤200 chars.
        if s := get("q"); strings.TrimSpace(s) != "" {
                if store.JSUtf16Len(s) > 200 {
                        return listParams{}
                }
                p.q = s
        }
        // view: enum; default cards (irrelevant to the JSON arm, but a bad value
        // fails the whole parse server-side — replicated).
        if s := strings.TrimSpace(get("view")); s != "" {
                switch s {
                case "grid", "cards", "list", "sticky", "kanban":
                        p.view = s
                default:
                        return listParams{}
                }
        } else {
                p.view = "cards"
        }
        // folder: '' → absent; uuid | 'none' | 'all'.
        if s := strings.TrimSpace(get("folder")); s != "" {
                if s != "none" && s != "all" && !uuidOK(s) {
                        return listParams{}
                }
                p.folder = s
        }
        // archived: '' → absent; '0' | '1'.
        if s := strings.TrimSpace(get("archived")); s != "" {
                if s != "0" && s != "1" {
                        return listParams{}
                }
                p.archived = s
        }
        // sort: '' → stage; 'stage' | 'recent' | 'title'.
        if s := strings.TrimSpace(get("sort")); s != "" {
                switch s {
                case "stage", "recent", "title":
                        p.sort = s
                default:
                        return listParams{}
                }
        }
        // stale: ONLY the literal '1' counts; anything else degrades silently
        // (schemas.ts:263 — a stray value must never fail the whole parse).
        if get("stale") == "1" {
                p.stale = "1"
        }
        return p
}

// staleCutoffIso is staleCutoffIso() verbatim: now − 14 days, ISO-8601 with
// milliseconds (helpers.ts:5-6).
func staleCutoffIso() string {
        return time.Now().UTC().Add(-14 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
}

// ---------------------------------------------------------- GET /api/projects

// serveProjectsList is the JSON arm of the list route: the same conds, the
// same ORDER BY grammar, the same {projects:[{...row, tags:[...]}]} shape —
// and since M5 the q search arms too (the FTS phrase match over the mirrored
// projects_fts + the spark LIKE family), the web's own semantics ported
// query-for-query (the differential battery proves the parity against the
// real server on every CI run).
func (reg *Registry) serveProjectsList(w http.ResponseWriter, r *http.Request) {
        ctx := r.Context()
        user, ok, err := reg.store.MirrorUserID(ctx)
        if err != nil || !ok {
                notFound(w) // an unwarm registry never dispatches here; the belt answers 404
                return
        }
        p := parseListParams(r.URL.Query())

        var conds []string
        var args []any
        conds = append(conds, "deleted_at IS NULL", "user_id = ?")
        args = append(args, user)
        // S35: the archive shelf.
        archivedOnly := p.ok && p.archived == "1"
        if archivedOnly {
                conds = append(conds, "archived_state = 'offline'")
        } else {
                conds = append(conds, "(archived_state IS NULL OR archived_state != 'offline')")
        }
        // S75: the full stale view.
        staleMode := p.ok && p.stale == "1"
        if staleMode {
                conds = append(conds, "status IN ('planning','queued','developing')", "updated_at < ?")
                args = append(args, staleCutoffIso())
        }
        if p.ok && p.status != "" {
                conds = append(conds, "status = ?")
                args = append(args, p.status)
        } else if !archivedOnly {
                // Sparks live on their own shelf — every other view excludes them.
                conds = append(conds, "status != 'spark'")
        }
        if p.ok && p.tag != "" {
                conds = append(conds, "id IN (SELECT pt.project_id FROM project_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.id = ? AND t.user_id = ?)")
                args = append(args, p.tag, user)
        }
        // q (M5/G3): the search arms — the web's own grammar (index.ts:146-172).
        // A spark search spans title/description/links/tags/folder-name; every
        // other status rides the FTS phrase index (0004's projects_fts, mirrored
        // locally at v8 with the server's own DDL + triggers). THE LINKS
        // DEGRADATION (the S24 find, sparks.go:188-201's recorded precedent):
        // the mirror carries NO links table (links are a Lane C row — the lean
        // page's links list rides the gateway), so the spark arm's links
        // subquery degrades to the no-op (1=0) arm keeping the OR chain's shape
        // — a query that would match only a link label/url finds it online;
        // the mirrored families (title/description/tags/folder-name) carry the
        // offline match. An INVALID q (whole-parse failure) never reaches the
        // search conds — the DEFAULT arm owns it (p.ok false, q plays no part).
        searching := p.ok && p.q != ""
        searchingSpark := searching && p.status == "spark"
        if searching {
                if searchingSpark {
                        like := "%" + sparkEscapeLike(p.q) + "%"
                        conds = append(conds, `(title LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\' OR (1=0) OR id IN (
             SELECT pt.project_id FROM project_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.name LIKE ? ESCAPE '\' AND t.user_id = ?
           ) OR folder_id IN (
             SELECT sf.id FROM spark_folders sf WHERE sf.user_id = ? AND sf.name LIKE ? ESCAPE '\'
           ))`)
                        args = append(args, like, like, like, user, user, like)
                } else {
                        // The FTS phrase arm — index.ts:163-164: the q wrapped in
                        // double quotes with the inner ones doubled, matched against
                        // the mirrored projects_fts (the same engine, the same DDL).
                        match := `"` + strings.ReplaceAll(p.q, `"`, `""`) + `"`
                        conds = append(conds, "rowid IN (SELECT rowid FROM projects_fts WHERE projects_fts MATCH ?)")
                        args = append(args, match)
                }
        }
        // The folder scope is spark-mode-only and a spark SEARCH overrides it
        // (index.ts:174-180 — S161/spec #12: "a folder-name fragment must be
        // findable from ANYWHERE on the shelf"; the matched results own the view).
        folderParam := p.folder
        if p.ok && !searchingSpark && folderParam != "" && folderParam != "all" && p.status == "spark" {
                if folderParam == "none" {
                        conds = append(conds, "folder_id IS NULL")
                } else {
                        conds = append(conds, "folder_id = ?")
                        args = append(args, folderParam)
                }
        }
        // The order grammar (index.ts:186-196).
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
                        folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id
                 FROM projects WHERE `+strings.Join(conds, " AND ")+` ORDER BY `+orderBy, args...)
        if err != nil {
                http.Error(w, "localapi: list query", http.StatusInternalServerError)
                return
        }
        defer rows.Close()

        // loadTags (helpers.ts:74): the full TagRow list per project.
        tagRows, err := reg.store.DB().QueryContext(ctx,
                `SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at, pt.project_id
                 FROM tags t JOIN project_tags pt ON pt.tag_id = t.id
                 WHERE t.user_id = ? ORDER BY t.name`, user)
        if err != nil {
                http.Error(w, "localapi: tags query", http.StatusInternalServerError)
                return
        }
        defer tagRows.Close()
        tagsByProject := map[string][]tagWire{}
        for tagRows.Next() {
                var t tagWire
                var pid string
                if err := tagRows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.UsageCount, &t.CreatedAt, &pid); err != nil {
                        http.Error(w, "localapi: tags scan", http.StatusInternalServerError)
                        return
                }
                tagsByProject[pid] = append(tagsByProject[pid], t)
        }
        if err := tagRows.Err(); err != nil {
                http.Error(w, "localapi: tags walk", http.StatusInternalServerError)
                return
        }

        out := projectsListResponse{Projects: []projectWire{}}
        for rows.Next() {
                var pw projectWire
                if err := scanProjectWire(rows, &pw); err != nil {
                        http.Error(w, "localapi: list scan", http.StatusInternalServerError)
                        return
                }
                pw.Tags = tagsByProject[pw.ID]
                if pw.Tags == nil {
                        pw.Tags = []tagWire{} // `tagsMap.get(p.id) ?? []` — never null
                }
                out.Projects = append(out.Projects, pw)
        }
        if err := rows.Err(); err != nil {
                http.Error(w, "localapi: list walk", http.StatusInternalServerError)
                return
        }
        body, err := marshalJSON(out)
        if err != nil {
                http.Error(w, "localapi: list marshal", http.StatusInternalServerError)
                return
        }
        serveJSON(w, body)
}

func scanProjectWire(rows *sql.Rows, pw *projectWire) error {
        return rows.Scan(&pw.ID, &pw.UserID, &pw.Title, &pw.Description, &pw.Type, &pw.Status,
                &pw.SortOrder, &pw.LatestNote, &pw.ProgressPercent, &pw.ArchivedState, &pw.ClientName,
                &pw.DueDate, &pw.RemindersEnabled, &pw.FolderID, &pw.LogoPath, &pw.CreatedAt,
                &pw.UpdatedAt, &pw.DeletedAt, &pw.PinnedAt, &pw.CoverShotID)
}

// ------------------------------------------------- GET /api/projects/:id/devboard

// prioOrderSQL is PRIO_ORDER_SQL verbatim (devboard-helpers.ts:731).
const prioOrderSQL = "CASE t.priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2 WHEN 'low' THEN 3 ELSE 4 END"

// strategyPrioOrderSQL is STRATEGY_PRIO_ORDER_SQL verbatim (§817).
const strategyPrioOrderSQL = "CASE st.priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END, st.created_at"

// sprintStatusOf is devboard-helpers.ts:135: the status column is the truth
// post-0065; a NULL (lagging row) re-derives from the legacy pair. Only a
// true NULL falls back — an empty string is a VALUE server-side (?? is
// nullish-coalescing, not truthiness) and compares ≠ 'completed' there.
func sprintStatusOf(status *string, isDraft int64, endedAt *string) string {
        if status != nil {
                return *status
        }
        if endedAt != nil {
                return "completed"
        }
        if isDraft != 0 {
                return "planned"
        }
        return "active"
}

// effectiveDeadline is the S241 triple (devboard-helpers.ts:292-312):
// personal > sprint-inherited-while-not-completed > none. Origins coalesce
// to the due itself on legacy rows.
type effectiveDeadline struct {
        at, source, origin *string
}

// effectiveDeadlineOf ports the server's resolution EXACTLY. A missing
// sprint (a DANGLING sprint_id — the S14 risk note: the server unassigns on
// sprint delete but a never-again-moved task keeps the id locally) inherits
// NOTHING: the lookup miss is the null triple (unassigned).
func effectiveDeadlineOf(t *taskWire, sprint *sprintWire) effectiveDeadline {
        if t.DueAt != nil {
                origin := t.DueOrigin
                if origin == nil {
                        origin = t.DueAt
                }
                return effectiveDeadline{at: t.DueAt, source: strPtr("task"), origin: origin}
        }
        if sprint != nil && sprint.DueAt != nil && sprintStatusOf(sprint.Status, sprint.IsDraft, sprint.EndedAt) != "completed" {
                origin := sprint.DueOrigin
                if origin == nil {
                        origin = sprint.DueAt
                }
                return effectiveDeadline{at: sprint.DueAt, source: strPtr("sprint"), origin: origin}
        }
        return effectiveDeadline{}
}

// sprintDocCheckedCount is the ☑ grammar (devboard-helpers.ts:371): lines
// starting "- [x] " — byte-identical to the sprint page's client fold.
func sprintDocCheckedCount(description *string) int {
        if description == nil {
                return 0
        }
        n := 0
        for _, line := range strings.Split(*description, "\n") {
                if strings.HasPrefix(line, "- [x] ") {
                        n++
                }
        }
        return n
}

func strPtr(s string) *string { return &s }

func (reg *Registry) serveDevboard(w http.ResponseWriter, r *http.Request, projectID string) {
        ctx := r.Context()
        user, ok, err := reg.store.MirrorUserID(ctx)
        if err != nil || !ok {
                notFound(w)
                return
        }
        db := reg.store.DB()

        // getOwnedProject (lib/html.ts:185): user-scoped + live (deleted_at IS
        // NULL); unknown, foreign and trashed are all simply not found.
        var p boardProject
        err = db.QueryRowContext(ctx,
                `SELECT id, title, status, type FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
                projectID, user).Scan(&p.ID, &p.Title, &p.Status, &p.Type)
        if err == sql.ErrNoRows {
                notFound(w)
                return
        }
        if err != nil {
                http.Error(w, "localapi: board project", http.StatusInternalServerError)
                return
        }

        // The seven queries (board.ts:64-92), verbatim.
        taskRows, err := db.QueryContext(ctx,
                `SELECT t.id, t.project_id, t.title, t.status, t.priority, t.category_id, t.sprint_id,
                        t.sort_order, t.created_at, t.done_at, t.start_at, t.end_at, t.search_tags,
                        t.updated_at, t.due_at, t.due_origin_at,
                        COALESCE((SELECT GROUP_CONCAT(tt.tag_id) FROM dev_task_tags tt WHERE tt.task_id = t.id), '') AS tags,
                        COALESCE((SELECT COUNT(*) FROM screenshots sc WHERE sc.task_id = t.id), 0) AS shot_count
                 FROM dev_tasks t WHERE t.project_id = ?
                 ORDER BY `+prioOrderSQL+`, t.sort_order, t.created_at`, projectID)
        if err != nil {
                http.Error(w, "localapi: board tasks", http.StatusInternalServerError)
                return
        }
        defer taskRows.Close()
        var tasks []taskWire
        for taskRows.Next() {
                var t taskWire
                var tagIDs string
                if err := taskRows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.Priority, &t.CategoryID,
                        &t.SprintID, &t.SortOrder, &t.CreatedAt, &t.DoneAt, &t.StartAt, &t.EndAt, &t.SearchTags,
                        &t.UpdatedAt, &t.DueAt, &t.DueOrigin, &tagIDs, &t.ShotCount); err != nil {
                        http.Error(w, "localapi: board task scan", http.StatusInternalServerError)
                        return
                }
                t.Tags = splitTagIDs(tagIDs)
                tasks = append(tasks, t)
        }
        if err := taskRows.Err(); err != nil {
                http.Error(w, "localapi: board task walk", http.StatusInternalServerError)
                return
        }

        sprints, err := querySprints(ctx, db, projectID)
        if err != nil {
                http.Error(w, "localapi: board sprints", http.StatusInternalServerError)
                return
        }
        tags, err := queryTags(ctx, db, user)
        if err != nil {
                http.Error(w, "localapi: board tags", http.StatusInternalServerError)
                return
        }
        taskTags, err := queryTaskTags(ctx, db, projectID)
        if err != nil {
                http.Error(w, "localapi: board task_tags", http.StatusInternalServerError)
                return
        }
        categories, err := queryCategories(ctx, db, projectID)
        if err != nil {
                http.Error(w, "localapi: board categories", http.StatusInternalServerError)
                return
        }
        taskDeps, err := queryTaskDeps(ctx, db, projectID)
        if err != nil {
                http.Error(w, "localapi: board task_deps", http.StatusInternalServerError)
                return
        }
        strategies, err := queryStrategies(ctx, db, projectID)
        if err != nil {
                http.Error(w, "localapi: board strategies", http.StatusInternalServerError)
                return
        }

        // boardTaskRows: the effective-deadline fold over the project's sprints.
        sprintByID := map[string]*sprintWire{}
        for i := range sprints {
                sprintByID[sprints[i].ID] = &sprints[i]
        }
        for i := range tasks {
                t := &tasks[i]
                var sp *sprintWire
                if t.SprintID != nil {
                        sp = sprintByID[*t.SprintID] // nil on a dangling id → unassigned
                }
                ed := effectiveDeadlineOf(t, sp)
                t.EffectiveDueAt, t.EffectiveDueSource, t.EffectiveDueOrigin = ed.at, ed.source, ed.origin
        }

        lean := r.URL.Query().Get("lean") == "1"
        if lean {
                out := boardResponseLean{
                        Project: p, Tasks: orEmptyTasks(tasks), Categories: orEmptyCategories(categories),
                        Sprints: []sprintLeanWire{}, Tags: orEmptyTags(tags), Strategies: orEmptyStrategies(strategies),
                        TaskTags: orEmptyTaskTags(taskTags), TaskDeps: orEmptyTaskDeps(taskDeps),
                }
                for _, s := range sprints {
                        out.Sprints = append(out.Sprints, sprintLeanWire{
                                ID: s.ID, ProjectID: s.ProjectID, Name: s.Name, StartedAt: s.StartedAt,
                                EndedAt: s.EndedAt, CreatedAt: s.CreatedAt, IsDraft: s.IsDraft, Version: s.Version,
                                Status: s.Status, Emoji: s.Emoji, DueAt: s.DueAt, DueOrigin: s.DueOrigin,
                                UpdatedAt: s.UpdatedAt, StrategyID: s.StrategyID,
                                DocChecked: sprintDocCheckedCount(s.Description),
                        })
                }
                body, err := marshalJSON(out)
                if err != nil {
                        http.Error(w, "localapi: board marshal", http.StatusInternalServerError)
                        return
                }
                serveJSON(w, body)
                return
        }
        // The server's empty-set arms always serialize [] (c.json of the
        // arrays the adapters return) — never null. The battery caught the
        // lean path leaking null on its first run: the guards live here, once,
        // for both payload variants.
        body, err := marshalJSON(boardResponse{
                Project: p, Tasks: orEmptyTasks(tasks), Categories: orEmptyCategories(categories),
                Sprints: orEmptySprints(sprints), Tags: orEmptyTags(tags),
                Strategies: orEmptyStrategies(strategies), TaskTags: orEmptyTaskTags(taskTags),
                TaskDeps: orEmptyTaskDeps(taskDeps),
        })
        if err != nil {
                http.Error(w, "localapi: board marshal", http.StatusInternalServerError)
                return
        }
        serveJSON(w, body)
}

func orEmptyTasks(v []taskWire) []taskWire {
        if v == nil {
                return []taskWire{}
        }
        return v
}

func orEmptySprints(v []sprintWire) []sprintWire {
        if v == nil {
                return []sprintWire{}
        }
        return v
}

func orEmptyTags(v []tagWire) []tagWire {
        if v == nil {
                return []tagWire{}
        }
        return v
}

func orEmptyCategories(v []categoryWire) []categoryWire {
        if v == nil {
                return []categoryWire{}
        }
        return v
}

func orEmptyStrategies(v []strategyWire) []strategyWire {
        if v == nil {
                return []strategyWire{}
        }
        return v
}

func orEmptyTaskTags(v []taskTagWire) []taskTagWire {
        if v == nil {
                return []taskTagWire{}
        }
        return v
}

func orEmptyTaskDeps(v []taskDepWire) []taskDepWire {
        if v == nil {
                return []taskDepWire{}
        }
        return v
}

// splitTagIds is the legacy tags split: ” → [], otherwise the comma-joined
// GROUP_CONCAT of tag ids (boardTaskRows).
func splitTagIDs(joined string) []string {
        if joined == "" {
                return []string{}
        }
        return strings.Split(joined, ",")
}

func querySprints(ctx context.Context, db *sql.DB, projectID string) ([]sprintWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT id, project_id, name, started_at, ended_at, created_at, is_draft, version,
                        description, status, emoji, due_at, due_origin_at, updated_at, strategy_id
                 FROM sprints WHERE project_id = ? ORDER BY started_at`, projectID)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []sprintWire
        for rows.Next() {
                var s sprintWire
                if err := rows.Scan(&s.ID, &s.ProjectID, &s.Name, &s.StartedAt, &s.EndedAt, &s.CreatedAt,
                        &s.IsDraft, &s.Version, &s.Description, &s.Status, &s.Emoji, &s.DueAt, &s.DueOrigin,
                        &s.UpdatedAt, &s.StrategyID); err != nil {
                        return nil, err
                }
                out = append(out, s)
        }
        return out, rows.Err()
}

func queryTags(ctx context.Context, db *sql.DB, user string) ([]tagWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at
                 FROM tags t WHERE t.user_id = ? ORDER BY t.name`, user)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []tagWire
        for rows.Next() {
                var t tagWire
                if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.UsageCount, &t.CreatedAt); err != nil {
                        return nil, err
                }
                out = append(out, t)
        }
        return out, rows.Err()
}

func queryTaskTags(ctx context.Context, db *sql.DB, projectID string) ([]taskTagWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT tt.task_id, tg.id, tg.name, tg.color FROM dev_task_tags tt
                 JOIN dev_tasks t ON t.id = tt.task_id JOIN tags tg ON tg.id = tt.tag_id
                 WHERE t.project_id = ? ORDER BY tg.name`, projectID)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []taskTagWire
        for rows.Next() {
                var x taskTagWire
                if err := rows.Scan(&x.TaskID, &x.ID, &x.Name, &x.Color); err != nil {
                        return nil, err
                }
                out = append(out, x)
        }
        return out, rows.Err()
}

func queryCategories(ctx context.Context, db *sql.DB, projectID string) ([]categoryWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT c.id, c.user_id, c.name, c.color_fill, c.color_text, c.is_archived, c.created_at,
                        CASE WHEN c.is_archived = 1 THEN 0
                             ELSE COALESCE((SELECT 1 FROM project_categories pc
                                            WHERE pc.category_id = c.id AND pc.project_id = ?), 0) END AS enabled
                 FROM categories c
                 WHERE c.id IN (SELECT category_id FROM dev_tasks WHERE project_id = ? AND category_id IS NOT NULL)
                    OR (c.is_archived = 0 AND c.id IN (SELECT category_id FROM project_categories WHERE project_id = ?))
                 ORDER BY c.name COLLATE NOCASE, c.created_at`, projectID, projectID, projectID)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []categoryWire
        for rows.Next() {
                var c categoryWire
                if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.ColorFill, &c.ColorText, &c.IsArchived,
                        &c.CreatedAt, &c.Enabled); err != nil {
                        return nil, err
                }
                out = append(out, c)
        }
        return out, rows.Err()
}

func queryTaskDeps(ctx context.Context, db *sql.DB, projectID string) ([]taskDepWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT d.blocker_task_id, d.blocked_task_id FROM dev_task_deps d
                 JOIN dev_tasks t ON t.id = d.blocked_task_id
                 WHERE t.project_id = ? ORDER BY d.created_at, d.blocker_task_id, d.blocked_task_id`, projectID)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []taskDepWire
        for rows.Next() {
                var x taskDepWire
                if err := rows.Scan(&x.BlockerTaskID, &x.BlockedTaskID); err != nil {
                        return nil, err
                }
                out = append(out, x)
        }
        return out, rows.Err()
}

func queryStrategies(ctx context.Context, db *sql.DB, projectID string) ([]strategyWire, error) {
        rows, err := db.QueryContext(ctx,
                `SELECT st.id, st.project_id, st.name, st.description, st.priority, st.status, st.emoji,
                        st.sort_order, st.created_at, st.updated_at
                 FROM strategies st WHERE st.project_id = ? ORDER BY `+strategyPrioOrderSQL, projectID)
        if err != nil {
                return nil, err
        }
        defer rows.Close()
        var out []strategyWire
        for rows.Next() {
                var s strategyWire
                if err := rows.Scan(&s.ID, &s.ProjectID, &s.Name, &s.Description, &s.Priority, &s.Status,
                        &s.Emoji, &s.SortOrder, &s.CreatedAt, &s.UpdatedAt); err != nil {
                        return nil, err
                }
                out = append(out, s)
        }
        return out, rows.Err()
}

// marshalJSON is encoding/json with no HTML escaping — the server's
// c.json() does not escape < > & and neither may the local API (a
// byte-honest body would otherwise differ on any title carrying them).
func marshalJSON(v any) (string, error) {
        var b strings.Builder
        enc := json.NewEncoder(&b)
        enc.SetEscapeHTML(false)
        if err := enc.Encode(v); err != nil {
                return "", err
        }
        return strings.TrimSuffix(b.String(), "\n"), nil
}
