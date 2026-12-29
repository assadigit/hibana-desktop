package localapi

// dashboard_render.go — M9b (offline-1to1's M11 round): the dashboard
// FRAGMENT's renderers, ported byte-exact from src/routes/dashboard.ts's
// isHtmx branch (the S19 sadhana + S24 sparks discipline: the parity source
// is always the repo's own file; the differential battery proves the bytes
// against the real localnode).
//
// Parity sources (dashboard.ts @ the pin dae2fc6):
//   - activityItemHtml + the activity list     dashboard.ts:221-228
//   - statBox + the stage cards + bugBubbleD   dashboard.ts:245-290
//   - the projects section + the stale row     dashboard.ts:560-620
//   - TODO_EMPTY_LINE                          dashboard.ts:77-81
//   - PROG_LABEL / PROG_CLS                    dashboard.ts:318-330
//   - legacyTaskNote                          lib/sadhana-task-controls.ts:189
//   - QUADRANT_ACCENTS                        sadhana-helpers.ts:127
//   - formatDateLong                          lib/jalali.ts:129
//   - quadrantGlyph / glyphIDs / orderedQuadrants / QUADRANTS  sadhana_render.go
//     (the S19 shared twins)
//   - STATUS_BADGE / STATUS_ICON / statusLabel / icon        archshelf_render.go +
//     sadhana_render.go (the M6 shared twins)
//   - timeAgo                                 sparks_render.go (sparkTimeAgoAt)
//
// THE HONEST RECORDS (re-written to the M16 truth by the M26 audit's
// four-way truth split, 2026-12-17 — the M7-era zeros below closed at
// M16; the one real degrade stays honestly named):
//   - solvedThisWeek answers the REAL 7-day count since the M16 flip (the
//     v10 hurdles mirror — decision 145's recorded revisit; the chip
//     keeps its own > 0 gate);
//   - the P-signal backlog/hurdles arms are WEB PARITY, not a degrade (the
//     S115 retirement — the web's own fragment renders only the bug
//     bubble; the §38.1 shape — never "unmirrored");
//   - the section order/visibility reads the DEFAULT (the users-row
//     dash_show_*/dash_order prefs do not travel through the sync scopes)
//     — the ONE honest degrade, kept by D-172=A.

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// dashTodoEmptyLine is TODO_EMPTY_LINE (dashboard.ts:77-81) — keyed by the
// quadrant id, the S187 empty-state vocabulary.
var dashTodoEmptyLine = map[int][2]string{
	1: {"Nothing waiting here.", "اینجا چیزی در انتظار نیست."},
	3: {"Nothing scheduled ahead.", "چیزی برای برنامه‌ریزی نیست."},
	2: {"Nothing pressing right now.", "الان کار فوری‌ای نیست."},
	4: {"Nothing urgent right now.", "الان چیزی فوری نیست."},
}

// dashProgLabel is PROG_LABEL (dashboard.ts:318-322).
var dashProgLabel = [3][2]string{
	{"Not started", "شروع نشده"},
	{"In progress", "در حال انجام"},
	{"On hold", "معلق"},
}

// dashProgCls is PROG_CLS (dashboard.ts:323-326).
var dashProgCls = [3]string{"p-untouched", "p-inprog", "p-hold"}

// dashProgStateOf maps a task's progress column to the state index.
func dashProgStateOf(progress string) int {
	switch progress {
	case "in_progress":
		return 1
	case "on_hold":
		return 2
	default:
		return 0
	}
}

// dashAccents is QUADRANT_ACCENTS (sadhana-helpers.ts:127) — the sixteen
// pastel tokens + the none arm.
var dashAccents = []string{
	"accent-1", "accent-2", "accent-3", "accent-4",
	"accent-green", "accent-purple", "accent-pink", "accent-teal",
	"accent-sky", "accent-mint", "accent-lilac", "accent-coral",
	"accent-sand", "accent-sage", "accent-plum", "accent-slate",
}

