package core

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTheAssembledPromptHash(t *testing.T) {
	a, b, d := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("d", 64)
	const template = "one-2026-01-01 two-2026-01-02"
	const want = "0d04b472ee0baffce72c1c491ec6d68763b4bd03f0d3ee830582c7224af018b5"
	got, err := AssembledPromptHash(a, b, template, d)
	if err != nil || got != want {
		t.Fatalf("the hash is %s, %v; want %s", got, err, want)
	}
	c := strings.Repeat("c", 64)
	seen := map[string]string{got: "the vector"}
	for name, parts := range map[string][4]string{
		"the content":  {c, b, template, d},
		"the pack":     {a, c, template, d},
		"the template": {a, b, template + "x", d},
		"the build":    {a, b, template, c},
	} {
		h, err := AssembledPromptHash(parts[0], parts[1], parts[2], parts[3])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if other, ok := seen[h]; ok {
			t.Errorf("%s changed and the hash is still that of %s", name, other)
		}
		seen[h] = name
	}
	for name, parts := range map[string][4]string{
		"no content":              {"", b, template, d},
		"a content in upper case": {strings.ToUpper(a), b, template, d},
		"a short pack":            {a, b[:63], template, d},
		"no template":             {a, b, "", d},
		"a template of two lines": {a, b, "one\nbuild x", d},
		"the build none":          {a, b, template, "none"},
	} {
		h, err := AssembledPromptHash(parts[0], parts[1], parts[2], parts[3])
		if h != "" || !errors.Is(err, ErrAssembledPart) {
			t.Errorf("%s: %q, %v; want ErrAssembledPart", name, h, err)
		}
	}
}

