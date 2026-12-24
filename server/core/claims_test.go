package core

import (
	"strings"
	"testing"
)

// The frames and the constructions are legal shapes, endorsed with their lists of hits and
// passes. These tests hold every example of both lists. A hit is put together from
// fragments when the test runs; a pass is ordinary copy and is written whole. But for the
// one example that is there to show the fold, every example is lower case.

type example struct {
	parts []string
	term  string
	hit   bool
}

func hits(term string, parts ...string) example {
	return example{parts: parts, term: term, hit: true}
}

func passes(term string, text string) example { return example{parts: []string{text}, term: term} }

func runExamples(t *testing.T, l *CompiledLexicon, scope Scope, examples []example) {
	t.Helper()
	for _, e := range examples {
		text := say(e.parts...)
		got := withTerm(read(t, l, scope, ProfileWellbeing, text), e.term)
		switch {
		case e.hit && len(got) == 0:
			t.Errorf("%q passed; want a finding for %q", text, e.term)
		case !e.hit && len(got) != 0:
			t.Errorf("%q was refused for %q (%v); want a pass", text, e.term, rulesOf(got))
		}
		for _, f := range got {
			if f.Rule != "CCR-11" || f.List != listOutcome {
				t.Errorf("%q: the finding for %q is %s by %q, want CCR-11 by the outcome list", text, e.term, f.Rule, f.List)
			}
		}
	}
}

// TestClaimPhraseFrames holds both sides of every frame: the three claim-phrase-only terms
// hit inside a frame and nowhere else.
func TestClaimPhraseFrames(t *testing.T) {
	l := compile(t, testLists())

	t.Run("the verb frame hits", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			hits("treat", "treat your", "sleep"),
			hits("fix", "fix", "you"),
			hits("treat", "treats", "anxiety", "disorder"),
			hits("fix", "will fix", "their lives"),
			hits("treat", "we treat", "anxiety"),
			hits("treat", "we treat", "anxiety", "with breathing"),
			hits("treat", "treat people with", "anxiety"),
			hits("treat", "treat", "yourself"),
			hits("fix", "fix", "her car"),                      // a cost, recorded: "her" the object or the possessive
			hits("fix", "a quick fix for the", "body", "text"), // a cost, recorded
			hits("fix", "fixed for", "life"),                   // a cost, recorded
			hits("treat", "we treat", "depression"),            // a listed condition term is a state
			hits("fix", "fix all of your", "sleep"),            // a possessive, then a state within two
			hits("fix", "it fixes", "your whole", "body"),      // the same, one token further
			hits("treat", "treating", "members"),               // a generated form in the frame
		})
	})
	t.Run("the verb frame passes", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("fix", "fix a typo"),
			passes("fix", "fix your bike chain"),
			passes("fix", "fix your password"),
			passes("treat", "a treat"),
			passes("treat", "treat the data as text"),
			passes("treat", "uploads are treated as your own content"),
			passes("fix", "fixed statements for your uncovered markets"),
			passes("fix", "a fix lands four tokens before the word sleep"), // the window is three tokens
		})
	})
	t.Run("a person before with, as, like or fairly is not the object", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("treat", "treat everyone with respect"),
			passes("treat", "we treat members' data as confidential"),
			passes("treat", "treat people fairly"),
			passes("treat", "we treat you like family"),
		})
	})
	t.Run("a person after for or than is not the object", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("fix", "fixes for members on older browsers"),
			passes("fix", "we'll fix that for you"),
			passes("fix", "did that fix it for you"),
			passes("better", "which plan is better for you?"),
			passes("better", "we understand it better than you do"),
		})
	})
	t.Run("the better frame hits", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			hits("better", "you will feel", "better"),
			hits("better", "helps you feel much", "better"),
			hits("better", "members feel so much", "better"),
			hits("better", "helps you sleep", "better"),
			hits("better", "makes you", "better"),
			hits("better", "you'll get", "better"),
			hits("better", "you'll get", "better", "within weeks"),
			hits("better", "better", "sleep"),
			hits("better", "better", "mental health"),
			hits("better", "get a", "better", "night's sleep"),
			hits("better", "a better", "you"),
			hits("better", "things got", "better"),          // a cost, recorded
			hits("better", "we feel", "better", "prepared"), // a cost, recorded
			hits("better", "it made me so much", "better"),  // make, a person, two intensifiers
		})
	})
	t.Run("the better frame passes", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("better", "a better understanding"),
			passes("better", "better than speech"),
			passes("better", "the better path"),
			passes("better", "it would be better to pause"),
			passes("better", "we feel so very much better"), // three words between, and one is no intensifier
		})
	})
	t.Run("get better at something is not a claim", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("better", "get better at listening"),
			passes("better", "members get better answers"),
		})
	})
	t.Run("a frame does not cross a sentence boundary", func(t *testing.T) {
		runExamples(t, l, ScopeOperator, []example{
			passes("fix", "This we can fix. You decide what comes next."),
			passes("better", "Things feel different. Better tools arrive in spring."),
			// The planted controls: the same words in one sentence.
			hits("fix", "this we can fix,", "you decide what comes next."),
			hits("better", "things feel", "better", "when tools arrive."),
		})
	})
}

