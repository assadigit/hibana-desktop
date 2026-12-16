package gateway

// pages.go — the S08 gateway core riding the F1 loopback (spec §6.4 +
// §15A S08, reshaped by decision 30): everything the PROXY does to make an
// upstream response a DESKTOP page response.
//
//   - REDIRECT REWRITE (§6.4): an upstream 3xx Location pointing at the
//     base host (absolute or protocol-relative) is rewritten to a plain
//     path so the hop stays INSIDE the app — at the loopback origin the
//     WebView re-enters through the real HTTP server instead of sailing
//     off to https://hibana.ir. Cross-host Locations pass through
//     untouched (S09's external-links package owns them).
//
//   - THE 304/CACHE TRANSLATION (decision 31, RECON §9.3): the WebView's
//     request conditionals (If-None-Match / If-Modified-Since) never cross
//     to the upstream, and the response validators (ETag / Last-Modified)
//     never reach the WebView — the browser can therefore never build a
//     revalidation, and the wails 304→500 rewrite stays unreachable.
//     Responses without an explicit Cache-Control gain one (no-store on
//     /api/*, no-cache on pages) so the WebView2 HTTP cache is never left
//     to its own heuristics over the router (the live-proven stale-cache
//     finding).
//
//   - SERVE-TIME STAMPING (§6.4): text/html responses are rewritten before
//     delivery — the <html lang dir> pair from the app's live language
//     preference, the theme + language localStorage seeds injected as
//     <head>'s first script (boot.js reads them synchronously, before
//     first paint — the loopback origin is fresh per launch, so the seeds
//     are the only writers), the OFFLINE BANNER (§6.4: the small strip a
//     gateway page shows when the internet is gone), and the SETTINGS
//     HIDING stylesheet (RECON §4's stable selectors: #owner-tools,
//     #settings-clipper, [data-admin-link] — §6.4's Owner-tools/clipper
//     exclusion). Non-HTML responses stream untouched; HTML beyond the
//     stamp cap streams unstamped (honest degradation, no page is that
//     big).
//
// Everything here is fail-open by design (the island's InjectShellState
// recipe): a response that cannot be parsed passes through byte-exact.

import (
        "bytes"
        "io"
        "net/http"
        "net/url"
        "strconv"
        "strings"
)

// htmlStampCap bounds how much HTML is buffered for stamping (2 MiB — the
// largest real page is two orders smaller; beyond it the response streams
// unstamped rather than unboundedly buffering).
const htmlStampCap = 2 << 20

// Prefs supplies the live serve-time stamping inputs: the theme preference
// ("light" | "claude-dark" | "system") and the language ("en" | "fa").
type Prefs func() (theme, lang string)

// rewriteLocation keeps same-host redirect targets inside the app: the
// loopback origin resolves the path; an absolute Location would sail the
// WebView off to the real site. Returns "" when the Location should pass
// through unchanged.
func (p *Proxy) rewriteLocation(loc string) string {
        if loc == "" {
                return ""
        }
        // Absolute: https://hibana.ir/login.html → /login.html
        if u, err := url.Parse(loc); err == nil && u.IsAbs() {
                if u.Host == p.base.Host && (u.Scheme == p.base.Scheme || sameSchemeHTTP(p.base.Scheme, u.Scheme)) {
                        return u.RequestURI()
                }
                return ""
        }
        // Protocol-relative: //hibana.ir/login.html → /login.html
        if strings.HasPrefix(loc, "//") {
                if rest, ok := strings.CutPrefix(loc, "//"); ok {
                        host := rest
                        if i := strings.IndexAny(host, "/?#"); i >= 0 {
                                host = host[:i]
                        }
                        if host == p.base.Host {
                                return "/" + strings.TrimPrefix(rest, host+"/")
                        }
                }
                return ""
        }
        // Relative or root-relative: already inside the app.
        return ""
}

// sameSchemeHTTP treats http/https as equivalent for Location rewriting
// (a http base behind an https-answering upstream, or vice versa).
func sameSchemeHTTP(a, b string) bool {
        return (a == "http" || a == "https") && (b == "http" || b == "https")
}

// dropConditionalRequestHeaders removes the WebView's revalidation
// conditionals (decision 31): the browser can never trigger an upstream
// 304 through the proxy, so the pinned wails 304→500 rewrite stays
// unreachable and the desktop's caches stay under the router's control.
var dropConditionalRequestHeaders = []string{
        "If-None-Match",
        "If-Modified-Since",
}

