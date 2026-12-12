package localapi

// difftest_dashboard_test.go — THE M7 DIFFERENTIAL BATTERY (offline-1to1
// Phase 3 Tier 2, the M6 q-arm precedent's shape: the web's grammar, the
// differential against the real localnode proving the parity, never a
// looser local re-invention): the dashboard read model + the calendar
// family, live vs local.
//
// Arms:
//   (1) the dashboard JSON arm — the deep compare + the weak etag class
//       (solvedThisWeek: the fixture seeds NO hurdles — both sides answer
//       0; the degradation for accounts WITH solved hurdles is the
//       recorded RECON §38.1 truth, never a battery arm);
//   (2) the resume seed — the entries/progress deep compare (bare
//       c.json: the etag class is absent on both sides);
//   (3) the calendar range read — the seeded dated families + the honest
//       empty miss window + the 400 grammar arms (a malformed day,
//       start>end, the >400-day span);
//   (4) the ICS export — byte-exact modulo the per-request DTSTAMP +
//       the filename's own day (the normalizer erases the VALUE, never
//       the PRESENCE — the §14.2 rule), + the months clamp arms;
//   (5) the fall-through gates — the dashboard's htmx fragment arm stays
//       Lane C (the S15 law holds), /api/rail is not owned (decision
//       135), the client-task write arms are not owned (Tier 3).
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both).

import (
        "context"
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

        "hibana/desktop/internal/api"
        "hibana/desktop/internal/router"
        "hibana/desktop/internal/store"
        hibanasync "hibana/desktop/internal/sync"
)

