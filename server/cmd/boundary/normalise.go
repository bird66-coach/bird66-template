package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// The normalisation, N1 to N6. The generator and the scanner call the same functions,
// so a seed written by one is the window the other hashes.
//
// A one-token row is also matched in two more places (matches, below):
//   - inside a longer token, so a joined seed with a prefix, a suffix, a plural or a
//     trailing digit is still a hit;
//   - as the first letters of several tokens run together from a token's start, so a
//     seed whose last word carries a suffix or a plural is a hit however it is spelled
//     (spaced, snake, kebab, camelCase), and so is a seed with only some of its words
//     joined, or a one-token seed the tree writes in camelCase.
//
// The pass across tokens also reads what splits a seed into pieces without changing its
// letters: an invisible character (a soft hyphen, a zero-width space) inside a word, and
// a plain-ASCII seed in UTF-16 without a byte-order mark or in UTF-32, which the UTF-8
// reading sees one letter at a time.
//
// Residuals, recorded (and pinned by normalise_test.go). These escape it:
//   - URL-encoding, backslash escapes inside string literals, and HTML entities;
//   - look-alike and accented letters, and a decomposed accent;
//   - a seed with a letter outside ASCII, in UTF-16 without a byte-order mark or in
//     UTF-32 (little-endian UTF-32 with its mark is read as UTF-16, and matches);
//   - a seed of two or more tokens with letters added anywhere but after its last
//     word (a prefix on the first word, a plural on a middle word), unless the whole is
//     written as one lowercase token, where the substring pass finds it;
//   - anything inside a compressed container (a zip, a jar, a gzip stream).
//
// A copy-paste of the archived material carries none of the first three groups. The
// rest were accepted at Story 1.8's two code reviews and are held by review.

// maxTokens and minRunes bound a seed (N5).
const (
	maxTokens = 12
	minRunes  = 8
)

// token is one normalised token and the line its first rune is on.
type token struct {
	text string
	line int
}

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// decode turns a blob's bytes into runes (N1). A blob starting FF FE is UTF-16LE and
// one starting FE FF is UTF-16BE, each decoded after its mark. A UTF-8 mark is dropped.
// Everything else is read as UTF-8, and each invalid byte decodes to the replacement
// rune, which is not a letter, so it separates words. No blob is skipped as binary: a
// NUL is a separator like any other rune that is not a letter or a digit.
func decode(b []byte) []rune {
	switch {
	case len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE:
		return decodeUTF16(b[2:], binary.LittleEndian)
	case len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF:
		return decodeUTF16(b[2:], binary.BigEndian)
	}
	return decodeUTF8(b)
}

// startsWithUTF16Mark reports whether decode reads b as UTF-16.
func startsWithUTF16Mark(b []byte) bool {
	return len(b) >= 2 && (b[0] == 0xFF && b[1] == 0xFE || b[0] == 0xFE && b[1] == 0xFF)
}

// readings are the token streams the scan reads a blob as. A blob that starts with a
// UTF-16 mark is read both ways: a binary or mis-marked file that only happens to start
// with those two bytes still holds its text as UTF-8, and one reading alone would never
// see it.
func readings(b []byte) [][]token {
	out := [][]token{tokens(b)}
	if startsWithUTF16Mark(b) {
		out = append(out, tokensOf(decodeUTF8(b)))
	}
	return out
}

// decodeUTF8 reads b as UTF-8, dropping a UTF-8 mark.
func decodeUTF8(b []byte) []rune {
	b = bytes.TrimPrefix(b, utf8BOM)
	rs := make([]rune, 0, len(b))
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		rs = append(rs, r)
		b = b[n:]
	}
	return rs
}

// decodeUTF16 decodes code units in the given byte order. An odd trailing byte is
// dropped, and an unpaired surrogate decodes to the replacement rune.
func decodeUTF16(b []byte, order binary.ByteOrder) []rune {
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = order.Uint16(b[2*i:])
	}
	return utf16.Decode(units)
}

// tokens normalises a blob's bytes into tokens with their line numbers (N1 to N4).
func tokens(b []byte) []token {
	return tokensOf(decode(b))
}

// tokensOf splits runes into words and words into tokens (N2). A word is a maximal
// run of letters and digits; every other rune separates words, and '\n' advances the
// line count.
func tokensOf(rs []rune) []token {
	var out []token
	line := 1
	start, startLine := -1, 0
	for i := 0; i <= len(rs); i++ {
		if i < len(rs) && isWordRune(rs[i]) {
			if start < 0 {
				start, startLine = i, line
			}
			continue
		}
		if start >= 0 {
			out = appendWord(out, rs[start:i], startLine)
			start = -1
		}
		if i < len(rs) && rs[i] == '\n' {
			line++
		}
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// appendWord splits one word into tokens (N3) and appends each.
func appendWord(out []token, w []rune, line int) []token {
	start := 0
	for i := 1; i < len(w); i++ {
		if splitsBefore(w, i) {
			out = appendToken(out, w[start:i], line)
			start = i
		}
	}
	return appendToken(out, w[start:], line)
}

// splitsBefore reports whether a word splits before its i-th rune (N3): before an
// uppercase rune that follows a lowercase rune or a digit, and before an uppercase rune
// that follows an uppercase rune and precedes a lowercase one. So userID gives user, id,
// and HTTPServer gives http, server.
func splitsBefore(w []rune, i int) bool {
	if !unicode.IsUpper(w[i]) {
		return false
	}
	prev := w[i-1]
	if unicode.IsLower(prev) || unicode.IsDigit(prev) {
		return true
	}
	return unicode.IsUpper(prev) && i+1 < len(w) && unicode.IsLower(w[i+1])
}

// appendToken lowercases one token (N4) and appends it. Nothing else is folded: no
// NFKC and no accent stripping, which would make golang.org/x/text a direct import.
func appendToken(out []token, t []rune, line int) []token {
	s := string(t)
	s = strings.ToLower(s)
	return append(out, token{text: s, line: line})
}

// seedOf normalises one cleartext line to a seed (N5): its tokens joined by one space.
// It returns the seed, its token count and its rune count with spaces excluded.
func seedOf(line string) (seed string, n, runes int) {
	ts := tokens([]byte(line))
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.text
		runes += utf8.RuneCountInString(t.text)
	}
	return strings.Join(parts, " "), len(ts), runes
}

// joinedOf is a seed's joined form: its tokens concatenated into one token.
func joinedOf(seed string) string {
	return strings.ReplaceAll(seed, " ", "")
}

// digest is hex(HMAC-SHA256(key = the salt, message = the seed text)) as bytes.
func digest(salt []byte, seed string) [32]byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write([]byte(seed))
	var sum [32]byte
	mac.Sum(sum[:0])
	return sum
}

