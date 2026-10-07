// Command boundary is the boundary gate (FR-81, SM-7; AD-21). It refuses the archived
// material if it ever returns to the template, without carrying that material itself.
//
// It scans every tracked file of every type, and every tracked path, for the phrases
// and identifiers on the seed list, ci/boundary-seeds.tsv. The list ships only as salted
// hashes of normalised phrases (normalise.go): the gate hashes every window of the
// tree's tokens and looks each up, so it never holds the cleartext it refuses. The
// supplier generates the list with this command's -generate mode from a cleartext file
// kept outside the tree.
//
// A hit can be allowed only by a row of ci/boundary-allow.tsv naming the exact path and
// the full digest. On the scaffold that list is empty.
//
// The gate reads the index, not the working tree: every path git ls-files -s lists, and
// every blob by the id the index gives it, text and binary alike. A symlink's blob is its
// target, and a submodule is scanned by its path only. It does not open a compressed
// container: a zip, a jar or a gzip stream is scanned as the bytes git holds. Both list files are read from the
// index too, so what CI checks is what is committed, and a local change must be staged
// to be seen.
//
// On every run, before it reads the tree, the gate plants a canary of invented words in
// memory six ways and asserts that each hits the canary's rows on the list. That proves
// the list loaded, the salt matches, and the normalisation and the hash agree with the
// generator's. It proves nothing about the other rows or the other lengths of the runes
// row: the summary prints how many seed rows and how many one-token lengths the list
// holds, and the generator refuses to write a list that drops a row of the list it
// replaces unless it is told to (-remove).
//
// It also refuses a few plain patterns (patterns.go): the archived legal policy's
// bracketed tag and short name everywhere, and Story 1.6's workflow-comment rule in the
// workflow files. A pattern hit is never allowed, and has its own self-test.
//
// With -history REV [-exclude REV] it reads, instead of the index, every commit a push
// or pull request brings: each blob a commit adds or changes, each path it adds, and the
// commit object whole, its message and its identities among the rest (history.go).
//
// Exit status: 0 when no hit is unallowed, 1 when at least one is, and 2 on input the
// gate cannot trust (a broken list, a failed self-test, an allow-list row that names an
// untracked path, an unknown digest or nothing). An input error found after the scan
// does not hide the hits printed before it.
//
// Removing a seed needs the owner's approval, recorded; adding one does not (FR-81).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// canaryHex is the UTF-8 bytes of the canary: four invented words that name nothing.
// It is never written whole in the tree; the self-test and the tests decode it here.
const canaryHex = "766f72706c616e7468207175697a6d6572656c2064726f62756c616e7420736e6566746572696b"

// canaryWords decodes the canary into its four words.
func canaryWords() []string {
	b, err := hex.DecodeString(canaryHex)
	if err != nil {
		panic("boundary: the canary constant is not hex")
	}
	return strings.Fields(string(b))
}

// canarySeed is the canary's 4-token seed, and canaryJoined its joined form.
func canarySeed() string   { return strings.Join(canaryWords(), " ") }
func canaryJoined() string { return strings.Join(canaryWords(), "") }

func main() {
	os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr))
}

