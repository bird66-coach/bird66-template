package provider

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"mentor.example/server/identity/member"
	storemember "mentor.example/server/storage/member"
)

// The four answers a platform's server is given, beside the start of a sign-in.

// The provider's paths, on the app's origin.
const (
	DiscoveryPath = "/.well-known/openid-configuration"
	KeysPath      = "/oidc/keys"
	AuthorizePath = "/oidc/authorize"
	TokenPath     = "/oidc/token"
	UserinfoPath  = "/oidc/userinfo"
)

// discovery is this instance's own document. The library's names endpoints that have no
// address here, and a public subject.
type discovery struct {
	Issuer            string   `json:"issuer"`
	Authorization     string   `json:"authorization_endpoint"`
	Token             string   `json:"token_endpoint"`
	Userinfo          string   `json:"userinfo_endpoint"`
	Keys              string   `json:"jwks_uri"`
	Scopes            []string `json:"scopes_supported"`
	ResponseTypes     []string `json:"response_types_supported"`
	ResponseModes     []string `json:"response_modes_supported"`
	GrantTypes        []string `json:"grant_types_supported"`
	SubjectTypes      []string `json:"subject_types_supported"`
	Algorithms        []string `json:"id_token_signing_alg_values_supported"`
	AuthMethods       []string `json:"token_endpoint_auth_methods_supported"`
	ChallengeMethods  []string `json:"code_challenge_methods_supported"`
	Claims            []string `json:"claims_supported"`
	RequestParameter  bool     `json:"request_parameter_supported"`
	RequestURIAllowed bool     `json:"request_uri_parameter_supported"`
}

// Discovery is the discovery document.
func (s *Service) Discovery() []byte {
	at := s.settings.Origin
	out, _ := json.MarshalIndent(discovery{ // strings and booleans: it cannot fail
		Issuer: at, Authorization: at + AuthorizePath, Token: at + TokenPath, Userinfo: at + UserinfoPath, Keys: at + KeysPath,
		Scopes:        []string{oidc.ScopeOpenID, oidc.ScopeEmail},
		ResponseTypes: []string{"code"}, ResponseModes: []string{"query"}, GrantTypes: []string{"authorization_code"},
		SubjectTypes: []string{"pairwise"}, Algorithms: []string{"RS256"},
		AuthMethods: []string{"client_secret_basic", "client_secret_post"}, ChallengeMethods: []string{"S256"},
		Claims: []string{"iss", "sub", "aud", "exp", "iat", "auth_time", "nonce", "at_hash", "email", "email_verified"},
	}, "", "  ")
	return append(out, '\n')
}

// answer holds one of the library's answers, so that it is read before it is sent.
type answer struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newAnswer() *answer { return &answer{header: http.Header{}, status: http.StatusOK} }

func (a *answer) Header() http.Header         { return a.header }
func (a *answer) WriteHeader(status int)      { a.status = status }
func (a *answer) Write(b []byte) (int, error) { return a.body.Write(b) }

// Answer is what a platform's server is sent: JSON, never to be kept.
type Answer struct {
	Status       int
	Body         []byte
	Authenticate string // the WWW-Authenticate header, on a 401
}

func refusal(status int, code string) Answer {
	body, _ := json.Marshal(map[string]string{"error": code})
	return Answer{Status: status, Body: body}
}

// notReady answers a platform's server while the instance is not ready: nothing is told of a
// member, and a code is left where it is.
func notReady() Answer { return refusal(http.StatusServiceUnavailable, "temporarily_unavailable") }

// KeySet is the public half of every live key.
func (s *Service) KeySet(r *http.Request) (Answer, error) {
	if s.settings.Ready() != nil { // an instance that is not ready makes no key
		return Answer{}, ErrNotReady
	}
	a := newAnswer()
	op.Keys(a, r, s.store)
	if a.status != http.StatusOK {
		return Answer{}, ErrUnavailable
	}
	return Answer{Status: a.status, Body: a.body.Bytes()}, nil
}

// Token exchanges a code. form is the body as it was sent, already held to its size. What is
// in the address is not read: a secret does not belong there.
func (s *Service) Token(r *http.Request, form url.Values) Answer {
	out := s.exchange(r, form)
	if out.Status == http.StatusOK {
		s.settings.Log.Info("platform sign-in completed")
		return out
	}
	var said struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(out.Body, &said) != nil || said.Error == "" {
		said.Error = string(oidc.ServerError)
	}
	s.refused(said.Error)
	if out.Status == http.StatusUnauthorized {
		out.Authenticate = `Basic realm="platform"`
	}
	return out
}

