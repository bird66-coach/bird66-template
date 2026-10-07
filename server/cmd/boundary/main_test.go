package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// Every scratch repository below is built by git under a fixed configuration, and the
// gate's own git runs under it too: CI's runners have no git identity, and a
// developer's global settings must not change a result. Every seed a test plants is
// the canary, decoded from its constant; no test holds a seed of the archived material.

var cleanGit = []string{
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=boundary test", "GIT_AUTHOR_EMAIL=boundary@example.invalid",
	"GIT_COMMITTER_NAME=boundary test", "GIT_COMMITTER_EMAIL=boundary@example.invalid",
}

// repoRoot finds the repository root by walking up to the seed list.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "ci", "boundary-seeds.tsv")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repository root not found (looking for ci/boundary-seeds.tsv)")
	return ""
}

// realList loads the real seed list from disk.
func realList(t *testing.T) *seedList {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "ci", "boundary-seeds.tsv"))
	if err != nil {
		t.Fatalf("read the real list: %v", err)
	}
	l, err := parseSeeds(body)
	if err != nil {
		t.Fatalf("the real list does not load: %v", err)
	}
	return l
}

// canaryDigest is the hex digest of the canary's 4-token seed under the real salt.
func canaryDigest(t *testing.T) string {
	return hexOf(digest(realList(t).salt, canarySeed()))
}

const emptyAllow = "# header only\n"

type scratchRepo struct {
	t   *testing.T
	dir string
}

