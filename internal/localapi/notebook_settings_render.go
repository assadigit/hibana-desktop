package localapi

import "strings"

// notebook_settings_render.go — THE TWIN PORT (WEB-8..WEB-13) — the
// unified Quick Notebook settings modal's render twin (the web's
// notebookSettingsHtml at the pin c9fdcc14, byte-exact): the modal ships
// HIDDEN as the LAST child of the dashboard fragment (inside #notebook,
// so every htmx morph swap keeps it), with the ELEVEN .nb-set-grp groups
// in the two-column body —
//
//   1. Show modules (Scratch paper / Sticky notes / Read later toggles);
//   2. Writing font — TWO dropdowns (a Latin face + a Persian face, chosen
//      independently; every option previews in its own face; WEB-13: the
//      lists render FLAT — the optgroup headings retired with the cull);
//   3. Writing weight (Regular | Bold);
//   4. Sticky note text size (WEB-13's four rungs: Small m | Regular l |
//      Large xl | XX-Large xxl);
//   5. Scratch paper text size (WEB-13, the owner's #1 — the same four
//      rungs on the paper's own attr);
//   6. Paper color (the FIVE names incl. 'paper');
//   7. Default sticky color (the four pastels);
//   8. Line pattern (lines | grid | dots);
//   9. Scratch paper toolbar (On selection | Always show);
//  10. Scratch paper height (Small | Normal | Tall);
//  11. Read later view (List | Grid | Carousel — WEB-12's move: the
//      segment lives HERE, not on the section head; the server paints
//      the default, notebook-settings.js re-presses from localStorage).
//
// The compact close + the Close|Save foot ride the web's own bytes; the
// data-nb-state-* attrs carry the CURRENT truth so the client paints the
// initial pressed states without a fetch.

// nbPaperColors is PAPER_COLORS (the paper's five names — 'paper' the
// warm white, WEB-9's ask) and nbPaperColorHex is PAPER_COLOR_HEX.
var nbPaperColors = []string{"paper", "yellow", "green", "pink", "blue"}

var nbPaperColorHex = map[string]string{
	"yellow": "#FFF59D",
	"green":  "#BBF7D0",
	"pink":   "#FBCFE8",
	"blue":   "#BFDBFE",
	"paper":  "#FBF8F0", // warm paper white — a touch of cream so it sits apart from the card
}

// nbGroupHTML is nbGroupHtml (quicknotes-helpers.ts:567).
func nbGroupHTML(label, inner string) string {
	return `<div class="nb-set-grp"><p class="small muted nb-settings-label">` + label + `</p>` + inner + `</div>`
}

// nbFontFamily is the writing-font picker's CSS family lookup
// (nbFontFamily — WEB-13: the pack's surviving faces are the whole
// vocabulary; ” when the slug has no family).
func nbFontFamily(slug string) string {
	if s, ok := nbFontPackLatin[slug]; ok {
		return s.Family
	}
	if s, ok := nbFontPackFA[slug]; ok {
		return s.Family
	}
	return ""
}

// nbFontLabel is the picker's display label (nbFontLabel — the PACK's own
// labels first, then the legacy family names).
func nbFontLabel(slug string) string {
	if s, ok := nbFontPackLatin[slug]; ok {
		return s.Label
	}
	if s, ok := nbFontPackFA[slug]; ok {
		return s.Label
	}
	return nbFontFamily(slug)
}

// nbFontOptionHTML is fontOption (quicknotes-helpers.ts:594): one select
// option — the value, the selected state, and the inline font-family
// preview (the option SPEAKS its own face; the Farsi labels fall back to
// the app stack so the preview is the latin wordmark / the Persian
// face's own glyphs).
func nbFontOptionHTML(slug, current, lang string) string {
	family := nbFontFamily(slug)
	label := ""
	if slug == "default" {
		label = t(lang, "Default", "معمولی")
	} else {
		label = nbFontLabel(slug)
	}
	style := ""
	if family != "" {
		style = ` style="font-family:'` + family + `', var(--font-sans)"`
	}
	selected := ""
	if slug == current {
		selected = " selected"
	}
	return `<option value="` + slug + `"` + selected + style + `>` + esc(label) + `</option>`
}

