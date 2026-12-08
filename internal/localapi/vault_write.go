package localapi

// vault_write.go — the S23 vault WRITE endpoints (spec §15A row S23, §8.3,
// §9.2): the note lifecycle (create/patch/duplicate/reorder/delete/restore/
// purge), the folder CRUD, and the two one-way imports, answered LOCALLY —
// validate with the server's own zod grammars (ported field-for-field),
// apply to the mirror + enqueue through the store's write cores (ONE
// transaction), return the web-shaped response.
//
// NO isHtmx BRANCH exists on any vault route (the page's own controller
// drives native fetch — notes-page.js), so every arm is owned regardless of
// the header on a WARM mirror (the quicknotes DELETE precedent, S22; the
// page's own transport is the only wire that ever reaches these arms).
//
// THE ERROR MAP (the vault's own STATUS_BY_CODE — errResult's vault twin):
// cycle answers 400 here (the deps route's 409 does not leak in), and
// parent_not_found answers 400; folder_not_found 404, id_conflict 409,
// not_found 404, invalid_input 400 — exactly the server's table.
//
// Path grammar (the registration law): the whole-set families first
// (/import/sparks, /import/quicknotes, /notes/reorder), then the /:id arms —
// the sub-verb posts (/:id/duplicate, /:id/restore, /:id/purge) carry a
// slash, so the bare-id guard never swallows them.

import (
	"net/http"
	"strconv"
	"strings"

	"hibana/desktop/internal/store"
)

// ---------------------------------------------------------------- the lookup

// lookupVaultWrites owns the S23 write surface: every vault write arm on a
// WARM mirror (the cold-start passthrough law).
func (reg *Registry) lookupVaultWrites(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if !warm {
		return nil, false
	}
	owned := func(fn http.HandlerFunc) (http.Handler, bool) {
		return http.HandlerFunc(fn), true
	}

	// The imports (no /:id).
	if path == "/api/vault/import/sparks" && r.Method == http.MethodPost {
		return owned(reg.serveVaultImportSparks)
	}
	if path == "/api/vault/import/quicknotes" && r.Method == http.MethodPost {
		return owned(reg.serveVaultImportQuicknotes)
	}
	// The folders.
	if path == "/api/vault/folders" && r.Method == http.MethodPost {
		return owned(reg.serveVaultFolderCreate)
	}
	if strings.HasPrefix(path, "/api/vault/folders/") {
		rest := strings.TrimPrefix(path, "/api/vault/folders/")
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false // a malformed shape rides the server
		}
		switch r.Method {
		case http.MethodPatch:
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultFolderPatch(w, r, rest) })
		case http.MethodDelete:
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultFolderDelete(w, r, rest) })
		}
		return nil, false
	}
	// The notes: the whole-set family BEFORE the /:id arms.
	if path == "/api/vault/notes" && r.Method == http.MethodPost {
		return owned(reg.serveVaultNoteCreate)
	}
	if path == "/api/vault/notes/reorder" && r.Method == http.MethodPost {
		return owned(reg.serveVaultNoteReorder)
	}
	if strings.HasPrefix(path, "/api/vault/notes/") {
		rest := strings.TrimPrefix(path, "/api/vault/notes/")
		if r.Method == http.MethodPost {
			// The sub-verb posts FIRST (rest = "<id>/<verb>" carries a slash —
			// the bare-id guard below must not swallow them).
			if id, ok := pathLeaf(rest, "duplicate"); ok {
				return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultNoteDuplicate(w, r, id) })
			}
			if id, ok := pathLeaf(rest, "restore"); ok {
				return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultNoteRestore(w, r, id) })
			}
			if id, ok := pathLeaf(rest, "purge"); ok {
				return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultNotePurge(w, r, id) })
			}
			return nil, false
		}
		// The bare-id arms (PATCH + DELETE — no slash).
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false
		}
		switch r.Method {
		case http.MethodPatch:
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultNotePatch(w, r, rest) })
		case http.MethodDelete:
			return owned(func(w http.ResponseWriter, r *http.Request) { reg.serveVaultNoteDelete(w, r, rest) })
		}
	}
	return nil, false
}

