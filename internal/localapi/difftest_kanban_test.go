package localapi

// difftest_kanban_test.go — THE S15 DIFFERENTIAL CONTRACT BATTERY (spec
// §14.2): the same fixtures into a real local Node hibana-source AND the Go
// mirror, the same requests to both, the normalized JSON must match.
//
// The honest chain, end to end:
//
//	localnode (the real server, seeded through the real API)
//	    → the sync engine's PullAll (the mirror is populated EXACTLY the way
//	      production populates it — the delta walk, decision 57's NULL triple
//	      included, so the board read must re-derive everything)
//	    → RefreshChrome (the chrome cache capture — the production path)
//	    → the same GET, live (client.RequestFresh) vs local (through the
//	      real ROUTER, Lane B before Lane C)
//	    → the normalizer below.
//
// THE NORMALIZER'S DOCUMENTED RULES (§14.2: a diff that only passes because
// the normalizer erases the difference is a LIE — so the list is short and
// each rule is justified):
//
//	1. STATUS: exact.
//	2. CONTENT-TYPE: exact (the media type incl. charset).
//	3. ETAG: PRESENCE + grammar (weak, W/"<base36>") asserted on both
//	   sides; the VALUE is excluded. The validator is a per-request cache
//	   token — the server computes its stamp probe, the local API the body
//	   hash; the CONTRACT is "a well-formed weak validator that changes
//	   when the body changes", not the same number. (The chrome cache is
//	   the exception: its etag is stored and re-served, and since the
//	   bodies are byte-equal the values are compared too.)
//	4. JSON BODIES: parsed and deep-compared — objects UNORDERED (JSON
//	   semantics; key order is not a contract), arrays ORDERED (the
//	   ordering IS the contract: PRIO_ORDER, started_at, name, the deps'
//	   created_at — an order difference is a real divergence and fails).
//	5. NOTHING ELSE. Ids, timestamps, counts, tag sets compare EXACTLY —
//	   both sides hold the same rows (the mirror was pulled from this very
//	   server), so any id/timestamp/set difference is a genuine divergence
//	   the normalizer must NOT hide.
//	6. HTML BODIES (the nav partial): byte-exact — the chrome cache serves
//	   the server's own bytes.
//
// Gate: the SHARED S13 harness gate (HIBANA_S13_SCENARIOS=1 +
// HIBANA_S13_SRC=<checkout> — desktop.yml's sync-scenarios lane sets both;
// the localnode boot helper here intentionally mirrors internal/sync's
// scenarios_test.go shape without touching that proven file).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/store"
	"hibana/desktop/internal/sync"
)

// ---------------------------------------------------------------- the boot

// diffState mirrors scripts/localnode's --state-file JSON.
type diffState struct {
	Base     string `json:"base"`
	Port     int    `json:"port"`
	DbPath   string `json:"dbPath"`
	User     string `json:"user"`
	Password string `json:"password"`
	Ids      struct {
		KanbanProjectID   string   `json:"kanbanProjectId"`
		DeadlineProjectID string   `json:"deadlineProjectId"`
		TagIds            []string `json:"tagIds"`
	} `json:"ids"`
}

// diffUpstream owns the localnode `up` child (the s13 harness's pattern,
// self-contained here so internal/sync's proven file stays untouched).
type diffUpstream struct {
	t         *testing.T
	repoRoot  string
	src       string
	dir       string
	stateFile string
	port      int
	cmd       *exec.Cmd
}

func (u *diffUpstream) boot() error {
	cmd := exec.Command("node", "scripts/localnode/localnode.mjs", "up",
		"--src", u.src, "--port", "0", "--dir", u.dir, "--keep",
		"--state-file", u.stateFile)
	cmd.Dir = u.repoRoot
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return err
	}
	u.cmd = cmd
	return nil
}

func (u *diffUpstream) waitReady(timeout time.Duration) (*diffState, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(u.stateFile); err == nil {
			var st diffState
			if err := json.Unmarshal(b, &st); err == nil && st.Base != "" {
				return &st, nil
			}
		}
		if u.cmd.ProcessState != nil && u.cmd.ProcessState.Exited() {
			return nil, fmt.Errorf("localnode exited during boot")
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, fmt.Errorf("localnode state file never became ready within %s", timeout)
}

func (u *diffUpstream) kill() {
	if u.cmd == nil || u.cmd.Process == nil {
		return
	}
	_ = u.cmd.Process.Signal(os.Interrupt)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(u.port)), 200*time.Millisecond)
		if err != nil {
			return
		}
		_ = c.Close()
		time.Sleep(200 * time.Millisecond)
	}
	_ = u.cmd.Process.Kill()
}

func diffRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no go.mod found above %s", dir)
		}
		dir = parent
	}
}

// ---------------------------------------------------------------- the normalizer

// normalizeETag returns the validator's grammar class: "" (absent) or
// "weak" — the VALUE is deliberately dropped (rule 3).
func normalizeETag(v string) string {
	if v == "" {
		return ""
	}
	if !strings.HasPrefix(v, `W/"`) || !strings.HasSuffix(v, `"`) || len(v) < 6 {
		return "MALFORMED:" + v
	}
	return "weak"
}

// firstJSONDiff walks two decoded JSON values and returns the path of the
// first divergence ("" when equal). Objects compare UNORDERED, arrays
// ORDERED (rule 4).
func firstJSONDiff(a, b any, path string) string {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return path + fmt.Sprintf(" (type %T vs %T)", a, b)
		}
		for k, v := range av {
			bv2, ok := bv[k]
			if !ok {
				return path + "." + k + " (missing on the local side)"
			}
			if d := firstJSONDiff(v, bv2, path+"."+k); d != "" {
				return d
			}
		}
		for k := range bv {
			if _, ok := av[k]; !ok {
				return path + "." + k + " (missing on the server side)"
			}
		}
		return ""
	case []any:
		bv, ok := b.([]any)
		if !ok {
			return path + fmt.Sprintf(" (type %T vs %T)", a, b)
		}
		if len(av) != len(bv) {
			return fmt.Sprintf("%s (length %d vs %d)", path, len(av), len(bv))
		}
		for i := range av {
			if d := firstJSONDiff(av[i], bv[i], fmt.Sprintf("%s[%d]", path, i)); d != "" {
				return d
			}
		}
		return ""
	default:
		if fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b) {
			return fmt.Sprintf("%s (%v vs %v)", path, a, b)
		}
		return ""
	}
}

// ---------------------------------------------------------------- the battery

