package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
)

func newBridge(t *testing.T) (*API, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A minimal API echo: 200 {ok} + the ETag contract.
		if r.Header.Get("Accept") != "application/json" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("ETag", `W/"bridge"`)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return New(c, "0.1.0-test", "e6661c8"), srv
}

func TestBridgeAllowLists(t *testing.T) {
	a, _ := newBridge(t)

	// Method allow-list.
	if _, err := a.Request("TRACE", "/api/x", ""); err == nil {
		t.Fatal("TRACE must be rejected")
	}
	// Path allow-list: only /api/… (the media file route lives under it too).
	if _, err := a.Request("GET", "/etc/passwd", ""); err == nil {
		t.Fatal("non-API path must be rejected")
	}
	if _, err := a.Request("GET", "https://evil.example/api/x", ""); err == nil {
		t.Fatal("absolute URL must be rejected")
	}
	if _, err := a.Request("GET", "/api/../../secret", ""); err == nil {
		t.Fatal("traversal must be rejected")
	}
	if _, err := a.Request("GET", "/api/ping\r\nX-Injected: 1", ""); err == nil {
		t.Fatal("CRLF must be rejected")
	}
	// The size cap (7MB — the server's own 413 boundary).
	if _, err := a.Request("POST", "/api/x", makeBody(maxBridgeBody+1)); err == nil {
		t.Fatal("oversized body must be rejected")
	}
	// A legit call passes through and carries the ETag.
	res, err := a.Request("GET", "/api/projects/p1/devboard", "")
	if err != nil {
		t.Fatalf("legit call: %v", err)
	}
	if res.Status != 200 || res.ETag != `W/"bridge"` {
		t.Fatalf("bridge response: %+v", res)
	}
	var wire map[string]any
	if json.Unmarshal([]byte(res.Body), &wire) != nil || wire["ok"] != true {
		t.Fatalf("body lost across the bridge: %q", res.Body)
	}
}

func TestBridgeStatusErrorFlowsAsStatus(t *testing.T) {
	// The island's err.status branching must survive: a 404 comes back as a
	// JS-visible {status:404}, not a rejected promise.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"error":"not_found"}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	a := New(c, "v", "r")
	res, err := a.Request("GET", "/api/projects/p1/devboard", "")
	if err != nil {
		t.Fatalf("404 must flow as a response, not an error: %v", err)
	}
	if res.Status != 404 {
		t.Fatalf("status lost: %+v", res)
	}
}

func TestAppInfoStamps(t *testing.T) {
	a, _ := newBridge(t)
	info := a.AppInfo()
	if info.Version != "0.1.0-test" || info.WebRef != "e6661c8" {
		t.Fatalf("stamps lost: %+v", info)
	}
}

// ---------------------------------------------------------------------------
// The §5.5 login surface (guide §5.5 — the island-rendered login card).
// ---------------------------------------------------------------------------

// loginFake implements exactly the two endpoints Login touches, with the
// shapes the live probe verified on prod: 200 + Set-Cookie __Host-hibana_session
// on success; 401 {"error":"invalid_credentials"} on a wrong password; the
// Me payload as /api/auth/me serves it.
func loginFake(t *testing.T) (*httptest.Server, *auth.MemStore, *API) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			var body struct {
				Login    string `json:"login"`
				Password string `json:"password"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Login == "user@example.com" && body.Password == "pw" {
				w.Header().Set("Set-Cookie", api.SessionCookie+"=tok-1; Path=/; Secure; HttpOnly; SameSite=Lax")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"ok":true}`))
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_credentials"}`))
		case "/api/auth/recover/request":
			// The OTP channel's first step (0076): the server answers the
			// SAME generic {ok:true} whether or not the account exists —
			// the fake never branches on the address (the no-enumeration
			// contract the desktop must not subvert).
			var body struct {
				Email string `json:"email"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Email == "" || !strings.Contains(body.Email, "@") {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_input"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/auth/recover/confirm":
			// The ONE-STEP form: the code "123456" + an 8+ password → the
			// server has burned the code, swapped the password and
			// Set-Cookie'd a FRESH session (the auto-login contract);
			// anything else is the ONE generic 400 invalid_code.
			var body struct {
				Email    string `json:"email"`
				Code     string `json:"code"`
				Password string `json:"password"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Code == "123456" && len(body.Password) >= 8 {
				w.Header().Set("Set-Cookie", api.SessionCookie+"=tok-2; Path=/; Secure; HttpOnly; SameSite=Lax")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"ok":true}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_code"}`))
		case "/api/auth/me":
			ck, err := r.Cookie(api.SessionCookie)
			if err != nil || ck.Value == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			_, _ = w.Write([]byte(`{"user":{"id":"u1","username":"user","email":"user@example.com","role":"member","language_pref":"fa","calendar_pref":"gregorian"}}`))
		case "/api/auth/logout":
			// The web app's own contract (routes/auth.ts:165): a live cookie
			// clears; no cookie → 401 (the "already dead" branch the bridge
			// treats as the wanted end state).
			ck, err := r.Cookie(api.SessionCookie)
			if err != nil || ck.Value == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			w.Header().Set("Set-Cookie", api.SessionCookie+"=; Path=/; Max-Age=0")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/ping":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
		}
	}))
	t.Cleanup(srv.Close)
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	a := New(c, "0.1.1-test", "e6661c8")
	st := &auth.MemStore{}
	a.SetSessionStore(st)
	return srv, st, a
}

