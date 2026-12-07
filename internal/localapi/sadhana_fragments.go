package localapi

// sadhana_fragments.go — the S19 fragment renders, ported STRING-FOR-STRING
// from the server (the parity source):
//
//   - GET /api/sadhana/rename/:q   quadrants.ts:95-115 (the rename form)
//   - GET /api/sadhana/focus/:q    fragments.ts:124-154 (focusZone) with
//     the shared render stack: taskCardHtml + sadhanaTaskControls
//     (sadhana-task-controls.ts:61-187), datePickerMarkup
//     (fragments.ts:86-119), deadlineHtml + recurBadge + tagChips
//     (render.ts:43-103)
//
// Every template below preserves the server's own whitespace (the template
// literals' newlines + indents) — the differential battery compares the
// fragments BYTE-EXACT (rule 6), and the fixtures pin them.

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

// zone is render.ts's zone wrapper (the htmx swap target).
func zoneHTML(inner string) string {
	return `<div class="sadhana-zone" id="sadhana-zone">` + inner + `</div>`
}

// serveSadhanaRename is GET /api/sadhana/rename/:q (quadrants.ts:95-115):
// the inline rename form — the quadrant's custom name/subtitle (icon +
// accent ride the style popover, not this form) with the restore-default
// arm only when a custom row exists.
func (reg *Registry) serveSadhanaRename(w http.ResponseWriter, r *http.Request, q int) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	// The custom row read (quadrants.ts:99): name + subtitle only.
	var name string
	var sub sql.NullString
	hasRow := false
	err = reg.store.DB().QueryRowContext(ctx,
		`SELECT name, subtitle FROM sadhana_quadrant_names WHERE user_id = ? AND quadrant = ?`, user, q).
		Scan(&name, &sub)
	if err == nil {
		hasRow = true
	} else if err != sql.ErrNoRows {
		http.Error(w, "localapi: sadhana rename", http.StatusInternalServerError)
		return
	}
	customSub := nullStr(sub)
	var meta quadrant
	for _, qq := range quadrantsAll {
		if qq.ID == q {
			meta = qq
		}
	}
	lang := bctx.lang

	var b strings.Builder
	b.WriteString(`<div class="sadhana-zone" id="sadhana-zone"><section class="sadhana-rename card" data-quadrant="` + strconv.Itoa(q) + `">
      <h3 class="row"><span class="sadhana-qicon">` + icon(meta.Glyph) + `</span> ` + t(lang, "Rename this quadrant", "تغییر نام این بخش") + `</h3>
      <form class="column" hx-patch="/api/sadhana/quadrants/` + strconv.Itoa(q) + `" hx-target="closest .sadhana-zone" hx-swap="outerHTML">
        <input name="name" value="` + esc(name) + `" maxlength="60" required placeholder="` + esc(nameFor(map[int64]string{}, meta, lang)) + `" aria-label="` + t(lang, "New name", "نام جدید") + `">
        <input name="subtitle" value="` + esc(customSub) + `" maxlength="120" placeholder="` + t(lang, "Subtitle (optional)", "زیرعنوان (اختیاری)") + `" aria-label="` + t(lang, "Subtitle (optional)", "زیرعنوان (اختیاری)") + `">
        <div class="row">
          `)
	if hasRow {
		b.WriteString(`<button type="button" class="ghost" hx-patch="/api/sadhana/quadrants/` + strconv.Itoa(q) + `" hx-vals='{"name":null,"subtitle":null}' hx-target="closest .sadhana-zone" hx-swap="outerHTML">` + t(lang, "Restore default", "بازنشانی نام") + `</button>`)
	}
	b.WriteString(`
          <button type="button" class="ghost" hx-get="/api/sadhana" hx-target="closest .sadhana-zone" hx-swap="outerHTML">` + t(lang, "Cancel", "انصراف") + `</button>
          <button>` + t(lang, "Save", "ذخیره") + `</button>
        </div>
      </form>
    </section></div>`)
	serveHTML(w, b.String())
}

