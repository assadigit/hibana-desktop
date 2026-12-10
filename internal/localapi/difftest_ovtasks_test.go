package localapi

// difftest_ovtasks_test.go — THE M6 DIFFERENTIAL BATTERY (offline-1to1
// Phase 3 Tier 1, the M5 q-arm precedent's shape: the web's grammar, the
// differential against the real localnode proving the parity, never a looser
// local re-invention): the All-tasks view + the archive shelf, live vs
// local.
//
// Arms:
//   (1) the ov-tasks JSON — all four statuses + the default (planned) arm +
//       the honest-empty arm + the 400 invalid_status arm;
//   (2) the ov-tasks FRAGMENT (HX-Request) — byte-exact per status + the
//       empty state + the FA render (the language round: the live PATCH +
//       RefreshChrome, then the same arms again in Farsi);
//   (3) the archive shelf fragment (HX-Request) — byte-exact with the
//       seeded parked row + its tag chip, EN + FA, and the EMPTY state
//       (the fixture's fresh account has none parked before the seed);
//   (4) THE UNARCHIVE SHELF WRITE ARM — the local Restore button through the
//       real router (Lane B: S17's owned write + this round's shelf
//       re-render), the outbox op, the drain, then the LIVE shelf fragment
//       read back — byte-equal to the local answer (the §14.3 rule: the
//       server state read back is the assertion);
//   (5) the fall-through gates — the list's OTHER htmx arms stay Lane C
//       (the S15 law holds), the toast unarchive arm stays Lane C.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