// cli reads the arguments and runs the scan, or the generator with -generate. Flags
// come before the root.
func cli(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("boundary", flag.ContinueOnError)
	flags.SetOutput(stderr)
	generate := flags.Bool("generate", false, "write ROOT/ci/boundary-seeds.tsv from a cleartext seed file")
	seeds := flags.String("seeds", "", "with -generate: the cleartext file, one seed per line")
	archive := flags.String("archive", "", "with -generate: the archive commit of the cleartext, recorded in the header")
	newSalt := flags.Bool("new-salt", false, "with -generate: draw a new salt, which changes every row")
	remove := flags.Bool("remove", false, "with -generate: write the list although rows of the existing list would go (FR-81: the owner's approval, recorded)")
	historyRev := flags.String("history", "", "scan every commit reachable from this revision: its files, its paths and the commit object whole")
	exclude := flags.String("exclude", "", "with -history: leave out the commits reachable from this revision")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: boundary ROOT")
		fmt.Fprintln(stderr, "       boundary -history REV [-exclude REV] ROOT")
		fmt.Fprintln(stderr, "       boundary -generate -seeds FILE [-archive COMMIT] [-new-salt] [-remove] ROOT")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	root := flags.Arg(0)
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["history"] || set["exclude"] {
		if *generate {
			fmt.Fprintln(stderr, "boundary: -history and -generate do not go together")
			return 2
		}
		if !set["history"] {
			fmt.Fprintln(stderr, "boundary: -exclude is read only with -history")
			return 2
		}
		if *historyRev == "" {
			fmt.Fprintln(stderr, "boundary: -history names no revision")
			return 2
		}
		var excluded *string
		if set["exclude"] {
			// An empty exclusion is refused, not dropped: dropping it would scan every
			// commit since the root on every push, with the widening only a line on stdout.
			if *exclude == "" {
				fmt.Fprintln(stderr, "boundary: -exclude names no revision")
				return 2
			}
			excluded = exclude
		}
		if *seeds != "" || *archive != "" || *newSalt || *remove {
			fmt.Fprintln(stderr, "boundary: -seeds, -archive, -new-salt and -remove go with -generate")
			return 2
		}
		return runHistory(root, *historyRev, excluded, stdout, stderr)
	}
	if *generate {
		if *seeds == "" {
			fmt.Fprintln(stderr, "boundary: -generate needs -seeds FILE")
			return 2
		}
		return generateList(root, *seeds, *archive, *newSalt, *remove, stdout, stderr)
	}
	if *seeds != "" || *archive != "" || *newSalt || *remove {
		fmt.Fprintln(stderr, "boundary: -seeds, -archive, -new-salt and -remove go with -generate")
		return 2
	}
	return run(root, stdout, stderr)
}

// entry is one index entry.
type entry struct {
	mode  string
	blob  string
	stage int
	path  string
}

// submoduleMode is a gitlink: a submodule, scanned by its path only.
const submoduleMode = "160000"

// run is one scan of the tree at root.
func run(root string, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "boundary: %v\n", err)
		return 2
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

	s := &scan{list: list, allow: allow, stdout: stdout}
	for _, e := range entries {
		s.files++
		s.scanPath(e.path, printable(e.path))
		if e.mode == submoduleMode {
			continue
		}
		content, err := blobs.read(e.blob)
		if err != nil {
			return fail(err)
		}
		s.scanBlob(e.path, printable(e.path), content)
	}
	// git is done: whatever it wrote to its stderr is printed here, above the row errors
	// and the summary, so the summary stays the run's last line.
	blobs.close()

	rowErrors := 0
	for _, r := range allow {
		if _, ok := tracked[r.path]; !ok {
			fmt.Fprintf(stderr, "%s:%d: %s is not a tracked file\n", allowPath, r.line, printable(r.path))
			rowErrors++
		}
		if !onList(list, r.digest) {
			fmt.Fprintf(stderr, "%s:%d: the digest is not on the seed list\n", allowPath, r.line)
			rowErrors++
		}
		if !r.used {
			fmt.Fprintf(stderr, "%s:%d: the row allowed nothing in this run; a stale row must go\n", allowPath, r.line)
			rowErrors++
		}
	}

	fmt.Fprintf(stderr, "boundary: %d files, %d unallowed hits, %d pattern hits, %d allowed, %d allow-list rows, %d seed rows, %d one-token lengths, self-test passed\n",
		s.files, s.hits, s.patternHits, s.allowed, len(allow), len(list.rows), len(list.runes))
	switch {
	case rowErrors > 0:
		return 2
	case s.hits > 0 || s.patternHits > 0:
		return 1
	}
	return 0
}

