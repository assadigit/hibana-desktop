package sync

// scenarios_s23_test.go — THE §14.3 SCENARIO 2-8 BATTERY FOR THE NOTES AREA
// (spec §15A row S23's exit check: "scenarios 2-8 for notes green"), the
// S20/S21 harness's extension over the VAULT family (the notebook/vault
// lane; the quick-notes half rode S22's own battery):
//
//	scenario 2  offline (server unreachable): create/edit/reorder/trash on
//	            the vault through the REAL Lane B; a REAL store close while
//	            the drain sits mid-send on the queue's head (the row
//	            'inflight'); the boot's RequeueInflight sweep; NOTHING LOST.
//	scenario 3  reconnect → the outbox drains in FIFO order; the counts and
//	            the badges reach zero (SheetStatus + OutboxCards); the
//	            server equals the local truth.
//	scenario 4  duplicate-safety: the connection dies AFTER the server
//	            committed a vault-note create but before the reply — the
//	            replay lands exactly one row (the S05 idempotent belt).
//	scenario 5  same-field conflict: the other client and this one edit the
//	            same note — the pull REBASES the local patch onto the fresh
//	            server row ("changed on server"), the drain settles it LWW.
//	scenario 6  delete vs edit, both directions + Restore-as-new / Discard:
//	            the server purges a locally-edited note → the conflict + the
//	            kept local copy; Restore re-creates it with a fresh id (the
//	            folderId coercion riding); Discard drops it. The local
//	            delete vs the server edit → the delete wins, no conflict.
//	scenario 7  tombstone propagation: another client's purge removes the
//	            mirrored note (the vault_note tombstone — no ghost).
//	scenario 8  THE NOTES AREA'S OWN TRASH/PURGE ROUND (the recurrence
//	            scenario is To-do's own; the notes analog is the tombstone-
//	            sequenced trash lifecycle — SYNC.md §4): the offline trash →
//	            the drain → the server's trash row → another client's purge
//	            while a local restore is QUEUED → the pull's tombstone vs
//	            the both-ops pair → the user's restore WINS (the create
//	            rebirths the note server-side, the restore op 404-drops
//	            honestly — the never-lose-your-idea law, pinned end to end).
//
// Opt-in (boots a Node server + migrations; ~1 min):
// HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC=<hibana-source checkout> — the
// desktop.yml sync-scenarios lane sets both (the shared harness gate).

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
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