// serveSadhanaFocus is GET /api/sadhana/focus/:q (fragments.ts:124-154):
// the full-screen quadrant view — the quadrant header, the focus add form
// (with the deadline picker + the tag checkboxes), the open list, and the
// collapsed done section.
func (reg *Registry) serveSadhanaFocus(w http.ResponseWriter, r *http.Request, q int) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	bctx, ok := reg.loadSadhanaCtx(ctx)
	if !ok {
		notFound(w)
		return
	}
	d, err := loadSadhanaAll(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: sadhana focus", http.StatusInternalServerError)
		return
	}
	serveHTML(w, focusZoneHTML(q, d, bctx))
}

// focusZoneHTML is focusZone (fragments.ts:124-154).
func focusZoneHTML(q int, d *sdBoardData, c sadhanaCtx) string {
	lang, cal, tz := c.lang, c.cal, c.tz
	var meta quadrant
	for _, qq := range quadrantsAll {
		if qq.ID == q {
			meta = qq
		}
	}
	name := sdQName(d, meta, lang)
	openList := orderedTasks(d.tasks, int64(q), false)
	doneList := orderedTasks(d.tasks, int64(q), true)

	// The tag checkbox row (the add form's tag chips).
	var tagChipsAll strings.Builder
	for _, tg := range sadhanaTags {
		tagChipsAll.WriteString(`<label class="chip sadhana-tag focus-tag"><input type="checkbox" name="tags" value="` + tg.ID + `" hidden>` + tg.Icon + ` ` + t(lang, tg.En, tg.Fa) + `</label>`)
	}

	var b strings.Builder
	// zoneHTML's shape is inlined: the wrapper's OPEN rides the first
	// WriteString and its CLOSE the last — the conditional card sections
	// hold the middle.
	b.WriteString(`<div class="sadhana-zone" id="sadhana-zone"><section class="sadhana-focus" data-quadrant="` + strconv.Itoa(q) + `">
    <header class="sadhana-qhead row spread">
      <div class="sadhana-qtitle"><span class="sadhana-qicon">` + icon(meta.Glyph) + `</span><div><strong>` + esc(name) + `</strong><span class="muted small"> ` + t(lang, meta.SubtitleEn, meta.SubtitleFa) + `</span></div></div>
      <button type="button" class="ghost" data-focus-close aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
    </header>
    <form class="sadhana-focusadd card" hx-post="/api/sadhana/tasks" hx-target="closest .sadhana-zone" hx-swap="outerHTML">
      <input type="hidden" name="quadrant" value="` + strconv.Itoa(q) + `">
      <input type="hidden" name="focus" value="true">
      <div class="row wrap">
        <input name="emoji" value="📌" maxlength="4" data-emoji aria-label="` + t(lang, "Emoji", "ایموجی") + `">
        <input name="title" required maxlength="255" placeholder="` + t(lang, "Add task…", "افزودن کار…") + `" autocomplete="off">
        <button class="qa-btn" aria-label="` + t(lang, "Add", "افزودن") + `">` + icon("plus") + `</button>
      </div>
      <div class="focus-tags row wrap">` + tagChipsAll.String() + `</div>
      ` + datePickerMarkup(lang, cal, "", "", "") + `
    </form>
    <ul class="sadhana-list">
      `)
	if len(openList) == 0 {
		b.WriteString(`<li class="sadhana-empty muted">` + t(lang, "No tasks yet", "هنوز کاری نیست") + `</li>`)
	}
	for _, task := range openList {
		b.WriteString(taskCardHTML(task, d, lang, tz, cal))
	}
	b.WriteString(`
    </ul>
    `)
	if len(doneList) > 0 {
		b.WriteString(`<details class="sadhana-done"><summary>` + tv(lang, "{n} completed", "{n} انجام شد", map[string]string{"{n}": num10(lang, len(doneList))}) + `</summary><ul class="sadhana-donelist">`)
		for _, task := range doneList {
			b.WriteString(taskCardHTML(task, d, lang, tz, cal))
		}
		b.WriteString(`</ul></details>`)
	}
	b.WriteString(`
  </section></div>`)
	return b.String()
}

