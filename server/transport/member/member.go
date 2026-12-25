// Package member is the member app's route group, served only on the app's own origin.
//
// Every route is registered through guard with its audience: the door (before sign-in), a
// signed-in member, or a platform that members sign in to. No route serves an operator, and a
// request that carries anything of an operator's sign-in is refused on every route that reads
// a sign-in at all.
//
// The sign-in token lives in one cookie, which no script reads. It is never in a body, in
// another header, in a URL or in a log.
package member

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"mentor.example/server/app"
	"mentor.example/server/identity/federation"
	door "mentor.example/server/identity/member"
	"mentor.example/server/identity/provider"
	"mentor.example/server/transport/surface"
	"mentor.example/server/transport/web"
)

// The app's routes.
const (
	IndexPath    = "GET /{$}"
	AssetsPath   = "GET /assets/{file}"
	LicencesPath = "GET /licences/{file}"
	StatePath    = "GET /v1/member/state"
	CodePath     = "POST /v1/sign-in/code"
	VerifyPath   = "POST /v1/sign-in/verify"
	SignOutPath  = "POST /v1/sign-out"

	PasskeySignInBeginPath  = "POST /v1/sign-in/passkey/begin"
	PasskeySignInFinishPath = "POST /v1/sign-in/passkey/finish"
	PasskeyBeginPath        = "POST /v1/member/passkey/begin"
	PasskeyFinishPath       = "POST /v1/member/passkey/finish"

	ContinuePagePath = "GET /continue"
	WaitingPath      = "GET /v1/continue"
	ContinuePath     = "POST /v1/continue"
	CancelPath       = "POST /v1/continue/cancel"

	ReturnPagePath     = "GET /sign-in/return"
	ProviderBeginPath  = "POST /v1/sign-in/provider/begin"
	ProviderFinishPath = "POST /v1/sign-in/provider/finish"

	DiscoveryPath = "GET /.well-known/openid-configuration"
	KeysPath      = "GET /oidc/keys"
	AuthorizePath = "GET /oidc/authorize"
	TokenPath     = "POST /oidc/token"
	UserinfoPath  = "GET /oidc/userinfo"

	FrontDoorPath        = "GET /v1/front-door"
	FrontDoorPassPath    = "POST /v1/front-door/pass"
	FrontDoorDeclinePath = "POST /v1/front-door/decline"
	PrivacyNoticePath    = "GET /v1/privacy-notice"
)

// ReturnPath is the page the operator's provider sends a person back to.
const ReturnPath = "/sign-in/return"

// The app's cookies: the sign-in token, the challenge of the browser that asked for a code,
// the platform's request it is to answer, and its attempt at the operator's provider.
const (
	MemberCookie    = "__Host-member"
	ChallengeCookie = "__Host-sign-in"
	ContinueCookie  = "__Host-continue"
	ProviderCookie  = "__Host-provider"
)

const (
	// maxBody is the most of a request's body a route reads, and maxAnswer the most one reads
	// that takes a passkey's answer: a registration can carry an identifier of 1,023 bytes
	// three times.
	maxBody   int64 = 4 << 10
	maxAnswer int64 = 64 << 10

	// consoleCookies begins the name of every cookie the console sets.
	consoleCookies = "__Host-console-"

	// permissions is every app response's Permissions-Policy: passkeys on the app's own
	// origin, and no camera, microphone or place.
	permissions = "publickey-credentials-create=(self), publickey-credentials-get=(self), camera=(), microphone=(), geolocation=()"
)

// Audience is who a route serves.
type Audience int

const (
	// Door is anyone, before sign-in.
	Door Audience = iota + 1
	// Member is a signed-in member.
	Member
	// Platform is a platform that members sign in to, or a browser it sends here. The route
	// reads no cookie, asks for no origin and takes an Authorization header.
	Platform
)

