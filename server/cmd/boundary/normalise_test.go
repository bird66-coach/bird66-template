package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// testSalt is a fixed salt for the unit tests: the bytes 1 to 32.
func testSalt() []byte {
	s := make([]byte, 32)
	for i := range s {
		s[i] = byte(i + 1)
	}
	return s
}

// testList builds a list in memory holding the given seeds, normalised, under testSalt.
func testList(t *testing.T, seeds ...string) *seedList {
	t.Helper()
	l := &seedList{salt: testSalt(), rows: map[[32]byte]int{}}
	seen := map[int]bool{}
	sizes := map[int]bool{}
	for _, s := range seeds {
		seed, n, _ := seedOf(s)
		if n == 0 {
			t.Fatalf("test seed %q has no token", s)
		}
		l.rows[digest(l.salt, seed)] = n
		if !seen[n] {
			seen[n] = true
			l.lengths = append(l.lengths, n)
		}
		if n == 1 {
			sizes[utf8.RuneCountInString(seed)] = true
		}
	}
	sort.Ints(l.lengths)
	for size := range sizes {
		l.runes = append(l.runes, size)
	}
	sort.Ints(l.runes)
	return l
}

// rendered writes tokens as "text@line" separated by spaces.
func rendered(ts []token) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.text + "@" + strconv.Itoa(t.line)
	}
	return strings.Join(parts, " ")
}

func utf16Bytes(s string, order binary.ByteOrder, bom bool) []byte {
	var out []byte
	put := func(u uint16) {
		var b [2]byte
		order.PutUint16(b[:], u)
		out = append(out, b[:]...)
	}
	if bom {
		put(0xFEFF)
	}
	for _, u := range utf16.Encode([]rune(s)) {
		put(u)
	}
	return out
}

