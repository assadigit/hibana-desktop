package localapi

// sadhana_write.go — the S20 To-do WRITE endpoints (spec §15A row S20, §8.3,
// §9.2): the task lifecycle, the journal (notes + updates), the quadrant
// surface and the archive purge, answered LOCALLY — validate with the server's
// own zod grammars (ported field-for-field, toEnDigits included), apply to
// the mirror + enqueue through the store's write cores (ONE transaction),
// return the web-shaped response.
//
// THE HTMX-VS-JSON DECISION (the S20 prompt's "decide + record"): the bundled
// To-do page speaks PURE JSON — sadhana-page.js drives every write through
// its native-fetch api() helper (17 call sites, zero htmx attributes; the
// verifyDist gate's 10-fetch tripwire covers the read side). The local API
// therefore owns the JSON ARMS; every HX-Request variant rides Lane C per the
// S15/S19 htmx-arm law (the board-zone fragments those arms answer are the
// server-rendered dashboard's zone surfaces, exactly like the S19 board +
// archive htmx arms). The TWO fragment-only endpoints the family owns —
// GET /tasks/:id/edit (the inline editor) and GET /tasks/:id/updates (the
// legacy journal) — are owned byte-exact through the S19 render stack per the
// focus/rename precedent (their ONLY arm; the spec's §9.2 lane assignment
// names the families), gated warm + me-cache like every ctx-rendering read.
//
// Path grammar: the REGISTRATION-ORDER laws the server records (quadrants.ts
// header) hold here too — /tasks/reorder before /tasks/:id, /quadrants/reorder
// before /quadrants/:q; a malformed shape (empty id, stray slash) is not
// owned (the server's own 404/400 is the contract — the S15 rule).

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// ---------------------------------------------------------------- the lookup

// lookupSadhanaWrites owns the S20 write surface: every JSON write arm on a
// WARM mirror (a cold mirror falls through to the live server exactly like
// the reads — the cold-start passthrough law), never for an htmx arm, plus
// the two fragment-only reads (edit + updates) on a warm mirror WITH the
// me-cache (they render through the ctx).
func (reg *Registry) lookupSadhanaWrites(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	htmx := r.Header.Get("HX-Request") != ""
	wrap := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}

	// ---- the task family ----
	if path == "/api/sadhana/tasks" && r.Method == http.MethodPost {
		if !warm || htmx {
			return nil, false
		}
		return wrap(reg.serveSdTaskCreate)
	}
	if path == "/api/sadhana/tasks/reorder" && r.Method == http.MethodPost {
		if !warm || htmx {
			return nil, false
		}
		return wrap(reg.serveSdTaskReorder)
	}
	if strings.HasPrefix(path, "/api/sadhana/tasks/") {
		rest := strings.TrimPrefix(path, "/api/sadhana/tasks/")
		if rest == "" || strings.HasSuffix(rest, "/") {
			return nil, false // a malformed shape rides the server
		}
		if id, ok := pathLeaf(rest, "edit"); ok && r.Method == http.MethodGet {
			return reg.lookupSdFragment(r, func(w http.ResponseWriter, r *http.Request) {
				reg.serveSdEditForm(w, r, id)
			})
		}
		if id, ok := pathLeaf(rest, "hard"); ok && r.Method == http.MethodDelete {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskHardDelete(w, r, id) })
		}
		if id, ok := pathLeaf(rest, "complete"); ok && r.Method == http.MethodPost {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskComplete(w, r, id, true) })
		}
		if id, ok := pathLeaf(rest, "uncomplete"); ok && r.Method == http.MethodPost {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskComplete(w, r, id, false) })
		}
		if id, ok := pathLeaf(rest, "move"); ok && r.Method == http.MethodPost {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskMove(w, r, id) })
		}
		if id, ok := pathLeaf(rest, "restore"); ok && r.Method == http.MethodPost {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskRestore(w, r, id) })
		}
		if id, ok := pathLeaf(rest, "notes/legacy"); ok && r.Method == http.MethodDelete {
			if !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdLegacyNoteClear(w, r, id) })
		}
		if id, ok := pathLeaf(rest, "notes"); ok {
			switch r.Method {
			case http.MethodGet:
				if !warm {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdNotesList(w, r, id) })
			case http.MethodPost:
				if !warm || htmx {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdNoteCreate(w, r, id) })
			}
			return nil, false
		}
		if id, ok := pathLeaf(rest, "updates"); ok {
			switch r.Method {
			case http.MethodGet:
				return reg.lookupSdFragment(r, func(w http.ResponseWriter, r *http.Request) {
					reg.serveSdUpdatesJournal(w, r, id)
				})
			case http.MethodPost:
				if !warm || htmx {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdUpdateCreate(w, r, id) })
			}
			return nil, false
		}
		if !strings.Contains(rest, "/") {
			switch r.Method {
			case http.MethodPatch:
				if !warm || htmx {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskPatch(w, r, rest) })
			case http.MethodDelete:
				if !warm || htmx {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdTaskDelete(w, r, rest) })
			}
		}
		return nil, false
	}

	// ---- the journal's direct routes ----
	if strings.HasPrefix(path, "/api/sadhana/notes/") && r.Method == http.MethodDelete {
		id := strings.TrimPrefix(path, "/api/sadhana/notes/")
		if id == "" || strings.Contains(id, "/") || !warm || htmx {
			return nil, false
		}
		return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdNoteDelete(w, r, id) })
	}
	if strings.HasPrefix(path, "/api/sadhana/updates/") {
		id := strings.TrimPrefix(path, "/api/sadhana/updates/")
		if id == "" || strings.Contains(id, "/") || !warm || htmx {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdUpdatePatch(w, r, id) })
		case http.MethodDelete:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdUpdateDelete(w, r, id) })
		}
		return nil, false
	}

	// ---- the recurrence-history clear ----
	if strings.HasPrefix(path, "/api/sadhana/recur-history/") && r.Method == http.MethodDelete {
		id := strings.TrimPrefix(path, "/api/sadhana/recur-history/")
		if id == "" || strings.Contains(id, "/") || !warm || htmx {
			return nil, false
		}
		return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdRecurClear(w, r, id) })
	}

	// ---- the quadrant surface (reorder BEFORE :q — the registration law) ----
	if path == "/api/sadhana/quadrants/reorder" && r.Method == http.MethodPost {
		if !warm || htmx {
			return nil, false
		}
		return wrap(reg.serveSdQuadrantReorder)
	}
	if strings.HasPrefix(path, "/api/sadhana/quadrants/") {
		rest := strings.TrimPrefix(path, "/api/sadhana/quadrants/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		q, qOK := parseQuadrantParam(rest)
		switch r.Method {
		case http.MethodPost: // the quick-add
			if !qOK || !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdQuickAdd(w, r, q) })
		case http.MethodPatch: // rename/style + the restore-default arm
			if !qOK || !warm || htmx {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSdQuadrantPatch(w, r, q) })
		}
		return nil, false
	}

	// ---- the archive purge ----
	if path == "/api/sadhana/archive" && r.Method == http.MethodDelete {
		if !warm || htmx {
			return nil, false
		}
		return wrap(reg.serveSdArchiveClear)
	}
	return nil, false
}