// nbFontSelectHTML is nbFontSelectHTML (the pin's module-level builder):
// one dropdown row — WEB-13 (the owner's #7): the lists render FLAT (the
// "Handwriting (web)"/"Handwriting (pack)"/"Persian handwriting" optgroup
// headings retired with the culled legacy five) — Default + the pack's
// eight Latin or five Persian faces, bare names only.
func nbFontSelectHTML(which string, prefs notebookPrefs, lang string) string {
	current := prefs.NbFontLatin
	attr := "data-nb-font-latin-select"
	if which == "fa" {
		current = prefs.NbFontFa
		attr = "data-nb-font-fa-select"
	}
	var options strings.Builder
	options.WriteString(`<option value="default"`)
	if current == "default" {
		options.WriteString(" selected")
	}
	options.WriteString(`>` + t(lang, "Default", "معمولی") + `</option>`)
	if which == "latin" {
		for _, s := range nbFontPackLatinOrder {
			options.WriteString(nbFontOptionHTML(s, current, lang))
		}
	} else {
		for _, s := range nbFontPackFAOrder {
			options.WriteString(nbFontOptionHTML(s, current, lang))
		}
	}
	label := t(lang, "Latin font", "قلم لاتین")
	if which == "fa" {
		label = t(lang, "Persian font", "قلم فارسی")
	}
	return `<div class="nb-font-row"><span class="nb-font-lbl small muted">` + label + `</span><select class="nb-select" ` + attr + ` aria-label="` + label + `">` + options.String() + `</select></div>`
}

// nbSwatchHTML is the swatch builder (quicknotes-helpers.ts:578): one
// color button — the inline background + border survive a stale cached
// stylesheet; the aria-label/title ride the raw name.
func nbSwatchHTML(name, hex, kind string) string {
	return `<button type="button" class="scratch-swatch" data-nb-color-` + kind + `="` + esc(name) + `" style="background:` + esc(hex) + `" aria-label="` + esc(name) + `" title="` + esc(name) + `"></button>`
}

// nbPatternHTML is the pattern builder (quicknotes-helpers.ts:582): the
// preview span + the label under it.
func nbPatternHTML(id, labelEN, labelFA, cls, lang string) string {
	label := t(lang, labelEN, labelFA)
	return `<button type="button" class="nb-pattern ` + cls + `" data-nb-pattern="` + id + `" aria-label="` + label + `" title="` + label + `"><span class="nb-pattern-preview ` + cls + `" aria-hidden="true"></span><span class="nb-pattern-label">` + label + `</span></button>`
}

// nbToggleHTML is the toggle builder (quicknotes-helpers.ts:584).
func nbToggleHTML(id, labelEN, labelFA string, checked bool, lang string) string {
	checkedAttr := ""
	if checked {
		checkedAttr = "checked"
	}
	return `<label class="nb-toggle"><input type="checkbox" data-nb-vis="` + id + `" ` + checkedAttr + `><span>` + t(lang, labelEN, labelFA) + `</span></label>`
}

// nbSegHTML is the seg builder (quicknotes-helpers.ts:586).
func nbSegHTML(attr, val, labelEN, labelFA string, on bool, lang string) string {
	pressed := "false"
	if on {
		pressed = "true"
	}
	return `<button type="button" class="nb-seg-btn" ` + attr + `="` + val + `" aria-pressed="` + pressed + `">` + t(lang, labelEN, labelFA) + `</button>`
}

