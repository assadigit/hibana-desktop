package loopback

// s10_test.go — THE S10 ONLINE-PAGE PROBE HARNESS (spec §15A S10 + §14.4):
// the whole F1 stack (the real loopback server + the shared router + the
// bridge, the S09 Save/OpenURL seams wired to harness sinks) driven against
// the LOCAL REAL WEB APP (scripts/localnode — the S03 harness boots the real
// hibana-source on Node with a temp SQLite + the seeded fixture user), with
// scripts/probe-online.mjs (Playwright Chromium) as the browser side.
//
// WHAT RUNS HERE (the Linux half of the S10 exit checks):
//   - every online row of Section 7: loads through the loopback, shows the
//     offline banner/offline page when the upstream is killed, performs its
//     primary action;
//   - every included Settings section + the hidden D6 surfaces + the Save-as
//     export family on the real buttons;
//   - the §14.6 security list re-run on real pages (blocklist incl. the
//     encoded variant, the token gate from a browser context, the /__extopen
//     refusals, the interceptor's scope edges);
//   - the LIVE sign-in card round-trips (the unauthenticated boot-guard
//     bounce and the mid-session 401 — the sessions rows deleted on demand).
//
// THE CONTROL ROUTE (test-only, served on its own 127.0.0.1 listener): the
// probe POSTs /kill and /revive to drive the upstream's death and return —
// the offline-banner and offline-page checks need the kill MID-BROWSER
// SESSION, so the harness owns the localnode child and exposes exactly that.
//
// OPT-IN: the battery boots Node + hibana-source + Chromium and takes
// minutes — it is skipped unless HIBANA_S10_PROBE=1 (the desktop.yml probe
// lane sets it; `go test ./...` everywhere else stays fast). HIBANA_S10_SRC
// names the hibana-source checkout (default: a sibling of this repo);
// HIBANA_S10_NODE overrides the node binary; PLAYWRIGHT_BROWSERS_PATH is
// passed through to the browser.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/gateway"
	"hibana/desktop/internal/router"
	"hibana/desktop/internal/ui"
)

// s10LocalnodeState mirrors scripts/localnode's --state-file JSON.
type s10LocalnodeState struct {
	Base     string `json:"base"`
	Port     int    `json:"port"`
	DbPath   string `json:"dbPath"`
	ShotsDir string `json:"shotsDir"`
	User     string `json:"user"`
	Password string `json:"password"`
	Cookie   string `json:"cookie"`
	Ids      struct {
		KanbanProjectID string `json:"kanbanProjectId"`
	} `json:"ids"`
}

// s10Upstream owns the localnode `up` child (boot, kill, revive on the same
// DB dir — the fixture user insert is idempotent since S10).
type s10Upstream struct {
	t         *testing.T
	src       string
	repoRoot  string
	dir       string
	stateFile string
	port      int

	mu      sync.Mutex
	cmd     *exec.Cmd
	running bool
}

func (u *s10Upstream) boot(seed bool) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.running {
		return fmt.Errorf("localnode already running")
	}
	args := []string{
		"scripts/localnode/localnode.mjs", "up",
		"--src", u.src,
		"--port", strconv.Itoa(u.port),
		"--dir", u.dir,
		"--keep",
		"--state-file", u.stateFile,
	}
	if !seed {
		args = append(args, "--no-seed")
	}
	cmd := exec.Command(s10Node(), args...)
	cmd.Dir = u.repoRoot // the CLI's relative path scripts/localnode/localnode.mjs
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return err
	}
	u.cmd = cmd
	u.running = true
	// The exit watcher: flips `running` off the moment the CLI (or its tsx
	// child tree) dies, so waitHealthy fails fast instead of polling a ghost.
	go func() {
		_ = cmd.Wait()
		u.mu.Lock()
		u.running = false
		u.mu.Unlock()
	}()
	return nil
}

