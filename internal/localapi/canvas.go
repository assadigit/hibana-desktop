package localapi

// canvas.go — M17 (the canvas/whiteboard round, the Lane B arms — the
// M14/M15 shape over the v11 mirror): the canvas family's FOUR routes owned
// on a warm mirror:
//
//   - GET /api/canvas           the viewport read (core/canvas.ts:53's
//                                arithmetic ported verbatim: the finite-
//                                check fallback for garbage bounds — the
//                                P1.5 F-L4 fix — the deleted=0 filter, the
//                                z_index/created_at order);
//   - GET /api/canvas/full      the whole board + serverUpdatedAt (MAX —
//                                null over an empty board, the route's own
//                                c.json key order);
//   - POST /api/canvas/sync      THE WRITE (watch-out (b)'s own answer): the
//                                zod grammar ported per-element (AP-34: the
//                                array validated element-BY-element, the
//                                rejects counted as skipped, ONE bad element
//                                never 400s the batch), the newest-per-id
//                                dedupe, the store's CanvasSyncLocal (the
//                                LWW apply + the per-element outbox ops in
//                                one tx) — the page's own queue.js keeps its
//                                VERBATIM contract inside the window (the
//                                flush 200s, the IndexedDB queue clears, the
//                                badge shows Saved; the server round-trip
//                                rides the desktop's own outbox drain);
//   - POST /api/canvas/elements/:id/promote — deliberately NOT OWNED: the
//                                web's own page never queues the promote
//                                (canvas.js sends it direct — an online
//                                action by the web's own design); the
//                                desktop matches the web 1:1 (Lane C).
//
// THE COLD-MIRROR DECLINE (the S16 law): every arm falls through to the
// live server when the mirror is cold — first-run behavior stays the
// server's own. The sync POST's HX-Request variant declines too (the
// route's toast arm is a web-only affordance the page itself never sends).

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// lookupCanvas owns the canvas family's arms on a warm mirror.
func (reg *Registry) lookupCanvas(r *http.Request, path string) (http.Handler, bool) {
	if r.Method != http.MethodGet || !reg.store.MirrorWarm(r.Context()) {
		if r.Method == http.MethodPost && reg.store.MirrorWarm(r.Context()) {
			return reg.lookupCanvasSync(r, path)
		}
		return nil, false
	}
	switch {
	case path == "/api/canvas":
		return http.HandlerFunc(reg.serveCanvasViewport), true
	case path == "/api/canvas/full":
		return http.HandlerFunc(reg.serveCanvasFull), true
	}
	return nil, false
}

// lookupCanvasSync owns POST /api/canvas/sync (never the htmx toast arm).
func (reg *Registry) lookupCanvasSync(r *http.Request, path string) (http.Handler, bool) {
	if path != "/api/canvas/sync" || r.Method != http.MethodPost {
		return nil, false
	}
	if r.Header.Get("HX-Request") != "" {
		return nil, false // the route's toast arm is a web-only affordance
	}
	return http.HandlerFunc(reg.serveCanvasSync), true
}

// ---------------------------------------------------------------- the reads

// canvasCols is the server's SELECT * physical column order (0005's base +
// the ALTER-appended columns in migration order: board 0009, font_size
// 0013, locked 0024, angle 0049, text_align 0055) — the JSON key order the
// live c.json emits, which the differential pins byte-exact.
const canvasCols = `id, user_id, type, x, y, width, height, color, content,
        promoted_project_id, z_index, deleted, created_at, updated_at, board,
        font_size, locked, angle, text_align`

// canvasRow is one element read in the server's own column order.
type canvasRow struct {
	ID, UserID, Type string
	X, Y             float64
	Width, Height    *float64
	Color, Content   string
	Promoted         *string
	ZIndex           int64
	Deleted          int64
	CreatedAt        string
	UpdatedAt        string
	Board            string
	FontSize         *int64
	Locked           int64
	Angle            *float64
	TextAlign        *string
}

