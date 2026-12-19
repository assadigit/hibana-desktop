package localapi

// quicknotes_widget_render.go — M9b: the #notebook widget's DASHBOARD
// variant, ported byte-exact from quicknotes-helpers.ts's notebookHtml
// dashboard branch (:433-480) + dashNoteCard (:333-394) — decision 141's
// own render: the compact card (the fixed layout — the ⚙ view controls
// stay on the whiteboard), the composer, the 5-most-recent wrap row, the
// "View all (N)" foot. Parity source: the repo's own file @ the pin.
//
// M35/S2 (the M34 consumption, D-170's lane law): the twin adopts the web
// round's new compact markup VERBATIM — dashNoteDots (:309) + the pencil
// (the modal editor's own trigger) + the data-raw carrier (the archive rows'
// own pattern) + the face-aware URLs (the picker trigger's &dashboard=1 +
// the attach widget's dashboard echo).

import (
	"strings"
)

// notebookDashHTML is notebookHtml's dashboard branch (quicknotes-
// helpers.ts:383-433). composerMode "" renders 'note' (the default the
// server's signature carries).
func notebookDashHTML(notes []qnRow, lang string, composerMode string, titles map[string]string, total int) string {
	if composerMode == "" {
		composerMode = "note"
	}
	// block 9: the 5 MOST RECENT — the row is a glance, not the archive
	// (N rides the View all link; the archive dialog browses everything).
	const dashRenderCap = 5
	recent := notes
	if len(recent) > dashRenderCap {
		recent = recent[:dashRenderCap]
	}
	viewAll := ""
	if total > len(recent) {
		n := num10(lang, total)
		viewAll = `<button type="button" class="note-view-all small" data-note-archive title="` + t(lang, "Show all notes", "نمایش همهٔ یادداشت‌ها") + `">` +
			strings.ReplaceAll(t(lang, "View all ({n})", "مشاهده همه ({n})"), "{n}", n) + `</button>`
	} else if total == 0 {
		viewAll = ""
	} else {
		viewAll = `<button type="button" class="note-view-all small" data-note-archive title="` + t(lang, "Show all notes", "نمایش همهٔ یادداشت‌ها") + `">` + t(lang, "View all", "مشاهده همه") + `</button>`
	}
	dirAttr := "auto"
	if lang == "fa" {
		dirAttr = "rtl"
	}
	placeholder := t(lang, "Type a note and press Enter…", "یادداشت را تایپ کن و اینتر را بزن")
	if composerMode == "list" {
		placeholder = t(lang, "Type a task and press Enter…", "وظیفه را تایپ کن و اینتر را بزن")
	}
	noteActive := ""
	listActive := ""
	notePressed := "true"
	listPressed := "false"
	if composerMode == "list" {
		listActive = "active"
		noteActive = ""
		listPressed = "true"
		notePressed = "false"
	} else {
		noteActive = "active"
	}
	cards := ""
	for i := range recent {
		cards += qnDashNoteCard(&recent[i], lang, titles)
	}
	foot := ""
	if viewAll != "" {
		foot = `<div class="dash-note-foot">` + viewAll + `</div>`
	}
	return `<section class="notebook-dash-wrap" id="notebook" aria-labelledby="notebook-dash-h">
      <section class="card notebook notebook-dashboard">
      <div class="dash-notebook-head dash-sec-head">
        <h2 class="dash-sec-title" id="notebook-dash-h">` + t(lang, "Quick Notebook", "یادداشت سریع") + `</h2>
        <!-- S184 (the layout audit, item 4): the head carries the CARD-level link in
             the one "Go to [page]" grammar. The quick notebook's own full surface is
             the Notebook page (/whiteboard.html — nav.whiteboard: "Notebook" /
             «برگه یادداشت»); the vault's /notes.html is a different feature, so the
             link names its ACTUAL destination. The archive count button (the
             column-level "View all" + count vocabulary) moved to the card's foot. -->
        <span class="dash-sec-actions"><a class="dash-sec-link" href="/whiteboard.html">` + t(lang, "Go to notebook", "رفتن به برگه یادداشت") + ` ` + iconCls("arrow-right", "icon arrow") + `</a></span>
      </div>
        <form class="row note-compose" hx-post="/api/notes?dashboard=1" hx-target="#notebook" hx-swap="morph" data-note-compose>
          <label class="note-compose-label" for="note-compose-box">` + t(lang, "Quick note", "یادداشت جدید") + `</label>
          <div class="seg" role="group" aria-label="` + t(lang, "Note mode", "حالت یادداشت") + `">
            <button type="button" class="seg-btn ` + noteActive + `" data-note-mode="note" aria-pressed="` + notePressed + `">` + t(lang, "Note", "یادداشت") + `</button>
            <button type="button" class="seg-btn ` + listActive + `" data-note-mode="list" aria-pressed="` + listPressed + `">` + t(lang, "List", "فهرست") + `</button>
          </div>
          <input type="hidden" name="kind" value="` + composerMode + `">
          <input type="hidden" name="dashboard" value="1">
          <textarea class="note-compose-text" id="note-compose-box" name="content" rows="1" dir="` + dirAttr + `" placeholder="` + placeholder + `" maxlength="20000" autocomplete="off"></textarea>
          <button type="submit" class="qa-btn" aria-label="` + t(lang, "Add", "افزودن") + `" title="` + t(lang, "Add", "افزودن") + `">` + icon("plus") + `</button>
          <ul class="note-draft" hidden></ul>
        </form>
        <div class="note-list dash-note-row">
          ` + cards + `
        </div>
        ` + foot + `
      </section>
    </section>`
}

