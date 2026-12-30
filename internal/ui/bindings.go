// Package ui — the JS↔Go bridge (the Wails binding surface).
//
// THE BRIDGE IS AN API SURFACE (GO-DESKTOP-IMPLEMENTATION-GUIDE.md §4.4, hard
// rule 10). Every bound method is callable from the island's JS — and the
// island renders user-authored task titles, so the bridge must assume
// hostile input at the JS boundary even though the renderer is our own code:
//
//  1. The bound transport surface is exactly ONE method —
//     Request(method, path, body) — plus the read-only AppInfo getter.
//     NEVER generic file/system/exec bindings; the upload stream joins at M4
//     with the same discipline.
//  2. Request validates the method against an allow-list, the path against
//     the API prefix allow-list (/api/… — which contains the media file
//     route), and enforces the body size cap (the 5 MB upload ceiling is the
//     server's own; the bridge mirrors the server's 7 MB rejection boundary,
//     core.ts:468 — bigger bodies never cross the bridge).
//  3. Go never trusts island-supplied credentials — the cookie jar lives
//     Go-side only (auth package; DPAPI at rest per WINDOWS-PACKAGING-PLAN §8).
//     There is no method to set a cookie/token from JS, by design.
//
// THE LOGIN WINDOW EXCEPTION (guide §5.5 — the M2 pick landed: the
// island-rendered login card): the user's typed email/username + password
// cross the bridge exactly ONCE, for the Login round-trip (Go performs
// POST /api/auth/login and stores the Set-Cookie Go-side; the cookie value
// NEVER crosses back into JS). The password exists in memory only for that
// call — never logged, never stored (guide §5.1). AuthState is the read-only
// boot snapshot (the shell injects it into the served index.html so the login
// card's visibility resolves at first paint; it also feeds the island's
// window.__hibanaMe language hook, i18n.js:69-77).
package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"hibana/desktop/internal/api"
	"hibana/desktop/internal/auth"
	"hibana/desktop/internal/capture"
	hibanasync "hibana/desktop/internal/sync"
	"hibana/desktop/internal/update"
)

// maxBridgeBody mirrors the server's own rejection boundary: uploads are
// ≤5MB base64 and Content-Length >7MB is 413'd before parsing (core.ts:468).
// A body bigger than this never crosses the bridge.
const maxBridgeBody = 7 << 20

// reloginWaitCap bounds how long the outbox's 401-relogin-once rule (§10)
// waits for the user to sign back in before the op is held for the next
// drain round.
const reloginWaitCap = 10 * time.Minute

// logoutDeadline bounds Logout's best-effort server round-trip: a dead/unreachable
// host must never hang the confirm dialog for more than ten seconds — the LOCAL
// sign-out proceeds regardless (the cookie being dropped is invalid to the
// server anyway).
const logoutDeadline = 10 * time.Second

// BridgeResponse is what Request returns to JS (the desktop-shim's contract,
// guide §4.3): {status, body, etag}.
type BridgeResponse struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	ETag   string `json:"etag"`
}

// AppInfo carries the two version stamps (hard rule 9: both versions on
// every release — the desktop semver + the embedded web ref, -X stamped).
type AppInfo struct {
	Version string `json:"version"`
	WebRef  string `json:"webRef"`
}

// AuthInfo is the live session snapshot: the boot-time visibility signal for
// the login card (injected into the served index.html) + the identity feed
// for the island's window.__hibanaMe language hook (i18n.js:69-77).
type AuthInfo struct {
	Authenticated bool        `json:"authenticated"`
	User          *api.MeUser `json:"user,omitempty"`
}

// LoginResult is one sign-in attempt's wire result. Auth failures come back
// as {ok:false, code, message} with a NIL error so the login card can branch
// wrong-password vs suspended vs rate-limited without parsing Go error
// strings; a non-nil error means transport-level trouble (unreachable host),
// which the card reports as its own can't-reach message.
type LoginResult struct {
	OK      bool        `json:"ok"`
	Code    string      `json:"code,omitempty"`
	Message string      `json:"message,omitempty"`
	User    *api.MeUser `json:"user,omitempty"`
}

