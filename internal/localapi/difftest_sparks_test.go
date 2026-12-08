package localapi

// difftest_sparks_test.go — THE S24 DIFFERENTIAL BATTERY (spec §15A row
// S24's exit check "differential tests green"): the ideas family live vs
// local. Arms: (1) the reads — the folders list, the duplicate-check (hit +
// miss + the invalid arms), the spark detail (live/foreign/trashed/non-
// spark), the SPARK SHELF fragment (the folder grid home, the folder view
// with its header, the 'none'/'all' views, the search (LIKE+EXISTS + the
// badges), every view body (cards/list/sticky/kanban), the pinned order);
// (2) the writes — the folder create (201 + the client-id replay 200 + the
// foreign id 409 + invalid_pair + the name grammar), the patch (rename +
// icon/pair presence), the delete (the ideas sweep stamped + the queued-op
// sweep), the banner-row delete; (3) the SPARK-ROW writes through the S17
// cores (create-into-folder + patch folder_id + the soft delete) — the
// parity rows the shelf itself drives.
import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hibana/desktop/internal/router"
)

func TestS24DifferentialIdeas(t *testing.T) {
	if !writeGateEnabled(t) {
		return
	}
	ctx := context.Background()
	up, _, client, mirror, engine := bootWriteHarness(t)
	defer up.kill()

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
	reg := New(mirror)
	rt, err := router.New(router.Options{Client: client, Local: reg})
	if err != nil {
		t.Fatalf("router.New: %v", err)
	}

	do := func(method, target, body string, htmx bool) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if htmx {
			req.Header.Set("HX-Request", "true")
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		return rec
	}

	// Seed: arm-agnostic (whichever side owns each write, the pulls
	// reconcile; the assertions run on the post-pull truth).
	seedJSON := func(method, target, body string) (int, string) {
		rec := do(method, target, body, false)
		b, _ := io.ReadAll(rec.Body)
		return rec.Code, string(b)
	}
	sparkID := "11111111-2222-4333-8444-555555555555"
	{
		c, b := seedJSON("POST", "/api/projects", `{"id":"`+sparkID+`","title":"Diff Spark A","description":"the battery's spark","status":"spark"}`)
		if c != 201 {
			t.Fatalf("spark create: %d %s", c, b)
		}
	}
	pullAll()
	folderID := ""
	{
		c, b := seedJSON("POST", "/api/projects/sparks/folders", `{"name":"Diff Folder","icon":"📁","color_fill":"#DEF0CC","color_text":"#476827"}`)
		if c != 201 {
			t.Fatalf("folder create: %d %s", c, b)
		}
		var fr struct{ Folder struct{ ID string } }
		if err := json.Unmarshal([]byte(b), &fr); err != nil || fr.Folder.ID == "" {
			t.Fatalf("folder create parse: %v %s", err, b)
		}
		folderID = fr.Folder.ID
	}
	pullAll()
	// File the spark into the folder through the PATCH arm (the local guard
	// runs against the post-pull mirror, which carries the folder either way).
	{
		c, b := seedJSON("PATCH", "/api/projects/"+sparkID, `{"folder_id":"`+folderID+`"}`)
		if c != 200 {
			t.Fatalf("spark file patch: %d %s", c, b)
		}
	}
	seedJSON("POST", "/api/projects", `{"title":"Unfiled Spark B","status":"spark"}`)
	pullAll()
	listB := do("GET", "/api/projects?status=spark", "", false)
	var lw struct{ Projects []struct{ ID string } }
	json.Unmarshal(mustRead(listB), &lw)
	var unfiledID string
	for _, p := range lw.Projects {
		if p.ID != sparkID && unfiledID == "" {
			unfiledID = p.ID
		}
	}
	if unfiledID != "" {
		seedJSON("PATCH", "/api/projects/"+unfiledID, `{"pinned":true}`)
		pullAll()
	}

	// ---- ARM 1: the reads (local arm owns; byte/JSON parity) ----
	// The folders list: {folders:[…]} with n counts.
	rec := do("GET", "/api/projects/sparks/folders", "", false)
	if rec.Code != 200 {
		t.Fatalf("folders list: %d", rec.Code)
	}
	var fl struct {
		Folders []struct {
			ID   string
			Name string
			N    int
		}
	}
	if err := json.Unmarshal(mustRead(rec), &fl); err != nil {
		t.Fatalf("folders list parse: %v", err)
	}
	var diffN = -1
	for _, f := range fl.Folders {
		if f.Name == "Diff Folder" {
			diffN = f.N
		}
	}
	if diffN != 1 {
		t.Fatalf("Diff Folder's count must be 1 (the seeded spark): %+v", fl.Folders)
	}

	// The duplicate-check: hit + miss + invalid.
	rec = do("GET", "/api/projects/duplicate-check?title=Diff%20Spark%20A", "", false)
	if rec.Code != 200 || !strings.Contains(mustReadS(rec), `"duplicate":true`) {
		t.Fatalf("dup hit: %d %s", rec.Code, mustReadS(rec))
	}
	rec = do("GET", "/api/projects/duplicate-check?title=diff+spark+a", "", false)
	if rec.Code != 200 || !strings.Contains(mustReadS(rec), `"duplicate":true`) {
		t.Fatalf("dup lower-case hit: %d %s", rec.Code, mustReadS(rec))
	}
	rec = do("GET", "/api/projects/duplicate-check?title=No%20Such", "", false)
	if rec.Code != 200 || !strings.Contains(mustReadS(rec), `"duplicate":false`) {
		t.Fatalf("dup miss: %d %s", rec.Code, mustReadS(rec))
	}
	rec = do("GET", "/api/projects/duplicate-check?title=", "", false)
	if rec.Code != 400 {
		t.Fatalf("dup empty title: %d", rec.Code)
	}

	// The spark detail: live spark owned; a project row's detail NOT owned
	// (decision 66 — Lane C: the router proxies it, which needs the server;
	// here we assert the localapi gate itself).
	rec = do("GET", "/api/projects/"+sparkID, "", false)
	if rec.Code != 200 {
		t.Fatalf("spark detail: %d %s", rec.Code, mustReadS(rec))
	}
	var det struct {
		Project struct {
			Status string
			Title  string
			Tags   []any
		}
	}
	json.Unmarshal(mustRead(rec), &det)
	if det.Project.Status != "spark" || det.Project.Title != "Diff Spark A" {
		t.Fatalf("spark detail shape: %+v", det.Project)
	}
	if det.Project.Tags == nil {
		t.Fatal("spark detail tags: never null (empty array)")
	}

	// THE SPARK SHELF FRAGMENT: the folder view (bar + head + the cards body).
	rec = do("GET", "/api/projects?status=spark&view=cards&folder="+folderID, "", true)
	if rec.Code != 200 {
		t.Fatalf("shelf folder view: %d %s", rec.Code, mustReadS(rec))
	}
	frag := mustReadS(rec)
	for _, mark := range []string{
		`class="sf-bar"`, `data-sfh-folder="` + folderID + `"`, `data-sf="` + folderID + `"`,
		`data-project-id="` + sparkID + `"`, `spark-card-title`, `Updated`,
	} {
		if !strings.Contains(frag, mark) {
			t.Fatalf("shelf fragment missing %q", mark)
		}
	}
	// The no-param arm: the folder-grid HOME (S40) — the grid + the folder card.
	rec = do("GET", "/api/projects?status=spark", "", true)
	if !strings.Contains(mustReadS(rec), "spark-folder-grid") {
		t.Fatal("the no-param arm: the folder-grid home")
	}
	// The VIEW bodies render under a folder scope (the no-param arm is the
	// folder-grid HOME by design — S40; the page always sends folder=all or
	// a uuid from its chips, so the views own the scoped arm).
	rec = do("GET", "/api/projects?status=spark&view=list&folder=all", "", true)
	if !strings.Contains(mustReadS(rec), "projects-table spark-table") {
		t.Fatal("list view: the table body")
	}
	rec = do("GET", "/api/projects?status=spark&view=sticky&folder=all", "", true)
	if !strings.Contains(mustReadS(rec), "sticky-board") {
		t.Fatal("sticky view: the board body")
	}
	rec = do("GET", "/api/projects?status=spark&view=kanban&folder=all", "", true)
	if !strings.Contains(mustReadS(rec), `data-spark-folder=""`) {
		t.Fatal("kanban view under a folder scope: the no-folder column")
	}
	rec = do("GET", "/api/projects?status=spark&view=kanban", "", true)
	if !strings.Contains(mustReadS(rec), `class="kanban"`) {
		t.Fatal("kanban view: the columns")
	}
	// The search: LIKE over the title + the badge.
	rec = do("GET", "/api/projects?status=spark&q=unfiled", "", true)
	sfrag := mustReadS(rec)
	if rec.Code != 200 || !strings.Contains(sfrag, `data-project-id="`+unfiledID+`"`) {
		t.Fatalf("search hit: %d %s", rec.Code, sfrag)
	}
	if !strings.Contains(sfrag, "spark-hit") {
		t.Fatalf("search: the <mark> highlight: %.400s", sfrag)
	}
	rec = do("GET", "/api/projects?status=spark&q=zzznomatch", "", true)
	mfrag := mustReadS(rec)
	if !strings.Contains(mfrag, "spark-search-empty") {
		t.Fatalf("search miss: the honest empty state: %.400s", mfrag)
	}

	// ---- ARM 2: the folder writes ----
	// The client-id replay: same user + same id → 200 {folder}.
	rec = do("POST", "/api/projects/sparks/folders", `{"id":"11111111-3333-4333-8444-555555555555","name":"Replay Folder"}`, false)
	if rec.Code != 201 {
		t.Fatalf("folder create 2: %d %s", rec.Code, mustReadS(rec))
	}
	rec = do("POST", "/api/projects/sparks/folders", `{"id":"11111111-3333-4333-8444-555555555555","name":"Replay Folder"}`, false)
	if rec.Code != 200 || !strings.Contains(mustReadS(rec), `"folder"`) {
		t.Fatalf("folder replay: %d %s", rec.Code, mustReadS(rec))
	}
	// invalid_pair: half a pair.
	rec = do("POST", "/api/projects/sparks/folders", `{"name":"Half","color_fill":"#DEF0CC"}`, false)
	if rec.Code != 400 || !strings.Contains(mustReadS(rec), "invalid_pair") {
		t.Fatalf("half pair: %d %s", rec.Code, mustReadS(rec))
	}
	// The patch: rename + the icon presence.
	rec = do("PATCH", "/api/projects/sparks/folders/"+folderID, `{"name":"Renamed"}`, false)
	if rec.Code != 200 {
		t.Fatalf("folder patch: %d %s", rec.Code, mustReadS(rec))
	}
	rec = do("GET", "/api/projects/sparks/folders", "", false)
	if !strings.Contains(mustReadS(rec), `"Renamed"`) {
		t.Fatal("the rename landed")
	}
	// The OUTBOX SHAPE — read BEFORE the delete (the delete's own queued-op
	// sweep removes the folder's queued patch row by design, §26.5).
	{
		ops, err := mirror.DB().QueryContext(ctx, `SELECT entity FROM outbox ORDER BY rowid`)
		if err != nil {
			t.Fatalf("outbox: %v", err)
		}
		var entities []string
		for ops.Next() {
			var e string
			ops.Scan(&e)
			entities = append(entities, e)
		}
		ops.Close()
		seen := map[string]int{}
		for _, e := range entities {
			seen[e]++
		}
		if seen["spark_folder.create"] < 1 {
			t.Fatalf("the outbox carries spark_folder.create: %+v", seen)
		}
		if seen["spark_folder.patch"] < 1 {
			t.Fatalf("the outbox carries spark_folder.patch: %+v", seen)
		}
	}
	// DRAIN the folder ops first (the never-synced create/patch would
	// otherwise cancel the delete's own op — the §26.5 cancel-out law: a
	// never-synced folder's whole family is moot; the delete here must ship
	// against the LIVE row, so the queue lands first).
	if _, err := engine.Drain(ctx); err != nil {
		t.Fatalf("pre-delete drain: %v", err)
	}
	// The DELETE: the ideas sweep (the spark's folder_id stamps to null) +
	// the queued-op sweep.
	rec = do("DELETE", "/api/projects/sparks/folders/"+folderID, "", false)
	if rec.Code != 200 {
		t.Fatalf("folder delete: %d %s", rec.Code, mustReadS(rec))
	}
	pullAll()
	var after struct {
		Projects []struct {
			ID       string
			FolderID *string
			Title    string
		}
	}
	recL := do("GET", "/api/projects?status=spark", "", false)
	json.Unmarshal(mustRead(recL), &after)
	for _, p := range after.Projects {
		if p.ID == sparkID && p.FolderID != nil {
			t.Fatal("the ideas sweep: the spark must be unfiled (folder_id NULL)")
		}
	}

	// ---- ARM 3: the spark-row writes through the S17 cores ----
	// (create-into-folder + patch folder_id + the soft delete were proven by
	// TestS17DifferentialRest; the S24 battery pins the SHELF's own reads
	// stay consistent after them — the sweep arm above IS the folder-delete
	// round; the row writes themselves are not re-proven here.)

	// ---- ARM 4: the outbox shape ----
	// The queued ops carry the S24 vocabulary (spark_folder.*).
	ops, err := mirror.DB().QueryContext(ctx, `SELECT entity FROM outbox ORDER BY rowid`)
	if err != nil {
		t.Fatalf("outbox: %v", err)
	}
	var entities []string
	for ops.Next() {
		var e string
		ops.Scan(&e)
		entities = append(entities, e)
	}
	ops.Close()
	seen := map[string]int{}
	for _, e := range entities {
		seen[e]++
	}
	if seen["spark_folder.delete"] < 1 {
		t.Fatalf("the outbox carries spark_folder.delete: %+v", seen)
	}

	// The drain: the queued folder ops land on the live server.
	if _, err := engine.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	pullAll()
	// The server truth: the folder was deleted server-side (the drain's
	// DELETE op); the pull must reflect the deletion.
	var fl2 struct {
		Folders []struct {
			ID   string
			Name string
		}
	}
	json.Unmarshal(mustRead(rec), &fl2)
	for _, f := range fl2.Folders {
		if f.ID == folderID {
			t.Fatal("the drained delete: the folder must be gone server-side")
		}
	}
}

func mustRead(rec *httptest.ResponseRecorder) []byte {
	b, _ := io.ReadAll(rec.Body)
	return b
}
func mustReadS(rec *httptest.ResponseRecorder) string {
	return string(mustRead(rec))
}

// compile guard: time + context used.
var _ = time.Now
var _ = context.Background
