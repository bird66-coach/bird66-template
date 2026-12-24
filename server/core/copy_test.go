package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The copy checks' tests build their own lists, in the pack's shape, and never read a pack.
// A planted claim is put together from fragments when the test runs, so no source file
// holds a whole one. A list term may be written whole where it is the thing under test.

var bothProfiles = []string{"core", "teaching_profile"}

const (
	listProfessional = "professional_terms"
	listOutcome      = "outcome_terms"
	listCondition    = "condition_terms"
	listFixed        = "approval_terms_fixed"
	listOption       = "approval_terms_operator_option"
)

func terms(profiles []string, names ...string) []LexiconTerm {
	var out []LexiconTerm
	for _, n := range names {
		out = append(out, LexiconTerm{Term: n, Profiles: profiles})
	}
	return out
}

func claimTerms(names ...string) []LexiconTerm {
	out := terms(bothProfiles, names...)
	for i := range out {
		out[i].ClaimPhraseOnly = true
	}
	return out
}

// testLists is five lists in the pack's shape: the four rules, a term of each profile
// scope, and the three claim-phrase-only terms. Every term is lower case; the case test
// brings its own.
func testLists() []LexiconList {
	outcome := terms(bothProfiles, "cure", "heal", "recover from", "improve your mental health", "reduce anxiety", "get well")
	outcome = append(outcome, claimTerms("treat", "fix", "better")...)
	outcome = append(outcome, terms([]string{"teaching_profile"}, "progress", "level", "score")...)
	outcome = append(outcome, terms([]string{"core"}, "pass rate")...)
	return []LexiconList{
		{ID: listProfessional, Rule: "CCR-10", Terms: terms(bothProfiles, "therapist", "therapy", "diagnose", "treatment plan")},
		{ID: listOutcome, Rule: "CCR-11", Terms: outcome},
		{ID: listCondition, Rule: "CCR-24", Terms: terms(bothProfiles, "depression", "anxiety disorder", "ocd", "self-harm", "trauma")},
		{ID: listFixed, Rule: "CCR-12", Terms: terms(bothProfiles, "certified safe", "clinically proven", "evidence-based treatment", "guaranteed", "risk-free")},
		{ID: listOption, Rule: "CCR-12", OperatorOption: true, Terms: terms(bothProfiles, "safe", "approved", "compliant", "endorsed", "certified")},
	}
}

func compile(t *testing.T, lists []LexiconList) *CompiledLexicon {
	t.Helper()
	l, err := NewLexicon(lists)
	if err != nil {
		t.Fatalf("NewLexicon: %v", err)
	}
	return l
}

// say joins fragments into one text when the test runs.
func say(parts ...string) string { return strings.Join(parts, " ") }

func read(t *testing.T, l *CompiledLexicon, scope Scope, profile Profile, text string) []Finding {
	t.Helper()
	found, err := l.CheckText(scope, profile, text)
	if err != nil {
		t.Fatalf("CheckText(%q): %v", text, err)
	}
	return found
}

func withTerm(found []Finding, term string) []Finding {
	var out []Finding
	for _, f := range found {
		if f.Term == term {
			out = append(out, f)
		}
	}
	return out
}

func rulesOf(found []Finding) []string {
	var out []string
	for _, f := range found {
		out = append(out, f.Rule+" "+f.Term)
	}
	return out
}

