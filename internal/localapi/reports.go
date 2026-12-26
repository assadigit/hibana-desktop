package localapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// meLang reads the me-cache's language preference (the clients fragment's
// own pattern: the me body's user.language_pref, defaulting to en).
func (reg *Registry) meLang(ctx context.Context) string {
	lang := "en"
	if e, ok, err := reg.store.GetChrome(ctx, "me"); err == nil && ok {
		var me mePrefs
		if jsonUnmarshal(e.Body, &me) == nil && me.User.LanguagePref == "fa" {
			lang = "fa"
		}
	}
	return lang
}

// reports.go — M16 (the reports/hurdles round, the reads half — the M14
// shape): the reports page's FIVE data arms owned at Lane B over the v10
// mirror (reports.ts + timeline.ts @ the pin 3a99f7dd), plus the flip of the
// two previously-degraded consumers the mirror unblocks (dashboard.go's
// solvedThisWeek + projects_render.go's signals/progress arms — decisions
// 134/145's recorded revisits, "the zeros then close").
//
//   - GET /api/reports/summary — the aggregate read model (reports.ts:48):
//     status/type counts + totalHurdles + the operational/awaiting recents +
//     the task-priority mix + the label distribution + the sprint velocity.
//   - GET /api/reports/activity?granularity=day|week|month|year — the
//     AP-24 calendar-part buckets (reports.ts:134): hurdles-completed +
//     projects-created per bucket (BOTH arms deliberately unfiltered by
//     deleted_at server-side — the all-history view; ported verbatim).
//   - GET /api/reports/heatmap — the 91-day four-signal grid (reports.ts:188):
//     hurdles + projects + todos (one-shot + recurring history) + notes.
//   - GET /api/timeline?limit=&cursor= — the activity feed (timeline.ts:34):
//     the JSON arm + the bundled page's htmx FRAGMENT arm (the S15 law —
//     owned because THIS round embeds reports.html, the M14 clients
//     precedent).
//   - GET /api/timeline/on-this-day — the flashback windows (timeline.ts:87).
//
// The honest degradation (the M5/M9b/M11 law): a COLD mirror declines every
// arm (G8 — first-run behavior stays the live server's own). The fragment
// arm gates on the me-cache's lang exactly like the dashboard fragment.
//
// JSON key order: the wire's own insertion order — the web's JSON.stringify
// emits object keys in literal order, so every body below is built with the
// same ordered structs/strings (the M14 clients battery's byte-exact
// discipline).

// lookupReports owns the reports page's five data arms on a warm mirror.
func (reg *Registry) lookupReports(r *http.Request, path string) (http.Handler, bool) {
	if r.Method != http.MethodGet {
		return nil, false
	}
	switch path {
	case "/api/reports/summary", "/api/reports/activity", "/api/reports/heatmap",
		"/api/timeline", "/api/timeline/on-this-day":
	default:
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 cold passthrough
	}
	switch path {
	case "/api/reports/summary":
		return http.HandlerFunc(reg.serveReportsSummary), true
	case "/api/reports/activity":
		return http.HandlerFunc(reg.serveReportsActivity), true
	case "/api/reports/heatmap":
		return http.HandlerFunc(reg.serveReportsHeatmap), true
	case "/api/timeline/on-this-day":
		return http.HandlerFunc(reg.serveOnThisDay), true
	}
	// /api/timeline — the JSON arm + the bundled page's fragment arm.
	if r.Header.Get("HX-Request") != "" {
		return http.HandlerFunc(reg.serveTimelineFragment), true
	}
	return http.HandlerFunc(reg.serveTimelineJSON), true
}

// reportBucket is reports.ts:13-42's buckets() row: the AP-24 calendar-part
// starts (never setUTCMonth rollovers), the exclusive end = the next bucket's
// start (the current bucket ends "now" + 1ms so today's events count).
type reportBucket struct {
	Key   string
	Label string
	Start time.Time
	End   time.Time
}

