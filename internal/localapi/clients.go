package localapi

// clients.go — M14 (the Tier-3 clients round, part 3 — decision 138's ladder
// rung 3, the M6/M7 shape): GET /api/clients's TWO ARMS owned at Lane B over
// the M13 mirror v9 (module.ts:27-107 @ the island pin ec1df37d):
//
//   - the JSON arm — {rows:[{project,tasks,payments,progress,elapsed}]}: the
//     S200 grouped fetch (ONE projects read + ONE tasks read + ONE payments
//     read — never per-project fan-out) with queryIn's 100-id chunking kept
//     verbatim (AP-20: a client roster can exceed the D1 param cap; the
//     mirror has no cap but the local arm runs the server's own algorithm,
//     never a looser re-invention);
//   - the htmx FRAGMENT arm — the 3.8KB body module.ts:64-105 renders (the
//     project cards + the composer forms + the empty state), owned because
//     THIS round embeds clients.html as an island document (the S15 law's
//     bundled-page condition; the M9b dashboard_fragment precedent).
//
// THE HONEST DEGRADED ARMS (the M5/M9b precedent): a COLD mirror declines
// both arms (G8 — first-run behavior stays the live server's own); the
// fragment render additionally gates on the me-cache (localeOf's lang —
// the render ctx, the dashboard_fragment pattern).
//
// The progress math is src/services/progress.ts ported exactly
// (clientProgress + elapsedFraction — the 3-week working window); the numbers
// render through jsNumber (the ECMAScript Number::toString shape — the wire
// bytes the live server's JSON.stringify emits for amount + elapsed).

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// lookupClients owns GET /api/clients on a warm mirror — both arms (the
// route has no query grammar beyond the HX-Request header module.ts:64
// switches on).
func (reg *Registry) lookupClients(r *http.Request, path string) (http.Handler, bool) {
	if path != "/api/clients" || r.Method != http.MethodGet {
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // G8 cold passthrough
	}
	if r.Header.Get("HX-Request") != "" {
		// the fragment renders with the me-cache's lang (localeOf)
		if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
			return nil, false
		}
		return http.HandlerFunc(reg.serveClientsFragment), true
	}
	return http.HandlerFunc(reg.serveClientsJSON), true
}

// clientProjectRow is one client-work project: the mirror's 20 projects
// columns (the row the server's SELECT * serves — the delta allow-list is
// the full set for projects).
type clientProjectRow struct {
	ID, UserID, Title, Description, Type, Status string
	SortOrder                                    int64
	LatestNote                                   string
	ProgressPercent                              sql.NullInt64
	ArchivedState, ClientName, DueDate           sql.NullString
	CreatedAt, UpdatedAt                         string
	DeletedAt                                    sql.NullString
	RemindersEnabled                             int64
	FolderID, LogoPath, PinnedAt, CoverShotID    sql.NullString
	// P&T D1: the 0079 column (the additive JSON key the server's SELECT *
	// serves since schema 79).
	LastCheckedAt sql.NullString
}

// clientTaskRow is one tasks row (the mirror v9's 8 columns — 0006 + 0007
// appended last, exactly the physical order the server's SELECT * serves).
type clientTaskRow struct {
	ID, ProjectID, Title string
	Done                 int64
	DueDate              sql.NullString
	CreatedAt            string
	CompletedAt          sql.NullString
	UpdatedAt            sql.NullString
}

// clientPaymentRow is one payments row (the mirror v9's 9 columns — the
// 0006 order + 0007's updated_at appended last).
type clientPaymentRow struct {
	ID, ProjectID, Label string
	Amount               float64
	Currency             string
	Status               string
	PaidAt               sql.NullString
	CreatedAt            string
	UpdatedAt            sql.NullString
}

// clientRow is the JSON arm's grouped row (module.ts:58-62).
type clientRow struct {
	project  clientProjectRow
	tasks    []clientTaskRow
	payments []clientPaymentRow
}

