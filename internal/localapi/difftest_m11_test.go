package localapi

// difftest_m11_test.go — THE M9b/M11 DIFFERENTIAL BATTERY (the dashboard +
// projects page embeds' own arms — the M6/M7 battery shapes):
//
//   (1) THE DASHBOARD FRAGMENT — GET /api/dashboard with HX-Request:
//       byte-exact against the real localnode (the h1 + the four sections
//       + the vault banner + the honest degradations pinned on live
//       backlog/hurdles rows: the fixture seeds NONE, so both sides answer
//       the same zeros — the degradation for accounts WITH them is the
//       recorded RECON §38.1 truth, never a battery arm).
//   (2) THE #notebook WIDGET ARMS — GET + POST (dashboard=1) with
//       HX-Request: byte-exact widget re-renders (decision 141).
//   (3) THE PROJECTS FRAGMENT FAMILY — the five views + the grid home +
//       the stale view + the status-filtered grid, byte-exact (the honest
//       degraded embed, decision 137's gate answer: the two unmirrored
//       fragment families (the signals' backlog/hurdles arms + the
//       progress' hurdles arm) honestly declined to the same zeros the
//       unsynced web itself degrades to — the fixture seeds no backlog/
//       hurdles so both sides answer the same bytes; the degradation for
//       accounts WITH them is the recorded M9b decision, never fabricated).
//   (4) The fall-through gates: the JSON arms unchanged, the unflagged
//       htmx arms stay Lane C (the whiteboard's own), the unowned
//       sub-arms (list/reorder/move/restore) decline.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	hibanasync "hibana/desktop/internal/sync"
)

// M31/S3 (item 2): the desktop-owned Kanban back link is REMOVED
// (dashboard_fragment.go's pageH1 no longer carries it — the home flip made
// the dashboard the app's own home; D-173=A, the named-only scope). The
// fragment compares byte-equal to the web's own + the h1 head now — no
// prefix strip owed.

// m11Boot boots the battery's shared stack: the localnode + the client +
// the production-populated mirror + the router. Returns the localnode state
// (Base/User/Password) with the pieces.
func m11Boot(t *testing.T) (context.Context, *api.Client, *diffUpstream, *diffState, *store.Store, http.Handler) {
	t.Helper()
	ctx := context.Background()
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       os.Getenv("HIBANA_S13_SRC"),
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
	}
	if up.src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	if err := up.boot(); err != nil {
		t.Fatalf("boot localnode: %v", err)
	}
	t.Cleanup(up.kill)
	st, err := up.waitReady(4 * time.Minute)
	if err != nil {
		t.Fatalf("localnode ready: %v", err)
	}
	up.port = st.Port
	client, err := api.New(st.Base)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	if err := client.Login(ctx, st.User, st.Password); err != nil {
		t.Fatalf("fixture login: %v", err)
	}
	mirror, err := store.Open(filepath.Join(t.TempDir(), "mirror.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { mirror.Close() })
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll: %v", errs)
	}
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome (the me-cache capture): %v", err)
	}
	if !mirror.MirrorWarm(ctx) {
		t.Fatal("the mirror must be warm after PullAll + RefreshChrome")
	}
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}
	return ctx, client, up, st, mirror, rt
}

// m11LiveFragment fetches a live fragment over the shared cookie jar.
func m11LiveFragment(t *testing.T, client *api.Client, base, path string) (int, string) {
	t.Helper()
	hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, base+path, nil)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("Accept", "text/html")
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("live fragment %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// m11LocalFragment drives the router with an htmx-headed request.
func m11LocalFragment(t *testing.T, rt http.Handler, method, target string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// m11Diff prints the first mismatches between two fragments (the battery's
// own lens — the byte-exact law's failure report).
func m11Diff(t *testing.T, name, live, local string) {
	t.Helper()
	if live == local {
		return
	}
	// find the first differing offset, print a window around it.
	n := len(live)
	if len(local) < n {
		n = len(local)
	}
	off := 0
	for off < n && live[off] == local[off] {
		off++
	}
	lo := off - 200
	if lo < 0 {
		lo = 0
	}
	lw := live[lo : off+220]
	ln := local[lo : off+220]
	t.Errorf("M11 fragment %s: byte mismatch at offset %d (live %d bytes / local %d bytes)\n--- LIVE  …%s\n--- LOCAL …%s",
		name, off, len(live), len(local), m11Clip(lw), m11Clip(ln))
}

// m11Dump writes the pair when HIBANA_M11_DUMP names a dir (the parity
// dev loop's lens).
func m11Dump(name, live, local string) {
	dir := os.Getenv("HIBANA_M11_DUMP")
	if dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, name+"-live.html"), []byte(live), 0o644)
	_ = os.WriteFile(filepath.Join(dir, name+"-local.html"), []byte(local), 0o644)
}

// m11NewUUID mints the capture arm's client id (the RFC 4122 variant
// nibble — the server's zod gate's own law).
func m11NewUUID(t *testing.T) string {
	t.Helper()
	return uuid.NewString()
}

func m11Clip(s string) string {
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) > 440 {
		s = s[:440] + "…"
	}
	return s
}

