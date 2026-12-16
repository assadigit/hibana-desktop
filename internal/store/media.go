package store

// media.go — THE S25 MEDIA LANE (spec §15A row S25 + §9.3): the offline
// upload queue's store half + the thumbnail cache's file layer + the
// 500 MB LRU cap's eviction.
//
// THE QUEUE'S OWN TABLE, NOT THE OUTBOX (the watch-out's own law): the
// outbox drains JSON bodies through pathFor + the JSON Request seam; an
// upload's payload is base64 IMAGE BYTES that live on disk (the drain reads
// the file, re-wraps it in the validated JSON body, and ships the route's
// own request). media_queue carries the FIFO accounting (seq/attempts/
// state — the outbox's own vocabulary) + the body + the bytes' file path.
//
// THE SERVER'S OWN CHECKS, IDENTICAL (spec §9.3's hard law — the
// differential's live arm enforces them, so the local arm must reject
// exactly the same payloads with the same verdicts):
//   - screenshot POST (media.ts:122 + uploadScreenshotSchema): the 5 MB
//     base64 cap (5_000_000 CHARS — the schema's own bound), the
//     UPLOAD_FILE_MIMES allow-list, the magic-byte sniff (SNIFF_EXPECTED —
//     the declared mime must match the sniffed container), the fileName
//     1..200 grammar + the caption ≤1000 + the ≤120_000-char thumb;
//   - banner PUT (projects/index.ts:679 + bannerUploadSchema): the 3.5 MB
//     base64 cap, the image/(png|jpeg|webp) mime regex, the sniffImageMime
//     match.
//
// THE INSTANT THUMBNAIL (spec §9.3: "show a local thumbnail instantly"):
// the queued bytes THEMSELVES are the instant offline render — the queue
// row's body carries the exact base64 the server will store, so the local
// file GET lane (the media cache serve) hands the SAME bytes to the <img>
// before any drain. A queued banner writes the folder's banner_path-shaped
// cache key (banner:<folderID>) so sparks_render's header <img> resolves
// offline; a queued screenshot serves through media_cache's
// shot:<id> key. The pull REPLACES the served rows when the drain lands
// (the whole-table family + spark_folders' banner_path) — the queued cache
// entries are then simply stale keys the LRU sweep or the next online GET
// replaces (never a lie: the served row is the server's own truth).
//
// THE 500 MB LRU CAP (spec §8.1's "media cache ≤ 500 MB, LRU"): the cap
// counts the CACHE table's bytes (media_cache) — a queued upload's bytes
// are the drain's payload and are NEVER eviction candidates (the watch-out
// (d) law: the cap's eviction must never evict a LIVE queue entry; the
// queue's own bytes live under media/queue/ and are accounted separately,
// unlinked only when their queue row completes or is discarded).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MediaCapBytes is the §8.1 cache ceiling: 500 MB (a var so the tests can
// shrink it — production never writes it).
var MediaCapBytes int64 = 500 * 1024 * 1024

// MediaQueueState* mirror the outbox's own vocabulary (one grammar, two
// tables) — pending/inflight/dead + the same retry semantics.
const (
	MediaQueueStatePending  = "pending"
	MediaQueueStateInflight = "inflight"
	MediaQueueStateDead     = "dead"
)

// MediaQueueEntry is one queued upload row (the drain's whole world).
type MediaQueueEntry struct {
	Seq       int64
	Kind      string // "screenshot" | "banner"
	TargetID  string // the project id (screenshot) or the folder id (banner)
	Body      string // the validated request body JSON (the server's grammar)
	FilePath  string // the bytes' path under the media dir (queue/<seq>-<id>.bin)
	FileBytes int64
	Attempts  int64
	LastError *string
	CreatedAt string
	State     string
}

// MediaStore is the file half of the media lane: the data folder's media
// dir (queue/ + cache/ subfolders) beside the mirror. The DB rows (the
// queue + the cache accounting) live in the Store; this type owns the
// bytes on disk. SetMediaDir wires it (main.go passes dataDir/media; the
// loopback harnesses pass a temp dir). A nil mediaDir means no file layer
// (the queue is refused loudly — never enqueue bytes we cannot persist).
type mediaFiles struct {
	dir string // <dataDir>/media
}

