// Package member is the members' door: the six-digit code sent to an email address, the
// passkey a member may add after it, the sign-in by the operator's own provider, and the signed
// token that keeps a member signed in.
//
// Codes, challenges and every count live in this process's memory and nowhere else, so a
// restart forgets them. The member row, its passkeys and link, and the key that signs the token,
// are the only records written, through the identity role's store. No answer says whether an
// address has a member, and no log line carries an address, an internet address, a code, a
// passkey, a token or a member.
package member

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity"
	"mentor.example/server/identity/passkey"
	storemember "mentor.example/server/storage/member"
)

// The door's rules. A code has the operator's code's shape (six digits, five attempts, ten
// minutes, once).
const (
	CodeLifetime  = 10 * time.Minute
	CodeAttempts  = 5
	TokenLifetime = 30 * 24 * time.Hour

	// MaxChallenges bounds the challenges live at once, which anyone can make.
	MaxChallenges = 10_000

	// SendsAtOnce is how many mails are with the relay at a time, and SendsWaiting how many
	// more may wait for one of those places.
	SendsAtOnce  = 8
	SendsWaiting = 100

	// SendTimeout is the context one mail is given. The relay's client holds itself to it
	// while it connects, and after that gives each stage of the session as long again.
	SendTimeout = 15 * time.Second
)

// The limits, by address and by the client's internet address, all in memory.
var (
	sendsByAddress = []identity.Rule{{Max: 5, Window: time.Hour}, {Max: 10, Window: 24 * time.Hour}}
	sendsByIP      = identity.Rule{Max: 60, Window: time.Hour}
	attemptsByIP   = identity.Rule{Max: 100, Window: time.Hour}
	signUpsByIP    = identity.Rule{Max: 50, Window: time.Hour}
)

// The mail, checked with the scaffold's other words (cmd/lexiconcheck). The code is not in
// the subject, which a locked phone shows, and the business is not named: the relay is given
// an address and a code (AD-16).
const (
	MailSubject = "Your sign-in code"
	MailCode    = "Your sign-in code is %s."
	MailNote    = "It works once, for ten minutes, in the browser that asked for it. " +
		"If you did not ask for a code, ignore this message: nobody is signed in without it."
)

// The door's errors. None carries an address, a code or a token.
var (
	ErrNotReady   = errors.New("member: the instance is not ready")
	ErrClosed     = errors.New("member: sign-in is not open")
	ErrBadAddress = errors.New("member: not one email address")
	ErrBadCode    = errors.New("member: not six digits")

	// ErrSignUpClosed is a sign-in that would have made a member while nobody new may sign up.
	ErrSignUpClosed = errors.New("member: sign-up is closed")

	ErrTooMany     = errors.New("member: too many requests from one internet address")
	ErrBusy        = errors.New("member: no place free")
	ErrCodeWrong   = errors.New("member: the code is wrong")
	ErrCodeSpent   = errors.New("member: that was the last attempt")
	ErrCodeGone    = errors.New("member: no live code")
	ErrSignedOut   = errors.New("member: no live sign-in")
	ErrUnavailable = errors.New("member: the store failed")
)

