package localapi

// difftest_todo_recurrence_test.go — THE S21 RECURRENCE PARITY BATTERY (spec
// §9.4 + §15A row S21's exit check: "recurrence port and its parity test"):
// IDENTICAL task sets and dates fed to the TypeScript function (through the
// REAL local Node server — the repo's own resetDueRecurring executing inside
// the board route, quadrants.ts:27) and to the Go port (store.
// ResetDueRecurring through the REAL Lane B board read), the results
// compared row-for-row.
//
// THE SHAPE (the S20 write harness's own):
//
//      per timezone arm   the user's timezone is set through the REAL settings
//                         API (PATCH /api/settings) + the chrome re-captured
//                         (decision 82's freshness model — the me cache is the
//                         local ctx's tz source, exactly the server's user-row
//                         source);
//      phase A (derive)   a probe row (daily, recur_last='2000-01-01') is
//                         board-loaded on BOTH sides; each side's reset stamps
//                           recur_last = its own todayIn(tz)
//                         — THE TODAY PARITY: the two stamps must agree (one
//                         bounded retry absorbs a midnight-in-tz crossing
//                         between the two loads — RECON §23.4's clock lesson).
//      phase B (matrix)   the §9.4 fixture matrix — daily, weekly (Mon=0, the
//                         empty-config Monday quirk, malformed CSVs), every-N-
//                         days (the 365 cap, the JS Number grammar: exponent
//                         configs), monthly (month ends, the same-month rule,
//                         the year boundary, Feb-29 non-leap) — seeded through
//                         the REAL create API, then direct-stamped with the
//                         fixture's (recur_type, recur_config, recur_last,
//                         done/deleted/cleared) on the server's SQLite file and
//                         COPIED BYTE-IDENTICAL into the mirror (recur_last is
//                         not writable through the API — the stamp is the
//                         harness's own setup act, the seed-admin pattern);
//                         board-loaded on BOTH sides; every row's (done,
//                         recur_last) compared + the computed expectation
//                         asserted per side.
//
// The arms: UTC (the seeded value — the FULL matrix), Asia/Tehran
// (+03:30 — the owner's own zone), America/New_York, Pacific/Kiritimati
// (+14 — the first to tomorrow), Pacific/Pago_Pago (−11 — the last), and
// Mars/Olympus (shape-valid but unknown — the JS catch's UTC fallback on
// both sides).
//
// Gate: the shared S13 harness gate (HIBANA_S13_SCENARIOS=1 + HIBANA_S13_SRC).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/router"
)

// s21Fixture is one parity row. typ/last use "" for SQL NULL; expect is the
// verdict computed by the harness's own date predicates (never the port's
// logic — the expectations are hand-derived from the TS semantics).
type s21Fixture struct {
	name      string
	typ       string // "" → NULL
	cfg       string
	last      string // "" → NULL
	recurring int
	done      int
	deleted   bool
	cleared   string // "" → NULL
	expect    bool
}

// s21Row is the read-back shape the comparison uses.
type s21Row struct {
	done      int
	recurLast sql.NullString
}

