package localapi

// difftest_todo_test.go — THE S19 DIFFERENTIAL CONTRACT BATTERY (spec §14.2,
// row S19): the same fixtures into a real local Node hibana-source AND the
// Go mirror, the same requests to both, the normalized comparison must hold.
//
// The honest chain (the S15 harness, shared with this file's package):
//
//	localnode (the real server, seeded through the real API)
//	    → engine.PullAll (the mirror is populated the production way — the
//	      delta walk, the todo scope's whole families)
//	    → RefreshChrome (the me cache — the board ctx's lang/tz source)
//	    → the same GET, live (client.RequestFresh) vs local (through the
//	      real ROUTER, Lane B before Lane C)
//	    → the comparison below.
//
// THE COMPARISON RULES (the S15 normalizer's, extended for the todo reads):
//
//	1. STATUS: exact.
//	2. CONTENT-TYPE: exact (application/json for the JSON arms;
//	   text/html; charset=UTF-8 for the fragment arms — the samples' pins).
//	3. ETAG: the board JSON's presence + grammar (rule 3 — the VALUE is
//	   per-request noise); the archive JSON carries NO validator (the
//	   server's bare c.json) — the local side must agree on absence.
//	4. JSON BODIES: deep-compared, objects unordered, arrays ordered —
//	   EXCEPT the board's tasks-by-quadrant arrays and the archive's tasks
//	   array, which compare as SETS BY ID: the server's array order is the
//	   rowid artifact of an ORDER-BY-less scan (quadrants.ts:33-57,
//	   archive.ts:49) — NOT derivable from the mirror's delta-apply order;
//	   the page's own renderer sorts (pinned → pos, sadhana-page.js:553-558)
//	   so the wire order is not a contract. The updates array INSIDE each
//	   task IS ordered (created_at DESC, id DESC — the window's ORDER BY)
//	   and compares ordered.
//	5. NOTHING ELSE normalized: ids, timestamps, totals, tag sets compare
//	   exactly.
//	6. HTML BODIES (the focus + rename fragments): byte-exact — both sides
//	   render the same fixture rows through the same templates.
//
// Gate: the shared S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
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
	"hibana/desktop/internal/sync"
)

