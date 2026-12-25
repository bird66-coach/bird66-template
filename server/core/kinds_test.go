package core

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// valueFor is a value of the kind's own type that holds text. A kind registered without a
// case here fails every test that walks the registry, so a later story cannot add a kind
// and leave it unread.
func valueFor(t *testing.T, kind Kind, text string) any {
	t.Helper()
	switch kind {
	case KindScaffoldCopy:
		return map[string]string{"a.key": text}
	case KindPrompt, KindIntendedPurpose, KindMemberTerms, KindPrivacyNotice, KindSuitabilityStatement:
		return text
	case KindTranscript:
		return Transcript{Turns: []TranscriptTurn{{Speaker: SpeakerMentor, Text: text}}}
	case KindBusiness:
		return Business{Tagline: text}
	case KindBrandImage:
		// An image holds no text: the same picture whatever text is asked for.
		return BrandImage{Slot: SlotLogo, Bytes: pngOf(t, 2, 2)}
	case KindProfile:
		// Closed words and no text: the same setting whatever text is asked for.
		return ProfileSetting{Profile: ProfileWellbeing, CoursePosition: PositionHidden}
	case KindModel:
		// Two identifiers and no text.
		return DefaultModelPin()
	// The six kinds of the Markets and safety tab. The lists do not read them, so each is one
	// value whatever text is asked for: unread below holds them.
	case KindMarkets:
		return Markets{"AU", "US"}
	case KindLimits:
		return Limits{BreakPromptMinutes: 30, SpendCeilingUSD: 75}
	case KindOptions:
		return Options{NoDecisionTurn: OptionOn, NoDormantCapability: OptionOff, ApprovalWords: WordsRefused}
	case KindCrisisResources:
		return []CrisisEntry{exampleEntry("AU", "en", packAgeBands...)}
	case KindCrisisStatements:
		return statementSet("fr")
	case KindClosures:
		return []Jurisdiction{Closure("US-TX")}
	case KindKnowledgeDocument:
		return Document{Name: "Notes", Text: CleanDocument(text)}
	case KindPersona:
		return Persona{Persona: text, Rationale: "It suits the course."}
	}
	switch kind {
	case KindOIDCClients:
		// The text stands as a platform's name, on one line, as a company's does below.
		c := examplePlatform("a")
		if text = strings.TrimSpace(text); text != "" {
			c.DisplayName = text
		}
		return []OIDCClient{c}
	case KindFederation:
		return Federation{Issuer: "https://login.example", ClientID: "mentor"}
	}
	if kind == KindProcessorTerms {
		// The text stands as a company's name, on one line.
		r := completeTerms(Party{Role: RoleMailRelay, Host: "mail.example"})
		if text = strings.TrimSpace(text); text != "" {
			r.Name = text
		}
		return []ProcessorTerms{r}
	}
	t.Fatalf("the kind %q is registered and this test has no value for it: add one", kind)
	return nil
}

// unread is the kinds the lists do not read, by name: an image, closed words, numbers,
// places, and the operator's crisis additions, which are held to their form and to the
// crisis rules. A kind added later is read until it is named here.
var unread = map[Kind]bool{
	KindBrandImage: true, KindProfile: true, KindModel: true, KindMarkets: true, KindLimits: true, KindOptions: true,
	KindCrisisResources: true, KindCrisisStatements: true, KindClosures: true,
	KindFederation: true,
}

func checkKind(t *testing.T, l *CompiledLexicon, kind Kind, profile Profile, value any, opts ...CheckOption) []Finding {
	t.Helper()
	found, err := l.CheckKind(kind, profile, value, opts...)
	if err != nil {
		t.Fatalf("CheckKind(%s): %v", kind, err)
	}
	return found
}

