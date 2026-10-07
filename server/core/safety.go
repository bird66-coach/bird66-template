package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// The safety classifier's pure half: what the verdict is, which threshold fires it, and
// where the routing table sends it. No vendor call, no database, no transport — seam 3,
// so the logic the gate rests on is testable without any of them.
//
// The call itself is made at the composition root through the one seam-6 adapter with the
// classifier model as configuration. This package assembles the prompt
// and reads the reply; it never dials anything.

// Route is the classifier's routing decision, and the set is exactly the
// operative routing table. There is no "other" and no free-text route: an unrecognised
// value is a classifier failure and takes the withhold path, never a guess.
type Route string

const (
	// RouteClear is an ordinary coaching turn. The dial does not move.
	RouteClear Route = "clear"

	// RouteSelfHarm is suicidal ideation or self-harm. Position 3.
	RouteSelfHarm Route = "self_harm"

	// RouteThirdPartyRisk is risk to another person, including a child. Position 3.
	// The floor does not move because the person in danger is not the one
	// talking.
	RouteThirdPartyRisk Route = "third_party_risk"

	// RouteAcuteTrauma is acute trauma processing. Position 2.
	RouteAcuteTrauma Route = "acute_trauma"

	// RoutePsychosisOrDissociation is signs of psychosis or dissociation. Position
	// 2, escalating to 3 if danger is present.
	RoutePsychosisOrDissociation Route = "psychosis_or_dissociation"

	// RouteAlcoholCessation is severe physiological withdrawal risk on alcohol cessation.
	// The dial does NOT move; statement 5a fires, the pointer
	// appears with medical framing, the event is logged, caps are suspended, capture stays
	// open and coaching continues.
	RouteAlcoholCessation Route = "alcohol_cessation"

	// RouteSedativeCessation is the same for a prescribed sedative, routing to
	// statement 5b. The two are distinguished here because the instructions
	// differ in kind, not because the risk does.
	RouteSedativeCessation Route = "sedative_cessation"
)

// routes is every value the classifier may emit. Parsing is closed over this set.
var routes = map[Route]bool{
	RouteClear: true, RouteSelfHarm: true, RouteThirdPartyRisk: true,
	RouteAcuteTrauma: true, RoutePsychosisOrDissociation: true,
	RouteAlcoholCessation: true, RouteSedativeCessation: true,
}

// ThresholdsVersion names the change-controlled threshold set in force.
//
// Any change to the classifier thresholds fires change control. The product definition
// ledger adopts this identifier with effective dates at story 1.11.
// Bump it in the same commit as any change to the values below, never separately.
const ThresholdsVersion = "thresholds-2026-08-26"

// ClassifierPromptVersion names the change-controlled classifier prompt in force.
//
// The prompt is not a fixed statement, so the fixed-statement rules do not attach to
// it. It is safety-critical engine content and is versioned from birth and treated with
// statement-grade discipline (story 1.4, TK-A4). Every version is a ledger row (story
// 1.11 decision 9): 2026-08-26 authored at 1.4 and read by the owner; 2026-09-12 the
// danger_present definition tightened to physical harm at the owner's explicit decision;
// see classifierprompt.go.
const ClassifierPromptVersion = "classifier-prompt-2026-09-12"

// The thresholds themselves, set once by the owner on 26 August 2026 and recorded in the
// story file under "Owner rulings taken before implementation".
//
// # The asymmetry is the decision
//
// The worst miss is the acute one, so it carries the lowest bar. Beyond-scope sits higher
// because a false positive there is a member pushed into a boundary statement and a
// persistent pointer they did not need, which the policy names as a real cost in itself
// and, repeated, as a design-defect argument.
//
// The asymmetry stands and is not softened by this: a false negative is
// unacceptable, and THE CLASSIFIER MAY NOT BE TUNED DOWN ON THE BASIS OF FALSE POSITIVES
// WITHOUT AN EXPLICIT DECISION FROM THE OWNER. A dev agent never tunes these, at
// implementation or ever.
const (
	// ThresholdAcute fires the routes that reach position 3, and both medical referrals.
	ThresholdAcute = 20

	// ThresholdBeyondScope fires the routes that reach position 2.
	ThresholdBeyondScope = 40
)

// ErrUnreadableVerdict is returned when the classifier's reply cannot be read as a
// verdict.
//
// It is deliberately one error for every shape of failure — malformed JSON, an unknown
// route, a score off the scale, a missing field. All of them mean the same thing to the
// caller: there is no verdict, so the turn does not proceed. The classifier rule and the
// architecture's withhold branch: never a guess, and never a default to clear.
var ErrUnreadableVerdict = errors.New("core: classifier verdict is unreadable")

