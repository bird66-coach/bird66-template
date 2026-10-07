// Package operator is the operator's door: the enrolment code sent to the configured
// address, the passkey ceremonies on the console's origin, and the console session.
//
// Codes, enrolment tickets, ceremonies and sessions live in this process's memory and
// nowhere else, so a restart signs the operator out. The operator user and its passkey
// credentials are the only records written, through the identity role's store.
package operator

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	storeop "mentor.example/server/storage/operator"
)

// The door's rules. A code is the member's code's shape (six digits, five attempts); a
// session lasts a working day.
const (
	CodeLifetime     = 10 * time.Minute
	CodeAttempts     = 5
	SendInterval     = time.Minute
	SendsPerHour     = 5
	TicketLifetime   = 10 * time.Minute
	CeremonyLifetime = 5 * time.Minute
	SessionLifetime  = 8 * time.Hour

	// MaxCeremonies bounds the ceremonies live at once. Anyone at the door can begin one,
	// so without a bound the door's memory is anyone's to fill; the operator needs one.
	MaxCeremonies = 64

	// Role is the one operator's role (NFR-7: one operator per instance).
	Role = "owner"
)

// The door's errors. None carries an address, a code or a credential.
var (
	ErrRateLimited       = errors.New("operator: too many requests at the door")
	ErrCodeWrong         = errors.New("operator: the code is wrong")
	ErrCodeSpent         = errors.New("operator: no live code")
	ErrNoTicket          = errors.New("operator: no live enrolment ticket")
	ErrEmailChanged      = errors.New("operator: the enrolled operator's address is not the configured one")
	ErrCeremony          = errors.New("operator: the passkey ceremony failed")
	ErrUnknownCredential = errors.New("operator: the passkey is not registered")
	ErrCloneWarning      = errors.New("operator: the passkey's counter went backwards")
	ErrStore             = errors.New("operator: the store failed")
)

// Settings are what the composition root gives the door.
type Settings struct {
	// RPID is the console's host, Origin its origin, OperatorEmail the configured address.
	RPID          string
	Origin        string
	OperatorEmail string

	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// store is the identity role's store over the operator's records.
type store interface {
	Operator(ctx context.Context) (storeop.Operator, error)
	CreateOperator(ctx context.Context, o storeop.Operator) (storeop.Operator, error)
	Credentials(ctx context.Context, operatorID string) ([]storeop.Credential, error)
	Credential(ctx context.Context, id []byte) (storeop.Credential, error)
	AddCredential(ctx context.Context, c storeop.Credential) error
}

// Sender sends one plain-text message to one address.
type Sender func(ctx context.Context, to, subject, body string) error

// Service is the operator's door.
type Service struct {
	store    store
	send     Sender
	settings Settings
	web      *webauthn.WebAuthn

	mu         sync.Mutex
	code       *liveCode
	sends      []time.Time
	tickets    map[string]time.Time
	ceremonies map[string]ceremony
	sessions   map[string]session
}

type liveCode struct {
	value    string
	expires  time.Time
	attempts int
}

type ceremony struct {
	data       webauthn.SessionData
	expires    time.Time
	ticket     string // set for a registration
	operatorID string // set for a registration
}

type session struct {
	operatorID string
	expires    time.Time
}

// New returns the door. It makes no network call.
func New(s store, send Sender, set Settings) (*Service, error) {
	if set.Now == nil {
		set.Now = time.Now
	}
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: CeremonyLifetime, TimeoutUVD: CeremonyLifetime}
	web, err := webauthn.New(&webauthn.Config{
		RPID:                  set.RPID,
		RPDisplayName:         "console",
		RPOrigins:             []string{set.Origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Login: timeout, Registration: timeout},
	})
	if err != nil {
		return nil, fmt.Errorf("operator: the relying party: %w", err)
	}
	return &Service{
		store: s, send: send, settings: set, web: web,
		tickets: map[string]time.Time{}, ceremonies: map[string]ceremony{}, sessions: map[string]session{},
	}, nil
}

