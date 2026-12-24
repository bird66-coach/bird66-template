package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"testing"
)

// The build context must be the tracked files outside content/, or the identity the image
// computes is not CI's (AD-13). .dockerignore names what git does not track, so it follows
// every tracked .gitignore line for line.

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

// dockerForm is a pattern of the .gitignore in dir ("" for the root's) as .dockerignore
// writes it: from the root, with no trailing slash, and, where git would match the name at
// any depth, with `**/` before it.
func dockerForm(dir, pattern string) string {
	p := strings.TrimSuffix(pattern, "/")
	if strings.Contains(p, "/") {
		return path.Join(dir, p)
	}
	return path.Join(dir, "**", p)
}

var bareBinary = regexp.MustCompile(`^server/([a-z]+)$`)

// ignoreProblems compares .dockerignore with each .gitignore, keyed by its path. isCommand says whether server/cmd holds a command
// of that name, whose bare build leaves a binary under server/.
func ignoreProblems(gitignores map[string]string, dockerignore string, isCommand func(string) bool) []string {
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
	for file, body := range gitignores {
		for _, l := range ignoreLines(body) {
			if strings.HasPrefix(l, "!") {
				problems = append(problems, fmt.Sprintf("%s holds the negation %q, which this check cannot carry over", file, l))
				continue
			}
			form := dockerForm(strings.TrimSuffix(path.Dir(file), "."), l)
			allowed[form] = l
			if !held[form] {
				problems = append(problems, fmt.Sprintf("%s ignores %q and .dockerignore has no line %q: the file would enter the image's identity and not CI's", file, l, form))
			}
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
	cmd := exec.Command("git", "ls-files", "-z", "--", ".gitignore", "**/.gitignore")
	cmd.Dir = "../../.."
	listed, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	gitignores := map[string]string{}
	for _, f := range strings.Split(strings.TrimSuffix(string(listed), "\x00"), "\x00") {
		gitignores[f] = readFile(t, "../../../"+f)
	}
	if n := len(ignoreLines(gitignores[".gitignore"])); n < 10 {
		t.Fatalf("read %d lines of .gitignore: the reading has failed", n)
	}
	for _, p := range ignoreProblems(gitignores, readFile(t, "../../../.dockerignore"), isCommand) {
		t.Error(p)
	}

	const git, docker = "# x\nnode_modules/\n*.test\nandroid/build/\n", "# y\n.git\ncontent\n**/node_modules\n**/*.test\nandroid/build\nserver/instance\n"
	files := func(root string) map[string]string {
		return map[string]string{".gitignore": root, "tools/x/.gitignore": "*.local\n/out/\n"}
	}
	nested := "tools/x/**/*.local\ntools/x/out\n"
	if p := ignoreProblems(files(git), docker+nested, isCommand); len(p) != 0 {
		t.Errorf("control: two files that agree have problems %q", p)
	}
	if p := strings.Join(ignoreProblems(files(git), docker, isCommand), "\n"); !strings.Contains(p, `no line "tools/x/**/*.local"`) || !strings.Contains(p, `no line "tools/x/out"`) {
		t.Errorf("control: a nested .gitignore not followed has problems %q", p)
	}
	for _, c := range []struct{ name, git, docker, want string }{
		{"a .gitignore line with no counterpart", git + "tmp/\n", docker, `no line "**/tmp"`},
		{"a counterpart not at any depth", git, strings.Replace(docker, "**/node_modules", "node_modules", 1), `no line "**/node_modules"`},
		{"a negation in .gitignore", git + "!keep.test\n", docker, "negation"},
		{".git not named", git, strings.Replace(docker, ".git\n", "", 1), "does not name .git"},
		{"content not named", git, strings.Replace(docker, "content\n", "", 1), "does not name content"},
		{"an allow-list", git, docker + "*\n!server/\n", `leaves out "*"`},
		{"a tracked directory left out", git, docker + "docs\n", `leaves out "docs"`},
		{"a nested line at the root", git, strings.Replace(docker, "server/instance\n", "**/*.local\n", 1), `leaves out "**/*.local"`},
		{"a binary no command makes", git, docker + "server/storage\n", `leaves out "server/storage"`},
	} {
		if p := strings.Join(ignoreProblems(files(c.git), c.docker+nested, isCommand), "\n"); !strings.Contains(p, c.want) {
			t.Errorf("control: %s: problems %q, want one holding %q", c.name, p, c.want)
		}
	}
}
