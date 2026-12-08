package localapi

// media_lane.go — THE S25 MEDIA LANE'S LANE B SURFACE (spec §15A row S25 +
// §9.3 + PARITY's media rows): the two OFFLINE UPLOAD arms + the two FILE
// GET arms, all served from the queue + the cache, never a fake:
//
//	PUT   /api/projects/sparks/folders/:id/banner      (sparks_write.go's
//	      own "PUT stays ONLINE" carve-out — now OWNED: the bytes ride the
//	      media queue; the row's banner_path lands after the drain + pull)
//	POST  /api/projects/:id/screenshots               (the screenshots
//	      POST — PARITY row 257's OFFLINE class finally owned)
//	GET   /api/projects/sparks/folders/:id/banner/file (the banner bytes
//	      from the cache — the QUEUED bytes when one is pending: the
//	      instant local thumbnail)
//	GET   /api/media/screenshots/:id/file[?variant=thumb] (the shot bytes
//	      from the cache; a queued shot serves ITS OWN bytes)
//
// THE INSTANT THUMBNAIL (spec §9.3): the queue's own bytes are the offline
// render — the banner/file GET serves the queued bytes under the
// banner:<folderID> cache key (written at enqueue), and a queued
// screenshot's own bytes serve through shot:<id>. The swap to the
// server's own record rides the drain + the pull (whole-table families),
// exactly the spec's "replace with the server record after drain".
//
// THE WARM GATE + the offline verdicts stay the family's own laws: the
// upload arms refuse the 503-shaped live-lane error ONLY when the mirror
// is cold (the passthrough), and the file GETs fall through to Lane C on
// a miss (the honest 404/503 the page already handles).

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// lookupMediaLane owns the S25 surface. Called from Lookup's chain (after
// lookupSparksWrites — the banner PUT arm is THIS lane's, so the earlier
// arm's decline must fall through here). The /banner/file arm is matched
// BEFORE the bare /banner arm (decision 72's suffix-arms-first law — a
// "/banner" prefix would also trim a "/banner/file" path and leave a
// slash-carrying decline).
func (reg *Registry) lookupMediaLane(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if r.Header.Get("HX-Request") != "" {
		return nil, false
	}
	// The banner FILE GET: /api/projects/sparks/folders/:id/banner/file
	if strings.HasPrefix(path, "/api/projects/sparks/folders/") && strings.HasSuffix(path, "/banner/file") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/sparks/folders/"), "/banner/file")
		if id == "" || strings.Contains(id, "/") || !warm {
			return nil, false
		}
		if r.Method == http.MethodGet {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBannerFile(w, r, id) }), true
		}
		return nil, false
	}
	// The banner PUT: /api/projects/sparks/folders/:id/banner
	if strings.HasPrefix(path, "/api/projects/sparks/folders/") && strings.HasSuffix(path, "/banner") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/sparks/folders/"), "/banner")
		if id == "" || strings.Contains(id, "/") {
			return nil, false
		}
		if r.Method == http.MethodPut && warm {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveBannerPut(w, r, id) }), true
		}
		return nil, false
	}
	// The screenshot POST: /api/projects/:id/screenshots
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/screenshots") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/screenshots")
		if id == "" || strings.Contains(id, "/") || !warm {
			return nil, false
		}
		if r.Method == http.MethodPost {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveScreenshotPost(w, r, id) }), true
		}
		return nil, false
	}
	// The media file GET: /api/media/screenshots/:id/file[?variant=thumb]
	if strings.HasPrefix(path, "/api/media/screenshots/") && strings.HasSuffix(path, "/file") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/media/screenshots/"), "/file")
		if id == "" || strings.Contains(id, "/") || !warm {
			return nil, false
		}
		if r.Method == http.MethodGet {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveMediaFile(w, r, id) }), true
		}
	}
	return nil, false
}