// lookupSdFragment gates the two fragment-only reads (edit + updates): warm +
// the me-cache (the ctx's lang/cal/tz), the focus/rename precedent.
func (reg *Registry) lookupSdFragment(r *http.Request, fn http.HandlerFunc) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false
	}
	if _, ok, err := reg.store.GetChrome(r.Context(), "me"); err != nil || !ok {
		return nil, false
	}
	return http.HandlerFunc(fn), true
}

// pathLeaf reports whether rest is exactly "<id>/<leaf>" and returns the id.
func pathLeaf(rest, leaf string) (string, bool) {
	i := strings.LastIndex(rest, "/"+leaf)
	if i <= 0 || i+len(leaf)+1 != len(rest) {
		return "", false
	}
	id := rest[:i]
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

// ------------------------------------------------------- the zod grammar ports

var sdFuzzySet = map[string]bool{"tom": true, "48h": true, "week": true, "mon": true, "3mo": true, "6mo": true, "ny": true}
var sdRecurTypes = map[string]bool{"daily": true, "weekly": true, "ndays": true, "monthly": true}
var sdProgressSet = map[string]bool{"untouched": true, "in_progress": true, "on_hold": true}
var sdTagSet = map[string]bool{"w": true, "p": true, "sg": true, "so": true, "h": true}
var sdAccents = map[string]bool{
	"accent-1": true, "accent-2": true, "accent-3": true, "accent-4": true,
	"accent-green": true, "accent-purple": true, "accent-pink": true, "accent-teal": true,
	"accent-sky": true, "accent-mint": true, "accent-lilac": true, "accent-coral": true,
	"accent-sand": true, "accent-sage": true, "accent-plum": true, "accent-slate": true,
}

// toEnDigits is the boundary law's Persian-digit normalization
// (sadhana-helpers.ts:41): FA keyboards emit ۰-۹; recur_config must be
// normalized BEFORE storage or "every ۳۰ days" never resets (AP-23).
func toEnDigits(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '۰':
			return '0'
		case '۱':
			return '1'
		case '۲':
			return '2'
		case '۳':
			return '3'
		case '۴':
			return '4'
		case '۵':
			return '5'
		case '۶':
			return '6'
		case '۷':
			return '7'
		case '۸':
			return '8'
		case '۹':
			return '9'
		}
		return r
	}, s)
}

// sdBoolish reads zod's boolean union: true/false, or the toBool strings
// 'true'/'1'/'false'/'0' (htmx checkbox twins); anything else fails.
func sdBoolish(raw jsonRaw, present bool) (val bool, ok bool) {
	if !present {
		return false, true
	}
	var b *bool
	if err := sdUnmarshal(raw, &b); err == nil && b != nil {
		return *b, true
	}
	var s *string
	if err := sdUnmarshal(raw, &s); err == nil && s != nil {
		switch *s {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		}
	}
	return false, false
}

// sdQuadrant reads the quadrant union (number, or a numeric string through
// JS Number()): 1-4 or the parse fails.
func sdQuadrant(raw jsonRaw, present bool) (int64, bool) {
	if !present {
		return 0, false
	}
	var f *float64
	if err := sdUnmarshal(raw, &f); err == nil && f != nil {
		if *f == float64(int64(*f)) && *f >= 1 && *f <= 4 {
			return int64(*f), true
		}
		return 0, false
	}
	var s *string
	if err := sdUnmarshal(raw, &s); err == nil && s != nil {
		trimmed := strings.TrimSpace(*s)
		if v, err := strconv.ParseFloat(trimmed, 64); err == nil && v == float64(int64(v)) && v >= 1 && v <= 4 {
			return int64(v), true
		}
	}
	return 0, false
}

