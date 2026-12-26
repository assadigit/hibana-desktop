package localapi

// detail_render.go — M22b (the mirror-v12 round's desktop half, part 2: the
// page embed): the detail fragment's RENDER PRIMITIVES — the shared helpers
// detail-helpers.ts + shots-html.ts + html.ts + helpers.ts @ the island pin
// 9b12b7e0 own, ported byte-exact for the fragment battery's live-vs-local
// comparison (the M11 fragment law: the bytes are the contract).
//
// The parity sources (file:line at the pin):
//
//   - progressBar                    src/lib/html.ts:172
//   - toastHtml                      src/lib/html.ts:175
//   - projectProgress                src/routes/projects/helpers.ts:180
//     (+ services/progress.ts's personalProgress/clientProgress)
//   - shotsGridHtml + shotDisplayName
//     + shotFileTileHtml + SHOT_BOX  src/routes/core/shots-html.ts:23-130
//   - STATUS_ORDER                   src/types.ts:167
//   - the icon bodies the detail family
//     draws (tag/download/image/kanban/expand/diamond/cloud-check/attach/
//     message/eye)                  src/lib/html.ts:55-143 (the shared
//     iconBody twin below gains the ten glyphs this round)
//
// The timeAgo twin is sparkTimeAgoAt (sparks_render.go — the same
// lib/html.ts:158 function); esc/t/faDigits/toJalali + the month tables are
// sadhana_render.go's own.

import (
	"strconv"
	"strings"
)

// ------------------------------------------------------------------ the icons

// iconDetailNames pins the ten NEW glyph bodies the detail family draws
// (lib/html.ts's switch @ the pin, verbatim — the shared iconBody's own
// cases, added by this round exactly like the M16 folder-plus precedent).

// iconCloudCheck etc. are inlined as iconBody cases; see sadhana_render.go's
// switch for the recorded home. The detail fragment's own bodies live here
// so the drift gate can pin them:

const iconBodyTag = `<path d="M3 11V4a1 1 0 0 1 1-1h7l10 10-8 8L3 11Z"/><circle cx="7.5" cy="7.5" r="1.5"/>`
const iconBodyDownload = `<path d="M12 3v12m0 0l-4-4m4 4l4-4M5 21h14"/>`
const iconBodyImage = `<rect x="3.5" y="5" width="17" height="14" rx="2"/><circle cx="8" cy="10" r="1.5"/><path d="M21 16l-5-5L5 19"/>`
const iconBodyKanban = `<rect x="3.5" y="4.5" width="17" height="15" rx="2"/><path d="M9.2 8v8M14.8 8v5"/>`
const iconBodyExpand = `<path d="M14 4.5h5.5V10M10 19.5H4.5V14M19.5 4.5 13 11M4.5 19.5 11 13"/>`
const iconBodyDiamond = `<path d="M12 3.5 20.5 12 12 20.5 3.5 12 12 3.5Z"/>`
const iconBodyCloudCheck = `<path d="M17.5 18.5a4 4 0 0 0-.3-7.99A5.5 5.5 0 0 0 6.9 9.6 3.5 3.5 0 0 0 7 18.5Z"/><path d="m9.5 12.5 2 2 3.5-3.5"/>`
const iconBodyAttach = `<path d="M21.2 11.2 12.6 19.8a5.4 5.4 0 0 1-7.6-7.6l8.5-8.5a3.6 3.6 0 0 1 5.1 5.1l-8.5 8.5a1.8 1.8 0 0 1-2.5-2.5l7.8-7.8"/>`
const iconBodyMessage = `<path d="M4 6a2.5 2.5 0 0 1 2.5-2.5h11A2.5 2.5 0 0 1 20 6v7a2.5 2.5 0 0 1-2.5 2.5H9.2L5 19v-3.5h1.5A2.5 2.5 0 0 1 4 13V6Z"/>`
const iconBodyEye = `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z"/><circle cx="12" cy="12" r="3"/>`

