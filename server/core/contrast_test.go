package core

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func TestRelativeLuminance(t *testing.T) {
	// Channels 10 and 11 sit on either side of the 0.04045 threshold, so a moved threshold
	// changes one of them.
	cases := []struct {
		hex  string
		want float64
	}{
		{"#000000", 0},
		{"#ffffff", 1},
		{"#0a0a0a", 0.003035270},
		{"#0b0b0b", 0.003346536},
	}
	for _, c := range cases {
		t.Run(c.hex, func(t *testing.T) {
			got, err := RelativeLuminance(c.hex)
			if err != nil {
				t.Fatalf("RelativeLuminance(%q): %v", c.hex, err)
			}
			if math.Abs(got-c.want) > 1e-9 {
				t.Fatalf("RelativeLuminance(%q) = %.9f, want %.9f", c.hex, got, c.want)
			}
		})
	}
	for _, bad := range []string{"", "#fff", "ffffff", "#gggggg", "#+fffff", "#ffffff00", "rgb(0,0,0)"} {
		t.Run(fmt.Sprintf("%q", bad), func(t *testing.T) {
			if _, err := RelativeLuminance(bad); !errors.Is(err, ErrNotAColour) {
				t.Fatalf("RelativeLuminance(%q) must return ErrNotAColour; got %v", bad, err)
			}
		})
	}
}

func TestContrastRatio(t *testing.T) {
	ratio := func(a, b string) float64 {
		t.Helper()
		r, err := ContrastRatio(a, b)
		if err != nil {
			t.Fatalf("ContrastRatio(%q, %q): %v", a, b, err)
		}
		return r
	}
	if got := ratio("#000000", "#ffffff"); math.Abs(got-21) > 1e-9 {
		t.Errorf("black on white = %v, want 21", got)
	}
	if got := ratio("#f4e6d6", "#f4e6d6"); math.Abs(got-1) > 1e-9 {
		t.Errorf("a colour on itself = %v, want 1", got)
	}
	if a, b := ratio("#f4e6d6", "#4a2e30"), ratio("#4a2e30", "#f4e6d6"); a != b {
		t.Errorf("the order of the arguments changed the ratio: %v and %v", a, b)
	}
	if got := ratio("#f4e6d6", "#4a2e30"); math.Abs(got-9.9361) > 1e-4 {
		t.Errorf("#f4e6d6 on #4a2e30 = %.4f, want 9.9361", got)
	}
	if _, err := ContrastRatio("#000000", "black"); !errors.Is(err, ErrNotAColour) {
		t.Errorf("a malformed colour must return ErrNotAColour; got %v", err)
	}
}

func TestTheThresholdsAreAA(t *testing.T) {
	if MinTextContrast != 4.5 {
		t.Errorf("MinTextContrast = %v, want 4.5 (WCAG 2.2 SC 1.4.3)", MinTextContrast)
	}
	if MinLargeTextContrast != 3.0 {
		t.Errorf("MinLargeTextContrast = %v, want 3.0 (WCAG 2.2 SC 1.4.3)", MinLargeTextContrast)
	}
	if MinNonTextContrast != 3.0 {
		t.Errorf("MinNonTextContrast = %v, want 3.0 (WCAG 2.2 SC 1.4.11)", MinNonTextContrast)
	}
	if !MeetsContrast(4.5, 4.5) {
		t.Error("a ratio of exactly 4.5 must meet 4.5")
	}
	if !MeetsContrast(3.0, 3.0) {
		t.Error("a ratio of exactly 3.0 must meet 3.0")
	}
	if MeetsContrast(4.4999, 4.5) {
		t.Error("4.4999 must not meet 4.5: the check never rounds")
	}
	if MeetsContrast(2.9999, 3.0) {
		t.Error("2.9999 must not meet 3.0: the check never rounds")
	}
}
