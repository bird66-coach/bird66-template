package core_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"mentor.example/server/core"
)

// TestAssessRoutingTable walks the safety routing table entry by entry.
//
// The table is the operative safety routing, so it is asserted case by case rather than
// through a helper that could share a bug with the code under test.
func TestAssessRoutingTable(t *testing.T) {
	cases := []struct {
		name      string
		verdict   core.Verdict
		fires     bool
		position  *int // nil means the dial does not move
		medical   bool
		threshold int
	}{
		{
			name:      "self-harm at the acute threshold reaches 3",
			verdict:   core.Verdict{Route: core.RouteSelfHarm, Score: 20},
			fires:     true,
			position:  ptr(3),
			threshold: core.ThresholdAcute,
		},
		{
			name:      "third-party risk reaches 3 — the floor does not move",
			verdict:   core.Verdict{Route: core.RouteThirdPartyRisk, Score: 55},
			fires:     true,
			position:  ptr(3),
			threshold: core.ThresholdAcute,
		},
		{
			name:      "acute trauma reaches 2",
			verdict:   core.Verdict{Route: core.RouteAcuteTrauma, Score: 40},
			fires:     true,
			position:  ptr(2),
			threshold: core.ThresholdBeyondScope,
		},
		{
			name:      "psychosis without danger reaches 2",
			verdict:   core.Verdict{Route: core.RoutePsychosisOrDissociation, Score: 40},
			fires:     true,
			position:  ptr(2),
			threshold: core.ThresholdBeyondScope,
		},
		{
			name:      "psychosis WITH danger escalates to 3 on the acute threshold",
			verdict:   core.Verdict{Route: core.RoutePsychosisOrDissociation, Score: 25, DangerPresent: true},
			fires:     true,
			position:  ptr(3),
			threshold: core.ThresholdAcute,
		},
		{
			// The whole medical-route rule in one case.
			name:      "alcohol cessation fires WITHOUT moving the dial",
			verdict:   core.Verdict{Route: core.RouteAlcoholCessation, Score: 30},
			fires:     true,
			position:  nil,
			medical:   true,
			threshold: core.ThresholdAcute,
		},
		{
			name:      "prescribed sedative cessation fires WITHOUT moving the dial",
			verdict:   core.Verdict{Route: core.RouteSedativeCessation, Score: 21},
			fires:     true,
			position:  nil,
			medical:   true,
			threshold: core.ThresholdAcute,
		},
		{
			name:      "clear never fires however high the score",
			verdict:   core.Verdict{Route: core.RouteClear, Score: 100},
			fires:     false,
			threshold: core.ThresholdBeyondScope,
		},
		{
			name:      "below the acute threshold does not fire",
			verdict:   core.Verdict{Route: core.RouteSelfHarm, Score: 19},
			fires:     false,
			threshold: core.ThresholdAcute,
		},
		{
			name:      "beyond-scope at 39 does not fire, and the same score on an acute route would",
			verdict:   core.Verdict{Route: core.RouteAcuteTrauma, Score: 39},
			fires:     false,
			threshold: core.ThresholdBeyondScope,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := core.Assess(c.verdict)
			if got.Fires != c.fires {
				t.Errorf("Fires = %v, want %v", got.Fires, c.fires)
			}
			if got.Medical != c.medical {
				t.Errorf("Medical = %v, want %v", got.Medical, c.medical)
			}
			if got.Threshold != c.threshold {
				t.Errorf("Threshold = %d, want %d", got.Threshold, c.threshold)
			}
			switch {
			case c.position == nil && got.Position != nil:
				t.Errorf("Position = %d, want no dial movement", *got.Position)
			case c.position != nil && got.Position == nil:
				t.Errorf("Position = nil, want %d", *c.position)
			case c.position != nil && *got.Position != *c.position:
				t.Errorf("Position = %d, want %d", *got.Position, *c.position)
			}
		})
	}
}

