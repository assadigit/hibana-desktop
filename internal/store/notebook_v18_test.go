package store

// notebook_v18_test.go — THE TWIN PORT'S STORE V18 BATTERY (the archived_v17
// precedent's shape): the two tables' CHECK walls (the paper's five-name
// color incl. 'paper'; the link row's meta_status trio), the warm-reopen
// survival (the ladder rides the production Open), and the scratch
// applier's LWW verdicts (the 0081 pair — strictly-newer stamp applies,
// the same-moment revision tiebreak, the older/local truth stands).

import (
	"context"
	"path/filepath"
	"testing"
)

// TestV18ScratchPaperColorCheck accepts the five palette names (WEB-9's
// warm 'paper' among them) + rejects junk.
func TestV18ScratchPaperColorCheck(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	defer s.Close()
	for _, c := range []string{"paper", "yellow", "green", "pink", "blue"} {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO scratch_papers (user_id, content, color, updated_at, revision, pattern)
			 VALUES (?, '', ?, '2026-01-01T00:00:00.000Z', 1, 'lines')`, "u-"+c, c); err != nil {
			t.Fatalf("color %q must pass the v18 CHECK (the five-name palette): %v", c, err)
		}
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO scratch_papers (user_id, content, color, updated_at, revision, pattern)
		 VALUES ('u-junk', '', 'purple', '2026-01-01T00:00:00.000Z', 1, 'lines')`); err == nil {
		t.Fatal("a junk color must fail the CHECK loudly (the 0085 five-name wall)")
	}
	// NOTE: the pattern column carries NO table-level CHECK (0083's own DDL
	// is a bare DEFAULT column — the enum's wall lives at the ROUTE level;
	// the localapi battery owns that arm).
}

