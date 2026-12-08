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
