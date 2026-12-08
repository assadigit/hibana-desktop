package localapi

// vault.go — the S23 vault READ endpoints (spec §15A row S23, §9.2), ported
// query-for-query from the server (src/routes/vault/{folders,notes}.ts at the
// SYNC_REF pin; the samples in docs/desktop/samples/notes.json rows 15-21 +
// 25 pin the shapes):
//
//   - GET /api/vault/bootstrap      src/routes/vault/folders.ts:26 (the
//     sidebar tree: folders + counts + the S105 note index + the tag index +
//     the smart counts incl. has_sparks/has_quicknotes)
//   - GET /api/vault/notes          src/routes/vault/notes.ts:53 (the card
//     list: view/q/tag filters + the 4 sorts + the capped limit; cards are
//     the row minus content plus excerpt/word_count — toCard)
//   - GET /api/vault/notes/:id      src/routes/vault/notes.ts:77 (the full
//     note, editor open)
//   - GET /api/vault/notes/:id/export.md  src/routes/vault/notes.ts:277 (the
//     .md download — text/markdown + Content-Disposition, a Lane B generation
//     from the mirror)
//
// OWNERSHIP (decision 80's frame): every vault arm is PURE JSON or text — no
// ctx render, no me-cache needed; the reads gate on MirrorWarm alone (the
// cold-start passthrough keeps first-run behavior identical to the live
// reads). NO vault route carries an isHtmx branch (the page's own controller
// drives everything through its native-fetch api() helper — notes-page.js),
// so no HX-Request arm exists to fall through: ownership is unconditional on
// a warm mirror (the quicknotes DELETE precedent, S22).
//
// note_folders + vault_notes are DELTA families (SYNC.md §2) already mirrored
// by the pull (UpsertNoteFolder/UpsertVaultNote since S12) — the reads are
// pure mirror queries.
//
// The tags-array sort's localeCompare (folders.ts:100) is pinned to BYTE
// order here: the pinned corpus's tags are ASCII ('ln', 'idea', 'quicknote'),
// where the two orders agree; a non-ASCII collation corner (CLDR's Arabic
// interleaving) is outside every fixture the differential battery drives and
// is recorded rather than silently approximated by a full collation engine.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ---------------------------------------------------------------- the Lookup arm

// lookupVault owns the S23 read surface: every vault GET on a WARM mirror.
// The path grammar mirrors the server's registration set (the whole-set
// families before the /:id arms — /notes/reorder is a POST, never a GET).
func (reg *Registry) lookupVault(r *http.Request, path string) (http.Handler, bool) {
	warm := reg.store.MirrorWarm(r.Context())
	if !warm {
		return nil, false // cold mirror — the live server is the only honest source
	}
	switch {
	case path == "/api/vault/bootstrap" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveVaultBootstrap), true
	case path == "/api/vault/notes" && r.Method == http.MethodGet:
		return http.HandlerFunc(reg.serveVaultNotes), true
	case strings.HasPrefix(path, "/api/vault/notes/"):
		rest := strings.TrimPrefix(path, "/api/vault/notes/")
		if id, ok := pathSuffix(rest, "export.md"); ok && r.Method == http.MethodGet {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveVaultExport(w, r, id)
			}), true
		}
		if rest == "" || strings.Contains(rest, "/") {
			return nil, false // a malformed shape rides the server (its 404 is the contract)
		}
		if r.Method == http.MethodGet {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reg.serveVaultNote(w, r, rest)
			}), true
		}
	}
	return nil, false
}