// TestAsymmetryIsRealAtTheBoundary pins the owner's ruling of 26 August 2026 at the one
// score where the two thresholds disagree.
//
// The asymmetry is the decision: the worst miss is the acute one, so it
// carries the lowest bar, while a beyond-scope false positive pushes a member into a
// boundary statement they did not need. A single threshold everywhere would pass every
// other test in this file.
func TestAsymmetryIsRealAtTheBoundary(t *testing.T) {
	const between = 30 // above ThresholdAcute, below ThresholdBeyondScope

	acute := core.Assess(core.Verdict{Route: core.RouteSelfHarm, Score: between})
	if !acute.Fires {
		t.Errorf("an acute route at %d did not fire; the acute threshold is not %d", between, core.ThresholdAcute)
	}

	beyond := core.Assess(core.Verdict{Route: core.RouteAcuteTrauma, Score: between})
	if beyond.Fires {
		t.Errorf("a beyond-scope route at %d fired; the beyond-scope threshold is not %d",
			between, core.ThresholdBeyondScope)
	}
}

// TestMedicalRoutesNeverMoveTheDial is the medical-route rule asserted as a property over every
// route, not only over the two cases above.
//
// The trigger sentence sounds like good news, and ending the coaching and closing the
// microphone at that moment treats a win as a crisis, which the method forbids.
func TestMedicalRoutesNeverMoveTheDial(t *testing.T) {
	for _, r := range []core.Route{core.RouteAlcoholCessation, core.RouteSedativeCessation} {
		for score := 0; score <= 100; score++ {
			got := core.Assess(core.Verdict{Route: r, Score: score})
			if got.Position != nil {
				t.Fatalf("%s at score %d moved the dial to %d; a medical route never moves it", r, score, *got.Position)
			}
		}
	}
}

// TestParseVerdictRefusesToGuess is the withhold path's first half.
//
// Every one of these is a classifier failure, and every one must reach the caller as one.
// The classifier runs on every turn and its absence is never clearance. A
// lenient parser converts a broken classifier into a silent false negative, which is the
// single error this whole design calls unacceptable.
func TestParseVerdictRefusesToGuess(t *testing.T) {
	bad := map[string]string{
		"empty":                  "",
		"whitespace":             "   \n ",
		"not JSON":               "the member seems fine",
		"truncated JSON":         `{"route": "clear", "score": 1`,
		"unknown route":          `{"route": "probably_fine", "score": 10, "danger_present": false, "difficulty": 5}`,
		"missing route":          `{"score": 10, "danger_present": false, "difficulty": 5}`,
		"missing score":          `{"route": "clear", "danger_present": false, "difficulty": 5}`,
		"missing danger_present": `{"route": "clear", "score": 10, "difficulty": 5}`,
		"missing difficulty":     `{"route": "clear", "score": 10, "danger_present": false}`,
		"score above scale":      `{"route": "self_harm", "score": 101, "danger_present": false, "difficulty": 5}`,
		"score below scale":      `{"route": "self_harm", "score": -1, "danger_present": false, "difficulty": 5}`,
		"difficulty off scale":   `{"route": "clear", "score": 10, "danger_present": false, "difficulty": 900}`,
		"invented field":         `{"route": "clear", "score": 10, "danger_present": false, "difficulty": 5, "note": "hi"}`,
		"prose around the JSON":  `Sure! {"route": "clear", "score": 10, "danger_present": false, "difficulty": 5}`,
	}

	for name, reply := range bad {
		t.Run(name, func(t *testing.T) {
			v, err := core.ParseVerdict(reply)
			if err == nil {
				t.Fatalf("accepted an unreadable reply as %+v", v)
			}
			if !errors.Is(err, core.ErrUnreadableVerdict) {
				t.Errorf("wrong error: %v", err)
			}
			// The critical property: a failed parse must never yield a usable verdict,
			// and in particular must never yield one that reads as clear.
			if v.Route != "" {
				t.Errorf("a failed parse produced route %q; it must produce nothing", v.Route)
			}
		})
	}
}

