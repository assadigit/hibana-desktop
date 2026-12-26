package localapi

// ov_render.go — M9b (offline-1to1's M11 round): the OVERVIEW family —
// the donut + the four recent boxes, ported byte-exact from
// projects/helpers.ts so the dashboard's unified projects container and the
// projects home's overview speak ONE vocabulary (the S124 law: both pages
// compose the SAME cards from the same builders — one definition here).
//
// Parity sources (the repo's own files @ the pin dae2fc6):
//   - ovPieHtml + ovBoxHtml + overallTasksHtml +
//     dashboardOverviewRowHtml   src/routes/projects/helpers.ts:465-570
//   - loadOverviewData             src/routes/projects/helpers.ts:412-460
//     (the four recent feeds' ORDER BY COALESCE(updated_at, created_at)
//     DESC LIMIT 3 — the 0061/S57 catch-fallback arm never fires on the
//     mirror: the mirrored dev_tasks carries updated_at)
//   - OV_STATUSES + ovLabel       helpers.ts:401-409 — ovLabel lives in
//     ovtasks_render.go (the M6 twin, ONE shared port)
//   - projectHueVar               ovtasks_render.go (the M6 twin)
//   - esc / t / faDigits / icon    sadhana_render.go + sparks_render.go
//     (the S19/S24 shared twins)
//
// loadOverviewData's Go twin answers (counts, recent) over the mirrored
// dev_tasks + projects — every source table mirrored, no degradation.

import (
	"context"
	"fmt"
	"strings"
)

// ovCounts is the four-bucket donut feed.
type ovCounts struct {
	Idea       int
	Planned    int
	InProgress int
	Bug        int
}

// ovTask is one recent-feed row (helpers.ts:425 OvTask).
type ovTask struct {
	ID           string
	Title        string
	ProjectID    string
	ProjectTitle string
	// ProjectStatus feeds the metadata dot's accent (--stage-bar-*, S126).
	ProjectStatus string
	// UpdatedAt is "" when NULL (the 0061 belt degrades to created_at).
	UpdatedAt string
	CreatedAt string
}

// loadOverviewData — helpers.ts:412-460: the pie counts (open tasks across
// all the user's active projects) + the four recent feeds (the most recently
// updated items per status, capped per surface so the box never scrolls).
// P&T pack (Session 4): the cap is a PER-SURFACE argument — the dashboard's
// Tasks subsection asks for 5 (the pack's ceiling); the projects home + the
// ov-tasks page keep S126's own 3. One loader, one ordering, one scope —
// only the cap differs, so the surfaces can never drift apart.
func (reg *Registry) loadOverviewData(ctx context.Context, user string, cap int) (ovCounts, [4][]ovTask) {
	var counts ovCounts
	var recent [4][]ovTask
	const scope = "p.user_id = ? AND p.deleted_at IS NULL AND (p.archived_state IS NULL OR p.archived_state != 'offline')"
	db := reg.store.DB()

	// the pie: open tasks across ALL the user's active projects.
	rows, err := db.QueryContext(ctx,
		`SELECT t.status, COUNT(*) AS n FROM dev_tasks t JOIN projects p ON p.id = t.project_id
         WHERE `+scope+` AND t.status IN ('idea','planned','in_progress','bug') GROUP BY t.status`, user)
	if err != nil {
		return counts, recent // the caller renders the honest zeros
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			rows.Close()
			return counts, recent
		}
		switch st {
		case "idea":
			counts.Idea = n
		case "planned":
			counts.Planned = n
		case "in_progress":
			counts.InProgress = n
		case "bug":
			counts.Bug = n
		}
	}
	rows.Close()

	// the four recent feeds (the ORDER BY COALESCE(updated_at, created_at)
	// DESC LIMIT — S126: "recent" = last-updated, NOT last-born; the cap is
	// the caller's own — the dashboard's 5, the home's 3).
	for i, st := range ovStatuses {
		rrows, err := db.QueryContext(ctx,
			`SELECT t.id, t.title, t.project_id, p.title AS project_title, p.status AS project_status, t.updated_at, t.created_at
             FROM dev_tasks t JOIN projects p ON p.id = t.project_id
             WHERE `+scope+` AND t.status = ?
             ORDER BY COALESCE(t.updated_at, t.created_at) DESC LIMIT ?`, user, st, cap)
		if err != nil {
			continue
		}
		for rrows.Next() {
			var ot ovTask
			var updated *string
			if err := rrows.Scan(&ot.ID, &ot.Title, &ot.ProjectID, &ot.ProjectTitle, &ot.ProjectStatus, &updated, &ot.CreatedAt); err != nil {
				break
			}
			if updated != nil {
				ot.UpdatedAt = *updated
			}
			recent[i] = append(recent[i], ot)
		}
		rrows.Close()
	}
	return counts, recent
}

