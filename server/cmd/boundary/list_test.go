package main

import (
	"strings"
	"testing"
)

// hex64 is a 64-hex string of one repeated digit, for rows whose value does not matter.
func hex64(c string) string { return strings.Repeat(c, 64) }

const goodSalt = "salt\t0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"

// TestAWellFormedListLoads: comments and blank lines are ignored, the archive commit is
// read from its header line, and the window lengths are the distinct token counts.
func TestAWellFormedListLoads(t *testing.T) {
	body := "# header\n" + archivePrefix + "abcdef1\n\n" + goodSalt + "\nrunes\t8,12,40\n4\t" + hex64("1") + "\n1\t" + hex64("2") + "\n4\t" + hex64("3") + "\n"
	l, err := parseSeeds([]byte(body))
	if err != nil {
		t.Fatalf("parseSeeds: %v", err)
	}
	if len(l.rows) != 3 || l.archive != "abcdef1" || len(l.salt) != 32 {
		t.Errorf("rows %d, archive %q, salt %d bytes", len(l.rows), l.archive, len(l.salt))
	}
	if len(l.lengths) != 2 || l.lengths[0] != 1 || l.lengths[1] != 4 {
		t.Errorf("lengths %v, want [1 4]", l.lengths)
	}
	if len(l.runes) != 3 || l.runes[0] != 8 || l.runes[2] != 40 {
		t.Errorf("runes %v, want [8 12 40]", l.runes)
	}
	// A list with no runes row still parses, for the generator to replace; the scan
	// refuses it (TestUntrustedInputExitsTwo).
	bare, err := parseSeeds([]byte(goodSalt + "\n1\t" + hex64("1") + "\n"))
	if err != nil || bare.runes != nil {
		t.Errorf("a list with no runes row: %v, runes %v", err, bare.runes)
	}
}

// TestTheListLoaderRefuses covers every refusal of the seed list, each naming file:line
// where there is a line to name.
func TestTheListLoaderRefuses(t *testing.T) {
	seed := func(n, d string) string { return n + "\t" + d + "\n" }
	for _, c := range []struct {
		name string
		body string
		want string
	}{
		{"no salt row", "# only a comment\n", seedsPath + ": no salt row"},
		{"a salt row that is not first", seed("1", hex64("1")) + goodSalt + "\n", seedsPath + ":1: the first row is the salt row"},
		{"a salt in uppercase", "salt\t" + hex64("A") + "\n" + seed("1", hex64("1")), seedsPath + ":1: the salt is not 64 lowercase hex"},
		{"a short salt", "salt\t" + hex64("1")[:63] + "\n" + seed("1", hex64("1")), seedsPath + ":1: the salt is not 64 lowercase hex"},
		{"a second salt row", goodSalt + "\n" + goodSalt + "\n", seedsPath + ":2: a second salt row"},
		{"three columns", goodSalt + "\n1\t" + hex64("1") + "\textra\n", seedsPath + ":2: a row has exactly two columns, and this one has 3"},
		{"one column", goodSalt + "\n" + hex64("1") + "\n", seedsPath + ":2: a row has exactly two columns, and this one has 1"},
		{"n of zero", goodSalt + "\n" + seed("0", hex64("1")), seedsPath + ":2: the token count is not a number from 1 to 12"},
		{"n of thirteen", goodSalt + "\n" + seed("13", hex64("1")), seedsPath + ":2: the token count"},
		{"n not a number", goodSalt + "\n" + seed("x", hex64("1")), seedsPath + ":2: the token count"},
		{"a digest in uppercase", goodSalt + "\n" + seed("1", hex64("A")), seedsPath + ":2: the digest is not 64 lowercase hex"},
		{"a short digest", goodSalt + "\n" + seed("1", hex64("1")[:63]), seedsPath + ":2: the digest is not 64 lowercase hex"},
		{"a duplicate", goodSalt + "\n" + seed("1", hex64("1")) + seed("2", hex64("1")), seedsPath + ":3: a duplicate digest"},
		{"rows out of order", goodSalt + "\n" + seed("1", hex64("2")) + seed("1", hex64("1")), seedsPath + ":3: the rows are not sorted by digest"},
		{"no seed row", "# header\n" + goodSalt + "\n", seedsPath + ": no seed row"},
		{"a runes row after a seed row", goodSalt + "\n" + seed("1", hex64("1")) + "runes\t8\n", seedsPath + ":3: the runes row comes once"},
		{"a second runes row", goodSalt + "\nrunes\t8\nrunes\t9\n", seedsPath + ":3: the runes row comes once"},
		{"runes under eight", goodSalt + "\nrunes\t7,8\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes out of order", goodSalt + "\nrunes\t9,8\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes repeated", goodSalt + "\nrunes\t8,8\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes not numbers", goodSalt + "\nrunes\t8,x\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes empty", goodSalt + "\nrunes\t\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes too long", goodSalt + "\nrunes\t8,257\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes with a sign", goodSalt + "\nrunes\t+8,12\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
		{"runes with a leading zero", goodSalt + "\nrunes\t08,12\n" + seed("1", hex64("1")), seedsPath + ":2: the runes row is not ascending numbers"},
	} {
		_, err := parseSeeds([]byte(c.body))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.want)
		}
	}
}

// TestTheAllowListLoaderRefuses covers the allow-list's abort class.
func TestTheAllowListLoaderRefuses(t *testing.T) {
	row := "a/b.go\t" + hex64("1") + "\tthe reason\n"
	for _, c := range []struct {
		name string
		body string
		want string
	}{
		{"two columns", "# header\na/b.go\t" + hex64("1") + "\n", allowPath + ":2: a row is path<TAB>digest<TAB>reason, and this one has 2 columns"},
		{"four columns", row[:len(row)-1] + "\tmore\n", allowPath + ":1: a row is path<TAB>digest<TAB>reason, and this one has 4 columns"},
		{"an empty reason", "a/b.go\t" + hex64("1") + "\t \n", allowPath + ":1: the reason is empty"},
		{"a duplicate", row + "\n" + row, allowPath + ":3: the same path and digest as line 1"},
	} {
		_, err := parseAllow([]byte(c.body))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.want)
		}
	}
	rows, err := parseAllow([]byte("# header\n\n" + row))
	if err != nil || len(rows) != 1 || rows[0].line != 3 || rows[0].reason != "the reason" {
		t.Errorf("a well-formed row: %v, %+v", err, rows)
	}
	if rows, err := parseAllow(nil); err != nil || len(rows) != 0 {
		t.Errorf("an empty body is an empty list: %v, %v", err, rows)
	}
}