// SetMediaDir wires the media file layer (the data folder's media dir).
// Called once at boot, after Open. MkdirAll is the caller's own ritual
// (main.go creates the data dir; the media dir lands here — the queue
// refuses to enqueue without it, never silently).
func (s *Store) SetMediaDir(dir string) error {
	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()
	if dir == "" {
		return fmt.Errorf("store: media dir must not be empty")
	}
	if err := os.MkdirAll(filepath.Join(dir, "queue"), 0o755); err != nil {
		return fmt.Errorf("store: media dir %s: %w", dir, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cache"), 0o755); err != nil {
		return fmt.Errorf("store: media cache dir: %w", err)
	}
	s.media = &mediaFiles{dir: dir}
	return nil
}

// mediaPath resolves a relative path under the media dir (the queue/cache
// subfolders) — path-cleaned so a stored row can never escape.
func (m *mediaFiles) mediaPath(rel string) (string, error) {
	if m == nil || m.dir == "" {
		return "", fmt.Errorf("store: media dir not wired")
	}
	clean := filepath.Clean("/" + rel) // rooted, then stripped — no .. escape
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" || strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("store: media path %q escapes the media dir", rel)
	}
	return filepath.Join(m.dir, clean), nil
}

// ---------------------------------------------------------------------------
// THE QUEUE — enqueue (the write core) + the drain's read/mark/drop
// ---------------------------------------------------------------------------

