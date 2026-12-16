package localapi

// kanban_write.go — the S16 Kanban write endpoints (spec §15A row S16, §8.3,
// §6.2 lane 3): the dev-task CRUD + reorder + archive-done/clear-done + the
// tag/dep links, answered LOCALLY — validate (the server's own error codes),
// apply to the mirror, enqueue through EnqueueCoalesced's coalescing rules
// (the store's write cores), and return the web-shaped response. The
// LABELS family (POST/PATCH/DELETE /api/tags + GET) lives in labels.go.
//
// The parity sources (hibana-source at the SYNC_REF pin):
//
//      src/routes/devboard/tasks.ts:248-332   the create + the replay rule
//      src/routes/devboard/tasks.ts:275      reorder
//      src/routes/devboard/tasks.ts:302       PATCH
//      src/routes/devboard/tasks.ts:332       DELETE
//      src/routes/devboard/tasks.ts:363+439   archive-done + clear-done
//      src/routes/devboard/tasks.ts:483+514   the tag links
//      src/routes/devboard/tasks.ts:556+607   the dep links
//      src/routes/devboard/schemas.ts         the zod grammars ported below
//      src/lib/http.ts jsonBody               the JSON-body parse failure → 400
//
// The form-body arm of jsonBody (parseBody on a non-JSON content type) is a
// web-page surface: the bundled island only sends application/json, so the
// local API parses JSON and answers invalid_input for anything else (the
// fall-through rule, spec §9.2 — an endpoint the bundled pages never drive
// that way rides Lane C).
//
// COLD START: every write endpoint is owned only on a WARM mirror — a cold
// mirror falls through to the live server exactly as the reads do (the
// first-run behavior is byte-identical to the pre-S16 app).

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"hibana/desktop/internal/store"
)

// maxWriteBody caps a write body the local API will parse (the bridge's own
// cap is 8 MB; the server's sanity guard is 100k per task title — this is
// the politeness belt, not the contract).
const maxWriteBody = 8 << 20

// writeResult is one core outcome's HTTP shape.
type writeResult struct {
	status int
	body   string
}

func writeOK(body string) writeResult { return writeResult{http.StatusOK, body} }

// errResult maps a core code onto the server's errJson shape (the statuses
// are the server's own — STATUS_BY_CODE at the pin; sprint_completed the
// devtask route's EXPLICIT 400, cycle the deps route's EXPLICIT 409; the
// S17 additions: the sprint DELETE's sprint_completed rides its route's own
// 400; every other code rides the registry map).
func errResult(code store.WriteCode) writeResult {
	switch code {
	case store.WriteOK:
		return writeOK(`{"ok":true}`)
	case store.WriteInvalidInput:
		return writeResult{http.StatusBadRequest, `{"error":"invalid_input"}`}
	case store.WriteNotFound:
		return writeResult{http.StatusNotFound, `{"error":"not_found"}`}
	case store.WriteSprintCompleted:
		return writeResult{http.StatusBadRequest, `{"error":"sprint_completed"}`}
	case store.WriteSprintCompletedRoute:
		// The sprint DELETE route answers 400 for a completed sprint (not
		// the registry's 409) — sprints.ts:432's errJson call.
		return writeResult{http.StatusBadRequest, `{"error":"sprint_completed"}`}
	case store.WriteIDConflict:
		return writeResult{http.StatusConflict, `{"error":"id_conflict"}`}
	case store.WriteDuplicateTag:
		return writeResult{http.StatusConflict, `{"error":"duplicate_tag"}`}
	case store.WriteTagInUse:
		return writeResult{http.StatusConflict, `{"error":"tag_in_use"}`}
	case store.WriteCycle:
		return writeResult{http.StatusConflict, `{"error":"cycle"}`}
	case store.WriteAlreadyStarted:
		return writeResult{http.StatusBadRequest, `{"error":"already_started"}`}
	case store.WriteDuplicate:
		return writeResult{http.StatusConflict, `{"error":"duplicate"}`}
	case store.WriteDraftExists:
		return writeResult{http.StatusConflict, `{"error":"draft_exists"}`}
	case store.WriteSprintActiveExists:
		return writeResult{http.StatusConflict, `{"error":"sprint_active_exists"}`}
	case store.WriteSprintActive:
		return writeResult{http.StatusConflict, `{"error":"sprint_active"}`}
	case store.WriteStrategyCompleted:
		return writeResult{http.StatusConflict, `{"error":"strategy_completed"}`}
	case store.WriteStrategyActiveSprint:
		return writeResult{http.StatusConflict, `{"error":"strategy_active_sprint"}`}
	case store.WriteTaskNotFound:
		return writeResult{http.StatusNotFound, `{"error":"task_not_found"}`}
	case store.WriteFolderNotFound:
		return writeResult{http.StatusNotFound, `{"error":"folder_not_found"}`}
	case store.WriteProjectNotFound:
		// STATUS_BY_CODE: project_not_found rides 400 (errors.ts:135).
		return writeResult{http.StatusBadRequest, `{"error":"project_not_found"}`}
	case store.WriteShotNotFound:
		return writeResult{http.StatusNotFound, `{"error":"shot_not_found"}`}
	case store.WriteAlreadyArchived:
		return writeResult{http.StatusConflict, `{"error":"already_archived"}`}
	}
	return writeResult{http.StatusInternalServerError, `{"error":"internal_error"}`}
}

