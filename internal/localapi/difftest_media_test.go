package localapi

// difftest_media_test.go — THE S25 DIFFERENTIAL BATTERY (spec §15A row
// S25's exit check "differential tests green"): the media lane live vs
// outbox+drain. Arms: (1) the screenshot POST's grammar parity (the live
// server's 400s vs the local arm's identical verdicts: the mime list, the
// sniff, the caps); (2) the offline attach → the queue → the drain → THE
// SERVER STATE READ BACK (the §14.3 rule — the server's own row, its own
// bytes); (3) the banner PUT offline → drain → the folder's banner_path
// read back; (4) the FILE GETs (the queued bytes are the instant render;
// the drained upload's bytes serve from the cache).
import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

func TestS25DifferentialMedia(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()
	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}
	// THE MEDIA DIR (the harness must wire it or the queue refuses).
	if err := mirror.SetMediaDir(t.TempDir() + "/media"); err != nil {
		t.Fatalf("SetMediaDir: %v", err)
	}
	reg := New(mirror)
	user, _, _ := mirror.MirrorUserID(ctx)

	png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48})
	jpgBad64 := base64.StdEncoding.EncodeToString([]byte{0xff, 0xd8, 0xff, 0x00, 0x01, 0x02, 0x03, 0x04})

	do := func(method, target, body string) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	live := func(method, target, body string) (int, string) {
		resp, err := client.Request(ctx, method, target, []byte(body))
		if err != nil {
			var se *api.StatusError
			if errors.As(err, &se) {
				return se.Status, se.Body // the error-path arms (the 400s the parity asserts)
			}
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, string(resp.Body)
	}

	// The project fixture (the live server's own row).
	pc, pb := live("POST", "/api/projects", `{"title":"S25 media project","status":"planning"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct{ ID string }
	json.Unmarshal([]byte(pb), &pr)
	pullAll()
	// The folder fixture.
	fc, fb := live("POST", "/api/projects/sparks/folders", `{"name":"S25 media folder","icon":"📁"}`)
	if fc != 201 {
		t.Fatalf("folder create: %d %s", fc, fb)
	}
	var fr struct{ Folder struct{ ID string } }
	json.Unmarshal([]byte(fb), &fr)
	pullAll()

	t.Run("grammar_parity", func(t *testing.T) {
		// The mime mismatch: live 400 mime_mismatch; local the same verdict.
		lc, lb := live("POST", "/api/projects/"+pr.ID+"/screenshots",
			`{"fileName":"x.png","mimeType":"image/png","dataBase64":"`+jpgBad64+`"}`)
		rc := do("POST", "/api/projects/"+pr.ID+"/screenshots",
			`{"fileName":"x.png","mimeType":"image/png","dataBase64":"`+jpgBad64+`"}`)
		if !(lc == 400 && rc.Code == 400) {
			t.Fatalf("mime mismatch verdicts: live %d local %d (%s | %s)", lc, rc.Code, lb, recBody(rc))
		}
		if !strings.Contains(lb, "mime_mismatch") && !strings.Contains(recBody(rc), "mime_mismatch") {
			// the live body carries the code; the local body carries the same
			t.Fatalf("mime_mismatch code missing: live %s local %s", lb, recBody(rc))
		}
		// The unknown project: live 404; local 404.
		lc, _ = live("POST", "/api/projects/00000000-0000-4000-8000-000000000000/screenshots",
			`{"fileName":"x.png","mimeType":"image/png","dataBase64":"`+png64+`"}`)
		rc = do("POST", "/api/projects/00000000-0000-4000-8000-000000000000/screenshots",
			`{"fileName":"x.png","mimeType":"image/png","dataBase64":"`+png64+`"}`)
		if lc != 404 || rc.Code != 404 {
			t.Fatalf("unknown project verdicts: live %d local %d", lc, rc.Code)
		}
	})

	t.Run("offline_attach_drain_server_state_read_back", func(t *testing.T) {
		// The offline attach: the local POST answers 201 with the minted id.
		rec := do("POST", "/api/projects/"+pr.ID+"/screenshots",
			`{"fileName":"shot.png","mimeType":"image/png","dataBase64":"`+png64+`","caption":""}`)
		if rec.Code != 201 {
			t.Fatalf("the offline attach: %d %s", rec.Code, recBody(rec))
		}
		var created struct{ ID string }
		json.Unmarshal(rec.Body.Bytes(), &created)
		if created.ID == "" {
			t.Fatalf("no minted id: %s", recBody(rec))
		}
		// The queue holds the row + the file.
		rows, err := mirror.ListMediaQueue(ctx)
		if err != nil || len(rows) != 1 {
			t.Fatalf("queue: %v %d", err, len(rows))
		}
		// THE DRAIN: the media round ships it.
		mres, merr := engine.DrainMedia(ctx)
		if merr != nil {
			t.Fatalf("DrainMedia: %v", merr)
		}
		if mres.Done != 1 {
			t.Fatalf("media drain done: %d (held %d, dropped %v, dead %v, last %v)", mres.Done, mres.Held, mres.Dropped, mres.Dead, mres.LastErr)
		}
		// THE SERVER STATE READ BACK (the §14.3 rule): the server's own row.
		lc, lb := live("GET", "/api/projects/"+pr.ID+"/screenshots", "")
		if lc != 200 {
			t.Fatalf("the server's screenshots read: %d %s", lc, lb)
		}
		var srv struct{ Screenshots []map[string]any }
		json.Unmarshal([]byte(lb), &srv)
		var found bool
		for _, s := range srv.Screenshots {
			if s["id"] == created.ID {
				found = true
				if s["mime_type"] != "image/png" {
					t.Fatalf("the server row's mime: %v", s["mime_type"])
				}
			}
		}
		if !found {
			t.Fatalf("the server never recorded the drained shot (id %s): %s", created.ID, lb)
		}
		// The queue is empty + the file is gone.
		if rows, _ := mirror.ListMediaQueue(ctx); len(rows) != 0 {
			t.Fatalf("the queue did not empty: %d", len(rows))
		}
		// THE FILE GET lane: the drained upload's KNOWN bytes serve from
		// the cache (cacheDrainedUpload's write — the instant thumbnail's
		// after-life; the pull's whole-set replace lands the row beside
		// them).
		pullAll()
		if bytes, mime, ok, err := mirror.GetMediaFile(ctx, "shot:"+created.ID); err != nil || !ok || len(bytes) != 16 || mime != "image/png" {
			t.Fatalf("the drained cache copy: %v ok=%v %d bytes mime=%q", err, ok, len(bytes), mime)
		}
	})

	t.Run("offline_banner_drain_server_row", func(t *testing.T) {
		// The offline banner PUT: the local arm answers 200 ok.
		rec := do("PUT", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner",
			`{"dataBase64":"`+png64+`","mimeType":"image/png"}`)
		if rec.Code != 200 {
			t.Fatalf("the offline banner PUT: %d %s", rec.Code, recBody(rec))
		}
		// THE INSTANT FILE GET: the queued bytes serve BEFORE any drain.
		rec = do("GET", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner/file", "")
		if rec.Code != 200 || rec.Body.Len() != 16 {
			t.Fatalf("the instant banner file GET (pre-drain): %d %d bytes", rec.Code, rec.Body.Len())
		}
		// THE DRAIN.
		mres, merr := engine.DrainMedia(ctx)
		if merr != nil || mres.Done != 1 {
			t.Fatalf("banner drain: %v %+v", merr, mres)
		}
		pullAll()
		// THE SERVER STATE READ BACK: the folder's banner_path is set.
		var path *string
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT banner_path FROM spark_folders WHERE id = ?`, fr.Folder.ID).Scan(&path); err != nil || path == nil || *path == "" {
			t.Fatalf("the server's banner_path never landed: %v %v", path, err)
		}
		// The live banner file GET answers the server's own bytes.
		lc, lb := live("GET", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner/file", "")
		if lc != 200 || len(lb) != 16 {
			t.Fatalf("the live banner file: %d %d bytes", lc, len(lb))
		}
	})

	_ = user
	_ = st
}