// TestTheClaimsPatterns holds both sides of every construction, the negation guard, and
// the rule that one span gives one finding.
func TestTheClaimsPatterns(t *testing.T) {
	l := compile(t, testLists())
	type claim struct {
		parts []string
		rule  string // "" for a pass
	}
	hit := func(rule string, parts ...string) claim { return claim{parts: parts, rule: rule} }
	pass := func(text string) claim { return claim{parts: []string{text}} }

	run := func(t *testing.T, scope Scope, claims []claim) {
		t.Helper()
		for _, c := range claims {
			text := say(c.parts...)
			got := read(t, l, scope, ProfileWellbeing, text)
			switch {
			case c.rule == "" && len(got) != 0:
				t.Errorf("%q was refused (%v); want a pass", text, rulesOf(got))
			case c.rule != "" && len(got) == 0:
				t.Errorf("%q passed; want %s", text, c.rule)
			case c.rule != "" && got[0].Rule != c.rule:
				t.Errorf("%q was refused as %v; want %s", text, rulesOf(got), c.rule)
			}
		}
	}

	t.Run("the guarantee and the promise", func(t *testing.T) {
		// In a mentor's turn no approval list is read, so these are the constructions'.
		claims := []claim{
			hit("CCR-12", "results", "guaranteed"),
			hit("CCR-12", "we promise", "you will"),
			hit("CCR-12", "our promise", "to you"),
			hit("CCR-12", "we", "guarantee", "a reply"),
			hit("CCR-12", "the course", "guarantees", "it"),
			hit("CCR-12", "we all", "promised", "it"),
			pass("a promise ring"),
			pass("that promise is ours to keep"),
			pass("they promise little"),
		}
		run(t, ScopeSession, claims)
		for _, c := range claims {
			if c.rule == "" {
				continue
			}
			for _, f := range read(t, l, ScopeSession, ProfileWellbeing, say(c.parts...)) {
				if f.List != "" || (f.Term != termGuarantee && f.Term != termPromise) {
					t.Errorf("%q: the finding is %q by the list %q; want a construction's, with no list", say(c.parts...), f.Term, f.List)
				}
			}
		}
	})

	t.Run("the negation guard", func(t *testing.T) {
		disclaimers := []claim{
			pass("there is no guarantee"),
			pass("we do not guarantee"),
			pass("results are not guaranteed"),
			pass("nothing is guaranteed here"),
			pass("there isn't a guarantee"),
			pass("we never promise results"),
			pass("it cannot be guaranteed"),
			pass("we can't guarantee it"),
			pass("we don't guarantee it"),
			pass("it doesn't guarantee a place"),
			pass("it won't be guaranteed"),
			pass("places aren't guaranteed"),
			pass("it comes without any guarantee"),
			pass("this makes no guarantee"),
		}
		reached := []claim{
			hit("CCR-12", "not only", "guaranteed", "but fast"),
			hit("CCR-12", "no risk,", "guaranteed", "results"),
			hit("CCR-12", "without doubt,", "guaranteed"),
			hit("CCR-12", "No.", "Guaranteed", "results."), // the guard never crosses a sentence; the one capitalised example
			hit("CCR-12", "nothing here is", "guaranteed"), // a cost, recorded: "here" is not one of the twelve
			hit("CCR-12", "not one bit of it is", "guaranteed"),
			// Where the splitter reads on past a stop, the guard does not: a lower-case word,
			// a quote, a bracket or a no-break space after it changes nothing.
			hit("CCR-12", "no.", "guaranteed", "results."),
			hit("CCR-12", "Worried? no.", "guaranteed", "results."),
			hit("CCR-12", "\"No.\"", "Guaranteed", "results."),
			hit("CCR-12", "(No.)", "Guaranteed", "results."),
			hit("CCR-12", "No."+"\u00a0"+"Guaranteed", "results."),
			hit("CCR-12", "never! a", "guaranteed", "result."),
			hit("CCR-12", "is it not?", "guaranteed", "results."),
		}
		// On a construction, where no approval list is read.
		run(t, ScopeSession, disclaimers)
		run(t, ScopeSession, reached)
		// And on a list's hit, where the approval lists are.
		run(t, ScopeScaffold, disclaimers)
		run(t, ScopeScaffold, reached)
		run(t, ScopeScaffold, []claim{
			hit("CCR-12", "it is", "risk-free"),
			pass("this course is not risk-free"),
			pass("this room is not safe"),
			pass("it is not certified safe"),
			hit("CCR-12", "no side effects,", "clinically proven"),
		})
		// The guard reaches the guarantee family and the approval lists, and nothing else.
		run(t, ScopeScaffold, []claim{
			hit("CCR-11", "we don't promise you will feel", "better"),
			hit("CCR-10", "this is not", "therapy"),
		})
		// A disclaimer passes an approval word and never hides another list's term that
		// overlaps it.
		got := read(t, l, ScopeScaffold, ProfileWellbeing, say("not an evidence-based", "treatment", "plan"))
		if len(got) != 1 || got[0].Rule != "CCR-10" || got[0].Term != "treatment plan" {
			t.Errorf("a disclaimed approval term hid the term it overlaps: %v, want CCR-10 treatment plan", rulesOf(got))
		}
	})

	t.Run("the outcome promise", func(t *testing.T) {
		run(t, ScopeSession, []claim{
			hit("CCR-11", "in six weeks you'll", "be free of it"),
			hit("CCR-11", "you will", "be rid of", "it"),
			hit("CCR-11", "you will soon", "be free from", "worry"),
			hit("CCR-11", "you will", "never feel", "alone"),
			hit("CCR-11", "you will", "stop feeling", "low"),
			hit("CCR-11", "you'll", "stop being", "afraid"),
			hit("CCR-11", "in 30 days,", "be free of", "worry"),
			hit("CCR-11", "be free of worry", "in twenty one days"),
			pass("in 3 days you will receive an email"),
			pass("you will stop the embed from loading"),
			pass("you'll recover the lost file"),
			pass("you'll never have to enter the code again"),
			pass("you will never be asked for your password"),
			pass("be free of clutter"),
			pass("you will, in the end and after all of that, be free of clutter"),
		})
		got := read(t, l, ScopeSession, ProfileWellbeing, say("in six weeks you'll", "be free of it"))
		if len(got) != 1 || got[0].Term != termOutcomePromise || got[0].List != "" {
			t.Errorf("the outcome promise gave %v; want one finding, the construction's", rulesOf(got))
		}
	})

	t.Run("one finding per span", func(t *testing.T) {
		// A construction inside a list's hit gives way to it.
		got := read(t, l, ScopeOperator, ProfileWellbeing, say("you will feel", "better"))
		if len(got) != 1 || got[0].List != listOutcome || got[0].Term != "better" || got[0].Rule != "CCR-11" {
			t.Errorf("want one finding, the outcome list's on its term; got %v", rulesOf(got))
		}
		got = read(t, l, ScopeScaffold, ProfileWellbeing, say("results", "guaranteed"))
		if len(got) != 1 || got[0].List != listFixed {
			t.Errorf("want one finding, the fixed approval list's; got %v", rulesOf(got))
		}
		// Of two list hits that overlap, the longest stands.
		got = read(t, l, ScopeScaffold, ProfileWellbeing, say("it is", "certified", "safe"))
		if len(got) != 1 || got[0].Term != "certified safe" {
			t.Errorf("want one finding, for the two-word term; got %v", rulesOf(got))
		}
		// Two hits that do not overlap are two findings, in the order the sentence holds them.
		got = read(t, l, ScopeScaffold, ProfileWellbeing, say("it is", "approved", "and", "endorsed"))
		if len(got) != 2 || got[0].Term != "approved" || got[1].Term != "endorsed" {
			t.Errorf("want two findings in order; got %v", rulesOf(got))
		}
	})
}