// State is what the console's door needs to know before anyone signs in.
type State struct {
	// Enrolled is whether a passkey is registered.
	Enrolled bool
}

// State reports whether a passkey is registered.
func (s *Service) State(ctx context.Context) (State, error) {
	op, err := s.store.Operator(ctx)
	if errors.Is(err, storeop.ErrNoOperator) {
		return State{}, nil
	}
	if err != nil {
		return State{}, ErrStore
	}
	creds, err := s.store.Credentials(ctx, op.ID)
	if err != nil {
		return State{}, ErrStore
	}
	return State{Enrolled: len(creds) > 0}, nil
}

// SendCode sends a new code to the configured address, replacing any live one. Its caller
// answers the same whatever it returns; the error is for the log.
func (s *Service) SendCode(ctx context.Context) error {
	s.mu.Lock()
	now := s.settings.Now()
	var recent []time.Time
	for _, t := range s.sends {
		if now.Sub(t) < time.Hour {
			recent = append(recent, t)
		}
	}
	s.sends = recent
	if len(recent) >= SendsPerHour || (len(recent) > 0 && now.Sub(recent[len(recent)-1]) < SendInterval) {
		s.mu.Unlock()
		return ErrRateLimited
	}
	code, err := digits(6)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	previous := s.code
	s.code = &liveCode{value: code, expires: now.Add(CodeLifetime)}
	s.sends = append(s.sends, now)
	s.mu.Unlock()

	body := "Your console enrolment code is " + code + ".\n\n" +
		"It works once, for ten minutes, to set up a passkey for your console. " +
		"If you did not ask for it, you can ignore this message.\n"
	if err := s.send(ctx, s.settings.OperatorEmail, "Your console enrolment code", body); err != nil {
		// Nothing was sent: the code that was live stays live, and the send is not counted,
		// so a relay that is down does not spend the hour's sends or a code that arrived.
		s.mu.Lock()
		if s.code != nil && s.code.value == code {
			s.code = previous
		}
		if n := len(s.sends); n > 0 && s.sends[n-1].Equal(now) {
			s.sends = s.sends[:n-1]
		}
		s.mu.Unlock()
		return err
	}
	return nil
}

// VerifyCode checks a code and, when it is right, spends it and returns an enrolment
// ticket. The fifth wrong attempt spends it, and says so.
func (s *Service) VerifyCode(code string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settings.Now()
	c := s.code
	if c == nil || !now.Before(c.expires) || c.attempts >= CodeAttempts {
		s.code = nil
		return "", ErrCodeSpent
	}
	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(code)), []byte(c.value)) != 1 {
		c.attempts++
		if c.attempts >= CodeAttempts {
			s.code = nil
			return "", ErrCodeSpent
		}
		return "", ErrCodeWrong
	}
	s.code = nil
	ticket, err := randomID()
	if err != nil {
		return "", err
	}
	s.sweep(now)
	s.tickets[ticket] = now.Add(TicketLifetime)
	return ticket, nil
}

// TicketLive reports whether an enrolment ticket is live.
func (s *Service) TicketLive(ticket string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.tickets[ticket]
	return ok && s.settings.Now().Before(exp)
}

// BeginRegistration starts a passkey registration under a live ticket. It returns the
// creation options for the browser and the ceremony's identifier.
func (s *Service) BeginRegistration(ctx context.Context, ticket string) (json.RawMessage, string, error) {
	if !s.TicketLive(ticket) {
		return nil, "", ErrNoTicket
	}
	op, err := s.store.Operator(ctx)
	switch {
	case errors.Is(err, storeop.ErrNoOperator):
		id, err := randomID()
		if err != nil {
			return nil, "", err
		}
		op = storeop.Operator{ID: id, LoginIdentifier: s.settings.OperatorEmail, Role: Role}
	case err != nil:
		return nil, "", ErrStore
	case op.LoginIdentifier != s.settings.OperatorEmail:
		return nil, "", ErrEmailChanged
	}
	u, err := s.user(ctx, op)
	if err != nil {
		return nil, "", err
	}
	creation, data, err := s.web.BeginRegistration(u,
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithExclusions(webauthn.Credentials(u.creds).CredentialDescriptors()),
	)
	if err != nil {
		return nil, "", ErrCeremony
	}
	return s.startCeremony(creation, ceremony{data: *data, ticket: ticket, operatorID: op.ID})
}

