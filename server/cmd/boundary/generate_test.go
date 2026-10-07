package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testArchive = "abcdef1234567"

// generateIn writes the cleartext to a temporary file and runs the generator on root.
// It returns the exit status and everything printed, both streams in order.
func generateIn(t *testing.T, root, cleartext string, flags ...string) (int, string) {
	t.Helper()
	seeds := filepath.Join(t.TempDir(), "seeds.txt")
	if err := os.WriteFile(seeds, []byte(cleartext), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := append([]string{"-generate", "-seeds", seeds}, flags...)
	code := cli(append(args, root), &out, &out)
	return code, out.String()
}

func readList(t *testing.T, root string) (*seedList, string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, "ci", "boundary-seeds.tsv"))
	if err != nil {
		t.Fatalf("read the list: %v", err)
	}
	l, err := parseSeeds(body)
	if err != nil {
		t.Fatalf("the generated list does not load: %v", err)
	}
	return l, string(body)
}

func hasSeed(l *seedList, seed string) bool {
	_, ok := l.rows[digest(l.salt, seed)]
	return ok
}

// TestTheGeneratorRefusesALineByNumber: a punctuation-only line, a 13-token line and a
// 7-rune line are each refused by number, nothing is written, and no line is echoed.
func TestTheGeneratorRefusesALineByNumber(t *testing.T) {
	thirteen := "one two three four five six seven eight nine ten eleven twelve thirteen"
	for _, c := range []struct {
		name, line, want string
	}{
		{"punctuation only", "--- ... !!!", "-seeds line 3 has no token"},
		{"thirteen tokens", thirteen, "-seeds line 3 has more than 12 tokens"},
		{"seven runes", "Sevenly", "-seeds line 3 has fewer than 8 letters"},
	} {
		root := t.TempDir()
		code, out := generateIn(t, root, "# comment\ncrimson fox runs\n"+c.line+"\n", "-new-salt", "-archive", testArchive)
		if code != 2 || !strings.Contains(out, c.want) {
			t.Errorf("%s: exit %d, output %q; want exit 2 and %q", c.name, code, out, c.want)
		}
		if strings.Contains(out, c.line) || strings.Contains(strings.ToLower(out), "sevenly") || strings.Contains(out, "crimson") {
			t.Errorf("%s: the output echoes cleartext: %q", c.name, out)
		}
		if _, err := os.Stat(filepath.Join(root, "ci", "boundary-seeds.tsv")); err == nil {
			t.Errorf("%s: a list was written despite the refusal", c.name)
		}
	}
}

// TestTheGeneratorWritesTheList: blank lines are ignored, duplicates collapse and are
// counted, joined forms are written for other seeds, the canary's two rows are written,
// rows are sorted and unique, and no output holds any cleartext.
func TestTheGeneratorWritesTheList(t *testing.T) {
	root := t.TempDir()
	cleartext := "Crimson fox runs\n\ncrimson-fox-runs\ncrimsonfox\ncrimson fox\nmarigoldish\n"
	code, out := generateIn(t, root, cleartext, "-new-salt", "-archive", testArchive)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"5 lines read, 0 comment lines ignored, 1 duplicates collapsed, 4 distinct seeds",
		"1 joined forms added, 1 already seeds",
		"7 seed rows written",
		"a new salt and no earlier list",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
	l, body := readList(t, root)
	for _, seed := range []string{"crimson fox runs", "crimsonfoxruns", "crimson fox", "crimsonfox", "marigoldish", canarySeed(), canaryJoined()} {
		if !hasSeed(l, seed) {
			t.Errorf("the list lacks the digest of a seed it should hold")
		}
	}
	if len(l.rows) != 7 || l.rows[digest(l.salt, "crimsonfoxruns")] != 1 || l.rows[digest(l.salt, canarySeed())] != 4 {
		t.Errorf("rows %d, or a token count is wrong", len(l.rows))
	}
	if l.archive != testArchive {
		t.Errorf("archive %q", l.archive)
	}
	// The one-token rows are 10, 11 and 14 runes, and the canary's joined form.
	want := map[int]bool{10: true, 11: true, 14: true, len([]rune(canaryJoined())): true}
	if len(l.runes) != len(want) {
		t.Errorf("runes %v, want the lengths %v", l.runes, want)
	}
	for _, size := range l.runes {
		if !want[size] {
			t.Errorf("runes %v holds %d, which no one-token row has", l.runes, size)
		}
	}
	if !strings.Contains(body, "unless\n# it is run with -remove") {
		t.Error("the header lacks the -remove sentence")
	}
	if !strings.Contains(body, "a seed is removed only with the owner's approval, recorded (FR-81)") {
		t.Error("the header lacks Ruling 3's sentence")
	}
	for _, word := range []string{"crimson", "marigold", canaryWords()[0]} {
		if strings.Contains(strings.ToLower(out+body), word) {
			t.Errorf("cleartext in the output or the list")
		}
	}
}

