package core

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A knowledge document (FR-36; AD-13): the text of a file an operator uploaded, under the
// name they gave it. The file itself is not kept. What is checked is exactly what is stored,
// and what the model will read.

// KindKnowledgeDocument is a Document.
const KindKnowledgeDocument Kind = "knowledge_document"

// The fields of a document. The first two are what a save is given; the third is what a
// finding names, with the document's own name in its Label: a field's name is a key of the
// copy table, and the operator's words cannot be one.
const (
	FieldDocumentAdd    = "document_add"
	FieldDocumentRemove = "document_remove"
	FieldDocument       = "document"
)

// Document is one document's name and its text, both as CleanDocument leaves them.
type Document struct{ Name, Text string }

// The faults of a document's name and of its text.
const (
	FaultNoName         ShapeFault = "no_name"
	FaultNoText         ShapeFault = "no_text"
	FaultUnreadableText ShapeFault = "unreadable_text"
)

const (
	maxDocumentName = 120

	// maxPassage is how many characters of a document a finding quotes: a list with no full
	// stop in it reads as one sentence, which can be a page.
	maxPassage = 400
)

// DocumentID names a document for as long as it is kept: 26 characters of lowercase base32,
// which is 128 bits. This package holds its form; who makes it hands it in.
type DocumentID string

const (
	documentDir = "knowledge/"
	documentExt = ".txt"
)

var documentID = regexp.MustCompile(`^[a-z2-7]{26}$`)

// Valid reports whether the identifier is of its form.
func (id DocumentID) Valid() bool { return documentID.MatchString(string(id)) }

// Path is where the document's file stands in a snapshot.
func (id DocumentID) Path() string { return documentDir + string(id) + documentExt }

// DocumentAt is the identifier of the document at a path, and whether one can stand there.
func DocumentAt(path string) (DocumentID, bool) {
	rest, ok := strings.CutPrefix(path, documentDir)
	name, ext := strings.CutSuffix(rest, documentExt)
	id := DocumentID(name)
	return id, ok && ext && id.Valid()
}

var (
	lineEnding     = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\f", "\n", "\v", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")
	hyphenAtTheEnd = regexp.MustCompile(`\x{ad}[\x{ad} \t]*\n|[\x{2}\x{fffe}]\n?`)
	plainLetters   = strings.NewReplacer("\u00ad", "", "\u2010", "-", "\u2011", "-",
		"\ufb00", "ff", "\ufb01", "fi", "\ufb02", "fl", "\ufb03", "ffi", "\ufb04", "ffl", "\ufb05", "st", "\ufb06", "st")
	spaceAtTheEnd = regexp.MustCompile(`[ \t]+\n`)
	blankLines    = regexp.MustCompile(`\n{3,}`)
)

// CleanDocument is a text as a document keeps it. The order of its steps is what makes
// cleaning twice the same as cleaning once, and the stored file is read back by that: a
// change here makes an older document unreadable, so it comes with a plan for what is stored.
//
// A word broken at a line's end keeps its hyphen and its line feed. Neither joining nor
// dropping is right for both "anx-iety" and "self-harm", so the check reads both ways
// (checkDocument) and the text is kept as it was set.
func CleanDocument(text string) string {
	text = lineEnding.Replace(text)
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t' || r == '\u0002':
			return r
		case unicode.IsControl(r) || invisible(r):
			return -1
		case unicode.Is(unicode.Zs, r):
			return ' '
		}
		return r
	}, text)
	text = hyphenAtTheEnd.ReplaceAllString(text, "-\n")
	text = plainLetters.Replace(text)
	text = joiners(text)
	text = strings.TrimRight(spaceAtTheEnd.ReplaceAllString(text, "\n"), " \t\n")
	return strings.TrimLeft(blankLines.ReplaceAllString(text, "\n\n"), "\n")
}