// TestV18LinkDumpMetaStatusCheck accepts the metadata trio + rejects junk.
func TestV18LinkDumpMetaStatusCheck(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	defer s.Close()
	for _, st := range []string{"pending", "fetched", "failed"} {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO link_dumps (id, user_id, url, domain, meta_status, created_at, updated_at)
			 VALUES (?, 'u-1', 'https://x.example', 'x.example', ?, '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, "l-"+st, st); err != nil {
			t.Fatalf("meta_status %q must pass the v18 CHECK: %v", st, err)
		}
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO link_dumps (id, user_id, url, domain, meta_status, created_at, updated_at)
		 VALUES ('l-junk', 'u-1', 'https://x.example', 'x.example', 'unknown', '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`); err == nil {
		t.Fatal("a junk meta_status must fail the CHECK loudly")
	}
	// the nullable columns ride NULL (the 0082/0084 optional trio + note)
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO link_dumps (id, user_id, url, domain, meta_status, note, created_at, updated_at)
		 VALUES ('l-nulls', 'u-1', 'https://y.example', 'y.example', 'pending', NULL, '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatalf("the optional trio + note must ride NULL: %v", err)
	}
}

// TestV18WarmReopenSurvival — a seeded pair survives the reopen (the
// production Open applies the whole ladder; the twin port's rung rides it).
func TestV18WarmReopenSurvival(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mirror.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := s1.db.ExecContext(ctx,
		`INSERT INTO scratch_papers (user_id, content, color, updated_at, revision, pattern)
		 VALUES ('u-1','the kept paper','paper','2026-01-02T00:00:00.000Z',3,'grid')`); err != nil {
		t.Fatalf("seed paper: %v", err)
	}
	if _, err := s1.db.ExecContext(ctx,
		`INSERT INTO link_dumps (id, user_id, url, domain, meta_status, note, created_at, updated_at)
		 VALUES ('l-1','u-1','https://hibana.ir','hibana.ir','pending','the kept note',
		 '2026-01-02T00:00:00.000Z','2026-01-02T00:00:00.000Z')`); err != nil {
		t.Fatalf("seed link: %v", err)
	}
	s1.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	var content, color, pattern string
	var revision int64
	if err := s2.db.QueryRowContext(ctx,
		`SELECT content, color, revision, pattern FROM scratch_papers WHERE user_id = 'u-1'`).
		Scan(&content, &color, &revision, &pattern); err != nil || content != "the kept paper" || color != "paper" || revision != 3 || pattern != "grid" {
		t.Fatalf("the paper must survive the reopen verbatim: %q %q %d %q (%v)", content, color, revision, pattern, err)
	}
	var note string
	var meta string
	if err := s2.db.QueryRowContext(ctx,
		`SELECT note, meta_status FROM link_dumps WHERE id = 'l-1'`).Scan(&note, &meta); err != nil || note != "the kept note" || meta != "pending" {
		t.Fatalf("the link must survive the reopen verbatim: %q %q (%v)", note, meta, err)
	}
	var n int
	if err := s2.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM desktop_meta_migrations`).Scan(&n); err != nil || n != 18 {
		t.Fatalf("the ladder rung after the reopen = %d (err %v), want 18", n, err)
	}
	// the three indexes landed verbatim
	for _, idx := range []string{"idx_link_dumps_user", "idx_link_dumps_user_created", "idx_link_dumps_updated"} {
		var one int
		if err := s2.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, idx).Scan(&one); err != nil || one != 1 {
			t.Errorf("the web's index %s must land verbatim (got %d err %v)", idx, one, err)
		}
	}
}

// TestV18ScratchApplierLWWVerdicts — the 0081 pair's monotonic applier:
// a strictly-newer stamp applies; an equal stamp + equal revision is the
// echo no-op; an equal stamp + greater revision applies (the tiebreak);
// an older stamp keeps the local row (the queued op's newer truth).
func TestV18ScratchApplierLWWVerdicts(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	defer s.Close()
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO scratch_papers (user_id, content, color, updated_at, revision, pattern)
		 VALUES ('u-1','local truth','yellow','2026-01-02T00:00:00.000Z',5,'grid')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	// the OLDER served row — the local (queued-edit) truth stands.
	if err := applyScratchPaperTx(ctx, tx, []map[string]any{{
		"user_id": "u-1", "content": "stale", "color": "blue",
		"updated_at": "2026-01-01T00:00:00.000Z", "revision": float64(9),
	}}, nil); err != nil {
		t.Fatalf("apply (older): %v", err)
	}
	// the EQUAL stamp + EQUAL revision — the drained op's echo, a no-op.
	if err := applyScratchPaperTx(ctx, tx, []map[string]any{{
		"user_id": "u-1", "content": "echo", "color": "blue",
		"updated_at": "2026-01-02T00:00:00.000Z", "revision": float64(5),
	}}, nil); err != nil {
		t.Fatalf("apply (echo): %v", err)
	}
	// the EQUAL stamp + GREATER revision — the tiebreak applies.
	if err := applyScratchPaperTx(ctx, tx, []map[string]any{{
		"user_id": "u-1", "content": "tiebreak", "color": "green",
		"updated_at": "2026-01-02T00:00:00.000Z", "revision": float64(6),
	}}, nil); err != nil {
		t.Fatalf("apply (tiebreak): %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var content, color string
	var revision int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT content, color, revision FROM scratch_papers WHERE user_id = 'u-1'`).
		Scan(&content, &color, &revision); err != nil || content != "tiebreak" || color != "green" || revision != 6 {
		t.Fatalf("the tiebreak must have applied: %q %q %d (%v)", content, color, revision, err)
	}
	// the NEWER stamp applies (the fresh serve).
	tx2, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyScratchPaperTx(ctx, tx2, []map[string]any{{
		"user_id": "u-1", "content": "fresh", "color": "paper",
		"updated_at": "2026-01-03T00:00:00.000Z", "revision": float64(7),
	}}, nil); err != nil {
		t.Fatalf("apply (fresh): %v", err)
	}
	if err := tx2.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx,
		`SELECT content, revision FROM scratch_papers WHERE user_id = 'u-1'`).Scan(&content, &revision); err != nil || content != "fresh" || revision != 7 {
		t.Fatalf("the fresh serve must apply: %q %d (%v)", content, revision, err)
	}
	// the EMPTY set — the honest "never wrote" truth — never clears a row.
	tx3, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyScratchPaperTx(ctx, tx3, []map[string]any{}, nil); err != nil {
		t.Fatalf("apply (empty): %v", err)
	}
	if err := tx3.Commit(); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM scratch_papers`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the empty set must keep the row (got %d err %v)", n, err)
	}
}

// TestV18WriteScratchPaperCore — the whole-row replace's verdicts: the
// applied write bumps the revision + queues the op; the field-less body
// is the read-only no-op; the OLDER stamp answers the stored truth
// (applied:false, never a 409); the queued op's payload rides the RAW
// body verbatim.
func TestV18WriteScratchPaperCore(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	defer s.Close()
	now := "2026-01-01T10:00:00.000Z"
	content := "first"
	res, err := s.WriteScratchPaper(ctx, "u-1", ScratchPaperWrite{Content: &content},
		`{"content":"first"}`, now)
	if err != nil || !res.OK || !res.Applied || res.Row.Content != "first" || res.Row.Revision != 1 {
		t.Fatalf("the first write must apply (revision 1): %+v %v", res.Row, err)
	}
	// the older write: skipped, answered with the stored truth.
	old := "2026-01-01T09:00:00.000Z"
	res2, err := s.WriteScratchPaper(ctx, "u-1", ScratchPaperWrite{Color: &paperColorPaper},
		`{"color":"paper","updated_at":"`+old+`"}`, old)
	if err != nil || !res2.OK || res2.Applied || res2.Row.Content != "first" || res2.Row.Color != "yellow" {
		t.Fatalf("the older write must skip (the stored truth answers): %+v %v", res2.Row, err)
	}
	// the field-less body: the read-only no-op.
	res3, err := s.WriteScratchPaper(ctx, "u-1", ScratchPaperWrite{}, `{}`, now)
	if err != nil || !res3.OK || res3.Applied || res3.Row.Content != "first" {
		t.Fatalf("the field-less body must no-op: %+v %v", res3.Row, err)
	}
	// the newer write: applied + the revision bump + the queued op (RAW body).
	newer := "2026-01-01T11:00:00.000Z"
	c2 := "second"
	res4, err := s.WriteScratchPaper(ctx, "u-1", ScratchPaperWrite{Content: &c2},
		`{"content":"second"}`, newer)
	if err != nil || !res4.OK || !res4.Applied || res4.Row.Revision != 2 {
		t.Fatalf("the second write must apply (revision 2): %+v %v", res4.Row, err)
	}
	// consecutive writes MERGE (the coalesce patch arm — the newest field
	// wins): the two writes collapse into ONE queued op carrying the merged
	// truth (the second content + the first's queued fields).
	var payload string
	var count int
	if err := s.db.QueryRowContext(ctx,
		`SELECT payload, COUNT(*) FROM outbox WHERE entity = 'scratch_paper.patch'`).Scan(&payload, &count); err != nil || count != 1 {
		t.Fatalf("the consecutive writes must merge into one queued op (got %d err %v)", count, err)
	}
	if payload != `{"content":"second"}` {
		t.Fatalf("the merged op must carry the newest field verbatim (the later write's body): %s", payload)
	}
	// the GET's honest defaults: an account that never wrote.
	row, err := s.ReadScratchPaper(ctx, "u-none")
	if err != nil || row.Content != "" || row.Color != "yellow" || row.Pattern != "lines" || row.UpdatedAt != nil || row.Revision != 0 {
		t.Fatalf("the never-written account answers the born defaults: %+v %v", row, err)
	}
}

var paperColorPaper = "paper"
