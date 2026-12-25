package localapi

// checkin_render.go — P&T D1 (the Projects & Tasks pack's Session 3 twin,
// the desktop half): the project check-in REMINDER PANEL — ported byte-exact
// from src/routes/dashboard.ts's checkInControlHtml @ the corrective round
// (spec §3) + the due query (dashboard.ts's check-in rows read) +
// lib/checkin.ts's CHECK_IN_INTERVAL_DAYS law.
//
// THE CORRECTIVE ROUND'S OWN LAWS (spec §3, carried from the pill toggle):
//   - ZERO due = the QUIET register: the toggle wears .is-quiet, no count
//     pill, no chevron, no inline list, the aria-label stays "Project
//     check-in" (never a warning), and the popover still opens with its own
//     clear "All caught up" line;
//   - a NEVER-checked row shows NO fabricated date — "Not checked yet"
//     (migration 0079's documented NULL policy: the due check falls back to
//     created_at ON READ, never a backfill);
//   - every row deep-links to the project's own page (/project.html?id=…),
//     and opening it resets the stamp through the same localapi write twin
//     (detail_family.go's POST /check-in arm);
//   - oldest first — the most overdue project leads the list;
//   - the top CHECKIN_INLINE (3) due rows render INLINE beneath the panel
//     head (the concept's visible "which projects / when" facts); the
//     popover carries the FULL scrollable list + the "Review projects"
//     action (app.js's shared .checkin-wrap machinery opens it from the head
//     toggle or the "+N more" row — one open state, synced aria).
//   - THE SCOPE DECISION (the corrective round's recorded call): the due
//     query counts the FIVE LIFECYCLE STAGES only — sparks (raw idea
//     captures) stay out; the panel counts exactly the population the
//     Projects subsection displays.
//
// The due rule's ONE definition: isDue = now >= last_checked_at + 14 days
// (CHECK_IN_INTERVAL_DAYS = 14, UTC epoch math — timezone-safe by
// construction; the SQL twin compares against the same cutoff, so the
// interval can never drift between the two). The web's S57 belt (the
// .catch(() => []) on the due query — a D1 that hasn't applied 0079 yet) is
// a WEB-only concern: the desktop mirror gains the column with schema v16,
// so the local query can never miss it.

import (
	"context"
	"strings"
	"time"
)

// dashCheckinRow is one due-list row (the dashboard's check-in SELECT).
type dashCheckinRow struct {
	ID            string
	Title         string
	Status        string
	LastCheckedAt string // "" when NULL (never opened since the feature shipped)
	CreatedAt     string
}

// CHECK_IN_INTERVAL_DAYS is lib/checkin.ts's own constant — 14, the pack's
// default due interval, mirrored verbatim (one number, both platforms).
const CHECK_IN_INTERVAL_DAYS = 14

// CHECKIN_INLINE is the web's own constant — the top three due rows render
// inline beneath the panel head (the concept's visible example list).
const CHECKIN_INLINE = 3