// Routes is every app route with its audience and the most of a body it reads, in
// registration order.
var Routes = []struct {
	Pattern  string
	Audience Audience
	Body     int64
}{
	{IndexPath, Door, maxBody}, {AssetsPath, Door, maxBody}, {LicencesPath, Door, maxBody}, {StatePath, Door, maxBody},
	{CodePath, Door, maxBody}, {VerifyPath, Door, maxBody}, {SignOutPath, Door, maxBody},
	{PasskeySignInBeginPath, Door, maxBody}, {PasskeySignInFinishPath, Door, maxAnswer},
	{PasskeyBeginPath, Member, maxBody}, {PasskeyFinishPath, Member, maxAnswer},
	{ContinuePagePath, Door, maxBody}, {WaitingPath, Door, maxBody}, {ContinuePath, Member, maxBody}, {CancelPath, Door, maxBody},
	{ReturnPagePath, Door, maxBody}, {ProviderBeginPath, Door, maxBody}, {ProviderFinishPath, Door, maxBody},
	{DiscoveryPath, Platform, maxBody}, {KeysPath, Platform, maxBody}, {AuthorizePath, Platform, maxBody},
	{TokenPath, Platform, maxBody}, {UserinfoPath, Platform, maxBody},
	{FrontDoorPath, Member, maxBody}, {FrontDoorPassPath, Member, maxBody}, {FrontDoorDeclinePath, Member, maxBody},
	{PrivacyNoticePath, Door, maxBody},
}

// bodyLimit is the most of a body the route of a pattern reads.
func bodyLimit(pattern string) int64 {
	for _, r := range Routes {
		if r.Pattern == pattern {
			return r.Body
		}
	}
	return maxBody
}

// Settings are what the composition root gives the route group.
type Settings struct {
	// Host is the app's host and port as a request names it; Origin its origin.
	Host   string
	Origin string

	// ClientIPHeader names the one header in which the host's proxy gives a client's
	// address, or is empty.
	ClientIPHeader string

	Door memberDoor
	Log  *slog.Logger

	// Platforms is the instance as the identity provider of its platforms.
	Platforms platformDoor
	// Provider is the operator's own provider, and ProviderName its name in the served
	// records, or empty when nobody may sign in through it.
	Provider     providerDoor
	ProviderName func() string

	// FrontDoor runs the front door, and Notice is the served privacy notice, false when there
	// is none.
	FrontDoor frontDoor
	Notice    func() (app.Notice, bool)

	// Site is the built web site; nil means web.Static().
	Site fs.FS
}

// memberDoor is the members' door, as identity/member's Service provides it.
type memberDoor interface {
	Ready() error
	Open() bool
	SignUpOpen() bool
	AskCode(ctx context.Context, email, ip, previous string) (string, error)
	VerifyCode(ctx context.Context, held, code, ip string) (string, error)
	Check(ctx context.Context, token string) (door.Session, error)
	BeginPasskey(ctx context.Context, se door.Session) (json.RawMessage, string, error)
	FinishPasskey(ctx context.Context, se door.Session, ceremony string, answer []byte) error
	BeginPasskeySignIn(ip string) (json.RawMessage, string, error)
	FinishPasskeySignIn(ctx context.Context, ceremony string, answer []byte) (string, error)
	SignInByHost(ctx context.Context, who door.HostIdentity, verified, ip string) (string, error)
}

type group struct{ Settings }