func TestM7DifferentialDashboardCalendar(t *testing.T) {
        if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
                t.Skip("the M7 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
        }
        ctx := context.Background()

        // --- the real server + the production-populated mirror (the S15 boot) --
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
        pullAll := func() {
                t.Helper()
                if _, errs := engine.PullAll(ctx); len(errs) != 0 {
                        t.Fatalf("PullAll: %v", errs)
                }
        }
        pullAll()
        if err := engine.RefreshChrome(ctx); err != nil {
                t.Fatalf("RefreshChrome (the me-cache capture): %v", err)
        }
        if !mirror.MirrorWarm(ctx) {
                t.Fatal("the mirror must be warm after PullAll + RefreshChrome")
        }
        reg := New(mirror)
        reg.SetBaseURL("https://hibana.ir") // the ICS's appUrl: appUrlOf(cfg)'s default — the localnode leaves APP_URL unset, so the canonical origin the server answers is hibana.ir
        rt, err := router.New(router.Options{Client: client, Local: reg})
        if err != nil {
                t.Fatalf("router.New: %v", err)
        }

        // live: the plain JSON reads through the real API client.
        live := func(method, path string) *api.Response {
                t.Helper()
                resp, lerr := client.RequestFresh(ctx, method, path, nil)
                if lerr != nil {
                        if se, ok := lerr.(*api.StatusError); ok {
                                return &api.Response{Status: se.Status, Body: []byte(se.Body)}
                        }
                        t.Fatalf("live %s %s: %v", method, path, lerr)
                }
                return resp
        }
        // seedLive: a live write through the real API client.
        seedLive := func(method, path string, body []byte) *api.Response {
                t.Helper()
                resp, lerr := client.RequestFresh(ctx, method, path, body)
                if lerr != nil {
                        t.Fatalf("seedLive %s %s: %v", method, path, lerr)
                }
                return resp
        }
        // liveRaw: a raw client over the SAME cookie jar (the ICS arm — a
        // non-JSON body the api client would mis-handle).
        liveRaw := func(path string) (int, http.Header, string) {
                t.Helper()
                hc := &http.Client{Jar: client.CookieJar(), Timeout: 30 * time.Second}
                resp, rerr := hc.Get(st.Base + path)
                if rerr != nil {
                        t.Fatalf("liveRaw %s: %v", path, rerr)
                }
                defer resp.Body.Close()
                b, _ := io.ReadAll(resp.Body)
                return resp.StatusCode, resp.Header, string(b)
        }
        // local: through the REAL router (Lane B consult).
        local := func(method, target string) *httptest.ResponseRecorder {
                t.Helper()
                req := httptest.NewRequest(method, target, nil)
                rec := httptest.NewRecorder()
                rt.ServeHTTP(rec, req)
                return rec
        }

        // ---- the live seed (the real API): the dated families, distinct names,
        // ---- ms-apart stamps (the ORDER BY tie guard). NO hurdles (the
        // ---- solvedThisWeek fixture honesty), NO client tasks (the tasks
        // ---- degradation's honest fixture — RECON §38.2).
        dayA := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
        dayB := time.Now().UTC().AddDate(0, 0, 11).Format("2006-01-02")
        dayC := time.Now().UTC().AddDate(0, 0, 12).Format("2006-01-02")
        datedProjectID := ""
        {
                resp := seedLive(http.MethodPost, "/api/projects", []byte(`{"title":"M7 Diff Dated Project","description":"the battery's dated project","status":"developing","due_date":"`+dayA+`"}`))
                if resp.Status != 201 {
                        t.Fatalf("dated project create: %d %s", resp.Status, resp.Body)
                }
                var cr struct {
                        ID string `json:"id"`
                }
                if err := json.Unmarshal(resp.Body, &cr); err != nil || cr.ID == "" {
                        t.Fatalf("dated project parse: %v %s", err, resp.Body)
                }
                datedProjectID = cr.ID
        }
        {
                resp := seedLive(http.MethodPost, "/api/sadhana/tasks", []byte(`{"quadrant":1,"title":"M7 Diff Dated Todo","due_date":"`+dayB+`"}`))
                if resp.Status != 201 {
                        t.Fatalf("dated todo create: %d %s", resp.Status, resp.Body)
                }
        }
        {
                resp := seedLive(http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M7 Diff Sticky","color":"pink","note_date":"`+dayC+`","sticky":true}`))
                if resp.Status != 201 {
                        t.Fatalf("sticky create: %d %s", resp.Status, resp.Body)
                }
        }
        {
                resp := seedLive(http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M7 Diff Day note text","note_date":"`+dayA+`","sticky":false}`))
                if resp.Status != 201 {
                        t.Fatalf("day note create: %d %s", resp.Status, resp.Body)
                }
        }
        {
                // A quick note carrying a project attach — the dashboard JSON's
                // notes arm exercises the project_id column.
                resp := seedLive(http.MethodPost, "/api/notes", []byte(`{"kind":"note","content":"M7 Diff Dash note"}`))
                if resp.Status != 201 {
                        t.Fatalf("dash note create: %d %s", resp.Status, resp.Body)
                }
                var cr struct {
                        ID string `json:"id"`
                }
                if err := json.Unmarshal(resp.Body, &cr); err != nil || cr.ID == "" {
                        t.Fatalf("dash note parse: %v %s", err, resp.Body)
                }
                resp = seedLive(http.MethodPatch, "/api/notes/"+cr.ID, []byte(`{"project_id":"`+datedProjectID+`"}`))
                if resp.Status != 200 {
                        t.Fatalf("dash note attach: %d %s", resp.Status, resp.Body)
                }
        }
        pullAll()

        // ---- the comparison helpers (the S15/M6 rules) ------------------------
        assertJSON := func(name, path string) {
                t.Helper()
                srv := live(http.MethodGet, path)
                loc := local(http.MethodGet, path)
                if loc.Code != srv.Status {
                        t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, srv.Status, loc.Code, loc.Body.String())
                        return
                }
                if lct := loc.Header().Get("Content-Type"); lct != "application/json" {
                        t.Errorf("[%s] content-type: local %q", name, lct)
                }
                if d := normalizeETag(srv.ETag); d != normalizeETag(loc.Header().Get("ETag")) {
                        t.Errorf("[%s] etag class: server %q vs local %q", name, srv.ETag, loc.Header().Get("ETag"))
                }
                var sv, lv any
                if err := json.Unmarshal(srv.Body, &sv); err != nil {
                        t.Fatalf("[%s] server JSON decode: %v (%.200s)", name, err, srv.Body)
                }
                if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
                        t.Fatalf("[%s] local JSON decode: %v (%.200s)", name, err, loc.Body.String())
                }
                if d := firstJSONDiff(sv, lv, "$"); d != "" {
                        t.Errorf("[%s] body divergence at %s\n  server: %.600s\n  local : %.600s", name, d, clip(srv.Body), loc.Body.String())
                }
        }
        // normalizeIcs erases the per-request noise VALUES (the DTSTAMP stamps
        // + the filename's own day), never the PRESENCE (the §14.2 rule — the
        // shape must survive on both sides).
        dtstampRe := regexp.MustCompile(`DTSTAMP:\d{8}T\d{6}Z`)
        fnDayRe := regexp.MustCompile(`hibana-calendar-\d{4}-\d{2}-\d{2}\.ics`)
        normalizeIcs := func(body, disposition string) (string, string) {
                return dtstampRe.ReplaceAllString(body, "DTSTAMP:<STAMP>"), fnDayRe.ReplaceAllString(disposition, "hibana-calendar-<DAY>.ics")
        }
        assertICS := func(name, path string) {
                t.Helper()
                scode, shdr, sbody := liveRaw(path)
                loc := local(http.MethodGet, path)
                if loc.Code != scode {
                        t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)", name, scode, loc.Code, loc.Body.String())
                        return
                }
                if ct := loc.Header().Get("Content-Type"); ct != "text/calendar; charset=utf-8" {
                        t.Errorf("[%s] content-type: local %q", name, ct)
                }
                nsBody, nsCD := normalizeIcs(sbody, shdr.Get("Content-Disposition"))
                nlBody, nlCD := normalizeIcs(loc.Body.String(), loc.Header().Get("Content-Disposition"))
                if nsCD != nlCD {
                        t.Errorf("[%s] content-disposition: server %q vs local %q", name, nsCD, nlCD)
                }
                if shdr.Get("X-Hibana-Events") != loc.Header().Get("X-Hibana-Events") {
                        t.Errorf("[%s] X-Hibana-Events: server %q vs local %q", name, shdr.Get("X-Hibana-Events"), loc.Header().Get("X-Hibana-Events"))
                }
                if nlBody != nsBody {
                        t.Errorf("[%s] ics bytes: %d server bytes vs %d local bytes (first divergence at byte %d)\n  server: %.500s\n  local : %.500s",
                                name, len(nsBody), len(nlBody), firstByteDiff([]byte(nsBody), []byte(nlBody)), clip([]byte(nsBody)), nlBody)
                }
        }

        // ---- ARM 1: the dashboard JSON ----------------------------------------
        t.Run("the_dashboard_json", func(t *testing.T) {
                assertJSON("the dashboard read model", "/api/dashboard")
        })

        // ---- ARM 2: the resume seed -------------------------------------------
        t.Run("the_resume_seed", func(t *testing.T) {
                assertJSON("the resume seed", "/api/dashboard/resume-seed")
        })

        // ---- ARM 3: the calendar range read ------------------------------------
        t.Run("the_calendar_range", func(t *testing.T) {
                lo := time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02")
                hi := time.Now().UTC().AddDate(0, 0, 20).Format("2006-01-02")
                assertJSON("the seeded window (all three dated families)", "/api/calendar?start="+lo+"&end="+hi)
                assertJSON("the honest empty miss window", "/api/calendar?start=2031-01-01&end=2031-01-31")
        })

        // ---- ARM 3b: the 400 grammar arms --------------------------------------
        t.Run("the_calendar_400_arms", func(t *testing.T) {
                for name, path := range map[string]string{
                        "a malformed day":   "/api/calendar?start=2026-6-1&end=2026-6-30",
                        "a missing end":     "/api/calendar?start=2026-06-01",
                        "start after end":   "/api/calendar?start=2026-06-30&end=2026-06-01",
                        "the >400-day span": "/api/calendar?start=2025-01-01&end=2026-06-01",
                } {
                        srv := live(http.MethodGet, path)
                        loc := local(http.MethodGet, path)
                        if loc.Code != srv.Status || loc.Code != 400 {
                                t.Errorf("[%s] the 400 arm: server %d vs local %d (want 400; local body: %.200s)", name, srv.Status, loc.Code, loc.Body.String())
                                continue
                        }
                        if strings.TrimSpace(loc.Body.String()) != strings.TrimSpace(string(srv.Body)) {
                                t.Errorf("[%s] the 400 body: server %q vs local %q", name, srv.Body, loc.Body.String())
                        }
                }
        })

        // ---- ARM 4: the ICS export ---------------------------------------------
        t.Run("the_ics_export", func(t *testing.T) {
                assertICS("the default (6-month) window", "/api/export/calendar.ics")
                assertICS("the months=1 window", "/api/export/calendar.ics?months=1")
                assertICS("the months=99 clamp (24)", "/api/export/calendar.ics?months=99")
                assertICS("the months=abc arm (the default 6)", "/api/export/calendar.ics?months=abc")
        })

        // ---- ARM 5: the fall-through gates (the S15 law holds) -----------------
        t.Run("the_fall_through_gates", func(t *testing.T) {
                // M9b (the embeds round): the dashboard's htmx fragment arm is
                // OWNED warm — the bundled dashboard page drives it (the S15
                // law; decision 134's lift executed as M9b-1). The assert flips
                // with the same reason line as its /api/rail twin below (the
                // decision-143 shape — the ownership CHANGE is the recorded
                // decision itself, never a weakened test).
                hx := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
                hx.Header.Set("HX-Request", "true")
                if _, ok := reg.Lookup(hx); !ok {
                        t.Error("warm: the dashboard htmx fragment arm must be owned (M9b — the bundled page drives it; decision 134's lift)")
                }
                // M9 (the chrome restoration): /api/rail is OWNED warm — nav.js's rail
                // panel (the restored chrome's consumer) reads the eight mirrored lists
                // through this arm; decision 135's other half (the Coming-up client-tasks
                // list) stays degraded until the Tier-3 clients round. This gate is the
                // twin the M9 amendment of TestM7RegistryGates (localapi_test.go:774)
                // missed — the first CI observation that could see the lanes (M10, the
                // REST API restored) caught it red; the assert flips with the same
                // reason line, never a weakened test (the ownership CHANGE is the
                // recorded M9 decision itself).
                if _, ok := reg.Lookup(httptest.NewRequest(http.MethodGet, "/api/rail", nil)); !ok {
                        t.Error("warm: GET /api/rail must be owned (M9 — the rail read model; the chrome restoration)")
                }
                // The client-task write arms are not owned (Tier 3's own).
                if _, ok := reg.Lookup(httptest.NewRequest(http.MethodPost, "/api/projects/"+datedProjectID+"/tasks", nil)); ok {
                        t.Error("POST /api/projects/:id/tasks must stay Lane C (the Tier-3 clients round)")
                }
                if _, ok := reg.Lookup(httptest.NewRequest(http.MethodDelete, "/api/tasks/xyz", nil)); ok {
                        t.Error("DELETE /api/tasks/:id must stay Lane C (the Tier-3 clients round)")
                }
        })
}
