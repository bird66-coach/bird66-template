package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"mentor.example/server/core"
)

// The published snapshot (story 3.4, decision 11). A publish commits a revision's files and
// its manifest under content/, and CI reads them back here as the instance does before it
// serves them: the manifest vouches for every file, and every file is checked under its own
// kind. The template itself has no content/.

const contentDir = "content"

// readContent reads content/ whole. It returns nil when the checkout has none. Everything
// under it is a regular file: a link could name a file outside it.
func readContent(root string) (map[string][]byte, error) {
	dir := filepath.Join(root, contentDir)
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", contentDir)
	}
	bodies := map[string][]byte{}
	err = filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s/%s is not a regular file", contentDir, filepath.ToSlash(rel))
		}
		body, err := os.ReadFile(name)
		bodies[filepath.ToSlash(rel)] = body
		return err
	})
	return bodies, err
}

// verifyContent holds the files to their manifest and returns the stored ones, without it.
// The manifest names every file there and each hash, in its canonical form; the identifier
// is its own hash, so there is nothing else here to hold that to.
func verifyContent(read map[string][]byte) (map[string][]byte, error) {
	manifest, ok := read[core.ManifestPath]
	if !ok {
		return nil, fmt.Errorf("%s/%s is missing", contentDir, core.ManifestPath)
	}
	parent, files, err := core.ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	bodies := map[string][]byte{}
	for path, body := range read {
		if path != core.ManifestPath {
			bodies[path] = body
		}
	}
	hash, err := core.ContentHash(files)
	if err != nil {
		return nil, err
	}
	_, err = core.VerifySnapshot(core.Snapshot{
		RevisionID: core.HashOf(manifest), ParentID: parent, ContentHash: hash, Files: files, Bodies: bodies,
	})
	return bodies, err
}

// contentSelfTest plants a refused sentence in a snapshot, and a file that is not the one
// its manifest names, and requires both refusals.
func contentSelfTest(lex lexicon) error {
	business, err := core.Canonical(core.KindBusiness, core.Business{Name: planted()})
	if err != nil {
		return fmt.Errorf("the self-test's planted snapshot: %v", err)
	}
	files := map[string][]byte{core.PathBusiness: business}
	findings, err := lex.CheckSnapshot(core.SnapshotProfile(files), files)
	if err != nil {
		return fmt.Errorf("the self-test's planted snapshot: %v", err)
	}
	for _, want := range plantedRules {
		if !slices.ContainsFunc(findings, func(f core.Finding) bool { return f.Rule == want }) {
			return fmt.Errorf("the self-test's planted claim was not refused in a snapshot: no %s finding", want)
		}
	}
	manifest, err := core.Manifest("", []core.SnapshotFile{{Path: core.PathBusiness, SHA256: core.HashOf([]byte("another text"))}})
	if err != nil {
		return fmt.Errorf("the self-test's manifest: %v", err)
	}
	files[core.ManifestPath] = manifest
	if _, err := verifyContent(files); !errors.Is(err, core.ErrSnapshotIntegrity) {
		return fmt.Errorf("the self-test's file with another hash than its manifest's was not refused: %v", err)
	}
	return nil
}
