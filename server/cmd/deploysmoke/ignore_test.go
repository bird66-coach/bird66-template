package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The build context must be the tracked files outside content/, or the identity the image
// computes is not CI's (AD-13). .dockerignore names what git does not track, so it follows
// .gitignore line for line.

// ignoreLines are a file's lines that are neither blank nor comments.
func ignoreLines(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// dockerForm is a .gitignore pattern as .dockerignore writes it: with no trailing slash,
// and, where git would match the name at any depth, with `**/` before it.
func dockerForm(pattern string) string {
	p := strings.TrimSuffix(pattern, "/")
	if strings.Contains(p, "/") {
		return strings.TrimPrefix(p, "/")
	}
	return "**/" + p
}

var bareBinary = regexp.MustCompile(`^server/([a-z]+)$`)

// ignoreProblems compares the two files. isCommand says whether server/cmd holds a command
// of that name, whose bare build leaves a binary under server/.
func ignoreProblems(gitignore, dockerignore string, isCommand func(string) bool) []string {
	var problems []string
	allowed := map[string]string{".git": "git's own directory", "content": "the directory outside the identity", "server/.env*": ""}
	held := map[string]bool{}
	for _, l := range ignoreLines(dockerignore) {
		held[l] = true
	}
	for _, name := range []string{".git", "content"} {
		if !held[name] {
			problems = append(problems, fmt.Sprintf(".dockerignore does not name %s, %s", name, allowed[name]))
		}
	}
	for _, l := range ignoreLines(gitignore) {
		if strings.HasPrefix(l, "!") {
			problems = append(problems, fmt.Sprintf(".gitignore holds the negation %q, which this check cannot carry over", l))
			continue
		}
		form := dockerForm(l)
		allowed[form] = l
		if !held[form] {
			problems = append(problems, fmt.Sprintf(".gitignore ignores %q and .dockerignore has no line %q: the file would enter the image's identity and not CI's", l, form))
		}
	}
	for _, l := range ignoreLines(dockerignore) {
		if _, ok := allowed[l]; ok {
			continue
		}
		if m := bareBinary.FindStringSubmatch(l); m != nil && isCommand(m[1]) {
			continue
		}
		problems = append(problems, fmt.Sprintf(".dockerignore leaves out %q, which nothing here says git does not track: a tracked file it matches would enter CI's identity and not the image's", l))
	}
	return problems
}

func TestTheIgnoreFilesAgree(t *testing.T) {
	isCommand := func(name string) bool {
		info, err := os.Stat("../" + name)
		return err == nil && info.IsDir()
	}
	gitignore, dockerignore := readFile(t, "../../../.gitignore"), readFile(t, "../../../.dockerignore")
	if n := len(ignoreLines(gitignore)); n < 10 {
		t.Fatalf("read %d lines of .gitignore: the reading has failed", n)
	}
	for _, p := range ignoreProblems(gitignore, dockerignore, isCommand) {
		t.Error(p)
	}

	const git, docker = "# x\nnode_modules/\n*.test\nandroid/build/\n", "# y\n.git\ncontent\n**/node_modules\n**/*.test\nandroid/build\nserver/instance\n"
	if p := ignoreProblems(git, docker, isCommand); len(p) != 0 {
		t.Errorf("control: two files that agree have problems %q", p)
	}
	for _, c := range []struct{ name, git, docker, want string }{
		{"a .gitignore line with no counterpart", git + "tmp/\n", docker, `no line "**/tmp"`},
		{"a counterpart not at any depth", git, strings.Replace(docker, "**/node_modules", "node_modules", 1), `no line "**/node_modules"`},
		{"a negation in .gitignore", git + "!keep.test\n", docker, "negation"},
		{".git not named", git, strings.Replace(docker, ".git\n", "", 1), "does not name .git"},
		{"content not named", git, strings.Replace(docker, "content\n", "", 1), "does not name content"},
		{"an allow-list", git, docker + "*\n!server/\n", `leaves out "*"`},
		{"a tracked directory left out", git, docker + "docs\n", `leaves out "docs"`},
		{"a binary no command makes", git, docker + "server/storage\n", `leaves out "server/storage"`},
	} {
		if p := strings.Join(ignoreProblems(c.git, c.docker, isCommand), "\n"); !strings.Contains(p, c.want) {
			t.Errorf("control: %s: problems %q, want one holding %q", c.name, p, c.want)
		}
	}
}