// ---------------------------------------------------------------- the frame

// vnErrResult maps the vault codes (the vault's own STATUS_BY_CODE — cycle
// answers 400 here, parent_not_found 400; NOT the deps' 409).
func vnErrResult(code store.WriteCode) writeResult {
	switch code {
	case store.WriteInvalidInput:
		return writeResult{http.StatusBadRequest, `{"error":"invalid_input"}`}
	case store.WriteNotFound:
		return writeResult{http.StatusNotFound, `{"error":"not_found"}`}
	case store.WriteIDConflict:
		return writeResult{http.StatusConflict, `{"error":"id_conflict"}`}
	case store.WriteFolderNotFound:
		return writeResult{http.StatusNotFound, `{"error":"folder_not_found"}`}
	case store.WriteParentNotFound:
		return writeResult{http.StatusBadRequest, `{"error":"parent_not_found"}`}
	case store.WriteCycle:
		return writeResult{http.StatusBadRequest, `{"error":"cycle"}`}
	}
	return errResult(code)
}

// vnRun runs one vault core through the standard frame (the qnRun twin):
// user resolve, the core, the code arm, the notify, the write.
func (reg *Registry) vnRun(w http.ResponseWriter, r *http.Request,
	fn func(user, now string) (store.VnWriteResult, error), shape func(res store.VnWriteResult, user string) sdWriteResult) {
	user, ok := reg.sdUser(r)
	if !ok {
		notFound(w)
		return
	}
	now := sdNow()
	res, err := fn(user, now)
	if err != nil {
		http.Error(w, "localapi: vault write", http.StatusInternalServerError)
		return
	}
	if !res.OK {
		serveWriteJSON(w, vnErrResult(res.Code))
		return
	}
	reg.notifyWrite()
	out := shape(res, user)
	if out.status == 0 {
		out.status = http.StatusOK
	}
	serveWriteJSON(w, writeResult{out.status, out.body})
}

// vnNoteBody re-reads the note from the mirror (the response's {note} arm —
// the server re-reads through ownedNote after every write).
func (reg *Registry) vnNoteBody(r *http.Request, user, id string) string {
	n, err := vnOwnedNote(r.Context(), reg.store.DB(), user, id, true)
	if err != nil || n == nil {
		return `{"ok":true}` // the write landed; the re-read's own honest fallback
	}
	return `{"ok":true,"note":` + vnJSON(*n) + `}`
}

// vfFolderBody re-reads the folder from the mirror (the {folder} arm).
func (reg *Registry) vfFolderBody(r *http.Request, user, id string) string {
	var f struct {
		ID, UserID, Name, CreatedAt, UpdatedAt string
		ParentID, Icon                         *string
		SortOrder                              int64
	}
	row := reg.store.DB().QueryRowContext(r.Context(),
		`SELECT id, user_id, parent_id, name, sort_order, created_at, updated_at, icon
		 FROM note_folders WHERE id = ? AND user_id = ?`, id, user)
	if err := row.Scan(&f.ID, &f.UserID, &f.ParentID, &f.Name, &f.SortOrder, &f.CreatedAt, &f.UpdatedAt, &f.Icon); err != nil {
		return `{"ok":true}`
	}
	return `{"ok":true,"folder":{"id":` + jsonStr(f.ID) +
		`,"user_id":` + jsonStr(f.UserID) +
		`,"parent_id":` + qnJSONPtr(f.ParentID) +
		`,"name":` + jsonStr(f.Name) +
		`,"sort_order":` + strconv.FormatInt(f.SortOrder, 10) +
		`,"created_at":` + jsonStr(f.CreatedAt) +
		`,"updated_at":` + jsonStr(f.UpdatedAt) +
		`,"icon":` + qnJSONPtr(f.Icon) +
		`}}`
}