// tv is trL's vars arm (the {n} counters): fill AFTER the language pick,
// exactly like lib/i18n.ts's fill().
func tv(lang, en, fa string, vars map[string]string) string {
	s := t(lang, en, fa)
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

// taskCardHTML is taskCardHtml (render.ts:100-103) — the li wrapper with
// the metaHtml + titleBadgesHtml passed into the controls renderer.
func taskCardHTML(task sdTask, d *sdBoardData, lang, tz, cal string) string {
	tags := d.tags[task.ID]
	notes := d.notes[task.ID]
	metaHTML := deadlineHTML(task, lang, tz, cal) + tagChipsHTML(tags, lang)
	titleBadges := ""
	if task.Pinned == 1 {
		titleBadges += ` <span class="pin-badge">` + iconCls("pin", "icon") + `</span>`
	}
	titleBadges += recurBadgeHTML(task, lang)
	draggable := ""
	if task.Done != 1 {
		draggable = ` draggable="true"`
	}
	doneCls := ""
	if task.Done == 1 {
		doneCls = "done"
	}
	pinCls := ""
	if task.Pinned == 1 {
		pinCls = "pinned"
	}
	return `<li class="sadhana-card ` + doneCls + ` ` + pinCls + ` p-` + task.Progress + `" data-task-id="` + esc(task.ID) + `" data-done="` + strconv.FormatInt(task.Done, 10) + `" data-tags="` + strings.Join(tags, " ") + `"` + draggable + `>
    ` + sadhanaTaskControls(task, tags, notes, lang, tz, metaHTML, titleBadges, noteTotal(d, task.ID)) + `
  </li>`
}

// deadlineHTML is deadlineHtml (render.ts:43-57).
func deadlineHTML(task sdTask, lang, tz, cal string) string {
	if task.Fuzzy.Valid && task.Fuzzy.String != "" {
		for _, f := range fuzzyLabel {
			if f.ID == task.Fuzzy.String {
				return `<span class="deadline fuzzy">` + t(lang, f.En, f.Fa) + `</span>`
			}
		}
	}
	if !task.DueDate.Valid || task.DueDate.String == "" {
		return ""
	}
	today := todayIn(tz)
	overdue := task.Done == 0 && task.DueDate.String < today
	overdueCls := ""
	overdueBadge := ""
	if overdue {
		overdueCls = "overdue"
		overdueBadge = ` <span class="overdue-badge">` + iconCls("alert", "icon") + ` ` + t(lang, "Overdue", "دیر شده") + `</span>`
	}
	timePart := ""
	if task.DueTime.Valid && task.DueTime.String != "" {
		timePart = ` <span class="deadline-time">` + iconCls("clock", "icon") + esc(task.DueTime.String) + `</span>`
	}
	date := formatDate(task.DueDate.String, cal, lang)
	return `<span class="deadline ` + overdueCls + `">` + iconCls("calendar", "icon") + ` ` + date + timePart + `</span>` + overdueBadge
}

// recurBadgeHTML is recurBadge (render.ts:59-85) — the label per type, the
// weekly weekday list, the fa digits for the ndays/monthly counts.
func recurBadgeHTML(task sdTask, lang string) string {
	if task.Recurring != 1 || !task.RecurType.Valid || task.RecurType.String == "" {
		return ""
	}
	cfg := task.RecurConfig
	var label string
	switch task.RecurType.String {
	case "daily":
		label = t(lang, "Daily", "روزانه")
	case "weekly":
		if cfg != "" {
			daysEn := []string{}
			daysFa := []string{}
			for _, part := range strings.Split(cfg, ",") {
				n, err := strconv.Atoi(strings.TrimSpace(part))
				if err != nil || n < 0 || n > 6 {
					continue
				}
				daysEn = append(daysEn, []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}[n])
				daysFa = append(daysFa, []string{"دوشنبه", "سه‌شنبه", "چهارشنبه", "پنج‌شنبه", "جمعه", "شنبه", "یکشنبه"}[n])
			}
			joined := strings.Join(daysEn, "·")
			if joined == "" {
				joined = "—"
			}
			joinedFa := strings.Join(daysFa, "·")
			if joinedFa == "" {
				joinedFa = "—"
			}
			label = t(lang, joined, joinedFa)
		} else {
			label = t(lang, "Never", "هرگز")
		}
	case "ndays":
		n := cfg
		if n == "" {
			n = "7"
		}
		if lang == "fa" {
			n = faDigits(n)
		}
		label = tv(lang, "Every {n}d", "هر {n} روز", map[string]string{"{n}": n})
	case "monthly":
		n := cfg
		if n == "" {
			n = "1"
		}
		if lang == "fa" {
			n = faDigits(n)
		}
		label = tv(lang, "On the {n}th", "روز {n} هر ماه", map[string]string{"{n}": n})
	}
	return ` <span class="recur-badge" title="` + t(lang, "Recurring", "تکرارشونده") + `">` + iconCls("repeat", "icon") + ` ` + esc(label) + `</span>`
}