// loadLists reads the seed list and the allow-list from the index, and runs both
// self-tests: the canary's against the list, and the pattern rules' against their
// samples. Any failure is an input the gate cannot trust.
func loadLists(tracked map[string]entry, blobs *catFile) (*seedList, []*allowRow, error) {
	seedsEntry, ok := tracked[seedsPath]
	if !ok {
		return nil, nil, fmt.Errorf("%s is not in the index; stage it", seedsPath)
	}
	body, err := blobs.read(seedsEntry.blob)
	if err != nil {
		return nil, nil, err
	}
	list, err := parseSeeds(body)
	if err != nil {
		return nil, nil, err
	}
	if list.runes == nil {
		return nil, nil, fmt.Errorf("%s: no runes row; regenerate the list with this gate's -generate", seedsPath)
	}

	allowEntry, ok := tracked[allowPath]
	if !ok {
		return nil, nil, fmt.Errorf("%s is not in the index; stage it (a header and no rows is an empty list)", allowPath)
	}
	// The guard below is the empty-list default the refusal above sits in front of: it is
	// reached with ok false only when that refusal is neutered, which a mutation row does
	// to prove the refusal alone is what stops the run.
	var allowBody []byte
	if ok {
		if allowBody, err = blobs.read(allowEntry.blob); err != nil {
			return nil, nil, err
		}
	}
	allow, err := parseAllow(allowBody)
	if err != nil {
		return nil, nil, err
	}

	if err := selfTest(list); err != nil {
		return nil, nil, err
	}
	if err := patternSelfTest(); err != nil {
		return nil, nil, err
	}
	return list, allow, nil
}

// onList reports whether a digest, written as hex, is a row of the list.
func onList(l *seedList, digestHex string) bool {
	if !isLowerHex64(digestHex) {
		return false
	}
	var d [32]byte
	hex.Decode(d[:], []byte(digestHex))
	_, ok := l.rows[d]
	return ok
}

// scan counts and prints the hits of the tree scan and of the history scan.
type scan struct {
	list        *seedList
	allow       []*allowRow
	stdout      io.Writer
	files       int
	hits        int
	patternHits int
	allowed     int
}

// scanPath scans one path against the seeds and the pattern rules. label is how the
// hit lines name it: the printable path in the tree scan, the commit and the path in
// the history scan.
func (s *scan) scanPath(path, label string) {
	pathTokens := tokens([]byte(path))
	s.record(path, label, true, pathTokens, s.list.matches(pathTokens))
	// A pattern hit on a path is named with the refused span masked: the label holds
	// the path, and the hit line must not print what the rule refuses.
	hits := findPatterns(path, []byte(path))
	if len(hits) > 0 {
		label = strings.Replace(label, printable(path), printable(maskHits(path, hits)), 1)
	}
	s.recordPatterns(label, true, hits)
}

// scanBlob scans one blob's bytes, found at path, against the seeds in both readings
// and against the pattern rules, which read the same readings: a UTF-16 blob is decoded
// for them as it is for the seeds.
func (s *scan) scanBlob(path, label string, content []byte) {
	// A row the first reading hit is not reported again by the second.
	seen := map[[32]byte]bool{}
	for _, contentTokens := range readings(content) {
		var fresh []match
		for _, m := range s.list.matches(contentTokens) {
			if !seen[m.digest] {
				fresh = append(fresh, m)
			}
		}
		s.record(path, label, false, contentTokens, fresh)
		for _, m := range fresh {
			seen[m.digest] = true
		}
	}
	s.recordPatterns(label, false, findPatterns(path, content))
	if startsWithUTF16Mark(content) {
		s.recordPatterns(label, false, findPatterns(path, []byte(string(decode(content)))))
	}
}

