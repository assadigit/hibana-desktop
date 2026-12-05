package gateway

// download_test.go — the S09 Save-as battery (spec §15A S09's downloads
// exit check, the Go half): the interception rule, the composition with the
// S08 streaming path, and the filename parsing. All against the fake
// upstream with the shared test harness.

import (
        "context"
        "io"
        "net/http"
        "net/http/httptest"
        "testing"
)

// A save recorder: captures what the router would hand main.go.
type saveRecord struct {
        calls     int
        filename  string
        ctype     string
        written   int64
        respond   func() bool // what the app half answers (true = saved)
}

func (s *saveRecord) fn() SaveFunc {
        return func(_ context.Context, filename, contentType string, body io.Reader) bool {
                s.calls++
                s.filename = filename
                s.ctype = contentType
                n, _ := io.Copy(io.Discard, body)
                s.written = n
                if s.respond != nil {
                        return s.respond()
                }
                return true
        }
}

// 1. THE INTERCEPTION: a download-triggered document request that the
// upstream answers with an attachment never reaches the WebView — Save
// runs with the Content-Disposition filename + type, the body streams into
// it, and the WebView's request answers 204.
func TestSaveAsInterceptsDocumentDownload(t *testing.T) {
        srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                w.Header().Set("Content-Disposition", `attachment; filename="hibana-calendar-2026.ics"`)
                _, _ = w.Write(bytesOf(128))
        })
        p, _ := newTestProxy(t, srv)
        sr := &saveRecord{}
        p.SetSave(sr.fn())

        // THE OBSERVED `<a download>` SHAPE (live-proven in the repro): Dest
        // empty + Mode navigate + an EMPTY Accept — not the document-dest shape.
        hdr := http.Header{}
        hdr.Set("Sec-Fetch-Dest", "empty")
        hdr.Set("Sec-Fetch-Mode", "navigate")
        rec := do(t, p, http.MethodGet, "/api/export/calendar.ics", hdr, nil, 0)

        if sr.calls != 1 {
                t.Fatalf("Save calls = %d, want 1", sr.calls)
        }
        if sr.filename != "hibana-calendar-2026.ics" {
                t.Fatalf("filename = %q, want hibana-calendar-2026.ics", sr.filename)
        }
        if sr.ctype != "text/calendar; charset=utf-8" {
                t.Fatalf("content type = %q", sr.ctype)
        }
        if sr.written != 128*1024 {
                t.Fatalf("streamed bytes = %d, want 131072 (the body must reach Save)", sr.written)
        }
        if rec.Code != http.StatusNoContent {
                t.Fatalf("status = %d, want 204 (the WebView's own download path never starts)", rec.Code)
        }
        if rec.Body.Len() != 0 {
                t.Fatalf("body leaked to the WebView: %d bytes", rec.Body.Len())
        }
        if cd := rec.Header().Get("Content-Disposition"); cd != "" {
                t.Fatalf("Content-Disposition leaked: %q", cd)
        }
}

// 2. THE COMPOSITION RULE (the load-bearing one): a page fetch (the
// smoke's F1 transport probe shape — Sec-Fetch-Dest: empty) on the SAME
// attachment endpoint STREAMS AT THE PAGE unchanged. The Save-as is the
// additional path for link-clicked downloads, never a replacement.
func TestSaveAsLeavesPageFetchesStreaming(t *testing.T) {
        srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                w.Header().Set("Content-Disposition", `attachment; filename="hibana.ics"`)
                _, _ = w.Write(bytesOf(128))
        })
        p, _ := newTestProxy(t, srv)
        sr := &saveRecord{}
        p.SetSave(sr.fn())

        hdr := http.Header{}
        hdr.Set("Sec-Fetch-Dest", "empty")
        hdr.Set("Sec-Fetch-Mode", "cors")
        hdr.Set("Accept", "*/*")
        rec := do(t, p, http.MethodGet, "/api/export/calendar.ics", hdr, nil, 0)
        if sr.calls != 0 {
                t.Fatalf("Save must not fire for a page fetch (calls = %d)", sr.calls)
        }
        if rec.Code != http.StatusOK {
                t.Fatalf("status = %d, want 200 (the fetch keeps the S08 streaming path)", rec.Code)
        }
        if rec.Body.Len() != 128*1024 {
                t.Fatalf("streamed body len = %d, want 131072", rec.Body.Len())
        }
}

// 3. Cancelled dialog → still 204 (nothing for the WebView to save), and
// the pass-through rules: nil Save, non-attachment, non-GET.
func TestSaveAsCancelAndPassthroughRules(t *testing.T) {
        srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
                w.Header().Set("Content-Disposition", `attachment; filename="hibana.ics"`)
                _, _ = w.Write(bytesOf(64))
        })

        // Cancelled: 204, nothing saved.
        p, _ := newTestProxy(t, srv)
        sr := &saveRecord{respond: func() bool { return false }}
        p.SetSave(sr.fn())
        hdr := http.Header{}
        hdr.Set("Sec-Fetch-Dest", "empty")
        hdr.Set("Sec-Fetch-Mode", "navigate")
        rec := do(t, p, http.MethodGet, "/api/export/calendar.ics", hdr, nil, 0)
        if rec.Code != http.StatusNoContent {
                t.Fatalf("cancelled save: status = %d, want 204", rec.Code)
        }

        // nil Save: pass-through untouched (the S08 behavior).
        p2, _ := newTestProxy(t, srv)
        rec2 := do(t, p2, http.MethodGet, "/api/export/calendar.ics", hdr, nil, 0)
        if rec2.Code != http.StatusOK || rec2.Body.Len() != 64*1024 {
                t.Fatalf("nil Save must pass through: status=%d len=%d", rec2.Code, rec2.Body.Len())
        }

        // Non-attachment (inline disposition): never intercepted even on a
        // document request.
        srv2, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                w.Header().Set("Content-Disposition", `inline; filename="p.html"`)
                _, _ = w.Write([]byte("<html><body>inline</body></html>"))
        })
        p3, _ := newTestProxy(t, srv2)
        sr3 := &saveRecord{}
        p3.SetSave(sr3.fn())
        rec3 := do(t, p3, http.MethodGet, "/inline.html", hdr, nil, 0)
        if sr3.calls != 0 || rec3.Code != http.StatusOK {
                t.Fatalf("inline disposition must pass through (calls=%d status=%d)", sr3.calls, rec3.Code)
        }

        // No Content-Disposition at all: never intercepted.
        srv3, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html; charset=utf-8")
                _, _ = w.Write([]byte("<html><body>plain</body></html>"))
        })
        p4, _ := newTestProxy(t, srv3)
        sr4 := &saveRecord{}
        p4.SetSave(sr4.fn())
        rec4 := do(t, p4, http.MethodGet, "/plain.html", hdr, nil, 0)
        if sr4.calls != 0 || rec4.Code != http.StatusOK {
                t.Fatalf("a plain page must pass through (calls=%d status=%d)", sr4.calls, rec4.Code)
        }
}