// Settings are what the composition root gives the door.
type Settings struct {
	// Origin is the app's origin: the token's issuer and its audience.
	Origin string

	// RPID is that origin's host without its port: the relying-party ID of a member's
	// passkeys, which work on this one host.
	RPID string

	// Ready is the instance's readiness, and Open whether the mail relay may serve members
	// (AD-16). Both are asked at every request that signs in by code, so a record withdrawn
	// stops that at once. A passkey needs no relay, and asks Ready alone.
	Ready func() error
	Open  func() bool

	// SignUpOpen is whether a new member may be made. It is asked before each is, and never
	// for one who is there already.
	SignUpOpen func() bool

	Log *slog.Logger

	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// store is the identity role's store over the member row, its passkeys and links, and the
// sign-in keys.
type store interface {
	ByLogin(ctx context.Context, login storemember.LoginIdentifier) (storemember.MemberID, error)
	Create(ctx context.Context, id storemember.MemberID, login storemember.LoginIdentifier, pseudonym storemember.Pseudonym, at time.Time) error
	Exists(ctx context.Context, id storemember.MemberID) (bool, error)
	ByHostIdentity(ctx context.Context, who storemember.HostIdentity) (storemember.MemberID, error)
	CreateLinked(ctx context.Context, id storemember.MemberID, who storemember.HostIdentity, pseudonym storemember.Pseudonym, at time.Time) error
	keyStore
	LoginIdentifierOf(ctx context.Context, id storemember.MemberID) (storemember.LoginIdentifier, error)
	PasskeyIDs(ctx context.Context, id storemember.MemberID) ([][]byte, error)
	Passkey(ctx context.Context, id storemember.MemberID, credentialID []byte) (storemember.Passkey, error)
	AddPasskey(ctx context.Context, id storemember.MemberID, p storemember.Passkey) error
}

// Sender sends one plain-text message to one address.
type Sender func(ctx context.Context, to, subject, body string) error

// Service is the members' door.
type Service struct {
	store    store
	send     Sender
	settings Settings

	sendsByAddress, sendsByIP, attemptsByIP, signUpsByIP *identity.Limiter
	passkeysByMember, passkeySignInsByIP                 *identity.Limiter

	party          *passkey.Party
	registrations  *passkey.Ceremonies[storemember.MemberID]
	passkeySignIns *passkey.Ceremonies[struct{}]

	// decoy is what an attempt on a challenge with no code is compared with, so that the
	// comparison is made either way. It is never accepted.
	decoy string

	mu         sync.Mutex
	challenges map[string]*challenge
	jobs       int // the sends in hand and waiting, an empty job among them
	closing    bool

	running  sync.WaitGroup
	relay    chan struct{} // one token for each send with the relay
	closed   chan struct{} // closed when the door closes: an empty job ends
	stopped  chan struct{} // closed when the shutdown's time is up: every send ends
	lastSend atomic.Int64  // how long the last real send took
	pause    func(d time.Duration, until <-chan struct{})
	digits   func(n int) (string, error)

	// Keys are the keys that sign the sign-in token, which the console rotates.
	Keys *Keys[signer]
}

// challenge is one emailed code and the browser that asked for it.
type challenge struct {
	login    storemember.LoginIdentifier
	expires  time.Time
	attempts int
	inUse    bool // a right code is with the store

	// code is empty when no mail went out for this challenge. It can then never succeed,
	// and answers any six digits as a wrong code. It is not given a code that was never
	// mailed: that one could be guessed.
	code string
}

// New returns the door. It makes no call to anyone.
func New(s store, send Sender, set Settings) (*Service, error) {
	if set.Now == nil {
		set.Now = time.Now
	}
	// Asked before each new member is made: a door without it would fall at the first stranger.
	if set.SignUpOpen == nil {
		return nil, errors.New("member: SignUpOpen is not set")
	}
	decoy, err := identity.Digits(6)
	if err != nil {
		return nil, err
	}
	party, err := passkey.NewParty(passkey.Settings{
		Host: set.RPID, Origin: set.Origin, Name: set.RPID, Algorithms: webauthn.CredentialParametersRecommendedL3(),
	})
	if err != nil {
		return nil, fmt.Errorf("member: %w", err)
	}
	d := &Service{
		store: s, send: send, settings: set, decoy: decoy,
		sendsByAddress: identity.NewLimiter(sendsByAddress...),
		sendsByIP:      identity.NewLimiter(sendsByIP),
		attemptsByIP:   identity.NewLimiter(attemptsByIP),
		signUpsByIP:    identity.NewLimiter(signUpsByIP),

		passkeysByMember:   identity.NewLimiter(passkeysByMember),
		passkeySignInsByIP: identity.NewLimiter(passkeySignInsByIP),
		party:              party,
		registrations:      passkey.NewCeremonies[storemember.MemberID](MaxRegistrations, set.Now),
		passkeySignIns:     passkey.NewCeremonies[struct{}](MaxPasskeySignIns, set.Now),

		challenges: map[string]*challenge{},
		relay:      make(chan struct{}, SendsAtOnce),
		closed:     make(chan struct{}),
		stopped:    make(chan struct{}),
		pause:      pause,
		digits:     identity.Digits,
		Keys:       NewKeys(s, signInKeys(), set.Log, set.Now),
	}
	d.lastSend.Store(int64(time.Second)) // until a mail has gone
	return d, nil
}

// Ready is nil when the instance may answer a member at all.
func (s *Service) Ready() error {
	if s.settings.Ready() != nil {
		return ErrNotReady
	}
	return nil
}

// Open reports whether members may sign in by code: whether the relay's record is served.
func (s *Service) Open() bool { return s.settings.Open() }

// SignUpOpen reports whether somebody new may sign up.
func (s *Service) SignUpOpen() bool { return s.settings.SignUpOpen() }

func (s *Service) admit() error {
	if err := s.Ready(); err != nil {
		return err
	}
	if !s.Open() {
		return ErrClosed
	}
	return nil
}

// AskCode asks for a code for an address, from the browser that holds previous, if any. It
// returns the new challenge that browser is to hold, which replaces the one before.
//
// It asks nobody whether the address has a member, and it answers the same when the
// address's share of codes is used up: that challenge has no code and no mail goes out.
// Whatever refuses a request refuses it for every address alike, but for the address's form.
func (s *Service) AskCode(ctx context.Context, email, ip, previous string) (string, error) {
	login, ok := loginIdentifier(email)
	if !ok {
		return "", ErrBadAddress
	}
	if err := s.admit(); err != nil {
		return "", err
	}
	now := s.settings.Now()
	if !s.sendsByIP.Allow(ip, now) {
		return "", ErrTooMany
	}
	id, err := identity.NewID()
	if err != nil {
		return "", ErrUnavailable
	}
	// Made before the share is read, so that the work is the same either way, and dropped
	// when no mail is to carry it.
	code, err := s.digits(6)
	if err != nil {
		return "", ErrUnavailable
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing {
		return "", ErrNotReady
	}
	s.sweep(now)
	live := len(s.challenges)
	if _, held := s.challenges[previous]; held {
		live--
	}
	if live >= MaxChallenges || s.jobs >= SendsAtOnce+SendsWaiting {
		return "", ErrBusy
	}
	delete(s.challenges, previous)
	if !s.sendsByAddress.Allow(string(login), now) {
		code = ""
	}
	s.challenges[id] = &challenge{login: login, code: code, expires: now.Add(CodeLifetime)}
	s.jobs++
	s.running.Add(1)
	// The mail outlives its request on purpose: waiting for the relay would let the answer's
	// time tell an address the relay refuses from one it takes. It carries a code the
	// browser has asked for and nothing of a session, the relay's client gives up on
	// a relay that stops answering, and a stop waits for it.
	go s.job(context.WithoutCancel(ctx), string(login), code)
	return id, nil
}

// sweep drops every expired challenge. The caller holds the lock.
func (s *Service) sweep(now time.Time) {
	for id, c := range s.challenges {
		if !now.Before(c.expires) {
			delete(s.challenges, id)
		}
	}
}

// job holds one place among the sends and gives it back. With a code it sends the mail.
// With none it sends nothing and stays about as long as the last mail took, so that the
// places say nothing of whose share is used up.
func (s *Service) job(ctx context.Context, to, code string) {
	defer s.running.Done()
	defer func() {
		s.mu.Lock()
		s.jobs--
		s.mu.Unlock()
	}()
	select {
	case s.relay <- struct{}{}:
		defer func() { <-s.relay }()
	case <-s.stopped:
		return
	}
	if code == "" {
		s.settings.Log.Info("sign-in code not sent", "reason", "address_limit")
		s.pause(time.Duration(s.lastSend.Load()), s.closed)
		return
	}
	s.mail(ctx, to, code)
}

// mail sends one code. A send that fails still counts against the address's share, and its
// code stays as it was: given back, a relay that is down would lift the limit on guessing.
func (s *Service) mail(ctx context.Context, to, code string) {
	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	go func() {
		select {
		case <-s.stopped:
			cancel()
		case <-ctx.Done():
		}
	}()
	defer func() {
		if recover() != nil {
			s.settings.Log.Error("sign-in code not sent", "reason", "panic")
		}
	}()
	start := s.settings.Now()
	err := s.send(ctx, to, MailSubject, fmt.Sprintf(MailCode, code)+"\n\n"+MailNote+"\n")
	s.lastSend.Store(int64(s.settings.Now().Sub(start)))
	if err != nil {
		// The error is not logged: a relay's own words can quote the address.
		s.settings.Log.Warn("sign-in code not sent", "reason", "relay_failed")
		return
	}
	s.settings.Log.Info("sign-in code sent")
}

func pause(d time.Duration, until <-chan struct{}) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-until:
	}
}