// serveWriteJSON writes a write result (the 2xx arm carries the ETag-less
// no-store JSON shape the mutation routes answer with — c.json sets
// Content-Type only).
func serveWriteJSON(w http.ResponseWriter, res writeResult) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.status)
	_, _ = io.WriteString(w, res.body)
}

// readJSONObject decodes the request body as one JSON object map, key →
// raw value. An unreadable/non-JSON body, a non-object top level, or a body
// over the cap is a zod-failure → the caller answers invalid_input.
func readJSONObject(r *http.Request) (map[string]json.RawMessage, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(body) > maxWriteBody {
		return nil, false
	}
	if len(body) == 0 {
		return nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		return nil, false
	}
	return obj, true
}

// optField reads one optional string field with the absent/null/value
// distinction (zod's .nullable().optional() grammar).
func optField(m map[string]json.RawMessage, key string) (f store.OptField, ok bool) {
	raw, present := m[key]
	if !present {
		return store.OptField{}, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil {
		return store.OptField{}, false
	}
	if s == nil {
		return store.OptField{Present: true, IsNull: true}, true
	}
	return store.OptField{Present: true, Value: *s}, true
}

// reqField reads one required non-null string field (present + a string).
func reqField(m map[string]json.RawMessage, key string) (string, bool) {
	raw, present := m[key]
	if !present {
		return "", false
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false
	}
	return *s, true
}

// trimmedString reads one optional string field applying zod's .trim()
// (z.string().trim() trims BEFORE the length checks run).
func trimmedString(m map[string]json.RawMessage, key string) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false, false
	}
	return strings.TrimSpace(*s), true, true
}

// dateField reads one optional ISO-date field (zod's isoDate: any string
// JS Date.parse accepts — the island sends toISOString() shapes and
// date-only strings; a non-parseable value fails the whole parse).
func dateField(m map[string]json.RawMessage, key string) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	if !jsDateOK(f.Value) {
		return store.OptField{}, false
	}
	return f, true
}

// jsDateOK ports Date.parse's acceptance for the shapes the surfaces send:
// RFC 3339 instants (with ms / µs / offsets) and calendar dates.
func jsDateOK(s string) bool {
	for _, layout := range []string{
		"2006-01-02T15:04:05.000Z07:00", "2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05.000Z", "2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000", "2006-01-02T15:04:05",
		"2006-01-02", "2006/01/02",
	} {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}

// enumField reads one optional enum field against the allowed set
// (z.enum's grammar: a non-member value fails the whole parse).
func enumField(m map[string]json.RawMessage, key string, allowed map[string]bool) (string, bool) {
	raw, present := m[key]
	if !present {
		return "", true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false
	}
	if !allowed[*s] {
		return "", false
	}
	return *s, true
}

// idField reads one optional id field (z.string().max(64)-shaped: any
// string ≤ 64 chars — zod's uuid() applies only to the client id).
func idField(m map[string]json.RawMessage, key string) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	if len(f.Value) > 64 {
		return store.OptField{}, false
	}
	return f, true
}

