// Package membertest is the members' store for the tests: what storage/member holds, in
// memory. transport/member's tests put the real door over it, since transport may not reach
// storage. It is no part of any binary: only tests import it.
package membertest

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"

	storemember "mentor.example/server/storage/member"
)

// Store is the member rows, the passkeys and the sign-in keys, in memory. Calls counts every statement,
// and Err, when set, is what each returns. ErrOf is LoginIdentifierOf's alone. Hold, when set, keeps ByLogin waiting until it is
// closed, and Entered hears of each that waits. Lose, when set, is the row another sign-in
// makes just before Create. While a service is using the store, a test changes it in Set.
type Store struct {
	mu      sync.Mutex
	Rows    map[storemember.LoginIdentifier]storemember.MemberID
	Names   map[storemember.MemberID]storemember.Pseudonym
	Keys    []storemember.SigningKey
	Passes  map[storemember.MemberID][]storemember.Passkey
	Calls   int
	Err     error
	ErrOf   error
	Hold    chan struct{}
	Entered chan struct{}
	Lose    storemember.MemberID
}

// New is a store that holds nothing.
func New() *Store {
	return &Store{Rows: map[storemember.LoginIdentifier]storemember.MemberID{}, Names: map[storemember.MemberID]storemember.Pseudonym{},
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
	for _, there := range f.Rows {
		if there == id {
			return true, f.Err
		}
	}
	return false, f.Err
}

func (f *Store) SigningKeys(context.Context) ([]storemember.SigningKey, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	return append([]storemember.SigningKey(nil), f.Keys...), f.Err
}

func (f *Store) AddSigningKey(_ context.Context, k storemember.SigningKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls++
	if f.Err != nil {
		return f.Err
	}
	f.Keys = append([]storemember.SigningKey{k}, f.Keys...)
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