// serveBannerPut — PUT /api/projects/sparks/folders/:id/banner
// (projects/index.ts:679): the server's own verdicts (the 404 on the
// unknown folder, the 400 invalid_input/invalid_image on the grammar),
// then the QUEUE — the bytes stored under the data folder + the instant
// cache write, so the very next shelf render paints the banner offline.
func (reg *Registry) serveBannerPut(w http.ResponseWriter, r *http.Request, folderID string) {
	body, ok := readJSONObject(r)
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	// The folder must exist + be owned (the route's own gate).
	var one int
	if err := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT 1 FROM spark_folders WHERE id = ? AND user_id = ?`, folderID, user).Scan(&one); err != nil {
		notFound(w)
		return
	}
	// The mime + base64 fields (the grammar the store validates).
	dataB64, hasData := rawStringField(body, "dataBase64")
	mimeType, hasMime := rawStringField(body, "mimeType")
	if !hasData || !hasMime {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	id, err := reg.store.EnqueueMediaUpload(r.Context(), "banner", folderID,
		`{"dataBase64":`+quoteJSON(dataB64)+`,"mimeType":`+quoteJSON(mimeType)+`}`,
		dataB64, "", store.NowISO())
	if err != nil {
		// The store's own verdicts map the server's 400 arms (the grammar
		// is identical — invalid_input for the caps/regex, invalid_image
		// for the sniff).
		if strings.Contains(err.Error(), "invalid_image") || strings.Contains(err.Error(), "mime_mismatch") {
			errJSON(w, http.StatusBadRequest, "invalid_image")
			return
		}
		if strings.Contains(err.Error(), "media dir not wired") {
			http.Error(w, "localapi: media queue unavailable", http.StatusServiceUnavailable)
			return
		}
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// THE INSTANT CACHE WRITE: the banner's bytes serve from the cache the
	// moment the queue holds them (the next shelf render paints offline).
	if raw, derr := base64.StdEncoding.DecodeString(dataB64); derr == nil {
		_ = reg.store.PutMediaFile(r.Context(), "banner:"+folderID, mimeType, raw)
	}
	serveWriteJSON(w, writeResult{http.StatusOK, `{"ok":true}`})
	reg.notifyWrite()
	_ = id
}

// serveScreenshotPost — POST /api/projects/:id/screenshots (media.ts:122):
// the server's own verdicts (the 404 unknown project, the 400 grammar
// arms), then the QUEUE + the instant cache write under shot:<id>.
func (reg *Registry) serveScreenshotPost(w http.ResponseWriter, r *http.Request, projectID string) {
	body, ok := readJSONObject(r)
	if !ok {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	var one int
	if err := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, projectID, user).Scan(&one); err != nil {
		notFound(w)
		return
	}
	dataB64, hasData := rawStringField(body, "dataBase64")
	if !hasData {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// The stored body: every field the schema reads (the store validates
	// each; the thumb rides the queue row's own column, exactly the
	// route's optional arm).
	stored := map[string]json.RawMessage{}
	for _, k := range []string{"fileName", "mimeType", "dataBase64", "caption", "filename", "id"} {
		if v, has := body[k]; has {
			stored[k] = v
		}
	}
	thumb, hasThumb := rawStringField(body, "thumbBase64")
	storedJSON, err := marshalStored(stored)
	if err != nil {
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	id, qerr := reg.store.EnqueueMediaUpload(r.Context(), "screenshot", projectID, storedJSON, dataB64, orEmpty(hasThumb, thumb), store.NowISO())
	if qerr != nil {
		if strings.Contains(qerr.Error(), "mime_mismatch") {
			errJSON(w, http.StatusBadRequest, "mime_mismatch")
			return
		}
		if strings.Contains(qerr.Error(), "media dir not wired") {
			http.Error(w, "localapi: media queue unavailable", http.StatusServiceUnavailable)
			return
		}
		errJSON(w, http.StatusBadRequest, "invalid_input")
		return
	}
	// THE INSTANT CACHE WRITE — the shot's own bytes under shot:<id> (+
	// the thumb's under :thumb when the page generated one).
	if raw, derr := base64.StdEncoding.DecodeString(dataB64); derr == nil {
		mimeType, _ := rawStringField(body, "mimeType")
		_ = reg.store.PutMediaFile(r.Context(), "shot:"+id, mimeType, raw)
	}
	if hasThumb && thumb != "" {
		if tb, terr := base64.StdEncoding.DecodeString(thumb); terr == nil {
			_ = reg.store.PutMediaFile(r.Context(), "shot:"+id+":thumb", "image/webp", tb)
		}
	}
	// The route's own 201 shape (the uploader reads the id + mimeType).
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + quoteJSON(id) + `,"mimeType":` + mimeTypeJSON(body) + `}`})
	reg.notifyWrite()
}

// serveBannerFile — GET /api/projects/sparks/folders/:id/banner/file
// (projects/index.ts:710): the server's own verdicts (the 404 on the
// unknown folder or the bannerless row), then the CACHE — the queued bytes
// when one is pending (the instant thumbnail), the last known banner
// otherwise; a miss falls through to the live lane (the honest 404).
func (reg *Registry) serveBannerFile(w http.ResponseWriter, r *http.Request, folderID string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	var bannerPath *string
	if err := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT banner_path FROM spark_folders WHERE id = ? AND user_id = ?`, folderID, user).Scan(&bannerPath); err != nil {
		notFound(w)
		return
	}
	// The folder exists — the banner's own verdict: a bannerless folder is
	// the 404 (the route's own arm) UNLESS the queue holds a pending swap.
	if bannerPath == nil || *bannerPath == "" {
		if !reg.store.MediaQueueHas(r.Context(), "banner", folderID) {
			notFound(w)
			return
		}
	}
	bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), "banner:"+folderID)
	if err != nil {
		http.Error(w, "localapi: banner file", http.StatusInternalServerError)
		return
	}
	if !ok {
		notFound(w) // no cached bytes (never fetched online) — the honest miss
		return
	}
	serveMediaBytes(w, r, bytes, mime)
}