// gMonthsFull is G_MONTHS_EN (lib/jalali.ts:120).
var gMonthsFull = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// dashFormatDateLong is formatDateLong (jalali.ts:129): the Today chip's
// long date — 'Sunday, 21 September 2026' / the shamsi twin.
func dashFormatDateLong(iso, cal string) string {
	gy, gm, gd := qnISODateParts(iso)
	if gy == 0 {
		return ""
	}
	wd := time.Date(gy, time.Month(gm), gd, 0, 0, 0, 0, time.UTC).Weekday()
	if cal == "shamsi" {
		jy, jm, jd := toJalali(gy, gm, gd)
		return qnWeekdaysFA[int(wd)] + " " + faDigits(fmt.Sprintf("%d", jd)) + " " + jMonthNames[jm-1] + " " + faDigits(fmt.Sprintf("%d", jy))
	}
	return qnWeekdaysEN[int(wd)] + ", " + fmt.Sprintf("%d", gd) + " " + gMonthsFull[gm-1] + " " + fmt.Sprintf("%d", gy)
}

// ---------------------------------------------------------------- signals

// dashSignals is the per-project P-signal set the fragment's cards read
// (dashboard.ts:167-200's DSig): bugs/ideas from the MIRRORED dev_tasks;
// backlog/hurdles the honest zeros (the unmirrored pair).
type dashSignals struct {
	Bugs  int
	Ideas int
}

// dashBugBubble is bugBubbleD (dashboard.ts:206-211): the red rounded
// square chip — the glyph NAMES the count (the S126 badge-collision note).
func dashBugBubble(id string, sig map[string]*dashSignals, lang string) string {
	s := sig[id]
	if s == nil || s.Bugs == 0 {
		return ""
	}
	noun := "bugs"
	if s.Bugs == 1 {
		noun = "bug"
	}
	title := t(lang, fmt.Sprintf("%d open %s", s.Bugs, noun), fmt.Sprintf("%d باگ باز", s.Bugs))
	return `<span class="bug-bubble" title="` + title + `" aria-label="` + title + `">` + icon("bug") + num10(lang, s.Bugs) + `</span>`
}

// ---------------------------------------------------------------- activity

// dashActivityItem is activityItemHtml (dashboard.ts:244-249 @ 49e8a366):
// one recent row — the M30 de-chip shape VERBATIM: the muted title link +
// the note · time sub-line, NO stage chip (the stage information is not
// lost — the projects section's boxes on the same dashboard carry every
// stage; the web dropped STATUS_BADGE the same round this re-pin consumes).
func dashActivityItem(p *dashProjectRow, lang string, now time.Time) string {
	sub := ""
	if p.LatestNote != "" {
		// p.latest_note.slice(0, 60) — the UTF-16-unit slice the JS does.
		sub = utf16Slice(p.LatestNote, 0, 60)
	}
	return `<li class="activity-item">
        <span class="activity-main">
          <a href="/project.html?id=` + p.ID + `">` + esc(p.Title) + `</a>
        </span>
        <span class="muted small activity-sub">` + esc(sub) + ` · ` + sparkTimeAgoAt(p.UpdatedAt, now, lang) + `</span>
      </li>`
}

// dashActivity is the Recent activity list (dashboard.ts:229-231): the
// capture CTA line when the account is empty.
func dashActivity(recent []*dashProjectRow, lang string, now time.Time) string {
	if len(recent) == 0 {
		return `<li class="muted">` + t(lang,
			"Nothing here yet — tap the floating ＋ button to capture your first idea.",
			"هنوز چیزی نیست — برای ثبت اولین ایده‌ات، دکمهٔ شناور ＋ را بزن.") + `</li>`
	}
	var b strings.Builder
	for _, p := range recent {
		b.WriteString(dashActivityItem(p, lang, now))
	}
	return b.String()
}

// ---------------------------------------------------------------- stat boxes

