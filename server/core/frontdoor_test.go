package core

import (
	"slices"
	"strings"
	"testing"
)

// TestWhatIsLeftOfTheFrontDoor holds the rule that decides which sheet a member is shown.
func TestWhatIsLeftOfTheFrontDoor(t *testing.T) {
	current := StepVersions{StepDisclosure: "d1", StepTerms: "t2", StepAdultsOnly: "a1", StepSuitability: "s2"}
	all := []Step{StepDisclosure, StepTerms, StepAdultsOnly, StepSuitability}
	upTo := func(n int) StepVersions {
		v := StepVersions{}
		for _, s := range all[:n] {
			v[s] = current[s]
		}
		return v
	}
	finished := StepVersions{StepDisclosure: "d1", StepTerms: "t2", StepSuitability: "s2"}
	for _, c := range []struct {
		name             string
		recorded, passed StepVersions
		want             []Step
	}{
		{"a new member", nil, nil, all},
		{"a new member, one sheet passed", upTo(1), upTo(1), all[1:]},
		{"a new member, two sheets passed", upTo(2), upTo(2), all[2:]},
		{"a new member, three sheets passed", upTo(2), upTo(3), all[3:]},
		{"one who stopped after the first sheet", upTo(1), nil, all},
		{"one who stopped after the terms", upTo(2), nil, all},
		{"one who finished", finished, nil, nil},
		{"one who finished, the run still there", finished, upTo(4), nil},
		{"new terms alone", StepVersions{StepDisclosure: "d1", StepTerms: "t1", StepSuitability: "s2"}, nil, []Step{StepTerms}},
		{"a new statement alone", StepVersions{StepDisclosure: "d1", StepTerms: "t2", StepSuitability: "s1"}, nil, []Step{StepSuitability}},
		{"both", StepVersions{StepDisclosure: "d1", StepTerms: "t1", StepSuitability: "s1"}, nil, []Step{StepTerms, StepSuitability}},
		{"both, the terms passed", StepVersions{StepTerms: "t2", StepSuitability: "s1"}, StepVersions{StepTerms: "t2"}, []Step{StepSuitability}},
		{"a new disclosure, for one who finished", StepVersions{StepDisclosure: "d0", StepTerms: "t2", StepSuitability: "s2"}, nil, nil},
		{"terms that changed in the middle of a run", upTo(1), StepVersions{StepDisclosure: "d1", StepTerms: "t1", StepAdultsOnly: "a1"}, []Step{StepTerms, StepSuitability}},
	} {
		if got := FrontDoorLeft(c.recorded, c.passed, current); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q is left, want %q", c.name, got, c.want)
		}
		next, more := FrontDoorNext(c.recorded, c.passed, current)
		if more != (len(c.want) > 0) || more && next != c.want[0] {
			t.Errorf("%s: the next is %q, %t", c.name, next, more)
		}
	}
	if n := FrontDoorPassed(StepVersions{StepDisclosure: "d1", StepTerms: "t1"}, current); n != 1 {
		t.Errorf("a step passed at an older version counts: %d", n)
	}
	// A text that is not there has no version, and a step without one is never passed.
	if got := FrontDoorLeft(nil, StepVersions{}, StepVersions{}); len(got) != 4 {
		t.Errorf("with no versions %q is left", got)
	}

	for s, want := range map[Step]string{StepDisclosure: "disclosure", StepTerms: "terms", StepAdultsOnly: "", StepSuitability: "attestation"} {
		if got := s.Event(); got != want {
			t.Errorf("%s is recorded as %q, want %q", s, got, want)
		}
		if !IsStep(string(s)) {
			t.Errorf("%s is no step", s)
		}
	}
	if IsStep("") || IsStep("attestation") {
		t.Error("a word that is no step is taken")
	}
}

func TestATextVersion(t *testing.T) {
	// The bytes hashed are 00 00 00 00 00 00 00 01 'a' 00 00 00 00 00 00 00 02 'b' 'c'.
	const want = "3fafa1cf2f19a7c1129beb20cf0983f73a489a221fc0dd2f16d1be292d089205"
	if got := TextVersion("a", "bc"); got != want {
		t.Errorf("the version is %s, want %s", got, want)
	}
	if TextVersion("a", "bc") == TextVersion("ab", "c") || TextVersion("abc") == TextVersion("ab", "c") || TextVersion("a") == TextVersion("a", "") {
		t.Error("a character moved between two parts makes the same version")
	}
	if n := len(TextVersion()); n != 64 {
		t.Errorf("a version has %d characters", n)
	}
	if TermsVersion("p", "t") == TermsVersion("q", "t") || TermsVersion("p", "t") == TermsVersion("p", "u") {
		t.Error("the terms' version leaves out one of its two texts")
	}
	d := Disclosure()
	if d.Version() == (FixedText{Heading: d.Heading}).Version() || d.Version() == (FixedText{Body: d.Body}).Version() {
		t.Error("a fixed text's version leaves out its heading or its body")
	}
}

// TestTheFixedTexts holds the scaffold's own words byte for byte: an operator cannot change
// them, and a change here is a change to what every member was told.
func TestTheFixedTexts(t *testing.T) {
	for name, c := range map[string]struct{ got, want FixedText }{
		"the disclosure": {Disclosure(), FixedText{"You are talking with an AI",
			"This mentor is an artificial intelligence. It is not a person, and it never becomes one during a session.\n\nThe voice is synthetic. A computer makes it."}},
		"adults only": {AdultsOnly(), FixedText{"For adults only",
			"This service is for people aged 18 and over. It may not be suitable for some minors.\n\nIf you are under 18, please stop here."}},
		"the notice's section": {NoticeAddition(), FixedText{"What this service adds",
			"You talk with an AI, and its voice is synthetic. A computer makes it."}},
	} {
		if c.got != c.want {
			t.Errorf("%s is %+v, want %+v", name, c.got, c.want)
		}
	}
	for _, words := range []string{"artificial intelligence", "not a person", "voice is synthetic"} {
		if !strings.Contains(Disclosure().Body, words) {
			t.Errorf("the disclosure does not say %q", words)
		}
	}
	for _, words := range []string{"aged 18 and over", "may not be suitable for some minors"} {
		if !strings.Contains(AdultsOnly().Body, words) {
			t.Errorf("the adults-only statement does not say %q", words)
		}
	}
}