// qnDashNoteDots is dashNoteDots (quicknotes-helpers.ts:309): the compact
// card's four-dot recolor picker — the DELEGATED fetch shape (data-note-
// color + data-note-id → app.js's one handler: fetch PATCH {color} → the
// notesWidgetUrl() re-GET). The active dot paints the note's own color; the
// inline background + border survive a stale cached stylesheet (the
// colorPickerHtml law); the FA labels are real pairs, not the transliterated
// names. NOTE_COLORS' own order (yellow, green, pink, blue) is the DOM order.
var qnNoteColors = []string{"yellow", "green", "pink", "blue"}

func qnDashNoteDots(n *qnRow, lang string) string {
	label := func(c string) string {
		switch c {
		case "yellow":
			return t(lang, "Yellow", "زرد")
		case "green":
			return t(lang, "Green", "سبز")
		case "pink":
			return t(lang, "Pink", "صورتی")
		default:
			return t(lang, "Blue", "آبی")
		}
	}
	out := `<span class="dash-note-dots" role="group" aria-label="` + t(lang, "Note color", "رنگ یادداشت") + `">`
	for _, c := range qnNoteColors {
		active := ""
		if n.Color == c { // the web's n.color === c — a NULL color paints yellow but shows NO active dot
			active = " active"
		}
		out += `<button type="button" class="color-dot dot-` + c + active + `" data-note-color="` + c + `" data-note-id="` + n.ID + `" aria-label="` + label(c) + `" title="` + label(c) + `" style="background:` + qnNoteColorHex[c] + `;border:1px solid rgb(0 0 0 / 0.18)"></button>`
	}
	return out + `</span>`
}