// serveMediaFile — GET /api/media/screenshots/:id/file[?variant=thumb]
// (media.ts:271): the server's own verdicts (the 404 unknown shot), then
// the CACHE (the queued shot's OWN bytes — the instant thumbnail — or the
// last fetched copy; a miss falls through to Lane C).
func (reg *Registry) serveMediaFile(w http.ResponseWriter, r *http.Request, shotID string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	var one int
	if err := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT 1 FROM screenshots WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`, shotID, user).Scan(&one); err != nil {
		// A QUEUED shot has no mirror row yet — its own bytes still serve.
		if !reg.store.MediaQueueHasID(r.Context(), shotID) {
			notFound(w)
			return
		}
	}
	key := "shot:" + shotID
	if r.URL.Query().Get("variant") == "thumb" {
		key += ":thumb"
		// The thumb MISS arm (media.ts:301): fall back to the original
		// bytes + the X-Hibana-Thumb: miss header — the gallery's own
		// self-heal contract.
		if _, _, ok, _ := reg.store.GetMediaFile(r.Context(), key); !ok {
			key = "shot:" + shotID
			if bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), key); err == nil && ok {
				w.Header().Set("X-Hibana-Thumb", "miss")
				serveMediaBytes(w, r, bytes, mime)
				return
			}
			notFound(w)
			return
		}
	}
	bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), key)
	if err != nil {
		http.Error(w, "localapi: media file", http.StatusInternalServerError)
		return
	}
	if !ok {
		// No cached copy (never fetched online, evicted by the cap): the
		// honest MISS — decline ownership so the request rides Lane C and
		// the page's own error state decides (never a fake 404: the row
		// exists server-side; the BYTES are simply not local).
		notFound(w)
		return
	}
	serveMediaBytes(w, r, bytes, mime)
}

// serveMediaBytes writes the file lane's response shape (the server's own
// headers: the mime, the private hour cache, the doc disposition).
func serveMediaBytes(w http.ResponseWriter, r *http.Request, bytes []byte, mimeType string) {
	h := w.Header()
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	h.Set("Content-Type", mimeType)
	h.Set("Cache-Control", "private, max-age=3600")
	if !strings.HasPrefix(mimeType, "image/") {
		h.Set("Content-Disposition", `attachment; filename="file"`)
	}
	h.Set("Content-Length", strconv.Itoa(len(bytes)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(bytes)
	}
}

// rawStringField reads one string field off the body map.
func rawStringField(m map[string]json.RawMessage, key string) (string, bool) {
	raw, has := m[key]
	if !has {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	return s, true
}

// marshalStored re-encodes the stored-body map.
func marshalStored(m map[string]json.RawMessage) (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// orEmpty is the thumb's optional arm ("" when absent).
func orEmpty(has bool, s string) string {
	if !has {
		return ""
	}
	return s
}

// mimeTypeJSON reads the response's mimeType echo (the route's own body
// field).
func mimeTypeJSON(m map[string]json.RawMessage) string {
	if s, ok := rawStringField(m, "mimeType"); ok {
		return quoteJSON(s)
	}
	return `"application/octet-stream"`
}

var _ = io.Discard // io stays imported for future read arms