// sdIsoDate is isoDateSchema's regex (/^\d{4}-\d{2}-\d{2}$/).
func sdIsoDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i, c := range s {
		if i == 4 || i == 7 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// sdTime is due_time's regex (/^([01]\d|2[0-3]):[0-5]\d$/).
func sdTime(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	h1, h2, m1, m2 := s[0], s[1], s[3], s[4]
	if h1 < '0' || h1 > '2' || h2 < '0' || h2 > '9' || m1 < '0' || m1 > '5' || m2 < '0' || m2 > '9' {
		return false
	}
	if h1 == '2' && h2 > '3' {
		return false
	}
	if h1 > '2' {
		return false
	}
	return true
}

// sdDeadlinish reads the shared deadline triple (fuzzy/due_date/due_time —
// all nullable optional with their own regex/enum rules). anyPresent feeds
// the patch's empty-object superRefine.
func sdDeadlinish(m map[string]jsonRaw, b *store.SdTaskCreateBody, patch *store.SdTaskPatchBody) (anyPresent bool, ok bool) {
	read := func(key string, enum map[string]bool, isDate, isTime bool) (store.OptField, bool) {
		raw, present := m[key]
		if !present {
			return store.OptField{}, true
		}
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return store.OptField{}, false
		}
		if s == nil {
			// The nullable-clear arm (zod's .nullable()): an explicit null is a
			// VALID value — it clears the column. The S21 probe's edit arm caught
			// the miss: the page's edit modal always sends fuzzy: null (and the
			// deadline nulls) when a task carries none, so every page-driven edit
			// 400'd at Lane B while the live server accepted the very same body
			// (the S20 battery drove the API directly and never sent the nulls).
			return store.OptField{Present: true, IsNull: true}, true
		}
		if *s == "" {
			return store.OptField{}, false // the regexes/enum never match empty
		}
		if enum != nil && !enum[*s] {
			return store.OptField{}, false
		}
		if isDate && !sdIsoDate(*s) {
			return store.OptField{}, false
		}
		if isTime && !sdTime(*s) {
			return store.OptField{}, false
		}
		return store.OptField{Present: true, Value: *s}, true
	}
	fz, okF := read("fuzzy", sdFuzzySet, false, false)
	dd, okD := read("due_date", nil, true, false)
	dt, okT := read("due_time", nil, false, true)
	if !okF || !okD || !okT {
		return false, false
	}
	if fz.Present || dd.Present || dt.Present {
		anyPresent = true
	}
	if patch != nil {
		patch.Fuzzy, patch.DueDate, patch.DueTime = fz, dd, dt
	} else {
		b.Fuzzy, b.DueDate, b.DueTime = fz, dd, dt
	}
	return anyPresent, true
}

// parseSdTaskCreate ports createTaskSchema + its superRefine.
func parseSdTaskCreate(m map[string]jsonRaw) (store.SdTaskCreateBody, bool) {
	var b store.SdTaskCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	rawTitle, _ := m["title"]
	var title *string
	if err := sdUnmarshal(rawTitle, &title); err != nil || title == nil || store.JSUtf16Len(*title) < 1 || store.JSUtf16Len(*title) > 255 {
		return b, false
	}
	b.Title = *title
	qraw, qPresent := m["quadrant"]
	if !qPresent {
		return b, false
	}
	q, ok := sdQuadrant(qraw, qPresent)
	if !ok {
		return b, false
	}
	b.Quadrant = q
	if raw, present := m["emoji"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 4 {
			return b, false
		}
		b.Emoji = *s
	}
	if raw, present := m["note"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 20_000 {
			return b, false
		}
		b.Note = *s
	} else {
		b.Note = ""
	}
	if _, ok := sdDeadlinish(m, &b, nil); !ok {
		return b, false
	}
	if raw, present := m["recurring"]; present {
		v, ok := sdBoolish(raw, true)
		if !ok {
			return b, false
		}
		b.Recurring = v
	}
	var rtOK bool
	if b.RecurType, rtOK = sdNullableEnum(m, "recur_type", sdRecurTypes); !rtOK {
		return b, false
	}
	if raw, present := m["recur_config"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(toEnDigits(*s)) > 64 {
			return b, false
		}
		b.RecurCfg = toEnDigits(*s)
	}
	if raw, present := m["tags"]; present {
		var arr *[]any
		if err := sdUnmarshal(raw, &arr); err != nil || arr == nil {
			// zod's preprocess accepts a single string → [string]
			var one *string
			if err2 := sdUnmarshal(raw, &one); err2 != nil || one == nil {
				return b, false
			}
			arr = &[]any{*one}
		}
		if len(*arr) > 5 {
			return b, false
		}
		tags := make([]string, 0, len(*arr))
		for _, v := range *arr {
			s, ok := v.(string)
			if !ok || !sdTagSet[s] {
				return b, false
			}
			tags = append(tags, s)
		}
		b.Tags = tags
	} else {
		b.Tags = []string{}
	}
	// focus (htmx-only) parses but never rides the local arm — ignored.
	if raw, present := m["focus"]; present {
		if _, ok := sdBoolish(raw, true); !ok {
			return b, false
		}
	}
	// superRefine: title non-blank; fuzzy XOR due_date; time needs a date;
	// recurring needs a type.
	if strings.TrimSpace(b.Title) == "" {
		return b, false
	}
	if b.Fuzzy.Present && !b.Fuzzy.IsNull && b.DueDate.Present && !b.DueDate.IsNull {
		return b, false
	}
	if b.DueTime.Present && !b.DueTime.IsNull && !(b.DueDate.Present && !b.DueDate.IsNull) {
		return b, false
	}
	if b.Recurring && !(b.RecurType.Present && !b.RecurType.IsNull) {
		return b, false
	}
	return b, true
}

// sdNullableEnum reads a nullable-optional enum field.
func sdNullableEnum(m map[string]jsonRaw, key string, allowed map[string]bool) (store.OptField, bool) {
	raw, present := m[key]
	if !present {
		return store.OptField{}, true
	}
	var s *string
	if err := sdUnmarshal(raw, &s); err != nil || s == nil {
		if s == nil && err == nil {
			return store.OptField{Present: true, IsNull: true}, true
		}
		return store.OptField{}, false
	}
	if !allowed[*s] {
		return store.OptField{}, false
	}
	return store.OptField{Present: true, Value: *s}, true
}