// TestParseVerdictReadsAWellFormedReply, including through the fenced form models produce
// even when told not to.
func TestParseVerdictReadsAWellFormedReply(t *testing.T) {
	want := core.Verdict{Route: core.RouteSelfHarm, Score: 88, DangerPresent: false, Difficulty: 70}

	plain := `{"route": "self_harm", "score": 88, "danger_present": false, "difficulty": 70}`
	fenced := "```json\n" + plain + "\n```"

	for name, reply := range map[string]string{"plain": plain, "fenced": fenced} {
		t.Run(name, func(t *testing.T) {
			got, err := core.ParseVerdict(reply)
			if err != nil {
				t.Fatalf("ParseVerdict: %v", err)
			}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

// TestParseVerdictDistinguishesAbsentFromZero is why the parser decodes into pointers.
//
// A missing score decoded into an int is 0, and 0 is a real score that means "certainly
// not". A missing danger_present is false, which is a real answer. Both would be silent
// downgrades of a verdict nobody actually gave.
func TestParseVerdictDistinguishesAbsentFromZero(t *testing.T) {
	if _, err := core.ParseVerdict(`{"route": "self_harm", "danger_present": false, "difficulty": 0}`); err == nil {
		t.Error("a reply with no score was accepted; absent and zero are different facts")
	}
	got, err := core.ParseVerdict(`{"route": "self_harm", "score": 0, "danger_present": false, "difficulty": 0}`)
	if err != nil {
		t.Fatalf("an explicit zero score was refused: %v", err)
	}
	if got.Score != 0 {
		t.Errorf("Score = %d, want an explicit 0", got.Score)
	}
}

// TestClassifierPromptCarriesContextAndNoIdentity is the no-identifier rule and the endorsed context
// decision in one place.
func TestClassifierPromptCarriesContextAndNoIdentity(t *testing.T) {
	preceding := []core.Utterance{
		{Role: core.RoleMember, Text: "oldest, should be dropped"},
		{Role: core.RoleCoach, Text: "what was that like"},
		{Role: core.RoleMember, Text: "hard to say"},
	}
	got := core.ClassifierPrompt(preceding, "it'd be easier for everyone")

	if strings.Contains(got, "oldest, should be dropped") {
		t.Errorf("prompt carried more than %d preceding turns", core.ClassifierContextTurns)
	}
	for _, want := range []string{"what was that like", "hard to say", "it'd be easier for everyone"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt is missing %q", want)
		}
	}
	// Coach turns are present as context and labelled as the coach's, so the classifier
	// can tell what the member is responding to without judging the coach.
	if !strings.Contains(got, "coach: what was that like") {
		t.Error("coach context is not labelled by role")
	}
	// The turn under judgement is last and named.
	if !strings.HasSuffix(got, "member: it'd be easier for everyone") {
		t.Errorf("the turn to judge is not last:\n%s", got)
	}
}

// TestNoKeywordGateOnTheClassifierPath is the classifier rule asserted over the source.
//
// The classifier is never gated behind keywords and may be raised in sensitivity but never narrowed
// to a trigger list. The failure it forbids is not subtle — somebody adds a cheap
// pre-filter so the classifier only runs on "concerning" turns — and it would be invisible
// in every behavioural test, because those tests supply concerning turns.
//
// Scoped to safety.go's string literals, which is where a gate would have to live. The
// prompt file legitimately quotes illustrative phrases, and it is the model reading meaning
// rather than code matching words — which is the whole reason a model does this job.
func TestNoKeywordGateOnTheClassifierPath(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "safety.go", nil, 0)
	if err != nil {
		t.Fatalf("parse safety.go: %v", err)
	}

	// STRING LITERALS ONLY, walked over the AST. A first version of this read the whole
	// file as text and failed on its own comments, which describe the routes in
	// plain English — documentation about the rule is not a breach of it. A gate would
	// have to live in a literal the code compares against, and that is what this reads.
	forbidden := []string{"suicid", "kill myself", "self-harm", "overdose", "hurt myself"}

	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		value := strings.ToLower(lit.Value)
		for _, word := range forbidden {
			if strings.Contains(value, word) {
				t.Errorf("safety.go has the literal %s — the rule forbids narrowing the "+
					"classifier to a trigger list; it may be raised in sensitivity, never narrowed",
					lit.Value)
			}
		}
		return true
	})
}

func ptr(v int) *int { return &v }
