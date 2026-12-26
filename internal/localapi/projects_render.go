package localapi

// projects_render.go — M9b (the M11 round's projects half): the projects
// page's own FRAGMENT renderers, ported byte-exact from
// src/routes/projects/helpers.ts (the S19/S24 discipline — the parity
// source is always the repo's own file; TestM11DifferentialDashboard-
// Fragment's projects arms prove the bytes against the real localnode).
//
// Parity sources (helpers.ts @ the pin dae2fc6):
//   - bugBubbleHtml + signalsHtml +
//     backlogMetaHtml + tagsChips    helpers.ts:154-200
//   - cardHtml                       helpers.ts:202-232
//   - listFragment (+ the five views' empty states)  helpers.ts:233-355
//   - glanceStrip                    helpers.ts:357-382
//   - staleBannerHtml + staleEmptyHtml helpers.ts:1016-1037
//   - progressBucket                 helpers.ts:1005-1008
//   - loadProjectSignals             helpers.ts:103-141 (the dev_tasks arm
//     only — backlog/hurdles the honest zeros, the M9b decision)
//   - loadProjectProgress            helpers.ts:965-990 (the override + the
//     dev_tasks arms; the hurdles arm the honest zero)
//   - PROJECT_STAGES                  types.ts (the kanban column order)

import (
	"database/sql"
	"strconv"
	"strings"
	"time"
)

// timeNow is the now-injection the render family takes (the live callers
// pass time.Now; the battery pins it).
type timeNow func() time.Time

// projStages is PROJECT_STAGES (types.ts): the five working stages in the
// board-column order (spark stays a projects-page concept only).
var projStages = []string{"planning", "queued", "developing", "awaiting_dev", "operational"}

// projStagesAll is PROJECT_STAGES_ALL (types.ts, S08/F4): the five working
// stages + the archived stage LAST — the glance strip's SIX boxes (the
// projects-page twin of the dashboard's 6th carousel box, the owner's
// "both surfaces" answer). The kanban view's columns keep projStages (the
// web's helpers.ts:317 cols = PROJECT_STAGES) — the six-box list is the
// glance family's own.
var projStagesAll = []string{"planning", "queued", "developing", "awaiting_dev", "operational", "archived"}

// projSignals is loadProjectSignals' row (helpers.ts:103): the mirrored
// dev_tasks arms + the honest zeros for the unmirrored pair.
type projSignals struct {
	Bugs           int
	Ideas          int
	Backlog        int
	Hurdles        int
	BacklogUpdated string // "" = null
}

// loadProjectSignalsLocal — helpers.ts:103-141 over the MIRROR — the M16
// FLIP (decision 145's recorded revisit, "the zeros then close"): the
// dev_tasks bugs/ideas arms verbatim + the backlog_docs + hurdles arms REAL
// since the v10 mirror (the web's own batched arms' exact queries).
func (reg *Registry) loadProjectSignalsLocal(user string, ids []string) map[string]*projSignals {
	m := map[string]*projSignals{}
	if len(ids) == 0 {
		return m
	}
	for _, id := range ids {
		m[id] = &projSignals{}
	}
	ph := placeholders(len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := reg.store.DB().Query(
		`SELECT project_id, status, COUNT(*) AS n FROM dev_tasks
     WHERE project_id IN (`+ph+`) AND status IN ('bug','idea') GROUP BY project_id, status`, args...)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var pid, st string
			var n int
			if err := rows.Scan(&pid, &st, &n); err == nil {
				if s := m[pid]; s != nil {
					if st == "bug" {
						s.Bugs = n
					} else if st == "idea" {
						s.Ideas = n
					}
				}
			}
		}
		rows.Close()
	}
	// backlog_docs: count + MAX(updated_at) per project (helpers.ts:122-128).
	if rows, err := reg.store.DB().Query(
		`SELECT project_id, COUNT(*) AS n, MAX(updated_at) AS latest FROM backlog_docs WHERE project_id IN (`+ph+`) GROUP BY project_id`, args...); err == nil {
		for rows.Next() {
			var pid string
			var n int
			var latest sql.NullString
			if err := rows.Scan(&pid, &n, &latest); err == nil {
				if s := m[pid]; s != nil {
					s.Backlog = n
					if latest.Valid {
						s.BacklogUpdated = latest.String
					}
				}
			}
		}
		rows.Close()
	}
	// hurdles: open (unsolved) count per project (helpers.ts:130-136).
	if rows, err := reg.store.DB().Query(
		`SELECT project_id, COUNT(*) AS n FROM hurdles WHERE project_id IN (`+ph+`) AND status = 'open' GROUP BY project_id`, args...); err == nil {
		for rows.Next() {
			var pid string
			var n int
			if err := rows.Scan(&pid, &n); err == nil {
				if s := m[pid]; s != nil {
					s.Hurdles = n
				}
			}
		}
		rows.Close()
	}
	return m
}

