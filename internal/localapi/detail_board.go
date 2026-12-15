package localapi

// detail_board.go — M22b: the detail fragment's BOARD PREVIEW (the five
// inline progress columns — detail-helpers.ts:609-692) + the four dialogs
// (:860-1132). Byte-exact with the TS templates at the pin.

import (
	"strconv"
	"strings"
)

// tNM is trL's two-count form ({n} of {m}).
func tNM(lang, en, fa string, n, m string) string {
	s := t(lang, en, fa)
	s = strings.ReplaceAll(s, "{n}", n)
	return strings.ReplaceAll(s, "{m}", m)
}

// detailBoardPreview is the boardPreview const (detail-helpers.ts:609).
func detailBoardPreview(c *detailRenderCtx, p *detailProject, doneTasks int) string {
	var b strings.Builder
	b.WriteString(`
  <!-- S209 (kanban 1:1 parity — the owner: "the kanban in the hibana is 1:1 the same
       as the kanban at projects.hibana.ir/kanban"): the embedded board wears the SAME
       MOTHER-CONTAINER recipe as /kanban — .db-frame (one var(--card) surface wrapping
       toolbar + filter + columns) with the toolbar as the frame's hairline header row
       (devboard.css .pd-board.db-frame keeps the card outline + reading-measure margin:
       the embedded context — only the page-owning board is full-bleed; the 100dvh floor
       is scoped to main.board-shell). -->
  <section class="pd-board db-frame" id="pd-board" data-total="` + strconv.Itoa(len(p.DevTasks)) + `" data-done="` + strconv.Itoa(doneTasks) + `">
    <div class="row spread db-toolbar pd-board-head">
      <!-- UI-redesign: the "Project Progress" h3 heading is removed per spec §3.2
           (the /kanban surface it mirrors has no such heading — the project switcher
           IS the title). The action group on the right stays; the sr-only h3 keeps the
           board region accessible to assistive tech without a visible duplicate title. -->
      <h3 class="sr-only">` + t(c.lang, "Project Progress", "پیشرفت پروژه") + `</h3>
      <div class="row">
        <!-- S33 (user request 2026-09-13): the «اسپرینت جدید» CTA — a PROMINENT (solid,
             brand-colored) button, first in the head row. Opens the new-sprint dialog
             (name + version + description → create → «ورود به اسپرینت» → the full-screen
             rich sprint editor). project-page.js wires [data-pd-new-sprint]. -->
        <button type="button" class="small pd-new-sprint" data-pd-new-sprint title="` + t(c.lang, "Define the next sprint — name, version and plan", "اسپرینت بعدی را تعریف کن — نام، نسخه و برنامه") + `">` + icon("diamond") + ` ` + t(c.lang, "New sprint", "اسپرینت جدید") + `</button>
        <!-- S152 (block 7): the per-project category toggle screen — the dialog lists
             every live global category with an on/off switch for THIS project (+ a
             link to Settings for the library itself). project-page.js wires it. -->
        <button type="button" class="btn ghost small" data-pd-cats title="` + t(c.lang, "Categories for this project", "دسته‌های این پروژه") + `">` + icon("tag") + ` ` + t(c.lang, "Categories", "دسته‌ها") + `</button>
        <!-- S209 (kanban 1:1 parity): the LABEL MANAGER reaches the embedded board —
             the SAME shared devboard.js dialog the /kanban toolbar opens
             (rename/merge/recolor/delete-unused). project-page.js wires [data-pd-labels]
             through window.HibanaBoard.openLabels. -->
        <button type="button" class="btn ghost small" data-pd-labels title="` + t(c.lang, "Rename, merge, recolor or delete unused labels", "تغییر نام، ادغام، رنگ یا حذف برچسب بلااستفاده") + `">` + icon("tag") + ` ` + t(c.lang, "Labels", "برچسب‌ها") + `</button>
        <a class="btn ghost small" href="/board.html?project=` + p.ID + `">` + icon("expand") + ` ` + t(c.lang, "Full screen board", "برد تمام‌صفحه") + `</a>
        <a class="btn ghost small" href="/sprint.html?project=` + p.ID + `">` + icon("diamond") + ` ` + t(c.lang, "Sprints", "اسپرینت‌ها") + sprintCountChip(c, p) + `</a>
      </div>
    </div>
    <!-- S30 batch 2 (user request): the filter-bar mount — project-page.js builds the
         priority × label toggles here from the API truth payload (the DOM only renders
         5 per column, so the label list can't come from markup). -->
    <div class="db-filter pd-filter" data-pd-filter hidden></div>
    `)
	if len(p.DevTasks) == 0 {
		b.WriteString(`<div class="pd-board-empty empty-state empty" data-pd-empty>
          <span class="empty-state-icon" aria-hidden="true">` + icon("kanban") + `</span>
          <p class="empty-state-title">` + t(c.lang, "No tasks yet", "هنوز کاری نیست") + `</p>
          <p class="empty-state-text">` + t(c.lang, "Serious development tasks live here — from first idea to launched. Add one with the ＋ on a column below.", "کارهای جدیِ توسعه اینجا زندگی می‌کنند — از اولین ایده تا عرضه. یکی را با ＋ پایین اضافه کن.") + `</p>
        </div>`)
	}
	b.WriteString(`
    <div class="pd-board-grid">`)
	for _, col := range detailCols {
		var items []*detailTaskWire
		for i := range p.DevTasks {
			if p.DevTasks[i].Status == col.Key {
				items = append(items, &p.DevTasks[i])
			}
		}
		maxVisible := 5
		top := items
		if len(items) > maxVisible {
			top = items[:maxVisible]
		}
		hiddenCount := len(items) - maxVisible

		b.WriteString(`<div class="pd-col" id="pd-col-` + col.Key + `" data-status="` + col.Key + `">
            <div class="pd-col-head">
              <!-- S175 (owner round): the COLLAPSE chevron — every progress box can fold
                   down to its header chip (folding frees width for the remaining boxes:
                   the grid is a flex row now, a collapsed box shrinks to fit-content).
                   State is client-owned: project-page.js toggles [data-collapsed] on the
                   column + persists to the 'hibana-pd-cols-collapsed' localStorage store
                   (the dashboard's collapse contract), so a box STAYS folded across
                   visits until the owner unfolds it. ▼ expanded / ▲ folded (180° flip —
                   direction-neutral, no RTL branch). -->
              <button type="button" class="pd-col-collapse" data-pd-col-collapse aria-expanded="true" aria-controls="pd-tasks-` + col.Key + `" title="` + t(c.lang, "Collapse / expand this box", "جمع / باز کردن این جعبه") + `" aria-label="` + t(c.lang, "Collapse / expand this box", "جمع / باز کردن این جعبه") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>
              <span class="pd-col-title">` + t(c.lang, col.En, col.Fa) + `</span><span class="detail-tab-count" data-pd-count="` + col.Key + `" data-n="` + strconv.Itoa(len(items)) + `">` + c.dig(len(items)) + `</span>
              <span class="pd-col-actions">
                `)
		if col.Key == "done" {
			b.WriteString(`<button type="button" class="ghost small" data-pd-archive-done title="` + t(c.lang, "Archive done tasks", "بایگانی کارهای انجام‌شده") + `" aria-label="` + t(c.lang, "Archive done tasks", "بایگانی کارهای انجام‌شده") + `">` + icon("archive") + `</button>`)
		}
		b.WriteString(`
                <button type="button" class="ghost small" data-pd-copy="` + col.Key + `" title="` + t(c.lang, "Copy items as bullet points", "کپی موارد به صورت بولت") + `" aria-label="` + t(c.lang, "Quick copy", "کپی سریع") + `">` + icon("clipboard") + `</button>
                <button type="button" class="ghost small" data-pd-export="` + col.Key + `" title="` + t(c.lang, "Export as Markdown", "خروجی مارک‌داون") + `" aria-label="` + t(c.lang, "Export Markdown", "خروجی مارک‌داون") + `">` + icon("download") + `</button>
              </span>
            </div>
            <div class="pd-tasks" id="pd-tasks-` + col.Key + `" data-pd-tasks="` + col.Key + `" data-pd-total="` + strconv.Itoa(len(items)) + `">
              `)
		for _, task := range top {
			b.WriteString(detailTaskCard(c, task))
		}
		b.WriteString("\n              ")
		if hiddenCount > 0 {
			b.WriteString(`<button type="button" class="pd-more-link" data-pd-more="` + col.Key + `">+` + c.dig(hiddenCount) + ` ` + t(c.lang, "more", "بیشتر") + `</button>`)
		}
		b.WriteString(`
            </div>
            <button type="button" class="pd-task-add" data-pd-add="` + col.Key + `">` + icon("plus") + ` ` + t(c.lang, "Add", "افزودن") + `</button>
          </div>`)
	}
	b.WriteString(`</div>
  </section>

  <!-- Project Archives (user request 2026-09): archived done tasks. Loaded lazily by
       project.html (GET /api/projects/:id/archives) when the section is scrolled into view
       or the user clicks the header. Restore + permanent delete. -->
  <section class="card pd-section" id="pd-archives-section">
    <div class="row spread pd-archives-head">
      <h3>` + t(c.lang, "Project archives", "بایگانی پروژه") + `</h3>
      <button type="button" class="ghost small" id="pd-archives-toggle" data-pd-archives-toggle>` + icon("archive") + ` ` + t(c.lang, "Show archives", "نمایش بایگانی") + `</button>
    </div>
    <div class="pd-archives-list" id="pd-archives-list" hidden></div>
  </section>`)
	return b.String()
}

// sprintCountChip is the Sprints link's count span (” when none).
func sprintCountChip(c *detailRenderCtx, p *detailProject) string {
	if len(p.Sprints) == 0 {
		return ""
	}
	return ` <span class="pd-sprint-count">` + c.dig(len(p.Sprints)) + `</span>`
}

// detailTaskCard is one pd-task-wrap (the S209 parity card: the priority
// banner + the clamped title + the preview + the sprint badge + the deadline
// row + the dep badges + the label chips + the meta line with the pin badge
// + the sync badge).
func detailTaskCard(c *detailRenderCtx, task *detailTaskWire) string {
	doneAttr := ""
	if task.DoneAt != nil {
		doneAttr = ` data-pd-done="` + *task.DoneAt + `"`
	}
	prio := prioKey(task.Priority)
	prioHint := esc(tP(c.lang, "Priority: {p} — click to change", "اولویت: {p} — برای تغییر کلیک کن", c.prioLabel(prio)))
	pinBadge := ""
	if _, has := c.pinsByTask[task.ID]; has {
		pinBadge = ` · ` + c.pinBadgeHTML(task.ID, "Pinned pictures — note + proof stuck to this item", "تصاویر سنجاق‌شده — یادداشت + مدرکِ سنجاق‌شده به این قلم")
	}
	return `<div class="pd-task-wrap" data-pd-task="` + task.ID + `" data-pd-status="` + task.Status + `" data-pd-created="` + task.CreatedAt + `" data-pd-priority="` + task.Priority + `" data-pd-tags="` + c.taskTagsAttr(task.ID) + `" data-pd-cat="` + orEmptyStr(task.CategoryID) + `" data-pd-sprint="` + orEmptyStr(task.SprintID) + `"` + doneAttr + `>
                <button type="button" class="prio-banner prio-` + prio + `" data-pd-cycle-prio title="` + prioHint + `" aria-label="` + prioHint + `"><span class="prio-banner-label">` + esc(c.prioLabel(prio)) + `</span></button>
                <div class="pd-task st-` + task.Status + `" draggable="true" role="button" tabindex="0" aria-label="` + esc(task.Title) + `">
                  <span class="pd-task-body">
                    ` + c.catChipHTML(task.CategoryID) + `
                    <span class="pd-task-title-row" dir="auto">
                      <span class="pd-task-title"` + titleAttrs(task.Title) + `>` + titleHTML(task.Title) + `</span>
                    </span>
                    ` + previewHTML(task.Title) + `
                    ` + c.readMoreBtn(task.Title) + `
                    ` + c.sprintBadgeHTML(task.SprintID) + `
                    ` + c.deadlineRowHTML(task) + `
                    ` + c.depBadgeHTMLFor(task) + `
                    ` + c.taskTagChips(task.ID) + `
                    <span class="pd-task-meta">` + esc(c.taskMetaLabel(task)) + pinBadge + c.syncBadgeServer(task.ID) + `</span>
                  </span>
                </div>
              </div>`
}

func orEmptyStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
