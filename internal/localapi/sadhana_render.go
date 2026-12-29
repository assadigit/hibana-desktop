package localapi

// sadhana_render.go — the S19 fragment render port: the server's own
// template functions (render.ts + fragments.ts + sadhana-task-controls.ts
// + sadhana-helpers.ts + lib/html.ts + lib/jalali.ts), ported
// STRING-FOR-STRING so the fragments are byte-identical to the server's
// (the differential battery's rule 6: HTML bodies compare byte-exact).
//
// The fragment set S19 owns:
//   - GET /api/sadhana/rename/:q  (quadrants.ts:95 — the rename form)
//   - GET /api/sadhana/focus/:q   (fragments.ts:124 — focusZone, the
//     full-screen quadrant view incl. the task cards)
//
// The htmx zone fragment (boardZoneHtml) is NOT ported: its consumers are
// web-page surfaces (the dashboard's sadhana zone) that ride Lane C — the
// S15 htmx-arm law (decision 80).

import (
        "database/sql"
        "encoding/json"
        "fmt"
        "net/http"
        "strconv"
        "strings"
        "time"

        "hibana/desktop/internal/store"
)

// ---------------------------------------------------------------- the constants

// quadrant is one QUADRANTS row (services/sadhana.ts).
type quadrant struct {
        ID         int
        Icon       string // the default emoji (JSON + the native <select> picker)
        Glyph      string // the outline icon id (the board header)
        SubtitleEn string
        SubtitleFa string
        NameEn     string
        NameFa     string
}

// quadrantsAll is QUADRANTS (the array order = the board grid order).
// WEB-12 (the owner's fifth polish round): the DEFAULT TITLES become Today |
// Urgent | No deadline | Personal with corresponding emojis (☀️ 🔥 ♾️ 👤) —
// the glyph field now carries the emoji itself (quadrantGlyph renders the
// emoji span for non-glyph-id values), byte-exact with the web's
// services/sadhana.ts QUADRANTS at the 00729f56 pin.
var quadrantsAll = []quadrant{
        {ID: 1, Icon: "☀️", Glyph: "☀️", SubtitleEn: "Must-do daily necessities", SubtitleFa: "کارهای روزانهٔ ضروری", NameEn: "Today", NameFa: "امروز"},
        {ID: 3, Icon: "🔥", Glyph: "🔥", SubtitleEn: "Strategic with tight deadlines", SubtitleFa: "استراتژیک با مهلت نزدیک", NameEn: "Urgent", NameFa: "فوری"},
        {ID: 2, Icon: "♾️", Glyph: "♾️", SubtitleEn: "High value, open horizon", SubtitleFa: "باارزش، افق باز", NameEn: "No deadline", NameFa: "بدون ضرب‌الاجل"},
        {ID: 4, Icon: "👤", Glyph: "👤", SubtitleEn: "Personal, heart matters", SubtitleFa: "شخصی، دغدغهٔ دل", NameEn: "Personal", NameFa: "شخصی"},
}

// defaultQuadrantOrder is DEFAULT_QUADRANT_ORDER (migration 0026's own).
var defaultQuadrantOrder = []int{1, 3, 2, 4}

// parseQuadrantOrder is parseQuadrantOrder (services/sadhana.ts): the
// comma-split ids filtered to 1-4 with duplicates dropped; a non-complete
// set falls back to the default.
func parseQuadrantOrder(raw string) []int {
        seen := map[int]bool{}
        var ids []int
        for _, part := range strings.Split(raw, ",") {
                n, err := strconv.Atoi(strings.TrimSpace(part))
                if err != nil || n < 1 || n > 4 || seen[n] {
                        continue
                }
                seen[n] = true
                ids = append(ids, n)
        }
        if len(ids) == 4 {
                return ids
        }
        return append([]int(nil), defaultQuadrantOrder...)
}

// orderedQuadrants is orderedQuadrants (services/sadhana.ts) over the
// QUADRANTS set + the parsed order.
func orderedQuadrants(order []int) []quadrant {
        var out []quadrant
        for _, id := range order {
                for _, q := range quadrantsAll {
                        if q.ID == id {
                                out = append(out, q)
                                break
                        }
                }
        }
        return out
}

// sdTag is one TAGS row (services/sadhana.ts).
type sdTag struct {
        ID, En, Fa, Icon string
}

