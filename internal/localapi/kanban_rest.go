package localapi

// kanban_rest.go — the S17 Lane B endpoints (spec §15A row S17, §6.2 lane
// 3): the Kanban REST families' handlers — the sprint family (create/patch/
// lifecycle + the doc read), the strategies, the categories (the global
// library + the per-project set), the archives shelf (list/restore/delete),
// the screenshots (list + the metadata arms), and the project family
// (create/patch/lifecycle). The parity sources (hibana-source at SYNC_REF):
//
//      src/routes/devboard/sprints.ts      the sprint family
//      src/routes/devboard/strategies.ts   the strategies
//      src/routes/categories.ts            the categories + the per-project set
//      src/routes/devboard/misc.ts:38      the S152 inline create-and-enable
//      src/routes/devboard/archives.ts     the shelf
//      src/routes/core/media.ts            the screenshots (metadata arms only)
//      src/routes/projects/index.ts        the project family
//
// The zod grammars are ported field-for-field (the whole-parse failure =
// invalid_input; the nullish emoji fields keep absent/null/value distinct).
// COLD START: every endpoint here is owned only on a WARM mirror (the
// lookupWrites gate); GET /api/projects/:id is NOT registered (decision 66
// — RECON §17.6 reclassifies it ONLINE: the detail payload folds four
// tables the mirror does not carry).

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// ------------------------------------------------------------- the parsers

// emojiField reads one nullish emoji field (sprintEmoji/strategyEmoji:
// z.string().trim().max(16).regex(EMOJI_TOKEN_RE).nullish() — the emoji
// token regex is one to eight pictographic characters; the local API accepts
// the same shapes Date-adjacent surfaces send and relies on the trim+cap;
// the full \p{Extended_Pictographic} class is the server's own validation).
func emojiField(m map[string]json.RawMessage, key string) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	v := strings.TrimSpace(f.Value)
	if len(v) == 0 || store.JSUtf16Len(v) > 16 {
		return store.OptField{}, false
	}
	return store.OptField{Present: true, Value: v}, true
}

// parseSprintCreate ports createSprintSchema + sprintRangeOk.
func parseSprintCreate(m map[string]json.RawMessage) (store.SprintCreateBody, bool) {
	var b store.SprintCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	name, present, ok := trimmedString(m, "name")
	if !ok {
		return b, false
	}
	if present && (name == "" || store.JSUtf16Len(name) > 80) {
		return b, false
	}
	b.Name = name
	version, present, ok := trimmedString(m, "version")
	if !ok {
		return b, false
	}
	if present && (version == "" || store.JSUtf16Len(version) > 40) {
		return b, false
	}
	b.Version = version
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 100_000 {
			return b, false
		}
		b.Description = *s
		b.DescriptionPresent = true
	}
	var sok bool
	if b.Emoji, sok = emojiField(m, "emoji"); !sok {
		return b, false
	}
	if b.DueAt, sok = dateField(m, "due_at"); !sok {
		return b, false
	}
	if b.StartedAt, sok = dateField(m, "started_at"); !sok {
		return b, false
	}
	if b.EndedAt, sok = dateField(m, "ended_at"); !sok {
		return b, false
	}
	if b.StrategyID, sok = idField(m, "strategy_id"); !sok {
		return b, false
	}
	// sprintRangeOk: only when BOTH edges are strings.
	if b.StartedAt.Present && !b.StartedAt.IsNull && b.EndedAt.Present && !b.EndedAt.IsNull {
		if !dateAfter(b.EndedAt.Value, b.StartedAt.Value) {
			return b, false
		}
	}
	return b, true
}

// parseSprintPatch ports updateSprintSchema.
func parseSprintPatch(m map[string]json.RawMessage) (store.SprintPatchBody, bool) {
	var b store.SprintPatchBody
	name, present, ok := trimmedString(m, "name")
	if !ok {
		return b, false
	}
	if present && (name == "" || store.JSUtf16Len(name) > 80) {
		return b, false
	}
	b.Name = name
	b.NamePresent = present
	var sok bool
	if b.Version, sok = optFieldMax(m, "version", 40); !sok {
		return b, false
	}
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 100_000 {
			return b, false
		}
		b.Description = store.OptField{Present: true, Value: *s}
	}
	if b.Emoji, sok = emojiField(m, "emoji"); !sok {
		return b, false
	}
	if b.DueAt, sok = dateField(m, "due_at"); !sok {
		return b, false
	}
	if b.StartedAt, sok = dateField(m, "started_at"); !sok {
		return b, false
	}
	if b.EndedAt, sok = dateField(m, "ended_at"); !sok {
		return b, false
	}
	if b.StrategyID, sok = idField(m, "strategy_id"); !sok {
		return b, false
	}
	return b, true
}

// optFieldMax reads one optional string ≤ max (nullable = explicit clear).
func optFieldMax(m map[string]json.RawMessage, key string, max int) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	v := strings.TrimSpace(f.Value)
	if v == "" || store.JSUtf16Len(v) > max {
		return store.OptField{}, false
	}
	return store.OptField{Present: true, Value: v}, true
}

var strategyStatuses = map[string]bool{"active": true, "paused": true, "completed": true}

// parseStrategyCreate ports createStrategySchema.
func parseStrategyCreate(m map[string]json.RawMessage) (store.StrategyCreateBody, bool) {
	var b store.StrategyCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	name, present, ok := trimmedString(m, "name")
	if !ok || !present || name == "" || store.JSUtf16Len(name) > 80 {
		return b, false
	}
	b.Name = name
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 2000 {
			return b, false
		}
		b.Description = *s
		b.DescPresent = true
	}
	var sok bool
	if b.Emoji, sok = emojiField(m, "emoji"); !sok {
		return b, false
	}
	if b.Priority, sok = enumField(m, "priority", taskPriorities); !sok {
		return b, false
	}
	return b, true
}