func TestS21RecurrenceParity(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()

	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()
	_ = up

	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("seed pull: %v", errs)
	}
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("chrome refresh: %v", err)
	}

	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	// The server's SQLite file, opened directly (the localnode keeps it in
	// WAL — a second writer is the seed-admin pattern; busy_timeout absorbs
	// the node process's own writes).
	sdb, err := sql.Open("sqlite", st.DbPath+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("server db open: %v", err)
	}
	defer sdb.Close()
	if err := sdb.PingContext(ctx); err != nil {
		t.Fatalf("server db ping: %v", err)
	}
	mdb := mirror.DB()

	// ------------------------------------------------------------ helpers
	serverBoard := func() string {
		t.Helper()
		resp, err := client.RequestFresh(ctx, http.MethodGet, "/api/sadhana", nil)
		if err != nil {
			t.Fatalf("server board read: %v", err)
		}
		var board struct {
			Today string `json:"today"`
		}
		if err := json.Unmarshal(resp.Body, &board); err != nil {
			t.Fatalf("server board decode: %v", err)
		}
		return board.Today
	}
	localBoard := func() string {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, "/api/sadhana", nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("local board read: %d %s", rec.Code, rec.Body.String())
		}
		var board struct {
			Today string `json:"today"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &board); err != nil {
			t.Fatalf("local board decode: %v", err)
		}
		return board.Today
	}
	// createTask: a well-formed base row through the REAL API (client id,
	// quadrant, a valid recurring shape), ready for the direct stamp.
	createTask := func(id string, quadrant int, recurring bool) {
		t.Helper()
		body := map[string]any{"id": id, "title": "S21 parity " + id, "quadrant": quadrant}
		if recurring {
			body["recurring"] = true
			body["recur_type"] = "daily"
		}
		raw, _ := json.Marshal(body)
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/sadhana/tasks", raw)
		if err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
		if resp.Status != http.StatusCreated {
			t.Fatalf("create %s: %d %s", id, resp.Status, string(resp.Body))
		}
	}
	// stampServer rewrites the fixture matrix onto the server's row.
	stampServer := func(id string, f s21Fixture, stamp string) {
		t.Helper()
		var typ, last, del, clr any
		if f.typ != "" {
			typ = f.typ
		}
		if f.last != "" {
			last = f.last
		}
		if f.deleted {
			del = "2026-01-01T00:00:00.000Z"
		}
		if f.cleared != "" {
			clr = f.cleared
		}
		if _, err := sdb.ExecContext(ctx,
			`UPDATE sadhana_tasks SET recurring = ?, recur_type = ?, recur_config = ?, recur_last = ?, done = ?, deleted_at = ?, cleared_at = ?, updated_at = ? WHERE id = ?`,
			f.recurring, typ, f.cfg, last, f.done, del, clr, stamp, id); err != nil {
			t.Fatalf("stamp server %s: %v", id, err)
		}
	}
	// copyRow mirrors the server's row byte-identical into the local mirror.
	copyRow := func(id string) {
		t.Helper()
		cols := `id, user_id, quadrant, title, emoji, fuzzy, due_date, due_time, done, deleted_at, pinned, cleared_at, position, progress, note, recurring, recur_type, recur_config, recur_last, created_at, updated_at`
		var vals [21]any
		dest := make([]any, 21)
		for i := range vals {
			dest[i] = &vals[i]
		}
		if err := sdb.QueryRowContext(ctx, `SELECT `+cols+` FROM sadhana_tasks WHERE id = ?`, id).Scan(dest...); err != nil {
			t.Fatalf("read server row %s: %v", id, err)
		}
		if _, err := mdb.ExecContext(ctx, `INSERT INTO sadhana_tasks (`+cols+`) VALUES (`+strings.TrimSuffix(strings.Repeat("?,", 21), ",")+`)`,
			vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], vals[6], vals[7], vals[8], vals[9],
			vals[10], vals[11], vals[12], vals[13], vals[14], vals[15], vals[16], vals[17], vals[18], vals[19], vals[20]); err != nil {
			t.Fatalf("mirror insert %s: %v", id, err)
		}
	}
	readRows := func(db *sql.DB, ids []string) map[string]s21Row {
		t.Helper()
		out := map[string]s21Row{}
		for _, id := range ids {
			var r s21Row
			if err := db.QueryRowContext(ctx, `SELECT done, recur_last FROM sadhana_tasks WHERE id = ?`, id).Scan(&r.done, &r.recurLast); err != nil {
				t.Fatalf("read back %s: %v", id, err)
			}
			out[id] = r
		}
		return out
	}
	dropRows := func(ids ...string) {
		t.Helper()
		for _, id := range ids {
			_, _ = sdb.ExecContext(ctx, `DELETE FROM sadhana_tasks WHERE id = ?`, id)
			_, _ = mdb.ExecContext(ctx, `DELETE FROM sadhana_tasks WHERE id = ?`, id)
		}
	}

	// ---------------------------------------------------------- the arms
	// The date math the relative fixtures build on (T = the agreed today).
	minusDays := func(base string, n int) string {
		tm, err := time.Parse("2006-01-02", base)
		if err != nil {
			t.Fatalf("base date %q: %v", base, err)
		}
		return tm.AddDate(0, 0, -n).Format("2006-01-02")
	}
	dayOf := func(base string) int {
		n, _ := strconv.Atoi(base[8:10])
		return n
	}
	monthOf := func(base string) string { return base[0:7] }
	prevMonthMid := func(base string) string {
		tm, _ := time.Parse("2006-01-02", base)
		return tm.AddDate(0, -1, 0).Format("2006-01-02")
	}
	firstOfMonth := func(base string) string { return base[0:8] + "01" }
	specWeekdayOf := func(base string) int {
		tm, _ := time.Parse("2006-01-02", base)
		return (int(tm.Weekday()) + 6) % 7
	}

	arm := func(t *testing.T, label, tz string, full bool) {
		// The settings write + the chrome re-capture (decision 82).
		if tz != "" {
			raw, _ := json.Marshal(map[string]any{"timezone": tz})
			resp, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", raw)
			if err != nil || resp.Status != http.StatusOK {
				t.Fatalf("settings write %q: %v %s", tz, err, string(resp.Body))
			}
			if err := engine.RefreshChrome(ctx); err != nil {
				t.Fatalf("chrome refresh: %v", err)
			}
		}

		// ---- phase A: derive the agreed today via the probe row ----------
		var agreed string
		for attempt := 0; attempt < 3; attempt++ {
			probe := fmt.Sprintf("5210000a-4111-4111-a111-%012d", attempt)
			createTask(probe, 1, true)
			stampServer(probe, s21Fixture{name: "probe", typ: "daily", cfg: "", last: "2000-01-01", recurring: 1, done: 1, expect: true}, "2026-01-01T00:00:00.000Z")
			copyRow(probe)
			_ = serverBoard()
			sRow := readRows(sdb, []string{probe})[probe]
			_ = localBoard()
			lRow := readRows(mdb, []string{probe})[probe]
			if sRow.recurLast.Valid && lRow.recurLast.Valid && sRow.recurLast.String == lRow.recurLast.String {
				agreed = sRow.recurLast.String
				dropRows(probe)
				break
			}
			dropRows(probe) // a midnight-in-tz crossing between the loads — retry
		}
		if agreed == "" {
			t.Fatalf("arm %s: the probe never agreed on today (the todayIn parity is broken, not the clock)", label)
		}
		T := agreed

		// ---- phase B: the fixture matrix ----------------------------------
		D := dayOf(T)
		otherDay := D + 1
		if otherDay > 31 {
			otherDay = D - 1
		}
		wToday := specWeekdayOf(T)
		wOther := (wToday + 1) % 7
		specStr := strconv.Itoa(wToday)
		otherStr := strconv.Itoa(wOther)

		mk := func(name, typ, cfg, last string, expect bool) s21Fixture {
			return s21Fixture{name: name, typ: typ, cfg: cfg, last: last, recurring: 1, done: 1, expect: expect}
		}
		var fixtures []s21Fixture
		fixtures = append(fixtures,
			mk("daily yesterday", "daily", "", minusDays(T, 1), true),
			mk("daily today", "daily", "", T, false),
			mk("daily future", "daily", "", minusDays(T, -1), false),
			s21Fixture{name: "daily null clock", typ: "daily", cfg: "", recurring: 1, done: 1, expect: false},
			s21Fixture{name: "null type", cfg: "0", last: minusDays(T, 1), recurring: 1, done: 1, expect: false},
			mk("daily ancient", "daily", "", "2000-01-01", true),
			mk("weekly today's own weekday", "weekly", specStr, minusDays(T, 1), true),
			mk("weekly another weekday", "weekly", otherStr, minusDays(T, 1), false),
			mk("weekly empty config is Monday", "weekly", "", minusDays(T, 1), wToday == 0),
			mk("weekly out of range", "weekly", "9", minusDays(T, 1), false),
			mk("weekly malformed", "weekly", "x", minusDays(T, 1), false),
			mk("weekly csv spaces", "weekly", " "+specStr+" , 3 ", minusDays(T, 1), true),
			mk("weekly same-day guard", "weekly", specStr, T, false),
			mk("ndays 1", "ndays", "1", minusDays(T, 1), true),
			mk("ndays 2 short", "ndays", "2", minusDays(T, 1), false),
			mk("ndays 2 exact", "ndays", "2", minusDays(T, 2), true),
			mk("monthly own day prev month", "monthly", strconv.Itoa(D), prevMonthMid(T), true),
			mk("monthly own day same month", "monthly", strconv.Itoa(D), firstOfMonth(T), false),
			mk("monthly other day", "monthly", strconv.Itoa(otherDay), prevMonthMid(T), false),
		)
		if full {
			fixtures = append(fixtures,
				mk("ndays 30 exact", "ndays", "30", minusDays(T, 30), true),
				mk("ndays 30 short", "ndays", "30", minusDays(T, 29), false),
				mk("ndays 365 exact", "ndays", "365", minusDays(T, 365), true),
				mk("ndays 365 short", "ndays", "365", minusDays(T, 364), false),
				mk("ndays 366 over cap", "ndays", "366", minusDays(T, 400), false),
				mk("ndays zero", "ndays", "0", minusDays(T, 1), false),
				mk("ndays empty", "ndays", "", minusDays(T, 1), false),
				mk("ndays malformed", "ndays", "abc", minusDays(T, 1), false),
				mk("ndays float", "ndays", "2.5", minusDays(T, 1), false),
				mk("ndays exponent (JS Number)", "ndays", "1e1", minusDays(T, 10), true),
				mk("weekly float filtered", "weekly", "1.5", minusDays(T, 1), false),
				mk("weekly hex literal (JS Number)", "weekly", "0x"+strconv.FormatInt(int64(wToday), 16), minusDays(T, 1), true),
				// The absolute month-end edges: the verdict is computed from T's
				// own calendar facts (the harness's predicates, never the port's).
				mk("monthly day-31 month end", "monthly", "31", "2026-01-31", D == 31 && monthOf(T) > "2026-01"),
				mk("monthly year boundary", "monthly", "1", "2025-12-31", D == 1 && monthOf(T) > "2025-12"),
				mk("monthly Feb-29 non-leap", "monthly", "29", "2026-01-15", D == 29 && monthOf(T) > "2026-01"),
				mk("monthly day 32", "monthly", "32", prevMonthMid(T), false),
				mk("monthly day 0", "monthly", "0", prevMonthMid(T), false),
				mk("monthly exponent (JS Number)", "monthly", "1e1", prevMonthMid(T), D == 10),
				// The SELECT's own gates.
				s21Fixture{name: "control done=0", typ: "daily", cfg: "", last: minusDays(T, 1), recurring: 1, done: 0, expect: false},
				s21Fixture{name: "control deleted", typ: "daily", cfg: "", last: minusDays(T, 1), recurring: 1, done: 1, deleted: true, expect: false},
				s21Fixture{name: "control not recurring", typ: "daily", cfg: "", last: minusDays(T, 1), recurring: 0, done: 1, expect: false},
				s21Fixture{name: "control cleared but due (the no-cleared_at law)", typ: "daily", cfg: "", last: minusDays(T, 1), recurring: 1, done: 1, cleared: "2026-01-01", expect: true},
			)
		}

		// Seed: the API create + the direct stamp + the byte-identical copy.
		ids := make([]string, 0, len(fixtures))
		for i, f := range fixtures {
			id := fmt.Sprintf("521%05d-4111-4111-a111-%012d", i+1, i+1)
			createTask(id, (i%4)+1, f.recurring == 1 || f.typ == "daily")
			stampServer(id, f, "2026-01-01T00:00:00.000Z")
			copyRow(id)
			ids = append(ids, id)
		}

		// Load BOTH sides (the server first — the order the §14.3 rule reads
		// back the truth; the local reset runs through the REAL Lane B read).
		srvToday := serverBoard()
		locToday := localBoard()
		if srvToday != T || locToday != T {
			// A midnight-in-tz crossing inside the arm — the expectations are
			// stale. Extremely rare (the loads are milliseconds apart); the
			// honest answer is a clean re-run of the whole arm, not a flake.
			dropRows(ids...)
			t.Fatalf("arm %s: the day rolled inside the arm (derived %q, server %q, local %q) — re-run the test", label, T, srvToday, locToday)
		}

		sRows := readRows(sdb, ids)
		lRows := readRows(mdb, ids)
		for i, f := range fixtures {
			id := ids[i]
			sr, lok := sRows[id]
			lr := lRows[id]
			if !lok {
				t.Fatalf("arm %s: the server row vanished: %s", label, id)
			}
			// THE PARITY LAW: identical inputs → identical outputs.
			if sr.done != lr.done || sr.recurLast.Valid != lr.recurLast.Valid || sr.recurLast.String != lr.recurLast.String {
				t.Errorf("arm %s / %s: PARITY BREAK — server (done=%d recur_last=%v) vs local (done=%d recur_last=%v)",
					label, f.name, sr.done, sr.recurLast, lr.done, lr.recurLast)
				continue
			}
			// The computed expectation, per side.
			reset := sr.done == 0 && sr.recurLast.Valid && sr.recurLast.String == T
			if reset != f.expect {
				t.Errorf("arm %s / %s: the reset verdict = %v, want %v (server row: done=%d recur_last=%v)",
					label, f.name, reset, f.expect, sr.done, sr.recurLast)
			}
		}
		dropRows(ids...)
		t.Logf("arm %s: %d fixtures, today=%s — parity green", label, len(fixtures), T)
	}

	t.Run("utc_full", func(t *testing.T) { arm(t, "UTC (seeded)", "", true) })
	t.Run("asia_tehran", func(t *testing.T) { arm(t, "Asia/Tehran", "Asia/Tehran", false) })
	t.Run("america_new_york", func(t *testing.T) { arm(t, "America/New_York", "America/New_York", false) })
	t.Run("kiritimati_plus14", func(t *testing.T) { arm(t, "Pacific/Kiritimati", "Pacific/Kiritimati", false) })
	t.Run("pago_pago_minus11", func(t *testing.T) { arm(t, "Pacific/Pago_Pago", "Pacific/Pago_Pago", false) })
	t.Run("unknown_zone_utc_fallback", func(t *testing.T) { arm(t, "Mars/Olympus", "Mars/Olympus", false) })
}
