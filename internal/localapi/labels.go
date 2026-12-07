package localapi

// labels.go — the S16 labels family (spec §15A row S16): the label library's
// read + create/edit/merge/delete, plus the Lookup wiring for every S16
// write path. The parity sources (hibana-source at the SYNC_REF pin):
//
//      src/routes/tags.ts:79    GET /api/tags (the JSON arm; the HX chips arm
//                              is a settings-page fragment — NOT owned)
//      src/routes/tags.ts:96    POST /api/tags {name 1..50, color?}
//      src/routes/tags.ts:111   PATCH /api/tags/:id {name trim 1..60, color?}
//                              — a rename onto an existing name merges
//      src/routes/tags.ts:171   POST /api/tags/:id/merge {into}
//      src/routes/tags.ts:205   DELETE /api/tags/:id[?force=1]
//                              — used → 409 tag_in_use unless force
//
// The read is the board's labels-manager surface (devboard.js:2996 — the
// JSON arm, no-store); it rides the same ETag grammar as the other reads.

import (
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// serveTagsList: GET /api/tags (JSON arm) — the user's whole label library,
// usage_count DESC then name (the server's ORDER BY, verbatim).
func (reg *Registry) serveTagsList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT t.id, t.user_id, t.name, t.color, t.usage_count, t.created_at
                 FROM tags t WHERE t.user_id = ? ORDER BY t.usage_count DESC, t.name`, user)
	if err != nil {
		http.Error(w, "localapi: tags list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type tagRow struct {
		ID         string `json:"id"`
		UserID     string `json:"user_id"`
		Name       string `json:"name"`
		Color      string `json:"color"`
		UsageCount int64  `json:"usage_count"`
		CreatedAt  string `json:"created_at"`
	}
	tags := []tagRow{}
	for rows.Next() {
		var t tagRow
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.UsageCount, &t.CreatedAt); err != nil {
			http.Error(w, "localapi: tags scan", http.StatusInternalServerError)
			return
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: tags walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"tags":`+writeJSON(tags)+`}`)
}

// serveTagCreate: POST /api/tags {name 1..50, color?} — the server's uuid
// is replaced by the CLIENT id (the S16 contract: the payload rides it, zod
// strips it server-side, and the pull's whole-set replace reconciles).
func (reg *Registry) serveTagCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	// createTagSchema: name min 1 max 50, NO trim (the INSERT trims).
	raw, present := m["name"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var name *string
	if err := jsonUnmarshalPtr(raw, &name); err != nil || name == nil || len(*name) < 1 || len(*name) > 50 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	color := ""
	if raw, present := m["color"]; present {
		var s *string
		if err := jsonUnmarshalPtr(raw, &s); err != nil || s == nil || !hexColorOK(*s) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		color = *s
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	id, code, err := reg.store.CreateTag(r.Context(), user, store.TagCreateBody{Name: *name, Color: color}, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create tag", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(id) + `}`})
	reg.notifyWrite()
}

// serveTagPatch: PATCH /api/tags/:id {name?, color?} — a rename onto an
// existing name doubles as a merge (the response carries merged_into).
func (reg *Registry) serveTagPatch(w http.ResponseWriter, r *http.Request, tagID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var body store.TagPatchBody
	if raw, present := m["name"]; present {
		var s *string
		if err := jsonUnmarshalPtr(raw, &s); err != nil || s == nil {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		n := strings.TrimSpace(*s)
		if n == "" || len(n) > 60 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Name = n
	}
	if raw, present := m["color"]; present {
		var s *string
		if err := jsonUnmarshalPtr(raw, &s); err != nil || s == nil || !hexColorOK(*s) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		body.Color = *s
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchTag(r.Context(), user, tagID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch tag", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if res.MergedInto != "" {
		serveWriteJSON(w, writeOK(`{"ok":true,"merged_into":`+strconv.Quote(res.MergedInto)+`}`))
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveTagMerge: POST /api/tags/:id/merge {into: targetTagId}.
func (reg *Registry) serveTagMerge(w http.ResponseWriter, r *http.Request, tagID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	into, present, ok := reqStringField(m, "into", 64)
	if !ok || !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.MergeTag(r.Context(), user, tagID, into, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: merge tag", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveTagDelete: DELETE /api/tags/:id[?force=1].
func (reg *Registry) serveTagDelete(w http.ResponseWriter, r *http.Request, tagID string) {
	force := r.URL.Query().Get("force") == "1"
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, code, err := reg.store.DeleteTag(r.Context(), user, tagID, force, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete tag", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"removed_from":`+strconv.Itoa(n)+`}`))
	reg.notifyWrite()
}
