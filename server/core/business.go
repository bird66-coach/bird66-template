package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// The business kind: what an operator says their business is called, and the colours it
// wears.

// KindBusiness is a Business.
const KindBusiness Kind = "business"

// The business kind's fields, as a finding names them.
const (
	FieldName    = "name"
	FieldTagline = "tagline"
	FieldDomain  = "domain"
	FieldColours = "colours"
)

// Business is the branding values that are stored together, in one file. Colours holds the
// roles the operator has set and no other, each as #rrggbb in lower case.
type Business struct {
	Name    string            `json:"name"`
	Tagline string            `json:"tagline"`
	Domain  string            `json:"domain"`
	Colours map[string]string `json:"colours"`
}

// Empty reports whether nothing is set, so that no file is written.
func (b Business) Empty() bool {
	return b.Name == "" && b.Tagline == "" && b.Domain == "" && len(b.Colours) == 0
}

// checkBusiness reads the name, the tagline and the domain as three texts, and measures the
// colours over the default theme. The domain is read as it stands: the tokeniser splits it
// at every dot and hyphen, so its labels are words. Each finding names its field.
func checkBusiness(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	b, ok := value.(Business)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a business", ErrKindValue, value)
	}
	var out []Finding
	for _, text := range []struct{ field, value string }{
		{FieldName, b.Name}, {FieldTagline, b.Tagline}, {FieldDomain, b.Domain},
	} {
		found, err := l.checkText(scope, profile, text.value)
		if err != nil {
			return nil, err
		}
		for _, f := range found {
			f.Field = text.field
			out = append(out, f)
		}
	}
	pairs, err := CheckColours(b.Colours)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKindValue, err)
	}
	return append(out, pairs...), nil
}

func canonicalBusiness(value any) ([]byte, error) {
	b, ok := value.(Business)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a business", ErrKindValue, value)
	}
	if b.Colours == nil {
		b.Colours = map[string]string{}
	}
	return canonicalJSON(b)
}

// ParseBusiness reads a stored business file back. It takes the canonical form's fields and
// no other, and nothing after them.
func ParseBusiness(body []byte) (Business, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var b Business
	if err := dec.Decode(&b); err != nil {
		return Business{}, fmt.Errorf("%w: a business file that does not parse", ErrKindValue)
	}
	if !json.Valid(body) {
		return Business{}, fmt.Errorf("%w: a business file with more after it", ErrKindValue)
	}
	if b.Colours == nil {
		b.Colours = map[string]string{}
	}
	return b, nil
}

func readBusiness(_ ContentPath, body []byte) (any, error) { return ParseBusiness(body) }

// FieldPurpose is the intended-purpose statement's one field.
const FieldPurpose = "intended_purpose"

func readPurpose(_ ContentPath, body []byte) (any, error) { return PurposeText(string(body)), nil }

// PurposeText is the intended-purpose statement as it is stored, without the newline its
// file ends in: trailing whitespace is no part of it, so a statement of nothing else is no
// statement.
func PurposeText(text string) string { return strings.TrimRightFunc(text, unicode.IsSpace) }