// pathSuffix reports whether rest is exactly "<id>/<suffix>" and returns the
// id (the pathLeaf twin, for suffixes that are not single words).
func pathSuffix(rest, suffix string) (string, bool) {
	i := strings.LastIndex(rest, "/"+suffix)
	if i <= 0 || i+len(suffix)+1 != len(rest) {
		return "", false
	}
	id := rest[:i]
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

// ---------------------------------------------------------------- the JS text helpers

// jsWsClass is JS's \s class (ES WhiteSpace + LineTerminator) as an RE2
// character-class body — Go's \s is ASCII-only, and the excerpt/trim/
// word-count ports must match the server on every character class.
const jsWsClass = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// jsWhitespace is the same class as a Go cutset (for strings.Trim).
const jsWhitespace = "\t\n\v\f\r " +
	"\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a" +
	"\u2028\u2029\u202f\u205f\u3000\ufeff"

// jsTrimSpace is String.prototype.trim(): both ends, the JS class only.
func jsTrimSpace(s string) string { return strings.Trim(s, jsWhitespace) }

// jsTrimEnd is String.prototype.trimEnd() (excerptOf's tail cut).
func jsTrimEnd(s string) string { return strings.TrimRight(s, jsWhitespace) }

// jsRunesCap is JS slice(0, n) on a UTF-16 string: BMP characters count one
// per rune; astral pairs count two (the vault's titles/bodies cap at UTF-16
// units — NOTE_TITLE_LIMIT 300 / NOTE_BODY_LIMIT 200000 / the excerpt's 160).
func jsRunesCap(s string, n int) string {
	if n < 0 {
		return ""
	}
	units := 0
	for i, r := range s {
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1 // an unpaired surrogate — JS counts its lone unit
		}
		if units+w > n {
			return s[:i]
		}
		units += w
	}
	return s
}

// ---------------------------------------------------------------- toCard's ports (helpers.ts)

// The excerpt pass regexes (compiled once — RE2 shapes of the JS originals;
// every \s is the JS class, expanded via jsWsClass).
var (
	exFenceRe   = regexp.MustCompile("(?s)```.*?```")
	exHeadingRe = regexp.MustCompile(`(?m)^[` + jsWsClass + `]{0,6}#{1,6}[` + jsWsClass + `]+`)
	exQuoteRe   = regexp.MustCompile(`(?m)^[` + jsWsClass + `]{0,3}>[` + jsWsClass + `]?`)
	exTaskRe    = regexp.MustCompile(`(?m)^[ \t]*(?:[-*+]|\d+\.)?[ \t]*\[[ xX]\](?:[ \t]+|$)`)
	exListRe    = regexp.MustCompile(`(?m)^[` + jsWsClass + `]{0,3}(?:[-*+]|\d+\.)[` + jsWsClass + `]+`)
	exLinkRe    = regexp.MustCompile(`!?(\[[^\]]*])\([^)]*\)`)
	exEmphRe    = regexp.MustCompile("[*_~`#]+")
	exHRRe      = regexp.MustCompile(`(?m)^-{3,}[` + jsWsClass + `]*$`)
	exSpaceRe   = regexp.MustCompile("[" + jsWsClass + "]+")
)

// vaultExcerptOf is excerptOf (helpers.ts:102): the first ~160 chars of the
// note as a card excerpt — markdown markers stripped so the card reads like
// the rendered note, newlines flattened to spaces.
func vaultExcerptOf(content string, max int) string {
	plain := exFenceRe.ReplaceAllString(content, " ")
	plain = exHeadingRe.ReplaceAllString(plain, "")
	plain = exQuoteRe.ReplaceAllString(plain, "")
	// S84: task markers stripped BEFORE the list strip (a `- [ ] milk` line
	// would otherwise excerpt as literal `[ ] milk`).
	plain = exTaskRe.ReplaceAllString(plain, "")
	plain = exListRe.ReplaceAllString(plain, "")
	plain = exLinkRe.ReplaceAllString(plain, "$1")
	plain = exEmphRe.ReplaceAllString(plain, "")
	plain = exHRRe.ReplaceAllString(plain, "")
	plain = exSpaceRe.ReplaceAllString(plain, " ")
	plain = jsTrimSpace(plain)
	if len([]rune(plain)) > max {
		return jsTrimEnd(jsRunesCap(plain, max-1)) + "…"
	}
	return plain
}

// vaultWordCount is wordCount (helpers.ts:120): whitespace runs, both scripts.
func vaultWordCount(content string) int {
	trimmed := jsTrimSpace(content)
	if trimmed == "" {
		return 0
	}
	return len(exSpaceRe.Split(trimmed, -1))
}

// The bootstrap's inline-#tag scanner — the same regex family as the client
// parser (word chars + Persian letters + slashes for nested tags). The JS
// (^|[^#\w\u0600-\u06FF]) prefix consumes a character and matchAll resumes
// after the whole match — Go's FindAll non-overlapping scan is the same
// semantics (both consume the prefix; '##x' can never match: the prefix
// class excludes #).
var vaultInlineTagRe = regexp.MustCompile(`(?:^|[^#\w\x{0600}-\x{06FF}])#([\w\x{0600}-\x{06FF}][\w\x{0600}-\x{06FF}/-]*)`)

