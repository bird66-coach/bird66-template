package core

import "testing"

func TestTheBudget(t *testing.T) {
	for n, want := range map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 5: 2, 6: 3, 1_250_000: 500_000, 1_250_001: 500_001} {
		if got := Tokens(n); got != want {
			t.Errorf("%d bytes are %d tokens, want %d", n, got, want)
		}
	}
	for tokens := range 1000 {
		if most := TokenBytes(tokens); Tokens(most) > tokens || Tokens(most+1) <= tokens {
			t.Fatalf("%d tokens are at most %d bytes, which are %d; one more is %d", tokens, most, Tokens(most), Tokens(most+1))
		}
	}
	// The ruling's figures: half of a window of a million, 277 thousand words, 1.25 million bytes.
	if b := Budget(1_000_000); b != 500_000 || Words(b) != 277_500 || TokenBytes(b) != 1_250_000 {
		t.Errorf("a window of a million has a budget of %d tokens, %d words, %d bytes", b, Words(b), TokenBytes(b))
	}
	if b := Budget(200_000); b != 100_000 {
		t.Errorf("the smallest window has a budget of %d", b)
	}
}
