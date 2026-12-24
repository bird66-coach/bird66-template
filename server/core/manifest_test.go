package core

import (
	"slices"
	"strings"
	"testing"
)

func TestTheManifestIsPinned(t *testing.T) {
	a, b, c := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	parent := strings.Repeat("0", 64)
	// Handed in out of order. In byte order '-' comes before '0' and '0' before '_'; a
	// database's collation sorts these three another way.
	files := []SnapshotFile{{"a_b", a}, {"a0", b}, {"a-b/x", c}}
	handed := slices.Clone(files)
	got, err := Manifest(parent, files)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "manifest_version": 1,
  "parent": "` + parent + `",
  "files": [
    {
      "path": "a-b/x",
      "sha256": "` + c + `"
    },
    {
      "path": "a0",
      "sha256": "` + b + `"
    },
    {
      "path": "a_b",
      "sha256": "` + a + `"
    }
  ]
}
`
	if string(got) != want {
		t.Errorf("the manifest is\n%s\nwant\n%s", got, want)
	}
	if !slices.Equal(files, handed) {
		t.Error("Manifest reordered the caller's slice")
	}
	for name, c := range map[string]struct {
		parent             string
		files              []SnapshotFile
		wantID, wantHashOf string
	}{
		"three files": {parent, files, "0ee30aece13837d7ba3670dc90477e9b9aa2911eede65aa5416c112aa9d4073f", "fac04a8f114f1cdb042e0421b2f813ffe76b05f423fc03da64698b9dcf213244"},
		"no file":     {"", nil, "09319ec4c1638762e1d3950e755d8f964751029c32b85fcd26c1d2c99338656b", "37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570"},
	} {
		id, err := RevisionID(c.parent, c.files)
		if err != nil || id != c.wantID {
			t.Errorf("%s: the identifier is %s, %v; want %s", name, id, err, c.wantID)
		}
		hash, err := ContentHash(c.files)
		if err != nil || hash != c.wantHashOf {
			t.Errorf("%s: the content hash is %s, %v; want %s", name, hash, err, c.wantHashOf)
		}
	}
	if m, err := Manifest("", nil); err != nil || string(m) != "{\n  \"manifest_version\": 1,\n  \"parent\": \"\",\n  \"files\": []\n}\n" {
		t.Errorf("with no file the manifest is %q, %v", m, err)
	}
}

func TestTheContentHashIgnoresTheParent(t *testing.T) {
	files := []SnapshotFile{{PathBusiness, strings.Repeat("a", 64)}}
	one, err := ContentHash(files)
	if err != nil {
		t.Fatal(err)
	}
	first, err := RevisionID("", files)
	if err != nil {
		t.Fatal(err)
	}
	second, err := RevisionID(first, files)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Error("the same files on two parents have one identifier: a value changed and changed back would repeat a key")
	}
	if one == first || one == second {
		t.Error("the content hash is an identifier")
	}
	if two, err := ContentHash(append([]SnapshotFile{}, files...)); err != nil || two != one {
		t.Errorf("the same files have two content hashes: %v", err)
	}
}

func TestTheContentPathsHoldEveryOperatorKind(t *testing.T) {
	paths := ContentPaths()
	if !slices.IsSortedFunc(paths, func(a, b ContentPath) int { return strings.Compare(a.Path, b.Path) }) {
		t.Error("the paths are not in byte order")
	}
	for _, e := range Kinds() {
		has := slices.ContainsFunc(paths, func(p ContentPath) bool { return p.Kind == e.Kind })
		if has != e.Operator {
			t.Errorf("%s: an operator writes it %v, and it has a path %v", e.Kind, e.Operator, has)
		}
	}
	for _, slot := range []string{SlotLogo, SlotBackdrop} {
		if got := ImagePaths(slot); len(got) != 2 {
			t.Errorf("%s has %d paths, want one for each format", slot, len(got))
		}
	}
	if got := ImagePaths(""); len(got) != 0 {
		t.Errorf("no slot has the paths %v", got)
	}
}