// LogoutResult is the sign-out's wire result — {ok:true} when the LOCAL
// account state is gone (the island reloads into the login card). The
// server round-trip is best-effort by design, so a transport failure never
// fails the result; only a Go-side validation error rejects, and Logout
// takes no arguments to validate.
type LogoutResult struct {
	OK bool `json:"ok"`
}

// API is the struct Wails binds into the WebView (window.go.<pkg>.API).
type API struct {
	client  *api.Client
	version string
	webRef  string

	mu     sync.Mutex
	authed bool
	me     *api.MeUser

	store      auth.Store // optional (nil = tests / no persistence)
	onLogin    func(me *api.MeUser)
	onAuthLose func(reason string)
	onLogout   func() error // optional (nil = tests): the shell's mirror wipe

	reloginWaiters []chan struct{}

	// lastPersisted tracks the session token as last written to the store so
	// the 30-day rolling refresh (the server re-Set-Cookies on use) survives
	// restarts without re-writing the file on every request.
	lastPersisted string

	// theme owns the desktop look preference (S216 — v0.1.5): the allow-list
	// (light | claude-dark | system, default system), the persist hook (the
	// mirror meta row ui.theme) + the change hook (the shell's hibana:theme
	// emit so the live document flips without a reload). See theme.go.
	theme themeState

	// LANE B (S15): the local API registry — the SAME Lookup the router
	// consults. When it owns a request (the kanban reads on a warm mirror,
	// the cached chrome trio), Request answers from the mirror IN-PROCESS
	// (local-first: the island's board render never waits on the network);
	// anything else rides the live client exactly as before. nil = no
	// registry wired (tests, or the mirror failed to open) — everything
	// stays live.
	local LocalLookup

	// THE MANUAL SYNC ROUND (S217 — v0.1.6): single-flight state + the two
	// hooks (runner + transition relay). See sync.go.
	syncMu   sync.Mutex
	syncBusy atomic.Bool
	syncRun  func(ctx context.Context, emit hibanasync.Emit) (hibanasync.RoundOutcome, error)
	syncEmit func(step, state, detail string)
	// S14: the sheet's engine (SyncStatus / RetryOutboxOp /
	// ResolveConflictAction ride it — one engine, one truth). See sync.go.
	syncEngine *hibanasync.Engine
	// THE M4 WAKE RELAY (offline-1to1 Phase 1): the loop's wake fn — the
	// SyncWake binding (desktop-wake.js's online/focus events) forwards the
	// kind string here; main.go wires it to loop.Wake. nil = the honest
	// not-wired verdict. See sync.go.
	syncWake func(kind string)

	// THE UPLOAD ROUND (guide §5.4 — the M4 ask, the owner's dogfood:
	// "it doesn't show whether it was successful or not"): the progress
	// relay + its lock. The transport itself is stateless (WriteStream);
	// only the emit hook lives here. See upload.go.
	uploadMu   sync.Mutex
	uploadEmit func(name string, payload map[string]any)

	// THE AUTO-UPDATE ROUND (v0.1.14): single-flight state (one guard serves
	// BOTH the check and the apply — they are both live HTTP round-trips
	// against GitHub) + the three hooks (check runner / apply runner / event
	// relay) + the cached check verdict (display state for the modal, never
	// authority — the apply re-fetches). Since v0.1.19 a fourth hook rides
	// here: the manual-fallback browser open (openReleasePage — every FAILED
	// apply verdict opens the release page, the owner's "auto-open release
	// page when an apply fails"). See update.go.
	updateMu      sync.Mutex
	updateBusy    atomic.Bool
	updateCheck   func(ctx context.Context) (update.CheckResult, error)
	updateApply   func(ctx context.Context, progress func(update.Progress)) (update.ApplyResult, error)
	updateEmit    func(name string, payload map[string]any)
	updateOpenURL func(url string)
	updateLast    update.CheckResult
	updateHasLast bool

	// THE UPDATE POP (WEB-13 item 10 — the proactive modal): the mirror's
	// once-per-version row. main.go wires GetMeta/SetMeta over the
	// ui.update-pop key (the SetThemePersist precedent — the island never
	// touches storage; the Go mirror owns persistence, the sync's own
	// storage gate enforces the law). nil hooks never pop (the tests'
	// shape).
	updatePopRead  func() (string, bool, error)
	updatePopWrite func(string) error

	// THE SETTINGS ROUND (the language binding — the settings page's one new
	// capability): the emit hook relay (main.go wires it to EventsEmit
	// "hibana:lang" so the live surfaces follow a language change without a
	// reload). The write itself rides the shared client + a.mu (settings.go).
	settingsMu sync.Mutex
	langEmit   func(name string, payload map[string]any)
	// THE M5 LANGUAGE OVERRIDE (offline-1to1 Phase 2, G4/D-04): the local
	// half of the language flip — the PENDING value ("" = nothing owed to
	// the server), the meta-row persist/clear hooks (main.go wires
	// mirror.SetMeta/DeleteMeta over the ui.language_pending row — the
	// SetThemePersist precedent; the store's own write paths carry
	// busy_timeout from Open, decision 122's law), and the seed (main.go
	// reads the row at boot so an offline flip survives a restart). The
	// deferred server PATCH rides FlushPendingLanguage (the loop's
	// OnServerReachable hook fires it after a clean pull). See settings.go.
	langPending string
	langPersist func(lang string) error
	langClear   func() error
	// THE M4 CADENCE ROW (offline-1to1 Phase 1, D-02): the settings sheet's
	// Sync-section cadence ("Auto-sync every N minutes", 1–60, default 5) —
	// three seats wired by main.go: the read (the meta row, normalized), the
	// persist (mirror.SetMeta — busy_timeout rides the store's own Open),
	// and the wake (loop.Wake(WakeCadence) — the new cadence takes effect
	// without a restart). See sync.go.
	cadenceRead    func() int
	cadencePersist func(minutes int) error
	cadenceWake    func()

	// THE GITHUB CREDENTIALS (v0.1.18 — the owner ask: "hibana desktop
	// might be a private repo so in setting, add a github credentials so
	// it can connect to the private repo"): the settings sheet's
	// GitHub-access row rides update.TokenStore — the SAME data dir + repo
	// the shell's own Updater reads (one token file, one truth; a token
	// saved mid-session is picked up by the next check). main.go wires
	// it; nil = the honest not-wired verdict (the SetUpdateCheck
	// precedent). The token itself NEVER lives on this struct — it
	// crosses the bridge once, lands in the data dir, and only the HINT
	// (ghp_…ABCD) ever crosses back.
	ghTokens *update.TokenStore

	// THE HOTKEYS ROUND (S28 — spec §10.1's settings paragraph): the
	// sheet's Hotkeys section rides the live hotkeys.Manager (the
	// state/edit/reset rounds + the never-silent report) and the
	// capture open seam (the Test button). main.go wires both + the
	// meta-row persist hook ONLY when the loopback gate passed
	// (decision 111: no loopback, no hotkeys) — nil = the honest
	// not-wired verdict every round resolves. See hotkeys_ui.go.
	hotMu      sync.Mutex
	hotCtl     HotkeysControl
	hotOpen    func(capture.Target, capture.Kind)
	hotPersist func(action, combo string) error
}