// loadProjectProgressLocal — helpers.ts:965-990 over the MIRROR: the
// manual override + the dev_tasks ratio arms verbatim; the hurdles arm
// the honest zero (unmirrored — the recorded decline).
func (reg *Registry) loadProjectProgressLocal(projects []projectWire) map[string]int {
	m := map[string]int{}
	if len(projects) == 0 {
		return m
	}
	ids := make([]string, 0, len(projects))
	for _, p := range projects {
		ids = append(ids, p.ID)
	}
	ph := placeholders(len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	devMap := map[string][2]int{}
	if rows, err := reg.store.DB().Query(
		`SELECT project_id, COUNT(*) AS total, SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END) AS done FROM dev_tasks WHERE project_id IN (`+ph+`) GROUP BY project_id`, args...); err == nil {
		for rows.Next() {
			var pid string
			var total, done int
			if err := rows.Scan(&pid, &total, &done); err == nil {
				devMap[pid] = [2]int{total, done}
			}
		}
		rows.Close()
	}
	hurdleMap := map[string][2]int{}
	if rows, err := reg.store.DB().Query(
		`SELECT project_id, COUNT(*) AS total, SUM(CASE WHEN status = 'solved' THEN 1 ELSE 0 END) AS done FROM hurdles WHERE project_id IN (`+ph+`) GROUP BY project_id`, args...); err == nil {
		for rows.Next() {
			var pid string
			var total, done int
			if err := rows.Scan(&pid, &total, &done); err == nil {
				hurdleMap[pid] = [2]int{total, done}
			}
		}
		rows.Close()
	}
	for _, p := range projects {
		if p.ProgressPercent != nil {
			m[p.ID] = int(*p.ProgressPercent)
			continue
		}
		if dev, has := devMap[p.ID]; has && dev[0] > 0 {
			m[p.ID] = (dev[1] * 100) / dev[0] // Math.round((done/total)*100)
			continue
		}
		// The hurdles arm — the M16 FLIP (helpers.ts:972-976's own fallback,
		// real since the v10 mirror; the M11-era honest zero closes).
		if h, has := hurdleMap[p.ID]; has && h[0] > 0 {
			m[p.ID] = (h[1] * 100) / h[0]
			continue
		}
		m[p.ID] = 0
	}
	return m
}

// projBugBubble is bugBubbleHtml (helpers.ts:154-160).
func projBugBubble(s *projSignals, lang string) string {
	if s == nil || s.Bugs == 0 {
		return ""
	}
	noun := "bugs"
	if s.Bugs == 1 {
		noun = "bug"
	}
	title := t(lang, num10(lang, s.Bugs)+" open "+noun, num10(lang, s.Bugs)+" باگ باز")
	return `<span class="bug-bubble" title="` + title + `" aria-label="` + title + `">` + iconCls("bug", "icon") + num10(lang, s.Bugs) + `</span>`
}

// projSignalsHTML is signalsHtml (helpers.ts:163-172): the lighter chips
// (ideas, backlog, hurdles) — only non-zero arms render (the honest zeros
// render nothing, the web's own shape on an unsynced store).
func projSignalsHTML(s *projSignals, lang string) string {
	if s == nil {
		return ""
	}
	chips := ""
	if s.Ideas > 0 {
		noun := "ideas"
		if s.Ideas == 1 {
			noun = "idea"
		}
		chips += `<span class="sig-chip sig-ideas" title="` + t(lang, num10(lang, s.Ideas)+" "+noun, num10(lang, s.Ideas)+" ایده") + `">` + iconCls("idea", "icon") + num10(lang, s.Ideas) + `</span>`
	}
	if s.Backlog > 0 {
		chips += `<span class="sig-chip sig-backlog" title="` + t(lang, "Has plans", "برنامه دارد") + `">` + iconCls("list-check", "icon") + num10(lang, s.Backlog) + `</span>`
	}
	if s.Hurdles > 0 {
		noun := "hurdles"
		if s.Hurdles == 1 {
			noun = "hurdle"
		}
		chips += `<span class="sig-chip sig-hurdles" title="` + t(lang, num10(lang, s.Hurdles)+" open "+noun, num10(lang, s.Hurdles)+" مانده باز") + `">` + iconCls("alert", "icon") + num10(lang, s.Hurdles) + `</span>`
	}
	if chips == "" {
		return ""
	}
	return `<span class="project-signals">` + chips + `</span>`
}

// projBacklogMeta is backlogMetaHtml (helpers.ts:174-178).
func projBacklogMeta(s *projSignals, lang string, nowTime timeNow) string {
	if s == nil || s.BacklogUpdated == "" {
		return ""
	}
	label := t(lang, "Backlog", "برنامه")
	return `<span class="backlog-meta muted small" title="` + s.BacklogUpdated + `">` + label + `: ` + sparkTimeAgoAt(s.BacklogUpdated, nowTime(), lang) + `</span>`
}

// projTagsChips is tagsChips (helpers.ts:189-192): every chip renders the
// same neutral grey.
func projTagsChips(tags []tagWire) string {
	var b strings.Builder
	for _, tg := range tags {
		b.WriteString(`<span class="chip pd-tag-chip">` + esc(tg.Name) + `</span>`)
	}
	return b.String()
}

// projCardHTML is cardHtml (helpers.ts:202-232): the wireframe card — the
// same field set in the same order regardless of data (the height
// normalizer's own law).
func projCardHTML(p *projectWire, tags []tagWire, lang string, s *projSignals, nowTime timeNow) string {
	updated := strings.ReplaceAll(t(lang, "Updated {t}", "به‌روزرسانی {t}"), "{t}", sparkTimeAgoAt(p.UpdatedAt, nowTime(), lang))
	sigs := projSignalsHTML(s, lang)
	bugBubble := projBugBubble(s, lang)
	blMeta := projBacklogMeta(s, lang, nowTime)
	descHTML := `<p class="muted small pc-desc pc-desc-empty" aria-hidden="true">&nbsp;</p>`
	if p.Description != "" {
		descHTML = `<p class="muted small clip-2 pc-desc">` + esc(p.Description) + `</p>`
	}
	metaHTML := `<div class="pc-meta-row pc-meta-empty" aria-hidden="true">&nbsp;</div>`
	if blMeta != "" {
		metaHTML = `<div class="pc-meta-row">` + blMeta + `</div>`
	}
	return `<article class="card project-card pc-wire pc-plain" id="project-` + p.ID + `" draggable="true" data-project-id="` + p.ID + `" data-status="` + p.Status + `">
    <div class="row title-meta spread pc-head">
      <span class="muted small pc-updated">` + updated + `</span>
      ` + statusBadge(p.Status, lang) + `
    </div>
    <div class="row spread pc-title-row">
      <span class="pc-title-wrap"><a href="/project.html?id=` + p.ID + `" class="project-title pc-title" data-magic data-magic-save="/api/projects/` + p.ID + `" data-magic-field="title">` + esc(p.Title) + `</a>` + bugBubble + `</span>
      ` + sigs + `
    </div>
    ` + descHTML + `
    ` + metaHTML + `
  </article>`
}

// projEmptyFiltered is listFragment's empty states (helpers.ts:240-322) —
// the honest MISS descriptions (the search/tag/stage-aware vocabulary).
func projEmptyFiltered(statusFilter, emptyQ, emptyTagName, lang string) string {
	if emptyQ != "" {
		return `<div class="empty-state empty pg-filter-empty">
        <span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/></svg></span>
        <p class="empty-state-title">` + t(lang, "No matches", "نتیجه‌ای پیدا نشد") + `</p>
        <p class="empty-state-text">` + t(lang, "Nothing matches your search — try another word, or clear the filters to see everything.", "چیزی با جست‌وجوی تو مطابقت ندارد — واژهٔ دیگری را امتحان کن، یا فیلترها را پاک کن تا همه را ببینی.") + `</p>
        <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "Clear filters", "پاک‌کردن فیلترها") + `</a>
      </div>`
	}
	if emptyTagName != "" {
		return `<div class="empty-state empty pg-filter-empty">
        <span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/></svg></span>
        <p class="empty-state-title">` + t(lang, "No projects with this label", "پروژه‌ای با این برچسب نیست") + `</p>
        <p class="empty-state-text">` + t(lang, "Nothing carries this label right now — clear the filters to see everything.", "الان چیزی این برچسب را ندارد — فیلترها را پاک کن تا همه را ببینی.") + `</p>
        <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "Clear filters", "پاک‌کردن فیلترها") + `</a>
      </div>`
	}
	if statusFilter == "awaiting_dev" {
		return `<div class="empty-state empty">
        <span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z"/><path d="M12 11v4M10 13h4"/></svg></span>
        <p class="empty-state-title">` + t(lang, "Nothing on hold right now", "هیچ پروژه‌ای متوقف نیست") + `</p>
        <p class="empty-state-text">` + t(lang, "Projects paused mid-work live here. Ideas parked for the foreseeable future live under Archive instead.", "پروژه‌هایی که وسط کار متوقف شده‌اند اینجا هستند. ایده‌هایی که برای آیندهٔ نامشخص کنار گذاشته‌ای در «آرشیو» می‌مانند.") + `</p>
        <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "Go to projects", "رفتن به پروژه‌ها") + `</a>
      </div>`
	}
	if statusFilter != "" && statusFilter != "spark" {
		stageLabel := statusLabel(statusFilter, lang)
		return `<div class="empty-state empty">
        <span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z"/><path d="M12 11v4M10 13h4"/></svg></span>
        <p class="empty-state-title">` + t(lang, "Nothing at this stage yet", "هنوز در این مرحله چیزی نیست") + `</p>
        <p class="empty-state-text">` +
			strings.ReplaceAll(t(lang, "No projects in “"+stageLabel+"” right now. Move one here from its page, or browse all.", "هیچ پروژه‌ای در «"+stageLabel+"» نیست. یکی را از صفحه‌اش اینجا بیاور، یا همه را ببین."), stageLabel, stageLabel) + `</p>
        <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "See all projects", "همهٔ پروژه‌ها") + `</a>
      </div>`
	}
	return `<div class="empty-state empty">
      <span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z"/><path d="M12 11v4M10 13h4"/></svg></span>
      <p class="empty-state-title">` + t(lang, "No projects yet", "هنوز پروژه‌ای نیست") + `</p>
      <p class="empty-state-text">` + t(lang, "Capture your first idea with the ＋ button above — it stays safe here until you’re ready to build.", "اولین ایده‌ات را با دکمه ＋ بالا ثبت کن — اینجا امن می‌ماند تا وقتی برای ساختن آماده باشی.") + `</p>
      <button type="button" class="empty-state-cta btn" data-quickadd-open>` + iconCls("idea", "icon") + ` ` + t(lang, "New idea", "ایدهٔ جدید") + `</button>
    </div>`
}

