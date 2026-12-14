package localapi

// difftest_canvas_test.go — THE M17 DIFFERENTIAL BATTERY (the canvas/
// whiteboard round's Lane B arms — the M14/M15 shape): the family's reads
// and the LWW sync write, live vs local against the real localnode at
// SYNC_REF, then the outbox + drain convergence with the server state read
// back through the real API (§14.3's assertion rule):
//
//	(A) THE READ PARITY — the same GET shapes driven at the live server and
//	    at the local registry (the router → Lane B): /api/canvas/full on
//	    BOTH boards, the viewport GET with bounds, and the F-L4 garbage
//	    bounds (the open-default fallback) — body byte-exact.
//	(B) THE WRITE PARITY — the same POST /api/canvas/sync batches: a valid
//	    create (applied), the AP-34 mixed batch (a bad element skipped, its
//	    siblings land — one unsaveable element never poisons the queue),
//	    and the LWW loser (an older replay applied:[]).
//	(C) THE OUTBOX + THE COLLAPSE — the local writes' ops spell
//	    canvas_element.sync (the pinned family spelling), base = the local
//	    truth's own moment, and a second edit of the same element collapses
//	    the queued op (one row, the newest full state — queue.js's own law).
//	(D) THE DRAIN + THE CONVERGENCE — Drain ships the queued ops to the
//	    real server; the server's full board carries the local truths; the
//	    mirror equals the served rows (PullAll's re-serve is a no-op).
//	(E) THE COLD-MIRROR DECLINE — every arm falls through on a cold mirror
//	    (the S16 law).
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// m17ElementJSON builds one element body exactly as the pages' serializer
// does (every defaulted field explicit, angle a NUMBER — the AP-34 null
// lesson the harness itself recorded).
func m17ElementJSON(id, board, content, updatedAt string) string {
	return `{"id":"` + id + `","type":"sticky","x":10,"y":20,"width":180,"height":180,` +
		`"color":"#a5f3fc","content":"` + content + `","font_size":null,"text_align":null,` +
		`"promoted_project_id":null,"z_index":0,"deleted":0,"locked":0,"angle":0,` +
		`"board":"` + board + `","created_at":"` + updatedAt + `","updated_at":"` + updatedAt + `"}`
}

