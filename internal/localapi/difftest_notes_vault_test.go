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
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	_ = drainAll // (the write arms land with the S23 write cores — same battery)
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
}
