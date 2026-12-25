// Package provider is this instance as the identity provider of the platforms its operator
// registered: the authorization code flow of OpenID Connect, with PKCE, for a member who is
// signed in here (FR-50; D-11; AD-17).
//
// The protocol is the library's, github.com/zitadel/oidc. It asks less than this instance
// does: it lets a platform go without PKCE, takes the plain method, other response modes and
// prompt=none, and spends a code once only if its store does. What it lacks is asked here,
// before it is called or in the store it calls. Five of its handlers' work is used, each by
// itself, and its router never: its other endpoints have no address.
//
// Requests, codes and access tokens live in this process's memory and nowhere else, so a
// restart forgets them. No log line carries a member, a subject, an address, a code, a state,
// a secret or a redirect address.
package provider

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"mentor.example/server/identity"
	"mentor.example/server/identity/member"
	storemember "mentor.example/server/storage/member"
)

// How long each thing lives, and how many requests are held at once: anybody can begin one.
const (
	RequestLifetime = 10 * time.Minute
	CodeLifetime    = time.Minute
	TokenLifetime   = 5 * time.Minute

	MaxRequests = 10_000

	// MaxQuery is the longest query an authorization request may have, in bytes.
	MaxQuery = 4 << 10
)

// startsByIP is how many sign-ins one internet address may begin.
var startsByIP = identity.Rule{Max: 100, Window: time.Hour}

// ContinuePath is the app's page that asks the member.
const ContinuePath = "/continue"

// The errors a route answers for. None carries a value.
var (
	ErrNotReady    = errors.New("provider: the instance is not ready")
	ErrTooMany     = errors.New("provider: too many sign-ins begun from one internet address")
	ErrGone        = errors.New("provider: no such request is waiting in this browser")
	ErrSignInAgain = errors.New("provider: the platform asks for a newer sign-in")
	ErrClosed      = errors.New("provider: the platform may not serve")
	ErrNoAddress   = errors.New("provider: there is no address to share, or none was asked for")
	ErrUnavailable = errors.New("provider: the store failed")
)

// The reasons a sign-in is refused at its start, as the log has them.
const (
	reasonUnknownPlatform = "unknown_platform"
	reasonRedirectURI     = "redirect_uri"
	reasonNoPKCE          = "no_pkce"
	reasonBadRequest      = "bad_request"
	reasonPromptNone      = "prompt_none"
	reasonNoRecord        = "no_record"
	reasonBusy            = "busy"
	reasonFault           = "library_fault" // the library, or the store under it, fell
)

// members is what is read of a member here.
type members interface {
	Exists(ctx context.Context, id storemember.MemberID) (bool, error)
	LoginIdentifierOf(ctx context.Context, id storemember.MemberID) (storemember.LoginIdentifier, error)
}

