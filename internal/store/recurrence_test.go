package store

// recurrence_test.go — THE ALWAYS-ON §9.4 GRAMMAR BATTERY (spec §15A row S21):
// RecurringDue's arms pinned with FIXED dates against hand-computed
// expectations (independent of the implementation — the date facts are
// guarded by time.Date assertions), the jsNumber quirks the TS grammar
// carries (the empty CSV's Monday, hex/exponent configs, the malformed-date
// arms), and the reset core's own gates on a real mirror (done/deleted/
// recurring selects, the no-cleared_at-filter law, NO outbox op — the
// idempotence rule). The SERVER parity (the same fixtures through the real
// localnode) is TestS21RecurrenceParity in internal/localapi — the S21 exit
// check's own battery; this file is the grammar's always-green half.

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// wk guards the hand-computed weekday facts the fixed fixtures lean on.
func wk(t *testing.T, y int, m time.Month, d int, want time.Weekday) {
	t.Helper()
	if got := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Weekday(); got != want {
		t.Fatalf("date fact guard: %d-%02d-%02d is %v, want %v — fix the fixtures", y, m, d, got, want)
	}
}

func TestRecurringDueGrammar(t *testing.T) {
	// The fixed-date facts the table leans on (guarded, not assumed):
	wk(t, 2026, time.December, 7, time.Monday)  // spec weekday 0
	wk(t, 2026, time.December, 8, time.Tuesday) // spec weekday 1
	wk(t, 2026, time.December, 13, time.Sunday) // spec weekday 6
	wk(t, 2026, time.January, 31, time.Saturday)
	wk(t, 2026, time.February, 27, time.Friday)

	cases := []struct {
		name   string
		typ    string // "" = SQL NULL
		cfg    string
		last   string // "" = SQL NULL
		today  string
		wantDu bool
	}{
		// ---- daily -------------------------------------------------------
		{"daily yesterday due", "daily", "", "2026-12-06", "2026-12-07", true},
		{"daily today not due", "daily", "", "2026-12-07", "2026-12-07", false},
		{"daily future not due", "daily", "", "2026-12-08", "2026-12-07", false},
		{"daily null clock never", "daily", "", "", "2026-12-07", false},
		{"null type never", "", "x", "2026-12-06", "2026-12-07", false},
		{"daily ancient due", "daily", "", "2000-01-01", "2026-12-07", true},
		// The daily arm never parses recur_last — a lexically-past malformed
		// value still reads "a new calendar day has passed" (the TS quirk).
		{"daily malformed-past still due (the TS quirk)", "daily", "", "2026-11-99", "2026-12-07", true},
		{"daily malformed-future lexically held", "daily", "", "2026-13-99", "2026-12-07", false},

		// ---- weekly (Mon=0 … Sun=6) --------------------------------------
		{"weekly Monday selected on a Monday", "weekly", "0", "2026-12-06", "2026-12-07", true},
		{"weekly Sunday selected on a Monday", "weekly", "6", "2026-12-06", "2026-12-07", false},
		{"weekly Sunday selected on a Sunday", "weekly", "6", "2026-12-06", "2026-12-13", true},
		{"weekly empty config = Monday (Number('') === 0)", "weekly", "", "2026-12-06", "2026-12-07", true},
		{"weekly empty config is Monday-only", "weekly", "", "2026-12-06", "2026-12-13", false},
		{"weekly out-of-range filtered", "weekly", "9", "2026-12-06", "2026-12-07", false},
		{"weekly malformed filtered", "weekly", "x", "2026-12-06", "2026-12-07", false},
		{"weekly float filtered", "weekly", "1.5", "2026-12-06", "2026-12-07", false},
		{"weekly csv multi includes", "weekly", "0,3", "2026-12-06", "2026-12-07", true},
		{"weekly csv multi excludes", "weekly", "1,2", "2026-12-06", "2026-12-07", false},
		{"weekly csv multi hits on its day", "weekly", " 1 , 2 ", "2026-12-06", "2026-12-08", true},
		{"weekly spaces trim", "weekly", " 0 ", "2026-12-06", "2026-12-07", true},
		{"weekly partial filter keeps the valid day", "weekly", "0,9", "2026-12-06", "2026-12-07", true},
		{"weekly hex literal parses as its int (JS Number)", "weekly", "0x0", "2026-12-06", "2026-12-07", true},
		{"weekly none-after-filter never", "weekly", "9,x", "2026-12-06", "2026-12-07", false},

		// ---- every-N-days --------------------------------------------------
		{"ndays 1 yesterday", "ndays", "1", "2026-12-06", "2026-12-07", true},
		{"ndays 2 one day short", "ndays", "2", "2026-12-06", "2026-12-07", false},
		{"ndays 2 exactly two", "ndays", "2", "2026-12-05", "2026-12-07", true},
		{"ndays 30 exactly", "ndays", "30", "2026-11-07", "2026-12-07", true},
		{"ndays 30 one short", "ndays", "30", "2026-11-08", "2026-12-07", false},
		{"ndays 365 exactly (the cap)", "ndays", "365", "2025-12-07", "2026-12-07", true},
		{"ndays 365 one short", "ndays", "365", "2025-12-08", "2026-12-07", false},
		{"ndays 366 over the cap", "ndays", "366", "2026-12-06", "2026-12-07", false},
		{"ndays 0 invalid", "ndays", "0", "2026-12-06", "2026-12-07", false},
		{"ndays empty is 0", "ndays", "", "2026-12-06", "2026-12-07", false},
		{"ndays malformed", "ndays", "abc", "2026-12-06", "2026-12-07", false},
		{"ndays float", "ndays", "2.5", "2026-12-06", "2026-12-07", false},
		{"ndays exponent parses (JS Number)", "ndays", "1e1", "2026-11-27", "2026-12-07", true},
		{"ndays malformed clock never (the daily contrast)", "ndays", "1", "2026-11-99", "2026-12-07", false},

		// ---- monthly (month ends + boundaries) ------------------------------
		{"monthly hit + month passed", "monthly", "31", "2025-12-15", "2026-01-31", true},
		{"monthly same month not due (once per month)", "monthly", "31", "2026-01-02", "2026-01-31", false},
		{"monthly no hit", "monthly", "30", "2025-12-31", "2026-01-31", false},
		{"monthly month-end clock + hit", "monthly", "31", "2025-12-31", "2026-01-31", true},
		{"monthly Feb 29 never hits in a non-leap year", "monthly", "29", "2026-01-30", "2026-02-27", false},
		{"monthly Feb 27 hits", "monthly", "27", "2026-01-30", "2026-02-27", true},
		{"monthly year boundary (the YYYY-MM compare)", "monthly", "1", "2025-12-31", "2026-01-01", true},
		{"monthly month rollover at the 1st", "monthly", "1", "2026-01-31", "2026-02-01", true},
		{"monthly day 32 malformed", "monthly", "32", "2025-12-15", "2026-01-31", false},
		{"monthly day 0 malformed", "monthly", "0", "2025-12-15", "2026-01-31", false},
		{"monthly exponent parses (JS Number)", "monthly", "1e1", "2025-12-15", "2026-01-10", true},
		{"monthly hit day adjacent", "monthly", "31", "2025-12-15", "2026-01-30", false},

		// ---- unknown type ---------------------------------------------------
		{"unknown type never", "yearly", "1", "2026-12-06", "2026-12-07", false},
	}
	for _, tc := range cases {
		got := RecurringDue(tc.typ, tc.cfg, tc.last, tc.today)
		if got != tc.wantDu {
			t.Errorf("%s: RecurringDue(%q, %q, %q, %q) = %v, want %v",
				tc.name, tc.typ, tc.cfg, tc.last, tc.today, got, tc.wantDu)
		}
	}
}

