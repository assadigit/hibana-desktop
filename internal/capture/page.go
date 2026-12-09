package capture

import "strings"

// page.go — THE CAPTURE PAGE (§10.1): a self-contained Go const, the S08
// pages law (desktop-only bytes never touch the checksummed island —
// router/pages.go's pattern: inline styles from the app's own tokens, EN +
// FA together, logical CSS properties so RTL flips by itself, no external
// request, no bridge call). The router serves it at /__capture; the native
// window (window_windows.go) loads it from the F1 loopback origin, and
// every save rides the same wire the web pages use.
//
// THE FIRST-PAINT LAW: lang/dir/theme are stamped at SERVE time (the
// app's own stamping — no EN/LTR flash on a Farsi boot), and "system"
// resolves through the OS media query (no JS, no flash).
//
// THE ONE-KEY TOGGLE (§10.1): Tab cycles Idea → Sticky note → Sticky
// checklist → Idea; the chips render every state and are clickable for
// direct selection. Enter saves, Shift+Enter newline, Esc cancels. The
// box is focused on open (the focus-in-the-box law) — the native window
// owns the focus-return law on close.

// PageHTML builds the capture page with the serve-time stamps.
func PageHTML(lang, theme string) string {
	dir := "ltr"
	if lang == "fa" {
		dir = "rtl"
	}
	page := capturePage
	for _, r := range []struct{ marker, value string }{
		{"___LANG___", lang},
		{"___DIR___", dir},
		{"___THEME___", theme},
		{"___CLOSE___", CloseMessage},
	} {
		page = strings.ReplaceAll(page, r.marker, r.value)
	}
	return page
}

