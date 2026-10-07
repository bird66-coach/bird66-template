package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestEveryImageIsPinned(t *testing.T) {
	dockerfile := readFile(t, "../../../Dockerfile")
	runtime, problems := dockerfileProblems(dockerfile)
	for _, p := range problems {
		t.Errorf("Dockerfile: %s", p)
	}
	if runtime != runtimeImage {
		t.Errorf("the Dockerfile's runtime base is %q, the recorder's %q: they must be one reference", runtime, runtimeImage)
	}

	// Every image reference in this command's own source is pinned.
	ref := regexp.MustCompile(`"([a-z0-9./-]+:[A-Za-z0-9._-]+(?:@sha256:[0-9a-f]*)?)"`)
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		for _, m := range ref.FindAllStringSubmatch(readFile(t, e.Name()), -1) {
			if !strings.Contains(m[1], "/") && !strings.HasPrefix(m[1], "postgres:") {
				continue
			}
			seen++
			if !pinned.MatchString(m[1]) {
				t.Errorf("%s: %s is not pinned by digest", e.Name(), m[1])
			}
		}
	}
	if seen < 2 {
		t.Errorf("found %d image references in the command's source, want at least the two it runs", seen)
	}
	if !pinned.MatchString(postgresImage) || !pinned.MatchString(runtimeImage) {
		t.Error("a constant the check runs is not pinned by digest")
	}

	digest := "@sha256:" + strings.Repeat("ab", 32)
	for _, c := range []struct{ name, file, want string }{
		{"a FROM without a digest", "FROM golang:1.26.8-trixie AS build\nFROM x/y:z" + digest + "\n", "not pinned"},
		{"a cache mount", "FROM x/y:z" + digest + "\nRUN --mount=type=cache,target=/root/.cache go build\n", "cache mount"},
		{"a cache mount with type last", "FROM x/y:z" + digest + "\nRUN --mount=target=/root/.cache,type=cache go build\n", "cache mount"},
		{"a cache mount with type quoted", "FROM x/y:z" + digest + "\nRUN --mount=type=\"cache\",target=/go go build\n", "cache mount"},
		{"an ENTRYPOINT", "FROM x/y:z" + digest + "\nENTRYPOINT [\"/instance\"]\n", "ENTRYPOINT"},
		{"a short digest", "FROM x/y:z@sha256:abc\n", "not pinned"},
	} {
		_, problems := dockerfileProblems(c.file)
		if !strings.Contains(strings.Join(problems, "\n"), c.want) {
			t.Errorf("%s: problems %q, want one naming %q", c.name, problems, c.want)
		}
	}
	if _, problems := dockerfileProblems("FROM x/y:z" + digest + "\nCMD [\"/instance\"]\n"); len(problems) != 0 {
		t.Errorf("a clean Dockerfile has problems %q", problems)
	}
	// A bind mount is not a cache mount, and a FROM naming an earlier stage is pinned by it.
	if _, problems := dockerfileProblems("FROM x/y:z" + digest + " AS build\nRUN --mount=type=bind,target=/src go build\nFROM build\nCMD [\"/instance\"]\n"); len(problems) != 0 {
		t.Errorf("a bind mount and a stage FROM have problems %q", problems)
	}
	if runtime, _ := dockerfileProblems("FROM x/y:z" + digest + " AS build\nFROM a/b:c" + digest + "\n"); runtime != "a/b:c"+digest {
		t.Errorf("the runtime base is %q, want the last FROM's image", runtime)
	}
}
