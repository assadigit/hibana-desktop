package localapi

import (
	"context"
	"database/sql"
)

// notebook_prefs.go — THE TWIN PORT (WEB-8..WEB-12) — the Quick Notebook's
// pref layer (the web's quicknotes-helpers.ts at the pin 00729f56): the
// font dictionaries (the legacy five + the owner's WEB-12 pack — 9 Latin
// + 6 Persian faces), the PATCH walls' enum validators (the zod tuples
// settings.ts consumes), and notebookPrefsOf — the eleven raw users
// columns' composed truth (the SAME composed-truth family serveSettingsGet
// serves: the cached overview's prefs slice + the pending seat), with the
// web's own normalization laws:
//
//   · nb_font 'handwriting' → 'kalam' (the WEB-10 slug vocabulary);
//   · the attr-presence law (WEB-12 find #2): nb_font_latin '' (the column
//     default — never written) is NOT 'default' — '' falls to the LEGACY
//     nb_font slug so every existing user keeps their face, while an
//     explicit 'default' (the dropdown's Default option) OVERRIDES it;
//     the Persian side has no legacy face, so '' renders as 'default';
//   · junk dies softly at RENDER (the stored junk column renders the
//     default) but NEVER at the write (the PATCH's zod wall answers 400 —
//     the two are different truths, both byte-matched to the web).

// nbFontSlugs is NB_FONT_SLUGS (the legacy five Latin faces).
var nbFontSlugs = []string{"kalam", "patrick-hand", "indie-flower", "gloria", "shadows"}

// nbFontPackLatin is NB_FONT_PACK_LATIN (the owner's WEB-12 pack — the
// nine English faces; 'pen-script' is the pack's Handwriting-Regular.otf,
// its slug deliberately avoiding the legacy 'handwriting' value).
var nbFontPackLatin = map[string]struct{ Family, Label string }{
	"adabelle":       {"Adabelle Handwriting", "Adabelle Handwriting"},
	"april":          {"April", "April"},
	"baby-doll":      {"Baby Doll", "Baby Doll"},
	"daily-diary":    {"Daily Diary", "Daily Diary"},
	"pen-script":     {"Handwriting", "Handwriting"},
	"more-sugar":     {"More Sugar", "More Sugar Thin"},
	"orange-squishy": {"Orange Squishy", "Orange Squishy"},
	"stanly-bread":   {"Stanly Bread", "Stanly Bread"},
	"tnanti":         {"Tentang Nanti", "Tentang Nanti"},
}

// nbFontPackLatinOrder is the pack's own key order (the web dictionary's
// insertion order — the dropdown's optgroup order).
var nbFontPackLatinOrder = []string{"adabelle", "april", "baby-doll", "daily-diary", "pen-script",
	"more-sugar", "orange-squishy", "stanly-bread", "tnanti"}

// nbFontPackFA is NB_FONT_PACK_FA (the pack's six Persian faces).
var nbFontPackFA = map[string]struct{ Family, Label string }{
	"digi-anil":     {"Digi Anil", "Digi Anil"},
	"digi-asra":     {"Digi Asra", "Digi Asra"},
	"digi-ein-ghaf": {"Digi Ein-Ghaf", "Digi Ein-Ghaf"},
	"digi-ghasedak": {"Digi Ghasedak", "Digi Ghasedak"},
	"digi-ravi":     {"Digi Ravi", "Digi Ravi"},
	"paeez":         {"Digi Paeez", "Paeez"},
}

// nbFontPackFAOrder is the Persian pack's own key order.
var nbFontPackFAOrder = []string{"digi-anil", "digi-asra", "digi-ein-ghaf", "digi-ghasedak", "digi-ravi", "paeez"}

// nbFontLatinSlugs is NB_FONT_LATIN_SLUGS (the legacy five + the pack's
// nine) and nbFontFASlugs is NB_FONT_FA_SLUGS (the pack's six).
var nbFontLatinSlugs = func() map[string]bool {
	m := map[string]bool{}
	for _, s := range nbFontSlugs {
		m[s] = true
	}
	for s := range nbFontPackLatin {
		m[s] = true
	}
	return m
}()

