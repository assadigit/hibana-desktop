package localapi

// labels.go — the S16 labels family (spec §15A row S16): the label library's
// read + create/edit/merge/delete, plus the Lookup wiring for every S16
// write path. The parity sources (hibana-source at the SYNC_REF pin):
//
//      src/routes/tags.ts:79    GET /api/tags (the JSON arm; the HX chips arm
//                              was a settings-page fragment — NOT owned
//                              until M25c: the D-06 settings family's page
//                              half OWNS the chips arm now — the S16 round's
//                              own recorded gap closes)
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
	"context"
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
	if r.Header.Get("HX-Request") != "" {
		// M25c (tags.ts:90-98): the HX chips arm — the settings page's #taglist
		// swap. The S43 law rides verbatim: Vary separates the JSON + HTML
		// arms on the ONE url so no cache ever cross-serves them (the exact
		// bug class this route closed on the wire).
		w.Header().Set("Vary", "HX-Request")
		serveHTML(w, reg.chipsHTML(ctx, user))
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

// ---- THE M25c CHIPS FRAGMENT ARM (the settings page's #taglist family) ------------

// chipsHTML is tags.ts:79's chipsHtml port, byte-exact: the chip row the
// settings page swaps into #taglist (hx-swap="innerHTML"). Every chip carries
// the delete affordance — a USED one rides hx-confirm (the count baked into
// the message server-side, Latin digits in BOTH locales exactly as the wire's
// own template interpolates them) and sends ?force=1 so the endpoint cascades
// the unlink; an unused one deletes outright. The trailing muted line is the
// wire's own EN/FA pair (trFor's lang resolves it — the me cache's own rule).
func (reg *Registry) chipsHTML(ctx context.Context, user string) string {
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT t.id, t.name, t.color, t.usage_count FROM tags t WHERE t.user_id = ? ORDER BY t.usage_count DESC, t.name`, user)
	if err != nil {
		return ""
	}
	defer rows.Close()
	type chipRow struct {
		ID         string
		Name       string
		Color      string
		UsageCount int64
	}
	tags := []chipRow{}
	for rows.Next() {
		var tg chipRow
		if err := rows.Scan(&tg.ID, &tg.Name, &tg.Color, &tg.UsageCount); err != nil {
			return ""
		}
		tags = append(tags, tg)
	}
	if err := rows.Err(); err != nil {
		return ""
	}
	lang := reg.meLang(ctx)
	var b strings.Builder
	for _, tag := range tags {
		var deleteBtn string
		if tag.UsageCount > 0 {
			deleteBtn = ` <button class="ghost danger" hx-confirm="` + esc(t(lang,
				`Delete "`+tag.Name+`"? It is used by `+strconv.FormatInt(tag.UsageCount, 10)+` tasks — it will be removed from those tasks.`,
				`«`+tag.Name+`» حذف شود؟ در `+strconv.FormatInt(tag.UsageCount, 10)+` کار استفاده شده و از همان کارها هم حذف خواهد شد.`)) +
				`" hx-delete="/api/tags/` + tag.ID + `?force=1" hx-target="#taglist" hx-swap="innerHTML">` + icon("x") + `</button>`
		} else {
			deleteBtn = ` <button class="ghost danger" hx-delete="/api/tags/` + tag.ID + `" hx-target="#taglist" hx-swap="innerHTML">` + icon("x") + `</button>`
		}
		b.WriteString(`<span class="chip" style="background:` + tag.Color + `33"><span style="color:` + tag.Color + `">●</span> ` + esc(tag.Name) + ` · ` + strconv.FormatInt(tag.UsageCount, 10) + deleteBtn + `</span>`)
	}
	b.WriteString(`<div class="muted small">` + t(lang,
		`Rename/merge for tags lives on the board (Labels). Deleting a used label also removes it from its tasks.`,
		`تغییر نام و ادغام برچسب‌ها در برد (برچسب‌ها) انجام می‌شود. حذف برچسبِ در حال استفاده، آن را از کارهایش هم حذف می‌کند.`) + `</div>`)
	return b.String()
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
	if r.Header.Get("HX-Request") != "" {
		// M25c (tags.ts:231-240): HX requests get the refreshed chip row back
		// (the settings page's hx-target="#taglist" swap) — the S43 Vary law
		// rides here too.
		w.Header().Set("Vary", "HX-Request")
		serveHTML(w, reg.chipsHTML(r.Context(), user))
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"removed_from":`+strconv.Itoa(n)+`}`))
	reg.notifyWrite()
}
