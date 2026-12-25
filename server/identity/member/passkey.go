package member

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity"
	"mentor.example/server/identity/passkey"
	storemember "mentor.example/server/storage/member"
)

// The rules of a member's passkeys.
const (
	// FreshSignIn is how recent a sign-in must be for what a signed-in browser alone may not
	// do: it may have been left open by its member.
	FreshSignIn = 5 * time.Minute

	// MaxPasskeys is the most one member can have. It is counted when one begins, so
	// registrations that overlap can pass it by a few.
	MaxPasskeys = 10

	// MaxRegistrations and MaxPasskeySignIns bound the ceremonies live at once. They are
	// apart, so that strangers who fill the one leave the other open.
	MaxRegistrations  = 10_000
	MaxPasskeySignIns = 10_000
)

// The limits on beginning a ceremony, by member and by the client's internet address.
var (
	passkeysByMember   = identity.Rule{Max: 20, Window: time.Hour}
	passkeySignInsByIP = identity.Rule{Max: 100, Window: time.Hour}
)

// The errors of the passkey ceremonies. None says which of its reasons it was.
var (
	ErrPasskeyStale   = errors.New("member: the sign-in is not recent enough to add a passkey")
	ErrPasskeyFull    = errors.New("member: the member has as many passkeys as one may")
	ErrPasskeyFailed  = errors.New("member: no passkey was added")
	ErrPasskeyRefused = errors.New("member: the passkey does not sign in")
)

// Fresh reports whether a sign-in is recent enough for what FreshSignIn guards. A sign-in by
// passkey is as fresh as one by code.
func (s *Service) Fresh(se Session) bool {
	return s.settings.Now().Sub(se.SignedInAt) < FreshSignIn
}

// BeginPasskey starts adding a passkey for a signed-in member. It returns the options for
// the browser and the ceremony's name. A member has one such ceremony in hand: a new one
// takes the place of the one before.
//
// The options hold the member's address, which is the name the passkey shows, and the
// member's identifier, which it carries unseen. Both go to the member's own browser.
func (s *Service) BeginPasskey(ctx context.Context, se Session) (json.RawMessage, string, error) {
	if err := s.Ready(); err != nil {
		return nil, "", err
	}
	if !s.Fresh(se) {
		return nil, "", ErrPasskeyStale
	}
	if !s.passkeysByMember.Allow(string(se.Member), s.settings.Now()) {
		return nil, "", ErrTooMany
	}
	ids, err := s.store.PasskeyIDs(ctx, se.Member)
	if err != nil {
		return nil, "", ErrUnavailable
	}
	if len(ids) >= MaxPasskeys {
		return nil, "", ErrPasskeyFull
	}
	login, err := s.store.LoginIdentifierOf(ctx, se.Member)
	if errors.Is(err, storemember.ErrNoMember) {
		return nil, "", ErrSignedOut
	}
	if err != nil {
		return nil, "", ErrUnavailable
	}
	u := &passkey.User{ID: []byte(se.Member), Name: string(login)}
	if u.Name == "" {
		u.Name = s.settings.RPID
	}
	for _, id := range ids {
		u.Passkeys = append(u.Passkeys, passkey.Stored(id, nil, false))
	}
	options, held, err := s.party.BeginCreate(u)
	if err != nil {
		return nil, "", ErrUnavailable
	}
	return begun(s.registrations.Begin(options, held, se.Member, func(of storemember.MemberID) bool { return of == se.Member }))
}

// FinishPasskey stores the passkey a browser made. How recent the sign-in is was asked at
// the beginning, and the ceremony's own time bounds the rest.
func (s *Service) FinishPasskey(ctx context.Context, se Session, ceremony string, answer []byte) error {
	if err := s.Ready(); err != nil {
		return err
	}
	held, of, ok := s.registrations.Take(ceremony)
	if !ok || of != se.Member {
		return ErrPasskeyFailed
	}
	made, err := s.party.FinishCreate(held, answer, func() (*passkey.User, error) {
		return &passkey.User{ID: []byte(se.Member)}, nil
	})
	if err != nil || len(made.ID) < storemember.MinPasskeyID || len(made.PublicKey) > storemember.MaxPasskeyKey {
		return ErrPasskeyFailed
	}
	switch err := s.store.AddPasskey(ctx, se.Member, storemember.Passkey{
		ID: made.ID, PublicKey: made.PublicKey, BackupEligible: made.Flags.BackupEligible,
	}); {
	case errors.Is(err, storemember.ErrPasskeyTaken):
		return ErrPasskeyFailed
	case errors.Is(err, storemember.ErrNoMember):
		return ErrSignedOut
	case err != nil:
		return ErrUnavailable
	}
	s.settings.Log.Info("member passkey added")
	return nil
}

// BeginPasskeySignIn starts a sign-in by passkey. Its options name no passkey and no member.
//
// It does not ask whether sign-in by email is open: a passkey sends nothing to anybody, and
// what closes the other is that the mail relay may not serve members.
func (s *Service) BeginPasskeySignIn(ip string) (json.RawMessage, string, error) {
	if err := s.Ready(); err != nil {
		return nil, "", err
	}
	if !s.passkeySignInsByIP.Allow(ip, s.settings.Now()) {
		return nil, "", ErrTooMany
	}
	options, held, err := s.party.BeginGet()
	if err != nil {
		return nil, "", ErrUnavailable
	}
	return begun(s.passkeySignIns.Begin(options, held, struct{}{}, nil))
}

// FinishPasskeySignIn returns a sign-in token for the member whose passkey answered. Every
// answer that does not sign in is one error, whatever was wrong with it.
func (s *Service) FinishPasskeySignIn(ctx context.Context, ceremony string, answer []byte) (string, error) {
	if err := s.Ready(); err != nil {
		return "", err
	}
	held, _, ok := s.passkeySignIns.Take(ceremony)
	if !ok {
		return "", ErrPasskeyRefused
	}
	u, used, err := s.party.FinishGet(held, answer, func(id, handle []byte) (*passkey.User, error) {
		// What the browser sent: held to an identifier's form before the database sees it,
		// and a claim until the signature is checked against that row's key.
		if !identity.IsID(string(handle)) {
			return nil, ErrPasskeyRefused
		}
		p, err := s.store.Passkey(ctx, storemember.MemberID(handle), id)
		if errors.Is(err, storemember.ErrNoPasskey) {
			return nil, ErrPasskeyRefused
		}
		if err != nil {
			return nil, ErrUnavailable
		}
		return &passkey.User{ID: handle, Passkeys: []webauthn.Credential{passkey.Stored(p.ID, p.PublicKey, p.BackupEligible)}}, nil
	})
	if errors.Is(err, ErrUnavailable) {
		return "", ErrUnavailable
	}
	if err != nil || passkey.Cloned(used) {
		return "", ErrPasskeyRefused
	}
	return s.signedIn(ctx, storemember.MemberID(u.ID))
}

// begun gives a ceremony store's refusal the door's own name.
func begun(options json.RawMessage, ceremony string, err error) (json.RawMessage, string, error) {
	switch {
	case errors.Is(err, passkey.ErrFull):
		return nil, "", ErrBusy
	case err != nil:
		return nil, "", ErrUnavailable
	}
	return options, ceremony, nil
}