// New wires the bridge. The client is the cloud client (cookie jar, Origin
// stamping, ETag store — all Go-side; the island has no access to them).
func New(c *api.Client, version, webRef string) *API {
	// The theme starts at the S87 default ('system') so a fresh boot with no
	// meta row — and a no-op flip onto it — never fires the hooks (the seed
	// path stays silent too).
	return &API{client: c, version: version, webRef: webRef, theme: themeState{pref: ThemeSystem}}
}

// SetSessionStore wires the session persistence (auth.FileStore in the
// shell; auth.MemStore in tests). Optional: without it Login works but the
// session dies with the process.
func (a *API) SetSessionStore(s auth.Store) { a.store = s }

// LocalLookup is the Lane B seam the bridge consults (the router's own
// LocalAPI shape — one registry, two dispatch points).
type LocalLookup interface {
	Lookup(r *http.Request) (http.Handler, bool)
}

// SetLocalAPI wires the Lane B registry (internal/localapi over the
// mirror). Optional: nil keeps every island call live.
func (a *API) SetLocalAPI(l LocalLookup) { a.local = l }

// SetOnLogin wires the post-login hook (the shell kicks a fresh sync round
// so the mirror fills immediately). Runs after the auth state flips and the
// relogin waiters wake; a slow hook never blocks the Login call.
func (a *API) SetOnLogin(fn func(me *api.MeUser)) { a.onLogin = fn }