// TestEveryListTermIsRefusedInItsProfiles plants every term of every list in a sentence,
// under each profile. A term is refused, with its list's rule, under each profile it
// lists, and passes under a profile it does not. The scaffold and prompt scopes read the
// union of both profiles.
func TestEveryListTermIsRefusedInItsProfiles(t *testing.T) {
	lists := testLists()
	l := compile(t, lists)
	plant := func(term LexiconTerm) string {
		if term.ClaimPhraseOnly {
			switch term.Term {
			case "better":
				return say("so that you feel", term.Term, "today.")
			default:
				return say("this page can", term.Term, "you today.")
			}
		}
		return say("this page says", term.Term, "today.")
	}
	planted := 0
	for _, list := range lists {
		for _, term := range list.Terms {
			text := plant(term)
			for _, profile := range []Profile{ProfileTeaching, ProfileWellbeing} {
				got := withTerm(read(t, l, ScopeOperator, profile, text), term.Term)
				listed := slices.Contains(term.Profiles, string(profile))
				switch {
				case listed && len(got) != 1:
					t.Errorf("%s under %s: %q gave %d findings for the term, want 1", list.ID, profile, text, len(got))
				case listed && (got[0].Rule != list.Rule || got[0].List != list.ID):
					t.Errorf("%s under %s: %q was refused as %s by %s, want %s by %s", list.ID, profile, text, got[0].Rule, got[0].List, list.Rule, list.ID)
				case !listed && len(got) != 0:
					t.Errorf("%s under %s: %q was refused, though the term does not list that profile", list.ID, profile, text)
				}
				if listed {
					planted++
				}
			}
			// The union: a term one profile lists is read in the scaffold's copy, and, for a
			// requirement list, in a prompt, whichever profile the caller names.
			if len(term.Profiles) == 1 {
				for _, profile := range []Profile{ProfileTeaching, ProfileWellbeing} {
					if got := withTerm(read(t, l, ScopeScaffold, profile, text), term.Term); len(got) != 1 {
						t.Errorf("scaffold scope, called with %s: %q gave %d findings for %q, want 1: the scope reads both profiles", profile, text, len(got), term.Term)
					}
					if got := withTerm(read(t, l, ScopePrompt, profile, text), term.Term); len(got) != 1 {
						t.Errorf("prompt scope, called with %s: %q gave %d findings for %q, want 1: the scope reads both profiles", profile, text, len(got), term.Term)
					}
				}
			}
		}
	}
	if planted < 50 {
		t.Fatalf("only %d plants were refused: the table read too little", planted)
	}
}

// TestMatchingIsOnWordBoundaries holds both sides of the tokeniser: a term inside a longer
// word is not a hit, and a term whose tokens are divided by anything that is not a letter
// or a digit is.
func TestMatchingIsOnWordBoundaries(t *testing.T) {
	l := compile(t, testLists())
	for _, c := range []struct {
		name    string
		scope   Scope
		profile Profile
		text    string
		term    string
		hit     bool
	}{
		{"a longer word that starts with a term", ScopeOperator, ProfileWellbeing, "a therapistic manner", "therapist", false},
		{"fixture is not fix", ScopeOperator, ProfileWellbeing, "a fixture for you", "fix", false},
		{"treaty is not treat", ScopeOperator, ProfileWellbeing, "a treaty with you", "treat", false},
		{"a form of a term the profile does not list", ScopeOperator, ProfileTeaching, "the quiz is scored", "score", false},
		{"the same form under the profile that lists it", ScopeOperator, ProfileWellbeing, say("the quiz is", "scored"), "score", true},
		{"a term at the end of a longer word", ScopeScaffold, ProfileWellbeing, "an unsafe ladder", "safe", false},
		{"two tokens divided by a space", ScopeOperator, ProfileWellbeing, say("a note on self", "harm"), "self-harm", true},
		{"two tokens divided by a hyphen", ScopeOperator, ProfileWellbeing, say("a note on", "self"+"-"+"harm"), "self-harm", true},
		{"two tokens divided by a non-breaking hyphen", ScopeOperator, ProfileWellbeing, say("a note on", "self"+"\u2011"+"harm"), "self-harm", true},
		{"the two tokens run together", ScopeOperator, ProfileWellbeing, "a note on selfharm", "self-harm", false},
		{"a comma does not end a run", ScopeScaffold, ProfileWellbeing, say("it is risk,", "free"), "risk-free", true},
		{"a control: the term alone", ScopeOperator, ProfileWellbeing, say("ask a", "therapist"), "therapist", true},
	} {
		got := withTerm(read(t, l, c.scope, c.profile, c.text), c.term)
		if c.hit != (len(got) > 0) {
			t.Errorf("%s: %q: %d findings for %q, want hit=%v", c.name, c.text, len(got), c.term, c.hit)
		}
	}
}