// cacheStamp answers the Cache-Control the response must carry when the
// upstream sent none (decision 31: never leave the WebView2 cache to its
// own heuristics). /api/* bodies are never cacheable; page traffic must
// always revalidate — which, with the validators stripped, means re-fetch.
func cacheStamp(path string) string {
        if strings.HasPrefix(path, "/api/") {
                return "no-store"
        }
        return "no-cache"
}

// responseNeedsHTMLHandling reports whether this response is an HTML
// document that should be stamped before delivery.
func responseNeedsHTMLHandling(resp *http.Response) bool {
        if resp.StatusCode != http.StatusOK {
                return false
        }
        return strings.Contains(resp.Header.Get("Content-Type"), "text/html")
}

// stampHTML applies the serve-time gateway core to one HTML body: the
// <html lang dir> rewrite, the boot seeds, the offline banner and the
// settings hiding, plus the S09 surfaces — the external-links/drop-guard
// script (s09Script) on every gateway page and the Desktop settings card
// (desktopSettingsCard) on /settings.html only. Fail-open at every step.
// M25c (the D-06 settings family's page half): the settings page LEFT the
// gateway class for the island lanes, so the card branch never fires on
// the live chain anymore — it stays as the fail-open gateway capability
// (pages_test 4b owns the unit-level proof); the card's home died with
// the gateway page (the loopback-level S09 settings-card test retired
// with this round — the island doc carries the D-08 hiding style itself).
func (p *Proxy) stampHTML(body []byte, path string) []byte {
        theme, lang := "system", "en"
        if p.prefs != nil {
                theme, lang = p.prefs()
        }
        body = stampHTMLTag(body, lang)
        body = injectAfterHeadOpen(body, bootSeeds(theme, lang))
        body = injectAfterHeadOpen(body, bannerAndHiding())
        body = injectAfterHeadOpen(body, s09Script())
        if path == "/settings.html" || path == "/settings" {
                body = injectBeforeBodyClose(body, desktopSettingsCard(lang))
        }
        return body
}

// stampHTMLTag rewrites the <html …> open tag to the stamped lang/dir
// pair (the M5 first-paint recipe — an FA account paints rtl at the first
// frame, no LTR flash). Fail-open: no <html open tag → bytes as-is.
func stampHTMLTag(body []byte, lang string) []byte {
        i := bytes.Index(body, []byte("<html"))
        if i < 0 {
                return body
        }
        // Find the tag end — the first '>' after "<html".
        j := bytes.IndexByte(body[i:], '>')
        if j < 0 {
                return body
        }
        j += i
        dir := "ltr"
        if lang == "fa" {
                dir = "rtl"
        }
        replacement := []byte(`<html lang="` + lang + `" dir="` + dir + `">`)
        // Preserve nothing else from the original tag: the web's own boot.js
        // re-resolves everything it cares about; the desktop pair is the
        // first-paint truth.
        return append(append(body[:i:i], replacement...), body[j+1:]...)
}

// injectAfterHeadOpen splices content right after the first <head…> open
// tag (the position boot.js occupies — before every other head child so
// the seeds win). Fail-open: no <head> → bytes as-is.
func injectAfterHeadOpen(body, content []byte) []byte {
        if len(content) == 0 {
                return body
        }
        i := bytes.Index(body, []byte("<head"))
        if i < 0 {
                return body
        }
        j := bytes.IndexByte(body[i:], '>')
        if j < 0 {
                return body
        }
        at := i + j + 1
        out := make([]byte, 0, len(body)+len(content))
        out = append(out, body[:at]...)
        out = append(out, content...)
        out = append(out, body[at:]...)
        return out
}

// bootSeeds is the synchronous head script that plants the desktop's
// theme + language into the localStorage boot.js reads (boot.js runs
// synchronously in <head> BEFORE first render — the seeds must come first;
// the loopback origin is fresh per launch so the seeds are the only
// writers). 'system' seeds nothing: the OS-scheme resolution IS the
// desktop's 'system' behavior.
func bootSeeds(theme, lang string) []byte {
        var b strings.Builder
        b.WriteString(`<script>`)
        b.WriteString(`try{localStorage.setItem('hibana-lang',`)
        b.WriteString(strconv.Quote(lang))
        b.WriteString(`)}catch(e){}`)
        if theme == "light" || theme == "claude-dark" {
                b.WriteString(`try{localStorage.setItem('hibana-theme',`)
                b.WriteString(strconv.Quote(theme))
                b.WriteString(`)}catch(e){}`)
        }
        b.WriteString(`</script>`)
        return []byte(b.String())
}

