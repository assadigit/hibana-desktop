package router

// pages.go — the S08 bundled gateway pages (spec §6.4 + §15A S08): the
// REAL offline page (replacing S07's stand-in), the blocklist's "Available
// on the web only" page, and the gateway sign-in card. They live as Go
// consts (the S07 stand-in's pattern) rather than frontend/ files because
// frontend/dist is the CHECKSUMMED island (sync-island.mjs's gate — the
// 58-file pin) and desktop-only bytes must never touch it; a deviation
// recorded in PROGRESS.md. Every page is self-contained (inline styles
// from the app's tokens), EN + FA, no external request, no bridge call.

import "context"

// LoginFunc performs the sign-in behind /__signin: main.go wires the
// bridge's Login — the FULL app ritual (the api.Client POST, the Go jar's
// Set-Cookie capture, session.bin persistence, the authed state, the sync
// engine's session), not a bare cookie capture.
type LoginFunc func(ctx context.Context, login, password string) (ok bool, message string)

// SignInPath is the card's POST target, answered on both mounts (the
// loopback: token-gated; the asset chain: wails.localhost is only
// resolvable inside the WebView).
const SignInPath = "/__signin"

// offlinePage is §6.2 point 6 / §6.4's offline page: never a browser
// error page. The exit check drives it with the upstream dead; the banner
// script on gateway pages is the in-page strip version of the same
// message.
const offlinePage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Hibana — offline</title>
<style>
:root{--bg:#141413;--bg-soft:#1f1e1c;--text:#EDEDEC;--muted:#9C9C9B;--line:#34322f;--accent:#d97757}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:var(--bg);
color:var(--text);display:flex;min-height:100vh;align-items:center;justify-content:center}
main{max-width:34rem;margin:2rem;padding:2rem;background:var(--bg-soft);border:1px solid var(--line);
border-radius:.75rem;text-align:center}
h1{font-size:1.35rem;margin:0 0 .5rem}
p{margin:.4rem 0;color:var(--muted)}
p.fa{color:var(--text)}
.actions{display:flex;gap:.75rem;justify-content:center;margin-top:1.25rem;flex-wrap:wrap}
a,button{display:inline-block;padding:.6rem 1.2rem;border-radius:.5rem;border:1px solid var(--line);
background:#3a3a38;color:var(--text);text-decoration:none;font:inherit;cursor:pointer}
a.primary,button.primary{background:var(--accent);border-color:var(--accent);color:#fff}
[dir=rtl] .actions{direction:rtl}
</style></head>
<body><main>
<h1>This page needs the internet</h1>
<p>The Hibana server is unreachable right now. Nothing was lost — your offline
areas keep working and this page reloads itself when the connection returns.</p>
<p dir="rtl" lang="fa">این صفحه به اینترنت نیاز دارد. چیزی از دست نرفته — بخش‌های آفلاین کار می‌کنند و با بازگشت اینترنت همین صفحه دوباره بارگذاری می‌شود.</p>
<div class="actions">
<button class="primary" onclick="location.reload()">Retry</button>
<a href="/kanban">Open Kanban</a>
</div>
</main></body></html>`

// blockedPage is §6.4's D6 exclusion answer: the desktop app deliberately
// does not carry the admin console or the web clipper; the button is a
// plain link (opening the SYSTEM browser for external links is S09's
// package — recorded).
const blockedPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Available on the web only</title>
<style>
:root{--bg:#141413;--bg-soft:#1f1e1c;--text:#EDEDEC;--muted:#9C9C9B;--line:#34322f;--accent:#d97757}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:var(--bg);
color:var(--text);display:flex;min-height:100vh;align-items:center;justify-content:center}
main{max-width:34rem;margin:2rem;padding:2rem;background:var(--bg-soft);border:1px solid var(--line);
border-radius:.75rem;text-align:center}
h1{font-size:1.25rem;margin:0 0 .5rem}
p{margin:.4rem 0;color:var(--muted)}
p.fa{color:var(--text)}
p#linkline{display:none;word-break:break-all}
button.open{display:none;margin-top:1.25rem;padding:.6rem 1.2rem;border:0;border-radius:.5rem;
background:var(--accent);color:#fff;font:inherit;font-weight:600;cursor:pointer}
a.back{display:inline-block;margin-top:1.25rem;padding:.6rem 1.2rem;border-radius:.5rem;
border:1px solid var(--line);background:#3a3a38;color:var(--text);text-decoration:none}
</style></head>
<body><main>
<h1>Available on the web only</h1>
<p>This part of Hibana (the admin console / the web clipper) is a browser
tool — the desktop app does not include it.</p>
<p dir="rtl" lang="fa">این بخش هیبانا (کنسول مدیریت / کلیپر وب) مخصوص مرورگر است و در نسخهٔ دسکتاپ قرار ندارد.</p>
<p id="linkline"></p>
<button class="open" id="openbtn" type="button">Open in your browser</button>
<br>
<a class="back" href="/kanban">Back to Kanban</a>
</main>
<script>
// S09: the Open-in-browser button is REAL now — the same external-links
// route the injected script uses (/__extopen + the router's wired
// BrowserOpenURL). A plain navigation GET on /__extopen is allowed for
// this page's button (fetch-less, the page is a bundled const with no
// other JS surface).
try{
  var want=(location.search.match(/[?&]url=([^&]+)/)||[])[1];
  if(want){want=decodeURIComponent(want);
    var l=document.getElementById('linkline');
    l.style.display='block';
    l.textContent=want;
    var b=document.getElementById('openbtn');
    b.style.display='inline-block';
    b.onclick=function(){
      var q='/__extopen?url='+encodeURIComponent(want);
      // POST via fetch when available; the query carries the URL either way.
      try{fetch(q,{method:'POST'}).catch(function(){});}catch(e){}
    };
  }
}catch(e){}
</script>
</body></html>`

// signInCard is §6.4's auth surface for gateway pages: an upstream 401 or
// a login-redirect on a page navigation serves this card instead. The
// form POSTs /__signin (the bridge's full login ritual behind it); on
// success the page reloads — the now-authed gateway request re-renders.
// S09 adds §6.4's sign-in card links: signup (invite-code account
// creation) and password reset are gateway pages reached from the card
// (spec §7 rows 2-3: "Reachable from the sign-in card").
const signInCard = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sign in — Hibana</title>
<style>
:root{--bg:#141413;--bg-soft:#1f1e1c;--text:#EDEDEC;--muted:#9C9C9B;--line:#34322f;--accent:#d97757}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:var(--bg);
color:var(--text);display:flex;min-height:100vh;align-items:center;justify-content:center}
main{max-width:26rem;width:100%;margin:2rem;padding:2rem;background:var(--bg-soft);
border:1px solid var(--line);border-radius:.75rem}
h1{font-size:1.25rem;margin:0 0 1rem;text-align:center}
label{display:block;margin:.9rem 0 .25rem;font-size:.9rem;color:var(--muted)}
input{width:100%;box-sizing:border-box;padding:.65rem .75rem;border-radius:.5rem;
border:1px solid var(--line);background:var(--bg);color:var(--text);font:inherit}
input:focus{outline:2px solid var(--accent);outline-offset:-1px}
#err{color:#e5a4a0;font-size:.9rem;min-height:1.3em;margin:.75rem 0 0;text-align:center}
button{width:100%;margin-top:1.1rem;padding:.7rem;border:0;border-radius:.5rem;
background:var(--accent);color:#fff;font:inherit;font-weight:600;cursor:pointer}
button[disabled]{opacity:.6;cursor:default}
p.sub{margin:.9rem 0 0;font-size:.85rem;color:var(--muted);text-align:center}
p.links{margin:.4rem 0 0;font-size:.85rem;text-align:center}
p.links a{color:var(--accent);text-decoration:none;margin:0 .4rem}
</style></head>
<body><main>
<h1>Sign in to Hibana</h1>
<p class="sub" dir="rtl" lang="fa">ورود به هیبانا</p>
<form id="f" autocomplete="on">
<label for="login">Email or username</label>
<input id="login" name="login" type="text" autocomplete="username" required>
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required>
<p id="err"></p>
<button id="go" type="submit">Sign in</button>
</form>
<p class="links">
<a href="/signup.html">Create account</a>·
<a href="/reset.html">Forgot password?</a>
</p>
<p class="links" dir="rtl" lang="fa">
<a href="/signup.html" lang="fa">ساخت حساب</a>·
<a href="/reset.html" lang="fa">فراموشی رمز؟</a>
</p>
</main>
<script>
var f=document.getElementById('f'),go=document.getElementById('go'),err=document.getElementById('err');
f.addEventListener('submit',function(ev){
  ev.preventDefault();
  go.disabled=true;err.textContent='';
  // S10 (the live-probe fix): the fetch target is SignInPath verbatim — the
  // S08 form built '/'+SignInPath, which (SignInPath starting with '/')
  // made the URL PROTOCOL-RELATIVE ('//__signin' -> the HOST '__signin') and
  // the card's POST never worked in a real browser; only Go-level tests
  // ever drove /__signin, so nothing caught it until the live probes.
  fetch('` + SignInPath + `',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({login:document.getElementById('login').value,
      password:document.getElementById('password').value})})
  .then(function(r){return r.json().then(function(j){return {ok:r.ok,j:j}})})
  .then(function(res){
    if(res.ok){
      // S10: the reload target. When the card was reached through the web's
      // own /login.html?next=<path> bounce (the boot guard's client-side 401
      // redirect), a bare reload would re-serve the CARD at /login.html
      // forever — restore the page the user was actually on instead. The
      // next param is validated as a same-app path (leading '/', never
      // protocol-relative — the open-redirect guard).
      var next='';
      try{next=decodeURIComponent((location.search.match(/[?&]next=([^&]+)/)||[])[1]||'');}catch(e){}
      if(next&&next.charAt(0)==='/'&&next.indexOf('//')!==0){location.replace(next);}
      else{location.reload();}
      return;}
    go.disabled=false;
    err.textContent=(res.j&&res.j.message)?res.j.message:'Sign-in failed — try again.';
  })
  .catch(function(){go.disabled=false;
    err.textContent='Sign-in failed — the app may be offline.';});
});
</script>
</body></html>`

// blockedAPIBody is the JSON shape for blocked /api/admin/* calls (a page
// that fetches an admin endpoint gets a parseable error, not HTML).
const blockedAPIBody = `{"error":"desktop_blocked","message":"Available on the web only."}`