// canvasJSON renders one row as the server's c.json does (the column order
// above; nil NULLs render null; the numbers through jsNumber — the wire
// bytes JSON.stringify emits).
func canvasJSON(r *canvasRow) string {
	var b strings.Builder
	b.WriteString(`{"id":`)
	b.WriteString(jsonStr(r.ID))
	b.WriteString(`,"user_id":`)
	b.WriteString(jsonStr(r.UserID))
	b.WriteString(`,"type":`)
	b.WriteString(jsonStr(r.Type))
	b.WriteString(`,"x":`)
	b.WriteString(jsNumber(r.X))
	b.WriteString(`,"y":`)
	b.WriteString(jsNumber(r.Y))
	b.WriteString(`,"width":`)
	b.WriteString(canNumPtr(r.Width))
	b.WriteString(`,"height":`)
	b.WriteString(canNumPtr(r.Height))
	b.WriteString(`,"color":`)
	b.WriteString(jsonStr(r.Color))
	b.WriteString(`,"content":`)
	b.WriteString(jsonStr(r.Content))
	b.WriteString(`,"promoted_project_id":`)
	b.WriteString(canStrPtr(r.Promoted))
	b.WriteString(`,"z_index":`)
	b.WriteString(jsNumber(float64(r.ZIndex)))
	b.WriteString(`,"deleted":`)
	b.WriteString(jsNumber(float64(r.Deleted)))
	b.WriteString(`,"created_at":`)
	b.WriteString(jsonStr(r.CreatedAt))
	b.WriteString(`,"updated_at":`)
	b.WriteString(jsonStr(r.UpdatedAt))
	b.WriteString(`,"board":`)
	b.WriteString(jsonStr(r.Board))
	b.WriteString(`,"font_size":`)
	if r.FontSize != nil {
		b.WriteString(jsNumber(float64(*r.FontSize)))
	} else {
		b.WriteString("null")
	}
	b.WriteString(`,"locked":`)
	b.WriteString(jsNumber(float64(r.Locked)))
	b.WriteString(`,"angle":`)
	b.WriteString(canNumPtr(r.Angle))
	b.WriteString(`,"text_align":`)
	b.WriteString(canStrPtr(r.TextAlign))
	b.WriteString("}")
	return b.String()
}

func canNumPtr(v *float64) string {
	if v == nil {
		return "null"
	}
	return jsNumber(*v)
}

func canStrPtr(v *string) string {
	if v == nil {
		return "null"
	}
	return jsonStr(*v)
}

// numFloat reads a float from a decoded JSON value (the driver's int64 or
// float64 — SQLite's REAL columns decode either way).
func numFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	}
	return 0, false
}

// numPtr reads a nullable float column.
func numPtr(v any) *float64 {
	if n, ok := numFloat(v); ok {
		return &n
	}
	return nil
}

// canvasRows reads the board's live rows (deleted=0) in the route's own
// ORDER BY z_index, created_at.
func (reg *Registry) canvasRows(ctx context.Context, where string, args []any) ([]canvasRow, error) {
	rows, err := reg.store.RawQueryAll(ctx, `SELECT `+canvasCols+` FROM canvas_elements `+where+` ORDER BY z_index, created_at`, args)
	if err != nil {
		return nil, err
	}
	out := make([]canvasRow, 0, len(rows))
	for _, v := range rows {
		var r canvasRow
		var ok bool
		if r.ID, ok = v["id"].(string); !ok {
			continue
		}
		r.UserID, _ = v["user_id"].(string)
		r.Type, _ = v["type"].(string)
		r.X, _ = numFloat(v["x"])
		r.Y, _ = numFloat(v["y"])
		r.Width = numPtr(v["width"])
		r.Height = numPtr(v["height"])
		r.Color, _ = v["color"].(string)
		r.Content, _ = v["content"].(string)
		if s, ok := v["promoted_project_id"].(string); ok {
			r.Promoted = &s
		}
		if n, ok := numFloat(v["z_index"]); ok {
			r.ZIndex = int64(n)
		}
		if n, ok := numFloat(v["deleted"]); ok {
			r.Deleted = int64(n)
		}
		r.CreatedAt, _ = v["created_at"].(string)
		r.UpdatedAt, _ = v["updated_at"].(string)
		r.Board, _ = v["board"].(string)
		if n, ok := v["font_size"].(int64); ok {
			r.FontSize = &n
		} else if n, ok := numFloat(v["font_size"]); ok {
			i := int64(n)
			r.FontSize = &i
		}
		if n, ok := numFloat(v["locked"]); ok {
			r.Locked = int64(n)
		}
		r.Angle = numPtr(v["angle"])
		if s, ok := v["text_align"].(string); ok {
			r.TextAlign = &s
		}
		out = append(out, r)
	}
	return out, nil
}

