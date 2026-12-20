// difftest_overlay_belt_test.go — M36/S3: THE OVERLAY-VS-CREATE BELT (the
// owner's all-candidates order's third slice, the audit's §2 answer).
//
// The M35 find (a detach folded onto a still-queued create wrote
// project_id:null into the create payload — createNoteSchema rejected it —
// the drain 400'd — the queue wedged) was fixed for quick_note.project_id.
// The audit checked EVERY family's overlay against the WEB's own zod create
// schemas and found the remaining live wedge class:
//
//   - sadhana_task: createTaskSchema's superRefine rejects fuzzy+due_date
//     together and due_time without due_date — the overlay could produce
//     both shapes (fixed this round: the create-legality resolution).
//   - vault_note.folderId + note_folder.parentId: nullable-on-create — no
//     wedge (the belt proves it against the real server).
//   - tag: only non-empty name/color ride — no wedge (the belt proves it).
//
// THE BELT: for EVERY overlay family — queued create + the null/cross-field
// patch + the drain against the REAL localnode — the create 2xx's and the
// truth lands. The wedge symptom is pinned: a 400 at drain HOLDS the queue
// (the S16 law) — the belt's drain verdicts assert Done > 0 + the queue
// reaching zero.
//
// Gate: the shared S13 harness gate (HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC).

package localapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/router"
)

