package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// commitPattern is what -archive accepts: an abbreviated or full commit id, so nothing
// else can reach the header.
var commitPattern = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// header is written above the salt row by every generation, never by hand. %s is the
// archive commit.
const header = `# The boundary gate's seed list (FR-81, SM-7; AD-21). Story 1.8.
#
# Made by ` + "`boundary -generate`" + ` from a cleartext file the supplier keeps outside the
# tree. No row is edited by hand: regenerate, stage the result, and commit it.
#
# A seed is added freely; a seed is removed only with the owner's approval, recorded (FR-81).
# The generator refuses to write a list that drops a row of the list it replaces, unless
# it is run with -remove.
#
# Each seed row is <n><TAB><digest>. n is the seed's token count, and the digest is
# hex(HMAC-SHA256(key = the salt, message = the seed's normalised tokens joined by one
# space)). A seed of two or more tokens is also listed as its joined form, one token.
# Rows are sorted by digest, so their order says nothing about the seeds.
#
# The runes row lists the distinct lengths, in letters and digits, of the one-token rows.
# The gate hashes every part of those lengths inside a longer token, so a one-token row
# is also refused with a prefix, a suffix or a plural around it.
#
# The salt is public. It must be: a fork's CI runs the gate with no secret (FR-90).
#
` + archivePrefix + `%s
`