// SetOnAuthLost wires the session-death notifier (the shell emits the
// hibana:auth-required Wails event so the login card reopens, guide §5.5's
// "401 mid-session → the session-expiry dialog"). Fires only on the true→false
// transition — a cold-start unauthenticated boot never spams it.
func (a *API) SetOnAuthLost(fn func(reason string)) { a.onAuthLose = fn }

// SetOnLogout wires the logout's mirror wipe (the shell passes
// store.ResetAccount with the device-pref keep-list). A nil hook (tests)
// skips the wipe; a failing hook is LOGGED, never fatal — the mirror is a
// cache and the account boundary is already enforced by the session +
// validator drops that precede it.
func (a *API) SetOnLogout(fn func() error) { a.onLogout = fn }

// SetAuthed seeds the boot state (auth.Restore's outcome). me may be nil —
// including on a PRESUMED-LIVE boot (D-01: transport error, live=true): the
// authed stamp is what opens the app into the mirror; a nil identity (a cold
// chrome cache) just means the i18n hook falls back to the island's own
// language resolution until the first successful round.
func (a *API) SetAuthed(me *api.Me, live bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.me = nil
	a.authed = false
	if live {
		a.authed = true
		if me != nil {
			u := me.User
			a.me = &u
		}
	}
	if a.store != nil {
		a.lastPersisted = a.client.SessionToken()
	}
}

// AuthState reports the live session snapshot.
func (a *API) AuthState() AuthInfo {
	a.mu.Lock()
	if !a.authed {
		a.mu.Unlock()
		return AuthInfo{}
	}
	me := a.me
	a.mu.Unlock()
	// M5 (G4/D-04): the island's \u2500\u2500hibanaMe \u2192 i18n.apply() chain resolves the
	// EFFECTIVE language \u2014 with a pending local flip that is the OVERRIDE, not
	// the server snapshot (the same law the serve-time stamp follows: the
	// post-reload document must not flash back to the server's record while
	// the deferred PATCH is still owed). A shallow copy \u2014 a.me itself stays
	// the server's truth until a 2xx moves it.
	if pending, _, _ := a.langSeats(); pending != "" && me != nil {
		if l := NormalizeLanguage(pending); l != NormalizeLanguage(me.LanguagePref) {
			u := *me
			u.LanguagePref = l
			me = &u
		}
	}
	return AuthInfo{Authenticated: true, User: me}
}

// Login performs the guide §5.5 round-trip: POST /api/auth/login Go-side
// (paced by the auth bucket), read the identity, persist the session token,
// flip the auth state, wake any outbox relogin waiters, fire the onLogin
// hook. The password exists in memory only for this call.
func (a *API) Login(login, password string) (LoginResult, error) {
	login = strings.TrimSpace(login)
	if login == "" || password == "" {
		return LoginResult{}, fmt.Errorf("bridge: login: email and password are required")
	}
	if len(login) > 320 || len(password) > 512 {
		return LoginResult{}, fmt.Errorf("bridge: login: credentials exceed size limits")
	}
	me, err := auth.Login(context.Background(), a.client, login, password)
	if err != nil {
		var se *api.StatusError
		if errors.As(err, &se) {
			return LoginResult{OK: false, Code: loginFailCode(se), Message: loginFailMessage(se)}, nil
		}
		// Transport-level (deadline/connection): the card's can't-reach branch.
		return LoginResult{}, fmt.Errorf("bridge: login: %w", err)
	}
	return a.finalizeSignIn(me), nil
}

