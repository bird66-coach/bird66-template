package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The streams in testdata were recorded from go test -json on a scratch module and are
// kept as files, never inlined here.
func stream(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTestran(t *testing.T) {
	cases := []struct {
		name   string
		file   string
		tests  []string
		want   int
		saying string
	}{
		{"a pass", "pass.json", []string{"TestPackSignature", "TestPackSignature/ten_years_on"}, 0, "ran and passed"},
		{"a run over no match", "nomatch.json", []string{"TestPackSignature"}, 1, "did not pass"},
		{"a skipped test", "skip.json", []string{"TestPackSignature"}, 1, "TestSkips was skipped"},
		{"a skipped subtest", "subtestskip.json", []string{"TestPackSignature"}, 1, "TestPackSignature/skipped was skipped"},
		{"a failed test", "fail.json", []string{"TestPackSignature"}, 1, "TestFails failed"},
		{"the same test in two packages", "twopackages.json", []string{"TestPackSignature"}, 1, "passed 2 times"},
		{"a package that failed after its test passed", "packagefail.json", []string{"TestPackSignature"}, 1, "package scratch.example/tr/c failed"},
		{"an empty input", "empty.json", []string{"TestPackSignature"}, 2, "no go test -json event"},
		{"a name not in a passing stream", "pass.json", []string{"TestPackSignature", "TestOther"}, 1, "TestOther did not pass"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var errOut bytes.Buffer
			if got := run(c.tests, bytes.NewReader(stream(t, c.file)), &errOut); got != c.want {
				t.Fatalf("exit %d, want %d: %s", got, c.want, errOut.String())
			}
			if !strings.Contains(errOut.String(), c.saying) {
				t.Errorf("stderr %q does not say %q", errOut.String(), c.saying)
			}
		})
	}

	t.Run("no names", func(t *testing.T) {
		if got := run(nil, bytes.NewReader(stream(t, "pass.json")), &bytes.Buffer{}); got != 2 {
			t.Fatalf("exit %d, want 2", got)
		}
	})
	t.Run("input that is not events", func(t *testing.T) {
		if got := run([]string{"TestPackSignature"}, strings.NewReader("ok  \tsomething\n"), &bytes.Buffer{}); got != 2 {
			t.Fatalf("exit %d, want 2", got)
		}
	})
}
