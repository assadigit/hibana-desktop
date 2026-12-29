package localapi

// notebook_family_test.go — THE TWIN PORT'S LOCALAPI BATTERY (the
// localnode-free unit shape): the eleven notebook prefs' PATCH walls (junk
// DIES at the write — the zod enums verbatim; the good values land the
// seat), the notebookPrefsOf composition laws (the attr-presence law, the
// 'handwriting' → 'kalam' normalization, the soft junk defaults), the
// scratchpaper route walls (the palette + pattern enums, the honest
// defaults), and the linkdump route walls (the URL normalizer's scheme +
// domain-shape grammar, the idempotent replay, the delete, the clear +
// its restore arm, and every queued op's spelling).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hibana/desktop/internal/store"
)

// nbFamilyBoot boots a warm registry (the localapi_test shape — no
// localnode: the family's arms are unit truths).
func nbFamilyBoot(t *testing.T) (*Registry, *store.Store) {
	t.Helper()
	s, err := store.Open(t.TempDir() + "family.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()
	if err := s.SetMirrorUserID(ctx, "u-1"); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPulled(ctx); err != nil {
		t.Fatal(err)
	}
	reg := New(s)
	return reg, s
}

func nbPatch(t *testing.T, reg *Registry, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	reg.serveSettingsPatch(rec, req)
	return rec
}

// TestNotebookPrefsPatchWalls — the eleven keys' zod walls: every good
// value PATCHes (the seat lands the truth), every junk value dies at the
// 400 (junk NEVER normalizes at the write), and the attr-presence law's
// raw values ride the seat verbatim (” can never be PATCHed — the enum
// has no empty string; the column default alone owns it).
func TestNotebookPrefsPatchWalls(t *testing.T) {
	reg, s := nbFamilyBoot(t)
	good := []struct{ key, value string }{
		{"link_dump_visible", "0"}, {"link_dump_visible", "1"},
		{"scratch_visible", "0"}, {"notes_visible", "1"},
		{"sticky_default_color", `"green"`},
		{"nb_font", `"handwriting"`}, {"nb_font", `"kalam"`},
		{"nb_font_latin", `"default"`}, {"nb_font_latin", `"adabelle"`},
		{"nb_font_fa", `"default"`}, {"nb_font_fa", `"paeez"`},
		{"sticky_font_size", `"s"`}, {"sp_toolbar", `"always"`},
		{"nb_weight", `"bold"`}, {"sp_height", `"l"`},
	}
	for _, g := range good {
		body := `{"` + g.key + `":` + g.value + `}`
		rec := nbPatch(t, reg, body)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `{"ok":true}`) {
			t.Errorf("PATCH %s must answer 200 {ok:true}: %d %s", body, rec.Code, rec.Body.String())
		}
		seat, ok, err := s.SettingsPrefsSeat(context.Background())
		if err != nil || !ok {
			t.Errorf("the seat must exist after PATCH %s: ok=%v err=%v", body, ok, err)
			continue
		}
		if _, has := seat[g.key]; !has {
			t.Errorf("the seat must carry the PATCHed key %s: %v", g.key, seat)
		}
	}
	junk := []struct{ key, value string }{
		{"link_dump_visible", "2"},
		{"scratch_visible", `true`},
		{"sticky_default_color", `"purple"`},
		{"nb_font", `"kalam-extra"`},
		{"nb_font", `""`},
		{"nb_font_latin", `""`},
		{"nb_font_latin", `"made-up-slug"`},
		{"nb_font_fa", `""`},
		{"nb_font_fa", `"kalam"`}, // the FA enum has no legacy slug
		{"sticky_font_size", `"xl"`},
		{"sp_toolbar", `"never"`},
		{"nb_weight", `"heavy"`},
		{"sp_height", `"giant"`},
	}
	for _, j := range junk {
		body := `{"` + j.key + `":` + j.value + `}`
		rec := nbPatch(t, reg, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PATCH %s must die at the 400 (the zod wall — junk never normalizes at the write): %d %s", body, rec.Code, rec.Body.String())
		}
	}
}