// finalizeSignIn adopts a JUST-ISSUED session (the cookie is already in the jar):
// flips the auth state, wakes the outbox's relogin waiters, persists the token
// and fires the onLogin hook. Login's own post-success path and RecoverConfirm's
// (the 0076 recovery flow's auto-login) share it — one sign-in, one sequence.
func (a *API) finalizeSignIn(me *api.Me) LoginResult {
	u := me.User
	a.mu.Lock()
	a.authed = true
	a.me = &u
	waiters := a.reloginWaiters
	a.reloginWaiters = nil
	hook := a.onLogin
	a.mu.Unlock()

	// Wake the outbox's retry-once waiters FIRST (guide §5.5: re-POST → the
	// failing op retries once) — the fresh cookie is already in the jar.
	for _, ch := range waiters {
		close(ch)
	}

	if a.store != nil {
		if tok := a.client.SessionToken(); tok != "" && tok != a.lastPersisted {
			if err := a.store.SaveSession(tok); err != nil {
				log.Printf("hibana auth: persisting session failed (continuing in-memory): %v", err)
			} else {
				a.lastPersisted = tok
			}
		}
	}

	if hook != nil {
		go hook(&u)
	}
	return LoginResult{OK: true, User: &u}
}

// loginFailCode maps the API's {error:code} body to a stable machine code
// for the card's branching (verified live: wrong password → 401
// {"error":"invalid_credentials"}).
func loginFailCode(se *api.StatusError) string {
	switch se.Status {
	case http.StatusUnauthorized:
		return "invalid_credentials"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusTooManyRequests:
		return "rate_limited"
	default:
		if se.Status >= 500 {
			return "server_error"
		}
		if se.Code != "" {
			return se.Code
		}
		return fmt.Sprintf("status_%d", se.Status)
	}
}

// RecoverResult is one recovery-REQUEST step's wire result (the LoginResult
// contract at the OTP channel's first step): server-shaped failures resolve
// {ok:false, code, message} so the card can branch rate-limited vs provider
// outage; a non-nil error means transport-level trouble, which the card reports
// as its own can't-reach message. The ok:true body is DELIBERATELY generic —
// the server never reveals whether the account exists.
type RecoverResult struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// RecoverRequest performs POST /api/auth/recover/request (0076 — the 6-digit
// OTP recovery channel, the house-rule desktop half of the web feature). The
// email crosses the bridge exactly like Login's credentials: once, for this
// round-trip; the CODE never crosses the bridge in the other direction — the
// user reads it from their inbox and types it into the confirm step.
func (a *API) RecoverRequest(email string) (RecoverResult, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return RecoverResult{}, fmt.Errorf("bridge: recover: email is required")
	}
	if len(email) > 320 {
		return RecoverResult{}, fmt.Errorf("bridge: recover: email exceeds size limits")
	}
	if err := a.client.RecoverRequest(context.Background(), email); err != nil {
		var se *api.StatusError
		if errors.As(err, &se) {
			return RecoverResult{OK: false, Code: recoverFailCode(se), Message: recoverFailMessage(se)}, nil
		}
		return RecoverResult{}, fmt.Errorf("bridge: recover: %w", err)
	}
	return RecoverResult{OK: true, Message: "sent"}, nil
}

