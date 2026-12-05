package gateway

// download.go — THE S09 SAVE-AS FLOW (spec §6.4's downloads paragraph:
// "must produce a Windows 'Save as' dialog or save to Downloads with a
// visible confirmation [verify the Wails/WebView2 behavior in Phase 2 and
// implement the one that works]" + RECON §3.2's pinned-version facts: wails
// v2.17.0 has NO download manager and WebView2's default download path is
// unmanaged browser chrome wails does not surface — but runtime.SaveFileDialog
// EXISTS). The F1 loopback makes this Go-side: the proxy sees the upstream
// response BEFORE the WebView does, so the desktop owns the download
// end-to-end (exactly why F1 won — RECON §10).
//
// THE COMPOSITION (the load-bearing rule, decision 35): an attachment
// response splits by HOW the request reached the router:
//
//   - a DOWNLOAD-TRIGGERED document request (Sec-Fetch-Dest: document — the
//     `<a href="/api/export/…" download>` export links' shape) is intercepted:
//     the wired SaveFunc runs (main.go: wails runtime.SaveFileDialog with the
//     Content-Disposition filename, then the body streams into the chosen
//     file — no temp copy, no whole-body buffer), and the WebView's request
//     answers 204 No Content — its own download path never starts, the page
//     stays exactly where it was.
//
//   - every other shape (fetch/XHR — Sec-Fetch-Dest: empty) streams to the
//     page unchanged. This is what keeps the smoke's F1 transport probe
//     honest: /api/export/calendar.ics fetched by page JS still STREAMS AT
//     THE PAGE (the S08 exit proof keeps passing); the Save-as is strictly
//     the ADDITIONAL path for the link-clicked downloads.
//
// SaveFunc nil (tests, a not-wired build) → full pass-through: the response
// streams exactly as S08 built it.

import (
        "context"
        "io"
        "net/http"
        "path"
        "strings"
)

// SaveFunc streams one attachment body to disk behind the Save-as dialog.
// It runs while the WebView's request is pending (the dialog is the visible
// half of the exchange); saved=false covers both the user cancelling the
// dialog and a save-side error (main.go logs the error — the dialog itself
// is the user's feedback surface either way).
type SaveFunc func(ctx context.Context, filename, contentType string, body io.Reader) (saved bool)

// maybeSaveAttachment intercepts one document-destined attachment response.
// It reports true when it handled the request (the 204 is already written);
// false means the caller continues with the normal S08 response path.
func (p *Proxy) maybeSaveAttachment(w http.ResponseWriter, r *http.Request, resp *http.Response) bool {
        if p.Save == nil || r.Method != http.MethodGet {
                return false
        }
        if !isDownloadTriggered(r) || !isAttachment(resp) {
                return false
        }
        filename := attachmentFilename(resp.Header.Get("Content-Disposition"))
        if filename == "" {
                filename = path.Base(r.URL.Path)
        }
        if filename == "" || filename == "/" || filename == "." {
                filename = "hibana-download"
        }
        _ = p.Save(r.Context(), filename, resp.Header.Get("Content-Type"), resp.Body)
        // Whether the file landed or the user cancelled: the WebView's own
        // download handling must never start — nothing remains for it to save.
        w.Header().Del("Content-Length")
        w.Header().Del("Content-Type")
        w.Header().Del("Content-Disposition")
        w.Header().Set("Cache-Control", "no-store")
        w.WriteHeader(http.StatusNoContent)
        return true
}

// isDownloadTriggered: the request came from a navigation-class action (a
// link click or a `<a download>` click — live-proven in the repro: the
// download request carries Sec-Fetch-Dest: EMPTY + Sec-Fetch-Mode:
// NAVIGATE + an empty Accept, NOT the document-dest shape the first cut
// assumed; a top-level page navigation carries Mode navigate + Dest
// document). The page's own fetches/XHR (Mode cors/same-origin) are
// exactly what must keep streaming at the page — the composition rule.
// Headerless requests (a probe, an older engine) fall back to the Accept
// sniff: text/html navigations, or no Accept at all (the download
// request's own shape).
func isDownloadTriggered(r *http.Request) bool {
        if m := r.Header.Get("Sec-Fetch-Mode"); m != "" {
                return m == "navigate"
        }
        accept := r.Header.Get("Accept")
        return accept == "" || strings.Contains(accept, "text/html")
}