// TestNotebookPrefsOfLaws — the composition laws: 'handwriting' →
// 'kalam'; the attr-presence law (” falls to the legacy slug, an
// explicit 'default' overrides, junk answers 'default'); the FA side's
// no-legacy truth; the soft visibility/color/size defaults.
func TestNotebookPrefsOfLaws(t *testing.T) {
	prefs := func(over settingsPrefs) settingsPrefs {
		over.LanguagePref = "en"
		return over
	}
	// the born defaults (the columns' own DEFAULT 1s — the formula's
	// `=== 0 ? 0 : 1` reads them visible; a zero-value decode answers
	// hidden, the web's own formula parity).
	p := notebookPrefsOf(prefs(settingsPrefs{ScratchVisible: 1, NotesVisible: 1}))
	if p.NbFont != "default" || p.NbFontLatin != "default" || p.NbFontFa != "default" ||
		p.StickyColor != "yellow" || p.StickyFontSize != "m" || p.SpToolbar != "auto" ||
		p.NbWeight != "regular" || p.SpHeight != "m" || p.ScratchVisible != 1 || p.NotesVisible != 1 {
		t.Fatalf("the born defaults: %+v", p)
	}
	p = notebookPrefsOf(prefs(settingsPrefs{}))
	if p.ScratchVisible != 0 || p.NotesVisible != 0 {
		t.Fatalf("a zero-value decode answers hidden (the web's own formula parity): %+v", p)
	}
	// 'handwriting' normalizes to 'kalam' and '' falls to it.
	p = notebookPrefsOf(prefs(settingsPrefs{NbFont: "handwriting"}))
	if p.NbFont != "kalam" || p.NbFontLatin != "kalam" {
		t.Fatalf("'handwriting' must normalize to 'kalam' + '' must fall to it: %+v", p)
	}
	// an explicit 'default' overrides the legacy slug.
	p = notebookPrefsOf(prefs(settingsPrefs{NbFont: "kalam", NbFontLatin: "default"}))
	if p.NbFontLatin != "default" {
		t.Fatalf("an explicit 'default' must override the legacy slug: %+v", p)
	}
	// a legacy slug rides the latin column; a pack slug rides it too.
	p = notebookPrefsOf(prefs(settingsPrefs{NbFont: "gloria", NbFontLatin: "stanly-bread"}))
	if p.NbFontLatin != "stanly-bread" || p.NbFont != "gloria" {
		t.Fatalf("a pack slug must ride the latin face: %+v", p)
	}
	// junk answers 'default' (the soft render-side death).
	p = notebookPrefsOf(prefs(settingsPrefs{NbFontLatin: "junk-slug", NbFontFa: "junk-slug"}))
	if p.NbFontLatin != "default" || p.NbFontFa != "default" {
		t.Fatalf("junk must answer 'default' at render: %+v", p)
	}
	// the FA side: no legacy face — junk and the empty column answer default.
	p = notebookPrefsOf(prefs(settingsPrefs{NbFontFa: "paeez"}))
	if p.NbFontFa != "paeez" {
		t.Fatalf("a pack slug must ride the fa face: %+v", p)
	}
	// the visibility zero + the color junk.
	p = notebookPrefsOf(prefs(settingsPrefs{ScratchVisible: 0, NotesVisible: 0, StickyColor: "junk", StickyFontSize: "l", SpToolbar: "always", NbWeight: "bold", SpHeight: "s"}))
	if p.ScratchVisible != 0 || p.NotesVisible != 0 || p.StickyColor != "junk" || p.StickyFontSize != "l" || p.SpToolbar != "always" || p.NbWeight != "bold" || p.SpHeight != "s" {
		t.Fatalf("the stored values must pass through: %+v", p)
	}
	// nbFontAttrs: presence only when a face is chosen.
	if got := nbFontAttrs(notebookPrefsOf(prefs(settingsPrefs{}))); got != "" {
		t.Fatalf("the born state renders NO font attr: %q", got)
	}
	if got := nbFontAttrs(notebookPrefsOf(prefs(settingsPrefs{NbFont: "kalam"}))); got != ` data-nb-font-latin="kalam"` {
		t.Fatalf("the legacy fallback must ride the latin attr: %q", got)
	}
	if got := nbFontAttrs(notebookPrefsOf(prefs(settingsPrefs{NbFontLatin: "adabelle", NbFontFa: "paeez"}))); got != ` data-nb-font-latin="adabelle" data-nb-font-fa="paeez"` {
		t.Fatalf("the pair must ride both attrs: %q", got)
	}
}

