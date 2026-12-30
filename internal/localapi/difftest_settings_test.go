package localapi

// difftest_settings_test.go — THE M25b DIFFERENTIAL BATTERY (the D-06
// settings family's desktop data half — the consumption of the web half
// v0.4.1.78 @ the M25b pin 7f6e8fe3): the settings family's reads + the
// queued write family live vs outbox+drain, the M24 battery's harness shape
// verbatim. Arms (the spec docs/specs/d06-settings-family.md §2's five):
//
//      (1) prefs_get_byte_equal — GET /api/settings answered live vs local,
//          byte-for-byte (the composing arm: the cached overview's prefs
//          slice re-served in the wire's own shape, no seats owed).
//      (2) trash_listing_byte_equal — GET /api/settings/trash live vs
//          local over the SAME seeded trash state (a soft-deleted project
//          + note + todo), byte-for-byte — collectTrashItems' exact shape
//          (days_left, the note's first-line snippet, newest first).
//      (3) age_out_view_filter — an 8-day-old deleted row NEVER lists (the
//          mirror's trash view ages out on the server's own cron schedule,
//          SYNC.md §4's doctrine arm) while a VIEW filter only: the live
//          row is never touched (the mirror row survives the listing's
//          omission), and the fresh rows still list.
//      (4) queued_patch_roundtrip — the D-04=A local-first law end to end:
//          the queued PATCH applies locally through the seats (the local
//          GET answers the seated truth while the wire still answers the
//          old value), the grammar arms answer the wire's own 400s, the
//          drain lands (200 {ok:true}), the seats dissolve, and the
//          RefreshChrome convergence re-caches the overview so the local
//          GET answers the wire's bytes again — PLUS THE S05 SEAM PROVEN
//          ON THE WIRE: the queued trash purge of the seeded project makes
//          the WIRE's own strict-since delta re-serve the swept note past
//          a pre-pull watermark (the v0.4.1.78 stamp — the round's whole
//          point, asserted against the real server's answer).
//      (5) avatar_queued_trio — the GITHUB-ONLY honest class (the M22b
//          logo arm's own recorded law): the localnode carries no
//          cfg.github.token, so the wire's happy-path PUT body is honestly
//          unprovable — the arm pins the QUEUED shape alone: the PUT
//          answers the queued {"ok":true} (the wire answers {ok,path}
//          where path is the server's mint — a queued upload cannot know
//          it; the page's own handler is verified body-agnostic), the
//          file GET serves the INSTANT bytes, the composed me carries the
//          honestly-named pending marker, the media drain HOLDS on the
//          localnode's honest 503 github_not_configured (never dropped),
//          the SEC-9 sniff parity answers invalid_image, and the DELETE
//          round-trips end to end (the seat's cleared verdict + THE
//          UN-LANDED UPLOAD CANCEL — the id-window ordering law, the logo
//          family's own class + the drain's 200 + the seat's dissolution).
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/store"
)