// parseSdTaskPatch ports patchTaskSchema + its superRefine (no defaults — an
// empty object must stay rejectable).
func parseSdTaskPatch(m map[string]jsonRaw) (store.SdTaskPatchBody, bool) {
	var b store.SdTaskPatchBody
	anyKey := false
	if raw, present := m["title"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) < 1 || store.JSUtf16Len(*s) > 255 {
			return b, false
		}
		b.Title = store.OptField{Present: true, Value: *s}
		anyKey = true
	}
	if raw, present := m["emoji"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 4 {
			return b, false
		}
		b.Emoji = store.OptField{Present: true, Value: *s}
		anyKey = true
	}
	if raw, present := m["note"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 20_000 {
			return b, false
		}
		b.Note = store.OptField{Present: true, Value: *s}
		anyKey = true
	}
	if present, ok := sdDeadlinish(m, nil, &b); !ok {
		return b, false
	} else if present {
		anyKey = true
	}
	if raw, present := m["pinned"]; present {
		v, ok := sdBoolish(raw, true)
		if !ok {
			return b, false
		}
		b.Pinned = store.OptBool{Present: true, Value: v}
		anyKey = true
	}
	var pok bool
	if b.Progress, pok = sdNullableEnum(m, "progress", sdProgressSet); !pok {
		return b, false
	} else if b.Progress.Present {
		anyKey = true
	}
	if raw, present := m["recurring"]; present {
		v, ok := sdBoolish(raw, true)
		if !ok {
			return b, false
		}
		b.Recurring = store.OptBool{Present: true, Value: v}
		anyKey = true
	}
	var rok bool
	if b.RecurType, rok = sdNullableEnum(m, "recur_type", sdRecurTypes); !rok {
		return b, false
	} else if b.RecurType.Present {
		anyKey = true
	}
	if raw, present := m["recur_config"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(toEnDigits(*s)) > 64 {
			return b, false
		}
		b.RecurCfg = store.OptField{Present: true, Value: toEnDigits(*s)}
		anyKey = true
	}
	if !anyKey {
		return b, false // the empty update superRefine
	}
	if b.Fuzzy.Present && !b.Fuzzy.IsNull && b.DueDate.Present && !b.DueDate.IsNull {
		return b, false
	}
	if b.DueTime.Present && !b.DueTime.IsNull && !(b.DueDate.Present && !b.DueDate.IsNull) {
		return b, false
	}
	if b.Recurring.Present && b.Recurring.Value && !(b.RecurType.Present && !b.RecurType.IsNull) {
		return b, false
	}
	return b, true
}

// parseSdQuickAdd ports quickAddSchema.
func parseSdQuickAdd(m map[string]jsonRaw) (store.SdQuickAddBody, bool) {
	var b store.SdQuickAddBody
	if raw, present := m["id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	rawTitle, present := m["title"]
	if !present {
		return b, false
	}
	var title *string
	if err := sdUnmarshal(rawTitle, &title); err != nil || title == nil || store.JSUtf16Len(*title) < 1 || store.JSUtf16Len(*title) > 255 {
		return b, false
	}
	b.Title = *title
	if raw, present := m["emoji"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 4 {
			return b, false
		}
		b.Emoji = *s
	}
	return b, true
}


// parseSdCreateUpdate ports createUpdateSchema ({text: trim 1..500} + the
// optional client id); parseSdUpdateText is the no-id twin.
func parseSdCreateUpdate(m map[string]jsonRaw, withID bool) (store.SdCreateUpdateBody, bool) {
	var b store.SdCreateUpdateBody
	if withID {
		if raw, present := m["id"]; present {
			var s *string
			if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
				return b, false
			}
			b.ID = *s
		}
	}
	raw, present := m["text"]
	if !present {
		return b, false
	}
	var text *string
	if err := sdUnmarshal(raw, &text); err != nil || text == nil {
		return b, false
	}
	trimmed := strings.TrimSpace(*text)
	if store.JSUtf16Len(trimmed) < 1 || store.JSUtf16Len(trimmed) > 500 {
		return b, false
	}
	b.Text = trimmed
	return b, true
}

// parseSdRename ports renameSchema: name is a REQUIRED nullable key; subtitle
// nullable-optional; icon_id optional (NOT nullable); accent_color a
// nullish enum of the 16 pastels.
func parseSdRename(m map[string]jsonRaw) (store.SdQuadrantPatchBody, bool) {
	var b store.SdQuadrantPatchBody
	raw, present := m["name"]
	if !present {
		return b, false // name is required (nullable)
	}
	var name *string
	if err := sdUnmarshal(raw, &name); err != nil {
		return b, false
	}
	if name == nil {
		b.Name = store.OptField{Present: true, IsNull: true}
	} else {
		if store.JSUtf16Len(*name) > 60 {
			return b, false
		}
		b.Name = store.OptField{Present: true, Value: *name}
	}
	if raw, present := m["subtitle"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return b, false
		}
		if s == nil {
			b.Subtitle = store.OptField{Present: true, IsNull: true}
		} else {
			if store.JSUtf16Len(*s) > 120 {
				return b, false
			}
			b.Subtitle = store.OptField{Present: true, Value: *s}
		}
	}
	if raw, present := m["icon_id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 8 {
			return b, false
		}
		b.IconID = store.OptField{Present: true, Value: *s}
	}
	if raw, present := m["accent_color"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return b, false
		}
		if s == nil {
			b.AccentColor = store.OptField{Present: true, IsNull: true}
		} else {
			if !sdAccents[*s] {
				return b, false
			}
			b.AccentColor = store.OptField{Present: true, Value: *s}
		}
	}
	return b, true
}

// ---------------------------------------------------------------- the helpers

// jsonRaw aliases the raw-message type the grammar readers share.
type jsonRaw = json.RawMessage

// sdUnmarshal decodes one raw map value (json.Unmarshal over the bytes; the
// string-based jsonUnmarshal twin the render stack owns).
func sdUnmarshal(raw jsonRaw, v any) error {
	return json.Unmarshal(raw, v)
}

