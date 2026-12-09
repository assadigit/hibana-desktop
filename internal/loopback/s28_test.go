package loopback

// s28_test.go — THE S28 SETTINGS-SHEET PROBE HARNESS (spec §15A row S28's
// exit check "probes and end-to-end green": the Hotkeys section's probe —
// probe-settings' own extension). The probe is SELF-CONTAINED (its own mock
// server serves the island bytes + the bridge mocks at the exact Wails
// boundary — no localnode, no fault proxy), so this harness is the thinnest
// in the family: gate on the env var, resolve the hibana-source checkout
// (Playwright's home — the same SYNC_REF clone the lane already makes),
// run the script, and read the results artifact back as the belt verdict.
//
// OPT-IN: boots Chromium and takes a minute — skipped unless
// HIBANA_S28_PROBE=1 (the desktop.yml probe lane sets it). HIBANA_S28_SRC
// names the hibana-source checkout (falls back to the sibling clone);
// HIBANA_S28_OUT names the artifacts dir.
import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestS28SettingsProbe(t *testing.T) {
	if os.Getenv("HIBANA_S28_PROBE") != "1" {
		t.Skip("the S28 settings-sheet probe: opt-in (boots Playwright Chromium; the desktop.yml probe lane sets HIBANA_S28_PROBE=1)")
	}
	src := os.Getenv("HIBANA_S28_SRC")
	if src == "" {
		if s := os.Getenv("HIBANA_S10_SRC"); s != "" {
			src = s
		}
	}
	if src == "" {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		src = filepath.Join(filepath.Dir(root), "hibana-source")
	}
	if _, err := os.Stat(filepath.Join(src, "package.json")); err != nil {
		t.Fatalf("no hibana-source checkout at %s (set HIBANA_S28_SRC — the lane clones it at SYNC_REF): %v", src, err)
	}
	if _, err := os.Stat(filepath.Join(src, "node_modules", "playwright")); err != nil {
		t.Fatalf("no playwright under %s (the lane runs bun install --frozen-lockfile first): %v", src, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probeScript := filepath.Join(repoRoot, "scripts", "probe-settings.mjs")
	if _, err := os.Stat(probeScript); err != nil {
		t.Fatalf("probe script missing: %v", err)
	}
	outDir := os.Getenv("HIBANA_S28_OUT")
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "probe-settings")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// --- the probe invocation (self-contained: --src names Playwright's
	// home, --out the artifacts dir; the exit code is the verdict) ---------
	cmd := exec.Command(s10Node(), probeScript, "--src", src, "--out", outDir)
	cmd.Dir = repoRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	t.Logf("s28 settings probe: node %s (src %s, out %s)", probeScript, src, outDir)

	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("probe start: %v", err)
	}
	go func() { done <- cmd.Wait() }()

	deadline := time.NewTimer(10 * time.Minute)
	defer deadline.Stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the S28 settings-sheet probe FAILED — see the probe's check list above (exit: %v); results: %s", err, filepath.Join(outDir, "results.json"))
		}
	case <-deadline.C:
		_ = cmd.Process.Kill()
		t.Fatal("the S28 settings-sheet probe timed out after 10 minutes")
	}

	// THE BELT: the results artifact carries the counts the lane's evidence
	// names (the probe's exit code is the primary verdict; the artifact is
	// the durable record — the family's law).
	raw, err := os.ReadFile(filepath.Join(outDir, "results.json"))
	if err != nil {
		t.Fatalf("the probe passed but wrote no results.json: %v", err)
	}
	var res struct {
		Pass int `json:"pass"`
		Fail int `json:"fail"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("results.json unreadable: %v", err)
	}
	if res.Fail != 0 || res.Pass < 121 {
		t.Fatalf("results.json = pass %d / fail %d — want the full suite green (>= 121 checks: the 121 existing + the S28 hotkeys arms)", res.Pass, res.Fail)
	}
	t.Logf("s28 settings probe: ALL GREEN (%d checks, results: %s)", res.Pass, filepath.Join(outDir, "results.json"))
}
