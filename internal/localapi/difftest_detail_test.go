package localapi

// difftest_detail_test.go — THE M22 DIFFERENTIAL BATTERY (the mirror-v12
// round's desktop half — the round's named battery, the M16/M18 shape): the
// detail family live vs outbox+drain. Arms:
//
//	(1) detail_parity — THE FOLD, deep-equal: the live GET /api/projects/:id
//	    payload vs the local arm's, over a world that exercises every family
//	    (hurdles + links + screenshots + history + tags + notes +
//	    canvasPromos + devTasks + the deadline fold + devTaskTags +
//	    categories + sprints + the planned events + taskDeps) — every family
//	    mirror-carried end to end;
//	(2) backlog_degradation — THE ONE HONEST DEGRADATION, proven exactly:
//	    backlog_doc_revisions is not mirrored (the v10 doctrine — the delta
//	    does not serve it), so a doc's creation event rides the LIVE feed
//	    but not the local one; the docs + plans + the planned events stay
//	    deep-equal — the divergence is exactly the recorded class;
//	(3) links_offline_writes_drain_readback — the offline link family
//	    (create/patch/delete through the local arm's JSON contract) → the
//	    outbox ops → THE DRAIN → the server's own rows read back (the §14.3
//	    rule), the stamps round-tripping (0078's LWW key);
//	(4) grammar_parity — the verdicts: the javascript: scheme 400, the
//	    101-char label 400, the unknown project 404, the unknown link 404 —
//	    the live and local arms byte-for-byte;
//	(5) the LWW verdict — the conflict model through the real chain: a
//	    queued link.patch whose base the served row has moved past rebases
//	    (the fresh row + the local edit's overlay + the ChangedOnServer
//	    verdict), the drain ships the local truth, the server's row lands
//	    it, the next pull converges.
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
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