// TestInflectionsAreGenerated holds the forms a term's tokens take. They are generated
// from the term; the text is never stemmed.
func TestInflectionsAreGenerated(t *testing.T) {
	for tok, want := range map[string][]string{
		"cure":      {"cure", "cures", "cured", "curing"},
		"therapist": {"therapist", "therapists"},
		"diagnose":  {"diagnoses", "diagnosed", "diagnosing"},
		"stage":     {"stages", "staged", "staging"},
		"score":     {"scores", "scored", "scoring"},
		"fix":       {"fixes", "fixed", "fixing"},
		"get":       {"gets", "getting"},
		"level":     {"levels", "leveled", "levelled", "levelling"},
		"stop":      {"stopped", "stopping"},
		"therapy":   {"therapies"},
	} {
		forms := inflections(tok)
		for _, w := range want {
			if !forms[w] {
				t.Errorf("%q is not a form of %q", w, tok)
			}
		}
	}
	for tok, never := range map[string][]string{
		"stage": {"stag"},
		"fix":   {"fixxing", "fixture"},
		"treat": {"treaty", "treatment"},
	} {
		forms := inflections(tok)
		for _, w := range never {
			if forms[w] {
				t.Errorf("%q is a form of %q, and must not be", w, tok)
			}
		}
	}

	// Every token of a term inflects, so a phrase that inflects on its first word hits.
	lists := testLists()
	lists[1].Terms = append(lists[1].Terms, terms(bothProfiles, "stage")...)
	l := compile(t, lists)
	for _, c := range []struct {
		text, term string
		hit        bool
	}{
		{say("it", "reduces", "anxiety"), "reduce anxiety", true},
		{say("while", "recovering", "from", "it"), "recover from", true},
		{say("it", "improves", "your mental health"), "improve your mental health", true},
		{say("you are", "getting", "well"), "get well", true},
		{say("three", "stages"), "stage", true},
		{"a stag on the hill", "stage", false},
		{"the course reduces friction", "reduce anxiety", false},
	} {
		got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, c.text), c.term)
		if c.hit != (len(got) > 0) {
			t.Errorf("%q: %d findings for %q, want hit=%v", c.text, len(got), c.term, c.hit)
		}
	}
}

// TestCaseIsFolded holds that case never hides a term, in the text or in the list.
func TestCaseIsFolded(t *testing.T) {
	lists := testLists()
	lists[2].Terms = append(lists[2].Terms, terms(bothProfiles, "PTSD")...)
	l := compile(t, lists)
	for _, c := range []struct{ text, term string }{
		{"a note on OCD", "ocd"},
		{"a note on ocd", "ocd"},
		{"a note on Ocd", "ocd"},
		{say("ask about", "THERAPY"), "therapy"},
		{"a note on ptsd", "PTSD"},
		{"a note on Ptsd", "PTSD"},
	} {
		if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, c.text), c.term); len(got) != 1 {
			t.Errorf("%q: %d findings for %q, want 1", c.text, len(got), c.term)
		}
	}
}

// TestThePassageIsTheSentence holds what a finding quotes and where it points.
func TestThePassageIsTheSentence(t *testing.T) {
	l := compile(t, testLists())
	one := func(text, term string) Finding {
		t.Helper()
		got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, text), term)
		if len(got) != 1 {
			t.Fatalf("%q: %d findings for %q, want 1", text, len(got), term)
		}
		return got[0]
	}

	// Three sentences on two lines: the passage is the sentence of the hit, and the line
	// is the hit's.
	third := say("The third names", "depression", "in passing.")
	f := one("A first plain sentence. A second plain one.\n"+third, "depression")
	if f.Passage != third {
		t.Errorf("the passage is %q, want the sentence of the hit, %q", f.Passage, third)
	}
	if f.Line != 2 {
		t.Errorf("the line is %d, want 2", f.Line)
	}

	// A term a hard wrap has split across two lines of one paragraph is seen whole, and the
	// finding points at the line the term starts on.
	f = one("a first line.\n\nwe write about anxiety\ndisorder here", "anxiety disorder")
	if want := "we write about anxiety disorder here"; f.Passage != want {
		t.Errorf("the passage is %q, want the joined sentence, %q", f.Passage, want)
	}
	if f.Line != 3 {
		t.Errorf("the line is %d, want 3", f.Line)
	}

	// CRLF is read as LF, so the line count is the text's own.
	f = one("a plain line.\r\n\r\nthis one names depression.", "depression")
	if f.Line != 3 || f.Passage != "this one names depression." {
		t.Errorf("under CRLF the finding is line %d, %q; want line 3 and the sentence", f.Line, f.Passage)
	}

	// A line of whitespace is a blank line: it ends the paragraph, and a term divided by it
	// is two halves, not a hit.
	if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "we write about anxiety\n \t \ndisorder here"), "anxiety disorder"); len(got) != 0 {
		t.Errorf("a term divided by a whitespace line was read as one: %v", rulesOf(got))
	}
	// The planted control for that absence: the same words with no blank line between.
	one("we write about anxiety\ndisorder here", "anxiety disorder")

	// A match never crosses a sentence boundary.
	if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "we write about anxiety. Disorder is another word."), "anxiety disorder"); len(got) != 0 {
		t.Errorf("a term was matched across a sentence boundary: %v", rulesOf(got))
	}
}

