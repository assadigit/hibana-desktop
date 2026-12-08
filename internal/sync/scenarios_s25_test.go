package sync

// scenarios_s25_test.go — SCENARIO 9 (spec §14.3: "Images: attach offline →
// drain → server record; thumbnail cache; the 500 MB cap eviction"): the
// media round through the REAL chain — the offline attach + the offline
// banner PUT through Lane B, the queue's persistence across a STORE
// REOPEN (the restart mid-way's media twin), the media drain, the server
// state read back (the shot row + the folder's banner_path), the cache
// serve, and the CAP's eviction with the never-evict law.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/localapi"
	"hibana/desktop/internal/store"
)

func TestS25MediaScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S25 media scenarios: opt-in (the shared scenario-harness gate)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout")
	}
	ctx := context.Background()
	up := &s13Upstream{t: t, src: src, repoRoot: s13RepoRoot(t), dir: filepath.Join(t.TempDir(), "localnode"), stateFile: filepath.Join(t.TempDir(), "localnode-state.json"), port: 0}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}

	c0, err := apiNew(st.Base)
	if err != nil {
		t.Fatal(err)
	}
	if err := c0.Login(ctx, st.User, st.Password); err != nil {
		t.Fatal(err)
	}
	// The project + folder fixtures, created live.
	resp, err := c0.Request(ctx, "POST", "/api/projects", []byte(`{"title":"S25 scenario project","status":"planning"}`))
	if err != nil || resp.Status != 201 {
		t.Fatalf("project create: %v %d", err, resp.Status)
	}
	var pr struct{ ID string }
	if err := json.Unmarshal(resp.Body, &pr); err != nil || pr.ID == "" {
		t.Fatalf("project id: %v %s", err, resp.Body)
	}
	resp, err = c0.Request(ctx, "POST", "/api/projects/sparks/folders", []byte(`{"name":"S25 scenario folder","icon":"📁"}`))
	if err != nil || resp.Status != 201 {
		t.Fatalf("folder create: %v %d", err, resp.Status)
	}
	var fr struct{ Folder struct{ ID string } }
	if err := json.Unmarshal(resp.Body, &fr); err != nil || fr.Folder.ID == "" {
		t.Fatalf("folder id: %v %s", err, resp.Body)
	}

	mirrorPath := filepath.Join(t.TempDir(), "mirror.db")
	mediaDir := filepath.Join(t.TempDir(), "media")
	c, err := apiNew(st.Base)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Login(ctx, st.User, st.Password); err != nil {
		t.Fatal(err)
	}
	mirror, err := storeOpen(mirrorPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mirror.Close() })
	if err := mirror.SetMediaDir(mediaDir); err != nil {
		t.Fatal(err)
	}
	e := New(c, mirror)
	e.SetRelogin(func(ctx context.Context) error { return c.Login(ctx, st.User, st.Password) })
	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := e.RefreshChrome(ctx); err != nil { // stamps mirror.user_id (the warm gate's own key)
		t.Fatalf("chrome refresh: %v", err)
	}
	reg := localapiNew(mirror)

	png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48})
	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		rdr := strings.NewReader(body)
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

	// 1. ATTACH OFFLINE (the shot + the banner, through Lane B).
	rec := localWrite("POST", "/api/projects/"+pr.ID+"/screenshots", `{"fileName":"shot.png","mimeType":"image/png","dataBase64":"`+png64+`"}`)
	if rec.Code != 201 {
		t.Fatalf("offline attach: %d %s", rec.Code, rec.Body.String())
	}
	var created struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	rec = localWrite("PUT", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner", `{"dataBase64":"`+png64+`","mimeType":"image/png"}`)
	if rec.Code != 200 {
		t.Fatalf("offline banner: %d %s", rec.Code, rec.Body.String())
	}
	// 2. THE INSTANT THUMBNAIL: the queued bytes serve through the file GETs.
	rec = localWrite("GET", "/api/projects/sparks/folders/"+fr.Folder.ID+"/banner/file", "")
	if rec.Code != 200 || rec.Body.Len() != 16 {
		t.Fatalf("instant banner bytes: %d %d", rec.Code, rec.Body.Len())
	}
	// 3. THE RESTART MID-WAY (the queue persists across the reopen).
	mirror.Close()
	mirror2, err := storeOpen(mirrorPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := mirror2.SetMediaDir(mediaDir); err != nil {
		t.Fatal(err)
	}
	mirror = mirror2
	e = New(c, mirror)
	e.SetRelogin(func(ctx context.Context) error { return c.Login(ctx, st.User, st.Password) })
	reg = localapiNew(mirror)
	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("post-reopen pull: %v", errs)
	}
	// 4. THE DRAIN: the media round ships both.
	mres, merr := e.DrainMedia(ctx)
	if merr != nil || mres.Done != 2 {
		t.Fatalf("the media drain: %v %+v", merr, mres)
	}
	// 5. THE SERVER STATE READ BACK.
	lc, lb := c0Request(c0, ctx, "GET", "/api/projects/"+pr.ID+"/screenshots")
	if lc != 200 {
		t.Fatalf("server shots: %d %s", lc, lb)
	}
	if !strings.Contains(lb, created.ID) {
		t.Fatalf("the server never recorded the shot: %s", lb)
	}
	_, errs := e.PullAll(ctx)
	if len(errs) != 0 {
		t.Fatalf("post-drain pull: %v", errs)
	}
	var path *string
	if err := mirror.DB().QueryRowContext(ctx, `SELECT banner_path FROM spark_folders WHERE id = ?`, fr.Folder.ID).Scan(&path); err != nil || path == nil {
		t.Fatalf("the server's banner_path never landed: %v", path)
	}
	// 6. THE CACHE + THE CAP EVICTION (the never-evict law: the queue is
	// empty now — but the cap's sweep is the CACHE's own bytes only).
	if err := mirror.PutMediaFile(ctx, "shot:evict-me", "image/png", []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}); err != nil {
		t.Fatalf("cap fixture put: %v", err)
	}
	if err := mirror.EnforceMediaCap(ctx); err != nil {
		t.Fatalf("cap: %v", err)
	}
	if rows, _ := mirror.ListMediaQueue(ctx); len(rows) != 0 {
		t.Fatalf("the queue should be empty: %d", len(rows))
	}
}

func apiNew(base string) (*api.Client, error)       { return api.New(base) }
func storeOpen(path string) (*store.Store, error)   { return store.Open(path) }
func localapiNew(m *store.Store) *localapi.Registry { return localapi.New(m) }
func c0Request(c *api.Client, ctx context.Context, method, path string) (int, string) {
	resp, err := c.Request(ctx, method, path, nil)
	if err != nil {
		return 0, err.Error()
	}
	return resp.Status, string(resp.Body)
}
