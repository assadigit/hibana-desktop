package localapi

// sadhana.go — the S19 To-do READ endpoints, ported query-for-query from
// the server (the parity source; the samples in docs/desktop/samples/
// todo.json pin the shapes):
//
//   - GET /api/sadhana          src/routes/sadhana/quadrants.ts:25 (JSON arm —
//     the htmx zone arm is NOT owned: fragments are web-page surfaces, the
//     S15 list's htmx-arm law)
//   - GET /api/sadhana/archive   src/routes/sadhana/archive.ts:47 (JSON arm)
//   - GET /api/sadhana/focus/:q  src/routes/sadhana/quadrants.ts:212 (the
//     focusZone fragment — the spec's §9.2 "focus data" read)
//   - GET /api/sadhana/rename/:q src/routes/sadhana/quadrants.ts:95 (the
//     rename form fragment — the "quadrant metadata" read)
//
// OWNERSHIP (decision 80): the JSON arms are owned exactly when the mirror
// is WARM + the chrome me-cache exists (the ctx — lang/cal/tz/today —
// derives from the me cache's language_pref + timezone); the HX-Request
// arms of the board + archive are NOT owned (the dashboard's zone surfaces
// ride Lane C, the S15 htmx-arm law); the focus + rename fragments are
// owned whenever warm (their ONLY arm — the spec's own lane assignment
// for the To-do family, row S19's "focus, quadrant metadata").
//
// The board route's server-side resetDueRecurring side effect is OWNED since
// S21 (spec §9.4): serveSadhanaBoard runs the local twin (store.
// ResetDueRecurring) BEFORE loadSadhanaAll, exactly where the server runs it
// (quadrants.ts:27) — the boundary RECON §22.6 recorded is closed.

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// ------------------------------------------------------------- the Lookup arm

// lookupSadhana owns the four S19 reads on a warm mirror with a me-cache.
// The path grammar mirrors the server's own registration set; the invalid
// quadrant arms are owned 400s (the server's Number() → NaN → the includes
// check → errJson invalid_input — the samples' captured 400s).
func (reg *Registry) lookupSadhana(r *http.Request, path string) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — the live server is the only honest source
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false // no me cache — the ctx (lang/tz) is not honestly derivable
	}
	switch {
	case path == "/api/sadhana" && r.Method == http.MethodGet:
		if r.Header.Get("HX-Request") != "" {
			return nil, false // the htmx zone arm is a web-page surface (Lane C)
		}
		return http.HandlerFunc(reg.serveSadhanaBoard), true
	case path == "/api/sadhana/archive" && r.Method == http.MethodGet:
		if r.Header.Get("HX-Request") != "" {
			return nil, false // the archive zone arm is a web-page surface (Lane C)
		}
		return http.HandlerFunc(reg.serveSadhanaArchive), true
	case strings.HasPrefix(path, "/api/sadhana/focus/") && r.Method == http.MethodGet:
		q, ok := parseQuadrantParam(strings.TrimPrefix(path, "/api/sadhana/focus/"))
		if !ok {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
			}), true
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveSadhanaFocus(w, r, q)
		}), true
	case strings.HasPrefix(path, "/api/sadhana/rename/") && r.Method == http.MethodGet:
		q, ok := parseQuadrantParam(strings.TrimPrefix(path, "/api/sadhana/rename/"))
		if !ok {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
			}), true
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveSadhanaRename(w, r, q)
		}), true
	}
	return nil, false
}

// parseQuadrantParam is the server's Number(param) + [1,2,3,4].includes
// check: any integer 1-4 is valid; everything else (non-numeric, out of
// range) is the 400 invalid_input arm.
func parseQuadrantParam(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 4 {
		return 0, false
	}
	return n, true
}

// ------------------------------------------------------------- the board ctx

