package main

import (
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The two list files, both read from the index.
const (
	seedsPath = "ci/boundary-seeds.tsv"
	allowPath = "ci/boundary-allow.tsv"
)

// archivePrefix marks the header line that records the archive commit of the
// cleartext the list was generated from.
const archivePrefix = "# archive: "

// seedList is ci/boundary-seeds.tsv, loaded.
type seedList struct {
	salt    []byte
	archive string
	// rows maps each digest to its token count.
	rows map[[32]byte]int
	// lengths are the distinct token counts the list holds, ascending: the window
	// lengths the scan hashes.
	lengths []int
	// runes are the distinct rune lengths of the list's one-token rows, ascending: the
	// substring lengths the scan hashes inside a longer token. nil when the list has no
	// runes row, which the scan refuses and the generator tolerates in a list it replaces.
	runes []int
}

// maxRunes bounds a rune length on the runes row, and so a one-token row: the generator
// refuses a longer one. It keeps a hand-made runes row from costing a scan without end.
const maxRunes = 256

// parseSeeds reads the seed list and refuses anything it cannot trust, naming
// file:line. Comment lines and blank lines are ignored. Then comes one salt row, then
// one runes row, then seed rows <n><TAB><64 hex>, sorted by digest and unique.
func parseSeeds(body []byte) (*seedList, error) {
	l := &seedList{rows: map[[32]byte]int{}}
	refuse := func(line int, format string, a ...any) error {
		return fmt.Errorf("%s:%d: %s", seedsPath, line, fmt.Sprintf(format, a...))
	}
	saltSeen := false
	prev := ""
	for i, text := range strings.Split(string(body), "\n") {
		line := i + 1
		if strings.HasPrefix(text, archivePrefix) {
			l.archive = strings.TrimPrefix(text, archivePrefix)
		}
		if strings.HasPrefix(text, "#") || strings.TrimSpace(text) == "" {
			continue
		}
		cols := strings.Split(text, "\t")
		if len(cols) != 2 {
			return nil, refuse(line, "a row has exactly two columns, and this one has %d", len(cols))
		}
		if !saltSeen {
			if cols[0] != "salt" {
				return nil, refuse(line, "the first row is the salt row, \"salt<TAB><64 hex>\"")
			}
			if !isLowerHex64(cols[1]) {
				return nil, refuse(line, "the salt is not 64 lowercase hex characters")
			}
			l.salt, _ = hex.DecodeString(cols[1])
			saltSeen = true
			continue
		}
		if cols[0] == "salt" {
			return nil, refuse(line, "a second salt row")
		}
		if cols[0] == "runes" {
			if l.runes != nil || len(l.rows) > 0 {
				return nil, refuse(line, "the runes row comes once, straight after the salt row")
			}
			last := 0
			for _, field := range strings.Split(cols[1], ",") {
				size, err := strconv.Atoi(field)
				if err != nil || strconv.Itoa(size) != field || size < minRunes || size > maxRunes || size <= last {
					return nil, refuse(line, "the runes row is not ascending numbers from %d to %d, separated by commas", minRunes, maxRunes)
				}
				l.runes = append(l.runes, size)
				last = size
			}
			continue
		}
		n, err := strconv.Atoi(cols[0])
		if err != nil || n < 1 || n > maxTokens {
			return nil, refuse(line, "the token count is not a number from 1 to %d", maxTokens)
		}
		if !isLowerHex64(cols[1]) {
			return nil, refuse(line, "the digest is not 64 lowercase hex characters")
		}
		if cols[1] == prev {
			return nil, refuse(line, "a duplicate digest")
		}
		if cols[1] < prev {
			return nil, refuse(line, "the rows are not sorted by digest")
		}
		prev = cols[1]
		var d [32]byte
		hex.Decode(d[:], []byte(cols[1]))
		l.rows[d] = n
	}
	if !saltSeen {
		return nil, fmt.Errorf("%s: no salt row", seedsPath)
	}
	if len(l.rows) == 0 {
		return nil, fmt.Errorf("%s: no seed row", seedsPath)
	}
	seen := map[int]bool{}
	for _, n := range l.rows {
		if !seen[n] {
			seen[n] = true
			l.lengths = append(l.lengths, n)
		}
	}
	sort.Ints(l.lengths)
	return l, nil
}

func isLowerHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// allowRow is one row of ci/boundary-allow.tsv: hits of digest in the tracked file
// path, in its content or its path, are allowed, for the reason given.
type allowRow struct {
	line   int
	path   string
	digest string
	reason string
	// used is set when the row allows a hit in this run.
	used bool
}

// parseAllow reads the allow-list. Its refusals are the abort class: a row without
// exactly three columns, an empty reason, or a duplicate path and digest stops the run
// before the self-test and the scan. What can only be known after the scan (an
// untracked path, an unknown digest, a stale row) is checked by the run.
func parseAllow(body []byte) ([]*allowRow, error) {
	var rows []*allowRow
	seen := map[string]int{}
	for i, text := range strings.Split(string(body), "\n") {
		line := i + 1
		if strings.HasPrefix(text, "#") || strings.TrimSpace(text) == "" {
			continue
		}
		cols := strings.Split(text, "\t")
		if len(cols) != 3 {
			return nil, fmt.Errorf("%s:%d: a row is path<TAB>digest<TAB>reason, and this one has %d columns", allowPath, line, len(cols))
		}
		if cols[0] == "" {
			// An empty path would match the history scan's commit messages, which are
			// scanned under no path, and allow a seed in one.
			return nil, fmt.Errorf("%s:%d: the path is empty", allowPath, line)
		}
		if strings.TrimSpace(cols[2]) == "" {
			return nil, fmt.Errorf("%s:%d: the reason is empty", allowPath, line)
		}
		key := cols[0] + "\t" + cols[1]
		if first, dup := seen[key]; dup {
			return nil, fmt.Errorf("%s:%d: the same path and digest as line %d", allowPath, line, first)
		}
		seen[key] = line
		rows = append(rows, &allowRow{line: line, path: cols[0], digest: cols[1], reason: cols[2]})
	}
	return rows, nil
}
