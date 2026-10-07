package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// The history tests build their own scratch repositories, commit by commit, with the
// fixed identity of cleanGit. Every seed planted is the canary; no test reads the real
// repository's history.

// commit stages everything and commits with the message.
func (r *scratchRepo) commit(message string) string {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", message)
	return strings.TrimSpace(r.git("rev-parse", "HEAD"))
}

// history runs the gate's history mode on the repository, one writer for both streams.
func (r *scratchRepo) history(args ...string) (int, string) {
	var out bytes.Buffer
	code := cli(append(args, r.dir), &out, &out)
	return code, out.String()
}

// TestHistoryReadsEachCommit (decision 4): each case is a scratch repository whose tip
// is clean, so only the history scan can find the seed.
func TestHistoryReadsEachCommit(t *testing.T) {
	w := canaryWords()

	t.Run("a seed whose second half an in-range commit adds on the next line", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"notes.md": "It reads " + w[0] + " " + w[1] + "\n"})
		base := r.commit("base")
		r.write("notes.md", "It reads "+w[0]+" "+w[1]+"\n"+w[2]+" "+w[3]+" and stops.\n")
		r.commit("the second half")
		r.write("notes.md", "clean\n")
		r.commit("cleaned")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, " notes.md:1: boundary seed "+canaryDigest(t)) {
			t.Errorf("exit %d, want 1 and the straddling seed:\n%s", code, out)
		}
	})

	t.Run("a seed added then removed before the tip", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("notes.md", "It says "+phrase()+".\n")
		r.commit("planted")
		r.write("notes.md", "clean\n")
		r.commit("removed")
		if code, out := r.gate(); code != 0 {
			t.Fatalf("the tip scan sees the removed seed, so this case proves nothing: exit %d\n%s", code, out)
		}
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "notes.md:1: boundary seed") {
			t.Errorf("exit %d, want 1 and the removed seed:\n%s", code, out)
		}
	})

	t.Run("a seed in a commit message", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("README.md", "still clean\n")
		r.commit("a message naming " + phrase())
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):6: boundary seed") {
			t.Errorf("exit %d, want 1 and the message hit:\n%s", code, out)
		}
	})

	t.Run("a seed in a path the range adds", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("docs/"+strings.Join(w, "-")+".md", "clean\n")
		r.commit("a new file")
		r.git("rm", "-q", "docs/"+strings.Join(w, "-")+".md")
		r.commit("gone")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, ".md: (path) boundary seed") {
			t.Errorf("exit %d, want 1 and the path hit:\n%s", code, out)
		}
		// The counts: the add is one blob and one path, the deletion nothing (code
		// review of 7 October 2026).
		if !strings.Contains(out, "boundary: 2 commits, 1 blobs, 1 paths, 2 commit objects read,") {
			t.Errorf("want 2 commits, 1 blob, 1 path and 2 commit objects read:\n%s", out)
		}
	})

	t.Run("a seed only a merge adds, in its resolution", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"notes.md": "one\ntwo\n"})
		base := r.commit("base")
		r.git("checkout", "-q", "-b", "side")
		r.write("notes.md", "one\nside\n")
		r.commit("side")
		// A seed a side-branch commit adds and the next removes, before the merge: only
		// walking every commit the merge brings, not the first-parent line, finds it
		// (code review of 7 October 2026).
		r.write("side.md", "It says "+phrase()+".\n")
		r.commit("side planted")
		r.git("rm", "-q", "side.md")
		r.commit("side cleaned")
		r.git("checkout", "-q", "-")
		r.write("notes.md", "main\ntwo\n")
		r.commit("main")
		r.gitTry("merge", "-q", "--no-commit", "--no-ff", "side")
		r.write("notes.md", "It says "+phrase()+".\n")
		r.git("add", "-A")
		r.git("commit", "-q", "--no-edit")
		r.write("notes.md", "clean\n")
		r.commit("cleaned")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, " notes.md:1: boundary seed") {
			t.Errorf("exit %d, want 1 and the merge's own seed:\n%s", code, out)
		}
		if !strings.Contains(out, " side.md:1: boundary seed") {
			t.Errorf("the side branch's removed seed was not read:\n%s", out)
		}
		// side, side planted, side cleaned, main, the merge, cleaned: six commits; the
		// blobs are side's notes.md, side.md, main's notes.md, the merge's notes.md
		// against its first parent, and cleaned's notes.md.
		if !strings.Contains(out, "boundary: 6 commits, 5 blobs, 1 paths, 6 commit objects read,") {
			t.Errorf("want 6 commits, 5 blobs, 1 path and 6 commit objects read:\n%s", out)
		}
	})

	t.Run("a seed in a submodule's path a tracked .gitmodules says to ignore", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		path := "vendor/" + strings.Join(w, "-")
		r.write(".gitmodules", "[submodule \"s\"]\n\tpath = "+path+"\n\turl = ./s\n\tignore = all\n")
		r.git("update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("a", 40)+","+path)
		r.git("add", ".gitmodules")
		r.git("commit", "-q", "-m", "a submodule")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, ": (path) boundary seed") || !strings.Contains(out, "boundary: 1 commits, 1 blobs, 2 paths,") {
			t.Errorf("exit %d, want 1, the gitlink's path hit and 2 paths read (code review of 7 October 2026):\n%s", code, out)
		}
	})

	t.Run("a seed after a NUL byte in a commit message", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		tree := strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
		// git commit refuses a NUL, so the object is written by hand, as a hostile push
		// could write it; git log's %B stops at the NUL (code review of 7 October 2026).
		object := "tree " + tree + "\nparent " + base + "\nauthor A <a@example.com> 1700000000 +0000\ncommitter A <a@example.com> 1700000000 +0000\n\nbefore the byte\x00It says " + phrase() + ".\n"
		cmd := exec.Command("git", "-C", r.dir, "hash-object", "-t", "commit", "-w", "--literally", "--stdin")
		cmd.Stdin = strings.NewReader(object)
		sha, err := cmd.Output()
		if err != nil {
			t.Fatalf("hash-object: %v", err)
		}
		r.git("update-ref", "HEAD", strings.TrimSpace(string(sha)))
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):6: boundary seed") {
			t.Errorf("exit %d, want 1 and the message hit after the NUL:\n%s", code, out)
		}
	})

	t.Run("a seed in an excluded commit is not reported", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"notes.md": "It says " + phrase() + ".\n"})
		r.commit("planted")
		r.write("notes.md", "clean\n")
		base := r.commit("removed")
		r.write("README.md", "more\n")
		r.commit("in range")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 0 || strings.Contains(out, "boundary seed") || !strings.Contains(out, "boundary: 1 commits,") {
			t.Errorf("exit %d, want 0 with one commit read and no hit:\n%s", code, out)
		}
	})

	t.Run("a pattern hit in history", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("x.go", "// a ["+"LEG"+"AL D-"+"02] cite\n")
		r.commit("tagged")
		r.write("x.go", "// clean\n")
		r.commit("untagged")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, " x.go:1: pattern rule 1 (tag) hits") || !strings.Contains(out, " 1 pattern hits") {
			t.Errorf("exit %d, want 1 and the pattern hit:\n%s", code, out)
		}
	})
}

