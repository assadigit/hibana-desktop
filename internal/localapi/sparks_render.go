package localapi

// sparks_render.go — the S24 spark-shelf FRAGMENT render stack: the ports
// the ideas family's htmx arms need, byte-exact against the server (the
// S19 rule 6 — the fragments are compared byte-for-byte by the differential
// battery). Parity sources (the repo's own files @ the pin):
//
//   - CAT_PAIRS + folderPair + isValidCatPair   src/lib/categories.ts
//   - timeAgo                                   src/lib/html.ts:158
//   - hlSpark + sparkHitBadgesHtml + sparkThumbHtml + sparkPinBtn +
//     sparkPresenceGlyphs + sparkCardHtml + sparkListFragment +
//     sparkKanbanHtml + sparkFolderBar + sparkFolderGrid + sparkFolderEmptyHtml +
//     sparkFolderHeaderHtml + sparkEmptyHtml + sparkSearchEmptyHtml +
//     loadSparkThumbs + loadSparkLinkPresence
//     src/routes/projects/helpers.ts (572-1004)
//   - icon()                                    src/lib/html.ts:55 (the
//     sadhana_render.go twin — ONE shared port)
//
// THE UPSTREAM WART (record-only, RECON §27): the folder BAR's home chip
// calls icon('folder', 'icon') (helpers.ts:866) but the pin's icon() has NO
// 'folder' case — the web itself renders the DEFAULT circle glyph there.
// The port matches the pin byte-for-byte (the default circle), never
// "fixing" it desktop-side; it retires with a web-side case addition.
//
// The esc/t/faDigits/icon/iconCls twins live in sadhana_render.go (the S19
// port — ONE shared twin, the §22.3 lesson).

import (
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// CAT_PAIRS — src/lib/categories.ts, the 16 curated tiles (reading order =
// the owner's list order). A unit test pins this against variables.css.
// ---------------------------------------------------------------------------

var catPairs = [16][2]string{
	{"#F0CCCC", "#682727"},
	{"#F0D9CC", "#683F27"},
	{"#F0E7CC", "#685727"},
	{"#ECF0CC", "#5F6827"},
	{"#DEF0CC", "#476827"},
	{"#D0F0CC", "#2F6827"},
	{"#CCF0D5", "#276837"},
	{"#CCF0E2", "#27684F"},
	{"#CCF0F0", "#276868"},
	{"#CCE2F0", "#274F68"},
	{"#CCD5F0", "#273768"},
	{"#D0CCF0", "#2F2768"},
	{"#DECCF0", "#472768"},
	{"#ECCCF0", "#5F2768"},
	{"#F0CCE7", "#682757"},
	{"#F0CCD9", "#68273F"},
}

var catPairSet = func() map[string]bool {
	m := map[string]bool{}
	for _, p := range catPairs {
		m[strings.ToUpper(p[0])+"/"+strings.ToUpper(p[1])] = true
	}
	return m
}()

// sparkIsValidCatPair — categories.ts isValidCatPair: both halves from the
// SAME curated tile (compared uppercased, the server's PAIR_SET shape).
func sparkIsValidCatPair(fill, ink string) bool {
	return catPairSet[strings.ToUpper(fill)+"/"+strings.ToUpper(ink)]
}

// sparkPair is one folder's identity pair (fill + ink).
type sparkPair struct{ Fill, Ink string }

// sparkFolderPair — helpers.ts folderPair: the stored curated tile, or the
// hash-of-id DEFAULT. h = (h*31 + charCodeAt(i))>>>0 over the id — JS's
// uint32 wraparound with unsigned semantics; Go's uint32 arithmetic is the
// same wrap (both are mod 2^32). charCodeAt on the id's chars: the ids are
// ASCII UUIDs, so byte indexing is char indexing here.
func sparkFolderPair(id string, colorFill, colorText *string) sparkPair {
	if colorFill != nil && colorText != nil && *colorFill != "" && *colorText != "" {
		return sparkPair{Fill: *colorFill, Ink: *colorText}
	}
	h := uint32(0)
	for i := 0; i < len(id); i++ {
		h = h*31 + uint32(id[i])
	}
	p := catPairs[h%16]
	return sparkPair{Fill: p[0], Ink: p[1]}
}

// ---------------------------------------------------------------------------
// timeAgo — src/lib/html.ts:158, the relative-time words (EN + FA).
// ---------------------------------------------------------------------------

// sparkTimeAgoAt renders timeAgo(iso) with `now` as the reference instant
// (the battery pins `now` so the words are deterministic; the live callers
// pass time.Now()).
func sparkTimeAgoAt(iso string, now time.Time, lang string) string {
	stamp, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		// JS new Date(invalid) → NaN → Math.floor(NaN/60000) = NaN → the m<1
		// branch is false (NaN<1 is false) and every later comparison is
		// false too, so unit stays undefined and fmt[unit] throws — never
		// reached on the server (the rows are always stamped). The honest
		// local twin: the m<1 arm ("just now") — a visible word, never a
		// crash; the rows the mirror carries are the server's own stamps.
		if lang == "fa" {
			return "همین حالا"
		}
		return "just now"
	}
	m := int64(now.Sub(stamp) / time.Minute)
	if m < 1 {
		if lang == "fa" {
			return "همین حالا"
		}
		return "just now"
	}
	var unit string
	var n int64
	switch {
	case m < 60:
		unit, n = "m", m
	case m < 1440:
		unit, n = "h", m/60
	case m < 43200:
		unit, n = "d", m/1440
	case m < 525600:
		unit, n = "mo", m/43200
	default:
		unit, n = "y", m/525600
	}
	var s string
	if lang == "fa" {
		switch unit {
		case "m":
			s = "{n} دقیقه پیش"
		case "h":
			s = "{n} ساعت پیش"
		case "d":
			s = "{n} روز پیش"
		case "mo":
			s = "{n} ماه پیش"
		default:
			s = "{n} سال پیش"
		}
		return strings.ReplaceAll(s, "{n}", faDigits(formatInt(n)))
	}
	switch unit {
	case "m":
		s = "{n}m ago"
	case "h":
		s = "{n}h ago"
	case "d":
		s = "{n}d ago"
	case "mo":
		s = "{n}mo ago"
	default:
		s = "{n}y ago"
	}
	return strings.ReplaceAll(s, "{n}", formatInt(n))
}