func TestM17DifferentialCanvas(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M17 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, up, st, mirror, rt := m11Boot(t)
	_ = up
	base := st.Base

	// The shared clock: minted client stamps (the pages' own serializer
	// shape), ordered by construction.
	var tick int
	m17Stamp := func() string {
		tick++
		return time.Now().UTC().Add(time.Duration(tick) * 20 * time.Millisecond).UTC().Format("2006-01-02T15:04:05.000Z")
	}

	// seedLive writes straight at the live server (the fixture's own API).
	seedLive := func(body string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/canvas/sync", []byte(body))
		if err != nil || resp.Status != 200 {
			t.Fatalf("seed: %v (status %d body %s)", err, resp.Status, string(resp.Body))
		}
	}

	// THE SEED WORLD (live): one element per board, pulled into the mirror
	// so the local side serves the same rows.
	liveA := "dddddddd-dddd-4ddd-8ddd-dddddddd0001"
	liveB := "dddddddd-dddd-4ddd-8ddd-dddddddd0002"
	born := m17Stamp()
	seedLive(`{"elements":[` +
		m17ElementJSON(liveA, "canvas", "M17 canvas live sticky", born) + `,` +
		m17ElementJSON(liveB, "notebook", "M17 notebook live sticky", born) + `]}`)
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
	}

	// m17Get drives both sides' GETs (the parity compare unit).
	m17Get := func(path string) (live, local string) {
		t.Helper()
		liveSide := m15Live(t, client, base, http.MethodGet, path, "", "", false)
		localSide := m15Local(t, rt, http.MethodGet, path, "", "", false)
		if liveSide.status != localSide.status {
			t.Fatalf("GET %s: status live %d local %d", path, liveSide.status, localSide.status)
		}
		if liveSide.ctype != localSide.ctype {
			t.Fatalf("GET %s: ctype live %q local %q", path, liveSide.ctype, localSide.ctype)
		}
		return liveSide.body, localSide.body
	}

	// ---------------------------------------------------------------- (A)
	// THE READ PARITY — byte-exact on both boards + the viewport arms.
	{
		for _, path := range []string{
			"/api/canvas/full?board=canvas",
			"/api/canvas/full?board=notebook",
			"/api/canvas/full", // board defaults to canvas
			"/api/canvas?board=notebook",
			// the viewport bounds: the element (x 10..190) vs the bounds
			"/api/canvas?minX=0&maxX=100&minY=0&maxY=100",   // overlaps → served
			"/api/canvas?minX=200&maxX=300&minY=0&maxY=100", // outside → empty
			// the F-L4 garbage-bounds fallback (open defaults → all)
			"/api/canvas?minX=abc&maxY=%20",
		} {
			live, local := m17Get(path)
			if live != local {
				t.Errorf("GET %s: body live %s local %s", path, live, local)
			}
		}
	}

	// ---------------------------------------------------------------- (B)
	// THE WRITE PARITY — the same batches at both sides (the local side's
	// writes land in the MIRROR + the outbox; the live side's in the
	// server; the compared fields are the route's own verdicts).
	{
		writeBoth := func(name, body string) (liveApplied, localApplied []string, liveSkipped, localSkipped int) {
			t.Helper()
			parse := func(body string) (ids []string, skipped int) {
				var res struct {
					Applied []string `json:"applied"`
					Skipped int      `json:"skipped"`
				}
				if err := json.Unmarshal([]byte(body), &res); err != nil {
					t.Fatalf("%s: decode %q: %v", name, body, err)
				}
				return res.Applied, res.Skipped
			}
			liveSide := m15Live(t, client, base, http.MethodPost, "/api/canvas/sync", body, "application/json", false)
			localSide := m15Local(t, rt, http.MethodPost, "/api/canvas/sync", body, "application/json", false)
			if liveSide.status != localSide.status {
				t.Fatalf("%s: status live %d local %d (live %s local %s)", name, liveSide.status, localSide.status, liveSide.body, localSide.body)
			}
			liveApplied, liveSkipped = parse(liveSide.body)
			localApplied, localSkipped = parse(localSide.body)
			return
		}

		// (1) A valid create — both sides apply.
		parA := "dddddddd-dddd-4ddd-8ddd-dddddddd0011"
		liveA2, localA2, ls, ss := writeBoth("valid create",
			`{"elements":[`+m17ElementJSON(parA, "canvas", "M17 parity sticky", m17Stamp())+`]}`)
		if len(liveA2) != 1 || liveA2[0] != parA || len(localA2) != 1 || localA2[0] != parA {
			t.Fatalf("valid create: live %v local %v", liveA2, localA2)
		}
		if ls != 0 || ss != 0 {
			t.Fatalf("valid create skips: live %d local %d", ls, ss)
		}

		// (2) THE AP-34 MIXED BATCH: one bad element (a null angle — the
		// harness's own recorded lesson) is skipped; its siblings land.
		good := "dddddddd-dddd-4ddd-8ddd-dddddddd0012"
		bad := `{"id":"dddddddd-dddd-4ddd-8ddd-dddddddd0013","type":"sticky","x":1,"y":2,"angle":null,` +
			`"color":"#fff","content":"bad","z_index":0,"deleted":0,"locked":0,"board":"canvas",` +
			`"created_at":"` + m17Stamp() + `","updated_at":"` + m17Stamp() + `"}`
		liveB2, localB2, ls, ss := writeBoth("mixed batch",
			`{"elements":[`+bad+`,`+m17ElementJSON(good, "canvas", "M17 good sibling", m17Stamp())+`]}`)
		if len(liveB2) != 1 || liveB2[0] != good || len(localB2) != 1 || localB2[0] != good {
			t.Fatalf("mixed batch: live %v local %v", liveB2, localB2)
		}
		if ls != 1 || ss != 1 {
			t.Fatalf("mixed batch skips: live %d local %d", ls, ss)
		}

		// (3) THE LWW LOSER: an older replay of the live element is
		// applied:[] on both sides (the stored row wins).
		liveC, localC, ls, ss := writeBoth("lww loser",
			`{"elements":[`+m17ElementJSON(liveA, "canvas", "M17 stale replay", "2020-01-01T00:00:00.000Z")+`]}`)
		if len(liveC) != 0 || len(localC) != 0 || ls != 0 || ss != 0 {
			t.Fatalf("lww loser: live %v local %v (skips %d %d)", liveC, localC, ls, ss)
		}

		// (4) The body-level 400s match: not an array / over 500.
		for name, body := range map[string]string{
			"not an object":         `nope`,
			"elements not an array": `{"elements":5}`,
			"over the cap":          `{"elements":[` + strings.TrimSuffix(strings.Repeat(m17ElementJSON("dddddddd-dddd-4ddd-8ddd-dddddddd0099", "canvas", "x", m17Stamp())+",", 501), ",") + `]}`,
		} {
			liveSide := m15Live(t, client, base, http.MethodPost, "/api/canvas/sync", body, "application/json", false)
			localSide := m15Local(t, rt, http.MethodPost, "/api/canvas/sync", body, "application/json", false)
			if liveSide.status != localSide.status {
				t.Errorf("%s: status live %d local %d", name, liveSide.status, localSide.status)
			}
		}
	}

	// ---------------------------------------------------------------- (C)
	// THE OUTBOX + THE COLLAPSE — the local writes' ops.
	{
		elID := "dddddddd-dddd-4ddd-8ddd-dddddddd0021"
		s1 := m17Stamp()
		m15Local(t, rt, http.MethodPost, "/api/canvas/sync", `{"elements":[`+m17ElementJSON(elID, "notebook", "M17 first edit", s1)+`]}`, "application/json", false)
		s2 := m17Stamp()
		m15Local(t, rt, http.MethodPost, "/api/canvas/sync", `{"elements":[`+m17ElementJSON(elID, "notebook", "M17 second edit", s2)+`]}`, "application/json", false)

		ops, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("outbox list: %v", err)
		}
		// (B)'s own parity writes queued their ops too — the collapse
		// verdict scopes to THIS element's ops.
		var mine []store.OutboxEntry
		for i := range ops {
			if ops[i].EntityID == elID {
				mine = append(mine, ops[i])
			}
		}
		if len(mine) != 1 {
			t.Fatalf("the second edit must COLLAPSE the queued op (queue.js's own law): %d ops for %s", len(mine), elID)
		}
		op := mine[0]
		if op.Entity != "canvas_element.sync" || op.EntityID != elID {
			t.Fatalf("the op's family spelling: %+v", op)
		}
		if op.BaseUpdatedAt == nil || *op.BaseUpdatedAt != s2 {
			t.Fatalf("the op's base must be the local truth's own moment: %v", op.BaseUpdatedAt)
		}
		var payload struct {
			Elements []struct {
				Content string `json:"content"`
			} `json:"elements"`
		}
		if err := json.Unmarshal([]byte(op.Payload), &payload); err != nil || len(payload.Elements) != 1 || payload.Elements[0].Content != "M17 second edit" {
			t.Fatalf("the op's payload must carry the newest full state: %s", op.Payload)
		}
	}

	// ---------------------------------------------------------------- (D)
	// THE DRAIN + THE CONVERGENCE — the queued ops ship to the real server.
	{
		engine := hibanasync.New(client, mirror)
		engine.SetRelogin(func(ctx context.Context) error {
			return client.Login(ctx, st.User, st.Password)
		})
		res, err := engine.Drain(ctx)
		if err != nil || res.Done < 1 {
			t.Fatalf("the drain must ship the queued ops: %+v (err %v)", res, err)
		}

		// The server's truth read back through the real API (§14.3): the
		// full boards carry the local truths.
		for _, tc := range []struct{ board, id, content string }{
			{"canvas", "dddddddd-dddd-4ddd-8ddd-dddddddd0011", "M17 parity sticky"},
			{"canvas", "dddddddd-dddd-4ddd-8ddd-dddddddd0012", "M17 good sibling"},
			{"notebook", "dddddddd-dddd-4ddd-8ddd-dddddddd0021", "M17 second edit"},
		} {
			resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/canvas/full?board="+tc.board, nil)
			if err != nil || resp.Status != 200 {
				t.Fatalf("the server board %s: %v (%d)", tc.board, err, resp.Status)
			}
			if !strings.Contains(string(resp.Body), `"id":"`+tc.id+`"`) ||
				!strings.Contains(string(resp.Body), `"content":"`+tc.content+`"`) {
				t.Fatalf("the server's %s board must carry %s: %s", tc.board, tc.content, string(resp.Body))
			}
		}

		// PullAll re-serves the drained rows over the mirror — the mirror
		// equals the server (the convergence), and the read parity holds
		// again (the local GET now serves the drained truths).
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("convergence pull: %v", errs)
		}
		live, local := m17Get("/api/canvas/full?board=notebook")
		if live != local {
			t.Fatalf("post-drain read parity: live %s local %s", live, local)
		}
	}

	// ---------------------------------------------------------------- (E)
	// THE COLD-MIRROR DECLINE — every arm falls through (the S16 law).
	{
		cold, err := store.Open(t.TempDir() + "/cold.db")
		if err != nil {
			t.Fatalf("cold store: %v", err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		for _, shape := range []struct{ method, path string }{
			{http.MethodGet, "/api/canvas"},
			{http.MethodGet, "/api/canvas/full"},
			{http.MethodPost, "/api/canvas/sync"},
		} {
			req := httptest.NewRequest(shape.method, shape.path, strings.NewReader(`{"elements":[]}`))
			req.Header.Set("Content-Type", "application/json")
			if h, ok := coldReg.Lookup(req); ok {
				_ = h
				t.Errorf("a cold mirror must decline %s %s", shape.method, shape.path)
			}
		}
	}
}