// EnqueueMediaUpload validates the body against the SERVER'S OWN grammar
// (identical verdicts), writes the bytes under media/queue/, and inserts
// the row — ONE transaction for the row (the file write lands first: an
// orphaned file without a row is swept at boot; a row without its file is
// a wedge). idempotencyKey mints the screenshot's client id (the POST's
// optional id — the S05 replay belt).
func (s *Store) EnqueueMediaUpload(ctx context.Context, kind, targetID, body, dataBase64, thumbBase64 string, now string) (string, error) {
	if kind != "screenshot" && kind != "banner" && kind != "logo" && kind != "avatar" {
		return "", fmt.Errorf("store: media queue kind %q unknown", kind)
	}
	if targetID == "" || !uuidOK(targetID) {
		return "", fmt.Errorf("store: media queue target %q invalid", targetID)
	}
	// The server's grammar, field for field.
	var id string
	switch kind {
	case "screenshot":
		var err error
		id, body, err = validateScreenshotUploadBody(body, dataBase64, thumbBase64)
		if err != nil {
			return "", err
		}
	case "banner":
		var err error
		id, body, err = validateBannerUploadBody(body)
		if err != nil {
			return "", err
		}
	case "logo":
		// M22b: the project logo's PUT (index.ts:1043) — the SAME grammar
		// as the banner (dataBase64 1..3.5 MB + mimeType image/(png|jpeg|
		// webp) + the sniff); no id field (the route answers {ok,path}).
		var err error
		_, body, err = validateBannerUploadBody(body)
		if err != nil {
			return "", err
		}
	case "avatar":
		// M25b (the D-06 avatar trio): the profile PUT (settings.ts:211 +
		// avatarUploadSchema) — the SAME grammar as the banner/logo pair
		// (dataBase64 1..3.5 MB + mimeType image/(png|jpeg|webp) + the
		// SEC-9 sniff); the target is the mirror's USER id (a uuid — the
		// row's own constraint holds); the route answers {ok,path} and the
		// local arm answers the queued {"ok":true} shape (the GITHUB-ONLY
		// class — the M22b logo arm's own law).
		var err error
		_, body, err = validateBannerUploadBody(body)
		if err != nil {
			return "", err
		}
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	// The bytes' home: media/queue/<uuid>.bin (the seq lands in the row;
	// the file name is independent so a re-insert after a sweep never
	// collides).
	fileName := uuidString() + ".bin"
	rel := "queue/" + fileName
	if s.media == nil {
		return "", fmt.Errorf("store: media dir not wired — the upload cannot be queued offline")
	}
	abs, err := s.media.mediaPath(rel)
	if err != nil {
		return "", err
	}
	// The BYTES are the JSON body's own base64 payload — decode once,
	// store the decoded bytes (the drain re-encodes into the body; the
	// sniff ran on the decoded head anyway).
	raw, err := decodeBase64(dataBase64)
	if err != nil {
		return "", fmt.Errorf("store: media queue body base64: %w", err)
	}
	if err := os.WriteFile(abs, raw, 0o644); err != nil {
		return "", fmt.Errorf("store: media queue write %s: %w", rel, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		_ = os.Remove(abs)
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO media_queue (kind, target_id, body, file_path, file_bytes, attempts, created_at, state)
		 VALUES (?, ?, ?, ?, ?, 0, ?, ?)`,
		kind, targetID, body, rel, int64(len(raw)), now, MediaQueueStatePending); err != nil {
		_ = os.Remove(abs)
		return "", fmt.Errorf("store: media queue insert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		_ = os.Remove(abs)
		return "", err
	}
	return id, nil
}

// NextMediaQueue reads the FIFO head (dead rows skipped, exactly the
// outbox's NextOutbox grammar).
func (s *Store) NextMediaQueue(ctx context.Context) (*MediaQueueEntry, bool, error) {
	var e MediaQueueEntry
	err := s.db.QueryRowContext(ctx,
		`SELECT seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state
		 FROM media_queue WHERE state != ? ORDER BY seq ASC LIMIT 1`, MediaQueueStateDead,
	).Scan(&e.Seq, &e.Kind, &e.TargetID, &e.Body, &e.FilePath, &e.FileBytes, &e.Attempts, &e.LastError, &e.CreatedAt, &e.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: next media queue: %w", err)
	}
	return &e, true, nil
}

// SetMediaQueueState is the drain's station marker (inflight at send,
// dead on the dead-letter verdict).
func (s *Store) SetMediaQueueState(ctx context.Context, seq int64, state string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, `UPDATE media_queue SET state = ? WHERE seq = ?`, state, seq); err != nil {
		return fmt.Errorf("store: media queue %d state %q: %w", seq, state, err)
	}
	return nil
}

// MarkMediaQueueAttempt records one drain attempt (attempts++ + the error
// string; "" clears) and returns the NEW attempts count for the ceiling
// rule.
func (s *Store) MarkMediaQueueAttempt(ctx context.Context, seq int64, errMsg string) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var le any
	if errMsg != "" {
		le = errMsg
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE media_queue SET attempts = attempts + 1, last_error = ? WHERE seq = ?`, le, seq); err != nil {
		return 0, fmt.Errorf("store: media queue attempt %d: %w", seq, err)
	}
	var attempts int64
	if err := s.db.QueryRowContext(ctx, `SELECT attempts FROM media_queue WHERE seq = ?`, seq).Scan(&attempts); err != nil {
		return 0, fmt.Errorf("store: media queue attempt %d re-read: %w", seq, err)
	}
	return attempts, nil
}

// DropMediaQueue completes an entry — the row goes AND its bytes file is
// unlinked (the drain's only completion path; RetryMediaQueue revives a
// dead row the same way RetryOutbox does).
func (s *Store) DropMediaQueue(ctx context.Context, seq int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var rel string
	if err := s.db.QueryRowContext(ctx, `SELECT file_path FROM media_queue WHERE seq = ?`, seq).Scan(&rel); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("store: drop media queue %d read: %w", seq, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM media_queue WHERE seq = ?`, seq); err != nil {
		return fmt.Errorf("store: drop media queue %d: %w", seq, err)
	}
	if s.media != nil && rel != "" {
		if abs, err := s.media.mediaPath(rel); err == nil {
			_ = os.Remove(abs) // the bytes are the payload; the row's word is enough
		}
	}
	return nil
}

// RetryMediaQueue revives a dead row (the sheet's Retry on the media arm).
func (s *Store) RetryMediaQueue(ctx context.Context, seq int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE media_queue SET state = ?, attempts = 0, last_error = NULL WHERE seq = ?`,
		MediaQueueStatePending, seq); err != nil {
		return fmt.Errorf("store: retry media queue %d: %w", seq, err)
	}
	return nil
}

// ListMediaQueue returns the rows in FIFO order (the Sync sheet's listing).
func (s *Store) ListMediaQueue(ctx context.Context, states ...string) ([]MediaQueueEntry, error) {
	q := `SELECT seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state FROM media_queue`
	args := []any{}
	if len(states) > 0 {
		q += ` WHERE state IN (` + strings.TrimSuffix(strings.Repeat("?,", len(states)), ",") + `)`
		for _, st := range states {
			args = append(args, st)
		}
	}
	q += ` ORDER BY seq ASC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list media queue: %w", err)
	}
	defer rows.Close()
	out := []MediaQueueEntry{}
	for rows.Next() {
		var e MediaQueueEntry
		if err := rows.Scan(&e.Seq, &e.Kind, &e.TargetID, &e.Body, &e.FilePath, &e.FileBytes, &e.Attempts, &e.LastError, &e.CreatedAt, &e.State); err != nil {
			return nil, fmt.Errorf("store: list media queue scan: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// RequeueInflightMedia sweeps boot-time crash residue (a row left inflight
// by a killed process) back to pending — the drain replays it (the POST
// carries the client id, so the replay is the server's own idempotent arm).
func (s *Store) RequeueInflightMedia(ctx context.Context) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`UPDATE media_queue SET state = ? WHERE state = ?`, MediaQueueStatePending, MediaQueueStateInflight)
	if err != nil {
		return 0, fmt.Errorf("store: requeue inflight media: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ReadMediaQueueFile returns the entry's bytes (the drain's payload read).
func (s *Store) ReadMediaQueueFile(e *MediaQueueEntry) ([]byte, error) {
	if s.media == nil {
		return nil, fmt.Errorf("store: media dir not wired")
	}
	abs, err := s.media.mediaPath(e.FilePath)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("store: media queue file %s: %w", e.FilePath, err)
	}
	return b, nil
}

// ---------------------------------------------------------------------------
// THE CACHE — the file-backed serve lane + the 500 MB LRU cap
// ---------------------------------------------------------------------------

// PutMediaFile stores bytes for a cache key: the file under media/cache/
// (the hashed name — a cache key can contain '/'-free but path-hostile
// chars) + the media_cache accounting row, then the LRU sweep. Cache keys
// the lanes use:
//   - "shot:<id>[:thumb]"  — GET /api/media/screenshots/:id/file[?variant=thumb]
//   - "banner:<folderID>"   — GET /api/projects/sparks/folders/:id/banner/file
// The QUEUE's own instant-thumbnail writes land here too (the queued bytes
// served before any drain) — same key, same serve path, replaced when the
// server's own bytes arrive.
func (s *Store) PutMediaFile(ctx context.Context, key, mimeType string, body []byte) error {
	if s.media == nil {
		return fmt.Errorf("store: media dir not wired")
	}
	name := cacheKeyFile(key) // collision-safe: the key's own hash
	rel := "cache/" + name
	abs, err := s.media.mediaPath(rel)
	if err != nil {
		return err
	}
	if err := os.WriteFile(abs, body, 0o644); err != nil {
		return fmt.Errorf("store: media cache write %s: %w", key, err)
	}
	if err := s.PutMedia(ctx, key, rel, mimeType, int64(len(body))); err != nil {
		_ = os.Remove(abs)
		return err
	}
	return s.EnforceMediaCap(ctx)
}

// GetMediaFile reads the cached bytes for a key (a miss is (nil, false,
// nil) — the caller fetches online; the read bumps the LRU clock through
// GetMedia).
func (s *Store) GetMediaFile(ctx context.Context, key string) ([]byte, string, bool, error) {
	e, ok, err := s.GetMedia(ctx, key) // the LRU-touching read
	if err != nil || !ok {
		return nil, "", false, err
	}
	if s.media == nil {
		return nil, "", false, fmt.Errorf("store: media dir not wired")
	}
	abs, aerr := s.media.mediaPath(e.Path)
	if aerr != nil {
		return nil, "", false, aerr
	}
	b, rerr := os.ReadFile(abs)
	if rerr != nil {
		// The row says cached but the FILE is gone (a wiped data dir, an
		// AV quarantine): the honest miss — the row goes, the caller
		// fetches online.
		_ = s.DeleteMedia(ctx, key)
		return nil, "", false, nil
	}
	return b, e.MimeType, true, nil
}

// EnforceMediaCap evicts LRU until the cache's accounted bytes sit under
// the 500 MB ceiling. NEVER a queue entry: the queue's bytes live under
// media/queue/ (their own accounting rows in media_queue), the cache's
// under media/cache/ (media_cache rows) — the two directories never mix,
// so the sweep physically cannot touch a queued upload's payload (the
// watch-out (d) law, structural).
func (s *Store) EnforceMediaCap(ctx context.Context) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	total, err := s.mediaTotalBytesTx(ctx)
	if err != nil {
		return err
	}
	if total <= MediaCapBytes {
		return nil
	}
	// LRU order: the oldest last_used_at first (ties by key for determinism).
	rows, err := s.db.QueryContext(ctx,
		`SELECT key, path FROM media_cache ORDER BY last_used_at ASC, key ASC`)
	if err != nil {
		return fmt.Errorf("store: media cap evict read: %w", err)
	}
	type evict struct{ key, path string }
	var victims []evict
	for rows.Next() {
		var v evict
		if err := rows.Scan(&v.key, &v.path); err != nil {
			rows.Close()
			return fmt.Errorf("store: media cap evict scan: %w", err)
		}
		victims = append(victims, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: media cap evict rows: %w", err)
	}
	var freed int64
	for _, v := range victims {
		if total-freed <= MediaCapBytes {
			break
		}
		var bytes int64
		if err := s.db.QueryRowContext(ctx, `SELECT bytes FROM media_cache WHERE key = ?`, v.key).Scan(&bytes); err != nil {
			return fmt.Errorf("store: media cap evict size %s: %w", v.key, err)
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM media_cache WHERE key = ?`, v.key); err != nil {
			return fmt.Errorf("store: media cap evict row %s: %w", v.key, err)
		}
		if s.media != nil && v.path != "" {
			if abs, perr := s.media.mediaPath(v.path); perr == nil {
				_ = os.Remove(abs)
			}
		}
		freed += bytes
	}
	return nil
}

