package core

import (
	"errors"
	"testing"
)

// The stored forms, written out: the two names read backwards, and a test that built them
// from the constants would not see the two exchanged.
const (
	teachingFile  = "{\n  \"schema\": {\n    \"profile\": \"core\"\n  }\n}\n"
	wellbeingFile = "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  },\n  \"course_position\": \"hidden\"\n}\n"
	shownFile     = "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  },\n  \"course_position\": \"shown\"\n}\n"
)

func TestTheProfileFormIsPinned(t *testing.T) {
	for want, s := range map[string]ProfileSetting{
		teachingFile:  {Profile: ProfileTeaching},
		wellbeingFile: {Profile: ProfileWellbeing, CoursePosition: PositionHidden},
		shownFile:     {Profile: ProfileWellbeing, CoursePosition: PositionShown},
	} {
		got, err := Canonical(KindProfile, s)
		if err != nil || string(got) != want {
			t.Errorf("%+v is stored as %q, %v; want %q", s, got, err, want)
		}
		if back, err := ParseProfile([]byte(want)); err != nil || back != s {
			t.Errorf("%q reads back as %+v, %v; want %+v", want, back, err, s)
		}
	}
	for _, s := range []ProfileSetting{
		{}, {Profile: "wellbeing"}, {CoursePosition: PositionShown}, {Profile: ProfileWellbeing},
		{Profile: ProfileWellbeing, CoursePosition: "maybe"}, {Profile: ProfileTeaching, CoursePosition: PositionShown},
	} {
		if got, err := Canonical(KindProfile, s); !errors.Is(err, ErrKindValue) || s.Valid() {
			t.Errorf("%+v is stored as %q, %v; want ErrKindValue", s, got, err)
		}
		if _, err := compile(t, testLists()).CheckKind(KindProfile, ProfileTeaching, s); !errors.Is(err, ErrKindValue) {
			t.Errorf("the check of %+v: %v, want ErrKindValue", s, err)
		}
	}

	// The two choices by their stored words.
	for name, want := range map[string]ProfileSetting{
		"core": {Profile: ProfileTeaching}, "teaching_profile": {Profile: ProfileWellbeing, CoursePosition: PositionHidden},
	} {
		if got, err := ChooseProfile(name); err != nil || got != want {
			t.Errorf("choosing %q gives %+v, %v; want %+v", name, got, err, want)
		}
	}
	for _, name := range []string{"", "Core", "core ", "teaching", "wellbeing"} {
		if got, err := ChooseProfile(name); !errors.Is(err, FaultNotAProfile) || got != (ProfileSetting{}) {
			t.Errorf("choosing %q gives %+v, %v; want FaultNotAProfile", name, got, err)
		}
	}
	for _, word := range []string{"hidden", "shown"} {
		if got, err := ChoosePosition(word); err != nil || string(got) != word {
			t.Errorf("choosing %q gives %q, %v", word, got, err)
		}
	}
	for _, word := range []string{"", "true", "Shown"} {
		if got, err := ChoosePosition(word); !errors.Is(err, FaultNotAPositionChoice) || got != "" {
			t.Errorf("choosing %q gives %q, %v; want FaultNotAPositionChoice", word, got, err)
		}
	}
}

func TestTheProfileReaderIsStrict(t *testing.T) {
	for name, body := range map[string]string{
		"nothing":                         "",
		"not JSON":                        "core",
		"null":                            "null\n",
		"an empty object":                 "{}\n",
		"no profile":                      "{\n  \"schema\": {}\n}\n",
		"a third profile":                 "{\n  \"schema\": {\n    \"profile\": \"wellbeing\"\n  }\n}\n",
		"an unknown key":                  "{\n  \"schema\": {\n    \"profile\": \"core\"\n  },\n  \"market\": \"AU\"\n}\n",
		"an unknown key beside it":        "{\n  \"schema\": {\n    \"profile\": \"core\",\n    \"version\": 1\n  }\n}\n",
		"wellbeing with no position":      "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  }\n}\n",
		"teaching with a position":        "{\n  \"schema\": {\n    \"profile\": \"core\"\n  },\n  \"course_position\": \"shown\"\n}\n",
		"teaching with an empty position": "{\n  \"schema\": {\n    \"profile\": \"core\"\n  },\n  \"course_position\": \"\"\n}\n",
		"a third position":                "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  },\n  \"course_position\": \"maybe\"\n}\n",
		"a repeated key":                  "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\",\n    \"profile\": \"core\"\n  }\n}\n",
		"more after it":                   teachingFile + teachingFile,
		"a space after it":                teachingFile + " ",
		"no newline":                      teachingFile[:len(teachingFile)-1],
		"on one line":                     `{"schema":{"profile":"core"}}` + "\n",
		"a key in another case":           "{\n  \"schema\": {\n    \"Profile\": \"core\"\n  }\n}\n",
	} {
		if got, err := ParseProfile([]byte(body)); !errors.Is(err, ErrKindValue) || got != (ProfileSetting{}) {
			t.Errorf("%s: %+v, %v; want ErrKindValue and no setting", name, got, err)
		}
		if _, chosen, err := SnapshotProfile(map[string][]byte{PathProfile: []byte(body)}); err == nil || chosen {
			t.Errorf("%s: the snapshot's profile is chosen %v, %v; want an error", name, chosen, err)
		}
	}
	if got, chosen, err := SnapshotProfile(map[string][]byte{PathBusiness: nil}); err != nil || chosen || got != (ProfileSetting{}) {
		t.Errorf("a snapshot with no profile file: %+v, %v, %v; want none and no error", got, chosen, err)
	}
	if got, chosen, err := SnapshotProfile(map[string][]byte{PathProfile: []byte(shownFile)}); err != nil || !chosen || got.CoursePosition != PositionShown {
		t.Errorf("a snapshot with one: %+v, %v, %v", got, chosen, err)
	}
}

func TestShowsCoursePosition(t *testing.T) {
	for s, want := range map[ProfileSetting]bool{
		{Profile: ProfileTeaching}:                                  true,
		{Profile: ProfileWellbeing, CoursePosition: PositionHidden}: false,
		{Profile: ProfileWellbeing, CoursePosition: PositionShown}:  true,
		{}: false,
	} {
		if got := s.ShowsCoursePosition(); got != want {
			t.Errorf("%+v shows the course position: %v, want %v", s, got, want)
		}
	}
}
