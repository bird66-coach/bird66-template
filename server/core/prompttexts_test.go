package core

import (
	"fmt"
	"testing"
)

// TestPromptTextsCoverAssemble holds PromptTexts equal to what Assemble can emit (story
// 3.1, decision 11): every block and every preamble an assembly emits is in the list, and
// every text in the list is emitted by at least one assembly. The lexicon check reads the
// list, so a text missing from it would be a prompt the check never reads.
func TestPromptTextsCoverAssemble(t *testing.T) {
	listed := map[string]bool{}
	for _, text := range PromptTexts() {
		if text == "" {
			t.Error("PromptTexts lists an empty text")
		}
		if listed[text] {
			t.Errorf("PromptTexts lists one text twice: %.60q", text)
		}
		listed[text] = true
	}

	membersFirst := []Exchange{{Member: true, Text: "the member said this first"}}
	coachFirst := []Exchange{
		{Member: false, Text: "the coach said this first"},
		{Member: true, Text: "and the member answered"},
	}

	emitted := map[string]bool{}
	for position := 0; position <= 3; position++ {
		for _, practice := range [][]string{nil, {promptTextsPractice}} {
			for _, band := range []string{"", promptTextsBand} {
				for _, silence := range []bool{false, true} {
					for i, conversation := range [][]Exchange{nil, membersFirst, coachFirst, nil} {
						// The last is with a persona, and has a block more.
						persona, manner, blocks := "", "", 3
						if i == 3 {
							persona, manner, blocks = promptTextsPersona, promptTextsManner, 4
						}
						in := PromptInput{
							Persona:        persona,
							Manner:         manner,
							DialPosition:   position,
							TimeOfDay:      band,
							OpeningSilence: silence,
							Practice:       practice,
							Conversation:   conversation,
						}
						where := fmt.Sprintf("position %d, %d practices, band %q, silence %v, %d exchanges, persona %q",
							position, len(practice), band, silence, len(conversation), persona)
						p := Assemble(in)

						if len(p.System) != blocks {
							t.Fatalf("%s: %d system blocks, want %d", where, len(p.System), blocks)
						}
						for i, block := range p.System {
							if block.Text == "" {
								continue // a block that renders nothing carries nothing to read
							}
							emitted[block.Text] = true
							if !listed[block.Text] {
								t.Errorf("%s: system block %d is not in PromptTexts: %.60q", where, i, block.Text)
							}
						}

						// Whatever Assemble put in front of the conversation it was given is
						// the prompt's own text.
						added := len(p.Conversation) - len(conversation)
						if added < 0 {
							t.Fatalf("%s: the assembled conversation lost exchanges", where)
						}
						for i, exchange := range p.Conversation[added:] {
							if exchange != conversation[i] {
								t.Fatalf("%s: the conversation's own exchange %d was changed", where, i)
							}
						}
						for _, exchange := range p.Conversation[:added] {
							emitted[exchange.Text] = true
							if !listed[exchange.Text] {
								t.Errorf("%s: a preamble is not in PromptTexts: %.60q", where, exchange.Text)
							}
						}
					}
				}
			}
		}
	}

	for text := range listed {
		if !emitted[text] {
			t.Errorf("PromptTexts lists a text no assembly emitted: %.60q", text)
		}
	}
	// Three preamble forms and the stand-in line, at least, beside the blocks.
	if len(listed) < 9 {
		t.Errorf("PromptTexts lists %d texts: Block A, the persona's block, Block B's renderings, Block C, three preambles and the stand-in line are more than that", len(listed))
	}
}
