package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The build identity (AD-13): ci/build-identity.sh, run as CI and the image build run it.
// The script is copied into scratch repositories, where each change is planted, and its
// answer is held to the same formula computed here with crypto/sha256.

const (
	repoRoot       = "../../.."
	identityScript = repoRoot + "/ci/build-identity.sh"
)

var identityShape = regexp.MustCompile(`^[0-9a-f]{64}$`)

// scratchEnv is the environment of every process a test starts here: this process's own
// without its git variables and locale, with the machine's git configuration shut out and
// the author named. extra comes last and wins.
func scratchEnv(extra ...string) []string {
	var env []string
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(name, "GIT_") || strings.HasPrefix(name, "GITHUB_") || strings.HasPrefix(name, "RUNNER_") || strings.HasPrefix(name, "LC_") || name == "LANG" || name == "GH_TOKEN" {
			continue
		}
		env = append(env, e)
	}
	env = append(env,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Scratch", "GIT_AUTHOR_EMAIL=scratch@example.invalid",
		"GIT_COMMITTER_NAME=Scratch", "GIT_COMMITTER_EMAIL=scratch@example.invalid")
	return append(env, extra...)
}

// ran is one process's end: its exit code and what it wrote.
type ran struct {
	code           int
	stdout, stderr string
}

// runIn runs a program in dir and returns how it ended. A program that cannot be started
// at all fails the test: no test here skips.
func runIn(t *testing.T, dir string, env []string, name string, args ...string) ran {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	r := ran{stdout: stdout.String(), stderr: stderr.String()}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		r.code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("%s %s cannot run: %v", name, strings.Join(args, " "), err)
	}
	return r
}

// scratch is a scratch repository on disk.
type scratch struct {
	t   *testing.T
	dir string
}

// newScratch makes an empty repository on the branch main.
func newScratch(t *testing.T) scratch {
	t.Helper()
	s := scratch{t, filepath.Join(t.TempDir(), "repo")}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s.git("init", "--quiet")
	s.git("symbolic-ref", "HEAD", "refs/heads/main")
	return s
}

// git runs one git command, which must succeed, and returns its trimmed output.
func (s scratch) git(args ...string) string {
	s.t.Helper()
	r := runIn(s.t, s.dir, scratchEnv(), "git", args...)
	if r.code != 0 {
		s.t.Fatalf("git %s: exit %d\n%s", strings.Join(args, " "), r.code, r.stderr)
	}
	return strings.TrimSpace(r.stdout)
}