func TestS23NotesScenarios(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S23 Notes scenarios: opt-in (the shared scenario-harness gate; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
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

	// newEngine builds a FRESH app (a fresh mirror per call — the S21
	// shape: no scenario ever drains another's leftovers). Scenario 2's
	// restart owns the ONE fixed-path mirror (the file the reopen must find).
	var e *Engine
	var mirror *store.Store
	newEngine := func() (*Engine, *store.Store, *api.Client) {
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		m, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		t.Cleanup(func() { m.Close() })
		en := New(c, m)
		en.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		// The chrome capture stamps the mirror's account identity (the me
		// arm) — MirrorWarm's own gate; every scenario's writes own only on
		// a warm mirror.
		if err := en.RefreshChrome(ctx); err != nil {
			t.Fatalf("the chrome capture: %v", err)
		}
		return en, m, c
	}
	mirrorPath := filepath.Join(t.TempDir(), "restart-mirror.db")
	{
		c, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("api.New: %v", err)
		}
		if err := c.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("fixture login: %v", err)
		}
		m, err := store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		t.Cleanup(func() { m.Close() })
		e = New(c, m)
		e.SetRelogin(func(ctx context.Context) error {
			return c.Login(ctx, st.User, st.Password)
		})
		mirror = m
	}

	if _, errs := e.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := e.RefreshChrome(ctx); err != nil {
		t.Fatalf("chrome refresh: %v", err)
	}

	// secondClient is "another client" (the web): a REAL api.Client talking
	// DIRECTLY to the server — its writes are the server-side truth.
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

	// The vault helpers (the battery's shapes).
	vnLive := func(c *api.Client) map[string]map[string]any {
		t.Helper()
		out := map[string]map[string]any{}
		for _, view := range []string{"", "&view=trash"} {
			resp, err := c.RequestFresh(ctx, http.MethodGet, "/api/vault/notes?limit=500"+view, nil)
			if err != nil || resp.Status != 200 {
				t.Fatalf("live vault list %s: %v %d", view, err, resp.Status)
			}
			var body struct {
				Notes []map[string]any `json:"notes"`
			}
			_ = json.Unmarshal(resp.Body, &body)
			for _, row := range body.Notes {
				id, _ := row["id"].(string)
				out[id] = row
			}
		}
		return out
	}
	vnSecondCreate := func(c *api.Client, id, title, content string) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"id": id, "title": title, "content": content})
		resp, err := c.Request(ctx, http.MethodPost, "/api/vault/notes", raw)
		if err != nil {
			t.Fatalf("second-client create %s: %v", id, err)
		}
		if resp.Status != http.StatusCreated && resp.Status != http.StatusOK {
			t.Fatalf("second-client create %s: %d %s", id, resp.Status, string(resp.Body))
		}
		return id
	}
	vnSecondPatch := func(c *api.Client, id string, fields map[string]any) {
		t.Helper()
		raw, _ := json.Marshal(fields)
		resp, err := c.Request(ctx, http.MethodPatch, "/api/vault/notes/"+id, raw)
		if err != nil {
			t.Fatalf("second-client patch %s: %v", id, err)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client patch %s: %d %s", id, resp.Status, string(resp.Body))
		}
	}
	vnSecondPurge := func(c *api.Client, id string) {
		t.Helper()
		// The trash arm tolerates an already-trashed row (a 404 StatusError
		// here means the row is already in the server's trash — the purge
		// proceeds).
		resp, err := c.Request(ctx, http.MethodDelete, "/api/vault/notes/"+id, nil)
		if err != nil {
			if se, ok := err.(*api.StatusError); !ok || se.Status != 404 {
				t.Fatalf("second-client trash %s: %v", id, err)
			}
		} else if resp.Status >= 300 {
			t.Fatalf("second-client trash %s: %d", id, resp.Status)
		}
		resp, err = c.Request(ctx, http.MethodPost, "/api/vault/notes/"+id+"/purge", nil)
		if err != nil || resp.Status < 200 || resp.Status >= 300 {
			t.Fatalf("second-client purge %s: %v %d", id, err, resp.Status)
		}
	}
	mirrorVN := func(m *store.Store, id string) (title string, starred int, deleted sql.NullString, ok bool) {
		t.Helper()
		err := m.RawQueryRow(ctx, `SELECT title, starred, deleted_at FROM vault_notes WHERE id = ?`,
			[]any{id}, &title, &starred, &deleted)
		return title, starred, deleted, err == nil
	}

	// The fixture note (the localnode's own vault block).
	c0 := secondClient()
	fixID := ""
	for id, row := range vnLive(c0) {
		if row["title"] == "LN vault note 1" {
			fixID = id
		}
	}
	if fixID == "" {
		t.Fatal("the localnode's vault fixture note is missing")
	}

	// The REAL write path (the S18/S20 shape): one Lane B registry over the
	// mirror, driven through the registry's OWN Lookup.
	reg := localapi.New(mirror)
	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED (a warm mirror owns the vault writes)", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}

	// reopened is the store handle the restart leaves open (scenario 2
	// assigns it; scenario 3 continues the same app on it). Its cleanup rides
	// the PARENT test — a subtest-scoped cleanup would close the store before
	// the next scenario runs.
	parentT := t
	var reopened *store.Store

	// =========================================================================
	// SCENARIO 2 — offline + the restart mid-way, on the vault.
	// =========================================================================
	t.Run("scenario2_offline_restart_midway_nothing_lost", func(t *testing.T) {
		fault.release()

		// 1. CREATE a folder (a client id).
		rec := localWrite(http.MethodPost, "/api/vault/folders", `{"name":"S23 sc2 folder"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline folder create: %d %s", rec.Code, rec.Body.String())
		}
		var fbody struct {
			Folder struct {
				ID string `json:"id"`
			} `json:"folder"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &fbody)
		folderID := fbody.Folder.ID

		// 2. CREATE a note in it (a client id).
		rec = localWrite(http.MethodPost, "/api/vault/notes",
			`{"title":"S23 sc2 note","content":"scenario 2 body","folderId":"`+folderID+`","tags":"#sc2"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline note create: %d %s", rec.Code, rec.Body.String())
		}
		var nbody struct {
			Note struct {
				ID string `json:"id"`
			} `json:"note"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &nbody)
		idN := nbody.Note.ID

		// 3. EDIT the new note (the id-window overlay absorbs it into the
		//    create — one op carries the user's final intent).
		rec = localWrite(http.MethodPatch, "/api/vault/notes/"+idN, `{"title":"S23 sc2 note (edited)","starred":true}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline edit: %d %s", rec.Code, rec.Body.String())
		}

		// 4. EDIT the server-known fixture (a real patch op).
		rec = localWrite(http.MethodPatch, "/api/vault/notes/"+fixID, `{"title":"LN vault note 1 (offline edit)","icon":"📌"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline fixture edit: %d %s", rec.Code, rec.Body.String())
		}

		// 5. TRASH + RESTORE the fixture (the both-ops pair rides — the
		//    rebuilt create + the restore op, FIFO-converging).
		rec = localWrite(http.MethodDelete, "/api/vault/notes/"+fixID, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline trash: %d %s", rec.Code, rec.Body.String())
		}
		rec = localWrite(http.MethodPost, "/api/vault/notes/"+fixID+"/restore", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline restore: %d %s", rec.Code, rec.Body.String())
		}

		// 6. REORDER the whole live set (the manual rank restatement).
		var ids []string
		rows, err := mirror.DB().QueryContext(ctx,
			`SELECT id FROM vault_notes WHERE user_id = (SELECT user_id FROM vault_notes WHERE id = ?) AND deleted_at IS NULL ORDER BY sort_order ASC`, fixID)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var id string
			_ = rows.Scan(&id)
			ids = append(ids, id)
		}
		rows.Close()
		if len(ids) < 2 {
			t.Fatalf("the reorder needs the live set, has %d", len(ids))
		}
		rev := []string{}
		for i := len(ids) - 1; i >= 0; i-- {
			rev = append(rev, ids[i])
		}
		revJSON, _ := json.Marshal(map[string]any{"ids": rev})
		rec = localWrite(http.MethodPost, "/api/vault/notes/reorder", string(revJSON))
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline reorder: %d %s", rec.Code, rec.Body.String())
		}

		// The queue: folder.create + note.create (the overlaid title rides
		// it) + the starred residual + fixture.patch + fixture.delete + the
		// both-ops pair (fixture.create rebuilt + fixture.restore) + reorder
		// = 8 ops.
		if n, _ := mirror.OutboxLen(ctx); n != 8 {
			ops, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the offline queue must hold 7 ops, has %d: %+v", n, ops)
		}

		// --- THE RESTART MID-SEND: the fault parks the queue's head (the
		// folder create, no forward — the exact mid-send state), the app
		// DIES (a real store.Close with the row 'inflight').
		fault.scriptHang(http.MethodPost, "/api/vault/folders")
		drained := make(chan struct{})
		go func() {
			_, _ = e.Drain(ctx)
			close(drained)
		}()
		deadline := time.Now().Add(10 * time.Second)
		for {
			inflight, _ := mirror.ListOutbox(ctx, store.OutboxStateInflight)
			if len(inflight) == 1 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("the drain never parked the head op mid-send (inflight rows: %d)", len(inflight))
			}
			time.Sleep(25 * time.Millisecond)
		}
		if err := mirror.Close(); err != nil {
			t.Fatalf("the app's store close: %v", err)
		}

		// --- THE REOPEN: the boot's own sweep (nothing lost, all pending).
		mirror2, err := store.Open(mirrorPath)
		if err != nil {
			t.Fatalf("the app's reopen: %v", err)
		}
		reopened = mirror2
		parentT.Cleanup(func() { mirror2.Close() })
		rowsQ, err := reopened.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("list the reopened outbox: %v", err)
		}
		if len(rowsQ) != 8 {
			t.Fatalf("NOTHING LOST across the restart: the reopened queue must hold all 8 ops, has %d", len(rowsQ))
		}
		for _, row := range rowsQ {
			if row.State != store.OutboxStatePending {
				t.Fatalf("the reopened queue's rows must be pending (the boot swept the inflight head): %+v", row)
			}
		}

		fault.release()
		select {
		case <-drained:
		case <-time.After(15 * time.Second):
			t.Fatal("the killed drain goroutine never unwound after the hang release")
		}

		// --- RECONNECT: the RESTARTED APP drains the whole queue.
		c2, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("restart api.New: %v", err)
		}
		if err := c2.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("restart login: %v", err)
		}
		e2 := New(c2, mirror2)
		e2.SetRelogin(func(ctx context.Context) error {
			return c2.Login(ctx, st.User, st.Password)
		})
		res, err := e2.Drain(ctx)
		if err != nil {
			t.Fatalf("the reconnect drain: %v", err)
		}
		if res.Done != 8 || res.Held != 0 || res.Dead != 0 {
			t.Fatalf("the whole queue must drain in FIFO order after the restart, got %+v", res)
		}
		if n, _ := mirror2.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty, has %d", n)
		}

		// --- THE SERVER STATE READ BACK = THE FINAL TRUTH -----------------
		live := vnLive(c2)
		row, ok := live[idN]
		if !ok {
			t.Fatalf("the created note must exist server-side")
		}
		if row["title"] != "S23 sc2 note (edited)" || row["tags"] != "sc2" || row["folder_id"] != folderID {
			t.Fatalf("the created note's server truth: %+v", row)
		}
		if row["starred"] != float64(1) {
			t.Fatalf("the starred residual must land: %+v", row)
		}
		n := 0
		for _, r := range live {
			if r["title"] == "S23 sc2 note (edited)" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicate-safety across the restart: %d rows (want 1)", n)
		}
		if frow, ok := live[fixID]; !ok || frow["deleted_at"] != nil || frow["title"] != "LN vault note 1 (offline edit)" {
			t.Fatalf("the fixture's server truth (restored + edited): %+v", frow)
		}
		// The badge model reaches zero.
		status, err := e2.SheetStatus(ctx)
		if err != nil {
			t.Fatalf("SheetStatus: %v", err)
		}
		if len(status.PendingOps) != 0 || len(status.DeadOps) != 0 || len(status.Conflicts) != 0 {
			t.Fatalf("the sheet's queue must be clean: %+v", status)
		}
		snap, err := e2.OutboxCards(ctx)
		if err != nil {
			t.Fatalf("OutboxCards: %v", err)
		}
		if snap.Waiting != 0 || snap.Failed != 0 || len(snap.Cards) != 0 {
			t.Fatalf("the per-card badges must reach zero: %+v", snap)
		}
	})

	// =========================================================================
	// SCENARIO 3 — the reconnect drains in order; the server equals the
	// local truth; the counts and badges reach zero.
	// =========================================================================
	t.Run("scenario3_reconnect_drain_server_equals_local", func(t *testing.T) {
		fault.release()

		// The same app's next offline stretch (the reopened store): a create
		// + an autosave edit + a trash round on a fresh note.
		reg2 := localapi.New(reopened)
		lw := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h, ok := reg2.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(rec, req)
			return rec
		}
		rec := lw(http.MethodPost, "/api/vault/notes", `{"title":"S23 sc3 note","content":"scenario 3 body"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline create: %d %s", rec.Code, rec.Body.String())
		}
		var nb struct {
			Note struct {
				ID string `json:"id"`
			} `json:"note"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &nb)
		id3 := nb.Note.ID
		lw(http.MethodPatch, "/api/vault/notes/"+id3, `{"content":"scenario 3 body (autosaved)","starred":true}`)
		lw(http.MethodDelete, "/api/vault/notes/"+id3, "")
		lw(http.MethodPost, "/api/vault/notes/"+id3+"/restore", "")
		// The queue after the round: the delete's cancel-out mooted the
		// create family (create + the starred residual), so the restore's
		// BOTH-OPS belt re-enqueues it — create (the autosaved content rides
		// the row) + the starred residual + the restore = 3 ops.
		if n, _ := reopened.OutboxLen(ctx); n != 3 {
			ops, _ := reopened.ListOutbox(ctx)
			t.Fatalf("the offline queue must hold 3 ops, has %d: %+v", n, ops)
		}
		// The mirror's truth mid-offline: the note is live + starred.
		if _, starred, deleted, ok := mirrorVN(reopened, id3); !ok || starred != 1 || deleted.Valid {
			t.Fatalf("the offline mirror truth: starred=%d deleted=%v ok=%v", starred, deleted.Valid, ok)
		}

		// RECONNECT + drain.
		c2, err := api.New(proxy.URL)
		if err != nil {
			t.Fatalf("reconnect api.New: %v", err)
		}
		if err := c2.Login(ctx, st.User, st.Password); err != nil {
			t.Fatalf("reconnect login: %v", err)
		}
		e2 := New(c2, reopened)
		e2.SetRelogin(func(ctx context.Context) error {
			return c2.Login(ctx, st.User, st.Password)
		})
		res, err := e2.Drain(ctx)
		if err != nil {
			t.Fatalf("the reconnect drain: %v", err)
		}
		// The rebuilt create + the starred residual land; the restore op
		// 404-drops HONESTLY (the reborn note is live server-side — the
		// belt's own semantics, surfaced in the round's message).
		if res.Done != 2 || res.Dropped != 1 {
			t.Fatalf("the reconnect drain: %+v", res)
		}
		if n, _ := reopened.OutboxLen(ctx); n != 0 {
			t.Fatalf("the queue must be empty, has %d", n)
		}
		// THE SERVER EQUALS THE LOCAL TRUTH (the §14.3 rule, field by field).
		if _, err := e2.PullAll(ctx); len(err) != 0 {
			t.Fatalf("the post-drain pull: %v", err)
		}
		live := vnLive(c2)
		lrow, ok := live[id3]
		if !ok {
			t.Fatalf("the scenario-3 note must be live server-side")
		}
		if lrow["starred"] != float64(1) || lrow["deleted_at"] != nil {
			t.Fatalf("the server truth (the card): %+v", lrow)
		}
		// The content rides the full-note read (the cards carry excerpts).
		fresp, ferr := c2.RequestFresh(ctx, http.MethodGet, "/api/vault/notes/"+id3, nil)
		if ferr != nil || fresp.Status != 200 {
			t.Fatalf("the full note read: %v %d", ferr, fresp.Status)
		}
		var fbody struct {
			Note map[string]any `json:"note"`
		}
		_ = json.Unmarshal(fresp.Body, &fbody)
		if fbody.Note["content"] != "scenario 3 body (autosaved)" {
			t.Fatalf("the server truth (the full note): %+v", fbody.Note)
		}
		mTitle, mStarred, mDeleted, _ := mirrorVN(reopened, id3)
		if mTitle != lrow["title"] || mStarred != 1 || mDeleted.Valid {
			t.Fatalf("the mirror must equal the server: %+v vs %s/%d/%v", lrow, mTitle, mStarred, mDeleted.Valid)
		}
		// The badges reach zero.
		status, _ := e2.SheetStatus(ctx)
		snap, _ := e2.OutboxCards(ctx)
		if len(status.PendingOps) != 0 || snap.Waiting != 0 {
			t.Fatalf("the badges must reach zero: %+v %+v", status, snap)
		}
	})

	// =========================================================================
	// SCENARIO 4 — duplicate-safety: kill AFTER the server committed.
	// =========================================================================
	t.Run("scenario4_duplicate_safety_kill_after_commit", func(t *testing.T) {
		fault.release()
		e4, m4, _ := newEngine()
		// The honest precondition: the app synced once (the watermark is set).
		if _, errs := e4.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		reg4 := localapi.New(m4)
		lw4 := func(method, target, body string) *httptest.ResponseRecorder {
			t.Helper()
			var rdr io.Reader
			if body != "" {
				rdr = strings.NewReader(body)
			}
			req := httptest.NewRequest(method, target, rdr)
			req.Header.Set("Content-Type", "application/json")
			r := httptest.NewRecorder()
			h, ok := reg4.Lookup(req)
			if !ok {
				t.Fatalf("local %s %s: NOT OWNED", method, target)
			}
			h.ServeHTTP(r, req)
			return r
		}
		rec := lw4(http.MethodPost, "/api/vault/notes", `{"title":"S23 sc4 note","content":"scenario 4 body"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the offline create: %d %s", rec.Code, rec.Body.String())
		}
		var nb struct {
			Note struct {
				ID string `json:"id"`
			} `json:"note"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &nb)
		id4 := nb.Note.ID

		// The connection dies AFTER the server committed the create but
		// BEFORE the reply — the op stays queued (unknown outcome). The
		// forwarded counter is cumulative across the battery (the shared
		// proxy), so the assertion rides the DELTA.
		baseline := fault.forwardedCount(http.MethodPost, "/api/vault/notes")
		fault.scriptKillAfterCommit(http.MethodPost, "/api/vault/notes", 1)
		res, err := e4.Drain(ctx)
		if err != nil {
			t.Fatalf("the killed drain: %v", err)
		}
		if res.Held != 1 {
			t.Fatalf("the killed create must be held (unknown outcome), got %+v", res)
		}
		if n := fault.forwardedCount(http.MethodPost, "/api/vault/notes"); n != baseline+1 {
			t.Fatalf("exactly one forwarded create (baseline %d), saw %d", baseline, n)
		}
		// The replay: the idempotent belt lands 200 SAME semantics — the
		// queue empties, exactly one row survives.
		fault.release()
		res, err = e4.Drain(ctx)
		if err != nil {
			t.Fatalf("the replay drain: %v", err)
		}
		if res.Done < 1 || res.Held != 0 {
			t.Fatalf("the replay must land the held op: %+v", res)
		}
		c4 := secondClient()
		if row, ok := vnLive(c4)[id4]; !ok || row["title"] != "S23 sc4 note" {
			t.Fatalf("the committed row must exist server-side: %+v", row)
		}
		live := vnLive(c4)
		n := 0
		for _, row := range live {
			if row["title"] == "S23 sc4 note" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("duplicate-safety: %d rows titled the scenario-4 note (want 1)", n)
		}
		if nn, _ := m4.OutboxLen(ctx); nn != 0 {
			t.Fatalf("the queue must be empty after the replay, has %d", nn)
		}
		// (cleanup: trash + purge the scenario-4 note server-side)
		vnSecondPurge(c4, id4)
	})

	// =========================================================================
	// SCENARIO 5 — the same-field conflict: the rebase + the LWW settle.
	// =========================================================================
	t.Run("scenario5_same_field_conflict_rebase_lww", func(t *testing.T) {
		fault.release()
		e5, m5, _ := newEngine()
		if _, errs := e5.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		// The other client creates the shared note.
		c5 := secondClient()
		id5 := vnSecondCreate(c5, "55555555-5555-4555-8555-555555555505", "S23 sc5 shared note", "shared body")

		// The local app pulls it, then edits the SAME field offline.
		if _, errs := e5.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull: %v", errs)
		}
		reg5 := localapi.New(m5)
		req := httptest.NewRequest(http.MethodPatch, "/api/vault/notes/"+id5, strings.NewReader(`{"title":"S23 sc5 LOCAL edit","content":"local body"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if h, ok := reg5.Lookup(req); !ok {
			t.Fatal("the offline patch must be owned")
		} else {
			h.ServeHTTP(rec, req)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline patch: %d %s", rec.Code, rec.Body.String())
		}
		// The other client edits the same field + another.
		vnSecondPatch(c5, id5, map[string]any{"title": "S23 sc5 SERVER edit", "icon": "🧩"})

		// The pull: the locally-dirty note is flagged "changed on server" and
		// the local patch is REBASED onto the fresh server row.
		pull, errs := e5.PullAll(ctx)
		if len(errs) != 0 {
			t.Fatalf("the conflict pull: %v", errs)
		}
		flagged := false
		for _, p := range pull {
			for _, c := range p.ChangedOnServer {
				if strings.Contains(c, id5) {
					flagged = true
				}
			}
		}
		if !flagged {
			t.Fatalf("the locally-dirty note must be flagged changed-on-server: %+v", pull)
		}
		// The drain settles it LWW: the local edit wins its fields, the
		// server's other fields survive.
		res, err := e5.Drain(ctx)
		if err != nil || res.Done != 1 {
			t.Fatalf("the settle drain: %v %+v", err, res)
		}
		if row, ok := vnLive(c5)[id5]; !ok || row["title"] != "S23 sc5 LOCAL edit" || row["icon"] != "🧩" {
			t.Fatalf("the LWW settle: %+v", row)
		}
		// (cleanup)
		vnSecondPurge(c5, id5)
	})

	// =========================================================================
	// SCENARIO 6 — delete vs edit, both directions + Restore-as-new/Discard.
	// =========================================================================
	t.Run("scenario6_delete_vs_edit_both_directions", func(t *testing.T) {
		fault.release()
		e6, m6, _ := newEngine()
		if _, errs := e6.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		c6 := secondClient()
		reg6 := localapi.New(m6)
		localPatch := func(id, body string) {
			t.Helper()
			req := httptest.NewRequest(http.MethodPatch, "/api/vault/notes/"+id, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			if h, ok := reg6.Lookup(req); !ok {
				t.Fatalf("the offline patch on %s must be owned", id)
			} else {
				h.ServeHTTP(rec, req)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("the offline patch on %s: %d %s", id, rec.Code, rec.Body.String())
			}
		}
		localDelete := func(id string) {
			t.Helper()
			req := httptest.NewRequest(http.MethodDelete, "/api/vault/notes/"+id, nil)
			rec := httptest.NewRecorder()
			if h, ok := reg6.Lookup(req); !ok {
				t.Fatalf("the offline delete on %s must be owned", id)
			} else {
				h.ServeHTTP(rec, req)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("the offline delete on %s: %d %s", id, rec.Code, rec.Body.String())
			}
		}

		// (a) The server hard-deletes a LOCALLY-EDITED note → the conflict.
		// The note rides in a folder so the Restore-as-new coercion (the
		// row's folder_id → the create schema's folderId) is pinned too.
		fraw, _ := json.Marshal(map[string]any{"name": "S23 sc6 folder"})
		fresp, ferr := c6.Request(ctx, http.MethodPost, "/api/vault/folders", fraw)
		if ferr != nil || fresp.Status != http.StatusCreated {
			t.Fatalf("the second-client folder create: %v %d", ferr, fresp.Status)
		}
		var fbody struct {
			Folder struct {
				ID string `json:"id"`
			} `json:"folder"`
		}
		_ = json.Unmarshal(fresp.Body, &fbody)
		sc6Folder := fbody.Folder.ID
		idA := vnSecondCreate(c6, "55555555-5555-4555-8555-555555555506", "S23 sc6 conflicted note", "conflict body")
		vnSecondPatch(c6, idA, map[string]any{"folderId": sc6Folder})
		if _, errs := e6.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull: %v", errs)
		}
		localPatch(idA, `{"title":"S23 sc6 MY local edit"}`)
		vnSecondPurge(c6, idA) // the other client trashes + purges it
		if _, errs := e6.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the tombstone pull: %v", errs)
		}
		conflicts, err := m6.ListConflicts(ctx)
		if err != nil {
			t.Fatalf("ListConflicts: %v", err)
		}
		var conflictID int64
		found := false
		for _, c := range conflicts {
			if c.Entity == "vault_note" && c.EntityID == idA && c.ResolvedAt == nil {
				conflictID, found = c.ID, true
			}
		}
		if !found {
			t.Fatalf("the purged-while-edited note must be a standing conflict: %+v", conflicts)
		}
		// RESTORE-AS-NEW: a fresh id re-creates it (the local edit's truth,
		// never the stale row — and the folderId coercion rides when set).
		newID, err := e6.RestoreConflictAction(ctx, conflictID)
		if err != nil {
			t.Fatalf("Restore-as-new: %v", err)
		}
		if newID == "" || newID == idA {
			t.Fatalf("Restore-as-new must mint a fresh id: %q", newID)
		}
		res, err := e6.Drain(ctx)
		if err != nil || res.Done < 1 {
			t.Fatalf("the restore drain: %v %+v", err, res)
		}
		if row, ok := vnLive(c6)[newID]; !ok || row["title"] != "S23 sc6 MY local edit" || row["folder_id"] != sc6Folder {
			t.Fatalf("the restored-as-new row (the local edit's truth + the folderId coercion): %+v", row)
		}

		// (b) The server hard-deletes a locally-edited note again → DISCARD.
		idB := vnSecondCreate(c6, "55555555-5555-4555-8555-55555555550b", "S23 sc6 discard note", "discard body")
		if _, errs := e6.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull (b): %v", errs)
		}
		localPatch(idB, `{"title":"S23 sc6 discard edit"}`)
		vnSecondPurge(c6, idB)
		if _, err := e6.PullAll(ctx); err != nil {
			t.Fatalf("the tombstone pull (b): %v", err)
		}
		conflicts, _ = m6.ListConflicts(ctx)
		found = false
		for _, c := range conflicts {
			if c.Entity == "vault_note" && c.EntityID == idB && c.ResolvedAt == nil {
				conflictID, found = c.ID, true
			}
		}
		if !found {
			t.Fatalf("the second conflict must stand: %+v", conflicts)
		}
		if err := e6.DiscardConflictAction(ctx, conflictID); err != nil {
			t.Fatalf("Discard: %v", err)
		}
		if _, _, _, ok := mirrorVN(m6, idB); ok {
			t.Fatal("Discard must remove the local copy")
		}
		if nn, _ := m6.OutboxLen(ctx); nn != 0 {
			t.Fatalf("Discard must drop the moot ops, has %d", nn)
		}

		// (c) The LOCAL delete vs the server edit → the delete wins, no
		// conflict (the trash is visible state; the pull keeps the trashed
		// row and the drain's delete lands on top).
		idC := vnSecondCreate(c6, "55555555-5555-4555-8555-55555555550c", "S23 sc6 local-delete note", "body c")
		if _, errs := e6.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull (c): %v", errs)
		}
		localDelete(idC)
		vnSecondPatch(c6, idC, map[string]any{"title": "S23 sc6 server edit on a locally-trashed note"})
		if _, err := e6.PullAll(ctx); err != nil {
			t.Fatalf("the pull (c): %v", err)
		}
		conflicts, _ = m6.ListConflicts(ctx)
		for _, c := range conflicts {
			if c.Entity == "vault_note" && c.EntityID == idC && c.ResolvedAt == nil {
				t.Fatalf("the local delete must not conflict: %+v", c)
			}
		}
		res, err = e6.Drain(ctx)
		if err != nil || res.Done < 1 {
			t.Fatalf("the delete drain (c): %v %+v", err, res)
		}
		if row, ok := vnLive(c6)[idC]; !ok || row["deleted_at"] == nil {
			t.Fatalf("the local delete must win: %+v", row)
		}
		// (cleanup: purge the trash rows + the restored-as-new note)
		vnSecondPurge(c6, idC)
		vnSecondPurge(c6, newID)
	})

	// =========================================================================
	// SCENARIO 7 — tombstone propagation: another client's purge removes the
	// mirrored note (no ghost).
	// =========================================================================
	t.Run("scenario7_tombstone_propagation", func(t *testing.T) {
		fault.release()
		e7, m7, _ := newEngine()
		if _, errs := e7.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		c7 := secondClient()
		id7 := vnSecondCreate(c7, "55555555-5555-4555-8555-555555555507", "S23 sc7 propagated note", "propagation body")
		if _, errs := e7.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull: %v", errs)
		}
		if _, _, _, ok := mirrorVN(m7, id7); !ok {
			t.Fatal("the shared note must be mirrored before the purge")
		}
		// The other client trashes + purges it; the pull's tombstone removes
		// the mirrored row (the vault_note tombstone — SYNC.md §4).
		vnSecondPurge(c7, id7)
		if _, err := e7.PullAll(ctx); err != nil {
			t.Fatalf("the tombstone pull: %v", err)
		}
		if _, _, _, ok := mirrorVN(m7, id7); ok {
			t.Fatal("the purged note must be REMOVED from the mirror (no ghost)")
		}
		if nn, _ := m7.OutboxLen(ctx); nn != 0 {
			t.Fatalf("no ops should be queued, has %d", nn)
		}
	})

	// =========================================================================
	// SCENARIO 8 — THE NOTES AREA'S OWN TRASH/PURGE ROUND (the tombstone-
	// sequenced trash lifecycle; the recurrence scenario is To-do's own).
	// =========================================================================
	t.Run("scenario8_trash_purge_round_the_queued_restore_wins", func(t *testing.T) {
		fault.release()
		e8, m8, _ := newEngine()
		if _, errs := e8.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("seed pull: %v", errs)
		}
		c8 := secondClient()
		reg8 := localapi.New(m8)

		// The shared note, mirrored.
		id8 := vnSecondCreate(c8, "55555555-5555-4555-8555-555555555508", "S23 sc8 trash-round note", "trash round body")
		if _, errs := e8.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the shared pull: %v", errs)
		}

		// OFFLINE: the local trash (a real delete op — the note is
		// server-known) + the local restore (the both-ops pair).
		del := httptest.NewRequest(http.MethodDelete, "/api/vault/notes/"+id8, nil)
		rec := httptest.NewRecorder()
		if h, ok := reg8.Lookup(del); !ok {
			t.Fatal("the offline trash must be owned")
		} else {
			h.ServeHTTP(rec, del)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline trash: %d %s", rec.Code, rec.Body.String())
		}
		rstr := httptest.NewRequest(http.MethodPost, "/api/vault/notes/"+id8+"/restore", nil)
		rec = httptest.NewRecorder()
		if h, ok := reg8.Lookup(rstr); !ok {
			t.Fatal("the offline restore must be owned")
		} else {
			h.ServeHTTP(rec, rstr)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("the offline restore: %d %s", rec.Code, rec.Body.String())
		}
		// The queue: the delete + the both-ops pair (the rebuilt create +
		// the restore op) = 3 ops.
		if n, _ := m8.OutboxLen(ctx); n != 3 {
			ops, _ := m8.ListOutbox(ctx)
			t.Fatalf("the queued trash round: %d ops: %+v", n, ops)
		}

		// WHILE OFFLINE, the other client trashes + purges the note (the
		// server's truth: the row is GONE, the tombstone written).
		vnSecondPurge(c8, id8)

		// RECONNECT: the pull applies the purge's tombstone (the row leaves
		// the mirror), the queued ops survive (the restore is the user's
		// intent — the never-lose-your-idea law), and the drain CONVERGES:
		// the rebuilt create REBIRTHS the note server-side, the stale delete
		// + restore ops 404-drop honestly.
		if _, err := e8.PullAll(ctx); err != nil {
			t.Fatalf("the tombstone pull: %v", err)
		}
		res, err := e8.Drain(ctx)
		if err != nil {
			t.Fatalf("the converge drain: %v", err)
		}
		if res.Done < 1 {
			t.Fatalf("the rebuilt create must land: %+v", res)
		}
		// The rebirth: the note lives server-side under its OWN id (the
		// user's copy won), and the pull re-serves it into the mirror.
		if _, err := e8.PullAll(ctx); err != nil {
			t.Fatalf("the post-drain pull: %v", err)
		}
		title, starred, deleted, ok := mirrorVN(m8, id8)
		if !ok || title != "S23 sc8 trash-round note" || deleted.Valid || starred != 0 {
			t.Fatalf("the reborn mirror row (live, the user's copy): ok=%v %q/%d/%v", ok, title, starred, deleted.Valid)
		}
		if row, live := vnLive(c8)[id8]; !live || row["deleted_at"] != nil {
			t.Fatalf("the reborn server row: %+v", row)
		}
		if nn, _ := m8.OutboxLen(ctx); nn != 0 {
			t.Fatalf("the queue must be empty after the round, has %d", nn)
		}
		// (cleanup)
		vnSecondPurge(c8, id8)
	})
}