// mediaTotalBytesTx is the cap's read inside the held lock.
func (s *Store) mediaTotalBytesTx(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM media_cache`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: media cap total: %w", err)
	}
	return n, nil
}

// MediaQueueBytes returns the queue's own accounted bytes (diagnostics +
// the sheet's meter; never part of the CACHE cap).
func (s *Store) MediaQueueBytes(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(file_bytes), 0) FROM media_queue`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: media queue bytes: %w", err)
	}
	return n, nil
}

// cacheKeyFile maps a cache key to its file name (the sha1 of the key —
// the name is opaque, never the key itself, so a hostile key can never
// shape the path).
func cacheKeyFile(key string) string {
	return sha1Hex(key) + ".bin"
}

// SweepOrphanMediaFiles removes queue/cache files with no accounting row
// (the enqueue's crash window: the file wrote, the row's transaction
// rolled back). Called at boot, best-effort.
func (s *Store) SweepOrphanMediaFiles(ctx context.Context) error {
	if s.media == nil {
		return nil
	}
	keep := map[string]bool{}
	rows, err := s.db.QueryContext(ctx, `SELECT file_path FROM media_queue UNION SELECT path FROM media_cache`)
	if err != nil {
		return fmt.Errorf("store: media orphan sweep read: %w", err)
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return fmt.Errorf("store: media orphan sweep scan: %w", err)
		}
		keep[p] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: media orphan sweep rows: %w", err)
	}
	for _, sub := range []string{"queue", "cache"} {
		dir := filepath.Join(s.media.dir, sub)
		entries, derr := os.ReadDir(dir)
		if derr != nil {
			continue // the dir may not exist on a fresh boot — nothing to sweep
		}
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			rel := sub + "/" + ent.Name()
			if !keep[rel] {
				_ = os.Remove(filepath.Join(dir, ent.Name()))
			}
		}
	}
	return nil
}