// plantRepo makes a scratch repository holding copies of the real seed list and an
// empty allow-list, writes the named files, and stages everything (B6).
func plantRepo(t *testing.T, files map[string]string) *scratchRepo {
	t.Helper()
	for _, kv := range cleanGit {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
	r := &scratchRepo{t: t, dir: t.TempDir()}
	list, err := os.ReadFile(filepath.Join(repoRoot(t), "ci", "boundary-seeds.tsv"))
	if err != nil {
		t.Fatalf("read the real list: %v", err)
	}
	r.write(seedsPath, string(list))
	r.write(allowPath, emptyAllow)
	for name, body := range files {
		r.write(name, body)
	}
	r.git("init", "-q")
	r.git("add", "-A")
	return r
}

func (r *scratchRepo) write(name, body string) {
	r.t.Helper()
	path := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *scratchRepo) read(name string) string {
	r.t.Helper()
	body, err := os.ReadFile(filepath.Join(r.dir, filepath.FromSlash(name)))
	if err != nil {
		r.t.Fatal(err)
	}
	return string(body)
}

func (r *scratchRepo) git(args ...string) string {
	r.t.Helper()
	out, err := r.gitTry(args...)
	if err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

func (r *scratchRepo) gitTry(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", r.dir}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// gate runs the gate on the repository with one writer shared by both streams, so the
// order of what it prints is kept.
func (r *scratchRepo) gate() (int, string) {
	var out bytes.Buffer
	code := cli([]string{r.dir}, &out, &out)
	return code, out.String()
}

func phrase() string { return canarySeed() }

func titled(words []string) string {
	var b strings.Builder
	for _, w := range words {
		rs := []rune(w)
		b.WriteString(string(unicode.ToUpper(rs[0])) + string(rs[1:]))
	}
	return b.String()
}

var summaryLine = regexp.MustCompile(`(?m)^boundary: \d+ files, \d+ unallowed hits, \d+ pattern hits, \d+ allowed, \d+ allow-list rows, \d+ seed rows, \d+ one-token lengths, self-test passed$`)

// TestACleanRepositoryPasses: no hit, exit 0, and the summary line.
func TestACleanRepositoryPasses(t *testing.T) {
	code, out := plantRepo(t, map[string]string{"README.md": "# A clean tree\n"}).gate()
	l := realList(t)
	want := fmt.Sprintf("boundary: 3 files, 0 unallowed hits, 0 pattern hits, 0 allowed, 0 allow-list rows, %d seed rows, %d one-token lengths, self-test passed", len(l.rows), len(l.runes))
	if code != 0 || !strings.Contains(out, want) {
		t.Errorf("exit %d, want %q:\n%s", code, want, out)
	}
}

// TestAStagedCanaryFails names a relative path, the line and the full digest.
func TestAStagedCanaryFails(t *testing.T) {
	r := plantRepo(t, map[string]string{"docs/notes.md": "# Notes\n\nIt says " + phrase() + ".\n"})
	code, out := r.gate()
	want := "docs/notes.md:3: boundary seed " + canaryDigest(t) + " matches \"" + phrase() + "\""
	if code != 1 || !strings.Contains(out, want) {
		t.Errorf("exit %d, want 1 and %q:\n%s", code, want, out)
	}
	if strings.Contains(out, r.dir) {
		t.Error("an absolute path was printed")
	}
}

// TestTheIndexIsWhatIsRead: an unstaged canary is not seen, and a list broken on disk
// only still loads from the index.
func TestTheIndexIsWhatIsRead(t *testing.T) {
	r := plantRepo(t, map[string]string{"notes.md": "clean\n"})
	r.write("notes.md", phrase()+"\n")
	r.write("new.md", phrase()+"\n")
	r.write(seedsPath, "broken on disk\n")
	if code, out := r.gate(); code != 0 {
		t.Errorf("exit %d, want 0 (the working tree is not read):\n%s", code, out)
	}
}

// TestUntrustedInputExitsTwo: a list or an allow-list not in the index, a list without
// the canary's rows, and an unmerged entry each stop the run.
func TestUntrustedInputExitsTwo(t *testing.T) {
	r := plantRepo(t, nil)
	r.git("rm", "-q", "--cached", seedsPath)
	if code, out := r.gate(); code != 2 || !strings.Contains(out, seedsPath+" is not in the index") {
		t.Errorf("list not in the index: exit %d:\n%s", code, out)
	}

	r = plantRepo(t, nil)
	r.git("rm", "-q", "--cached", allowPath)
	if code, out := r.gate(); code != 2 || !strings.Contains(out, allowPath+" is not in the index") {
		t.Errorf("allow-list not in the index: exit %d:\n%s", code, out)
	}

	r = plantRepo(t, nil)
	r.write(seedsPath, goodSalt+"\nrunes\t8\n1\t"+hex64("1")+"\n")
	r.git("add", seedsPath)
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "self-test failed") {
		t.Errorf("list without the canary: exit %d:\n%s", code, out)
	}

	// The real list with its runes row taken out: the scan refuses it before the
	// self-test, which would otherwise pass four of its six samples.
	r = plantRepo(t, nil)
	var kept []string
	for _, line := range strings.Split(r.read(seedsPath), "\n") {
		if !strings.HasPrefix(line, "runes\t") {
			kept = append(kept, line)
		}
	}
	r.write(seedsPath, strings.Join(kept, "\n"))
	r.git("add", seedsPath)
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "no runes row") {
		t.Errorf("list without a runes row: exit %d:\n%s", code, out)
	}

	r = plantRepo(t, map[string]string{"a.txt": "one\n"})
	r.git("commit", "-q", "-m", "one")
	r.git("checkout", "-q", "-b", "other")
	r.write("a.txt", "two\n")
	r.git("commit", "-q", "-am", "two")
	r.git("checkout", "-q", "-")
	r.write("a.txt", "three\n")
	r.git("commit", "-q", "-am", "three")
	if _, err := r.gitTry("merge", "-q", "other"); err == nil {
		t.Fatal("the merge did not conflict")
	}
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "a.txt is unmerged") {
		t.Errorf("unmerged entry: exit %d:\n%s", code, out)
	}
}

// TestTheAllowList: a row that matches a hit allows it; a stale row, an unknown digest
// and an untracked path each exit 2.
func TestTheAllowList(t *testing.T) {
	d := canaryDigest(t)
	r := plantRepo(t, map[string]string{
		"notes.md": phrase() + "\n",
		allowPath:  emptyAllow + "notes.md\t" + d + "\ta test of an allowed hit\n",
	})
	if code, out := r.gate(); code != 0 || !strings.Contains(out, "0 unallowed hits, 0 pattern hits, 1 allowed, 1 allow-list rows") || strings.Contains(out, "notes.md:") {
		t.Errorf("an allowed hit: exit %d:\n%s", code, out)
	}

	for _, c := range []struct {
		name, row, want string
	}{
		{"a stale row", "README.md\t" + d + "\tno hit here\n", allowPath + ":2: the row allowed nothing in this run"},
		{"an unknown digest", "README.md\t" + hex64("0") + "\tnot on the list\n", allowPath + ":2: the digest is not on the seed list"},
		{"a digest that is not hex", "README.md\tnot-a-digest\tnot on the list\n", allowPath + ":2: the digest is not on the seed list"},
		{"an untracked path", "gone.md\t" + d + "\tno such file\n", allowPath + ":2: gone.md is not a tracked file"},
	} {
		r := plantRepo(t, map[string]string{"README.md": "clean\n", allowPath: emptyAllow + c.row})
		if code, out := r.gate(); code != 2 || !strings.Contains(out, c.want) || !summaryLine.MatchString(out) {
			t.Errorf("%s: exit %d, want 2 and %q:\n%s", c.name, code, c.want, out)
		}
	}
}

