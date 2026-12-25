// Package member is the member app's route group, served only on the app's own origin.
//
// Every route is registered through guard with its audience: the door (before sign-in) or a
// signed-in member. No route serves an operator, and a request that carries anything of an
// operator's sign-in is refused on every route.
//
// The sign-in token lives in one cookie, which no script reads. It is never in a body, in
// another header, in a URL or in a log.
package member

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	door "mentor.example/server/identity/member"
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
)

// The app's cookies: the sign-in token, and the challenge of the browser that asked for a
// code.
const (
	MemberCookie    = "__Host-member"
	ChallengeCookie = "__Host-sign-in"
)

const (
	maxBody int64 = 4 << 10

	// consoleCookies begins the name of every cookie the console sets.
	consoleCookies = "__Host-console-"

	// permissions is every app response's Permissions-Policy.
	permissions = "camera=(), microphone=(), geolocation=()"
)

// Audience is who a route serves.
type Audience int

const (
	// Door is anyone, before sign-in.
	Door Audience = iota + 1
	// Member is a signed-in member.
	Member
)

// Routes is every app route with its audience, in registration order. None has the member
// audience yet: the first are Story 4.3's.
var Routes = []struct {
	Pattern  string
	Audience Audience
}{
	{IndexPath, Door}, {AssetsPath, Door}, {LicencesPath, Door}, {StatePath, Door},
	{CodePath, Door}, {VerifyPath, Door}, {SignOutPath, Door},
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

	// Site is the built web site; nil means web.Static().
	Site fs.FS
}

// memberDoor is the members' door, as identity/member's Service provides it.
type memberDoor interface {
	Ready() error
	Open() bool
	AskCode(ctx context.Context, email, ip, previous string) (string, error)
	VerifyCode(ctx context.Context, held, code, ip string) (string, error)
	Check(ctx context.Context, token string) (door.Session, error)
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
		if otherCredential(r) {
			surface.Refuse(w, http.StatusForbidden, "wrong_audience")
			return
		}
		if !surface.AdmitPost(w, r, g.Origin, maxBody) {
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

// refusals are the door's errors and errBadBody, each with its answer.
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
}

// refuse answers for one of the door's errors, and returns the answer's code.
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

// state says whether the browser is signed in and whether sign-in is open.
func (g *group) state(w http.ResponseWriter, r *http.Request) {
	if err := g.Door.Ready(); err != nil {
		refuse(w, err)
		return
	}
	signedIn := false
	if token := cookie(r, MemberCookie); token != "" {
		_, err := g.Door.Check(r.Context(), token)
		switch {
		case err == nil:
			signedIn = true
		case errors.Is(err, door.ErrSignedOut):
			surface.ClearCookie(w, MemberCookie)
		default:
			refuse(w, err)
			return
		}
	}
	surface.Reply(w, map[string]bool{"signed_in": signedIn, "open": g.Door.Open()})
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

// signOut clears the cookie and asks nothing, so that a member can leave a shared computer
// whatever state the token or the database is in.
func (g *group) signOut(w http.ResponseWriter, _ *http.Request) {
	surface.ClearCookie(w, MemberCookie)
	surface.NoContent(w)
}