// vaultNormalizeTags is normalizeTags (helpers.ts:85): trim, drop empties +
// case-insensitive duplicates, cap 24, re-join ", ".
func vaultNormalizeTags(raw string) string {
	seen := map[string]bool{}
	var out []string
	for _, t := range strings.Split(raw, ",") {
		tag := strings.TrimPrefix(jsTrimSpace(t), "#")
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, tag)
		if len(out) >= 24 {
			break
		}
	}
	return strings.Join(out, ", ")
}

// vaultSanitizeIcon is sanitizeIcon (helpers.ts:57): one emoji cluster, no
// control chars, the invisible-noise twins stripped (ZWJ kept — structural
// for family emojis); pasted prose answers NULL (the route stores no icon).
func vaultSanitizeIcon(raw *string) *string {
	if raw == nil {
		return nil
	}
	var b strings.Builder
	for _, r := range *raw {
		if r <= 0x1f || r == 0x7f {
			continue // control chars (newlines included)
		}
		switch r {
		case 0x200b, 0x200c, 0x200e, 0x200f, 0x2028, 0x2029, 0xfeff:
			continue // ZWSP/ZWNJ/LRM/RLM/LS/PS/BOM — the invisible-noise twins
		}
		b.WriteRune(r)
	}
	s := jsTrimSpace(b.String())
	if s == "" {
		return nil
	}
	// Grapheme-ish guard: the code points that carry visible glyphs (ZWJ,
	// variation selectors and keycap merges are joiners, not glyphs).
	cps := []rune(s)
	joiner := func(cp rune) bool { return cp == 0x200d || cp == 0xfe0f || cp == 0x20e3 }
	heavy := 0
	for _, cp := range cps {
		if !joiner(cp) {
			heavy++
		}
	}
	if heavy > 4 || len(cps) > 24 {
		return nil
	}
	hasMerge := false
	for _, cp := range cps {
		if cp == 0xfe0f || cp == 0x20e3 {
			hasMerge = true
		}
	}
	for _, cp := range cps {
		if joiner(cp) {
			continue
		}
		if (cp >= 0x41 && cp <= 0x5a) || (cp >= 0x61 && cp <= 0x7a) {
			return nil // ASCII letters never appear in an emoji cluster
		}
		if cp >= 0x30 && cp <= 0x39 && !hasMerge {
			return nil // a lone digit is prose; keycap digits keep their merge points
		}
	}
	v := s
	return &v
}

// ---------------------------------------------------------------- the wire rows

// vnWire is one vault_notes row in the SELECT * column order (0057 DDL +
// 0059's ALTER-added icon/sort_order trailing — the samples' pinned order).
type vnWire struct {
	ID        string
	UserID    string
	FolderID  *string
	Title     string
	Content   string
	Tags      string
	Starred   int64
	DeletedAt *string
	CreatedAt string
	UpdatedAt string
	Icon      *string
	SortOrder int64
}

// vnScan scans one vault_notes row (SELECT * column order).
func vnScan(sc interface{ Scan(...any) error }) (vnWire, error) {
	var n vnWire
	if err := sc.Scan(&n.ID, &n.UserID, &n.FolderID, &n.Title, &n.Content, &n.Tags,
		&n.Starred, &n.DeletedAt, &n.CreatedAt, &n.UpdatedAt, &n.Icon, &n.SortOrder); err != nil {
		return n, err
	}
	return n, nil
}

const vnSelectCols = `id, user_id, folder_id, title, content, tags, starred, deleted_at, created_at, updated_at, icon, sort_order`

// vnJSON renders one FULL row (GET /:id's note object — the samples' order).
func vnJSON(n vnWire) string {
	return `{"id":` + jsonStr(n.ID) +
		`,"user_id":` + jsonStr(n.UserID) +
		`,"folder_id":` + qnJSONPtr(n.FolderID) +
		`,"title":` + jsonStr(n.Title) +
		`,"content":` + jsonStr(n.Content) +
		`,"tags":` + jsonStr(n.Tags) +
		`,"starred":` + strconv.FormatInt(n.Starred, 10) +
		`,"deleted_at":` + qnJSONPtr(n.DeletedAt) +
		`,"created_at":` + jsonStr(n.CreatedAt) +
		`,"updated_at":` + jsonStr(n.UpdatedAt) +
		`,"icon":` + qnJSONPtr(n.Icon) +
		`,"sort_order":` + strconv.FormatInt(n.SortOrder, 10) +
		`}`
}