// clientsRead runs the route's whole read set (module.ts:30-57): the client
// projects (the route's own ORDER BY — NULL due_dates first in ASC, the
// SQLite semantics both sides share), then the S200 grouped fetch over the
// mirror's tasks + payments (queryIn's 100-id chunks, ORDER BY project_id,
// created_at per chunk — the per-project lists are order-identical either
// way; the chunking is kept verbatim, AP-20's own law).
func (reg *Registry) clientsRead(ctx context.Context, user string) ([]clientRow, bool) {
	db := reg.store.DB()
	rows, err := db.QueryContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
                        progress_percent, archived_state, client_name, due_date,
                        created_at, updated_at, deleted_at, reminders_enabled,
                        folder_id, logo_path, pinned_at, cover_shot_id, last_checked_at
                 FROM projects
                 WHERE user_id = ? AND deleted_at IS NULL AND type = 'client'
                 ORDER BY due_date, updated_at DESC`, user)
	if err != nil {
		return nil, false
	}
	var out []clientRow
	for rows.Next() {
		var p clientProjectRow
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &p.Status, &p.SortOrder, &p.LatestNote,
			&p.ProgressPercent, &p.ArchivedState, &p.ClientName, &p.DueDate,
			&p.CreatedAt, &p.UpdatedAt, &p.DeletedAt, &p.RemindersEnabled,
			&p.FolderID, &p.LogoPath, &p.PinnedAt, &p.CoverShotID, &p.LastCheckedAt); err != nil {
			rows.Close()
			return nil, false
		}
		out = append(out, clientRow{project: p})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, false
	}
	rows.Close()
	if len(out) == 0 {
		return out, true
	}

	ids := make([]any, 0, len(out))
	for i := range out {
		ids = append(ids, out[i].project.ID)
	}
	// queryIn (src/lib/inchunk.ts): chunks of D1_PARAM_CAP−0−0 = 100 ids, the
	// per-chunk ORDER BY project_id, created_at, rows merged in chunk order.
	const perChunk = 100
	scanTasks := func(lo, hi int) []clientTaskRow {
		ph := placeholders(hi - lo)
		trows, terr := db.QueryContext(ctx,
			`SELECT id, project_id, title, done, due_date, created_at, completed_at, updated_at
                         FROM tasks WHERE project_id IN (`+ph+`) ORDER BY project_id, created_at`, toAny(ids[lo:hi])...)
		if terr != nil {
			return nil
		}
		var list []clientTaskRow
		for trows.Next() {
			var t clientTaskRow
			if err := trows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Done, &t.DueDate, &t.CreatedAt, &t.CompletedAt, &t.UpdatedAt); err != nil {
				trows.Close()
				return nil
			}
			list = append(list, t)
		}
		trows.Close()
		return list
	}
	scanPayments := func(lo, hi int) []clientPaymentRow {
		ph := placeholders(hi - lo)
		prows, perr := db.QueryContext(ctx,
			`SELECT id, project_id, label, amount, currency, status, paid_at, created_at, updated_at
                         FROM payments WHERE project_id IN (`+ph+`) ORDER BY project_id, created_at`, toAny(ids[lo:hi])...)
		if perr != nil {
			return nil
		}
		var list []clientPaymentRow
		for prows.Next() {
			var p clientPaymentRow
			if err := prows.Scan(&p.ID, &p.ProjectID, &p.Label, &p.Amount, &p.Currency, &p.Status, &p.PaidAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
				prows.Close()
				return nil
			}
			list = append(list, p)
		}
		prows.Close()
		return list
	}
	for lo := 0; lo < len(ids); lo += perChunk {
		hi := lo + perChunk
		if hi > len(ids) {
			hi = len(ids)
		}
		for _, t := range scanTasks(lo, hi) {
			for i := range out {
				if out[i].project.ID == t.ProjectID {
					out[i].tasks = append(out[i].tasks, t)
				}
			}
		}
		for _, p := range scanPayments(lo, hi) {
			for i := range out {
				if out[i].project.ID == p.ProjectID {
					out[i].payments = append(out[i].payments, p)
				}
			}
		}
	}
	return out, true
}

// toAny widens a []any slice view (the chunk's bind args).
func toAny(ids []any) []any { return ids }

// clientProgressOf is progress.ts's clientProgress behind the route's
// progress_percent override (module.ts:61): the manual override wins when
// set; null = Math.round(done/total*100), 0 when total <= 0.
func clientProgressOf(pp sql.NullInt64, total, done int) int {
	if pp.Valid {
		return int(pp.Int64)
	}
	if total <= 0 {
		return 0
	}
	return int(math.Round(float64(done) / float64(total) * 100))
}

// elapsedFractionOf is progress.ts's elapsedFraction: a 3-week working
// window before the due date (UTC midnight — JS new Date('YYYY-MM-DD')),
// the elapsed fraction clamped to [0,1]. now rides in UTC milliseconds the
// way JS getTime() does, so the IEEE-754 division is bit-identical.
func elapsedFractionOf(dueDateIso string, nowMs int64) float64 {
	due, err := time.Parse("2006-01-02", dueDateIso)
	if err != nil {
		return math.NaN() // JS's NaN path — JSON.stringify renders it null
	}
	const totalMs = 21 * 24 * 3600 * 1000 // start = due − 21 days, the constant window
	start := due.UnixMilli() - totalMs
	elapsed := nowMs - start
	e := float64(elapsed) / float64(totalMs)
	if e < 0 {
		e = 0
	}
	if e > 1 {
		e = 1
	}
	return e
}

// serveClientsJSON answers the bare GET (module.ts:106): {rows:[…]} as a
// bare c.json — application/json + private, no-cache, NO validator (the
// samples' pinned header set; serveJSONNoETag is exactly this shape).
func (reg *Registry) serveClientsJSON(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	rows, ok := reg.clientsRead(ctx, user)
	if !ok {
		http.Error(w, "localapi: clients read", http.StatusInternalServerError)
		return
	}
	nowMs := time.Now().UnixMilli()
	var b strings.Builder
	b.WriteString(`{"rows":[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		p := rows[i].project
		// the project row — the server's SELECT * key order (0002's base +
		// the ALTER-appended columns in migration order).
		b.WriteString(`{"project":{"id":`)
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
		b.WriteString(`,"created_at":`)
		b.WriteString(jsonStr(p.CreatedAt))
		b.WriteString(`,"updated_at":`)
		b.WriteString(jsonStr(p.UpdatedAt))
		b.WriteString(`,"deleted_at":`)
		b.WriteString(nullStrJSON(p.DeletedAt))
		b.WriteString(`,"reminders_enabled":`)
		b.WriteString(strconv.FormatInt(p.RemindersEnabled, 10))
		b.WriteString(`,"folder_id":`)
		b.WriteString(nullStrJSON(p.FolderID))
		b.WriteString(`,"logo_path":`)
		b.WriteString(nullStrJSON(p.LogoPath))
		b.WriteString(`,"pinned_at":`)
		b.WriteString(nullStrJSON(p.PinnedAt))
		b.WriteString(`,"cover_shot_id":`)
		b.WriteString(nullStrJSON(p.CoverShotID))
		b.WriteString(`,"last_checked_at":`)
		b.WriteString(nullStrJSON(p.LastCheckedAt))
		b.WriteString(`},"tasks":`)
		if len(rows[i].tasks) == 0 {
			b.WriteString(`[]`)
		} else {
			b.WriteString(`[`)
			for j, t := range rows[i].tasks {
				if j > 0 {
					b.WriteString(",")
				}
				b.WriteString(`{"id":`)
				b.WriteString(jsonStr(t.ID))
				b.WriteString(`,"project_id":`)
				b.WriteString(jsonStr(t.ProjectID))
				b.WriteString(`,"title":`)
				b.WriteString(jsonStr(t.Title))
				b.WriteString(`,"done":`)
				b.WriteString(strconv.FormatInt(t.Done, 10))
				b.WriteString(`,"due_date":`)
				b.WriteString(nullStrJSON(t.DueDate))
				b.WriteString(`,"created_at":`)
				b.WriteString(jsonStr(t.CreatedAt))
				b.WriteString(`,"completed_at":`)
				b.WriteString(nullStrJSON(t.CompletedAt))
				b.WriteString(`,"updated_at":`)
				b.WriteString(nullStrJSON(t.UpdatedAt))
				b.WriteString(`}`)
			}
			b.WriteString(`]`)
		}
		b.WriteString(`,"payments":`)
		if len(rows[i].payments) == 0 {
			b.WriteString(`[]`)
		} else {
			b.WriteString(`[`)
			for j, p := range rows[i].payments {
				if j > 0 {
					b.WriteString(",")
				}
				b.WriteString(`{"id":`)
				b.WriteString(jsonStr(p.ID))
				b.WriteString(`,"project_id":`)
				b.WriteString(jsonStr(p.ProjectID))
				b.WriteString(`,"label":`)
				b.WriteString(jsonStr(p.Label))
				b.WriteString(`,"amount":`)
				b.WriteString(jsNumber(p.Amount))
				b.WriteString(`,"currency":`)
				b.WriteString(jsonStr(p.Currency))
				b.WriteString(`,"status":`)
				b.WriteString(jsonStr(p.Status))
				b.WriteString(`,"paid_at":`)
				b.WriteString(nullStrJSON(p.PaidAt))
				b.WriteString(`,"created_at":`)
				b.WriteString(jsonStr(p.CreatedAt))
				b.WriteString(`,"updated_at":`)
				b.WriteString(nullStrJSON(p.UpdatedAt))
				b.WriteString(`}`)
			}
			b.WriteString(`]`)
		}
		done := 0
		for _, t := range rows[i].tasks {
			if t.Done == 1 {
				done++
			}
		}
		b.WriteString(`,"progress":`)
		b.WriteString(strconv.Itoa(clientProgressOf(p.ProgressPercent, len(rows[i].tasks), done)))
		b.WriteString(`,"elapsed":`)
		if p.DueDate.Valid {
			e := elapsedFractionOf(p.DueDate.String, nowMs)
			if math.IsNaN(e) {
				b.WriteString(`null`) // JS JSON.stringify(NaN) — the invalid-date path
			} else {
				b.WriteString(jsNumber(e))
			}
		} else {
			b.WriteString(`null`)
		}
		b.WriteString(`}`)
	}
	b.WriteString(`]}`)
	serveJSONNoETag(w, b.String())
}

// serveClientsFragment answers the htmx arm (module.ts:64-105): the client
// cards / the empty state, wrapped in the page's own #client-body shell.
func (reg *Registry) serveClientsFragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	lang := "en"
	if e, ok2, err2 := reg.store.GetChrome(ctx, "me"); err2 == nil && ok2 {
		var me mePrefs
		if jsonUnmarshal(e.Body, &me) == nil && me.User.LanguagePref == "fa" {
			lang = "fa"
		}
	}
	rows, ok := reg.clientsRead(ctx, user)
	if !ok {
		http.Error(w, "localapi: clients read", http.StatusInternalServerError)
		return
	}
	nowMs := time.Now().UnixMilli()
	var b strings.Builder
	for i := range rows {
		b.WriteString(clientCardHTML(&rows[i], lang, nowMs))
	}
	body := b.String()
	if body == "" {
		body = `<div class="empty-state empty">
        <span class="empty-state-icon" aria-hidden="true">` + icon("clipboard") + `</span>
        <p class="empty-state-title">` + t(lang, "No client projects yet", "هنوز پروژهٔ مشتری‌ای نیست") + `</p>
        <p class="empty-state-text">` + t(lang, "Client work lives apart from your personal ideas. Start one with the “New client project” button above.", "کار مشتری جدا از ایده‌های شخصی‌ات است. با دکمهٔ «پروژهٔ مشتری جدید» بالا یکی را آغاز کن.") + `</p>
        <button type="button" class="empty-state-cta btn" data-clientquickadd>` + iconCls("plus", "icon") + ` ` + t(lang, "New client project", "پروژهٔ مشتری جدید") + `</button>
      </div>`
	}
	serveHTML(w, `<div id="client-body">`+body+`</div>`)
}