// waitForStateFile polls for the CLI's READY contract (the state file is
// written after the fixture user + the four-area seeding complete — the
// /api/health endpoint answers EARLIER, while migrations alone are done, so
// health is not the first-boot gate).
func (u *s10Upstream) waitForStateFile(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(u.stateFile); err == nil {
			return nil
		}
		if !u.isRunning() {
			return fmt.Errorf("localnode exited during boot")
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("localnode state file never appeared within %s", timeout)
}

// waitHealthy polls the upstream's own /api/health (the revive + end-of-run
// gate — the DB is already seeded by then).
func (u *s10Upstream) waitHealthy(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	base := "http://127.0.0.1:" + strconv.Itoa(u.port)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if !u.isRunning() {
			return fmt.Errorf("localnode exited")
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("localnode /api/health never answered within %s", timeout)
}

// kill terminates the `up` CLI with SIGTERM (its handler kills the tsx
// server child cleanly) and waits for the PORT to be gone — a SIGKILL here
// would orphan the server child and the next boot would EADDRINUSE the port.
// The exit watcher (boot) reaps the process.
func (u *s10Upstream) kill() {
	u.mu.Lock()
	cmd := u.cmd
	u.running = false
	u.mu.Unlock()
	if cmd == nil {
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
	// The port-free belt: the server child exits a beat behind the CLI.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(u.port)), 200*time.Millisecond)
		if err != nil {
			return // nothing listening — the port is free
		}
		_ = c.Close()
		time.Sleep(200 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
}

func (u *s10Upstream) isRunning() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.running
}

func s10Node() string {
	if n := os.Getenv("HIBANA_S10_NODE"); n != "" {
		return n
	}
	return "node"
}

// s10SaveSink is the S09 Save seam's harness half: every intercepted
// attachment lands as a file plus a manifest entry (filename, bytes, sha256,
// contentType) the probe reads back — the byte-exact composition check.
type s10SaveSink struct {
	dir string
	mu  sync.Mutex
	n   int
}

func (s *s10SaveSink) save(_ context.Context, filename, contentType string, body io.Reader) bool {
	name := filepath.Base(filename) // path-sanitized: never leaves the sink dir
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "hibana-download"
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(data)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(filepath.Join(s.dir, name), data, 0o644); err != nil {
		return false
	}
	entry, _ := json.Marshal(map[string]any{
		"filename":    name,
		"bytes":       len(data),
		"sha256":      hex.EncodeToString(sum[:]),
		"contentType": contentType,
	})
	f, err := os.OpenFile(filepath.Join(s.dir, "manifest.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false
	}
	defer f.Close()
	_, _ = f.Write(append(entry, '\n'))
	s.n++
	return true
}

// TestS10OnlineProbes is the S10 battery's harness. See the file header.
func TestS10OnlineProbes(t *testing.T) {
	if os.Getenv("HIBANA_S10_PROBE") != "1" {
		t.Skip("the S10 online-page probes: opt-in (boots localnode + Playwright Chromium; the desktop.yml probe lane sets HIBANA_S10_PROBE=1)")
	}

	// --- the localnode upstream (the real web app) --------------------------
	src := os.Getenv("HIBANA_S10_SRC")
	if src == "" {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		src = filepath.Join(filepath.Dir(root), "hibana-source")
	}
	if _, err := os.Stat(filepath.Join(src, "src", "server.ts")); err != nil {
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_S10_SRC): %v", src, err)
	}

	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-online.mjs")
	if _, err := os.Stat(probeScript); err != nil {
		t.Fatalf("probe script missing: %v", err)
	}

	// A free port for localnode (the api client's base URL is fixed once wired).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	upPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	workDir := t.TempDir()
	stateFile := filepath.Join(workDir, "localnode-state.json")
	saveDir := filepath.Join(workDir, "save-sink")
	extopenSink := filepath.Join(workDir, "extopen.log")
	outDir := os.Getenv("HIBANA_S10_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-online")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	up := &s10Upstream{t: t, src: src, repoRoot: repoRoot, dir: filepath.Join(workDir, "localnode"), stateFile: stateFile, port: upPort}
	if err := up.boot(true); err != nil {
		t.Fatalf("localnode boot: %v", err)
	}
	t.Cleanup(up.kill)
	if err := up.waitForStateFile(180 * time.Second); err != nil {
		t.Fatalf("localnode first boot: %v", err)
	}

	// The state (base/dbPath/ids/credentials) — read once, before any revive
	// can rewrite the file.
	stateRaw, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatalf("localnode state file: %v", err)
	}
	var lnState s10LocalnodeState
	if err := json.Unmarshal(stateRaw, &lnState); err != nil {
		t.Fatalf("localnode state json: %v", err)
	}

	// --- the F1 stack: client + bridge + router + the real loopback ----------
	client, err := api.New(lnState.Base)
	if err != nil {
		t.Fatal(err)
	}
	bridge := ui.New(client, "s10-probe", "s10-test-ref")
	bridge.SetSessionStore(&auth.MemStore{})
	bridge.SetAuthed(nil, false) // unauthenticated: the probe drives the live card round-trip first

	lb, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lb.Close() })

	sink := &s10SaveSink{dir: saveDir}
	var sinkMu sync.Mutex
	openURL := func(_ context.Context, rawURL string) error {
		sinkMu.Lock()
		defer sinkMu.Unlock()
		f, ferr := os.OpenFile(extopenSink, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if ferr != nil {
			return ferr
		}
		defer f.Close()
		_, _ = f.WriteString(rawURL + "\n")
		return nil
	}

	rt, err := router.New(router.Options{
		Client:   client,
		Loopback: mustURL(t, lb.BaseURL()),
		Prefs:    func() (string, string) { return "claude-dark", "en" },
		Login: func(ctx context.Context, login, password string) (bool, string) {
			res, lerr := bridge.Login(login, password)
			if lerr != nil {
				return false, lerr.Error()
			}
			return res.OK, res.Message
		},
		Save:    gateway.SaveFunc(sink.save),
		OpenURL: router.OpenURLFunc(openURL),
	})
	if err != nil {
		t.Fatal(err)
	}

	root, err := filepath.Abs(filepath.Join(repoRoot, "frontend", "dist"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "index.html")); err != nil {
		t.Fatalf("island not found at %s: %v", root, err)
	}
	lb.Mount(os.DirFS(root), rt)
	if err := lb.Start(); err != nil {
		t.Fatal(err)
	}

	// --- the control route (test-only): the probe's kill/revive handle -------
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/kill":
			up.kill()
			w.Write([]byte("killed"))
		case "/revive":
			if up.isRunning() {
				http.Error(w, "already running", http.StatusConflict)
				return
			}
			if err := up.boot(false); err != nil { // same dir + port, no reseed
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			go func() { // the readiness gate, off the handler's path
				_ = up.waitHealthy(120 * time.Second)
			}()
			w.Write([]byte("reviving"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ctl.Close)

	// --- the probe invocation -------------------------------------------------
	probeBase := lb.BaseURL()
	if _, err := url.Parse(probeBase); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(s10Node(), probeScript)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"HIBANA_PROBE_BASE="+probeBase,
		"HIBANA_PROBE_SRC="+src,
		"HIBANA_PROBE_STATE_FILE="+stateFile,
		"HIBANA_PROBE_SAVE_DIR="+saveDir,
		"HIBANA_PROBE_EXTOPEN_SINK="+extopenSink,
		"HIBANA_PROBE_CONTROL="+ctl.URL,
		"HIBANA_PROBE_OUT="+outDir,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("s10 probe: node %s (base %s, upstream %s, src %s)", probeScript, probeBase, lnState.Base, src)

	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("probe start: %v", err)
	}
	go func() { done <- cmd.Wait() }()

	deadline := time.NewTimer(14 * time.Minute)
	defer deadline.Stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the S10 online-page probes FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the S10 online-page probes timed out after 14 minutes")
	}

	// The upstream must be back up (the probe revives for the dead-session
	// stage; leaving it dead would poison later suites on a shared lane).
	if !up.isRunning() {
		t.Fatal("the probe ended with the upstream down (the revive step never ran)")
	}
	if err := up.waitHealthy(60 * time.Second); err != nil {
		t.Fatalf("the upstream is not healthy at the end of the run: %v", err)
	}
	t.Logf("s10 probe: ALL GREEN (results: %s)", filepath.Join(outDir, "results.json"))
}

// TestS10SignInCardHonorsNext pins the S10 card fix the live probe exposed:
// when the card is reached through the web's own /login.html?next=<path>
// bounce (the boot guard's client-side 401 redirect — the primary unauth
// flow on the real pages), a successful sign-in must restore THAT page, not
// reload the card at /login.html forever. The card's JS must honor ?next
// with the same-app path guard (leading '/', never protocol-relative — the
// open-redirect guard).
func TestS10SignInCardHonorsNext(t *testing.T) {
	up := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head></head><body>x</body></html>"))
	}
	lb, _ := newF1S09(t, up, nil, nil)

	resp, err := http.Get("http://" + lb.Addr() + "/" + lb.Token() + "/__signin")
	if err != nil {
		t.Fatal(err)
	}
	card, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	c := string(card)
	if !strings.Contains(c, "next=([^&]+)") {
		t.Fatal("the sign-in card does not read ?next (the boot-guard bounce flow strands the user on the card after a successful login)")
	}
	if !strings.Contains(c, `next.indexOf('//')!==0`) || !strings.Contains(c, `next.charAt(0)==='/'`) {
		t.Fatal("the sign-in card's ?next handling lacks the same-app path guard (the open-redirect rule)")
	}
	if !strings.Contains(c, "location.replace(next)") {
		t.Fatal("the sign-in card does not restore the ?next page on success")
	}
}
