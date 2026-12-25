package member

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"mentor.example/server/identity"
	storemember "mentor.example/server/storage/member"
)

// The two overlaps: how long a key goes on being accepted once a newer one signs. They are not
// one constant. A platform reads the keys again within the day; a sign-in key must be accepted
// for as long as a token it signed may live.
const (
	SignInKeyOverlap = TokenLifetime
	IDTokenOverlap   = 24 * time.Hour
)

// What a rotation or a retirement may be refused with.
var (
	ErrNoKey           = errors.New("member: no key has been made yet")
	ErrRotationInHand  = errors.New("member: the key before this one is still accepted")
	ErrNothingToRetire = errors.New("member: no old key is still accepted")
)

// keyStore is the identity role's store over the keys that sign.
type keyStore interface {
	SigningKeys(ctx context.Context, purpose storemember.KeyPurpose, at time.Time) ([]storemember.SigningKey, error)
	AddSigningKey(ctx context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey) error
	RotateSigningKey(ctx context.Context, purpose storemember.KeyPurpose, k storemember.SigningKey, now, until time.Time) error
	RetireSigningKey(ctx context.Context, purpose storemember.KeyPurpose, now time.Time) error
}

// KeyKind is one purpose's kind of key.
type KeyKind[K any] struct {
	Purpose storemember.KeyPurpose
	Overlap time.Duration
	Made    string // the log's line when the first key is made

	New  func() ([]byte, error)                    // a new private key, as the store holds it
	Read func(id string, private []byte) (K, bool) // the same, ready for use
}

// Key is one live key, ready for use.
type Key[K any] struct {
	ID                   string
	Key                  K
	CreatedAt, RetiredAt time.Time // RetiredAt is zero for the key that signs
}

// Keys holds the live keys of one purpose: the one that signs, and in an overlap the one
// before it. They are read from the store once and kept in memory until a rotation or a
// retirement.
type Keys[K any] struct {
	store keyStore
	kind  KeyKind[K]
	log   *slog.Logger
	now   func() time.Time

	held atomic.Pointer[[]Key[K]]
	mu   sync.Mutex // held while the keys are read, made or changed
}

// NewKeys returns a purpose's keys. It reads nothing yet.
func NewKeys[K any](store keyStore, kind KeyKind[K], log *slog.Logger, now func() time.Time) *Keys[K] {
	return &Keys[K]{store: store, kind: kind, log: log, now: now}
}

// Live returns every key that is accepted now, the one that signs first. With mayMake set and
// none there, one is made.
func (k *Keys[K]) Live(ctx context.Context, mayMake bool) ([]Key[K], error) {
	held := k.held.Load()
	if held == nil {
		var err error
		if held, err = k.read(ctx, mayMake); err != nil {
			return nil, err
		}
	}
	now := k.now()
	var out []Key[K]
	for _, one := range *held {
		if one.RetiredAt.IsZero() || now.Before(one.RetiredAt) {
			out = append(out, one)
		}
	}
	return out, nil
}

func (k *Keys[K]) read(ctx context.Context, mayMake bool) (*[]Key[K], error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if held := k.held.Load(); held != nil {
		return held, nil
	}
	rows, err := k.store.SigningKeys(ctx, k.kind.Purpose, k.now())
	if err != nil {
		return nil, ErrUnavailable
	}
	if len(rows) == 0 {
		if !mayMake {
			return &[]Key[K]{}, nil
		}
		row, err := k.fresh()
		if err != nil {
			return nil, ErrUnavailable
		}
		if err := k.store.AddSigningKey(ctx, k.kind.Purpose, row); err != nil {
			return nil, ErrUnavailable
		}
		k.log.Info(k.kind.Made)
		rows = append(rows, row)
	}
	var out []Key[K]
	for _, row := range rows {
		one, ok := k.kind.Read(row.ID, row.Private)
		if !ok {
			return nil, ErrUnavailable
		}
		out = append(out, Key[K]{ID: row.ID, Key: one, CreatedAt: row.CreatedAt, RetiredAt: row.RetiredAt})
	}
	k.held.Store(&out)
	return &out, nil
}

func (k *Keys[K]) fresh() (storemember.SigningKey, error) {
	id, err := identity.NewID()
	if err != nil {
		return storemember.SigningKey{}, err
	}
	private, err := k.kind.New()
	if err != nil {
		return storemember.SigningKey{}, err
	}
	return storemember.SigningKey{ID: id, Private: private, CreatedAt: k.now()}, nil
}

// KeyState is what the console shows of a purpose's keys.
type KeyState struct {
	Since time.Time // when the key that signs was made; zero before the first
	Until time.Time // the end of the overlap; zero when there is none
}

// State is the purpose's keys as they stand. It makes none.
func (k *Keys[K]) State(ctx context.Context) (KeyState, error) {
	live, err := k.Live(ctx, false)
	if err != nil {
		return KeyState{}, err
	}
	var st KeyState
	for _, one := range live {
		if one.RetiredAt.IsZero() {
			st.Since = one.CreatedAt
		} else {
			st.Until = one.RetiredAt
		}
	}
	return st, nil
}

// Rotate makes a new key, which signs from now on, and lets the one before it be accepted for
// the overlap.
func (k *Keys[K]) Rotate(ctx context.Context) error {
	row, err := k.fresh()
	if err != nil {
		return ErrUnavailable
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now()
	err = k.store.RotateSigningKey(ctx, k.kind.Purpose, row, now, now.Add(k.kind.Overlap))
	return k.changed(err, "signing key rotated")
}

// Retire stops accepting the key before the one that signs.
func (k *Keys[K]) Retire(ctx context.Context) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	err := k.store.RetireSigningKey(ctx, k.kind.Purpose, k.now())
	return k.changed(err, "signing key retired")
}

// changed forgets the keys in memory, whatever the store said: a store that failed to answer
// may have written all the same. The caller holds the lock.
func (k *Keys[K]) changed(err error, line string) error {
	k.held.Store(nil)
	switch {
	case errors.Is(err, storemember.ErrNoKey):
		return ErrNoKey
	case errors.Is(err, storemember.ErrRotationInHand):
		return ErrRotationInHand
	case errors.Is(err, storemember.ErrNothingToRetire):
		return ErrNothingToRetire
	case err != nil:
		return ErrUnavailable
	}
	k.log.Info(line, "purpose", string(k.kind.Purpose))
	return nil
}
