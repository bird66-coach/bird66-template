// Package membertest is the members' store for the tests: what storage/member holds, in
// memory. transport/member's tests put the real door over it, since transport may not reach
// storage. It is no part of any binary: only tests import it.
package membertest

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"sync"
	"time"

	storemember "mentor.example/server/storage/member"
)

// Store is the member rows, the passkeys, the links and the signing keys, in memory. Calls counts every statement,
// and Err, when set, is what each returns. ErrOf is LoginIdentifierOf's alone. Hold, when set, keeps ByLogin waiting until it is
// closed, and Entered hears of each that waits. Lose, when set, is the row another sign-in
// makes just before Create or CreateLinked. While a service is using the store, a test changes it in Set.
type Store struct {
	mu      sync.Mutex
	Rows    map[storemember.LoginIdentifier]storemember.MemberID
	Names   map[storemember.MemberID]storemember.Pseudonym
	Links   map[storemember.HostIdentity]storemember.MemberID
	Keys    map[storemember.KeyPurpose][]storemember.SigningKey // the newest first
	Passes  map[storemember.MemberID][]storemember.Passkey
	Calls   int
	Err     error
	ErrOf   error
	Hold    chan struct{}
	Entered chan struct{}
	Lose    storemember.MemberID

	// Front is each member's newest version of each front-door event, and Consents the
	// consent pseudonym of each acceptance, in order.
	Front    map[storemember.MemberID]map[string]string
	Consents []storemember.Pseudonym
}

// New is a store that holds nothing.
func New() *Store {
	return &Store{Rows: map[storemember.LoginIdentifier]storemember.MemberID{}, Names: map[storemember.MemberID]storemember.Pseudonym{},
		Links: map[storemember.HostIdentity]storemember.MemberID{}, Keys: map[storemember.KeyPurpose][]storemember.SigningKey{},
		Front:  map[storemember.MemberID]map[string]string{},
		Passes: map[storemember.MemberID][]storemember.Passkey{}, Entered: make(chan struct{}, 100)}
}

// ByLogin, Create, Exists, SigningKeys and AddSigningKey are storage/member's.
func (f *Store) ByLogin(_ context.Context, login storemember.LoginIdentifier) (storemember.MemberID, error) {
	f.mu.Lock()
	hold := f.Hold
	f.mu.Unlock()
	if hold != nil {
		f.Entered <- struct{}{}
		<-hold
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return "", f.Err
	}
	id, ok := f.Rows[login]
	if !ok {
		return "", storemember.ErrNoMember
	}
	return id, nil
}

func (f *Store) Create(_ context.Context, id storemember.MemberID, login storemember.LoginIdentifier, p storemember.Pseudonym, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	if f.Lose != "" {
		f.Rows[login] = f.Lose
	}
	if _, there := f.Rows[login]; !there {
		f.Rows[login], f.Names[id] = id, p
	}
	return nil
}

func (f *Store) Exists(_ context.Context, id storemember.MemberID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	_, there := f.loginOf(id)
	return there, f.Err
}

func (f *Store) SigningKeys(_ context.Context, purpose storemember.KeyPurpose, at time.Time) ([]storemember.SigningKey, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	var out []storemember.SigningKey
	for _, k := range f.Keys[purpose] {
		if k.RetiredAt.IsZero() || k.RetiredAt.After(at) {
			out = append(out, k)
		}
	}
	return out, f.Err
}

func (f *Store) AddSigningKey(_ context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	f.Keys[purpose] = append([]storemember.SigningKey{k}, f.Keys[purpose]...)
	return nil
}

// RotateSigningKey, RetireSigningKey, ByHostIdentity and CreateLinked are storage/member's.
func (f *Store) RotateSigningKey(_ context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey, now, until time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	held := f.Keys[purpose]
	switch {
	case f.Err != nil:
		return f.Err
	case len(held) == 0:
		return storemember.ErrNoKey
	}
	for _, old := range held {
		if old.RetiredAt.After(now) {
			return storemember.ErrRotationInHand
		}
	}
	held[0].RetiredAt = until
	f.Keys[purpose] = append([]storemember.SigningKey{k}, held...)
	return nil
}

