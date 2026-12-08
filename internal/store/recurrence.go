package store

// recurrence.go — THE §9.4 RECURRENCE PORT (spec §15A row S21): the server's
// resetDueRecurring chain, ported from hibana-source src/services/sadhana.ts
// at the SYNC_REF pin (cae1f1f6) statement-for-statement:
//
//	todayIn          services/sadhana.ts:91-98   (the tz → 'YYYY-MM-DD' edge)
//	recurringDue     services/sadhana.ts:105-131 (the pure decision function)
//	resetDueRecurring services/sadhana.ts:134-151 (the board-load pass)
//
// THE PARITY SOURCE is ALWAYS the repo's own file (the Jalali lesson, RECON
// §22.3): the grammar below ports the TS exactly, including its quirks —
// the empty weekly config's Number('') === 0 (an empty CSV marks MONDAY
// active), the month-string compare for monthly ('YYYY-MM' > 'YYYY-MM'),
// and the JS Number() decimal/exponent/hex parsing grammar for recur_config.
//
// THE IDEMPOTENCE LAW (§9.4): a reset Go performs offline must NOT duplicate
// when the server later performs it. The server's own resetDueRecurring
// stamps updated_at (sadhana.ts:144 — checked, not assumed), so the local
// twin stamps too (mirroring exactly); NO outbox op is ever enqueued — the
// server performs the same deterministic reset itself (every board load +
// the daily 03:17 UTC cron, index.ts:134), so the two resets write the SAME
// values (done=0, recur_last=<the user's-tz today>) and converge: a served
// row that is not outbox-dirty REPLACES the local row (dao_delta's plain
// upsert), and the post-pull reset pass immediately re-opens whatever the
// server has not caught up to. A queued op would fight the server's own
// reset instead of converging with it.

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ------------------------------------------------------------- the tz edge

// recurTzShapeRe is todayIn's IANA shape test (sadhana.ts:92):
// /^[A-Za-z_+-]+\/[A-Za-z_+-]+$/ — anything else falls back to UTC.
var recurTzShapeRe = regexp.MustCompile(`^[A-Za-z_+-]+/[A-Za-z_+-]+$`)

// TodayIn is todayIn (sadhana.ts:91-98): today's 'YYYY-MM-DD' in the given
// IANA timezone; a shape-invalid name falls back to UTC, and a shape-valid
// but unknown zone falls back to UTC too (the JS Intl constructor throwing
// into the catch's UTC stamp). THE MOVED HOME: the S19 port lived in
// localapi (sadhana_render.go); S21 moves it to the store so the sync
// engine's post-pull pass and the localapi ctx share ONE twin.
func TodayIn(tz string) string {
	if tz != "" && recurTzShapeRe.MatchString(tz) {
		if loc, err := time.LoadLocation(tz); err == nil {
			return time.Now().In(loc).Format("2006-01-02")
		}
		// A shape-valid but unknown zone: the JS catch answers the UTC stamp.
		return time.Now().UTC().Format("2006-01-02")
	}
	return time.Now().UTC().Format("2006-01-02")
}

// ------------------------------------------------------- the JS date helpers

// recurParseDate is parseDate (sadhana.ts:86): 'YYYY-MM-DD' → the UTC-midnight
// epoch milliseconds. Calendar dates parse/compare as UTC so the arithmetic is
// pure string math on the server; the port parses the same shape and reports
// ok=false for anything Date.parse would reject (NaN — every comparison on a
// NaN date is false, so a malformed date simply never comes due).
func recurParseDate(s string) (int64, bool) {
	if len(s) != 10 {
		return 0, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return 0, false
	}
	return t.Unix() * 1000, true
}