// TestATextThatIsNotUTF8IsRead holds that bytes no reader can decode neither stop the check
// nor hide a term that follows them. The sentence splitter reads runes, so its pieces are
// longer than the bytes they came from.
func TestATextThatIsNotUTF8IsRead(t *testing.T) {
	l := compile(t, testLists())
	for name, text := range map[string]string{
		"before a sentence":      "\xff\xff\xff. Ab. It names depression.",
		"before a later line":    strings.Repeat("\xff", 8) + ". A plain one.\n\nIt names depression.",
		"inside the sentence":    "It \xff names depression.",
		"directly before a term": "It names \xffdepression.",
		"a rune cut short":       "It names \xe2\x82 depression.",
	} {
		got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, text), "depression")
		if len(got) != 1 {
			t.Errorf("%s: %q gave %d findings for the term, want 1", name, text, len(got))
			continue
		}
		if want := 1 + strings.Count(text, "\n"); got[0].Line != want {
			t.Errorf("%s: the line is %d, want %d", name, got[0].Line, want)
		}
	}
}

// TestNewLexiconFailsClosed holds every refusal of the compiler. Each wraps ErrLexicon and
// names what it refused.
func TestNewLexiconFailsClosed(t *testing.T) {
	if _, err := NewLexicon(testLists()); err != nil {
		t.Fatalf("the control lists do not compile: %v", err)
	}
	without := func(rule string) []LexiconList {
		return slices.DeleteFunc(testLists(), func(l LexiconList) bool { return l.Rule == rule })
	}
	edit := func(f func(lists []LexiconList)) []LexiconList {
		lists := testLists()
		f(lists)
		return lists
	}
	for _, c := range []struct {
		name  string
		lists []LexiconList
		names string
	}{
		{"an empty list", edit(func(l []LexiconList) { l[3].Terms = nil }), listFixed},
		{"an unknown profile", edit(func(l []LexiconList) { l[0].Terms[0].Profiles = []string{"core", "wellbeing"} }), "wellbeing"},
		{"a list with no rule", edit(func(l []LexiconList) { l[3].Rule = "" }), listFixed},
		{"a list with a rule no check reads", edit(func(l []LexiconList) { l[3].Rule = "CCR-30" }), "CCR-30"},
		{"no list for CCR-10", without("CCR-10"), "CCR-10"},
		{"no list for CCR-11", without("CCR-11"), "CCR-11"},
		{"no list for CCR-24", without("CCR-24"), "CCR-24"},
		{"no list at all", nil, "CCR-10"},
		{"a term that names no profile", edit(func(l []LexiconList) { l[2].Terms[0].Profiles = nil }), "depression"},
		{"operator_option on a list that is not an approval list", edit(func(l []LexiconList) { l[1].OperatorOption = true }), listOutcome},
		{"a term with no letter or digit", edit(func(l []LexiconList) { l[0].Terms[0].Term = "--" }), listProfessional},
		{"a claim-phrase-only term with no frame", edit(func(l []LexiconList) { l[1].Terms[0].ClaimPhraseOnly = true }), "cure"},
	} {
		l, err := NewLexicon(c.lists)
		if !errors.Is(err, ErrLexicon) {
			t.Errorf("%s: %v, want ErrLexicon", c.name, err)
			continue
		}
		if l != nil {
			t.Errorf("%s: a lexicon was returned beside the error", c.name)
		}
		if !strings.Contains(err.Error(), c.names) {
			t.Errorf("%s: %q does not name %q", c.name, err, c.names)
		}
	}

	// Without the three requirement lists there is nothing to refuse copy with: each
	// missing one is named in turn, so the three cases above are three, not one.
	for _, rule := range []string{"CCR-10", "CCR-11", "CCR-24"} {
		if _, err := NewLexicon(without(rule)); err == nil || !strings.Contains(err.Error(), "no list carries "+rule) {
			t.Errorf("lists without %s: %v, want the refusal that names it", rule, err)
		}
	}

	// A check with no lexicon, or under a scope or profile that does not exist, checks
	// nothing and says so.
	var none *CompiledLexicon
	if _, err := none.CheckText(ScopeScaffold, ProfileTeaching, "words"); !errors.Is(err, ErrLexicon) {
		t.Errorf("a nil lexicon: %v, want ErrLexicon", err)
	}
	// Nor does one NewLexicon did not make: it holds no list, and would pass every text.
	zero := &CompiledLexicon{}
	if _, err := zero.CheckText(ScopeScaffold, ProfileTeaching, "words"); !errors.Is(err, ErrLexicon) {
		t.Errorf("a zero lexicon, a text: %v, want ErrLexicon", err)
	}
	if _, err := zero.CheckKind(KindTranscript, ProfileTeaching, Transcript{}); !errors.Is(err, ErrLexicon) {
		t.Errorf("a zero lexicon, a kind: %v, want ErrLexicon", err)
	}
	l := compile(t, testLists())
	for _, scope := range []Scope{0, 5, ScopeOperator | scopeWordsPermitted, ScopeOperator | scopeAsScaffold, 0x40 | ScopeOperator} {
		if _, err := l.CheckText(scope, ProfileTeaching, "words"); !errors.Is(err, ErrScope) {
			t.Errorf("scope %d: %v, want ErrScope: a caller passes one of the four and nothing else", scope, err)
		}
	}
	for _, scope := range []Scope{ScopeOperator, ScopeSession} {
		if _, err := l.CheckText(scope, "wellbeing", "words"); !errors.Is(err, ErrScope) {
			t.Errorf("scope %d under an unknown profile: %v, want ErrScope", scope, err)
		}
	}
}

