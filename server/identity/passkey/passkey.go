// Package passkey is what the instance's two doors share of their passkey ceremonies: the
// relying party with its rules, the ceremonies in hand, and a passkey rebuilt from what is
// stored of it.
//
// A challenge is held in this process's memory and nowhere else, so a restart forgets it.
// Each door makes a party and a store of its own, with its own bound: a passkey made at one
// door is refused at the other, and neither can fill the other's memory. No error carries
// anything the browser sent.
package passkey

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity"
)

// Lifetime is how long a ceremony may be answered.
const Lifetime = 5 * time.Minute

var (
	// ErrRefused is an answer the ceremony does not take, or a ceremony that did not begin.
	ErrRefused = errors.New("passkey: the ceremony failed")
	// ErrFull is a store that holds as many live ceremonies as it may.
	ErrFull = errors.New("passkey: too many ceremonies are live")
)

// Settings are a relying party's own.
type Settings struct {
	// Host is the relying-party ID: the origin's exact host, without its port. Origin is the
	// one origin whose answers are taken, and Name what the browser may show for them.
	Host, Origin, Name string

	// Algorithms are the ones a registration offers; nil offers the library's default list.
	Algorithms []protocol.CredentialParameter
}

// Party is one relying party. Its passkeys are discoverable and verify their user, and it
// asks for no attestation.
type Party struct {
	web        *webauthn.WebAuthn
	algorithms []protocol.CredentialParameter
}

// NewParty returns a relying party. It makes no network call.
func NewParty(s Settings) (*Party, error) {
	if s.Host == "" || s.Origin == "" || s.Name == "" {
		// The library takes these, and then refuses every ceremony.
		return nil, errors.New("passkey: a relying party needs a host, an origin and a name")
	}
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: Lifetime, TimeoutUVD: Lifetime}
	web, err := webauthn.New(&webauthn.Config{
		RPID:                  s.Host,
		RPDisplayName:         s.Name,
		RPOrigins:             []string{s.Origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Login: timeout, Registration: timeout},
	})
	if err != nil {
		return nil, fmt.Errorf("passkey: the relying party: %w", err)
	}
	return &Party{web: web, algorithms: s.Algorithms}, nil
}

// BeginCreate returns the options that ask a browser to make a passkey for u, and what is
// held until it answers. A device that has one of u's passkeys already is told to refuse.
func (p *Party) BeginCreate(u *User) (options any, held webauthn.SessionData, err error) {
	with := []webauthn.RegistrationOption{
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithExclusions(webauthn.Credentials(u.Passkeys).CredentialDescriptors()),
	}
	if p.algorithms != nil {
		with = append(with, webauthn.WithCredentialParameters(p.algorithms))
	}
	creation, data, err := p.web.BeginRegistration(u, with...)
	if err != nil {
		return nil, webauthn.SessionData{}, ErrRefused
	}
	return creation, *data, nil
}

// FinishCreate reads a browser's answer to a registration. whose says whose passkey it is to
// be, who must be the one it was begun for, and is asked once the answer has been read; an
// error of whose is returned as it is.
func (p *Party) FinishCreate(held webauthn.SessionData, answer []byte, whose func() (*User, error)) (*webauthn.Credential, error) {
	parsed, err := protocol.ParseCredentialCreationResponseBytes(answer)
	if err != nil {
		return nil, ErrRefused
	}
	u, err := whose()
	if err != nil {
		return nil, err
	}
	made, err := p.web.CreateCredential(u, held, parsed)
	if err != nil {
		return nil, ErrRefused
	}
	return made, nil
}

// BeginGet returns the options that ask a browser for any passkey of this party's, and what
// is held until it answers. They name no passkey and nobody.
func (p *Party) BeginGet() (options any, held webauthn.SessionData, err error) {
	assertion, data, err := p.web.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, webauthn.SessionData{}, ErrRefused
	}
	return assertion, *data, nil
}