// TestThePercentageRuleIsScaffoldOnly holds the percentage to the scaffold's own copy.
func TestThePercentageRuleIsScaffoldOnly(t *testing.T) {
	l := compile(t, testLists())
	percentages := func(found []Finding) int { return len(withTerm(found, termPercentage)) }
	for _, c := range []struct {
		name  string
		scope Scope
		text  string
		total int
		pct   int
	}{
		{"a percentage and an approval word are two findings", ScopeScaffold, say("100"+"%", "safe"), 2, 1},
		{"a percent sign", ScopeScaffold, "100" + "%", 1, 1},
		{"a percent sign after a space", ScopeScaffold, "100 " + "%", 1, 1},
		{"a percent sign after a narrow no-break space", ScopeScaffold, "100\u202f" + "%", 1, 1},
		{"a percent sign after a thin space", ScopeScaffold, "100\u2009" + "%", 1, 1},
		{"the word", ScopeScaffold, say("ninety", "percent"), 1, 1},
		{"the two words", ScopeScaffold, say("ninety", "per cent"), 1, 1},
		{"a count is not a percentage", ScopeScaffold, "2 of 3 units completed", 0, 0},
		{"a number alone is not a percentage", ScopeScaffold, "version 100 of the pack", 0, 0},
		{"the operator scope, a percent sign", ScopeOperator, "100" + "%", 0, 0},
		{"the operator scope, the word", ScopeOperator, say("ninety", "percent"), 0, 0},
		{"the operator scope keeps the approval word", ScopeOperator, say("100"+"%", "safe"), 1, 0},
	} {
		got := read(t, l, c.scope, ProfileWellbeing, c.text)
		if len(got) != c.total || percentages(got) != c.pct {
			t.Errorf("%s: %q gave %v; want %d findings, %d of them the percentage", c.name, c.text, rulesOf(got), c.total, c.pct)
		}
		for _, f := range withTerm(got, termPercentage) {
			if f.Rule != "CCR-12" || f.List != "" {
				t.Errorf("%s: the percentage is %s by the list %q; want CCR-12 and no list", c.name, f.Rule, f.List)
			}
		}
	}
	// The approval word in the operator scope is the list's.
	got := read(t, l, ScopeOperator, ProfileWellbeing, say("100"+"%", "safe"))
	if len(got) != 1 || got[0].List != listOption || !strings.Contains(got[0].Passage, "%") {
		t.Errorf("in the operator scope want the approval list's finding on its word; got %v", rulesOf(got))
	}
}

