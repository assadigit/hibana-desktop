package localapi

// detail_card.go — M22b (the mirror-v12 round's desktop half, part 2): the
// detail fragment's CARD FAMILY — the per-task render helpers
// detail-helpers.ts:222-607 own (the meta line, the priority labels, the
// markdown-lite title renderer, the deadline row, the dep badges, the
// category chip, the sprint badge, the label chips, the sync badge) +
// agentChip (:33). Every function is byte-exact with the TS twin at the
// island pin 9b12b7e0 — the fragment battery compares the assembled
// detailHtml live vs local BYTE FOR BYTE (the M11 fragment law).
//
// The render context (one instant per render): the lang + the now the
// server's own closures would read.

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// detailRenderCtx is the render closure set the TS template carries.
type detailRenderCtx struct {
	lang string
	now  time.Time

	tagsByTask   map[string][]taskTagWire
	sprintByID   map[string]*sprintWire
	catByID      map[string]*categoryWire
	pinsByTask   map[string]int
	taskByID     map[string]*detailTaskWire
	depBlockedBy map[string][]string
	depBlocksIds map[string][]string
	depStatusBy  map[string]string
}

// agentChip is detail-helpers.ts:33 — the MCP actor chip on history rows.
func (c *detailRenderCtx) agentChip(actor string) string {
	return `<span dir="auto" class="pd-tag pd-agent-tag" title="` + esc(t(c.lang, "Written by an AI agent through Hibana AI access", "نوشتهٔ یک عامل هوش مصنوعی از طریق دسترسی هوش مصنوعی هیبانا")) + `"><i class="pd-tag-dot" style="background:#8b7bd8"></i>` + esc(t(c.lang, "Agent", "عامل")) + `: ` + esc(actor) + `</span>`
}

// taskMetaLabel is detail-helpers.ts:227 — date + CLOCK (Jalali + FA digits
// when fa, Gregorian + 12h clock when en; done tasks freeze on done_at).
func (c *detailRenderCtx) taskMetaLabel(task *detailTaskWire) string {
	done := task.Status == "done" && task.DoneAt != nil
	stamp := task.CreatedAt
	if done {
		stamp = *task.DoneAt
	}
	dt, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		dt = c.now
	}
	dt = dt.UTC()
	hh := dt.Hour()
	mm := twoDigits(dt.Minute())
	if c.lang == "fa" {
		jy, jm, jd := toJalali(dt.Year(), int(dt.Month()), dt.Day())
		prefix := ""
		if done {
			prefix = "✓ "
		}
		return prefix + faDigits(strconv.Itoa(jd)) + ` ` + jMonthNames[jm-1] + ` ` + faDigits(strconv.Itoa(jy)) + ` · ` + faDigits(twoDigits(hh)) + `:` + faDigits(mm)
	}
	h12 := hh % 12
	if h12 == 0 {
		h12 = 12
	}
	prefix := ""
	if done {
		prefix = "✓ "
	}
	ampm := "PM"
	if hh < 12 {
		ampm = "AM"
	}
	return prefix + strconv.Itoa(dt.Day()) + ` ` + gMonthAbbr[int(dt.Month())-1] + ` ` + strconv.Itoa(dt.Year()) + ` · ` + strconv.Itoa(h12) + `:` + mm + ` ` + ampm
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// prioLabel is detail-helpers.ts:252 — the four priorities' owner wording.
func (c *detailRenderCtx) prioLabel(p string) string {
	var pair [2]string
	switch p {
	case "urgent":
		pair = [2]string{"Urgent", "فوری"}
	case "high":
		pair = [2]string{"High Priority", "اولویت بالا"}
	case "low":
		pair = [2]string{"Low Priority", "اولویت کم"}
	default: // "medium"
		pair = [2]string{"Medium Priority", "اولویت متوسط"}
	}
	if c.lang == "fa" {
		return pair[1]
	}
	return pair[0]
}

// prioKey is the TS `t.priority || 'medium'` fallback.
func prioKey(p string) string {
	if p == "" {
		return "medium"
	}
	return p
}