func TestM11DifferentialDashboardFragment(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the M11 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	ctx, client, up, st, mirror, rt := m11Boot(t)
	_ = ctx
	_ = up
	base := st.Base
	_ = mirror

	// seed live families the fragment renders (a project per stage + a
	// quick note + a todo task + a vault note — the banner's OFF arm).
	seed := func(method, path string, body []byte) {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, body)
		if err != nil {
			t.Fatalf("seed %s %s: %v", method, path, err)
		}
		if resp.Status >= 300 {
			t.Fatalf("seed %s %s: %d %s", method, path, resp.Status, resp.Body)
		}
	}
	seed(http.MethodPost, "/api/projects", []byte(`{"title":"M11 Diff Planning","description":"the battery's planning project","status":"planning"}`))
	seed(http.MethodPost, "/api/projects", []byte(`{"title":"M11 Diff Developing","status":"developing","due_date":"`+time.Now().UTC().AddDate(0, 0, 9).Format("2006-01-02")+`"}`))
	seed(http.MethodPost, "/api/projects", []byte(`{"title":"M11 Diff Queued","status":"queued"}`))
	seed(http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":1,"title":"M11 Diff Todo A"}`))
	seed(http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":3,"title":"M11 Diff Todo B","due_date":"`+time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02")+`"}`))
	seed(http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M11 Diff sticky","color":"pink"}`))
	// M35 (the 0040 consumption): attach a second note to a second
	// project THROUGH THE REAL API — the compact card then renders the
	// ATTACH CHIP with the FLAGGED DETACH (the web's face-aware
	// attachWidget at the pin), and the twin's
	// qnAttachWidgetHTML(..., true) bytes ride the widget + dashboard
	// compares below (the byte-exact pin of the round's face-aware
	// URLs).
	m35NoteID := ""
	m35ProjID := ""
	{
		if resp, nerr := client.RequestFresh(ctx, http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M11 Diff attached sticky","color":"blue"}`)); nerr != nil || resp.Status >= 300 {
			t.Fatalf("the M35 attach seed note: %d %v %s", resp.Status, nerr, resp.Body)
		} else {
			var row struct {
				ID string `json:"id"`
			}
			_ = json.Unmarshal(resp.Body, &row)
			m35NoteID = row.ID
		}
		if resp, perr := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"M11 Diff Planning 2","status":"planning"}`)); perr != nil || resp.Status >= 300 {
			t.Fatalf("the M35 attach seed project: %d %v %s", resp.Status, perr, resp.Body)
		} else {
			var row struct {
				ID string `json:"id"`
			}
			_ = json.Unmarshal(resp.Body, &row)
			m35ProjID = row.ID
		}
		if m35NoteID == "" || m35ProjID == "" {
			t.Fatalf("the M35 attach seed never resolved (note=%q project=%q)", m35NoteID, m35ProjID)
		}
		if resp, aerr := client.RequestFresh(ctx, http.MethodPatch, "/api/notes/"+m35NoteID, []byte(`{"project_id":"`+m35ProjID+`"}`)); aerr != nil || resp.Status >= 300 {
			t.Fatalf("the M35 attach seed patch: %d %v %s", resp.Status, aerr, resp.Body)
		}
	}

	// The honest fixture arm (the M7 precedent): the localnode seeds ONE
	// backlog doc on the Kanban fixture project — the signals' backlog arm
	// would render live-only (the table is unmirrored — the M9b decision's
	// recorded decline). Delete the sacrificial row through the REAL API so
	// both sides answer the same backlog zeros; the degradation for accounts
	// WITH backlog rows is the recorded truth, never fabricated, never a
	// weakened arm.
	{
		list, lerr := client.RequestFresh(ctx, http.MethodGet, "/api/projects/"+st.Ids.KanbanProjectID+"/backlog", nil)
		if lerr == nil && list.Status == 200 {
			var docs struct {
				Docs []struct {
					ID string `json:"id"`
				} `json:"docs"`
			}
			if err := json.Unmarshal(list.Body, &docs); err == nil {
				for _, d := range docs.Docs {
					if resp, derr := client.RequestFresh(ctx, http.MethodDelete, "/api/backlog/docs/"+d.ID, nil); derr != nil || resp.Status >= 300 {
						t.Logf("backlog doc delete %s: %v (kept — the arm rides the real zeros anyway)", d.ID, derr)
					}
				}
			}
		}
	}

	// re-pull the live truth (the seeds above must be IN the mirror).
	engine := hibanasync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	if _, errs := engine.PullAll(ctx); len(errs) != 0 {
		t.Fatalf("PullAll after seed: %v", errs)
	}

	// (1) the dashboard fragment. M14's follow-up fix (the latent aa2d9f3
	// red closed): the embed round landed the DESKTOP-OWNED Kanban back
	// link as EVERY authed fragment response's first node (the h1's own
	// law — the main's innerHTML swap must never eat it) without
	// re-pinning this battery's raw compare. The honest pin: the prefix's
	// presence + byte-exactness, then the web-visible fragment compared
	// byte-exact after the strip (the same assertion strength — the
	// desktop prefix was never the web's own byte).
	st1, live1 := m11LiveFragment(t, client, base, "/api/dashboard")
	st2, local1 := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
	if st1 != st2 {
		t.Errorf("dashboard fragment status: live %d local %d", st1, st2)
	}
	m11Dump("dashboard", live1, local1)
	m11Diff(t, "GET /api/dashboard", live1, local1)

	// (1b) THE P&T CHECK-IN DUE STATE (the D1 round's own arm): every fixture
	// project above is FRESH (created now → never due), so the (1) compare
	// proves only the QUIET control (no pill, the empty popover). This arm
	// seeds the DUE state at the DB level — the honest fixture of a project
	// actually created/opened weeks ago (no route can create a past-born
	// row; the web's own S06 battery seeds the same way): A carries an old
	// last_checked_at ("Checked 30d ago"), B an old created_at with NO stamp
	// ("Not checked yet" — migration 0079's NULL policy), and both get
	// updated_at nudged a hair past the pull's watermark so the delta
	// actually serves the rows into the mirror (the whole set carries the
	// stamps either way). The count pill ("2 projects to check"), the
	// oldest-first order and every popover row then compare byte-exact,
	// EN + FA.
	idA, idB := "", ""
	{
		seedID := func(title string) string {
			resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"`+title+`","status":"planning"}`))
			if err != nil || resp.Status >= 300 {
				t.Fatalf("seed %s: %d %v %s", title, resp.Status, err, resp.Body)
			}
			var row struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(resp.Body, &row); err != nil || row.ID == "" {
				t.Fatalf("seed %s: id decode %v (%s)", title, err, resp.Body)
			}
			return row.ID
		}
		idA = seedID("M11 Diff Checkin Opened")
		idB = seedID("M11 Diff Checkin Never")
		db, dberr := sql.Open("sqlite", filepath.Join(up.dir, "hibana.db"))
		if dberr != nil {
			t.Fatalf("open the localnode DB: %v", dberr)
		}
		_, _ = db.Exec(`PRAGMA busy_timeout = 8000`)
		oldCreated := time.Now().UTC().Add(-35 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		oldCheck := time.Now().UTC().Add(-30 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		neverCreated := time.Now().UTC().Add(-24 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		// The two bumped rows get DISTINCT updated_at values (a hair apart, both
		// past the pull's watermark): the web's feed orders by updated_at DESC
		// with no deterministic tiebreak, so an EQUAL stamp would order the two
		// stage-box cards differently on the two SQLite engines (the first
		// run's own catch — rowid order is not a contract).
		bumpedA := time.Now().UTC().Add(3 * time.Second).Format("2006-01-02T15:04:05.000Z")
		bumpedB := time.Now().UTC().Add(4 * time.Second).Format("2006-01-02T15:04:05.000Z")
		if _, err := db.Exec(`UPDATE projects SET created_at = ?, last_checked_at = ?, updated_at = ? WHERE id = ?`,
			oldCreated, oldCheck, bumpedA, idA); err != nil {
			t.Fatalf("age project A: %v", err)
		}
		if _, err := db.Exec(`UPDATE projects SET created_at = ?, last_checked_at = NULL, updated_at = ? WHERE id = ?`,
			neverCreated, bumpedB, idB); err != nil {
			t.Fatalf("age project B: %v", err)
		}
		db.Close()

		// re-pull the aged rows (the delta serves the bumped updated_at; the
		// project_checkins whole set rides the page either way), then compare.
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll after the aging: %v", errs)
		}
		stDue, liveDue := m11LiveFragment(t, client, base, "/api/dashboard")
		stDue2, localDue := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stDue != stDue2 {
			t.Errorf("dashboard fragment (check-in due) status: live %d local %d", stDue, stDue2)
		}
		m11Dump("dashboard-checkin-due", liveDue, localDue)
		m11Diff(t, "GET /api/dashboard (check-in due)", liveDue, localDue)
		for _, want := range []string{
			// P&T SESSION 07 (§2): the pill carries the panel's own "{n} to
			// check" wording; the strip is COLLAPSED by default and the
			// COMPLETE due list rides the inline disclosure panel
			// (data-checkin-panel hidden) — the top-3 inline list, the
			// "+N more" row and the popover are retired.
			`<b class="checkin-count board-count">2 to check</b>`,
			`aria-label="2 projects to check"`,
			`aria-controls="checkin-panel"`,
			`<div class="checkin-panel" id="checkin-panel" data-checkin-panel hidden>`,
			`class="checkin-item" href="/project.html?id=` + idA,
			`class="checkin-item" href="/project.html?id=` + idB,
			`Not checked yet`,
			"You haven&#39;t checked on some projects recently.",
			// the clearly identifiable Review disclosure control
			`<span class="checkin-review small">Review <svg class="icon checkin-chev"`,
		} {
			if !strings.Contains(localDue, want) {
				t.Errorf("the due reminder panel must carry %q (the compact strip + the disclosure panel)", want)
			}
		}
		// the RETIRED registers must stay retired (SESSION 07 §2): the
		// popover, the inline top-3 list, the "+N more" row and the old
		// "Review projects" popover foot action.
		for _, gone := range []string{
			`data-checkin-pop`,
			`checkin-inline`,
			`+1 more`,
			`checkin-review small" href="/projects.html"`,
			`spr-when`,
		} {
			if strings.Contains(localDue, gone) {
				t.Errorf("the retired register %q must be gone from the Session-07 fragment", gone)
			}
		}
		// SESSION 07 §2 sort: NEVER-CHECKED projects lead (B has NO stamp),
		// then the oldest check-in (A opened 30d ago) — B must render first.
		if pos := strings.Index(localDue, `href="/project.html?id=`+idB); pos >= 0 {
			if posA := strings.Index(localDue, `href="/project.html?id=`+idA); posA < pos {
				t.Errorf("the NEVER-CHECKED row (B, created 24d ago) must LEAD the stamped one (A opened 30d ago)")
			}
		}

		// The FA arm (the (5) recipe): the due popover + the parent head in
		// Persian — the digits, the «بررسی {x}» ago-grammar and «پروژه‌ها و
		// کارها» all compare byte-exact.
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch (fa): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (fa): %v", err)
		}
		stFA, liveFA := m11LiveFragment(t, client, base, "/api/dashboard")
		stFA2, localFA := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stFA != stFA2 {
			t.Errorf("dashboard fragment (check-in due, FA) status: live %d local %d", stFA, stFA2)
		}
		m11Dump("dashboard-checkin-due-fa", liveFA, localFA)
		m11Diff(t, "GET /api/dashboard (check-in due, FA)", liveFA, localFA)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore): %v", err)
		}
	}

	// (1c) THE S08 ARCHIVED-STAGE ARM (Session A' — the owner's order F4): a
	// seeded archived project rides the SIXTH carousel box (its own fetch,
	// its count, its row), the six boxes render in the carousel order with
	// Archived LAST, the .spr-bar is GONE from every row (F2), and — the
	// load-bearing assertion — the DUE LIST EXCLUDES it even though it is
	// 30-days-old never-checked (a due query missing the active-five filter
	// would count it: the pill would read 3, not 2 — the archived-never-nags
	// BY CONSTRUCTION proof). Byte-exact against the live web fragment
	// through the whole arm.
	idArch := ""
	{
		resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"M11 Diff Archived Keeper","status":"archived"}`))
		if err != nil || resp.Status >= 300 {
			t.Fatalf("seed archived project: %d %v %s", resp.Status, err, resp.Body)
		}
		var row struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(resp.Body, &row); err != nil || row.ID == "" {
			t.Fatalf("seed archived project parse: %v %s", err, resp.Body)
		}
		idArch = row.ID
		db, dberr := sql.Open("sqlite", filepath.Join(up.dir, "hibana.db"))
		if dberr != nil {
			t.Fatalf("open the localnode DB (archived): %v", dberr)
		}
		_, _ = db.Exec(`PRAGMA busy_timeout = 8000`)
		archCreated := time.Now().UTC().Add(-30 * 24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
		archBumped := time.Now().UTC().Add(6 * time.Second).Format("2006-01-02T15:04:05.000Z")
		if _, err := db.Exec(`UPDATE projects SET created_at = ?, last_checked_at = NULL, updated_at = ? WHERE id = ?`,
			archCreated, archBumped, idArch); err != nil {
			t.Fatalf("age archived project: %v", err)
		}
		db.Close()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll after the archived seed: %v", errs)
		}
		stA, liveA := m11LiveFragment(t, client, base, "/api/dashboard")
		stA2, localA := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stA != stA2 {
			t.Errorf("dashboard fragment (archived) status: live %d local %d", stA, stA2)
		}
		m11Dump("dashboard-archived", liveA, localA)
		m11Diff(t, "GET /api/dashboard (archived stage)", liveA, localA)
		for _, want := range []string{
			// the SIXTH box: the archived stage rides the carousel, LAST (after
			// Operational — the owner's terminal-drawer answer).
			`data-status="archived"`,
			// the box's own row: the seeded project (its own fetch, LIMIT 8).
			`M11 Diff Archived Keeper`,
			// the count pill stays at TWO — the 30-day never-checked archived
			// project is NOT due (the active-five scope; a missing filter would
			// answer 3).
			`<b class="checkin-count board-count">2 to check</b>`,
		} {
			if !strings.Contains(localA, want) {
				t.Errorf("the S08 archived-stage fragment must carry %q", want)
			}
		}
		// the box ORDER: Archived last (after operational's box).
		if posOp := strings.Index(localA, `data-status="operational"`); posOp >= 0 {
			if posArch := strings.Index(localA, `data-status="archived"`); posArch < posOp {
				t.Errorf("the archived box must render LAST (pos operational=%d archived=%d)", posOp, posArch)
			}
		}
		// F2: the identity-hue bar is GONE from every carousel row.
		if strings.Contains(localA, "spr-bar") {
			t.Error("the .spr-bar must be GONE from the S08 fragment (the owner's order F2)")
		}
		// the archived project never rides the due panel's rows.
		if strings.Contains(localA, `href="/project.html?id=`+idArch+`"`) {
			if strings.Contains(localA[:strings.Index(localA, "checkin-panel")], idArch) {
				t.Error("the archived project must NEVER ride the check-in due panel")
			}
		}
		// the FA arm (the echo law): the six-box FA render compares byte-exact
		// (the «بایگانی» stage word rides both sides through the same bytes).
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch (fa, archived): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (fa, archived): %v", err)
		}
		stFA, liveFA := m11LiveFragment(t, client, base, "/api/dashboard")
		stFA2, localFA := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stFA != stFA2 {
			t.Errorf("dashboard fragment (archived, FA) status: live %d local %d", stFA, stFA2)
		}
		m11Dump("dashboard-archived-fa", liveFA, localFA)
		m11Diff(t, "GET /api/dashboard (archived stage, FA)", liveFA, localFA)
		if !strings.Contains(localFA, "بایگانی") {
			t.Error("the FA six-box fragment must carry the archived stage word (بایگانی)")
		}
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore (archived): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore, archived): %v", err)
		}
	}

	// (1d) THE S08 CHECK-IN TOGGLE ARM (the owner's order F5): the live
	// dash_show_checkin=0 PATCH + a chrome refresh → BOTH sides' fragments
	// drop the strip (not even the quiet caught-up line) — the desktop reads
	// the same composed truth (the refreshed overview cache) the web's
	// users-row read serves. Restore to 1 → the strip (and the full due
	// panel) returns on both sides.
	{
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"dash_show_checkin":0}`)); err != nil {
			t.Fatalf("settings patch (check-in off): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (check-in off): %v", err)
		}
		stOff, liveOff := m11LiveFragment(t, client, base, "/api/dashboard")
		stOff2, localOff := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stOff != stOff2 {
			t.Errorf("dashboard fragment (check-in off) status: live %d local %d", stOff, stOff2)
		}
		m11Dump("dashboard-checkin-off", liveOff, localOff)
		m11Diff(t, "GET /api/dashboard (check-in off)", liveOff, localOff)
		if strings.Contains(localOff, "checkin-wrap") {
			t.Error("dash_show_checkin=0 must render NO strip (not even the quiet caught-up line)")
		}
		if strings.Contains(liveOff, "checkin-wrap") {
			t.Error("the live web fragment must agree: no strip at dash_show_checkin=0")
		}
		// restore ON: the strip + the due panel return (the true accumulated
		// list — nothing was lost while the feature was dark).
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"dash_show_checkin":1}`)); err != nil {
			t.Fatalf("settings patch (check-in on): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (check-in on): %v", err)
		}
		stOn, liveOn := m11LiveFragment(t, client, base, "/api/dashboard")
		stOn2, localOn := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if stOn != stOn2 {
			t.Errorf("dashboard fragment (check-in on) status: live %d local %d", stOn, stOn2)
		}
		m11Dump("dashboard-checkin-on", liveOn, localOn)
		m11Diff(t, "GET /api/dashboard (check-in on)", liveOn, localOn)
		if !strings.Contains(localOn, `<b class="checkin-count board-count">2 to check</b>`) {
			t.Error("dash_show_checkin=1 must restore the strip + the due pill")
		}
	}

	// (2) the #notebook widget GET (the flagged arm).
	st3, live2 := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
	st4, local2 := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
	if st3 != st4 {
		t.Errorf("notebook widget status: live %d local %d", st3, st4)
	}
	m11Diff(t, "GET /api/notes?dashboard=1", live2, local2)

	// (2b) THE TWIN PORT'S FAMILY ARMS (WEB-8..WEB-12): the pref-state +
	// data-state proves — the seeded paper row (the `scratch` scope's pull +
	// the LWW applier), the seeded link rows (the `linkdump` scope's pull +
	// the read-later render incl. the note lines + the date chips + the
	// fold), the visibility pref arms (the sticky module hidden AND visible
	// + the paper + the read-later hidden), the composed pref states (the
	// sticky default color, the sizes/toolbar/weight/height attrs), and the
	// attr-presence law ('' falls to the legacy slug; an explicit 'default'
	// overrides it; a slug rides its own attr). Every arm flips the LIVE
	// fixture's prefs through the REAL settings PATCH, refreshes the me
	// cache (the composed truth's own source), and byte-compares the widget
	// fragment against the live web render.
	{
		// The paper row: PUT through the REAL API (the warm 'paper' color +
		// the grid pattern + a content) — the scratch scope's pull lands it
		// in the mirror (the LWW applier).
		if resp, err := client.RequestFresh(ctx, http.MethodPut, "/api/scratchpaper", []byte(`{"content":"M11 twin paper","color":"paper","pattern":"grid"}`)); err != nil || resp.Status != http.StatusOK {
			t.Fatalf("the paper seed: %d %v %s", resp.Status, err, resp.Body)
		}
		// The link rows: seven captures through the REAL API (one with a
		// note, one scheme-less — the live normalizer arm, one FA-noted) —
		// the linkdump scope's pull lands them; the fold cap is 5, so the
		// read-later section renders 5 rows + the "See more (2)" fold.
		for _, body := range []string{
			`{"url":"https://hibana.ir","note":"the app itself"}`,
			`{"url":"example.com"}`,
			`{"url":"https://blog.example.co.uk","note":"why I saved this"}`,
			`{"url":"https://www.google.com"}`,
			`{"url":"https://aliassadi.workers.dev","note":"the dev worker"}`,
			`{"url":"https://sub.domain.co.ir"}`,
			`{"url":"https://github.com","note":"the repos"}`,
		} {
			if resp, err := client.RequestFresh(ctx, http.MethodPost, "/api/linkdump", []byte(body)); err != nil || resp.Status != http.StatusOK {
				t.Fatalf("the link seed %s: %d %v %s", body, resp.Status, err, resp.Body)
			}
		}
		// Re-pull the live truth (the scratch + linkdump scopes' first
		// real walk — the boot's own PullAll already proved the scopes
		// serve; this one lands the seeded rows).
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll after the family seeds: %v", errs)
		}
		stL, liveFam := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
		stLoc, localFam := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		if stL != stLoc {
			t.Errorf("notebook widget (family seeds) status: live %d local %d", stL, stLoc)
		}
		m11Dump("dashboard-family", liveFam, localFam)
		m11Diff(t, "GET /api/notes?dashboard=1 (family seeds)", liveFam, localFam)
		// the fold's own presence pin (the load-bearing assertion — the
		// fold only renders when the collection exceeds the 5-row cap).
		if !strings.Contains(localFam, `data-ld-folded="1"`) || !strings.Contains(localFam, "See more (2)") {
			t.Error("the seeded read-later collection (7 rows) must render the fold (data-ld-folded + See more (2))")
		}
		// the paper row's envelope arm: the mirror's row answers the SAME
		// bytes the live GET serves (the scratch scope's pull landed the
		// LWW pair verbatim — the local route reads the same truth).
		{
			liveJSON, jerr := client.RequestFresh(ctx, http.MethodGet, "/api/scratchpaper", nil)
			if jerr != nil || liveJSON.Status != http.StatusOK {
				t.Fatalf("the live paper GET: %d %v %s", liveJSON.Status, jerr, liveJSON.Body)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/scratchpaper", nil)
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("the local paper GET: %d %s", rec.Code, rec.Body.String())
			}
			// THE SERVE'S OWN FIELD SET: the scratch whole-set carries FIVE
			// fields (user_id, content, color, updated_at, revision —
			// delta-collections.ts's allow-list) — every served field
			// byte-matches the live row (the LWW pair landed verbatim).
			for _, want := range []string{`"content":"M11 twin paper"`, `"color":"paper"`} {
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("the paper row must carry %s (got %s)", want, rec.Body.String())
				}
			}
			var liveRow, localRow struct {
				UpdatedAt string `json:"updated_at"`
				Revision  int64  `json:"revision"`
			}
			_ = json.Unmarshal(liveJSON.Body, &liveRow)
			_ = json.Unmarshal(rec.Body.Bytes(), &localRow)
			if liveRow.UpdatedAt != localRow.UpdatedAt || liveRow.Revision != localRow.Revision {
				t.Errorf("the paper's LWW pair must byte-match the live row (live %s/%d local %s/%d)", liveRow.UpdatedAt, liveRow.Revision, localRow.UpdatedAt, localRow.Revision)
			}
			// THE INHERITED WEB TRUTH (recorded, pinned by this arm): the
			// serve's 5-field allow-list carries NO pattern — the live row's
			// 'grid' rides the REST path alone (the online gateway reads it;
			// the offline mirror keeps the born 'lines' until a local write
			// sets it through the queued op). The arm PINS the divergence
			// so a future web fix (the serve growing the pattern field)
			// flips it red and forces the twin's update — the
			// shared-feature law.
			if !strings.Contains(rec.Body.String(), `"pattern":"lines"`) {
				t.Errorf("the mirror's pattern must answer the born 'lines' (the serve carries no pattern — the recorded inherited truth): %s", rec.Body.String())
			}
		}
		// the linkdump GET's envelope arm: the pulled rows answer the SAME
		// bytes the live GET serves (the field order + the total).
		{
			liveJSON, jerr := client.RequestFresh(ctx, http.MethodGet, "/api/linkdump", nil)
			if jerr != nil || liveJSON.Status != http.StatusOK {
				t.Fatalf("the live linkdump GET: %d %v %s", liveJSON.Status, jerr, liveJSON.Body)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/linkdump", nil)
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("the local linkdump GET: %d %s", rec.Code, rec.Body.String())
			}
			if strings.TrimSpace(string(liveJSON.Body)) != strings.TrimSpace(rec.Body.String()) {
				t.Errorf("the link rows must byte-match after the linkdump pull:\nlive  %s\nlocal %s", liveJSON.Body, rec.Body.String())
			}
		}

		// THE PREF ARMS: one flip → one refresh → one byte-compare pair
		// (the widget + the whole dashboard fragment) per state; the states
		// cover the five rounds' whole pref surface.
		prefArm := func(name, patch string) {
			t.Helper()
			if resp, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(patch)); err != nil || resp.Status != http.StatusOK {
				t.Fatalf("the pref patch %s (%s): %d %v %s", name, patch, resp.Status, err, resp.Body)
			}
			if err := engine.RefreshChrome(ctx); err != nil {
				t.Fatalf("RefreshChrome (%s): %v", name, err)
			}
			stW, liveW := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
			stWLoc, localW := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
			if stW != stWLoc {
				t.Errorf("notebook widget (%s) status: live %d local %d", name, stW, stWLoc)
			}
			m11Dump("dashboard-pref-"+strings.ReplaceAll(name, " ", "-"), liveW, localW)
			m11Diff(t, "GET /api/notes?dashboard=1 ("+name+")", liveW, localW)
			stD, liveD := m11LiveFragment(t, client, base, "/api/dashboard")
			stDLoc, localD := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
			if stD != stDLoc {
				t.Errorf("dashboard fragment (%s) status: live %d local %d", name, stD, stDLoc)
			}
			m11Diff(t, "GET /api/dashboard ("+name+")", liveD, localD)
		}
		prefArm("notes hidden", `{"notes_visible":0}`)
		prefArm("scratch hidden", `{"scratch_visible":0}`)
		prefArm("read later hidden", `{"link_dump_visible":0}`)
		prefArm("sticky default color", `{"sticky_default_color":"blue"}`)
		prefArm("sticky size l + toolbar always", `{"sticky_font_size":"l","sp_toolbar":"always"}`)
		prefArm("weight bold + height l", `{"nb_weight":"bold","sp_height":"l"}`)
		// WEB-13 (the cull): the legacy nb_font arm RETIRES — the key left
		// the PATCH vocabulary (an nb_font-only body parses empty and dies
		// at the empty-update refine; the '' → legacy-slug fallback died
		// with the culled family). The attr-presence law survives on the
		// pack columns alone.
		prefArm("latin explicit default (NO attr)", `{"nb_font_latin":"default"}`)
		_, localNoAttr := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		if strings.Contains(localNoAttr, `data-nb-font-latin=`) {
			t.Error("an explicit nb_font_latin 'default' must render NO attr (the attr-presence law)")
		}
		prefArm("the font pair (latin pack slug + fa pack slug)", `{"nb_font_latin":"adabelle","nb_font_fa":"paeez"}`)
		// THE WEB-13 ARMS (the unified round's own pref surface): the
		// paper's OWN size rung + the four-rung ladder's top (the
		// re-scale), the notebook's child order (the owner's #12), and the
		// Dashboard tab's three rows — the section order, the header, the
		// vault banner. Each flip compares BOTH fragments byte-exact (the
		// prefArm law) + asserts the round's own markers on the local side.
		prefArm("paper size xxl + sticky xxl (the re-scale)", `{"sp_font_size":"xxl","sticky_font_size":"xxl"}`)
		_, localXXL := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		if !strings.Contains(localXXL, `data-nb-paper-size="xxl"`) || !strings.Contains(localXXL, `data-nb-sticky-size="xxl"`) {
			t.Error("the re-scale arm must ride BOTH size attrs (data-nb-paper-size=\"xxl\" + data-nb-sticky-size=\"xxl\")")
		}
		if !strings.Contains(localXXL, `data-sp-full`) || !strings.Contains(localXXL, `class="sp-full-hint small muted"`) {
			t.Error("the bounded paper's quiet full hint must ride the widget (p.sp-full-hint[data-sp-full hidden])")
		}
		prefArm("notebook children ld-first (the owner's #12)", `{"nb_order":"ld,notes,scratch"}`)
		_, localLD := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		{
			posLD := strings.Index(localLD, `id="linkdump"`)
			posNotes := strings.Index(localLD, `class="dash-note-headrow"`)
			posScratch := strings.Index(localLD, `id="scratchpaper"`)
			if posLD < 0 || posNotes < 0 || posScratch < 0 || !(posLD < posNotes && posNotes < posScratch) {
				t.Errorf("the ld-first order must render linkdump → sticky notes → scratch (ld=%d notes=%d scratch=%d)", posLD, posNotes, posScratch)
			}
		}
		prefArm("dashboard order notebook-first + header off (the owner's #12)", `{"dash_order":"notebook,projects,activity,todo","dash_show_header":0}`)
		_, localDashOrder := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		{
			if strings.Contains(localDashOrder, "<h1>") {
				t.Error("dash_show_header=0 must hide the page h1 (WEB-13's drift fix — the toggle was dead since S181)")
			}
			posNB := strings.Index(localDashOrder, `id="notebook"`)
			posProj := strings.Index(localDashOrder, `class="dash-projects-section"`)
			posAct := strings.Index(localDashOrder, `id="dashboard-activity"`)
			posTodo := strings.Index(localDashOrder, `id="dashboard-todo"`)
			if posNB < 0 || posProj < 0 || posAct < 0 || posTodo < 0 || !(posNB < posProj && posProj < posAct && posAct < posTodo) {
				t.Errorf("the notebook-first order must render notebook → projects → activity → todo (nb=%d proj=%d act=%d todo=%d)", posNB, posProj, posAct, posTodo)
			}
		}
		prefArm("vault banner row off (the owner's #12)", `{"dash_show_vault":0}`)
		_, localVaultOff := m11LocalFragment(t, rt, http.MethodGet, "/api/dashboard")
		if strings.Contains(localVaultOff, `data-vault-banner`) {
			t.Error("dash_show_vault=0 must retire the vault banner (the row owns the truth now — vaultCount-only is gone)")
		}
		prefArm("vault banner row back on (the restore)", `{"dash_show_vault":1}`)
		// THE FA ARM of the whole family state (the RTL + the Farsi pairs
		// ride the same pref stack).
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch (fa, family): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (fa, family): %v", err)
		}
		stFAF, liveFAF := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
		stFAFLoc, localFAF := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		if stFAF != stFAFLoc {
			t.Errorf("notebook widget (fa, family) status: live %d local %d", stFAF, stFAFLoc)
		}
		m11Dump("dashboard-family-fa", liveFAF, localFAF)
		m11Diff(t, "GET /api/notes?dashboard=1 (fa, family)", liveFAF, localFAF)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore (family): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore, family): %v", err)
		}

		// THE WRITE ARMS: the local paper PUT + the linkdump capture/delete
		// through the LOCAL router — the server's own JSON shapes (the
		// stamps are per-request instants, so the compares normalize the
		// VALUE, never the PRESENCE — the §14.2 rule), the mirror's own
		// truth (the row + the queued op), and the drain's convergence (the
		// pull re-serves the server's confirmed rows).
		{
			// the paper PUT: the whole-row replace with a NEWER stamp (the
			// client's moment) — applied:true + the row + the queued op.
			stamp := time.Now().UTC().Add(time.Hour).Format("2006-01-02T15:04:05.000Z")
			paperShape := regexp.MustCompile(`^\{"ok":true,"applied":true,"content":"M11 twin paper two","color":"yellow","pattern":"dots","updated_at":"` + regexp.QuoteMeta(stamp) + `","revision":[0-9]+\}$`)
			req := httptest.NewRequest(http.MethodPut, "/api/scratchpaper", strings.NewReader(`{"content":"M11 twin paper two","color":"yellow","pattern":"dots","updated_at":"`+stamp+`"}`))
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !paperShape.MatchString(strings.TrimSpace(rec.Body.String())) {
				t.Fatalf("the local paper PUT: %d %s (want the server's own shape)", rec.Code, rec.Body.String())
			}
			var revision int64
			if err := mirror.DB().QueryRowContext(ctx, `SELECT revision FROM scratch_papers WHERE user_id = (SELECT user_id FROM scratch_papers LIMIT 1)`).Scan(&revision); err != nil || revision < 2 {
				t.Errorf("the local paper write must bump the revision (got %d err %v)", revision, err)
			}
			var ops int
			if err := mirror.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM outbox WHERE entity = 'scratch_paper.patch'`).Scan(&ops); err != nil || ops != 1 {
				t.Errorf("the local paper write must queue exactly one op (got %d err %v)", ops, err)
			}
			// the LWW verdict arm: an OLDER stamp answers applied:false + the
			// STORED truth untouched.
			old := time.Now().UTC().Add(-24 * time.Hour).Format("2006-01-02T15:04:05.000Z")
			req = httptest.NewRequest(http.MethodPut, "/api/scratchpaper", strings.NewReader(`{"content":"stale","color":"paper","updated_at":"`+old+`"}`))
			rec = httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"applied":false`) || strings.Contains(rec.Body.String(), `"content":"stale"`) {
				t.Fatalf("the stale paper PUT must skip (applied:false, the stored truth): %d %s", rec.Code, rec.Body.String())
			}
			// the drain ships the applied write; the pull converges the
			// server's confirmed row back through the scratch whole set.
			if _, derr := engine.Drain(ctx); derr != nil {
				t.Fatalf("the paper drain: %v", derr)
			}
			if _, errs := engine.PullAll(ctx); len(errs) != 0 {
				t.Fatalf("the post-paper-drain pull: %v", errs)
			}
			var content string
			var color string
			if err := mirror.DB().QueryRowContext(ctx, `SELECT content, color FROM scratch_papers LIMIT 1`).Scan(&content, &color); err != nil || content != "M11 twin paper two" || color != "yellow" {
				t.Errorf("the pull must converge the server's confirmed paper row (got %q/%q err %v)", content, color, err)
			}
		}
		{
			// the linkdump capture: the client-generated id (the idempotent
			// replay identity) + the note; the replay answers the SAME row
			// (deduped) — the undo identity law.
			capID := m11NewUUID(t)
			captureBody := `{"id":"` + capID + `","url":"https://twin-port.example.org","note":"the capture arm"}`
			req := httptest.NewRequest(http.MethodPost, "/api/linkdump", strings.NewReader(captureBody))
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deduped":false`) || !strings.Contains(rec.Body.String(), `"domain":"twin-port.example.org"`) || !strings.Contains(rec.Body.String(), `"note":"the capture arm"`) {
				t.Fatalf("the local capture: %d %s (want the server's own shape)", rec.Code, rec.Body.String())
			}
			// the replay: the same id answers the SAME row, deduped.
			req = httptest.NewRequest(http.MethodPost, "/api/linkdump", strings.NewReader(captureBody))
			rec = httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deduped":true`) || !strings.Contains(rec.Body.String(), `"id":"`+capID+`"`) {
				t.Fatalf("the capture replay must answer the existing row (deduped:true): %d %s", rec.Code, rec.Body.String())
			}
			var mirrorRows int
			if err := mirror.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM link_dumps WHERE id = ?`, capID).Scan(&mirrorRows); err != nil || mirrorRows != 1 {
				t.Errorf("the capture + its replay must land exactly ONE row (got %d err %v)", mirrorRows, err)
			}
			var ops int
			if err := mirror.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM outbox WHERE entity = 'link_dump.create' AND entity_id = ?`, capID).Scan(&ops); err != nil || ops != 1 {
				t.Errorf("the capture must queue exactly one create op (got %d err %v)", ops, err)
			}
			// the delete arm: a seeded row dies locally (the hard delete) +
			// the delete op queues; the drain ships it; the pull's tombstone
			// phase converges (the row already gone).
			var victimID string
			if err := mirror.DB().QueryRowContext(ctx, `SELECT id FROM link_dumps WHERE url = 'https://github.com'`).Scan(&victimID); err != nil {
				t.Fatalf("the victim row: %v", err)
			}
			req = httptest.NewRequest(http.MethodDelete, "/api/linkdump/"+victimID, nil)
			rec = httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
				t.Fatalf("the local link delete: %d %s", rec.Code, rec.Body.String())
			}
			// the clear arm: the whole visible collection answers back (the
			// Undo's own body) — the cleared count rides the rows present.
			req = httptest.NewRequest(http.MethodPost, "/api/linkdump/clear", strings.NewReader(`{}`))
			rec = httptest.NewRecorder()
			rt.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) || !strings.Contains(rec.Body.String(), `"cleared":`) {
				t.Fatalf("the local link clear: %d %s", rec.Code, rec.Body.String())
			}
			// the drain ships the family's ops IN FIFO ORDER (the capture
			// first, the victim's delete, then the clear — which wipes the
			// server's collection too, every row tombstoned); the pull's
			// tombstone phase converges the mirror to the same EMPTY truth
			// (the local rows were already dropped by the local clear).
			if _, derr := engine.Drain(ctx); derr != nil {
				t.Fatalf("the linkdump drain: %v", derr)
			}
			if _, errs := engine.PullAll(ctx); len(errs) != 0 {
				t.Fatalf("the post-linkdump-drain pull: %v", errs)
			}
			var remaining int
			if err := mirror.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM link_dumps`).Scan(&remaining); err != nil {
				t.Fatalf("the post-clear count: %v", err)
			}
			if remaining != 0 {
				t.Errorf("the post-drain mirror must hold NO link rows (the clear drained + the pull converged; got %d)", remaining)
			}
			var liveRemaining int
			db, dberr := sql.Open("sqlite", filepath.Join(up.dir, "hibana.db"))
			if dberr == nil {
				_, _ = db.Exec(`PRAGMA busy_timeout = 8000`)
				_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM link_dumps`).Scan(&liveRemaining)
				db.Close()
			}
			if liveRemaining != 0 {
				t.Errorf("the live server's collection must be empty too (the drained clear wiped it; got %d)", liveRemaining)
			}
			// the widget's read-later section renders the SAME empty state
			// on both sides (the byte-exact law holds through the write
			// family's convergence).
			stW2, liveW2 := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
			stW2Loc, localW2 := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
			if stW2 != stW2Loc {
				t.Errorf("notebook widget (post-clear) status: live %d local %d", stW2, stW2Loc)
			}
			m11Diff(t, "GET /api/notes?dashboard=1 (post-clear)", liveW2, localW2)
		}
	}

	// (3) the projects fragment arms (the five views + grid home + stale).
	for _, arm := range []string{
		"/api/projects?view=grid",
		"/api/projects?view=cards",
		"/api/projects?view=list",
		"/api/projects?view=kanban",
		"/api/projects?view=sticky",
		"/api/projects?status=planning&view=grid",
		"/api/projects?status=planning&view=cards",
		// S08/A': the archived filter's own fragment (the sixth box's "View
		// all" hop + the projects page's Archived group source) — byte-exact
		// through the generic status filter the page already serves.
		"/api/projects?status=archived&view=cards",
	} {
		sLive, vLive := m11LiveFragment(t, client, base, arm)
		sLoc, vLoc := m11LocalFragment(t, rt, http.MethodGet, arm)
		if sLive != sLoc {
			t.Errorf("projects fragment %s status: live %d local %d", arm, sLive, sLoc)
		}
		m11Diff(t, "GET "+arm, vLive, vLoc)
		m11Dump(strings.ReplaceAll(strings.TrimPrefix(arm, "/api/projects?"), "&", "-"), vLive, vLoc)
	}

	// (4) the fall-through gates.
	req := httptest.NewRequest(http.MethodGet, "/api/notes", nil)
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("the JSON arm must still own the bare GET: %d", rec.Code)
	}
	var probe struct {
		Notes []map[string]any `json:"notes"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &probe); err != nil {
		t.Errorf("the bare GET answers JSON: %v", err)
	}

	// (5) THE M35 FA ROUND (the round's own language pairs — the dots' FA
	// labels [زرد/سبز/صورتی/آبی] + the pencil's + the picker's): flip the
	// fixture language, refresh the me cache (decision 82), compare the
	// widget fragment byte-exact against the live FA render, restore.
	{
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"fa"}`)); err != nil {
			t.Fatalf("settings patch (fa): %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (fa): %v", err)
		}
		stFA, liveFA := m11LiveFragment(t, client, base, "/api/notes?dashboard=1")
		stFA2, localFA := m11LocalFragment(t, rt, http.MethodGet, "/api/notes?dashboard=1")
		if stFA != stFA2 {
			t.Errorf("notebook widget (FA) status: live %d local %d", stFA, stFA2)
		}
		m11Diff(t, "GET /api/notes?dashboard=1 (FA)", liveFA, localFA)
		m11Dump("dashboard-fa-widget", liveFA, localFA)
		if _, err := client.RequestFresh(ctx, http.MethodPatch, "/api/settings", []byte(`{"language_pref":"en"}`)); err != nil {
			t.Fatalf("settings restore: %v", err)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (restore): %v", err)
		}
	}

	// (6) THE P&T CHECK-IN WRITE PARITY (the D1 round's own write arm): the
	// POST through the LOCAL router vs the LIVE route — both answer the
	// server's own JSON shape (the stamps are per-request instants, so the
	// compare normalizes the VALUE, never the PRESENCE — the §14.2 rule),
	// and the local side's mirror carries the stamp + the queued op (the
	// offline write's whole truth). The aged project B (never opened) is the
	// subject: its check-in moves the NULL to a stamp on BOTH sides.
	{
		liveResp, lerr := client.RequestFresh(ctx, http.MethodPost, "/api/projects/"+idB+"/check-in", nil)
		if lerr != nil || liveResp.Status != http.StatusOK {
			t.Fatalf("live check-in: %d %v %s", liveResp.Status, lerr, liveResp.Body)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/projects/"+idB+"/check-in", nil)
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("local check-in: %d %s", rec.Code, rec.Body.String())
		}
		shape := regexp.MustCompile(`^\{"ok":true,"lastCheckedAt":"20\d\d-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z"\}$`)
		if !shape.MatchString(strings.TrimSpace(rec.Body.String())) {
			t.Errorf("local check-in body: %s (want the server's own JSON shape)", rec.Body.String())
		}
		if !shape.MatchString(strings.TrimSpace(string(liveResp.Body))) {
			t.Errorf("live check-in body: %s (want the same shape)", liveResp.Body)
		}
		// the mirror's own truth: the stamp landed + the op queued + updated_at
		// stayed untouched (the check-in is not a content change).
		var stamp, updated string
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT last_checked_at, updated_at FROM projects WHERE id = ?`, idB).Scan(&stamp, &updated); err != nil {
			t.Fatalf("read the stamped row: %v", err)
		}
		if stamp == "" {
			t.Errorf("the local check-in must stamp the mirror's row (updated_at %q)", updated)
		}
		var ops int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM outbox WHERE entity = 'project.checkin' AND entity_id = ?`, idB).Scan(&ops); err != nil || ops != 1 {
			t.Errorf("the local check-in must queue exactly one op (got %d err %v)", ops, err)
		}
		// the drain ships it to the live server (the route's own 2xx), and the
		// pull converges the server's re-stamp back through the whole set.
		if _, derr := engine.Drain(ctx); derr != nil {
			t.Fatalf("the check-in drain: %v", derr)
		}
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("the post-drain pull: %v", errs)
		}
		var serverStamp string
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT last_checked_at FROM projects WHERE id = ?`, idB).Scan(&serverStamp); err != nil || serverStamp == "" {
			t.Errorf("the pull must converge the server's stamp (got %q err %v)", serverStamp, err)
		}
		var remaining int
		if err := mirror.DB().QueryRowContext(ctx,
			`SELECT COUNT(*) FROM outbox WHERE entity = 'project.checkin' AND entity_id = ?`, idB).Scan(&remaining); err != nil || remaining != 0 {
			t.Errorf("the drained op must be gone (got %d err %v)", remaining, err)
		}
	}
}