var taskStatuses = map[string]bool{"idea": true, "planned": true, "in_progress": true, "done": true, "bug": true}
var taskPriorities = map[string]bool{"low": true, "medium": true, "high": true, "urgent": true}

// tagsField reads the create/patch tags array: z.array(z.string().trim()
// .min(1).max(48)).max(12) — a non-array, a non-string member, an
// out-of-range member or a >12 array fails the whole parse. The member trim
// is zod's; the mirror-side normalizeTagNames dedupes NOCASE (the server's
// setTaskTags behavior — the dedupe is NOT part of the zod grammar).
func tagsField(m map[string]json.RawMessage) ([]string, bool) {
	raw, present := m["tags"]
	if !present {
		return nil, true
	}
	var arr *[]string
	if err := json.Unmarshal(raw, &arr); err != nil || arr == nil {
		return nil, false
	}
	if len(*arr) > 12 {
		return nil, false
	}
	out := make([]string, 0, len(*arr))
	for _, s := range *arr {
		t := strings.TrimSpace(s)
		if t == "" || len(t) > 48 {
			return nil, false
		}
		out = append(out, t)
	}
	return out, true
}

// parseDevTaskCreate ports createDevTaskSchema + the clipRangeOk refine.
func parseDevTaskCreate(m map[string]json.RawMessage) (store.DevTaskCreateBody, bool) {
	var b store.DevTaskCreateBody
	// id: the OPTIONAL client id — z.string().uuid() incl. the RFC 4122
	// variant nibble (RECON §15.3).
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	title, present, ok := trimmedString(m, "title")
	if !ok || !present || title == "" || len(title) > 100_000 {
		return b, false
	}
	b.Title = title
	var sok bool
	if b.Status, sok = enumField(m, "status", taskStatuses); !sok {
		return b, false
	}
	if b.Priority, sok = enumField(m, "priority", taskPriorities); !sok {
		return b, false
	}
	if b.CategoryID, sok = idField(m, "category_id"); !sok {
		return b, false
	}
	if b.SprintID, sok = idField(m, "sprint_id"); !sok {
		return b, false
	}
	if b.StartAt, sok = dateField(m, "start_at"); !sok {
		return b, false
	}
	if b.EndAt, sok = dateField(m, "end_at"); !sok {
		return b, false
	}
	if b.DueAt, sok = dateField(m, "due_at"); !sok {
		return b, false
	}
	if b.Tags, sok = tagsField(m); !sok {
		return b, false
	}
	// clipRangeOk: only when BOTH edges are given in the same body.
	if b.StartAt.Present && !b.StartAt.IsNull && b.EndAt.Present && !b.EndAt.IsNull {
		if !dateAfter(b.EndAt.Value, b.StartAt.Value) {
			return b, false
		}
	}
	return b, true
}

// parseDevTaskPatch ports updateDevTaskSchema (adds sort_order + the
// due_origin_at ride-along; the title sanity guard matches the create's).
func parseDevTaskPatch(m map[string]json.RawMessage) (store.DevTaskPatchBody, bool) {
	var b store.DevTaskPatchBody
	title, present, ok := trimmedString(m, "title")
	if !ok {
		return b, false
	}
	if present && (title == "" || len(title) > 100_000) {
		return b, false
	}
	b.Title = title
	var sok bool
	if b.Status, sok = enumField(m, "status", taskStatuses); !sok {
		return b, false
	}
	if b.Priority, sok = enumField(m, "priority", taskPriorities); !sok {
		return b, false
	}
	if b.CategoryID, sok = idField(m, "category_id"); !sok {
		return b, false
	}
	if b.SprintID, sok = idField(m, "sprint_id"); !sok {
		return b, false
	}
	if raw, present := m["sort_order"]; present {
		var n *float64
		if err := json.Unmarshal(raw, &n); err != nil || n == nil {
			return b, false
		}
		if *n != float64(int64(*n)) || *n < 0 {
			return b, false // z.number().int().min(0)
		}
		b.SortOrder = store.OptInt{Present: true, Value: int64(*n)}
	}
	if b.StartAt, sok = dateField(m, "start_at"); !sok {
		return b, false
	}
	if b.EndAt, sok = dateField(m, "end_at"); !sok {
		return b, false
	}
	if b.DueAt, sok = dateField(m, "due_at"); !sok {
		return b, false
	}
	// due_origin_at: optional, NOT nullable (isoDate.optional()).
	if raw, present := m["due_origin_at"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !jsDateOK(*s) {
			return b, false
		}
		b.DueOrigin = store.OptField{Present: true, Value: *s}
	}
	if b.Tags, sok = tagsField(m); !sok {
		return b, false
	}
	if b.StartAt.Present && !b.StartAt.IsNull && b.EndAt.Present && !b.EndAt.IsNull {
		if !dateAfter(b.EndAt.Value, b.StartAt.Value) {
			return b, false
		}
	}
	return b, true
}