// qnDashNoteCard is dashNoteCard (quicknotes-helpers.ts:333-394): one
// compact sticky — the move menu + the pencil + the four dots + the delete,
// the markdown render (note) or the list link, the footer chip + day + clock,
// the attach row + the data-raw carrier (the reader's copy source AND the
// modal editor's content field).
func qnDashNoteCard(n *qnRow, lang string, titles map[string]string) string {
	hex := qnNoteColorHex[n.Color]
	if hex == "" {
		hex = qnNoteColorHex["yellow"] // NOTE_COLOR_HEX[n.color] ?? yellow
	}
	color := `--note-color:` + esc(hex)
	colorAttr := `data-note-color="` + esc(colorOf(n)) + `"`
	attached := n.ProjectID != "" && titles[n.ProjectID] != ""
	// S180 (owner block 1): the sticky's stamp speaks the CREATION moment —
	// the day + the clock (formatNoteDay + HH:MM, the runtime's local zone).
	day := qnFormatNoteDay(n.CreatedAt, qnCalendarFor(lang))
	timeHM := qnTimeHM(n.CreatedAt, lang)
	doneCls := ""
	if n.Done == 1 {
		doneCls = " is-note-done"
	}
	// M35 (the M34 consumption): the compact card's own picker trigger is
	// face-flagged (this card only ever renders on the dashboard face — the
	// picker then renders face-aware options) + the raw-text carrier (the
	// archive rows' own esc'd-attribute law). Lists: the title as the leading
	// H1 line only when a title exists (an empty title renders no H1 — the
	// modal's title field opens empty, never prefilled with a fallback label);
	// the items as `- [x]`/`- [ ]` lines — the reader's copy grammar.
	pickerFlag := "&dashboard=1"
	dotPicker := qnDashNoteDots(n, lang)
	rawMd := qnDecodeEntities(n.Content)
	if n.Kind == "list" {
		rawMd = ""
		if n.Title != "" {
			rawMd = "# " + qnDecodeEntities(n.Title) + "\n"
		}
		lines := make([]string, 0, 4)
		for _, it := range qnParseItemsFrag(n.Content) {
			box := " "
			if it.D == 1 {
				box = "x"
			}
			lines = append(lines, "- ["+box+"] "+it.T)
		}
		rawMd += strings.Join(lines, "\n")
	}
	rawAttr := ` data-raw="` + esc(rawMd) + `"`
	acts := `<div class="dash-note-acts">
      <details class="dash-note-move">
        <summary aria-label="` + t(lang, "Move to…", "انتقال به…") + `" title="` + t(lang, "Move to…", "انتقال به…") + `">` + icon("arrow-up-right") + `</summary>
        <div class="dash-note-move-pop">
          <button type="button" data-note-move="idea" data-move-id="` + n.ID + `">` + icon("idea") + `<span>` + t(lang, "Idea", "ایده") + `</span></button>
          <button type="button" data-note-move="todo" data-move-id="` + n.ID + `">` + icon("list-check") + `<span>` + t(lang, "To-do", "کار") + `</span></button>
          <button type="button" class="dash-note-move-project" hx-get="/api/notes/attach-picker?note_id=` + n.ID + pickerFlag + `" hx-target="#attach-` + n.ID + `" hx-swap="innerHTML">` + icon("link") + `<span>` + t(lang, "Project note", "یادداشت پروژه") + `</span></button>
        </div>
      </details>
      <button type="button" class="dash-note-edit" data-note-edit="` + n.ID + `" aria-label="` + t(lang, "Edit note", "ویرایش یادداشت") + `" title="` + t(lang, "Edit note", "ویرایش یادداشت") + `">` + icon("pencil") + `</button>
      ` + dotPicker + `
      <button class="dash-note-x" data-note-delete="` + n.ID + `" aria-label="` + t(lang, "Delete", "حذف") + `" title="` + t(lang, "Delete", "حذف") + `">` + icon("x") + `</button>
    </div>`
	attachRow := ""
	if attached {
		attachRow = qnAttachWidgetHTML(n, titles, lang, true)
	}
	if n.Kind == "note" {
		content := qnDecodeEntities(n.Content)
		return `<div class="note-card note-card-dash` + doneCls + `" id="note-` + n.ID + `" data-kind="note" ` + colorAttr + rawAttr + ` style="` + color + `">
      ` + acts + `
      <div class="note-render markdown-body" dir="auto" data-note-open="` + n.ID + `" title="` + t(lang, "Read the full note", "خواندن کامل یادداشت") + `" role="button" tabindex="0">` + latinRuns(mdRenderMarkdown(content)) + `</div>
      <div class="note-footer"><span class="small note-meta">` + qnDateChip(n, lang) + day + ` ` + timeHM + `</span>` + dashNoteLink(n, titles, lang) + `</div>
      <div class="note-attach" id="attach-` + n.ID + `">` + attachRow + `</div>
    </div>`
	}
	// the LIST card: the title link + the first two items + the count chip.
	items := qnParseItemsFrag(n.Content)
	openN := 0
	for _, it := range items {
		if it.D == 0 {
			openN++
		}
	}
	itemRows := ""
	if len(items) >= 1 {
		itemRows += esc(items[0].T)
	}
	if len(items) >= 2 {
		itemRows += `<br>` + esc(items[1].T)
	}
	listTitle := n.Title
	if listTitle == "" {
		listTitle = t(lang, "List", "فهرست")
	}
	count := strings.ReplaceAll(t(lang, "{n} tasks", "{n} کار"), "{n}", num10(lang, openN))
	return `<div class="note-card note-card-dash` + doneCls + `" id="note-` + n.ID + `" data-kind="list" ` + colorAttr + rawAttr + ` style="` + color + `">
    ` + acts + `
    <a class="dash-note-listlink" href="/whiteboard.html" title="` + t(lang, "Open the notebook", "باز کردن دفترچه") + `">
      <strong class="dash-note-title" dir="auto">` + esc(listTitle) + `</strong>
      <span class="note-render">` + itemRows + `</span>
    </a>
    <div class="note-footer"><span class="small note-meta">` + count + ` · ` + qnDateChip(n, lang) + day + ` ` + timeHM + `</span>` + dashNoteLink(n, titles, lang) + `</div>
    <div class="note-attach" id="attach-` + n.ID + `">` + attachRow + `</div>
  </div>`
}

// dashNoteLink is the dashboard card's attached-project chip link.
func dashNoteLink(n *qnRow, titles map[string]string, lang string) string {
	if n.ProjectID == "" || titles[n.ProjectID] == "" {
		return ""
	}
	_ = lang
	return `<a class="dash-note-link" href="/project.html?id=` + n.ProjectID + `" title="` + esc(titles[n.ProjectID]) + `">` + icon("link") + `</a>`
}

// colorOf answers the row's stored color name ('yellow' when NULL — the
// web's esc(n.color ?? 'yellow') grammar).
func colorOf(n *qnRow) string {
	if n.Color == "" {
		return "yellow"
	}
	return n.Color
}
