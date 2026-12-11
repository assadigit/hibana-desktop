package localapi

// dashboard_render_todo.go — M9b: the dashboard fragment's TO-DO section —
// the four-quadrant strip + the task rows + the customize popover, ported
// byte-exact from dashboard.ts:293-560 (the S19 sadhana family's own twin;
// the quadrant defs + glyph handling live in sadhana_render.go).
//
// The row's fields ride the fragment's own lean task row (the todoTasks
// query's SELECT * — the sdTask family's columns; the fragment renders
// id/title/done/pinned/progress/note/due_date/quadrant).

import (
        "fmt"
        "strings"
)

// dashTodoTask is one sadhana_tasks row as the fragment scans it
// (dashboard.ts:103-111's SELECT * — the 0018 DDL's column order).
type dashTodoTask struct {
        ID       string
        Quadrant int
        Title    string
        Note     string
        DueDate  string // "" = NULL
        Done     int
        Pinned   int
        Progress string
}

// dashTodoNote is the merged latest-note chip feed (dashboard.ts:314-322):
// the journal's latest + count, merged with the legacy task.note.
type dashTodoNote struct {
        Text string
        Count int
}

// dashLegacyTaskNote is legacyTaskNote (lib/sadhana-task-controls.ts:189):
// the legacy note column rides the row's own updated_at.
func dashLegacyTaskNote(task *dashTodoTask) *dashTodoNote {
        if strings.TrimSpace(task.Note) == "" {
                return nil
        }
        return &dashTodoNote{Text: task.Note, Count: 1}
}

// dashTodoTaskHTML is todoTaskHtml (dashboard.ts:334-390): one row — the
// complete checkbox, the progress track, the note chip, the ⋯ menu, the
// inline edit form.
func dashTodoTaskHTML(task *dashTodoTask, note *dashTodoNote, lang string) string {
        stateIdx := dashProgStateOf(task.Progress)
        stateClass := [3]string{"st-untouched", "st-inprog", "st-hold"}[stateIdx]
        pinnedCls := ""
        if task.Pinned == 1 {
                pinnedCls = " is-pinned"
        }
        checked := ""
        if task.Done == 1 {
                checked = " checked"
        }
        progDots := ""
        for p := 0; p < 3; p++ {
                active := ""
                if p == stateIdx {
                	active = " p-active"
                }
                progDots += `<button type="button" class="prog-dot ` + dashProgCls[p] + active + `" data-prog-state="` +
                        [3]string{"untouched", "in_progress", "on_hold"}[p] + `" title="` + t(lang, dashProgLabel[p][0], dashProgLabel[p][1]) +
                        `" aria-label="` + t(lang, dashProgLabel[p][0], dashProgLabel[p][1]) + `" aria-pressed=""></button>`
        }
        noteChip := ""
        if note != nil {
                noteChip = `<button type="button" class="dash-note-chip" data-dash-note-chip="` + task.ID + `" data-note="` + esc(note.Text) + `" data-note-count="` + fmt.Sprintf("%d", note.Count) + `" aria-label="` + t(lang, "Task note", "یادداشت کار") + `" title="` + t(lang, "Task note", "یادداشت کار") + `">` + icon("clipboard") + `</button>`
        }
        return `<li class="dash-todo-task ` + pinnedCls + ` ` + stateClass + `" data-dash-task-id="` + task.ID + `" draggable="true">
        <div class="dash-todo-check" data-task-complete-row="` + task.ID + `">
          <input type="checkbox" data-task-complete="` + task.ID + `" ` + checked + ` aria-label="` + t(lang, "Complete task", "انجام کار") + `">
          <span data-task-title="` + task.ID + `">` + esc(task.Title) + `</span>
        </div>
        <div class="prog-track ` + stateClass + `" data-dash-prog="` + task.ID + `">` + progDots + `<span class="prog-lbl">` + t(lang, dashProgLabel[stateIdx][0], dashProgLabel[stateIdx][1]) + `</span></div>
        ` + noteChip + `
        <details class="dash-todo-menu">
          <summary aria-label="` + t(lang, "Task settings", "تنظیمات کار") + `" title="` + t(lang, "Task settings", "تنظیمات کار") + `">` + icon("more-h") + `</summary>
          <div class="dash-todo-menu-pop">
            <button type="button" class="dash-todo-menu-item" data-dash-edit-open="` + task.ID + `">` + icon("pencil") + `<span>` + t(lang, "Edit", "ویرایش") + `</span></button>
            <button type="button" class="dash-todo-menu-item" data-dash-note-panel="` + task.ID + `">` + icon("clipboard") + `<span>` + t(lang, "Notes", "یادداشت‌ها") + `</span></button>
            <button type="button" class="dash-todo-menu-item danger" data-dash-delete="` + task.ID + `">` + icon("trash") + `<span>` + t(lang, "Delete", "حذف") + `</span></button>
          </div>
        </details>
        <form class="dash-todo-edit" data-dash-edit-form="` + task.ID + `" hidden>
          <input type="text" name="title" value="` + esc(task.Title) + `" maxlength="255" required aria-label="` + t(lang, "Task title", "عنوان کار") + `">
          <button type="submit" aria-label="` + t(lang, "Save task", "ذخیره کار") + `" title="` + t(lang, "Save task", "ذخیره کار") + `">` + icon("check") + `</button>
          <button type="button" data-dash-edit-cancel aria-label="` + t(lang, "Cancel editing", "لغو ویرایش") + `" title="` + t(lang, "Cancel editing", "لغو ویرایش") + `">` + icon("x") + `</button>
          <span class="dash-todo-edit-error" role="alert" hidden>` + t(lang, "Title cannot be empty", "عنوان نمی‌تواند خالی باشد") + `</span>
        </form>
      </li>`
}