var nbFontFASlugs = func() map[string]bool {
	m := map[string]bool{}
	for s := range nbFontPackFA {
		m[s] = true
	}
	return m
}()

// ---- the PATCH walls' enum validators (settings.ts's zod tuples) ----

// nbStickyColorOK is sticky_default_color's enum.
func nbStickyColorOK(s string) bool {
	return s == "yellow" || s == "green" || s == "pink" || s == "blue"
}

// nbFontOK is nb_font's enum ('handwriting' stays legal — the WEB-8/9
// stored value; notebookPrefsOf normalizes it to 'kalam' at render).
func nbFontOK(s string) bool {
	switch s {
	case "default", "handwriting", "kalam", "patrick-hand", "indie-flower", "gloria", "shadows":
		return true
	}
	return false
}

// nbFontLatinOK is NB_FONT_LATIN_CHOICES (nb_font_latin's PATCH vocabulary).
func nbFontLatinOK(s string) bool {
	if s == "default" {
		return true
	}
	return nbFontLatinSlugs[s]
}

// nbFontFaOK is NB_FONT_FA_CHOICES (nb_font_fa's PATCH vocabulary).
func nbFontFaOK(s string) bool {
	if s == "default" {
		return true
	}
	return nbFontFASlugs[s]
}

// ---- the composed truth (notebookPrefsOf — the render family's input) ----

// notebookPrefs is NotebookPrefs (quicknotes-helpers.ts:62): the eleven
// columns' EFFECTIVE values (every soft-junk column normalized to its
// default — the render never sees junk).
type notebookPrefs struct {
	ScratchVisible int
	NotesVisible   int
	StickyColor    string
	NbFont         string // the legacy slug vocabulary ('handwriting' → 'kalam')
	NbFontLatin    string // the effective LATIN face ('default' | a slug; '' column → the legacy slug)
	NbFontFa       string // the effective PERSIAN face ('default' | a pack slug)
	StickyFontSize string
	SpToolbar      string
	NbWeight       string
	SpHeight       string
}

// notebookPrefsOf is notebookPrefsOf (quicknotes-helpers.ts:74) over the
// composed settingsPrefs (the cached overview + the pending seat — the
// same truth serveSettingsGet serves). A cold/unparseable cache answers
// the born defaults (the migrations' own DEFAULTs: visible modules,
// 'yellow', 'default'/”, 'm', 'auto', 'regular').
func notebookPrefsOf(p settingsPrefs) notebookPrefs {
	// nb_font: 'handwriting' normalizes to 'kalam'; a legacy slug passes;
	// everything else (incl. a stale '' decode) answers 'default'.
	font := "default"
	if p.NbFont == "handwriting" {
		font = "kalam"
	} else if p.NbFont != "" && nbFontLatinSlugs[p.NbFont] {
		font = p.NbFont
	}
	// WEB-12's attr-presence law: '' (never written) falls to the LEGACY
	// slug so every existing user keeps their face; an explicit 'default'
	// overrides it. Junk answers 'default'.
	latin := font
	switch {
	case p.NbFontLatin == "":
		latin = font
	case p.NbFontLatin == "default" || nbFontLatinSlugs[p.NbFontLatin]:
		latin = p.NbFontLatin
	default:
		latin = "default"
	}
	// The Persian side: no legacy face — '' and junk both render 'default'.
	fa := "default"
	if p.NbFontFa != "" && nbFontFASlugs[p.NbFontFa] {
		fa = p.NbFontFa
	}
	scratchVis, notesVis := 1, 1
	if p.ScratchVisible == 0 {
		scratchVis = 0
	}
	if p.NotesVisible == 0 {
		notesVis = 0
	}
	stickyColor := p.StickyColor
	if stickyColor == "" {
		stickyColor = "yellow"
	}
	size := "m"
	if p.StickyFontSize == "s" || p.StickyFontSize == "l" {
		size = p.StickyFontSize
	}
	toolbar := "auto"
	if p.SpToolbar == "always" {
		toolbar = "always"
	}
	weight := "regular"
	if p.NbWeight == "bold" {
		weight = "bold"
	}
	height := "m"
	if p.SpHeight == "s" || p.SpHeight == "l" {
		height = p.SpHeight
	}
	return notebookPrefs{
		ScratchVisible: scratchVis, NotesVisible: notesVis, StickyColor: stickyColor,
		NbFont: font, NbFontLatin: latin, NbFontFa: fa,
		StickyFontSize: size, SpToolbar: toolbar, NbWeight: weight, SpHeight: height,
	}
}

