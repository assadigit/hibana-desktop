package localapi

// detail_fragment.go — M22b (the mirror-v12 round's desktop half, part 2:
// THE PAGE EMBED): the detail GET's HTMX ARM — the server-side detailHtml
// render the project page's whole #project-body rides
// (project.html:45 hx-get="/api/projects/__ID__" hx-trigger="load" — the
// page's own boot substitutes the id from the query, S75).
//
// The parity source: src/routes/projects/index.ts:758 (the GET arm — the
// spark HX-Redirect hand-off + etag(c.html(detailHtml(p, d, lang)))) +
// src/routes/projects/detail-helpers.ts:111 (the render, every helper
// ported byte-exact — detail_card.go holds the card family, detail_render.go
// the primitives).
//
// THE LAW (the round's heaviest piece): the fragment battery compares the
// live server's fragment with the local arm's BYTE FOR BYTE over a world
// that exercises every family (the M11 fragment law) — the time-dependent
// pieces (timeAgo's coarse buckets, the 48h/7d thresholds, the elapsed-ratio
// percent) are computed at each render's own now, exactly the server's own
// behavior; the battery's two renders land in the same coarse bucket.
//
// The htmx arms of the LINKS family + the note POST ride with this file's
// lookup change (detail.go's two lookups stop declining HX-Request); the
// hurdles/backlog/logo families ride their own files this round.

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// serveDetailFragment is GET /api/projects/:id's htmx arm (index.ts:758):
// the spark hand-off (HX-Redirect → the lean page, empty body) or the
// detailHtml fragment.
func (reg *Registry) serveDetailFragment(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()

	// getOwnedProject (index.ts:758): user-scoped + live; unknown, foreign
	// and trashed are all simply not found.
	var p detailProject
	var status string
	err = db.QueryRowContext(ctx,
		`SELECT id, user_id, title, description, type, status, sort_order, latest_note,
		        progress_percent, archived_state, client_name, due_date, reminders_enabled,
		        folder_id, logo_path, created_at, updated_at, deleted_at, pinned_at, cover_shot_id
		 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		projectID, user).
		Scan(&p.ID, &p.UserID, &p.Title, &p.Description, &p.Type, &status, &p.SortOrder, &p.LatestNote,
			&p.ProgressPercent, &p.ArchivedState, &p.ClientName, &p.DueDate, &p.RemindersEnabled,
			&p.FolderID, &p.LogoPath, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt, &p.PinnedAt, &p.CoverShotID)
	if err == sql.ErrNoRows {
		notFound(w)
		return
	}
	if err != nil {
		http.Error(w, "localapi: detail fragment project", http.StatusInternalServerError)
		return
	}
	p.Status = status
	p.Tags = []tagWire{}

	// S161 (spec #6): a spark's HX detail request hands off to the LEAN page.
	if p.Status == "spark" {
		w.Header().Set("HX-Redirect", "/spark.html?id="+p.ID)
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := loadDetailFold(ctx, db, user, projectID, &p); err != nil {
		http.Error(w, "localapi: detail fragment fold", http.StatusInternalServerError)
		return
	}
	lang := reg.meLang(ctx)
	body := detailHTML(&p, lang, time.Now())
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// detailCols is the board's five columns (detail-helpers.ts:213 COLS).
var detailCols = [5]struct{ Key, En, Fa string }{
	{"idea", "New Ideas", "ایده‌های جدید"},
	{"bug", "Problems", "مشکلات"},
	{"planned", "Plans", "برنامه‌ها"},
	{"in_progress", "In Progress", "در حال انجام"},
	{"done", "Done", "انجام‌شده"},
}

// detailHTML is detail-helpers.ts:111 detailHtml — the whole fragment,
// byte-exact with the server's render.
func detailHTML(p *detailProject, lang string, now time.Time) string {
	c := &detailRenderCtx{
		lang:         lang,
		now:          now,
		tagsByTask:   map[string][]taskTagWire{},
		sprintByID:   map[string]*sprintWire{},
		catByID:      map[string]*categoryWire{},
		pinsByTask:   map[string]int{},
		taskByID:     map[string]*detailTaskWire{},
		depBlockedBy: map[string][]string{},
		depBlocksIds: map[string][]string{},
		depStatusBy:  map[string]string{},
	}

	// The progress model (S30): dev tasks drive it once they exist, before
	// that the hurdle formula.
	doneTasks := 0
	for i := range p.DevTasks {
		if p.DevTasks[i].Status == "done" {
			doneTasks++
		}
	}
	pct := 0
	if len(p.DevTasks) > 0 {
		pct = int(mathFloor(float64(doneTasks) / float64(len(p.DevTasks)) * 100))
	} else {
		pct = projectProgressPct(p)
	}

	// The links tab's list (the detail page's OWN shape — the aria-label +
	// the div empty state differ from core/links.ts's fragment).
	linksList := ""
	for _, l := range p.Links {
		linksList += `<li class="row spread">
        <a href="` + esc(l.URL) + `" target="_blank" rel="noopener">` + esc(l.Label) + `</a>
        <button class="ghost danger" hx-delete="/api/links/` + l.ID + `" hx-target="#links" hx-swap="innerHTML" aria-label="` + t(lang, "Delete link", "حذف پیوند") + `">` + icon("x") + `</button>
      </li>`
	}
	if linksList == "" {
		linksList = `<div class="empty-state empty"><span class="empty-state-icon" aria-hidden="true">` + icon("link") + `</span><p class="empty-state-title">` + t(lang, "No links yet", "هنوز پیوندی نیست") + `</p><p class="empty-state-text">` + t(lang, "Add the repo, the live site, or any reference — keep them one click away.", "ریپو، سایت زنده یا هر مرجع را اضافه کن — یک کلیک دور.") + `</p></div>`
	}

	// The shots grid's pinned-task map + the per-task pin counts (S39).
	for i := range p.DevTasks {
		c.taskByID[p.DevTasks[i].ID] = &p.DevTasks[i]
	}
	shotTasks := map[string]shotTaskRef{}
	for i := range p.Screenshots {
		s := &p.Screenshots[i]
		if s.TaskID == nil {
			continue
		}
		if task, ok := c.taskByID[*s.TaskID]; ok {
			shotTasks[task.ID] = shotTaskRef{Title: task.Title, Status: task.Status}
		}
		c.pinsByTask[*s.TaskID]++
	}
	shots := shotsGridHTML(p.Screenshots, lang, shotTasks)

	// The activity feed (the 20-row history).
	historyList := ""
	for _, h := range p.History {
		actorChip := ""
		if h.Actor != nil {
			actorChip = c.agentChip(*h.Actor)
		}
		historyList += `<li><span class="muted small">` + sparkTimeAgoAt(h.CreatedAt, now, lang) + `</span> — ` + esc(h.Note) + actorChip + `</li>`
	}
	if historyList == "" {
		historyList = `<li class="muted">` + t(lang, "Nothing logged yet.", "هنوز چیزی ثبت نشده.") + `</li>`
	}

	// The related quick notes.
	relatedNotes := ""
	for _, n := range p.Notes {
		doneCls := ""
		if n.Done == 1 {
			doneCls = " related-note-done"
		}
		noteIcon := iconCls("link", "icon")
		if n.Kind == "list" {
			noteIcon = iconCls("check", "icon")
		}
		trail := `<span class="muted small">` + sparkTimeAgoAt(n.UpdatedAt, now, lang) + `</span>`
		if n.Done == 1 {
			trail = `<span class="small muted related-note-check">` + icon("check") + `</span>`
		}
		relatedNotes += `<li class="row spread` + doneCls + `">
        <a class="related-note" href="/dashboard.html">` + noteIcon + esc(relatedNoteLabel(n, lang)) + `</a>
        ` + trail + `
      </li>`
	}
	if relatedNotes == "" {
		relatedNotes = `<li class="muted">` + t(lang, "No related notes yet — attach one from the Quick Notebook.", "هنوز یادداشت مرتبطی نیست — از یادداشت سریع وصلش کن.") + `</li>`
	}

	// The problems tab (the bug dev-tasks).
	problemsList := ""
	for i := range p.DevTasks {
		task := &p.DevTasks[i]
		if task.Status != "bug" {
			continue
		}
		pinBtn := ""
		if n, has := c.pinsByTask[task.ID]; has {
			_ = n
			pinBtn = c.pinBadgeHTML(task.ID, "Pinned pictures — note + proof stuck to this problem", "تصاویر سنجاق‌شده — یادداشت + مدرکِ سنجاق‌شده به این مشکل")
		}
		problemsList += `<li class="hurdle" data-problem="` + task.ID + `">
        <button type="button" class="ghost toggle" data-problem-solve="` + task.ID + `" aria-label="` + t(lang, "Mark solved", "حل‌شده علامت بزن") + `" title="` + t(lang, "Solved — moves to Done", "حل شد — می‌رود به انجام‌شده") + `">` + icon("check") + `</button>
        <span class="hurdle-text">` + esc(task.Title) + `</span>
        ` + pinBtn + `
        <button type="button" class="ghost hurdle-edit" data-problem-edit="` + task.ID + `" aria-label="` + t(lang, "Edit problem", "ویرایش مشکل") + `" title="` + t(lang, "Edit problem", "ویرایش مشکل") + `">` + icon("pencil") + `</button>
        <button type="button" class="ghost danger" data-problem-del="` + task.ID + `" aria-label="` + t(lang, "Delete problem", "حذف مشکل") + `">` + icon("x") + `</button>
      </li>`
	}

	// The backlog tab's event labels + docs + history feed.
	blDocs := ""
	for _, doc := range p.Backlog.Docs {
		blDocs += `<article class="bl-doc" data-bl-doc="` + doc.ID + `">
        <div class="row spread bl-doc-head">
          <strong class="bl-doc-title">` + esc(doc.Title) + `</strong>
          <span class="muted small">` + t(lang, "updated", "ویرایش‌شده") + ` ` + sparkTimeAgoAt(doc.UpdatedAt, now, lang) + `</span>
        </div>
        <div class="bl-doc-body">` + esc(doc.Content) + `</div>
        <div class="row bl-doc-actions">
          <button type="button" class="ghost small" data-bl-edit="` + doc.ID + `">` + icon("pencil") + ` ` + t(lang, "Edit", "ویرایش") + `</button>
          <button type="button" class="ghost danger small" data-bl-del="` + doc.ID + `">` + icon("trash") + ` ` + t(lang, "Delete", "حذف") + `</button>
        </div>
      </article>`
	}
	if blDocs == "" {
		blDocs = `<p class="muted bl-docs-empty">` + t(lang, "No plan documents yet — write the first full plan here.", "هنوز سندی نیست — اولین برنامهٔ کامل را همین‌جا بنویس.") + `</p>`
	}
	blHistory := ""
	for _, ev := range p.Backlog.History {
		var label string
		switch ev.Kind {
		case "doc_created":
			label = tT(lang, "Document “{t}” created", "سند «{t}» ایجاد شد", ev.Label)
		case "doc_updated":
			label = tT(lang, "Document “{t}” updated", "سند «{t}» به‌روزرسانی شد", ev.Label)
		default:
			label = tT(lang, "New item: {t}", "قلم جدید: {t}", ev.Label)
		}
		blHistory += `<li><span class="muted small">` + sparkTimeAgoAt(ev.At, now, lang) + `</span> — ` + esc(label) + `</li>`
	}
	if blHistory == "" {
		blHistory = `<li class="muted">` + t(lang, "No plan changes yet.", "هنوز تغییری در برنامه‌ها ثبت نشده.") + `</li>`
	}
	plannedCount := 0
	for i := range p.DevTasks {
		if p.DevTasks[i].Status == "planned" {
			plannedCount++
		}
	}

	// The tier tooltip (S30 batch 4).
	tierCounts := map[string]int{}
	for i := range p.DevTasks {
		tierCounts[prioKey(p.DevTasks[i].Priority)]++
	}
	tierParts := []string{}
	for _, tier := range []string{"urgent", "high", "medium", "low"} {
		if n, has := tierCounts[tier]; has {
			tierParts = append(tierParts, c.dig(n)+` `+c.prioLabel(tier))
		}
	}
	tierTitle := strings.Join(tierParts, " · ")

	// The per-task tag chips map.
	for _, row := range p.DevTaskTags {
		c.tagsByTask[row.TaskID] = append(c.tagsByTask[row.TaskID], row)
	}
	// The sprint + category maps.
	for i := range p.Sprints {
		c.sprintByID[p.Sprints[i].ID] = &p.Sprints[i]
	}
	for i := range p.Categories {
		c.catByID[p.Categories[i].ID] = &p.Categories[i]
	}

	// The dep folds.
	for _, e := range p.TaskDeps {
		c.depBlockedBy[e.BlockedTaskID] = append(c.depBlockedBy[e.BlockedTaskID], e.BlockerTaskID)
		c.depBlocksIds[e.BlockerTaskID] = append(c.depBlocksIds[e.BlockerTaskID], e.BlockedTaskID)
	}
	for i := range p.DevTasks {
		c.depStatusBy[p.DevTasks[i].ID] = p.DevTasks[i].Status
	}

	// The Plans tab's live list (S105).
	blPlans := ""
	for _, task := range blPlansSorted(p.DevTasks) {
		blPlans += `<div class="bl-plan" data-bl-plan="` + task.ID + `" data-raw-title="` + esc(task.Title) + `">
        <span class="prio-dot prio-` + prioKey(task.Priority) + `" title="` + c.prioLabel(prioKey(task.Priority)) + `"></span>
        <span class="bl-plan-main">
          <span class="bl-plan-title" dir="auto">` + titleHTML(task.Title) + `</span>
          ` + previewHTML(task.Title) + `
        </span>
        <span class="muted small bl-plan-date">` + sparkTimeAgoAt(task.CreatedAt, now, lang) + `</span>
      </div>`
	}
	if blPlans == "" {
		blPlans = `<p class="muted small bl-plans-empty">` + t(lang, "No plans yet — add one above; it lands in the Plans box of the progress board.", "هنوز برنامه‌ای نیست — بالا یکی اضافه کن؛ در جعبهٔ «برنامه‌ها» تابلوی پیشرفت می‌نشیند.") + `</p>`
	}

	boardPreview := detailBoardPreview(c, p, doneTasks)
	tagChips := ""
	for _, tg := range p.Tags {
		tagChips += `<span dir="auto" class="chip pd-tag-chip" data-tag-chip="` + tg.ID + `">` + esc(tg.Name) + ` <button type="button" class="ghost danger pd-tag-x" data-tag-remove="` + tg.ID + `" aria-label="` + t(lang, "Remove tag", "حذف برچسب") + `">` + icon("x") + `</button></span>`
	}

	// ---- the assembly -------------------------------------------------------
	var b strings.Builder
	dirAttr := "auto"
	if lang == "fa" {
		dirAttr = "rtl"
	}
	stageOpts := ""
	for _, k := range statusOrderValues {
		sel := ""
		if k == p.Status {
			sel = "selected"
		}
		stageOpts += `<option value="` + k + `" ` + sel + `>` + statusLabel(k, lang) + `</option>`
	}

	// The header.
	logoBlock := `<div class="pd-logo-placeholder" data-pd-logo-upload data-hint="` + t(lang, "Add logo", "افزودن لوگو") + `" title="` + t(lang, "Add logo", "افزودن لوگو") + `">` + icon("image") + `</div>`
	if p.LogoPath != nil && *p.LogoPath != "" {
		// M40/S2 (the identity caching law, B2): the version-stamped src —
		// the detail-helpers.ts:707 byte-twin (identityFileURL = the
		// lib/http.ts identityFileUrl twin: ?v=<basename> iff the charset
		// guard passes, else the plain URL; a swap writes a new path, so
		// the src changes exactly when the bytes change).
		logoBlock = `<div class="pd-logo-wrap"><img class="pd-logo" src="` + identityFileURL("/api/projects/"+p.ID+"/logo/file", *p.LogoPath) + `" alt="` + esc(p.Title) + ` logo" loading="lazy" decoding="async" /><button type="button" class="ghost small danger pd-logo-remove" data-pd-logo-remove="` + p.ID + `" title="` + t(lang, "Remove logo", "حذف لوگو") + `" aria-label="` + t(lang, "Remove logo", "حذف لوگو") + `">` + icon("trash") + `</button></div>`
	}
	archiveBtn := `<button type="button" class="btn ghost small" data-pd-archive data-project-id="` + p.ID + `" title="` + t(lang, "Park this idea/project for later — kept safe, restorable any time, not deleted", "این ایده/پروژه را برای بعد کنار بگذار — سالم می‌ماند، هر وقت خواستی بازگردانی می‌شود، حذف نمی‌شود") + `">` + icon("archive") + ` ` + t(lang, "Archive", "بایگانی") + `</button>`
	archivedBanner := ""
	if p.ArchivedState != nil && *p.ArchivedState == "offline" {
		archiveBtn = `<button type="button" class="btn small" data-pd-unarchive data-project-id="` + p.ID + `" title="` + t(lang, "Put it back on your boards", "برگرداندن به برد‌هایت") + `">` + icon("archive") + ` ` + t(lang, "Restore", "بازگردانی") + `</button>`
		archivedBanner = `<div class="pd-archived-banner" role="status">
      ` + icon("archive") + ` <span>` + t(lang, "Archived — parked, not deleted. It stays out of your lists until you restore it.", "بایگانی‌شده — کنار گذاشته، نه حذف. تا بازگردانیش از لیست‌هایت بیرون می‌ماند.") + `</span>
      <a class="ghost small" href="/archive.html">` + t(lang, "See the Archive", "دیدن آرشیو") + `</a>
    </div>`
	}
	typeEn := p.Type
	typeFa := "شخصی"
	if p.Type == "client" {
		typeFa = "مشتری"
	}
	tasksLineHidden := ""
	if len(p.DevTasks) == 0 {
		tasksLineHidden = "hidden"
	}

	b.WriteString(`
  <header class="card pd-head">
    <div class="row spread pd-head-main">
      <div class="row pd-head-left">
        ` + logoBlock + `
        <h1 id="pd-title" title="` + t(lang, "Click to edit", "برای ویرایش کلیک کن") + `">` + esc(p.Title) + `<button type="button" class="pd-title-pen" data-edit-title aria-label="` + t(lang, "Edit title", "ویرایش عنوان") + `">` + icon("pencil") + `</button></h1>
        <span id="pd-stage-badge">` + statusBadge(p.Status, lang) + `</span>
      </div>
      <div class="row pd-head-actions">
        <label class="sr-only" for="pd-stage">` + t(lang, "Stage", "مرحله") + `</label>
        <select id="pd-stage" class="pd-stage-select" data-project-id="` + p.ID + `" title="` + t(lang, "Stage — saved on change", "مرحله — با تغییر ذخیره می‌شود") + `">
          ` + stageOpts + `
        </select>
        <a class="btn small" id="pd-stage-save" href="/projects.html" data-project-id="` + p.ID + `">` + icon("check") + ` ` + t(lang, "Save", "ذخیره") + `</a>
        ` + archiveBtn + `
        <button class="btn danger small" hx-delete="/api/projects/` + p.ID + `" hx-confirm="` + t(lang, "Delete this project?", "این پروژه حذف شود؟") + `" hx-target="#project-body" hx-swap="innerHTML">` + icon("trash") + ` ` + t(lang, "Delete", "حذف") + `</button>
      </div>
    </div>
    ` + archivedBanner + `
    <textarea id="pd-desc" rows="1" maxlength="2000" dir="` + dirAttr + `" placeholder="` + t(lang, "Short description here…", "توضیح کوتاه اینجا…") + `">` + esc(p.Description) + `</textarea>
    <div class="muted small" id="pd-desc-status" aria-live="polite"></div>
    <div class="row spread pd-head-bottom">
      <div class="row pd-tags" id="pd-tags">
        ` + tagChips + `
        <button type="button" class="chip pd-tag-add" data-tag-add>` + icon("plus") + ` ` + t(lang, "tag", "برچسب") + `</button>
        <form class="pd-tag-pop" data-tag-pop hidden>
          <input name="name" maxlength="60" dir="auto" placeholder="` + t(lang, "Tag name (UI/UX…)", "نام برچسب (UI/UX…)") + `" required>
          <div class="row">
            <button type="button" class="ghost small" data-tag-cancel>` + t(lang, "Cancel", "لغو") + `</button>
            <button type="submit" class="small">` + t(lang, "Add", "افزودن") + `</button>
          </div>
        </form>
      </div>
      <div class="row small muted pd-meta">
        <span data-pd-meta>` + t(lang, typeEn, typeFa) + ` · ` + tX(lang, "created {x}", "ساخت {x}", sparkTimeAgoAt(p.CreatedAt, now, lang)) + `<span data-pd-tasks-line ` + tasksLineHidden + `> · ` + tNM(lang, "{n} of {m} tasks done", "{n} از {m} کار انجام شد", c.dig(doneTasks), c.dig(len(p.DevTasks))) + `</span></span>
        <span class="row">` + progressBarBarAttr(pct, tierTitle) + ` <b data-pd-pct-sr class="sr-only">` + c.dig(pct) + `%</b></span>
      </div>
    </div>
  </header>

  ` + boardPreview + `

  <!-- Batch (p) 2026-09-06: tab priority reordered by the user — یادداشت‌ها › مشکل‌ها ›
       برنامه آتی › پیوندها › اسکرین‌شات › آخرین تغییرات. The «تغییرات» (changelog file
       upload) tab is GONE; the new برنامه آتی tab takes its slot. -->
  <div class="detail-tabs" role="tablist" aria-label="` + t(lang, "Project sections", "بخش‌های پروژه") + `">
    <button type="button" class="detail-tab is-active" role="tab" aria-selected="true" aria-controls="detail-notes" data-detail-tab="notes" tabindex="0">` + t(lang, "Notes", "یادداشت‌ها") + `</button>
    <button type="button" class="detail-tab" role="tab" aria-selected="false" aria-controls="detail-problems" data-detail-tab="problems" tabindex="-1">` + t(lang, "Problems", "مشکل‌ها") + ` <span class="detail-tab-count" data-tab-count="problems" data-n="` + strconv.Itoa(bugCount(p)) + `">` + c.dig(bugCount(p)) + `</span></button>
    <button type="button" class="detail-tab" role="tab" aria-selected="false" aria-controls="detail-backlog" data-detail-tab="backlog" tabindex="-1">` + t(lang, "Plans", "برنامه‌ها") + ` <span class="detail-tab-count" data-tab-count="backlog" data-n="` + strconv.Itoa(plannedCount) + `">` + c.dig(plannedCount) + `</span></button>
    <button type="button" class="detail-tab" role="tab" aria-selected="false" aria-controls="detail-links" data-detail-tab="links" tabindex="-1">` + t(lang, "Links", "پیوندها") + ` <span class="detail-tab-count">` + c.dig(len(p.Links)) + `</span></button>
    <button type="button" class="detail-tab" role="tab" aria-selected="false" aria-controls="detail-media" data-detail-tab="media" tabindex="-1">` + t(lang, "Uploaded Files", "فایل‌های آپلودشده") + ` <span class="detail-tab-count">` + c.dig(len(p.Screenshots)) + `</span></button>
    <button type="button" class="detail-tab" role="tab" aria-selected="false" aria-controls="detail-activity" data-detail-tab="activity" tabindex="-1">` + t(lang, "Latest Activity", "آخرین تغییرات") + `</button>
  </div>

  <section class="card detail-panel is-active" id="detail-notes" role="tabpanel" data-detail-panel="notes">
    <!-- batch (s) 2026-09-08 (user request): the previous «where I left off» heading +
         its subtitle are GONE — the tab title (یادداشت‌ها) above already says what this
         is; the composer starts immediately. The placeholder is the user's own wording. -->
    <form hx-post="/api/projects/` + p.ID + `/note" hx-target="body" hx-swap="beforeend" id="pd-note-form">
      <textarea name="note" id="pd-note-textarea" rows="3" maxlength="5000" dir="` + dirAttr + `" placeholder="` + t(lang, "Write a quick note to follow up later.", "یک یادداشت سریع بنویس تا بعدا پیگیری کنی.") + `">` + esc(p.LatestNote) + `</textarea>
      <div class="row pd-note-actions"><button type="button" class="ghost small danger" data-note-clear title="` + t(lang, "Clear the note", "پاک کردن یادداشت") + `">` + icon("x") + ` ` + t(lang, "Clear", "پاک‌کردن") + `</button><button type="button" class="ghost small" data-note-expand title="` + t(lang, "Open a larger editor", "باز کردن ویرایشگر بزرگ‌تر") + `">` + icon("expand") + ` ` + t(lang, "Expand", "بزرگ‌نمایی") + `</button><button type="submit">` + t(lang, "Save note", "ذخیره یادداشت") + `</button><span class="muted small" id="note-status" hidden></span></div>
    </form>
    <h3 style="margin-block-start:1.5rem">` + tN(lang, "Related notes ({n})", "یادداشت‌های مرتبط ({n})", c.dig(len(p.Notes))) + `</h3>
    <ul class="links related-notes">` + relatedNotes + `</ul>
  </section>

  <section class="card detail-panel" id="detail-problems" role="tabpanel" data-detail-panel="problems" hidden>
    <h3>` + t(lang, "Problems", "مشکل‌ها") + `</h3>
    <p class="muted small">` + t(lang, "Bugs and blockers — the exact same items as the Problems box on the board. Solving one moves it to Done.", "باگ و مانع — دقیقاً همان موارد جعبهٔ «مشکلات» روی برد. با حل‌شدن، به «انجام‌شده» می‌رود.") + `</p>
    <ul class="hurdles" id="problems">` + problemsList + `</ul>
    <!-- S30 batch 2 (user request): the bulk bug-add composer gets a PRIORITY picker —
         the flow used to default every line to medium. One picker, applied to all the
         lines in the batch (the per-task editor can still diverge them afterwards). -->
    <form class="row note-compose" data-problem-add>
      <textarea class="note-compose-text" name="text" rows="2" maxlength="5000" autocomplete="off" dir="` + dirAttr + `" placeholder="` + t(lang, "Type it and press Enter — each line becomes a problem in the board’s Problems box", "بنویس و Enter بزن — هر خط یک مشکل می‌شود و خودکار در جعبهٔ «مشکلات» می‌نشیند") + `"></textarea>
      <select name="priority" class="pd-problem-prio pd-prio-select" aria-label="` + t(lang, "Priority for the new problems", "اولویت مشکلات جدید") + `" title="` + t(lang, "Priority for the new problems", "اولویت مشکلات جدید") + `">
        <option class="prio-urgent" value="urgent">` + c.prioLabel("urgent") + `</option>
        <option class="prio-high" value="high">` + c.prioLabel("high") + `</option>
        <option class="prio-medium" value="medium" selected>` + c.prioLabel("medium") + `</option>
        <option class="prio-low" value="low">` + c.prioLabel("low") + `</option>
      </select>
      <button type="submit" aria-label="` + t(lang, "Add problem", "افزودن مشکل") + `">` + icon("plus") + `</button>
    </form>
  </section>

  <section class="card detail-panel" id="detail-backlog" role="tabpanel" data-detail-panel="backlog" hidden>
    <h3>` + t(lang, "Plans", "برنامه‌ها") + `</h3>
    <p class="muted small">` + t(lang, "Two kinds: a PLAN is a single task/tweak in the Plans box of the progress board; a PLAN DOCUMENT consolidates many tweaks into one roadmap with a change history.", "دو جور است: «برنامه» یک قلم تک در جعبهٔ «برنامه‌ها» تابلوی پیشرفت است؛ «سند برنامه» چند ترفع را در یک نقشهٔ راه با تاریخچهٔ تغییر جمع می‌کند.") + `</p>

    <form class="pd-quick-add bl-item-form" data-bl-item>
      <input name="title" maxlength="300" dir="auto" autocomplete="off" placeholder="` + t(lang, "− Fix the dashboard CSS problems…", "− رفع مشکلات CSS داشبورد…") + `" aria-label="` + t(lang, "Plan item", "قلم برنامه") + `">
      <button type="submit" aria-label="` + t(lang, "Add item", "افزودن قلم") + `">` + icon("plus") + `</button>
    </form>
    <p class="muted small bl-hint">` + t(lang, "Every item lands in the Plans box above — ideas still need a review before they join the plan.", "هر قلم بلافاصله در جعبهٔ «برنامه‌ها» بالا می‌نشیند — ایده‌ها پیش از ورود به برنامه بازبینی و انتخاب می‌شوند.") + `</p>

    <!-- S105: THE PLANS THEMSELVES — the kanban items the tab badge counts. The
         tab used to show only plan documents, so a “Plans 5” badge over an empty
         panel read as broken. -->
    <h4 class="bl-sub" data-bl-plans-head>` + t(lang, "Plans", "برنامه‌ها") + ` <span class="muted small">· ` + t(lang, "box items", "قلم‌های جعبه") + ` <span data-bl-plans-count>` + c.dig(plannedCount) + `</span></span></h4>
    <div class="bl-plans" data-bl-plans>` + blPlans + `</div>

    <h4 class="bl-sub">` + t(lang, "Plan documents", "اسناد برنامه") + `</h4>
    <div class="bl-docs" data-bl-docs>` + blDocs + `</div>

    <button type="button" class="pd-task-add" data-bl-newdoc>` + icon("plus") + ` ` + t(lang, "New plan document", "سند جدید برنامه") + `</button>

    <form class="bl-doc-form" data-bl-docform hidden>
      <input name="title" maxlength="200" dir="auto" autocomplete="off" placeholder="` + t(lang, "Document title — e.g. Backlog of V 12.1", "عنوان سند — مثلاً برنامهٔ نسخهٔ ۱۲٫۱") + `" required>
      <textarea name="content" rows="8" maxlength="50000" dir="` + dirAttr + `" placeholder="` + t(lang, "The full plan — everything that has to be done…", "برنامهٔ کامل — همهٔ کارهایی که باید انجام شود…") + `"></textarea>
      <div class="row">
        <button type="button" class="ghost small" data-bl-fullscreen title="` + t(lang, "Open in full-screen editor", "باز کردن در ویرایشگر تمام‌صفحه") + `">` + icon("expand") + ` ` + t(lang, "Full screen", "تمام‌صفحه") + `</button>
        <button type="button" class="ghost small" data-bl-cancel>` + t(lang, "Cancel", "لغو") + `</button>
        <button type="submit" class="small">` + t(lang, "Save document", "ذخیرهٔ سند") + `</button>
      </div>
    </form>

    <h4 class="bl-sub" data-bl-history-head>` + t(lang, "Latest changes", "آخرین تغییرات برنامه") + latestAtSpan(c, p, now) + `</h4>
    <ul class="bl-history" data-bl-history>` + blHistory + `</ul>
  </section>

  <section class="card detail-panel" id="detail-links" role="tabpanel" data-detail-panel="links" hidden>
    <h3>` + t(lang, "Links", "پیوندها") + `</h3>
    <ul id="links" class="links">` + linksList + `</ul>
    <form class="row" hx-post="/api/projects/` + p.ID + `/links" hx-target="#links" hx-swap="innerHTML">
      <input name="label" placeholder="` + t(lang, "Label (Repo, Live…)", "برچسب (Repo، Live…)") + `" maxlength="100">
      <input name="url" placeholder="https://…" required>
      <button>` + t(lang, "Add link", "افزودن پیوند") + `</button>
    </form>
  </section>

  <section class="card detail-panel" id="detail-media" role="tabpanel" data-detail-panel="media" hidden>
    <!-- S107 (owner request): the tab + panel are called "Uploaded Files" — screenshots
         were always only part of the story (PDF/CSV/XLSX/DOCX/MD/TXT ride the same grid
         via the S86 file tiles); "Screenshots" was a misnomer for every non-image row. -->
    <h3>` + t(lang, "Uploaded Files — pictures & documents of the UI/UX problems", "فایل‌های آپلودشده — تصویرها و سندهای مشکلات UI/UX") + `</h3>
    <p class="muted small">` + t(lang, "Snap what looks broken (button, file picker, gallery) or attach the file, drop it here or paste it, then write the note on the card — what & where to work. Fix it and check it off.", "از چیزهای خراب عکس بگیر (دکمه، فایل‌پیکر، گالری) یا فایل را پیوست کن، همین‌جا رها کن یا پیست کن، بعد روی کارت یادداشتش را بنویس — چه چیزی و کجا. درستش که شد تیکش را بزن.") + `</p>
    <input type="file" id="shot-input" accept=".pdf,.csv,.xlsx,.docx,.md,.txt,image/png,image/jpeg,image/webp,image/gif,video/webm" multiple hidden>
    <button class="ghost" onclick="document.getElementById('shot-input').click()">` + t(lang, "Upload files", "آپلود فایل‌ها") + `</button>
    <div class="shot-grid" id="shots" hx-trigger="load" hx-swap="innerHTML">` + shots + `</div>
  </section>

  <section class="card detail-panel" id="detail-activity" role="tabpanel" data-detail-panel="activity" hidden>
    <h3>` + t(lang, "Latest Activity", "آخرین تغییرات") + `</h3>
    <ul class="history">` + historyList + `</ul>
    ` + canvasPromosBlock(c, p) + `
  </section>
`)
	b.WriteString(detailModals(c, p, dirAttr))
	return b.String()
}

// bugCount is the Problems tab's badge count.
func bugCount(p *detailProject) int {
	n := 0
	for i := range p.DevTasks {
		if p.DevTasks[i].Status == "bug" {
			n++
		}
	}
	return n
}

// latestAtSpan is the backlog head's last-change line (” when no events).
func latestAtSpan(c *detailRenderCtx, p *detailProject, now time.Time) string {
	if p.Backlog.LatestAt == nil {
		return ""
	}
	return ` <span class="muted small">· ` + t(c.lang, "last change", "آخرین تغییر") + ` ` + sparkTimeAgoAt(*p.Backlog.LatestAt, now, c.lang) + `</span>`
}

// progressBarBarAttr is progressBar(pct) with the FIRST <span replaced by
// the data-pd-bar + tier tooltip (the TS .replace — no esc on tierTitle,
// the source's own shape).
func progressBarBarAttr(pct int, tierTitle string) string {
	return `<div class="progress"><span data-pd-bar title="` + tierTitle + `" style="inline-size:` +
		strconv.Itoa(clampInt(pct, 0, 100)) + `%"></span></div>`
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// relatedNoteLabel is detail-helpers.ts:150 — the list title or the
// flattened ~80-char content preview.
func relatedNoteLabel(n qnWire, lang string) string {
	if n.Kind == "list" {
		if n.Title != "" {
			return n.Title
		}
		return t(lang, "List", "فهرست")
	}
	flat := strings.TrimSpace(collapseWS(n.Content))
	if utf16Len(flat) > 80 {
		return utf16Slice(flat, 0, 77) + "…"
	}
	return flat
}

// canvasPromosBlock is the activity tab’s backlinks — the B round’s FIXED
// web block (v0.4.1.77 @ the M24 pin 77dc7084), ported BYTE-EXACT: the live
// wire’s own bytes were the 15-byte token "[object Object]" whenever promos
// existed (the htmlx SafeHtml OBJECT interpolated into the page’s PLAIN
// template literal — the M22b differential battery’s find, mirrored verbatim
// under the byte-parity law while the bug was the web’s own); the B fix (the
// owner’s four-part order, landed ahead of M24 so the one re-pin carries
// both) renders the REAL rows — plain template + the joined map, the pencil
// icon raw, the content esc()ed at the 60-UTF-16-unit slice — and this port
// follows at the same pin (the fragment-parity battery re-proves it).
func canvasPromosBlock(c *detailRenderCtx, p *detailProject) string {
	if len(p.CanvasPromos) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<h3 style="margin-block-start:1.5rem">`)
	b.WriteString(t(c.lang, "Promoted from canvas", "ترفیع‌شده از بوم"))
	b.WriteString(`</h3>
    <ul class="links backlinks">`)
	for _, cp := range p.CanvasPromos {
		// WEB-11 (#11): the whiteboard page is retired — every board element
		// (canvas + notebook alike) deep-links to the canvas now, mirroring the
		// web's command-palette route.
		href := "/canvas.html"
		// (cp.content || '').slice(0, 60): the JS slice CLAMPS on short
		// strings — utf16Slice alone would answer '' (its end index must
		// not exceed the length), so the length rides the clamp here.
		n := utf16Len(cp.Content)
		if n > 60 {
			n = 60
		}
		b.WriteString(`<li class="row spread"><a href="` + href + `">` + icon("pencil") + ` ` + t(c.lang, "Canvas note", "یادداشت بوم") + `</a> <span class="muted small">` + esc(utf16Slice(cp.Content, 0, n)) + `</span></li>`)
	}
	b.WriteString(`</ul>`)
	return b.String()
}