// 4. The filename parser: quoted, bare, RFC 5987 filename*, and the
// path-carrying sanitization the Save-as dialog must never see.
func TestAttachmentFilename(t *testing.T) {
        cases := []struct {
                cd   string
                want string
        }{
                {`attachment; filename="hibana-export.md"`, "hibana-export.md"},
                {`attachment; filename=hibana.ics`, "hibana.ics"},
                {`ATTACHMENT; FileName="x.zip"`, "x.zip"},
                {"attachment; filename*=UTF-8''hibana-vault-2026.zip", "hibana-vault-2026.zip"},
                {"attachment; filename*=UTF-8''%E6%97%A5%E7%A8%8B.ics", "日程.ics"},
                {`attachment; filename="..\..\evil.txt"`, ".._.._evil.txt"},
                {`attachment; filename="a/b/c.txt"`, "a_b_c.txt"},
                {`attachment`, ""},
                {"", ""},
        }
        for _, c := range cases {
                if got := attachmentFilename(c.cd); got != c.want {
                        t.Errorf("attachmentFilename(%q) = %q, want %q", c.cd, got, c.want)
                }
        }
}

// 5. The fallback when the disposition carries no usable filename: the
// request path's basename feeds the dialog.
func TestSaveAsFallbackFilename(t *testing.T) {
        srv, _ := newSnoopedUpstream(t, func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "application/zip")
                w.Header().Set("Content-Disposition", "attachment")
                _, _ = w.Write([]byte("zip-bytes"))
        })
        p, _ := newTestProxy(t, srv)
        sr := &saveRecord{}
        p.SetSave(sr.fn())
        hdr := http.Header{}
        hdr.Set("Sec-Fetch-Mode", "navigate")
        rec := do(t, p, http.MethodGet, "/api/export/obsidian.zip", hdr, nil, 0)
        if sr.filename != "obsidian.zip" {
                t.Fatalf("fallback filename = %q, want obsidian.zip", sr.filename)
        }
        if rec.Code != http.StatusNoContent {
                t.Fatalf("status = %d, want 204", rec.Code)
        }
}

// 6. isDownloadTriggered — the LIVE-OBSERVED vocabulary (the repro):
// the `<a download>` request carries Dest empty + Mode navigate + an empty
// Accept; a page fetch carries Mode cors; a top-level navigation Mode
// navigate + Dest document.
func TestIsDownloadTriggered(t *testing.T) {
	req := func(h http.Header) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		r.Header = h
		return r
	}
	anchor := http.Header{}
	anchor.Set("Sec-Fetch-Dest", "empty")
	anchor.Set("Sec-Fetch-Mode", "navigate")
	if !isDownloadTriggered(req(anchor)) {
		t.Fatal("the anchor-download shape (Dest empty + Mode navigate) must trigger")
	}
	nav := http.Header{}
	nav.Set("Sec-Fetch-Dest", "document")
	nav.Set("Sec-Fetch-Mode", "navigate")
	if !isDownloadTriggered(req(nav)) {
		t.Fatal("a top-level navigation (Mode navigate) must trigger")
	}
	fetchCors := http.Header{}
	fetchCors.Set("Sec-Fetch-Dest", "empty")
	fetchCors.Set("Sec-Fetch-Mode", "cors")
	if isDownloadTriggered(req(fetchCors)) {
		t.Fatal("a page fetch (Mode cors) must NOT trigger — it streams at the page")
	}
	fetchSame := http.Header{}
	fetchSame.Set("Sec-Fetch-Mode", "same-origin")
	if isDownloadTriggered(req(fetchSame)) {
		t.Fatal("a same-origin page fetch must NOT trigger")
	}
	hNone := http.Header{}
	hNone.Set("Accept", "text/html,*/*")
	if !isDownloadTriggered(req(hNone)) {
		t.Fatal("no Sec-Fetch-Mode + Accept: text/html must fall back to triggered")
	}
	hNoAccept := http.Header{}
	if !isDownloadTriggered(req(hNoAccept)) {
		t.Fatal("no Sec-Fetch-Mode + no Accept (the download request's own shape) must fall back to triggered")
	}
	hJSON := http.Header{}
	hJSON.Set("Accept", "application/json")
	if isDownloadTriggered(req(hJSON)) {
		t.Fatal("no Sec-Fetch-Mode + an API Accept must not trigger")
	}
}

// (The recorder's signature matches SaveFunc exactly — context rides the
// request the router forwards.)