// sadhanaTags is TAGS (the fixed five-chip vocabulary).
var sadhanaTags = []sdTag{
        {"w", "Work", "کار", "💼"},
        {"p", "Personal", "شخصی", "🏠"},
        {"sg", "Self-Growth", "رشد فردی", "📈"},
        {"so", "Social", "اجتماعی", "🤝"},
        {"h", "Health", "سلامت", "💪"},
}

// glyphIDs is QUADRANT_GLYPHS (lib/html.ts): the SVG glyph ids a quadrant
// icon_id can hold; anything else renders as the emoji text.
var glyphIDs = map[string]bool{
        "gear": true, "target": true, "star": true, "heart": true, "flag": true,
        "folder-plus": true, "calendar": true, "book": true, "idea": true,
        "bell": true, "mountain": true, "leaf": true,
}

// fuzzyLabel is FUZZY_LABEL (sadhana-helpers.ts) — the fuzzy deadline
// vocabulary (ordered for the picker's presets markup).
var fuzzyLabel = []struct{ ID, En, Fa string }{
        {"tom", "Until tomorrow", "تا فردا"},
        {"48h", "Within 48 hours", "تا ۴۸ ساعت دیگر"},
        {"week", "This week", "این هفته"},
        {"mon", "This month", "این ماه"},
        {"3mo", "Next 3 months", "سه ماه آینده"},
        {"6mo", "Next 6 months", "شش ماه آینده"},
        {"ny", "By the new year", "تا سال نو"},
}

// ---------------------------------------------------------------- the primitives

// esc is lib/http.ts's esc — the exact five-entity mapping (NOT Go's
// html.EscapeString: Go emits &#34; for the double quote, the server &quot;).
func esc(s string) string {
        r := strings.NewReplacer(
                "&", "&amp;",
                "<", "&lt;",
                ">", "&gt;",
                `"`, "&quot;",
                "'", "&#39;",
        )
        return r.Replace(s)
}

// t is trL (lib/i18n.ts): en or the fa body (never a third locale).
func t(lang, en, fa string) string {
        if lang == "fa" {
                return fa
        }
        return en
}

// faDigits converts Latin digits to Persian (lib/jalali.ts).
func faDigits(s string) string {
        r := strings.NewReplacer(
                "0", "۰", "1", "۱", "2", "۲", "3", "۳", "4", "۴",
                "5", "۵", "6", "۶", "7", "۷", "8", "۸", "9", "۹",
        )
        return r.Replace(s)
}

// num is the sadhanaTaskControls' num10: the count in the lang's digits.
func num10(lang string, n int) string {
        s := strconv.Itoa(n)
        if lang == "fa" {
                return faDigits(s)
        }
        return s
}

// icon is lib/html.ts's icon — the inline SVG set (24×24, stroke =
// currentColor). The bodies are the server's own, verbatim.
func icon(name string) string {
        body := iconBody(name)
        return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">` + body + `</svg>`
}

// iconCls is icon(name, cls) — the two-cls call sites (icon('x') carries
// the plain class; the 'icon' suffix call sites name it explicitly).
func iconCls(name, cls string) string {
        return `<svg class="` + cls + `" viewBox="0 0 24 24" aria-hidden="true">` + iconBody(name) + `</svg>`
}