// reportBuckets is buckets(granularity, now) ported verbatim — the four
// granularities (30 days / 12 weeks / 12 months / 6 years), each computed
// from calendar PARTS in UTC.
func reportBuckets(gran string, now time.Time) []reportBucket {
	n := 30
	if gran == "week" {
		n = 12
	} else if gran == "month" {
		n = 12
	} else if gran == "year" {
		n = 6
	}
	y, m, d := now.UTC().Year(), int(now.UTC().Month())-1, now.UTC().Day()
	starts := make([]time.Time, 0, n)
	for i := n - 1; i >= 0; i-- {
		switch gran {
		case "day":
			starts = append(starts, time.Date(y, time.Month(m)+1, d-i, 0, 0, 0, 0, time.UTC))
		case "week":
			starts = append(starts, time.Date(y, time.Month(m)+1, d-i*7, 0, 0, 0, 0, time.UTC))
		case "month":
			starts = append(starts, time.Date(y, time.Month(m+1-i), 1, 0, 0, 0, 0, time.UTC))
		default:
			starts = append(starts, time.Date(y-i, time.January, 1, 0, 0, 0, 0, time.UTC))
		}
	}
	out := make([]reportBucket, 0, len(starts))
	for j, start := range starts {
		end := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond()+1, now.Location()).UTC()
		if j+1 < len(starts) {
			end = starts[j+1]
		}
		key := start.Format("2006-01-02")
		label := key[5:]
		if gran == "week" {
			label = key[:7] + " w" + strconv.Itoa((start.Day()+6)/7)
		} else if gran == "month" {
			label = key[:7]
		} else if gran == "year" {
			label = key[:4]
		}
		out = append(out, reportBucket{Key: key, Label: label, Start: start, End: end})
	}
	return out
}