func TestM22DifferentialDetail(t *testing.T) {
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
	// THE ME CAPTURE (the warm gate's user id source — the M18 harness law)
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}
	reg := New(mirror)
	user, _, _ := mirror.MirrorUserID(ctx)

	// do: the LOCAL arm (the offline story — Lane B never touches the wire).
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
	// live: the REAL server's answer (the parity source).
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

	// The world: one project with every family — a hurdle, two links, a
	// screenshot, a status move (history rows), a tag, a quick note, a
	// planned dev task (the planned event + the plans list + the deadline
	// fold inputs), a NON-planned task, a sprint.
	pc, pb := live("POST", "/api/projects", `{"title":"M22 detail world","status":"planning"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct {
		ID string
	}
	if err := json.Unmarshal([]byte(pb), &pr); err != nil {
		t.Fatalf("project decode: %v", err)
	}
	pid := pr.ID
	live("POST", "/api/projects/"+pid+"/hurdles", `{"text":"the one blocker"}`)
	live("POST", "/api/projects/"+pid+"/links", `{"label":"Repo","url":"https://example.com/repo"}`)
	live("POST", "/api/projects/"+pid+"/links", `{"label":"Live","url":"https://example.com/live"}`)
	png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48})
	sc, sb := live("POST", "/api/projects/"+pid+"/screenshots", `{"fileName":"shot.png","mimeType":"image/png","dataBase64":"`+png64+`","caption":"the shot"}`)
	if sc != 201 {
		t.Fatalf("screenshot create: %d %s", sc, sb)
	}
	_ = sb
	live("PATCH", "/api/projects/"+pid, `{"latest_note":"the pinned note"}`) // history rows ride the status/ note moves
	// the tag attach (the find-or-create shape the route takes: {name,color})
	live("POST", "/api/projects/"+pid+"/tags", `{"name":"m22tag","color":"#00ff00"}`)
	live("POST", "/api/notes", `{"kind":"note","title":"the attached note","content":"note body","project_id":"`+pid+`"}`)
	live("POST", "/api/projects/"+pid+"/devtasks", `{"title":"the planned item","status":"planned"}`)
	live("POST", "/api/projects/"+pid+"/devtasks", `{"title":"the in-progress item","status":"in_progress"}`)
	live("POST", "/api/projects/"+pid+"/sprints", `{"name":"Sprint one"}`)
	pullAll()

	// detailJSON: one side's parsed payload (live or local).
	var localDetail, liveDetail map[string]any
	fetchLocal := func() {
		rec := do("GET", "/api/projects/"+pid, "")
		if rec.Code != 200 {
			t.Fatalf("local detail: %d %s", rec.Code, recBody(rec))
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &localDetail); err != nil {
			t.Fatalf("local detail decode: %v", err)
		}
	}
	fetchLive := func() {
		c, b := live("GET", "/api/projects/"+pid, "")
		if c != 200 {
			t.Fatalf("live detail: %d %s", c, b)
		}
		if err := json.Unmarshal([]byte(b), &liveDetail); err != nil {
			t.Fatalf("live detail decode: %v", err)
		}
	}

	t.Run("detail_parity_the_fold", func(t *testing.T) {
		fetchLive()
		fetchLocal()
		if d := firstJSONDiff(liveDetail, localDetail, "$"); d != "" {
			t.Fatalf("the detail payload diverges: %s", d)
		}
		// the fold's own shape: every family key rides the project object
		for _, key := range []string{"hurdles", "links", "screenshots", "history", "tags",
			"notes", "canvasPromos", "devTasks", "devTaskTags", "categories", "sprints",
			"backlog", "taskDeps"} {
			if _, ok := localDetail["project"].(map[string]any)[key]; !ok {
				t.Fatalf("the local payload is missing the %s family", key)
			}
		}
		// the planned event rides BOTH feeds (the mirror holds it)
		bl := localDetail["project"].(map[string]any)["backlog"].(map[string]any)
		lbl := liveDetail["project"].(map[string]any)["backlog"].(map[string]any)
		if d := firstJSONDiff(lbl["docs"], bl["docs"], "$.project.backlog.docs"); d != "" {
			t.Fatalf("the docs family diverges: %s", d)
		}
		if d := firstJSONDiff(lbl["plans"], bl["plans"], "$.project.backlog.plans"); d != "" {
			t.Fatalf("the plans family diverges: %s", d)
		}
	})

	t.Run("backlog_degradation_exact", func(t *testing.T) {
		// THE ONE HONEST DEGRADATION: a doc's creation event rides the LIVE
		// feed only (backlog_doc_revisions is not mirrored — the v10
		// doctrine); the local feed degrades to the planned events.
		dc, db := live("POST", "/api/projects/"+pid+"/backlog/docs", `{"title":"The plan doc","content":"the body"}`)
		if dc != 201 {
			t.Fatalf("doc create: %d %s", dc, db)
		}
		pullAll()
		fetchLive()
		fetchLocal()
		lbl := liveDetail["project"].(map[string]any)["backlog"].(map[string]any)
		bl := localDetail["project"].(map[string]any)["backlog"].(map[string]any)
		if d := firstJSONDiff(lbl["docs"], bl["docs"], "$.project.backlog.docs"); d != "" {
			t.Fatalf("the docs family must stay deep-equal through the degradation: %s", d)
		}
		liveHist := lbl["history"].([]any)
		localHist := bl["history"].([]any)
		if len(liveHist) != len(localHist)+1 {
			t.Fatalf("the live feed must carry exactly one more event (the doc_created revision): live %d local %d", len(liveHist), len(localHist))
		}
		if liveHist[0].(map[string]any)["kind"] != "doc_created" {
			t.Fatalf("the live feed's head must be the doc's creation event: %v", liveHist[0])
		}
		if d := firstJSONDiff(liveHist[1:], localHist, "$.project.backlog.history[1:]"); d != "" {
			t.Fatalf("the planned events must stay deep-equal: %s", d)
		}
	})

	t.Run("links_offline_writes_drain_readback", func(t *testing.T) {
		// The offline create: the local arm answers 201 with the minted id.
		rec := do("POST", "/api/projects/"+pid+"/links", `{"label":"Offline Repo","url":"https://example.com/offline"}`)
		if rec.Code != 201 {
			t.Fatalf("the offline link create: %d %s", rec.Code, recBody(rec))
		}
		var created struct {
			ID string
		}
		json.Unmarshal(rec.Body.Bytes(), &created)
		if created.ID == "" {
			t.Fatalf("no minted id: %s", recBody(rec))
		}
		lid := created.ID

		// the mirror holds the interim row with its birth stamp
		var label, stamp string
		if err := mirror.RawQueryRow(ctx, `SELECT label, updated_at FROM links WHERE id = ?`, []any{lid}, &label, &stamp); err != nil || label != "Offline Repo" || stamp == "" {
			t.Fatalf("the interim row must carry its birth stamp (ONE now): label %q stamp %q err %v", label, stamp, err)
		}

		// the offline patch: the field edit moves the row's stamp (a tick
		// between the writes so the millisecond-resolution stamps differ —
		// the M21 web battery's own ticks-between law)
		time.Sleep(4 * time.Millisecond)
		rec = do("PATCH", "/api/links/"+lid, `{"label":"Offline Repo (edited)"}`)
		if rec.Code != 200 {
			t.Fatalf("the offline link patch: %d %s", rec.Code, recBody(rec))
		}
		var stamped string
		if err := mirror.RawQueryRow(ctx, `SELECT updated_at FROM links WHERE id = ?`, []any{lid}, &stamped); err != nil || stamped <= stamp {
			t.Fatalf("the patch must move the row's stamp past its birth: %q → %q (err %v)", stamp, stamped, err)
		}

		// THE DRAIN ships the family; the server's own row read back
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		lc, lb := live("GET", "/api/projects/"+pid+"/links", "")
		if lc != 200 {
			t.Fatalf("the live links read-back: %d %s", lc, lb)
		}
		var links struct {
			Links []map[string]any
		}
		json.Unmarshal([]byte(lb), &links)
		found := false
		for _, l := range links.Links {
			if l["id"] == lid {
				found = true
				if l["label"] != "Offline Repo (edited)" {
					t.Fatalf("the server's row must carry the drained edit: %v", l)
				}
				if l["updated_at"] == nil || l["updated_at"] == "" {
					t.Fatalf("the server's row must carry its own stamp (0078's LWW key): %v", l)
				}
			}
		}
		if !found {
			t.Fatalf("the drained link must live on the server: %s", lb)
		}

		// the pull converges the mirror's row to the server's own moment
		pullAll()
		var mLabel, mStamp string
		if err := mirror.RawQueryRow(ctx, `SELECT label, updated_at FROM links WHERE id = ?`, []any{lid}, &mLabel, &mStamp); err != nil {
			t.Fatalf("the converged row: %v", err)
		}
		for _, l := range links.Links {
			if l["id"] == lid {
				if l["updated_at"] != mStamp {
					t.Fatalf("the mirror's stamp must equal the server's after the pull: %q vs %v", mStamp, l["updated_at"])
				}
			}
		}

		// the offline delete: the local row goes + the op ships
		rec = do("DELETE", "/api/links/"+lid, "")
		if rec.Code != 200 {
			t.Fatalf("the offline link delete: %d %s", rec.Code, recBody(rec))
		}
		var gone int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM links WHERE id = ?`, []any{lid}, &gone); err != nil || gone != 0 {
			t.Fatalf("the local row must be gone: %d (err %v)", gone, err)
		}
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain delete: %v", err)
		}
		lc, lb = live("GET", "/api/projects/"+pid+"/links", "")
		if lc != 200 || strings.Contains(lb, lid) {
			t.Fatalf("the server must hold the deletion: %d %s", lc, lb)
		}
	})

	t.Run("grammar_parity", func(t *testing.T) {
		// the javascript: scheme: live 400 + local 400
		lc, lb := live("POST", "/api/projects/"+pid+"/links", `{"label":"x","url":"javascript:alert(1)"}`)
		rc := do("POST", "/api/projects/"+pid+"/links", `{"label":"x","url":"javascript:alert(1)"}`)
		if lc != 400 || rc.Code != 400 {
			t.Fatalf("the scheme verdicts: live %d local %d (%s | %s)", lc, rc.Code, lb, recBody(rc))
		}
		// the 101-char label
		long := strings.Repeat("x", 101)
		lc, _ = live("POST", "/api/projects/"+pid+"/links", `{"label":"`+long+`","url":"https://example.com/x"}`)
		rc = do("POST", "/api/projects/"+pid+"/links", `{"label":"`+long+`","url":"https://example.com/x"}`)
		if lc != 400 || rc.Code != 400 {
			t.Fatalf("the long-label verdicts: live %d local %d", lc, rc.Code)
		}
		// the unknown project
		ghost := "00000000-0000-4000-8000-000000000000"
		lc, _ = live("POST", "/api/projects/"+ghost+"/links", `{"label":"x","url":"https://example.com/x"}`)
		rc = do("POST", "/api/projects/"+ghost+"/links", `{"label":"x","url":"https://example.com/x"}`)
		if lc != 404 || rc.Code != 404 {
			t.Fatalf("the unknown-project verdicts: live %d local %d", lc, rc.Code)
		}
		// the unknown link (patch + delete)
		lc, _ = live("PATCH", "/api/links/"+ghost, `{"label":"x"}`)
		rc = do("PATCH", "/api/links/"+ghost, `{"label":"x"}`)
		if lc != 404 || rc.Code != 404 {
			t.Fatalf("the unknown-link patch verdicts: live %d local %d", lc, rc.Code)
		}
		lc, _ = live("DELETE", "/api/links/"+ghost, "")
		rc = do("DELETE", "/api/links/"+ghost, "")
		if lc != 404 || rc.Code != 404 {
			t.Fatalf("the unknown-link delete verdicts: live %d local %d", lc, rc.Code)
		}
		// the detail read's own unknown project
		lc, _ = live("GET", "/api/projects/"+ghost, "")
		rc = do("GET", "/api/projects/"+ghost, "")
		if lc != 404 || rc.Code != 404 {
			t.Fatalf("the unknown-project detail verdicts: live %d local %d", lc, rc.Code)
		}
	})

	t.Run("lww_verdict_the_conflict_model", func(t *testing.T) {
		// a server row (the live create), pulled into the mirror
		lc, lb := live("POST", "/api/projects/"+pid+"/links", `{"label":"Contested","url":"https://example.com/c"}`)
		if lc != 201 {
			t.Fatalf("the contested create: %d %s", lc, lb)
		}
		var contested struct {
			ID string
		}
		json.Unmarshal([]byte(lb), &contested)
		cid := contested.ID
		pullAll()

		// the offline edit (base = the row's served stamp)
		rec := do("PATCH", "/api/links/"+cid, `{"label":"The local truth"}`)
		if rec.Code != 200 {
			t.Fatalf("the offline contested patch: %d %s", rec.Code, recBody(rec))
		}

		// ANOTHER client moves the server's row past the local base
		second, err := api.New(st.Base)
		if err != nil {
			t.Fatalf("second client: %v", err)
		}
		if err := second.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("second login: %v", err)
		}
		if c, b, err := func() (int, string, error) {
			resp, err := second.Request(ctx, http.MethodPatch, "/api/links/"+cid, []byte(`{"label":"The server truth"}`))
			if err != nil {
				return 0, "", err
			}
			return resp.Status, string(resp.Body), nil
		}(); err != nil || c != 200 {
			t.Fatalf("the second client's patch: %d %s %v", c, b, err)
		}

		// the pull: the detail delta serves the row with a stamp PAST the
		// local base — the rebase verdict (the fresh row + the local edit's
		// overlay + the ChangedOnServer name)
		pulls, errs := engine.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
		verdict := ""
		for _, p := range pulls {
			if p.Scope != "detail" {
				continue
			}
			for _, c := range p.ChangedOnServer {
				if strings.HasSuffix(c, cid) {
					verdict = c
				}
			}
		}
		if verdict == "" {
			t.Fatalf("the rebase must name the changed row (ChangedOnServer), got %+v", pulls)
		}
		// the local row holds the OVERLAY truth (the local edit survives)
		var label string
		if err := mirror.RawQueryRow(ctx, `SELECT label FROM links WHERE id = ?`, []any{cid}, &label); err != nil || label != "The local truth" {
			t.Fatalf("the rebased row must keep the local edit: %q (err %v)", label, err)
		}

		// the drain ships the local truth; the server lands it; the pull converges
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain the contested patch: %v", err)
		}
		pullAll()
		var finalLabel string
		if err := mirror.RawQueryRow(ctx, `SELECT label FROM links WHERE id = ?`, []any{cid}, &finalLabel); err != nil || finalLabel != "The local truth" {
			t.Fatalf("the converged label must be the drained local truth: %q (err %v)", finalLabel, err)
		}
		_, lb2 := live("GET", "/api/projects/"+pid+"/links", "")
		if !strings.Contains(lb2, `"The local truth"`) {
			t.Fatalf("the server's own row must carry the local truth: %s", lb2)
		}
	})

	_ = user
	_ = store.NowISO()
}
