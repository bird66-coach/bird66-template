package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The content-only guard (AD-13), run as the workflow holds it: its script is taken out of
// .github/workflows/ci.yml and run under `bash -e`, as the runner runs a step that names no
// shell, in scratch repositories where each push is planted. What these cannot show is
// GitHub's part: the actor and the sender's type it gives a real bot's push.

// push is the event's values, as the guard step's env hands them over.
type push struct {
	event, actor, sender     string
	deleted, created, forced bool
	defaultBranch            string
	before, after            string
	wantLast                 string // what the last line printed must hold
	wantPass                 bool
}

const zeros = "0000000000000000000000000000000000000000"

// guardRepo is a repository whose default branch holds one commit, with files on both
// sides of the line the guard draws.
func guardRepo(t *testing.T) (s scratch, first string) {
	t.Helper()
	s = newScratch(t)
	s.write("README.md", "scratch\n")
	s.write("server/main.go", "package main\n")
	s.write(".github/workflows/ci.yml", "name: CI\n")
	s.write("content/page.json", "{}\n")
	first = s.commit("first")
	s.git("update-ref", "refs/remotes/origin/main", first)
	return s, first
}

func TestTheGuardHoldsABotsPush(t *testing.T) {
	script := filepath.Join(t.TempDir(), "guard.sh")
	if err := os.WriteFile(script, []byte(stepScript(t, "guard")), 0o644); err != nil {
		t.Fatal(err)
	}
	// Each plant makes its commits and returns the push. The actor and the sender are a
	// GitHub App's unless the case gives others.
	contentOnly := func(s scratch, first string) push {
		s.write("content/page.json", `{"a":1}`+"\n")
		return push{before: first, after: s.commit("content")}
	}
	codeChange := func(s scratch, first string) push {
		s.write("content/page.json", `{"a":1}`+"\n")
		s.commit("content")
		s.write("server/main.go", "package main // changed\n")
		return push{before: first, after: s.commit("code")}
	}
	pass := func(p push, last string) push { p.wantPass, p.wantLast = true, last; return p }
	refuse := func(p push, last string) push { p.wantLast = last; return p }
	const (
		held     = "nothing outside it"
		outside  = "the push changes a file outside content/"
		inCommit = "changes a file outside content/"
	)

	cases := []struct {
		name  string
		plant func(scratch, string) push
	}{
		// What passes.
		{"one commit under content/", func(s scratch, f string) push {
			return pass(contentOnly(s, f), "held to content/: 1 commits, "+held)
		}},
		{"the same push by a person", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.actor, p.sender = "someone", "User"
			return pass(p, "not a bot's push")
		}},
		{"an event that is not a push", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.event = "pull_request"
			return pass(p, "not a push")
		}},
		{"a [bot] login with sender type User, content only", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.sender = "User"
			return pass(p, held)
		}},
		{"a person's push that changes code", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.actor, p.sender = "someone", "User"
			return pass(p, "not a bot's push")
		}},
		{"a deleted branch", func(s scratch, f string) push {
			return pass(push{deleted: true, before: f, after: zeros}, "a bot deleted a branch")
		}},
		{"a new branch with a commit under content/", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.created, p.before = true, zeros
			return pass(p, "held to content/: 1 commits, "+held)
		}},
		{"a merge of two lines that each change only content/", func(s scratch, f string) push {
			s.git("checkout", "--quiet", "-b", "side")
			s.write("content/side.json", "{}\n")
			s.commit("side")
			s.git("checkout", "--quiet", "main")
			p := contentOnly(s, f)
			s.git("merge", "--quiet", "--no-ff", "-m", "merge", "side")
			p.after = s.git("rev-parse", "HEAD")
			return pass(p, "held to content/: 3 commits, "+held)
		}},

		// What is refused.
		{"a code change in the last commit", func(s scratch, f string) push {
			return refuse(codeChange(s, f), outside)
		}},
		{"sender type Bot, a login without the suffix, code changed", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.actor = "someone"
			return refuse(p, outside)
		}},
		{"a [bot] login, sender type User, code changed", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.sender = "User"
			return refuse(p, outside)
		}},
		{"a [bot] login, no sender type, code changed", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.sender = "-"
			return refuse(p, outside)
		}},
		{"a code change and its revert in one push", func(s scratch, f string) push {
			s.write("server/main.go", "package main // changed\n")
			s.commit("code")
			s.write("server/main.go", "package main\n")
			return refuse(push{before: f, after: s.commit("revert")}, inCommit)
		}},
		{"a file moved from server/ into content/", func(s scratch, f string) push {
			s.git("mv", "server/main.go", "content/main.go")
			return refuse(push{before: f, after: s.commit("move")}, outside)
		}},
		{"content/ replaced by a file named content", func(s scratch, f string) push {
			s.remove("content")
			s.write("content", "x\n")
			return refuse(push{before: f, after: s.commit("file")}, outside)
		}},
		{"content/ replaced by a symbolic link", func(s scratch, f string) push {
			s.remove("content")
			if err := os.Symlink("server", filepath.Join(s.dir, "content")); err != nil {
				s.t.Fatal(err)
			}
			return refuse(push{before: f, after: s.commit("link")}, outside)
		}},
		{"a directory whose name only begins with content", func(s scratch, f string) push {
			s.write("contents/x", "x\n")
			return refuse(push{before: f, after: s.commit("contents")}, outside)
		}},
		{"server/content/x", func(s scratch, f string) push {
			s.write("server/content/x", "x\n")
			return refuse(push{before: f, after: s.commit("deeper")}, outside)
		}},
		{"a workflow file", func(s scratch, f string) push {
			s.write(".github/workflows/ci.yml", "name: none\n")
			return refuse(push{before: f, after: s.commit("workflow")}, outside)
		}},
		{"an earlier commit the checkout does not hold", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.before = strings.Repeat("1", 40)
			return refuse(p, "the commit the branch held before the push is not in the checkout")
		}},
		{"an earlier commit of all zeros on a push that is not a creation", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.before = zeros
			return refuse(p, "the commit the branch held before the push is not in the checkout")
		}},
		{"a push marked forced that is otherwise held", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.forced = true
			return refuse(p, "a bot forced the branch")
		}},
		{"a new branch with a code commit", func(s scratch, f string) push {
			p := codeChange(s, f)
			p.created, p.before = true, zeros
			return refuse(p, outside)
		}},
		{"a new branch with no history in common", func(s scratch, f string) push {
			s.git("checkout", "--quiet", "--orphan", "alone")
			s.git("rm", "-r", "--quiet", "--force", ".")
			s.write("content/page.json", "{}\n")
			return refuse(push{created: true, before: zeros, after: s.commit("alone")}, "the new branch shares no history with the default branch")
		}},
		{"a content-only rewind not marked as forced", func(s scratch, f string) push {
			p := contentOnly(s, f)
			return refuse(push{before: p.after, after: f}, "the push does not build on what the branch held")
		}},
		{"a merge that brings code in through its second parent", func(s scratch, f string) push {
			s.git("checkout", "--quiet", "-b", "side")
			codeChange(s, f)
			s.git("checkout", "--quiet", "main")
			s.write("content/other.json", "{}\n")
			s.commit("content")
			s.git("merge", "--quiet", "--no-ff", "-m", "merge", "side")
			return refuse(push{before: f, after: s.git("rev-parse", "HEAD")}, outside)
		}},
		{"a default branch's name holding a space, a quote and a command", func(s scratch, f string) push {
			p := contentOnly(s, f)
			p.created, p.before = true, zeros
			p.defaultBranch = `main"; touch planted; echo " $(touch planted)`
			return refuse(p, "the new branch shares no history with the default branch")
		}},
		{"several thousand files changed", func(s scratch, f string) push {
			for i := 0; i < 3000; i++ {
				s.write(fmt.Sprintf("server/generated/a-file-with-quite-a-long-name-%04d.txt", i), "x\n")
			}
			return refuse(push{before: f, after: s.commit("many")}, outside)
		}},
		{"a commit whose tree is missing from the checkout", func(s scratch, f string) push {
			s.write("content/page.json", `{"b":1}`+"\n")
			tree := s.git("rev-parse", s.commit("holed")+"^{tree}")
			p := contentOnly(s, f)
			s.remove(filepath.Join(".git", "objects", tree[:2], tree[2:]))
			return refuse(p, "git could not compare")
		}},

		// Beyond the story's 29: ways round the comparison.
		{"content/ replaced by a submodule named content", func(s scratch, f string) push {
			s.git("rm", "-r", "--quiet", "--cached", "content")
			s.git("update-index", "--add", "--cacheinfo", "160000,"+f+",content")
			s.git("commit", "--quiet", "-m", "submodule")
			return refuse(push{before: f, after: s.git("rev-parse", "HEAD")}, outside)
		}},
		{"a submodule moved where .gitmodules says to ignore it", func(s scratch, f string) push {
			s.write(".gitmodules", "[submodule \"m\"]\n\tpath = m\n\turl = ./m\n\tignore = all\n")
			s.commit("a person's submodule")
			s.git("update-index", "--add", "--cacheinfo", "160000,"+f+",m")
			s.git("commit", "--quiet", "-m", "pinned")
			before := s.git("rev-parse", "HEAD")
			s.git("update-index", "--cacheinfo", "160000,"+before+",m")
			s.git("commit", "--quiet", "-m", "moved")
			return refuse(push{before: before, after: s.git("rev-parse", "HEAD")}, outside)
		}},
		{"a merge of a line with no first commit in common", func(s scratch, f string) push {
			s.git("checkout", "--quiet", "--orphan", "alone")
			s.git("rm", "-r", "--quiet", "--force", ".")
			s.write("content/alone.json", "{}\n")
			s.commit("alone")
			s.git("checkout", "--quiet", "main")
			s.git("merge", "--quiet", "--allow-unrelated-histories", "--no-ff", "-m", "merge", "alone")
			return refuse(push{before: f, after: s.git("rev-parse", "HEAD")}, "has no parent")
		}},
	}
	if len(cases) != 32 {
		t.Errorf("%d planted pushes, want the 29 and the 3 beyond them", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, first := guardRepo(t)
			p := c.plant(s, first)
			or := func(value, otherwise string) string {
				if value == "" {
					return otherwise
				}
				return value
			}
			sender := or(p.sender, "Bot")
			if sender == "-" {
				sender = ""
			}
			env := scratchEnv(
				"EVENT="+or(p.event, "push"), "ACTOR="+or(p.actor, "an-instance[bot]"), "SENDER_TYPE="+sender,
				fmt.Sprintf("DELETED=%v", p.deleted), fmt.Sprintf("CREATED=%v", p.created), fmt.Sprintf("FORCED=%v", p.forced),
				"DEFAULT_BRANCH="+or(p.defaultBranch, "main"), "BEFORE="+p.before, "AFTER="+p.after)
			want := 1
			if p.wantPass {
				want = 0
			}
			// From the root, as the step runs, and from a directory below it: the answer may
			// not depend on where a pathspec is read from.
			below := filepath.Join(s.dir, "below")
			if err := os.MkdirAll(below, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, dir := range []string{s.dir, below} {
				r := runIn(t, dir, env, "bash", "-e", script)
				lines := strings.Split(strings.TrimRight(r.stdout, "\n"), "\n")
				last := lines[len(lines)-1]
				if r.code != want || !strings.Contains(last, p.wantLast) || strings.HasPrefix(last, "REFUSED: ") == p.wantPass {
					t.Errorf("from %s: exit %d, last line %q; want exit %d and a last line holding %q, REFUSED first if it is a refusal\n%s\n%s", filepath.Base(dir), r.code, last, want, p.wantLast, tailOf(r.stdout), r.stderr)
				}
				if _, err := os.Lstat(filepath.Join(dir, "planted")); err == nil {
					t.Error("a value from the event was run as a command")
				}
			}
		})
	}
}

// tailOf is the end of a long output.
func tailOf(s string) string {
	if len(s) > 2000 {
		return "…" + s[len(s)-2000:]
	}
	return s
}