// parseStrategyPatch ports updateStrategySchema.
func parseStrategyPatch(m map[string]json.RawMessage) (store.StrategyPatchBody, bool) {
	var b store.StrategyPatchBody
	name, present, ok := trimmedString(m, "name")
	if !ok {
		return b, false
	}
	if present && (name == "" || store.JSUtf16Len(name) > 80) {
		return b, false
	}
	b.Name = name
	b.NamePresent = present
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 2000 {
			return b, false
		}
		if s == nil {
			b.Description = store.OptField{Present: true, IsNull: true}
		} else {
			b.Description = store.OptField{Present: true, Value: *s}
		}
	}
	var sok bool
	if b.Emoji, sok = emojiField(m, "emoji"); !sok {
		return b, false
	}
	if b.Priority, sok = enumField(m, "priority", taskPriorities); !sok {
		return b, false
	}
	if b.Status, sok = enumField(m, "status", strategyStatuses); !sok {
		return b, false
	}
	return b, true
}

// parseCategoryCreate ports createSchema (categories.ts:34): NO trim on the
// raw field (the route trims), the 16-tile pair check rides the core.
func parseCategoryCreate(m map[string]json.RawMessage) (name, fill, ink string, ok bool) {
	n, present, pok := reqStringFieldMax(m, "name", 80)
	if !pok || !present {
		return "", "", "", false
	}
	f, fpresent, fok := reqStringFieldMax(m, "color_fill", 7)
	if !fok || !fpresent {
		return "", "", "", false
	}
	i, ipresent, iok := reqStringFieldMax(m, "color_text", 7)
	if !iok || !ipresent {
		return "", "", "", false
	}
	return n, f, i, true
}

// reqStringFieldMax reads one required non-null string ≤ max (no trim).
func reqStringFieldMax(m map[string]json.RawMessage, key string, max int) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > max {
		return "", false, false
	}
	return *s, true, true
}

// parseProjectCreate ports createProjectSchema (validation/schemas.ts:34).
func parseProjectCreate(m map[string]json.RawMessage) (store.ProjectCreateBody, bool) {
	var b store.ProjectCreateBody
	if raw, present := m["id"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return b, false
		}
		b.ID = *s
	}
	title, present, ok := reqStringFieldMax(m, "title", 200)
	if !ok || !present || title == "" {
		return b, false
	}
	b.Title = title
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 2000 {
			return b, false
		}
		b.Description = *s
	}
	var sok bool
	if b.Type, sok = enumField(m, "type", map[string]bool{"personal": true, "client": true, "learning": true}); !sok {
		return b, false
	}
	if b.Status, sok = projectStatusIn(m, "status"); !sok {
		return b, false
	}
	if raw, present := m["tags"]; present {
		var arr *[]map[string]json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil || arr == nil || len(*arr) > 10 {
			return b, false
		}
		for _, t := range *arr {
			n, npresent, npok := reqStringFieldMax(t, "name", 50)
			if !npok || !npresent || n == "" {
				return b, false
			}
			seed := struct{ Name, Color string }{Name: n}
			if raw, present := t["color"]; present {
				var s *string
				if err := json.Unmarshal(raw, &s); err != nil || s == nil || !hexColorOK(*s) {
					return b, false
				}
				seed.Color = *s
			}
			b.Tags = append(b.Tags, store.ProjectTagSeed{Name: seed.Name, Color: seed.Color})
		}
	}
	if b.ClientName, sok = optStringMax(m, "client_name", 200); !sok {
		return b, false
	}
	if b.DueDate, sok = dateField(m, "due_date"); !sok {
		return b, false
	}
	if raw, present := m["reminders_enabled"]; present {
		var n *float64
		if err := json.Unmarshal(raw, &n); err != nil || n == nil {
			return b, false
		}
		if *n != 0 && *n != 1 {
			return b, false
		}
		b.RemindersEnabled = int64(*n)
	}
	if b.FolderID, sok = idField(m, "folder_id"); !sok {
		return b, false
	}
	return b, true
}

// projectStatusIn reads the status field through the LEGACY_STATUS map
// (validation/schemas.ts:20 — the legacy vocabulary maps on input).
func projectStatusIn(m map[string]json.RawMessage, key string) (string, bool) {
	legacy := map[string]string{
		"spark": "spark", "planning": "planning", "queued": "queued",
		"developing": "developing", "awaiting_dev": "awaiting_dev", "operational": "operational",
		"archived": "archived",
		// LEGACY_STATUS (schemas.ts:12-22) — the WHOLE table. The M14 clients
		// page's quick-add sends status:'pending' (clients-page.js:55) — the
		// pre-M14 twin carried only archived/halted and rejected the clients
		// page's own create; the full web vocabulary lands now (the same
		// z.preprocess the server runs before the enum).
		// S08 (the owner's order F4): 'archived' is now a LIVE stage value —
		// the legacy entry that folded it into 'awaiting_dev' is RETIRED so
		// the 6th stage passes through as itself (leaving it would silently
		// convert every archived-stage write back to On Hold; the web's
		// validation/schemas.ts retired the same line). 'halted' keeps its
		// fold; the other legacy folds are unchanged.
		"pending": "planning", "unreviewed": "planning", "investigating": "planning",
		"awaiting": "queued", "building": "developing", "doing": "developing",
		"working": "operational", "halted": "awaiting_dev",
	}
	raw, present := m[key]
	if !present {
		return "", true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false
	}
	if mapped, ok := legacy[*s]; ok {
		return mapped, true
	}
	return "", false
}

// optStringMax reads one optional nullable string ≤ max (no trim).
func optStringMax(m map[string]json.RawMessage, key string, max int) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	if store.JSUtf16Len(f.Value) > max {
		return store.OptField{}, false
	}
	return f, true
}