func iconBody(name string) string {
        switch name {
        case "check":
                return `<rect x="4.5" y="4.5" width="15" height="15" rx="3"/><path d="M7.4 12.4l3 3 6.2-6.2"/>`
        case "unchecked":
                return `<rect x="4.5" y="4.5" width="15" height="15" rx="3"/>`
        case "x":
                return `<path d="M6 6l12 12M18 6L6 18"/>`
        case "plus":
                return `<path d="M12 5v14M5 12h14"/>`
        case "calendar":
                return `<rect x="3.5" y="5" width="17" height="16" rx="2"/><path d="M3.5 9.5h17M8 3v4M16 3v4"/>`
        case "chevron-left":
                return `<path d="M14.5 5.5 8 12l6.5 6.5"/>`
        case "chevron-right":
                return `<path d="M9.5 5.5 16 12l-6.5 6.5"/>`
        case "arrow-up-right":
                return `<path d="M7 7h10v10M7 17 17 7"/>`
        case "clock":
                return `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>`
        case "alert":
                return `<path d="M12 3.5 2.8 19.5h18.4L12 3.5Z"/><path d="M12 10v4.5M12 17.4v.3"/>`
        case "repeat":
                return `<path d="M17 2.5 21 6.5l-4 4M3.5 11V9a4 4 0 0 1 4-4h13.5M7 21.5 3 17.5l4-4M20.5 13v2a4 4 0 0 1-4 4H3"/>`
        case "pin":
                return `<path d="M12 17v4M8.5 3.5h7l-.8 7.2 2.8 2.8v1.5H6.5v-1.5l2.8-2.8-.8-7.2Z"/>`
        case "pencil":
                return `<path d="M4 20l4.5-1L19.5 8a2 2 0 0 0-2.8-2.8L6.5 15.5 4 20Z"/><path d="M13.5 6.5l3.5 3.5"/>`
        case "flag":
                return `<path d="M6 21V4"/><path d="M6 4h12l-2.6 4 2.6 4H6"/>`
        case "trash":
                return `<path d="M4 7h16M9 7V5.5A1.5 1.5 0 0 1 10.5 4h3A1.5 1.5 0 0 1 15 5.5V7M6.5 7l1 12.5A1.5 1.5 0 0 0 9 21h6a1.5 1.5 0 0 0 1.5-1.5L17.5 7"/><path d="M10 11v6M14 11v6"/>`
        case "more-h":
                return `<circle cx="5" cy="12" r="1.6"/><circle cx="12" cy="12" r="1.6"/><circle cx="19" cy="12" r="1.6"/>`
        case "clipboard":
                return `<rect x="5" y="4" width="14" height="17" rx="2"/><path d="M9 4V3.5A.5.5 0 0 1 9.5 3h5a.5.5 0 0 1 .5.5V4M9 9.5h6M9 13.5h6M9 17.5h4"/>`
        case "target":
                return `<circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="3.5"/><circle cx="12" cy="12" r="1"/>`
        case "gear":
                return `<circle cx="12" cy="12" r="3"/><path d="M12 2.5v2.8M12 18.7v2.8M2.5 12h2.8M18.7 12h2.8M5.3 5.3l2 2M16.7 16.7l2 2M18.7 5.3l-2 2M7.3 16.7l-2 2"/>`
        case "bell":
                return `<path d="M18 8.5a6 6 0 0 0-12 0c0 6.5-2.5 7.8-2.5 9h17c0-1.2-2.5-2.5-2.5-9"/><path d="M10 21a2 2 0 0 0 4 0"/>`
        case "mountain":
                return `<path d="M3.5 20h17L14 5.5l-3.5 6L8.2 8.3 3.5 20Z"/>`
        case "leaf":
                return `<path d="M4.5 19.5C4.5 10 10 4.5 19.5 4.5c0 9.5-5.5 15-15 15Z"/><path d="M4.5 19.5c4.5-7.5 9-12 13.5-13.5"/>`
        case "arrow-right":
                return `<path d="M4.5 12h15M13.5 6l6 6-6 6"/>`
        // The S22 quick-notes fragments' icons (lib/html.ts @ the pin).
        // WEB-6 (the owner's unified-notebook round): the one CLEAR glyph —
        // every clear/empty button across Hibana wears the eraser (the scratch
        // paper's Clear, the Read-later Clear all — one vocabulary).
        case "eraser":
                return `<path d="M8.5 19.5H5l-2-2a1.4 1.4 0 0 1 0-2l9-9a1.4 1.4 0 0 1 2 0l6 6a1.4 1.4 0 0 1 0 2l-7 7a1.4 1.4 0 0 1-1 .4H8.5Z"/><path d="m9.5 8.5 6 6"/>`
        case "link":
                return `<path d="M10 14a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-1.2 1.2"/><path d="M14 10a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l1.2-1.2"/>`
        case "archive":
                return `<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M3.5 9.5h17M10 9.5v3h4v-3"/>`
        case "list-check":
                return `<path d="M3.5 6h2M3.5 12h2M3.5 18h2"/><path d="M9 6h11M9 12h11M9 18h7"/>`
        case "book":
                return `<path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v16H6.5A2.5 2.5 0 0 0 4 21.5V5.5Z"/><path d="M4 5.5v16M8 7h8M8 11h8"/>`
        case "folder-plus":
                // M16 (the timeline fragment's project glyph — html.ts's own set,
                // byte-exact with the live wire): the folder with the plus mark.
                return `<path d="M3.5 7a2 2 0 0 1 2-2h4l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2V7Z"/><path d="M12 11v4M10 13h4"/>`
        // M6 (the archive shelf's stage badges — STATUS_ICON, src/lib/html.ts:42-50
        // @ the pin): the six stage glyphs, byte-exact with the web's own set.
        case "compass":
                return `<circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-1.9 5.1-5.1 1.9 1.9-5.1z"/>`
        case "hourglass":
                return `<path d="M7 3.5h10M7 20.5h10M8 3.5v2.6c0 1.9 1.6 3.1 4 5.9 2.4-2.8 4-4 4-5.9V3.5M8 20.5v-2.6c0-1.9 1.6-3.1 4-5.9 2.4 2.8 4 4 4 5.9v2.6"/>`
        case "pause":
                return `<path d="M9 5.5v13M15 5.5v13"/>`
        case "play":
                return `<circle cx="12" cy="12" r="9"/><path d="M10 8.5l5 3.5-5 3.5z" fill="currentColor" stroke="none"/>`
        case "idea":
                return `<path d="M9 18h6M10 22h4"/><path d="M12 2a7 7 0 0 0-4.2 12.6c.9.7 1.2 1.6 1.2 2.4h6c0-.8.3-1.7 1.2-2.4A7 7 0 0 0 12 2Z"/>`
        case "rocket":
                return `<path d="M12 2.5s4.5 3 4.5 8c0 2.6-1.6 4.6-1.6 6.5h-5.8c0-1.9-1.6-3.9-1.6-6.5 0-5 4.5-8 4.5-8Z"/><circle cx="12" cy="9.5" r="1.8"/><path d="M9.5 20.5h5"/>`
        // M22b (the detail fragment's family — html.ts's own set @ the pin,
        // byte-exact with the live wire): the ten glyphs the detail render draws.
        case "tag":
                return `<path d="M3 11V4a1 1 0 0 1 1-1h7l10 10-8 8L3 11Z"/><circle cx="7.5" cy="7.5" r="1.5"/>`
        case "download":
                return `<path d="M12 3v12m0 0l-4-4m4 4l4-4M5 21h14"/>`
        case "image":
                return `<rect x="3.5" y="5" width="17" height="14" rx="2"/><circle cx="8" cy="10" r="1.5"/><path d="M21 16l-5-5L5 19"/>`
        case "kanban":
                return `<rect x="3.5" y="4.5" width="17" height="15" rx="2"/><path d="M9.2 8v8M14.8 8v5"/>`
        case "expand":
                return `<path d="M14 4.5h5.5V10M10 19.5H4.5V14M19.5 4.5 13 11M4.5 19.5 11 13"/>`
        case "diamond":
                return `<path d="M12 3.5 20.5 12 12 20.5 3.5 12 12 3.5Z"/>`
        case "cloud-check":
                return `<path d="M17.5 18.5a4 4 0 0 0-.3-7.99A5.5 5.5 0 0 0 6.9 9.6 3.5 3.5 0 0 0 7 18.5Z"/><path d="m9.5 12.5 2 2 3.5-3.5"/>`
        case "attach":
                return `<path d="M21.2 11.2 12.6 19.8a5.4 5.4 0 0 1-7.6-7.6l8.5-8.5a3.6 3.6 0 0 1 5.1 5.1l-8.5 8.5a1.8 1.8 0 0 1-2.5-2.5l7.8-7.8"/>`
        case "message":
                return `<path d="M4 6a2.5 2.5 0 0 1 2.5-2.5h11A2.5 2.5 0 0 1 20 6v7a2.5 2.5 0 0 1-2.5 2.5H9.2L5 19v-3.5h1.5A2.5 2.5 0 0 1 4 13V6Z"/>`
        case "eye":
                return `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z"/><circle cx="12" cy="12" r="3"/>`
        // S08b (the owner's first test pass, 2026-12-27): the icon-set sweep — the
        // web's own case list vs this switch had TWELVE missing names, four of them
        // called by live Go renderers and silently rendering as EMPTY <svg> boxes
        // (the file's contract is lib/html.ts's icon verbatim — the missing cases
        // broke it). The owner's screenshot caught the worst one: 'bug' — the
        // dashboard carousel's bug bubble rendered a lone "1" hanging right of the
        // pill's center because the EMPTY svg still ate its 0.9em of flex space
        // ("the gitcurator and number 1 near it, the 1 is not in middle aligned").
        // 'folder'/'search'/'star' rode the same class (the sparks shelf's glyphs).
        // The other eight (cloud/cloud-alert/cloud-up/flame/heart/settings/sun/
        // sync-cw) are uncalled today but join the mirror so the NEXT Go twin that
        // calls one can never ship blank. Bodies: html.ts's own, byte-verbatim.
        case "bug":
                return `<path d="M8 7a4 4 0 1 1 8 0v6a4 4 0 0 1-8 0V7Z"/><path d="M8 10H4.5M8 14H4.5M8 18H4.5M16 10h3.5M16 14h3.5M16 18h3.5M12 7v12"/>`
        case "folder":
                return `<path d="M3.5 18.5V6.2a1.2 1.2 0 0 1 1.2-1.2h4.4l2 2.4h8.2a1.2 1.2 0 0 1 1.2 1.2v9.9a1.2 1.2 0 0 1-1.2 1.2H4.7a1.2 1.2 0 0 1-1.2-1.2Z"/>`
        case "search":
                return `<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4.5 4.5"/>`
        case "star":
                return `<path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-3-5.6 3 1.1-6.2L3 9.6l6.2-.9L12 3Z"/>`
        case "sun":
                return `<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>`
        case "cloud":
                return `<path d="M17.5 18.5a4 4 0 0 0-.3-7.99A5.5 5.5 0 0 0 6.9 9.6 3.5 3.5 0 0 0 7 18.5Z"/>`
        case "cloud-up":
                return `<path d="M17.5 13.5a4 4 0 0 0-.3-7.99A5.5 5.5 0 0 0 6.9 4.6 3.5 3.5 0 0 0 7 13.5Z"/><path d="M12 21v-5"/><path d="M9.5 18.5 12 16l2.5 2.5"/>`
        case "cloud-alert":
                return `<path d="M17.5 18.5a4 4 0 0 0-.3-7.99A5.5 5.5 0 0 0 6.9 9.6 3.5 3.5 0 0 0 7 18.5Z"/><path d="M12 9.5v4.5"/><path d="M12 17.4v.3"/>`
        case "flame":
                return `<path d="M12 2.5s5.5 4.2 5.5 9.5a5.5 5.5 0 0 1-11 0c0-2 1-3.8 2.2-5.4.4 1.5 1.3 2.4 2.3 2.9-.4-2.5.2-5 1-7Z"/>`
        case "heart":
                return `<path d="M20.5 8.8c0 5-8.5 11-8.5 11s-8.5-6-8.5-11A4.5 4.5 0 0 1 12 6a4.5 4.5 0 0 1 8.5 2.8Z"/>`
        case "settings":
                return `<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`
        case "sync-cw":
                return `<path d="M23 4v6h-6"/><path d="M1 20v-6h6"/><path d="M3.5 9a9 9 0 0 1 14.9-3.4L23 10"/><path d="M1 14l4.6 4.4A9 9 0 0 0 20.5 15"/>`
        }
        // S08b: the DEFAULT mirrors the web's own default too (html.ts's
        // `default: return '<circle cx="12" cy="12" r="8.2"/>'`) — the old `return ""`
        // was the divergence that let unknown names ship as invisible boxes. One
        // vocabulary, one fallback.
        return `<circle cx="12" cy="12" r="8.2"/>`
}

