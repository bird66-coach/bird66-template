package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTheLimits(t *testing.T) {
	if got := DefaultLimits(); got != (Limits{BreakPromptMinutes: 60, SpendCeilingUSD: 50}) {
		t.Errorf("the defaults are %+v", got)
	}
	if got, err := SnapshotLimits(nil); err != nil || got != DefaultLimits() {
		t.Errorf("with no file: %+v, %v; want the defaults", got, err)
	}
	l := compile(t, testLists())
	for _, c := range []struct {
		minutes, ceiling int
		rule             string // the finding's rule, or ""
		fault            error
	}{
		{5, 50, "", nil}, {60, 50, "", nil}, {30, 1, "", nil}, {30, 10000, "", nil},
		{4, 50, "CCR-31", nil}, {61, 50, "CCR-31", nil}, {0, 50, "CCR-31", nil}, {-5, 50, "CCR-31", nil},
		{30, 0, "", FaultOutOfRange}, {30, 10001, "", FaultOutOfRange}, {30, -1, "", FaultOutOfRange},
	} {
		v := Limits{BreakPromptMinutes: c.minutes, SpendCeilingUSD: c.ceiling}
		found, err := l.CheckKind(KindLimits, ProfileTeaching, v)
		if !errors.Is(err, c.fault) || (c.fault != nil) != errors.Is(err, ErrKindValue) {
			t.Errorf("%+v: %v, want %v", v, err, c.fault)
		}
		if c.rule == "" && len(found) != 0 || c.rule != "" && (len(found) != 1 || found[0].Rule != c.rule || found[0].Field != FieldBreakPrompt) {
			t.Errorf("%+v gave %+v, want the rule %q", v, found, c.rule)
		}
		body, err := Canonical(KindLimits, v)
		if good := c.rule == "" && c.fault == nil; good != (err == nil) {
			t.Errorf("%+v is written as %q, %v", v, body, err)
		}
	}
	golden := "{\n  \"break_prompt_minutes\": 30,\n  \"spend_ceiling_usd\": 75\n}\n"
	if got, err := ParseLimits([]byte(golden)); err != nil || got != (Limits{BreakPromptMinutes: 30, SpendCeilingUSD: 75}) {
		t.Errorf("the stored form reads as %+v, %v", got, err)
	}
	for name, c := range map[string]struct {
		body string
		want error
		says string
	}{
		"a length of 0":            {strings.Replace(golden, "30", "0", 1), FaultOutOfRange, "break_prompt_minutes"},
		"a length of 61":           {strings.Replace(golden, "30", "61", 1), FaultOutOfRange, "break_prompt_minutes"},
		"no length":                {"{\n  \"spend_ceiling_usd\": 75\n}\n", ErrFileMissingKey, `"break_prompt_minutes"`},
		"a switch for the prompt":  {strings.Replace(golden, "{\n", "{\n  \"break_prompt\": false,\n", 1), ErrFileUnknownKey, `"break_prompt"`},
		"a ceiling of 0":           {strings.Replace(golden, "75", "0", 1), FaultOutOfRange, "spend_ceiling_usd"},
		"more after it":            {golden + "{}", ErrFileTrailing, ""},
		"another layout":           {strings.ReplaceAll(golden, "  ", " "), ErrFileForm, ""},
		"a repeated key":           {strings.Replace(golden, "{\n", "{\n  \"break_prompt_minutes\": 45,\n", 1), ErrFileForm, ""},
		"another case":             {strings.Replace(golden, "break", "Break", 1), ErrFileUnknownKey, `"Break_prompt_minutes"`},
		"a length that is a text":  {strings.Replace(golden, "30", `"30"`, 1), ErrKindValue, ""},
		"a list in place of a map": {"[]\n", ErrKindValue, ""},
		"null":                     {"null\n", ErrKindValue, ""},
		"nothing":                  {"", ErrKindValue, ""},
	} {
		if _, err := ParseLimits([]byte(c.body)); !errors.Is(err, c.want) || !errors.Is(err, ErrKindValue) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %v naming %s", name, err, c.want, c.says)
		}
	}
}

