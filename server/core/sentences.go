package core

import "strings"

// Sentences splits a reply into the units it will be spoken in.
//
// This lives in the core because it is plain data in, plain data out, and because it is
// where story 1.7's sentence-boundary truncation will interpose — that story truncates
// at a boundary, and this is the function that knows where the boundaries are. Putting
// it in the transport would make the wire shape own a language question; putting it in
// the synthesiser would make it a vendor's opinion.
//
// Why the reply is spoken sentence by sentence rather than whole: the member hears the
// first sentence while the second is still being synthesised, which is most of what
// makes a round trip feel like a conversation rather than a wait. It also gives
// the architecture's "only what was actually spoken" a unit that can be true — the
// sentences that reached the member are known exactly, not estimated from a byte count.
//
// This is deliberately a small rule, not a language model. It ends a sentence on . ? or
// ! followed by whitespace or the end of the text, and it does not split a terminator
// that is followed immediately by more text (so "3.5" and "e.g." survive). Abbreviations
// followed by a capitalised word — "Dr. Smith" — will split, and that is accepted: the
// cost is a slightly early breath in synthesis, not a wrong word, and the coach's replies
// are plain conversational prose where such forms are rare.
func Sentences(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	var out []string
	runes := []rune(text)
	start := 0

	for i := 0; i < len(runes); i++ {
		if !isTerminator(runes[i]) {
			continue
		}
		// Absorb a run of terminators, so "!?" and "..." end one sentence, not three.
		end := i
		for end+1 < len(runes) && isTerminator(runes[end+1]) {
			end++
		}
		// A terminator only ends a sentence if whitespace or the end of the text
		// follows it. This is what keeps "3.5" intact.
		if end+1 < len(runes) && !isSpace(runes[end+1]) {
			i = end
			continue
		}
		// And the next word must start like a new sentence. Without this, "e.g. the
		// blue one" breaks after "e.g." and the synthesiser is handed a fragment to
		// speak, which sounds like the coach stopped mid-thought. A lower-case word
		// after a full stop is the continuation of the sentence, not the start of one.
		if next, ok := nextWordStart(runes, end+1); ok && isLower(next) {
			i = end
			continue
		}
		if s := strings.TrimSpace(string(runes[start : end+1])); s != "" {
			out = append(out, s)
		}
		start = end + 1
		i = end
	}

	if s := strings.TrimSpace(string(runes[start:])); s != "" {
		out = append(out, s)
	}
	return out
}

func isTerminator(r rune) bool { return r == '.' || r == '?' || r == '!' }

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// nextWordStart returns the first non-space rune at or after i.
func nextWordStart(runes []rune, i int) (rune, bool) {
	for ; i < len(runes); i++ {
		if !isSpace(runes[i]) {
			return runes[i], true
		}
	}
	return 0, false
}

func isLower(r rune) bool { return r >= 'a' && r <= 'z' }