// STAGE_EMPTY is the corrective round's per-stage empty copy (spec §4): the
// stage's own quiet fact, keyed by status (the shared helper line joins it
// in the render below — one vocabulary, professional, never broken-looking).
func stageEmptyLine(st string, lang string) string {
	en, fa := "No projects here yet.", "هنوز پروژه‌ای این‌جا نیست."
	switch st {
	case "planning":
		en, fa = "No projects in planning.", "پروژه‌ای در برنامه‌ریزی نیست."
	case "queued":
		en, fa = "No projects up next.", "پروژه‌ای در نوبت نیست."
	case "developing":
		en, fa = "Nothing in development.", "چیزی در حال توسعه نیست."
	case "awaiting_dev":
		en, fa = "No projects on hold.", "پروژه‌ای در توقف نیست."
	case "operational":
		en, fa = "No operational projects.", "پروژهٔ عملیاتی‌ای نیست."
	case "archived":
		// S08/F4: the Archived box's own quiet fact — the 6th stage's empty
		// register (kept projects, not nagged ones; same shape as every
		// sibling's line).
		en, fa = "No archived projects yet.", "هنوز پروژه‌ای بایگانی نشده."
	}
	return t(lang, en, fa)
}

// dashStatBox is statBox (the dashboard's own stage box): one stage box of
// the projects carousel — the shared board-column head + the PLAIN ROWS
// (the corrective round's spec §4: the bordered mini-card chrome retired;
// a row = the bold name) + the professional per-stage empty state.
// SESSION 07 (§3): the per-row DATE line ("Checked {x}"/"Updated {x}")
// RETIRES — the two vocabularies never share a surface, the check-in
// panel owns all freshness language, and eligibility never reads
// updated_at; the drag tooltip carries the instruction alone.
// S08 (§F2, the owner's order): the project's identity-hue accent bar
// (.spr-bar) RETIRES with it — the row is the name alone, the minimalist
// view the owner asked for. The archived box reads its OWN feed (the
// byStatus map's "archived" key is seeded from d.archived in the section
// builder below — the S08/F4 law: the sixth box never rides the ACTIVE
// feed).
func dashStatBox(st string, counts map[string]int64, byStatus map[string][]*dashProjectRow, sig map[string]*dashSignals, lang string, now time.Time) string {
	// recentBox (dashboard.ts): the first 8 per stage (P5.1 F-M1's cap).
	list := byStatus[st]
	if len(list) > 8 {
		list = list[:8]
	}
	label := statusLabel(st, lang)
	rows := ""
	for _, p := range list {
		rows += `<div class="stat-proj-row" draggable="true" data-project-id="` + p.ID + `" data-status="` + p.Status + `" data-nav-url="/project.html?id=` + p.ID + `" title="` +
			t(lang, "Drag to another box to change its status", "برای تغییر وضعیت به جعبهٔ دیگر بکش") + `">
            <span class="sr-only">` + statusLabel(p.Status, lang) + `</span>
            <span class="spr-main">
              <strong class="spr-title" dir="auto">` + esc(p.Title) + `</strong>
            </span>
            ` + dashBugBubble(p.ID, sig, lang) + `
          </div>`
	}
	anyStageHasProjects := false
	for _, n := range counts {
		if n > 0 {
			anyStageHasProjects = true
		}
	}
	emptyCls := ""
	if anyStageHasProjects && counts[st] == 0 {
		emptyCls = " is-empty"
	}
	kanban := rows
	if rows == "" {
		kanban = `<div class="stat-stage-empty"><span class="stat-stage-empty-title">` + stageEmptyLine(st, lang) + `</span><span class="stat-stage-empty-sub muted small">` + t(lang, "Projects you move to this stage will appear here.", "پروژه‌هایی که به این مرحله ببری این‌جا ظاهر می‌شوند.") + `</span></div>`
	}
	nProjects := strings.ReplaceAll(t(lang, "{n} projects", "{n} پروژه"), "{n}", num10(lang, int(counts[st])))
	return `<div class="stat stat-box` + emptyCls + `" data-status="` + st + `">
          <!-- S85 (owner redesign instruction #2): ONE shared board-column header pattern
               (icon-chip glyph + label + pill count badge) — the same convention the
               To-Do quadrant columns use, so both boards speak one header language
               (Consistency & Standards). The count moved AFTER the label and became a
               tinted pill (.board-count) keyed off the box's data-status role.
               S115: the repeated teal "View all →" arrow on EVERY box was its own noise —
               the link stays (it is the cards-view hop) but demoted to a quiet muted
               affordance; the eye reads icon → label → count again. -->
          <div class="row spread board-col-head">
            <span class="row board-col-title">
              <span class="icon-chip board-col-ico" title="` + label + `">` + icon(statusIcon(st)) + `</span>
              <span class="stat-label board-col-label">` + label + `</span>
              <b class="stat-count board-count" title="` + nProjects + `">` + num10(lang, int(counts[st])) + `</b>
            </span>
            <a class="muted small stat-viewall" href="/projects.html?status=` + st + `&view=cards">` + t(lang, "View all", "مشاهده همه") + `</a>
          </div>
          <div class="stat-kanban">
            ` + kanban + `
          </div>
        </div>`
}