// MediaQueueHas answers whether a pending/inflight queue row exists for a
// kind+target (the file GET lanes' queued-state gate: a bannerless folder
// whose swap is queued still serves the QUEUED bytes; a bannerless folder
// with no queue row is the honest 404).
func (s *Store) MediaQueueHas(ctx context.Context, kind, targetID string) bool {
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM media_queue WHERE kind = ? AND target_id = ? AND state != ?`,
		kind, targetID, MediaQueueStateDead).Scan(&one)
	return err == nil
}

// MediaQueueHasID answers whether a queued screenshot row carries the body's
// id (the media file GET's queued-shot arm: the shot has no mirror row yet,
// but its own bytes are the instant render).
func (s *Store) MediaQueueHasID(ctx context.Context, shotID string) bool {
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM media_queue WHERE kind = 'screenshot' AND state != ? AND json_extract(body, '$.id') = ?`,
		MediaQueueStateDead, shotID).Scan(&one)
	return err == nil
}

// MediaQueueForScreenshot reads the queued screenshot row whose body carries
// the id (the probe's + the serve lane's own lookups).
func (s *Store) MediaQueueForScreenshot(ctx context.Context, shotID string) (*MediaQueueEntry, bool, error) {
	var e MediaQueueEntry
	err := s.db.QueryRowContext(ctx,
		`SELECT seq, kind, target_id, body, file_path, file_bytes, attempts, last_error, created_at, state
		 FROM media_queue WHERE kind = 'screenshot' AND state != ? AND json_extract(body, '$.id') = ?`,
		MediaQueueStateDead, shotID).
		Scan(&e.Seq, &e.Kind, &e.TargetID, &e.Body, &e.FilePath, &e.FileBytes, &e.Attempts, &e.LastError, &e.CreatedAt, &e.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("store: media queue for shot %s: %w", shotID, err)
	}
	return &e, true, nil
}

