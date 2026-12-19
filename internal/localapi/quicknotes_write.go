package localapi

// quicknotes_write.go — the S22 quick-notes WRITE endpoints (spec §15A row
// S22, §8.3, §9.2): the note/list lifecycle, the checklist items, the
// reorder, the move and the trash, answered LOCALLY — validate with the
// server's own zod grammars (ported field-for-field), apply to the mirror +
// enqueue through the store's write cores (ONE transaction), return the
// web-shaped response.
//
// THE HTMX-VS-JSON DECISION (the S22 twin of decision 83): the quick-notes
// WIDGET (the #notebook card — the composer's htmx.ajax POSTs, the inline
// card editors' hx-patch, the color dots, the item toggles) is the ONLINE
// dashboard/whiteboard's surface — the app.js-owned chrome the island pages
// strip; the DIRECT-fetch arms (the FAB quick-note modal, the reader-modal
// save, the delete/done/move/restore toasts, the sticky-view reorder, the
// archive dialog's reads) speak JSON. The local API therefore owns the JSON
// arms; every HX-Request variant rides Lane C per the S15/S19/S20 law —
// EXCEPT DELETE /api/notes/:id, whose route has NO isHtmx branch (always
// c.json): it is owned regardless of the header (the sample's own pin).
//
// Path grammar (the first battery run's find, fixed): the bare POST is
// checked FIRST (it carries no /:id and no sub-path); then the whole-set
// families (/reorder, /list/…); then the SUB-VERB posts (/:id/move +
// /:id/restore — they carry a slash, so the bare-id guard must not swallow
// them); then the bare-id PATCH/DELETE.

import (
	"net/http"
	"strings"

	"hibana/desktop/internal/store"
)

// ---------------------------------------------------------------- the lookup

// lookupQuickNotesWrites owns the S22 write surface: every JSON write arm on
// a WARM mirror (the cold-start passthrough law), never for an htmx arm —
// except the DELETE (no isHtmx branch on the route).
func (reg *Registry) lookupQuickNotesWrites(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	htmx := r.Header.Get("HX-Request") != ""
	owned := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}

	// The bare POST (the create) — checked FIRST: it carries no /:id and no
	// sub-path, so the prefix guard below must not swallow it.
	if path == "/api/notes" && r.Method == http.MethodPost {
		if !warm || htmx {
			return nil, false
		}
		return owned(reg.serveQnCreate)
	}
	// The whole-set + sub-route families (BEFORE /:id — the registration law).
	if path == "/api/notes/reorder" && r.Method == http.MethodPost {
		if !warm || htmx {
			return nil, false
		}
		return owned(reg.serveQnReorder)
	}
	if strings.HasPrefix(path, "/api/notes/list/") {
		rest := strings.TrimPrefix(path, "/api/notes/list/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false // a malformed shape rides the server
		}
		if !warm || htmx {
			return nil, false
		}
		switch r.Method {
		case http.MethodPost: // add items to the note's content JSON
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnItemAdd(w, r, rest) })
		case http.MethodPatch: // toggle an item (the ITEM id rides the path)
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnItemToggle(w, r, rest) })
		case http.MethodDelete: // remove an item (the ITEM id rides the path)
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnItemRemove(w, r, rest) })
		}
		return nil, false
	}
	if !strings.HasPrefix(path, "/api/notes/") {
		return nil, false
	}
	rest := strings.TrimPrefix(path, "/api/notes/")
	// The sub-verb posts FIRST (rest = "<id>/move" carries a slash — the
	// bare-id guard below must not swallow them).
	if r.Method == http.MethodPost {
		if id, ok := pathLeaf(rest, "move"); ok {
			if !warm || htmx {
				return nil, false
			}
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnMove(w, r, id) })
		}
		if id, ok := pathLeaf(rest, "restore"); ok {
			if !warm || htmx {
				return nil, false
			}
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnRestore(w, r, id) })
		}
		return nil, false
	}
	// The bare-id arms (PATCH + DELETE — no slash).
	if rest == "" || strings.Contains(rest, "/") {
		return nil, false
	}
	switch r.Method {
	case http.MethodPatch:
		if !warm || htmx {
			return nil, false
		}
		return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnPatch(w, r, rest) })
	case http.MethodDelete:
		// NO isHtmx branch on the route — always the JSON arm.
		if !warm {
			return nil, false
		}
		return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveQnDelete(w, r, rest) })
	}
	return nil, false
}

// ---------------------------------------------------------------- the frame