func TestS19DifferentialTodo(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S19 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- boot the real server (the shared harness) --------------------------
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       src,
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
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
	t.Logf("localnode up: %s (db %s)", st.Base, st.DbPath)

	// --- login + the mirror, the production way ----------------------------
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
	engine := sync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	pullAll := func() {
		t.Helper()
		_, errs := engine.PullAll(ctx)
		for _, e := range errs {
			t.Fatalf("PullAll (the production mirror population path): %v", e)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome (the me-cache capture): %v", err)
	}
	if warm := mirror.MirrorWarm(ctx); !warm {
		t.Fatal("the mirror must be warm after PullAll + RefreshChrome")
	}

	// --- the router: the REAL Lane B wiring ---------------------------------
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	live := func(method, path string) *api.Response {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, nil)
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				return &api.Response{Status: se.Status, Body: []byte(se.Body)}
			}
			t.Fatalf("live %s %s: %v", method, path, err)
		}
		return resp
	}
	local := func(method, target string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		req.Header.Set("Accept", "application/json")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// assertJSONDiff — the §14.2 comparison with the todo's SETS rule.
	assertJSONDiff := func(name, path string) {
		t.Helper()
		srv := live(http.MethodGet, path)
		loc := local(http.MethodGet, path)
		if loc.Code != srv.Status {
			t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, srv.Status, loc.Code, loc.Body.String())
			return
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Errorf("[%s] content-type: local %q (the contract: application/json)", name, lct)
		}
		// The etag class: the board carries the validator, the archive does
		// not (the samples' pinned headers) — compare the CLASS only.
		if normalizeETag(srv.ETag) != normalizeETag(loc.Header().Get("ETag")) {
			t.Errorf("[%s] etag class: server %q vs local %q", name, normalizeETag(srv.ETag), normalizeETag(loc.Header().Get("ETag")))
		}
		var sv, lv any
		if err := json.Unmarshal(srv.Body, &sv); err != nil {
			t.Fatalf("[%s] server JSON decode: %v (%.200s)", name, err, srv.Body)
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("[%s] local JSON decode: %v (%.200s)", name, err, loc.Body.String())
		}
		sv = sortUnorderedArrays(sv)
		lv = sortUnorderedArrays(lv)
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("[%s] body divergence at %s\n  server: %.600s\n  local : %.600s", name, d, clip(srv.Body), clip(loc.Body.Bytes()))
		}
	}

	// assertHTMLDiff — the fragment arms: byte-exact (rule 6).
	assertHTMLDiff := func(name, path string) {
		t.Helper()
		srv := live(http.MethodGet, path)
		loc := local(http.MethodGet, path)
		if loc.Code != srv.Status {
			t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, srv.Status, loc.Code, loc.Body.String())
			return
		}
		if lct := loc.Header().Get("Content-Type"); lct != "text/html; charset=UTF-8" {
			t.Errorf("[%s] content-type: local %q (the samples' fragment contract)", name, lct)
		}
		if loc.Header().Get("ETag") != "" {
			t.Errorf("[%s] the fragment arms carry no validator (the samples' headers); local sent %q", name, loc.Header().Get("ETag"))
		}
		if loc.Body.String() != string(srv.Body) {
			if out := os.Getenv("HIBANA_S19_DUMP"); out != "" {
				base := filepath.Join(out, strings.ReplaceAll(strings.ReplaceAll(name, " ", "_"), "(", "")+"_")
				_ = os.WriteFile(base+"srv.html", srv.Body, 0o644)
				_ = os.WriteFile(base+"loc.html", []byte(loc.Body.String()), 0o644)
			}
			t.Errorf("[%s] html body: %d server bytes vs %d local bytes (first divergence at byte %d)\n  server: %.500s\n  local : %.500s",
				name, len(srv.Body), loc.Body.Len(), firstByteDiff(srv.Body, []byte(loc.Body.String())),
				clip(srv.Body), clip(loc.Body.Bytes()))
		}
	}

	// ------------------------------------------------------------------ cases

	t.Run("the_board_json", func(t *testing.T) {
		assertJSONDiff("the board (EN)", "/api/sadhana")
	})

	t.Run("the_archive_json", func(t *testing.T) {
		assertJSONDiff("the archive (EN)", "/api/sadhana/archive")
	})

	t.Run("the_focus_fragments", func(t *testing.T) {
		for _, q := range []string{"1", "2", "3", "4"} {
			assertHTMLDiff("the focus zone q"+q, "/api/sadhana/focus/"+q)
		}
	})

	t.Run("the_rename_fragments", func(t *testing.T) {
		for _, q := range []string{"1", "2", "3", "4"} {
			assertHTMLDiff("the rename form q"+q, "/api/sadhana/rename/"+q)
		}
	})

	t.Run("the_invalid_quadrant_arms", func(t *testing.T) {
		// The Number() → NaN → ![1,2,3,4].includes arm: the 400 invalid_input,
		// the samples' captured body — on BOTH sides.
		for _, p := range []string{"/api/sadhana/focus/9", "/api/sadhana/focus/abc", "/api/sadhana/rename/9", "/api/sadhana/rename/abc"} {
			srv := live(http.MethodGet, p)
			loc := local(http.MethodGet, p)
			if loc.Code != srv.Status {
				t.Errorf("[%s] status: server %d vs local %d", p, srv.Status, loc.Code)
				continue
			}
			if loc.Code != http.StatusBadRequest {
				t.Errorf("[%s] expected the 400 arm, got %d", p, loc.Code)
			}
			if strings.TrimSpace(loc.Body.String()) != strings.TrimSpace(string(srv.Body)) {
				t.Errorf("[%s] body: server %q vs local %q", p, srv.Body, loc.Body.String())
			}
		}
	})

	t.Run("the_fa_arms", func(t *testing.T) {
		// The FA pass: PATCH the fixture user's language to fa, re-pull the
		// chrome (the me cache is what the local ctx reads), compare the
		// board JSON + the fragments in FA, then restore.
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the FA me cache): %v", err)
		}
		assertJSONDiff("the board (FA)", "/api/sadhana")
		assertHTMLDiff("the focus zone q1 (FA)", "/api/sadhana/focus/1")
		assertHTMLDiff("the focus zone q3 (FA — the recurring card)", "/api/sadhana/focus/3")
		assertHTMLDiff("the rename form q2 (FA)", "/api/sadhana/rename/2")
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the restore): %v", err)
		}
	})

	t.Run("the_htmx_arms_stay_live", func(t *testing.T) {
		// The HX-Request arms of the board + the archive are NOT owned (the
		// dashboard's zone surfaces — the S15 htmx-arm law): they must fall
		// through to the live server through Lane C.
		for _, p := range []string{"/api/sadhana", "/api/sadhana/archive"} {
			req := httptest.NewRequest(http.MethodGet, p, nil)
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Accept", "application/json")
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code == 0 {
				t.Fatal("the htmx arm produced no response")
			}
			// Served by the SERVER (Lane C): the fragment answer carries the
			// text/html content type; an owned JSON arm would answer
			// application/json — the discriminator.
			if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
				t.Errorf("[%s htmx] the zone arm must ride Lane C (text/html), got %q %q", p, rec.Header().Get("Content-Type"), rec.Body.String()[:min(200, rec.Body.Len())])
			}
		}
	})

	t.Run("the_cold_mirror_falls_through", func(t *testing.T) {
		// A COLD mirror (no user + no pull) must not own the sadhana reads —
		// the request rides Lane C to the server (the cold-start passthrough
		// law; the registry gates on MirrorWarm).
		cold, err := store.Open(filepath.Join(t.TempDir(), "cold.db"))
		if err != nil {
			t.Fatalf("cold store: %v", err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		coldRt, err := router.New(router.Options{Client: client, Local: coldReg})
		if err != nil {
			t.Fatalf("cold router: %v", err)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/sadhana", nil)
		rec := httptest.NewRecorder()
		coldRt.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("the cold passthrough must reach the live server (200), got %d", rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("the cold passthrough must answer the server's JSON: %v", err)
		}
		if body["ok"] != true {
			t.Fatalf("the cold passthrough must answer the server's board payload, got %q", rec.Body.String()[:200])
		}
	})
}

// sortUnorderedArrays applies the battery's SETS rule: the board's
// tasks-by-quadrant arrays + the archive's tasks array are normalized to
// id-sorted arrays (the order is the server's rowid artifact — not a
// contract; the page sorts client-side). Every other array keeps its order
// (the updates arrays are deterministic — created_at DESC, id DESC).
func sortUnorderedArrays(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	if tasks, has := m["tasks"]; has {
		if tm, ok := tasks.(map[string]any); ok {
			for q, arr := range tm {
				if list, ok := arr.([]any); ok {
					tm[q] = sortByID(list)
				}
			}
		}
	}
	return m
}

// sortByID sorts one array of objects by its "id" member.
func sortByID(list []any) []any {
	idx := map[string]int{}
	for _, it := range list {
		if om, ok := it.(map[string]any); ok {
			if id, ok := om["id"].(string); ok {
				idx[id] = 1
			}
		}
	}
	if len(idx) != len(list) {
		return list // not id-keyed — keep the order (ordered comparison)
	}
	out := append([]any(nil), list...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0; j-- {
			a, _ := out[j].(map[string]any)["id"].(string)
			b, _ := out[j-1].(map[string]any)["id"].(string)
			if a >= b {
				break
			}
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

