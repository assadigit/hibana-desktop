package localapi

// search.go — M26/M27 (the dashboard/projects search round, part (a)'s
// buildable core, PARITY row 505's flip): GET /api/search — the command
// palette's 7-group data arm, owned at Lane B on a warm mirror over the
// v15 FTS family (schema_v15.go — the five vtables this round mirrored).
// The dashboard family's LAST gateway data lane closes here.
//
// Parity source (the repo's own files @ the SYNC_REF pin 7f6e8fe3):
// src/routes/search.ts:34-179 — the searchSchema twin, the exact-phrase
// MATCH grammar, the seven groups' SQL verbatim, the vault LIKE + ESCAPE +
// snippetOf, the etag-wrapped JSON envelope. The JSON body is PURE DATA
// (zero localized strings — the palette renders every label client-side),
// so the arm owes NO me-cache (unlike the fragment arms).
//
// THE TWO DECLINES (the arm's own honesty, never errors):
//   - the htmx shape (HX-Request) — search.ts:166 renders a project-list
//     fragment, a WEB-page surface; command-palette.js:316 is the route's
//     ONLY consumer (JSON only, grep-verified at the pin), and no bundled
//     island page drives the fragment — the S15 law keeps it gateway;
//   - the cold mirror — the G8 passthrough: the palette's own best-effort
//     catch (command-palette.js's `/* search is best-effort */`) owns the
//     cold surface honestly, so the first-run behavior stays the live
//     server's own and the CLIENT owes zero changes (the audit §1.2).
//
// The differential battery (difftest_search_test.go,
// TestM26DifferentialSearch) proves the parity against the real localnode
// at SYNC_REF: the seven groups' deep compare, the phrase semantics, the
// snippet windows, the vault's escaped-wildcard arms, the ordering, the
// rule-1 isolation, the 400 arms, and the envelope's exact key set.

import (
	"database/sql"
	"net/http"
	"strings"

	"hibana/desktop/internal/store"
)

// ---------------------------------------------------------- GET /api/search

// lookupSearch owns GET /api/search's JSON arm on a warm mirror — the M26
// flip (row 505). Declines: the htmx shape (the S15 law — no bundled page
// drives the legacy fragment) and the cold mirror (the G8 passthrough).
func (reg *Registry) lookupSearch(r *http.Request, path string) (http.Handler, bool) {
	if path != "/api/search" || r.Method != http.MethodGet {
		return nil, false
	}
	if r.Header.Get("HX-Request") != "" {
		return nil, false // the htmx branch is a web-page surface (Lane C/D)
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — the live server is the only honest source
	}
	return http.HandlerFunc(reg.serveSearch), true
}