func hexOf(d [32]byte) string {
	return hex.EncodeToString(d[:])
}

// match is one window on the list: the index of its first token, its length and its
// digest. sub is set when a one-token row matched as a part: inside the token at first,
// or, when span is set, as the first letters of span tokens run together from first.
type match struct {
	first  int
	n      int
	digest [32]byte
	sub    string
	span   int
}

// matches hashes every window of n consecutive tokens, for each n the list holds, and
// returns the windows whose digest is on the list (N6). Windows run over the whole
// token slice, so a phrase wrapped across lines matches; it is reported at its first
// token's line. It then adds the one-token rows matched as parts: inside a longer token,
// and across tokens run together. The result is ordered by first token, then by length.
func (l *seedList) matches(ts []token) []match {
	mac := hmac.New(sha256.New, l.salt)
	var buf []byte
	var sum [32]byte
	var out []match
	for _, n := range l.lengths {
		for i := 0; i+n <= len(ts); i++ {
			buf = buf[:0]
			for j := i; j < i+n; j++ {
				if j > i {
					buf = append(buf, ' ')
				}
				buf = append(buf, ts[j].text...)
			}
			mac.Reset()
			mac.Write(buf)
			mac.Sum(sum[:0])
			if _, ok := l.rows[sum]; ok {
				out = append(out, match{first: i, n: n, digest: sum})
			}
		}
	}
	// Substrings: a one-token row inside a longer token, at each rune length the list
	// records for its one-token rows. A token of exactly that length is a window above.
	for i, t := range ts {
		if len(t.text) <= minRunes {
			continue
		}
		rs := []rune(t.text)
		for _, size := range l.runes {
			if len(rs) <= size {
				break
			}
			for j := 0; j+size <= len(rs); j++ {
				part := string(rs[j : j+size])
				mac.Reset()
				mac.Write([]byte(part))
				mac.Sum(sum[:0])
				if n, ok := l.rows[sum]; ok && n == 1 {
					out = append(out, match{first: i, n: 1, digest: sum, sub: part})
				}
			}
		}
	}
	out = l.joinedMatches(ts, out, mac)
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].first != out[b].first {
			return out[a].first < out[b].first
		}
		return out[a].n < out[b].n
	})
	return out
}

// joinedMatches appends the one-token rows that are the first letters of two or more
// tokens run together, from each token's start, at each rune length the list records
// (code review 2, the decision). A length that ends inside the first token is left to
// the window and the substring passes. A part that ends at a token's end, over tokens a
// window of out already matched, is that seed's own joined row, and is not reported a
// second time.
func (l *seedList) joinedMatches(ts []token, out []match, mac hash.Hash) []match {
	if len(l.runes) == 0 {
		return out
	}
	windows := map[[2]int]bool{}
	for _, m := range out {
		if m.sub == "" {
			windows[[2]int{m.first, m.n}] = true
		}
	}
	longest := l.runes[len(l.runes)-1]
	var sum [32]byte
	var buf []byte
	// runeEnds[k] is the byte length of buf's first k+1 runes, and tokenEnds[k] is the
	// rune count of the first k+1 tokens.
	var runeEnds, tokenEnds []int
	for i := range ts {
		buf, runeEnds, tokenEnds = buf[:0], runeEnds[:0], tokenEnds[:0]
		for j := i; j < len(ts) && len(runeEnds) < longest; j++ {
			for k, r := range ts[j].text {
				runeEnds = append(runeEnds, len(buf)+k+utf8.RuneLen(r))
			}
			buf = append(buf, ts[j].text...)
			tokenEnds = append(tokenEnds, len(runeEnds))
		}
		if len(tokenEnds) < 2 {
			continue
		}
		for _, size := range l.runes {
			if size <= tokenEnds[0] {
				continue
			}
			if size > len(runeEnds) {
				break
			}
			part := buf[:runeEnds[size-1]]
			mac.Reset()
			mac.Write(part)
			mac.Sum(sum[:0])
			if n, ok := l.rows[sum]; !ok || n != 1 {
				continue
			}
			span := sort.SearchInts(tokenEnds, size) + 1
			if tokenEnds[span-1] == size && windows[[2]int{i, span}] {
				continue
			}
			out = append(out, match{first: i, n: 1, digest: sum, sub: string(part), span: span})
		}
	}
	return out
}

// text is the matched normalised tokens of m, joined by one space, or the part a
// one-token row matched as.
func (m match) text(ts []token) string {
	if m.sub != "" {
		return m.sub
	}
	parts := make([]string, m.n)
	for i := range parts {
		parts[i] = ts[m.first+i].text
	}
	return strings.Join(parts, " ")
}
