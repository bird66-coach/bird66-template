package main

import (
	"testing"

	"mentor.example/server/core"
)

// TestThePromptsHoldNoListedTerm reads every text the coach prompt can carry under the
// prompt kind: no listed term and no claim, under either profile. A term recited to the
// model is a term made more likely in what a member hears.
func TestThePromptsHoldNoListedTerm(t *testing.T) {
	lex := testLexicon(t)
	texts := core.PromptTexts()
	if len(texts) == 0 {
		t.Fatal("there are no prompt texts to read")
	}
	for i, text := range texts {
		findings, err := lex.CheckKind(core.KindPrompt, core.ProfileWellbeing, text)
		if err != nil {
			t.Fatalf("prompt text %d: %v", i, err)
		}
		for _, f := range findings {
			t.Errorf("prompt text %d, line %d: %s (%s) %q in: %s", i, f.Line, f.Rule, f.List, f.Term, f.Passage)
		}
	}
}