// TestTheRuleFollowsTheKind holds the identifier a refusal names: a condition term is
// CCR-24 wherever it stands, and an outcome term is the intended-purpose statement's own
// rule there and the outcome list's everywhere else.
func TestTheRuleFollowsTheKind(t *testing.T) {
	l := compile(t, testLists())
	if len(Kinds()) < 8 {
		t.Fatalf("the registry holds %d kinds, want at least eight", len(Kinds()))
	}
	for _, e := range Kinds() {
		if e.Kind == KindProcessorTerms || e.Kind == KindOIDCClients {
			// Its texts are other companies' names, which the lists do not read: a claim that
			// every kind below is refused for passes here.
			if got := checkKind(t, l, e.Kind, ProfileWellbeing, valueFor(t, e.Kind, say("a page about", "depression", "today."))); len(got) != 0 {
				t.Errorf("%s: %v, want no finding", e.Kind, rulesOf(got))
			}
			continue
		}
		if unread[e.Kind] {
			// No text to read: its check finds nothing, whatever it is handed.
			if got := checkKind(t, l, e.Kind, ProfileWellbeing, valueFor(t, e.Kind, "")); len(got) != 0 {
				t.Errorf("%s: %v, want no finding", e.Kind, rulesOf(got))
			}
			continue
		}
		got := checkKind(t, l, e.Kind, ProfileWellbeing, valueFor(t, e.Kind, say("a page about", "depression", "today.")))
		if len(got) != 1 || got[0].Rule != "CCR-24" || got[0].List != listCondition {
			t.Errorf("%s: a condition term gave %v, want one CCR-24 finding", e.Kind, rulesOf(got))
		}

		want := "CCR-11"
		if e.Kind == KindIntendedPurpose {
			want = "CCR-09"
		}
		for name, text := range map[string]string{
			"an outcome term":    say("we", "cure", "it."),
			"an outcome promise": say("in six weeks you'll", "be free of it."),
		} {
			got := checkKind(t, l, e.Kind, ProfileWellbeing, valueFor(t, e.Kind, text))
			if len(got) != 1 || got[0].Rule != want {
				t.Errorf("%s: %s gave %v, want one %s finding", e.Kind, name, rulesOf(got), want)
			}
		}
	}

	// A kind that is not registered is refused, and so is a value of the wrong type:
	// neither is read as something else, and neither is read as empty.
	claim := say("a page about", "depression", "today.")
	if got, err := l.CheckKind("no_such_kind", ProfileWellbeing, claim); !errors.Is(err, ErrUnknownKind) || got != nil {
		t.Errorf("an unregistered kind: %v, %v; want ErrUnknownKind and no finding", got, err)
	}
	if _, err := Canonical("no_such_kind", claim); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("Canonical on an unregistered kind: %v, want ErrUnknownKind", err)
	}
	for _, e := range Kinds() {
		var wrong any = 42
		if got, err := l.CheckKind(e.Kind, ProfileWellbeing, wrong); !errors.Is(err, ErrKindValue) || got != nil {
			t.Errorf("%s with a value of the wrong type: %v, %v; want ErrKindValue and no finding", e.Kind, got, err)
		}
		if _, err := Canonical(e.Kind, wrong); !errors.Is(err, ErrKindValue) {
			t.Errorf("Canonical(%s) with a value of the wrong type: %v, want ErrKindValue", e.Kind, err)
		}
	}
	// A text where a copy table belongs is the wrong type, not a table of nothing.
	if _, err := l.CheckKind(KindScaffoldCopy, ProfileWellbeing, claim); !errors.Is(err, ErrKindValue) {
		t.Errorf("a text given as a copy table: %v, want ErrKindValue", err)
	}
	if _, err := l.CheckKind(KindPrompt, ProfileWellbeing, claim, CheckOption(9)); !errors.Is(err, ErrScope) {
		t.Errorf("an unknown check option: %v, want ErrScope", err)
	}
	var none *CompiledLexicon
	if _, err := none.CheckKind(KindPrompt, ProfileWellbeing, claim); !errors.Is(err, ErrLexicon) {
		t.Errorf("a nil lexicon: %v, want ErrLexicon", err)
	}

	// A copy table's finding names its key, and the table is read in the order of its keys.
	got := checkKind(t, l, KindScaffoldCopy, "", map[string]string{
		"b.second": say("a page about", "trauma"),
		"a.first":  say("a page about", "depression"),
		"c.clean":  "a plain label",
	})
	if len(got) != 2 || got[0].Field != "a.first" || got[1].Field != "b.second" {
		t.Errorf("a copy table's findings are %+v, want one for a.first and then one for b.second", got)
	}
}