// serveReportsSummary answers reports.ts:48-132 over the mirror.
func (reg *Registry) serveReportsSummary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	now := time.Now().UTC()
	thirtyDaysAgo := now.Add(-30 * 24 * time.Hour).Format(time.RFC3339Nano)

	var b strings.Builder

	// status + type counts (deleted projects excluded — reports.ts:59-66).
	statusCounts := map[string]int64{}
	typeCounts := map[string]int64{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT status, COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL GROUP BY status`, user)
		if err != nil {
			http.Error(w, "localapi: reports status", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var st string
			var n int64
			if err := rows.Scan(&st, &n); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports status scan", http.StatusInternalServerError)
				return
			}
			statusCounts[st] = n
		}
		rows.Close()
		rows, err = db.QueryContext(ctx,
			`SELECT type, COUNT(*) AS n FROM projects WHERE user_id = ? AND deleted_at IS NULL GROUP BY type`, user)
		if err != nil {
			http.Error(w, "localapi: reports type", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var ty string
			var n int64
			if err := rows.Scan(&ty, &n); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports type scan", http.StatusInternalServerError)
				return
			}
			typeCounts[ty] = n
		}
		rows.Close()
	}

	// totalHurdles (reports.ts:67-70) — the v10 mirror's whole point.
	var totalHurdles int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) AS n FROM hurdles WHERE project_id IN (SELECT id FROM projects WHERE user_id = ? AND deleted_at IS NULL)`,
		user).Scan(&totalHurdles); err != nil {
		http.Error(w, "localapi: reports hurdles", http.StatusInternalServerError)
		return
	}

	// recents (reports.ts:71-74): the operational/awaiting_dev boxes, up to
	// 4 per status from the 8 newest.
	type recentRow struct{ ID, Title, Status string }
	recents := []recentRow{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT id, title, status FROM projects WHERE user_id = ? AND deleted_at IS NULL AND status IN ('operational', 'awaiting_dev') ORDER BY updated_at DESC LIMIT 8`, user)
		if err != nil {
			http.Error(w, "localapi: reports recents", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var x recentRow
			if err := rows.Scan(&x.ID, &x.Title, &x.Status); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports recents scan", http.StatusInternalServerError)
				return
			}
			recents = append(recents, x)
		}
		rows.Close()
	}
	recentsByStatus := map[string][]recentRow{"operational": {}, "awaiting_dev": {}}
	for _, x := range recents {
		if list, known := recentsByStatus[x.Status]; known && len(list) < 4 {
			recentsByStatus[x.Status] = append(list, x)
		}
	}

	// taskPrio (reports.ts:75-80): the priority MIX across every live task.
	prio := map[string][2]int64{"urgent": {}, "high": {}, "medium": {}, "low": {}}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT priority, COUNT(*) AS total, SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END) AS done
         FROM dev_tasks WHERE project_id IN (SELECT id FROM projects WHERE user_id = ? AND deleted_at IS NULL)
         GROUP BY priority`, user)
		if err != nil {
			http.Error(w, "localapi: reports prio", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var p string
			var total, done int64
			if err := rows.Scan(&p, &total, &done); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports prio scan", http.StatusInternalServerError)
				return
			}
			if _, known := prio[p]; known {
				prio[p] = [2]int64{total, done}
			}
		}
		rows.Close()
	}
	var tasksTotal, tasksDone int64
	for _, v := range prio {
		tasksTotal += v[0]
		tasksDone += v[1]
	}

	// taskLabels (reports.ts:81-91): top 12 by usage with done + fresh-30d.
	type labelRow struct {
		Name         string
		Color        string
		N, Done, New int64
	}
	labels := []labelRow{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT tg.name, tg.color, COUNT(*) AS n,
           SUM(CASE WHEN t.status = 'done' THEN 1 ELSE 0 END) AS done,
           SUM(CASE WHEN t.created_at >= ? THEN 1 ELSE 0 END) AS fresh
         FROM dev_task_tags tt
         JOIN dev_tasks t ON t.id = tt.task_id
         JOIN projects p ON p.id = t.project_id AND p.user_id = ? AND p.deleted_at IS NULL
         JOIN tags tg ON tg.id = tt.tag_id
         GROUP BY tg.id ORDER BY n DESC, tg.name LIMIT 12`, thirtyDaysAgo, user)
		if err != nil {
			http.Error(w, "localapi: reports labels", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var x labelRow
			if err := rows.Scan(&x.Name, &x.Color, &x.N, &x.Done, &x.New); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports labels scan", http.StatusInternalServerError)
				return
			}
			labels = append(labels, x)
		}
		rows.Close()
	}

	// sprintVel (reports.ts:92-105): the last 10 real sprints with DONE counts
	// per priority tier.
	type sprintRow struct {
		ID, Name, ProjectID, ProjectTitle, StartedAt string
		EndedAt                                      sql.NullString
		Urgent, High, Medium, Low, DoneCount         int64
	}
	sprints := []sprintRow{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT s.id, s.name, s.project_id, p.title AS project_title, s.started_at, s.ended_at,
           SUM(CASE WHEN t.priority = 'urgent' THEN 1 ELSE 0 END) AS urgent,
           SUM(CASE WHEN t.priority = 'high' THEN 1 ELSE 0 END) AS high,
           SUM(CASE WHEN t.priority = 'medium' THEN 1 ELSE 0 END) AS medium,
           SUM(CASE WHEN t.priority = 'low' THEN 1 ELSE 0 END) AS low,
           COUNT(t.id) AS done
         FROM sprints s
         JOIN projects p ON p.id = s.project_id AND p.user_id = ? AND p.deleted_at IS NULL
         LEFT JOIN dev_tasks t ON t.sprint_id = s.id AND t.status = 'done'
         WHERE s.is_draft = 0
         GROUP BY s.id ORDER BY s.started_at DESC LIMIT 10`, user)
		if err != nil {
			http.Error(w, "localapi: reports sprints", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var x sprintRow
			if err := rows.Scan(&x.ID, &x.Name, &x.ProjectID, &x.ProjectTitle, &x.StartedAt, &x.EndedAt,
				&x.Urgent, &x.High, &x.Medium, &x.Low, &x.DoneCount); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports sprints scan", http.StatusInternalServerError)
				return
			}
			sprints = append(sprints, x)
		}
		rows.Close()
	}

	// ---- the body, in the wire's own key order (reports.ts:124-130) ----
	b.WriteString(`{"status":{`)
	first := true
	// S08/F4: the summary counts gain the archived stage (reports.ts's own
	// status map — the page's status loop renders it last).
	for _, k := range []string{"spark", "planning", "queued", "developing", "awaiting_dev", "operational", "archived"} {
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`"` + k + `":`)
		b.WriteString(strconv.FormatInt(statusCounts[k], 10))
	}
	b.WriteString(`},"type":{"personal":`)
	b.WriteString(strconv.FormatInt(typeCounts["personal"], 10))
	b.WriteString(`,"client":`)
	b.WriteString(strconv.FormatInt(typeCounts["client"], 10))
	b.WriteString(`},"recents":{"operational":[`)
	for i, x := range recentsByStatus["operational"] {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":` + jsonString(x.ID) + `,"title":` + jsonString(x.Title) + `}`)
	}
	b.WriteString(`],"awaiting_dev":[`)
	for i, x := range recentsByStatus["awaiting_dev"] {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":` + jsonString(x.ID) + `,"title":` + jsonString(x.Title) + `}`)
	}
	b.WriteString(`]},"totalProjects":`)
	var totalProjects int64
	for _, n := range statusCounts {
		totalProjects += n
	}
	b.WriteString(strconv.FormatInt(totalProjects, 10))
	b.WriteString(`,"totalHurdles":`)
	b.WriteString(strconv.FormatInt(totalHurdles, 10))
	b.WriteString(`,"tasks":{"priority":{"urgent":{"total":`)
	b.WriteString(strconv.FormatInt(prio["urgent"][0], 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(prio["urgent"][1], 10))
	b.WriteString(`},"high":{"total":`)
	b.WriteString(strconv.FormatInt(prio["high"][0], 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(prio["high"][1], 10))
	b.WriteString(`},"medium":{"total":`)
	b.WriteString(strconv.FormatInt(prio["medium"][0], 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(prio["medium"][1], 10))
	b.WriteString(`},"low":{"total":`)
	b.WriteString(strconv.FormatInt(prio["low"][0], 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(prio["low"][1], 10))
	b.WriteString(`}},"total":`)
	b.WriteString(strconv.FormatInt(tasksTotal, 10))
	b.WriteString(`,"done":`)
	b.WriteString(strconv.FormatInt(tasksDone, 10))
	b.WriteString(`},"labels":[`)
	for i, x := range labels {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"name":` + jsonString(x.Name) + `,"color":` + jsonString(x.Color) +
			`,"n":` + strconv.FormatInt(x.N, 10) + `,"done":` + strconv.FormatInt(x.Done, 10) +
			`,"fresh":` + strconv.FormatInt(x.New, 10) + `}`)
	}
	b.WriteString(`],"sprints":[`)
	for i, x := range sprints {
		if i > 0 {
			b.WriteString(",")
		}
		ended := "null"
		if x.EndedAt.Valid {
			ended = jsonString(x.EndedAt.String)
		}
		b.WriteString(`{"id":` + jsonString(x.ID) + `,"name":` + jsonString(x.Name) +
			`,"project_id":` + jsonString(x.ProjectID) + `,"project_title":` + jsonString(x.ProjectTitle) +
			`,"started_at":` + jsonString(x.StartedAt) + `,"ended_at":` + ended +
			`,"done":` + strconv.FormatInt(x.DoneCount, 10) +
			`,"by":{"urgent":` + strconv.FormatInt(x.Urgent, 10) +
			`,"high":` + strconv.FormatInt(x.High, 10) +
			`,"medium":` + strconv.FormatInt(x.Medium, 10) +
			`,"low":` + strconv.FormatInt(x.Low, 10) + `}}`)
	}
	b.WriteString(`]}`)
	serveJSON(w, b.String())
}

// serveReportsActivity answers reports.ts:134-173 over the mirror.
func (reg *Registry) serveReportsActivity(w http.ResponseWriter, r *http.Request) {
	gran := r.URL.Query().Get("granularity")
	if gran == "" {
		gran = "day"
	}
	if gran != "day" && gran != "week" && gran != "month" && gran != "year" {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()

	byHurdle := map[string]int64{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT substr(solved_at, 1, 10) AS bucket, COUNT(*) AS n FROM hurdles
         WHERE solved_at IS NOT NULL AND project_id IN (SELECT id FROM projects WHERE user_id = ?)
         GROUP BY bucket`, user)
		if err != nil {
			http.Error(w, "localapi: reports activity hurdles", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var bucket string
			var n int64
			if err := rows.Scan(&bucket, &n); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports activity scan", http.StatusInternalServerError)
				return
			}
			byHurdle[bucket] = n
		}
		rows.Close()
	}
	byCreated := map[string]int64{}
	{
		rows, err := db.QueryContext(ctx,
			`SELECT substr(created_at, 1, 10) AS bucket, COUNT(*) AS n FROM projects WHERE user_id = ?
         GROUP BY bucket`, user)
		if err != nil {
			http.Error(w, "localapi: reports activity created", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var bucket string
			var n int64
			if err := rows.Scan(&bucket, &n); err != nil {
				rows.Close()
				http.Error(w, "localapi: reports activity created scan", http.StatusInternalServerError)
				return
			}
			byCreated[bucket] = n
		}
		rows.Close()
	}

	// AP-24: a bucket counts every event-day inside its [start, end) range.
	sumInRange := func(m map[string]int64, start, end time.Time) int64 {
		var sum int64
		for k, n := range m {
			t, err := time.Parse("2006-01-02T15:04:05Z", k+"T00:00:00Z")
			if err == nil && !t.Before(start) && t.Before(end) {
				sum += n
			}
		}
		return sum
	}

	now := time.Now()
	buckets := reportBuckets(gran, now)
	var b strings.Builder
	b.WriteString(`{"granularity":"` + gran + `","rows":[`)
	for i, bk := range buckets {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"key":` + jsonString(bk.Key) + `,"label":` + jsonString(bk.Label) +
			`,"hurdlesCompleted":` + strconv.FormatInt(sumInRange(byHurdle, bk.Start, bk.End), 10) +
			`,"projectsCreated":` + strconv.FormatInt(sumInRange(byCreated, bk.Start, bk.End), 10) + `}`)
	}
	b.WriteString(`]}`)
	serveJSON(w, b.String())
}

// serveReportsHeatmap answers reports.ts:188-243 over the mirror: the last
// 91 days of the four real daily-work signals.
func (reg *Registry) serveReportsHeatmap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	days := 91
	since := time.Now().UTC().AddDate(0, 0, -(days - 1))
	sinceStr := since.Format("2006-01-02")

	countByDay := func(query string, args ...any) (map[string]int64, bool) {
		out := map[string]int64{}
		rows, err := db.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, false
		}
		for rows.Next() {
			var bucket string
			var n int64
			if err := rows.Scan(&bucket, &n); err != nil {
				rows.Close()
				return nil, false
			}
			out[bucket] = n
		}
		rows.Close()
		return out, true
	}
	byHurdle, ok1 := countByDay(
		`SELECT substr(solved_at, 1, 10) AS bucket, COUNT(*) AS n FROM hurdles
         WHERE solved_at IS NOT NULL AND solved_at >= ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)
         GROUP BY bucket`, sinceStr, user)
	byCreated, ok2 := countByDay(
		`SELECT substr(created_at, 1, 10) AS bucket, COUNT(*) AS n FROM projects
         WHERE user_id = ? AND created_at >= ? AND deleted_at IS NULL
         GROUP BY bucket`, user, sinceStr)
	todosOne, ok3 := countByDay(
		`SELECT cleared_at AS bucket, COUNT(*) AS n FROM sadhana_tasks
         WHERE user_id = ? AND done = 1 AND cleared_at IS NOT NULL AND deleted_at IS NULL AND cleared_at >= ?
         GROUP BY cleared_at`, user, sinceStr)
	todosRec, ok4 := countByDay(
		`SELECT rh.completed_on AS bucket, COUNT(*) AS n FROM sadhana_recur_history rh
         JOIN sadhana_tasks st ON st.id = rh.task_id
         WHERE st.user_id = ? AND rh.completed_on >= ?
         GROUP BY rh.completed_on`, user, sinceStr)
	byNote, ok5 := countByDay(
		`SELECT substr(created_at, 1, 10) AS bucket, COUNT(*) AS n FROM quick_notes
         WHERE user_id = ? AND created_at >= ? AND deleted_at IS NULL
         GROUP BY bucket`, user, sinceStr)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		http.Error(w, "localapi: reports heatmap", http.StatusInternalServerError)
		return
	}
	byTodo := map[string]int64{}
	for k, v := range todosOne {
		byTodo[k] += v
	}
	for k, v := range todosRec {
		byTodo[k] += v
	}

	var b strings.Builder
	b.WriteString(`{"days":91,"rows":[`)
	for i := 0; i < days; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		date := since.AddDate(0, 0, i).Format("2006-01-02")
		h := byHurdle[date]
		p := byCreated[date]
		td := byTodo[date]
		nt := byNote[date]
		b.WriteString(`{"date":"` + date + `","hurdles":` + strconv.FormatInt(h, 10) +
			`,"projects":` + strconv.FormatInt(p, 10) +
			`,"todos":` + strconv.FormatInt(td, 10) +
			`,"notes":` + strconv.FormatInt(nt, 10) +
			`,"total":` + strconv.FormatInt(h+p+td+nt, 10) + `}`)
	}
	b.WriteString(`]}`)
	serveJSON(w, b.String())
}

// feedItem is timeline.ts's FeedItem — one merged activity row. The three
// kinds carry DIFFERENT key sets (project: status; sadhana: done; note:
// neither) exactly as the wire emits them.
type feedItem struct {
	TS     string
	Kind   string
	ID     string
	Title  string
	Status string // project only
	Done   bool   // sadhana only
	Href   string
}

// feedItemJSON emits one item in the wire's own key order.
func feedItemJSON(it feedItem) string {
	switch it.Kind {
	case "project":
		return `{"ts":` + jsonString(it.TS) + `,"kind":"project","id":` + jsonString(it.ID) +
			`,"title":` + jsonString(it.Title) + `,"status":` + jsonString(it.Status) +
			`,"href":"` + it.Href + `"}`
	case "sadhana":
		return `{"ts":` + jsonString(it.TS) + `,"kind":"sadhana","id":` + jsonString(it.ID) +
			`,"title":` + jsonString(it.Title) + `,"done":` + strconv.FormatBool(it.Done) +
			`,"href":"` + it.Href + `"}`
	default:
		return `{"ts":` + jsonString(it.TS) + `,"kind":"note","id":` + jsonString(it.ID) +
			`,"title":` + jsonString(it.Title) + `,"href":"` + it.Href + `"}`
	}
}

// noteTitle is the wire's note-title normalization (timeline.ts:62-64):
// whitespace-flattened, first 80 chars, the kind's fallback word.
func noteTitle(content, kind string) string {
	flat := strings.Join(strings.Fields(content), " ")
	if len(flat) > 80 {
		flat = flat[:80]
	}
	if flat != "" {
		return flat
	}
	if kind == "list" {
		return "List"
	}
	return "Note"
}

// timelineFeedItems runs the three parallel queries + the merge-sort
// (timeline.ts:41-77). limit defaults to 20 (listSchema); the cursor is the
// exclusive updated_at key.
func (reg *Registry) timelineFeedItems(ctx context.Context, user string, limit int, cursor string) []feedItem {
	db := reg.store.DB()
	fetch := limit * 2
	argsP := []any{user}
	cursorP := ""
	if cursor != "" {
		argsP = append(argsP, cursor, fetch)
		cursorP = " AND updated_at < ?"
	} else {
		argsP = append(argsP, fetch)
	}
	items := []feedItem{}
	rows, err := db.QueryContext(ctx,
		`SELECT id, title, status, updated_at FROM projects
         WHERE user_id = ? AND deleted_at IS NULL`+cursorP+` ORDER BY updated_at DESC LIMIT ?`, argsP...)
	if err == nil {
		for rows.Next() {
			var id, title, status, ts string
			if err := rows.Scan(&id, &title, &status, &ts); err == nil {
				items = append(items, feedItem{TS: ts, Kind: "project", ID: id, Title: title, Status: status, Href: "/project.html?id=" + id})
			}
		}
		rows.Close()
	}
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, done, updated_at FROM sadhana_tasks
         WHERE user_id = ? AND deleted_at IS NULL`+cursorP+` ORDER BY updated_at DESC LIMIT ?`, argsP...)
	if err == nil {
		for rows.Next() {
			var id, title, ts string
			var done int
			if err := rows.Scan(&id, &title, &done, &ts); err == nil {
				items = append(items, feedItem{TS: ts, Kind: "sadhana", ID: id, Title: title, Done: done == 1, Href: "/to-do-list"})
			}
		}
		rows.Close()
	}
	rows, err = db.QueryContext(ctx,
		`SELECT id, content, kind, updated_at FROM quick_notes
         WHERE user_id = ? AND deleted_at IS NULL`+cursorP+` ORDER BY updated_at DESC LIMIT ?`, argsP...)
	if err == nil {
		for rows.Next() {
			var id, content, kind, ts string
			if err := rows.Scan(&id, &content, &kind, &ts); err == nil {
				items = append(items, feedItem{TS: ts, Kind: "note", ID: id, Title: noteTitle(content, kind), Href: "/dashboard.html"})
			}
		}
		rows.Close()
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].TS > items[j].TS })
	if len(items) > limit {
		items = items[:limit]
	}
	return items
}