// dateAfter compares two jsDateOK-accepted instants (any layouts).
func dateAfter(a, b string) bool {
	ta, ok1 := parseJSDate(a)
	tb, ok2 := parseJSDate(b)
	if !ok1 || !ok2 {
		return false
	}
	return tb.Before(ta)
}

func parseJSDate(s string) (time.Time, bool) {
	for _, layout := range []string{
		"2006-01-02T15:04:05.000Z07:00", "2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05.000Z", "2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000", "2006-01-02T15:04:05",
		"2006-01-02", "2006/01/02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// mintClientID mints the client-generated UUID the idempotent-create
// grammar needs (uuid.NewString's v4 variant nibble included).
func mintClientID() string { return uuid.NewString() }

// writeJSON marshals a response body (the cores' results → the wire).
func writeJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"internal_error"}`
	}
	return string(b)
}

// ------------------------------------------------- the write handler frame

// withWarmWrite was removed: the WARM GATE lives in Lookup (a cold mirror
// never OWNS a write — the request falls through to the live server, never
// a local 404); the serve* handlers below assume the gate already passed.

// taskTagJSON is the response's tag row shape ({task_id, id, name, color}).
type taskTagJSON struct {
	TaskID string `json:"task_id"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
}

func tagsJSON(tags []store.TaskTagJoin) []taskTagJSON {
	out := make([]taskTagJSON, 0, len(tags))
	for _, t := range tags {
		out = append(out, taskTagJSON{TaskID: t.TaskID, ID: t.ID, Name: t.Name, Color: t.Color})
	}
	return out
}

// ----------------------------------------------------- the devtask routes

// serveDevTaskCreate: POST /api/projects/:projectId/devtasks.
func (reg *Registry) serveDevTaskCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseDevTaskCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateDevTask(r.Context(), user, projectID, body, mintClientID, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create devtask", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	status := http.StatusCreated
	if res.Duplicate {
		status = http.StatusOK // the replay answers 200 with the same body
	}
	serveWriteJSON(w, writeResult{status, writeJSON(struct {
		OK   bool          `json:"ok"`
		ID   string        `json:"id"`
		Tags []taskTagJSON `json:"tags"`
	}{true, res.ID, tagsJSON(res.Tags)})})
	reg.notifyWrite()
}

// serveDevTaskPatch: PATCH /api/devtasks/:id.
func (reg *Registry) serveDevTaskPatch(w http.ResponseWriter, r *http.Request, taskID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseDevTaskPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchDevTask(r.Context(), user, taskID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch devtask", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if !res.TagsSet {
		serveWriteJSON(w, writeOK(`{"ok":true}`))
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"tags":`+writeJSON(tagsJSON(res.Tags))+`}`))
	reg.notifyWrite()
}

// serveDevTaskDelete: DELETE /api/devtasks/:id.
func (reg *Registry) serveDevTaskDelete(w http.ResponseWriter, r *http.Request, taskID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteDevTask(r.Context(), user, taskID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete devtask", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveDevTaskReorder: POST /api/projects/:projectId/devtasks/reorder.
func (reg *Registry) serveDevTaskReorder(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	ids, ok := parseIDList(m, 500)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.ReorderDevTasks(r.Context(), user, projectID, ids, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: reorder devtasks", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// parseIDList ports devtaskReorderSchema: ids — 1..500 strings ≤ 64 chars.
func parseIDList(m map[string]json.RawMessage, max int) ([]string, bool) {
	raw, present := m["ids"]
	if !present {
		return nil, false
	}
	var arr *[]string
	if err := json.Unmarshal(raw, &arr); err != nil || arr == nil {
		return nil, false
	}
	if len(*arr) < 1 || len(*arr) > max {
		return nil, false
	}
	for _, s := range *arr {
		if s == "" || store.JSUtf16Len(s) > 64 {
			return nil, false
		}
	}
	return *arr, true
}

// serveArchiveDone: POST /api/projects/:projectId/devtasks/archive-done.
func (reg *Registry) serveArchiveDone(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, code, err := reg.store.ArchiveDoneDevTasks(r.Context(), user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: archive-done", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"archived":`+strconv.Itoa(n)+`}`))
	reg.notifyWrite()
}

