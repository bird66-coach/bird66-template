package core

import (
	"slices"
	"strings"
	"testing"
)

// keyPlants is one text for each key rule, put together from fragments when the test runs:
// no tracked file may hold a key-shaped string, this one included.
func keyPlants() map[string]string {
	varied := func(alphabet string, n int) string {
		var b strings.Builder
		for i := range n {
			b.WriteByte(alphabet[(i*7+3)%len(alphabet)])
		}
		return b.String()
	}
	const (
		alnum = "Zq9xLm3PwR7tKc2VbN8hJd4FgS6yHa5Ue"
		hex   = "0123456789abcdef"
		upper = "QXMWRTKCVBNHJDFGSYAUE234567"
	)
	return map[string]string{
		"anthropic-api-key":       "sk-ant-" + "api03-" + varied(alnum+"_-", 93) + "AA",
		"openai-api-key":          "sk-" + "proj-" + varied(alnum+"_-", 120),
		"aws-access-key-id":       "AK" + "IA" + varied(upper, 16),
		"github-token":            "gh" + "p_" + varied(alnum, 36),
		"github-fine-grained-pat": "github" + "_pat_" + varied(alnum+"_", 82),
		"stripe-secret-key":       "sk" + "_live_" + varied(alnum, 24),
		"stripe-webhook-secret":   "wh" + "sec_" + varied(alnum, 32),
		"google-api-key":          "AI" + "za" + varied(alnum+"_-", 35),
		"slack-token":             "xo" + "xb-" + varied(alnum+"-", 40),
		"huggingface-token":       "hf" + "_" + varied("qXmWtCbNhJdFgSyAuEzRkP", 34),
		"modal-token":             "a" + "k-" + varied(alnum, 22),
		"elevenlabs-api-key":      "sk" + "_" + varied(hex, 48),
		"private-key":             "-----BEGIN" + " RSA PRIVATE" + " KEY-----",
		"database-url-password":   "postgres" + "://app:" + varied(alnum, 16) + "@db.example.internal:5432/app",
	}
}

func TestKeyShapesNameTheRuleAndNeverTheText(t *testing.T) {
	plants := keyPlants()
	ids := map[string]bool{}
	for _, r := range KeyRules {
		if ids[r.ID] {
			t.Errorf("two rules are named %s", r.ID)
		}
		ids[r.ID] = true
		plant, ok := plants[r.ID]
		if !ok {
			t.Errorf("the rule %s has no plant here: add one", r.ID)
			continue
		}
		got := KeyShapes("the key is " + plant + " and no more")
		if !slices.Contains(got, r.ID) {
			t.Errorf("%s: its plant gave %d names and not its own", r.ID, len(got))
		}
		for _, name := range got {
			if !slices.ContainsFunc(KeyRules, func(k KeyRule) bool { return k.ID == name }) {
				t.Errorf("%s: a result is not a rule's name", r.ID)
			}
			for i := 0; i+8 <= len(plant); i++ {
				if strings.Contains(name, plant[i:i+8]) {
					t.Fatalf("%s: a result carries a piece of the text", r.ID)
				}
			}
		}
	}
	if len(ids) != 14 || len(plants) != 14 {
		t.Errorf("%d rules and %d plants, want fourteen of each", len(ids), len(plants))
	}
	// A key split by format characters is still a key: KeyShapes reads the text with them
	// taken out too, as the lexicon does.
	for id, plant := range plants {
		split := plant[:7] + "\u200b" + plant[7:11] + "\u2060" + plant[11:]
		if got := KeyShapes("the key is " + split + " and no more"); !slices.Contains(got, id) {
			t.Errorf("%s: its plant split by two format characters gave %v, not its name", id, got)
		}
	}
	for _, text := range []string{"", "A quiet place to practise", "postgres" + "://app:password@db.example.internal/app"} {
		if got := KeyShapes(text); len(got) != 0 {
			t.Errorf("%q: %v, want nothing", text, got)
		}
	}
}

// TestAKeyWrappedAtALineIsFound holds that a key a page's width broke across two lines, as
// a PDF's text comes out, is found as the key it is once copied; and that two plain lines
// joined are not a key.
func TestAKeyWrappedAtALineIsFound(t *testing.T) {
	for id, plant := range keyPlants() {
		at := len(plant) / 2
		for name, text := range map[string]string{
			"broken":            "the key is " + plant[:at] + "\n" + plant[at:] + " and no more",
			"broken and set in": "the key is " + plant[:at] + "\r\n  \t" + plant[at:] + " and no more",
		} {
			if got := KeyShapes(text); !slices.Contains(got, id) {
				t.Errorf("%s %s: the rules found are %v", id, name, got)
			}
		}
	}
	if got := KeyShapes("one line of words\nand another, with no key in either"); len(got) != 0 {
		t.Errorf("two plain lines joined read as %v", got)
	}
}