// serveTimelineJSON answers GET /api/timeline's JSON arm (timeline.ts:34).
func (reg *Registry) serveTimelineJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	q := r.URL.Query()
	limit := 20
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		limit = n
	}
	cursor := q.Get("cursor")
	if len(cursor) > 64 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	items := reg.timelineFeedItems(ctx, user, limit, cursor)
	var nextCursor *string
	if len(items) == limit {
		c := items[len(items)-1].TS
		nextCursor = &c
	}
	var b strings.Builder
	b.WriteString(`{"items":[`)
	for i, it := range items {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(feedItemJSON(it))
	}
	b.WriteString(`],"nextCursor":`)
	if nextCursor != nil {
		b.WriteString(jsonString(*nextCursor))
	} else {
		b.WriteString(`null`)
	}
	b.WriteString(`}`)
	serveJSON(w, b.String())
}

// serveTimelineFragment answers the bundled page's htmx arm (timeline.ts's
// isHtmx branch — feedItemHtml per item, the M14 clients fragment law).
func (reg *Registry) serveTimelineFragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	lang := reg.meLang(ctx)
	q := r.URL.Query()
	limit := 20
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 100 {
			limit = n
		}
	}
	cursor := q.Get("cursor")
	items := reg.timelineFeedItems(ctx, user, limit, cursor)
	var b strings.Builder
	for _, it := range items {
		b.WriteString(feedItemHTML(it, lang))
	}
	w.Header().Set("Content-Type", "text/html;charset=UTF-8")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// feedItemHTML is timeline.ts's feedItemHtml — the icons, the kind labels,
