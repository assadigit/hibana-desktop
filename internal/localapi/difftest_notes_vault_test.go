package localapi

// difftest_notes_vault_test.go — THE S23 DIFFERENTIAL VAULT BATTERY (spec
// §14.3 + §15A row S23's exit check): the notebook/vault reads + writes flow
// through the REAL Lane B (the router → the handlers → the write cores + the
// mirror apply + the outbox enqueue in ONE transaction), the outbox drains
// against the REAL server at SYNC_REF, and THE SERVER STATE READ BACK
// THROUGH THE REAL API IS THE ASSERTION (the §14.3 rule).
//
// The battery's arms:
//
//      the reads              the bootstrap deep-equal (the tree + the note
//                             index + the tag index + the smart counts), the
//                             card list deep-equal across the views (all/trash/
//                             folder/starred/unfiled), the q + tag filters, the
//                             four sorts, the limit clamps, the full note read,
//                             the export.md bytes + headers + slug, the 404s;
//      the lifecycle          the note create (incl. the idempotent replay +
//                             the foreign 409 + the folder guard), the patch
//                             (every field + the nulls-clear arms + the icon
//                             sanitizer), the duplicate (the starred residual),
//      the trash family       the reorder (the reversed walk + the strays +
//                             the moved count), the soft-delete/restore (the
//                             both-ops restore's moot-family corner), the purge
//                             (the hard delete + the tombstone);
//      the folders           the folder create (the replay + the parent
//                             guards), the patch (the rename + the move + the
//                             cycle rejections + the icon), the delete (the
//                             subtree unfile + the queued-op sweep);
//      the imports            sparks → vault + quick notes → vault (the
//                             copy-never-move semantics + the find-or-create
//                             folder + the dedupe idempotence);
//      the 400 arms          every zod grammar's failure, live vs local;
//      the cold mirror       a cold store falls through to the live server.
//
// Gate: the shared S13 harness gate (HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/store"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
)

