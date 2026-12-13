package localapi

// clients_write.go — M15 (the Tier-3 clients round, part 4): the clients
// family's WRITE handlers at Lane B — the five routes the clients page's
// own htmx arms drive (module.ts:110-253 @ the island pin ec1df37d), the
// outbox enqueue under the PINNED 'task'/'payment' spellings (decision
// 150c), and the response arms the web's own contract demands:
//
//   · the htmx arms (HX-Request) answer 200 + HX-Redirect: /api/clients +
//     an empty text/html body — htmx then navigates the page to /api/clients
//     (the JSON arm — the same landing the live web gives), watch-out (f);
//   · the JSON arms answer the server's own shapes (201 {ok:true,id} on the
//     creates, 200 {ok:true} on the rest);
//   · the parse is the jsonBody port (http.ts:77): application/json → a
//     JSON object; anything else → FORM-ENCODED, every value a STRING —
//     the page's htmx arms send urlencoded bodies, so the numeric-literal
//     grammars (done 0|1, enabled 0|1) honestly fail them exactly as they
//     fail on the live web (the task-toggle and reminders-toggle arms 400
//     on the wire — captured live; the payment toggle and both composers
//     parse: string enums and coerced numbers). The fix is web-first (a
//     future hibana-source round under the shared-feature law); M15
//     reproduces the web's answers byte-for-byte.
//
// COLD START: every write is owned only on a WARM mirror — a cold mirror
// falls through to the live server (the S16 law).

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// fieldsFromRequest is jsonBody's body half (http.ts:77): application/json
// → the JSON object map; any other content type → the FORM body parsed as
// urlencoded pairs, every value a JSON string (Hono's parseBody shape —
// the htmx arms' encoding). An empty body of either kind is an empty map.
func fieldsFromRequest(r *http.Request) (map[string]json.RawMessage, bool) {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		return readJSONObject(r)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWriteBody+1))
	if err != nil || len(body) > maxWriteBody {
		return nil, false
	}
	vals, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, false
	}
	out := make(map[string]json.RawMessage, len(vals))
	for k, v := range vals {
		if len(v) == 0 {
			continue
		}
		// The first value (Hono's parseBody: repeated keys become arrays —
		// no surface sends repeats; the first is the served shape).
		b, merr := json.Marshal(v[0])
		if merr != nil {
			return nil, false
		}
		out[k] = b
	}
	return out, true
}

// reqStringMinMax reads one required string field (z.string().min(n).max(m)):
// present, a string, and within the range.
func reqStringMinMax(m map[string]json.RawMessage, key string, min, max int) (string, bool) {
	raw, present := m[key]
	if !present {
		return "", false
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false
	}
	if len(*s) < min || len(*s) > max {
		return "", false
	}
	return *s, true
}

// optStringMinMax reads one optional string field (absent → ok, not set).
func optStringMinMax(m map[string]json.RawMessage, key string, max int) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false, false
	}
	if len(*s) > max {
		return "", false, false
	}
	return *s, true, true
}

// optLiteral01 reads one optional 0|1 NUMBER field (z.union([z.literal(0),
// z.literal(1)]).optional()): a JSON number exactly 0 or 1. A string '1'
// fails — the web's own grammar, the honest 400 the form arms get.
func optLiteral01(m map[string]json.RawMessage, key string) (int64, bool, bool) {
	raw, present := m[key]
	if !present {
		return 0, false, true
	}
	var n *float64
	if err := json.Unmarshal(raw, &n); err != nil || n == nil {
		return 0, false, false
	}
	if *n != 0 && *n != 1 {
		return 0, false, false
	}
	return int64(*n), true, true
}

// reqLiteral01 reads one REQUIRED 0|1 number field (the reminders grammar:
// z.union([z.literal(0), z.literal(1)]) — absent fails the parse).
func reqLiteral01(m map[string]json.RawMessage, key string) (int64, bool) {
	v, set, ok := optLiteral01(m, key)
	if !ok || !set {
		return 0, false
	}
	return v, true
}

// optEnum reads one optional enum field against the allowed set.
func optEnum(m map[string]json.RawMessage, key string, allowed map[string]bool) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false, false
	}
	if !allowed[*s] {
		return "", false, false
	}
	return *s, true, true
}