// recordPatterns prints and counts pattern hits. The allow-list does not apply to them,
// and the matched text is never printed.
func (s *scan) recordPatterns(label string, isPath bool, hits []patternHit) {
	for _, h := range hits {
		s.patternHits++
		if isPath {
			fmt.Fprintf(s.stdout, "%s: (path) pattern rule %d (%s) hits\n", label, h.rule, h.id)
		} else {
			fmt.Fprintf(s.stdout, "%s:%d: pattern rule %d (%s) hits\n", label, h.line, h.rule, h.id)
		}
	}
}

// record reports the matches in one path or one blob. An allowed hit prints nothing and
// is counted as allowed; a row is matched by the path, never the label. This is the
// scans' own code: the self-test shares the normaliser and the matcher, not this.
func (s *scan) record(path, label string, isPath bool, ts []token, ms []match) {
	for _, m := range ms {
		d := hexOf(m.digest)
		if row := s.allowing(path, d); row != nil {
			row.used = true
			s.allowed++
			continue
		}
		s.hits++
		what := fmt.Sprintf("%q", m.text(ts))
		switch {
		case m.span > 0:
			across := make([]string, m.span)
			for i := range across {
				across[i] = ts[m.first+i].text
			}
			what += fmt.Sprintf(" across %q", shown(strings.Join(across, " ")))
		case m.sub != "":
			what += fmt.Sprintf(" inside %q", shown(ts[m.first].text))
		}
		if isPath {
			fmt.Fprintf(s.stdout, "%s: (path) boundary seed %s matches %s\n", label, d, what)
		} else {
			fmt.Fprintf(s.stdout, "%s:%d: boundary seed %s matches %s\n", label, ts[m.first].line, d, what)
		}
	}
}

// shownRunes bounds the tokens a hit line prints around a part.
const shownRunes = 80

// shown is the tokens a part was found in, cut to shownRunes with a mark, so a hit
// inside a token of megabytes still prints one short line.
func shown(s string) string {
	if utf8.RuneCountInString(s) <= shownRunes {
		return s
	}
	return string([]rune(s)[:shownRunes]) + "…"
}

// printable is a path as the gate prints it: as it is, or quoted when it holds
// anything but printable runes and plain spaces (a newline, a tab, a line or paragraph
// separator, a direction override, an invalid byte), so it still prints on one line and
// in the order it is written.
func printable(path string) string {
	for _, r := range path {
		if r == utf8.RuneError || !unicode.IsPrint(r) {
			return strconv.Quote(path)
		}
	}
	return path
}

func (s *scan) allowing(path, digestHex string) *allowRow {
	for _, r := range s.allow {
		if r.path == path && r.digest == digestHex {
			return r
		}
	}
	return nil
}

// selfTest plants the canary six ways in memory and asserts that each sample hits its
// own digest: prose wrapped across a line break, camelCase embedded between two other
// words in one identifier, SCREAMING_SNAKE_CASE, joined in lowercase, joined inside a
// longer lowercase token, and spaced with two words joined and a plural on the last.
// The embedded camelCase sample hits the 4-token digest only if N3 splits it, the fifth
// hits the joined digest only if the substring pass runs, and the sixth only if the
// pass across tokens runs. It calls the same normaliser and matcher as the tree scan.
func selfTest(l *seedList) error {
	words := canaryWords()
	title := make([]string, len(words))
	upper := make([]string, len(words))
	for i, w := range words {
		r := []rune(w)
		title[i] = string(unicode.ToUpper(r[0])) + string(r[1:])
		upper[i] = strings.ToUpper(w)
	}
	four := digest(l.salt, canarySeed())
	joined := digest(l.salt, canaryJoined())
	samples := []struct {
		body string
		want [32]byte
	}{
		{"The sample reads " + words[0] + " " + words[1] + "\n" + words[2] + " " + words[3] + " and stops.\n", four},
		{"before" + strings.Join(title, "") + "After", four},
		{strings.Join(upper, "_") + "_URL", four},
		{strings.Join(words, ""), joined},
		{"pre" + strings.Join(words, "") + "s9", joined},
		{words[0] + " " + words[1] + words[2] + " " + words[3] + "s", joined},
	}
	for _, sample := range samples {
		hit := false
		for _, m := range l.matches(tokens([]byte(sample.body))) {
			if m.digest == sample.want {
				hit = true
			}
		}
		if !hit {
			return errors.New("self-test failed: a planted canary did not hit its row; the list, its salt or the normalisation is broken")
		}
	}
	return nil
}