func TestS23DifferentialNotesVault(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	up, _, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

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
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	localWrite := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}
	mustLocal := func(t *testing.T, method, target, body string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		rec := localWrite(method, target, body)
		if rec.Code != wantStatus {
			t.Fatalf("local %s %s: %d %s (want %d)", method, target, rec.Code, rec.Body.String(), wantStatus)
		}
		return rec
	}
	dec := func(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode %s: %v", rec.Body.String(), err)
		}
		return m
	}
	drainAll := func(t *testing.T) {
		t.Helper()
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("drain: %v", err)
		}
		if res.Done == 0 && (res.Held != 0 || res.Dead != 0 || res.Dropped != 0 || res.RateHit) {
			t.Fatalf("drain verdict: %+v", res)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			rows, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the outbox must be empty after the drain, has %d: %+v", n, rows)
		}
	}
	liveJSON := func(t *testing.T, method, path string, body []byte) (int, map[string]any) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				var m map[string]any
				_ = json.Unmarshal([]byte(se.Body), &m)
				return se.Status, m
			}
			t.Fatalf("live %s %s: %v", method, path, err)
		}
		var m map[string]any
		_ = json.Unmarshal(resp.Body, &m)
		return resp.Status, m
	}
	// assertJSON compares a local response against the LIVE body deep-equal
	// (arrays ordered — the list carries an ORDER BY contract).
	assertJSON := func(name, path string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, http.MethodGet, path, nil)
		if err != nil || resp.Status != 200 {
			t.Fatalf("[%s] live GET %s: %v %d", name, path, err, resp.Status)
		}
		loc := localWrite(http.MethodGet, path, "")
		if loc.Code != 200 {
			t.Fatalf("[%s] local GET %s: %d %s", name, path, loc.Code, loc.Body.String())
		}
		if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
			t.Fatalf("[%s] content-type: %q", name, lct)
		}
		if normalizeETag(loc.Header().Get("ETag")) != "weak" {
			t.Fatalf("[%s] the JSON arm must carry the weak validator (the etag()-wrapped route)", name)
		}
		var sv, lv any
		_ = json.Unmarshal(resp.Body, &sv)
		_ = json.Unmarshal(loc.Body.Bytes(), &lv)
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("[%s] JSON divergence at %s\n  server: %.600s\n  local : %.600s", name, d, clip(resp.Body), clip(loc.Body.Bytes()))
		}
	}
	// assertErr compares a local error arm against the live one (status + body).
	assertErr := func(name, method, path, body string) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, []byte(body))
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				loc := localWrite(method, path, body)
				if loc.Code != se.Status || loc.Body.String() != string(se.Body) {
					t.Errorf("[%s] local %d %s vs live %d %s", name, loc.Code, loc.Body.String(), se.Status, se.Body)
				}
				return
			}
			t.Fatalf("[%s] live %s %s: %v", name, method, path, err)
		}
		loc := localWrite(method, path, body)
		if loc.Code != resp.Status || loc.Body.String() != string(resp.Body) {
			t.Errorf("[%s] local %d %s vs live %d %s", name, loc.Code, loc.Body.String(), resp.Status, resp.Body)
		}
	}

	// The fixture rows (fixtures.mjs's own vault block), read live.
	folderID := ""
	liveNoteID := ""
	trashedNoteID := ""
	{
		code, boot := liveJSON(t, http.MethodGet, "/api/vault/bootstrap", nil)
		if code != 200 {
			t.Fatalf("live bootstrap: %d", code)
		}
		for _, f := range boot["folders"].([]any) {
			row, _ := f.(map[string]any)
			if row["name"] == "LN Vault Folder" {
				folderID, _ = row["id"].(string)
			}
		}
		code, list := liveJSON(t, http.MethodGet, "/api/vault/notes?limit=500", nil)
		if code != 200 {
			t.Fatalf("live list: %d", code)
		}
		for _, n := range list["notes"].([]any) {
			row, _ := n.(map[string]any)
			if row["title"] == "LN vault note 1" {
				liveNoteID, _ = row["id"].(string)
			}
		}
		code, trash := liveJSON(t, http.MethodGet, "/api/vault/notes?view=trash", nil)
		if code != 200 {
			t.Fatalf("live trash: %d", code)
		}
		for _, n := range trash["notes"].([]any) {
			row, _ := n.(map[string]any)
			if row["title"] == "LN vault note 2 (trashed)" {
				trashedNoteID, _ = row["id"].(string)
			}
		}
		if folderID == "" || liveNoteID == "" || trashedNoteID == "" {
			t.Fatalf("the localnode's vault fixtures are missing (folder=%q live=%q trash=%q)", folderID, liveNoteID, trashedNoteID)
		}
	}

	// =====================================================================
	// THE READS
	// =====================================================================
	t.Run("reads_bootstrap_list_note_export", func(t *testing.T) {
		assertJSON("the bootstrap (the tree + index + tags + counts)", "/api/vault/bootstrap")
		assertJSON("the card list (default: live, updated DESC)", "/api/vault/notes")
		assertJSON("the card list (trash view)", "/api/vault/notes?view=trash")
		assertJSON("the card list (folder view)", "/api/vault/notes?view=folder&folder="+folderID)
		assertJSON("the card list (the Unfiled pseudo-folder)", "/api/vault/notes?view=folder&folder=none")
		assertJSON("the card list (starred view)", "/api/vault/notes?view=starred")
		assertJSON("the card list (q search: the title)", "/api/vault/notes?q=vault+note+1")
		assertJSON("the card list (q search: the body)", "/api/vault/notes?q=fixture+vault+note+body")
		assertJSON("the card list (q search: LIKE wildcards escaped)", "/api/vault/notes?q=%25")
		assertJSON("the card list (tag filter: the manual pill)", "/api/vault/notes?tag=ln")
		assertJSON("the card list (tag filter: the # prefix strips)", "/api/vault/notes?tag=%23ln")
		assertJSON("the card list (sort=created)", "/api/vault/notes?sort=created")
		assertJSON("the card list (sort=title)", "/api/vault/notes?sort=title")
		assertJSON("the card list (sort=manual)", "/api/vault/notes?sort=manual")
		assertJSON("the card list (limit clamp: 1)", "/api/vault/notes?limit=1")
		assertJSON("the card list (limit clamp: 0 → the default)", "/api/vault/notes?limit=0")
		assertJSON("the card list (limit clamp: NaN → the default)", "/api/vault/notes?limit=abc")
		assertJSON("the card list (limit clamp: 999 → 500)", "/api/vault/notes?limit=999")
		assertJSON("the full note (the live fixture)", "/api/vault/notes/"+liveNoteID)
		assertJSON("the full note (the trashed fixture — the editor's trash view)", "/api/vault/notes/"+trashedNoteID)

		assertErr("the unknown note 404 (the full read)", http.MethodGet, "/api/vault/notes/11111111-1111-4111-8111-111111111111", "")

		// export.md — the bytes + the headers (a Lane B generation).
		exportArm := func(name, id, wantSlug string) {
			t.Helper()
			resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/vault/notes/"+id+"/export.md", nil)
			if err != nil || resp.Status != 200 {
				t.Fatalf("[%s] live export: %v %d", name, err, resp.Status)
			}
			loc := localWrite(http.MethodGet, "/api/vault/notes/"+id+"/export.md", "")
			if loc.Code != 200 {
				t.Fatalf("[%s] local export: %d %s", name, loc.Code, loc.Body.String())
			}
			if ct := loc.Header().Get("Content-Type"); ct != "text/markdown; charset=utf-8" {
				t.Errorf("[%s] content-type: %q", name, ct)
			}
			if cc := loc.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("[%s] cache-control: %q", name, cc)
			}
			// The Content-Disposition is deterministic from the title (the
			// slug + the filename* arm — the api client carries no response
			// headers, so the grammar is pinned from the title, sample row 25's
			// own shape).
			wantCD := `attachment; filename="` + wantSlug + `.md"; filename*=UTF-8''` + wantSlug + `.md`
			if cd := loc.Header().Get("Content-Disposition"); cd != wantCD {
				t.Errorf("[%s] content-disposition: %q (want %q)", name, cd, wantCD)
			}
			if loc.Body.String() != string(resp.Body) {
				t.Errorf("[%s] the export bytes must match: live %.200q vs local %.200q", name, resp.Body, loc.Body.String())
			}
		}
		exportArm("export.md (the live fixture)", liveNoteID, "LN-vault-note-1")
		exportArm("export.md (the trashed fixture)", trashedNoteID, "LN-vault-note-2-trashed")
		// The 404 export arm — the JSON error body, like the server.
		assertErr("export.md (an unknown note)", http.MethodGet, "/api/vault/notes/11111111-1111-4111-8111-111111111111/export.md", "")
	})

	// mirrorVault reads the MIRROR's vault rows by id (the local truth).
	vaultUser, _, _ := mirror.MirrorUserID(ctx)
	mirrorVault := func(t *testing.T) map[string]map[string]any {
		t.Helper()
		rows, err := mirror.DB().QueryContext(ctx,
			`SELECT id, folder_id, title, content, tags, starred, deleted_at, icon, sort_order FROM vault_notes WHERE user_id = ?`, vaultUser)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]map[string]any{}
		for rows.Next() {
			var id, title, content, tags string
			var folderID, deletedAt, icon *string
			var starred, sortOrder int
			if err := rows.Scan(&id, &folderID, &title, &content, &tags, &starred, &deletedAt, &icon, &sortOrder); err != nil {
				t.Fatal(err)
			}
			row := map[string]any{"title": title, "content": content, "tags": tags,
				"starred": starred, "sort_order": sortOrder}
			if folderID != nil {
				row["folder_id"] = *folderID
			}
			if deletedAt != nil {
				row["deleted_at"] = *deletedAt
			}
			if icon != nil {
				row["icon"] = *icon
			}
			out[id] = row
		}
		return out
	}
	// liveVault reads the LIVE full rows by id (the server truth — every row,
	// trashed included, through the trash + all views).
	liveVault := func(t *testing.T) map[string]map[string]any {
		t.Helper()
		out := map[string]map[string]any{}
		for _, view := range []string{"", "&view=trash"} {
			code, body := liveJSON(t, http.MethodGet, "/api/vault/notes?limit=500"+view, nil)
			if code != 200 {
				t.Fatalf("live list %s: %d", view, code)
			}
			for _, n := range body["notes"].([]any) {
				row, _ := n.(map[string]any)
				id, _ := row["id"].(string)
				full, err := client.RequestFresh(ctx, http.MethodGet, "/api/vault/notes/"+id, nil)
				if err != nil || full.Status != 200 {
					t.Fatalf("live note %s: %v %d", id, err, full.Status)
				}
				var fb map[string]any
				_ = json.Unmarshal(full.Body, &fb)
				note, _ := fb["note"].(map[string]any)
				out[id] = note
			}
		}
		return out
	}
	// assertServerEqualsMirror: after a drain + pull, every field the wire
	// carries must agree (the §14.3 rule — the server state is the assertion).
	assertServerEqualsMirror := func(t *testing.T, ids ...string) {
		t.Helper()
		pullAll()
		mv := mirrorVault(t)
		lv := liveVault(t)
		for _, id := range ids {
			m, ok := mv[id]
			if !ok {
				t.Fatalf("the mirror lost %s", id)
			}
			l := lv[id]
			if l == nil {
				t.Fatalf("the server lost %s", id)
			}
			for _, k := range []string{"title", "content", "tags", "starred", "folder_id", "icon", "sort_order", "deleted_at"} {
				if fmt.Sprint(m[k]) != fmt.Sprint(l[k]) {
					t.Errorf("row %s field %s: server %v vs mirror %v", id, k, l[k], m[k])
				}
			}
		}
	}

	// =====================================================================
	// THE LIFECYCLE
	// =====================================================================
	t.Run("the_note_lifecycle", func(t *testing.T) {
		// CREATE with the full grammar: folder + tags + title + content.
		rec := mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"  S23 battery note  ","content":"S23 battery body.","folderId":"`+folderID+`","tags":"#bt,#bt,second"}`, http.StatusCreated)
		body := dec(t, rec)
		if body["ok"] != true {
			t.Fatalf("the create's response: %s", rec.Body.String())
		}
		note, _ := body["note"].(map[string]any)
		id, _ := note["id"].(string)
		if id == "" || note["title"] != "S23 battery note" {
			t.Fatalf("the created note: %s", rec.Body.String())
		}
		// The tags normalized (dedupe case-insensitive, '#'-stripped, ', '-joined).
		if note["tags"] != "bt, second" {
			t.Fatalf("the normalized tags: %v", note["tags"])
		}
		if note["folder_id"] != folderID || note["starred"] != float64(0) || note["icon"] != nil {
			t.Fatalf("the created note's columns: %s", rec.Body.String())
		}
		// One queued op (the create, the client id inside the payload).
		ops, _ := mirror.ListOutbox(ctx)
		if len(ops) != 1 || ops[0].Entity != "vault_note.create" {
			t.Fatalf("the create's op: %+v", ops)
		}
		drainAll(t)
		assertServerEqualsMirror(t, id)

		// THE REPLAY (the same body + id): 200 with the same {ok,note} shape,
		// no new op, no duplicate row.
		replay := fmt.Sprintf(`{"id":"%s","title":"S23 battery note","content":"S23 battery body.","folderId":"%s","tags":"bt"}`, id, folderID)
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes", replay, http.StatusOK)
		if rbody := dec(t, rec); rbody["ok"] != true || rbody["note"].(map[string]any)["id"] != id {
			t.Fatalf("the replay's response: %s", rec.Body.String())
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the replay must enqueue nothing, has %d", n)
		}

		// THE FOREIGN ID (a mirror-level row under another user): 409.
		if _, err := mirror.DB().ExecContext(ctx,
			`INSERT INTO vault_notes (id, user_id, title, content, tags, starred, created_at, updated_at)
			 VALUES ('22222222-2222-4222-8222-222222222222', '33333333-3333-4333-8333-333333333333', 'foreign', 'x', '', 0, ?, ?)`,
			"2026-01-01T00:00:00.000Z", "2026-01-01T00:00:00.000Z"); err != nil {
			t.Fatal(err)
		}
		rec = localWrite(http.MethodPost, "/api/vault/notes", `{"id":"22222222-2222-4222-8222-222222222222","title":"foreign claim","content":"x"}`)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "id_conflict") {
			t.Fatalf("the foreign-id verdict: %d %s", rec.Code, rec.Body.String())
		}

		// THE PATCH: every field in one body — title (trimmed), content,
		// tags (re-normalized), folderId, starred, icon (a real emoji).
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+id,
			`{"title":"  S23 patched  ","content":"patched body","tags":"#bt2","folderId":null,"starred":true,"icon":"📚"}`, http.StatusOK)
		// THE NULLS-CLEAR ARMS (the S21/S22 lesson): icon null clears;
		// folderId null unfilesd (already applied above — a second null is a no-op).
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+id, `{"icon":null}`, http.StatusOK)
		drainAll(t)
		assertServerEqualsMirror(t, id)
		mv := mirrorVault(t)[id]
		if mv["title"] != "S23 patched" || mv["content"] != "patched body" || mv["tags"] != "bt2" ||
			fmt.Sprint(mv["starred"]) != "1" || mv["folder_id"] != nil || mv["icon"] != nil {
			t.Fatalf("the patched mirror row: %+v", mv)
		}

		// THE ICON SANITIZER: prose answers NULL (stored, never a broken
		// string) — a REAL emoji survives.
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+id, `{"icon":"not an emoji"}`, http.StatusOK)
		if mv = mirrorVault(t)[id]; mv["icon"] != nil {
			t.Fatalf("prose must sanitize to NULL: %+v", mv)
		}
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+id, `{"icon":"🔥"}`, http.StatusOK)
		if mv = mirrorVault(t)[id]; mv["icon"] != "🔥" {
			t.Fatalf("a real emoji must survive: %+v", mv)
		}
		drainAll(t)
		assertServerEqualsMirror(t, id)

		// THE DUPLICATE: verbatim copy, "(copy)" title, starred copied (the
		// residual patch lands it server-side — the create schema carries no
		// starred).
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes/"+id+"/duplicate", "", http.StatusCreated)
		body = dec(t, rec)
		dupNote, _ := body["note"].(map[string]any)
		dupID, _ := dupNote["id"].(string)
		if dupID == "" || dupNote["title"] != "S23 patched (copy)" || dupNote["starred"] != float64(1) {
			t.Fatalf("the duplicate: %s", rec.Body.String())
		}
		if dupNote["icon"] != nil {
			t.Fatalf("the duplicate copies NO icon (the server's own INSERT): %s", rec.Body.String())
		}
		drainAll(t)
		assertServerEqualsMirror(t, dupID)
		if lv := liveVault(t)[dupID]; fmt.Sprint(lv["starred"]) != "1" {
			t.Fatalf("the duplicate's starred must land server-side (the residual patch): %+v", lv)
		}

		// THE TRASH ROUND-TRIP: delete → the soft row; restore → live again.
		rec = mustLocal(t, http.MethodDelete, "/api/vault/notes/"+id, "", http.StatusOK)
		if body = dec(t, rec); body["soft"] != true || body["id"] != id {
			t.Fatalf("the delete's response: %s", rec.Body.String())
		}
		// The editor's trash read still sees it; the autosave is frozen (404).
		mustLocal(t, http.MethodGet, "/api/vault/notes/"+id, "", http.StatusOK)
		drainAll(t) // the server trashes its twin FIRST — the frozen-patch arm must compare against a trashed row on BOTH sides
		assertErr("the patch on a trashed note (frozen until restored)", http.MethodPatch, "/api/vault/notes/"+id, `{"title":"x"}`)
		assertServerEqualsMirror(t, id)
		mustLocal(t, http.MethodPost, "/api/vault/notes/"+id+"/restore", "", http.StatusOK)
		drainAll(t)
		assertServerEqualsMirror(t, id)
		if mv = mirrorVault(t)[id]; mv["deleted_at"] != nil {
			t.Fatalf("the restored row must be live: %+v", mv)
		}

		// THE PURGE (from trash): the hard delete — the row is GONE.
		mustLocal(t, http.MethodDelete, "/api/vault/notes/"+id, "", http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/vault/notes/"+id+"/purge", "", http.StatusOK)
		drainAll(t)
		pullAll()
		if mv = mirrorVault(t)[id]; mv != nil {
			t.Fatalf("the purged row must be gone from the mirror: %+v", mv)
		}
		if lv := liveVault(t)[id]; lv != nil {
			t.Fatalf("the purged row must be gone from the server: %+v", lv)
		}

		// THE DELETE'S HTMX LAW: no isHtmx branch on the route — the DELETE is
		// owned regardless of the header (the sample's own pin).
		{
			req := httptest.NewRequest(http.MethodDelete, "/api/vault/notes/"+dupID, nil)
			req.Header.Set("HX-Request", "true")
			recr := httptest.NewRecorder()
			rt.ServeHTTP(recr, req)
			if recr.Code != http.StatusOK || !strings.Contains(recr.Body.String(), `"soft":true`) {
				t.Fatalf("the htmx-headed DELETE must stay owned (no isHtmx branch): %d %s", recr.Code, recr.Body.String())
			}
		}
		// (cleanup: purge the duplicate too, so the later arms' counts stay lean)
		mustLocal(t, http.MethodPost, "/api/vault/notes/"+dupID+"/purge", "", http.StatusOK)
		drainAll(t)
		pullAll()
	})

	// =====================================================================
	// THE REORDER
	// =====================================================================
	t.Run("the_reorder", func(t *testing.T) {
		// Three sacrificial notes + the live fixture: the manual rank's own
		// rows. Note C is created LAST (sort_order 0, ties to the top).
		var ids []string
		for _, title := range []string{"S23 order A", "S23 order B", "S23 order C"} {
			rec := mustLocal(t, http.MethodPost, "/api/vault/notes",
				`{"title":"`+title+`","content":"reorder body"}`, http.StatusCreated)
			note, _ := dec(t, rec)["note"].(map[string]any)
			ids = append(ids, note["id"].(string))
		}
		drainAll(t)
		assertServerEqualsMirror(t, ids...)

		// The reversed order of the WHOLE live set (the fixture note rides
		// along — a view's subset is not the whole rank). The USER scope: the
		// mirror also carries the lifecycle arm's foreign-id fixture row, and
		// the core's own live query is user-scoped.
		muser, _, _ := mirror.MirrorUserID(ctx)
		all, err := mirror.DB().QueryContext(ctx,
			`SELECT id FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL ORDER BY sort_order ASC, updated_at DESC`, muser)
		if err != nil {
			t.Fatal(err)
		}
		var liveIDs []string
		for all.Next() {
			var id string
			if err := all.Scan(&id); err != nil {
				all.Close()
				t.Fatal(err)
			}
			liveIDs = append(liveIDs, id)
		}
		all.Close()
		if len(liveIDs) < 4 {
			t.Fatalf("the reorder needs the full live set, has %d", len(liveIDs))
		}
		wantMoved := len(liveIDs)
		rev := make([]string, 0, len(liveIDs))
		for i := len(liveIDs) - 1; i >= 0; i-- {
			rev = append(rev, liveIDs[i])
		}
		// A stray id (unknown) + a duplicate ride along: dropped/collapsed
		// silently by the route, exactly like the server.
		rev = append(rev, "44444444-4444-4444-8444-444444444444", ids[0])
		revJSON, _ := json.Marshal(map[string]any{"ids": rev})
		rec := mustLocal(t, http.MethodPost, "/api/vault/notes/reorder", string(revJSON), http.StatusOK)
		if body := dec(t, rec); body["moved"] != float64(wantMoved) {
			t.Fatalf("the moved count (the strays/dupes do not count): %s", rec.Body.String())
		}
		// The mirror's new rank: 0..n-1 in the reversed order (the USER's
		// rows — the foreign fixture row keeps its own rank).
		rows, err := mirror.DB().QueryContext(ctx,
			`SELECT id, sort_order FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL ORDER BY sort_order ASC`, muser)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var id string
			var so int64
			if err := rows.Scan(&id, &so); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			if so != int64(len(got)) {
				rows.Close()
				t.Fatalf("the renumbered rank: %s at %d (want %d)", id, so, len(got))
			}
			got = append(got, id)
		}
		rows.Close()
		if len(got) != len(liveIDs) {
			t.Fatalf("the whole live set renumbers: %d vs %d", len(got), len(liveIDs))
		}
		drainAll(t)
		assertServerEqualsMirror(t, ids...)

		// THE STAMP LAW (S05 §8.2.3): a reorder that MOVES a row stamps its
		// updated_at; a no-op reorder stamps NOTHING.
		before := mirrorVault(t)[ids[0]]["deleted_at"] // (any field read proves the row is live)
		_ = before
		var beforeStamp string
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT updated_at FROM vault_notes WHERE id = ?`, ids[0]).Scan(&beforeStamp); err != nil {
			t.Fatal(err)
		}
		sameJSON, _ := json.Marshal(map[string]any{"ids": got})
		mustLocal(t, http.MethodPost, "/api/vault/notes/reorder", string(sameJSON), http.StatusOK)
		var afterStamp string
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT updated_at FROM vault_notes WHERE id = ?`, ids[0]).Scan(&afterStamp); err != nil {
			t.Fatal(err)
		}
		if beforeStamp != afterStamp {
			t.Fatalf("a no-op reorder must not stamp updated_at: %s → %s", beforeStamp, afterStamp)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			// The no-op reorder still enqueues its op (the server re-runs the
			// rank; its own no-op rows skip the write) — drain it.
			drainAll(t)
		}
	})

	// =====================================================================
	// THE MOOT-FAMILY CORNER + THE ID-WINDOW LAW
	// =====================================================================
	t.Run("the_moot_family_and_id_window", func(t *testing.T) {
		// THE ID-WINDOW: create → patch (create-schema fields only) before the
		// drain → ONE create op carrying the overlaid title; no patch op.
		rec := mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"S23 id-window note","content":"first body","folderId":"`+folderID+`"}`, http.StatusCreated)
		note, _ := dec(t, rec)["note"].(map[string]any)
		id, _ := note["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+id,
			`{"title":"S23 id-window (edited)","content":"second body","tags":"#win"}`, http.StatusOK)
		ops, _ := mirror.ListOutbox(ctx)
		if len(ops) != 1 || ops[0].Entity != "vault_note.create" {
			t.Fatalf("the id-window must compress to ONE create op: %+v", ops)
		}
		if !strings.Contains(ops[0].Payload, "S23 id-window (edited)") || !strings.Contains(ops[0].Payload, "second body") {
			t.Fatalf("the overlaid create payload: %s", ops[0].Payload)
		}
		drainAll(t)
		assertServerEqualsMirror(t, id)
		if lv := liveVault(t)[id]; lv["title"] != "S23 id-window (edited)" || lv["content"] != "second body" || lv["tags"] != "win" {
			t.Fatalf("the overlaid create must ship the user's final intent: %+v", lv)
		}

		// THE STARRED RESIDUAL in the window: starred is NOT create-schema —
		// it rides its own patch op behind the create.
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"S23 window starred","content":"body"}`, http.StatusCreated)
		note, _ = dec(t, rec)["note"].(map[string]any)
		sid, _ := note["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/vault/notes/"+sid, `{"starred":true,"title":"S23 window starred (edit)"}`, http.StatusOK)
		ops, _ = mirror.ListOutbox(ctx)
		if len(ops) != 2 || ops[0].Entity != "vault_note.create" || ops[1].Entity != "vault_note.patch" {
			t.Fatalf("the starred residual must ride its own op: %+v", ops)
		}
		drainAll(t)
		assertServerEqualsMirror(t, sid)

		// THE MOOT-FAMILY CORNER (the both-ops restore): create → delete →
		// restore ALL before the drain — the delete's cancel-out mooted the
		// family, so the restore re-enqueues the CREATE (its own id); the
		// drain rebirths the note and the restore op 404-drops honestly.
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"S23 moot corner","content":"moot body","tags":"#moot"}`, http.StatusCreated)
		note, _ = dec(t, rec)["note"].(map[string]any)
		mid, _ := note["id"].(string)
		mustLocal(t, http.MethodDelete, "/api/vault/notes/"+mid, "", http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/vault/notes/"+mid+"/restore", "", http.StatusOK)
		ops, _ = mirror.ListOutbox(ctx)
		if len(ops) != 2 || ops[0].Entity != "vault_note.create" || ops[1].Entity != "vault_note.restore" {
			t.Fatalf("the both-ops restore pair: %+v", ops)
		}
		drainAll(t)
		pullAll()
		if mv := mirrorVault(t)[mid]; mv == nil || mv["deleted_at"] != nil {
			t.Fatalf("the moot corner's note must be reborn LIVE: %+v", mv)
		}
		if lv := liveVault(t)[mid]; lv == nil || lv["title"] != "S23 moot corner" || lv["tags"] != "moot" {
			t.Fatalf("the reborn server row: %+v", lv)
		}

		// THE CANCEL-OUT: create → delete before the drain — the family is
		// moot, the server never sees it, ZERO ops remain.
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"S23 canceled before sync","content":"gone"}`, http.StatusCreated)
		note, _ = dec(t, rec)["note"].(map[string]any)
		cid, _ := note["id"].(string)
		mustLocal(t, http.MethodDelete, "/api/vault/notes/"+cid, "", http.StatusOK)
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			ops, _ = mirror.ListOutbox(ctx)
			t.Fatalf("the cancel-out must empty the family, has %d: %+v", n, ops)
		}
		drainAll(t)
		pullAll()
		if lv := liveVault(t)[cid]; lv != nil {
			t.Fatalf("the canceled note must never reach the server: %+v", lv)
		}
		// (the trashed mirror row is the accepted residue — the trash view's
		// ghost class, aged out by the 7-day rule like every family)
	})

	// =====================================================================
	// THE FOLDERS
	// =====================================================================
	t.Run("the_folders", func(t *testing.T) {
		// CREATE with a parent (the fixture folder).
		rec := mustLocal(t, http.MethodPost, "/api/vault/folders",
			`{"name":"  S23 child folder  ","parentId":"`+folderID+`"}`, http.StatusCreated)
		body := dec(t, rec)
		folder, _ := body["folder"].(map[string]any)
		childID, _ := folder["id"].(string)
		if childID == "" || folder["name"] != "S23 child folder" || folder["parent_id"] != folderID || folder["sort_order"] != float64(0) {
			t.Fatalf("the created folder: %s", rec.Body.String())
		}
		ops, _ := mirror.ListOutbox(ctx)
		if len(ops) != 1 || ops[0].Entity != "note_folder.create" {
			t.Fatalf("the folder create's op: %+v", ops)
		}
		drainAll(t)
		pullAll()

		// THE REPLAY: 200, no new op.
		replay := fmt.Sprintf(`{"id":"%s","name":"S23 child folder","parentId":"%s"}`, childID, folderID)
		mustLocal(t, http.MethodPost, "/api/vault/folders", replay, http.StatusOK)
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the folder replay must enqueue nothing, has %d", n)
		}

		// THE PARENT GUARDS (live-vs-local): an unknown parent answers 400.
		assertErr("the folder create (an unknown parent)", http.MethodPost, "/api/vault/folders",
			`{"name":"x","parentId":"55555555-5555-4555-8555-555555555555"}`)

		// A GRANDCHILD, then the RENAME + the MOVE + the ICON.
		rec = mustLocal(t, http.MethodPost, "/api/vault/folders",
			`{"name":"S23 grandchild"}`, http.StatusCreated)
		grandID, _ := dec(t, rec)["folder"].(map[string]any)["id"].(string)
		mustLocal(t, http.MethodPatch, "/api/vault/folders/"+grandID,
			`{"parentId":"`+childID+`","icon":"📁"}`, http.StatusOK)
		drainAll(t) // the subtree must exist on BOTH sides before the guard arms compare
		pullAll()
		// THE CYCLE REJECTIONS: self + own descendant.
		assertErr("the folder move onto itself (cycle)", http.MethodPatch, "/api/vault/folders/"+childID,
			`{"parentId":"`+childID+`"}`)
		assertErr("the folder move into its own subtree (cycle)", http.MethodPatch, "/api/vault/folders/"+folderID,
			`{"parentId":"`+grandID+`"}`)
		assertErr("the folder move to an unknown parent", http.MethodPatch, "/api/vault/folders/"+grandID,
			`{"parentId":"55555555-5555-4555-8555-555555555555"}`)
		mustLocal(t, http.MethodPatch, "/api/vault/folders/"+childID, `{"name":"S23 child (renamed)"}`, http.StatusOK)
		drainAll(t)
		pullAll()

		// A note in the grandchild, then THE FOLDER DELETE: the whole subtree
		// unfiles (never destroys) + the queued-op sweep.
		rec = mustLocal(t, http.MethodPost, "/api/vault/notes",
			`{"title":"S23 subtree note","content":"body","folderId":"`+grandID+`"}`, http.StatusCreated)
		subNoteID, _ := dec(t, rec)["note"].(map[string]any)["id"].(string)
		rec = mustLocal(t, http.MethodDelete, "/api/vault/folders/"+folderID, "", http.StatusOK)
		if body = dec(t, rec); body["unfiled"] != float64(3) { // the fixture folder + child + grandchild
			t.Fatalf("the unfiled count (the whole subtree): %s", rec.Body.String())
		}
		// The subtree's folders are gone from the mirror; the note is UNFILED
		// and LIVE.
		if mv := mirrorVault(t)[subNoteID]; mv == nil || mv["deleted_at"] != nil || mv["folder_id"] != nil {
			t.Fatalf("the subtree note must be unfiled + live: %+v", mv)
		}
		var n int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM note_folders WHERE id IN (?, ?, ?)`, folderID, childID, grandID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("the subtree must be gone from the mirror: %d (%v)", n, err)
		}
		// The queued ops: the subtree's folder ops are swept; the note's
		// create payload carries folderId: null (the rewrite).
		ops, _ = mirror.ListOutbox(ctx)
		for _, op := range ops {
			if op.Entity == "note_folder.create" || op.Entity == "note_folder.patch" {
				t.Fatalf("the subtree's folder ops must be swept: %+v", op)
			}
		}
		var noteOp *store.OutboxEntry
		for i, op := range ops {
			if op.Entity == "vault_note.create" && op.EntityID == subNoteID {
				noteOp = &ops[i]
			}
		}
		if noteOp == nil || !strings.Contains(noteOp.Payload, `"folderId":null`) {
			t.Fatalf("the subtree note's create payload must carry the rewritten folderId: %+v", noteOp)
		}
		drainAll(t)
		pullAll()
		// The server's own truth: the subtree is gone, the note is unfiled.
		if lv := liveVault(t)[subNoteID]; lv == nil || lv["folder_id"] != nil {
			t.Fatalf("the server's subtree note must be unfiled: %+v", lv)
		}
		{
			code, boot := liveJSON(t, http.MethodGet, "/api/vault/bootstrap", nil)
			if code != 200 {
				t.Fatalf("bootstrap: %d", code)
			}
			for _, f := range boot["folders"].([]any) {
				row, _ := f.(map[string]any)
				if row["id"] == folderID || row["id"] == childID || row["id"] == grandID {
					t.Fatalf("the subtree must be gone server-side: %v", row)
				}
			}
		}
		// (cleanup: purge the subtree note from trash)
		mustLocal(t, http.MethodDelete, "/api/vault/notes/"+subNoteID, "", http.StatusOK)
		mustLocal(t, http.MethodPost, "/api/vault/notes/"+subNoteID+"/purge", "", http.StatusOK)
		drainAll(t)
		pullAll()
	})

	// =====================================================================
	// THE IMPORTS (copy-never-move)
	// =====================================================================
	t.Run("the_imports", func(t *testing.T) {
		// The sparks' fixture count (the mirror's own truth).
		var sparkCount int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM projects WHERE status = 'spark' AND deleted_at IS NULL`).Scan(&sparkCount); err != nil {
			t.Fatal(err)
		}
		if sparkCount < 2 {
			t.Fatalf("the spark fixtures are missing: %d", sparkCount)
		}
		rec := mustLocal(t, http.MethodPost, "/api/vault/import/sparks", "", http.StatusOK)
		body := dec(t, rec)
		if body["created"] != float64(sparkCount) || body["skipped"] != float64(0) {
			t.Fatalf("the sparks import's counts: %s", rec.Body.String())
		}
		ideasID, _ := body["folder_id"].(string)
		if ideasID == "" {
			t.Fatalf("the import's folder_id: %s", rec.Body.String())
		}
		// The imported rows: one per spark, the 'idea' tag, the description
		// body, the (case-insensitive) 'Ideas' folder.
		// The expected titles: the mirror's own spark rows (data-driven).
		sparkTitles := map[string]bool{}
		srows, err := mirror.DB().QueryContext(ctx,
			`SELECT title FROM projects WHERE status = 'spark' AND deleted_at IS NULL`)
		if err != nil {
			t.Fatal(err)
		}
		for srows.Next() {
			var title string
			if err := srows.Scan(&title); err != nil {
				srows.Close()
				t.Fatal(err)
			}
			sparkTitles[title] = true
		}
		srows.Close()
		var imported []string
		rows, err := mirror.DB().QueryContext(ctx,
			`SELECT id, title, tags FROM vault_notes WHERE folder_id = ? AND deleted_at IS NULL`, ideasID)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var id, title, tags string
			if err := rows.Scan(&id, &title, &tags); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			imported = append(imported, id)
			if tags != "idea" {
				t.Errorf("the imported tags: %q", tags)
			}
			if !sparkTitles[title] {
				t.Errorf("an unexpected imported title: %q", title)
			}
		}
		rows.Close()
		if len(imported) != sparkCount {
			t.Fatalf("the imported rows: %d vs %d", len(imported), sparkCount)
		}
		drainAll(t)
		pullAll()
		assertServerEqualsMirror(t, imported...)
		// THE COPY-NEVER-MOVE LAW: the sparks themselves are untouched.
		var afterSparks int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM projects WHERE status = 'spark' AND deleted_at IS NULL`).Scan(&afterSparks); err != nil {
			t.Fatal(err)
		}
		if afterSparks != sparkCount {
			t.Fatalf("the import must never move the sparks: %d → %d", sparkCount, afterSparks)
		}
		// THE DEDUPE (re-run): everything skipped, the folder reused, no new ops.
		rec = mustLocal(t, http.MethodPost, "/api/vault/import/sparks", "", http.StatusOK)
		if body = dec(t, rec); body["created"] != float64(0) || body["skipped"] != float64(sparkCount) || body["folder_id"] != ideasID {
			t.Fatalf("the sparks re-import's counts: %s", rec.Body.String())
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("the re-import must enqueue nothing, has %d", n)
		}
		// The LIVE import (the wire-shape parity): the server's own dedupe
		// against the drained rows answers the same counts.
		liveResp, err := client.RequestFresh(ctx, http.MethodPost, "/api/vault/import/sparks", []byte("{}"))
		if err != nil || liveResp.Status != 200 {
			t.Fatalf("the live import: %v %d", err, liveResp.Status)
		}
		var lb map[string]any
		_ = json.Unmarshal(liveResp.Body, &lb)
		if lb["created"] != float64(0) || lb["skipped"] != float64(sparkCount) {
			t.Fatalf("the live re-import's counts: %s", liveResp.Body)
		}
		pullAll()

		// THE QUICKNOTES IMPORT: the sticky (first line → title) + the
		// checklist (the list's title + the items as bullets).
		var qnCount int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM quick_notes WHERE deleted_at IS NULL`).Scan(&qnCount); err != nil {
			t.Fatal(err)
		}
		if qnCount < 2 {
			t.Fatalf("the quick-note fixtures are missing: %d", qnCount)
		}
		rec = mustLocal(t, http.MethodPost, "/api/vault/import/quicknotes", "", http.StatusOK)
		body = dec(t, rec)
		if body["created"] != float64(qnCount) || body["skipped"] != float64(0) {
			t.Fatalf("the quicknotes import's counts: %s", rec.Body.String())
		}
		notebookID, _ := body["folder_id"].(string)
		rows, err = mirror.DB().QueryContext(ctx,
			`SELECT title, content, tags FROM vault_notes WHERE folder_id = ? AND deleted_at IS NULL`, notebookID)
		if err != nil {
			t.Fatal(err)
		}
		titles := map[string]string{}
		for rows.Next() {
			var title, content, tags string
			if err := rows.Scan(&title, &content, &tags); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			titles[title] = content
			if tags != "quicknote" {
				t.Errorf("the imported tags: %q", tags)
			}
		}
		rows.Close()
		if c, ok := titles["Localnode fixture sticky body."]; !ok || c != "Localnode fixture sticky body." {
			t.Fatalf("the sticky's import (first line → title, full text → body): %+v", titles)
		}
		if c, ok := titles["LN checklist"]; !ok || c != "- Localnode fixture list item" {
			t.Fatalf("the checklist's import (the list title + the item bullet): %+v", titles)
		}
		// COPY-NEVER-MOVE: the quick notes are untouched.
		var afterQN int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM quick_notes WHERE deleted_at IS NULL`).Scan(&afterQN); err != nil {
			t.Fatal(err)
		}
		if afterQN != qnCount {
			t.Fatalf("the import must never move the quick notes: %d → %d", qnCount, afterQN)
		}
		drainAll(t)
		pullAll()
		// The re-run: all skipped.
		rec = mustLocal(t, http.MethodPost, "/api/vault/import/quicknotes", "", http.StatusOK)
		if body = dec(t, rec); body["created"] != float64(0) || body["skipped"] != float64(qnCount) {
			t.Fatalf("the quicknotes re-import's counts: %s", rec.Body.String())
		}
	})

	// =====================================================================
	// THE 400 ARMS (every zod grammar's failure, live vs local)
	// =====================================================================
	t.Run("the_400_arms", func(t *testing.T) {
		long := strings.Repeat("x", 301)
		big := strings.Repeat("x", 200001)
		tagsLong := strings.Repeat("x", 501)
		iconLong := strings.Repeat("x", 33)
		nameLong := strings.Repeat("x", 81)
		ids501 := make([]string, 501)
		for i := range ids501 {
			ids501[i] = "44444444-4444-4444-8444-444444444444"
		}
		idsJSON, _ := json.Marshal(map[string]any{"ids": ids501})
		arms := []struct{ name, method, path, body string }{
			{"the note create (title >300)", http.MethodPost, "/api/vault/notes", `{"title":"` + long + `"}`},
			{"the note create (content >200000)", http.MethodPost, "/api/vault/notes", `{"content":"` + big + `"}`},
			{"the note create (tags >500)", http.MethodPost, "/api/vault/notes", `{"tags":"` + tagsLong + `"}`},
			{"the note create (a non-uuid folderId)", http.MethodPost, "/api/vault/notes", `{"folderId":"not-a-uuid"}`},
			{"the note create (a non-uuid id)", http.MethodPost, "/api/vault/notes", `{"id":"not-a-uuid","title":"x"}`},
			{"the note create (title null)", http.MethodPost, "/api/vault/notes", `{"title":null}`},
			{"the note patch (starred not a bool)", http.MethodPatch, "/api/vault/notes/" + liveNoteID, `{"starred":"yes"}`},
			{"the note patch (icon >32)", http.MethodPatch, "/api/vault/notes/" + liveNoteID, `{"icon":"` + iconLong + `"}`},
			{"the note patch (title null)", http.MethodPatch, "/api/vault/notes/" + liveNoteID, `{"title":null}`},
			{"the note patch (an unknown note)", http.MethodPatch, "/api/vault/notes/11111111-1111-4111-8111-111111111111", `{"title":"x"}`},
			{"the duplicate (an unknown note)", http.MethodPost, "/api/vault/notes/11111111-1111-4111-8111-111111111111/duplicate", ""},
			{"the delete (an unknown note)", http.MethodDelete, "/api/vault/notes/11111111-1111-4111-8111-111111111111", ""},
			{"the restore (an unknown note)", http.MethodPost, "/api/vault/notes/11111111-1111-4111-8111-111111111111/restore", ""},
			{"the purge (an unknown note)", http.MethodPost, "/api/vault/notes/11111111-1111-4111-8111-111111111111/purge", ""},
			{"the reorder (an empty ids array)", http.MethodPost, "/api/vault/notes/reorder", `{"ids":[]}`},
			{"the reorder (a non-uuid id)", http.MethodPost, "/api/vault/notes/reorder", `{"ids":["not-a-uuid"]}`},
			{"the reorder (>500 ids)", http.MethodPost, "/api/vault/notes/reorder", string(idsJSON)},
			{"the reorder (no ids)", http.MethodPost, "/api/vault/notes/reorder", `{}`},
			{"the folder create (no name)", http.MethodPost, "/api/vault/folders", `{}`},
			{"the folder create (an empty name)", http.MethodPost, "/api/vault/folders", `{"name":""}`},
			{"the folder create (name >80)", http.MethodPost, "/api/vault/folders", `{"name":"` + nameLong + `"}`},
			{"the folder create (a non-uuid parentId)", http.MethodPost, "/api/vault/folders", `{"name":"x","parentId":"not-a-uuid"}`},
			{"the folder patch (an empty name)", http.MethodPatch, "/api/vault/folders/11111111-1111-4111-8111-111111111111", `{"name":""}`},
			{"the folder patch (an unknown folder)", http.MethodPatch, "/api/vault/folders/11111111-1111-4111-8111-111111111111", `{"name":"x"}`},
			{"the folder delete (an unknown folder)", http.MethodDelete, "/api/vault/folders/11111111-1111-4111-8111-111111111111", ""},
			{"the note create (a malformed body)", http.MethodPost, "/api/vault/notes", `not json`},
		}
		for _, arm := range arms {
			assertErr(arm.name, arm.method, arm.path, arm.body)
		}
		// The live write-side residue check: the 400 arms must not have
		// created anything (they are all refusals).
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			ops, _ := mirror.ListOutbox(ctx)
			t.Fatalf("the 400 arms must enqueue nothing, has %d: %+v", n, ops)
		}
	})

	// =====================================================================
	// THE COLD MIRROR (the cold-start passthrough)
	// =====================================================================
	t.Run("the_cold_mirror_falls_through", func(t *testing.T) {
		cold, err := store.Open(t.TempDir() + "/cold.db")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cold.Close() })
		coldReg := New(cold)
		coldRt, err := router.New(router.Options{Client: client, Local: coldReg})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/vault/notes", strings.NewReader(`{"title":"cold passthrough","content":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		coldRt.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the cold passthrough create: %d %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["ok"] != true || body["note"] == nil {
			t.Fatalf("the cold passthrough must answer the LIVE server's own 201: %s", rec.Body.String())
		}
		// The reads fall through too (the live list, not a cold mirror's).
		req = httptest.NewRequest(http.MethodGet, "/api/vault/notes", nil)
		rec = httptest.NewRecorder()
		coldRt.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "LN vault note 1") {
			t.Fatalf("the cold passthrough read: %d %s", rec.Code, rec.Body.String())
		}
	})
}
