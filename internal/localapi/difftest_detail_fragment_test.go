package localapi

// difftest_detail_fragment_test.go — THE M22b DIFFERENTIAL BATTERY (the
// mirror-v12 round's desktop half, part 2: the page embed): the detail
// family's fragment + write arms, live vs local. Arms:
//
//      (1) fragment_parity — THE detailHtml FRAGMENT, byte-exact live vs local
//          over a world that exercises every render family (hurdles, links,
//          screenshots, history rows, tags, quick notes, canvas promos, the
//          five board columns + the deadline row + the sprint badge + the dep
//          badges + the label chips + the category chip + the pins, sprints,
//          backlog docs + the plans, the problems tab, the related notes);
//      (2) fragment_parity_fa — the FA arm (the me-cache's language_pref flip);
//      (3) links_htmx_arms — the links family's htmx arms: the GET fragment +
//          the POST's 201 fragment + the PATCH's toast + the DELETE's
//          re-render, byte-exact, plus the offline writes' drain + the
//          convergence (the M22 JSON arms stay proven by the M22 battery);
//      (4) hurdles_family — the JSON GET live-vs-local + the htmx fragment +
//          the offline create/patch/reorder/delete → THE DRAIN → the
//          client-born sweep + the server's own rows read back (the
//          non-idempotent-create reconciliation);
//      (5) backlog_family — the GET payload live-vs-local + the offline
//          doc create/patch/delete → the drain → the server's rows read back;
//      (6) note_post — the toast arm + the offline note → the drain → the
//          server's latest_note + the history row arriving with the pull;
//      (7) logo_family — the PUT through the media queue (the instant cache
//          write + the file GET serving the queued bytes) → the drain → the
//          server's logo_path + the DELETE's row NULL + the drain's NULL.
import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/store"
)