// TestScratchPaperRouteWalls — the paper's three arms: the honest
// defaults, the applied write + the LWW verdicts, and the zod walls.
func TestScratchPaperRouteWalls(t *testing.T) {
	reg, s := nbFamilyBoot(t)
	// the GET's honest defaults.
	{
		req := httptest.NewRequest(http.MethodGet, "/api/scratchpaper", nil)
		rec := httptest.NewRecorder()
		reg.serveScratchPaperGet(rec, req)
		if rec.Code != http.StatusOK || rec.Body.String() != `{"content":"","color":"yellow","pattern":"lines","updated_at":null,"revision":0}` {
			t.Fatalf("the never-written GET must answer the born defaults: %d %s", rec.Code, rec.Body.String())
		}
	}
	// the PUT's walls: junk color/pattern/stamp die at 400; the good
	// write answers the server's own shape + queues the op.
	bad := []string{
		`{"color":"purple"}`, `{"pattern":"plaid"}`,
		`{"content":"x","updated_at":"not-a-stamp"}`,
		`{"content":"` + strings.Repeat("x", 20001) + `"}`,
	}
	for _, body := range bad {
		req := httptest.NewRequest(http.MethodPut, "/api/scratchpaper", strings.NewReader(body))
		rec := httptest.NewRecorder()
		reg.serveScratchPaperPut(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("the junk PUT %q must 400: %d %s", truncate(body, 40), rec.Code, rec.Body.String())
		}
	}
	{
		body := `{"content":"the family paper","color":"paper","pattern":"dots"}`
		req := httptest.NewRequest(http.MethodPut, "/api/scratchpaper", strings.NewReader(body))
		rec := httptest.NewRecorder()
		reg.serveScratchPaperPut(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("the good PUT: %d %s", rec.Code, rec.Body.String())
		}
		var out struct {
			OK      bool   `json:"ok"`
			Applied bool   `json:"applied"`
			Content string `json:"content"`
			Color   string `json:"color"`
			Pattern string `json:"pattern"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.OK || !out.Applied || out.Content != "the family paper" || out.Color != "paper" || out.Pattern != "dots" {
			t.Fatalf("the applied PUT must answer the whole row: %s", rec.Body.String())
		}
		var ops int
		if err := s.DB().QueryRow(`SELECT COUNT(*) FROM outbox WHERE entity = 'scratch_paper.patch' AND payload = ?`, body).Scan(&ops); err != nil || ops != 1 {
			t.Errorf("the PUT must queue the RAW body verbatim (got %d err %v)", ops, err)
		}
	}
}

// TestLinkDumpRouteWalls — the normalizer's grammar + the family's
// write shapes: the idempotent replay answers the SAME row, the delete
// answers the row + the op, the clear answers the collection + the op,
// and the restore arm re-lands the rows.
func TestLinkDumpRouteWalls(t *testing.T) {
	reg, s := nbFamilyBoot(t)
	// the normalizer's grammar (normalizeCaptureUrl's own laws).
	norm := map[string]string{
		"https://hibana.ir":          "https://hibana.ir",
		"hibana.ir":                  "https://hibana.ir",
		"www.google.com":             "https://www.google.com",
		"sub.domain.co.ir":           "https://sub.domain.co.ir",
		"blog.example.co.uk":         "https://blog.example.co.uk",
		"http://plain.http/path?q=1": "http://plain.http/path?q=1",
		"https://Keep.Case/Path":     "https://Keep.Case/Path",
		"javascript:alert(1)":        "",
		"data:text/html,x":           "",
		"file:///etc/passwd":         "",
		"localhost":                  "",
		"1.2":                        "",
		"test":                       "",
		"":                           "",
	}
	for in, want := range norm {
		if got := ldNormalizeCaptureURL(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
	// domainOf: lowercased, '' on failure.
	if got := ldDomainOf("https://EXAMPLE.IR/Path"); got != "example.ir" {
		t.Errorf("domainOf: %q", got)
	}
	if got := ldDomainOf("not a url"); got != "" {
		t.Errorf("domainOf junk: %q", got)
	}
	// the capture + the replay through the ROUTE.
	doPost := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/linkdump", strings.NewReader(body))
		rec := httptest.NewRecorder()
		reg.serveLinkDumpCapture(rec, req)
		return rec
	}
	rec := doPost(`{"id":"11111111-1111-4111-8111-111111111111","url":"hibana.ir","note":"the note"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deduped":false`) || !strings.Contains(rec.Body.String(), `"url":"https://hibana.ir"`) {
		t.Fatalf("the capture must normalize + land: %d %s", rec.Code, rec.Body.String())
	}
	rec = doPost(`{"id":"11111111-1111-4111-8111-111111111111","url":"hibana.ir","note":"the note"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deduped":true`) {
		t.Fatalf("the replay must answer the SAME row (deduped): %d %s", rec.Code, rec.Body.String())
	}
	var rows int
	if err := s.DB().QueryRow(`SELECT COUNT(*) FROM link_dumps`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("the capture + replay land ONE row (got %d err %v)", rows, err)
	}
	// the junk walls.
	for _, body := range []string{`{"url":"javascript:x"}`, `{"url":"localhost"}`, `{"url":""}`, `{"id":"not-a-uuid","url":"x.example"}`, `{"url":"` + strings.Repeat("y", 2001) + `"}`} {
		rec = doPost(body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("the junk capture %q must 400: %d %s", truncate(body, 40), rec.Code, rec.Body.String())
		}
	}
	// the delete: the row answers back + the op queues.
	req := httptest.NewRequest(http.MethodDelete, "/api/linkdump/11111111-1111-4111-8111-111111111111", nil)
	rec2 := httptest.NewRecorder()
	reg.serveLinkDumpDelete(rec2, req, "11111111-1111-4111-8111-111111111111")
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), `"ok":true`) {
		t.Fatalf("the delete: %d %s", rec2.Code, rec2.Body.String())
	}
	// the coalesce's create-cancel law: the row's create op is still
	// queued (never synced), so the delete CANCELS BOTH — nothing ships
	// (the never-synced capture ships nothing; the row is already gone
	// locally).
	if rows := queryInt(s, `SELECT COUNT(*) FROM outbox WHERE entity LIKE 'link_dump.%' AND entity_id = '11111111-1111-4111-8111-111111111111'`); rows != 0 {
		t.Errorf("the create+delete pair must cancel out (got %d ops)", rows)
	}
	// the clear + the restore: the collection's whole lifecycle.
	for i := 0; i < 3; i++ {
		doPost(`{"id":"22222222-2222-4222-8222-22222222222` + string(rune('0'+i)) + `","url":"https://x` + string(rune('0'+i)) + `.example","note":null}`)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/linkdump/clear", strings.NewReader(`{}`))
	rec3 := httptest.NewRecorder()
	reg.serveLinkDumpClear(rec3, req)
	if rec3.Code != http.StatusOK || !strings.Contains(rec3.Body.String(), `"cleared":3`) {
		t.Fatalf("the clear must answer the whole collection: %d %s", rec3.Code, rec3.Body.String())
	}
	if rows := queryInt(s, `SELECT COUNT(*) FROM link_dumps`); rows != 0 {
		t.Errorf("the clear must empty the mirror (got %d)", rows)
	}
	// the restore arm: the rows re-land + the clear-restore op carries them.
	req = httptest.NewRequest(http.MethodPost, "/api/linkdump/clear", strings.NewReader(`{"restore":[{"id":"22222222-2222-4222-8222-222222222220","url":"https://x0.example","note":"kept","created_at":"2026-01-01T00:00:00.000Z"}]}`))
	rec4 := httptest.NewRecorder()
	reg.serveLinkDumpClear(rec4, req)
	if rec4.Code != http.StatusOK || !strings.Contains(rec4.Body.String(), `"restored":1`) {
		t.Fatalf("the restore arm: %d %s", rec4.Code, rec4.Body.String())
	}
	if rows := queryInt(s, `SELECT COUNT(*) FROM link_dumps`); rows != 1 {
		t.Errorf("the restore must re-land the row (got %d)", rows)
	}
	var payload string
	if err := s.DB().QueryRow(`SELECT payload FROM outbox WHERE entity = 'link_dump.clear'`).Scan(&payload); err != nil || !strings.Contains(payload, `"restore":[`) || !strings.Contains(payload, `"id":"22222222-2222-4222-8222-222222222220"`) {
		t.Errorf("the clear-restore op must carry the restore body: %q (%v)", payload, err)
	}
	// the GET's envelope: the restored row answers with the wire's own
	// field order (the note LAST — the table's column order).
	req = httptest.NewRequest(http.MethodGet, "/api/linkdump", nil)
	rec5 := httptest.NewRecorder()
	reg.serveLinkDumpList(rec5, req)
	if rec5.Code != http.StatusOK || !strings.Contains(rec5.Body.String(), `"note":"kept"`) {
		t.Fatalf("the list: %d %s", rec5.Code, rec5.Body.String())
	}
	if notePos := strings.Index(rec5.Body.String(), `"note":"kept"`); notePos < strings.Index(rec5.Body.String(), `"updated_at"`) {
		t.Errorf("the note must ride the row's TAIL (the table's column order): %s", rec5.Body.String())
	}
}

func queryInt(s *store.Store, q string) int {
	var n int
	_ = s.DB().QueryRow(q).Scan(&n)
	return n
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