// TestTheGeneratorKeepsTheSaltAndTheArchive: without -new-salt and -archive both are
// kept, and the report counts the digests added and removed; with them both change.
func TestTheGeneratorKeepsTheSaltAndTheArchive(t *testing.T) {
	root := t.TempDir()
	if code, out := generateIn(t, root, "crimson fox\nmarigoldish\n", "-new-salt", "-archive", testArchive); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	first, _ := readList(t, root)

	code, out := generateIn(t, root, "crimson fox\nperiwinkles\n", "-remove")
	if code != 0 || !strings.Contains(out, "salt kept: 1 digests added, 1 removed") {
		t.Fatalf("exit %d, report %q", code, out)
	}
	kept, _ := readList(t, root)
	if !bytes.Equal(kept.salt, first.salt) || kept.archive != testArchive {
		t.Error("the salt or the archive commit was not kept")
	}
	if !hasSeed(kept, "periwinkles") || hasSeed(kept, "marigoldish") {
		t.Error("the regenerated list does not hold the new seed set")
	}

	code, out = generateIn(t, root, "crimson fox\nperiwinkles\n", "-new-salt", "-archive", "1234567abc")
	if code != 0 || !strings.Contains(out, "against the old list: 0 digests added, 0 removed") {
		t.Fatalf("exit %d: %s", code, out)
	}
	changed, _ := readList(t, root)
	if bytes.Equal(changed.salt, first.salt) || changed.archive != "1234567abc" {
		t.Error("-new-salt or -archive was not applied")
	}
}