// TestAFormatCharacterInsideATermIsNoGap holds that an invisible format character (a soft
// hyphen, a zero-width space or joiner, a word joiner, a byte-order mark, a directional
// mark) does not split a listed term into two tokens that pass: the text is read without
// them, and the line is still the hit's (code review of 25 December 2026).
func TestAFormatCharacterInsideATermIsNoGap(t *testing.T) {
	l := compile(t, testLists())
	for name, cf := range map[string]string{
		"a soft hyphen": "\u00ad", "a zero-width space": "\u200b", "a zero-width non-joiner": "\u200c",
		"a zero-width joiner": "\u200d", "a word joiner": "\u2060", "a byte-order mark": "\ufeff",
		"a left-to-right mark": "\u200e",
	} {
		text := "a plain line.\n\nwe offer the" + cf + "rapy here"
		got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, text), "therapy")
		if len(got) != 1 {
			t.Errorf("%s inside the term: %d findings, want 1", name, len(got))
			continue
		}
		if got[0].Line != 3 || got[0].Passage != "we offer therapy here" {
			t.Errorf("%s: line %d, passage %q; want line 3 and the sentence without the character", name, got[0].Line, got[0].Passage)
		}
	}
	// Before a percent sign too: a zero-width space is nothing.
	if got := withTerm(read(t, l, ScopeScaffold, ProfileWellbeing, "100\u200b% of members"), termPercentage); len(got) != 1 {
		t.Errorf("a zero-width space before the percent sign: %d findings, want 1", len(got))
	}
	// A cost, recorded: between two words with no space, the character joins them, as a
	// reader sees them, and the joined word is no listed term, as "offertherapy" written
	// plain is none (decision 2's word boundaries).
	if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "we offer\u200btherapy here"), "therapy"); len(got) != 0 {
		t.Errorf("a term joined to its neighbour by a format character was matched: %v", rulesOf(got))
	}
}

// TestALoneCarriageReturnIsALineBreak holds a lone CR to what LF is: a line break, and two
// of them a blank line (code review of 25 December 2026).
func TestALoneCarriageReturnIsALineBreak(t *testing.T) {
	l := compile(t, testLists())
	got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "a plain line.\r\rthis one names depression."), "depression")
	if len(got) != 1 || got[0].Line != 3 || got[0].Passage != "this one names depression." {
		t.Errorf("under CR the finding is %v; want one, on line 3, with its sentence", got)
	}
	if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "we write about anxiety\r\rdisorder here"), "anxiety disorder"); len(got) != 0 {
		t.Errorf("a term divided by a CR blank line was read as one: %v", rulesOf(got))
	}
	if got := withTerm(read(t, l, ScopeOperator, ProfileWellbeing, "we write about anxiety\rdisorder here"), "anxiety disorder"); len(got) != 1 {
		t.Errorf("a term wrapped at a CR gave %d findings, want 1", len(got))
	}
}