// ovPieHTML — helpers.ts:465: the donut (ovStatuses lives in ovtasks.go —
// ONE shared port). r=15.9155 → circumference exactly
// 100, so every slice's dasharray is its percentage; the <g> rotates -90° so
// accumulation starts at 12 o'clock; the center <text> stays upright.
func ovPieHTML(counts ovCounts, lang string) string {
	dig := func(n int) string { return num10(lang, n) }
	total := counts.Idea + counts.Planned + counts.InProgress + counts.Bug
	acc := 0.0
	segs := ""
	for _, st := range ovStatuses {
		var c int
		switch st {
		case "idea":
			c = counts.Idea
		case "planned":
			c = counts.Planned
		case "in_progress":
			c = counts.InProgress
		case "bug":
			c = counts.Bug
		}
		f := 0.0
		if total != 0 {
			f = (float64(c) / float64(total)) * 100
		}
		if f > 0 {
			segs += `<circle class="ov-seg" data-st="` + st + `" r="15.9155" cx="21" cy="21" stroke-dasharray="` +
				fmt.Sprintf("%.3f", f) + ` ` + fmt.Sprintf("%.3f", 100-f) + `" stroke-dashoffset="` + fmt.Sprintf("%.3f", 25-float64(acc)) + `"></circle>`
		}
		acc += f
	}
	legend := ""
	for _, st := range ovStatuses {
		var c int
		switch st {
		case "idea":
			c = counts.Idea
		case "planned":
			c = counts.Planned
		case "in_progress":
			c = counts.InProgress
		case "bug":
			c = counts.Bug
		}
		legend += `<li class="ov-leg" data-st="` + st + `"><span class="ov-dot" data-st="` + st +
			`" aria-hidden="true"></span><span class="ov-leg-label">` + ovLabel(st, lang) + `</span><b class="ov-leg-n">` + dig(c) + `</b></li>`
	}
	ariaTotal := strings.ReplaceAll(t(lang, "{n} open tasks across all projects", "{n} کار باز در همهٔ پروژه‌ها"), "{n}", dig(total))
	return `<div class="card ov-pie-card">
      <svg class="ov-donut" viewBox="0 0 42 42" role="img" aria-label="` + esc(ariaTotal) + `">
        <g transform="rotate(-90 21 21)">
          <circle class="ov-ring" r="15.9155" cx="21" cy="21"></circle>
          ` + segs + `
        </g>
        <text class="ov-total" x="21" y="21" text-anchor="middle" dominant-baseline="central">` + dig(total) + `</text>
        <text class="ov-total-label" x="21" y="28.2" text-anchor="middle">` + t(lang, "open", "باز") + `</text>
      </svg>
      <ul class="ov-legend">
        ` + legend + `
      </ul>
    </div>`
}

// ovEmptyLine is the corrective round's per-category empty copy (spec §5): each
// category speaks its OWN quiet fact — the shared builder's one vocabulary on
// all three surfaces (the dashboard, the projects home, the tasks page).
func ovEmptyLine(st string, lang string) string {
	en, fa := "No ideas yet.", "هنوز ایده‌ای نیست."
	switch st {
	case "bug":
		en, fa = "No problems.", "مشکلی نیست."
	case "planned":
		en, fa = "No plans yet.", "هنوز برنامه‌ای نیست."
	case "in_progress":
		en, fa = "No tasks in progress.", "کاری در حال انجام نیست."
	}
	return t(lang, en, fa)
}