// TestHistoryRefusesAShallowClone: exit 2, naming the refusal.
func TestHistoryRefusesAShallowClone(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "one\n"})
	r.commit("one")
	r.write("README.md", "two\n")
	r.commit("two")
	clone := &scratchRepo{t: t, dir: t.TempDir()}
	if out, err := clone.gitTry("clone", "-q", "--depth", "1", "file://"+r.dir, clone.dir); err != nil {
		t.Fatalf("shallow clone: %v\n%s", err, out)
	}
	code, out := clone.history("-history", "HEAD")
	if code != 2 || !strings.Contains(out, "a shallow clone hides history") {
		t.Errorf("exit %d, want 2 naming the shallow clone:\n%s", code, out)
	}
}

// TestAnUnresolvedExclusionWidens: an all-zero exclusion reads every commit and says
// so; an empty range with a resolved exclusion exits 0.
func TestAnUnresolvedExclusionWidens(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "one\n"})
	r.commit("one")
	r.write("README.md", "two\n")
	r.commit("two")
	r.write("README.md", "three\n")
	head := r.commit("three")
	code, out := r.history("-history", "HEAD", "-exclude", strings.Repeat("0", 40))
	if code != 0 || !strings.Contains(out, "does not resolve; scanning every commit") || !strings.Contains(out, "boundary: 3 commits,") {
		t.Errorf("exit %d, want 0, the widening line and 3 commits:\n%s", code, out)
	}
	code, out = r.history("-history", "HEAD", "-exclude", head)
	if code != 0 || !strings.Contains(out, "boundary: 0 commits,") {
		t.Errorf("exit %d, want 0 and 0 commits for an empty range:\n%s", code, out)
	}
}

