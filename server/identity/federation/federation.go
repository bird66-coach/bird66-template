// Package federation signs a member in through the identity provider the operator already
// runs: OpenID Connect's code flow with PKCE, state and nonce, the instance being the one that
// asks (FR-50; D-11; AD-17).
//
// It holds the one HTTP client under identity. That client calls the issuer's host and the
// hosts the issuer's own document names for its tokens and keys, and no other; it follows no
// redirect and uses no proxy. Attempts live in memory, so a restart forgets them. The
// provider's tokens are read once and dropped, and no log line carries a value of theirs.
package federation

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"mentor.example/server/identity"
)

const (
	// AttemptLifetime is how long a member may take at the provider, and MaxAttempts how many
	// may be there at once: anybody can begin one.
	AttemptLifetime = 10 * time.Minute
	MaxAttempts     = 10_000

	// DocumentLifetime is how long the provider's document is used before it is read again,
	// and RetryAfter how long nobody asks again after it could not be read.
	DocumentLifetime = 24 * time.Hour
	RetryAfter       = time.Minute

	callTimeout       = 10 * time.Second
	maxAnswer   int64 = 1 << 20
	maxSubject        = 255
)

// startsByIP is how many sign-ins one internet address may begin.
var startsByIP = identity.Rule{Max: 100, Window: time.Hour}

// The errors a route answers for. None carries a value.
var (
	ErrNotReady    = errors.New("federation: the instance is not ready")
	ErrTooMany     = errors.New("federation: too many sign-ins begun from one internet address")
	ErrClosed      = errors.New("federation: no provider may serve")
	ErrUnavailable = errors.New("federation: the provider does not answer")
	ErrBusy        = errors.New("federation: no place free")
	ErrRefused     = errors.New("federation: the sign-in did not work")
)

// Provider is the operator's provider as the served snapshot has it. Open is whether its
// record is complete.
type Provider struct {
	Issuer   string
	ClientID string
	Open     bool
}

// Person is who the provider says signed in. Email is the address it says it has verified,
// or empty.
type Person struct{ Issuer, Subject, Email string }

