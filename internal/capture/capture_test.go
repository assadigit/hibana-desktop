package capture

// capture_test.go — the S27 capture model + page tests (spec §15A row
// S27's "unit tests green: … the capture window logic"). The pure layer:
// the target/kind parsing, the one-key cycle law, the idea-body split, the
// size memory (the only thing the window remembers), and the PAGE
// CONTRACT — the EN/FA stamping, the RTL flip, the theme law, the wire
// payloads' shapes (the web's own quick-capture payloads verbatim), and
// the keyboard contract the native window and the probe both ride.
import (
	"strings"
	"testing"
)

func TestTargetRoundTrips(t *testing.T) {
	if got := ParseTarget(""); got != TargetIdea {
		t.Fatalf("ParseTarget('') = %v, want idea", got)
	}
	if got := ParseTarget("sticky"); got != TargetSticky {
		t.Fatalf("ParseTarget(sticky) = %v", got)
	}
	if got := ParseTarget("NOTE"); got != TargetSticky { // the lenient alias
		t.Fatalf("ParseTarget(NOTE) = %v, want sticky", got)
	}
	if got := ParseTarget("idea"); got != TargetIdea {
		t.Fatalf("ParseTarget(idea) = %v", got)
	}
	if got := ParseTarget("nonsense"); got != TargetIdea {
		t.Fatalf("ParseTarget(nonsense) = %v, want the idea default", got)
	}
	if got := ParseKind("list"); got != KindList {
		t.Fatalf("ParseKind(list) = %v", got)
	}
	if got := ParseKind("checklist"); got != KindList { // the human alias
		t.Fatalf("ParseKind(checklist) = %v", got)
	}
	if got := ParseKind(""); got != KindNote {
		t.Fatalf("ParseKind('') = %v, want note", got)
	}
}

func TestPageURLContract(t *testing.T) {
	cases := map[string]struct {
		t Target
		k Kind
		u string
	}{
		"idea default":   {TargetIdea, KindNote, "/__capture"},
		"sticky note":    {TargetSticky, KindNote, "/__capture?target=sticky"},
		"sticky list":    {TargetSticky, KindList, "/__capture?kind=list&target=sticky"},
		"idea with kind": {TargetIdea, KindList, "/__capture"}, // the kind is sticky-only
	}
	for name, c := range cases {
		if got := PageURL(c.t, c.k); got != c.u {
			t.Fatalf("%s: PageURL = %q, want %q", name, got, c.u)
		}
	}
	// The URL's own parse round-trip (the state the page reads back).
	st := ParseState("sticky", "list")
	if st.Target != TargetSticky || st.Kind != KindList {
		t.Fatalf("ParseState(sticky,list) = %+v", st)
	}
	st = ParseState("", "")
	if st.Target != TargetIdea || st.Kind != KindNote {
		t.Fatalf("ParseState('','') = %+v, want the boot default", st)
	}
}

func TestCycleLaw(t *testing.T) {
	// The one-key toggle: idea → sticky note → sticky checklist → idea.
	s := State{Target: TargetIdea, Kind: KindNote}
	seen := []State{s}
	for i := 0; i < 3; i++ {
		s = s.Cycle()
		seen = append(seen, s)
	}
	want := []State{
		{TargetIdea, KindNote},
		{TargetSticky, KindNote},
		{TargetSticky, KindList},
		{TargetIdea, KindNote},
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("cycle step %d = %+v, want %+v", i, seen[i], want[i])
		}
	}
}

func TestSplitBodyIdeaMapping(t *testing.T) {
	// The web quick-add's own mapping: first line = title, rest = description.
	title, desc := SplitBody("My idea\nthe details\nmore")
	if title != "My idea" || desc != "the details\nmore" {
		t.Fatalf("SplitBody = (%q, %q)", title, desc)
	}
	title, desc = SplitBody("Just a title")
	if title != "Just a title" || desc != "" {
		t.Fatalf("SplitBody single = (%q, %q)", title, desc)
	}
	// Leading blank lines can never eat the title.
	title, _ = SplitBody("\n\n  \nIdea title\nrest")
	if title != "Idea title" {
		t.Fatalf("leading-blank title = %q", title)
	}
	if title, desc = SplitBody("   \n\t"); title != "" || desc != "" {
		t.Fatalf("blank body = (%q, %q), want empty", title, desc)
	}
}

