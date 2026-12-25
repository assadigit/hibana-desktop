package localapi

// kanban_write_test.go — the S16 write-endpoint battery: the Lookup
// ownership (the warm gate + the htmx arms), the validators' zod grammar
// (the whole-parse failure = invalid_input), the response shapes (the
// samples' contract), and the outbox rows the handlers enqueue.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/store"
)

// writeReq drives one write through the ROUTER-shaped path (Lookup → the
// handler) — the same dispatch the bridge's ui.Request runs.
func writeReq(t *testing.T, reg *Registry, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr *strings.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	} else {
		rdr = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, rdr)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h, ok := reg.Lookup(req)
	if !ok {
		rec.Code = -1 // not owned — the caller falls through to Lane C
		return rec
	}
	h.ServeHTTP(rec, req)
	return rec
}

func TestWriteLookupOwnership(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)

	owned := []struct{ method, target string }{
		{http.MethodPost, "/api/projects/p1/devtasks"},
		{http.MethodPost, "/api/projects/p1/devtasks/reorder"},
		{http.MethodPost, "/api/projects/p1/devtasks/archive-done"},
		{http.MethodPost, "/api/projects/p1/devtasks/clear-done"},
		{http.MethodPatch, "/api/devtasks/t1"},
		{http.MethodDelete, "/api/devtasks/t1"},
		{http.MethodPost, "/api/devtasks/t1/tags"},
		{http.MethodDelete, "/api/devtasks/t1/tags/g1"},
		{http.MethodPost, "/api/devtasks/t1/deps"},
		{http.MethodDelete, "/api/devtasks/t1/deps/t2"},
		{http.MethodGet, "/api/tags"},
		{http.MethodPost, "/api/tags"},
		{http.MethodPatch, "/api/tags/g1"},
		{http.MethodDelete, "/api/tags/g1"},
		{http.MethodPost, "/api/tags/g1/merge"},
		// P&T D1: the project page's check-in stamp (index.ts:1047 — the
		// detail_family note-POST class).
		{http.MethodPost, "/api/projects/p1/check-in"},
	}
	for _, c := range owned {
		req := httptest.NewRequest(c.method, c.target, nil)
		if _, ok := reg.Lookup(req); !ok {
			t.Errorf("%s %s: want owned (warm mirror), got not-owned", c.method, c.target)
		}
	}
	// The unowned shapes: wrong methods, malformed ids, the htmx arm.
	notOwned := []struct{ method, target string }{
		{http.MethodGet, "/api/devtasks/t1"},
		{http.MethodPost, "/api/devtasks/t1"}, // a bare POST is no verb we own
		{http.MethodDelete, "/api/projects/p1/devtasks"},
		{http.MethodGet, "/api/projects/p1/devtasks/reorder"},
		{http.MethodPost, "/api/projects//devtasks"},
		{http.MethodDelete, "/api/devtasks/t1/tags/g1/extra"},
		{http.MethodPost, "/api/tags/g1/merge/extra"},
		// The shelf read moved to OWNED at S17 (lookupRest); the S16-era
		// not-owned pin is superseded — the shelf is this session's row.
	}
	for _, c := range notOwned {
		req := httptest.NewRequest(c.method, c.target, nil)
		if _, ok := reg.Lookup(req); ok {
			t.Errorf("%s %s: want not-owned, got owned", c.method, c.target)
		}
	}
	// M25c (the D-06 settings family's page half): the htmx TAGS family is
	// OWNED now — the settings page's #taglist arms close the S16 round's
	// own NOT-owned gap (GET's chips arm + the chips' hx-delete re-render;
	// the create form stays the wire's PINNED 201-JSON swap, D-169). The
	// HX gate still declines EVERY other route (the Lane C law) — the pin
	// below keeps its teeth on the devtasks family.
	hx := httptest.NewRequest(http.MethodDelete, "/api/tags/g1", nil)
	hx.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hx); !ok {
		t.Error("the htmx tag delete must now be OWNED (the M25c chips arm — the S16 gap closes)")
	}
	hxOther := httptest.NewRequest(http.MethodDelete, "/api/devtasks/t1", nil)
	hxOther.Header.Set("HX-Request", "true")
	if _, ok := reg.Lookup(hxOther); ok {
		t.Error("the htmx devtasks delete must still ride Lane C (every non-tags fragment stays a web-page surface)")
	}
}