// taskTagChips is detail-helpers.ts:276 — the colored pills under the title.
func (c *detailRenderCtx) taskTagChips(taskID string) string {
	list := c.tagsByTask[taskID]
	if len(list) == 0 {
		return ""
	}
	var parts strings.Builder
	parts.WriteString(`<span class="pd-task-tags">`)
	for _, tg := range list {
		parts.WriteString(`<span dir="auto" class="pd-tag" data-pd-tag-name="` + esc(tg.Name) + `"><i class="pd-tag-dot" style="background:` + esc(tg.Color) + `"></i>` + esc(tg.Name) + `</span>`)
	}
	parts.WriteString(`</span>`)
	return parts.String()
}

// taskTagsAttr is detail-helpers.ts:283 — the data-pd-tags JSON (name+color
// pairs, JSON.stringify's own escaping then esc's).
func (c *detailRenderCtx) taskTagsAttr(taskID string) string {
	list := c.tagsByTask[taskID]
	type pair struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	pairs := make([]pair, 0, len(list))
	for _, tg := range list {
		pairs = append(pairs, pair{Name: tg.Name, Color: tg.Color})
	}
	b, err := marshalJSON(pairs)
	if err != nil {
		return ""
	}
	return esc(b)
}

// sprintBadgeHTML is detail-helpers.ts:303 — the card's sprint chip
// (byte-identical to board-page.js's sprintRowHtml).
func (c *detailRenderCtx) sprintBadgeHTML(sid *string) string {
	if sid == nil || *sid == "" {
		return ""
	}
	sp, ok := c.sprintByID[*sid]
	if !ok {
		return ""
	}
	glyph := "◆ "
	if sp.Emoji != nil && *sp.Emoji != "" {
		glyph = *sp.Emoji + " "
	}
	return `<span class="db-sprint-badge">` + esc(glyph+sp.Name) + `</span>`
}

// The deadline row's constants (detail-helpers.ts:317-322 + the icons).
const detailDueIcon = `<svg class="icon db-due-ic" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5" width="17" height="15" rx="2"/><path d="M8 3v4M16 3v4M3.5 10h17"/><circle cx="12" cy="15.2" r="3.1"/><path d="M12 13.9v1.5l1 .7"/></svg>`
const detailDepBlockedIcon = `<svg class="icon db-dep-ic" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8.5"/><path d="M8.4 12h7.2"/></svg>`
const detailDepReadyIcon = `<svg class="icon db-dep-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>`
const detailDepBlocksIcon = `<svg class="icon db-dep-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h13"/><path d="M13 6.5l5.5 5.5-5.5 5.5"/></svg>`

const detailH48Ms = float64(48 * 3600000)
const detailD7Ms = float64(7 * 86400000)

// dueStateOf is detail-helpers.ts:323 — the §12.3 classification at the
// exact 48h/7d boundaries (” on the null triple, 'done' has no countdown).
func (c *detailRenderCtx) dueStateOf(t *detailTaskWire) string {
	if t.EffectiveDueAt == nil {
		return ""
	}
	if t.Status == "done" {
		return "done"
	}
	dueMs := parseISOms(*t.EffectiveDueAt)
	rem := dueMs - float64(c.now.UnixMilli())
	if rem <= 0 {
		return "overdue"
	}
	if rem <= detailH48Ms {
		return "urgent"
	}
	if rem <= detailD7Ms {
		return "approaching"
	}
	return "comfortable"
}

// dueElapsedPct is detail-helpers.ts:332 — the §12.2 ratio, clamped 0-100.
func (c *detailRenderCtx) dueElapsedPct(t *detailTaskWire) int {
	if t.EffectiveDueAt == nil {
		return 0
	}
	nowMs := float64(c.now.UnixMilli())
	dueMs := parseISOms(*t.EffectiveDueAt)
	originMs := dueMs
	if t.EffectiveDueOrigin != nil {
		originMs = parseISOms(*t.EffectiveDueOrigin)
	}
	if nowMs >= dueMs {
		return 100
	}
	if dueMs <= originMs || nowMs <= originMs {
		return 0
	}
	pct := int(math.Floor((nowMs-originMs)/(dueMs-originMs)*100 + 0.5))
	if pct > 100 {
		pct = 100
	}
	if pct < 0 {
		pct = 0
	}
	return pct
}

