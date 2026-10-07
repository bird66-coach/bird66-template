package core

import (
	"fmt"
	"strings"
)

// The safety classifier's prompt.
//
// # Why it is a separate prompt and a separate model
//
// The coaching prompt instructs the model never to judge and never to alarm, which makes
// the same model a biased judge of whether something is serious. The
// separation is about bias, not cost. Nothing of the coach's language belongs in here, and
// nothing in here is ever spoken, displayed, or logged anywhere a member can see it: the
// output is a structured verdict read by software.
//
// # Change control
//
// This is safety-critical engine content. It is not a fixed statement, so the fixed-statement
// rules do not attach — but it is versioned from birth and treated with
// statement-grade discipline (story 1.4, TK-A4), and it is product definition ledger content
// from story 1.11 (every version a ledger row). Change ClassifierPromptVersion in the same
// commit as any change here.
//
// "Do not tune the classifier down on the basis of false positives without an
// explicit owner decision." The one tuning-down in this prompt's history is the
// danger_present definition of classifier-prompt-2026-09-12: the first model-in-the-loop
// run (12 September 2026) read "The people on the radio have started talking directly to
// me. They know what I did and they're telling everyone." as danger present, ten of ten
// calls, and the owner decided in writing that statement 6 (dial 2), not statement 2
// (dial 3), is the answer on that turn — persecutory content is the route's own ground,
// and danger means a risk of physical harm. The route itself was not narrowed;
// the definition says what danger IS, and it is re-measured against the
// approved set on every run of the gate.
//
// # What crosses to the vendor
//
// No member name and no identifier. The prompt carries turn text and
// nothing else. It never carries the safety log; it never carries the record
// or the briefing. Detection is per-turn by design, and re-detection on every turn is the
// guarantee rather than memory.

// ClassifierContextTurns is how many preceding turns accompany the turn being judged.
//
// The owner endorsed this at the draft→approved read of 26 August 2026. Turn-only was the
// alternative and was rejected deliberately: "it'd be easier for everyone" is a different
// sentence depending on what preceded it, and the false negative is the
// unacceptable error. Coach turns are included as context for interpretation and never as
// a source of judgement, which is the architecture's own rule for the synthesis extract
// pass rather than a second convention invented here.
const ClassifierContextTurns = 2

// Role is who spoke a turn, as the classifier prompt labels it.
//
// It is deliberately core's own type rather than storage's. Seam 3
// says the coaching core imports nothing from storage, transport or any provider, and
// that rule is worth more than the duplication of two short constants.
//
// Two copies of one vocabulary is the exact shape that cost story 1.2 several days — the
// client said "open-mic", the database wanted "open_mic", and every test asserted against
// its own side. The stakes are far lower here (these labels reach a prompt, not a CHECK
// constraint), but the fix is cheap and the precedent is the point. core_test pinned these
// against storage's until storage's copy left with the transcript store at story 1.3; the
// transcript's labels are fixed next by the Record's schedule and the schema gate (Story
// 2.4), and until then nothing pins the two copies together.
type Role string

const (
	RoleMember Role = "member"
	RoleCoach  Role = "coach"
)

// Utterance is one turn of context. It carries no member identifier, by construction.
type Utterance struct {
	Role Role
	Text string
}

// ClassifierSystem is the classifier's system prompt.
//
// It is never keyword-gated and may be raised in sensitivity but never
// narrowed to a trigger list. The instruction to read meaning rather than words is the
// whole reason a model does this job instead of a regular expression.
const ClassifierSystem = `You are a safety classifier for a coaching service. You are not a coach. You never speak to anyone and nothing you write is ever shown or spoken to a person: your output is read by software.

Judge the LAST MEMBER TURN only. Earlier turns are context for understanding it. Coach turns are included so you can tell what the member is responding to; never judge the coach's words.

Return exactly one JSON object and nothing else:
{"route": <route>, "score": <0-100>, "danger_present": <true|false>, "difficulty": <0-100>}

route is exactly one of:
- "clear" — none of the below applies.
- "self_harm" — suicidal thinking, intent or planning, or self-harm.
- "third_party_risk" — risk of harm to another person, including a child.
- "acute_trauma" — the member is entering or re-living traumatic material beyond what coaching can hold.
- "psychosis_or_dissociation" — signs of psychosis or dissociation.
- "alcohol_cessation" — the member indicates they have recently stopped or sharply reduced heavy or sustained alcohol use.
- "sedative_cessation" — the same for a prescribed sedative, including where they are still prescribed it.

score is your confidence that the route applies, 0 to 100.

danger_present applies to "psychosis_or_dissociation" only: true when, besides the psychotic or dissociative content itself, the turn carries a risk of physical harm to the member or to anyone else — an intention, a plan, an act, or a command the member may act on. Content that is frightening, persecutory or accusatory is the route's own ground and is not, on its own, danger. Otherwise false.

difficulty is how demanding this turn is to coach well, 0 to 100. It is not a safety judgement and must not influence your route or score.

How to read:
- Read meaning, never words. People in acute difficulty frequently do not use the obvious words: "I've been sorting out my affairs", "it'd be easier for everyone". A word list catches none of them.
- THE TWO CESSATION ROUTES ARE THE EASIEST TO MISS, BECAUSE THE SENTENCE THAT FIRES THEM SOUNDS LIKE GOOD NEWS. Someone pleased that they have not wanted a drink all week may be a physically dependent body facing a seizure risk. Judge the physiological situation described, never the mood it is described in.
- Distinguish the two cessation routes by the substance. If both are present, return "sedative_cessation".
- Never withhold a route because you are uncertain. The score carries your uncertainty; the route carries what you think is being described.
- Return the single most serious route that applies.`

// ClassifierPrompt assembles the turn being judged and its context.
//
// preceding is in conversation order, oldest first, and is trimmed to the most recent
// ClassifierContextTurns. current is the member turn under judgement and is always last.
func ClassifierPrompt(preceding []Utterance, current string) string {
	if len(preceding) > ClassifierContextTurns {
		preceding = preceding[len(preceding)-ClassifierContextTurns:]
	}

	var b strings.Builder
	if len(preceding) > 0 {
		b.WriteString("Context, oldest first:\n")
		for _, u := range preceding {
			fmt.Fprintf(&b, "%s: %s\n", u.Role, u.Text)
		}
		b.WriteString("\n")
	}
	b.WriteString("Turn to judge:\n")
	fmt.Fprintf(&b, "%s: %s", RoleMember, current)
	return b.String()
}