// quadrantGlyph is lib/html.ts's quadrantGlyph: the glyph id renders the
// SVG; 'none' renders nothing; anything else (an emoji) renders the span.
func quadrantGlyph(iconID *string, fallbackEmoji string) string {
        id := ""
        if iconID != nil {
                id = *iconID
        }
        if id == "none" {
                return ""
        }
        if id != "" && glyphIDs[id] {
                return icon(id)
        }
        return `<span class="quadrant-emoji">` + esc(firstNonEmpty(id, fallbackEmoji)) + `</span>`
}

func firstNonEmpty(a, b string) string {
        if a != "" {
                return a
        }
        return b
}

// ---------------------------------------------------------------- the dates

// todayIn is todayIn (services/sadhana.ts): 'YYYY-MM-DD' in the IANA
// timezone, UTC on a shape-invalid name (the JS try/catch's fallback).
// THE MOVED HOME (S21, spec §9.4): the port now lives in the store
// (store.TodayIn) so the sync engine's post-pull recurrence pass and this
// render ctx share ONE twin — this is the delegation.
func todayIn(tz string) string { return store.TodayIn(tz) }

// jMonthNames is J_MONTHS_FA (lib/jalali.ts).
var jMonthNames = []string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"}

// gMonthAbbr is the en-US medium date style's month names (Dec 7, 2026).
var gMonthAbbr = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// jalaliBreaks is jalaali-js's breaks table (lib/jalali.ts).
var jalaliBreaks = []int{-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635, 2060, 2097, 2192, 2262, 2324, 2394, 2456, 3178}

