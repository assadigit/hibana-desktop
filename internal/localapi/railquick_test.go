package localapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hibana/desktop/internal/store"
)

func TestM9RailServeQuick(t *testing.T) {
	s, err := store.Open(t.TempDir() + "/rail-quick.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()
	if err := s.SetMirrorUserID(ctx, "u-rail"); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPulled(ctx); err != nil {
		t.Fatal(err)
	}
	// M14: the rail's Coming-up window needs the me-cache's tz — the gate
	// matches the fragment arms' (the real app's login round captures the
	// trio, so a warm mirror carries it; the quick test seeds the same
	// state the boot produces).
	if err := s.PutChrome(ctx, "me", "application/json", "", `{"user":{"id":"u-rail","language_pref":"en","timezone":"UTC"}}`); err != nil {
		t.Fatal(err)
	}
	reg := New(s)
	req := httptest.NewRequest(http.MethodGet, "/api/rail", nil)
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		h, ok := reg.Lookup(req)
		if !ok {
			t.Error("the warm rail arm must own")
			close(done)
			return
		}
		h.ServeHTTP(rec, req)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the rail handler HUNG")
	}
	if rec.Code != 200 {
		t.Fatalf("status %d body %.200s", rec.Code, rec.Body.String())
	}
	t.Logf("body head: %.200s", rec.Body.String())
}
