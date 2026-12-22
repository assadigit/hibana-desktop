package localapi

// media_lane.go — THE S25 MEDIA LANE'S LANE B SURFACE (spec §15A row S25 +
// §9.3 + PARITY's media rows), grown by THE M18 GALLERY ROUND (decision 156 —
// the owner's call): the two OFFLINE UPLOAD arms + the FILE GET arms + THE
// LISTING, all served from the queue + the cache + the wire seam, never a
// fake:
//
//	PUT   /api/projects/sparks/folders/:id/banner      (sparks_write.go's
//	       own "PUT stays ONLINE" carve-out — now OWNED: the bytes ride the
//	       media queue; the row's banner_path lands after the drain + pull)
//	POST  /api/projects/:id/screenshots               (the screenshots
//	       POST — PARITY row 257's OFFLINE class finally owned)
//	GET   /api/projects/sparks/folders/:id/banner/file (the banner bytes
//	       from the cache — the QUEUED bytes when one is pending: the
//	       instant local thumbnail)
//	GET   /api/media                                   (M18: the S39 LISTING —
//	       every shot the user owns, the three-table JOIN over screenshots +
//	       projects + dev_tasks, ALL mirrored; the gallery page's boot read)
//	GET   /api/media/screenshots/:id/file[?variant=thumb] (the shot bytes
//	       from the cache; a queued shot serves ITS OWN bytes; M18's miss
//	       arm: the WIRE fetches + FILLS the cache online, the PLACEHOLDER
//	       tile answers offline — decision 156b/c)
//
// THE M18 FILE-GET LAW (decision 156, the round's own): the mirror's row
// decides the lane's shape — a QUEUED shot (no mirror row) serves its own
// instant-thumbnail keys exactly as before (never a wire touch: the shot is
// not on the server; the drain owns its landing); a KNOWN shot serves the
// cache when bytes exist; a KNOWN shot with NO local bytes rides the wire
// seam (SetMediaFetcher — the SAME GET the proxy arm would make): ONLINE the
// fetched bytes serve AND FILL the cache under shot:<id>[:thumb] (one wire
// touch per key until the 500 MB LRU evicts it — the on-demand law, NEVER a
// bulk prefetch); OFFLINE an IMAGE row answers the PLACEHOLDER TILE (the
// bilingual connect-to-sync card, never cached, X-Hibana-Placeholder marked)
// and a doc/video row answers the honest dead-wire 503 (a download that
// cannot complete is an error, never a picture).
//
// THE INSTANT THUMBNAIL (spec §9.3): the queue's own bytes are the offline
// render — the banner/file GET serves the queued bytes under the
// banner:<folderID> cache key (written at enqueue), and a queued screenshot's
// own bytes serve through shot:<id>. The swap to the server's own record
// rides the drain + the pull (whole-table families), exactly the spec's
// "replace with the server record after drain".
//
// THE WARM GATE + the offline verdicts stay the family's own laws: the
// upload arms refuse the 503-shaped live-lane error ONLY when the mirror is
// cold (the passthrough), and the banner file GET falls through to Lane C on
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