// checkInDueCutoffISO is checkInDueCutoffIso()'s twin: the UTC cutoff a
// project's (COALESCE(last_checked_at, created_at)) must sit AT OR BELOW to
// be due. The same layout the server's toISOString() emits (ms precision) so
// the string comparisons agree byte-for-byte.
func checkInDueCutoffISO(now time.Time) string {
	return now.Add(-CHECK_IN_INTERVAL_DAYS * 24 * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
}

// projectStagesLive is the corrective round's scope: the five lifecycle
// stages (PROJECT_STAGES on the web, types.ts) — sparks stay out.
var projectStagesLive = []string{"planning", "queued", "developing", "awaiting_dev", "operational"}

// loadCheckinRows is the due query: every ACTIVE project IN THE FIVE
// LIFECYCLE STAGES (the projects section's own scope — deleted +
// parked-offline + sparks stay out) whose check-in is older than the
// interval, OLDEST FIRST (COALESCE(last_checked_at, created_at) — the NULL
// policy computed on read, the same one rule as the SQL twin).
func (reg *Registry) loadCheckinRows(ctx context.Context, user string, now time.Time) []*dashCheckinRow {
	cutoff := checkInDueCutoffISO(now)
	ph := make([]string, 0, len(projectStagesLive))
	args := make([]any, 0, len(projectStagesLive)+3)
	args = append(args, user)
	for _, st := range projectStagesLive {
		ph = append(ph, "?")
		args = append(args, st)
	}
	args = append(args, cutoff, cutoff)
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, status, last_checked_at, created_at FROM projects
                 WHERE user_id = ? AND deleted_at IS NULL AND (archived_state IS NULL OR archived_state != 'offline')
                   AND status IN (`+strings.Join(ph, ",")+`)
                   AND ((last_checked_at IS NULL AND created_at <= ?) OR last_checked_at <= ?)
                 ORDER BY COALESCE(last_checked_at, created_at) ASC, title ASC`,
		args...)
	if err != nil {
		return nil // the honest zero — the panel renders quiet, never a 500
	}
	defer rows.Close()
	var out []*dashCheckinRow
	for rows.Next() {
		var r dashCheckinRow
		var last *string
		if err := rows.Scan(&r.ID, &r.Title, &r.Status, &last, &r.CreatedAt); err != nil {
			return out
		}
		if last != nil {
			r.LastCheckedAt = *last
		}
		out = append(out, &r)
	}
	return out
}

// checkinWhen is the web's checkinWhenHtml: the row's checked date in the
// check-in vocabulary — a real stamp reads "Checked {x}", NULL reads
// "Not checked yet" (never a fabricated date).
func checkinWhen(p *dashCheckinRow, lang string, now time.Time) string {
	if p.LastCheckedAt == "" {
		return t(lang, "Not checked yet", "هنوز بررسی نشده")
	}
	return strings.ReplaceAll(t(lang, "Checked {x}", "بررسی {x}"), "{x}", sparkTimeAgoAt(p.LastCheckedAt, now, lang))
}

// checkinItemLi is ONE due row — shared by the inline list (top three) and
// the popover's full list (the web renders the same anchor bytes in both;
// body lines and the closing </a></li> ride the list's own indentation).
func checkinItemLi(p *dashCheckinRow, lang string, now time.Time, bodyIndent, closeIndent string) string {
	return `<li><a class="checkin-item" href="/project.html?id=` + p.ID + `">
` + bodyIndent + `<strong class="checkin-name" dir="auto">` + esc(p.Title) + `</strong>
` + bodyIndent + `<span class="checkin-when muted small">` + checkinWhen(p, lang, now) + `</span>
` + closeIndent + `</a></li>`
}

// checkInControlHTML is checkInControlHtml — byte-exact (the html" tag's own
// escaping included: the interpolated t() strings pass through esc() on the
// web, so the apostrophe in "You haven't…" renders as &#39;).
func checkInControlHTML(due []*dashCheckinRow, lang string, now time.Time) string {
	quiet := ""
	countPill := ""
	aria := t(lang, "Project check-in", "بررسی پروژه‌ها")
	reason := esc(t(lang, "All caught up — nothing to check right now.", "همه سرِ جاست — الان چیزی برای بررسی نیست."))
	if len(due) > 0 {
		aria = strings.ReplaceAll(t(lang, "{n} projects to check", "{n} پروژه برای بررسی"), "{n}", num10(lang, len(due)))
		countPill = `<b class="checkin-count board-count">` +
			strings.ReplaceAll(t(lang, "{n} to check", "{n} تا بررسی"), "{n}", num10(lang, len(due))) + `</b>` +
			`<svg class="icon checkin-chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg>`
		reason = esc(t(lang, "You haven't checked on some projects recently.", "مدتی است بعضی پروژه‌ها را بررسی نکرده‌ای."))
	} else {
		quiet = " is-quiet"
	}
	// The popover's body: the FULL due list + the Review projects action, or
	// the quiet empty line (the pack's zero-state — no warning, never an
	// empty box).
	body := `<p class="checkin-empty muted small">` + t(lang, "All caught up — nothing to check right now.", "همه سرِ جاست — الان چیزی برای بررسی نیست.") + `</p>`
	if len(due) > 0 {
		items := ""
		for _, p := range due {
			items += checkinItemLi(p, lang, now, "                      ", "                    ")
		}
		body = `<ul class="checkin-list">
                    ` + items + `
                  </ul>`
	}
	// The INLINE list: the top three due rows (oldest first) + the "+N more"
	// row when the full list outruns them — the concept's visible facts.
	inline := ""
	if len(due) > 0 {
		inlineItems := ""
		for i, p := range due {
			if i >= CHECKIN_INLINE {
				break
			}
			inlineItems += checkinItemLi(p, lang, now, "                    ", "                  ")
		}
		more := ""
		if len(due) > CHECKIN_INLINE {
			more = `<li class="checkin-inline-more-row"><button type="button" class="checkin-more muted small" data-checkin-toggle aria-expanded="false" aria-haspopup="true">` +
				strings.ReplaceAll(t(lang, "+{n} more", "+{n} مورد دیگر"), "{n}", num10(lang, len(due)-CHECKIN_INLINE)) + `</button></li>`
		}
		inline = `<ul class="checkin-inline">
                  ` + inlineItems + `
                  ` + more + `
                </ul>`
	}
	return `<div class="checkin-wrap">
                <button type="button" class="checkin-toggle` + quiet + `" data-checkin-toggle aria-expanded="false" aria-haspopup="true" title="` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `" aria-label="` + aria + `">
                  ` + iconCls("clock", "icon") + `<span class="checkin-txt"><span class="checkin-label">` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `</span><span class="checkin-reason muted small">` + reason + `</span></span>` + countPill + `
                </button>
                ` + inline + `
                <div class="checkin-pop" data-checkin-pop hidden>
                  <p class="checkin-pop-title">` + esc(t(lang, "You haven't checked on these projects recently.", "مدتی است این پروژه‌ها را بررسی نکرده‌ای.")) + `</p>
                  ` + body + `
                  <a class="checkin-review small" href="/projects.html">` + t(lang, "Review projects", "مرور پروژه‌ها") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
                </div>
              </div>`
}