// Register adds the app's routes to mux, each through guard.
func Register(mux *http.ServeMux, s Settings) {
	if s.Site == nil {
		s.Site = web.Static()
	}
	g := &group{s}
	mux.Handle(IndexPath, g.guard(Door, http.HandlerFunc(g.index)))
	mux.Handle(AssetsPath, g.guard(Door, surface.Assets(s.Site)))
	mux.Handle(LicencesPath, g.guard(Door, surface.Licences(s.Site)))
	mux.Handle(StatePath, g.guard(Door, http.HandlerFunc(g.state)))
	mux.Handle(CodePath, g.guard(Door, http.HandlerFunc(g.code)))
	mux.Handle(VerifyPath, g.guard(Door, http.HandlerFunc(g.verify)))
	mux.Handle(SignOutPath, g.guard(Door, http.HandlerFunc(g.signOut)))
	mux.Handle(PasskeySignInBeginPath, g.guard(Door, http.HandlerFunc(g.passkeySignInBegin)))
	mux.Handle(PasskeySignInFinishPath, g.guard(Door, http.HandlerFunc(g.passkeySignInFinish)))
	mux.Handle(PasskeyBeginPath, g.guard(Member, http.HandlerFunc(g.passkeyBegin)))
	mux.Handle(PasskeyFinishPath, g.guard(Member, http.HandlerFunc(g.passkeyFinish)))
	mux.Handle(ContinuePagePath, g.guard(Door, http.HandlerFunc(g.index)))
	mux.Handle(WaitingPath, g.guard(Door, http.HandlerFunc(g.waiting)))
	mux.Handle(ContinuePath, g.guard(Member, http.HandlerFunc(g.goOn)))
	mux.Handle(CancelPath, g.guard(Door, http.HandlerFunc(g.cancel)))
	mux.Handle(ReturnPagePath, g.guard(Door, http.HandlerFunc(g.index)))
	mux.Handle(ProviderBeginPath, g.guard(Door, http.HandlerFunc(g.providerBegin)))
	mux.Handle(ProviderFinishPath, g.guard(Door, http.HandlerFunc(g.providerFinish)))
	mux.Handle(DiscoveryPath, g.guard(Platform, http.HandlerFunc(g.discovery)))
	mux.Handle(KeysPath, g.guard(Platform, http.HandlerFunc(g.keys)))
	mux.Handle(AuthorizePath, g.guard(Platform, http.HandlerFunc(g.authorize)))
	mux.Handle(TokenPath, g.guard(Platform, http.HandlerFunc(g.token)))
	mux.Handle(UserinfoPath, g.guard(Platform, http.HandlerFunc(g.userinfo)))
	mux.Handle(FrontDoorPath, g.guard(Member, http.HandlerFunc(g.nextSheet)))
	mux.Handle(FrontDoorPassPath, g.guard(Member, http.HandlerFunc(g.passSheet)))
	mux.Handle(FrontDoorDeclinePath, g.guard(Member, http.HandlerFunc(g.declineSheet)))
	mux.Handle(PrivacyNoticePath, g.guard(Door, http.HandlerFunc(g.privacyNotice)))
}

type sessionKey struct{}

// sessionOf is the sign-in guard found, on a route of the member audience: the member and
// the moment of the sign-in.
func sessionOf(ctx context.Context) door.Session {
	se, _ := ctx.Value(sessionKey{}).(door.Session)
	return se
}

// guard admits a request to its route's audience, or refuses it:
//   - a request for another host is not found;
//   - a platform's route asks nothing more here: no cookie of any audience is read on it;
//   - one carrying an operator's sign-in, an authorization header or the member header is
//     refused; any other cookie is ignored, since the operator's ordinary website may set
//     one for its whole domain;
//   - a POST from another origin, or not carrying JSON, is refused;
//   - a member route on an instance that is not ready is refused, as the state is, before
//     the token is read;
//   - a member route without a live sign-in is refused, and its dead cookie cleared.
func (g *group) guard(aud Audience, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		surface.Headers(w.Header(), permissions)
		if !surface.HostMatches(r.Host, g.Host, g.Origin) {
			http.NotFound(w, r)
			return
		}
		if aud == Platform {
			next.ServeHTTP(w, r)
			return
		}
		if otherCredential(r) {
			surface.Refuse(w, http.StatusForbidden, "wrong_audience")
			return
		}
		if !surface.AdmitPost(w, r, g.Origin, bodyLimit(r.Pattern)) {
			return
		}
		if aud == Member {
			if err := g.Door.Ready(); err != nil {
				refuse(w, err)
				return
			}
			se, err := g.Door.Check(r.Context(), cookie(r, MemberCookie))
			if err != nil {
				if errors.Is(err, door.ErrSignedOut) {
					surface.ClearCookie(w, MemberCookie)
				}
				refuse(w, err)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), sessionKey{}, se))
		}
		next.ServeHTTP(w, r)
	})
}

// otherCredential reports whether a request carries an operator's sign-in, or a member's in
// a form the app does not take.
func otherCredential(r *http.Request) bool {
	if r.Header.Get("X-Member-ID") != "" || r.Header.Get("Authorization") != "" {
		return true
	}
	for _, c := range r.Cookies() {
		if strings.HasPrefix(c.Name, consoleCookies) {
			return true
		}
	}
	return false
}

// cookie is a cookie's value, or empty. Of two with one name the first is taken, and the
// second is not tried.
func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// errBadBody is a body that does not read as the route's.
var errBadBody = errors.New("member: the body does not read")