// TestAHitInsideATokenNamesThePartAndTheToken: the line prints the row's digest, the
// part that matched and the token it sits in, so the reader can find it.
func TestAHitInsideATokenNamesThePartAndTheToken(t *testing.T) {
	joined := canaryJoined()
	r := plantRepo(t, map[string]string{"notes.md": "get" + joined + "app\n"})
	code, out := r.gate()
	want := "notes.md:1: boundary seed " + hexOf(digest(realList(t).salt, joined)) + " matches \"" + joined + "\" inside \"get" + joined + "app\""
	if code != 1 || !strings.Contains(out, want) {
		t.Errorf("exit %d, want 1 and %q:\n%s", code, want, out)
	}
}

// TestAPathWithAControlCharacterPrintsOnOneLine: a tracked path holding a newline is
// quoted in the hit line, so the line still names one file.
func TestAPathWithAControlCharacterPrintsOnOneLine(t *testing.T) {
	r := plantRepo(t, map[string]string{"a\nb.txt": phrase() + "\n"})
	code, out := r.gate()
	if code != 1 || !strings.Contains(out, `"a\nb.txt":1: boundary seed`) {
		t.Errorf("exit %d:\n%s", code, out)
	}
}

// TestPrintable: a path prints as it is unless it holds something a terminal would not
// print in place: a control character, a line or paragraph separator, a direction
// override or an invalid byte.
func TestPrintable(t *testing.T) {
	for _, plain := range []string{"docs/a b.md", "docs/caf\u00e9/\u65e5\u672c.txt", `a"b\c.txt`} {
		if got := printable(plain); got != plain {
			t.Errorf("%q printed as %s", plain, got)
		}
	}
	for _, odd := range []string{"a\nb", "a\tb", "a\x1bb", "a\u2028b", "a\u2029b", "a\u202eb", "a\u200bb", "a\xffb"} {
		got := printable(odd)
		if got == odd || !strings.HasPrefix(got, `"`) || strings.ContainsAny(got, "\n\t\u2028\u2029\u202e\u200b\xff") {
			t.Errorf("%q printed as %s, want it quoted and escaped", odd, got)
		}
	}
}

// TestAnUnmergedPathWithANewlinePrintsOnOneLine: the unmerged refusal quotes the path as
// a hit line does.
func TestAnUnmergedPathWithANewlinePrintsOnOneLine(t *testing.T) {
	r := plantRepo(t, nil)
	blob := strings.TrimSpace(r.git("hash-object", "-w", seedsPath))
	cmd := exec.Command("git", "-C", r.dir, "update-index", "-z", "--index-info")
	cmd.Stdin = strings.NewReader("100644 " + blob + " 1\ta\nb.txt\x00")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git update-index: %v\n%s", err, out)
	}
	if code, out := r.gate(); code != 2 || !strings.Contains(out, `boundary: "a\nb.txt" is unmerged`) {
		t.Errorf("exit %d, want 2 and the path quoted:\n%s", code, out)
	}
}