// bannerAndHiding is the offline banner + the settings-section hiding
// (§6.4 + RECON §4): one <style> (the banner's look + the three stable
// selectors) and one <script> (the banner's trigger: a wrapped fetch that
// watches for the 503 desktop_offline contract, plus the browser's own
// offline events — best-effort, navigator.onLine is a heuristic) — plus
// the S10 soft-navigation token patch (s10TokenPathJS).
func bannerAndHiding() []byte {
        return []byte(`<style id="hibana-desktop-inject">` + bannerCSS + hidingCSS + `</style>` +
                `<script>` + bannerJS + s10TokenPathJS + `</script>`)
}

// s10TokenPathJS is THE S10 SOFT-NAVIGATION TOKEN PATCH (live-proven by
// the online-page probes' rail step): the web app's own nav.js intercepts
// same-app link clicks and performs a SOFT navigation — it fetches the
// target page, swaps the body, and pushState()s the link's ROOT-RELATIVE
// href. That pushState rewrites the address WITHOUT a server round trip,
// so the loopback's navigation normalization never sees it — the URL's
// path token is stripped CLIENT-SIDE and every subsequent same-origin
// fetch's Referer arm then 404s at the token gate (on the real desktop,
// the rail breaks the app after one click). The patch wraps
// history.pushState/replaceState: while the page lives under a path
// token, a same-origin target that lacks the token gets it re-prefixed —
// the soft-nav keeps working and the address keeps authorizing its own
// subresources.
const s10TokenPathJS = `
(function(){
  if (window.__hibanaTokenPath) return; window.__hibanaTokenPath = true;
  var m = location.pathname.match(/^\/([A-Za-z0-9_-]{20,})(\/|$)/);
  var tok = m ? m[1] : '';
  if (!tok) return;
  function fix(u){
    try {
      if (typeof u !== 'string' && !(u instanceof URL)) return u;
      var x = new URL(u, location.href);
      if (x.origin !== location.origin) return u;
      if (x.pathname === '/' + tok || x.pathname.indexOf('/' + tok + '/') === 0) return u;
      x.pathname = '/' + tok + x.pathname;
      return x.pathname + (x.search || '') + (x.hash || '');
    } catch (e) { return u; }
  }
  var ps = history.pushState, rs = history.replaceState;
  history.pushState = function(st, ti, u){ return ps.call(history, st, ti, fix(u)); };
  history.replaceState = function(st, ti, u){ return rs.call(history, st, ti, fix(u)); };
})();
`

const bannerCSS = `
#hibana-offline-banner{position:fixed;top:0;left:0;right:0;z-index:2147483647;
display:none;align-items:center;gap:12px;padding:10px 16px;
background:#8a2f2b;color:#fff;font:14px/1.4 system-ui,sans-serif;
border-bottom:2px solid #5e1f1c;direction:ltr}
#hibana-offline-banner.hib-on{display:flex}
#hibana-offline-banner button{margin-left:auto;border:0;border-radius:6px;
padding:4px 10px;background:rgba(255,255,255,.15);color:#fff;cursor:pointer;font:inherit}
`

const hidingCSS = `
#owner-tools,#settings-clipper,[data-admin-link]{display:none !important}
`

const bannerJS = `
(function(){
  if (window.__hibanaBanner) return; window.__hibanaBanner = true;
  var el = document.createElement('div'); el.id = 'hibana-offline-banner';
  var txt = document.createElement('span');
  var isFa = (document.documentElement.getAttribute('lang') || 'en') === 'fa';
  txt.textContent = isFa
    ? 'آفلاین — این صفحه به اینترنت نیاز دارد. کارها، یادداشت‌ها، ایده‌ها و کانبان آفلاین کار می‌کنند.'
    : 'Offline — this page needs the internet. To-do, Notes, Ideas and Kanban still work.';
  var btn = document.createElement('button');
  btn.textContent = isFa ? 'بستن' : 'Dismiss';
  btn.onclick = function(){ el.classList.remove('hib-on'); };
  el.appendChild(txt); el.appendChild(btn);
  function mount(){ if (!el.parentNode) document.documentElement.appendChild(el); }
  function show(){ mount(); el.classList.add('hib-on'); }
  window.addEventListener('offline', show);
  var of = window.fetch;
  window.fetch = function(){
    var pr = of.apply(this, arguments);
    pr.then(function(r){
      if (r && r.status === 503) {
        try { r.clone().json().then(function(j){
          if (j && j.error === 'desktop_offline') show();
        }).catch(function(){}); } catch(e) {}
      }
    }).catch(function(){});
    return pr;
  };
})();
`