// TestRecurringDueUnknownToday guards the malformed-today arms (a today that
// is not a date never matches the weekly/monthly scans; the guard comes from
// the JS NaN propagation, not an error).
func TestRecurringDueUnknownToday(t *testing.T) {
	if RecurringDue("weekly", "0", "2026-12-06", "not-a-date") {
		t.Error("weekly with a malformed today must never come due")
	}
	if RecurringDue("monthly", "31", "2025-12-15", "2026-1-1") {
		t.Error("monthly with a malformed today must never come due (slice reads a short day)")
	}
}

// TestTodayInShapeFallback pins the tz edge's FALLBACK shapes (the live
// per-zone parity against the server is TestS21RecurrenceParity's job): an
// invalid shape and an unknown zone both answer the UTC stamp, matching the
// JS regex + try/catch pair.
func TestTodayInShapeFallback(t *testing.T) {
	utc := TodayIn("")
	if got := TodayIn("Not A Zone"); got != utc {
		t.Errorf("a shape-invalid tz must fall back to the UTC stamp: %q vs %q", got, utc)
	}
	if got := TodayIn("Mars/Olympus"); got != utc {
		t.Errorf("a shape-valid but unknown zone must fall back to the UTC stamp (the JS catch): %q vs %q", got, utc)
	}
	// A real zone answers its own date (the format is pinned; the VALUE is
	// the live clock's — the parity battery pins the value against the server).
	if got := TodayIn("Asia/Tehran"); len(got) != 10 || got[4] != '-' || got[7] != '-' {
		t.Errorf("a real zone must answer YYYY-MM-DD: %q", got)
	}
}