func TestM6DifferentialOvTasks(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M6 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx := context.Background()

	// --- the real server + the production-populated mirror (the S15 boot) --
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       os.Getenv("HIBANA_S13_SRC"),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
	}
	if up.src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	up.port = st.Port
	client, err := api.New(st.Base)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	if err := client.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome (the me-cache capture): %v", err)
	}
	if !mirror.MirrorWarm(ctx) {
		t.Fatal("the mirror must be warm after PullAll + RefreshChrome")
	}
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	// live: the plain JSON reads through the real API client (no ETag store).
	live := func(method, path string) *api.Response {
		t.Helper()
		resp, lerr := client.RequestFresh(ctx, method, path, nil)
		if lerr != nil {
			if se, ok := lerr.(*api.StatusError); ok {
				return &api.Response{Status: se.Status, Body: []byte(se.Body)}
			}
			t.Fatalf("live %s %s: %v", method, path, lerr)
		}
		return resp
	}
	// seedLive: a live write through the real API client (the fixture rows).
	seedLive := func(method, path string, body []byte) *api.Response {
		t.Helper()
		resp, lerr := client.RequestFresh(ctx, method, path, body)
		if lerr != nil {
			if se, ok := lerr.(*api.StatusError); ok {
				return &api.Response{Status: se.Status, Body: []byte(se.Body)}
			}
			t.Fatalf("seedLive %s %s: %v", method, path, lerr)
		}
		return resp
	}
	// liveHTMX: the fragment reads — the api client NEVER sends HX-Request
	// (client.go do()'s own §3 law), so the htmx arms ride a raw client over
	// the SAME cookie jar (the fixture session).
	liveHTMX := func(method, path string, body []byte) (int, http.Header, string) {
		t.Helper()
		hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
		var rdr io.Reader
		if body != nil {
			rdr = bytes.NewReader(body)
		}
		req, rerr := http.NewRequestWithContext(ctx, method, st.Base+path, rdr)
		if rerr != nil {
			t.Fatalf("liveHTMX new: %v", rerr)
		}
		req.Header.Set("HX-Request", "true")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, rerr := hc.Do(req)
		if rerr != nil {
			t.Fatalf("liveHTMX %s %s: %v", method, path, rerr)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, string(b)
	}
	// local: through the REAL router (Lane B consult).
	local := func(method, target string, htmx bool) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		if htmx {
			req.Header.Set("HX-Request", "true")
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// ---- the live seed (the real API): the ov-tasks carrier + the parked row
	// ---- the battery's own fixtures, distinct names, ms-apart stamps.
	catID := ""
	{
		resp := seedLive(http.MethodPost, "/api/categories", []byte(`{"name":"M6 Diff Category","color_fill":"#DEF0CC","color_text":"#476827"}`))
		if resp.Status != 201 {
			t.Fatalf("category create: %d %s", resp.Status, resp.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &cr); err != nil || cr.ID == "" {
			t.Fatalf("category parse: %v %s", err, resp.Body)
		}
		catID = cr.ID
	}
	carrierID := ""
	{
		resp := seedLive(http.MethodPost, "/api/projects", []byte(`{"title":"M6 OVT Carrier","description":"the battery's carrier","status":"developing"}`))
		if resp.Status != 201 {
			t.Fatalf("carrier create: %d %s", resp.Status, resp.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &cr); err != nil || cr.ID == "" {
			t.Fatalf("carrier parse: %v %s", err, resp.Body)
		}
		carrierID = cr.ID
	}
	seedTask := func(title, status string, withCat bool) {
		t.Helper()
		body := `{"title":"` + title + `","status":"` + status + `"`
		if withCat {
			body += `,"category_id":"` + catID + `"`
		}
		body += `}`
		resp := seedLive(http.MethodPost, "/api/projects/"+carrierID+"/devtasks", []byte(body))
		if resp.Status != 201 {
			t.Fatalf("task create %s (%s): %d %s", title, status, resp.Status, resp.Body)
		}
		time.Sleep(5 * time.Millisecond) // distinct updated_at stamps (the ORDER BY tie guard)
	}
	// Enable the category on the carrier (S152's own law: a task's category
	// must be one of the project's enabled picker set).
	{
		resp := seedLive(http.MethodPut, "/api/projects/"+carrierID+"/categories", []byte(`{"ids":["`+catID+`"]}`))
		if resp.Status != 200 {
			t.Fatalf("carrier category enable: %d %s", resp.Status, resp.Body)
		}
	}
	seedTask("M6 planned categorized", "planned", true)
	seedTask("M6 planned plain", "planned", false)
	seedTask("M6 in progress item", "in_progress", false)
	seedTask("M6 idea item", "idea", false)
	// 'bug' stays unseeded: the honest-empty arm.
	parkedID := ""
	{
		resp := seedLive(http.MethodPost, "/api/projects", []byte(`{"title":"M6 Parked Idea","description":"the battery's parked row","status":"spark"}`))
		if resp.Status != 201 {
			t.Fatalf("parked create: %d %s", resp.Status, resp.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &cr); err != nil || cr.ID == "" {
			t.Fatalf("parked parse: %v %s", err, resp.Body)
		}
		parkedID = cr.ID
		resp = seedLive(http.MethodPost, "/api/projects/"+parkedID+"/tags", []byte(`{"name":"m6 shelf tag"}`))
		if resp.Status != 201 {
			t.Fatalf("parked tag: %d %s", resp.Status, resp.Body)
		}
		resp = seedLive(http.MethodPost, "/api/projects/"+parkedID+"/archive", []byte(`{}`))
		if resp.Status != 200 {
			t.Fatalf("parked archive: %d %s", resp.Status, resp.Body)
		}
	}
	pullAll()

	// ---- the comparison helpers (the S15 rules, verbatim in spirit) --------
	assertJSON := func(name, path string) {
		t.Helper()
		srv := live(http.MethodGet, path)
		loc := local(http.MethodGet, path, false)
		if loc.Code != srv.Status {
			t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, srv.Status, loc.Code, loc.Body.String())
			return
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Errorf("[%s] content-type: local %q", name, lct)
		}
		if d := normalizeETag(srv.ETag); d != normalizeETag(loc.Header().Get("ETag")) {
			t.Errorf("[%s] etag class: server %q vs local %q", name, srv.ETag, loc.Header().Get("ETag"))
		}
		var sv, lv any
		if err := json.Unmarshal(srv.Body, &sv); err != nil {
			t.Fatalf("[%s] server JSON decode: %v (%.200s)", name, err, srv.Body)
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("[%s] local JSON decode: %v (%.200s)", name, err, loc.Body.String())
		}
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("[%s] body divergence at %s\n  server: %.600s\n  local : %.600s", name, d, clip(srv.Body), loc.Body.String())
		}
	}
	assertFrag := func(name, path string) {
		t.Helper()
		scode, shdr, sbody := liveHTMX(http.MethodGet, path, nil)
		loc := local(http.MethodGet, path, true)
		if loc.Code != scode {
			t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, scode, loc.Code, loc.Body.String())
			return
		}
		if lct := loc.Header().Get("Content-Type"); lct != "text/html; charset=UTF-8" {
			t.Errorf("[%s] content-type: local %q", name, lct)
		}
		if d := normalizeETag(shdr.Get("ETag")); d != normalizeETag(loc.Header().Get("ETag")) {
			t.Errorf("[%s] etag class: server %q vs local %q", name, shdr.Get("ETag"), loc.Header().Get("ETag"))
		}
		if loc.Body.String() != sbody {
			if out := os.Getenv("HIBANA_M6_DUMP"); out != "" {
				_ = os.WriteFile(filepath.Join(out, strings.ReplaceAll(name, " ", "_")+"_srv.html"), []byte(sbody), 0o644)
				_ = os.WriteFile(filepath.Join(out, strings.ReplaceAll(name, " ", "_")+"_loc.html"), []byte(loc.Body.String()), 0o644)
			}
			t.Errorf("[%s] fragment bytes: %d server bytes vs %d local bytes (first divergence at byte %d)\n  server: %.500s\n  local : %.500s",
				name, len(sbody), loc.Body.Len(), firstByteDiff([]byte(sbody), []byte(loc.Body.String())), clip([]byte(sbody)), loc.Body.String())
		}
	}

	// ---- ARM 1: the ov-tasks JSON ----------------------------------------
	t.Run("the_ov_json", func(t *testing.T) {
		assertJSON("the default (planned) arm", "/api/ov-tasks")
		assertJSON("the idea arm", "/api/ov-tasks?status=idea")
		assertJSON("the planned arm", "/api/ov-tasks?status=planned")
		assertJSON("the in_progress arm", "/api/ov-tasks?status=in_progress")
		assertJSON("the bug arm (the honest empty)", "/api/ov-tasks?status=bug")
	})
	// The 400 arm: the exact status + body on both sides.
	t.Run("the_invalid_status_arm", func(t *testing.T) {
		srv := live(http.MethodGet, "/api/ov-tasks?status=bogus")
		loc := local(http.MethodGet, "/api/ov-tasks?status=bogus", false)
		if loc.Code != srv.Status || loc.Code != 400 {
			t.Errorf("the 400 arm: server %d vs local %d (want 400; local body: %.200s)", srv.Status, loc.Code, loc.Body.String())
			return
		}
		if strings.TrimSpace(loc.Body.String()) != strings.TrimSpace(string(srv.Body)) {
			t.Errorf("the 400 body: server %q vs local %q", srv.Body, loc.Body.String())
		}
	})

	// ---- ARM 2: the ov-tasks fragments (byte-exact) -----------------------
	t.Run("the_ov_fragments", func(t *testing.T) {
		assertFrag("the default (planned) fragment", "/api/ov-tasks")
		assertFrag("the idea fragment", "/api/ov-tasks?status=idea")
		assertFrag("the planned fragment", "/api/ov-tasks?status=planned")
		assertFrag("the in_progress fragment", "/api/ov-tasks?status=in_progress")
		assertFrag("the bug fragment (the empty state)", "/api/ov-tasks?status=bug")
	})

	// ---- ARM 3: the archive shelf fragment (byte-exact) -------------------
	t.Run("the_archive_shelf_fragment", func(t *testing.T) {
		assertFrag("the shelf with the parked row", "/api/projects?archived=1")
	})

	// ---- ARM 3b: the FA round (the language, through the real chain) -------
	t.Run("the_fa_round", func(t *testing.T) {
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("the FA patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the FA me cache): %v", err)
		}
		assertFrag("the FA planned fragment", "/api/ov-tasks?status=planned")
		assertFrag("the FA bug fragment (the FA empty state)", "/api/ov-tasks?status=bug")
		assertFrag("the FA shelf fragment", "/api/projects?archived=1")
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("the EN restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the EN restore): %v", err)
		}
	})

	// ---- ARM 4: THE UNARCHIVE SHELF WRITE ARM ------------------------------
	t.Run("the_unarchive_shelf_write", func(t *testing.T) {
		// The pre-state: the local shelf equals the live shelf (both carry
		// the parked row).
		_, _, pre := liveHTMX(http.MethodGet, "/api/projects?archived=1", nil)
		locPre := local(http.MethodGet, "/api/projects?archived=1", true)
		if locPre.Body.String() != pre {
			t.Fatalf("the pre-state diverged before the write arm ran (%d vs %d bytes)", len(pre), locPre.Body.Len())
		}
		if !strings.Contains(pre, `data-project-id="`+parkedID+`"`) {
			t.Fatal("the parked row is missing from the shelf (the seed drifted)")
		}
		// The Restore button: the local write through the REAL router.
		loc := local(http.MethodPost, "/api/projects/"+parkedID+"/unarchive?shelf=1", true)
		if loc.Code != 200 {
			t.Fatalf("the shelf restore: %d %s", loc.Code, loc.Body.String())
		}
		if strings.Contains(loc.Body.String(), `data-project-id="`+parkedID+`"`) {
			t.Fatal("the restored row must leave the shelf fragment (the in-place disappearance)")
		}
		if ct := loc.Header().Get("Content-Type"); ct != "text/html; charset=UTF-8" {
			t.Errorf("the shelf re-render content-type: %q", ct)
		}
		if et := loc.Header().Get("ETag"); et != "" {
			t.Errorf("the shelf re-render carries no validator (index.ts:996's bare c.html); got %q", et)
		}
		// The outbox carries the op; the drain ships it.
		pending, err := mirror.ListOutbox(ctx, "pending")
		if err != nil {
			t.Fatalf("ListOutbox: %v", err)
		}
		if len(pending) != 1 {
			t.Fatalf("the outbox after the shelf restore: %d pending ops (want 1)", len(pending))
		}
		if _, derr := engine.Drain(ctx); derr != nil {
			t.Fatalf("drain: %v", derr)
		}
		// The server truth read back: the live shelf fragment must equal
		// the local answer (§14.3 — the row is gone server-side too).
		scode, _, sbody := liveHTMX(http.MethodGet, "/api/projects?archived=1", nil)
		if scode != 200 {
			t.Fatalf("the live shelf after the drain: %d", scode)
		}
		if sbody != loc.Body.String() {
			t.Errorf("the drain's shelf truth: %d server bytes vs %d local bytes (first divergence at byte %d)\n  server: %.400s\n  local : %.400s",
				len(sbody), loc.Body.Len(), firstByteDiff([]byte(sbody), []byte(loc.Body.String())), clip([]byte(sbody)), loc.Body.String())
		}
		if strings.Contains(sbody, `data-project-id="`+parkedID+`"`) {
			t.Fatal("the live shelf still carries the restored row (the drain never landed)")
		}
		pullAll() // reconcile the mirror with the drained truth for the arms below
	})

	// ---- ARM 5: the fall-through gates (the S15 law holds) -----------------
	t.Run("the_fall_through_gates", func(t *testing.T) {
		// The list's OTHER htmx arms stay Lane C: the projects page's own
		// surfaces (archived absent or 0) ride the proxy — the server's own
		// fragment comes back (text/html, the live truth).
		for _, p := range []string{"/api/projects?status=planning&view=cards", "/api/projects?archived=0", "/api/projects?stale=1"} {
			loc := local(http.MethodGet, p, true)
			if loc.Code != 200 {
				t.Errorf("[fall-through %s] the server's own fragment must answer (got %d: %.200s)", p, loc.Code, loc.Body.String())
				continue
			}
			if ct := loc.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
				t.Errorf("[fall-through %s] the live fragment is text/html, got %q", p, ct)
			}
		}
		// The toast unarchive arm (no shelf=1) is NOT owned: the registry
		// itself must decline it (the project page's surface).
		hx := httptest.NewRequest(http.MethodPost, "/api/projects/"+parkedID+"/unarchive", nil)
		hx.Header.Set("HX-Request", "true")
		if _, ok := reg.Lookup(hx); ok {
			t.Error("the toast unarchive arm must stay Lane C (only the shelf=1 arm is M6's)")
		}
		// The ov-tasks POST method falls through (the server's own 404/405).
		if _, ok := reg.Lookup(httptest.NewRequest(http.MethodPost, "/api/ov-tasks", nil)); ok {
			t.Error("POST /api/ov-tasks is not an owned surface")
		}
	})
}