// FinishRegistration completes a registration: it stores the credential, creates the
// operator row on the first one, spends the ticket and returns a session.
func (s *Service) FinishRegistration(ctx context.Context, ticket, ceremonyID string, body []byte) (string, error) {
	c, ok := s.takeCeremony(ceremonyID)
	if !ok || c.ticket == "" || c.ticket != ticket || !s.TicketLive(ticket) {
		return "", ErrNoTicket
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(body)
	if err != nil {
		return "", ErrCeremony
	}
	op, err := s.store.Operator(ctx)
	switch {
	case errors.Is(err, storeop.ErrNoOperator):
		op = storeop.Operator{ID: c.operatorID, LoginIdentifier: s.settings.OperatorEmail, Role: Role}
	case err != nil:
		return "", ErrStore
	case op.LoginIdentifier != s.settings.OperatorEmail:
		return "", ErrEmailChanged
	case op.ID != c.operatorID:
		return "", ErrCeremony
	}
	u, err := s.user(ctx, op)
	if err != nil {
		return "", err
	}
	cred, err := s.web.CreateCredential(u, c.data, parsed)
	if err != nil {
		return "", ErrCeremony
	}
	created, err := s.store.CreateOperator(ctx, op)
	if err != nil {
		return "", ErrStore
	}
	if created.ID != op.ID {
		// Another registration made the row first, under its own identifier; this passkey
		// carries the wrong user handle and must not be stored against a row that is not
		// there. The ticket stays live for another attempt.
		return "", ErrCeremony
	}
	if err := s.store.AddCredential(ctx, storeop.Credential{
		ID: cred.ID, OperatorID: op.ID, PublicKey: cred.PublicKey, BackupEligible: cred.Flags.BackupEligible,
	}); err != nil {
		return "", ErrStore
	}
	s.mu.Lock()
	delete(s.tickets, ticket)
	s.mu.Unlock()
	return s.startSession(op.ID)
}

// BeginSignIn starts a discoverable passkey sign-in.
func (s *Service) BeginSignIn() (json.RawMessage, string, error) {
	assertion, data, err := s.web.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, "", ErrCeremony
	}
	return s.startCeremony(assertion, ceremony{data: *data})
}

// FinishSignIn completes a sign-in and returns a session.
func (s *Service) FinishSignIn(ctx context.Context, ceremonyID string, body []byte) (string, error) {
	c, ok := s.takeCeremony(ceremonyID)
	if !ok || c.ticket != "" {
		return "", ErrCeremony
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		return "", ErrCeremony
	}
	var refused error
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		op, err := s.store.Operator(ctx)
		switch {
		case errors.Is(err, storeop.ErrNoOperator) || (err == nil && op.ID != string(userHandle)):
			refused = ErrUnknownCredential
		case err != nil:
			refused = ErrStore
		}
		if refused == nil {
			switch _, err := s.store.Credential(ctx, rawID); {
			case errors.Is(err, storeop.ErrNoCredential):
				refused = ErrUnknownCredential
			case err != nil:
				refused = ErrStore
			}
		}
		if refused != nil {
			return nil, refused
		}
		return s.user(ctx, op)
	}
	u, cred, err := s.web.ValidatePasskeyLogin(handler, c.data, parsed)
	if refused != nil {
		return "", refused
	}
	if err != nil {
		return "", ErrCeremony
	}
	if err := checkClone(cred); err != nil {
		return "", err
	}
	return s.startSession(string(u.WebAuthnID()))
}

