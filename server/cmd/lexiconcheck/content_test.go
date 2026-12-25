package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/core"
)

// noFindingsInContent is a lexicon that reads every kind and finds nothing in a snapshot.
type noFindingsInContent struct{ lexicon }

func (noFindingsInContent) CheckSnapshot(core.Profile, map[string][]byte) ([]core.Finding, error) {
	return nil, nil
}

// contentOf is a snapshot's files with their manifest, as a publish commits them, by the
// path each has in a checkout.
func contentOf(t *testing.T, bodies map[string]string) map[string]string {
	t.Helper()
	var files []core.SnapshotFile
	out := map[string]string{}
	for path, body := range bodies {
		files = append(files, core.SnapshotFile{Path: path, SHA256: core.HashOf([]byte(body))})
		out["content/"+path] = body
	}
	m, err := core.Manifest("", files)
	if err != nil {
		t.Fatal(err)
	}
	out["content/"+core.ManifestPath] = string(m)
	return out
}

func stored(t *testing.T, kind core.Kind, value any) string {
	t.Helper()
	body, err := core.Canonical(kind, value)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// TestTheTreesPackCoversOneMarket holds the pack in the tree to what the setup guide and the
// console tell an operator: it covers the United States and no other country.
func TestTheTreesPackCoversOneMarket(t *testing.T) {
	p, err := pack.Loader{FS: pack.Embedded(), Keys: pack.SupplierKeys}.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := core.CoveredMarkets(p); !slices.Equal(got, []string{"US"}) {
		t.Errorf("the tree's pack covers %v, want the United States alone", got)
	}
}

// TestTheContentRow holds CI's reading of content/ (story 3.4, decision 11): none is the
// template and passes; a whole snapshot is counted; a refused sentence is a hit; and
// whatever the manifest does not vouch for, or no kind reads, stops the check.
func TestTheContentRow(t *testing.T) {
	loader := testPack(t)
	business, err := core.Canonical(core.KindBusiness, core.Business{Name: "Example Studio"})
	if err != nil {
		t.Fatal(err)
	}
	document, err := core.Canonical(core.KindKnowledgeDocument, core.Document{Name: "Course notes", Text: planted()})
	if err != nil {
		t.Fatal(err)
	}
	at := core.DocumentID("abcdefghijklmnopqrstuvwxyz")
	clean := func() map[string]string {
		return contentOf(t, map[string]string{core.PathBusiness: string(business), core.PathIntendedPurpose: "Teaches the fold."})
	}
	// The pack in the tree covers the United States alone, and has its statements in English.
	markets := func(codes ...string) string { return stored(t, core.KindMarkets, core.Markets(codes)) }
	english := func() string {
		var out []core.PackStatement
		for _, id := range core.Statements() {
			out = append(out, core.PackStatement{ID: id, Locale: "en", Revision: 1, Text: "Words."})
		}
		return stored(t, core.KindCrisisStatements, out)
	}
	const absent = "the published snapshot: no published snapshot in this checkout"
	for _, c := range []struct {
		name  string
		files func() map[string]string
		edit  func(t *testing.T, root string)
		code  int
		says  string
	}{
		{name: "no content", files: func() map[string]string { return nil }, code: 0, says: absent},
		{name: "a whole snapshot", files: clean, code: 0, says: "the published snapshot: 2 files"},
		{name: "a refused sentence", files: func() map[string]string {
			return contentOf(t, map[string]string{core.PathIntendedPurpose: planted()})
		}, code: 1, says: "HIT the published snapshot: content: intended_purpose: CCR-12"},
		{name: "a refused sentence in a document", files: func() map[string]string {
			return contentOf(t, map[string]string{at.Path(): string(document)})
		}, code: 1, says: `HIT the published snapshot: content: document "Course notes": CCR-12`},
		{name: "no manifest", files: func() map[string]string {
			f := clean()
			delete(f, "content/"+core.ManifestPath)
			return f
		}, code: 2, says: "content/manifest.json is missing"},
		{name: "a manifest not in its canonical form", files: func() map[string]string {
			f := clean()
			f["content/"+core.ManifestPath] += "\n"
			return f
		}, code: 2, says: "manifest.json"},
		{name: "a file changed", files: func() map[string]string {
			f := clean()
			f["content/"+core.PathIntendedPurpose] = "Teaches the crease."
			return f
		}, code: 2, says: "a file's hash"},
		{name: "a file the manifest does not name", files: func() map[string]string {
			f := clean()
			f["content/extra.md"] = "More."
			return f
		}, code: 2, says: "a file no list names"},
		{name: "a file that is not there", files: func() map[string]string {
			f := clean()
			delete(f, "content/"+core.PathBusiness)
			return f
		}, code: 2, says: "a file is missing"},
		{name: "a file no kind reads", files: func() map[string]string {
			return contentOf(t, map[string]string{"notes.md": "Notes."})
		}, code: 2, says: "unknown content path"},
		{name: "a market the pack covers", files: func() map[string]string {
			return contentOf(t, map[string]string{core.PathMarkets: markets("US")})
		}, code: 0, says: "the published snapshot: 1 files"},
		{name: "a market the pack does not cover", files: func() map[string]string {
			return contentOf(t, map[string]string{core.PathMarkets: markets("FR", "US")})
		}, code: 2, says: "under the pack in this tree: "},
		{name: "a list the pack refuses", files: func() map[string]string {
			return contentOf(t, map[string]string{core.PathCrisisStatements: english()})
		}, code: 2, says: "overlay weakens the pack: statements"},
		{name: "a link", files: clean, edit: func(t *testing.T, root string) {
			at := filepath.Join(root, "content", filepath.FromSlash(core.PathIntendedPurpose))
			target := filepath.Join(root, "outside.md")
			if err := os.Rename(at, target); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, at); err != nil {
				t.Fatal(err)
			}
		}, code: 2, says: "is not a regular file"},
		{name: "content that is a file", files: func() map[string]string { return map[string]string{"content": "x"} }, code: 2, says: "content is not a directory"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tree := cleanTree()
			for path, body := range c.files() {
				tree[path] = body
			}
			root := writeTree(t, tree)
			if c.edit != nil {
				c.edit(t, root)
			}
			code, out, errOut := runOver(check{root: root, loader: loader, compile: compile, prompts: cleanPrompts, mail: mailWords, texts: memberTexts})
			if code != c.code || !strings.Contains(out+errOut, c.says) {
				t.Errorf("the run exits %d, want %d and %q\n%s%s", code, c.code, c.says, out, errOut)
			}
		})
	}

	t.Run("a snapshot check that cannot refuse", func(t *testing.T) {
		code, out, errOut := runOver(check{root: writeTree(t, cleanTree()), loader: loader, prompts: cleanPrompts, mail: mailWords,
			compile: func(lists []core.LexiconList) (lexicon, error) {
				l, err := compile(lists)
				return noFindingsInContent{l}, err
			}})
		if code != 2 || !strings.Contains(errOut, "self-test") || out != "" {
			t.Errorf("the run exits %d with %q and %q, want 2 before it reads anything", code, out, errOut)
		}
	})
}
