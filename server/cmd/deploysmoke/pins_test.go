package main

import (
	"fmt"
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

// identityProblems lists what the Dockerfile lacks to carry the tree's build identity
// (AD-13): a first stage that runs the script over the whole context and checks its answer,
// the instance alone built with the linker's flag, last, and no build argument that a
// platform's variable could set in its place.
func identityProblems(dockerfile string) []string {
	// Instructions, with their continuation lines joined and comments dropped.
	var instructions []string
	open := false
	for _, raw := range strings.Split(dockerfile, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		body, more := strings.CutSuffix(line, "\\")
		body = strings.Join(strings.Fields(body), " ")
		if open {
			instructions[len(instructions)-1] += " " + body
		} else {
			instructions = append(instructions, body)
		}
		open = more
	}
	var problems []string
	if len(instructions) < 3 || !strings.HasPrefix(instructions[0], "FROM ") || !strings.HasSuffix(instructions[0], " AS identity") {
		return append(problems, "the first stage is not identity")
	}
	if want := "COPY . /tree"; instructions[1] != want {
		problems = append(problems, fmt.Sprintf("the identity stage begins %q, want %q", instructions[1], want))
	}
	if want := `RUN bash /tree/ci/build-identity.sh walk > /identity && test "$(wc -c < /identity)" -eq 65 && grep -Eqx '[0-9a-f]{64}' /identity`; instructions[2] != want {
		problems = append(problems, fmt.Sprintf("the identity stage runs %q, want %q", instructions[2], want))
	}
	copied, linked, unlinked := -1, -1, -1
	for i, in := range instructions {
		if in == "COPY --from=identity /identity /identity" {
			copied = i
		}
		if strings.Contains(in, "-ldflags") || strings.Contains(in, "buildIdentity") {
			if want := `RUN identity="$(cat /identity)" && go build -trimpath -tags "$EGRESS_PLANT" -ldflags "-X main.buildIdentity=$identity" -o /out/instance ./cmd/instance`; in != want || linked >= 0 {
				problems = append(problems, fmt.Sprintf("a linker flag in %q, want it once, in %q", in, want))
			}
			linked = i
		} else if strings.Contains(in, "/out/instance ./cmd/instance") {
			unlinked = i
		}
		if words := strings.Fields(in); strings.EqualFold(words[0], "ARG") && in != "ARG EGRESS_PLANT=" {
			problems = append(problems, fmt.Sprintf("%q: a platform hands its variables to any build argument the file declares; only EGRESS_PLANT may be one", in))
		}
	}
	if copied < 0 || linked < 0 || copied > linked {
		problems = append(problems, "the instance is not built with the identity the first stage computed")
	}
	if unlinked > linked {
		problems = append(problems, "the instance is built without the identity after it is built with it")
	}
	return problems
}

func TestTheImageTakesItsIdentityFromTheTree(t *testing.T) {
	dockerfile := readFile(t, "../../../Dockerfile")
	for _, p := range identityProblems(dockerfile) {
		t.Errorf("Dockerfile: %s", p)
	}
	for _, c := range []struct{ name, old, new, want string }{
		{"the flag gone", ` -ldflags "-X main.buildIdentity=$identity"`, "", "not built with the identity"},
		{"the flag on another variable", "main.buildIdentity=", "main.identity=", "a linker flag"},
		{"a build argument", "ARG EGRESS_PLANT=\n", "ARG EGRESS_PLANT=\nARG BUILD_IDENTITY\n", "ARG BUILD_IDENTITY"},
		{"a build argument in lower case", "ARG EGRESS_PLANT=\n", "ARG EGRESS_PLANT=\narg build_identity=x\n", "arg build_identity"},
		{"part of the context", "COPY . /tree", "COPY server/ /tree/server/", "the identity stage begins"},
		{"the other mode", "build-identity.sh walk", "build-identity.sh git", "the identity stage runs"},
		{"the check on the answer gone", " \\\n && test \"$(wc -c < /identity)\" -eq 65 && grep -Eqx '[0-9a-f]{64}' /identity", "", "the identity stage runs"},
		{"the stage renamed", " AS identity\n", " AS id\n", "the first stage"},
	} {
		if strings.Count(dockerfile, c.old) != 1 {
			t.Errorf("control: %s: the Dockerfile holds %q %d times, want once", c.name, c.old, strings.Count(dockerfile, c.old))
			continue
		}
		if p := strings.Join(identityProblems(strings.Replace(dockerfile, c.old, c.new, 1)), "\n"); !strings.Contains(p, c.want) {
			t.Errorf("control: %s: problems %q, want one holding %q", c.name, p, c.want)
		}
	}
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