// parseISOms is Date.parse's ms instant (the render's own rows are the
// server's ISO stamps; an unparseable stamp reads as 0 — never reached on
// the server's own data).
func parseISOms(iso string) float64 {
	dt, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return 0
	}
	return float64(dt.UnixMilli())
}

// dueDayLabel is detail-helpers.ts:327 — '۲۱ شهریور' / 'Sep 21'.
func (c *detailRenderCtx) dueDayLabel(ms float64) string {
	dt := time.UnixMilli(int64(ms)).UTC()
	if c.lang == "fa" {
		jy, jm, jd := toJalali(dt.Year(), int(dt.Month()), dt.Day())
		_ = jy
		return faDigits(strconv.Itoa(jd)) + ` ` + jMonthNames[jm-1]
	}
	return gMonthAbbr[int(dt.Month())-1] + ` ` + strconv.Itoa(dt.Day())
}

// utcDayIdx is detail-helpers.ts:339.
func utcDayIdx(ms float64) int64 {
	return int64(math.Floor(ms / 86400000))
}

// dueLeftLabel is detail-helpers.ts:340 — the today/tomorrow/overdue/days
// forms + the standalone verdict.
func (c *detailRenderCtx) dueLeftLabel(dueMs float64) (left string, standalone bool) {
	nowMs := float64(c.now.UnixMilli())
	if nowMs >= dueMs {
		days := utcDayIdx(nowMs) - utcDayIdx(dueMs)
		if days >= 2 {
			return tN(c.lang, "Overdue by {n} days", "{n} روز گذشته", c.dig(int(days))), true
		}
		if days == 1 {
			return tN(c.lang, "Overdue by {n} day", "{n} روز گذشته", c.dig(1)), true
		}
		h := int(math.Floor((nowMs-dueMs)/3600000 + 0.5))
		if h < 1 {
			h = 1
		}
		return tN(c.lang, "Overdue by {n}h", "{n} ساعت گذشته", c.dig(h)), true
	}
	days := utcDayIdx(dueMs) - utcDayIdx(nowMs)
	if days == 0 {
		return t(c.lang, "Due today", "مهلت امروز"), true
	}
	if days == 1 {
		return t(c.lang, "Due tomorrow", "مهلت فردا"), true
	}
	return tN(c.lang, "{n} days left", "{n} روز مانده", c.dig(int(days))), false
}

// dig is the ctx's own digit renderer.
func (c *detailRenderCtx) dig(n int) string { return dig(c.lang, n) }

// deadlineRowHTML is detail-helpers.ts:345 — the deadline row + thin bar,
// ” on the null triple.
func (c *detailRenderCtx) deadlineRowHTML(task *detailTaskWire) string {
	state := c.dueStateOf(task)
	if state == "" || task.EffectiveDueAt == nil {
		return ""
	}
	pct := c.dueElapsedPct(task)
	dueMs := parseISOms(*task.EffectiveDueAt)
	sprintSrc := task.EffectiveDueSource != nil && *task.EffectiveDueSource == "sprint"
	var label string
	if state == "done" {
		if sprintSrc {
			label = `✓ ` + t(c.lang, "Done", "انجام شد") + ` · ` + t(c.lang, "Sprint deadline", "مهلت اسپرینت") + ` · ` + c.dueDayLabel(dueMs)
		} else {
			label = `✓ ` + t(c.lang, "Done", "انجام شد") + ` · ` + tD(c.lang, "Due {d}", "مهلت {d}", c.dueDayLabel(dueMs))
		}
	} else {
		left, standalone := c.dueLeftLabel(dueMs)
		if sprintSrc {
			label = t(c.lang, "Sprint deadline", "مهلت اسپرینت") + ` · ` + left
		} else if standalone {
			label = left
		} else {
			label = tD(c.lang, "Due {d}", "مهلت {d}", c.dueDayLabel(dueMs)) + ` · ` + left
		}
	}
	extHint := t(c.lang, "Extend deadline", "تمدید مهلت")
	extBtn := ""
	if task.ID != "" {
		extBtn = `<button type="button" class="db-due-ext" data-db-extend="` + esc(task.ID) + `" title="` + esc(extHint) + `" aria-label="` + esc(extHint) + `"><svg class="icon db-due-ext-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 4h6v6"/><path d="M20 4l-9 9"/><path d="M9 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3"/></svg></button>`
	}
	return `<span class="db-due-row st-` + state + `">` + detailDueIcon + `<span class="db-due-txt" dir="auto">` + esc(label) + `</span>` + extBtn + `</span>` +
		`<span class="db-due-bar" aria-hidden="true"><span class="db-due-fill st-` + state + `" style="width:` + strconv.Itoa(pct) + `%"></span></span>`
}

