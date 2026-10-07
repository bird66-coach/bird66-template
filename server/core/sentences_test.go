package core

import (
	"reflect"
	"strings"
	"testing"
)

func TestSentencesSplitsOnBoundaries(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"   ", nil},
		{"One sentence.", []string{"One sentence."}},
		{"No terminator at all", []string{"No terminator at all"}},
		{
			"That sounds hard. What would you want instead? Take your time.",
			[]string{"That sounds hard.", "What would you want instead?", "Take your time."},
		},
		// A run of terminators ends one sentence, not three.
		{"Really?! Yes...  Good.", []string{"Really?!", "Yes...", "Good."}},
		// A lower-case word after a full stop continues the sentence rather than
		// starting one, so the synthesiser is never handed a fragment.
		{"Wait. it continues here.", []string{"Wait. it continues here."}},
		// A terminator with text hard against it is not a boundary, so decimals and
		// abbreviations survive intact.
		{"It went up 3.5 percent.", []string{"It went up 3.5 percent."}},
		{"Bring a coat, e.g. the blue one.", []string{"Bring a coat, e.g. the blue one."}},
		// Newlines are whitespace, so they close a sentence like a space does.
		{"First.\nSecond.", []string{"First.", "Second."}},
	}
	for _, c := range cases {
		if got := Sentences(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Sentences(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

// TestSentencesLoseNoWords is the property that matters: the reply is spoken in pieces,
// and the member must hear all of it. Any split that dropped a word would be a coach
// turn that silently differs from what the model said.
func TestSentencesLoseNoWords(t *testing.T) {
	for _, in := range []string{
		"That sounds hard. What would you want instead? Take your time.",
		"Really?! Yes... Good.",
		"It went up 3.5 percent, e.g. last week. Fine.",
		"No terminator at all",
		"Trailing whitespace.   ",
	} {
		joined := ""
		for i, s := range Sentences(in) {
			if i > 0 {
				joined += " "
			}
			joined += s
		}
		if squash(joined) != squash(in) {
			t.Errorf("splitting changed the words:\n in  %q\n out %q", in, joined)
		}
	}
}

// squash collapses whitespace so the comparison is about words, not spacing.
func squash(s string) string {
	out, space := "", false
	for _, r := range s {
		if isSpace(r) {
			space = true
			continue
		}
		if space && out != "" {
			out += " "
		}
		space = false
		out += string(r)
	}
	return out
}

// TestSentencesKeepAPunctuatedBeat is story 2.7's TK-D2, written to what the splitter
// does rather than to what a beat would like: a single-word sentence with its own full
// stop before a capital is its own unit (its own utterance through the synthesiser); a
// doubled adverb inside a sentence is never its own unit; and a beat before a lower-case
// continuation is joined by the splitter's continuation rule — documented, not changed.
// And the ceiling: a beat that is the sentence that would pass the ceiling is dropped
// whole, never cut.
func TestSentencesKeepAPunctuatedBeat(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"Turmoil. That is what it felt like.", []string{"Turmoil.", "That is what it felt like."}},
		{"Beauty. Well done. Well done.", []string{"Beauty.", "Well done.", "Well done."}},
		{"It's normal. It's normal. And this is why it's great that you came.", []string{"It's normal.", "It's normal.", "And this is why it's great that you came."}},
		{"gradually, gradually, and then all at once.", []string{"gradually, gradually, and then all at once."}},
		// The continuation rule: a lower-case word after a full stop continues the sentence.
		{"Right. that's the thing, isn't it?", []string{"Right. that's the thing, isn't it?"}},
	} {
		got := Sentences(tc.in)
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("Sentences(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// Eighty words that fit exactly, then a beat as the sentence that would pass eighty:
	// the beat is dropped whole, the words before it untouched. A beat and seventy-nine
	// words is eighty, and fits.
	eighty := strings.TrimSpace(strings.Repeat("word ", 80)) + "."
	if kept := Truncate([]string{eighty, "Beauty."}, ReplyCeilingWords); len(kept) != 1 || kept[0] != eighty {
		t.Errorf("a beat past the ceiling was not dropped whole: %d kept", len(kept))
	}
	seventyNine := strings.TrimSpace(strings.Repeat("word ", 79)) + "."
	if kept := Truncate([]string{"Beauty.", seventyNine}, ReplyCeilingWords); len(kept) != 2 {
		t.Errorf("a beat and seventy-nine words is eighty and fits: %d kept", len(kept))
	}
}
