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
