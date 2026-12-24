package main

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The report step (AD-13, AD-21), run as the workflow holds it, against a bare repository
// on disk reached through GITHUB_SERVER_URL and GITHUB_REPOSITORY. What this cannot show is
// GitHub's part: that the header authenticates, and that the push starts no run.

// reportBench is one bare repository and what the runner gives the step.
type reportBench struct {
	t                     *testing.T
	script, bare          string
	temp, bin, log, stops string // RUNNER_TEMP, the stubs first on the path, git's arguments, sleep's
	server                string
}

// reportToken is no token's shape, and long enough that GNU base64 would wrap it.
var reportToken = strings.Repeat("not-a-token.", 12)

func newReportBench(t *testing.T) *reportBench {
	t.Helper()
	dir := t.TempDir()
	b := &reportBench{t: t, script: filepath.Join(dir, "report.sh"), temp: filepath.Join(dir, "temp"), bin: filepath.Join(dir, "bin"),
		log: filepath.Join(dir, "git.log"), stops: filepath.Join(dir, "sleep.log"), server: filepath.Join(dir, "server")}
	b.bare = filepath.Join(b.server, "owner", "name.git")
	for _, d := range []string{b.temp, b.bin, b.bare} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if r := runIn(t, dir, scratchEnv(), "git", "init", "--quiet", "--bare", b.bare); r.code != 0 {
		t.Fatalf("git init --bare: %s", r.stderr)
	}
	b.file(b.script, stepScript(t, "report"), 0o644)
	// sleep waits for nothing and says what it was asked for.
	b.file(filepath.Join(b.bin, "sleep"), "#!/bin/sh\necho \"$*\" >>\""+b.stops+"\"\n", 0o755)
	b.gitStub("")
	return b
}

func (b *reportBench) file(path, body string, mode os.FileMode) {
	b.t.Helper()
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		b.t.Fatal(err)
	}
}

// gitStub puts a git first on the path that logs its arguments and the header it was
// handed, runs the fault given, and is then the real git.
func (b *reportBench) gitStub(fault string) {
	b.t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		b.t.Fatalf("git must be on the path: %v", err)
	}
	b.file(filepath.Join(b.bin, "git"), "#!/bin/sh\necho \"$*\" >>\""+b.log+"\"\n"+
		"printf '%s=%s' \"$GIT_CONFIG_KEY_0\" \"$GIT_CONFIG_VALUE_0\" >\""+b.log+".header\"\n"+
		fault+"exec \""+real+"\" \"$@\"\n", 0o755)
}

// hook makes the bare repository refuse the first n pushes.
func (b *reportBench) hook(n string) {
	b.t.Helper()
	b.file(filepath.Join(b.bare, "hooks", "pre-receive"),
		"#!/bin/sh\necho x >>refused\n[ \"$(wc -l <refused)\" -gt "+n+" ]\n", 0o755)
}

func (b *reportBench) report(body string) { b.file(filepath.Join(b.temp, "report.json"), body, 0o644) }

// run runs the step for a commit and checks what holds in every case: no output and no
// argument of any git command holds the token.
func (b *reportBench) run(sha string, code int, wantOut string) {
	b.t.Helper()
	env := scratchEnv("PATH="+b.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"RUNNER_TEMP="+b.temp, "GITHUB_SERVER_URL="+b.server, "GITHUB_REPOSITORY=owner/name", "GITHUB_SHA="+sha, "GH_TOKEN="+reportToken)
	r := runIn(b.t, b.server, env, "bash", "-e", b.script)
	if r.code != code || !strings.Contains(r.stdout, wantOut) {
		b.t.Errorf("exit %d, want %d and %q\n%s\n%s", r.code, code, wantOut, r.stdout, r.stderr)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + reportToken))
	args, _ := os.ReadFile(b.log)
	for where, text := range map[string]string{"the step's output": r.stdout + r.stderr, "a git command line": string(args)} {
		if strings.Contains(text, reportToken) || strings.Contains(text, encoded[:40]) {
			b.t.Errorf("%s holds the token", where)
		}
	}
	if len(args) > 0 {
		header, err := os.ReadFile(b.log + ".header")
		if want := "http.extraheader=AUTHORIZATION: basic " + encoded; err != nil || string(header) != want {
			b.t.Errorf("git's last command was handed the header %q (%v), want %q", header, err, want)
		}
	}
}

// bareGit reads the bare repository. --git-dir, since a machine whose safe.bareRepository
// is explicit refuses to find one by its directory.
func (b *reportBench) bareGit(args ...string) string {
	b.t.Helper()
	r := runIn(b.t, b.server, scratchEnv(), "git", append([]string{"--git-dir", b.bare}, args...)...)
	if r.code != 0 {
		b.t.Fatalf("git %s: exit %d\n%s", strings.Join(args, " "), r.code, r.stderr)
	}
	return strings.TrimRight(r.stdout, "\n")
}