// ------------------------------------------------------------------ the small html.ts helpers

// progressBarHTML is lib/html.ts:172 progressBar — the detail header's thin
// bar, byte-exact (the clamp is the source's own Math.max(0, Math.min(100))).
func progressBarHTML(pct int) string {
	c := pct
	if c < 0 {
		c = 0
	}
	if c > 100 {
		c = 100
	}
	return `<div class="progress"><span style="inline-size:` + strconv.Itoa(c) + `%"></span></div>`
}

// toastHTML is lib/html.ts:175 toastHtml — the PATCH family's htmx answer
// (the 'ok' kind the links/note PATCH arms render), byte-exact.
func toastHTML(message, lang, undoPath, kind string) string {
	if kind == "ok" {
		b := `<div id="toast" class="toast ok" role="status"><span class="toast-msg-row"><span class="toast-check" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4.5 12.5l5 5L19.5 7"/></svg></span><span class="toast-msg">` + esc(message) + `</span></span>`
		if undoPath != "" {
			b += ` <button class="ghost" hx-post="` + undoPath + `" hx-swap="none">` + t(lang, "Undo", "واگرد") + `</button>`
		}
		b += `<button class="toast-x" onclick="this.parentElement.remove()" aria-label="` + t(lang, "Dismiss", "بستن") + `">` + icon("x") + `</button></div>`
		return b
	}
	b := `<div id="toast" class="toast" role="status">` + esc(message)
	if undoPath != "" {
		b += ` <button class="ghost" hx-post="` + undoPath + `" hx-swap="none">` + t(lang, "Undo", "واگرد") + `</button>`
	}
	b += `<button class="ghost danger" onclick="this.parentElement.remove()" aria-label="` + t(lang, "Dismiss", "بستن") + `">` + icon("x") + `</button></div>`
	return b
}

// projectProgressPct is helpers.ts:180 projectProgress over the fold's own
// rows (progress_percent wins; a client project with no tasks is 0 —
// clientProgress({total:0,done:0}); a personal project is the solved-hurdle
// share, 0 when there are none).
func projectProgressPct(p *detailProject) int {
	if p.ProgressPercent != nil {
		return int(*p.ProgressPercent)
	}
	if p.Type == "client" {
		return 0
	}
	if len(p.Hurdles) == 0 {
		return 0
	}
	done := 0
	for _, h := range p.Hurdles {
		if h.Status == "solved" {
			done++
		}
	}
	return int(mathRound(float64(done) / float64(len(p.Hurdles)) * 100))
}

// mathRound is JS Math.round (half away from zero — identical to Go's
// math.Round for the positive ratios the render computes).
func mathRound(f float64) float64 {
	if f < 0 {
		return -mathRound(-f)
	}
	return mathFloor(f + 0.5)
}

func mathFloor(f float64) float64 {
	if f >= 0 {
		return float64(int64(f))
	}
	return -float64(int64(-f + 0.9999999999999999))
}

// statusOrderValues is types.ts:167 STATUS_ORDER (the stage select's own
// order, spark first) — S08/F4: the Archived stage joins LAST (the web's
// STATUS_ORDER = ['spark', ...PROJECT_STAGES, 'archived']; the detail page's
// stage dropdown gains the 6th option the m22b difftest byte-compares).
var statusOrderValues = []string{"spark", "planning", "queued", "developing", "awaiting_dev", "operational", "archived"}

// ------------------------------------------------------------------ the shots grid

// shotBoxNames is SHOT_BOX (shots-html.ts:23): the five progress boxes a
// shot can be STUCK to — kept in lockstep with the board's COLS map.
var shotBoxNames = map[string][2]string{
	"idea":        {"New Ideas", "ایده‌های جدید"},
	"bug":         {"Problems", "مشکلات"},
	"planned":     {"Plans", "برنامه‌ها"},
	"in_progress": {"In Progress", "در حال انجام"},
	"done":        {"Done", "انجام‌شده"},
}