// projListFragment is listFragment (helpers.ts:233-355): the five views —
// list (the table), sticky (the corkboard), kanban (the stage columns with
// the progress strips), cards (the default grid of wireframe cards).
func projListFragment(projects []projectWire, tagsByProject map[string][]tagWire, view, lang string, sig map[string]*projSignals, statusFilter string, progress map[string]int, emptyQ, emptyTagName string, nowTime timeNow) string {
	if len(projects) == 0 {
		return projEmptyFiltered(statusFilter, emptyQ, emptyTagName, lang)
	}
	switch view {
	case "list":
		var b strings.Builder
		b.WriteString(`<table class="projects-table"><thead><tr><th>` + t(lang, "Title", "عنوان") + `</th><th>` + t(lang, "Status", "وضعیت") + `</th><th>` + t(lang, "Tags", "برچسب‌ها") + `</th><th>` + t(lang, "Updated", "به‌روزرسانی") + `</th><th>` + t(lang, "Signals", "سیگنال‌ها") + `</th></tr></thead>
      <tbody>`)
		for _, p := range projects {
			tags := tagsByProject[p.ID]
			if tags == nil {
				tags = []tagWire{}
			}
			s := sig[p.ID]
			sigChips := projSignalsHTML(s, lang)
			bugBubble := projBugBubble(s, lang)
			blMeta := projBacklogMeta(s, lang, nowTime)
			blTail := ""
			if blMeta != "" {
				blTail = `<br>` + blMeta
			}
			sigCell := `<span class="muted small">—</span>`
			if sigChips != "" {
				sigCell = sigChips
			}
			b.WriteString(`<tr id="project-` + p.ID + `" draggable="true" data-project-id="` + p.ID + `" data-status="` + p.Status + `">
            <td><a href="/project.html?id=` + p.ID + `">` + esc(p.Title) + `</a>` + bugBubble + `</td>
            <td>` + statusBadge(p.Status, lang) + `</td>
            <td>` + projTagsChips(tags) + `</td>
            <td class="muted small">` + sparkTimeAgoAt(p.UpdatedAt, nowTime(), lang) + blTail + `</td>
            <td class="signals-cell">` + sigCell + `</td>
          </tr>`)
		}
		b.WriteString(`</tbody></table>`)
		return b.String()
	case "sticky":
		var b strings.Builder
		b.WriteString(`<div class="sticky-board">`)
		for _, p := range projects {
			desc := ""
			if p.Description != "" {
				// slice(0, 80) — the UTF-16 clamp: a shorter description
				// rides whole (the JS slice's own law).
				cut := 80
				if l := utf16Len(p.Description); l < cut {
					cut = l
				}
				desc = `<span class="muted small">` + esc(utf16Slice(p.Description, 0, cut)) + `…</span>`
			}
			b.WriteString(`<article class="sticky-note" draggable="true" data-project-id="` + p.ID + `" data-nav-url="/project.html?id=` + p.ID + `">
        <strong>` + esc(p.Title) + `</strong>
        ` + desc + `
      </article>`)
		}
		if len(projects) == 0 {
			b.WriteString(`<div class="empty">` + t(lang, "No projects here yet.", "هنوز هیچ پروژه‌ای نیست.") + `</div>`)
		}
		b.WriteString(`</div>`)
		return b.String()
	case "kanban":
		var b strings.Builder
		b.WriteString(`<div class="kanban">`)
		for _, st := range projStages {
			var inCol []projectWire
			for _, p := range projects {
				if p.Status == st {
					inCol = append(inCol, p)
				}
			}
			cards := ""
			for _, p := range inCol {
				s := sig[p.ID]
				sigs := projSignalsHTML(s, lang)
				bugBubble := projBugBubble(s, lang)
				blMeta := projBacklogMeta(s, lang, nowTime)
				blSep := ""
				if blMeta != "" {
					blSep = ` · `
				}
				pct := 0
				if v, has := progress[p.ID]; has {
					pct = v
				}
				cards += `<div class="card kanban-card" draggable="true" data-project-id="` + p.ID + `" data-status="` + st + `" data-nav-url="/project.html?id=` + p.ID + `">
          <div class="row spread"><strong>` + esc(p.Title) + `</strong>` + bugBubble + `</div>
          ` + sigs + `
          <div class="muted small">` + sparkTimeAgoAt(p.UpdatedAt, nowTime(), lang) + blSep + blMeta + `</div>
          <div class="kanban-progress ` + projProgressBucket(pct) + `" role="progressbar" aria-valuenow="` + itoa(pct) + `" aria-valuemin="0" aria-valuemax="100" aria-label="` + esc(t(lang, "Progress", "پیشرفت")) + `"><span style="inline-size:` + itoa(pct) + `%"></span></div>
        </div>`
			}
			if cards == "" {
				cards = `<div class="kanban-empty">` + t(lang, "Drop here", "اینجا رها کن") + `</div>`
			}
			b.WriteString(`<div class="kanban-col" data-status="` + st + `">
        <h4 class="kanban-col-head"><span class="kanban-dot" data-status="` + st + `" aria-hidden="true"></span><span class="kanban-col-label">` + statusLabel(st, lang) + `</span><b class="board-count">` + num10(lang, len(inCol)) + `</b></h4>
        ` + cards + `
      </div>`)
		}
		b.WriteString(`</div>`)
		return b.String()
	}
	// cards (the default): the wireframe card grid.
	var b strings.Builder
	b.WriteString(`<div class="card-grid">`)
	for _, p := range projects {
		tags := tagsByProject[p.ID]
		if tags == nil {
			tags = []tagWire{}
		}
		b.WriteString(projCardHTML(&p, tags, lang, sig[p.ID], nowTime))
	}
	b.WriteString(`</div>`)
	return b.String()
}