// tagChipsHTML is tagChips (render.ts:87-88) — the meta line's tag chips.
func tagChipsHTML(tags []string, lang string) string {
	var b strings.Builder
	for _, tg := range tags {
		for _, def := range sadhanaTags {
			if def.ID == tg {
				b.WriteString(`<span class="chip sadhana-tag" data-tag="` + def.ID + `">` + def.Icon + ` ` + t(lang, def.En, def.Fa) + `</span>`)
			}
		}
	}
	return b.String()
}

// datePickerMarkup is datePickerMarkup (fragments.ts:86-119) — the deadline
// picker's markup with the preset chips + the exact-date selects. The focus
// add form renders the EMPTY variant (fuzzy/date/time all unset).
func datePickerMarkup(lang, cal, fuzzy, dueDate, dueTime string) string {
	var presets strings.Builder
	for _, f := range fuzzyLabel {
		active := ""
		checked := ""
		if fuzzy == f.ID {
			active = "active"
			checked = "checked"
		}
		// The JS: class="chip dp-preset ${active}" + value="${k}" ${checked} hidden
		// — the spaces ride the literal; empty conditionals leave them trailing.
		presets.WriteString(`<label class="chip dp-preset ` + active + `"><input type="radio" name="dp-preset" value="` + f.ID + `" ` + checked + ` hidden>` + t(lang, f.En, f.Fa) + `</label>`)
	}
	label := t(lang, "Set deadline…", "تعیین مهلت…")
	if fuzzy != "" {
		for _, f := range fuzzyLabel {
			if f.ID == fuzzy {
				label = t(lang, f.En, f.Fa)
			}
		}
	} else if dueDate != "" {
		timePart := ""
		if dueTime != "" {
			timePart = ` ` + iconCls("clock", "icon") + esc(dueTime)
		}
		label = iconCls("calendar", "icon") + ` ` + formatDate(dueDate, cal, lang) + timePart
	}
	return `<div class="dp" data-dp data-cal="` + cal + `" data-lang="` + lang + `">
    <input type="hidden" name="fuzzy" data-dp-fuzzy value="` + esc(fuzzy) + `">
    <input type="hidden" name="due_date" data-dp-date value="` + esc(dueDate) + `">
    <input type="hidden" name="due_time" data-dp-time value="` + esc(dueTime) + `">
    <button type="button" class="ghost dp-trigger" data-dp-open>` + iconCls("calendar", "icon") + ` <span data-dp-label>` + esc(label) + `</span></button>
    <div class="dp-pop" data-dp-pop hidden>
      <div class="row wrap dp-tabs">
        <button type="button" class="chip dp-tab active" data-dp-tab="presets">` + t(lang, "Quick pick", "انتخاب سریع") + `</button>
        <button type="button" class="chip dp-tab" data-dp-tab="exact">` + t(lang, "Pick date", "انتخاب تاریخ") + `</button>
      </div>
      <div class="dp-presets row wrap" data-dp-panel="presets">` + presets.String() + `</div>
      <div class="dp-exact column" data-dp-panel="exact" hidden>
        <div class="row wrap">
          <select data-dp-year aria-label="` + t(lang, "Year", "سال") + `"></select>
          <select data-dp-month aria-label="` + t(lang, "Month", "ماه") + `"></select>
          <select data-dp-day aria-label="` + t(lang, "Day", "روز") + `"></select>
        </div>
        <div class="row wrap">
          <input type="time" data-dp-time-input aria-label="` + t(lang, "Time (optional)", "ساعت (اختیاری)") + `">
          <button type="button" class="ghost" data-dp-clear>✕ ` + t(lang, "Clear", "پاک کردن") + `</button>
          <button type="button" class="btn" data-dp-ok>` + t(lang, "Confirm", "تأیید") + `</button>
        </div>
      </div>
    </div>
  </div>`
}