// shotTaskRef is the pin-line task pair {title, status}.
type shotTaskRef struct {
	Title  string
	Status string
}

// shotDisplayName is shots-html.ts:60: the stored filename column, falling
// back to the stored-path basename (the 36-hex-dash prefix stripped).
func shotDisplayName(s *screenshotWire) string {
	if s.Filename != nil && strings.TrimSpace(*s.Filename) != "" {
		return strings.TrimSpace(*s.Filename)
	}
	base := ""
	if parts := strings.Split(s.GithubPath, "/"); len(parts) > 0 {
		base = parts[len(parts)-1]
	}
	base = stripUUIDPrefix(base)
	if base == "" {
		return "file"
	}
	return base
}

// stripUUIDPrefix is the TS regex /^[0-9a-f-]{36}-/i replacement: a leading
// 36-char uuid-dash prefix (case-insensitive) removed once.
func stripUUIDPrefix(s string) string {
	if len(s) <= 36 {
		return s
	}
	prefix := s[:36]
	for _, ch := range prefix {
		isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') || ch == '-'
		if !isHex {
			return s
		}
	}
	if s[36] == '-' {
		return s[37:]
	}
	return s
}

// shotFileTileHTML is shots-html.ts:70: the doc upload's FILE tile.
func shotFileTileHTML(s *screenshotWire, lang string) string {
	name := shotDisplayName(s)
	ext := strings.ToUpper(lastDotPart(name))
	if len(ext) > 5 {
		ext = ext[:5]
	}
	if ext == "" {
		ext = "FILE"
	}
	dl := tN(lang, "Download {f}", "دانلود {f}", name)
	return `<a class="shot-file" href="/api/media/screenshots/` + s.ID + `/file" download aria-label="` + dl + `" title="` + dl + `">
        <span class="shot-file-ext" aria-hidden="true">` + esc(ext) + `</span>
        <span class="shot-file-name" dir="auto">` + esc(name) + `</span>
        <span class="shot-file-dl" aria-hidden="true">` + icon("download") + `</span>
      </a>`
}

func lastDotPart(s string) string {
	if i := strings.LastIndex(s, "."); i >= 0 {
		return s[i+1:]
	}
	return ""
}