func TestM25bDifferentialSettings(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()
	up, st, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()
	_ = st

	pullAll := func() {
		t.Helper()
		if _, errs := engine.PullAll(ctx); len(errs) != 0 {
			t.Fatalf("PullAll: %v", errs)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}
	// THE MEDIA DIR (the S25 harness law — the queue refuses to wire
	// without it; the avatar trio's PUT enqueues real bytes).
	if err := mirror.SetMediaDir(t.TempDir() + "/media"); err != nil {
		t.Fatalf("SetMediaDir: %v", err)
	}
	reg := New(mirror)
	user, _, _ := mirror.MirrorUserID(ctx)

	// do: the LOCAL arm (Lane B — never a wire touch).
	do := func(method, target, body string) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h, ok := reg.Lookup(req)
		if !ok {
			t.Fatalf("local %s %s: NOT OWNED", method, target)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	// live: the REAL server's answer over the shared cookie jar.
	live := func(method, target, body string) (int, string) {
		resp, err := client.Request(ctx, method, target, []byte(body))
		if err != nil {
			var se *api.StatusError
			if errors.As(err, &se) {
				return se.Status, se.Body
			}
			t.Fatalf("live %s %s: %v", method, target, err)
		}
		return resp.Status, string(resp.Body)
	}
	// the local PNG bytes (the real signature — the sniff's own grammar).
	png64 := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	gifAsPng := "R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7" // a real GIF, declared image/png — the sniff must catch it
	_ = gifAsPng

	// ---- the seeded trash world (live creates + live soft-deletes) --------------
	pc, pb := live("POST", "/api/projects", `{"title":"M25b trash source project","status":"developing"}`)
	if pc != 201 {
		t.Fatalf("project create: %d %s", pc, pb)
	}
	var pr struct{ ID string }
	if err := json.Unmarshal([]byte(pb), &pr); err != nil {
		t.Fatalf("project decode: %v", err)
	}
	pid := pr.ID
	// an attached note (the AP-32 sweep's target) + a plain todo + a plain note
	nc, nb := live("POST", "/api/notes", `{"kind":"note","content":"the swept attach holder","project_id":"`+pid+`"}`)
	if nc != 201 {
		t.Fatalf("note create: %d %s", nc, nb)
	}
	var nr struct{ ID string }
	if err := json.Unmarshal([]byte(nb), &nr); err != nil {
		t.Fatalf("note decode: %v", err)
	}
	nid := nr.ID
	tc, tb := live("POST", "/api/sadhana/tasks", `{"title":"M25b trash todo","quadrant":1}`)
	if tc != 201 && tc != 200 {
		t.Fatalf("todo create: %d %s", tc, tb)
	}
	var tr struct{ ID string }
	if err := json.Unmarshal([]byte(tb), &tr); err != nil {
		t.Fatalf("todo decode: %v", err)
	}
	tid := tr.ID
	// soft-delete all three through their own live routes (the trash panel's rows)
	if c, b := live("DELETE", "/api/projects/"+pid, ""); c != 200 {
		t.Fatalf("project soft delete: %d %s", c, b)
	}
	if c, b := live("DELETE", "/api/notes/"+nid, ""); c != 200 {
		t.Fatalf("note soft delete: %d %s", c, b)
	}
	if c, b := live("DELETE", "/api/sadhana/tasks/"+tid, ""); c != 200 {
		t.Fatalf("todo soft delete: %d %s", c, b)
	}
	pullAll()
	// THE ROUND'S SECOND HALF (the app's own cadence — the pull + the
	// chrome re-capture): the seeded trash changed the wire's overview
	// answer, so the overview cache re-captures before any verbatim
	// compare (the chrome law serves the capture verbatim).
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome: %v", err)
	}

	// ---- (1) THE GET PREFS ARM — byte-equal live vs local -----------------------
	t.Run("prefs_get_byte_equal", func(t *testing.T) {
		lc, lb := live("GET", "/api/settings", "")
		if lc != 200 {
			t.Fatalf("live prefs read: %d %s", lc, lb)
		}
		rec := do("GET", "/api/settings", "")
		if rec.Code != 200 {
			t.Fatalf("local prefs read: %d %s", rec.Code, recBody(rec))
		}
		if rec.Body.String() != lb {
			t.Fatalf("the prefs answer diverges from the wire:\n local: %s\n  wire: %s", rec.Body.String(), lb)
		}
		// the overview itself: the chrome lane serves the cached body verbatim
		oc, ob := live("GET", "/api/settings/overview", "")
		if oc != 200 {
			t.Fatalf("live overview read: %d %s", oc, ob)
		}
		rec = do("GET", "/api/settings/overview", "")
		if rec.Code != 200 {
			t.Fatalf("local overview read: %d %s", rec.Code, recBody(rec))
		}
		if rec.Body.String() != ob {
			t.Fatalf("the overview answer diverges from the wire (the chrome verbatim law):\n local: %.400s\n  wire: %.400s", rec.Body.String(), ob)
		}
	})

	// ---- (2) THE TRASH LISTING ARM — byte-equal over the same seeded state ------
	t.Run("trash_listing_byte_equal", func(t *testing.T) {
		lc, lb := live("GET", "/api/settings/trash", "")
		if lc != 200 {
			t.Fatalf("live trash read: %d %s", lc, lb)
		}
		rec := do("GET", "/api/settings/trash", "")
		if rec.Code != 200 {
			t.Fatalf("local trash read: %d %s", rec.Code, recBody(rec))
		}
		if rec.Body.String() != lb {
			t.Fatalf("the trash listing diverges from the wire:\n local: %s\n  wire: %s", rec.Body.String(), lb)
		}
		// the three seeded rows are all present, newest first
		var listing struct {
			Items []struct {
				ID   string `json:"id"`
				Kind string `json:"kind"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
			t.Fatalf("trash decode: %v", err)
		}
		if len(listing.Items) != 3 {
			t.Fatalf("the seeded trash must list exactly 3 rows: %d", len(listing.Items))
		}
		for _, it := range listing.Items {
			if it.ID != pid && it.ID != nid && it.ID != tid {
				t.Fatalf("unexpected trash row: %+v", it)
			}
		}
	})

	// ---- (3) THE AGE-OUT VIEW FILTER — the ghosts never surface -----------------
	t.Run("age_out_view_filter", func(t *testing.T) {
		// the wire's own stamp, restored byte-exact after the aging (a
		// millis-less rewrite would diverge the listings below — the stamp
		// is the wire's byte, preserved).
		var origStamp string
		if err := mirror.RawQueryRow(ctx, `SELECT deleted_at FROM sadhana_tasks WHERE id = ?`, []any{tid}, &origStamp); err != nil {
			t.Fatalf("read the todo stamp: %v", err)
		}
		// age the todo's deleted_at 8 days back IN THE MIRROR (the cron-purged
		// residue class — the server row is gone; the mirror keeps the ghost).
		eightDaysAgo := time.Now().UTC().Add(-8 * 24 * time.Hour).Format(time.RFC3339)
		if _, err := mirror.DB().ExecContext(ctx,
			`UPDATE sadhana_tasks SET deleted_at = ? WHERE id = ?`, eightDaysAgo, tid); err != nil {
			t.Fatalf("age the todo row: %v", err)
		}
		rec := do("GET", "/api/settings/trash", "")
		if rec.Code != 200 {
			t.Fatalf("local trash read: %d %s", rec.Code, recBody(rec))
		}
		if strings.Contains(rec.Body.String(), tid) {
			t.Fatalf("an 8-day-old deleted row must NEVER list (the age-out view filter): %s", rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), pid) || !strings.Contains(rec.Body.String(), nid) {
			t.Fatalf("the fresh rows must still list: %s", rec.Body.String())
		}
		// A VIEW filter only — the live row was never touched.
		var stillThere int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM sadhana_tasks WHERE id = ? AND deleted_at IS NOT NULL`, []any{tid}, &stillThere); err != nil || stillThere != 1 {
			t.Fatalf("the aged row must SURVIVE the listing's omission (a view filter, never a touch): %d err %v", stillThere, err)
		}
		// restore the honest stamp for the arms below (the wire's own byte)
		if _, err := mirror.DB().ExecContext(ctx,
			`UPDATE sadhana_tasks SET deleted_at = ? WHERE id = ?`, origStamp, tid); err != nil {
			t.Fatalf("restore the todo stamp: %v", err)
		}
	})

	// ---- (4) THE QUEUED PATCH ROUND-TRIP + THE S05 SEAM ON THE WIRE --------------
	t.Run("queued_patch_roundtrip", func(t *testing.T) {
		// the wire's own truth before the flip (the convergence target)
		_, wireBefore := live("GET", "/api/settings", "")

		// the grammar arms answer the wire's own verdicts
		rec := do("PATCH", "/api/settings", `{"language_pref":"de"}`)
		if rec.Code != 400 || recBody(rec) != `{"error":"invalid_input"}` {
			t.Fatalf("the bad language arm: %d %s", rec.Code, recBody(rec))
		}
		rec = do("PATCH", "/api/settings", `{"dash_order":"TODO,projects"}`)
		if rec.Code != 400 {
			t.Fatalf("the bad dash_order arm: %d %s", rec.Code, recBody(rec))
		}
		rec = do("PATCH", "/api/settings", `{"bogus":"x"}`)
		if rec.Code != 400 || recBody(rec) != `{"error":"invalid_input"}` {
			t.Fatalf("the all-unknown arm (zod strips; the refine finds the parsed object empty): %d %s", rec.Code, recBody(rec))
		}
		rec = do("PATCH", "/api/settings", `{"bogus":"x","timezone":"UTC"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the mixed arm (zod strips the unknown; the known key still lands): %d %s", rec.Code, recBody(rec))
		}
		// THE BARE CALENDAR ARM — the wire's own truth: calendar_pref IS a
		// schema key (enum-gated, counted by the refine — a 200 on the wire;
		// the stored value is the server's own derivation). The battery
		// pins the verdict the whole-parse assumption got wrong.
		rec = do("PATCH", "/api/settings", `{"calendar_pref":"shamsi"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the bare calendar arm (the refine counts the schema key): %d %s", rec.Code, recBody(rec))
		}
		// drain the grammar 200s before the seated flip: the outbox's own
		// coalesce MERGED the two consecutive settings.patch ops (the
		// later-field-wins overlay), so ONE row drains — the counts below
		// stay exact.
		if g, gerr := engine.Drain(ctx); gerr != nil {
			t.Fatalf("the grammar drain: %v", gerr)
		} else if g.Done != 1 {
			t.Fatalf("the coalesced grammar op must drain 1: %+v", g)
		}

		// THE SEATED FLIP — the local truth wins until the round refresh confirms
		rec = do("PATCH", "/api/settings", `{"timezone":"Asia/Tehran","dash_order":"todo,projects,notebook,activity"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the queued PATCH: %d %s", rec.Code, recBody(rec))
		}
		rec = do("GET", "/api/settings", "")
		if rec.Code != 200 {
			t.Fatalf("the seated GET: %d %s", rec.Code, recBody(rec))
		}
		var seated struct {
			Prefs struct {
				Timezone  string `json:"timezone"`
				DashOrder string `json:"dash_order"`
			} `json:"prefs"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &seated); err != nil {
			t.Fatalf("seated decode: %v", err)
		}
		if seated.Prefs.Timezone != "Asia/Tehran" || seated.Prefs.DashOrder != "todo,projects,notebook,activity" {
			t.Fatalf("the seated truth must answer: %+v", seated.Prefs)
		}
		// the wire still answers the OLD value (the local truth leads)
		if c, b := live("GET", "/api/settings", ""); c == 200 && b == rec.Body.String() {
			t.Fatalf("the wire must still answer the old value before the drain (got %s)", b)
		}
		// the seat row exists
		var seatVal string
		if _, ok, err := mirror.GetMeta(ctx, store.SettingsPrefsPendingKey); err != nil || !ok {
			t.Fatalf("the pending-prefs seat must exist: %v", err)
		}
		_ = seatVal

		// THE DRAIN — the op lands, the seat dissolves
		drain, derr := engine.Drain(ctx)
		if derr != nil {
			t.Fatalf("drain: %v", derr)
		}
		if drain.Done != 1 {
			t.Fatalf("the drain must land exactly one op: %+v", drain)
		}
		if _, ok, err := mirror.GetMeta(ctx, store.SettingsPrefsPendingKey); err != nil || ok {
			t.Fatalf("the seat must dissolve on the drain's 2xx (ok=%v err=%v)", ok, err)
		}
		// the RefreshChrome convergence: the overview re-caches the confirmed truth
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome: %v", err)
		}
		_, wireAfter := live("GET", "/api/settings", "")
		rec = do("GET", "/api/settings", "")
		if rec.Body.String() != wireAfter {
			t.Fatalf("the converged prefs must byte-equal the wire:\n local: %s\n  wire: %s", rec.Body.String(), wireAfter)
		}
		if rec.Body.String() == wireBefore {
			t.Fatalf("the wire's value must have MOVED with the landed PATCH (still %s)", wireBefore)
		}

		// THE WEB-13 SEATED FLIP (the unified round's own vocabulary): the
		// four-rung ladder + the paper's rung + the child order + the
		// banner row — the seat lands the local truth, the retired
		// vocabulary dies at the wall, the drain replays, the refresh
		// converges (the same law, the new keys).
		rec = do("PATCH", "/api/settings", `{"sticky_font_size":"xxl","sp_font_size":"l","nb_order":"ld,notes,scratch","dash_show_vault":0}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the WEB-13 seated PATCH: %d %s", rec.Code, recBody(rec))
		}
		rec = do("GET", "/api/settings", "")
		var seated13 struct {
			Prefs struct {
				StickyFontSize string `json:"sticky_font_size"`
				SpFontSize     string `json:"sp_font_size"`
				NbOrder        string `json:"nb_order"`
				DashShowVault  int64  `json:"dash_show_vault"`
			} `json:"prefs"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &seated13); err != nil {
			t.Fatalf("the WEB-13 seated decode: %v", err)
		}
		if seated13.Prefs.StickyFontSize != "xxl" || seated13.Prefs.SpFontSize != "l" || seated13.Prefs.NbOrder != "ld,notes,scratch" || seated13.Prefs.DashShowVault != 0 {
			t.Fatalf("the WEB-13 seated truth must answer: %+v", seated13.Prefs)
		}
		// the retired vocabulary + the new walls: nb_font (the empty
		// parse), the retired 's' rung on both ladders, the junk order.
		for _, bad := range []string{`{"nb_font":"kalam"}`, `{"sticky_font_size":"s"}`, `{"sp_font_size":"s"}`, `{"nb_order":"scratch,projects"}`} {
			rec = do("PATCH", "/api/settings", bad)
			if rec.Code != 400 {
				t.Fatalf("the WEB-13 junk PATCH %s must 400: %d %s", bad, rec.Code, recBody(rec))
			}
		}
		if g, gerr := engine.Drain(ctx); gerr != nil {
			t.Fatalf("the WEB-13 drain: %v", gerr)
		} else if g.Done != 1 {
			t.Fatalf("the WEB-13 drain must land one op: %+v", g)
		}
		if err := engine.RefreshChrome(ctx); err != nil {
			t.Fatalf("RefreshChrome (WEB-13): %v", err)
		}
		_, wire13 := live("GET", "/api/settings", "")
		rec = do("GET", "/api/settings", "")
		if rec.Body.String() != wire13 {
			t.Fatalf("the WEB-13 converged prefs must byte-equal the wire:\n local: %s\n  wire: %s", rec.Body.String(), wire13)
		}

		// THE S05 SEAM ON THE WIRE — the pre-pull watermark, then the local purge
		var watermark struct {
			ServerTime string `json:"server_time"`
		}
		if c, b := live("GET", "/api/sync/changes?scope=notes", ""); c != 200 {
			t.Fatalf("the wire's notes pull: %d %s", c, b)
		} else if err := json.Unmarshal([]byte(b), &watermark); err != nil {
			t.Fatalf("watermark decode: %v", err)
		}
		// the local purge of the seeded project: the row drops + the AP-32
		// sweep stamps the attached note locally (byte-parity with the wire)
		rec = do("POST", "/api/settings/trash/purge", `{"kind":"project","id":"`+pid+`"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true,"kind":"project","id":"`+pid+`"}` {
			t.Fatalf("the local purge: %d %s", rec.Code, recBody(rec))
		}
		var gone int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE id = ?`, []any{pid}, &gone); err != nil || gone != 0 {
			t.Fatalf("the local project row must drop: %d err %v", gone, err)
		}
		var attach struct {
			ProjectID *string
			UpdatedAt string
		}
		if err := mirror.RawQueryRow(ctx, `SELECT project_id, updated_at FROM quick_notes WHERE id = ?`, []any{nid}, &attach.ProjectID, &attach.UpdatedAt); err != nil {
			t.Fatalf("the swept note read: %v", err)
		}
		if attach.ProjectID != nil {
			t.Fatalf("the local sweep must null the attach: %+v", attach)
		}
		// the drain lands the purge on the wire (the v0.4.1.78 arm — stamped)
		drain2, derr2 := engine.Drain(ctx)
		if derr2 != nil {
			t.Fatalf("drain 2: %v", derr2)
		}
		if drain2.Done != 1 {
			t.Fatalf("the purge drain must land exactly one op: %+v", drain2)
		}
		// THE WIRE'S OWN STRICT-SINCE ANSWER: the swept note re-served past the
		// watermark with project_id null — THE SEAM, proven against the real server
		c, b := live("GET", "/api/sync/changes?scope=notes&since="+urlquery(watermark.ServerTime), "")
		if c != 200 {
			t.Fatalf("the wire's since-pull: %d %s", c, b)
		}
		var page struct {
			Upserts map[string][]struct {
				ID        string  `json:"id"`
				ProjectID *string `json:"project_id"`
				UpdatedAt string  `json:"updated_at"`
			} `json:"upserts"`
		}
		if err := json.Unmarshal([]byte(b), &page); err != nil {
			t.Fatalf("the since-pull decode: %v", err)
		}
		notes := page.Upserts["quick_notes"]
		var found bool
		for _, n := range notes {
			if n.ID == nid {
				found = true
				if n.ProjectID != nil {
					t.Fatalf("the WIRE must serve the swept note's null attach: %+v", n)
				}
				if !(n.UpdatedAt > watermark.ServerTime) {
					t.Fatalf("the WIRE's stamp must move past the pre-pull watermark: %s vs %s", n.UpdatedAt, watermark.ServerTime)
				}
			}
		}
		if !found {
			t.Fatalf("the wire must re-serve the swept note past the watermark (got %d notes)", len(notes))
		}
		// THE NOTE PURGE (kind=note — the arm the cascade assumption skipped):
		// the wire hard-deletes ONLY the row the kind names — 0017's
		// project_id is a BARE column (no FK cascade), so the attached
		// trashed note SURVIVES the project purge (the seam above just
		// proved it still re-serves). The convergence this arm promises
		// needs the note's own local purge + drain.
		rec = do("POST", "/api/settings/trash/purge", `{"kind":"note","id":"`+nid+`"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true,"kind":"note","id":"`+nid+`"}` {
			t.Fatalf("the local note purge: %d %s", rec.Code, recBody(rec))
		}
		var noteGone int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM quick_notes WHERE id = ?`, []any{nid}, &noteGone); err != nil || noteGone != 0 {
			t.Fatalf("the local note row must drop: %d err %v", noteGone, err)
		}
		drain3, derr3 := engine.Drain(ctx)
		if derr3 != nil {
			t.Fatalf("drain 3: %v", derr3)
		}
		if drain3.Done != 1 {
			t.Fatalf("the note purge drain must land exactly one op: %+v", drain3)
		}
		// the listing converges: the project + the note are gone both sides
		pullAll()
		lc, lb := live("GET", "/api/settings/trash", "")
		if lc != 200 {
			t.Fatalf("live trash after purge: %d %s", lc, lb)
		}
		rec = do("GET", "/api/settings/trash", "")
		if rec.Body.String() != lb {
			t.Fatalf("the post-purge listing must converge:\n local: %s\n  wire: %s", rec.Body.String(), lb)
		}
		if strings.Contains(lb, pid) || strings.Contains(lb, nid) {
			t.Fatalf("the purged rows must be gone from the wire's own listing: %s", lb)
		}
	})

	// ---- (5) THE AVATAR QUEUED TRIO — the honest GITHUB-ONLY class --------------
	t.Run("avatar_queued_trio", func(t *testing.T) {
		// THE PUT — the queued shape {"ok":true} (the GITHUB-ONLY class: the
		// wire's path key is the server's mint; the localnode carries no
		// cfg.github.token, so the wire's happy-path body is honestly
		// unprovable HERE — the M22b logo arm's own recorded law).
		rec := do("PUT", "/api/settings/avatar", `{"dataBase64":"`+png64+`","mimeType":"image/png"}`)
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the queued avatar PUT: %d %s", rec.Code, recBody(rec))
		}
		// the SEC-9 sniff parity: a GIF declared image/png answers invalid_image
		rec = do("PUT", "/api/settings/avatar", `{"dataBase64":"`+gifAsPng+`","mimeType":"image/png"}`)
		if rec.Code != 400 || recBody(rec) != `{"error":"invalid_image"}` {
			t.Fatalf("the sniff parity arm: %d %s", rec.Code, recBody(rec))
		}
		// the instant bytes: the file GET serves the QUEUED bytes
		rec = do("GET", "/api/settings/avatar/file", "")
		if rec.Code != 200 || rec.Body.Len() == 0 {
			t.Fatalf("the queued avatar bytes must serve instantly: %d %d bytes", rec.Code, rec.Body.Len())
		}
		// the composed me carries the honestly-named pending marker
		rec = do("GET", "/api/auth/me", "")
		if rec.Code != 200 {
			t.Fatalf("the composed me: %d %s", rec.Code, recBody(rec))
		}
		var me struct {
			User struct {
				AvatarPath string `json:"avatar_path"`
			} `json:"user"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
			t.Fatalf("me decode: %v", err)
		}
		if me.User.AvatarPath != store.AvatarPendingPath {
			t.Fatalf("the composed me must carry the pending marker %q: %q", store.AvatarPendingPath, me.User.AvatarPath)
		}
		// the media drain HOLDS on the localnode's honest 503 (github_not_
		// configured) — queued and will not vanish, never dropped
		media, merr := engine.DrainMedia(ctx)
		if merr != nil {
			t.Fatalf("media drain: %v", merr)
		}
		if media.Done != 0 {
			t.Fatalf("the GITHUB-ONLY upload must NOT land on the tokenless localnode: %+v", media)
		}
		var attempts int64
		var state string
		if err := mirror.RawQueryRow(ctx, `SELECT attempts, state FROM media_queue WHERE kind = 'avatar' AND target_id = ?`, []any{user}, &attempts, &state); err != nil {
			t.Fatalf("the held avatar queue row: %v", err)
		}
		if attempts < 1 || state == store.MediaQueueStateDead {
			t.Fatalf("the avatar upload must HOLD on the localnode's honest 5xx (attempts %d state %s)", attempts, state)
		}

		// THE DELETE — the seat's cleared verdict + THE UN-LANDED UPLOAD CANCEL
		rec = do("DELETE", "/api/settings/avatar", "")
		if rec.Code != 200 || recBody(rec) != `{"ok":true}` {
			t.Fatalf("the avatar delete: %d %s", rec.Code, recBody(rec))
		}
		var queueLeft int
		if err := mirror.RawQueryRow(ctx, `SELECT COUNT(*) FROM media_queue WHERE kind = 'avatar'`, []any{}, &queueLeft); err != nil {
			t.Fatalf("the cancelled upload read: %v", err)
		}
		if queueLeft != 0 {
			t.Fatalf("THE UN-LANDED UPLOAD CANCEL (the id-window ordering law): %d avatar rows left", queueLeft)
		}
		// the local file GET 404s (the cleared seat — no bytes serve)
		rec = do("GET", "/api/settings/avatar/file", "")
		if rec.Code != 404 {
			t.Fatalf("the cleared seat must answer the honest 404: %d %s", rec.Code, recBody(rec))
		}
		// the delete op drains GREEN on the wire (removeRemote is best-effort
		// — the tokenless localnode's 404-ish listDir is swallowed server-side)
		drain, derr := engine.Drain(ctx)
		if derr != nil {
			t.Fatalf("the delete drain: %v", derr)
		}
		if drain.Done != 1 {
			t.Fatalf("the avatar delete must land: %+v", drain)
		}
		if v, ok, err := mirror.GetMeta(ctx, store.SettingsAvatarPendingKey); err != nil || ok {
			t.Fatalf("the avatar seat must dissolve on the delete's 2xx (v=%q ok=%v err=%v)", v, ok, err)
		}
		// the wire's own user row answers the removed avatar (the drain landed)
		mc, mb := live("GET", "/api/settings/overview", "")
		if mc != 200 {
			t.Fatalf("the live overview after the delete: %d %s", mc, mb)
		}
		if strings.Contains(mb, `"avatar_path":"`) {
			t.Fatalf("the wire's avatar must be null after the landed delete: %.200s", mb)
		}
	})
}

// urlquery percent-encodes the watermark for the sync pull's query string.
func urlquery(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.', r == '~':
			b.WriteRune(r)
		default:
			b.WriteString(fmt.Sprintf("%%%02X", r))
		}
	}
	return b.String()
}
