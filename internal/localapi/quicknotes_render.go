package localapi

// quicknotes_render.go — the S22 quick-notes FRAGMENT render stack: the
// ports the /api/notes HTML arms need, byte-exact against the server (the
// S19 rule 6 — the fragments are compared byte-for-byte by the differential
// battery):
//
//   - renderMarkdown       src/lib/markdown.ts (the full 184-line port: the
//                          S88 fenced-code panels + the syntax tokenizer,
//                          the S83/S84 task lines, the S53 list-wrap fix)
//   - latinRuns            quicknotes-helpers.ts:222 (the .lat-run wrapper)
//   - qnCalendarFor        lib/jalali.ts calendarFor
//   - qnFormatNoteDay      lib/jalali.ts formatNoteDay (the weekday+day stamp)
//   - qnTimeHM             the meta clock: toLocaleTimeString('fa-IR'|'en-GB',
//                          {hour:'2-digit', minute:'2-digit', hour12:false}) —
//                          the RUNTIME's local zone (no timeZone option rides
//                          the JS call), 2-digit FORCES the zero pad on both
//                          locales (noteDate's H:mm lesson does not apply)
//   - qnArchiveHTML        quicknotes-helpers.ts archiveHtml:154
//   - qnAttachWidgetHTML   quicknotes-helpers.ts attachWidget:348
//   - qnAttachPickerHTML   quicknotes.ts:230 (the route's inline template)
//
// The Jalali chain (jalCal/g2d/d2g/d2j/toJalali) + formatDate + esc + icon
// live in sadhana_render.go (the S19 port — ONE shared twin, the §22.3
// lesson: the parity source is always the repo's own file).

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// renderMarkdown — src/lib/markdown.ts, verbatim passes
// ---------------------------------------------------------------------------

// The S88 keyword set (markdown.ts's MD_KEYWORDS — the union of the C-like /
// python / shell / go/rust / sql families; compare LOWERCASED).
var mdKeywords = map[string]bool{}
var mdHashCommentLangs = map[string]bool{
	"py": true, "python": true, "sh": true, "bash": true, "zsh": true, "shell": true,
	"console": true, "yaml": true, "yml": true, "toml": true, "ini": true, "conf": true,
	"cfg": true, "ruby": true, "rb": true, "r": true, "perl": true, "dockerfile": true,
	"makefile": true, "make": true, "ps1": true,
}
var mdDashCommentLangs = map[string]bool{"sql": true, "lua": true, "haskell": true, "hs": true}

func init() {
	for _, k := range []string{
		// C-like
		"const", "let", "var", "function", "return", "if", "else", "for", "while", "do", "switch",
		"case", "default", "break", "continue", "class", "extends", "implements", "new", "delete",
		"typeof", "instanceof", "void", "in", "of", "try", "catch", "finally", "throw", "yield",
		"await", "async", "import", "from", "export", "this", "super", "static", "get", "set",
		"null", "true", "false", "undefined",
		// python
		"def", "elif", "lambda", "pass", "with", "as", "not", "and", "or", "is", "none", "raise",
		"except", "assert", "global", "nonlocal", "print",
		// shell
		"echo", "exit", "then", "fi", "done", "esac", "local", "export", "source", "alias", "unset",
		// go/rust
		"package", "struct", "impl", "match", "go", "defer", "chan", "select", "mut", "crate", "pub",
		"nil", "string", "int", "bool", "float",
		// sql
		"select", "insert", "update", "delete", "where", "join", "left", "right", "inner", "outer",
		"create", "table", "index", "values", "group", "order", "by", "having", "limit",
	} {
		mdKeywords[k] = true
	}
}

// mdTokenRe is highlightCode's combined tokenizer (markdown.ts:60-67) — five
// alternation branches: comments | strings | numbers | identifiers |
// operators. Built per-language (the comment family changes).
func mdTokenRe(langKey string) *regexp.Regexp {
	alts := []string{
		`/\*[\s\S]*?\*/`,
		`//[^\n]*`,
		`<!--[\s\S]*?-->`,
	}
	if mdHashCommentLangs[langKey] {
		alts = append(alts, `#[^\n]*`)
	}
	if mdDashCommentLangs[langKey] {
		alts = append(alts, `--[^\n]*`)
	}
	return regexp.MustCompile(
		`(` + strings.Join(alts, "|") + `)` +
			`|("(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|` + "`" + `(?:\\.|[^` + "`" + `\\])*` + "`" + `)` +
			`|(\b\d[\d_]*(?:\.\d+)?(?:e[+-]?\d+)?\b)` +
			`|([A-Za-z_$][\w$]*)` +
			`|([{}()\[\];]|[+\-*/%=<>!&|^~?:@]+)`)
}

