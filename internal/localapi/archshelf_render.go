package localapi

// archshelf_render.go — M6 (offline-1to1 Phase 3 Tier 1): the ARCHIVE SHELF
// FRAGMENT render, byte-exact against the server (the S19 rule 6 — the
// differential battery compares the fragments byte-for-byte against the real
// localnode, both arms: the shelf GET and the Restore re-render).
//
// Parity sources (the repo's own files @ the pin b6e32f80):
//
//   - archiveShelfHtml          src/routes/projects/helpers.ts:37-72
//   - STATUS_BADGE + statusLabel + STATUS_LABEL(_FA)
//                               src/lib/html.ts:12,26,34
//   - STATUS_ICON + icon()       src/lib/html.ts:42,55 (the shared iconBody
//     twin gains the six stage glyphs this round — see the cases below)
//   - timeAgo                   the sparkTimeAgoAt twin (sparks_render.go)
//   - esc / t / faDigits / formatInt   the S19/S24 shared twins

import (
	"strings"
	"time"
)

// statusLabelEN/FA — html.ts:12-24: the stage words (S137's «Up Next»/«On
// Hold» renames — history rows keep the stored old words; fragments always
// translate through this table).
func statusLabel(s, lang string) string {
	if lang == "fa" {
		switch s {
		case "spark":
			return "ایده"
		case "planning":
			return "برنامه‌ریزی"
		case "queued":
			return "بعدی"
		case "developing":
			return "در حال توسعه"
		case "awaiting_dev":
			return "متوقف"
		case "archived":
			// S08/F4: the 6th stage's words (lib/html.ts STATUS_LABEL_FA).
			return "بایگانی"
		default: // "operational"
			return "عملیاتی"
		}
	}
	switch s {
	case "spark":
		return "Idea"
	case "planning":
		return "Planning"
	case "queued":
		return "Up Next"
	case "developing":
		return "Developing"
	case "awaiting_dev":
		return "On Hold"
	case "archived":
		return "Archived"
	default: // "operational"
		return "Operational"
	}
}

// statusIcon — html.ts:42-50 STATUS_ICON: one recognizable glyph per stage
// (the 2026-09-09 'doing'→'play' fix carried in the map's own history).
func statusIcon(s string) string {
	switch s {
	case "spark":
		return "idea"
	case "planning":
		return "compass"
	case "queued":
		return "hourglass"
	case "developing":
		return "play"
	case "awaiting_dev":
		return "pause"
	case "archived":
		// S08/F4: the 6th stage rides the ONE icon vocabulary's existing
		// 'archive' box — never a hand-drawn SVG (the S07 law; the m11
		// byte-compare is this twin's teeth).
		return "archive"
	default: // "operational"
		return "rocket"
	}
}

// statusBadge — html.ts:36 STATUS_BADGE.
func statusBadge(s, lang string) string {
	return `<span class="badge badge-` + s + `">` + iconCls(statusIcon(s), "icon") + statusLabel(s, lang) + `</span>`
}

// archiveShelfHTML — helpers.ts:37-72, byte-exact (the empty state's + the
// row template's newlines and indents are the template's own bytes; the
// desc/tagChips lines interpolate to their bare 8-space indent when empty).
func archiveShelfHTML(projects []archivedShelfProject, tags map[string][]string, lang string, now time.Time) string {
	if len(projects) == 0 {
		return `<div class="empty-state empty">
      <span class="empty-state-icon" aria-hidden="true">` + icon("archive") + `</span>
      <p class="empty-state-title">` + t(lang, "Nothing archived yet", "هنوز چیزی بایگانی نشده") + `</p>
      <p class="empty-state-text">` + t(lang, "Ideas and projects you archive rest here — kept safe, never deleted, ready whenever you want to look again.", "ایده‌ها و پروژه‌هایی که بایگانی می‌کنی اینجا می‌خوابند — سالم می‌مانند، حذف نمی‌شوند، و هر وقت بخواهی دوباره سراغشان می‌روی.") + `</p>
      <a class="empty-state-cta btn ghost" href="/projects.html">` + t(lang, "Go to projects", "رفتن به پروژه‌ها") + `</a>
    </div>`
	}
	dig := func(n int) string {
		if lang == "fa" {
			return faDigits(formatInt(int64(n)))
		}
		return formatInt(int64(n))
	}
	var rows strings.Builder
	for _, p := range projects {
		projTags := tags[p.ID]
		desc := ""
		if p.Description != "" {
			desc = `<p class="muted small clip-2 arc-desc">` + esc(p.Description) + `</p>`
		}
		tagChips := ""
		if len(projTags) > 0 {
			tagChips = `<div class="row arc-tags">`
			for _, name := range projTags {
				tagChips += `<span class="chip pd-tag-chip" dir="auto">` + esc(name) + `</span>`
			}
			tagChips += `</div>`
		}
		when := strings.ReplaceAll(t(lang, "archived {t}", "بایگانی {t}"), "{t}", sparkTimeAgoAt(p.UpdatedAt, now, lang))
		rows.WriteString(`<article class="card arc-row" id="archived-` + p.ID + `" data-project-id="` + p.ID + `">
        <div class="row spread arc-head">
          <span class="row arc-title-wrap">
            <a href="/project.html?id=` + p.ID + `" class="arc-title" dir="auto">` + esc(p.Title) + `</a>
            ` + statusBadge(p.Status, lang) + `
          </span>
          <span class="muted small">` + when + `</span>
        </div>
        ` + desc + `
        ` + tagChips + `
        <div class="row arc-actions">
          <button type="button" class="btn ghost small" hx-post="/api/projects/` + p.ID + `/unarchive?shelf=1" hx-target="#archive-list" hx-swap="innerHTML">` + icon("archive") + ` ` + t(lang, "Restore", "بازگردانی") + `</button>
          <a class="btn ghost small" href="/project.html?id=` + p.ID + `">` + t(lang, "Open", "باز کردن") + `</a>
        </div>
      </article>`)
	}
	total := strings.ReplaceAll(t(lang, "{n} archived", "{n} مورد بایگانی‌شده"), "{n}", dig(len(projects)))
	return `<div class="arc-list">` + rows.String() + `</div><p class="muted small arc-total">` + total + `</p>`
}