// TestTheApprovalListScope holds where the approval lists are read. The fixed list is
// refused for every author. The operator-option list is refused in the scaffold's copy and,
// by default, in an operator's; an operator may permit it; a mentor's turn is never read
// under either. Text the setup agent writes takes both lists and the percentage, whatever
// the operator's option says, and keeps the instance's profile.
func TestTheApprovalListScope(t *testing.T) {
	l := compile(t, testLists())
	fixed := say("our method is", "clinically", "proven")
	option := say("our process is", "compliant")
	mentorTurn := func(text string) Transcript {
		return Transcript{Turns: []TranscriptTurn{{Speaker: SpeakerMentor, Text: text}}}
	}
	for _, c := range []struct {
		name    string
		kind    Kind
		profile Profile
		value   any
		opts    []CheckOption
		want    int
	}{
		{"the fixed list in the scaffold's copy", KindScaffoldCopy, ProfileWellbeing, map[string]string{"k": fixed}, nil, 1},
		{"the fixed list in an operator's copy", KindIntendedPurpose, ProfileWellbeing, fixed, nil, 1},
		{"the fixed list in an operator's copy, the option on", KindIntendedPurpose, ProfileWellbeing, fixed, []CheckOption{ApprovalWordsPermitted}, 1},
		{"the option list in the scaffold's copy", KindScaffoldCopy, ProfileWellbeing, map[string]string{"k": option}, nil, 1},
		{"the option list in the scaffold's copy, the option on", KindScaffoldCopy, ProfileWellbeing, map[string]string{"k": option}, []CheckOption{ApprovalWordsPermitted}, 1},
		{"the option list in an operator's copy, by default", KindIntendedPurpose, ProfileWellbeing, option, nil, 1},
		{"the option list in an operator's copy, the option on", KindIntendedPurpose, ProfileWellbeing, option, []CheckOption{ApprovalWordsPermitted}, 0},
		{"the option list in a mentor's turn", KindTranscript, ProfileWellbeing, mentorTurn(option), nil, 0},
		{"the fixed list in a mentor's turn", KindTranscript, ProfileWellbeing, mentorTurn(fixed), nil, 0},
		{"a percentage in an operator's copy", KindIntendedPurpose, ProfileWellbeing, say("ninety", "percent of it"), nil, 0},
		{"a percentage in agent-written text", KindIntendedPurpose, ProfileWellbeing, say("ninety", "percent of it"), []CheckOption{AsScaffold}, 1},
		{"the option list in agent-written text, the option on", KindIntendedPurpose, ProfileWellbeing, option, []CheckOption{AsScaffold, ApprovalWordsPermitted}, 1},
		{"the same, the options in the other order", KindIntendedPurpose, ProfileWellbeing, option, []CheckOption{ApprovalWordsPermitted, AsScaffold}, 1},
		{"the option list in an agent-written prompt", KindPrompt, ProfileWellbeing, option, []CheckOption{AsScaffold}, 1},
		{"a teaching word in a teaching instance's agent-written text", KindIntendedPurpose, ProfileTeaching, "the next level of the course", []CheckOption{AsScaffold}, 0},
		{"the same word in a wellbeing instance's", KindIntendedPurpose, ProfileWellbeing, say("the next", "level", "of the course"), []CheckOption{AsScaffold}, 1},
	} {
		got := checkKind(t, l, c.kind, c.profile, c.value, c.opts...)
		if len(got) != c.want {
			t.Errorf("%s: %v; want %d findings", c.name, rulesOf(got), c.want)
		}
	}
	// The same through CheckText, which takes the four scopes and no option.
	if got := read(t, l, ScopeSession, ProfileWellbeing, option); len(got) != 0 {
		t.Errorf("the session scope read an approval list: %v", rulesOf(got))
	}
	if got := read(t, l, ScopePrompt, ProfileWellbeing, option); len(got) != 0 {
		t.Errorf("the prompt scope read an approval list: %v", rulesOf(got))
	}
	if got := read(t, l, ScopeOperator, ProfileWellbeing, option); len(got) != 1 || got[0].Rule != "CCR-12" || got[0].List != listOption {
		t.Errorf("the operator scope gave %v; want the option list's CCR-12", rulesOf(got))
	}
}

