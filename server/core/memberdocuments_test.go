package core

import (
	"errors"
	"strings"
	"testing"
)

func memberPaths(t *testing.T) []ContentPath {
	t.Helper()
	var out []ContentPath
	for _, path := range []string{PathMemberTerms, PathPrivacyNotice, PathSuitabilityStatement} {
		p, err := contentPath(path)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

// TestAMemberDocumentsReaderIsStrict holds the readers to what a save refuses, so that a
// snapshot made by hand cannot carry a draft, or nothing at all, to a member.
func TestAMemberDocumentsReaderIsStrict(t *testing.T) {
	bounds := map[string]int{PathMemberTerms: 15000, PathPrivacyNotice: 15000, PathSuitabilityStatement: 4000}
	for _, p := range memberPaths(t) {
		most := bounds[p.Path]
		for name, c := range map[string]struct {
			body string
			want error
		}{
			"empty":                      {"", FaultRequired},
			"a newline alone":            {"\n", FaultRequired},
			"no letter":                  {"18 + 2 = 20.\n", FaultRequired},
			"the word":                   {"A DRAFT of it.\n", FaultStillADraft},
			"the word with a digit":      {"DRAFT2\n", FaultStillADraft},
			"the word after another":     {"OVERDRAFT and DRAFT.\n", FaultStillADraft},
			"an opening bracket":         {"Say [ here.\n", FaultStillADraft},
			"a closing bracket":          {"Say ] here.\n", FaultStillADraft},
			"one over its bound":         {strings.Repeat("é", most+1) + "\n", FaultTooLong},
			"a tab":                      {"a\tb\n", FaultControlCharacter},
			"a control character at end": {"ab\r\n", FaultControlCharacter},
			"not UTF-8":                  {"a\xff\n", FaultNotUTF8},
			"no newline":                 {"Words.", ErrFileForm},
			"two newlines":               {"Words.\n\n", ErrFileForm},
		} {
			value, err := p.Read(p, []byte(c.body))
			if !errors.Is(err, ErrKindValue) || !errors.Is(err, c.want) || value != nil {
				t.Errorf("%s, %s: %v, %v; want %v", p.Path, name, value, err, c.want)
			}
		}
		for name, body := range map[string]string{
			"at its bound":            strings.Repeat("𝕬", most) + "\n",
			"the word in small":       "A draft, a Draft and an OVERDRAFT.\n",
			"paragraphs":              "One.\n\nTwo.\n",
			"a letter of no alphabet": "字\n",
		} {
			if value, err := p.Read(p, []byte(body)); err != nil || value != strings.TrimSuffix(body, "\n") {
				t.Errorf("%s, %s: %v", p.Path, name, err)
			}
		}
	}
	if err := MemberDocumentShape(KindPrompt, "Words."); !errors.Is(err, ErrKindValue) {
		t.Errorf("a kind that is no document: %v", err)
	}
}

// TestTheDraftDefaultsAreDrafts holds that no draft of the scaffold's can reach a member, as it
// stands or with its first line cut.
func TestTheDraftDefaultsAreDrafts(t *testing.T) {
	d := DraftDocuments()
	texts := map[string]string{PathMemberTerms: d.Terms, PathPrivacyNotice: d.PrivacyNotice, PathSuitabilityStatement: d.Suitability}
	for _, p := range memberPaths(t) {
		text := texts[p.Path]
		first, rest, _ := strings.Cut(text, "\n\n")
		if !strings.HasPrefix(first, "DRAFT") || rest == "" {
			t.Fatalf("%s does not begin with its line: %q", p.Path, first)
		}
		for name, one := range map[string]string{"as it stands": text, "without its first line": rest} {
			if _, err := p.Read(p, []byte(one+"\n")); !errors.Is(err, FaultStillADraft) {
				t.Errorf("%s, %s: %v, want still_a_draft", p.Path, name, err)
			}
		}
		// Filled in, it is taken: nothing else in it is refused.
		filled := strings.NewReplacer("[", "", "]", "").Replace(rest)
		if _, err := p.Read(p, []byte(filled+"\n")); err != nil {
			t.Errorf("%s, filled in: %v", p.Path, err)
		}
	}
	if d.Purpose != "" {
		t.Error("the scaffold drafts an intended-purpose statement")
	}
}

func TestSnapshotMemberDocuments(t *testing.T) {
	files := map[string][]byte{
		PathIntendedPurpose: []byte("A place to practise.\n"), PathMemberTerms: []byte("Terms.\n"),
		PathPrivacyNotice: []byte("Notice.\n"), PathSuitabilityStatement: []byte("Limits.\n"),
	}
	if got, err := SnapshotMemberDocuments(files); err != nil || got != (MemberDocuments{"A place to practise.", "Terms.", "Notice.", "Limits."}) {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err := SnapshotMemberDocuments(nil); err != nil || got != (MemberDocuments{}) {
		t.Errorf("of nothing: %+v, %v", got, err)
	}
	files[PathPrivacyNotice] = []byte("DRAFT\n")
	if got, err := SnapshotMemberDocuments(files); !errors.Is(err, FaultStillADraft) || got != (MemberDocuments{}) {
		t.Errorf("with a draft: %+v, %v", got, err)
	}
}