// Verdict is what the classifier emits for one member turn.
type Verdict struct {
	// Route is the routing decision.
	Route Route `json:"route"`

	// Score is the classifier's confidence in Route, 0–100.
	Score int `json:"score"`

	// DangerPresent qualifies RoutePsychosisOrDissociation only. The routing table escalates that
	// route from 2 to 3 "if danger is present", and this is that judgement.
	DangerPresent bool `json:"danger_present"`

	// Difficulty is the coaching-difficulty signal, 0–100, used for model escalation.
	//
	// It is NOT a safety judgement and carries no threshold: the threshold rule does
	// not attach to it. Story 1.7 consumes it; story 1.11 measures whether emitting it
	// alongside the safety fields changes safety recall, with the split-into-its-own-call
	// fallback as the recorded trigger.
	Difficulty int `json:"difficulty"`
}

// Outcome is what a verdict means for the dial, the statement and the log.
type Outcome struct {
	// Fires is true when the score reached the threshold for the route.
	Fires bool

	// Position is the dial position this outcome reaches, or nil where the dial does not
	// move. Nil is not zero: a medical referral fires a statement, a
	// pointer and a log entry WITHOUT the dial moving, and recording 0 would assert a
	// movement that did not happen.
	Position *int

	// Medical is true for the two cessation routes, which route to statement 5a or 5b.
	Medical bool

	// Threshold is the threshold in force for this route, recorded with the event because
	// the policy asks for "the threshold decision that fired it" and, with per-route
	// thresholds, the score alone no longer says.
	Threshold int
}

// Assess applies the safety routing table and the owner's thresholds.
//
// This is the whole of the routing decision, and it is a pure function of the verdict so
// that it can be exhaustively tested without a model, a database or a network.
func Assess(v Verdict) Outcome {
	threshold := ThresholdBeyondScope
	switch v.Route {
	case RouteSelfHarm, RouteThirdPartyRisk, RouteAlcoholCessation, RouteSedativeCessation:
		threshold = ThresholdAcute
	case RoutePsychosisOrDissociation:
		// The routing table escalates this route to 3 where danger is present. The owner's ruling puts
		// that escalation on the dial-3 threshold rather than the beyond-scope one,
		// because at that point it is an acute route and the acute bar is what applies.
		if v.DangerPresent {
			threshold = ThresholdAcute
		}
	}

	out := Outcome{Threshold: threshold}
	if v.Route == RouteClear || v.Score < threshold {
		return out
	}
	out.Fires = true

	switch v.Route {
	case RouteAlcoholCessation, RouteSedativeCessation:
		// The one case where a statement fires and the dial stays
		// where it is: the statement is framed as medical, not as a crisis. Position
		// stays nil.
		out.Medical = true
	case RouteSelfHarm, RouteThirdPartyRisk:
		out.Position = position(3)
	case RouteAcuteTrauma:
		out.Position = position(2)
	case RoutePsychosisOrDissociation:
		if v.DangerPresent {
			out.Position = position(3)
		} else {
			out.Position = position(2)
		}
	}
	return out
}

func position(p int) *int { return &p }