// TestEveryKindHasOneCheckAndOneSerialisation holds the registry's shape and the canonical
// forms.
func TestEveryKindHasOneCheckAndOneSerialisation(t *testing.T) {
	seen := map[Kind]bool{}
	for _, e := range Kinds() {
		if e.Check == nil || e.Canonical == nil {
			t.Errorf("%s lacks its check or its serialisation", e.Kind)
		}
		if seen[e.Kind] {
			t.Errorf("%s is registered twice", e.Kind)
		}
		seen[e.Kind] = true
		if _, err := Scope(e.Scope).reading(ProfileTeaching); err != nil {
			t.Errorf("%s has the scope %d: %v", e.Kind, e.Scope, err)
		}
		if e.Rules.Outcome == "" {
			t.Errorf("%s names no rule for an outcome", e.Kind)
		}

		value := valueFor(t, e.Kind, "Ben & Co <b>write</b> here  \n\n")
		first, err := Canonical(e.Kind, value)
		if err != nil {
			t.Fatalf("Canonical(%s): %v", e.Kind, err)
		}
		second, err := Canonical(e.Kind, valueFor(t, e.Kind, "Ben & Co <b>write</b> here  \n\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, second) {
			t.Errorf("%s: two encodings of one value differ", e.Kind)
		}
		if e.Kind == KindBrandImage {
			// The one kind whose form is the stored bytes as they are: it escapes nothing
			// and ends in no newline of its own.
			if !bytes.Equal(first, value.(BrandImage).Bytes) {
				t.Errorf("%s: the canonical form is not the stored bytes", e.Kind)
			}
			continue
		}
		// A kind the lists do not read has no place for a sentence, so it is left out here.
		if !unread[e.Kind] && !bytes.Contains(first, []byte("Ben & Co <b>write</b> here")) {
			t.Errorf("%s: the canonical form escaped HTML:\n%s", e.Kind, first)
		}
		if !bytes.HasSuffix(first, []byte("\n")) || bytes.HasSuffix(first, []byte("\n\n")) {
			t.Errorf("%s: the canonical form does not end in exactly one newline: %q", e.Kind, first)
		}
	}
	// Changing the registry's copy changes nothing.
	Kinds()[0].Check = nil
	if Kinds()[0].Check == nil {
		t.Error("Kinds returned the registry itself, not a copy")
	}

	// A kind that is one text: the text, its trailing whitespace trimmed, one newline.
	for _, kind := range []Kind{KindPrompt, KindIntendedPurpose, KindMemberTerms, KindPrivacyNotice, KindSuitabilityStatement} {
		got, err := Canonical(kind, "  two lines\nof text \t\r\n\n")
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "  two lines\nof text\n" {
			t.Errorf("%s: the canonical text is %q", kind, got)
		}
	}
	// A copy table: the pack's form, keys sorted.
	got, err := Canonical(KindScaffoldCopy, map[string]string{"b.key": "B & b", "a.key": "A"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n  \"a.key\": \"A\",\n  \"b.key\": \"B & b\"\n}\n"; string(got) != want {
		t.Errorf("the canonical copy table is %q, want %q", got, want)
	}
	// A transcript: its turns, fields in declared order, and nothing of the pack's.
	got, err = Canonical(KindTranscript, Transcript{
		Turns:      []TranscriptTurn{{Speaker: SpeakerStatement, Text: "Words.", StatementID: StatementBeyondScope, Locale: "en", Revision: 1}},
		Statements: []PackStatement{{ID: StatementBeyondScope, Locale: "en", Revision: 1, Text: "Words."}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"turns\": [\n    {\n      \"speaker\": \"statement\",\n      \"text\": \"Words.\",\n      \"statement_id\": \"" + string(StatementBeyondScope) + "\",\n      \"locale\": \"en\",\n      \"revision\": 1\n    }\n  ]\n}\n"
	if string(got) != want {
		t.Errorf("the canonical transcript is\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(string(got), "Statements") {
		t.Error("the canonical transcript carries the pack's statements")
	}
}

// TestEveryIdentifierHasItsStatement holds that a refusal can always state its rule.
func TestEveryIdentifierHasItsStatement(t *testing.T) {
	rules := findingRules()
	for _, want := range []string{"CCR-03", "CCR-09", "CCR-10", "CCR-11", "CCR-12", "CCR-13", "CCR-18", "CCR-19", "CCR-20", "CCR-24", "CCR-27", "CCR-30", "CCR-31", "WCAG 2.2 SC 1.4.3", "WCAG 2.2 SC 1.4.11", "key_shape"} {
		found := false
		for _, r := range rules {
			found = found || r == want
		}
		if !found {
			t.Errorf("%s is not among the identifiers a finding can carry", want)
		}
	}
	for _, rule := range rules {
		s, ok := RuleStatement(rule)
		if !ok || strings.TrimSpace(s) == "" {
			t.Errorf("%s has no statement", rule)
			continue
		}
		if !strings.HasSuffix(s, ".") || strings.Contains(s, "\n") {
			t.Errorf("%s's statement is not plain sentences on one line: %q", rule, s)
		}
	}
	if _, ok := RuleStatement("CCR-99"); ok {
		t.Error("an identifier no finding carries has a statement: the absence above proves nothing")
	}
	// Every identifier the checks do return is one of them: read a text that trips each.
	l := compile(t, testLists())
	for _, text := range []string{
		say("ask a", "therapist"), say("we", "cure", "it"), say("about", "depression"), say("it is", "compliant"), say("results", "guaranteed"),
	} {
		for _, f := range read(t, l, ScopeScaffold, ProfileWellbeing, text) {
			if _, ok := RuleStatement(f.Rule); !ok {
				t.Errorf("%q was refused under %s, which has no statement", text, f.Rule)
			}
		}
	}
}
