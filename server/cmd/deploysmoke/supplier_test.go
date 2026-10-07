package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reporting are the phrases of a supplier report: a licence token, a seat report, a
// conformance upload (FR-6). They live only in this test file, so the scan cannot find
// its own list.
var reporting = []string{"licence token", "license token", "seat report", "seat count", "conformance upload"}

// reportingFiles lists every non-test Go file under root that holds one of the phrases.
func reportingFiles(t *testing.T, root string) []string {
	t.Helper()
	var hits []string
	scanned := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		scanned++
		text := strings.ToLower(string(b))
		for _, p := range reporting {
			if strings.Contains(text, p) {
				hits = append(hits, path+": "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned == 0 {
		t.Fatalf("no Go file under %s: the scan read nothing", root)
	}
	return hits
}

func TestNothingReportsToTheSupplier(t *testing.T) {
	if hits := reportingFiles(t, "../.."); len(hits) > 0 {
		t.Errorf("a non-test file names a supplier report: %q", hits)
	}

	plant := t.TempDir()
	if err := os.WriteFile(filepath.Join(plant, "report.go"), []byte("package x\n\n// Send the Seat Report nightly.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plant, "report_test.go"), []byte("package x\n\n// licence token\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hits := reportingFiles(t, plant)
	if len(hits) != 1 || !strings.Contains(hits[0], "seat report") {
		t.Errorf("the planted tree's hits = %q, want only report.go's seat report", hits)
	}
}