// parseProjectPatch ports updateProjectSchema (the fields the Kanban
// surfaces send — progress_percent/progress_note are zod-stripped server-side).
func parseProjectPatch(m map[string]json.RawMessage) (store.ProjectPatchBody, bool) {
	var b store.ProjectPatchBody
	title, present, ok := reqStringFieldMax(m, "title", 200)
	if !ok {
		return b, false
	}
	if present && title == "" {
		return b, false
	}
	b.Title = title
	b.TitlePresent = present
	if raw, present := m["description"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 2000 {
			return b, false
		}
		b.Description = store.OptField{Present: true, Value: *s}
	}
	var sok bool
	if b.Status, sok = projectStatusIn(m, "status"); !sok {
		return b, false
	}
	if raw, present := m["sort_order"]; present {
		var n *float64
		if err := json.Unmarshal(raw, &n); err != nil || n == nil {
			return b, false
		}
		if *n != float64(int64(*n)) || *n < 0 {
			return b, false
		}
		v := int64(*n)
		b.SortOrder = &v
	}
	if b.LatestNote, sok = optStringMax(m, "latest_note", 5000); !sok {
		return b, false
	}
	if b.ArchivedState, sok = enumOptField(m, "archived_state", map[string]bool{"online": true, "offline": true}); !sok {
		return b, false
	}
	if b.ClientName, sok = optStringMax(m, "client_name", 200); !sok {
		return b, false
	}
	if b.DueDate, sok = dateField(m, "due_date"); !sok {
		return b, false
	}
	if raw, present := m["reminders_enabled"]; present {
		var n *float64
		if err := json.Unmarshal(raw, &n); err != nil || n == nil {
			return b, false
		}
		if *n != 0 && *n != 1 {
			return b, false
		}
		v := int64(*n)
		b.RemindersEnabled = &v
	}
	if b.FolderID, sok = idField(m, "folder_id"); !sok {
		return b, false
	}
	if raw, present := m["pinned"]; present {
		var v *bool
		if err := json.Unmarshal(raw, &v); err != nil || v == nil {
			return b, false
		}
		b.Pinned = v
	}
	if b.CoverShotID, sok = idField(m, "cover_shot_id"); !sok {
		return b, false
	}
	return b, true
}

// enumOptField reads one optional nullable enum field.
func enumOptField(m map[string]json.RawMessage, key string, allowed map[string]bool) (store.OptField, bool) {
	f, ok := optField(m, key)
	if !ok || !f.Present || f.IsNull {
		return f, ok
	}
	if !allowed[f.Value] {
		return store.OptField{}, false
	}
	return f, true
}

// parseScreenshotPatch ports patchScreenshotSchema (media.ts:224): at least
// one of caption/resolved/taskId must be present (thumbBase64 is the S69
// object-store arm — not mirrored; a body carrying ONLY it is invalid here).
func parseScreenshotPatch(m map[string]json.RawMessage) (store.ScreenshotPatchBody, bool) {
	var b store.ScreenshotPatchBody
	var anyPresent bool
	if raw, present := m["caption"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > 1000 {
			return b, false
		}
		b.Caption = store.OptField{Present: true, Value: *s}
		anyPresent = true
	}
	if raw, present := m["resolved"]; present {
		var n *float64
		if err := json.Unmarshal(raw, &n); err != nil || n == nil || (*n != 0 && *n != 1) {
			return b, false
		}
		v := int64(*n)
		b.Resolved = &v
		anyPresent = true
	}
	if raw, present := m["taskId"]; present {
		var s *string
		if err := json.Unmarshal(raw, &s); err != nil || s == nil {
			return b, false
		}
		if *s == "" {
			b.TaskID = store.OptField{Present: true, IsNull: false, Value: ""}
		} else if !uuidOK(*s) {
			return b, false
		} else {
			b.TaskID = store.OptField{Present: true, Value: *s}
		}
		anyPresent = true
	}
	if _, present := m["thumbBase64"]; present {
		// The S69 self-heal arm — accepted in the grammar but it is an
		// ONLINE surface; a body carrying ONLY it is not owned locally.
		anyPresent = anyPresent || false
	}
	if !anyPresent {
		return b, false
	}
	return b, true
}

// --------------------------------------------------------- the sprint reads

