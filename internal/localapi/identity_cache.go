package localapi

// identity_cache.go — THE IDENTITY FAMILY'S A0 GRAMMAR (the M40/S2 round,
// D-193): the Go twin of the web's ONE home src/lib/http.ts
// (identityVersion / identityFileUrl / identityCacheControl), byte-identical
// in OUTPUT at every render site (the DT-1 difftest law) and identical in
// SEMANTICS at every byte route's serve law.
//
// THE VERSION RECIPE (D-193): the version is the BASENAME of the stored
// path (the substring after the last "/", extension included). The upload
// grammar (logo-<ms>-<uuid8><ext> / avatar-… / banner-…) writes a UNIQUE
// basename per generation, so the version changes exactly when the bytes
// change — the same immutability guarantee a content hash gives, with pure
// string ops both render sides share (no async crypto in the TS render
// path, no crypto import in the Go twin), and the [A-Za-z0-9._-]-only
// charset makes URL-encoding a no-op on both platforms.
//
// THE GUARD (the safe fallback): a basename outside [A-Za-z0-9._-]+ (an
// empty path, a legacy oddity) renders NO ?v and the byte routes keep
// today's 1h private law — short cache, never stale.

import (
	"regexp"
	"strings"
)

// identityBasenameRe is the version charset guard (D-193): the upload
// grammar's own alphabet. A basename outside it serves NO version.
var identityBasenameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// identityVersion returns the stored path's version — its basename — or ""
// when the basename fails the charset guard (the no-param fallback).
// The lib/http.ts identityVersion twin: split('/').pop() + the same test.
func identityVersion(path string) string {
	base := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		base = path[i+1:]
	}
	if !identityBasenameRe.MatchString(base) {
		return ""
	}
	return base
}

// identityFileURL is the img-site builder (the A2 law) — the lib/http.ts
// identityFileUrl twin: base + "?v=<basename>" iff a version exists; an
// empty or odd-shaped path renders the plain URL. The alt/aria bytes are
// the callers' own, untouched.
func identityFileURL(base, path string) string {
	if v := identityVersion(path); v != "" {
		return base + "?v=" + v
	}
	return base
}

// identityVersionMatch answers the byte routes' two-way Cache-Control
// question (the A1 law): does the request's ?v equal the row's CURRENT
// stored-path basename? A match serves the bytes under the 1-year private
// immutable law (the bytes at that path are immutable by construction —
// every upload writes a new path); anything else — absent, a stale
// bookmark, a post-swap render — keeps today's 1h private law
// (the P1-a-2/S69 law: authed bytes are NEVER public-cacheable) so stale
// pages self-heal on the next render.
func identityVersionMatch(requested, currentPath string) bool {
	if requested == "" {
		return false
	}
	v := identityVersion(currentPath)
	return v != "" && requested == v
}