// statusLabelFA is STATUS_LABEL_FA (lib/html.ts:24-31) — the FA badge words.
func statusLabelFA(s string) (string, bool) {
	switch s {
	case "spark":
		return "ایده", true
	case "planning":
		return "برنامه‌ریزی", true
	case "queued":
		return "بعدی", true
	case "developing":
		return "در حال توسعه", true
	case "awaiting_dev":
		return "متوقف", true
	case "operational":
		return "عملیاتی", true
	case "archived":
		// S08/F4: the 6th stage joins the FA badge words.
		return "بایگانی", true
	}
	return "", false
}

// clientCardHTML renders one project card (module.ts:65-97, byte-exact —
// the template literal's own whitespace).
func clientCardHTML(row *clientRow, lang string, nowMs int64) string {
	p := row.project
	var tasks strings.Builder
	for _, tk := range row.tasks {
		cls := ""
		if tk.Done != 0 {
			cls = "done"
		}
		next := 1 // the toggle carries the NEXT state (module.ts:67: done === 1 ? 0 : 1)
		if tk.Done == 1 {
			next = 0
		}
		glyph := "unchecked"
		if tk.Done != 0 {
			glyph = "check"
		}
		tasks.WriteString(`<li class="hurdle ` + cls + `" id="task-` + tk.ID + `">
          <button class="ghost toggle" hx-patch="/api/tasks/` + tk.ID + `" hx-vals='{"done":` + strconv.Itoa(next) + `}' hx-target="#client-body" hx-trigger="click" hx-swap="innerHTML">` + icon(glyph) + `</button>
          <span>` + esc(tk.Title) + `</span></li>`)
	}
	tasksHTML := tasks.String()
	if tasksHTML == "" {
		tasksHTML = `<li class="muted">` + t(lang, "No tasks yet.", "هنوز وظیفهای نیست") + `</li>`
	}
	var pays strings.Builder
	for _, pm := range row.payments {
		badge := "badge-pending"
		fa := "در انتظار"
		next := "paid"
		if pm.Status == "paid" {
			badge = "badge-working"
			fa = "پرداختشده"
			next = "pending"
		}
		pays.WriteString(`<li class="row spread">
          <span>` + esc(pm.Label) + ` — <b>` + jsNumber(pm.Amount) + ` ` + esc(pm.Currency) + `</b></span>
          <span class="badge ` + badge + `">` + t(lang, pm.Status, fa) + `</span>
          <button class="ghost" hx-patch="/api/payments/` + pm.ID + `" hx-vals='{"status":"` + next + `"}' hx-target="#client-body" hx-trigger="click" hx-swap="innerHTML">` + t(lang, "toggle", "تغییر وضعیت") + `</button>
        </li>`)
	}
	paysHTML := pays.String()
	if paysHTML == "" {
		paysHTML = `<li class="muted">` + t(lang, "No payment milestones yet.", "هنوز هیچ مرحلهٔ پرداختی نیست.") + `</li>`
	}

	done := 0
	for _, tk := range row.tasks {
		if tk.Done == 1 {
			done++
		}
	}
	progress := clientProgressOf(p.ProgressPercent, len(row.tasks), done)
	elapsedPct := 0
	if p.DueDate.Valid {
		elapsedPct = int(math.Round(elapsedFractionOf(p.DueDate.String, nowMs) * 100))
	}
	clientName := "—"
	if p.ClientName.Valid {
		clientName = esc(p.ClientName.String)
	}
	due := "—"
	if p.DueDate.Valid {
		due = p.DueDate.String
	}
	var reminders string
	next := 1 // the button carries the NEXT state (module.ts:78: enabled ? 0 : 1)
	if p.RemindersEnabled != 0 {
		next = 0
		reminders = "🔔 " + t(lang, "Reminders on", "یادآوری روشن")
	} else {
		reminders = t(lang, "Reminders off", "یادآوری خاموش")
	}
	badgeText := esc(p.Status)
	if lang == "fa" {
		if fa, okFa := statusLabelFA(p.Status); okFa {
			badgeText = fa
		}
	}

	var b strings.Builder
	b.WriteString(`<section class="card project-card" id="project-` + p.ID + `">
          <div class="row title-meta spread">
            <a class="project-title" href="/project.html?id=` + p.ID + `">` + esc(p.Title) + `</a>
            <span class="row">
              <button class="ghost small" hx-post="/api/projects/` + p.ID + `/reminders" hx-vals='{"enabled":` + strconv.Itoa(next) + `}' hx-target="#client-body" hx-trigger="click" hx-swap="innerHTML" title="` + t(lang, "Deadline reminders: off/on (email + your linked Telegram)", "یادآوری سررسید: خاموش/روشن (ایمیل + تلگرام پیوندشده)") + `">` + reminders + `</button>
              <span class="badge badge-` + esc(p.Status) + `">` + badgeText + `</span>
            </span>
          </div>
          <div class="row spread small muted">
            <span>` + clientName + ` · ` + t(lang, "due", "سررسید") + ` ` + due + `</span>
            <span><b>` + strconv.Itoa(progress) + `%</b> · ` + strconv.Itoa(elapsedPct) + `% ` + t(lang, "of time used", "از زمان استفادهشده") + `</span>
          </div>
          <div class="progress" style="--pct:` + strconv.Itoa(progress) + `%"><span style="inline-size:` + strconv.Itoa(progress) + `%"></span></div>
          <details><summary>` + trN(lang, "Tasks ({n})", "وظایف ({n})", len(row.tasks)) + `</summary><ul>` + tasksHTML + `</ul>
            <form class="row" hx-post="/api/projects/` + p.ID + `/tasks" hx-target="#client-body" hx-trigger="submit" hx-swap="innerHTML">
              <input name="title" placeholder="` + t(lang, "New task…", "وظیفه جدید…") + `" required maxlength="300"><button>` + t(lang, "Add", "افزودن") + `</button>
            </form>
          </details>
          <details><summary>` + t(lang, "Payments", "پرداختها") + `</summary><ul>` + paysHTML + `</ul>
            <form class="row" hx-post="/api/projects/` + p.ID + `/payments" hx-target="#client-body" hx-trigger="submit" hx-swap="innerHTML">
              <input name="label" placeholder="` + t(lang, "Label (Deposit…)", "برچسب (پیشپرداخت…)") + `" required><input name="amount" type="number" placeholder="` + t(lang, "Amount", "مبلغ") + `" min="0" step="0.01" required><button>` + t(lang, "Add", "افزودن") + `</button>
            </form>
          </details>
        </section>`)
	return b.String()
}