// notebookSettingsHTML is notebookSettingsHtml (quicknotes-helpers.ts:576):
// the whole modal. prefs is the composed truth (notebookPrefsOf's answer —
// the EFFECTIVE slugs); ldVisible is the Read later module's own toggle
// (the users.link_dump_visible column's composed truth).
func notebookSettingsHTML(lang string, prefs notebookPrefs, ldVisible int) string {
	paperSwatches := ""
	for _, n := range nbPaperColors {
		paperSwatches += nbSwatchHTML(n, nbPaperColorHex[n], "paper")
	}
	stickySwatches := ""
	for _, n := range qnNoteColors {
		stickySwatches += nbSwatchHTML(n, qnNoteColorHex[n], "sticky")
	}
	showModules := t(lang, "Show modules", "نمایش بخش‌ها")
	body := nbGroupHTML(showModules, `<div class="nb-toggles" role="group" aria-label="`+showModules+`">`+
		nbToggleHTML("scratch", "Scratch paper", "کاغذ یادداشت", prefs.ScratchVisible == 1, lang)+
		nbToggleHTML("notes", "Sticky notes", "یادداشت‌های چسبان", prefs.NotesVisible == 1, lang)+
		nbToggleHTML("ld", "Read later", "برای بعد", ldVisible == 1, lang)+`</div>`)
	body += nbGroupHTML(t(lang, "Writing font", "قلم نوشتن"), `<div class="nb-font-pick">`+
		nbFontSelectHTML("latin", prefs, lang)+nbFontSelectHTML("fa", prefs, lang)+`</div>`)
	writingWeight := t(lang, "Writing weight", "وزن نوشتن")
	body += nbGroupHTML(writingWeight, `<div class="nb-seg" role="group" aria-label="`+writingWeight+`">`+
		nbSegHTML("data-nb-weight", "regular", "Regular", "معمولی", prefs.NbWeight == "regular", lang)+
		nbSegHTML("data-nb-weight", "bold", "Bold", "درشت", prefs.NbWeight == "bold", lang)+`</div>`)
	// WEB-13 (the owner's #2 — the re-scale): the FOUR-rung ladder ('s'
	// retired) with the owner's label mapping, then the PAPER's OWN group
	// (the owner's #1) on the same rungs — the modal's two newest groups.
	stickySize := t(lang, "Sticky note text size", "اندازه متن یادداشت")
	body += nbGroupHTML(stickySize, `<div class="nb-seg" role="group" aria-label="`+stickySize+`">`+
		nbSegHTML("data-nb-sticky-size", "m", "Small", "کوچک", prefs.StickyFontSize == "m", lang)+
		nbSegHTML("data-nb-sticky-size", "l", "Regular", "معمولی", prefs.StickyFontSize == "l", lang)+
		nbSegHTML("data-nb-sticky-size", "xl", "Large", "بزرگ", prefs.StickyFontSize == "xl", lang)+
		nbSegHTML("data-nb-sticky-size", "xxl", "XX-Large", "خیلی بزرگ", prefs.StickyFontSize == "xxl", lang)+`</div>`)
	paperSize := t(lang, "Scratch paper text size", "اندازه متن کاغذ")
	body += nbGroupHTML(paperSize, `<div class="nb-seg" role="group" aria-label="`+paperSize+`">`+
		nbSegHTML("data-nb-paper-size", "m", "Small", "کوچک", prefs.SpFontSize == "m", lang)+
		nbSegHTML("data-nb-paper-size", "l", "Regular", "معمولی", prefs.SpFontSize == "l", lang)+
		nbSegHTML("data-nb-paper-size", "xl", "Large", "بزرگ", prefs.SpFontSize == "xl", lang)+
		nbSegHTML("data-nb-paper-size", "xxl", "XX-Large", "خیلی بزرگ", prefs.SpFontSize == "xxl", lang)+`</div>`)
	paperColor := t(lang, "Paper color", "رنگ کاغذ")
	body += nbGroupHTML(paperColor, `<div class="scratch-swatches" role="group" aria-label="`+paperColor+`" data-nb-paper-swatches>`+paperSwatches+`</div>`)
	stickyColor := t(lang, "Default sticky color", "رنگ پیش‌فرض یادداشت")
	body += nbGroupHTML(stickyColor, `<div class="scratch-swatches" role="group" aria-label="`+stickyColor+`" data-nb-sticky-swatches>`+stickySwatches+`</div>`)
	linePattern := t(lang, "Line pattern", "الگوی خطوط")
	body += nbGroupHTML(linePattern, `<div class="nb-patterns" role="group" aria-label="`+linePattern+`">`+
		nbPatternHTML("lines", "Ruled lines", "خط‌کشی معمولی", "is-lines", lang)+
		nbPatternHTML("grid", "Checkered grid", "شطرنجی (آبی)", "is-grid", lang)+
		nbPatternHTML("dots", "Dot grid", "نقطه‌چین", "is-dots", lang)+`</div>`)
	spToolbar := t(lang, "Scratch paper toolbar", "نوار ابزار کاغذ یادداشت")
	body += nbGroupHTML(spToolbar, `<div class="nb-seg" role="group" aria-label="`+spToolbar+`">`+
		nbSegHTML("data-nb-toolbar", "auto", "On selection", "هنگام انتخاب", prefs.SpToolbar == "auto", lang)+
		nbSegHTML("data-nb-toolbar", "always", "Always show", "همیشه نمایش", prefs.SpToolbar == "always", lang)+`</div>`)
	spHeight := t(lang, "Scratch paper height", "ارتفاع کاغذ یادداشت")
	body += nbGroupHTML(spHeight, `<div class="nb-seg" role="group" aria-label="`+spHeight+`">`+
		nbSegHTML("data-nb-sp-height", "s", "Small", "کوتاه", prefs.SpHeight == "s", lang)+
		nbSegHTML("data-nb-sp-height", "m", "Normal", "معمولی", prefs.SpHeight == "m", lang)+
		nbSegHTML("data-nb-sp-height", "l", "Tall", "بلند", prefs.SpHeight == "l", lang)+`</div>`)
	// WEB-12 (#1): the read-later view segment — the server paints the
	// default (List pressed); the pref stays a localStorage key, so
	// notebook-settings.js re-presses from it at bind.
	ldView := t(lang, "Read later view", "نمای برای بعد")
	body += nbGroupHTML(ldView, `<div class="nb-seg" role="group" aria-label="`+ldView+`">`+
		nbSegHTML("data-nb-ld-view", "list", "List", "فهرست", true, lang)+
		nbSegHTML("data-nb-ld-view", "grid", "Grid", "شبکه", false, lang)+
		nbSegHTML("data-nb-ld-view", "carousel", "Carousel", "اسلاید", false, lang)+`</div>`)

	return `<div class="nb-settings-modal" data-nb-modal hidden role="dialog" aria-modal="true" aria-labelledby="nb-settings-h"
  data-nb-state-scratch="` + itoa(prefs.ScratchVisible) + `" data-nb-state-notes="` + itoa(prefs.NotesVisible) + `" data-nb-state-ld="` + itoa(ldVisible) + `"
  data-nb-state-sticky-color="` + esc(prefs.StickyColor) + `"
  data-nb-state-font-latin="` + prefs.NbFontLatin + `" data-nb-state-font-fa="` + prefs.NbFontFa + `" data-nb-state-sticky-size="` + prefs.StickyFontSize + `" data-nb-state-paper-size="` + prefs.SpFontSize + `" data-nb-state-toolbar="` + prefs.SpToolbar + `" data-nb-state-weight="` + prefs.NbWeight + `" data-nb-state-sp-height="` + prefs.SpHeight + `">
  <div class="nb-settings-card card">
    <div class="nb-settings-head">
      <h4 id="nb-settings-h">` + t(lang, "Quick Notebook settings", "تنظیمات یادداشت سریع") + `</h4>
      <button type="button" class="ghost icon-btn nb-settings-close" data-nb-close aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
    </div>
    <div class="nb-settings-body">` + body + `</div>
    <div class="nb-settings-foot">
      <button type="button" class="ghost nb-foot-close" data-nb-close>` + t(lang, "Close", "بستن") + `</button>
      <button type="button" class="nb-foot-save" data-nb-save>` + t(lang, "Save", "ذخیره") + `</button>
    </div>
  </div>
</div>`
}