// isAttachment: the response declared itself a download (RFC 6266: the
// disposition type "attachment", case-insensitive — the export family's
// exact shape; "inline" and absent pass through as ordinary content).
func isAttachment(resp *http.Response) bool {
        cd := resp.Header.Get("Content-Disposition")
        if cd == "" {
                return false
        }
        disposition, _, _ := strings.Cut(cd, ";")
        return strings.EqualFold(strings.TrimSpace(disposition), "attachment")
}

// attachmentFilename pulls the filename out of a Content-Disposition value:
// filename* (RFC 5987, UTF-8''percent-encoded) wins, then the quoted and
// bare filename= forms. The result is sanitized to a bare name (no path
// separators, no dot-dot) — the Save-as dialog's DefaultFilename must never
// carry a path.
func attachmentFilename(cd string) string {
        if cd == "" {
                return ""
        }
        for _, part := range strings.Split(cd, ";") {
                part = strings.TrimSpace(part)
                lower := strings.ToLower(part)
                if strings.HasPrefix(lower, "filename*=") {
                        // RFC 5987: charset'lang'value — the value starts after the
                        // second single quote (the language tag may be empty:
                        // UTF-8''name). Percent-decode what follows.
                        val := strings.TrimSpace(part)[len("filename*="):]
                        if q1 := strings.IndexByte(lower[len("filename*="):], '\''); q1 >= 0 {
                                if q2 := strings.IndexByte(lower[len("filename*="):][q1+1:], '\''); q2 >= 0 {
                                        val = val[q1+1+q2+1:]
                                }
                        }
                        if dec, err := unquotePercent(val); err == nil {
                                return sanitizeFilename(dec)
                        }
                        continue
                }
                if strings.HasPrefix(lower, "filename=") {
                        val := strings.TrimSpace(part)[len("filename="):]
                        if len(val) >= 2 && strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
                                val = val[1 : len(val)-1]
                        }
                        return sanitizeFilename(val)
                }
        }
        return ""
}

// unquotePercent decodes RFC 5987 percent-encoding ("%20" → " ").
func unquotePercent(s string) (string, error) {
        const hex = "0123456789abcdefABCDEF"
        var b strings.Builder
        for i := 0; i < len(s); i++ {
                if s[i] == '%' && i+2 < len(s) && strings.IndexByte(hex, s[i+1]) >= 0 && strings.IndexByte(hex, s[i+2]) >= 0 {
                        b.WriteByte(unhex(s[i+1])<<4 | unhex(s[i+2]))
                        i += 2
                        continue
                }
                b.WriteByte(s[i])
        }
        return b.String(), nil
}

func unhex(c byte) byte {
        switch {
        case c >= '0' && c <= '9':
                return c - '0'
        case c >= 'a' && c <= 'f':
                return c - 'a' + 10
        case c >= 'A' && c <= 'F':
                return c - 'A' + 10
        }
        return 0
}

// sanitizeFilename reduces a server-proposed name to a bare, pathless,
// dot-dot-free filename for the Save-as dialog.
func sanitizeFilename(name string) string {
        name = strings.Map(func(r rune) rune {
                switch r {
                case '\\', '/', ':', '*', '?', '"', '<', '>', '|', '\x00', '\r', '\n':
                        return '_' // Windows-illegal or path-carrying runes
                }
                return r
        }, name)
        name = strings.TrimSpace(name)
        if name == "" || name == "." || name == ".." {
                return ""
        }
        return name
}