func TestWriteLookupColdMirrorPassthrough(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/mirror.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	reg := New(s)
	for _, c := range []struct{ method, target string }{
		{http.MethodPost, "/api/projects/p1/devtasks"},
		{http.MethodPatch, "/api/devtasks/t1"},
		{http.MethodDelete, "/api/devtasks/t1"},
		{http.MethodPost, "/api/tags"},
		{http.MethodGet, "/api/tags"},
	} {
		req := httptest.NewRequest(c.method, c.target, nil)
		if _, ok := reg.Lookup(req); ok {
			t.Errorf("%s %s: a cold mirror never owns a write", c.method, c.target)
		}
	}
}

func TestWriteDevTaskEndpoints(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)

	// CREATE — the happy shape: 201 {ok, id, tags:[]}.
	rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks",
		`{"title":"Local first","status":"planned","priority":"high"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		OK   bool   `json:"ok"`
		ID   string `json:"id"`
		Tags []any  `json:"tags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || !created.OK || created.ID == "" || created.Tags == nil {
		t.Fatalf("create body = %s err=%v", rec.Body.String(), err)
	}
	// The outbox row: the create with the client id + the project_id payload.
	ops, _ := s.ListOutbox(context.Background())
	var sawCreate bool
	for _, op := range ops {
		if op.Entity == "devtask.create" && op.EntityID == created.ID {
			sawCreate = true
			if !strings.Contains(op.Payload, `"project_id":"p1"`) || !strings.Contains(op.Payload, `"id":"`+created.ID+`"`) {
				t.Fatalf("create payload = %s", op.Payload)
			}
		}
	}
	if !sawCreate {
		t.Fatal("the create must enqueue its op")
	}

	// CREATE — the validation arms (the whole-parse failure = 400).
	for name, body := range map[string]string{
		"no title":      `{}`,
		"empty title":   `{"title":""}`,
		"bad status":    `{"title":"x","status":"banana"}`,
		"bad priority":  `{"title":"x","priority":"urgentest"}`,
		"bad date":      `{"title":"x","due_at":"not-a-date"}`,
		"bad range":     `{"title":"x","start_at":"2026-01-02","end_at":"2026-01-01"}`,
		"too many tags": `{"title":"x","tags":["a","b","c","d","e","f","g","h","i","j","k","l","m"]}`,
		"bad uuid id":   `{"title":"x","id":"11111111-4111-4111-4111-111111111111"}`,
		"not an object": `[1,2,3]`,
		"malformed":     `{`,
	} {
		if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks", body); rec.Code != http.StatusBadRequest || rec.Body.String() != `{"error":"invalid_input"}` {
			t.Errorf("[%s] create validation: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	// The unknown project → 404; the trashed project → 404.
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/nope/devtasks", `{"title":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown project: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p-trash/devtasks", `{"title":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("trashed project: %d %s", rec.Code, rec.Body.String())
	}
	// The completed-sprint guard → the route's EXPLICIT 400.
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks",
		`{"title":"x","sprint_id":"s-done"}`); rec.Code != http.StatusBadRequest || rec.Body.String() != `{"error":"sprint_completed"}` {
		t.Fatalf("completed sprint: %d %s", rec.Code, rec.Body.String())
	}

	// PATCH — the tags-less body answers {ok:true} with NO tags key.
	rec = writeReq(t, reg, http.MethodPatch, "/api/devtasks/"+created.ID, `{"title":"Edited"}`)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body.String())
	}
	// PATCH — the tags body answers the FINAL set.
	rec = writeReq(t, reg, http.MethodPatch, "/api/devtasks/"+created.ID, `{"tags":["alpha"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("tag patch: %d %s", rec.Code, rec.Body.String())
	}
	var patched struct {
		OK   bool `json:"ok"`
		Tags []struct {
			TaskID string `json:"task_id"`
			ID     string `json:"id"`
			Name   string `json:"name"`
			Color  string `json:"color"`
		} `json:"tags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &patched); err != nil || !patched.OK || len(patched.Tags) != 1 || patched.Tags[0].Name != "alpha" || patched.Tags[0].TaskID != created.ID {
		t.Fatalf("tag patch body = %s err=%v", rec.Body.String(), err)
	}
	// The unknown task → 404.
	if rec := writeReq(t, reg, http.MethodPatch, "/api/devtasks/nope", `{"title":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown task patch: %d %s", rec.Code, rec.Body.String())
	}

	// The reorder — the invalid arms + the happy shape.
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks/reorder", `{"ids":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty reorder: %d", rec.Code)
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks/reorder", `{"ids":["`+created.ID+`"]}`); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("reorder: %d %s", rec.Code, rec.Body.String())
	}

	// The links.
	rec = writeReq(t, reg, http.MethodPost, "/api/devtasks/"+created.ID+"/tags", `{"name":"beta","color":"#84fab0"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("tag add: %d %s", rec.Code, rec.Body.String())
	}
	var tagAdd struct {
		OK bool   `json:"ok"`
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tagAdd); err != nil || !tagAdd.OK || tagAdd.ID == "" {
		t.Fatalf("tag add body = %s", rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/"+created.ID+"/tags", `{"name":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty tag add: %d", rec.Code)
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/"+created.ID+"/tags", `{"name":"ok","color":"red"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad color: %d", rec.Code)
	}
	// The tag remove (the idempotent no-op still 200s).
	if rec := writeReq(t, reg, http.MethodDelete, "/api/devtasks/"+created.ID+"/tags/absent", ""); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("no-op unlink: %d %s", rec.Code, rec.Body.String())
	}

	// The deps: self → 400; the cycle → the route's EXPLICIT 409.
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/"+created.ID+"/deps",
		`{"blocker_id":"`+created.ID+`"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("self dep: %d", rec.Code)
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/t1/deps",
		`{"blocker_id":"`+created.ID+`"}`); rec.Code != http.StatusCreated {
		t.Fatalf("dep add: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/"+created.ID+"/deps",
		`{"blocker_id":"t1"}`); rec.Code != http.StatusConflict || rec.Body.String() != `{"error":"cycle"}` {
		t.Fatalf("cycle: %d %s", rec.Code, rec.Body.String())
	}
	// The idempotent re-add: 200 {ok:true, existing:true}.
	if rec := writeReq(t, reg, http.MethodPost, "/api/devtasks/t1/deps",
		`{"blocker_id":"`+created.ID+`"}`); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true,"existing":true}` {
		t.Fatalf("re-add: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodDelete, "/api/devtasks/t1/deps/"+created.ID, ""); rec.Code != http.StatusOK {
		t.Fatalf("dep remove: %d", rec.Code)
	}

	// DELETE — the real one.
	if rec := writeReq(t, reg, http.MethodDelete, "/api/devtasks/"+created.ID, ""); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	// …and the mirror is the source the island repaints from.
	var n int
	if err := s.DB().QueryRowContext(context.Background(), `SELECT COUNT(*) FROM dev_tasks WHERE id = ?`, created.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the task must be gone from the mirror: %d", n)
	}
	if rec := writeReq(t, reg, http.MethodDelete, "/api/devtasks/"+created.ID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("double delete: %d", rec.Code)
	}
}

func TestWriteArchiveDoneAndClearDone(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)

	// Make t1 done, then archive it.
	var rec *httptest.ResponseRecorder
	if rec = writeReq(t, reg, http.MethodPatch, "/api/devtasks/t1", `{"status":"done"}`); rec.Code != http.StatusOK {
		t.Fatalf("done patch: %d %s", rec.Code, rec.Body.String())
	}
	if rec = writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks/archive-done", ""); rec.Code != http.StatusOK {
		t.Fatalf("archive-done: %d %s", rec.Code, rec.Body.String())
	}
	var archived struct {
		OK       bool `json:"ok"`
		Archived int  `json:"archived"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &archived); err != nil || !archived.OK || archived.Archived != 1 {
		t.Fatalf("archive body = %s", rec.Body.String())
	}
	// The empty arm.
	if rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks/archive-done", ""); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true,"archived":0}` {
		t.Fatalf("empty archive: %d %s", rec.Code, rec.Body.String())
	}
	// clear-done on a fresh done task.
	if rec = writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks", `{"title":"Temp","status":"done"}`); rec.Code != http.StatusCreated {
		t.Fatalf("temp create: %d", rec.Code)
	}
	if rec = writeReq(t, reg, http.MethodPost, "/api/projects/p1/devtasks/clear-done", ""); rec.Code != http.StatusOK {
		t.Fatalf("clear-done: %d %s", rec.Code, rec.Body.String())
	}
	var cleared struct {
		OK      bool `json:"ok"`
		Deleted int  `json:"deleted"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cleared); err != nil || !cleared.OK || cleared.Deleted != 1 {
		t.Fatalf("clear body = %s", rec.Body.String())
	}
}

func TestWriteLabelsEndpoints(t *testing.T) {
	s := seedMirror(t)
	reg := New(s)

	// GET — the library shape (usage_count DESC, name) + the ETag.
	rec := writeReq(t, reg, http.MethodGet, "/api/tags", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("tags list: %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type = %q", ct)
	}
	if rec.Header().Get("ETag") == "" {
		t.Fatal("the tags read must carry the weak validator")
	}
	var list struct {
		Tags []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Color      string `json:"color"`
			UsageCount int64  `json:"usage_count"`
		} `json:"tags"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Tags) == 0 {
		t.Fatalf("tags body = %s err=%v", rec.Body.String(), err)
	}

	// POST — 201 {ok, id}; the duplicate 409.
	rec = writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":"gamma","color":"#84fab0"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("tag create: %d %s", rec.Code, rec.Body.String())
	}
	var tagCreated struct {
		OK bool   `json:"ok"`
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tagCreated); err != nil || !tagCreated.OK || tagCreated.ID == "" {
		t.Fatalf("tag create body = %s", rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":"gamma"}`); rec.Code != http.StatusConflict || rec.Body.String() != `{"error":"duplicate_tag"}` {
		t.Fatalf("duplicate: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty name: %d", rec.Code)
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":"too long `+strings.Repeat("x", 60)+`"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("long name: %d", rec.Code)
	}

	// PATCH — the rename-collision merge carries merged_into.
	rec = writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":"delta"}`)
	var delta struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &delta)
	rec = writeReq(t, reg, http.MethodPatch, "/api/tags/"+tagCreated.ID, `{"name":"ALPHA"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("rename-merge: %d %s", rec.Code, rec.Body.String())
	}
	var merged struct {
		OK         bool   `json:"ok"`
		MergedInto string `json:"merged_into"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &merged); err != nil || !merged.OK || merged.MergedInto != "g1" {
		t.Fatalf("merge body = %s (want merged_into g1)", rec.Body.String())
	}
	// The plain rename + recolor answer {ok:true}.
	if rec := writeReq(t, reg, http.MethodPatch, "/api/tags/"+delta.ID, `{"name":"renamed","color":"#E8B27D"}`); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("plain patch: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPatch, "/api/tags/absent", `{"name":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown tag: %d", rec.Code)
	}

	// DELETE — link a task to the tag first, then the 409 without force and
	// the cascade with it.
	rec = writeReq(t, reg, http.MethodPost, "/api/devtasks/t2/tags", `{"name":"epsilon"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("epsilon link: %d %s", rec.Code, rec.Body.String())
	}
	var epsilon struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &epsilon)
	rec = writeReq(t, reg, http.MethodDelete, "/api/tags/"+epsilon.ID, "")
	if rec.Code != http.StatusConflict || rec.Body.String() != `{"error":"tag_in_use"}` {
		t.Fatalf("in-use delete: %d %s", rec.Code, rec.Body.String())
	}
	rec = writeReq(t, reg, http.MethodDelete, "/api/tags/"+epsilon.ID+"?force=1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("force delete: %d %s", rec.Code, rec.Body.String())
	}
	var removed struct {
		OK          bool `json:"ok"`
		RemovedFrom int  `json:"removed_from"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &removed); err != nil || !removed.OK || removed.RemovedFrom != 1 {
		t.Fatalf("force delete body = %s", rec.Body.String())
	}
	// The merge endpoint.
	rec = writeReq(t, reg, http.MethodPost, "/api/tags", `{"name":"zeta"}`)
	var zeta struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &zeta)
	if rec := writeReq(t, reg, http.MethodPost, "/api/tags/g1/merge", `{"into":"`+zeta.ID+`"}`); rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("merge: %d %s", rec.Code, rec.Body.String())
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/tags/absent/merge", `{"into":"`+zeta.ID+`"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown merge src: %d", rec.Code)
	}
}
