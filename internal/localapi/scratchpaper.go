package localapi

// scratchpaper.go — THE TWIN PORT (WEB-8..WEB-12) — the Scratch Paper's
// localapi arms (the web's src/routes/scratchpaper.ts at the pin
// 00729f56, lane B):
//
//	GET   /api/scratchpaper  → {content, color, pattern, updated_at,
//	                           revision} — the row or the honest defaults
//	                           ('' / 'yellow' / 'lines' / null / 0; a READ
//	                           never creates the row)
//	PUT   /api/scratchpaper  → the whole-row replace (the LWW + revision
//	                           verdict) → {ok, applied, …row}
//	PATCH /api/scratchpaper  → the same core (the paper is ONE object; the
//	                           body fields are the parts that moved)
//
// The zod walls (putSchema): content ≤ 20_000; color ∈ PAPER_COLORS (the
// five names incl. 'paper'); pattern ∈ {lines, grid, dots}; updated_at an
// ISO datetime with offset. The warm gate + the mirror's account are the
// route's own law (a cold mirror falls to Lane C exactly as every family
// before it).

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// spPaperColors is SP_COLORS (PAPER_COLORS at the pin — the five names,
// 'paper' included since WEB-9).
var spPaperColors = map[string]bool{
	"paper": true, "yellow": true, "green": true, "pink": true, "blue": true,
}

// spPatterns is SP_PATTERNS (lines | grid | dots).
var spPatterns = map[string]bool{"lines": true, "grid": true, "dots": true}

// lookupScratchPaper owns the paper's three arms.
func (reg *Registry) lookupScratchPaper(r *http.Request, path string) (http.Handler, bool) {
	if path != "/api/scratchpaper" {
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — Lane C owns
	}
	switch r.Method {
	case http.MethodGet:
		return http.HandlerFunc(reg.serveScratchPaperGet), true
	case http.MethodPut:
		return http.HandlerFunc(reg.serveScratchPaperPut), true
	case http.MethodPatch:
		return http.HandlerFunc(reg.serveScratchPaperPut), true
	}
	return nil, false
}

// serveScratchPaperGet answers the row or the born defaults (never a 404 —
// "never wrote" is a valid, empty paper; the wire's own honest answer).
func (reg *Registry) serveScratchPaperGet(w http.ResponseWriter, r *http.Request) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	row, err := reg.store.ReadScratchPaper(r.Context(), user)
	if err != nil {
		http.Error(w, "localapi: scratchpaper get", http.StatusInternalServerError)
		return
	}
	serveScratchPaperJSON(w, http.StatusOK, false, false, row)
}

// serveScratchPaperPut answers the whole-row replace (PUT + PATCH ride the
// one core — the web's own writeRow twin).
func (reg *Registry) serveScratchPaperPut(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(raw) > maxWriteBody || len(raw) == 0 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	w2, ok := parseScratchPaperBody(raw)
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// The raw body rides the queued op verbatim (the drain replays the
	// web client's own bytes — the settings.patch law).
	res, err := reg.store.WriteScratchPaper(r.Context(), user, w2, string(raw), sdNow())
	if err != nil {
		http.Error(w, "localapi: scratchpaper put", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	reg.notifyWrite()
	serveScratchPaperJSON(w, http.StatusOK, true, res.Applied, res.Row)
}

// parseScratchPaperBody is putSchema (scratchpaper.ts:43): the field set +
// the walls. The PRESENCE map keeps the zod .optional() grammar — a JSON
// null vs an absent key stay distinct (a null content is a parse failure
// on the wire: z.string().optional() rejects an explicit null; the twin
// answers the same 400).
func parseScratchPaperBody(raw []byte) (store.ScratchPaperWrite, bool) {
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		return store.ScratchPaperWrite{}, false
	}
	var out store.ScratchPaperWrite
	for k, v := range body {
		switch k {
		case "content":
			var s *string
			if err := json.Unmarshal(v, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 20000 {
				return store.ScratchPaperWrite{}, false
			}
			out.Content = s
		case "color":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !spPaperColors[s] {
				return store.ScratchPaperWrite{}, false
			}
			out.Color = &s
		case "pattern":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !spPatterns[s] {
				return store.ScratchPaperWrite{}, false
			}
			out.Pattern = &s
		case "updated_at":
			var s string
			if err := json.Unmarshal(v, &s); err != nil || !qnISODateTime(s) || !qnJSDateOK(s) {
				return store.ScratchPaperWrite{}, false
			}
			out.UpdatedAt = &s
		default:
			// zod's strip: unknown keys vanish (the parsed object never
			// carries them).
		}
	}
	return out, true
}

// qnJSDateOK is the new Date(updated_at) validity twin (a syntactically
// zod-shaped stamp the runtime still must parse).
func qnJSDateOK(s string) bool {
	_, ok := qnJSDateParse(s)
	return ok
}

// serveScratchPaperJSON writes the wire's own answer shapes: the GET's
// bare row {content, color, pattern, updated_at, revision} and the write's
// {ok, applied, …row} (the field order is the wire's literal — ok, applied,
// content, color, pattern, updated_at, revision).
func serveScratchPaperJSON(w http.ResponseWriter, status int, write bool, applied bool, row store.ScratchPaperRow) {
	var b strings.Builder
	b.WriteString(`{`)
	if write {
		b.WriteString(`"ok":true,"applied":` + boolJSON(applied))
		b.WriteString(`,"content":` + mustJSONStr(row.Content))
	} else {
		b.WriteString(`"content":` + mustJSONStr(row.Content))
	}
	b.WriteString(`,"color":` + mustJSONStr(row.Color))
	b.WriteString(`,"pattern":` + mustJSONStr(row.Pattern))
	if row.UpdatedAt != nil {
		b.WriteString(`,"updated_at":` + mustJSONStr(*row.UpdatedAt))
	} else {
		b.WriteString(`,"updated_at":null`)
	}
	b.WriteString(`,"revision":` + strconv.FormatInt(row.Revision, 10))
	b.WriteString(`}`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, b.String())
}

// mustJSONStr quotes one JSON string literal (Go's Marshal never escapes
// < > & on strings, matching c.json).
func mustJSONStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