// capturePage — EN + FA, light + dark, no external bytes. The JS carries
// both dictionaries and picks by the stamped lang; the wire shapes are
// the web's own quick-capture payloads verbatim (capture.go's header).
const capturePage = `<!doctype html>
<html lang="___LANG___" dir="___DIR___" data-theme="___THEME___">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Hibana — capture</title>
<style>
:root{
  --bg:#E7E7E7; --soft:#F2F2F0; --text:#141414; --muted:#6B6B68; --line:#D4D4D4;
  --accent:#d97757; --accent-ink:#fff; --ok:#3a7d44; --err:#b3473f;
}
html[data-theme="claude-dark"]{
  --bg:#141413; --soft:#1f1e1c; --text:#EDEDEC; --muted:#9C9C9B; --line:#34322f;
}
html[data-theme="system"]{
  --bg:#E7E7E7; --soft:#F2F2F0; --text:#141414; --muted:#6B6B68; --line:#D4D4D4;
}
@media (prefers-color-scheme: dark){
  html[data-theme="system"]{
    --bg:#141413; --soft:#1f1e1c; --text:#EDEDEC; --muted:#9C9C9B; --line:#34322f;
  }
}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI','Vazirmatn',sans-serif;
  background:var(--bg);color:var(--text)}
main{display:flex;flex-direction:column;gap:.6rem;padding:1rem 1rem .7rem;min-height:100vh}
.chips{display:flex;gap:.4rem;flex-wrap:wrap}
button.chip{border:1px solid var(--line);background:var(--soft);color:var(--muted);
  font:inherit;font-size:.8rem;padding:.32rem .8rem;border-radius:2rem;cursor:pointer}
button.chip[aria-pressed="true"]{background:var(--accent);border-color:var(--accent);
  color:var(--accent-ink)}
#kinds{min-height:2rem}
#kinds.off{display:none}
#box{flex:1;resize:none;border:1px solid var(--line);border-radius:.6rem;background:var(--soft);
  color:var(--text);font:inherit;font-size:1rem;line-height:1.6;padding:.7rem .8rem;
  min-height:5.2rem;outline:none}
#box:focus{outline:2px solid var(--accent);outline-offset:-1px}
.foot{display:flex;justify-content:space-between;gap:.8rem;align-items:baseline;flex-wrap:wrap}
#hint{color:var(--muted);font-size:.72rem}
#state{font-size:.8rem;min-height:1.2em}
#state.ok{color:var(--ok);font-weight:600}
#state.err{color:var(--err)}
kbd{border:1px solid var(--line);border-radius:.3rem;padding:0 .28rem;font-size:.86em;
  background:var(--soft)}
@media (prefers-reduced-motion: no-preference){
  #state{transition:opacity .15s ease}
}
</style>
</head>
<body>
<main>
  <div class="chips" id="targets" role="group">
    <button class="chip" id="chip-idea" type="button"></button>
    <button class="chip" id="chip-sticky" type="button"></button>
  </div>
  <div class="chips off" id="kinds" role="group">
    <button class="chip" id="chip-note" type="button"></button>
    <button class="chip" id="chip-list" type="button"></button>
  </div>
  <textarea id="box" dir="auto" autofocus spellcheck="false"></textarea>
  <div class="foot">
    <span id="hint"></span>
    <span id="state" role="status" aria-live="polite"></span>
  </div>
</main>
<script>
(function(){
  'use strict';
  var fa = document.documentElement.lang === 'fa';
  var L = fa ? {
    idea: 'ایده', sticky: 'یادداشت چسبان', note: 'یادداشت', checklist: 'چک‌لیست',
    phIdea: 'ایده‌ات را اینجا بنویس… یک خط برای عنوان',
    phNote: 'یادداشت‌ات را بنویس…',
    phList: 'هر خط، یک کار…',
    hint: '<kbd>Enter</kbd> ذخیره · <kbd>Shift+Enter</kbd> خط جدید · <kbd>Esc</kbd> بستن · <kbd>Tab</kbd> تغییر',
    saved: 'ذخیره شد ✓', empty: 'اول چیزی بنویس',
    failed: 'ذخیره نشد — دوباره تلاش کن',
    signin: 'اول وارد هیبانا شو (برنامه را باز کن)، بعد دوباره این میان‌بر را بزن'
  } : {
    idea: 'Idea', sticky: 'Sticky note', note: 'Note', checklist: 'Checklist',
    phIdea: 'Write your idea… the first line is the title',
    phNote: 'Write your note…',
    phList: 'One task per line…',
    hint: '<kbd>Enter</kbd> save · <kbd>Shift+Enter</kbd> new line · <kbd>Esc</kbd> close · <kbd>Tab</kbd> switch',
    saved: 'Saved ✓', empty: 'Write something first',
    failed: 'Could not save — try again',
    signin: 'Sign in to Hibana first (open the app), then press the shortcut again'
  };

  var q = new URLSearchParams(location.search);
  var target = q.get('target') === 'sticky' ? 'sticky' : 'idea';
  var kind = q.get('kind') === 'list' ? 'list' : 'note';
  var box = document.getElementById('box');
  var state = document.getElementById('state');
  var kinds = document.getElementById('kinds');
  var chipIdea = document.getElementById('chip-idea');
  var chipSticky = document.getElementById('chip-sticky');
  var chipNote = document.getElementById('chip-note');
  var chipList = document.getElementById('chip-list');
  var saving = false;

  function render(){
    chipIdea.textContent = L.idea;
    chipSticky.textContent = L.sticky;
    chipNote.textContent = L.note;
    chipList.textContent = L.checklist;
    chipIdea.setAttribute('aria-pressed', String(target === 'idea'));
    chipSticky.setAttribute('aria-pressed', String(target === 'sticky'));
    chipNote.setAttribute('aria-pressed', String(kind === 'note'));
    chipList.setAttribute('aria-pressed', String(kind === 'list'));
    kinds.classList.toggle('off', target !== 'sticky');
    box.placeholder = target === 'idea' ? L.phIdea : (kind === 'list' ? L.phList : L.phNote);
    document.title = fa ? ('هیبانا — ' + (target === 'idea' ? L.idea : L.sticky))
      : ('Hibana — ' + (target === 'idea' ? L.idea : L.sticky));
  }

  function set(t, k){ target = t; kind = k; render(); box.focus(); }
  function cycle(){ // the Tab law: idea → sticky note → sticky checklist → idea
    if (target === 'idea') set('sticky', 'note');
    else if (kind === 'note') set('sticky', 'list');
    else set('idea', 'note');
  }

  chipIdea.addEventListener('click', function(){ set('idea', 'note'); });
  chipSticky.addEventListener('click', function(){ set('sticky', kind); });
  chipNote.addEventListener('click', function(){ set('sticky', 'note'); });
  chipList.addEventListener('click', function(){ set('sticky', 'list'); });

  function say(msg, cls){
    state.textContent = msg; state.className = cls || '';
  }

  function splitIdea(text){
    var t = text.replace(/^[ \t\r\n]+|[ \t\r\n]+$/g, '');
    var i = t.search(/[\r\n]/);
    if (i < 0) return { title: t, description: '' };
    var title = t.slice(0, i).replace(/[ \t\r\n]+$/g, '');
    var description = t.slice(i + 1).replace(/^[\s\r\n]+|[\s\r\n]+$/g, '');
    if (!title) { title = description; description = ''; }
    return { title: title, description: description };
  }

  function close(){
    try {
      if (window.chrome && window.chrome.webview && window.chrome.webview.postMessage) {
        window.chrome.webview.postMessage('___CLOSE___');
        return;
      }
    } catch (e) {}
    // The browser arm (the probe): the DOM records the close instead.
    document.body.setAttribute('data-closed', '1');
    window.dispatchEvent(new CustomEvent('capture:closed', { detail: { reason: 'done' } }));
  }

  function save(){
    if (saving) return;
    var text = box.value.trim();
    if (!text) { say(L.empty, 'err'); box.focus(); return; }
    saving = true;
    var id = (crypto.randomUUID) ? crypto.randomUUID() : '';
    var url, body;
    if (target === 'idea') {
      var parts = splitIdea(box.value);
      url = '/api/projects';
      body = { id: id, title: parts.title, description: parts.description, status: 'spark' };
    } else {
      url = '/api/notes';
      if (kind === 'list') {
        body = { id: id, kind: 'list', title: '', content: text };
      } else {
        body = { id: id, kind: 'note', content: text };
      }
    }
    fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body) })
      .then(function(r){
        if (r.ok) { say(L.saved, 'ok'); setTimeout(close, 450); return null; }
        if (r.status === 404) { say(L.signin, 'err'); return null; }
        say(L.failed, 'err');
        return null;
      })
      .catch(function(){ say(L.failed, 'err'); })
      .then(function(){ saving = false; box.focus(); });
  }

  box.addEventListener('keydown', function(e){
    if (e.key === 'Enter' && !e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey) {
      e.preventDefault(); save();
    } else if (e.key === 'Escape') {
      e.preventDefault(); close();
    } else if (e.key === 'Tab' && !e.ctrlKey && !e.altKey && !e.metaKey) {
      e.preventDefault(); cycle();
    }
  });

  // The focus-in-the-box law: focused at boot and after any click that
  // did not pick a chip.
  document.addEventListener('mouseup', function(e){
    if (e.target.closest && e.target.closest('button.chip')) return;
    box.focus();
  });

  document.getElementById('hint').innerHTML = L.hint;
  render();
  box.focus();
  // The probe/native handshake: the page announces its boot state.
  document.body.setAttribute('data-capture-ready', '1');
})();
</script>
</body></html>`
