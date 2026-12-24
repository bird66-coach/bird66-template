package core

import "fmt"

// The options kind: the settings an operator may switch on or off. Three more are fixed on
// in this milestone. They are rows of the table below and not values of the kind, so no file
// has a place to switch one off.

// KindOptions is an Options.
const KindOptions Kind = "options"

// The options kind's three fields.
const (
	FieldNoDecisionTurn = "no_decision_turn"
	FieldNoDormant      = "no_dormant_capability"
	FieldApprovalWords  = "approval_words"
)

// The words an option is stored as.
const (
	OptionOn       = "on"
	OptionOff      = "off"
	WordsPermitted = "permitted"
	WordsRefused   = "refused"
)

// Options is the three stored options.
type Options struct {
	NoDecisionTurn      string `json:"no_decision_turn"`
	NoDormantCapability string `json:"no_dormant_capability"`
	ApprovalWords       string `json:"approval_words"`
}

// DefaultOptions is what holds while no options file is stored.
func DefaultOptions() Options {
	return Options{NoDecisionTurn: OptionOff, NoDormantCapability: OptionOff, ApprovalWords: WordsRefused}
}

// Option is one row of the option table. Field is the stored field that sets it, and is
// empty for an option that is fixed. Words are the words it may be set to, and Default the
// one it has until then.
type Option struct {
	ID      string
	Field   string
	Words   []string
	Default string
	Reason  string

	// privacy is the sentence the privacy notice carries while the option is on, for an
	// option that touches how data is handled.
	privacy string
	of      func(*Options) *string
}

// Fixed reports whether no operator can change the option.
func (o Option) Fixed() bool { return o.Field == "" }

// Value is the option's value in o.
func (o Option) Value(in Options) string {
	if o.Fixed() {
		return o.Default
	}
	return *o.of(&in)
}

var optionTable = []Option{
	{
		ID: FieldNoDecisionTurn, Field: FieldNoDecisionTurn, Words: []string{OptionOff, OptionOn}, Default: OptionOff,
		Reason: "When this is on, the coach never asks a member to make a decision.",
		of:     func(o *Options) *string { return &o.NoDecisionTurn },
	},
	{
		ID: FieldNoDormant, Field: FieldNoDormant, Words: []string{OptionOff, OptionOn}, Default: OptionOff,
		Reason: "When this is on, a feature you switch off is taken out and not left asleep. No feature of this build can be switched off yet, so it changes nothing today.",
		of:     func(o *Options) *string { return &o.NoDormantCapability },
	},
	{
		ID: FieldApprovalWords, Field: FieldApprovalWords, Words: []string{WordsRefused, WordsPermitted}, Default: WordsRefused,
		Reason: "Some words can claim that somebody has vouched for you. They are refused in your own texts until you permit them.",
		of:     func(o *Options) *string { return &o.ApprovalWords },
	},
	{
		ID: "strict_no_emotion_inference", Default: OptionOn,
		Reason:  "Fixed on in this milestone. Nothing in this build works out what a member feels.",
		privacy: "This service does not infer a member’s emotions.",
	},
	{
		ID: "strict_immediate_waveform_deletion", Default: OptionOn,
		Reason:  "Fixed on in this milestone. Audio is held only while it is being turned into text.",
		privacy: "A member’s audio is discarded once it has been turned into text.",
	},
	{
		ID: "strict_no_voice_identity", Default: OptionOn,
		Reason:  "Fixed on in this milestone. Nothing in this build can recognise a member by voice.",
		privacy: "This service does not make or keep anything that can recognise a member by voice.",
	},
}

// OptionTable returns the option table's rows, in the order they are shown.
func OptionTable() []Option { return append([]Option(nil), optionTable...) }

// With is o with one stored option set to a word. A field no option has is ErrKindValue, and
// a word the option does not take is FaultNotAChoice.
func (o Options) With(field, word string) (Options, error) {
	for _, row := range optionTable {
		if row.Fixed() || row.Field != field {
			continue
		}
		for _, w := range row.Words {
			if w == word {
				*row.of(&o) = word
				return o, nil
			}
		}
		return Options{}, FaultNotAChoice
	}
	return Options{}, fmt.Errorf("%w: no option is set by that field", ErrKindValue)
}

// PermitsApprovalWords reports whether the operator's own copy may hold the words of the
// approval list that an operator may permit.
func (o Options) PermitsApprovalWords() bool { return o.ApprovalWords == WordsPermitted }

// PrivacyOptions is the privacy notice's generated section: a sentence for each option that
// touches how data is handled and is on, in the table's order. It is made from the options
// whenever the notice is shown, so it cannot differ from them.
func PrivacyOptions(o Options) []string { return privacySection(optionTable, o) }

func privacySection(table []Option, o Options) []string {
	var out []string
	for _, row := range table {
		if row.privacy != "" && row.Value(o) == OptionOn {
			out = append(out, row.privacy)
		}
	}
	return out
}

func optionsValue(value any) (Options, error) {
	o, ok := value.(Options)
	if !ok {
		return Options{}, fmt.Errorf("%w: %T is not the options", ErrKindValue, value)
	}
	for _, row := range optionTable {
		if row.Fixed() {
			continue
		}
		if _, err := o.With(row.Field, row.Value(o)); err != nil {
			return Options{}, fmt.Errorf("%w: %s: %w", ErrKindValue, row.Field, err)
		}
	}
	return o, nil
}

// checkOptions holds each option to its words. There is no text in it, so it returns an
// error or nothing, and never a finding.
func checkOptions(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := optionsValue(value)
	return nil, err
}

func canonicalOptions(value any) ([]byte, error) {
	o, err := optionsValue(value)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(o)
}

var optionsForm = fileForm{keys: []string{FieldNoDecisionTurn, FieldNoDormant, FieldApprovalWords}}

// ParseOptions reads a stored options file back. The three keys are there and no other: a
// file that names an option that is fixed is refused by that key.
func ParseOptions(body []byte) (Options, error) {
	var o Options
	if err := readStrict(optionsForm, body, &o); err != nil {
		return Options{}, err
	}
	if err := ownForm(KindOptions, o, body); err != nil {
		return Options{}, err
	}
	return o, nil
}

func readOptions(_ ContentPath, body []byte) (any, error) { return ParseOptions(body) }

// SnapshotOptions is the options a snapshot's files hold, or the defaults where they hold
// none.
func SnapshotOptions(files map[string][]byte) (Options, error) {
	body, ok := files[PathOptions]
	if !ok {
		return DefaultOptions(), nil
	}
	return ParseOptions(body)
}