func TestSizeMemory(t *testing.T) {
	// Remembers nothing but its size: the meta round-trip + the clamp law.
	s := Size{W: 720, H: 400}
	if got := ParseSizeMeta(SizeMeta(s), true); got != s {
		t.Fatalf("size round-trip = %+v, want %+v", got, s)
	}
	if got := ParseSizeMeta("", false); got != DefaultSize() {
		t.Fatalf("absent size = %+v, want the default", got)
	}
	if got := ParseSizeMeta("garbage", true); got != DefaultSize() {
		t.Fatalf("garbage size = %+v, want the default", got)
	}
	clamped := ClampSize(Size{W: 100, H: 10})
	if clamped.W != 360 || clamped.H != 160 {
		t.Fatalf("clamp = %+v, want the minimum", clamped)
	}
	if SizeMeta(Size{W: 1, H: 1}) == "1x1" {
		t.Fatal("the meta write must carry the clamped size")
	}
}

// ---------------------------------------------------------------- the page

func TestPageHTMLStamps(t *testing.T) {
	en := PageHTML("en", "claude-dark")
	if !strings.Contains(en, `<html lang="en" dir="ltr" data-theme="claude-dark">`) {
		t.Fatal("the EN/LTR/dark stamp is missing")
	}
	fa := PageHTML("fa", "light")
	if !strings.Contains(fa, `<html lang="fa" dir="rtl" data-theme="light">`) {
		t.Fatal("the FA/RTL/light stamp is missing")
	}
	sys := PageHTML("en", "system")
	if !strings.Contains(sys, `data-theme="system"`) {
		t.Fatal("the system stamp is missing")
	}
	// The close word carries the Go constant (the native seam's contract).
	if !strings.Contains(en, "'"+CloseMessage+"'") {
		t.Fatal("the page's close word is not the CloseMessage constant")
	}
}

func TestPageCarriesBothLanguagesAndLaws(t *testing.T) {
	en := PageHTML("en", "claude-dark")
	for _, want := range []string{
		"idea: 'Idea'", "sticky: 'Sticky note'", "note: 'Note'", "checklist: 'Checklist'",
		"phIdea: 'Write your idea", "saved: 'Saved ✓", "signin: 'Sign in to Hibana",
		`id="box" dir="auto" autofocus spellcheck="false"`,
		"e.key === 'Enter' && !e.shiftKey", // Enter saves
		"e.key === 'Escape'",               // Esc cancels
		"e.key === 'Tab'",                  // the one-key toggle
		"/api/projects",                    // the idea write path
		"/api/notes",                       // the sticky write path
		"status: 'spark'",                  // the spark status law
		"kind: 'list', title: ''",          // the web's list payload verbatim
		"crypto.randomUUID",                // the client ID (the write-through law)
	} {
		if !strings.Contains(en, want) {
			t.Fatalf("the page is missing %q", want)
		}
	}
	// The FA dictionary ships together (the i18n law: EN + FA, always).
	for _, want := range []string{"ایده", "یادداشت چسبان", "چک‌لیست", "ذخیره شد"} {
		if !strings.Contains(en, want) {
			t.Fatalf("the page is missing the FA string %q", want)
		}
	}
	// The ZWNJ itself rides the checklist word (Persian input's own law).
	if !strings.Contains(en, "چک\u200cلیست") {
		t.Fatal("the FA checklist word lost its ZWNJ")
	}
}

func TestPageThemeLaws(t *testing.T) {
	page := PageHTML("en", "system")
	// The three theme arms: light roots, the dark override, and the system
	// media query (no JS resolution — no flash).
	if !strings.Contains(page, `html[data-theme="claude-dark"]`) {
		t.Fatal("the dark palette arm is missing")
	}
	if !strings.Contains(page, "@media (prefers-color-scheme: dark)") {
		t.Fatal("the system media query arm is missing")
	}
	// Logical properties only — no physical left/right in the styles.
	for _, banned := range []string{"padding-left", "padding-right", "margin-left", "margin-right", "text-align: left", "text-align: right"} {
		if strings.Contains(page, banned) {
			t.Fatalf("the page carries a physical property %q (the RTL law)", banned)
		}
	}
}