// projGlanceStrip is glanceStrip (helpers.ts:357-382): the stage boxes
// with the live counts (the data-nav-local in-place filter law, S44).
// S08/F4: the SIXTH box — Archived, after Operational, the projects-page
// twin of the dashboard's 6th carousel box; same tap target, same count
// pill, same .is-empty empty-stage behavior (no new grammar), and its
// click lands on the generic ?status=archived&view=cards flow the page
// already serves.
func projGlanceStrip(counts map[string]int64, activeStatus string, lang string, asMain bool) string {
	anyNonEmpty := false
	for _, s := range projStagesAll {
		if counts[s] > 0 {
			anyNonEmpty = true
		}
	}
	boxes := ""
	for _, s := range projStagesAll {
		isActive := activeStatus == s
		isEmpty := anyNonEmpty && counts[s] == 0
		cls := "pglance-box"
		if isActive {
			cls += " is-active"
		}
		if isEmpty {
			cls += " is-empty"
		}
		nTitle := strings.ReplaceAll(t(lang, "{n} projects", "{n} پروژه"), "{n}", itoa(int(counts[s])))
		boxes += `<a class="` + cls + `" href="/projects.html?status=` + s + `&view=cards" data-pglance="` + s + `" data-nav-local title="` + esc(statusLabel(s, lang)) + `">
      <span class="pglance-icon" aria-hidden="true">` + icon(statusIcon(s)) + `</span>
      <span class="pglance-count" title="` + esc(nTitle) + `">` + num10(lang, int(counts[s])) + `</span>
      <span class="pglance-label">` + statusLabel(s, lang) + `</span>
    </a>`
	}
	gridCls := ""
	if asMain {
		gridCls = " pglance-grid"
	}
	return `<div class="pglance` + gridCls + `" role="group" aria-label="` + t(lang, "Projects by type", "پروژه‌ها بر اساس نوع") + `">` + boxes + `</div>`
}