// TestAHitAcrossTokensNamesThePartAndTheTokens (code review 2, the decision): a seed
// whose last word carries a plural is a hit in every spelling, by its joined row, and
// the line prints the part and the tokens it runs across.
func TestAHitAcrossTokensNamesThePartAndTheTokens(t *testing.T) {
	w := canaryWords()
	joined := canaryJoined()
	d := hexOf(digest(realList(t).salt, joined))
	for _, c := range []struct {
		name, body, across string
	}{
		{"spaced", strings.Join(w, " ") + "s\n", strings.Join(w, " ") + "s"},
		{"PascalCase", "class " + titled(w) + "s {}\n", strings.Join(w, " ") + "s"},
		{"snake_case", strings.Join(w, "_") + "2 = 1\n", strings.Join(w, " ") + "2"},
		{"kebab-case", "name: " + strings.Join(w, "-") + "es\n", strings.Join(w, " ") + "es"},
		{"two words joined", w[0] + w[1] + " " + w[2] + " " + w[3] + "\n", w[0] + w[1] + " " + w[2] + " " + w[3]},
	} {
		r := plantRepo(t, map[string]string{"notes.md": c.body})
		code, out := r.gate()
		want := "notes.md:1: boundary seed " + d + " matches \"" + joined + "\" across \"" + c.across + "\""
		if code != 1 || !strings.Contains(out, want) || !strings.Contains(out, " 1 unallowed hits") {
			t.Errorf("%s: exit %d, want 1, one hit and %q:\n%s", c.name, code, want, out)
		}
	}
	// The seed as it is listed is one hit, by its own row: its joined row is not
	// reported as well.
	r := plantRepo(t, map[string]string{"notes.md": phrase() + "\n"})
	if code, out := r.gate(); code != 1 || !strings.Contains(out, " 1 unallowed hits") || strings.Contains(out, " across ") {
		t.Errorf("the seed itself: exit %d, want one hit and no part:\n%s", code, out)
	}
}

// TestARowHitInBothReadingsIsReportedOnce: a blob that starts with a UTF-16 mark is read
// two ways, and a row both readings hit is one hit.
func TestARowHitInBothReadingsIsReportedOnce(t *testing.T) {
	r := plantRepo(t, map[string]string{"plant.dat": string(utf32Bytes(phrase(), binary.LittleEndian, true))})
	if code, out := r.gate(); code != 1 || !strings.Contains(out, " 1 unallowed hits") {
		t.Errorf("exit %d, want 1 and one hit:\n%s", code, out)
	}
}

// TestAHitInsideAVeryLongTokenPrintsAShortLine: the token around a part is cut.
func TestAHitInsideAVeryLongTokenPrintsAShortLine(t *testing.T) {
	r := plantRepo(t, map[string]string{"notes.md": canaryJoined() + strings.Repeat("x", 5000) + "\n"})
	code, out := r.gate()
	line, _, _ := strings.Cut(out, "\n")
	if code != 1 || !strings.Contains(line, "inside \""+canaryJoined()) || !strings.Contains(line, "…") || len(line) > 600 {
		t.Errorf("exit %d, want 1 and a cut token; the hit line is %d bytes", code, len(line))
	}
}

// TestAllowingAPathHitNeedsARowForTheAllowListToo: the row that allows a hit in a path
// writes that path into the allow-list, which is itself scanned, so the allow-list needs
// a row of its own, as its header says.
func TestAllowingAPathHitNeedsARowForTheAllowListToo(t *testing.T) {
	d := canaryDigest(t)
	path := "docs/" + strings.Join(canaryWords(), "-") + ".txt"
	row := path + "\t" + d + "\tthe file is named for the phrase\n"
	r := plantRepo(t, map[string]string{path: "", allowPath: emptyAllow + row})
	if code, out := r.gate(); code != 1 || !strings.Contains(out, allowPath+":2: boundary seed") || !strings.Contains(out, "1 unallowed hits, 0 pattern hits, 1 allowed") {
		t.Errorf("one row: exit %d, want 1 naming the allow-list's own line:\n%s", code, out)
	}
	r = plantRepo(t, map[string]string{path: "", allowPath: emptyAllow + row + allowPath + "\t" + d + "\tthe row above names the path\n"})
	if code, out := r.gate(); code != 0 || !strings.Contains(out, "0 unallowed hits, 0 pattern hits, 2 allowed, 2 allow-list rows") {
		t.Errorf("two rows: exit %d, want 0:\n%s", code, out)
	}
}

// TestAMissingObjectStopsTheRun: a blob the object database does not hold is refused,
// with no summary. git reports it on its stdout, so this proves nothing about stderr.
func TestAMissingObjectStopsTheRun(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	r.git("update-index", "--add", "--cacheinfo", "100644,"+strings.Repeat("cd", 20)+",gone.txt")
	code, out := r.gate()
	if code != 2 || !strings.Contains(out, "is not a blob the gate can read") || summaryLine.MatchString(out) {
		t.Errorf("exit %d, want 2 and the refusal, with no summary:\n%s", code, out)
	}
}

