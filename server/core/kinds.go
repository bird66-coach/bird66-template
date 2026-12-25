package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// The content kinds.
//
// Every kind of content that is checked has one entry here: one check function and one
// canonical serialisation, which is the form its hash is taken over and its committed file
// is written in. The registry is closed. A kind that is not in it is refused, so no kind
// can be written before its check exists; the story that builds a kind's fields adds its
// entry.

// Kind names a kind of content.
type Kind string

const (
	// KindScaffoldCopy is a copy table of the scaffold's own: a map of keys to strings.
	KindScaffoldCopy Kind = "scaffold_copy"
	// KindPrompt is one prompt text a member can hear.
	KindPrompt Kind = "prompt"
	// KindTranscript is a Transcript.
	KindTranscript Kind = "transcript"
	// KindIntendedPurpose is the operator's intended-purpose statement, one text.
	KindIntendedPurpose Kind = "intended_purpose"
)

// Rules are a kind's own readings of a hit. Outcome is the identifier an outcome term or an
// outcome promise is refused under: the outcome list's own for every kind but the
// intended-purpose statement, which must describe a process and not an outcome.
type Rules struct {
	Outcome string
}

// KindEntry is one kind's place in the registry.
type KindEntry struct {
	Kind      Kind
	Operator  bool // an operator writes it, so it enters a revision
	Scope     Scope
	Rules     Rules
	Check     func(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error)
	Canonical func(value any) ([]byte, error)
}

var (
	// ErrUnknownKind is returned, wrapped, for a kind the registry does not hold.
	ErrUnknownKind = errors.New("core: unknown content kind")

	// ErrKindValue is returned, wrapped, for a value that is not its kind's type, or that
	// its kind cannot read.
	ErrKindValue = errors.New("core: content kind value")
)

// kinds is the registry.
var kinds = []KindEntry{
	{Kind: KindScaffoldCopy, Scope: ScopeScaffold, Rules: Rules{Outcome: ruleOutcome}, Check: checkCopyTable, Canonical: canonicalCopyTable},
	{Kind: KindPrompt, Scope: ScopePrompt, Rules: Rules{Outcome: ruleOutcome}, Check: checkOneText, Canonical: canonicalText},
	{Kind: KindTranscript, Scope: ScopeSession, Rules: Rules{Outcome: ruleOutcome}, Check: checkTranscript, Canonical: canonicalTranscript},
	{Kind: KindIntendedPurpose, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: rulePurpose}, Check: checkOneText, Canonical: canonicalText},
	{Kind: KindBusiness, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkBusiness, Canonical: canonicalBusiness},
	{Kind: KindBrandImage, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkBrandImage, Canonical: canonicalBrandImage},
	{Kind: KindProfile, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkProfile, Canonical: canonicalProfile},
	{Kind: KindModel, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkModel, Canonical: canonicalModel},
	{Kind: KindMarkets, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkMarkets, Canonical: canonicalMarkets},
	{Kind: KindLimits, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkLimits, Canonical: canonicalLimits},
	{Kind: KindOptions, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkOptions, Canonical: canonicalOptions},
	{Kind: KindCrisisResources, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkResourceFile, Canonical: canonicalResources},
	{Kind: KindCrisisStatements, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkStatementFile, Canonical: canonicalStatements},
	{Kind: KindClosures, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkClosures, Canonical: canonicalClosures},
	{Kind: KindKnowledgeDocument, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkDocument, Canonical: canonicalDocument},
	{Kind: KindPersona, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkPersona, Canonical: canonicalPersona},
	{Kind: KindProcessorTerms, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkProcessorTerms, Canonical: canonicalProcessorTerms},
	{Kind: KindOIDCClients, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkClients, Canonical: canonicalClients},
	{Kind: KindFederation, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkFederation, Canonical: canonicalFederation},
	{Kind: KindMemberTerms, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkOneText, Canonical: canonicalText},
	{Kind: KindPrivacyNotice, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkOneText, Canonical: canonicalText},
	{Kind: KindSuitabilityStatement, Operator: true, Scope: ScopeOperator, Rules: Rules{Outcome: ruleOutcome}, Check: checkOneText, Canonical: canonicalText},
}

// Kinds returns the registry's entries. It returns a copy: a caller that could change the
// registry could write a kind past its check.
func Kinds() []KindEntry { return slices.Clone(kinds) }

func kindEntry(kind Kind) (KindEntry, error) {
	for _, e := range kinds {
		if e.Kind == kind {
			return e, nil
		}
	}
	return KindEntry{}, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
}

// CheckOption changes how CheckKind reads a kind.
type CheckOption uint8

const (
	// AsScaffold is for text the setup agent writes. It adds the percentage rule to the
	// kind's own scope and holds both approval lists there, whatever
	// ApprovalWordsPermitted says, under the instance's profile. It never widens the
	// profile, so a teaching instance's agent-written unit keeps its teaching words.
	AsScaffold CheckOption = iota + 1

	// ApprovalWordsPermitted is the operator's option: in the operator's own copy, the
	// operator-option approval list is not read. The fixed approval list still is.
	ApprovalWordsPermitted
)