// mdHighlightCode is highlightCode (markdown.ts:53): the single-pass
// tokenizer with the five token classes. The ident branch's fn-call check
// reads the text AFTER the identifier (`/^\s*[(]/` over code.slice(last) —
// last already advanced past the current match).
func mdHighlightCode(code, lang string) string {
	langKey := strings.ToLower(lang)
	re := mdTokenRe(langKey)
	var out strings.Builder
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(code, -1) {
		full := code[loc[0]:loc[1]]
		if loc[0] > last {
			out.WriteString(esc(code[last:loc[0]]))
		}
		last = loc[1]
		switch {
		case loc[2] >= 0: // comment
			out.WriteString(`<span class="md-tok-com">` + esc(full) + `</span>`)
		case loc[4] >= 0: // string
			out.WriteString(`<span class="md-tok-str">` + esc(full) + `</span>`)
		case loc[6] >= 0: // number
			out.WriteString(`<span class="md-tok-num">` + esc(full) + `</span>`)
		case loc[8] >= 0: // identifier — keyword / fn-call / plain
			if mdKeywords[strings.ToLower(full)] {
				out.WriteString(`<span class="md-tok-kw">` + esc(full) + `</span>`)
			} else if strings.HasPrefix(strings.TrimLeft(code[last:], " \t\n\v\f\r"), "(") {
				out.WriteString(`<span class="md-tok-fn">` + esc(full) + `</span>`)
			} else {
				out.WriteString(esc(full))
			}
		case loc[10] >= 0: // operator
			out.WriteString(`<span class="md-tok-op">` + esc(full) + `</span>`)
		default:
			out.WriteString(esc(full))
		}
	}
	if last < len(code) {
		out.WriteString(esc(code[last:]))
	}
	return out.String()
}

// mdCopyIcon is MD_COPY_ICON (markdown.ts:87).
const mdCopyIcon = `<svg viewBox="0 0 24 24" width="13" height="13" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h8"/></svg>`

// mdRenderCodeBlock is renderCodeBlock (markdown.ts:90): a BARE fence stays
// un-tokenized (plain-text snippets never light up English words). The lang
// is info.split(/\s+/)[0] — a leading-whitespace info answers "" on the JS
// side (the split's first element is the empty string), mirrored here.
func mdRenderCodeBlock(info, code string) string {
	lang := ""
	if info != "" && !isASCIISpaceByte(info[0]) {
		rest := info
		if i := strings.IndexFunc(info, func(r rune) bool { return isASCIISpaceByte(byte(r)) || r > 127 }); i >= 0 {
			rest = info[:i]
		}
		lang = strings.ToLower(rest)
	}
	langLabel := "text"
	if lang != "" {
		langLabel = esc(lang)
	}
	body := esc(code)
	if lang != "" {
		body = mdHighlightCode(code, lang)
	}
	return `<div class="md-code" data-lang="` + langLabel + `" dir="ltr">` +
		`<div class="md-code-bar"><span class="md-code-lang">` + langLabel + `</span>` +
		`<button type="button" class="md-code-copy" data-md-copy aria-label="Copy code" data-i18n-aria-label="md.copy">` + mdCopyIcon + `</button></div>` +
		`<pre><code>` + body + `</code></pre>` +
		`</div>`
}

func isASCIISpaceByte(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}
	return false
}

