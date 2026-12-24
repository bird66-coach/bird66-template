package main

// The history scan (Story 1.6, decision 10).
//
// The tip scan reads the files a commit holds. A key added in one commit and removed in
// the next is gone from the tip, but it is still in the history, and a push has sent it
// to the host. So the added lines of each commit a push or pull request brings are read
// against the same secret rules, one commit's own patch at a time: a net diff over the
// range would show neither side of a key added and removed inside it.
//
// `git log -p`'s default output is not safe to parse (round one, git 2.54): it hides a
// binary or binary-attributed file's lines, prints an added line starting `++ ` as
// `+++ …`, puts a trailing tab after a name with a space and C-quotes a non-ASCII one,
// and local configuration can drop the root commit's patch, the `b/` prefix, or merge
// `-U0` hunks across context lines. Every flag in logArgs is there for one of those, and
// the parser reads by hunk with no line-length limit. Anything it does not expect is an
// input it cannot trust, and fails the scan (exit 2) rather than passing it.
//
// A second pass reads every commit's message against the same rules (code review of
// 30 September 2026): a key pasted into a message reaches the host as surely as one in a
// file. The two passes must read the same number of commits, or the scan fails.
//
// The product's git runs with the environment variables that override its command line
// removed (gitEnv): GIT_DIFF_OPTS takes precedence over -U0 and would turn every scan red,
// and GIT_DIR or GIT_WORK_TREE would point it at another repository.

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"mentor.example/server/core"
)

// historyHit names the commit, file and rule of a key in an added line. Like secretHit,
// it holds no matched text.
type historyHit struct {
	rule, commit, path string
}

// runHistory scans the added lines of every commit reachable from rev, leaving out those
// reachable from *exclude when it resolves. It returns 0 when no key is found, 1 for a
// key, and 2 for an input it cannot trust.
func runHistory(root, rev string, exclude *string, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "denyscan:", err)
		return 2
	}

	shallow, err := gitOutput(root, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return fail(fmt.Errorf("cannot tell whether the clone is shallow; the history scan must not pass by not scanning: %w", err))
	}
	if strings.TrimSpace(shallow) != "false" {
		return fail(errors.New("a shallow clone hides history; the history scan must not pass by not scanning"))
	}

	head, ok := resolveCommit(root, rev)
	if !ok {
		return fail(fmt.Errorf("-history %s does not resolve to a commit", rev))
	}
	revs := []string{head}
	excluded := false
	if exclude != nil {
		// An exclusion that does not resolve (GitHub's all-zero `before` on a new branch,
		// or a base a force push made unreachable) is dropped. That only widens the scan.
		if sha, ok := resolveCommit(root, *exclude); ok {
			revs = append(revs, "^"+sha)
			excluded = true
		} else {
			fmt.Fprintf(stdout, "denyscan: exclusion %s does not resolve; scanning every commit reachable from %s instead\n", *exclude, rev)
		}
	}

	cmd := exec.Command("git", append(logArgs(root), revs...)...)
	cmd.Env = gitEnv()
	var gitErr bytes.Buffer
	cmd.Stderr = &gitErr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fail(fmt.Errorf("git log: %w", err))
	}
	if err := cmd.Start(); err != nil {
		return fail(fmt.Errorf("git log: %w", err))
	}

	var hits []historyHit
	commits, added, parseErr := parsePatches(bufio.NewReader(out), func(commit, path string, line []byte) {
		for _, r := range core.KeyRules {
			for range r.Find(line) {
				hits = append(hits, historyHit{rule: r.ID, commit: commit, path: path})
			}
		}
	})
	if parseErr != nil {
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()

	// Every hit is printed before an input error ends the run, so a git failure or an
	// output the parser refuses never hides a key already found.
	for _, h := range hits {
		fmt.Fprintf(stderr, "SECRET [%s] %s %s\n", h.rule, short(h.commit), displayPath(h.path))
	}
	if parseErr != nil {
		return fail(fmt.Errorf("history scan: %w", parseErr))
	}
	if waitErr != nil {
		return fail(fmt.Errorf("git log failed; the history scan must not pass by not scanning: %w: %s", waitErr, bytes.TrimSpace(gitErr.Bytes())))
	}
	if commits == 0 && !excluded {
		return fail(fmt.Errorf("git log read no commit reachable from %s; the history scan must not pass by not scanning", rev))
	}

	messageHits, messages, err := scanMessages(root, revs)
	for _, h := range messageHits {
		fmt.Fprintf(stderr, "SECRET [%s] %s (commit message)\n", h.rule, short(h.commit))
	}
	hits = append(hits, messageHits...)
	if err != nil {
		return fail(err)
	}
	if messages != commits {
		return fail(fmt.Errorf("the message pass read %d commits and the patch pass %d; the history scan must not pass by not scanning", messages, commits))
	}

	if len(hits) > 0 {
		fmt.Fprintf(stdout, "denyscan: %d commits and %d added lines scanned for secrets\n", commits, added)
		fmt.Fprintf(stderr, "denyscan: %d secret(s) in the commits scanned; revoke each key at its vendor: removing it from the tree does not remove it from the history\n", len(hits))
		return 1
	}
	fmt.Fprintf(stdout, "denyscan: %d commits and %d added lines scanned for secrets; none found\n", commits, added)
	return 0
}