// dashCarousel is the SIX stages in the CAROUSEL order (dashboard.ts:39 —
// [...PROJECT_STAGES_ALL]): the five working stages then the S08/F4
// Archived drawer LAST (the terminal category after Operational — the
// visible home for projects out of the production line or obsolete, "a
// clue, kept"). The ACTIVE five stay the due-query/active-feed scope
// (checkin_render.go's projectStagesLive): archived projects never nag.
var dashCarousel = []string{"planning", "queued", "developing", "awaiting_dev", "operational", "archived"}

// ---------------------------------------------------------------- sections

// dashTodoSectionHTML assembles the To-Do section over the fragment's read
// set: the merged latest-note map (the journal feed + the legacy column)
// + the today chips (dashboard.ts:294-322 + 511-560).
func (reg *Registry) dashTodoSectionHTML(ctx context.Context, d *dashFragData, bctx sadhanaCtx, lang string) string {
	// The journal feed (dashboard.ts:117-128): one row per task — the
	// latest update + the COUNT(*) over the whole history.
	notes := map[string]*dashTodoNote{}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT u.task_id, u.text, u.created_at,
                        (SELECT COUNT(*) FROM sadhana_updates u2 WHERE u2.task_id = u.task_id) AS cnt
                 FROM sadhana_updates u
                 JOIN sadhana_tasks t ON t.id = u.task_id
                 WHERE t.user_id = ? AND t.deleted_at IS NULL
                   AND u.created_at = (SELECT MAX(u3.created_at) FROM sadhana_updates u3 WHERE u3.task_id = u.task_id)`, d.user)
	if err == nil {
		for rows.Next() {
			var taskID, text, created string
			var cnt int
			if err := rows.Scan(&taskID, &text, &created, &cnt); err == nil {
				notes[taskID] = &dashTodoNote{Text: text, Count: cnt}
			}
		}
		rows.Close()
	}
	// The legacy merge (dashboard.ts:314-322): task.note joins the count.
	for _, task := range d.todoTasks {
		legacy := dashLegacyTaskNote(task)
		if legacy == nil {
			continue
		}
		cur := notes[task.ID]
		if cur == nil {
			notes[task.ID] = legacy
		} else {
			cur.Count++
		}
	}

	// The quadrants' task lists + the today chips (dashboard.ts:519-524).
	byQ := map[int][]*dashTodoTask{}
	today := time.Now().UTC().Format("2006-01-02")
	overdue, pinned := 0, 0
	for _, task := range d.todoTasks {
		byQ[task.Quadrant] = append(byQ[task.Quadrant], task)
		if task.DueDate != "" && task.DueDate < today {
			overdue++
		}
		if task.Pinned == 1 {
			pinned++
		}
	}
	// solvedThisWeek — the M16 FLIP (the M7 record's honest 0): the hurdles
	// table is mirrored since v10, so the chip now answers the REAL count
	// (decision 134's recorded revisit — "the zeros then close"). The render
	// keeps its own >0 gate; a count failure degrades to the honest 0 rather
	// than failing the fragment.
	solvedWeek, serr := reg.solvedHurdlesThisWeek(ctx, d.user)
	if serr != nil {
		solvedWeek = 0
	}
	return dashTodoSection(byQ, d.todoNames, notes, d.order, lang, bctx.cal, bctx.today, overdue, pinned, int(solvedWeek))
}

// dashProjectsSectionHTML is the projects section (the P&T CORRECTIVE
// ROUND's merged shape, spec §2+§6): ONE parent workspace card — the
// "Projects & Tasks" head strip (h2 + subtext, hairline under) opens the
// panel; the Projects body (the h3 + the check-in reminder panel + the
// five-stage carousel) meets the Tasks body (the h3 + the "N open" + the
// responsive 4/2/1 grid) over ONE hairline divider. The stale row is GONE
// (spec §3 — the check-in panel is the ONE attention surface; the query
// left dashFragRead in the same round). The web's html“ tag escapes its
// interpolations, so the twin esc()s exactly the strings the tag would (the
// parent head's ampersand renders &amp;; the t() pairs with no specials
// pass through identity).
func dashProjectsSectionHTML(d *dashFragData, sig map[string]*dashSignals, lang string, now time.Time) string {
	// The stage carousel: one box per CAROUSEL stage (the shared 8-card cap
	// rides the recentBox slice inside the box's own feed).
	// S08/F4: the archived box reads its OWN feed — the byStatus map's
	// "archived" key is seeded from d.archived (the box's own fetch, never
	// the ACTIVE over-fetch) so dashStatBox's shared path serves all six
	// boxes (the web's recentBox: s === 'archived' ? archivedProjects).
	byStatus := map[string][]*dashProjectRow{}
	for _, p := range d.active {
		byStatus[p.Status] = append(byStatus[p.Status], p)
	}
	byStatus["archived"] = d.archived
	boxes := ""
	for _, st := range dashCarousel {
		boxes += dashStatBox(st, d.byStatus, byStatus, sig, lang, now)
	}

	// The overview panel's open total (the Tasks head's "{n} open").
	openTotal := d.ov.Idea + d.ov.Planned + d.ov.InProgress + d.ov.Bug
	openLabel := strings.ReplaceAll(t(lang, "{n} open", "{n} باز"), "{n}", num10(lang, openTotal))

	// S08 (§F5, the owner's order): dash_show_checkin = 0 → the strip
	// NEVER renders (not even the quiet caught-up line) — the whole feature
	// is dark on the dashboard; the OFF branch emits exactly the bytes the
	// web's empty html`` interpolation emits (nothing).
	checkinStrip := ""
	if d.showCheckin {
		checkinStrip = checkInControlHTML(d.checkin, lang, now)
	}

	// The carousel slot: the web's S184 "handles ride the NAV ROW" note and
	// the P&T Session-2 "position indicator" note are // SOURCE comments on
	// the web — never rendered bytes, so the twin keeps them HERE and the
	// template stays byte-exact. The .stat-range span ships EMPTY —
	// syncStatCarousel (the island's app.js) fills it on init + every scroll.
	return `<section class="dash-projects-section">
          <!-- P&T pack (Session 1) → CORRECTIVE ROUND (spec §2): ONE parent section —
               Projects & Tasks — with Projects and Tasks as two distinct, vertically
               stacked subsections of ONE workspace panel (pack 01 §1: separate
               classification systems, never merged — but two related parts of one
               workspace, not two unrelated widgets). The parent head strip carries the
               h2 + its subtext; the Projects body (head row + the check-in reminder
               panel + the five-stage carousel) meets the Tasks body over ONE hairline
               divider. The subsections keep the shared 'ov-tasks' collapse-store id +
               the Settings hide key + the section-order entry. -->
          <div class="dash-pt-panel card">
          <div class="dash-pt-head dash-sec-head">
            <span class="dash-pt-head-txt">
              <h2 class="dash-sec-title">` + esc(t(lang, "Projects & Tasks", "پروژه‌ها و کارها")) + `</h2>
              <span class="dash-pt-sub muted small">` + t(lang, "A clear overview of your projects and the work across them.", "نمای کلی از پروژه‌ها و کارهای میان آن‌ها.") + `</span>
            </span>
          </div>
          <div class="dash-pt-projects">
          <div class="row spread dash-projects-head dash-sec-head">
            <h3 class="dash-sec-title dash-sub-title">` + t(lang, "Projects", "پروژه‌ها") + `</h3>
            <a class="dash-sec-link" href="/projects.html">` + t(lang, "Go to projects", "رفتن به بخش پروژه‌ها") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
          </div>
          ` + checkinStrip + `
          <div class="stat-carousel" data-stat-carousel>
            <div class="stat-stage">
              <div class="stat-strip stat-boxes" data-stat-track role="group" aria-label="` + t(lang, "Projects by stage", "پروژه‌ها بر اساس مرحله") + `">
              ` + boxes + `
              </div>
            </div>
            <div class="stat-carousel-nav">
              <button type="button" class="stat-arrow" data-stat-prev aria-label="` + t(lang, "Previous stages", "مراحل قبلی") + `">` + icon("chevron-left") + `</button>
              <div class="stat-dots" data-stat-dots aria-hidden="true"></div>
              <span class="stat-range" data-stat-range></span>
              <button type="button" class="stat-arrow" data-stat-next aria-label="` + t(lang, "Next stages", "مراحل بعدی") + `">` + icon("chevron-right") + `</button>
            </div>
          </div>
          </div>
          <div class="dash-pt-divider" role="presentation"></div>
          <section class="dash-ov ov" id="ov-tasks" aria-labelledby="ov-tasks-h">
            <div class="row spread dash-projects-head dash-sec-head">
              <h3 id="ov-tasks-h" class="dash-sec-title dash-sub-title">` + t(lang, "Tasks", "کارها") + ` <span class="ov-open-total">` + openLabel + `</span></h3>
              <span class="dash-sec-actions">
                <!-- S184 (the layout audit, item 4): the card-level link — /tasks.html is
                     the overview's own destination page (S126 built it for exactly this
                     surface), so the head carries the same "Go to [page]" grammar as
                     every panel (the audit: "add one only if it has a destination
                     page" — it has one). -->
                <a class="dash-sec-link" href="/tasks.html">` + t(lang, "Go to tasks", "رفتن به کارها") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
                <button type="button" class="dash-collapse-btn" data-dash-collapse="ov-tasks" aria-label="` + t(lang, "Collapse section", "جمع کردن بخش") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>
              </span>
            </div>
            <div class="dash-proj-lower" role="group" aria-label="` + t(lang, "Tasks across all projects", "کارهای همهٔ پروژه‌ها") + `">
              ` + dashboardOverviewRowHTML(d.ov, d.ovRecent, lang) + `
            </div>
          </section>
          </div>
        </section>`
}

// dashNotebookSectionHTML is the notebook section (dashboard.ts:638): the
// widget inline — the same renderer the htmx re-renders answer.
func (reg *Registry) dashNotebookSectionHTML(ctx context.Context, user, lang string) string {
	notes := reg.qnWidgetNotes(ctx, user)
	titles := reg.qnAttachedTitles(ctx, user, notes)
	total := reg.qnCountNotes(ctx, user)
	fam := reg.notebookFamily(ctx, user)
	return notebookDashHTML(notes, lang, "note", titles, total, fam.prefs, fam.links, fam.visible)
}

// dashActivitySectionHTML is the activity section (dashboard.ts:641-668, byte-parity
// with the web fragment — the m11 difftest's own law).
// M43/H01 (D-212, the owner's v0.1.109 order: the activity section must be collapsed
// by default and only shown by its button): the M42 web arm shipped is-collapsed but
// the DESKTOP twin was never landed — the Go render emitted the bare section with NO
// toggle (the m11 dashboard-fragment difftest run RED at the open: live
// “activity-section is-collapsed” vs local “activity-section”). The twin joins the
// web's exact grammar: the section ships COLLAPSED BY DEFAULT (is-collapsed + the
// data-dash-collapse toggle inside the dash-sec-actions span + the honest
// aria-expanded=“false”); the island's app.js (initCollapseButtons) +
// dashboard-todo.css's section#dashboard-activity.is-collapsed rule already ride the
// desktop through board-bundle — these Go bytes complete the parity.
func dashActivitySectionHTML(d *dashFragData, lang string, now time.Time) string {
	return `<section class="activity-section is-collapsed" id="dashboard-activity">
          <!-- S183 (depth audit — L2/L3): the activity head joins every other section —
           inside its own panel card (header strip + hairline, the list as the body).
           M42/G06 (D-209, the owner's order): the section ships COLLAPSED BY DEFAULT —
           the feed stays server-rendered but HIDDEN (zero API bytes); it shows only on
           the explicit click of its own toggle (the house data-dash-collapse grammar),
           and the expanded state is SESSION-ONLY — never persisted, so every fresh
           load answers the owner's default. -->
          <div class="dash-activity-panel card">
          <div class="activity-head dash-sec-head">
            <h2 class="dash-sec-title">` + t(lang, "Recent activity", "فعالیت‌های اخیر") + `</h2>
            <span class="dash-sec-actions">
            <!-- S184 (the layout audit, item 4): the activity head's card-level link
                 joins the one "Go to [page]" grammar — the feed is the recently-updated
                 projects list, so its honest destination is the projects page (same
                 wording as the Projects card because it IS the same page; "View all"
                 retires to column-level vocabulary). -->
            <a class="dash-sec-link" href="/projects.html">` + t(lang, "Go to projects", "رفتن به بخش پروژه‌ها") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
            <button type="button" class="dash-collapse-btn" data-dash-collapse="dashboard-activity" aria-expanded="false" aria-label="` + t(lang, "Collapse section", "جمع کردن بخش") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>
            </span>
          </div>
          <ul class="activity">` + dashActivity(d.recent, lang, now) + `</ul>
          </div>
        </section>`
}

// dashVaultBannerHTML is the S59 vault banner (dashboard.ts:692-712): the
// adoption nudge for an account with zero vault notes.
func dashVaultBannerHTML(lang string) string {
	return `<section class="dash-vault-banner card" data-vault-banner role="region" aria-label="` + t(lang, "Notes Vault introduction", "معرفی گاوصندوق یادداشت‌ها") + `">
            <!-- S181 (opening block 3 — the nudges speak ONE quiet register): the
                 banner joins the stale-row grammar — a semantic 4px lead bar + a
                 light tint + a small bold flag + the quiet glyph language (the
                 resume chip icons' tinted tile, not a solid CTA badge). The solid
                 teal tile / the 30% accent border / the uppercase link label / the
                 fs-lg title / the .btn CTA all retire: an introduction nudge is the
                 same kind of thing as "Untouched for 2+ weeks", only in the accent
                 register instead of the warn one. -->
            <div class="dash-vault-glyph" aria-hidden="true">` + icon("pencil") + `</div>
            <div class="dash-vault-body">
              <span class="dash-vault-label">` + t(lang, "New", "تازه") + `</span>
              <strong class="dash-vault-title">` + t(lang, "The Notes Vault", "گاوصندوق یادداشت‌ها") + `</strong>
              <p class="dash-vault-copy">` + t(lang, "A home for the notes you want to keep — knowledge, reference, curated lists. Folders, tags, star, and full-text search.", "خانهٔ یادداشت‌هایی که می‌خواهی نگه داری — دانش، مراجع، فهرست‌های منتخب. پوشه‌ها، برچسب‌ها، ستاره و جست‌وجوی کامل متن.") + `</p>
              <a class="dash-vault-cta small" href="/notes.html?new=1">` + t(lang, "Create your first note", "نخستین یادداشتت را بساز") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
            </div>
            <button type="button" class="dash-vault-dismiss" data-vault-dismiss aria-label="` + t(lang, "Dismiss", "بستن") + `">` + icon("x") + `</button>
            <script>(function(){var K='hibana-vault-banner-dismissed',e=document.querySelector('[data-vault-banner]');if(!e)return;try{if(localStorage.getItem(K)==='1'){e.remove();return}}catch(x){}var b=e.querySelector('[data-vault-dismiss]');if(b)b.addEventListener('click',function(){try{localStorage.setItem(K,'1')}catch(x){}e.remove()})})()</` + "script" + `>
          </section>`
}