// recurDaysBetween is daysBetween (sadhana.ts:88):
// Math.round((parseDate(to) - parseDate(from)) / DAY). Both ends are UTC
// midnights, so the difference is an exact multiple of 86 400 000 ms and the
// Math.round is a no-op for valid dates (kept honest by the integer division).
func recurDaysBetween(from, to string) (int, bool) {
	f, ok := recurParseDate(from)
	if !ok {
		return 0, false
	}
	t, ok := recurParseDate(to)
	if !ok {
		return 0, false
	}
	return int((t - f) / (24 * 60 * 60 * 1000)), true
}

// recurSpecWeekday is specWeekday (sadhana.ts:102): the spec's Mon=0…Sun=6
// from the js weekday (Sun=0…Sat=6) of a 'YYYY-MM-DD' UTC midnight:
// (jsWeekday + 6) % 7. A malformed date's getUTCDay() is NaN and the whole
// includes() is false — ok=false carries that.
func recurSpecWeekday(date string) (int, bool) {
	u, ok := recurParseDate(date)
	if !ok {
		return 0, false
	}
	js := time.Unix(u/1000, 0).UTC().Weekday() // 0=Sunday … 6=Saturday
	return (int(js) + 6) % 7, true
}

// jsNumber mirrors JS Number(s) for the grammar recur_config can carry:
// whitespace-trimmed; ” → 0; decimal + exponent; 'Infinity'/-Infinity; hex
// ('0x2' → 2 — JS parses hex literals); NaN for everything else. Go's
// ParseFloat covers decimal/exponent/Inf/NaN; hex needs the explicit arm.
func jsNumber(s string) (float64, bool) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, true // Number('') === 0 — the empty-config Monday quirk's root
	}
	low := strings.ToLower(t)
	if low == "infinity" || low == "+infinity" {
		return math.Inf(1), true
	}
	if low == "-infinity" {
		return math.Inf(-1), true
	}
	if v, err := strconv.ParseFloat(t, 64); err == nil {
		return v, true
	}
	// JS hex literals: 0x/0X + hex digits (sign allowed).
	if rest, ok := strings.CutPrefix(t, "0x"); ok {
		if n, err := strconv.ParseInt(rest, 16, 64); err == nil {
			return float64(n), true
		}
		return math.NaN(), true
	}
	if rest, ok := strings.CutPrefix(t, "0X"); ok {
		if n, err := strconv.ParseInt(rest, 16, 64); err == nil {
			return float64(n), true
		}
		return math.NaN(), true
	}
	if rest, ok := strings.CutPrefix(t, "-0x"); ok {
		if n, err := strconv.ParseInt(rest, 16, 64); err == nil {
			return float64(-n), true
		}
		return math.NaN(), true
	}
	return math.NaN(), false
}

// jsIsInteger is Number.isInteger: finite and trunc-equal (NaN/±Inf false).
func jsIsInteger(n float64) bool {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return false
	}
	return n == math.Trunc(n)
}

// jsSlice is String.prototype.slice with the clamping semantics (a short
// string yields a short/empty result, never an error).
func jsSlice(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	if start >= end {
		return ""
	}
	return s[start:end]
}

// ---------------------------------------------------------- the decision

