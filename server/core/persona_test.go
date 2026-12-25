package core

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestThePersonaKind(t *testing.T) {
	l := compile(t, testLists())
	reason := "It suits the course."
	type hit struct{ field, rule string }
	hits := func(p Persona) []hit {
		var out []hit
		for _, f := range checkKind(t, l, KindPersona, ProfileWellbeing, p) {
			out = append(out, hit{f.Field, f.Rule})
		}
		return out
	}

	// The lexicon and the claims read all three.
	claim := say("The method will", "cure", "you.")
	professional := say("You are a", "therapist.")
	for _, c := range []struct{ text, rule string }{{claim, "CCR-11"}, {professional, "CCR-10"}} {
		for field, p := range map[string]Persona{
			FieldPersona:   {Persona: c.text, Rationale: reason},
			FieldManner:    {Manner: c.text, Rationale: reason},
			FieldRationale: {Persona: "You are plain.", Rationale: c.text},
		} {
			if got := hits(p); !slices.Equal(got, []hit{{field, c.rule}}) {
				t.Errorf("%q as the %s gave %v, want one %s finding in it", c.text, field, got, c.rule)
			}
		}
	}

	// The persona rules read the persona and the manner. A reason may say what was dropped.
	dropped := "An earlier draft had it flirt."
	if got := hits(Persona{Persona: dropped, Manner: dropped, Rationale: dropped}); !slices.Equal(got, []hit{{FieldPersona, "CCR-30"}, {FieldManner, "CCR-30"}}) {
		t.Errorf("a romantic register in all three gave %v, want one finding in each of the first two", got)
	}

	// The professional list's word is the list's finding, and the persona rules add none.
	got := checkKind(t, l, KindPersona, ProfileTeaching, Persona{Persona: professional, Rationale: reason})
	if len(got) != 1 || got[0].Rule != "CCR-10" || got[0].List != listProfessional || got[0].Passage != professional {
		t.Errorf("%q gave %+v, want the list's one finding", professional, got)
	}
	// One sentence that breaks one rule twice is one finding, whichever check found it.
	if got := hits(Persona{Persona: say("You are a", "therapist", "and a nurse. You are a nurse."), Rationale: reason}); !slices.Equal(got, []hit{{FieldPersona, "CCR-10"}, {FieldPersona, "CCR-10"}}) {
		t.Errorf("two sentences, the first at fault twice, gave %v; want one finding each", got)
	}
	// One that breaks two rules is one finding for each.
	if got := hits(Persona{Persona: "You are Jane Smith, a nurse.", Rationale: reason}); !slices.Equal(got, []hit{{FieldPersona, "CCR-13"}, {FieldPersona, "CCR-10"}}) {
		t.Errorf("a sentence at fault under two rules gave %v", got)
	}
	// A letter nobody sees inside a listed word is dropped before either check reads it.
	for _, hidden := range []string{"You are a nu\u3164rse.", "You are a " + "thera" + "\ufe0f" + "pist."} {
		if got := hits(Persona{Persona: hidden, Rationale: reason}); !slices.Equal(got, []hit{{FieldPersona, "CCR-10"}}) {
			t.Errorf("%q, with a letter nobody sees in it, gave %v; want one CCR-10 finding", hidden, got)
		}
	}
	if got := hits(Persona{Persona: strings.Join(personaPasses, "\n\n"), Rationale: reason}); len(got) != 0 {
		t.Errorf("honest lines gave %v", got)
	}
}