// ---------------------------------------------------------------- the zod grammar ports

// parseVnCreate is createNoteSchema + the route's id extension
// (notes.ts:85): title/content/tags plain optionals (a JSON null FAILS the
// parse — they are not nullable), folderId the nullable uuid.
func parseVnCreate(m map[string]jsonRaw) (store.VnCreateInput, bool) {
	var in store.VnCreateInput
	readStr := func(key string, max int) (*string, bool) {
		raw, present := m[key]
		if !present {
			return nil, true
		}
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || store.JSUtf16Len(*s) > max {
			return nil, false
		}
		return s, true
	}
	if raw, present := m["id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return in, false
		}
		in.ID = *s
	}
	t, ok := readStr("title", 300)
	if !ok {
		return in, false
	}
	in.Title = t
	c, ok := readStr("content", 200000)
	if !ok {
		return in, false
	}
	in.Content = c
	if raw, present := m["folderId"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if !uuidOK(*s) {
				return in, false
			}
			in.FolderID = store.OptField{Present: true, Value: *s}
		} else {
			in.FolderID = store.OptField{Present: true, IsNull: true}
		}
	}
	tg, ok := readStr("tags", 500)
	if !ok {
		return in, false
	}
	in.Tags = tg
	return in, true
}

// parseVnPatch is patchNoteSchema (helpers.ts:27): every field optional;
// folderId + icon the nullable arms (null = unfile / clear); title/content/
// tags NEVER null; starred a strict bool.
func parseVnPatch(m map[string]jsonRaw) (store.VnPatchInput, bool) {
	var in store.VnPatchInput
	readStr := func(key string, max int) (store.OptField, bool) {
		raw, present := m[key]
		if !present {
			return store.OptField{}, true
		}
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return store.OptField{}, false
		}
		if s == nil {
			return store.OptField{}, false // title/content/tags are NOT nullable
		}
		if store.JSUtf16Len(*s) > max {
			return store.OptField{}, false
		}
		return store.OptField{Present: true, Value: *s}, true
	}
	var ok bool
	if in.Title, ok = readStr("title", 300); !ok {
		return in, false
	}
	if in.Content, ok = readStr("content", 200000); !ok {
		return in, false
	}
	if in.Tags, ok = readStr("tags", 500); !ok {
		return in, false
	}
	if raw, present := m["folderId"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if !uuidOK(*s) {
				return in, false
			}
			in.FolderID = store.OptField{Present: true, Value: *s}
		} else {
			in.FolderID = store.OptField{Present: true, IsNull: true}
		}
	}
	if raw, present := m["starred"]; present {
		b, ok := qnStrictBool(raw, true)
		if !ok {
			return in, false
		}
		in.Starred = store.OptBool{Present: true, Value: b}
	}
	if raw, present := m["icon"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if store.JSUtf16Len(*s) > 32 {
				return in, false
			}
			in.Icon = store.OptField{Present: true, Value: *s}
		} else {
			in.Icon = store.OptField{Present: true, IsNull: true}
		}
	}
	return in, true
}

// parseVfCreate is createFolderSchema + the id extension (folders.ts:106):
// name 1..80 (a present-empty FAILS — min(1)), parentId the nullable uuid.
func parseVfCreate(m map[string]jsonRaw) (store.VfCreateInput, bool) {
	var in store.VfCreateInput
	if raw, present := m["id"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || !uuidOK(*s) {
			return in, false
		}
		in.ID = *s
	}
	raw, present := m["name"]
	if !present {
		return in, false // z.object required field
	}
	var name *string
	if err := sdUnmarshal(raw, &name); err != nil || name == nil || *name == "" || store.JSUtf16Len(*name) > 80 {
		return in, false
	}
	in.Name = *name
	if raw, present := m["parentId"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if !uuidOK(*s) {
				return in, false
			}
			in.ParentID = store.OptField{Present: true, Value: *s}
		} else {
			in.ParentID = store.OptField{Present: true, IsNull: true}
		}
	}
	return in, true
}