// TestGitsOwnStderrReachesTheGatesWriter: a loose object overwritten with bytes that do
// not inflate makes git cat-file complain on its stderr, and that complaint is printed
// through the writer the gate was given.
func TestGitsOwnStderrReachesTheGatesWriter(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "a line no other file holds\n"})
	blob := strings.TrimSpace(r.git("rev-parse", ":README.md"))
	object := filepath.Join(r.dir, ".git", "objects", blob[:2], blob[2:])
	if err := os.Chmod(object, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(object, []byte("not a zlib stream"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := r.gate()
	if code != 2 || !strings.Contains(out, "error: ") || summaryLine.MatchString(out) {
		t.Errorf("exit %d, want 2 and git's own error line, with no summary:\n%s", code, out)
	}
}

// TestWhatGitWritesComesBeforeTheSummary: on a run that completes, a line git wrote to
// its stderr is printed through the gate's writer above the summary, which stays the
// last line. git here is a wrapper that writes one line and then runs the real git.
func TestWhatGitWritesComesBeforeTheSummary(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	bin := t.TempDir()
	wrapper := "#!/bin/sh\necho 'warning: a line from git' >&2\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	code, out := r.gate()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if code != 0 || len(lines) != 2 || lines[0] != "warning: a line from git" || !summaryLine.MatchString(lines[1]) {
		t.Errorf("exit %d, want 0, git's line and then the summary:\n%s", code, out)
	}
}

// TestAnAbortClassRowStopsTheRun: a two-column row beside a staged canary exits 2 before
// the self-test and the scan, so there is no hit and no summary line.
func TestAnAbortClassRowStopsTheRun(t *testing.T) {
	r := plantRepo(t, map[string]string{
		"notes.md": phrase() + "\n",
		allowPath:  emptyAllow + "notes.md\t" + canaryDigest(t) + "\n",
	})
	code, out := r.gate()
	if code != 2 || strings.Contains(out, "boundary seed") || summaryLine.MatchString(out) {
		t.Errorf("exit %d, want 2 with no hit and no summary:\n%s", code, out)
	}
}

// TestHitsComeBeforeTheCollectedErrors: with one writer for both streams, the hit is
// printed first, the row error after it, and the summary last; the error does not hide
// the hit.
func TestHitsComeBeforeTheCollectedErrors(t *testing.T) {
	r := plantRepo(t, map[string]string{
		"notes.md":  phrase() + "\n",
		"README.md": "clean\n",
		allowPath:   emptyAllow + "README.md\t" + canaryDigest(t) + "\tstale\n",
	})
	code, out := r.gate()
	hit := strings.Index(out, "notes.md:1: boundary seed")
	stale := strings.Index(out, allowPath+":2: the row allowed nothing")
	summary := strings.Index(out, "boundary: 4 files, 1 unallowed hits")
	if code != 2 || hit < 0 || stale < hit || summary < stale {
		t.Errorf("exit %d; hit at %d, row error at %d, summary at %d:\n%s", code, hit, stale, summary, out)
	}
}

// TestThePlants (AC 5): the canary planted in each language and each form turns the
// gate red, one repository at a time, naming the file and the line.
func TestThePlants(t *testing.T) {
	w := canaryWords()
	p := phrase()
	for _, c := range []struct {
		name, file, body, want string
	}{
		{"go string", "server/core/plant.go", "package core\n\nvar s = \"" + p + "\"\n", "server/core/plant.go:3:"},
		{"go comment", "server/core/plant.go", "package core\n\n// " + p + "\n", "server/core/plant.go:3:"},
		{"sql comment", "schema/0002_plant.sql", "-- " + p + "\nSELECT 1;\n", "schema/0002_plant.sql:1:"},
		{"sql string", "schema/0002_plant.sql", "SELECT 1;\nSELECT '" + p + "';\n", "schema/0002_plant.sql:2:"},
		{"markdown", "docs/plant.md", "# Plant\n\n" + p + "\n", "docs/plant.md:3:"},
		{"tsv cell", "ci/plant.tsv", "a\tb\n1\t" + p + "\n", "ci/plant.tsv:2:"},
		{"json value", "plant.json", "{\n  \"k\": \"" + p + "\"\n}\n", "plant.json:2:"},
		{"swift", "ios/Plant.swift", "let s = \"" + p + "\"\n", "ios/Plant.swift:1:"},
		{"kotlin", "android/Plant.kt", "val s = \"" + p + "\"\n", "android/Plant.kt:1:"},
		{"typescript", "web/plant.ts", "export const s = '" + p + "';\n", "web/plant.ts:1:"},
		{"javascript", "web/plant.js", "const s = \"" + p + "\";\n", "web/plant.js:1:"},
		{"svelte", "web/Plant.svelte", "<script>\n</script>\n<p>" + p + "</p>\n", "web/Plant.svelte:3:"},
		{"html", "web/plant.html", "<!doctype html>\n<p>" + p + "</p>\n", "web/plant.html:2:"},
		{"css", "web/plant.css", "/* " + p + " */\n", "web/plant.css:1:"},
		{"camelCase embedded", "ios/Plant.swift", "let before" + titled(w) + "After = 1\n", "ios/Plant.swift:1:"},
		{"PascalCase", "android/Plant.kt", "class " + titled(w) + " {}\n", "android/Plant.kt:1:"},
		{"snake_case", "server/plant.py", strings.Join(w, "_") + " = 1\n", "server/plant.py:1:"},
		{"SCREAMING_SNAKE_CASE prefix", ".env.example", strings.ToUpper(strings.Join(w, "_")) + "_URL=x\n", ".env.example:1:"},
		{"kebab-case", "ci/plant.yml", "name: " + strings.Join(w, "-") + "\n", "ci/plant.yml:1:"},
		{"dotted", "plant.properties", strings.Join(w, ".") + "=1\n", "plant.properties:1:"},
		{"joined lowercase", "plant.txt", "id: " + strings.Join(w, "") + "\n", "plant.txt:1:"},
		{"a path component", "docs/" + strings.Join(w, "-") + "/empty.txt", "", "docs/" + strings.Join(w, "-") + "/empty.txt: (path) boundary seed"},
		{"wrapped across a line break", "docs/plant.md", "It says " + w[0] + " " + w[1] + "\n" + w[2] + " " + w[3] + " here.\n", "docs/plant.md:1:"},
		{"UTF-16LE", "docs/plant16.txt", string(utf16Bytes("x\n"+p+"\n", binary.LittleEndian, true)), "docs/plant16.txt:2:"},
		{"after a NUL byte", "plant.bin", "x\x00" + p + "\x00", "plant.bin:1:"},
		{"joined, with a prefix and a plural", "web/plant.css", ".get" + strings.Join(w, "") + "s { }\n", "web/plant.css:1:"},
		{"joined, inside a domain label", "docs/plant.md", "See my" + strings.Join(w, "") + "2.example.\n", "docs/plant.md:1:"},
		{"joined, inside a path component", "docs/the" + strings.Join(w, "") + "s/empty.txt", "", "s/empty.txt: (path) boundary seed"},
		{"plain text after a UTF-16LE mark", "plant.dat", "\xff\xfe" + p + "\n", "plant.dat:1:"},
		{"plain text after a UTF-16BE mark", "plant.dat", "\xfe\xffx " + p + "\n", "plant.dat:1:"},
	} {
		r := plantRepo(t, map[string]string{c.file: c.body})
		code, out := r.gate()
		if code != 1 || !strings.Contains(out, c.want) {
			t.Errorf("%s: exit %d, want 1 and %q:\n%s", c.name, code, c.want, out)
		}
	}

	// A symlink's blob is its target.
	r := plantRepo(t, map[string]string{"README.md": "clean\n"})
	if err := os.Symlink(strings.Join(w, "-")+".txt", filepath.Join(r.dir, "link")); err != nil {
		t.Fatal(err)
	}
	r.git("add", "link")
	if code, out := r.gate(); code != 1 || !strings.Contains(out, "link:1: boundary seed") {
		t.Errorf("a symlink target: exit %d:\n%s", code, out)
	}

	// A submodule entry is scanned by its path only.
	r = plantRepo(t, map[string]string{"README.md": "clean\n"})
	name := strings.Join(w, "_")
	r.git("update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("ab", 20)+","+name)
	if code, out := r.gate(); code != 1 || !strings.Contains(out, name+": (path) boundary seed") {
		t.Errorf("a submodule path: exit %d:\n%s", code, out)
	}
}
