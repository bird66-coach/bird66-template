package identity

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

// encoding is lowercase base32 without padding, the identifier convention.
var encoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// NewID is 128 random bits in lowercase base32: 26 characters.
func NewID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("identity: random: %w", err)
	}
	return encoding.EncodeToString(b), nil
}

// Digits is n uniformly random decimal digits.
func Digits(n int) (string, error) {
	var b strings.Builder
	for range n {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("identity: random: %w", err)
		}
		b.WriteByte(byte('0' + d.Int64()))
	}
	return b.String(), nil
}

// MaxKeys bounds how many keys a Limiter counts at once. Anyone can bring a new key, so
// without a bound its memory is anyone's to fill.
const MaxKeys = 50_000

// Rule is at most Max events in any span of Window.
type Rule struct {
	Max    int
	Window time.Duration
}

// Limiter counts events for each key, in this process's memory and nowhere else, and holds
// each key to every one of its rules.
type Limiter struct {
	rules  []Rule
	most   int           // the largest Max: no key needs more events than this kept
	window time.Duration // the longest Window: an event older than this counts for nothing

	mu     sync.Mutex
	events map[string][]int64 // each key's events, oldest first, in Unix nanoseconds
	full   int64              // no key goes stale before this, as the last sweep read it
}

// NewLimiter returns a limiter over the rules.
func NewLimiter(rules ...Rule) *Limiter {
	l := &Limiter{rules: rules, events: map[string][]int64{}}
	for _, r := range rules {
		l.most, l.window = max(l.most, r.Max), max(l.window, r.Window)
	}
	return l
}

// Allow reports whether one more event at now keeps the key within every rule, and counts
// the event when it does. Reading and counting are one step, so events at once cannot pass a
// limit together. An event that is refused is not counted.
//
// When the limiter is full it drops the keys whose events are all past the window. If it is
// still full, a new key is refused as one over its limit.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	at := now.UnixNano()
	past, known := l.events[key]
	for _, r := range l.rules {
		n := 0
		for _, e := range past {
			if e > at-int64(r.Window) {
				n++
			}
		}
		if n >= r.Max {
			return false
		}
	}
	if !known && len(l.events) >= MaxKeys {
		l.sweep(at)
		if len(l.events) >= MaxKeys {
			return false
		}
	}
	if len(past) >= l.most {
		past = past[len(past)-l.most+1:]
	}
	l.events[key] = append(past[:len(past):len(past)], at)
	return true
}

// sweep drops every key whose newest event is past the longest window. A key's newest event
// only moves later, so until the earliest of them goes stale there is nothing to drop, and a
// full limiter is not read through again for each new key.
func (l *Limiter) sweep(at int64) {
	if at < l.full {
		return
	}
	l.full = at + int64(l.window)
	for key, events := range l.events {
		stale := events[len(events)-1] + int64(l.window)
		if stale <= at {
			delete(l.events, key)
			continue
		}
		l.full = min(l.full, stale)
	}
}