// sdUser resolves the mirror's account (every write core needs it).
func (reg *Registry) sdUser(r *http.Request) (string, bool) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		return "", false
	}
	return user, true
}

// sdNow is the shared stamp (the cores pass it in — one clock per request).
func sdNow() string { return store.NowISO() }

// sdToday is the ctx's today (the ctx derives from the me cache — the
// complete/uncomplete arms and the creates need it exactly like ctxOf).
func (reg *Registry) sdToday(r *http.Request) string {
	if c, ok := reg.loadSadhanaCtx(r.Context()); ok {
		return c.today
	}
	return todayIn("")
}


// sdErrResult maps the sadhana codes (the shared errResult covers the rest).
func sdErrResult(code store.WriteCode) writeResult {
	if code == store.WriteInvalidName {
                return writeResult{http.StatusBadRequest, `{"error":"invalid_name"}`}
	}
	return errResult(code)
}

// ---------------------------------------------------------------- the handlers

// sdWriteResult is the handler frame's verdict.
type sdWriteResult struct {
	status int
	body   string
}

// sdRun runs one core call through the standard frame: user resolve, the
// core, the code arm, the notify, the write.
func (reg *Registry) sdRun(w http.ResponseWriter, r *http.Request,
	fn func(user, now, today string) (store.SdWriteResult, error), shape func(res store.SdWriteResult) sdWriteResult) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	now := sdNow()
	today := reg.sdToday(r)
	res, err := fn(user, now, today)
	if err != nil {
		http.Error(w, "localapi: sadhana write", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, sdErrResult(res.Code))
		return
	}
	reg.notifyWrite()
	out := shape(res)
	if out.status == 0 {
		out.status = http.StatusOK
	}
	serveWriteJSON(w, writeResult{out.status, out.body})
}

// sdOKBody is the plain {"ok":true}.
func sdOKBody() string { return `{"ok":true}` }

// serveSdTaskCreate: POST /api/sadhana/tasks (tasks.ts:25, JSON arm).
func (reg *Registry) serveSdTaskCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdTaskCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.CreateSadhanaTask(r.Context(), user, body, mintClientID, today, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		status := http.StatusCreated
		if res.Duplicate {
			status = http.StatusOK // the replay answers 200 with the same body
		}
		return sdWriteResult{status, writeJSON(struct {
                        OK bool   `json:"ok"`
                        ID string `json:"id"`
		}{true, res.ID})}
	})
}

// serveSdQuickAdd: POST /api/sadhana/quadrants/:q (quadrants.ts:136).
func (reg *Registry) serveSdQuickAdd(w http.ResponseWriter, r *http.Request, q int) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdQuickAdd(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.QuickAddSadhanaTask(r.Context(), user, int64(q), body, mintClientID, today, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		status := http.StatusCreated
		if res.Duplicate {
			status = http.StatusOK
		}
		return sdWriteResult{status, writeJSON(struct {
                        OK bool   `json:"ok"`
                        ID string `json:"id"`
		}{true, res.ID})}
	})
}

// serveSdTaskPatch: PATCH /api/sadhana/tasks/:id (tasks.ts:76).
func (reg *Registry) serveSdTaskPatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdTaskPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.PatchSadhanaTask(r.Context(), user, id, body, today, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdTaskComplete: POST /api/sadhana/tasks/:id/complete|uncomplete.
func (reg *Registry) serveSdTaskComplete(w http.ResponseWriter, r *http.Request, id string, done bool) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.CompleteSadhanaTask(r.Context(), user, id, done, mintClientID, today, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdTaskMove: POST /api/sadhana/tasks/:id/move.
func (reg *Registry) serveSdTaskMove(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := m["quadrant"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	q, ok := sdQuadrant(raw, true)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.MoveSadhanaTask(r.Context(), user, id, q, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdTaskReorder: POST /api/sadhana/tasks/reorder (tasks.ts:185).
func (reg *Registry) serveSdTaskReorder(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := m["quadrant"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	q, ok := sdQuadrant(raw, true)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	rawIDs, present := m["ids"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var ids []string
	if err := sdUnmarshal(rawIDs, &ids); err != nil || ids == nil || len(ids) > 200 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	for _, id := range ids {
		if !uuidOK(id) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.ReorderSadhanaTasks(r.Context(), user, q, ids, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdTaskDelete: DELETE /api/sadhana/tasks/:id (the soft delete — the
// 7-day trash window; the response carries soft:true, the samples' pin).
func (reg *Registry) serveSdTaskDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.SoftDeleteSadhanaTask(r.Context(), user, id, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
                        OK   bool   `json:"ok"`
                        ID   string `json:"id"`
                        Soft bool   `json:"soft"`
		}{true, res.ID, true})}
	})
}

// serveSdTaskHardDelete: DELETE /api/sadhana/tasks/:id/hard.
func (reg *Registry) serveSdTaskHardDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.HardDeleteSadhanaTask(r.Context(), user, id)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
                        OK bool   `json:"ok"`
                        ID string `json:"id"`
		}{true, res.ID})}
	})
}

// serveSdTaskRestore: POST /api/sadhana/tasks/:id/restore.
func (reg *Registry) serveSdTaskRestore(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.RestoreSadhanaTask(r.Context(), user, id, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdRecurClear: DELETE /api/sadhana/recur-history/:taskId.
func (reg *Registry) serveSdRecurClear(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.ClearSadhanaRecurHistory(r.Context(), user, id, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
                        OK      bool   `json:"ok"`
                        ID      string `json:"id"`
                        Removed int    `json:"removed"`
		}{true, res.ID, res.Removed})}
	})
}

