// Package membertest is the members' store for the tests: what storage/member holds, in
// memory. transport/member's tests put the real door over it, since transport may not reach
// storage. It is no part of any binary: only tests import it.
package membertest

import (
	"context"
	"sync"
	"time"

	storemember "mentor.example/server/storage/member"
)

// Store is the member rows and the sign-in keys, in memory. Calls counts every statement,
// and Err, when set, is what each returns. Hold, when set, keeps ByLogin waiting until it is
// closed, and Entered hears of each that waits. Lose, when set, is the row another sign-in
// makes just before Create. While a service is using the store, a test changes it in Set.
type Store struct {
	mu      sync.Mutex
	Rows    map[storemember.LoginIdentifier]storemember.MemberID
	Names   map[storemember.MemberID]storemember.Pseudonym
	Keys    []storemember.SigningKey
	Calls   int
	Err     error
	Hold    chan struct{}
	Entered chan struct{}
	Lose    storemember.MemberID
}

// New is a store that holds nothing.
func New() *Store {
	return &Store{Rows: map[storemember.LoginIdentifier]storemember.MemberID{}, Names: map[storemember.MemberID]storemember.Pseudonym{}, Entered: make(chan struct{}, 100)}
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

// Set changes the store between its calls.
func (f *Store) Set(change func(*Store)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}
