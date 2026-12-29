package localapi

// linkdump.go — THE TWIN PORT (WEB-8..WEB-12) — the Link Dump's localapi
// arms (the web's src/routes/linkdump.ts at the pin 00729f56, lane B):
//
//	GET         /api/linkdump         → {links, total} (newest first; the
//	                                   ?limit/?offset page — default 50,
//	                                   cap 100)
//	POST        /api/linkdump         → the capture (the idempotent client
//	                                   id; the domain-shape normalizer is
//	                                   the wall) → {ok, deduped, link}
//	DELETE      /api/linkdump/:id     → one link (hard) → {ok, link}
//	POST        /api/linkdump/clear   → the clear (the whole collection
//	                                   answers back for the Undo) or the
//	                                   clear-UNDO restore arm
//	                                   ({restore:[…]}) → {ok, restored, total}
//
// The walls (the web's own): every URL SHAPE WITH A DOMAIN captures — a
// scheme-less input gets https:// prepended (the owner's WEB-8 #12 law);
// javascript:/data:/file: never match http(s) after the parse and die at
// the 400; the DOMAIN-SHAPE wall rejects "localhost"/"1.2"/"test"; the
// note is trimmed, control-char-free, ≤500 chars, '' → null.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// ldDomainShape is DOMAIN_SHAPE (linkdump.ts:55): real domain labels —
// ≥2 letters, dot-separated, each label alphanumeric/hyphen, the TLD ≥2
// letters. google.com · www.google.com · blog.example.co.uk pass;
// "localhost", "1.2", "test" die.
var ldDomainShape = regexp.MustCompile(`(?i)^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.[a-z]{2,}$`)

// ldSchemeRe is the scheme-presence probe (the normalizer's first branch:
// no `scheme:` prefix → https:// is prepended before the parse).
var ldSchemeRe = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)

// ldControlChars strips the control-character band (cleanNote's replace
// class: \u0000-\u001f + \u007f → space).
var ldControlChars = regexp.MustCompile("[\x00-\x1f\x7f]")

// ldNormalizeCaptureURL is normalizeCaptureUrl (linkdump.ts:65): EVERY
// url shape with a domain captures — scheme-less gets https:// prepended,
// the parse gates the scheme to http/https, the domain shape is required,
// and the rest of the URL rides byte-for-byte as pasted (the VERBATIM law
// — only the scheme is ever prepended). Returns the normalized string or
// "" (the caller's 400).
func ldNormalizeCaptureURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" || len(u) > 2000 {
		return ""
	}
	if !ldSchemeRe.MatchString(u) {
		u = "https://" + u // scheme-less → the web
	}
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	if p.Scheme != "http" && p.Scheme != "https" {
		return "" // javascript:/data:/file: — never after the scheme gate
	}
	host := p.Hostname()
	if host == "" || !ldDomainShape.MatchString(host) {
		return "" // no domain, no capture (the owner's #12 wall)
	}
	return u
}

// ldDomainOf is domainOf (linkdump.ts:139): the hostname, lowercased,
// credentials stripped by the parse itself — ” on any parse failure.
func ldDomainOf(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return strings.ToLower(p.Hostname())
}

// ldCleanNote is cleanNote (linkdump.ts:81): control chars → space,
// trimmed, capped at 500 UTF-16 units (JS slice's own unit), ” → nil.
func ldCleanNote(raw *string) *string {
	if raw == nil {
		return nil
	}
	n := strings.TrimSpace(ldControlChars.ReplaceAllString(*raw, " "))
	if store.JSUtf16Len(n) > 500 {
		n = jsSlice16(n, 500)
	}
	if n == "" {
		return nil
	}
	return &n
}

// jsSlice16 truncates at a UTF-16 code-unit boundary (String.slice's own
// unit — an astral pair never splits mid-pair on the wire's engines; a
// boundary landing inside a pair drops the whole pair here, the honest
// approximation of the orphaned-surrogate the web never produces).
func jsSlice16(s string, units int) string {
	n := 0
	for i, r := range s {
		w := 2
		if r < 0x10000 {
			w = 1
		}
		if n+w > units {
			return s[:i]
		}
		n += w
	}
	return s
}

// lookupLinkDump owns the family's four arms. The clear route registers
// BEFORE the /:id delete (the web's own route order — /clear can never be
// an :id).
func (reg *Registry) lookupLinkDump(r *http.Request, path string) (http.Handler, bool) {
	if !strings.HasPrefix(path, "/api/linkdump") {
		return nil, false
	}
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // cold mirror — Lane C owns
	}
	switch {
	case path == "/api/linkdump" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveLinkDumpList), true
	case path == "/api/linkdump" && r.Method == http.MethodPost:
		return http.HandlerFunc(reg.serveLinkDumpCapture), true
	case path == "/api/linkdump/clear" && r.Method == http.MethodPost:
		return http.HandlerFunc(reg.serveLinkDumpClear), true
	case strings.HasPrefix(path, "/api/linkdump/") && r.Method == http.MethodDelete:
		id := strings.TrimPrefix(path, "/api/linkdump/")
		if id == "" || strings.Contains(id, "/") || !uuidOK(id) {
			return nil, false // the route's own uuid wall answers nothing else
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reg.serveLinkDumpDelete(w, r, id)
		}), true
	}
	return nil, false
}