// dashTodoQuadrant is one quadrant-names row (the todoNameRows query).
type dashTodoQuadrant struct {
        Quadrant   int
        Name       string
        Subtitle   string // "" = NULL (the blank-pinned line)
        IconID      string // "" = NULL
        AccentColor string // "" = NULL
}

// dashTodoCard is todoCard (dashboard.ts:383-510): one quadrant article —
// the customize popover (rename + subtitle + symbol + the pastel swatches),
// the counter + the quick-add ＋, the fixed-height listwrap, the revealed
// quick-add form, the empty line, the over-cap board link.
func dashTodoCard(q quadrant, tasks []*dashTodoTask, names map[int]dashTodoQuadrant, notes map[string]*dashTodoNote, lang string) string {
        custom, hasCustom := names[q.ID]
        name := custom.Name
        if !hasCustom {
                if lang == "fa" {
                        name = q.NameFa
                } else {
                        name = q.NameEn
                }
        }
        // The subtitle: a stored blank = pinned empty line (todoSubs.has wins).
        subtitle := ""
        if hasCustom {
                subtitle = custom.Subtitle
        } else if lang == "fa" {
                subtitle = q.SubtitleFa
        } else {
                subtitle = q.SubtitleEn
        }
        var iconID string
        var accent string
        if hasCustom {
                iconID = custom.IconID
                accent = custom.AccentColor
        }

        // The symbol shown in the picker button: the custom value when it's an
        // emoji (outside the SVG glyph set), else the quadrant's default emoji.
        iconId := iconID
        if iconId == "" {
                iconId = q.Glyph
        }
        currentSymbol := ""
        if iconId != "none" {
                if iconId != "" && !glyphIDs[iconId] {
                        currentSymbol = iconId
                } else {
                        currentSymbol = q.Icon
                }
        }

        // The rows (the S69 RENDER CAP = 8; the over-cap link rides as the
        // list's last row — S182).
        const todoRenderCap = 8
        renderTasks := tasks
        overflow := 0
        if len(tasks) > todoRenderCap {
                renderTasks = tasks[:todoRenderCap]
                overflow = len(tasks) - todoRenderCap
        }
        taskRows := ""
        for _, task := range renderTasks {
                taskRows += dashTodoTaskHTML(task, notes[task.ID], lang)
        }
        if len(renderTasks) == 0 {
                line, ok := dashTodoEmptyLine[q.ID]
                if !ok {
                        line = [2]string{"No tasks yet.", "هنوز کاری نیست."}
                }
                taskRows = `<li class="dash-todo-empty"><span class="dash-todo-empty-text">` + t(lang, line[0], line[1]) + `</span></li>`
        }
        if overflow > 0 {
                more := strings.ReplaceAll(t(lang, "+{n} more on the board", "+{n} مورد دیگر در برد"), "{n}", num10(lang, overflow))
                taskRows += `<li class="dash-todo-more-row"><a class="dash-todo-more dash-todo-more-link" href="/to-do-list#Q` + fmt.Sprintf("%d", q.ID) + `" title="` +
                        t(lang, "Open this box on the board", "این جعبه را در برد باز کن") + `">` + more + ` ` + iconCls("arrow-up-right", "icon") + `</a></li>`
        }

        // The accent attr (a user-picked accent renders; the default is neutral).
        accentAttr := ""
        if accent != "" {
                accentAttr = ` style="--dash-q-accent: var(--` + accent + `)"`
        }

        // The popover's swatch set (the sixteen + the none arm).
        swatches := ""
        for _, tok := range dashAccents {
                sel := ""
                if accent == tok {
                        sel = " is-selected"
                }
                swatches += `<button type="button" class="dash-style-swatch` + sel + `" data-dash-accent="` + tok + `" style="--sw: var(--` + tok + `)" aria-label="` + tok + `" title="` + tok + `"></button>`
        }
        noneSel := ""
        if accent == "" {
                noneSel = " is-selected"
        }

        // The emoji row (the full-library button + the minimalist none).
        noneIconSel := ""
        if iconID == "none" {
                noneIconSel = " is-selected"
        }
        qname := name
        addLabel := strings.ReplaceAll(t(lang, "Add task to {name}", "افزودن کار به {name}"), "{name}", qname)

        return `<article class="dash-todo-quadrant" data-dash-quadrant="` + fmt.Sprintf("%d", q.ID) + `" data-dash-name="` + esc(name) + `" draggable="true"` + accentAttr + `>
          <header class="dash-todo-qhead board-col-head">
            <div class="dash-todo-qtitle board-col-title">
              <button type="button" class="dash-todo-style" data-dash-style="` + fmt.Sprintf("%d", q.ID) + `" aria-label="` + t(lang, "Customize quadrant", "شخصی‌سازی بخش") + `" title="` + t(lang, "Customize quadrant", "شخصی‌سازی بخش") + `">` + quadrantGlyph(nilOrString(iconID), q.Icon) + `</button>
              <span class="dash-todo-qcol">
                <strong data-dash-quadrant-name="` + fmt.Sprintf("%d", q.ID) + `" dir="auto">` + esc(name) + `</strong>
                ` + dashQSub(q, hasCustom, custom, lang) + `
              </span>
              <!-- Pen (user request 2026-09-02): appears on hover over the quadrant name,
                   opens the same customize popover (rename + subtitle + icon) as the icon button. -->
              <button type="button" class="dash-todo-pen" data-dash-style="` + fmt.Sprintf("%d", q.ID) + `" aria-label="` + t(lang, "Rename quadrant", "تغییر نام بخش") + `" title="` + t(lang, "Rename quadrant", "تغییر نام بخش") + `">` + icon("pencil") + `</button>
              <!-- Phase 7 item 1 — the popover redesigned per Ali's sketch: نام بخش /
                   زیر عنوان / نماد rows, then ذخیره + لغو as full buttons at the bottom
                   (the old tiny ✓-in-the-input save button is gone). Softer shadow. -->
              <div class="dash-todo-style-pop" data-dash-style-pop="` + fmt.Sprintf("%d", q.ID) + `" hidden>
                <form class="dash-todo-rename-form" data-dash-rename-form="` + fmt.Sprintf("%d", q.ID) + `">
                  <label>` + t(lang, "Section name", "نام بخش") + `<input name="name" value="` + esc(name) + `" maxlength="60" required aria-label="` + t(lang, "Quadrant name", "نام بخش") + `"></label>
                  <label>` + t(lang, "Subtitle", "زیر عنوان") + `<input name="subtitle" value="` + esc(subtitle) + `" maxlength="120" aria-label="` + t(lang, "Quadrant subtitle", "زیرعنوان بخش") + `"></label>
                  <div class="dash-style-emoji-row">
                    <span class="dash-style-lbl">` + t(lang, "Symbol", "نماد") + `</span>
                    <div class="dash-style-icons" role="group" aria-label="` + t(lang, "Choose symbol", "انتخاب نماد") + `"><button type="button" class="dash-style-emoji is-selected dash-icon-open" data-dash-icon-open="` + fmt.Sprintf("%d", q.ID) + `" data-current="` + esc(currentSymbol) + `" aria-label="` + t(lang, "Choose symbol — full emoji library", "انتخاب نماد — کتابخانهٔ کامل ایموجی") + `" title="` + t(lang, "Choose symbol — full emoji library", "انتخاب نماد — کتابخانهٔ کامل ایموجی") + `">` + displaySym(currentSymbol) + `</button><button type="button" class="dash-style-emoji dash-style-empty` + noneIconSel + `" data-dash-icon-empty="` + fmt.Sprintf("%d", q.ID) + `" aria-pressed="" aria-label="` + t(lang, "No icon — minimalist", "بدون نماد — مینیمال") + `" title="` + t(lang, "No icon — minimalist", "بدون نماد — مینیمال") + `">∅</button></div>
                    <!-- S93 (owner round, item 6 — the 16 pastel swatches): immediate PATCH
                         via app.js [data-dash-accent]; 'none' (∅) clears back to neutral.
                         S101 (QA-found, live since S93): the map once shipped UNwrapped —
                         the html tag escapes plain-string interpolations, so the popover
                         rendered a wall of &lt;button&gt; text instead of the 16 swatches
                         (64 escaped tags in /api/dashboard). raw() restores the real
                         buttons; the regression pin lives in dashboard.test.ts. -->
                    <span class="dash-style-lbl">` + t(lang, "Pastel color", "رنگ پاستلی") + `</span>
                    <div class="dash-style-swatches" role="group" aria-label="` + t(lang, "Pastel color", "رنگ پاستلی") + `">` + swatches + `<button type="button" class="dash-style-swatch dash-style-swatch-none` + noneSel + `" data-dash-accent="none" aria-label="` + t(lang, "No color — neutral", "بدون رنگ — خنثی") + `" title="` + t(lang, "No color — neutral", "بدون رنگ — خنثی") + `">∅</button></div>
                    <div class="dash-style-actions">
                      <button type="button" class="dash-style-cancel" data-dash-style-cancel="` + fmt.Sprintf("%d", q.ID) + `">` + t(lang, "Cancel", "لغو") + `</button>
                      <button type="submit" class="dash-style-save-btn">` + t(lang, "Save", "ذخیره") + `</button>
                    </div>
                  </div>
                </form>
              </div>
            </div>
            <!-- S85 (owner redesign instruction #2): the quadrant counter joins the shared
                 board-column header convention — icon + label + PILL COUNT (.board-count),
                 the exact pattern the projects stage columns use. The count keeps its
                 title/aria meaning; app.js's updateDashTaskCounter writes the bare digits
                 into this node after optimistic task changes. Neutral pill by default
                 (2026-09 owner decision: quadrants stay minimal); a user-picked accent
                 tints it via --dash-q-accent.
                 S179 (advisor block 7): the quick-add control MOVES INTO the header's
                 inline-end, beside the count — the corner circle FAB retires (the add
                 control rides where the list's context already sits; same wiring:
                 app.js's delegated [data-dash-quickadd-fab] finds the form via the
                 quadrant ancestor).
                 S187 (owner round — a11y): with the empty strip's text link retired,
                 this ＋ is the quadrant's ONLY add path, so its accessible name carries
                 the quadrant's own (custom) name — "Add task to {name}" — and the title
                 doubles it as the mouse tooltip. -->
            <span class="row dash-todo-qactions"><span class="dash-todo-counter board-count" data-dash-quadrant-count="` + fmt.Sprintf("%d", q.ID) + `" title="` + t(lang, "Active count", "تعداد فعال") + `">` + num10(lang, len(tasks)) + `</span><button type="button" class="dash-todo-fab" data-dash-quickadd-fab="` + fmt.Sprintf("%d", q.ID) + `" aria-label="` + esc(addLabel) + `" title="` + esc(addLabel) + `">` + icon("plus") + `</button></span>
          </header>
          <!-- S183 (depth audit — L2/L3): the list rides in its own .dash-todo-listwrap —
               the fade-edge anchor (mask + progressive-blur overlay live on the wrapper,
               the scroll stays on the list itself; app.js toggles .can-scroll/.fade-top/
               .fade-bottom from the list's scroll geometry). -->
          <div class="dash-todo-listwrap">
          <ul class="dash-todo-list">
            ` + taskRows + `
          </ul>
          </div>
          <!-- 2026-09-06 (k) user request: the quick-add moved OUT of the customize
               popover into its own revealed row (S179: the trigger now lives in the
               card header — this form reveals under the header, Enter adds via the
               sadhana quadrant API + refreshes the dashboard main). -->
          <form class="dash-quickadd" data-dash-quickadd-form="` + fmt.Sprintf("%d", q.ID) + `" hidden>
            <label class="sr-only" for="dash-qa-` + fmt.Sprintf("%d", q.ID) + `">` + t(lang, "Add task…", "افزودن کار…") + `</label>
            <input id="dash-qa-` + fmt.Sprintf("%d", q.ID) + `" name="title" required maxlength="255" autocomplete="off" placeholder="` + t(lang, "Add task…", "افزودن کار…") + `">
          </form>
        </article>`
}