// serveClearDone: POST /api/projects/:projectId/devtasks/clear-done.
func (reg *Registry) serveClearDone(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, code, err := reg.store.ClearDoneDevTasks(r.Context(), user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: clear-done", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"deleted":`+strconv.Itoa(n)+`}`))
	reg.notifyWrite()
}

// serveTaskTagAdd: POST /api/devtasks/:id/tags {name, color?}.
func (reg *Registry) serveTaskTagAdd(w http.ResponseWriter, r *http.Request, taskID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	name, present, ok := trimmedString(m, "name")
	if !ok || !present || name == "" || store.JSUtf16Len(name) > 60 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	color := ""
	if raw, present := m["color"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !hexColorOK(*s) {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		color = *s
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	tagID, code, err := reg.store.AddTaskTag(r.Context(), user, taskID, name, color, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: add task tag", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(tagID) + `}`})
	reg.notifyWrite()
}

// serveTaskTagRemove: DELETE /api/devtasks/:id/tags/:tagId.
func (reg *Registry) serveTaskTagRemove(w http.ResponseWriter, r *http.Request, taskID, tagID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.RemoveTaskTag(r.Context(), user, taskID, tagID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: remove task tag", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveTaskDepAdd: POST /api/devtasks/:id/deps {blocker_id}.
func (reg *Registry) serveTaskDepAdd(w http.ResponseWriter, r *http.Request, taskID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	blocker, present, ok := reqStringField(m, "blocker_id", 64)
	if !ok || !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	existing, code, err := reg.store.AddTaskDep(r.Context(), user, taskID, blocker, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: add task dep", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	if existing {
		serveWriteJSON(w, writeOK(`{"ok":true,"existing":true}`))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true}`})
	reg.notifyWrite()
}

// serveTaskDepRemove: DELETE /api/devtasks/:id/deps/:blockerId.
func (reg *Registry) serveTaskDepRemove(w http.ResponseWriter, r *http.Request, taskID, blockerID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.RemoveTaskDep(r.Context(), user, taskID, blockerID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: remove task dep", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// reqStringField reads one required non-null string field ≤ max.
func reqStringField(m map[string]json.RawMessage, key string, max int) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false, false
	}
	if store.JSUtf16Len(*s) > max {
		return "", false, false
	}
	return *s, true, true
}

// hexColorOK ports hexColorSchema: /^#[0-9a-fA-F]{6}$/.
func hexColorOK(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// jsonUnmarshalPtr decodes one raw JSON value into a *string-shaped target
// (nil = an explicit JSON null).
func jsonUnmarshalPtr(raw json.RawMessage, target **string) error {
	return json.Unmarshal(raw, target)
}

// ---------------------------------------------------------------- Lookup

// lookupWrites owns the S16 write surface (spec §15A row S16 + §9.2):
// every devtask write, the task tag/dep links, and the labels family —
// ONLY on a WARM mirror (a cold mirror falls through to the live server,
// exactly like the reads) and never for an htmx arm (the settings page's
// chips fragment is a web-page surface).
//
// Path ownership is grammar-precise: the sub-resource routes parse their
// own ids, a malformed shape (an empty id, a stray slash) is not owned —
// the server's own 404/400 is the contract (the S15 malformed-id rule).
func (reg *Registry) lookupWrites(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	wrap := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}
	if r.Header.Get("HX-Request") != "" && !(path == "/api/tags" || strings.HasPrefix(path, "/api/tags/")) {
		return nil, false // fragments are web-page surfaces (Lane C) — EXCEPT
		// the tags chips family (M25c: the settings page's #taglist arms close
		// the S16 round's own NOT-owned gap — GET's chips arm + the chips'
		// hx-delete re-render; the create form stays the wire's PINNED
		// 201-JSON swap into #taglist, D-169 — never a web fix)
	}

	// ---- the labels family (/api/tags…) ----
	if path == "/api/tags" {
		switch r.Method {
		case http.MethodGet:
			if !warm {
				return nil, false
			}
			return wrap(reg.serveTagsList)
		case http.MethodPost:
			if !warm {
				return nil, false
			}
			return wrap(reg.serveTagCreate)
		}
		return nil, false
	}
	if strings.HasPrefix(path, "/api/tags/") && strings.HasSuffix(path, "/merge") && r.Method == http.MethodPost {
		if !warm {
			return nil, false
		}
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/tags/"), "/merge")
		if id == "" || strings.Contains(id, "/") {
			return nil, false
		}
		return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTagMerge(w, r, id) })
	}
	if strings.HasPrefix(path, "/api/tags/") {
		if !warm {
			return nil, false
		}
		rest := strings.TrimPrefix(path, "/api/tags/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		switch {
		case r.Method == http.MethodPatch:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTagPatch(w, r, rest) })
		case r.Method == http.MethodDelete:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTagDelete(w, r, rest) })
		}
		return nil, false
	}

	// ---- the devtask links (/api/devtasks/:id/tags|deps…) ----
	if strings.HasPrefix(path, "/api/devtasks/") {
		rest := strings.TrimPrefix(path, "/api/devtasks/")
		if rest == "" {
			return nil, false
		}
		if strings.Contains(rest, "/tags/") && r.Method == http.MethodDelete {
			parts := strings.SplitN(rest, "/tags/", 2)
			if parts[0] == "" || parts[1] == "" || strings.Contains(parts[1], "/") {
				return nil, false
			}
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTaskTagRemove(w, r, parts[0], parts[1]) })
		}
		if rest[len(rest)-1] == '/' {
			return nil, false // a trailing slash is not a grammar we own
		}
		if strings.HasSuffix(rest, "/tags") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/tags")
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTaskTagAdd(w, r, id) })
		}
		if strings.HasSuffix(rest, "/deps") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/deps")
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTaskDepAdd(w, r, id) })
		}
		if strings.Contains(rest, "/deps/") && r.Method == http.MethodDelete {
			parts := strings.SplitN(rest, "/deps/", 2)
			if parts[0] == "" || parts[1] == "" || strings.Contains(parts[1], "/") {
				return nil, false
			}
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveTaskDepRemove(w, r, parts[0], parts[1]) })
		}
		switch r.Method {
		case http.MethodPatch:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveDevTaskPatch(w, r, rest) })
		case http.MethodDelete:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveDevTaskDelete(w, r, rest) })
		}
		return nil, false
	}

	// ---- the project-scoped task writes (/api/projects/:id/devtasks…) ----
	if strings.HasPrefix(path, "/api/projects/") && strings.Contains(path, "/devtasks") {
		rest := strings.TrimPrefix(path, "/api/projects/")
		var projectID, tail string
		if i := strings.Index(rest, "/devtasks"); i > 0 {
			projectID, tail = rest[:i], rest[i+len("/devtasks"):]
		} else {
			return nil, false
		}
		if projectID == "" || strings.Contains(projectID, "/") {
			return nil, false
		}
		switch {
		case tail == "" && r.Method == http.MethodPost:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveDevTaskCreate(w, r, projectID) })
		case tail == "/reorder" && r.Method == http.MethodPost:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveDevTaskReorder(w, r, projectID) })
		case tail == "/archive-done" && r.Method == http.MethodPost:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveArchiveDone(w, r, projectID) })
		case tail == "/clear-done" && r.Method == http.MethodPost:
			if !warm {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClearDone(w, r, projectID) })
		}
		return nil, false
	}
	return nil, false
}

// SetOnWrite wires the outbox-changed notifier (decision 60's tracker
// re-base): every successful write core fires it, and the shell forwards it
// to the UI as the hibana:outbox event so the badges/count/line repaint from
// the queue's truth. Best-effort by contract — a nil hook (tests) is fine.
func (reg *Registry) SetOnWrite(fn func()) { reg.onWrite = fn }

// notifyWrite fires the outbox-changed hook (never panics the write).
func (reg *Registry) notifyWrite() {
	if reg.onWrite != nil {
		reg.onWrite()
	}
}
