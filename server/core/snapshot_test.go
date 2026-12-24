package core

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"maps"
	"strings"
	"testing"
)

// imageBytes is one small picture as a PNG and as a JPEG.
func imageBytes(t *testing.T) (asPNG, asJPEG []byte) {
	t.Helper()
	picture := image.NewGray(image.Rect(0, 0, 4, 4))
	var p, j bytes.Buffer
	if err := errors.Join(png.Encode(&p, picture), jpeg.Encode(&j, picture, nil)); err != nil {
		t.Fatal(err)
	}
	return p.Bytes(), j.Bytes()
}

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

func TestCheckSnapshotReadsEveryKind(t *testing.T) {
	l := compile(t, testLists())
	business, err := Canonical(KindBusiness, Business{Name: "North Lane", Colours: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	bad, err := Canonical(KindBusiness, Business{Name: "North Lane", Tagline: "we cure it", Colours: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	asPNG, asJPEG := imageBytes(t)
	purpose := []byte("Practice between lessons.\n")

	// Each registered path has a reader, and its good file passes.
	examples := map[Kind][]byte{KindBusiness: business, KindIntendedPurpose: purpose, KindBrandImage: asPNG}
	for _, p := range ContentPaths() {
		body, ok := examples[p.Kind]
		other := asJPEG
		if p.Type == "image/jpeg" {
			body, other = asJPEG, asPNG
		}
		if !ok || readers[p.Kind] == nil {
			t.Errorf("%s: the kind %s has no reader, or this test no example", p.Path, p.Kind)
			continue
		}
		found, err := CheckSnapshot(l, SnapshotProfile(nil), map[string][]byte{p.Path: body})
		if err != nil || len(found) > 0 {
			t.Errorf("%s: %v, %v", p.Path, found, err)
		}
		if p.Kind == KindBrandImage {
			if _, err := CheckSnapshot(l, SnapshotProfile(nil), map[string][]byte{p.Path: other}); !errors.Is(err, ErrSnapshotFile) {
				t.Errorf("an image of the other format at %s: %v, want ErrSnapshotFile", p.Path, err)
			}
		}
	}

	whole := map[string][]byte{PathBusiness: business, PathIntendedPurpose: purpose, "branding/logo.png": asPNG}
	if found, err := CheckSnapshot(l, ProfileTeaching, whole); err != nil || len(found) != 0 {
		t.Errorf("a good snapshot: %v, %v", found, err)
	}
	planted := maps.Clone(whole)
	planted[PathBusiness], planted[PathIntendedPurpose] = bad, []byte("It will cure you.\n")
	found, err := CheckSnapshot(l, ProfileTeaching, planted)
	if err != nil || len(found) != 2 || found[0].Field != FieldTagline || found[1].Field != "intended_purpose" {
		t.Errorf("two plants gave %+v, %v; want one in the tagline and one in the statement", found, err)
	}

	for name, change := range map[string]func(map[string][]byte){
		"an unknown path":        func(b map[string][]byte) { b["notes.txt"] = []byte("x") },
		"a stored manifest":      func(b map[string][]byte) { b[ManifestPath] = []byte("{}\n") },
		"a business file cut":    func(b map[string][]byte) { b[PathBusiness] = business[:10] },
		"an image cut":           func(b map[string][]byte) { b["branding/logo.png"] = asPNG[:10] },
		"two images in one slot": func(b map[string][]byte) { b["branding/logo.jpg"] = asJPEG },
	} {
		b := maps.Clone(whole)
		change(b)
		if found, err := CheckSnapshot(l, ProfileTeaching, b); found != nil || !errors.Is(err, ErrSnapshotFile) {
			t.Errorf("%s: %v, %v; want ErrSnapshotFile", name, found, err)
		}
	}
	if _, err := CheckSnapshot(nil, ProfileTeaching, whole); err == nil {
		t.Error("a check with no lexicon passed")
	}
}