// dashQSub renders the quadrant subtitle span (dashboard.ts:410-412):
// present when the stored row pins a blank OR the default is non-empty.
func dashQSub(q quadrant, hasCustom bool, custom dashTodoQuadrant, lang string) string {
        subtitle := ""
        if hasCustom {
                subtitle = custom.Subtitle
        } else if lang == "fa" {
                subtitle = q.SubtitleFa
        } else {
                subtitle = q.SubtitleEn
        }
        if subtitle == "" {
                return ""
        }
        return `<span class="dash-todo-qsub" data-dash-quadrant-sub="` + fmt.Sprintf("%d", q.ID) + `">` + esc(subtitle) + `</span>`
}

// nilOrString is a nil-safe *string deref for the glyph call sites.
func nilOrString(s string) *string {
        if s == "" {
                return nil
        }
        return &s
}

// displaySym renders the emoji-row button's face: the symbol or the em dash.
func displaySym(sym string) string {
        if sym == "" {
                return "—"
        }
        return sym
}

// dashTodoSection is todoSection (dashboard.ts:511-560): the To-Do panel —
// the Today chips (overdue/pinned/solved-this-week), the head with the
// long date, the quadrant grid (the stored order), the swipe hint + dots.
//
// solvedWeek rides the fragment's honest degradation (0 — the hurdles table
// unmirrored; the chip renders only when > 0).
func dashTodoSection(tasksByQ map[int][]*dashTodoTask, names map[int]dashTodoQuadrant, notes map[string]*dashTodoNote, order []int, lang, cal, todayIso string, overdue, pinned int, solvedWeek int) string {
	dateLabel := dashFormatDateLong(todayIso, cal)
chips := ""
	if overdue > 0 {
		chips += `<span class="dash-today-chip dash-today-overdue" title="` + t(lang, "Overdue", "گذشته") + `">` + icon("alert") + ` ` + num10(lang, overdue) + ` ` + t(lang, "overdue", "گذشته") + `</span>`
	}
	if pinned > 0 {
		chips += `<span class="dash-today-chip dash-today-pinned" title="` + t(lang, "Pinned", "سنجاق‌شده") + `">` + icon("pin") + ` ` + num10(lang, pinned) + `</span>`
	}
	if solvedWeek > 0 {
		chips += `<span class="dash-today-chip dash-today-done" title="` + t(lang, "Solved this week", "حل‌شده این هفته") + `">` + icon("check") + ` ` + num10(lang, solvedWeek) + ` ` + t(lang, "this week", "این هفته") + `</span>`
	}
	chipRow := ""
	if chips != "" {
		chipRow = `<div class="dash-today-strip" role="status">` + chips + `</div>`
	}
	cards := ""
	for _, q := range orderedQuadrants(order) {
		cards += dashTodoCard(q, tasksByQ[q.ID], names, notes, lang)
	}
	swipeArrow := "›"
	if lang == "fa" {
		swipeArrow = "‹"
	}
	return `<section class="dash-todo-section" id="dashboard-todo">
        <!-- S183 (the depth audit — the owner's 4-layer model, L2 realized): the section
             head moves INSIDE the panel card as a header strip + hairline divider — the
             title lives on the same surface it names, not floating on the page canvas
             (reverses the S179 block-5 above-card call; the audit measured the loudest
             ink on the deepest layer and called it). app.js's initCollapseButtons wiring
             keys off [data-dash-collapse] + the section id — untouched. -->
        <div class="dash-todo-panel card">
        <header class="dash-todo-head dash-sec-head">
          <h2 class="dash-sec-title">` + t(lang, "To-Do List", "لیست کارها") + ` <time class="dash-todo-date" datetime="` + todayIso + `">` + dateLabel + `</time></h2>
          ` + chipRow + `
          <span class="dash-sec-actions">
            <a class="dash-sec-link" href="/to-do-list">` + t(lang, "Go to to-do list", "رفتن به لیست کارها") + ` ` + iconCls("arrow-right", "icon arrow") + `</a>
            <button type="button" class="dash-collapse-btn" data-dash-collapse="dashboard-todo" aria-label="` + t(lang, "Collapse section", "جمع کردن بخش") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>
          </span>
        </header>
        <!-- Session-12 (2026-09-15, user request): ≤720px the grid is a SWIPE CAROUSEL —
             one full-width quadrant per slide. .dash-quad-wrap anchors the one-time swipe
             hint; the dot row below is built by app.js from the rendered quadrants
             (data-dash-name) and re-built after every htmx refresh of main.shell-dash.
             S182 (owner: "add a background for to-do list section, like the one quick
             note has"): the section body joins the Quick Notebook's card grammar — ONE
             .card panel wrapping the quadrant board. S183: the head strip rides INSIDE
             the panel (its first child, above the hairline); the phone dots stay BELOW
             the panel (they index the carousel, they are not part of its surface). -->
        <div class="dash-quad-wrap">
            <div class="dash-todo-grid" data-dash-quadrants>
              ` + cards + `
            </div>
            <div class="dash-swipe-hint" data-dash-swipe-hint aria-hidden="true"><span>` + t(lang, "Swipe for more sections", "برای بخش‌های دیگر بکشید") + `</span><span aria-hidden="true">` + swipeArrow + `</span></div>
          </div>
        </div>
        <div class="dash-quad-dots" data-dash-quad-dots role="tablist" aria-label="` + t(lang, "To-do sections", "بخش‌های کارها") + `"></div>
      </section>`
}