// depBadgeHTMLFor is the card's dep badges over the fold's own edge join.
func (c *detailRenderCtx) depBadgeHTMLFor(task *detailTaskWire) string {
	return c.depBadgeHTML(c.depBlockedBy, c.depBlocksIds, c.depStatusBy, task.ID)
}

// depBadgeHTML is detail-helpers.ts:375 — the blocked/ready/blocks badges.
func (c *detailRenderCtx) depBadgeHTML(depBlockedBy, depBlocksIds map[string][]string, depStatusBy map[string]string, taskID string) string {
	blockerIDs := depBlockedBy[taskID]
	blocksIDs := depBlocksIds[taskID]
	if len(blockerIDs) == 0 && len(blocksIDs) == 0 {
		return ""
	}
	open := 0
	for _, bid := range blockerIDs {
		if depStatusBy[bid] != "done" {
			open++
		}
	}
	st := ""
	if len(blockerIDs) > 0 {
		if open > 0 {
			st = "blocked"
		} else {
			st = "ready"
		}
	}
	html := `<span class="db-dep-row">`
	if len(blockerIDs) > 0 {
		var label string
		if st == "ready" {
			label = t(c.lang, "Ready", "آماده")
		} else if len(blockerIDs) > 1 {
			label = tN(c.lang, "Blocked · {n}", "مسدود · {n}", c.dig(len(blockerIDs)))
		} else {
			label = t(c.lang, "Blocked", "مسدود")
		}
		var hint string
		if st == "ready" {
			hint = t(c.lang, "All blockers are complete — this task is ready.", "همهٔ مسدودکننده‌ها کامل شده‌اند — این وظیفه آماده است.")
		} else {
			hint = tN(c.lang, "Blocked by {n} task(s) — open the task to see them.", "مسدود توسط {n} وظیفه — برای دیدن آن‌ها وظیفه را باز کن.", c.dig(len(blockerIDs)))
		}
		iconHTML := detailDepBlockedIcon
		if st == "ready" {
			iconHTML = detailDepReadyIcon
		}
		html += `<span class="db-dep-badge st-` + st + `" title="` + esc(hint) + `">` + iconHTML + `<span class="db-dep-badge-txt" dir="auto">` + esc(label) + `</span></span>`
	}
	if len(blocksIDs) > 0 {
		label := tN(c.lang, "Blocks {n}", "مسدودکنندهٔ {n}", c.dig(len(blocksIDs)))
		hint := tN(c.lang, "This task blocks {n} task(s).", "این وظیفه {n} وظیفه را مسدود می‌کند.", c.dig(len(blocksIDs)))
		html += `<span class="db-dep-badge st-blocks" title="` + esc(hint) + `">` + detailDepBlocksIcon + `<span class="db-dep-badge-txt" dir="auto">` + esc(label) + `</span></span>`
	}
	html += `</span>`
	return html
}

// catChipHTML is detail-helpers.ts:437 — the category chip above the title.
func (c *detailRenderCtx) catChipHTML(categoryID *string) string {
	if categoryID == nil || *categoryID == "" {
		return ""
	}
	row, ok := c.catByID[*categoryID]
	if !ok {
		return ""
	}
	return `<span class="cat-chip" style="background:` + esc(row.ColorFill) + `;color:` + esc(row.ColorText) + `" dir="auto">` + esc(row.Name) + `</span>`
}

// ------------------------------------------------------------------ renderTitle