// holds checks the branch: how many commits, and every file with its body.
func (b *reportBench) holds(commits string, files map[string]string) {
	b.t.Helper()
	if got := b.bareGit("rev-list", "--count", reportBranch); got != commits {
		b.t.Errorf("the branch has %s commits, want %s", got, commits)
	}
	listed := strings.Fields(b.bareGit("ls-tree", "-r", "--name-only", reportBranch))
	if len(listed) != len(files) {
		b.t.Errorf("the branch holds %q, want %d files", listed, len(files))
	}
	for path, body := range files {
		if got := b.bareGit("show", reportBranch+":"+path); got != strings.TrimRight(body, "\n") {
			b.t.Errorf("%s holds %q, want %q", path, got, body)
		}
	}
}

// empty checks that no branch was made.
func (b *reportBench) empty() {
	b.t.Helper()
	if refs := b.bareGit("for-each-ref"); refs != "" {
		b.t.Errorf("the repository holds %q, want no branch", refs)
	}
}

func (b *reportBench) slept(want string) {
	b.t.Helper()
	got, _ := os.ReadFile(b.stops)
	if s := strings.Join(strings.Fields(string(got)), " "); s != want {
		b.t.Errorf("the step waited %q seconds, want %q", s, want)
	}
}

func TestTheReportStepCommitsTheReport(t *testing.T) {
	one, two := strings.Repeat("a1", 20), strings.Repeat("b2", 20)
	path := func(sha string) string { return sha + "/report.json" }
	for name, run := range map[string]func(*reportBench){
		"no report file": func(b *reportBench) {
			b.run(one, 1, "no report was written")
			b.empty()
		},
		"no branch yet": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "committed the report for "+one)
			b.holds("1", map[string]string{path(one): "{\"n\": 1}\n"})
			const bot = "github-actions[bot] <41898282+github-actions[bot]@users.noreply.github.com>"
			if got, want := b.bareGit("log", "-1", "--format=%P|%an <%ae>|%cn <%ce>|%B", reportBranch), "|"+bot+"|"+bot+"|report for "+one; strings.TrimSpace(got) != want {
				b.t.Errorf("the commit reads %q, want no parent, the workflow's bot twice and the message: %q", got, want)
			}
			if got := b.bareGit("ls-tree", "-r", reportBranch); !strings.HasPrefix(got, "100644 blob ") {
				b.t.Errorf("the report's entry is %q, want a regular file", got)
			}
			if refs := strings.Fields(b.bareGit("for-each-ref", "--format=%(refname)")); len(refs) != 1 || refs[0] != reportBranch {
				b.t.Errorf("the step wrote %q, want the one branch", refs)
			}
			b.slept("")
		},
		"the same report again": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "committed the report for "+one)
			b.run(one, 0, "the report for "+one+" is already on the branch")
			b.holds("1", map[string]string{path(one): "{\"n\": 1}\n"})
		},
		"a second commit's report": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "committed the report for "+one)
			b.report("{\"n\": 2}\n")
			b.run(two, 0, "committed the report for "+two)
			b.holds("2", map[string]string{path(one): "{\"n\": 1}\n", path(two): "{\"n\": 2}\n"})
		},
		"a changed report for the same commit": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "committed the report for "+one)
			b.report("{\"n\": 2}\n")
			b.run(two, 0, "committed the report for "+two)
			b.report("{\"n\": 3}\n")
			b.run(one, 0, "committed the report for "+one)
			b.holds("3", map[string]string{path(one): "{\"n\": 3}\n", path(two): "{\"n\": 2}\n"})
		},
		"a push refused once": func(b *reportBench) {
			b.hook("1")
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "the push was refused (attempt 1 of 3)\ncommitted the report for "+one)
			b.holds("1", map[string]string{path(one): "{\"n\": 1}\n"})
			b.slept("10")
		},
		"a push refused three times": func(b *reportBench) {
			b.hook("3")
			b.report("{\"n\": 1}\n")
			b.run(one, 1, "the push was refused (attempt 3 of 3)")
			b.empty()
			b.slept("10 20 30")
		},
		"a remote that is not there": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			if err := os.Rename(b.bare, b.bare+".gone"); err != nil {
				b.t.Fatal(err)
			}
			b.run(one, 1, "the remote did not answer (attempt 3 of 3)")
			b.slept("10 20 30")
		},
		"a fetch that fails once": func(b *reportBench) {
			b.report("{\"n\": 1}\n")
			b.run(one, 0, "committed the report for "+one)
			b.gitStub("if [ \"$1\" = fetch ] && [ ! -e \"$0.failed\" ]; then : >\"$0.failed\"; exit 128; fi\n")
			b.report("{\"n\": 2}\n")
			b.run(two, 0, "the branch could not be fetched (attempt 1 of 3)\ncommitted the report for "+two)
			b.holds("2", map[string]string{path(one): "{\"n\": 1}\n", path(two): "{\"n\": 2}\n"})
			b.slept("10")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run(newReportBench(t))
		})
	}
}
