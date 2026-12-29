package localapi

// linkdump_render.go — THE TWIN PORT (WEB-8..WEB-12) — the Read later
// section's render twin (the web's src/routes/linkdump-helpers.ts at the
// pin 00729f56, byte-exact): the dashboard variant's LAST child inside
// #notebook — the ONE-LINE compose grid [ URL | note | + ], the rows (the
// domain label + the quiet DATE chip + the URL line with the link glyph +
// the note's quiet italic line + the 2rem ✕), the "See more (N)" fold
// (list-view only — the server renders the rows in ONE shape and the CSS
// re-lays them out per the client's view pref), and NO view segment on
// the head (WEB-12 moved it into the unified settings modal).

import (
	"fmt"
	"strings"
)

// ldLink is one link_dumps row as the fragment renders it (the caller's
// fetch shape: id, url, domain, note, created_at).
type ldLink struct {
	ID        string
	URL       string
	Domain    string
	Note      string // "" = NULL/no note
	CreatedAt string
}

// ldStrings is LinkDumpStrings — the pack's own i18n pairs (built at the
// call site, the trL convention).
type ldStrings struct {
	Title           string
	Subtitle        string
	Placeholder     string
	Save            string
	URLLabel        string
	NoteLabel       string
	NotePlaceholder string
	Empty           string
	ClearAll        string
	SeeMore         string
	Deleted         string
	Undo            string
	Cleared         string
	InvalidURL      string
	DupURL          string
}

// qnFormatDayMonth is formatDayMonth (lib/jalali.ts:164): day + month, no
// year, no weekday — '۲۱ شهریور' (fa/shamsi) or '21 Sep' (en/gregorian).
// The read-later row's quiet DATE chip (WEB-9's calendar ask).
func qnFormatDayMonth(iso, cal string) string {
	gy, gm, gd := qnISODateParts(iso)
	if gy == 0 {
		return ""
	}
	if cal == "shamsi" {
		_, jm, jd := toJalali(gy, gm, gd)
		return faDigits(fmt.Sprintf("%d", jd)) + " " + jMonthNames[jm-1]
	}
	return fmt.Sprintf("%d", gd) + " " + gMonthAbbr[gm-1]
}

// ldCaptureFormHTML is captureFormHtml (linkdump-helpers.ts:50): the URL
// field + the optional NOTE field + the Save button on ONE row (Enter
// submits; novalidate — the controller's inline error owns the invalid
// notice).
func ldCaptureFormHTML(s ldStrings) string {
	return `<form class="ld-compose" data-ld-compose novalidate>
  <label class="ld-compose-label" for="ld-input">` + esc(s.URLLabel) + `</label>
  <input class="ld-input" id="ld-input" data-ld-input type="url" inputmode="url" dir="ltr"
    placeholder="` + esc(s.Placeholder) + `" maxlength="2000" autocomplete="off" spellcheck="false">
  <label class="ld-compose-label" for="ld-note">` + esc(s.NoteLabel) + `</label>
  <input class="ld-input ld-note-input" id="ld-note" data-ld-note-input type="text"
    placeholder="` + esc(s.NotePlaceholder) + `" maxlength="500" autocomplete="off">
  <button type="submit" class="qa-btn ld-save" aria-label="` + esc(s.Save) + `" title="` + esc(s.Save) + `">` + icon("plus") + `</button>
  <p class="ld-err small" data-ld-err role="alert" hidden></p>
</form>`
}