// RecoverConfirm performs the ONE-STEP confirm (0076): code + new password
// together, POST /api/auth/recover/confirm Go-side. On success the server has
// already signed this client in (fresh session cookie in the jar) — the
// bridge adopts it exactly like Login (identity read, state flip, relogin
// waiters, persisted session, onLogin hook) and returns LoginResult so the
// gate reloads into the boards (auto-login, Q5). The code + password exist in
// memory only for this call.
func (a *API) RecoverConfirm(email, code, password string) (LoginResult, error) {
	email = strings.TrimSpace(email)
	if email == "" || code == "" || password == "" {
		return LoginResult{}, fmt.Errorf("bridge: recover confirm: email, code and password are required")
	}
	if len(email) > 320 || len(code) > 16 || len(password) > 512 {
		return LoginResult{}, fmt.Errorf("bridge: recover confirm: input exceeds size limits")
	}
	if err := a.client.RecoverConfirm(context.Background(), email, code, password); err != nil {
		var se *api.StatusError
		if errors.As(err, &se) {
			return LoginResult{OK: false, Code: recoverFailCode(se), Message: recoverFailMessage(se)}, nil
		}
		return LoginResult{}, fmt.Errorf("bridge: recover confirm: %w", err)
	}
	me, err := a.client.Me(context.Background())
	if err != nil {
		// The session cookie is live in the jar; only the identity read
		// hiccuped. Surface it as transport trouble — retrying costs a fresh
		// recovery request (the code is burned), so the card's can't-reach
		// branch is the honest message.
		return LoginResult{}, fmt.Errorf("bridge: recover confirm identity read: %w", err)
	}
	return a.finalizeSignIn(me), nil
}

// recoverFailCode maps the recovery endpoints' StatusErrors to the card's
// stable codes — the loginFailCode shape widened for the OTP channel (the
// server's ONE generic confirm failure rides 400 invalid_code).
func recoverFailCode(se *api.StatusError) string {
	switch se.Status {
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusBadGateway:
		return "email_failed"
	default:
		if se.Code != "" {
			return se.Code
		}
		return loginFailCode(se)
	}
}

func recoverFailMessage(se *api.StatusError) string {
	switch recoverFailCode(se) {
	case "rate_limited":
		return "Too many attempts — wait a minute and try again."
	case "email_failed":
		return "The recovery email could not be sent — try again in a minute."
	case "invalid_code":
		return "That code is invalid or expired — request a new one."
	default:
		return loginFailMessage(se)
	}
}

func loginFailMessage(se *api.StatusError) string {
	switch loginFailCode(se) {
	case "invalid_credentials":
		return "Wrong email or password — try again."
	case "forbidden":
		return "Sign-in was refused (403) — the account may be suspended."
	case "rate_limited":
		return "Too many attempts — wait a minute and try again."
	case "server_error":
		return "hibana.ir is having trouble right now — try again in a moment."
	default:
		return "Sign-in failed — try again."
	}
}

// Logout is the sign-out round-trip — the §5.5 login surface's counterpart (the
// v0.1.9 owner ask: "option of logout and enter with a new account"). One bound
// method, ZERO arguments (nothing hostile to validate). The account state dies
// in a fixed order:
//
//  1. POST /api/auth/logout kills the SERVER session — best-effort: a 401 is
//     already the wanted end state, and transport trouble only logs (an
//     OFFLINE sign-out must still complete — the cookie being dropped is
//     invalid to the server anyway);
//  2. the client's cookie + ETag cache die TOGETHER (api.ClearSession — a
//     surviving validator would let post-login pulls cheap-poll 304 against
//     the wiped mirror);
//  3. the persisted session file dies (auth.Store.Clear — the next boot finds
//     no session and opens the login card);
//  4. the mirror's account-scoped rows die (the shell's onLogout hook —
//     store.ResetAccount with the device-pref keep-list);
//  5. the authed state flips WITHOUT the auth-required event: desktop-logout.js
//     location.reload()s on the {ok:true} resolve, and the shell serves the
//     document with data-desktop-authed="false" — the login card opens at
//     first paint and the user signs in with the new account.
//
// The sign-out is COMPLETE when this resolves {ok:true}; it cannot partially
// fail — steps 2-5 are local and unconditional.
func (a *API) Logout() (LogoutResult, error) {
	a.mu.Lock()
	email := ""
	if a.me != nil {
		email = a.me.Email
	}
	wipe := a.onLogout
	a.mu.Unlock()

	// 1. The server round-trip, best-effort (never fails the sign-out).
	ctx, cancel := context.WithTimeout(context.Background(), logoutDeadline)
	defer cancel()
	if err := a.client.Logout(ctx); err != nil {
		if se, ok := err.(*api.StatusError); ok && se.Status == http.StatusUnauthorized {
			// The server session is already dead — exactly the end state.
		} else {
			log.Printf("hibana auth: the logout round-trip failed (continuing the local sign-out): %v", err)
		}
	}

	// 2. The cookie + the ETag cache (the account-scoped client state).
	a.client.ClearSession()

	// 3. The persisted session file.
	if a.store != nil {
		if err := a.store.Clear(); err != nil {
			log.Printf("hibana auth: dropping the stored session failed: %v", err)
		}
		a.mu.Lock()
		a.lastPersisted = ""
		a.mu.Unlock()
	}

	// 4. The mirror wipe (the shell's hook; logged, never fatal).
	if wipe != nil {
		if err := wipe(); err != nil {
			log.Printf("hibana auth: the mirror wipe on logout failed: %v", err)
		}
	}

	// 5. The state flip — silent by design: the island reloads into the gate.
	a.mu.Lock()
	was := a.authed
	a.authed = false
	a.me = nil
	a.mu.Unlock()
	if was && email != "" {
		log.Printf("hibana: signed out (%s) — the login card opens on the reload", email)
	} else {
		log.Printf("hibana: signed out — the login card opens on the reload")
	}
	return LogoutResult{OK: true}, nil
}