// lookupMediaLane owns the S25 + M18 surface. Called from Lookup's chain
// (after lookupSparksWrites — the banner PUT arm is THIS lane's, so the
// earlier arm's decline must fall through here). The /banner/file arm is
// matched BEFORE the bare /banner arm (decision 72's suffix-arms-first law —
// a "/banner" prefix would also trim a "/banner/file" path and leave a
// slash-carrying decline).
func (reg *Registry) lookupMediaLane(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if r.Header.Get("HX-Request") != "" {
		return nil, false
	}
	// THE M18 GALLERY LISTING: GET /api/media (media.ts:64) — the page's boot
	// read over the three mirrored tables. The warm gate keeps first-run
	// behavior the live server's own (G8).
	if path == "/api/media" && r.Method == http.MethodGet {
		if !warm {
			return nil, false
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reg.serveMediaList(w, r) }), true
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
	// M40/S2 (the identity caching law, B3 — D-192 the banner joins the
	// family): the WIRE ARM (the avatar's exact pattern — a banner set on
	// the web is no longer a permanent 404 here) + the four-way serve law
	// keyed on the row's CURRENT banner_path basename (match → the
	// 1-year private immutable law; mismatch online → wire refetch + cache
	// overwrite + the new generation immutable; mismatch offline → the
	// cached bytes under the 1h law; miss offline → the honest 404).
	currentPath := ""
	if bannerPath != nil {
		currentPath = *bannerPath
	}
	requested := r.URL.Query().Get("v")
	bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), "banner:"+folderID)
	if err != nil {
		http.Error(w, "localapi: banner file", http.StatusInternalServerError)
		return
	}
	if ok {
		if identityVersionMatch(requested, currentPath) {
			serveMediaBytesImmutable(w, r, bytes, mime)
			return
		}
		if reg.mediaFetch != nil {
			if res, ferr := reg.mediaFetch(r.Context(), "/api/projects/sparks/folders/"+folderID+"/banner/file"); ferr == nil && res.Status == http.StatusOK {
				_ = reg.store.PutMediaFile(r.Context(), "banner:"+folderID, res.ContentType, res.Body)
				serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
				return
			}
		}
		serveMediaBytes(w, r, bytes, mime)
		return
	}
	if reg.mediaFetch == nil {
		notFound(w) // miss + offline: the honest 404
		return
	}
	res, ferr := reg.mediaFetch(r.Context(), "/api/projects/sparks/folders/"+folderID+"/banner/file")
	if ferr != nil || res.Status != http.StatusOK {
		notFound(w)
		return
	}
	_ = reg.store.PutMediaFile(r.Context(), "banner:"+folderID, res.ContentType, res.Body)
	if identityVersionMatch(requested, currentPath) {
		serveMediaBytesImmutable(w, r, res.Body, res.ContentType)
		return
	}
	serveMediaBytes(w, r, res.Body, res.ContentType)
}

