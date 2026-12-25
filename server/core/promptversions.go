package core

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// The system prompt's version identifiers (story 1.11, decision 25).
//
// The policy names "system prompts" as product definition ledger content, so each
// versioned prompt text carries a dated identifier in ThresholdsVersion's pattern —
// IDENTITY ONLY. Block A carries none since story 1.2: it is one constant, held in place
// by seamcheck assertion 17, and nothing pins, ledgers or reads an identifier for it
// (story 1.2, decisions 3 and 4).
//
// # The discipline, and the test that holds it
//
// Bump an identifier in the same commit as any change to the text it names, never
// separately — 1.4 ruling 1's rule for the thresholds, applied here. TestPromptBlockVersionsPinTheirText
// hashes each block's text against its identifier, so a text change without a bump fails
// the build, and a bump without a re-pin fails it too. The ledger that recorded these
// identifiers left with the old migration chain at story 1.3; nothing records them now.
//
// The dates are the dates the wording was decided, as ThresholdsVersion's is: the dial
// posture gained its no-questions sentence on the owner's ruling of 3 September 2026, the
// practice limb lost its reference to a method on 28 September (story 1.2), and the
// first-meeting form is story 1.7's of 1 September.
//
// Why not a git SHA: it proves the file, not the artifact — a comment edit moves it. Why
// not a content hash alone: no human-readable lineage. Why not a database row: prompt.go's
// own rule that a prompt assembled from mutable rows is a prompt that can be changed
// without a version.
const (
	// PersonaFrameVersion names the fixed words before and after the operator's persona and
	// manner. What stands between them is content, and carries its revision's identifier.
	PersonaFrameVersion = "persona-frame-2026-12-25"

	// DialPostureVersion names the dial's posture wording in Block B: the shared
	// modifier and position 1's addition together, because DialBlock renders them as one.
	DialPostureVersion = "dial-posture-2026-09-03"

	// PracticeLimbVersion names Block B's practice limb — the fixed wording around the
	// script ids it is given, which is the only part of it that is prompt content.
	// 2026-09-28: "in the method's own words" cut (story 1.2, decision 18).
	PracticeLimbVersion = "practice-limb-2026-09-28"

	// BriefingFormVersion names Block C's first-meeting form, which every member gets
	// until the record exists (story 1.2, decision 5).
	BriefingFormVersion = "briefing-form-2026-09-01"
)

// PromptBlockVersions is the four identifiers as one line, in block order.
func PromptBlockVersions() string {
	return strings.Join([]string{
		PersonaFrameVersion, DialPostureVersion, PracticeLimbVersion, BriefingFormVersion,
	}, " ")
}

// PromptBlockTexts is the text each identifier names, keyed by identifier, so the pin
// test reads the same bytes this package assembles from.
//
// The practice limb is rendered for one fixed id, and the persona's frame round two fixed
// texts: the wording is the artifact, and what it carries is not.
func PromptBlockTexts() map[string]string {
	return map[string]string{
		PersonaFrameVersion: personaBlock(promptTextsPersona, promptTextsManner),
		DialPostureVersion:  DialBlock(1) + "\n---\n" + DialBlock(2),
		PracticeLimbVersion: practiceLimb([]string{"example-practice"}),
		BriefingFormVersion: briefingBlock(),
	}
}

// Digest is the SHA-256 of a block's text, hex-encoded: the value the pin test holds.
func Digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