// idiv is the JS ~~(a/b) truncating division; imod is its mod.
func idiv(a, b int) int { return a / b }
func imod(a, b int) int { return a - a/b*b }

// jalCalResult is jalCal's return.
type jalCalResult struct{ leap, gy, march int }

// jalCal is jalCal (lib/jalali.ts) — the leap-year + March-equinox table
// walk, verbatim.
func jalCal(jy int) jalCalResult {
        bl := len(jalaliBreaks)
        gy := jy + 621
        leapJ := -14
        jp := jalaliBreaks[0]
        jm := 0
        jump := 0
        for i := 1; i < bl; i++ {
                jm = jalaliBreaks[i]
                jump = jm - jp
                if jy < jm {
                        break
                }
                leapJ = leapJ + idiv(jump, 33)*8 + idiv(imod(jump, 33), 4)
                jp = jm
        }
        n := jy - jp
        leapJ = leapJ + idiv(n, 33)*8 + idiv(imod(n, 33)+3, 4)
        if imod(jump, 33) == 4 && jump-n == 4 {
                leapJ++
        }
        leapG := idiv(gy, 4) - idiv((idiv(gy, 100)+1)*3, 4) - 150
        march := 20 + leapJ - leapG
        if jump-n < 6 {
                n = n - jump + idiv(jump+4, 33)*33
        }
        leap := imod(imod(n+1, 33)-1, 4)
        if leap == -1 {
                leap = 4
        }
        return jalCalResult{leap, gy, march}
}