// coercedNumber reads z.coerce.number().nonnegative() over both encodings:
// a JSON number, or a string of digits (Number(”) === 0 — the empty form
// input coerces to 0; unparseable → NaN → nonnegative fails). Exotic arms
// (bool/array/object) fail here — outside every served surface's grammar
// (the recorded micro-divergence, this file's header note).
func coercedNumber(m map[string]json.RawMessage, key string) (float64, bool) {
	raw, present := m[key]
	if !present {
		return 0, false
	}
	var n *float64
	if err := json.Unmarshal(raw, &n); err == nil && n != nil {
		if *n < 0 {
			return 0, false
		}
		return *n, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return 0, false
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return 0, true // Number('') === 0
	}
	f, perr := strconv.ParseFloat(t, 64)
	if perr != nil || f < 0 {
		return 0, false
	}
	return f, true
}

var clientPayStatuses = map[string]bool{"pending": true, "paid": true}

// parseClientTaskCreate ports taskSchema (module.ts:18): id? uuid,
// title required 1..300, due_date? iso|null.
func parseClientTaskCreate(m map[string]json.RawMessage) (store.ClientTaskCreateBody, bool) {
	var b store.ClientTaskCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	title, ok := reqStringMinMax(m, "title", 1, 300)
	if !ok {
		return b, false
	}
	b.Title = title
	if b.DueDate, ok = dateField(m, "due_date"); !ok {
		return b, false
	}
	return b, true
}

// parseClientTaskPatch ports taskPatchSchema (module.ts:19): title? 1..300,
// done? 0|1 — each independently optional (the empty body is the no-op).
func parseClientTaskPatch(m map[string]json.RawMessage) (store.ClientTaskPatchBody, bool) {
	var b store.ClientTaskPatchBody
	if raw, present := m["title"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil {
			return b, false
		}
		if len(*s) < 1 || len(*s) > 300 {
			return b, false
		}
		b.Title, b.TitleSet = *s, true
	}
	done, set, ok := optLiteral01(m, "done")
	if !ok {
		return b, false
	}
	if set {
		b.Done, b.DoneSet = done, true
	}
	return b, true
}

// parseClientPaymentCreate ports paymentSchema (module.ts:20) with the
// zod defaults applied (currency 'USD', status 'pending') when absent.
func parseClientPaymentCreate(m map[string]json.RawMessage) (store.ClientPaymentCreateBody, bool) {
	var b store.ClientPaymentCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	label, ok := reqStringMinMax(m, "label", 1, 100)
	if !ok {
		return b, false
	}
	b.Label = label
	amount, ok := coercedNumber(m, "amount")
	if !ok {
		return b, false
	}
	b.Amount = amount
	currency, set, ok := optStringMinMax(m, "currency", 10)
	if !ok {
		return b, false
	}
	if set {
		b.Currency = currency
	} else {
		b.Currency = "USD"
	}
	status, set, ok := optEnum(m, "status", clientPayStatuses)
	if !ok {
		return b, false
	}
	if set {
		b.Status = status
	} else {
		b.Status = "pending"
	}
	return b, true
}

// parseClientPaymentPatch ports the payments PATCH grammar ({status?}).
func parseClientPaymentPatch(m map[string]json.RawMessage) (store.ClientPaymentPatchBody, bool) {
	var b store.ClientPaymentPatchBody
	status, set, ok := optEnum(m, "status", clientPayStatuses)
	if !ok {
		return b, false
	}
	if set {
		b.Status, b.StatusSet = status, true
	}
	return b, true
}

// serveHtmxWriteOK answers a VALID htmx write exactly as the server's
// routes do: 200, HX-Redirect /api/clients, an empty text/html body —
// htmx then navigates to /api/clients (the page's own contract).
func serveHtmxWriteOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("HX-Redirect", "/api/clients")
	w.WriteHeader(http.StatusOK)
}

// isHtmxRequest is the web's isHtmx (http.ts:8): truthy HX-Request.
func isHtmxRequest(r *http.Request) bool { return r.Header.Get("HX-Request") != "" }

// ---- the handlers ----------------------------------------------------------