// timeAgo + STATUS_BADGE (the ported primitives).
func feedItemHTML(it feedItem, lang string) string {
	kindIcon := icon("pencil")
	kindLabel := t(lang, "Note", "یادداشت")
	switch it.Kind {
	case "project":
		kindIcon = icon("folder-plus")
		kindLabel = t(lang, "Project", "پروژه")
	case "sadhana":
		kindIcon = icon("target")
		kindLabel = t(lang, "To-do", "کار")
	}
	badge := ""
	if it.Kind == "project" && it.Status != "" {
		badge = statusBadge(it.Status, lang)
	}
	doneMark := ""
	if it.Kind == "sadhana" && it.Done {
		doneMark = "✓ "
	}
	// The wire: `${timeAgo(...)}${statusBadge ? ' ' + statusBadge : ''}` — the
	// badge's LEADING SPACE only rides when the badge itself does.
	meta := sparkTimeAgoAt(it.TS, time.Now(), lang)
	if badge != "" {
		meta += " " + badge
	}
	return `<li class="feed-item feed-` + it.Kind + `">
    <span class="feed-icon">` + kindIcon + `</span>
    <div class="feed-body">
      <a href="` + it.Href + `" class="feed-title">` + doneMark + esc(it.Title) + `</a>
      <span class="feed-meta muted small">` + kindLabel + " · " + meta + `</span>
    </div>
  </li>`
}