// g2d is g2d (lib/jalali.ts) — Gregorian → Julian Day Number.
func g2d(gy, gm, gd int) int {
        d := idiv((gy+idiv(gm-8, 6)+100100)*1461, 4) + idiv(153*imod(gm+9, 12)+2, 5) + gd - 34840408
        d = d - idiv(idiv(gy+100100+idiv(gm-8, 6), 100)*3, 4) + 752
        return d
}

// d2g is d2g (lib/jalali.ts) — Julian Day Number → Gregorian.
func d2g(jdn int) (gy, gm, gd int) {
        j := 4*jdn + 139361631
        j = j + idiv(idiv(4*jdn+183187720, 146097)*3, 4)*4 - 3908
        i := idiv(imod(j, 1461), 4)*5 + 308
        gd = idiv(imod(i, 153), 5) + 1
        gm = imod(idiv(i, 153), 12) + 1
        gy = idiv(j, 1461) - 100100 + idiv(8-gm, 6)
        return
}

// d2j is d2j (lib/jalali.ts) — Julian Day Number → Jalali.
func d2j(jdn int) (jy, jm, jd int) {
        gy, _, _ := d2g(jdn)
        jy = gy - 621
        r := jalCal(jy)
        jdn1f := g2d(gy, 3, r.march)
        k := jdn - jdn1f
        if k >= 0 {
                if k <= 185 {
                        jm = 1 + idiv(k, 31)
                        jd = imod(k, 31) + 1
                        return
                }
                k -= 186
        } else {
                jy--
                k += 179
                if r.leap == 1 {
                        k++
                }
        }
        jm = 7 + idiv(k, 30)
        jd = imod(k, 30) + 1
        return
}

// toJalali is toJalali (lib/jalali.ts): Gregorian (1-based) → Jalali.
func toJalali(gy, gm, gd int) (jy, jm, jd int) {
        return d2j(g2d(gy, gm, gd))
}

// formatDate is formatDate (lib/jalali.ts): 'YYYY/MM/DD' (Gregorian) or the
// Jalali equivalent, Persian digits for fa.
func formatDate(iso, cal, lang string) string {
        gy, _ := strconv.Atoi(iso[0:4])
        gm, _ := strconv.Atoi(iso[5:7])
        gd, _ := strconv.Atoi(iso[8:10])
        s := fmt.Sprintf("%d/%02d/%02d", gy, gm, gd)
        if cal == "shamsi" {
                jy, jm, jd := toJalali(gy, gm, gd)
                s = fmt.Sprintf("%d/%02d/%02d", jy, jm, jd)
        }
        if lang == "fa" {
                return faDigits(s)
        }
        return s
}