func TestM22bDifferentialDetailPage(t *testing.T) {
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
	if err := mirror.SetMediaDir(t.TempDir() + "/media"); err != nil {
		t.Fatalf("SetMediaDir (the logo queue's home): %v", err)
	}
	reg := New(mirror)
	user, _, _ := mirror.MirrorUserID(ctx)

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
			t.Fatalf("local %s %s: NOT OWNED", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	// live: the REAL server's answer over the shared cookie jar (the JSON arm).
	live := func(method, target, body string) (int, string) {
		resp, err := client.Request(ctx, method, target, []byte(body))
		if err != nil {
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, string(resp.Body)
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
	// fragDiff: the byte-exact law (the M11 fragment lens) — with THE ONE
	// RECORDED DEGRADATION allowed: the backlog history feed's doc events
	// (doc_created/doc_updated ride the live revisions table only — the
	// v10 doctrine, the M22 battery's own proof). The live fragment's
	// doc-event <li> rows are removed before the compare; the divergence
	// must be EXACTLY that class.
	fragDiff := func(name string, liveBody string, rec *httptest.ResponseRecorder) {
		t.Helper()
		live := stripDocEventRows(t, liveBody)
		if rec.Body.String() != live {
			n := len(live)
			if rec.Body.Len() < n {
				n = rec.Body.Len()
			}
			off := 0
			for off < n && live[off] == rec.Body.Bytes()[off] {
				off++
			}
			lo := off - 160
			if lo < 0 {
				lo = 0
			}
			lw := live[lo:min(off+200, len(live))]
			ln := rec.Body.String()[lo:min(off+200, rec.Body.Len())]
			t.Errorf("M22b %s: byte mismatch at offset %d (live %d bytes / local %d bytes)\n--- LIVE  …%s\n--- LOCAL …%s",
				name, off, len(live), rec.Body.Len(), m11Clip(lw), m11Clip(ln))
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

	// ---- THE WORLD (live): every family the fragment renders ----------------
	pc, pb := live("POST", "/api/projects", `{"title":"M22b page world","status":"planning"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct{ ID string }
	if err := json.Unmarshal([]byte(pb), &pr); err != nil {
		t.Fatalf("project decode: %v", err)
	}
	pid := pr.ID

	live("POST", "/api/projects/"+pid+"/hurdles", `{"text":"the one blocker"}`)
	live("POST", "/api/projects/"+pid+"/hurdles", `{"text":"second blocker\nthird blocker"}`)
	live("POST", "/api/projects/"+pid+"/links", `{"label":"Repo","url":"https://example.com/repo"}`)
	live("POST", "/api/projects/"+pid+"/links", `{"label":"Live","url":"https://example.com/live"}`)
	png64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48})
	sc, sb := live("POST", "/api/projects/"+pid+"/screenshots", `{"fileName":"shot.png","mimeType":"image/png","dataBase64":"`+png64+`","caption":"the shot"}`)
	if sc != 201 {
		t.Fatalf("screenshot create: %d %s", sc, sb)
	}
	live("PATCH", "/api/projects/"+pid, `{"latest_note":"the pinned note"}`)
	live("POST", "/api/projects/"+pid+"/tags", `{"name":"m22btag","color":"#00ff00"}`)

	// The five board columns + the deadline/sprint/dep/tag/category/pin shapes.
	var taskIDs []string
	for _, body := range []string{
		`{"title":"the idea item **bold** with\na second line","status":"idea"}`,
		`{"title":"the bug item","status":"bug"}`,
		`{"title":"the planned item","status":"planned"}`,
		`{"title":"the in-progress item","status":"in_progress","priority":"urgent"}`,
		`{"title":"the done item","status":"done"}`,
	} {
		tc, tb := live("POST", "/api/projects/"+pid+"/devtasks", body)
		if tc != 201 {
			t.Fatalf("devtask create: %d %s", tc, tb)
		}
		var tr struct{ ID string }
		json.Unmarshal([]byte(tb), &tr)
		taskIDs = append(taskIDs, tr.ID)
	}
	// the screenshot id (the create response's own)
	var shotRes struct{ ID string }
	json.Unmarshal([]byte(sb), &shotRes)
	// the pin: the screenshot sticks to the bug item
	live("PATCH", "/api/screenshots/"+shotRes.ID, `{"taskId":"`+taskIDs[1]+`"}`)
	// the due date (the deadline row's task-sourced class)
	live("PATCH", "/api/devtasks/"+taskIDs[3], `{"due_at":"`+futureISO(9*24)+`"}`)
	// the sprint (with its own deadline — the sprint-sourced class)
	sc2, sb2 := live("POST", "/api/projects/"+pid+"/sprints", `{"name":"Sprint one","due_at":"`+futureISO(3*24)+`"}`)
	if sc2 != 201 {
		t.Fatalf("sprint create: %d %s", sc2, sb2)
	}
	var sprintRes struct{ ID string }
	json.Unmarshal([]byte(sb2), &sprintRes)
	live("PATCH", "/api/devtasks/"+taskIDs[2], `{"sprint_id":"`+sprintRes.ID+`"}`)
	// the dep edge: the planned item is blocked by the bug item
	live("POST", "/api/devtasks/"+taskIDs[2]+"/deps", `{"blocker_id":"`+taskIDs[1]+`"}`)
	// the task tag chip
	live("POST", "/api/devtasks/"+taskIDs[3]+"/tags", `{"name":"chip","color":"#ff00ff"}`)
	// the category chip (create-and-enable; the response carries the id)
	cc3, cb3 := live("POST", "/api/projects/"+pid+"/categories", `{"name":"Design","color_fill":"#CCD5F0","color_text":"#273768"}`)
	if cc3 != 201 && cc3 != 200 {
		t.Fatalf("category create: %d %s", cc3, cb3)
	}
	var catRes struct{ ID string }
	json.Unmarshal([]byte(cb3), &catRes)
	live("PATCH", "/api/devtasks/"+taskIDs[0], `{"category_id":"`+catRes.ID+`"}`)
	// the quick note (the related-notes family)
	live("POST", "/api/notes", `{"kind":"note","title":"the attached note","content":"note body","project_id":"`+pid+`"}`)
	// the backlog doc (the Plans tab's document family)
	dc, db := live("POST", "/api/projects/"+pid+"/backlog/docs", `{"title":"The plan doc","content":"the body"}`)
	if dc != 201 {
		t.Fatalf("doc create: %d %s", dc, db)
	}
	// the canvas promo (the activity tab's backlinks)
	promoID := "dddddddd-dddd-4ddd-8ddd-dddddddd1010"
	born := time.Now().UTC().Add(2 * time.Second).Format("2006-01-02T15:04:05.000Z") // FUTURE-leaning: the element's stamp must clear the pull's watermark (the m17Stamp law)
	live("POST", "/api/canvas/sync", `{"elements":[{"id":"`+promoID+`","type":"sticky","x":10,"y":20,"width":180,"height":180,`+
		`"color":"#a5f3fc","content":"the promoted sticky","font_size":null,"text_align":null,`+
		`"promoted_project_id":"`+pid+`","z_index":0,"deleted":0,"locked":0,"angle":0,`+
		`"board":"canvas","created_at":"`+born+`","updated_at":"`+born+`"}]}`)
	pullAll()

	// ---- (1) THE FRAGMENT, BYTE-EXACT (EN) ----------------------------------
	t.Run("fragment_parity_en", func(t *testing.T) {
		liveStatus, liveBody := liveFrag("GET", "/api/projects/"+pid, "")
		if liveStatus != 200 {
			t.Fatalf("live fragment: %d %.300s", liveStatus, liveBody)
		}
		rec := do("GET", "/api/projects/"+pid, "", true)
		if rec.Code != 200 {
			t.Fatalf("local fragment: %d %.300s", rec.Code, recBody(rec))
		}
		fragDiff("the detail fragment (EN)", liveBody, rec)
	})

	// ---- (2) THE FRAGMENT, BYTE-EXACT (FA) ----------------------------------
	t.Run("fragment_parity_fa", func(t *testing.T) {
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the FA me cache): %v", err)
		}
		liveStatus, liveBody := liveFrag("GET", "/api/projects/"+pid, "")
		if liveStatus != 200 {
			t.Fatalf("live fragment (FA): %d %.300s", liveStatus, liveBody)
		}
		rec := do("GET", "/api/projects/"+pid, "", true)
		if rec.Code != 200 {
			t.Fatalf("local fragment (FA): %d %.300s", rec.Code, recBody(rec))
		}
		fragDiff("the detail fragment (FA)", liveBody, rec)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (the restore): %v", err)
		}
	})

	// ---- (3) THE LINKS HTMX ARMS ---------------------------------------------
	t.Run("links_htmx_arms", func(t *testing.T) {
		// The GET fragment (byte-exact over the shared rows).
		ls, lb := liveFrag("GET", "/api/projects/"+pid+"/links", "")
		rec := do("GET", "/api/projects/"+pid+"/links", "", true)
		if rec.Code != ls {
			t.Fatalf("the links fragment status: live %d local %d", ls, rec.Code)
		}
		fragDiff("the links GET fragment", lb, rec)

		// The POST's 201 fragment: the live create first (the id-honoring
		// route — the row lands with the SERVER's id), then the local
		// create + the drain + the live GET must re-render the same list.
		lps, lpb := liveFrag("POST", "/api/projects/"+pid+"/links", `{"label":"Frag","url":"https://example.com/frag"}`)
		if lps != 201 {
			t.Fatalf("the live POST fragment: %d %.300s", lps, lpb)
		}
		pullAll()
		rec = do("POST", "/api/projects/"+pid+"/links", `{"label":"Frag","url":"https://example.com/frag2"}`, true)
		if rec.Code != 201 {
			t.Fatalf("the local POST fragment: %d %.300s", rec.Code, recBody(rec))
		}
		localCreate := rec.Body.String()
		if !strings.Contains(localCreate, `Frag</a>`) || !strings.Contains(localCreate, `frag2`) {
			t.Fatalf("the local POST fragment must render both rows: %.300s", localCreate)
		}
		drain() // ships the Frag2 create (the id rides the payload — same id both sides)
		ls2, lb2 := liveFrag("GET", "/api/projects/"+pid+"/links", "")
		if ls2 != 200 {
			t.Fatalf("the post-drain live GET: %d", ls2)
		}
		if localCreate != lb2 {
			t.Errorf("the local POST's re-render must equal the live GET after the drain (the id-honoring create):\nlive: %.400s\nloc : %.400s", lb2, localCreate)
		}

		// The PATCH's toast (byte-exact — the message is the row's own).
		fragID := linkIDByLabel(t, ctx, mirror, pid, "Frag")
		lts, ltb := liveFrag("PATCH", "/api/links/"+fragID, `{"label":"Patched"}`)
		if lts != 200 {
			t.Fatalf("the live PATCH toast: %d %.300s", lts, ltb)
		}
		pullAll()
		rec = do("PATCH", "/api/links/"+fragID, `{"label":"Patched"}`, true)
		if rec.Code != 200 {
			t.Fatalf("the local PATCH toast: %d %.300s", rec.Code, recBody(rec))
		}
		if rec.Body.String() != ltb {
			t.Errorf("the PATCH toasts must be byte-equal:\nlive: %.300s\nloc : %.300s", ltb, recBody(rec))
		}
		drain()

		// The DELETE's re-render: the local offline delete + the drain,
		// then the live GET must re-render the same list.
		frag2ID := linkIDByURL(t, ctx, mirror, pid, "https://example.com/frag2")
		rec = do("DELETE", "/api/links/"+frag2ID, "", true)
		if rec.Code != 200 {
			t.Fatalf("the local DELETE fragment: %d %.300s", rec.Code, recBody(rec))
		}
		localDelete := rec.Body.String()
		if strings.Contains(localDelete, `frag2`) {
			t.Fatalf("the local DELETE re-render must drop the row")
		}
		drain()
		ls3, lb3 := liveFrag("GET", "/api/projects/"+pid+"/links", "")
		if ls3 != 200 {
			t.Fatalf("the post-delete live GET: %d", ls3)
		}
		if localDelete != lb3 {
			t.Errorf("the local DELETE's re-render must equal the live GET after the drain:\nlive: %.400s\nloc : %.400s", lb3, localDelete)
		}
		// the cleanup: whatever Frag rows remain (the local delete already
		// removed one; the live may hold none) — drive the live DELETE for
		// each row the LIVE list still carries.
		if ls4, lb4 := live("GET", "/api/projects/"+pid+"/links", ""); ls4 == 200 {
			var liveList struct {
				Links []struct {
					ID    string `json:"id"`
					Label string `json:"label"`
				} `json:"links"`
			}
			if json.Unmarshal([]byte(lb4), &liveList) == nil {
				for _, l := range liveList.Links {
					if strings.Contains(l.Label, "Frag") || l.Label == "Patched" {
						live("DELETE", "/api/links/"+l.ID, "")
					}
				}
			}
		}
		drain()
	})

	// ---- (4) THE HURDLES FAMILY ----------------------------------------------
	t.Run("hurdles_family", func(t *testing.T) {
		// The JSON GET, live vs local.
		ls, lb := live("GET", "/api/projects/"+pid+"/hurdles", "")
		rec := do("GET", "/api/projects/"+pid+"/hurdles", "", false)
		if rec.Code != ls {
			t.Fatalf("the hurdles GET status: live %d local %d", ls, rec.Code)
		}
		var lv, lc any
		json.Unmarshal([]byte(lb), &lv)
		json.Unmarshal(rec.Body.Bytes(), &lc)
		if d := firstJSONDiff(lv, lc, "$"); d != "" {
			t.Fatalf("the hurdles JSON diverges: %s\nlive: %.400s\nlocal: %.400s", d, lb, recBody(rec))
		}
		// The GET fragment (byte-exact).
		lfs, lfb := liveFrag("GET", "/api/projects/"+pid+"/hurdles", "")
		rec = do("GET", "/api/projects/"+pid+"/hurdles", "", true)
		if rec.Code != lfs {
			t.Fatalf("the hurdles fragment status: live %d local %d", lfs, rec.Code)
		}
		fragDiff("the hurdles GET fragment", lfb, rec)

		// THE OFFLINE WRITES: create (multi-line) → patch → reorder → delete.
		rec = do("POST", "/api/projects/"+pid+"/hurdles", `{"text":"offline one\noffline two"}`, false)
		if rec.Code != 201 {
			t.Fatalf("the offline hurdles create: %d %s", rec.Code, recBody(rec))
		}
		var created struct {
			ID  string
			IDs []string
		}
		json.Unmarshal(rec.Body.Bytes(), &created)
		if len(created.IDs) != 2 {
			t.Fatalf("the multi-line create must answer two ids: %s", recBody(rec))
		}
		// The interim rows hold their birth stamps.
		var one int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM hurdles WHERE id IN (?, ?)`, []any{created.IDs[0], created.IDs[1]}, &one); err != nil || one != 2 {
			t.Fatalf("the interim rows: count %d err %v", one, err)
		}
		// The patch (solve the first).
		rec = do("PATCH", "/api/hurdles/"+created.IDs[0], `{"status":"solved"}`, false)
		if rec.Code != 200 {
			t.Fatalf("the offline hurdle patch: %d %s", rec.Code, recBody(rec))
		}
		// The reorder (the created pair jumps the queue).
		idsCSV := `{"ids":["` + strings.Join(created.IDs, `","`) + `"]}`
		rec = do("POST", "/api/projects/"+pid+"/hurdles/reorder", idsCSV, false)
		if rec.Code != 200 {
			t.Fatalf("the offline hurdles reorder: %d %s", rec.Code, recBody(rec))
		}
		// The delete (the second).
		rec = do("DELETE", "/api/hurdles/"+created.IDs[1], "", false)
		if rec.Code != 200 {
			t.Fatalf("the offline hurdle delete: %d %s", rec.Code, recBody(rec))
		}

		// THE DRAIN + THE SWEEP + THE CONVERGENCE.
		drain()
		// The client-born rows are swept; the server's canonical row (the
		// solved one) has landed.
		var solved int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM hurdles WHERE project_id = ? AND text = 'offline one' AND status = 'solved'`,
			[]any{pid}, &solved); err != nil || solved != 1 {
			t.Fatalf("the server's solved row must be the only 'offline one' (sweep + pull): %d err %v", solved, err)
		}
		var clientBorn int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM hurdles WHERE id IN (?, ?)`, []any{created.IDs[0], created.IDs[1]}, &clientBorn); err != nil || clientBorn != 1 {
			// M24 amendment (the decision-143 class, the recorded reason: the
			// create-dedupe contract at the M24 pin 77dc7084): the wire now
			// HONORS the payload id — the server's rows carry the CLIENT ids,
			// the 2xx body's id equals the op's, and RetargetClientBorn no-ops
			// by design. The pre-M24 assert read "the client-born rows must be
			// swept" (the server minted its own ids and the retarget renamed
			// the local rows after them); the honest assert now: the SURVIVING
			// row keeps its client id (the contract's canonical one), the
			// deleted one is gone — exactly one of the pair remains.
			t.Fatalf("the surviving row must KEEP its client id (the contract's canonical id): %d err %v", clientBorn, err)
		}
		var gone int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM hurdles WHERE project_id = ? AND text = 'offline two'`, []any{pid}, &gone); err != nil || gone != 0 {
			t.Fatalf("the deleted row must be gone server-side too (the drain shipped the delete): %d err %v", gone, err)
		}
		// The JSON + the fragment stay byte-equal after the round-trip.
		ls2, lb2 := live("GET", "/api/projects/"+pid+"/hurdles", "")
		rec = do("GET", "/api/projects/"+pid+"/hurdles", "", false)
		if rec.Code != ls2 {
			t.Fatalf("the post-drain hurdles GET status: live %d local %d", ls2, rec.Code)
		}
		json.Unmarshal([]byte(lb2), &lv)
		json.Unmarshal(rec.Body.Bytes(), &lc)
		if d := firstJSONDiff(lv, lc, "$"); d != "" {
			t.Fatalf("the post-drain hurdles JSON diverges: %s", d)
		}
	})

	// ---- (5) THE BACKLOG FAMILY ----------------------------------------------
	t.Run("backlog_family", func(t *testing.T) {
		// The GET payload, live vs local (the revisions feed is the honest
		// degradation — the local history carries the planned events only).
		ls, lb := live("GET", "/api/projects/"+pid+"/backlog", "")
		rec := do("GET", "/api/projects/"+pid+"/backlog", "", false)
		if rec.Code != ls {
			t.Fatalf("the backlog GET status: live %d local %d", ls, rec.Code)
		}
		var lv, lc map[string]any
		json.Unmarshal([]byte(lb), &lv)
		json.Unmarshal(rec.Body.Bytes(), &lc)
		if d := firstJSONDiff(lv["docs"], lc["docs"], "$.docs"); d != "" {
			t.Fatalf("the backlog docs diverge: %s", d)
		}
		if d := firstJSONDiff(lv["plans"], lc["plans"], "$.plans"); d != "" {
			t.Fatalf("the backlog plans diverge: %s", d)
		}

		// THE OFFLINE DOC WRITE: create → patch → delete.
		rec = do("POST", "/api/projects/"+pid+"/backlog/docs", `{"title":"Offline doc","content":"first body"}`, false)
		if rec.Code != 201 {
			t.Fatalf("the offline doc create: %d %s", rec.Code, recBody(rec))
		}
		var docRes struct{ ID string }
		json.Unmarshal(rec.Body.Bytes(), &docRes)
		rec = do("PATCH", "/api/backlog/docs/"+docRes.ID, `{"content":"second body"}`, false)
		if rec.Code != 200 {
			t.Fatalf("the offline doc patch: %d %s", rec.Code, recBody(rec))
		}

		// THE DRAIN + THE CONVERGENCE. M24 amendment (the decision-143 class,
		// the recorded reason: the create-dedupe contract at the M24 pin
		// 77dc7084 — the round's ONE SEAM): the drained payload now carries
		// the local id, so the server's doc lands with the CLIENT id and the
		// row KEEPS it (the 2xx body's id equals the op's — RetargetClientBorn
		// no-ops by design). The pre-M24 assert read "the client-born doc must
		// be swept" (the server minted its own id and the retarget renamed the
		// local row after it); the honest assert now: the doc IS its own
		// canonical row, under the very id the create answered.
		drain()
		var docCount int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM backlog_docs WHERE id = ?`, []any{docRes.ID}, &docCount); err != nil || docCount != 1 {
			t.Fatalf("the doc must KEEP its client id (the seam: the payload id is canonical): %d err %v", docCount, err)
		}
		var serverDoc int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM backlog_docs WHERE project_id = ? AND title = 'Offline doc' AND content = 'second body'`,
			[]any{pid}, &serverDoc); err != nil || serverDoc != 1 {
			t.Fatalf("the server's doc must hold the patched content: %d err %v", serverDoc, err)
		}
		// The offline delete of the server's row.
		var serverID string
		if err := mirror.RawQueryRow(ctx, `SELECT id FROM backlog_docs WHERE project_id = ? AND title = 'Offline doc'`, []any{pid}, &serverID); err != nil {
			t.Fatalf("the server doc id: %v", err)
		}
		rec = do("DELETE", "/api/backlog/docs/"+serverID, "", false)
		if rec.Code != 200 {
			t.Fatalf("the offline doc delete: %d %s", rec.Code, recBody(rec))
		}
		drain()
		var goneDoc int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM backlog_docs WHERE project_id = ? AND title = 'Offline doc'`, []any{pid}, &goneDoc); err != nil || goneDoc != 0 {
			t.Fatalf("the deleted doc must be gone: %d err %v", goneDoc, err)
		}
	})

	// ---- (6) THE NOTE POST ----------------------------------------------------
	t.Run("note_post", func(t *testing.T) {
		// The toast arm (byte-exact over the same write).
		lts, ltb := liveFrag("POST", "/api/projects/"+pid+"/note", `{"note":"the toast note"}`)
		if lts != 200 {
			t.Fatalf("the live note toast: %d %.300s", lts, ltb)
		}
		pullAll()
		rec := do("POST", "/api/projects/"+pid+"/note", `{"note":"the toast note"}`, true)
		if rec.Code != 200 {
			t.Fatalf("the local note toast: %d %.300s", rec.Code, recBody(rec))
		}
		fragDiff("the note toast", ltb, rec)

		// The offline note + the drain: latest_note lands + the history row
		// arrives with the pull (the degradation converges).
		rec = do("POST", "/api/projects/"+pid+"/note", `{"note":"the offline note"}`, false)
		if rec.Code != 200 {
			t.Fatalf("the offline note: %d %s", rec.Code, recBody(rec))
		}
		var note string
		if err := mirror.RawQueryRow(ctx, `SELECT latest_note FROM projects WHERE id = ?`, []any{pid}, &note); err != nil || note != "the offline note" {
			t.Fatalf("the local latest_note: %q err %v", note, err)
		}
		drain()
		var serverNote string
		if err := mirror.RawQueryRow(ctx, `SELECT latest_note FROM projects WHERE id = ?`, []any{pid}, &serverNote); err != nil || serverNote != "the offline note" {
			t.Fatalf("the server's latest_note after the drain: %q err %v", serverNote, err)
		}
		var hist int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM project_history_log WHERE project_id = ? AND note = 'the offline note'`, []any{pid}, &hist); err != nil || hist < 1 {
			t.Fatalf("the history row must arrive with the pull: %d err %v", hist, err)
		}
	})

	// ---- (7) THE LOGO FAMILY ---------------------------------------------------
	t.Run("logo_family", func(t *testing.T) {
		// The PUT through the media queue: the instant cache write + the
		// 200 answer (the bytes land on the server when the queue drains).
		rec := do("PUT", "/api/projects/"+pid+"/logo", `{"dataBase64":"`+png64+`","mimeType":"image/png"}`, false)
		if rec.Code != 200 {
			t.Fatalf("the queued logo PUT: %d %s", rec.Code, recBody(rec))
		}
		// The file GET serves the QUEUED bytes instantly (the row is still
		// logo_path-less — the banner class).
		rec = do("GET", "/api/projects/"+pid+"/logo/file", "", false)
		if rec.Code != 200 {
			t.Fatalf("the queued logo file GET: %d %s", rec.Code, recBody(rec))
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("the queued logo bytes must serve")
		}

		// THE HONEST DRAIN VERDICT: the logo route is GITHUB-ONLY server-side
		// (index.ts:1043 pushes the bytes to the assets repo — the banner's
		// disk-store lane does not apply), and the localnode carries the
		// fake token, so the media drain's PUT answers the server's own 5xx
		// and the entry HOLDS (queued and will not vanish — never dropped).
		if _, err := engine.DrainMedia(ctx); err != nil {
			t.Fatalf("media drain: %v", err)
		}
		var attempts int64
		var state string
		if err := mirror.RawQueryRow(ctx, `SELECT attempts, state FROM media_queue WHERE kind = 'logo' AND target_id = ?`, []any{pid}, &attempts, &state); err != nil {
			t.Fatalf("the held logo queue row: %v", err)
		}
		if attempts < 1 || state == "dead" {
			t.Fatalf("the logo upload must HOLD on the localnode's honest 5xx (attempts %d state %s) — the GitHub-only route never lands with the fake token", attempts, state)
		}

		// The DELETE: the local row NULLs + the pending upload CANCELS (the
		// id-window ordering law — a stuck PUT must never re-set the removed
		// logo) + the op queues.
		rec = do("DELETE", "/api/projects/"+pid+"/logo", "", false)
		if rec.Code != 200 {
			t.Fatalf("the logo delete: %d %s", rec.Code, recBody(rec))
		}
		var nullPath any
		if err := mirror.RawQueryRow(ctx, `SELECT logo_path FROM projects WHERE id = ?`, []any{pid}, &nullPath); err != nil {
			t.Fatalf("the null read: %v", err)
		}
		if nullPath != nil {
			t.Fatalf("the local logo_path must be NULL: %v", nullPath)
		}
		var queueLeft int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM media_queue WHERE kind = 'logo' AND target_id = ?`, []any{pid}, &queueLeft); err != nil || queueLeft != 0 {
			t.Fatalf("the pending logo upload must be canceled by the remove: %d err %v", queueLeft, err)
		}
		// The DELETE's own round-trip: the route swallows the GitHub delete
		// failure server-side ("may be gone") + NULLs the row — the op
		// drains + the pull holds the NULL.
		drain()
		var serverNull any
		if err := mirror.RawQueryRow(ctx, `SELECT logo_path FROM projects WHERE id = ?`, []any{pid}, &serverNull); err != nil || serverNull != nil {
			t.Fatalf("the server's logo_path must be NULL after the drain: %v err %v", serverNull, err)
		}
	})

	_ = user
}

