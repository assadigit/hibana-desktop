package localapi

// difftest_detail_dedupe_test.go — THE M24 DIFFERENTIAL BATTERY (the
// create-dedupe round's desktop half — the consumption of the web half
// v0.4.1.76 @ the M24 pin 77dc7084, plus part B's fragment fix v0.4.1.77
// riding the same re-pin): the S05 §8.2.2 idempotent-create contract live vs
// outbox+drain, the three detail-family creates. Arms:
//
//      (1) hurdles_replay_grammar — the LOCAL id-bearing create (single-line,
//          D-162) queues the op with the id in the payload → the drain lands the
//          SERVER's row with the CLIENT id (the route's carried id honored) →
//          the replay of the same body to BOTH arms answers the fresh create's
//          own shape at 200 with duplicate:true, byte-for-byte — never a second
//          row either side, and the replay queues nothing locally.
//      (2) hurdles_single_line_grammar — D-162's verdict arm: an id + a
//          multi-line text answers 400 invalid_input on BOTH arms, byte-equal.
//      (3) backlog_doc_replay_seam — THE ROUND'S ONE SEAM: the create payload
//          now carries the id (CreateBacklogDoc's queued op), the server's row
//          lands with the CLIENT id (proving the seam end to end), and the
//          replay answers 200 {ok,id,duplicate:true} on both arms byte-equal.
//      (4) links_replay_guard — D-161's stuck-badge close: the guarded replay
//          answers 200 {ok,id,duplicate:true} on both arms byte-equal (the
//          pre-M24 live wire answered 500 on the PK here — the dead-letter +
//          the never-clearing unsynced badge).
//      (5) drain_replay_noop — THE TRANSPORT-UNKNOWN WINDOW CLOSED: a re-queued
//          create op whose row already landed (the first attempt's response was
//          lost) drains to the 200-duplicate, DROPS (Done, never Held, never
//          Dead), the server's row count is unchanged, and the 2xx body's id
//          equals the client's so RetargetClientBorn no-ops by design.
//
// The B round's fragment half (the canvasPromos backlinks, now rendered for
// real on both wires) rides the M22b fragment battery's own parity arms at
// the same pin — re-run green this round, not re-proven here.
import (
	"context"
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

func TestM24DifferentialCreateDedupe(t *testing.T) {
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
	user, _, _ := mirror.MirrorUserID(ctx)
	_ = user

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
	// live: the REAL server's answer over the shared cookie jar (the M22
	// shape — a non-2xx rides its StatusError, never a fatal).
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
	// liveJSON: the live read decoded (one object).
	liveJSON := func(target string) map[string]any {
		c, b := live("GET", target, "")
		if c != 200 {
			t.Fatalf("live read %s: %d %s", target, c, b)
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(b), &out); err != nil {
			t.Fatalf("live read %s decode: %v", target, err)
		}
		return out
	}

	// The world: one live project.
	pc, pb := live("POST", "/api/projects", `{"title":"M24 dedupe world","status":"planning"}`)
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
	pullAll() // the mirror must know the live project before the local arms

	// hurdleIDs reads the live wire's hurdle ids for the project.
	hurdleIDs := func() []string {
		payload := liveJSON("/api/projects/" + pid + "/hurdles")
		rows := payload["hurdles"].([]any)
		ids := make([]string, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.(map[string]any)["id"].(string))
		}
		return ids
	}
	// localHurdleCount: the mirror's own rows.
	localHurdleCount := func() int {
		var n int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM hurdles WHERE project_id = ?`, []any{pid}, &n); err != nil {
			t.Fatalf("local hurdle count: %v", err)
		}
		return n
	}
	// outboxLeft: every queued row (any state) — the replay-must-queue-
	// nothing and the drain-must-drop asserts.
	outboxLeft := func() int {
		entries, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list outbox: %v", err)
		}
		return len(entries)
	}

	// ---- (1) THE HURDLES CREATE REPLAY --------------------------------------
	t.Run("hurdles_replay_grammar", func(t *testing.T) {
		hid := "aaaaaaa1-0000-4000-8000-000000000001"
		body := `{"id":"` + hid + `","text":"the offline hurdle"}`

		// The offline create through the local arm: 201 {ok,id,ids}.
		rec := do("POST", "/api/projects/"+pid+"/hurdles", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("local create: %d %s", rec.Code, recBody(rec))
		}
		wantCreate := `{"ok":true,"id":"` + hid + `","ids":["` + hid + `"]}`
		if rec.Body.String() != wantCreate {
			t.Fatalf("local create body: %s (want %s)", rec.Body.String(), wantCreate)
		}
		queued := outboxLeft()
		if queued != 1 {
			t.Fatalf("the create must queue exactly one op: %d", queued)
		}
		// The queued payload carries the id (the route's carried id, honored).
		entries, _ := mirror.ListOutbox(ctx)
		if !strings.Contains(entries[0].Payload, `"id":"`+hid+`"`) {
			t.Fatalf("the queued payload must carry the client id: %s", entries[0].Payload)
		}

		// The drain: the server's row lands with the CLIENT id.
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		if left := outboxLeft(); left != 0 {
			t.Fatalf("the drain must empty the queue: %d left", left)
		}
		ids := hurdleIDs()
		if len(ids) != 1 || ids[0] != hid {
			t.Fatalf("the server's hurdle must be the client id: %v", ids)
		}

		// THE REPLAY — the same body to BOTH arms. The wire answers the
		// fresh create's own shape at 200 with duplicate:true; the local
		// guard mirrors it byte-for-byte.
		lc, lb := live("POST", "/api/projects/"+pid+"/hurdles", body)
		if lc != http.StatusOK {
			t.Fatalf("live replay: %d %s", lc, lb)
		}
		rec2 := do("POST", "/api/projects/"+pid+"/hurdles", body)
		if rec2.Code != lc {
			t.Fatalf("replay status: live %d local %d (%s)", lc, rec2.Code, recBody(rec2))
		}
		wantReplay := `{"ok":true,"id":"` + hid + `","ids":["` + hid + `"],"duplicate":true}`
		if lb != wantReplay || rec2.Body.String() != wantReplay {
			t.Fatalf("replay body: live %s local %s (want %s)", lb, rec2.Body.String(), wantReplay)
		}
		// Never a second row either side; the replay queued nothing locally.
		if ids := hurdleIDs(); len(ids) != 1 {
			t.Fatalf("the live replay must not mint a second row: %v", ids)
		}
		if n := localHurdleCount(); n != 1 {
			t.Fatalf("the local replay must not insert a second row: %d", n)
		}
		if left := outboxLeft(); left != 0 {
			t.Fatalf("the local replay must queue nothing: %d left", left)
		}
	})

	// ---- (2) THE D-162 GRAMMAR (id + multi-line → 400 both arms) -----------
	t.Run("hurdles_single_line_grammar", func(t *testing.T) {
		body := `{"id":"aaaaaaa1-0000-4000-8000-000000000002","text":"line one\nline two"}`
		lc, lb := live("POST", "/api/projects/"+pid+"/hurdles", body)
		if lc != http.StatusBadRequest {
			t.Fatalf("live grammar verdict: %d %s", lc, lb)
		}
		rec := do("POST", "/api/projects/"+pid+"/hurdles", body)
		if rec.Code != lc || rec.Body.String() != lb {
			t.Fatalf("grammar verdict: live %d %s local %d %s", lc, lb, rec.Code, recBody(rec))
		}
		if lb != `{"error":"invalid_input"}` {
			t.Fatalf("grammar verdict body: %s", lb)
		}
	})

	// ---- (3) THE BACKLOG-DOC REPLAY + THE ONE SEAM -------------------------
	t.Run("backlog_doc_replay_seam", func(t *testing.T) {
		did := "aaaaaaa2-0000-4000-8000-000000000001"
		body := `{"id":"` + did + `","title":"The plan doc","content":"the body"}`

		rec := do("POST", "/api/projects/"+pid+"/backlog/docs", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("local doc create: %d %s", rec.Code, recBody(rec))
		}
		wantCreate := `{"ok":true,"id":"` + did + `"}`
		if rec.Body.String() != wantCreate {
			t.Fatalf("local doc create body: %s (want %s)", rec.Body.String(), wantCreate)
		}
		// THE SEAM: the queued payload carries the id key.
		entries, _ := mirror.ListOutbox(ctx)
		if len(entries) != 1 || entries[0].Entity != "backlog_doc.create" {
			t.Fatalf("the doc create must queue its one op: %+v", entries)
		}
		if !strings.Contains(entries[0].Payload, `"id":"`+did+`"`) {
			t.Fatalf("THE SEAM: the backlog-doc payload must carry the id: %s", entries[0].Payload)
		}

		// The drain: the server's row carries the CLIENT id (the seam's
		// end-to-end proof — pre-M24 the server minted its own and the
		// retarget renamed the local row after it).
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		docs := liveJSON("/api/projects/" + pid + "/backlog")["docs"].([]any)
		if len(docs) != 1 || docs[0].(map[string]any)["id"].(string) != did {
			t.Fatalf("the server's doc must be the client id: %v", docs)
		}

		// The replay: 200 {ok,id,duplicate:true} on both arms, byte-equal.
		lc, lb := live("POST", "/api/projects/"+pid+"/backlog/docs", body)
		if lc != http.StatusOK {
			t.Fatalf("live doc replay: %d %s", lc, lb)
		}
		rec2 := do("POST", "/api/projects/"+pid+"/backlog/docs", body)
		if rec2.Code != lc {
			t.Fatalf("doc replay status: live %d local %d", lc, rec2.Code)
		}
		wantReplay := `{"ok":true,"id":"` + did + `","duplicate":true}`
		if lb != wantReplay || rec2.Body.String() != wantReplay {
			t.Fatalf("doc replay body: live %s local %s (want %s)", lb, rec2.Body.String(), wantReplay)
		}
		docs = liveJSON("/api/projects/" + pid + "/backlog")["docs"].([]any)
		if len(docs) != 1 {
			t.Fatalf("the doc replay must not mint a second doc: %d", len(docs))
		}
		if left := outboxLeft(); left != 0 {
			t.Fatalf("the doc replay must queue nothing: %d left", left)
		}
	})

	// ---- (4) THE LINKS REPLAY (D-161's stuck-badge close) ------------------
	t.Run("links_replay_guard", func(t *testing.T) {
		lid := "aaaaaaa3-0000-4000-8000-000000000001"
		body := `{"id":"` + lid + `","label":"Guarded","url":"https://example.com/guarded"}`

		rec := do("POST", "/api/projects/"+pid+"/links", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("local link create: %d %s", rec.Code, recBody(rec))
		}
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		links := liveJSON("/api/projects/" + pid + "/links")["links"].([]any)
		if len(links) != 1 || links[0].(map[string]any)["id"].(string) != lid {
			t.Fatalf("the server's link must be the client id: %v", links)
		}

		// THE GUARD: the replay answers 200 {ok,id,duplicate:true} on both
		// arms — the pre-M24 wire answered 500 on the PK (the dead-letter
		// + the never-clearing badge).
		lc, lb := live("POST", "/api/projects/"+pid+"/links", body)
		if lc != http.StatusOK {
			t.Fatalf("live link replay: %d %s", lc, lb)
		}
		rec2 := do("POST", "/api/projects/"+pid+"/links", body)
		if rec2.Code != lc {
			t.Fatalf("link replay status: live %d local %d", lc, rec2.Code)
		}
		wantReplay := `{"ok":true,"id":"` + lid + `","duplicate":true}`
		if lb != wantReplay || rec2.Body.String() != wantReplay {
			t.Fatalf("link replay body: live %s local %s (want %s)", lb, rec2.Body.String(), wantReplay)
		}
		links = liveJSON("/api/projects/" + pid + "/links")["links"].([]any)
		if len(links) != 1 {
			t.Fatalf("the link replay must not mint a second row: %d", len(links))
		}
		if left := outboxLeft(); left != 0 {
			t.Fatalf("the link replay must queue nothing: %d left", left)
		}
	})

	// ---- (5) THE DRAIN REPLAY (the transport-unknown window closed) --------
	t.Run("drain_replay_noop", func(t *testing.T) {
		hid := "aaaaaaa4-0000-4000-8000-000000000001"
		createBody := `{"id":"` + hid + `","text":"the drained hurdle"}`

		// The first attempt: the local create + the drain land the row.
		rec := do("POST", "/api/projects/"+pid+"/hurdles", createBody)
		if rec.Code != http.StatusCreated {
			t.Fatalf("local create: %d %s", rec.Code, recBody(rec))
		}
		if _, err := engine.Drain(ctx); err != nil {
			t.Fatalf("drain: %v", err)
		}
		before := hurdleIDs()

		// The transport-unknown replay: the SAME op re-queued (the first
		// attempt's response was lost — the row already landed server-side).
		if err := mirror.EnqueueOutbox(ctx, store.OutboxOp{
			Op: "POST", Entity: "hurdle.create", EntityID: hid,
			ClientID: hid,
			Payload:  `{"id":"` + hid + `","project_id":"` + pid + `","text":"the drained hurdle"}`,
		}); err != nil {
			t.Fatalf("re-enqueue: %v", err)
		}

		// The drain replays into the guard: 200-duplicate → Done (never
		// Held, never Dead — the pre-M24 wire answered 500 here and the op
		// dead-lettered after 5 attempts).
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("replay drain: %v", err)
		}
		if res.Done != 1 || res.Held != 0 || res.Dead != 0 || res.Dropped != 0 {
			t.Fatalf("the replay drain's verdict: %+v", res)
		}
		if left := outboxLeft(); left != 0 {
			t.Fatalf("the replayed op must DROP: %d left", left)
		}
		// Never a second row; the local row keeps the CLIENT id (the 2xx
		// body's id equals the op's — RetargetClientBorn no-ops by design).
		after := hurdleIDs()
		if len(after) != len(before) {
			t.Fatalf("the replay drain must not mint a row: before %v after %v", before, after)
		}
		var localID string
		if err := mirror.RawQueryRow(ctx, `SELECT id FROM hurdles WHERE project_id = ? AND id = ?`, []any{pid, hid}, &localID); err != nil {
			t.Fatalf("the local row must still carry the client id: %v", err)
		}
	})
}
