package identity

import (
	"sync"
	"time"
)

// Shelf holds values for a time, each under a random name, and no more than so many at once.
type Shelf[T any] struct {
	most     int
	lifetime time.Duration
	now      func() time.Time

	mu   sync.Mutex
	held map[string]shelved[T]
}

type shelved[T any] struct {
	value   T
	expires time.Time
}

// NewShelf holds at most most values, each for a lifetime, by the clock now.
func NewShelf[T any](most int, lifetime time.Duration, now func() time.Time) *Shelf[T] {
	return &Shelf[T]{most: most, lifetime: lifetime, now: now, held: map[string]shelved[T]{}}
}

// Put holds a value, or reports that there is no room. What has expired makes room first.
func (s *Shelf[T]) Put(name string, value T) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if len(s.held) >= s.most {
		for k, one := range s.held {
			if !now.Before(one.expires) {
				delete(s.held, k)
			}
		}
	}
	if len(s.held) >= s.most {
		return false
	}
	s.held[name] = shelved[T]{value, now.Add(s.lifetime)}
	return true
}

// Peek is a live value, left where it is.
func (s *Shelf[T]) Peek(name string) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live(name)
}

func (s *Shelf[T]) live(name string) (value T, ok bool) {
	one, there := s.held[name]
	if !there {
		return value, false
	}
	if !s.now().Before(one.expires) {
		delete(s.held, name)
		return value, false
	}
	return one.value, true
}

// Take is a live value, taken out as it is read: of any number who ask, one gets it.
func (s *Shelf[T]) Take(name string) (T, bool) {
	return s.TakeIf(name, func(T) bool { return true })
}

// TakeIf takes a live value out if it is the one meant, and otherwise leaves it.
func (s *Shelf[T]) TakeIf(name string, meant func(T) bool) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.live(name)
	if !ok || !meant(value) {
		var none T
		return none, false
	}
	delete(s.held, name)
	return value, true
}
