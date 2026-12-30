package localapi

// scratchpaper_render.go — THE TWIN PORT (WEB-8..WEB-12) — the Scratch
// Paper section's render twin (the web's src/routes/scratchpaper-helpers.ts
// at the pin 00729f56, byte-exact): the FIRST child of the dashboard's
// #notebook fragment — the head (title + the live stamp + the hidden save
// hint + the tools toggle + the Clear button) and the CONTENTEDITABLE
// paper surface with the born 'lines' pattern attr. The behavior is
// scratchpaper.js's (the island's own); this markup is inert until it
// binds — the htmx morph swap rebuilds it and the JS re-hydrates from the
// same element + the /api/scratchpaper row.

// scratchStrings is ScratchStrings — the pack's own i18n pairs (built at
// the call site, the trL convention).
type scratchStrings struct {
	Title     string
	Clear     string
	SaveIdle  string
	Saved     string
	Saving    string
	UpdatedAt string
	Undo      string
	Cleared   string
	Tools     string
	PageFull  string // WEB-13 (the owner's #6): the bounded paper's quiet "full" hint
}

// scratchPaperHTML is scratchPaperHtml (scratchpaper-helpers.ts:81): the
// paper section. `hidden` is the scratch_visible pref's 0 (the module
// rides the hidden ATTRIBUTE — the unified modal's toggle flips it
// client-side, the never-a-dead-DOM law).
func scratchPaperHTML(s scratchStrings, hidden bool) string {
	hiddenAttr := ""
	if hidden {
		hiddenAttr = "hidden "
	}
	return `<section ` + hiddenAttr + `class="scratch-wrap" id="scratchpaper" aria-labelledby="scratch-title-h">
  <div class="scratch-head">
    <h3 class="scratch-title" id="scratch-title-h">` + esc(s.Title) + `</h3>
    <span class="scratch-updated small muted" data-sp-updated aria-live="polite">` + esc(s.UpdatedAt) + `</span>
    <span class="scratch-save small muted" data-sp-save hidden>` + esc(s.SaveIdle) + `</span>
    <span class="scratch-head-acts">
      <button type="button" class="ghost icon-btn scratch-tools" data-sp-tools aria-pressed="false" aria-label="` + esc(s.Tools) + `" title="` + esc(s.Tools) + `"><svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7V5h16v2"/><path d="M12 5v14"/><path d="M9 19h6"/></svg></button>
      <button type="button" class="ghost small scratch-clear" data-sp-clear disabled aria-label="` + esc(s.Clear) + `" title="` + esc(s.Clear) + `">` + icon("eraser") + `<span>` + esc(s.Clear) + `</span></button>
    </span>
  </div>
  <div class="scratch-paper" data-sp-paper contenteditable="true" role="textbox" aria-multiline="true" aria-label="` + esc(s.Title) + `" spellcheck="false" dir="auto" data-sp-pattern="lines"></div>
  <!-- WEB-13 (the owner's #6 — the bounded paper): the quiet "full" line. The
       paper's area gate (scratchpaper.js) reveals it exactly when the sheet is
       full — typing STOPS at the paper's edge (no scroll ever appears);
       deletion always works. -->
  <p class="sp-full-hint small muted" data-sp-full hidden>` + esc(s.PageFull) + `</p>
</section>`
}