// sadhanaCtx is the render ctx (render.ts ctxOf): the user's language +
// calendar + timezone + "today" in that timezone, derived from the mirror's
// me cache (the chrome capture — /api/auth/me carries language_pref +
// timezone verbatim).
type sadhanaCtx struct {
	lang  string // "en" | "fa" (localeOf: the user's language_pref)
	cal   string // "gregorian" | "shamsi" (calendarFor(lang))
	tz    string // the user's timezone (IANA; the me cache's value)
	today string // todayIn(tz): 'YYYY-MM-DD' in the user's timezone
}

// mePrefs is the me cache's decoded user block (the fields the ctx needs).
type mePrefs struct {
	User struct {
		LanguagePref string `json:"language_pref"`
		Timezone     string `json:"timezone"`
	} `json:"user"`
}

// loadSadhanaCtx reads the me cache + computes the ctx exactly the way
// ctxOf does (localeOf: fa → fa else en; calendarFor: fa → shamsi else
// gregorian; todayIn with the tz shape validation + the UTC fallback).
func (reg *Registry) loadSadhanaCtx(ctx context.Context) (sadhanaCtx, bool) {
	e, ok, err := reg.store.GetChrome(ctx, "me")
	if err != nil || !ok {
		return sadhanaCtx{}, false
	}
	var me mePrefs
	if err := jsonUnmarshal(e.Body, &me); err != nil {
		return sadhanaCtx{}, false
	}
	c := sadhanaCtx{lang: "en", cal: "gregorian", tz: me.User.Timezone}
	if me.User.LanguagePref == "fa" {
		c.lang = "fa"
		c.cal = "shamsi"
	}
	c.today = todayIn(c.tz)
	return c, true
}

// ------------------------------------------------------------- the data layer

// sdTask mirrors one sadhana_tasks row (the loadAll SELECT * scan order =
// the 0018 DDL's column order).
type sdTask struct {
	ID          string
	UserID      string
	Quadrant    int64
	Title       string
	Emoji       string
	Fuzzy       sql.NullString
	DueDate     sql.NullString
	DueTime     sql.NullString
	Done        int64
	DeletedAt   sql.NullString
	Pinned      int64
	ClearedAt   sql.NullString
	Position    int64
	Progress    string
	Note        string
	Recurring   int64
	RecurType   sql.NullString
	RecurConfig string
	RecurLast   sql.NullString
	CreatedAt   string
	UpdatedAt   string
}

const sdTaskCols = `id, user_id, quadrant, title, emoji, fuzzy, due_date, due_time, done, deleted_at,
        pinned, cleared_at, position, progress, note, recurring, recur_type, recur_config, recur_last,
        created_at, updated_at`