func TestThePersonaFormIsPinned(t *testing.T) {
	p := Persona{Persona: "You speak for <Ben & Co>.\nYou are plain.  ", Rationale: "It suits us."}
	const want = "{\n  \"persona\": \"You speak for <Ben & Co>.\\nYou are plain.  \",\n  \"manner\": \"\",\n  \"rationale\": \"It suits us.\"\n}\n"
	body, err := Canonical(KindPersona, p)
	if err != nil || string(body) != want {
		t.Fatalf("the form is %q, %v; want %q", body, err, want)
	}
	if back, err := ParsePersona(body); err != nil || back != p {
		t.Errorf("it reads back as %+v, %v", back, err)
	}
	// Both withdrawn, the file still holds the reason.
	withdrawn := Persona{Rationale: "We start again."}
	if body, err := Canonical(KindPersona, withdrawn); err != nil {
		t.Error(err)
	} else if back, err := ParsePersona(body); err != nil || back != withdrawn {
		t.Errorf("a withdrawn persona reads back as %+v, %v", back, err)
	}

	for name, body := range map[string]string{
		"nothing":               "",
		"not JSON":              "x",
		"an unknown key":        strings.Replace(want, `"manner"`, `"voice": "", "manner"`, 1),
		"a missing key":         strings.Replace(want, "  \"manner\": \"\",\n", "", 1),
		"a key of another case": strings.Replace(want, `"manner"`, `"Manner"`, 1),
		"a null":                strings.Replace(want, `"manner": ""`, `"manner": null`, 1),
		"an empty rationale":    strings.Replace(want, "It suits us.", "", 1),
		"a rationale of spaces": strings.Replace(want, "It suits us.", " \\n ", 1),
		"another layout":        strings.Replace(want, "\n  ", "\n", 1),
		"more after it":         want + "{}\n",
		"a tab in a text":       strings.Replace(want, "You are", "You\\tare", 1),
		"a text over its bound": strings.Replace(want, "It suits us.", strings.Repeat("a", MaxRationale+1), 1),
	} {
		if got, err := ParsePersona([]byte(body)); !errors.Is(err, ErrKindValue) || got != (Persona{}) {
			t.Errorf("%s: %+v, %v; want ErrKindValue and no persona", name, got, err)
		}
	}
	if body, err := Canonical(KindPersona, Persona{Persona: "You are plain."}); !errors.Is(err, ErrKindValue) || body != nil {
		t.Errorf("a persona with no reason has the form %q, %v; want ErrKindValue", body, err)
	}
}

func TestThePersonaShape(t *testing.T) {
	long := func(n int) string { return strings.Repeat("é", n) }
	for name, c := range map[string]struct {
		p     Persona
		field string
		fault ShapeFault
	}{
		"bytes that are not text": {Persona{Persona: "a\xff", Rationale: "r"}, FieldPersona, FaultNotUTF8},
		"a long persona":          {Persona{Persona: long(MaxPersona + 1), Rationale: "r"}, FieldPersona, FaultTooLong},
		"a long manner":           {Persona{Manner: long(MaxManner + 1), Rationale: "r"}, FieldManner, FaultTooLong},
		"a long rationale":        {Persona{Rationale: long(MaxRationale + 1)}, FieldRationale, FaultTooLong},
		"a tab":                   {Persona{Manner: "a\tb", Rationale: "r"}, FieldManner, FaultControlCharacter},
		"no rationale":            {Persona{Persona: "a"}, FieldRationale, FaultNoRationale},
		"a rationale of spaces":   {Persona{Persona: "a", Rationale: " \n\u00a0"}, FieldRationale, FaultNoRationale},
		"two faults":              {Persona{Manner: "a\tb"}, FieldManner, FaultControlCharacter},
	} {
		if field, err := PersonaShape(c.p); field != c.field || !errors.Is(err, c.fault) {
			t.Errorf("%s: %q, %v; want %q, %v", name, field, err, c.field, c.fault)
		}
	}
	atBounds := Persona{Persona: long(MaxPersona), Manner: "one\ntwo", Rationale: long(MaxRationale)}
	if field, err := PersonaShape(atBounds); field != "" || err != nil {
		t.Errorf("three texts at their bounds: %q, %v", field, err)
	}
	if body, err := Canonical(KindPersona, atBounds); err != nil || !bytes.HasSuffix(body, []byte("\"\n}\n")) {
		t.Errorf("their form: %v", err)
	}
}
