package localapi

// sparks_write.go — the S24 spark-folder WRITE handlers (spec §15A row S24):
// the folder family's Lane B arms. The SPARK-ROW writes (create/patch/
// delete/restore) already ride the S17 cores through lookupRest — unchanged.
// The zod grammars are the server's own (sparkFolderSchema + the route-level
// whole-tile pair validation), ported field-for-field: name 1..50 trimmed,
// icon a nullish emoji token, the pair WHOLE or not at all (invalid_pair
// otherwise — the curated 16, sparkIsValidCatPair).
import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"hibana/desktop/internal/store"
)

// emojiTokenOK is EMOJI_TOKEN_RE (schemas.ts): 1-8 atoms from the pictographic
// + component sets. Go's RE2 lacks \p{Extended_Pictographic}, so the class is
// expressed as the code-point ranges the picker corpus covers (the emoji
// pictographic blocks + the regional indicators + the skin tones + the tag
// chars + ZWJ + VS16) — the same atoms, the same 1-8 bound.
func emojiTokenOK(s string) bool {
	n := 0
	for _, r := range s {
		switch {
		case r == 0x200D || r == 0xFE0F:
		case r >= 0x1F1E6 && r <= 0x1F1FF:
		case r >= 0x1F3FB && r <= 0x1F3FF:
		case r >= 0xE0020 && r <= 0xE007F:
		case r >= 0x1F000 && r <= 0x1FAFF:
		case r >= 0x2600 && r <= 0x27BF:
		case r >= 0x2B00 && r <= 0x2BFF:
		case r >= 0x1F900 && r <= 0x1F9FF:
		default:
			return false
		}
		n++
	}
	return n >= 1 && n <= 8
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// sfRawString decodes a RawMessage field as a present string.
func sfRawString(v json.RawMessage) (string, bool) {
	if v == nil {
		return "", false
	}
	var s string
	if err := json.Unmarshal(v, &s); err != nil {
		return "", false
	}
	return s, true
}

// sfRawNull answers whether the field is present as JSON null.
func sfRawNull(v json.RawMessage) bool {
	return v != nil && string(v) == "null"
}

// sfBody is the parsed POST/PATCH body (sparkFolderSchema).
type sfBody struct {
	Name        string
	Icon        *string
	IconPresent bool
	Fill        *string
	Ink         *string
	PairGiven   bool
}

// sfParseBody validates the body (sparkFolderSchema + the route's pair rules).
func sfParseBody(m map[string]json.RawMessage) (sfBody, bool) {
	var b sfBody
	name, ok := sfRawString(m["name"])
	if !ok {
		return b, false
	}
	name = strings.TrimSpace(name)
	if store.JSUtf16Len(name) < 1 || store.JSUtf16Len(name) > 50 {
		return b, false
	}
	b.Name = name
	if v := m["icon"]; v != nil {
		b.IconPresent = true
		if !sfRawNull(v) {
			s, isS := sfRawString(v)
			if !isS {
				return b, false
			}
			s = strings.TrimSpace(s)
			if store.JSUtf16Len(s) > 16 || !emojiTokenOK(s) {
				return b, false
			}
			b.Icon = &s
		}
	}
	fv, tv := m["color_fill"], m["color_text"]
	if fv != nil || tv != nil {
		b.PairGiven = true
		var fill, ink string
		if !sfRawNull(fv) {
			f, isF := sfRawString(fv)
			if !isF || !hexColorRe.MatchString(f) {
				return b, false
			}
			fill = f
		}
		if !sfRawNull(tv) {
			i2, isI := sfRawString(tv)
			if !isI || !hexColorRe.MatchString(i2) {
				return b, false
			}
			ink = i2
		}
		if (fill == "") != (ink == "") {
			return b, false // half a pair — invalid_pair
		}
		if fill != "" && ink != "" {
			if !sparkIsValidCatPair(fill, ink) {
				return b, false // not a curated tile
			}
			b.Fill, b.Ink = &fill, &ink
		}
	}
	return b, true
}

// lookupSparksWrites owns the S24 write surface (the spark-folder family).
func (reg *Registry) lookupSparksWrites(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if r.Header.Get("HX-Request") != "" {
		return nil, false
	}
	if path == "/api/projects/sparks/folders" && r.Method == http.MethodPost {
		if !warm {
			return nil, false
		}
		return http.HandlerFunc(reg.sfServeCreate), true
	}
	if strings.HasPrefix(path, "/api/projects/sparks/folders/") {
		rest := strings.TrimPrefix(path, "/api/projects/sparks/folders/")
		// The BANNER suffix arm FIRST (decision 72's order law).
		if strings.HasSuffix(rest, "/banner") {
			id := strings.TrimSuffix(rest, "/banner")
			if id == "" || strings.Contains(id, "/") || !warm {
				return nil, false
			}
			if r.Method == http.MethodDelete {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.sfServeBannerDelete(w, r, id) }), true
			}
			// PUT (the banner BYTES) + GET (the banner file) fall through to
			// the S25 media lane's own arm — the fall-through law (a decline
			// is never a final answer).
			return nil, false
		}
		if rest == "" || strings.Contains(rest, "/") || !warm {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.sfServePatch(w, r, rest) }), true
		case http.MethodDelete:
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.sfServeDelete(w, r, rest) }), true
		}
	}
	return nil, false
}