func TestLoginHappyPath(t *testing.T) {
	_, st, a := loginFake(t)
	hooked := make(chan *api.MeUser, 1)
	a.SetOnLogin(func(u *api.MeUser) { hooked <- u })

	res, err := a.Login("user@example.com", "pw")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if !res.OK || res.User == nil || res.User.Email != "user@example.com" || res.User.LanguagePref != "fa" {
		t.Fatalf("login result: %+v", res)
	}
	// The live snapshot flips (the served index.html injection + __hibanaMe feed).
	snap := a.AuthState()
	if !snap.Authenticated || snap.User == nil || snap.User.LanguagePref != "fa" {
		t.Fatalf("AuthState after login: %+v", snap)
	}
	// The session persisted (survives restarts; 0600 FileStore in the shell).
	tok, _ := st.LoadSession()
	if tok != "tok-1" {
		t.Fatalf("persisted session token: %q", tok)
	}
	// The post-login hook fired with the identity.
	select {
	case u := <-hooked:
		if u.Email != "user@example.com" {
			t.Fatalf("hook identity: %+v", u)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("onLogin hook did not fire")
	}
}

func TestLoginWrongCredentialsIsAResultNotAnError(t *testing.T) {
	_, st, a := loginFake(t)
	res, err := a.Login("user@example.com", "wrong-password")
	if err != nil {
		t.Fatalf("auth failures must resolve (the card branches on res), not reject: %v", err)
	}
	if res.OK || res.Code != "invalid_credentials" || res.Message == "" {
		t.Fatalf("login result: %+v", res)
	}
	if a.AuthState().Authenticated {
		t.Fatal("state must stay unauthenticated on failure")
	}
	if tok, _ := st.LoadSession(); tok != "" {
		t.Fatal("no session may persist on a failed login")
	}
}

func TestLoginValidationAndTransport(t *testing.T) {
	_, _, a := loginFake(t)
	if _, err := a.Login("", ""); err == nil {
		t.Fatal("empty credentials must reject")
	}
	if _, err := a.Login("   user@example.com   ", "pw"); err != nil {
		t.Fatalf("login input is trimmed: %v", err)
	}
	// Transport-level failure → rejected promise (the card's can't-reach branch).
	c, _ := api.New("http://127.0.0.1:1") // nothing listens
	b := New(c, "v", "r")
	if _, err := b.Login("user@example.com", "pw"); err == nil {
		t.Fatal("unreachable host must reject, not resolve")
	}
}

func TestRequest401ReopensTheLoginCard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	a := New(c, "v", "r")
	a.SetAuthed(&api.Me{User: api.MeUser{ID: "u1", Email: "user@example.com"}}, true)
	reasons := make(chan string, 8)
	a.SetOnAuthLost(func(reason string) { reasons <- reason })

	if !a.AuthState().Authenticated {
		t.Fatal("precondition: authed")
	}
	res, err := a.Request("GET", "/api/projects/p1/devboard", "")
	if err != nil {
		t.Fatalf("401 flows as a response: %v", err)
	}
	if res.Status != 401 {
		t.Fatalf("status: %+v", res)
	}
	select {
	case r := <-reasons:
		if r != "island-401" {
			t.Fatalf("auth-lost reason: %q", r)
		}
	default:
		t.Fatal("the island 401 must fire the auth-lost notifier")
	}
	if a.AuthState().Authenticated {
		t.Fatal("state must flip to unauthenticated")
	}
	// Idempotent: an already-dead session never spams the event.
	a.NotifyAuthLost("again")
	select {
	case <-reasons:
		t.Fatal("a second notify on a dead session must be silent")
	default:
	}
}

