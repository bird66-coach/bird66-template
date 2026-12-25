package core

// The coach prompt's texts, as one list (story 3.1, decision 11).
//
// The lexicon check reads a prompt the way it reads copy: a listed term in a text the
// coach's model is given is a finding, because a term recited to a model is a term made
// more likely in what a member hears (see methodBlock's own comment). This list is what
// the check reads, and TestPromptTextsCoverAssemble holds it equal to what Assemble can
// emit, so a block or a preamble left out of it fails the build.
//
// # What is not here, and why
//
// ClassifierSystem, the safety classifier's prompt, is not in this list. Its output is a
// verdict read by software: nothing it writes is shown or spoken to a person, and it has
// to name the routes it classifies. The rules this check serves govern what the system
// represents or introduces to a person (story 3.1, Ruling 2 A).
//
// # The trap
//
// The cover test sees only what Assemble emits. A prompt built somewhere else is outside
// it: the story that adds a prompt whose output a member can hear adds its texts here.

// The practice and the band the list is rendered with. The practice limb's wording is the
// text; the ids are per-turn data, and PromptBlockTexts renders it for the same id. The
// band is interpolated verbatim and is one of four plain words the transport accepts, so
// one stands for all. The persona and the manner are the operator's, checked when they are
// saved; the two here stand in for them, and what is read is the fixed words round them.
const (
	promptTextsPractice = "example-practice"
	promptTextsBand     = "morning"
	promptTextsPersona  = "Example persona."
	promptTextsManner   = "Example manner."
)

// PromptTexts returns every text the coach prompt can carry: Block A; the persona's block; Block B at each
// dial position, with and without the practice limb; Block C; the three forms of the
// turn preamble; and the line that stands in for the member's unspoken first turn.
//
// Each text appears once and none is empty: Block B at position 0 with no practice
// renders nothing, and positions 2 and 3 render the same words.
func PromptTexts() []string {
	var texts []string
	seen := map[string]bool{}
	add := func(text string) {
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		texts = append(texts, text)
	}

	add(methodBlock)
	add(personaBlock(promptTextsPersona, promptTextsManner))
	for position := 0; position <= 3; position++ {
		add(capabilityBlock(position, nil))
		add(capabilityBlock(position, []string{promptTextsPractice}))
	}
	add(briefingBlock())
	add(turnPreamble(promptTextsBand, true))
	add(turnPreamble("", true))
	add(turnPreamble(promptTextsBand, false))
	add(sessionOpened)
	return texts
}
