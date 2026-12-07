package localapi

// errjson.go — the server's own error + validator grammar (spec §6.3: the
// local API re-implements the same endpoints with the same validation and
// error codes, errJson codes included).
//
//   - errJson (src/lib/errors.ts): `{"error":"<code>"}` at the code's status
//     — the READ surface S15 needs is not_found (404); the S16 write surface
//     grows this table as its endpoints land.
//   - etag (src/lib/http.ts): the weak body-hash validator W/"<base36>" —
//     FNV-1a 32-bit over the body's UTF-16 CODE UNITS (JS charCodeAt
//     semantics — astral characters hash as their surrogate pair; a byte-wise
//     hash would fork the validator on every Persian body). The server's
//     board route usually answers with its stamp probe instead (boardVersion
//     Stamp), but the validator's CONTRACT is "weak, changes when the body
//     changes" — the value itself is per-request noise the differential
//     normalizer excludes by documented rule (§14.2: a diff that only passes
//     because the normalizer erases the difference is a lie — the rule erases
//     the VALUE, not the PRESENCE: both sides must carry a well-formed weak
//     ETag or the comparison fails).

import (
	"fmt"
	"net/http"
	"strconv"
	"unicode/utf16"
)

// errJSON writes the server's errJson shape: {"error":code} at status.
func errJSON(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(fmt.Sprintf(`{"error":%s}`, strconv.Quote(code))))
}

// notFound is the board/list read surface's one error arm (getOwnedProject's
// null: unknown, foreign OR soft-deleted project — all three are simply not
// found, src/lib/html.ts:185).
func notFound(w http.ResponseWriter) { errJSON(w, http.StatusNotFound, "not_found") }

// fnv1aUTF16 is the server's etag() hash: FNV-1a 32-bit over the body read
// as UTF-16 code units (lib/http.ts:111-116).
func fnv1aUTF16(s string) uint32 {
	const (
		offset32 = 0x811c9dc5
		prime32  = 0x01000193
	)
	h := uint32(offset32)
	for _, u := range utf16.Encode([]rune(s)) {
		h ^= uint32(u)
		h *= prime32
	}
	return h
}

// weakETag renders the validator: W/"<base36 of the FNV-1a>".
func weakETag(body string) string {
	return fmt.Sprintf(`W/"%s"`, strconv.FormatUint(uint64(fnv1aUTF16(body)), 36))
}

// serveJSON writes a 200 JSON body with the server's caching headers:
// ETag W/"…" + Cache-Control private, no-cache (the /api/* default the
// etag()-wrapped JSON routes answer with).
func serveJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", weakETag(body))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}