// logArgs is the git log command, fixed against local configuration, one mechanism per
// setting: --root beats log.showRoot, the prefix flags beat diff.noprefix, and
// diff.interHunkContext=0 keeps -U0 hunks apart. --text reads binary files, as the tip
// scan does. --diff-merges=first-parent shows a merge's own changes, and the walk still
// visits every parent's commits. The revisions follow --end-of-options.
func logArgs(root string) []string {
	return []string{
		"-C", root, "-c", "diff.interHunkContext=0",
		"log", "-p", "--text", "--root", "--no-ext-diff", "--no-textconv", "--no-color",
		"--src-prefix=a/", "--dst-prefix=b/",
		"-U0", "--diff-merges=first-parent", "--format=commit %H", "--end-of-options",
	}
}

// scanMessages reads every commit's message in revs and runs the secret rules on it. It
// returns the hits and the number of commits read. Messages are read NUL-separated, in a
// pass of their own: a message can hold `diff --git` or `@@` lines, which would break the
// patch parser if the two were one stream.
func scanMessages(root string, revs []string) ([]historyHit, int, error) {
	args := append([]string{"log", "-z", "--format=%H%n%B", "--end-of-options"}, revs...)
	out, err := gitOutput(root, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("git log (messages) failed; the history scan must not pass by not scanning: %w", err)
	}
	var hits []historyHit
	read := 0
	for _, entry := range strings.Split(out, "\x00") {
		if entry == "" {
			continue
		}
		read++
		sha, message, _ := strings.Cut(entry, "\n")
		for _, r := range core.KeyRules {
			for range r.Find([]byte(message)) {
				hits = append(hits, historyHit{rule: r.ID, commit: sha})
			}
		}
	}
	return hits, read, nil
}

// gitEnv is the process environment without the variables that override git's command
// line or redirect it to another repository. GIT_CONFIG_GLOBAL and GIT_CONFIG_NOSYSTEM
// stay: logArgs beats every setting a configuration file can carry, and the tests prove
// it through them.
func gitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		switch {
		case key == "GIT_DIFF_OPTS", key == "GIT_EXTERNAL_DIFF", key == "GIT_DIR", key == "GIT_WORK_TREE",
			key == "GIT_INDEX_FILE", key == "GIT_OBJECT_DIRECTORY", key == "GIT_ALTERNATE_OBJECT_DIRECTORIES",
			key == "GIT_NAMESPACE", key == "GIT_CONFIG_PARAMETERS", key == "GIT_CONFIG_COUNT",
			strings.HasPrefix(key, "GIT_CONFIG_KEY_"), strings.HasPrefix(key, "GIT_CONFIG_VALUE_"):
			continue
		}
		env = append(env, kv)
	}
	return env
}