// serveSprintDoc: GET /api/sprints/:id/doc (sprints.ts:222) — the FULL
// sprint row (description included), owner-gated.
func (reg *Registry) serveSprintDoc(w http.ResponseWriter, r *http.Request, sprintID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	row := struct {
		ID          string  `json:"id"`
		ProjectID   string  `json:"project_id"`
		Name        string  `json:"name"`
		StartedAt   string  `json:"started_at"`
		EndedAt     *string `json:"ended_at"`
		CreatedAt   string  `json:"created_at"`
		IsDraft     int64   `json:"is_draft"`
		Version     *string `json:"version"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		Emoji       *string `json:"emoji"`
		DueAt       *string `json:"due_at"`
		DueOrigin   *string `json:"due_origin_at"`
		UpdatedAt   *string `json:"updated_at"`
		StrategyID  *string `json:"strategy_id"`
	}{}
	// description is NOT NULL in the mirror's schema post-v3? — it is
	// nullable on the server (created NULL pre-0034) — read via COALESCE
	// pointer scan.
	var desc *string
	err = reg.store.DB().QueryRowContext(ctx,
		`SELECT s.id, s.project_id, s.name, s.started_at, s.ended_at, s.created_at,
		        s.is_draft, s.version, s.description, s.status, s.emoji, s.due_at,
		        s.due_origin_at, s.updated_at, s.strategy_id
                 FROM sprints s JOIN projects p ON p.id = s.project_id
                 WHERE s.id = ? AND p.user_id = ? AND p.deleted_at IS NULL`,
		sprintID, user).Scan(&row.ID, &row.ProjectID, &row.Name, &row.StartedAt, &row.EndedAt, &row.CreatedAt,
		&row.IsDraft, &row.Version, &desc, &row.Status, &row.Emoji, &row.DueAt, &row.DueOrigin, &row.UpdatedAt, &row.StrategyID)
	if err != nil {
		notFound(w)
		return
	}
	row.Description = desc
	serveJSON(w, writeJSON(row))
}

// -------------------------------------------------------- the sprint writes

// serveSprintCreate: POST /api/projects/:projectId/sprints.
func (reg *Registry) serveSprintCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSprintCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateSprint(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create sprint", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		rec := errResult(res.Code)
		if res.Extra != "" {
			// the 409 body's extra key (draft_id / active_id)
			key := "draft_id"
			if res.Code == store.WriteSprintActiveExists {
				key = "active_id"
			}
			rec.body = `{"error":` + strconv.Quote(string(res.Code)) + `,"` + key + `":` + strconv.Quote(res.Extra) + `}`
		}
		serveWriteJSON(w, rec)
		return
	}
	status := http.StatusCreated
	if res.Duplicate {
		status = http.StatusOK // the replay answers 200 with the same body
	}
	ver := res.Version
	if ver == "" {
		ver = "null"
	} else {
		ver = strconv.Quote(ver)
	}
	serveWriteJSON(w, writeResult{status,
		`{"ok":true,"id":` + strconv.Quote(res.ID) + `,"name":` + strconv.Quote(res.Name) + `,"version":` + ver + `,"draft":` + strconv.FormatBool(res.Draft) + `}`})
	reg.notifyWrite()
}

// serveSprintPatch: PATCH /api/sprints/:id.
func (reg *Registry) serveSprintPatch(w http.ResponseWriter, r *http.Request, sprintID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseSprintPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchSprint(r.Context(), user, sprintID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch sprint", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		rec := errResult(res.Code)
		if res.Extra != "" && res.Code == store.WriteSprintActiveExists {
			rec.body = `{"error":"sprint_active_exists","active_id":` + strconv.Quote(res.Extra) + `}`
		}
		serveWriteJSON(w, rec)
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveSprintVerb dispatches the lifecycle verbs (start/pause/resume/
// finish/reopen) — each its own handler shape (finish answers `archived`).
func (reg *Registry) serveSprintVerb(w http.ResponseWriter, r *http.Request, sprintID, verb string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	now := store.NowISO()
	switch verb {
	case "start":
		res, err := reg.store.StartSprint(r.Context(), user, sprintID, now)
		if err != nil {
			http.Error(w, "localapi: sprint start", http.StatusInternalServerError)
			return
		}
		reg.writeSprintVerbResult(w, res)
	case "pause":
		res, err := reg.store.PauseSprint(r.Context(), user, sprintID, now)
		if err != nil {
			http.Error(w, "localapi: sprint pause", http.StatusInternalServerError)
			return
		}
		reg.writeSprintVerbResult(w, res)
	case "resume":
		res, err := reg.store.ResumeSprint(r.Context(), user, sprintID, now)
		if err != nil {
			http.Error(w, "localapi: sprint resume", http.StatusInternalServerError)
			return
		}
		reg.writeSprintVerbResult(w, res)
	case "finish":
		n, res, err := reg.store.FinishSprint(r.Context(), user, sprintID, now)
		if err != nil {
			http.Error(w, "localapi: sprint finish", http.StatusInternalServerError)
			return
		}
		if !res.OK {
			serveWriteJSON(w, errResult(res.Code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true,"archived":`+strconv.Itoa(n)+`}`))
		reg.notifyWrite()
	case "reopen":
		res, err := reg.store.ReopenSprint(r.Context(), user, sprintID, now)
		if err != nil {
			http.Error(w, "localapi: sprint reopen", http.StatusInternalServerError)
			return
		}
		reg.writeSprintVerbResult(w, res)
	}
}