func (f *Store) RetireSigningKey(_ context.Context, purpose storemember.KeyPurpose, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	for i, old := range f.Keys[purpose] {
		if old.RetiredAt.After(now) {
			f.Keys[purpose][i].RetiredAt = now
			return nil
		}
	}
	return storemember.ErrNothingToRetire
}

func (f *Store) ByHostIdentity(_ context.Context, who storemember.HostIdentity) (storemember.MemberID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return "", f.Err
	}
	id, ok := f.Links[who]
	if !ok {
		return "", storemember.ErrNoMember
	}
	return id, nil
}

func (f *Store) CreateLinked(_ context.Context, id storemember.MemberID, who storemember.HostIdentity, p storemember.Pseudonym, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	if f.Lose != "" {
		f.Links[who] = f.Lose
	}
	if _, there := f.Links[who]; there {
		return storemember.ErrLinkTaken
	}
	f.Links[who], f.Names[id] = id, p
	return nil
}

// LoginIdentifierOf, PasskeyIDs, Passkey and AddPasskey are storage/member's.
func (f *Store) LoginIdentifierOf(_ context.Context, id storemember.MemberID) (storemember.LoginIdentifier, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil || f.ErrOf != nil {
		return "", errors.Join(f.Err, f.ErrOf)
	}
	login, there := f.loginOf(id)
	if !there {
		return "", storemember.ErrNoMember
	}
	return login, nil
}

// loginOf is the address a member's row is under, empty for a member who has none, and
// whether there is a row. The caller holds the lock.
func (f *Store) loginOf(id storemember.MemberID) (storemember.LoginIdentifier, bool) {
	for login, of := range f.Rows {
		if of == id {
			return login, true
		}
	}
	for _, of := range f.Links {
		if of == id {
			return "", true
		}
	}
	return "", false
}

func (f *Store) PasskeyIDs(_ context.Context, id storemember.MemberID) ([][]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	var ids [][]byte
	for _, p := range f.Passes[id] {
		ids = append(ids, p.ID)
	}
	return ids, f.Err
}

func (f *Store) Passkey(_ context.Context, id storemember.MemberID, credentialID []byte) (storemember.Passkey, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return storemember.Passkey{}, f.Err
	}
	for _, p := range f.Passes[id] {
		if bytes.Equal(p.ID, credentialID) {
			return p, nil
		}
	}
	return storemember.Passkey{}, storemember.ErrNoPasskey
}

func (f *Store) AddPasskey(_ context.Context, id storemember.MemberID, p storemember.Passkey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	for _, theirs := range f.Passes {
		for _, one := range theirs {
			if bytes.Equal(one.ID, p.ID) {
				return storemember.ErrPasskeyTaken
			}
		}
	}
	if _, there := f.loginOf(id); !there {
		return storemember.ErrNoMember
	}
	f.Passes[id] = append(f.Passes[id], p)
	return nil
}

// Set changes the store between its calls.
func (f *Store) Set(change func(*Store)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

// Subject stands in for core.PairwiseSubject, for the tests of packages that import neither
// core nor storage.
func Subject(client string, id storemember.MemberID) string { return client + "/" + string(id) }

// Linked is the member linked to a person at an issuer, or empty.
func (f *Store) Linked(issuer, subject string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.Links[storemember.HostIdentity{Issuer: issuer, Subject: subject}])
}

// FrontDoorEvents, AppendFrontDoorEvent and AcceptTerms are storage/member's.
func (f *Store) FrontDoorEvents(_ context.Context, id storemember.MemberID) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return nil, f.Err
	}
	if _, there := f.loginOf(id); !there {
		return nil, storemember.ErrNoMember
	}
	return maps.Clone(f.Front[id]), nil
}

func (f *Store) AppendFrontDoorEvent(_ context.Context, id storemember.MemberID, event, _, version string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	if _, there := f.loginOf(id); !there {
		return storemember.ErrNoMember
	}
	if f.Front[id] == nil {
		f.Front[id] = map[string]string{}
	}
	f.Front[id][event] = version
	return nil
}

func (f *Store) AcceptTerms(ctx context.Context, id storemember.MemberID, consent storemember.Pseudonym, version string, _ time.Time) error {
	if err := f.AppendFrontDoorEvent(ctx, id, "terms", "", version); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Consents = append(f.Consents, consent)
	return nil
}
