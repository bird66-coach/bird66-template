package identity

import (
	"cmp"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"math/big"
	"regexp"
	"slices"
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

// IsID reports whether s has the form NewID gives. It says nothing of whose it is.
func IsID(s string) bool { return idForm.MatchString(s) }

var idForm = regexp.MustCompile(`^[a-z2-7]{26}$`)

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
// A new key is always counted. When the limiter is full it makes room for it: it drops the
// keys whose events are all past the window and, when those are too few, the keys that have
// been quiet longest. So a sender with MaxKeys addresses or internet addresses can make the
// limiter forget a key sooner than the window would, and cannot stop it counting anyone.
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
		l.makeRoom(at)
	}
	if len(past) >= l.most {
		past = past[len(past)-l.most+1:]
	}
	l.events[key] = append(past[:len(past):len(past)], at)
	return true
}

// room is how many places makeRoom frees at least, so that a full limiter is not read
// through again for each new key.
const room = MaxKeys / 100

// makeRoom frees at least room places. It drops every key whose newest event is past the
// longest window, and when those are fewer than room, the keys whose newest event is oldest.
// The caller holds the lock.
func (l *Limiter) makeRoom(at int64) {
	type held struct {
		key    string
		newest int64
	}
	live := make([]held, 0, len(l.events))
	for key, events := range l.events {
		newest := events[len(events)-1]
		if newest+int64(l.window) <= at {
			delete(l.events, key)
			continue
		}
		live = append(live, held{key, newest})
	}
	need := room - (MaxKeys - len(l.events))
	if need <= 0 {
		return
	}
	slices.SortFunc(live, func(a, b held) int { return cmp.Compare(a.newest, b.newest) })
	for _, h := range live[:min(need, len(live))] {
		delete(l.events, h.key)
	}
}
