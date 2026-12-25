package member

import (
	"context"
	"errors"

	"mentor.example/server/identity"
	storemember "mentor.example/server/storage/member"
)

// ErrTaken says that nobody is linked to the identity and that the address its provider
// vouches for is a member's already. The two are never joined by the address (AD-17).
var ErrTaken = errors.New("member: the address is another member's")

// HostIdentity is one person at one issuer.
type HostIdentity = storemember.HostIdentity

// SignInByHost signs in the person an issuer names, making their member at the first sign-in,
// and returns a token. verified is the address the issuer says it has verified, or empty.
//
// The link decides, and the address never does. An address that is a member's here turns the
// person away, and otherwise it is forgotten: a new member's row holds none. Kept, it would let
// an emailed code open the account, which is linking by address from the other side.
func (s *Service) SignInByHost(ctx context.Context, who HostIdentity, verified, ip string) (string, error) {
	id, err := s.store.ByHostIdentity(ctx, who)
	if errors.Is(err, storemember.ErrNoMember) {
		if login, ok := loginIdentifier(verified); ok {
			_, err := s.store.ByLogin(ctx, login)
			if err == nil {
				return "", ErrTaken
			}
			if !errors.Is(err, storemember.ErrNoMember) {
				return "", ErrUnavailable
			}
		}
		if !s.settings.SignUpOpen() {
			return "", ErrSignUpClosed
		}
		if !s.signUpsByIP.Allow(ip, s.settings.Now()) {
			return "", ErrTooMany
		}
		id, err = s.createLinked(ctx, who)
	}
	if err != nil {
		return "", ErrUnavailable
	}
	return s.signedIn(ctx, id)
}

// createLinked makes a member and their link, and returns the member who is there afterwards:
// another first sign-in of the same person may have made one meanwhile.
func (s *Service) createLinked(ctx context.Context, who storemember.HostIdentity) (storemember.MemberID, error) {
	id, err := identity.NewID()
	if err != nil {
		return "", err
	}
	pseudonym, err := identity.NewID()
	if err != nil {
		return "", err
	}
	err = s.store.CreateLinked(ctx, storemember.MemberID(id), who, storemember.Pseudonym(pseudonym), s.settings.Now())
	if errors.Is(err, storemember.ErrLinkTaken) {
		return s.store.ByHostIdentity(ctx, who)
	}
	return storemember.MemberID(id), err
}