// ovBoxHTML — helpers.ts:518: one recent box (the S126 metadata line carries
// the OWNING PROJECT'S IDENTITY HUE — projectHueVar, the stable id hash).
// SESSION 07 (§4): quiet=true (the DASHBOARD's four cards) renders the empty
// register WITHOUT the shared helper sentence — the category's own quiet fact
// alone, consistent with the other cards, never error-like; the full surfaces
// (the projects home + the tasks page) keep title + helper.
func ovBoxHTML(st string, counts ovCounts, recent [4][]ovTask, lang string, quiet bool) string {
	dig := func(n int) string { return num10(lang, n) }
	var count int
	var items []ovTask
	for i, s := range ovStatuses {
		if s == st {
			switch i {
			case 0:
				count = counts.Idea
			case 1:
				count = counts.Planned
			case 2:
				count = counts.InProgress
			case 3:
				count = counts.Bug
			}
			items = recent[i]
		}
	}
	itemHTML := ""
	for _, it := range items {
		// M43/H05 (D-216, the row-direction law): dir="auto" moves to the ROW — the title
		// + the project-name meta follow ONE direction, the heading’s own language (the
		// per-span dir="auto" split rendered a Latin project name LTR under its RTL Persian
		// task title — the owner’s v0.1.109 report, measured live with the house VLM).
		// P&T pack (Session 5): every preview row deep-links to the parent project's
		// board AND carries the task's stable ID (?task=) — project-page.js locates the
		// exact card, reveals its column and flashes it. Never the title as a key.
		itemHTML += `<li><a class="ov-item" dir="auto" href="/project.html?id=` + it.ProjectID + `&task=` + it.ID + `" data-full="` + esc(it.Title) + `">
          <span class="ov-item-title" title="` + esc(it.Title) + `">` + esc(it.Title) + `</span>
          <span class="ov-item-proj muted small"><span class="ov-proj-dot" style="--proj-hue: ` + projectHueVar(it.ProjectID) + `" aria-hidden="true"></span>` + esc(it.ProjectTitle) + `</span>
        </a></li>`
	}
	body := ""
	if itemHTML != "" {
		body = `<ul class="ov-items">` + itemHTML + `</ul>`
	} else {
		// P&T corrective round (spec §5): the generic "Nothing here" retires — the
		// category's own quiet fact; the helper line rides only the full surfaces.
		helper := `<span class="ov-empty-sub small">` + t(lang, "Capture and organize work from your projects — it will gather here.", "کارهایی که در پروژه‌هایت ثبت می‌کنی این‌جا جمع می‌شوند.") + `</span>`
		if quiet {
			helper = ""
		}
		body = `<p class="ov-empty muted"><span class="ov-empty-title">` + ovEmptyLine(st, lang) + `</span>` + helper + `</p>`
	}
	return `<div class="card ov-box" data-ov-box="` + st + `">
      <div class="row spread ov-box-head">
        <span class="row ov-box-title"><span class="ov-dot" data-st="` + st + `" aria-hidden="true"></span><span class="ov-box-label">` + ovLabel(st, lang) + `</span><b class="board-count ov-box-n">` + dig(count) + `</b></span>
        <a class="ov-viewall small muted" href="/tasks.html?status=` + st + `">` + t(lang, "View all", "مشاهده همه") + `</a>
      </div>
      ` + body + `
    </div>`
}

// overallTasksHTML — helpers.ts:545: the PROJECTS HOME's overview (the
// collapse-toggle head + the donut + the four boxes; box order =
// Problems → In Progress → Ideas → Plans).
func overallTasksHTML(counts ovCounts, recent [4][]ovTask, lang string) string {
	boxes := `<div class="ov-boxes">` + ovBoxHTML("bug", counts, recent, lang, false) + ovBoxHTML("in_progress", counts, recent, lang, false) + ovBoxHTML("idea", counts, recent, lang, false) + ovBoxHTML("planned", counts, recent, lang, false) + `</div>`
	return `<section class="ov ov-tasks" id="ov-tasks" aria-labelledby="ov-tasks-h">
    <div class="ov-head"><h2 id="ov-tasks-h"><button type="button" class="dash-collapse-btn" data-dash-collapse="ov-tasks" aria-label="` + t(lang, "Collapse section", "جمع کردن بخش") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button> ` + t(lang, "Overall project tasks", "کارهای همهٔ پروژه‌ها") + `</h2></div>
    <div class="ov-grid">` + ovPieHTML(counts, lang) + boxes + `</div>
  </section>`
}

// dashboardOverviewRowHTML — helpers.ts:568: the DASHBOARD's unified
// projects container — the same overview cards, no donut, the IDEAS card
// joined, ONE fixed order (Ideas → Problems → Plans → In Progress).
func dashboardOverviewRowHTML(counts ovCounts, recent [4][]ovTask, lang string) string {
	// SESSION 07 (§4): quiet empties — the dashboard's empty categories read
	// their own quiet fact alone (no helper sentence).
	return ovBoxHTML("idea", counts, recent, lang, true) + ovBoxHTML("bug", counts, recent, lang, true) + ovBoxHTML("planned", counts, recent, lang, true) + ovBoxHTML("in_progress", counts, recent, lang, true)
}
