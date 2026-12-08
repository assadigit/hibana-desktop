package store

// media_validate.go — THE SERVER'S OWN UPLOAD GRAMMARS, PORTED VERBATIM
// (spec §9.3's hard law: "a size/mime check identical to the server's").
// Every verdict the server's route + zod schema render, the local enqueue
// renders identically — the differential battery's live arm enforces them,
// so a divergence is a bug in one of the halves.
//
// The arms, field for field:
//
// POST /api/projects/:id/screenshots (media.ts:122 + uploadScreenshotSchema,
// schemas.ts:147): fileName 1..200; mimeType ∈ UPLOAD_FILE_MIMES (the 11
// values below); dataBase64 1..5_000_000 CHARS (the schema's own bound —
// base64 chars, ~3.7 MB binary); caption ≤1000 (default ''); filename
// 1..200 optional; thumbBase64 1..120_000 optional; the magic-byte sniff
// (SNIFF_EXPECTED — the declared mime must match the sniffed container;
// text types sniff null); an undecodable base64 head is invalid.
//
// PUT /api/projects/sparks/folders/:id/banner (projects/index.ts:679 +
// bannerUploadSchema): dataBase64 1..3_500_000 chars; mimeType
// image/(png|jpeg|webp); the sniffImageMime match (SEC-9).

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// jsonUnmarshalObject decodes a body as a JSON object map (nil body = an
// error, the zod parse-failure arm).
func jsonUnmarshalObject(body string, m *map[string]any) error {
	if body == "" {
		return fmt.Errorf("empty body")
	}
	if err := json.Unmarshal([]byte(body), m); err != nil || *m == nil {
		return fmt.Errorf("not a JSON object: %w", err)
	}
	return nil
}

// marshalJSONObject re-encodes (sorted keys — deterministic bytes).
func marshalJSONObject(m map[string]any) (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("re-encode: %w", err)
	}
	return string(b), nil
}

// uploadFileMimes is UPLOAD_FILE_MIMES (schemas.ts:134) — the exact set.
var uploadFileMimes = map[string]bool{
	"image/png": true,
	"image/jpeg": true,
	"image/webp": true,
	"image/gif": true,
	"video/webm": true,
	"application/pdf": true,
	"text/csv": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true, // .xlsx
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true, // .docx
	"text/markdown": true,
	"text/plain": true,
}

// sniffedFileMime is sniffFileMime (src/lib/http.ts:141) — the magic bytes.
// Returns "" where the TS returns null.
func sniffedFileMime(head []byte) string {
	is := func(sig []byte, at int) bool {
		if at+len(sig) > len(head) {
			return false
		}
		for i, b := range sig {
			if head[at+i] != b {
				return false
			}
		}
		return true
	}
	if is([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}, 0) {
		return "image/png"
	}
	if is([]byte{0xff, 0xd8, 0xff}, 0) {
		return "image/jpeg"
	}
	if is([]byte{0x52, 0x49, 0x46, 0x46}, 0) && is([]byte{0x57, 0x45, 0x42, 0x50}, 8) {
		return "image/webp" // RIFF….WEBP
	}
	if is([]byte{0x47, 0x49, 0x46, 0x38}, 0) {
		return "image/gif" // GIF8
	}
	if is([]byte{0x1a, 0x45, 0xdf, 0xa3}, 0) {
		return "video/webm" // EBML container
	}
	if is([]byte{0x25, 0x50, 0x44, 0x46}, 0) {
		return "application/pdf" // %PDF-
	}
	if is([]byte{0x50, 0x4b, 0x03, 0x04}, 0) {
		return "zip" // PK… — xlsx/docx are Office zips
	}
	return ""
}

// sniffExpected is SNIFF_EXPECTED (media.ts:126) — the declared mime → the
// sniff it must match ("zip" for both Office flavors; text types sniff "").
func sniffExpected(mime string) string {
	switch mime {
	case "image/png":
		return "image/png"
	case "image/jpeg":
		return "image/jpeg"
	case "image/webp":
		return "image/webp"
	case "image/gif":
		return "image/gif"
	case "video/webm":
		return "video/webm"
	case "application/pdf":
		return "application/pdf"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return "zip"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return "zip"
	case "text/csv", "text/markdown", "text/plain":
		return ""
	}
	return "\x00no-such" // unreachable — the mime allow-list already gated
}