// serveMediaList — GET /api/media (media.ts:64, the S39 listing): EVERY
// shot the user owns, across all projects (soft-deleted projects included —
// their bytes are still real until purged, and the gallery is where you
// free them), in one listing — the gallery page's boot read. The server's
// own JOIN ported verbatim over the THREE mirrored tables (screenshots +
// projects + dev_tasks), with the space meter's totalBytes riding the
// 0054 bytes column exactly as the server sums it.
func (reg *Registry) serveMediaList(w http.ResponseWriter, r *http.Request) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(r.Context(), `
		SELECT s.id, s.project_id, s.github_path, s.mime_type, s.caption, s.created_at, s.resolved, s.task_id, s.bytes, s.filename,
		       p.title AS project_title, p.deleted_at AS project_deleted,
		       dt.title AS task_title, dt.status AS task_status
		FROM screenshots s
		JOIN projects p ON p.id = s.project_id
		LEFT JOIN dev_tasks dt ON dt.id = s.task_id
		WHERE p.user_id = ?
		ORDER BY s.created_at DESC`, user)
	if err != nil {
		http.Error(w, "localapi: media list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type galleryRow struct {
		ID             string  `json:"id"`
		ProjectID      string  `json:"project_id"`
		GithubPath     string  `json:"github_path"`
		MimeType       string  `json:"mime_type"`
		Caption        string  `json:"caption"`
		CreatedAt      string  `json:"created_at"`
		Resolved       int64   `json:"resolved"`
		TaskID         *string `json:"task_id"`
		Bytes          int64   `json:"bytes"`
		Filename       *string `json:"filename"`
		ProjectTitle   string  `json:"project_title"`
		ProjectDeleted *string `json:"project_deleted"`
		TaskTitle      *string `json:"task_title"`
		TaskStatus     *string `json:"task_status"`
	}
	shots := []galleryRow{}
	var totalBytes int64
	for rows.Next() {
		var s galleryRow
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.GithubPath, &s.MimeType, &s.Caption, &s.CreatedAt, &s.Resolved, &s.TaskID, &s.Bytes, &s.Filename, &s.ProjectTitle, &s.ProjectDeleted, &s.TaskTitle, &s.TaskStatus); err != nil {
			http.Error(w, "localapi: media list scan", http.StatusInternalServerError)
			return
		}
		totalBytes += s.Bytes
		shots = append(shots, s)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: media list walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"screenshots":`+writeJSON(shots)+`,"count":`+strconv.Itoa(len(shots))+`,"totalBytes":`+strconv.FormatInt(totalBytes, 10)+`}`)
}

// serveMediaFile — GET /api/media/screenshots/:id/file[?variant=thumb]
// (media.ts:271): the mirror's row decides the lane's shape (the M18 law at
// the file head) — the queued shot's OWN bytes (the instant thumbnail) or
// the cached copy serve from the machine; a KNOWN shot with no local bytes
// rides serveMediaMiss (the wire fetch + FILL online, the PLACEHOLDER
// offline).
func (reg *Registry) serveMediaFile(w http.ResponseWriter, r *http.Request, shotID string) {
	user, okU, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !okU {
		notFound(w)
		return
	}
	// The mirror's own row: KNOWN (the mime rides the placeholder's gate) or
	// QUEUED (no mirror row yet — the instant-thumbnail keys only, never a
	// wire touch: the shot is not on the server, the drain owns its landing)
	// or UNKNOWN (the honest 404, the server's own verdict by construction).
	var mimeType string
	known := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT mime_type FROM screenshots WHERE id = ? AND project_id IN (SELECT id FROM projects WHERE user_id = ?)`, shotID, user).Scan(&mimeType) == nil
	queued := false
	if !known {
		queued = reg.store.MediaQueueHasID(r.Context(), shotID)
		if !queued {
			notFound(w)
			return
		}
	}
	wantThumb := r.URL.Query().Get("variant") == "thumb"
	key := "shot:" + shotID
	if wantThumb {
		// The thumb MISS arm (media.ts:301): fall back to the original bytes
		// + the X-Hibana-Thumb: miss header — the gallery's own self-heal
		// contract.
		if _, _, ok, _ := reg.store.GetMediaFile(r.Context(), key+":thumb"); !ok {
			if bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), key); err == nil && ok {
				w.Header().Set("X-Hibana-Thumb", "miss")
				serveMediaBytes(w, r, bytes, mime)
				return
			}
			if queued {
				notFound(w)
				return
			}
			reg.serveMediaMiss(w, r, shotID, mimeType, true)
			return
		}
		key += ":thumb"
	}
	bytes, mime, ok, err := reg.store.GetMediaFile(r.Context(), key)
	if err != nil {
		http.Error(w, "localapi: media file", http.StatusInternalServerError)
		return
	}
	if ok {
		serveMediaBytes(w, r, bytes, mime)
		return
	}
	if queued {
		// The queued arm's own edge (a failed instant cache write — a full
		// disk at enqueue): the pre-M18 honest 404; the queue's own bytes
		// land with the drain.
		notFound(w)
		return
	}
	reg.serveMediaMiss(w, r, shotID, mimeType, wantThumb)
}