// TestHistoryReportsNoRowStale: an allow-list row the history did not use is not an
// error in history mode.
func TestHistoryReportsNoRowStale(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	r.write(allowPath, emptyAllow+"README.md\t"+canaryDigest(t)+"\ta row nothing uses\n")
	base := r.commit("base")
	r.write("README.md", "still clean\n")
	r.commit("in range")
	code, out := r.history("-history", "HEAD", "-exclude", base)
	if code != 0 || strings.Contains(out, "stale") {
		t.Errorf("exit %d, want 0 with no stale row:\n%s", code, out)
	}
}

// TestAnAllowRowWithAnEmptyPathIsRefused (code review of 7 October 2026): a row with no
// path would match the messages, which are scanned under no path; it stops the run
// before the scan, in both modes.
func TestAnAllowRowWithAnEmptyPathIsRefused(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	r.write(allowPath, emptyAllow+"\t"+canaryDigest(t)+"\ta row with no path\n")
	base := r.commit("base")
	r.write("README.md", "still clean\n")
	r.commit("a message naming " + phrase())
	if code, out := r.history("-history", "HEAD", "-exclude", base); code != 2 || !strings.Contains(out, "the path is empty") {
		t.Errorf("history: exit %d, want 2 naming the empty path:\n%s", code, out)
	}
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "the path is empty") {
		t.Errorf("tree: exit %d, want 2 naming the empty path:\n%s", code, out)
	}
}

