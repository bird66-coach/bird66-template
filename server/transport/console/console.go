// Package console is the operator's route group, served only on the console's own origin.
//
// Every route is registered through guard with its audience: the door (before sign-in) or
// a signed-in operator. No route serves a member, and a request that carries anything a
// member's credential is or will be is refused on every route.
package console

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"mentor.example/server/identity/operator"
	"mentor.example/server/transport/web"
)

// The console's routes.
const (
	IndexPath               = "GET /{$}"
	AssetsPath              = "GET /assets/{file}"
	LicencesPath            = "GET /licences/{file}"
	StatePath               = "GET /v1/console/state"
	CodePath                = "POST /v1/console/enrolment/code"
	VerifyPath              = "POST /v1/console/enrolment/verify"
	PasskeyBeginPath        = "POST /v1/console/passkey/begin"
	PasskeyFinishPath       = "POST /v1/console/passkey/finish"
	SignInBeginPath         = "POST /v1/console/sign-in/begin"
	SignInFinishPath        = "POST /v1/console/sign-in/finish"
	SignOutPath             = "POST /v1/console/sign-out"
	OverviewPath            = "GET /v1/console/overview"
	SessionCookie           = "__Host-console-session"
	EnrolCookie             = "__Host-console-enrol"
	maxBody           int64 = 64 << 10
)

// Audience is who a route serves.
type Audience int

const (
	// Door is anyone at the console's door, before sign-in.
	Door Audience = iota + 1
	// Operator is a signed-in operator.
	Operator
)

// Routes is every console route with its audience, in registration order.
var Routes = []struct {
	Pattern  string
	Audience Audience
}{
	{IndexPath, Door}, {AssetsPath, Door}, {LicencesPath, Door}, {StatePath, Door},
	{CodePath, Door}, {VerifyPath, Door}, {PasskeyBeginPath, Door}, {PasskeyFinishPath, Door},
	{SignInBeginPath, Door}, {SignInFinishPath, Door},
	{SignOutPath, Operator}, {OverviewPath, Operator},
}

// Overview is what the console's Overview shows.
type Overview struct {
	Pack     Pack   `json:"pack"`
	GPU      GPU    `json:"gpu"`
	Sessions string `json:"sessions"`
}