// snapshotOf makes a snapshot whose parts hold together.
func snapshotOf(t *testing.T, parent string, bodies map[string][]byte) Snapshot {
	t.Helper()
	s := Snapshot{ParentID: parent, Bodies: bodies}
	for path, body := range bodies {
		s.Files = append(s.Files, SnapshotFile{Path: path, SHA256: HashOf(body)})
	}
	var err error
	if s.ContentHash, err = ContentHash(s.Files); err != nil {
		t.Fatal(err)
	}
	if s.RevisionID, err = RevisionID(parent, s.Files); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerifySnapshot(t *testing.T) {
	parent := strings.Repeat("0", 64)
	good := func() Snapshot {
		return snapshotOf(t, parent, map[string][]byte{"a.txt": []byte("one\n"), "b/c.txt": []byte("two\n")})
	}
	s := good()
	m, err := VerifySnapshot(s)
	if err != nil || HashOf(m) != s.RevisionID {
		t.Fatalf("a good snapshot: %v", err)
	}
	for name, change := range map[string]func(*Snapshot){
		"a changed byte":         func(s *Snapshot) { s.Bodies["a.txt"] = []byte("One\n") },
		"a changed hash":         func(s *Snapshot) { s.Files[0].SHA256 = HashOf([]byte("x")) },
		"a byte and its hash":    func(s *Snapshot) { s.Files[0].SHA256 = HashOf([]byte("x")); s.Bodies[s.Files[0].Path] = []byte("x") },
		"a file added":           func(s *Snapshot) { s.Bodies["d.txt"] = nil },
		"a file missing":         func(s *Snapshot) { delete(s.Bodies, "a.txt") },
		"a file twice":           func(s *Snapshot) { s.Files = append(s.Files, s.Files[0]); s.Bodies["d.txt"] = nil },
		"another parent":         func(s *Snapshot) { s.ParentID = strings.Repeat("1", 64) },
		"another identifier":     func(s *Snapshot) { s.RevisionID = strings.Repeat("1", 64) },
		"another content hash":   func(s *Snapshot) { s.ContentHash = strings.Repeat("1", 64) },
		"a stored manifest.json": func(s *Snapshot) { *s = snapshotOf(t, parent, map[string][]byte{ManifestPath: []byte("x")}) },
	} {
		s := good()
		change(&s)
		if m, err := VerifySnapshot(s); m != nil || !errors.Is(err, ErrSnapshotIntegrity) {
			t.Errorf("%s: %v, want ErrSnapshotIntegrity", name, err)
		}
	}
	if _, err := VerifySnapshot(snapshotOf(t, "", nil)); err != nil {
		t.Errorf("a snapshot of no file: %v", err)
	}

	gotParent, files, err := ParseManifest(m)
	if err != nil || gotParent != parent || len(files) != 2 {
		t.Errorf("the manifest reads back as %q, %v, %v", gotParent, files, err)
	}
	for name, body := range map[string]string{
		"not JSON":        "x",
		"another key":     strings.Replace(string(m), `"parent"`, `"extra": 1, "parent"`, 1),
		"another version": strings.Replace(string(m), `"manifest_version": 1`, `"manifest_version": 2`, 1),
		"another layout":  strings.Replace(string(m), "\n  ", "\n", 1),
		"more after it":   string(m) + "{}\n",
	} {
		if _, _, err := ParseManifest([]byte(body)); !errors.Is(err, ErrSnapshotIntegrity) {
			t.Errorf("a manifest, %s: %v, want ErrSnapshotIntegrity", name, err)
		}
	}
}

func TestEveryContentPathReadsBack(t *testing.T) {
	for _, p := range ContentPaths() {
		if p.Kind == "" || p.Table == "" || p.Read == nil || len(p.Checks) == 0 {
			t.Errorf("%s lacks its kind, its table, its checks or its reader", p.Path)
			continue
		}
		if (p.Field == "") != (p.Kind == KindBusiness || p.Kind == KindPersona) {
			t.Errorf("%s names the field %q: every file names one but the two whose findings name their own", p.Path, p.Field)
		}
		first, _, _ := strings.Cut(p.Path, "/")
		table, ok := map[string]string{"configuration": TableConfiguration, "overlays": TableOverlay, "processor-terms": TableProcessorTerms}[first]
		if !ok {
			table = TableContent
		}
		if p.Table != table {
			t.Errorf("%s lives in %s, want %s: the first segment and the table go together", p.Path, p.Table, table)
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
		"a stored manifest":                    {ManifestPath, "{}\n", ErrUnknownPath},
		"a business file that does not parse":  {PathBusiness, "{", ErrKindValue},
		"a business file with more after it":   {PathBusiness, "{}}{\"tagline\":\"" + lesson + "\"}", ErrKindValue},
		"a profile file that does not read":    {PathProfile, "{}\n", ErrKindValue},
		"an image that is none":                {"branding/logo.png", "no picture", ErrKindValue},
		"an image at the other format's path":  {"branding/logo.jpg", string(pngOf(t, 2, 2)), ErrSnapshotFile},
		"a file of records that does not read": {PathProcessorTerms, "{\n  \"records\": []\n}\n", ErrKindValue},
	} {
		with := map[string][]byte{PathIntendedPurpose: []byte("A place to practise.\n"), c.path: []byte(c.body)}
		if found, ran, err := CheckSnapshot(l, ProfileTeaching, with); !errors.Is(err, c.want) || found != nil || ran != nil {
			t.Errorf("%s: %+v, %+v, %v; want %v", name, found, ran, err, c.want)
		}
	}
	twoInOneSlot := map[string][]byte{"branding/logo.png": pngOf(t, 2, 2), "branding/logo.jpg": jpegOf(t, 2, 2)}
	if found, ran, err := CheckSnapshot(l, ProfileTeaching, twoInOneSlot); !errors.Is(err, ErrSnapshotFile) || found != nil || ran != nil {
		t.Errorf("two images in one slot: %+v, %+v, %v; want ErrSnapshotFile", found, ran, err)
	}
	if _, _, err := CheckSnapshot(nil, ProfileTeaching, nil); !errors.Is(err, ErrLexicon) {
		t.Errorf("with no lexicon: %v, want ErrLexicon", err)
	}
	if found, ran, err := CheckSnapshot(l, ProfileTeaching, nil); err != nil || len(found)+len(ran) != 0 {
		t.Errorf("a snapshot of no file: %+v, %+v, %v", found, ran, err)
	}
}

func TestASnapshotIsCheckedUnderTheProfileItNames(t *testing.T) {
	wellbeing, err := Canonical(KindProfile, ProfileSetting{Profile: ProfileWellbeing, CoursePosition: PositionHidden})
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		files map[string][]byte
		want  Profile
	}{
		"no profile file":  {map[string][]byte{PathBusiness: []byte("{}\n")}, ProfileTeaching},
		"no file at all":   {nil, ProfileTeaching},
		"a teaching file":  {map[string][]byte{PathProfile: []byte(teachingFile)}, ProfileTeaching},
		"a wellbeing file": {map[string][]byte{PathProfile: wellbeing}, ProfileWellbeing},
	} {
		if got, err := CheckedUnder(c.files); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %q", name, got, err, c.want)
		}
	}
	if got, err := CheckedUnder(map[string][]byte{PathProfile: []byte("{}\n")}); !errors.Is(err, ErrKindValue) || got != "" {
		t.Errorf("a profile file that does not read: %q, %v; want ErrKindValue and no profile", got, err)
	}
}
