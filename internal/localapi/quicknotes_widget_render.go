package localapi

// quicknotes_widget_render.go — THE TWIN PORT (WEB-8..WEB-13): the
// #notebook widget's DASHBOARD variant REWRITTEN to the web's CURRENT
// notebookHtml dashboard branch (quicknotes-helpers.ts:674-778 at the pin
// d89c4293 / v0.4.1.102) — the whole Quick Notebook Expansion family rides
// the fragment now: the ⋯ settings head (alone — "Go to notebook" stays
// retired, WEB-11), #notebook's attr family (data-nb-font-latin/-fa ONLY
// when a face is chosen — the attr-presence law; data-nb-sticky-size,
// data-nb-paper-size — WEB-13's the paper's OWN size ladder —,
// data-nb-toolbar, data-nb-weight, data-nb-sp-height), the scratch paper
// section (the owner's #12: a CHILD like any other now), the
// .dash-note-headrow ("Sticky notes" h3 + View all on ONE line — WEB-7),
// the composer (NO label — WEB-6; the hidden sticky_default_color input —
// WEB-6's account-level palette), the cards row, the read-later section,
// and the unified settings modal (WEB-6 → WEB-13's eleven groups) — the
// three child modules compose in the owner's chosen order (users.nb_order,
// the owner's #12). Parity source: the repo's own file @ the pin; the m11
// differential is the proof.

import (
	"strings"
)