// The renderMarkdown pass regexes (compiled once; the two JS lookaheads are
// manual passes below — RE2 has no lookahead).
var (
	mdFenceRe    = regexp.MustCompile("```([^\\n]*)\\n([\\s\\S]*?)```")
	mdH3Re       = regexp.MustCompile(`(?m)^### (.*)$`)
	mdH2Re       = regexp.MustCompile(`(?m)^## (.*)$`)
	mdH1Re       = regexp.MustCompile(`(?m)^# (.*)$`)
	mdQuoteRe    = regexp.MustCompile(`(?m)^&gt; (.*)$`)
	mdTaskRe     = regexp.MustCompile(`(?m)^[ \t]*(?:[-*+] )?\[([ xX])\](?:[ \t]+(.*))?$`)
	mdBulletRe   = regexp.MustCompile(`(?m)^[ \t]*[-*] (.*)$`)
	mdOrderedRe  = regexp.MustCompile(`(?m)^[ \t]*\d+\. (.*)$`)
	mdULWrapRe   = regexp.MustCompile("(?:\x01U\x02<li[^>]*>[\\s\\S]*?</li>\\n?)+")
	mdOLWrapRe   = regexp.MustCompile("(?:\x01O\x02<li[^>]*>[\\s\\S]*?</li>\\n?)+")
	mdHRRe       = regexp.MustCompile(`(?m)^---+$`)
	mdLinkRe     = regexp.MustCompile(`\[([^\]]+)\]\((https?:[^)\s]+)\)`)
	mdBoldRe     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdBold2Re    = regexp.MustCompile(`__([^_]+)__`)
	mdStrikeRe   = regexp.MustCompile(`~~([^~]+)~~`)
	mdCodeRe     = regexp.MustCompile("`([^`]+)`")
	mdFenceOutRe = regexp.MustCompile("\x03(\\d+)\x03")
)

// mdRenderMarkdown is renderMarkdown (markdown.ts:97) — the pass order is
// the contract (each pass's output feeds the next).
func mdRenderMarkdown(src string) string {
	s := src
	// Fenced code blocks: pulled OUT of the RAW text (pre-escape) so the
	// tokenizer sees real quotes; each fence becomes a .md-code panel under
	// a \x03N\x03 placeholder restored last.
	var fences []string
	s = mdFenceRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := mdFenceRe.FindStringSubmatch(m)
		fences = append(fences, mdRenderCodeBlock(strings.TrimSpace(sub[1]), sub[2]))
		return "\x03" + fmt.Sprintf("%d", len(fences)-1) + "\x03"
	})
	s = esc(s)
	// Headings.
	s = mdH3Re.ReplaceAllString(s, "<h3>$1</h3>")
	s = mdH2Re.ReplaceAllString(s, "<h2>$1</h2>")
	s = mdH1Re.ReplaceAllString(s, "<h1>$1</h1>")
	// Blockquotes.
	s = mdQuoteRe.ReplaceAllString(s, "<blockquote>$1</blockquote>")
	// Task-list items — parsed BEFORE the generic bullet (the S83/S84
	// grammar: the bullet is optional, + joins, the marker may end the
	// line, a space before text stays REQUIRED).
	s = mdTaskRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := mdTaskRe.FindStringSubmatch(m)
		mark := strings.ToLower(sub[1])
		rest := ""
		if len(sub) > 2 {
			rest = sub[2]
		}
		done := mark == "x"
		c := ""
		if done {
			c = " is-done"
		}
		cc := ""
		if done {
			cc = " is-on"
		}
		return "\x01U\x02<li class=\"md-task" + c + "\"><span class=\"md-check" + cc + "\" aria-hidden=\"true\"></span><span class=\"md-task-txt\">" + rest + "</span></li>"
	})
	// Lists — typed markers, then per-type runs, then the marker strip
	// (the S53 fix: the markers keep a UL run and an adjacent OL run from
	// merging).
	s = mdBulletRe.ReplaceAllString(s, "\x01U\x02<li>$1</li>")
	s = mdOrderedRe.ReplaceAllString(s, "\x01O\x02<li>$1</li>")
	s = mdULWrapRe.ReplaceAllStringFunc(s, func(m string) string { return "<ul>" + m + "</ul>" })
	s = mdOLWrapRe.ReplaceAllStringFunc(s, func(m string) string { return "<ol>" + m + "</ol>" })
	s = strings.ReplaceAll(s, "\x01U\x02", "")
	s = strings.ReplaceAll(s, "\x01O\x02", "")
	// Horizontal rule.
	s = mdHRRe.ReplaceAllString(s, "<hr>")
	// Links (http(s) only).
	s = mdLinkRe.ReplaceAllString(s, `<a href="$2" target="_blank" rel="noopener">$1</a>`)
	// Bold / italic / strike / inline code (bold first so its ** can't
	// split).
	s = mdBoldRe.ReplaceAllString(s, "<strong>$1</strong>")
	s = mdBold2Re.ReplaceAllString(s, "<strong>$1</strong>")
	s = mdStrikeRe.ReplaceAllString(s, "<del>$1</del>")
	s = mdItalicPass(s)
	s = mdCodeRe.ReplaceAllString(s, `<code class="md-ic">$1</code>`)
	// Paragraphs: blank-line-separated blocks; already-wrapped blocks and
	// fence placeholders skip the <p>.
	var blocks []string
	for _, b := range regexp.MustCompile(`\n{2,}`).Split(s, -1) {
		tb := strings.TrimSpace(b)
		if tb == "" {
			continue
		}
		if regexp.MustCompile(`^<(h[1-6]|ul|ol|pre|blockquote|hr|div|\x03)`).MatchString(tb) {
			blocks = append(blocks, tb)
		} else {
			blocks = append(blocks, "<p>"+tb+"</p>")
		}
	}
	s = strings.Join(blocks, "\n")
	// Soft line breaks inside a paragraph (never inside a fence line).
	s = mdSoftBreakPass(s)
	// Restore the code fences — after every other pass.
	s = mdFenceOutRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := mdFenceOutRe.FindStringSubmatch(m)
		idx := 0
		fmt.Sscanf(sub[1], "%d", &idx)
		if idx >= 0 && idx < len(fences) {
			return fences[idx]
		}
		return ""
	})
	return s
}