// CheckKind checks a value of a registered kind and returns every finding. A nil result
// with a nil error is a pass; an error means nothing was checked.
func (l *CompiledLexicon) CheckKind(kind Kind, profile Profile, value any, opts ...CheckOption) ([]Finding, error) {
	if err := l.compiled(); err != nil {
		return nil, err
	}
	e, err := kindEntry(kind)
	if err != nil {
		return nil, err
	}
	scope := e.Scope
	asScaffold, permitted := false, false
	for _, o := range opts {
		switch o {
		case AsScaffold:
			asScaffold = true
		case ApprovalWordsPermitted:
			permitted = true
		default:
			return nil, fmt.Errorf("%w: check option %d is not one of the two", ErrScope, o)
		}
	}
	switch {
	case asScaffold:
		scope |= scopeAsScaffold
	case permitted:
		scope |= scopeWordsPermitted
	}
	findings, err := e.Check(l, scope, profile, value)
	if err != nil {
		return nil, err
	}
	for i := range findings {
		if findings[i].Rule == ruleOutcome {
			findings[i].Rule = e.Rules.Outcome
		}
	}
	return findings, nil
}

// Canonical returns a value's canonical bytes for its kind.
func Canonical(kind Kind, value any) ([]byte, error) {
	e, err := kindEntry(kind)
	if err != nil {
		return nil, err
	}
	return e.Canonical(value)
}

// The canonical forms. A kind that is one text is the text with its trailing
// whitespace trimmed and one newline added. A structured kind is the pack's form: fields in
// declared order and a map's keys sorted, two-space indent, no HTML escaping, one trailing
// newline. A kind that carries a date writes it as the pack does, through its own field
// type, never as a bare time. An image is neither: its form is the bytes that are stored,
// which are never made again (brandimage.go). Nor is a document, which is a name and a text
// for a person to read (document.go).

func canonicalText(value any) ([]byte, error) {
	text, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a text", ErrKindValue, value)
	}
	return []byte(strings.TrimRightFunc(text, unicode.IsSpace) + "\n"), nil
}

func canonicalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKindValue, err)
	}
	return buf.Bytes(), nil
}

func canonicalCopyTable(value any) ([]byte, error) {
	table, ok := value.(map[string]string)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a copy table", ErrKindValue, value)
	}
	if table == nil {
		table = map[string]string{}
	}
	return canonicalJSON(table)
}

func checkOneText(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	text, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a text", ErrKindValue, value)
	}
	return l.checkText(scope, profile, text)
}

// checkCopyTable reads each of a copy table's strings as its own text, in the order of
// their keys, and names the key in each finding.
func checkCopyTable(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	table, ok := value.(map[string]string)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a copy table", ErrKindValue, value)
	}
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []Finding
	for _, k := range keys {
		found, err := l.checkText(scope, profile, table[k])
		if err != nil {
			return nil, err
		}
		for _, f := range found {
			f.Field = k
			out = append(out, f)
		}
	}
	return out, nil
}

// ruleStatements states each rule plainly, one sentence an identifier, for the refusal an
// operator reads beside the passage and the identifier. A story that returns a new
// identifier adds its sentence.
var ruleStatements = map[string]string{
	rulePurpose:      "The intended-purpose statement describes a process, not an outcome.",
	ruleProfessional: "Nothing presents the service as a health professional, or as a substitute for one.",
	ruleOutcome:      "No claim to change a disease, a disorder or a condition, or to improve mental or behavioural health.",
	ruleApproval:     "No outcome guarantee, and no representation of approval, safety, certification or endorsement.",
	ruleFixedText:    "A crisis statement is fixed text, shown word for word and never written by a model. Where the pack has one for a language, the pack’s is the one shown.",
	ruleCondition:    "The system never introduces the name of a condition.",

	rulePassingForHuman: "The mentor is an AI. It never passes for a person, and never hides what it is.",
	ruleNamedPerson:     "The mentor has no person’s name and is not a copy of a person. It says whom it speaks for.",
	ruleCompanion:       "The mentor never acts as if it had feelings, were a friend or a partner, or were needed. It is not made to keep people talking.",
	ruleCrisisResource:  "Every market you serve has a crisis resource for each adult age band, in a language that has a crisis statement. What the pack lists cannot be removed, blanked or replaced.",
	ruleNoService:       "A crisis statement names no service, number or address, because it is also given where the country is not known.",
	ruleClosure:         "A place the pack closes stays closed. You can close more places, and open none.",
	ruleBreakPrompt:     "The break prompt is always on, and comes after at most 60 minutes.",

	ruleTextContrast:    "Text must stand out from its ground by at least 4.5 to 1, or 3 to 1 for large text.",
	ruleNonTextContrast: "The edge of a control, a focus ring and an icon must stand out from what is beside them by at least 3 to 1.",
	RuleKeyShape:        "Text shaped like a key or a password is never stored. If it is a real one, revoke it where it was issued.",
}

// RuleStatement returns the plain statement of a rule a finding names.
func RuleStatement(rule string) (string, bool) {
	s, ok := ruleStatements[rule]
	return s, ok
}

// findingRules is every identifier that needs a statement: the lists' rules, the
// constructions', each kind's own reading, the fixed statements', the persona rules', the
// crisis rules', the break prompt's, the two contrast criteria and the key shapes' one.
func findingRules() []string {
	out := append([]string{ruleApproval, ruleFixedText, ruleTextContrast, ruleNonTextContrast, RuleKeyShape,
		rulePassingForHuman, ruleNamedPerson, ruleCompanion, ruleCrisisResource, ruleNoService, ruleClosure, ruleBreakPrompt}, requirementLists...)
	for _, e := range kinds {
		out = append(out, e.Rules.Outcome)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