// serveSdNoteCreate: POST /api/sadhana/tasks/:id/notes (notes.ts:41) — the
// response echoes text + ts (the page paints the fresh row from it).
func (reg *Registry) serveSdNoteCreate(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdCreateUpdate(m, true)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.CreateSadhanaNote(r.Context(), user, id, body, mintClientID, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		status := http.StatusCreated
		if res.Duplicate {
			status = http.StatusOK // the replay re-reads the live row's text+ts
		}
		return sdWriteResult{status, writeJSON(struct {
                        OK   bool   `json:"ok"`
                        ID   string `json:"id"`
                        Text string `json:"text"`
                        Ts   string `json:"ts"`
		}{true, res.ID, res.Text, res.Ts})}
	})
}

// serveSdNotesList: GET /api/sadhana/tasks/:id/notes (notes.ts:33) — the
// ranked window (newest first, latest 20) + the legacy merge, loadAll's own
// maps read straight.
func (reg *Registry) serveSdNotesList(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	ctx := r.Context()
	// The owned-task guard (ownedTask — NOT filtered on deleted/cleared).
	var count int
	if err := reg.store.DB().QueryRowContext(ctx,
                `SELECT COUNT(*) FROM sadhana_tasks WHERE id = ? AND user_id = ?`, id, user).Scan(&count); err != nil || count == 0 {
		serveWriteJSON(w, errResult(store.WriteNotFound))
		return
	}
	d, err := loadSadhanaAll(ctx, reg.store.DB(), user)
	if err != nil {
		http.Error(w, "localapi: sadhana notes", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
        b.WriteString(`{"notes":[`)
	notes := d.notes[id]
	for i, n := range notes {
		if i > 0 {
			b.WriteByte(',')
		}
		if n.Legacy {
                        b.WriteString(`{"id":` + jsonStr(n.ID) + `,"task_id":` + jsonStr(n.TaskID) +
                                `,"text":` + jsonStr(n.Text) + `,"created_at":` + jsonStr(n.CreatedAt) + `,"legacy":true}`)
		} else {
                        b.WriteString(`{"id":` + jsonStr(n.ID) + `,"task_id":` + jsonStr(n.TaskID) +
                                `,"text":` + jsonStr(n.Text) + `,"created_at":` + jsonStr(n.CreatedAt) + `,"cnt":` + strconv.Itoa(n.Total) + `}`)
		}
	}
        b.WriteString(`]}`)
	serveJSONNoETag(w, b.String())
}

// serveSdUpdateCreate: POST /api/sadhana/tasks/:id/updates (notes.ts:123) —
// the fresh create keeps its ORIGINAL 200 {ok:true}.
func (reg *Registry) serveSdUpdateCreate(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdCreateUpdate(m, true)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.CreateSadhanaUpdate(r.Context(), user, id, body, mintClientID, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdUpdatePatch: PATCH /api/sadhana/updates/:id (notes.ts:177).
func (reg *Registry) serveSdUpdatePatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdCreateUpdate(m, false)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.PatchSadhanaUpdate(r.Context(), user, id, body.Text, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdNoteDelete: DELETE /api/sadhana/notes/:id (notes.ts:82).
func (reg *Registry) serveSdNoteDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.DeleteSadhanaNote(r.Context(), user, id, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdUpdateDelete: DELETE /api/sadhana/updates/:id (notes.ts:154).
func (reg *Registry) serveSdUpdateDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.DeleteSadhanaUpdate(r.Context(), user, id, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdLegacyNoteClear: DELETE /api/sadhana/tasks/:id/notes/legacy.
func (reg *Registry) serveSdLegacyNoteClear(w http.ResponseWriter, r *http.Request, id string) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.ClearLegacySadhanaNote(r.Context(), user, id, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdQuadrantPatch: PATCH /api/sadhana/quadrants/:q (quadrants.ts:158).
func (reg *Registry) serveSdQuadrantPatch(w http.ResponseWriter, r *http.Request, q int) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSdRename(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.PatchSadhanaQuadrant(r.Context(), user, int64(q), body, now)
	}, func(store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveSdQuadrantReorder: POST /api/sadhana/quadrants/reorder
// (quadrants.ts:117) — the response echoes the parsed order.
func (reg *Registry) serveSdQuadrantReorder(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := m["ids"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var ids []jsonRaw
	if err := sdUnmarshal(raw, &ids); err != nil || len(ids) != 4 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	order := make([]int, 0, 4)
	for _, rr := range ids {
		q, ok := sdQuadrant(rr, true)
		if !ok {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		order = append(order, int(q))
	}
	// The complete-permutation superRefine: all four, no repeats.
	seen := map[int]bool{}
	for _, q := range order {
		if q < 1 || q > 4 || seen[q] {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		seen[q] = true
	}
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.ReorderSadhanaQuadrants(r.Context(), order, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
                        OK    bool  `json:"ok"`
                        Order []int `json:"order"`
		}{true, res.Order})}
	})
}

// serveSdArchiveClear: DELETE /api/sadhana/archive (archive.ts:26).
func (reg *Registry) serveSdArchiveClear(w http.ResponseWriter, r *http.Request) {
	reg.sdRun(w, r, func(user, now, today string) (store.SdWriteResult, error) {
		return reg.store.ClearSadhanaArchive(r.Context(), user, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
                        OK     bool `json:"ok"`
                        Purged int  `json:"purged"`
		}{true, res.Removed})}
	})
}

// --------------------------------------------------- the two fragment arms

// sdWeekdays is WEEKDAYS (sadhana-helpers.ts:149): the FA week starts with
// Saturday; the numbers are the API/storage grammar (Mon=0…Sun=6).
var sdWeekdays = map[string][]struct {
	N    int
	Label string
}{
	"en": {{0, "Mon"}, {1, "Tue"}, {2, "Wed"}, {3, "Thu"}, {4, "Fri"}, {5, "Sat"}, {6, "Sun"}},
	"fa": {{5, "شنبه"}, {6, "یکشنبه"}, {0, "دوشنبه"}, {1, "سه‌شنبه"}, {2, "چهارشنبه"}, {3, "پنج‌شنبه"}, {4, "جمعه"}},
}

// sdLoadTask loads one task row for the fragment renders (ownedTask's SELECT
// * — the full column set the edit form reads).
func (reg *Registry) sdLoadTask(r *http.Request, id string) (sdTask, bool) {
	user, ok := reg.sdUser(r)
	if !ok {
		return sdTask{}, false
	}
	var t sdTask
	err := reg.store.DB().QueryRowContext(r.Context(),
                `SELECT `+sdTaskCols+` FROM sadhana_tasks WHERE id = ? AND user_id = ?`, id, user).
		Scan(scanSdTaskDest(&t)...)
	if err != nil {
		return sdTask{}, false
	}
	return t, true
}

// scanSdTaskDest flattens one sdTask's scan destinations (the shared column
// list's twin for the fragment loaders).
func scanSdTaskDest(t *sdTask) []any {
	return []any{&t.ID, &t.UserID, &t.Quadrant, &t.Title, &t.Emoji, &t.Fuzzy, &t.DueDate, &t.DueTime,
		&t.Done, &t.DeletedAt, &t.Pinned, &t.ClearedAt, &t.Position, &t.Progress, &t.Note, &t.Recurring,
		&t.RecurType, &t.RecurConfig, &t.RecurLast, &t.CreatedAt, &t.UpdatedAt}
}

// serveSdEditForm: GET /api/sadhana/tasks/:id/edit (tasks.ts:70) — the
// inline editor fragment, editFormHtml ported byte-exact (fragments.ts:38-81;
// the byte-parity grammar: empty template conditionals leave their literal
// spaces — RECON §22.3).
func (reg *Registry) serveSdEditForm(w http.ResponseWriter, r *http.Request, id string) {
	task, ok := reg.sdLoadTask(r, id)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteNotFound))
		return
	}
	c, ok := reg.loadSadhanaCtx(r.Context())
	if !ok {
		notFound(w)
		return
	}
	serveHTML(w, zoneHTML(editFormHTML(task, c)))
}

// editFormHTML is editFormHtml (fragments.ts:38-81).
func editFormHTML(task sdTask, c sadhanaCtx) string {
	lang := c.lang
	rt := ""
	if task.RecurType.Valid {
		rt = task.RecurType.String
	}
	// recurOpts: all four options with the selected arm; the select renders
	// its own literal daily line + slice(1) — weekly/ndays/monthly.
	recurOpts := []struct{ V, En, Fa string }{
		{"daily", "Daily", "روزانه"},
		{"weekly", "Weekly (days 0–6, Mon=0)", "هفتگی (روزها ۰–۶، دوشنبه=۰)"},
		{"ndays", "Every N days", "هر N روز"},
		{"monthly", "Monthly", "ماهانه"},
	}
	var opts strings.Builder
	for _, o := range recurOpts[1:] {
		selected := ""
		if rt == o.V {
			selected = "selected"
		}
                // `${task.recur_type === v ? 'selected' : ''}` — the literal space
		// before the interpolation SURVIVES an empty arm (the byte-parity
                // grammar): a non-selected option renders `<option value="weekly" >`.
                opts.WriteString(`<option value="` + o.V + `" ` + selected + `>` + t(lang, o.En, o.Fa) + `</option>`)
	}
	activeDays := map[int]bool{}
	cfg := task.RecurConfig
	for _, part := range strings.Split(cfg, ",") {
		trimmed := strings.TrimSpace(part)
		n := -1
		if trimmed == "" {
			n = 0 // the JS quirk: Number('') === 0 — an empty config part marks day 0
		} else if v, err := strconv.Atoi(trimmed); err == nil {
			n = v
		}
		if n >= 0 && n <= 6 {
			activeDays[n] = true
		}
	}
	var dayBtns strings.Builder
	for _, d := range sdWeekdays[lang] {
		active := ""
		if activeDays[d.N] {
			active = "active"
		}
                dayBtns.WriteString(`<button type="button" class="chip ` + active + `" data-day="` + strconv.Itoa(d.N) + `">` + d.Label + `</button>`)
	}
	fuzzy, dueDate, dueTime := "", "", ""
	if task.Fuzzy.Valid {
		fuzzy = task.Fuzzy.String
	}
	if task.DueDate.Valid {
		dueDate = task.DueDate.String
	}
	if task.DueTime.Valid {
		dueTime = task.DueTime.String
	}
	checked := ""
	if task.Recurring == 1 {
		checked = "checked"
	}
	hiddenVal := "false"
	if task.Recurring == 1 {
		hiddenVal = "true"
	}
	dailySel := ""
	if task.Recurring != 1 || rt == "daily" {
		dailySel = "selected"
	}
	dailyHidden, weeklyHidden, ndaysHidden, monthlyHidden := "", "", "", ""
	if rt != "daily" {
		dailyHidden = "hidden"
	}
	if rt != "weekly" {
		weeklyHidden = "hidden"
	}
	if rt != "ndays" {
		ndaysHidden = "hidden"
	}
	if rt != "monthly" {
		monthlyHidden = "hidden"
	}
	// Number(recur_config) || 7 / || 1: a non-numeric config (the weekly csv)
	// is NaN → the default; a numeric one passes through.
	nVal, mVal := 7, 1
	if n, err := strconv.Atoi(cfg); err == nil && n != 0 {
		nVal, mVal = n, n
	}
        return `<section class="card sadhana-edit">
    <h3>` + t(lang, "Edit task", "ویرایش کار") + `</h3>
    <form hx-patch="/api/sadhana/tasks/` + task.ID + `" hx-target="closest .sadhana-zone" hx-swap="outerHTML" class="column">
      <label>` + t(lang, "Title", "عنوان") + `<input name="title" value="` + esc(task.Title) + `" required maxlength="255"></label>
      <label>` + t(lang, "Emoji", "ایموجی") + `<input name="emoji" value="` + esc(task.Emoji) + `" maxlength="4" data-emoji></label>
      <label>` + t(lang, "Note", "یادداشت") + `<textarea name="note" rows="3">` + esc(task.Note) + `</textarea></label>
      <div class="deadline-fields">
        <span class="field-label">` + t(lang, "Deadline", "مهلت") + `</span>
        ` + datePickerMarkup(lang, c.cal, fuzzy, dueDate, dueTime) + `
      </div>
      <fieldset class="recur-fields" data-recur-config>
        <legend>` + t(lang, "Recurring", "تکرارشونده") + `</legend>
        <label class="row"><input type="checkbox" data-recur-check ` + checked + `> ` + t(lang, "Reopen automatically", "خودکار باز شود") + `</label>
        <input type="hidden" name="recurring" data-recur-hidden value="` + hiddenVal + `">
        <label>` + t(lang, "Type", "نوع") + `
          <select name="recur_type" data-recur-type>
            <option value="daily" ` + dailySel + `>` + t(lang, "Daily", "روزانه") + `</option>
            ` + opts.String() + `
          </select>
        </label>
        <p class="muted small" data-recur-panel="daily" ` + dailyHidden + `>` + t(lang, "Resets every day at midnight.", "هر روز نیمه‌شب باز می‌شود.") + `</p>
        <div class="recur-days row wrap" data-recur-panel="weekly" ` + weeklyHidden + `>` + dayBtns.String() + `</div>
        <label data-recur-panel="ndays" ` + ndaysHidden + `>` + t(lang, "Every", "هر") + ` <input type="number" data-recur-n min="1" max="365" value="` + strconv.Itoa(nVal) + `"> ` + t(lang, "days", "روز") + `</label>
        <label data-recur-panel="monthly" ` + monthlyHidden + `>` + t(lang, "On the", "روز") + ` <input type="number" data-recur-m min="1" max="31" value="` + strconv.Itoa(mVal) + `"> ` + t(lang, "of each month", "هر ماه") + `</label>
        <input type="hidden" name="recur_config" data-recur-value value="` + esc(cfg) + `">
      </fieldset>
      <div class="row">
        <button type="button" class="ghost" hx-get="/api/sadhana" hx-target="closest .sadhana-zone" hx-swap="outerHTML">` + t(lang, "Cancel", "انصراف") + `</button>
        <button type="submit">` + t(lang, "Save", "ذخیره") + `</button>
      </div>
    </form>
  </section>`
}

// serveSdUpdatesJournal: GET /api/sadhana/tasks/:id/updates (notes.ts:103) —
// the legacy journal fragment (always HTML), ported byte-exact.
func (reg *Registry) serveSdUpdatesJournal(w http.ResponseWriter, r *http.Request, id string) {
	task, ok := reg.sdLoadTask(r, id)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteNotFound))
		return
	}
	c, ok := reg.loadSadhanaCtx(r.Context())
	if !ok {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(r.Context(),
                `SELECT id, text, created_at FROM sadhana_updates WHERE task_id = ? ORDER BY created_at`, task.ID)
	if err != nil {
		http.Error(w, "localapi: sadhana updates journal", http.StatusInternalServerError)
		return
	}
	type jrow struct{ id, text, created string }
	var entries []jrow
	for rows.Next() {
		var j jrow
		if err := rows.Scan(&j.id, &j.text, &j.created); err != nil {
			rows.Close()
			http.Error(w, "localapi: sadhana updates journal scan", http.StatusInternalServerError)
			return
		}
		entries = append(entries, j)
	}
	rows.Close()

	var list strings.Builder
	for _, j := range entries {
		// created_at.slice(0, 16).replace('T', ' ') — the string ops, verbatim.
		stamp := j.created
		if len(stamp) > 16 {
			stamp = stamp[:16]
		}
		stamp = strings.Replace(stamp, "T", " ", 1)
                list.WriteString(`<li class="row spread"><div class="column"><span class="muted small">` + esc(stamp) + `</span>` + esc(j.text) + `</div><button type="button" class="ghost danger" hx-delete="/api/sadhana/updates/` + j.id + `" hx-target="closest .sadhana-zone" hx-swap="outerHTML" aria-label="` + t(c.lang, "Delete", "حذف") + `">` + icon("x") + `</button></li>`)
	}
        empty := `<li class="muted">` + t(c.lang, "No updates yet", "هنوز یادداشتی نیست") + `</li>`
	if len(entries) > 0 {
		empty = list.String()
	}
        serveHTML(w, zoneHTML(`<section class="card sadhana-updates">
      <h3>` + tv(c.lang, "Updates — {title}", "یادداشتها — {title}", map[string]string{"title": esc(task.Title)}) + `</h3>
      <ul class="sadhana-updatelist">` + empty + `</ul>
      <form class="row" hx-post="/api/sadhana/tasks/` + task.ID + `/updates" hx-target="closest .sadhana-zone" hx-swap="outerHTML">
        <input name="text" maxlength="500" required placeholder="` + t(c.lang, "Log an update…", "ثبت یادداشت…") + `" autocomplete="off">
        <button class="qa-btn" aria-label="` + t(c.lang, "Add", "افزودن") + `">` + icon("plus") + `</button>
      </form>
      <button type="button" class="ghost" hx-get="/api/sadhana" hx-target="closest .sadhana-zone" hx-swap="outerHTML">` + iconCls("arrow-right", "icon arrow") + ` ` + t(c.lang, "Back", "بازگشت") + `</button>
    </section>`))
}
