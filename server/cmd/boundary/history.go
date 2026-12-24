package main

// The history scan (Story 2.10, decision 4).
//
// The tip scan reads the files the index holds. A seed added in one commit and removed
// in the next is gone from the tip, but a push has sent it to the host, where it stays
// readable by its commit's identifier to every account that can read the repository. So, with
// -history, the gate reads every commit a push or pull request brings, as denyscan's
// history scan does: the same exclusion, the same refusals, and merges read against
// their first parent.
//
// It reads each commit in two passes, which must count the same commits:
//   - the files: every blob the commit adds or changes is read WHOLE at its path, not
//     its added lines, because the gate's windows cross line breaks and a seed whose
//     first half was already in the file would be missed; every path it adds is read as
//     a path; a gitlink is read by its path only; a deletion gives nothing;
//   - the objects: every commit object, read WHOLE as one text: its message, its
//     author and committer (decision 5), and every other header line (a `gpgsig`
//     block, a `mergetag` block with its tagger, an `encoding` line), so nothing a
//     commit carries is skipped (code review of 7 October 2026, Groups G to J). The
//     seed windows are runs of adjacent tokens, so an identity's address and date
//     stand between its name and the next line: a seed cannot straddle two header
//     lines, and the whole read buys the lines, not a straddle.
//
// Seeds and pattern rules both run. Both list files are read from the index, as the
// tip scan reads them. The allow-list applies a row by path and digest, and history
// mode reports no row as stale: the tip scan judges that.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// runHistory scans every commit reachable from rev, leaving out those reachable from
// *exclude when it resolves. It returns 0 when nothing is found, 1 for a hit, and 2 for
// an input it cannot trust.
func runHistory(root, rev string, exclude *string, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "boundary: %v\n", err)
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
			fmt.Fprintf(stdout, "boundary: exclusion %s does not resolve; scanning every commit reachable from %s instead\n", *exclude, rev)
		}
	}

	entries, err := readIndex(root)
	if err != nil {
		return fail(err)
	}
	tracked := map[string]entry{}
	for _, e := range entries {
		tracked[e.path] = e
	}
	blobs, err := startCatFile(root, stderr)
	if err != nil {
		return fail(err)
	}
	defer blobs.close()
	list, allow, err := loadLists(tracked, blobs)
	if err != nil {
		return fail(err)
	}

	changes, err := readChanges(root, revs)
	if err != nil {
		return fail(err)
	}
	s := &scan{list: list, allow: allow, stdout: stdout}
	blobsRead, pathsRead := 0, 0
	for _, c := range changes {
		for _, f := range c.files {
			label := short(c.commit) + " " + printable(f.path)
			if f.status == 'A' {
				pathsRead++
				s.scanPath(f.path, label)
			}
			if f.mode == submoduleMode {
				continue
			}
			content, err := blobs.read(f.blob)
			if err != nil {
				return fail(err)
			}
			blobsRead++
			s.scanBlob(f.path, label, content)
		}
	}

	objects, err := readObjects(root, revs, blobs)
	if err != nil {
		return fail(err)
	}
	objectsRead := 0
	for _, o := range objects {
		// The object pass: the whole commit object, under the same seeds and patterns as
		// everything else, counted as it is read.
		s.scanBlob("", short(o.commit)+" (commit object)", o.body)
		objectsRead++
	}
	blobs.close()

	if len(objects) != len(changes) {
		return fail(fmt.Errorf("the object pass read %d commits and the file pass %d; the history scan must not pass by not scanning", len(objects), len(changes)))
	}
	if len(changes) == 0 && !excluded {
		return fail(fmt.Errorf("git log read no commit reachable from %s; the history scan must not pass by not scanning", rev))
	}

	fmt.Fprintf(stderr, "boundary: %d commits, %d blobs, %d paths, %d commit objects read, %d unallowed hits, %d pattern hits, %d allowed, %d allow-list rows, %d seed rows, %d one-token lengths, self-test passed\n",
		len(changes), blobsRead, pathsRead, objectsRead, s.hits, s.patternHits, s.allowed, len(allow), len(list.rows), len(list.runes))
	if s.hits > 0 || s.patternHits > 0 {
		return 1
	}
	return 0
}

// change is one commit's files, as git log --raw gives them.
type change struct {
	commit string
	files  []changedFile
}

// changedFile is one file a commit adds, changes or changes the type of. A deletion is
// not kept: it gives nothing to read.
type changedFile struct {
	mode   string
	blob   string
	status byte
	path   string
}