// writeSprintVerbResult writes a verb's outcome (the 409s carry active_id).
func (reg *Registry) writeSprintVerbResult(w http.ResponseWriter, res store.SprintVerbResult) {
	if !res.OK {
		rec := errResult(res.Code)
		if res.Extra != "" && res.Code == store.WriteSprintActiveExists {
			rec.body = `{"error":"sprint_active_exists","active_id":` + strconv.Quote(res.Extra) + `}`
		}
		serveWriteJSON(w, rec)
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveSprintDelete: DELETE /api/sprints/:id.
func (reg *Registry) serveSprintDelete(w http.ResponseWriter, r *http.Request, sprintID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.DeleteSprint(r.Context(), user, sprintID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete sprint", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// ----------------------------------------------------- the strategy writes

// serveStrategyCreate: POST /api/projects/:projectId/strategies.
func (reg *Registry) serveStrategyCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseStrategyCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	id, code, err := reg.store.CreateStrategy(r.Context(), user, projectID, body, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create strategy", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(id) + `}`})
	reg.notifyWrite()
}

// serveStrategyPatch: PATCH /api/strategies/:id.
func (reg *Registry) serveStrategyPatch(w http.ResponseWriter, r *http.Request, strategyID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseStrategyPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchStrategy(r.Context(), user, strategyID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch strategy", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveStrategyDelete: DELETE /api/strategies/:id.
func (reg *Registry) serveStrategyDelete(w http.ResponseWriter, r *http.Request, strategyID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteStrategy(r.Context(), user, strategyID)
	if err != nil {
		http.Error(w, "localapi: delete strategy", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// ---------------------------------------------------- the categories family

// serveCategoriesList: GET /api/categories — the management screen's list:
// every NON-archived category of the caller's library with the per-category
// project count, name COLLATE NOCASE then created_at order.
func (reg *Registry) serveCategoriesList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT c.id, c.user_id, c.name, c.color_fill, c.color_text, c.is_archived, c.created_at,
		        (SELECT COUNT(*) FROM project_categories pc WHERE pc.category_id = c.id) AS projects
                 FROM categories c WHERE c.user_id = ? AND c.is_archived = 0
                 ORDER BY c.name COLLATE NOCASE, c.created_at`, user)
	if err != nil {
		http.Error(w, "localapi: categories list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type catRow struct {
		ID         string `json:"id"`
		UserID     string `json:"user_id"`
		Name       string `json:"name"`
		ColorFill  string `json:"color_fill"`
		ColorText  string `json:"color_text"`
		IsArchived int64  `json:"is_archived"`
		CreatedAt  string `json:"created_at"`
		Projects   int64  `json:"projects"`
	}
	cats := []catRow{}
	for rows.Next() {
		var c catRow
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.ColorFill, &c.ColorText, &c.IsArchived, &c.CreatedAt, &c.Projects); err != nil {
			http.Error(w, "localapi: categories scan", http.StatusInternalServerError)
			return
		}
		cats = append(cats, c)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: categories walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"categories":`+writeJSON(cats)+`}`)
}

// serveCategoryCreate: POST /api/categories.
func (reg *Registry) serveCategoryCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	name, fill, ink, ok := parseCategoryCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateCategory(r.Context(), user, name, fill, ink, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create category", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		rec := errResult(res.Code)
		if res.Code == store.WriteDuplicate && res.Extra != "" {
			rec.body = `{"error":"duplicate","id":` + strconv.Quote(res.Extra) + `}`
		}
		serveWriteJSON(w, rec)
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(res.ID) + `}`})
	reg.notifyWrite()
}

// serveCategoryPatch: PATCH /api/categories/:id.
func (reg *Registry) serveCategoryPatch(w http.ResponseWriter, r *http.Request, categoryID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	name, namePresent, nok := optionalStringNoTrim(m, "name", 80)
	if !nok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	fill, fillPresent, fok := optionalStringNoTrim(m, "color_fill", 7)
	if !fok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	ink, inkPresent, iok := optionalStringNoTrim(m, "color_text", 7)
	if !iok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchCategory(r.Context(), user, categoryID, name, fill, ink, namePresent, fillPresent, inkPresent)
	if err != nil {
		http.Error(w, "localapi: patch category", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// optionalStringNoTrim reads one optional string ≤ max, no trim (the
// category rename trims at the core, exactly as the route does).
func optionalStringNoTrim(m map[string]json.RawMessage, key string, max int) (string, bool, bool) {
	raw, present := m[key]
	if !present {
		return "", false, true
	}
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > max {
		return "", false, false
	}
	return *s, true, true
}

// serveCategoryArchive: POST /api/categories/:id/archive.
func (reg *Registry) serveCategoryArchive(w http.ResponseWriter, r *http.Request, categoryID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.ArchiveCategory(r.Context(), user, categoryID)
	if err != nil {
		http.Error(w, "localapi: archive category", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveCategoryDelete: DELETE /api/categories/:id.
func (reg *Registry) serveCategoryDelete(w http.ResponseWriter, r *http.Request, categoryID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteCategory(r.Context(), user, categoryID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete category", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveProjectCategoriesGet: GET /api/projects/:projectId/categories — the
// per-project toggle list ({enabled: [ids], categories: rows+enabled}).
func (reg *Registry) serveProjectCategoriesGet(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	// The owned-project gate.
	var one int
	if err := reg.store.DB().QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, projectID, user).Scan(&one); err != nil {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT c.id, c.user_id, c.name, c.color_fill, c.color_text, c.is_archived, c.created_at,
		        EXISTS(SELECT 1 FROM project_categories pc WHERE pc.project_id = ? AND pc.category_id = c.id) AS enabled
                 FROM categories c WHERE c.user_id = ? AND c.is_archived = 0
                 ORDER BY c.name COLLATE NOCASE, c.created_at`, projectID, user)
	if err != nil {
		http.Error(w, "localapi: project categories read", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type catRow struct {
		ID         string `json:"id"`
		UserID     string `json:"user_id"`
		Name       string `json:"name"`
		ColorFill  string `json:"color_fill"`
		ColorText  string `json:"color_text"`
		IsArchived int64  `json:"is_archived"`
		CreatedAt  string `json:"created_at"`
		Enabled    int64  `json:"enabled"`
	}
	cats := []catRow{}
	enabled := []string{}
	for rows.Next() {
		var c catRow
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.ColorFill, &c.ColorText, &c.IsArchived, &c.CreatedAt, &c.Enabled); err != nil {
			http.Error(w, "localapi: project categories scan", http.StatusInternalServerError)
			return
		}
		if c.Enabled != 0 {
			enabled = append(enabled, c.ID)
		}
		cats = append(cats, c)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: project categories walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"enabled":`+writeJSON(enabled)+`,"categories":`+writeJSON(cats)+`}`)
}

// serveProjectCategoriesPut: PUT /api/projects/:projectId/categories — the
// whole-set replace.
func (reg *Registry) serveProjectCategoriesPut(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	raw, present := m["ids"]
	if !present {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	var arr *[]string
	if err := json.Unmarshal(raw, &arr); err != nil || arr == nil || len(*arr) > 200 {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	for _, id := range *arr {
		if len(id) > 64 {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	uniq, code, err := reg.store.SetProjectCategories(r.Context(), user, projectID, *arr)
	if err != nil {
		http.Error(w, "localapi: set project categories", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	if uniq == nil {
		uniq = []string{}
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"ids":`+writeJSON(uniq)+`}`))
	reg.notifyWrite()
}

// serveProjectCategoryCreate: POST /api/projects/:projectId/categories (the
// S152 inline create-and-enable).
func (reg *Registry) serveProjectCategoryCreate(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	name, fill, ink, ok := parseCategoryCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateProjectCategory(r.Context(), user, projectID, name, fill, ink, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: project category create", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	status := http.StatusCreated
	if res.Existing {
		status = http.StatusOK // the reused row answers 200 with existing:true
		serveWriteJSON(w, writeResult{status, `{"ok":true,"id":` + strconv.Quote(res.ID) + `,"existing":true}`})
		return
	}
	serveWriteJSON(w, writeResult{status, `{"ok":true,"id":` + strconv.Quote(res.ID) + `}`})
	reg.notifyWrite()
}

// ------------------------------------------------------ the archives shelf

// serveArchivesList: GET /api/projects/:projectId/archives[?offset=N] —
// 200 rows per page, archived_at DESC, the parsed tags snapshots.
func (reg *Registry) serveArchivesList(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	var one int
	if err := reg.store.DB().QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, projectID, user).Scan(&one); err != nil {
		notFound(w)
		return
	}
	offset := 0
	if s := r.URL.Query().Get("offset"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 100_000 {
			errJSON(w, http.StatusBadRequest, "invalid_input")
			return
		}
		offset = n
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, title, priority, done_at, original_created_at, archived_at, tags, sprint_id, sprint_name_snapshot
                 FROM project_archives WHERE project_id = ? ORDER BY archived_at DESC LIMIT 200 OFFSET ?`,
		projectID, offset)
	if err != nil {
		http.Error(w, "localapi: archives read", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type archRow struct {
		ID                 string            `json:"id"`
		Title              string            `json:"title"`
		Priority           string            `json:"priority"`
		DoneAt             *string           `json:"done_at"`
		OriginalCreatedAt  string            `json:"original_created_at"`
		ArchivedAt         string            `json:"archived_at"`
		Tags               []json.RawMessage `json:"tags"`
		SprintID           *string           `json:"sprint_id"`
		SprintNameSnapshot *string           `json:"sprint_name_snapshot"`
	}
	archives := []archRow{}
	for rows.Next() {
		var a archRow
		var tagsJSON string
		if err := rows.Scan(&a.ID, &a.Title, &a.Priority, &a.DoneAt, &a.OriginalCreatedAt, &a.ArchivedAt, &tagsJSON, &a.SprintID, &a.SprintNameSnapshot); err != nil {
			http.Error(w, "localapi: archives scan", http.StatusInternalServerError)
			return
		}
		// The server parses the snapshot and filters non-string shapes;
		// garbage degrades to no labels.
		a.Tags = []json.RawMessage{}
		var snap []map[string]any
		if json.Unmarshal([]byte(tagsJSON), &snap) == nil {
			for _, x := range snap {
				if name, ok := x["name"].(string); ok {
					b, _ := json.Marshal(map[string]string{"name": name, "color": strOf(x["color"])})
					a.Tags = append(a.Tags, b)
				}
			}
		}
		archives = append(archives, a)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: archives walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"archives":`+writeJSON(archives)+`}`)
}

// strOf renders a JSON value as a string ("" for absent).
func strOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// serveArchiveRestore: POST /api/projects/:projectId/archives/:aid/restore.
func (reg *Registry) serveArchiveRestore(w http.ResponseWriter, r *http.Request, projectID, archiveID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.RestoreArchive(r.Context(), user, projectID, archiveID, mintClientID, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: archive restore", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"tags":`+writeJSON(res.Tags)+`}`))
	reg.notifyWrite()
}

// serveArchiveDelete: DELETE /api/projects/:projectId/archives/:aid.
func (reg *Registry) serveArchiveDelete(w http.ResponseWriter, r *http.Request, projectID, archiveID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteArchive(r.Context(), user, projectID, archiveID)
	if err != nil {
		http.Error(w, "localapi: archive delete", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// --------------------------------------------------------- the screenshots

// serveScreenshotsList: GET /api/projects/:projectId/screenshots (the JSON
// arm — the htmx grid is a web-page surface, Lane C).
func (reg *Registry) serveScreenshotsList(w http.ResponseWriter, r *http.Request, projectID string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	var one int
	if err := reg.store.DB().QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, projectID, user).Scan(&one); err != nil {
		notFound(w)
		return
	}
	rows, err := reg.store.DB().QueryContext(ctx,
		`SELECT id, project_id, github_path, mime_type, caption, created_at, resolved, task_id, bytes, filename
                 FROM screenshots WHERE project_id = ? ORDER BY created_at DESC`, projectID)
	if err != nil {
		http.Error(w, "localapi: screenshots read", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type shotRow struct {
		ID         string  `json:"id"`
		ProjectID  string  `json:"project_id"`
		GithubPath string  `json:"github_path"`
		MimeType   string  `json:"mime_type"`
		Caption    string  `json:"caption"`
		CreatedAt  string  `json:"created_at"`
		Resolved   int64   `json:"resolved"`
		TaskID     *string `json:"task_id"`
		Bytes      int64   `json:"bytes"`
		Filename   *string `json:"filename"`
	}
	shots := []shotRow{}
	for rows.Next() {
		var s shotRow
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.GithubPath, &s.MimeType, &s.Caption, &s.CreatedAt, &s.Resolved, &s.TaskID, &s.Bytes, &s.Filename); err != nil {
			http.Error(w, "localapi: screenshots scan", http.StatusInternalServerError)
			return
		}
		shots = append(shots, s)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: screenshots walk", http.StatusInternalServerError)
		return
	}
	serveJSON(w, `{"screenshots":`+writeJSON(shots)+`}`)
}

// serveScreenshotPatch: PATCH /api/screenshots/:id.
func (reg *Registry) serveScreenshotPatch(w http.ResponseWriter, r *http.Request, shotID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseScreenshotPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.PatchScreenshot(r.Context(), user, shotID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch screenshot", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveScreenshotDelete: DELETE /api/screenshots/:id.
func (reg *Registry) serveScreenshotDelete(w http.ResponseWriter, r *http.Request, shotID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	code, err := reg.store.DeleteScreenshot(r.Context(), user, shotID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: delete screenshot", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	// M18 (decision 156e — the cache lifecycle's tidy arm): the deleted
	// picture's cached bytes are dead weight under the cap; the row's own
	// delete drops the keys beside it (best-effort, AFTER the write
	// transaction — the LRU sweep owns any straggler).
	reg.store.DropShotCache(r.Context(), shotID)
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveScreenshotsPurge: DELETE /api/media/screenshots (the user-wide
// gallery purge — the row deletes; the bytes are the server's own cleanup).
func (reg *Registry) serveScreenshotsPurge(w http.ResponseWriter, r *http.Request) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, err := reg.store.PurgeScreenshots(r.Context(), user)
	if err != nil {
		http.Error(w, "localapi: purge screenshots", http.StatusInternalServerError)
		return
	}
	// M18 (decision 156e — the Delete All's own tidy): every shot cache key
	// goes with the rows (best-effort, after the transaction).
	_ = reg.store.PurgeShotCache(r.Context())
	serveWriteJSON(w, writeOK(`{"ok":true,"deleted":`+strconv.Itoa(n)+`,"bytes":0}`))
	reg.notifyWrite()
}

// -------------------------------------------------------- the project family

// serveProjectCreate: POST /api/projects (the JSON arm — the island's
// desktop-newproject; the htmx arm is a web-page surface, Lane C).
func (reg *Registry) serveProjectCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseProjectCreate(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.CreateProject(r.Context(), user, body, mintClientID, mintClientID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: create project", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	if res.Duplicate {
		serveWriteJSON(w, writeOK(`{"ok":true,"duplicate":true}`))
		return
	}
	serveWriteJSON(w, writeResult{http.StatusCreated, `{"ok":true,"id":` + strconv.Quote(res.ID) + `}`})
	reg.notifyWrite()
}

// serveProjectPatch: PATCH /api/projects/:id (the JSON arm).
func (reg *Registry) serveProjectPatch(w http.ResponseWriter, r *http.Request, projectID string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	body, ok := parseProjectPatch(m)
	if !ok {
		serveWriteJSON(w, errResult(store.WriteInvalidInput))
		return
	}
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	res, err := reg.store.PatchProject(r.Context(), user, projectID, body, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: patch project", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, errResult(res.Code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true}`))
	reg.notifyWrite()
}

// serveProjectLifecycle dispatches the project verb arms (archive/unarchive/
// revive/restore/note/halt via PATCH status).
func (reg *Registry) serveProjectLifecycle(w http.ResponseWriter, r *http.Request, projectID, arm string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	now := store.NowISO()
	switch arm {
	case "archive":
		res, err := reg.store.ProjectArchive(r.Context(), user, projectID, now)
		if err != nil {
			http.Error(w, "localapi: project archive", http.StatusInternalServerError)
			return
		}
		if !res.OK {
			serveWriteJSON(w, errResult(res.Code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true,"archived":true}`))
		reg.notifyWrite()
	case "unarchive":
		res, err := reg.store.ProjectUnarchive(r.Context(), user, projectID, now)
		if err != nil {
			http.Error(w, "localapi: project unarchive", http.StatusInternalServerError)
			return
		}
		if !res.OK {
			serveWriteJSON(w, errResult(res.Code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true,"archived":false}`))
		reg.notifyWrite()
	case "revive":
		m, ok := readJSONObject(r)
		if !ok {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		status, present, ok := reqStringFieldMax(m, "status", 20)
		if !ok || !present {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		if !map[string]bool{"planning": true, "queued": true, "developing": true, "operational": true}[status] {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		res, err := reg.store.ProjectRevive(r.Context(), user, projectID, status, now)
		if err != nil {
			http.Error(w, "localapi: project revive", http.StatusInternalServerError)
			return
		}
		if !res.OK {
			serveWriteJSON(w, errResult(res.Code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true}`))
		reg.notifyWrite()
	case "restore":
		code, err := reg.store.ProjectRestore(r.Context(), user, projectID, now)
		if err != nil {
			http.Error(w, "localapi: project restore", http.StatusInternalServerError)
			return
		}
		if code != store.WriteOK {
			serveWriteJSON(w, errResult(code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true}`))
		reg.notifyWrite()
	case "note":
		m, ok := readJSONObject(r)
		if !ok {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		note, present, ok := reqStringFieldMax(m, "note", 5000)
		if !ok || !present {
			serveWriteJSON(w, errResult(store.WriteInvalidInput))
			return
		}
		code, err := reg.store.ProjectNote(r.Context(), user, projectID, note, now)
		if err != nil {
			http.Error(w, "localapi: project note", http.StatusInternalServerError)
			return
		}
		if code != store.WriteOK {
			serveWriteJSON(w, errResult(code))
			return
		}
		serveWriteJSON(w, writeOK(`{"ok":true}`))
		reg.notifyWrite()
	}
}

// serveProjectDelete: DELETE /api/projects/:id (the soft-delete arm; the
// spark force=1 hard delete is a web-only confirm path, Lane C).
func (reg *Registry) serveProjectDelete(w http.ResponseWriter, r *http.Request, projectID string) {
	user, ok, err := reg.store.MirrorUserID(r.Context())
	if err != nil || !ok {
		notFound(w)
		return
	}
	soft, code, err := reg.store.ProjectSoftDelete(r.Context(), user, projectID, store.NowISO())
	if err != nil {
		http.Error(w, "localapi: project delete", http.StatusInternalServerError)
		return
	}
	if code != store.WriteOK {
		serveWriteJSON(w, errResult(code))
		return
	}
	serveWriteJSON(w, writeOK(`{"ok":true,"soft":`+strconv.FormatBool(soft)+`}`))
	reg.notifyWrite()
}

// --------------------------------------------------------------- Lookup

// lookupRest owns the S17 write + read surface: every sprint/strategy/
// category/archive/screenshot/project endpoint — ONLY on a WARM mirror and
// never for an htmx arm (the same gates as lookupWrites). Path ownership is
// grammar-precise (the S15 malformed-id rule).
func (reg *Registry) lookupRest(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	wrap := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}
	htmx := r.Header.Get("HX-Request") != ""
	gate := func() (http.Handler, bool) {
		if !warm || htmx {
			return nil, false
		}
		return nil, true
	}

	// ---- the sprint family (/api/sprints…) ----
	if strings.HasPrefix(path, "/api/sprints/") {
		rest := strings.TrimPrefix(path, "/api/sprints/")
		if rest == "" || strings.HasSuffix(rest, "/") {
			return nil, false
		}
		if _, ok := gate(); !ok {
			return nil, false
		}
		if rest == "doc" {
			return nil, false // a malformed bare /api/sprints/doc — not ours
		}
		if strings.HasSuffix(rest, "/doc") && r.Method == http.MethodGet {
			id := strings.TrimSuffix(rest, "/doc")
			if id == "" || strings.Contains(id, "/") {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSprintDoc(w, r, id) })
		}
		for _, verb := range []string{"start", "pause", "resume", "finish", "reopen"} {
			if strings.HasSuffix(rest, "/"+verb) && r.Method == http.MethodPost {
				id := strings.TrimSuffix(rest, "/"+verb)
				if id == "" || strings.Contains(id, "/") {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSprintVerb(w, r, id, verb) })
			}
		}
		if !strings.Contains(rest, "/") {
			switch r.Method {
			case http.MethodPatch:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSprintPatch(w, r, rest) })
			case http.MethodDelete:
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSprintDelete(w, r, rest) })
			}
		}
		return nil, false
	}

	// ---- the strategies (/api/strategies/:id) ----
	if strings.HasPrefix(path, "/api/strategies/") {
		rest := strings.TrimPrefix(path, "/api/strategies/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		if _, ok := gate(); !ok {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveStrategyPatch(w, r, rest) })
		case http.MethodDelete:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveStrategyDelete(w, r, rest) })
		}
		return nil, false
	}

	// ---- the global categories (/api/categories…) ----
	if path == "/api/categories" {
		if _, ok := gate(); !ok {
			return nil, false
		}
		switch r.Method {
		case http.MethodGet:
			return wrap(reg.serveCategoriesList)
		case http.MethodPost:
			return wrap(reg.serveCategoryCreate)
		}
		return nil, false
	}
	if strings.HasPrefix(path, "/api/categories/") {
		rest := strings.TrimPrefix(path, "/api/categories/")
		// The archive suffix arm FIRST (rest contains "/" there — the bare-id
		// guard below would reject it before the suffix check ever ran).
		if strings.HasSuffix(rest, "/archive") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/archive")
			if id == "" || strings.Contains(id, "/") {
				return nil, false
			}
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveCategoryArchive(w, r, id) })
		}
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		if _, ok := gate(); !ok {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveCategoryPatch(w, r, rest) })
		case http.MethodDelete:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveCategoryDelete(w, r, rest) })
		}
		return nil, false
	}

	// ---- the screenshots (/api/screenshots/:id, /api/media/screenshots) ----
	if path == "/api/media/screenshots" && r.Method == http.MethodDelete {
		if _, ok := gate(); !ok {
			return nil, false
		}
		return wrap(reg.serveScreenshotsPurge)
	}
	if strings.HasPrefix(path, "/api/screenshots/") {
		rest := strings.TrimPrefix(path, "/api/screenshots/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		if _, ok := gate(); !ok {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveScreenshotPatch(w, r, rest) })
		case http.MethodDelete:
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveScreenshotDelete(w, r, rest) })
		}
		return nil, false
	}

	// ---- the project-scoped arms (/api/projects/:id/…) ----
	if strings.HasPrefix(path, "/api/projects/") {
		rest := strings.TrimPrefix(path, "/api/projects/")
		var projectID, tail string
		if i := strings.Index(rest, "/"); i > 0 {
			projectID, tail = rest[:i], rest[i+1:]
		} else {
			// /api/projects/:id alone: PATCH (the JSON arm) + DELETE; the GET
			// detail row is RECLASSIFIED ONLINE (decision 66 — not registered).
			if _, ok := gate(); !ok {
				return nil, false
			}
			if rest != "" && !strings.Contains(rest, "/") {
				switch r.Method {
				case http.MethodPatch:
					return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectPatch(w, r, rest) })
				case http.MethodDelete:
					return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectDelete(w, r, rest) })
				}
			}
			return nil, false
		}
		if projectID == "" {
			return nil, false
		}
		switch {
		case tail == "sprints" && r.Method == http.MethodPost:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveSprintCreate(w, r, projectID) })
		case tail == "strategies" && r.Method == http.MethodPost:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveStrategyCreate(w, r, projectID) })
		case tail == "categories" && r.Method == http.MethodGet:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectCategoriesGet(w, r, projectID) })
		case tail == "categories" && r.Method == http.MethodPut:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectCategoriesPut(w, r, projectID) })
		case tail == "categories" && r.Method == http.MethodPost:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectCategoryCreate(w, r, projectID) })
		case tail == "archives" && r.Method == http.MethodGet:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveArchivesList(w, r, projectID) })
		case tail == "screenshots" && r.Method == http.MethodGet:
			if _, ok := gate(); !ok {
				return nil, false
			}
			return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveScreenshotsList(w, r, projectID) })
		case tail == "archives" && strings.Contains(tail, "/"):
			// unreachable (tail == "archives" above catches the list); kept
			// for the grammar's readability
			return nil, false
		}
		// the deeper tails: /archives/:aid and /archives/:aid/restore
		if strings.HasPrefix(tail, "archives/") {
			sub := strings.TrimPrefix(tail, "archives/")
			if sub == "" || strings.Contains(sub, "/") && !strings.HasSuffix(sub, "/restore") {
				return nil, false
			}
			if strings.HasSuffix(sub, "/restore") && r.Method == http.MethodPost {
				aid := strings.TrimSuffix(sub, "/restore")
				if aid == "" || strings.Contains(aid, "/") {
					return nil, false
				}
				if _, ok := gate(); !ok {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveArchiveRestore(w, r, projectID, aid) })
			}
			if !strings.Contains(sub, "/") && r.Method == http.MethodDelete {
				if _, ok := gate(); !ok {
					return nil, false
				}
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveArchiveDelete(w, r, projectID, sub) })
			}
			return nil, false
		}
		// the project lifecycle verbs
		for _, arm := range []string{"archive", "unarchive", "revive", "restore", "note"} {
			if tail == arm && r.Method == http.MethodPost {
				if _, ok := gate(); !ok {
					return nil, false
				}
				arm := arm
				return wrap(func(w http.ResponseWriter, r *http.Request) { reg.serveProjectLifecycle(w, r, projectID, arm) })
			}
		}
		return nil, false
	}

	// ---- POST /api/projects (the create) ----
	if path == "/api/projects" && r.Method == http.MethodPost {
		if _, ok := gate(); !ok {
			return nil, false
		}
		return wrap(reg.serveProjectCreate)
	}
	return nil, false
}