// RecurringDue is recurringDue (sadhana.ts:105-131): has the next recurrence
// cycle arrived? recurType/recurLast use "" for SQL NULL; recurConfig ” is a
// REAL value (the empty CSV — which the weekly arm reads as [0], Monday).
//
// The arms, ported exactly:
//
//	daily    a new calendar day has passed (recur_last < today) → due
//	weekly   the CSV of spec weekdays (Mon=0…Sun=6); none selected = never;
//	         malformed parts filter out; '' reads as [0] (Number('') === 0)
//	ndays    an integer 1…365 days since recur_last (JS Number grammar)
//	monthly  the config's day-of-month (1…31) hit AND the 'YYYY-MM' of
//	         today past recur_last's — at most once per month (§6.9)
func RecurringDue(recurType, recurConfig, recurLast, today string) bool {
	if recurType == "" || recurLast == "" {
		return false // no type or no clock — never resets
	}
	if recurLast >= today {
		return false // the cycle has not turned
	}
	switch recurType {
	case "daily":
		return true // a new calendar day has passed
	case "weekly":
		// t.recur_config.split(',').map(s => Number(s.trim()))
		//   .filter(n => Number.isInteger(n) && n >= 0 && n <= 6)
		days := make([]int, 0, 4)
		for _, part := range strings.Split(recurConfig, ",") {
			n, ok := jsNumber(part)
			if !ok || !jsIsInteger(n) || n < 0 || n > 6 {
				continue
			}
			days = append(days, int(n))
		}
		if len(days) == 0 {
			return false // none selected = never resets, by design (§6.9)
		}
		tw, ok := recurSpecWeekday(today)
		if !ok {
			return false // a malformed today never matches
		}
		for _, d := range days {
			if d == tw {
				return true
			}
		}
		return false
	case "ndays":
		n, ok := jsNumber(recurConfig)
		if !ok || !jsIsInteger(n) || n < 1 || n > 365 {
			return false
		}
		diff, ok := recurDaysBetween(recurLast, today)
		if !ok {
			return false
		}
		return diff >= int(n)
	case "monthly":
		day, ok := jsNumber(recurConfig)
		if !ok || !jsIsInteger(day) || day < 1 || day > 31 {
			return false // malformed = never resets
		}
		dayStr := jsSlice(today, 8, 10)
		dNum, ok := jsNumber(dayStr)
		if !ok {
			return false
		}
		hit := dNum == day
		monthPassed := jsSlice(today, 0, 7) > jsSlice(recurLast, 0, 7)
		return hit && monthPassed // at most once per month (§6.9)
	}
	return false
}

// ------------------------------------------------------- the board-load pass

// ResetDueRecurring is resetDueRecurring (sadhana.ts:134-151): every done,
// not-deleted, recurring task whose next cycle arrived re-opens — done=0,
// recur_last=today, updated_at=now (the server STAMPS: sadhana.ts:144 — the
// local twin stamps too, mirroring exactly). The SELECT's gate is the
// server's own (done = 1 AND deleted_at IS NULL AND recurring = 1 — no
// cleared_at filter: the server's sweep keeps recurring rows on the board,
// and the port must not narrow what the server resets). ONE transaction
// wraps the whole pass (the S20 core law — a half-applied reset must never
// be visible); the server's per-task implicit transactions are idempotent,
// so the stronger local atomicity changes no outcome. NO outbox op — the
// idempotence law in the file comment.
func (s *Store) ResetDueRecurring(ctx context.Context, userID, today, now string) (int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, recur_type, recur_config, recur_last FROM sadhana_tasks
		 WHERE user_id = ? AND done = 1 AND deleted_at IS NULL AND recurring = 1`, userID)
	if err != nil {
		return 0, fmt.Errorf("store: recurrence reset read: %w", err)
	}
	type dueRow struct {
		id        string
		recurType sql.NullString
		recurCfg  string
		recurLast sql.NullString
	}
	var due []dueRow
	for rows.Next() {
		var r dueRow
		if serr := rows.Scan(&r.id, &r.recurType, &r.recurCfg, &r.recurLast); serr != nil {
			rows.Close()
			return 0, fmt.Errorf("store: recurrence reset scan: %w", serr)
		}
		if RecurringDue(r.recurType.String, r.recurCfg, r.recurLast.String, today) {
			due = append(due, r)
		}
	}
	if rerr := rows.Err(); rerr != nil {
		rows.Close()
		return 0, fmt.Errorf("store: recurrence reset walk: %w", rerr)
	}
	rows.Close()

	for _, r := range due {
		if _, werr := tx.ExecContext(ctx,
			`UPDATE sadhana_tasks SET done = 0, recur_last = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			today, now, r.id, userID); werr != nil {
			return 0, fmt.Errorf("store: recurrence reset write: %w", werr)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(due), nil
}
