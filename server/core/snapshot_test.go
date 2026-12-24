package core

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestEveryContentPathReadsBack(t *testing.T) {
	for _, p := range ContentPaths() {
		if p.Kind == "" || p.Table == "" || p.Read == nil || len(p.Checks) == 0 {
			t.Errorf("%s lacks its kind, its table, its checks or its reader", p.Path)
			continue
		}
		if (p.Field == "") != (p.Kind == KindBusiness) {
			t.Errorf("%s names the field %q: every file names one but the business file, whose findings name their own", p.Path, p.Field)
		}
		first, _, _ := strings.Cut(p.Path, "/")
		table, ok := map[string]string{"configuration": TableConfiguration, "processor-terms": TableProcessorTerms}[first]
		if !ok {
			table = TableContent
		}
		if p.Table != table {
			t.Errorf("%s lives in %s, want %s", p.Path, p.Table, table)
		}
		value := valueFor(t, p.Kind, "Ben & Co <b>write</b> here")
		if p.Type == "image/jpeg" {
			value = BrandImage{Slot: p.Slot, Bytes: jpegOf(t, 2, 2)}
		}
		body, err := Canonical(p.Kind, value)
		if err != nil {
			t.Fatalf("%s: %v", p.Path, err)
		}
		back, err := p.Read(p, body)
		if err != nil {
			t.Errorf("%s does not read back: %v", p.Path, err)
			continue
		}
		if b, ok := back.(BrandImage); ok && b.Slot != p.Slot {
			t.Errorf("%s reads back into the slot %q", p.Path, b.Slot)
		}
		if again, err := Canonical(p.Kind, back); err != nil || !bytes.Equal(again, body) {
			t.Errorf("%s written again is %q, %v; want %q", p.Path, again, err, body)
		}
	}
}

func TestCheckSnapshotReadsEveryFile(t *testing.T) {
	l := compile(t, testLists())
	lesson := "See your " + "pro" + "gress through the three units."
	business, err := Canonical(KindBusiness, Business{Name: "Example Studio", Tagline: lesson})
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		PathIntendedPurpose: []byte(lesson + "\n"),
		PathBusiness:        business,
		PathProfile:         []byte(teachingFile),
		"branding/logo.png": pngOf(t, 2, 2),
	}
	found, ran, err := CheckSnapshot(l, ProfileWellbeing, files)
	if err != nil {
		t.Fatal(err)
	}
	type hit struct{ field, rule, passage string }
	var got []hit
	for _, f := range found {
		got = append(got, hit{f.Field, f.Rule, f.Passage})
	}
	if want := []hit{{"tagline", "CCR-11", lesson}, {"intended_purpose", "CCR-09", lesson}}; !slices.Equal(got, want) {
		t.Errorf("the findings are %+v, want %+v in path order", got, want)
	}
	if want := slices.Concat(Passed(KindBusiness, "lexicon", "contrast"), Passed(KindBrandImage, "shape"),
		Passed(KindProfile, "shape"), Passed(KindIntendedPurpose, "lexicon")); !reflect.DeepEqual(ran, want) {
		t.Errorf("the checks that ran are %+v, want %+v", ran, want)
	}
	if found, _, err := CheckSnapshot(l, ProfileTeaching, files); err != nil || len(found) != 0 {
		t.Errorf("under teaching: %+v, %v; want no finding", found, err)
	}

	for name, c := range map[string]struct {
		path, body string
		want       error
	}{
		"a path no kind owns":                  {"courses/one.json", "{}\n", ErrUnknownPath},
		"a business file that does not parse":  {PathBusiness, "{", ErrKindValue},
		"a business file with more after it":   {PathBusiness, "{}}{\"tagline\":\"" + lesson + "\"}", ErrKindValue},
		"a profile file that does not read":    {PathProfile, "{}\n", ErrKindValue},
		"an image that is none":                {"branding/logo.png", "no picture", ErrKindValue},
		"a file of records that does not read": {PathProcessorTerms, "{\n  \"records\": []\n}\n", ErrKindValue},
	} {
		with := map[string][]byte{PathIntendedPurpose: []byte("A place to practise.\n"), c.path: []byte(c.body)}
		if found, ran, err := CheckSnapshot(l, ProfileTeaching, with); !errors.Is(err, c.want) || found != nil || ran != nil {
			t.Errorf("%s: %+v, %+v, %v; want %v", name, found, ran, err, c.want)
		}
	}
	if _, _, err := CheckSnapshot(nil, ProfileTeaching, nil); !errors.Is(err, ErrLexicon) {
		t.Errorf("with no lexicon: %v, want ErrLexicon", err)
	}
	if found, ran, err := CheckSnapshot(l, ProfileTeaching, nil); err != nil || len(found)+len(ran) != 0 {
		t.Errorf("a snapshot of no file: %+v, %+v, %v", found, ran, err)
	}
}
