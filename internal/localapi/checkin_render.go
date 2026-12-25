package localapi

// checkin_render.go — P&T D1 (the Projects & Tasks pack's Session 3 twin,
// the desktop half): the project check-in control — the compact count beside
// the Projects heading + the server-rendered due popover — ported byte-exact
// from src/routes/dashboard.ts's checkInControlHtml (597-610 @ the pin
// 69a6fcd0) + the due query (dashboard.ts:179-185) + lib/checkin.ts's
// CHECK_IN_INTERVAL_DAYS law.
//
// The bytes' own laws (pack 03 §4):
//   - ZERO due = the QUIET register: the toggle wears .is-quiet, no count
//     pill, the aria-label stays "Project check-in" (never a warning — the
//     pack's explicit rule), and the popover still opens with its own clear
//     "All caught up" line;
//   - a NEVER-checked row shows NO fabricated date — "Not checked yet"
//     (migration 0079's documented NULL policy: the due check falls back to
//     created_at ON READ, never a backfill);
//   - every row deep-links to the project's own page (/project.html?id=…),
//     and opening it resets the stamp through the same localapi write twin
//     (kanban_write-less: detail_family.go's POST /check-in arm);
//   - oldest first — the most overdue project leads the popover list.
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

// dashCheckinRow is one due-list row (dashboard.ts:179-185's SELECT).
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

// checkInDueCutoffISO is checkInDueCutoffIso()'s twin: the UTC cutoff a
// project's (COALESCE(last_checked_at, created_at)) must sit AT OR BELOW to
// be due. The same layout the server's toISOString() emits (ms precision) so
// the string comparisons agree byte-for-byte.
func checkInDueCutoffISO(now time.Time) string {
	return now.Add(-CHECK_IN_INTERVAL_DAYS * 24 * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
}

// loadCheckinRows is the due query (dashboard.ts:168-185): every ACTIVE
// project — all five lifecycle stages, the projects section's own scope
// (deleted + parked-offline stay out) — whose check-in is older than the
// interval, OLDEST FIRST (COALESCE(last_checked_at, created_at) — the NULL
// policy computed on read, the same one rule as the SQL twin).
func (reg *Registry) loadCheckinRows(ctx context.Context, user string, now time.Time) []*dashCheckinRow {
	cutoff := checkInDueCutoffISO(now)
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, status, last_checked_at, created_at FROM projects
                 WHERE user_id = ? AND deleted_at IS NULL AND (archived_state IS NULL OR archived_state != 'offline')
                   AND ((last_checked_at IS NULL AND created_at <= ?) OR last_checked_at <= ?)
                 ORDER BY COALESCE(last_checked_at, created_at) ASC, title ASC`,
		user, cutoff, cutoff)
	if err != nil {
		return nil // the honest zero — the control renders quiet, never a 500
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

// checkInControlHTML is checkInControlHtml (dashboard.ts:597-610) — byte-exact,
// the html“ tag's own escaping included: the interpolated t() strings pass
// through esc() on the web (the five-entity mapping), so the apostrophe in
// "You haven't…" renders as &#39; and the ampersand in "Projects &amp; Tasks"
// (the parent head, dashboard_render.go) does too — the twins esc() exactly
// the strings the web's tag would escape.
func checkInControlHTML(due []*dashCheckinRow, lang string, now time.Time) string {
	quiet := ""
	countPill := ""
	aria := t(lang, "Project check-in", "بررسی پروژه‌ها")
	if len(due) > 0 {
		aria = strings.ReplaceAll(t(lang, "{n} projects to check", "{n} پروژه برای بررسی"), "{n}", num10(lang, len(due)))
		countPill = `<b class="checkin-count board-count">` + num10(lang, len(due)) + `</b>`
	} else {
		quiet = " is-quiet"
	}
	// The popover's body: the due list, or the quiet empty line (the pack's
	// zero-state — no warning, never an empty box).
	body := `<p class="checkin-empty muted small">` + t(lang, "All caught up — nothing to check right now.", "همه سرِ جاست — الان چیزی برای بررسی نیست.") + `</p>`
	if len(due) > 0 {
		items := ""
		for _, p := range due {
			when := t(lang, "Not checked yet", "هنوز بررسی نشده")
			if p.LastCheckedAt != "" {
				when = strings.ReplaceAll(t(lang, "Checked {x}", "بررسی {x}"), "{x}", sparkTimeAgoAt(p.LastCheckedAt, now, lang))
			}
			items += `<li><a class="checkin-item" href="/project.html?id=` + p.ID + `">
                      <strong class="checkin-name" dir="auto">` + esc(p.Title) + `</strong>
                      <span class="checkin-when muted small">` + when + `</span>
                    </a></li>`
		}
		body = `<ul class="checkin-list">
                    ` + items + `
                  </ul>`
	}
	return `<span class="checkin-wrap">
                <button type="button" class="checkin-toggle` + quiet + `" data-checkin-toggle aria-expanded="false" aria-haspopup="true" title="` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `" aria-label="` + aria + `">
                  ` + iconCls("clock", "icon") + `<span class="checkin-label">` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `</span>` + countPill + `
                </button>
                <div class="checkin-pop" data-checkin-pop hidden>
                  <p class="checkin-pop-title">` + esc(t(lang, "You haven't checked on these projects recently.", "مدتی است این پروژه‌ها را بررسی نکرده‌ای.")) + `</p>
                  ` + body + `
                </div>
              </span>`
}
