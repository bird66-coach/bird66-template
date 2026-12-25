package identity

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAShelfHoldsSoManyForSoLong(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	s := NewShelf[int](2, time.Minute, func() time.Time { return now })
	if !s.Put("a", 1) || !s.Put("b", 2) || s.Put("c", 3) {
		t.Fatal("it does not hold two and no more")
	}
	if v, ok := s.Peek("a"); !ok || v != 1 {
		t.Errorf("a look: %d, %v", v, ok)
	}
	if v, ok := s.TakeIf("a", func(v int) bool { return v == 2 }); ok || v != 0 {
		t.Errorf("another one was meant: %d, %v", v, ok)
	}
	if v, ok := s.Take("a"); !ok || v != 1 {
		t.Errorf("it was left there: %d, %v", v, ok)
	}
	if _, ok := s.Take("a"); ok {
		t.Error("it was taken twice")
	}
	now = now.Add(time.Minute - time.Nanosecond)
	if _, ok := s.Peek("b"); !ok {
		t.Error("it went before its time")
	}
	now = now.Add(time.Nanosecond)
	if _, ok := s.Take("b"); ok {
		t.Error("it stayed past its time")
	}
	s.Put("d", 4)
	s.Put("e", 5)
	now = now.Add(time.Minute)
	if !s.Put("f", 6) {
		t.Error("what has expired makes no room")
	}

	s.Put("once", 1)
	var taken atomic.Int32
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			if _, ok := s.Take("once"); ok {
				taken.Add(1)
			}
			s.Put(strconv.Itoa(i), i)
		})
	}
	wg.Wait()
	if taken.Load() != 1 {
		t.Errorf("forty at once: %d took it", taken.Load())
	}
}
