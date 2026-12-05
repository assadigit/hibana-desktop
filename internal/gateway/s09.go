package gateway

// s09.go — the S09 serve-time injections (spec §6.4's user-facing edges):
//
//   - THE EXTERNAL-LINKS SCRIPT (s09Script): any host other than the base
//     URL opens in the SYSTEM browser, never inside the app. wails v2.17.0
//     registers NO NewWindowRequested handler and exposes no
//     navigation-start cancel (module-verified — RECON §11), so the only
//     interception point BEFORE the WebView leaves the loopback origin is
//     page JS. The script takes cross-host http/https link clicks and
//     window.open calls, preventDefaults them, and posts the URL to the
//     ROUTER's /__extopen route (same-origin — token-authorized through the
//     Referer arm exactly like every other gateway fetch); the router calls
//     the wired OpenURL (main.go: wails runtime.BrowserOpenURL — the
//     system browser). Plain left clicks only (modified clicks keep the
//     browser's own handling); same-origin and non-http(s) links pass
//     through untouched.
//
//   - THE DROP GUARD (the same script): mirrors wails v2.17.0's own
//     draganddrop.js behavior (module source) for the loopback pages the
//     wails runtime JS never reaches: dragover/dragleave/drop events whose
//     dataTransfer carries "Files" are ALWAYS preventDefault'd — external
//     file drags can never navigate the WebView to a file:// URL, while
//     the web app's own drop zones still receive their drop events (the
//     guard listens on window without capture and never stops
//     propagation). The absolute-path delivery Go-side (wails'
//     postMessageWithAdditionalObjects 'file:drop:' gate) is NOT wired
//     here: the wails web-message gate origin-checks the sender
//     (frontend.go validBindingOrigin) and the loopback origin is not in
//     the allowed list — widening BindingsAllowedOrigins would hand the
//     server's page JS direct bridge/IPC access, the exact trust wall F1
//     keeps (decision 37, RECON §11). The app's drop zones read
//     dataTransfer.files natively (Chromium delivers File objects on real
//     drops — they work unchanged).
//
//   - THE DESKTOP SETTINGS CARD (desktopSettingsCard): the §15A S09 row's
//     Desktop settings card on the web settings page — a section in the
//     page's OWN card vocabulary (class="card settings-section") that
//     points at the desktop app's real settings surface (the Kanban
//     toolbar's gear — Sync, updates, GitHub access, appearance, language;
//     the island's desktop-settings.js, v0.1.17+) and carries the rail
//     link to /kanban (the island handoff — also the rail probe's entry).

import (
	"bytes"
	"strings"
)

// s09Script is the injected <script> every gateway page carries: the
// external-links interceptor + the file-drop guard. Self-contained, no
// dependencies, fail-open (a page without window.chrome or any of the APIs
// simply never trips the interceptors).
func s09Script() []byte {
	return []byte(`<script>` + extLinksJS + dropGuardJS + `</script>`)
}

const extLinksJS = `
(function(){
  if (window.__hibanaExtLinks) return; window.__hibanaExtLinks = true;
  function openExternal(u){
    try { fetch('/__extopen?url=' + encodeURIComponent(u), {method:'POST'}).catch(function(){}); } catch(e) {}
  }
  function isExternal(u){
    try {
      var a = new URL(u, location.href);
      if (a.protocol !== 'http:' && a.protocol !== 'https:') return false;
      return a.origin !== location.origin;
    } catch(e) { return false; }
  }
  // Cross-host link clicks (target=_blank included — the preventDefault
  // runs before any new-window request starts) never navigate the WebView.
  document.addEventListener('click', function(ev){
    if (ev.defaultPrevented || ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) return;
    var a = ev.target && ev.target.closest ? ev.target.closest('a[href]') : null;
    if (!a) return;
    var href = a.getAttribute('href');
    if (!href) return;
    var u;
    try { u = new URL(href, location.href); } catch(e) { return; }
    if ((u.protocol !== 'http:' && u.protocol !== 'https:') || u.origin === location.origin) return;
    ev.preventDefault();
    openExternal(u.href);
  }, true);
  // window.open to another host: no WebView2 popup path is wanted — the
  // system browser takes it (a null return matches the blocked-popup shape).
  var wo = window.open;
  window.open = function(u){
    if (u && isExternal(u)) { openExternal(String(u)); return null; }
    return wo ? wo.apply(window, arguments) : null;
  };
})();
`

const dropGuardJS = `
(function(){
  if (window.__hibanaDropGuard) return; window.__hibanaDropGuard = true;
  function hasFiles(e){
    try { return e.dataTransfer && e.dataTransfer.types && Array.prototype.indexOf.call(e.dataTransfer.types, 'Files') >= 0; } catch(err) { return false; }
  }
  ['dragover','dragleave','drop'].forEach(function(kind){
    window.addEventListener(kind, function(e){
      if (!hasFiles(e)) return;
      // ALWAYS preventDefault for external file drops — no accidental
      // file:// navigation (wails' own draganddrop.js behavior, mirrored).
      if (kind === 'dragover') { e.preventDefault(); e.dataTransfer.dropEffect = 'copy'; }
      if (kind === 'drop') { e.preventDefault(); }
    });
  });
})();
`

// desktopSettingsCard is the §15A S09 Desktop settings card injected into
// /settings.html only — the page's own section vocabulary, EN/FA per the
// serve-time language. The desktop app's settings are the island's gear
// dialog (frontend/dist/js/desktop-settings.js — the checksummed island's
// own surface, untouched); this card is the signpost on the web settings
// page that the desktop surfaces live there, with the /kanban rail link
// (the island handoff) as the one-click path.
func desktopSettingsCard(lang string) []byte {
	var b strings.Builder
	b.WriteString(`<section class="card settings-section" id="hibana-desktop-card">`)
	if lang == "fa" {
		b.WriteString(`<h3>هیبانا دسکتاپ</h3>`)
		b.WriteString(`<p class="muted small">تنظیمات دسکتاپ (همگام‌سازی، به‌روزرسانی برنامه، دسترسی گیت‌هاب، ظاهر و زبان) در نمای کانبان قرار دارد — دکمه چرخ‌دنده نوار ابزار.</p>`)
		b.WriteString(`<div class="row wrap"><a class="btn" href="/kanban">باز کردن کانبان</a></div>`)
	} else {
		b.WriteString(`<h3>Hibana desktop</h3>`)
		b.WriteString(`<p class="muted small">The desktop app's own settings — sync, app updates, GitHub access, appearance and language — live on the Kanban view's toolbar gear.</p>`)
		b.WriteString(`<div class="row wrap"><a class="btn" href="/kanban">Open Kanban</a></div>`)
	}
	b.WriteString(`</section>`)
	return []byte(b.String())
}

// injectBeforeBodyClose splices content right before </body> (the settings
// card rides at the page's end with the page's other cards). Fail-open: no
// </body> → bytes as-is.
func injectBeforeBodyClose(body, content []byte) []byte {
	if len(content) == 0 {
		return body
	}
	i := bytes.LastIndex(body, []byte("</body>"))
	if i < 0 {
		return body
	}
	out := make([]byte, 0, len(body)+len(content))
	out = append(out, body[:i]...)
	out = append(out, content...)
	out = append(out, body[i:]...)
	return out
}
