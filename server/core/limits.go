package core

import (
	"fmt"
	"strconv"
)

// The limits kind: how long a session runs before the break prompt, and what the instance
// may spend in one UTC day. No key says whether the prompt is on: it always is.

// KindLimits is a Limits.
const KindLimits Kind = "limits"

// The limits kind's two fields.
const (
	FieldBreakPrompt  = "break_prompt_minutes"
	FieldSpendCeiling = "spend_ceiling_usd"
)

// The bounds of the two limits. The longest wait for the break prompt is the floor's own
// figure and is the default; the others are this template's.
const (
	MaxBreakPromptMinutes = 60
	MinBreakPromptMinutes = 5

	MinSpendCeilingUSD     = 1
	MaxSpendCeilingUSD     = 10000
	defaultSpendCeilingUSD = 50
)

// Limits is the two limits as they are stored: minutes, and whole US dollars a UTC day.
type Limits struct {
	BreakPromptMinutes int `json:"break_prompt_minutes"`
	SpendCeilingUSD    int `json:"spend_ceiling_usd"`
}

// DefaultLimits is what holds while no limits file is stored.
func DefaultLimits() Limits {
	return Limits{BreakPromptMinutes: MaxBreakPromptMinutes, SpendCeilingUSD: defaultSpendCeilingUSD}
}

func limitsValue(value any) (Limits, error) {
	l, ok := value.(Limits)
	if !ok {
		return Limits{}, fmt.Errorf("%w: %T is not the limits", ErrKindValue, value)
	}
	return l, nil
}

// checkLimits holds the ceiling to its bounds, as a fault of form, and the break prompt to
// its own, as a finding: a prompt that comes too late, or never, breaks a rule of the floor.
// The least length is refused under the same rule, so that one field has one answer.
func checkLimits(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	l, err := limitsValue(value)
	if err != nil {
		return nil, err
	}
	if l.SpendCeilingUSD < MinSpendCeilingUSD || l.SpendCeilingUSD > MaxSpendCeilingUSD {
		return nil, fmt.Errorf("%w: %s: %w", ErrKindValue, FieldSpendCeiling, FaultOutOfRange)
	}
	if l.BreakPromptMinutes < MinBreakPromptMinutes || l.BreakPromptMinutes > MaxBreakPromptMinutes {
		return []Finding{{
			Rule: ruleBreakPrompt, Term: "break prompt length", Field: FieldBreakPrompt,
			Passage: strconv.Itoa(l.BreakPromptMinutes), Line: 1,
		}}, nil
	}
	return nil, nil
}

func canonicalLimits(value any) ([]byte, error) {
	l, err := limitsValue(value)
	if err != nil {
		return nil, err
	}
	found, err := checkLimits(nil, 0, "", l)
	if err != nil {
		return nil, err
	}
	if len(found) > 0 {
		return nil, fmt.Errorf("%w: %s: %w", ErrKindValue, FieldBreakPrompt, FaultOutOfRange)
	}
	return canonicalJSON(l)
}

var limitsForm = fileForm{keys: []string{FieldBreakPrompt, FieldSpendCeiling}}

// ParseLimits reads a stored limits file back. Both keys are there, each within its bounds.
func ParseLimits(body []byte) (Limits, error) {
	var l Limits
	if err := readStrict(limitsForm, body, &l); err != nil {
		return Limits{}, err
	}
	if err := ownForm(KindLimits, l, body); err != nil {
		return Limits{}, err
	}
	return l, nil
}

func readLimits(_ ContentPath, body []byte) (any, error) { return ParseLimits(body) }

// SnapshotLimits is the limits a snapshot's files hold, or the defaults where they hold none.
func SnapshotLimits(files map[string][]byte) (Limits, error) {
	body, ok := files[PathLimits]
	if !ok {
		return DefaultLimits(), nil
	}
	return ParseLimits(body)
}