// serveCanvasFull is GET /api/canvas/full?board= (the whole live board +
// serverUpdatedAt — MAX over the board, null over empty).
func (reg *Registry) serveCanvasFull(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	board := "canvas"
	if r.URL.Query().Get("board") == "notebook" {
		board = "notebook"
	}
	rows, err := reg.canvasRows(ctx, `WHERE user_id = ? AND board = ? AND deleted = 0`, []any{user, board})
	if err != nil {
		http.Error(w, "localapi: canvas full read", http.StatusInternalServerError)
		return
	}
	maxStamp, _ := reg.store.CanvasMaxUpdated(ctx, user, board)
	var b strings.Builder
	b.WriteString(`{"elements":[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(canvasJSON(&rows[i]))
	}
	b.WriteString(`],"serverUpdatedAt":`)
	if maxStamp == "" {
		b.WriteString("null")
	} else {
		b.WriteString(jsonStr(maxStamp))
	}
	b.WriteString("}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// serveCanvasViewport is GET /api/canvas?board=&minX=&maxX=&minY=&maxY= (the
// viewport arithmetic, the P1.5 finite-check fallback ported verbatim).
func (reg *Registry) serveCanvasViewport(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	q := r.URL.Query()
	board := "canvas"
	if q.Get("board") == "notebook" {
		board = "notebook"
	}
	// num() ports the route's own helper VERBATIM (JS Number semantics:
	// whitespace-trimmed — '' and ' ' are 0, NOT the fallback; only a true
	// NaN (garbage) falls back to the open defaults — the F-L4 fix).
	num := func(name string, dflt float64) float64 {
		raw := q.Get(name)
		if raw == "" {
			return dflt
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return 0 // Number(' ' / '\t') === 0 — the trimmed-empty arm
		}
		n, err := strconv.ParseFloat(trimmed, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return dflt
		}
		return n
	}
	maxX, minX, maxY, minY := num("maxX", 1e9), num("minX", -1e9), num("maxY", 1e9), num("minY", -1e9)
	rows, err := reg.canvasRows(ctx, `WHERE user_id = ? AND board = ? AND deleted = 0 AND
                x < ? AND x + COALESCE(width, 0) > ? AND y < ? AND y + COALESCE(height, 0) > ?`,
		[]any{user, board, maxX, minX, maxY, minY})
	if err != nil {
		http.Error(w, "localapi: canvas viewport read", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	b.WriteString(`{"elements":[`)
	for i := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(canvasJSON(&rows[i]))
	}
	b.WriteString("]}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// ------------------------------------------------------------- the write arm

// canvasTypes is the 8-type enum (0005 + 0023/0032/0036 — the zod's own set).
var canvasTypes = map[string]bool{
	"note": true, "stroke": true, "image": true, "frame": true,
	"shape": true, "comment": true, "block": true, "sticky": true,
}

// canvasAligns is text_align's enum (0055).
var canvasAligns = map[string]bool{"left": true, "center": true, "right": true}

// serveCanvasSync is POST /api/canvas/sync — the zod grammar ported
// per-element (AP-34), the newest-per-id dedupe, CanvasSyncLocal's LWW
// apply + the outbox ops, and the route's own response shape.
func (reg *Registry) serveCanvasSync(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	var body struct {
		Elements []json.RawMessage `json:"elements"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Elements == nil {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	if len(body.Elements) > 500 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}

	// The per-element tolerance: validate one by one; the rejects count as
	// skipped and NEVER poison the batch (the old whole-array shape 400'd
	// EVERY queued edit over one unsaveable element — AP-34's own lesson).
	byNewest := map[string]store.CanvasElement{}
	var order []string
	skipped := 0
	for _, raw := range body.Elements {
		el, ok := parseCanvasElement(raw)
		if !ok {
			skipped++
			continue
		}
		if cur, okSeen := byNewest[el.ID]; okSeen && el.UpdatedAt <= cur.UpdatedAt {
			continue
		}
		if _, okSeen := byNewest[el.ID]; !okSeen {
			order = append(order, el.ID)
		}
		byNewest[el.ID] = el
	}

	var els []store.CanvasElement
	for _, id := range order {
		els = append(els, byNewest[id])
	}
	res, err := reg.store.CanvasSyncLocal(ctx, user, els)
	if err != nil {
		http.Error(w, "localapi: canvas sync", http.StatusInternalServerError)
		return
	}
	res.Skipped += skipped
	reg.notifyWrite()

	var b strings.Builder
	b.WriteString(`{"ok":true,"applied":`)
	if len(res.Applied) == 0 {
		b.WriteString("[]")
	} else {
		b.WriteString(`["`)
		b.WriteString(strings.Join(res.Applied, `","`))
		b.WriteString(`"]`)
	}
	b.WriteString(`,"skipped":`)
	b.WriteString(jsNumber(float64(res.Skipped)))
	b.WriteString(`,"serverUpdatedAt":`)
	if res.ServerUpdatedAt == "" {
		b.WriteString("null")
	} else {
		b.WriteString(jsonStr(res.ServerUpdatedAt))
	}
	b.WriteString("}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// parseCanvasElement ports elementSchema field-for-field (the defaults
// apply only on ABSENT keys — null fails the non-nullable fields, the
// server's own zod behavior; angle is a NUMBER: the pages' serializer sends
// Math.round(obj.angle || 0) and a null silently skips the element under
// AP-34 — the harness's own recorded find).
func parseCanvasElement(raw json.RawMessage) (store.CanvasElement, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return store.CanvasElement{}, false
	}
	var el store.CanvasElement
	get := func(k string) (json.RawMessage, bool) { v, ok := m[k]; return v, ok }

	// id: uuidSchema — the shape check the harness itself exercises.
	idv, ok := get("id")
	if !ok {
		return store.CanvasElement{}, false
	}
	if err := json.Unmarshal(idv, &el.ID); err != nil || !looksUUID(el.ID) {
		return store.CanvasElement{}, false
	}
	tv, ok := get("type")
	if !ok {
		return store.CanvasElement{}, false
	}
	if err := json.Unmarshal(tv, &el.Type); err != nil || !canvasTypes[el.Type] {
		return store.CanvasElement{}, false
	}
	for name, dst := range map[string]*float64{"x": &el.X, "y": &el.Y} {
		v, ok := get(name)
		if !ok {
			return store.CanvasElement{}, false
		}
		if err := json.Unmarshal(v, dst); err != nil {
			return store.CanvasElement{}, false
		}
	}
	el.Width = optNum(m, "width")
	el.Height = optNum(m, "height")

	// color: max 20, default '#fef08a'.
	if v, ok := get("color"); ok {
		if err := json.Unmarshal(v, &el.Color); err != nil || len(el.Color) > 20 {
			return store.CanvasElement{}, false
		}
	} else {
		el.Color = "#fef08a"
	}
	// content: max 10_000, default ''.
	if v, ok := get("content"); ok {
		if err := json.Unmarshal(v, &el.Content); err != nil {
			return store.CanvasElement{}, false
		}
		if len([]rune(el.Content)) > 10_000 {
			return store.CanvasElement{}, false
		}
	} else {
		el.Content = ""
	}
	// font_size: int 6..400, nullable, absent = null.
	if v, ok := get("font_size"); ok {
		if err := json.Unmarshal(v, &el.FontSize); err != nil {
			return store.CanvasElement{}, false
		}
		if el.FontSize != nil && (*el.FontSize < 6 || *el.FontSize > 400) {
			return store.CanvasElement{}, false
		}
	}
	// text_align: the enum, nullable, absent = null.
	if v, ok := get("text_align"); ok {
		if err := json.Unmarshal(v, &el.TextAlign); err != nil {
			return store.CanvasElement{}, false
		}
		if el.TextAlign != nil && !canvasAligns[*el.TextAlign] {
			return store.CanvasElement{}, false
		}
	}
	// board: enum, default 'canvas'.
	if v, ok := get("board"); ok {
		if err := json.Unmarshal(v, &el.Board); err != nil || (el.Board != "canvas" && el.Board != "notebook") {
			return store.CanvasElement{}, false
		}
	} else {
		el.Board = "canvas"
	}
	// promoted_project_id: uuid, nullable, absent = null.
	if v, ok := get("promoted_project_id"); ok {
		if err := json.Unmarshal(v, &el.PromotedProject); err != nil {
			return store.CanvasElement{}, false
		}
		if el.PromotedProject != nil && !looksUUID(*el.PromotedProject) {
			return store.CanvasElement{}, false
		}
	}
	// z_index: int, default 0.
	if v, ok := get("z_index"); ok {
		if err := json.Unmarshal(v, &el.ZIndex); err != nil {
			return store.CanvasElement{}, false
		}
	} else {
		el.ZIndex = 0
	}
	// deleted/locked: 0|1 literals.
	if v, ok := get("deleted"); ok {
		if err := json.Unmarshal(v, &el.Deleted); err != nil || (el.Deleted != 0 && el.Deleted != 1) {
			return store.CanvasElement{}, false
		}
	} else {
		el.Deleted = 0
	}
	if v, ok := get("locked"); ok {
		if err := json.Unmarshal(v, &el.Locked); err != nil || (el.Locked != 0 && el.Locked != 1) {
			return store.CanvasElement{}, false
		}
	} else {
		el.Locked = 0
	}
	// angle: -3600..3600, default 0 — a NUMBER (never null).
	if v, ok := get("angle"); ok {
		if err := json.Unmarshal(v, &el.Angle); err != nil {
			return store.CanvasElement{}, false
		}
		if el.Angle == nil || *el.Angle < -3600 || *el.Angle > 3600 {
			return store.CanvasElement{}, false
		}
	} else {
		zero := 0.0
		el.Angle = &zero
	}
	// created_at: optional string; updated_at: required, max 40.
	if v, ok := get("created_at"); ok {
		if err := json.Unmarshal(v, &el.CreatedAt); err != nil {
			return store.CanvasElement{}, false
		}
	}
	uv, ok := get("updated_at")
	if !ok {
		return store.CanvasElement{}, false
	}
	if err := json.Unmarshal(uv, &el.UpdatedAt); err != nil || el.UpdatedAt == "" || len(el.UpdatedAt) > 40 {
		return store.CanvasElement{}, false
	}
	return el, true
}

// optNum reads a nullable-optional number field.
func optNum(m map[string]json.RawMessage, key string) *float64 {
	v, ok := m[key]
	if !ok {
		return nil
	}
	var n *float64
	if err := json.Unmarshal(v, &n); err != nil {
		return nil
	}
	return n
}

// looksUUID checks the uuid shape (8-4-4-4-12 hex — the zod's own grammar,
// the harness's own lesson).
func looksUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
			if !isHex {
				return false
			}
		}
	}
	return true
}
