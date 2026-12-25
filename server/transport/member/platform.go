package member

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"mentor.example/server/identity/federation"
	door "mentor.example/server/identity/member"
	"mentor.example/server/identity/provider"
	"mentor.example/server/transport/surface"
)

// The instance as the identity provider of the operator's platforms, and the operator's own
// provider as a way into the instance.

// platformDoor is what a platform and the continue screen ask, as identity/provider's Service
// provides it.
type platformDoor interface {
	Discovery() []byte
	KeySet(r *http.Request) (provider.Answer, error)
	Authorize(r *http.Request, ip string) (provider.Begun, error)
	Token(r *http.Request, form url.Values) provider.Answer
	Userinfo(r *http.Request) provider.Answer

	Waiting(ctx context.Context, browser string, who *door.Session) (provider.Waiting, error)
	Continue(ctx context.Context, browser, asked string, who door.Session, shareEmail bool) (string, error)
	Cancel(browser, asked string) (string, error)
	AsksNewSignIn(browser string) bool
}

// providerDoor is the operator's provider, as identity/federation's Service reaches it.
type providerDoor interface {
	Begin(ctx context.Context, ip string, fresh bool) (location, browser string, err error)
	Finish(ctx context.Context, browser, code, state string) (federation.Person, error)
}

// send answers a platform: JSON that nothing keeps.
func send(w http.ResponseWriter, a provider.Answer) {
	if a.Authenticate != "" {
		w.Header().Set("WWW-Authenticate", a.Authenticate)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.Body)
}

func (g *group) discovery(w http.ResponseWriter, _ *http.Request) {
	send(w, provider.Answer{Status: http.StatusOK, Body: g.Platforms.Discovery()})
}

func (g *group) keys(w http.ResponseWriter, r *http.Request) {
	a, err := g.Platforms.KeySet(r)
	if err != nil {
		refuse(w, err)
		return
	}
	send(w, a)
}

// authorize sends the browser on: to the continue screen with the name its request is filed
// under, or back to the platform with a refusal. The name is in the cookie and never in the
// address, so that only the browser that came here can answer.
func (g *group) authorize(w http.ResponseWriter, r *http.Request) {
	begun, err := g.Platforms.Authorize(r, surface.ClientIP(r, g.ClientIPHeader))
	if err != nil {
		g.refusePlatform(w, err)
		return
	}
	switch {
	case begun.Browser != "":
		surface.SetCookie(w, ContinueCookie, begun.Browser, provider.RequestLifetime)
	case begun.Location == provider.ContinuePath:
		surface.ClearCookie(w, ContinueCookie)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Location", begun.Location)
	w.WriteHeader(http.StatusFound)
}

// token reads a form of its bounded size, and nothing of the address.
func (g *group) token(w http.ResponseWriter, r *http.Request) {
	form, ok := formOf(w, r)
	if !ok {
		g.Log.Info("platform sign-in refused", "reason", "invalid_request")
		surface.Refuse(w, http.StatusBadRequest, "invalid_request")
		return
	}
	send(w, g.Platforms.Token(r, form))
}

func formOf(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	ct, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
	if !strings.EqualFold(strings.TrimSpace(ct), "application/x-www-form-urlencoded") {
		return nil, false
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bodyLimit(r.Pattern)))
	if err != nil {
		return nil, false
	}
	form, err := url.ParseQuery(string(b))
	return form, err == nil
}

func (g *group) userinfo(w http.ResponseWriter, r *http.Request) { send(w, g.Platforms.Userinfo(r)) }

// refusePlatform is refuse with its log line, which carries the answer's code alone.
func (g *group) refusePlatform(w http.ResponseWriter, err error) {
	g.Log.Info("platform sign-in refused", "reason", refuse(w, err))
}

// waiting tells the page which platform's request its browser holds.
func (g *group) waiting(w http.ResponseWriter, r *http.Request) {
	se, ok := g.visitor(w, r)
	if !ok {
		return
	}
	held, err := g.Platforms.Waiting(r.Context(), cookie(r, ContinueCookie), se)
	switch {
	case err == nil:
		surface.Reply(w, map[string]any{
			"waiting": true, "request": held.Asked, "platform": held.Platform, "open": held.Open,
			"signed_in": se != nil, "again": held.Again, "asks_email": held.Email, "has_email": held.HasEmail,
		})
	case errors.Is(err, provider.ErrGone):
		surface.Reply(w, map[string]bool{"waiting": false})
	default:
		refuse(w, err)
	}
}

// goOn is the member's yes. The answer's address holds the code, under the platform's PKCE.
//
// A refusal leaves the cookie: it may name a later request than the one the press was for.
func (g *group) goOn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Asked      string `json:"request"`
		ShareEmail bool   `json:"share_email"`
	}
	if !surface.Decode(r, &body) {
		g.refusePlatform(w, errBadBody)
		return
	}
	location, err := g.Platforms.Continue(r.Context(), cookie(r, ContinueCookie), body.Asked, sessionOf(r.Context()), body.ShareEmail)
	if err != nil {
		g.refusePlatform(w, err)
		return
	}
	surface.ClearCookie(w, ContinueCookie)
	surface.Reply(w, map[string]string{"location": location})
}

// cancel is the member's no, or a visitor's.
func (g *group) cancel(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Asked string `json:"request"`
	}
	if !surface.Decode(r, &body) {
		g.refusePlatform(w, errBadBody)
		return
	}
	location, err := g.Platforms.Cancel(cookie(r, ContinueCookie), body.Asked)
	if err != nil {
		g.refusePlatform(w, err)
		return
	}
	surface.ClearCookie(w, ContinueCookie)
	surface.Reply(w, map[string]string{"location": location})
}

// refuseProvider is refuse with its log line, which carries the answer's code alone.
func (g *group) refuseProvider(w http.ResponseWriter, err error) {
	g.Log.Info("provider sign-in refused", "reason", refuse(w, err))
}

// providerBegin gives the address of the operator's provider. When the platform's request that
// waits asks for a new sign-in, so does this one: the provider would otherwise answer from an
// old one.
func (g *group) providerBegin(w http.ResponseWriter, r *http.Request) {
	fresh := g.Platforms.AsksNewSignIn(cookie(r, ContinueCookie))
	location, browser, err := g.Provider.Begin(r.Context(), surface.ClientIP(r, g.ClientIPHeader), fresh)
	if err != nil {
		g.refuseProvider(w, err)
		return
	}
	surface.SetCookie(w, ProviderCookie, browser, federation.AttemptLifetime)
	surface.Reply(w, map[string]string{"location": location})
}

func (g *group) providerFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if !surface.Decode(r, &body) {
		g.refuseProvider(w, errBadBody)
		return
	}
	who, err := g.Provider.Finish(r.Context(), cookie(r, ProviderCookie), body.Code, body.State)
	if err != nil {
		g.refuseProvider(w, err)
		return
	}
	token, err := g.Door.SignInByHost(r.Context(), door.HostIdentity{Issuer: who.Issuer, Subject: who.Subject}, who.Email, surface.ClientIP(r, g.ClientIPHeader))
	if err != nil {
		g.refuseProvider(w, err)
		return
	}
	surface.ClearCookie(w, ProviderCookie)
	surface.SetCookie(w, MemberCookie, token, door.TokenLifetime)
	surface.Reply(w, map[string]string{"status": "signed_in"})
}
