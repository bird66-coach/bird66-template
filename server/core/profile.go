package core

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// The profile kind: which of the two requirement profiles an instance runs under, and what
// an operator of a wellbeing instance has chosen about the course position.

// KindProfile is a ProfileSetting.
const KindProfile Kind = "profile"

// The profile kind's two fields.
const (
	FieldProfile        = "profile"
	FieldCoursePosition = "course_position"
)

// CoursePosition is a wellbeing operator's choice whether members see which units they have
// completed. A teaching instance has no such choice: there it is always shown, and the
// setting holds none.
type CoursePosition string

const (
	PositionHidden CoursePosition = "hidden"
	PositionShown  CoursePosition = "shown"
)

// ProfileSetting is an instance's profile as it is stored. CoursePosition is set exactly
// when the profile is wellbeing. The zero value is no profile chosen, and is not stored.
type ProfileSetting struct {
	Profile        Profile
	CoursePosition CoursePosition
}

// ChooseProfile is the setting a profile starts at, by its stored name: under wellbeing the
// course position is hidden until the operator chooses to show it. Any other name, the empty
// one included, is FaultNotAProfile.
func ChooseProfile(name string) (ProfileSetting, error) {
	switch Profile(name) {
	case ProfileTeaching:
		return ProfileSetting{Profile: ProfileTeaching}, nil
	case ProfileWellbeing:
		return ProfileSetting{Profile: ProfileWellbeing, CoursePosition: PositionHidden}, nil
	}
	return ProfileSetting{}, FaultNotAProfile
}

// ChoosePosition is the course position by its stored word. Any other, the empty one
// included, is FaultNotAPositionChoice.
func ChoosePosition(word string) (CoursePosition, error) {
	if p := CoursePosition(word); p == PositionHidden || p == PositionShown {
		return p, nil
	}
	return "", FaultNotAPositionChoice
}

// Valid reports whether the setting is one that may be stored.
func (s ProfileSetting) Valid() bool {
	switch s.Profile {
	case ProfileTeaching:
		return s.CoursePosition == ""
	case ProfileWellbeing:
		return s.CoursePosition == PositionHidden || s.CoursePosition == PositionShown
	}
	return false
}

// ShowsCoursePosition reports whether members see which units they have completed: always
// under teaching, and under wellbeing only when the operator chose it. It is the one place
// the rule is read.
func (s ProfileSetting) ShowsCoursePosition() bool {
	return s.Profile == ProfileTeaching || (s.Profile == ProfileWellbeing && s.CoursePosition == PositionShown)
}

// profileFile is the stored form. schema.profile is the requirement set's own key.
type profileFile struct {
	Schema struct {
		Profile Profile `json:"profile"`
	} `json:"schema"`
	CoursePosition CoursePosition `json:"course_position,omitempty"`
}

func profileValue(value any) (ProfileSetting, error) {
	s, ok := value.(ProfileSetting)
	if !ok {
		return ProfileSetting{}, fmt.Errorf("%w: %T is not a profile setting", ErrKindValue, value)
	}
	if !s.Valid() {
		return ProfileSetting{}, fmt.Errorf("%w: a profile setting that may not be stored", ErrKindValue)
	}
	return s, nil
}

// checkProfile holds the setting to its closed words. There is no text in it for the lexicon
// to read, so it returns an error or nothing, and never a finding.
func checkProfile(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := profileValue(value)
	return nil, err
}

func canonicalProfile(value any) ([]byte, error) {
	s, err := profileValue(value)
	if err != nil {
		return nil, err
	}
	var f profileFile
	f.Schema.Profile, f.CoursePosition = s.Profile, s.CoursePosition
	return canonicalJSON(f)
}

// ParseProfile reads a stored profile file back. It takes the canonical bytes of a valid
// setting and nothing else: a file that says anything another way is not guessed at, since
// the profile decides what every other check reads.
func ParseProfile(body []byte) (ProfileSetting, error) {
	refused := fmt.Errorf("%w: a profile file that does not read", ErrKindValue)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var f profileFile
	if err := dec.Decode(&f); err != nil {
		return ProfileSetting{}, refused
	}
	s := ProfileSetting{Profile: f.Schema.Profile, CoursePosition: f.CoursePosition}
	again, err := canonicalProfile(s)
	if err != nil || !bytes.Equal(again, body) {
		return ProfileSetting{}, refused // what follows the value, a repeated key and an empty one fall here
	}
	return s, nil
}

func readProfile(_ ContentPath, body []byte) (any, error) { return ParseProfile(body) }
