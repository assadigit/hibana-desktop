package store

// vaulttext.go — the JS text-class helpers the vault write cores share with
// the localapi read ports (ONE definition, the store side; localapi aliases
// it): Go's \s and strings.TrimSpace are ASCII/Unicode-IsSpace, and the
// server's trims/caps/normalizers are JS semantics — the ports must match
// the server on every character class and every UTF-16-unit cap.

import (
	"regexp"
	"strings"
	"unicode/utf16"
)

// JsWsClass is JS's \s class (ES WhiteSpace + LineTerminator) as an RE2
// character-class body — exported for the localapi excerpt regex builds.
const JsWsClass = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// jsWhitespaceCutset is the same class as a Go cutset (strings.Trim).
const jsWhitespaceCutset = "\t\n\v\f\r " +
	"\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a" +
	"\u2028\u2029\u202f\u205f\u3000\ufeff"

// JSTrimSpace is String.prototype.trim(): both ends, the JS class only.
func JSTrimSpace(s string) string { return strings.Trim(s, jsWhitespaceCutset) }

// JSTrimEnd is String.prototype.trimEnd().
func JSTrimEnd(s string) string { return strings.TrimRight(s, jsWhitespaceCutset) }

// JSUtf16Len is JS s.length: the UTF-16 code-unit count (zod's .max(n)
// boundary — an astral emoji counts 2, a Persian letter 1).
func JSUtf16Len(s string) int {
	n := 0
	for _, r := range s {
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1
		}
		n += w
	}
	return n
}

// JSRunesCap is JS slice(0, n) on a UTF-16 string: BMP characters count one
// per rune; astral pairs count two (the vault's caps are UTF-16 units —
// NOTE_TITLE_LIMIT 300 / NOTE_BODY_LIMIT 200000 / the excerpt's 160 / the
// quick-notes import's title 80).
func JSRunesCap(s string, n int) string {
	if n < 0 {
		return ""
	}
	units := 0
	for i, r := range s {
		w := utf16.RuneLen(r)
		if w < 0 {
			w = 1 // an unpaired surrogate — JS counts its lone unit
		}
		if units+w > n {
			return s[:i]
		}
		units += w
	}
	return s
}

// jsTagLimit is TAG_LIMIT (helpers.ts:19).
const jsTagLimit = 24

// VaultNormalizeTags is normalizeTags (vault helpers.ts:85): trim, drop
// empties + case-insensitive duplicates, cap the count, re-join ", ".
func VaultNormalizeTags(raw string) string {
	seen := map[string]bool{}
	var out []string
	for _, t := range strings.Split(raw, ",") {
		tag := strings.TrimPrefix(JSTrimSpace(t), "#")
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, tag)
		if len(out) >= jsTagLimit {
			break
		}
	}
	return strings.Join(out, ", ")
}

// VaultSanitizeIcon is sanitizeIcon (vault helpers.ts:57): one emoji cluster,
// no control chars, the invisible-noise twins stripped (ZWJ kept — it is
// structural for family/sequence emojis); pasted prose answers NULL (the
// route stores no icon, never a broken string).
func VaultSanitizeIcon(raw *string) *string {
	if raw == nil {
		return nil
	}
	var b strings.Builder
	for _, r := range *raw {
		if r <= 0x1f || r == 0x7f {
			continue // control chars (newlines included)
		}
		switch r {
		case 0x200b, 0x200c, 0x200e, 0x200f, 0x2028, 0x2029, 0xfeff:
			continue // ZWSP/ZWNJ/LRM/RLM/LS/PS/BOM — the invisible-noise twins
		}
		b.WriteRune(r)
	}
	s := JSTrimSpace(b.String())
	if s == "" {
		return nil
	}
	// Grapheme-ish guard: the code points that carry visible glyphs (ZWJ,
	// variation selectors and keycap merges are joiners, not glyphs). A real
	// emoji cluster — even a four-person family — stays ≤ 4 heavy.
	cps := []rune(s)
	joiner := func(cp rune) bool { return cp == 0x200d || cp == 0xfe0f || cp == 0x20e3 }
	heavy := 0
	for _, cp := range cps {
		if !joiner(cp) {
			heavy++
		}
	}
	if heavy > 4 || len(cps) > 24 {
		return nil
	}
	hasMerge := false
	for _, cp := range cps {
		if cp == 0xfe0f || cp == 0x20e3 {
			hasMerge = true
		}
	}
	for _, cp := range cps {
		if joiner(cp) {
			continue
		}
		if (cp >= 0x41 && cp <= 0x5a) || (cp >= 0x61 && cp <= 0x7a) {
			return nil // ASCII letters never appear in an emoji cluster
		}
		if cp >= 0x30 && cp <= 0x39 && !hasMerge {
			return nil // a lone digit is prose; keycap digits keep their merge points
		}
	}
	v := s
	return &v
}

// impHeadingRe is /^#+\s*/ (the quick-notes import's title strip: leading
// heading markers + the JS whitespace run after them).
var impHeadingRe = regexp.MustCompile(`^#+[` + JsWsClass + `]*`)

// JSHeadingStrip is firstLine.replace(/^#+\s*/, ”) (imports.ts:134).
func JSHeadingStrip(s string) string { return impHeadingRe.ReplaceAllString(s, "") }