// TestHistoryReadsTheCommitObject (Story 2.10, decision 5; code review of 7 October
// 2026, Groups G to J): the history scan reads each commit object whole, so a seed or a
// refused pattern in the author, the committer or any other header line is refused, and a clean range counts the objects it read.
// An in-range commit with one parent has its author on line 3 and its committer on line
// 4; the message starts on line 6. No case plants a seed split across two lines of the
// header: the seed windows are runs of adjacent tokens, and an address and a date stand
// between one name and the next. The author is planted with `--author`, the committer
// through git's environment, which the scratch repositories take their fixed identity
// from; the other headers are written by hand, as a hostile push could write them.
func TestHistoryReadsTheCommitObject(t *testing.T) {
	w := canaryWords()

	// writeObject stores a commit object as given and points HEAD at it.
	writeObject := func(t *testing.T, r *scratchRepo, object string) {
		t.Helper()
		cmd := exec.Command("git", "-C", r.dir, "hash-object", "-t", "commit", "-w", "--literally", "--stdin")
		cmd.Stdin = strings.NewReader(object)
		sha, err := cmd.Output()
		if err != nil {
			t.Fatalf("hash-object: %v", err)
		}
		r.git("update-ref", "HEAD", strings.TrimSpace(string(sha)))
	}
	// header is a hand-written commit's first lines, up to and including the committer.
	header := func(r *scratchRepo, base string) string {
		tree := strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
		return "tree " + tree + "\nparent " + base + "\nauthor A <a@example.com> 1700000000 +0000\ncommitter A <a@example.com> 1700000000 +0000\n"
	}
	seedLines := func(out string) int { return strings.Count(out, "boundary seed") }

	t.Run("a seed in the author", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("README.md", "still clean\n")
		r.git("add", "-A")
		r.git("commit", "-q", "-m", "a clean message", "--author="+titled(w)+" <someone@example.invalid>")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):3: boundary seed") || seedLines(out) != 1 {
			t.Errorf("exit %d, want 1 and one hit, on the author's line:\n%s", code, out)
		}
	})

	t.Run("a seed in the committer", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("README.md", "still clean\n")
		t.Setenv("GIT_COMMITTER_NAME", titled(w))
		r.commit("a clean message")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):4: boundary seed") || seedLines(out) != 1 {
			t.Errorf("exit %d, want 1 and one hit, on the committer's line:\n%s", code, out)
		}
	})

	t.Run("a refused pattern in the author's address", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("README.md", "still clean\n")
		r.git("add", "-A")
		// The short name, built from fragments so this file never holds it.
		r.git("commit", "-q", "-m", "a clean message", "--author=Someone <"+"L"+"PG"+"@example.invalid>")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):3: pattern rule 2 (short-name) hits") || seedLines(out) != 0 {
			t.Errorf("exit %d, want 1, a pattern hit on the author's line and no seed hit:\n%s", code, out)
		}
	})

	t.Run("a seed in a mergetag block's tagger", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		object := header(r, base) + "mergetag object " + base + "\n type commit\n tag v1\n tagger " + titled(w) + " <t@example.invalid> 1700000000 +0000\n \n a tag\n\na clean message\n"
		writeObject(t, r, object)
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):8: boundary seed") {
			t.Errorf("exit %d, want 1 and the tagger's line:\n%s", code, out)
		}
	})

	t.Run("a seed in a gpgsig block's continuation line", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		object := header(r, base) + "gpgsig -----BEGIN PGP SIGNATURE-----\n Comment: " + titled(w) + "\n -----END PGP SIGNATURE-----\n\na clean message\n"
		writeObject(t, r, object)
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):6: boundary seed") {
			t.Errorf("exit %d, want 1 and the signature's comment line:\n%s", code, out)
		}
	})

	t.Run("a seed in a header line git does not know", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		object := header(r, base) + "note " + phrase() + "\n\na clean message\n"
		writeObject(t, r, object)
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):5: boundary seed") {
			t.Errorf("exit %d, want 1 and the unknown line:\n%s", code, out)
		}
	})

	t.Run("a seed in the first of two author lines", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		tree := strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
		object := "tree " + tree + "\nparent " + base + "\nauthor " + titled(w) + " <first@example.invalid> 1700000000 +0000\nauthor B <b@example.com> 1700000000 +0000\ncommitter A <a@example.com> 1700000000 +0000\n\na clean message\n"
		writeObject(t, r, object)
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):3: boundary seed") {
			t.Errorf("exit %d, want 1 and the first author line:\n%s", code, out)
		}
	})

	t.Run("a seed after the address, where the date belongs", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		tree := strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
		object := "tree " + tree + "\nparent " + base + "\nauthor A <a@example.com> " + phrase() + " 1700000000 +0000\ncommitter A <a@example.com> 1700000000 +0000\n\na clean message\n"
		writeObject(t, r, object)
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 1 || !strings.Contains(out, "(commit object):3: boundary seed") {
			t.Errorf("exit %d, want 1 and the text after the address:\n%s", code, out)
		}
	})

	t.Run("a header lacking a committer line is refused", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		tree := strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
		writeObject(t, r, "tree "+tree+"\nparent "+base+"\nauthor A <a@example.com> 1700000000 +0000\n\na clean message\n")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 2 || !strings.Contains(out, "lacks an author or a committer line") {
			t.Errorf("exit %d, want 2 and the refusal:\n%s", code, out)
		}
	})

	t.Run("a clean range counts the commit objects it read", func(t *testing.T) {
		r := plantRepo(t, map[string]string{"README.md": "clean\n"})
		base := r.commit("base")
		r.write("README.md", "still clean\n")
		r.commit("one")
		r.write("README.md", "clean again\n")
		r.commit("two")
		code, out := r.history("-history", "HEAD", "-exclude", base)
		if code != 0 || !strings.Contains(out, "boundary: 2 commits, 2 blobs, 0 paths, 2 commit objects read,") {
			t.Errorf("exit %d, want 0 and 2 commit objects read:\n%s", code, out)
		}
	})
}

// TestTheHistoryFlags: -exclude without -history, and an empty value of either, are
// refused.
func TestTheHistoryFlags(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	r.commit("one")
	for _, args := range [][]string{
		{"-exclude", "HEAD"},
		{"-history", ""},
		{"-history", "HEAD", "-exclude", ""},
		{"-history", "HEAD", "-generate"},
	} {
		if code, out := r.history(args...); code != 2 {
			t.Errorf("%v: exit %d, want 2:\n%s", args, code, out)
		}
	}
}
