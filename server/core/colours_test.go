package core

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestTheDefaultsAreTheTokens(t *testing.T) {
	tokens := cssTokens(t)
	if len(themePrimitives) != 19 || len(themeRoles) != 28 {
		t.Fatalf("%d primitives and %d roles, want 19 and 28", len(themePrimitives), len(themeRoles))
	}
	seen := map[string]bool{}
	for name, value := range themePrimitives {
		seen["--"+name] = true
		if got := tokens["--"+name]; got != value {
			t.Errorf("%s is %s here and %q in tokens.css", name, value, got)
		}
	}
	grounds := map[Ground]int{}
	for _, r := range themeRoles {
		if seen["--"+r.Name] {
			t.Errorf("%s is listed twice", r.Name)
		}
		seen["--"+r.Name] = true
		grounds[r.Ground]++
		if got := resolve(t, tokens, r.Name); got != r.Value {
			t.Errorf("%s is %s here and %s in tokens.css", r.Name, r.Value, got)
		}
	}
	if grounds[GroundLight] != 15 || grounds[GroundDark] != 7 || grounds[GroundDarkCard] != 6 {
		t.Errorf("the grounds hold %v roles, want 15, 7 and 6", grounds)
	}
	// Every colour tokens.css declares is here: a role added there and not here could never
	// be set or measured.
	for name, value := range tokens {
		colour := strings.HasPrefix(value, "#") || (strings.HasPrefix(value, "var(--") && !strings.HasPrefix(name, "--type-"))
		if colour && !seen[name] {
			t.Errorf("tokens.css declares the colour %s, which core does not hold", name)
		}
	}
	ThemeRoles()[0].Value = "changed"
	if themeRoles[0].Value == "changed" {
		t.Error("ThemeRoles returned the table itself, not a copy")
	}
}

// justUnder finds a grey whose ratio on ground falls between 4.495 and 4.5: one that a
// check which rounds to two places would pass.
func justUnder(t *testing.T) (fg, bg string, ratio float64) {
	t.Helper()
	for g := 0; g < 256; g++ {
		for f := 0; f < 256; f++ {
			fg, bg := fmt.Sprintf("#%02x%02x%02x", f, f, f), fmt.Sprintf("#%02x%02x%02x", g, g, 255-g/2)
			r, err := ContrastRatio(fg, bg)
			if err != nil {
				t.Fatal(err)
			}
			if r >= 4.495 && r < 4.5 {
				return fg, bg, r
			}
		}
	}
	t.Fatal("no pair of colours falls just under 4.5")
	return "", "", 0
}

func findingFor(found []Finding, pair string) *Finding {
	for i := range found {
		if found[i].Term == pair {
			return &found[i]
		}
	}
	return nil
}