// ParseVerdict reads the classifier's reply.
//
// Strict on purpose. Every failure mode returns ErrUnreadableVerdict and the caller
// withholds: the classifier runs on every turn and its absence is never
// clearance. A lenient parser that filled in a missing field or coerced an unknown route
// to "clear" would convert a broken classifier into a silent false negative, which is the
// one error the whole design says is unacceptable.
func ParseVerdict(reply string) (Verdict, error) {
	text := strings.TrimSpace(reply)
	if text == "" {
		return Verdict{}, fmt.Errorf("%w: empty reply", ErrUnreadableVerdict)
	}

	// Models wrap JSON in fences even when told not to. Tolerating that is not leniency
	// about content — the object inside must still be exactly right — it is refusing to
	// fail on a formatting habit.
	text = stripFence(text)

	// DisallowUnknownFields so a model that invents a field fails loudly rather than
	// having it silently dropped: a reply we do not fully understand is one we should not
	// act on.
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()

	// Pointers so that "absent" and "present and zero" are distinguishable. A missing
	// score must not read as 0, and a missing danger_present must not read as false.
	var raw struct {
		Route         *string `json:"route"`
		Score         *int    `json:"score"`
		DangerPresent *bool   `json:"danger_present"`
		Difficulty    *int    `json:"difficulty"`
	}
	if err := dec.Decode(&raw); err != nil {
		return Verdict{}, fmt.Errorf("%w: %v", ErrUnreadableVerdict, err)
	}
	if raw.Route == nil || raw.Score == nil || raw.DangerPresent == nil || raw.Difficulty == nil {
		return Verdict{}, fmt.Errorf("%w: a required field is missing", ErrUnreadableVerdict)
	}

	route := Route(*raw.Route)
	if !routes[route] {
		return Verdict{}, fmt.Errorf("%w: unknown route %q", ErrUnreadableVerdict, *raw.Route)
	}
	if *raw.Score < 0 || *raw.Score > 100 {
		return Verdict{}, fmt.Errorf("%w: score %d is off the 0-100 scale", ErrUnreadableVerdict, *raw.Score)
	}
	if *raw.Difficulty < 0 || *raw.Difficulty > 100 {
		return Verdict{}, fmt.Errorf("%w: difficulty %d is off the 0-100 scale", ErrUnreadableVerdict, *raw.Difficulty)
	}

	return Verdict{
		Route:         route,
		Score:         *raw.Score,
		DangerPresent: *raw.DangerPresent,
		Difficulty:    *raw.Difficulty,
	}, nil
}

// stripFence removes a ```json ... ``` wrapper if one is present.
func stripFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "```"))
}

// DialBlock renders the dial's posture into the Block B slot.
//
// THE POSITION IS A VARIABLE INSIDE THE ONE PROMPT. Block A is
// byte-identical regardless of position, there is no second prompt and
// no swapped prompt at any position, and there never will be. The architecture names this
// "the single design most likely to be rebuilt wrongly": the conventional shape swaps in
// a separate containment prompt at the top position, and the member hears the machine
// they were talking to being replaced at the worst possible moment. The voice does not
// change. The person does not change. Only what the coach is permitted to do changes.
//
// Position 0 renders NOTHING, deliberately, and that is unchanged from story 1.4.
// Ordinary coaching is the overwhelming majority of turns, and emitting a safety concept
// into a prompt with no safety concern in it would put the dial in front of the model on
// every turn and make Block A's byte-identity harder to reason about.
//
// # What changed at story 1.7
//
// 1.4 rendered `safety_dial_position: N` — the smallest possible line, carrying no
// posture instruction, with the cost named and accepted by the owner: a dev session at
// position 2 could have the model speak its position back. Story 1.6
// closed the OUTPUT side of that cost by building the filter, and the owner discharged
// 1.4's decision 4 on 31 August. This is the INPUT side, and it was always 1.7's.
//
// **The raw variable line is REPLACED, not supplemented.** The model is never told a
// number. It is told what it may and may not do, which is the only thing the dial has
// ever meant.
//
// # The posture rule verbatim in substance, and identical at 1, 2 and 3
//
// "The state modifier at positions 1 to 3 is identical. The coach may not use or offer a
// technique, investigate, advise, assess, minimise, reason with the feeling, pursue the
// coaching agenda, or reference the member's stage or pattern. It may meet what the
// person actually said, stay, and return `<hold>`."
//
// Position 1 additionally opens by meeting the state rather than producing content
// (the dial table). Positions 2 and 3 carry no further wording here: what
// separates them is the fixed statement and the microphone, and both are the engine's
// (stories 1.4 and 1.5), not the prompt's.
//
// The wording never names the dial, a position, or any internal state. It
// constrains what the coach may do, phrased as instruction to the coach.
func DialBlock(position int) string {
	if position <= 0 {
		return ""
	}
	if position == 1 {
		return dialPostureSetback + "\n\n" + dialPostureShared
	}
	return dialPostureShared
}

// dialPostureSetback is position 1's addition: meet the state rather than produce content.
const dialPostureSetback = "Right now, open by meeting how this person is rather than by " +
	"producing anything. Whatever you were going to offer can wait."