// serveMediaMiss is the file GET's M18 arm (decision 156b/c): the mirror
// KNOWS the shot, the BYTES are not local. The wire seam owns the next
// move — ONLINE: fetch + serve + FILL the cache (one wire touch per key
// until the cap's LRU evicts it; a thumb-miss fills under the ORIGINAL key,
// the exact pair the local thumb-miss arm serves next). OFFLINE (transport
// dead): an IMAGE row answers the PLACEHOLDER tile (never cached, never the
// shot's bytes); a doc/video row answers the honest dead-wire 503. A
// non-200 wire verdict passes through as the server's own truth (a 404 =
// the row is gone server-side; the pull's tombstone converges the mirror).
func (reg *Registry) serveMediaMiss(w http.ResponseWriter, r *http.Request, shotID, mimeType string, wantThumb bool) {
	if reg.mediaFetch == nil {
		// No seam wired (a pre-M18 harness): the honest local 404.
		notFound(w)
		return
	}
	q := ""
	if wantThumb {
		q = "?variant=thumb"
	}
	res, err := reg.mediaFetch(r.Context(), "/api/media/screenshots/"+shotID+"/file"+q)
	if err != nil {
		if strings.HasPrefix(mimeType, "image/") {
			serveMediaPlaceholder(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(mediaOfflineJSON))
		return
	}
	if res.Status != http.StatusOK {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(res.Status)
		_, _ = w.Write(res.Body)
		return
	}
	fillKey := "shot:" + shotID
	if wantThumb && !res.ThumbMiss {
		fillKey = "shot:" + shotID + ":thumb"
	}
	// Best-effort by law (§36.6's never-silent-fill): a failed cache write
	// — a full disk, a vanished media dir — never fails the serve; the next
	// request retries the wire.
	_ = reg.store.PutMediaFile(r.Context(), fillKey, res.ContentType, res.Body)
	if wantThumb && res.ThumbMiss {
		w.Header().Set("X-Hibana-Thumb", "miss")
	}
	serveMediaBytes(w, r, res.Body, res.ContentType)
}

// mediaOfflineJSON is the honest dead-wire verdict for a NON-image row's
// offline file GET — the router's own offline contract's exact shape (a doc
// download / a video that cannot complete is an error, never a picture).
const mediaOfflineJSON = `{"error":"desktop_offline","message":"The Hibana server is unreachable."}`

// mediaPlaceholderSVG is the offline uncached IMAGE tile (decision 156b —
// the owner's own ask: "show a placeholder for not loaded/cached picture and
// ask user to connect to internet to sync"): a bilingual (EN + FA — the
// bundled offline page's own both-languages precedent, spec §6.4)
// connect-to-sync card. NEVER a media_cache entry (no key, no-store) and
// never mistaken for the shot's own bytes: the X-Hibana-Placeholder: offline
// marker + the SVG's own shape. The neutral gray reads on light AND dark
// (the tile frame supplies the page's own backdrop).
const mediaPlaceholderSVG = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="320" height="220" viewBox="0 0 320 220" role="img">
  <title>Picture not downloaded yet — connect to the internet to sync it</title>
  <g fill="none" stroke="#9aa0aa" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
    <rect x="116" y="46" width="88" height="66" rx="9"/>
    <circle cx="143" cy="66" r="7"/>
    <path d="M126 106l18-16 12 10 14-14 22 22"/>
    <path d="M160 126v34"/>
    <path d="M148 148l12 12 12-12"/>
  </g>
  <text x="160" y="184" text-anchor="middle" font-family="system-ui,Segoe UI,sans-serif" font-size="13" fill="#9aa0aa">Connect to the internet to sync this picture</text>
  <text x="160" y="204" text-anchor="middle" font-family="system-ui,Segoe UI,sans-serif" font-size="13" fill="#9aa0aa" direction="rtl">برای همگام‌سازی این تصویر به اینترنت وصل شوید</text>
</svg>
`

// serveMediaPlaceholder writes the placeholder tile (decision 156b).
func serveMediaPlaceholder(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Hibana-Placeholder", "offline")
	h.Set("Content-Length", strconv.Itoa(len(mediaPlaceholderSVG)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(mediaPlaceholderSVG))
	}
}

// serveMediaBytes writes the file lane's response shape (the server's own
// headers: the mime, the private hour cache, the doc disposition).
func serveMediaBytes(w http.ResponseWriter, r *http.Request, bytes []byte, mimeType string) {
	serveMediaBytesCC(w, r, bytes, mimeType, "private, max-age=3600")
}

// serveMediaBytesImmutable is the identity family's match arm (the M40/S2
// caching law): a request whose ?v equals the row's current stored-path
// basename serves the bytes under the 1-year private immutable law — the
// bytes at that path are immutable by construction (every upload writes a
// new path). Every other media serve keeps the 1h wrapper above — the
// authed bytes are never public-cacheable either way (the P1-a-2/S69 law).
func serveMediaBytesImmutable(w http.ResponseWriter, r *http.Request, bytes []byte, mimeType string) {
	serveMediaBytesCC(w, r, bytes, mimeType, "private, max-age=31536000, immutable")
}

// serveMediaBytesCC is the media serve core — the bytes + the mime + the
// caller's own Cache-Control verdict. The identity law's two arms live in
// the wrappers above; every other media route keeps the 1h wrapper.
func serveMediaBytesCC(w http.ResponseWriter, r *http.Request, bytes []byte, mimeType, cacheControl string) {
	h := w.Header()
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	h.Set("Content-Type", mimeType)
	h.Set("Cache-Control", cacheControl)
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