// ldRowHTML is linkRowHtml (linkdump-helpers.ts:74): one compact row — the
// domain as the quiet label, the quiet DATE chip (span[data-nb-short] —
// nb-dates.js repaints it in the user's CHOSEN calendar without a
// re-fetch), the URL line with the link glyph ahead (WEB-11 #8), the
// note's own quiet line (WEB-8), the per-item delete at the inline end.
func ldRowHTML(link ldLink, lang string, folded bool) string {
	label := link.Domain
	if label == "" {
		label = link.URL
	}
	title := t(lang, "Open link", "باز کردن پیوند")
	del := t(lang, "Delete", "حذف")
	note := strings.TrimSpace(link.Note)
	date := qnFormatDayMonth(link.CreatedAt, qnCalendarFor(lang))
	foldedCls := ""
	if folded {
		foldedCls = " is-folded"
	}
	noteAttr := ""
	noteLine := ""
	if note != "" {
		noteAttr = ` data-ld-note="` + esc(note) + `"`
		noteLine = `<span class="ld-note" dir="auto">` + esc(note) + `</span>`
	}
	return `<li class="ld-row` + foldedCls + `" id="ld-` + esc(link.ID) + `" data-ld-row="` + esc(link.ID) + `"` + noteAttr + `>
  <a class="ld-link" href="` + esc(link.URL) + `" target="_blank" rel="noopener noreferrer" title="` + esc(title) + `">
    <span class="ld-line1">
      <span class="ld-domain" dir="ltr">` + esc(label) + `</span>
      <span class="ld-date small muted" data-nb-short="` + esc(link.CreatedAt) + `" dir="ltr">` + esc(date) + `</span>
    </span>
    <span class="ld-url small muted" dir="ltr">` + icon("link") + `<span class="ld-url-txt">` + esc(link.URL) + `</span></span>
    ` + noteLine + `
  </a>
  <button type="button" class="ghost danger icon-btn ld-del" data-ld-del="` + esc(link.ID) + `" aria-label="` + esc(del) + `" title="` + esc(del) + `">` + icon("x") + `</button>
</li>`
}

// ldFoldCap is LD_FOLD_CAP (the see-more fold's 5-row cap).
const ldFoldCap = 5

// linkDumpHTML is linkDumpHtml (linkdump-helpers.ts:103): the whole Read
// later section. `visible` is the account-level pref: 0 renders the FULL
// section with the hidden ATTRIBUTE (never an absent DOM node — the
// unified modal's toggle flips [hidden] client-side, the instant show
// law); the fold shows the first 5 rows, the rest under the overlay +
// the "See more (N)" button (the rows ALL render — progressive
// disclosure).
func linkDumpHTML(links []ldLink, lang string, s ldStrings, visible int) string {
	hiddenAttr := ""
	if visible == 0 {
		hiddenAttr = "hidden "
	}
	rows := ""
	for i := range links {
		rows += ldRowHTML(links[i], lang, i >= ldFoldCap)
	}
	extra := len(links) - ldFoldCap
	if extra < 0 {
		extra = 0
	}
	foldedAttr := ""
	hasFoldAttr := ""
	foldBlock := ""
	if extra > 0 {
		foldedAttr = ` data-ld-folded="1"`
		hasFoldAttr = ` data-ld-has-fold="1"`
		foldBlock = `<div class="ld-fold-overlay" aria-hidden="true"></div>
  <button type="button" class="ghost small ld-see-more" data-ld-see-more>` + esc(s.SeeMore) + ` (` + fmt.Sprintf("%d", extra) + `)</button>`
	}
	emptyRow := ""
	if len(links) == 0 {
		emptyRow = `<li class="ld-empty small muted">` + esc(s.Empty) + `</li>`
	}
	// The clear button's disabled slot: the web's template renders
	// `data-ld-clear ${cond} aria-label` — an EMPTY slot keeps BOTH spaces
	// (the enabled button's double space), the disabled word single-spaces
	// between them.
	disabledAttr := ""
	if len(links) == 0 {
		disabledAttr = "disabled"
	}
	return `<section ` + hiddenAttr + `class="ld-wrap" id="linkdump" aria-labelledby="ld-title-h" data-ld-section data-ld-view="list"` + foldedAttr + `>
  <div class="ld-head">
    <h3 class="ld-title" id="ld-title-h">` + esc(s.Title) + `</h3>
    <span class="ld-sub small muted">` + esc(s.Subtitle) + `</span>
    <span class="ld-head-acts">
      <button type="button" class="ghost small ld-clear" data-ld-clear ` + disabledAttr + ` aria-label="` + esc(s.ClearAll) + `" title="` + esc(s.ClearAll) + `">` + icon("eraser") + `<span>` + esc(s.ClearAll) + `</span></button>
    </span>
  </div>
  ` + ldCaptureFormHTML(s) + `
  <div class="ld-rows-wrap" data-ld-rows-wrap` + hasFoldAttr + `>
  <ul class="ld-rows" data-ld-rows>
    ` + rows + `
    ` + emptyRow + `
  </ul>
  ` + foldBlock + `
  </div>
</section>`
}