// invisible reports a character that shows nothing where it stands, whatever the script:
// the zero-width space and the byte-order mark, the marks and overrides of direction, the
// invisible operators, the letters that are blank, the interlinear marks, and the variation
// selectors and tag characters, in which a sentence can be written that no reader sees and a
// model reads. An emoji loses its choice of colour with them.
func invisible(r rune) bool {
	switch {
	case r == '\u200b' || r == '\ufeff' || r == '\u061c' || r == '\u200e' || r == '\u200f':
	case r == '\u034f' || r == '\u115f' || r == '\u1160' || r == '\u17b4' || r == '\u17b5' || r == '\u3164' || r == '\uffa0':
	case r >= '\u180b' && r <= '\u180f':
	case r >= '\ufe00' && r <= '\ufe0f':
	case r >= '\U000e0100' && r <= '\U000e01ef':
	case r >= '\u202a' && r <= '\u202e':
	case r >= '\u2060' && r <= '\u2064':
	case r >= '\u2066' && r <= '\u2069':
	case r >= '\ufff9' && r <= '\ufffb':
	case r >= '\U000e0000' && r <= '\U000e007f':
	default:
		return false
	}
	return true
}

func isJoiner(r rune) bool { return r == '\u200c' || r == '\u200d' }

// joiners takes out each run of zero-width joiners and non-joiners, but where a letter or a
// mark that is not Latin stands on both sides: other scripts are spelt with them.
func joiners(text string) string {
	if !strings.ContainsFunc(text, isJoiner) {
		return text
	}
	spelt := func(r rune) bool {
		return (unicode.IsLetter(r) || unicode.IsMark(r)) && !unicode.Is(unicode.Latin, r)
	}
	var out strings.Builder
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		if !isJoiner(runes[i]) {
			out.WriteRune(runes[i])
			continue
		}
		end := i
		for end < len(runes) && isJoiner(runes[end]) {
			end++
		}
		if i > 0 && end < len(runes) && spelt(runes[i-1]) && spelt(runes[end]) {
			out.WriteString(string(runes[i:end]))
		}
		i = end - 1
	}
	return out.String()
}

// DocumentName is a document's name as it is stored: one line of 1 to 120 characters,
// cleaned as the text is.
func DocumentName(name string) (string, error) {
	if err := textShape(name, len(name), false); err != nil {
		return "", err
	}
	name = strings.TrimSpace(CleanDocument(name))
	if name == "" {
		return "", FaultNoName
	}
	if err := textShape(name, maxDocumentName, false); err != nil {
		return "", err
	}
	return name, nil
}

// DocumentText is a document's text as it is stored. It is refused when nothing is left, and
// when more than one in twenty of its characters, spaces aside, stands for no letter: a PDF
// whose font hides its letters comes out so.
func DocumentText(text string) (string, error) {
	text = CleanDocument(text)
	all, hidden := 0, 0
	for _, r := range text {
		if unicode.IsSpace(r) {
			continue
		}
		all++
		if r == utf8.RuneError || unicode.Is(unicode.Co, r) {
			hidden++
		}
	}
	switch {
	case all == 0:
		return "", FaultNoText
	case hidden*20 > all:
		return "", FaultUnreadableText
	}
	return text, nil
}

func documentValue(value any) (Document, error) {
	d, ok := value.(Document)
	if !ok {
		return Document{}, fmt.Errorf("%w: %T is not a document", ErrKindValue, value)
	}
	name, nameErr := DocumentName(d.Name)
	text, textErr := DocumentText(d.Text)
	if nameErr != nil || textErr != nil || name != d.Name || text != d.Text {
		return Document{}, fmt.Errorf("%w: a document that is not as it is stored", ErrKindValue)
	}
	return d, nil
}

// canonicalDocument is the name, an empty line, the text and a line feed: a person reads it
// so in the repository's history.
func canonicalDocument(value any) ([]byte, error) {
	d, err := documentValue(value)
	if err != nil {
		return nil, err
	}
	return []byte(d.Name + "\n\n" + d.Text + "\n"), nil
}

// ParseDocument reads a stored document back. It takes the canonical bytes and no other, the
// cleaning included.
func ParseDocument(body []byte) (Document, error) {
	name, text, _ := bytes.Cut(body, []byte("\n\n"))
	d := Document{Name: string(name), Text: strings.TrimSuffix(string(text), "\n")}
	if again, err := canonicalDocument(d); err != nil || !bytes.Equal(again, body) {
		return Document{}, fmt.Errorf("%w: a document's file that does not read", ErrKindValue)
	}
	return d, nil
}

func readDocument(_ ContentPath, body []byte) (any, error) { return ParseDocument(body) }

// DocumentNameIn is the name at the opening of a stored document's file. An opening as long
// as the longest name and its line feed is enough of the file.
func DocumentNameIn(opening []byte) (string, error) {
	line, _, ended := bytes.Cut(opening, []byte("\n"))
	name, err := DocumentName(string(line))
	if err != nil || !ended || name != string(line) {
		return "", fmt.Errorf("%w: a document's file with no name", ErrKindValue)
	}
	return name, nil
}