// nbFontAttrs is nbFontAttrs (quicknotes-helpers.ts:99): the section's
// font attrs — a face attr rides #notebook ONLY when a face is chosen
// (the CSS composition keys off attr PRESENCE, so 'default' leaves the
// surfaces on the page's own stack, exactly the pre-WEB-8 behavior).
func nbFontAttrs(p notebookPrefs) string {
	out := ""
	if p.NbFontLatin != "default" {
		out += ` data-nb-font-latin="` + esc(p.NbFontLatin) + `"`
	}
	if p.NbFontFa != "default" {
		out += ` data-nb-font-fa="` + esc(p.NbFontFa) + `"`
	}
	return out
}

// linkDumpVisible answers users.link_dump_visible's composed truth (the
// Read later module's gate — the F5 pattern: the cold cache answers the
// migration's own DEFAULT 1; the web's read is `link_dump_visible === 0 ?
// 0 : 1` — any non-zero renders visible).
func (reg *Registry) linkDumpVisible(ctx context.Context) int {
	prefs, ok := reg.cachedPrefs(ctx)
	if !ok || prefs.LinkDumpVisible != 0 {
		return 1
	}
	return 0
}

// notebookPrefsForReg reads the composed truth (the cached prefs + the
// seats) and answers the EFFECTIVE prefs; a cold cache answers the born
// defaults (the F5 pattern — the migration DEFAULTs render).
func (reg *Registry) notebookPrefsForReg(ctx context.Context) notebookPrefs {
	prefs, ok := reg.cachedPrefs(ctx)
	if !ok {
		return notebookPrefs{
			ScratchVisible: 1, NotesVisible: 1, StickyColor: "yellow",
			NbFont: "default", NbFontLatin: "default", NbFontFa: "default",
			StickyFontSize: "m", SpToolbar: "auto", NbWeight: "regular", SpHeight: "m",
		}
	}
	return notebookPrefsOf(prefs)
}

// notebookFamilyData is the widget render's family fetch (the web's
// linkDumpData + notebookPrefsOf pair — the same data the dashboard's own
// render passes): the composed prefs, the newest 20 link rows, and the
// Read later module's composed visibility.
type notebookFamilyData struct {
	prefs   notebookPrefs
	links   []ldLink
	visible int
}

// notebookFamily fetches the family's data over the mirror (the S57
// belt: a link query error degrades to empty — the section renders
// empty, never a 500 on the dashboard; the web's own .catch class).
func (reg *Registry) notebookFamily(ctx context.Context, user string) notebookFamilyData {
	out := notebookFamilyData{
		prefs:   reg.notebookPrefsForReg(ctx),
		links:   []ldLink{},
		visible: reg.linkDumpVisible(ctx),
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, url, domain, note, created_at FROM link_dumps WHERE user_id = ? ORDER BY created_at DESC, rowid DESC LIMIT 20`, user)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var l ldLink
		var note sql.NullString
		if err := rows.Scan(&l.ID, &l.URL, &l.Domain, &note, &l.CreatedAt); err != nil {
			return out
		}
		if note.Valid {
			l.Note = note.String
		}
		out.links = append(out.links, l)
	}
	return out
}