// gitOutput runs one git command in root under gitEnv and returns its stdout.
func gitOutput(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = gitEnv()
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(bytes.TrimSpace(exit.Stderr)) > 0 {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, bytes.TrimSpace(exit.Stderr))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

// resolveCommit resolves a revision to a commit's sha.
func resolveCommit(root, rev string) (string, bool) {
	sha, err := gitOutput(root, "rev-parse", "--verify", "--quiet", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", false
	}
	sha = strings.TrimSpace(sha)
	return sha, sha != ""
}

// hunkHeader is `@@ -a,b +c,d @@`; a count left out is 1.
var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+\d+(?:,(\d+))? @@`)

// parsePatches reads git log's patch output and calls added for each added line's bytes,
// after the `+`. It returns the number of commits and added lines read.
func parsePatches(r *bufio.Reader, added func(commit, path string, line []byte)) (int, int, error) {
	var (
		commit, path      string
		inFile, inHeader  bool
		minus, plus       int
		commits, addedNum int
	)
	for {
		raw, err := r.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return commits, addedNum, fmt.Errorf("read git log: %w", err)
		}
		if len(raw) == 0 && err == io.EOF {
			break
		}
		line := bytes.TrimSuffix(raw, []byte("\n"))

		if minus > 0 || plus > 0 {
			switch {
			case len(line) > 0 && line[0] == '+' && plus > 0:
				plus--
				addedNum++
				added(commit, path, line[1:])
			case len(line) > 0 && line[0] == '-' && minus > 0:
				minus--
			case len(line) > 0 && line[0] == '\\':
				// "\ No newline at end of file"
			default:
				return commits, addedNum, fmt.Errorf("commit %s, %s: a line inside a hunk that is neither an added nor a removed line; git's patch output is not what the scan reads", short(commit), displayPath(path))
			}
			if err == io.EOF {
				break
			}
			continue
		}

		switch {
		case bytes.HasPrefix(line, []byte("commit ")):
			commit = string(line[len("commit "):])
			commits++
			inFile, inHeader = false, false
		case bytes.HasPrefix(line, []byte("diff --git ")):
			inFile, inHeader, path = true, true, ""
		case inHeader && bytes.HasPrefix(line, []byte("+++ ")):
			p, err := patchPath(string(line[len("+++ "):]))
			if err != nil {
				return commits, addedNum, fmt.Errorf("commit %s: %w", short(commit), err)
			}
			path = p
		case bytes.HasPrefix(line, []byte("@@")):
			m := hunkHeader.FindSubmatch(line)
			if !inFile || m == nil {
				return commits, addedNum, fmt.Errorf("commit %s: a hunk header git's patch output should not hold here: %q", short(commit), line)
			}
			inHeader = false
			var countErr error
			if minus, plus, countErr = counts(m[1], m[2]); countErr != nil {
				return commits, addedNum, fmt.Errorf("commit %s: %w: %q", short(commit), countErr, line)
			}
			if plus > 0 && path == "" {
				return commits, addedNum, fmt.Errorf("commit %s: a hunk adds lines to a file with no name", short(commit))
			}
		}
		// Anything else outside a hunk is a header line (index, mode, rename, ---), a
		// "\ No newline" marker after a hunk's last line, or the blank line after a
		// commit line.
		if err == io.EOF {
			break
		}
	}
	if minus > 0 || plus > 0 {
		return commits, addedNum, fmt.Errorf("commit %s, %s: git's output ended inside a hunk", short(commit), displayPath(path))
	}
	return commits, addedNum, nil
}

// counts reads a hunk header's removed and added counts; a count left out is 1. A count
// the parser cannot read is an error, never a hunk passed over: the header regexp admits
// only digits, so this is reached only by a number too large to hold.
func counts(minus, plus []byte) (int, int, error) {
	one := func(b []byte) (int, error) {
		if b == nil {
			return 1, nil
		}
		n, err := strconv.Atoi(string(b))
		if err != nil {
			return 0, fmt.Errorf("a hunk count the scan cannot read: %w", err)
		}
		return n, nil
	}
	m, err := one(minus)
	if err != nil {
		return 0, 0, err
	}
	p, err := one(plus)
	if err != nil {
		return 0, 0, err
	}
	return m, p, nil
}

// patchPath reads the name on a `+++ ` line: "" for a deleted file, else the path
// without git's `b/`. Git adds one trailing tab after any name holding a space, OUTSIDE
// the quotes when the name is also quoted, so the tab is stripped first in both cases. A
// quoted name is then unquoted. Never strip a tab after unquoting: git quotes any name
// that holds one.
func patchPath(name string) (string, error) {
	if name == "/dev/null" {
		return "", nil
	}
	name = strings.TrimSuffix(name, "\t")
	if strings.HasPrefix(name, `"`) {
		u, err := unquoteC(name)
		if err != nil {
			return "", err
		}
		name = u
	}
	rest, ok := strings.CutPrefix(name, "b/")
	if !ok {
		return "", fmt.Errorf("the file name %q does not start with b/; git's diff prefix is not what the scan reads", name)
	}
	return rest, nil
}

// unquoteC reverses git's C-style quoting of a path: backslash escapes and three-digit
// octal bytes.
func unquoteC(q string) (string, error) {
	if len(q) < 2 || q[0] != '"' || q[len(q)-1] != '"' {
		return "", fmt.Errorf("the quoted file name %q is not closed", q)
	}
	s := q[1 : len(q)-1]
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		i++
		if i >= len(s) {
			return "", fmt.Errorf("the quoted file name %q ends in a backslash", q)
		}
		switch e := s[i]; e {
		case 'a':
			b.WriteByte('\a')
		case 'b':
			b.WriteByte('\b')
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'v':
			b.WriteByte('\v')
		case 'f':
			b.WriteByte('\f')
		case 'r':
			b.WriteByte('\r')
		case '"', '\\':
			b.WriteByte(e)
		case '0', '1', '2', '3':
			if i+2 >= len(s) || !isOctal(s[i+1]) || !isOctal(s[i+2]) {
				return "", fmt.Errorf("the quoted file name %q holds a short octal escape", q)
			}
			b.WriteByte((e-'0')<<6 | (s[i+1]-'0')<<3 | (s[i+2] - '0'))
			i += 2
		default:
			return "", fmt.Errorf("the quoted file name %q holds an unknown escape \\%c", q, e)
		}
	}
	return b.String(), nil
}

func isOctal(c byte) bool { return c >= '0' && c <= '7' }

// short is a commit's first twelve hex characters.
func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}

// displayPath prints a path as it is, or quoted when it holds a control character, so a
// name cannot break a line of the output.
func displayPath(p string) string {
	if strings.IndexFunc(p, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return strconv.Quote(p)
	}
	return p
}
