package core

import (
	"regexp"
	"strings"
)

// The reply ceiling and silence-as-an-output. Story 1.7.

// HoldToken is the output that means the coach deliberately says nothing.
//
// "Silence is a permitted output. The `<hold>` token stands. A model obliged
// to speak every turn will fill the space with content, and content is where the
// violations are." The architecture: "A `<hold>` output produces no voice call, no audio
// and no cost. A coach obliged to speak on every turn is a chatbot."
const HoldToken = "<hold>"

// ReplyCeilingWords is the upper bound on ONE reply, in words.
//
// The architecture's pipeline diagram: "Truncate at a sentence boundary · ceiling 40-80
// words". It is explicit about what the number is and is not: "The reply ceiling of 40 to
// 80 words is a ceiling on one reply, not a target and not a description of a session.
// The ratio should vary by stage on the method's own terms."
//
// Single-point configuration: these two constants are the only place either number
// exists, and TestCeilingLivesInOnePlace pins that.
const (
	ReplyCeilingWords = 80

	// ReplyFloorWords is the bottom of the architecture's stated band. It is not
	// enforced — nothing pads a short reply, and a one-sentence answer is frequently the
	// right one — but it is carried so the band reads whole in one place.
	ReplyFloorWords = 40
)

// IsHold reports whether a coach output is the hold token and nothing else.
//
// # Strict, and speech wins on ambiguity
//
// An output is a hold ONLY if it is the token alone. Anything carrying speech alongside
// it — "<hold> maybe say more later", or the token buried in a sentence — is treated as
// speech and goes to the synthesiser like any other reply.
//
// The reason is [NFR-2]. The hold produces no audio by having NO OUTPUT, never by being
// exempt from anything. A loose rule here would be a way for text to reach a member
// without passing the ceiling — and a way for a model that wrapped a breach in a hold to
// have it treated as silence. Strict recognition means the only thing a hold can suppress
// is a hold.
//
// A trailing full stop, exclamation or question mark is not speech. "<hold>." is a model
// ending its sentence the way it ends every sentence, and speaking the token aloud
// because of a full stop would be the worse fault. Nothing else is stripped: a hold
// followed by a word is a reply.
//
// This runs on CLEAN text, after the filter: the filter judges what the model produced,
// and this shortens what survived. Recognising the hold before the filter would put a
// pre-filter inspection of raw vendor output on the coach path, which is the shape the
// filter-on-the-path assertion forbade (then seamcheck assertion 14, retired at story 1.3
// with the composition root).
func IsHold(text string) bool {
	return strings.EqualFold(strings.TrimRight(strings.TrimSpace(text), ".!?"), HoldToken)
}

// Truncate cuts a reply to the ceiling at a sentence boundary.
//
// # The rule, and the two edges
//
// Whole sentences, accumulated in order, stopping before the first one that would carry
// the reply past the ceiling. **Never a cut inside a sentence**: the synthesiser would
// speak a fragment and the member would hear the coach stop mid-thought, which is a worse
// artefact than a long reply.
//
// If the FIRST sentence alone exceeds the ceiling it is spoken whole. There is nothing
// else to do that is not worse — an empty reply would read as the coach ignoring them,
// and a clipped one as a fault. The ceiling is a ceiling on one reply, not a guarantee
// about every reply, and this is the case where it yields.
//
// Truncation happens AFTER the filter, on clean sentences. The turn log records only what
// was actually spoken, so a truncated reply is recorded truncated: the
// text the model generated is not what happened and is not stored.
func Truncate(sentences []string, ceilingWords int) []string {
	if len(sentences) == 0 || ceilingWords <= 0 {
		return sentences
	}

	total := 0
	for i, sentence := range sentences {
		n := countWords(sentence)
		if i > 0 && total+n > ceilingWords {
			return sentences[:i]
		}
		total += n
	}
	return sentences
}

// countWords counts whitespace-separated words.
//
// Deliberately crude, and it matches what the ceiling means: the architecture's "40 to 80
// words" is a description of how long a spoken reply should feel, not a tokenizer. A
// precise count would be a different number that was no more correct.
// CountWords is exported for the briefing's range check (story 2.2): one counter, one meaning.
func CountWords(s string) int { return len(strings.Fields(s)) }

func countWords(s string) int { return CountWords(s) }

// PracticeTokenPrefix opens the practice directive: `<practice ID>` (story 1.10).
//
// The coach asks for a practice script by name and nothing else; the engine decides
// whether to honour it. The directive is never spoken, never shown, and never becomes
// audio: the audio played is the owner's pre-rendered script, always, so the model's text
// cannot vary, extend or substitute for it (the script's filter exemption is carryable
// only because the model is not in the practice-audio loop).
const PracticeTokenPrefix = "<practice "

// scriptID is the slug grammar a directive may name. The practice_scripts table's CHECK
// and the system-scope store's ValidScriptID mirrored it until both left at story 1.3;
// the rule is stated here.
var scriptID = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ValidScriptID reports whether id has the slug shape a directive may name.
func ValidScriptID(id string) bool {
	return scriptID.MatchString(id)
}

// IsPractice reports whether a coach output is a practice directive and nothing else, and
// which script it names.
//
// # IsHold's exact shape, and speech wins on ambiguity
//
// An output is a directive ONLY if it is the token alone: `<practice head-check>`, with
// a trailing full stop, exclamation or question mark forgiven exactly as IsHold forgives
// it. `<practice head-check> now` and `Let's do a <practice head-check>` carry speech and
// are speech: they go to the synthesiser like any other reply, token and all, which is
// the one place the model can hear its own mistake. A strict rule here means the only
// thing a directive can suppress is a directive — never a breach wrapped in one.
//
// This runs on CLEAN text, after the filter, for the reason IsHold gives: recognising it
// before the filter would put a pre-filter inspection of raw vendor output on the coach
// path, which the filter-on-the-path assertion forbade.
func IsPractice(text string) (id string, ok bool) {
	t := strings.TrimRight(strings.TrimSpace(text), ".!?")
	if len(t) <= len(PracticeTokenPrefix)+1 || !strings.HasSuffix(t, ">") {
		return "", false
	}
	if !strings.EqualFold(t[:len(PracticeTokenPrefix)], PracticeTokenPrefix) {
		return "", false
	}
	id = t[len(PracticeTokenPrefix) : len(t)-1]
	if strings.TrimSpace(id) != id || !ValidScriptID(id) {
		return "", false
	}
	return id, true
}
