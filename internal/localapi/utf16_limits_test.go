package localapi

// utf16_limits_test.go — the JS-unit length regression battery (the
// maintenance bug report: "you can't set Emojies for tasks"). The web's Zod
// schemas count UTF-16 code units (JS String.length — an astral emoji counts
// 2, a Persian letter 1); the ported byte-length checks rejected every
// multi-codepoint emoji (VS16 pairs like ❤️, flags, keycaps, skin tones) and
// halved every Farsi character limit. These tests pin the true contract:
// the same bodies the real server accepts must pass the local validators,
// and the unit bounds (not byte bounds) must still reject.
//
// The differential batteries (difftest_*) carry the parity proof against the
// real server; this file is the fast, always-on guard.

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"hibana/desktop/internal/store"
)

func TestSadhanaEmojiUtf16Limits(t *testing.T) {
	reg := New(seedMirror(t))

	// Every multi-codepoint emoji the picker offers: >4 bytes, ≤4 UTF-16
	// units — the web accepts each, the byte check rejected each (the bug).
	for _, emoji := range []string{"❤️", "🇮🇷", "1️⃣", "✌🏻"} {
		body := `{"title":"emoji task","quadrant":1,"emoji":"` + emoji + `"}`
		rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks", body)
		if rec.Code != http.StatusCreated {
			t.Errorf("create with emoji %q (bytes=%d units=%d): status %d, body %s",
				emoji, len(emoji), store.JSUtf16Len(emoji), rec.Code, rec.Body.String())
		}
	}

	// The unit bound still binds: 5 units rejects exactly like the web's
	// z.string().max(4).
	if rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks",
		`{"title":"five","quadrant":1,"emoji":"hello"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("5-unit emoji must stay rejected, got %d: %s", rec.Code, rec.Body.String())
	}

	// PATCH the emoji on an existing task (the page's own flow: pickE fires
	// api PATCH {emoji} — the exact call the bug report walked).
	rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks", `{"title":"patch target","quadrant":2,"emoji":"📌"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup create: %d %s", rec.Code, rec.Body.String())
	}
	var id string
	{
		var m map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("decode create response: %v", err)
		}
		id, _ = m["id"].(string)
	}
	if id == "" {
		t.Fatalf("no id in create response: %s", rec.Body.String())
	}
	// ✌🏿 = U+270C + U+1F3FF: 7 bytes, 3 UTF-16 units — over 4 bytes (the old
	// bug), inside the web's 4-unit cap.
	if rec := writeReq(t, reg, http.MethodPatch, "/api/sadhana/tasks/"+id, `{"emoji":"✌🏿"}`); rec.Code != http.StatusOK {
		t.Errorf("patch emoji to a skin-toned glyph: status %d, body %s",
			rec.Code, rec.Body.String())
	}
}

func TestSadhanaTitleUtf16Limits(t *testing.T) {
	s := seedMirror(t)
	// The board read needs the me-cache (the lang/tz ctx source).
	if err := s.PutChrome(context.Background(), "me", "application/json", `W/"abc"`, `{"user":{"id":"u-1"}}`); err != nil {
		t.Fatalf("put me: %v", err)
	}
	reg := New(s)

	// A 255-unit Farsi title = 510 bytes: the web's max(255) accepts it,
	// the old byte check rejected it at 127 chars.
	fa255 := strings.Repeat("ی", 255)
	if n := store.JSUtf16Len(fa255); n != 255 {
		t.Fatalf("fixture: want 255 units, got %d", n)
	}
	if rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks",
		`{"title":"`+fa255+`","quadrant":1}`); rec.Code != http.StatusCreated {
		t.Errorf("255-unit Farsi title: status %d, body %s", rec.Code, rec.Body.String())
	}

	fa256 := strings.Repeat("ی", 256)
	if rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks",
		`{"title":"`+fa256+`","quadrant":1}`); rec.Code != http.StatusBadRequest {
		t.Errorf("256-unit Farsi title must stay rejected, got %d", rec.Code)
	}

	// The emoji survives the round trip into the board read (the card's
	// painted truth).
	rec := writeReq(t, reg, http.MethodPost, "/api/sadhana/tasks", `{"title":"read back","quadrant":3,"emoji":"🇮🇷"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("read-back create: %d %s", rec.Code, rec.Body.String())
	}
	board := writeReq(t, reg, http.MethodGet, "/api/sadhana", "")
	if board.Code != http.StatusOK {
		t.Fatalf("board read: %d", board.Code)
	}
	if !strings.Contains(board.Body.String(), `"emoji":"🇮🇷"`) {
		t.Errorf("the created emoji did not survive into the board read: %s", board.Body.String()[:200])
	}
}

func TestSprintAndSparksEmojiUtf16Limits(t *testing.T) {
	s := seedMirror(t)
	// The seeded legacy DRAFT would 409 draft_exists (the web's own guard:
	// one draft per project); clear it so this create is the honest path.
	if _, err := s.DB().ExecContext(context.Background(), `DELETE FROM sprints WHERE is_draft = 1`); err != nil {
		t.Fatalf("clear drafts: %v", err)
	}
	reg := New(s)

	// The sprint emoji grammar: z.string().trim().max(16).regex(EMOJI_TOKEN_RE)
	// — 16 UNITS. A ZWJ family is 11 units / 25 bytes: the byte check
	// rejected it; the server's regex accepts it.
	family := "👨‍👩‍👧‍👦"
	if n := store.JSUtf16Len(family); n != 11 {
		t.Fatalf("fixture: family is %d units, want 11", n)
	}
	// started_at + ended_at make it a STARTED create — the seeded legacy
	// draft would otherwise 409 draft_exists (the web's own guard).
	rec := writeReq(t, reg, http.MethodPost, "/api/projects/p1/sprints",
		`{"name":"emoji sprint","emoji":"`+family+`","started_at":"2026-12-01","ended_at":"2026-12-31"}`)
	if rec.Code != http.StatusCreated {
		t.Errorf("sprint create with the ZWJ family emoji: status %d, body %s", rec.Code, rec.Body.String())
	}

	// The spark-folder icon: the same token grammar at 16 units.
	rec = writeReq(t, reg, http.MethodPost, "/api/projects/sparks/folders", `{"name":"emoji folder","icon":"`+family+`"}`)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Errorf("folder create with the family icon: status %d, body %s", rec.Code, rec.Body.String())
	}
}