func scanSdTask(sc interface{ Scan(...any) error }) (sdTask, error) {
	var t sdTask
	err := sc.Scan(&t.ID, &t.UserID, &t.Quadrant, &t.Title, &t.Emoji, &t.Fuzzy, &t.DueDate, &t.DueTime,
		&t.Done, &t.DeletedAt, &t.Pinned, &t.ClearedAt, &t.Position, &t.Progress, &t.Note, &t.Recurring,
		&t.RecurType, &t.RecurConfig, &t.RecurLast, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// sdStyle is the quadrant's picked icon + accent (loadAll's styles map).
type sdStyle struct {
	Icon   *string
	Accent *string
}

// sdNote is one journal row (loadAll's ranked noteRows + the legacy merge).
type sdNote struct {
	ID        string
	TaskID    string
	Text      string
	CreatedAt string
	Total     int // cnt — the per-task window total (the non-legacy rows carry it)
	Legacy    bool
}

// sdBoardData is loadAll's return (the maps the renders share).
type sdBoardData struct {
	tasks  []sdTask
	tags   map[string][]string // task_id → tag ids (insert order)
	names  map[int64]string    // quadrant → custom name
	subs   map[int64]sql.NullString
	styles map[int64]*sdStyle
	notes  map[string][]sdNote // task_id → the latest-20 notes (newest first) + legacy
}

// loadSadhanaAll is loadAll's port (data.ts:14-66) — the one aggregate
// query set every S19 read shares. The SQL is the server's own, verbatim.
func loadSadhanaAll(ctx context.Context, db *sql.DB, user string) (*sdBoardData, error) {
	d := &sdBoardData{
		tags:   map[string][]string{},
		names:  map[int64]string{},
		subs:   map[int64]sql.NullString{},
		styles: map[int64]*sdStyle{},
		notes:  map[string][]sdNote{},
	}
	rows, err := db.QueryContext(ctx,
		`SELECT `+sdTaskCols+` FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND cleared_at IS NULL`, user)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		t, serr := scanSdTask(rows)
		if serr != nil {
			rows.Close()
			return nil, serr
		}
		d.tasks = append(d.tasks, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	tagRows, err := db.QueryContext(ctx,
		`SELECT task_id, tag FROM sadhana_tags WHERE task_id IN (SELECT id FROM sadhana_tasks WHERE user_id = ?)`, user)
	if err != nil {
		return nil, err
	}
	for tagRows.Next() {
		var taskID, tag string
		if err := tagRows.Scan(&taskID, &tag); err != nil {
			tagRows.Close()
			return nil, err
		}
		d.tags[taskID] = append(d.tags[taskID], tag)
	}
	if err := tagRows.Err(); err != nil {
		tagRows.Close()
		return nil, err
	}
	tagRows.Close()

	nameRows, err := db.QueryContext(ctx,
		`SELECT quadrant, name, subtitle, icon_id, accent_color FROM sadhana_quadrant_names WHERE user_id = ?`, user)
	if err != nil {
		return nil, err
	}
	for nameRows.Next() {
		var q int64
		var name string
		var sub, icon, accent sql.NullString
		if err := nameRows.Scan(&q, &name, &sub, &icon, &accent); err != nil {
			nameRows.Close()
			return nil, err
		}
		d.names[q] = name
		d.subs[q] = sub
		d.styles[q] = &sdStyle{Icon: nullStrPtr(icon), Accent: nullStrPtr(accent)}
	}
	if err := nameRows.Err(); err != nil {
		nameRows.Close()
		return nil, err
	}
	nameRows.Close()

	noteRows, err := db.QueryContext(ctx,
		`WITH ranked AS (
       SELECT u.id, u.task_id, u.text, u.created_at,
              ROW_NUMBER() OVER (PARTITION BY u.task_id ORDER BY u.created_at DESC, u.id DESC) AS rn,
              COUNT(*) OVER (PARTITION BY u.task_id) AS cnt
       FROM sadhana_updates u
       JOIN sadhana_tasks t ON t.id = u.task_id
       WHERE t.user_id = ? AND t.deleted_at IS NULL AND t.cleared_at IS NULL
     )
     SELECT id, task_id, text, created_at, cnt FROM ranked WHERE rn <= 20
     ORDER BY task_id, created_at DESC, id DESC`, user)
	if err != nil {
		return nil, err
	}
	for noteRows.Next() {
		var n sdNote
		if err := noteRows.Scan(&n.ID, &n.TaskID, &n.Text, &n.CreatedAt, &n.Total); err != nil {
			noteRows.Close()
			return nil, err
		}
		d.notes[n.TaskID] = append(d.notes[n.TaskID], n)
	}
	if err := noteRows.Err(); err != nil {
		noteRows.Close()
		return nil, err
	}
	noteRows.Close()

	// The legacy note merge (loadAll's task loop): the pre-0038 note column
	// rides as the OLDEST extra entry; the total counts it.
	for _, t := range d.tasks {
		if strings.TrimSpace(t.Note) != "" {
			d.notes[t.ID] = append(d.notes[t.ID], sdNote{
				ID: "legacy:" + t.ID, TaskID: t.ID, Text: t.Note, CreatedAt: t.UpdatedAt, Legacy: true,
			})
		}
	}
	return d, nil
}

// noteTotal is the per-task TRUE total: the window's cnt (+1 when a legacy
// note merged — loadAll's noteTotals loop).
func noteTotal(d *sdBoardData, taskID string) int {
	t := 0
	for _, n := range d.notes[taskID] {
		if !n.Legacy {
			t = n.Total
		}
	}
	if t == 0 {
		return len(d.notes[taskID])
	}
	return t
}

// orderedTasks is the focus fragment's open/done split (fragments.ts:128-129):
// open = the quadrant's undone tasks in taskOrder (pinned → position →
// newest-created first); done = done tasks by updated_at DESC (string
// compare, the server's localeCompare on ISO-8601 UTC stamps).
func orderedTasks(tasks []sdTask, quadrant int64, done bool) []sdTask {
	var out []sdTask
	for _, t := range tasks {
		if t.Quadrant != quadrant {
			continue
		}
		if (t.Done == 1) == done {
			out = append(out, t)
		}
	}
	if !done {
		stableSortSd(out, sdTaskOrder)
	} else {
		stableSortSd(out, func(a, b sdTask) bool { return b.UpdatedAt < a.UpdatedAt })
	}
	return out
}

// sdTaskOrder is taskOrder (render.ts:175-179): pinned first, then
// position ascending, then created_at DESC (string compare — the ISO
// stamps order lexically).
func sdTaskOrder(a, b sdTask) bool {
	if a.Pinned != b.Pinned {
		return a.Pinned > b.Pinned
	}
	if a.Position != b.Position {
		return a.Position < b.Position
	}
	return b.CreatedAt < a.CreatedAt
}

// stableSortSd is a stable insertion sort (the fixtures are tiny; JS
// Array.prototype.sort is stable since ES2019 and the server relies on it).
func stableSortSd(ts []sdTask, less func(a, b sdTask) bool) {
	for i := 1; i < len(ts); i++ {
		for j := i; j > 0 && less(ts[j], ts[j-1]); j-- {
			ts[j], ts[j-1] = ts[j-1], ts[j]
		}
	}
}

// ------------------------------------------------------------- the board JSON

// serveSadhanaBoard is the JSON branch of GET /api/sadhana (quadrants.ts:25-91):
// the whole-board payload — quadrant meta (names/subtitles/order), the
// bilingual quads, the tag vocabulary, and the full task set with the
// latest-20-capped journals + honest totals.
func (reg *Registry) serveSadhanaBoard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	// The board-load recurrence reset (quadrants.ts:27 — the reset runs
	// BEFORE loadAll, on the user's own timezone via the ctx): the S21
	// port (spec §9.4). The server's route awaits its reset before
	// reading, so the local twin does too — an error is the board's own
	// 500, mirroring the server's Hono error arm.
	if _, err := reg.store.ResetDueRecurring(ctx, user, bctx.today, store.NowISO()); err != nil {
		http.Error(w, "localapi: sadhana recurrence reset", http.StatusInternalServerError)
		return
	}
	d, err := loadSadhanaAll(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: sadhana board", http.StatusInternalServerError)
		return
	}
	orderRaw, _ := reg.store.GetSadhanaQuadrantOrder(ctx)
	body := buildSadhanaBoardJSON(d, bctx, parseQuadrantOrder(orderRaw))
	serveJSON(w, body)
}

// buildSadhanaBoardJSON assembles the payload (the key order follows the
// server's c.json literal for eyeballing; the differential compares
// objects unordered by rule 4).
func buildSadhanaBoardJSON(d *sdBoardData, c sadhanaCtx, order []int) string {
	var b strings.Builder
	b.WriteString(`{"ok":true,"today":` + jsonStr(c.today))
	b.WriteString(`,"lang":` + jsonStr(c.lang))
	b.WriteString(`,"cal":` + jsonStr(c.cal))
	b.WriteString(`,"tz":` + jsonStr(c.tz))
	b.WriteString(`,"names":{`)
	first := true
	for _, q := range quadrantsAll {
		if n, has := d.names[int64(q.ID)]; has {
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(`"` + strconv.Itoa(q.ID) + `":` + jsonStr(n))
		}
	}
	b.WriteString(`},"subtitles":{`)
	first = true
	for _, q := range orderedQuadrants(order) {
		if !first {
			b.WriteByte(',')
		}
		first = false
		b.WriteString(`"` + strconv.Itoa(q.ID) + `":` + jsonStr(sdSubtitle(d, q, c.lang)))
	}
	b.WriteString(`},"order":[`)
	for i, id := range order {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(id))
	}
	b.WriteString(`],"quadrants":[`)
	for i, q := range orderedQuadrants(order) {
		if i > 0 {
			b.WriteByte(',')
		}
		custom := sdIconID(d, q.ID)
		eff := q.Icon
		if custom != nil && !glyphIDs[*custom] {
			eff = *custom
		}
		b.WriteString(`{"id":` + strconv.Itoa(q.ID) + `,"icon":` + jsonStr(eff) + `,"name":` + jsonStr(sdQName(d, q, c.lang)) + `}`)
	}
	b.WriteString(`],"quads":[`)
	for i, q := range orderedQuadrants(order) {
		if i > 0 {
			b.WriteByte(',')
		}
		iconIDv := "null"
		if v := sdIconID(d, q.ID); v != nil {
			iconIDv = jsonStr(*v)
		}
		accentv := "null"
		if st := d.styles[int64(q.ID)]; st != nil && st.Accent != nil {
			accentv = jsonStr(*st.Accent)
		}
		subEn, subFa := sdSubtitlePair(d, q)
		b.WriteString(`{"id":` + strconv.Itoa(q.ID) + `,"icon":` + jsonStr(q.Icon) + `,"icon_id":` + iconIDv + `,"accent":` + accentv +
			`,"name_en":` + jsonStr(sdQName(d, q, "en")) + `,"name_fa":` + jsonStr(sdQName(d, q, "fa")) +
			`,"sub_en":` + jsonStr(subEn) + `,"sub_fa":` + jsonStr(subFa) + `}`)
	}
	b.WriteString(`],"tags":[`)
	for i, tg := range sadhanaTags {
		if i > 0 {
			b.WriteByte(',')
		}
		text := tg.En
		if c.lang == "fa" {
			text = tg.Fa
		}
		b.WriteString(`{"id":` + jsonStr(tg.ID) + `,"icon":` + jsonStr(tg.Icon) + `,"text":` + jsonStr(text) + `}`)
	}
	b.WriteString(`],"tasks":{`)
	for qi, q := range quadrantsAll {
		if qi > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"` + strconv.Itoa(q.ID) + `":[`)
		first = true
		for _, t := range d.tasks {
			if t.Quadrant != int64(q.ID) {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(sdTaskJSON(t, d))
		}
		b.WriteString(`]`)
	}
	b.WriteString(`}}`)
	return b.String()
}

// sdTaskJSON is one tasks-by-quadrant row (quadrants.ts:35-56 — the ?? ”
// coalescing on every nullable field; done/pinned/recur as booleans).
func sdTaskJSON(t sdTask, d *sdBoardData) string {
	var b strings.Builder
	b.WriteString(`{"id":` + jsonStr(t.ID))
	b.WriteString(`,"emoji":` + jsonStr(t.Emoji))
	b.WriteString(`,"title":` + jsonStr(t.Title))
	b.WriteString(`,"fuzzy":` + jsonStr(nullStr(t.Fuzzy)))
	b.WriteString(`,"date":` + jsonStr(nullStr(t.DueDate)))
	b.WriteString(`,"time":` + jsonStr(nullStr(t.DueTime)))
	b.WriteString(`,"tags":[`)
	for i, tag := range d.tags[t.ID] {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(jsonStr(tag))
	}
	b.WriteString(`],"done":` + boolJSON(t.Done == 1))
	b.WriteString(`,"pinned":` + boolJSON(t.Pinned == 1))
	b.WriteString(`,"pos":` + strconv.FormatInt(t.Position, 10))
	b.WriteString(`,"progress":` + jsonStr(t.Progress))
	b.WriteString(`,"note":` + jsonStr(t.Note))
	b.WriteString(`,"recur":` + boolJSON(t.Recurring == 1))
	b.WriteString(`,"recur_type":` + jsonStr(nullStr(t.RecurType)))
	b.WriteString(`,"recur_config":` + jsonStr(t.RecurConfig))
	b.WriteString(`,"updates":[`)
	for i, n := range d.notes[t.ID] {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":` + jsonStr(n.ID) + `,"text":` + jsonStr(n.Text) + `,"ts":` + jsonStr(n.CreatedAt) + `}`)
	}
	b.WriteString(`],"updates_total":` + strconv.Itoa(noteTotal(d, t.ID)))
	b.WriteString(`}`)
	return b.String()
}

