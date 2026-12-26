package localapi

// iconbody_s08b_test.go — the S08b round's own parity arm (the owner's first test
// pass, 2026-12-27): the iconBody switch must mirror lib/html.ts's icon set —
//
//   1. THE ROUND'S OWN FIX, byte-pinned: the 'bug' body carries the web's exact
//      path pair (the owner's screenshot — the dashboard carousel's bug bubble
//      rendered a lone "1" hanging off-center because the EMPTY svg still ate
//      its 0.9em of flex space; with the body present the glyph + count sit
//      centered exactly like the web's measured geometry).
//   2. THE CLASS LAW: every icon name a Go renderer calls (swept live from the
//      package's own source — icon("…") + iconCls("…"…) call sites) must answer
//      a NON-EMPTY body — no name may ever silently render an invisible box
//      again. The default branch mirrors the web's own circle fallback, so
//      even an unswept future name renders something visible.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestIconBodyS08bBugGlyph(t *testing.T) {
	got := iconBody("bug")
	// the web's own body (src/lib/html.ts:109), byte-verbatim.
	want := `<path d="M8 7a4 4 0 1 1 8 0v6a4 4 0 0 1-8 0V7Z"/><path d="M8 10H4.5M8 14H4.5M8 18H4.5M16 10h3.5M16 14h3.5M16 18h3.5M12 7v12"/>`
	if got != want {
		t.Fatalf("iconBody(\"bug\") mismatch:\n got: %s\nwant: %s", got, want)
	}
	// the full svg shape the bubble emits: the icon() wrapper + the body.
	svg := icon("bug")
	if !strings.HasPrefix(svg, `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">`) || !strings.HasSuffix(svg, want+"</svg>") {
		t.Fatalf("icon(\"bug\") = %q (want the wrapper + the web's body verbatim)", svg)
	}
}

func TestIconBodyS08bDefaultMirrorsWeb(t *testing.T) {
	// html.ts's own default — the circle fallback, never an invisible box.
	if got := iconBody("definitely-not-a-real-name"); got != `<circle cx="12" cy="12" r="8.2"/>` {
		t.Fatalf("iconBody default = %q (want the web's circle fallback)", got)
	}
}

func TestIconBodyS08bEveryCalledNameRenders(t *testing.T) {
	// Sweep the package's own source for every icon()/iconCls() call site and
	// assert each name answers a real glyph — the class law that the owner's
	// screenshot closed (no name may render an EMPTY svg again).
	callRe := regexp.MustCompile(`icon(?:Cls)?\("([a-z-]+)"`)
	srcFiles, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	names := map[string]bool{}
	for _, f := range srcFiles {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		// only call sites — skip the switch's own `case "…":` lines.
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, "case \"") {
				continue
			}
			for _, m := range callRe.FindAllStringSubmatch(line, -1) {
				names[m[1]] = true
			}
		}
	}
	if len(names) == 0 {
		t.Fatalf("the sweep found no icon call sites — the regex drifted")
	}
	for name := range names {
		body := iconBody(name)
		if body == "" {
			t.Fatalf("iconBody(%q) is EMPTY — a Go renderer calls it and would render an invisible box", name)
		}
		if !strings.Contains(body, "<path") && !strings.Contains(body, "<circle") && !strings.Contains(body, "<rect") {
			t.Fatalf("iconBody(%q) = %q — not a glyph body", name, body)
		}
	}
}