// refusals are the errors of the doors, the front door's among them, and errBadBody, each with
// its answer.
var refusals = []struct {
	err    error
	status int
	code   string
}{
	{door.ErrNotReady, http.StatusServiceUnavailable, "not_ready"},
	{door.ErrClosed, http.StatusServiceUnavailable, "sign_in_closed"},
	{door.ErrBadAddress, http.StatusBadRequest, "bad_address"},
	{door.ErrBadCode, http.StatusBadRequest, "bad_request"},
	{errBadBody, http.StatusBadRequest, "bad_request"},
	{door.ErrTooMany, http.StatusTooManyRequests, "too_many_requests"},
	{door.ErrBusy, http.StatusServiceUnavailable, "busy"},
	{door.ErrCodeWrong, http.StatusBadRequest, "code_wrong"},
	{door.ErrCodeSpent, http.StatusBadRequest, "code_spent"},
	{door.ErrCodeGone, http.StatusBadRequest, "code_gone"},
	{door.ErrSignedOut, http.StatusUnauthorized, "signed_out"},
	{door.ErrPasskeyStale, http.StatusForbidden, "passkey_stale"},
	{door.ErrPasskeyFull, http.StatusConflict, "passkey_full"},
	{door.ErrPasskeyFailed, http.StatusBadRequest, "passkey_failed"},
	{door.ErrPasskeyRefused, http.StatusUnauthorized, "passkey_refused"},
	{door.ErrTaken, http.StatusConflict, "provider_taken"},
	{door.ErrSignUpClosed, http.StatusServiceUnavailable, "sign_up_closed"},
	{provider.ErrNotReady, http.StatusServiceUnavailable, "not_ready"},
	{provider.ErrTooMany, http.StatusTooManyRequests, "too_many_requests"},
	{provider.ErrGone, http.StatusBadRequest, "continue_gone"},
	{provider.ErrSignInAgain, http.StatusForbidden, "sign_in_again"},
	{provider.ErrClosed, http.StatusConflict, "platform_closed"},
	{provider.ErrNoAddress, http.StatusBadRequest, "bad_request"},
	{federation.ErrNotReady, http.StatusServiceUnavailable, "not_ready"},
	{federation.ErrTooMany, http.StatusTooManyRequests, "too_many_requests"},
	{federation.ErrRefused, http.StatusBadRequest, "provider_refused"},
	{federation.ErrClosed, http.StatusConflict, "provider_closed"},
	{federation.ErrUnavailable, http.StatusServiceUnavailable, "provider_unavailable"},
	{federation.ErrBusy, http.StatusServiceUnavailable, "busy"},
	{app.ErrFrontDoorClosed, http.StatusServiceUnavailable, "front_door_closed"},
	{app.ErrFrontDoorMoved, http.StatusConflict, "front_door_moved"},
	{app.ErrFrontDoorFull, http.StatusServiceUnavailable, "busy"},
	{app.ErrTooManyPresses, http.StatusTooManyRequests, "too_many_requests"},
	{app.ErrMemberGone, http.StatusUnauthorized, "signed_out"},
}

// refuse answers for one of the doors' errors, and returns the answer's code.
func refuse(w http.ResponseWriter, err error) string {
	status, code := http.StatusServiceUnavailable, "unavailable"
	for _, r := range refusals {
		if errors.Is(err, r.err) {
			status, code = r.status, r.code
		}
	}
	surface.Refuse(w, status, code)
	return code
}

// refuseSignIn is refuse with its log line, which carries the answer's code and nothing of
// who asked.
func (g *group) refuseSignIn(w http.ResponseWriter, err error) {
	g.Log.Info("sign-in refused", "reason", refuse(w, err))
}

func (g *group) index(w http.ResponseWriter, _ *http.Request) {
	surface.Page(w, g.Site, "app/index.html")
}

// visitor is the sign-in a browser holds, or nil for none, on a route that serves both. A
// dead one's cookie is cleared. When it cannot tell, it has answered and reports false.
func (g *group) visitor(w http.ResponseWriter, r *http.Request) (*door.Session, bool) {
	if err := g.Door.Ready(); err != nil {
		refuse(w, err)
		return nil, false
	}
	token := cookie(r, MemberCookie)
	if token == "" {
		return nil, true
	}
	se, err := g.Door.Check(r.Context(), token)
	switch {
	case err == nil:
		return &se, true
	case errors.Is(err, door.ErrSignedOut):
		surface.ClearCookie(w, MemberCookie)
		return nil, true
	default:
		refuse(w, err)
		return nil, false
	}
}

