package localapi

// ovtasks_render.go — M6 (offline-1to1 Phase 3 Tier 1): the ov-tasks
// FRAGMENT render, byte-exact against the server (the S19 rule 6 — the
// differential battery compares the fragment byte-for-byte against the real
// localnode). Parity sources (the repo's own files @ the pin b6e32f80):
//
//   - rowHtml + ovTasksHtml + the status allowlist   src/routes/tasks.ts:35-77
//   - OV_STATUSES + ovLabel                         src/routes/projects/helpers.ts:401-406
//   - projectHueVar                                 src/routes/projects/helpers.ts:512-515
//   - timeAgo                                       src/lib/html.ts:158 (the
//     sparkTimeAgoAt twin — ONE shared port, sparks_render.go:95)
//   - esc / t / faDigits / formatInt                 sadhana_render.go +
//     sparks_render.go (the S19/S24 shared twins)

import (
	"strings"
	"time"
)

// projectHueTokens — helpers.ts:508-511 PROJECT_HUE_TOKENS: the twelve hue
// identity classes, the owner's own order.
var projectHueTokens = [12]string{
	"ident-leaf", "ident-fern", "ident-moss", "ident-jade", "ident-ocean", "ident-azure",
	"ident-cornflower", "ident-iris", "ident-orchid", "ident-mulberry", "ident-rose", "ident-blush",
}

// projectHueVar — helpers.ts:512-515: h = (h*31 + charCodeAt(i)) >>> 0 over
// the id, then the token at h % 12. The ids are ASCII UUIDs, so byte
// indexing is char indexing here (the S24 folderPair precedent); uint32
// arithmetic is the same mod-2^32 wrap as JS's >>> 0.
func projectHueVar(id string) string {
	h := uint32(0)
	for i := 0; i < len(id); i++ {
		h = h*31 + uint32(id[i])
	}
	return `var(--` + projectHueTokens[h%uint32(len(projectHueTokens))] + `)`
}

// ovLabelEN/FA — helpers.ts:406-409, the rail's own group words.
func ovLabel(st, lang string) string {
	switch st {
	case "idea":
		return t(lang, "Ideas", "ایده‌ها")
	case "planned":
		return t(lang, "Plans", "برنامه‌ها")
	case "in_progress":
		return t(lang, "In Progress", "در حال انجام")
	default: // "bug"
		return t(lang, "Problems", "مشکلات")
	}
}

// ovRowHTML — tasks.ts:37-45 rowHtml, byte-exact (the newlines + the 10/8
// space indents are the template's own bytes).
func ovRowHTML(r ovTaskRow, lang string, now time.Time) string {
	// The 0061 belt: a NULL updated_at degrades to the birth time.
	when := r.CreatedAt
	if r.UpdatedAt.Valid && r.UpdatedAt.String != "" {
		when = r.UpdatedAt.String
	}
	// S152: the category chip rides the row — present only when all three
	// columns are truthy (JS null/"" both falsy), inline-start of the title,
	// with its trailing space (the template's own byte).
	chip := ""
	if r.CatName.Valid && r.CatName.String != "" && r.CatFill.Valid && r.CatFill.String != "" && r.CatInk.Valid && r.CatInk.String != "" {
		chip = `<span class="cat-chip cat-chip-sm" style="background:` + esc(r.CatFill.String) + `;color:` + esc(r.CatInk.String) + `" dir="auto">` + esc(r.CatName.String) + `</span> `
	}
	// M43/H05 (D-216, the row-direction law): dir="auto" moves to the ROW — the
	// title + the project line follow ONE direction, the heading’s own language (the
	// category chip keeps its own dir="auto" — a self-isolating inline run).
	return `<li><a class="ov-item ovt-row" dir="auto" href="/project.html?id=` + r.ProjectID + `&task=` + r.ID + `">
          ` + chip + `<span class="ov-item-title ovt-row-title">` + esc(r.Title) + `</span>
          <span class="ov-item-proj"><span class="ov-proj-dot" style="--proj-hue: ` + projectHueVar(r.ProjectID) + `" aria-hidden="true"></span>` + esc(r.ProjectTitle) + `<span class="ovt-when" title="` + t(lang, "Last updated", "آخرین به‌روزرسانی") + `"> · ` + sparkTimeAgoAt(when, now, lang) + `</span></span>
        </a></li>`
}

// ovTasksHTML — tasks.ts:51-77, byte-exact (the section template's newlines +
// 4-space indents are the template's own bytes).
func ovTasksHTML(rows []ovTaskRow, status, lang string, now time.Time) string {
	dig := func(n int) string {
		if lang == "fa" {
			return faDigits(formatInt(int64(n)))
		}
		return formatInt(int64(n))
	}
	switcher := ""
	for _, s := range ovStatuses {
		active := ""
		current := ""
		if s == status {
			active = ` is-active`
			current = ` aria-current="page"`
		}
		switcher += `<a class="chip ovt-switch-chip` + active + `" href="/tasks.html?status=` + s + `"` + current + `>` + ovLabel(s, lang) + `</a>`
	}
	list := ""
	if len(rows) > 0 {
		list = `<ul class="ovt-list">`
		for _, r := range rows {
			list += ovRowHTML(r, lang, now)
		}
		list += `</ul>`
	} else {
		list = `<div class="empty-state empty"><p class="empty-state-title">` + t(lang, "Nothing here", "چیزی نیست") + `</p><p class="empty-state-text">` + t(lang, "No open items with this status right now.", "در حال حاضر موردی با این وضعیت باز نیست.") + `</p></div>`
	}
	nItems := strings.ReplaceAll(t(lang, "{n} items", "{n} مورد"), "{n}", dig(len(rows)))
	sub := t(lang, "Every open item across your projects — most recently updated first.", "همهٔ موارد باز در پروژه‌هایت — بر اساس آخرین به‌روزرسانی.")
	return `<section class="ovt" data-ovt-status="` + status + `">
    <header class="row spread ovt-head">
      <h1 class="ovt-h"><span class="ov-dot" data-st="` + status + `" aria-hidden="true"></span>` + ovLabel(status, lang) + `</h1>
      <b class="board-count ov-box-n" title="` + nItems + `">` + dig(len(rows)) + `</b>
    </header>
    <p class="muted small ovt-sub">` + sub + `</p>
    <nav class="row wrap ovt-switch" aria-label="` + t(lang, "Status", "وضعیت") + `">` + switcher + `</nav>
    ` + list + `
  </section>`
}
