package localapi

// difftest_chips_test.go — THE M25c DIFFERENTIAL CHIPS BATTERY (the D-06
// settings family's page half): the tags chips fragment arms, live vs local —
// the S16 round's own "NOT owned" gap closes (labels.go's header named it:
// the HX chips arm was a settings-page fragment, NOT owned; the page embed
// makes it the page's own transport and this battery owns it). Arms:
//
//      (1) chips_parity_en — THE chips row, byte-exact live vs local over a
//          world with a USED tag (the delete affordance rides hx-confirm with
//          the count baked into the message — Latin digits in BOTH locales
//          exactly as the wire's own template interpolates them) and an
//          UNUSED one (the bare delete); the trailing muted line is the
//          wire's own EN pair;
//      (2) chips_parity_fa — the FA arm (the me-cache's language_pref flip):
//          the same row rendered with the FA strings, byte-exact;
//      (3) chips_delete_re_render — the chips' hx-delete arm: the refreshed
//          chip row back after a delete (the settings page's
//          hx-target="#taglist" swap), byte-exact live vs local, plus the
//          drain's residue verdict (the live delete got there first — the
//          queued op drains to the 404 and drops, the outbox empties);
//      (4) create_form_pins_the_201_json_swap — D-169, the wire's OBSERVED
//          behavior pinned as-is: the create form's hx-post=/api/tags answer
//          is the 201 JSON {"ok":true,"id":…} (htmx swaps it into #taglist
//          verbatim — the wire's own oddity, never a web fix); the local arm
//          answers the same shape over the client id (the S16 contract).
import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestM25cDifferentialChips(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()
	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()
	_ = st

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

	reg := New(mirror)

	// do: the LOCAL arm (the offline story — Lane B never touches the wire).
	do := func(method, target, body string, htmx bool) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if htmx {
			req.Header.Set("HX-Request", "true")
		}
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the M25c chips arms)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	// liveFrag: the REAL server's fragment answer over the cookie jar (the
	// m11LiveFragment shape).
	liveFrag := func(method, target, body string) (int, string) {
		hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req, _ := http.NewRequest(method, st.Base+target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if method != http.MethodGet {
			req.Header.Set("Origin", client.Origin()) // the T6 gate on writes
		}
		req.Header.Set("HX-Request", "true")
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatalf("live fragment %s %s: %v", method, target, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	// live: the REAL server's JSON answer (the API client's own flow).
	live := func(method, target, body string) (int, string) {
		resp, err := client.Request(ctx, method, target, []byte(body))
		if err != nil {
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, string(resp.Body)
	}
	// chipsDiff: the byte-exact law (the M11 fragment lens, the chips' own
	// shape — no recorded degradation exists for this family).
	chipsDiff := func(name, liveBody string, rec *httptest.ResponseRecorder) {
		t.Helper()
		if rec.Body.String() != liveBody {
			n := len(liveBody)
			if rec.Body.Len() < n {
				n = rec.Body.Len()
			}
			off := 0
			for off < n && liveBody[off] == rec.Body.Bytes()[off] {
				off++
			}
			lo := off - 160
			if lo < 0 {
				lo = 0
			}
			lw := liveBody[lo:min(off+200, len(liveBody))]
			ln := recBody(rec)[lo:min(off+200, len(recBody(rec)))]
			t.Errorf("M25c %s: byte mismatch at offset %d (live %d bytes / local %d bytes)\n--- LIVE  …%s\n--- LOCAL …%s",
				name, off, len(liveBody), rec.Body.Len(), m11Clip(lw), m11Clip(ln))
		}
	}
	drain := func() {
		t.Helper()
		if _, err := engine.DrainMedia(ctx); err != nil {
			t.Fatalf("media drain: %v", err)
		}
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("post-drain pull: %v", errs)
		}
	}
	outboxEmpty := func(where string) {
		t.Helper()
		if rows, _ := mirror.ListOutbox(ctx); len(rows) != 0 {
			t.Fatalf("[%s] the outbox must be empty (every op shipped), has %+v", where, rows)
		}
	}

	// ---- THE WORLD (live): a USED tag + an UNUSED tag over one host task --
	pc, pb := live("POST", "/api/projects", `{"title":"M25c chips world","status":"planning"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct{ ID string }
	if err := json.Unmarshal([]byte(pb), &pr); err != nil {
		t.Fatalf("project decode: %v", err)
	}
	pid := pr.ID
	tc, tb := live("POST", "/api/projects/"+pid+"/devtasks", `{"title":"Chips host"}`)
	if tc != 201 {
		t.Fatalf("host create: %d %s", tc, tb)
	}
	var tr struct{ ID string }
	json.Unmarshal([]byte(tb), &tr)
	// the link-by-name create mints the USED tag with usage 1
	live("POST", "/api/devtasks/"+tr.ID+"/tags", `{"name":"m25c used"}`)
	// the UNUSED one: a bare create
	live("POST", "/api/tags", `{"name":"m25c unused","color":"#8AB8F0"}`)
	pullAll()

	// ---- (1) THE CHIPS, BYTE-EXACT (EN) -------------------------------------
	t.Run("chips_parity_en", func(t *testing.T) {
		ls, lb := liveFrag("GET", "/api/tags", "")
		if ls != 200 {
			t.Fatalf("live chips: %d %.300s", ls, lb)
		}
		rec := do("GET", "/api/tags", "", true)
		if rec.Code != 200 {
			t.Fatalf("local chips: %d %.300s", rec.Code, recBody(rec))
		}
		if v := rec.Header().Get("Vary"); v != "HX-Request" {
			t.Fatalf("the local chips must carry Vary: HX-Request (the S43 law), carries %q", v)
		}
		chipsDiff("the chips row (EN)", lb, rec)
	})

	// ---- (2) THE CHIPS, BYTE-EXACT (FA) -------------------------------------
	t.Run("chips_parity_fa", func(t *testing.T) {
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the FA me cache): %v", err)
		}
		ls, lb := liveFrag("GET", "/api/tags", "")
		if ls != 200 {
			t.Fatalf("live chips (FA): %d %.300s", ls, lb)
		}
		rec := do("GET", "/api/tags", "", true)
		if rec.Code != 200 {
			t.Fatalf("local chips (FA): %d %.300s", rec.Code, recBody(rec))
		}
		chipsDiff("the chips row (FA)", lb, rec)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the restore): %v", err)
		}
	})

	// ---- (3) THE DELETE RE-RENDER (the chips' own hx-delete arm) ------------
	t.Run("chips_delete_re_render", func(t *testing.T) {
		// the unused tag's id — the same SERVER row both sides hold (the pull
		// carried it; no create raced between).
		sc, sb := live("GET", "/api/tags", "")
		if sc != 200 {
			t.Fatalf("tags read: %d %s", sc, sb)
		}
		var payload struct {
			Tags []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"tags"`
		}
		if err := json.Unmarshal([]byte(sb), &payload); err != nil {
			t.Fatalf("tags decode: %v", err)
		}
		unused := ""
		for _, tg := range payload.Tags {
			if tg.Name == "m25c unused" {
				unused = tg.ID
			}
		}
		if unused == "" {
			t.Fatalf("the unused tag's row never found: %s", sb)
		}
		// LIVE delete (HX) → the live chips minus the tag (no force: it is
		// unused; the used tag's chip keeps its own confirm+force class).
		ls, lb := liveFrag("DELETE", "/api/tags/"+unused, "")
		if ls != 200 {
			t.Fatalf("live delete chips: %d %.300s", ls, lb)
		}
		if strings.Contains(lb, "m25c unused") {
			t.Fatalf("the live re-render must drop the deleted tag's chip: %.300s", lb)
		}
		// LOCAL delete (HX) → the same chips minus the tag + the queued op.
		rec := do("DELETE", "/api/tags/"+unused, "", true)
		if rec.Code != 200 {
			t.Fatalf("local delete chips: %d %.300s", rec.Code, recBody(rec))
		}
		if v := rec.Header().Get("Vary"); v != "HX-Request" {
			t.Fatalf("the local delete chips must carry Vary: HX-Request (the S43 law), carries %q", v)
		}
		chipsDiff("the delete re-render", lb, rec)
		// the drain: the queued delete ships against a row the LIVE delete
		// already took — the 404 residue class drops it; the outbox empties.
		drain()
		outboxEmpty("chips delete re-render")
	})

	// ---- (4) THE CREATE FORM'S PINNED 201-JSON SWAP (D-169) ------------------
	t.Run("create_form_pins_the_201_json_swap", func(t *testing.T) {
		// THE WIRE'S OBSERVED BEHAVIOR, pinned as-is (D-169 — the audit's §3
		// second find; the web fix is a named later round if the owner asks):
		// the settings page's hx-post=/api/tags answers 201 JSON — htmx
		// swaps {"ok":true,"id":…} into #taglist verbatim. The local arm
		// answers the SAME shape over the client id (the S16 contract).
		rec := do("POST", "/api/tags", `{"name":"m25c created","color":"#84fab0"}`, true)
		if rec.Code != 201 {
			t.Fatalf("the local HX create: %d %s", rec.Code, recBody(rec))
		}
		var created struct {
			Ok bool   `json:"ok"`
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(recBody(rec)), &created); err != nil {
			t.Fatalf("the local HX create decode: %v (%s)", err, recBody(rec))
		}
		if !created.Ok || created.ID == "" {
			t.Fatalf("the local HX create must answer the wire's own {ok,id} shape, got %s", recBody(rec))
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("the local HX create must answer JSON (the pinned swap's own bytes), content-type %q", ct)
		}
		// the LIVE shape: the wire's own answer on the same kind of create.
		lc, lb := live("POST", "/api/tags", `{"name":"m25c live created","color":"#84fab0"}`)
		if lc != 201 {
			t.Fatalf("the live create: %d %s", lc, lb)
		}
		var liveCreated struct {
			Ok bool   `json:"ok"`
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(lb), &liveCreated); err != nil {
			t.Fatalf("the live create decode: %v (%s)", err, lb)
		}
		if !liveCreated.Ok || liveCreated.ID == "" {
			t.Fatalf("the live create must answer {ok,id}, got %s", lb)
		}
		// the drain ships the local create; the pull's whole-set replace
		// reconciles the two minted ids (the S16 contract); the outbox
		// empties.
		drain()
		outboxEmpty("create form 201 swap")
	})
}