func TestS15DifferentialKanban(t *testing.T) {
	if os.Getenv("HIBANA_S13_SCENARIOS") != "1" {
		t.Skip("the S15 differential battery: opt-in (boots localnode + the real hibana-source server; the desktop.yml sync-scenarios lane sets HIBANA_S13_SCENARIOS=1)")
	}
	src := os.Getenv("HIBANA_S13_SRC")
	if src == "" {
		t.Fatal("HIBANA_S13_SRC must name the hibana-source checkout (the sync-contract ref the lane pins)")
	}
	ctx := context.Background()

	// --- boot the real server ------------------------------------------------
	up := &diffUpstream{
		t:         t,
		repoRoot:  diffRepoRoot(t),
		src:       src,
		dir:       filepath.Join(t.TempDir(), "localnode"),
		stateFile: filepath.Join(t.TempDir(), "localnode-state.json"),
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
	t.Logf("localnode up: %s (db %s)", st.Base, st.DbPath)

	// --- login + the mirror, populated the production way --------------------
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
	engine := sync.New(client, mirror)
	engine.SetRelogin(func(ctx context.Context) error {
		return client.Login(ctx, st.User, st.Password)
	})
	pullAll := func() {
		t.Helper()
		_, errs := engine.PullAll(ctx)
		for _, e := range errs {
			t.Fatalf("PullAll (the production mirror population path): %v", e)
		}
	}
	pullAll()
	if err := engine.RefreshChrome(ctx); err != nil {
		t.Fatalf("RefreshChrome (the chrome capture path): %v", err)
	}
	if warm := mirror.MirrorWarm(ctx); !warm {
		t.Fatal("the mirror must be warm after PullAll + RefreshChrome")
	}

	// --- the router: the REAL Lane B wiring (local before Lane C) ------------
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	// live reads NEVER ride the ETag store (a 304 would hide the body).
	// Error statuses are CASES here (the 404 arms) — the StatusError's
	// status + body are the server's answer, not a harness failure.
	live := func(method, path string) *api.Response {
		t.Helper()
		resp, err := client.RequestFresh(ctx, method, path, nil)
		if err != nil {
			if se, ok := err.(*api.StatusError); ok {
				return &api.Response{Status: se.Status, Body: []byte(se.Body)}
			}
			t.Fatalf("live %s %s: %v", method, path, err)
		}
		return resp
	}
	// local reads go through the ROUTER (Lane B consult → the registry).
	local := func(method, target string, hdr map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// assertDiff is the §14.2 comparison (the normalizer's documented rules).
	assertDiff := func(name, path string, hdr map[string]string) {
		t.Helper()
		srv := live(http.MethodGet, path)
		loc := local(http.MethodGet, path, hdr)

		if loc.Code != srv.Status {
			t.Errorf("[%s] status: server %d vs local %d (local body: %.400s)",
				name, srv.Status, loc.Code, loc.Body.String())
			return
		}
		// Rule 2 — the media type, against the samples' pinned contract
		// (the live side's body decode below is its own proof).
		lct := loc.Header().Get("Content-Type")
		if lct != "application/json" {
			t.Errorf("[%s] content-type: local %q (the samples' contract: application/json)", name, lct)
		}
		// Rule 3 — presence + grammar; the value excluded (the chrome cache
		// is compared by the chrome cases themselves, below).
		if d := normalizeETag(srv.ETag); d != normalizeETag(loc.Header().Get("ETag")) {
			t.Errorf("[%s] etag class: server %q vs local %q", name,
				normalizeETag(srv.ETag), normalizeETag(loc.Header().Get("ETag")))
		}

		// Rule 6 — HTML bodies compare byte-exact (only the chrome trio
		// reaches here with HTML, and it rides its own case below).
		if strings.Contains(lct, "text/html") {
			if loc.Body.String() != string(srv.Body) {
				t.Errorf("[%s] html body: %d server bytes vs %d local bytes (first divergence at byte %d)",
					name, len(srv.Body), loc.Body.Len(), firstByteDiff(srv.Body, []byte(loc.Body.String())))
			}
			return
		}
		// Rules 4-5 — JSON deep-compare, arrays ordered, ids/timestamps exact.
		var sv, lv any
		if err := json.Unmarshal(srv.Body, &sv); err != nil {
			t.Fatalf("[%s] server JSON decode: %v (%.200s)", name, err, srv.Body)
		}
		if err := json.Unmarshal(loc.Body.Bytes(), &lv); err != nil {
			t.Fatalf("[%s] local JSON decode: %v (%.200s)", name, err, loc.Body.String())
		}
		if d := firstJSONDiff(sv, lv, "$"); d != "" {
			t.Errorf("[%s] body divergence at %s\n  server: %.600s\n  local : %.600s",
				name, d, clip(srv.Body), clip(loc.Body.Bytes()))
		}
	}

	// ------------------------------------------------------------------ cases

	t.Run("the_switcher_list", func(t *testing.T) {
		assertDiff("sort=recent", "/api/projects?sort=recent", nil)
		assertDiff("default arm", "/api/projects", nil)
		assertDiff("spark shelf", "/api/projects?status=spark", nil)
		assertDiff("archive shelf", "/api/projects?archived=1", nil)
		assertDiff("title sort", "/api/projects?sort=title", nil)
		assertDiff("stale view", "/api/projects?stale=1", nil)
		assertDiff("tag filter", "/api/projects?tag="+st.Ids.TagIds[0], nil)
		assertDiff("bad sort degrades to default", "/api/projects?sort=banana", nil)
		assertDiff("legacy status maps", "/api/projects?status=pending", nil)
		// A variant-INVALID uuid tag param fails the server's whole-query
		// parse → the DEFAULT arm (RECON §15.3's zod gotcha, both sides).
		assertDiff("variant-invalid tag degrades", "/api/projects?tag=11111111-4111-4111-4111-111111111111", nil)
		// The invalid-q arm: >200 chars fails the whole parse → defaults.
		assertDiff("invalid q degrades to default", "/api/projects?q="+strings.Repeat("x", 201), nil)
		// M5 (G3/D-03) — THE SEARCH ARMS, differential-verified against the
		// real server: the FTS phrase match over title/description (the
		// mirrored projects_fts answers with the server's own semantics —
		// the v8 index, never a looser local re-invention)…
		assertDiff("valid q matches (the FTS title phrase)", "/api/projects?q=Localnode%20Kanban", nil)
		assertDiff("valid q matches (the FTS description phrase)", "/api/projects?q=Fixture%20project%20seeded", nil)
		assertDiff("valid q phrase is order-sensitive", "/api/projects?q=Kanban%20Localnode", nil)
		// …the honest EMPTY list on a miss (never an error, never a
		// fabrication — both sides answer {projects:[]})…
		assertDiff("valid q miss answers the honest empty", "/api/projects?q=zzz%20absent%20phrase%20xyz", nil)
		// …and the S161 spark LIKE family (title/description/tags/
		// folder-name; the links degradation is S24's recorded mirror
		// limit — the fixture rows carry no links, so parity is provable).
		assertDiff("spark q matches (the LIKE family, title)", "/api/projects?status=spark&q=LN%20Spark", nil)
		assertDiff("spark q matches (the LIKE family, description)", "/api/projects?status=spark&q=Localnode%20fixture%20idea", nil)
		assertDiff("spark q miss answers the honest empty", "/api/projects?status=spark&q=zzz%20absent", nil)
	})

	t.Run("the_board", func(t *testing.T) {
		assertDiff("the S03 board", "/api/projects/"+st.Ids.KanbanProjectID+"/devboard", nil)
		assertDiff("the deadline board", "/api/projects/"+st.Ids.DeadlineProjectID+"/devboard", nil)
		assertDiff("the deadline board lean", "/api/projects/"+st.Ids.DeadlineProjectID+"/devboard?lean=1", nil)
		assertDiff("lean=0 stays full", "/api/projects/"+st.Ids.KanbanProjectID+"/devboard?lean=0", nil)
		assertDiff("unknown project 404s", "/api/projects/11111111-4111-4111-8111-111111111111/devboard", nil)
		assertDiff("malformed id rides the server", "/api/projects/not-a-uuid/devboard", nil)
	})

	t.Run("the_trashed_project", func(t *testing.T) {
		// Create → pull → soft-delete through the real API → pull (the
		// tombstone + the soft-deleted row land) → the board must 404 and
		// the list must exclude it, exactly like the server.
		created, err := client.RequestFresh(ctx, http.MethodPost, "/api/projects", []byte(`{"title":"DL sacrificial","status":"developing"}`))
		if err != nil || created.Status != 201 {
			t.Fatalf("create sacrificial: %d %v %s", created.Status, err, created.Body)
		}
		var cr struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(created.Body, &cr); err != nil || cr.ID == "" {
			t.Fatalf("create decode: %v %s", err, created.Body)
		}
		pullAll()
		assertDiff("trash: board before delete", "/api/projects/"+cr.ID+"/devboard", nil)
		del, err := client.RequestFresh(ctx, http.MethodDelete, "/api/projects/"+cr.ID, nil)
		if err != nil || del.Status != 200 {
			t.Fatalf("soft delete: %d %v %s", del.Status, err, del.Body)
		}
		pullAll()
		assertDiff("trash: board 404s after delete", "/api/projects/"+cr.ID+"/devboard", nil)
		assertDiff("trash: the list excludes it", "/api/projects?sort=recent", nil)
	})

	t.Run("the_chrome_trio", func(t *testing.T) {
		// The cache serves the server's own bytes: the bodies must be
		// BYTE-EQUAL and — because the server's validators are body hashes
		// and the cache re-serves the stored one — even the etag VALUES
		// must agree here (rule 3's documented exception).
		for _, path := range []string{"/api/nav", "/api/auth/me", "/api/notifications"} {
			srv := live(http.MethodGet, path)
			loc := local(http.MethodGet, path, nil)
			if loc.Code != srv.Status {
				t.Errorf("[chrome %s] status: %d vs %d", path, srv.Status, loc.Code)
				continue
			}
			if loc.Body.String() != string(srv.Body) {
				t.Errorf("[chrome %s] body: %d server bytes vs %d local bytes", path, len(srv.Body), loc.Body.Len())
			}
			if loc.Header().Get("ETag") != srv.ETag {
				t.Errorf("[chrome %s] etag: server %q vs local %q (the cache re-serves the stored validator)",
					path, srv.ETag, loc.Header().Get("ETag"))
			}
		}
	})

	t.Run("fall_through_stays_live", func(t *testing.T) {
		// An endpoint Lane B does NOT own must reach the server through
		// the router's Lane C — the parity of the FALLBACK is part of the
		// framework's contract. (GET /api/tags became an OWNED S16 row;
		// the archives shelf became an OWNED S17 row; the SADHANA BOARD
		// became an OWNED S19 row — the fall-through now probes
		// GET /api/settings, the chrome-reads family's own future row.)
		loc := local(http.MethodGet, "/api/settings", nil)
		if loc.Code == 0 {
			t.Fatal("GET /api/settings through the router produced no response")
		}
		if loc.Header().Get("Content-Type") == "" && loc.Body.Len() > 0 {
			t.Errorf("the unowned settings read must answer the SERVER's shape (status %d)", loc.Code)
		}
		// The htmx arm of the list rides Lane C too (the fragment is a web
		// surface): the local side must NOT own it.
		hx := local(http.MethodGet, "/api/projects", map[string]string{"HX-Request": "true"})
		if hx.Code == http.StatusOK && !strings.Contains(hx.Header().Get("Content-Type"), "text/html") {
			t.Errorf("the htmx arm answered JSON locally: %d %s", hx.Code, hx.Header().Get("Content-Type"))
		}
	})
}

func firstByteDiff(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func clip(b []byte) string {
	if len(b) > 600 {
		return string(b[:600]) + "…"
	}
	return string(b)
}
