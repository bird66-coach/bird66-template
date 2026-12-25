package identity

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTheForms(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		id, err := NewID()
		if err != nil || !regexp.MustCompile(`^[a-z2-7]{26}$`).MatchString(id) || seen[id] {
			t.Fatalf("NewID = %q, %v", id, err)
		}
		if !IsID(id) {
			t.Errorf("IsID(%q) is false", id)
		}
		seen[id] = true
		code, err := Digits(6)
		if err != nil || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
			t.Fatalf("Digits = %q, %v", code, err)
		}
	}
}

func TestWhatIsNoIdentifier(t *testing.T) {
	good := strings.Repeat("a", 26)
	for _, bad := range []string{"", good[1:], good + "a", good + "\n", "\n" + good, strings.ToUpper(good), good[1:] + "1", good[1:] + "\x00", good[2:] + "é"} {
		if IsID(bad) {
			t.Errorf("IsID(%q) is true", bad)
		}
	}
}

func TestTheLimiter(t *testing.T) {
	start := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return start.Add(d) }

	t.Run("the window slides", func(t *testing.T) {
		l := NewLimiter(Rule{2, time.Hour})
		for _, c := range []struct {
			after time.Duration
			want  bool
		}{
			{0, true}, {30 * time.Minute, true}, {59 * time.Minute, false},
			// The first event is an hour old, and the second is not: one place, not two.
			{time.Hour, true}, {time.Hour + time.Minute, false}, {90 * time.Minute, true},
		} {
			if got := l.Allow("a", at(c.after)); got != c.want {
				t.Errorf("after %v: %v, want %v", c.after, got, c.want)
			}
		}
		if !l.Allow("b", at(59*time.Minute)) {
			t.Error("one key's events counted for another")
		}
	})

	t.Run("each rule holds, and a refusal is not counted", func(t *testing.T) {
		l := NewLimiter(Rule{2, time.Hour}, Rule{3, 24 * time.Hour})
		got := []bool{}
		for _, h := range []int{0, 0, 0, 0, 2, 4, 23, 24, 24, 24} {
			got = append(got, l.Allow("a", at(time.Duration(h)*time.Hour)))
		}
		for i, want := range []bool{true, true, false, false, true, false, false, true, true, false} {
			if got[i] != want {
				t.Errorf("event %d: %v, want %v", i, got[i], want)
			}
		}
	})

	t.Run("many at once", func(t *testing.T) {
		l := NewLimiter(Rule{5, time.Hour})
		var allowed atomic.Int32
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				if l.Allow("a", start) {
					allowed.Add(1)
				}
			})
		}
		wg.Wait()
		if allowed.Load() != 5 {
			t.Errorf("%d allowed at once, want 5", allowed.Load())
		}
	})

	fill := func(t *testing.T, l *Limiter) {
		t.Helper()
		for i := range MaxKeys {
			if !l.Allow(strconv.Itoa(i), at(time.Duration(i)*time.Millisecond)) {
				t.Fatalf("key %d was refused", i)
			}
		}
	}

	t.Run("it is full and nothing is stale", func(t *testing.T) {
		l := NewLimiter(Rule{2, time.Hour})
		fill(t, l)
		// A new key is never refused for want of room: the quietest keys make room for it.
		if !l.Allow("one more", at(time.Hour-time.Millisecond)) {
			t.Fatal("a new key was refused while none is stale")
		}
		if got, want := len(l.events), MaxKeys-room+1; got != want {
			t.Errorf("%d keys held, want %d: room is made once for many keys", got, want)
		}
		if _, held := l.events[strconv.Itoa(room-1)]; held {
			t.Error("the quietest key was kept")
		}
		if _, held := l.events[strconv.Itoa(room)]; !held {
			t.Error("a key louder than the quietest was dropped")
		}
		// A key that was kept keeps its count.
		when := at(time.Hour - time.Millisecond)
		if !l.Allow(strconv.Itoa(room), when) || l.Allow(strconv.Itoa(room), when) {
			t.Error("a key that was kept lost its count")
		}
	})

	t.Run("it is full and some are stale", func(t *testing.T) {
		l := NewLimiter(Rule{2, time.Hour})
		fill(t, l)
		// The keys whose one event is an hour old or more are stale, and they alone go.
		if !l.Allow("one more", at(time.Hour+time.Duration(room)*time.Millisecond)) {
			t.Fatal("a new key was refused once some are stale")
		}
		if got, want := len(l.events), MaxKeys-(room+1)+1; got != want {
			t.Errorf("%d keys held, want %d: the stale keys and no other", got, want)
		}
		if _, held := l.events[strconv.Itoa(room+1)]; !held {
			t.Error("a key not yet stale was dropped")
		}
	})
}
