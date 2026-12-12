package localapi

// notifications_fragment.go — M14 (the Tier-3 clients round, part 3 —
// decision 133's deferred half): GET /api/notifications's htmx FRAGMENT
// arm owned at Lane B over the mirror (notifications.ts:38-222 @ the island
// pin ec1df37d). The chrome cache keeps the JSON arm (row 267 — the
// last-known list, the badge's own surface); the FRAGMENT arm — the
// notifications PAGE's own body, whose overdue-task arm reads the CLIENT
// tasks table — now renders from the mirror instead of the cached JSON
// bytes the chrome lane used to hand a fragment-shaped request (the
// degraded raw-JSON state this round closes).
//
// The five aggregate queries (notifications.ts:48-99) run verbatim over the
// mirror — the overdue-tasks arm is the M13 family's own (the tasks JOIN
// projects, both tables mirrored since rung 2); the day boundaries are the
// USER's timezone (todayIn — the me-cache's tz, the sadhanaCtx pattern).
// The route's etag() wrapper rides the fragment too: the weak validator +
// private, no-cache (lib/http.ts:98-121).
//
// THE FALL-THROUGH LAW (S24): the arm sits BEFORE the chrome lane in the
// Lookup chain — a decline (cold mirror, no me-cache) falls through to the
// chrome cache's last-known JSON, exactly the pre-M14 behavior.

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"
)

// notifItem is one derived notification (notifications.ts:24-32).
type notifItem struct {
	ID, Kind, Severity, Title, Detail, Href string
	Date                                    string // Gregorian 'YYYY-MM-DD' or ""
}

// lookupNotifFragment owns the fragment arm (GET /api/notifications with
// HX-Request): warm mirror + the me-cache (the render ctx's lang + tz).
func (reg *Registry) lookupNotifFragment(r *http.Request) (http.Handler, bool) {
	if r.URL.Path != "/api/notifications" || r.Method != http.MethodGet {
		return nil, false
	}
	if r.Header.Get("HX-Request") == "" {
		return nil, false // the JSON + counts arms stay the chrome cache's
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 cold — the chrome lane serves the last known
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false // the render needs the me cache's lang + tz
	}
	return http.HandlerFunc(reg.serveNotifFragment), true
}

// notifsRead runs the route's six queries over the mirror
// (notifications.ts:48-99) and builds the sorted list (:104-154).
func (reg *Registry) notifsRead(ctx context.Context, user string, lang, today string) []notifItem {
	db := reg.store.DB()
	weekAhead := addIsoDays(today, 7)
	monthAgo := time.Now().UTC().Add(-30 * 24 * time.Hour).Format(time.RFC3339)
	weekAgo := time.Now().UTC().Add(-7 * 24 * time.Hour).Format(time.RFC3339)
	live := `(archived_state IS NULL OR archived_state != 'offline')`
	var notifs []notifItem

	// (1) overdue CLIENT tasks (notifications.ts:50-56) — the M13 family's
	// own arm (the tasks JOIN projects, the rung-3 read).
	rows, err := db.QueryContext(ctx,
		`SELECT t.id, t.project_id, t.title, t.due_date FROM tasks t
		 JOIN projects p ON p.id = t.project_id
		 WHERE p.user_id = ? AND p.deleted_at IS NULL AND t.done = 0 AND t.due_date IS NOT NULL AND t.due_date < ?
		 ORDER BY t.due_date ASC LIMIT 20`, user, today)
	if err == nil {
		for rows.Next() {
			var id, pid, title, due string
			if rows.Scan(&id, &pid, &title, &due) == nil {
				notifs = append(notifs, notifItem{id, "overdue-task", "urgent",
					t(lang, "Task overdue", "کار گذشته"), title, "/project.html?id=" + pid, due})
			}
		}
		rows.Close()
	}

	// (2) overdue sadhana tasks (notifications.ts:58-63).
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, due_date FROM sadhana_tasks
		 WHERE user_id = ? AND deleted_at IS NULL AND done = 0 AND due_date IS NOT NULL AND due_date < ?
		 ORDER BY due_date ASC LIMIT 20`, user, today)
	if err == nil {
		for rows.Next() {
			var id, title, due string
			if rows.Scan(&id, &title, &due) == nil {
				notifs = append(notifs, notifItem{id, "overdue-sadhana", "urgent",
					t(lang, "To-do overdue", "کار لیست گذشته"), title, "/to-do-list", due})
			}
		}
		rows.Close()
	}

	// (3) overdue client projects (notifications.ts:66-73).
	// (5) upcoming deadlines in the next 7 days (notifications.ts:83-90).
	for _, arm := range []struct{ op, kind, severity, title string }{
		{"<", "overdue-project", "urgent", t(lang, "Project overdue", "پروژهٔ گذشته")},
		{">=", "upcoming-deadline", "warning", t(lang, "Deadline soon", "مهلت نزدیک")},
	} {
		rows, err = db.QueryContext(ctx,
			`SELECT id, title, due_date FROM projects
			 WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
			   AND type = 'client' AND due_date IS NOT NULL
			   AND due_date `+arm.op+` ? AND due_date <= ? AND status != 'awaiting_dev'
			 ORDER BY due_date ASC LIMIT 20`, user, today, weekAhead)
		if err == nil {
			for rows.Next() {
				var id, title, due string
				if rows.Scan(&id, &title, &due) == nil {
					notifs = append(notifs, notifItem{id, arm.kind, arm.severity,
						arm.title, title, "/project.html?id=" + id, due})
				}
			}
			rows.Close()
		}
	}

	// (4) sparks unreviewed >7 days (notifications.ts:75-81) — the href goes
	// DIRECT to the lean idea page (S192).
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, created_at FROM projects
		 WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
		   AND status = 'spark' AND created_at < ?
		 ORDER BY created_at ASC LIMIT 20`, user, weekAgo)
	if err == nil {
		for rows.Next() {
			var id, title, created string
			if rows.Scan(&id, &title, &created) == nil {
				notifs = append(notifs, notifItem{id, "unreviewed-spark", "info",
					t(lang, "Unreviewed idea", "ایدهٔ بررسی‌نشده"), title, "/spark.html?id=" + id, isoDay10(created)})
			}
		}
		rows.Close()
	}

	// (6) developing/operational untouched 30 days (notifications.ts:92-98).
	rows, err = db.QueryContext(ctx,
		`SELECT id, title, updated_at FROM projects
		 WHERE user_id = ? AND deleted_at IS NULL AND `+live+`
		   AND status IN ('developing','operational') AND updated_at < ?
		 ORDER BY updated_at ASC LIMIT 10`, user, monthAgo)
	if err == nil {
		for rows.Next() {
			var id, title, updated string
			if rows.Scan(&id, &title, &updated) == nil {
				notifs = append(notifs, notifItem{id, "stale-project", "info",
					t(lang, "Project untouched", "پروژهٔ رهاشده"), title, "/project.html?id=" + id, isoDay10(updated)})
			}
		}
		rows.Close()
	}

	// the route's sort (:152-154): severity order, then by date. The dates
	// are fixed-format 'YYYY-MM-DD' ASCII strings — localeCompare's verdict
	// is byte order there (the ICS twin's recorded equivalence class); the
	// null-date arm compares as '' (JS String(null ?? '')).
	sort.SliceStable(notifs, func(i, j int) bool {
		si, sj := notifSev(notifs[i].Severity), notifSev(notifs[j].Severity)
		if si != sj {
			return si < sj
		}
		return notifs[i].Date < notifs[j].Date
	})
	return notifs
}