// TestResetDueRecurringCore pins the reset core's own gates on a real mirror:
// the done/deleted/recurring SELECT, the no-cleared_at-filter law (the server
// resets a cleared-but-done recurring row too — its own sweep keeps recurring
// rows on the board, and the port must not narrow it), the done/recur_last/
// updated_at write, and the NO-outbox-op idempotence law.
func TestResetDueRecurringCore(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.SetMirrorUserID(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	db := s.DB()
	ins := func(id, recurType, cfg, recurLast string, recurring, done int, deleted, cleared bool) {
		t.Helper()
		var rt, rl any
		if recurType != "" {
			rt = recurType
		}
		if recurLast != "" {
			rl = recurLast
		}
		var del, clr any
		if deleted {
			del = "2026-12-01T00:00:00.000Z"
		}
		if cleared {
			clr = "2026-12-01"
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO sadhana_tasks (id, user_id, quadrant, title, emoji, done, deleted_at, cleared_at, position, progress, note, recurring, recur_type, recur_config, recur_last, created_at, updated_at)
                         VALUES (?, 'u1', 1, ?, '📌', ?, ?, ?, 0, 'untouched', '', ?, ?, ?, ?, '2026-12-01T00:00:00.000Z', '2026-12-01T00:00:00.000Z')`,
			id, id, done, del, clr, recurring, rt, cfg, rl); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	ins("due-daily", "daily", "", "2026-12-06", 1, 1, false, false)    // due
	ins("notdue-today", "daily", "", "2026-12-07", 1, 1, false, false) // recur_last == today
	ins("notdue-open", "daily", "", "2026-12-06", 1, 0, false, false)  // done=0: not selected
	ins("notdue-deleted", "daily", "", "2026-12-06", 1, 1, true, false)
	ins("notdue-plain", "", "", "2026-12-06", 0, 1, false, false)      // not recurring
	ins("due-cleared", "weekly", "0", "2026-12-06", 1, 1, false, true) // cleared + done + due: RESET (no cleared_at filter)
	ins("notdue-nulltype", "", "0", "2026-12-06", 1, 1, false, false)  // recurring without a type: never
	ins("other-user", "daily", "", "2026-12-06", 1, 1, false, false)   // …but a foreign row
	if _, err := db.ExecContext(ctx, `UPDATE sadhana_tasks SET user_id = 'u2' WHERE id = 'other-user'`); err != nil {
		t.Fatal(err)
	}

	n, err := s.ResetDueRecurring(ctx, "u1", "2026-12-07", "2026-12-07T09:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("the reset count: %d (want 2: the due daily + the due cleared weekly)", n)
	}
	row := func(id string) (done int, recurLast, updated string) {
		var rl, up *string
		if err := db.QueryRowContext(ctx, `SELECT done, recur_last, updated_at FROM sadhana_tasks WHERE id = ?`, id).
			Scan(&done, &rl, &up); err != nil {
			t.Fatalf("read %s: %v", id, err)
		}
		if rl != nil {
			recurLast = *rl
		}
		if up != nil {
			updated = *up
		}
		return
	}
	if done, rl, up := row("due-daily"); done != 0 || rl != "2026-12-07" || up != "2026-12-07T09:00:00.000Z" {
		t.Errorf("the due daily must reopen with today + the stamp: done=%d recur_last=%q updated=%q", done, rl, up)
	}
	if done, rl, _ := row("due-cleared"); done != 0 || rl != "2026-12-07" {
		t.Errorf("the cleared-but-done recurring row must reset too (the server's own no-cleared_at SELECT): done=%d recur_last=%q", done, rl)
	}
	if done, _, _ := row("notdue-today"); done != 1 {
		t.Errorf("recur_last == today must not re-reset: done=%d", done)
	}
	if done, _, _ := row("other-user"); done != 1 {
		t.Errorf("a foreign user's row must never be touched: done=%d", done)
	}

	// THE IDEMPOTENCE LAW: the reset enqueues NO outbox op (the server
	// performs the same deterministic reset itself — §9.4).
	if rows, err := s.ListOutbox(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("the recurrence reset must never enqueue outbox ops: %d rows, err=%v", len(rows), err)
	}

	// Re-running the same pass is a no-op (the same inputs → the same state;
	// the server's later reset converges the same way).
	if n, err := s.ResetDueRecurring(ctx, "u1", "2026-12-07", "2026-12-07T09:05:00.000Z"); err != nil || n != 0 {
		t.Fatalf("the second pass must find nothing due: n=%d err=%v", n, err)
	}
}