// write writes one file, making its directories.
func (s scratch) write(path, body string) {
	s.t.Helper()
	full := filepath.Join(s.dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func (s scratch) remove(path string) {
	s.t.Helper()
	if err := os.RemoveAll(filepath.Join(s.dir, path)); err != nil {
		s.t.Fatal(err)
	}
}

// commit stages everything and commits it, and returns the commit.
func (s scratch) commit(message string) string {
	s.t.Helper()
	s.git("add", "--all")
	s.git("commit", "--quiet", "--allow-empty", "-m", message)
	return s.git("rev-parse", "HEAD")
}

// identityRepo is a scratch repository that holds the real script and a few files, all
// tracked.
func identityRepo(t *testing.T) scratch {
	t.Helper()
	script, err := os.ReadFile(filepath.FromSlash(identityScript))
	if err != nil {
		t.Fatalf("the script must be readable: %v", err)
	}
	s := newScratch(t)
	s.write("ci/build-identity.sh", string(script))
	s.write("README.md", "a scratch tree\n")
	s.write("server/main.go", "package main\n")
	s.write("server/other.go", "package main // other\n")
	s.write("-n", "a name that opens with a hyphen\n")
	s.write("docs/two words.md", "a path with a space\n")
	// The same bytes under names that C and most other locales sort differently.
	for _, name := range []string{"same/B", "same/a", "same/_c"} {
		s.write(name, "the same bytes\n")
	}
	s.git("add", "--all")
	return s
}

// identity runs the tree's own copy of the script from its root.
func identity(t *testing.T, root string, args ...string) ran {
	t.Helper()
	return runIn(t, root, scratchEnv(), "bash", append([]string{"ci/build-identity.sh"}, args...)...)
}

// mustIdentity is the script's answer, which must be one line of 64 characters.
func mustIdentity(t *testing.T, root, mode string) string {
	t.Helper()
	r := identity(t, root, mode)
	id := strings.TrimSuffix(r.stdout, "\n")
	if r.code != 0 || !identityShape.MatchString(id) || r.stdout != id+"\n" {
		t.Fatalf("%s: exit %d, printed %q; want one line of 64 lowercase hexadecimal characters\n%s", mode, r.code, r.stdout, r.stderr)
	}
	return id
}

// export writes the tracked files, and nothing else, into a directory of their own.
func (s scratch) export() string {
	s.t.Helper()
	dir := s.t.TempDir()
	s.git("checkout-index", "--all", "--prefix="+dir+"/")
	return dir
}

// identityOf is the formula, computed here: the list's lines sorted bytewise, hashed.
func identityOf(t *testing.T, root string, paths []string) (id string, n int) {
	t.Helper()
	var lines []string
	for _, p := range paths {
		if strings.HasPrefix(p, "content/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		lines = append(lines, hex.EncodeToString(sum[:])+"  "+p+"\n")
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "")))
	return hex.EncodeToString(sum[:]), len(lines)
}

func tracked(t *testing.T, root string) []string {
	t.Helper()
	r := runIn(t, root, scratchEnv(), "git", "ls-files", "-z")
	if r.code != 0 {
		t.Fatalf("git ls-files: exit %d\n%s", r.code, r.stderr)
	}
	return strings.Split(strings.TrimSuffix(r.stdout, "\x00"), "\x00")
}

func TestTheBuildIdentity(t *testing.T) {
	// Each planted change, and whether it changes the identity. Whatever it does, the two
	// modes agree, and both agree with the formula.
	for _, c := range []struct {
		name    string
		plant   func(scratch)
		changes bool
	}{
		{"nothing", func(scratch) {}, false},
		{"a byte appended", func(s scratch) { s.write("server/main.go", "package main\n\n") }, true},
		{"a file added", func(s scratch) { s.write("docs/new.md", "new\n") }, true},
		{"a file renamed", func(s scratch) { s.git("mv", "server/main.go", "server/renamed.go") }, true},
		{"two files exchanging their contents", func(s scratch) {
			s.write("server/main.go", "package main // other\n")
			s.write("server/other.go", "package main\n")
		}, true},
		{"server/content/x", func(s scratch) { s.write("server/content/x", "x\n") }, true},
		{"Content/x", func(s scratch) { s.write("Content/x", "x\n") }, true},
		{"contents/x", func(s scratch) { s.write("contents/x", "x\n") }, true},
		{"a root file named content", func(s scratch) { s.write("content", "x\n") }, true},
		{"files under content/", func(s scratch) {
			s.write("content/page.json", "{}\n")
			s.write("content/deeper/content/page.json", "{}\n")
		}, false},
		{"a changed mode", func(s scratch) {
			if err := os.Chmod(filepath.Join(s.dir, "server/main.go"), 0o755); err != nil {
				s.t.Fatal(err)
			}
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := identityRepo(t)
			before := mustIdentity(t, s.dir, "git")
			c.plant(s)
			s.git("add", "--all")
			after := mustIdentity(t, s.dir, "git")
			if (before != after) != c.changes {
				t.Errorf("the identity was %s and is %s; want changed: %v", before, after, c.changes)
			}
			if want, _ := identityOf(t, s.dir, tracked(t, s.dir)); after != want {
				t.Errorf("git mode answers %s, the formula %s", after, want)
			}
			if walked := mustIdentity(t, s.export(), "walk"); walked != after {
				t.Errorf("walk over an export answers %s, git mode %s", walked, after)
			}
		})
	}

	t.Run("walk leaves .git out", func(t *testing.T) {
		t.Parallel()
		s := identityRepo(t)
		s.commit("first")
		want := mustIdentity(t, s.dir, "git")
		if got := mustIdentity(t, s.dir, "walk"); got != want {
			t.Errorf("walk beside a .git directory answers %s, git mode %s", got, want)
		}
		// In a linked worktree .git is a file.
		linked := filepath.Join(t.TempDir(), "linked")
		s.git("worktree", "add", "--quiet", "--detach", linked)
		if info, err := os.Lstat(filepath.Join(linked, ".git")); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("the linked worktree's .git is not a file: %v", err)
		}
		for _, mode := range []string{"git", "walk"} {
			if got := mustIdentity(t, linked, mode); got != want {
				t.Errorf("%s in a linked worktree answers %s, want %s", mode, got, want)
			}
		}
	})

	t.Run("git reads the tracked files alone", func(t *testing.T) {
		t.Parallel()
		s := identityRepo(t)
		want := mustIdentity(t, s.dir, "git")
		s.write("untracked.txt", "x\n")
		if got := mustIdentity(t, s.dir, "git"); got != want {
			t.Errorf("an untracked file changed git mode's answer from %s to %s", want, got)
		}
		if got := mustIdentity(t, s.dir, "walk"); got == want {
			t.Error("an untracked file did not change walk's answer: walk reads every file")
		}
	})

	t.Run("the caller's directory and locale change nothing", func(t *testing.T) {
		t.Parallel()
		s := identityRepo(t)
		want := mustIdentity(t, s.dir, "git")
		locale := otherLocale(t)
		t.Logf("the other locale: %q", locale)
		for _, dir := range []string{s.dir, filepath.Join(s.dir, "server"), t.TempDir()} {
			r := runIn(t, dir, scratchEnv("LC_ALL="+locale, "LANG="+locale), "bash", filepath.Join(s.dir, "ci/build-identity.sh"), "git")
			if r.code != 0 || r.stdout != want+"\n" {
				t.Errorf("from %s under %q: exit %d, printed %q, want %s\n%s", dir, locale, r.code, r.stdout, want, r.stderr)
			}
		}
	})

	t.Run("list prints what is hashed", func(t *testing.T) {
		t.Parallel()
		s := identityRepo(t)
		s.write("content/page.json", "{}\n")
		s.git("add", "--all")
		want := mustIdentity(t, s.dir, "git")
		r := identity(t, s.dir, "git", "list")
		if r.code != 0 {
			t.Fatalf("list: exit %d\n%s", r.code, r.stderr)
		}
		sum := sha256.Sum256([]byte(r.stdout))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("the printed list hashes to %s, the identity is %s", got, want)
		}
		wantContains(t, r.stdout, "  docs/two words.md\n")
		wantContains(t, r.stdout, "  -n\n")
		if strings.Contains(r.stdout, "content/page.json") {
			t.Errorf("the list holds a file under content/:\n%s", r.stdout)
		}
		wantContains(t, r.stderr, "build-identity: mode=git files=9\n")
	})

	// What the list could not name without doubt is refused, and nothing is printed.
	symlink := func(s scratch) {
		if err := os.Symlink("README.md", filepath.Join(s.dir, "link")); err != nil {
			s.t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name  string
		modes []string
		plant func(scratch)
		want  string
	}{
		{"a symbolic link", []string{"git", "walk"}, symlink, "not a regular file: link"},
		{"a tracked file missing from the working tree", []string{"git"}, func(s scratch) { s.remove("server/main.go") }, "not a regular file: server/main.go"},
		{"a submodule", []string{"git"}, func(s scratch) {
			head := s.commit("first")
			s.git("update-index", "--add", "--cacheinfo", "160000,"+head+",module")
			if err := os.Mkdir(filepath.Join(s.dir, "module"), 0o755); err != nil {
				s.t.Fatal(err)
			}
		}, "not a regular file: module"},
		{"a newline in a path", []string{"git", "walk"}, func(s scratch) { s.write("a\nb", "x\n") }, "a path holds a newline"},
		{"a carriage return in a path", []string{"git", "walk"}, func(s scratch) { s.write("a\rb", "x\n") }, "a path holds a newline"},
		{"a backslash in a path", []string{"git", "walk"}, func(s scratch) { s.write(`a\b`, "x\n") }, "a path holds a newline"},
		{"no file", []string{"git"}, func(s scratch) { s.git("rm", "--quiet", "--cached", "-r", ".") }, "no file to hash"},
		{"an unmerged index", []string{"git"}, func(s scratch) {
			s.commit("first")
			s.git("checkout", "--quiet", "-b", "side")
			s.write("README.md", "the side's\n")
			s.commit("side")
			s.git("checkout", "--quiet", "main")
			s.write("README.md", "the main line's\n")
			s.commit("main")
			// The merge conflicts and leaves README.md in three stages.
			if r := runIn(s.t, s.dir, scratchEnv(), "git", "merge", "--quiet", "side"); r.code != 1 {
				s.t.Fatalf("the planted merge ended %d, want a conflict: %s", r.code, r.stderr)
			}
		}, "the index holds an unmerged path"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := identityRepo(t)
			c.plant(s)
			// The missing file, the submodule and the empty index are planted in the index
			// itself or against it; the rest are files to track.
			if len(c.modes) == 2 {
				s.git("add", "--all")
			}
			for _, mode := range c.modes {
				r := identity(t, s.dir, mode)
				if r.code != 1 || r.stdout != "" {
					t.Errorf("%s: exit %d, printed %q; want exit 1 and nothing", mode, r.code, r.stdout)
				}
				wantContains(t, r.stderr, c.want)
			}
		})
	}

	t.Run("the usage errors", func(t *testing.T) {
		t.Parallel()
		s := identityRepo(t)
		for _, args := range [][]string{{}, {""}, {"list"}, {"auto"}, {"git", "lists"}, {"git", ""}, {"git", "identity"}, {"walk", "list", "more"}} {
			r := identity(t, s.dir, args...)
			if r.code != 2 || r.stdout != "" {
				t.Errorf("%q: exit %d, printed %q; want exit 2 and nothing", args, r.code, r.stdout)
			}
			wantContains(t, r.stderr, "usage: build-identity.sh git|walk [list]")
		}
	})
}