// parseVfPatch is patchFolderSchema (helpers.ts:41): name 1..80 when
// present, parentId the nullable uuid (null = move to root), icon the
// nullable ≤32.
func parseVfPatch(m map[string]jsonRaw) (store.VfPatchInput, bool) {
	var in store.VfPatchInput
	if raw, present := m["name"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil || s == nil || *s == "" || store.JSUtf16Len(*s) > 80 {
			return in, false
		}
		in.Name = store.OptField{Present: true, Value: *s}
	}
	if raw, present := m["parentId"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if !uuidOK(*s) {
				return in, false
			}
			in.ParentID = store.OptField{Present: true, Value: *s}
		} else {
			in.ParentID = store.OptField{Present: true, IsNull: true}
		}
	}
	if raw, present := m["icon"]; present {
		var s *string
		if err := sdUnmarshal(raw, &s); err != nil {
			return in, false
		}
		if s != nil {
			if store.JSUtf16Len(*s) > 32 {
				return in, false
			}
			in.Icon = store.OptField{Present: true, Value: *s}
		} else {
			in.Icon = store.OptField{Present: true, IsNull: true}
		}
	}
	return in, true
}

// parseVnReorder is reorderNotesSchema (helpers.ts:50): 1..500 uuids.
func parseVnReorder(m map[string]jsonRaw) ([]string, bool) {
	raw, present := m["ids"]
	if !present {
		return nil, false
	}
	var ids []string
	if err := sdUnmarshal(raw, &ids); err != nil || len(ids) < 1 || len(ids) > 500 {
		return nil, false
	}
	for _, id := range ids {
		if !uuidOK(id) {
			return nil, false
		}
	}
	return ids, true
}

// ---------------------------------------------------------------- the note handlers

// serveVaultNoteCreate is POST /api/vault/notes (notes.ts:84): 201 {ok,note}
// fresh, 200 {ok,note} on the idempotent replay.
func (reg *Registry) serveVaultNoteCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	in, pok := parseVnCreate(m)
	if !pok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.CreateVaultNote(r.Context(), user, in, mintClientID, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		status := http.StatusCreated
		if res.Dup {
			status = http.StatusOK
		}
		return sdWriteResult{status, reg.vnNoteBody(r, user, res.ID)}
	})
}

// serveVaultNotePatch is PATCH /api/vault/notes/:id (notes.ts:112): the
// autosave target — live notes only.
func (reg *Registry) serveVaultNotePatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	in, pok := parseVnPatch(m)
	if !pok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.PatchVaultNote(r.Context(), user, id, in, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, reg.vnNoteBody(r, user, id)}
	})
}

// serveVaultNoteDuplicate is POST /api/vault/notes/:id/duplicate
// (notes.ts:147): 201 {ok,note} with the copy's fresh client id.
func (reg *Registry) serveVaultNoteDuplicate(w http.ResponseWriter, r *http.Request, id string) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.DuplicateVaultNote(r.Context(), user, id, mintClientID, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusCreated, reg.vnNoteBody(r, user, res.ID)}
	})
}

// serveVaultNoteReorder is POST /api/vault/notes/reorder (notes.ts:172).
func (reg *Registry) serveVaultNoteReorder(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	ids, rok := parseVnReorder(m)
	if !rok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.ReorderVaultNotes(r.Context(), user, ids, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, `{"ok":true,"moved":` + strconv.FormatInt(int64(res.Moved), 10) + `}`}
	})
}

// serveVaultNoteDelete is DELETE /api/vault/notes/:id (notes.ts:216): the
// soft delete → Trash.
func (reg *Registry) serveVaultNoteDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.DeleteVaultNote(r.Context(), user, id, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, `{"ok":true,"id":` + jsonStr(res.ID) + `,"soft":true}`}
	})
}