// state says whether the browser is signed in, whether sign-in by email is open, the name of
// the operator's provider when people may sign in through it, and whether somebody new may
// sign up. Anybody can ask it, so it does not say what sign-up waits for.
func (g *group) state(w http.ResponseWriter, r *http.Request) {
	if se, ok := g.visitor(w, r); ok {
		surface.Reply(w, map[string]any{"signed_in": se != nil, "open": g.Door.Open(), "provider": g.ProviderName(), "sign_up": g.Door.SignUpOpen()})
	}
}

// code asks for a code. The answer is the same for every address, but for the random value
// of the challenge's cookie.
func (g *group) code(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if !surface.Decode(r, &body) {
		g.refuseSignIn(w, errBadBody)
		return
	}
	held, err := g.Door.AskCode(r.Context(), body.Email, surface.ClientIP(r, g.ClientIPHeader), cookie(r, ChallengeCookie))
	if err != nil {
		g.refuseSignIn(w, err)
		return
	}
	surface.SetCookie(w, ChallengeCookie, held, door.CodeLifetime)
	surface.ReplyStatus(w, http.StatusAccepted, map[string]string{"status": "requested"})
}

func (g *group) verify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !surface.Decode(r, &body) {
		g.refuseSignIn(w, errBadBody)
		return
	}
	token, err := g.Door.VerifyCode(r.Context(), cookie(r, ChallengeCookie), body.Code, surface.ClientIP(r, g.ClientIPHeader))
	if err != nil {
		g.refuseSignIn(w, err)
		return
	}
	surface.ClearCookie(w, ChallengeCookie)
	surface.SetCookie(w, MemberCookie, token, door.TokenLifetime)
	surface.Reply(w, map[string]string{"status": "signed_in"})
}

// answer is what the browser sends to end a passkey ceremony.
type answer struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
}

// passkeySignInBegin gives the options of a sign-in by passkey, which name nobody.
func (g *group) passkeySignInBegin(w http.ResponseWriter, r *http.Request) {
	options, ceremony, err := g.Door.BeginPasskeySignIn(surface.ClientIP(r, g.ClientIPHeader))
	if err != nil {
		g.refuseSignIn(w, err)
		return
	}
	surface.Reply(w, map[string]any{"ceremony": ceremony, "options": options})
}

func (g *group) passkeySignInFinish(w http.ResponseWriter, r *http.Request) {
	var body answer
	if !surface.Decode(r, &body) {
		g.refuseSignIn(w, errBadBody)
		return
	}
	token, err := g.Door.FinishPasskeySignIn(r.Context(), body.Ceremony, body.Credential)
	if err != nil {
		g.refuseSignIn(w, err)
		return
	}
	surface.SetCookie(w, MemberCookie, token, door.TokenLifetime)
	surface.Reply(w, map[string]string{"status": "signed_in"})
}

// refusePasskey is refuse with its log line, which carries the answer's code alone, for a
// passkey that was not added.
func (g *group) refusePasskey(w http.ResponseWriter, err error) {
	if errors.Is(err, door.ErrSignedOut) {
		surface.ClearCookie(w, MemberCookie)
	}
	g.Log.Info("member passkey not added", "reason", refuse(w, err))
}

// passkeyBegin gives the options of a new passkey. They hold the member's address and
// identifier, and go to the member's own browser and to no log.
func (g *group) passkeyBegin(w http.ResponseWriter, r *http.Request) {
	options, ceremony, err := g.Door.BeginPasskey(r.Context(), sessionOf(r.Context()))
	if err != nil {
		g.refusePasskey(w, err)
		return
	}
	surface.Reply(w, map[string]any{"ceremony": ceremony, "options": options})
}

func (g *group) passkeyFinish(w http.ResponseWriter, r *http.Request) {
	var body answer
	if !surface.Decode(r, &body) {
		g.refusePasskey(w, errBadBody)
		return
	}
	if err := g.Door.FinishPasskey(r.Context(), sessionOf(r.Context()), body.Ceremony, body.Credential); err != nil {
		g.refusePasskey(w, err)
		return
	}
	surface.Reply(w, map[string]string{"status": "added"})
}

// signOut clears the cookie and asks nothing, so that a member can leave a shared computer
// whatever state the token or the database is in.
func (g *group) signOut(w http.ResponseWriter, _ *http.Request) {
	surface.ClearCookie(w, MemberCookie)
	surface.NoContent(w)
}