// qnRun runs one quick-notes core through the standard frame (the sdRun
// twin): user resolve, the core, the code arm, the notify, the write.
func (reg *Registry) qnRun(w http.ResponseWriter, r *http.Request,
	fn func(user, now string) (store.SdWriteResult, error), shape func(res store.SdWriteResult) sdWriteResult) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	now := sdNow()
	res, err := fn(user, now)
	if err != nil {
		http.Error(w, "localapi: quick notes write", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	reg.notifyWrite()
	out := shape(res)
	if out.status == 0 {
		out.status = http.StatusOK
	}
	serveWriteJSON(w, writeResult{out.status, out.body})
}

// --------------------------------------------------------- the zod grammar ports

var qnColors = map[string]bool{"yellow": true, "green": true, "pink": true, "blue": true}
var qnKinds = map[string]bool{"note": true, "list": true}

// qnStrictBool reads zod's plain z.boolean(): ONLY the JSON true/false.
func qnStrictBool(raw jsonRaw, present bool) (val bool, ok bool) {
	if !present {
		return false, true
	}
	var b *bool
	if err := sdUnmarshal(raw, &b); err == nil && b != nil {
		return *b, true
	}
	return false, false
}

// parseQnCreate is createNoteSchema (quicknotes-helpers.ts:42): kind defaults
// 'note', content defaults ”, sticky defaults false; note_date is the
// nullable optional; the id is the optional client-chosen uuid.
func parseQnCreate(m map[string]jsonRaw) (store.QnCreateInput, bool) {
	var in store.QnCreateInput
	in.Kind = "note" // z.enum(['note','list']).default('note')
	if raw, present := m["kind"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !qnKinds[*s] {
			return in, false
		}
		in.Kind = *s
	}
	if raw, present := m["id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return in, false
		}
		in.ID = *s
	}
	if raw, present := m["title"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 120 {
			return in, false
		}
		in.Title = *s
	}
	in.Content = "" // z.string().max(20000).optional().default('')
	if raw, present := m["content"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 20000 {
			return in, false
		}
		in.Content = *s
	}
	if raw, present := m["project_id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return in, false
		}
		in.ProjectID = s
	}
	if raw, present := m["color"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !qnColors[*s] {
			return in, false
		}
		in.Color = s
	}
	if raw, present := m["note_date"]; present {
		// the nullable optional: null (s == nil — the core stores NULL
		// either way, exactly like the server's `?? null`) or the
		// /^\d{4}-\d{2}-\d{2}$/ date.
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if !sdIsoDate(*s) {
				return in, false
			}
			in.NoteDate = s
		}
	}
	if raw, present := m["sticky"]; present {
		b, ok := qnStrictBool(raw, true)
		if !ok {
			return in, false
		}
		in.Sticky = b
	}
	return in, true
}

// parseQnPatch is patchNoteSchema (quicknotes-helpers.ts:54): every field
// optional; project_id + note_date nullable (null = the clear/detach arm);
// title/content/color NEVER null (a JSON null FAILS the parse exactly like
// zod).
func parseQnPatch(m map[string]jsonRaw) (store.QnPatchInput, bool) {
	var in store.QnPatchInput
	// readStr reads a plain optional string (title/content — NEVER
	// nullable): JSON null FAILS the parse (a nil *string is the null arm;
	// the empty string is a valid value).
	readStr := func(key string, max int) (store.OptField, bool) {
		raw, present := m[key]
		if !present {
			return store.OptField{}, true
		}
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil {
			return store.OptField{}, false
		}
		if max > 0 && store.JSUtf16Len(*s) > max {
			return store.OptField{}, false
		}
		return store.OptField{Present: true, Value: *s}, true
	}
	var ok bool
	if in.Title, ok = readStr("title", 120); !ok {
		return in, false
	}
	if in.Content, ok = readStr("content", 20000); !ok {
		return in, false
	}
	// project_id: uuid | null (null = the detach arm). M35 (the web's M34
	// find, mirrored): htmx hx-vals='{"project_id":null}' form-encodes JSON
	// null as the LITERAL STRING 'null' (and an empty form value arrives as
	// '') — patchNoteSchema's z.preprocess bridges both to real null at the
	// schema level (the JSON path's real null + the uuid path untouched); the
	// desktop's own qnReadBody form arm marshals the same strings, so the
	// parse bridges them here, exactly the web's preprocess shape (the
	// detach arm answered 400 offline through the same bridge class the web
	// recorded — quicknotes_write.go is the desktop's own parse twin).
	if raw, present := m["project_id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s == nil || *s == "null" || *s == "" {
			in.ProjectID = store.OptField{Present: true, IsNull: true}
		} else if uuidOK(*s) {
			in.ProjectID = store.OptField{Present: true, Value: *s}
		} else {
			return in, false
		}
	}
	// color: the palette enum (never null).
	if raw, present := m["color"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !qnColors[*s] {
			return in, false
		}
		in.Color = store.OptField{Present: true, Value: *s}
	}
	// note_date: the ISO date | null (null = the clear arm).
	if raw, present := m["note_date"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s == nil {
			in.NoteDate = store.OptField{Present: true, IsNull: true}
		} else if sdIsoDate(*s) {
			in.NoteDate = store.OptField{Present: true, Value: *s}
		} else {
			return in, false
		}
	}
	if raw, present := m["sticky"]; present {
		b, ok := qnStrictBool(raw, true)
		if !ok {
			return in, false
		}
		in.Sticky = store.OptBool{Present: true, Value: b}
	}
	if raw, present := m["done"]; present {
		b, ok := qnStrictBool(raw, true)
		if !ok {
			return in, false
		}
		in.Done = store.OptBool{Present: true, Value: b}
	}
	return in, true
}