// sdState is one sadhanaTaskControls' progress state row.
var sdStates = []struct {
	ID, En, Fa, Tone string
}{
	{"untouched", "Not started", "شروع نشده", "info"},
	{"in_progress", "In progress", "در حال انجام", "success"},
	{"on_hold", "On hold", "معلق", "warning"},
}

// sadhanaTaskControls is the card renderer (sadhana-task-controls.ts:61-187)
// — the R10 redesign's two-region card: the always-visible row (drag handle,
// title + badges, the three progress dots, the state label, the checkbox)
// and the hidden expand section (the actions panel + the notes panel with
// the latest-k-of-n truncation hint).
func sadhanaTaskControls(task sdTask, tags []string, notes []sdNote, lang, tz, metaHTML, titleBadgesHTML string, noteTotal int) string {
	current := sdStates[0]
	for _, st := range sdStates {
		if st.ID == task.Progress {
			current = st
		}
	}
	done := task.Done == 1
	count := len(notes)
	total := noteTotal
	metaLine := ""
	if metaHTML != "" {
		metaLine = `<div class="sadhana-meta-line">` + metaHTML + `</div>`
	}

	// The progress dots (done → none).
	var dotsHTML strings.Builder
	if !done {
		for _, st := range sdStates {
			isCurrent := current.ID == st.ID
			// The JS: class="task-status-dot status-${tone} ${isCurrent ? 'is-current' : ''}"
			// — the space rides the literal; an empty conditional leaves it trailing.
			isCur := ""
			if isCurrent {
				isCur = "is-current"
			}
			dotsHTML.WriteString(`<button type="button" class="task-status-dot status-` + st.Tone + ` ` + isCur + `" data-task-progress="` + st.ID + `" data-task-id="` + esc(task.ID) + `" aria-pressed="` + boolJSON(isCurrent) + `" aria-label="` + t(lang, st.En, st.Fa) + `" title="` + t(lang, st.En, st.Fa) + `"><span aria-hidden="true"></span></button>`)
		}
	}

	// The state selector options (done → none).
	var stateOptionsHTML strings.Builder
	for _, st := range sdStates {
		isCurrent := current.ID == st.ID
		// The JS: class="sadhana-state-option ${isCurrent ? 'is-current' : ''} status-${tone}"
		// — both spaces ride the literal (an empty conditional leaves two).
		isCur := ""
		if isCurrent {
			isCur = "is-current"
		}
		stateOptionsHTML.WriteString(`<button type="button" class="sadhana-state-option ` + isCur + ` status-` + st.Tone + `" data-task-progress="` + st.ID + `" data-task-id="` + esc(task.ID) + `" aria-pressed="` + boolJSON(isCurrent) + `" title="` + t(lang, st.En, st.Fa) + `"><span class="sadhana-state-dot" aria-hidden="true"></span><span>` + t(lang, st.En, st.Fa) + `</span></button>`)
	}

	// The notes list (numbered, click-to-edit) + the truncation hint.
	var noteItems strings.Builder
	if count > 0 {
		for i, note := range notes {
			legacyAttr := ""
			if note.Legacy {
				legacyAttr = `data-note-legacy-task="` + esc(task.ID) + `"`
			}
			noteItems.WriteString(`<li class="task-note-item">
          <span class="task-note-num" aria-hidden="true">` + num10(lang, i+1) + `.</span>
          <div class="task-note-copy">
            <time datetime="` + esc(note.CreatedAt) + `">` + esc(noteDate(note.CreatedAt, lang, tz)) + `</time>
            <button type="button" class="task-note-text" data-task-note-edit="` + esc(note.ID) + `" title="` + t(lang, "Edit note", "ویرایش یادداشت") + `">` + esc(note.Text) + `</button>
          </div>
          <button type="button" class="ghost task-note-delete" data-task-note-delete="` + esc(note.ID) + `" ` + legacyAttr + ` aria-label="` + t(lang, "Delete note", "حذف یادداشت") + `" title="` + t(lang, "Delete note", "حذف یادداشت") + `">` + icon("x") + `</button>
        </li>`)
		}
	} else {
		noteItems.WriteString(`<li class="task-notes-empty muted">` + t(lang, "No notes yet", "هنوز یادداشتی نیست") + `</li>`)
	}
	truncationHint := ""
	if total > count {
		truncationHint = `<p class="task-notes-truncated">` + tv(lang, "Showing the latest {k} of {n} notes", "آخرین {k} یادداشت از {n}", map[string]string{"{k}": num10(lang, count), "{n}": num10(lang, total)}) + `</p>`
	}

	// The actions panel (done → only Delete).
	editBtn := ""
	addNoteBtn := ""
	changeStateBtn := ""
	if !done {
		editBtn = `<button type="button" class="sadhana-action" data-task-edit-open="` + esc(task.ID) + `" aria-expanded="false" aria-controls="task-edit-` + esc(task.ID) + `" aria-label="` + t(lang, "Edit", "ویرایش") + `" title="` + t(lang, "Edit", "ویرایش") + `">` + icon("pencil") + `<span>` + t(lang, "Edit", "ویرایش") + `</span></button>`
		addNoteBtn = `<button type="button" class="sadhana-action" data-task-note-focus="` + esc(task.ID) + `" aria-controls="task-notes-` + esc(task.ID) + `" aria-label="` + t(lang, "Add note", "افزودن یادداشت") + `" title="` + t(lang, "Add note", "افزودن یادداشت") + `">` + icon("plus") + `<span>` + t(lang, "Add note", "افزودن یادداشت") + `</span></button>`
		changeStateBtn = `<button type="button" class="sadhana-action" data-state-selector-open="` + esc(task.ID) + `" aria-expanded="false" aria-controls="task-state-` + esc(task.ID) + `" aria-label="` + t(lang, "Change state", "تغییر وضعیت") + `" title="` + t(lang, "Change state", "تغییر وضعیت") + `">` + icon("flag") + `<span>` + t(lang, "Change state", "تغییر وضعیت") + `</span></button>`
	}
	deleteBtn := `<button type="button" class="sadhana-action danger" data-sadhana-delete="` + esc(task.ID) + `" aria-label="` + t(lang, "Delete", "حذف") + `" title="` + t(lang, "Delete", "حذف") + `">` + icon("trash") + `<span>` + t(lang, "Delete", "حذف") + `</span></button>`

	// The state-label button (done → the neutral Done span).
	stateLabelBtn := ""
	if done {
		stateLabelBtn = `<span class="sadhana-state-label is-done"><span class="task-status-label">` + t(lang, "Done", "انجام شد") + `</span></span>`
	} else {
		stateLabelBtn = `<button type="button" class="sadhana-state-label" data-state-selector-open="` + esc(task.ID) + `" aria-expanded="false" aria-controls="task-state-` + esc(task.ID) + `" aria-label="` + t(lang, "Change state", "تغییر وضعیت") + `" title="` + t(lang, "Change state", "تغییر وضعیت") + `"><span class="task-status-label">` + t(lang, current.En, current.Fa) + `</span>` + iconCls("more-h", "icon") + `</button>`
	}

	// The emoji spacer (the default 📌 counts as none).
	var emoji string
	if task.Emoji != "" && task.Emoji != "📌" {
		emoji = `<span class="sadhana-emoji">` + esc(task.Emoji) + `</span>`
	} else {
		emoji = `<span class="sadhana-emoji is-none" aria-hidden="true"></span>`
	}

	completeLabel := t(lang, "Complete", "انجام شد")
	if done {
		completeLabel = t(lang, "Mark open", "باز کردن")
	}
	completeIcon := "unchecked"
	if done {
		completeIcon = "check"
	}
	stateOptionsInner := ""
	if !done {
		stateOptionsInner = stateOptionsHTML.String()
	}

	return `<div class="sadhana-card-row" data-sadhana-toggle="` + esc(task.ID) + `">
    <span class="sadhana-drag-handle" aria-hidden="true" title="` + t(lang, "Drag to reorder", "برای جابه‌جایی بکشید") + `">` + iconCls("more-h", "icon") + `</span>
    <div class="sadhana-card-main">
      <div class="sadhana-title-wrap">
        <div class="sadhana-title">` + emoji + `<span data-task-title="` + esc(task.ID) + `">` + esc(task.Title) + `</span>` + titleBadgesHTML + `</div>
        <form class="task-inline-edit" id="task-edit-` + esc(task.ID) + `" data-task-edit-form="` + esc(task.ID) + `" hidden>
          <input type="text" name="title" value="` + esc(task.Title) + `" maxlength="255" required aria-label="` + t(lang, "Task title", "عنوان کار") + `">
          <button type="submit" aria-label="` + t(lang, "Save task", "ذخیره کار") + `" title="` + t(lang, "Save task", "ذخیره کار") + `">` + icon("check") + `</button>
          <button type="button" class="ghost" data-task-edit-cancel="` + esc(task.ID) + `" aria-label="` + t(lang, "Cancel editing", "لغو ویرایش") + `" title="` + t(lang, "Cancel editing", "لغو ویرایش") + `">` + icon("x") + `</button>
          <span class="task-edit-error" role="alert" hidden>` + t(lang, "Title cannot be empty", "عنوان نمی‌تواند خالی باشد") + `</span>
        </form>
        ` + metaLine + `
      </div>
    </div>
    <div class="sadhana-card-side">
      <span class="sadhana-progress-dots task-status-track" role="group" aria-label="` + t(lang, "Progress status", "وضعیت پیشرفت") + `">` + dotsHTML.String() + `</span>
      ` + stateLabelBtn + `
      <button type="button" class="toggle" data-task-complete="` + esc(task.ID) + `" data-task-done="` + strconv.FormatInt(task.Done, 10) + `" aria-label="` + esc(completeLabel) + `" title="` + esc(completeLabel) + `">` + icon(completeIcon) + `</button>
    </div>
    <div class="sadhana-state-selector" id="task-state-` + esc(task.ID) + `" data-state-selector="` + esc(task.ID) + `" hidden>` + stateOptionsInner + `</div>
  </div>
  <div class="sadhana-card-expand" data-sadhana-expand="` + esc(task.ID) + `" hidden>
    <div class="sadhana-actions-panel">
      ` + editBtn + `
      ` + addNoteBtn + `
      ` + changeStateBtn + `
      ` + deleteBtn + `
    </div>
    <section class="sadhana-notes-panel task-notes-panel" id="task-notes-` + esc(task.ID) + `" data-task-notes-panel="` + esc(task.ID) + `">
      <header class="sadhana-notes-head">
        <span class="sadhana-notes-title">` + iconCls("clipboard", "icon") + `<span>` + t(lang, "Notes", "یادداشت‌ها") + `</span></span>
        <span class="task-note-badge" data-task-note-badge aria-hidden="true">` + num10(lang, total) + `</span>
      </header>
      ` + truncationHint + `
      <ol class="task-notes-list">` + noteItems.String() + `</ol>
      <form class="task-note-add-form" data-task-note-form="` + esc(task.ID) + `">
        <textarea name="text" maxlength="500" rows="2" required placeholder="` + t(lang, "Add a note…", "افزودن یادداشت…") + `" aria-label="` + t(lang, "New note", "یادداشت جدید") + `"></textarea>
        <button type="submit" aria-label="` + t(lang, "Add note", "افزودن یادداشت") + `" title="` + t(lang, "Add note", "افزودن یادداشت") + `">` + icon("plus") + `</button>
      </form>
    </section>
  </div>`
}

// nameFor lives in sadhana.go (the names map read).