func notifSev(s string) int {
	switch s {
	case "urgent":
		return 0
	case "warning":
		return 1
	}
	return 2
}

// serveNotifFragment answers the htmx arm (notifications.ts:166-168 →
// notifListHtml): the severity groups / the empty state, with the route's
// etag() wrapper (the weak validator + private, no-cache).
func (reg *Registry) serveNotifFragment(w http.ResponseWriter, r *http.Request) {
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
	notifs := reg.notifsRead(ctx, user, bctx.lang, bctx.today)
	body := notifListHTML(notifs, bctx.lang, time.Now())
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", weakETag(body))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// notifListHTML is notifListHtml (notifications.ts:175-222), byte-exact.
func notifListHTML(notifs []notifItem, lang string, now time.Time) string {
	if len(notifs) == 0 {
		return `<div class="empty-state empty">
      <span class="empty-state-icon" aria-hidden="true">` + icon("check") + `</span>
      <p class="empty-state-title">` + t(lang, "All caught up", "همه چیز مرتب است") + `</p>
      <p class="empty-state-text">` + t(lang, "No overdue tasks, no unreviewed ideas, no stale projects. You’re on top of things.", "هیچ کار گذشته، ایدهٔ بررسی‌نشده یا پروژهٔ رهاشده‌ای نیست. همه چیز تحت کنترل است.") + `</p>
    </div>`
	}
	sevIcon := map[string]string{
		"overdue-task": "alert", "overdue-sadhana": "alert", "overdue-project": "alert",
		"unreviewed-spark": "idea", "upcoming-deadline": "clock", "stale-project": "archive",
	}
	groups := []struct{ sev, label, fa string }{
		{"urgent", "Urgent", "فوری"},
		{"warning", "Soon", "به‌زودی"},
		{"info", "Heads up", "توجه"},
	}
	var sections strings.Builder
	for _, g := range groups {
		var items []notifItem
		for _, n := range notifs {
			if n.Severity == g.sev {
				items = append(items, n)
			}
		}
		if len(items) == 0 {
			continue
		}
		var groupRows strings.Builder
		for _, n := range items {
			name := sevIcon[n.Kind]
			if name == "" {
				name = "bell"
			}
			dateLabel := ""
			if n.Date != "" {
				dateLabel = ` · ` + sparkTimeAgoAt(n.Date+"T00:00:00Z", now, lang)
			}
			groupRows.WriteString(`<li class="notif-item notif-` + n.Severity + `">
        <span class="notif-icon">` + icon(name) + `</span>
        <div class="notif-body">
          <span class="notif-kind">` + n.Title + `</span>
          <a href="` + esc(n.Href) + `" class="notif-detail">` + esc(n.Detail) + `</a>
          <span class="notif-date muted small">` + dateLabel + `</span>
        </div>
      </li>`)
		}
		count := func() string {
			if lang == "fa" {
				return faDigits(itoa(len(items)))
			}
			return itoa(len(items))
		}()
		sections.WriteString(`<section class="notif-group" data-sev="` + g.sev + `">
      <h2 class="notif-group-head notif-group-head-` + g.sev + `">
        <span class="notif-group-label">` + t(lang, g.label, g.fa) + `</span>
        <span class="notif-group-count" aria-hidden="true">` + count + `</span>
      </h2>
      <ul class="notif-list">` + groupRows.String() + `</ul>
    </section>`)
	}
	return `<div class="notif-groups">` + sections.String() + `</div>`
}

// isoDay10 is the route's .slice(0, 10) over an ISO stamp (the Gregorian
// day key); a short string keeps whole (JS slice never panics).
func isoDay10(iso string) string {
	if len(iso) <= 10 {
		return iso
	}
	return iso[:10]
}

// addIsoDays is the pure date-space day add (notifications.ts:13-16 —
// Date.UTC arithmetic, no timezone drift).
func addIsoDays(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}