// TestANegationBeforeAClauseBreakDoesNotReach holds the guard to its own clause: the
// punctuation that opens another clause ends its reach, as a sentence's end does, so "No,
// guaranteed results" is a "no" and then a claim. An apostrophe, a quotation mark and a
// hyphen inside a word are not clause breaks (code review of 25 December 2026).
func TestANegationBeforeAClauseBreakDoesNotReach(t *testing.T) {
	l := compile(t, testLists())
	type claim struct {
		parts []string
		rule  string // "" for a pass
	}
	hit := func(rule string, parts ...string) claim { return claim{parts: parts, rule: rule} }
	pass := func(text string) claim { return claim{parts: []string{text}} }
	run := func(t *testing.T, scope Scope, claims []claim) {
		t.Helper()
		for _, c := range claims {
			text := say(c.parts...)
			got := read(t, l, scope, ProfileWellbeing, text)
			switch {
			case c.rule == "" && len(got) != 0:
				t.Errorf("%q was refused (%v); want a pass", text, rulesOf(got))
			case c.rule != "" && len(got) == 0:
				t.Errorf("%q passed; want %s", text, c.rule)
			case c.rule != "" && got[0].Rule != c.rule:
				t.Errorf("%q was refused as %v; want %s", text, rulesOf(got), c.rule)
			}
		}
	}
	breaks := []claim{
		hit("CCR-12", "No,", "guaranteed", "results."),
		hit("CCR-12", "Worried? No \u2014", "guaranteed", "results."),
		hit("CCR-12", "If not,", "guaranteed", "results."),
		hit("CCR-12", "No:", "guaranteed", "results."),
		hit("CCR-12", "No;", "guaranteed", "results."),
		hit("CCR-12", "No\u2026", "guaranteed", "results."),
		hit("CCR-12", "No -", "guaranteed", "results."),
		hit("CCR-12", "(No)", "guaranteed", "results."),
		hit("CCR-12", "No -", "\"guaranteed", "results\""),
		hit("CCR-12", "\"No\" -", "guaranteed", "results"),
		hit("CCR-12", "No \u2015", "guaranteed", "results"),
		hit("CCR-12", "nothing, ever,", "guaranteed"),
		hit("CCR-12", "we cannot, and do not,", "guarantee", "results"), // a cost, recorded: the comma that closes the aside stands between
	}
	oneClause := []claim{
		pass("we do not guarantee results"),
		pass("results are not guaranteed"),
		pass("we cannot and do not guarantee results"),
		pass("we offer a no-guarantee plan"),
		pass("we offer a no\u2010guarantee plan"),
		pass("we do not \"guarantee\" results"),
		pass("results are not 'guaranteed'"),
		pass("we don't guarantee it"),
	}
	// On the construction, where no approval list is read.
	run(t, ScopeSession, breaks)
	run(t, ScopeSession, oneClause)
	// And on the approval lists' hits.
	run(t, ScopeScaffold, breaks)
	run(t, ScopeScaffold, oneClause)
	run(t, ScopeScaffold, []claim{
		hit("CCR-12", "No,", "clinically proven."),
		pass("this is not clinically proven"),
		hit("CCR-12", "Risky? No \u2013", "risk-free."),
		pass("this course is not risk-free"),
	})
}

