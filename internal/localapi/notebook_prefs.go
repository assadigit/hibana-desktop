package localapi

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
)

// notebook_prefs.go — THE TWIN PORT (WEB-8..WEB-13) — the Quick Notebook's
// pref layer (the web's quicknotes-helpers.ts at the pin c9fdcc14): the
// font dictionaries (the owner's WEB-12 pack CULLED by WEB-13 — 8 Latin
// + 5 Persian faces; the legacy five + 'pen-script' + 'digi-ein-ghaf'
// left every menu and the tree), the PATCH walls' enum validators (the
// zod tuples settings.ts consumes), and notebookPrefsOf — the raw users
// columns' composed truth (the SAME composed-truth family serveSettingsGet
// serves: the cached overview's prefs slice + the pending seat), with the
// web's own normalization laws:
//
//   · WEB-13 (the cull): the legacy nb_font vocabulary is GONE — ”
//     (never written) composes 'default' DIRECTLY (the attr-presence
//     fallback law died with NB_FONT_SLUGS; nb_font stays a raw echo
//     column, never a PATCH key);
//   · WEB-13 (the re-scale): the text sizes ride the FOUR-rung ladder
//     m | l | xl | xxl ('s' retired — a stored 's' renders 'm');
//   · WEB-13 (the owner's #12): the notebook's three children carry
//     their own order (users.nb_order — CSV, the dash_order grammar);
//   · junk dies softly at RENDER (the stored junk column renders the
//     default) but NEVER at the write (the PATCH's zod wall answers 400 —
//     the two are different truths, both byte-matched to the web).

// nbFontPackLatin is NB_FONT_PACK_LATIN (the owner's WEB-12 pack culled by
// WEB-13 — the EIGHT surviving English faces).
var nbFontPackLatin = map[string]struct{ Family, Label string }{
	"adabelle":       {"Adabelle Handwriting", "Adabelle Handwriting"},
	"april":          {"April", "April"},
	"baby-doll":      {"Baby Doll", "Baby Doll"},
	"daily-diary":    {"Daily Diary", "Daily Diary"},
	"more-sugar":     {"More Sugar", "More Sugar Thin"},
	"orange-squishy": {"Orange Squishy", "Orange Squishy"},
	"stanly-bread":   {"Stanly Bread", "Stanly Bread"},
	"tnanti":         {"Tentang Nanti", "Tentang Nanti"},
}

// nbFontPackLatinOrder is the pack's own key order (the web dictionary's
// insertion order — the dropdown's flat list order).
var nbFontPackLatinOrder = []string{"adabelle", "april", "baby-doll", "daily-diary",
	"more-sugar", "orange-squishy", "stanly-bread", "tnanti"}

// nbFontPackFA is NB_FONT_PACK_FA (the pack's FIVE surviving Persian faces).
var nbFontPackFA = map[string]struct{ Family, Label string }{
	"digi-anil":     {"Digi Anil", "Digi Anil"},
	"digi-asra":     {"Digi Asra", "Digi Asra"},
	"digi-ghasedak": {"Digi Ghasedak", "Digi Ghasedak"},
	"digi-ravi":     {"Digi Ravi", "Digi Ravi"},
	"paeez":         {"Digi Paeez", "Paeez"},
}

// nbFontPackFAOrder is the Persian pack's own key order.
var nbFontPackFAOrder = []string{"digi-anil", "digi-asra", "digi-ghasedak", "digi-ravi", "paeez"}