// serveVaultNoteRestore is POST /api/vault/notes/:id/restore (notes.ts:237).
func (reg *Registry) serveVaultNoteRestore(w http.ResponseWriter, r *http.Request, id string) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.RestoreVaultNote(r.Context(), user, id, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, reg.vnNoteBody(r, user, id)}
	})
}

// serveVaultNotePurge is POST /api/vault/notes/:id/purge (notes.ts:253): the
// hard delete — the ONLY information-destroying endpoint.
func (reg *Registry) serveVaultNotePurge(w http.ResponseWriter, r *http.Request, id string) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.PurgeVaultNote(r.Context(), user, id)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, `{"ok":true}`}
	})
}

// ---------------------------------------------------------------- the folder handlers

// serveVaultFolderCreate is POST /api/vault/folders (folders.ts:105).
func (reg *Registry) serveVaultFolderCreate(w http.ResponseWriter, r *http.Request) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	in, pok := parseVfCreate(m)
	if !pok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.CreateVaultFolder(r.Context(), user, in, mintClientID, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		status := http.StatusCreated
		if res.Dup {
			status = http.StatusOK
		}
		return sdWriteResult{status, reg.vfFolderBody(r, user, res.ID)}
	})
}

// serveVaultFolderPatch is PATCH /api/vault/folders/:id (folders.ts:135).
func (reg *Registry) serveVaultFolderPatch(w http.ResponseWriter, r *http.Request, id string) {
	m, ok := readJSONObject(r)
	if !ok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	in, pok := parseVfPatch(m)
	if !pok {
		serveWriteJSON(w, vnErrResult(store.WriteInvalidInput))
		return
	}
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.PatchVaultFolder(r.Context(), user, id, in, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, reg.vfFolderBody(r, user, id)}
	})
}

// serveVaultFolderDelete is DELETE /api/vault/folders/:id (folders.ts:173).
func (reg *Registry) serveVaultFolderDelete(w http.ResponseWriter, r *http.Request, id string) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.DeleteVaultFolder(r.Context(), user, id, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		return sdWriteResult{http.StatusOK, `{"ok":true,"unfiled":` + strconv.FormatInt(int64(res.Unfiled), 10) + `}`}
	})
}

// ---------------------------------------------------------------- the imports

// serveVaultImportSparks is POST /api/vault/import/sparks (imports.ts:26):
// {ok, created, skipped, folder_id}.
func (reg *Registry) serveVaultImportSparks(w http.ResponseWriter, r *http.Request) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.ImportVaultFromSparks(r.Context(), user, mintClientID, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		body := `{"ok":true,"created":` + strconv.FormatInt(int64(res.Created), 10) +
			`,"skipped":` + strconv.FormatInt(int64(res.Skipped), 10)
		if res.FolderID != "" {
			body += `,"folder_id":` + jsonStr(res.FolderID)
		}
		body += `}`
		return sdWriteResult{http.StatusOK, body}
	})
}

// serveVaultImportQuicknotes is POST /api/vault/import/quicknotes
// (imports.ts:88).
func (reg *Registry) serveVaultImportQuicknotes(w http.ResponseWriter, r *http.Request) {
	reg.vnRun(w, r, func(user, now string) (store.VnWriteResult, error) {
		return reg.store.ImportVaultFromQuickNotes(r.Context(), user, mintClientID, now)
	}, func(res store.VnWriteResult, user string) sdWriteResult {
		body := `{"ok":true,"created":` + strconv.FormatInt(int64(res.Created), 10) +
			`,"skipped":` + strconv.FormatInt(int64(res.Skipped), 10)
		if res.FolderID != "" {
			body += `,"folder_id":` + jsonStr(res.FolderID)
		}
		body += `}`
		return sdWriteResult{http.StatusOK, body}
	})
}