// mdItalicPass is the JS `/(^|[^*])\*([^*\n]+)\*(?!\*)/g` — RE2 has no
// lookahead, so the "closing * not followed by another *" rule is a manual
// check. The match consumes the leading char (or starts at the string head)
// plus *content*; the replacement re-emits the lead.
func mdItalicPass(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] != '*' {
			out.WriteByte(s[i])
			i++
			continue
		}
		// A candidate at i: the lead (^ or a non-* char before it).
		if i > 0 && s[i-1] == '*' {
			out.WriteByte(s[i])
			i++
			continue
		}
		// Find the closing * — content is 1+ chars of [^*\n].
		j := i + 1
		for j < len(s) && s[j] != '*' && s[j] != '\n' {
			j++
		}
		if j == len(s) || j == i+1 || s[j] != '*' {
			// no closer / empty content / newline first: this * is literal.
			out.WriteByte(s[i])
			i++
			continue
		}
		// (?!\*): the closing * must not be followed by another *.
		if j+1 < len(s) && s[j+1] == '*' {
			out.WriteByte(s[i])
			i++
			continue
		}
		lead := ""
		if i > 0 {
			lead = string(s[i-1])
			// The lead char was already emitted by the scan — cut it back.
			trim := out.String()
			if strings.HasSuffix(trim, lead) {
				trim = trim[:len(trim)-1]
				out.Reset()
				out.WriteString(trim)
			}
		}
		out.WriteString(lead + "<em>" + s[i+1:j] + "</em>")
		i = j + 1
	}
	return out.String()
}