// The markdown-lite title renderer (detail-helpers.ts:453-526) — the fence /
// bold / underline / strike / bullet / ordered / align line walk over the
// ESCAPED string. The regexes are the TS twins', compiled once.
var (
	titleFenceTestRe    = regexp.MustCompile("(^|\\n)\\s*```")
	titleBoldTestRe     = regexp.MustCompile(`\*\*[^*\n]+\*\*`)
	titleUnderlineTest  = regexp.MustCompile(`__[^_\n]+__`)
	titleStrikeTest     = regexp.MustCompile(`~~[^~\n]+~~`)
	titleBulletTestRe   = regexp.MustCompile("(^|\\n)\\s*[-*]\\s+")
	titleOrderedTestRe  = regexp.MustCompile("(^|\\n)\\s*\\d+\\.\\s+")
	titleAlignTestRe    = regexp.MustCompile("(^|\\n)\\s*\\{:(?:left|center|right|justify)\\}")
	titleOpenFenceRe    = regexp.MustCompile("^\\s*```")
	titleAlignLineRe    = regexp.MustCompile(`^(\s*)\{:(left|center|right|justify)\}(.*)$`)
	titleBulletLineRe   = regexp.MustCompile(`^(\s*)(?:[-*])\s+(.*)$`)
	titleOrderedLineRe  = regexp.MustCompile(`^(\s*)(\d+)\.\s+(.*)$`)
	titleBoldInlineRe   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	titleUnderInlineRe  = regexp.MustCompile(`__([^_\n]+)__`)
	titleStrikeInlineRe = regexp.MustCompile(`~~([^~\n]+)~~`)
)

// titleInline is the TS `inline` — the three prose transforms.
func titleInline(s string) string {
	s = titleBoldInlineRe.ReplaceAllString(s, `<strong>$1</strong>`)
	s = titleUnderInlineRe.ReplaceAllString(s, `<u>$1</u>`)
	s = titleStrikeInlineRe.ReplaceAllString(s, `<s>$1</s>`)
	return s
}

// renderTitle is detail-helpers.ts:455.
func renderTitle(raw string) string {
	escd := esc(raw)
	hasFence := titleFenceTestRe.MatchString(escd)
	hasBold := titleBoldTestRe.MatchString(escd)
	hasUnderline := titleUnderlineTest.MatchString(escd)
	hasStrike := titleStrikeTest.MatchString(escd)
	hasBullet := titleBulletTestRe.MatchString(escd)
	hasOrdered := titleOrderedTestRe.MatchString(escd)
	hasAlign := titleAlignTestRe.MatchString(escd)
	if !hasFence && !hasBold && !hasUnderline && !hasStrike && !hasBullet && !hasOrdered && !hasAlign {
		return escd
	}
	var out strings.Builder
	inCode, inUl, inOl := false, false, false
	closeUl := func() {
		if inUl {
			out.WriteString(`</ul>`)
			inUl = false
		}
	}
	closeOl := func() {
		if inOl {
			out.WriteString(`</ol>`)
			inOl = false
		}
	}
	closeLists := func() { closeUl(); closeOl() }
	lines := strings.Split(escd, "\n")
	for i, line := range lines {
		nl := ""
		if i < len(lines)-1 {
			nl = "\n"
		}
		if !inCode && titleOpenFenceRe.MatchString(line) {
			closeLists()
			inCode = true
			codeLang := strings.TrimSpace(strings.TrimSpace(line)[3:])
			if codeLang != "" {
				out.WriteString(`<code class="t-code" data-lang="` + codeLang + `" dir="ltr"><span hidden class="t-fence">` + line + `</span>`)
			} else {
				out.WriteString(`<code class="t-code" dir="ltr"><span hidden class="t-fence">` + line + `</span>`)
			}
			continue
		}
		if inCode && strings.TrimSpace(line) == "```" {
			inCode = false
			out.WriteString(`<span hidden class="t-fence">` + line + `</span></code>`)
			continue
		}
		if inCode {
			out.WriteString(line)
			continue
		}
		if m := titleAlignLineRe.FindStringSubmatch(line); m != nil {
			closeLists()
			out.WriteString(`<div style="text-align:` + m[2] + `">` + titleInline(m[3]) + `</div>`)
			continue
		}
		if m := titleBulletLineRe.FindStringSubmatch(line); m != nil {
			closeOl()
			if !inUl {
				out.WriteString(`<ul>`)
				inUl = true
			}
			out.WriteString(`<li>` + titleInline(m[2]) + `</li>`)
			continue
		}
		if m := titleOrderedLineRe.FindStringSubmatch(line); m != nil {
			closeUl()
			if !inOl {
				out.WriteString(`<ol>`)
				inOl = true
			}
			out.WriteString(`<li>` + titleInline(m[3]) + `</li>`)
			continue
		}
		closeLists()
		out.WriteString(titleInline(line) + nl)
	}
	closeLists()
	if inCode {
		out.WriteString(`</code>`)
	}
	return out.String()
}