// sdSubtitle is the board JSON's subtitles value (quadrants.ts:65):
// `subtitles.get(q.id) ?? builtin` — a custom row's subtitle wins; NULL
// (the JS null) and the absent row both fall to the built-in (localized).
func sdSubtitle(d *sdBoardData, q quadrant, lang string) string {
	if sub, has := d.subs[int64(q.ID)]; has && sub.Valid && sub.String != "" {
		return sub.String
	}
	if lang == "fa" {
		return q.SubtitleFa
	}
	return q.SubtitleEn
}

// sdSubtitlePair is the quads' sub_en/sub_fa (quadrants.ts:85-86): the
// custom subtitle applies to BOTH langs (a null custom → the built-in).
func sdSubtitlePair(d *sdBoardData, q quadrant) (string, string) {
	if sub, has := d.subs[int64(q.ID)]; has && sub.Valid && sub.String != "" {
		return sub.String, sub.String
	}
	return q.SubtitleEn, q.SubtitleFa
}

// sdIconID is the quadrant's raw custom icon value (styles.get(q)?.icon).
func sdIconID(d *sdBoardData, q int) *string {
	if st := d.styles[int64(q)]; st != nil && st.Icon != nil {
		return st.Icon
	}
	return nil
}

// ------------------------------------------------------------- the archive JSON