// trN is trL's {n} fill (i18n.ts's fill — the {n} token only).
func trN(lang, en, fa string, n int) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{n}", strconv.Itoa(n))
}

// jsNumber renders v the way ECMAScript's Number::toString does — the exact
// shape JSON.stringify emits for the live server's numbers (amount in BOTH
// arms + elapsed in the JSON arm) and the shape the fragment's `${p.amount}`
// interpolation prints. Go's 'g' format is NOT it: 'g' flips to exponent form
// at 1e-4 where JS stays plain through 1e-6 (elapsed's small fractions live
// exactly in that band), and Go writes "5e-07" where JS writes "5e-7".
func jsNumber(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "null" // JSON.stringify(NaN/±Inf) — the invalid-date path, never a real row
	}
	// The shortest round-trip digits + the decimal exponent, from Go's own
	// shortest formatter: "[-]d[.ddd]e±dd".
	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], v, 'e', -1, 64)
	s := string(b)
	ePos := strings.IndexByte(s, 'e')
	mant := s[:ePos]
	exp, _ := strconv.Atoi(s[ePos+1:])
	sign := ""
	if mant[0] == '-' {
		sign = "-"
		mant = mant[1:]
	}
	digits := strings.Replace(mant, ".", "", 1)
	k := len(digits)
	n := exp + 1 // the decimal point's position in the digit string

	// The spec's plain band: -6 < n ≤ 21.
	if n > -6 && n <= 21 {
		switch {
		case n >= k:
			// an integer: the digits + trailing zeros.
			return sign + digits + strings.Repeat("0", n-k)
		case n > 0:
			// a dot inside the digit string.
			return sign + digits[:n] + "." + digits[n:]
		default:
			// 0.000… + the digits.
			return sign + "0." + strings.Repeat("0", -n) + digits
		}
	}
	// The exponential band: one digit, a dot when more follow, "e±n-1"
	// (JS writes the plus sign and no leading zeros).
	m := digits[:1]
	if k > 1 {
		m += "." + digits[1:]
	}
	e := n - 1
	if e < 0 {
		return sign + m + "e-" + strconv.Itoa(-e)
	}
	return sign + m + "e+" + strconv.Itoa(e)
}