// mdSoftBreakPass is the JS `/([^>\n])\n(?=[^<\n])/g` — the lookahead is a
// manual neighbor check: a newline whose previous char is neither > nor \n
// and whose next char is neither < nor \n becomes <br>\n.
func mdSoftBreakPass(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && i > 0 && s[i-1] != '>' && s[i-1] != '\n' &&
			i+1 < len(s) && s[i+1] != '<' && s[i+1] != '\n' {
			out.WriteString("<br>\n")
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// ---------------------------------------------------------------------------
// latinRuns — quicknotes-helpers.ts:222 (the .lat-run wrapper: Latin runs
// ≥2 chars render 2px smaller inside Persian text; HTML entities pass
// through untouched).
// ---------------------------------------------------------------------------

var latinRunEntityRe = regexp.MustCompile(`(&[#a-zA-Z0-9]+;)`)
var latinRunWordRe = regexp.MustCompile("([A-Za-z][A-Za-z0-9'’._\\-/]*[A-Za-z0-9]|[A-Za-z]{2,})")

func latinRuns(html string) string {
	return regexp.MustCompile(`>([^<]+)<`).ReplaceAllStringFunc(html, func(m string) string {
		sub := regexp.MustCompile(`>([^<]+)<`).FindStringSubmatch(m)
		return ">" + latinWrap(sub[1]) + "<"
	})
}

// latinWrap is the wrap() inner: split on entity boundaries, wrap Latin runs
// only in the non-entity chunks.
func latinWrap(text string) string {
	var out strings.Builder
	last := 0
	for _, loc := range latinRunEntityRe.FindAllStringIndex(text, -1) {
		out.WriteString(latinWrapChunk(text[last:loc[0]]))
		out.WriteString(text[loc[0]:loc[1]])
		last = loc[1]
	}
	out.WriteString(latinWrapChunk(text[last:]))
	return out.String()
}

func latinWrapChunk(chunk string) string {
	return latinRunWordRe.ReplaceAllStringFunc(chunk, func(m string) string {
		if len([]rune(m)) >= 2 {
			return `<span class="lat-run">` + m + `</span>`
		}
		return m
	})
}

// ---------------------------------------------------------------------------
// The Jalali bits the archive rows need (lib/jalali.ts)
// ---------------------------------------------------------------------------

// qnCalendarFor is calendarFor: fa → shamsi, else gregorian.
func qnCalendarFor(lang string) string {
	if lang == "fa" {
		return "shamsi"
	}
	return "gregorian"
}

var qnWeekdaysFA = []string{"یکشنبه", "دوشنبه", "سه‌شنبه", "چهارشنبه", "پنجشنبه", "جمعه", "شنبه"}
var qnWeekdaysEN = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// qnFormatNoteDay is formatNoteDay (jalali.ts): the weekday + day + month,
// no year — 'یکشنبه ۲۱ شهریور' or 'Sunday 21 Sep'.
func qnFormatNoteDay(iso, cal string) string {
	gy, gm, gd := qnISODateParts(iso)
	if gy == 0 {
		return ""
	}
	wd := time.Date(gy, time.Month(gm), gd, 0, 0, 0, 0, time.UTC).Weekday()
	if cal == "shamsi" {
		_, jm, jd := toJalali(gy, gm, gd)
		return qnWeekdaysFA[int(wd)] + " " + faDigits(fmt.Sprintf("%d", jd)) + " " + jMonthNames[jm-1]
	}
	return qnWeekdaysEN[int(wd)] + " " + fmt.Sprintf("%d", gd) + " " + gMonthAbbr[gm-1]
}

// qnISODateParts reads the ISO stamp's date triple (slice(0,4)/slice(5,7)/
// slice(8,10) + Number; a malformed stamp answers 0s).
func qnISODateParts(iso string) (y, m, d int) {
	if len(iso) < 10 {
		return 0, 0, 0
	}
	ny, err1 := fmt.Sscanf(iso[0:4], "%d", &y)
	nm, err2 := fmt.Sscanf(iso[5:7], "%d", &m)
	nd, err3 := fmt.Sscanf(iso[8:10], "%d", &d)
	if err1 != nil || err2 != nil || err3 != nil || ny != 1 || nm != 1 || nd != 1 {
		return 0, 0, 0
	}
	return y, m, d
}

// qnTimeHM is the meta clock: toLocaleTimeString(locale, {hour:'2-digit',
// minute:'2-digit', hour12:false}) — the runtime's LOCAL zone, the 2-digit
// pad forced on both locales, Persian digits for fa.
func qnTimeHM(iso, lang string) string {
	stamp, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return isoFallback(iso)
	}
	stamp = stamp.Local()
	if lang == "fa" {
		return faDigits(fmt.Sprintf("%02d:%02d", stamp.Hour(), stamp.Minute()))
	}
	return fmt.Sprintf("%02d:%02d", stamp.Hour(), stamp.Minute())
}

// ---------------------------------------------------------------------------
// The fragment templates
// ---------------------------------------------------------------------------

// qnNoteColorHex is NOTE_COLOR_HEX (quicknotes-helpers.ts:35) — the pastel
// palette, stored by name.
var qnNoteColorHex = map[string]string{
	"yellow": "#FFF59D",
	"green":  "#BBF7D0",
	"pink":   "#FBCFE8",
	"blue":   "#BFDBFE",
}

// qnDecodeEntities is decodeEntities (quicknotes-helpers.ts:206): the
// defensive un-escape of legacy escaped rows — the textarea, the markdown
// render and the reader all see the raw text. The ORDER matters (& last, so
// a double-escaped &amp;lt; cannot decay past &lt;).
func qnDecodeEntities(s string) string {
	r := strings.NewReplacer(
		"&quot;", `"`,
		"&#39;", "'",
		"&lt;", "<",
		"&gt;", ">",
		"&amp;", "&",
	)
	return r.Replace(s)
}

// qnRow is one quick_notes row as the fragments render it (the handler's
// scan fills it).
type qnRow struct {
	ID        string
	Kind      string
	Title     string
	Content   string
	ProjectID string // "" = NULL
	NoteDate  string // "" = NULL
	Color     string
	Done      int
	CreatedAt string // M9b: the dashboard card's stamp (formatNoteDay + HH:MM)
	UpdatedAt string
}

// qnDateChip is dateChipHtml (quicknotes-helpers.ts:138): a note pinned to a
// calendar day shows its date — the S70 deep link to that day.
func qnDateChip(n *qnRow, lang string) string {
	if n.NoteDate == "" {
		return ""
	}
	return `<a class="note-date-chip" href="/calendar.html?date=` + esc(n.NoteDate) +
		`" title="` + t(lang, "Pinned to a day — open it on the calendar", "سنجاق‌شده به یک روز — در تقویم باز کنید") +
		`">🗓 <span data-nb-ymd="` + esc(n.NoteDate) + `">` + esc(formatDate(n.NoteDate, qnCalendarFor(lang), lang)) + `</span></a>`
}

// qnParseItemsFrag is parseItems (quicknotes-helpers.ts:89) — the
// localapi-side twin the fragments render with (the store's core has its
// own copy; the packages stay independent).
type qnFragItem struct {
	ID string `json:"id"`
	T  string `json:"t"`
	D  int    `json:"d"`
}

func qnParseItemsFrag(content string) []qnFragItem {
	var parsed []any
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil
	}
	var out []qnFragItem
	for _, x := range parsed {
		m, ok := x.(map[string]any)
		if !ok || m == nil {
			continue
		}
		id, idOK := m["id"].(string)
		t, tOK := m["t"].(string)
		d, dOK := m["d"].(float64)
		if !idOK || !tOK || !dOK || (d != 0 && d != 1) {
			continue
		}
		out = append(out, qnFragItem{ID: id, T: t, D: int(d)})
	}
	return out
}