// parseQnToggleDone is toggleItemSchema (quicknotes-helpers.ts:67): the
// preprocess converts STRINGS through Number(); the union then accepts
// exactly 0 or 1 — so {done: 0|1|'0'|'1'} pass, true/false/null and every
// other string fail.
func parseQnToggleDone(m map[string]jsonRaw) (bool, bool) {
	raw, present := m["done"]
	if !present {
		return false, false
	}
	var f *float64
	if err := sdUnmarshal(raw, &f); err == nil && f != nil {
		if *f == 0 || *f == 1 {
			return *f == 1, true
		}
		return false, false
	}
	var s *string
	if err := sdUnmarshal(raw, &s); err == nil && s != nil {
		switch *s {
		case "0":
			return false, true
		case "1":
			return true, true
		}
	}
	return false, false
}

// ---------------------------------------------------------------- the handlers

// serveQnCreate: POST /api/notes (quicknotes.ts:171, JSON arm) — 201
// {ok:true,id}; the replay answers 200 with the SAME body.
func (reg *Registry) serveQnCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	in, ok := parseQnCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.CreateQuickNote(r.Context(), user, in, mintClientID, now)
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

// serveQnPatch: PATCH /api/notes/:id (quicknotes.ts:210, JSON arm) —
// {ok:true}; the project arm answers project_not_found, the rest not_found.
func (reg *Registry) serveQnPatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	in, ok := parseQnPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.PatchQuickNote(r.Context(), user, id, in, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveQnDelete: DELETE /api/notes/:id (quicknotes.ts:347) — ALWAYS the JSON
// arm ({ok:true,id,soft:true} — the route has no isHtmx branch).
func (reg *Registry) serveQnDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.DeleteQuickNote(r.Context(), user, id, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
			OK   bool   `json:"ok"`
			ID   string `json:"id"`
			Soft bool   `json:"soft"`
		}{true, res.ID, true})}
	})
}

// serveQnRestore: POST /api/notes/:id/restore (quicknotes.ts:406, JSON arm).
func (reg *Registry) serveQnRestore(w http.ResponseWriter, r *http.Request, id string) {
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.RestoreQuickNote(r.Context(), user, id, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveQnReorder: POST /api/notes/reorder (quicknotes.ts:421, JSON arm).
func (reg *Registry) serveQnReorder(w http.ResponseWriter, r *http.Request) {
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
	var ids []string
	if err := sdUnmarshal(raw, &ids); err != nil || ids == nil || len(ids) > 200 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	for _, id := range ids {
		if !uuidOK(id) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.ReorderQuickNotes(r.Context(), user, ids, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveQnMove: POST /api/notes/:id/move (quicknotes.ts:366, JSON arm) —
// {ok:true,id,target}.
func (reg *Registry) serveQnMove(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var target string
	if raw, present := m["target"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || (*s != "idea" && *s != "todo") {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		target = *s
	} else {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.MoveQuickNote(r.Context(), user, id, target, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, writeJSON(struct {
			OK     bool   `json:"ok"`
			ID     string `json:"id"`
			Target string `json:"target"`
		}{true, res.ID, target})}
	})
}

// serveQnItemAdd: POST /api/notes/list/:id (quicknotes.ts:265, JSON arm).
func (reg *Registry) serveQnItemAdd(w http.ResponseWriter, r *http.Request, noteID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var text string
	if raw, present := m["text"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || len(*s) < 1 || store.JSUtf16Len(*s) > 20000 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		text = *s
	} else {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.AddQuickNoteItem(r.Context(), user, noteID, text, mintClientID, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveQnItemToggle: PATCH /api/notes/list/:itemId (quicknotes.ts:293, JSON
// arm) — the ITEM id rides the path.
func (reg *Registry) serveQnItemToggle(w http.ResponseWriter, r *http.Request, itemID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	done, ok := parseQnToggleDone(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.ToggleQuickNoteItem(r.Context(), user, itemID, done, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}

// serveQnItemRemove: DELETE /api/notes/list/:itemId (quicknotes.ts:320,
// JSON arm).
func (reg *Registry) serveQnItemRemove(w http.ResponseWriter, r *http.Request, itemID string) {
	reg.qnRun(w, r, func(user, now string) (store.SdWriteResult, error) {
		return reg.store.RemoveQuickNoteItem(r.Context(), user, itemID, now)
	}, func(res store.SdWriteResult) sdWriteResult {
		return sdWriteResult{http.StatusOK, sdOKBody()}
	})
}