// validateScreenshotUploadBody checks uploadScreenshotSchema + the route's
// own arms (the sniff, the base64 head) and returns the STORED body (the
// payload the drain ships verbatim — the id inserted when the caller
// minted one, exactly the route's `id = body.id ?? uuid()` grammar).
func validateScreenshotUploadBody(body, dataBase64, thumbBase64 string) (string, string, error) {
	// The zod shape: every field of the ORIGINAL body map, validated.
	var m map[string]any
	if err := jsonUnmarshalObject(body, &m); err != nil {
		return "", "", fmt.Errorf("store: media screenshot body: %w", err)
	}
	fileName, _ := m["fileName"].(string)
	if len(fileName) < 1 || len(fileName) > 200 {
		return "", "", fmt.Errorf("store: media screenshot fileName length")
	}
	mimeType, _ := m["mimeType"].(string)
	if !uploadFileMimes[mimeType] {
		return "", "", fmt.Errorf("store: media screenshot mimeType %q outside the allow-list", mimeType)
	}
	if len(dataBase64) < 1 || len(dataBase64) > 5_000_000 {
		return "", "", fmt.Errorf("store: media screenshot dataBase64 outside the 5 MB cap")
	}
	if caption, ok := m["caption"].(string); ok && len(caption) > 1000 {
		return "", "", fmt.Errorf("store: media screenshot caption length")
	}
	if fn, ok := m["filename"].(string); ok && (len(fn) < 1 || len(fn) > 200) {
		return "", "", fmt.Errorf("store: media screenshot filename length")
	}
	if len(thumbBase64) > 120_000 {
		return "", "", fmt.Errorf("store: media screenshot thumbBase64 outside the 120 KB cap")
	}
	// The route's own sniff (media.ts:169): decode the first 64 base64
	// chars (4-aligned) — atob's own quantum rule.
	head, err := decodeBase64Head(dataBase64, 64)
	if err != nil {
		return "", "", fmt.Errorf("store: media screenshot dataBase64 head: %w", err)
	}
	if got := sniffedFileMime(head); got != sniffExpected(mimeType) {
		return "", "", fmt.Errorf("store: media screenshot mime_mismatch (declared %q, sniffed %q)", mimeType, got)
	}
	// The thumb's own sniff (media.ts:193): a mismatched thumb is DROPPED
	// (the original is the truth), never a rejection.
	if thumbBase64 != "" {
		if th, terr := decodeBase64Head(thumbBase64, 64); terr == nil {
			if sniffedFileMime(th) == "image/webp" {
				m["thumbBase64"] = thumbBase64
			} else {
				delete(m, "thumbBase64")
			}
		} else {
			delete(m, "thumbBase64")
		}
	} else {
		delete(m, "thumbBase64")
	}
	// The id (the route's own `body.id ?? uuid()` — the replay belt):
	// a carried id is honored; an absent/invalid one is minted.
	id, _ := m["id"].(string)
	if id == "" || !uuidOK(id) {
		id = uuidString()
	}
	m["id"] = id
	out, err := marshalJSONObject(m)
	if err != nil {
		return "", "", err
	}
	return id, out, nil
}

// validateBannerUploadBody checks bannerUploadSchema (index.ts:673) + the
// route's sniff (index.ts:694). Returns the STORED body + "" (no id field).
func validateBannerUploadBody(body string) (string, string, error) {
	var m map[string]any
	if err := jsonUnmarshalObject(body, &m); err != nil {
		return "", "", fmt.Errorf("store: media banner body: %w", err)
	}
	dataBase64, _ := m["dataBase64"].(string)
	if len(dataBase64) < 1 || len(dataBase64) > 3_500_000 {
		return "", "", fmt.Errorf("store: media banner dataBase64 outside the 3.5 MB cap")
	}
	mimeType, _ := m["mimeType"].(string)
	if !bannerMimeOK(mimeType) {
		return "", "", fmt.Errorf("store: media banner mimeType %q outside image/(png|jpeg|webp)", mimeType)
	}
	head, err := decodeBase64Head(dataBase64, 64)
	if err != nil {
		return "", "", fmt.Errorf("store: media banner dataBase64 head: %w", err)
	}
	if got := sniffedImageMime(head); got != mimeType {
		return "", "", fmt.Errorf("store: media banner invalid_image (declared %q, sniffed %q)", mimeType, got)
	}
	out, err := marshalJSONObject(m)
	if err != nil {
		return "", "", err
	}
	return "", out, nil
}

// bannerMimeOK is the banner regex ^image\/(png|jpeg|webp)$.
func bannerMimeOK(m string) bool {
	return m == "image/png" || m == "image/jpeg" || m == "image/webp"
}

// sniffedImageMime is sniffImageMime (http.ts:28) — png/jpeg/webp only.
func sniffedImageMime(head []byte) string {
	switch sniffedFileMime(head) {
	case "image/png", "image/jpeg", "image/webp":
		return sniffedFileMime(head)
	}
	return ""
}

// decodeBase64 decodes a full base64 string (stdlib — the same alphabet).
func decodeBase64(s string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("invalid base64: %w", err)
	}
	return b, nil
}

// decodeBase64Head decodes the first n chars (4-aligned, atob's quantum —
// slice(0, 64) of the TS route).
func decodeBase64Head(s string, n int) ([]byte, error) {
	if n > len(s) {
		n = len(s)
	}
	n -= n % 4 // never a partial quantum (the TS route's own alignment)
	if n == 0 {
		return nil, nil
	}
	return decodeBase64(s[:n])
}

// uuidString mints a v4 UUID (the route's uuid() grammar).
func uuidString() string { return uuid.NewString() }

// uuidOK validates a canonical UUID string (the route's uuidSchema arm —
// the zod .uuid() grammar the server's schemas carry).
func uuidOK(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// sha1Hex hashes to the cache file name's hex digest.
func sha1Hex(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}
