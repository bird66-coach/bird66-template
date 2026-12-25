package provider

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"mentor.example/server/identity"
	"mentor.example/server/identity/member"
	storemember "mentor.example/server/storage/member"
)

// The library's store, in memory.

// request is one sign-in a platform began, and, once its member has said yes, what the
// platform is told. The library reads it as its own AuthRequest.
type request struct {
	id, client, redirectURI, state, nonce, challenge string

	email  bool          // the platform asks for the address
	begun  time.Time     // when
	again  bool          // it asks for a sign-in no older than maxAge was then
	maxAge time.Duration // zero for prompt=login

	member     storemember.MemberID
	subject    string
	shared     string // the address, when the member shares it
	signedInAt time.Time
}

// asksAgain reports whether a sign-in is older than the platform takes. It is measured from
// the platform's request and not from now, or a member who reads slowly would be sent round
// again, and with prompt=login every one would. The token's time is in whole seconds.
func (r request) asksAgain(who member.Session) bool {
	return r.again && who.SignedInAt.Before(r.begun.Add(-r.maxAge).Truncate(time.Second))
}

func (r *request) GetID() string          { return r.id }
func (r *request) GetACR() string         { return "" }
func (r *request) GetAMR() []string       { return nil }
func (r *request) GetAudience() []string  { return []string{r.client} }
func (r *request) GetAuthTime() time.Time { return r.signedInAt }
func (r *request) GetClientID() string    { return r.client }
func (r *request) GetNonce() string       { return r.nonce }
func (r *request) GetRedirectURI() string { return r.redirectURI }
func (r *request) GetState() string       { return r.state }
func (r *request) GetSubject() string     { return r.subject }
func (r *request) Done() bool             { return r.member != "" }

func (r *request) GetResponseType() oidc.ResponseType { return oidc.ResponseTypeCode }
func (r *request) GetResponseMode() oidc.ResponseMode { return oidc.ResponseModeQuery }

func (r *request) GetCodeChallenge() *oidc.CodeChallenge {
	return &oidc.CodeChallenge{Challenge: r.challenge, Method: oidc.CodeChallengeMethodS256}
}

// GetScopes is what was granted, and not what was asked: the address is the member's to give.
func (r *request) GetScopes() []string {
	if r.shared != "" {
		return []string{oidc.ScopeOpenID, oidc.ScopeEmail}
	}
	return []string{oidc.ScopeOpenID}
}

// errRefused is the store's no. The library makes the protocol's answer of it.
var errRefused = errors.New("provider: refused")

// store is the library's Storage. The methods of its other endpoints refuse: those have no
// address here.
type store struct {
	service  *Service
	requests *identity.Shelf[request] // by the browser's name
	codes    *identity.Shelf[request]
	tokens   *identity.Shelf[request]
}

var _ op.Storage = (*store)(nil)
var _ op.CanSetUserinfoFromRequest = (*store)(nil)

func newStore(s *Service) *store {
	return &store{
		service:  s,
		requests: identity.NewShelf[request](MaxRequests, RequestLifetime, s.settings.Now),
		codes:    identity.NewShelf[request](MaxRequests, CodeLifetime, s.settings.Now),
		tokens:   identity.NewShelf[request](MaxRequests, TokenLifetime, s.settings.Now),
	}
}

func (s *store) CreateAuthRequest(ctx context.Context, a *oidc.AuthRequest, _ string) (op.AuthRequest, error) {
	begun, _ := ctx.Value(startKey{}).(*start)
	if begun == nil {
		return nil, errRefused
	}
	req, reason, err := s.service.admit(a)
	if err != nil {
		begun.reason = reason
		return nil, err
	}
	browser, err := identity.NewID()
	if err != nil {
		return nil, errRefused
	}
	if req.id, err = identity.NewID(); err != nil {
		return nil, errRefused
	}
	if !s.requests.Put(browser, *req) {
		begun.reason = reasonBusy
		return nil, unavailable()
	}
	begun.browser = browser
	return req, nil
}

// answeredKey holds, in a context, the request its member has said yes to: the library makes
// its code, and hands that back with the request's identifier alone.
type answeredKey struct{}

func (s *store) SaveAuthCode(ctx context.Context, id, code string) error {
	req, _ := ctx.Value(answeredKey{}).(*request)
	if req == nil || req.id != id || !req.Done() || !s.codes.Put(code, *req) {
		return errRefused
	}
	return nil
}

// AuthRequestByCode takes the code out as it reads it, whatever comes of it, and asks again
// what may have changed in the minute since.
func (s *store) AuthRequestByCode(ctx context.Context, code string) (op.AuthRequest, error) {
	req, ok := s.codes.Take(code)
	if !ok || !s.stands(ctx, req) {
		return nil, errRefused
	}
	return &req, nil
}

// stands reports whether a platform may still be told of a member: it is served, the address
// the member was sent back to is still one of its own, its records are complete, and the
// member is there.
func (s *store) stands(ctx context.Context, req request) bool {
	platform, there := s.service.platform(req.client)
	if !there || !platform.Open || !slices.Contains(platform.RedirectURIs, req.redirectURI) {
		return false
	}
	there, err := s.service.members.Exists(ctx, req.member)
	return err == nil && there
}

func (s *store) SigningKey(ctx context.Context) (op.SigningKey, error) {
	live, err := s.service.Keys.Live(ctx, true)
	if err != nil {
		return nil, err
	}
	return live[0].Key, nil
}

// KeySet is every live key. One is made here only while a platform is served, which may ask
// for the keys before its first member comes.
func (s *store) KeySet(ctx context.Context) ([]op.Key, error) {
	live, err := s.service.Keys.Live(ctx, len(s.service.settings.Platforms()) > 0)
	if err != nil {
		return nil, err
	}
	var out []op.Key
	for _, k := range live {
		out = append(out, publicKey{k.Key})
	}
	return out, nil
}