// noteDate is sadhana-task-controls.ts's noteDate — the Intl.DateTimeFormat
// port: 'en-US' medium date + short time ("Dec 7, 2026, 8:18 PM") or the
// fa-IR Persian-calendar form ("۱۶ آذر ۱۴۰۵، ۲۰:۱۸") in the given tz. A
// parse failure (or an unknown zone — the JS constructor's throw) answers
// the catch arm: the ISO stamp's first 16 chars with a space for the T.
func noteDate(iso, lang, tz string) string {
        stamp, err := time.Parse(time.RFC3339, iso)
        if err != nil {
                return isoFallback(iso)
        }
        loc, lerr := time.LoadLocation(tz)
        if lerr != nil {
                return isoFallback(iso)
        }
        stamp = stamp.In(loc)
        if lang == "fa" {
                jy, jm, jd := toJalali(stamp.Year(), int(stamp.Month()), stamp.Day())
                // The fa-IR short time is H:mm — the HOUR carries NO leading
                // zero (ICU's own pattern; "۰:۴۰", not "۰۰:۴۰"). The S19
                // battery caught the padded port: it only diverges when the
                // local hour is single-digit, so the S19 session's two-digit
                // hours masked it.
                return faDigits(fmt.Sprintf("%d %s %d، %d:%02d", jd, jMonthNames[jm-1], jy, stamp.Hour(), stamp.Minute()))
        }
        h := stamp.Hour()
        ampm := "AM"
        h12 := h % 12
        if h12 == 0 {
                h12 = 12
        }
        if h >= 12 {
                ampm = "PM"
        }
        return fmt.Sprintf("%s %d, %d, %d:%02d %s", gMonthAbbr[int(stamp.Month())-1], stamp.Day(), stamp.Year(), h12, stamp.Minute(), ampm)
}

// isoFallback is the JS catch arm: iso.slice(0, 16).replace('T', ' ').
func isoFallback(iso string) string {
        if len(iso) >= 16 {
                return strings.Replace(iso[:16], "T", " ", 1)
        }
        return iso
}

// ---------------------------------------------------------------- the JSON bits

// jsonStr marshals one JSON string value.
func jsonStr(s string) string {
        b, _ := json.Marshal(s)
        return string(b)
}

// boolJSON renders a JSON boolean.
func boolJSON(b bool) string {
        if b {
                return "true"
        }
        return "false"
}

// nullStr is the ?? ” coalescing: NULL → "", the value otherwise.
func nullStr(ns sql.NullString) string {
        if ns.Valid {
                return ns.String
        }
        return ""
}

// nullStrPtr lifts a NULLable column to *string (nil = NULL).
func nullStrPtr(ns sql.NullString) *string {
        if ns.Valid {
                s := ns.String
                return &s
        }
        return nil
}

// jsonUnmarshal is the shared decode helper (the me cache's body).
func jsonUnmarshal(body string, v any) error {
        return json.Unmarshal([]byte(body), v)
}

// serveJSONNoETag writes a 200 JSON body the archive route's shape: no
// validator (the server's bare c.json — the samples' header set).
func serveJSONNoETag(w http.ResponseWriter, body string) {
        w.Header().Set("Content-Type", "application/json")
        w.Header().Set("Cache-Control", "private, no-cache")
        w.WriteHeader(200)
        _, _ = w.Write([]byte(body))
}

// serveHTML writes a 200 fragment the routes' shape: text/html with the
// charset + private, no-cache (the samples' pinned headers).
func serveHTML(w http.ResponseWriter, body string) {
        w.Header().Set("Content-Type", "text/html; charset=UTF-8")
        w.Header().Set("Cache-Control", "private, no-cache")
        w.WriteHeader(200)
        _, _ = w.Write([]byte(body))
}

// ---------------------------------------------------------------- the naming

// sdQName is qName (render.ts:30): the custom name or the built-in
// localized, over the loadAll data.
func sdQName(d *sdBoardData, q quadrant, lang string) string {
        if n, has := d.names[int64(q.ID)]; has {
                return n
        }
        if lang == "fa" {
                return q.NameFa
        }
        return q.NameEn
}

// sdQNameLang is qName with an explicit lang (the quads' name_en/name_fa).
func sdQNameLang(d *sdBoardData, q quadrant, lang string) string {
        return sdQName(d, q, lang)
}