// checkDocument reads the name, then the text twice: as it is, and with every word that was
// broken at a line's end joined. The first finds "self-harm" and the second "anxiety", and
// what one plain hit gives twice is one finding.
func checkDocument(l *CompiledLexicon, scope Scope, profile Profile, value any) ([]Finding, error) {
	d, err := documentValue(value)
	if err != nil {
		return nil, err
	}
	out, err := l.checkText(scope, profile, d.Name)
	if err != nil {
		return nil, err
	}
	asSet, err := l.checkText(scope, profile, d.Text)
	if err != nil {
		return nil, err
	}
	type hit struct{ rule, passage string }
	seen := map[hit]bool{}
	same := unbroken()
	for _, f := range asSet {
		seen[hit{f.Rule, same(f.Passage)}] = true
	}
	out = append(out, asSet...)
	if joined := joinBroken(d.Text); joined != d.Text {
		again, err := l.checkText(scope, profile, joined)
		if err != nil {
			return nil, err
		}
		for _, f := range again {
			if !seen[hit{f.Rule, same(f.Passage)}] {
				out = append(out, f)
			}
		}
	}
	for i := range out {
		out[i].Field, out[i].Label = FieldDocument, d.Name
		out[i].Passage, out[i].At = around(out[i].Passage, out[i].At)
	}
	return out, nil
}

// joinBroken takes out each hyphen and line feed that stand between two letters, with the
// spaces and tabs that open the next line.
func joinBroken(text string) string {
	const broken = "-\n"
	var out strings.Builder
	for {
		at := strings.Index(text, broken)
		if at < 0 {
			out.WriteString(text)
			return out.String()
		}
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		next := strings.TrimLeft(text[at+len(broken):], " \t")
		after, _ := utf8.DecodeRuneInString(next)
		out.WriteString(text[:at])
		if (unicode.IsLetter(before) || unicode.IsMark(before)) && unicode.IsLetter(after) {
			text = next
			continue
		}
		out.WriteString(broken)
		text = text[at+len(broken):]
	}
}

// unbroken returns a function that gives a passage's hash with its spaces and hyphens taken
// out: the same words read either way then have the same one. It keeps the last, since a
// passage can be a whole document and hold a thousand hits.
func unbroken() func(passage string) string {
	last, hash := "", HashOf(nil)
	return func(passage string) string {
		if passage != last {
			last, hash = passage, HashOf([]byte(strings.Map(func(r rune) rune {
				if r == '-' || unicode.IsSpace(r) {
					return -1
				}
				return r
			}, passage)))
		}
		return hash
	}
}

// around is a passage cut to maxPassage characters about the hit at byte offset at, at
// spaces where one is near, with an ellipsis for each end that was cut; and the hit's offset
// in what is left.
func around(passage string, at int) (string, int) {
	const room = maxPassage - 2 // the two ellipses
	const near = 60             // text without spaces is cut in a word, and not back into the hit
	// Only what could be kept is read: a passage can be a whole document, and hold a
	// thousand hits.
	before, after := lastRunes(passage[:at], maxPassage+1), firstRunes(passage[at:], maxPassage+1)
	if len(before)+len(after) <= maxPassage {
		return passage, at
	}
	keep := min(len(before), max(room/3, room-len(after)))
	left, right := before[len(before)-keep:], after[:min(len(after), room-keep)]
	opening, closing := "", ""
	if len(left) < len(before) {
		opening = "…"
		if i := slices.Index(left, ' '); i >= 0 && i < near {
			left = left[i+1:]
		}
	}
	if len(right) < len(after) {
		closing = "…"
		for i := len(right); i > len(right)-near; i-- {
			if after[i] == ' ' {
				right = after[:i]
				break
			}
		}
	}
	return opening + string(left) + string(right) + closing, len(opening) + len(string(left))
}

func firstRunes(s string, n int) []rune {
	out := make([]rune, 0, n)
	for _, r := range s {
		if len(out) == n {
			break
		}
		out = append(out, r)
	}
	return out
}

func lastRunes(s string, n int) []rune {
	var out []rune
	for len(s) > 0 && len(out) < n {
		r, size := utf8.DecodeLastRuneInString(s)
		out, s = append(out, r), s[:len(s)-size]
	}
	slices.Reverse(out)
	return out
}