// serveSadhanaArchive is the JSON branch of GET /api/sadhana/archive
// (archive.ts:47-96): the totals, the per-quadrant counts + names, the
// cleared task list, and the recurring completion log.
func (reg *Registry) serveSadhanaArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	orderRaw, _ := reg.store.GetSadhanaQuadrantOrder(ctx)

	// The cleared tasks (archive.ts:50), cleared_at DESC.
	rows, err := db.QueryContext(ctx,
		`SELECT `+sdTaskCols+` FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND cleared_at IS NOT NULL ORDER BY cleared_at DESC`, user)
	if err != nil {
		http.Error(w, "localapi: sadhana archive", http.StatusInternalServerError)
		return
	}
	var cleared []sdTask
	for rows.Next() {
		t, serr := scanSdTask(rows)
		if serr != nil {
			rows.Close()
			http.Error(w, "localapi: sadhana archive scan", http.StatusInternalServerError)
			return
		}
		cleared = append(cleared, t)
	}
	rows.Close()

	// The tag map (archive.ts:53) — the same subquery shape as loadAll.
	tagRows, err := db.QueryContext(ctx,
		`SELECT task_id, tag FROM sadhana_tags WHERE task_id IN (SELECT id FROM sadhana_tasks WHERE user_id = ?)`, user)
	if err != nil {
		http.Error(w, "localapi: sadhana archive tags", http.StatusInternalServerError)
		return
	}
	tags := map[string][]string{}
	for tagRows.Next() {
		var taskID, tag string
		if err := tagRows.Scan(&taskID, &tag); err != nil {
			tagRows.Close()
			http.Error(w, "localapi: sadhana archive tag scan", http.StatusInternalServerError)
			return
		}
		tags[taskID] = append(tags[taskID], tag)
	}
	tagRows.Close()

	// The recurring completion log (archive.ts:83-87) — the GROUP_CONCAT's
	// intra-group order is SQLite's visit order on both sides (same SQL, same
	// engine); the battery's fixtures carry no history rows.
	recurRows, err := db.QueryContext(ctx,
		`SELECT rh.task_id, st.title, st.emoji, COUNT(rh.id) AS cn, GROUP_CONCAT(rh.completed_on, ',') AS dates
       FROM sadhana_recur_history rh JOIN sadhana_tasks st ON st.id = rh.task_id
       WHERE st.user_id = ? GROUP BY rh.task_id ORDER BY st.title`, user)
	if err != nil {
		http.Error(w, "localapi: sadhana archive recur", http.StatusInternalServerError)
		return
	}
	type recurRow struct {
		id, title, emoji, dates string
		count                   int
	}
	var recurl []recurRow
	for recurRows.Next() {
		var rr recurRow
		var dates sql.NullString
		if err := recurRows.Scan(&rr.id, &rr.title, &rr.emoji, &rr.count, &dates); err != nil {
			recurRows.Close()
			http.Error(w, "localapi: sadhana archive recur scan", http.StatusInternalServerError)
			return
		}
		if dates.Valid {
			rr.dates = dates.String
		}
		recurl = append(recurl, rr)
	}
	recurRows.Close()

	// The quadrant names map (archive.ts:62) + the ordered set.
	names := map[int64]string{}
	nameRows, err := db.QueryContext(ctx,
		`SELECT quadrant, name FROM sadhana_quadrant_names WHERE user_id = ?`, user)
	if err == nil {
		for nameRows.Next() {
			var q int64
			var n string
			if err := nameRows.Scan(&q, &n); err == nil {
				names[q] = n
			}
		}
		nameRows.Close()
	}

	var b strings.Builder
	b.WriteString(`{"ok":true,"total":` + strconv.Itoa(len(cleared)) + `,"byQuadrant":[`)
	for i, q := range orderedQuadrants(parseQuadrantOrder(orderRaw)) {
		if i > 0 {
			b.WriteByte(',')
		}
		count := 0
		for _, t := range cleared {
			if t.Quadrant == int64(q.ID) {
				count++
			}
		}
		b.WriteString(`{"id":` + strconv.Itoa(q.ID) + `,"name":` + jsonStr(nameFor(names, q, bctx.lang)) + `,"count":` + strconv.Itoa(count) + `}`)
	}
	b.WriteString(`],"tasks":[`)
	for i, t := range cleared {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":` + jsonStr(t.ID) + `,"quadrant":` + strconv.FormatInt(t.Quadrant, 10) +
			`,"emoji":` + jsonStr(t.Emoji) + `,"title":` + jsonStr(t.Title) + `,"tags":[`)
		for j, tag := range tags[t.ID] {
			if j > 0 {
				b.WriteByte(',')
			}
			b.WriteString(jsonStr(tag))
		}
		b.WriteString(`],"recurring":` + boolJSON(t.Recurring == 1) +
			`,"note":` + jsonStr(t.Note) + `,"cleared_at":` + jsonStr(nullStr(t.ClearedAt)) + `}`)
	}
	b.WriteString(`],"recurring":[`)
	for i, rr := range recurl {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":` + jsonStr(rr.id) + `,"emoji":` + jsonStr(rr.emoji) + `,"title":` + jsonStr(rr.title) +
			`,"count":` + strconv.Itoa(rr.count) + `,"dates":[`)
		first := true
		for _, dt := range strings.Split(rr.dates, ",") {
			if dt == "" {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(jsonStr(dt))
		}
		b.WriteString(`]}`)
	}
	b.WriteString(`]}`)
	serveJSONNoETag(w, b.String())
}

// nameFor is qName over a loaded names map (the custom name or the
// built-in localized).
func nameFor(names map[int64]string, q quadrant, lang string) string {
	if n, has := names[int64(q.ID)]; has {
		return n
	}
	if lang == "fa" {
		return q.NameFa
	}
	return q.NameEn
}

// ensure the store import is used (the registry's typed field).
var _ = func() *store.Store { return nil }
