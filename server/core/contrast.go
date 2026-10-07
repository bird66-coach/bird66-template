package core

import (
	"errors"
	"math"
	"strconv"
)

// Colour contrast, as WCAG 2.2 defines it. The default theme's pairs are checked with these
// functions, and an operator's colours will be checked with them before they are saved.

// ErrNotAColour is returned for anything other than a #rrggbb value.
var ErrNotAColour = errors.New("core: not a #rrggbb colour")

// The minimum ratios WCAG 2.2 sets at level AA: text (SC 1.4.3), large text (SC 1.4.3), and
// control edges, focus indicators and icons (SC 1.4.11).
const (
	MinTextContrast      = 4.5
	MinLargeTextContrast = 3.0
	MinNonTextContrast   = 3.0
)

// RelativeLuminance is the relative luminance of a #rrggbb colour, from 0 for black to 1 for
// white.
func RelativeLuminance(hex string) (float64, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, ErrNotAColour
	}
	var channels [3]float64
	for i := range channels {
		v, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return 0, ErrNotAColour
		}
		c := float64(v) / 255
		if c <= 0.04045 {
			channels[i] = c / 12.92
		} else {
			channels[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2], nil
}

// ContrastRatio is the contrast ratio of two #rrggbb colours, from 1 to 21. The order of the
// arguments does not matter.
func ContrastRatio(a, b string) (float64, error) {
	la, err := RelativeLuminance(a)
	if err != nil {
		return 0, err
	}
	lb, err := RelativeLuminance(b)
	if err != nil {
		return 0, err
	}
	if lb > la {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), nil
}

// MeetsContrast reports whether a ratio reaches a minimum. It never rounds: 4.4999 does not
// meet 4.5.
func MeetsContrast(ratio, min float64) bool {
	return ratio >= min
}
