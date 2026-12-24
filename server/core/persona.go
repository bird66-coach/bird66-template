package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// The persona kind: how a mentor presents itself, how it speaks, and why the operator wrote
// it so. The three are one value and one file, since a reason stored apart from what it
// explains could part from it.

// KindPersona is a Persona.
const KindPersona Kind = "persona"

// The persona kind's three fields, as a finding names them.
const (
	FieldPersona   = "persona"
	FieldManner    = "manner"
	FieldRationale = "rationale"
)

// The bounds of the three texts, in characters. The longest three, each character of four
// bytes, fit in one request to the console.
const (
	MaxPersona   = 4000
	MaxManner    = 4000
	MaxRationale = 2000
)

// Persona is the three texts as they were typed. Persona and Manner may each be empty: that is
// how one is withdrawn. Rationale never is.
type Persona struct {
	Persona   string `json:"persona"`
	Manner    string `json:"manner"`
	Rationale string `json:"rationale"`
}

// PersonaText is one of a persona's texts with its field.
type PersonaText struct{ Field, Text string }

// Texts are the three texts in their order.
func (p Persona) Texts() []PersonaText {
	return []PersonaText{{FieldPersona, p.Persona}, {FieldManner, p.Manner}, {FieldRationale, p.Rationale}}
}

// SaysTheSame reports whether two personas present and speak alike, whatever the reasons.
func (p Persona) SaysTheSame(q Persona) bool { return p.Persona == q.Persona && p.Manner == q.Manner }

// PersonaShape holds the three texts to their form, in their order, and returns the first
// field at fault with its fault. A rationale of nothing but space is FaultNoRationale.
func PersonaShape(p Persona) (field string, err error) {
	bounds := map[string]int{FieldPersona: MaxPersona, FieldManner: MaxManner, FieldRationale: MaxRationale}
	for _, t := range p.Texts() {
		if err := textShape(t.Text, bounds[t.Field], true); err != nil {
			return t.Field, err
		}
	}
	if strings.TrimFunc(p.Rationale, unicode.IsSpace) == "" {
		return FieldRationale, FaultNoRationale
	}
	return "", nil
}

// checkPersona reads all three texts by the lexicon and the claims, and the persona and the
// manner by the persona rules too. A rationale is about how the mentor presents itself and is
// not how: it must be able to say what is avoided.
func checkPersona(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	p, ok := value.(Persona)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a persona", ErrKindValue, value)
	}
	var out []Finding
	for _, t := range p.Texts() {
		found, err := l.checkText(scope, profile, t.Text)
		if err != nil {
			return nil, err
		}
		for _, f := range found {
			f.Field = t.Field
			out = append(out, f)
		}
	}
	for _, t := range p.Texts() {
		if t.Field != FieldRationale {
			out = append(out, personaFindings(t.Field, t.Text)...)
		}
	}
	return onePerRule(out), nil
}

// onePerRule keeps the first finding of each rule in each passage of each field: a sentence
// that breaks one rule twice is refused once.
func onePerRule(found []Finding) []Finding {
	var out []Finding
	for _, f := range found {
		if !slices.ContainsFunc(out, func(g Finding) bool { return g.Field == f.Field && g.Passage == f.Passage && g.Rule == f.Rule }) {
			out = append(out, f)
		}
	}
	return out
}

func canonicalPersona(value any) ([]byte, error) {
	p, ok := value.(Persona)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a persona", ErrKindValue, value)
	}
	if _, err := PersonaShape(p); err != nil {
		return nil, fmt.Errorf("%w: a persona that may not be stored", ErrKindValue)
	}
	return canonicalJSON(p)
}

// ParsePersona reads a stored persona file back. It takes the canonical bytes of a persona
// that may be stored and nothing else.
func ParsePersona(body []byte) (Persona, error) {
	refused := fmt.Errorf("%w: a persona file that does not read", ErrKindValue)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var p Persona
	if err := dec.Decode(&p); err != nil {
		return Persona{}, refused
	}
	again, err := canonicalPersona(p)
	if err != nil || !bytes.Equal(again, body) {
		return Persona{}, refused // a missing key, another order and what follows the value fall here
	}
	return p, nil
}

func readPersona(_ ContentPath, body []byte) (any, error) { return ParsePersona(body) }