func TestTheOptions(t *testing.T) {
	def := DefaultOptions()
	if def != (Options{NoDecisionTurn: "off", NoDormantCapability: "off", ApprovalWords: "refused"}) || def.PermitsApprovalWords() {
		t.Errorf("the defaults are %+v", def)
	}
	if got, err := SnapshotOptions(nil); err != nil || got != def {
		t.Errorf("with no file: %+v, %v; want the defaults", got, err)
	}
	type row struct {
		id, field, value string
		fixed            bool
	}
	want := []row{
		{"no_decision_turn", "no_decision_turn", "off", false},
		{"no_dormant_capability", "no_dormant_capability", "off", false},
		{"approval_words", "approval_words", "refused", false},
		{"strict_no_emotion_inference", "", "on", true},
		{"strict_immediate_waveform_deletion", "", "on", true},
		{"strict_no_voice_identity", "", "on", true},
	}
	var got []row
	for _, o := range OptionTable() {
		got = append(got, row{o.ID, o.Field, o.Default, o.Fixed()})
		if o.Reason == "" || o.Value(def) != o.Default {
			t.Errorf("%s has the reason %q and the value %q", o.ID, o.Reason, o.Value(def))
		}
		if !o.Fixed() && !slices.Contains(o.Words, o.Default) {
			t.Errorf("%s has a default outside its words", o.ID)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("the option table is %+v, want %+v", got, want)
	}
	// The fixed options stand under a block whose own line says that they are fixed, so a
	// reason that says it again would be shown twice.
	block := ""
	for _, item := range FloorItems() {
		if item.ID == "strict_options" {
			block = item.Reason
		}
	}
	for _, o := range OptionTable() {
		if o.Fixed() && (block == "" || strings.Contains(o.Reason, block)) {
			t.Errorf("%s says %q under a block that says %q already", o.ID, o.Reason, block)
		}
	}

	golden := "{\n  \"no_decision_turn\": \"on\",\n  \"no_dormant_capability\": \"off\",\n  \"approval_words\": \"permitted\"\n}\n"
	set, err := def.With(FieldNoDecisionTurn, OptionOn)
	if err == nil {
		set, err = set.With(FieldApprovalWords, WordsPermitted)
	}
	if err != nil || !set.PermitsApprovalWords() || def.NoDecisionTurn != OptionOff {
		t.Fatalf("setting two options gave %+v, %v and left %+v", set, err, def)
	}
	if body, err := Canonical(KindOptions, set); err != nil || string(body) != golden {
		t.Errorf("the options are written as %q, %v; want %q", body, err, golden)
	}
	if back, err := ParseOptions([]byte(golden)); err != nil || back != set {
		t.Errorf("they read back as %+v, %v", back, err)
	}
	for _, c := range []struct{ field, word string }{
		{FieldNoDecisionTurn, "yes"}, {FieldNoDecisionTurn, ""}, {FieldNoDecisionTurn, WordsPermitted}, {FieldApprovalWords, OptionOn},
	} {
		if _, err := def.With(c.field, c.word); !errors.Is(err, FaultNotAChoice) {
			t.Errorf("%s set to %q: %v, want not_a_choice", c.field, c.word, err)
		}
	}
	// A fixed option has no field, and a file that names one is refused by its key.
	for _, o := range OptionTable()[3:] {
		if _, err := def.With(o.ID, OptionOff); !errors.Is(err, ErrKindValue) {
			t.Errorf("%s can be set: %v", o.ID, err)
		}
		body := strings.Replace(golden, "{\n", "{\n  \""+o.ID+"\": \"off\",\n", 1)
		if _, err := ParseOptions([]byte(body)); !errors.Is(err, ErrFileUnknownKey) || !strings.Contains(err.Error(), `"`+o.ID+`"`) {
			t.Errorf("a file that names %s: %v, want the unknown key by its name", o.ID, err)
		}
	}
	if _, err := ParseOptions([]byte(strings.Replace(golden, `"on"`, `"maybe"`, 1))); !errors.Is(err, FaultNotAChoice) {
		t.Errorf("a file with another word: %v, want not_a_choice", err)
	}
}

func TestThePrivacyOptions(t *testing.T) {
	want := []string{
		"This service does not infer a member’s emotions.",
		"A member’s audio is discarded once it has been turned into text.",
		"This service does not make or keep anything that can recognise a member by voice.",
	}
	for _, o := range []Options{DefaultOptions(), {NoDecisionTurn: OptionOn, NoDormantCapability: OptionOn, ApprovalWords: WordsPermitted}} {
		if got := PrivacyOptions(o); !slices.Equal(got, want) {
			t.Errorf("under %+v the section is %q, want %q", o, got, want)
		}
	}
	// An option that touches how data is handled changes the section with its value.
	made := Option{ID: "made_up", Field: "made_up", Words: []string{OptionOff, OptionOn}, Default: OptionOff,
		privacy: "A sentence of a made-up option.", of: func(o *Options) *string { return &o.NoDecisionTurn }}
	table := append(OptionTable(), made)
	off, on := DefaultOptions(), DefaultOptions()
	on.NoDecisionTurn = OptionOn
	if got := privacySection(table, off); !slices.Equal(got, want) {
		t.Errorf("with the made-up option off the section is %q", got)
	}
	if got := privacySection(table, on); !slices.Equal(got, append(slices.Clone(want), made.privacy)) {
		t.Errorf("with the made-up option on the section is %q", got)
	}
}

// The tab says these to an operator, so they are held to the lists as the scaffold's copy is.
func TestTheFloorItemsAndOptionsAreScaffoldCopy(t *testing.T) {
	l := compile(t, testLists())
	texts := map[string]string{}
	for _, item := range FloorItems() {
		if item.ID == "" || !strings.HasSuffix(item.Reason, ".") || texts[item.ID] != "" {
			t.Errorf("a fixed block with no name, no reason or a name used twice: %+v", item)
		}
		if item.Rule != "" && !strings.Contains(item.Reason, item.Rule) {
			t.Errorf("%s does not say its rule: %q", item.ID, item.Reason)
		}
		texts[item.ID] = item.Reason
	}
	if len(texts) != 7 {
		t.Errorf("%d fixed blocks, want seven", len(texts))
	}
	for _, o := range OptionTable() {
		texts[o.ID] = o.Reason
		texts[o.ID+".privacy"] = o.privacy
	}
	for _, rule := range findingRules() {
		texts[rule], _ = RuleStatement(rule)
	}
	for name, text := range texts {
		for _, f := range read(t, l, ScopeScaffold, "", text) {
			if f.Rule != ruleCondition && !strings.HasPrefix(name, "CCR-1") { // CCR-10 to CCR-12 state what they refuse
				t.Errorf("%s holds %q (%s): %q", name, f.Term, f.Rule, text)
			}
		}
	}
	if len(read(t, l, ScopeScaffold, "", say("it is", "compliant"))) == 0 {
		t.Error("the control passed, so the texts above were not read")
	}
}