// generateList writes root/ci/boundary-seeds.tsv from the cleartext file at seedsFile.
// It prints counts, never cleartext, and names a refused line by its number only.
func generateList(root, seedsFile, archive string, newSalt, remove bool, stdout, stderr io.Writer) int {
	refuse := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "boundary -generate: "+format+"\n", a...)
		return 2
	}
	if archive != "" && !commitPattern.MatchString(archive) {
		return refuse("-archive takes a commit id in lowercase hex")
	}

	listFile := filepath.Join(root, filepath.FromSlash(seedsPath))
	var old *seedList
	body, err := os.ReadFile(listFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if !newSalt || archive == "" {
			return refuse("there is no %s yet, so -new-salt and -archive are both needed", seedsPath)
		}
	case err != nil:
		return refuse("%v", err)
	default:
		if old, err = parseSeeds(body); err != nil {
			return refuse("the existing list is refused: %v", err)
		}
	}

	var salt []byte
	if newSalt {
		salt = make([]byte, 32)
		if _, err := rand.Read(salt); err != nil {
			return refuse("no salt: %v", err)
		}
	} else {
		salt = old.salt
	}
	if archive == "" {
		archive = old.archive
	}
	if !commitPattern.MatchString(archive) {
		return refuse("the existing list records no archive commit, so -archive is needed")
	}

	cleartext, err := os.ReadFile(seedsFile)
	if err != nil {
		return refuse("%v", err)
	}
	// The file is decoded as a blob is (N1), so a UTF-16 file with its mark is read as
	// text, and a line ends at CRLF, LF or a lone CR.
	decoded := string(decode(cleartext))
	// A NUL or an invalid byte means the file is not the text decode took it for (UTF-16
	// with no mark, Latin-1): each would split a seed into wrong ones, written with exit 0.
	if i := strings.IndexAny(decoded, "\x00\uFFFD"); i >= 0 {
		before := strings.ReplaceAll(strings.ReplaceAll(decoded[:i], "\r\n", "\n"), "\r", "\n")
		return refuse("-seeds line %d holds a NUL or an invalid byte; the file must be UTF-8, or UTF-16 with its mark. Nothing written", strings.Count(before, "\n")+1)
	}
	decoded = strings.ReplaceAll(decoded, "\r\n", "\n")
	decoded = strings.ReplaceAll(decoded, "\r", "\n")
	read, comments, refused := 0, 0, 0
	seeds := map[string]int{}
	for i, text := range strings.Split(decoded, "\n") {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			comments++
			continue
		}
		read++
		seed, n, runes := seedOf(text)
		switch {
		case n == 0:
			fmt.Fprintf(stderr, "boundary -generate: -seeds line %d has no token; refused\n", i+1)
			refused++
		case n > maxTokens:
			fmt.Fprintf(stderr, "boundary -generate: -seeds line %d has more than %d tokens; refused\n", i+1, maxTokens)
			refused++
		case runes < minRunes:
			fmt.Fprintf(stderr, "boundary -generate: -seeds line %d has fewer than %d letters and digits; refused\n", i+1, minRunes)
			refused++
		default:
			seeds[seed] = n
		}
	}
	if refused > 0 {
		return refuse("%d lines refused; nothing written", refused)
	}
	if len(seeds) == 0 {
		return refuse("no seed read; nothing written")
	}

	// texts is every row's cleartext with its token count: the seeds, the joined form of
	// each multi-token seed, and the canary's two rows.
	texts := map[string]int{}
	for seed, n := range seeds {
		texts[seed] = n
	}
	joinedAdded, joinedAlready := addJoined(texts, seeds)
	texts[canarySeed()] = len(canaryWords())
	texts[canaryJoined()] = 1

	// Against the list this one replaces, under that list's own salt, so a new salt
	// cannot hide a removal.
	added, removed := 0, 0
	if old != nil {
		underOld := map[[32]byte]bool{}
		for text := range texts {
			d := digest(old.salt, text)
			underOld[d] = true
			if _, ok := old.rows[d]; !ok {
				added++
			}
		}
		for d := range old.rows {
			if !underOld[d] {
				removed++
			}
		}
	}
	if removed > 0 && !remove {
		return refuse("%d rows of the existing list would be removed; a seed is removed only with the owner's approval, recorded (FR-81). Run again with -remove once it is. Nothing written", removed)
	}

	rows := map[string]int{}
	sizes := map[int]bool{}
	for text, n := range texts {
		rows[hexOf(digest(salt, text))] = n
		if n == 1 {
			sizes[utf8.RuneCountInString(text)] = true
		}
	}
	var runes []string
	for size := minRunes; size <= maxRunes; size++ {
		if sizes[size] {
			runes = append(runes, strconv.Itoa(size))
			delete(sizes, size)
		}
	}
	if len(sizes) > 0 {
		return refuse("a one-token row has fewer than %d or more than %d letters and digits; nothing written", minRunes, maxRunes)
	}

	digests := make([]string, 0, len(rows))
	for d := range rows {
		digests = append(digests, d)
	}
	sort.Strings(digests)
	var out strings.Builder
	fmt.Fprintf(&out, header, archive)
	fmt.Fprintf(&out, "salt\t%s\n", hex.EncodeToString(salt))
	fmt.Fprintf(&out, "runes\t%s\n", strings.Join(runes, ","))
	for _, d := range digests {
		fmt.Fprintf(&out, "%d\t%s\n", rows[d], d)
	}
	if err := os.MkdirAll(filepath.Dir(listFile), 0o755); err != nil {
		return refuse("%v", err)
	}
	if err := os.WriteFile(listFile, []byte(out.String()), 0o644); err != nil {
		return refuse("%v", err)
	}

	fmt.Fprintf(stdout, "boundary -generate: %d lines read, %d comment lines ignored, %d duplicates collapsed, %d distinct seeds\n", read, comments, read-len(seeds), len(seeds))
	fmt.Fprintf(stdout, "boundary -generate: %d joined forms added, %d already seeds\n", joinedAdded, joinedAlready)
	fmt.Fprintf(stdout, "boundary -generate: %d seed rows written to %s; stage it to take effect\n", len(rows), seedsPath)
	switch {
	case old == nil:
		fmt.Fprintln(stdout, "boundary -generate: a new salt and no earlier list")
	case newSalt:
		fmt.Fprintf(stdout, "boundary -generate: a new salt, so every row changed; against the old list: %d digests added, %d removed\n", added, removed)
	default:
		fmt.Fprintf(stdout, "boundary -generate: salt kept: %d digests added, %d removed\n", added, removed)
	}
	return 0
}

// addJoined adds the joined form of every seed of two or more tokens to texts, as a
// one-token row, and counts the joined forms added and those that were already seeds.
// The canary's rows are written apart from this.
func addJoined(texts map[string]int, seeds map[string]int) (added, already int) {
	done := map[string]bool{}
	for seed, n := range seeds {
		if n < 2 {
			continue
		}
		joined := joinedOf(seed)
		if _, ok := seeds[joined]; ok {
			already++
			continue
		}
		if done[joined] {
			continue
		}
		done[joined] = true
		texts[joined] = 1
		added++
	}
	return added, already
}