// Close refuses every new code and waits for the sends in hand and those waiting, until ctx
// ends; then it cancels what is left. It is called once, after the server has stopped
// serving and before the pools close.
func (s *Service) Close(ctx context.Context) {
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	close(s.closed)
	done := make(chan struct{})
	go func() {
		s.running.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	close(s.stopped)
}

// VerifyCode checks a code against the challenge the browser holds and, when it is right,
// spends the challenge and returns a sign-in token.
//
// The comparison and the count of a wrong attempt are one step under the lock, so guesses
// sent at once cannot pass the limit. A right code marks its challenge as in use before the
// store is asked, so two requests cannot both use it, and the mark comes off when the store,
// the sign-up limit or a closed sign-up says no.
func (s *Service) VerifyCode(ctx context.Context, held, code, ip string) (string, error) {
	if err := s.admit(); err != nil {
		return "", err
	}
	code = strings.TrimSpace(code)
	if !sixDigits.MatchString(code) {
		return "", ErrBadCode
	}
	if !s.attemptsByIP.Allow(ip, s.settings.Now()) {
		return "", ErrTooMany
	}
	c, err := s.attempt(held, code)
	if err != nil {
		return "", err
	}
	token, err := s.signIn(ctx, c.login, ip)

	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		// If the browser has asked for a new code meanwhile, c is no longer among the
		// challenges, and this puts nothing back.
		c.inUse = false
		return "", err
	}
	if s.challenges[held] == c {
		delete(s.challenges, held)
	}
	return token, nil
}