// readIndex lists the index with git ls-files -s -z. A git failure, nothing tracked,
// or an unmerged entry is an error.
func readIndex(root string) ([]entry, error) {
	cmd := exec.Command("git", "-C", root, "ls-files", "-s", "-z")
	cmd.Env = gitEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %v: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	var entries []entry
	for _, rec := range strings.Split(string(out), "\x00") {
		if rec == "" {
			continue
		}
		meta, path, ok := strings.Cut(rec, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("git ls-files: an entry the gate cannot read")
		}
		stage, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, fmt.Errorf("git ls-files: an entry the gate cannot read")
		}
		if stage != 0 {
			return nil, fmt.Errorf("%s is unmerged; resolve it before the gate runs", printable(path))
		}
		entries = append(entries, entry{mode: fields[0], blob: fields[1], stage: stage, path: path})
	}
	if len(entries) == 0 {
		return nil, errors.New("nothing is tracked; the gate must not pass by not running")
	}
	return entries, nil
}

// catFile reads blobs from the object database through one git cat-file --batch.
type catFile struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	// errs collects git's own stderr, and close prints it through stderr, the writer
	// the gate was given. git never writes to that writer itself: it may be shared with
	// the gate's stdout, and only one goroutine may write to it.
	errs   bytes.Buffer
	stderr io.Writer
	closed bool
}

func startCatFile(root string, stderr io.Writer) (*catFile, error) {
	cmd := exec.Command("git", "-C", root, "cat-file", "--batch")
	cmd.Env = gitEnv()
	c := &catFile{cmd: cmd, stderr: stderr}
	cmd.Stderr = &c.errs
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("git cat-file: %w", err)
	}
	c.in, c.out = in, bufio.NewReaderSize(out, 1<<16)
	return c, nil
}

// read returns one blob's bytes by its id.
func (c *catFile) read(blob string) ([]byte, error) {
	return c.object(blob, "blob")
}

// object reads one object of the given kind, whole. The history scan reads commit
// objects this way and scans them whole, since `git log` stops a message at a NUL and
// shows nothing of a header line it does not know.
func (c *catFile) object(sha, kind string) ([]byte, error) {
	if _, err := fmt.Fprintln(c.in, sha); err != nil {
		return nil, fmt.Errorf("git cat-file: %w", err)
	}
	header, err := c.out.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("git cat-file: %w", err)
	}
	fields := strings.Fields(header)
	if len(fields) != 3 || fields[1] != kind {
		return nil, fmt.Errorf("git cat-file: %s is not a %s the gate can read", sha, kind)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, fmt.Errorf("git cat-file: a size the gate cannot read")
	}
	body := make([]byte, size+1)
	if _, err := io.ReadFull(c.out, body); err != nil {
		return nil, fmt.Errorf("git cat-file: %w", err)
	}
	return body[:size], nil
}

// close ends git and prints what it wrote to its stderr. A second call does nothing.
func (c *catFile) close() {
	if c.closed {
		return
	}
	c.closed = true
	c.in.Close()
	c.cmd.Wait()
	c.stderr.Write(c.errs.Bytes())
}

// gitEnv is the process environment without the variables that override git's command
// line or redirect it to another repository. It is denyscan's list, copied.
// GIT_CONFIG_GLOBAL and GIT_CONFIG_NOSYSTEM stay, so the tests can pin a configuration.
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