// rawArgs is the file pass's git log: whole raw records, NUL-separated, renames and
// copies off so every change is an add, a modify, a type change or a delete, a merge
// shown against its first parent, and submodules never ignored, since a tracked
// `.gitmodules` with `ignore = all` would otherwise drop an added gitlink's record and
// its path with it. The revisions follow --end-of-options.
func rawArgs(root string) []string {
	return []string{
		"-C", root, "-c", "diff.renames=false", "-c", "diff.ignoreSubmodules=none",
		"log", "--raw", "-z", "--no-abbrev", "--root", "--no-renames", "--no-color", "--no-show-signature",
		"--ignore-submodules=none", "--diff-merges=first-parent", "--format=commit %H", "--end-of-options",
	}
}

// readChanges runs the file pass and parses it. The output is `commit <sha>`, then the
// commit's file fields, all NUL-separated: each field is `:` (the first after a commit
// line has a newline before it), the two modes, the two blob ids and the status, and is
// followed by its path. An empty commit is a bare commit line. Anything else is an
// input the scan cannot trust.
func readChanges(root string, revs []string) ([]change, error) {
	cmd := exec.Command("git", append(rawArgs(root), revs...)...)
	cmd.Env = gitEnv()
	var gitErr bytes.Buffer
	cmd.Stderr = &gitErr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log (files) failed; the history scan must not pass by not scanning: %w: %s", err, bytes.TrimSpace(gitErr.Bytes()))
	}
	fields := strings.Split(string(out), "\x00")
	var changes []change
	for i := 0; i < len(fields); i++ {
		field := strings.TrimPrefix(fields[i], "\n")
		switch {
		case field == "" && i == len(fields)-1:
			// the end of the output
		case strings.HasPrefix(field, "commit "):
			changes = append(changes, change{commit: strings.TrimPrefix(field, "commit ")})
		case strings.HasPrefix(field, ":"):
			if len(changes) == 0 || i+1 >= len(fields) {
				return nil, errors.New("git log (files): a file record outside a commit; git's output is not what the scan reads")
			}
			meta := strings.Fields(field[1:])
			if len(meta) != 5 || len(meta[4]) != 1 {
				return nil, fmt.Errorf("git log (files): a file record the scan cannot read: %q", field)
			}
			i++
			path := fields[i]
			switch status := meta[4][0]; status {
			case 'A', 'M', 'T':
				c := &changes[len(changes)-1]
				c.files = append(c.files, changedFile{mode: meta[1], blob: meta[3], status: status, path: path})
			case 'D':
			default:
				return nil, fmt.Errorf("git log (files): status %q, which the scan does not read; git's output is not what the scan reads", meta[4])
			}
		default:
			return nil, fmt.Errorf("git log (files): a field the scan cannot read: %q", field)
		}
	}
	return changes, nil
}

// commitObject is one commit object, whole: its header (tree, parents, author,
// committer, and whatever else the writer put there) and its message.
type commitObject struct {
	commit string
	body   []byte
}

// readObjects runs the object pass: every commit the range holds, listed in a pass of
// its own, and each commit object read from the store itself, whole. `git log`'s `%B`
// stops a message at a NUL byte, so text after one would never be scanned, and `git
// log` shows nothing of a header line it does not know; the object cannot hide either.
// The scan reads the object as one text, so the author and the committer (Story 2.10,
// decision 5), a `gpgsig` block, a `mergetag` block's tagger, an `encoding` line, a
// second `author` line and the text after an address are all read. An object with no
// blank line, or whose
// header lacks an `author` or a `committer` line, is not what git writes, and is
// refused rather than read as if it were.
func readObjects(root string, revs []string, objects *catFile) ([]commitObject, error) {
	args := append([]string{"log", "--no-show-signature", "--format=%H", "--end-of-options"}, revs...)
	out, err := gitOutput(root, args...)
	if err != nil {
		return nil, fmt.Errorf("git log (objects) failed; the history scan must not pass by not scanning: %w", err)
	}
	var read []commitObject
	for _, sha := range strings.Fields(out) {
		body, err := objects.object(sha, "commit")
		if err != nil {
			return nil, fmt.Errorf("the history scan must not pass by not scanning: %w", err)
		}
		header, _, found := bytes.Cut(body, []byte("\n\n"))
		if !found {
			return nil, fmt.Errorf("git cat-file: commit %s has no message after its header; git's output is not what the scan reads", sha)
		}
		if !hasIdentityLines(header) {
			return nil, fmt.Errorf("git cat-file: commit %s: the header lacks an author or a committer line; git's output is not what the scan reads", sha)
		}
		read = append(read, commitObject{commit: sha, body: body})
	}
	return read, nil
}

// hasIdentityLines reports whether a commit header holds an `author` and a `committer`
// line. It is a check on git's output, not the scan: the scan reads the whole object.
func hasIdentityLines(header []byte) bool {
	author, committer := false, false
	for _, line := range strings.Split(string(header), "\n") {
		author = author || strings.HasPrefix(line, "author ")
		committer = committer || strings.HasPrefix(line, "committer ")
	}
	return author && committer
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

// short is a commit's first twelve hex characters.
func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}