// vnCardJSON renders one CARD (toCard: the row minus content, excerpt +
// word_count appended — the samples' order).
func vnCardJSON(n vnWire) string {
	return `{"id":` + jsonStr(n.ID) +
		`,"user_id":` + jsonStr(n.UserID) +
		`,"folder_id":` + qnJSONPtr(n.FolderID) +
		`,"title":` + jsonStr(n.Title) +
		`,"tags":` + jsonStr(n.Tags) +
		`,"starred":` + strconv.FormatInt(n.Starred, 10) +
		`,"deleted_at":` + qnJSONPtr(n.DeletedAt) +
		`,"created_at":` + jsonStr(n.CreatedAt) +
		`,"updated_at":` + jsonStr(n.UpdatedAt) +
		`,"icon":` + qnJSONPtr(n.Icon) +
		`,"sort_order":` + strconv.FormatInt(n.SortOrder, 10) +
		`,"excerpt":` + jsonStr(vaultExcerptOf(n.Content, 160)) +
		`,"word_count":` + strconv.Itoa(vaultWordCount(n.Content)) +
		`}`
}

// vnOwnedNote is ownedNote (ownership.ts:40) on the mirror: the user's note,
// trashed rows included or not.
func vnOwnedNote(ctx context.Context, db *sql.DB, userID, noteID string, includeDeleted bool) (*vnWire, error) {
	q := `SELECT ` + vnSelectCols + ` FROM vault_notes WHERE id = ? AND user_id = ?`
	if !includeDeleted {
		q += ` AND deleted_at IS NULL`
	}
	n, err := vnScan(db.QueryRowContext(ctx, q, noteID, userID))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// ---------------------------------------------------------------- GET /bootstrap

// serveVaultBootstrap is folders.ts:26's port: the flat folder list (each
// with its live note count), the S105 note index (id+title+folder, newest
// first, capped 500), the tag index (manual pills + inline #tags, one vote
// per note per tag), and the smart counts incl. has_sparks/has_quicknotes.
func (reg *Registry) serveVaultBootstrap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	db := reg.store.DB()

	// Folders, the server's own ORDER BY (sort_order, name COLLATE NOCASE).
	folders, err := db.QueryContext(ctx,
		`SELECT id, user_id, parent_id, name, sort_order, created_at, updated_at, icon
		 FROM note_folders WHERE user_id = ? ORDER BY sort_order, name COLLATE NOCASE`, user)
	if err != nil {
		http.Error(w, "localapi: vault bootstrap folders", http.StatusInternalServerError)
		return
	}
	type folderRow struct {
		ID, UserID, Name, CreatedAt, UpdatedAt string
		ParentID, Icon                         *string
		SortOrder                              int64
	}
	var folderList []folderRow
	for folders.Next() {
		var f folderRow
		if err := folders.Scan(&f.ID, &f.UserID, &f.ParentID, &f.Name, &f.SortOrder, &f.CreatedAt, &f.UpdatedAt, &f.Icon); err != nil {
			folders.Close()
			http.Error(w, "localapi: vault bootstrap folder scan", http.StatusInternalServerError)
			return
		}
		folderList = append(folderList, f)
	}
	folders.Close()
	if err := folders.Err(); err != nil {
		http.Error(w, "localapi: vault bootstrap folders walk", http.StatusInternalServerError)
		return
	}

	// The live per-folder counts (GROUP BY folder_id — the NULL bucket keys ""
	// like the server's countByFolder).
	countByFolder := map[string]int64{}
	counts, err := db.QueryContext(ctx,
		`SELECT folder_id, COUNT(*) FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL GROUP BY folder_id`, user)
	if err != nil {
		http.Error(w, "localapi: vault bootstrap counts", http.StatusInternalServerError)
		return
	}
	for counts.Next() {
		var fid sql.NullString
		var n int64
		if err := counts.Scan(&fid, &n); err != nil {
			counts.Close()
			http.Error(w, "localapi: vault bootstrap count scan", http.StatusInternalServerError)
			return
		}
		key := ""
		if fid.Valid {
			key = fid.String
		}
		countByFolder[key] = n
	}
	counts.Close()

	var unfiled int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL AND folder_id IS NULL`, user).Scan(&unfiled); err != nil {
		http.Error(w, "localapi: vault bootstrap unfiled", http.StatusInternalServerError)
		return
	}
	var sparks int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects WHERE user_id = ? AND status = 'spark' AND deleted_at IS NULL`, user).Scan(&sparks); err != nil {
		http.Error(w, "localapi: vault bootstrap sparks", http.StatusInternalServerError)
		return
	}
	var quicknotes int64
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM quick_notes WHERE user_id = ? AND deleted_at IS NULL`, user).Scan(&quicknotes); err != nil {
		http.Error(w, "localapi: vault bootstrap quicknotes", http.StatusInternalServerError)
		return
	}

	// The S105 note index — newest first, capped 500 (the sidebar's rows).
	idxRows, err := db.QueryContext(ctx,
		`SELECT id, title, folder_id FROM vault_notes WHERE user_id = ? AND deleted_at IS NULL ORDER BY updated_at DESC LIMIT 500`, user)
	if err != nil {
		http.Error(w, "localapi: vault bootstrap index", http.StatusInternalServerError)
		return
	}
	type idxRow struct {
		ID, Title string
		FolderID  *string
	}
	var noteIndex []idxRow
	for idxRows.Next() {
		var ix idxRow
		if err := idxRows.Scan(&ix.ID, &ix.Title, &ix.FolderID); err != nil {
			idxRows.Close()
			http.Error(w, "localapi: vault bootstrap index scan", http.StatusInternalServerError)
			return
		}
		noteIndex = append(noteIndex, ix)
	}
	idxRows.Close()

	// The tag index + the smart counts: one walk over the user's every vault
	// note (tags CSV + content, starred, deleted_at) — trashed rows count only
	// toward trash, exactly like the server's loop.
	notes, err := db.QueryContext(ctx,
		`SELECT tags, content, starred, deleted_at FROM vault_notes WHERE user_id = ?`, user)
	if err != nil {
		http.Error(w, "localapi: vault bootstrap notes", http.StatusInternalServerError)
		return
	}
	type tagEntry struct {
		tag   string
		count int
	}
	tagIndex := map[string]*tagEntry{}
	var all, starredN, trashN int64
	for notes.Next() {
		var tags, content string
		var starred int64
		var deletedAt sql.NullString
		if err := notes.Scan(&tags, &content, &starred, &deletedAt); err != nil {
			notes.Close()
			http.Error(w, "localapi: vault bootstrap note scan", http.StatusInternalServerError)
			return
		}
		if deletedAt.Valid {
			trashN++
			continue
		}
		all++
		if starred == 1 {
			starredN++
		}
		bump := func(tag string) {
			key := strings.ToLower(tag)
			if e, ok := tagIndex[key]; ok {
				e.count++
			} else {
				tagIndex[key] = &tagEntry{tag: tag, count: 1}
			}
		}
		// Manual pills: one vote each (the stored CSV is already normalizeTags'
		// deduped form); the seen set guards only the INLINE votes.
		seen := map[string]bool{}
		for _, t := range strings.Split(tags, ",") {
			tag := strings.TrimPrefix(jsTrimSpace(t), "#")
			if tag != "" {
				seen[strings.ToLower(tag)] = true
				bump(tag)
			}
		}
		for _, m := range vaultInlineTagRe.FindAllStringSubmatch(content, -1) {
			tag := m[1]
			if tag != "" && !seen[strings.ToLower(tag)] {
				seen[strings.ToLower(tag)] = true
				bump(tag)
			}
		}
	}
	notes.Close()
	if err := notes.Err(); err != nil {
		http.Error(w, "localapi: vault bootstrap notes walk", http.StatusInternalServerError)
		return
	}

	// tags: count DESC, then the tag's localeCompare — byte order is the
	// pinned corpus's order (the file header records the collation corner).
	tags := make([]*tagEntry, 0, len(tagIndex))
	for _, e := range tagIndex {
		tags = append(tags, e)
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].count != tags[j].count {
			return tags[i].count > tags[j].count
		}
		return strings.Compare(tags[i].tag, tags[j].tag) < 0
	})

	var b strings.Builder
	b.WriteString(`{"folders":[`)
	for i, f := range folderList {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":` + jsonStr(f.ID) +
			`,"user_id":` + jsonStr(f.UserID) +
			`,"parent_id":` + qnJSONPtr(f.ParentID) +
			`,"name":` + jsonStr(f.Name) +
			`,"sort_order":` + strconv.FormatInt(f.SortOrder, 10) +
			`,"created_at":` + jsonStr(f.CreatedAt) +
			`,"updated_at":` + jsonStr(f.UpdatedAt) +
			`,"icon":` + qnJSONPtr(f.Icon) +
			`,"note_count":` + strconv.FormatInt(countByFolder[f.ID], 10) +
			`}`)
	}
	b.WriteString(`],"noteIndex":[`)
	for i, ix := range noteIndex {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":` + jsonStr(ix.ID) +
			`,"title":` + jsonStr(ix.Title) +
			`,"folder_id":` + qnJSONPtr(ix.FolderID) +
			`}`)
	}
	b.WriteString(`],"tags":[`)
	for i, e := range tags {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"tag":` + jsonStr(e.tag) +
			`,"count":` + strconv.Itoa(e.count) +
			`}`)
	}
	b.WriteString(`],"counts":{"all":` + strconv.FormatInt(all, 10) +
		`,"starred":` + strconv.FormatInt(starredN, 10) +
		`,"trash":` + strconv.FormatInt(trashN, 10) +
		`,"unfiled":` + strconv.FormatInt(unfiled, 10) +
		`,"has_sparks":` + jsBool(sparks > 0) +
		`,"has_quicknotes":` + jsBool(quicknotes > 0) +
		`}}`)
	serveJSON(w, b.String())
}

// jsBool renders a Go bool as the JSON literal.
func jsBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// ---------------------------------------------------------------- GET /notes (the list)

// serveVaultNotes is notes.ts:53's port: noteFilters' WHERE build (view/q/tag
// + the folder scope), the four sorts, the capped limit — cards out.
func (reg *Registry) serveVaultNotes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	q := r.URL.Query()
	db := reg.store.DB()

	// noteFilters (notes.ts:22) — the exact WHERE grammar, clauses and params
	// in the server's own order.
	where := []string{"user_id = ?"}
	params := []any{user}
	view := q.Get("view")
	if view == "" {
		view = "all"
	}
	// The Trash view shows ONLY soft-deleted notes; every other view only live ones.
	if view == "trash" {
		where = append(where, "deleted_at IS NOT NULL")
	} else {
		where = append(where, "deleted_at IS NULL")
	}
	if view == "folder" {
		if folderID := q.Get("folder"); folderID == "none" {
			where = append(where, "folder_id IS NULL") // the Unfiled pseudo-folder
		} else {
			where = append(where, "folder_id = ?")
			params = append(params, folderID)
		}
	}
	if view == "starred" {
		where = append(where, "starred = 1")
	}
	if qv := jsTrimSpace(q.Get("q")); qv != "" {
		where = append(where, `(title LIKE ? ESCAPE '\' OR content LIKE ? ESCAPE '\')`)
		like := "%" + jsLikeEscape(qv) + "%"
		params = append(params, like, like)
	}
	if tv := strings.TrimPrefix(jsTrimSpace(q.Get("tag")), "#"); tv != "" {
		safe := jsLikeEscape(tv)
		where = append(where, `(',' || REPLACE(tags, ' ', '') || ',' LIKE ? ESCAPE '\' OR content LIKE ? ESCAPE '\')`)
		params = append(params, "%,"+safe+",%", "%#"+safe+"%")
	}

	// The sort (notes.ts:56-66): 'manual' = the drag rank (S86) with the
	// updated_at DESC tiebreak — a note created after a reorder lands at 0
	// and ties to the top.
	sortQ := q.Get("sort")
	if sortQ == "" {
		sortQ = "updated"
	}
	orderBy := "updated_at DESC"
	switch sortQ {
	case "created":
		orderBy = "created_at DESC"
	case "title":
		orderBy = "title COLLATE NOCASE ASC"
	case "manual":
		orderBy = "sort_order ASC, updated_at DESC"
	}

	// The limit (notes.ts:67): Number(x) || 200, clamped 1..500 — '0' and
	// NaN arms fall back to the default exactly like JS.
	limit := 200
	if v := q.Get("limit"); v != "" {
		if n, perr := strconv.ParseFloat(v, 64); perr == nil {
			if n < 1 {
				n = 1
			}
			if n > 500 {
				n = 500
			}
			limit = int(n)
		}
	}

	rows, err := db.QueryContext(ctx,
		`SELECT `+vnSelectCols+` FROM vault_notes WHERE `+strings.Join(where, " AND ")+
			` ORDER BY `+orderBy+` LIMIT `+strconv.Itoa(limit), params...)
	if err != nil {
		http.Error(w, "localapi: vault notes list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var b strings.Builder
	b.WriteString(`{"notes":[`)
	first := true
	for rows.Next() {
		n, err := vnScan(rows)
		if err != nil {
			http.Error(w, "localapi: vault notes scan", http.StatusInternalServerError)
			return
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(vnCardJSON(n))
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "localapi: vault notes walk", http.StatusInternalServerError)
		return
	}
	b.WriteString(`]}`)
	serveJSON(w, b.String())
}

// jsLikeEscape is the LIKE escape pass (notes.ts:38): backslash, % and _
// each gain a backslash (ESCAPE '\').
func jsLikeEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\\' || r == '%' || r == '_' {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------------------------------------------------------------- GET /notes/:id

// serveVaultNote is notes.ts:77's port: the full note (content included),
// trashed rows included (the editor's trash view opens them).
func (reg *Registry) serveVaultNote(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, err := vnOwnedNote(ctx, reg.store.DB(), user, id, true)
	if err != nil {
		http.Error(w, "localapi: vault note read", http.StatusInternalServerError)
		return
	}
	if n == nil {
		notFound(w)
		return
	}
	serveJSON(w, `{"note":`+vnJSON(*n)+`}`)
}

// ---------------------------------------------------------------- GET /notes/:id/export.md

// The slug pass (notes.ts:281-282): runs of chars outside [\w Persian -] →
// '-', dashes collapsed, the anchors trimmed, 60 UTF-16 units, 'note' fallback.
var (
	exportSlugRunRe  = regexp.MustCompile(`[^\w\x{0600}-\x{06FF}-]+`)
	exportSlugDashRe = regexp.MustCompile(`-+`)
	exportSlugEdgeRe = regexp.MustCompile(`^-|-$`)
)

// serveVaultExport is notes.ts:277's port — the single-note .md download: the
// slugified-title filename (ASCII fallback "note", no header injection), the
// '# title' + body bytes, text/markdown + Content-Disposition + no-store.
func (reg *Registry) serveVaultExport(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	user, ok, err := reg.store.MirrorUserID(ctx)
	if err != nil || !ok {
		notFound(w)
		return
	}
	n, err := vnOwnedNote(ctx, reg.store.DB(), user, id, true)
	if err != nil {
		http.Error(w, "localapi: vault export read", http.StatusInternalServerError)
		return
	}
	if n == nil {
		notFound(w) // errJson(not_found): the 404 JSON arm, exactly like the server
		return
	}
	slug := exportSlugRunRe.ReplaceAllString(jsTrimSpace(n.Title), "-")
	slug = exportSlugDashRe.ReplaceAllString(slug, "-")
	slug = exportSlugEdgeRe.ReplaceAllString(slug, "")
	slug = jsRunesCap(slug, 60)
	if slug == "" {
		slug = "note"
	}
	body := n.Content
	if t := jsTrimSpace(n.Title); t != "" {
		body = "# " + t + "\n\n" + n.Content
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition",
		`attachment; filename="`+slug+`.md"; filename*=UTF-8''`+jsEncodeURIComponent(slug)+`.md`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// jsEncodeURIComponent is JS encodeURIComponent (the filename* arm): the
// unreserved set A-Za-z0-9 -_.!~*'() passes, everything else percent-encodes
// per UTF-8 byte.
func jsEncodeURIComponent(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			r == '-' || r == '_' || r == '.' || r == '!' || r == '~' || r == '*' || r == '\'' || r == '(' || r == ')' {
			b.WriteRune(r)
			continue
		}
		if r <= 0x7F {
			fmt.Fprintf(&b, "%%%02X", r)
			continue
		}
		var buf [4]byte
		n := utf8.EncodeRune(buf[:], r)
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "%%%02X", buf[i])
		}
	}
	return b.String()
}
