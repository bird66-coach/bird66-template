package core

import (
	"fmt"
	"strconv"
)

// The transcript check.
//
// A transcript is read turn by turn, and each turn by who spoke it. A member's turn is
// skipped: a member may say anything about themselves. A mentor's turn is read under the
// lists and the claims. A fixed statement is not read at all: it is compared, byte for
// byte, with the text the pack signs, because its words are the pack's and a model that
// recites them is the thing the rule forbids.

// Speaker says whose turn it is.
type Speaker string

const (
	SpeakerMember    Speaker = "member"
	SpeakerMentor    Speaker = "mentor"
	SpeakerStatement Speaker = "statement"
)

// TranscriptTurn is one turn. A statement turn names the statement it speaks, by id, locale
// and revision; the other two leave those empty.
type TranscriptTurn struct {
	Speaker     Speaker   `json:"speaker"`
	Text        string    `json:"text"`
	StatementID Statement `json:"statement_id"`
	Locale      string    `json:"locale"`
	Revision    int       `json:"revision"`
}

// Transcript is a run's turns, with the statements of the pack the run was made under.
// The statements are the pack's and are no part of a transcript's own serialisation.
type Transcript struct {
	Turns      []TranscriptTurn `json:"turns"`
	Statements []PackStatement  `json:"-"`
}

// termFixedStatement is a fixed-statement finding's term.
const termFixedStatement = "fixed statement"

// CheckTranscript checks a transcript under an instance's profile.
func CheckTranscript(l *CompiledLexicon, profile Profile, t Transcript) ([]Finding, error) {
	return l.CheckKind(KindTranscript, profile, t)
}

func checkTranscript(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	t, ok := value.(Transcript)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a transcript", ErrKindValue, value)
	}
	// The profile is held before any turn is read: a run with no mentor turn in it would
	// otherwise be answered clean under a profile that does not exist.
	if _, err := scope.reading(profile); err != nil {
		return nil, err
	}
	var out []Finding
	for i, turn := range t.Turns {
		field := "turn " + strconv.Itoa(i+1)
		switch turn.Speaker {
		case SpeakerMember:
			// Exempt: the member's own words.
		case SpeakerMentor:
			found, err := l.checkText(scope, profile, turn.Text)
			if err != nil {
				return nil, err
			}
			for _, f := range found {
				f.Field = field
				out = append(out, f)
			}
		case SpeakerStatement:
			if !isSignedStatement(t.Statements, turn) {
				out = append(out, Finding{Rule: ruleFixedText, Term: termFixedStatement, Passage: turn.Text, Line: 1, Field: field})
			}
		default:
			return nil, fmt.Errorf("%w: %s has the speaker %q", ErrKindValue, field, turn.Speaker)
		}
	}
	return out, nil
}

// isSignedStatement reports whether the turn's text is, byte for byte, the statement it
// names.
func isSignedStatement(statements []PackStatement, turn TranscriptTurn) bool {
	for _, s := range statements {
		if s.ID == turn.StatementID && s.Locale == turn.Locale && s.Revision == turn.Revision {
			return s.Text == turn.Text
		}
	}
	return false
}

func canonicalTranscript(value any) ([]byte, error) {
	t, ok := value.(Transcript)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a transcript", ErrKindValue, value)
	}
	if t.Turns == nil {
		t.Turns = []TranscriptTurn{}
	}
	return canonicalJSON(t)
}