// qnRowRender is archiveHtml's rowRender (quicknotes-helpers.ts:158): a
// LIST's hidden render is a read-only item list (title + check rows), never
// renderMarkdown of the raw items JSON; a NOTE's is the Latin-run-wrapped
// markdown render of the decoded content.
func qnRowRender(n *qnRow, lang string) string {
	if n.Kind == "note" {
		return latinRuns(mdRenderMarkdown(qnDecodeEntities(n.Content)))
	}
	items := qnParseItemsFrag(n.Content)
	head := ""
	if n.Title != "" {
		head = `<h3 class="qa-list-title" dir="auto">` + esc(n.Title) + `</h3>`
	}
	rows := ""
	if len(items) == 0 {
		rows = `<li class="muted small">` + t(lang, "Empty list", "فهرست خالی") + `</li>`
	} else {
		for _, it := range items {
			c := ""
			if it.D == 1 {
				c = " done"
			}
			chk := "unchecked"
			if it.D == 1 {
				chk = "check"
			}
			rows += `<li class="hurdle` + c + `"><span class="qa-ro-check" aria-hidden="true">` + icon(chk) + `</span><span>` + esc(it.T) + `</span></li>`
		}
	}
	return head + `<ul class="hurdles qa-itemlist">` + rows + `</ul>`
}