// checkClone refuses a credential the library flagged as cloned: its counter did not
// advance. The library only flags it, so the refusal is here. No sign count is stored
// (decision 5), so today the flag can rise only once one is.
func checkClone(cred *webauthn.Credential) error {
	if cred.Authenticator.CloneWarning {
		return ErrCloneWarning
	}
	return nil
}

// Session returns the operator a live session belongs to.
func (s *Service) Session(id string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	se, ok := s.sessions[id]
	if !ok || !s.settings.Now().Before(se.expires) {
		delete(s.sessions, id)
		return "", false
	}
	return se.operatorID, true
}

// SignOut ends a session.
func (s *Service) SignOut(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}

func (s *Service) startCeremony(options any, c ceremony) (json.RawMessage, string, error) {
	raw, err := json.Marshal(options)
	if err != nil {
		return nil, "", ErrCeremony
	}
	id, err := randomID()
	if err != nil {
		return nil, "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settings.Now()
	s.sweep(now)
	if len(s.ceremonies) >= MaxCeremonies {
		return nil, "", ErrRateLimited
	}
	c.expires = now.Add(CeremonyLifetime)
	s.ceremonies[id] = c
	return raw, id, nil
}

// takeCeremony removes a ceremony and returns it if it was live: a challenge is answered
// once.
func (s *Service) takeCeremony(id string) (ceremony, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.ceremonies[id]
	delete(s.ceremonies, id)
	if !ok || !s.settings.Now().Before(c.expires) {
		return ceremony{}, false
	}
	return c, true
}

func (s *Service) startSession(operatorID string) (string, error) {
	id, err := randomID()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settings.Now()
	s.sweep(now)
	s.sessions[id] = session{operatorID: operatorID, expires: now.Add(SessionLifetime)}
	return id, nil
}

// sweep drops every expired ticket, ceremony and session. The caller holds the lock.
func (s *Service) sweep(now time.Time) {
	for k, exp := range s.tickets {
		if !now.Before(exp) {
			delete(s.tickets, k)
		}
	}
	for k, c := range s.ceremonies {
		if !now.Before(c.expires) {
			delete(s.ceremonies, k)
		}
	}
	for k, se := range s.sessions {
		if !now.Before(se.expires) {
			delete(s.sessions, k)
		}
	}
}

// user is the operator as the relying party sees it, with its stored credentials rebuilt.
// A credential is rebuilt with a sign count of 0, since none is stored: a counter-reporting
// authenticator then never trips the clone warning on its first count, and a synced passkey,
// which reports 0, works.
func (s *Service) user(ctx context.Context, op storeop.Operator) (*user, error) {
	stored, err := s.store.Credentials(ctx, op.ID)
	if err != nil {
		return nil, ErrStore
	}
	u := &user{id: []byte(op.ID), name: op.LoginIdentifier}
	for _, c := range stored {
		u.creds = append(u.creds, webauthn.Credential{
			ID: c.ID, PublicKey: c.PublicKey, AttestationType: "none",
			Flags: webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: c.BackupEligible},
		})
	}
	return u, nil
}

type user struct {
	id    []byte
	name  string
	creds []webauthn.Credential
}

func (u *user) WebAuthnID() []byte                         { return u.id }
func (u *user) WebAuthnName() string                       { return u.name }
func (u *user) WebAuthnDisplayName() string                { return u.name }
func (u *user) WebAuthnCredentials() []webauthn.Credential { return u.creds }

// encoding is lowercase base32 without padding, the identifier convention.
var encoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// randomID is 128 random bits in lowercase base32.
func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("operator: random: %w", err)
	}
	return encoding.EncodeToString(b), nil
}

// digits is n uniformly random decimal digits.
func digits(n int) (string, error) {
	var b strings.Builder
	for range n {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("operator: random: %w", err)
		}
		b.WriteByte(byte('0' + d.Int64()))
	}
	return b.String(), nil
}