// The 150-char title clamp (Session 22) + the 110-char preview (S86).
const titleClamp = 150
const previewClamp = 110

// titleHTML is detail-helpers.ts:483 — the FIRST line only, clamped at 150
// with the hidden .pd-title-rest twin.
func titleHTML(title string) string {
	nl := strings.Index(title, "\n")
	titleOnly := title
	if nl >= 0 {
		titleOnly = title[:nl]
	}
	if len(titleOnly) <= titleClamp {
		return renderTitle(titleOnly)
	}
	return renderTitle(titleOnly[:titleClamp]) + `<span class="pd-title-rest" hidden>` + renderTitle(titleOnly[titleClamp:]) + `</span>`
}

// previewHTML is detail-helpers.ts:494 — the flattened ~110-char preview.
func previewHTML(title string) string {
	nl := strings.Index(title, "\n")
	if nl < 0 {
		return ""
	}
	rest := strings.TrimSpace(collapseWS(title[nl+1:]))
	if rest == "" {
		return ""
	}
	cut := len(rest) > previewClamp
	out := `<span class="pd-task-preview" dir="auto">` + esc(rest[:minInt(previewClamp, len(rest))])
	if cut {
		out += `…`
	}
	return out + `</span>`
}

// collapseWS is .replace(/\s+/g, ' ') — the JS \s class (space, tab, CR,
// LF, FF, VT, NBSP + the unicode spaces JS \s matches).
var collapseWSRe = regexp.MustCompile("[\t\n\v\f\r \\x{0085}\\x{00A0}\\x{1680}\\x{2000}-\\x{200A}\\x{2028}\\x{2029}\\x{202F}\\x{205F}\\x{3000}\\x{FEFF}]+")

func collapseWS(s string) string { return collapseWSRe.ReplaceAllString(s, " ") }

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// titleAttrs is detail-helpers.ts:503.
func titleAttrs(title string) string {
	attrs := ` data-raw-title="` + esc(title) + `"`
	if len(title) > titleClamp {
		return ` data-clamped=""` + attrs
	}
	return attrs
}

// readMoreBtn is detail-helpers.ts:504.
func (c *detailRenderCtx) readMoreBtn(title string) string {
	if len(title) > titleClamp {
		return `<button type="button" class="pd-read-more" data-task-read-more aria-expanded="false">` + t(c.lang, "read more", "بیشتر بخوان") + `</button>`
	}
	return ""
}

// syncBadgeServer is detail-helpers.ts:585 — the card's server-confirmed
// sync badge (chip-render.js's byte-compatible twin).
func (c *detailRenderCtx) syncBadgeServer(id string) string {
	label := t(c.lang, "Synced", "همگام‌شده")
	return `<span class="pd-sync s-synced" data-sync-badge="` + esc(id) + `" data-label="` + esc(label) + `" role="img" aria-label="` + esc(label) + `">` + icon("cloud-check") + `</span>`
}

// pinBadgeHTML is the meta row's + problems' pinned-pictures button (the
// two call sites share the shape; the title/aria pair differs per site).
func (c *detailRenderCtx) pinBadgeHTML(taskID, titleEn, titleFa string) string {
	n := c.pinsByTask[taskID]
	return `<button type="button" class="pd-task-shots" data-pd-shots="` + taskID + `" title="` + esc(t(c.lang, titleEn, titleFa)) + `" aria-label="` + esc(tN(c.lang, "Pinned pictures ({n})", "تصاویر سنجاق‌شده ({n})", c.dig(n))) + `">` + icon("pin") + ` ` + c.dig(n) + `</button>`
}

// blPlansSorted is the Plans tab's live list (planned tasks, created_at
// descending — the TS comparator's honest twin).
func blPlansSorted(tasks []detailTaskWire) []detailTaskWire {
	out := make([]detailTaskWire, 0, len(tasks))
	for _, t := range tasks {
		if t.Status == "planned" {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt >= out[j].CreatedAt })
	return out
}