// nbFontLatinSlugs is NB_FONT_LATIN_SLUGS (the pack's eight) and
// nbFontFASlugs is NB_FONT_FA_SLUGS (the pack's five).
var nbFontLatinSlugs = func() map[string]bool {
	m := map[string]bool{}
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

// nbSizeRungOK is the WEB-13 four-rung ladder's enum (NB_SIZE_RUNGS —
// sticky_font_size + sp_font_size share the vocabulary; 's' retired).
func nbSizeRungOK(s string) bool {
	return s == "m" || s == "l" || s == "xl" || s == "xxl"
}

// nbModules is NB_MODULES (the owner's #12): the notebook's three child
// modules — nb_order's CSV vocabulary.
var nbModules = []string{"scratch", "notes", "ld"}

// nbOrderRe is the nb_order wall's shape (the dash_order grammar, scoped
// to the three members).
var nbOrderRe = regexp.MustCompile(`^(scratch|notes|ld)(,(scratch|notes|ld)){0,2}$`)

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

// notebookPrefs is NotebookPrefs (quicknotes-helpers.ts at c9fdcc14): the
// columns' EFFECTIVE values (every soft-junk column normalized to its
// default — the render never sees junk).
type notebookPrefs struct {
	ScratchVisible int
	NotesVisible   int
	StickyColor    string
	NbFontLatin    string // the effective LATIN face ('default' | a pack slug; ” column → 'default' directly — the WEB-13 law)
	NbFontFa       string // the effective PERSIAN face ('default' | a pack slug)
	StickyFontSize string // WEB-13: the four-rung ladder (m | l | xl | xxl)
	SpFontSize     string // WEB-13 (the owner's #1): the paper's OWN rung
	SpToolbar      string
	NbWeight       string
	SpHeight       string
	NbOrder        []string // WEB-13 (the owner's #12): the three children's order
}

// notebookPrefsOf is notebookPrefsOf (quicknotes-helpers.ts:74) over the
// composed settingsPrefs (the cached overview + the pending seat — the
// same truth serveSettingsGet serves). A cold/unparseable cache answers
// the born defaults (the migrations' own DEFAULTs: visible modules,
// 'yellow', 'default'/”, 'm', 'auto', 'regular').
func notebookPrefsOf(p settingsPrefs) notebookPrefs {
	// WEB-13 (the cull): ” (the column default — never written) composes
	// 'default' DIRECTLY (the legacy nb_font fallback died with the culled
	// slug family); a culled slug and any junk answer 'default' — a dead
	// face never resolves.
	latin := "default"
	if p.NbFontLatin == "default" || nbFontLatinSlugs[p.NbFontLatin] {
		latin = p.NbFontLatin
	}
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
	// WEB-13 (the re-scale): the four-rung ladder — a stored 's' (pre-0089
	// row on a stale replica) and any junk render 'm'.
	size := "m"
	if nbSizeRungOK(p.StickyFontSize) {
		size = p.StickyFontSize
	}
	// WEB-13 (the owner's #1): the paper's own rung — the same ladder.
	paperSize := "m"
	if nbSizeRungOK(p.SpFontSize) {
		paperSize = p.SpFontSize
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
		NbFontLatin: latin, NbFontFa: fa,
		StickyFontSize: size, SpFontSize: paperSize, SpToolbar: toolbar, NbWeight: weight,
		SpHeight: height, NbOrder: nbOrderOf(p.NbOrder),
	}
}

// nbOrderOf is nbOrderOf (quicknotes-helpers.ts at c9fdcc14): the CSV
// parse (allowlist + dedupe) with the missing members appended in the
// canonical order — ” (never written) answers the default order.
func nbOrderOf(raw string) []string {
	seen := map[string]bool{}
	ordered := []string{}
	for _, part := range strings.Split(raw, ",") {
		m := strings.TrimSpace(part)
		if m == "" || seen[m] {
			continue
		}
		for _, want := range nbModules {
			if m == want {
				seen[m] = true
				ordered = append(ordered, m)
				break
			}
		}
	}
	for _, m := range nbModules {
		if !seen[m] {
			ordered = append(ordered, m)
		}
	}
	return ordered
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
			NbFontLatin: "default", NbFontFa: "default",
			StickyFontSize: "m", SpFontSize: "m", SpToolbar: "auto", NbWeight: "regular",
			SpHeight: "m", NbOrder: []string{"scratch", "notes", "ld"},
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