// serveLinkDumpList is GET / (linkdump.ts:159): the page + the true total.
func (reg *Registry) serveLinkDumpList(w http.ResponseWriter, r *http.Request) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	// listQuerySchema: limit 1..100 default 50, offset 0..100000 default 0
	// (coerced ints, hard bounds — a hostile limit can't ask for the whole
	// table in one page).
	limit, offset := 50, 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		limit = n
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 100000 {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		offset = n
	}
	rows, total, err := reg.store.LinkDumpList(r.Context(), user, limit, offset)
	if err != nil {
		http.Error(w, "localapi: linkdump list", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	b.WriteString(`{"links":`)
	if len(rows) == 0 {
		b.WriteString("[]")
	} else {
		b.WriteString("[")
		for i := range rows {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(linkDumpRowJSON(&rows[i]))
		}
		b.WriteString("]")
	}
	b.WriteString(`,"total":` + strconv.Itoa(total) + `}`)
	serveJSONNoETag(w, b.String())
}

// ldCaptureBody is captureSchema's parsed form (the fields the capture
// arm reads).
type ldCaptureBody struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	Note      *string `json:"note"`
	CreatedAt string  `json:"created_at"`
}

// serveLinkDumpCapture is POST / (linkdump.ts:215): the normalizer wall →
// the idempotent capture. A capture whose id already exists answers the
// existing row (deduped) — the Undo re-capture + the offline replay both
// ride this; a NEW row lands locally + the create op queues.
func (reg *Registry) serveLinkDumpCapture(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(raw) > maxWriteBody || len(raw) == 0 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	var body ldCaptureBody
	if err := json.Unmarshal(raw, &body); err != nil || body.URL == "" || store.JSUtf16Len(body.URL) > 2000 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	if body.ID != "" && !uuidOK(body.ID) {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	if body.CreatedAt != "" && (!qnISODateTime(body.CreatedAt) || !qnJSDateOK(body.CreatedAt)) {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	if body.Note != nil && store.JSUtf16Len(*body.Note) > 600 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	norm := ldNormalizeCaptureURL(body.URL)
	if norm == "" {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	note := ldCleanNote(body.Note)
	res, err := reg.store.CaptureLinkDump(r.Context(), user, body.ID, norm,
		ldDomainOf(norm), note, body.CreatedAt, sdNow(), string(raw))
	if err != nil {
		http.Error(w, "localapi: linkdump capture", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		// The id_conflict class's local arm (a foreign row's id in the
		// mirror) — the wire's 409 shape.
		errJSON(w, http.StatusConflict, "id_conflict")
		return
	}
	reg.notifyWrite()
	var b strings.Builder
	b.WriteString(`{"ok":true,"deduped":` + boolJSON(res.Deduped))
	b.WriteString(`,"link":` + linkDumpRowJSON(res.Row) + `}`)
	serveWriteJSON(w, writeResult{http.StatusOK, b.String()})
}

// serveLinkDumpDelete is DELETE /:id (linkdump.ts:224): the ownership
// WHERE is the guard (a foreign/absent row answers the 404), the row
// drops locally + the delete op queues.
func (reg *Registry) serveLinkDumpDelete(w http.ResponseWriter, r *http.Request, id string) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	row, err := reg.store.DeleteLinkDump(r.Context(), user, id, sdNow())
	if err != nil {
		http.Error(w, "localapi: linkdump delete", http.StatusInternalServerError)
		return
	}
	if row == nil {
		errJSON(w, http.StatusNotFound, "not_found")
		return
	}
	reg.notifyWrite()
	var b strings.Builder
	b.WriteString(`{"ok":true,"link":` + linkDumpRowJSON(row) + `}`)
	serveWriteJSON(w, writeResult{http.StatusOK, b.String()})
}

// serveLinkDumpClear is POST /clear (linkdump.ts:237): the clear arm (the
// whole visible collection answers back — the Undo's own body) or the
// restore arm ({restore:[…]} — every row its own id + created_at, the
// exact identity + ordering law).
func (reg *Registry) serveLinkDumpClear(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(raw) > maxWriteBody || len(raw) == 0 {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	var body struct {
		Restore *[]ldRestoreBody `json:"restore"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	if body.Restore != nil && len(*body.Restore) > 0 {
		entries := make([]store.LinkDumpRestoreEntry, 0, len(*body.Restore))
		for _, e := range *body.Restore {
			if e.ID == "" || !uuidOK(e.ID) || e.URL == "" || store.JSUtf16Len(e.URL) > 2000 {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			if e.Note != nil && store.JSUtf16Len(*e.Note) > 600 {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			if !qnISODateTime(e.CreatedAt) || !qnJSDateOK(e.CreatedAt) {
				errJSON(w, http.StatusBadRequest, "invalid_input")
				return
			}
			// The restore rides the SAME normalizer — a bare domain
			// re-captures exactly like a fresh paste; an entry that could
			// never re-validate dies quietly (the rest of the collection
			// still restores — the web's own continue arm).
			norm := ldNormalizeCaptureURL(e.URL)
			if norm == "" {
				continue
			}
			entries = append(entries, store.LinkDumpRestoreEntry{
				ID: e.ID, URL: e.URL, Domain: ldDomainOf(norm),
				Note: ldCleanNote(e.Note), CreatedAt: e.CreatedAt,
			})
		}
		res, err := reg.store.ClearLinkDump(r.Context(), user, entries, sdNow())
		if err != nil {
			http.Error(w, "localapi: linkdump restore", http.StatusInternalServerError)
			return
		}
		reg.notifyWrite()
		serveWriteJSON(w, writeResult{http.StatusOK,
			`{"ok":true,"restored":` + strconv.Itoa(res.Restored) + `,"total":` + strconv.Itoa(res.Total) + `}`})
		return
	}
	if body.Restore != nil && len(*body.Restore) == 0 {
		// clearSchema's restore is optional; an explicit [] is the empty
		// restore — the wire answers restored:0 (the route's own shape).
		res, err := reg.store.ClearLinkDump(r.Context(), user, []store.LinkDumpRestoreEntry{}, sdNow())
		if err != nil {
			http.Error(w, "localapi: linkdump restore", http.StatusInternalServerError)
			return
		}
		reg.notifyWrite()
		serveWriteJSON(w, writeResult{http.StatusOK,
			`{"ok":true,"restored":0,"total":` + strconv.Itoa(res.Total) + `}`})
		return
	}
	res, err := reg.store.ClearLinkDump(r.Context(), user, nil, sdNow())
	if err != nil {
		http.Error(w, "localapi: linkdump clear", http.StatusInternalServerError)
		return
	}
	reg.notifyWrite()
	var b strings.Builder
	b.WriteString(`{"ok":true,"cleared":` + strconv.Itoa(res.Cleared) + `,"links":[`)
	for i := range res.Links {
		if i > 0 {
			b.WriteString(",")
		}
		l := res.Links[i]
		note := "null"
		if l.Note != nil {
			note = mustJSONStr(*l.Note)
		}
		b.WriteString(`{"id":` + mustJSONStr(l.ID) + `,"url":` + mustJSONStr(l.URL) +
			`,"note":` + note + `,"created_at":` + mustJSONStr(l.CreatedAt) + `}`)
	}
	b.WriteString(`]}`)
	serveWriteJSON(w, writeResult{http.StatusOK, b.String()})
}

// ldRestoreBody is one clearSchema restore member.
type ldRestoreBody struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	Note      *string `json:"note"`
	CreatedAt string  `json:"created_at"`
}

// linkDumpRowJSON renders one link_dumps row (SELECT *'s own field order —
// the wire's c.json literal).
func linkDumpRowJSON(l *store.LinkDumpRow) string {
	title, favicon, thumb, note := "null", "null", "null", "null"
	if l.Title != nil {
		title = mustJSONStr(*l.Title)
	}
	if l.FaviconURL != nil {
		favicon = mustJSONStr(*l.FaviconURL)
	}
	if l.ThumbURL != nil {
		thumb = mustJSONStr(*l.ThumbURL)
	}
	if l.Note != nil {
		note = mustJSONStr(*l.Note)
	}
	// The wire's row JSON rides the TABLE's column order (SELECT *'s own —
	// the 0082 DDL + the 0084 ALTER's note column lands LAST).
	return `{"id":` + mustJSONStr(l.ID) +
		`,"user_id":` + mustJSONStr(l.UserID) +
		`,"url":` + mustJSONStr(l.URL) +
		`,"domain":` + mustJSONStr(l.Domain) +
		`,"title":` + title +
		`,"favicon_url":` + favicon +
		`,"thumb_url":` + thumb +
		`,"meta_status":` + mustJSONStr(l.MetaStatus) +
		`,"created_at":` + mustJSONStr(l.CreatedAt) +
		`,"updated_at":` + mustJSONStr(l.UpdatedAt) +
		`,"note":` + note + `}`
}