// ---------------------------------------------------------------------------
// THE M18 CACHE LIFECYCLE (decision 156e - the delete arms' tidy): a deleted
// picture's cached bytes are dead weight under the 500 MB cap; the row's own
// delete (mirror + outbox) drops the cache keys beside it. Best-effort by
// design: a failed cleanup never fails the delete (the LRU sweep owns the
// stragglers), and the CALLER runs these AFTER the write transaction - the
// store's writeMu is NOT held here (DeleteMedia takes it).
// ---------------------------------------------------------------------------

// dropMediaKey removes one cache entry AND its file (the GetMedia read feeds
// the path; the row goes; the bytes go).
func (s *Store) dropMediaKey(ctx context.Context, key string) {
	e, ok, err := s.GetMedia(ctx, key)
	if err != nil || !ok {
		return
	}
	if err := s.DeleteMedia(ctx, key); err != nil {
		return
	}
	if s.media != nil && e.Path != "" {
		if abs, perr := s.media.mediaPath(e.Path); perr == nil {
			_ = os.Remove(abs)
		}
	}
}

// DropShotCache removes one shot's cached bytes (the original + the thumb)
// - the per-shot DELETE's tidy arm.
func (s *Store) DropShotCache(ctx context.Context, shotID string) {
	s.dropMediaKey(ctx, "shot:"+shotID)
	s.dropMediaKey(ctx, "shot:"+shotID+":thumb")
}

// PurgeShotCache removes EVERY shot cache entry (the gallery's Delete All
// tidy arm - the same shot:% prefix the serve + fill lanes key by; the
// banner: keys are another family's and stay).
func (s *Store) PurgeShotCache(ctx context.Context) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT path FROM media_cache WHERE key LIKE 'shot:%'`)
	if err != nil {
		return fmt.Errorf("store: purge shot cache read: %w", err)
	}
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return fmt.Errorf("store: purge shot cache scan: %w", err)
		}
		paths = append(paths, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: purge shot cache rows: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM media_cache WHERE key LIKE 'shot:%'`); err != nil {
		return fmt.Errorf("store: purge shot cache delete: %w", err)
	}
	if s.media != nil {
		for _, p := range paths {
			if abs, perr := s.media.mediaPath(p); perr == nil {
				_ = os.Remove(abs)
			}
		}
	}
	return nil
}