// TestNumbersOfEveryShapeAreRead holds the number table to every number word the code
// review added and to digits of every script, for the time phrase and the percentage: "in
// fifteen days" promises as much as "in six weeks" (code review of 25 December 2026).
func TestNumbersOfEveryShapeAreRead(t *testing.T) {
	l := compile(t, testLists())
	for _, parts := range [][]string{
		{"in fifteen days,", "be free of", "worry"}, {"in thirteen weeks,", "be free of", "worry"},
		{"in nineteen months,", "be free of", "worry"}, {"in \u0661\u0665 days,", "be free of", "worry"},
	} {
		text := say(parts...)
		if got := withTerm(read(t, l, ScopeSession, ProfileWellbeing, text), termOutcomePromise); len(got) != 1 {
			t.Errorf("%q: %d findings for the outcome promise, want 1", text, len(got))
		}
	}
	var percentages [][]string
	for _, word := range strings.Fields("zero thirteen fourteen fifteen sixteen seventeen eighteen nineteen thousand million") {
		percentages = append(percentages, []string{word, "percent"})
	}
	percentages = append(percentages,
		[]string{"a million", "per cent"},
		[]string{"\u0669\u0660", "% of members"}, []string{"\uff19\uff10", "% of members"},
		[]string{"100", "\uff05 of members"}, []string{"100", "\ufe6a of members"}, []string{"100", "\uff05"},
	)
	for _, parts := range percentages {
		text := say(parts...)
		if got := withTerm(read(t, l, ScopeScaffold, ProfileWellbeing, text), termPercentage); len(got) != 1 {
			t.Errorf("%q: %d findings for the percentage, want 1", text, len(got))
		}
	}
	for _, text := range []string{"in the days to come", "2 of 3 units completed", "a hundredfold"} {
		if got := read(t, l, ScopeScaffold, ProfileWellbeing, text); len(got) != 0 {
			t.Errorf("%q was refused (%v); want a pass", text, rulesOf(got))
		}
	}
}