// NotifyAuthLost marks the session dead (a 401 crossed the bridge, the pull
// loop, or the outbox drain) and fires the onAuthLost notifier on the
// true→false transition. Idempotent: an already-dead session is silent.
func (a *API) NotifyAuthLost(reason string) {
	a.mu.Lock()
	was := a.authed
	a.authed = false
	a.me = nil
	hook := a.onAuthLose
	a.mu.Unlock()
	if was && hook != nil {
		hook(reason)
	}
}

// AwaitRelogin blocks until the next successful Login, the context dies, or
// the wait cap elapses (the outbox's 401 rule: re-auth then retry ONCE — a
// nil return means the fresh session is live and the op replays).
func (a *API) AwaitRelogin(ctx context.Context) error {
	ch := make(chan struct{})
	a.mu.Lock()
	a.reloginWaiters = append(a.reloginWaiters, ch)
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		keep := a.reloginWaiters[:0]
		for _, w := range a.reloginWaiters {
			if w != ch {
				keep = append(keep, w)
			}
		}
		a.reloginWaiters = keep
		a.mu.Unlock()
	}()
	t := time.NewTimer(reloginWaitCap)
	defer t.Stop()
	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("relogin: %w", ctx.Err())
	case <-t.C:
		return fmt.Errorf("relogin: no sign-in within %s", reloginWaitCap)
	}
}

// AppInfo reports the build stamps (the parity pin — displayed in the shell's
// about surface and stamped into Release notes).
func (a *API) AppInfo() AppInfo {
	return AppInfo{Version: a.version, WebRef: a.webRef}
}

