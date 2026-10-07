package pack

import (
	"bytes"
	"io/fs"
	"os"
	"slices"
	"testing"
)

// TestTheEmbeddedPackIsCurrent fails unless the embedded copy holds exactly the root
// pack's files, dot-files included, byte for byte.
func TestTheEmbeddedPackIsCurrent(t *testing.T) {
	root := os.DirFS("../../../pack")
	names := func(fsys fs.FS) []string {
		t.Helper()
		var out []string
		err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path != "." {
				out = append(out, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(out)
		return out
	}
	want, got := names(root), names(Embedded())
	if len(want) == 0 {
		t.Fatal("the root pack holds no file: the comparison read nothing")
	}
	if !slices.Equal(want, got) {
		t.Fatalf("the embedded pack holds %q, the root pack %q: run ci/copy-pack.sh", got, want)
	}
	for _, name := range want {
		a, err := fs.ReadFile(root, name)
		if err != nil {
			t.Fatal(err)
		}
		b, err := fs.ReadFile(Embedded(), name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("the embedded %s differs from the root pack's: run ci/copy-pack.sh", name)
		}
	}
}