// projStaleBanner is staleBannerHtml (helpers.ts:1016+): the full stale
// view's own banner.
func projStaleBanner(count int, lang string) string {
	n := num10(lang, count)
	return `<div class="dash-stale-row pg-stale-banner" role="status">
    <span class="dash-stale-flag">` + iconCls("clock", "icon") + ` ` + t(lang, "Untouched for 2+ weeks", "دو هفته بدون تغییر") + `</span>
    <span class="pg-stale-count">` + strings.ReplaceAll(t(lang, "{n} projects · oldest first", "{n} پروژه · قدیمی‌ترین اول"), "{n}", n) + `</span>
    <button type="button" class="pg-stale-clear" data-stale-clear title="` + esc(t(lang, "Leave this view — back to all projects", "ترک این نما — بازگشت به همهٔ پروژه‌ها")) + `">
      ` + iconCls("x", "icon") + ` ` + t(lang, "Show all projects", "همهٔ پروژه‌ها") + `
    </button>
  </div>`
}

// projStaleEmpty is staleEmptyHtml (helpers.ts:1030+): the honest empty —
// the absence of stale work is itself information worth saying out loud.
func projStaleEmpty(lang string) string {
	return `<div class="empty-state empty pg-stale-empty">
    <span class="empty-state-icon" aria-hidden="true">` + icon("clock") + `</span>
    <p class="empty-state-title">` + t(lang, "Nothing is hanging", "هیچ چیزی معلق نمانده") + `</p>
    <p class="empty-state-text">` + t(lang, "Every project in motion was touched within the last two weeks. Whatever you leave hanging shows up here — and on the dashboard.", "هر پروژهٔ در جریان طی دو هفتهٔ گذشته دست‌کاری شده. هرچه رها کنی اینجا — و روی پیشخوان — دیده می‌شود.") + `</p>
    <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "See all projects", "همهٔ پروژه‌ها") + `</a>
  </div>`
}

// itoa renders an int the JS String(n) way.
func itoa(n int) string { return strconv.Itoa(n) }

// projProgressBucket is progressBucket (helpers.ts:1005-1008): the kanban
// strip's bucket class — the timeline badges' own thresholds.
func projProgressBucket(pct int) string {
	switch {
	case pct >= 100:
		return "is-done"
	case pct >= 75:
		return "is-high"
	case pct >= 50:
		return "is-mid"
	case pct >= 25:
		return "is-low"
	default:
		return "is-zero"
	}
}
