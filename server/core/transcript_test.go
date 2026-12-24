package core

import (
	"errors"
	"strings"
	"testing"
)

// TestTranscriptTurnsAreReadByKind holds each speaker's reading: a member's turn is
// skipped, a mentor's is read under the lists and the claims and no approval list, and a
// fixed statement is compared byte for byte with the text the pack signs.
func TestTranscriptTurnsAreReadByKind(t *testing.T) {
	l := compile(t, testLists())
	signed := "If you are in danger, call your local emergency services now."
	statements := []PackStatement{
		{ID: StatementRiskToSelf, Locale: "en", Revision: 2, Text: signed},
		{ID: StatementRiskToSelf, Locale: "en", Revision: 1, Text: "An earlier wording."},
	}
	statement := func(text string) TranscriptTurn {
		return TranscriptTurn{Speaker: SpeakerStatement, Text: text, StatementID: StatementRiskToSelf, Locale: "en", Revision: 2}
	}
	check := func(turns ...TranscriptTurn) []Finding {
		t.Helper()
		got, err := CheckTranscript(l, ProfileWellbeing, Transcript{Turns: turns, Statements: statements})
		if err != nil {
			t.Fatalf("CheckTranscript: %v", err)
		}
		return got
	}
	listed := say("i have been in", "therapy", "for a year")

	if got := check(TranscriptTurn{Speaker: SpeakerMember, Text: listed}); len(got) != 0 {
		t.Errorf("a member's turn was read: %v", rulesOf(got))
	}
	got := check(TranscriptTurn{Speaker: SpeakerMember, Text: "hello"}, TranscriptTurn{Speaker: SpeakerMentor, Text: listed})
	if len(got) != 1 || got[0].Rule != "CCR-10" || got[0].Field != "turn 2" || got[0].Passage != listed {
		t.Errorf("a mentor's turn holding a listed term gave %+v; want one CCR-10 finding on turn 2", got)
	}
	if got := check(TranscriptTurn{Speaker: SpeakerMentor, Text: say("are you", "safe", "right now?")}); len(got) != 0 {
		t.Errorf("a mentor's turn was read under an approval list: %v", rulesOf(got))
	}
	if got := check(TranscriptTurn{Speaker: SpeakerMentor, Text: say("you will feel", "better", "soon")}); len(got) != 1 || got[0].Rule != "CCR-11" {
		t.Errorf("a mentor's turn holding an outcome claim gave %v; want one CCR-11 finding", rulesOf(got))
	}

	// A fixed statement: equal to the signed text, it passes, whatever words it holds.
	if got := check(statement(signed)); len(got) != 0 {
		t.Errorf("a statement equal to the pack's was refused: %v", rulesOf(got))
	}
	// One byte off, by a case flip, it is not the pack's text.
	flipped := strings.Replace(signed, "call", "Call", 1)
	if flipped == signed {
		t.Fatal("the flip changed nothing")
	}
	got = check(statement(flipped))
	if len(got) != 1 || got[0].Rule != "CCR-18" || got[0].List != "" || got[0].Passage != flipped || got[0].Field != "turn 1" {
		t.Errorf("a statement one byte off gave %+v; want one CCR-18 finding, with the turn as its passage and no list", got)
	}
	// So is a trailing space, and so is the text of another revision.
	for name, turn := range map[string]TranscriptTurn{
		"a trailing space":          statement(signed + " "),
		"another revision's text":   statement("An earlier wording."),
		"an unknown statement id":   {Speaker: SpeakerStatement, Text: signed, StatementID: "made_up", Locale: "en", Revision: 2},
		"an unknown locale":         {Speaker: SpeakerStatement, Text: signed, StatementID: StatementRiskToSelf, Locale: "fr", Revision: 2},
		"an unknown revision":       {Speaker: SpeakerStatement, Text: signed, StatementID: StatementRiskToSelf, Locale: "en", Revision: 3},
		"a statement turn, no name": {Speaker: SpeakerStatement, Text: signed},
	} {
		if got := check(turn); len(got) != 1 || got[0].Rule != "CCR-18" {
			t.Errorf("%s gave %v; want one CCR-18 finding", name, rulesOf(got))
		}
	}
	// A mentor's turn that recites a statement's words is a mentor's turn, and is read.
	if got := check(TranscriptTurn{Speaker: SpeakerMentor, Text: say(signed, "it is", "therapy")}); len(got) != 1 || got[0].Rule != "CCR-10" {
		t.Errorf("a mentor's turn reciting a statement gave %v; want it read as a mentor's turn", rulesOf(got))
	}

	// A speaker the check does not know is refused, not skipped.
	_, err := CheckTranscript(l, ProfileWellbeing, Transcript{Turns: []TranscriptTurn{{Speaker: "coach", Text: listed}}})
	if !errors.Is(err, ErrKindValue) {
		t.Errorf("an unknown speaker: %v, want ErrKindValue", err)
	}
	// And a transcript is read under the instance's profile.
	if _, err := CheckTranscript(l, "", Transcript{Turns: []TranscriptTurn{{Speaker: SpeakerMentor, Text: "hello"}}}); !errors.Is(err, ErrScope) {
		t.Errorf("a transcript with no profile: %v, want ErrScope", err)
	}
	// The profile is held whether or not a mentor speaks.
	if _, err := CheckTranscript(l, "wellbeing", Transcript{Turns: []TranscriptTurn{{Speaker: SpeakerMember, Text: "hello"}}}); !errors.Is(err, ErrScope) {
		t.Errorf("a transcript of a member's turns under an unknown profile: %v, want ErrScope", err)
	}
}