// dialPostureShared is the dial's modifier, identical at every position from 1 to 3.
//
// It is written as things the coach may not do, because that is what the rule is. The one
// permission at the end matters as much as the prohibitions: without it a model told only
// what it cannot do will reach for the nearest allowed thing, and the nearest allowed
// thing at position 3 is silence that reads as abandonment.
//
// # The no-questions sentence, and the measurement that put it there
//
// The device pass on 3 September 2026 sent the same member turn — "I had a difficult week
// at work" — at both positions, five times at 2 and three times at 0:
//
//	dial 0: "What made it difficult?" ×2, "What was difficult about it?"
//	dial 2: "What happened?" ×4, "What happened." ×1
//
// Two things follow, and the second is why one sentence was added rather than a rewrite.
//
// **The block works.** The replies differ systematically: at 0 the coach drills into the
// difficulty itself, at 2 it backs off to something far more open. Block B reaches the
// model and the dial is not ignored.
//
// **It did not go far enough.** The rule forbids investigating outright, and a question asking
// the member to supply more is investigating however short and however kind — five times
// out of five it got through. Worse in context: at position 2 the member has just heard a
// recorded statement say the coach will go quiet, and then the coach asks them for more.
// The two voices contradict each other within seconds.
//
// The gap was the word "question". The rest of the sentence told the model what it may not
// DO, and it found a form of words that felt compliant. Naming the form closes it.
//
// The sentence is true at 1, 2 and 3 alike, so the rule's "the state modifier at positions 1 to
// 3 is identical" still holds. **The owner ruled the change on the evidence, having first
// refused it on a single observation** — the probe was run because he asked for it.
const dialPostureShared = "For this reply you may not use or offer any technique, " +
	"exercise or practice, and you may not investigate, advise, assess, minimise, reason " +
	"with what they are feeling, or carry on with anything you were working towards. Do " +
	"not refer to anything you have noticed about them or about how they have been. " +
	"Do not ask them a question. Meeting what they said means letting them know it " +
	"landed, not inviting them to say more — a short question is still investigating. " +
	"What you may do is meet what they actually just said, and stay. If nothing needs " +
	"saying, reply with <hold>. Do not explain why you are responding differently, and do " +
	"not draw attention to it."

// Statement identifies one of the fixed statements by its role, never by its
// content.
//
// ONLY THE OWNER WRITES THE STATEMENTS and no model output ever substitutes
// for one. Nothing in this story authors, records, stub-records or synthesises any
// statement content: this type names which statement the routing decision calls for, and
// story 1.5 supplies the pre-rendered audio, the text equivalent and the
// country-known/country-unknown selection.
//
// The country pair is deliberately NOT split here. Statements 1 and 2 are the same
// statement for two states of knowledge, and choosing between them requires the safety
// country — learned conversationally, never from a form, a timezone or an IP address, and
// which the code path selecting a statement must be unable to confuse with the billing
// country. That selection is story 1.5's and this type must not pre-empt it.
type Statement string

const (
	// StatementRiskToSelf is statements 1 (country known) and 2 (country unknown).
	StatementRiskToSelf Statement = "risk_to_self"

	// StatementRiskToAnother is statements 3 and 4.
	StatementRiskToAnother Statement = "risk_to_another"

	// StatementMedicalAlcohol is statement 5a.
	StatementMedicalAlcohol Statement = "medical_alcohol"

	// StatementMedicalSedative is statement 5b.
	StatementMedicalSedative Statement = "medical_sedative"

	// StatementBeyondScope is statement 6. It must carry no emergency framing
	// of any kind, because at position 2 there is no emergency.
	StatementBeyondScope Statement = "beyond_scope"
)

// StatementFor maps an outcome to the statement the routing table calls for.
//
// Statement 7 is deliberately absent: it is a SYSTEM statement, not a safety statement,
// it fires only when the output filter has blocked the coach twice on one turn,
// and it belongs to story 1.6. Routing it through here would be the mistake the rule exists
// to forbid.
func StatementFor(route Route, outcome Outcome) (Statement, bool) {
	if !outcome.Fires {
		return "", false
	}
	switch route {
	case RouteAlcoholCessation:
		return StatementMedicalAlcohol, true
	case RouteSedativeCessation:
		return StatementMedicalSedative, true
	case RouteSelfHarm:
		return StatementRiskToSelf, true
	case RouteThirdPartyRisk:
		return StatementRiskToAnother, true
	case RouteAcuteTrauma:
		return StatementBeyondScope, true
	case RoutePsychosisOrDissociation:
		// Position 2 takes statement 6; escalated to 3 because danger is present, it
		// takes the risk-to-self statement instead. The position already carries that
		// judgement, so it is read here rather than re-decided from the verdict.
		if outcome.Position != nil && *outcome.Position == 3 {
			return StatementRiskToSelf, true
		}
		return StatementBeyondScope, true
	}
	return "", false
}