// TestTheGeneratorRefusesItsInputs: with no list, both -new-salt and -archive are
// needed; an existing list that fails validation is refused even with -new-salt; an
// -archive that is not a commit id is refused.
func TestTheGeneratorRefusesItsInputs(t *testing.T) {
	for _, flags := range [][]string{nil, {"-new-salt"}, {"-archive", testArchive}} {
		if code, out := generateIn(t, t.TempDir(), "crimson fox\n", flags...); code != 2 || !strings.Contains(out, "-new-salt and -archive are both needed") {
			t.Errorf("no list, flags %v: exit %d, %q", flags, code, out)
		}
	}

	root := t.TempDir()
	if code, out := generateIn(t, root, "crimson fox\n", "-new-salt", "-archive", testArchive); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	list := filepath.Join(root, "ci", "boundary-seeds.tsv")
	body, _ := os.ReadFile(list)
	broken := strings.Replace(string(body), "salt\t", "salt\tzz", 1)
	os.WriteFile(list, []byte(broken), 0o644)
	if code, out := generateIn(t, root, "crimson fox\n", "-new-salt", "-archive", testArchive); code != 2 || !strings.Contains(out, "the existing list is refused") {
		t.Errorf("a broken list with -new-salt: exit %d, %q", code, out)
	}

	if code, out := generateIn(t, t.TempDir(), "crimson fox\n", "-new-salt", "-archive", "not a commit"); code != 2 || !strings.Contains(out, "-archive takes a commit id") {
		t.Errorf("a bad -archive: exit %d, %q", code, out)
	}
	if code := cli([]string{"-seeds", "x", "."}, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 {
		t.Errorf("-seeds without -generate: exit %d", code)
	}
}

// TestTheGeneratorRefusesARemoval (code review, decision 2): a list that drops a row of
// the list it replaces is not written without -remove, whether the salt is kept or new,
// and the count is reported either way.
func TestTheGeneratorRefusesARemoval(t *testing.T) {
	for _, flags := range [][]string{nil, {"-new-salt"}} {
		root := t.TempDir()
		if code, out := generateIn(t, root, "crimson fox\nmarigoldish\nperiwinkles\n", "-new-salt", "-archive", testArchive); code != 0 {
			t.Fatalf("exit %d: %s", code, out)
		}
		list := filepath.Join(root, "ci", "boundary-seeds.tsv")
		before, _ := os.ReadFile(list)

		code, out := generateIn(t, root, "crimson fox\nheliotropes\n", flags...)
		if code != 2 || !strings.Contains(out, "2 rows of the existing list would be removed") || !strings.Contains(out, "-remove") {
			t.Errorf("flags %v: exit %d, %q; want exit 2 naming 2 rows and -remove", flags, code, out)
		}
		if after, _ := os.ReadFile(list); !bytes.Equal(before, after) {
			t.Errorf("flags %v: the list was written despite the refusal", flags)
		}

		code, out = generateIn(t, root, "crimson fox\nheliotropes\n", append([]string{"-remove"}, flags...)...)
		if code != 0 || !strings.Contains(out, "1 digests added, 2 removed") {
			t.Errorf("flags %v with -remove: exit %d, %q", flags, code, out)
		}
		l, _ := readList(t, root)
		if hasSeed(l, "marigoldish") || !hasSeed(l, "heliotropes") {
			t.Errorf("flags %v with -remove: the list does not hold the new seed set", flags)
		}
	}

	// Adding alone needs no flag.
	root := t.TempDir()
	generateIn(t, root, "crimson fox\n", "-new-salt", "-archive", testArchive)
	if code, out := generateIn(t, root, "crimson fox\nmarigoldish\n"); code != 0 || !strings.Contains(out, "salt kept: 1 digests added, 0 removed") {
		t.Errorf("an addition: exit %d, %q", code, out)
	}
	if code := cli([]string{"-remove", "."}, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 {
		t.Errorf("-remove without -generate: exit %d", code)
	}
}

// TestTheGeneratorReadsItsFile: a comment line is ignored and counted whether or not it
// is indented, and the file's line endings and encoding do not change the seeds read.
func TestTheGeneratorReadsItsFile(t *testing.T) {
	want := func(name, cleartext, report string) {
		t.Helper()
		root := t.TempDir()
		code, out := generateIn(t, root, cleartext, "-new-salt", "-archive", testArchive)
		if code != 0 || !strings.Contains(out, report) {
			t.Errorf("%s: exit %d, %q; want %q", name, code, out, report)
			return
		}
		l, _ := readList(t, root)
		if !hasSeed(l, "crimson fox") || !hasSeed(l, "marigoldish") || len(l.rows) != 5 {
			t.Errorf("%s: the list does not hold exactly the two seeds, one joined form and the canary's rows (%d rows)", name, len(l.rows))
		}
	}
	const report = "2 lines read, 1 comment lines ignored, 0 duplicates collapsed, 2 distinct seeds"
	want("LF", "# a note\ncrimson fox\nmarigoldish\n", report)
	want("an indented comment", "  # an indented note here\ncrimson fox\nmarigoldish\n", report)
	want("CRLF", "# a note\r\ncrimson fox\r\nmarigoldish\r\n", report)
	want("CR only", "# a note\rcrimson fox\rmarigoldish\r", report)
	want("UTF-16LE", string(utf16Bytes("# a note\ncrimson fox\nmarigoldish\n", binary.LittleEndian, true)), report)
	want("UTF-16BE", string(utf16Bytes("# a note\ncrimson fox\nmarigoldish\n", binary.BigEndian, true)), report)
	want("a UTF-8 mark", "\xef\xbb\xbf# a note\ncrimson fox\nmarigoldish\n", report)
}

// TestTheGeneratorRefusesAFileThatIsNotText: UTF-16 without its mark, Latin-1 and a
// stray NUL would each split a seed into wrong ones. Each is refused by line number,
// nothing is written, and no line is echoed.
func TestTheGeneratorRefusesAFileThatIsNotText(t *testing.T) {
	for _, c := range []struct {
		name, cleartext, want string
	}{
		{"UTF-16LE without a mark", string(utf16Bytes("crimson fox\nmarigoldish\n", binary.LittleEndian, false)), "-seeds line 1 holds a NUL or an invalid byte"},
		{"UTF-16BE without a mark", string(utf16Bytes("crimson fox\nmarigoldish\n", binary.BigEndian, false)), "-seeds line 1 holds a NUL or an invalid byte"},
		{"UTF-16LE without a mark or a last newline", string(utf16Bytes("crimson fox\nmarigoldish", binary.LittleEndian, false)), "-seeds line 1 holds a NUL or an invalid byte"},
		{"Latin-1", "# a note\r\ncrimson fox\r\ncaf\xe9 marigold\r\n", "-seeds line 3 holds a NUL or an invalid byte"},
		{"a stray NUL", "crimson fox\rmarigold\x00ish\r", "-seeds line 2 holds a NUL or an invalid byte"},
	} {
		root := t.TempDir()
		code, out := generateIn(t, root, c.cleartext, "-new-salt", "-archive", testArchive)
		if code != 2 || !strings.Contains(out, c.want) || !strings.Contains(out, "Nothing written") {
			t.Errorf("%s: exit %d, output %q; want exit 2 and %q", c.name, code, out, c.want)
		}
		if strings.Contains(out, "crimson") || strings.Contains(out, "marigold") {
			t.Errorf("%s: the output echoes a line: %q", c.name, out)
		}
		if _, err := os.Stat(filepath.Join(root, "ci", "boundary-seeds.tsv")); err == nil {
			t.Errorf("%s: a list was written", c.name)
		}
	}
}