// attempt compares one code with a challenge's, counts it when it is wrong, and marks the
// challenge as in use when it is right.
func (s *Service) attempt(held, code string) (*challenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.challenges[held]
	if c == nil || !s.settings.Now().Before(c.expires) {
		delete(s.challenges, held)
		return nil, ErrCodeGone
	}
	if c.inUse {
		return nil, ErrBusy
	}
	against := c.code
	if against == "" {
		against = s.decoy
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(against)) != 1 || c.code == "" {
		c.attempts++
		if c.attempts >= CodeAttempts {
			delete(s.challenges, held)
			return nil, ErrCodeSpent
		}
		return nil, ErrCodeWrong
	}
	c.inUse = true
	return c, nil
}

// signIn finds the member an address belongs to, making the row at the first sign-in, and
// returns a token for it.
func (s *Service) signIn(ctx context.Context, login storemember.LoginIdentifier, ip string) (string, error) {
	id, err := s.store.ByLogin(ctx, login)
	if errors.Is(err, storemember.ErrNoMember) {
		if !s.settings.SignUpOpen() {
			return "", ErrSignUpClosed
		}
		if !s.signUpsByIP.Allow(ip, s.settings.Now()) {
			return "", ErrTooMany
		}
		id, err = s.create(ctx, login)
	}
	if err != nil {
		return "", ErrUnavailable
	}
	return s.signedIn(ctx, id)
}

// signedIn returns a token for a member who has shown who they are, by code, passkey or host:
// the token does not say which.
func (s *Service) signedIn(ctx context.Context, id storemember.MemberID) (string, error) {
	token, err := s.token(ctx, id)
	if err != nil {
		return "", err
	}
	s.settings.Log.Info("member signed in")
	return token, nil
}

// create makes a member row and returns the identifier of the row that is there afterwards:
// another first sign-in with the same address may have made it, and then it is that one's.
func (s *Service) create(ctx context.Context, login storemember.LoginIdentifier) (storemember.MemberID, error) {
	id, err := identity.NewID()
	if err != nil {
		return "", err
	}
	pseudonym, err := identity.NewID()
	if err != nil {
		return "", err
	}
	if err := s.store.Create(ctx, storemember.MemberID(id), login, storemember.Pseudonym(pseudonym), s.settings.Now()); err != nil {
		return "", err
	}
	return s.store.ByLogin(ctx, login)
}

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// address is one plain email address: before the @, what an address may hold unquoted, in
// parts between single dots; after it, a host name with a dot.
var address = regexp.MustCompile("^[a-z0-9!#$%&'*+/=?^_`{|}~-]+(\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*" +
	`@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// maxAddress is the longest address a mail can be sent to.
const maxAddress = 254

// loginIdentifier reads what a member typed as an address: trimmed, in lower case, and one
// address and nothing else. ASCII is asked for first, since lowering a letter that is not
// ASCII can give one that is.
func loginIdentifier(email string) (storemember.LoginIdentifier, bool) {
	email = strings.TrimSpace(email)
	for i := 0; i < len(email); i++ {
		if email[i] >= 0x80 {
			return "", false
		}
	}
	email = strings.ToLower(email)
	if len(email) > maxAddress || !address.MatchString(email) {
		return "", false
	}
	return storemember.LoginIdentifier(email), true
}