// shotsGridHTML is shots-html.ts:78 shotsGridHtml — the whole Uploaded Files
// tab grid (image tiles / video tiles / doc tiles + the S35 problem-report
// card with the kebab menu + the pin lines), byte-exact.
func shotsGridHTML(shots []screenshotWire, lang string, tasks map[string]shotTaskRef) string {
	if len(shots) == 0 {
		return `<div class="empty-state empty"><span class="empty-state-icon" aria-hidden="true">` + icon("image") + `</span><p class="empty-state-title">` + t(lang, "No files yet", "هنوز فایلی نیست") + `</p><p class="empty-state-text">` + t(lang, "Snap the broken UI/UX, drop it here, write what & where — so you know exactly what to work on.", "از UI/UX خراب عکس بگیر، همین‌جا رها کن و بنویس چه چیزی و کجاست — تا دقیقاً بدانی روی چه کار کنی.") + `</p></div>`
	}
	var b strings.Builder
	for i := range shots {
		s := &shots[i]
		isImage := strings.HasPrefix(s.MimeType, "image/")
		isVideo := strings.HasPrefix(s.MimeType, "video/")
		cls := "shot shot-card"
		if s.Resolved != 0 {
			cls += " is-fixed"
		}
		if isVideo {
			cls += " is-video"
		} else if !isImage {
			cls += " is-file"
		}
		taskAttr := ""
		if s.TaskID != nil {
			taskAttr = ` data-task="` + *s.TaskID + `"`
		}
		b.WriteString(`<figure class="` + cls + `" data-shot="` + s.ID + `" data-resolved="`)
		if s.Resolved != 0 {
			b.WriteString("1")
		} else {
			b.WriteString("0")
		}
		b.WriteString(`"` + taskAttr + `>
        `)
		if isImage {
			b.WriteString(`<button type="button" class="shot-img-btn" data-shot-zoom="` + s.ID + `" aria-label="` + t(lang, "View screenshot", "دیدن اسکرین‌شات") + `">
          <img src="/api/media/screenshots/` + s.ID + `/file" alt="` + esc(s.Caption) + `" loading="lazy">
        </button>`)
		} else if isVideo {
			b.WriteString(`<video class="shot-video" src="/api/media/screenshots/` + s.ID + `/file" controls preload="metadata" playsinline tabindex="0" aria-label="` + t(lang, "Recording — press Enter to view full screen", "ضبط‌شده — برای دیدن تمام‌صفحه اینتر را بزنید") + `"></video>`)
		} else {
			b.WriteString(shotFileTileHTML(s, lang))
		}
		b.WriteString(`
        <figcaption class="shot-body">
          `)
		if s.TaskID != nil {
			if tr, ok := tasks[*s.TaskID]; ok {
				box := shotBoxNames["idea"]
				if bx, okb := shotBoxNames[tr.Status]; okb {
					box = bx
				}
				fullTitle := tr.Title
				if nl := strings.Index(fullTitle, "\n"); nl >= 0 {
					fullTitle = fullTitle[:nl]
				}
				b.WriteString(`<div class="row spread shot-pin" dir="auto">
              <span class="row shot-pin-text" style="gap:0.25rem" title="` + esc(fullTitle) + `">` + icon("pin") + ` <b>` + t(lang, box[0], box[1]) + `</b> · <span class="shot-pin-task">` + esc(tr.Title) + `</span></span>
              <button type="button" class="ghost small danger shot-unpin" data-shot-unpin="` + s.ID + `" title="` + t(lang, "Unpin — keep the picture, just detach it", "برداشتن سنجاق — تصویر می‌ماند، فقط جدا می‌شود") + `" aria-label="` + t(lang, "Unpin", "برداشتن سنجاق") + `">` + icon("x") + `</button>
            </div>`)
			}
		}
		b.WriteString(`
          <p class="shot-note muted small" dir="auto" data-shot-note-edit title="`)
		b.WriteString(t(lang, "Click to write the note — what & where to work", "برای نوشتن یادداشت کلیک کن — چه چیزی و کجا"))
		b.WriteString(`" role="button" tabindex="0">`)
		if s.Caption != "" {
			b.WriteString(esc(s.Caption))
		} else {
			b.WriteString(`<span class="shot-note-empty">` + t(lang, "Add a note — what & where to work…", "یادداشت اضافه کن — چه چیزی و کجا…") + `</span>`)
		}
		b.WriteString(`</p>
          <div class="row spread shot-actions">
            <span class="shot-state`)
		if s.Resolved != 0 {
			b.WriteString(" is-fixed")
		}
		b.WriteString(`" data-shot-state>`)
		if s.Resolved != 0 {
			b.WriteString(`✓ ` + t(lang, "fixed", "درست شد"))
		} else {
			b.WriteString(t(lang, "open problem", "باز"))
		}
		b.WriteString(`</span>
            `)
		b.WriteString(`<!-- S107 (owner: "the settings like delete edit etc can be hidden under a
                 setting '...' menu for each uploaded picture"): the four inline icon
                 buttons (pin / note / toggle / delete) cluttered every tile — they now
                 live in the app's standard .spark-menu kebab popover (same pattern as
                 pd-task / kanban / note cards). The menu items keep the EXACT data-*
                 attributes the delegated project-page.js handler already speaks, so
                 the wiring is unchanged — only the affordance moved. -->
            <div class="spark-menu shot-menu">
              <button type="button" data-shot-menu data-menu-open aria-haspopup="true" aria-label="`)
		b.WriteString(t(lang, "More actions", "کارهای بیشتر"))
		b.WriteString(`" title="`)
		b.WriteString(t(lang, "More actions", "کارهای بیشتر"))
		b.WriteString(`"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="5" cy="12" r="1.7" fill="currentColor"/><circle cx="12" cy="12" r="1.7" fill="currentColor"/><circle cx="19" cy="12" r="1.7" fill="currentColor"/></svg></button>
              <div class="spark-menu-pop" role="menu" hidden>
                <button type="button" role="menuitem" data-shot-pin="`)
		b.WriteString(s.ID)
		b.WriteString(`" title="`)
		b.WriteString(t(lang, "Stick this picture to a progress-box item (e.g. the Problems box)", "این تصویر را به یک قلم جعبهٔ پیشرفت سنجاق کن (مثلاً جعبهٔ مشکلات)"))
		b.WriteString(`">`)
		b.WriteString(icon("pin"))
		b.WriteString(` <span>`)
		b.WriteString(t(lang, "Pin to a task", "سنجاق به یک کار"))
		b.WriteString(`</span></button>
                <button type="button" role="menuitem" data-shot-note="`)
		b.WriteString(s.ID)
		b.WriteString(`" title="`)
		b.WriteString(t(lang, "Edit note", "ویرایش یادداشت"))
		b.WriteString(`">`)
		b.WriteString(icon("pencil"))
		b.WriteString(` <span>`)
		b.WriteString(t(lang, "Edit note", "ویرایش یادداشت"))
		b.WriteString(`</span></button>
                <button type="button" role="menuitem" data-shot-toggle="`)
		b.WriteString(s.ID)
		b.WriteString(`" title="`)
		if s.Resolved != 0 {
			b.WriteString(t(lang, "Mark as open again", "بازگشتی به باز"))
		} else {
			b.WriteString(t(lang, "Mark as fixed", "علامت درست‌شد"))
		}
		b.WriteString(`">`)
		if s.Resolved != 0 {
			b.WriteString(`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 3v6h6"/></svg>`)
		} else {
			b.WriteString(icon("check"))
		}
		b.WriteString(` <span>`)
		if s.Resolved != 0 {
			b.WriteString(t(lang, "Mark as open again", "بازگشتی به باز"))
		} else {
			b.WriteString(t(lang, "Mark as fixed", "علامت درست‌شد"))
		}
		b.WriteString(`</span></button>
                <button type="button" role="menuitem" class="danger" data-shot-del="`)
		b.WriteString(s.ID)
		b.WriteString(`" title="`)
		b.WriteString(t(lang, "Delete", "حذف"))
		b.WriteString(`">`)
		b.WriteString(icon("trash"))
		b.WriteString(` <span>`)
		b.WriteString(t(lang, "Delete", "حذف"))
		b.WriteString(`</span></button>
              </div>
            </div>
          </div>
        </figcaption>
      </figure>`)
	}
	return b.String()
}

// ------------------------------------------------------------------ trL with values

// tN is trL(lang, en, fa, {n: value}) — the {n} placeholder form.
func tN(lang, en, fa, n string) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{n}", n)
}

// tT is trL's {t} placeholder form (the backlog event labels).
func tT(lang, en, fa, v string) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{t}", v)
}

// tX is trL's {x} placeholder form (created {x}).
func tX(lang, en, fa, v string) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{x}", v)
}

// tP is trL's {p} placeholder form (Priority: {p}).
func tP(lang, en, fa, v string) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{p}", v)
}

// tD is trL's {d} placeholder form (Due {d}).
func tD(lang, en, fa, v string) string {
	s := t(lang, en, fa)
	return strings.ReplaceAll(s, "{d}", v)
}

// dig is detail-helpers' own dig: the count in the lang's digits.
func dig(lang string, n int) string {
	if lang == "fa" {
		return faDigits(strconv.Itoa(n))
	}
	return strconv.Itoa(n)
}
