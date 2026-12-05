package router

// loopback.go — THE LOOPBACK TEST SERVER (§15A S07: "loopback test server,
// httptest-drivable headless on Linux"). It reproduces the Wails v2.17.0
// asset-server dispatch contract VERBATIM (pkg/assetserver/assetserver.go:109-185
// + assethandler.go:83-108, the same dispatch internal/ui's
// assetserver_integration_test.go replicates):
//
//   - /wails/ipc.js + /wails/runtime.js + /wails/runtime: marker blobs (the
//     real runtime's JS — production answers these ABOVE the chain; headless
//     consumers only need stable, present bytes);
//   - every non-GET request goes to the middleware-wrapped chain → the
//     asset handler → the ROUTER (the Handler fallback);
//   - a GET tries the island FS first; an asset miss (os.ErrNotExist)
//     falls back to the ROUTER;
//   - "/"-suffix documents (the runtime injection match) ride the chain and
//     get the runtime tags spliced head-first — the same x/net/html recipe
//     Wails uses (the /kanban lane carries its own tags via
//     KanbanIndexMiddleware; the injection here doubles nothing because the
//     middleware's Contains guard runs first).
//
// What it deliberately does NOT reproduce: the real Wails runtime bytes and
// the webview transport — the G1 spike's Windows lane owns exactly that
// half; this loopback owns the router's lanes.

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"

	"hibana/desktop/internal/ui"
)

// LoopbackHandler builds the full production chain headless:
// LaneA(bridge, assetHandlerReplica{assets, router}) wrapped in the
// asset-server dispatch replica. The SAME router instance production mounts
// (assetserver.Options.Handler) serves as the fallback.
func LoopbackHandler(assets fs.FS, bridge *ui.API, rt *Router) http.Handler {
	chain := LaneA(bridge, &assetHandlerReplica{fsys: assets, fallback: rt})
	return &loopbackServer{chain: chain}
}

type loopbackServer struct {
	chain http.Handler
}

func (s *loopbackServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/wails/ipc.js" || r.URL.Path == "/wails/runtime.js" || r.URL.Path == "/wails/runtime":
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("/* wails runtime blob (loopback replica) */\n"))
		return
	case isRuntimeInjectionMatch(r.URL.Path):
		cw := &captureWriter{hdr: make(http.Header), status: http.StatusOK}
		s.chain.ServeHTTP(cw, r)
		body := cw.buf.Bytes()
		h := w.Header()
		for k, v := range cw.hdr {
			h[k] = v
		}
		if cw.status == http.StatusOK && strings.Contains(cw.hdr.Get("Content-Type"), "text/html") {
			out, err := processIndexHTML(body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			body = out
		}
		h.Del("Content-Length")
		h.Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(cw.status)
		_, _ = w.Write(body)
	default:
		s.chain.ServeHTTP(w, r)
	}
}

// isRuntimeInjectionMatch — wails v2.17.0 assetserver.go:248-255.
func isRuntimeInjectionMatch(p string) bool {
	if p == "" {
		p = "/"
	}
	return strings.HasSuffix(p, "/") || strings.HasSuffix(p, "/index.html")
}

// processIndexHTML — wails v2.17.0 assetserver.go:187-221: the same
// x/net/html parse + insertScriptInHead at <head>'s FIRST children (ipc
// before runtime).
func processIndexHTML(indexHTML []byte) ([]byte, error) {
	htmlNode, err := xhtml.Parse(bytes.NewReader(indexHTML))
	if err != nil {
		return nil, err
	}
	insert := func(scriptName string) {
		var find func(n *xhtml.Node) *xhtml.Node
		find = func(n *xhtml.Node) *xhtml.Node {
			if n != nil && n.Type == xhtml.ElementNode && n.Data == "head" {
				return n
			}
			for c := n; c != nil; c = c.NextSibling {
				if r := find(c.FirstChild); r != nil {
					return r
				}
			}
			return nil
		}
		headNode := find(htmlNode)
		if headNode == nil {
			return
		}
		scriptNode := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "script",
			Attr: []xhtml.Attribute{{Key: "src", Val: scriptName}},
		}
		if headNode.FirstChild != nil {
			headNode.InsertBefore(scriptNode, headNode.FirstChild)
		} else {
			headNode.AppendChild(scriptNode)
		}
	}
	insert("/wails/runtime.js")
	insert("/wails/ipc.js")
	var buf bytes.Buffer
	if err := xhtml.Render(&buf, htmlNode); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// assetHandlerReplica reproduces assethandler.go:83-108: GET requests try
// the island FS and fall back to the ROUTER on a miss; every non-GET goes
// straight to the ROUTER. Serves via http.FileServerFS (the same semantics
// internal/ui's island tests use — index.html at "/", content types from
// the extension map).
type assetHandlerReplica struct {
	fsys     fs.FS
	fallback http.Handler
}

func (d *assetHandlerReplica) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		d.fallback.ServeHTTP(w, r)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	if _, err := fs.Stat(d.fsys, name); err != nil {
		// The island miss — the router's lanes take over (production: the
		// Handler option; here: the same router instance).
		d.fallback.ServeHTTP(w, r)
		return
	}
	http.FileServerFS(d.fsys).ServeHTTP(w, r)
}

// captureWriter mirrors internal/ui's same-name recorder (a minimal
// bodyRecorder: record HTML 200s; everything else streams through).
type captureWriter struct {
	hdr    http.Header
	status int
	buf    bytes.Buffer
}

func (c *captureWriter) Header() http.Header         { return c.hdr }
func (c *captureWriter) Write(p []byte) (int, error) { return c.buf.Write(p) }
func (c *captureWriter) WriteHeader(code int)        { c.status = code }