func (s *Service) exchange(r *http.Request, form url.Values) Answer {
	if s.settings.Ready() != nil {
		return notReady()
	}
	for _, given := range form {
		if len(given) != 1 { // no parameter is sent twice (RFC 6749, 3.2)
			return refusal(http.StatusBadRequest, string(oidc.InvalidRequest))
		}
	}
	switch form.Get("grant_type") {
	case string(oidc.GrantTypeCode):
	case "":
		return refusal(http.StatusBadRequest, string(oidc.InvalidRequest))
	default:
		return refusal(http.StatusBadRequest, string(oidc.UnsupportedGrantType))
	}
	r = r.Clone(s.issued(r.Context()))
	r.URL.RawQuery, r.Form, r.PostForm = "", form, form
	a := newAnswer()
	if !s.answered(func() { op.CodeExchange(a, r, s.library) }) {
		return refusal(http.StatusBadRequest, string(oidc.InvalidRequest))
	}
	return Answer{Status: a.status, Body: a.body.Bytes()}
}

// Userinfo answers for an access token in the Authorization header, and for one nowhere else.
func (s *Service) Userinfo(r *http.Request) Answer {
	no := refusal(http.StatusUnauthorized, "invalid_token")
	no.Authenticate = `Bearer error="invalid_token"`
	if s.settings.Ready() != nil {
		return notReady()
	}
	if r.Header.Get("Authorization") == "" {
		no.Authenticate = "Bearer"
		return no
	}
	r = r.Clone(s.issued(r.Context()))
	r.URL.RawQuery, r.Form, r.PostForm = "", url.Values{}, url.Values{}
	a := newAnswer()
	if !s.answered(func() { op.Userinfo(a, r, s.library) }) || a.status != http.StatusOK {
		return no
	}
	return Answer{Status: a.status, Body: a.body.Bytes()}
}

// keyBits is the length of the key that signs ID tokens.
const keyBits = 2048

// idKey is one ID-token key, as the library signs with it.
type idKey struct {
	id      string
	private *rsa.PrivateKey
}

func (k *idKey) ID() string                                  { return k.id }
func (k *idKey) Key() any                                    { return k.private }
func (k *idKey) SignatureAlgorithm() jose.SignatureAlgorithm { return jose.RS256 }

// publicKey is the same key as platforms are shown it.
type publicKey struct{ of *idKey }

func (k publicKey) ID() string                         { return k.of.id }
func (k publicKey) Key() any                           { return &k.of.private.PublicKey }
func (k publicKey) Algorithm() jose.SignatureAlgorithm { return jose.RS256 }
func (k publicKey) Use() string                        { return "sig" }

// keyStore is the identity role's store over the keys that sign, as member.NewKeys takes it.
type keyStore interface {
	SigningKeys(ctx context.Context, purpose storemember.KeyPurpose, at time.Time) ([]storemember.SigningKey, error)
	AddSigningKey(ctx context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey) error
	RotateSigningKey(ctx context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey, now, until time.Time) error
	RetireSigningKey(ctx context.Context, purpose storemember.KeyPurpose, now time.Time) error
}

// NewKeys is the ID token's keys over the identity role's store: RSA of 2,048 bits, held in
// PKCS #8, each accepted for a day after the next one signs.
func NewKeys(s keyStore, log *slog.Logger, now func() time.Time) *member.Keys[*idKey] {
	return member.NewKeys(s, keyKind(), log, now)
}

func keyKind() member.KeyKind[*idKey] {
	return member.KeyKind[*idKey]{
		Purpose: storemember.IDToken, Overlap: member.IDTokenOverlap, Made: "identity key created",
		New: func() ([]byte, error) {
			key, err := rsa.GenerateKey(rand.Reader, keyBits)
			if err != nil {
				return nil, err
			}
			return x509.MarshalPKCS8PrivateKey(key)
		},
		Read: func(id string, private []byte) (*idKey, bool) {
			read, err := x509.ParsePKCS8PrivateKey(private)
			key, ok := read.(*rsa.PrivateKey)
			if err != nil || !ok || key.N.BitLen() != keyBits {
				return nil, false
			}
			return &idKey{id: id, private: key}, true
		},
	}
}