// ---- the battery's small readers ----------------------------------------------

func screenshotIDof(t *testing.T, ctx context.Context, mirror *store.Store, projectID string) string {
	t.Helper()
	var id string
	if err := mirror.RawQueryRow(ctx, `SELECT id FROM screenshots WHERE project_id = ? ORDER BY created_at DESC LIMIT 1`, []any{projectID}, &id); err != nil {
		t.Fatalf("the screenshot id: %v", err)
	}
	return id
}

func sprintIDof(t *testing.T, ctx context.Context, mirror *store.Store, projectID string) string {
	t.Helper()
	var id string
	if err := mirror.RawQueryRow(ctx, `SELECT id FROM sprints WHERE project_id = ? ORDER BY created_at DESC LIMIT 1`, []any{projectID}, &id); err != nil {
		t.Fatalf("the sprint id: %v", err)
	}
	return id
}

func categoryIDof(t *testing.T, ctx context.Context, mirror *store.Store, projectID string) string {
	t.Helper()
	var id string
	if err := mirror.RawQueryRow(ctx, `SELECT c.id FROM categories c JOIN project_categories pc ON pc.category_id = c.id WHERE pc.project_id = ? LIMIT 1`, []any{projectID}, &id); err != nil {
		t.Fatalf("the category id: %v", err)
	}
	return id
}