// Pack is the pack's state: verified, with its version and hash, or refused, with the
// reason word.
type Pack struct {
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
	Hash    string `json:"hash,omitempty"`
	Draft   bool   `json:"draft,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// GPU is whether a GPU is configured.
type GPU struct {
	Configured bool `json:"configured"`
}

// Settings are what the composition root gives the route group.
type Settings struct {
	// Host is the console's host and port as a request names it; Origin its origin.
	Host   string
	Origin string

	Door     door
	Overview func(ctx context.Context) Overview
	Log      *slog.Logger

	// Site is the built web site; nil means web.Static().
	Site fs.FS
}

// door is the operator's door, as identity/operator's Service provides it.
type door interface {
	State(ctx context.Context) (operator.State, error)
	SendCode(ctx context.Context) error
	VerifyCode(code string) (string, error)
	TicketLive(ticket string) bool
	BeginRegistration(ctx context.Context, ticket string) (json.RawMessage, string, error)
	FinishRegistration(ctx context.Context, ticket, ceremony string, body []byte) (string, error)
	BeginSignIn() (json.RawMessage, string, error)
	FinishSignIn(ctx context.Context, ceremony string, body []byte) (string, error)
	Session(id string) (string, bool)
	SignOut(id string)
}

type group struct{ Settings }

// Register adds the console's routes to mux, each through guard.
func Register(mux *http.ServeMux, s Settings) {
	if s.Site == nil {
		s.Site = web.Static()
	}
	g := &group{s}
	mux.Handle(IndexPath, g.guard(Door, http.HandlerFunc(g.index)))
	mux.Handle(AssetsPath, g.guard(Door, http.HandlerFunc(g.assets)))
	mux.Handle(LicencesPath, g.guard(Door, http.HandlerFunc(g.licences)))
	mux.Handle(StatePath, g.guard(Door, http.HandlerFunc(g.state)))
	mux.Handle(CodePath, g.guard(Door, http.HandlerFunc(g.code)))
	mux.Handle(VerifyPath, g.guard(Door, http.HandlerFunc(g.verify)))
	mux.Handle(PasskeyBeginPath, g.guard(Door, http.HandlerFunc(g.passkeyBegin)))
	mux.Handle(PasskeyFinishPath, g.guard(Door, http.HandlerFunc(g.passkeyFinish)))
	mux.Handle(SignInBeginPath, g.guard(Door, http.HandlerFunc(g.signInBegin)))
	mux.Handle(SignInFinishPath, g.guard(Door, http.HandlerFunc(g.signInFinish)))
	mux.Handle(SignOutPath, g.guard(Operator, http.HandlerFunc(g.signOut)))
	mux.Handle(OverviewPath, g.guard(Operator, http.HandlerFunc(g.overview)))
}

// policy is every console response's content policy: nothing but the console's own
// origin, no inline script or style, no form, never framed.
const policy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func headers(h http.Header) {
	h.Set("Content-Security-Policy", policy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "publickey-credentials-create=(self), publickey-credentials-get=(self), camera=(), microphone=(), geolocation=()")
}

type operatorKey struct{}

// HostMatches reports whether a request's host names the console's host: the same name,
// case apart, with the origin's default port (443 for https, 80 for http) counted as
// absent, since a browser sends it that way and a proxy may not.
func HostMatches(requestHost, host, origin string) bool {
	if strings.EqualFold(requestHost, host) {
		return true
	}
	if scheme, _, _ := strings.Cut(origin, "://"); scheme == "https" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":443"), host)
	} else if scheme == "http" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":80"), host)
	}
	return false
}

// guard admits a request to its route's audience, or refuses it:
//   - a request for another host is not found;
//   - one carrying a member's credential, or a cookie the console did not set, is refused;
//   - a POST from another origin, or not carrying JSON, is refused;
//   - an operator route without a live session is refused.
func (g *group) guard(aud Audience, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers(w.Header())
		if !HostMatches(r.Host, g.Host, g.Origin) {
			http.NotFound(w, r)
			return
		}
		if memberCredential(r) {
			refuse(w, http.StatusForbidden, "wrong_audience")
			return
		}
		if r.Method == http.MethodPost {
			if r.Header.Get("Origin") != g.Origin {
				refuse(w, http.StatusForbidden, "bad_origin")
				return
			}
			if ct, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); !strings.EqualFold(strings.TrimSpace(ct), "application/json") {
				refuse(w, http.StatusUnsupportedMediaType, "not_json")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		if aud == Operator {
			c, err := r.Cookie(SessionCookie)
			if err != nil {
				refuse(w, http.StatusUnauthorized, "signed_out")
				return
			}
			op, ok := g.Door.Session(c.Value)
			if !ok {
				refuse(w, http.StatusUnauthorized, "signed_out")
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), operatorKey{}, op))
		}
		next.ServeHTTP(w, r)
	})
}

// memberCredential reports whether a request carries anything a member's credential is or
// will be: the member header, an authorization header, or a cookie the console never sets.
func memberCredential(r *http.Request) bool {
	if r.Header.Get("X-Member-ID") != "" || r.Header.Get("Authorization") != "" {
		return true
	}
	for _, c := range r.Cookies() {
		if c.Name != SessionCookie && c.Name != EnrolCookie {
			return true
		}
	}
	return false
}

func refuse(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

func reply(w http.ResponseWriter, v any) { replyStatus(w, http.StatusOK, v) }

func replyStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (g *group) setCookie(w http.ResponseWriter, name, value string, life time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: int(life / time.Second),
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
}

func (g *group) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: "", Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
}

func (g *group) serveFile(w http.ResponseWriter, name, contentType, cache string) {
	b, err := fs.ReadFile(g.Site, name)
	if err != nil {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", cache)
	_, _ = w.Write(b)
}

func (g *group) index(w http.ResponseWriter, r *http.Request) {
	g.serveFile(w, "console/index.html", "text/html; charset=utf-8", "no-cache")
}

var assetTypes = map[string]string{
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".woff2": "font/woff2",
}

func (g *group) assets(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	ct, ok := assetTypes[strings.ToLower(path.Ext(file))]
	if !ok {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	g.serveFile(w, "assets/"+file, ct, "public, max-age=31536000, immutable")
}

func (g *group) licences(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if ext := path.Ext(file); ext != ".md" && ext != ".txt" {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	g.serveFile(w, "licences/"+file, "text/plain; charset=utf-8", "no-cache")
}

func (g *group) signedIn(r *http.Request) bool {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return false
	}
	_, ok := g.Door.Session(c.Value)
	return ok
}

func (g *group) ticket(r *http.Request) string {
	if c, err := r.Cookie(EnrolCookie); err == nil && g.Door.TicketLive(c.Value) {
		return c.Value
	}
	return ""
}

func (g *group) state(w http.ResponseWriter, r *http.Request) {
	st, err := g.Door.State(r.Context())
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	reply(w, map[string]bool{"enrolled": st.Enrolled, "signed_in": g.signedIn(r), "ticket": g.ticket(r) != ""})
}

// code sends a code to the configured address. It answers the same whatever happened.
func (g *group) code(w http.ResponseWriter, r *http.Request) {
	if err := g.Door.SendCode(r.Context()); err != nil {
		reason := "relay_failed"
		if errors.Is(err, operator.ErrRateLimited) {
			reason = "rate_limited"
		}
		g.Log.Warn("enrolment code not sent", "reason", reason)
	} else {
		g.Log.Info("enrolment code sent")
	}
	replyStatus(w, http.StatusAccepted, map[string]string{"status": "requested"})
}

func decode(r *http.Request, v any) bool {
	b, err := io.ReadAll(r.Body)
	return err == nil && json.Unmarshal(b, v) == nil
}

func (g *group) verify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	if !sixDigits.MatchString(strings.TrimSpace(body.Code)) {
		// Not a code at all: refused here, so a stray submit does not spend an attempt.
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	tk, err := g.Door.VerifyCode(body.Code)
	switch {
	case errors.Is(err, operator.ErrCodeWrong):
		refuse(w, http.StatusBadRequest, "code_wrong")
		return
	case err != nil:
		refuse(w, http.StatusBadRequest, "code_spent")
		return
	}
	g.setCookie(w, EnrolCookie, tk, operator.TicketLifetime)
	reply(w, map[string]string{"status": "verified"})
}

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

func (g *group) passkeyBegin(w http.ResponseWriter, r *http.Request) {
	opts, cer, err := g.Door.BeginRegistration(r.Context(), g.ticket(r))
	switch {
	case errors.Is(err, operator.ErrNoTicket):
		refuse(w, http.StatusUnauthorized, "no_ticket")
		return
	case errors.Is(err, operator.ErrEmailChanged):
		refuse(w, http.StatusConflict, "operator_email_changed")
		return
	case errors.Is(err, operator.ErrRateLimited):
		refuse(w, http.StatusTooManyRequests, "rate_limited")
		return
	case errors.Is(err, operator.ErrStore):
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	case err != nil:
		refuse(w, http.StatusServiceUnavailable, "ceremony_failed")
		return
	}
	reply(w, map[string]any{"ceremony": cer, "options": opts})
}

type finishBody struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
}

func (g *group) passkeyFinish(w http.ResponseWriter, r *http.Request) {
	var body finishBody
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	sess, err := g.Door.FinishRegistration(r.Context(), g.ticket(r), body.Ceremony, body.Credential)
	switch {
	case errors.Is(err, operator.ErrNoTicket):
		refuse(w, http.StatusUnauthorized, "no_ticket")
		return
	case errors.Is(err, operator.ErrEmailChanged):
		refuse(w, http.StatusConflict, "operator_email_changed")
		return
	case errors.Is(err, operator.ErrStore):
		g.Log.Warn("passkey not registered", "reason", "store_failed")
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	case err != nil:
		g.Log.Warn("passkey not registered", "reason", "ceremony_failed")
		refuse(w, http.StatusBadRequest, "ceremony_failed")
		return
	}
	g.Log.Info("passkey registered")
	g.clearCookie(w, EnrolCookie)
	g.setCookie(w, SessionCookie, sess, operator.SessionLifetime)
	reply(w, map[string]string{"status": "signed_in"})
}

func (g *group) signInBegin(w http.ResponseWriter, r *http.Request) {
	opts, cer, err := g.Door.BeginSignIn()
	switch {
	case errors.Is(err, operator.ErrRateLimited):
		refuse(w, http.StatusTooManyRequests, "rate_limited")
		return
	case err != nil:
		refuse(w, http.StatusServiceUnavailable, "ceremony_failed")
		return
	}
	reply(w, map[string]any{"ceremony": cer, "options": opts})
}

func (g *group) signInFinish(w http.ResponseWriter, r *http.Request) {
	var body finishBody
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	sess, err := g.Door.FinishSignIn(r.Context(), body.Ceremony, body.Credential)
	if errors.Is(err, operator.ErrStore) {
		g.Log.Warn("operator sign-in refused", "reason", "store_failed")
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	if err != nil {
		reason := "ceremony_failed"
		switch {
		case errors.Is(err, operator.ErrUnknownCredential):
			reason = "unknown_credential"
		case errors.Is(err, operator.ErrCloneWarning):
			reason = "clone_warning"
		}
		g.Log.Warn("operator sign-in refused", "reason", reason)
		refuse(w, http.StatusUnauthorized, "sign_in_refused")
		return
	}
	g.Log.Info("operator signed in")
	g.setCookie(w, SessionCookie, sess, operator.SessionLifetime)
	reply(w, map[string]string{"status": "signed_in"})
}

func (g *group) signOut(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookie); err == nil {
		g.Door.SignOut(c.Value)
	}
	g.clearCookie(w, SessionCookie)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (g *group) overview(w http.ResponseWriter, r *http.Request) {
	reply(w, g.Overview(r.Context()))
}