// formatInt is String(n) — the shared formatter (kept local: the sadhana
// ports carry their own num10; this is the plain digit twin).
func formatInt(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// ---------------------------------------------------------------------------
// hlSpark — helpers.ts:651, the search highlight (each slice escaped
// independently; a query that doesn't substring-match renders plain).
// ---------------------------------------------------------------------------

func hlSpark(text string, q string) string {
	safe := text
	if q == "" {
		return esc(safe)
	}
	idx := strings.Index(strings.ToLower(safe), strings.ToLower(q))
	if idx < 0 {
		return esc(safe)
	}
	// JS: safe.slice(0, idx) + '<mark…>' + esc(safe.slice(idx, idx+q.length))
	// + esc(safe.slice(idx + q.length)) — slice counts UTF-16 units.
	r := []rune(safe)
	uIdx := runeIdxForUTF16(r, idx)
	uEnd := runeIdxForUTF16(r, idx+utf16Len(q))
	if uIdx < 0 || uEnd < 0 || uIdx > uEnd || uEnd > len(r) {
		return esc(safe)
	}
	return esc(string(r[:uIdx])) + `<mark class="spark-hit">` + esc(string(r[uIdx:uEnd])) + `</mark>` + esc(string(r[uEnd:]))
}

// utf16Len is s.length in UTF-16 units (astral chars count 2).
func utf16Len(s string) int {
	n := 0
	for _, ch := range s {
		if ch > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// runeIdxForUTF16 maps a UTF-16 index over r to a rune index (-1 = out of
// range). Non-astral inputs (the ASCII/Persian corpus) map 1:1.
func runeIdxForUTF16(r []rune, u int) int {
	c := 0
	for i, ch := range r {
		if c >= u {
			return i
		}
		if ch > 0xFFFF {
			c += 2
		} else {
			c++
		}
	}
	if c == u {
		return len(r)
	}
	return -1
}

// ---------------------------------------------------------------------------
// sparkHit — the SparkHit interface (title/desc/tags/links/folder).
// ---------------------------------------------------------------------------

type sparkHit struct {
	Title  bool
	Desc   bool
	Tags   []string
	Links  []string
	Folder string
}

// sparkHitBadgesHTML — helpers.ts sparkHitBadgesHtml: one pill per reason,
// capped at 4 + the {n} more overflow (empty hit → no badges).
func sparkHitBadgesHTML(hit *sparkHit, lang string) string {
	if hit == nil {
		return ""
	}
	var badges []string
	if hit.Title {
		badges = append(badges, t(lang, "Title", "عنوان"))
	}
	if hit.Desc {
		badges = append(badges, t(lang, "Description", "توضیح"))
	}
	extra := len(hit.Tags) + len(hit.Links)
	if hit.Folder != "" {
		extra++
	}
	if extra > 4 {
		badges = append(badges, strings.ReplaceAll(
			t(lang, "{n} more fields", "{n} زمینهٔ دیگر"), "{n}",
			sparkDig(lang, extra)))
		return `<span class="spark-hit-badges" dir="auto">` + sparkBadgeList(badges) + `</span>`
	}
	for _, tg := range hit.Tags {
		badges = append(badges, strings.ReplaceAll(t(lang, "Tag: {n}", "برچسب: {n}"), "{n}", tg))
	}
	for _, l := range hit.Links {
		badges = append(badges, strings.ReplaceAll(t(lang, "Link: {n}", "پیوند: {n}"), "{n}", l))
	}
	if hit.Folder != "" {
		badges = append(badges, strings.ReplaceAll(t(lang, "Folder: {n}", "پوشه: {n}"), "{n}", hit.Folder))
	}
	if len(badges) == 0 {
		return ""
	}
	return `<span class="spark-hit-badges" dir="auto">` + sparkBadgeList(badges) + `</span>`
}

func sparkBadgeList(badges []string) string {
	var sb strings.Builder
	for _, b := range badges {
		sb.WriteString(`<span class="spark-hit-badge">`)
		sb.WriteString(esc(b))
		sb.WriteString(`</span>`)
	}
	return sb.String()
}

// sparkDig is faDigitsIf: the count in the lang's digits (helpers.ts:679).
func sparkDig(lang string, n int) string {
	if lang == "fa" {
		return faDigits(formatInt(int64(n)))
	}
	return formatInt(int64(n))
}

// ---------------------------------------------------------------------------
// The thumbnail + presence data (helpers.ts loadSparkThumbs +
// loadSparkLinkPresence — the mirrors' equivalents live in sparks.go; the
// types are shared here).
// ---------------------------------------------------------------------------

// sparkThumbMeta is SparkThumbMeta: the manual cover or the latest upload.
type sparkThumbMeta struct {
	ShotID   *string
	IsManual bool
}

// sparkPresence is SparkPresence: per-idea link + image counts.
type sparkPresence struct {
	Links  int
	Images int
}

// ---------------------------------------------------------------------------
// The per-card atoms — helpers.ts sparkThumbHtml/sparkPinBtn/
// sparkPresenceGlyphs/sparkCardHtml (765-795).
// ---------------------------------------------------------------------------

func sparkThumbHTML(shotID string, isManual bool, cls string, lang string) string {
	mark := ""
	if isManual {
		mark = `<span class="spark-cover-mark" role="img" aria-label="` + t(lang, "Cover image", "تصویر جلد") + `">` + icon("star") + `</span>`
	}
	return `<span class="` + cls + `"><img src="/api/media/screenshots/` + esc(shotID) + `/file?variant=thumb" alt="" loading="lazy" data-fallback>` + mark + `</span>`
}

func sparkPinBtn(p sparkProjectWire, lang string) string {
	on := p.PinnedAt != nil && *p.PinnedAt != ""
	cls := ""
	pressed := "false"
	fill := ""
	aria := t(lang, "Pin idea", "سنجاق‌کردن ایده")
	if on {
		cls = " is-on"
		pressed = "true"
		fill = ` fill="currentColor"`
		aria = t(lang, "Unpin idea", "برداشتن سنجاق ایده")
	}
	return `<button type="button" class="spark-pin` + cls + `" data-spark-pin="` + esc(p.ID) + `" data-nav-local aria-pressed="` + pressed + `" aria-label="` + esc(aria) + `" title="` + esc(aria) + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"` + fill + `><path d="M12 17v4M8.5 3.5h7l-.8 7.2 2.8 2.8v1.5H6.5v-1.5l2.8-2.8-.8-7.2Z"/></svg></button>`
}

func sparkPresenceGlyphs(pres *sparkPresence, lang string) string {
	if pres == nil || (pres.Links == 0 && pres.Images == 0) {
		return ""
	}
	var out []string
	if pres.Links != 0 {
		out = append(out, `<span class="spark-glyph" title="`+esc(strings.ReplaceAll(t(lang, "{n} links", "{n} پیوند"), "{n}", formatInt(int64(pres.Links))))+`">`+icon("link")+`</span>`)
	}
	if pres.Images != 0 {
		out = append(out, `<span class="spark-glyph" title="`+esc(strings.ReplaceAll(t(lang, "{n} images", "{n} تصویر"), "{n}", formatInt(int64(pres.Images))))+`">`+icon("image")+`</span>`)
	}
	return `<span class="spark-glyphs">` + strings.Join(out, "") + `</span>`
}

// sparkCardHTML — helpers.ts sparkCardHtml (765).
func sparkCardHTML(p sparkProjectWire, thumb *sparkThumbMeta, pres *sparkPresence, lang string, hit *sparkHit, q string) string {
	var th string
	if thumb != nil && thumb.ShotID != nil && *thumb.ShotID != "" {
		th = sparkThumbHTML(*thumb.ShotID, thumb.IsManual, "spark-card-thumb", lang)
	} else {
		th = `<span class="spark-card-thumb is-empty" aria-hidden="true">` + icon("image") + `</span>`
	}
	desc := ""
	if p.Description != "" {
		desc = `<span class="spark-card-desc muted small clip-2" dir="auto">` + hlSpark(p.Description, q) + `</span>`
	}
	pin := "0"
	pinnedCls := ""
	if p.PinnedAt != nil && *p.PinnedAt != "" {
		pin = "1"
		pinnedCls = " is-pinned"
	}
	updated := ""
	if p.UpdatedAt != nil {
		updated = *p.UpdatedAt
	}
	return `<article class="card spark-card` + pinnedCls + `" draggable="true" data-project-id="` + esc(p.ID) + `" data-pinned="` + pin + `">
    <a class="spark-card-link" href="/spark.html?id=` + esc(p.ID) + `" data-spark-expand>
      ` + th + `
      <span class="spark-card-body">
        <span class="spark-card-title" dir="auto" data-magic data-magic-save="/api/projects/` + esc(p.ID) + `" data-magic-field="title">` + hlSpark(p.Title, q) + `</span>
        ` + desc + `
        <span class="spark-card-meta muted small">` + sparkPresenceGlyphs(pres, lang) + `<span>` + esc(strings.ReplaceAll(t(lang, "Updated {t}", "به‌روزرسانی {t}"), "{t}", sparkTimeAgoAt(updated, sparkNow(), lang))) + `</span>` + sparkHitBadgesHTML(hit, lang) + `</span>
      </span>
    </a>
    ` + sparkPinBtn(p, lang) + `
  </article>`
}

// ---------------------------------------------------------------------------
// sparkListFragment — helpers.ts sparkListFragment (796): the CARDS/LIST/
// STICKY bodies (kanban composes its own columns).
// ---------------------------------------------------------------------------

func sparkListFragment(projects []sparkProjectWire, view string, lang string, thumbs map[string]*sparkThumbMeta, presence map[string]*sparkPresence, hits map[string]*sparkHit, q string) string {
	pinnedCount := 0
	for _, p := range projects {
		if p.PinnedAt != nil && *p.PinnedAt != "" {
			pinnedCount++
		}
	}
	compact := ""
	if pinnedCount > 5 {
		compact = " pins-compact"
	}
	if view == "list" {
		if len(projects) == 0 {
			return ""
		}
		var rows strings.Builder
		for _, p := range projects {
			var th string
			if tm := thumbs[p.ID]; tm != nil && tm.ShotID != nil && *tm.ShotID != "" {
				th = sparkThumbHTML(*tm.ShotID, tm.IsManual, "spark-row-thumb", lang)
			}
			updated := ""
			if p.UpdatedAt != nil {
				updated = *p.UpdatedAt
			}
			pin := "0"
			if p.PinnedAt != nil && *p.PinnedAt != "" {
				pin = "1"
			}
			rows.WriteString(`<tr draggable="true" data-project-id="` + esc(p.ID) + `" data-pinned="` + pin + `">
        <td class="spark-row-title">` + th + `<a href="/spark.html?id=` + esc(p.ID) + `" dir="auto" data-magic data-magic-save="/api/projects/` + esc(p.ID) + `" data-magic-field="title">` + hlSpark(p.Title, q) + `</a>` + sparkHitBadgesHTML(hits[p.ID], lang) + `</td>
        <td class="spark-row-ico">` + sparkPinBtn(p, lang) + sparkPresenceGlyphs(presence[p.ID], lang) + `</td>
        <td class="muted small">` + esc(sparkTimeAgoAt(updated, sparkNow(), lang)) + `</td>
      </tr>`)
		}
		return `<table class="projects-table spark-table` + compact + `"><thead><tr>
      <th>` + t(lang, "Title", "عنوان") + `</th>
      <th class="spark-ico-h" aria-label="` + t(lang, "Pin, links, images", "سنجاق، پیوند، تصویر") + `"></th>
      <th>` + t(lang, "Updated", "به‌روزرسانی") + `</th>
    </tr></thead><tbody>` + rows.String() + `</tbody></table>`
	}
	if view == "sticky" {
		if len(projects) == 0 {
			return ""
		}
		var cards strings.Builder
		for _, p := range projects {
			var th string
			if tm := thumbs[p.ID]; tm != nil && tm.ShotID != nil && *tm.ShotID != "" {
				th = sparkThumbHTML(*tm.ShotID, tm.IsManual, "spark-sticky-thumb", lang)
			}
			desc := ""
			if p.Description != "" {
				d := p.Description
				// description.slice(0, 80) — UTF-16 units.
				d = utf16Slice(d, 0, 80)
				desc = `<span class="muted small">` + hlSpark(d, q) + `…</span>`
			}
			pin := ""
			if p.PinnedAt != nil && *p.PinnedAt != "" {
				pin = " is-pinned"
			}
			cards.WriteString(`<article class="sticky-note` + pin + `" draggable="true" data-project-id="` + esc(p.ID) + `" data-nav-url="/spark.html?id=` + esc(p.ID) + `">
        ` + th + `<strong dir="auto" data-magic data-magic-save="/api/projects/` + esc(p.ID) + `" data-magic-field="title">` + hlSpark(p.Title, q) + `</strong>` + desc + sparkHitBadgesHTML(hits[p.ID], lang) + `
        ` + sparkPinBtn(p, lang) + `
      </article>`)
		}
		body := cards.String()
		if body == "" {
			body = `<div class="empty">` + t(lang, "No ideas here yet.", "هنوز ایده‌ای اینجا نیست.") + `</div>`
		}
		return `<div class="sticky-board` + compact + `">` + body + `</div>`
	}
	// cards (the default)
	if len(projects) == 0 {
		return ""
	}
	var cards strings.Builder
	for _, p := range projects {
		cards.WriteString(sparkCardHTML(p, thumbs[p.ID], presence[p.ID], lang, hits[p.ID], q))
		cards.WriteString("\n")
	}
	return `<div class="card-grid spark-grid` + compact + `">` + cards.String() + `</div>`
}

// utf16Slice is s.slice(a, b) in UTF-16 units.
func utf16Slice(s string, a, b int) string {
	r := []rune(s)
	ra := runeIdxForUTF16(r, a)
	rb := runeIdxForUTF16(r, b)
	if ra < 0 || rb < 0 || ra > rb || rb > len(r) {
		return ""
	}
	return string(r[ra:rb])
}

// ---------------------------------------------------------------------------
// sparkKanbanHTML — helpers.ts sparkKanbanHtml (841).
// ---------------------------------------------------------------------------

func sparkKanbanHTML(projects []sparkProjectWire, folders []sparkFolderWire, lang string, hits map[string]*sparkHit, q string) string {
	byFolder := func(fid *string) []sparkProjectWire {
		var out []sparkProjectWire
		for _, p := range projects {
			pf := p.FolderID
			if pf == nil || *pf == "" {
				pf = nil
			}
			if (pf == nil && fid == nil) || (pf != nil && fid != nil && *pf == *fid) {
				out = append(out, p)
			}
		}
		return out
	}
	col := func(key string, label string, rows []sparkProjectWire, glyph string, fill string) string {
		var cards strings.Builder
		for _, p := range p2slice(rows) {
			updated := ""
			if p.UpdatedAt != nil {
				updated = *p.UpdatedAt
			}
			cards.WriteString(`<div class="card kanban-card" draggable="true" data-project-id="` + esc(p.ID) + `" data-nav-url="/spark.html?id=` + esc(p.ID) + `">
      <strong dir="auto" data-magic data-magic-save="/api/projects/` + esc(p.ID) + `" data-magic-field="title">` + hlSpark(p.Title, q) + `</strong>
      <div class="muted small">` + esc(sparkTimeAgoAt(updated, sparkNow(), lang)) + `</div>` + sparkHitBadgesHTML(hits[p.ID], lang) + `
    </div>`)
		}
		body := cards.String()
		if body == "" {
			body = `<div class="kanban-empty">` + t(lang, "Drop here", "اینجا رها کن") + `</div>`
		}
		return `<div class="kanban-col" data-spark-folder="` + esc(key) + `">
    <h4 class="kanban-col-head"><span class="spark-kb-glyph" aria-hidden="true">` + glyph + `</span><span class="kanban-col-label">` + esc(label) + `</span><span class="sf-dot" style="background:` + fill + `" aria-hidden="true"></span><b class="board-count">` + sparkDig(lang, len(rows)) + `</b></h4>
    ` + body + `
  </div>`
	}
	var cols strings.Builder
	for _, f := range folders {
		glyph := iconCls("folder-plus", "icon")
		if f.Icon != nil && *f.Icon != "" {
			glyph = esc(*f.Icon)
		}
		var fid *string
		id := f.ID
		fid = &id
		pair := sparkFolderPair(f.ID, f.ColorFill, f.ColorText)
		cols.WriteString(col(f.ID, f.Name, byFolder(fid), glyph, pair.Fill))
	}
	cols.WriteString(col("", t(lang, "No folder", "بدون پوشه"), byFolder(nil), iconCls("folder-plus", "icon"), "transparent"))
	return `<div class="kanban">` + cols.String() + `</div>`
}

// p2slice is the identity helper for the rows param (kept for the col
// closure's readability; Go needs no spread).
func p2slice(rows []sparkProjectWire) []sparkProjectWire { return rows }

// ---------------------------------------------------------------------------
// sparkFolderBarHTML — helpers.ts sparkFolderBar (858).
// ---------------------------------------------------------------------------

func sparkFolderBarHTML(folders []sparkFolderWire, unfiled int, activeFolder *string, lang string) string {
	act := ""
	if activeFolder != nil {
		act = *activeFolder
	}
	chip := func(key, label string, count int) string {
		isActive := ""
		if act == key {
			isActive = " is-active"
		}
		return `<button type="button" class="sf-chip` + isActive + `" data-sf="` + esc(key) + `"><span class="sf-label">` + esc(label) + `</span> <span class="sf-n">` + sparkDig(lang, count) + `</span></button>`
	}
	// THE UPSTREAM WART: icon('folder', 'icon') has no 'folder' case at the
	// pin — the web renders the DEFAULT circle glyph (helpers.ts:866 + the
	// html.ts default). The port matches it; RECON §27 records the wart.
	homeChip := `<button type="button" class="sf-chip sf-home" data-sf="" title="` + t(lang, "All folders", "همهٔ پوشه‌ها") + `">` + iconCls("folder", "icon") + ` <span class="sf-label">` + t(lang, "Folders", "پوشه‌ها") + `</span></button>`
	allActive := ""
	if act == "all" || act == "" {
		allActive = " is-active"
	}
	total := unfiled
	for _, f := range folders {
		total += f.N
	}
	parts := []string{
		homeChip,
		`<button type="button" class="sf-chip` + allActive + `" data-sf="all"><span class="sf-label">` + t(lang, "All", "همه") + `</span> <span class="sf-n">` + sparkDig(lang, total) + `</span></button>`,
	}
	for _, f := range folders {
		pair := sparkFolderPair(f.ID, f.ColorFill, f.ColorText)
		isActive := ""
		if act == f.ID {
			isActive = " is-active"
		}
		var iconHTML string
		if f.Icon != nil && *f.Icon != "" {
			iconHTML = `<span class="sf-emoji" aria-hidden="true">` + esc(*f.Icon) + `</span>`
		} else {
			iconHTML = `<span class="sf-dot" style="background:` + pair.Fill + `" aria-hidden="true"></span>`
		}
		var iconAttr string
		if f.Icon != nil {
			iconAttr = esc(*f.Icon)
		}
		parts = append(parts, `<span class="sf-item" data-sf-icon="`+iconAttr+`" data-sf-pair="`+pair.Fill+`|`+pair.Ink+`"><button type="button" class="sf-chip`+isActive+`" data-sf="`+esc(f.ID)+`" title="`+esc(f.Name)+`">`+iconHTML+`<span class="sf-label">`+esc(f.Name)+`</span> <span class="sf-n">`+sparkDig(lang, f.N)+`</span></button><button type="button" class="sf-more" data-sf-menu="`+esc(f.ID)+`" aria-label="`+t(lang, "Folder actions", "کارهای پوشه")+`" title="`+t(lang, "Folder actions", "کارهای پوشه")+`">`+icon("more-h")+`</button></span>`)
	}
	if len(folders) > 0 {
		parts = append(parts, chip("none", t(lang, "No folder", "بدون پوشه"), unfiled))
	}
	parts = append(parts, `<button type="button" class="sf-chip sf-new" data-sf-new title="`+t(lang, "New folder", "پوشه جدید")+`" aria-label="`+t(lang, "New folder", "پوشه جدید")+`">`+icon("plus")+`</button>`)
	return `<div class="sf-bar" data-sf-bar role="group" aria-label="` + t(lang, "Folders", "پوشه‌ها") + `">` + strings.Join(parts, "") + `</div>`
}

// ---------------------------------------------------------------------------
// sparkFolderGridHTML — helpers.ts sparkFolderGrid (890).
// ---------------------------------------------------------------------------

func sparkFolderGridHTML(folders []sparkFolderWire, unfiled int, lang string) string {
	totalIdeas := unfiled
	for _, f := range folders {
		totalIdeas += f.N
	}
	if len(folders) == 0 && totalIdeas == 0 {
		return sparkEmptyHTML(lang)
	}
	var cards strings.Builder
	for _, f := range folders {
		pair := sparkFolderPair(f.ID, f.ColorFill, f.ColorText)
		var iconHTML string
		var iconStyle string
		if f.Icon != nil && *f.Icon != "" {
			iconStyle = ` style="background:` + pair.Fill + `;color:` + pair.Ink + `"`
			iconHTML = `<span class="spark-folder-emoji" role="img" aria-label="` + esc(f.Name) + `">` + esc(*f.Icon) + `</span>`
		} else {
			iconHTML = icon("folder-plus")
		}
		cards.WriteString(`<div class="spark-folder-card" data-sf="` + esc(f.ID) + `" data-sf-icon="` + esc(derefOrEmpty(f.Icon)) + `" data-sf-pair="` + pair.Fill + `|` + pair.Ink + `" style="--folder-fill:` + pair.Fill + `;--folder-ink:` + pair.Ink + `" draggable="false">
      <span class="spark-folder-bar" aria-hidden="true"></span>
      <div class="spark-folder-icon"` + iconStyle + `>` + iconHTML + `</div>
      <div class="spark-folder-name" dir="auto">` + esc(f.Name) + `</div>
      <div class="spark-folder-count">` + sparkDig(lang, f.N) + ` ` + t(lang, pluralIdeas(f.N), pluralIdeasFA(f.N)) + `</div>
      <button type="button" class="ghost small spark-folder-menu" data-sf-menu="` + esc(f.ID) + `" aria-label="` + t(lang, "Folder actions", "کارهای پوشه") + `" title="` + t(lang, "Folder actions", "کارهای پوشه") + `">` + icon("more-h") + `</button>
    </div>`)
	}
	unfiledCard := ""
	if unfiled > 0 {
		unfiledCard = `<div class="spark-folder-card spark-folder-unfiled" data-sf="none">
      <div class="spark-folder-icon">` + icon("folder-plus") + `</div>
      <div class="spark-folder-name">` + t(lang, "No folder", "بدون پوشه") + `</div>
      <div class="spark-folder-count">` + sparkDig(lang, unfiled) + ` ` + t(lang, pluralIdeas(unfiled), pluralIdeasFA(unfiled)) + `</div>
    </div>`
	}
	allCard := `<div class="spark-folder-card spark-folder-all" data-sf="all">
      <div class="spark-folder-icon">` + icon("list-check") + `</div>
      <div class="spark-folder-name">` + t(lang, "All ideas", "همهٔ ایده‌ها") + `</div>
      <div class="spark-folder-count">` + sparkDig(lang, totalIdeas) + ` ` + t(lang, pluralIdeas(totalIdeas), pluralIdeasFA(totalIdeas)) + `</div>
    </div>`
	newBtn := `<button type="button" class="spark-folder-card spark-folder-new" data-sf-new title="` + t(lang, "New folder", "پوشه جدید") + `">
      <div class="spark-folder-icon">` + icon("plus") + `</div>
      <div class="spark-folder-name">` + t(lang, "New folder", "پوشه جدید") + `</div>
    </button>`
	return `<div class="spark-folder-grid">` + allCard + cards.String() + unfiledCard + newBtn + `</div>`
}

func pluralIdeas(n int) string {
	if n == 1 {
		return "idea"
	}
	return "ideas"
}
func pluralIdeasFA(n int) string {
	if n == 1 {
		return "ایده"
	}
	return "ایده"
}

func derefOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---------------------------------------------------------------------------
// sparkFolderEmptyHTML — helpers.ts sparkFolderEmptyHtml (936).
// ---------------------------------------------------------------------------

func sparkFolderEmptyHTML(kind string, folderIcon *string, folders []sparkFolderWire, lang string) string {
	var where string
	switch kind {
	case "folder":
		where = t(lang, "No ideas yet in this folder.", "هنوز ایده‌ای در این پوشه نیست.")
	case "none":
		where = t(lang, "No unfiled ideas — everything lives in a folder.", "ایدهٔ بدون پوشه‌ای نیست — همه در پوشه‌ها هستند.")
	default:
		if len(folders) > 0 {
			where = t(lang, "No ideas yet — folders are ready and waiting.", "هنوز ایده‌ای نیست — پوشه‌ها آماده‌اند.")
		} else {
			where = t(lang, "No ideas yet!", "هنوز ایده‌ای نیست!")
		}
	}
	var iconHTML string
	if kind == "folder" {
		if folderIcon != nil && *folderIcon != "" {
			iconHTML = `<span aria-hidden="true">` + esc(*folderIcon) + `</span>`
		} else {
			iconHTML = icon("folder-plus")
		}
	} else {
		iconHTML = icon("idea")
	}
	return `<div class="empty-state empty spark-folder-empty" data-spark-empty="` + esc(kind) + `">
    <span class="empty-state-icon" aria-hidden="true">` + iconHTML + `</span>
    <p class="empty-state-text">` + where + `</p>
    <div class="empty-state-actions">
      <button type="button" class="empty-state-cta btn" data-quickadd-open>` + iconCls("idea", "icon") + ` ` + t(lang, "Capture a new idea", "ثبت ایده جدید") + `</button>
    </div>
  </div>`
}

// ---------------------------------------------------------------------------
// sparkEmptyHTML + sparkSearchEmptyHTML — helpers.ts 572 + 739.
// ---------------------------------------------------------------------------

func sparkEmptyHTML(lang string) string {
	return `<div class="empty-state empty">
    <span class="empty-state-icon" aria-hidden="true">` + icon("idea") + `</span>
    <p class="empty-state-title">` + t(lang, "No ideas yet!", "هنوز ایده ای رو ثبت نکردی!") + `</p>
    <p class="empty-state-text">` + t(lang, "Capture your first idea — it stays safe here until the moment is right to pursue it.", "اولین ایده‌ات را ثبت کن، اینجا امن می‌ماند تا وقتی برای فرصت کنی به آن بپردازی.") + `</p>
    <div class="empty-state-actions">
      <button type="button" class="empty-state-cta btn" data-quickadd-open>` + iconCls("idea", "icon") + ` ` + t(lang, "Capture a new idea", "ثبت ایده جدید") + `</button>
      <button type="button" class="empty-state-cta btn ghost" data-sf-new>` + iconCls("folder-plus", "icon") + ` ` + t(lang, "New folder", "پوشهٔ جدید") + `</button>
    </div>
  </div>`
}

func sparkSearchEmptyHTML(lang string) string {
	return `<div class="empty-state empty spark-search-empty">
    <span class="empty-state-icon" aria-hidden="true">` + icon("search") + `</span>
    <p class="empty-state-title">` + t(lang, "No matches", "نتیجه‌ای پیدا نشد") + `</p>
    <p class="empty-state-text">` + t(lang, "Nothing matches your search — try another word, or clear it with the ✕ to see every idea.", "چیزی با جست‌وجوی تو مطابقت ندارد — واژهٔ دیگری را امتحان کن، یا با ✕ جست‌وجو را پاک کن تا همهٔ ایده‌ها را ببینی.") + `</p>
  </div>`
}

// ---------------------------------------------------------------------------
// sparkFolderHeaderHTML — helpers.ts sparkFolderHeaderHtml (709): the
// banner/pastel header + the name/count/Updated metrics.
// ---------------------------------------------------------------------------

func sparkFolderHeaderHTML(f sparkFolderWire, count int, lastUpdated *string, lang string) string {
	pair := sparkFolderPair(f.ID, f.ColorFill, f.ColorText)
	hasBanner := f.BannerPath != nil && *f.BannerPath != ""
	banner := ""
	if hasBanner {
		// M40/S2 (the identity caching law, B2 — D-192): the
		// version-stamped src — the projects/helpers.ts:718 byte-twin
		// (identityFileURL: ?v=<basename> iff the charset guard passes).
		banner = `<img class="sfh-banner-img" src="` + identityFileURL("/api/projects/sparks/folders/"+esc(f.ID)+"/banner/file", *f.BannerPath) + `" alt="" data-sfh-img loading="lazy">`
	}
	var prompt string
	if hasBanner {
		prompt = `<div class="sfh-actions" data-sfh-actions>
        <button type="button" class="sfh-act" data-sfh-change>` + iconCls("image", "icon") + ` <span>` + t(lang, "Change banner", "تعویض بنر") + `</span></button>
        <button type="button" class="sfh-act sfh-act-x" data-sfh-remove aria-label="` + t(lang, "Remove banner", "حذف بنر") + `" title="` + t(lang, "Remove banner", "حذف بنر") + `">` + icon("x") + `</button>
      </div>`
	} else {
		prompt = `<button type="button" class="sfh-prompt" data-sfh-upload>` + iconCls("image", "icon") + ` <span>` + t(lang, "Upload a banner", "بارگذاری بنر") + `</span></button>`
	}
	metrics := strings.ReplaceAll(t(lang, "{n} ideas", "{n} ایده"), "{n}", sparkDig(lang, count))
	if lastUpdated != nil && *lastUpdated != "" {
		metrics += ` · ` + strings.ReplaceAll(t(lang, "Updated {t}", "به‌روزرسانی {t}"), "{t}", sparkTimeAgoAt(*lastUpdated, sparkNow(), lang))
	}
	bannerCls := ""
	if hasBanner {
		bannerCls = " has-banner"
	}
	var emoji string
	if f.Icon != nil && *f.Icon != "" {
		emoji = `<span class="sfh-emoji" aria-hidden="true">` + esc(*f.Icon) + ` </span>`
	}
	return `<header class="sfh" data-sfh-folder="` + esc(f.ID) + `" style="--folder-fill:` + pair.Fill + `;--folder-ink:` + pair.Ink + `">
    <div class="sfh-banner` + bannerCls + `">` + banner + prompt + `</div>
    <div class="sfh-meta">
      <h2 class="sfh-name">` + emoji + `<span dir="auto">` + esc(f.Name) + `</span></h2>
      <p class="sfh-metrics muted small">` + metrics + `</p>
    </div>
  </header>`
}