// serveOnThisDay answers GET /api/timeline/on-this-day (timeline.ts:87): the
// four flashback windows, each items-touched-on-that-day.
func (reg *Registry) serveOnThisDay(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()
	lang := reg.meLang(ctx)
	windows := []struct {
		Label string
		Days  int
	}{
		{t(lang, "1 week ago", "یک هفته پیش"), 7},
		{t(lang, "1 month ago", "یک ماه پیش"), 30},
		{t(lang, "3 months ago", "سه ماه پیش"), 90},
		{t(lang, "1 year ago", "یک سال پیش"), 365},
	}
	now := time.Now()
	var b strings.Builder
	b.WriteString(`{"windows":[`)
	wrote := 0
	for _, w := range windows {
		targetStr := now.Add(-time.Duration(w.Days) * 24 * time.Hour).Format("2006-01-02")
		items := []feedItem{}
		rows, err := db.QueryContext(ctx,
			`SELECT id, title, status, updated_at FROM projects WHERE user_id = ? AND deleted_at IS NULL AND substr(updated_at,1,10) = ? LIMIT 5`, user, targetStr)
		if err == nil {
			for rows.Next() {
				var id, title, status, ts string
				if err := rows.Scan(&id, &title, &status, &ts); err == nil {
					items = append(items, feedItem{TS: ts, Kind: "project", ID: id, Title: title, Status: status, Href: "/project.html?id=" + id})
				}
			}
			rows.Close()
		}
		rows, err = db.QueryContext(ctx,
			`SELECT id, title, done, updated_at FROM sadhana_tasks WHERE user_id = ? AND deleted_at IS NULL AND substr(updated_at,1,10) = ? LIMIT 5`, user, targetStr)
		if err == nil {
			for rows.Next() {
				var id, title, ts string
				var done int
				if err := rows.Scan(&id, &title, &done, &ts); err == nil {
					items = append(items, feedItem{TS: ts, Kind: "sadhana", ID: id, Title: title, Done: done == 1, Href: "/to-do-list"})
				}
			}
			rows.Close()
		}
		rows, err = db.QueryContext(ctx,
			`SELECT id, content, kind, updated_at FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL AND substr(updated_at,1,10) = ? LIMIT 5`, user, targetStr)
		if err == nil {
			for rows.Next() {
				var id, content, kind, ts string
				if err := rows.Scan(&id, &content, &kind, &ts); err == nil {
					flat := strings.Join(strings.Fields(content), " ")
					if len(flat) > 80 {
						flat = flat[:80]
					}
					if flat == "" {
						flat = "Note"
					}
					items = append(items, feedItem{TS: ts, Kind: "note", ID: id, Title: flat, Href: "/dashboard.html"})
				}
			}
			rows.Close()
		}
		if len(items) == 0 {
			continue
		}
		if wrote > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"label":` + jsonString(w.Label) + `,"items":[`)
		for i, it := range items {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(feedItemJSON(it))
		}
		b.WriteString(`]}`)
		wrote++
	}
	b.WriteString(`]}`)
	serveJSON(w, b.String())
}

// jsonString quotes one JSON string value (the wire's own escaping class —
// Go's encoding/json string quoting is the JSON.stringify subset the wire's
// bodies use).
func jsonString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

// solvedHurdlesThisWeek is the flipped dashboard arm (dashboard.ts:85-88):
// hurdles solved in the last 7 days — computable since the v10 mirror (the
// M16 flip of RECON §38.1's one degraded field).
func (reg *Registry) solvedHurdlesThisWeek(ctx context.Context, user string) (int64, error) {
	var n int64
	since := time.Now().UTC().Add(-7 * 24 * time.Hour).Format(time.RFC3339Nano)
	err := reg.store.DB().QueryRowContext(ctx,
		`SELECT COUNT(*) AS n FROM hurdles WHERE solved_at IS NOT NULL AND solved_at >= ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`,
		since, user).Scan(&n)
	return n, err
}