// qnArchiveHTML is archiveHtml (quicknotes-helpers.ts:154) — byte-exact.
func qnArchiveHTML(notes []qnRow, lang string, titles map[string]string, total, offset, limit int, anchoredID, land string) string {
	rows := ""
	for i := range notes {
		n := &notes[i]
		done := n.Done == 1
		attached := ""
		if n.ProjectID != "" {
			if title, has := titles[n.ProjectID]; has {
				attached = title
			}
		}
		kindIcon := "book"
		kindLabel := t(lang, "Note", "یادداشت")
		if n.Kind == "list" {
			kindIcon = "list-check"
			kindLabel = t(lang, "List", "فهرست")
		}
		// First non-empty line is the excerpt (notes: the first markdown
		// line; lists: the title); S84: task markers stripped.
		plain := qnDecodeEntities(n.Content)
		if n.Kind == "list" {
			plain = qnDecodeEntities(n.Title)
		}
		firstLine := ""
		found := false
		for _, l := range strings.Split(plain, "\n") {
			st := qnStripTaskMarker(l)
			st = strings.TrimSpace(st)
			if st != "" && !strings.HasPrefix(st, "#") {
				firstLine = st
				found = true
				break
			}
		}
		if !found {
			firstLine = qnRunesCapLocal(plain, 80)
		}
		stamp := qnFormatNoteDay(n.UpdatedAt, qnCalendarFor(lang))
		timeHM := qnTimeHM(n.UpdatedAt, lang)
		rawMD := qnDecodeEntities(n.Content)
		if n.Kind == "list" {
			label := kindLabel
			title := qnDecodeEntities(n.Title)
			if title != "" {
				label = title
			}
			items := qnParseItemsFrag(n.Content)
			lines := ""
			for _, it := range items {
				x := " "
				if it.D == 1 {
					x = "x"
				}
				lines += "- [" + x + "] " + it.T + "\n"
			}
			lines = strings.TrimSuffix(lines, "\n")
			rawMD = "# " + label + "\n" + lines
		}
		doneCls := ""
		doneSpan := ""
		if done {
			doneCls = " is-done"
			doneSpan = `<span class="qa-done" aria-hidden="true">` + icon("check") + `</span>`
		}
		anchorCls := ""
		if n.ID == anchoredID {
			anchorCls = " qa-anchored"
		}
		attachedHTML := ""
		if attached != "" {
			attachedHTML = ` · <span class="qa-pin" title="` + t(lang, "Attached project", "پروژهٔ متصل") + `">` + icon("pin") + `</span>` + esc(attached)
		}
		dot := qnNoteColorHex[n.Color]
		if dot == "" {
			dot = qnNoteColorHex["yellow"]
		}
		rows += `<div class="qa-row` + doneCls + anchorCls + `" id="an-` + n.ID + `" role="button" tabindex="0" data-archive-note="` + n.ID + `" data-ts="` + esc(n.UpdatedAt) + `" data-raw="` + esc(rawMD) + `" aria-label="` + t(lang, "Open note", "باز کردن یادداشت") + `">
      <span class="qa-dot" style="background:` + dot + `" aria-hidden="true"></span>
      <span class="qa-kind" title="` + kindLabel + `" aria-label="` + kindLabel + `">` + icon(kindIcon) + `</span>
      <span class="qa-main">
        <span class="qa-text" dir="auto">` + esc(qnRunesCapLocal(firstLine, 140)) + `</span>
        <span class="qa-meta small muted">` + qnDateChip(n, lang) + `<span data-nb-stamp="` + esc(n.UpdatedAt) + `">` + esc(stamp) + ` ` + esc(timeHM) + `</span>` + attachedHTML + `</span>
      </span>
      ` + doneSpan + `
      <span class="qa-render note-render markdown-body" hidden dir="auto">` + qnRowRender(n, lang) + `</span>
    </div>`
	}
	nextOffset := offset + len(notes)
	hasMore := nextOffset < total
	nextOffsetAttr := ""
	if hasMore {
		nextOffsetAttr = fmt.Sprintf("%d", nextOffset)
	}
	prevOffsetAttr := ""
	if offset > 0 {
		prevOffsetAttr = fmt.Sprintf("%d", offset)
	}
	landAttr := ""
	if land != "" {
		landAttr = ` data-land="` + land + `"`
	}
	empty := ""
	if len(notes) == 0 {
		empty = `<div class="qa-empty">` + icon("archive") + `<p class="muted">` + t(lang, "No notes yet — the archive fills as you capture.", "هنوز یادداشتی نیست — با نوشتن پر می‌شود.") + `</p></div>`
	}
	return `<div class="qa-rows" data-total="` + fmt.Sprintf("%d", total) + `" data-next-offset="` + nextOffsetAttr + `" data-prev-offset="` + prevOffsetAttr + `" data-limit="` + fmt.Sprintf("%d", limit) + `"` + landAttr + `>
    ` + rows + `
    ` + empty + `
  </div>`
}

// qnStripTaskMarker is the S84 excerpt strip: the bullet + the [ ]/[x] box
// go, the text stays.
var qnTaskMarkerRe = regexp.MustCompile(`^[ \t]*(?:[-*+]|\d+\.)?[ \t]*\[[ xX]\](?:[ \t]+|$)`)