// notebookDashHTML is notebookHtml's dashboard branch (quicknotes-
// helpers.ts:656-756). composerMode "" renders 'note' (the default the
// server's signature carries). prefs is the composed truth
// (notebookPrefsOf's answer), links the caller's newest 20 link rows,
// ldVisible the Read later module's composed visibility.
func notebookDashHTML(notes []qnRow, lang string, composerMode string, titles map[string]string, total int, prefs notebookPrefs, links []ldLink, ldVisible int) string {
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
	notesHidden := ""
	if prefs.NotesVisible == 0 {
		notesHidden = "hidden "
	}
	// WEB-1: the Scratch paper's strings bundle (the pack's own i18n
	// pairs — the paper's face only; the settings strings moved to the
	// unified modal in WEB-6).
	scratch := scratchPaperHTML(scratchStrings{
		Title:     t(lang, "Scratch paper", "کاغذ یادداشت"),
		Clear:     t(lang, "Clear", "پاک کردن"),
		SaveIdle:  t(lang, "Not saved yet", "هنوز ذخیره نشده"),
		Saved:     t(lang, "Saved", "ذخیره شد"),
		Saving:    t(lang, "Saving…", "در حال ذخیره…"),
		UpdatedAt: t(lang, "Not saved yet", "هنوز ذخیره نشده"),
		Undo:      t(lang, "Undo", "بازگردانی"),
		Cleared:   t(lang, "Scratch paper cleared", "کاغذ یادداشت پاک شد"),
		Tools:     t(lang, "Text tools", "ابزارهای متن"),
		PageFull:  t(lang, "The page is full", "صفحه پر شد"),
	}, prefs.ScratchVisible == 0)
	// WEB-3/WEB-5: the Read later strings bundle ("Link dump" → "Read
	// later" — the owner's rename; the subtitle keeps the purpose clear).
	ld := ldStrings{
		Title:           t(lang, "Read later", "برای بعد"),
		Subtitle:        t(lang, "Links to look at later", "پیوندهایی برای بعد"),
		Placeholder:     t(lang, "Paste a link and press Enter…", "پیوند را بچسبان و اینتر را بزن…"),
		Save:            t(lang, "Save link", "ذخیرهٔ پیوند"),
		URLLabel:        t(lang, "Read later", "برای بعد"),
		NoteLabel:       t(lang, "Note", "یادداشت"),
		NotePlaceholder: t(lang, "Why save this? (optional)", "چرا ذخیره کنم؟ (اختیاری)"),
		Empty:           t(lang, "Nothing saved yet — paste a link above.", "هنوز چیزی اینجا نیست — پیوندی از بالا بچسبان."),
		ClearAll:        t(lang, "Clear all", "پاک کردن همه"),
		SeeMore:         t(lang, "See more", "بیشتر"),
		Deleted:         t(lang, "Link deleted", "پیوند حذف شد"),
		Undo:            t(lang, "Undo", "بازگردانی"),
		Cleared:         t(lang, "Read later cleared", "برای بعد پاک شد"),
		InvalidURL:      t(lang, "Enter a valid web address (https://…)", "یک نشانی وب معتبر وارد کن (https://…)"),
		DupURL:          t(lang, "Already in your list", "از قبل در فهرست است"),
	}
	dump := linkDumpHTML(links, lang, ld, ldVisible)
	settings := notebookSettingsHTML(lang, prefs, ldVisible)
	// WEB-13 (the owner's #12): the notes child is ONE string now (the head
	// row + the composer + the cards row) — the children map below composes
	// the three modules in the owner's chosen order.
	notesChild := `<!-- WEB-7 (the owner's ask): the sticky h3's line IS the module head — the
             "View all" archive affordance rides the SAME row, inline-end, with the
             title inline-start (the dead foot rung below the cards is gone; one
             less row also tightens the sticky→read-later beat, the owner's #8). -->
        <div ` + notesHidden + `class="dash-note-headrow">
          <h3 class="sticky-notes-title" id="sticky-notes-h">` + t(lang, "Sticky notes", "یادداشت‌های چسبان") + `</h3>
          ` + viewAll + `
        </div>
        <form ` + notesHidden + `class="row note-compose" hx-post="/api/notes?dashboard=1" hx-target="#notebook" hx-swap="morph" data-note-compose>
          <!-- WEB-6 (the owner's ask): the "Quick note" label is GONE — the module's
               own h3 ("Sticky notes") above IS the label; the textarea keeps its
               placeholder. The visually-hidden input label stays for a11y ONLY when
               the h3 is absent is not the case here — the h3 names the group. -->
          <div class="seg" role="group" aria-label="` + t(lang, "Note mode", "حالت یادداشت") + `">
            <button type="button" class="seg-btn ` + noteActive + `" data-note-mode="note" aria-pressed="` + notePressed + `">` + t(lang, "Note", "یادداشت") + `</button>
            <button type="button" class="seg-btn ` + listActive + `" data-note-mode="list" aria-pressed="` + listPressed + `">` + t(lang, "List", "فهرست") + `</button>
          </div>
          <input type="hidden" name="kind" value="` + composerMode + `">
          <input type="hidden" name="dashboard" value="1">
          <input type="hidden" name="color" value="` + esc(prefs.StickyColor) + `">
          <textarea class="note-compose-text" id="note-compose-box" name="content" rows="1" dir="` + dirAttr + `" aria-label="` + t(lang, "Sticky notes", "یادداشت‌های چسبان") + `" placeholder="` + placeholder + `" maxlength="20000" autocomplete="off"></textarea>
          <button type="submit" class="qa-btn" aria-label="` + t(lang, "Add", "افزودن") + `" title="` + t(lang, "Add", "افزودن") + `">` + icon("plus") + `</button>
          <ul class="note-draft" hidden></ul>
        </form>
        <div ` + notesHidden + `class="note-list dash-note-row">
          ` + cards + `
        </div>`
	children := map[string]string{"scratch": scratch, "notes": notesChild, "ld": dump}
	parts := make([]string, 0, len(prefs.NbOrder))
	for _, m := range prefs.NbOrder {
		parts = append(parts, children[m])
	}
	// WEB-13 (the owner's #12): the three child modules compose in the
	// owner's chosen order (users.nb_order, migration 0089 — the Settings →
	// Dashboard tab's nested drag list); the join separator is the
	// template's own eight-space gutter. The whiteboard face keeps its
	// fixed shape (the scratch paper + read later are dashboard-only).
	body := strings.Join(parts, "\n        ")
	return `<section class="notebook-dash-wrap" id="notebook" aria-labelledby="notebook-dash-h"` + nbFontAttrs(prefs) + ` data-nb-sticky-size="` + prefs.StickyFontSize + `" data-nb-paper-size="` + prefs.SpFontSize + `" data-nb-toolbar="` + prefs.SpToolbar + `" data-nb-weight="` + prefs.NbWeight + `" data-nb-sp-height="` + prefs.SpHeight + `">
      <section class="card notebook notebook-dashboard">
      <div class="dash-notebook-head dash-sec-head">
        <h2 class="dash-sec-title" id="notebook-dash-h">` + t(lang, "Quick Notebook", "یادداشت سریع") + `</h2>
        <!-- WEB-6 (the owner's unified round): ONE ⋯ on the section head opens the
             UNIFIED settings modal — every module's visibility + the paper's color +
             pattern + the sticky default color. It lives on the HEAD (never inside a
             module) so it stays reachable even when every module is hidden. -->
        <span class="dash-sec-actions">
          <button type="button" class="ghost icon-btn nb-settings" data-nb-settings aria-haspopup="dialog" aria-label="` + t(lang, "Quick Notebook settings", "تنظیمات یادداشت سریع") + `" title="` + t(lang, "Quick Notebook settings", "تنظیمات یادداشت سریع") + `">⋯</button>
        </span>
      </div>
        ` + body + `
        ` + settings + `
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
	// WEB-9: the pair rides span[data-nb-stamp] so nb-dates.js re-renders
	// it in the user's CHOSEN calendar without a re-fetch.
	stampHTML := `<span data-nb-stamp="` + esc(n.CreatedAt) + `">` + day + ` ` + timeHM + `</span>`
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
      <div class="note-footer"><span class="small note-meta">` + qnDateChip(n, lang) + stampHTML + `</span>` + dashNoteLink(n, titles, lang) + `</div>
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
    <button type="button" class="dash-note-listlink" data-note-edit="` + n.ID + `" title="` + t(lang, "Edit list", "ویرایش فهرست") + `">
      <strong class="dash-note-title" dir="auto">` + esc(listTitle) + `</strong>
      <span class="note-render">` + itemRows + `</span>
    </button>
    <div class="note-footer"><span class="small note-meta">` + count + ` · ` + qnDateChip(n, lang) + stampHTML + `</span>` + dashNoteLink(n, titles, lang) + `</div>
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