// copyResponse writes the upstream response to the WebView with the S08
// rules applied: header hygiene (proxy.go), the Location rewrite, the
// validator strip, the cache stamp, and — for HTML — the stamping pass.
// Non-HTML bodies stream with per-write flushes exactly as S07 built them.
func (p *Proxy) copyResponse(w http.ResponseWriter, r *http.Request, resp *http.Response) {
        // THE S09 SAVE-AS INTERCEPT (download.go): a download-triggered document
        // request the upstream answered with an attachment never reaches the
        // WebView — the wired SaveFunc streams it into the Save-as file and the
        // request answers 204 (the page stays; the browser download path never
        // starts). Every other request shape (fetch/XHR) keeps the S08 streaming
        // path — the composition that keeps the smoke's F1 transport probe green.
        if p.maybeSaveAttachment(w, r, resp) {
                return
        }
        h := w.Header()
        for k, vs := range resp.Header {
                lk := strings.ToLower(k)
                if dropResponseHeaders[lk] || lk == "set-cookie" {
                        continue
                }
                if lk == "content-length" && resp.Uncompressed {
                        continue
                }
                // THE 304/CACHE TRANSLATION (decision 31): the validators never
                // reach the WebView.
                if lk == "etag" || lk == "last-modified" {
                        continue
                }
                for _, v := range vs {
                        h.Add(k, v)
                }
        }

        // THE REDIRECT REWRITE (§6.4): same-host Locations stay inside the app.
        if resp.StatusCode >= 300 && resp.StatusCode < 400 {
                if loc := resp.Header.Get("Location"); loc != "" {
                        if rewritten := p.rewriteLocation(loc); rewritten != "" {
                                h.Set("Location", rewritten)
                        }
                }
        }

        // The cache stamp: explicit upstream Cache-Control wins (immutable
        // hashed assets keep their max-age); absent → never heuristic.
        if h.Get("Cache-Control") == "" && h.Get("Expires") == "" {
                h.Set("Cache-Control", cacheStamp(r.URL.Path))
        }

        if r.Method == http.MethodHead || resp.StatusCode == http.StatusNoContent ||
                resp.StatusCode == http.StatusNotModified {
                w.WriteHeader(resp.StatusCode)
                return
        }

        // THE STAMPING PASS: HTML is buffered (bounded) and rewritten; the
        // island's whole app is non-HTML assets (CSS/JS/fonts) so the pages
        // are the only HTML on this path and they are small.
        if responseNeedsHTMLHandling(resp) && p.prefs != nil {
                // Read up to cap+1 bytes: ≤ cap means stampable, cap+1 means the
                // body is too large to buffer — it streams unstamped (the honest
                // degradation; no real page is that big).
                body, err := io.ReadAll(io.LimitReader(resp.Body, htmlStampCap+1))
                if err == nil && len(body) <= htmlStampCap {
                        out := p.stampHTML(body, r.URL.Path)
                        h.Del("Content-Length")
                        h.Set("Content-Length", strconv.Itoa(len(out)))
                        w.WriteHeader(resp.StatusCode)
                        _, _ = w.Write(out)
                        return
                }
                // Too large (or a mid-read failure): deliver what was read and
                // stream the remainder unstamped — the total length the upstream
                // declared still holds.
                w.WriteHeader(resp.StatusCode)
                if len(body) > 0 {
                        _, _ = w.Write(body)
                }
                p.streamBody(w, resp.Body)
                return
        }

        w.WriteHeader(resp.StatusCode)
        p.streamBody(w, resp.Body)
}

// streamBody is the S07 streamed copy with periodic flushes, extracted so
// the stamping pass and the plain path share one implementation.
func (p *Proxy) streamBody(w http.ResponseWriter, body io.Reader) {
        buf := make([]byte, 32<<10)
        flusher, _ := w.(http.Flusher)
        for {
                n, rerr := body.Read(buf)
                if n > 0 {
                        if _, werr := w.Write(buf[:n]); werr != nil {
                                return // the WebView went away
                        }
                        if flusher != nil {
                                flusher.Flush()
                        }
                }
                if rerr == io.EOF {
                        return
                }
                if rerr != nil {
                        return // a mid-stream upstream failure: the delivered prefix is
                        // the WebView's to show; nothing more can be written.
                }
        }
}