func recBody(rec *httptest.ResponseRecorder) string { return rec.Body.String() }

var _ = store.NowISO

// TestM18DifferentialMediaGallery is THE M18 GALLERY BATTERY (decision 156 —
// the owner's call round): the listing parity (GET /api/media live vs the
// mirror's three-table JOIN, every joined field), the file GET's ON-DEMAND
// FILL (a mirror-known shot with no local bytes: the wire seam fetches, the
// bytes serve AND land in the cache under shot:<id>), the thumb-miss KEY LAW
// (?variant=thumb on a shot with no tile: the miss header + the fill under
// the ORIGINAL key), the OFFLINE PLACEHOLDER (an image row answers the
// bilingual connect-to-sync tile, X-Hibana-Placeholder marked, never cached)
// and the honest dead-wire 503 for a NON-image row (a doc download that
// cannot complete is an error, never a picture).
func TestM18DifferentialMediaGallery(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()
	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}
	if err := mirror.SetMediaDir(t.TempDir() + "/media"); err != nil {
		t.Fatalf("SetMediaDir: %v", err)
	}
	reg := New(mirror)
	reg.SetMediaFetcher(client.Media)

	live := func(method, target, body string) (int, string) {
		resp, err := client.Request(ctx, method, target, []byte(body))
		if err != nil {
			var se *api.StatusError
			if errors.As(err, &se) {
				return se.Status, se.Body
			}
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, string(resp.Body)
	}

	// The round's own fixture: one project + TWO png shots (the fill arm's A +
	// the placeholder arm's B) + ONE csv doc shot (the 503 arm's C), all
	// landed through the REAL upload route.
	pc, pb := live("POST", "/api/projects", `{"title":"M18 gallery project","status":"planning"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct{ ID string }
	json.Unmarshal([]byte(pb), &pr)
	png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4, 5, 6, 7, 8})
	csv64 := base64.StdEncoding.EncodeToString([]byte("a,b\n1,2\n"))
	mkShot := func(name, mime, payload string) string {
		t.Helper()
		c, b := live("POST", "/api/projects/"+pr.ID+"/screenshots",
			`{"fileName":"`+name+`","mimeType":"`+mime+`","dataBase64":"`+payload+`"}`)
		if c != 201 {
			t.Fatalf("shot upload %s: %d %s", name, c, b)
		}
		var created struct{ ID string }
		json.Unmarshal([]byte(b), &created)
		return created.ID
	}
	shotA := mkShot("a.png", "image/png", png64)
	shotB := mkShot("b.png", "image/png", png64)
	shotC := mkShot("c.csv", "text/csv", csv64)
	pullAll()

	t.Run("listing_parity", func(t *testing.T) {
		lc, lb := live("GET", "/api/media", "")
		if lc != 200 {
			t.Fatalf("live listing: %d %s", lc, lb)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/media", nil)
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatal("GET /api/media: NOT OWNED (the warm mirror's listing)")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("local listing: %d %s", rec.Code, recBody(rec))
		}
		var lv, lo any
		if err := json.Unmarshal([]byte(lb), &lv); err != nil {
			t.Fatalf("live listing parse: %v", err)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &lo); err != nil {
			t.Fatalf("local listing parse: %v", err)
		}
		if d := firstJSONDiff(lv, lo, ""); d != "" {
			t.Fatalf("the listing diverged at %s\nlive : %.400s\nlocal: %.400s", d, lb, recBody(rec))
		}
		// The three joined families really ride the answer (not an empty
		// pass): the count + the meter + the pin fields.
		var shape struct {
			Screenshots []map[string]any `json:"screenshots"`
			Count       int              `json:"count"`
			TotalBytes  int64            `json:"totalBytes"`
		}
		json.Unmarshal(rec.Body.Bytes(), &shape)
		if shape.Count < 3 || len(shape.Screenshots) != shape.Count || shape.TotalBytes <= 0 {
			t.Fatalf("the listing's shape: count=%d rows=%d totalBytes=%d", shape.Count, len(shape.Screenshots), shape.TotalBytes)
		}
		var sawJoined bool
		for _, r := range shape.Screenshots {
			if _, has := r["project_title"]; !has {
				t.Fatalf("the listing row misses the joined project_title: %v", r)
			}
			if _, has := r["task_status"]; !has {
				t.Fatalf("the listing row misses the joined task_status: %v", r)
			}
			if r["project_title"] == "M18 gallery project" {
				sawJoined = true
			}
		}
		if !sawJoined {
			t.Fatal("the round's own project never joined its shots")
		}
	})

	t.Run("file_get_fill", func(t *testing.T) {
		// The cache is COLD for A (never fetched, never queued locally).
		if _, _, ok, _ := mirror.GetMediaFile(ctx, "shot:"+shotA); ok {
			t.Fatal("shot A unexpectedly cached before the arm")
		}
		lc, lb := live("GET", "/api/media/screenshots/"+shotA+"/file", "")
		if lc != 200 {
			t.Fatalf("live file: %d %s", lc, lb)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/media/screenshots/"+shotA+"/file", nil)
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatal("the file GET: NOT OWNED")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("the fill arm: %d %s", rec.Code, recBody(rec))
		}
		if rec.Body.String() != lb {
			t.Fatalf("the served bytes diverged from the server's own (live %d vs local %d)", len(lb), rec.Body.Len())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
			t.Fatalf("the fill arm's mime: %q", ct)
		}
		bytes, mime, ok, err := mirror.GetMediaFile(ctx, "shot:"+shotA)
		if err != nil || !ok || string(bytes) != lb || mime != "image/png" {
			t.Fatalf("the FILL never landed in the cache: ok=%v err=%v bytes=%d mime=%q", ok, err, len(bytes), mime)
		}
	})

	t.Run("thumb_miss_key_law", func(t *testing.T) {
		// ?variant=thumb on a shot with NO tile: the server answers the
		// original + X-Hibana-Thumb: miss; the fill stores under the ORIGINAL
		// key (the local thumb-miss arm's exact pair).
		req := httptest.NewRequest(http.MethodGet, "/api/media/screenshots/"+shotB+"/file?variant=thumb", nil)
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatal("the thumb file GET: NOT OWNED")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("the thumb-miss arm: %d %s", rec.Code, recBody(rec))
		}
		if rec.Header().Get("X-Hibana-Thumb") != "miss" {
			t.Fatalf("the thumb-miss marker: %q", rec.Header().Get("X-Hibana-Thumb"))
		}
		if _, _, ok, _ := mirror.GetMediaFile(ctx, "shot:"+shotB+":thumb"); ok {
			t.Fatal("the thumb-miss fill wrongly landed under the :thumb key")
		}
		if _, _, ok, _ := mirror.GetMediaFile(ctx, "shot:"+shotB); !ok {
			t.Fatal("the thumb-miss fill never landed under the ORIGINAL key")
		}
	})

	t.Run("offline_placeholder_and_doc_503", func(t *testing.T) {
		// The round's own tidy helper clears shot A's bytes (the dual-purpose
		// proof: the delete arms' cache cleanup) so BOTH arms run cold.
		mirror.DropShotCache(ctx, shotA)
		mirror.DropShotCache(ctx, shotB)
		up.kill()
		imgReq := httptest.NewRequest(http.MethodGet, "/api/media/screenshots/"+shotA+"/file", nil)
		h, ok := reg.Lookup(imgReq)
		if !ok {
			t.Fatal("the offline image file GET: NOT OWNED")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, imgReq)
		if rec.Code != 200 {
			t.Fatalf("the offline image arm: %d %s", rec.Code, recBody(rec))
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
			t.Fatalf("the placeholder's mime: %q", ct)
		}
		if rec.Header().Get("X-Hibana-Placeholder") != "offline" {
			t.Fatalf("the placeholder marker: %q", rec.Header().Get("X-Hibana-Placeholder"))
		}
		if !strings.Contains(recBody(rec), "svg") || !strings.Contains(recBody(rec), "\u0648\u0635\u0644") {
			t.Fatal("the placeholder body is not the bilingual connect-to-sync card")
		}
		if _, _, ok, _ := mirror.GetMediaFile(ctx, "shot:"+shotA); ok {
			t.Fatal("the PLACEHOLDER was cached (it must never be a cache entry)")
		}
		// The doc row: the honest dead-wire 503, never a placeholder picture.
		docReq := httptest.NewRequest(http.MethodGet, "/api/media/screenshots/"+shotC+"/file", nil)
		h2, ok2 := reg.Lookup(docReq)
		if !ok2 {
			t.Fatal("the offline doc file GET: NOT OWNED")
		}
		rec2 := httptest.NewRecorder()
		h2.ServeHTTP(rec2, docReq)
		if rec2.Code != http.StatusServiceUnavailable || !strings.Contains(recBody(rec2), "desktop_offline") {
			t.Fatalf("the offline doc arm: %d %s", rec2.Code, recBody(rec2))
		}
	})

	_ = st
}