// serveClientTaskCreate: POST /api/projects/:projectId/tasks.
func (reg *Registry) serveClientTaskCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseClientTaskCreate(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateClientTask(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create client task", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(res.ID) + `}`})
	reg.notifyWrite()
}

// serveClientTaskPatch: PATCH /api/tasks/:id.
func (reg *Registry) serveClientTaskPatch(w http.ResponseWriter, r *http.Request, taskID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseClientTaskPatch(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchClientTask(r.Context(), user, taskID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch client task", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveClientTaskDelete: DELETE /api/tasks/:id — the {ok:true} contract.
func (reg *Registry) serveClientTaskDelete(w http.ResponseWriter, r *http.Request, taskID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.DeleteClientTask(r.Context(), user, taskID)
	if err != nil {
		http.Error(w, "localapi: delete client task", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveClientPaymentCreate: POST /api/projects/:projectId/payments.
func (reg *Registry) serveClientPaymentCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseClientPaymentCreate(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateClientPayment(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create client payment", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(res.ID) + `}`})
	reg.notifyWrite()
}

// serveClientPaymentPatch: PATCH /api/payments/:id.
func (reg *Registry) serveClientPaymentPatch(w http.ResponseWriter, r *http.Request, paymentID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseClientPaymentPatch(fields)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchClientPayment(r.Context(), user, paymentID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch client payment", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveClientPaymentDelete: DELETE /api/payments/:id — the {ok:true} contract.
func (reg *Registry) serveClientPaymentDelete(w http.ResponseWriter, r *http.Request, paymentID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.DeleteClientPayment(r.Context(), user, paymentID)
	if err != nil {
		http.Error(w, "localapi: delete client payment", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveClientReminders: POST /api/projects/:projectId/reminders — the
// reminders toggle; the outbox op rides the existing project.patch family.
func (reg *Registry) serveClientReminders(w http.ResponseWriter, r *http.Request, projectID string) {
	fields, ok := fieldsFromRequest(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	enabled, ok := reqLiteral01(fields, "enabled")
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.SetClientReminders(r.Context(), user, projectID, enabled, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: set client reminders", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if isHtmxRequest(r) {
		serveHtmxWriteOK(w)
		reg.notifyWrite()
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// lookupClientsWrites owns the clients family's five write routes on a
// warm mirror — BOTH arms (htmx and JSON): the clients page is a BUNDLED
// island document, so its fragment-shaped writes are bundled-page surfaces
// (the S24 sparks exception class), unlike the kanban family whose writes
// are fetch-driven JSON (lookupWrites declines HX-Request for that reason).
func (reg *Registry) lookupClientsWrites(r *http.Request, path string) (http.Handler, bool) {
	if !reg.store.MirrorWarm(r.Context()) {
		return nil, false // the S16 cold-start law
	}
	wrap := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}
	// POST /api/projects/:projectId/tasks
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/tasks") && r.Method == http.MethodPost {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/tasks")
		if id != "" && !strings.Contains(id, "/") {
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientTaskCreate(w, r, id) })
		}
		return nil, false
	}
	// POST /api/projects/:projectId/payments
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/payments") && r.Method == http.MethodPost {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/payments")
		if id != "" && !strings.Contains(id, "/") {
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientPaymentCreate(w, r, id) })
		}
		return nil, false
	}
	// POST /api/projects/:projectId/reminders
	if strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/reminders") && r.Method == http.MethodPost {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/projects/"), "/reminders")
		if id != "" && !strings.Contains(id, "/") {
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientReminders(w, r, id) })
		}
		return nil, false
	}
	// PATCH + DELETE /api/tasks/:id
	if strings.HasPrefix(path, "/api/tasks/") {
		id := strings.TrimPrefix(path, "/api/tasks/")
		if id != "" && !strings.Contains(id, "/") {
			switch r.Method {
			case http.MethodPatch:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientTaskPatch(w, r, id) })
			case http.MethodDelete:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientTaskDelete(w, r, id) })
			}
		}
		return nil, false
	}
	// PATCH + DELETE /api/payments/:id
	if strings.HasPrefix(path, "/api/payments/") {
		id := strings.TrimPrefix(path, "/api/payments/")
		if id != "" && !strings.Contains(id, "/") {
			switch r.Method {
			case http.MethodPatch:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientPaymentPatch(w, r, id) })
			case http.MethodDelete:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveClientPaymentDelete(w, r, id) })
			}
		}
		return nil, false
	}
	return nil, false
}
