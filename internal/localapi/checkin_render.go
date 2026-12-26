package localapi

// checkin_render.go — P&T D1 (the Projects & Tasks pack's Session 3 twin,
// the desktop half) → SESSION 07 (the owner's refinement round): the project
// check-in reminder — ported byte-exact from src/routes/dashboard.ts's
// checkInControlHtml @ the Session-07 head + the due query (dashboard.ts's
// check-in rows read) + lib/checkin.ts's CHECK_IN_INTERVAL_DAYS law.
//
// THE SESSION-07 LAWS (§2, refining the corrective round):
//   - COLLAPSED BY DEFAULT: the strip is ONE compact horizontal row —
//     [clock icon] "Project check-in" + the reason line + the "{n} to check"
//     pill + a clearly identifiable Review disclosure control (chevron).
//     The corrective round's always-visible top-3 inline list + the
//     non-interactive "+N more" row + the popover RETIRE (they pushed the
//     carousel down; all 7 due projects must be discoverable through an
//     explicit interaction instead).
//   - EXPANSION reveals the COMPLETE due list inline: every due project
//     (name + last-checked/"Not checked yet", each row opens the project's
//     own page) in the .checkin-panel disclosure — a two-column grid on
//     desktop / one column on phones (the island's dashboard.css), capped
//     + internally scrollable so a large fleet never builds a tall block.
//   - NEVER-CHECKED projects lead the list (the unknown is the most urgent
//     fact), then the oldest check-in — the ORDER BY moves with the web.
//   - ZERO due = the QUIET register: one muted caught-up line, NO toggle,
//     NO pill, NO panel (never a warning).
//   - the NEVER-checked row still shows NO fabricated date — "Not checked
//     yet" (migration 0079's documented NULL policy: the due check falls
//     back to created_at ON READ, never a backfill); every row deep-links
//     to the project's own page, and opening it resets the stamp through
//     the same localapi write twin (detail_family.go's POST /check-in arm).
//   - THE SCOPE (the corrective round's recorded call): the due query
//     counts the FIVE LIFECYCLE STAGES only — sparks stay out; the panel
//     counts exactly the population the Projects subsection displays.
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
// interval, NEVER-CHECKED FIRST then the oldest check-in (SESSION 07 §2's
// sort — a NULL stamp can never hide behind a stale created_at read; the
// NULL policy is still computed on read, the same one rule as the SQL twin).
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
                 ORDER BY (last_checked_at IS NULL) DESC, last_checked_at ASC, created_at ASC, title ASC`,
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

// checkinItemLi is ONE due row of the disclosure panel's list (the web
// renders the same anchor bytes for every due project — body lines and the
// closing </a></li> ride the list's own indentation; the rows join with NO
// separator, exactly like the web template's map).
func checkinItemLi(p *dashCheckinRow, lang string, now time.Time, bodyIndent, closeIndent string) string {
	return `<li><a class="checkin-item" href="/project.html?id=` + p.ID + `">
` + bodyIndent + `<strong class="checkin-name" dir="auto">` + esc(p.Title) + `</strong>
` + bodyIndent + `<span class="checkin-when muted small">` + checkinWhen(p, lang, now) + `</span>
` + closeIndent + `</a></li>`
}

// checkInControlHTML is checkInControlHtml — byte-exact (the html“ tag's
// own escaping included: the interpolated t() strings pass through esc() on
// the web, so the apostrophe in "You haven't…" renders as &#39;).
// SESSION 07 (§2): due > 0 = the compact COLLAPSED strip + the hidden
// disclosure panel carrying the COMPLETE due list; due == 0 = the quiet
// caught-up line (no toggle at all).
func checkInControlHTML(due []*dashCheckinRow, lang string, now time.Time) string {
	if len(due) == 0 {
		// the QUIET register: one muted caught-up line — no chrome. The
		// clock glyph is the shared iconBody("clock") bytes (the difftest's
		// own catch on the first run: a hand-drawn circle drifted the icon).
		return `<div class="checkin-wrap is-quiet">
                <p class="checkin-caughtup">` + iconCls("clock", "icon") + `<span class="checkin-label">` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `</span><span class="checkin-reason muted small">` + esc(t(lang, "All caught up — nothing to check right now.", "همه سرِ جاست — الان چیزی برای بررسی نیست.")) + `</span></p>
              </div>`
	}
	aria := strings.ReplaceAll(t(lang, "{n} projects to check", "{n} پروژه برای بررسی"), "{n}", num10(lang, len(due)))
	items := ""
	for _, p := range due {
		items += checkinItemLi(p, lang, now, "                      ", "                    ")
	}
	return `<div class="checkin-wrap">
                <button type="button" class="checkin-toggle" data-checkin-toggle aria-expanded="false" aria-controls="checkin-panel" title="` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `" aria-label="` + aria + `">
                  ` + iconCls("clock", "icon") + `<span class="checkin-txt"><span class="checkin-label">` + t(lang, "Project check-in", "بررسی پروژه‌ها") + `</span><span class="checkin-reason muted small">` + esc(t(lang, "You haven't checked on some projects recently.", "مدتی است بعضی پروژه‌ها را بررسی نکرده‌ای.")) + `</span></span><b class="checkin-count board-count">` + strings.ReplaceAll(t(lang, "{n} to check", "{n} تا بررسی"), "{n}", num10(lang, len(due))) + `</b><span class="checkin-review small">` + t(lang, "Review", "بررسی") + ` <svg class="icon checkin-chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></span>
                </button>
                <div class="checkin-panel" id="checkin-panel" data-checkin-panel hidden>
                  <ul class="checkin-list">
                    ` + items + `
                  </ul>
                </div>
              </div>`
}