// Request is the in-process transport binding the island's hibanaFetch rode
// BEFORE the S17b island migration (window.hibanaFetch → window.gohibana.api.
// Request — retired: the island rides the router's same-origin HTTP path now,
// spec §6.2's own retirement). The binding STAYS: it executes an API call with
// the Go-side session/Origin machinery and returns the wire result (its own
// tests + any legacy caller). Validation failures return a Go error — Wails
// surfaces it as a rejected JS promise, which the old shim converted to a
// thrown error exactly like a failed fetch.
//
// THE INTERACTIVE TRANSPORT IS ALWAYS FRESH (the S215 dogfood lesson): the
// bridge shares ONE client with the pull engine, whose §8 cheap-poll seeds
// an If-None-Match for every board path it mirrors — so the island's own GET
// of a switched-to project arrived carrying the engine's validator and the
// server answered 304 to a renderer with no cached copy ("Couldn't load the
// board — Try again", stuck on every retry). The bridge therefore rides
// RequestFresh: interactive GETs never conditional-poll (the WEB island's
// cache:'no-store' semantics), and the 304-with-validator contract stays
// with the engine, where the mirror actually has the body.
func (a *API) Request(method, path, body string) (BridgeResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
	default:
		return BridgeResponse{}, fmt.Errorf("bridge: method not allowed: %q", method)
	}
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/api/") {
		return BridgeResponse{}, fmt.Errorf("bridge: path outside the API allow-list: %q", path)
	}
	if strings.Contains(path, "..") || strings.Contains(path, "://") || strings.ContainsAny(path, "\x00\r\n") {
		return BridgeResponse{}, fmt.Errorf("bridge: malformed path: %q", path)
	}
	if len(body) > maxBridgeBody {
		return BridgeResponse{}, fmt.Errorf("bridge: body exceeds the %d-byte cap", maxBridgeBody)
	}
	var bodyBytes []byte
	if body != "" {
		bodyBytes = []byte(body)
	}
	// LANE B FIRST (S15): one registry, the same Lookup the router consults.
	// A local hit answers from the mirror in-process — the response shape is
	// the server's exact JSON by differential contract, so the island's
	// parsing (and its err.status branching) keeps working unchanged. The
	// shim never sends HX-Request or q= on the kanban reads, and the
	// registry's ownership rules mirror that (see internal/localapi).
	if a.local != nil {
		// http.NewRequest splits a "path?query" string itself — the
		// island passes the query inside the path argument.
		req, rerr := http.NewRequest(method, path, nil)
		if rerr == nil {
			if h, ok := a.local.Lookup(req); ok {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code == http.StatusOK {
					return BridgeResponse{
						Status: rec.Code,
						Body:   rec.Body.String(),
						ETag:   rec.Header().Get("ETag"),
					}, nil
				}
				// A local non-200 is the server's own error shape (the
				// 404s the island already branches on) — surface it.
				return BridgeResponse{Status: rec.Code, Body: rec.Body.String()}, nil
			}
		}
	}
	resp, err := a.client.RequestFresh(context.Background(), method, path, bodyBytes)
	if err == nil {
		a.noteSessionRefresh()
		return BridgeResponse{Status: resp.Status, Body: string(resp.Body), ETag: resp.ETag}, nil
	}
	// Status errors flow to JS as {status, body} so the island's err.status
	// branching (404-gone vs transient, devboard.js:56-61) keeps working —
	// the shim builds the fetch-shaped response from it. Failures log (the
	// one-line trail future dogfood reports read from data/logs/hibana.log).
	if se, ok := err.(*api.StatusError); ok {
		log.Printf("hibana bridge: %s %s → %d", method, path, se.Status)
		if se.Status == http.StatusUnauthorized {
			// The island's own read just 401'd while we believed the session
			// live: the cookie died mid-session — reopen the login card
			// (guide §5.5's session-expiry path). Idempotent below the
			// transition, so a cold-start unauthenticated board stays quiet.
			a.NotifyAuthLost("island-401")
		}
		return BridgeResponse{Status: se.Status, Body: se.Body, ETag: ""}, nil
	}
	// ErrNotModified can no longer reach here (RequestFresh rejects an
	// unexpected 304 loudly); transport errors reject the JS promise and the
	// shim converts them to the fetch-failed branch the island already knows.
	return BridgeResponse{}, fmt.Errorf("bridge: transport: %w", err)
}

// noteSessionRefresh persists the rolling session token when the server
// re-Set-Cookies on use (the 30-day rolling expiry) so a restart keeps the
// session alive without a re-login. Cheap: one jar read per 2xx call, one
// file write only when the token actually moved.
func (a *API) noteSessionRefresh() {
	if a.store == nil {
		return
	}
	tok := a.client.SessionToken()
	if tok == "" || tok == a.lastPersisted {
		return
	}
	if err := a.store.SaveSession(tok); err != nil {
		log.Printf("hibana auth: persisting rolling session failed: %v", err)
		return
	}
	a.lastPersisted = tok
}