// TestTokensGolden pins N1 to N4 on each kind of input the gate reads.
func TestTokensGolden(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []byte
		want string
	}{
		{"ascii prose", []byte("Hello, world 42."), "hello@1 world@1 42@1"},
		{"camel and acronym splits", []byte("userID HTTPServer parseJSONBody"), "user@1 id@1 http@1 server@1 parse@1 json@1 body@1"},
		{"camel embedded in a longer identifier", []byte("beforeRedFoxAfter"), "before@1 red@1 fox@1 after@1"},
		{"an uppercase rune after a digit splits", []byte("v2Api"), "v2@1 api@1"},
		{"digits stay in their token", []byte("abc123def 2026"), "abc123def@1 2026@1"},
		{"snake, screaming snake, kebab and dotted", []byte("red_fox RED_FOX red-fox red.fox"), "red@1 fox@1 red@1 fox@1 red@1 fox@1 red@1 fox@1"},
		{"multi-byte letters", []byte("Ærøskøbing CAFÉ Straße"), "ærøskøbing@1 café@1 straße@1"},
		{"an invalid UTF-8 byte separates", []byte("ab\xffcd"), "ab@1 cd@1"},
		{"a NUL separates", []byte("ab\x00cd"), "ab@1 cd@1"},
		{"CRLF line counts", []byte("a\r\nb\r\n\r\nc"), "a@1 b@2 c@4"},
		{"UTF-16LE with its mark", utf16Bytes("Red fox\nruns", binary.LittleEndian, true), "red@1 fox@1 runs@2"},
		{"UTF-16BE with its mark", utf16Bytes("Red fox\nruns", binary.BigEndian, true), "red@1 fox@1 runs@2"},
		{"a UTF-8 mark is dropped", append([]byte{0xEF, 0xBB, 0xBF}, "Word"...), "word@1"},
		{"a path", []byte("server/cmd/redFox/blue_fox.go"), "server@1 cmd@1 red@1 fox@1 blue@1 fox@1 go@1"},
	} {
		if got := rendered(tokens(c.in)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestSeedOf pins N5's shape: tokens joined by one space, the count and the runes.
func TestSeedOf(t *testing.T) {
	seed, n, runes := seedOf("  Red-Fox_Runs  ")
	if seed != "red fox runs" || n != 3 || runes != 10 {
		t.Errorf("seedOf: got %q, %d tokens, %d runes", seed, n, runes)
	}
	if got := joinedOf(seed); got != "redfoxruns" {
		t.Errorf("joinedOf: got %q", got)
	}
}

// TestAWindowAcrossALineBreak: a phrase wrapped across lines matches, and is reported at
// its first token's line (N6).
func TestAWindowAcrossALineBreak(t *testing.T) {
	l := testList(t, "alpha beta")
	ts := tokens([]byte("x\ny alpha\nbeta z"))
	ms := l.matches(ts)
	if len(ms) != 1 {
		t.Fatalf("got %d matches, want 1", len(ms))
	}
	if line := ts[ms[0].first].line; line != 2 {
		t.Errorf("reported at line %d, want 2", line)
	}
	if got := ms[0].text(ts); got != "alpha beta" {
		t.Errorf("matched text %q", got)
	}
}

// TestTheRecordedResiduals pins each residual the normalisation leaves: none of these
// matches. A change that closes one turns this red, so the record can be updated. Each
// list holds a seed and its joined form, as the generator writes them.
func TestTheRecordedResiduals(t *testing.T) {
	hits := func(l *seedList, b []byte) int {
		n := 0
		for _, ts := range readings(b) {
			n += len(l.matches(ts))
		}
		return n
	}
	l := testList(t, "alpha beta", "alphabeta")
	if hits(l, []byte("alpha beta")) != 1 {
		t.Fatal("the control does not match; the residual cases prove nothing")
	}
	for _, c := range []struct {
		name string
		in   []byte
	}{
		{"URL-encoding", []byte("alpha%20beta")},
		{"a backslash escape in a string literal", []byte(`"alpha\nbeta"`)},
		{"a unicode escape", []byte(`"\u0061lpha beta"`)},
		{"an HTML entity", []byte("&#97;lpha beta")},
		{"a look-alike letter", []byte("\u0430lpha beta")},
		{"an accented letter", []byte("alph\u00e1 beta")},
		{"a prefix on the first word", []byte("myalpha beta")},
		{"a prefix on the first word, in camelCase", []byte("myalphaBeta")},
		{"a gzip stream", gzipped(t, "alpha beta alpha beta alpha beta")},
	} {
		if hits(l, c.in) != 0 {
			t.Errorf("%s: matched; the residual is closed, so update the record", c.name)
		}
	}

	// A decomposed accent does not match the composed seed, and a seed with a letter
	// outside ASCII escapes in UTF-16 without a mark and in UTF-32.
	accented := testList(t, "caf\u00e9 marigold", "caf\u00e9marigold")
	if hits(accented, []byte("caf\u00e9 marigold")) != 1 {
		t.Fatal("the accented control does not match")
	}
	for _, c := range []struct {
		name string
		in   []byte
	}{
		{"a decomposed accent", []byte("cafe\u0301 marigold")},
		{"UTF-16LE without a mark", utf16Bytes("caf\u00e9 marigold", binary.LittleEndian, false)},
		{"UTF-16BE without a mark", utf16Bytes("caf\u00e9 marigold", binary.BigEndian, false)},
		{"UTF-32BE with a mark", utf32Bytes("caf\u00e9 marigold", binary.BigEndian, true)},
		{"UTF-32LE without a mark", utf32Bytes("caf\u00e9 marigold", binary.LittleEndian, false)},
		{"UTF-32BE without a mark", utf32Bytes("caf\u00e9 marigold", binary.BigEndian, false)},
	} {
		if hits(accented, c.in) != 0 {
			t.Errorf("%s, a seed outside ASCII: matched; the residual is closed, so update the record", c.name)
		}
	}

	// Letters added anywhere but after the last word of a three-token seed.
	three := testList(t, "crimson fox runs", "crimsonfoxruns")
	if hits(three, []byte("crimson fox runs")) != 1 || hits(three, []byte("crimsonfoxruns")) != 1 {
		t.Fatal("the three-token controls do not match")
	}
	for _, in := range []string{"mycrimson fox runs", "crimsons fox runs", "crimson foxes runs", "crimson_foxes_runs", "CrimsonsFoxRuns"} {
		if hits(three, []byte(in)) != 0 {
			t.Errorf("%q: matched; the residual is closed, so update the record", in)
		}
	}
}

// TestAOneTokenRowMatchesAcrossTokens (code review 2, the decision): a one-token row is
// a hit as the first letters of several tokens run together from a token's start. Each
// case is one hit, by the joined row.
func TestAOneTokenRowMatchesAcrossTokens(t *testing.T) {
	hits := func(l *seedList, b []byte) []match {
		var out []match
		for _, ts := range readings(b) {
			out = append(out, l.matches(ts)...)
		}
		return out
	}
	two := testList(t, "crimson fox", "crimsonfox")
	three := testList(t, "crimson fox runs", "crimsonfoxruns")
	for _, c := range []struct {
		name string
		l    *seedList
		part string
		in   []byte
	}{
		{"a plural, spaced", two, "crimsonfox", []byte("crimson foxes")},
		{"a plural, PascalCase", two, "crimsonfox", []byte("CrimsonFoxes")},
		{"a plural, camelCase", two, "crimsonfox", []byte("crimsonFoxes")},
		{"a plural, snake_case", two, "crimsonfox", []byte("crimson_foxes")},
		{"a plural, kebab-case", two, "crimsonfox", []byte("crimson-foxes")},
		{"a plural, SCREAMING_SNAKE_CASE", two, "crimsonfox", []byte("CRIMSON_FOXES")},
		{"a trailing digit", two, "crimsonfox", []byte("crimson fox2")},
		{"all capitals and a lowercase plural", two, "crimsonfox", []byte("CRIMSONFOXes")},
		{"the first two words joined", three, "crimsonfoxruns", []byte("crimsonfox runs")},
		{"the last two words joined", three, "crimsonfoxruns", []byte("crimson foxruns")},
		{"joined and capitalised", three, "crimsonfoxruns", []byte("Crimsonfox Runs")},
		{"a soft hyphen inside a word", two, "crimsonfox", []byte("crim\u00adson fox")},
		{"a zero-width space inside a word", two, "crimsonfox", []byte("crim\u200bson fox")},
		{"UTF-16LE without a mark", two, "crimsonfox", utf16Bytes("crimson fox", binary.LittleEndian, false)},
		{"UTF-16BE without a mark", two, "crimsonfox", utf16Bytes("crimson fox", binary.BigEndian, false)},
		{"UTF-32LE without a mark", two, "crimsonfox", utf32Bytes("crimson fox", binary.LittleEndian, false)},
		{"UTF-32BE without a mark", two, "crimsonfox", utf32Bytes("crimson fox", binary.BigEndian, false)},
		{"UTF-32BE with a mark", two, "crimsonfox", utf32Bytes("crimson fox", binary.BigEndian, true)},
	} {
		ms := hits(c.l, c.in)
		if len(ms) != 1 || ms[0].sub != c.part || ms[0].span < 2 || ms[0].n != 1 {
			t.Errorf("%s: got %+v, want one match of %q across tokens", c.name, ms, c.part)
		}
	}

	// UTF-32LE with its mark starts FF FE, so it is read as UTF-16LE, one letter and one
	// NUL at a time: a seed with a letter outside ASCII matches there too. A plain-ASCII
	// seed matches in both readings, and the run reports a row once for a blob.
	accented := testList(t, "caf\u00e9 marigold", "caf\u00e9marigold")
	if ms := hits(accented, utf32Bytes("caf\u00e9 marigold", binary.LittleEndian, true)); len(ms) != 1 || ms[0].span < 2 {
		t.Errorf("UTF-32LE with a mark, a seed outside ASCII: got %+v", ms)
	}
	if ms := hits(two, utf32Bytes("crimson fox", binary.LittleEndian, true)); len(ms) != 2 || ms[0].digest != ms[1].digest {
		t.Errorf("UTF-32LE with a mark: got %+v, want the joined row in each reading", ms)
	}

	// A one-token seed the tree writes in camelCase.
	one := testList(t, "crimsonfoxes")
	if ms := one.matches(tokens([]byte("CrimsonFoxes crimsonFoxes"))); len(ms) != 2 || ms[0].span != 2 || ms[1].span != 2 {
		t.Errorf("a one-token seed in camelCase: got %+v, want two matches across two tokens", ms)
	}

	// An invisible character between two words is a separator like any other: the seed
	// matches by its own row, once.
	for _, in := range []string{"crimson\u00adfox", "crimson\u200bfox", "crimson \u200b fox"} {
		if ms := two.matches(tokens([]byte(in))); len(ms) != 1 || ms[0].n != 2 || ms[0].sub != "" {
			t.Errorf("%q: got %+v, want the two-token row once", in, ms)
		}
	}

	// The seed as listed, in any spelling that keeps its words, is one match by its own
	// row: the joined row is not reported on top of it.
	for _, in := range []string{"crimson fox", "CrimsonFox", "crimson_fox runs", "the crimson fox."} {
		if ms := two.matches(tokens([]byte(in))); len(ms) != 1 || ms[0].n != 2 || ms[0].sub != "" {
			t.Errorf("%q: got %+v, want the two-token row once", in, ms)
		}
	}

	// A different split of the same letters is the joined row across tokens.
	if ms := two.matches(tokens([]byte("crim son fox"))); len(ms) != 1 || ms[0].span != 3 {
		t.Errorf("a different split: got %+v", ms)
	}

	// A list with no runes row has no pass across tokens.
	bare := testList(t, "crimson fox")
	if ms := bare.matches(tokens([]byte("crimson foxes"))); len(ms) != 0 {
		t.Errorf("no one-token row: got %+v", ms)
	}
}

// utf32Bytes encodes s as UTF-32 in the given order, with or without its mark.
func utf32Bytes(s string, order binary.AppendByteOrder, bom bool) []byte {
	var out []byte
	if bom {
		out = order.AppendUint32(out, 0xFEFF)
	}
	for _, r := range s {
		out = order.AppendUint32(out, uint32(r))
	}
	return out
}

func gzipped(t *testing.T, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestAOneTokenRowMatchesInsideALongerToken (code review, decision 1): a joined seed with
// a prefix, a suffix, a plural or a trailing digit is one token that equals no row, and
// is a hit by its part. A multi-token row is never matched as a part.
func TestAOneTokenRowMatchesInsideALongerToken(t *testing.T) {
	l := testList(t, "crimsonfox", "marigold sky")
	for _, in := range []string{"getcrimsonfoxapp", "crimsonfoxes", "crimsonfox2", "mycrimsonfox", "x.getcrimsonfoxapp.example"} {
		ts := tokens([]byte(in))
		ms := l.matches(ts)
		if len(ms) != 1 || ms[0].sub != "crimsonfox" || ms[0].text(ts) != "crimsonfox" {
			t.Errorf("%q: got %+v, want one match by its part", in, ms)
		}
	}
	// Exactly the row is one window, not also a part.
	if ms := l.matches(tokens([]byte("crimsonfox"))); len(ms) != 1 || ms[0].sub != "" {
		t.Errorf("the row itself: got %+v", ms)
	}
	// The two-token row's joined letters inside a token are not a hit: only one-token
	// rows are matched as parts, and this list holds no joined row for it.
	if ms := l.matches(tokens([]byte("themarigoldskyline"))); len(ms) != 0 {
		t.Errorf("a multi-token row matched as a part: %+v", ms)
	}
}

// TestABlobWithAUTF16MarkIsReadBothWays: plain text after the two mark bytes is seen,
// and a real UTF-16 blob still is.
func TestABlobWithAUTF16MarkIsReadBothWays(t *testing.T) {
	l := testList(t, "alpha beta")
	hits := func(b []byte) int {
		n := 0
		for _, ts := range readings(b) {
			n += len(l.matches(ts))
		}
		return n
	}
	for _, mark := range [][]byte{{0xFF, 0xFE}, {0xFE, 0xFF}} {
		if got := hits(append(append([]byte{}, mark...), "x alpha beta"...)); got != 1 {
			t.Errorf("plain text after % x: %d hits, want 1", mark, got)
		}
	}
	if got := hits(utf16Bytes("alpha beta", binary.LittleEndian, true)); got != 1 {
		t.Errorf("a real UTF-16LE blob: %d hits, want 1", got)
	}
	if got := len(readings([]byte("alpha beta"))); got != 1 {
		t.Errorf("a blob with no mark has %d readings, want 1", got)
	}
}

// TestTheDigestIsPinned: the digest for a fixed salt and a fixed neutral seed, computed
// once and written in (B2).
func TestTheDigestIsPinned(t *testing.T) {
	const want = "dda10d6d25ec6cee25abd5534312ba6066e252ef56c754a56db337026079a6c5"
	if got := hexOf(digest(testSalt(), "neutral sample phrase")); got != want {
		t.Errorf("digest: got %s, want %s", got, want)
	}
	// The matcher's own HMAC agrees with digest.
	l := testList(t, "neutral sample phrase")
	ms := l.matches(tokens([]byte("Neutral sample PHRASE")))
	if len(ms) != 1 || hexOf(ms[0].digest) != want {
		t.Errorf("the matcher's digest disagrees with digest: %v", ms)
	}
}
