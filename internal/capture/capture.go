// Package capture — the S27 capture window's model + page (spec §10.1 +
// §15A row S27): the small frameless always-on-top window with one text
// box; Enter saves, Shift+Enter newline, Esc cancels; focus lands in the
// box on open and RETURNS TO THE PREVIOUS APP on close (the spec's own
// wording — the native shell's law, window_windows.go).
//
// THE WRITE-THROUGH LAW (§10.1): the capture writes THROUGH THE LOCAL API
// — "an Idea = a project with status='spark' created with a client ID; a
// sticky note = a quick note with a client ID" — so it works offline and
// syncs later. The page therefore speaks the web's own quick-capture
// payloads EXACTLY, over the same wire the web pages use (RECON §25.7: a
// same-origin fetch inside the page — the loopback origin → the router →
// Lane B → the EXISTING cores): the Idea path rides S17's project-create
// family (POST /api/projects {id, title, description, status:'spark'} —
// the web quick-add's own shape, app.js:683), the sticky-note path rides
// S22's quick-notes core (POST /api/notes {id, kind, content} — the FAB
// modal's own shape, app.js:1293, with the list arm's title:” shape,
// app.js:2107). NEVER a second write path: the capture adds no handler,
// no core, no outbox verb of its own.
//
// THE PAGE'S HOME (decision, the S08 pages law): desktop-only bytes never
// touch frontend/dist (the checksummed island) — the capture page is a
// Go const, self-contained like the S08 pages (inline styles from the
// app's tokens, EN + FA together, logical CSS properties, no external
// request, no bridge call), served by the router at /__capture with the
// live lang/dir/theme stamping. The page lives HERE (the capture domain's
// own file); the router owns only the route.
package capture

import (
	"fmt"
	"net/url"
	"strings"
)

// Target is what a capture saves as.
type Target int

const (
	// TargetIdea saves a project row with status='spark' (the Ideas area).
	TargetIdea Target = iota
	// TargetSticky saves a quick note (note or checklist).
	TargetSticky
)

// String is the wire name (the URL's target parameter).
func (t Target) String() string {
	if t == TargetSticky {
		return "sticky"
	}
	return "idea"
}

// ParseTarget reads the URL's target parameter (default idea).
func ParseTarget(s string) Target {
	if strings.EqualFold(s, "sticky") || strings.EqualFold(s, "note") {
		return TargetSticky
	}
	return TargetIdea
}

// Kind is a sticky note's own shape (the web's quick-note modes).
type Kind int

const (
	// KindNote is a plain quick note.
	KindNote Kind = iota
	// KindList is a checklist (one item per line — the S22 core splits).
	KindList
)

// String is the wire name.
func (k Kind) String() string {
	if k == KindList {
		return "list"
	}
	return "note"
}

// ParseKind reads the URL's kind parameter (default note).
func ParseKind(s string) Kind {
	if strings.EqualFold(s, "list") || strings.EqualFold(s, "checklist") {
		return KindList
	}
	return KindNote
}

// PagePath is the router's capture route.
const PagePath = "/__capture"

// PageURL builds the capture page URL for a target (and the sticky kind).
func PageURL(t Target, k Kind) string {
	q := url.Values{}
	if t == TargetSticky {
		q.Set("target", "sticky")
		if k == KindList {
			q.Set("kind", "list")
		}
	}
	if len(q) == 0 {
		return PagePath
	}
	return PagePath + "?" + q.Encode()
}

// State is the window's one-key-toggle state: the Tab key cycles the three
// capture surfaces (Idea → Sticky:note → Sticky:checklist → Idea). The
// chips render every state and are clickable for direct selection (§10.1's
// "a one-key toggle switches the target between Idea and Sticky note" and
// Ctrl+Alt+N's "(note/checklist toggle)" — one key covers both laws).
type State struct {
	Target Target
	Kind   Kind
}

// Cycle is the Tab law: idea → sticky-note → sticky-checklist → idea.
func (s State) Cycle() State {
	switch {
	case s.Target == TargetIdea:
		return State{Target: TargetSticky, Kind: KindNote}
	case s.Target == TargetSticky && s.Kind == KindNote:
		return State{Target: TargetSticky, Kind: KindList}
	default:
		return State{Target: TargetIdea, Kind: KindNote}
	}
}

// ParseState reads the page URL's state parameters.
func ParseState(target, kind string) State {
	return State{Target: ParseTarget(target), Kind: ParseKind(kind)}
}

// SplitBody maps the capture box's text onto the IDEA create payload's
// fields — the web quick-add's own mapping: the first line is the title
// (required by the zod grammar), the remaining lines the description.
// Leading/trailing whitespace is trimmed first, so a leading blank line
// can never eat the title.
func SplitBody(text string) (title, description string) {
	text = strings.Trim(text, " \t\r\n")
	if text == "" {
		return "", ""
	}
	title = text
	description = ""
	if i := strings.IndexAny(text, "\r\n"); i >= 0 {
		title = strings.TrimSpace(text[:i])
		description = strings.TrimSpace(text[i+1:])
		if title == "" {
			title = description
			description = ""
		}
	}
	return title, description
}

// ---------------------------------------------------------- the window seam

// Prefs supplies the live stamping inputs (the router shares the app's
// one PrefsFn: theme + language, live at every serve).
type Prefs func() (theme, lang string)

// Size is the window's remembered size — the spec's "remembers nothing
// but its size": position and content are never persisted; the size alone
// rides the store's meta table (the tray preference's own home).
type Size struct{ W, H int }

// SizeKey is the mirror meta key for the remembered size.
const SizeKey = "capture_size"

// DefaultSize is the first-boot window size.
const DefaultWidth = 560
const DefaultHeight = 240

// DefaultSize returns the first-boot window size.
func DefaultSize() Size { return Size{W: DefaultWidth, H: DefaultHeight} }

// MinSize's clamp floor (the window's own grammar).
const minWidth = 360
const minHeight = 160

// ClampSize applies the minimum (a restored or hand-saved size below the
// clamp springs back).
func ClampSize(s Size) Size {
	if s.W < minWidth {
		s.W = minWidth
	}
	if s.H < minHeight {
		s.H = minHeight
	}
	return s
}

// ParseSizeMeta decodes the meta value ("WxH", the canonical written
// form); a malformed or empty value answers the default.
func ParseSizeMeta(v string, ok bool) Size {
	if !ok {
		return DefaultSize()
	}
	var w, h int
	if _, err := fmt.Sscanf(v, "%dx%d", &w, &h); err != nil || w <= 0 || h <= 0 {
		return DefaultSize()
	}
	return ClampSize(Size{W: w, H: h})
}

// SizeMeta encodes the canonical written form.
func SizeMeta(s Size) string {
	return fmt.Sprintf("%dx%d", ClampSize(s).W, ClampSize(s).H)
}

// CloseMessage is the page→shell close word (the WebView2 postMessage
// seam — the native window's only page-facing contract; the same wire
// wails' own bridge rides, but carrying only this one word, never the
// wails runtime itself).
const CloseMessage = "capture:close"

// Shell is the native capture window seam: Open shows the window on a
// target from any goroutine (the hotkey handler); Stop ends the window
// thread (the app shutdown path). The Windows build returns the real
// native shell; every other build returns nil (the desktop app is
// Windows-only — the Linux builds are the test ladder).
type Shell interface {
	// Run creates the hidden window + its WebView2 and pumps the message
	// loop until Stop (call in a goroutine).
	Run() error
	Open(t Target, k Kind)
	Stop()
}
