package store

// media_test.go — THE S25 MEDIA LANE'S STORE BATTERY: the enqueue's
// server-identical grammar (the caps, the mime list, the sniff — the same
// verdicts the live route renders), the queue's FIFO lifecycle (the
// requeue sweep, the dead-letter + revive, the drop-with-file), the
// instant cache write, and THE 500 MB LRU CAP's eviction (including the
// never-evict-a-queue-entry law — the cache's own bytes only).

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// pngBytesFor builds a sniffable PNG payload (the 8-byte magic + padding).
func pngBytesFor(n int) []byte {
	b := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	for len(b) < n {
		b = append(b, 0x41)
	}
	return b
}

func openMediaStore(t *testing.T) *Store {
	t.Helper()
	s := openTestStore(t)
	if err := s.SetMediaDir(filepath.Join(t.TempDir(), "media")); err != nil {
		t.Fatalf("SetMediaDir: %v", err)
	}
	return s
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func TestMediaEnqueueValidatesTheServersGrammar(t *testing.T) {
	ctx := context.Background()
	s := openMediaStore(t)
	now := "2026-12-08T00:00:00.000Z"

	// A valid PNG screenshot — queued, the body minted an id.
	id, err := s.EnqueueMediaUpload(ctx, "screenshot", "11111111-2222-4333-8444-555555555555",
		`{"fileName":"shot.png","mimeType":"image/png","dataBase64":"PLACEHOLDER"}`,
		b64(pngBytesFor(64)), "", now)
	if err != nil {
		t.Fatalf("valid screenshot enqueue: %v", err)
	}
	if id == "" || !uuidOK(id) {
		t.Fatalf("minted id %q invalid", id)
	}
	rows, err := s.ListMediaQueue(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("queue rows: %v %d", err, len(rows))
	}
	if !strings.Contains(rows[0].Body, `"id":"`+id+`"`) {
		t.Fatalf("stored body carries the id: %s", rows[0].Body)
	}

	// The verdicts, one by one (each the server's own 400 arm):
	bad := []struct {
		name, body, data string
	}{
		{"oversized base64", `{"fileName":"x.png","mimeType":"image/png","dataBase64":"A"}`, strings.Repeat("A", 5_000_001)},
		{"mime outside the list", `{"fileName":"x","mimeType":"application/x-msdownload","dataBase64":"QUJD"}`, b64(pngBytesFor(16))},
		{"mime_mismatch (PNG declared, JPEG sniffed)", `{"fileName":"x.jpg","mimeType":"image/png","dataBase64":"QUJD"}`, b64([]byte{0xff, 0xd8, 0xff, 0x00, 0x00})},
		{"fileName too long", `{"fileName":"` + strings.Repeat("x", 201) + `","mimeType":"image/png","dataBase64":"QUJD"}`, b64(pngBytesFor(16))},
		{"empty fileName", `{"fileName":"","mimeType":"image/png","dataBase64":"QUJD"}`, b64(pngBytesFor(16))},
		{"undecodable base64", `{"fileName":"x","mimeType":"image/png","dataBase64":"!!!"}`, "!!!"},
	}
	for _, c := range bad {
		if _, err := s.EnqueueMediaUpload(ctx, "screenshot", "11111111-2222-4333-8444-555555555555", c.body, c.data, "", now); err == nil {
			t.Errorf("%s: expected a rejection, got none", c.name)
		}
	}

	// The text formats sniff null (a csv passes with matching bytes).
	if _, err := s.EnqueueMediaUpload(ctx, "screenshot", "11111111-2222-4333-8444-555555555555",
		`{"fileName":"notes.csv","mimeType":"text/csv","dataBase64":"QUJD"}`, "QUJD", "", now); err != nil {
		t.Fatalf("csv enqueue: %v", err)
	}

	// The banner grammar: valid, then the 3.5 MB cap + the mime regex +
	// the sniff.
	if _, err := s.EnqueueMediaUpload(ctx, "banner", "11111111-2222-4333-8444-555555555555",
		`{"dataBase64":"`+b64(pngBytesFor(64))+`","mimeType":"image/png"}`,
		b64(pngBytesFor(64)), "", now); err != nil {
		t.Fatalf("banner enqueue: %v", err)
	}
	if _, err := s.EnqueueMediaUpload(ctx, "banner", "11111111-2222-4333-8444-555555555555",
		`{"dataBase64":"A","mimeType":"image/gif"}`, b64([]byte{0x47, 0x49, 0x46, 0x38, 0x39}), "", now); err == nil {
		t.Errorf("banner gif: expected the mime regex rejection")
	}
	if _, err := s.EnqueueMediaUpload(ctx, "banner", "11111111-2222-4333-8444-555555555555",
		`{"dataBase64":"A","mimeType":"image/png"}`, strings.Repeat("A", 3_500_001), "", now); err == nil {
		t.Errorf("banner 3.5MB cap: expected a rejection")
	}

	// The file lives under the media dir's queue/ + the bytes match.
	files, err := listFiles(t, s, "queue")
	if err != nil || len(files) != 3 {
		t.Fatalf("queue files: %v %d (want 3: the png + the csv + the banner)", err, len(files))
	}
}

func TestMediaQueueLifecycle(t *testing.T) {
	ctx := context.Background()
	s := openMediaStore(t)
	now := "2026-12-08T00:00:00.000Z"
	target := "11111111-2222-4333-8444-555555555555"

	id, err := s.EnqueueMediaUpload(ctx, "screenshot", target,
		`{"fileName":"shot.png","mimeType":"image/png","dataBase64":"A"}`,
		b64(pngBytesFor(32)), "", now)
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	// The requeue sweep: inflight → pending.
	if err := s.SetMediaQueueState(ctx, 1, MediaQueueStateInflight); err != nil {
		t.Fatalf("inflight: %v", err)
	}
	if n, err := s.RequeueInflightMedia(ctx); err != nil || n != 1 {
		t.Fatalf("requeue: %v %d", err, n)
	}

	// The bytes read back exactly.
	e, ok, err := s.NextMediaQueue(ctx)
	if err != nil || !ok {
		t.Fatalf("next: %v %v", err, ok)
	}
	raw, err := s.ReadMediaQueueFile(e)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if len(raw) != 32 || raw[0] != 0x89 {
		t.Fatalf("bytes round-trip: %d bytes, head %x", len(raw), raw[0])
	}
	_ = id

	// The attempts ladder + the dead-letter + the revive.
	if n, err := s.MarkMediaQueueAttempt(ctx, e.Seq, "server error 500"); err != nil || n != 1 {
		t.Fatalf("attempt: %v %d", err, n)
	}
	if err := s.SetMediaQueueState(ctx, e.Seq, MediaQueueStateDead); err != nil {
		t.Fatalf("dead: %v", err)
	}
	// Dead rows are skipped by the FIFO head.
	if _, ok, _ := s.NextMediaQueue(ctx); ok {
		t.Fatalf("dead row should be skipped")
	}
	if err := s.RetryMediaQueue(ctx, e.Seq); err != nil {
		t.Fatalf("retry: %v", err)
	}
	e2, ok, _ := s.NextMediaQueue(ctx)
	if !ok || e2.Seq != e.Seq || e2.Attempts != 0 {
		t.Fatalf("revived row: %+v", e2)
	}

	// The drop removes the row AND the file.
	if err := s.DropMediaQueue(ctx, e.Seq); err != nil {
		t.Fatalf("drop: %v", err)
	}
	files, _ := listFiles(t, s, "queue")
	if len(files) != 0 {
		t.Fatalf("queue file should be gone: %v", files)
	}
	if rows, _ := s.ListMediaQueue(ctx); len(rows) != 0 {
		t.Fatalf("queue row should be gone: %v", rows)
	}

	// The orphan sweep: a stray file with no row dies at boot.
	stray := filepath.Join(s.media.dir, "queue", "stray.bin")
	if err := writeFileB(stray, []byte("orphan")); err != nil {
		t.Fatalf("stray: %v", err)
	}
	if err := s.SweepOrphanMediaFiles(ctx); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	files, _ = listFiles(t, s, "queue")
	if len(files) != 0 {
		t.Fatalf("orphan survived: %v", files)
	}
}

func TestMediaCacheAndCap(t *testing.T) {
	ctx := context.Background()
	s := openMediaStore(t)

	// Two cache entries, the LRU order by the touch. The stamps must be
	// DISTINCT (isoLayout's millisecond floor — two writes inside one ms
	// tie and the tie-break is the key, not the clock), so sleep a tick
	// between the writes + the touch.
	if err := s.PutMediaFile(ctx, "shot:a", "image/png", pngBytesFor(10)); err != nil {
		t.Fatalf("put a: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	if err := s.PutMediaFile(ctx, "shot:b", "image/png", pngBytesFor(10)); err != nil {
		t.Fatalf("put b: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	// Touch a (the newer use) — b becomes the LRU victim.
	if _, mime, ok, err := s.GetMediaFile(ctx, "shot:a"); err != nil || !ok || mime != "image/png" {
		t.Fatalf("get a: %v %v %q", err, ok, mime)
	}

	// The never-evict law: a QUEUED entry's bytes live under queue/, and
	// the cap never touches that directory (the structural separation).
	now := "2026-12-08T00:00:00.000Z"
	if _, err := s.EnqueueMediaUpload(ctx, "screenshot", "11111111-2222-4333-8444-555555555555",
		`{"fileName":"q.png","mimeType":"image/png","dataBase64":"A"}`,
		b64(pngBytesFor(16)), "", now); err != nil {
		t.Fatalf("queue enqueue: %v", err)
	}

	// The eviction: shrink the cap to 15 bytes (two entries of 10 = 20 →
	// one goes; the LRU is b — a was touched).
	old := MediaCapBytes
	MediaCapBytes = 15
	defer func() { MediaCapBytes = old }()
	if err := s.EnforceMediaCap(ctx); err != nil {
		t.Fatalf("cap: %v", err)
	}
	if n, _ := s.MediaTotalBytes(ctx); n != 10 {
		t.Fatalf("cap total: %d (want 10)", n)
	}
	if _, _, ok, _ := s.GetMediaFile(ctx, "shot:b"); ok {
		t.Fatalf("the LRU victim survived")
	}
	// The queue's bytes + row survive the sweep untouched.
	if rows, _ := s.ListMediaQueue(ctx); len(rows) != 1 {
		t.Fatalf("queue survived the cap: %v", rows)
	}
	files, _ := listFiles(t, s, "queue")
	if len(files) != 1 {
		t.Fatalf("queue bytes survived: %v", files)
	}
}

func listFiles(t *testing.T, s *Store, sub string) ([]string, error) {
	t.Helper()
	entries, err := readDirNames(filepath.Join(s.media.dir, sub))
	return entries, err
}

// readDirNames lists a directory's file names (the test's own helper).
func readDirNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// writeFileB writes test bytes.
func writeFileB(path string, b []byte) error {
	return os.WriteFile(path, b, 0o644)
}