func (s *store) SignatureAlgorithms(context.Context) ([]jose.SignatureAlgorithm, error) {
	return []jose.SignatureAlgorithm{jose.RS256}, nil
}

func (s *store) GetClientByClientID(_ context.Context, id string) (op.Client, error) {
	platform, there := s.service.platform(id)
	if !there {
		return nil, errRefused
	}
	return client{platform}, nil
}

// AuthorizeClientIDSecret compares the hashes in constant time.
func (s *store) AuthorizeClientIDSecret(_ context.Context, id, secret string) error {
	platform, there := s.service.platform(id)
	if !there {
		return errRefused
	}
	want, err := hex.DecodeString(platform.SecretSHA256)
	got := sha256.Sum256([]byte(secret))
	if err != nil || subtle.ConstantTimeCompare(got[:], want) != 1 {
		return errRefused
	}
	return nil
}

func (s *store) SetUserinfoFromScopes(context.Context, *oidc.UserInfo, string, string, []string) error {
	return nil
}

// SetUserinfoFromRequest fills the ID token's claims. The subject is written again: the
// library lays these over the ones it had, an empty subject with them.
func (s *store) SetUserinfoFromRequest(_ context.Context, info *oidc.UserInfo, r op.IDTokenRequest, _ []string) error {
	req, ok := r.(*request)
	if !ok || req.subject == "" {
		return errRefused
	}
	req.tell(info)
	return nil
}

// tell is all a platform learns of a member.
func (r *request) tell(info *oidc.UserInfo) {
	info.Subject = r.subject
	if r.shared != "" {
		info.Email, info.EmailVerified = r.shared, true
	}
}

// SetUserinfoFromToken answers for an access token by its identifier, and an ID token has
// none: the library hands one on here as it does an access token.
func (s *store) SetUserinfoFromToken(ctx context.Context, info *oidc.UserInfo, tokenID, subject, _ string) error {
	req, ok := s.tokens.Peek(tokenID)
	if !ok || req.subject != subject || !s.stands(ctx, req) {
		return errRefused
	}
	req.tell(info)
	return nil
}

func (s *store) CreateAccessToken(_ context.Context, r op.TokenRequest) (string, time.Time, error) {
	req, ok := r.(*request)
	if !ok {
		return "", time.Time{}, errRefused
	}
	id, err := identity.NewID()
	if err != nil {
		return "", time.Time{}, err
	}
	if !s.tokens.Put(id, *req) {
		return "", time.Time{}, errRefused
	}
	// The library reckons how long that is by the machine's own clock.
	return id, time.Now().Add(TokenLifetime), nil
}

func (s *store) DeleteAuthRequest(context.Context, string) error { return nil } // it was taken out
func (s *store) Health(context.Context) error                    { return nil }

// The rest belongs to endpoints and grants that are not served.

func (s *store) AuthRequestByID(context.Context, string) (op.AuthRequest, error) {
	return nil, errRefused
}
func (s *store) CreateAccessAndRefreshTokens(context.Context, op.TokenRequest, string) (string, string, time.Time, error) {
	return "", "", time.Time{}, errRefused
}
func (s *store) TokenRequestByRefreshToken(context.Context, string) (op.RefreshTokenRequest, error) {
	return nil, errRefused
}
func (s *store) TerminateSession(context.Context, string, string) error { return errRefused }
func (s *store) RevokeToken(context.Context, string, string, string) *oidc.Error {
	return oidc.ErrInvalidRequest()
}
func (s *store) GetRefreshTokenInfo(context.Context, string, string) (string, string, error) {
	return "", "", op.ErrInvalidRefreshToken
}
func (s *store) SetIntrospectionFromToken(context.Context, *oidc.IntrospectionResponse, string, string, string) error {
	return errRefused
}
func (s *store) GetPrivateClaimsFromScopes(context.Context, string, string, []string) (map[string]any, error) {
	return nil, nil
}
func (s *store) GetKeyByIDAndClientID(context.Context, string, string) (*jose.JSONWebKey, error) {
	return nil, errRefused
}
func (s *store) ValidateJWTProfileScopes(context.Context, string, []string) ([]string, error) {
	return nil, errRefused
}

// client is a platform as the library reads it.
type client struct{ Platform }

func (c client) GetID() string                       { return c.ClientID }
func (c client) RedirectURIs() []string              { return c.Platform.RedirectURIs }
func (c client) PostLogoutRedirectURIs() []string    { return nil }
func (c client) ApplicationType() op.ApplicationType { return op.ApplicationTypeWeb }
func (c client) AuthMethod() oidc.AuthMethod         { return oidc.AuthMethodBasic }
func (c client) ResponseTypes() []oidc.ResponseType {
	return []oidc.ResponseType{oidc.ResponseTypeCode}
}
func (c client) GrantTypes() []oidc.GrantType         { return []oidc.GrantType{oidc.GrantTypeCode} }
func (c client) LoginURL(string) string               { return ContinuePath }
func (c client) AccessTokenType() op.AccessTokenType  { return op.AccessTokenTypeBearer }
func (c client) IDTokenLifetime() time.Duration       { return TokenLifetime }
func (c client) DevMode() bool                        { return false }
func (c client) IsScopeAllowed(string) bool           { return false }
func (c client) IDTokenUserinfoClaimsAssertion() bool { return true }
func (c client) ClockSkew() time.Duration             { return 0 }
func (c client) RestrictAdditionalIdTokenScopes() func([]string) []string {
	return func(s []string) []string { return s }
}
func (c client) RestrictAdditionalAccessTokenScopes() func([]string) []string {
	return func(s []string) []string { return s }
}