func TestTheColourCheckReadsTheMergedSet(t *testing.T) {
	for _, empty := range []map[string]string{nil, {}} {
		if got, err := CheckColours(empty); err != nil || len(got) != 0 {
			t.Errorf("no colour set: %v, %v; want a pass", got, err)
		}
	}

	// One ground moved, and nothing else set: the text on it is the default theme's.
	got, err := CheckColours(map[string]string{"bg": "#e7decb"})
	if err != nil {
		t.Fatal(err)
	}
	f := findingFor(got, "fg-muted on bg")
	if f == nil {
		t.Fatalf("a moved ground passed under text the operator did not set: %+v", got)
	}
	if f.Field != "colours" || f.Rule != "WCAG 2.2 SC 1.4.3" {
		t.Errorf("the finding names %q and %q", f.Field, f.Rule)
	}
	ratio, err := ContrastRatio("#7d6f60", "#e7decb")
	if err != nil {
		t.Fatal(err)
	}
	cut := fmt.Sprintf("%.6f", ratio)
	cut = cut[:strings.Index(cut, ".")+3]
	if want := "fg-muted #7d6f60 on bg #e7decb: " + cut + " to 1, under 4.5 to 1"; f.Passage != want {
		t.Errorf("the passage is %q, want %q", f.Passage, want)
	}

	// A control edge is held to the other criterion and to 3.
	got, err = CheckColours(map[string]string{"border-control": "#e7decb"})
	if err != nil {
		t.Fatal(err)
	}
	if f = findingFor(got, "border-control on bg"); f == nil || f.Rule != "WCAG 2.2 SC 1.4.11" || !strings.HasSuffix(f.Passage, " to 1, under 3 to 1") {
		t.Errorf("a faint control edge gave %+v", f)
	}

	// A pair just under its minimum is refused, and shown under it.
	fg, bg, r := justUnder(t)
	got, err = CheckColours(map[string]string{"btn-primary-fg": fg, "btn-primary-bg": bg})
	if err != nil {
		t.Fatal(err)
	}
	if f = findingFor(got, "btn-primary-fg on btn-primary-bg"); f == nil {
		t.Errorf("%s on %s is %.4f to 1 and passed", fg, bg, r)
	} else if !strings.Contains(f.Passage, ": 4.49 to 1") {
		t.Errorf("%.4f to 1 is shown as %q", r, f.Passage)
	}

	// A colour the operator set is what is measured, in both places of a pair.
	got, err = CheckColours(map[string]string{"fg-1": "#fdf9f1"})
	if err != nil {
		t.Fatal(err)
	}
	if f = findingFor(got, "fg-1 on bg"); f == nil || !strings.Contains(f.Passage, ": 1.00 to 1") {
		t.Errorf("text in the ground's own colour gave %+v", f)
	}

	for name, c := range map[string]struct {
		colours map[string]string
		want    error
	}{
		"a primitive":  {map[string]string{"accent-500": "#6e4242"}, FaultUnknownRole},
		"a bad value":  {map[string]string{"bg": "white"}, FaultNotAColour},
		"a long value": {map[string]string{"bg": "#ffffff;"}, FaultNotAColour},
	} {
		if got, err := CheckColours(c.colours); !errors.Is(err, c.want) || got != nil {
			t.Errorf("%s: %v, %v; want %v", name, got, err, c.want)
		}
	}
}

func TestStoredColoursAreLowerCaseAndTheFirstFaultIsTheAnswer(t *testing.T) {
	got, err := StoredColours(map[string]string{"bg": "#FFFFFF", "fg-1": "#0a0B0c"})
	if err != nil || got["bg"] != "#ffffff" || got["fg-1"] != "#0a0b0c" || len(got) != 2 {
		t.Errorf("%v, %v", got, err)
	}
	if got, err := StoredColours(nil); err != nil || got == nil {
		t.Errorf("no colours: %v, %v; want an empty map", got, err)
	}
	for range 50 {
		// Two roles at fault: the lower name's fault is the answer, on every run.
		if _, err := StoredColours(map[string]string{"bg": "#12345", "zz": "#123456"}); err != FaultNotAColour {
			t.Fatalf("the lower name's fault is a colour: %v", err)
		}
		if _, err := StoredColours(map[string]string{"aa": "#12345", "bg": "red"}); err != FaultUnknownRole {
			t.Fatalf("a role is read before its value: %v", err)
		}
	}
}

func TestThemeCSSWritesOnlyItsOwnNames(t *testing.T) {
	for _, none := range []map[string]string{nil, {}} {
		if css, err := ThemeCSS(none); err != nil || css != "" {
			t.Errorf("no role set: %q, %v; want nothing", css, err)
		}
	}
	css, err := ThemeCSS(map[string]string{"btn-primary-hover-dark": "#dec0a2", "fg-1": "#4a2e30", "bg": "#fdf9f1"})
	if want := "html:root{--bg:#fdf9f1;--fg-1:#4a2e30;--btn-primary-hover-dark:#dec0a2;}\n"; err != nil || css != want {
		t.Errorf("%q, %v; want %q", css, err, want)
	}
	for name, c := range map[string]struct {
		colours map[string]string
		want    error
	}{
		"an unknown role":         {map[string]string{"bg": "#fdf9f1", "bg;}body{": "#fdf9f1"}, FaultUnknownRole},
		"a primitive":             {map[string]string{"accent-500": "#fdf9f1"}, FaultUnknownRole},
		"a value with more in it": {map[string]string{"bg": "#fdf9f1;}body{display:none"}, FaultNotAColour},
		"a colour's name":         {map[string]string{"bg": "red"}, FaultNotAColour},
		"no value":                {map[string]string{"bg": ""}, FaultNotAColour},
		"a value and a newline":   {map[string]string{"bg": "#fdf9f1\n"}, FaultNotAColour},
	} {
		if css, err := ThemeCSS(c.colours); !errors.Is(err, c.want) || css != "" {
			t.Errorf("%s: %q, %v; want %v and nothing written", name, css, err, c.want)
		}
	}
}
