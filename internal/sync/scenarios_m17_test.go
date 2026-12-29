package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

// scenarios_m17_test.go — THE M17 SCENARIO BATTERY (the canvas/whiteboard
// round, the desktop half — the M13/M16 shape). The same opt-in gate as the
// S13/S14/M13/M16 batteries (HIBANA_S13_SCENARIOS + HIBANA_S13_SRC — the
// desktop.yml sync-scenarios lane sets both), the same boot: the REAL
// hibana-source at SYNC_REF through the localnode, the same §14.3 assertion
// rule — server state read back through the real API, never the local mirror
// alone.
//
// The slice (the round's exit checks, proven live):
//
//	eight-scope pull   PullAll over the EIGHT scopes (canvas appended LAST)
//	                   lands the canvas family from a first-pull cold mirror;
//	                   every scope watermarked; the mirror's rows EQUAL the
//	                   served pages column for column (the localnode
//	                   differential); the absent-scope answer names the
//	                   canvas collection (the LIVE drift gate).
//	stamps            a second client's LWW edit moves an element's
//	                   updated_at past the watermark; the next pull serves
//	                   the moved row and the mirror's stamp equals the
//	                   served one (the born-stamped family's whole point).
//	tombstones         a soft-deleted element with an 8-day-old stamp rides
//	                   the SWEEP on the next sync POST: the hard-deleted
//	                   row's canvas_element tombstone rides a SEVEN-scope
//	                   page verbatim (NOT scope-filtered — SYNC.md §4's law)
//	                   and the eight-scope PullAll APPLIES it (the
//	                   missed-window convergence).
//	conflict model     the document-table conflict model (RECON §49's
//	                   recorded design): a queued canvas_element.sync op
//	                   whose base the served row has NOT passed KEEPS the
//	                   local row (the drain ships it; the server's LWW
//	                   accepts it; the next pull re-serves the winner) and
//	                   one whose base the served row HAS passed converges to
//	                   the server row (the LWW-verdict arm: the local edit
//	                   lost — the same verdict the web's own long-offline
//	                   flush suffers — the moot op drops in the same apply).
//	omission           the canvas scope is delta-only: a second pull with
//	                   nothing moved applies ZERO canvas rows and NEVER wipes
//	                   the mirrored set (an absent collection = no change,
//	                   never "empty set").
func TestM17CanvasMirrorScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M17 sync scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- boot the real server + the fault proxy (the S13 harness's own) ---
	up := &s13Upstream{
		t:         t,
		src:       src,
		repoRoot:  s13RepoRoot(t),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
		port:      0,
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("proxy port: %v", err)
	}
	proxyPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	t.Logf("localnode up: %s (db %s)", st.Base, st.DbPath)

	fault := newS13Fault(st.Base)
	proxy := httptest.NewUnstartedServer(fault.handler())
	proxy.Listener = mustListen(t, proxyPort)
	proxy.Start()
	t.Cleanup(proxy.Close)

	newEngine := func() (*Engine, *store.Store) {
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		t.Cleanup(func() { mirror.Close() })
		e := New(c, mirror)
		e.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		return e, mirror
	}

	// secondClient: the "another client" — a REAL api.Client logged in as the
	// same fixture user, talking DIRECTLY to the server (the M16 shape).
	secondClient := func() *api.Client {
		c, err := api.New(st.Base)
		if err != nil {
			t.Fatalf("second api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("second login: %v", err)
		}
		return c
	}

	mustCall := func(c *api.Client, method, path string, body []byte) *api.Response {
		t.Helper()
		resp, err := c.Request(ctx, method, path, body)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("%s %s: status %d body %s", method, path, resp.Status, string(resp.Body))
		}
		return resp
	}

	// syncCanvas is the queue's own flush shape: POST /api/canvas/sync with a
	// batch of FULL-STATE elements (client-supplied ids + stamps — the LWW
	// contract's own wire). The AP-34 lesson in the harness's own skin: the
	// route 200s with per-element tolerance (skipped counts the rejects), so
	// the assert MUST prove every element APPLIED — a silent skip is a lost
	// world, never a green test.
	syncCanvas := func(c *api.Client, els ...map[string]any) {
		t.Helper()
		resp := mustCall(c, http.MethodPost, "/api/canvas/sync", []byte(mustJSON(t, map[string]any{"elements": els})))
		var applied struct {
			Applied []string `json:"applied"`
			Skipped int      `json:"skipped"`
		}
		if err := json.Unmarshal(resp.Body, &applied); err != nil {
			t.Fatalf("the sync response decode: %v (%s)", err, string(resp.Body))
		}
		if applied.Skipped != 0 || len(applied.Applied) != len(els) {
			t.Fatalf("every element must APPLY (skipped=%d applied=%d want=%d): %s", applied.Skipped, len(applied.Applied), len(els), string(resp.Body))
		}
	}

	// element builds one legal element record (the zod grammar, all defaulted
	// fields explicit — both boards ride the one table; angle is a NUMBER —
	// the pages' own serializer sends Math.round(obj.angle || 0), and the
	// server's angle zod has no .nullable(): a null silently skips the
	// element under AP-34).
	element := func(id, board, content, updatedAt string) map[string]any {
		return map[string]any{
			"id": id, "type": "sticky", "x": 10.0, "y": 20.0, "width": 180.0, "height": 180.0,
			"color": "#a5f3fc", "content": content, "font_size": nil, "text_align": nil,
			"promoted_project_id": nil, "z_index": 0.0, "deleted": 0.0, "locked": 0.0,
			"angle": 0.0, "board": board, "created_at": updatedAt, "updated_at": updatedAt,
		}
	}

	// meID answers the fixture user's id (the SERVED rows carry user_id — the
	// direct-scoping column; the synthetic mirror-page applies need it).
	meID := func(c *api.Client) string {
		t.Helper()
		me, err := c.Me(ctx)
		if err != nil || me == nil {
			t.Fatalf("the fixture Me: %v", err)
		}
		return me.User.ID
	}

	// stamp mints one client-supplied LWW moment (canvas.js's own serializer
	// stamps every mutation with new Date().toISOString() at edit time — the
	// tests mint the same shape, with ticks between so consecutive writes
	// differ for the > verdicts).
	var stampTick = 0
	stamp := func() string {
		stampTick++
		return time.Now().UTC().Add(time.Duration(stampTick) * 20 * time.Millisecond).Format("2006-01-02T15:04:05.000Z")
	}

	// createCanvasWorld seeds a fresh canvas family server-side through the
	// real API and returns the ids: one canvas-board element + one
	// notebook-board element (both boards ride the ONE collection).
	createCanvasWorld := func(c *api.Client, n int) (canvasID, notebookID string) {
		t.Helper()
		canvasID = fmt.Sprintf("dddddddd-dddd-4ddd-8ddd-dddddddd%04d", n*1000+201)
		notebookID = fmt.Sprintf("dddddddd-dddd-4ddd-8ddd-dddddddd%04d", n*1000+202)
		born := stamp()
		syncCanvas(c,
			element(canvasID, "canvas", fmt.Sprintf("M17 w%d canvas sticky", n), born),
			element(notebookID, "notebook", fmt.Sprintf("M17 w%d notebook sticky", n), born))
		return canvasID, notebookID
	}

	// mirrorCanvas reads one mirrored element's SERVED columns (the
	// allow-list's exact set — the differential's mirror side).
	mirrorCanvas := func(mirror *store.Store, id string) (map[string]string, bool) {
		t.Helper()
		var row struct {
			ID        string
			UserID    string
			Type      string
			X, Y      float64
			Content   string
			Board     string
			CreatedAt string
			UpdatedAt string
		}
		err := mirror.RawQueryRow(ctx,
			`SELECT id, user_id, type, x, y, content, board, created_at, updated_at FROM canvas_elements WHERE id = ?`,
			[]any{id}, &row.ID, &row.UserID, &row.Type, &row.X, &row.Y, &row.Content, &row.Board, &row.CreatedAt, &row.UpdatedAt)
		if err != nil {
			return nil, false
		}
		return map[string]string{"id": row.ID, "user_id": row.UserID, "type": row.Type,
			"x": fmt.Sprint(row.X), "y": fmt.Sprint(row.Y), "content": row.Content,
			"board": row.Board, "created_at": row.CreatedAt, "updated_at": row.UpdatedAt}, true
	}

	// servedCanvasRows fetches the RAW canvas-scope pages from the real
	// server (RequestFresh) and returns the served rows (the differential's
	// server side).
	servedCanvasRows := func(e *Engine, since string) []map[string]any {
		t.Helper()
		path := "/api/sync/changes?scope=canvas"
		if since != "" {
			path += "&since=" + since
		}
		var out []map[string]any
		for {
			resp, err := e.client.RequestFresh(ctx, http.MethodGet, path, nil)
			if err != nil {
				t.Fatalf("raw canvas page: %v", err)
			}
			var page struct {
				Upserts    map[string][]map[string]any `json:"upserts"`
				NextCursor *string                     `json:"next_cursor"`
			}
			if err := json.Unmarshal(resp.Body, &page); err != nil {
				t.Fatalf("raw canvas page decode: %v", err)
			}
			out = append(out, page.Upserts["canvas_elements"]...)
			if page.NextCursor == nil || *page.NextCursor == "" {
				return out
			}
			path = "/api/sync/changes?scope=canvas&cursor=" + *page.NextCursor
		}
	}

	// =========================================================================
	// SCENARIO M17-1 — the eight-scope pull + the localnode differential +
	// the live canvas drift gate.
	// =========================================================================
	t.Run("scenario_m17_1_eight_scope_pull_and_differential", func(t *testing.T) {
		fault.release()
		w := secondClient()
		canvasID, notebookID := createCanvasWorld(w, 1)

		// THE LIVE DRIFT GATE: the absent-scope pull answers with the canvas
		// family riding the whole-world answer (a server that did not ship
		// the eighth scope fails HERE — and the explicit PullAll below
		// would 400 louder).
		resp, err := w.Request(ctx, http.MethodGet, "/api/sync/changes", nil)
		if err != nil {
			t.Fatalf("absent-scope probe: %v", err)
		}
		var head struct {
			Upserts map[string][]map[string]any `json:"upserts"`
		}
		if err := json.Unmarshal(resp.Body, &head); err != nil {
			t.Fatalf("absent-scope decode: %v", err)
		}
		if _, ok := head.Upserts["canvas_elements"]; !ok {
			t.Fatalf("the absent-scope answer is missing the canvas_elements family (the vocabulary drifted): %v", head.Upserts)
		}

		// THE EIGHT-SCOPE PULL: a cold mirror, PullAll, every scope applies;
		// canvas walks LAST (the server's canonical order — the M17 rung of
		// decision 149b's ladder).
		e, mirror := newEngine()
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("pull errors: %v", errs)
		}
		if len(pulls) != 11 {
			t.Fatalf("PullAll walked %d scopes, want 11 (canvas then the M22 `detail` rung then the twin port's `scratch` + `linkdump` rungs — the ladder-growth class)", len(pulls))
		}
		for _, p := range pulls {
			if !p.Applied {
				t.Fatalf("scope %s did not apply: %+v", p.Scope, p)
			}
			row, ok, _ := mirror.GetSyncState(ctx, p.Scope)
			if !ok || row.Cursor == nil || *row.Cursor == "" {
				t.Fatalf("scope %s has no watermark after the first pull: %+v", p.Scope, row)
			}
		}
		if pulls[len(pulls)-1].Scope != "linkdump" {
			t.Fatalf("linkdump must walk LAST (the twin port's rung of decision 149b's ladder — the ladder-growth class), got %+v", pulls)
		}
		if pulls[len(pulls)-2].Scope != "scratch" {
			t.Fatalf("scratch must walk second-from-last (the twin port's rung), got %+v", pulls)
		}
		if pulls[len(pulls)-3].Scope != "detail" {
			t.Fatalf("detail must walk third-from-last (the M22 rung of decision 149b's ladder), got %+v", pulls)
		}
		if pulls[len(pulls)-4].Scope != "canvas" {
			t.Fatalf("canvas must walk fourth-from-last (the server's canonical order), got %+v", pulls)
		}

		// The mirror holds BOTH boards' elements (the one table, the two
		// boards), with the served columns verbatim.
		got, ok := mirrorCanvas(mirror, canvasID)
		if !ok || got["content"] != "M17 w1 canvas sticky" || got["board"] != "canvas" {
			t.Fatalf("the mirrored canvas element = %+v (ok %v)", got, ok)
		}
		gotNB, ok := mirrorCanvas(mirror, notebookID)
		if !ok || gotNB["content"] != "M17 w1 notebook sticky" || gotNB["board"] != "notebook" {
			t.Fatalf("the mirrored notebook element = %+v (ok %v)", gotNB, ok)
		}
		if got["updated_at"] == "" || got["updated_at"] != got["created_at"] {
			t.Fatalf("the family's birth stamp must round-trip verbatim (born stamped): %+v", got)
		}

		// THE LOCALNODE DIFFERENTIAL: the served pages' rows == the mirror's
		// rows, column for column (the exit check's own shape).
		served := servedCanvasRows(e, "")
		if len(served) < 2 {
			t.Fatalf("the served pages must carry the world: %d elements", len(served))
		}
		for _, sv := range served {
			id, _ := sv["id"].(string)
			if id == "" {
				continue
			}
			m, ok := mirrorCanvas(mirror, id)
			if !ok {
				t.Fatalf("a served element is missing from the mirror: %s", id)
			}
			for _, col := range []string{"id", "user_id", "type", "content", "board", "created_at", "updated_at"} {
				want := fmt.Sprint(sv[col])
				if m[col] != want {
					t.Fatalf("element %s column %s: mirror %q != served %q", id, col, m[col], want)
				}
			}
		}
	})

	// =========================================================================
	// SCENARIO M17-2 — the LWW stamps: a second client's newer edit moves
	// updated_at past the watermark; the next pull serves exactly the moved
	// element and the mirror's stamp equals the served one.
	// =========================================================================
	t.Run("scenario_m17_2_lww_stamps_move_and_land", func(t *testing.T) {
		fault.release()
		w := secondClient()
		canvasID, _ := createCanvasWorld(w, 2)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		before, ok := mirrorCanvas(mirror, canvasID)
		if !ok || before["content"] != "M17 w2 canvas sticky" {
			t.Fatalf("the pre-edit mirror row = %+v (ok %v)", before, ok)
		}
		// Clear the client-side 5-second overlap window BEFORE the mutation so
		// the since-cut verdict is deterministic (the M13/M16 scenario lesson).
		time.Sleep(5500 * time.Millisecond)

		// Another client's newer edit: the client-supplied stamp is the LWW
		// key — the server row moves to it (a fresh stamp past the watermark,
		// minted the way canvas.js mints every edit).
		editStamp := stamp()
		syncCanvas(w, element(canvasID, "canvas", "M17 w2 edited by the other client", editStamp))
		served := servedCanvasRows(e, "")
		var servedStamp string
		for _, sv := range served {
			if sv["id"] == canvasID {
				servedStamp, _ = sv["updated_at"].(string)
			}
		}
		if servedStamp != editStamp {
			t.Fatalf("the served stamp must be the client's own LWW moment: %q", servedStamp)
		}

		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("second pull errors: %v", errs)
		}
		after, ok := mirrorCanvas(mirror, canvasID)
		if !ok || after["content"] != "M17 w2 edited by the other client" {
			t.Fatalf("the post-edit mirror row = %+v (ok %v)", after, ok)
		}
		if after["updated_at"] != servedStamp {
			t.Fatalf("the mirror's stamp must equal the served one: mirror %q served %q", after["updated_at"], servedStamp)
		}
	})

	// =========================================================================
	// SCENARIO M17-3 — the sweep's tombstone: a soft-deleted element with an
	// 8-day-old stamp rides the SWEEP on the next sync POST; the
	// canvas_element tombstone rides a SEVEN-scope page verbatim (not
	// scope-filtered) and the eight-scope PullAll APPLIES it — the
	// missed-window convergence.
	// =========================================================================
	t.Run("scenario_m17_3_sweep_tombstone_not_scope_filtered_and_applied", func(t *testing.T) {
		fault.release()
		w := secondClient()
		// THE MISSED-WINDOW DESKTOP, compressed honestly: the doomed element is
		// born LIVE with an 8-day-old stamp (the LWW contract accepts any
		// client-supplied moment), the "desktop" mirrors it through a REAL
		// synthetic pull shape (a final canvas page carrying the live row at a
		// serverTime 7.75 days ago — exactly the pull a desktop that last
		// synced 7.75 days ago performed), and ONLY THEN does the other client
		// soft-delete the element with a 7.5-day-old stamp — newer than the
		// birth (the LWW accepts the delete) yet older than the sweep's 7-day
		// cutoff, so the SAME sync POST's sweep takes the row and tombstones
		// it (deletedAt = the row's own soft-delete moment).
		doomed := "dddddddd-dddd-4ddd-8ddd-dddddddd3301"
		birth := time.Now().UTC().Add(-8 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		syncCanvas(w, element(doomed, "canvas", "M17 w3 doomed sticky", birth))

		e, mirror := newEngine()
		// The missed-window desktop's own state, through the real apply path:
		// the LIVE row + the 7.75-day-ago watermark, one transaction.
		lastSync := time.Now().UTC().Add(-186 * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
		seedRow := element(doomed, "canvas", "M17 w3 doomed sticky", birth)
		seedRow["user_id"] = meID(w)
		if _, err := mirror.ApplyDeltaPage(ctx, "canvas", lastSync, store.DeltaPage{
			Upserts: map[string][]map[string]any{
				"canvas_elements": {seedRow},
			},
		}, true); err != nil {
			t.Fatalf("the missed-window seed (the desktop's own last pull): %v", err)
		}
		got, ok := mirrorCanvas(mirror, doomed)
		if !ok || got["content"] != "M17 w3 doomed sticky" {
			t.Fatalf("the doomed row must mirror LIVE first: %+v (ok %v)", got, ok)
		}

		// The soft-delete with the old-enough stamp: the LWW accepts it (newer
		// than the birth), and the same POST's sweep takes the row + writes its
		// canvas_element tombstone.
		softDelete := time.Now().UTC().Add(-180 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		syncCanvas(w, func() map[string]any {
			el := element(doomed, "canvas", "M17 w3 doomed sticky", softDelete)
			el["deleted"] = 1.0
			return el
		}())
		full, err := w.Request(ctx, http.MethodGet, "/api/canvas/full?board=canvas", nil)
		if err != nil || full.Status != 200 {
			t.Fatalf("the swept board read: %v (status %d)", err, full.Status)
		}
		var board struct {
			Elements []struct {
				ID string `json:"id"`
			} `json:"elements"`
		}
		if err := json.Unmarshal(full.Body, &board); err != nil {
			t.Fatalf("full board decode: %v", err)
		}
		for _, el := range board.Elements {
			if el.ID == doomed {
				t.Fatalf("the swept row must be GONE from the server (the sweep took it in the delete POST)")
			}
		}

		// The raw SEVEN-scope pull (the PRE-M17 vocabulary verbatim — the
		// decision-149b contract's own wire) must serve the canvas tombstone
		// anyway: tombstones are not scope-filtered.
		sevenPath := "/api/sync/changes?scope=projects,kanban,todo,notes,ideas,clients,reports"
		resp, err := e.client.RequestFresh(ctx, http.MethodGet, sevenPath, nil)
		if err != nil {
			t.Fatalf("seven-scope probe: %v", err)
		}
		var page struct {
			Tombstones []struct {
				Entity    string `json:"entity"`
				EntityID  string `json:"entity_id"`
				DeletedAt string `json:"deleted_at"`
			} `json:"tombstones"`
			NextCursor *string `json:"next_cursor"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			t.Fatalf("seven-scope decode: %v", err)
		}
		saw := false
		for _, tb := range page.Tombstones {
			if tb.Entity == "canvas_element" && tb.EntityID == doomed {
				saw = true
				if tb.DeletedAt != softDelete {
					t.Fatalf("the sweep's tombstone must mirror the row's own soft-delete moment: %q", tb.DeletedAt)
				}
			}
		}
		if !saw {
			t.Fatalf("the canvas_element tombstone must ride a seven-scope page verbatim: %+v", page.Tombstones)
		}

		// The eight-scope PullAll APPLIES it: the missed-window desktop's LIVE
		// row goes (the tombstone's moment is NEWER than the row it holds, and
		// the pull's since — the 7.75-day-old watermark minus the overlap —
		// serves the 7.5-day-old tombstone). THE CONVERGENCE.
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("tombstone pull errors: %v", errs)
		}
		if got, ok := mirrorCanvas(mirror, doomed); ok {
			t.Fatalf("the sweep's tombstone must remove the mirrored row: %+v", got)
		}
	})

	t.Run("scenario_m17_4_lww_conflict_model_both_arms", func(t *testing.T) {
		fault.release()
		w := secondClient()
		keptID, lostID := createCanvasWorld(w, 4)

		e, mirror := newEngine()
		if _, errs := e.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		// Clear the client-side 5-second overlap window BEFORE the mutations so
		// the since-cut verdict is deterministic (the M13/M16 scenario lesson).
		time.Sleep(5500 * time.Millisecond)

		// The ordered clock: T1 (the other client's older edit) < T2 (the two
		// LOCAL truths — the base) < T3 (the other client's newer edit).
		t1 := stamp()
		t2 := stamp()
		t3 := stamp()
		uid := meID(w)

		// The LOCAL truths land the way the Lane B arm lands them: the row
		// applies to the mirror (the synthetic non-final page — the write
		// core's own SQL in the real arm; the ORDER here only builds the same
		// end state: the row @T2 + the op queued), then the outbox op carries
		// the same full-state payload with base = the local truth's own
		// moment.
		localTruth := func(id, content string) {
			t.Helper()
			row := element(id, "canvas", content, t2)
			row["user_id"] = uid
			if _, err := mirror.ApplyDeltaPage(ctx, "canvas", t2, store.DeltaPage{
				Upserts: map[string][]map[string]any{"canvas_elements": {row}},
			}, false); err != nil {
				t.Fatalf("the local truth's mirror apply %s: %v", id, err)
			}
			if err := mirror.EnqueueCoalesced(ctx, store.OutboxOp{
				Op: "POST", Entity: "canvas_element.sync", EntityID: id,
				Payload:       mustJSON(t, map[string]any{"elements": []any{row}}),
				BaseUpdatedAt: t2,
			}); err != nil {
				t.Fatalf("enqueue %s: %v", id, err)
			}
		}
		localTruth(keptID, "M17 w4 kept local truth")
		localTruth(lostID, "M17 w4 lost local truth")

		// The other client's two edits, BOTH while the local truths sit queued:
		// keptID's is OLDER than the local base (T1 < T2 — the keep-local
		// arm), lostID's is NEWER (T3 > T2 — the LWW-verdict arm).
		syncCanvas(w, element(keptID, "canvas", "M17 w4 older server edit", t1))
		syncCanvas(w, element(lostID, "canvas", "M17 w4 newer server edit", t3))

		// The pull walks both arms: keptID's served row is SKIPPED (the queued
		// op owns the newer local truth), lostID's served row CONVERGES the
		// mirror (the local edit lost LWW — the moot op drops in the same
		// apply, the row named ChangedOnServer).
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("conflict pull errors: %v", errs)
		}
		var skippedDirty, changed int
		for _, p := range pulls {
			if p.Scope == "canvas" {
				skippedDirty += p.SkippedDirty
				changed += len(p.ChangedOnServer)
			}
		}
		if skippedDirty != 1 || changed != 1 {
			t.Fatalf("the two arms must each fire exactly once (skipped=%d changed=%d): %+v", skippedDirty, changed, pulls)
		}
		// The mirror already holds the verdicts: the kept truth stands, the
		// lost truth gave way to the server's newer row.
		gotKept, ok := mirrorCanvas(mirror, keptID)
		if !ok || gotKept["content"] != "M17 w4 kept local truth" || gotKept["updated_at"] != t2 {
			t.Fatalf("the kept truth must stand: %+v", gotKept)
		}
		gotLost, ok := mirrorCanvas(mirror, lostID)
		if !ok || gotLost["content"] != "M17 w4 newer server edit" || gotLost["updated_at"] != t3 {
			t.Fatalf("the LWW loser must hold the server's newer truth: %+v", gotLost)
		}

		// The moot op already dropped: ONLY the kept truth's op drains, and the
		// server's LWW ACCEPTS it (T2 > T1).
		drain, err := e.Drain(ctx)
		if err != nil || drain.Done != 1 {
			t.Fatalf("the kept-truth op must drain alone: %+v (err %v)", drain, err)
		}
		ops, err := mirror.ListOutbox(ctx)
		if err != nil || len(ops) != 0 {
			t.Fatalf("the queue must be empty (the kept op drained, the moot op dropped): %d ops (err %v)", len(ops), err)
		}

		// The server's truth read back through the real API (§14.3): the full
		// board holds the kept truth + the newer server edit — the mirror's
		// verdict is the server's own.
		full, err := w.Request(ctx, http.MethodGet, "/api/canvas/full?board=canvas", nil)
		if err != nil || full.Status != 200 {
			t.Fatalf("the server's full board read: %v (status %d)", err, full.Status)
		}
		var board struct {
			Elements []struct {
				ID      string `json:"id"`
				Content string `json:"content"`
			} `json:"elements"`
		}
		if err := json.Unmarshal(full.Body, &board); err != nil {
			t.Fatalf("full board decode: %v", err)
		}
		contents := map[string]string{}
		for _, el := range board.Elements {
			contents[el.ID] = el.Content
		}
		if contents[keptID] != "M17 w4 kept local truth" || contents[lostID] != "M17 w4 newer server edit" {
			t.Fatalf("the server's own truth must match the mirror's verdict: %+v", contents)
		}
	})

	t.Run("scenario_m17_5_omission_never_wipes", func(t *testing.T) {
		fault.release()
		w := secondClient()
		canvasID, notebookID := createCanvasWorld(w, 5)
		// Clear the client-side 5-second overlap window BEFORE the first pull so
		// the quiet-pull verdict is deterministic (the M13/M16 scenario lesson).
		time.Sleep(5500 * time.Millisecond)

		e, mirror := newEngine()
		pulls, errs := e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("first pull errors: %v", errs)
		}
		_ = pulls
		if n, _ := mirror.CountRows(ctx, "canvas_elements"); n < 2 {
			t.Fatalf("the first pull must land the world: %d rows", n)
		}

		// Nothing moves: the second pull applies zero canvas rows and the
		// mirrored set stands (an absent collection = no change).
		pulls, errs = e.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("quiet pull errors: %v", errs)
		}
		for _, p := range pulls {
			if p.Scope == "canvas" && p.Upserted != 0 {
				t.Fatalf("a quiet canvas pull must apply zero rows: %+v", p)
			}
		}
		if n, _ := mirror.CountRows(ctx, "canvas_elements"); n < 2 {
			t.Fatalf("the quiet pull must never wipe the mirrored set: %d rows", n)
		}
		if got, ok := mirrorCanvas(mirror, canvasID); !ok || got["board"] != "canvas" {
			t.Fatalf("the canvas board row must stand: %+v", got)
		}
		if got, ok := mirrorCanvas(mirror, notebookID); !ok || got["board"] != "notebook" {
			t.Fatalf("the notebook board row must stand: %+v", got)
		}
	})
}
