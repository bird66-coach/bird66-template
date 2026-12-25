package core

import (
	"crypto/sha256"
	"encoding/hex"
)

// The front door: what a member passes before a first session (FR-54; CCR-01, CCR-06 to
// CCR-09, CCR-26). Its steps, what is left of them for one member, the versions they are
// recorded with, and the texts that are the scaffold's own and no operator's (FR-35).

// Step is one sheet of the front door.
type Step string

const (
	StepDisclosure  Step = "disclosure"
	StepTerms       Step = "terms"
	StepAdultsOnly  Step = "adults_only"
	StepSuitability Step = "suitability"
)

// frontDoorSteps is every step, in the order they are shown. A story that adds a step adds it
// here.
var frontDoorSteps = []Step{StepDisclosure, StepTerms, StepAdultsOnly, StepSuitability}

// The front door's events, as the event log names them, and the modality of a disclosure given
// in text. The adults-only sheet has no event of its own.
const (
	EventDisclosure  = "disclosure"
	EventTerms       = "terms"
	EventAttestation = "attestation"

	ModalityText = "text"
)

// ConsentMemberTerms is the kind of a consent record that says a member accepted the member
// terms.
const ConsentMemberTerms = "member_terms"

// Event is the event a step is recorded as, or empty for the step that records none.
func (s Step) Event() string {
	switch s {
	case StepDisclosure:
		return EventDisclosure
	case StepTerms:
		return EventTerms
	case StepSuitability:
		return EventAttestation
	}
	return ""
}

// IsStep reports whether a word is a step's.
func IsStep(word string) bool {
	for _, s := range frontDoorSteps {
		if string(s) == word {
			return true
		}
	}
	return false
}

// StepVersions is a version for each step.
type StepVersions map[Step]string

// FrontDoorLeft is the steps a member still has to pass, in order. recorded is the newest
// version the log holds of each step's event for them, passed the steps of the run in hand
// with the versions they were passed with, and current the versions shown now.
//
// The attestation is the last event, so a member without one has never finished: nothing they
// were recorded with counts, and they start at the first step. A member who has finished once is
// asked again for the terms and for the attestation, each when it has changed, and for nothing
// else: every session shows the disclosure.
func FrontDoorLeft(recorded, passed, current StepVersions) []Step {
	finished := recorded[StepSuitability] != ""
	var left []Step
	for _, s := range frontDoorSteps {
		done := passed.has(s, current)
		if finished {
			done = done || recorded.has(s, current) || s == StepDisclosure || s == StepAdultsOnly
		}
		if !done {
			left = append(left, s)
		}
	}
	return left
}

// has reports whether the step stands in v at the version it has now.
func (v StepVersions) has(s Step, current StepVersions) bool {
	return v[s] != "" && v[s] == current[s]
}

// FrontDoorNext is the first step that is left, and whether there is one.
func FrontDoorNext(recorded, passed, current StepVersions) (Step, bool) {
	left := FrontDoorLeft(recorded, passed, current)
	if len(left) == 0 {
		return "", false
	}
	return left[0], true
}

// FrontDoorPassed is how many steps of a run still stand at the version shown now.
func FrontDoorPassed(passed, current StepVersions) int {
	n := 0
	for _, s := range frontDoorSteps {
		if passed.has(s, current) {
			n++
		}
	}
	return n
}

// TextVersion names a text by its content: the SHA-256, in lowercase hex, of its parts, each
// behind its length, so that no two lists of parts run into each other.
func TextVersion(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		var n [8]byte // the length, its greatest byte first
		for i, left := len(n)-1, uint64(len(p)); i >= 0; i, left = i-1, left>>8 {
			n[i] = byte(left)
		}
		h.Write(n[:])
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// FixedText is a text of the scaffold's own that a member reads: a heading, and a body whose
// paragraphs stand apart by an empty line.
type FixedText struct{ Heading, Body string }

// Version is the text's.
func (t FixedText) Version() string { return TextVersion(t.Heading, t.Body) }

// Disclosure is the AI disclosure (CCR-01, CCR-06). An operator can neither change it nor
// switch it off.
func Disclosure() FixedText {
	return FixedText{
		Heading: "You are talking with an AI",
		Body: "This mentor is an artificial intelligence. It is not a person, and it never becomes one during a session.\n\n" +
			"The voice is synthetic. A computer makes it.",
	}
}

// AdultsOnly is the adults-only and minor-suitability statement (CCR-07).
func AdultsOnly() FixedText {
	return FixedText{
		Heading: "For adults only",
		Body: "This service is for people aged 18 and over. It may not be suitable for some minors.\n\n" +
			"If you are under 18, please stop here.",
	}
}

// NoticeAddition begins the section of the privacy notice that the instance writes itself,
// below the operator's own text. PrivacyOptions follows its body.
func NoticeAddition() FixedText {
	return FixedText{
		Heading: "What this service adds",
		Body:    "You talk with an AI, and its voice is synthetic. A computer makes it.",
	}
}

// TermsVersion is the version of the terms sheet. The sheet shows the intended-purpose
// statement word for word above the member terms (CCR-09), and a member accepts the terms as
// they stand under it, so a change of either is a new version.
func TermsVersion(purpose, terms string) string { return TextVersion(purpose, terms) }

// SuitabilityVersion is the version of the suitability statement.
func SuitabilityVersion(statement string) string { return TextVersion(statement) }