// Settings are what the composition root gives.
type Settings struct {
	// ReturnURL is where the provider sends the member back, on the app's origin.
	ReturnURL string

	// ClientSecret is this instance's at the provider, or empty: it then proves itself with
	// PKCE alone.
	ClientSecret string

	Ready func() error

	// Provider is the one the served snapshot names, asked for at every question. False is
	// that it names none.
	Provider func() (Provider, bool)

	// Address holds an address to the rule for the issuer: its form, and whose host it is.
	Address func(uri string) bool

	// Outbound is the hosts this instance may call, asked for before every call.
	Outbound func() []string

	// Read is called when the provider's document has been read and may name other hosts.
	Read func()

	Log *slog.Logger

	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// Service signs members in through the provider.
type Service struct {
	settings Settings
	starts   *identity.Limiter
	attempts *identity.Shelf[attempt]
	client   *http.Client

	document atomic.Pointer[document]

	mu    sync.Mutex // held while the document is read
	tried atomic.Pointer[try]

	// unanswered counts the calls that brought no answer. go-oidc hands on a failure to
	// fetch the keys as text, among its refusals of a token.
	unanswered atomic.Int64
}

// attempt is one member at the provider.
type attempt struct {
	of                     Provider
	state, nonce, verifier string
}

// document is the provider's own, read and held to the rules.
type document struct {
	issuer   string
	hosts    []string // of its token and key addresses
	provider *gooidc.Provider
	style    oauth2.AuthStyle // how the client secret is sent
	readAt   time.Time
}

// try is the last time a document was asked for.
type try struct {
	issuer string
	at     time.Time
	failed bool
}

// New returns the service. It makes no call to anyone.
func New(set Settings) *Service {
	if set.Now == nil {
		set.Now = time.Now
	}
	s := &Service{
		settings: set, starts: identity.NewLimiter(startsByIP),
		attempts: identity.NewShelf[attempt](MaxAttempts, AttemptLifetime, set.Now),
	}
	s.client = &http.Client{
		Timeout:       callTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &held{s: s, under: &http.Transport{
			Proxy: nil, DialContext: (&net.Dialer{Timeout: callTimeout}).DialContext,
			TLSHandshakeTimeout: callTimeout, MaxIdleConns: 4, IdleConnTimeout: time.Minute, ForceAttemptHTTP2: true,
		}},
	}
	return s
}

// errHeld is a call the client does not make, or an answer it does not read.
var errHeld = errors.New("federation: that call is not made")

// held is the client's transport: it asks before each call whether it may be made, and reads
// no more of an answer than its bound.
type held struct {
	s     *Service
	under http.RoundTripper
}

func (h *held) RoundTrip(r *http.Request) (*http.Response, error) {
	if !h.s.mayCall(r.URL) {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		h.s.unanswered.Add(1)
		return nil, errHeld
	}
	res, err := h.under.RoundTrip(r)
	if err != nil {
		h.s.unanswered.Add(1)
		return nil, err
	}
	if noAnswer(res.StatusCode) || r.Method == http.MethodGet && res.StatusCode != http.StatusOK {
		h.s.unanswered.Add(1)
	}
	res.Body = &bounded{ReadCloser: res.Body, left: maxAnswer, over: func() { h.s.unanswered.Add(1) }}
	return res, nil
}

// noAnswer reports a status that says nothing of what was asked: the provider is in trouble, or
// has too much to do.
func noAnswer(status int) bool { return status >= 500 || status == http.StatusTooManyRequests }

// bounded fails a read past its bound, so that an answer that is too long is no answer, and
// not one cut short.
type bounded struct {
	io.ReadCloser
	left int64
	over func()
}

func (b *bounded) Read(p []byte) (int, error) {
	if int64(len(p)) > b.left+1 {
		p = p[:b.left+1]
	}
	n, err := b.ReadCloser.Read(p)
	if b.left -= int64(n); b.left < 0 {
		b.over()
		return 0, errHeld
	}
	if err != nil && !errors.Is(err, io.EOF) { // cut short, or too slow
		b.over()
	}
	return n, err
}

// mayCall is asked before every call: the provider's record is complete, the address holds to
// the rule, its host is the issuer's or one its document names, and that host is on the
// outbound list.
func (s *Service) mayCall(u *url.URL) bool {
	of, there := s.settings.Provider()
	if !there || !of.Open || u.User != nil || !s.settings.Address(u.Scheme+"://"+u.Host+"/") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != hostOf(of.Issuer) {
		doc := s.document.Load()
		if doc == nil || doc.issuer != of.Issuer || !slices.Contains(doc.hosts, host) {
			return false
		}
	}
	return slices.Contains(s.settings.Outbound(), host)
}

func hostOf(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// Hosts is the hosts the provider's document adds to the issuer's own, none before it is
// read.
func (s *Service) Hosts() []string {
	of, there := s.settings.Provider()
	doc := s.document.Load()
	if !there || doc == nil || doc.issuer != of.Issuer {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(doc.hosts), func(h string) bool { return h == hostOf(of.Issuer) })
}

// Status is what the console shows of the served provider's document.
type Status struct {
	Asked    bool     // it has been asked for
	Answered bool     // and the last time it was, it was read
	Hosts    []string // what it adds
}

// Status is the state of the document of the provider being served.
func (s *Service) Status() Status {
	of, there := s.settings.Provider()
	last := s.tried.Load()
	if !there || last == nil || last.issuer != of.Issuer {
		return Status{}
	}
	return Status{Asked: true, Answered: !last.failed, Hosts: s.Hosts()}
}

// Look reads the provider's document if it has not been asked for, or was a day ago, or could
// not be read a minute ago. The instance calls it when it serves another snapshot, and from
// time to time. A provider whose record is not complete is not called at all.
func (s *Service) Look(ctx context.Context) {
	of, there := s.settings.Provider()
	if !there || !of.Open {
		return
	}
	if last := s.tried.Load(); last != nil && last.issuer == of.Issuer {
		wait := DocumentLifetime
		if last.failed {
			wait = RetryAfter
		}
		if s.settings.Now().Before(last.at.Add(wait)) {
			return
		}
	}
	_, _ = s.read(ctx, of, RetryAfter)
}

// read is the provider's document: the one held while it is young, or one read now. After a
// failure it is not asked for again within wait. An older document of the same issuer stands
// in for one that cannot be read.
//
// A visitor's call hands in a context their leaving does not end: the failure would shut this
// way in for everybody for a minute.
func (s *Service) read(ctx context.Context, of Provider, wait time.Duration) (*document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settings.Now()
	doc, last := s.document.Load(), s.tried.Load()
	if doc != nil && doc.issuer != of.Issuer {
		doc = nil
	}
	if doc != nil && now.Before(doc.readAt.Add(DocumentLifetime)) {
		if last == nil || last.issuer != of.Issuer { // another was served in between
			s.tried.Store(&try{issuer: of.Issuer, at: doc.readAt})
		}
		return doc, nil
	}
	if last == nil || last.issuer != of.Issuer || !last.failed || !now.Before(last.at.Add(wait)) {
		bounded, cancel := context.WithTimeout(ctx, callTimeout)
		defer cancel()
		fresh, err := s.fetch(bounded, of)
		s.tried.Store(&try{issuer: of.Issuer, at: now, failed: err != nil})
		if err == nil {
			fresh.readAt = now
			s.document.Store(fresh)
			s.settings.Read()
			return fresh, nil
		}
		s.settings.Log.Warn("provider not answering")
	}
	if doc == nil {
		return nil, ErrUnavailable
	}
	return doc, nil
}

// fetch reads the document and holds the addresses in it to the issuer's rule. go-oidc holds
// its issuer to the one that was asked.
func (s *Service) fetch(ctx context.Context, of Provider) (*document, error) {
	p, err := gooidc.NewProvider(gooidc.ClientContext(ctx, s.client), of.Issuer)
	if err != nil {
		return nil, ErrUnavailable
	}
	var said struct {
		Authorization string   `json:"authorization_endpoint"`
		Token         string   `json:"token_endpoint"`
		Keys          string   `json:"jwks_uri"`
		Methods       []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := p.Claims(&said); err != nil {
		return nil, ErrUnavailable
	}
	for _, uri := range []string{said.Authorization, said.Token, said.Keys} {
		if !s.settings.Address(uri) {
			return nil, ErrUnavailable
		}
	}
	hosts := []string{hostOf(said.Token), hostOf(said.Keys)}
	slices.Sort(hosts)
	// The way to send the secret is chosen here. oauth2 would try one and then the other, and
	// some providers spend the code on the first.
	style := oauth2.AuthStyleInHeader
	if s.settings.ClientSecret == "" || len(said.Methods) > 0 && !slices.Contains(said.Methods, "client_secret_basic") {
		style = oauth2.AuthStyleInParams
	}
	return &document{issuer: of.Issuer, hosts: slices.Compact(hosts), provider: p, style: style}, nil
}

func (s *Service) config(of Provider, doc *document) *oauth2.Config {
	at := doc.provider.Endpoint()
	at.AuthStyle = doc.style
	return &oauth2.Config{
		ClientID: of.ClientID, ClientSecret: s.settings.ClientSecret, Endpoint: at,
		RedirectURL: s.settings.ReturnURL, Scopes: []string{gooidc.ScopeOpenID, "email"},
	}
}

// Begin starts a sign-in, and returns the provider's address for it and the random name the
// attempt is held under, for a cookie of that browser. With fresh set the provider is asked
// for a new sign-in and not left to answer from an old one.
func (s *Service) Begin(ctx context.Context, ip string, fresh bool) (location, browser string, err error) {
	if s.settings.Ready() != nil {
		return "", "", ErrNotReady
	}
	if !s.starts.Allow(ip, s.settings.Now()) {
		return "", "", ErrTooMany
	}
	of, there := s.settings.Provider()
	if !there || !of.Open {
		return "", "", ErrClosed
	}
	doc, err := s.read(context.WithoutCancel(ctx), of, RetryAfter)
	if err != nil {
		return "", "", err
	}
	one := attempt{of: of, verifier: oauth2.GenerateVerifier()}
	for _, name := range []*string{&browser, &one.state, &one.nonce} {
		if *name, err = identity.NewID(); err != nil {
			return "", "", ErrBusy
		}
	}
	if !s.attempts.Put(browser, one) {
		return "", "", ErrBusy
	}
	ask := []oauth2.AuthCodeOption{gooidc.Nonce(one.nonce), oauth2.S256ChallengeOption(one.verifier)}
	if fresh {
		ask = append(ask, oauth2.SetAuthURLParam("prompt", "login"))
	}
	return s.config(of, doc).AuthCodeURL(one.state, ask...), browser, nil
}

// Finish ends a sign-in with what the provider sent the browser back with. The attempt is
// taken out as it is read, so a code is tried once. A return with another state leaves it: a
// sign-in begun in another tab of the browser comes back under this one's name.
func (s *Service) Finish(ctx context.Context, browser, code, state string) (Person, error) {
	if s.settings.Ready() != nil {
		return Person{}, ErrNotReady
	}
	one, ok := s.attempts.TakeIf(browser, func(a attempt) bool {
		return subtle.ConstantTimeCompare([]byte(a.state), []byte(state)) == 1
	})
	if !ok || code == "" {
		return Person{}, ErrRefused
	}
	of, there := s.settings.Provider()
	if !there || !of.Open || of != one.of {
		return Person{}, ErrClosed
	}
	doc, err := s.read(context.WithoutCancel(ctx), of, RetryAfter)
	if err != nil {
		return Person{}, err
	}
	// Somebody who leaves now is no failure of the provider's.
	ctx = gooidc.ClientContext(context.WithoutCancel(ctx), s.client)
	tokens, err := s.config(of, doc).Exchange(ctx, code, oauth2.VerifierOption(one.verifier))
	if err != nil {
		var said *oauth2.RetrieveError
		if errors.As(err, &said) && said.Response.StatusCode/100 == 4 && !noAnswer(said.Response.StatusCode) {
			return Person{}, ErrRefused
		}
		return Person{}, s.unavailable()
	}
	raw, _ := tokens.Extra("id_token").(string)
	unanswered := s.unanswered.Load()
	id, err := doc.provider.Verifier(&gooidc.Config{ClientID: of.ClientID, Now: s.settings.Now}).Verify(ctx, raw)
	if err != nil {
		if raw != "" && s.unanswered.Load() != unanswered {
			return Person{}, s.unavailable()
		}
		return Person{}, ErrRefused
	}
	var said struct {
		Party    *string         `json:"azp"`
		Email    string          `json:"email"`
		Verified json.RawMessage `json:"email_verified"`
	}
	if err := id.Claims(&said); err != nil {
		return Person{}, ErrRefused
	}
	switch {
	case subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(one.nonce)) != 1,
		said.Party != nil && *said.Party != of.ClientID,
		said.Party == nil && len(id.Audience) != 1, // a token for several names the one it is for
		id.AccessTokenHash != "" && id.VerifyAccessToken(tokens.AccessToken) != nil,
		id.Subject == "", len(id.Subject) > maxSubject, !utf8.ValidString(id.Subject), strings.ContainsRune(id.Subject, 0):
		return Person{}, ErrRefused
	}
	who := Person{Issuer: of.Issuer, Subject: id.Subject}
	// Some providers write the word where the standard has the value.
	if v := string(said.Verified); v == "true" || v == `"true"` {
		who.Email = said.Email
	}
	return who, nil
}

func (s *Service) unavailable() error {
	s.settings.Log.Warn("provider not answering")
	return ErrUnavailable
}