// sfFolderJSON renders {folder:{id,name,icon,n}} for the create/replay bodies.
func sfFolderJSON(id, name string, icon *string, n int) string {
	iconJSON := "null"
	if icon != nil {
		iconJSON = quoteJSON(*icon)
	}
	return `{"folder":{"id":` + quoteJSON(id) + `,"name":` + quoteJSON(name) + `,"icon":` + iconJSON + `,"n":` + formatInt(int64(n)) + `}}`
}

// sfServeCreate — POST /api/projects/sparks/folders (index.ts:561).
func (reg *Registry) sfServeCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := sfParseBody(m)
	if !ok {
		fv, tv := m["color_fill"], m["color_text"]
		if fv != nil || tv != nil {
			serveWriteJSON(w, writeResult{http.StatusBadRequest, `{"error":"invalid_pair"}`})
			return
		}
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	var clientID string
	if v, has := m["id"]; has {
		if s, okS := sfRawString(v); okS && uuidOK(s) {
			clientID = s
		}
	}
	res, err := reg.store.CreateSparkFolder(r.Context(), user, store.SparkFolderCreateBody{
		ID: clientID, Name: body.Name, Icon: body.Icon,
		ColorFill: body.Fill, ColorText: body.Ink, PairGiven: body.PairGiven,
	}, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create spark folder", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if res.Duplicate {
		f := res.Folder
		serveWriteJSON(w, writeResult{http.StatusOK, sfFolderJSON(f.ID, f.Name, f.Icon, f.N)})
		return
	}
	f := res.Folder
	serveWriteJSON(w, writeResult{http.StatusCreated, sfFolderJSON(f.ID, f.Name, f.Icon, 0)})
	reg.notifyWrite()
}

// sfServePatch — PATCH /api/projects/sparks/folders/:id (index.ts:605).
func (reg *Registry) sfServePatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := sfParseBody(m)
	if !ok {
		fv, tv := m["color_fill"], m["color_text"]
		if fv != nil || tv != nil {
			serveWriteJSON(w, writeResult{http.StatusBadRequest, `{"error":"invalid_pair"}`})
			return
		}
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.PatchSparkFolder(r.Context(), user, id, store.SparkFolderPatchBody{
		Name: body.Name, Icon: body.Icon, IconGiven: body.IconPresent,
		Fill: body.Fill, Ink: body.Ink, PairGiven: body.PairGiven,
	})
	if err != nil {
		http.Error(w, "localapi: patch spark folder", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// sfServeDelete — DELETE /api/projects/sparks/folders/:id (index.ts:641).
func (reg *Registry) sfServeDelete(w http.ResponseWriter, r *http.Request, id string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteSparkFolder(r.Context(), user, id, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete spark folder", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// sfServeBannerDelete — DELETE .../:id/banner (index.ts:727): the ROW clear
// rides Lane B; the BYTES live on the object store (S25's media lane — the
// drain's route deletes them best-effort, "may be gone" is its own comment).
func (reg *Registry) sfServeBannerDelete(w http.ResponseWriter, r *http.Request, id string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteFolderBanner(r.Context(), user, id)
	if err != nil {
		http.Error(w, "localapi: delete folder banner", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}
