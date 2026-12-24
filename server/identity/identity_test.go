package identity

import (
	"regexp"
	"strconv"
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
		seen[id] = true
		code, err := Digits(6)
		if err != nil || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
			t.Fatalf("Digits = %q, %v", code, err)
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

	t.Run("it is full", func(t *testing.T) {
		l := NewLimiter(Rule{2, time.Hour})
		for i := range MaxKeys {
			if !l.Allow(strconv.Itoa(i), at(time.Duration(i)*time.Millisecond)) {
				t.Fatalf("key %d was refused", i)
			}
		}
		if l.Allow("one more", at(time.Hour-time.Millisecond)) {
			t.Error("a new key was taken while none is stale")
		}
		if !l.Allow("7", at(time.Hour-time.Millisecond)) {
			t.Error("a key already counted was refused as if it were new")
		}
		if !l.Allow("one more", at(time.Hour)) {
			t.Error("a new key was refused once the first is stale")
		}
		if len(l.events) > MaxKeys {
			t.Errorf("%d keys held", len(l.events))
		}
	})
}