// Settings are what the composition root gives.
type Settings struct {
	// Origin is the app's origin, which is the issuer.
	Origin string

	Ready func() error

	// Platforms are the platforms the served snapshot holds. They are asked for at every
	// question, so one that is taken out, or whose record is withdrawn, stops at once.
	Platforms func() []Platform

	// Subject is the identifier one platform is given for a member, and no other platform is
	// (core.PairwiseSubject).
	Subject func(clientID string, id storemember.MemberID) string

	Log *slog.Logger

	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// Platform is one platform the operator registered. Open is whether its records are complete:
// only then does it sign a member in.
type Platform struct {
	ClientID     string
	Name         string
	SecretSHA256 string // of the secret's characters, in hexadecimal
	RedirectURIs []string
	Open         bool
}

// Service is the provider.
type Service struct {
	settings Settings
	members  members
	starts   *identity.Limiter
	library  *op.Provider
	store    *store

	// Keys sign the ID tokens, and the console rotates them.
	Keys *member.Keys[*idKey]
}

// New returns the provider. keys are the ID token's (NewKeys). It makes no call to anyone.
func New(m members, keys *member.Keys[*idKey], set Settings) (*Service, error) {
	if set.Now == nil {
		set.Now = time.Now
	}
	s := &Service{settings: set, members: m, starts: identity.NewLimiter(startsByIP), Keys: keys}
	s.store = newStore(s)
	conf := &op.Config{CodeMethodS256: true, AuthMethodPost: true}
	if _, err := rand.Read(conf.CryptoKey[:]); err != nil {
		return nil, fmt.Errorf("provider: %w", err)
	}
	options := []op.Option{op.WithCORSOptions(nil)}
	if strings.HasPrefix(set.Origin, "http://") { // config takes http for a local name alone
		options = append(options, op.WithAllowInsecure())
	}
	library, err := op.NewProvider(conf, s.store, op.StaticIssuer(set.Origin), options...)
	if err != nil {
		return nil, fmt.Errorf("provider: %w", err)
	}
	s.library = library
	return s, nil
}

// platform is the served platform of an identifier.
func (s *Service) platform(id string) (Platform, bool) {
	platforms := s.settings.Platforms()
	i := slices.IndexFunc(platforms, func(p Platform) bool { return p.ClientID == id })
	if i < 0 {
		return Platform{}, false
	}
	return platforms[i], true
}

// issued puts the issuer in the context, as the library's own router does: without it the ID
// token names none.
func (s *Service) issued(ctx context.Context) context.Context {
	return op.ContextWithIssuer(ctx, s.settings.Origin)
}

func (s *Service) refused(reason string) {
	s.settings.Log.Info("platform sign-in refused", "reason", reason)
}

// Begun is where a sign-in's start sends the browser. Browser is the random name the request
// is held under, for a cookie of that browser, and is empty when there is no request.
type Begun struct {
	Location string
	Browser  string
}

// challengeForm is an S256 code challenge: 32 bytes as base64url.
var challengeForm = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// Authorize begins a sign-in for the query a platform sent the browser with. A platform that
// is not served, or an address not byte for byte one of its own, gets nothing at all: the
// browser goes to the app's page, which says there is no sign-in to finish. So does a query that
// is too long or does not read as one. Every other fault goes back to the platform, as the
// protocol says.
func (s *Service) Authorize(r *http.Request, ip string) (Begun, error) {
	if s.settings.Ready() != nil {
		return Begun{}, ErrNotReady
	}
	if !s.starts.Allow(ip, s.settings.Now()) {
		return Begun{}, ErrTooMany
	}
	nowhere := Begun{Location: ContinuePath}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(r.URL.RawQuery) > MaxQuery || len(query["client_id"]) != 1 {
		s.refused(reasonUnknownPlatform)
		return nowhere, nil
	}
	platform, there := s.platform(query["client_id"][0])
	if !there {
		s.refused(reasonUnknownPlatform)
		return nowhere, nil
	}
	if uris := query["redirect_uri"]; len(uris) != 1 || !slices.Contains(platform.RedirectURIs, uris[0]) {
		s.refused(reasonRedirectURI)
		return nowhere, nil
	}
	asked, no := readable(query)
	if no != nil {
		s.refused(reasonBadRequest)
		return s.back(query["redirect_uri"][0], query.Get("state"), no)
	}
	var begun start
	answer := newAnswer()
	r = r.Clone(context.WithValue(s.issued(r.Context()), startKey{}, &begun))
	r.URL.RawQuery, r.Form = asked.Encode(), nil
	if !s.answered(func() { op.Authorize(answer, r, s.library) }) {
		s.refused(reasonBadRequest)
		return s.back(asked.Get("redirect_uri"), asked.Get("state"), oidc.ErrInvalidRequest())
	}
	location := answer.header.Get("Location")
	switch {
	case begun.browser != "" && location == ContinuePath:
		return Begun{Location: location, Browser: begun.browser}, nil
	case answer.status != http.StatusFound || location == ContinuePath:
		// The library refused what was asked above. Its answer is a line of plain text.
		s.refused(reasonRedirectURI)
		return nowhere, nil
	}
	if begun.reason == "" { // the library's own refusal
		begun.reason = reasonBadRequest
	}
	s.refused(begun.reason)
	return Begun{Location: asRegistered(asked.Get("redirect_uri"), asked.Get("state"), location)}, nil
}

// parameters are those of an authorization request the library is handed. It would read any
// spelling of a name, one that is given in two of them by chance, and an id_token_hint that
// brings it down; the rest, that hint among them, have no meaning here and may be ignored.
var parameters = []string{
	"client_id", "redirect_uri", "response_type", "response_mode", "scope", "state", "nonce",
	"code_challenge", "code_challenge_method", "prompt", "max_age",
}

// readable is a query as the library is handed it, or the protocol's refusal of what the
// library would take, or would refuse with a line of text or another word.
func readable(query url.Values) (url.Values, *oidc.Error) {
	out := url.Values{}
	for _, name := range parameters {
		if len(query[name]) > 1 {
			return nil, oidc.ErrInvalidRequest().WithDescription("a parameter is given twice")
		}
		if value := query.Get(name); value != "" { // one sent empty counts as not sent
			out.Set(name, value)
		}
	}
	switch kind := out.Get("response_type"); {
	case query.Get("request") != "":
		return nil, &oidc.Error{ErrorType: "request_not_supported"}
	case query.Get("request_uri") != "":
		return nil, &oidc.Error{ErrorType: "request_uri_not_supported"}
	case kind == "":
		return nil, oidc.ErrInvalidRequest().WithDescription("response_type is required")
	case kind != string(oidc.ResponseTypeCode):
		return nil, &oidc.Error{ErrorType: "unsupported_response_type", Description: "response_type must be code"}
	}
	if age := out.Get("max_age"); age != "" {
		if _, err := strconv.ParseUint(age, 10, 64); err != nil {
			return nil, oidc.ErrInvalidRequest().WithDescription("max_age must be a number of seconds")
		}
	}
	return out, nil
}

// back sends the browser to the platform with a refusal.
func (s *Service) back(redirectURI, state string, no *oidc.Error) (Begun, error) {
	location, err := s.refusalAt(redirectURI, state, no)
	return Begun{Location: location}, err
}

func (s *Service) refusalAt(redirectURI, state string, no *oidc.Error) (string, error) {
	return answerAt(redirectURI, refusalOf(string(no.ErrorType), no.Description, state)), nil
}

func refusalOf(kind, description, state string) url.Values {
	said := url.Values{"error": {kind}}
	if description != "" {
		said.Set("error_description", description)
	}
	if state != "" {
		said.Set("state", state)
	}
	return said
}

// asRegistered is a refusal the library sends a platform, at the address as it is registered.
// The library's answer comes last in the query it wrote, or is the fragment, which is where a
// platform that asked for that response mode is answered.
func asRegistered(redirectURI, state, location string) string {
	kind, description, fragment := string(oidc.ErrInvalidRequest().ErrorType), "", false
	if u, err := url.Parse(location); err == nil {
		said, had := u.Query(), mustQuery(redirectURI)
		if fragment = u.Fragment != ""; fragment {
			said, had = mustQuery("?"+u.Fragment), nil
		}
		last := func(name string) string {
			given := said[name]
			if len(given) <= len(had[name]) {
				return ""
			}
			return given[len(given)-1]
		}
		if word := last("error"); word != "" {
			kind, description = word, last("error_description")
		}
	}
	if fragment {
		return redirectURI + "#" + refusalOf(kind, description, state).Encode()
	}
	return answerAt(redirectURI, refusalOf(kind, description, state))
}

// mustQuery is what an address holds of a query, as far as it can be read.
func mustQuery(uri string) url.Values {
	_, raw, _ := strings.Cut(uri, "?")
	read, _ := url.ParseQuery(raw)
	return read
}

// answerAt is a platform's address with an answer after it. The address stays as the operator
// registered it, byte for byte: a query in it is the platform's own, and the library would
// sort it, write it again in its own spelling and drop what it could not read.
func answerAt(redirectURI string, said url.Values) string {
	join := "?"
	switch {
	case strings.HasSuffix(redirectURI, "?"), strings.HasSuffix(redirectURI, "&"):
		join = ""
	case strings.Contains(redirectURI, "?"):
		join = "&"
	}
	return redirectURI + join + said.Encode()
}

// answered runs one of the library's handlers and reports whether it came to its end. A token
// whose claims are the word null brings the library down (v3.51.6), and anybody can send one.
// The log says that it fell, and nothing of what was sent: a fault of this instance's own
// would otherwise look like a platform's bad request.
func (s *Service) answered(handle func()) (ok bool) {
	defer func() {
		if !ok {
			_ = recover()
			s.settings.Log.Warn("platform sign-in refused", "reason", reasonFault)
		}
	}()
	handle()
	return true
}

// start is what the store tells of a request it was asked to hold.
type start struct{ browser, reason string }
type startKey struct{}

// admit is what the library does not ask of a request whose address is right.
func (s *Service) admit(a *oidc.AuthRequest) (*request, string, error) {
	switch {
	case a.CodeChallengeMethod != oidc.CodeChallengeMethodS256 || !challengeForm.MatchString(a.CodeChallenge):
		return nil, reasonNoPKCE, oidc.ErrInvalidRequest().WithDescription("PKCE with S256 is required")
	case a.ResponseMode != "" && a.ResponseMode != oidc.ResponseModeQuery:
		return nil, reasonBadRequest, oidc.ErrInvalidRequest().WithDescription("response_mode must be query")
	case !slices.Contains(a.Scopes, oidc.ScopeOpenID):
		return nil, reasonBadRequest, oidc.ErrInvalidScope().WithDescription("the openid scope is required")
	case slices.Contains(a.Prompt, oidc.PromptNone):
		return nil, reasonPromptNone, oidc.ErrLoginRequired().WithDescription("this provider always asks the member")
	}
	platform, there := s.platform(a.ClientID)
	if !there {
		return nil, reasonUnknownPlatform, oidc.ErrInvalidRequestRedirectURI()
	}
	if !platform.Open {
		return nil, reasonNoRecord, unavailable()
	}
	req := &request{
		client: a.ClientID, redirectURI: a.RedirectURI, state: a.State, nonce: a.Nonce, challenge: a.CodeChallenge,
		email: slices.Contains(a.Scopes, oidc.ScopeEmail), begun: s.settings.Now(),
	}
	// The library makes prompt=login an age of nothing.
	if a.MaxAge != nil && *a.MaxAge < uint(member.TokenLifetime/time.Second) {
		req.again, req.maxAge = true, time.Duration(*a.MaxAge)*time.Second
	}
	return req, "", nil
}

func unavailable() *oidc.Error {
	return &oidc.Error{ErrorType: "temporarily_unavailable", Description: "this sign-in is not open right now"}
}

// Waiting is the request a browser has to finish, as its member is told of it.
type Waiting struct {
	Asked    string // names this one request, for the press that answers it
	Platform string // its name
	Open     bool   // its records let it sign members in
	Again    bool   // it asks for a newer sign-in than the member's
	Email    bool   // it asks for the member's address
	HasEmail bool   // and there is one
}

// Waiting is the request held under a browser's name. who is nil for a visitor who is not
// signed in.
func (s *Service) Waiting(ctx context.Context, browser string, who *member.Session) (Waiting, error) {
	req, platform, ok := s.held(browser)
	if !ok {
		return Waiting{}, ErrGone
	}
	w := Waiting{Asked: req.id, Platform: platform.Name, Open: platform.Open, Email: req.email}
	if who == nil {
		return w, nil
	}
	w.Again = req.asksAgain(*who)
	if req.email {
		address, err := s.address(ctx, who.Member)
		if err != nil {
			return Waiting{}, err
		}
		w.HasEmail = address != ""
	}
	return w, nil
}

// AsksNewSignIn reports whether the request under a browser's name asks for a new sign-in, so
// that another provider is not left to answer from an old one.
func (s *Service) AsksNewSignIn(browser string) bool {
	req, _, ok := s.held(browser)
	return ok && req.again
}

// held is the live request under a browser's name, with its platform as it is served now. A
// request whose platform or address has left the served snapshot is dropped: nothing goes to
// an address the operator has withdrawn.
func (s *Service) held(browser string) (request, Platform, bool) {
	req, ok := s.store.requests.Peek(browser)
	if !ok {
		return request{}, Platform{}, false
	}
	platform, there := s.platform(req.client)
	if !there || !slices.Contains(platform.RedirectURIs, req.redirectURI) {
		s.store.requests.Take(browser)
		return request{}, Platform{}, false
	}
	return req, platform, true
}

func (s *Service) address(ctx context.Context, id storemember.MemberID) (string, error) {
	login, err := s.members.LoginIdentifierOf(ctx, id)
	if err != nil {
		return "", ErrUnavailable
	}
	return string(login), nil
}

// Continue answers a request with yes, and returns the platform's address with a code. asked
// is the request the member's screen named: another platform may have begun a sign-in in this
// browser since, and a yes to one is never given to another. On ErrSignInAgain, ErrClosed and
// ErrNotReady the request is still there, and on ErrUnavailable unless the code was not kept.
func (s *Service) Continue(ctx context.Context, browser, asked string, who member.Session, shareEmail bool) (string, error) {
	if s.settings.Ready() != nil {
		return "", ErrNotReady
	}
	req, platform, ok := s.held(browser)
	if !ok || req.id != asked {
		return "", ErrGone
	}
	if !platform.Open {
		return "", ErrClosed
	}
	if req.asksAgain(who) {
		return "", ErrSignInAgain
	}
	address := ""
	if shareEmail {
		if !req.email {
			return "", ErrNoAddress
		}
		var err error
		if address, err = s.address(ctx, who.Member); err != nil {
			return "", err
		}
		if address == "" {
			return "", ErrNoAddress
		}
	}
	if req, ok = s.store.requests.TakeIf(browser, func(r request) bool { return r.id == asked }); !ok {
		return "", ErrGone
	}
	req.member, req.subject = who.Member, s.settings.Subject(req.client, who.Member)
	req.shared, req.signedInAt = address, who.SignedInAt
	made, err := op.BuildAuthResponseCodeResponsePayload(context.WithValue(s.issued(ctx), answeredKey{}, &req), &req, s.library)
	if err != nil {
		return "", ErrUnavailable
	}
	said := url.Values{"code": {made.Code}}
	if made.State != "" {
		said.Set("state", made.State)
	}
	return answerAt(req.redirectURI, said), nil
}

// Cancel answers a request with no, and returns the platform's address with the refusal.
func (s *Service) Cancel(browser, asked string) (string, error) {
	if req, _, ok := s.held(browser); !ok || req.id != asked {
		return "", ErrGone
	}
	req, ok := s.store.requests.TakeIf(browser, func(r request) bool { return r.id == asked })
	if !ok {
		return "", ErrGone
	}
	return s.refusalAt(req.redirectURI, req.state, oidc.ErrAccessDenied().WithDescription("the member said no"))
}