func linkIDByLabel(t *testing.T, ctx context.Context, mirror *store.Store, projectID, label string) string {
	t.Helper()
	var id string
	if err := mirror.RawQueryRow(ctx, `SELECT id FROM links WHERE project_id = ? AND label = ? ORDER BY created_at DESC LIMIT 1`, []any{projectID, label}, &id); err != nil {
		t.Fatalf("the link id (%s): %v", label, err)
	}
	return id
}

func linkIDByURL(t *testing.T, ctx context.Context, mirror *store.Store, projectID, url string) string {
	t.Helper()
	var id string
	if err := mirror.RawQueryRow(ctx, `SELECT id FROM links WHERE project_id = ? AND url = ? ORDER BY created_at DESC LIMIT 1`, []any{projectID, url}, &id); err != nil {
		t.Fatalf("the link id (%s): %v", url, err)
	}
	return id
}

// stripDocEventRows removes the backlog history feed's doc-event <li> rows
// (the recorded v10 degradation: doc_created/doc_updated events ride the
// live revisions table only — never the mirror). The rows are removed
// INSIDE the <ul class="bl-history"> list alone; any divergence beyond
// them still fails the compare.
func stripDocEventRows(t *testing.T, frag string) string {
	t.Helper()
	open := `<ul class="bl-history" data-bl-history>`
	i := strings.Index(frag, open)
	if i < 0 {
		return frag // this fragment carries no backlog list — nothing to strip
	}
	j := strings.Index(frag[i:], "</ul>")
	if j < 0 {
		t.Fatalf("the bl-history list never closes")
	}
	list := frag[i+len(open) : i+j]
	var kept []string
	for _, li := range strings.Split(list, "<li>") {
		if li == "" {
			continue
		}
		if strings.Contains(li, "Document \u201c") || strings.Contains(li, "سند «") {
			continue // the doc-event class — live-only (EN + FA spellings)
		}
		kept = append(kept, "<li>"+li)
	}
	return frag[:i+len(open)] + strings.Join(kept, "") + frag[i+j:]
}

// futureISO is a now+hours ISO stamp (the due-date seeds).
func futureISO(hours int) string {
	return time.Now().UTC().Add(time.Duration(hours) * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
}