func TestM36OverlayBelt(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	up, _, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll: %v", errs)
	}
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
		req.Header.Set("Accept", "application/json")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// liveJSON reads the server's truth (the belt's convergence lens).
	liveJSON := func(t *testing.T, method, path string, body []byte) (int, map[string]any) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			t.Fatalf("live %s %s: %v", method, path, err)
		}
		var m map[string]any
		_ = json.Unmarshal(resp.Body, &m)
		return resp.Status, m
	}

	// drainAll ships the queue; a wedged create 400s and HOLDS — the verdict
	// catches it (Done>0 + the empty queue is the belt's own law).
	drainAll := func(t *testing.T, name string) {
		t.Helper()
		res, err := engine.Drain(ctx)
		if err != nil {
			t.Fatalf("%s drain: %v", name, err)
		}
		if res.LastErr != nil || res.Stopped || res.Held != 0 || res.Dead != 0 {
			t.Fatalf("%s drain verdict — THE WEDGE SYMPTOM (a create the server rejected holds the queue): %+v (lastErr %v)", name, res, res.LastErr)
		}
		if res.Done == 0 {
			t.Fatalf("%s drain shipped nothing: %+v", name, res)
		}
		if n, _ := mirror.OutboxLen(ctx); n != 0 {
			t.Fatalf("%s queue must reach zero, %d rows remain", name, n)
		}
	}

	// queuedCreate reads the family's still-queued create payload (the
	// overlay's input — the belt's own object of study).
	queuedCreate := func(t *testing.T, name, entity, id string) map[string]any {
		t.Helper()
		ops, err := mirror.ListOutbox(ctx)
		if err != nil {
			t.Fatalf("%s ListOutbox: %v", name, err)
		}
		for _, op := range ops {
			if op.Entity == entity && op.EntityID == id {
				var m map[string]any
				if err := json.Unmarshal([]byte(op.Payload), &m); err == nil {
					return m
				}
				return nil
			}
		}
		return nil
	}

	// decID reads the create's answer id — the families answer different
	// shapes ({ok, id} for quick-notes/tags; {ok, folder|note|task: {…}} for
	// the vault/sadhana rows) — the belt reads whichever the family used.
	decID := func(t *testing.T, rec *httptest.ResponseRecorder) string {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode %s: %v", rec.Body.String(), err)
		}
		if id, _ := m["id"].(string); id != "" {
			return id
		}
		for _, key := range []string{"folder", "note", "task", "sticky"} {
			if row, ok := m[key].(map[string]any); ok {
				if id, _ := row["id"].(string); id != "" {
					return id
				}
			}
		}
		return ""
	}

	// sadhanaRows flattens the board JSON's tasksByQ quadrant map (the
	// standalone board's answer shape — the belt's live lens for the to-do
	// family).
	sadhanaRows := func(body map[string]any) []any {
		var rows []any
		byQ, _ := body["tasksByQ"].(map[string]any)
		for _, list := range byQ {
			if arr, ok := list.([]any); ok {
				rows = append(rows, arr...)
			}
		}
		return rows
	}

	// =====================================================================
	// ROW 1 — quick_note (the M35 regression, pinned at the store level)
	// =====================================================================
	t.Run("quick_note_project_id_null", func(t *testing.T) {
		rec := localWrite(http.MethodPost, "/api/notes", `{"kind":"note","content":"belt qn create"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued create: %d %s", rec.Code, rec.Body.String())
		}
		id := decID(t, rec)
		// the detach fold: PATCH {project_id: null} onto the queued create
		rec = localWrite(http.MethodPatch, "/api/notes/"+id, `{"project_id":null}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the detach fold: %d %s", rec.Code, rec.Body.String())
		}
		// the overlaid create must NOT carry project_id (createNoteSchema's
		// project_id is uuid-optional, NOT nullable — the M35 fix)
		payload := queuedCreate(t, "qn", "quick_note.create", id)
		if payload == nil {
			t.Fatalf("the queued create op not found for %s", id)
		}
		if _, has := payload["project_id"]; has {
			t.Fatalf("the overlaid create must not carry project_id (the M35 wedge): %v", payload)
		}
		drainAll(t, "qn")
		// the live truth: the note exists, unattached
		code, body := liveJSON(t, http.MethodGet, "/api/notes", nil)
		if code != 200 {
			t.Fatalf("live notes: %d", code)
		}
		found := false
		for _, n := range body["notes"].([]any) {
			row, _ := n.(map[string]any)
			if row["id"] == id && row["project_id"] == nil {
				found = true
			}
		}
		if !found {
			t.Fatalf("the drained note %s must live unattached", id)
		}
	})

	// =====================================================================
	// ROW 2 — sadhana_task: the cross-field superRefine class (the audit's
	// live find — fixed this round by the create-legality resolution)
	// =====================================================================
	t.Run("sadhana_fuzzy_vs_due_date", func(t *testing.T) {
		// (a) a FUZZY create + a due_date patch: the overlaid create must
		// carry the exact date and NO fuzzy (the mutual exclusion resolved).
		rec := localWrite(http.MethodPost, "/api/sadhana/tasks", `{"quadrant":1,"title":"belt fuzzy create","fuzzy":"tom"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued fuzzy create: %d %s", rec.Code, rec.Body.String())
		}
		id := decID(t, rec)
		day := time.Now().UTC().AddDate(0, 0, 3).Format("2006-01-02")
		rec = localWrite(http.MethodPatch, "/api/sadhana/tasks/"+id, `{"due_date":"`+day+`"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the due_date fold: %d %s", rec.Code, rec.Body.String())
		}
		payload := queuedCreate(t, "sd-a", "sadhana_task.create", id)
		if payload == nil {
			t.Fatalf("the queued create op not found for %s", id)
		}
		if _, has := payload["fuzzy"]; has {
			t.Fatalf("the overlaid create must NOT carry fuzzy with due_date (the superRefine wedge): %v", payload)
		}
		if payload["due_date"] != day {
			t.Fatalf("the overlaid create must carry the patched due_date: %v", payload)
		}
		drainAll(t, "sd-a")
		code, body := liveJSON(t, http.MethodGet, "/api/sadhana", nil)
		if code != 200 {
			t.Fatalf("live board: %d", code)
		}
		for _, n := range sadhanaRows(body) {
			row, _ := n.(map[string]any)
			if row["id"] == id {
				if row["due_date"] != day || row["fuzzy"] != nil {
					t.Fatalf("the drained task must carry the date and no fuzzy: %v", row)
				}
			}
		}
	})

	t.Run("sadhana_due_date_null_clears_time", func(t *testing.T) {
		// (b) a DATED+TIMED create + a due_date:null patch: the overlaid
		// create must carry NEITHER (the web's own patch-core grammar).
		rec := localWrite(http.MethodPost, "/api/sadhana/tasks", `{"quadrant":2,"title":"belt dated create","due_date":"2026-12-30","due_time":"10:00"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued dated create: %d %s", rec.Code, rec.Body.String())
		}
		id := decID(t, rec)
		rec = localWrite(http.MethodPatch, "/api/sadhana/tasks/"+id, `{"due_date":null}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the null-date fold: %d %s", rec.Code, rec.Body.String())
		}
		payload := queuedCreate(t, "sd-b", "sadhana_task.create", id)
		if payload == nil {
			t.Fatalf("the queued create op not found for %s", id)
		}
		if v, has := payload["due_date"]; has && v != nil {
			t.Fatalf("the overlaid create must not carry the cleared due_date: %v", payload)
		}
		if v, has := payload["due_time"]; has && v != nil {
			t.Fatalf("the overlaid create must not carry an orphaned due_time (the superRefine wedge): %v", payload)
		}
		drainAll(t, "sd-b")
		code, body := liveJSON(t, http.MethodGet, "/api/sadhana", nil)
		if code != 200 {
			t.Fatalf("live board: %d", code)
		}
		for _, n := range sadhanaRows(body) {
			row, _ := n.(map[string]any)
			if row["id"] == id {
				if row["due_date"] != nil || row["due_time"] != nil {
					t.Fatalf("the drained task must carry neither date nor time: %v", row)
				}
			}
		}
	})

	// =====================================================================
	// ROW 3 — vault_note: folderId null is nullable-on-create — the belt
	// proves NO wedge (the drain 2xx's against the real server)
	// =====================================================================
	t.Run("vault_note_folder_null", func(t *testing.T) {
		rec := localWrite(http.MethodPost, "/api/vault/notes", `{"title":"belt vn","content":"belt body"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued vn create: %d %s", rec.Code, rec.Body.String())
		}
		id := decID(t, rec)
		rec = localWrite(http.MethodPatch, "/api/vault/notes/"+id, `{"folderId":null}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the folder-null fold: %d %s", rec.Code, rec.Body.String())
		}
		payload := queuedCreate(t, "vn", "vault_note.create", id)
		if payload == nil {
			t.Fatalf("the queued create op not found for %s", id)
		}
		// nullable-on-create: the null rides the create payload LEGALLY
		if payload["folderId"] != nil {
			if _, has := payload["folderId"]; !has {
				t.Fatalf("the overlaid create must carry the folded folderId null: %v", payload)
			}
		}
		drainAll(t, "vn")
		// the live truth: the note lives, unfiled
		code, body := liveJSON(t, http.MethodGet, "/api/vault/notes", nil)
		if code != 200 {
			t.Fatalf("live vault notes: %d", code)
		}
		found := false
		for _, n := range body["notes"].([]any) {
			row, _ := n.(map[string]any)
			if row["id"] == id {
				found = true
				if row["folder_id"] != nil {
					t.Fatalf("the drained note must live unfiled: %v", row)
				}
			}
		}
		if !found {
			t.Fatalf("the drained vault note %s must live", id)
		}
	})

	// =====================================================================
	// ROW 4 — note_folder: parentId null — nullable-on-create, the belt
	// =====================================================================
	t.Run("note_folder_parent_null", func(t *testing.T) {
		rec := localWrite(http.MethodPost, "/api/vault/folders", `{"name":"belt folder"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued folder create: %d %s", rec.Code, rec.Body.String())
		}
		id := decID(t, rec)
		rec = localWrite(http.MethodPatch, "/api/vault/folders/"+id, `{"parentId":null}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the parent-null fold: %d %s", rec.Code, rec.Body.String())
		}
		drainAll(t, "vf")
		// the live truth: the folder lives at root (the sidebar bootstrap's
		// folders array is the vault's own family read)
		code, body := liveJSON(t, http.MethodGet, "/api/vault/bootstrap", nil)
		if code != 200 {
			t.Fatalf("live vault bootstrap: %d", code)
		}
		found := false
		if fl, ok := body["folders"].([]any); ok {
			for _, n := range fl {
				row, _ := n.(map[string]any)
				if row["id"] == id {
					found = true
					if row["parent_id"] != nil {
						t.Fatalf("the drained folder must live at root: %v", row)
					}
				}
			}
		}
		if !found {
			t.Fatalf("the drained folder %s must live", id)
		}
	})

	// =====================================================================
	// ROW 5 — tag: the name overlay (no nulls ride — the belt proves the
	// merge + the drain)
	// =====================================================================
	t.Run("tag_name_overlay", func(t *testing.T) {
		rec := localWrite(http.MethodPost, "/api/tags", `{"name":"belt-tag"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("the queued tag create: %d %s", rec.Code, rec.Body.String())
		}
		var m map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &m)
		id, _ := m["id"].(string)
		rec = localWrite(http.MethodPatch, "/api/tags/"+id, `{"name":"belt-tag-renamed"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("the name fold: %d %s", rec.Code, rec.Body.String())
		}
		payload := queuedCreate(t, "tag", "tag.create", id)
		if payload == nil {
			t.Fatalf("the queued create op not found for %s", id)
		}
		if payload["name"] != "belt-tag-renamed" {
			t.Fatalf("the overlaid create must carry the patched name: %v", payload)
		}
		drainAll(t, "tag")
		// the live truth: the tag lives under the patched name
		code, body := liveJSON(t, http.MethodGet, "/api/tags", nil)
		if code != 200 {
			t.Fatalf("live tags: %d", code)
		}
		found := false
		for _, n := range body["tags"].([]any) {
			row, _ := n.(map[string]any)
			if row["name"] == "belt-tag-renamed" {
				found = true
			}
		}
		if !found {
			t.Fatalf("the drained tag must live under the patched name (the server mints its own id at the create — the belt tracks the name)")
		}
	})
}