// otherLocale is a locale of this machine that sorts otherwise than C, or C.UTF-8 on a
// machine that has none, which is logged and proves nothing about sorting.
func otherLocale(t *testing.T) string {
	t.Helper()
	for _, l := range strings.Fields(runIn(t, ".", scratchEnv(), "locale", "-a").stdout) {
		r := runIn(t, ".", scratchEnv("LC_ALL="+l), "bash", "-c", `printf 'B\na\n_c\n' | sort`)
		if r.code == 0 && r.stdout != "B\n_c\na\n" {
			return l
		}
	}
	return "C.UTF-8"
}

// TestTheBuildIdentityOfThisTree holds the script's answer for the repository it is in to
// the formula, computed over git's own list of tracked files. It reads the tree and writes
// nothing. The locale is one that sorts otherwise, where the machine has one.
func TestTheBuildIdentityOfThisTree(t *testing.T) {
	want, n := identityOf(t, repoRoot, tracked(t, repoRoot))
	if n < 1000 {
		t.Fatalf("git lists %d files outside content/: the listing has failed", n)
	}
	info, err := os.Stat(filepath.FromSlash(identityScript))
	if err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("the script is not executable, and the workflow runs it by its path: %v", err)
	}
	locale := otherLocale(t)
	r := runIn(t, ".", scratchEnv("LC_ALL="+locale), identityScript, "git")
	if r.code != 0 || r.stdout != want+"\n" {
		t.Errorf("the script answers %q (exit %d) under %q, the formula %s over %d files\n%s", r.stdout, r.code, locale, want, n, r.stderr)
	}
	t.Logf("build identity %s over %d files, under the locale %q", want, n, locale)
}