func qnStripTaskMarker(l string) string {
	return qnTaskMarkerRe.ReplaceAllString(l, "")
}

// qnRunesCapLocal is the JS slice(0, n) twin (rune-safe; see the store's
// qnRunesCap — this is the render side's own copy to keep the packages
// independent).
func qnRunesCapLocal(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// qnAttachWidgetHTML is attachWidget (quicknotes-helpers.ts:396): a
// paperclip button when free, a chip (linking to the project) + a detach
// button when attached. The hx-* attributes are the WEB widget's own
// transport (the online dashboard's htmx) — the bytes ride verbatim.
// M35 (the 0040 close, the M34 consumption): the compact face passes
// dashboard=true — the detach's hx-patch and the attach button's picker GET
// then carry the ?dashboard=1 echo so the htmx re-render stays on the
// compact face (the two-faces law; the register's row-13 declined arms,
// closed). The dormant full-card face keeps the unflagged default: its
// rendered bytes are unchanged.
func qnAttachWidgetHTML(n *qnRow, titles map[string]string, lang string, dashboard bool) string {
	if n.ProjectID != "" {
		if title, has := titles[n.ProjectID]; has {
			flag := ""
			if dashboard {
				flag = "?dashboard=1"
			}
			return `<div class="row attach-row">
      <a dir="auto" class="chip attach-chip" href="/project.html?id=` + n.ProjectID + `">` + icon("link") + esc(title) + `</a>
      <button class="ghost danger icon-btn" hx-patch="/api/notes/` + n.ID + flag + `" hx-vals='{"project_id":null}' hx-target="#notebook" hx-swap="morph" aria-label="` + t(lang, "Detach", "جدا کردن") + `" title="` + t(lang, "Detach", "جدا کردن") + `">` + icon("x") + `</button>
    </div>`
		}
	}
	pickerFlag := ""
	if dashboard {
		pickerFlag = "&dashboard=1"
	}
	return `<button class="ghost small attach-btn" hx-get="/api/notes/attach-picker?note_id=` + n.ID + pickerFlag + `" hx-target="#attach-` + n.ID + `" hx-swap="innerHTML" aria-label="` + t(lang, "Attach to a project", "اتصال به پروژه") + `" title="` + t(lang, "Attach to a project", "اتصال به پروژه") + `">` + icon("link") + ` <span class="small">` + t(lang, "Attach", "اتصال") + `</span></button>`
}

// qnAttachPickerHTML is the attach-picker fragment (quicknotes.ts:239-258):
// the user's live projects as one-tap attach buttons. M35 (the 0040 close,
// the M34 consumption): the picker is FACE-AWARE — a request that arrives
// flagged (?dashboard=1 [+ mode] — the compact card's own trigger carries
// it) renders its option buttons' hx-patch and the cancel's hx-get with the
// echo (echo = the '.'-joined form for the option buttons' base, echoAmp =
// the '&'-joined form for the cancel's note_id-carrying GET), so the attach
// PATCH + the cancel re-render the COMPACT widget (the two-faces law). An
// unflagged render keeps the historical unflagged URLs byte-for-byte.
func qnAttachPickerHTML(noteID string, projects []qnProjectRef, lang, echo, echoAmp string) string {
	if len(projects) == 0 {
		return `<p class="muted small">` + t(lang, "No projects to attach to yet — create one first.", "هنوز پروژه‌ای برای اتصال نیست — اول یکی بساز.") + `</p>`
	}
	opts := ""
	for _, p := range projects {
		opts += `<button type="button" class="attach-option" hx-patch="/api/notes/` + noteID + echo + `" hx-vals='{"project_id":"` + p.ID + `"}' hx-target="#notebook" hx-swap="morph">` + esc(p.Title) + `</button>`
	}
	return `<div class="attach-picker">
      <div class="row spread"><strong class="small">` + t(lang, "Attach to…", "اتصال به…") + `</strong>
        <button class="ghost" hx-get="/api/notes/attach?note_id=` + noteID + echoAmp + `" hx-target="#attach-` + noteID + `" hx-swap="innerHTML" aria-label="` + t(lang, "Cancel", "انصراف") + `">` + icon("x") + `</button></div>
      <div class="attach-options">
        ` + opts + `
      </div>
    </div>`
}

// qnProjectRef is the picker's project row {id, title}.
type qnProjectRef struct {
	ID    string
	Title string
}
