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
// every tracked .gitignore line for line, and no line of it may match a tracked file:
// Docker's patterns do not know a directory from a file, nor a tracked file from one git
// ignores, so a pattern .gitignore's form allows can still keep a tracked file out.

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

// dockerMatches reports whether a .dockerignore pattern keeps p out of the build context,
// as Docker reads it: segment by segment from the context's root, `**` standing for any
// number of segments and every other segment a filepath.Match pattern, with a pattern that
// matches a directory keeping out everything under it.
func dockerMatches(pattern, p string) bool {
	segs := strings.Split(path.Clean(p), "/")
	pat := strings.Split(path.Clean(pattern), "/")
	for i := 1; i <= len(segs); i++ {
		if segmentsMatch(pat, segs[:i]) {
			return true
		}
	}
	return false
}

func segmentsMatch(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if segmentsMatch(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], segs[0])
	return err == nil && ok && segmentsMatch(pat[1:], segs[1:])
}

// excludedTracked lists what each line of .dockerignore keeps out of the build context
// among the tracked files: every such file would be in CI's identity and not the image's.
func excludedTracked(dockerignore string, tracked []string) []string {
	var out []string
	for _, l := range ignoreLines(dockerignore) {
		if strings.HasPrefix(l, "!") {
			out = append(out, fmt.Sprintf(".dockerignore holds the negation %q, which this check cannot read", l))
			continue
		}
		for _, p := range tracked {
			if dockerMatches(l, p) {
				out = append(out, fmt.Sprintf(".dockerignore's line %q keeps the tracked file %s out of the build context", l, p))
			}
		}
	}
	return out
}

// trackedFiles is git's list of the repository's tracked files, from its root.
func trackedFiles(t *testing.T, args ...string) []string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"ls-files", "-z", "--"}, args...)...)
	cmd.Dir = "../../.."
	listed, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(listed), "\x00"), "\x00")
}

func TestTheIgnoreFilesAgree(t *testing.T) {
	isCommand := func(name string) bool {
		info, err := os.Stat("../" + name)
		return err == nil && info.IsDir()
	}
	gitignores := map[string]string{}
	for _, f := range trackedFiles(t, ".gitignore", "**/.gitignore") {
		gitignores[f] = readFile(t, "../../../"+f)
	}
	if n := len(ignoreLines(gitignores[".gitignore"])); n < 10 {
		t.Fatalf("read %d lines of .gitignore: the reading has failed", n)
	}
	dockerignore := readFile(t, "../../../.dockerignore")
	for _, p := range ignoreProblems(gitignores, dockerignore, isCommand) {
		t.Error(p)
	}
	tracked := trackedFiles(t)
	if len(tracked) < 1000 {
		t.Fatalf("git lists %d tracked files: the listing has failed", len(tracked))
	}
	for _, p := range excludedTracked(dockerignore, tracked) {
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

	// Controls for the tracked files: what each form of line keeps out, as Docker reads it.
	paths := []string{"server/main.go", "web/build/app.js", "scripts/build", "content", "content/page.json", "docs/content/x.md",
		"server/.env.example", "a/node_modules/b/c.js", "x.test", "deep/y.test", "server/instance", "server/instance/main.go",
		"_bmad/custom/me.user.toml", "_bmad/custom/deep/me.user.toml", "voice/out/a.wav", "voice/output/a.wav", "android/build.gradle", "android/app/build/x"}
	for _, c := range []struct {
		pattern string
		want    []string
	}{
		{"**/build", []string{"web/build/app.js", "scripts/build", "android/app/build/x"}},
		{"content", []string{"content", "content/page.json"}},
		{"server/.env*", []string{"server/.env.example"}},
		{"**/node_modules", []string{"a/node_modules/b/c.js"}},
		{"**/*.test", []string{"x.test", "deep/y.test"}},
		{"server/instance", []string{"server/instance", "server/instance/main.go"}},
		{"_bmad/custom/**/*.user.toml", []string{"_bmad/custom/me.user.toml", "_bmad/custom/deep/me.user.toml"}},
		{"voice/out", []string{"voice/out/a.wav"}},
		{"android/app/build", []string{"android/app/build/x"}},
		{".git", nil},
		{"*.test", []string{"x.test"}},
	} {
		var got []string
		for _, p := range excludedTracked(c.pattern+"\n", paths) {
			got = append(got, strings.TrimSuffix(strings.TrimPrefix(p, fmt.Sprintf(".dockerignore's line %q keeps the tracked file ", c.pattern)), " out of the build context"))
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("control: %q keeps out %q, want %q", c.pattern, got, c.want)
		}
	}
	if p := excludedTracked("!keep\n", paths); len(p) != 1 || !strings.Contains(p[0], "negation") {
		t.Errorf("control: a negation in .dockerignore has problems %q", p)
	}
	if p := excludedTracked(dockerignore+"docs\n", tracked); len(p) == 0 || !strings.Contains(p[0], "docs/") {
		t.Errorf("control: the live file with docs added keeps out %q, want the guide and its neighbours", p)
	}
	if p := excludedTracked(dockerignore+"**/static\n", tracked); len(p) == 0 || !strings.Contains(p[0], "static/") {
		t.Errorf("control: the live file with **/static added keeps out %q, want the committed web build", p)
	}
}