// FinishGet reads a browser's answer to a sign-in. find looks up whom the answer names, by
// the passkey's identifier and the user handle; both are the browser's claims until this
// returns. An error of find's is returned as it is, so that a store that fails is not read
// as a passkey that is refused; nobody, with no error, is refused.
func (p *Party) FinishGet(held webauthn.SessionData, answer []byte, find func(id, handle []byte) (*User, error)) (*User, *webauthn.Credential, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(answer)
	if err != nil {
		return nil, nil, ErrRefused
	}
	var found *User
	var notFound error
	_, used, err := p.web.ValidatePasskeyLogin(func(id, handle []byte) (webauthn.User, error) {
		found, notFound = find(id, handle)
		if notFound != nil {
			return nil, notFound
		}
		if found == nil {
			// Returned as it is, the nil pointer would be a user to the library.
			return nil, ErrRefused
		}
		return found, nil
	}, held, parsed)
	if notFound != nil {
		return nil, nil, notFound
	}
	if err != nil {
		return nil, nil, ErrRefused
	}
	return found, used, nil
}

// Cloned reports whether the library flagged a passkey as cloned: its counter did not
// advance. The library only flags it, so whoever signs somebody in asks. No sign count is
// stored, so today the flag can rise only once one is.
func Cloned(c *webauthn.Credential) bool { return c.Authenticator.CloneWarning }

// Stored rebuilds a passkey from what is stored of it. It gets a sign count of 0, since none
// is stored: an authenticator that counts then never trips the clone warning on its first
// count, and a synced passkey, which reports 0, works.
func Stored(id, publicKey []byte, backupEligible bool) webauthn.Credential {
	return webauthn.Credential{
		ID: id, PublicKey: publicKey, AttestationType: "none",
		Flags: webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: backupEligible},
	}
}

// User is somebody as a relying party sees them: the identifier their passkeys carry as the
// user handle, the name they show, and the passkeys there are.
type User struct {
	ID       []byte
	Name     string
	Passkeys []webauthn.Credential
}

// The library's view of a user.
func (u *User) WebAuthnID() []byte                         { return u.ID }
func (u *User) WebAuthnName() string                       { return u.Name }
func (u *User) WebAuthnDisplayName() string                { return u.Name }
func (u *User) WebAuthnCredentials() []webauthn.Credential { return u.Passkeys }

// Ceremonies holds the ceremonies in hand, each with what its door keeps about it. Anyone at
// a door can begin one, so there is a bound: without it the door's memory is anyone's to
// fill.
type Ceremonies[T any] struct {
	most int
	now  func() time.Time

	mu   sync.Mutex
	live map[string]ceremony[T]
}

type ceremony[T any] struct {
	held    webauthn.SessionData
	about   T
	expires time.Time
}

// NewCeremonies holds at most most ceremonies at once, by the clock now.
func NewCeremonies[T any](most int, now func() time.Time) *Ceremonies[T] {
	return &Ceremonies[T]{most: most, now: now, live: map[string]ceremony[T]{}}
}

// Begin holds a ceremony and returns its options as the browser is sent them, with the
// random name the answer is to bring back. It first drops every ceremony that has expired,
// and every one that replaces, when it is given, picks out.
func (c *Ceremonies[T]) Begin(options any, held webauthn.SessionData, about T, replaces func(T) bool) (json.RawMessage, string, error) {
	raw, err := json.Marshal(options)
	if err != nil {
		return nil, "", ErrRefused
	}
	name, err := identity.NewID()
	if err != nil {
		return nil, "", ErrRefused
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for k, one := range c.live {
		if !now.Before(one.expires) || (replaces != nil && replaces(one.about)) {
			delete(c.live, k)
		}
	}
	if len(c.live) >= c.most {
		return nil, "", ErrFull
	}
	c.live[name] = ceremony[T]{held: held, about: about, expires: now.Add(Lifetime)}
	return raw, name, nil
}

// Take removes a ceremony and returns it if it was live: a challenge is answered once.
func (c *Ceremonies[T]) Take(name string) (held webauthn.SessionData, about T, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	one, there := c.live[name]
	delete(c.live, name)
	if !there || !c.now().Before(one.expires) {
		return held, about, false
	}
	return one.held, one.about, true
}