// searchProjectWire is one projects-group row: the FULL projects row
// (search.ts:40-48 reads p.*) — the same 20 columns projectWire carries,
// MINUS the tags array (the search route never appends one).
type searchProjectWire struct {
	ID               string  `json:"id"`
	UserID           string  `json:"user_id"`
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	Type             string  `json:"type"`
	Status           string  `json:"status"`
	SortOrder        int64   `json:"sort_order"`
	LatestNote       string  `json:"latest_note"`
	ProgressPercent  *int64  `json:"progress_percent"`
	ArchivedState    *string `json:"archived_state"`
	ClientName       *string `json:"client_name"`
	DueDate          *string `json:"due_date"`
	RemindersEnabled int64   `json:"reminders_enabled"`
	FolderID         *string `json:"folder_id"`
	LogoPath         *string `json:"logo_path"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeletedAt        *string `json:"deleted_at"`
	PinnedAt         *string `json:"pinned_at"`
	CoverShotID      *string `json:"cover_shot_id"`
	// P&T D1: the 0079 column (the additive key the server's SELECT * serves).
	LastCheckedAt *string `json:"last_checked_at"`
}

// searchNoteWire is one notes-group row (NoteHit): the ~12-token snippet
// window around the first CONTENT hit (snippet(quick_notes_fts, 1, ...) —
// column 1 = content), so an untitled note's palette row says WHERE the
// query hit.
type searchNoteWire struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Snippet string `json:"snippet"`
}

// searchBacklogWire is one backlog-group row (BacklogHit — the SQL's own
// four columns; the TS type's doc_id is never selected, so the wire carries
// no such key).
type searchBacklogWire struct {
	ID           string `json:"id"`
	ProjectID    string `json:"project_id"`
	Title        string `json:"title"`
	ProjectTitle string `json:"project_title"`
}

// searchSadhanaWire is one sadhana-group row (SadhanaHit).
type searchSadhanaWire struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Quadrant int64  `json:"quadrant"`
}

// searchCanvasWire is one canvas-group row (CanvasHit — text-bearing types
// only: note/comment/block; the type filter is the query's own law).
type searchCanvasWire struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Board string `json:"board"`
}

// searchTaskWire is one tasks-group row (TaskHit — title + the label names
// through the denormalized search_tags column).
type searchTaskWire struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	Priority     string `json:"priority"`
	ProjectID    string `json:"project_id"`
	ProjectTitle string `json:"project_title"`
}

// searchVaultWire is one vault-group row (VaultHit — the LIKE group: the
// substrate substring semantics + the ~64-char snippetOf window, S62/S67).
type searchVaultWire struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Starred  int64   `json:"starred"`
	Folder   *string `json:"folder"`
	FolderID *string `json:"folder_id"`
	Snippet  string  `json:"snippet"`
}

// searchResponse is the route's JSON envelope — the exact key order
// search.ts:178 answers with.
type searchResponse struct {
	Projects []searchProjectWire `json:"projects"`
	Notes    []searchNoteWire    `json:"notes"`
	Backlog  []searchBacklogWire `json:"backlog"`
	Sadhana  []searchSadhanaWire `json:"sadhana"`
	Canvas   []searchCanvasWire  `json:"canvas"`
	Tasks    []searchTaskWire    `json:"tasks"`
	Vault    []searchVaultWire   `json:"vault"`
}

// serveSearch is search.ts's JSON arm verbatim: the searchSchema twin (q
// 1-200 UTF-16 units — the JS length law, else the same 400 invalid_input),
// the phrase MATCH grammar ("q" with the inner quotes doubled), the seven
// groups' server SQL byte-for-byte, and the etag-wrapped JSON answer.
func (reg *Registry) serveSearch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w) // an unwarm registry never dispatches here; the belt answers 404
		return
	}
	// searchSchema (schemas.ts:223): q 1-200 (JS String.length semantics —
	// the utf16 law; the empty/absent q and the 201-unit q both answer the
	// same 400 invalid_input).
	q := r.URL.Query().Get("q")
	if q == "" || store.JSUtf16Len(q) > 200 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// The exact-phrase MATCH grammar (search.ts:38): the query quoted, the
	// inner quotes doubled — "star map" finds the phrase, not fuzzy variants.
	match := `"` + strings.ReplaceAll(q, `"`, `""`) + `"`

	// Group 1 — projects (search.ts:40-48): the mirrored projects_fts (v8)
	// + the deleted/archived filters, updated_at DESC, LIMIT 20.
	projects := []searchProjectWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT p.id, p.user_id, p.title, p.description, p.type, p.status, p.sort_order, p.latest_note,
                                p.progress_percent, p.archived_state, p.client_name, p.due_date, p.reminders_enabled,
                                p.folder_id, p.logo_path, p.created_at, p.updated_at, p.deleted_at, p.pinned_at, p.cover_shot_id,
                                p.last_checked_at
                         FROM projects_fts f
                         JOIN projects p ON p.rowid = f.rowid
                         WHERE p.user_id = ? AND p.deleted_at IS NULL
                           AND (p.archived_state IS NULL OR p.archived_state != 'offline')
                           AND projects_fts MATCH ?
                         ORDER BY p.updated_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search projects", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var p searchProjectWire
			if serr := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status,
				&p.SortOrder, &p.LatestNote, &p.ProgressPercent, &p.ArchivedState, &p.ClientName,
				&p.DueDate, &p.RemindersEnabled, &p.FolderID, &p.LogoPath, &p.CreatedAt,
				&p.UpdatedAt, &p.DeletedAt, &p.PinnedAt, &p.CoverShotID, &p.LastCheckedAt); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search projects scan", http.StatusInternalServerError)
				return
			}
			projects = append(projects, p)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search projects walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 2 — notes (search.ts:58-64): the mirrored quick_notes_fts (v15)
	// + the ~12-token snippet window around the first CONTENT hit.
	notes := []searchNoteWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT n.id, n.title, n.kind, snippet(quick_notes_fts, 1, '', '', '…', 12) AS snippet FROM quick_notes_fts f
                         JOIN quick_notes n ON n.rowid = f.rowid
                         WHERE n.user_id = ? AND n.deleted_at IS NULL AND quick_notes_fts MATCH ?
                         ORDER BY n.updated_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search notes", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var n searchNoteWire
			if serr := rows.Scan(&n.ID, &n.Title, &n.Kind, &n.Snippet); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search notes scan", http.StatusInternalServerError)
				return
			}
			notes = append(notes, n)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search notes walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 3 — backlog (search.ts:70-78): the mirrored backlog_docs_fts
	// (v15) ⋈ projects — rule 1 via the join, the deleted-project filter.
	backlog := []searchBacklogWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT d.id, d.project_id, d.title, p.title AS project_title
                         FROM backlog_docs_fts f
                         JOIN backlog_docs d ON d.rowid = f.rowid
                         JOIN projects p ON p.id = d.project_id
                         WHERE p.user_id = ? AND p.deleted_at IS NULL AND backlog_docs_fts MATCH ?
                         ORDER BY d.updated_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search backlog", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var d searchBacklogWire
			if serr := rows.Scan(&d.ID, &d.ProjectID, &d.Title, &d.ProjectTitle); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search backlog scan", http.StatusInternalServerError)
				return
			}
			backlog = append(backlog, d)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search backlog walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 4 — sadhana (search.ts:83-89): the mirrored sadhana_tasks_fts
	// (v15); cleared/archived tasks stay searchable (the user's history).
	sadhana := []searchSadhanaWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT t.id, t.title, t.quadrant FROM sadhana_tasks_fts f
                         JOIN sadhana_tasks t ON t.rowid = f.rowid
                         WHERE t.user_id = ? AND t.deleted_at IS NULL AND sadhana_tasks_fts MATCH ?
                         ORDER BY t.updated_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search sadhana", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var s searchSadhanaWire
			if serr := rows.Scan(&s.ID, &s.Title, &s.Quadrant); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search sadhana scan", http.StatusInternalServerError)
				return
			}
			sadhana = append(sadhana, s)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search sadhana walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 5 — canvas (search.ts:97-104): the mirrored canvas_elements_fts
	// (v15) — text-bearing types only (the query-time type filter is the
	// route's own law), the `deleted` integer tombstone.
	canvas := []searchCanvasWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT e.id, e.type, e.board FROM canvas_elements_fts f
                         JOIN canvas_elements e ON e.rowid = f.rowid
                         WHERE e.user_id = ? AND e.deleted = 0 AND e.type IN ('note','comment','block')
                           AND canvas_elements_fts MATCH ?
                         ORDER BY e.updated_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search canvas", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var c searchCanvasWire
			if serr := rows.Scan(&c.ID, &c.Type, &c.Board); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search canvas scan", http.StatusInternalServerError)
				return
			}
			canvas = append(canvas, c)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search canvas walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 6 — tasks (search.ts:115-123): the mirrored dev_tasks_fts (v15)
	// ⋈ projects — title + the label names (search_tags), created_at DESC.
	tasks := []searchTaskWire{}
	{
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT t.id, t.title, t.status, t.priority, t.project_id, p.title AS project_title
                         FROM dev_tasks_fts f
                         JOIN dev_tasks t ON t.rowid = f.rowid
                         JOIN projects p ON p.id = t.project_id
                         WHERE p.user_id = ? AND p.deleted_at IS NULL AND dev_tasks_fts MATCH ?
                         ORDER BY t.created_at DESC LIMIT 20`,
			user, match)
		if qerr != nil {
			http.Error(w, "localapi: search tasks", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var s searchTaskWire
			if serr := rows.Scan(&s.ID, &s.Title, &s.Status, &s.Priority, &s.ProjectID, &s.ProjectTitle); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search tasks scan", http.StatusInternalServerError)
				return
			}
			tasks = append(tasks, s)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search tasks walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
	}

	// Group 7 — vault (search.ts:138-164): the LIKE scan on vault_notes
	// (title/content, ESCAPE '\' — substring semantics, NOT FTS) ⋈ the
	// folder name; the wildcards in the query are escaped so a stray % or _
	// must not match everything. At personal scale the scan is fast and
	// gives the palette its type-ahead substrate.
	vault := []searchVaultWire{}
	{
		pattern := "%" + searchEscapeLike(q) + "%"
		rows, qerr := reg.store.DB().QueryContext(ctx,
			`SELECT n.id, n.title, n.content, n.starred, f.name AS folder, n.folder_id
                         FROM vault_notes n
                         LEFT JOIN note_folders f ON f.id = n.folder_id
                         WHERE n.user_id = ? AND n.deleted_at IS NULL
                           AND (n.title LIKE ? ESCAPE '\' OR n.content LIKE ? ESCAPE '\')
                         ORDER BY n.updated_at DESC LIMIT 20`,
			user, pattern, pattern)
		if qerr != nil {
			http.Error(w, "localapi: search vault", http.StatusInternalServerError)
			return
		}
		type vaultRow struct {
			id, title, content string
			starred            int64
			folder, folderID   sql.NullString
		}
		var vr []vaultRow
		for rows.Next() {
			var v vaultRow
			if serr := rows.Scan(&v.id, &v.title, &v.content, &v.starred, &v.folder, &v.folderID); serr != nil {
				rows.Close()
				http.Error(w, "localapi: search vault scan", http.StatusInternalServerError)
				return
			}
			vr = append(vr, v)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			http.Error(w, "localapi: search vault walk", http.StatusInternalServerError)
			return
		}
		rows.Close()
		lowerQ := strings.ToLower(q)
		for _, v := range vr {
			var folder, folderID *string
			if v.folder.Valid {
				folder = &v.folder.String
			}
			if v.folderID.Valid {
				folderID = &v.folderID.String
			}
			// The hit substrate (search.ts:163): the CONTENT window when the
			// content carries the hit, else the title.
			over := v.title
			if v.content != "" && strings.Contains(strings.ToLower(v.content), lowerQ) {
				over = v.content
			}
			vault = append(vault, searchVaultWire{
				ID: v.id, Title: v.title, Starred: v.starred,
				Folder: folder, FolderID: folderID,
				Snippet: searchSnippetOf(over, lowerQ),
			})
		}
	}

	body, err := marshalJSON(searchResponse{
		Projects: projects, Notes: notes, Backlog: backlog, Sadhana: sadhana,
		Canvas: canvas, Tasks: tasks, Vault: vault,
	})
	if err != nil {
		http.Error(w, "localapi: search marshal", http.StatusInternalServerError)
		return
	}
	serveJSON(w, body) // etag(c, c.json(...)) — the weak validator + private, no-cache
}

// searchEscapeLike is search.ts:138's escape (q.replace(/[\\%_]/g, ch =>
// '\' + ch)): backslash, percent, underscore each gain a backslash so the
// LIKE stays a substring scan of the LITERAL query.
func searchEscapeLike(q string) string {
	var b strings.Builder
	for _, ch := range q {
		if ch == '\\' || ch == '%' || ch == '_' {
			b.WriteByte('\\')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// searchSnippetOf is search.ts:149-156's snippetOf verbatim: a ~64-unit
// window around the first lowercase hit (24 before, 64 wide, the ellipses
// at both cut edges, the window trimmed) — the index and slice arithmetic
// in UTF-16 code units (JS String.indexOf/slice semantics — the utf16 law;
// the battery's Persian + emoji arms pin the units).
func searchSnippetOf(text, lowerQ string) string {
	hay := strings.ToLower(text)
	byteIdx := strings.Index(hay, lowerQ)
	if byteIdx < 0 {
		return strings.TrimSpace(utf16Slice(text, 0, 64))
	}
	idx := utf16UnitsBefore(hay, byteIdx)
	start := 0
	if idx-24 > 0 {
		start = idx - 24
	}
	total := utf16Len(text)
	end := total
	if start+64 < end {
		end = start + 64
	}
	s := ""
	if start > 0 {
		s += "…"
	}
	s += strings.TrimSpace(utf16Slice(text, start, end))
	if end < total {
		s += "…"
	}
	return s
}

// utf16UnitsBefore converts a BYTE offset in s to the count of UTF-16 code
// units before it (JS string indexing: "abc".indexOf("c") is a unit index
// — Persian and astral text need the conversion).
func utf16UnitsBefore(s string, byteIdx int) int {
	n := 0
	for i, ch := range s {
		if i >= byteIdx {
			break
		}
		if ch > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}