func TestAwaitReloginWakesOnLogin(t *testing.T) {
	_, _, a := loginFake(t)
	dead := make(chan error, 1)
	go func() { dead <- a.AwaitRelogin(context.Background()) }()
	// Wait for the waiter to register before logging in.
	for i := 0; i < 400; i++ {
		a.mu.Lock()
		n := len(a.reloginWaiters)
		a.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := a.Login("user@example.com", "pw"); err != nil {
		t.Fatalf("login: %v", err)
	}
	select {
	case err := <-dead:
		if err != nil {
			t.Fatalf("AwaitRelogin must resolve nil on Login: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AwaitRelogin did not wake on Login")
	}
}

func TestAwaitReloginHonorsContext(t *testing.T) {
	_, _, a := loginFake(t)
	ctx, cancel := context.WithCancel(context.Background())
	dead := make(chan error, 1)
	go func() { dead <- a.AwaitRelogin(ctx) }()
	for i := 0; i < 400; i++ {
		a.mu.Lock()
		n := len(a.reloginWaiters)
		a.mu.Unlock()
		if n == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-dead:
		if err == nil {
			t.Fatal("a cancelled wait must return an error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AwaitRelogin did not observe the context")
	}
}

func TestRollingSessionRefreshPersists(t *testing.T) {
	_, st, a := loginFake(t)
	if _, err := a.Login("user@example.com", "pw"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if tok, _ := st.LoadSession(); tok != "tok-1" {
		t.Fatalf("initial persist: %q", tok)
	}
	// The server re-Set-Cookies on use (30-day rolling): the jar updates…
	a.client.SetSessionToken("tok-2")
	// …and the next successful Request persists the new token.
	if _, err := a.Request("GET", "/api/ping", ""); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if tok, _ := st.LoadSession(); tok != "tok-2" {
		t.Fatalf("rolling refresh not persisted: %q", tok)
	}
}

// makeBody builds a deterministic oversized string without pulling in strings.
func makeBody(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}

// ---------------------------------------------------------------------------
// The 0076 recovery surface (the OTP channel's desktop half — the house-rule
// twin of the web feature): the two recover bindings, mirroring the three
// Login tests' shapes above.
// ---------------------------------------------------------------------------

func TestRecoverRequestHappyPathAndValidation(t *testing.T) {
	_, st, a := loginFake(t)
	// The generic ok — no cookie, no state change (the request step only mints).
	res, err := a.RecoverRequest("user@example.com")
	if err != nil {
		t.Fatalf("recover request: %v", err)
	}
	if !res.OK || res.Code != "" {
		t.Fatalf("recover request result: %+v", res)
	}
	if a.AuthState().Authenticated {
		t.Fatal("the request step must never sign in")
	}
	if tok, _ := st.LoadSession(); tok != "" {
		t.Fatal("the request step must never persist a session")
	}
	// Input is trimmed; empty rejects as a Go error (the card validates first).
	if _, err := a.RecoverRequest("   user@example.com   "); err != nil {
		t.Fatalf("recover request input is trimmed: %v", err)
	}
	if _, err := a.RecoverRequest(""); err == nil {
		t.Fatal("empty email must reject")
	}
}

func TestRecoverRequestServerShapesAreResultsNotErrors(t *testing.T) {
	// The server-shaped failures (429 rate-limited, 502 email provider down)
	// resolve {ok:false, code, message} — the card branches; transport rejects.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/recover/request" {
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":"rate_limited"}`))
	}))
	defer srv.Close()
	c, _ := api.New(srv.URL)
	a := New(c, "v", "r")
	res, err := a.RecoverRequest("user@example.com")
	if err != nil {
		t.Fatalf("a rate-limited recover request must resolve, not reject: %v", err)
	}
	if res.OK || res.Code != "rate_limited" || res.Message == "" {
		t.Fatalf("rate-limited result: %+v", res)
	}
	if a.AuthState().Authenticated {
		t.Fatal("state must stay unauthenticated on failure")
	}

	// Transport-level failure → rejected promise (the card's can't-reach branch).
	dead, _ := api.New("http://127.0.0.1:1") // nothing listens
	b := New(dead, "v", "r")
	if _, err := b.RecoverRequest("user@example.com"); err == nil {
		t.Fatal("unreachable host must reject, not resolve")
	}
}

func TestRecoverConfirmHappyPath(t *testing.T) {
	_, st, a := loginFake(t)
	hooked := make(chan *api.MeUser, 1)
	a.SetOnLogin(func(u *api.MeUser) { hooked <- u })

	res, err := a.RecoverConfirm("user@example.com", "123456", "brandnewpass99")
	if err != nil {
		t.Fatalf("recover confirm: %v", err)
	}
	if !res.OK || res.User == nil || res.User.Email != "user@example.com" || res.User.LanguagePref != "fa" {
		t.Fatalf("recover confirm result: %+v", res)
	}
	// The auto-login (Q5): the fresh session is ADOPTED exactly like Login's —
	// the live snapshot flips, the token persists, the post-login hook fires.
	snap := a.AuthState()
	if !snap.Authenticated || snap.User == nil || snap.User.LanguagePref != "fa" {
		t.Fatalf("AuthState after recover confirm: %+v", snap)
	}
	if tok, _ := st.LoadSession(); tok != "tok-2" {
		t.Fatalf("persisted session token: %q", tok)
	}
	select {
	case u := <-hooked:
		if u.Email != "user@example.com" {
			t.Fatalf("hook identity: %+v", u)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("onLogin hook did not fire")
	}
}

func TestRecoverConfirmWrongCodeIsAResultNotAnError(t *testing.T) {
	_, st, a := loginFake(t)
	res, err := a.RecoverConfirm("user@example.com", "000000", "brandnewpass99")
	if err != nil {
		t.Fatalf("the ONE generic confirm failure must resolve (the card branches on res), not reject: %v", err)
	}
	if res.OK || res.Code != "invalid_code" || res.Message == "" {
		t.Fatalf("recover confirm result: %+v", res)
	}
	if a.AuthState().Authenticated {
		t.Fatal("state must stay unauthenticated on a failed confirm")
	}
	if tok, _ := st.LoadSession(); tok != "" {
		t.Fatal("no session may persist on a failed confirm")
	}
}

func TestRecoverConfirmValidationAndTransport(t *testing.T) {
	_, _, a := loginFake(t)
	if _, err := a.RecoverConfirm("", "123456", "brandnewpass99"); err == nil {
		t.Fatal("empty email must reject")
	}
	if _, err := a.RecoverConfirm("user@example.com", "", "brandnewpass99"); err == nil {
		t.Fatal("empty code must reject")
	}
	if _, err := a.RecoverConfirm("user@example.com", "123456", ""); err == nil {
		t.Fatal("empty password must reject")
	}
	// Transport-level failure → rejected promise (the card's can't-reach branch).
	c, _ := api.New("http://127.0.0.1:1") // nothing listens
	b := New(c, "v", "r")
	if _, err := b.RecoverConfirm("user@example.com", "123456", "brandnewpass99"); err == nil {
		t.Fatal("unreachable host must reject, not resolve")
	}
}

// TestBridgeFreshAfterEngineSeededETag — THE S215 DOGFOOD REGRESSION, end to
// end at the bridge: the sync engine's pull rounds run on the SAME client and
// leave an If-None-Match cached for every board path (the engine's §8
// cheap-poll). The owner's report — "when i wanted to change project got
// this error: couldn't load - try again" — was the island's switcher GET
// hitting that cached validator: the server answered 304 and the board
// renderer, which holds no cached copy, threw on the non-ok status. The
// bridge is the INTERACTIVE transport: the same-path GET through it must
// come back the full 200 + body, every time, whatever the engine cached.
func TestBridgeFreshAfterEngineSeededETag(t *testing.T) {
	const boardPath = "/api/projects/p9/devboard"
	const etag = `W/"s215"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != boardPath {
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
			return
		}
		// http.ts:103-127 semantics: exact If-None-Match match → 304, else the
		// full 200 + validator.
		if inm := r.Header.Get("If-None-Match"); inm == etag {
			w.Header().Set("ETag", etag)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte(`{"project":{"id":"p9"},"tasks":[]}`))
	}))
	t.Cleanup(srv.Close)
	c, err := api.New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// 1) The engine's first pull seeds the validator (exactly what a sync
	//    round leaves in the shared client).
	if _, err := c.Request(ctx, http.MethodGet, boardPath, nil); err != nil {
		t.Fatalf("engine first pull: %v", err)
	}
	// 2) The engine's cheap re-poll 304s (its own contract — unchanged).
	if _, err := c.Request(ctx, http.MethodGet, boardPath, nil); err != api.ErrNotModified {
		t.Fatalf("engine re-poll must stay ErrNotModified, got %v", err)
	}

	// 3) THE BUG SCENARIO: the island's switcher GETs the same path through
	//    the bridge. Must be the full 200 + body — pre-fix this returned
	//    {status:304, body:""} and the board showed "Couldn't load the board".
	a := New(c, "0.1.4-dev", "e6661c8")
	res, err := a.Request("GET", boardPath, "")
	if err != nil {
		t.Fatalf("bridge switcher GET: %v", err)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("the island's interactive GET must be a full 200, got %+v", res)
	}
	var wire map[string]any
	if json.Unmarshal([]byte(res.Body), &wire) != nil || wire["project"] == nil {
		t.Fatalf("the island must receive the full board body, got %q", res.Body)
	}

	// 4) Repeat: even after the fresh 200 refreshed the validator, the NEXT
	//    switch (or any later island fetch of the same path) is still a 200.
	res2, err := a.Request("GET", boardPath, "")
	if err != nil || res2.Status != http.StatusOK {
		t.Fatalf("every interactive GET must stay 200, got err=%v %+v", err, res2)
	}
}

// TestLogoutRoundTrip — the v0.1.9 sign-out (the owner ask: "option of logout
// and enter with a new account"): a signed-in bridge resolves {ok:true} with
// the LOCAL account state fully gone — authed snapshot flipped (silently: no
// auth-required event, the island reloads into the gate), persisted session
// dropped, mirror-wipe hook fired — and the server session dead (a /me
// through the bridge 401s). A SECOND logout is a clean idempotent pass (the
// 401-already-dead branch resolves ok too).
func TestLogoutRoundTrip(t *testing.T) {
	_, st, a := loginFake(t)
	lost := 0
	a.SetOnAuthLost(func(reason string) { lost++ })
	if _, err := a.Login("user@example.com", "pw"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if !a.AuthState().Authenticated {
		t.Fatal("precondition: must be signed in")
	}
	wiped := make(chan struct{}, 1)
	a.SetOnLogout(func() error { wiped <- struct{}{}; return nil })

	res, err := a.Logout()
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	if !res.OK {
		t.Fatalf("logout result: %+v", res)
	}
	// The state flipped silently: NO auth-required event (the island reloads
	// into the login card on the JS side; the 401 watcher stays quiet below
	// the already-false state).
	if a.AuthState().Authenticated {
		t.Fatal("the state must be unauthenticated after logout")
	}
	if lost != 0 {
		t.Fatalf("logout must NOT fire the auth-required hook, fired %d", lost)
	}
	// The persisted session file is gone.
	if tok, _ := st.LoadSession(); tok != "" {
		t.Fatalf("the stored session survived logout: %q", tok)
	}
	// The mirror-wipe hook fired.
	select {
	case <-wiped:
	case <-time.After(2 * time.Second):
		t.Fatal("the onLogout hook did not fire")
	}
	// The server session died too: a /me through the bridge now 401s (and
	// the 401 watcher stays silent — the state is already unauthenticated).
	br, err := a.Request("GET", "/api/auth/me", "")
	if err != nil {
		t.Fatalf("Request after logout: %v", err)
	}
	if br.Status != http.StatusUnauthorized {
		t.Fatalf("/me after logout = %d, want 401", br.Status)
	}
	if lost != 0 {
		t.Fatalf("the post-logout 401 must stay silent (state already false), fired %d", lost)
	}

	// A re-login with a NEW account works on the same bridge (the asked
	// flow: sign out → the login card → enter a new account).
	res2, err := a.Login("user@example.com", "pw")
	if err != nil || !res2.OK || !a.AuthState().Authenticated {
		t.Fatalf("re-login after logout failed: %v %+v", err, res2)
	}

	// The second logout's server round-trip 401s (the server session just
	// died) — the wanted end state branch — and the local sign-out still
	// completes.
	res3, err := a.Logout()
	if err != nil || !res3.OK {
		t.Fatalf("the second (server-already-dead) logout must resolve ok: %v %+v", err, res3)
	}
	if a.AuthState().Authenticated {
		t.Fatal("the state must be unauthenticated after the second logout")
	}
}

// TestLogoutOfflineStillCompletes — the server round-trip is best-effort: a
// dead host must never block the LOCAL sign-out (an offline "Log out" still
// drops the cookie + the persisted session + flips the state).
func TestLogoutOfflineStillCompletes(t *testing.T) {
	c, _ := api.New("http://127.0.0.1:1") // nothing listens
	b := New(c, "v", "r")
	st := &auth.MemStore{}
	b.SetSessionStore(st)
	if err := st.SaveSession("tok-offline"); err != nil {
		t.Fatal(err)
	}
	b.SetAuthed(nil, false) // a session restored but the host is down: state stays seeded below
	b.SetAuthed(&api.Me{User: api.MeUser{ID: "u1", Email: "user@example.com"}}, true)

	res, err := b.Logout()
	if err != nil || !res.OK {
		t.Fatalf("an offline logout must resolve ok: %v %+v", err, res)
	}
	if b.AuthState().Authenticated {
		t.Fatal("the offline logout must still flip the state")
	}
	if tok, _ := st.LoadSession(); tok != "" {
		t.Fatal("the offline logout must still drop the persisted session")
	}
}

// TestLogoutWithoutSessionStore — the store hook is optional (nil = tests / a
// no-persistence run): the sign-out still completes.
func TestLogoutWithoutSessionStore(t *testing.T) {
	c, err := api.New("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	b := New(c, "v", "r") // NO SetSessionStore
	res, err := b.Logout()
	if err != nil || !res.OK {
		t.Fatalf("logout without a session store must resolve ok: %v %+v", err, res)
	}
}

// ---------------------------------------------------------------- Lane B ----

// fakeLocalRegistry is the Lane B seam's test double (the S15 local API
// registry shape): it owns exactly GET /api/projects and answers a marked
// body; every OTHER request falls through.
type fakeLocalRegistry struct {
	hits atomic.Int64
}

func (f *fakeLocalRegistry) Lookup(r *http.Request) (http.Handler, bool) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/projects" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			f.hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("ETag", `W/"local"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"projects":[],"served":"local"}`))
		}), true
	}
	return nil, false
}

// TestRequestLaneBFirst proves the bridge consults the registry BEFORE the
// network: an owned request is answered in-process (the live server is
// NEVER touched), an unowned one rides the client exactly as before.
func TestRequestLaneBFirst(t *testing.T) {
	a, _ := newBridge(t)

	// Without a registry: everything stays live (the pre-S15 behavior).
	resp, err := a.Request("GET", "/api/projects", "")
	if err != nil || resp.Status != 200 || !strings.Contains(resp.Body, `"ok":true`) {
		t.Fatalf("no registry: %+v %v", resp, err)
	}

	// With the registry: the owned GET answers LOCALLY — the server behind
	// newBridge would answer {"ok":true}; the marked body proves otherwise.
	reg := &fakeLocalRegistry{}
	a.SetLocalAPI(reg)
	resp, err = a.Request("GET", "/api/projects?sort=recent", "")
	if err != nil {
		t.Fatalf("local read: %v", err)
	}
	if resp.Status != 200 || !strings.Contains(resp.Body, `"served":"local"`) {
		t.Fatalf("the owned request must answer from the registry: %+v", resp)
	}
	if resp.ETag != `W/"local"` {
		t.Fatalf("the local validator must ride the bridge response: %q", resp.ETag)
	}
	if reg.hits.Load() != 1 {
		t.Fatalf("the registry handler ran %d times, want 1", reg.hits.Load())
	}

	// An UNOWNED request still rides the live client.
	resp, err = a.Request("GET", "/api/tags", "")
	if err != nil || resp.Status != 200 || !strings.Contains(resp.Body, `"ok":true`) {
		t.Fatalf("the unowned request must ride the client: %+v %v", resp, err)
	}
	if reg.hits.Load() != 1 {
		t.Fatalf("the registry must not have been consulted for /api/tags")
	}

	// A local 404 (the server's own error shape) flows to the island as a
	// status result, exactly like a live 404 does.
	a.SetLocalAPI(&laneB404Registry{})
	resp, err = a.Request("GET", "/api/projects", "")
	if err != nil || resp.Status != 404 || !strings.Contains(resp.Body, "not_found") {
		t.Fatalf("the local error shape must flow as a status: %+v %v", resp, err)
	}
}

// laneB404Registry owns /api/projects and answers the server's 404 shape.
type laneB404Registry struct{}

func (l *laneB404Registry) Lookup(r *http.Request) (http.Handler, bool) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/projects" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found"}`))
		}), true
	}
	return nil, false
}
